// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package cloudfirewall

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	jsonpath "github.com/PaesslerAG/jsonpath"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	retry "github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	schema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func DataSourceCloudFirewallNatFirewalls() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceNatFirewallRead,
		Schema: map[string]*schema.Schema{
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
			},
			"lang": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"member_uid": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"nat_gateway_id": {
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
			},
			"proxy_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"proxy_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"region_no": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"status": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"firewalls": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"ali_uid": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"member_uid": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"nat_gateway_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"nat_gateway_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"nat_route_entry_list": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"nexthop_type": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"route_table_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"nexthop_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"destination_cidr": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"proxy_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"proxy_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"region_no": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"strict_mode": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"vpc_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},
		},
	}
}

func natFirewallListTotalCount(response map[string]interface{}) (int, bool) {
	raw, ok := response["TotalCount"]
	if !ok || raw == nil {
		return 0, false
	}
	value, err := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(raw)), 64)
	if err != nil || value < 0 || value != math.Trunc(value) || value > math.MaxInt32 {
		return 0, false
	}
	return int(value), true
}

func dataSourceNatFirewallRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)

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

	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "DescribeNatFirewallList"
	var err error
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	if v, ok := d.GetOk("proxy_id"); ok {
		request["ProxyId"] = v
	}
	if v, ok := d.GetOk("lang"); ok {
		request["Lang"] = v
	}
	if v, ok := d.GetOkExists("member_uid"); ok {
		request["MemberUid"] = v
	}
	request["NatGatewayId"] = d.Get("nat_gateway_id")
	if v, ok := d.GetOk("proxy_id"); ok {
		request["ProxyId"] = v
	}
	request["ProxyName"] = d.Get("proxy_name")
	request["RegionNo"] = d.Get("region_no")
	if v, ok := d.GetOk("status"); ok {
		request["Status"] = v
	}
	request["VpcId"] = d.Get("vpc_id")
	runtime := util.RuntimeOptions{}
	runtime.SetAutoretry(true)
	request["PageSize"] = helper.PageSizeLarge
	request["PageNo"] = 1
	seenPages := make(map[string]int)
	previousPageKey := ""
	seenItems := make(map[string]struct{})
	totalCount := 0
	for {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Cloudfw", "2017-12-07", action, query, request, true)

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

		parsedTotal, totalOK := natFirewallListTotalCount(response)
		if !totalOK {
			return errs.WrapErrorf(
				fmt.Errorf("incomplete DescribeNatFirewallList pagination for %s: missing or invalid TotalCount", d.Id()),
				errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		if parsedTotal > totalCount {
			totalCount = parsedTotal
		}

		resp, _ := jsonpath.Get("$.NatFirewallList[*]", response)
		result, _ := resp.([]interface{})
		if len(result) == 0 {
			if len(seenItems) < totalCount {
				return errs.WrapErrorf(
					fmt.Errorf("incomplete DescribeNatFirewallList pagination for %s: empty page %d after %d of %d reported items", d.Id(), request["PageNo"], len(seenItems), totalCount),
					errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			break
		}
		page := request["PageNo"].(int)
		pageKey := natFirewallPageKey(result)
		if pageKey != "" {
			if previousPage, seen := seenPages[pageKey]; seen {
				if pageKey == previousPageKey && len(seenItems) == totalCount {
					break
				}
				return errs.WrapErrorf(
					fmt.Errorf("incomplete DescribeNatFirewallList pagination for %s: page %d repeats page %d", d.Id(), page, previousPage),
					errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			seenPages[pageKey] = page
		}
		for _, v := range result {
			item, ok := v.(map[string]interface{})
			if !ok {
				return errs.WrapErrorf(fmt.Errorf("unexpected NatFirewallList element type %T", v), errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			itemKey := strings.TrimSpace(fmt.Sprint(item["ProxyId"]))
			if itemKey == "" || itemKey == "<nil>" {
				if itemBytes, marshalErr := json.Marshal(item); marshalErr == nil {
					itemKey = "raw:" + string(itemBytes)
				} else {
					itemKey = ""
				}
			}
			if itemKey != "" {
				if _, seen := seenItems[itemKey]; seen {
					continue
				}
				seenItems[itemKey] = struct{}{}
			}
			if len(idsMap) > 0 {
				if _, ok := idsMap[fmt.Sprint(item["ProxyId"])]; !ok {
					continue
				}
			}
			objects = append(objects, item)
		}
		if page >= maxCloudFirewallNatFirewallListPages {
			return errs.WrapErrorf(
				fmt.Errorf("incomplete DescribeNatFirewallList pagination for %s: page limit %d reached after %d items", d.Id(), page, len(seenItems)),
				errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		previousPageKey = pageKey
		request["PageNo"] = page + 1
	}

	ids := make([]string, 0)
	s := make([]map[string]interface{}, 0)
	for _, objectRaw := range objects {
		mapping := map[string]interface{}{}

		mapping["id"] = objectRaw["ProxyId"]

		mapping["ali_uid"] = objectRaw["AliUid"]
		mapping["member_uid"] = objectRaw["MemberUid"]
		mapping["nat_gateway_id"] = objectRaw["NatGatewayId"]
		mapping["nat_gateway_name"] = objectRaw["NatGatewayName"]
		mapping["proxy_name"] = objectRaw["ProxyName"]
		mapping["region_no"] = objectRaw["RegionId"]
		mapping["strict_mode"] = objectRaw["StrictMode"]
		mapping["status"] = objectRaw["ProxyStatus"]
		mapping["vpc_id"] = objectRaw["VpcId"]
		mapping["proxy_id"] = objectRaw["ProxyId"]

		natRouteEntryListRaw := objectRaw["NatRouteEntryList"]
		natRouteEntryListMaps := make([]map[string]interface{}, 0)
		if natRouteEntryListRaw != nil {
			for _, natRouteEntryListChildRaw := range natRouteEntryListRaw.([]interface{}) {
				natRouteEntryListMap := make(map[string]interface{})
				natRouteEntryListChildRaw := natRouteEntryListChildRaw.(map[string]interface{})
				natRouteEntryListMap["destination_cidr"] = natRouteEntryListChildRaw["DestinationCidr"]
				natRouteEntryListMap["nexthop_id"] = natRouteEntryListChildRaw["NextHopId"]
				natRouteEntryListMap["nexthop_type"] = natRouteEntryListChildRaw["NextHopType"]
				natRouteEntryListMap["route_table_id"] = natRouteEntryListChildRaw["RouteTableId"]

				natRouteEntryListMaps = append(natRouteEntryListMaps, natRouteEntryListMap)
			}
		}
		mapping["nat_route_entry_list"] = natRouteEntryListMaps

		ids = append(ids, fmt.Sprint(mapping["id"]))
		s = append(s, mapping)
	}

	d.SetId(helper.DataResourceIdHash(ids))
	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("firewalls", s); err != nil {
		return errs.WrapError(err)
	}

	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), s)
	}
	return nil
}
