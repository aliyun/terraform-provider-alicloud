// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package mnsopen

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	tferrs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	tfhelper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	tflogs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudMessageServiceSubscription() *schema.Resource {
	return &schema.Resource{
		Create: ResourceAliCloudMessageServiceSubscriptionCreate,
		Read:   ResourceAliCloudMessageServiceSubscriptionRead,
		Update: ResourceAliCloudMessageServiceSubscriptionUpdate,
		Delete: ResourceAliCloudMessageServiceSubscriptionDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		CustomizeDiff: func(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
			// Values that are still unknown at plan time (for example, derived from another
			// resource) must not be validated here: they read as empty and would reject a
			// valid plan. Apply performs the same validation when building the request.
			raw := d.GetRawConfig()
			if raw.IsNull() || !raw.Type().IsObjectType() {
				return nil
			}
			for _, key := range []string{"push_type", "sts_role_arn", "dm_attributes"} {
				if !raw.Type().HasAttribute(key) || !raw.GetAttr(key).IsWhollyKnown() {
					return nil
				}
			}
			_, err := buildMessageServiceSubscriptionDmAttributes(d.Get)
			return err
		},
		Schema: map[string]*schema.Schema{
			"create_time": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"dlq_policy": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"dead_letter_target_queue": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"enabled": {
							Type:     schema.TypeBool,
							Optional: true,
						},
					},
				},
			},
			"dm_attributes": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"account_name": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"subject": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
					},
				},
			},
			"endpoint": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"sts_role_arn": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"filter_tag": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"notify_content_format": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"notify_strategy": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"push_type": {
				Type:     schema.TypeString,
				Required: true,
			},
			"subscription_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"topic_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
		},
	}
}

func buildMessageServiceSubscriptionDmAttributes(get func(string) interface{}) (map[string]interface{}, error) {
	dmAttributesMap := make(map[string]interface{})

	if v := get("dm_attributes"); !tfhelper.IsNil(v) {
		accountName1, _ := jsonpath.Get("$[0].account_name", v)
		if accountName1 != nil && accountName1 != "" {
			dmAttributesMap["AccountName"] = accountName1
		}
		subject1, _ := jsonpath.Get("$[0].subject", v)
		if subject1 != nil && subject1 != "" {
			dmAttributesMap["Subject"] = subject1
		}
	}

	if pushType, _ := get("push_type").(string); pushType == "dm" {
		if len(dmAttributesMap) == 0 {
			return nil, tferrs.WrapError(fmt.Errorf("`dm_attributes` is required when `push_type` is `dm`"))
		}
		if stsRoleArn, _ := get("sts_role_arn").(string); stsRoleArn == "" {
			return nil, tferrs.WrapError(fmt.Errorf("`sts_role_arn` is required when `push_type` is `dm`"))
		}
	}

	return dmAttributesMap, nil
}

func buildMessageServiceSubscriptionRequest(get func(string) interface{}, getOk func(string) (interface{}, bool)) (map[string]interface{}, error) {
	request := make(map[string]interface{})
	request["TopicName"] = get("topic_name")
	request["SubscriptionName"] = get("subscription_name")

	if v, ok := getOk("notify_strategy"); ok {
		request["NotifyStrategy"] = v
	}
	if v, ok := getOk("notify_content_format"); ok {
		request["NotifyContentFormat"] = v
	}
	if v, ok := getOk("filter_tag"); ok {
		request["MessageTag"] = v
	}
	request["Endpoint"] = get("endpoint")
	if v, ok := getOk("sts_role_arn"); ok {
		request["StsRoleArn"] = v
	}
	request["PushType"] = get("push_type")

	objectDataLocalMap := make(map[string]interface{})
	if v := get("dlq_policy"); !tfhelper.IsNil(v) {
		deadLetterTargetQueue1, _ := jsonpath.Get("$[0].dead_letter_target_queue", v)
		if deadLetterTargetQueue1 != nil && deadLetterTargetQueue1 != "" {
			objectDataLocalMap["DeadLetterTargetQueue"] = deadLetterTargetQueue1
		}
		enabled1, _ := jsonpath.Get("$[0].enabled", v)
		if enabled1 != nil && enabled1 != "" {
			objectDataLocalMap["Enabled"] = enabled1
		}
		objectDataLocalMapJson, err := json.Marshal(objectDataLocalMap)
		if err != nil {
			return nil, tferrs.WrapError(err)
		}
		request["DlqPolicy"] = string(objectDataLocalMapJson)
	}

	dmAttributesMap, err := buildMessageServiceSubscriptionDmAttributes(get)
	if err != nil {
		return nil, err
	}
	if len(dmAttributesMap) > 0 {
		dmAttributesMapJson, err := json.Marshal(dmAttributesMap)
		if err != nil {
			return nil, tferrs.WrapError(err)
		}
		request["DmAttributes"] = string(dmAttributesMapJson)
	}

	return request, nil
}

