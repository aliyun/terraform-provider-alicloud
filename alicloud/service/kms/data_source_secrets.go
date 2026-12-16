package kms

import (
	"fmt"
	"regexp"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func dataSourceAlicloudKmsSecrets() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlicloudKmsSecretsRead,
		Schema: map[string]*schema.Schema{
			"fetch_tags": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"dkms_instance_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"filters": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"secret_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Generic", "Rds", "Redis", "RAMCredentials", "ECS", "PolarDB"}, false),
			},
			"name_regex": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringIsValidRegExp,
			},
			"names": {
				Type:     schema.TypeList,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
			},
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
			},
			"tags": tags.TagsSchema(),
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"secrets": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"arn": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"description": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"encryption_key_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"planned_delete_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"secret_data": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"secret_data_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"secret_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"secret_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"tags": {
							Type:     schema.TypeMap,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"version_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"version_stages": {
							Type:     schema.TypeList,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
					},
				},
			},
			"enable_details": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
		},
	}
}

func dataSourceAlicloudKmsSecretsRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)

	action := "ListSecrets"
	request := make(map[string]interface{})
	tagsMap := make(map[string]interface{})
	if v, ok := d.GetOk("tags"); ok && len(v.(map[string]interface{})) > 0 {
		tagsMap = v.(map[string]interface{})
		request["FetchTags"] = true
	}
	if v, ok := d.GetOkExists("fetch_tags"); ok {
		request["FetchTags"] = v
	}
	namedFilters := make([]kmsListFilter, 0)
	if v, ok := d.GetOk("dkms_instance_id"); ok {
		namedFilters = append(namedFilters, kmsListFilter{
			Key:    "DKMSInstanceId",
			Values: []string{v.(string)},
		})
	}
	if v, ok := d.GetOk("secret_type"); ok {
		namedFilters = append(namedFilters, kmsListFilter{
			Key:    "SecretType",
			Values: []string{v.(string)},
		})
	}
	rawFilters := ""
	if v, ok := d.GetOk("filters"); ok {
		rawFilters = v.(string)
	}
	filters, err := buildKmsListFilters(rawFilters, namedFilters)
	if err != nil {
		return errs.WrapError(err)
	}
	if filters != "" {
		request["Filters"] = filters
	}
	request["PageSize"] = helper.PageSizeLarge
	request["PageNumber"] = 1
	var objects []map[string]interface{}
	var secretNameRegex *regexp.Regexp
	if v, ok := d.GetOk("name_regex"); ok {
		r, err := regexp.Compile(v.(string))
		if err != nil {
			return errs.WrapError(err)
		}
		secretNameRegex = r
	}

	idsMap := make(map[string]string)
	if v, ok := d.GetOk("ids"); ok {
		for _, vv := range v.([]interface{}) {
			if vv == nil {
				continue
			}
			idsMap[vv.(string)] = vv.(string)
		}
	}

	var response map[string]interface{}
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("Kms", "2016-01-20", action, nil, request, true)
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
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_kms_secrets", action, errs.AlibabaCloudSdkGoERROR)
		}
		resp, err := jsonpath.Get("$.SecretList.Secret", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.SecretList.Secret", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			if secretNameRegex != nil {
				if !secretNameRegex.MatchString(fmt.Sprint(item["SecretName"])) {
					continue
				}
			}
			if len(idsMap) > 0 {
				if _, ok := idsMap[fmt.Sprint(item["SecretName"])]; !ok {
					continue
				}
			}
			if len(tagsMap) > 0 && item["Tags"] != nil && len(item["Tags"].(map[string]interface{})) > 0 {
				if len(item["Tags"].(map[string]interface{})["Tag"].([]interface{})) != len(tagsMap) {
					continue
				}
				match := true
				for _, tag := range item["Tags"].(map[string]interface{})["Tag"].([]interface{}) {
					if v, ok := tagsMap[tag.(map[string]interface{})["TagKey"].(string)]; !ok || v.(string) != tag.(map[string]interface{})["TagValue"].(string) {
						match = false
						break
					}
				}
				if !match {
					continue
				}
			}
			objects = append(objects, item)
		}
		if len(result) < helper.PageSizeLarge {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}
	ids := make([]string, 0)
	names := make([]interface{}, 0)
	s := make([]map[string]interface{}, 0)
	for _, object := range objects {
		mapping := map[string]interface{}{
			"planned_delete_time": object["PlannedDeleteTime"],
			"id":                  fmt.Sprint(object["SecretName"]),
			"secret_name":         fmt.Sprint(object["SecretName"]),
			"secret_type":         object["SecretType"],
		}

		tagsMap := make(map[string]interface{})
		t, _ := jsonpath.Get("$.Tags.Tag", object)
		if t != nil {
			for _, t := range t.([]interface{}) {
				key := t.(map[string]interface{})["TagKey"].(string)
				value := t.(map[string]interface{})["TagValue"].(string)
				if !tags.IgnoredTags(key, value) {
					tagsMap[key] = value
				}
			}
		}
		mapping["tags"] = tagsMap
		if detailedEnabled := d.Get("enable_details"); !detailedEnabled.(bool) {
			ids = append(ids, fmt.Sprint(object["SecretName"]))
			names = append(names, object["SecretName"])
			s = append(s, mapping)
			continue
		}

		kmsService := KmsService{client}
		id := fmt.Sprint(object["SecretName"])
		getResp, err := kmsService.DescribeKmsSecret(id)
		if err != nil {
			return errs.WrapError(err)
		}
		mapping["arn"] = getResp["Arn"]
		mapping["description"] = getResp["Description"]
		mapping["encryption_key_id"] = getResp["EncryptionKeyId"]
		getResp1, err := kmsService.GetSecretValue(id)
		if err != nil {
			return errs.WrapError(err)
		}
		mapping["secret_data"] = getResp1["SecretData"]
		mapping["secret_data_type"] = getResp1["SecretDataType"]
		mapping["version_id"] = getResp1["VersionId"]
		mapping["version_stages"] = getResp1["VersionStages"].(map[string]interface{})["VersionStage"]

		ids = append(ids, fmt.Sprint(object["SecretName"]))
		names = append(names, object["SecretName"])
		s = append(s, mapping)
	}

	d.SetId(helper.DataResourceIdHash(ids))
	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("names", names); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("secrets", s); err != nil {
		return errs.WrapError(err)
	}
	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), s)
	}

	return nil
}
