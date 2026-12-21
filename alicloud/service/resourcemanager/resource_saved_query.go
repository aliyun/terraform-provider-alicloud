// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package resourcemanager

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceSavedQuery() *schema.Resource {
	return &schema.Resource{
		Create: ResourceSavedQueryCreate,
		Read:   ResourceSavedQueryRead,
		Update: ResourceSavedQueryUpdate,
		Delete: ResourceSavedQueryDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"expression": {
				Type:     schema.TypeString,
				Required: true,
			},
			"saved_query_name": {
				Type:     schema.TypeString,
				Required: true,
			},
		},
	}
}

func ResourceSavedQueryCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateSavedQuery"
	var request map[string]interface{}
	var response map[string]interface{}
	var err error
	query := make(map[string]interface{})
	request = make(map[string]interface{})

	request["Expression"] = d.Get("expression")
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}
	request["Name"] = d.Get("saved_query_name")
	response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutCreate), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPost("ResourceCenter", "2022-12-01", action, query, request, false)
	})
	if err == nil {
		logs.AddDebug(action, response, request)
	}

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_resource_manager_saved_query", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["QueryId"]))

	return ResourceSavedQueryRead(d, meta)
}

func ResourceSavedQueryRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	resourceManagerServiceV2 := ResourceManagerServiceV2{client}

	objectRaw, err := resourceManagerServiceV2.DescribeResourceManagerSavedQuery(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_resource_manager_saved_query DescribeResourceManagerSavedQuery Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("create_time", objectRaw["CreateTime"])
	d.Set("description", objectRaw["Description"])
	d.Set("expression", objectRaw["Expression"])
	d.Set("saved_query_name", objectRaw["Name"])

	return nil
}

func ResourceSavedQueryUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var err error
	var query map[string]interface{}
	update := false
	action := "UpdateSavedQuery"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	query["QueryId"] = d.Id()
	if d.HasChange("description") {
		update = true
		request["Description"] = d.Get("description")
	}

	if d.HasChange("expression") {
		update = true
	}
	request["Expression"] = d.Get("expression")
	if d.HasChange("saved_query_name") {
		update = true
	}
	request["Name"] = d.Get("saved_query_name")
	if update {
		response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutUpdate), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			return client.RpcPost("ResourceCenter", "2022-12-01", action, query, request, false)
		})
		if err == nil {
			logs.AddDebug(action, response, request)
		}
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return ResourceSavedQueryRead(d, meta)
}

func ResourceSavedQueryDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	action := "DeleteSavedQuery"
	var request map[string]interface{}
	var response map[string]interface{}
	var err error
	query := make(map[string]interface{})
	request = make(map[string]interface{})
	query["QueryId"] = d.Id()
	response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutDelete), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPost("ResourceCenter", "2022-12-01", action, query, request, false)
	})
	if err == nil {
		logs.AddDebug(action, response, request)
	}

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"NotExists.QueryId"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}
