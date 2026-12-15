package vpc

import (
	"fmt"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func DataSourceAlicloudVpcPublicIpAddressPoolCidrBlocks() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlicloudVpcPublicIpAddressPoolCidrBlocksRead,
		Schema: map[string]*schema.Schema{
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"public_ip_address_pool_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"cidr_block": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Created", "Modifying", "Deleting"}, false),
			},
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"blocks": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"public_ip_address_pool_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"cidr_block": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"used_ip_num": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"total_ip_num": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"create_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceAlicloudVpcPublicIpAddressPoolCidrBlocksRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)

	action := "ListPublicIpAddressPoolCidrBlocks"
	request := make(map[string]interface{})
	request["RegionId"] = client.RegionId
	request["PublicIpAddressPoolId"] = d.Get("public_ip_address_pool_id")
	request["MaxResults"] = helper.PageSizeLarge

	if v, ok := d.GetOk("cidr_block"); ok {
		request["CidrBlock"] = v
	}

	status, statusOk := d.GetOk("status")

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
			response, err = client.RpcPost("Vpc", "2016-04-28", action, nil, request, true)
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
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_vpc_public_ip_address_pool_cidr_blocks", action, errs.AlibabaCloudSdkGoERROR)
		}

		resp, err := jsonpath.Get("$.PublicIpPoolCidrBlockList", response)
		totalCount, formatErr := convert.FormatInt(response["TotalCount"])
		if formatErr != nil {
			return formatErr
		}
		if totalCount != 0 && err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.PublicIpPoolCidrBlockList", response)
		}

		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			if len(idsMap) > 0 {
				if _, ok := idsMap[fmt.Sprintf("%v:%v", item["PublicIpAddressPoolId"], item["CidrBlock"])]; !ok {
					continue
				}
			}
			if statusOk && status.(string) != "" && status.(string) != item["Status"].(string) {
				continue
			}
			objects = append(objects, item)
		}
		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}
	ids := make([]string, 0)
	s := make([]map[string]interface{}, 0)
	for _, object := range objects {

		used_ip_numVal, err := convert.FormatInt(object["UsedIpNum"])
		if err != nil {
			return err
		}
		total_ip_numVal, err := convert.FormatInt(object["TotalIpNum"])
		if err != nil {
			return err
		}
		mapping := map[string]interface{}{
			"id":                        fmt.Sprintf("%v:%v", object["PublicIpAddressPoolId"], object["CidrBlock"]),
			"public_ip_address_pool_id": fmt.Sprint(object["PublicIpAddressPoolId"]),
			"cidr_block":                fmt.Sprint(object["CidrBlock"]),
			"status":                    object["Status"],
			"used_ip_num":               used_ip_numVal,
			"total_ip_num":              total_ip_numVal,
			"create_time":               object["CreationTime"],
		}
		ids = append(ids, fmt.Sprint(mapping["id"]))
		s = append(s, mapping)
	}

	d.SetId(helper.DataResourceIdHash(ids))

	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("blocks", s); err != nil {
		return errs.WrapError(err)
	}

	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), s)
	}

	return nil
}
