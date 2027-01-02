package threatdetection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"reflect"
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
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const (
	customCheckItemTypeName = "alicloud_threat_detection_custom_check_item"

	customCheckItemDefaultTimeout = 5 * time.Minute
	customCheckItemVisibilityWait = 30 * time.Second
	customCheckItemEmptyTextJSON  = `{"Type":"text","Value":""}`
)

var (
	_ resource.Resource                          = &customCheckItemResource{}
	_ resource.ResourceWithImportState           = &customCheckItemResource{}
	_ basetypes.StringTypable                    = customCheckItemJSONType{}
	_ basetypes.StringValuable                   = customCheckItemJSONValue{}
	_ basetypes.StringValuableWithSemanticEquals = customCheckItemJSONValue{}
)

func NewCustomCheckItemResource() resource.Resource {
	return &customCheckItemResource{}
}

type customCheckItemResource struct {
	fwadapt.ResourceBase
}

type customCheckItemResourceModel struct {
	Id                         types.String             `tfsdk:"id"`
	Timeouts                   frameworktimeouts.Value  `tfsdk:"timeouts"`
	SectionIds                 types.List               `tfsdk:"section_ids"`
	Vendor                     types.String             `tfsdk:"vendor"`
	InstanceType               types.String             `tfsdk:"instance_type"`
	InstanceSubType            types.String             `tfsdk:"instance_sub_type"`
	CheckShowName              types.String             `tfsdk:"check_show_name"`
	RiskLevel                  types.String             `tfsdk:"risk_level"`
	Status                     types.String             `tfsdk:"status"`
	Remark                     types.String             `tfsdk:"remark"`
	CheckRule                  customCheckItemJSONValue `tfsdk:"check_rule"`
	Description                types.List               `tfsdk:"description"`
	AssistInfo                 types.List               `tfsdk:"assist_info"`
	Solution                   types.List               `tfsdk:"solution"`
	ResourceDirectoryAccountId types.String             `tfsdk:"resource_directory_account_id"`
}

func customCheckItemTextObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"type":  types.StringType,
		"value": types.StringType,
	}}
}

func customCheckItemTextBlock() schema.ListNestedBlock {
	return schema.ListNestedBlock{
		Description: "A text block with a `type` and a `value`. Removing the block clears it.",
		Validators: []validator.List{
			listvalidator.SizeAtMost(1),
		},
		NestedObject: schema.NestedBlockObject{
			Attributes: map[string]schema.Attribute{
				"type": schema.StringAttribute{
					Optional:    true,
					Computed:    true,
					Default:     stringdefault.StaticString(customCheckItemTextTypeDefault),
					Description: "The text type. Only `text` is supported.",
					Validators: []validator.String{
						stringvalidator.OneOf(customCheckItemTextTypeDefault),
					},
				},
				"value": schema.StringAttribute{
					Required:    true,
					Description: "The text content.",
					Validators: []validator.String{
						stringvalidator.LengthAtLeast(1),
					},
				},
			},
		},
	}
}

// customCheckItemJSONType compares JSON rule documents semantically so the
// whitespace the service strips on read does not produce a permanent diff.
type customCheckItemJSONType struct {
	basetypes.StringType
}

type customCheckItemJSONValue struct {
	basetypes.StringValue
}

func (t customCheckItemJSONType) String() string {
	return "customCheckItemJSONType"
}

func (t customCheckItemJSONType) Equal(other attr.Type) bool {
	_, ok := other.(customCheckItemJSONType)
	return ok
}

func (t customCheckItemJSONType) ValueType(context.Context) attr.Value {
	return customCheckItemJSONValue{}
}

func (t customCheckItemJSONType) ValueFromString(_ context.Context, value basetypes.StringValue) (basetypes.StringValuable, diag.Diagnostics) {
	return customCheckItemJSONValue{StringValue: value}, nil
}

func (t customCheckItemJSONType) ValueFromTerraform(ctx context.Context, value tftypes.Value) (attr.Value, error) {
	converted, err := t.StringType.ValueFromTerraform(ctx, value)
	if err != nil {
		return nil, err
	}
	return customCheckItemJSONValue{StringValue: converted.(basetypes.StringValue)}, nil
}

func (v customCheckItemJSONValue) Type(context.Context) attr.Type {
	return customCheckItemJSONType{}
}

func (v customCheckItemJSONValue) Equal(other attr.Value) bool {
	value, ok := other.(customCheckItemJSONValue)
	return ok && v.StringValue.Equal(value.StringValue)
}

