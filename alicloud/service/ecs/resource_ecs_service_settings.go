package ecs

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"log"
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

const (
	serviceSettingsTypeName = "alicloud_ecs_service_settings"
	serviceSettingsTimeout  = 5 * time.Minute

	serviceSettingsAgentUpgradeConfig  = "AgentUpgradeConfig"
	serviceSettingsResourceUsageConfig = "ResourceUsageConfig"

	serviceSettingsSlrCreationCode = "ResourceBusy.SlrCreation"
)

var (
	_ resource.Resource                = &serviceSettingsResource{}
	_ resource.ResourceWithImportState = &serviceSettingsResource{}
)

func NewServiceSettingsResource() resource.Resource {
	return &serviceSettingsResource{}
}

type serviceSettingsResource struct {
	fwadapt.ResourceBase
}

type serviceSettingsResourceModel struct {
	Id                             types.String   `tfsdk:"id"`
	Timeouts                       timeouts.Value `tfsdk:"timeouts"`
	RegionId                       types.String   `tfsdk:"region_id"`
	AgentUpgradeDisableUpgrade     types.Bool     `tfsdk:"agent_upgrade_disable_upgrade"`
	AgentUpgradeBootstrapUpgrade   types.Bool     `tfsdk:"agent_upgrade_bootstrap_upgrade"`
	ResourceUsageCpuLimit          types.Int64    `tfsdk:"resource_usage_cpu_limit"`
	ResourceUsageMemoryLimit       types.String   `tfsdk:"resource_usage_memory_limit"`
	ResourceUsageOverloadLimit     types.Int64    `tfsdk:"resource_usage_overload_limit"`
	ResourceUsageLogFileCountLimit types.Int64    `tfsdk:"resource_usage_log_file_count_limit"`
	ResourceUsageLogSizeLimit      types.String   `tfsdk:"resource_usage_log_size_limit"`
	ResourceUsageKeepScriptFile    types.Bool     `tfsdk:"resource_usage_keep_script_file"`
}

func (r *serviceSettingsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = serviceSettingsTypeName
}

