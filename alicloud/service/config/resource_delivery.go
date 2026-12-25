// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package config

import (
	"fmt"
	"log"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceDelivery() *schema.Resource {
	return &schema.Resource{
		Create: ResourceDeliveryCreate,
		Read:   ResourceDeliveryRead,
		Update: ResourceDeliveryUpdate,
		Delete: ResourceDeliveryDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"compliant_snapshot": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"configuration_item_change_notification": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"configuration_snapshot": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"delivery_channel_condition": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"delivery_channel_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"delivery_channel_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"delivery_channel_target_arn": {
				Type:     schema.TypeString,
				Required: true,
			},
			"delivery_channel_type": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"delivery_snapshot_time": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"non_compliant_notification": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"oversized_data_oss_target_arn": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"status": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntInSlice([]int{1, 0}),
			},
		},
	}
}

func ResourceDeliveryCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateConfigDeliveryChannel"
	var request map[string]interface{}
	var response map[string]interface{}
	var err error
	query := make(map[string]interface{})

	request = make(map[string]interface{})

	request["ClientToken"] = helper.BuildClientToken(action)

	if v, ok := d.GetOk("configuration_item_change_notification"); ok {
		request["ConfigurationItemChangeNotification"] = v
	}
	if v, ok := d.GetOk("configuration_snapshot"); ok {
		request["ConfigurationSnapshot"] = v
	}
	rawConfig := d.GetRawConfig()
	if !rawConfig.IsNull() && rawConfig.Type().IsObjectType() && rawConfig.Type().HasAttribute("compliant_snapshot") {
		compliantSnapshot := rawConfig.GetAttr("compliant_snapshot")
		if compliantSnapshot.IsKnown() && !compliantSnapshot.IsNull() {
			request["CompliantSnapshot"] = d.Get("compliant_snapshot")
		}
	}
	if v, ok := d.GetOk("delivery_channel_condition"); ok {
		request["DeliveryChannelCondition"] = v
	}
	if v, ok := d.GetOk("delivery_channel_name"); ok {
		request["DeliveryChannelName"] = v
	}
	if v, ok := d.GetOk("delivery_snapshot_time"); ok {
		request["DeliverySnapshotTime"] = v
	}
	request["DeliveryChannelTargetArn"] = d.Get("delivery_channel_target_arn")
	request["DeliveryChannelType"] = d.Get("delivery_channel_type")
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}
	if v, ok := d.GetOk("non_compliant_notification"); ok {
		request["NonCompliantNotification"] = v
	}
	if v, ok := d.GetOk("oversized_data_oss_target_arn"); ok {
		request["OversizedDataOSSTargetArn"] = v
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Config", "2020-09-07", action, query, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_config_delivery", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["DeliveryChannelId"]))

	return ResourceDeliveryUpdate(d, meta)
}

func ResourceDeliveryRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	configServiceV2 := NewConfigServiceV2(client)

	objectRaw, err := configServiceV2.DescribeConfigDelivery(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_config_delivery DescribeConfigDelivery Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	if objectRaw["ConfigurationItemChangeNotification"] != nil {
		d.Set("configuration_item_change_notification", objectRaw["ConfigurationItemChangeNotification"])
	}
	d.Set("delivery_channel_id", d.Id())
	if objectRaw["ConfigurationSnapshot"] != nil {
		d.Set("configuration_snapshot", objectRaw["ConfigurationSnapshot"])
	}
	if objectRaw["CompliantSnapshot"] != nil {
		d.Set("compliant_snapshot", objectRaw["CompliantSnapshot"])
	}
	if objectRaw["DeliveryChannelCondition"] != nil {
		d.Set("delivery_channel_condition", objectRaw["DeliveryChannelCondition"])
	}
	if objectRaw["DeliveryChannelName"] != nil {
		d.Set("delivery_channel_name", objectRaw["DeliveryChannelName"])
	}
	if objectRaw["DeliverySnapshotTime"] != nil {
		d.Set("delivery_snapshot_time", objectRaw["DeliverySnapshotTime"])
	}
	if objectRaw["DeliveryChannelTargetArn"] != nil {
		d.Set("delivery_channel_target_arn", objectRaw["DeliveryChannelTargetArn"])
	}
	if objectRaw["DeliveryChannelType"] != nil {
		d.Set("delivery_channel_type", objectRaw["DeliveryChannelType"])
	}
	if objectRaw["Description"] != nil {
		d.Set("description", objectRaw["Description"])
	}
	if objectRaw["NonCompliantNotification"] != nil {
		d.Set("non_compliant_notification", objectRaw["NonCompliantNotification"])
	}
	if objectRaw["OversizedDataOSSTargetArn"] != nil {
		d.Set("oversized_data_oss_target_arn", objectRaw["OversizedDataOSSTargetArn"])
	}
	if objectRaw["Status"] != nil {
		statusVal, err := convert.FormatInt(objectRaw["Status"])
		if err != nil {
			return err
		}
		d.Set("status", statusVal)
	}

	return nil
}

func ResourceDeliveryUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	configServiceV2 := NewConfigServiceV2(client)
	objectRaw, err := configServiceV2.DescribeConfigDelivery(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	action := "UpdateConfigDeliveryChannel"

	request = make(map[string]interface{})
	query = make(map[string]interface{})
	query["DeliveryChannelId"] = d.Id()

	request["ClientToken"] = helper.BuildClientToken(action)
	if !d.IsNewResource() && d.HasChange("configuration_item_change_notification") {
		update = true
		request["ConfigurationItemChangeNotification"] = d.Get("configuration_item_change_notification")
	}

	if !d.IsNewResource() && d.HasChange("configuration_snapshot") {
		update = true
		request["ConfigurationSnapshot"] = d.Get("configuration_snapshot")
	}

	if !d.IsNewResource() && d.HasChange("compliant_snapshot") {
		update = true
		request["CompliantSnapshot"] = d.Get("compliant_snapshot")
	}

	if !d.IsNewResource() && d.HasChange("delivery_channel_condition") {
		update = true
		request["DeliveryChannelCondition"] = d.Get("delivery_channel_condition")
	}

	if !d.IsNewResource() && d.HasChange("delivery_channel_name") {
		update = true
		request["DeliveryChannelName"] = d.Get("delivery_channel_name")
	}

	if !d.IsNewResource() && d.HasChange("delivery_snapshot_time") {
		update = true
		request["DeliverySnapshotTime"] = d.Get("delivery_snapshot_time")
	}

	if !d.IsNewResource() && d.HasChange("delivery_channel_target_arn") {
		update = true
	}
	request["DeliveryChannelTargetArn"] = d.Get("delivery_channel_target_arn")
	if !d.IsNewResource() && d.HasChange("description") {
		update = true
		request["Description"] = d.Get("description")
	}

	if !d.IsNewResource() && d.HasChange("non_compliant_notification") {
		update = true
		request["NonCompliantNotification"] = d.Get("non_compliant_notification")
	}

	if !d.IsNewResource() && d.HasChange("oversized_data_oss_target_arn") {
		update = true
		request["OversizedDataOSSTargetArn"] = d.Get("oversized_data_oss_target_arn")
	}

	// status default to 1 after creating
	if v, ok := d.GetOkExists("status"); ok && fmt.Sprint(objectRaw["Status"]) != fmt.Sprint(v) {
		update = true
		request["Status"] = v
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Config", "2020-09-07", action, query, request, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return ResourceDeliveryRead(d, meta)
}

func ResourceDeliveryDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	action := "DeleteConfigDeliveryChannel"
	var request map[string]interface{}
	var response map[string]interface{}
	var err error
	query := make(map[string]interface{})

	request = make(map[string]interface{})
	query["DeliveryChannelId"] = d.Id()

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Config", "2020-09-07", action, query, request, false)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}
