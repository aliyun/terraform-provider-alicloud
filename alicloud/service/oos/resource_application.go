package oos

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceApplication() *schema.Resource {
	return &schema.Resource{
		Create: resourceAlicloudOosApplicationCreate,
		Read:   resourceAlicloudOosApplicationRead,
		Update: resourceAlicloudOosApplicationUpdate,
		Delete: resourceAlicloudOosApplicationDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Schema: map[string]*schema.Schema{
			"application_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"application_source": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validateOosApplicationSource,
			},
			"service_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"deployment_type": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"delete_alarm_rules_before_update": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"alarm_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{Schema: map[string]*schema.Schema{
					"template_ids": {
						Type:     schema.TypeSet,
						Optional: true,
						Elem:     &schema.Schema{Type: schema.TypeString},
					},
					"health_check_url": {
						Type:     schema.TypeString,
						Optional: true,
					},
					"contact_groups": {
						Type:     schema.TypeSet,
						Optional: true,
						Elem:     &schema.Schema{Type: schema.TypeString},
					},
				}},
			},
			"tags": tags.TagsSchema(),
		},
	}
}

func resourceAlicloudOosApplicationCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	action := "CreateApplication"
	request := make(map[string]interface{})
	var err error
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}
	request["Name"] = d.Get("application_name")
	request["RegionId"] = client.RegionId
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}
	if v, ok := d.GetOk("tags"); ok {
		respJson, err := convert.ConvertMaptoJsonString(v.(map[string]interface{}))
		if err != nil {
			return errs.WrapError(err)
		}
		request["Tags"] = respJson
	}
	if v, ok := d.GetOk("application_source"); ok {
		request["ApplicationSource"] = v
	}
	if v, ok := d.GetOk("service_id"); ok {
		request["ServiceId"] = v
	}
	if v, ok := d.GetOk("deployment_type"); ok {
		request["DeploymentType"] = v
	}
	if v, ok := d.GetOk("alarm_config"); ok {
		alarmConfig, err := expandOosApplicationAlarmConfig(v)
		if err != nil {
			return errs.WrapError(err)
		}
		request["AlarmConfig"] = alarmConfig
	}
	request["ClientToken"] = helper.BuildClientToken("CreateApplication")
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("oos", "2019-06-01", action, nil, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_oos_application", action, errs.AlibabaCloudSdkGoERROR)
	}
	responseApplication := response["Application"].(map[string]interface{})
	d.SetId(fmt.Sprint(responseApplication["Name"]))

	return resourceAlicloudOosApplicationRead(d, meta)
}
func resourceAlicloudOosApplicationRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	oosService := OosService{client}
	object, err := oosService.DescribeOosApplication(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_oos_application oosService.DescribeOosApplication Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	d.Set("description", object["Description"])
	d.Set("application_name", object["Name"])
	d.Set("resource_group_id", object["ResourceGroupId"])
	d.Set("tags", tags.TagsToMap(object["Tags"]))
	d.Set("application_source", object["ApplicationSource"])
	d.Set("service_id", object["ServiceId"])
	d.Set("deployment_type", object["DeploymentType"])
	if alarmConfig, ok := object["AlarmConfig"].(map[string]interface{}); ok && len(alarmConfig) > 0 {
		d.Set("alarm_config", []interface{}{map[string]interface{}{
			"template_ids":     alarmConfig["TemplateIds"],
			"health_check_url": alarmConfig["HealthCheckUrl"],
			"contact_groups":   alarmConfig["ContactGroups"],
		}})
	} else {
		d.Set("alarm_config", []interface{}{})
	}
	return nil
}
func resourceAlicloudOosApplicationUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var err error
	var response map[string]interface{}
	update := false
	request := map[string]interface{}{
		"Name": d.Id(),
	}
	if d.HasChange("description") {
		update = true
		if v, ok := d.GetOk("description"); ok {
			request["Description"] = v
		}
	}
	request["RegionId"] = client.RegionId
	if d.HasChange("tags") {
		update = true
		if v, ok := d.GetOk("tags"); ok {
			respJson, err := convert.ConvertMaptoJsonString(v.(map[string]interface{}))
			if err != nil {
				return errs.WrapError(err)
			}
			request["Tags"] = respJson
		}
	}
	if d.HasChange("application_source") {
		update = true
		request["ApplicationSource"] = d.Get("application_source")
	}
	if d.HasChange("delete_alarm_rules_before_update") {
		update = true
	}
	if d.HasChange("alarm_config") {
		update = true
	}
	if d.HasChange("alarm_config") || d.Get("delete_alarm_rules_before_update").(bool) {
		alarmConfig, err := expandOosApplicationAlarmConfig(d.Get("alarm_config"))
		if err != nil {
			return errs.WrapError(err)
		}
		request["AlarmConfig"] = alarmConfig
	}
	if update && (d.HasChange("delete_alarm_rules_before_update") || d.Get("delete_alarm_rules_before_update").(bool)) {
		request["DeleteAlarmRulesBeforeUpdate"] = d.Get("delete_alarm_rules_before_update")
	}
	if update {
		action := "UpdateApplication"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("oos", "2019-06-01", action, nil, request, false)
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
	return resourceAlicloudOosApplicationRead(d, meta)
}
func validateOosApplicationSource(raw interface{}, key string) ([]string, []error) {
	var source map[string]interface{}
	if err := json.Unmarshal([]byte(raw.(string)), &source); err != nil {
		return nil, []error{fmt.Errorf("%s must be a valid JSON object: %w", key, err)}
	}
	if source == nil {
		return nil, []error{fmt.Errorf("%s must be a JSON object, not null", key)}
	}
	return nil, nil
}

func expandOosApplicationAlarmConfig(raw interface{}) (string, error) {
	configs := raw.([]interface{})
	alarmConfig := map[string]interface{}{
		"TemplateIds":    []string{},
		"HealthCheckUrl": "",
		"ContactGroups":  []string{},
	}
	if len(configs) > 0 && configs[0] != nil {
		config := configs[0].(map[string]interface{})
		alarmConfig["TemplateIds"] = convert.ExpandStringList(config["template_ids"].(*schema.Set).List())
		alarmConfig["HealthCheckUrl"] = config["health_check_url"]
		alarmConfig["ContactGroups"] = convert.ExpandStringList(config["contact_groups"].(*schema.Set).List())
	}
	return convert.ConvertMaptoJsonString(alarmConfig)
}

func resourceAlicloudOosApplicationDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	action := "DeleteApplication"
	var response map[string]interface{}
	var err error
	request := map[string]interface{}{
		"Name": d.Id(),
	}
	request["RegionId"] = client.RegionId
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("oos", "2019-06-01", action, nil, request, false)
		if err != nil {
			if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"DeleteConflict.Application"}) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"EntityNotExists.Application"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}