func (v customCheckItemJSONValue) StringSemanticEquals(_ context.Context, other basetypes.StringValuable) (bool, diag.Diagnostics) {
	value, ok := other.(customCheckItemJSONValue)
	if !ok || v.IsNull() || v.IsUnknown() || value.IsNull() || value.IsUnknown() {
		return false, nil
	}
	return customCheckItemJSONDocumentsEqual(v.ValueString(), value.ValueString()), nil
}

func customCheckItemJSONDocumentsEqual(left, right string) bool {
	decode := func(text string) (interface{}, bool) {
		decoder := json.NewDecoder(strings.NewReader(text))
		decoder.UseNumber()
		var document interface{}
		if err := decoder.Decode(&document); err != nil {
			return nil, false
		}
		return document, true
	}
	leftDocument, leftOK := decode(left)
	if !leftOK {
		return false
	}
	rightDocument, rightOK := decode(right)
	if !rightOK {
		return false
	}
	return reflect.DeepEqual(leftDocument, rightDocument)
}

type customCheckItemJSONValidator struct{}

func (v customCheckItemJSONValidator) Description(context.Context) string {
	return "The value must be a valid JSON document."
}

func (v customCheckItemJSONValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v customCheckItemJSONValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	var decoded map[string]interface{}
	if err := json.Unmarshal([]byte(req.ConfigValue.ValueString()), &decoded); err != nil || decoded == nil {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid JSON",
			"check_rule must be a valid JSON object.",
		)
	}
}

func customCheckItemParseResourceDirectoryAccountID(value string) (int64, error) {
	accountId, err := strconv.ParseInt(value, 10, 64)
	if err != nil || accountId <= 0 {
		return 0, fmt.Errorf("resource_directory_account_id must be a positive 64-bit integer in decimal notation, got %q", value)
	}
	if strconv.FormatInt(accountId, 10) != value {
		return 0, fmt.Errorf("resource_directory_account_id must be a canonical decimal integer string (for example \"100\"), got %q", value)
	}
	return accountId, nil
}

func customCheckItemResourceDirectoryAccountID(model customCheckItemResourceModel) (int64, bool, diag.Diagnostics) {
	var diags diag.Diagnostics
	if model.ResourceDirectoryAccountId.IsNull() || model.ResourceDirectoryAccountId.IsUnknown() {
		return 0, false, diags
	}
	accountId, err := customCheckItemParseResourceDirectoryAccountID(model.ResourceDirectoryAccountId.ValueString())
	if err != nil {
		diags.AddError("Invalid resource_directory_account_id", err.Error())
		return 0, false, diags
	}
	return accountId, true, diags
}

func customCheckItemAccountScope(model customCheckItemResourceModel) ([]int64, diag.Diagnostics) {
	accountId, configured, diags := customCheckItemResourceDirectoryAccountID(model)
	if diags.HasError() || !configured {
		return nil, diags
	}
	return []int64{accountId}, diags
}

type customCheckItemResourceDirectoryAccountIDValidator struct{}

func (customCheckItemResourceDirectoryAccountIDValidator) Description(context.Context) string {
	return "The value must be a positive canonical decimal 64-bit integer."
}

