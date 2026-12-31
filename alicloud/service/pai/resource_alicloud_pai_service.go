package pai

import (
	"context"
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
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/blues/jsonata-go"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAliCloudPaiService() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudPaiServiceCreate,
		Read:   resourceAliCloudPaiServiceRead,
		Update: resourceAliCloudPaiServiceUpdate,
		Delete: resourceAliCloudPaiServiceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, meta interface{}) error {
			if !d.NewValueKnown("service_config") {
				return d.SetNewComputed("service_config_labels_origin")
			}
			serviceConfig, _ := d.Get("service_config").(string)
			if paiServiceConfigHasLabels(serviceConfig) {
				return d.SetNew("service_config_labels_origin", paiServiceConfigLabelsOriginConfigured)
			}
			return d.SetNew("service_config_labels_origin", paiServiceConfigLabelsOriginDerived)
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(16 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"develop": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"region_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"service_config": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringIsJSON,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					origin, _ := d.Get("service_config_labels_origin").(string)
					if origin == paiServiceConfigLabelsOriginDerived && paiServiceConfigHasLabels(new) {
						return false
					}
					equal, _ := helper.CompareJsonTemplateAreEquivalent(old, new)
					if equal {
						return true
					}
					if origin != paiServiceConfigLabelsOriginDerived {
						return false
					}
					oldTags, _ := d.GetChange("tags")
					return paiServiceConfigEquivalentIgnoringTagLabels(old, new, paiServiceConfigTagsMap(oldTags))
				},
				StateFunc: func(v interface{}) string {
					jsonString, _ := validators.NormalizeJsonString(v)
					return jsonString
				},
			},
			"service_config_labels_origin": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"service_uid": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"status": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"tags": tags.TagsSchema(),
			"workspace_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
		},
	}
}

func resourceAliCloudPaiServiceCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := fmt.Sprintf("/api/v2/services")
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	body := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	request["body"] = convert.ConvertJsonStringToObject(d.Get("service_config"))
	if v, ok := d.GetOk("develop"); ok {
		query["Develop"] = helper.StringPointer(v.(string))
	}

	if v, ok := d.GetOk("tags"); ok {
		query["Labels"] = helper.StringPointer(convert.ConvertMapToJsonStringIgnoreError(v.(map[string]interface{})))
	}

	if v, ok := d.GetOk("workspace_id"); ok {
		query["WorkspaceId"] = helper.StringPointer(v.(string))
	}

	body = request["body"].(map[string]interface{})
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RoaPost("EAS", "2021-07-01", action, query, nil, body, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_pai_service", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["ServiceName"]))

	paiServiceV2 := PaiServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, paiServiceV2.PaiServiceStateRefreshFunc(d.Id(), "Status", []string{"Failed"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAliCloudPaiServiceUpdate(d, meta)
}

func resourceAliCloudPaiServiceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	paiServiceV2 := PaiServiceV2{client}

	objectRaw, err := paiServiceV2.DescribePaiService(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_pai_service DescribePaiService Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("create_time", objectRaw["CreateTime"])
	d.Set("region_id", objectRaw["Region"])
	d.Set("service_uid", objectRaw["ServiceUid"])
	d.Set("status", objectRaw["Status"])
	d.Set("workspace_id", objectRaw["WorkspaceId"])

	e := jsonata.MustCompile("$merge($map($.Labels, function($v, $k) {{$lookup($v, \"LabelKey\"): $lookup($v, \"LabelValue\")}}))")
	evaluation, _ := e.Eval(objectRaw)
	tagsMap := tags.TagsToMap(evaluation)
	d.Set("tags", tagsMap)
	e = jsonata.MustCompile("$.ServiceConfig")
	evaluation, _ = e.Eval(objectRaw)
	if remoteServiceConfig, ok := evaluation.(string); ok {
		origin, _ := d.Get("service_config_labels_origin").(string)
		if origin == "" {
			if paiServiceConfigHasLabels(remoteServiceConfig) {
				origin = paiServiceConfigLabelsOriginConfigured
			} else {
				origin = paiServiceConfigLabelsOriginDerived
			}
		}
		d.Set("service_config_labels_origin", origin)
	}
	d.Set("service_config", evaluation)

	return nil
}

const (
	paiServiceConfigLabelsOriginConfigured = "configured"
	paiServiceConfigLabelsOriginDerived    = "derived"
)

// EAS mirrors service tags into service_config.labels, so labels that mirror the resource tags,
// optionally alongside ignored system labels, can be server-derived.
func paiServiceConfigLabelsMatchTags(labels interface{}, tagsMap map[string]interface{}) bool {
	labelsMap, ok := labels.(map[string]interface{})
	if !ok {
		return false
	}
	for key, tagValue := range tagsMap {
		labelValue, exists := labelsMap[key]
		if !exists {
			return false
		}
		labelString, labelOK := labelValue.(string)
		tagString, tagOK := tagValue.(string)
		if !labelOK || !tagOK || labelString != tagString {
			return false
		}
	}
	for key, labelValue := range labelsMap {
		if _, exists := tagsMap[key]; exists {
			continue
		}
		if !tags.TagIgnored(key, labelValue) {
			return false
		}
	}
	return true
}

func paiServiceConfigTagsMap(value interface{}) map[string]interface{} {
	if tagsMap, ok := value.(map[string]interface{}); ok {
		return tagsMap
	}
	return map[string]interface{}{}
}

func paiServiceConfigHasLabels(serviceConfig string) bool {
	var parsed map[string]interface{}
	if json.Unmarshal([]byte(serviceConfig), &parsed) != nil {
		return false
	}
	labels, exists := parsed["labels"]
	if !exists || labels == nil {
		return false
	}
	switch value := labels.(type) {
	case map[string]interface{}:
		return len(value) > 0
	case []interface{}:
		return len(value) > 0
	default:
		return true
	}
}

func paiServiceConfigEquivalentIgnoringTagLabels(old, new string, tagsMap map[string]interface{}) bool {
	var oldConfig, newConfig map[string]interface{}
	if json.Unmarshal([]byte(old), &oldConfig) != nil || json.Unmarshal([]byte(new), &newConfig) != nil {
		return false
	}
	labels, exists := oldConfig["labels"]
	if !exists || !paiServiceConfigLabelsMatchTags(labels, tagsMap) {
		return false
	}
	delete(oldConfig, "labels")
	oldNormalized, err := json.Marshal(oldConfig)
	if err != nil {
		return false
	}
	equal, _ := helper.CompareJsonTemplateAreEquivalent(string(oldNormalized), new)
	return equal
}

func resourceAliCloudPaiServiceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	var body map[string]interface{}
	update := false

	if d.HasChange("status") {
		paiServiceV2 := PaiServiceV2{client}
		object, err := paiServiceV2.DescribePaiService(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}

		target := d.Get("status").(string)
		if object["Status"].(string) != target {
			if target == "Running" {
				ServiceName := d.Id()
				ClusterId := client.RegionId
				action := fmt.Sprintf("/api/v2/services/%s/%s/start", ClusterId, ServiceName)
				request = make(map[string]interface{})
				query = make(map[string]*string)
				body = make(map[string]interface{})
				request["ServiceName"] = d.Id()
				query["ClusterId"] = helper.StringPointer(client.RegionId)
				body = request
				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RoaPut("EAS", "2021-07-01", action, query, nil, body, true)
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
				paiServiceV2 := PaiServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, paiServiceV2.PaiServiceStateRefreshFunc(d.Id(), "Status", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
			if target == "Stopped" {
				ServiceName := d.Id()
				ClusterId := client.RegionId
				action := fmt.Sprintf("/api/v2/services/%s/%s/stop", ClusterId, ServiceName)
				request = make(map[string]interface{})
				query = make(map[string]*string)
				body = make(map[string]interface{})
				request["ServiceName"] = d.Id()
				query["ClusterId"] = helper.StringPointer(client.RegionId)
				body = request
				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RoaPut("EAS", "2021-07-01", action, query, nil, body, true)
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
				paiServiceV2 := PaiServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"Stopped"}, d.Timeout(schema.TimeoutUpdate), 30*time.Second, paiServiceV2.PaiServiceStateRefreshFunc(d.Id(), "Status", []string{"Failed"}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
		}
	}

	ServiceName := d.Id()
	ClusterId := client.RegionId
	action := fmt.Sprintf("/api/v2/services/%s/%s", ClusterId, ServiceName)
	var err error
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})
	request["ServiceName"] = d.Id()
	query["ClusterId"] = helper.StringPointer(client.RegionId)
	if !d.IsNewResource() && d.HasChange("service_config") {
		update = true
	}
	request["body"] = convert.ConvertJsonStringToObject(d.Get("service_config"))
	body = request["body"].(map[string]interface{})
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RoaPut("EAS", "2021-07-01", action, query, nil, body, true)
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
		paiServiceV2 := PaiServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, paiServiceV2.PaiServiceStateRefreshFunc(d.Id(), "Status", []string{"Failed"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChange("tags") {
		paiServiceV2 := PaiServiceV2{client}
		if err := paiServiceV2.SetResourceTags(d, "service"); err != nil {
			return errs.WrapError(err)
		}
	}
	if d.IsNewResource() || d.HasChange("service_config") {
		serviceConfig, _ := d.Get("service_config").(string)
		if paiServiceConfigHasLabels(serviceConfig) {
			d.Set("service_config_labels_origin", paiServiceConfigLabelsOriginConfigured)
		} else {
			d.Set("service_config_labels_origin", paiServiceConfigLabelsOriginDerived)
		}
	}
	return resourceAliCloudPaiServiceRead(d, meta)
}

func resourceAliCloudPaiServiceDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	ServiceName := d.Id()
	ClusterId := client.RegionId
	action := fmt.Sprintf("/api/v2/services/%s/%s", ClusterId, ServiceName)
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	var err error
	request = make(map[string]interface{})
	request["ServiceName"] = d.Id()
	query["ClusterId"] = helper.StringPointer(client.RegionId)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RoaDelete("EAS", "2021-07-01", action, query, nil, nil, true)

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
		if errs.IsExpectedErrors(err, []string{"InvalidService.NotFound"}) || errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	paiServiceV2 := PaiServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{}, d.Timeout(schema.TimeoutDelete), 5*time.Second, paiServiceV2.PaiServiceStateRefreshFunc(d.Id(), "$.ServiceName", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}
