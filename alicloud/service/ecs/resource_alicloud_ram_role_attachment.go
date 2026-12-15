package ecs

import (
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/ecs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ram"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceRamRoleAttachment() *schema.Resource {
	return &schema.Resource{
		Create: resourceInstanceRoleAttachmentCreate,
		Read:   resourceInstanceRoleAttachmentRead,
		Delete: resourceInstanceRoleAttachmentDelete,

		DeprecationMessage: "This resource has been deprecated since v1.250.0 and will be removed in the future. Please use 'alicloud_ecs_ram_role_attachment' instead.",

		Schema: map[string]*schema.Schema{
			"role_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"instance_ids": {
				Type:     schema.TypeSet,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Required: true,
				ForceNew: true,
			},
		},
	}
}

func resourceInstanceRoleAttachmentCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	ramService := ram.NewRamService(client)

	instanceIds := convert.ConvertListToJsonString(d.Get("instance_ids").(*schema.Set).List())

	request := ecs.CreateAttachInstanceRamRoleRequest()
	request.RegionId = client.RegionId
	request.InstanceIds = instanceIds
	request.RamRoleName = d.Get("role_name").(string)

	err := ramService.JudgeRolePolicyPrincipal(request.RamRoleName)
	if err != nil {
		return errs.WrapError(err)
	}

	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		raw, err := client.EcsSdkRpc(request, ecs.CreateAttachInstanceRamRoleResponse())
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"unexpected end of JSON input"}) || helper.NeedRetry(err) {
				return retry.RetryableError(errs.WrapError(errs.Error("Please trying again.")))
			}
			return retry.NonRetryableError(errs.WrapErrorf(err, errs.DefaultErrorMsg, "ram_role_attachment", request.GetActionName(), errs.AlibabaCloudSdkGoERROR))
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		return nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "ram_role_attachment", request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}
	d.SetId(d.Get("role_name").(string) + COLON_SEPARATED + instanceIds)
	return resourceInstanceRoleAttachmentRead(d, meta)
}

func resourceInstanceRoleAttachmentRead(d *schema.ResourceData, meta interface{}) error {
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	roleName := parts[0]
	client := meta.(*connectivity.AliyunClient)
	ramService := ram.NewRamService(client)
	object, err := ramService.DescribeRamRoleAttachment(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	instRoleSets := object.InstanceRamRoleSets.InstanceRamRoleSet
	var instIds []string
	for _, item := range instRoleSets {
		if item.RamRoleName == roleName {
			instIds = append(instIds, item.InstanceId)
		}
	}
	d.Set("role_name", object.InstanceRamRoleSets.InstanceRamRoleSet[0].RamRoleName)
	d.Set("instance_ids", instIds)
	return nil

}

func resourceInstanceRoleAttachmentDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	ramService := ram.NewRamService(client)
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	roleName := parts[0]
	instanceIds := parts[1]

	request := ecs.CreateDetachInstanceRamRoleRequest()
	request.RegionId = client.RegionId
	request.RamRoleName = roleName
	request.InstanceIds = instanceIds

	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		raw, err := client.EcsSdkRpc(request, ecs.CreateDetachInstanceRamRoleResponse())
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"unexpected end of JSON input"}) || helper.NeedRetry(err) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(errs.WrapErrorf(err, errs.DefaultTimeoutMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR))
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		return nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}
	return errs.WrapError(ramService.WaitForRamRoleAttachment(d.Id(), ram.Deleted, DefaultTimeout))
}
