package cloudmonitorservice

import (
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudCmsIntegrationPolicy() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudCmsIntegrationPolicyCreate,
		Read:   resourceAliCloudCmsIntegrationPolicyRead,
		Update: resourceAliCloudCmsIntegrationPolicyUpdate,
		Delete: resourceAliCloudCmsIntegrationPolicyDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"entity_group": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"entity_user_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"cluster_id": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"cluster_entity_type": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"cluster_namespace": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"disable_policy_share": {
							Type:     schema.TypeBool,
							Optional: true,
							ForceNew: true,
						},
					},
				},
			},
			"force": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"integration_policy_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"policy_type": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"region_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"workspace": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
		},
	}
}

func resourceAliCloudCmsIntegrationPolicyCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := fmt.Sprintf("/integration-policies")
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	body := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	entityGroup := make(map[string]interface{})

	if v := d.Get("entity_group"); !helper.IsNil(v) {
		clusterEntityType1, _ := jsonpath.Get("$[0].cluster_entity_type", v)
		if clusterEntityType1 != nil && clusterEntityType1 != "" {
			entityGroup["clusterEntityType"] = clusterEntityType1
		}
		clusterId1, _ := jsonpath.Get("$[0].cluster_id", v)
		if clusterId1 != nil && clusterId1 != "" {
			entityGroup["clusterId"] = clusterId1
		}
		clusterNamespace1, _ := jsonpath.Get("$[0].cluster_namespace", v)
		if clusterNamespace1 != nil && clusterNamespace1 != "" {
			entityGroup["clusterNamespace"] = clusterNamespace1
		}
		disablePolicyShare1, _ := jsonpath.Get("$[0].disable_policy_share", v)
		if disablePolicyShare1 != nil && disablePolicyShare1 != "" {
			entityGroup["disablePolicyShare"] = disablePolicyShare1
		}
		entityUserId1, _ := jsonpath.Get("$[0].entity_user_id", v)
		if entityUserId1 != nil && entityUserId1 != "" {
			entityGroup["entityUserId"] = entityUserId1
		}

		request["entityGroup"] = entityGroup
	}

	request["policyType"] = d.Get("policy_type")
	request["policyName"] = d.Get("integration_policy_name")
	request["workspace"] = d.Get("workspace")
	body = request
	wait := helper.IncrementalWait(3*time.Second, 0*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RoaPost("Cms", "2024-03-30", action, query, nil, body, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_cms_integration_policy", action, errs.AlibabaCloudSdkGoERROR)
	}

	id, _ := jsonpath.Get("$.policy.policyId", response)
	d.SetId(fmt.Sprint(id))

	return resourceAliCloudCmsIntegrationPolicyRead(d, meta)
}

func resourceAliCloudCmsIntegrationPolicyRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	cmsServiceV2 := CmsServiceV2{client}

	objectRaw, err := cmsServiceV2.DescribeCmsIntegrationPolicy(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_cms_integration_policy DescribeCmsIntegrationPolicy Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	policyRawObj, _ := jsonpath.Get("$.policy", objectRaw)
	policyRaw := make(map[string]interface{})
	if policyRawObj != nil {
		policyRaw = policyRawObj.(map[string]interface{})
	}
	d.Set("integration_policy_name", policyRaw["policyName"])
	d.Set("policy_type", policyRaw["policyType"])
	d.Set("region_id", policyRaw["regionId"])
	d.Set("workspace", policyRaw["workspace"])

	entityGroupMaps := make([]map[string]interface{}, 0)
	entityGroupMap := make(map[string]interface{})
	bindResourceRawObj, _ := jsonpath.Get("$.policy.bindResource", objectRaw)
	bindResourceRaw := make(map[string]interface{})
	if bindResourceRawObj != nil {
		bindResourceRaw = bindResourceRawObj.(map[string]interface{})
	}
	if len(bindResourceRaw) > 0 {
		entityGroupMap["cluster_entity_type"] = bindResourceRaw["clusterType"]
		entityGroupMap["cluster_id"] = bindResourceRaw["clusterId"]
		entityGroupMap["entity_user_id"] = bindResourceRaw["entityUserId"]

		if v, ok := d.GetOk("entity_group.0.disable_policy_share"); ok {
			entityGroupMap["disable_policy_share"] = v
		}

		if v, ok := d.GetOk("entity_group.0.cluster_namespace"); ok {
			entityGroupMap["cluster_namespace"] = v
		}

		if fmt.Sprint(policyRaw["policyType"]) == "CS" {
			if entityGroup, ok := policyRaw["entityGroup"]; ok {
				entityGroupArg := entityGroup.(map[string]interface{})

				if entityRules, ok := entityGroupArg["entityRules"]; ok {
					entityRulesArg := entityRules.(map[string]interface{})

					if entityTypes, ok := entityRulesArg["entityTypes"]; ok {
						if len(convert.ConvertToInterfaceArray(entityTypes)) > 0 {
							entityGroupMap["cluster_entity_type"] = convert.ConvertToInterfaceArray(entityTypes)[0]
						}
					}
				}
			}
		}

		entityGroupMaps = append(entityGroupMaps, entityGroupMap)
	}

	if err := d.Set("entity_group", entityGroupMaps); err != nil {
		return err
	}

	return nil
}

func resourceAliCloudCmsIntegrationPolicyUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	var body map[string]interface{}
	update := false

	var err error
	integrationPolicyId := d.Id()
	action := fmt.Sprintf("/integration-policies/%s", integrationPolicyId)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})

	if d.HasChange("integration_policy_name") {
		update = true
	}
	request["policyName"] = d.Get("integration_policy_name")
	body = request
	if update {
		wait := helper.IncrementalWait(3*time.Second, 0*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RoaPut("Cms", "2024-03-30", action, query, nil, body, true)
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

	return resourceAliCloudCmsIntegrationPolicyRead(d, meta)
}

func resourceAliCloudCmsIntegrationPolicyDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	policyId := d.Id()
	action := fmt.Sprintf("/integration-policies/%s", policyId)
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	var err error
	request = make(map[string]interface{})

	if v, ok := d.GetOkExists("force"); ok {
		query["force"] = helper.StringPointer(strconv.FormatBool(v.(bool)))
	}

	wait := helper.IncrementalWait(3*time.Second, 0*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RoaDelete("Cms", "2024-03-30", action, query, nil, nil, true)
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
		if errs.IsExpectedErrors(err, []string{"404", "15007"}) || errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	cmsServiceV2 := CmsServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{""}, d.Timeout(schema.TimeoutDelete), 5*time.Second, cmsServiceV2.CmsIntegrationPolicyStateRefreshFunc(d.Id(), "$.policy.policyId", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}
