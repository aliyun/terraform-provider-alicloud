package bssopenapi

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const bssReportDefinitionTypeName = "alicloud_bss_open_api_report_definition"

// The report_type values accepted by CreateReportDefinition. ListReportDefinitions still documents
// its ReportType response member with the three legacy names (BillingItemDetailForBillingPeriod,
// InstanceDetailForBillingPeriod and BillingItemDetailMonthly), so a read can return a value that is
// not accepted here; configuration is validated against the create contract only.
var bssReportDefinitionReportTypes = []string{
	"consumeDetailBillV2",
	"splitDetailBillV2",
	"costDetailBillV2",
	"monthBillOverview",
	"focus",
}

var bssReportDefinitionSourceTypes = []string{
	"OSS",
	"MC",
	"MSC_EMAIL",
}

var (
	_ resource.Resource                = &bssOpenApiReportDefinitionResource{}
	_ resource.ResourceWithImportState = &bssOpenApiReportDefinitionResource{}
)

// NewBssOpenApiReportDefinitionResource returns the bill subscription resource.
func NewBssOpenApiReportDefinitionResource() resource.Resource {
	return &bssOpenApiReportDefinitionResource{}
}

type bssOpenApiReportDefinitionResource struct {
	fwadapt.ResourceBase
}

type bssOpenApiReportDefinitionModel struct {
	Id                      types.String `tfsdk:"id"`
	ReportTaskId            types.Int64  `tfsdk:"report_task_id"`
	ReportType              types.String `tfsdk:"report_type"`
	ReportSourceType        types.String `tfsdk:"report_source_type"`
	ReportSourceName        types.String `tfsdk:"report_source_name"`
	BeginBillingCycle       types.String `tfsdk:"begin_billing_cycle"`
	OssBucketOwnerAccountId types.Int64  `tfsdk:"oss_bucket_owner_account_id"`
	OssBucketName           types.String `tfsdk:"oss_bucket_name"`
	OssBucketPath           types.String `tfsdk:"oss_bucket_path"`
	McProject               types.String `tfsdk:"mc_project"`
	McTableName             types.String `tfsdk:"mc_table_name"`
	Nbid                    types.String `tfsdk:"nbid"`
	SplitFileOnUserId       types.String `tfsdk:"split_file_on_user_id"`
	NotSendOnNoData         types.String `tfsdk:"not_send_on_no_data"`
	SendWithAttach          types.String `tfsdk:"send_with_attach"`
	IncludeMembers          types.String `tfsdk:"include_members"`
	SubscribeCreateTime     types.String `tfsdk:"subscribe_create_time"`
}

func (r *bssOpenApiReportDefinitionResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = bssReportDefinitionTypeName
}

func (r *bssOpenApiReportDefinitionResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	// The service exposes no update API, so every argument replaces the resource. The arguments the
	// service echoes keep the prior value on a no-change plan instead of turning into an unknown.
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	replaceEchoed := []planmodifier.String{
		stringplanmodifier.UseStateForUnknown(),
		stringplanmodifier.RequiresReplace(),
	}
	resp.Schema = schema.Schema{
		Description: "Provides a Bss Open Api Report Definition resource, which is a bill subscription that delivers bill files to an OSS bucket, a MaxCompute table or by email.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the resource. It equals the `report_task_id` returned by CreateReportDefinition.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"report_task_id": schema.Int64Attribute{
				Computed:    true,
				Description: "The ID of the bill subscription task, returned by CreateReportDefinition.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"report_type": schema.StringAttribute{
				Required:      true,
				Description:   "The type of bill file to subscribe to. Valid values: `consumeDetailBillV2` (consumption details, OSS or MC), `splitDetailBillV2` (split details, OSS or MC), `costDetailBillV2` (cost details, OSS or MC), `monthBillOverview` (monthly bill summary, OSS or MSC_EMAIL) and `focus` (FOCUS bill, OSS or MC). One subscription covers one report type per call.",
				PlanModifiers: replace,
				Validators: []validator.String{
					stringvalidator.OneOf(bssReportDefinitionReportTypes...),
				},
			},
			"report_source_type": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "The delivery channel of the subscription. Valid values: `OSS`, `MC` and `MSC_EMAIL`. `OSS` needs `oss_bucket_name`, `MC` needs `mc_project` and `mc_table_name`, and `MSC_EMAIL` delivers the bill to the account contact by email and uses the email arguments.",
				PlanModifiers: replaceEchoed,
				Validators: []validator.String{
					stringvalidator.OneOf(bssReportDefinitionSourceTypes...),
				},
			},
			"report_source_name": schema.StringAttribute{
				Computed:    true,
				Description: "The display name of the delivery channel, returned by the service.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"begin_billing_cycle": schema.StringAttribute{
				Required:      true,
				Description:   "The first billing cycle to push, in `yyyy-MM` format. CreateReportDefinition builds the subscription request from this value and fails with an internal error when it is absent, so it is required even though the API reference marks it optional. The service pushes data from this cycle up to the current time and keeps at most one year of history, so choose a cycle within the last year. The argument has no effect on the monthly bill PDF subscription, which never replays history; for that subscription the service records the cycle it uses, so Terraform keeps the configured value in state instead of reading it back.",
				PlanModifiers: replace,
			},
			"oss_bucket_owner_account_id": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The UID of the OSS bucket owner. Set it when a Bid or Reseller subscription delivers to a bucket of a member account; that account must be a member of the calling account and must be granted the `AliyunConsumeDump2OSSRole` role. When omitted the service uses the calling account.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
					int64planmodifier.RequiresReplace(),
				},
			},
			"oss_bucket_name": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "The name of the OSS bucket that receives the bill files. Required when `report_source_type` is `OSS`.",
				PlanModifiers: replaceEchoed,
			},
			"oss_bucket_path": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "The directory in the OSS bucket that receives the bill files. When omitted, the subscription stores no directory and the bill files are written directly under the bucket root. The path may use `/` to create subdirectories but must not start with `/` or `\\`, contain consecutive `/`, contain a `..` directory, or exceed 254 characters.",
				PlanModifiers: replaceEchoed,
			},
			"mc_project": schema.StringAttribute{
				Optional:      true,
				Description:   "The name of the MaxCompute project that receives the bill data. Required when `report_source_type` is `MC`.",
				PlanModifiers: replace,
			},
			"mc_table_name": schema.StringAttribute{
				Optional:      true,
				Description:   "The name of the MaxCompute table that receives the bill data. Required when `report_source_type` is `MC`.",
				PlanModifiers: replace,
			},
			"nbid": schema.StringAttribute{
				Optional:      true,
				Description:   "The ID of the primary marketplace. When omitted the service uses the marketplace of the calling account. The same value is sent when the subscription is read and removed.",
				PlanModifiers: replace,
			},
			"split_file_on_user_id": schema.StringAttribute{
				Optional:      true,
				Description:   "Whether the email subscription splits the attachment by user ID. Valid values: `true` and `false`.",
				PlanModifiers: replace,
				Validators: []validator.String{
					stringvalidator.OneOf("true", "false"),
				},
			},
			"not_send_on_no_data": schema.StringAttribute{
				Optional:      true,
				Description:   "Whether the email subscription skips the email when there is no bill. Valid values: `true` and `false`.",
				PlanModifiers: replace,
				Validators: []validator.String{
					stringvalidator.OneOf("true", "false"),
				},
			},
			"send_with_attach": schema.StringAttribute{
				Optional:      true,
				Description:   "Whether the email subscription carries the bill as an attachment. Valid values: `true` and `false`.",
				PlanModifiers: replace,
				Validators: []validator.String{
					stringvalidator.OneOf("true", "false"),
				},
			},
			"include_members": schema.StringAttribute{
				Optional:      true,
				Description:   "Whether the email subscription includes the members of an enterprise account. Valid values: `true` and `false`.",
				PlanModifiers: replace,
				Validators: []validator.String{
					stringvalidator.OneOf("true", "false"),
				},
			},
			"subscribe_create_time": schema.StringAttribute{
				Computed:    true,
				Description: "The time the subscription was created, in `YYYY-MM-DD HH:mm:ss` format, returned by the service.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *bssOpenApiReportDefinitionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan bssOpenApiReportDefinitionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Record what the account already holds before the write. The create carries no
	// client-chosen identity and no idempotency token, so this listing is the only
	// evidence that a subscription seen afterwards was added by this call.
	existing, existingErr := bssReportDefinitionExistingReportTaskIds(ctx, r.Meta(), bssReportDefinitionTypeName, plan.Nbid.ValueString())

	response, err := bssReportDefinitionRpcPostOnce(ctx, r.Meta(), bssReportDefinitionTypeName, "CreateReportDefinition", bssReportDefinitionCreateRequest(&plan))
	if err != nil {
		if bssReportDefinitionUnconfirmedWrite(err) {
			// The request may have been applied even though the call failed. Reconcile the
			// listing before reporting the failure: a subscription the service created is
			// otherwise an orphan that a retry can only reach through TASK_EXIST without an ID.
			if existingErr != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: the result of CreateReportDefinition is unknown", bssReportDefinitionTypeName),
					fmt.Sprintf("The request may have been applied, but the subscriptions present before the call could not be read, so a subscription found now cannot be attributed to this create and none is adopted. The listing error was: %v. The original error was: %v", existingErr, err),
				)
				return
			}
			object, findErr := waitBssOpenApiReportDefinitionCreated(ctx, r.Meta(), bssReportDefinitionTypeName, &plan, existing)
			if findErr != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: the result of CreateReportDefinition is unknown", bssReportDefinitionTypeName),
					fmt.Sprintf("The request may have been applied, but reconciling it with ListReportDefinitions failed: %v. The original error was: %v", findErr, err),
				)
				return
			}
			if object != nil {
				if state, ok := bssReportDefinitionStateFromObject(object, &plan); ok {
					resp.Diagnostics.AddWarning(
						fmt.Sprintf("Creating %s: reconciled an unconfirmed result", bssReportDefinitionTypeName),
						fmt.Sprintf("CreateReportDefinition failed with %v, but a subscription that was absent before the call is present now (ReportTaskId %d). Its identity is kept in state so it stays managed instead of becoming an orphan.", err, state.ReportTaskId.ValueInt64()),
					)
					resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
					return
				}
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: the result of CreateReportDefinition is unknown", bssReportDefinitionTypeName),
				fmt.Sprintf("The request may have been applied, but no subscription that was absent before the call and matches the plan appeared in ListReportDefinitions within %s. Subscriptions that already existed are left unmanaged. Inspect the account's subscriptions before retrying: %v", bssReportDefinitionReconcileTimeout, err),
			)
			return
		}
		detail := err.Error()
		if bssReportDefinitionBusinessCode(err) == "TASK_EXIST" {
			if object, findErr := findBssOpenApiReportDefinitionForCreate(ctx, r.Meta(), bssReportDefinitionTypeName, &plan); findErr == nil && object != nil {
				if id, ok := bssReportDefinitionInt64(object["ReportTaskId"]); ok && id > 0 {
					importId := strconv.FormatInt(id, 10)
					if nbid := plan.Nbid.ValueString(); nbid != "" {
						importId = fmt.Sprintf("%s:%d", nbid, id)
					}
					detail = fmt.Sprintf("%s\nThe account already carries a subscription of report type %s (ReportTaskId %d); import it with `terraform import <resource address> %s` to manage it, or remove it before creating a new one.", detail, plan.ReportType.ValueString(), id, importId)
				}
			}
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateReportDefinition", bssReportDefinitionTypeName),
			detail,
		)
		return
	}

	state, ok := bssReportDefinitionStateFromObject(response, &plan)
	if !ok {
		// A success answer without a usable identity leaves the subscription unaddressable.
		// The listing can still return it, so reconcile before reporting the failure. Only a
		// subscription that was absent before the call is adopted, for the same reason as above.
		if existingErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: CreateReportDefinition returned no usable ReportTaskId", bssReportDefinitionTypeName),
				fmt.Sprintf("The bill subscription was requested but the response did not carry a usable ReportTaskId, and the subscriptions present before the call could not be read, so a subscription found now cannot be attributed to this create: %v. The response was: %v", existingErr, response),
			)
			return
		}
		object, findErr := waitBssOpenApiReportDefinitionCreated(ctx, r.Meta(), bssReportDefinitionTypeName, &plan, existing)
		if findErr == nil && object != nil {
			if reconciled, reconciledOk := bssReportDefinitionStateFromObject(object, &plan); reconciledOk {
				resp.Diagnostics.AddWarning(
					fmt.Sprintf("Creating %s: reconciled a response without a usable ReportTaskId", bssReportDefinitionTypeName),
					fmt.Sprintf("CreateReportDefinition did not return a usable ReportTaskId, but a subscription that was absent before the call is present now (ReportTaskId %d). Its identity is kept in state so it stays managed instead of becoming an orphan.", reconciled.ReportTaskId.ValueInt64()),
				)
				resp.Diagnostics.Append(resp.State.Set(ctx, &reconciled)...)
				return
			}
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: CreateReportDefinition returned no usable ReportTaskId", bssReportDefinitionTypeName),
			fmt.Sprintf("The bill subscription was requested but the response did not carry a usable ReportTaskId, so the created subscription cannot be addressed: %v", response),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *bssOpenApiReportDefinitionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state bssOpenApiReportDefinitionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reportTaskId, err := bssReportDefinitionIdentity(state)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: invalid resource ID", bssReportDefinitionTypeName),
			err.Error(),
		)
		return
	}

	object, err := findBssOpenApiReportDefinition(ctx, r.Meta(), bssReportDefinitionTypeName, reportTaskId, state.Nbid.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListReportDefinitions", bssReportDefinitionTypeName),
			err.Error(),
		)
		return
	}
	if object == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	next := bssReportDefinitionModelFromObject(object, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

// Update re-reads the subscription instead of writing: every argument replaces
// the resource, so an in-place update can only follow a read that found the
// subscription still present.
func (r *bssOpenApiReportDefinitionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state bssOpenApiReportDefinitionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reportTaskId, err := bssReportDefinitionIdentity(state)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: invalid resource ID", bssReportDefinitionTypeName),
			err.Error(),
		)
		return
	}

	object, err := findBssOpenApiReportDefinition(ctx, r.Meta(), bssReportDefinitionTypeName, reportTaskId, state.Nbid.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling ListReportDefinitions", bssReportDefinitionTypeName),
			err.Error(),
		)
		return
	}
	if object == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	next := bssReportDefinitionModelFromObject(object, &plan)
	bssReportDefinitionSettleUnknowns(&next)
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *bssOpenApiReportDefinitionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state bssOpenApiReportDefinitionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reportTaskId, err := bssReportDefinitionIdentity(state)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: invalid resource ID", bssReportDefinitionTypeName),
			err.Error(),
		)
		return
	}

	request := map[string]interface{}{"ReportTaskId": reportTaskId}
	if nbid := state.Nbid.ValueString(); nbid != "" {
		request["Nbid"] = nbid
	}
	response, err := bssReportDefinitionRpcPostOnce(ctx, r.Meta(), bssReportDefinitionTypeName, "DeleteReportDefinition", request)
	if err != nil {
		// A previous attempt or an outside actor may have removed the subscription already.
		// DeleteReportDefinition carries no idempotency token, so confirm the absence before
		// reporting an error that would pin the resource in state forever.
		object, findErr := findBssOpenApiReportDefinition(ctx, r.Meta(), bssReportDefinitionTypeName, reportTaskId, state.Nbid.ValueString())
		if findErr == nil && object == nil {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteReportDefinition", bssReportDefinitionTypeName),
			err.Error(),
		)
		return
	}
	// Data is the service's confirmation of the removal. A response that omits it is accepted,
	// because DeleteReportDefinition only documents InvalidHistoricalNbid as an error and one
	// successful call with no error is the strongest signal the operation offers. Data=false may
	// describe a subscription that is already gone, so the listing confirms it before failing.
	if data, ok := response["Data"].(bool); ok && !data {
		object, findErr := findBssOpenApiReportDefinition(ctx, r.Meta(), bssReportDefinitionTypeName, reportTaskId, state.Nbid.ValueString())
		if findErr == nil && object == nil {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: DeleteReportDefinition reported Data=false", bssReportDefinitionTypeName),
			fmt.Sprintf("The service answered the delete of report task %d without removing it.", reportTaskId),
		)
	}
}

func (r *bssOpenApiReportDefinitionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id := req.ID
	nbid := ""
	if strings.Contains(id, ":") {
		parts := strings.Split(id, ":")
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Importing %s: invalid import ID", bssReportDefinitionTypeName),
				fmt.Sprintf("The import ID %q must be <report_task_id> for the account's default marketplace or <nbid>:<report_task_id> for a non-default marketplace.", req.ID),
			)
			return
		}
		nbid = parts[0]
		id = parts[1]
	}
	reportTaskId, err := strconv.ParseInt(id, 10, 64)
	if err != nil || reportTaskId <= 0 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: invalid report task ID", bssReportDefinitionTypeName),
			fmt.Sprintf("The report task ID in %q must be a positive integer. Use <report_task_id> for the account's default marketplace or <nbid>:<report_task_id> for a non-default marketplace.", req.ID),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), strconv.FormatInt(reportTaskId, 10))...)
	if nbid != "" {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("nbid"), nbid)...)
	}
}

// bssReportDefinitionIdentity parses the report task ID the resource addresses.
// The ID is the only identity source: every create and every import writes it,
// so there is no state that carries report_task_id alone.
func bssReportDefinitionIdentity(model bssOpenApiReportDefinitionModel) (int64, error) {
	id := model.Id.ValueString()
	reportTaskId, err := strconv.ParseInt(id, 10, 64)
	if err != nil || reportTaskId <= 0 {
		return 0, fmt.Errorf("the resource ID %q is not a positive report task ID; import this resource with the ReportTaskId returned by CreateReportDefinition", id)
	}
	return reportTaskId, nil
}