func (v customCheckItemResourceDirectoryAccountIDValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (customCheckItemResourceDirectoryAccountIDValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, err := customCheckItemParseResourceDirectoryAccountID(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid resource_directory_account_id", err.Error())
	}
}

func customCheckItemParseImportID(raw string) (string, string, bool, error) {
	parts := strings.SplitN(raw, ":", 2)
	expected := "expected `<id>` or `<id>:<resource_directory_account_id>`, got " + fmt.Sprintf("%q", raw)
	if len(parts) == 1 && parts[0] == "" {
		return "", "", false, fmt.Errorf("%s", expected)
	}
	if len(parts) == 2 && (parts[0] == "" || parts[1] == "") {
		return "", "", false, fmt.Errorf("%s; both segments must be non-empty", expected)
	}
	if _, err := strconv.ParseInt(parts[0], 10, 64); err != nil {
		return "", "", false, fmt.Errorf("invalid import ID %q: the resource id must be a decimal CheckId: %q", raw, parts[0])
	}
	if len(parts) == 1 {
		return parts[0], "", false, nil
	}
	if _, err := customCheckItemParseResourceDirectoryAccountID(parts[1]); err != nil {
		return "", "", false, fmt.Errorf("invalid import ID %q: %w", raw, err)
	}
	return parts[0], parts[1], true, nil
}

func (r *customCheckItemResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = customCheckItemTypeName
}

func (r *customCheckItemResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Threat Detection custom check item resource. The resource manages the custom check item rule, its asset scope and its policy sections.",
		Blocks: map[string]schema.Block{
			"timeouts": frameworktimeouts.Block(ctx, frameworktimeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
			"description": customCheckItemTextBlock(),
			"assist_info": customCheckItemTextBlock(),
			"solution":    customCheckItemTextBlock(),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the custom check item. It equals the `CheckId` returned by the service.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"section_ids": schema.ListAttribute{
				Required:    true,
				ElementType: types.Int64Type,
				Description: "The policy section IDs the custom check item belongs to. ListCheckItems does not return this field as a top-level attribute; the provider reconciles it against `CheckPolicies[].SectionId`: matching membership keeps the configured order, while a different remote membership (or an empty state, for example after import) stores the unique remote section IDs in ascending order so drift is visible.",
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
					listvalidator.SizeAtMost(100),
				},
			},
			"vendor": schema.StringAttribute{
				Required:    true,
				Description: "The cloud asset vendor, for example `ALIYUN`.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"instance_type": schema.StringAttribute{
				Required:    true,
				Description: "The asset type of the cloud product, for example `ECS`.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"instance_sub_type": schema.StringAttribute{
				Required:    true,
				Description: "The asset subtype of the cloud product, for example `DISK`.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"check_show_name": schema.StringAttribute{
				Required:    true,
				Description: "The display name of the custom check item.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"risk_level": schema.StringAttribute{
				Required:    true,
				Description: "The risk level of the custom check item. Valid values: `HIGH`, `MEDIUM`, `LOW`.",
				Validators: []validator.String{
					stringvalidator.OneOf("HIGH", "MEDIUM", "LOW"),
				},
			},
			"status": schema.StringAttribute{
				Required:    true,
				Description: "The status of the custom check item. Valid values: `EDIT`, `RELEASE`. UpdateCheckItem only accepts changes while the current status is `EDIT`; modifying a released item with `status = \"RELEASE\"` is rejected by the service and by a provider precondition check. Switching from `RELEASE` to `EDIT` clears all check history.",
				Validators: []validator.String{
					stringvalidator.OneOf("EDIT", "RELEASE"),
				},
			},
			"remark": schema.StringAttribute{
				Optional:    true,
				Description: "The remark of the custom check item. Removing this argument clears the remark.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"check_rule": schema.StringAttribute{
				CustomType:  customCheckItemJSONType{},
				Required:    true,
				Description: "The rule definition of the custom check item as a JSON string.",
				Validators: []validator.String{
					customCheckItemJSONValidator{},
				},
			},
			"resource_directory_account_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the member account in the resource directory (Alibaba Cloud account). The provider sends it as `ResourceDirectoryAccountId` on `CreateCheckItem`, `UpdateCheckItem`, `ListCheckItems`, and `DeleteCheckItem` requests to create and manage the custom check item in a monitored member account scope. ListCheckItems does not return this value, so the configured value is kept in state; changing or removing this argument forces a new resource. You can call `DescribeMonitorAccounts` to query monitored member accounts. When omitted, the requests run in the current account without the `ResourceDirectoryAccountId` parameter.",
				Validators: []validator.String{
					customCheckItemResourceDirectoryAccountIDValidator{},
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *customCheckItemResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan customCheckItemResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, customCheckItemDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()

	request, diagnostics := customCheckItemCreateRequest(ctx, plan)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewService(r.Meta())
	id, err := service.CreateCustomCheckItem(opCtx, request)
	if err != nil {
		if customCheckItemWriteOutcomeUnknown(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling CreateCheckItem", customCheckItemTypeName),
				fmt.Sprintf("%s. The create outcome is unknown: inspect ListCheckItems with check_show_name %q, then import the exact created ID or delete that item before retrying", err, plan.CheckShowName.ValueString()),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateCheckItem", customCheckItemTypeName),
			err.Error(),
		)
		return
	}

	// Persist the allocated identity before the read-back so a timeout or
	// cancellation does not lose the item that was already created.
	tracked := plan
	tracked.Id = types.StringValue(id)
	customCheckItemNullUnknown(&tracked)
	resp.Diagnostics.Append(resp.State.Set(ctx, tracked)...)
	if resp.Diagnostics.HasError() {
		return
	}

	scope, scopeDiagnostics := customCheckItemAccountScope(plan)
	resp.Diagnostics.Append(scopeDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	object, diagnostics := customCheckItemWaitVisible(opCtx, service, id, scope...)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	state, diagnostics := customCheckItemStateFromObject(object, &plan)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *customCheckItemResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state customCheckItemResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: missing identity", customCheckItemTypeName),
			"The resource state carries no ID.",
		)
		return
	}

	scope, scopeDiagnostics := customCheckItemAccountScope(state)
	resp.Diagnostics.Append(scopeDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	object, err := NewService(r.Meta()).DescribeCustomCheckItem(ctx, id, scope...)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListCheckItems", customCheckItemTypeName),
			err.Error(),
		)
		return
	}
	if object == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	refreshed, diagnostics := customCheckItemStateFromObject(object, &state)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, refreshed)...)
}

