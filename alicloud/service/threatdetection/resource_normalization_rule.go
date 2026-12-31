package threatdetection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	tea "github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	frameworktimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const (
	normalizationRuleTypeName = "alicloud_threat_detection_normalization_rule"

	normalizationRuleDefaultTimeout = 5 * time.Minute

	// The service omits these fields from Get responses when they hold their
	// default values.
	normalizationRuleDefaultExtendContentPacked  = "disabled"
	normalizationRuleDefaultExtendFieldStoreMode = "flat"
)

var errNormalizationRuleCreateIdentityMissing = errors.New("CreateNormalizationRule response carried no NormalizationRuleId")

var (
	_ resource.Resource                = &normalizationRuleResource{}
	_ resource.ResourceWithImportState = &normalizationRuleResource{}
)

func NewNormalizationRuleResource() resource.Resource {
	return &normalizationRuleResource{}
}

type normalizationRuleResource struct {
	fwadapt.ResourceBase
}

type normalizationRuleResourceModel struct {
	Id                            types.String            `tfsdk:"id"`
	Timeouts                      frameworktimeouts.Value `tfsdk:"timeouts"`
	NormalizationRuleName         types.String            `tfsdk:"normalization_rule_name"`
	NormalizationRuleDescription  types.String            `tfsdk:"normalization_rule_description"`
	NormalizationRuleType         types.String            `tfsdk:"normalization_rule_type"`
	NormalizationRuleFormat       types.String            `tfsdk:"normalization_rule_format"`
	NormalizationRuleExpression   types.String            `tfsdk:"normalization_rule_expression"`
	NormalizationCategoryId       types.String            `tfsdk:"normalization_category_id"`
	NormalizationSchemaId         types.String            `tfsdk:"normalization_schema_id"`
	VendorId                      types.String            `tfsdk:"vendor_id"`
	ProductId                     types.String            `tfsdk:"product_id"`
	NormalizationRuleMode         types.String            `tfsdk:"normalization_rule_mode"`
	NormalizationSecurityDomainId types.String            `tfsdk:"normalization_security_domain_id"`
	ExtendContentPacked           types.String            `tfsdk:"extend_content_packed"`
	ExtendFieldStoreMode          types.String            `tfsdk:"extend_field_store_mode"`
	NormalizationRuleVersion      types.Int64             `tfsdk:"normalization_rule_version"`
	OrderField                    types.String            `tfsdk:"order_field"`
	NormalizationRuleIds          types.List              `tfsdk:"normalization_rule_ids"`
	NormalizationRuleStatus       types.String            `tfsdk:"normalization_rule_status"`
	NormalizationFieldSource      types.String            `tfsdk:"normalization_field_source"`
	CreateTime                    types.String            `tfsdk:"create_time"`
	UpdateTime                    types.String            `tfsdk:"update_time"`
}

func (r *normalizationRuleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = normalizationRuleTypeName
}

func (r *normalizationRuleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Threat Detection normalization rule resource. The rule transforms raw logs into a normalized schema.",
		Blocks: map[string]schema.Block{
			"timeouts": frameworktimeouts.Block(ctx, frameworktimeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the normalization rule.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"normalization_rule_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the normalization rule.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"normalization_rule_description": schema.StringAttribute{
				Optional:    true,
				Description: "The description of the normalization rule. It must be non-empty when configured. Removing this argument clears the description.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"normalization_rule_type": schema.StringAttribute{
				Computed:    true,
				Description: "The type of the normalization rule. User-created rules are `custom`; service-provided preset rules are returned as `preset`.",
			},
			"normalization_rule_format": schema.StringAttribute{
				Required:    true,
				Description: "The format of the normalization rule expression, for example `spl`. The service stores the value in lower case; the provider accepts the configured value, compares it case-insensitively and keeps the configured value when it matches the stored value.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"normalization_rule_expression": schema.StringAttribute{
				Required:    true,
				Description: "The expression of the normalization rule.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"normalization_category_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the normalization category the rule belongs to, for example `NETWORK_CATEGORY`.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"normalization_schema_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the normalization schema the rule belongs to, for example `HTTP_ACTIVITY`.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"vendor_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the vendor corresponding to the normalization rule, for example `general`.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"product_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the product corresponding to the normalization rule, for example `general`.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"normalization_rule_mode": schema.StringAttribute{
				Required:    true,
				Description: "The mode of the normalization rule. Valid values: `both`, `scan`, `realtime`.",
				Validators: []validator.String{
					stringvalidator.OneOf("both", "scan", "realtime"),
				},
			},
			"normalization_security_domain_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The ID of the normalization security domain, for example `NETWORK_AND_WEB_SECURITY`. When omitted on create, the service derives the value; on update, omitting this argument retains the current value.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"extend_content_packed": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Specifies whether non-standard fields are packed into the `extend_content` field. Valid values: `enabled`, `disabled`. The service default is `disabled`. Removing this argument retains the current value.",
				Validators: []validator.String{
					stringvalidator.OneOf("enabled", "disabled"),
				},
			},
			"extend_field_store_mode": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The storage mode of extended fields. Valid values: `flat` (ingest as is), `pack` (pack into `extend_content`), `reject` (do not ingest). Removing this argument retains the current value.",
				Validators: []validator.String{
					stringvalidator.OneOf("flat", "pack", "reject"),
				},
			},
			"normalization_rule_version": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The default version of the normalization rule. Valid values: `1` through `2147483647`. The service creates a new version with its own content snapshot when the rule content is updated and makes it the new default. Changing this value switches the default version through `SetDefaultNormalizationRuleVersion`; omit it to follow the version reported by the service.",
				Validators: []validator.Int64{
					int64validator.Between(1, math.MaxInt32),
				},
			},
			"order_field": schema.StringAttribute{
				Computed:    true,
				Description: "The field used to order normalization rules in list queries, returned by the service when present.",
			},
			"normalization_rule_ids": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "The IDs of the normalization rules associated with the rule.",
			},
			"normalization_rule_status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the normalization rule.",
			},
			"normalization_field_source": schema.StringAttribute{
				Computed:    true,
				Description: "The field source of the normalization rule. Valid values: `native` (raw log) and `normalized` (normalized log).",
			},
			"create_time": schema.StringAttribute{
				Computed:    true,
				Description: "The creation time of the normalization rule, in epoch milliseconds.",
			},
			"update_time": schema.StringAttribute{
				Computed:    true,
				Description: "The update time of the normalization rule, in epoch milliseconds.",
			},
		},
	}
}

