// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package nlb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func ResourceListener() *schema.Resource {
	return &schema.Resource{
		Create: resourceListenerCreate,
		Read:   resourceListenerRead,
		Update: resourceListenerUpdate,
		Delete: resourceListenerDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Update: schema.DefaultTimeout(30 * time.Minute),
			Delete: schema.DefaultTimeout(30 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"alpn_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"alpn_policy": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"ca_certificate_ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Schema{
					Type:         schema.TypeString,
					ValidateFunc: validation.StringIsNotEmpty,
				},
			},
			"ca_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"certificate_ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Schema{
					Type:         schema.TypeString,
					ValidateFunc: validation.StringIsNotEmpty,
				},
			},
			"cps": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validators.IntBetween(0, 1000000),
			},
			"end_port": {
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validators.IntBetween(0, 65535),
			},
			"idle_timeout": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"listener_description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"listener_port": {
				Type:         schema.TypeInt,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validators.IntBetween(0, 65535),
			},
			"listener_protocol": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"TCP", "UDP", "TCPSSL"}, false),
			},
			"load_balancer_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"mss": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validators.IntBetween(0, 1500),
			},
			"proxy_protocol_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"proxy_protocol_config_private_link_eps_id_enabled": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"proxy_protocol_config_private_link_ep_id_enabled": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
						},
						"proxy_protocol_config_vpc_id_enabled": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"proxy_protocol_config_cn_id_enabled": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
						},
					},
				},
			},
			"proxy_protocol_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"region_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"sec_sensor_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"security_policy_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"server_group_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"start_port": {
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validators.IntBetween(0, 65535),
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Stopped", "Running"}, false),
			},
			"tags": tags.TagsSchema(),
		},
	}
}

func listenerProxyProtocolConfigValue(d *schema.ResourceData, field string) (interface{}, bool, bool) {
	path := "proxy_protocol_config.0." + field
	raw := d.GetRawConfig()
	if raw == cty.NilVal || !raw.IsKnown() || raw.IsNull() || !raw.Type().IsObjectType() || !raw.Type().HasAttribute("proxy_protocol_config") {
		return nil, false, false
	}
	blocks := raw.GetAttr("proxy_protocol_config")
	if !blocks.IsKnown() || blocks.IsNull() || blocks.LengthInt() == 0 {
		return nil, false, true
	}
	block := blocks.Index(cty.NumberIntVal(0))
	if !block.IsKnown() || block.IsNull() || !block.Type().IsObjectType() || !block.Type().HasAttribute(field) {
		return nil, false, true
	}
	value := block.GetAttr(field)
	if !value.IsKnown() || value.IsNull() {
		return nil, false, true
	}
	return d.Get(path), true, true
}

const listenerUpdateResultUnconfirmed = "UpdateResultUnconfirmed"

func nlbListenerStableTargetStatus(status string) string {
	if status == "Stopped" || status == "Stopping" {
		return "Stopped"
	}
	return "Running"
}

func nlbListenerUpdateNumber(value interface{}, allowString bool) (float64, bool) {
	switch v := value.(type) {
	case int, int32, int64, float32, float64, json.Number:
	case string:
		if !allowString || v == "" {
			return 0, false
		}
	default:
		return 0, false
	}
	number, err := convert.FormatFloat64(value)
	return number, err == nil
}

func nlbListenerUpdateStringSet(value interface{}) (map[string]int, bool) {
	result := make(map[string]int)
	switch values := value.(type) {
	case []string:
		for _, value := range values {
			result[value]++
		}
		return result, true
	case []interface{}:
		for _, value := range values {
			text, ok := value.(string)
			if !ok {
				return nil, false
			}
			result[text]++
		}
		return result, true
	default:
		return nil, false
	}
}