func (r *customCheckItemResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state customCheckItemResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	changed, changedDiagnostics := customCheckItemBusinessChanged(plan, state)
	resp.Diagnostics.Append(changedDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !changed {
		// A timeouts-only change (or a pure section_ids reorder) has no
		// remote write to send; UpdateCheckItem would be rejected for a
		// RELEASED item.
		updated := state
		updated.Timeouts = plan.Timeouts
		updated.SectionIds = plan.SectionIds
		resp.Diagnostics.Append(resp.State.Set(ctx, updated)...)
		return
	}
	if customCheckItemUpdateBlockedByRelease(plan, state) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: released custom check item", customCheckItemTypeName),
			fmt.Sprintf("UpdateCheckItem only allows changes while the custom check item is in EDIT status, and %s is RELEASE; keeping status = \"RELEASE\" is rejected by the service (CspmUpdateCheckCustomItemStatusError). Set status = \"EDIT\" in the configuration (switching from RELEASE to EDIT clears all check history), apply the change, then set status = \"RELEASE\" again.", state.Id.ValueString()),
		)
		return
	}

	updateTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, customCheckItemDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()

	id := state.Id.ValueString()
	checkId, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: invalid identity", customCheckItemTypeName),
			fmt.Sprintf("The resource state carries an invalid ID %q: %s", id, err),
		)
		return
	}

	request, diagnostics := customCheckItemUpdateRequest(ctx, plan, state, checkId)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewService(r.Meta())
	if err := service.UpdateCustomCheckItem(opCtx, request); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateCheckItem", customCheckItemTypeName),
			err.Error(),
		)
		return
	}

	scope, scopeDiagnostics := customCheckItemAccountScope(plan)
	resp.Diagnostics.Append(scopeDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	object, diagnostics := customCheckItemWaitVisible(opCtx, service, id, scope...)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	refreshed, diagnostics := customCheckItemStateFromObject(object, &plan)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, refreshed)...)
}

func (r *customCheckItemResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state customCheckItemResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, customCheckItemDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()

	id := state.Id.ValueString()
	scope, scopeDiagnostics := customCheckItemAccountScope(state)
	resp.Diagnostics.Append(scopeDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	service := NewService(r.Meta())
	if err := service.DeleteCustomCheckItem(opCtx, id, scope...); err != nil {
		// The DeleteCheckItem error table documents CspmDeleteCheckCustomItemError
		// as "the deleted custom check item does not exist", so it is the
		// idempotent NotFound case; the delete wait still confirms absence.
		if !errs.IsExpectedErrors(err, []string{customCheckItemDeleteNotFound}) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling DeleteCheckItem", customCheckItemTypeName),
				err.Error(),
			)
			return
		}
	}
	resp.Diagnostics.Append(customCheckItemWaitDeleted(opCtx, service, id, scope...)...)
}

func (r *customCheckItemResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resourceId, accountId, hasAccountId, err := customCheckItemParseImportID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID for "+customCheckItemTypeName, err.Error())
		return
	}
	if hasAccountId {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_directory_account_id"), types.StringValue(accountId))...)
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(resourceId))...)
}

// customCheckItemWriteOutcomeUnknown reports whether a create error leaves the
// remote outcome unknown. An explicit rejection answered by the service proves
// the item was not created; an undecodable response, a transport failure, an
// exhausted budget or a deadline may hide a created item.
func customCheckItemWriteOutcomeUnknown(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, errCustomCheckItemCreateOutcomeUnknown) || errors.Is(err, client.ErrUnreadableResponse) ||
		errors.Is(err, errCustomCheckItemCreateIdentityMissing) {
		return true
	}
	if errors.Is(err, client.ErrRpcRequestNotSent) || errors.Is(err, client.ErrRpcRejectedResponse) {
		return false
	}
	var sdkErr *tea.SDKError
	if errors.As(err, &sdkErr) {
		return tea.IntValue(sdkErr.StatusCode) >= 500
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return true
	}
	var timeoutErr *retry.TimeoutError
	if errors.As(err, &timeoutErr) {
		return true
	}
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