func (r *normalizationRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan normalizationRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, normalizationRuleDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()

	service := NewService(r.Meta())
	request := normalizationRuleCreateRequest(plan)
	id, err := service.CreateNormalizationRule(opCtx, request)
	if err != nil {
		if normalizationRuleWriteOutcomeUnknown(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling CreateNormalizationRule", normalizationRuleTypeName),
				normalizationRuleUnknownCreateDiagnostic(err, plan),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateNormalizationRule", normalizationRuleTypeName),
			err.Error(),
		)
		return
	}

	// Persist the allocated identity before the read-back so a timeout or
	// cancellation does not lose the rule that was already created.
	tracked := plan
	tracked.Id = types.StringValue(id)
	normalizationRuleNullUnknown(&tracked)
	resp.Diagnostics.Append(resp.State.Set(ctx, tracked)...)
	if resp.Diagnostics.HasError() {
		return
	}

	securityDomainID := plan.NormalizationSecurityDomainId.ValueString()
	rule, diagnostics := normalizationRuleWaitVisible(opCtx, service, id, securityDomainID)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := normalizationRuleStateWithFormat(rule, plan.NormalizationRuleFormat)
	state.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if configuredVersion, ok := normalizationRuleConfiguredVersion(plan); ok {
		if actualVersion, hasActualVersion := normalizationRuleRemoteVersion(rule); !hasActualVersion || actualVersion != configuredVersion {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: normalization_rule_version was not applied", normalizationRuleTypeName),
				fmt.Sprintf("The rule was created as %s, but the service reported version %s instead of the configured version %d.", id, state.NormalizationRuleVersion.String(), configuredVersion),
			)
			return
		}
	}
}

func normalizationRuleCreateRequest(plan normalizationRuleResourceModel) map[string]interface{} {
	request := map[string]interface{}{
		"Lang":                        normalizationRuleLang,
		"NormalizationRuleName":       plan.NormalizationRuleName.ValueString(),
		"NormalizationRuleFormat":     plan.NormalizationRuleFormat.ValueString(),
		"NormalizationRuleExpression": plan.NormalizationRuleExpression.ValueString(),
		"NormalizationCategoryId":     plan.NormalizationCategoryId.ValueString(),
		"NormalizationSchemaId":       plan.NormalizationSchemaId.ValueString(),
		"VendorId":                    plan.VendorId.ValueString(),
		"ProductId":                   plan.ProductId.ValueString(),
		"NormalizationRuleMode":       plan.NormalizationRuleMode.ValueString(),
	}
	detectionRulePutString(request, "NormalizationRuleDescription", plan.NormalizationRuleDescription)
	detectionRulePutString(request, "NormalizationRuleType", plan.NormalizationRuleType)
	detectionRulePutString(request, "NormalizationSecurityDomainId", plan.NormalizationSecurityDomainId)
	detectionRulePutString(request, "ExtendContentPacked", plan.ExtendContentPacked)
	detectionRulePutString(request, "ExtendFieldStoreMode", plan.ExtendFieldStoreMode)
	detectionRulePutInt64(request, "NormalizationRuleVersion", plan.NormalizationRuleVersion)
	return request
}

