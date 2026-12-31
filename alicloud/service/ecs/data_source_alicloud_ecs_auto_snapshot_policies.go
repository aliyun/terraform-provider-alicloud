package ecs

import (
	"fmt"
	"regexp"
	"sort"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	tftags "github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func dataSourceEcsAutoSnapshotPolicies() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceEcsAutoSnapshotPoliciesRead,
		Schema: map[string]*schema.Schema{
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
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Expire", "Normal"}, false),
			},
			"tags": tftags.TagsSchema(),
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"policies": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"auto_snapshot_policy_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"auto_snapshot_policy_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"association_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"copied_snapshots_retention_days": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"create_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"disk_nums": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"enable_cross_region_copy": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"record_total": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"region_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"repeat_weekdays": {
							Type:     schema.TypeList,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"retention_days": {
							Type:     schema.TypeInt,
							Computed: true,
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
						"target_copy_regions": {
							Type:     schema.TypeList,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"target_tags": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"tag_key": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"tag_value": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"time_points": {
							Type:     schema.TypeList,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"volume_nums": {
							Type:     schema.TypeInt,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceEcsAutoSnapshotPoliciesRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)

	action := "DescribeAutoSnapshotPolicyEx"
	request := make(map[string]interface{})
	request["RegionId"] = client.RegionId
	if v, ok := d.GetOk("tags"); ok {
		tags := make([]map[string]interface{}, 0)
		for key, value := range v.(map[string]interface{}) {
			tags = append(tags, map[string]interface{}{
				"Key":   key,
				"Value": value.(string),
			})
		}
		request["Tag"] = tags
	}
	request["PageSize"] = helper.PageSizeLarge
	request["PageNumber"] = 1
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
	status, statusOk := d.GetOk("status")
	var response map[string]interface{}
	var err error
	for {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
		if err != nil {
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_ecs_auto_snapshot_policies", action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)

		resp, err := jsonpath.Get("$.AutoSnapshotPolicies.AutoSnapshotPolicy", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.AutoSnapshotPolicies.AutoSnapshotPolicy", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			if nameRegex != nil {
				if !nameRegex.MatchString(fmt.Sprint(item["AutoSnapshotPolicyName"])) {
					continue
				}
			}
			if len(idsMap) > 0 {
				if _, ok := idsMap[fmt.Sprint(item["AutoSnapshotPolicyId"])]; !ok {
					continue
				}
			}
			if statusOk && status.(string) != "" && status.(string) != fmt.Sprint(item["Status"]) {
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
		repeatWeekdays := object["RepeatWeekdays"]
		if repeatWeekdays != nil {
			if repeatWeekdays, err = convert.ConvertJsonStringToList(repeatWeekdays.(string)); err != nil {
				return errs.WrapError(err)
			}
		}
		targetCopyRegions := object["TargetCopyRegions"]
		if targetCopyRegions != nil {
			if targetCopyRegions, err = convert.ConvertJsonStringToList(targetCopyRegions.(string)); err != nil {
				return errs.WrapError(err)
			}
		}
		timePoints := object["TimePoints"]
		if timePoints != nil {
			if timePoints, err = convert.ConvertJsonStringToList(timePoints.(string)); err != nil {
				return errs.WrapError(err)
			}
		}

		copied_snapshots_retention_daysVal, err := convert.FormatInt(object["CopiedSnapshotsRetentionDays"])
		if err != nil {
			return err
		}

		disk_numsVal, err := convert.FormatInt(object["DiskNums"])
		if err != nil {
			return err
		}

		retention_daysVal, err := convert.FormatInt(object["RetentionDays"])
		if err != nil {
			return err
		}

		volume_numsVal, err := convert.FormatInt(object["VolumeNums"])
		if err != nil {
			return err
		}
		mapping := map[string]interface{}{
			"id":                              fmt.Sprint(object["AutoSnapshotPolicyId"]),
			"auto_snapshot_policy_id":         fmt.Sprint(object["AutoSnapshotPolicyId"]),
			"auto_snapshot_policy_name":       object["AutoSnapshotPolicyName"],
			"name":                            object["AutoSnapshotPolicyName"],
			"association_type":                object["AssociationType"],
			"copied_snapshots_retention_days": copied_snapshots_retention_daysVal,
			"create_time":                     object["CreationTime"],
			"disk_nums":                       disk_numsVal,
			"enable_cross_region_copy":        object["EnableCrossRegionCopy"],
			"region_id":                       object["RegionId"],
			"repeat_weekdays":                 repeatWeekdays,
			"retention_days":                  retention_daysVal,
			"status":                          object["Status"],
			"target_copy_regions":             targetCopyRegions,
			"time_points":                     timePoints,
			"volume_nums":                     volume_numsVal,
		}

		tags := make(map[string]interface{})
		t, _ := jsonpath.Get("$.Tags.Tag", object)
		if t != nil {
			for _, t := range t.([]interface{}) {
				key := t.(map[string]interface{})["TagKey"].(string)
				value := t.(map[string]interface{})["TagValue"].(string)
				if !tftags.IgnoredTags(key, value) {
					tags[key] = value
				}
			}
		}
		mapping["tags"] = tags

		targetTagRaw, _ := jsonpath.Get("$.TargetTags.TargetTag", object)
		targetTagsMaps := make([]map[string]interface{}, 0)
		if targetTagRaw != nil {
			for _, targetTagChildRaw := range convert.ConvertToInterfaceArray(targetTagRaw) {
				targetTagsMap := make(map[string]interface{})
				targetTagChildRaw := targetTagChildRaw.(map[string]interface{})
				targetTagsMap["tag_key"] = targetTagChildRaw["TagKey"]
				targetTagsMap["tag_value"] = targetTagChildRaw["TagValue"]
				targetTagsMaps = append(targetTagsMaps, targetTagsMap)
			}
		}
		sort.SliceStable(targetTagsMaps, func(i, j int) bool {
			iKey := fmt.Sprint(targetTagsMaps[i]["tag_key"])
			jKey := fmt.Sprint(targetTagsMaps[j]["tag_key"])
			if iKey != jKey {
				return iKey < jKey
			}
			return fmt.Sprint(targetTagsMaps[i]["tag_value"]) < fmt.Sprint(targetTagsMaps[j]["tag_value"])
		})
		mapping["target_tags"] = targetTagsMaps

		ids = append(ids, fmt.Sprint(object["AutoSnapshotPolicyId"]))
		names = append(names, object["AutoSnapshotPolicyName"])
		s = append(s, mapping)
	}

	// record_total is the number of policies returned by this query after the
	// client-side ids/name_regex/status filters.
	for _, policy := range s {
		policy["record_total"] = len(s)
	}

	d.SetId(helper.DataResourceIdHash(ids))
	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("names", names); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("policies", s); err != nil {
		return errs.WrapError(err)
	}
	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), s)
	}

	return nil
}