func (r *serviceSettingsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// The settings are described per region and the resource identity is
			// the region, so a region change replaces the resource.
			"region_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			"agent_upgrade_disable_upgrade": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"agent_upgrade_bootstrap_upgrade": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"resource_usage_cpu_limit": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				Validators: []validator.Int64{
					int64validator.Between(10, 95),
				},
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"resource_usage_memory_limit": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"resource_usage_overload_limit": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				Validators: []validator.Int64{
					int64validator.AtLeast(3),
				},
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"resource_usage_log_file_count_limit": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				Validators: []validator.Int64{
					int64validator.Between(7, 365),
				},
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"resource_usage_log_size_limit": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"resource_usage_keep_script_file": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *serviceSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan serviceSettingsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var config serviceSettingsResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := serviceSettingsValidatePlanKnown(config, plan); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", serviceSettingsTypeName), err.Error())
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, serviceSettingsTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	client := r.Meta()
	if client == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s", serviceSettingsTypeName),
			"The provider client is not configured.",
		)
		return
	}

	region := plan.RegionId.ValueString()
	if plan.RegionId.IsUnknown() || plan.RegionId.IsNull() || region == "" {
		region = client.RegionId
	}
	if region == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s", serviceSettingsTypeName),
			"No region is available from the configuration or the provider.",
		)
		return
	}

	// Persist the identity before any remote write: the settings have no delete
	// API, so a partially applied create must still be trackable in state.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), region)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("region_id"), region)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if payload, ok := serviceSettingsAgentUpgradeRequest(config, plan); ok {
		if err := modifyServiceSettings(opCtx, client, time.Until(deadline), region, serviceSettingsAgentUpgradeConfig, "AgentUpgradeConfig", payload); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: modifying AgentUpgradeConfig", serviceSettingsTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, region, "ModifyCloudAssistantSettings", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}
	if payload, ok := serviceSettingsResourceUsageRequest(config, plan); ok {
		if err := modifyServiceSettings(opCtx, client, time.Until(deadline), region, serviceSettingsResourceUsageConfig, "ResourceUsageConfig", payload); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: modifying ResourceUsageConfig", serviceSettingsTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, region, "ModifyCloudAssistantSettings", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}

	model, err := waitServiceSettingsApplied(opCtx, client, region, config, plan, time.Until(deadline))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading settings", serviceSettingsTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, region, "DescribeCloudAssistantSettings", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model.Id = types.StringValue(region)
	model.RegionId = types.StringValue(region)
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *serviceSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state serviceSettingsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	region := state.RegionId.ValueString()
	if region == "" {
		region = state.Id.ValueString()
	}
	if region == "" {
		return
	}

	client := r.Meta()
	if client == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", serviceSettingsTypeName),
			"The provider client is not configured.",
		)
		return
	}

	model, err := readServiceSettings(ctx, client, region, serviceSettingsTimeout)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeCloudAssistantSettings", serviceSettingsTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, region, "DescribeCloudAssistantSettings", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model.Id = types.StringValue(region)
	model.RegionId = types.StringValue(region)
	model.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *serviceSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan serviceSettingsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state serviceSettingsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var config serviceSettingsResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := serviceSettingsValidatePlanKnown(config, plan); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", serviceSettingsTypeName), err.Error())
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, serviceSettingsTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	client := r.Meta()
	if client == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s", serviceSettingsTypeName),
			"The provider client is not configured.",
		)
		return
	}

	region := plan.RegionId.ValueString()
	if plan.RegionId.IsUnknown() || plan.RegionId.IsNull() || region == "" {
		region = state.RegionId.ValueString()
	}
	if region == "" {
		region = client.RegionId
	}
	if region == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s", serviceSettingsTypeName),
			"No region is available from the plan, state or provider.",
		)
		return
	}

	if serviceSettingsAgentUpgradeChanged(plan, state) {
		if payload, ok := serviceSettingsAgentUpgradeRequest(config, plan); ok {
			if err := modifyServiceSettings(opCtx, client, time.Until(deadline), region, serviceSettingsAgentUpgradeConfig, "AgentUpgradeConfig", payload); err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Updating %s: modifying AgentUpgradeConfig", serviceSettingsTypeName),
					errs.WrapErrorf(err, errs.DefaultErrorMsg, region, "ModifyCloudAssistantSettings", errs.AlibabaCloudSdkGoERROR).Error(),
				)
				return
			}
		}
	}
	if serviceSettingsResourceUsageChanged(plan, state) {
		if payload, ok := serviceSettingsResourceUsageRequest(config, plan); ok {
			if err := modifyServiceSettings(opCtx, client, time.Until(deadline), region, serviceSettingsResourceUsageConfig, "ResourceUsageConfig", payload); err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Updating %s: modifying ResourceUsageConfig", serviceSettingsTypeName),
					errs.WrapErrorf(err, errs.DefaultErrorMsg, region, "ModifyCloudAssistantSettings", errs.AlibabaCloudSdkGoERROR).Error(),
				)
				return
			}
		}
	}

	model, err := waitServiceSettingsApplied(opCtx, client, region, config, plan, time.Until(deadline))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading settings", serviceSettingsTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, region, "DescribeCloudAssistantSettings", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model.Id = types.StringValue(region)
	model.RegionId = types.StringValue(region)
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// Delete only removes the resource from the Terraform state. The settings are
// account/region-level configuration without a delete API, so the current
// values remain on the cloud. Set them to the documented defaults in the
// configuration if they must be reset.
func (r *serviceSettingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	message := fmt.Sprintf("Cannot destroy %s: Terraform will remove this resource from the state file, but the Cloud Assistant service settings in this region remain applied on the cloud. Set the attributes back to the documented defaults before destroying if they must be reset.", serviceSettingsTypeName)
	log.Printf("[WARN] %s", message)
	resp.Diagnostics.AddWarning("Cloud service settings remain after destroy", message)
}

func (r *serviceSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	region := req.ID
	if region == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s", serviceSettingsTypeName),
			"The import ID must be the region ID that stores the service settings.",
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), region)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("region_id"), region)...)
}

func serviceSettingsAgentUpgradeChanged(plan, state serviceSettingsResourceModel) bool {
	return !plan.AgentUpgradeDisableUpgrade.Equal(state.AgentUpgradeDisableUpgrade) ||
		!plan.AgentUpgradeBootstrapUpgrade.Equal(state.AgentUpgradeBootstrapUpgrade)
}

