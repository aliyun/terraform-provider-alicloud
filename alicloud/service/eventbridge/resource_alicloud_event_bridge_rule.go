package eventbridge

import (
	"fmt"
	"log"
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

func ResourceEventBridgeRule() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudEventBridgeRuleCreate,
		Read:   resourceAliCloudEventBridgeRuleRead,
		Update: resourceAliCloudEventBridgeRuleUpdate,
		Delete: resourceAliCloudEventBridgeRuleDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
			Update: schema.DefaultTimeout(10 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"event_bus_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"rule_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"filter_pattern": {
				Type:     schema.TypeString,
				Required: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"ENABLE", "DISABLE"}, false),
			},
			"targets": {
				Type:     schema.TypeList,
				Required: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"target_id": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"type": {
							Type:     schema.TypeString,
							Required: true,
							ValidateFunc: validators.StringInSlice([]string{
								"acs.alikafka",
								"acs.api.destination",
								"acs.arms.loki",
								"acs.datahub",
								"acs.dingtalk",
								"acs.eventbridge",
								"acs.eventbridge.olap",
								"acs.eventbus.SLSCloudLens",
								"acs.fc.function",
								"acs.fnf",
								"acs.k8s",
								"acs.mail",
								"acs.mns.queue",
								"acs.mns.topic",
								"acs.openapi",
								"acs.rabbitmq",
								"acs.rds.mysql",
								"acs.rocketmq",
								"acs.sae",
								"acs.sls",
								"acs.sms",
								"ApacheKafkaSelf",
								"http",
								"https",
								"mysql"}, false),
						},
						"endpoint": {
							Type:     schema.TypeString,
							Required: true,
						},
						"push_retry_strategy": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.StringInSlice([]string{"BACKOFF_RETRY", "EXPONENTIAL_DECAY_RETRY"}, false),
						},
						// lintignore: S018
						"dead_letter_queue": {
							Type:     schema.TypeSet,
							Optional: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"arn": {
										Type:     schema.TypeString,
										Optional: true,
									},
								},
							},
						},
						"param_list": {
							Type:     schema.TypeSet,
							Required: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"resource_key": {
										Type:     schema.TypeString,
										Required: true,
									},
									"form": {
										Type:         schema.TypeString,
										Required:     true,
										ValidateFunc: validators.StringInSlice([]string{"ORIGINAL", "TEMPLATE", "JSONPATH", "CONSTANT"}, false),
									},
									"template": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"value": {
										Type:     schema.TypeString,
										Optional: true,
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func resourceAliCloudEventBridgeRuleCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	var response map[string]interface{}
	action := "CreateRule"
	request := make(map[string]interface{})
	var err error

	request["EventBusName"] = d.Get("event_bus_name")
	request["RuleName"] = d.Get("rule_name")
	request["FilterPattern"] = d.Get("filter_pattern")

	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}

	targets := d.Get("targets")
	targetsMaps := make([]map[string]interface{}, 0)
	for _, targetsList := range targets.([]interface{}) {
		targetsMap := map[string]interface{}{}
		targetsArg := targetsList.(map[string]interface{})

		targetsMap["Id"] = targetsArg["target_id"]
		targetsMap["Type"] = targetsArg["type"]
		targetsMap["Endpoint"] = targetsArg["endpoint"]

		if pushRetryStrategy, ok := targetsArg["push_retry_strategy"]; ok && fmt.Sprint(pushRetryStrategy) != "" {
			targetsMap["PushRetryStrategy"] = pushRetryStrategy
		}

		if deadLetterQueue, ok := targetsArg["dead_letter_queue"]; ok {
			deadLetterQueueMap := map[string]interface{}{}
			for _, deadLetterQueueList := range deadLetterQueue.(*schema.Set).List() {
				deadLetterQueueArg := deadLetterQueueList.(map[string]interface{})

				if arn, ok := deadLetterQueueArg["arn"]; ok {
					deadLetterQueueMap["Arn"] = arn
				}
			}

			targetsMap["DeadLetterQueue"] = deadLetterQueueMap
		}

		paramList := targetsArg["param_list"]
		paramListMaps := make([]map[string]interface{}, 0)
		for _, paramListArgList := range paramList.(*schema.Set).List() {
			paramListMap := map[string]interface{}{}
			paramListArg := paramListArgList.(map[string]interface{})

			paramListMap["ResourceKey"] = paramListArg["resource_key"]
			paramListMap["Form"] = paramListArg["form"]

			if paramListMap["Form"] == "TEMPLATE" {
				if template, ok := paramListArg["template"]; ok {
					paramListMap["Template"] = template
				}

				if value, ok := paramListArg["value"]; ok {
					paramListMap["Value"] = value
				}
			}

			if paramListMap["Form"] == "JSONPATH" || paramListMap["Form"] == "CONSTANT" {
				if value, ok := paramListArg["value"]; ok {
					paramListMap["Value"] = value
				}
			}

			paramListMaps = append(paramListMaps, paramListMap)
		}

		targetsMap["ParamList"] = paramListMaps

		targetsMaps = append(targetsMaps, targetsMap)
	}

	targetsMapsJson, err := convert.ConvertArrayObjectToJsonString(targetsMaps)
	if err != nil {
		return errs.WrapError(err)
	}

	request["EventTargets"] = targetsMapsJson
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		response, err = client.RpcPost("eventbridge", "2020-04-01", action, nil, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_event_bridge_rule", action, errs.AlibabaCloudSdkGoERROR)
	}

	if fmt.Sprint(response["Code"]) != "Success" {
		return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
	}

	d.SetId(fmt.Sprintf("%v:%v", request["EventBusName"], request["RuleName"]))

	return resourceAliCloudEventBridgeRuleUpdate(d, meta)
}