func normalizationRuleUpdateRequest(plan normalizationRuleResourceModel, current map[string]interface{}) map[string]interface{} {
	request := map[string]interface{}{
		"Lang":                        normalizationRuleLang,
		"NormalizationRuleName":       plan.NormalizationRuleName.ValueString(),
		"NormalizationRuleFormat":     plan.NormalizationRuleFormat.ValueString(),
		"NormalizationRuleExpression": plan.NormalizationRuleExpression.ValueString(),
		"NormalizationCategoryId":     plan.NormalizationCategoryId.ValueString(),
		"NormalizationSchemaId":       plan.NormalizationSchemaId.ValueString(),
		"VendorId":                    plan.VendorId.ValueString(),
		"ProductId":                   plan.ProductId.ValueString(),
		"NormalizationRuleMode":       plan.NormalizationRuleMode.ValueString(),
	}
	detectionRulePutString(request, "NormalizationRuleDescription", plan.NormalizationRuleDescription)
	if plan.NormalizationRuleDescription.IsNull() || plan.NormalizationRuleDescription.IsUnknown() {
		if value, ok := current["NormalizationRuleDescription"].(string); ok && value != "" {
			request["NormalizationRuleDescription"] = ""
		}
	}
	// Optional+Computed fields retain the remote value when omitted from the configuration.
	normalizationRulePutRetainedString(request, "NormalizationRuleType", plan.NormalizationRuleType, current)
	normalizationRulePutRetainedString(request, "NormalizationSecurityDomainId", plan.NormalizationSecurityDomainId, current)
	normalizationRulePutRetainedString(request, "ExtendContentPacked", plan.ExtendContentPacked, current)
	normalizationRulePutRetainedString(request, "ExtendFieldStoreMode", plan.ExtendFieldStoreMode, current)
	normalizationRulePreserveReadOnlyOutputs(request, current)
	return request
}

// normalizationRulePreserveReadOnlyOutputs carries the Get-returned fields that
// the resource exposes as computed outputs because UpdateNormalizationRule
// accepts the whole rule object and resets omitted fields.
func normalizationRulePreserveReadOnlyOutputs(request, current map[string]interface{}) {
	if value, ok := current["OrderField"].(string); ok && value != "" {
		request["OrderField"] = value
	}
	raw, ok := current["NormalizationRuleIds"].([]interface{})
	if !ok || len(raw) == 0 {
		return
	}
	ids := make([]string, 0, len(raw))
	for _, item := range raw {
		if id, ok := item.(string); ok && id != "" {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return
	}
	if encoded, err := json.Marshal(ids); err == nil {
		request["NormalizationRuleIds"] = string(encoded)
	}
}

func normalizationRulePutRetainedString(request map[string]interface{}, key string, planned types.String, current map[string]interface{}) {
	if !planned.IsNull() && !planned.IsUnknown() {
		request[key] = planned.ValueString()
		return
	}
	if value, ok := current[key].(string); ok && value != "" {
		request[key] = value
	}
}

func normalizationRuleUnknownCreateDiagnostic(err error, plan normalizationRuleResourceModel) string {
	return fmt.Sprintf("%s. The create outcome is unknown and no listed rule was adopted because a name match does not prove ownership. Use ListNormalizationRules with the rule name %q to identify the rule created by this operation; import that exact ID or delete it before retrying", err, plan.NormalizationRuleName.ValueString())
}

func normalizationRuleWriteOutcomeUnknown(err error) bool {
	if err == nil {
		return false
	}
	cause := detectionRuleErrorCause(err)
	if errors.Is(cause, client.ErrRpcRequestNotSent) {
		return false
	}
	if errors.Is(cause, client.ErrRpcRejectedResponse) {
		return false
	}
	if errors.Is(cause, client.ErrUnreadableResponse) {
		return true
	}
	var sdkErr *tea.SDKError
	if errors.As(cause, &sdkErr) {
		return tea.IntValue(sdkErr.StatusCode) >= 500
	}
	if errors.Is(cause, errNormalizationRuleCreateIdentityMissing) {
		return true
	}
	var urlErr *url.Error
	if errors.As(cause, &urlErr) {
		return true
	}
	var timeoutErr *retry.TimeoutError
	if errors.As(cause, &timeoutErr) {
		return true
	}
	return errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded)
}

