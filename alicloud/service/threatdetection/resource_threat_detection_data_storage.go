package threatdetection

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	sdkerrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const dataStorageTypeName = "alicloud_threat_detection_data_storage"

var (
	_ resource.Resource                = &dataStorageResource{}
	_ resource.ResourceWithImportState = &dataStorageResource{}
	_ resource.ResourceWithModifyPlan  = &dataStorageResource{}

	errDataStorageNotConfigured = errors.New("the account has no log storage configuration")
)

// NewDataStorageResource returns the ThreatDetection log storage resource.
func NewDataStorageResource() resource.Resource {
	return &dataStorageResource{}
}

type dataStorageResource struct {
	fwadapt.ResourceBase
}

type dataStorageResourceModel struct {
	Id                          types.String   `tfsdk:"id"`
	DataStorageRegionId         types.String   `tfsdk:"data_storage_region_id"`
	LogProject                  types.String   `tfsdk:"log_project"`
	MultiAccountDeliveryEnabled types.Bool     `tfsdk:"multi_account_delivery_enabled"`
	ConfigurationVersion        types.Int64    `tfsdk:"configuration_version"`
	TargetProject               types.String   `tfsdk:"target_project"`
	DeliveryStatus              types.String   `tfsdk:"delivery_status"`
	Timeouts                    timeouts.Value `tfsdk:"timeouts"`
}

func (r *dataStorageResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = dataStorageTypeName
}

func (r *dataStorageResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Threat Detection log storage resource. The log storage of an account is a singleton configuration: creating the resource writes the storage region, and destroying it only removes the resource from the Terraform state because the service offers no delete operation.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the resource. It equals the Threat Detection data management center region of the provider configuration: cn-hangzhou for mainland China assets or ap-southeast-1 for overseas assets.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"data_storage_region_id": schema.StringAttribute{
				Required:    true,
				Description: "The region where logs are stored, distinct from the provider's data management center region (cn-hangzhou or ap-southeast-1). The value is written with UpdateDataStorage and read back from GetDataStorage. Changing it updates the configuration in place; the service may reject the change when the storage region cannot be moved for the account.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^\S+$`), "must be a non-empty region ID without whitespace"),
				},
			},
			"log_project": schema.StringAttribute{
				Computed:    true,
				Description: "The Log Service project that stores the logs. It is assigned by the service.",
			},
			"multi_account_delivery_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether centralized delivery from member accounts to the current account is enabled. It is written with UpdateDataStorage together with the configuration version and target project read from GetDataStorage. It cannot be changed in the same apply as data_storage_region_id.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"configuration_version": schema.Int64Attribute{
				Computed:    true,
				Description: "The configuration version of the multi-account delivery settings, returned by GetDataStorage. It is passed back automatically when the delivery switch is updated.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"target_project": schema.StringAttribute{
				Computed:    true,
				Description: "The target Log Service project of the multi-account delivery settings, returned by GetDataStorage. It is passed back automatically when the delivery switch is updated.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"delivery_status": schema.StringAttribute{
				Computed:           true,
				DeprecationMessage: "The V2 API does not support setting the global delivery status. Use multi_account_delivery_enabled or the per-log-store delivery settings instead.",
				Description:        "The legacy global delivery switch. The V2 API does not support setting it, so this attribute is read-only and stays empty.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{Create: true, Update: true}),
		},
	}
}

