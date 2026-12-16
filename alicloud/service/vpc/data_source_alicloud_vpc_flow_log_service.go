package vpc

import (
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func DataSourceAliCloudVpcFlowLogService() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAliCloudVpcFlowLogServiceRead,
		Schema: map[string]*schema.Schema{
			"enable": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "Off",
				ValidateFunc: validators.StringInSlice([]string{"On", "Off"}, false),
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}
func dataSourceAliCloudVpcFlowLogServiceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	var response map[string]interface{}

	if v, ok := d.GetOk("enable"); !ok || v.(string) != "On" {
		d.SetId("VpcFlowLogServiceHasNotBeenOpened")
		d.Set("status", "")

		return nil
	}

	var err error

	action := "GetFlowLogServiceStatus"
	getFlowLogServiceStatusReq := map[string]interface{}{
		"RegionId":    client.RegionId,
		"ClientToken": helper.BuildClientToken("GetFlowLogServiceStatus"),
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Vpc", "2016-04-28", action, nil, getFlowLogServiceStatusReq, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, getFlowLogServiceStatusReq)

	if err != nil {
		return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_vpc_flow_log_service", action, errs.AlibabaCloudSdkGoERROR)
	}

	if v, ok := response["Enabled"]; ok && v.(bool) {
		d.SetId("VpcFlowLogServiceHasBeenOpened")
		d.Set("status", "Opened")

		return nil
	}

	action = "OpenFlowLogService"
	openFlowLogServiceReq := map[string]interface{}{
		"RegionId":    client.RegionId,
		"ClientToken": helper.BuildClientToken("OpenFlowLogService"),
	}

	err = retry.Retry(3*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Vpc", "2016-04-28", action, nil, openFlowLogServiceReq, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, openFlowLogServiceReq)

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"OperationFailed.ExceedPurchaseLimit"}) {
			d.SetId("VpcFlowLogServiceHasBeenOpened")
			d.Set("status", "Opened")

			return nil
		}
		return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_vpc_flow_log_service", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId("VpcFlowLogServiceHasBeenOpened")
	d.Set("status", "Opened")

	return nil
}
