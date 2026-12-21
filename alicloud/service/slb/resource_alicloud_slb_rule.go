package slb

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func ResourceRule() *schema.Resource {
	return &schema.Resource{
		Create:        resourceRuleCreate,
		Read:          resourceRuleRead,
		Update:        resourceRuleUpdate,
		Delete:        resourceRuleDelete,
		CustomizeDiff: validateSlbRuleHealthCheck,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(1 * time.Minute),
			Read:   schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(1 * time.Minute),
			Update: schema.DefaultTimeout(1 * time.Minute),
		},

		Schema: map[string]*schema.Schema{
			"load_balancer_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},

			"frontend_port": {
				Type:         schema.TypeInt,
				ValidateFunc: validation.IntBetween(1, 65535),
				Required:     true,
				ForceNew:     true,
			},

			"listener_protocol": {
				Type:         schema.TypeString,
				ValidateFunc: validation.StringInSlice([]string{"http", "https"}, false),
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				DiffSuppressFunc: func(_, old, new string, d *schema.ResourceData) bool {
					return d.Id() != "" && (old == "" || new == "")
				},
			},

			"name": {
				Type:     schema.TypeString,
				Optional: true,
				Default:  "tf-slb-rule",
			},

			"listener_sync": {
				Type:         schema.TypeString,
				ValidateFunc: validation.StringInSlice([]string{"on", "off"}, false),
				Optional:     true,
				Default:      string(OnFlag),
			},
			"scheduler": {
				Type:             schema.TypeString,
				ValidateFunc:     validation.StringInSlice([]string{"wrr", "wlc", "rr"}, false),
				Optional:         true,
				Default:          WRRScheduler,
				DiffSuppressFunc: slbRuleListenerSyncDiffSuppressFunc,
			},
			"domain": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				AtLeastOneOf: []string{"domain", "url"},
			},
			"url": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"server_group_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"cookie": {
				Type:             schema.TypeString,
				ValidateFunc:     validation.StringLenBetween(1, 200),
				Optional:         true,
				DiffSuppressFunc: slbRuleCookieDiffSuppressFunc,
			},
			"cookie_timeout": {
				Type:             schema.TypeInt,
				ValidateFunc:     validation.IntBetween(0, 86400),
				Optional:         true,
				DiffSuppressFunc: slbRuleCookieTimeoutDiffSuppressFunc,
			},
			"health_check": {
				Type:             schema.TypeString,
				ValidateFunc:     validation.StringInSlice([]string{"on", "off"}, false),
				Optional:         true,
				Default:          OnFlag,
				DiffSuppressFunc: slbRuleListenerSyncDiffSuppressFunc,
			},
			"health_check_http_code": {
				Type: schema.TypeString,
				ValidateFunc: validators.ValidateAllowedSplitStringValue([]string{
					string(HTTP_2XX), string(HTTP_3XX), string(HTTP_4XX), string(HTTP_5XX)}, ","),
				Optional:         true,
				Default:          HTTP_2XX,
				DiffSuppressFunc: slbRuleHealthCheckDiffSuppressFunc,
			},
			"health_check_interval": {
				Type:             schema.TypeInt,
				ValidateFunc:     validation.IntBetween(0, 50),
				Optional:         true,
				Default:          2,
				DiffSuppressFunc: slbRuleHealthCheckDiffSuppressFunc,
			},
			"health_check_domain": {
				Type:             schema.TypeString,
				ValidateFunc:     validation.StringLenBetween(1, 80),
				Optional:         true,
				DiffSuppressFunc: slbRuleHealthCheckDiffSuppressFunc,
			},
			"health_check_uri": {
				Type:             schema.TypeString,
				ValidateFunc:     validation.StringLenBetween(1, 80),
				Optional:         true,
				Default:          "/",
				DiffSuppressFunc: slbRuleHealthCheckDiffSuppressFunc,
			},
			"health_check_connect_port": {
				Type: schema.TypeInt,
				ValidateFunc: validation.Any(
					validation.IntBetween(1, 65535),
					validation.IntInSlice([]int{-520, 0})),
				Optional:         true,
				Computed:         true,
				DiffSuppressFunc: slbRuleHealthCheckDiffSuppressFunc,
			},
			"health_check_timeout": {
				Type:             schema.TypeInt,
				ValidateFunc:     validation.IntBetween(0, 300),
				Optional:         true,
				Default:          5,
				DiffSuppressFunc: slbRuleHealthCheckDiffSuppressFunc,
			},
			"healthy_threshold": {
				Type:             schema.TypeInt,
				ValidateFunc:     validation.IntBetween(0, 10),
				Optional:         true,
				Default:          3,
				DiffSuppressFunc: slbRuleHealthCheckDiffSuppressFunc,
			},
			"unhealthy_threshold": {
				Type:             schema.TypeInt,
				ValidateFunc:     validation.IntBetween(0, 10),
				Optional:         true,
				Default:          3,
				DiffSuppressFunc: slbRuleHealthCheckDiffSuppressFunc,
			},
			//http & https
			"sticky_session": {
				Type:             schema.TypeString,
				ValidateFunc:     validation.StringInSlice([]string{"on", "off"}, false),
				Optional:         true,
				Default:          OffFlag,
				DiffSuppressFunc: slbRuleListenerSyncDiffSuppressFunc,
			},
			//http & https
			"sticky_session_type": {
				Type: schema.TypeString,
				ValidateFunc: validation.StringInSlice([]string{
					string(InsertStickySessionType),
					string(ServerStickySessionType)}, false),
				Optional:         true,
				DiffSuppressFunc: slbRuleStickySessionTypeDiffSuppressFunc,
			},
			"delete_protection_validation": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
		},
	}
}

