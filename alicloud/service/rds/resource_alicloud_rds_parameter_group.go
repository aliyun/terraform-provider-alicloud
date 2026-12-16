package rds

import (
	"fmt"
	"log"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAlicloudRdsParameterGroup() *schema.Resource {
	return &schema.Resource{
		Create: resourceAlicloudRdsParameterGroupCreate,
		Read:   resourceAlicloudRdsParameterGroupRead,
		Update: resourceAlicloudRdsParameterGroupUpdate,
		Delete: resourceAlicloudRdsParameterGroupDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Schema: map[string]*schema.Schema{
			"engine": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"mariadb", "mysql", "PostgreSQL"}, false),
			},
			"engine_version": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"10.3", "5.1", "5.5", "5.6", "5.7", "8.0", "8.4", "10.0", "11.0", "12.0", "13.0", "14.0", "15.0"}, false),
			},
			"param_detail": {
				Type:     schema.TypeSet,
				Required: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"param_name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"param_value": {
							Type:     schema.TypeString,
							Required: true,
						},
					},
				},
			},
			"parameter_group_desc": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"parameter_group_name": {
				Type:     schema.TypeString,
				Required: true,
			},
		},
	}
}

func resourceAlicloudRdsParameterGroupCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	var response map[string]interface{}
	action := "CreateParameterGroup"
	request := make(map[string]interface{})
	request["SourceIp"] = client.SourceIp
	var err error
	request["Engine"] = d.Get("engine")
	request["EngineVersion"] = d.Get("engine_version")
	list := d.Get("param_detail").(*schema.Set).List()
	paramMap := map[string]interface{}{}
	for _, v := range list {
		v := v.(map[string]interface{})
		paramMap[v["param_name"].(string)] = v["param_value"]
	}
	paramStr, _ := convert.ConvertMaptoJsonString(paramMap)
	request["Parameters"] = paramStr
	if v, ok := d.GetOk("parameter_group_desc"); ok {
		request["ParameterGroupDesc"] = v
	}

	request["ParameterGroupName"] = d.Get("parameter_group_name")
	request["RegionId"] = client.RegionId
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_rds_parameter_group", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["ParameterGroupId"]))

	return resourceAlicloudRdsParameterGroupRead(d, meta)
}
func resourceAlicloudRdsParameterGroupRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	rdsService := RdsService{client}
	object, err := rdsService.DescribeRdsParameterGroup(d.Id())
	if err != nil {
		// A not-found during the create read-back must not clear the ID of a
		// group CreateParameterGroup just reported; only a previously existing
		// resource disappearing is treated as deleted.
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_rds_parameter_group rdsService.DescribeRdsParameterGroup Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	d.Set("engine", object["Engine"])
	d.Set("engine_version", object["EngineVersion"])
	if v, ok := object["ParamDetail"].(map[string]interface{})["ParameterDetail"].([]interface{}); ok {
		parameterDetail := make([]map[string]interface{}, 0)
		for _, val := range v {
			item := val.(map[string]interface{})
			parameterDetail = append(parameterDetail, map[string]interface{}{
				"param_name":  item["ParamName"],
				"param_value": item["ParamValue"],
			})
		}
		if err := d.Set("param_detail", parameterDetail); err != nil {
			return errs.WrapError(err)
		}
	}
	d.Set("parameter_group_desc", object["ParameterGroupDesc"])
	d.Set("parameter_group_name", object["ParameterGroupName"])
	return nil
}
func resourceAlicloudRdsParameterGroupUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	var err error
	var response map[string]interface{}
	update := false
	request := map[string]interface{}{
		"ParameterGroupId": d.Id(),
		"SourceIp":         client.SourceIp,
	}
	request["RegionId"] = client.RegionId
	if d.HasChange("param_detail") {
		update = true
		list := d.Get("param_detail").(*schema.Set).List()
		paramMap := map[string]interface{}{}
		for _, v := range list {
			v := v.(map[string]interface{})
			paramMap[v["param_name"].(string)] = v["param_value"]
		}
		paramStr, _ := convert.ConvertMaptoJsonString(paramMap)
		request["Parameters"] = paramStr
	}
	if d.HasChange("parameter_group_desc") {
		update = true
		request["ParameterGroupDesc"] = d.Get("parameter_group_desc")
	}
	if d.HasChange("parameter_group_name") {
		update = true
		request["ParameterGroupName"] = d.Get("parameter_group_name")
	}
	if update {
		action := "ModifyParameterGroup"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	return resourceAlicloudRdsParameterGroupRead(d, meta)
}
func resourceAlicloudRdsParameterGroupDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	action := "DeleteParameterGroup"
	var response map[string]interface{}
	var err error
	request := map[string]interface{}{
		"ParameterGroupId": d.Id(),
		"SourceIp":         client.SourceIp,
	}

	request["RegionId"] = client.RegionId
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		// DeleteParameterGroup reports an already-deleted group with the
		// ParamGroupsNotExist code; absence makes delete idempotent, so the
		// resource is removed from state instead of failing destroy.
		if errs.NotFoundError(err) || rdsErrorHasCode(err, "ParamGroupsNotExist") {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// ResourceAlicloudRdsParameterGroupCreate/Read/Update/Delete are exported
// wrappers for the unexported CRUD funcs, exposed for the external rds_test
// gomonkey unit test (TestUnitAlicloudRdsParameterGroup). 1:1 delegations, no
// behavior change.
func ResourceAlicloudRdsParameterGroupCreate(d *schema.ResourceData, meta interface{}) error {
	return resourceAlicloudRdsParameterGroupCreate(d, meta)
}

func ResourceAlicloudRdsParameterGroupRead(d *schema.ResourceData, meta interface{}) error {
	return resourceAlicloudRdsParameterGroupRead(d, meta)
}

func ResourceAlicloudRdsParameterGroupUpdate(d *schema.ResourceData, meta interface{}) error {
	return resourceAlicloudRdsParameterGroupUpdate(d, meta)
}

func ResourceAlicloudRdsParameterGroupDelete(d *schema.ResourceData, meta interface{}) error {
	return resourceAlicloudRdsParameterGroupDelete(d, meta)
}
