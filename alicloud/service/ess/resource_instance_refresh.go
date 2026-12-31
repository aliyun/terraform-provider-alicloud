package ess

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"

	tea "github.com/alibabacloud-go/tea/tea"
	sdkerrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/denverdino/aliyungo/common"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
)

var instanceRefreshStatusActions = []string{"Cancel", "Rollback", "Suspend", "Resume"}

var instanceRefreshLegacyStatusActions = map[string]string{
	"Cancelled":          "Cancel",
	"RollbackSuccessful": "Rollback",
}

var (
	errInstanceRefreshWaitNotFound = errors.New("instance refresh task not found while waiting")
	errInstanceRefreshWaitRead     = errors.New("instance refresh describe failed while waiting")
	errInstanceRefreshWaitFailed   = errors.New("instance refresh task reached a failed state while waiting")
)

// instanceRefreshIsPropagatedErrorCode reports whether a service error code is an
// authorization, setup, parameter, credential, or retryable transient error whose
// rejection must keep the previous command for a later retry instead of consuming it.
func instanceRefreshIsPropagatedErrorCode(code string) bool {
	for _, prefix := range []string{
		"Forbidden",
		"AccessDenied",
		"NoPermission",
		"UserNotAuthorize",
		"ServiceNotEnabled",
		"MissingSecurityToken",
		"RAM.",
		"InvalidParameter",
		"MissingParameter",
		"InvalidAccessKeyId",
		"SignatureDoesNotMatch",
		"InvalidOperation.Conflict",
		"IDEMPOTENCE_PROCESSING",
		"LastActivity.NotFinished",
	} {
		if strings.HasPrefix(code, prefix) {
			return true
		}
	}
	return false
}

// instanceRefreshServiceRejection returns the HTTP status and API error code of a
// structured Alibaba Cloud service response; local client/setup errors return ok=false.
func instanceRefreshServiceRejection(err error) (status int, code string, ok bool) {
	for err != nil {
		if ce, isComplex := err.(*errs.ComplexError); isComplex {
			err = ce.Cause
			continue
		}
		if ce, isComplex := err.(errs.ComplexError); isComplex {
			err = ce.Cause
			continue
		}
		break
	}
	if err == nil {
		return 0, "", false
	}
	switch e := err.(type) {
	case *tea.SDKError:
		return tea.IntValue(e.StatusCode), tea.StringValue(e.Code), true
	case *sdkerrors.ServerError:
		return e.HttpStatus(), e.ErrorCode(), true
	case *common.Error:
		return e.StatusCode, e.Code, true
	}
	return 0, "", false
}

// instanceRefreshIsNotFoundError proves the refresh task is absent: a typed 404
// or response-code-404 from the SDK, or the provider's own ResourceNotfound
// path. The loose errs.NotFoundError also matches substring/code patterns that
// authorization or other non-absence failures can carry, which would wrongly
// clear a live resource from state.
func instanceRefreshIsNotFoundError(err error) bool {
	for err != nil {
		if errs.IsProviderNotFound(err) || errs.IsTypedNotFound(err) || errs.IsResponseCodeNotFound(err) {
			return true
		}
		switch typed := err.(type) {
		case *errs.ComplexError:
			err = typed.Cause
		case errs.ComplexError:
			err = typed.Cause
		case interface{ Unwrap() error }:
			err = typed.Unwrap()
		default:
			return false
		}
	}
	return false
}

func instanceRefreshStatusIsLegacyAction(status string) bool {
	_, ok := instanceRefreshLegacyStatusActions[status]
	return ok
}

func instanceRefreshStatusIsTerminal(status string) bool {
	switch status {
	case "Successful", "Failed", "Cancelled", "RollbackSuccessful", "RollbackFailed":
		return true
	default:
		return false
	}
}

func instanceRefreshStatusInList(status string, statuses []string) bool {
	for _, candidate := range statuses {
		if candidate == status {
			return true
		}
	}
	return false
}