func (r *normalizationRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state normalizationRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: missing identity", normalizationRuleTypeName),
			"The resource state carries no ID",
		)
		return
	}

	rule, err := NewService(r.Meta()).DescribeNormalizationRule(ctx, id, state.NormalizationSecurityDomainId.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetNormalizationRule", normalizationRuleTypeName),
			err.Error(),
		)
		return
	}
	if rule == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	refreshed := normalizationRuleStateWithFormat(rule, state.NormalizationRuleFormat)
	refreshed.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, refreshed)...)
}

func (r *normalizationRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state normalizationRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	updateTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, normalizationRuleDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()

	id := state.Id.ValueString()
	service := NewService(r.Meta())
	securityDomainID := state.NormalizationSecurityDomainId.ValueString()
	current, err := service.DescribeNormalizationRule(opCtx, id, securityDomainID)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading the current rule", normalizationRuleTypeName),
			err.Error(),
		)
		return
	}
	if current == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading the current rule", normalizationRuleTypeName),
			fmt.Sprintf("The normalization rule %s no longer exists", id),
		)
		return
	}
	if value, ok := current["NormalizationSecurityDomainId"].(string); ok && value != "" {
		securityDomainID = value
	}

	configuredDomain := plan.NormalizationSecurityDomainId
	if req.Config.Schema != nil {
		var configuration normalizationRuleResourceModel
		if diags := req.Config.Get(ctx, &configuration); !diags.HasError() {
			configuredDomain = configuration.NormalizationSecurityDomainId
		}
	}
	request := normalizationRuleUpdateRequest(plan, current)
	if configuredDomain.IsNull() || configuredDomain.IsUnknown() {
		// The plan value of an omitted Optional+Computed attribute is the prior
		// state value, which may no longer match the remote security domain. Keep
		// the domain read from the service instead of writing the stale value.
		if value, ok := current["NormalizationSecurityDomainId"].(string); ok && value != "" {
			request["NormalizationSecurityDomainId"] = value
			securityDomainID = value
		}
	}
	request["NormalizationRuleId"] = id

	configuredVersion, versionConfigured := normalizationRuleConfiguredVersion(plan)
	switchRequested := versionConfigured && (state.NormalizationRuleVersion.IsNull() || state.NormalizationRuleVersion.IsUnknown() ||
		configuredVersion != state.NormalizationRuleVersion.ValueInt64())

	rule := current
	contentChanged := false
	if switchRequested {
		previousVersion, hasPreviousVersion := normalizationRuleRemoteVersion(current)
		if !hasPreviousVersion && !state.NormalizationRuleVersion.IsNull() && !state.NormalizationRuleVersion.IsUnknown() {
			previousVersion = state.NormalizationRuleVersion.ValueInt64()
			hasPreviousVersion = true
		}
		if remoteVersion, known := normalizationRuleRemoteVersion(current); !known || remoteVersion != configuredVersion {
			if err := service.SetDefaultNormalizationRuleVersion(opCtx, id, configuredVersion); err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Updating %s: calling SetDefaultNormalizationRuleVersion", normalizationRuleTypeName),
					err.Error(),
				)
				return
			}
			switched, err := normalizationRuleWaitDefaultVersion(opCtx, service, id, securityDomainID, configuredVersion)
			if err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Reading %s: calling GetNormalizationRule", normalizationRuleTypeName),
					err.Error(),
				)
				return
			}
			rule = switched
		}
		if reflected, mismatch := normalizationRuleVersionedContentMatchesConfiguration(rule, request); !reflected {
			restored := ""
			if hasPreviousVersion && previousVersion != configuredVersion {
				if restoreErr := service.SetDefaultNormalizationRuleVersion(opCtx, id, previousVersion); restoreErr != nil {
					restored = fmt.Sprintf(" Restoring the previous default version %d failed: %s", previousVersion, restoreErr.Error())
				} else if _, restoreErr := normalizationRuleWaitDefaultVersion(opCtx, service, id, securityDomainID, previousVersion); restoreErr != nil {
					restored = fmt.Sprintf(" Restoring the previous default version %d was not confirmed: %s", previousVersion, restoreErr.Error())
				} else {
					restored = fmt.Sprintf(" The default version was restored to %d.", previousVersion)
				}
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: normalization_rule_version %d conflicts with the configured rule content", normalizationRuleTypeName, configuredVersion),
				fmt.Sprintf("Switching the default version to %d returned versioned content that differs from the configuration: %s. The service stores a content snapshot per version; configure the content of version %d together with this argument, or omit normalization_rule_version to follow the version published by the service.%s", configuredVersion, mismatch, configuredVersion, restored),
			)
			return
		}
		if reflected, _ := normalizationRuleContentMatchesConfiguration(rule, request); !reflected {
			contentChanged = true
			if err := service.UpdateNormalizationRule(opCtx, request); err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Updating %s: calling UpdateNormalizationRule", normalizationRuleTypeName),
					err.Error(),
				)
				return
			}
			if value, ok := request["NormalizationSecurityDomainId"].(string); ok && value != "" {
				securityDomainID = value
			}
			updated, err := normalizationRuleWaitUpdated(opCtx, service, id, securityDomainID, request)
			if err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Reading %s: calling GetNormalizationRule", normalizationRuleTypeName),
					err.Error(),
				)
				return
			}
			rule = updated
		}
	} else if versionConfigured && normalizationRuleVersionedContentChanged(plan, current) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: normalization_rule_version conflicts with the updated rule content", normalizationRuleTypeName),
			fmt.Sprintf("normalization_rule_version is configured as %d, so the rule content cannot be updated in place: a content change publishes a new version and makes it the default. Remove normalization_rule_version to publish the new version, then configure the new version if needed.", configuredVersion),
		)
		return
	} else if reflected, _ := normalizationRuleRequestReflected(current, request); !reflected {
		contentChanged = true
		if err := service.UpdateNormalizationRule(opCtx, request); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling UpdateNormalizationRule", normalizationRuleTypeName),
				err.Error(),
			)
			return
		}

		if value, ok := request["NormalizationSecurityDomainId"].(string); ok && value != "" {
			securityDomainID = value
		}
		updated, err := normalizationRuleWaitUpdated(opCtx, service, id, securityDomainID, request)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling GetNormalizationRule", normalizationRuleTypeName),
				err.Error(),
			)
			return
		}
		rule = updated
	}

	if contentChanged && versionConfigured {
		if remoteVersion, ok := normalizationRuleRemoteVersion(rule); ok && remoteVersion != configuredVersion {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: normalization_rule_version conflicts with the updated rule content", normalizationRuleTypeName),
				fmt.Sprintf("Updating the rule content published version %d, but normalization_rule_version is configured as %d. Set normalization_rule_version to %d or omit it so the version published by the service is tracked.", remoteVersion, configuredVersion, remoteVersion),
			)
			return
		}
	}

	refreshed := normalizationRuleStateWithFormat(rule, plan.NormalizationRuleFormat)
	refreshed.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, refreshed)...)
}