// eventBridgeRuleServiceDefaultParam reports whether the param is one of the
// server-side completed defaults of the event bridge service: PutTargets only
// stores the configured params, but GetRule returns the completed effective
// list, e.g. InvocationType=Sync and DataFormat=Object are added for
// acs.fc.function targets and IsBase64Encode is added for acs.mns.queue
// targets even when they were not part of the request.
func eventBridgeRuleServiceDefaultParam(resourceKey, value string) bool {
	switch resourceKey {
	case "InvocationType":
		return value == "Sync"
	case "DataFormat":
		return value == "Object"
	case "IsBase64Encode":
		return value == "true" || value == "false"
	default:
		return false
	}
}

func resourceAliCloudEventBridgeRuleRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	eventBridgeService := EventbridgeService{client}

	object, err := eventBridgeService.DescribeEventBridgeRule(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_event_bridge_rule eventBridgeService.DescribeEventBridgeRule Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("event_bus_name", object["EventBusName"])
	d.Set("rule_name", object["RuleName"])
	d.Set("filter_pattern", object["FilterPattern"])
	d.Set("description", object["Description"])
	d.Set("status", object["Status"])

	if targetsList, ok := object["Targets"]; ok {
		// The service completes the target ParamList with server-side
		// default params that were not part of the PutTargets request, e.g.
		// InvocationType=Sync and DataFormat=Object for acs.fc.function
		// targets and IsBase64Encode for queue targets. Writing them back
		// unconditionally makes every plan/apply show a perpetual in-place
		// update on targets.param_list, so a completed default is only kept
		// when the same resource key is already present in state, i.e. when
		// the user actually configured it. On import the prior state only
		// holds the resource id and there is no configured key set to filter
		// against, so every server-returned param is kept and the imported
		// state reflects the remote rule; a first apply then converges it
		// to the configuration.
		stateParamKeys := make(map[string]map[string]struct{})
		for _, stateTarget := range d.Get("targets").([]interface{}) {
			stateTargetArg, ok := stateTarget.(map[string]interface{})
			if !ok {
				continue
			}
			keys := make(map[string]struct{})
			if paramList, ok := stateTargetArg["param_list"].(*schema.Set); ok {
				for _, param := range paramList.List() {
					if paramArg, ok := param.(map[string]interface{}); ok {
						keys[fmt.Sprint(paramArg["resource_key"])] = struct{}{}
					}
				}
			}
			stateParamKeys[fmt.Sprint(stateTargetArg["target_id"])] = keys
		}

		targetsMaps := make([]map[string]interface{}, 0)
		for _, targets := range targetsList.([]interface{}) {
			targetsArg := targets.(map[string]interface{})
			targetsMap := make(map[string]interface{})

			targetId := fmt.Sprint(targetsArg["Id"])
			targetsMap["target_id"] = targetsArg["Id"]
			targetsMap["type"] = targetsArg["Type"]
			targetsMap["endpoint"] = targetsArg["Endpoint"]

			if pushRetryStrategy, ok := targetsArg["PushRetryStrategy"]; ok {
				targetsMap["push_retry_strategy"] = pushRetryStrategy
			}

			if deadLetterQueue, ok := targetsArg["DeadLetterQueue"]; ok && deadLetterQueue != nil {
				deadLetterQueueMaps := make([]map[string]interface{}, 0)
				deadLetterQueueArg := deadLetterQueue.(map[string]interface{})
				deadLetterQueueMap := map[string]interface{}{}

				if deadLetterQueueArgArn, ok := deadLetterQueueArg["Arn"]; ok {
					deadLetterQueueMap["arn"] = deadLetterQueueArgArn
				}

				if len(deadLetterQueueMap) > 0 {
					deadLetterQueueMaps = append(deadLetterQueueMaps, deadLetterQueueMap)
				}

				targetsMap["dead_letter_queue"] = deadLetterQueueMaps
			}

			if paramList, ok := targetsArg["ParamList"]; ok {
				paramListMaps := make([]map[string]interface{}, 0)
				for _, paramLists := range paramList.([]interface{}) {
					paramListMap := make(map[string]interface{})
					paramListArg := paramLists.(map[string]interface{})

					resourceKey := fmt.Sprint(paramListArg["ResourceKey"])
					value := fmt.Sprint(paramListArg["Value"])

					// Skip the server-side completed default params (see
					// the comment above stateParamKeys) as long as the user
					// did not configure the same resource key. A target that
					// is absent from the prior state has no configured key
					// set to compare against (import or out-of-band added
					// target), so all of its server-returned params are
					// kept to make the state reflect the remote rule.
					if eventBridgeRuleServiceDefaultParam(resourceKey, value) {
						if keys, targetInState := stateParamKeys[targetId]; targetInState {
							if _, ok := keys[resourceKey]; !ok {
								continue
							}
						}
					}

					paramListMap["resource_key"] = paramListArg["ResourceKey"]

					form := fmt.Sprint(paramListArg["Form"])
					paramListMap["form"] = paramListArg["Form"]

					// Keep the read-back symmetric with the write side: only
					// the fields the corresponding Form submits are written
					// to state, so the TypeSet hash of a configured param
					// stays stable across plan/apply.
					switch form {
					case "TEMPLATE":
						if template, ok := paramListArg["Template"]; ok {
							paramListMap["template"] = template
						}
						if v, ok := paramListArg["Value"]; ok {
							paramListMap["value"] = v
						}
					case "JSONPATH", "CONSTANT":
						if v, ok := paramListArg["Value"]; ok {
							paramListMap["value"] = v
						}
					}

					paramListMaps = append(paramListMaps, paramListMap)
				}

				targetsMap["param_list"] = paramListMaps
			}

			targetsMaps = append(targetsMaps, targetsMap)
		}

		d.Set("targets", targetsMaps)
	}

	return nil
}

func resourceAliCloudEventBridgeRuleUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	eventBridgeService := EventbridgeService{client}
	var response map[string]interface{}
	d.Partial(true)

	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}

	update := false
	request := map[string]interface{}{
		"EventBusName": parts[0],
		"RuleName":     parts[1],
	}

	if !d.IsNewResource() && d.HasChange("filter_pattern") {
		update = true
	}
	request["FilterPattern"] = d.Get("filter_pattern")

	if !d.IsNewResource() && d.HasChange("description") {
		update = true
	}
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}

	if update {
		action := "UpdateRule"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("eventbridge", "2020-04-01", action, nil, request, true)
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

		if fmt.Sprint(response["Code"]) != "Success" {
			return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
		}

	}

	update = false
	putTargetsReq := map[string]interface{}{
		"EventBusName": parts[0],
		"RuleName":     parts[1],
	}

	if !d.IsNewResource() && d.HasChange("targets") {
		update = true
	}
	targets := d.Get("targets")
	targetsMaps := make([]map[string]interface{}, 0)
	for _, targetsList := range targets.([]interface{}) {
		targetsMap := map[string]interface{}{}
		targetsArg := targetsList.(map[string]interface{})

		targetsMap["Id"] = targetsArg["target_id"]
		targetsMap["Type"] = targetsArg["type"]
		targetsMap["Endpoint"] = targetsArg["endpoint"]

		if pushRetryStrategy, ok := targetsArg["push_retry_strategy"]; ok && fmt.Sprint(pushRetryStrategy) != "" {
			targetsMap["PushRetryStrategy"] = pushRetryStrategy
		}

		if deadLetterQueue, ok := targetsArg["dead_letter_queue"]; ok {
			deadLetterQueueMap := map[string]interface{}{}
			for _, deadLetterQueueList := range deadLetterQueue.(*schema.Set).List() {
				deadLetterQueueArg := deadLetterQueueList.(map[string]interface{})

				if arn, ok := deadLetterQueueArg["arn"]; ok {
					deadLetterQueueMap["Arn"] = arn
				}
			}

			targetsMap["DeadLetterQueue"] = deadLetterQueueMap
		}

		paramList := targetsArg["param_list"]
		paramListMaps := make([]map[string]interface{}, 0)
		for _, paramListArgList := range paramList.(*schema.Set).List() {
			paramListMap := map[string]interface{}{}
			paramListArg := paramListArgList.(map[string]interface{})

			paramListMap["ResourceKey"] = paramListArg["resource_key"]
			paramListMap["Form"] = paramListArg["form"]

			if paramListMap["Form"] == "TEMPLATE" {
				if template, ok := paramListArg["template"]; ok {
					paramListMap["Template"] = template
				}

				if value, ok := paramListArg["value"]; ok {
					paramListMap["Value"] = value
				}
			}

			if paramListMap["Form"] == "JSONPATH" || paramListMap["Form"] == "CONSTANT" {
				if value, ok := paramListArg["value"]; ok {
					paramListMap["Value"] = value
				}
			}

			paramListMaps = append(paramListMaps, paramListMap)
		}

		targetsMap["ParamList"] = paramListMaps

		targetsMaps = append(targetsMaps, targetsMap)
	}

	targetsMapsJson, err := convert.ConvertArrayObjectToJsonString(targetsMaps)
	if err != nil {
		return errs.WrapError(err)
	}

	putTargetsReq["Targets"] = targetsMapsJson

	if update {
		action := "PutTargets"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("eventbridge", "2020-04-01", action, nil, putTargetsReq, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, putTargetsReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		if fmt.Sprint(response["Code"]) != "Success" {
			return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
		}

	}

	if d.HasChange("status") {
		object, err := eventBridgeService.DescribeEventBridgeRule(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}

		target := d.Get("status").(string)
		if object["Status"].(string) != target {
			if target == "DISABLE" {
				request := map[string]interface{}{
					"EventBusName": parts[0],
					"RuleName":     parts[1],
				}

				action := "DisableRule"
				wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
				err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
					response, err = client.RpcPost("eventbridge", "2020-04-01", action, nil, request, true)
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

				if fmt.Sprint(response["Code"]) != "Success" {
					return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
				}

				stateConf := helper.BuildStateConf([]string{}, []string{"DISABLE"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, eventBridgeService.EventBridgeRuleStateRefreshFunc(d.Id(), []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}
			}

			if target == "ENABLE" {
				request := map[string]interface{}{
					"EventBusName": parts[0],
					"RuleName":     parts[1],
				}

				action := "EnableRule"
				wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
				err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
					response, err = client.RpcPost("eventbridge", "2020-04-01", action, nil, request, true)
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

				if fmt.Sprint(response["Code"]) != "Success" {
					return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
				}

				stateConf := helper.BuildStateConf([]string{}, []string{"ENABLE"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, eventBridgeService.EventBridgeRuleStateRefreshFunc(d.Id(), []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}
			}

		}
	}

	d.Partial(false)

	return resourceAliCloudEventBridgeRuleRead(d, meta)
}

func resourceAliCloudEventBridgeRuleDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	eventBridgeService := EventbridgeService{client}
	action := "DeleteRule"
	var response map[string]interface{}

	var err error

	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}

	request := map[string]interface{}{
		"EventBusName": parts[0],
		"RuleName":     parts[1],
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutDelete)), func() *retry.RetryError {
		response, err = client.RpcPost("eventbridge", "2020-04-01", action, nil, request, true)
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

	if errs.IsExpectedErrorCodes(fmt.Sprint(response["Code"]), []string{"EventRuleNotExisted"}) {
		return nil
	}
	stateConf := helper.BuildStateConf([]string{}, []string{}, d.Timeout(schema.TimeoutDelete), 5*time.Second, eventBridgeService.EventBridgeRuleStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}
