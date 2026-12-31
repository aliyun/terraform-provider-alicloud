package threatdetection

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	sdkerrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	vulAutoConfigTypeName = "alicloud_threat_detection_vul_auto_config"

	vulAutoConfigProduct    = "Sas"
	vulAutoConfigAPIVersion = "2018-12-03"

	vulAutoConfigActionUpsert   = "AddOrUpdateAutoFixConfig"
	vulAutoConfigActionDescribe = "DescribeAutoFixConfig"
	vulAutoConfigActionStatus   = "UpdateAutoFixConfigStatus"

	vulAutoConfigDefaultTimeout = 5 * time.Minute
	vulAutoConfigReadTimeout    = 5 * time.Minute

	vulAutoConfigRulesRemovedMessage = "Removing `rules` is not supported: AddOrUpdateAutoFixConfig has no clear operation and omits Rules when the list is absent. Keep the rules configured or replace them with a non-empty list."
)

var (
	_ resource.Resource                = &vulAutoConfigResource{}
	_ resource.ResourceWithImportState = &vulAutoConfigResource{}
	_ resource.ResourceWithModifyPlan  = &vulAutoConfigResource{}
)

// NewVulAutoConfigResource returns the Threat Detection automatic vulnerability
// fixing configuration resource.
func NewVulAutoConfigResource() resource.Resource {
	return &vulAutoConfigResource{}
}

type vulAutoConfigResource struct {
	fwadapt.ResourceBase
}

type vulAutoConfigRulePayload struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

var vulAutoConfigRuleAttrTypes = map[string]attr.Type{
	"type": types.StringType,
	"name": types.StringType,
}

var vulAutoConfigRuleObjectType = types.ObjectType{AttrTypes: vulAutoConfigRuleAttrTypes}

type vulAutoConfigResourceModel struct {
	Id              types.String   `tfsdk:"id"`
	Timeouts        timeouts.Value `tfsdk:"timeouts"`
	Type            types.String   `tfsdk:"type"`
	StartTime       types.Int64    `tfsdk:"start_time"`
	PeriodUnit      types.String   `tfsdk:"period_unit"`
	Necessity       types.String   `tfsdk:"necessity"`
	TargetStartTime types.Int64    `tfsdk:"target_start_time"`
	AllUuid         types.Int64    `tfsdk:"all_uuid"`
	NeedSnapshot    types.Int64    `tfsdk:"need_snapshot"`
	SnapshotName    types.String   `tfsdk:"snapshot_name"`
	SnapshotTime    types.Int64    `tfsdk:"snapshot_time"`
	TargetEndTime   types.Int64    `tfsdk:"target_end_time"`
	Enable          types.Int64    `tfsdk:"enable"`
	Rules           types.List     `tfsdk:"rules"`
	Lang            types.String   `tfsdk:"lang"`
	RegionId        types.String   `tfsdk:"region_id"`
}

func (r *vulAutoConfigResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = vulAutoConfigTypeName
}

