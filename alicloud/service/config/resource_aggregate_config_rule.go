package config

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceAggregateConfigRule() *schema.Resource {
	return &schema.Resource{
		Create: ResourceAggregateConfigRuleCreate,
		Read:   ResourceAggregateConfigRuleRead,
		Update: ResourceAggregateConfigRuleUpdate,
		Delete: ResourceAggregateConfigRuleDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
			Update: schema.DefaultTimeout(10 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"aggregate_config_rule_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"aggregator_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"config_rule_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"config_rule_trigger_types": {
				Type:     schema.TypeString,
				Required: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"exclude_resource_ids_scope": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"exclude_tags_scope": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"tag_key": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"tag_value": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
			// lintignore: S006
			"input_parameters": {
				Type:     schema.TypeMap,
				Optional: true,
			},
			"maximum_execution_frequency": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"One_Hour", "Six_Hours", "Three_Hours", "Twelve_Hours", "TwentyFour_Hours"}, false),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if fmt.Sprint(d.Get("config_rule_trigger_types")) == "ConfigurationItemChangeNotification" {
						return true
					}
					return false
				},
			},
			"region_ids_scope": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"resource_group_ids_scope": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"resource_types_scope": {
				Type:     schema.TypeList,
				Required: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"risk_level": {
				Type:         schema.TypeInt,
				Required:     true,
				ValidateFunc: validators.IntInSlice([]int{1, 2, 3}),
			},
			"source_identifier": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"source_owner": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"ALIYUN", "CUSTOM_FC"}, false),
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"ACTIVE", "INACTIVE"}, false),
				Computed:     true,
			},
			"tag_key_scope": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"tag_value_scope": {
				Type:     schema.TypeString,
				Optional: true,
			},
		},
	}
}

func ResourceAggregateConfigRuleCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	var response map[string]interface{}
	var err error
	action := "CreateAggregateConfigRule"
	request := make(map[string]interface{})

	request["ConfigRuleName"] = d.Get("aggregate_config_rule_name")
	request["AggregatorId"] = d.Get("aggregator_id")
	request["ConfigRuleTriggerTypes"] = d.Get("config_rule_trigger_types")
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}
	if v, ok := d.GetOk("exclude_resource_ids_scope"); ok {
		request["ExcludeResourceIdsScope"] = v
	}
	if v, ok := d.GetOk("exclude_tags_scope"); ok {
		for i, dataLoop := range v.([]interface{}) {
			dataLoopTmp := dataLoop.(map[string]interface{})
			request[fmt.Sprintf("ExcludeTagsScope.%d.TagKey", i+1)] = dataLoopTmp["tag_key"]
			request[fmt.Sprintf("ExcludeTagsScope.%d.TagValue", i+1)] = dataLoopTmp["tag_value"]
		}
	}
	if v, ok := d.GetOk("input_parameters"); ok {
		if v, err := convert.ConvertMaptoJsonString(v.(map[string]interface{})); err == nil {
			request["InputParameters"] = v
		} else {
			return errs.WrapError(err)
		}
	}
	if v, ok := d.GetOk("maximum_execution_frequency"); ok {
		request["MaximumExecutionFrequency"] = v
	}
	if v, ok := d.GetOk("region_ids_scope"); ok {
		request["RegionIdsScope"] = v
	}
	if v, ok := d.GetOk("resource_group_ids_scope"); ok {
		request["ResourceGroupIdsScope"] = v
	}
	request["ResourceTypesScope"] = convert.ConvertListToCommaSeparate(d.Get("resource_types_scope").([]interface{}))
	request["RiskLevel"] = d.Get("risk_level")
	request["SourceIdentifier"] = d.Get("source_identifier")
	request["SourceOwner"] = d.Get("source_owner")
	if v, ok := d.GetOk("tag_key_scope"); ok {
		request["TagKeyScope"] = v
	}
	if v, ok := d.GetOk("tag_value_scope"); ok {
		request["TagValueScope"] = v
	}
	request["ClientToken"] = helper.BuildClientToken("CreateAggregateConfigRule")
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Config", "2020-09-07", action, nil, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_config_aggregate_config_rule", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(request["AggregatorId"], ":", response["ConfigRuleId"]))

	return ResourceAggregateConfigRuleUpdate(d, meta)
}

func ResourceAggregateConfigRuleRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	configService := NewConfigService(client)
	object, err := configService.DescribeConfigAggregateConfigRule(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_config_aggregate_config_rule configService.DescribeConfigAggregateConfigRule Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("aggregator_id", parts[0])
	d.Set("config_rule_id", parts[1])
	d.Set("aggregate_config_rule_name", object["ConfigRuleName"])
	d.Set("config_rule_trigger_types", object["ConfigRuleTriggerTypes"])
	d.Set("description", object["Description"])
	d.Set("exclude_resource_ids_scope", object["ExcludeResourceIdsScope"])
	if v, ok := object["ExcludeTagsScope"].([]interface{}); ok {
		excludeTagsScopeList := make([]map[string]interface{}, 0)
		for _, val := range v {
			item := val.(map[string]interface{})
			excludeTagsScopeList = append(excludeTagsScopeList, map[string]interface{}{
				"tag_key":   item["TagKey"],
				"tag_value": item["TagValue"],
			})
		}
		if err := d.Set("exclude_tags_scope", excludeTagsScopeList); err != nil {
			return errs.WrapError(err)
		}
	}
	d.Set("input_parameters", object["InputParameters"])
	d.Set("maximum_execution_frequency", object["MaximumExecutionFrequency"])
	d.Set("region_ids_scope", object["RegionIdsScope"])
	d.Set("resource_group_ids_scope", object["ResourceGroupIdsScope"])
	d.Set("resource_types_scope", object["Scope"].(map[string]interface{})["ComplianceResourceTypes"])
	risk_levelVal, err := convert.FormatInt(object["RiskLevel"])
	if err != nil {
		return err
	}
	d.Set("risk_level", risk_levelVal)
	d.Set("source_identifier", object["Source"].(map[string]interface{})["Identifier"])
	d.Set("source_owner", object["Source"].(map[string]interface{})["Owner"])
	d.Set("status", object["ConfigRuleState"])
	d.Set("tag_key_scope", object["TagKeyScope"])
	d.Set("tag_value_scope", object["TagValueScope"])
	return nil
}

func ResourceAggregateConfigRuleUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)

	configService := NewConfigService(client)
	d.Partial(true)
	var response map[string]interface{}
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	update := false
	request := map[string]interface{}{
		"AggregatorId": parts[0],
		"ConfigRuleId": parts[1],
	}
	if !d.IsNewResource() && d.HasChange("config_rule_trigger_types") {
		update = true
	}
	request["ConfigRuleTriggerTypes"] = d.Get("config_rule_trigger_types")
	if !d.IsNewResource() && d.HasChange("resource_types_scope") {
		update = true
	}
	request["ResourceTypesScope"] = convert.ConvertListToCommaSeparate(d.Get("resource_types_scope").([]interface{}))
	if !d.IsNewResource() && d.HasChange("risk_level") {
		update = true
	}
	request["RiskLevel"] = d.Get("risk_level")
	if !d.IsNewResource() && d.HasChange("description") {
		update = true
		request["Description"] = d.Get("description")
	}
	if !d.IsNewResource() && d.HasChange("exclude_resource_ids_scope") {
		update = true
		request["ExcludeResourceIdsScope"] = d.Get("exclude_resource_ids_scope")
	}
	if !d.IsNewResource() && d.HasChange("exclude_tags_scope") {
		update = true
		for i, dataLoop := range d.Get("exclude_tags_scope").([]interface{}) {
			dataLoopTmp := dataLoop.(map[string]interface{})
			request[fmt.Sprintf("ExcludeTagsScope.%d.TagKey", i+1)] = dataLoopTmp["tag_key"]
			request[fmt.Sprintf("ExcludeTagsScope.%d.TagValue", i+1)] = dataLoopTmp["tag_value"]
		}
	}
	if !d.IsNewResource() && d.HasChange("input_parameters") {
		update = true
		if v, err := convert.ConvertMaptoJsonString(d.Get("input_parameters").(map[string]interface{})); err == nil {
			request["InputParameters"] = v
		} else {
			return errs.WrapError(err)
		}
	}
	// UpdateAggregateConfigRule requires MaximumExecutionFrequency whenever
	// ConfigRuleTriggerTypes contains ScheduledNotification and the rule
	// already has a frequency value, even if only unrelated fields changed,
	// so pass the current value on every such update as Create does; when
	// the trigger types no longer contain ScheduledNotification, keep the
	// base behavior of not sending the attribute. When no frequency value
	// exists yet, also keep the base behavior of not sending it: the server
	// applies its own default, and the status acceptance test switches the
	// trigger types to include ScheduledNotification before any frequency
	// is configured.
	if !d.IsNewResource() && strings.Contains(fmt.Sprint(d.Get("config_rule_trigger_types")), "ScheduledNotification") {
		if v, ok := d.GetOk("maximum_execution_frequency"); ok {
			request["MaximumExecutionFrequency"] = v
		}
	}
	if !d.IsNewResource() && d.HasChange("maximum_execution_frequency") {
		update = true
	}
	if !d.IsNewResource() && d.HasChange("region_ids_scope") {
		update = true
		request["RegionIdsScope"] = d.Get("region_ids_scope")
	}
	if !d.IsNewResource() && d.HasChange("resource_group_ids_scope") {
		update = true
		request["ResourceGroupIdsScope"] = d.Get("resource_group_ids_scope")
	}
	if !d.IsNewResource() && d.HasChange("tag_key_scope") {
		update = true
		request["TagKeyScope"] = d.Get("tag_key_scope")
	}
	if !d.IsNewResource() && d.HasChange("tag_value_scope") {
		update = true
		request["TagKeyScope"] = d.Get("tag_key_scope")
		request["TagValueScope"] = d.Get("tag_value_scope")
	}
	if update {
		action := "UpdateAggregateConfigRule"
		request["ClientToken"] = helper.BuildClientToken("UpdateAggregateConfigRule")
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Config", "2020-09-07", action, nil, request, true)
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
	if d.HasChange("status") {
		update = true
	}
	if update {
		configService := NewConfigService(client)
		object, err := configService.DescribeConfigAggregateConfigRule(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}
		target := d.Get("status").(string)
		if value, exist := object["ConfigRuleState"]; exist && value.(string) != target {
			if target == "ACTIVE" {
				err := configService.ActiveAggregateConfigRules(parts[1], parts[0])
				if err != nil {
					return errs.WrapError(err)
				}
			}
			if target == "INACTIVE" {
				err := configService.DeactiveAggregateConfigRules(parts[1], parts[0])
				if err != nil {
					return errs.WrapError(err)
				}
			}
		}
	}
	d.Partial(false)
	stateConf := helper.BuildStateConf([]string{}, []string{"ACTIVE", "INACTIVE"}, d.Timeout(schema.TimeoutCreate), 10*time.Second, configService.ConfigAggregateConfigRuleStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return ResourceAggregateConfigRuleRead(d, meta)
}

func ResourceAggregateConfigRuleDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	action := "DeleteAggregateConfigRules"
	var response map[string]interface{}

	request := map[string]interface{}{
		"AggregatorId":  parts[0],
		"ConfigRuleIds": parts[1],
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Config", "2020-09-07", action, nil, request, false)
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
		if errs.IsExpectedErrors(err, []string{"ConfigRuleCanNotDelete", "ConfigRuleNotExists", "Invalid.AggregatorId.Value", "Invalid.ConfigRuleId.Value"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}
