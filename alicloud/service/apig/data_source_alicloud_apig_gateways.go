// Package apig. This file is generated automatically. Please do not modify it manually, thank you!
package apig

import (
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/PaesslerAG/jsonpath"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// gatewaysScanLimitPages is the full-page budget of the ListGateways walk so a
// server whose pagination never terminates cannot loop forever. One more page
// is requested to prove a listing ending on the budget complete, and a walk
// driven by an echoed totalSize may use up to that total's pages. Reaching the
// budget means the listing cannot be completed, and the read fails instead of
// silently truncating the result.
const gatewaysScanLimitPages = 100

func DataSourceGateways() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceGatewayRead,
		Schema: map[string]*schema.Schema{
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
			},
			"name_regex": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"names": {
				Type:     schema.TypeList,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
			},
			"gateway_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"gateway_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"tags": tags.TagsSchema(),
			"gateways": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"create_from": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"create_time": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"environments": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"environment_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"alias": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"name": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"expire_time": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"gateway_edition": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"gateway_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"gateway_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"gateway_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"load_balancers": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"status": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"ipv4_addresses": {
										Type:     schema.TypeList,
										Computed: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
									"address_ip_version": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"type": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"gateway_default": {
										Type:     schema.TypeBool,
										Computed: true,
									},
									"address": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"mode": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"ports": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"port": {
													Type:     schema.TypeInt,
													Computed: true,
												},
												"protocol": {
													Type:     schema.TypeString,
													Computed: true,
												},
											},
										},
									},
									"load_balancer_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"ipv6_addresses": {
										Type:     schema.TypeList,
										Computed: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
									"address_type": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"payment_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"resource_group_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"security_group": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"security_group_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"name": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"spec": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"sub_domain_infos": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"domain_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"network_type": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"protocol": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"name": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"tags": {
							Type:     schema.TypeMap,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"target_version": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"update_time": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"vswitch": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"vswitch_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"name": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"version": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"vpc": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"vpc_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"name": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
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
									"vswitch_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"name": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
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
			"enable_details": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
		},
	}
}

func dataSourceGatewayRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)

	var objects []map[string]interface{}
	var nameRegex *regexp.Regexp
	if v, ok := d.GetOk("name_regex"); ok {
		r, err := regexp.Compile(v.(string))
		if err != nil {
			return errs.WrapError(err)
		}
		nameRegex = r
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

	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	// ListGateways
	action := fmt.Sprintf("/v1/gateways")
	var err error
	request = make(map[string]interface{})
	query = make(map[string]*string)

	if v, ok := d.GetOk("gateway_id"); ok {
		query["gatewayId"] = helper.StringPointer(v.(string))
	}

	if v, ok := d.GetOk("gateway_name"); ok {
		query["name"] = helper.StringPointer(v.(string))
	}

	if v, ok := d.GetOk("resource_group_id"); ok {
		query["resourceGroupId"] = helper.StringPointer(v.(string))
	}

	tagsFilter := make(map[string]string)
	if v, ok := d.GetOk("tags"); ok {
		for key, value := range v.(map[string]interface{}) {
			tagsFilter[key] = value.(string)
		}
	}

	runtime := util.RuntimeOptions{}
	runtime.SetAutoretry(true)
	query["pageSize"] = helper.StringPointer(strconv.Itoa(helper.PageSizeLarge))
	query["pageNumber"] = helper.StringPointer("1")
	// seen counts the unique raw gateways the server returned across pages,
	// before the local ids, name_regex and tags filters: the walk terminates on
	// the server's own totals, so the count must measure distinct objects the
	// server delivered, not repeated page entries.
	seen := 0
	seenGatewayIDs := make(map[string]struct{})
	// The echoed signals are retained across pages: a later page that omits them
	// must not fall back to the requested page size while an earlier page already
	// reported that the walk is incomplete, and a later page cannot raise the
	// echoed page size a short-page decision is measured against.
	knownTotalSize, knownPageSize := 0, 0
	hasKnownTotalSize := false
	maxTotalSize := 0
	for pageNumber := 1; ; pageNumber++ {
		query["pageNumber"] = helper.StringPointer(strconv.Itoa(pageNumber))
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
			response, err = client.RoaGet("APIG", "2024-03-27", action, query, nil, nil)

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

		resp, _ := jsonpath.Get("$.data.items[*]", response)

		result, _ := resp.([]interface{})
		// Count only gateways not already returned by an earlier page, and drop
		// repeats: a server that repeats or overlaps a page must not inflate the
		// progress count toward totalSize or publish duplicate objects. A page
		// that adds no new gateway while the walk still has room left fails the
		// read below as non-advancing pagination. An entry without a gatewayId
		// has no stable identity to deduplicate or publish, so it fails the read
		// instead of synthesizing a key or publishing "<nil>".
		newItems := 0
		pageGatewayIDs := make(map[string]struct{}, len(result))
		for _, v := range result {
			item := v.(map[string]interface{})
			gatewayID, ok := item["gatewayId"].(string)
			if !ok || gatewayID == "" {
				return errs.WrapErrorf(
					fmt.Errorf("page %d of the gateway listing returned an entry without a gatewayId, so the listing cannot be deduplicated or published", pageNumber),
					errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			if _, dup := seenGatewayIDs[gatewayID]; dup {
				continue
			}
			if _, dup := pageGatewayIDs[gatewayID]; dup {
				continue
			}
			pageGatewayIDs[gatewayID] = struct{}{}
			seenGatewayIDs[gatewayID] = struct{}{}
			newItems++
			if nameRegex != nil && !nameRegex.MatchString(fmt.Sprint(item["name"])) {
				continue
			}
			if len(idsMap) > 0 {
				if _, ok := idsMap[gatewayID]; !ok {
					continue
				}
			}
			if len(tagsFilter) > 0 {
				itemTags := tags.TagsToMap(item["tags"])
				matched := true
				for key, value := range tagsFilter {
					if v, ok := itemTags[key]; !ok || v != value {
						matched = false
						break
					}
				}
				if !matched {
					continue
				}
			}
			objects = append(objects, item)
		}
		seen += newItems

		// totalSize is the server's own count of the raw gateways the query
		// matches at the time of the page. The walk tracks the largest total any
		// page echoed so a collection shrinking between pages keeps walking while
		// that total still has room left, and stops when a page echoes a total
		// equal to the distinct gateways already delivered. When the collection
		// shrinks below what has been delivered, the remaining pages either reach
		// the largest echoed total or stop advancing, which converges on the
		// delivered items instead of failing the read. The echoed page size keeps
		// the smallest value seen, so a later larger echo cannot let a short page
		// end the walk early.
		totalSize, hasTotalSize, echoedPageSize := gatewayPageSignal(response)
		if hasTotalSize {
			knownTotalSize = totalSize
			hasKnownTotalSize = true
			if totalSize > maxTotalSize {
				maxTotalSize = totalSize
			}
		}
		if echoedPageSize > 0 && (knownPageSize == 0 || echoedPageSize < knownPageSize) {
			knownPageSize = echoedPageSize
		}

		// The walk ends on the completeness signals the ListGateways contract
		// echoes in data: totalSize is the server's own count of the raw gateways
		// the query matches, so reaching the largest echoed total, or a page that
		// echoes the count already delivered, ends the walk. A page that returns
		// no items, or only gateways already returned, while the current total
		// still has room left means the pagination is not advancing, which fails
		// the read instead of publishing a partial result as the whole listing;
		// once the echoed total shrank to what has been delivered, such a page
		// instead converges on the delivered items. Signals seen on an earlier
		// page stay in effect when a later page omits them. Without totalSize,
		// the echoed data.pageSize tells whether the page was short for the size
		// the server actually used; only a response set that echoes neither
		// signal falls back to comparing the page length with the requested size,
		// where a short page is the last page.
		if hasKnownTotalSize {
			if seen >= maxTotalSize {
				break
			}
			if hasTotalSize && totalSize == seen {
				break
			}
			if len(result) == 0 {
				if knownTotalSize <= seen {
					break
				}
				return errs.WrapErrorf(
					fmt.Errorf("the server reports %d gateways for the query but page %d returned no items, so the listing cannot be completed and the read refuses to publish a partial result", knownTotalSize, pageNumber),
					errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			if newItems == 0 {
				if knownTotalSize <= seen {
					break
				}
				return errs.WrapErrorf(
					fmt.Errorf("page %d of the gateway listing returned no new gateways while %d of %d have been collected, so the pagination is not advancing and the read refuses to publish a partial result", pageNumber, seen, knownTotalSize),
					errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		} else if knownPageSize > 0 {
			if len(result) < knownPageSize {
				break
			}
			if newItems == 0 {
				return errs.WrapErrorf(
					fmt.Errorf("page %d of the gateway listing returned no new gateways, so the pagination is not advancing and the read refuses to publish a partial result", pageNumber),
					errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		} else {
			if len(result) < helper.PageSizeLarge {
				break
			}
			if newItems == 0 {
				return errs.WrapErrorf(
					fmt.Errorf("page %d of the gateway listing returned no new gateways, so the pagination is not advancing and the read refuses to publish a partial result", pageNumber),
					errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}
		// The walk may request one proof page beyond maxPages; it is over the
		// scan limit only when that proof page still would not end the walk.
		maxPages := gatewaysScanLimitPages + 1
		if hasKnownTotalSize && maxTotalSize > maxPages {
			maxPages = maxTotalSize
		}
		if pageNumber > maxPages {
			return errs.WrapErrorf(
				fmt.Errorf("the gateways of this account span more than %d pages, which is beyond the scan limit, so the listing cannot be completed and the read refuses to silently truncate it", maxPages),
				errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	ids := make([]string, 0)
	names := make([]interface{}, 0)
	s := make([]map[string]interface{}, 0)
	for _, objectRaw := range objects {
		mapping := map[string]interface{}{}

		mapping["id"] = fmt.Sprint(objectRaw["gatewayId"])

		mapping["create_from"] = objectRaw["createFrom"]
		mapping["create_time"] = objectRaw["createTimestamp"]
		mapping["expire_time"] = objectRaw["expireTimestamp"]
		mapping["gateway_edition"] = objectRaw["gatewayEdition"]
		mapping["gateway_name"] = objectRaw["name"]
		mapping["gateway_type"] = objectRaw["gatewayType"]
		mapping["payment_type"] = convertApigGatewaydatachargeTypeResponse(objectRaw["chargeType"])
		mapping["resource_group_id"] = objectRaw["resourceGroupId"]
		mapping["spec"] = objectRaw["spec"]
		mapping["status"] = objectRaw["status"]
		mapping["target_version"] = objectRaw["targetVersion"]
		mapping["update_time"] = objectRaw["updateTimestamp"]
		mapping["version"] = objectRaw["version"]
		mapping["gateway_id"] = objectRaw["gatewayId"]

		loadBalancersRaw := objectRaw["loadBalancers"]
		loadBalancersMaps := make([]map[string]interface{}, 0)
		if loadBalancersRaw != nil {
			for _, loadBalancersChildRaw := range convert.ConvertToInterfaceArray(loadBalancersRaw) {
				loadBalancersMap := make(map[string]interface{})
				loadBalancersChildRaw := loadBalancersChildRaw.(map[string]interface{})
				loadBalancersMap["address"] = loadBalancersChildRaw["address"]
				loadBalancersMap["address_ip_version"] = loadBalancersChildRaw["addressIpVersion"]
				loadBalancersMap["address_type"] = loadBalancersChildRaw["addressType"]
				loadBalancersMap["gateway_default"] = loadBalancersChildRaw["gatewayDefault"]
				loadBalancersMap["load_balancer_id"] = loadBalancersChildRaw["loadBalancerId"]
				loadBalancersMap["mode"] = loadBalancersChildRaw["mode"]
				loadBalancersMap["status"] = loadBalancersChildRaw["status"]
				loadBalancersMap["type"] = loadBalancersChildRaw["type"]

				ipv4AddressesRaw := make([]interface{}, 0)
				if loadBalancersChildRaw["ipv4Addresses"] != nil {
					ipv4AddressesRaw = convert.ConvertToInterfaceArray(loadBalancersChildRaw["ipv4Addresses"])
				}

				loadBalancersMap["ipv4_addresses"] = ipv4AddressesRaw
				ipv6AddressesRaw := make([]interface{}, 0)
				if loadBalancersChildRaw["ipv6Addresses"] != nil {
					ipv6AddressesRaw = convert.ConvertToInterfaceArray(loadBalancersChildRaw["ipv6Addresses"])
				}

				loadBalancersMap["ipv6_addresses"] = ipv6AddressesRaw
				portsRaw := loadBalancersChildRaw["ports"]
				portsMaps := make([]map[string]interface{}, 0)
				if portsRaw != nil {
					for _, portsChildRaw := range convert.ConvertToInterfaceArray(portsRaw) {
						portsMap := make(map[string]interface{})
						portsChildRaw := portsChildRaw.(map[string]interface{})
						portsMap["port"] = portsChildRaw["port"]
						portsMap["protocol"] = portsChildRaw["protocol"]

						portsMaps = append(portsMaps, portsMap)
					}
				}
				loadBalancersMap["ports"] = portsMaps
				loadBalancersMaps = append(loadBalancersMaps, loadBalancersMap)
			}
		}
		mapping["load_balancers"] = loadBalancersMaps
		securityGroupMaps := make([]map[string]interface{}, 0)
		securityGroupMap := make(map[string]interface{})
		securityGroupRaw := make(map[string]interface{})
		if objectRaw["securityGroup"] != nil {
			securityGroupRaw = objectRaw["securityGroup"].(map[string]interface{})
		}
		if len(securityGroupRaw) > 0 {
			securityGroupMap["name"] = securityGroupRaw["name"]
			securityGroupMap["security_group_id"] = securityGroupRaw["securityGroupId"]

			securityGroupMaps = append(securityGroupMaps, securityGroupMap)
		}
		mapping["security_group"] = securityGroupMaps
		subDomainInfosRaw := objectRaw["subDomainInfos"]
		subDomainInfosMaps := make([]map[string]interface{}, 0)
		if subDomainInfosRaw != nil {
			for _, subDomainInfosChildRaw := range convert.ConvertToInterfaceArray(subDomainInfosRaw) {
				subDomainInfosMap := make(map[string]interface{})
				subDomainInfosChildRaw := subDomainInfosChildRaw.(map[string]interface{})
				subDomainInfosMap["domain_id"] = subDomainInfosChildRaw["domainId"]
				subDomainInfosMap["name"] = subDomainInfosChildRaw["name"]
				subDomainInfosMap["network_type"] = subDomainInfosChildRaw["networkType"]
				subDomainInfosMap["protocol"] = subDomainInfosChildRaw["protocol"]

				subDomainInfosMaps = append(subDomainInfosMaps, subDomainInfosMap)
			}
		}
		mapping["sub_domain_infos"] = subDomainInfosMaps
		tagsMaps := objectRaw["tags"]
		mapping["tags"] = tags.TagsToMap(tagsMaps)
		vpcMaps := make([]map[string]interface{}, 0)
		vpcMap := make(map[string]interface{})
		vpcRaw := make(map[string]interface{})
		if objectRaw["vpc"] != nil {
			vpcRaw = objectRaw["vpc"].(map[string]interface{})
		}
		if len(vpcRaw) > 0 {
			vpcMap["name"] = vpcRaw["name"]
			vpcMap["vpc_id"] = vpcRaw["vpcId"]

			vpcMaps = append(vpcMaps, vpcMap)
		}
		mapping["vpc"] = vpcMaps
		zonesRaw := objectRaw["zones"]
		zonesMaps := make([]map[string]interface{}, 0)
		if zonesRaw != nil {
			for _, zonesChildRaw := range convert.ConvertToInterfaceArray(zonesRaw) {
				zonesMap := make(map[string]interface{})
				zonesChildRaw := zonesChildRaw.(map[string]interface{})
				zonesMap["name"] = zonesChildRaw["name"]
				zonesMap["zone_id"] = zonesChildRaw["zoneId"]

				vSwitchRawObj, _ := jsonpath.Get("$.vSwitch", zonesChildRaw)
				vSwitchRaw := make(map[string]interface{})
				if vSwitchRawObj != nil {
					vSwitchRaw = vSwitchRawObj.(map[string]interface{})
				}
				zonesMap["vswitch_id"] = vSwitchRaw["vSwitchId"]

				zonesMaps = append(zonesMaps, zonesMap)
			}
		}
		mapping["zones"] = zonesMaps

		if detailedEnabled := d.Get("enable_details"); !detailedEnabled.(bool) {
			ids = append(ids, fmt.Sprint(mapping["id"]))
			names = append(names, objectRaw["name"])
			s = append(s, mapping)
			continue
		}

		id := fmt.Sprint(objectRaw["gatewayId"])
		mapping, err = dataSourceGatewayReadDescription(d, id, mapping, meta)
		if err != nil {
			return errs.WrapError(err)
		}

		ids = append(ids, fmt.Sprint(mapping["id"]))
		names = append(names, objectRaw["name"])
		s = append(s, mapping)
	}

	d.SetId(helper.DataResourceIdHash(ids))
	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("names", names); err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("gateways", s); err != nil {
		return errs.WrapError(err)
	}

	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), s)
	}
	return nil
}

func dataSourceGatewayReadDescription(d *schema.ResourceData, id string, object map[string]interface{}, meta interface{}) (map[string]interface{}, error) {
	client := meta.(*client.AliyunClient)

	apigServiceV2 := NewService(client)
	getResp, err := apigServiceV2.DescribeApigGateway(id)
	if err != nil {
		return nil, errs.WrapError(err)
	}

	// Merge additional fields from Get API response to mapping
	// Reuse the response mapping template from Resource's read function
	mapping := object
	objectRaw := getResp

	mapping["create_from"] = objectRaw["createFrom"]
	mapping["create_time"] = objectRaw["createTimestamp"]
	mapping["expire_time"] = objectRaw["expireTimestamp"]
	mapping["gateway_edition"] = objectRaw["gatewayEdition"]
	mapping["gateway_name"] = objectRaw["name"]
	mapping["gateway_type"] = objectRaw["gatewayType"]
	mapping["payment_type"] = convertApigGatewaydatachargeTypeResponse(objectRaw["chargeType"])
	mapping["resource_group_id"] = objectRaw["resourceGroupId"]
	mapping["spec"] = objectRaw["spec"]
	mapping["status"] = objectRaw["status"]
	mapping["target_version"] = objectRaw["targetVersion"]
	mapping["update_time"] = objectRaw["updateTimestamp"]
	mapping["version"] = objectRaw["version"]
	mapping["gateway_id"] = objectRaw["gatewayId"]

	environmentsRaw := objectRaw["environments"]
	environmentsMaps := make([]map[string]interface{}, 0)
	if environmentsRaw != nil {
		for _, environmentsChildRaw := range convert.ConvertToInterfaceArray(environmentsRaw) {
			environmentsMap := make(map[string]interface{})
			environmentsChildRaw := environmentsChildRaw.(map[string]interface{})
			environmentsMap["alias"] = environmentsChildRaw["alias"]
			environmentsMap["environment_id"] = environmentsChildRaw["environmentId"]
			environmentsMap["name"] = environmentsChildRaw["name"]

			environmentsMaps = append(environmentsMaps, environmentsMap)
		}
	}
	mapping["environments"] = environmentsMaps
	loadBalancersRaw := objectRaw["loadBalancers"]
	loadBalancersMaps := make([]map[string]interface{}, 0)
	if loadBalancersRaw != nil {
		for _, loadBalancersChildRaw := range convert.ConvertToInterfaceArray(loadBalancersRaw) {
			loadBalancersMap := make(map[string]interface{})
			loadBalancersChildRaw := loadBalancersChildRaw.(map[string]interface{})
			loadBalancersMap["address"] = loadBalancersChildRaw["address"]
			loadBalancersMap["address_ip_version"] = loadBalancersChildRaw["addressIpVersion"]
			loadBalancersMap["address_type"] = loadBalancersChildRaw["addressType"]
			loadBalancersMap["gateway_default"] = loadBalancersChildRaw["gatewayDefault"]
			loadBalancersMap["load_balancer_id"] = loadBalancersChildRaw["loadBalancerId"]
			loadBalancersMap["mode"] = loadBalancersChildRaw["mode"]
			loadBalancersMap["status"] = loadBalancersChildRaw["status"]
			loadBalancersMap["type"] = loadBalancersChildRaw["type"]

			ipv4AddressesRaw := make([]interface{}, 0)
			if loadBalancersChildRaw["ipv4Addresses"] != nil {
				ipv4AddressesRaw = convert.ConvertToInterfaceArray(loadBalancersChildRaw["ipv4Addresses"])
			}

			loadBalancersMap["ipv4_addresses"] = ipv4AddressesRaw
			ipv6AddressesRaw := make([]interface{}, 0)
			if loadBalancersChildRaw["ipv6Addresses"] != nil {
				ipv6AddressesRaw = convert.ConvertToInterfaceArray(loadBalancersChildRaw["ipv6Addresses"])
			}

			loadBalancersMap["ipv6_addresses"] = ipv6AddressesRaw
			portsRaw := loadBalancersChildRaw["ports"]
			portsMaps := make([]map[string]interface{}, 0)
			if portsRaw != nil {
				for _, portsChildRaw := range convert.ConvertToInterfaceArray(portsRaw) {
					portsMap := make(map[string]interface{})
					portsChildRaw := portsChildRaw.(map[string]interface{})
					portsMap["port"] = portsChildRaw["port"]
					portsMap["protocol"] = portsChildRaw["protocol"]

					portsMaps = append(portsMaps, portsMap)
				}
			}
			loadBalancersMap["ports"] = portsMaps
			loadBalancersMaps = append(loadBalancersMaps, loadBalancersMap)
		}
	}
	mapping["load_balancers"] = loadBalancersMaps
	securityGroupMaps := make([]map[string]interface{}, 0)
	securityGroupMap := make(map[string]interface{})
	securityGroupRaw := make(map[string]interface{})
	if objectRaw["securityGroup"] != nil {
		securityGroupRaw = objectRaw["securityGroup"].(map[string]interface{})
	}
	if len(securityGroupRaw) > 0 {
		securityGroupMap["name"] = securityGroupRaw["name"]
		securityGroupMap["security_group_id"] = securityGroupRaw["securityGroupId"]

		securityGroupMaps = append(securityGroupMaps, securityGroupMap)
	}
	mapping["security_group"] = securityGroupMaps
	tagsMaps := objectRaw["tags"]
	mapping["tags"] = tags.TagsToMap(tagsMaps)
	vSwitchMaps := make([]map[string]interface{}, 0)
	vSwitchMap := make(map[string]interface{})
	vSwitchRaw := make(map[string]interface{})
	if objectRaw["vSwitch"] != nil {
		vSwitchRaw = objectRaw["vSwitch"].(map[string]interface{})
	}
	if len(vSwitchRaw) > 0 {
		vSwitchMap["name"] = vSwitchRaw["name"]
		vSwitchMap["vswitch_id"] = vSwitchRaw["vSwitchId"]

		vSwitchMaps = append(vSwitchMaps, vSwitchMap)
	}
	mapping["vswitch"] = vSwitchMaps
	vpcMaps := make([]map[string]interface{}, 0)
	vpcMap := make(map[string]interface{})
	vpcRaw := make(map[string]interface{})
	if objectRaw["vpc"] != nil {
		vpcRaw = objectRaw["vpc"].(map[string]interface{})
	}
	if len(vpcRaw) > 0 {
		vpcMap["name"] = vpcRaw["name"]
		vpcMap["vpc_id"] = vpcRaw["vpcId"]

		vpcMaps = append(vpcMaps, vpcMap)
	}
	mapping["vpc"] = vpcMaps
	zonesRaw := objectRaw["zones"]
	zonesMaps := make([]map[string]interface{}, 0)
	if zonesRaw != nil {
		for _, zonesChildRaw := range convert.ConvertToInterfaceArray(zonesRaw) {
			zonesMap := make(map[string]interface{})
			zonesChildRaw := zonesChildRaw.(map[string]interface{})
			zonesMap["name"] = zonesChildRaw["name"]
			zonesMap["zone_id"] = zonesChildRaw["zoneId"]

			vSwitchRawObj, _ := jsonpath.Get("$.vSwitch", zonesChildRaw)
			vSwitchRaw := make(map[string]interface{})
			if vSwitchRawObj != nil {
				vSwitchRaw = vSwitchRawObj.(map[string]interface{})
			}
			zonesMap["vswitch_id"] = vSwitchRaw["vSwitchId"]

			zonesMaps = append(zonesMaps, zonesMap)
		}
	}
	mapping["zones"] = zonesMaps

	return mapping, nil
}

// gatewayPageSignal reads the pagination completeness signals the ListGateways
// contract echoes in data: totalSize, the total number of raw items the query
// matches, and pageSize, the page size the server actually honored. totalSize
// may explicitly echo 0 when the query currently matches nothing; pageSize must
// be positive. A missing or non-numeric value falls back to other signals.
func gatewayPageSignal(response map[string]interface{}) (totalSize int, hasTotalSize bool, echoedPageSize int) {
	data, ok := response["data"].(map[string]interface{})
	if !ok {
		return 0, false, 0
	}
	if v, ok := operationInt64(data["totalSize"]); ok && v >= 0 {
		totalSize = int(v)
		hasTotalSize = true
	}
	if v, ok := operationInt64(data["pageSize"]); ok && v > 0 {
		echoedPageSize = int(v)
	}
	return totalSize, hasTotalSize, echoedPageSize
}
