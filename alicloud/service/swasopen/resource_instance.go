package swasopen

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func ResourceInstance() *schema.Resource {
	return &schema.Resource{
		Create: resourceInstanceCreate,
		Read:   resourceInstanceRead,
		Update: resourceInstanceUpdate,
		Delete: resourceInstanceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"auto_renew": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"auto_renew_period": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.IntInSlice([]int{1, 12, 24, 3, 36, 6}),
			},
			"data_disk_size": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.IntBetween(0, 16380),
			},
			"image_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"instance_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"password": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"payment_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"Subscription"}, false),
			},
			"force_delete": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Used to forcibly delete a 'Subscription' instance. When set to true, the instance is unsubscribed and released before deletion, which settles the remaining subscription period. Set this explicitly when you need to destroy a Subscription instance.",
			},
			"period": {
				Type:         schema.TypeInt,
				Required:     true,
				ValidateFunc: validation.IntInSlice([]int{1, 12, 24, 3, 36, 6}),
			},
			"plan_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"Resetting", "Running", "Stopped", "Upgrading"}, false),
			},
		},
	}
}

func resourceInstanceCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	action := "CreateInstances"
	request := make(map[string]interface{})
	var err error
	request["Amount"] = 1
	if v, ok := d.GetOkExists("auto_renew"); ok {
		request["AutoRenew"] = v
	}
	if v, ok := d.GetOk("auto_renew_period"); ok {
		request["AutoRenewPeriod"] = v
	}
	if v, ok := d.GetOk("data_disk_size"); ok {
		request["DataDiskSize"] = v
	}
	request["ImageId"] = d.Get("image_id")
	if v, ok := d.GetOk("payment_type"); ok {
		request["ChargeType"] = convertSimpleApplicationServerInstancePaymentTypeRequest(v.(string))
	}
	request["Period"] = d.Get("period")
	request["PlanId"] = d.Get("plan_id")
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken("CreateInstances")
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("SWAS-OPEN", "2020-06-01", action, nil, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_simple_application_server_instance", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["InstanceIds"].([]interface{})[0]))

	swasOpenService := NewSwasOpenService(client)
	stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, swasOpenService.SimpleApplicationServerInstanceStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceInstanceUpdate(d, meta)
}
func resourceInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	swasOpenService := NewSwasOpenService(client)
	object, err := swasOpenService.DescribeSimpleApplicationServerInstance(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_simple_application_server_instance swasOpenService.DescribeSimpleApplicationServerInstance Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	d.Set("image_id", object["ImageId"])
	d.Set("instance_name", object["InstanceName"])
	d.Set("payment_type", convertSimpleApplicationServerInstancePaymentTypeResponse(object["ChargeType"]))
	d.Set("plan_id", object["PlanId"])
	d.Set("status", object["Status"])
	return nil
}
func resourceInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	swasOpenService := NewSwasOpenService(client)
	var err error
	var response map[string]interface{}
	d.Partial(true)

	update := false
	request := map[string]interface{}{
		"InstanceId": d.Id(),
	}
	if !d.IsNewResource() && d.HasChange("image_id") {
		update = true
	}
	request["ImageId"] = d.Get("image_id")
	request["RegionId"] = client.RegionId
	if update {
		action := "ResetSystem"
		request["ClientToken"] = helper.BuildClientToken("ResetSystem")
		wait := helper.IncrementalWait(3*time.Second, 10*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("SWAS-OPEN", "2020-06-01", action, nil, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"IncorrectInstanceStatus"}) || helper.NeedRetry(err) {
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
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, swasOpenService.SimpleApplicationServerInstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	upgradeInstanceReq := map[string]interface{}{
		"InstanceId": d.Id(),
	}
	if !d.IsNewResource() && d.HasChange("plan_id") {
		update = true
	}
	upgradeInstanceReq["PlanId"] = d.Get("plan_id")
	upgradeInstanceReq["RegionId"] = client.RegionId
	if update {
		action := "UpgradeInstance"
		request["ClientToken"] = helper.BuildClientToken("UpgradeInstance")
		wait := helper.IncrementalWait(3*time.Second, 10*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("SWAS-OPEN", "2020-06-01", action, nil, upgradeInstanceReq, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"IncorrectInstanceStatus"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, upgradeInstanceReq)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, swasOpenService.SimpleApplicationServerInstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	updateInstanceAttributeReq := map[string]interface{}{
		"InstanceId": d.Id(),
	}
	updateInstanceAttributeReq["RegionId"] = client.RegionId
	if d.HasChange("instance_name") {
		update = true
		if v, ok := d.GetOk("instance_name"); ok {
			updateInstanceAttributeReq["InstanceName"] = v
		}
	}
	if d.HasChange("password") {
		update = true
		if v, ok := d.GetOk("password"); ok {
			updateInstanceAttributeReq["Password"] = v
		}
	}
	if update {
		action := "UpdateInstanceAttribute"
		request["ClientToken"] = helper.BuildClientToken("UpdateInstanceAttribute")
		wait := helper.IncrementalWait(3*time.Second, 10*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("SWAS-OPEN", "2020-06-01", action, nil, updateInstanceAttributeReq, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"IncorrectInstanceStatus"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, updateInstanceAttributeReq)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, swasOpenService.SimpleApplicationServerInstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	if d.HasChange("status") {
		object, err := swasOpenService.DescribeSimpleApplicationServerInstance(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}
		target := d.Get("status").(string)
		if object["Status"].(string) != target {
			if target == "Resetting" {
				request := map[string]interface{}{
					"InstanceId": d.Id(),
				}
				request["RegionId"] = client.RegionId
				action := "RebootInstance"
				request["ClientToken"] = helper.BuildClientToken("RebootInstance")
				wait := helper.IncrementalWait(3*time.Second, 10*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RpcPost("SWAS-OPEN", "2020-06-01", action, nil, request, true)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"IncorrectInstanceStatus"}) || helper.NeedRetry(err) {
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
				stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, swasOpenService.SimpleApplicationServerInstanceStateRefreshFunc(d.Id(), []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}
			}
			if target == "Running" {
				request := map[string]interface{}{
					"InstanceId": d.Id(),
				}
				request["RegionId"] = client.RegionId
				action := "StartInstance"
				request["ClientToken"] = helper.BuildClientToken("StartInstance")
				wait := helper.IncrementalWait(3*time.Second, 10*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RpcPost("SWAS-OPEN", "2020-06-01", action, nil, request, true)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"IncorrectInstanceStatus"}) || helper.NeedRetry(err) {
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
				stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, swasOpenService.SimpleApplicationServerInstanceStateRefreshFunc(d.Id(), []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}
			}
			if target == "Stopped" {
				request := map[string]interface{}{
					"InstanceId": d.Id(),
				}
				request["RegionId"] = client.RegionId
				action := "StopInstance"
				request["ClientToken"] = helper.BuildClientToken("StopInstance")
				wait := helper.IncrementalWait(3*time.Second, 10*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RpcPost("SWAS-OPEN", "2020-06-01", action, nil, request, true)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"IncorrectInstanceStatus", "Throttling.User"}) || helper.NeedRetry(err) {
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
				stateConf := helper.BuildStateConf([]string{}, []string{"Stopped"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, swasOpenService.SimpleApplicationServerInstanceStateRefreshFunc(d.Id(), []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}
			}
		}
	}
	d.Partial(false)
	return resourceInstanceRead(d, meta)
}
func resourceInstanceDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	swasOpenService := NewSwasOpenService(client)
	if !d.Get("force_delete").(bool) {
		return errs.WrapError(errs.Error("'Subscription' instance cannot be destroyed: set 'force_delete' to true to unsubscribe it before deletion, or unsubscribe it in the console. To remove it from the state only, run 'terraform state rm'."))
	}

	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutDelete))
	defer cancel()
	deadline, _ := opCtx.Deadline()

	action := "RefundInstance"
	request := map[string]interface{}{
		"InstanceId":         d.Id(),
		"ClientToken":        helper.BuildClientToken(action),
		"ImmediatelyRelease": "1",
		"ProductCode":        "ace_eweb",
		"ProductType":        "",
	}
	response, err := helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultWritePolicy().WithExtraCodes("SystemBusyError", "ResourceStatusError"), func() (map[string]interface{}, error) {
		if opCtx.Err() != nil {
			return nil, opCtx.Err()
		}
		return client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, nil, request, false, "")
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		// ResourceNotExists is ambiguous: the instance is either already absent
		// or the billing ProductCode/ProductType match no record of an existing
		// instance, so confirm the absence against the instance readback.
		if errs.IsExpectedErrors(err, []string{"ResourceNotExists"}) {
			if _, describeErr := swasOpenService.DescribeSimpleApplicationServerInstance(d.Id()); describeErr != nil {
				if errs.NotFoundError(describeErr) {
					return nil
				}
				return errs.WrapErrorf(describeErr, "failed to confirm the absence of the instance %s after a ResourceNotExists RefundInstance response", d.Id())
			}
			return errs.WrapErrorf(err, "RefundInstance for the instance %s returned ResourceNotExists while the instance still exists: check that ProductCode (ace_eweb) and ProductType match the instance billing record", d.Id())
		}
		if !errs.IsExpectedErrors(err, []string{"ExistRefundingOrderError"}) && !errs.NotFoundError(err) {
			if opCtx.Err() != nil {
				return errs.WrapErrorf(err, "failed to unsubscribe the instance %s within the delete budget (%v); please run 'terraform destroy' again", d.Id(), opCtx.Err())
			}
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	stateConf := helper.BuildStateConf([]string{}, []string{}, time.Until(deadline), instanceDeleteDelay, swasOpenService.SimpleApplicationServerInstanceStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		return errs.WrapErrorf(err, "the instance %s was not released within the delete budget; check the BSS refund result and run 'terraform destroy' again", d.Id())
	}
	return nil
}

// instanceDeleteDelay is the initial delay before the prepaid force-delete
// wait starts checking whether the instance was released.
const instanceDeleteDelay = time.Second

func convertSimpleApplicationServerInstancePaymentTypeRequest(source interface{}) interface{} {
	switch source {
	case "Subscription":
		return "PrePaid"
	}
	return source
}
func convertSimpleApplicationServerInstancePaymentTypeResponse(source interface{}) interface{} {
	switch source {
	case "PrePaid":
		return "Subscription"
	}
	return source
}