func customCheckItemNullUnknown(model *customCheckItemResourceModel) {
	for _, attribute := range []*types.String{
		&model.Id,
		&model.Vendor,
		&model.InstanceType,
		&model.InstanceSubType,
		&model.CheckShowName,
		&model.RiskLevel,
		&model.Status,
		&model.Remark,
		&model.ResourceDirectoryAccountId,
	} {
		if attribute.IsUnknown() {
			*attribute = types.StringNull()
		}
	}
	if model.CheckRule.IsUnknown() {
		model.CheckRule = customCheckItemJSONValue{StringValue: types.StringNull()}
	}
	for _, attribute := range []*types.List{
		&model.SectionIds,
		&model.Description,
		&model.AssistInfo,
		&model.Solution,
	} {
		if attribute.IsUnknown() {
			*attribute = types.ListNull(attribute.ElementType(context.Background()))
		}
	}
}

func customCheckItemWaitVisible(ctx context.Context, service *Service, id string, resourceDirectoryAccountId ...int64) (map[string]interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics
	refresh := func() (interface{}, string, error) {
		object, err := service.DescribeCustomCheckItem(ctx, id, resourceDirectoryAccountId...)
		if err != nil {
			return nil, "", err
		}
		if object != nil {
			return object, "visible", nil
		}
		return nil, "pending", nil
	}
	timeout := customCheckItemWaitBudget(ctx, customCheckItemVisibilityWait)
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"visible"}, timeout, 0, refresh)
	stateConf.PollInterval = 2 * time.Second
	result, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Reading %s: waiting for the custom check item to become visible", customCheckItemTypeName),
			fmt.Sprintf("The custom check item %s could not be read back: %s", id, err),
		)
		return nil, diags
	}
	object, ok := result.(map[string]interface{})
	if !ok || object == nil {
		diags.AddError(
			fmt.Sprintf("Reading %s: waiting for the custom check item to become visible", customCheckItemTypeName),
			fmt.Sprintf("The custom check item %s returned no usable object after the visibility wait.", id),
		)
		return nil, diags
	}
	return object, diags
}

func customCheckItemWaitDeleted(ctx context.Context, service *Service, id string, resourceDirectoryAccountId ...int64) diag.Diagnostics {
	var diags diag.Diagnostics
	refresh := func() (interface{}, string, error) {
		object, err := service.DescribeCustomCheckItem(ctx, id, resourceDirectoryAccountId...)
		if err != nil {
			return nil, "", err
		}
		if object == nil {
			return nil, "", nil
		}
		return object, "present", nil
	}
	timeout := customCheckItemWaitBudget(ctx, customCheckItemDefaultTimeout)
	stateConf := helper.BuildStateConf([]string{"present"}, []string{}, timeout, 0, refresh)
	stateConf.PollInterval = 2 * time.Second
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		diags.AddError(
			fmt.Sprintf("Deleting %s: confirming the item is gone", customCheckItemTypeName),
			fmt.Sprintf("The custom check item %s was not confirmed absent after the delete call: %s", id, err),
		)
	}
	return diags
}

func customCheckItemWaitBudget(ctx context.Context, fallback time.Duration) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining < fallback {
			return remaining
		}
	}
	return fallback
}

func customCheckItemUpdateBlockedByRelease(plan, state customCheckItemResourceModel) bool {
	return state.Status.ValueString() == "RELEASE" && plan.Status.ValueString() == "RELEASE"
}

