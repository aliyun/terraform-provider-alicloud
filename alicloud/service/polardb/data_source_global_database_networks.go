package polardb

import (
	"context"
	"fmt"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func DataSourceGlobalDatabaseNetworks() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceGlobalDatabaseNetworksRead,
		Timeouts: &schema.ResourceTimeout{
			Read: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
			},
			"gdn_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"db_cluster_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"page_number": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"page_size": {
				Type:     schema.TypeInt,
				Optional: true,
				Default:  helper.PageSizeLarge,
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"creating", "active", "deleting", "locked", "removing_member"}, false),
			},
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"networks": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"gdn_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"description": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"gdn_version": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"db_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"db_version": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"create_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"db_clusters": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"db_cluster_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"role": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"region_id": {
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

func dataSourceGlobalDatabaseNetworksRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	readCtx, cancelRead := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutRead))
	defer cancelRead()
	readDeadline, _ := readCtx.Deadline()

	action := "DescribeGlobalDatabaseNetworks"
	request := make(map[string]interface{})
	helper.SetPagingRequest(d, request, helper.PageSizeLarge)
	if v, ok := d.GetOk("gdn_id"); ok {
		request["GDNId"] = v
	}
	if v, ok := d.GetOk("db_cluster_id"); ok {
		request["DBClusterId"] = v
	}
	if v, ok := d.GetOk("description"); ok {
		request["GDNDescription"] = v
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
	status, statusOk := d.GetOk("status")

	var response map[string]interface{}
	var err error
	for {
		if err := readCtx.Err(); err != nil {
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_polardb_global_database_networks", action, errs.AlibabaCloudSdkGoERROR)
		}
		response, err = helper.RetryWithPolicy(readCtx, client.GetRetryTimeout(time.Until(readDeadline)), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			if err := readCtx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPostWithContext(readCtx, "polardb", "2017-08-01", action, nil, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_polardb_global_database_networks", action, errs.AlibabaCloudSdkGoERROR)
		}
		resp, err := jsonpath.Get("$.Items", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.Items", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			if len(idsMap) > 0 {
				if _, ok := idsMap[fmt.Sprint(item["GDNId"])]; !ok {
					continue
				}
			}
			if statusOk && status.(string) != "" && status.(string) != item["GDNStatus"].(string) {
				continue
			}
			objects = append(objects, item)
		}
		if len(result) < helper.PageSizeLarge {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}
	polarDBService := Service{client}
	s, err := readGlobalDatabaseNetworkDetails(readCtx, &polarDBService, objects, time.Until(readDeadline))
	if err != nil {
		return err
	}
	ids := make([]string, 0, len(s))
	for _, object := range s {
		ids = append(ids, fmt.Sprint(object["id"]))
	}

	d.SetId(helper.DataResourceIdHash(ids))
	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("networks", s); err != nil {
		return errs.WrapError(err)
	}
	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		if err := helper.WriteToFile(output.(string), s); err != nil {
			return errs.WrapError(err)
		}
	}

	return nil
}

func readGlobalDatabaseNetworkDetails(ctx context.Context, polarDBService *Service, objects []map[string]interface{}, timeout time.Duration) ([]map[string]interface{}, error) {
	readDeadline := time.Now().Add(timeout)
	readCtx, cancelRead := context.WithDeadline(ctx, readDeadline)
	defer cancelRead()
	s := make([]map[string]interface{}, 0, len(objects))
	for _, object := range objects {
		gdnId := fmt.Sprint(object["GDNId"])
		remaining := time.Until(readDeadline)
		if remaining <= 0 {
			return nil, fmt.Errorf("reading PolarDB global database network details exceeded the shared timeout: %w", context.DeadlineExceeded)
		}
		detail, err := polarDBService.DescribePolarDBGlobalDatabaseNetworkWithTimeout(readCtx, gdnId, remaining)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return nil, fmt.Errorf("reading PolarDB global database network %s detail: %w", gdnId, err)
		}
		gdnVersion := ""
		if labels, ok := detail["Labels"].(map[string]interface{}); ok {
			if v, ok := labels["GDNVersion"]; ok {
				gdnVersion = fmt.Sprint(v)
			}
		}
		mapping := map[string]interface{}{
			"id":          gdnId,
			"gdn_id":      gdnId,
			"description": object["GDNDescription"],
			"gdn_version": gdnVersion,
			"db_type":     object["DBType"],
			"db_version":  object["DBVersion"],
			"create_time": object["CreateTime"],
			"status":      object["GDNStatus"],
		}
		if v, ok := object["DBClusters"]; ok {
			dbClustersMaps := make([]map[string]interface{}, 0)
			dbClustersMap := make(map[string]interface{})
			for _, dbClusters := range v.([]interface{}) {
				dbClustersArg := dbClusters.(map[string]interface{})
				dbClustersMap["db_cluster_id"] = dbClustersArg["DBClusterId"]
				dbClustersMap["role"] = dbClustersArg["Role"]
				dbClustersMap["region_id"] = dbClustersArg["RegionId"]
				dbClustersMaps = append(dbClustersMaps, dbClustersMap)
			}
			mapping["db_clusters"] = dbClustersMaps
		}
		s = append(s, mapping)
	}
	return s, nil
}