func serviceSettingsResourceUsageChanged(plan, state serviceSettingsResourceModel) bool {
	return !plan.ResourceUsageCpuLimit.Equal(state.ResourceUsageCpuLimit) ||
		!plan.ResourceUsageMemoryLimit.Equal(state.ResourceUsageMemoryLimit) ||
		!plan.ResourceUsageOverloadLimit.Equal(state.ResourceUsageOverloadLimit) ||
		!plan.ResourceUsageLogFileCountLimit.Equal(state.ResourceUsageLogFileCountLimit) ||
		!plan.ResourceUsageLogSizeLimit.Equal(state.ResourceUsageLogSizeLimit) ||
		!plan.ResourceUsageKeepScriptFile.Equal(state.ResourceUsageKeepScriptFile)
}

func serviceSettingsValidatePlanKnown(config, plan serviceSettingsResourceModel) error {
	attributes := []struct {
		name       string
		configured bool
		unknown    bool
	}{
		{"agent_upgrade_disable_upgrade", serviceSettingsBoolConfigured(config.AgentUpgradeDisableUpgrade), plan.AgentUpgradeDisableUpgrade.IsUnknown()},
		{"agent_upgrade_bootstrap_upgrade", serviceSettingsBoolConfigured(config.AgentUpgradeBootstrapUpgrade), plan.AgentUpgradeBootstrapUpgrade.IsUnknown()},
		{"resource_usage_cpu_limit", serviceSettingsInt64Configured(config.ResourceUsageCpuLimit), plan.ResourceUsageCpuLimit.IsUnknown()},
		{"resource_usage_memory_limit", serviceSettingsStringConfigured(config.ResourceUsageMemoryLimit), plan.ResourceUsageMemoryLimit.IsUnknown()},
		{"resource_usage_overload_limit", serviceSettingsInt64Configured(config.ResourceUsageOverloadLimit), plan.ResourceUsageOverloadLimit.IsUnknown()},
		{"resource_usage_log_file_count_limit", serviceSettingsInt64Configured(config.ResourceUsageLogFileCountLimit), plan.ResourceUsageLogFileCountLimit.IsUnknown()},
		{"resource_usage_log_size_limit", serviceSettingsStringConfigured(config.ResourceUsageLogSizeLimit), plan.ResourceUsageLogSizeLimit.IsUnknown()},
		{"resource_usage_keep_script_file", serviceSettingsBoolConfigured(config.ResourceUsageKeepScriptFile), plan.ResourceUsageKeepScriptFile.IsUnknown()},
	}
	for _, attribute := range attributes {
		if attribute.configured && attribute.unknown {
			return fmt.Errorf("%s is configured but its value is still unknown during apply", attribute.name)
		}
	}
	return nil
}

// serviceSettingsAgentUpgradeRequest builds the AgentUpgradeConfig payload.
// Whether an attribute is managed is decided from the configuration; the value
// comes from the plan, which is final during apply even when the configuration
// still carries an unknown value. Unmanaged attributes are omitted so the API
// keeps their current values.
func serviceSettingsAgentUpgradeRequest(config, plan serviceSettingsResourceModel) (map[string]interface{}, bool) {
	payload := make(map[string]interface{})
	if serviceSettingsBoolConfigured(config.AgentUpgradeDisableUpgrade) {
		payload["DisableUpgrade"] = plan.AgentUpgradeDisableUpgrade.ValueBool()
	}
	if serviceSettingsBoolConfigured(config.AgentUpgradeBootstrapUpgrade) {
		payload["BootstrapUpgrade"] = plan.AgentUpgradeBootstrapUpgrade.ValueBool()
	}
	return payload, len(payload) > 0
}

