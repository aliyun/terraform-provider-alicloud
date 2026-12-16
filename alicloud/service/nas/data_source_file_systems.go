package nas

import (
	"fmt"
	"regexp"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func dataSourceAlicloudFileSystems() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlicloudFileSystemsRead,

		Schema: map[string]*schema.Schema{
			"storage_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Capacity", "Performance", "standard", "advance"}, false),
			},
			"protocol_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"NFS", "SMB"}, false),
			},
			"description_regex": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringIsValidRegExp,
			},
			"file_system_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"standard", "extreme", "cpfs", "cpfsse"}, false),
			},
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
			},
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},
			// Computed values
			"descriptions": {
				Type:     schema.TypeList,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"systems": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"auto_upgrade_config": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"capacity_used_ratio": {
										Type:     schema.TypeInt,
										Computed: true,
									},
									"enabled": {
										Type:     schema.TypeBool,
										Computed: true,
									},
									"step": {
										Type:     schema.TypeInt,
										Computed: true,
									},
									"time": {
										Type:     schema.TypeInt,
										Computed: true,
									},
								},
							},
						},
						"region_id": {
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
						"protocol_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"storage_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"metered_size": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"encrypt_type": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"file_system_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"capacity": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"kms_key_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"zone_id": {
							Type:     schema.TypeString,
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
						"resource_group_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"tags": {
							Type:     schema.TypeMap,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"redundancy_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"bandwidth": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"charge_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"expired_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"version": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"quorum_vsw_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceAlicloudFileSystemsRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)

	action := "DescribeFileSystems"
	request := make(map[string]interface{})
	request["RegionId"] = client.Region
	request["PageSize"] = helper.PageSizeLarge
	request["PageNumber"] = 1
	if v, ok := d.GetOk("file_system_type"); ok {
		request["FileSystemType"] = v
	}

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
	var filesystemDescriptionRegex *regexp.Regexp
	if v, ok := d.GetOk("description_regex"); ok {
		r, err := regexp.Compile(v.(string))
		if err != nil {
			return errs.WrapError(err)
		}
		filesystemDescriptionRegex = r
	}
	var response map[string]interface{}
	var err error
	for {
		response, err = client.RpcPost("NAS", "2017-06-26", action, nil, request, true)
		if err != nil {
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_nas_file_systems", action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		resp, err := jsonpath.Get("$.FileSystems.FileSystem", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.FileSystems.FileSystem", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			if filesystemDescriptionRegex != nil {
				if !filesystemDescriptionRegex.MatchString(fmt.Sprint(item["Description"])) {
					continue
				}
			}
			if v, ok := d.GetOk("storage_type"); ok && v.(string) != "" && item["StorageType"].(string) != v.(string) {
				continue
			}
			if v, ok := d.GetOk("protocol_type"); ok && v.(string) != "" && item["ProtocolType"].(string) != v.(string) {
				continue
			}
			if len(idsMap) > 0 {
				if _, ok := idsMap[fmt.Sprint(item["FileSystemId"])]; !ok {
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
	descriptions := make([]interface{}, 0)
	s := make([]map[string]interface{}, 0)
	for _, object := range objects {

		metered_sizeVal, err := convert.FormatInt(object["MeteredSize"])
		if err != nil {
			return err
		}
		autoUpgradeConfig := make([]map[string]interface{}, 0)
		if autoUpgradeConfigRaw, ok := object["AutoUpgradeConfig"].(map[string]interface{}); ok && len(autoUpgradeConfigRaw) > 0 {
			autoUpgradeConfigMap := make(map[string]interface{})
			if v, ok := autoUpgradeConfigRaw["enabled"]; ok {
				enabled, err := convert.FormatBool(v)
				if err != nil {
					return err
				}
				autoUpgradeConfigMap["enabled"] = enabled
			}
			if v, ok := autoUpgradeConfigRaw["capacityUsedRatio"]; ok {
				capacityUsedRatio, err := convert.FormatInt(v)
				if err != nil {
					return err
				}
				autoUpgradeConfigMap["capacity_used_ratio"] = capacityUsedRatio
			}
			if v, ok := autoUpgradeConfigRaw["step"]; ok {
				step, err := convert.FormatInt(v)
				if err != nil {
					return err
				}
				autoUpgradeConfigMap["step"] = step
			}
			if v, ok := autoUpgradeConfigRaw["time"]; ok {
				upgradeTime, err := convert.FormatInt(v)
				if err != nil {
					return err
				}
				autoUpgradeConfigMap["time"] = upgradeTime
			}
			autoUpgradeConfig = append(autoUpgradeConfig, autoUpgradeConfigMap)
		}
		// The shared converter tolerates nil, unexpected shapes and the
		// Key/TagKey/tag_key/key naming variants, degrading to an empty map
		// instead of panicking the plugin when DescribeFileSystems returns
		// a tag structure we do not expect.
		tagsMaps, _ := jsonpath.Get("$.Tags.Tag", object)
		tagsMap := tags.TagsToMap(tagsMaps)
		mapping := map[string]interface{}{
			"id":                  fmt.Sprint(object["FileSystemId"]),
			"auto_upgrade_config": autoUpgradeConfig,
			"region_id":           object["RegionId"],
			"create_time":         object["CreateTime"],
			"description":         object["Description"],
			"protocol_type":       object["ProtocolType"],
			"storage_type":        object["StorageType"],
			"metered_size":        metered_sizeVal,
			"encrypt_type":        object["EncryptType"],
			"file_system_type":    object["FileSystemType"],
			"capacity":            object["Capacity"],
			"kms_key_id":          object["KMSKeyId"],
			"zone_id":             object["ZoneId"],
			"status":              object["Status"],
			"vpc_id":              object["VpcId"],
			"resource_group_id":   object["ResourceGroupId"],
			"tags":                tagsMap,
			"redundancy_type":     object["RedundancyType"],
			"bandwidth":           object["Bandwidth"],
			"charge_type":         object["ChargeType"],
			"expired_time":        object["ExpiredTime"],
			"version":             object["Version"],
			"quorum_vsw_id":       object["QuorumVswId"],
		}
		ids = append(ids, fmt.Sprint(object["FileSystemId"]))
		descriptions = append(descriptions, object["Description"])
		s = append(s, mapping)
	}

	d.SetId(helper.DataResourceIdHash(ids))
	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("descriptions", descriptions); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("systems", s); err != nil {
		return errs.WrapError(err)
	}
	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), s)
	}

	return nil
}