func customCheckItemStringValue(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

func customCheckItemStringAttrChanged(plan, state types.String) bool {
	if plan.IsUnknown() || state.IsUnknown() {
		return true
	}
	if plan.IsNull() || state.IsNull() {
		return plan.IsNull() != state.IsNull()
	}
	return plan.ValueString() != state.ValueString()
}

func customCheckItemCheckRuleChanged(plan, state customCheckItemJSONValue) bool {
	if plan.IsUnknown() || state.IsUnknown() {
		return true
	}
	if plan.IsNull() || state.IsNull() {
		return plan.IsNull() != state.IsNull()
	}
	return !customCheckItemJSONDocumentsEqual(plan.ValueString(), state.ValueString())
}

type customCheckItemTextComparable struct {
	present  bool
	textType string
	value    string
}

func customCheckItemTextComparableValue(value types.List) (customCheckItemTextComparable, diag.Diagnostics) {
	var diags diag.Diagnostics
	if value.IsNull() || value.IsUnknown() {
		return customCheckItemTextComparable{}, diags
	}
	elements := value.Elements()
	if len(elements) == 0 {
		return customCheckItemTextComparable{}, diags
	}
	object, ok := elements[0].(types.Object)
	if !ok {
		diags.AddError("Invalid text block", "Expected a text object inside the configured block.")
		return customCheckItemTextComparable{}, diags
	}
	attributes := object.Attributes()
	textType := customCheckItemTextTypeDefault
	if raw, ok := attributes["type"].(types.String); ok && !raw.IsNull() && !raw.IsUnknown() && raw.ValueString() != "" {
		textType = raw.ValueString()
	}
	textValue := ""
	if raw, ok := attributes["value"].(types.String); ok && !raw.IsNull() && !raw.IsUnknown() {
		textValue = raw.ValueString()
	}
	if textValue == "" {
		return customCheckItemTextComparable{}, diags
	}
	return customCheckItemTextComparable{present: true, textType: textType, value: textValue}, diags
}

func customCheckItemTextBlockChanged(plan, state types.List) (bool, diag.Diagnostics) {
	var diags diag.Diagnostics
	if plan.IsUnknown() || state.IsUnknown() {
		return true, diags
	}
	planValue, planDiags := customCheckItemTextComparableValue(plan)
	stateValue, stateDiags := customCheckItemTextComparableValue(state)
	diags.Append(planDiags...)
	diags.Append(stateDiags...)
	if diags.HasError() {
		return false, diags
	}
	return planValue != stateValue, diags
}

func customCheckItemInt64Elements(list types.List) []int64 {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	elements := list.Elements()
	ids := make([]int64, 0, len(elements))
	for _, element := range elements {
		value, ok := element.(types.Int64)
		if !ok || value.IsNull() || value.IsUnknown() {
			continue
		}
		ids = append(ids, value.ValueInt64())
	}
	return ids
}

func customCheckItemInt64SetEqual(left, right []int64) bool {
	leftSet := make(map[int64]struct{}, len(left))
	for _, id := range left {
		leftSet[id] = struct{}{}
	}
	rightSet := make(map[int64]struct{}, len(right))
	for _, id := range right {
		rightSet[id] = struct{}{}
	}
	if len(leftSet) != len(rightSet) {
		return false
	}
	for id := range leftSet {
		if _, ok := rightSet[id]; !ok {
			return false
		}
	}
	return true
}

func customCheckItemSectionIdsChanged(plan, state types.List) bool {
	if plan.IsUnknown() || state.IsUnknown() {
		return true
	}
	return !customCheckItemInt64SetEqual(customCheckItemInt64Elements(plan), customCheckItemInt64Elements(state))
}

// customCheckItemBusinessChanged reports whether plan differs from state on any
// attribute sent to UpdateCheckItem. section_ids compares membership because
// the API ignores order, and check_rule compares JSON semantically.
func customCheckItemBusinessChanged(plan, state customCheckItemResourceModel) (bool, diag.Diagnostics) {
	var diags diag.Diagnostics
	for _, pair := range [][2]types.String{
		{plan.Vendor, state.Vendor},
		{plan.InstanceType, state.InstanceType},
		{plan.InstanceSubType, state.InstanceSubType},
		{plan.CheckShowName, state.CheckShowName},
		{plan.RiskLevel, state.RiskLevel},
		{plan.Status, state.Status},
	} {
		if customCheckItemStringAttrChanged(pair[0], pair[1]) {
			return true, diags
		}
	}
	if plan.Remark.IsUnknown() || state.Remark.IsUnknown() {
		return true, diags
	}
	if customCheckItemStringValue(plan.Remark) != customCheckItemStringValue(state.Remark) {
		return true, diags
	}
	if customCheckItemCheckRuleChanged(plan.CheckRule, state.CheckRule) {
		return true, diags
	}
	for _, pair := range [][2]types.List{
		{plan.Description, state.Description},
		{plan.AssistInfo, state.AssistInfo},
		{plan.Solution, state.Solution},
	} {
		changed, blockDiags := customCheckItemTextBlockChanged(pair[0], pair[1])
		diags.Append(blockDiags...)
		if diags.HasError() {
			return false, diags
		}
		if changed {
			return true, diags
		}
	}
	return customCheckItemSectionIdsChanged(plan.SectionIds, state.SectionIds), diags
}

func customCheckItemCreateRequest(ctx context.Context, plan customCheckItemResourceModel) (map[string]interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics
	request := map[string]interface{}{}

	var sectionIds []int64
	diags.Append(plan.SectionIds.ElementsAs(ctx, &sectionIds, false)...)
	if diags.HasError() {
		return nil, diags
	}
	request["SectionIds"] = sectionIds
	request["Vendor"] = plan.Vendor.ValueString()
	request["InstanceType"] = plan.InstanceType.ValueString()
	request["InstanceSubType"] = plan.InstanceSubType.ValueString()
	request["CheckShowName"] = plan.CheckShowName.ValueString()
	request["RiskLevel"] = plan.RiskLevel.ValueString()
	request["Status"] = plan.Status.ValueString()
	request["CheckRule"] = plan.CheckRule.ValueString()
	if !plan.Remark.IsNull() && !plan.Remark.IsUnknown() {
		request["Remark"] = plan.Remark.ValueString()
	}
	for key, value := range map[string]types.List{
		"Description": plan.Description,
		"AssistInfo":  plan.AssistInfo,
		"Solution":    plan.Solution,
	} {
		encoded, present, blockDiags := customCheckItemTextJSON(value)
		diags.Append(blockDiags...)
		if diags.HasError() {
			return nil, diags
		}
		if present {
			request[key] = encoded
		}
	}
	accountId, hasAccountId, accountDiags := customCheckItemResourceDirectoryAccountID(plan)
	diags.Append(accountDiags...)
	if diags.HasError() {
		return nil, diags
	}
	if hasAccountId {
		request["ResourceDirectoryAccountId"] = accountId
	}
	return request, diags
}

func customCheckItemUpdateRequest(ctx context.Context, plan, state customCheckItemResourceModel, checkId int64) (map[string]interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics
	request := map[string]interface{}{
		"CheckId": checkId,
	}

	var sectionIds []int64
	diags.Append(plan.SectionIds.ElementsAs(ctx, &sectionIds, false)...)
	if diags.HasError() {
		return nil, diags
	}
	request["SectionIds"] = sectionIds
	request["Vendor"] = plan.Vendor.ValueString()
	request["InstanceType"] = plan.InstanceType.ValueString()
	request["InstanceSubType"] = plan.InstanceSubType.ValueString()
	request["CheckShowName"] = plan.CheckShowName.ValueString()
	request["RiskLevel"] = plan.RiskLevel.ValueString()
	request["Status"] = plan.Status.ValueString()
	request["CheckRule"] = plan.CheckRule.ValueString()
	if !plan.Remark.IsNull() && !plan.Remark.IsUnknown() {
		request["Remark"] = plan.Remark.ValueString()
	} else if !state.Remark.IsNull() && !state.Remark.IsUnknown() && state.Remark.ValueString() != "" {
		request["Remark"] = ""
	}
	for key, values := range map[string][2]types.List{
		"Description": {plan.Description, state.Description},
		"AssistInfo":  {plan.AssistInfo, state.AssistInfo},
		"Solution":    {plan.Solution, state.Solution},
	} {
		encoded, present, blockDiags := customCheckItemTextJSON(values[0])
		diags.Append(blockDiags...)
		if diags.HasError() {
			return nil, diags
		}
		if present {
			request[key] = encoded
			continue
		}
		if !values[1].IsNull() && !values[1].IsUnknown() && len(values[1].Elements()) > 0 {
			request[key] = customCheckItemEmptyTextJSON
		}
	}
	accountId, hasAccountId, accountDiags := customCheckItemResourceDirectoryAccountID(plan)
	diags.Append(accountDiags...)
	if diags.HasError() {
		return nil, diags
	}
	if hasAccountId {
		request["ResourceDirectoryAccountId"] = accountId
	}
	return request, diags
}

func customCheckItemTextJSON(value types.List) (string, bool, diag.Diagnostics) {
	var diags diag.Diagnostics
	if value.IsNull() || value.IsUnknown() {
		return "", false, diags
	}
	elements := value.Elements()
	if len(elements) == 0 {
		return "", false, diags
	}
	object, ok := elements[0].(types.Object)
	if !ok {
		diags.AddError("Invalid text block", "Expected a text object inside the configured block.")
		return "", false, diags
	}
	attributes := object.Attributes()
	textType := customCheckItemTextTypeDefault
	if raw, ok := attributes["type"].(types.String); ok && !raw.IsNull() && !raw.IsUnknown() && raw.ValueString() != "" {
		textType = raw.ValueString()
	}
	textValue := ""
	if raw, ok := attributes["value"].(types.String); ok && !raw.IsNull() && !raw.IsUnknown() {
		textValue = raw.ValueString()
	}
	if textValue == "" {
		return "", false, diags
	}
	encoded, err := json.Marshal(map[string]string{"Type": textType, "Value": textValue})
	if err != nil {
		diags.AddError("Invalid text block", err.Error())
		return "", false, diags
	}
	return string(encoded), true, diags
}

func customCheckItemTextListFromObject(value interface{}) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics
	objectType := customCheckItemTextObjectType()
	if value == nil {
		return types.ListNull(objectType), diags
	}
	object, ok := value.(map[string]interface{})
	if !ok {
		if encoded, isString := value.(string); isString && encoded != "" {
			var decoded map[string]interface{}
			if err := json.Unmarshal([]byte(encoded), &decoded); err != nil {
				diags.AddError("Reading custom check item text block", fmt.Sprintf("The service returned an undecodable text block: %s", err))
				return types.ListNull(objectType), diags
			}
			object = decoded
		} else {
			return types.ListNull(objectType), diags
		}
	}
	textType, _ := object["Type"].(string)
	if textType == "" {
		textType = customCheckItemTextTypeDefault
	}
	textValue, _ := object["Value"].(string)
	if textValue == "" {
		return types.ListNull(objectType), diags
	}
	element := types.ObjectValueMust(objectType.AttrTypes, map[string]attr.Value{
		"type":  types.StringValue(textType),
		"value": types.StringValue(textValue),
	})
	return types.ListValueMust(objectType, []attr.Value{element}), diags
}

