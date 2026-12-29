package ecs

import (
	"fmt"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceEcsActivations() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceEcsActivationsRead,
		Schema: map[string]*schema.Schema{
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
			},
			"instance_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"page_number": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"page_size": {
				Type:     schema.TypeInt,
				Optional: true,
				Default:  50,
			},
			"total_count": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"activations": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"activation_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"create_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"deregistered_count": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"description": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"disabled": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"instance_count": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"instance_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"ip_address_range": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"registered_count": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"time_to_live_in_hours": {
							Type:     schema.TypeInt,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceEcsActivationsRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)

	action := "DescribeActivations"
	request := make(map[string]interface{})
	if v, ok := d.GetOk("instance_name"); ok {
		request["InstanceName"] = v
	}
	request["RegionId"] = client.RegionId
	helper.SetPagingRequest(d, request, helper.PageSizeLarge)
	var objects []map[string]interface{}

	idsMap := make(map[string]string)
	if v, ok := d.GetOk("ids"); ok {
		for _, vv := range v.([]interface{}) {
			if vv == nil {
				continue
			}
			idsMap[vv.(string)] = vv.(string)
		}
	}
	var response map[string]interface{}
	var err error
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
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
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_ecs_activations", action, errs.AlibabaCloudSdkGoERROR)
		}
		resp, err := jsonpath.Get("$.ActivationList", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.ActivationList", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			if len(idsMap) > 0 {
				if _, ok := idsMap[fmt.Sprint(item["ActivationId"])]; !ok {
					continue
				}
			}
			objects = append(objects, item)
		}
		if len(result) < request["PageSize"].(int) {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}
	ids := make([]string, 0)
	s := make([]map[string]interface{}, 0)
	for _, object := range objects {

		deregistered_countVal, err := convert.FormatInt(object["DeregisteredCount"])
		if err != nil {
			return err
		}

		instance_countVal, err := convert.FormatInt(object["InstanceCount"])
		if err != nil {
			return err
		}

		registered_countVal, err := convert.FormatInt(object["RegisteredCount"])
		if err != nil {
			return err
		}
		time_to_live_in_hoursVal, err := convert.FormatInt(object["TimeToLiveInHours"])
		if err != nil {
			return err
		}
		mapping := map[string]interface{}{
			"id":                    fmt.Sprint(object["ActivationId"]),
			"activation_id":         fmt.Sprint(object["ActivationId"]),
			"create_time":           object["CreationTime"],
			"deregistered_count":    deregistered_countVal,
			"description":           object["Description"],
			"disabled":              object["Disabled"],
			"instance_count":        instance_countVal,
			"instance_name":         object["InstanceName"],
			"ip_address_range":      object["IpAddressRange"],
			"registered_count":      registered_countVal,
			"time_to_live_in_hours": time_to_live_in_hoursVal,
		}
		ids = append(ids, fmt.Sprint(mapping["id"]))
		s = append(s, mapping)
	}

	d.SetId(helper.DataResourceIdHash(ids))
	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("activations", s); err != nil {
		return errs.WrapError(err)
	}
	// total_count is the number of activations returned by this query after the
	// client-side ids filter and pagination.
	if err := d.Set("total_count", len(s)); err != nil {
		return errs.WrapError(err)
	}
	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), s)
	}

	return nil
}
