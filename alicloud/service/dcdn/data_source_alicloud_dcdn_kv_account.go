package dcdn

import (
	"fmt"
	"time"

	util "github.com/alibabacloud-go/tea-utils/service"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func dataSourceAlicloudDcdnKvAccount() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlicloudDcdnKvAccountRead,

		Schema: map[string]*schema.Schema{
			"status": {
				Type:         schema.TypeString,
				Computed:     true,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"online", "offline"}, false),
			},
		},
	}
}
func dataSourceAlicloudDcdnKvAccountRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	dcdnService := DcdnService{client}
	object, err := dcdnService.DescribeDcdnKvAccountStatus()
	d.SetId("DcdnKvAccount")
	if err != nil {
		d.Set("status", "")
		return errs.WrapError(err)
	}

	if v, ok := d.GetOk("status"); !ok || v.(string) == fmt.Sprint(object["Status"]) {
		d.Set("status", object["Status"])

		return nil

	}

	action := "PutDcdnKvAccount"
	request := map[string]interface{}{
		"AccountType": "prod",
	}
	if v, ok := d.GetOk("status"); ok {
		request["Status"] = v
	}
	conn, err := meta.(*tfclient.AliyunClient).NewTeaCommonClient(config.OpenDcdnService)
	if err != nil {
		return errs.WrapError(err)
	}
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err := conn.DoRequest(helper.StringPointer(action), nil, helper.StringPointer("POST"), helper.StringPointer("2018-01-15"), helper.StringPointer("AK"), nil, request, &util.RuntimeOptions{})
		if err != nil {
			if helper.NeedRetry(err) {
				return retry.RetryableError(err)
			}
			logs.AddDebug(action, response, nil)
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, nil)
		return nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_dcdn_kv_account", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.Set("status", request["Status"])

	return nil
}