func customCheckItemStateFromObject(object map[string]interface{}, prior *customCheckItemResourceModel) (customCheckItemResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	state := customCheckItemResourceModel{
		Id:                         types.StringValue(customCheckItemIdString(object["CheckId"])),
		Timeouts:                   prior.Timeouts,
		SectionIds:                 customCheckItemSectionIdsFromObject(object, prior.SectionIds),
		Vendor:                     customCheckItemResponseString(object, "Vendor"),
		InstanceType:               customCheckItemResponseString(object, "InstanceType"),
		InstanceSubType:            customCheckItemResponseString(object, "InstanceSubType"),
		CheckShowName:              customCheckItemResponseString(object, "CheckShowName"),
		RiskLevel:                  customCheckItemResponseString(object, "RiskLevel"),
		Status:                     customCheckItemResponseString(object, "Status"),
		Remark:                     customCheckItemOptionalResponseString(object, "Remark"),
		CheckRule:                  customCheckItemJSONValue{StringValue: customCheckItemResponseString(object, "CheckRule")},
		ResourceDirectoryAccountId: prior.ResourceDirectoryAccountId,
	}
	var descriptionDiags, assistInfoDiags, solutionDiags diag.Diagnostics
	state.Description, descriptionDiags = customCheckItemTextListFromObject(object["Description"])
	state.AssistInfo, assistInfoDiags = customCheckItemTextListFromObject(object["AssistInfo"])
	state.Solution, solutionDiags = customCheckItemTextListFromObject(object["Solution"])
	diags.Append(descriptionDiags...)
	diags.Append(assistInfoDiags...)
	diags.Append(solutionDiags...)
	return state, diags
}