func subscribeMessageServiceSubscription(client *connectivity.AliyunClient, d *schema.ResourceData, request map[string]interface{}) (map[string]interface{}, error) {
	action := "Subscribe"
	query := make(map[string]interface{})
	var response map[string]interface{}
	wait := tfhelper.IncrementalWait(3*time.Second, 5*time.Second)
	err := retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		var err error
		response, err = client.RpcPost("Mns-open", "2022-01-19", action, query, request, true)
		if err != nil {
			if tfhelper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	tflogs.AddDebug(action, response, request)
	return response, err
}

func ResourceAliCloudMessageServiceSubscriptionCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*connectivity.AliyunClient)

	request, err := buildMessageServiceSubscriptionRequest(d.Get, func(key string) (interface{}, bool) { return d.GetOk(key) })
	if err != nil {
		return err
	}

	_, err = subscribeMessageServiceSubscription(client, d, request)
	if err != nil {
		return tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, "alicloud_message_service_subscription", "Subscribe", tferrs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprintf("%v:%v", request["TopicName"], request["SubscriptionName"]))

	// A subscription is not always readable right after Subscribe. Wait for it here: when Create
	// runs from Update (push_type change) d.IsNewResource() is false, so a NotFound inside Read
	// would clear the ID and leave an orphaned subscription outside the state.
	messageServiceServiceV2 := MessageServiceServiceV2{client}
	wait := tfhelper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		_, describeErr := messageServiceServiceV2.DescribeMessageServiceSubscription(d.Id())
		if describeErr == nil {
			return nil
		}
		if tferrs.NotFoundError(describeErr) || tfhelper.NeedRetry(describeErr) {
			wait()
			return retry.RetryableError(describeErr)
		}
		return retry.NonRetryableError(describeErr)
	})
	if err != nil {
		return tferrs.WrapError(err)
	}

	return ResourceAliCloudMessageServiceSubscriptionRead(d, meta)
}

func ResourceAliCloudMessageServiceSubscriptionRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	messageServiceServiceV2 := MessageServiceServiceV2{client}

	objectRaw, err := messageServiceServiceV2.DescribeMessageServiceSubscription(d.Id())
	if err != nil {
		if !d.IsNewResource() && tferrs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_message_service_subscription DescribeMessageServiceSubscription Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return tferrs.WrapError(err)
	}

	d.Set("create_time", objectRaw["CreateTime"])
	d.Set("endpoint", objectRaw["Endpoint"])
	d.Set("filter_tag", objectRaw["FilterTag"])
	d.Set("notify_content_format", objectRaw["NotifyContentFormat"])
	d.Set("notify_strategy", objectRaw["NotifyStrategy"])
	d.Set("subscription_name", objectRaw["SubscriptionName"])
	d.Set("topic_name", objectRaw["TopicName"])

	dlqPolicyMaps := make([]map[string]interface{}, 0)
	dlqPolicyMap := make(map[string]interface{})
	dlqPolicyRaw := make(map[string]interface{})
	if objectRaw["DlqPolicy"] != nil {
		dlqPolicyRaw = objectRaw["DlqPolicy"].(map[string]interface{})
	}
	if len(dlqPolicyRaw) > 0 {
		dlqPolicyMap["dead_letter_target_queue"] = dlqPolicyRaw["DeadLetterTargetQueue"]
		dlqPolicyMap["enabled"] = dlqPolicyRaw["Enabled"]

		dlqPolicyMaps = append(dlqPolicyMaps, dlqPolicyMap)
	}
	if err := d.Set("dlq_policy", dlqPolicyMaps); err != nil {
		return err
	}

	return nil
}