func normalizationRuleConfiguredVersion(plan normalizationRuleResourceModel) (int64, bool) {
	if plan.NormalizationRuleVersion.IsNull() || plan.NormalizationRuleVersion.IsUnknown() {
		return 0, false
	}
	return plan.NormalizationRuleVersion.ValueInt64(), true
}

func normalizationRuleRemoteVersion(rule map[string]interface{}) (int64, bool) {
	version := detectionRuleInt64(rule, "NormalizationRuleVersion")
	if version.IsNull() || version.IsUnknown() {
		return 0, false
	}
	return version.ValueInt64(), true
}

// normalizationRuleVersionedContentChanged reports whether the configured rule
// content that makes the service publish a new rule version (the expression or
// format) differs from the remote rule.
func normalizationRuleVersionedContentChanged(plan normalizationRuleResourceModel, current map[string]interface{}) bool {
	if expression := plan.NormalizationRuleExpression; !expression.IsNull() && !expression.IsUnknown() {
		if existing, ok := current["NormalizationRuleExpression"].(string); !ok || existing != expression.ValueString() {
			return true
		}
	}
	if format := plan.NormalizationRuleFormat; !format.IsNull() && !format.IsUnknown() {
		if existing, ok := current["NormalizationRuleFormat"].(string); !ok || !strings.EqualFold(existing, format.ValueString()) {
			return true
		}
	}
	return false
}

// normalizationRuleVersionedContentMatchesConfiguration reports whether the
// rule fields that belong to a content snapshot (expression and format) match
// the configuration, ignoring the read-only outputs the update request carries.
func normalizationRuleVersionedContentMatchesConfiguration(rule, request map[string]interface{}) (bool, string) {
	versioned := make(map[string]interface{}, 2)
	for _, key := range []string{"NormalizationRuleExpression", "NormalizationRuleFormat"} {
		value, ok := request[key]
		if !ok {
			continue
		}
		if key == "NormalizationRuleFormat" {
			if text, isText := value.(string); isText {
				value = strings.ToLower(text)
			}
		}
		versioned[key] = value
	}
	return normalizationRuleRequestReflected(rule, versioned)
}

// normalizationRuleContentMatchesConfiguration reports whether the rule content
// matches the configured rule, ignoring the read-only outputs the update
// request carries from the previous read.
func normalizationRuleContentMatchesConfiguration(rule, request map[string]interface{}) (bool, string) {
	content := make(map[string]interface{}, len(request))
	for key, value := range request {
		switch key {
		case "OrderField", "NormalizationRuleIds":
			continue
		}
		content[key] = value
	}
	return normalizationRuleRequestReflected(rule, content)
}