func serviceSettingsResourceUsageRequest(config, plan serviceSettingsResourceModel) (map[string]interface{}, bool) {
	payload := make(map[string]interface{})
	if serviceSettingsInt64Configured(config.ResourceUsageCpuLimit) {
		payload["CpuLimit"] = plan.ResourceUsageCpuLimit.ValueInt64()
	}
	if serviceSettingsStringConfigured(config.ResourceUsageMemoryLimit) {
		payload["MemoryLimit"] = plan.ResourceUsageMemoryLimit.ValueString()
	}
	if serviceSettingsInt64Configured(config.ResourceUsageOverloadLimit) {
		payload["OverloadLimit"] = plan.ResourceUsageOverloadLimit.ValueInt64()
	}
	if serviceSettingsInt64Configured(config.ResourceUsageLogFileCountLimit) {
		payload["LogFileCountLimit"] = plan.ResourceUsageLogFileCountLimit.ValueInt64()
	}
	if serviceSettingsStringConfigured(config.ResourceUsageLogSizeLimit) {
		payload["LogSizeLimit"] = plan.ResourceUsageLogSizeLimit.ValueString()
	}
	if serviceSettingsBoolConfigured(config.ResourceUsageKeepScriptFile) {
		payload["KeepScriptFile"] = plan.ResourceUsageKeepScriptFile.ValueBool()
	}
	return payload, len(payload) > 0
}

func serviceSettingsBoolConfigured(value types.Bool) bool {
	return !value.IsNull()
}

func serviceSettingsInt64Configured(value types.Int64) bool {
	return !value.IsNull()
}

func serviceSettingsStringConfigured(value types.String) bool {
	return !value.IsNull()
}

// waitServiceSettingsApplied polls DescribeCloudAssistantSettings until every
// managed value is observable, so an asynchronous apply cannot persist a stale
// value into state.
func waitServiceSettingsApplied(ctx context.Context, client *tfclient.AliyunClient, region string, config, plan serviceSettingsResourceModel, timeout time.Duration) (serviceSettingsResourceModel, error) {
	deadline, _ := ctx.Deadline()
	latest := serviceSettingsResourceModel{}
	mismatch := "no settings response received"
	var refreshErr error
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"matched"}, timeout, 2*time.Second, func() (interface{}, string, error) {
		model, err := readServiceSettings(ctx, client, region, time.Until(deadline))
		if err != nil {
			refreshErr = err
			return nil, "", err
		}
		latest = model
		mismatch = serviceSettingsMismatch(model, config, plan)
		if serviceSettingsMatchConfig(model, config, plan) {
			return model, "matched", nil
		}
		return model, "pending", nil
	})
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		if refreshErr != nil {
			return latest, refreshErr
		}
		return latest, fmt.Errorf("timed out waiting for the service settings in %s to reflect the configuration (%s): %w", region, mismatch, err)
	}
	return raw.(serviceSettingsResourceModel), nil
}

func serviceSettingsMismatch(model, config, plan serviceSettingsResourceModel) string {
	var mismatches []string
	check := func(name string, expected, actual string) {
		if expected != actual {
			mismatches = append(mismatches, fmt.Sprintf("%s expected=%s observed=%s", name, expected, actual))
		}
	}
	if serviceSettingsBoolConfigured(config.AgentUpgradeDisableUpgrade) {
		check("agent_upgrade_disable_upgrade", fmt.Sprint(plan.AgentUpgradeDisableUpgrade.ValueBool()), fmt.Sprint(model.AgentUpgradeDisableUpgrade.ValueBool()))
	}
	if serviceSettingsBoolConfigured(config.AgentUpgradeBootstrapUpgrade) {
		check("agent_upgrade_bootstrap_upgrade", fmt.Sprint(plan.AgentUpgradeBootstrapUpgrade.ValueBool()), fmt.Sprint(model.AgentUpgradeBootstrapUpgrade.ValueBool()))
	}
	if serviceSettingsInt64Configured(config.ResourceUsageCpuLimit) {
		check("resource_usage_cpu_limit", fmt.Sprint(plan.ResourceUsageCpuLimit.ValueInt64()), fmt.Sprint(model.ResourceUsageCpuLimit.ValueInt64()))
	}
	if serviceSettingsStringConfigured(config.ResourceUsageMemoryLimit) {
		check("resource_usage_memory_limit", plan.ResourceUsageMemoryLimit.ValueString(), model.ResourceUsageMemoryLimit.ValueString())
	}
	if serviceSettingsInt64Configured(config.ResourceUsageOverloadLimit) {
		check("resource_usage_overload_limit", fmt.Sprint(plan.ResourceUsageOverloadLimit.ValueInt64()), fmt.Sprint(model.ResourceUsageOverloadLimit.ValueInt64()))
	}
	if serviceSettingsInt64Configured(config.ResourceUsageLogFileCountLimit) {
		check("resource_usage_log_file_count_limit", fmt.Sprint(plan.ResourceUsageLogFileCountLimit.ValueInt64()), fmt.Sprint(model.ResourceUsageLogFileCountLimit.ValueInt64()))
	}
	if serviceSettingsStringConfigured(config.ResourceUsageLogSizeLimit) {
		check("resource_usage_log_size_limit", plan.ResourceUsageLogSizeLimit.ValueString(), model.ResourceUsageLogSizeLimit.ValueString())
	}
	if serviceSettingsBoolConfigured(config.ResourceUsageKeepScriptFile) {
		check("resource_usage_keep_script_file", fmt.Sprint(plan.ResourceUsageKeepScriptFile.ValueBool()), fmt.Sprint(model.ResourceUsageKeepScriptFile.ValueBool()))
	}
	return strings.Join(mismatches, "; ")
}

