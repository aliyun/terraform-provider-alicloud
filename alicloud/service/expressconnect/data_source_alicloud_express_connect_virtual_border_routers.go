package expressconnect

import (
	"fmt"
	"regexp"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func dataSourceAlicloudExpressConnectVirtualBorderRouters() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlicloudExpressConnectVirtualBorderRoutersRead,
		Schema: map[string]*schema.Schema{
			"filter": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"key": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"values": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Schema{
								Type: schema.TypeString,
							},
						},
					},
				},
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"active", "deleting", "recovering", "terminated", "terminating", "unconfirmed"}, false),
			},
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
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
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"tags": {
				Type:     schema.TypeMap,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"routers": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"access_point_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"activation_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"circuit_code": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"cloud_box_instance_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"create_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"description": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"detect_multiplier": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"ecc_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"enable_ipv6": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"local_gateway_ip": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"local_ipv6_gateway_ip": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"min_rx_interval": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"min_tx_interval": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"payment_vbr_expire_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"peer_gateway_ip": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"peer_ipv6_gateway_ip": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"peering_ipv6_subnet_mask": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"peering_subnet_mask": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"physical_connection_business_status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"physical_connection_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"physical_connection_owner_uid": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"physical_connection_status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"recovery_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"route_table_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"termination_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"virtual_border_router_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"virtual_border_router_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"vlan_id": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"vlan_interface_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"tags": {
							Type:     schema.TypeMap,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
					},
				},
			},
		},
	}
}

func dataSourceAlicloudExpressConnectVirtualBorderRoutersRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)

	action := "DescribeVirtualBorderRouters"
	request := make(map[string]interface{})
	if v, ok := d.GetOk("filter"); ok {
		for filterPtr, filter := range v.([]interface{}) {
			filterArg := filter.(map[string]interface{})
			request[fmt.Sprintf("Filter.%d.Key", filterPtr+1)] = filterArg["key"]
			for valuePtr, value := range filterArg["values"].([]interface{}) {
				request[fmt.Sprintf("Filter.%d.Value.%d", filterPtr+1, valuePtr+1)] = value
			}
		}
	}
	if v, ok := d.GetOk("tags"); ok {
		tagList := make([]map[string]interface{}, 0)
		for key, value := range v.(map[string]interface{}) {
			tagList = append(tagList, map[string]interface{}{
				"Key":   key,
				"Value": value.(string),
			})
		}
		request = tags.ExpandTagsToMapWithTags(request, tagList)
	}
	request["RegionId"] = client.RegionId
	request["PageSize"] = helper.PageSizeLarge
	request["PageNumber"] = 1
	var objects []map[string]interface{}
	var virtualBorderRouterNameRegex *regexp.Regexp
	if v, ok := d.GetOk("name_regex"); ok {
		r, err := regexp.Compile(v.(string))
		if err != nil {
			return errs.WrapError(err)
		}
		virtualBorderRouterNameRegex = r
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
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_express_connect_virtual_border_routers", action, errs.AlibabaCloudSdkGoERROR)
		}
		resp, err := jsonpath.Get("$.VirtualBorderRouterSet.VirtualBorderRouterType", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.VirtualBorderRouterSet.VirtualBorderRouterType", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			if virtualBorderRouterNameRegex != nil && !virtualBorderRouterNameRegex.MatchString(fmt.Sprint(item["Name"])) {
				continue
			}
			if len(idsMap) > 0 {
				if _, ok := idsMap[fmt.Sprint(item["VbrId"])]; !ok {
					continue
				}
			}
			if statusOk && status.(string) != "" && status.(string) != item["Status"].(string) {
				continue
			}
			objects = append(objects, item)
		}
		if len(result) < helper.PageSizeLarge {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}
	ids := make([]string, 0)
	names := make([]interface{}, 0)
	s := make([]map[string]interface{}, 0)
	for _, object := range objects {

		detect_multiplierVal, err := convert.FormatInt(object["DetectMultiplier"])
		if err != nil {
			return err
		}

		min_rx_intervalVal, err := convert.FormatInt(object["MinRxInterval"])
		if err != nil {
			return err
		}
		min_tx_intervalVal, err := convert.FormatInt(object["MinTxInterval"])
		if err != nil {
			return err
		}

		vlan_idVal, err := convert.FormatInt(object["VlanId"])
		if err != nil {
			return err
		}
		mapping := map[string]interface{}{
			"access_point_id":                     object["AccessPointId"],
			"activation_time":                     object["ActivationTime"],
			"circuit_code":                        object["CircuitCode"],
			"cloud_box_instance_id":               object["CloudBoxInstanceId"],
			"create_time":                         object["CreationTime"],
			"description":                         object["Description"],
			"detect_multiplier":                   detect_multiplierVal,
			"ecc_id":                              object["EccId"],
			"enable_ipv6":                         object["EnableIpv6"],
			"local_gateway_ip":                    object["LocalGatewayIp"],
			"local_ipv6_gateway_ip":               object["LocalIpv6GatewayIp"],
			"min_rx_interval":                     min_rx_intervalVal,
			"min_tx_interval":                     min_tx_intervalVal,
			"payment_vbr_expire_time":             object["PConnVbrExpireTime"],
			"peer_gateway_ip":                     object["PeerGatewayIp"],
			"peer_ipv6_gateway_ip":                object["PeerIpv6GatewayIp"],
			"peering_ipv6_subnet_mask":            object["PeeringIpv6SubnetMask"],
			"peering_subnet_mask":                 object["PeeringSubnetMask"],
			"physical_connection_business_status": object["PhysicalConnectionBusinessStatus"],
			"physical_connection_id":              object["PhysicalConnectionId"],
			"physical_connection_owner_uid":       object["PhysicalConnectionOwnerUid"],
			"physical_connection_status":          object["PhysicalConnectionStatus"],
			"recovery_time":                       object["RecoveryTime"],
			"route_table_id":                      object["RouteTableId"],
			"status":                              object["Status"],
			"termination_time":                    object["TerminationTime"],
			"type":                                object["Type"],
			"id":                                  fmt.Sprint(object["VbrId"]),
			"virtual_border_router_id":            fmt.Sprint(object["VbrId"]),
			"virtual_border_router_name":          object["Name"],
			"vlan_id":                             vlan_idVal,
			"vlan_interface_id":                   object["VlanInterfaceId"],
		}
		tagsMaps, _ := jsonpath.Get("$.Tags.Tags", object)
		mapping["tags"] = tags.TagsToMap(tagsMaps)
		ids = append(ids, fmt.Sprint(mapping["id"]))
		names = append(names, object["Name"])
		s = append(s, mapping)
	}

	d.SetId(helper.DataResourceIdHash(ids))
	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("names", names); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("routers", s); err != nil {
		return errs.WrapError(err)
	}
	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), s)
	}

	return nil
}