func validateSlbRuleHealthCheck(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	if !d.NewValueKnown("listener_sync") || !d.NewValueKnown("health_check") {
		return nil
	}
	return validateSlbRuleHealthCheckConfig(fmt.Sprint(d.Get("listener_sync")), fmt.Sprint(d.Get("health_check")), d.GetRawConfig())
}

func validateSlbRuleHealthCheckWrite(d *schema.ResourceData) error {
	return validateSlbRuleHealthCheckConfig(fmt.Sprint(d.Get("listener_sync")), fmt.Sprint(d.Get("health_check")), d.GetRawConfig())
}

func validateSlbRuleHealthCheckConfig(listenerSync, healthCheck string, rawConfig cty.Value) error {
	if listenerSync != string(OffFlag) || healthCheck != string(OnFlag) || rawConfig == cty.NilVal || !rawConfig.IsKnown() || rawConfig.IsNull() {
		return nil
	}
	for _, field := range []string{"health_check_interval", "health_check_timeout", "health_check_connect_port", "healthy_threshold", "unhealthy_threshold"} {
		value := rawConfig.GetAttr(field)
		if !value.IsKnown() || value.IsNull() {
			continue
		}
		if value.AsBigFloat().Sign() == 0 {
			return fmt.Errorf("%s must be greater than 0 when listener_sync is off and health_check is on", field)
		}
	}
	return nil
}

func resourceRuleCreate(d *schema.ResourceData, meta interface{}) error {
	if err := validateSlbRuleHealthCheckWrite(d); err != nil {
		return err
	}
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	action := "CreateRules"
	request := make(map[string]interface{})
	var err error

	rule := make(map[string]interface{}, 0)
	if v, ok := d.GetOk("domain"); ok {
		rule["Domain"] = v.(string)
	}
	if v, ok := d.GetOk("url"); ok {
		rule["Url"] = v.(string)
	}

	rule["VServerGroupId"] = strings.Trim(d.Get("server_group_id").(string), " ")
	rule["RuleName"] = strings.Trim(d.Get("name").(string), " ")

	ruleMaps := append([]map[string]interface{}{}, rule)
	ruleMapsStr, err := convert.ConvertListMapToJsonString(ruleMaps)
	if err != nil {
		return errs.WrapError(err)
	}

	request["RegionId"] = client.RegionId
	request["LoadBalancerId"] = d.Get("load_balancer_id")
	request["ListenerPort"] = d.Get("frontend_port")
	if v, ok := d.GetOk("listener_protocol"); ok {
		request["ListenerProtocol"] = v
	}
	request["RuleList"] = ruleMapsStr

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Slb", "2014-05-15", action, nil, request, false)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"ServiceIsConfiguring", "BackendServer.configuring", "OperationFailed.ListenerStatusNotSupport"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_slb_rule", action, errs.AlibabaCloudSdkGoERROR)
	}

	var id string
	v, err := jsonpath.Get("$.Rules.Rule", response)
	if err != nil {
		return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, "alicloud_slb_rule", "$.Rules.Rule", response)
	}
	if ruleMaps, ok := v.([]interface{}); ok && len(ruleMaps) == 1 {
		if ruleId, ok := ruleMaps[0].(map[string]interface{})["RuleId"]; ok {
			id = ruleId.(string)
		}
	}
	if id == "" {
		return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, "alicloud_slb_rule", "RuleId", response)
	}

	d.SetId(id)
	return resourceRuleUpdate(d, meta)
}

func resourceRuleRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	slbService := NewService(client)
	object, err := slbService.DescribeSlbRule(d.Id())

	if err != nil {
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("name", object["RuleName"])
	d.Set("load_balancer_id", object["LoadBalancerId"])

	frontend_portVal, err := convert.FormatInt(object["ListenerPort"])
	if err != nil {
		return err
	}
	d.Set("frontend_port", frontend_portVal)
	d.Set("domain", object["Domain"])
	d.Set("url", object["Url"])
	d.Set("server_group_id", object["VServerGroupId"])
	d.Set("sticky_session", object["StickySession"])
	d.Set("sticky_session_type", object["StickySessionType"])
	d.Set("unhealthy_threshold", object["UnhealthyThreshold"])
	d.Set("healthy_threshold", object["HealthyThreshold"])
	d.Set("health_check_timeout", object["HealthCheckTimeout"])
	d.Set("health_check_connect_port", object["HealthCheckConnectPort"])
	d.Set("health_check_uri", object["HealthCheckURI"])
	d.Set("health_check", object["HealthCheck"])
	d.Set("health_check_http_code", object["HealthCheckHttpCode"])
	d.Set("health_check_interval", object["HealthCheckInterval"])
	d.Set("scheduler", object["Scheduler"])
	d.Set("listener_sync", object["ListenerSync"])
	d.Set("cookie_timeout", object["CookieTimeout"])
	d.Set("cookie", object["Cookie"])
	d.Set("health_check_domain", object["HealthCheckDomain"])

	policy := helper.DefaultReadPolicy().WithExtraCodes("SystemBusy", errs.Throttling)
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutRead))
	defer cancel()
	deadline, _ := opCtx.Deadline()
	for _, protocol := range []string{"http", "https"} {
		action := "DescribeRules"
		request := map[string]interface{}{
			"RegionId":         client.RegionId,
			"LoadBalancerId":   d.Get("load_balancer_id").(string),
			"ListenerPort":     frontend_portVal,
			"ListenerProtocol": protocol,
		}
		response, err := helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), policy, func() (map[string]interface{}, error) {
			return client.RpcGetWithContext(opCtx, "Slb", "2014-05-15", action, request, nil)
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_slb_rule", action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		rules := []interface{}{}
		if ruleContainer, ok := response["Rules"].(map[string]interface{}); ok {
			if value, exists := ruleContainer["Rule"]; exists && value != nil {
				var rulesOK bool
				rules, rulesOK = value.([]interface{})
				if !rulesOK {
					return fmt.Errorf("DescribeRules returned unexpected Rules.Rule type %T", value)
				}
			}
		}
		for _, item := range rules {
			rule, ok := item.(map[string]interface{})
			if ok && rule["RuleId"] == d.Id() {
				d.Set("listener_protocol", protocol)
				return nil
			}
		}
	}
	return fmt.Errorf("SLB Rule %s was not found on an HTTP or HTTPS listener of load balancer %s port %d", d.Id(), d.Get("load_balancer_id"), frontend_portVal)
}

