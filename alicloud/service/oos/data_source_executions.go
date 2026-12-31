package oos

import (
	"fmt"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func DataSourceExecutions() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlicloudOosExecutionsRead,
		Schema: map[string]*schema.Schema{
			"category": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"AlarmTrigger", "EventTrigger", "Other", "TimerTrigger"}, false),
			},
			"end_date": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"end_date_after": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"executed_by": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
			},
			"include_child_execution": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"mode": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "Automatic",
				ValidateFunc: validation.StringInSlice([]string{"Automatic", "Debug"}, false),
			},
			"parent_execution_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"ram_role": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"sort_field": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"sort_order": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"start_date_after": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"start_date_before": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Cancelled", "Failed", "Queued", "Running", "Started", "Success", "Waiting"}, false),
			},
			"tags": tags.TagsSchema(),
			"template_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"executions": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"category": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"counters": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"create_date": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"end_date": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"executed_by": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"execution_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"is_parent": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"mode": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"outputs": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"parameters": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"parent_execution_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"ram_role": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"start_date": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"status_message": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"status_reason": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"template_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"template_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"template_version": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"tags": {
							Type:     schema.TypeMap,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"update_date": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceAlicloudOosExecutionsRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)

	action := "ListExecutions"
	request := make(map[string]interface{})
	if v, ok := d.GetOk("category"); ok {
		request["Category"] = v
	}
	if v, ok := d.GetOk("end_date"); ok {
		request["EndDateBefore"] = v
	}
	if v, ok := d.GetOk("end_date_after"); ok {
		request["EndDateAfter"] = v
	}
	if v, ok := d.GetOk("executed_by"); ok {
		request["ExecutedBy"] = v
	}
	if v, ok := d.GetOkExists("include_child_execution"); ok {
		request["IncludeChildExecution"] = v
	}
	if v, ok := d.GetOk("mode"); ok {
		request["Mode"] = v
	}
	if v, ok := d.GetOk("parent_execution_id"); ok {
		request["ParentExecutionId"] = v
	}
	if v, ok := d.GetOk("ram_role"); ok {
		request["RamRole"] = v
	}
	request["RegionId"] = client.RegionId
	if v, ok := d.GetOk("sort_field"); ok {
		request["SortField"] = v
	}
	if v, ok := d.GetOk("sort_order"); ok {
		request["SortOrder"] = v
	}
	if v, ok := d.GetOk("start_date_after"); ok {
		request["StartDateAfter"] = v
	}
	if v, ok := d.GetOk("start_date_before"); ok {
		request["StartDateBefore"] = v
	}
	if v, ok := d.GetOk("status"); ok {
		request["Status"] = v
	}
	if v, ok := d.GetOk("tags"); ok {
		respJson, err := convert.ConvertMaptoJsonString(v.(map[string]interface{}))
		if err != nil {
			return errs.WrapError(err)
		}
		request["Tags"] = respJson
	}
	if v, ok := d.GetOk("template_name"); ok {
		request["TemplateName"] = v
	}
	request["MaxResults"] = helper.PageSizeLarge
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
	var response map[string]interface{}
	var err error
	for {
		response, err = client.RpcPost("oos", "2019-06-01", action, nil, request, true)
		if err != nil {
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_oos_executions", action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)

		resp, err := jsonpath.Get("$.Executions", response)
		if err != nil {
			return errs.WrapErrorf(err, "Getting datasource %s attribute by path %s failed", "alicloud_oos_executions", "$.Executions")
		}
		result, ok := resp.([]interface{})
		if !ok {
			return errs.WrapError(errs.Error("unexpected type %T for $.Executions, expected array", resp))
		}
		for i, v := range result {
			item, ok := v.(map[string]interface{})
			if !ok {
				return errs.WrapError(errs.Error("unexpected type %T for $.Executions[%d], expected object", v, i))
			}
			if len(idsMap) > 0 {
				if _, ok := idsMap[fmt.Sprint(item["ExecutionId"])]; !ok {
					continue
				}
			}
			objects = append(objects, item)
		}
		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}
	ids := make([]string, 0)
	s := make([]map[string]interface{}, 0)
	for _, object := range objects {
		parameters, _ := convert.ConvertMaptoJsonString(object["Parameters"].(map[string]interface{}))
		counters, _ := convert.ConvertMapFloat64ToJsonString(object["Counters"].(map[string]interface{}))
		mapping := map[string]interface{}{
			"category":            object["Category"],
			"counters":            counters,
			"create_date":         object["CreateDate"],
			"end_date":            object["EndDate"],
			"executed_by":         object["ExecutedBy"],
			"id":                  fmt.Sprint(object["ExecutionId"]),
			"execution_id":        fmt.Sprint(object["ExecutionId"]),
			"is_parent":           object["IsParent"],
			"mode":                object["Mode"],
			"outputs":             object["Outputs"],
			"parameters":          parameters,
			"parent_execution_id": object["ParentExecutionId"],
			"ram_role":            object["RamRole"],
			"start_date":          object["StartDate"],
			"status":              object["Status"],
			"status_message":      object["StatusMessage"],
			"status_reason":       object["StatusReason"],
			"template_id":         object["TemplateId"],
			"template_name":       object["TemplateName"],
			"template_version":    object["TemplateVersion"],
			"update_date":         object["UpdateDate"],
		}
		if v, ok := object["Tags"].(map[string]interface{}); ok {
			mapping["tags"] = tags.TagsToMap(v)
		}
		ids = append(ids, fmt.Sprint(object["ExecutionId"]))
		s = append(s, mapping)
	}

	d.SetId(helper.DataResourceIdHash(ids))
	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("executions", s); err != nil {
		return errs.WrapError(err)
	}
	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), s)
	}

	return nil
}