func (r *vulAutoConfigResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Threat Detection automatic vulnerability fixing configuration resource. The configuration is created and updated in place with AddOrUpdateAutoFixConfig; changing only enable calls UpdateAutoFixConfigStatus. The service keeps one automatic fixing configuration, so creating the resource updates the existing configuration and adopts its ConfigId. The service has no delete operation, so destroying the resource only removes it from the Terraform state and leaves the configuration in the account.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the automatic vulnerability fixing configuration, which is the ConfigId returned by the service.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseNonNullStateForUnknown(),
				},
			},
			"type": schema.StringAttribute{
				Required:    true,
				Description: "The type of the automatic vulnerability fixing task. Valid values: `cron` (periodic task) and `once` (single task).",
				Validators: []validator.String{
					stringvalidator.OneOf("cron", "once"),
				},
			},
			"start_time": schema.Int64Attribute{
				Required:    true,
				Description: "The start time of the task, as a Unix timestamp in milliseconds aligned to whole seconds (a multiple of 1000), because the service stores the value with second precision.",
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
					vulAutoConfigStartTimeValidator{},
				},
			},
			"period_unit": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The unit of the fixing interval. Valid values: `day` and `week`. Defaults to `day` on the service side. Removing this argument retains the last applied value.",
				Validators: []validator.String{
					stringvalidator.OneOf("day", "week"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseNonNullStateForUnknown(),
				},
			},
			"necessity": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The vulnerability severity levels to fix, as a comma-separated list. Valid values: `asap` (high), `later` (medium) and `nntf` (low), for example `asap,later`. Configure at least one of `necessity` or `rules` (both may be set) when creating the resource or when an update sends `AddOrUpdateAutoFixConfig`; changing only `enable` or `lang` does not require them. Removing this argument retains the last applied value.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					vulAutoConfigNecessityValidator{},
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseNonNullStateForUnknown(),
				},
			},
			"target_start_time": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The start hour of the daily execution window. Valid values: `0` to `24`. Defaults to `0`. Removing this argument retains the last applied value.",
				Validators: []validator.Int64{
					int64validator.Between(0, 24),
				},
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseNonNullStateForUnknown(),
				},
			},
			"all_uuid": schema.Int64Attribute{
				Required:    true,
				Description: "Whether the configuration applies to all assets. Valid values: `0` (no) and `1` (yes). AddOrUpdateAutoFixConfig carries no asset list, so use `1` to apply the configuration to all assets.",
				Validators: []validator.Int64{
					int64validator.OneOf(0, 1),
				},
			},
			"need_snapshot": schema.Int64Attribute{
				Required:    true,
				Description: "Whether to create a snapshot before fixing. Valid values: `0` (no) and `1` (yes).",
				Validators: []validator.Int64{
					int64validator.OneOf(0, 1),
				},
			},
			"snapshot_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The name of the snapshot created before fixing. Removing this argument retains the last applied value.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.RegexMatches(regexp.MustCompile(`^\S(?:.*\S)?$`), "must not be empty or have leading or trailing whitespace"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseNonNullStateForUnknown(),
				},
			},
			"snapshot_time": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The retention period of the snapshot created before fixing, in days. Removing this argument retains the last applied value.",
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseNonNullStateForUnknown(),
				},
			},
			"target_end_time": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The end hour of the daily execution window. Valid values: `0` to `24`. Defaults to `24`. Removing this argument retains the last applied value.",
				Validators: []validator.Int64{
					int64validator.Between(0, 24),
				},
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseNonNullStateForUnknown(),
				},
			},
			"enable": schema.Int64Attribute{
				Required:    true,
				Description: "Whether the configuration is enabled. Valid values: `0` (disabled) and `1` (enabled). Changing only this argument calls UpdateAutoFixConfigStatus; changing only `lang` sends no write request; any other change is sent with AddOrUpdateAutoFixConfig together with this value.",
				Validators: []validator.Int64{
					int64validator.OneOf(0, 1),
				},
			},
			"rules": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: vulAutoConfigRuleObjectType,
				Description: "The vulnerability rules to fix. Each element has `type` and `name` (the vulnerability name), for example a rule with `type = \"cve\"` and `name = \"CVE-2021-44228\"`. This resource supports only `cve` rules. Other response, imported, or planned rule types fail explicitly because safe round-trip is not guaranteed for them. Configure at least one of `rules` or `necessity` (both may be set) when creating the resource or when an update sends `AddOrUpdateAutoFixConfig`; changing only `enable` or `lang` does not require them. The service returns the rules in `DescribeAutoFixConfig` and the provider refreshes them into state, so external changes are detected as drift and importing a configuration restores its rules. Rule order is significant and reordering the list sends an update. Removing this argument retains the last applied rules.",
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
					vulAutoConfigRulesValidator{},
				},
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseNonNullStateForUnknown(),
				},
			},
			"lang": schema.StringAttribute{
				Optional:    true,
				Description: "The language of the read request. Valid values: `zh` and `en`. The service does not store or return this value; it only selects the language of the DescribeAutoFixConfig request.",
				Validators: []validator.String{
					stringvalidator.OneOf("zh", "en"),
				},
			},
			"region_id": schema.StringAttribute{
				Computed:    true,
				Description: "The region ID of the configuration, equal to the region of the provider configuration.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseNonNullStateForUnknown(),
				},
			},
		},
	}
}

// vulAutoConfigSelectionError returns a diagnostic message when an
// AddOrUpdateAutoFixConfig request would send neither rules nor necessity,
// which the service rejects with ParameterInvalid ("rules is null").
func vulAutoConfigSelectionError(plan *vulAutoConfigResourceModel, strictUnknown bool) string {
	if !strictUnknown && (plan.Rules.IsUnknown() || plan.Necessity.IsUnknown()) {
		return ""
	}
	rulesEmpty := plan.Rules.IsNull() || plan.Rules.IsUnknown() || len(plan.Rules.Elements()) == 0
	necessityEmpty := plan.Necessity.IsNull() || plan.Necessity.IsUnknown() || strings.TrimSpace(plan.Necessity.ValueString()) == ""
	if rulesEmpty && necessityEmpty {
		return "Configure at least one of `rules` or `necessity` (both may be set): AddOrUpdateAutoFixConfig rejects requests with neither field (`ParameterInvalid`: `rules is null`)."
	}
	return ""
}

// ModifyPlan rejects create plans and update plans that send
// AddOrUpdateAutoFixConfig without rules or necessity before any API call.
// Changing only enable uses UpdateAutoFixConfigStatus and changing only lang
// sends no upsert, so neither requires a selection.
func (r *vulAutoConfigResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	if req.State.Raw.IsNull() {
		var config vulAutoConfigResourceModel
		resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if message := vulAutoConfigSelectionError(&config, false); message != "" {
			resp.Diagnostics.AddAttributeError(path.Root("rules"), "Missing vulnerability selection", message)
		}
		return
	}
	var config, plan, state vulAutoConfigResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if otherChanged, _ := vulAutoConfigChanges(&plan, &state); otherChanged {
		if err := vulAutoConfigUnsupportedRuleType(plan.Rules); err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("rules"), "Unsupported rules type", err.Error())
			return
		}
		if vulAutoConfigRulesRemoved(&plan, &state) {
			resp.Diagnostics.AddAttributeError(path.Root("rules"), "Cannot remove rules", vulAutoConfigRulesRemovedMessage)
			return
		}
		if config.Rules.IsUnknown() || config.Necessity.IsUnknown() {
			return
		}
		if message := vulAutoConfigSelectionError(&plan, true); message != "" {
			resp.Diagnostics.AddAttributeError(path.Root("rules"), "Missing vulnerability selection", message)
		}
	}
}