func serviceSettingsMatchConfig(model, config, plan serviceSettingsResourceModel) bool {
	if serviceSettingsBoolConfigured(config.AgentUpgradeDisableUpgrade) &&
		model.AgentUpgradeDisableUpgrade.ValueBool() != plan.AgentUpgradeDisableUpgrade.ValueBool() {
		return false
	}
	if serviceSettingsBoolConfigured(config.AgentUpgradeBootstrapUpgrade) &&
		model.AgentUpgradeBootstrapUpgrade.ValueBool() != plan.AgentUpgradeBootstrapUpgrade.ValueBool() {
		return false
	}
	if serviceSettingsInt64Configured(config.ResourceUsageCpuLimit) &&
		model.ResourceUsageCpuLimit.ValueInt64() != plan.ResourceUsageCpuLimit.ValueInt64() {
		return false
	}
	if serviceSettingsStringConfigured(config.ResourceUsageMemoryLimit) &&
		model.ResourceUsageMemoryLimit.ValueString() != plan.ResourceUsageMemoryLimit.ValueString() {
		return false
	}
	if serviceSettingsInt64Configured(config.ResourceUsageOverloadLimit) &&
		model.ResourceUsageOverloadLimit.ValueInt64() != plan.ResourceUsageOverloadLimit.ValueInt64() {
		return false
	}
	if serviceSettingsInt64Configured(config.ResourceUsageLogFileCountLimit) &&
		model.ResourceUsageLogFileCountLimit.ValueInt64() != plan.ResourceUsageLogFileCountLimit.ValueInt64() {
		return false
	}
	if serviceSettingsStringConfigured(config.ResourceUsageLogSizeLimit) &&
		model.ResourceUsageLogSizeLimit.ValueString() != plan.ResourceUsageLogSizeLimit.ValueString() {
		return false
	}
	if serviceSettingsBoolConfigured(config.ResourceUsageKeepScriptFile) &&
		model.ResourceUsageKeepScriptFile.ValueBool() != plan.ResourceUsageKeepScriptFile.ValueBool() {
		return false
	}
	return true
}

func modifyServiceSettings(ctx context.Context, client *tfclient.AliyunClient, timeout time.Duration, region, settingType, parameter string, payload map[string]interface{}) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	request := map[string]interface{}{
		"RegionId":    region,
		"SettingType": settingType,
		parameter:     string(raw),
	}
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultWritePolicy().WithExtraRetryable(isServiceSettingsSlrCreationError), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPostWithContext(ctx, "Ecs", "2014-05-26", "ModifyCloudAssistantSettings", nil, request)
	})
	logs.AddDebug("ModifyCloudAssistantSettings", response, request)
	return err
}