func (r *dataStorageResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Destroy plans carry no planned state; they must stay possible even after
	// the provider was pointed at another region.
	if req.Plan.Raw.IsNull() || req.State.Raw.IsNull() || r.Meta() == nil {
		return
	}
	var state dataStorageResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var plan dataStorageResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := dataStorageCheckMutuallyExclusiveUpdates(plan, state); err != nil {
		resp.Diagnostics.AddError("Invalid data storage update", err.Error())
		return
	}
	if !req.Plan.Raw.Equal(req.State.Raw) {
		// Any Update can observe or cause delivery changes that were not predictable from plan and state.
		if plan.MultiAccountDeliveryEnabled.IsNull() && state.MultiAccountDeliveryEnabled.IsNull() {
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("multi_account_delivery_enabled"), types.BoolUnknown())...)
		}
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("configuration_version"), types.Int64Unknown())...)
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("target_project"), types.StringUnknown())...)
	}
	providerRegion := strings.TrimSpace(r.Meta().RegionId)
	if providerRegion == "" {
		// Other paths report the empty provider region with the right context.
		return
	}
	if err := dataStorageValidateIdentity(state.Id.ValueString(), providerRegion); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("id"), "Provider region changed", err.Error())
	}
}

func (r *dataStorageResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config dataStorageResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	providerRegion := strings.TrimSpace(r.Meta().RegionId)
	if providerRegion == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: missing identity", dataStorageTypeName),
			"The provider region is empty, so the log storage cannot be addressed. Configure the region of the provider, or of the provider alias applied to this resource.",
		)
		return
	}
	regionId := config.DataStorageRegionId.ValueString()
	if regionId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: invalid data_storage_region_id", dataStorageTypeName),
			"data_storage_region_id must be a known, non-empty region ID such as cn-shanghai before the create can be applied; no write was attempted.",
		)
		return
	}
	if config.MultiAccountDeliveryEnabled.IsUnknown() {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: unknown multi-account delivery switch", dataStorageTypeName),
			"multi_account_delivery_enabled is configured but is still unknown during apply; no write was attempted.",
		)
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, dataStorageOperationTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	// There is no CreateDataStorage: the create writes through UpdateDataStorage.
	// When the desired region is already configured, no write is needed; skipping
	// it avoids an unnecessary account-wide write.
	current, err := dataStorageGetWithin(opCtx, r.Meta(), providerRegion, time.Until(deadline))
	if dataStorageIsNotFound(err) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: storage is not configured", dataStorageTypeName),
			"GetDataStorage returned InvalidDataStorage.NotFound. UpdateDataStorage cannot initialize a missing storage record; activate or configure Threat Detection log storage first. No write was attempted.",
		)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", dataStorageTypeName, dataStorageGetAction),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, dataStorageTypeName, dataStorageGetAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	tracked := plan
	tracked.Id = types.StringValue(providerRegion)
	tracked.DataStorageRegionId = types.StringValue(regionId)
	tracked.LogProject = types.StringNull()
	tracked.ConfigurationVersion = types.Int64Null()
	tracked.TargetProject = types.StringNull()
	tracked.DeliveryStatus = types.StringNull()
	// Do not persist the planned switch before it is written: if the separate
	// switch write fails, the stored state must not claim a change that never
	// happened. The terminal mapping below fills it from the read-back response.
	tracked.MultiAccountDeliveryEnabled = types.BoolNull()

	object := current
	if dataStorageCurrentRegion(current) != regionId {
		if err := dataStorageUpdate(opCtx, r.Meta(), providerRegion, regionId, deadline); err != nil {
			dataStorageCreateWriteError(ctx, resp, tracked, err)
			return
		}
		// Persist the identity as soon as the write is accepted, before waiting:
		// the asynchronous move can continue after a wait failure, so the account
		// change must stay addressable through Terraform state.
		resp.Diagnostics.Append(resp.State.Set(ctx, tracked)...)
		if resp.Diagnostics.HasError() {
			return
		}
		object, err = dataStorageWaitForRegion(opCtx, r.Meta(), providerRegion, regionId, deadline)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: waiting for the storage region", dataStorageTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, dataStorageTypeName, dataStorageGetAction, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	} else {
		// Nothing was written yet, but the configuration already matches; persist
		// the identity before the multi-account write so later failures keep it.
		resp.Diagnostics.Append(resp.State.Set(ctx, tracked)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// The multi-account delivery switch is written separately from the storage
	// region, exactly like a later update, so the two kinds of change are never
	// mixed in one request.
	if !config.MultiAccountDeliveryEnabled.IsNull() {
		want := config.MultiAccountDeliveryEnabled.ValueBool()
		settings := dataStorageParseDeliverySettings(object)
		if !settings.HasEnabled || settings.Enabled != want {
			object, err = dataStorageSetMultiAccount(opCtx, r.Meta(), providerRegion, want, deadline)
			if err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: calling %s", dataStorageTypeName, dataStorageUpdateAction),
					errs.WrapErrorf(err, errs.DefaultErrorMsg, dataStorageTypeName, dataStorageUpdateAction, errs.AlibabaCloudSdkGoERROR).Error(),
				)
				return
			}
		}
	}

	model, err := dataStorageState(object, providerRegion, tracked)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: mapping %s response", dataStorageTypeName, dataStorageGetAction),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// dataStorageCreateWriteError preserves identity only when the write outcome is unknown.
