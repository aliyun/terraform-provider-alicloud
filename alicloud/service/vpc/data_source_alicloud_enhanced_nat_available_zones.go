package vpc

import (
	"sort"
	"strconv"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func DataSourceAlicloudEnhancedNatAvailableZones() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlicloudEnhancedNatAvailableZonesRead,

		Schema: map[string]*schema.Schema{
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"ids": {
				Type:     schema.TypeList,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"zones": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"zone_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"local_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceAlicloudEnhancedNatAvailableZonesRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	var response map[string]interface{}
	action := "ListEnhanhcedNatGatewayAvailableZones"
	request := map[string]interface{}{
		"RegionId": client.RegionId,
	}

	var err error
	err = retry.Retry(3*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Vpc", "2016-04-28", action, nil, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"TaskConflict", "UnknownError", errs.Throttling}) {
				time.Sleep(5 * time.Second)
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_enhanced_nat_available_zones", action, errs.AlibabaCloudSdkGoERROR)
	}

	var s []map[string]interface{}
	var ids []string

	v, err := jsonpath.Get("$.Zones", response)
	if err != nil || len(v.([]interface{})) < 1 {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_enhanced_nat_available_zones", action, errs.AlibabaCloudSdkGoERROR)
	}

	zones := v.([]interface{})
	sort.Slice(zones, func(i, j int) bool {
		return zones[i].(map[string]interface{})["ZoneId"].(string) < zones[j].(map[string]interface{})["ZoneId"].(string)
	})
	for _, val := range zones {
		value := val.(map[string]interface{})
		mapping := map[string]interface{}{
			"zone_id":    value["ZoneId"].(string),
			"local_name": value["LocalName"].(string),
		}
		s = append(s, mapping)
		ids = append(ids, value["ZoneId"].(string))
	}

	d.SetId(strconv.FormatInt(time.Now().Unix(), 16))
	if err := d.Set("zones", s); err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}
	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), s)
	}
	return nil
}
