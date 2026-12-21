package cs

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const DataSourceAlicloudCSKubernetesNodePoolComponents = "alicloud_cs_kubernetes_node_pool_components"

type listNodePoolComponentsGetter func(query map[string]*string) (map[string]interface{}, error)

func DataSourceCSKubernetesNodePoolComponents() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceCSKubernetesNodePoolComponentsRead,
		Timeouts: &schema.ResourceTimeout{
			Read: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"cluster_id": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validators.StringLenAtLeast(1),
			},
			"nodepool_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"nodepool_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"ess", "hybrid", "edge", "lingjun"}, false),
			},
			"instance_types": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"image_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"image_type": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"components": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"version": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"config_schema": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func buildListNodePoolComponentsQuery(d *schema.ResourceData) (map[string]*string, error) {
	clusterID, _ := d.Get("cluster_id").(string)
	if strings.TrimSpace(clusterID) == "" {
		return nil, fmt.Errorf("cluster_id must not be empty")
	}
	query := map[string]*string{
		"max_results": helper.StringPointer("200"),
	}
	if raw, ok := d.GetOk("nodepool_id"); ok {
		nodepoolID := raw.(string)
		if strings.TrimSpace(nodepoolID) == "" {
			return nil, fmt.Errorf("nodepool_id must not be empty")
		}
		query["nodepool_id"] = helper.StringPointer(nodepoolID)
		return query, nil
	}

	nodepoolType, _ := d.Get("nodepool_type").(string)
	switch nodepoolType {
	case "ess", "hybrid", "edge", "lingjun":
	default:
		return nil, fmt.Errorf("nodepool_type must be one of ess, hybrid, edge, lingjun when nodepool_id is not set")
	}
	rawTypes, _ := d.Get("instance_types").([]interface{})
	instanceTypes := make([]string, 0, len(rawTypes))
	for _, rawType := range rawTypes {
		instanceType, ok := rawType.(string)
		if !ok || strings.TrimSpace(instanceType) == "" {
			return nil, fmt.Errorf("instance_types must contain non-empty strings")
		}
		instanceTypes = append(instanceTypes, instanceType)
	}
	if len(instanceTypes) == 0 {
		return nil, fmt.Errorf("instance_types is required when nodepool_id is not set")
	}
	imageID, hasImageID := d.GetOk("image_id")
	imageType, hasImageType := d.GetOk("image_type")
	if hasImageID == hasImageType {
		return nil, fmt.Errorf("exactly one of image_id and image_type must be set when nodepool_id is not set")
	}
	encodedTypes, err := json.Marshal(instanceTypes)
	if err != nil {
		return nil, fmt.Errorf("encode instance_types: %w", err)
	}
	query["nodepool_type"] = helper.StringPointer(nodepoolType)
	query["instance_types"] = helper.StringPointer(string(encodedTypes))
	if hasImageID {
		query["image_id"] = helper.StringPointer(imageID.(string))
	} else {
		query["image_type"] = helper.StringPointer(imageType.(string))
	}
	return query, nil
}

func listAllNodePoolComponents(query map[string]*string, getter listNodePoolComponentsGetter) ([]map[string]interface{}, error) {
	pageQuery := make(map[string]*string, len(query)+1)
	for key, value := range query {
		pageQuery[key] = value
	}
	seenTokens := make(map[string]struct{})
	result := make([]map[string]interface{}, 0)
	for {
		response, err := getter(pageQuery)
		if err != nil {
			return nil, fmt.Errorf("list node pool components: %w", err)
		}
		rawComponents, exists := response["components"]
		if exists && rawComponents != nil {
			components, ok := rawComponents.([]interface{})
			if !ok {
				return nil, fmt.Errorf("list node pool components: unexpected components type %T", rawComponents)
			}
			for index, rawComponent := range components {
				component, ok := rawComponent.(map[string]interface{})
				if !ok {
					return nil, fmt.Errorf("list node pool components: component %d must be an object", index)
				}
				result = append(result, map[string]interface{}{
					"name":          stringValue(component["name"]),
					"version":       stringValue(component["version"]),
					"config_schema": stringValue(component["config_schema"]),
				})
			}
		}
		nextToken, _ := response["next_token"].(string)
		if strings.TrimSpace(nextToken) == "" {
			break
		}
		if _, seen := seenTokens[nextToken]; seen {
			return nil, fmt.Errorf("list node pool components: repeated next_token %q", nextToken)
		}
		seenTokens[nextToken] = struct{}{}
		nextQuery := make(map[string]*string, len(pageQuery)+1)
		for key, value := range pageQuery {
			nextQuery[key] = value
		}
		nextQuery["next_token"] = helper.StringPointer(nextToken)
		pageQuery = nextQuery
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i]["name"] != result[j]["name"] {
			return result[i]["name"].(string) < result[j]["name"].(string)
		}
		return result[i]["version"].(string) < result[j]["version"].(string)
	})
	return result, nil
}

func stringValue(raw interface{}) string {
	value, _ := raw.(string)
	return value
}

func nodePoolComponentsDataSourceID(query map[string]*string, components []map[string]interface{}) string {
	keys := make([]string, 0, len(query))
	for key := range query {
		if key != "next_token" {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	identity := make([]string, 0, len(keys)+len(components)*3)
	for _, key := range keys {
		value := ""
		if query[key] != nil {
			value = *query[key]
		}
		identity = append(identity, key+"="+value)
	}
	for _, component := range components {
		identity = append(identity, stringValue(component["name"]), stringValue(component["version"]), stringValue(component["config_schema"]))
	}
	return helper.DataResourceIdHash(identity)
}

func dataSourceCSKubernetesNodePoolComponentsRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	query, err := buildListNodePoolComponentsQuery(d)
	if err != nil {
		return errs.WrapError(err)
	}
	clusterID, _ := d.Get("cluster_id").(string)
	action := fmt.Sprintf("/clusters/%s/nodepool_components", clusterID)
	timeout := d.Timeout(schema.TimeoutRead)
	if timeout <= 0 {
		timeout = 5 * time.Minute
	}
	deadline := time.Now().Add(timeout)
	getter := func(pageQuery map[string]*string) (map[string]interface{}, error) {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, fmt.Errorf("node pool components query timeout exceeded")
		}
		response, err := helper.RetryWithPolicy(context.Background(), remaining, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return client.RoaGetNoRetry("CS", "2015-12-15", action, pageQuery, nil, nil)
		})
		logs.AddDebug(action, response, pageQuery)
		if err != nil {
			return nil, err
		}
		return response, nil
	}
	components, err := listAllNodePoolComponents(query, getter)
	if err != nil {
		return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, DataSourceAlicloudCSKubernetesNodePoolComponents, action, errs.AlibabaCloudSdkGoERROR)
	}
	if err := d.Set("components", components); err != nil {
		return errs.WrapError(err)
	}
	d.SetId(nodePoolComponentsDataSourceID(query, components))
	return nil
}
