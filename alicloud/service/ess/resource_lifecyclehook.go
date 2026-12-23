package ess

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ess"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

func resourceAlicloudEssLifecycleHook() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliyunEssLifeCycleHookCreate,
		Read:   resourceAliyunEssLifeCycleHookRead,
		Update: resourceAliyunEssLifeCycleHookUpdate,
		Delete: resourceAliyunEssLifeCycleHookDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		CustomizeDiff: validateLifecycleHookNameDiff,

		Schema: map[string]*schema.Schema{
			"scaling_group_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"lifecycle_hook_name": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringLenBetweenRune(2, 64),
			},
			"lifecycle_transition": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"SCALE_IN", "SCALE_OUT"}, false),
			},
			"heartbeat_timeout": {
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      600,
				ValidateFunc: validation.IntBetween(30, 21600),
			},
			"default_result": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "CONTINUE",
				ValidateFunc: validation.StringInSlice([]string{"CONTINUE", "ABANDON", "ROLLBACK"}, false),
			},
			"notification_arn": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"notification_metadata": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"Active", "InActive"}, false),
			},
		},
	}
}

func resourceAliyunEssLifeCycleHookCreate(d *schema.ResourceData, meta interface{}) error {

	deadline := time.Now().Add(d.Timeout(schema.TimeoutCreate))
	if err := validateLifecycleHookNames(d); err != nil {
		return err
	}

	request := buildAlicloudEssLifeCycleHookArgs(d)
	client := meta.(*client.AliyunClient)
	request.RegionId = client.RegionId
	if err := retry.Retry(5*time.Minute, func() *retry.RetryError {
		raw, err := client.WithEssClient(func(essClient *ess.Client) (interface{}, error) {
			return essClient.CreateLifecycleHook(request)
		})
		if err != nil {
			if errs.IsExpectedErrors(err, []string{errs.Throttling}) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		response, _ := raw.(*ess.CreateLifecycleHookResponse)
		d.SetId(response.LifecycleHookId)
		return nil
	}); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ess_lifecyclehook", request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}

	if v, ok := d.GetOk("status"); ok && v.(string) != "" && v.(string) != "Active" {
		if err := modifyLifecycleHookStatus(client, d.Id(), v.(string), deadline); err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "ModifyLifecycleHook", errs.AlibabaCloudSdkGoERROR)
		}
	}

	return resourceAliyunEssLifeCycleHookRead(d, meta)
}

var errLifecycleHookStatusPending = errors.New("lifecycle hook status is not yet converged")

func lifecycleHookRetryBudget(client *client.AliyunClient, deadline time.Time) (time.Duration, error) {
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return 0, context.DeadlineExceeded
	}
	budget := client.GetRetryTimeout(remaining)
	if budget <= 0 || budget > remaining {
		budget = remaining
	}
	return budget, nil
}