func ResourceAliCloudMessageServiceSubscriptionUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false

	var err error

	if d.HasChange("push_type") {
		// SetSubscriptionAttributes cannot change the push type and GetSubscriptionAttributes
		// does not return it, so the subscription is recreated. All local preconditions are
		// validated before the destructive Unsubscribe, and the previous configuration is
		// restored when the new subscription cannot be created.
		if _, err := buildMessageServiceSubscriptionRequest(d.Get, func(key string) (interface{}, bool) { return d.GetOk(key) }); err != nil {
			return err
		}
		previous := make(map[string]interface{})
		for _, key := range []string{"topic_name", "subscription_name", "endpoint", "push_type", "notify_strategy", "notify_content_format", "filter_tag", "sts_role_arn", "dm_attributes", "dlq_policy"} {
			old, _ := d.GetChange(key)
			previous[key] = old
		}
		if err := ResourceAliCloudMessageServiceSubscriptionDelete(d, meta); err != nil {
			return err
		}
		if err := ResourceAliCloudMessageServiceSubscriptionCreate(d, meta); err != nil {
			restoreRequest, restoreErr := buildMessageServiceSubscriptionRequest(
				func(key string) interface{} { return previous[key] },
				func(key string) (interface{}, bool) {
					value, ok := previous[key].(string)
					return value, ok && value != ""
				},
			)
			if restoreErr == nil {
				_, restoreErr = subscribeMessageServiceSubscription(client, d, restoreRequest)
			}
			if restoreErr != nil {
				return tferrs.WrapError(fmt.Errorf("%v; restoring the previous subscription failed: %v", err, restoreErr))
			}
			return err
		}
		return nil
	}

	parts, err := tfhelper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return tferrs.WrapError(err)
	}
	action := "SetSubscriptionAttributes"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["TopicName"] = parts[0]
	request["SubscriptionName"] = parts[1]

	if d.HasChange("notify_strategy") {
		update = true
	}
	if v, ok := d.GetOk("notify_strategy"); ok {
		request["NotifyStrategy"] = v
	}

	if d.HasChange("dlq_policy") {
		update = true
		objectDataLocalMap := make(map[string]interface{})

		if v := d.Get("dlq_policy"); v != nil {
			enabled1, _ := jsonpath.Get("$[0].enabled", v)
			if enabled1 != nil && (d.HasChange("dlq_policy.0.enabled") || enabled1 != "") {
				objectDataLocalMap["Enabled"] = enabled1

				if objectDataLocalMap["Enabled"].(bool) {
					deadLetterTargetQueue1, _ := jsonpath.Get("$[0].dead_letter_target_queue", v)
					if deadLetterTargetQueue1 != nil && (d.HasChange("dlq_policy.0.dead_letter_target_queue") || deadLetterTargetQueue1 != "") {
						objectDataLocalMap["DeadLetterTargetQueue"] = deadLetterTargetQueue1
					}
				}
			}

			objectDataLocalMapJson, err := json.Marshal(objectDataLocalMap)
			if err != nil {
				return tferrs.WrapError(err)
			}
			request["DlqPolicy"] = string(objectDataLocalMapJson)
		}
	}

	if update {
		wait := tfhelper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Mns-open", "2022-01-19", action, query, request, true)
			if err != nil {
				if tfhelper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		tflogs.AddDebug(action, response, request)
		if err != nil {
			return tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, d.Id(), action, tferrs.AlibabaCloudSdkGoERROR)
		}
	}

	return ResourceAliCloudMessageServiceSubscriptionRead(d, meta)
}

func ResourceAliCloudMessageServiceSubscriptionDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*connectivity.AliyunClient)
	parts, err := tfhelper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return tferrs.WrapError(err)
	}
	action := "Unsubscribe"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	request = make(map[string]interface{})
	request["SubscriptionName"] = parts[1]
	request["TopicName"] = parts[0]

	wait := tfhelper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Mns-open", "2022-01-19", action, query, request, true)

		if err != nil {
			if tfhelper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	tflogs.AddDebug(action, response, request)

	if err != nil {
		if tferrs.NotFoundError(err) {
			return nil
		}
		return tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, d.Id(), action, tferrs.AlibabaCloudSdkGoERROR)
	}

	return nil
}