// bssReportDefinitionCreateRequest carries only the arguments the configuration
// set; an omitted argument stays out of the request so the service applies its
// own default instead of a zero value the user never chose.
func bssReportDefinitionCreateRequest(plan *bssOpenApiReportDefinitionModel) map[string]interface{} {
	request := make(map[string]interface{})
	setString := func(key string, value types.String) {
		if !value.IsNull() && !value.IsUnknown() {
			request[key] = value.ValueString()
		}
	}
	setInt64 := func(key string, value types.Int64) {
		if !value.IsNull() && !value.IsUnknown() {
			request[key] = value.ValueInt64()
		}
	}
	setString("ReportType", plan.ReportType)
	setString("ReportSourceType", plan.ReportSourceType)
	setString("BeginBillingCycle", plan.BeginBillingCycle)
	setInt64("OssBucketOwnerAccountId", plan.OssBucketOwnerAccountId)
	setString("OssBucketName", plan.OssBucketName)
	setString("OssBucketPath", plan.OssBucketPath)
	setString("McProject", plan.McProject)
	setString("McTableName", plan.McTableName)
	setString("Nbid", plan.Nbid)
	setString("SplitFileOnUserId", plan.SplitFileOnUserId)
	setString("NotSendOnNoData", plan.NotSendOnNoData)
	setString("SendWithAttach", plan.SendWithAttach)
	setString("IncludeMembers", plan.IncludeMembers)
	return request
}