func instanceRefreshDescribeStatus(object map[string]interface{}) (string, error) {
	status, ok := object["Status"].(string)
	if !ok || status == "" {
		return "", fmt.Errorf("unexpected Status in DescribeInstanceRefreshes response")
	}
	return status, nil
}

// instanceRefreshWaitStates classifies every observed DescribeInstanceRefreshes
// status for a requested action: pending statuses keep polling, target and converged
// statuses finish the wait, and failed statuses abort with an explicit diagnostic.
func instanceRefreshWaitStates(actionKey string) (target string, pending, converged, failed []string, ok bool) {
	switch actionKey {
	case "Cancel":
		return "Cancelled",
			[]string{"Pending", "InProgress", "Paused", "CheckpointPause", "Cancelling", "RollbackInProgress"},
			[]string{"Successful", "RollbackSuccessful"},
			[]string{"Failed", "RollbackFailed"}, true
	case "Rollback":
		return "RollbackSuccessful",
			[]string{"Pending", "InProgress", "Paused", "CheckpointPause", "Cancelling", "RollbackInProgress"},
			[]string{"Successful", "Cancelled"},
			[]string{"Failed", "RollbackFailed"}, true
	case "Suspend":
		return "Paused",
			[]string{"Pending", "InProgress", "CheckpointPause", "Cancelling", "RollbackInProgress"},
			[]string{"Successful", "Cancelled", "RollbackSuccessful"},
			[]string{"Failed", "RollbackFailed"}, true
	case "Resume":
		return "InProgress",
			[]string{"Pending", "Paused", "CheckpointPause", "Cancelling", "RollbackInProgress"},
			[]string{"Successful", "Cancelled", "RollbackSuccessful"},
			[]string{"Failed", "RollbackFailed"}, true
	default:
		return "", nil, nil, nil, false
	}
}

func waitInstanceRefreshStatus(ctx context.Context, essService EssService, id, target string, pending, converged, failed []string, timeout time.Duration) error {
	targets := append([]string{target}, converged...)
	stateConf := helper.BuildStateConf(pending, targets, timeout, 1*time.Second, func() (interface{}, string, error) {
		object, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return essService.DescribeInstanceRefreshWithContext(ctx, id)
		})
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return nil, "", err
			}
			if instanceRefreshIsNotFoundError(err) {
				return nil, "", fmt.Errorf("%w: %v", errInstanceRefreshWaitNotFound, err)
			}
			return nil, "", fmt.Errorf("%w: %v", errInstanceRefreshWaitRead, err)
		}
		currentStatus, err := instanceRefreshDescribeStatus(object)
		if err != nil {
			return nil, "", fmt.Errorf("%w: %v", errInstanceRefreshWaitRead, err)
		}
		if instanceRefreshStatusInList(currentStatus, failed) {
			return nil, "", fmt.Errorf("%w: %s is %s", errInstanceRefreshWaitFailed, id, currentStatus)
		}
		return object, currentStatus, nil
	})
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

type instanceRefreshFailureOutcome int

const (
	instanceRefreshFailureRetry instanceRefreshFailureOutcome = iota
	instanceRefreshFailureConverged
	instanceRefreshFailureTerminalFailed
	instanceRefreshFailureNotFound
)

// reconcileInstanceRefreshActionFailure re-reads the task status after an
// action request, wait, or timeout fails. A legal long-running action that has
// already reached the requested target or any reachable terminal state consumes
// the one-shot command instead of restoring it for another resend; only a task
// that is still pending (or whose status cannot be confirmed) requires a retry.
func reconcileInstanceRefreshActionFailure(essService EssService, id, target string, converged, failed []string) (instanceRefreshFailureOutcome, string) {
	readCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	object, err := helper.RetryWithPolicy(readCtx, 30*time.Second, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return essService.DescribeInstanceRefreshWithContext(readCtx, id)
	})
	if err != nil {
		if instanceRefreshIsNotFoundError(err) {
			return instanceRefreshFailureNotFound, ""
		}
		return instanceRefreshFailureRetry, ""
	}
	status, err := instanceRefreshDescribeStatus(object)
	if err != nil {
		return instanceRefreshFailureRetry, ""
	}
	if instanceRefreshStatusInList(status, failed) {
		return instanceRefreshFailureTerminalFailed, status
	}
	if status == target || instanceRefreshStatusInList(status, converged) {
		return instanceRefreshFailureConverged, status
	}
	return instanceRefreshFailureRetry, status
}