func normalizationRuleVisibilityBudget(ctx context.Context, fallback time.Duration) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		return time.Until(deadline)
	}
	return fallback
}

// normalizationRuleNotFoundChecks aligns the SDK StateChangeConf not-found
// allowance with the operation deadline so a temporarily invisible rule is
// polled until the configured timeout instead of being cut off after the SDK
// default of 20 not-found checks.
func normalizationRuleNotFoundChecks(budget time.Duration) int {
	checks := int(budget/(2*time.Second)) + 2
	if checks < 21 {
		checks = 21
	}
	return checks
}

func (r *normalizationRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state normalizationRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, normalizationRuleDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()

	id := state.Id.ValueString()
	service := NewService(r.Meta())
	securityDomainID := state.NormalizationSecurityDomainId.ValueString()
	current, err := service.DescribeNormalizationRule(opCtx, id, securityDomainID)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: reading the current rule", normalizationRuleTypeName),
			err.Error(),
		)
		return
	}
	if current == nil {
		return
	}
	if value, ok := current["NormalizationSecurityDomainId"].(string); ok && value != "" {
		securityDomainID = value
	}
	if err := service.DeleteNormalizationRule(opCtx, id); err != nil {
		if normalizationRuleIsAbsent(err) {
			return
		}
		// The delete is idempotent: ask the service whether the rule is gone
		// before the error is reported.
		rule, readErr := service.DescribeNormalizationRule(opCtx, id, securityDomainID)
		if readErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling DeleteNormalizationRule", normalizationRuleTypeName),
				errs.WrapErrorf(err, "Deleting %s and checking whether it is gone failed: %s", normalizationRuleTypeName, readErr).Error(),
			)
			return
		}
		if rule == nil {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteNormalizationRule", normalizationRuleTypeName),
			err.Error(),
		)
		return
	}

	refresh := func() (interface{}, string, error) {
		rule, err := service.DescribeNormalizationRule(opCtx, id, securityDomainID)
		if err != nil {
			return nil, "present", err
		}
		if rule == nil {
			return nil, "", nil
		}
		return rule, "present", nil
	}
	stateConf := helper.BuildStateConf([]string{"present"}, []string{}, normalizationRuleVisibilityBudget(opCtx, normalizationRuleReadBudget), 0, refresh)
	stateConf.PollInterval = 2 * time.Second
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: confirming the rule is gone", normalizationRuleTypeName),
			fmt.Sprintf("The normalization rule %s was not confirmed absent after the delete call: %s", id, err),
		)
	}
}

func (r *normalizationRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func normalizationRuleWaitVisible(ctx context.Context, service *Service, id, securityDomainID string) (map[string]interface{}, diag.Diagnostics) {
	refresh := func() (interface{}, string, error) {
		rule, err := service.DescribeNormalizationRule(ctx, id, securityDomainID)
		if err != nil {
			return nil, "pending", err
		}
		if rule != nil {
			return rule, "visible", nil
		}
		return nil, "pending", nil
	}
	budget := normalizationRuleVisibilityBudget(ctx, normalizationRuleReadBudget)
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"visible"}, budget, 0, refresh)
	stateConf.PollInterval = 2 * time.Second
	stateConf.NotFoundChecks = normalizationRuleNotFoundChecks(budget)
	result, err := stateConf.WaitForStateContext(ctx)
	var diags diag.Diagnostics
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Creating %s: waiting for the rule to become visible", normalizationRuleTypeName),
			fmt.Sprintf("The created normalization rule %s could not be read back before the create timeout: %s", id, err),
		)
		return nil, diags
	}
	rule, ok := result.(map[string]interface{})
	if !ok || rule == nil {
		diags.AddError(
			fmt.Sprintf("Creating %s: waiting for the rule to become visible", normalizationRuleTypeName),
			fmt.Sprintf("The created normalization rule %s returned no usable object after the visibility wait", id),
		)
		return nil, diags
	}
	return rule, diags
}