func (r *vulAutoConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config vulAutoConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if message := vulAutoConfigSelectionError(&config, false); message != "" {
		resp.Diagnostics.AddAttributeError(path.Root("rules"), "Missing vulnerability selection", message)
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, vulAutoConfigDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	action := vulAutoConfigActionUpsert
	request, err := vulAutoConfigUpsertRequest(&plan, "")
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("rules"), "Unsupported rules type", err.Error())
		return
	}
	clientToken := helper.BuildClientToken(action)
	request["ClientToken"] = clientToken

	var response map[string]interface{}
	id := ""
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			if ctxErr := opCtx.Err(); ctxErr != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: calling %s", vulAutoConfigTypeName, action),
					fmt.Sprintf("%s; the previous idempotent request (ClientToken %s) may already have updated the shared configuration, so re-run terraform apply to adopt it", ctxErr.Error(), clientToken),
				)
				return
			}
			if time.Until(deadline) <= 0 {
				break
			}
		}
		response, err = vulAutoConfigCall(opCtx, r.Meta(), action, request, deadline, helper.DefaultWritePolicy())
		if err != nil {
			message := err.Error()
			if attempt > 0 {
				message += fmt.Sprintf("; the previous idempotent request (ClientToken %s) may already have updated the shared configuration, so re-run terraform apply to adopt it", clientToken)
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling %s", vulAutoConfigTypeName, action),
				message,
			)
			return
		}
		if id = vulAutoConfigCreatedID(response); id != "" {
			break
		}
	}
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: parsing ConfigId from %s response", vulAutoConfigTypeName, action),
			fmt.Sprintf("the service accepted the request (ClientToken %s) but returned no ConfigId after replaying the same idempotent request; the shared configuration may have been updated but is not tracked in Terraform state. Re-run terraform apply to adopt the configuration once the response contains ConfigId: %v", clientToken, tfclient.RedactLogValue(response)),
		)
		return
	}

	// Persist the created identity before the read-back so a failed read does not
	// lose the configuration that already exists remotely.
	tracked := plan
	vulAutoConfigNullUnknown(&tracked)
	tracked.Id = types.StringValue(id)
	resp.Diagnostics.Append(resp.State.Set(ctx, &tracked)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := r.waitVulAutoConfig(opCtx, id, plan.Lang.ValueString(), deadline, &plan, true)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create", vulAutoConfigTypeName),
			err.Error(),
		)
		return
	}

	state := vulAutoConfigState(object, &plan, r.Meta(), id)
	state.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *vulAutoConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state vulAutoConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	readCtx, cancel := context.WithTimeout(ctx, vulAutoConfigReadTimeout)
	defer cancel()
	deadline, _ := readCtx.Deadline()

	object, err := vulAutoConfigDescribe(readCtx, r.Meta(), id, state.Lang.ValueString(), deadline)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", vulAutoConfigTypeName, vulAutoConfigActionDescribe),
			err.Error(),
		)
		return
	}
	if object == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	model := vulAutoConfigState(object, &state, r.Meta(), id)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *vulAutoConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state vulAutoConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, vulAutoConfigDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	id := state.Id.ValueString()
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: missing id", vulAutoConfigTypeName),
			"the resource state has no id",
		)
		return
	}

	otherChanged, enableChanged := vulAutoConfigChanges(&plan, &state)
	if otherChanged {
		if vulAutoConfigRulesRemoved(&plan, &state) {
			resp.Diagnostics.AddAttributeError(path.Root("rules"), "Cannot remove rules", vulAutoConfigRulesRemovedMessage)
			return
		}
		if message := vulAutoConfigSelectionError(&plan, true); message != "" {
			resp.Diagnostics.AddAttributeError(path.Root("rules"), "Missing vulnerability selection", message)
			return
		}
		action := vulAutoConfigActionUpsert
		request, err := vulAutoConfigUpsertRequest(&plan, id)
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("rules"), "Unsupported rules type", err.Error())
			return
		}
		request["ClientToken"] = helper.BuildClientToken(action)
		if _, err := vulAutoConfigCall(opCtx, r.Meta(), action, request, deadline, helper.DefaultWritePolicy()); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling %s", vulAutoConfigTypeName, action),
				err.Error(),
			)
			return
		}
	} else if enableChanged {
		request := map[string]interface{}{
			"ConfigId": id,
			"Enable":   plan.Enable.ValueInt64(),
		}
		if _, err := vulAutoConfigCall(opCtx, r.Meta(), vulAutoConfigActionStatus, request, deadline, helper.DefaultWritePolicy()); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling %s", vulAutoConfigTypeName, vulAutoConfigActionStatus),
				err.Error(),
			)
			return
		}
	}

	object, err := r.waitVulAutoConfig(opCtx, id, plan.Lang.ValueString(), deadline, &plan, false)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update", vulAutoConfigTypeName),
			err.Error(),
		)
		return
	}

	model := vulAutoConfigState(object, &plan, r.Meta(), id)
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// Delete only removes the resource from the Terraform state: the service
// exposes no delete operation for VulAutoConfig.
func (r *vulAutoConfigResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	log.Printf("[WARN] Cannot destroy resource %s. Terraform will remove this resource from the state file, however the configuration may remain in the account.", vulAutoConfigTypeName)
}

