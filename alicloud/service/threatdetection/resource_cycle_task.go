// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package threatdetection

import (
	"context"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAliCloudThreatDetectionCycleTask() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudThreatDetectionCycleTaskCreate,
		Read:   resourceAliCloudThreatDetectionCycleTaskRead,
		Update: resourceAliCloudThreatDetectionCycleTaskUpdate,
		Delete: resourceAliCloudThreatDetectionCycleTaskDelete,
		Importer: &schema.ResourceImporter{
			StateContext: func(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
				parts := strings.SplitN(d.Id(), ":", 2)
				if len(parts) == 2 {
					if parts[0] == "" {
						return nil, fmt.Errorf("invalid import id %q: missing resource id", d.Id())
					}
					if _, errs := validation.All(validation.StringIsNotEmpty, validators.ValidateNullableIntBetween(1, math.MaxInt64))(parts[1], "resource_directory_account_id"); len(errs) > 0 {
						return nil, fmt.Errorf("invalid import id %q: %v", d.Id(), errs[0])
					}
					d.SetId(parts[0])
					if err := d.Set("resource_directory_account_id", parts[1]); err != nil {
						return nil, err
					}
				}
				return []*schema.ResourceData{d}, nil
			},
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"enable": {
				Type:     schema.TypeInt,
				Required: true,
			},
			"first_date_str": {
				Type:     schema.TypeInt,
				Required: true,
			},
			"interval_period": {
				Type:     schema.TypeInt,
				Required: true,
			},
			"param": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"period_unit": {
				Type:     schema.TypeString,
				Required: true,
			},
			"resource_directory_account_id": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.All(validation.StringIsNotEmpty, validators.ValidateNullableIntBetween(1, math.MaxInt64)),
			},
			"source": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"target_end_time": {
				Type:     schema.TypeInt,
				Required: true,
			},
			"target_start_time": {
				Type:     schema.TypeInt,
				Required: true,
			},
			"task_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"task_type": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
		},
	}
}

func resourceAliCloudThreatDetectionCycleTaskCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateCycleTask"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	request["PeriodUnit"] = d.Get("period_unit")
	request["TaskType"] = d.Get("task_type")
	request["TargetEndTime"] = d.Get("target_end_time")
	if v, ok := d.GetOk("param"); ok {
		request["Param"] = v
	}
	request["TargetStartTime"] = d.Get("target_start_time")
	request["FirstDateStr"] = d.Get("first_date_str")
	if v, ok := d.GetOk("source"); ok {
		request["Source"] = v
	}
	request["Enable"] = d.Get("enable")
	request["IntervalPeriod"] = d.Get("interval_period")
	request["TaskName"] = d.Get("task_name")
	accountId, hasAccountId, err := cycleTaskResourceDirectoryAccountID(d)
	if err != nil {
		return errs.WrapError(err)
	}
	if hasAccountId {
		request["ResourceDirectoryAccountId"] = accountId
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Sas", "2018-12-03", action, query, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_threat_detection_cycle_task", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["ConfigId"]))

	return resourceAliCloudThreatDetectionCycleTaskRead(d, meta)
}

func cycleTaskResourceDirectoryAccountID(d *schema.ResourceData) (int64, bool, error) {
	value, ok := d.GetOk("resource_directory_account_id")
	if !ok {
		return 0, false, nil
	}
	accountId, err := strconv.ParseInt(value.(string), 10, 64)
	if err != nil {
		return 0, false, err
	}
	return accountId, true, nil
}

func resourceAliCloudThreatDetectionCycleTaskRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	threatDetectionServiceV2 := ServiceV2{client}

	var objectRaw map[string]interface{}
	var err error
	if accountIdValue, ok := d.GetOk("resource_directory_account_id"); ok {
		objectRaw, err = threatDetectionServiceV2.DescribeThreatDetectionCycleTask(d.Id(), accountIdValue.(string))
	} else {
		objectRaw, err = threatDetectionServiceV2.DescribeThreatDetectionCycleTask(d.Id())
	}
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_threat_detection_cycle_task DescribeThreatDetectionCycleTask Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("enable", objectRaw["Enable"])
	d.Set("first_date_str", objectRaw["FirstDateStr"])
	d.Set("interval_period", objectRaw["IntervalPeriod"])
	d.Set("param", objectRaw["Param"])
	d.Set("period_unit", objectRaw["PeriodUnit"])
	d.Set("target_end_time", objectRaw["TargetEndTime"])
	d.Set("target_start_time", objectRaw["TargetStartTime"])
	d.Set("task_name", objectRaw["TaskName"])
	d.Set("task_type", objectRaw["TaskType"])

	return nil
}

func resourceAliCloudThreatDetectionCycleTaskUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false

	var err error
	action := "ModifyCycleTask"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ConfigId"] = d.Id()
	accountId, hasAccountId, err := cycleTaskResourceDirectoryAccountID(d)
	if err != nil {
		return errs.WrapError(err)
	}
	if hasAccountId {
		request["ResourceDirectoryAccountId"] = accountId
	}

	if d.HasChange("period_unit") {
		update = true
	}
	request["PeriodUnit"] = d.Get("period_unit")
	if d.HasChange("target_end_time") {
		update = true
	}
	request["TargetEndTime"] = d.Get("target_end_time")
	if d.HasChange("param") {
		update = true
		request["Param"] = d.Get("param")
	}

	if d.HasChange("target_start_time") {
		update = true
	}
	request["TargetStartTime"] = d.Get("target_start_time")
	if d.HasChange("first_date_str") {
		update = true
	}
	request["FirstDateStr"] = d.Get("first_date_str")
	if d.HasChange("enable") {
		update = true
	}
	request["Enable"] = d.Get("enable")
	if d.HasChange("interval_period") {
		update = true
	}
	request["IntervalPeriod"] = d.Get("interval_period")
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Sas", "2018-12-03", action, query, request, true)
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
	}

	return resourceAliCloudThreatDetectionCycleTaskRead(d, meta)
}

func resourceAliCloudThreatDetectionCycleTaskDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	action := "DeleteCycleTask"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["ConfigId"] = d.Id()
	accountId, hasAccountId, err := cycleTaskResourceDirectoryAccountID(d)
	if err != nil {
		return errs.WrapError(err)
	}
	if hasAccountId {
		request["ResourceDirectoryAccountId"] = accountId
	}

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Sas", "2018-12-03", action, query, request, true)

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
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}