// bssReportDefinitionStateFromObject builds the state a create keeps from its
// response. report_type and begin_billing_cycle are Required arguments the
// service does not keep verbatim: ListReportDefinitions documents the legacy
// report type names, and a monthly bill PDF subscription records the cycle the
// service uses. The planned values therefore win.
func bssReportDefinitionStateFromObject(object map[string]interface{}, plan *bssOpenApiReportDefinitionModel) (bssOpenApiReportDefinitionModel, bool) {
	state := bssReportDefinitionModelFromObject(object, plan)
	reportTaskId, ok := bssReportDefinitionInt64(object["ReportTaskId"])
	if !ok || reportTaskId <= 0 {
		return state, false
	}
	state.ReportType = plan.ReportType
	state.BeginBillingCycle = plan.BeginBillingCycle
	state.Id = types.StringValue(strconv.FormatInt(reportTaskId, 10))
	state.ReportTaskId = types.Int64Value(reportTaskId)
	bssReportDefinitionSettleUnknowns(&state)
	return state, true
}

// bssReportDefinitionModelFromObject maps a Create or List response onto the
// model. Arguments the response does not carry keep their configured or prior
// value: ListReportDefinitions does not echo mc_project, mc_table_name, nbid or
// the email options, so a read must not clear them. report_type is never taken
// from the response because List documents the legacy names; begin_billing_cycle
// is only taken when the model has no value yet, which is the import case.
func bssReportDefinitionModelFromObject(object map[string]interface{}, prior *bssOpenApiReportDefinitionModel) bssOpenApiReportDefinitionModel {
	model := *prior
	setString := func(target *types.String, key string) {
		value, ok := object[key]
		if !ok || value == nil {
			return
		}
		if text, ok := value.(string); ok {
			*target = types.StringValue(text)
		}
	}
	setInt64 := func(target *types.Int64, key string) {
		value, ok := object[key]
		if !ok || value == nil {
			return
		}
		if number, ok := bssReportDefinitionInt64(value); ok {
			*target = types.Int64Value(number)
		}
	}
	setString(&model.ReportSourceType, "ReportSourceType")
	setString(&model.ReportSourceName, "ReportSourceName")
	// report_type is Required and validated against the create contract, and ListReportDefinitions
	// documents legacy names for some types. The configured or prior value therefore wins; the
	// service value is only taken when the model has none yet, which is the import case. An imported
	// state must carry every required argument so the configuration generated from it is complete.
	if model.ReportType.IsNull() || model.ReportType.IsUnknown() {
		setString(&model.ReportType, "ReportType")
	}
	// begin_billing_cycle is likewise configured input: the service acknowledges a monthly bill
	// PDF subscription with the cycle it actually uses. Both responses are only kept on import.
	if model.BeginBillingCycle.IsNull() || model.BeginBillingCycle.IsUnknown() {
		setString(&model.BeginBillingCycle, "BeginBillingCycle")
	}
	setString(&model.OssBucketName, "OssBucketName")
	setString(&model.OssBucketPath, "OssBucketPath")
	setString(&model.SubscribeCreateTime, "SubscribeCreateTime")
	setInt64(&model.OssBucketOwnerAccountId, "OssBucketOwnerAccountId")
	setInt64(&model.ReportTaskId, "ReportTaskId")
	return model
}

