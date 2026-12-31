package ecs

import (
	"context"
	"fmt"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/action"
	actionschema "github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	instanceOperationTypeName           = "alicloud_ecs_instance_operation"
	instanceOperationAPIVersion         = "2014-05-26"
	instanceOperationInvokeTimeout      = 2 * time.Minute
	instanceOperationDescribeTimeout    = 1 * time.Minute
	instanceOperationWaitTimeout        = 10 * time.Minute
	instanceOperationRebootLeaveTimeout = 2 * time.Minute
	instanceOperationPollInterval       = 5 * time.Second

	instanceOperationStart  = "start"
	instanceOperationStop   = "stop"
	instanceOperationReboot = "reboot"
)

// instanceOperationAPIName maps each supported operation to the ECS API action
// that carries it out.
var instanceOperationAPIName = map[string]string{
	instanceOperationStart:  "StartInstance",
	instanceOperationStop:   "StopInstance",
	instanceOperationReboot: "RebootInstance",
}

// instanceOperationArgs lists the operation-specific optional arguments each
// operation accepts. Arguments outside this set are rejected instead of being
// silently dropped, so a misapplied argument surfaces to the practitioner.
// `dry_run` applies to every operation and is not listed here.
var instanceOperationArgs = map[string][]string{
	instanceOperationStart:  {"init_local_disk"},
	instanceOperationStop:   {"force_stop", "stopped_mode", "confirm_stop"},
	instanceOperationReboot: {"force_stop"},
}

var _ action.Action = &instanceOperationAction{}

func NewInstanceOperationAction() action.Action {
	return &instanceOperationAction{}
}

type instanceOperationAction struct {
	fwadapt.ActionBase
}

type instanceOperationConfigModel struct {
	RegionId      types.String `tfsdk:"region_id"`
	InstanceId    types.String `tfsdk:"instance_id"`
	Operation     types.String `tfsdk:"operation"`
	ForceStop     types.Bool   `tfsdk:"force_stop"`
	StoppedMode   types.String `tfsdk:"stopped_mode"`
	ConfirmStop   types.Bool   `tfsdk:"confirm_stop"`
	InitLocalDisk types.Bool   `tfsdk:"init_local_disk"`
	DryRun        types.Bool   `tfsdk:"dry_run"`
}

func (a *instanceOperationAction) Metadata(_ context.Context, _ action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = instanceOperationTypeName
}

func (a *instanceOperationAction) Schema(_ context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = actionschema.Schema{
		Description: "Performs a power operation (start, stop, or reboot) on an ECS instance and then waits for the instance to reach the expected status. The action is a one-shot imperative operation: it keeps no state and does not create, query, or delete instances.",
		Attributes: map[string]actionschema.Attribute{
			"region_id": actionschema.StringAttribute{
				Optional:    true,
				Description: "The ID of the region where the ECS instance exists. When omitted, the region configured in the provider is used. The request is sent to the provider's configured endpoint, so an explicit value must match the provider region.",
			},
			"instance_id": actionschema.StringAttribute{
				Required:    true,
				Description: "The ID of the ECS instance the power operation is performed on.",
			},
			"operation": actionschema.StringAttribute{
				Required:    true,
				Description: "The power operation to perform. Valid values: `start` (calls StartInstance and waits for `Running`), `stop` (calls StopInstance and waits for `Stopped`), and `reboot` (calls RebootInstance and waits for the instance to cycle back to `Running`).",
				Validators: []validator.String{
					stringvalidator.OneOf(instanceOperationStart, instanceOperationStop, instanceOperationReboot),
				},
			},
			"force_stop": actionschema.BoolAttribute{
				Optional:    true,
				Description: "Specifies whether to forcibly stop or reboot the instance. A forced operation is equivalent to a shutdown and may lose data. Applies to the `stop` and `reboot` operations only. When omitted, the request carries no value and the API default (`false`) is used.",
			},
			"stopped_mode": actionschema.StringAttribute{
				Optional:    true,
				Description: "The billing method of the instance after it is stopped. Valid values: `StopCharging` (economical mode, the instance stops being billed for compute resources) and `KeepCharging` (the instance keeps being billed). Applies to the `stop` operation only. When omitted, the account-level default applies.",
				Validators: []validator.String{
					stringvalidator.OneOf("StopCharging", "KeepCharging"),
				},
			},
			"confirm_stop": actionschema.BoolAttribute{
				Optional:    true,
				Description: "Specifies whether to release the instance in economical mode (`StopCharging`). Applies to the `stop` operation only. When omitted, the request carries no value.",
			},
			"init_local_disk": actionschema.BoolAttribute{
				Optional:    true,
				Description: "Specifies whether to restore the data of local disks to the initial state of the image when starting the instance. Applies to the `start` operation only. When omitted, the request carries no value and the API default (`false`) is used.",
			},
			"dry_run": actionschema.BoolAttribute{
				Optional:    true,
				Description: "Specifies whether to perform only a dry run, without performing the actual request. When `true`, the API validates the parameters and the instance status but performs no operation, and the action does not wait for a status change. Defaults to `false`.",
			},
		},
	}
}