func modifyLifecycleHookStatus(client *client.AliyunClient, id, status string, deadline time.Time) error {
	budget, err := lifecycleHookRetryBudget(client, deadline)
	if err != nil {
		return err
	}
	request := ess.CreateModifyLifecycleHookRequest()
	request.LifecycleHookId = id
	request.RegionId = client.RegionId
	request.LifecycleHookStatus = status
	if err := helper.Retry(context.Background(), budget, helper.DefaultWritePolicy(), func() error {
		raw, err := client.WithEssClientNoRetry(func(essClient *ess.Client) (interface{}, error) {
			return essClient.ModifyLifecycleHook(request)
		})
		if err != nil {
			return err
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		return nil
	}); err != nil {
		return err
	}

	essService := EssService{client}
	return waitForLifecycleHookStatus(essService, id, status, deadline)
}

func waitForLifecycleHookStatus(essService EssService, id, status string, deadline time.Time) error {
	budget, err := lifecycleHookRetryBudget(essService.client, deadline)
	if err != nil {
		return err
	}
	policy := helper.DefaultReadPolicy().WithExtraRetryable(func(err error) bool {
		return errors.Is(err, errLifecycleHookStatusPending)
	})
	return helper.Retry(context.Background(), budget, policy, func() error {
		object, err := essService.DescribeEssLifecycleHookNoRetry(id)
		if err != nil {
			return err
		}
		if object.LifecycleHookStatus != status {
			return fmt.Errorf("lifecycle hook %s status is %s, expected %s: %w", id, object.LifecycleHookStatus, status, errLifecycleHookStatusPending)
		}
		return nil
	})
}

func validateLifecycleHookNameDiff(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	rawConfig := d.GetRawConfig()
	if rawConfig == cty.NilVal || !rawConfig.IsKnown() || rawConfig.IsNull() {
		return nil
	}
	name := rawConfig.GetAttr("name")
	lifecycleHookName := rawConfig.GetAttr("lifecycle_hook_name")
	if !name.IsKnown() || name.IsNull() || !lifecycleHookName.IsKnown() || lifecycleHookName.IsNull() {
		return nil
	}
	if name.AsString() != "" && lifecycleHookName.AsString() != "" && name.AsString() != lifecycleHookName.AsString() {
		return fmt.Errorf("name and lifecycle_hook_name must be the same value when both are configured")
	}
	return nil
}

func validateLifecycleHookNames(d *schema.ResourceData) error {
	name, nameOk := d.GetOk("name")
	lifecycleHookName, lifecycleHookNameOk := d.GetOk("lifecycle_hook_name")
	if nameOk && lifecycleHookNameOk && name.(string) != "" && lifecycleHookName.(string) != "" && name.(string) != lifecycleHookName.(string) {
		return fmt.Errorf("name and lifecycle_hook_name must be the same value when both are configured")
	}
	return nil
}

func resourceAliyunEssLifeCycleHookRead(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	essService := EssService{client}

	object, err := essService.DescribeEssLifecycleHook(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("scaling_group_id", object.ScalingGroupId)
	d.Set("name", object.LifecycleHookName)
	d.Set("lifecycle_hook_name", object.LifecycleHookName)
	d.Set("lifecycle_transition", object.LifecycleTransition)
	d.Set("heartbeat_timeout", object.HeartbeatTimeout)
	d.Set("default_result", object.DefaultResult)
	d.Set("notification_arn", object.NotificationArn)
	d.Set("notification_metadata", object.NotificationMetadata)
	d.Set("status", object.LifecycleHookStatus)

	return nil
}

func resourceAliyunEssLifeCycleHookUpdate(d *schema.ResourceData, meta interface{}) error {

	deadline := time.Now().Add(d.Timeout(schema.TimeoutUpdate))
	client := meta.(*client.AliyunClient)
	essService := EssService{client}
	request := ess.CreateModifyLifecycleHookRequest()
	request.LifecycleHookId = d.Id()
	request.RegionId = client.RegionId
	if d.HasChange("lifecycle_transition") {
		request.LifecycleTransition = d.Get("lifecycle_transition").(string)
	}

	if d.HasChange("heartbeat_timeout") {
		request.HeartbeatTimeout = requests.NewInteger(d.Get("heartbeat_timeout").(int))
	}

	if d.HasChange("default_result") {
		request.DefaultResult = d.Get("default_result").(string)
	}

	if d.HasChange("notification_arn") {
		request.NotificationArn = d.Get("notification_arn").(string)
	}

	if d.HasChange("notification_metadata") {
		request.NotificationMetadata = d.Get("notification_metadata").(string)
	}

	if d.HasChange("status") {
		if v, ok := d.GetOk("status"); ok && v.(string) != "" {
			request.LifecycleHookStatus = v.(string)
		}
	}

	raw, err := client.WithEssClient(func(essClient *ess.Client) (interface{}, error) {
		return essClient.ModifyLifecycleHook(request)
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)

	if d.HasChange("status") {
		if v, ok := d.GetOk("status"); ok && v.(string) != "" {
			if err := waitForLifecycleHookStatus(essService, d.Id(), v.(string), deadline); err != nil {
				return errs.WrapError(err)
			}
		}
	}

	return resourceAliyunEssLifeCycleHookRead(d, meta)
}

func resourceAliyunEssLifeCycleHookDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	essService := EssService{client}
	request := ess.CreateDeleteLifecycleHookRequest()
	request.LifecycleHookId = d.Id()
	request.RegionId = client.RegionId
	raw, err := client.WithEssClient(func(essClient *ess.Client) (interface{}, error) {
		return essClient.DeleteLifecycleHook(request)
	})
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidLifecycleHookId.NotExist"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)

	return errs.WrapError(essService.WaitForEssLifecycleHook(d.Id(), Deleted, DefaultTimeout))

}

func buildAlicloudEssLifeCycleHookArgs(d *schema.ResourceData) *ess.CreateLifecycleHookRequest {
	request := ess.CreateCreateLifecycleHookRequest()

	request.ScalingGroupId = d.Get("scaling_group_id").(string)

	if v, ok := d.GetOk("lifecycle_hook_name"); ok && v.(string) != "" {
		request.LifecycleHookName = v.(string)
	} else if v, ok := d.GetOk("name"); ok && v.(string) != "" {
		request.LifecycleHookName = v.(string)
	}

	if transition := d.Get("lifecycle_transition").(string); transition != "" {
		request.LifecycleTransition = transition
	}

	if timeout, ok := d.GetOk("heartbeat_timeout"); ok && timeout.(int) > 0 {
		request.HeartbeatTimeout = requests.NewInteger(timeout.(int))
	}

	if v, ok := d.GetOk("default_result"); ok && v.(string) != "" {
		request.DefaultResult = v.(string)
	}

	if v, ok := d.GetOk("notification_arn"); ok && v.(string) != "" {
		request.NotificationArn = v.(string)
	}

	if v, ok := d.GetOk("notification_metadata"); ok && v.(string) != "" {
		request.NotificationMetadata = v.(string)
	}

	return request
}