func customCheckItemSectionIdsFromPolicies(object map[string]interface{}) ([]int64, bool) {
	raw, present := object["CheckPolicies"]
	if !present || raw == nil {
		return nil, false
	}
	entries, ok := raw.([]interface{})
	if !ok {
		return nil, false
	}
	idSet := make(map[int64]struct{})
	for _, entry := range entries {
		policy, ok := entry.(map[string]interface{})
		if !ok {
			continue
		}
		if id, ok := customCheckItemInt64Value(policy["SectionId"]); ok {
			idSet[id] = struct{}{}
		}
	}
	ids := make([]int64, 0, len(idSet))
	for id := range idSet {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids, true
}

func customCheckItemSectionIdsList(ids []int64) types.List {
	if len(ids) == 0 {
		return types.ListNull(types.Int64Type)
	}
	elements := make([]attr.Value, len(ids))
	for index, id := range ids {
		elements[index] = types.Int64Value(id)
	}
	return types.ListValueMust(types.Int64Type, elements)
}

// customCheckItemSectionIdsFromObject reconciles section_ids with the policy
// sections returned by ListCheckItems. Matching membership keeps the configured
// order from prior; a different remote membership (including an empty one) or
// an empty prior (for example after an import) stores the remote IDs in
// ascending order so remote drift is visible.
func customCheckItemSectionIdsFromObject(object map[string]interface{}, prior types.List) types.List {
	remoteIds, remoteKnown := customCheckItemSectionIdsFromPolicies(object)
	priorIds := customCheckItemInt64Elements(prior)
	if len(priorIds) > 0 {
		if !remoteKnown || customCheckItemInt64SetEqual(priorIds, remoteIds) {
			return prior
		}
	}
	if !remoteKnown {
		return types.ListNull(types.Int64Type)
	}
	return customCheckItemSectionIdsList(remoteIds)
}

func customCheckItemResponseString(object map[string]interface{}, key string) types.String {
	if value, ok := object[key].(string); ok {
		return types.StringValue(value)
	}
	return types.StringNull()
}

func customCheckItemOptionalResponseString(object map[string]interface{}, key string) types.String {
	if value, ok := object[key].(string); ok && value != "" {
		return types.StringValue(value)
	}
	return types.StringNull()
}
