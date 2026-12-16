// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package vpc

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceAliCloudVpcRouteTableAttachment() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudVpcRouteTableAttachmentCreate,
		Read:   resourceAliCloudVpcRouteTableAttachmentRead,
		Delete: resourceAliCloudVpcRouteTableAttachmentDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"route_table_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vswitch_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
		},
	}
}

func resourceAliCloudVpcRouteTableAttachmentCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*connectivity.AliyunClient)

	action := "AssociateRouteTable"
	var request map[string]interface{}
	var response map[string]interface{}
	var err error
	request = make(map[string]interface{})
	request["RouteTableId"] = d.Get("route_table_id")
	request["VSwitchId"] = d.Get("vswitch_id")
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Vpc", "2016-04-28", action, nil, request, true)
		request["ClientToken"] = helper.BuildClientToken(action)

		if err != nil {
			if errs.IsExpectedErrors(err, []string{"IncorrectStatus.RouteTable", "IncorrectVSwitchStatus", "OperationConflict", "IncorrectStatus", "ServiceUnavailable", "SystemBusy", "OperationDenied.Ipv4GatewayNotActive", "LastTokenProcessing", "IncorrectStatus.Ipv4Gateway", "OperationFailed.LastTokenProcessing"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_route_table_attachment", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprintf("%v:%v", request["RouteTableId"], request["VSwitchId"]))

	vpcServiceV2 := VpcServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"Available"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, vpcServiceV2.VpcRouteTableAttachmentStateRefreshFunc(d.Id(), "Status", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	// AssociateRouteTable is asynchronous: the vSwitch stays Pending until the
	// association finishes, and ECS refuses to create ENIs on a Pending vSwitch.
	vswitchId := d.Get("vswitch_id").(string)
	vswitchStateConf := helper.BuildStateConf([]string{}, []string{"Available"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, vpcRouteTableAttachmentVswitchAvailableRefreshFunc(vpcServiceV2, vswitchId))
	waitCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutCreate))
	defer cancel()
	if _, err := vswitchStateConf.WaitForStateContext(waitCtx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, vswitchId)
	}

	return resourceAliCloudVpcRouteTableAttachmentRead(d, meta)
}

func resourceAliCloudVpcRouteTableAttachmentRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	vpcServiceV2 := VpcServiceV2{client}

	objectRaw, err := vpcServiceV2.DescribeVpcRouteTableAttachment(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_route_table_attachment DescribeVpcRouteTableAttachment Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("status", objectRaw["Status"])
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("route_table_id", objectRaw["RouteTableId"])
	d.Set("vswitch_id", parts[1])

	return nil
}

func resourceAliCloudVpcRouteTableAttachmentDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*connectivity.AliyunClient)
	parts := strings.Split(d.Id(), ":")
	action := "UnassociateRouteTable"
	var request map[string]interface{}
	var response map[string]interface{}
	var err error
	request = make(map[string]interface{})
	request["RouteTableId"] = parts[0]
	request["VSwitchId"] = parts[1]
	request["RegionId"] = client.RegionId

	request["ClientToken"] = helper.BuildClientToken(action)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Vpc", "2016-04-28", action, nil, request, true)
		request["ClientToken"] = helper.BuildClientToken(action)

		if err != nil {
			if errs.IsExpectedErrors(err, []string{"IncorrectStatus.RouteTable", "IncorrectVSwitchStatus", "OperationConflict", "IncorrectStatus", "ServiceUnavailable", "SystemBusy", "OperationDenied.Ipv4GatewayNotActive", "LastTokenProcessing", "IncorrectStatus.Ipv4Gateway", "OperationFailed.LastTokenProcessing"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})

	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	vpcServiceV2 := VpcServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{""}, d.Timeout(schema.TimeoutDelete), 5*time.Second, vpcServiceV2.VpcRouteTableAttachmentStateRefreshFunc(d.Id(), "Status", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	// UnassociateRouteTable is asynchronous too: the vSwitch stays Pending
	// until the unbinding finishes, and ECS rejects ENIs on a Pending vSwitch.
	// The attachment is already gone at this point, so a vSwitch that
	// disappears during the wait completes the delete idempotently.
	vswitchId := parts[1]
	vswitchStateConf := helper.BuildStateConf([]string{}, []string{"Available", "NotFound"}, d.Timeout(schema.TimeoutDelete), 5*time.Second, vpcRouteTableAttachmentVswitchGoneRefreshFunc(vpcServiceV2, vswitchId))
	waitCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutDelete))
	defer cancel()
	if _, err := vswitchStateConf.WaitForStateContext(waitCtx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, vswitchId)
	}
	return nil
}

// vpcRouteTableAttachmentVswitchAbsent reports whether DescribeVSwitchAttributes
// describes a vSwitch that no longer exists.
func vpcRouteTableAttachmentVswitchAbsent(object map[string]interface{}) bool {
	vswitch, ok := object["VSwitchId"]
	return !ok || vswitch == nil || fmt.Sprint(vswitch) == ""
}

// vpcRouteTableAttachmentVswitchAvailableRefreshFunc fails fast when the
// vSwitch is gone while Create waits for it, instead of polling until the
// Create timeout.
func vpcRouteTableAttachmentVswitchAvailableRefreshFunc(vpcServiceV2 VpcServiceV2, id string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := vpcServiceV2.DescribeVpcVswitch(id)
		if err != nil {
			return nil, "", errs.WrapError(err)
		}
		if vpcRouteTableAttachmentVswitchAbsent(object) {
			return nil, "", errs.WrapErrorf(errs.NotFoundErr("Vswitch", id), errs.NotFoundMsg, errs.ProviderERROR)
		}
		return object, fmt.Sprint(object["Status"]), nil
	}
}

// vpcRouteTableAttachmentVswitchGoneRefreshFunc reports "NotFound" when the
// vSwitch is gone, whichever way DescribeVSwitchAttributes surfaces it (the
// 400/404 error codes or a response without a VSwitchId), so the delete wait
// completes instead of polling until the timeout.
func vpcRouteTableAttachmentVswitchGoneRefreshFunc(vpcServiceV2 VpcServiceV2, id string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := vpcServiceV2.DescribeVpcVswitch(id)
		if err != nil {
			if errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"InvalidVSwitchId.NotFound", "InvalidVswitchID.NotFound"}) {
				return object, "NotFound", nil
			}
			return nil, "", errs.WrapError(err)
		}
		if vpcRouteTableAttachmentVswitchAbsent(object) {
			return object, "NotFound", nil
		}
		return object, fmt.Sprint(object["Status"]), nil
	}
}