func (r *vulAutoConfigResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *vulAutoConfigResource) waitVulAutoConfig(ctx context.Context, id, lang string, deadline time.Time, plan *vulAutoConfigResourceModel, allowNotFound bool) (map[string]interface{}, error) {
	stateConf := helper.BuildStateConf(
		[]string{"Pending"},
		[]string{"Converged"},
		time.Until(deadline),
		0,
		func() (interface{}, string, error) {
			if err := ctx.Err(); err != nil {
				return nil, "", err
			}
			object, err := vulAutoConfigDescribe(ctx, r.Meta(), id, lang, deadline)
			if err != nil {
				if errs.IsProviderNotFound(err) {
					if !allowNotFound {
						return nil, "", fmt.Errorf("configuration %s no longer exists; remove it from state and re-apply", id)
					}
					return map[string]interface{}{"ConfigId": id}, "Pending", nil
				}
				return nil, "", err
			}
			if object == nil {
				if !allowNotFound {
					return nil, "", fmt.Errorf("configuration %s no longer exists; remove it from state and re-apply", id)
				}
				return map[string]interface{}{"ConfigId": id}, "Pending", nil
			}
			if !vulAutoConfigMatchesPlan(object, plan) {
				return map[string]interface{}{"ConfigId": id}, "Pending", nil
			}
			return object, "Converged", nil
		},
	)
	result, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	object, ok := result.(map[string]interface{})
	if !ok || object == nil || strings.TrimSpace(vulAutoConfigString(object, "ConfigId")) == "" {
		return nil, fmt.Errorf("the configuration %s is not readable from %s", id, vulAutoConfigActionDescribe)
	}
	return object, nil
}

func vulAutoConfigCall(ctx context.Context, client *tfclient.AliyunClient, action string, request map[string]interface{}, deadline time.Time, policy helper.RetryPolicy) (map[string]interface{}, error) {
	budget := time.Until(deadline)
	if budget <= 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("no time left to call %s", action)
	}
	response, err := helper.RetryWithPolicy(ctx, budget, policy, func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPostWithContext(ctx, vulAutoConfigProduct, vulAutoConfigAPIVersion, action, nil, request)
	})
	logs.AddDebug(action, tfclient.RedactLogValue(response), tfclient.RedactLogValue(request))
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, vulAutoConfigTypeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	if err := vulAutoConfigEnvelopeError(action, response); err != nil {
		return nil, err
	}
	return response, nil
}

// vulAutoConfigRedactedDiagnostic formats only redacted response fields for
// Terraform diagnostics, matching the debug logging policy of the shared client.
func vulAutoConfigRedactedDiagnostic(response map[string]interface{}) string {
	redacted, ok := tfclient.RedactLogValue(response).(map[string]interface{})
	if !ok {
		return "response unavailable"
	}
	return fmt.Sprintf("Code=%v Message=%v", redacted["Code"], redacted["Message"])
}

// vulAutoConfigEnvelopeError applies one success rule to read and write
// responses: an explicit Success=false and any non-empty Code other than 200
// are failures; a 2xx body with no explicit failure marker (such as a missing
// Success/Code or a string Success="true") is accepted, matching the shared
// transport success semantics.
func vulAutoConfigEnvelopeError(action string, response map[string]interface{}) error {
	if response == nil {
		return fmt.Errorf("%s returned an empty response", action)
	}
	codeRaw, hasCode := response["Code"]
	if !hasCode {
		codeRaw, hasCode = response["code"]
	}
	code := ""
	if hasCode && codeRaw != nil {
		code = strings.TrimSpace(fmt.Sprint(codeRaw))
	}
	if hasCode && code != "" && code != "200" {
		return fmt.Errorf("%s returned a non-success Code (%s)", action, vulAutoConfigRedactedDiagnostic(response))
	}
	success, hasSuccess := vulAutoConfigResponseSuccess(response)
	if hasSuccess && !success {
		return fmt.Errorf("%s returned Success=false (%s)", action, vulAutoConfigRedactedDiagnostic(response))
	}
	return nil
}

func vulAutoConfigResponseSuccess(response map[string]interface{}) (bool, bool) {
	raw, ok := response["Success"]
	if !ok {
		raw, ok = response["success"]
	}
	if !ok {
		return false, false
	}
	if value, ok := raw.(bool); ok {
		return value, true
	}
	if value, ok := raw.(string); ok {
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "true":
			return true, true
		case "false":
			return false, true
		}
	}
	return false, true
}

// vulAutoConfigNotFound reports whether err is a declarative or typed
// not-found response for the described configuration. It checks the explicit
// business codes and typed HTTP 404 representations instead of substring
// matching the whole error payload.
func vulAutoConfigNotFound(err error) bool {
	if err == nil {
		return false
	}
	if errs.IsProviderNotFound(err) {
		return true
	}
	root := err
	for {
		var complexErr *errs.ComplexError
		if !stderrors.As(root, &complexErr) || complexErr.Cause == nil {
			break
		}
		root = complexErr.Cause
	}
	if errs.IsTypedNotFound(root) || errs.IsResponseCodeNotFound(root) {
		return true
	}
	var sdkErr *tea.SDKError
	if stderrors.As(root, &sdkErr) {
		code := strings.TrimSpace(tea.StringValue(sdkErr.Code))
		if tea.IntValue(sdkErr.StatusCode) == 404 || code == "404" || code == "configNotExist" || code == "ConfigNotExist" {
			return true
		}
	}
	var serverErr *sdkerrors.ServerError
	if stderrors.As(root, &serverErr) {
		code := strings.TrimSpace(serverErr.ErrorCode())
		if serverErr.HttpStatus() == 404 || code == "404" || code == "configNotExist" || code == "ConfigNotExist" {
			return true
		}
	}
	return false
}

