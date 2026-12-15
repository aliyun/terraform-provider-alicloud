package ecs

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func dataSourceEcsInvocations() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceEcsInvocationsRead,
		Schema: map[string]*schema.Schema{
			"command_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"content_encoding": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"PlainText", "Base64"}, false),
			},
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
			},
			"invoke_status": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Running", "Finished", "Failed", "PartialFailed", "Stopped"}, false),
			},
			"output_file": {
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
			"invocations": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"command_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"command_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"command_content": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"command_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"create_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"frequency": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"invoke_instances": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"creation_time": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"update_time": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"finish_time": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"instance_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"invocation_status": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"repeats": {
										Type:     schema.TypeInt,
										Computed: true,
									},
									"output": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"dropped": {
										Type:     schema.TypeInt,
										Computed: true,
									},
									"stop_time": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"exit_code": {
										Type:     schema.TypeInt,
										Computed: true,
									},
									"start_time": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"error_info": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"timed": {
										Type:     schema.TypeBool,
										Computed: true,
									},
									"error_code": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"instance_invoke_status": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"invocation_status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"invoke_status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"invocation_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"parameters": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"repeat_mode": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"timed": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"username": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceEcsInvocationsRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)

	action := "DescribeInvocations"
	request := make(map[string]interface{})
	if v, ok := d.GetOk("command_id"); ok {
		request["CommandId"] = v
	}
	if v, ok := d.GetOk("content_encoding"); ok {
		request["ContentEncoding"] = v
	}
	if v, ok := d.GetOk("invoke_status"); ok {
		request["InvokeStatus"] = v
	}
	request["RegionId"] = client.RegionId
	if v, ok := d.GetOk("page_number"); ok && v.(int) > 0 {
		request["PageNumber"] = v.(int)
	} else {
		request["PageNumber"] = 1
	}
	if v, ok := d.GetOk("page_size"); ok && v.(int) > 0 {
		request["PageSize"] = v.(int)
	} else {
		request["PageSize"] = helper.PageSizeLarge
	}
	var objects []map[string]interface{}

	idsMap := make(map[string]struct{})
	var invokeIds []string
	// Whether the ids argument was set at all, even to a list of blank ids:
	// blank ids match no invocation, so an all-blank list must keep the old
	// behavior of returning an empty result instead of a full listing.
	idsSpecified := false
	if v, ok := d.GetOk("ids"); ok {
		idsSpecified = true
		for _, vv := range v.([]interface{}) {
			if vv == nil {
				continue
			}
			// deduplicate the specified ids and skip blank ones, so that an
			// empty InvokeId never turns the per-id query into a full listing
			id := strings.TrimSpace(vv.(string))
			if _, ok := idsMap[id]; ok {
				continue
			}
			if id == "" {
				continue
			}
			idsMap[id] = struct{}{}
			invokeIds = append(invokeIds, id)
		}
	}
	var response map[string]interface{}
	var err error
	// The command output is returned only when IncludeOutput is true, and
	// IncludeOutput requires a specific InvokeId or InstanceId, so query each
	// specified invocation one by one to fetch its output.
	if len(invokeIds) > 0 {
		for _, invokeId := range invokeIds {
			invokeRequest := make(map[string]interface{})
			for k, v := range request {
				invokeRequest[k] = v
			}
			invokeRequest["InvokeId"] = invokeId
			invokeRequest["IncludeOutput"] = true
			// A per-invocation query returns at most one invocation, so always
			// read the first page regardless of the page_number argument.
			invokeRequest["PageNumber"] = 1
			response, err = helper.RetryWithPolicy(context.Background(), 5*time.Minute, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
				return client.RpcPost("Ecs", "2014-05-26", action, nil, invokeRequest, false)
			})
			logs.AddDebug(action, response, invokeRequest)

			if err != nil {
				return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_ecs_invocations", action, errs.AlibabaCloudSdkGoERROR)
			}

			resp, err := jsonpath.Get("$.Invocations.Invocation", response)
			if err != nil {
				// Distinguish "no invocation matched this id" — the
				// Invocations node exists but carries no Invocation entries —
				// from a malformed response where the node itself is missing;
				// only the latter is a real error.
				if _, exists := response["Invocations"]; exists {
					continue
				}
				return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.Invocations.Invocation", response)
			}
			result, _ := resp.([]interface{})
			for _, v := range result {
				item := v.(map[string]interface{})
				// An InvokeId query returns at most one invocation; skip
				// records that do not match the requested id, in case the
				// service ignores the filter.
				if fmt.Sprint(item["InvokeId"]) != invokeId {
					continue
				}
				objects = append(objects, item)
			}
		}
	}
	// The listing query below only runs when no ids are specified; when ids
	// are specified, the invocations were already fetched one by one above.
	for !idsSpecified {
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
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_ecs_invocations", action, errs.AlibabaCloudSdkGoERROR)
		}

		resp, err := jsonpath.Get("$.Invocations.Invocation", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.Invocations.Invocation", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			objects = append(objects, v.(map[string]interface{}))
		}
		if len(result) < helper.PageSizeLarge {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}
	ids := make([]string, 0)
	s := make([]map[string]interface{}, 0)
	for _, object := range objects {
		mapping := map[string]interface{}{
			"command_id":        object["CommandId"],
			"frequency":         object["Frequency"],
			"repeat_mode":       object["RepeatMode"],
			"timed":             object["Timed"],
			"invocation_id":     object["InvokeId"],
			"id":                object["InvokeId"],
			"username":          object["Username"],
			"parameters":        object["Parameters"],
			"command_type":      object["CommandType"],
			"command_name":      object["CommandName"],
			"invocation_status": object["InvocationStatus"],
			"create_time":       object["CreationTime"],
			"invoke_status":     object["InvokeStatus"],
			"command_content":   object["CommandContent"],
		}
		instanceIdItems := make([]map[string]interface{}, 0)
		if invokeInstances, ok := object["InvokeInstances"]; ok && invokeInstances != nil {
			if invokeInstance, ok := invokeInstances.(map[string]interface{})["InvokeInstance"]; ok && invokeInstance != nil {
				for _, invokeInstanceItem := range invokeInstance.([]interface{}) {
					item := invokeInstanceItem.(map[string]interface{})

					repeatsVal, err := convert.FormatInt(item["Repeats"])
					if err != nil {
						return err
					}

					droppedVal, err := convert.FormatInt(item["Dropped"])
					if err != nil {
						return err
					}

					exit_codeVal, err := convert.FormatInt(item["ExitCode"])
					if err != nil {
						return err
					}
					instanceIdItems = append(instanceIdItems, map[string]interface{}{
						"creation_time":          item["CreationTime"],
						"update_time":            item["UpdateTime"],
						"finish_time":            item["FinishTime"],
						"invocation_status":      item["InvocationStatus"],
						"repeats":                repeatsVal,
						"instance_id":            item["InstanceId"],
						"output":                 item["Output"],
						"dropped":                droppedVal,
						"stop_time":              item["StopTime"],
						"exit_code":              exit_codeVal,
						"start_time":             item["StartTime"],
						"error_info":             item["ErrorInfo"],
						"timed":                  item["Timed"],
						"error_code":             item["ErrorCode"],
						"instance_invoke_status": item["InstanceInvokeStatus"],
					})
				}
				mapping["invoke_instances"] = instanceIdItems
			}
		}

		ids = append(ids, fmt.Sprint(mapping["id"]))
		s = append(s, mapping)
	}

	d.SetId(helper.DataResourceIdHash(ids))
	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("invocations", s); err != nil {
		return errs.WrapError(err)
	}
	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), s)
	}

	return nil
}
