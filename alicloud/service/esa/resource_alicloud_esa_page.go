// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package esa

import (
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAliCloudEsaPage() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudEsaPageCreate,
		Read:   resourceAliCloudEsaPageRead,
		Update: resourceAliCloudEsaPageUpdate,
		Delete: resourceAliCloudEsaPageDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"content": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"content_type": {
				Type:     schema.TypeString,
				Required: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"page_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"site_ids": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Schema{
					Type:         schema.TypeString,
					ValidateFunc: validation.StringMatch(regexp.MustCompile(`^[1-9][0-9]*$`), "site_ids must contain canonical positive decimal site IDs"),
				},
			},
		},
	}
}

func resourceAliCloudEsaPageCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreatePage"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["RegionId"] = client.RegionId

	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}
	request["Name"] = d.Get("page_name")
	request["ContentType"] = d.Get("content_type")
	if v, ok := d.GetOk("content"); ok {
		request["Content"] = v
	}
	if v, ok := d.GetOk("site_ids"); ok {
		siteIds, err := expandEsaPageSiteIds(v.([]interface{}))
		if err != nil {
			return errs.WrapError(err)
		}
		siteIdsJson, err := json.Marshal(siteIds)
		if err != nil {
			return errs.WrapError(err)
		}
		request["SiteIds"] = string(siteIdsJson)
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("ESA", "2024-09-10", action, query, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_esa_page", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["Id"]))

	return resourceAliCloudEsaPageRead(d, meta)
}

func resourceAliCloudEsaPageRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	esaServiceV2 := EsaServiceV2{client}

	objectRaw, err := esaServiceV2.DescribeEsaPage(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_esa_page DescribeEsaPage Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	if objectRaw["Content"] != nil {
		d.Set("content", objectRaw["Content"])
	}
	if objectRaw["ContentType"] != nil {
		d.Set("content_type", objectRaw["ContentType"])
	}
	if objectRaw["Description"] != nil {
		d.Set("description", objectRaw["Description"])
	}
	if objectRaw["Name"] != nil {
		d.Set("page_name", objectRaw["Name"])
	}
	if siteIds, ok := objectRaw["SiteIds"].([]interface{}); ok {
		d.Set("site_ids", flattenEsaPageSiteIds(siteIds))
	}

	return nil
}

func resourceAliCloudEsaPageUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false

	action := "UpdatePage"
	var err error
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["Id"] = d.Id()
	request["RegionId"] = client.RegionId
	if d.HasChange("description") {
		update = true
	}
	request["Description"] = d.Get("description")
	if d.HasChange("page_name") {
		update = true
	}
	request["Name"] = d.Get("page_name")
	if d.HasChange("content_type") {
		update = true
	}
	request["ContentType"] = d.Get("content_type")
	if d.HasChange("content") {
		update = true
	}
	request["Content"] = d.Get("content")
	if d.HasChange("site_ids") {
		update = true
		siteIds, err := expandEsaPageSiteIds(d.Get("site_ids").([]interface{}))
		if err != nil {
			return errs.WrapError(err)
		}
		siteIdsJson, err := json.Marshal(siteIds)
		if err != nil {
			return errs.WrapError(err)
		}
		request["SiteIds"] = string(siteIdsJson)
	}
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("ESA", "2024-09-10", action, query, request, true)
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

	return resourceAliCloudEsaPageRead(d, meta)
}

func resourceAliCloudEsaPageDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	action := "DeletePage"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["Id"] = d.Id()
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("ESA", "2024-09-10", action, query, request, true)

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

func expandEsaPageSiteIds(raw []interface{}) ([]int64, error) {
	siteIds := make([]int64, 0, len(raw))
	for _, item := range raw {
		value := fmt.Sprint(item)
		siteId, err := strconv.ParseInt(value, 10, 64)
		if err != nil || strconv.FormatInt(siteId, 10) != value {
			return nil, fmt.Errorf("invalid site id %q", value)
		}
		siteIds = append(siteIds, siteId)
	}
	return siteIds, nil
}

func flattenEsaPageSiteIds(raw []interface{}) []string {
	siteIds := make([]string, 0, len(raw))
	for _, item := range raw {
		switch v := item.(type) {
		case json.Number:
			siteIds = append(siteIds, v.String())
		case float64:
			siteIds = append(siteIds, strconv.FormatFloat(v, 'f', -1, 64))
		case int64:
			siteIds = append(siteIds, strconv.FormatInt(v, 10))
		case int:
			siteIds = append(siteIds, strconv.Itoa(v))
		case string:
			siteIds = append(siteIds, v)
		default:
			siteIds = append(siteIds, fmt.Sprint(v))
		}
	}
	return siteIds
}