// vulAutoConfigDescribe returns the Data object of DescribeAutoFixConfig. A
// declarative absence (configNotExist or typed 404) maps to the provider
// NotFound error; a successful response with absent/null Data or an empty
// ConfigId maps to nil, while a non-object Data value is reported as an error.
func vulAutoConfigDescribe(ctx context.Context, client *tfclient.AliyunClient, id, lang string, deadline time.Time) (map[string]interface{}, error) {
	request := map[string]interface{}{
		"ConfigId": id,
	}
	if lang != "" {
		request["Lang"] = lang
	}
	response, err := vulAutoConfigCall(ctx, client, vulAutoConfigActionDescribe, request, deadline, helper.DefaultReadPolicy())
	if err != nil {
		if vulAutoConfigNotFound(err) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("ThreatDetectionVulAutoConfig", id), errs.NotFoundMsg, errs.ProviderERROR)
		}
		return nil, err
	}
	return vulAutoConfigDescribeData(response, id)
}

// vulAutoConfigDescribeData validates the DescribeAutoFixConfig response
// envelope. The published CloudSpec contract declares absence as a successful
// response whose ConfigId is null (no Data or Data without ConfigId), so those
// shapes return nil without an error. A non-object Data value is malformed and
// reported as an error instead of being mistaken for absence.
func vulAutoConfigDescribeData(response map[string]interface{}, id string) (map[string]interface{}, error) {
	if err := vulAutoConfigEnvelopeError(vulAutoConfigActionDescribe, response); err != nil {
		return nil, fmt.Errorf("%s for ConfigId %s", err.Error(), id)
	}
	rawData, ok := response["Data"]
	if !ok || rawData == nil {
		return nil, nil
	}
	data, ok := rawData.(map[string]interface{})
	if !ok || data == nil {
		return nil, fmt.Errorf("%s returned a malformed Data field of type %T for ConfigId %s", vulAutoConfigActionDescribe, rawData, id)
	}
	if strings.TrimSpace(vulAutoConfigString(data, "ConfigId")) == "" {
		return nil, nil
	}
	if err := vulAutoConfigUnsupportedRuleType(vulAutoConfigRulesFromResponse(data)); err != nil {
		return nil, fmt.Errorf("%s returned unsupported rules for ConfigId %s: %w", vulAutoConfigActionDescribe, id, err)
	}
	return data, nil
}

// vulAutoConfigCreatedID reads the ConfigId from an AddOrUpdateAutoFixConfig
// response. The documented response field is ConfigId; the gateway also models
// the field as Data, so both shapes are accepted.
func vulAutoConfigCreatedID(response map[string]interface{}) string {
	if id := strings.TrimSpace(vulAutoConfigString(response, "ConfigId")); id != "" {
		return id
	}
	if data, ok := response["Data"].(map[string]interface{}); ok {
		if id := strings.TrimSpace(vulAutoConfigString(data, "ConfigId")); id != "" {
			return id
		}
	}
	if data, ok := response["Data"].(string); ok {
		return strings.TrimSpace(data)
	}
	return ""
}

func vulAutoConfigUpsertRequest(plan *vulAutoConfigResourceModel, id string) (map[string]interface{}, error) {
	if err := vulAutoConfigUnsupportedRuleType(plan.Rules); err != nil {
		return nil, err
	}
	request := map[string]interface{}{
		"Type":         plan.Type.ValueString(),
		"StartTime":    plan.StartTime.ValueInt64(),
		"AllUuid":      plan.AllUuid.ValueInt64(),
		"NeedSnapshot": plan.NeedSnapshot.ValueInt64(),
		"Enable":       plan.Enable.ValueInt64(),
	}
	if id != "" {
		request["ConfigId"] = id
	}
	if !plan.PeriodUnit.IsNull() && !plan.PeriodUnit.IsUnknown() && plan.PeriodUnit.ValueString() != "" {
		request["PeriodUnit"] = plan.PeriodUnit.ValueString()
	}
	if !plan.Necessity.IsNull() && !plan.Necessity.IsUnknown() && strings.TrimSpace(plan.Necessity.ValueString()) != "" {
		request["Necessity"] = plan.Necessity.ValueString()
	}
	if !plan.TargetStartTime.IsNull() && !plan.TargetStartTime.IsUnknown() {
		request["TargetStartTime"] = plan.TargetStartTime.ValueInt64()
	}
	if !plan.SnapshotName.IsNull() && !plan.SnapshotName.IsUnknown() && plan.SnapshotName.ValueString() != "" {
		request["SnapshotName"] = plan.SnapshotName.ValueString()
	}
	if !plan.SnapshotTime.IsNull() && !plan.SnapshotTime.IsUnknown() {
		request["SnapshotTime"] = plan.SnapshotTime.ValueInt64()
	}
	if !plan.TargetEndTime.IsNull() && !plan.TargetEndTime.IsUnknown() {
		request["TargetEndTime"] = plan.TargetEndTime.ValueInt64()
	}
	if rules := vulAutoConfigRulesJSON(plan.Rules); rules != "" {
		request["Rules"] = rules
	}
	return request, nil
}

func vulAutoConfigUnsupportedRuleType(list types.List) error {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	for index, element := range list.Elements() {
		object, ok := element.(types.Object)
		if !ok || object.IsNull() || object.IsUnknown() {
			continue
		}
		ruleType, ok := object.Attributes()["type"].(types.String)
		if !ok || ruleType.IsNull() || ruleType.IsUnknown() || ruleType.ValueString() == "cve" {
			continue
		}
		return fmt.Errorf("rules[%d].type %q is not supported: this resource supports only `cve` rules, and safe round-trip is not guaranteed for other rule types; use `cve` rules with this resource", index, ruleType.ValueString())
	}
	return nil
}