func (a *instanceOperationAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var config instanceOperationConfigModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := a.Meta()
	if client == nil {
		resp.Diagnostics.AddError(
			"Provider Meta Not Injected",
			fmt.Sprintf("The %s action ended Configure without the provider meta. Please report this issue to the provider developers.", instanceOperationTypeName),
		)
		return
	}

	if client.RegionId == "" {
		resp.Diagnostics.AddError(
			"Missing Provider Region",
			"The provider region is empty. Configure region in the provider block.",
		)
		return
	}
	regionId := client.RegionId
	if !config.RegionId.IsNull() && !config.RegionId.IsUnknown() && config.RegionId.ValueString() != "" {
		regionId = config.RegionId.ValueString()
	}
	if regionId != client.RegionId {
		resp.Diagnostics.AddError(
			"Region Mismatch",
			fmt.Sprintf("The region_id argument %q does not match the provider region %q. The request is sent to the provider's configured endpoint, so region_id must match the provider region or be omitted.", regionId, client.RegionId),
		)
		return
	}

	instanceId := config.InstanceId.ValueString()
	if instanceId == "" {
		resp.Diagnostics.AddError(
			"Invalid Instance Id",
			"The instance_id argument must not be empty.",
		)
		return
	}

	operation := config.Operation.ValueString()
	apiName, ok := instanceOperationAPIName[operation]
	if !ok {
		resp.Diagnostics.AddError(
			"Invalid Operation",
			fmt.Sprintf("The operation argument %q is not supported. Valid values are %q, %q and %q.", operation, instanceOperationStart, instanceOperationStop, instanceOperationReboot),
		)
		return
	}

	if err := validateInstanceOperationArgs(operation, config); err != nil {
		resp.Diagnostics.AddError("Invalid Operation Arguments", err.Error())
		return
	}

	request := map[string]interface{}{
		"RegionId":   regionId,
		"InstanceId": instanceId,
	}
	dryRun := false
	if v, set := instanceOperationBoolValue(config.DryRun); set {
		request["DryRun"] = v
		dryRun = v
	}
	switch operation {
	case instanceOperationStart:
		if v, set := instanceOperationBoolValue(config.InitLocalDisk); set {
			request["InitLocalDisk"] = v
		}
	case instanceOperationStop:
		if v, set := instanceOperationBoolValue(config.ForceStop); set {
			request["ForceStop"] = v
		}
		if v, set := instanceOperationBoolValue(config.ConfirmStop); set {
			request["ConfirmStop"] = v
		}
		if !config.StoppedMode.IsNull() && !config.StoppedMode.IsUnknown() && config.StoppedMode.ValueString() != "" {
			request["StoppedMode"] = config.StoppedMode.ValueString()
		}
	case instanceOperationReboot:
		if v, set := instanceOperationBoolValue(config.ForceStop); set {
			request["ForceStop"] = v
		}
	}

	if resp.SendProgress != nil {
		resp.SendProgress(action.InvokeProgressEvent{
			Message: fmt.Sprintf("Performing %s on ECS instance %s (calling %s)", operation, instanceId, apiName),
		})
	}

	opCtx, cancel := context.WithTimeout(ctx, instanceOperationInvokeTimeout)
	defer cancel()
	response, err := helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(instanceOperationInvokeTimeout), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(opCtx, "Ecs", instanceOperationAPIVersion, apiName, nil, request)
	})
	logs.AddDebug(apiName, response, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Error invoking %s: calling %s", instanceOperationTypeName, apiName),
			errs.WrapErrorf(err, "Error invoking %s: calling %s", instanceOperationTypeName, apiName).Error(),
		)
		return
	}

	if dryRun {
		if resp.SendProgress != nil {
			resp.SendProgress(action.InvokeProgressEvent{
				Message: fmt.Sprintf("%s dry run succeeded for instance %s with RequestId %v. No operation was performed and the instance status was not queried.", apiName, instanceId, response["RequestId"]),
			})
		}
		return
	}

	if resp.SendProgress != nil {
		resp.SendProgress(action.InvokeProgressEvent{
			Message: fmt.Sprintf("%s accepted for instance %s with RequestId %v. Waiting for the instance to reach the expected status.", apiName, instanceId, response["RequestId"]),
		})
	}

	status, err := a.waitForTargetStatus(ctx, client, instanceId, operation)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Error invoking %s: waiting for instance status after %s", instanceOperationTypeName, apiName),
			errs.WrapErrorf(err, "Error invoking %s: waiting for instance status after %s", instanceOperationTypeName, apiName).Error(),
		)
		return
	}

	if resp.SendProgress != nil {
		resp.SendProgress(action.InvokeProgressEvent{
			Message: fmt.Sprintf("ECS instance %s reached status %s after %s.", instanceId, status, operation),
		})
	}
}

