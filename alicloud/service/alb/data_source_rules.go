package alb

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
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func DataSourceRules() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceRulesRead,
		Schema: map[string]*schema.Schema{
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"name_regex": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringIsValidRegExp,
			},
			"load_balancer_ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"listener_ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"rule_ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Provisioning", "Configuring", "Available"}, false),
			},
			"direction": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Request", "Response"}, false),
			},
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"names": {
				Type:     schema.TypeList,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"rules": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"rule_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"load_balancer_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"listener_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"rule_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"priority": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"direction": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"rule_actions": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"type": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"order": {
										Type:     schema.TypeInt,
										Computed: true,
									},
									"fixed_response_config": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"content": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"content_type": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"http_code": {
													Type:     schema.TypeString,
													Computed: true,
												},
											},
										},
									},
									"cors_config": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"allow_origin": {
													Type:     schema.TypeList,
													Computed: true,
													Elem:     &schema.Schema{Type: schema.TypeString},
												},
												"allow_methods": {
													Type:     schema.TypeList,
													Computed: true,
													Elem:     &schema.Schema{Type: schema.TypeString},
												},
												"allow_headers": {
													Type:     schema.TypeList,
													Computed: true,
													Elem:     &schema.Schema{Type: schema.TypeString},
												},
												"expose_headers": {
													Type:     schema.TypeList,
													Computed: true,
													Elem:     &schema.Schema{Type: schema.TypeString},
												},
												"allow_credentials": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"max_age": {
													Type:     schema.TypeInt,
													Computed: true,
												},
											},
										},
									},
									"remove_header_config": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"key": {
													Type:     schema.TypeString,
													Computed: true,
												},
											},
										},
									},
									"forward_group_config": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"server_group_tuples": {
													Type:     schema.TypeList,
													Computed: true,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"server_group_id": {
																Type:     schema.TypeString,
																Computed: true,
															},
															"weight": {
																Type:     schema.TypeInt,
																Computed: true,
															},
														},
													},
												},
											},
										},
									},
									"insert_header_config": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"key": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"value": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"value_type": {
													Type:     schema.TypeString,
													Computed: true,
												},
											},
										},
									},
									"redirect_config": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"host": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"http_code": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"path": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"port": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"protocol": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"query": {
													Type:     schema.TypeString,
													Computed: true,
												},
											},
										},
									},
									"rewrite_config": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"host": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"path": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"query": {
													Type:     schema.TypeString,
													Computed: true,
												},
											},
										},
									},
									"traffic_limit_config": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"qps": {
													Type:     schema.TypeInt,
													Computed: true,
												},
											},
										},
									},
									"traffic_mirror_config": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"target_type": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"mirror_group_config": {
													Type:     schema.TypeList,
													Computed: true,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"server_group_tuples": {
																Type:     schema.TypeList,
																Computed: true,
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"server_group_id": {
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
										},
									},
								},
							},
						},
						"rule_conditions": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"type": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"cookie_config": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"values": {
													Type:     schema.TypeList,
													Computed: true,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"key": {
																Type:     schema.TypeString,
																Computed: true,
															},
															"value": {
																Type:     schema.TypeString,
																Computed: true,
															},
														},
													},
												},
											},
										},
									},
									"header_config": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"key": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"values": {
													Type:     schema.TypeList,
													Computed: true,
													Elem:     &schema.Schema{Type: schema.TypeString},
												},
											},
										},
									},
									"response_header_config": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"key": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"values": {
													Type:     schema.TypeList,
													Computed: true,
													Elem:     &schema.Schema{Type: schema.TypeString},
												},
											},
										},
									},
									"response_status_code_config": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"values": {
													Type:     schema.TypeList,
													Computed: true,
													Elem:     &schema.Schema{Type: schema.TypeString},
												},
											},
										},
									},
									"host_config": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"values": {
													Type:     schema.TypeList,
													Computed: true,
													Elem:     &schema.Schema{Type: schema.TypeString},
												},
											},
										},
									},
									"method_config": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"values": {
													Type:     schema.TypeList,
													Computed: true,
													Elem:     &schema.Schema{Type: schema.TypeString},
												},
											},
										},
									},
									"path_config": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"values": {
													Type:     schema.TypeList,
													Computed: true,
													Elem:     &schema.Schema{Type: schema.TypeString},
												},
											},
										},
									},
									"query_string_config": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"values": {
													Type:     schema.TypeList,
													Computed: true,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"key": {
																Type:     schema.TypeString,
																Computed: true,
															},
															"value": {
																Type:     schema.TypeString,
																Computed: true,
															},
														},
													},
												},
											},
										},
									},
									"source_ip_config": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"values": {
													Type:     schema.TypeList,
													Computed: true,
													Elem:     &schema.Schema{Type: schema.TypeString},
												},
											},
										},
									},
								},
							},
						},
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceRulesRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)

	action := "ListRules"
	request := make(map[string]interface{})
	request["MaxResults"] = helper.PageSizeLarge

	if v, ok := d.GetOk("load_balancer_ids"); ok {
		request["LoadBalancerIds"] = v
	}

	if v, ok := d.GetOk("listener_ids"); ok {
		request["ListenerIds"] = v
	}

	if v, ok := d.GetOk("rule_ids"); ok {
		request["RuleIds"] = v
	}

	if v, ok := d.GetOk("direction"); ok {
		request["Direction"] = v
	}

	status, statusOk := d.GetOk("status")

	var objects []map[string]interface{}
	var ruleNameRegex *regexp.Regexp
	if v, ok := d.GetOk("name_regex"); ok {
		r, err := regexp.Compile(v.(string))
		if err != nil {
			return errs.WrapError(err)
		}
		ruleNameRegex = r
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

	var response map[string]interface{}
	var err error
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("Alb", "2020-06-16", action, nil, request, true)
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
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_alb_rules", action, errs.AlibabaCloudSdkGoERROR)
		}

		resp, err := jsonpath.Get("$.Rules", response)
		totalCount, formatErr := convert.FormatInt(response["TotalCount"])
		if formatErr != nil {
			return formatErr
		}
		if totalCount != 0 && err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.Rules", response)
		}

		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			if ruleNameRegex != nil && !ruleNameRegex.MatchString(fmt.Sprint(item["RuleName"])) {
				continue
			}

			if len(idsMap) > 0 {
				if _, ok := idsMap[fmt.Sprint(item["RuleId"])]; !ok {
					continue
				}
			}

			if statusOk && status.(string) != "" && status.(string) != item["RuleStatus"].(string) {
				continue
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
	names := make([]interface{}, 0)
	s := make([]map[string]interface{}, 0)
	for _, object := range objects {

		priorityVal, err := convert.FormatInt(object["Priority"])
		if err != nil {
			return err
		}
		mapping := map[string]interface{}{
			"id":               fmt.Sprint(object["RuleId"]),
			"rule_id":          fmt.Sprint(object["RuleId"]),
			"load_balancer_id": object["LoadBalancerId"],
			"listener_id":      object["ListenerId"],
			"rule_name":        object["RuleName"],
			"priority":         priorityVal,
			"direction":        object["Direction"],
			"status":           object["RuleStatus"],
		}

		if ruleActionsList, ok := object["RuleActions"]; ok {
			ruleActionsMaps := make([]map[string]interface{}, 0)
			for _, ruleActions := range ruleActionsList.([]interface{}) {
				ruleActionsArg := ruleActions.(map[string]interface{})
				ruleActionsMap := map[string]interface{}{}
				ruleActionsMap["type"] = ruleActionsArg["Type"]
				ruleActionsArgOrder, err := convert.FormatInt(ruleActionsArg["Order"])
				if err != nil {
					return err
				}
				ruleActionsMap["order"] = ruleActionsArgOrder

				if fixedResponseConfig, ok := ruleActionsArg["FixedResponseConfig"]; ok {
					fixedResponseConfigArg := fixedResponseConfig.(map[string]interface{})
					if len(fixedResponseConfigArg) > 0 {
						fixedResponseConfigMaps := make([]map[string]interface{}, 0)
						fixedResponseConfigMap := make(map[string]interface{}, 0)
						fixedResponseConfigMap["content"] = fixedResponseConfigArg["Content"]
						fixedResponseConfigMap["content_type"] = fixedResponseConfigArg["ContentType"]
						fixedResponseConfigMap["http_code"] = fixedResponseConfigArg["HttpCode"]
						fixedResponseConfigMaps = append(fixedResponseConfigMaps, fixedResponseConfigMap)
						ruleActionsMap["fixed_response_config"] = fixedResponseConfigMaps
						ruleActionsMaps = append(ruleActionsMaps, ruleActionsMap)
					}
				}

				if forwardGroupConfig, ok := ruleActionsArg["ForwardGroupConfig"]; ok {
					forwardGroupConfigArg := forwardGroupConfig.(map[string]interface{})
					if len(forwardGroupConfigArg) > 0 {
						serverGroupTuplesMaps := make([]map[string]interface{}, 0)
						if forwardGroupConfigArgs, ok := forwardGroupConfigArg["ServerGroupTuples"].([]interface{}); ok {
							for _, serverGroupTuples := range forwardGroupConfigArgs {
								serverGroupTuplesArg := serverGroupTuples.(map[string]interface{})
								serverGroupTuplesMap := map[string]interface{}{}
								serverGroupTuplesMap["server_group_id"] = serverGroupTuplesArg["ServerGroupId"]
								serverGroupTuplesArgWeight, err := convert.FormatInt(serverGroupTuplesArg["Weight"])
								if err != nil {
									return err
								}
								serverGroupTuplesMap["weight"] = serverGroupTuplesArgWeight
								serverGroupTuplesMaps = append(serverGroupTuplesMaps, serverGroupTuplesMap)
							}
						}

						if len(serverGroupTuplesMaps) > 0 {
							forwardGroupConfigMaps := make([]map[string]interface{}, 0)
							forwardGroupConfigMap := map[string]interface{}{}
							forwardGroupConfigMap["server_group_tuples"] = serverGroupTuplesMaps
							forwardGroupConfigMaps = append(forwardGroupConfigMaps, forwardGroupConfigMap)
							ruleActionsMap["forward_group_config"] = forwardGroupConfigMaps
							ruleActionsMaps = append(ruleActionsMaps, ruleActionsMap)
						}
					}
				}

				if insertHeaderConfig, ok := ruleActionsArg["InsertHeaderConfig"]; ok {
					insertHeaderConfigArg := insertHeaderConfig.(map[string]interface{})
					if len(insertHeaderConfigArg) > 0 {
						insertHeaderConfigMaps := make([]map[string]interface{}, 0)
						insertHeaderConfigMap := make(map[string]interface{}, 0)
						insertHeaderConfigMap["key"] = insertHeaderConfigArg["Key"]
						insertHeaderConfigMap["value"] = insertHeaderConfigArg["Value"]
						insertHeaderConfigMap["value_type"] = insertHeaderConfigArg["ValueType"]
						insertHeaderConfigMaps = append(insertHeaderConfigMaps, insertHeaderConfigMap)
						ruleActionsMap["insert_header_config"] = insertHeaderConfigMaps
						ruleActionsMaps = append(ruleActionsMaps, ruleActionsMap)
					}
				}

				if removeHeaderConfig, ok := ruleActionsArg["RemoveHeaderConfig"]; ok {
					if removeHeaderConfigArg, ok := removeHeaderConfig.(map[string]interface{}); ok && len(removeHeaderConfigArg) > 0 {
						removeHeaderConfigMaps := make([]map[string]interface{}, 0)
						removeHeaderConfigMap := make(map[string]interface{}, 0)
						removeHeaderConfigMap["key"] = removeHeaderConfigArg["Key"]
						removeHeaderConfigMaps = append(removeHeaderConfigMaps, removeHeaderConfigMap)
						ruleActionsMap["remove_header_config"] = removeHeaderConfigMaps
						ruleActionsMaps = append(ruleActionsMaps, ruleActionsMap)
					}
				}

				if redirectConfig, ok := ruleActionsArg["RedirectConfig"]; ok {
					redirectConfigArg := redirectConfig.(map[string]interface{})
					if len(redirectConfigArg) > 0 {
						redirectConfigMaps := make([]map[string]interface{}, 0)
						redirectConfigMap := make(map[string]interface{}, 0)
						redirectConfigMap["host"] = redirectConfigArg["Host"]
						redirectConfigMap["http_code"] = redirectConfigArg["HttpCode"]
						redirectConfigMap["path"] = redirectConfigArg["Path"]
						redirectConfigMap["port"] = redirectConfigArg["Port"]
						redirectConfigMap["protocol"] = redirectConfigArg["Protocol"]
						redirectConfigMap["query"] = redirectConfigArg["Query"]
						redirectConfigMaps = append(redirectConfigMaps, redirectConfigMap)
						ruleActionsMap["redirect_config"] = redirectConfigMaps
						ruleActionsMaps = append(ruleActionsMaps, ruleActionsMap)
					}
				}

				if rewriteConfig, ok := ruleActionsArg["RewriteConfig"]; ok {
					rewriteConfigArg := rewriteConfig.(map[string]interface{})
					if len(rewriteConfigArg) > 0 {
						rewriteConfigMaps := make([]map[string]interface{}, 0)
						rewriteConfigMap := make(map[string]interface{}, 0)
						rewriteConfigMap["host"] = rewriteConfigArg["Host"]
						rewriteConfigMap["path"] = rewriteConfigArg["Path"]
						rewriteConfigMap["query"] = rewriteConfigArg["Query"]
						rewriteConfigMaps = append(rewriteConfigMaps, rewriteConfigMap)
						ruleActionsMap["rewrite_config"] = rewriteConfigMaps
						ruleActionsMaps = append(ruleActionsMaps, ruleActionsMap)
					}
				}

				if trafficLimitConfig, ok := ruleActionsArg["TrafficLimitConfig"]; ok {
					trafficLimitConfigArg := trafficLimitConfig.(map[string]interface{})
					if len(trafficLimitConfigArg) > 0 {
						trafficLimitConfigMaps := make([]map[string]interface{}, 0)
						trafficLimitConfigMap := make(map[string]interface{}, 0)
						trafficLimitConfigMap["qps"] = trafficLimitConfigArg["QPS"]
						trafficLimitConfigMaps = append(trafficLimitConfigMaps, trafficLimitConfigMap)
						ruleActionsMap["traffic_limit_config"] = trafficLimitConfigMaps
						ruleActionsMaps = append(ruleActionsMaps, ruleActionsMap)
					}
				}

				if trafficMirrorConfig, ok := ruleActionsArg["TrafficMirrorConfig"]; ok {
					if trafficMirrorConfigArg, ok := trafficMirrorConfig.(map[string]interface{}); ok && len(trafficMirrorConfigArg) > 0 {
						if mirrorGroupConfig, ok := trafficMirrorConfigArg["MirrorGroupConfig"]; ok {
							if mirrorGroupConfigArg, ok := mirrorGroupConfig.(map[string]interface{}); ok && len(mirrorGroupConfigArg) > 0 {
								if serverGroupTuples, ok := mirrorGroupConfigArg["ServerGroupTuples"].([]interface{}); ok {
									serverGroupTuplesMaps := make([]map[string]interface{}, 0)
									for _, item := range serverGroupTuples {
										serverGroupTuplesArg := item.(map[string]interface{})
										serverGroupTuplesMap := map[string]interface{}{}
										serverGroupTuplesMap["server_group_id"] = serverGroupTuplesArg["ServerGroupId"]
										serverGroupTuplesMaps = append(serverGroupTuplesMaps, serverGroupTuplesMap)
									}

									if len(serverGroupTuplesMaps) > 0 {
										mirrorGroupConfigMaps := make([]map[string]interface{}, 0)
										mirrorGroupConfigMaps = append(mirrorGroupConfigMaps, map[string]interface{}{
											"server_group_tuples": serverGroupTuplesMaps,
										})
										trafficMirrorConfigMaps := make([]map[string]interface{}, 0)
										trafficMirrorConfigMaps = append(trafficMirrorConfigMaps, map[string]interface{}{
											"mirror_group_config": mirrorGroupConfigMaps,
											"target_type":         trafficMirrorConfigArg["TargetType"],
										})
										ruleActionsMap["traffic_mirror_config"] = trafficMirrorConfigMaps
										ruleActionsMaps = append(ruleActionsMaps, ruleActionsMap)
									}
								}
							}
						}
					}
				}
				if corsConfig, ok := ruleActionsArg["CorsConfig"]; ok {
					if corsConfigArg, ok := corsConfig.(map[string]interface{}); ok && len(corsConfigArg) > 0 {
						corsConfigMap := make(map[string]interface{}, 0)
						if allowOrigin, ok := corsConfigArg["AllowOrigin"]; ok {
							corsConfigMap["allow_origin"] = allowOrigin
						}
						if allowMethods, ok := corsConfigArg["AllowMethods"]; ok {
							corsConfigMap["allow_methods"] = allowMethods
						}
						if allowHeaders, ok := corsConfigArg["AllowHeaders"]; ok {
							corsConfigMap["allow_headers"] = allowHeaders
						}
						if exposeHeaders, ok := corsConfigArg["ExposeHeaders"]; ok {
							corsConfigMap["expose_headers"] = exposeHeaders
						}
						if allowCredentials, ok := corsConfigArg["AllowCredentials"]; ok {
							corsConfigMap["allow_credentials"] = allowCredentials
						}
						if maxAge, ok := corsConfigArg["MaxAge"]; ok {
							maxAgeVal, err := convert.FormatInt(maxAge)
							if err != nil {
								return err
							}
							corsConfigMap["max_age"] = maxAgeVal
						}
						corsConfigMaps := make([]map[string]interface{}, 0)
						corsConfigMaps = append(corsConfigMaps, corsConfigMap)
						ruleActionsMap["cors_config"] = corsConfigMaps
						ruleActionsMaps = append(ruleActionsMaps, ruleActionsMap)
					}
				}
			}

			mapping["rule_actions"] = ruleActionsMaps
		}

		if ruleConditionsList, ok := object["RuleConditions"]; ok {
			ruleConditionsMaps := make([]map[string]interface{}, 0)
			for _, ruleConditions := range ruleConditionsList.([]interface{}) {
				ruleConditionsArg := ruleConditions.(map[string]interface{})
				ruleConditionsMap := map[string]interface{}{}
				ruleConditionsMap["type"] = ruleConditionsArg["Type"]

				if cookieConfig, ok := ruleConditionsArg["CookieConfig"]; ok {
					cookieConfigArg := cookieConfig.(map[string]interface{})
					if len(cookieConfigArg) > 0 {
						cookieConfigMaps := make([]map[string]interface{}, 0)
						valuesMaps := make([]map[string]interface{}, 0)
						for _, values := range cookieConfigArg["Values"].([]interface{}) {
							valuesArg := values.(map[string]interface{})
							valuesMap := map[string]interface{}{}
							valuesMap["key"] = valuesArg["Key"]
							valuesMap["value"] = valuesArg["Value"]
							valuesMaps = append(valuesMaps, valuesMap)
						}
						cookieConfigMap := map[string]interface{}{}
						cookieConfigMap["values"] = valuesMaps
						cookieConfigMaps = append(cookieConfigMaps, cookieConfigMap)
						ruleConditionsMap["cookie_config"] = cookieConfigMaps
						ruleConditionsMaps = append(ruleConditionsMaps, ruleConditionsMap)
					}
				}

				if headerConfig, ok := ruleConditionsArg["HeaderConfig"]; ok {
					headerConfigArg := headerConfig.(map[string]interface{})
					if len(headerConfigArg) > 0 {
						headerConfigMaps := make([]map[string]interface{}, 0)
						headerConfigMap := map[string]interface{}{}
						headerConfigMap["values"] = headerConfigArg["Values"].([]interface{})
						headerConfigMap["key"] = headerConfigArg["Key"]
						headerConfigMaps = append(headerConfigMaps, headerConfigMap)
						ruleConditionsMap["header_config"] = headerConfigMaps
						ruleConditionsMaps = append(ruleConditionsMaps, ruleConditionsMap)
					}
				}
				if responseHeaderConfig, ok := ruleConditionsArg["ResponseHeaderConfig"]; ok {
					if responseHeaderConfigArg, ok := responseHeaderConfig.(map[string]interface{}); ok && len(responseHeaderConfigArg) > 0 {
						responseHeaderConfigMaps := make([]map[string]interface{}, 0)
						responseHeaderConfigMap := map[string]interface{}{}
						responseHeaderValues, ok := responseHeaderConfigArg["Values"].([]interface{})
						if !ok {
							responseHeaderValues = make([]interface{}, 0)
						}
						responseHeaderConfigMap["values"] = responseHeaderValues
						responseHeaderConfigMap["key"] = responseHeaderConfigArg["Key"]
						responseHeaderConfigMaps = append(responseHeaderConfigMaps, responseHeaderConfigMap)
						ruleConditionsMap["response_header_config"] = responseHeaderConfigMaps
						ruleConditionsMaps = append(ruleConditionsMaps, ruleConditionsMap)
					}
				}

				if responseStatusCodeConfig, ok := ruleConditionsArg["ResponseStatusCodeConfig"]; ok {
					if responseStatusCodeConfigArg, ok := responseStatusCodeConfig.(map[string]interface{}); ok && len(responseStatusCodeConfigArg) > 0 {
						responseStatusCodeConfigMaps := make([]map[string]interface{}, 0)
						responseStatusCodeConfigMap := map[string]interface{}{}
						responseStatusCodeValues, ok := responseStatusCodeConfigArg["Values"].([]interface{})
						if !ok {
							responseStatusCodeValues = make([]interface{}, 0)
						}
						responseStatusCodeConfigMap["values"] = responseStatusCodeValues
						responseStatusCodeConfigMaps = append(responseStatusCodeConfigMaps, responseStatusCodeConfigMap)
						ruleConditionsMap["response_status_code_config"] = responseStatusCodeConfigMaps
						ruleConditionsMaps = append(ruleConditionsMaps, ruleConditionsMap)
					}
				}
				if queryStringConfig, ok := ruleConditionsArg["QueryStringConfig"]; ok {
					queryStringConfigArg := queryStringConfig.(map[string]interface{})
					if len(queryStringConfigArg) > 0 {
						queryStringConfigMaps := make([]map[string]interface{}, 0)
						queryStringValuesMaps := make([]map[string]interface{}, 0)
						for _, values := range queryStringConfigArg["Values"].([]interface{}) {
							valuesArg := values.(map[string]interface{})
							valuesMap := map[string]interface{}{}
							valuesMap["key"] = valuesArg["Key"]
							valuesMap["value"] = valuesArg["Value"]
							queryStringValuesMaps = append(queryStringValuesMaps, valuesMap)
						}
						queryStringConfigMap := map[string]interface{}{}
						queryStringConfigMap["values"] = queryStringValuesMaps
						queryStringConfigMaps = append(queryStringConfigMaps, queryStringConfigMap)
						ruleConditionsMap["query_string_config"] = queryStringConfigMaps
						ruleConditionsMaps = append(ruleConditionsMaps, ruleConditionsMap)
					}
				}

				if hostConfig, ok := ruleConditionsArg["HostConfig"]; ok {
					hostConfigArg := hostConfig.(map[string]interface{})
					if len(hostConfigArg) > 0 {
						hostConfigMaps := make([]map[string]interface{}, 0)
						hostConfigMap := map[string]interface{}{}
						hostConfigMap["values"] = hostConfigArg["Values"].([]interface{})
						hostConfigMaps = append(hostConfigMaps, hostConfigMap)
						ruleConditionsMap["host_config"] = hostConfigMaps
						ruleConditionsMaps = append(ruleConditionsMaps, ruleConditionsMap)
					}
				}

				if methodConfig, ok := ruleConditionsArg["MethodConfig"]; ok {
					methodConfigArg := methodConfig.(map[string]interface{})
					if len(methodConfigArg) > 0 {
						methodConfigMaps := make([]map[string]interface{}, 0)
						methodConfigMap := map[string]interface{}{}
						methodConfigMap["values"] = methodConfigArg["Values"].([]interface{})
						methodConfigMaps = append(methodConfigMaps, methodConfigMap)
						ruleConditionsMap["method_config"] = methodConfigMaps
						ruleConditionsMaps = append(ruleConditionsMaps, ruleConditionsMap)
					}
				}

				if pathConfig, ok := ruleConditionsArg["PathConfig"]; ok {
					pathConfigArg := pathConfig.(map[string]interface{})
					if len(pathConfigArg) > 0 {
						pathConfigMaps := make([]map[string]interface{}, 0)
						pathConfigMap := map[string]interface{}{}
						pathConfigMap["values"] = pathConfigArg["Values"].([]interface{})
						pathConfigMaps = append(pathConfigMaps, pathConfigMap)
						ruleConditionsMap["path_config"] = pathConfigMaps
						ruleConditionsMaps = append(ruleConditionsMaps, ruleConditionsMap)
					}
				}

				if sourceIpConfig, ok := ruleConditionsArg["SourceIpConfig"]; ok {
					sourceIpConfigArg := sourceIpConfig.(map[string]interface{})
					if len(sourceIpConfigArg) > 0 {
						sourceIpConfigMaps := make([]map[string]interface{}, 0)
						sourceIpConfigMap := map[string]interface{}{}
						sourceIpConfigMap["values"] = sourceIpConfigArg["Values"].([]interface{})
						sourceIpConfigMaps = append(sourceIpConfigMaps, sourceIpConfigMap)
						ruleConditionsMap["source_ip_config"] = sourceIpConfigMaps
						ruleConditionsMaps = append(ruleConditionsMaps, ruleConditionsMap)
					}
				}
			}

			mapping["rule_conditions"] = ruleConditionsMaps
		}

		ids = append(ids, fmt.Sprint(mapping["id"]))
		names = append(names, object["RuleName"])
		s = append(s, mapping)
	}

	d.SetId(helper.DataResourceIdHash(ids))

	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("names", names); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("rules", s); err != nil {
		return errs.WrapError(err)
	}

	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), s)
	}

	return nil
}