func vulAutoConfigRulesJSON(list types.List) string {
	rules := vulAutoConfigRulesPayloads(list)
	if len(rules) == 0 {
		return ""
	}
	encoded, _ := json.Marshal(rules)
	return string(encoded)
}

func vulAutoConfigRulesPayloads(list types.List) []vulAutoConfigRulePayload {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	rules := make([]vulAutoConfigRulePayload, 0, len(list.Elements()))
	for _, element := range list.Elements() {
		object, ok := element.(types.Object)
		if !ok {
			continue
		}
		attributes := object.Attributes()
		ruleType, _ := attributes["type"].(types.String)
		ruleName, _ := attributes["name"].(types.String)
		if ruleType.IsNull() || ruleType.IsUnknown() || ruleName.IsNull() || ruleName.IsUnknown() {
			continue
		}
		rules = append(rules, vulAutoConfigRulePayload{Type: ruleType.ValueString(), Name: ruleName.ValueString()})
	}
	return rules
}

func vulAutoConfigRuleField(rule map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		if _, exists := rule[key]; exists {
			if value := strings.TrimSpace(vulAutoConfigString(rule, key)); value != "" {
				return value
			}
		}
	}
	return ""
}

// vulAutoConfigRulesFromResponse reads DescribeAutoFixConfig Data.Rules back
// into the state list. Missing or empty rules become null so remote removal is
// visible as drift; malformed entries are skipped.
func vulAutoConfigRulesFromResponse(object map[string]interface{}) types.List {
	raw, ok := object["Rules"]
	if !ok || raw == nil {
		return types.ListNull(vulAutoConfigRuleObjectType)
	}
	items, ok := raw.([]interface{})
	if !ok {
		return types.ListNull(vulAutoConfigRuleObjectType)
	}
	elements := make([]attr.Value, 0, len(items))
	for _, item := range items {
		rule, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		ruleType := vulAutoConfigRuleField(rule, "Type", "type")
		ruleName := vulAutoConfigRuleField(rule, "Name", "name")
		if ruleType == "" || ruleName == "" {
			continue
		}
		objectValue, diags := types.ObjectValue(vulAutoConfigRuleAttrTypes, map[string]attr.Value{
			"type": types.StringValue(ruleType),
			"name": types.StringValue(ruleName),
		})
		if diags.HasError() {
			continue
		}
		elements = append(elements, objectValue)
	}
	if len(elements) == 0 {
		return types.ListNull(vulAutoConfigRuleObjectType)
	}
	return types.ListValueMust(vulAutoConfigRuleObjectType, elements)
}

func vulAutoConfigRulesMatchPlan(object map[string]interface{}, list types.List) bool {
	if list.IsNull() || list.IsUnknown() {
		return true
	}
	raw, ok := object["Rules"].([]interface{})
	if !ok {
		return false
	}
	want := vulAutoConfigRulesPayloads(list)
	if len(raw) != len(want) {
		return false
	}
	for index, item := range raw {
		rule, ok := item.(map[string]interface{})
		if !ok {
			return false
		}
		if vulAutoConfigRuleField(rule, "Type", "type") != want[index].Type ||
			vulAutoConfigRuleField(rule, "Name", "name") != want[index].Name {
			return false
		}
	}
	return true
}

// vulAutoConfigChanges reports whether an update changes only enable (handled
// by UpdateAutoFixConfigStatus) or any other field (sent with the full
// AddOrUpdateAutoFixConfig upsert).
func vulAutoConfigChanges(plan, state *vulAutoConfigResourceModel) (otherChanged, enableChanged bool) {
	enableChanged = !plan.Enable.Equal(state.Enable)
	otherChanged = !plan.Type.Equal(state.Type) ||
		!plan.StartTime.Equal(state.StartTime) ||
		vulAutoConfigComputedStringChanged(plan.PeriodUnit, state.PeriodUnit) ||
		vulAutoConfigComputedStringChanged(plan.Necessity, state.Necessity) ||
		vulAutoConfigComputedIntChanged(plan.TargetStartTime, state.TargetStartTime) ||
		!plan.AllUuid.Equal(state.AllUuid) ||
		!plan.NeedSnapshot.Equal(state.NeedSnapshot) ||
		vulAutoConfigComputedStringChanged(plan.SnapshotName, state.SnapshotName) ||
		vulAutoConfigComputedIntChanged(plan.SnapshotTime, state.SnapshotTime) ||
		vulAutoConfigComputedIntChanged(plan.TargetEndTime, state.TargetEndTime) ||
		(!plan.Rules.IsUnknown() && !plan.Rules.Equal(state.Rules))
	return otherChanged, enableChanged
}

// vulAutoConfigComputed*Changed treat an unknown plan value as unchanged
// because Optional+Computed attributes omitted from configuration are planned
// as unknown when prior state has no value; the provider keeps the state value.
func vulAutoConfigComputedStringChanged(plan, state types.String) bool {
	return !plan.IsUnknown() && !plan.Equal(state)
}

func vulAutoConfigComputedIntChanged(plan, state types.Int64) bool {
	return !plan.IsUnknown() && !plan.Equal(state)
}

func vulAutoConfigRulesRemoved(plan, state *vulAutoConfigResourceModel) bool {
	return !plan.Rules.IsUnknown() && plan.Rules.IsNull() && !state.Rules.IsNull() && !state.Rules.IsUnknown()
}

