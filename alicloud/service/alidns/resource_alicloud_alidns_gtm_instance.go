package alidns

import (
	"fmt"
	"log"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAlicloudAlidnsGtmInstance() *schema.Resource {
	return &schema.Resource{
		Create: resourceAlicloudAlidnsGtmInstanceCreate,
		Read:   resourceAlicloudAlidnsGtmInstanceRead,
		Update: resourceAlicloudAlidnsGtmInstanceUpdate,
		Delete: resourceAlicloudAlidnsGtmInstanceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Schema: map[string]*schema.Schema{
			"alert_config": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"dingtalk_notice": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"email_notice": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"notice_type": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.StringInSlice([]string{"ADDR_RESUME", "ADDR_ALERT", "ADDR_POOL_GROUP_UNAVAILABLE", "ADDR_POOL_GROUP_AVAILABLE", "ACCESS_STRATEGY_POOL_GROUP_SWITCH", "MONITOR_NODE_IP_CHANGE"}, false),
						},
						"sms_notice": {
							Type:     schema.TypeBool,
							Optional: true,
						},
					},
				},
			},
			"alert_group": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"cname_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"PUBLIC"}, false),
			},
			"force_update": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"instance_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"lang": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"payment_type": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"Subscription"}, false),
			},
			"period": {
				Type:     schema.TypeInt,
				Required: true,
			},
			"renew_period": {
				Type:     schema.TypeInt,
				Optional: true,
				ForceNew: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return fmt.Sprint(d.Get("renewal_status")) == "ManualRenewal"
				},
			},
			"renewal_status": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"AutoRenewal", "ManualRenewal"}, false),
			},
			"package_edition": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"standard", "ultimate"}, false),
			},
			"health_check_task_count": {
				Type:         schema.TypeInt,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.IntBetween(0, 100000),
			},
			"sms_notification_count": {
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.IntBetween(0, 100000),
			},
			"strategy_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"GEO", "LATENCY"}, false),
			},
			"public_cname_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"CUSTOM", "SYSTEM_ASSIGN"}, false),
			},
			"public_rr": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return fmt.Sprint(d.Get("public_cname_mode")) == "SYSTEM_ASSIGN"
				},
			},
			"public_user_domain_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"public_zone_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return fmt.Sprint(d.Get("public_cname_mode")) == "SYSTEM_ASSIGN"
				},
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"ttl": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.IntInSlice([]int{60, 120, 300, 600}),
			},
		},
	}
}