// bssReportDefinitionSettleUnknowns replaces the values that stayed unknown
// after a Create or Update response with null. A computed value the service did
// not return has no known value, and Terraform rejects an unknown value in the
// applied state.
func bssReportDefinitionSettleUnknowns(model *bssOpenApiReportDefinitionModel) {
	settleString := func(value types.String) types.String {
		if value.IsUnknown() {
			return types.StringNull()
		}
		return value
	}
	model.ReportType = settleString(model.ReportType)
	model.ReportSourceType = settleString(model.ReportSourceType)
	model.ReportSourceName = settleString(model.ReportSourceName)
	model.BeginBillingCycle = settleString(model.BeginBillingCycle)
	model.OssBucketName = settleString(model.OssBucketName)
	model.OssBucketPath = settleString(model.OssBucketPath)
	model.McProject = settleString(model.McProject)
	model.McTableName = settleString(model.McTableName)
	model.Nbid = settleString(model.Nbid)
	model.SplitFileOnUserId = settleString(model.SplitFileOnUserId)
	model.NotSendOnNoData = settleString(model.NotSendOnNoData)
	model.SendWithAttach = settleString(model.SendWithAttach)
	model.IncludeMembers = settleString(model.IncludeMembers)
	model.SubscribeCreateTime = settleString(model.SubscribeCreateTime)
	if model.OssBucketOwnerAccountId.IsUnknown() {
		model.OssBucketOwnerAccountId = types.Int64Null()
	}
	if model.ReportTaskId.IsUnknown() {
		model.ReportTaskId = types.Int64Null()
	}
}
