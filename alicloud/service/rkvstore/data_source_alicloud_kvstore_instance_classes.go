package rkvstore

import (
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func dataSourceAlicloudKVStoreInstanceClasses() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlicloudKVStoreAvailableResourceRead,
		Schema: map[string]*schema.Schema{
			"zone_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"engine": {
				Type:     schema.TypeString,
				Optional: true,
				ValidateFunc: validation.StringInSlice([]string{
					string(KVStoreMemcache),
					string(KVStoreRedis),
				}, false),
				Default: string(KVStoreRedis),
			},
			"engine_version": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"product_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Local", "Tair_rdb", "Tair_scm", "Tair_essd", "OnECS"}, false),
			},
			"performance_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"standard_performance_type", "enhance_performance_type"}, false),
				Deprecated:   "The parameter 'performance_type' has been deprecated from 1.68.0.",
			},
			"storage_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"inmemory", "hybrid"}, false),
				Deprecated:   "The parameter 'storage_type' has been deprecated from 1.68.0.",
			},
			"package_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"standard", "customized"}, false),
				Deprecated:   "The parameter 'package_type' has been deprecated from 1.68.0.",
			},
			"architecture": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"standard", "cluster", "rwsplit"}, false),
			},
			"edition_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Community", "Enterprise"}, false),
			},
			"series_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"enhanced_performance_type", "hybrid_storage"}, false),
			},
			"node_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"double", "single", "readone", "readthree", "readfive"}, false),
			},
			"shard_number": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.IntInSlice([]int{1, 2, 4, 8, 16, 32, 64, 128, 256}),
			},
			"capacity": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.IntAtLeast(1),
			},
			"instance_charge_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      PrePaid,
				ValidateFunc: validation.StringInSlice([]string{string(PostPaid), string(PrePaid)}, false),
			},
			"sorted_by": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Price"}, false),
			},
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"instance_classes": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"classes": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"instance_class": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"capacity": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"price": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceAlicloudKVStoreAvailableResourceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	var err error
	action := "DescribeAvailableResource"
	request := make(map[string]interface{})
	request["RegionId"] = client.RegionId
	request["ZoneId"] = d.Get("zone_id").(string)
	instanceChargeType := d.Get("instance_charge_type").(string)
	request["InstanceChargeType"] = instanceChargeType
	request["Engine"] = d.Get("engine").(string)
	request["ProductType"] = d.Get("product_type").(string)
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		response, err = client.RpcPost("R-kvstore", "2015-01-01", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})

	var instanceClasses []string
	var instanceClassCapacities []int
	var ids []string

	engineVersion, engineVersionGot := d.GetOk("engine_version")
	architecture, architectureGot := d.GetOk("architecture")
	editionType, editionTypeGot := d.GetOk("edition_type")
	seriesType, seriesTypeGot := d.GetOk("series_type")
	shardNumber, shardNumberGot := d.GetOk("shard_number")
	nodeType, nodeTypeGot := d.GetOk("node_type")
	capacity, capacityGot := d.GetOk("capacity")

	resp, err := jsonpath.Get("$.AvailableZones.AvailableZone", response)
	if err != nil {
		return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.AvailableZones.AvailableZone", response)
	}
	result, _ := resp.([]interface{})
	for _, v := range result {
		AvailableZone := v.(map[string]interface{})
		zondId := AvailableZone["ZoneId"].(string)
		ids = append(ids, zondId)
		for _, v := range AvailableZone["SupportedEngines"].(map[string]interface{})["SupportedEngine"].([]interface{}) {
			SupportedEngine := v.(map[string]interface{})
			ids = append(ids, SupportedEngine["Engine"].(string))
			for _, v := range SupportedEngine["SupportedEditionTypes"].(map[string]interface{})["SupportedEditionType"].([]interface{}) {
				SupportedEditionType := v.(map[string]interface{})
				if editionTypeGot && editionType.(string) != fmt.Sprint(SupportedEditionType["EditionType"]) {
					continue
				}
				ids = append(ids, SupportedEditionType["EditionType"].(string))
				for _, v := range SupportedEditionType["SupportedSeriesTypes"].(map[string]interface{})["SupportedSeriesType"].([]interface{}) {
					SupportedSeriesType := v.(map[string]interface{})
					if seriesTypeGot && seriesType.(string) != fmt.Sprint(SupportedSeriesType["SeriesType"]) {
						continue
					}
					for _, v := range SupportedSeriesType["SupportedEngineVersions"].(map[string]interface{})["SupportedEngineVersion"].([]interface{}) {
						SupportedEngineVersion := v.(map[string]interface{})
						if engineVersionGot && engineVersion.(string) != fmt.Sprint(SupportedEngineVersion["Version"]) {
							continue
						}
						for _, v := range SupportedEngineVersion["SupportedArchitectureTypes"].(map[string]interface{})["SupportedArchitectureType"].([]interface{}) {
							SupportedArchitectureType := v.(map[string]interface{})
							if architectureGot && architecture.(string) != fmt.Sprint(SupportedArchitectureType["Architecture"]) {
								continue
							}
							for _, v := range SupportedArchitectureType["SupportedShardNumbers"].(map[string]interface{})["SupportedShardNumber"].([]interface{}) {
								SupportedShardNumber := v.(map[string]interface{})
								number, _ := strconv.Atoi(fmt.Sprint(SupportedShardNumber["ShardNumber"]))
								if shardNumberGot && shardNumber.(int) != number {
									continue
								}
								for _, v := range SupportedShardNumber["SupportedNodeTypes"].(map[string]interface{})["SupportedNodeType"].([]interface{}) {
									SupportedNodeType := v.(map[string]interface{})
									if nodeTypeGot && nodeType.(string) != fmt.Sprint(SupportedNodeType["SupportedNodeType"]) {
										continue
									}
									for _, v := range SupportedNodeType["AvailableResources"].(map[string]interface{})["AvailableResource"].([]interface{}) {
										AvailableResource := v.(map[string]interface{})
										resourceCapacity, err := convert.FormatInt(AvailableResource["Capacity"])
										if err != nil {
											// One entry with a non-numeric Capacity must not fail the
											// whole read; record 0 as documented and keep the entry.
											resourceCapacity = 0
										}
										if capacityGot && capacity.(int) != resourceCapacity {
											continue
										}
										instanceClasses = append(instanceClasses, AvailableResource["InstanceClass"].(string))
										instanceClassCapacities = append(instanceClassCapacities, resourceCapacity)
									}
								}
							}
						}
					}
				}
			}
		}
	}

	d.SetId(helper.DataResourceIdHash(ids))

	classes := make([]map[string]interface{}, 0, len(instanceClasses))
	sortedBy := d.Get("sorted_by").(string)
	if sortedBy == "Price" && len(instanceClasses) > 0 {
		bssopenapiService := BssOpenApiService{client}
		moduleCode := "InstanceClass"
		modules := make([]map[string]interface{}, 0)
		for _, instanceClass := range instanceClasses {
			config := fmt.Sprintf("InstanceClass:%s,Region:%s", instanceClass, client.Region)
			if instanceChargeType == string(PostPaid) {
				modules = append(modules, map[string]interface{}{
					"ModuleCode": moduleCode,
					"Config":     config,
					"PriceType":  "Hour",
				})
			} else {
				modules = append(modules, map[string]interface{}{
					"ModuleCode": moduleCode,
					"Config":     config,
				})

			}
		}
		paymentType := "PayAsYouGo"
		if instanceChargeType == string(PrePaid) {
			paymentType = "Subscription"
		}

		priceList, err := bssopenapiService.GetInstanceTypePrice("redisa", "", paymentType, modules)
		if err != nil {
			return errs.WrapError(err)
		}
		for i, instanceClass := range instanceClasses {
			classes = append(classes, map[string]interface{}{
				"instance_class": instanceClass,
				"capacity":       instanceClassCapacities[i],
				"price":          fmt.Sprintf("%.4f", priceList[i]),
			})
		}
		sort.SliceStable(classes, func(i, j int) bool {
			iPrice, _ := strconv.ParseFloat(classes[i]["price"].(string), 64)
			jPrice, _ := strconv.ParseFloat(classes[j]["price"].(string), 64)
			return iPrice < jPrice
		})

		instanceClasses = instanceClasses[:0]
		for _, class := range classes {
			instanceClasses = append(instanceClasses, class["instance_class"].(string))
		}
	} else {
		for i, instanceClass := range instanceClasses {
			classes = append(classes, map[string]interface{}{
				"instance_class": instanceClass,
				"capacity":       instanceClassCapacities[i],
			})
		}
	}

	err = d.Set("classes", classes)
	if err != nil {
		return errs.WrapError(err)
	}

	err = d.Set("instance_classes", instanceClasses)
	if err != nil {
		return errs.WrapError(err)
	}

	if output, ok := d.GetOk("output_file"); ok {
		err = helper.WriteToFile(output.(string), classes)
		if err != nil {
			return errs.WrapError(err)
		}
	}
	return nil
}