func normalizationRuleWaitUpdated(ctx context.Context, service *Service, id, securityDomainID string, request map[string]interface{}) (map[string]interface{}, error) {
	lastMismatch := ""
	refresh := func() (interface{}, string, error) {
		rule, err := service.DescribeNormalizationRule(ctx, id, securityDomainID)
		if err != nil {
			return nil, "pending", err
		}
		if rule == nil {
			lastMismatch = fmt.Sprintf("normalization rule %s is not visible after the update", id)
			return nil, "pending", nil
		}
		reflected, mismatch := normalizationRuleRequestReflected(rule, request)
		if reflected {
			return rule, "reflected", nil
		}
		lastMismatch = mismatch
		return rule, "pending", nil
	}
	budget := normalizationRuleVisibilityBudget(ctx, 30*time.Second)
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"reflected"}, budget, 0, refresh)
	stateConf.PollInterval = 2 * time.Second
	stateConf.NotFoundChecks = normalizationRuleNotFoundChecks(budget)
	result, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		if lastMismatch != "" {
			return nil, fmt.Errorf("normalization rule %s did not reflect the update before the visibility deadline (%s): %w", id, lastMismatch, err)
		}
		return nil, fmt.Errorf("normalization rule %s did not reflect the update before the visibility deadline: %w", id, err)
	}
	rule, ok := result.(map[string]interface{})
	if !ok || rule == nil {
		return nil, fmt.Errorf("normalization rule %s returned no usable object after the update wait", id)
	}
	return rule, nil
}

func normalizationRuleWaitDefaultVersion(ctx context.Context, service *Service, id, securityDomainID string, version int64) (map[string]interface{}, error) {
	lastMismatch := ""
	refresh := func() (interface{}, string, error) {
		rule, err := service.DescribeNormalizationRule(ctx, id, securityDomainID)
		if err != nil {
			return nil, "pending", err
		}
		if rule == nil {
			lastMismatch = fmt.Sprintf("normalization rule %s is not visible after switching the default version", id)
			return nil, "pending", nil
		}
		current := detectionRuleInt64(rule, "NormalizationRuleVersion")
		if !current.IsNull() && !current.IsUnknown() && current.ValueInt64() == version {
			return rule, "switched", nil
		}
		lastMismatch = fmt.Sprintf("NormalizationRuleVersion expected %d but the service returned %s", version, current.String())
		return rule, "pending", nil
	}
	budget := normalizationRuleVisibilityBudget(ctx, 30*time.Second)
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"switched"}, budget, 0, refresh)
	stateConf.PollInterval = 2 * time.Second
	stateConf.NotFoundChecks = normalizationRuleNotFoundChecks(budget)
	result, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		if lastMismatch != "" {
			return nil, fmt.Errorf("normalization rule %s did not switch to the requested default version before the visibility deadline (%s): %w", id, lastMismatch, err)
		}
		return nil, fmt.Errorf("normalization rule %s did not switch to the requested default version before the visibility deadline: %w", id, err)
	}
	rule, ok := result.(map[string]interface{})
	if !ok || rule == nil {
		return nil, fmt.Errorf("normalization rule %s returned no usable object after the default version switch", id)
	}
	return rule, nil
}

// normalizationRuleRequestReflected compares only the request keys sent by the
// update. The service may represent a cleared description as an empty or
// absent field. When a key does not match, the returned detail names the first
// mismatch so a timeout can report what the service returned.
func normalizationRuleRequestReflected(rule map[string]interface{}, request map[string]interface{}) (bool, string) {
	mismatches := make([]string, 0)
	for key, expected := range request {
		switch key {
		case "RegionId", "Lang", "NormalizationRuleId", "NormalizationRuleIds":
			continue
		}
		if expected == nil {
			continue
		}
		actual, present := rule[key]
		if !present || actual == nil || fmt.Sprint(actual) == "" {
			if expected == "" && key == "NormalizationRuleDescription" {
				continue
			}
			if key == "ExtendContentPacked" && fmt.Sprint(expected) == normalizationRuleDefaultExtendContentPacked {
				continue
			}
			if key == "ExtendFieldStoreMode" && fmt.Sprint(expected) == normalizationRuleDefaultExtendFieldStoreMode {
				continue
			}
			mismatches = append(mismatches, fmt.Sprintf("%s expected %q but the service returned no value", key, fmt.Sprint(expected)))
			continue
		}
		actualText := fmt.Sprint(actual)
		expectedText := fmt.Sprint(expected)
		if key == "NormalizationRuleFormat" {
			if !strings.EqualFold(actualText, expectedText) {
				mismatches = append(mismatches, fmt.Sprintf("%s expected %q but the service returned %q", key, expectedText, actualText))
			}
			continue
		}
		if actualText != expectedText {
			mismatches = append(mismatches, fmt.Sprintf("%s expected %q but the service returned %q", key, expectedText, actualText))
		}
	}
	if len(mismatches) == 0 {
		return true, ""
	}
	sort.Strings(mismatches)
	return false, strings.Join(mismatches, "; ")
}

