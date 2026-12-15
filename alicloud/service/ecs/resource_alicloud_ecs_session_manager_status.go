package ecs

import (
	"fmt"
	"log"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudEcsSessionManagerStatus() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudEcsSessionManagerStatusCreate,
		Read:   resourceAliCloudEcsSessionManagerStatusRead,
		Update: resourceAliCloudEcsSessionManagerStatusUpdate,
		Delete: resourceAliCloudEcsSessionManagerStatusDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Schema: map[string]*schema.Schema{
			"session_manager_status_name": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"sessionManagerStatus"}, false),
			},
			"status": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validators.StringInSlice([]string{"Enabled", "Disabled"}, false),
			},
		},
	}
}

func resourceAliCloudEcsSessionManagerStatusCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	ecsService := Service{client}
	var response map[string]interface{}
	action := "ModifyUserBusinessBehavior"
	request := make(map[string]interface{})
	var err error

	request["statusKey"] = d.Get("session_manager_status_name")
	request["statusValue"] = convertEcsSessionManagerStatusStatusRequest(d.Get("status"))

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ecs_session_manager_status", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(request["statusKey"]))

	stateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(request["statusValue"])}, d.Timeout(schema.TimeoutCreate), 5*time.Second, ecsService.EcsSessionManagerStatusStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAliCloudEcsSessionManagerStatusRead(d, meta)
}

func resourceAliCloudEcsSessionManagerStatusRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	ecsService := Service{client}

	object, err := ecsService.DescribeEcsSessionManagerStatus(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_ecs_session_manager_status ecsService.DescribeEcsSessionManagerStatus Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("session_manager_status_name", d.Id())
	d.Set("status", convertEcsSessionManagerStatusStatusResponse(object["StatusValue"]))

	return nil
}

func resourceAliCloudEcsSessionManagerStatusUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	ecsService := Service{client}
	var response map[string]interface{}
	var err error
	update := false
	request := map[string]interface{}{
		"statusKey": d.Id(),
	}

	if d.HasChange("status") {
		update = true
	}
	request["statusValue"] = convertEcsSessionManagerStatusStatusRequest(d.Get("status"))

	if update {
		action := "ModifyUserBusinessBehavior"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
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

		stateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(request["statusValue"])}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, ecsService.EcsSessionManagerStatusStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	return resourceAliCloudEcsSessionManagerStatusRead(d, meta)
}

func resourceAliCloudEcsSessionManagerStatusDelete(d *schema.ResourceData, meta interface{}) error {
	log.Printf("[WARN] Cannot destroy resourceAliCloudEcsSessionManagerStatus. Terraform will remove this resource from the state file, however resources may remain.")
	return nil
}

func convertEcsSessionManagerStatusStatusRequest(source interface{}) interface{} {
	switch source {
	case "Enabled":
		return "enabled"
	case "Disabled":
		return "disabled"
	}

	return source
}

func convertEcsSessionManagerStatusStatusResponse(source interface{}) interface{} {
	switch source {
	case "enabled":
		return "Enabled"
	case "disabled":
		return "Disabled"
	}

	return source
}