func instanceRefreshIsTimeoutError(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var timeoutErr *retry.TimeoutError
	return errors.As(err, &timeoutErr)
}

func instanceRefreshIsActionRejection(err error) bool {
	if helper.ClassifyRetryError(err, nil) != helper.RetryClassNonRetryable {
		return false
	}
	status, code, ok := instanceRefreshServiceRejection(err)
	if !ok || status >= 500 || code == "" {
		return false
	}
	return !instanceRefreshIsPropagatedErrorCode(code)
}

func resourceAlicloudEssInstanceRefresh() *schema.Resource {
	return &schema.Resource{
		Create:      resourceAliyunEssInstanceRefreshCreate,
		ReadContext: resourceAliyunEssInstanceRefreshReadContext,
		Update:      resourceAliyunEssInstanceRefreshUpdate,
		Delete:      resourceAliyunEssInstanceRefreshDelete,

		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Update: schema.DefaultTimeout(20 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"scaling_group_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"min_healthy_percentage": {
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validators.IntBetween(0, 100),
				Computed:     true,
			},
			"max_healthy_percentage": {
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validators.IntBetween(100, 200),
				Computed:     true,
			},
			"desired_configuration_image_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"desired_configuration_launch_template_id": {
				Type:     schema.TypeString,
				ForceNew: true,
				Optional: true,
			},
			"desired_configuration_launch_template_version": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"desired_configuration_launch_template_overrides": {
				Optional: true,
				Type:     schema.TypeList,
				ForceNew: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"instance_type": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
			"desired_configuration_containers": {
				Optional: true,
				Type:     schema.TypeList,
				ForceNew: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"image": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"environment_vars": {
							Type:     schema.TypeList,
							ForceNew: true,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"key": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"value": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
									"field_ref_field_path": {
										Type:     schema.TypeString,
										Optional: true,
									},
								},
							},
						},
						"commands": {
							Type:     schema.TypeList,
							Optional: true,
							ForceNew: true,
							Elem: &schema.Schema{
								Type: schema.TypeString,
							},
						},
						"args": {
							Type:     schema.TypeList,
							Optional: true,
							ForceNew: true,
							Elem: &schema.Schema{
								Type: schema.TypeString,
							},
						},
					},
				},
			},
			"skip_matching": {
				Type:     schema.TypeBool,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"status": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				DiffSuppressFunc: instanceRefreshStatusDiffSuppress,
			},
			"action": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice(instanceRefreshStatusActions, false),
			},
			"unconfirmed_action": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"checkpoints": {
				Optional: true,
				ForceNew: true,
				Type:     schema.TypeList,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"percentage": {
							Type:     schema.TypeInt,
							Optional: true,
						},
					},
				},
			},
			"checkpoint_pause_time": {
				Type:     schema.TypeInt,
				Computed: true,
				Optional: true,
				ForceNew: true,
			},
		},
	}
}