// vulAutoConfigMatchesPlan reports whether a DescribeAutoFixConfig response
// already reflects the values sent for the configured fields. Fields sent by
// the plan, including rules when planned, must be present and parseable in the
// response; request-only lang is not compared.
func vulAutoConfigMatchesPlan(object map[string]interface{}, plan *vulAutoConfigResourceModel) bool {
	if plan == nil {
		return true
	}
	if !plan.Type.IsNull() && !plan.Type.IsUnknown() {
		if got := vulAutoConfigString(object, "Type"); got != plan.Type.ValueString() {
			return false
		}
	}
	for _, field := range []struct {
		key   string
		value types.Int64
	}{
		{"StartTime", plan.StartTime},
		{"AllUuid", plan.AllUuid},
		{"NeedSnapshot", plan.NeedSnapshot},
		{"Enable", plan.Enable},
		{"TargetStartTime", plan.TargetStartTime},
		{"SnapshotTime", plan.SnapshotTime},
		{"TargetEndTime", plan.TargetEndTime},
	} {
		if field.value.IsNull() || field.value.IsUnknown() {
			continue
		}
		got, ok := vulAutoConfigInt64(object, field.key)
		if !ok || got != field.value.ValueInt64() {
			return false
		}
	}
	for _, field := range []struct {
		key   string
		value types.String
	}{
		{"PeriodUnit", plan.PeriodUnit},
		{"Necessity", plan.Necessity},
		{"SnapshotName", plan.SnapshotName},
	} {
		if field.value.IsNull() || field.value.IsUnknown() || field.value.ValueString() == "" {
			continue
		}
		if _, ok := object[field.key]; !ok {
			return false
		}
		if got := vulAutoConfigString(object, field.key); got != field.value.ValueString() {
			return false
		}
	}
	if !vulAutoConfigRulesMatchPlan(object, plan.Rules) {
		return false
	}
	return true
}

func vulAutoConfigNullUnknown(model *vulAutoConfigResourceModel) {
	if model.PeriodUnit.IsUnknown() {
		model.PeriodUnit = types.StringNull()
	}
	if model.Necessity.IsUnknown() {
		model.Necessity = types.StringNull()
	}
	if model.TargetStartTime.IsUnknown() {
		model.TargetStartTime = types.Int64Null()
	}
	if model.SnapshotName.IsUnknown() {
		model.SnapshotName = types.StringNull()
	}
	if model.SnapshotTime.IsUnknown() {
		model.SnapshotTime = types.Int64Null()
	}
	if model.TargetEndTime.IsUnknown() {
		model.TargetEndTime = types.Int64Null()
	}
	if model.RegionId.IsUnknown() {
		model.RegionId = types.StringNull()
	}
	if model.Rules.IsUnknown() {
		model.Rules = types.ListNull(vulAutoConfigRuleObjectType)
	}
	if model.Lang.IsUnknown() {
		model.Lang = types.StringNull()
	}
}

func vulAutoConfigState(object map[string]interface{}, prior *vulAutoConfigResourceModel, client *tfclient.AliyunClient, fallbackID string) vulAutoConfigResourceModel {
	var model vulAutoConfigResourceModel
	if prior != nil {
		model = *prior
	}

	id := strings.TrimSpace(vulAutoConfigString(object, "ConfigId"))
	if id == "" {
		id = fallbackID
	}
	model.Id = types.StringValue(id)

	var priorLang, priorRegionId types.String
	if prior != nil {
		priorLang = prior.Lang
		priorRegionId = prior.RegionId
	}

	model.Type = vulAutoConfigStringValue(object, "Type")
	model.StartTime = vulAutoConfigInt64Value(object, "StartTime")
	model.PeriodUnit = vulAutoConfigStringValue(object, "PeriodUnit")
	model.Necessity = vulAutoConfigStringValue(object, "Necessity")
	model.TargetStartTime = vulAutoConfigInt64Value(object, "TargetStartTime")
	model.AllUuid = vulAutoConfigInt64Value(object, "AllUuid")
	model.NeedSnapshot = vulAutoConfigInt64Value(object, "NeedSnapshot")
	model.SnapshotName = vulAutoConfigStringValue(object, "SnapshotName")
	model.SnapshotTime = vulAutoConfigInt64Value(object, "SnapshotTime")
	model.TargetEndTime = vulAutoConfigInt64Value(object, "TargetEndTime")
	model.Enable = vulAutoConfigInt64Value(object, "Enable")

	model.Rules = vulAutoConfigRulesFromResponse(object)
	if priorLang.IsUnknown() {
		model.Lang = types.StringNull()
	} else {
		model.Lang = priorLang
	}
	model.RegionId = priorRegionId
	if client != nil && strings.TrimSpace(client.RegionId) != "" {
		model.RegionId = types.StringValue(client.RegionId)
	} else if model.RegionId.IsUnknown() {
		model.RegionId = types.StringNull()
	}
	if prior != nil {
		model.Timeouts = prior.Timeouts
	}
	return model
}

func vulAutoConfigString(object map[string]interface{}, key string) string {
	raw, ok := object[key]
	if !ok || raw == nil {
		return ""
	}
	switch value := raw.(type) {
	case string:
		return value
	case float64:
		if value == float64(int64(value)) {
			return strconv.FormatInt(int64(value), 10)
		}
		return strconv.FormatFloat(value, 'f', -1, 64)
	case float32:
		if value == float32(int64(value)) {
			return strconv.FormatInt(int64(value), 10)
		}
		return strconv.FormatFloat(float64(value), 'f', -1, 32)
	case int:
		return strconv.FormatInt(int64(value), 10)
	case int32:
		return strconv.FormatInt(int64(value), 10)
	case int64:
		return strconv.FormatInt(value, 10)
	case json.Number:
		return value.String()
	}
	return fmt.Sprint(raw)
}