func resourceAlicloudAlidnsGtmInstanceCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	var endpoint string
	var err error
	action := "CreateInstance"
	request := make(map[string]interface{})
	request["SubscriptionType"] = d.Get("payment_type")
	if v, ok := d.GetOk("period"); ok {
		request["Period"] = v
	}
	request["ProductCode"] = "dns"
	request["ProductType"] = "dns_gtm_public_cn"
	if client.IsInternationalAccount() {
		request["ProductType"] = "dns_gtm_public_intl"
	}
	if v, ok := d.GetOk("renew_period"); ok {
		request["RenewPeriod"] = v
	}
	if v, ok := d.GetOk("renewal_status"); ok {
		request["RenewalStatus"] = v
	}
	parameters := []map[string]string{
		{
			"Code":  "PackageEdition",
			"Value": fmt.Sprint(d.Get("package_edition")),
		},
		{
			"Code":  "HealthcheckTaskCount",
			"Value": fmt.Sprint(d.Get("health_check_task_count")),
		},
	}
	// International-site orders (NewOrderShow=false) reject the
	// SmsNotificationCount parameter, so the entry is only sent when the field
	// is configured. An explicit 0 is a legal quota, so presence is read from
	// the raw configuration instead of a zero-suppressing GetOk.
	if rawConfig := d.GetRawConfig(); rawConfig != cty.NilVal && !rawConfig.IsNull() {
		if v, ok := rawConfig.AsValueMap()["sms_notification_count"]; ok && !v.IsNull() && v.IsKnown() {
			parameters = append(parameters, map[string]string{
				"Code":  "SmsNotificationCount",
				"Value": fmt.Sprint(d.Get("sms_notification_count")),
			})
		}
	}

	request["Parameter"] = parameters
	request["ClientToken"] = helper.BuildClientToken("CreateInstance")
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, nil, request, true, endpoint)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			if !client.IsInternationalAccount() && errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
				request["ProductType"] = "dns_gtm_public_intl"
				endpoint = config.BssOpenAPIEndpointInternational
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_alidns_gtm_instance", action, errs.AlibabaCloudSdkGoERROR)
	}

	responseData := response["Data"].(map[string]interface{})
	d.SetId(fmt.Sprint(responseData["InstanceId"]))
	return resourceAlicloudAlidnsGtmInstanceUpdate(d, meta)
}
func resourceAlicloudAlidnsGtmInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	alidnsService := NewAlidnsService(client)
	object, err := alidnsService.DescribeAlidnsGtmInstance(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_alidns_gtm_instance alidnsService.DescribeAlidnsGtmInstance Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("resource_group_id", object["ResourceGroupId"])
	d.Set("payment_type", object["PaymentType"])
	d.Set("package_edition", object["VersionCode"])
	if config, ok := object["Config"].(map[string]interface{}); ok {
		d.Set("cname_type", config["CnameType"])
		d.Set("instance_name", config["InstanceName"])
		d.Set("strategy_mode", config["StrategyMode"])
		d.Set("public_cname_mode", config["PublicCnameMode"])
		d.Set("public_rr", config["PublicRr"])
		d.Set("public_user_domain_name", config["PublicUserDomainName"])
		d.Set("public_zone_name", config["PubicZoneName"])
		if v, ok := config["Ttl"]; ok {
			ttlVal, err := convert.FormatInt(v)
			if err != nil {
				return err
			}
			d.Set("ttl", ttlVal)
		}

		if alertGroup, ok := config["AlertGroup"]; ok && alertGroup != nil {
			v, err := convert.ConvertJsonStringToList(alertGroup.(string))
			if err != nil {
				return errs.WrapError(err)
			} else {
				d.Set("alert_group", v)
			}
		}

		if alertConfigsList, ok := config["AlertConfig"]; ok {
			alertConfigsArg := alertConfigsList.(map[string]interface{})
			if alertConfigConfig, ok := alertConfigsArg["AlertConfig"]; ok {
				alertConfigConfigArgs := alertConfigConfig.([]interface{})
				alertConfigsMaps := make([]map[string]interface{}, 0)
				for _, alertConfigMapArgitem := range alertConfigConfigArgs {
					alertConfigMapArg := alertConfigMapArgitem.(map[string]interface{})
					alertConfigsMap := map[string]interface{}{}
					alertConfigsMap["sms_notice"] = alertConfigMapArg["SmsNotice"]
					alertConfigsMap["notice_type"] = alertConfigMapArg["NoticeType"]
					alertConfigsMap["email_notice"] = alertConfigMapArg["EmailNotice"]
					alertConfigsMap["dingtalk_notice"] = alertConfigMapArg["DingtalkNotice"]
					alertConfigsMaps = append(alertConfigsMaps, alertConfigsMap)
				}
				d.Set("alert_config", alertConfigsMaps)
			}
		}
	}
	return nil
}
func resourceAlicloudAlidnsGtmInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var err error
	var response map[string]interface{}
	d.Partial(true)

	update := false
	request := map[string]interface{}{
		"ResourceId": d.Id(),
	}
	if d.HasChange("resource_group_id") {
		update = true
		if v, ok := d.GetOk("resource_group_id"); ok {
			request["NewResourceGroupId"] = v
		}
	}
	if update {
		if v, ok := d.GetOk("lang"); ok {
			request["Lang"] = v
		}
		action := "MoveGtmResourceGroup"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Alidns", "2015-01-09", action, nil, request, false)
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
	update = false
	switchDnsGtmInstanceStrategyModeRequest := map[string]interface{}{
		"InstanceId": d.Id(),
	}
	if d.HasChange("strategy_mode") {
		update = true
		if v, ok := d.GetOk("strategy_mode"); ok {
			switchDnsGtmInstanceStrategyModeRequest["StrategyMode"] = v
		}
	}
	if update {
		if v, ok := d.GetOk("lang"); ok {
			request["Lang"] = v
		}
		action := "SwitchDnsGtmInstanceStrategyMode"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Alidns", "2015-01-09", action, nil, switchDnsGtmInstanceStrategyModeRequest, false)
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
	update = false
	updateDnsGtmInstanceGlobalConfigReq := map[string]interface{}{
		"InstanceId": d.Id(),
	}
	if d.HasChange("alert_config") {
		update = true
		alertConfigMaps := make([]map[string]interface{}, 0)
		if v, ok := d.GetOk("alert_config"); ok {
			for _, alertConfig := range v.(*schema.Set).List() {
				alertConfigArg := alertConfig.(map[string]interface{})
				alertConfigMap := map[string]interface{}{}
				alertConfigMap["SmsNotice"] = alertConfigArg["sms_notice"]
				alertConfigMap["NoticeType"] = alertConfigArg["notice_type"]
				alertConfigMap["EmailNotice"] = alertConfigArg["email_notice"]
				alertConfigMap["DingtalkNotice"] = alertConfigArg["dingtalk_notice"]
				alertConfigMaps = append(alertConfigMaps, alertConfigMap)
			}
			updateDnsGtmInstanceGlobalConfigReq["AlertConfig"] = alertConfigMaps
		}

	}
	if d.HasChange("alert_group") {
		update = true
		if v, ok := d.GetOk("alert_group"); ok {
			updateDnsGtmInstanceGlobalConfigReq["AlertGroup"] = convert.ConvertListToJsonString(v.(*schema.Set).List())
		}
	}
	if d.HasChange("instance_name") {
		update = true
	}
	if v, ok := d.GetOk("instance_name"); ok {
		updateDnsGtmInstanceGlobalConfigReq["InstanceName"] = v
	}
	if d.HasChange("ttl") {
		update = true
		if v, ok := d.GetOk("ttl"); ok {
			updateDnsGtmInstanceGlobalConfigReq["Ttl"] = v
		}
	}
	if d.HasChange("public_cname_mode") {
		update = true
		if v, ok := d.GetOk("public_cname_mode"); ok {
			updateDnsGtmInstanceGlobalConfigReq["PublicCnameMode"] = v
		}
	}
	if d.HasChange("public_rr") {
		update = true
		if v, ok := d.GetOk("public_rr"); ok {
			updateDnsGtmInstanceGlobalConfigReq["PublicRr"] = v
		}
	}
	if d.HasChange("public_user_domain_name") {
		update = true
		if v, ok := d.GetOk("public_user_domain_name"); ok {
			updateDnsGtmInstanceGlobalConfigReq["PublicUserDomainName"] = v
		}
	}
	if d.HasChange("public_zone_name") {
		update = true
		if v, ok := d.GetOk("public_zone_name"); ok {
			updateDnsGtmInstanceGlobalConfigReq["PublicZoneName"] = v
		}
	}
	if d.HasChange("cname_type") {
		update = true
		if v, ok := d.GetOk("cname_type"); ok {
			updateDnsGtmInstanceGlobalConfigReq["CnameType"] = v
		}
	}
	if update {
		if v, ok := d.GetOkExists("force_update"); ok {
			updateDnsGtmInstanceGlobalConfigReq["ForceUpdate"] = v
		}
		if v, ok := d.GetOk("lang"); ok {
			updateDnsGtmInstanceGlobalConfigReq["Lang"] = v
		}
		action := "UpdateDnsGtmInstanceGlobalConfig"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Alidns", "2015-01-09", action, nil, updateDnsGtmInstanceGlobalConfigReq, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, updateDnsGtmInstanceGlobalConfigReq)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	d.Partial(false)
	return resourceAlicloudAlidnsGtmInstanceRead(d, meta)
}
func resourceAlicloudAlidnsGtmInstanceDelete(d *schema.ResourceData, meta interface{}) error {
	log.Printf("[WARN] Cannot destroy resourceAlicloudAlidnsGtmInstance. Terraform will remove this resource from the state file, however resources may remain.")
	return nil
}