func nlbListenerUpdateValueMatches(key string, expected, actual interface{}) bool {
	expectedJSON, err := json.Marshal(expected)
	if err != nil {
		return false
	}
	actualJSON, err := json.Marshal(actual)
	if err == nil && string(expectedJSON) == string(actualJSON) {
		return true
	}
	if key == "CertificateIds" || key == "CaCertificateIds" {
		expectedSet, expectedOK := nlbListenerUpdateStringSet(expected)
		actualSet, actualOK := nlbListenerUpdateStringSet(actual)
		if expectedOK && actualOK {
			if len(expectedSet) != len(actualSet) {
				return false
			}
			for value, count := range expectedSet {
				if actualSet[value] != count {
					return false
				}
			}
			return true
		}
	}
	expectedNumber, expectedNumeric := nlbListenerUpdateNumber(expected, false)
	actualNumber, actualNumeric := nlbListenerUpdateNumber(actual, false)
	if expectedNumeric {
		actualNumber, actualNumeric = nlbListenerUpdateNumber(actual, true)
	} else if actualNumeric {
		expectedNumber, expectedNumeric = nlbListenerUpdateNumber(expected, true)
	}
	return expectedNumeric && actualNumeric && expectedNumber == actualNumber
}

func nlbListenerUpdateRequestMatches(object map[string]interface{}, request map[string]interface{}) (bool, error) {
	for key, expected := range request {
		switch key {
		case "ListenerId", "RegionId", "ClientToken":
			continue
		}
		if key == "ProxyProtocolV2Config" {
			var expectedConfig map[string]interface{}
			if err := json.Unmarshal([]byte(fmt.Sprint(expected)), &expectedConfig); err != nil {
				return false, err
			}
			actualConfig, ok := object[key].(map[string]interface{})
			if !ok {
				return false, nil
			}
			for configKey, expectedValue := range expectedConfig {
				actualValue, ok := actualConfig[configKey]
				if !ok || !nlbListenerUpdateValueMatches(configKey, expectedValue, actualValue) {
					return false, nil
				}
			}
			continue
		}
		actual, ok := object[key]
		if !ok || !nlbListenerUpdateValueMatches(key, expected, actual) {
			return false, nil
		}
	}
	return true, nil
}

func nlbListenerWriteRecoveryContext() (context.Context, context.CancelFunc) {
	// R5.7 permits one tightly scoped recovery read after an unknown write result; no new write is issued here.
	return context.WithTimeout(context.Background(), listenerWriteJoinGrace)
}

func nlbListenerUpdateStateRefreshFunc(ctx context.Context, s *Service, id string, request map[string]interface{}) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeNlbListenerWithContext(ctx, id)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		matches, err := nlbListenerUpdateRequestMatches(object, request)
		if err != nil {
			return object, "", err
		}
		if !matches {
			return object, listenerUpdateResultUnconfirmed, nil
		}
		return object, fmt.Sprint(object["ListenerStatus"]), nil
	}
}

var listenerWriteJoinGrace = 30 * time.Second

func nlbListenerWriteResultUnknown(ctx context.Context, err error) bool {
	return client.RpcWriteOutcomeUnknown(ctx, err)
}

// Bind retry decisions to the budget and bound late-result joins like helper.RetryRpcPost.
func retryNlbListenerWriteAndJoin(ctx context.Context, timeout time.Duration, policy helper.RetryPolicy, call func(context.Context) (map[string]interface{}, error)) (map[string]interface{}, error) {
	retryCtx, retryCancel := context.WithTimeout(ctx, timeout)
	defer retryCancel()
	var (
		mu      sync.Mutex
		done    chan struct{}
		outcome struct {
			resp map[string]interface{}
			err  error
		}
	)
	trackedCall := func() (map[string]interface{}, error) {
		attemptDone := make(chan struct{})
		mu.Lock()
		done = attemptDone
		mu.Unlock()
		if err := retryCtx.Err(); err != nil {
			mu.Lock()
			outcome.err = err
			close(attemptDone)
			mu.Unlock()
			return nil, err
		}
		resp, err := call(retryCtx)
		mu.Lock()
		outcome.resp, outcome.err = resp, err
		close(attemptDone)
		mu.Unlock()
		return resp, err
	}
	response, err := helper.RetryWithPolicy(retryCtx, timeout, policy, trackedCall)
	if err == nil || (!errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled)) {
		return response, err
	}
	mu.Lock()
	waitDone := done
	mu.Unlock()
	if waitDone == nil {
		return response, err
	}
	timer := time.NewTimer(listenerWriteJoinGrace)
	defer timer.Stop()
	select {
	case <-waitDone:
		mu.Lock()
		lateResp, lateErr := outcome.resp, outcome.err
		mu.Unlock()
		if lateErr == nil {
			return lateResp, nil
		}
	case <-timer.C:
	}
	return response, err
}

func resourceListenerCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateListener"
	listenerCreateRetryPolicy := helper.DefaultWritePolicy().WithExtraCodes("SystemBusy", "IncorrectStatus.loadbalancer", "Conflict.Lock")
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	request["ListenerProtocol"] = d.Get("listener_protocol")
	request["ListenerPort"] = d.Get("listener_port")
	if v, ok := d.GetOk("listener_description"); ok {
		request["ListenerDescription"] = v
	}
	request["LoadBalancerId"] = d.Get("load_balancer_id")
	request["ServerGroupId"] = d.Get("server_group_id")
	if v, ok := d.GetOkExists("idle_timeout"); ok && v.(int) > 0 {
		request["IdleTimeout"] = v
	}
	if v, ok := d.GetOk("security_policy_id"); ok {
		request["SecurityPolicyId"] = v
	}
	if v, ok := d.GetOk("certificate_ids"); ok {
		certificateIdsMapsArray := v.([]interface{})
		request["CertificateIds"] = certificateIdsMapsArray
	}

	if v, ok := d.GetOk("ca_certificate_ids"); ok {
		caCertificateIdsMapsArray := v.([]interface{})
		request["CaCertificateIds"] = caCertificateIdsMapsArray
	}

	if v, ok := d.GetOk("alpn_policy"); ok {
		request["AlpnPolicy"] = v
	}
	if v, ok := d.GetOkExists("proxy_protocol_enabled"); ok {
		request["ProxyProtocolEnabled"] = v
	}
	if v, ok := d.GetOkExists("sec_sensor_enabled"); ok {
		request["SecSensorEnabled"] = v
	}
	if v, ok := d.GetOkExists("alpn_enabled"); ok {
		request["AlpnEnabled"] = v
	}
	if v, ok := d.GetOkExists("ca_enabled"); ok {
		request["CaEnabled"] = v
	}
	if v, ok := d.GetOkExists("start_port"); ok {
		request["StartPort"] = v
	}
	if v, ok := d.GetOkExists("end_port"); ok {
		request["EndPort"] = v
	}
	if v, ok := d.GetOkExists("cps"); ok {
		request["Cps"] = v
	}
	if v, ok := d.GetOkExists("mss"); ok {
		request["Mss"] = v
	}
	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request = tags.ExpandTagsToMap(request, tagsMap)
	}

	objectDataLocalMap := make(map[string]interface{})

	if v := d.Get("proxy_protocol_config"); !helper.IsNil(v) {
		proxyProtocolConfigVpcIdEnabled, _ := jsonpath.Get("$[0].proxy_protocol_config_vpc_id_enabled", v)
		if proxyProtocolConfigVpcIdEnabled != nil && proxyProtocolConfigVpcIdEnabled != "" {
			objectDataLocalMap["Ppv2VpcIdEnabled"] = proxyProtocolConfigVpcIdEnabled
		}
		proxyProtocolConfigPrivateLinkEpIdEnabled, _ := jsonpath.Get("$[0].proxy_protocol_config_private_link_ep_id_enabled", v)
		if proxyProtocolConfigPrivateLinkEpIdEnabled != nil && proxyProtocolConfigPrivateLinkEpIdEnabled != "" {
			objectDataLocalMap["Ppv2PrivateLinkEpIdEnabled"] = proxyProtocolConfigPrivateLinkEpIdEnabled
		}
		proxyProtocolConfigPrivateLinkEpsIdEnabled, _ := jsonpath.Get("$[0].proxy_protocol_config_private_link_eps_id_enabled", v)
		if proxyProtocolConfigPrivateLinkEpsIdEnabled != nil && proxyProtocolConfigPrivateLinkEpsIdEnabled != "" {
			objectDataLocalMap["Ppv2PrivateLinkEpsIdEnabled"] = proxyProtocolConfigPrivateLinkEpsIdEnabled
		}
		cnIdValue, cnIdConfigured, rawAvailable := listenerProxyProtocolConfigValue(d, "proxy_protocol_config_cn_id_enabled")
		if !rawAvailable {
			cnIdValue, cnIdConfigured = d.GetOkExists("proxy_protocol_config.0.proxy_protocol_config_cn_id_enabled")
		}
		if cnIdConfigured {
			objectDataLocalMap["Ppv2CnIdEnabled"] = cnIdValue
		}

		objectDataLocalMapJson, err := json.Marshal(objectDataLocalMap)
		if err != nil {
			return errs.WrapError(err)
		}
		request["ProxyProtocolV2Config"] = string(objectDataLocalMapJson)
	}

	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutCreate))
	defer cancel()
	deadline, _ := opCtx.Deadline()
	nlbServiceV2 := NewService(client)
	response, err = retryNlbListenerWriteAndJoin(opCtx, client.GetRetryTimeout(time.Until(deadline)), listenerCreateRetryPolicy, func(callCtx context.Context) (map[string]interface{}, error) {
		if err := callCtx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPostWithContext(callCtx, "Nlb", "2022-04-30", action, query, request)
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if nlbListenerWriteResultUnknown(opCtx, err) {
			return errs.WrapErrorf(err, "CreateListener outcome is unknown after ClientToken %s; reconcile the NLB listener manually and import the confirmed ID before retrying", request["ClientToken"])
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_nlb_listener", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["ListenerId"]))

	stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, time.Until(deadline), 5*time.Second, nlbServiceV2.NlbListenerStateRefreshFuncWithContext(opCtx, d.Id(), "ListenerStatus", []string{}))
	_, err = stateConf.WaitForStateContext(opCtx)
	if err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceListenerUpdate(d, meta)
}

func resourceListenerRead(d *schema.ResourceData, meta interface{}) error {
	return resourceListenerReadWithContext(context.Background(), d, meta)
}

func resourceListenerReadWithContext(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	nlbServiceV2 := NewService(client)

	objectRaw, err := nlbServiceV2.DescribeNlbListenerWithContext(ctx, d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_nlb_listener DescribeNlbListener Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	if objectRaw["AlpnEnabled"] != nil {
		d.Set("alpn_enabled", objectRaw["AlpnEnabled"])
	}
	if objectRaw["AlpnPolicy"] != nil {
		d.Set("alpn_policy", objectRaw["AlpnPolicy"])
	}
	if objectRaw["CaEnabled"] != nil {
		d.Set("ca_enabled", objectRaw["CaEnabled"])
	}
	if objectRaw["Cps"] != nil {
		d.Set("cps", objectRaw["Cps"])
	}
	if objectRaw["EndPort"] != nil {
		end_portVal, err := convert.FormatInt(objectRaw["EndPort"])
		if err != nil {
			return err
		}
		d.Set("end_port", end_portVal)
	}
	if objectRaw["IdleTimeout"] != nil {
		d.Set("idle_timeout", objectRaw["IdleTimeout"])
	}
	if objectRaw["ListenerDescription"] != nil {
		d.Set("listener_description", objectRaw["ListenerDescription"])
	}
	if objectRaw["ListenerPort"] != nil {
		d.Set("listener_port", objectRaw["ListenerPort"])
	}
	if objectRaw["ListenerProtocol"] != nil {
		d.Set("listener_protocol", objectRaw["ListenerProtocol"])
	}
	if objectRaw["LoadBalancerId"] != nil {
		d.Set("load_balancer_id", objectRaw["LoadBalancerId"])
	}
	if objectRaw["Mss"] != nil {
		d.Set("mss", objectRaw["Mss"])
	}
	if objectRaw["ProxyProtocolEnabled"] != nil {
		d.Set("proxy_protocol_enabled", objectRaw["ProxyProtocolEnabled"])
	}
	if objectRaw["RegionId"] != nil {
		d.Set("region_id", objectRaw["RegionId"])
	}
	if objectRaw["SecSensorEnabled"] != nil {
		d.Set("sec_sensor_enabled", objectRaw["SecSensorEnabled"])
	}
	if objectRaw["SecurityPolicyId"] != nil {
		d.Set("security_policy_id", objectRaw["SecurityPolicyId"])
	}
	if objectRaw["ServerGroupId"] != nil {
		d.Set("server_group_id", objectRaw["ServerGroupId"])
	}
	if objectRaw["StartPort"] != nil {
		start_portVal, err := convert.FormatInt(objectRaw["StartPort"])
		if err != nil {
			return err
		}
		d.Set("start_port", start_portVal)
	}
	if objectRaw["ListenerStatus"] != nil {
		d.Set("status", objectRaw["ListenerStatus"])
	}

	caCertificateIds2Raw := make([]interface{}, 0)
	if objectRaw["CaCertificateIds"] != nil {
		caCertificateIds2Raw = objectRaw["CaCertificateIds"].([]interface{})
	}

	d.Set("ca_certificate_ids", caCertificateIds2Raw)
	certificateIds2Raw := make([]interface{}, 0)
	if objectRaw["CertificateIds"] != nil {
		certificateIds2Raw = objectRaw["CertificateIds"].([]interface{})
	}

	d.Set("certificate_ids", certificateIds2Raw)
	proxyProtocolConfigMaps := make([]map[string]interface{}, 0)
	proxyProtocolConfigMap := make(map[string]interface{})
	proxyProtocolV2Config2Raw := make(map[string]interface{})
	if objectRaw["ProxyProtocolV2Config"] != nil {
		proxyProtocolV2Config2Raw = objectRaw["ProxyProtocolV2Config"].(map[string]interface{})
	}
	if len(proxyProtocolV2Config2Raw) > 0 {
		proxyProtocolConfigMap["proxy_protocol_config_private_link_ep_id_enabled"] = proxyProtocolV2Config2Raw["Ppv2PrivateLinkEpIdEnabled"]
		proxyProtocolConfigMap["proxy_protocol_config_private_link_eps_id_enabled"] = proxyProtocolV2Config2Raw["Ppv2PrivateLinkEpsIdEnabled"]
		proxyProtocolConfigMap["proxy_protocol_config_vpc_id_enabled"] = proxyProtocolV2Config2Raw["Ppv2VpcIdEnabled"]
		if cnIdEnabled, ok := proxyProtocolV2Config2Raw["Ppv2CnIdEnabled"]; ok && cnIdEnabled != nil {
			proxyProtocolConfigMap["proxy_protocol_config_cn_id_enabled"] = cnIdEnabled
		} else if state := d.State(); state != nil {
			const cnIdAttribute = "proxy_protocol_config.0.proxy_protocol_config_cn_id_enabled"
			if _, ok := state.Attributes[cnIdAttribute]; ok {
				proxyProtocolConfigMap["proxy_protocol_config_cn_id_enabled"] = d.Get(cnIdAttribute)
			}
		}

		proxyProtocolConfigMaps = append(proxyProtocolConfigMaps, proxyProtocolConfigMap)
	}
	if objectRaw["ProxyProtocolV2Config"] != nil {
		if err := d.Set("proxy_protocol_config", proxyProtocolConfigMaps); err != nil {
			return err
		}
	}
	tagsMaps := objectRaw["Tags"]
	d.Set("tags", tags.TagsToMap(tagsMaps))

	return nil
}

func resourceListenerUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutUpdate))
	defer cancel()
	deadline, _ := opCtx.Deadline()
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false

	var currentObject map[string]interface{}
	if !d.IsNewResource() && d.HasChange("proxy_protocol_config") {
		object, err := NewService(client).DescribeNlbListenerWithContext(opCtx, d.Id())
		if err != nil {
			return errs.WrapError(err)
		}
		currentObject = object
	}

	if d.HasChange("status") {
		nlbServiceV2 := NewService(client)
		object, err := nlbServiceV2.DescribeNlbListenerWithContext(opCtx, d.Id())
		if err != nil {
			return errs.WrapError(err)
		}

		target := d.Get("status").(string)
		if object["ListenerStatus"].(string) != target {
			if target == "Running" {
				action := "StartListener"
				request = make(map[string]interface{})
				query = make(map[string]interface{})
				request["ListenerId"] = d.Id()
				request["RegionId"] = client.RegionId
				request["ClientToken"] = helper.BuildClientToken(action)
				response, err = retryNlbListenerWriteAndJoin(opCtx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultWritePolicy().WithExtraCodes("IncorrectStatus.listener"), func(callCtx context.Context) (map[string]interface{}, error) {
					if err := callCtx.Err(); err != nil {
						return nil, err
					}
					return client.RpcPostWithContext(callCtx, "Nlb", "2022-04-30", action, query, request)
				})
				logs.AddDebug(action, response, request)
				if err != nil {
					return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
				}
				nlbServiceV2 := NewService(client)
				stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, time.Until(deadline), 5*time.Second, nlbServiceV2.NlbListenerStateRefreshFuncWithContext(opCtx, d.Id(), "ListenerStatus", []string{}))
				if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
			if target == "Stopped" {
				action := "StopListener"
				request = make(map[string]interface{})
				query = make(map[string]interface{})
				request["ListenerId"] = d.Id()
				request["RegionId"] = client.RegionId
				request["ClientToken"] = helper.BuildClientToken(action)
				response, err = retryNlbListenerWriteAndJoin(opCtx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultWritePolicy().WithExtraCodes("SystemBusy", "IncorrectStatus.listener"), func(callCtx context.Context) (map[string]interface{}, error) {
					if err := callCtx.Err(); err != nil {
						return nil, err
					}
					return client.RpcPostWithContext(callCtx, "Nlb", "2022-04-30", action, query, request)
				})
				logs.AddDebug(action, response, request)
				if err != nil {
					return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
				}
				nlbServiceV2 := NewService(client)
				stateConf := helper.BuildStateConf([]string{}, []string{"Stopped"}, time.Until(deadline), 5*time.Second, nlbServiceV2.NlbListenerStateRefreshFuncWithContext(opCtx, d.Id(), "ListenerStatus", []string{}))
				if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
		}
	}

	action := "UpdateListenerAttribute"
	listenerUpdateAttributeRetryPolicy := helper.DefaultWritePolicy().WithExtraCodes("SystemBusy", "IncorrectStatus.listener")
	var err error
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ListenerId"] = d.Id()
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)
	if !d.IsNewResource() && d.HasChange("listener_description") {
		update = true
		request["ListenerDescription"] = d.Get("listener_description")
	}

	if !d.IsNewResource() && d.HasChange("server_group_id") {
		update = true
	}
	request["ServerGroupId"] = d.Get("server_group_id")
	if !d.IsNewResource() && d.HasChange("security_policy_id") {
		update = true
		request["SecurityPolicyId"] = d.Get("security_policy_id")
	}

	if !d.IsNewResource() && d.HasChange("certificate_ids") {
		update = true
		if v, ok := d.GetOk("certificate_ids"); ok || d.HasChange("certificate_ids") {
			certificateIdsMapsArray := v.([]interface{})
			request["CertificateIds"] = certificateIdsMapsArray
		}
	}

	if !d.IsNewResource() && d.HasChange("ca_certificate_ids") {
		update = true
		if v, ok := d.GetOk("ca_certificate_ids"); ok || d.HasChange("ca_certificate_ids") {
			caCertificateIdsMapsArray := v.([]interface{})
			request["CaCertificateIds"] = caCertificateIdsMapsArray
		}
	}

	if !d.IsNewResource() && d.HasChange("idle_timeout") {
		update = true
		request["IdleTimeout"] = d.Get("idle_timeout")
	}

	if !d.IsNewResource() && d.HasChange("alpn_policy") {
		update = true
		request["AlpnPolicy"] = d.Get("alpn_policy")
	}

	if !d.IsNewResource() && d.HasChange("ca_enabled") {
		update = true
		request["CaEnabled"] = d.Get("ca_enabled")
	}

	if !d.IsNewResource() && d.HasChange("proxy_protocol_enabled") {
		update = true
		request["ProxyProtocolEnabled"] = d.Get("proxy_protocol_enabled")
	}

	if !d.IsNewResource() && d.HasChange("sec_sensor_enabled") {
		update = true
		request["SecSensorEnabled"] = d.Get("sec_sensor_enabled")
	}

	if !d.IsNewResource() && d.HasChange("alpn_enabled") {
		update = true
		request["AlpnEnabled"] = d.Get("alpn_enabled")
	}

	if !d.IsNewResource() && d.HasChange("cps") {
		update = true
		request["Cps"] = d.Get("cps")
	}

	if !d.IsNewResource() && d.HasChange("mss") {
		update = true
		request["Mss"] = d.Get("mss")
	}

	if !d.IsNewResource() && d.HasChange("proxy_protocol_config") {
		update = true
		objectDataLocalMap := make(map[string]interface{})

		if v := d.Get("proxy_protocol_config"); v != nil {
			for field, apiKey := range map[string]string{
				"proxy_protocol_config_vpc_id_enabled":              "Ppv2VpcIdEnabled",
				"proxy_protocol_config_private_link_ep_id_enabled":  "Ppv2PrivateLinkEpIdEnabled",
				"proxy_protocol_config_private_link_eps_id_enabled": "Ppv2PrivateLinkEpsIdEnabled",
				"proxy_protocol_config_cn_id_enabled":               "Ppv2CnIdEnabled",
			} {
				path := "proxy_protocol_config.0." + field
				value, configured, rawAvailable := listenerProxyProtocolConfigValue(d, field)
				if rawAvailable {
					if configured {
						objectDataLocalMap[apiKey] = value
					} else if d.HasChange(path) && field != "proxy_protocol_config_private_link_ep_id_enabled" && field != "proxy_protocol_config_cn_id_enabled" {
						objectDataLocalMap[apiKey] = d.Get(path)
					}
					continue
				}
				if field == "proxy_protocol_config_cn_id_enabled" {
					continue
				}
				value, _ = jsonpath.Get("$[0]."+field, v)
				if value != nil && d.HasChange(path) {
					objectDataLocalMap[apiKey] = value
				}
			}

			if len(objectDataLocalMap) > 0 {
				if currentConfig, ok := currentObject["ProxyProtocolV2Config"].(map[string]interface{}); ok {
					for key, value := range currentConfig {
						if _, configured := objectDataLocalMap[key]; !configured {
							objectDataLocalMap[key] = value
						}
					}
				}
				if !d.HasChange("proxy_protocol_enabled") {
					if currentParent, ok := currentObject["ProxyProtocolEnabled"]; ok {
						request["ProxyProtocolEnabled"] = currentParent
					}
				}
				objectDataLocalMapJson, err := json.Marshal(objectDataLocalMap)
				if err != nil {
					return errs.WrapError(err)
				}
				request["ProxyProtocolV2Config"] = string(objectDataLocalMapJson)
			}
		}
	}

	if update {
		response, err = retryNlbListenerWriteAndJoin(opCtx, client.GetRetryTimeout(time.Until(deadline)), listenerUpdateAttributeRetryPolicy, func(callCtx context.Context) (map[string]interface{}, error) {
			if err := callCtx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPostWithContext(callCtx, "Nlb", "2022-04-30", action, query, request)
		})
		logs.AddDebug(action, response, request)
		jobNotFound := false
		if err != nil {
			if nlbListenerWriteResultUnknown(opCtx, err) {
				recoveryCtx, recoveryCancel := nlbListenerWriteRecoveryContext()
				defer recoveryCancel()
				nlbServiceV2 := NewService(client)
				object, recoveryErr := nlbServiceV2.DescribeNlbListenerWithContext(recoveryCtx, d.Id())
				if recoveryErr == nil {
					matches, matchErr := nlbListenerUpdateRequestMatches(object, request)
					if matchErr != nil {
						return errs.WrapErrorf(matchErr, "UpdateListenerAttribute result reconciliation failed for %s", d.Id())
					}
					if matches {
						response = object
						jobNotFound = true
						err = nil
					}
				} else {
					log.Printf("[WARN] UpdateListenerAttribute result reconciliation for %s failed: %v", d.Id(), recoveryErr)
				}
			}
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}
		nlbServiceV2 := NewService(client)
		if jobId := fmt.Sprint(response["JobId"]); jobId != "" && jobId != "<nil>" {
			jobWaitTimeout := time.Until(deadline)
			jobConf := helper.BuildStateConf([]string{}, []string{"Succeeded"}, jobWaitTimeout, 5*time.Second, nlbServiceV2.NlbListenerJobStatusRefreshFunc(opCtx, jobWaitTimeout, response))
			jobDetail, jobErr := jobConf.WaitForStateContext(opCtx)
			if jobErr != nil {
				if !errs.IsExpectedErrors(jobErr, []string{"ResourceNotFound.JobId"}) {
					return errs.WrapErrorf(jobErr, errs.IdMsg, d.Id(), jobDetail)
				}
				jobNotFound = true
				log.Printf("[WARN] GetJobStatus returned ResourceNotFound.JobId for listener %s; verifying the listener status and requested attributes instead", d.Id())
			}
		}
		targetStatus := nlbListenerStableTargetStatus(fmt.Sprint(d.Get("status")))
		waitTimeout := time.Until(deadline)
		refresh := nlbServiceV2.NlbListenerStateRefreshFuncWithContext(opCtx, d.Id(), "ListenerStatus", []string{})
		if jobNotFound {
			refresh = nlbListenerUpdateStateRefreshFunc(opCtx, nlbServiceV2, d.Id(), request)
		}
		stateConf := helper.BuildStateConf([]string{}, []string{targetStatus}, waitTimeout, 15*time.Second, refresh)
		_, err = stateConf.WaitForStateContext(opCtx)
		if err != nil {
			if jobNotFound {
				return errs.WrapErrorf(err, "Resource alicloud_nlb_listener %s update result was not confirmed", d.Id())
			}
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChange("tags") {
		nlbServiceV2 := NewService(client)
		if err := nlbServiceV2.SetResourceTagsWithContext(opCtx, d, "listener"); err != nil {
			return errs.WrapError(err)
		}
	}
	return resourceListenerReadWithContext(opCtx, d, meta)
}

func resourceListenerDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	action := "DeleteListener"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["ListenerId"] = d.Id()
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Nlb", "2022-04-30", action, query, request, true)
		request["ClientToken"] = helper.BuildClientToken(action)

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

	nlbServiceV2 := NewService(client)
	stateConf := helper.BuildStateConf([]string{}, []string{"Succeeded"}, d.Timeout(schema.TimeoutDelete), 30*time.Second, nlbServiceV2.DescribeAsyncNlbListenerStateRefreshFunc(d, response, "$.Status", []string{}))
	if jobDetail, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id(), jobDetail)
	}

	return nil
}