// normalizationRuleStateWithFormat builds the state from a service object. The
// service stores the rule format in lower case, so a configured value such as
// SPL is kept when it matches the stored value case-insensitively instead of
// reporting an inconsistent result after apply.
func normalizationRuleStateWithFormat(rule map[string]interface{}, preferredFormat types.String) normalizationRuleResourceModel {
	return normalizationRuleResourceModel{
		Id:                            detectionRuleString(rule, "NormalizationRuleId"),
		NormalizationRuleName:         detectionRuleString(rule, "NormalizationRuleName"),
		NormalizationRuleDescription:  detectionRuleString(rule, "NormalizationRuleDescription"),
		NormalizationRuleType:         detectionRuleString(rule, "NormalizationRuleType"),
		NormalizationRuleFormat:       normalizationRuleFormatValue(rule, preferredFormat),
		NormalizationRuleExpression:   detectionRuleString(rule, "NormalizationRuleExpression"),
		NormalizationCategoryId:       detectionRuleString(rule, "NormalizationCategoryId"),
		NormalizationSchemaId:         detectionRuleString(rule, "NormalizationSchemaId"),
		VendorId:                      detectionRuleString(rule, "VendorId"),
		ProductId:                     detectionRuleString(rule, "ProductId"),
		NormalizationRuleMode:         detectionRuleString(rule, "NormalizationRuleMode"),
		NormalizationSecurityDomainId: detectionRuleString(rule, "NormalizationSecurityDomainId"),
		ExtendContentPacked:           normalizationRuleDefaultString(rule, "ExtendContentPacked", normalizationRuleDefaultExtendContentPacked),
		ExtendFieldStoreMode:          normalizationRuleDefaultString(rule, "ExtendFieldStoreMode", normalizationRuleDefaultExtendFieldStoreMode),
		NormalizationRuleVersion:      detectionRuleInt64(rule, "NormalizationRuleVersion"),
		OrderField:                    detectionRuleString(rule, "OrderField"),
		NormalizationRuleIds:          normalizationRuleIDsValue(rule["NormalizationRuleIds"]),
		NormalizationRuleStatus:       detectionRuleString(rule, "NormalizationRuleStatus"),
		NormalizationFieldSource:      detectionRuleString(rule, "NormalizationFieldSource"),
		CreateTime:                    normalizationRuleTimestamp(rule, "CreateTime"),
		UpdateTime:                    normalizationRuleTimestamp(rule, "UpdateTime"),
	}
}

func normalizationRuleFormatValue(rule map[string]interface{}, preferred types.String) types.String {
	remote, ok := rule["NormalizationRuleFormat"].(string)
	if !ok || remote == "" {
		return types.StringNull()
	}
	if !preferred.IsNull() && !preferred.IsUnknown() && strings.EqualFold(preferred.ValueString(), remote) {
		return types.StringValue(preferred.ValueString())
	}
	return types.StringValue(remote)
}

func normalizationRuleIDsValue(raw interface{}) types.List {
	values := make([]attr.Value, 0)
	items, ok := raw.([]interface{})
	if !ok {
		return types.ListValueMust(types.StringType, values)
	}
	ids := make([]string, 0, len(items))
	for _, item := range items {
		if value, ok := item.(string); ok && value != "" {
			ids = append(ids, value)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		values = append(values, types.StringValue(id))
	}
	return types.ListValueMust(types.StringType, values)
}

func normalizationRuleDefaultString(object map[string]interface{}, key, fallback string) types.String {
	if value, ok := object[key].(string); ok && value != "" {
		return types.StringValue(value)
	}
	return types.StringValue(fallback)
}

func normalizationRuleTimestamp(object map[string]interface{}, key string) types.String {
	raw, ok := object[key]
	if !ok || raw == nil {
		return types.StringNull()
	}
	switch value := raw.(type) {
	case string:
		if strings.TrimSpace(value) == "" {
			return types.StringNull()
		}
		return types.StringValue(value)
	case float64:
		return types.StringValue(strconv.FormatInt(int64(value), 10))
	case int:
		return types.StringValue(strconv.Itoa(value))
	case int64:
		return types.StringValue(strconv.FormatInt(value, 10))
	case json.Number:
		return types.StringValue(value.String())
	default:
		return types.StringNull()
	}
}

func normalizationRuleNullUnknown(model *normalizationRuleResourceModel) {
	for _, attribute := range []*types.String{
		&model.NormalizationRuleDescription,
		&model.NormalizationRuleType,
		&model.NormalizationSecurityDomainId,
		&model.ExtendContentPacked,
		&model.ExtendFieldStoreMode,
		&model.OrderField,
		&model.NormalizationRuleStatus,
		&model.NormalizationFieldSource,
		&model.CreateTime,
		&model.UpdateTime,
	} {
		if attribute.IsUnknown() {
			*attribute = types.StringNull()
		}
	}
	if model.NormalizationRuleVersion.IsUnknown() {
		model.NormalizationRuleVersion = types.Int64Null()
	}
	if model.NormalizationRuleIds.IsUnknown() {
		model.NormalizationRuleIds = types.ListNull(types.StringType)
	}
}
