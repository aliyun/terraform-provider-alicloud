package vpc

import (
	"fmt"
	"regexp"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func DataSourceAliCloudVpcRouteTargetGroups() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAliCloudVpcRouteTargetGroupRead,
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
			"ip_version": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"IPv4", "DualStack"}, false),
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"route_target_group_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"route_target_member_list": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"member_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"member_type": {
							Type:     schema.TypeString,
							Required: true,
						},
						"enable_status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"health_check_status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"weight": {
							Type:     schema.TypeInt,
							Required: true,
						},
					},
				},
			},
			"tags": {
				Type:     schema.TypeMap,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"groups": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"config_mode": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"create_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"ip_version": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"region_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"resource_group_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"route_target_group_description": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"route_target_group_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"route_target_group_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						// route_target_member_list is a datasource OUTPUT: every nested
						// field is Computed. terraform-plugin-sdk v1's HashResource
						// (the default Set func) only hashes Required/Optional fields and
						// SKIPS Computed ones (helper/schema/serialize.go), so a TypeSet
						// whose Elem resource is all-Computed hashes every element to the
						// same empty value and deduplicates N members down to 1. TypeList
						// preserves all elements (no hashing), which is the correct shape
						// for a read-only datasource output; the API returns the members in
						// a stable order. The resource keeps TypeSet because its
						// member_id/member_type/weight are Required (hashed, distinct).
						"route_target_member_list": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"member_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"member_type": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"enable_status": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"health_check_status": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"weight": {
										Type:     schema.TypeInt,
										Computed: true,
									},
								},
							},
						},
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"tags": {
							Type:     schema.TypeMap,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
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

func dataSourceAliCloudVpcRouteTargetGroupRead(d *schema.ResourceData, meta interface{}) error {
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
	var query map[string]interface{}
	action := "ListRouteTargetGroups"
	var err error
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)
	if v, ok := d.GetOk("route_target_group_id"); ok {
		request["RouteTargetGroupIds.1"] = v
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}
	if v, ok := d.GetOk("ip_version"); ok {
		request["IpVersion"] = v
	}
	routeTargetMemberListMemberIdJsonPath, err := jsonpath.Get("$.member_id", d.Get("route_target_member_list"))
	if err == nil {
		request["MemberId"] = convert.ConvertToInterfaceArray(routeTargetMemberListMemberIdJsonPath)
	}

	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request["Tags"] = tagsMap
	}

	request["VpcId"] = d.Get("vpc_id")
	request["MaxResults"] = helper.PageSizeLarge
	for {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
			response, err = client.RpcPost("Vpc", "2016-04-28", action, query, request, true)
			request["ClientToken"] = helper.BuildClientToken(action)

			if err != nil {
				if errs.IsExpectedErrors(err, []string{"TaskConflict"}) || helper.NeedRetry(err) {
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

		routeTargetGroupsRaw, ok := response["RouteTargetGroups"]
		if !ok {
			return errs.WrapErrorf(errs.Error("RouteTargetGroups is missing from the %s response", action), errs.FailedGetAttributeMsg, action, "$.RouteTargetGroups", response)
		}
		result, ok := routeTargetGroupsRaw.([]interface{})
		if !ok {
			return errs.WrapErrorf(errs.Error("unexpected %T for RouteTargetGroups in the %s response, expected an array", routeTargetGroupsRaw, action), errs.FailedGetAttributeMsg, action, "$.RouteTargetGroups", response)
		}
		for _, v := range result {
			item, ok := v.(map[string]interface{})
			if !ok {
				return errs.WrapErrorf(errs.Error("unexpected %T for a RouteTargetGroups element in the %s response, expected an object", v, action), errs.FailedGetAttributeMsg, action, "$.RouteTargetGroups", response)
			}
			if nameRegex != nil && !nameRegex.MatchString(fmt.Sprint(item["RouteTargetGroupName"])) {
				continue
			}
			if len(idsMap) > 0 {
				if _, ok := idsMap[fmt.Sprint(item["RouteTargetGroupId"])]; !ok {
					continue
				}
			}
			objects = append(objects, item)
		}

		nextTokenRaw, ok := response["NextToken"]
		if !ok {
			break
		}
		nextToken, ok := nextTokenRaw.(string)
		if !ok {
			return errs.WrapErrorf(errs.Error("unexpected %T for NextToken in the %s response, expected a string", nextTokenRaw, action), errs.FailedGetAttributeMsg, action, "$.NextToken", response)
		}
		if nextToken == "" {
			break
		}
		request["NextToken"] = nextToken
	}

	ids := make([]string, 0)
	names := make([]interface{}, 0)
	s := make([]map[string]interface{}, 0)
	for _, objectRaw := range objects {
		mapping := map[string]interface{}{}

		mapping["id"] = objectRaw["RouteTargetGroupId"]

		mapping["config_mode"] = objectRaw["ConfigMode"]
		mapping["create_time"] = objectRaw["CreateTime"]
		mapping["ip_version"] = objectRaw["IpVersion"]
		// ListRouteTargetGroups does not return RegionId (it documents it but
		// the backend omits it). A route target group is regional and is always
		// queried in the client's region, so derive region_id from the client
		// rather than leaving it empty.
		mapping["region_id"] = client.RegionId
		mapping["resource_group_id"] = objectRaw["ResourceGroupId"]
		mapping["route_target_group_description"] = objectRaw["RouteTargetGroupDescription"]
		mapping["route_target_group_name"] = objectRaw["RouteTargetGroupName"]
		mapping["status"] = objectRaw["Status"]
		mapping["vpc_id"] = objectRaw["VpcId"]
		mapping["route_target_group_id"] = objectRaw["RouteTargetGroupId"]

		routeTargetMemberListRaw := objectRaw["RouteTargetMemberList"]
		routeTargetMemberListMaps := make([]map[string]interface{}, 0)
		if routeTargetMemberListRaw != nil {
			for _, routeTargetMemberListChildRaw := range convert.ConvertToInterfaceArray(routeTargetMemberListRaw) {
				routeTargetMemberListMap := make(map[string]interface{})
				routeTargetMemberListChildRaw := routeTargetMemberListChildRaw.(map[string]interface{})
				routeTargetMemberListMap["enable_status"] = routeTargetMemberListChildRaw["EnableStatus"]
				routeTargetMemberListMap["health_check_status"] = routeTargetMemberListChildRaw["HealthCheckStatus"]
				routeTargetMemberListMap["member_id"] = routeTargetMemberListChildRaw["MemberId"]
				routeTargetMemberListMap["member_type"] = routeTargetMemberListChildRaw["MemberType"]
				routeTargetMemberListMap["weight"] = routeTargetMemberListChildRaw["Weight"]

				routeTargetMemberListMaps = append(routeTargetMemberListMaps, routeTargetMemberListMap)
			}
		}
		mapping["route_target_member_list"] = routeTargetMemberListMaps
		tagsMaps := objectRaw["Tags"]
		mapping["tags"] = tags.TagsToMap(tagsMaps)

		ids = append(ids, fmt.Sprint(mapping["id"]))
		names = append(names, objectRaw["RouteTargetGroupName"])
		s = append(s, mapping)
	}

	d.SetId(helper.DataResourceIdHash(ids))
	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("names", names); err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("groups", s); err != nil {
		return errs.WrapError(err)
	}

	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), s)
	}
	return nil
}
