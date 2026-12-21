package cen

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func dataSourceAlicloudCenTransitRouterRouteEntries() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlicloudCenTransitRouterRouteEntriesRead,
		Schema: map[string]*schema.Schema{
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Active", "Creating", "Deleting", "Updating"}, false),
			},
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
			},
			"transit_router_route_entry_ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"name_regex": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringIsValidRegExp,
			},
			"names": {
				Type:     schema.TypeList,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
			},
			"transit_router_route_entry_names": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"transit_router_route_entry_status": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Active", "Creating", "Deleting", "Updating"}, false),
			},
			"transit_router_route_table_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"transit_router_route_entry_destination_cidr_block": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"transit_router_route_entry_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Propagated", "Static"}, false),
			},
			"transit_router_route_entry_next_hop_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"BlackHole", "Attachment"}, false),
			},
			"transit_router_route_entry_next_hop_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"transit_router_route_entry_next_hop_resource_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"transit_router_route_entry_next_hop_resource_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"VPC", "VBR", "TR", "VPN"}, false),
			},
			"transit_router_route_entry_origin_resource_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"transit_router_route_entry_origin_resource_type": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"prefix_list_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"route_filter": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 10,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"key": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.StringInSlice([]string{"PrefixExactMatchCidrs", "LongestPrefixMatchCidrs", "SubnetOfMatchCidrs", "SupernetOfMatchCidrs"}, false),
						},
						"value": {
							Type:     schema.TypeList,
							Optional: true,
							MaxItems: 500,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
					},
				},
			},
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"entries": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"transit_router_route_entry_description": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"transit_router_route_entry_destination_cidr_block": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"transit_router_route_entry_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"transit_router_route_entry_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"transit_router_route_entry_next_hop_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"transit_router_route_entry_next_hop_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"transit_router_route_entry_next_hop_resource_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"transit_router_route_entry_next_hop_resource_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"transit_router_route_entry_origin_resource_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"transit_router_route_entry_origin_resource_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"transit_router_route_entry_prefix_list_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"transit_router_route_entry_create_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"transit_router_route_entry_operational_mode": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"transit_router_route_entry_tag": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"transit_router_route_entry_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceAlicloudCenTransitRouterRouteEntriesRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)

	action := "ListTransitRouterRouteEntries"
	request := make(map[string]interface{})
	if v, ok := d.GetOk("transit_router_route_entry_ids"); ok {
		request["TransitRouterRouteEntryIds"] = convert.ConvertListToJsonString(v.([]interface{}))
	}
	if v, ok := d.GetOk("transit_router_route_entry_names"); ok {
		request["TransitRouterRouteEntryNames"] = convert.ConvertListToJsonString(v.([]interface{}))
	}
	if v, ok := d.GetOk("transit_router_route_entry_status"); ok {
		request["TransitRouterRouteEntryStatus"] = v
	}
	if v, ok := d.GetOk("transit_router_route_entry_destination_cidr_block"); ok {
		request["TransitRouterRouteEntryDestinationCidrBlock"] = v
	}
	if v, ok := d.GetOk("transit_router_route_entry_type"); ok {
		request["TransitRouterRouteEntryType"] = v
	}
	if v, ok := d.GetOk("transit_router_route_entry_next_hop_type"); ok {
		request["TransitRouterRouteEntryNextHopType"] = v
	}
	if v, ok := d.GetOk("transit_router_route_entry_next_hop_id"); ok {
		request["TransitRouterRouteEntryNextHopId"] = v
	}
	if v, ok := d.GetOk("transit_router_route_entry_next_hop_resource_id"); ok {
		request["TransitRouterRouteEntryNextHopResourceId"] = v
	}
	if v, ok := d.GetOk("transit_router_route_entry_next_hop_resource_type"); ok {
		request["TransitRouterRouteEntryNextHopResourceType"] = v
	}
	if v, ok := d.GetOk("transit_router_route_entry_origin_resource_id"); ok {
		request["TransitRouterRouteEntryOriginResourceId"] = v
	}
	if v, ok := d.GetOk("transit_router_route_entry_origin_resource_type"); ok {
		request["TransitRouterRouteEntryOriginResourceType"] = v
	}
	if v, ok := d.GetOk("prefix_list_id"); ok {
		request["PrefixListId"] = v
	}
	if v, ok := d.GetOk("route_filter"); ok {
		filters := v.([]interface{})
		filterIndex := 0
		for _, filter := range filters {
			filterMap := filter.(map[string]interface{})
			// an absent optional key is not sent as an empty RouteFilter.N.Key
			// parameter, and a filter element without a key is skipped so no
			// empty-key filter reaches the request
			key, _ := filterMap["key"].(string)
			if key == "" {
				continue
			}
			filterIndex++
			request[fmt.Sprintf("RouteFilter.%d.Key", filterIndex)] = key
			values := filterMap["value"].([]interface{})
			for j, value := range values {
				request[fmt.Sprintf("RouteFilter.%d.Value.%d", filterIndex, j+1)] = value
			}
		}
	}
	request["TransitRouterRouteTableId"] = d.Get("transit_router_route_table_id")
	request["MaxResults"] = helper.PageSizeLarge
	var objects []map[string]interface{}
	var transitRouterRouteEntryNameRegex *regexp.Regexp
	if v, ok := d.GetOk("name_regex"); ok {
		r, err := regexp.Compile(v.(string))
		if err != nil {
			return errs.WrapError(err)
		}
		transitRouterRouteEntryNameRegex = r
	}

	idsMap := make(map[string]string)
	if v, ok := d.GetOk("ids"); ok {
		for _, vv := range v.([]interface{}) {
			if vv == nil {
				continue
			}
			idsMap[vv.(string)] = vv.(string)
		}
	}
	status, statusOk := d.GetOk("status")
	for {
		response, err := helper.RetryWithPolicy(context.Background(), 5*time.Minute, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return client.RpcPost("Cbn", "2017-09-12", action, nil, request, false)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_cen_transit_router_route_entries", action, errs.AlibabaCloudSdkGoERROR)
		}
		resp, err := jsonpath.Get("$.TransitRouterRouteEntries", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.TransitRouterRouteEntries", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			if transitRouterRouteEntryNameRegex != nil {
				if !transitRouterRouteEntryNameRegex.MatchString(fmt.Sprint(item["TransitRouterRouteEntryName"])) {
					continue
				}
			}
			if len(idsMap) > 0 {
				if _, ok := idsMap[fmt.Sprint(item["TransitRouterRouteEntryId"])]; !ok {
					continue
				}
			}
			if statusOk && status.(string) != "" && status.(string) != item["TransitRouterRouteEntryStatus"].(string) {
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
	names := make([]interface{}, 0)
	s := make([]map[string]interface{}, 0)
	for _, object := range objects {
		mapping := map[string]interface{}{
			"status":                                 object["TransitRouterRouteEntryStatus"],
			"transit_router_route_entry_description": object["TransitRouterRouteEntryDescription"],
			"transit_router_route_entry_destination_cidr_block": object["TransitRouterRouteEntryDestinationCidrBlock"],
			"id":                                                fmt.Sprint(object["TransitRouterRouteEntryId"]),
			"transit_router_route_entry_id":                     fmt.Sprint(object["TransitRouterRouteEntryId"]),
			"transit_router_route_entry_name":                   object["TransitRouterRouteEntryName"],
			"transit_router_route_entry_next_hop_id":            object["TransitRouterRouteEntryNextHopId"],
			"transit_router_route_entry_next_hop_type":          object["TransitRouterRouteEntryNextHopType"],
			"transit_router_route_entry_next_hop_resource_id":   object["TransitRouterRouteEntryNextHopResourceId"],
			"transit_router_route_entry_next_hop_resource_type": object["TransitRouterRouteEntryNextHopResourceType"],
			"transit_router_route_entry_origin_resource_id":     object["TransitRouterRouteEntryOriginResourceId"],
			"transit_router_route_entry_origin_resource_type":   object["TransitRouterRouteEntryOriginResourceType"],
			"transit_router_route_entry_prefix_list_id":         object["PrefixListId"],
			"transit_router_route_entry_create_time":            object["CreateTime"],
			"transit_router_route_entry_operational_mode":       object["OperationalMode"],
			"transit_router_route_entry_tag":                    object["Tag"],
			"transit_router_route_entry_type":                   object["TransitRouterRouteEntryType"],
		}
		ids = append(ids, fmt.Sprint(object["TransitRouterRouteEntryId"]))
		names = append(names, object["TransitRouterRouteEntryName"])
		s = append(s, mapping)
	}

	d.SetId(helper.DataResourceIdHash(ids))
	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("names", names); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("entries", s); err != nil {
		return errs.WrapError(err)
	}
	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), s)
	}

	return nil
}
