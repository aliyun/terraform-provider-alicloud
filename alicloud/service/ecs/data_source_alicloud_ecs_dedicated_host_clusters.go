package ecs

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
	tftags "github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func dataSourceEcsDedicatedHostClusters() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceEcsDedicatedHostClustersRead,
		Schema: map[string]*schema.Schema{
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
			},
			"dedicated_host_cluster_ids": {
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
			"dedicated_host_cluster_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"zone_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"tags": tftags.TagsSchema(),
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"clusters": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"dedicated_host_cluster_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"dedicated_host_cluster_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"description": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"resource_group_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"tags": {
							Type:     schema.TypeMap,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"zone_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"dedicated_host_ids": {
							Type:     schema.TypeList,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"dedicated_host_cluster_capacity": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"total_memory": {
										Type:     schema.TypeInt,
										Computed: true,
									},
									"available_memory": {
										Type:     schema.TypeInt,
										Computed: true,
									},
									"available_vcpus": {
										Type:     schema.TypeInt,
										Computed: true,
									},
									"total_vcpus": {
										Type:     schema.TypeInt,
										Computed: true,
									},
									"local_storage_capacities": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"available_disk": {
													Type:     schema.TypeInt,
													Computed: true,
												},
												"data_disk_category": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"total_disk": {
													Type:     schema.TypeInt,
													Computed: true,
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func dataSourceEcsDedicatedHostClustersRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)

	action := "DescribeDedicatedHostClusters"
	request := make(map[string]interface{})
	if v, ok := d.GetOk("dedicated_host_cluster_ids"); ok {
		request["DedicatedHostClusterIds"] = convert.ConvertListToJsonString(v.([]interface{}))
	}
	if v, ok := d.GetOk("dedicated_host_cluster_name"); ok {
		request["DedicatedHostClusterName"] = v
	}
	request["RegionId"] = client.RegionId
	if v, ok := d.GetOk("zone_id"); ok {
		request["ZoneId"] = v
	}
	request["PageSize"] = helper.PageSizeLarge
	request["PageNumber"] = 1
	var objects []map[string]interface{}
	var dedicatedHostClusterNameRegex *regexp.Regexp
	if v, ok := d.GetOk("name_regex"); ok {
		r, err := regexp.Compile(v.(string))
		if err != nil {
			return errs.WrapError(err)
		}
		dedicatedHostClusterNameRegex = r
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
	tagsMap := make(map[string]interface{})
	if v, ok := d.GetOk("tags"); ok && len(v.(map[string]interface{})) > 0 {
		tagsMap = v.(map[string]interface{})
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
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_ecs_dedicated_host_clusters", action, errs.AlibabaCloudSdkGoERROR)
		}
		resp, err := jsonpath.Get("$.DedicatedHostClusters.DedicatedHostCluster", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.DedicatedHostClusters.DedicatedHostCluster", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			if dedicatedHostClusterNameRegex != nil && !dedicatedHostClusterNameRegex.MatchString(fmt.Sprint(item["DedicatedHostClusterName"])) {
				continue
			}
			if len(idsMap) > 0 {
				if _, ok := idsMap[fmt.Sprint(item["DedicatedHostClusterId"])]; !ok {
					continue
				}
			}
			if len(tagsMap) > 0 {
				if _, ok := item["Tags"].(map[string]interface{}); !ok {
					continue
				}
				tagsItem := tftags.TagsToMap(item["Tags"].(map[string]interface{})["Tag"])
				if len(tagsItem) != len(tagsMap) {
					continue
				}
				match := true
				for key, value := range tagsItem {
					if v, ok := tagsMap[key]; !ok || v.(string) != value {
						match = false
						break
					}
				}
				if !match {
					continue
				}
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
		mapping := map[string]interface{}{
			"id":                          fmt.Sprint(object["DedicatedHostClusterId"]),
			"dedicated_host_cluster_id":   fmt.Sprint(object["DedicatedHostClusterId"]),
			"dedicated_host_cluster_name": object["DedicatedHostClusterName"],
			"description":                 object["Description"],
			"resource_group_id":           object["ResourceGroupId"],
			"zone_id":                     object["ZoneId"],
			"dedicated_host_ids":          object["DedicatedHostIds"].(map[string]interface{})["DedicatedHostId"],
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

		dedicatedHostClusterCapacity := make([]map[string]interface{}, 0)
		if dedicatedHostClusterCapacityArr, ok := object["DedicatedHostClusterCapacity"].(map[string]interface{}); ok {

			total_memoryVal, err := convert.FormatInt(dedicatedHostClusterCapacityArr["TotalMemory"])
			if err != nil {
				return err
			}
			available_memoryVal, err := convert.FormatInt(dedicatedHostClusterCapacityArr["AvailableMemory"])
			if err != nil {
				return err
			}
			available_vcpusVal, err := convert.FormatInt(dedicatedHostClusterCapacityArr["AvailableVcpus"])
			if err != nil {
				return err
			}
			total_vcpusVal, err := convert.FormatInt(dedicatedHostClusterCapacityArr["TotalVcpus"])
			if err != nil {
				return err
			}
			temp1 := map[string]interface{}{
				"total_memory":     total_memoryVal,
				"available_memory": available_memoryVal,
				"available_vcpus":  available_vcpusVal,
				"total_vcpus":      total_vcpusVal,
			}

			localStorageCapacity := make([]map[string]interface{}, 0)
			if localStorageCapacitiesArr, ok := dedicatedHostClusterCapacityArr["LocalStorageCapacities"].(map[string]interface{}); ok {
				if localStorageCapacityList, ok := localStorageCapacitiesArr["LocalStorageCapacity"].([]interface{}); ok {
					for _, v := range localStorageCapacityList {
						if m1, ok := v.(map[string]interface{}); ok {

							available_diskVal, err := convert.FormatInt(m1["AvailableDisk"])
							if err != nil {
								return err
							}

							total_diskVal, err := convert.FormatInt(m1["TotalDisk"])
							if err != nil {
								return err
							}
							temp1 := map[string]interface{}{
								"available_disk":     available_diskVal,
								"data_disk_category": m1["DataDiskCategory"],
								"total_disk":         total_diskVal,
							}
							localStorageCapacity = append(localStorageCapacity, temp1)
						}
					}
				}
			}
			temp1["local_storage_capacities"] = localStorageCapacity

			dedicatedHostClusterCapacity = append(dedicatedHostClusterCapacity, temp1)
		}
		mapping["dedicated_host_cluster_capacity"] = dedicatedHostClusterCapacity

		ids = append(ids, fmt.Sprint(mapping["id"]))
		names = append(names, object["DedicatedHostClusterName"])
		s = append(s, mapping)
	}

	d.SetId(helper.DataResourceIdHash(ids))
	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("names", names); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("clusters", s); err != nil {
		return errs.WrapError(err)
	}
	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), s)
	}

	return nil
}