// isServiceSettingsSlrCreationError matches only the exact SLR-creation busy
// business code, avoiding the loose prefix/substring matching of the generic
// extra-code helper.
func isServiceSettingsSlrCreationError(err error) bool {
	for {
		complexErr, ok := err.(*errs.ComplexError)
		if !ok || complexErr.Cause == nil {
			break
		}
		err = complexErr.Cause
	}
	var sdkErr *tea.SDKError
	if stderrors.As(err, &sdkErr) {
		return tea.StringValue(sdkErr.Code) == serviceSettingsSlrCreationCode
	}
	var serverErr *sdkerrors.ServerError
	if stderrors.As(err, &serverErr) {
		return serverErr.ErrorCode() == serviceSettingsSlrCreationCode
	}
	return false
}

// readServiceSettings reads the managed setting families in one
// DescribeCloudAssistantSettings call. The defaults below mirror the documented
// API defaults and are used when the service omits a field.
func readServiceSettings(ctx context.Context, client *tfclient.AliyunClient, region string, timeout time.Duration) (serviceSettingsResourceModel, error) {
	var model serviceSettingsResourceModel
	request := map[string]interface{}{
		"RegionId":    region,
		"SettingType": []string{serviceSettingsAgentUpgradeConfig, serviceSettingsResourceUsageConfig},
	}
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "Ecs", "2014-05-26", "DescribeCloudAssistantSettings", nil, request)
	})
	logs.AddDebug("DescribeCloudAssistantSettings", response, request)
	if err != nil {
		return model, err
	}

	agentUpgrade := serviceSettingsObject(response["AgentUpgradeConfig"])
	model.AgentUpgradeDisableUpgrade = types.BoolValue(serviceSettingsBool(agentUpgrade, "DisableUpgrade", false))
	model.AgentUpgradeBootstrapUpgrade = types.BoolValue(serviceSettingsBool(agentUpgrade, "BootstrapUpgrade", true))

	resourceUsage := serviceSettingsObject(response["ResourceUsageConfig"])
	model.ResourceUsageCpuLimit = types.Int64Value(serviceSettingsInt64(resourceUsage, "CpuLimit", 20))
	model.ResourceUsageMemoryLimit = types.StringValue(serviceSettingsString(resourceUsage, "MemoryLimit", "50MB"))
	model.ResourceUsageOverloadLimit = types.Int64Value(serviceSettingsInt64(resourceUsage, "OverloadLimit", 3))
	model.ResourceUsageLogFileCountLimit = types.Int64Value(serviceSettingsInt64(resourceUsage, "LogFileCountLimit", 30))
	model.ResourceUsageLogSizeLimit = types.StringValue(serviceSettingsString(resourceUsage, "LogSizeLimit", "100MB"))
	model.ResourceUsageKeepScriptFile = types.BoolValue(serviceSettingsBool(resourceUsage, "KeepScriptFile", false))

	return model, nil
}

func serviceSettingsObject(value interface{}) map[string]interface{} {
	if object, ok := value.(map[string]interface{}); ok {
		return object
	}
	return nil
}

func serviceSettingsBool(object map[string]interface{}, key string, defaultValue bool) bool {
	if value, ok := object[key]; ok {
		if parsed, ok := value.(bool); ok {
			return parsed
		}
		log.Printf("[WARN] %s: expected bool in DescribeCloudAssistantSettings response, got %T", key, value)
	}
	return defaultValue
}

func serviceSettingsInt64(object map[string]interface{}, key string, defaultValue int64) int64 {
	value, ok := object[key]
	if !ok {
		return defaultValue
	}
	switch parsed := value.(type) {
	case float64:
		return int64(parsed)
	case int:
		return int64(parsed)
	case int64:
		return parsed
	case json.Number:
		if number, err := parsed.Int64(); err == nil {
			return number
		}
	case string:
		if number, err := strconv.ParseInt(parsed, 10, 64); err == nil {
			return number
		}
	}
	log.Printf("[WARN] %s: expected integer in DescribeCloudAssistantSettings response, got %T", key, value)
	return defaultValue
}

func serviceSettingsString(object map[string]interface{}, key, defaultValue string) string {
	value, ok := object[key]
	if !ok {
		return defaultValue
	}
	if parsed, ok := value.(string); ok {
		if parsed != "" {
			return parsed
		}
		return defaultValue
	}
	log.Printf("[WARN] %s: expected string in DescribeCloudAssistantSettings response, got %T", key, value)
	return defaultValue
}
