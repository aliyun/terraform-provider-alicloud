// Package apig. This file is generated automatically. Please do not modify it manually, thank you!
package apig

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func ResourceSource() *schema.Resource {
	return &schema.Resource{
		Create: resourceSourceCreate,
		Read:   resourceSourceRead,
		Update: resourceSourceUpdate,
		Delete: resourceSourceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, meta interface{}) error {
			return validateSourceAuthorizeSecurityGroupRulesRawConfig(diff.GetRawConfig())
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(6 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"association_reason": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"association_status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"create_time": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"gateway_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"k8s_source_info": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"cluster_id": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"authorize_security_group_rules": {
							Type:     schema.TypeSet,
							Optional: true,
							ForceNew: true,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"security_group_id": {
										Type:         schema.TypeString,
										Optional:     true,
										ForceNew:     true,
										ValidateFunc: validation.StringIsNotEmpty,
									},
									"port_ranges": {
										Type:     schema.TypeSet,
										Optional: true,
										ForceNew: true,
										MinItems: 1,
										Elem:     &schema.Schema{Type: schema.TypeString, ValidateFunc: validation.StringIsNotEmpty},
									},
									"description": {
										Type:         schema.TypeString,
										Optional:     true,
										ForceNew:     true,
										ValidateFunc: validation.StringIsNotEmpty,
									},
								},
							},
						},
					},
				},
			},
			"nacos_source_info": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"address": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"instance_id": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"cluster_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"source_name": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"type": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"update_time": {
				Type:     schema.TypeInt,
				Computed: true,
			},
		},
	}
}

func validateSourceAuthorizeSecurityGroupRulesRawConfig(rawConfig cty.Value) error {
	if rawConfig == cty.NilVal || rawConfig.IsNull() || !rawConfig.IsKnown() {
		return nil
	}
	k8sSourceInfo := rawConfig.GetAttr("k8s_source_info")
	if k8sSourceInfo.IsNull() || !k8sSourceInfo.IsKnown() {
		return nil
	}
	for iterator := k8sSourceInfo.ElementIterator(); iterator.Next(); {
		_, sourceInfo := iterator.Element()
		if sourceInfo.IsNull() || !sourceInfo.IsKnown() {
			continue
		}
		rules := sourceInfo.GetAttr("authorize_security_group_rules")
		if rules.IsNull() || !rules.IsKnown() {
			continue
		}
		for ruleIterator := rules.ElementIterator(); ruleIterator.Next(); {
			_, rule := ruleIterator.Element()
			if rule.IsNull() {
				return fmt.Errorf("k8s_source_info.authorize_security_group_rules must not contain an empty rule")
			}
			if !rule.IsKnown() {
				continue
			}
			empty := true
			for _, attribute := range []string{"security_group_id", "port_ranges", "description"} {
				value := rule.GetAttr(attribute)
				if !value.IsKnown() {
					empty = false
					break
				}
				if value.IsNull() {
					continue
				}
				if value.Type() == cty.String && value.AsString() != "" || value.Type() != cty.String && value.LengthInt() > 0 {
					empty = false
					break
				}
			}
			if empty {
				return fmt.Errorf("k8s_source_info.authorize_security_group_rules must not contain an empty rule")
			}
		}
	}
	return nil
}

func resourceSourceCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := fmt.Sprintf("/v1/sources")
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	body := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	if v, ok := d.GetOk("resource_group_id"); ok {
		request["resourceGroupId"] = v
	}
	request["gatewayId"] = d.Get("gateway_id")
	request["type"] = d.Get("type")
	k8sSourceConfig := make(map[string]interface{})

	if v := d.Get("k8s_source_info"); !helper.IsNil(v) {
		clusterId1, _ := jsonpath.Get("$[0].cluster_id", v)
		if clusterId1 != nil && clusterId1 != "" {
			k8sSourceConfig["clusterId"] = clusterId1
		}
		if v, ok := d.GetOk("k8s_source_info.0.authorize_security_group_rules"); ok {
			authorizeSecurityGroupRules := make([]map[string]interface{}, 0)
			for _, item := range v.(*schema.Set).List() {
				if item == nil {
					return fmt.Errorf("k8s_source_info.authorize_security_group_rules must not contain an empty rule")
				}
				rule := item.(map[string]interface{})
				if rule["security_group_id"].(string) == "" && rule["description"].(string) == "" && len(rule["port_ranges"].(*schema.Set).List()) == 0 {
					return fmt.Errorf("k8s_source_info.authorize_security_group_rules must not contain an empty rule")
				}
				ruleRequest := make(map[string]interface{})
				if securityGroupId := rule["security_group_id"].(string); securityGroupId != "" {
					ruleRequest["securityGroupId"] = securityGroupId
				}
				if portRanges := convert.ExpandStringList(rule["port_ranges"].(*schema.Set).List()); len(portRanges) > 0 {
					ruleRequest["portRanges"] = portRanges
				}
				if description := rule["description"].(string); description != "" {
					ruleRequest["description"] = description
				}
				authorizeSecurityGroupRules = append(authorizeSecurityGroupRules, ruleRequest)
			}
			k8sSourceConfig["authorizeSecurityGroupRules"] = authorizeSecurityGroupRules
		}
		if len(k8sSourceConfig) > 0 {
			request["k8sSourceConfig"] = k8sSourceConfig
		}
	}

	nacosSourceConfig := make(map[string]interface{})

	if v := d.Get("nacos_source_info"); !helper.IsNil(v) {
		instanceId1, _ := jsonpath.Get("$[0].instance_id", v)
		if instanceId1 != nil && instanceId1 != "" {
			nacosSourceConfig["instanceId"] = instanceId1
		}
		if len(nacosSourceConfig) > 0 {
			request["nacosSourceConfig"] = nacosSourceConfig
		}
	}

	body = request
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RoaPost("APIG", "2024-03-27", action, query, nil, body, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_apig_source", action, errs.AlibabaCloudSdkGoERROR)
	}

	id, _ := jsonpath.Get("$.data.sourceId", response)
	d.SetId(fmt.Sprint(id))

	return resourceSourceRead(d, meta)
}

func resourceSourceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	apigServiceV2 := NewService(client)

	objectRaw, err := apigServiceV2.DescribeApigSource(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_apig_source DescribeApigSource Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("association_reason", objectRaw["associationReason"])
	d.Set("association_status", objectRaw["associationStatus"])
	d.Set("create_time", objectRaw["createTimestamp"])
	d.Set("gateway_id", objectRaw["gatewayId"])
	d.Set("resource_group_id", objectRaw["resourceGroupId"])
	d.Set("source_name", objectRaw["name"])
	d.Set("type", objectRaw["type"])
	d.Set("update_time", objectRaw["updateTimestamp"])

	k8SSourceInfoMaps := make([]map[string]interface{}, 0)
	k8SSourceInfoMap := make(map[string]interface{})
	k8SSourceInfoRaw := make(map[string]interface{})
	if objectRaw["k8SSourceInfo"] != nil {
		k8SSourceInfoRaw = objectRaw["k8SSourceInfo"].(map[string]interface{})
	}
	if len(k8SSourceInfoRaw) > 0 {
		k8SSourceInfoMap["cluster_id"] = k8SSourceInfoRaw["clusterId"]
		if v, ok := d.GetOk("k8s_source_info.0.authorize_security_group_rules"); ok {
			k8SSourceInfoMap["authorize_security_group_rules"] = v
		}

		k8SSourceInfoMaps = append(k8SSourceInfoMaps, k8SSourceInfoMap)
	}
	if err := d.Set("k8s_source_info", k8SSourceInfoMaps); err != nil {
		return err
	}
	nacosSourceInfoMaps := make([]map[string]interface{}, 0)
	nacosSourceInfoMap := make(map[string]interface{})
	nacosSourceInfoRaw := make(map[string]interface{})
	if objectRaw["nacosSourceInfo"] != nil {
		nacosSourceInfoRaw = objectRaw["nacosSourceInfo"].(map[string]interface{})
	}
	if len(nacosSourceInfoRaw) > 0 {
		nacosSourceInfoMap["address"] = nacosSourceInfoRaw["address"]
		nacosSourceInfoMap["cluster_id"] = nacosSourceInfoRaw["clusterId"]
		nacosSourceInfoMap["instance_id"] = nacosSourceInfoRaw["instanceId"]

		nacosSourceInfoMaps = append(nacosSourceInfoMaps, nacosSourceInfoMap)
	}
	if err := d.Set("nacos_source_info", nacosSourceInfoMaps); err != nil {
		return err
	}

	return nil
}

func resourceSourceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	var body map[string]interface{}
	update := false

	var err error
	action := fmt.Sprintf("/move-resource-group")
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})
	query["ResourceId"] = helper.StringPointer(d.Id())
	query["RegionId"] = helper.StringPointer(client.RegionId)
	if d.HasChange("resource_group_id") {
		update = true
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		query["ResourceGroupId"] = helper.StringPointer(v.(string))
	}

	query["ResourceType"] = helper.StringPointer("Source")
	query["Service"] = helper.StringPointer("APIG")
	body = request
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RoaPost("APIG", "2024-03-27", action, query, nil, body, true)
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
		apigServiceV2 := NewService(client)
		stateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(d.Get("resource_group_id"))}, d.Timeout(schema.TimeoutUpdate), 35*time.Second, apigServiceV2.ApigSourceStateRefreshFunc(d.Id(), "resourceGroupId", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	return resourceSourceRead(d, meta)
}

func resourceSourceDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	sourceId := d.Id()
	action := fmt.Sprintf("/v1/sources/%s", sourceId)
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	var err error
	request = make(map[string]interface{})

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RoaDelete("APIG", "2024-03-27", action, query, nil, nil, true)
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
