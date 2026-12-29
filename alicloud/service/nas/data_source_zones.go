package nas

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func dataSourceAlicloudNasZones() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlicloudNasZonesRead,
		Schema: map[string]*schema.Schema{
			"file_system_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"standard", "extreme", "cpfs"}, false),
			},
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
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
						"instance_types": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"storage_type": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"protocol_type": {
										Type:     schema.TypeString,
										Computed: true,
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

func dataSourceAlicloudNasZonesRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)

	action := "DescribeZones"
	request := make(map[string]interface{})
	request["RegionId"] = client.RegionId
	if v, ok := d.GetOk("file_system_type"); ok {
		request["FileSystemType"] = v
	}
	var objects []map[string]interface{}
	var response map[string]interface{}
	var err error
	response, err = client.RpcPost("NAS", "2017-06-26", action, nil, request, true)
	if err != nil {
		return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_nas_zones", action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)

	resp, err := jsonpath.Get("$.Zones.Zone", response)
	if err != nil {
		return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.Zones.Zone", response)
	}
	result, ok := resp.([]interface{})
	if !ok {
		return errs.WrapErrorf(fmt.Errorf("expected $.Zones.Zone to be a list, got %T", resp), errs.FailedGetAttributeMsg, action, "$.Zones.Zone", response)
	}
	for _, v := range result {
		item, ok := v.(map[string]interface{})
		if !ok {
			return errs.WrapErrorf(fmt.Errorf("expected $.Zones.Zone elements to be objects, got %T", v), errs.FailedGetAttributeMsg, action, "$.Zones.Zone", response)
		}
		objects = append(objects, item)
	}
	s := make([]map[string]interface{}, 0)
	for _, object := range objects {
		mapping := map[string]interface{}{
			"zone_id": object["ZoneId"],
		}
		InstanceTypes := make([]map[string]interface{}, 0)
		if InstanceTypesList, ok := object["InstanceTypes"]; ok {
			if data, ok := InstanceTypesList.(map[string]interface{}); ok {
				for _, v := range data {
					if m1, ok := v.([]interface{}); ok {
						for _, vv := range m1 {
							if res, ok := vv.(map[string]interface{}); ok {
								protocolType, ok := normalizeNasZoneProtocolType(res["ProtocolType"])
								if !ok {
									continue
								}
								temp1 := map[string]interface{}{
									"storage_type":  res["StorageType"],
									"protocol_type": protocolType,
								}
								InstanceTypes = append(InstanceTypes, temp1)
							}
						}
					}
				}
			}
		}
		mapping["instance_types"] = InstanceTypes
		s = append(s, mapping)
	}

	d.SetId(strconv.FormatInt(time.Now().Unix(), 16))

	if err := d.Set("zones", s); err != nil {
		return errs.WrapError(err)
	}
	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), s)
	}

	return nil
}

func normalizeNasZoneProtocolType(raw interface{}) (string, bool) {
	protocolType, ok := raw.(string)
	if !ok {
		return "", false
	}
	switch strings.ToLower(strings.TrimSpace(protocolType)) {
	case "nfs":
		return "NFS", true
	case "smb":
		return "SMB", true
	case "cpfs":
		return "cpfs", true
	default:
		return "", false
	}
}
