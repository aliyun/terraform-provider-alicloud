package wafopenapi

import (
	"fmt"
	"strconv"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func DataSourceWafv3CloudResources() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceWafv3CloudResourcesRead,
		Schema: map[string]*schema.Schema{
			"instance_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"cloud_resource_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"resource_product": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"domain": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"resource_instance_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"port": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"resources": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"instance_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"cloud_resource_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"resource_product": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"domain": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"resource_instance_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"port": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"protocol": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"resource_region_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"resource_manager_resource_group_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceWafv3CloudResourcesRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	service := Wafv3ServiceV2{client}

	request := map[string]interface{}{
		"InstanceId": d.Get("instance_id"),
	}
	if v, ok := d.GetOk("cloud_resource_id"); ok {
		request["CloudResourceId"] = v
	}
	if v, ok := d.GetOk("resource_product"); ok {
		request["ResourceProduct"] = v
	}
	if v, ok := d.GetOk("domain"); ok {
		request["ResourceDomain"] = v
	}
	if v, ok := d.GetOk("resource_instance_id"); ok {
		request["ResourceInstanceId"] = v
	}
	if v, ok := d.GetOk("port"); ok {
		request["Port"] = strconv.Itoa(v.(int))
	}

	items, err := service.DescribeWafv3CloudResources(request)
	if err != nil {
		if errs.NotFoundError(err) {
			items = []map[string]interface{}{}
		} else {
			return errs.WrapError(err)
		}
	}

	instanceID := d.Get("instance_id").(string)
	idSet := make(map[string]struct{})
	if raw, ok := d.GetOk("ids"); ok {
		for _, id := range raw.([]interface{}) {
			idSet[fmt.Sprint(id)] = struct{}{}
		}
	}

	ids := make([]string, 0)
	resources := make([]map[string]interface{}, 0)
	for _, item := range items {
		cloudResourceID := wafv3CloudResourceString(item["CloudResourceId"])
		if cloudResourceID == "" {
			continue
		}
		id := fmt.Sprintf("%s:%s", instanceID, cloudResourceID)
		if len(idSet) > 0 {
			if _, ok := idSet[id]; !ok {
				continue
			}
		}
		if expected, ok := d.GetOk("resource_product"); ok && wafv3CloudResourceString(item["ResourceProduct"]) != expected.(string) {
			continue
		}
		if expected, ok := d.GetOk("domain"); ok && wafv3CloudResourceString(item["ResourceDomain"]) != expected.(string) {
			continue
		}
		port, _ := wafv3CloudResourceInt(item["Port"])
		mapping := map[string]interface{}{
			"id":                                 id,
			"instance_id":                        instanceID,
			"cloud_resource_id":                  cloudResourceID,
			"resource_product":                   wafv3CloudResourceString(item["ResourceProduct"]),
			"domain":                             wafv3CloudResourceString(item["ResourceDomain"]),
			"resource_instance_id":               wafv3CloudResourceString(item["ResourceInstanceId"]),
			"port":                               port,
			"protocol":                           wafv3CloudResourceString(item["Protocol"]),
			"resource_region_id":                 wafv3CloudResourceString(item["ResourceRegionId"]),
			"resource_manager_resource_group_id": wafv3CloudResourceString(item["ResourceManagerResourceGroupId"]),
		}
		ids = append(ids, id)
		resources = append(resources, mapping)
	}

	d.SetId(helper.DataResourceIdHash(ids))
	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("resources", resources); err != nil {
		return errs.WrapError(err)
	}
	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		if err := helper.WriteToFile(output.(string), resources); err != nil {
			return errs.WrapError(err)
		}
	}
	return nil
}