func resourceRuleUpdate(d *schema.ResourceData, meta interface{}) error {
	if err := validateSlbRuleHealthCheckWrite(d); err != nil {
		return err
	}
	var response map[string]interface{}
	action := "SetRule"
	request := make(map[string]interface{})
	var err error

	update := false
	fullUpdate := false
	request["RuleId"] = d.Id()
	if listenerSync, ok := d.GetOk("listener_sync"); ok && fmt.Sprint(listenerSync) == string(OffFlag) {
		if stickySession := d.Get("sticky_session"); fmt.Sprint(stickySession) == string(OnFlag) {
			if _, ok := d.GetOk("sticky_session_type"); !ok {
				return errs.WrapError(errs.Error(`'sticky_session_type': required field is not set when the sticky_session is 'on'.`))
			}
		}
		if stickySessionType := d.Get("sticky_session_type"); stickySessionType == string(InsertStickySessionType) {
			if _, ok := d.GetOk("cookie_timeout"); !ok {
				return errs.WrapError(errs.Error(`'cookie_timeout': required field is not set when the sticky_session_type is 'insert'.`))
			}
		}
		if stickySessionType := d.Get("sticky_session_type"); stickySessionType == string(ServerStickySessionType) {
			if _, ok := d.GetOk("cookie"); !ok {
				return errs.WrapError(errs.Error(`'cookie': required field is not set when the sticky_session_type is 'server'.`))
			}
		}
	}
	if d.HasChange("server_group_id") {
		request["VServerGroupId"] = d.Get("server_group_id").(string)
		update = true
	}

	if d.HasChange("name") {
		request["RuleName"] = d.Get("name")
		update = true
	}

	fullUpdate = d.HasChange("listener_sync") || d.HasChange("scheduler") || d.HasChange("cookie") || d.HasChange("cookie_timeout") || d.HasChange("health_check") || d.HasChange("health_check_http_code") ||
		d.HasChange("health_check_interval") || d.HasChange("health_check_domain") || d.HasChange("health_check_uri") || d.HasChange("health_check_connect_port") || d.HasChange("health_check_timeout") ||
		d.HasChange("healthy_threshold") || d.HasChange("unhealthy_threshold") || d.HasChange("sticky_session") || d.HasChange("sticky_session_type")

	if fullUpdate {
		request["ListenerSync"] = d.Get("listener_sync")
		if listenerSync, ok := d.GetOk("listener_sync"); ok && fmt.Sprint(listenerSync) == string(OffFlag) {
			request["Scheduler"] = d.Get("scheduler")
			request["HealthCheck"] = d.Get("health_check")
			request["StickySession"] = d.Get("sticky_session")
			if fmt.Sprint(request["HealthCheck"]) == string(OnFlag) {
				request["HealthCheckTimeout"] = d.Get("health_check_timeout")
				request["HealthCheckURI"] = d.Get("health_check_uri")
				request["HealthyThreshold"] = d.Get("healthy_threshold")
				request["UnhealthyThreshold"] = d.Get("unhealthy_threshold")
				request["HealthCheckInterval"] = d.Get("health_check_interval")
				request["HealthCheckHttpCode"] = d.Get("health_check_http_code")
				if v, ok := d.GetOk("health_check_domain"); ok {
					request["HealthCheckDomain"] = v
				}
				if v, ok := d.GetOk("health_check_connect_port"); ok {
					request["HealthCheckConnectPort"] = v
				}
			}
			if request["StickySession"] == string(OnFlag) {
				request["StickySessionType"] = d.Get("sticky_session_type")
				if fmt.Sprint(request["StickySessionType"]) == string(InsertStickySessionType) {
					request["CookieTimeout"] = d.Get("cookie_timeout")
				}
				if fmt.Sprint(request["StickySessionType"]) == string(ServerStickySessionType) {
					request["Cookie"] = d.Get("cookie")
				}
			}
		}
	}
	if update || fullUpdate {
		client := meta.(*client.AliyunClient)
		request["RegionId"] = client.RegionId

		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Slb", "2014-05-15", action, nil, request, false)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"BackendServer.configuring", "OperationFailed.ListenerStatusNotSupport"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_slb_rule", action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return resourceRuleRead(d, meta)
}

func resourceRuleDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	slbService := NewService(client)

	if d.Get("delete_protection_validation").(bool) {
		lbId := d.Get("load_balancer_id").(string)
		lbInstance, err := slbService.DescribeSlbLoadBalancer(lbId)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil
			}
			return errs.WrapError(err)
		}
		if lbInstance["DeleteProtection"] == "on" {
			return errs.WrapError(fmt.Errorf("current rule's SLB Instance %s has enabled DeleteProtection. Please set delete_protection_validation to false to delete the rule", lbId))
		}
	}

	var response map[string]interface{}
	action := "DeleteRules"
	request := make(map[string]interface{})
	var err error

	request["RegionId"] = client.RegionId
	request["RuleIds"] = fmt.Sprintf("['%s']", d.Id())

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Slb", "2014-05-15", action, nil, request, false)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"OperationFailed.ListenerStatusNotSupport"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidRuleId.NotFound"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_slb_rule", action, errs.AlibabaCloudSdkGoERROR)
	}
	return errs.WrapError(slbService.WaitForSlbRule(d.Id(), Deleted, DefaultTimeoutMedium))

}