func vulAutoConfigInt64(object map[string]interface{}, key string) (int64, bool) {
	raw, ok := object[key]
	if !ok || raw == nil {
		return 0, false
	}
	switch value := raw.(type) {
	case float64:
		if value != float64(int64(value)) {
			return 0, false
		}
		return int64(value), true
	case float32:
		if value != float32(int64(value)) {
			return 0, false
		}
		return int64(value), true
	case int:
		return int64(value), true
	case int32:
		return int64(value), true
	case int64:
		return value, true
	case json.Number:
		parsed, err := value.Int64()
		return parsed, err == nil
	case string:
		parsed, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
		return parsed, err == nil
	}
	return 0, false
}

// vulAutoConfigStringValue maps a returned string field; an omitted or empty
// field becomes null so state reflects the remote absence instead of stale
// prior state.
func vulAutoConfigStringValue(object map[string]interface{}, key string) types.String {
	if raw, ok := object[key]; ok && raw != nil {
		if value := vulAutoConfigString(object, key); strings.TrimSpace(value) != "" {
			return types.StringValue(value)
		}
	}
	return types.StringNull()
}

// vulAutoConfigInt64Value maps a returned integer field; an omitted or
// unparseable field becomes null so state reflects the remote absence.
func vulAutoConfigInt64Value(object map[string]interface{}, key string) types.Int64 {
	if value, ok := vulAutoConfigInt64(object, key); ok {
		return types.Int64Value(value)
	}
	return types.Int64Null()
}

// vulAutoConfigStartTimeValidator requires whole-second precision because the
// service stores StartTime truncated to seconds.
type vulAutoConfigStartTimeValidator struct{}

func (v vulAutoConfigStartTimeValidator) Description(context.Context) string {
	return "must be a Unix timestamp in milliseconds aligned to whole seconds (a multiple of 1000)"
}

func (v vulAutoConfigStartTimeValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v vulAutoConfigStartTimeValidator) ValidateInt64(ctx context.Context, req validator.Int64Request, resp *validator.Int64Response) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if req.ConfigValue.ValueInt64()%1000 != 0 {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid start_time",
			"start_time must be a Unix timestamp in milliseconds aligned to whole seconds (a multiple of 1000), because the service stores the value with second precision.",
		)
	}
}

type vulAutoConfigNecessityValidator struct{}

func (v vulAutoConfigNecessityValidator) Description(context.Context) string {
	return "must be a comma-separated list of asap, later and nntf"
}

func (v vulAutoConfigNecessityValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v vulAutoConfigNecessityValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	raw := req.ConfigValue.ValueString()
	for _, part := range strings.Split(raw, ",") {
		switch part {
		case "asap", "later", "nntf":
		default:
			resp.Diagnostics.AddAttributeError(
				req.Path,
				"Invalid necessity",
				fmt.Sprintf("necessity must be a comma-separated list of `asap`, `later` and `nntf`, got %q", raw),
			)
			return
		}
	}
}

type vulAutoConfigRulesValidator struct{}

func (v vulAutoConfigRulesValidator) Description(context.Context) string {
	return "must contain rule objects with non-empty string fields type and name; only `cve` rule types are supported"
}

func (v vulAutoConfigRulesValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v vulAutoConfigRulesValidator) ValidateList(ctx context.Context, req validator.ListRequest, resp *validator.ListResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	for index, element := range req.ConfigValue.Elements() {
		object, ok := element.(types.Object)
		if !ok {
			resp.Diagnostics.AddAttributeError(
				req.Path.AtListIndex(index),
				"Invalid rules",
				fmt.Sprintf("rules[%d] must be an object with string fields `type` and `name`.", index),
			)
			return
		}
		if object.IsUnknown() {
			continue
		}
		attributes := object.Attributes()
		ruleType, typeOk := attributes["type"].(types.String)
		ruleName, nameOk := attributes["name"].(types.String)
		if !typeOk || !nameOk {
			resp.Diagnostics.AddAttributeError(
				req.Path.AtListIndex(index),
				"Invalid rules",
				fmt.Sprintf("rules[%d] must contain string fields `type` and `name`.", index),
			)
			return
		}
		if ruleType.IsUnknown() || ruleName.IsUnknown() {
			continue
		}
		if ruleType.IsNull() || ruleName.IsNull() ||
			strings.TrimSpace(ruleType.ValueString()) == "" || strings.TrimSpace(ruleName.ValueString()) == "" ||
			ruleType.ValueString() != strings.TrimSpace(ruleType.ValueString()) ||
			ruleName.ValueString() != strings.TrimSpace(ruleName.ValueString()) {
			resp.Diagnostics.AddAttributeError(
				req.Path.AtListIndex(index),
				"Invalid rules",
				fmt.Sprintf("rules[%d] must contain non-empty string fields `type` and `name` without leading or trailing whitespace.", index),
			)
			return
		}
		if ruleType.ValueString() != "cve" {
			resp.Diagnostics.AddAttributeError(
				req.Path.AtListIndex(index),
				"Unsupported rules type",
				fmt.Sprintf("rules[%d].type %q is not supported: this resource supports only `cve` rules, and safe round-trip is not guaranteed for other rule types; use `cve` rules with this resource.", index, ruleType.ValueString()),
			)
			return
		}
	}
}
