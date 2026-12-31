package ots

import (
	"errors"
	"log"
	"net/http"
	"regexp"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func DataSourceOtsInstances() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlicloudOtsInstancesRead,

		Schema: map[string]*schema.Schema{
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
				MinItems: 1,
			},
			"name_regex": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringIsValidRegExp,
			},
			"tags": tags.TagsSchema(),
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},

			// Computed values
			"names": {
				Type:     schema.TypeList,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"instances": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"cluster_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"create_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"user_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"resource_group_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"network_type_acl": {
							Type:     schema.TypeSet,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"network_source_acl": {
							Type:     schema.TypeSet,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"policy": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"policy_version": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"description": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"table_quota": {
							Type:     schema.TypeInt,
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

func dataSourceAlicloudOtsInstancesRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	otsService := NewService(client)

	allInstanceNames, err := otsService.ListOtsInstance(helper.PageSizeLarge)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ots_instances", "ListOtsInstance", errs.AlibabaCloudSdkGoERROR)
	}

	idsMap := make(map[string]bool)
	if v, ok := d.GetOk("ids"); ok && len(v.([]interface{})) > 0 {
		for _, x := range v.([]interface{}) {
			if x == nil {
				continue
			}
			idsMap[x.(string)] = true
		}
	}

	var nameReg *regexp.Regexp
	if v, ok := d.GetOk("name_regex"); ok && v.(string) != "" {
		nameReg = regexp.MustCompile(v.(string))
	}

	var filteredInstanceNames []string
	for _, instanceName := range allInstanceNames {
		// name_regex mismatch
		if nameReg != nil && !nameReg.MatchString(instanceName) {
			continue
		}
		// ids mismatch
		if len(idsMap) != 0 {
			if _, ok := idsMap[instanceName]; !ok {
				continue
			}
		}
		filteredInstanceNames = append(filteredInstanceNames, instanceName)
	}

	// get full instance info via GetInstance
	useV4 := client.UseOtsV4()
	var allInstances []RestOtsInstanceInfo
	for _, instanceName := range filteredInstanceNames {
		instanceInfo, err := otsService.DescribeOtsInstance(instanceName)
		if err != nil {
			if isOtsInstanceAbsentError(err, useV4) {
				log.Printf("[WARN] alicloud_ots_instances: skip instance %s because it is not found: %s", instanceName, err)
				continue
			}
			return errs.WrapError(err)
		}
		allInstances = append(allInstances, instanceInfo)
	}

	// filter by tag.
	var filteredInstances []RestOtsInstanceInfo
	if v, ok := d.GetOk("tags"); ok {
		if vmap, ok := v.(map[string]interface{}); ok && len(vmap) > 0 {
			for _, instance := range allInstances {
				if tags.TagsMapEqual(vmap, otsRestTagsToMap(instance.Tags)) {
					filteredInstances = append(filteredInstances, instance)
				}
			}
		} else {
			filteredInstances = allInstances[:]
		}
	} else {
		filteredInstances = allInstances[:]
	}
	return otsInstancesDecriptionAttributes(d, filteredInstances, meta)
}

func otsInstancesDecriptionAttributes(d *schema.ResourceData, instances []RestOtsInstanceInfo, meta interface{}) error {
	var ids []string
	var names []string
	var s []map[string]interface{}
	for _, instance := range instances {
		mapping := map[string]interface{}{
			"id":                 instance.InstanceName,
			"name":               instance.InstanceName,
			"status":             toInstanceOuterStatus(instance.InstanceStatus),
			"cluster_type":       instance.InstanceSpecification,
			"create_time":        instance.CreateTime,
			"user_id":            instance.UserId,
			"resource_group_id":  instance.ResourceGroupId,
			"network_type_acl":   instance.NetworkTypeACL,
			"network_source_acl": instance.NetworkSourceACL,
			"policy":             instance.Policy,
			"policy_version":     instance.PolicyVersion,
			"description":        instance.InstanceDescription,
			"table_quota":        instance.Quota.TableQuota,
			"tags":               otsRestTagsToMap(instance.Tags),
		}
		names = append(names, instance.InstanceName)
		ids = append(ids, instance.InstanceName)
		s = append(s, mapping)
	}

	d.SetId(helper.DataResourceIdHash(ids))
	if err := d.Set("instances", s); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("names", names); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}

	// create a json file in current directory and write data source to it.
	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), s)
	}
	return nil
}

// DescribeOtsInstance marks both an HTTP 404 and a response whose name does
// not match the requested instance as ResourceNotfound, and errs.NotFoundError
// also matches any SDK message containing "NotFound". Only a real transport
// HTTP 404 means the instance is gone; other failures must reach the caller.
// useV4 selects the signing path: legacy ROA clients only raise SDKError for
// HTTP 4xx/5xx, while the V4 common layer also builds one from a 2xx body via
// formatError, whose body fields (including StatusCode or _headers) are not
// transport evidence. Real V4 transport failures always carry Description or
// Detail after the dara.TeaSDKError conversion; synthesized ones never do.
func isOtsInstanceAbsentError(err error, useV4 bool) bool {
	root := err
	for {
		var complexErr *errs.ComplexError
		if !errors.As(root, &complexErr) || complexErr.Cause == nil {
			break
		}
		root = complexErr.Cause
	}
	var sdkErr *tea.SDKError
	if !errors.As(root, &sdkErr) {
		return false
	}
	if tea.IntValue(sdkErr.StatusCode) != http.StatusNotFound {
		return false
	}
	if useV4 {
		return sdkErr.Description != nil || sdkErr.Detail != nil
	}
	return true
}