// waitForTargetStatus blocks until the instance reaches the status expected for
// the operation, then reports the observed status.
func (a *instanceOperationAction) waitForTargetStatus(ctx context.Context, client *tfclient.AliyunClient, instanceId, operation string) (string, error) {
	waitCtx, cancel := context.WithTimeout(ctx, instanceOperationWaitTimeout)
	defer cancel()

	// A reboot cycles a Running instance through Stopping/Starting back to
	// Running. Waiting for Running alone can read the pre-reboot Running status
	// and return before the instance actually cycles, so first wait for it to
	// leave Running. That phase is best-effort and bounded: if the instance is
	// still Running when it elapses (a very fast reboot, or one that never
	// started), the second phase still confirms the final Running status.
	if operation == instanceOperationReboot {
		leaveCtx, leaveCancel := context.WithTimeout(waitCtx, instanceOperationRebootLeaveTimeout)
		_, _ = pollInstanceOperationStatus(leaveCtx, client, instanceId, func(status string) bool {
			return status != string(Running)
		})
		leaveCancel()
	}

	target := string(Running)
	if operation == instanceOperationStop {
		target = string(Stopped)
	}
	return pollInstanceOperationStatus(waitCtx, client, instanceId, func(status string) bool {
		return status == target
	})
}

// pollInstanceOperationStatus repeatedly calls DescribeInstanceAttribute until
// done accepts the reported status or ctx is done. It checks before sleeping so
// a status that already satisfies done returns without waiting.
func pollInstanceOperationStatus(ctx context.Context, client *tfclient.AliyunClient, instanceId string, done func(string) bool) (string, error) {
	const apiName = "DescribeInstanceAttribute"
	request := map[string]interface{}{
		"RegionId":   client.RegionId,
		"InstanceId": instanceId,
	}
	lastStatus := ""
	for {
		response, err := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(instanceOperationDescribeTimeout), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return client.RpcPostWithContext(ctx, "Ecs", instanceOperationAPIVersion, apiName, nil, request)
		})
		logs.AddDebug(apiName, response, request)
		if err != nil {
			return lastStatus, err
		}
		status, _ := response["Status"].(string)
		lastStatus = status
		if done(status) {
			return status, nil
		}
		select {
		case <-ctx.Done():
			return lastStatus, fmt.Errorf("timed out waiting for ECS instance %s to reach the target status; last observed status %q: %w", instanceId, lastStatus, ctx.Err())
		case <-time.After(instanceOperationPollInterval):
		}
	}
}

// instanceOperationBoolValue reports the configured boolean and whether the
// practitioner set it explicitly, so an unset optional argument is never sent
// as a false value that would override an API default.
func instanceOperationBoolValue(v types.Bool) (bool, bool) {
	if v.IsNull() || v.IsUnknown() {
		return false, false
	}
	return v.ValueBool(), true
}

// validateInstanceOperationArgs rejects optional arguments that do not apply to
// the selected operation, so a mistake such as setting stopped_mode on a start
// surfaces instead of being ignored.
func validateInstanceOperationArgs(operation string, config instanceOperationConfigModel) error {
	allowed := map[string]bool{}
	for _, name := range instanceOperationArgs[operation] {
		allowed[name] = true
	}
	// A fixed order keeps the diagnostic deterministic.
	fields := []struct {
		name string
		set  bool
	}{
		{"force_stop", !config.ForceStop.IsNull() && !config.ForceStop.IsUnknown()},
		{"stopped_mode", !config.StoppedMode.IsNull() && !config.StoppedMode.IsUnknown() && config.StoppedMode.ValueString() != ""},
		{"confirm_stop", !config.ConfirmStop.IsNull() && !config.ConfirmStop.IsUnknown()},
		{"init_local_disk", !config.InitLocalDisk.IsNull() && !config.InitLocalDisk.IsUnknown()},
	}
	var invalid []string
	for _, field := range fields {
		if field.set && !allowed[field.name] {
			invalid = append(invalid, field.name)
		}
	}
	if len(invalid) > 0 {
		return fmt.Errorf("the argument(s) %v do not apply to operation %q, which supports %v", invalid, operation, instanceOperationArgs[operation])
	}
	return nil
}