func dataStorageCreateWriteError(ctx context.Context, resp *resource.CreateResponse, tracked dataStorageResourceModel, err error) {
	if !dataStorageDefinitiveWriteRejection(err) {
		resp.Diagnostics.Append(resp.State.Set(ctx, tracked)...)
	}
	resp.Diagnostics.AddError(
		fmt.Sprintf("Creating %s: calling %s", dataStorageTypeName, dataStorageUpdateAction),
		errs.WrapErrorf(err, errs.DefaultErrorMsg, dataStorageTypeName, dataStorageUpdateAction, errs.AlibabaCloudSdkGoERROR).Error(),
	)
}

// A structured non-transient 4xx response confirms rejection unless any attempt had an unknown outcome.
func dataStorageDefinitiveWriteRejection(err error) bool {
	var unknownErr *dataStorageUnknownWriteError
	if errors.As(err, &unknownErr) {
		return false
	}
	var classifiedErr error
	status := 0
	var teaErr *tea.SDKError
	var serverErr *sdkerrors.ServerError
	switch {
	case errors.As(err, &teaErr):
		status = tea.IntValue(teaErr.StatusCode)
		classifiedErr = teaErr
	case errors.As(err, &serverErr):
		status = serverErr.HttpStatus()
		classifiedErr = serverErr
	default:
		return false
	}
	if status < 400 || status >= 500 || status == 408 {
		return false
	}
	return helper.ClassifyRetryError(classifiedErr, dataStorageWritePolicy().ExtraRetryable) == helper.RetryClassNonRetryable
}

