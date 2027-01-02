package ecs

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	sdkerrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceEcsActivation() *schema.Resource {
	return &schema.Resource{
		Create: resourceEcsActivationCreate,
		Read:   resourceEcsActivationRead,
		Update: resourceEcsActivationUpdate,
		Delete: resourceEcsActivationDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(1 * time.Minute),
			Update: schema.DefaultTimeout(1 * time.Minute),
			Delete: schema.DefaultTimeout(1 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"activation_code": {
				Type:      schema.TypeString,
				Computed:  true,
				Sensitive: true,
			},
			"description": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.All(validation.StringLenBetween(1, 100), validation.StringDoesNotMatch(regexp.MustCompile(`(^http://.*)|(^https://.*)`), "It must be `1` to `100` characters in length and cannot start with `https://` or `https://`.")),
			},
			"disabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"instance_count": {
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validation.IntBetween(1, 1000),
			},
			"instance_name": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.All(validation.StringMatch(regexp.MustCompile(`^[a-zA-Z][A-Za-z0-9.:_-]{1,49}$`), "The name must be `2` to `50` characters in length and can contain digits, periods (.), colons (:), underscores (_), and hyphens (-)."), validation.StringDoesNotMatch(regexp.MustCompile(`(^http://.*)|(^https://.*)`), "It must cannot start with `https://`, `https://`")),
			},
			"ip_address_range": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"time_to_live_in_hours": {
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validation.IntBetween(1, 24),
			},
		},
	}
}

const (
	ecsActivationResourceGroupConflictCode = "InvalidStatus.ResourceGroup"
	ecsActivationIdempotentProcessingCode  = "IdempotentProcessing"
	ecsActivationCreateMaxServer5xxRetries = 3
	ecsActivationCreateMaxConflictRetries  = 3
)

// ecsActivationCreateRetryExecutor is swapped in unit tests to shrink the
// backoff while keeping the production budgets under test.
var ecsActivationCreateRetryExecutor = helper.RetryWithPolicy[map[string]interface{}]

// ecsActivationCreateTransient matches the exact CreateActivation 403 codes
// that clear on their own: the resource group is still being created or
// deleted, or the previous idempotent request is still processing. Every
// Create attempt reuses one ClientToken, and the custom budget is bounded
// instead of riding the unlimited legacy custom class.
func ecsActivationCreateTransient(err error) bool {
	for {
		complexErr, ok := err.(*errs.ComplexError)
		if !ok || complexErr.Cause == nil {
			break
		}
		err = complexErr.Cause
	}
	var code string
	var status int
	switch e := err.(type) {
	case *tea.SDKError:
		code = tea.StringValue(e.Code)
		status = tea.IntValue(e.StatusCode)
	case *sdkerrors.ClientError:
		code = e.ErrorCode()
		status = e.HttpStatus()
	case *sdkerrors.ServerError:
		code = e.ErrorCode()
		status = e.HttpStatus()
	default:
		return false
	}
	return status == http.StatusForbidden && (code == ecsActivationResourceGroupConflictCode || code == ecsActivationIdempotentProcessingCode)
}

func ecsActivationCreateRetryPolicy() helper.RetryPolicy {
	policy := helper.DefaultWritePolicy()
	policy.MaxServer5xxRetries = ecsActivationCreateMaxServer5xxRetries
	policy.MaxCustomRetries = ecsActivationCreateMaxConflictRetries
	return policy.WithExtraRetryable(ecsActivationCreateTransient)
}

func resourceEcsActivationCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	operationCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutCreate))
	defer cancel()
	deadline, _ := operationCtx.Deadline()
	var response map[string]interface{}
	action := "CreateActivation"
	request := make(map[string]interface{})
	var err error
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}
	if v, ok := d.GetOk("instance_count"); ok {
		request["InstanceCount"] = v
	}
	if v, ok := d.GetOk("instance_name"); ok {
		request["InstanceName"] = v
	}
	if v, ok := d.GetOk("ip_address_range"); ok {
		request["IpAddressRange"] = v
	}
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}
	if v, ok := d.GetOk("time_to_live_in_hours"); ok {
		request["TimeToLiveInHours"] = v
	}
	response, err = ecsActivationCreateRetryExecutor(operationCtx, client.GetRetryTimeout(time.Until(deadline)), ecsActivationCreateRetryPolicy(), func() (map[string]interface{}, error) {
		if ctxErr := operationCtx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return client.RpcPostWithContext(operationCtx, "Ecs", "2014-05-26", action, nil, request)
	})
	// The create response carries the one-time activation code; mask it before
	// debug logging so the secret never lands in DEBUG=terraform logs.
	debugResponse := response
	if response != nil && response["ActivationCode"] != nil {
		debugResponse = make(map[string]interface{}, len(response))
		for k, v := range response {
			debugResponse[k] = v
		}
		debugResponse["ActivationCode"] = "***"
	}
	logs.AddDebug(action, debugResponse, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ecs_activation", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["ActivationId"]))
	// The activation code is returned only by CreateActivation and cannot be
	// queried later, so it is persisted into state here and never refreshed in Read.
	if v, ok := response["ActivationCode"]; ok && v != nil {
		if err := d.Set("activation_code", v); err != nil {
			return errs.WrapError(err)
		}
	}

	if v, ok := d.GetOk("disabled"); ok {
		if disabled, isBool := v.(bool); isBool && disabled {
			if err := disableEcsActivation(operationCtx, d, meta, deadline); err != nil {
				return err
			}
		}
	}

	return resourceEcsActivationReadWithinBudget(operationCtx, d, meta, deadline)
}
func resourceEcsActivationRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	ecsService := Service{client}
	return resourceEcsActivationReadBy(d, func() (map[string]interface{}, error) {
		return ecsService.DescribeEcsActivation(d.Id())
	})
}

