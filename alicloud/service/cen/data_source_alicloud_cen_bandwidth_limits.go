package cen

import (
	"context"
	"fmt"
	"time"

	"github.com/PaesslerAG/jsonpath"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// cenBandwidthLimitsReadTimeout bounds the whole retry cycle of one page read,
// including the shared read-policy backoffs.
const cenBandwidthLimitsReadTimeout = 5 * time.Minute

func dataSourceAlicloudCenBandwidthLimits() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlicloudCenBandwidthLimitsRead,

		Schema: map[string]*schema.Schema{
			"instance_ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},

			// Computed values

			"limits": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"instance_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"local_region_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"opposite_region_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"bandwidth_limit": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"transit_router_attachment_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"bandwidth_package_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"bandwidth_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"cen_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"geographic_span_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceAlicloudCenBandwidthLimitsRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)

	instanceIds := make([]string, 0)
	if v, ok := d.GetOk("instance_ids"); ok {
		for _, vv := range v.([]interface{}) {
			instanceIds = append(instanceIds, helper.Trim(vv.(string)))
		}
	} else {
		instanceIds = append(instanceIds, "")
	}

	var allCenBwLimits []map[string]interface{}
	for _, instanceId := range instanceIds {
		tmpAllCenBwLimits, err := getCenBandwidthLimits(client, instanceId)
		if err != nil {
			return errs.WrapError(err)
		}
		allCenBwLimits = append(allCenBwLimits, tmpAllCenBwLimits...)
	}

	return cenInterRegionBandwidthLimitsAttributes(d, allCenBwLimits)
}

func getCenBandwidthLimits(client *tfclient.AliyunClient, instanceId string) ([]map[string]interface{}, error) {
	action := "DescribeCenInterRegionBandwidthLimits"
	request := map[string]interface{}{
		"RegionId":   client.RegionId,
		"PageSize":   helper.PageSizeLarge,
		"PageNumber": 1,
	}
	if instanceId != "" {
		request["CenId"] = instanceId
	}

	var objects []map[string]interface{}
	for {
		// The list call is an idempotent read, so helper.RetryWithPolicy with
		// DefaultReadPolicy is the single owner of the retry decision and
		// RpcPost runs with autoRetry=false: the SDK never retries on its own,
		// and each page's response is returned by the closure instead of
		// leaking through a shared variable.
		response, err := helper.RetryWithPolicy(context.Background(), cenBandwidthLimitsReadTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return client.RpcPost("cbn", "2017-09-12", action, nil, request, false)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_cen_bandwidth_limits", action, errs.AlibabaCloudSdkGoERROR)
		}
		resp, err := jsonpath.Get("$.CenInterRegionBandwidthLimits.CenInterRegionBandwidthLimit", response)
		if err != nil {
			err = errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.CenInterRegionBandwidthLimits.CenInterRegionBandwidthLimit", response)
			return objects, err
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			objects = append(objects, v.(map[string]interface{}))
		}
		if len(result) < helper.PageSizeLarge {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}

	return objects, nil
}

func cenInterRegionBandwidthLimitsAttributes(d *schema.ResourceData, allCenBwLimits []map[string]interface{}) error {
	var ids []string
	var s []map[string]interface{}

	for _, cenBwLimit := range allCenBwLimits {
		mapping := map[string]interface{}{
			"instance_id":                  cenBwLimit["CenId"],
			"local_region_id":              cenBwLimit["LocalRegionId"],
			"opposite_region_id":           cenBwLimit["OppositeRegionId"],
			"status":                       cenBwLimit["Status"],
			"bandwidth_limit":              cenBwLimit["BandwidthLimit"],
			"transit_router_attachment_id": cenBwLimit["TransitRouterAttachmentId"],
			"bandwidth_package_id":         cenBwLimit["BandwidthPackageId"],
			"bandwidth_type":               cenBwLimit["BandwidthType"],
			"cen_id":                       cenBwLimit["CenId"],
			"geographic_span_id":           cenBwLimit["GeographicSpanId"],
		}

		id := fmt.Sprint(cenBwLimit["CenId"]) + COLON_SEPARATED + fmt.Sprint(cenBwLimit["LocalRegionId"]) + COLON_SEPARATED + fmt.Sprint(cenBwLimit["OppositeRegionId"])
		ids = append(ids, id)
		s = append(s, mapping)
	}

	d.SetId(helper.DataResourceIdHash(ids))
	if err := d.Set("limits", s); err != nil {
		return errs.WrapError(err)
	}

	// create a json file in current directory and write data source to it.
	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), s)
	}

	return nil
}