func (r *dataStorageResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state dataStorageResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := strings.TrimSpace(state.Id.ValueString())
	if id == "" {
		return
	}

	providerRegion := strings.TrimSpace(r.Meta().RegionId)
	if providerRegion == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: missing identity", dataStorageTypeName),
			"The provider region is empty, so the log storage cannot be addressed.",
		)
		return
	}
	if err := dataStorageValidateIdentity(id, providerRegion); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("id"), "Provider region changed", err.Error())
		return
	}

	// Only the dedicated InvalidDataStorage.NotFound error removes the singleton.
	// A successful response with an empty region retains its identity and clears
	// the unavailable attributes during mapping below.
	object, err := dataStorageGet(ctx, r.Meta(), id)
	if dataStorageIsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", dataStorageTypeName, dataStorageGetAction),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, dataStorageTypeName, dataStorageGetAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if message := dataStorageDeliverySettingsError(object); message != "" {
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Reading %s: multi-account delivery settings unavailable", dataStorageTypeName),
			fmt.Sprintf("%s reported %q; the multi-account delivery attributes keep their prior state.", dataStorageGetAction, message),
		)
	}
	model, err := dataStorageState(object, id, state)
	if err != nil {
		if errors.Is(err, errDataStorageNotConfigured) {
			state.DataStorageRegionId = types.StringNull()
			state.LogProject = types.StringNull()
			resp.Diagnostics.AddWarning(
				fmt.Sprintf("Reading %s: storage region unavailable", dataStorageTypeName),
				"GetDataStorage returned a successful response without Data.DataStorageRegionId. The resource identity is retained, while data_storage_region_id and log_project are cleared so the next plan can restore the configured region.",
			)
			resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: mapping %s response", dataStorageTypeName, dataStorageGetAction),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *dataStorageResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state, config dataStorageResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	plan.DataStorageRegionId = config.DataStorageRegionId
	if !config.MultiAccountDeliveryEnabled.IsNull() {
		plan.MultiAccountDeliveryEnabled = config.MultiAccountDeliveryEnabled
	}

	id := strings.TrimSpace(state.Id.ValueString())
	providerRegion := strings.TrimSpace(r.Meta().RegionId)
	if providerRegion == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: missing identity", dataStorageTypeName),
			"The provider region is empty, so the log storage cannot be addressed.",
		)
		return
	}
	if id == "" {
		id = providerRegion
	}
	if err := dataStorageValidateIdentity(id, providerRegion); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("id"), "Provider region changed", err.Error())
		return
	}
	regionId := plan.DataStorageRegionId.ValueString()
	if regionId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: invalid data_storage_region_id", dataStorageTypeName),
			"data_storage_region_id must be a non-empty region ID such as cn-shanghai.",
		)
		return
	}

	if err := dataStorageCheckMutuallyExclusiveUpdates(plan, state); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: conflicting changes", dataStorageTypeName), err.Error())
		return
	}
	if plan.MultiAccountDeliveryEnabled.IsUnknown() && !config.MultiAccountDeliveryEnabled.IsNull() {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: unknown multi-account delivery switch", dataStorageTypeName),
			"multi_account_delivery_enabled is configured but is still unknown during apply; no write was attempted.",
		)
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, dataStorageOperationTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	object, err := dataStorageGetWithin(opCtx, r.Meta(), id, time.Until(deadline))
	if dataStorageIsNotFound(err) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: storage is not configured", dataStorageTypeName),
			"GetDataStorage returned InvalidDataStorage.NotFound. UpdateDataStorage cannot initialize a missing storage record; refresh the state and activate or configure Threat Detection log storage first. No write was attempted.",
		)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling %s", dataStorageTypeName, dataStorageGetAction),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, dataStorageTypeName, dataStorageGetAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	currentSettings := dataStorageParseDeliverySettings(object)
	if !state.ConfigurationVersion.IsNull() && !state.ConfigurationVersion.IsUnknown() &&
		currentSettings.HasConfigurationVersion && currentSettings.ConfigurationVersion != state.ConfigurationVersion.ValueInt64() {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: delivery settings changed remotely", dataStorageTypeName),
			fmt.Sprintf("GetDataStorage returned ConfigurationVersion %d, but the prior state recorded %d. Refresh the state and run apply again so Terraform can plan the remote drift; no write was attempted.", currentSettings.ConfigurationVersion, state.ConfigurationVersion.ValueInt64()),
		)
		return
	}

	if dataStorageCurrentRegion(object) != regionId {
		if err := dataStorageUpdate(opCtx, r.Meta(), id, regionId, deadline); err != nil {
			// The service reports a denied storage region move through this error;
			// it is surfaced instead of being treated as a successful no-op.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling %s", dataStorageTypeName, dataStorageUpdateAction),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, dataStorageTypeName, dataStorageUpdateAction, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		regionTracked := dataStorageUpdateTrackedModel(plan, state, id, regionId)
		regionTracked.MultiAccountDeliveryEnabled = state.MultiAccountDeliveryEnabled
		resp.Diagnostics.Append(resp.State.Set(ctx, regionTracked)...)
		if resp.Diagnostics.HasError() {
			return
		}
		object, err = dataStorageWaitForRegion(opCtx, r.Meta(), id, regionId, deadline)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: waiting for the storage region", dataStorageTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, dataStorageTypeName, dataStorageGetAction, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}

	currentSettings = dataStorageParseDeliverySettings(object)
	multiAccountChanged := false
	if !plan.MultiAccountDeliveryEnabled.IsNull() && !plan.MultiAccountDeliveryEnabled.IsUnknown() {
		multiAccountChanged = dataStorageMultiAccountChanged(plan, state)
		if currentSettings.HasEnabled {
			multiAccountChanged = multiAccountChanged || currentSettings.Enabled != plan.MultiAccountDeliveryEnabled.ValueBool()
		}
	}
	if multiAccountChanged {
		object, err = dataStorageSetMultiAccount(opCtx, r.Meta(), id, plan.MultiAccountDeliveryEnabled.ValueBool(), deadline)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling %s", dataStorageTypeName, dataStorageUpdateAction),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, dataStorageTypeName, dataStorageUpdateAction, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}

	// Persist the identity and applied plan values before the final read-back,
	// while retaining prior cloud-only fields for responses that omit them.
	tracked := dataStorageUpdateTrackedModel(plan, state, id, regionId)
	resp.Diagnostics.Append(resp.State.Set(ctx, tracked)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// tracked carries the real prior state (log_project, configuration_version,
	// target_project, delivery_status) plus the applied region and switch, so the
	// terminal mapping neither drops known values nor reverts the applied switch.
	model, err := dataStorageState(object, id, tracked)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update: mapping %s response", dataStorageTypeName, dataStorageGetAction),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func dataStorageUpdateTrackedModel(plan, state dataStorageResourceModel, id, regionId string) dataStorageResourceModel {
	tracked := state
	tracked.Id = types.StringValue(id)
	tracked.DataStorageRegionId = types.StringValue(regionId)
	tracked.Timeouts = plan.Timeouts
	if !plan.MultiAccountDeliveryEnabled.IsNull() && !plan.MultiAccountDeliveryEnabled.IsUnknown() {
		tracked.MultiAccountDeliveryEnabled = plan.MultiAccountDeliveryEnabled
	}
	return tracked
}

func (r *dataStorageResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// The service offers no delete operation for the account-level log storage
	// configuration, and ResetDataStorage is out of scope. Destroy only removes
	// the resource from the Terraform state, leaving the cloud configuration
	// untouched.
}

func (r *dataStorageResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	providerRegion := strings.TrimSpace(r.Meta().RegionId)
	if providerRegion == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: missing identity", dataStorageTypeName),
			"The provider region is empty, so the log storage cannot be addressed.",
		)
		return
	}
	if imported := strings.TrimSpace(req.ID); imported != providerRegion {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: invalid import ID", dataStorageTypeName),
			fmt.Sprintf("%s is addressed through the provider region, so the import ID must be the provider region %q, but %q was given. Configure the provider, or the provider alias applied to this resource, with the region the resource was created in.", dataStorageTypeName, providerRegion, imported),
		)
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// dataStorageCheckMutuallyExclusiveUpdates rejects an apply that changes the
// storage region together with the multi-account delivery switch: the API
// requires the two kinds of change to be submitted separately.
func dataStorageCheckMutuallyExclusiveUpdates(plan, state dataStorageResourceModel) error {
	if plan.DataStorageRegionId.IsNull() || plan.DataStorageRegionId.IsUnknown() {
		return nil
	}
	if plan.MultiAccountDeliveryEnabled.IsNull() || plan.MultiAccountDeliveryEnabled.IsUnknown() {
		return nil
	}
	regionChanged := state.DataStorageRegionId.IsNull() || state.DataStorageRegionId.IsUnknown() || !plan.DataStorageRegionId.Equal(state.DataStorageRegionId)
	multiChanged := dataStorageMultiAccountChanged(plan, state)
	if regionChanged && multiChanged {
		return fmt.Errorf("cannot change data_storage_region_id together with multi_account_delivery_enabled in the same apply; the service requires the storage region change and the multi-account delivery change to be submitted separately, so apply them in separate runs")
	}
	return nil
}

// dataStorageMultiAccountChanged reports whether the plan changes the switch.
// A configured value over a prior state without a readable switch counts as a
// change, matching the update path.
func dataStorageMultiAccountChanged(plan, state dataStorageResourceModel) bool {
	if plan.MultiAccountDeliveryEnabled.IsUnknown() {
		// An apply-time expression may resolve to a different switch value, so
		// dependent delivery fields must be unknown in the first planned state.
		return true
	}
	if plan.MultiAccountDeliveryEnabled.IsNull() {
		return false
	}
	if state.MultiAccountDeliveryEnabled.IsNull() || state.MultiAccountDeliveryEnabled.IsUnknown() {
		return true
	}
	return !plan.MultiAccountDeliveryEnabled.Equal(state.MultiAccountDeliveryEnabled)
}
func dataStorageValidateIdentity(id, providerRegion string) error {
	providerRegion = strings.TrimSpace(providerRegion)
	if providerRegion == "" {
		return fmt.Errorf("the provider region is empty, so %s cannot be addressed", dataStorageTypeName)
	}
	if id != "" && id != providerRegion {
		return fmt.Errorf("%s is bound to the region %q it was created in, but the provider is now configured with %q. The log storage is addressed through the provider region, so point the provider, or the provider alias applied to this resource, at %q; destroy the resource with that configuration before switching regions.", dataStorageTypeName, id, providerRegion, id)
	}
	return nil
}

// dataStorageCurrentRegion returns the configured storage region, or an empty
// string when the account has no log storage configuration.
func dataStorageCurrentRegion(object map[string]interface{}) string {
	data, ok := object["Data"].(map[string]interface{})
	if !ok {
		return ""
	}
	regionId, _ := data["DataStorageRegionId"].(string)
	return regionId
}

// dataStorageState maps a GetDataStorage response onto the resource model. A
// successful response without a configured region returns errDataStorageNotConfigured;
// Read retains the singleton identity while write paths return the mapping error.
// Delivery fields that the response does not return keep the prior model value:
// GetDataStorage may omit DeliverySettings, and the legacy DeliveryStatus has no
// read path at all. LogProject instead mirrors the current response, including
// an explicitly empty or omitted value.
func dataStorageState(object map[string]interface{}, id string, prior dataStorageResourceModel) (dataStorageResourceModel, error) {
	data, ok := object["Data"].(map[string]interface{})
	if !ok {
		return dataStorageResourceModel{}, errDataStorageNotConfigured
	}
	regionId, _ := data["DataStorageRegionId"].(string)
	if regionId == "" {
		return dataStorageResourceModel{}, errDataStorageNotConfigured
	}
	model := dataStorageResourceModel{
		Id:                          types.StringValue(id),
		DataStorageRegionId:         types.StringValue(regionId),
		LogProject:                  types.StringNull(),
		MultiAccountDeliveryEnabled: prior.MultiAccountDeliveryEnabled,
		ConfigurationVersion:        prior.ConfigurationVersion,
		TargetProject:               prior.TargetProject,
		DeliveryStatus:              prior.DeliveryStatus,
		Timeouts:                    prior.Timeouts,
	}
	if logProject, ok := data["LogProject"].(string); ok && logProject != "" {
		model.LogProject = types.StringValue(logProject)
	}
	settings := dataStorageParseDeliverySettings(object)
	if settings.HasEnabled {
		model.MultiAccountDeliveryEnabled = types.BoolValue(settings.Enabled)
	}
	if settings.HasConfigurationVersion {
		model.ConfigurationVersion = types.Int64Value(settings.ConfigurationVersion)
	}
	if settings.HasTargetProject {
		model.TargetProject = types.StringValue(settings.TargetProject)
	}
	return model, nil
}