func resourceAliyunEssInstanceRefreshCreate(d *schema.ResourceData, meta interface{}) error {
	request, errRequest := buildAlicloudEssInstanceRefreshArgs(d, meta)
	if errRequest != nil {
		return errs.WrapError(errRequest)
	}
	client := meta.(*client.AliyunClient)
	wait := helper.IncrementalWait(1*time.Second, 2*time.Second)

	var raw map[string]interface{}
	var err error
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		raw, err = client.RpcPost("Ess", "2014-08-28", "StartInstanceRefresh", nil, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InvalidInstance.NoInstanceNeedBeRefreshed"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ess_instance_refresh", "StartInstanceRefresh", errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug("StartInstanceRefresh", raw, request, request)
	d.SetId(fmt.Sprint(request["ScalingGroupId"], ":", raw["InstanceRefreshTaskId"]))
	return resourceAliyunEssInstanceRefreshRead(d, meta)
}

func resourceAliyunEssInstanceRefreshRead(d *schema.ResourceData, meta interface{}) error {
	return resourceAliyunEssInstanceRefreshReadWithContext(context.Background(), d, meta)
}

func resourceAliyunEssInstanceRefreshReadContext(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if err := resourceAliyunEssInstanceRefreshReadWithContext(ctx, d, meta); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func resourceAliyunEssInstanceRefreshReadWithContext(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	essService := EssService{client}
	id := d.Id()
	readCtx, cancel := context.WithTimeout(ctx, instanceRefreshDescribeReadBudget)
	defer cancel()
	object, err := helper.RetryWithPolicy(readCtx, instanceRefreshDescribeReadBudget, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return essService.DescribeInstanceRefreshWithContext(readCtx, id)
	})

	if err != nil {
		if instanceRefreshIsNotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	d.Set("scaling_group_id", object["ScalingGroupId"])

	d.Set("status", object["Status"])
	// The service does not report this provider-side bookkeeping attribute; keep the
	// recorded value across refresh and materialize it on import so state stays stable.
	_ = d.Set("unconfirmed_action", d.Get("unconfirmed_action"))
	if object["MinHealthyPercentage"] != nil {
		d.Set("min_healthy_percentage", object["MinHealthyPercentage"])
	}
	if object["MaxHealthyPercentage"] != nil {
		d.Set("max_healthy_percentage", object["MaxHealthyPercentage"])
	}
	if v := object["DesiredConfiguration"]; v != nil {
		m := v.(map[string]interface{})
		if m["ImageId"] != nil {
			d.Set("desired_configuration_image_id", m["ImageId"])

		}
		if m["LaunchTemplateId"] != nil {
			d.Set("desired_configuration_launch_template_id", m["LaunchTemplateId"])
		}
		if m["LaunchTemplateVersion"] != nil {
			d.Set("desired_configuration_launch_template_version", m["LaunchTemplateVersion"])
		}

		if v := m["LaunchTemplateOverrides"]; v != nil {
			result := make([]map[string]interface{}, 0)
			for _, i := range v.(map[string]interface{})["LaunchTemplateOverride"].([]interface{}) {
				launchTemplateOverride := i.(map[string]interface{})
				l := map[string]interface{}{
					"instance_type": launchTemplateOverride["InstanceType"],
				}
				result = append(result, l)
			}
			err := d.Set("desired_configuration_launch_template_overrides", result)
			if err != nil {
				return errs.WrapError(err)
			}
		}
		if v := m["Containers"]; v != nil {
			result := make([]map[string]interface{}, 0)
			for _, i := range v.(map[string]interface{})["Container"].([]interface{}) {
				container := i.(map[string]interface{})
				l := map[string]interface{}{}
				if container["Name"] != nil {
					l["name"] = container["Name"]
				}
				if container["Image"] != nil {
					l["image"] = container["Image"]
				}
				if container["Commands"] != nil {
					var commands []string
					commandItem := container["Commands"].(map[string]interface{})
					for _, command := range commandItem["Command"].([]interface{}) {
						commands = append(commands, command.(string))
					}
					l["commands"] = commands
				}
				if container["Args"] != nil {
					var args []string
					argItem := container["Args"].(map[string]interface{})
					for _, arg := range argItem["Arg"].([]interface{}) {
						args = append(args, arg.(string))
					}
					l["args"] = args
				}
				if container["EnvironmentVars"] != nil {
					envVars := make([]map[string]interface{}, 0)
					for _, j := range container["EnvironmentVars"].(map[string]interface{})["EnvironmentVar"].([]interface{}) {
						envVar := j.(map[string]interface{})
						w := map[string]interface{}{}
						if envVar["Key"] != nil {
							w["key"] = envVar["Key"]
						}
						if envVar["Value"] != nil {
							w["value"] = envVar["Value"]
						}
						if envVar["FieldRefFieldPath"] != nil {
							w["field_ref_field_path"] = envVar["FieldRefFieldPath"]
						}
						envVars = append(envVars, w)
					}
					l["environment_vars"] = envVars
				}

				result = append(result, l)
			}
			err := d.Set("desired_configuration_containers", result)
			if err != nil {
				return errs.WrapError(err)
			}
		}
	}

	if object["SkipMatching"] != nil {
		d.Set("skip_matching", object["SkipMatching"])
	}
	if object["CheckpointPauseTime"] != nil {
		d.Set("checkpoint_pause_time", object["CheckpointPauseTime"])
	}

	if v := object["Checkpoints"]; v != nil {
		result := make([]map[string]interface{}, 0)
		for _, i := range v.(map[string]interface{})["Checkpoint"].([]interface{}) {
			checkpoint := i.(map[string]interface{})
			l := map[string]interface{}{}
			if checkpoint["Percentage"] != nil {
				l["percentage"] = checkpoint["Percentage"]
			}
			result = append(result, l)
		}
		err := d.Set("checkpoints", result)
		if err != nil {
			return errs.WrapError(err)
		}
	}
	return nil
}

func resourceAliyunEssInstanceRefreshDelete(d *schema.ResourceData, meta interface{}) error {

	return nil
}

// instanceRefreshActionConfigured reports whether the configuration
// explicitly requests an action. The raw protocol configuration is preferred so
// that a previously persisted action value in state never hides a legacy
// status command; the merged state/config view is only a fallback for direct
// schema diffs that carry no raw configuration.
func instanceRefreshActionConfigured(d *schema.ResourceData) bool {
	if d == nil {
		return false
	}
	raw := d.GetRawConfig()
	if !raw.IsNull() && raw.IsKnown() && raw.Type().IsObjectType() {
		if !raw.Type().HasAttribute("action") {
			return false
		}
		action := raw.GetAttr("action")
		if action.IsNull() || !action.Type().Equals(cty.String) {
			return false
		}
		if !action.IsKnown() {
			// A computed action still declares that the configuration owns the
			// command; keep status legs suppressed so it cannot produce a
			// delayed second command.
			return true
		}
		return action.AsString() != ""
	}
	action, ok := d.Get("action").(string)
	return ok && action != ""
}

func instanceRefreshStatusDiffSuppress(_, oldValue, newValue string, d *schema.ResourceData) bool {
	if oldValue == newValue {
		return false
	}
	if !instanceRefreshStatusIsLegacyAction(newValue) {
		// status is the service-reported task status. Configuring a read-only
		// status value (including unknown or legacy values) is ignored so that
		// it neither fails validation nor produces a diff. New commands are
		// requested through the action attribute.
		return true
	}
	// When action is configured, it is the only command source and status is
	// treated as a read-only observation, so the legacy status value never
	// produces a delayed command. Without action, legacy status values keep
	// the historical behavior: any change from the observed status produces a
	// plan diff and sends the request, and the service rejects it when the
	// current task state does not allow the action.
	return instanceRefreshActionConfigured(d)
}

// restoreTriggeredCommand keeps the previous command value in state when the
// action request or its wait fails, so that re-applying the same configuration
// sends the action again instead of being swallowed by the partial state
// persisted on error.
func restoreTriggeredCommand(d *schema.ResourceData, actionFromAttribute bool) {
	if actionFromAttribute {
		if old, _ := d.GetChange("action"); old != nil {
			_ = d.Set("action", old)
		}
		return
	}
	if old, _ := d.GetChange("status"); old != nil {
		_ = d.Set("status", old)
	}
}

func resourceAliyunEssInstanceRefreshUpdate(d *schema.ResourceData, meta interface{}) error {
	scalingGroupId, instanceRefreshTaskId, err := parseInstanceRefreshResourceId(d.Id())
	if err != nil {
		return err
	}
	client := meta.(*client.AliyunClient)
	request := map[string]interface{}{
		"ScalingGroupId":        scalingGroupId,
		"RegionId":              client.RegionId,
		"InstanceRefreshTaskId": instanceRefreshTaskId,
	}
	actionKey := ""
	actionFromAttribute := false
	if d.HasChange("action") {
		if value, ok := d.Get("action").(string); ok && value != "" {
			actionKey = value
			actionFromAttribute = true
		}
	}
	if actionKey == "" && d.HasChange("status") {
		if value, ok := d.Get("status").(string); ok {
			actionKey = instanceRefreshLegacyStatusActions[value]
		}
	}
	if actionKey != "" {
		unconfirmedAction, _ := d.Get("unconfirmed_action").(string)
		opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutUpdate))
		defer cancel()
		deadline, _ := opCtx.Deadline()
		var action string
		switch actionKey {
		case "Cancel":
			action = "CancelInstanceRefresh"
		case "Rollback":
			action = "RollbackInstanceRefresh"
		case "Suspend":
			action = "SuspendInstanceRefresh"
		case "Resume":
			action = "ResumeInstanceRefresh"
		default:
			restoreTriggeredCommand(d, actionFromAttribute)
			return fmt.Errorf("unsupported instance refresh action: %s", actionKey)
		}
		target, pending, converged, failed, ok := instanceRefreshWaitStates(actionKey)
		if !ok {
			restoreTriggeredCommand(d, actionFromAttribute)
			return fmt.Errorf("unsupported instance refresh action: %s", actionKey)
		}
		essService := EssService{client}
		settleActionFailure := func(operationErr error, timeoutMode bool) error {
			outcome, status := reconcileInstanceRefreshActionFailure(essService, d.Id(), target, converged, failed)
			if outcome == instanceRefreshFailureNotFound {
				_ = d.Set("unconfirmed_action", "")
				return resourceAliyunEssInstanceRefreshRead(d, meta)
			}
			if timeoutMode {
				switch outcome {
				case instanceRefreshFailureConverged:
					// A legal long-running action that already reached the requested target or
					// a legal terminal state consumes the one-shot command instead of being
					// restored for another resend.
					_ = d.Set("unconfirmed_action", "")
					return resourceAliyunEssInstanceRefreshRead(d, meta)
				case instanceRefreshFailureTerminalFailed:
					// The task reached an explicit terminal failure; re-sending the command
					// cannot succeed, so consume it instead of restoring it.
					_ = d.Set("unconfirmed_action", "")
					return errs.WrapErrorf(fmt.Errorf("%w: %s is %s", errInstanceRefreshWaitFailed, d.Id(), status), errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
				}
				restoreTriggeredCommand(d, actionFromAttribute)
				// Record that the action was already sent so that a later rejection of the
				// same action on a terminal task consumes the retry instead of looping.
				_ = d.Set("unconfirmed_action", actionKey)
				if errors.Is(operationErr, errInstanceRefreshWaitRead) {
					return errs.WrapErrorf(operationErr, errs.DefaultErrorMsg, d.Id(), "DescribeInstanceRefreshes", errs.AlibabaCloudSdkGoERROR)
				}
				return errs.WrapErrorf(operationErr, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			// The service rejected the command with a non-retryable business error.
			// Report success only when the task already reached the requested target.
			if outcome == instanceRefreshFailureConverged && status == target {
				_ = d.Set("unconfirmed_action", "")
				return resourceAliyunEssInstanceRefreshRead(d, meta)
			}
			switch {
			case status == "":
				// The task status could not be confirmed: restore the command so that
				// re-applying the same configuration retries it. Keep the pending-attempt
				// marker when this retry already answered a timed-out request.
				restoreTriggeredCommand(d, actionFromAttribute)
				if unconfirmedAction != actionKey {
					_ = d.Set("unconfirmed_action", "")
				}
			case instanceRefreshStatusIsTerminal(status):
				if unconfirmedAction == actionKey {
					// This rejection answers an earlier timed-out attempt of the same
					// action and the task already reached a terminal state; consume the
					// command so the same configuration converges instead of resending forever.
					_ = d.Set("unconfirmed_action", "")
				} else {
					// A fresh command rejected on a terminal task would otherwise be
					// swallowed by the partial state; restore it so re-applying reports
					// the rejection and retries the action.
					restoreTriggeredCommand(d, actionFromAttribute)
					_ = d.Set("unconfirmed_action", "")
				}
			default:
				// The task is still pending; consume the command and surface the error.
				_ = d.Set("unconfirmed_action", "")
			}
			if status != "" {
				return errs.WrapErrorf(fmt.Errorf("%w: %s is %s", operationErr, d.Id(), status), errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			return errs.WrapErrorf(operationErr, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		writePolicy := helper.NonIdempotentWritePolicy().WithExtraCodes(
			"InvalidOperation.Conflict",
			"IDEMPOTENCE_PROCESSING",
			"LastActivity.NotFinished",
		)
		raw, operatorErr := helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), writePolicy, func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPost("Ess", "2014-08-28", action, nil, request, false)
		})
		if operatorErr != nil {
			switch {
			case errors.Is(operatorErr, context.Canceled):
				// A canceled operation never completed the request; keep the command for a retry.
				restoreTriggeredCommand(d, actionFromAttribute)
				return errs.WrapErrorf(operatorErr, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			case instanceRefreshIsTimeoutError(operatorErr):
				return settleActionFailure(operatorErr, true)
			case instanceRefreshIsActionRejection(operatorErr):
				return settleActionFailure(operatorErr, false)
			default:
				// Authorization, parameter, throttling, and local client failures are
				// surfaced directly and the previous command is restored for a later retry.
				restoreTriggeredCommand(d, actionFromAttribute)
				return errs.WrapErrorf(operatorErr, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}
		if err := waitInstanceRefreshStatus(opCtx, essService, d.Id(), target, pending, converged, failed, time.Until(deadline)); err != nil {
			if errors.Is(err, errInstanceRefreshWaitNotFound) {
				return resourceAliyunEssInstanceRefreshRead(d, meta)
			}
			if errors.Is(err, errInstanceRefreshWaitFailed) {
				_ = d.Set("unconfirmed_action", "")
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			return settleActionFailure(err, true)
		}
		_ = d.Set("unconfirmed_action", "")
		logs.AddDebug(action, raw, request, request)
	}

	return resourceAliyunEssInstanceRefreshRead(d, meta)
}

func buildAlicloudEssInstanceRefreshArgs(d *schema.ResourceData, meta interface{}) (map[string]interface{}, error) {
	client := meta.(*client.AliyunClient)
	request := map[string]interface{}{
		"ScalingGroupId": d.Get("scaling_group_id"),
		"RegionId":       client.RegionId,
	}
	if v, ok := d.GetOkExists("min_healthy_percentage"); ok {
		request["MinHealthyPercentage"] = requests.NewInteger(v.(int))
	}
	if v, ok := d.GetOk("max_healthy_percentage"); ok {
		request["MaxHealthyPercentage"] = requests.NewInteger(v.(int))
	}
	if v, ok := d.GetOk("desired_configuration_image_id"); ok && v.(string) != "" {
		request["DesiredConfiguration.ImageId"] = v
	}
	if v, ok := d.GetOk("desired_configuration_launch_template_id"); ok && v.(string) != "" {
		request["DesiredConfiguration.LaunchTemplateId"] = v
	}
	if v, ok := d.GetOk("desired_configuration_scaling_configuration_id"); ok && v.(string) != "" {
		request["DesiredConfiguration.ScalingConfigurationId"] = v
	}
	if v, ok := d.GetOk("desired_configuration_launch_templateId"); ok && v.(string) != "" {
		request["DesiredConfiguration.LaunchTemplateId"] = v
	}
	if v, ok := d.GetOk("desired_configuration_launch_template_version"); ok && v.(string) != "" {
		request["DesiredConfiguration.LaunchTemplateVersion"] = v
	}
	if v, ok := d.GetOk("desired_configuration_launch_template_overrides"); ok {
		desiredConfigurationLaunchTemplateOverrides := v.([]interface{})
		for i, rew := range desiredConfigurationLaunchTemplateOverrides {
			item := rew.(map[string]interface{})
			if instanceType, ok := item["instance_type"].(string); ok && instanceType != "" {
				request[fmt.Sprintf("DesiredConfiguration.LaunchTemplateOverrides.%d.InstanceType", i+1)] = instanceType
			}
		}
	}
	if v, ok := d.GetOk("checkpoints"); ok {
		checkpoints := v.([]interface{})
		for i, rew := range checkpoints {
			item := rew.(map[string]interface{})
			if percentage, ok := item["percentage"].(int); ok {
				request[fmt.Sprintf("Checkpoints.%d.Percentage", i+1)] = percentage
			}
		}
	}

	request["SkipMatching"] = d.Get("skip_matching")
	if v, ok := d.GetOk("checkpoint_pause_time"); ok {
		request["CheckpointPauseTime"] = requests.NewInteger(v.(int))
	}
	if v, ok := d.GetOk("desired_configuration_containers"); ok {
		desiredConfigurationContainers := v.([]interface{})
		for i, rew := range desiredConfigurationContainers {
			item := rew.(map[string]interface{})
			i = i + 1
			if name, ok := item["name"].(string); ok && name != "" {
				request[fmt.Sprintf("DesiredConfiguration.Containers.%d.Name", i)] = name
			}
			if image, ok := item["image"].(string); ok && image != "" {
				request[fmt.Sprintf("DesiredConfiguration.Containers.%d.Image", i)] = image
			}
			if item["environment_vars"] != nil {
				environmentVars := item["environment_vars"].([]interface{})
				for j, envVar := range environmentVars {
					environmentVar := envVar.(map[string]interface{})
					j = j + 1
					if environmentVar["key"] != nil {
						request[fmt.Sprintf("DesiredConfiguration.Containers.%d.EnvironmentVars.%d.Key", i, j)] = environmentVar["key"].(string)
					}
					if environmentVar["value"] != nil {
						request[fmt.Sprintf("DesiredConfiguration.Containers.%d.EnvironmentVars.%d.Value", i, j)] = environmentVar["value"].(string)
					}
					if environmentVar["field_ref_field_path"] != nil {
						request[fmt.Sprintf("DesiredConfiguration.Containers.%d.EnvironmentVars.%d.FieldRefFieldPath", i, j)] = environmentVar["field_ref_field_path"].(string)
					}
				}
			}
			if item["commands"] != nil {
				commands := item["commands"].([]interface{})
				for commandIndex, command := range commands {
					commandIndex = commandIndex + 1
					if command != nil {
						request[fmt.Sprintf("DesiredConfiguration.Containers.%d.Commands.%d", i, commandIndex)] = command.(string)
					}
				}
			}
			if item["args"] != nil {
				args := item["args"].([]interface{})
				for argIndex, arg := range args {
					argIndex = argIndex + 1
					if arg != nil {
						request[fmt.Sprintf("DesiredConfiguration.Containers.%d.Args.%d", i, argIndex)] = arg.(string)
					}
				}
			}
		}
	}

	return request, nil
}