// resourceEcsActivationReadWithinBudget refreshes state using the remaining
// operation budget so Create/Update never start a second full timeout window.
func resourceEcsActivationReadWithinBudget(operationCtx context.Context, d *schema.ResourceData, meta interface{}, deadline time.Time) error {
	client := meta.(*client.AliyunClient)
	ecsService := Service{client}
	return resourceEcsActivationReadBy(d, func() (map[string]interface{}, error) {
		return ecsService.DescribeEcsActivationWithContext(operationCtx, d.Id(), client.GetRetryTimeout(time.Until(deadline)))
	})
}

func resourceEcsActivationReadBy(d *schema.ResourceData, describe func() (map[string]interface{}, error)) error {
	object, err := describe()
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_ecs_activation ecsService.DescribeEcsActivation Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	d.Set("description", object["Description"])
	if v, ok := object["InstanceCount"]; ok && fmt.Sprint(v) != "0" {
		instance_countVal, err := convert.FormatInt(v)
		if err != nil {
			return err
		}
		d.Set("instance_count", instance_countVal)
	}
	d.Set("instance_name", object["InstanceName"])
	d.Set("ip_address_range", object["IpAddressRange"])
	if v, ok := object["ResourceGroupId"]; ok && v != nil {
		d.Set("resource_group_id", v)
	}
	if v, ok := object["Disabled"]; ok && v != nil {
		disabled, err := parseEcsActivationDisabled(v)
		if err != nil {
			return errs.WrapError(err)
		}
		d.Set("disabled", disabled)
	}
	time_to_live_in_hoursVal, err := convert.FormatInt(object["TimeToLiveInHours"])
	if err != nil {
		return err
	}
	d.Set("time_to_live_in_hours", time_to_live_in_hoursVal)

	return nil
}

func resourceEcsActivationUpdate(d *schema.ResourceData, meta interface{}) error {
	operationCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutUpdate))
	defer cancel()
	deadline, _ := operationCtx.Deadline()
	if d.HasChange("disabled") {
		_, newValue := d.GetChange("disabled")
		disabled, ok := newValue.(bool)
		if !ok {
			return errs.WrapError(fmt.Errorf("unexpected `disabled` value type %T for alicloud_ecs_activation", newValue))
		}
		if !disabled {
			// The ECS API has no enable operation, so an in-place true->false
			// change is rejected here. Update only runs for in-place updates;
			// replacement plans (ForceNew changes or -replace) recreate the
			// activation through Create instead of reaching this path. Refresh
			// the real state first so the partial state returned alongside the
			// error does not keep the rejected value.
			if err := resourceEcsActivationReadWithinBudget(operationCtx, d, meta, deadline); err != nil {
				return err
			}
			return errs.WrapError(fmt.Errorf("`disabled` of alicloud_ecs_activation cannot be changed from `true` to `false`: ECS Activation does not support enabling a disabled activation code"))
		}
		if err := disableEcsActivation(operationCtx, d, meta, deadline); err != nil {
			return err
		}
	}
	return resourceEcsActivationReadWithinBudget(operationCtx, d, meta, deadline)
}

// disableEcsActivation calls DisableActivation and waits until the returned
// activation state reports Disabled=true. The ECS API has no enable operation,
// so this is the only lifecycle transition supported for the disabled field.
// Both the write and the state wait consume the caller's single operation
// deadline instead of each taking a fresh full timeout.
func disableEcsActivation(operationCtx context.Context, d *schema.ResourceData, meta interface{}, deadline time.Time) error {
	client := meta.(*client.AliyunClient)
	action := "DisableActivation"
	request := map[string]interface{}{
		"ActivationId": d.Id(),
		"RegionId":     client.RegionId,
	}
	response, err := helper.RetryWithPolicy(operationCtx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if ctxErr := operationCtx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return client.RpcPostWithContext(operationCtx, "Ecs", "2014-05-26", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	ecsService := Service{client}
	stateConf := helper.BuildStateConf([]string{"false"}, []string{"true"}, time.Until(deadline), 3*time.Second, func() (interface{}, string, error) {
		object, err := ecsService.DescribeEcsActivationWithContext(operationCtx, d.Id(), client.GetRetryTimeout(time.Until(deadline)))
		if err != nil {
			if errs.NotFoundError(err) {
				return nil, "", errs.WrapError(fmt.Errorf("alicloud_ecs_activation %s disappeared after DisableActivation", d.Id()))
			}
			return nil, "", errs.WrapError(err)
		}
		raw, ok := object["Disabled"]
		if !ok || raw == nil {
			// Treat a temporarily absent field as not-yet-disabled and keep
			// polling instead of failing the whole operation.
			return object, "false", nil
		}
		disabled, err := parseEcsActivationDisabled(raw)
		if err != nil {
			return nil, "", errs.WrapError(err)
		}
		return object, strconv.FormatBool(disabled), nil
	})
	if _, err := stateConf.WaitForStateContext(operationCtx); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

func parseEcsActivationDisabled(raw interface{}) (bool, error) {
	switch v := raw.(type) {
	case bool:
		return v, nil
	case string:
		parsed, err := strconv.ParseBool(strings.TrimSpace(v))
		if err != nil {
			return false, fmt.Errorf("unexpected Disabled value %q: %s", v, err)
		}
		return parsed, nil
	default:
		return false, fmt.Errorf("unexpected Disabled type %T", raw)
	}
}

func resourceEcsActivationDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	action := "DeleteActivation"
	var response map[string]interface{}
	var err error
	request := map[string]interface{}{
		"ActivationId": d.Id(),
	}

	request["RegionId"] = client.RegionId
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}
