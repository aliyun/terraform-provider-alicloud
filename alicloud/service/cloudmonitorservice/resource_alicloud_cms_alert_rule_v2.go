// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package cloudmonitorservice

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"sort"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAliCloudCmsAlertRuleV2() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudCmsAlertRuleV2Create,
		Read:   resourceAliCloudCmsAlertRuleV2Read,
		Update: resourceAliCloudCmsAlertRuleV2Update,
		Delete: resourceAliCloudCmsAlertRuleV2Delete,
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, meta interface{}) error {
			return customizeDiffCmsAlertRuleV2(d)
		},
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"action_integration_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"actions": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"enabled": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
					},
				},
			},
			"alert_rule_v2_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"annotations": {
				Type:     schema.TypeMap,
				Optional: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"arms_integration_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
					},
				},
			},
			"call_source": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringIsNotEmpty,
			},
			"condition_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"operator": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"legacy_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"legacy_raw": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"prometheus": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"prom_ql": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"times": {
										Type:     schema.TypeInt,
										Computed: true,
									},
									"severity": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"severity": {
							Type:      schema.TypeString,
							Optional:  true,
							Computed:  true,
							ForceNew:  true,
							StateFunc: cmsAlertRuleV2CanonicalSeverity,
						},
						"no_data_policy": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validation.StringInSlice([]string{"NO_DATA_TO_OK", "NO_DATA_TO_ALERT", "KEEP_LAST_STATE", "APPEND_VALUE"}, false),
						},
						"no_data_alert_severity": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validation.StringInSlice([]string{"CRITICAL", "ERROR", "WARNING", "WARN", "INFO"}, false),
						},
						"no_data_alert_level": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validation.StringInSlice([]string{"CRITICAL", "ERROR", "WARNING", "WARN", "INFO"}, false),
						},
						"no_data_duration_secs": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"no_data_append_value": {
							Type:     schema.TypeFloat,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"match_operator": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"match_field": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"match_value": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"count_operator": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"count_threshold": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"alert_count": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"triggers": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"expression_type": {
										Type:         schema.TypeString,
										Optional:     true,
										Computed:     true,
										ForceNew:     true,
										ValidateFunc: validation.StringInSlice([]string{"SIMPLE", "COMPOSITE"}, false),
									},
									"query_name": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"operator": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"threshold": {
										Type:     schema.TypeFloat,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"min": {
										Type:     schema.TypeFloat,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"max": {
										Type:     schema.TypeFloat,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"logic_operator": {
										Type:         schema.TypeString,
										Optional:     true,
										Computed:     true,
										ForceNew:     true,
										ValidateFunc: validation.StringInSlice([]string{"AND", "OR", "UNLESS"}, false),
									},
									"conditions": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										ForceNew: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"expression_type": {
													Type:         schema.TypeString,
													Optional:     true,
													Computed:     true,
													ForceNew:     true,
													ValidateFunc: validation.StringInSlice([]string{"SIMPLE"}, false),
												},
												"query_name": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
													ForceNew: true,
												},
												"operator": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
													ForceNew: true,
												},
												"threshold": {
													Type:     schema.TypeFloat,
													Optional: true,
													Computed: true,
													ForceNew: true,
												},
												"min": {
													Type:     schema.TypeFloat,
													Optional: true,
													Computed: true,
													ForceNew: true,
												},
												"max": {
													Type:     schema.TypeFloat,
													Optional: true,
													Computed: true,
													ForceNew: true,
												},
												"sensitivity": {
													Type:         schema.TypeString,
													Optional:     true,
													Computed:     true,
													ForceNew:     true,
													ValidateFunc: validation.StringInSlice([]string{"HIGH", "MEDIUM", "LOW"}, false),
												},
												"abs_deviation": {
													Type:     schema.TypeFloat,
													Optional: true,
													Computed: true,
													ForceNew: true,
												},
												"baseline_period": {
													Type:         schema.TypeString,
													Optional:     true,
													Computed:     true,
													ForceNew:     true,
													ValidateFunc: validation.StringInSlice([]string{"AUTO", "DAILY", "WEEKLY", "NONE"}, false),
												},
											},
										},
									},
									"condition": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"count_condition": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"match_field": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"match_operator": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"match_value": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"count_operator": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"count_threshold": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"duration_secs": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"severity": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
										StateFunc: func(value interface{}) string {
											return cmsAlertRuleV2CanonicalSeverity(value)
										},
									},
								},
							},
						},
						"simple_escalation": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"metric_name": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
									"escalations": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"comparison_operator": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
												"times": {
													Type:     schema.TypeInt,
													Optional: true,
													Computed: true,
												},
												"pre_condition": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
												"severity": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
												"statistics": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
												"threshold": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
											},
										},
									},
									"period": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
									},
								},
							},
						},
						"yoy_time_unit": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"compare_list": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"operator": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"aggregate": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"yoy_time_value": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"threshold": {
										Type:     schema.TypeFloat,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"yoy_time_unit": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
								},
							},
						},
						"escalation_type": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validation.StringInSlice([]string{"SIMPLE", "COMPOSITE"}, false),
						},
						"type": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"relation": {
							Type:             schema.TypeString,
							Optional:         true,
							Computed:         true,
							ForceNew:         true,
							DiffSuppressFunc: validators.UpperLowerCaseDiffSuppressFunc,
						},
						"composite_escalation": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"relation": {
										Type:             schema.TypeString,
										Optional:         true,
										Computed:         true,
										DiffSuppressFunc: validators.UpperLowerCaseDiffSuppressFunc,
									},
									"times": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
									},
									"escalations": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"metric_name": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
												"comparison_operator": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
												"pre_condition": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
												"period": {
													Type:     schema.TypeInt,
													Optional: true,
													Computed: true,
												},
												"statistics": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
												"threshold": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
											},
										},
									},
									"severity": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
								},
							},
						},
						"duration_secs": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"aggregate": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"express_escalation": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"raw_expression": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"times": {
										Type:     schema.TypeInt,
										Computed: true,
									},
									"severity": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"yoy_time_value": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"threshold_list": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"severity": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"threshold": {
										Type:     schema.TypeFloat,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
								},
							},
						},
						"threshold": {
							Type:     schema.TypeFloat,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"min": {
							Type:     schema.TypeFloat,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"max": {
							Type:     schema.TypeFloat,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"sensitivity": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validation.StringInSlice([]string{"HIGH", "MEDIUM", "LOW"}, false),
						},
						"abs_deviation": {
							Type:         schema.TypeFloat,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validation.FloatAtLeast(0),
						},
						"baseline_period": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validation.StringInSlice([]string{"AUTO", "DAILY", "WEEKLY", "NONE"}, false),
						},
						"enable_severity_suppression": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
					},
				},
			},
			"content_template": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"created_at": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"datasource_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"legacy_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"type": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"instance_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"legacy_raw": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"product_category": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"project": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"stores": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"store": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"store_type": {
										Type:         schema.TypeString,
										Optional:     true,
										Computed:     true,
										ForceNew:     true,
										ValidateFunc: validation.StringInSlice([]string{"LOG", "METRIC"}, false),
									},
								},
							},
						},
						"region_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
					},
				},
			},
			"datasource_type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"display_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"labels": {
				Type:     schema.TypeMap,
				Optional: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"notify_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"utc_offset": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"type": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"notify_strategies": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"active_days": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							Elem:     &schema.Schema{Type: schema.TypeInt},
						},
						"active_end_time": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"silence_time_secs": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"active_start_time": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"channels": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"type": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"identifiers": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										ForceNew: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
								},
							},
						},
					},
				},
			},
			"notify_strategy_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"observe_resource_global_scope": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"observe_resource_type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"observe_resource_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"entity_domain": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"entity_type": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"resources": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"relation_type": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validation.StringInSlice([]string{"ALL", "UMODEL_ENTITY", "CLOUD_INSTANCE", "GROUP_V1", "GROUP_V2", "TAG"}, false),
						},
						"namespace": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"product_category": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
					},
				},
			},
			"rca_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enable_rca": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"digital_employee_name": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
			"partition_key": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"query_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"legacy_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"prom_ql": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"legacy_raw": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"entity_filters": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"operator": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"field": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"value": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
								},
							},
						},
						"dimensions": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeMap, Elem: &schema.Schema{Type: schema.TypeString}},
						},
						"filter_list": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"type": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"value": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"key": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
								},
							},
						},
						"label_filters": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"operator": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"value": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"name": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
								},
							},
						},
						"namespace": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"metric_set": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"group_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"entity_type": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"measure_list": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"measure_code": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"group_by": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										ForceNew: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
									"window_secs": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
								},
							},
						},
						"type": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"expr": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"log_set": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"window_secs": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"offset_secs": {
							Type:         schema.TypeInt,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validation.IntBetween(0, 86400),
						},
						"aggregate": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validation.StringInSlice([]string{"AVG", "MAX", "MIN", "SUM", "LAST"}, false),
						},
						"group_type": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validation.StringInSlice([]string{"none", "label", "custom"}, false),
						},
						"group_field_list": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"queries": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"name": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"expr": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"metric_set": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"metric": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"label_filters": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										ForceNew: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"name": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
													ForceNew: true,
												},
												"operator": {
													Type:         schema.TypeString,
													Optional:     true,
													Computed:     true,
													ForceNew:     true,
													ValidateFunc: validation.StringInSlice([]string{"=", "!=", "=~", "!~"}, false),
												},
												"value": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
													ForceNew: true,
												},
											},
										},
									},
									"time_unit": {
										Type:         schema.TypeString,
										Optional:     true,
										Computed:     true,
										ForceNew:     true,
										ValidateFunc: validation.StringInSlice([]string{"day", "hour", "minute", "second"}, false),
									},
									"start": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"end": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"window": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
								},
							},
						},
						"joinings": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							MaxItems: 2,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"type": {
										Type:         schema.TypeString,
										Optional:     true,
										Computed:     true,
										ForceNew:     true,
										ValidateFunc: validation.StringInSlice([]string{"InnerJoin", "LeftJoin", "RightJoin", "FullJoin", "LeftExclude", "RightExclude", "CrossJoin", "NoJoin", "Concat"}, false),
									},
									"conditions": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										ForceNew: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"lhs_field": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
													ForceNew: true,
												},
												"rhs_field": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
													ForceNew: true,
												},
												"operator": {
													Type:         schema.TypeString,
													Optional:     true,
													Computed:     true,
													ForceNew:     true,
													ValidateFunc: validation.StringInSlice([]string{"==", "!=", "<", ">", "<=", ">="}, false),
												},
											},
										},
									},
								},
							},
						},
						"entity_domain": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"relation_type": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validation.StringInSlice([]string{"INSTANCE", "GROUP", "USER"}, false),
						},
						"metric": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"service_id_list": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"enable_data_complete_check": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"entity_fields": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"field": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"value": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
								},
							},
						},
					},
				},
			},
			"schedule_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"type": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"interval_secs": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
					},
				},
			},
			"severity_levels": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"updated_at": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"workspace": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
		},
	}
}

func cmsAlertRuleV2ManageAlertRulesRetryable(err error) bool {
	return cmsAlertRuleV2WorkspaceNotReady(err) || cmsAlertRuleV2NotificationTargetNotReady(err)
}

func cmsAlertRuleV2CreateRetryable(err error) bool {
	return cmsAlertRuleV2ManageAlertRulesRetryable(err) || helper.NeedRetry(err)
}

func cmsAlertRuleV2WorkspaceNotReady(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "parameterinvalid") && (strings.Contains(message, "工作空间不存在") || (strings.Contains(message, "workspace") && strings.Contains(message, "does not exist")))
}

func cmsAlertRuleV2NotificationTargetNotReady(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "parameterinvalid") && (strings.Contains(message, "notifyconfig.channels group contains nonexistent target") || strings.Contains(message, "notifyconfig.notifystrategies contains nonexistent target"))
}

func resourceAliCloudCmsAlertRuleV2Create(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := fmt.Sprintf("/manageAlertRules")
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	body := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	configured, err := cmsAlertRuleV2ConfigPresence(d)
	if err != nil {
		return err
	}
	if err := validateCmsAlertRuleV2ResolvedConfig(d, configured, true); err != nil {
		return err
	}
	if v, ok := d.GetOk("alert_rule_v2_id"); ok {
		request["uuid"] = v
	}
	query["RegionId"] = helper.StringPointer(client.RegionId)
	if configured["call_source"] {
		value, _ := d.Get("call_source").(string)
		query["callSource"] = helper.StringPointer(value)
	}

	if v := d.Get("notify_config"); !helper.IsNil(v) {
		request["notifyConfig"] = expandCmsAlertRuleV2NotifyConfig(v)
	}

	if v := d.Get("query_config"); !helper.IsNil(v) {
		request["queryConfig"] = expandCmsAlertRuleV2QueryConfig(v, configured)
	}

	if v := d.Get("condition_config"); !helper.IsNil(v) {
		request["conditionConfig"] = expandCmsAlertRuleV2ConditionConfig(v, configured)
	}
	if v := d.Get("observe_resource_config"); !helper.IsNil(v) {
		request["observeResourceConfig"] = expandCmsAlertRuleV2ObserveResourceConfig(v, configured)
	}
	if v := d.Get("rca_config"); !helper.IsNil(v) {
		request["rcaConfig"] = expandCmsAlertRuleV2RcaConfig(v, configured)
	}
	if configured["rca_config.digital_employee_name"] {
		if rcaConfig, ok := request["rcaConfig"].(map[string]interface{}); ok && rcaConfig["enableRca"] == true && rcaConfig["digitalEmployeeName"] == "" {
			return fmt.Errorf("rca_config.digital_employee_name must be non-empty when rca_config.enable_rca is true")
		}
	}

	armsIntegrationConfig := make(map[string]interface{})

	if v := d.Get("arms_integration_config"); !helper.IsNil(v) {
		enabled1, _ := jsonpath.Get("$[0].enabled", v)
		if enabled1 != nil && enabled1 != "" {
			armsIntegrationConfig["enabled"] = enabled1
		}

		request["armsIntegrationConfig"] = armsIntegrationConfig
	}

	if v, ok := d.GetOkExists("enabled"); ok {
		request["enabled"] = v
	}
	if v, ok := d.GetOk("labels"); ok || configured["labels"] {
		request["labels"] = v
	}
	actionIntegrationConfig := make(map[string]interface{})

	if v := d.Get("action_integration_config"); !helper.IsNil(v) {
		actions1, _ := jsonpath.Get("$[0].actions", v)
		if actionsList, ok := actions1.([]interface{}); ok && len(actionsList) > 0 {
			actionIntegrationConfig["actions"] = actions1
		}
		enabled3, _ := jsonpath.Get("$[0].enabled", v)
		if enabled3 != nil && enabled3 != "" {
			actionIntegrationConfig["enabled"] = enabled3
		}

		request["actionIntegrationConfig"] = actionIntegrationConfig
	}

	if v := d.Get("datasource_config"); !helper.IsNil(v) {
		request["datasourceConfig"] = expandCmsAlertRuleV2DatasourceConfig(v)
	}

	if v, ok := d.GetOk("annotations"); ok {
		request["annotations"] = v
	}
	if v, ok := d.GetOk("display_name"); ok {
		request["displayName"] = v
	}
	scheduleConfig := make(map[string]interface{})

	if v := d.Get("schedule_config"); !helper.IsNil(v) {
		type9, _ := jsonpath.Get("$[0].type", v)
		if type9 != nil && type9 != "" {
			scheduleConfig["type"] = type9
		}
		intervalSecs1, _ := jsonpath.Get("$[0].interval_secs", v)
		if intervalSecsInt, ok := intervalSecs1.(int); ok && intervalSecsInt != 0 {
			scheduleConfig["intervalSecs"] = intervalSecs1
		}

		request["scheduleConfig"] = scheduleConfig
	}

	if v, ok := d.GetOk("content_template"); ok {
		request["contentTemplate"] = v
	}
	if v, ok := d.GetOk("workspace"); ok {
		request["workspace"] = v
	}
	request["action"] = "CREATE"
	body = request
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RoaPost("Cms", "2024-03-30", action, query, nil, body, true)
		if err != nil {
			if cmsAlertRuleV2CreateRetryable(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_cms_alert_rule_v2", action, errs.AlibabaCloudSdkGoERROR)
	}

	id, _ := jsonpath.Get("$.data.alertRule.uuid", response)
	d.SetId(fmt.Sprint(id))

	return resourceAliCloudCmsAlertRuleV2Read(d, meta)
}

func CmsAlertRuleV2ParseQueryRelations(id string, queryConfigRaw map[string]interface{}) ([]map[string]interface{}, []map[string]interface{}, error) {
	queries := make([]map[string]interface{}, 0)
	if raw := queryConfigRaw["queries"]; raw != nil {
		for i, item := range convert.ConvertToInterfaceArray(raw) {
			m, ok := item.(map[string]interface{})
			if !ok {
				return nil, nil, fmt.Errorf("failed to parse query_config.queries.%d for %s: item is not an object", i, id)
			}
			labelFilters := make([]map[string]interface{}, 0)
			if labelFiltersRaw := m["labelFilters"]; labelFiltersRaw != nil {
				for j, labelFilterItem := range convert.ConvertToInterfaceArray(labelFiltersRaw) {
					labelFilter, ok := labelFilterItem.(map[string]interface{})
					if !ok {
						return nil, nil, fmt.Errorf("failed to parse query_config.queries.%d.label_filters.%d for %s: item is not an object", i, j, id)
					}
					labelFilters = append(labelFilters, map[string]interface{}{
						"name":     labelFilter["name"],
						"operator": labelFilter["operator"],
						"value":    labelFilter["value"],
					})
				}
			}
			queries = append(queries, map[string]interface{}{
				"name":          m["name"],
				"expr":          m["expr"],
				"metric_set":    m["metricSet"],
				"metric":        m["metric"],
				"label_filters": labelFilters,
				"time_unit":     m["timeUnit"],
				"start":         m["start"],
				"end":           m["end"],
				"window":        m["window"],
			})
		}
	}
	joinings := make([]map[string]interface{}, 0)
	if raw := queryConfigRaw["joinings"]; raw != nil {
		for i, item := range convert.ConvertToInterfaceArray(raw) {
			m, ok := item.(map[string]interface{})
			if !ok {
				return nil, nil, fmt.Errorf("failed to parse query_config.joinings.%d for %s: item is not an object", i, id)
			}
			joining := map[string]interface{}{"type": m["type"]}
			conditions := make([]map[string]interface{}, 0)
			if conditionsRaw := m["conditions"]; conditionsRaw != nil {
				for j, conditionItem := range convert.ConvertToInterfaceArray(conditionsRaw) {
					condition, ok := conditionItem.(map[string]interface{})
					if !ok {
						return nil, nil, fmt.Errorf("failed to parse query_config.joinings.%d.conditions.%d for %s: item is not an object", i, j, id)
					}
					conditions = append(conditions, map[string]interface{}{
						"lhs_field": condition["lhsField"],
						"rhs_field": condition["rhsField"],
						"operator":  condition["operator"],
					})
				}
			}
			joining["conditions"] = conditions
			joinings = append(joinings, joining)
		}
	}
	return queries, joinings, nil
}

func resourceAliCloudCmsAlertRuleV2Read(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	cmsServiceV2 := CmsServiceV2{client}

	objectRaw, err := cmsServiceV2.DescribeCmsAlertRuleV2(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_cms_alert_rule_v2 DescribeCmsAlertRuleV2 Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	var configured map[string]bool
	if rawConfig := d.GetRawConfig(); rawConfig != cty.NilVal && !rawConfig.IsNull() {
		configured, err = cmsAlertRuleV2ConfigPresence(d)
		if err != nil {
			return err
		}
	}

	d.Set("annotations", objectRaw["annotations"])
	d.Set("content_template", objectRaw["contentTemplate"])
	d.Set("created_at", objectRaw["createdAt"])
	d.Set("datasource_type", objectRaw["datasourceType"])
	d.Set("display_name", objectRaw["displayName"])
	d.Set("enabled", objectRaw["enabled"])
	if labelsRaw, ok := objectRaw["labels"].(map[string]interface{}); ok {
		userLabels := make(map[string]interface{})
		for labelKey, labelValue := range labelsRaw {
			if strings.HasPrefix(labelKey, "_cms_") {
				continue
			}
			userLabels[labelKey] = labelValue
		}
		d.Set("labels", userLabels)
	} else {
		d.Set("labels", objectRaw["labels"])
	}
	d.Set("notify_strategy_id", objectRaw["notifyStrategyId"])
	d.Set("observe_resource_global_scope", objectRaw["observeResourceGlobalScope"])
	d.Set("observe_resource_type", objectRaw["observeResourceType"])
	d.Set("partition_key", objectRaw["partitionKey"])
	d.Set("severity_levels", objectRaw["severityLevels"])
	d.Set("status", objectRaw["status"])
	d.Set("updated_at", objectRaw["updatedAt"])
	d.Set("workspace", objectRaw["workspace"])
	d.Set("alert_rule_v2_id", objectRaw["uuid"])

	previousActionIntegrationConfig := cmsAlertRuleV2FirstMap(d.Get("action_integration_config"))
	previousConditionConfig := cmsAlertRuleV2FirstMap(d.Get("condition_config"))
	actionIntegrationConfigMaps := make([]map[string]interface{}, 0)
	actionIntegrationConfigMap := make(map[string]interface{})
	actionIntegrationConfigRaw := make(map[string]interface{})
	if objectRaw["actionIntegrationConfig"] != nil {
		actionIntegrationConfigRaw = objectRaw["actionIntegrationConfig"].(map[string]interface{})
	}
	if len(actionIntegrationConfigRaw) > 0 {
		actionIntegrationConfigMap["enabled"] = actionIntegrationConfigRaw["enabled"]

		actionsRaw := make([]interface{}, 0)
		if actionIntegrationConfigRaw["actions"] != nil {
			actionsRaw = convert.ConvertToInterfaceArray(actionIntegrationConfigRaw["actions"])
		}

		actionIntegrationConfigMap["actions"] = actionsRaw
		actionIntegrationConfigMaps = append(actionIntegrationConfigMaps, actionIntegrationConfigMap)
	} else if enabled, ok := previousActionIntegrationConfig["enabled"].(bool); ok && !enabled {
		actionIntegrationConfigMaps = append(actionIntegrationConfigMaps, previousActionIntegrationConfig)
	}
	if err := d.Set("action_integration_config", actionIntegrationConfigMaps); err != nil {
		return err
	}
	previousArmsIntegrationConfig := cmsAlertRuleV2FirstMap(d.Get("arms_integration_config"))
	armsIntegrationConfigMaps := make([]map[string]interface{}, 0)
	armsIntegrationConfigRaw := make(map[string]interface{})
	if objectRaw["armsIntegrationConfig"] != nil {
		armsIntegrationConfigRaw = objectRaw["armsIntegrationConfig"].(map[string]interface{})
	}
	armsIntegrationEnabled, armsIntegrationEnabledPresent := armsIntegrationConfigRaw["enabled"]
	if !armsIntegrationEnabledPresent && previousArmsIntegrationConfig != nil {
		armsIntegrationEnabled = previousArmsIntegrationConfig["enabled"]
	}
	if armsIntegrationEnabled != nil {
		armsIntegrationConfigMaps = append(armsIntegrationConfigMaps, map[string]interface{}{"enabled": armsIntegrationEnabled})
	}
	if err := d.Set("arms_integration_config", armsIntegrationConfigMaps); err != nil {
		return err
	}
	conditionConfigMaps := make([]map[string]interface{}, 0)
	conditionConfigMap := make(map[string]interface{})

	conditionConfigRaw := make(map[string]interface{})
	if objectRaw["conditionConfig"] != nil {
		conditionConfigRaw = objectRaw["conditionConfig"].(map[string]interface{})
	}
	if len(conditionConfigRaw) > 0 {
		conditionConfigMap["aggregate"] = conditionConfigRaw["aggregate"]
		conditionConfigMap["duration_secs"] = conditionConfigRaw["durationSecs"]
		conditionConfigMap["escalation_type"] = conditionConfigRaw["escalationType"]
		conditionConfigMap["legacy_raw"] = conditionConfigRaw["legacyRaw"]
		conditionConfigMap["legacy_type"] = conditionConfigRaw["legacyType"]
		conditionConfigMap["no_data_policy"] = conditionConfigRaw["noDataPolicy"]
		conditionConfigMap["no_data_alert_severity"] = conditionConfigRaw["noDataAlertSeverity"]
		conditionConfigMap["no_data_alert_level"] = conditionConfigRaw["noDataAlertLevel"]
		conditionConfigMap["no_data_duration_secs"] = conditionConfigRaw["noDataDurationSecs"]
		conditionConfigMap["no_data_append_value"] = conditionConfigRaw["noDataAppendValue"]
		conditionConfigMap["match_operator"] = conditionConfigRaw["matchOperator"]
		conditionConfigMap["match_field"] = conditionConfigRaw["matchField"]
		conditionConfigMap["match_value"] = conditionConfigRaw["matchValue"]
		conditionConfigMap["count_operator"] = conditionConfigRaw["countOperator"]
		conditionConfigMap["count_threshold"] = conditionConfigRaw["countThreshold"]
		conditionConfigMap["alert_count"] = conditionConfigRaw["alertCount"]
		conditionConfigMap["operator"] = conditionConfigRaw["operator"]
		conditionConfigMap["relation"] = strings.ToUpper(cmsAlertRuleV2String(conditionConfigRaw["relation"]))
		conditionConfigMap["severity"] = conditionConfigRaw["severity"]
		if conditionConfigMap["severity"] == nil {
			conditionConfigMap["severity"] = previousConditionConfig["severity"]
		}
		if conditionConfigMap["severity"] == nil {
			conditionConfigMap["severity"] = ""
		}
		conditionConfigMap["severity"] = cmsAlertRuleV2CanonicalSeverity(conditionConfigMap["severity"])
		conditionConfigMap["threshold"] = conditionConfigRaw["threshold"]
		conditionConfigMap["min"] = conditionConfigRaw["min"]
		conditionConfigMap["max"] = conditionConfigRaw["max"]
		conditionConfigMap["sensitivity"] = conditionConfigRaw["sensitivity"]
		conditionConfigMap["abs_deviation"] = conditionConfigRaw["absDeviation"]
		conditionConfigMap["baseline_period"] = conditionConfigRaw["baselinePeriod"]
		conditionConfigMap["enable_severity_suppression"] = conditionConfigRaw["enableSeveritySuppression"]
		conditionConfigMap["type"] = conditionConfigRaw["type"]
		conditionConfigMap["yoy_time_unit"] = conditionConfigRaw["yoyTimeUnit"]
		conditionConfigMap["yoy_time_value"] = conditionConfigRaw["yoyTimeValue"]

		compareListRaw := conditionConfigRaw["compareList"]
		compareListMaps := make([]map[string]interface{}, 0)
		if compareListRaw != nil {
			for _, compareListChildRaw := range convert.ConvertToInterfaceArray(compareListRaw) {
				compareListMap := make(map[string]interface{})

				compareListChildRaw := compareListChildRaw.(map[string]interface{})
				compareListMap["aggregate"] = compareListChildRaw["aggregate"]
				compareListMap["operator"] = compareListChildRaw["operator"]
				compareListMap["threshold"] = compareListChildRaw["threshold"]
				compareListMap["yoy_time_unit"] = compareListChildRaw["yoyTimeUnit"]
				compareListMap["yoy_time_value"] = compareListChildRaw["yoyTimeValue"]

				compareListMaps = append(compareListMaps, compareListMap)
			}
		}
		conditionConfigMap["compare_list"] = cmsAlertRuleV2OrderedMaps(d.Get("condition_config.0.compare_list"), compareListMaps, "aggregate", "operator", "yoy_time_unit", "yoy_time_value", "threshold")
		compositeEscalationMaps := make([]map[string]interface{}, 0)
		compositeEscalationMap := make(map[string]interface{})

		compositeEscalationRaw := make(map[string]interface{})
		if conditionConfigRaw["compositeEscalation"] != nil {
			compositeEscalationRaw = conditionConfigRaw["compositeEscalation"].(map[string]interface{})
		}
		if len(compositeEscalationRaw) > 0 {
			compositeEscalationMap["relation"] = strings.ToUpper(cmsAlertRuleV2String(compositeEscalationRaw["relation"]))
			compositeEscalationMap["severity"] = compositeEscalationRaw["severity"]
			compositeEscalationMap["times"] = compositeEscalationRaw["times"]

			escalationsRaw := compositeEscalationRaw["escalations"]
			escalationsMaps := make([]map[string]interface{}, 0)
			if escalationsRaw != nil {
				for _, escalationsChildRaw := range convert.ConvertToInterfaceArray(escalationsRaw) {
					escalationsMap := make(map[string]interface{})

					escalationsChildRaw := escalationsChildRaw.(map[string]interface{})
					escalationsMap["comparison_operator"] = escalationsChildRaw["comparisonOperator"]
					escalationsMap["metric_name"] = escalationsChildRaw["metricName"]
					escalationsMap["period"] = escalationsChildRaw["period"]
					escalationsMap["pre_condition"] = cmsAlertRuleV2String(escalationsChildRaw["preCondition"])
					escalationsMap["statistics"] = escalationsChildRaw["statistics"]
					escalationsMap["threshold"] = escalationsChildRaw["threshold"]

					escalationsMaps = append(escalationsMaps, escalationsMap)
				}
			}
			compositeEscalationMap["escalations"] = cmsAlertRuleV2OrderedMaps(d.Get("condition_config.0.composite_escalation.0.escalations"), escalationsMaps, "metric_name")
			compositeEscalationMaps = append(compositeEscalationMaps, compositeEscalationMap)
		}
		conditionConfigMap["composite_escalation"] = compositeEscalationMaps
		expressEscalationMaps := make([]map[string]interface{}, 0)
		expressEscalationMap := make(map[string]interface{})

		expressEscalationRaw := make(map[string]interface{})
		if conditionConfigRaw["expressEscalation"] != nil {
			expressEscalationRaw = conditionConfigRaw["expressEscalation"].(map[string]interface{})
		}
		if len(expressEscalationRaw) > 0 {
			expressEscalationMap["raw_expression"] = expressEscalationRaw["rawExpression"]
			expressEscalationMap["severity"] = expressEscalationRaw["severity"]
			expressEscalationMap["times"] = expressEscalationRaw["times"]

			expressEscalationMaps = append(expressEscalationMaps, expressEscalationMap)
		}
		conditionConfigMap["express_escalation"] = expressEscalationMaps
		prometheusMaps := make([]map[string]interface{}, 0)
		prometheusMap := make(map[string]interface{})

		prometheusRaw := make(map[string]interface{})
		if conditionConfigRaw["prometheus"] != nil {
			prometheusRaw = conditionConfigRaw["prometheus"].(map[string]interface{})
		}
		if len(prometheusRaw) > 0 {
			prometheusMap["prom_ql"] = prometheusRaw["promQl"]
			prometheusMap["severity"] = prometheusRaw["severity"]
			prometheusMap["times"] = prometheusRaw["times"]

			prometheusMaps = append(prometheusMaps, prometheusMap)
		}
		conditionConfigMap["prometheus"] = prometheusMaps
		simpleEscalationMaps := make([]map[string]interface{}, 0)
		simpleEscalationMap := make(map[string]interface{})

		simpleEscalationRaw := make(map[string]interface{})
		if conditionConfigRaw["simpleEscalation"] != nil {
			simpleEscalationRaw = conditionConfigRaw["simpleEscalation"].(map[string]interface{})
		}
		if len(simpleEscalationRaw) > 0 {
			simpleEscalationMap["metric_name"] = simpleEscalationRaw["metricName"]
			simpleEscalationMap["period"] = simpleEscalationRaw["period"]

			escalationsRaw := simpleEscalationRaw["escalations"]
			escalationsMaps := make([]map[string]interface{}, 0)
			if escalationsRaw != nil {
				for _, escalationsChildRaw := range convert.ConvertToInterfaceArray(escalationsRaw) {
					escalationsMap := make(map[string]interface{})

					escalationsChildRaw := escalationsChildRaw.(map[string]interface{})
					escalationsMap["comparison_operator"] = escalationsChildRaw["comparisonOperator"]
					escalationsMap["pre_condition"] = cmsAlertRuleV2String(escalationsChildRaw["preCondition"])
					escalationsMap["severity"] = escalationsChildRaw["severity"]
					escalationsMap["statistics"] = escalationsChildRaw["statistics"]
					escalationsMap["threshold"] = escalationsChildRaw["threshold"]
					escalationsMap["times"] = escalationsChildRaw["times"]

					escalationsMaps = append(escalationsMaps, escalationsMap)
				}
			}
			simpleEscalationMap["escalations"] = cmsAlertRuleV2OrderedMaps(d.Get("condition_config.0.simple_escalation.0.escalations"), escalationsMaps, "severity", "comparison_operator", "threshold")
			simpleEscalationMaps = append(simpleEscalationMaps, simpleEscalationMap)
		}
		conditionConfigMap["simple_escalation"] = simpleEscalationMaps

		triggersRaw := conditionConfigRaw["triggers"]
		triggersMaps := make([]map[string]interface{}, 0)
		if triggersRaw != nil {
			for i, triggersChildRaw := range convert.ConvertToInterfaceArray(triggersRaw) {
				triggersChildMap, ok := triggersChildRaw.(map[string]interface{})
				if !ok {
					return fmt.Errorf("failed to parse condition_config.triggers for %s: item is not an object", d.Id())
				}
				conditions := make([]map[string]interface{}, 0)
				if conditionsRaw := triggersChildMap["conditions"]; conditionsRaw != nil {
					for j, conditionItem := range convert.ConvertToInterfaceArray(conditionsRaw) {
						condition, ok := conditionItem.(map[string]interface{})
						if !ok {
							return fmt.Errorf("failed to parse condition_config.triggers.%d.conditions.%d for %s: item is not an object", i, j, d.Id())
						}
						expressionType := condition["expressionType"]
						if expressionType == nil || expressionType == "" {
							expressionType = "SIMPLE"
						}
						conditions = append(conditions, map[string]interface{}{
							"expression_type": expressionType,
							"query_name":      condition["queryName"],
							"operator":        condition["operator"],
							"threshold":       condition["threshold"],
							"min":             condition["min"],
							"max":             condition["max"],
							"sensitivity":     condition["sensitivity"],
							"abs_deviation":   condition["absDeviation"],
							"baseline_period": condition["baselinePeriod"],
						})
					}
				}
				triggersMaps = append(triggersMaps, map[string]interface{}{
					"expression_type": triggersChildMap["expressionType"],
					"query_name":      triggersChildMap["queryName"],
					"operator":        triggersChildMap["operator"],
					"threshold":       triggersChildMap["threshold"],
					"min":             triggersChildMap["min"],
					"max":             triggersChildMap["max"],
					"logic_operator":  triggersChildMap["logicOperator"],
					"conditions":      conditions,
					"condition":       triggersChildMap["condition"],
					"count_condition": triggersChildMap["countCondition"],
					"match_field":     triggersChildMap["matchField"],
					"match_operator":  triggersChildMap["matchOperator"],
					"match_value":     triggersChildMap["matchValue"],
					"count_operator":  triggersChildMap["countOperator"],
					"count_threshold": triggersChildMap["countThreshold"],
					"duration_secs":   triggersChildMap["durationSecs"],
					"severity":        cmsAlertRuleV2CanonicalSeverity(triggersChildMap["severity"]),
				})
			}
		}
		var orderedTriggers []map[string]interface{}
		if conditionConfigRaw["type"] == "SLS_MULTI_CONDITION" {
			orderedTriggers = cmsAlertRuleV2OrderedMaps(d.Get("condition_config.0.triggers"), triggersMaps, "condition", "count_condition", "operator", "severity")
		} else {
			orderedTriggers = cmsAlertRuleV2OrderedTriggerMaps(d.Get("condition_config.0.triggers"), triggersMaps, configured, d.Get("condition_config.0.duration_secs"))
		}
		previousTriggers, _ := d.Get("condition_config.0.triggers").([]interface{})
		for i, trigger := range orderedTriggers {
			trigger["severity"] = cmsAlertRuleV2CanonicalSeverity(trigger["severity"])
			if i < len(previousTriggers) {
				if previousTrigger, ok := previousTriggers[i].(map[string]interface{}); ok {
					conditions, _ := trigger["conditions"].([]map[string]interface{})
					trigger["conditions"] = cmsAlertRuleV2OrderedMaps(previousTrigger["conditions"], conditions, "query_name", "operator", "threshold", "min", "max")
				}
			}
		}
		conditionConfigMap["triggers"] = orderedTriggers

		thresholdListRaw := conditionConfigRaw["thresholdList"]
		thresholdListMaps := make([]map[string]interface{}, 0)
		if thresholdListRaw != nil {
			for _, thresholdListChildRaw := range convert.ConvertToInterfaceArray(thresholdListRaw) {
				thresholdListMap := make(map[string]interface{})

				thresholdListChildRaw := thresholdListChildRaw.(map[string]interface{})
				thresholdListMap["severity"] = thresholdListChildRaw["severity"]
				thresholdListMap["threshold"] = thresholdListChildRaw["threshold"]

				thresholdListMaps = append(thresholdListMaps, thresholdListMap)
			}
		}
		conditionConfigMap["threshold_list"] = cmsAlertRuleV2OrderedMaps(d.Get("condition_config.0.threshold_list"), thresholdListMaps, "severity")
		conditionConfigMaps = append(conditionConfigMaps, conditionConfigMap)
	}
	if err := d.Set("condition_config", conditionConfigMaps); err != nil {
		return err
	}
	datasourceConfigMaps := make([]map[string]interface{}, 0)
	datasourceConfigMap := make(map[string]interface{})
	datasourceConfigRaw := make(map[string]interface{})
	if objectRaw["datasourceConfig"] != nil {
		datasourceConfigRaw = objectRaw["datasourceConfig"].(map[string]interface{})
	}
	if len(datasourceConfigRaw) > 0 {
		datasourceConfigMap["instance_id"] = datasourceConfigRaw["instanceId"]
		datasourceConfigMap["legacy_raw"] = datasourceConfigRaw["legacyRaw"]
		datasourceConfigMap["legacy_type"] = datasourceConfigRaw["legacyType"]
		datasourceConfigMap["product_category"] = datasourceConfigRaw["productCategory"]
		datasourceConfigMap["project"] = datasourceConfigRaw["project"]
		datasourceConfigMap["region_id"] = datasourceConfigRaw["regionId"]
		datasourceConfigMap["type"] = datasourceConfigRaw["type"]
		storesRaw := datasourceConfigRaw["stores"]
		storesMaps := make([]map[string]interface{}, 0)
		if storesRaw != nil {
			for _, storesChildRaw := range convert.ConvertToInterfaceArray(storesRaw) {
				storesChildMap, ok := storesChildRaw.(map[string]interface{})
				if !ok {
					return fmt.Errorf("failed to parse datasource_config.stores for %s: item is not an object", d.Id())
				}
				storesMaps = append(storesMaps, map[string]interface{}{
					"store":      storesChildMap["store"],
					"store_type": storesChildMap["storeType"],
				})
			}
		}
		datasourceConfigMap["stores"] = cmsAlertRuleV2OrderedMaps(d.Get("datasource_config.0.stores"), storesMaps, "store", "store_type")

		datasourceConfigMaps = append(datasourceConfigMaps, datasourceConfigMap)
	}
	if err := d.Set("datasource_config", datasourceConfigMaps); err != nil {
		return err
	}
	notifyConfigMaps := make([]map[string]interface{}, 0)
	notifyConfigMap := make(map[string]interface{})
	notifyConfigRaw := make(map[string]interface{})
	if objectRaw["notifyConfig"] != nil {
		notifyConfigRaw = objectRaw["notifyConfig"].(map[string]interface{})
	}
	if len(notifyConfigRaw) > 0 {
		notifyConfigMap["active_end_time"] = notifyConfigRaw["activeEndTime"]
		notifyConfigMap["active_start_time"] = notifyConfigRaw["activeStartTime"]
		notifyConfigMap["silence_time_secs"] = notifyConfigRaw["silenceTimeSecs"]
		notifyConfigMap["type"] = notifyConfigRaw["type"]
		notifyConfigMap["utc_offset"] = notifyConfigRaw["utcOffset"]

		activeDaysRaw := make([]interface{}, 0)
		if notifyConfigRaw["activeDays"] != nil {
			activeDaysRaw = convert.ConvertToInterfaceArray(notifyConfigRaw["activeDays"])
		}

		notifyConfigMap["active_days"] = activeDaysRaw
		channelsRaw := notifyConfigRaw["channels"]
		channelsMaps := make([]map[string]interface{}, 0)
		if channelsRaw != nil {
			for _, channelsChildRaw := range convert.ConvertToInterfaceArray(channelsRaw) {
				channelsMap := make(map[string]interface{})
				channelsChildRaw := channelsChildRaw.(map[string]interface{})
				channelsMap["type"] = channelsChildRaw["type"]

				identifiersRaw := make([]interface{}, 0)
				if channelsChildRaw["identifiers"] != nil {
					identifiersRaw = convert.ConvertToInterfaceArray(channelsChildRaw["identifiers"])
				}

				channelsMap["identifiers"] = identifiersRaw
				channelsMaps = append(channelsMaps, channelsMap)
			}
		}
		notifyConfigMap["channels"] = cmsAlertRuleV2OrderedMaps(d.Get("notify_config.0.channels"), channelsMaps, "type", "identifiers")
		notifyStrategiesRaw := make([]interface{}, 0)
		if notifyConfigRaw["notifyStrategies"] != nil {
			notifyStrategiesRaw = convert.ConvertToInterfaceArray(notifyConfigRaw["notifyStrategies"])
		}

		notifyConfigMap["notify_strategies"] = notifyStrategiesRaw
		notifyConfigMaps = append(notifyConfigMaps, notifyConfigMap)
	}
	if err := d.Set("notify_config", notifyConfigMaps); err != nil {
		return err
	}
	queryConfigMaps := make([]map[string]interface{}, 0)
	queryConfigMap := make(map[string]interface{})
	queryConfigRaw := make(map[string]interface{})
	if objectRaw["queryConfig"] != nil {
		queryConfigRaw = objectRaw["queryConfig"].(map[string]interface{})
	}
	if len(queryConfigRaw) > 0 {
		queryConfigMap["enable_data_complete_check"] = queryConfigRaw["enableDataCompleteCheck"]
		queryConfigMap["entity_domain"] = queryConfigRaw["entityDomain"]
		queryConfigMap["entity_type"] = queryConfigRaw["entityType"]
		queryConfigMap["expr"] = queryConfigRaw["expr"]
		queryConfigMap["log_set"] = queryConfigRaw["logSet"]
		queryConfigMap["window_secs"] = queryConfigRaw["windowSecs"]
		queryConfigMap["offset_secs"] = queryConfigRaw["offsetSecs"]
		queryConfigMap["aggregate"] = queryConfigRaw["aggregate"]
		queryConfigMap["group_type"] = queryConfigRaw["groupType"]
		queryConfigMap["group_field_list"] = cmsAlertRuleV2OrderedStrings(d.Get("query_config.0.group_field_list"), queryConfigRaw["groupFieldList"])
		queryConfigMap["group_id"] = queryConfigRaw["groupId"]
		queryConfigMap["legacy_raw"] = queryConfigRaw["legacyRaw"]
		queryConfigMap["legacy_type"] = queryConfigRaw["legacyType"]
		queryConfigMap["metric"] = queryConfigRaw["metric"]
		queryConfigMap["metric_set"] = queryConfigRaw["metricSet"]
		queryConfigMap["namespace"] = queryConfigRaw["namespace"]
		queryConfigMap["prom_ql"] = queryConfigRaw["promQl"]
		queryConfigMap["relation_type"] = queryConfigRaw["relationType"]
		queryConfigMap["type"] = queryConfigRaw["type"]

		queryConfigMap["dimensions"] = cmsAlertRuleV2OrderedStrings(d.Get("query_config.0.dimensions"), queryConfigRaw["dimensions"])
		queries, joinings, err := CmsAlertRuleV2ParseQueryRelations(d.Id(), queryConfigRaw)
		if err != nil {
			return err
		}
		var orderedQueries []map[string]interface{}
		if queryConfigRaw["type"] == "PROMETHEUS_MULTI_QUERY" || queryConfigRaw["type"] == "UMODEL_METRICSET_MULTI_QUERY" {
			orderedQueries = cmsAlertRuleV2OrderedMaps(d.Get("query_config.0.queries"), queries, "name")
		} else {
			orderedQueries = cmsAlertRuleV2OrderedMaps(d.Get("query_config.0.queries"), queries, "expr", "time_unit", "start", "end", "window")
		}
		previousQueries, _ := d.Get("query_config.0.queries").([]interface{})
		for i, query := range orderedQueries {
			if i < len(previousQueries) {
				if previousQuery, ok := previousQueries[i].(map[string]interface{}); ok {
					labelFilters, _ := query["label_filters"].([]map[string]interface{})
					query["label_filters"] = cmsAlertRuleV2OrderedMaps(previousQuery["label_filters"], labelFilters, "name", "operator", "value")
				}
			}
		}
		queryConfigMap["queries"] = orderedQueries
		previousJoinings, _ := d.Get("query_config.0.joinings").([]interface{})
		for i, joiningMap := range joinings {
			if i >= len(previousJoinings) {
				break
			}
			previousJoining, ok := previousJoinings[i].(map[string]interface{})
			if !ok {
				continue
			}
			conditions, _ := joiningMap["conditions"].([]map[string]interface{})
			joiningMap["conditions"] = cmsAlertRuleV2OrderedMaps(previousJoining["conditions"], conditions, "lhs_field", "rhs_field", "operator")
		}
		queryConfigMap["joinings"] = joinings

		entityFieldsRaw := queryConfigRaw["entityFields"]
		entityFieldsMaps := make([]map[string]interface{}, 0)
		if entityFieldsRaw != nil {
			for _, entityFieldsChildRaw := range convert.ConvertToInterfaceArray(entityFieldsRaw) {
				entityFieldsMap := make(map[string]interface{})

				entityFieldsChildRaw := entityFieldsChildRaw.(map[string]interface{})
				entityFieldsMap["field"] = entityFieldsChildRaw["field"]
				entityFieldsMap["value"] = entityFieldsChildRaw["value"]

				entityFieldsMaps = append(entityFieldsMaps, entityFieldsMap)
			}
		}
		queryConfigMap["entity_fields"] = cmsAlertRuleV2OrderedMaps(d.Get("query_config.0.entity_fields"), entityFieldsMaps, "field", "value")
		entityFiltersRaw := queryConfigRaw["entityFilters"]
		entityFiltersMaps := make([]map[string]interface{}, 0)
		if entityFiltersRaw != nil {
			for _, entityFiltersChildRaw := range convert.ConvertToInterfaceArray(entityFiltersRaw) {
				entityFiltersMap := make(map[string]interface{})
				entityFiltersChildRaw := entityFiltersChildRaw.(map[string]interface{})
				entityFiltersMap["field"] = entityFiltersChildRaw["field"]
				entityFiltersMap["operator"] = entityFiltersChildRaw["operator"]
				entityFiltersMap["value"] = entityFiltersChildRaw["value"]

				entityFiltersMaps = append(entityFiltersMaps, entityFiltersMap)
			}
		}
		queryConfigMap["entity_filters"] = cmsAlertRuleV2OrderedMaps(d.Get("query_config.0.entity_filters"), entityFiltersMaps, "field", "operator", "value")

		filterListRaw := queryConfigRaw["filterList"]
		filterListMaps := make([]map[string]interface{}, 0)
		if filterListRaw != nil {
			for _, filterListChildRaw := range convert.ConvertToInterfaceArray(filterListRaw) {
				filterListMap := make(map[string]interface{})

				filterListChildRaw := filterListChildRaw.(map[string]interface{})
				filterListMap["key"] = filterListChildRaw["key"]
				filterListMap["type"] = filterListChildRaw["type"]
				filterListMap["value"] = cmsAlertRuleV2String(filterListChildRaw["value"])

				filterListMaps = append(filterListMaps, filterListMap)
			}
		}
		queryConfigMap["filter_list"] = cmsAlertRuleV2OrderedMaps(d.Get("query_config.0.filter_list"), filterListMaps, "key", "type", "value")

		labelFiltersRaw := queryConfigRaw["labelFilters"]
		labelFiltersMaps := make([]map[string]interface{}, 0)
		if labelFiltersRaw != nil {
			for _, labelFiltersChildRaw := range convert.ConvertToInterfaceArray(labelFiltersRaw) {
				labelFiltersMap := make(map[string]interface{})

				labelFiltersChildRaw := labelFiltersChildRaw.(map[string]interface{})
				labelFiltersMap["name"] = labelFiltersChildRaw["name"]
				labelFiltersMap["operator"] = labelFiltersChildRaw["operator"]
				labelFiltersMap["value"] = labelFiltersChildRaw["value"]

				labelFiltersMaps = append(labelFiltersMaps, labelFiltersMap)
			}
		}
		queryConfigMap["label_filters"] = cmsAlertRuleV2OrderedMaps(d.Get("query_config.0.label_filters"), labelFiltersMaps, "name", "operator", "value")

		measureListRaw := queryConfigRaw["measureList"]
		measureListMaps := make([]map[string]interface{}, 0)
		if measureListRaw != nil {
			for _, measureListChildRaw := range convert.ConvertToInterfaceArray(measureListRaw) {
				measureListMap := make(map[string]interface{})

				measureListChildRaw := measureListChildRaw.(map[string]interface{})
				measureListMap["measure_code"] = measureListChildRaw["measureCode"]
				measureListMap["window_secs"] = measureListChildRaw["windowSecs"]

				groupByRaw := make([]interface{}, 0)
				if measureListChildRaw["groupBy"] != nil {
					groupByRaw = convert.ConvertToInterfaceArray(measureListChildRaw["groupBy"])
				}

				measureListMap["group_by"] = groupByRaw
				measureListMaps = append(measureListMaps, measureListMap)
			}
		}
		queryConfigMap["measure_list"] = cmsAlertRuleV2OrderedMaps(d.Get("query_config.0.measure_list"), measureListMaps, "measure_code")

		serviceIdListRaw := make([]interface{}, 0)
		if queryConfigRaw["serviceIdList"] != nil {
			serviceIdListRaw = convert.ConvertToInterfaceArray(queryConfigRaw["serviceIdList"])
		}

		queryConfigMap["service_id_list"] = cmsAlertRuleV2OrderedStrings(d.Get("query_config.0.service_id_list"), serviceIdListRaw)
		queryConfigMaps = append(queryConfigMaps, queryConfigMap)
	}
	if err := d.Set("query_config", queryConfigMaps); err != nil {
		return err
	}
	observeResourceConfigMaps := make([]map[string]interface{}, 0)
	if observeResourceConfigRaw, ok := objectRaw["observeResourceConfig"].(map[string]interface{}); ok && len(observeResourceConfigRaw) > 0 {
		resources := d.Get("observe_resource_config.0.resources")
		if _, present := observeResourceConfigRaw["resources"]; present {
			resources = cmsAlertRuleV2OrderedStrings(resources, observeResourceConfigRaw["resources"])
		}
		observeResourceConfigMaps = append(observeResourceConfigMaps, map[string]interface{}{
			"entity_domain":    observeResourceConfigRaw["entityDomain"],
			"entity_type":      observeResourceConfigRaw["entityType"],
			"resources":        resources,
			"relation_type":    observeResourceConfigRaw["relationType"],
			"namespace":        observeResourceConfigRaw["namespace"],
			"product_category": observeResourceConfigRaw["productCategory"],
		})
	}
	if err := d.Set("observe_resource_config", observeResourceConfigMaps); err != nil {
		return err
	}
	rcaConfigMaps := make([]map[string]interface{}, 0)
	rcaConfigRaw, rcaConfigPresent := objectRaw["rcaConfig"]
	if rcaConfigPresent {
		if rcaConfigMap, ok := rcaConfigRaw.(map[string]interface{}); ok && len(rcaConfigMap) > 0 {
			previousRca := cmsAlertRuleV2FirstMap(d.Get("rca_config"))
			enableRca, enableRcaPresent := rcaConfigMap["enableRca"]
			if !enableRcaPresent && previousRca != nil {
				enableRca = previousRca["enable_rca"]
			}
			digitalEmployeeName, digitalEmployeeNamePresent := rcaConfigMap["digitalEmployeeName"]
			if !digitalEmployeeNamePresent && previousRca != nil {
				digitalEmployeeName = previousRca["digital_employee_name"]
			}
			rcaConfigMaps = append(rcaConfigMaps, map[string]interface{}{
				"enable_rca":            enableRca,
				"digital_employee_name": digitalEmployeeName,
			})
		}
	} else {
		if previousRca, ok := d.Get("rca_config").([]interface{}); ok {
			for _, item := range previousRca {
				if block, ok := item.(map[string]interface{}); ok {
					rcaConfigMaps = append(rcaConfigMaps, block)
				}
			}
		}
	}
	if err := d.Set("rca_config", rcaConfigMaps); err != nil {
		return err
	}
	scheduleConfigMaps := make([]map[string]interface{}, 0)
	scheduleConfigMap := make(map[string]interface{})

	scheduleConfigRaw := make(map[string]interface{})
	if objectRaw["scheduleConfig"] != nil {
		scheduleConfigRaw = objectRaw["scheduleConfig"].(map[string]interface{})
	}
	if len(scheduleConfigRaw) > 0 {
		scheduleConfigMap["interval_secs"] = scheduleConfigRaw["intervalSecs"]
		scheduleConfigMap["type"] = scheduleConfigRaw["type"]

		scheduleConfigMaps = append(scheduleConfigMaps, scheduleConfigMap)
	}
	if err := d.Set("schedule_config", scheduleConfigMaps); err != nil {
		return err
	}

	d.Set("alert_rule_v2_id", d.Id())

	return nil
}

func resourceAliCloudCmsAlertRuleV2Update(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	var body map[string]interface{}
	update := false

	var err error
	action := fmt.Sprintf("/manageAlertRules")
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})
	request["uuid"] = d.Id()
	query["RegionId"] = helper.StringPointer(client.RegionId)
	configured, err := cmsAlertRuleV2ConfigPresence(d)
	if err != nil {
		return err
	}
	if err := validateCmsAlertRuleV2ResolvedConfig(d, configured, false); err != nil {
		return err
	}
	if configured["call_source"] {
		value, _ := d.Get("call_source").(string)
		query["callSource"] = helper.StringPointer(value)
	}
	if d.HasChange("call_source") {
		update = true
	}
	if d.HasChange("notify_config") {
		update = true
	}
	if v := d.Get("notify_config"); !helper.IsNil(v) || d.HasChange("notify_config") {
		request["notifyConfig"] = expandCmsAlertRuleV2NotifyConfig(v)
	}

	if d.HasChange("query_config") {
		update = true
	}
	if v := d.Get("query_config"); !helper.IsNil(v) || d.HasChange("query_config") {
		request["queryConfig"] = expandCmsAlertRuleV2QueryConfig(v, configured)
	}

	if d.HasChange("condition_config") {
		update = true
	}
	if v := d.Get("condition_config"); !helper.IsNil(v) || d.HasChange("condition_config") {
		request["conditionConfig"] = expandCmsAlertRuleV2ConditionConfig(v, configured)
	}
	if v := d.Get("observe_resource_config"); !helper.IsNil(v) {
		observeResourceConfig := expandCmsAlertRuleV2ObserveResourceConfig(v, configured)
		relationType, _ := observeResourceConfig["relationType"].(string)
		switch relationType {
		case "ALL", "CLOUD_INSTANCE", "GROUP_V1", "GROUP_V2", "TAG":
			if len(observeResourceConfig) > 0 {
				request["observeResourceConfig"] = observeResourceConfig
			}
		}
	}
	if d.HasChange("rca_config") {
		update = true
	}
	if v := d.Get("rca_config"); !helper.IsNil(v) || d.HasChange("rca_config") {
		request["rcaConfig"] = expandCmsAlertRuleV2RcaConfig(v, configured)
	}

	if d.HasChange("arms_integration_config") {
		update = true
	}
	armsIntegrationConfig := make(map[string]interface{})

	if v := d.Get("arms_integration_config"); !helper.IsNil(v) || d.HasChange("arms_integration_config") {
		enabled1, _ := jsonpath.Get("$[0].enabled", v)
		if enabled1 != nil && enabled1 != "" {
			armsIntegrationConfig["enabled"] = enabled1
		}

		request["armsIntegrationConfig"] = armsIntegrationConfig
	}

	if d.HasChange("enabled") {
		update = true
	}
	if v, ok := d.GetOkExists("enabled"); ok || d.HasChange("enabled") {
		request["enabled"] = v
	}
	if d.HasChange("labels") {
		update = true
	}
	if v, ok := d.GetOk("labels"); ok || d.HasChange("labels") || configured["labels"] {
		request["labels"] = v
	}
	if d.HasChange("action_integration_config") {
		update = true
	}
	actionIntegrationConfig := make(map[string]interface{})

	if v := d.Get("action_integration_config"); !helper.IsNil(v) || d.HasChange("action_integration_config") {
		actions1, _ := jsonpath.Get("$[0].actions", v)
		if actionsList, ok := actions1.([]interface{}); ok && len(actionsList) > 0 {
			actionIntegrationConfig["actions"] = actions1
		}
		enabled3, _ := jsonpath.Get("$[0].enabled", v)
		if enabled3 != nil && enabled3 != "" {
			actionIntegrationConfig["enabled"] = enabled3
		}

		request["actionIntegrationConfig"] = actionIntegrationConfig
	}

	if d.HasChange("datasource_config") {
		update = true
	}
	if v := d.Get("datasource_config"); !helper.IsNil(v) || d.HasChange("datasource_config") {
		request["datasourceConfig"] = expandCmsAlertRuleV2DatasourceConfig(v)
	}

	if d.HasChange("annotations") {
		update = true
	}
	if v, ok := d.GetOk("annotations"); ok || d.HasChange("annotations") {
		request["annotations"] = v
	}
	if d.HasChange("display_name") {
		update = true
	}
	if v, ok := d.GetOk("display_name"); ok || d.HasChange("display_name") {
		request["displayName"] = v
	}
	if d.HasChange("schedule_config") {
		update = true
	}
	scheduleConfig := make(map[string]interface{})

	if v := d.Get("schedule_config"); !helper.IsNil(v) || d.HasChange("schedule_config") {
		type9, _ := jsonpath.Get("$[0].type", v)
		if type9 != nil && type9 != "" {
			scheduleConfig["type"] = type9
		}
		intervalSecs1, _ := jsonpath.Get("$[0].interval_secs", v)
		if intervalSecsInt, ok := intervalSecs1.(int); ok && intervalSecsInt != 0 {
			scheduleConfig["intervalSecs"] = intervalSecs1
		}

		request["scheduleConfig"] = scheduleConfig
	}

	if d.HasChange("content_template") {
		update = true
	}
	if v, ok := d.GetOk("content_template"); ok || d.HasChange("content_template") {
		request["contentTemplate"] = v
	}
	if d.HasChange("workspace") {
		update = true
	}
	if v, ok := d.GetOk("workspace"); ok || d.HasChange("workspace") {
		request["workspace"] = v
	}
	if update {
		if v := d.Get("condition_config"); !helper.IsNil(v) {
			conditionType, _ := jsonpath.Get("$[0].type", v)
			if conditionType == "UNKNOWN_CONDITION" {
				return fmt.Errorf("condition_config.type=UNKNOWN_CONDITION is read-only and cannot be used on the write path")
			}
		}
		if v := d.Get("query_config"); !helper.IsNil(v) {
			queryType, _ := jsonpath.Get("$[0].type", v)
			if queryType == "UNKNOWN_QUERY" {
				return fmt.Errorf("query_config.type=UNKNOWN_QUERY is read-only and cannot be used on the write path")
			}
		}
		if v := d.Get("datasource_config"); !helper.IsNil(v) {
			datasourceType, _ := jsonpath.Get("$[0].type", v)
			if datasourceType == "UNKNOWN" {
				return fmt.Errorf("datasource_config.type=UNKNOWN is read-only and cannot be used on the write path")
			}
		}
	}
	request["action"] = "UPDATE"
	if update {
		condition := cmsAlertRuleV2FirstMap(d.Get("condition_config"))
		conditionType, _ := condition["type"].(string)
		escalationType, _ := condition["escalation_type"].(string)
		_, escalationConfigured, _ := cmsAlertRuleV2EscalationWriteType(condition, configured)
		if conditionType == "CLOUD_MONITORING_CONDITION" && !escalationConfigured && (escalationType == "EXPRESS" || escalationType == "PROMETHEUS") {
			if d.HasChange("condition_config") {
				return fmt.Errorf("condition_config.escalation_type=%s is read-only and condition_config cannot be updated through ManageAlertRules", escalationType)
			}
			request["action"] = "PATCH"
			delete(request, "conditionConfig")
		}
		observe := cmsAlertRuleV2FirstMap(d.Get("observe_resource_config"))
		relationType, _ := observe["relation_type"].(string)
		if relationType == "UMODEL_ENTITY" {
			request["action"] = "PATCH"
			delete(request, "observeResourceConfig")
		}
	}
	if configured["rca_config.digital_employee_name"] {
		if rcaConfig, ok := request["rcaConfig"].(map[string]interface{}); ok && rcaConfig["digitalEmployeeName"] == "" {
			if rcaConfig["enableRca"] == true {
				return fmt.Errorf("rca_config.digital_employee_name must be non-empty when rca_config.enable_rca is true")
			}
			// CMS supports this clear through PATCH; enabled RCA requires a non-empty name.
			request["action"] = "PATCH"
			patchRcaConfig := map[string]interface{}{"digitalEmployeeName": ""}
			if enableRca, ok := rcaConfig["enableRca"]; ok {
				patchRcaConfig["enableRca"] = enableRca
			}
			request["rcaConfig"] = patchRcaConfig
		}
	}
	body = request
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RoaPost("Cms", "2024-03-30", action, query, nil, body, true)
			if err != nil {
				if helper.NeedRetry(err) || cmsAlertRuleV2ManageAlertRulesRetryable(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return resourceAliCloudCmsAlertRuleV2Read(d, meta)
}

func resourceAliCloudCmsAlertRuleV2Delete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	action := fmt.Sprintf("/manageAlertRules")
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	body := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["uuid"] = d.Id()
	query["RegionId"] = helper.StringPointer(client.RegionId)
	if value, ok := d.GetOk("call_source"); ok {
		query["callSource"] = helper.StringPointer(value.(string))
	}

	if v, ok := d.GetOk("workspace"); ok {
		request["workspace"] = v
	}
	request["action"] = "DELETE"
	body = request
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RoaPost("Cms", "2024-03-30", action, query, nil, body, true)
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
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}

func expandCmsAlertRuleV2ObjectList(l []interface{}, stringKeys map[string]string, intKeys map[string]string, floatKeys map[string]string, listKeys map[string]string) []interface{} {
	items := make([]interface{}, 0, len(l))
	for _, item := range l {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		out := make(map[string]interface{})
		for tfKey, apiKey := range stringKeys {
			if s, ok := itemMap[tfKey].(string); ok && s != "" {
				out[apiKey] = s
			}
		}
		for tfKey, apiKey := range intKeys {
			if n, ok := itemMap[tfKey].(int); ok && n != 0 {
				out[apiKey] = n
			}
		}
		for tfKey, apiKey := range floatKeys {
			if n, ok := itemMap[tfKey].(float64); ok {
				out[apiKey] = n
			}
		}
		for tfKey, apiKey := range listKeys {
			if lv, ok := itemMap[tfKey].([]interface{}); ok && len(lv) > 0 {
				out[apiKey] = lv
			}
		}
		if len(out) > 0 {
			items = append(items, out)
		}
	}
	return items
}

func cmsAlertRuleV2FirstMap(value interface{}) map[string]interface{} {
	items, _ := value.([]interface{})
	if len(items) == 0 {
		return nil
	}
	item, _ := items[0].(map[string]interface{})
	return item
}

func cmsAlertRuleV2String(value interface{}) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}

func cmsAlertRuleV2CanonicalSeverity(value interface{}) string {
	severity := cmsAlertRuleV2String(value)
	if severity == "WARN" {
		return "WARNING"
	}
	return severity
}

func cmsAlertRuleV2ConditionsIdentity(value interface{}) string {
	items := make([]interface{}, 0)
	switch typed := value.(type) {
	case []map[string]interface{}:
		for _, item := range typed {
			items = append(items, item)
		}
	case []interface{}:
		items = append(items, typed...)
	default:
		return cmsAlertRuleV2String(value)
	}
	identities := make([]string, 0, len(items))
	for _, raw := range items {
		condition, ok := raw.(map[string]interface{})
		if !ok {
			identities = append(identities, fmt.Sprint(raw))
			continue
		}
		parts := make([]string, 0)
		for _, key := range []string{"query_name", "operator", "threshold", "min", "max", "sensitivity", "baseline_period", "abs_deviation"} {
			fieldValue := condition[key]
			if key == "sensitivity" && (fieldValue == nil || fieldValue == "") {
				fieldValue = "MEDIUM"
			}
			if key == "baseline_period" && (fieldValue == nil || fieldValue == "") {
				fieldValue = "AUTO"
			}
			text := cmsAlertRuleV2String(fieldValue)
			switch key {
			case "threshold", "min", "max", "abs_deviation":
				if text != "" {
					if number, ok := new(big.Rat).SetString(text); ok {
						if number.Sign() == 0 {
							text = ""
						} else {
							text = number.RatString()
						}
					}
				}
			}
			parts = append(parts, fmt.Sprintf("%q:%q", key, text))
		}
		identities = append(identities, strings.Join(parts, "|"))
	}
	sort.Strings(identities)
	return strings.Join(identities, ";")
}

func cmsAlertRuleV2IdentityEqual(key string, previous, remote interface{}) bool {
	if key == "conditions" {
		return cmsAlertRuleV2ConditionsIdentity(previous) == cmsAlertRuleV2ConditionsIdentity(remote)
	}
	previousString := cmsAlertRuleV2String(previous)
	remoteString := cmsAlertRuleV2String(remote)
	if key == "severity" {
		if previousString == "WARN" {
			previousString = "WARNING"
		}
		if remoteString == "WARN" {
			remoteString = "WARNING"
		}
	}
	switch key {
	case "threshold", "min", "max", "start", "end", "window", "window_secs", "duration_secs", "abs_deviation":
		previousNumber, previousOK := new(big.Rat).SetString(previousString)
		remoteNumber, remoteOK := new(big.Rat).SetString(remoteString)
		if previousOK && remoteOK {
			return previousNumber.Cmp(remoteNumber) == 0
		}
	}
	return previousString == remoteString
}

func cmsAlertRuleV2OrderedMaps(previous interface{}, remote []map[string]interface{}, identityFields ...string) []map[string]interface{} {
	return cmsAlertRuleV2OrderedMapsWithPresence(previous, remote, nil, identityFields...)
}

func cmsAlertRuleV2OrderedTriggerMaps(previous interface{}, remote []map[string]interface{}, configured map[string]bool, inheritedDuration interface{}) []map[string]interface{} {
	return cmsAlertRuleV2OrderedMapsWithInheritedDuration(previous, remote, configured, inheritedDuration, "expression_type", "query_name", "logic_operator", "operator", "threshold", "min", "max", "conditions", "duration_secs", "severity")
}

func cmsAlertRuleV2OrderedMapsWithPresence(previous interface{}, remote []map[string]interface{}, configured map[string]bool, identityFields ...string) []map[string]interface{} {
	return cmsAlertRuleV2OrderedMapsWithInheritedDuration(previous, remote, configured, nil, identityFields...)
}

func cmsAlertRuleV2OrderedMapsWithInheritedDuration(previous interface{}, remote []map[string]interface{}, configured map[string]bool, inheritedDuration interface{}, identityFields ...string) []map[string]interface{} {
	previousItems, ok := previous.([]interface{})
	if !ok || len(previousItems) == 0 || len(remote) == 0 {
		return remote
	}
	used := make([]bool, len(remote))
	ordered := make([]map[string]interface{}, 0, len(remote))
	for previousIndex, previousItem := range previousItems {
		previousMap, ok := previousItem.(map[string]interface{})
		if !ok {
			continue
		}
		for i, remoteMap := range remote {
			if used[i] {
				continue
			}
			matches := true
			if len(identityFields) == 0 {
				for key, previousValue := range previousMap {
					if !cmsAlertRuleV2IdentityEqual(key, previousValue, remoteMap[key]) {
						matches = false
						break
					}
				}
			} else {
				for _, key := range identityFields {
					equal := cmsAlertRuleV2IdentityEqual(key, previousMap[key], remoteMap[key])
					if key == "duration_secs" {
						previousString := cmsAlertRuleV2String(previousMap[key])
						remoteString := cmsAlertRuleV2String(remoteMap[key])
						// Missing response data cannot justify replacement when configuration presence is unavailable.
						if configured == nil && remoteString == "" && (previousString == "" || previousString == "0") {
							equal = true
						} else if configured != nil && !configured[fmt.Sprintf("condition_config.triggers.%d.duration_secs", previousIndex)] {
							// An omitted trigger duration inherits the outer condition duration.
							equal = remoteString == "" || cmsAlertRuleV2IdentityEqual(key, inheritedDuration, remoteMap[key])
						}
					}
					if key == "start" || key == "end" || key == "window" || key == "threshold" || key == "min" || key == "max" {
						previousString := cmsAlertRuleV2String(previousMap[key])
						remoteString := cmsAlertRuleV2String(remoteMap[key])
						if remoteString == "" && (previousString == "" || previousString == "0") {
							equal = true
						}
					}
					if !equal {
						matches = false
						break
					}
				}
			}
			if matches {
				for _, key := range identityFields {
					omittedDuration := key == "duration_secs" && configured != nil && !configured[fmt.Sprintf("condition_config.triggers.%d.duration_secs", previousIndex)]
					if omittedDuration && cmsAlertRuleV2String(remoteMap[key]) != "" {
						continue
					}
					if key != "conditions" && cmsAlertRuleV2String(previousMap[key]) != cmsAlertRuleV2String(remoteMap[key]) {
						remoteMap[key] = previousMap[key]
					}
				}
				ordered = append(ordered, remoteMap)
				used[i] = true
				break
			}
		}
	}
	for i, remoteMap := range remote {
		if !used[i] {
			ordered = append(ordered, remoteMap)
		}
	}
	return ordered
}

func cmsAlertRuleV2OrderedStrings(previous, remote interface{}) interface{} {
	previousItems, previousOK := previous.([]interface{})
	remoteItems, remoteOK := remote.([]interface{})
	if !previousOK || !remoteOK || len(previousItems) == 0 || len(remoteItems) == 0 {
		return remote
	}
	used := make([]bool, len(remoteItems))
	ordered := make([]interface{}, 0, len(remoteItems))
	for _, previousItem := range previousItems {
		for i, remoteItem := range remoteItems {
			if !used[i] && fmt.Sprint(previousItem) == fmt.Sprint(remoteItem) {
				ordered = append(ordered, remoteItem)
				used[i] = true
				break
			}
		}
	}
	for i, remoteItem := range remoteItems {
		if !used[i] {
			ordered = append(ordered, remoteItem)
		}
	}
	return ordered
}

func expandCmsAlertRuleV2NotifyConfig(v interface{}) map[string]interface{} {
	notifyConfig := make(map[string]interface{})
	raw, ok := v.([]interface{})
	if !ok || len(raw) == 0 || raw[0] == nil {
		return notifyConfig
	}
	m, ok := raw[0].(map[string]interface{})
	if !ok {
		return notifyConfig
	}
	for tfKey, apiKey := range map[string]string{"type": "type", "utc_offset": "utcOffset", "active_start_time": "activeStartTime", "active_end_time": "activeEndTime"} {
		if s, ok := m[tfKey].(string); ok && s != "" {
			notifyConfig[apiKey] = s
		}
	}
	if n, ok := m["silence_time_secs"].(int); ok && n != 0 {
		notifyConfig["silenceTimeSecs"] = n
	}
	if l, ok := m["active_days"].([]interface{}); ok && len(l) > 0 {
		notifyConfig["activeDays"] = l
	}
	if l, ok := m["notify_strategies"].([]interface{}); ok && len(l) > 0 {
		notifyConfig["notifyStrategies"] = l
	}
	if l, ok := m["channels"].([]interface{}); ok && len(l) > 0 {
		notifyConfig["channels"] = expandCmsAlertRuleV2ObjectList(l,
			map[string]string{"type": "type"}, nil, nil,
			map[string]string{"identifiers": "identifiers"})
	}
	return notifyConfig
}

func cmsAlertRuleV2WriteFieldPresence(key string, value cty.Value) bool {
	configured := value.IsKnown() && !value.IsNull()
	if configured && (strings.HasPrefix(key, "query_config.") || strings.HasPrefix(key, "condition_config.")) {
		valueType := value.Type()
		if (valueType.IsListType() || valueType.IsSetType() || valueType.IsTupleType()) && value.LengthInt() == 0 {
			return false
		}
	}
	return configured
}

func cmsAlertRuleV2RawTriggerShape(config cty.Value) []int {
	if !config.IsKnown() || config.IsNull() || config.LengthInt() == 0 {
		return nil
	}
	block := config.Index(cty.NumberIntVal(0))
	if !block.IsKnown() || block.IsNull() {
		return nil
	}
	triggers := block.GetAttr("triggers")
	if !triggers.IsKnown() || triggers.IsNull() {
		return nil
	}
	shape := make([]int, triggers.LengthInt())
	for i := range shape {
		shape[i] = -1
		trigger := triggers.Index(cty.NumberIntVal(int64(i)))
		if !trigger.IsKnown() || trigger.IsNull() {
			continue
		}
		shape[i] = 0
		conditions := trigger.GetAttr("conditions")
		if conditions.IsKnown() && !conditions.IsNull() {
			shape[i] = conditions.LengthInt()
		}
	}
	return shape
}

func cmsAlertRuleV2ConfigPresence(d *schema.ResourceData) (map[string]bool, error) {
	configured := make(map[string]bool)
	add := func(key string, path cty.Path) error {
		value, diagnostics := d.GetRawConfigAt(path)
		if diagnostics.HasError() {
			return fmt.Errorf("error retrieving raw configuration for %s", key)
		}
		configured[key] = cmsAlertRuleV2WriteFieldPresence(key, value)
		return nil
	}
	if err := add("call_source", cty.GetAttrPath("call_source")); err != nil {
		return nil, err
	}
	if err := add("labels", cty.GetAttrPath("labels")); err != nil {
		return nil, err
	}
	addSingletonChild := func(block, key string) error {
		parentPath := cty.GetAttrPath(block)
		parent, diagnostics := d.GetRawConfigAt(parentPath)
		if diagnostics.HasError() {
			return fmt.Errorf("error retrieving raw configuration for %s", block)
		}
		pathKey := block + "." + key
		if !parent.IsKnown() || parent.IsNull() || parent.LengthInt() == 0 {
			configured[pathKey] = false
			return nil
		}
		return add(pathKey, parentPath.Index(cty.NumberIntVal(0)).GetAttr(key))
	}
	hasSingleton := func(block string) (bool, error) {
		parent, diagnostics := d.GetRawConfigAt(cty.GetAttrPath(block))
		if diagnostics.HasError() {
			return false, fmt.Errorf("error retrieving raw configuration for %s", block)
		}
		return parent.IsKnown() && !parent.IsNull() && parent.LengthInt() > 0, nil
	}
	for _, key := range []string{"resources", "relation_type"} {
		if err := addSingletonChild("observe_resource_config", key); err != nil {
			return nil, err
		}
	}
	for _, key := range []string{"enable_rca", "digital_employee_name"} {
		if err := addSingletonChild("rca_config", key); err != nil {
			return nil, err
		}
	}
	if raw, ok := d.Get("query_config").([]interface{}); ok && len(raw) > 0 && raw[0] != nil {
		for _, field := range cmsAlertRuleV2QueryWriteFields {
			if err := addSingletonChild("query_config", field.name); err != nil {
				return nil, err
			}
		}
		if known, err := hasSingleton("query_config"); err != nil {
			return nil, err
		} else if known {
			if block, ok := raw[0].(map[string]interface{}); ok {
				if queries, ok := block["queries"].([]interface{}); ok {
					for i := range queries {
						for _, key := range []string{"start", "end", "window"} {
							pathKey := fmt.Sprintf("query_config.queries.%d.%s", i, key)
							path := cty.GetAttrPath("query_config").Index(cty.NumberIntVal(0)).GetAttr("queries").Index(cty.NumberIntVal(int64(i))).GetAttr(key)
							if err := add(pathKey, path); err != nil {
								return nil, err
							}
						}
					}
				}
			}
		}
	}
	if raw, ok := d.Get("condition_config").([]interface{}); ok && len(raw) > 0 && raw[0] != nil {
		for _, field := range cmsAlertRuleV2ConditionWriteFields {
			if err := addSingletonChild("condition_config", field.name); err != nil {
				return nil, err
			}
		}
		rawCondition, diagnostics := d.GetRawConfigAt(cty.GetAttrPath("condition_config"))
		if diagnostics.HasError() {
			return nil, fmt.Errorf("error retrieving raw configuration for condition_config")
		}
		for i, conditionCount := range cmsAlertRuleV2RawTriggerShape(rawCondition) {
			for _, key := range []string{"match_field", "match_operator", "match_value", "count_operator", "count_threshold", "duration_secs", "threshold", "min", "max", "query_name", "operator", "logic_operator", "conditions"} {
				pathKey := fmt.Sprintf("condition_config.triggers.%d.%s", i, key)
				path := cty.GetAttrPath("condition_config").Index(cty.NumberIntVal(0)).GetAttr("triggers").Index(cty.NumberIntVal(int64(i))).GetAttr(key)
				if err := add(pathKey, path); err != nil {
					return nil, err
				}
			}
			for j := 0; j < conditionCount; j++ {
				for _, key := range []string{"threshold", "min", "max", "abs_deviation", "sensitivity", "baseline_period"} {
					pathKey := fmt.Sprintf("condition_config.triggers.%d.conditions.%d.%s", i, j, key)
					path := cty.GetAttrPath("condition_config").Index(cty.NumberIntVal(0)).GetAttr("triggers").Index(cty.NumberIntVal(int64(i))).GetAttr("conditions").Index(cty.NumberIntVal(int64(j))).GetAttr(key)
					if err := add(pathKey, path); err != nil {
						return nil, err
					}
				}
			}
		}
	}
	return configured, nil
}

type cmsAlertRuleV2WriteField struct {
	name  string
	types []string
}

var cmsAlertRuleV2QueryWriteFields = []cmsAlertRuleV2WriteField{
	{name: "enable_data_complete_check", types: []string{"PROMETHEUS_SINGLE_QUERY", "PROMETHEUS_MULTI_QUERY"}},
	{name: "expr", types: []string{"PROMETHEUS_SINGLE_QUERY", "UMODEL_METRICSET_QUERY", "UMODEL_LOGSET_QUERY"}},
	{name: "metric_set", types: []string{"UMODEL_METRICSET_QUERY"}},
	{name: "metric", types: []string{"UMODEL_METRICSET_QUERY", "CLOUD_MONITORING_QUERY"}},
	{name: "entity_domain", types: []string{"UMODEL_METRICSET_QUERY", "UMODEL_METRICSET_MULTI_QUERY", "UMODEL_LOGSET_QUERY"}},
	{name: "entity_type", types: []string{"UMODEL_METRICSET_QUERY", "UMODEL_METRICSET_MULTI_QUERY", "UMODEL_LOGSET_QUERY"}},
	{name: "namespace", types: []string{"CLOUD_MONITORING_QUERY"}},
	{name: "relation_type", types: []string{"CLOUD_MONITORING_QUERY"}},
	{name: "group_id", types: []string{"CLOUD_MONITORING_QUERY"}},
	{name: "log_set", types: []string{"UMODEL_LOGSET_QUERY"}},
	{name: "aggregate", types: []string{"UMODEL_METRICSET_QUERY", "UMODEL_LOGSET_QUERY"}},
	{name: "group_type", types: []string{"SLS_MULTI_QUERY"}},
	{name: "group_field_list", types: []string{"SLS_MULTI_QUERY"}},
	{name: "window_secs", types: []string{"UMODEL_METRICSET_QUERY", "UMODEL_LOGSET_QUERY"}},
	{name: "offset_secs", types: []string{"UMODEL_METRICSET_QUERY", "UMODEL_LOGSET_QUERY"}},
	{name: "queries", types: []string{"SLS_MULTI_QUERY", "UMODEL_METRICSET_MULTI_QUERY", "PROMETHEUS_MULTI_QUERY"}},
	{name: "joinings", types: []string{"SLS_MULTI_QUERY"}},
	{name: "service_id_list", types: []string{"APM_MULTI_QUERY"}},
	{name: "dimensions", types: []string{"CLOUD_MONITORING_QUERY"}},
	{name: "entity_filters", types: []string{"UMODEL_METRICSET_QUERY", "UMODEL_METRICSET_MULTI_QUERY", "UMODEL_LOGSET_QUERY"}},
	{name: "label_filters", types: []string{"UMODEL_METRICSET_QUERY", "UMODEL_LOGSET_QUERY"}},
	{name: "entity_fields", types: []string{"UMODEL_METRICSET_QUERY", "UMODEL_METRICSET_MULTI_QUERY", "UMODEL_LOGSET_QUERY"}},
	{name: "filter_list", types: []string{"APM_MULTI_QUERY"}},
	{name: "measure_list", types: []string{"APM_MULTI_QUERY"}},
}

var cmsAlertRuleV2ConditionWriteFields = []cmsAlertRuleV2WriteField{
	{name: "severity", types: []string{"UMODEL_METRICSET_CONDITION", "UMODEL_LOGSET_CONDITION", "PROMETHEUS_SIMPLE_CONDITION", "APM_COMPOSITE_CONDITION"}},
	{name: "operator", types: []string{"UMODEL_METRICSET_CONDITION", "APM_SIMPLE_CONDITION"}},
	{name: "aggregate", types: []string{"APM_SIMPLE_CONDITION"}},
	{name: "relation", types: []string{"APM_COMPOSITE_CONDITION"}},
	{name: "duration_secs", types: []string{"PROMETHEUS_SIMPLE_CONDITION", "PROMETHEUS_MULTI_CONDITION", "UMODEL_METRICSET_CONDITION", "UMODEL_METRICSET_MULTI_CONDITION", "UMODEL_LOGSET_CONDITION"}},
	{name: "yoy_time_unit", types: []string{"APM_SIMPLE_CONDITION"}},
	{name: "yoy_time_value", types: []string{"APM_SIMPLE_CONDITION"}},
	{name: "match_operator", types: []string{"UMODEL_LOGSET_CONDITION"}},
	{name: "match_field", types: []string{"UMODEL_LOGSET_CONDITION"}},
	{name: "match_value", types: []string{"UMODEL_LOGSET_CONDITION"}},
	{name: "count_operator", types: []string{"UMODEL_LOGSET_CONDITION"}},
	{name: "count_threshold", types: []string{"UMODEL_LOGSET_CONDITION"}},
	{name: "alert_count", types: []string{"SLS_MULTI_CONDITION"}},
	{name: "sensitivity", types: []string{"UMODEL_METRICSET_CONDITION", "APM_SIMPLE_CONDITION"}},
	{name: "abs_deviation", types: []string{"UMODEL_METRICSET_CONDITION", "APM_SIMPLE_CONDITION"}},
	{name: "baseline_period", types: []string{"UMODEL_METRICSET_CONDITION", "APM_SIMPLE_CONDITION"}},
	{name: "enable_severity_suppression", types: []string{"UMODEL_METRICSET_MULTI_CONDITION", "PROMETHEUS_MULTI_CONDITION"}},
	{name: "no_data_policy", types: []string{"CLOUD_MONITORING_CONDITION", "PROMETHEUS_SIMPLE_CONDITION", "PROMETHEUS_MULTI_CONDITION", "APM_SIMPLE_CONDITION", "APM_COMPOSITE_CONDITION"}},
	{name: "no_data_alert_severity", types: []string{"PROMETHEUS_SIMPLE_CONDITION", "PROMETHEUS_MULTI_CONDITION"}},
	{name: "no_data_alert_level", types: []string{"SLS_MULTI_CONDITION"}},
	{name: "no_data_duration_secs", types: []string{}},
	{name: "no_data_append_value", types: []string{"APM_SIMPLE_CONDITION", "APM_COMPOSITE_CONDITION"}},
	{name: "threshold", types: []string{"UMODEL_METRICSET_CONDITION", "APM_SIMPLE_CONDITION"}},
	{name: "min", types: []string{"UMODEL_METRICSET_CONDITION"}},
	{name: "max", types: []string{"UMODEL_METRICSET_CONDITION"}},
	{name: "triggers", types: []string{"UMODEL_METRICSET_MULTI_CONDITION", "PROMETHEUS_MULTI_CONDITION", "SLS_MULTI_CONDITION"}},
	{name: "threshold_list", types: []string{"APM_SIMPLE_CONDITION"}},
	{name: "compare_list", types: []string{"APM_COMPOSITE_CONDITION"}},
	{name: "escalation_type", types: []string{"CLOUD_MONITORING_CONDITION"}},
	{name: "simple_escalation", types: []string{"CLOUD_MONITORING_CONDITION"}},
	{name: "composite_escalation", types: []string{"CLOUD_MONITORING_CONDITION"}},
}

func cmsAlertRuleV2WriteFieldAllowed(fields []cmsAlertRuleV2WriteField, name, configType string) bool {
	for _, field := range fields {
		if field.name != name {
			continue
		}
		for _, allowedType := range field.types {
			if configType == allowedType {
				return true
			}
		}
		return false
	}
	return false
}

func validateCmsAlertRuleV2WriteFields(prefix, configType string, configured map[string]bool, fields []cmsAlertRuleV2WriteField) error {
	for _, field := range fields {
		if configured[prefix+"."+field.name] && !cmsAlertRuleV2WriteFieldAllowed(fields, field.name, configType) {
			return fmt.Errorf("%s.%s is not supported for %s", prefix, field.name, configType)
		}
	}
	return nil
}

func validateCmsAlertRuleV2MultiQueries(queryType string, m map[string]interface{}, configured map[string]bool) error {
	queries, _ := m["queries"].([]interface{})
	if len(queries) == 0 {
		return fmt.Errorf("query_config.queries must contain at least one entry for %s", queryType)
	}
	names := make(map[string]bool)
	for i, rawQuery := range queries {
		query, ok := rawQuery.(map[string]interface{})
		if !ok {
			return fmt.Errorf("query_config.queries.%d must be an object", i)
		}
		name, _ := query["name"].(string)
		if name == "" {
			return fmt.Errorf("query_config.queries.%d.name is required for %s", i, queryType)
		}
		if names[name] {
			return fmt.Errorf("query_config.queries.%d.name must be unique for %s", i, queryType)
		}
		names[name] = true
		for _, key := range []string{"time_unit"} {
			if value, _ := query[key].(string); value != "" {
				return fmt.Errorf("query_config.queries.%d.%s is only supported for SLS_MULTI_QUERY", i, key)
			}
		}
		for _, key := range []string{"start", "end", "window"} {
			value, _ := query[key].(int)
			if value != 0 || configured[fmt.Sprintf("query_config.queries.%d.%s", i, key)] {
				return fmt.Errorf("query_config.queries.%d.%s is only supported for SLS_MULTI_QUERY", i, key)
			}
		}
		expr, _ := query["expr"].(string)
		metricSet, _ := query["metric_set"].(string)
		metric, _ := query["metric"].(string)
		labelFilters, _ := query["label_filters"].([]interface{})
		switch queryType {
		case "PROMETHEUS_MULTI_QUERY":
			if expr == "" {
				return fmt.Errorf("query_config.queries.%d.expr is required for PROMETHEUS_MULTI_QUERY", i)
			}
			if metricSet != "" || metric != "" || len(labelFilters) > 0 {
				return fmt.Errorf("query_config.queries.%d supports only name and expr for PROMETHEUS_MULTI_QUERY", i)
			}
		case "UMODEL_METRICSET_MULTI_QUERY":
			if metricSet == "" || metric == "" {
				return fmt.Errorf("query_config.queries.%d.metric_set and metric are required for UMODEL_METRICSET_MULTI_QUERY", i)
			}
			if expr != "" {
				return fmt.Errorf("query_config.queries.%d.expr is not supported for UMODEL_METRICSET_MULTI_QUERY", i)
			}
			for j, rawFilter := range labelFilters {
				filter, ok := rawFilter.(map[string]interface{})
				if !ok {
					return fmt.Errorf("query_config.queries.%d.label_filters.%d must be an object", i, j)
				}
				for _, key := range []string{"name", "operator"} {
					if value, _ := filter[key].(string); value == "" {
						return fmt.Errorf("query_config.queries.%d.label_filters.%d.%s is required", i, j, key)
					}
				}
			}
		}
	}
	return nil
}

func validateCmsAlertRuleV2MultiOperand(conditionType, prefix string, operand map[string]interface{}, configured map[string]bool, allowBaseline bool) error {
	operator, _ := operand["operator"].(string)
	validOperators := map[string]bool{
		"GT": true, "GE": true, "GTE": true, "LT": true, "LE": true, "LTE": true,
		"EQ": true, "NE": true, "IN_RANGE": true, "OUT_OF_RANGE": true,
		"PRESENT": true, "NOT_PRESENT": true, "ABOVE_UPPER": true, "BELOW_LOWER": true, "OUT_OF_BAND": true,
	}
	if !validOperators[operator] {
		return fmt.Errorf("%s.operator is required and must be a supported multi-condition operator", prefix)
	}
	minValue, _ := operand["min"].(float64)
	maxValue, _ := operand["max"].(float64)
	thresholdSet := configured[prefix+".threshold"]
	minSet := configured[prefix+".min"]
	maxSet := configured[prefix+".max"]
	absDeviation, _ := operand["abs_deviation"].(float64)
	baselineFieldsSet := configured[prefix+".sensitivity"] || configured[prefix+".baseline_period"] || configured[prefix+".abs_deviation"]
	if absDeviation < 0 {
		return fmt.Errorf("%s.abs_deviation must be greater than or equal to 0", prefix)
	}
	switch operator {
	case "IN_RANGE", "OUT_OF_RANGE":
		if conditionType == "PROMETHEUS_MULTI_CONDITION" {
			return fmt.Errorf("%s.operator=%s is not supported for %s", prefix, operator, conditionType)
		}
		if !minSet || !maxSet {
			return fmt.Errorf("%s.min and max are required for operator %s", prefix, operator)
		}
		if maxValue < minValue {
			return fmt.Errorf("%s.max must be greater than or equal to min", prefix)
		}
		if thresholdSet {
			return fmt.Errorf("%s.threshold is not supported for operator %s; use min and max", prefix, operator)
		}
	case "PRESENT", "NOT_PRESENT":
		if thresholdSet || minSet || maxSet {
			return fmt.Errorf("%s.threshold, min and max are not supported for operator %s", prefix, operator)
		}
	case "ABOVE_UPPER", "BELOW_LOWER", "OUT_OF_BAND":
		if conditionType == "PROMETHEUS_MULTI_CONDITION" {
			return fmt.Errorf("%s.operator=%s is not supported for %s", prefix, operator, conditionType)
		}
		if !allowBaseline {
			return fmt.Errorf("%s.operator=%s is not supported for %s", prefix, operator, conditionType)
		}
		if thresholdSet || minSet || maxSet {
			return fmt.Errorf("%s.threshold, min and max are not supported for dynamic baseline operator %s", prefix, operator)
		}
	default:
		if !thresholdSet {
			return fmt.Errorf("%s.threshold is required for operator %s", prefix, operator)
		}
		if minSet || maxSet {
			return fmt.Errorf("%s.min and max are only supported for IN_RANGE or OUT_OF_RANGE", prefix)
		}
	}
	if operator != "ABOVE_UPPER" && operator != "BELOW_LOWER" && operator != "OUT_OF_BAND" && baselineFieldsSet {
		return fmt.Errorf("%s.sensitivity, abs_deviation and baseline_period require a dynamic baseline operator", prefix)
	}
	return nil
}

func validateCmsAlertRuleV2MultiTriggers(conditionType string, m map[string]interface{}, configured map[string]bool) error {
	triggers, _ := m["triggers"].([]interface{})
	if len(triggers) == 0 {
		return fmt.Errorf("condition_config.triggers must contain at least one entry for %s", conditionType)
	}
	globalDuration, _ := m["duration_secs"].(int)
	severityPriority := map[string]int{"CRITICAL": 0, "ERROR": 1, "WARN": 2, "WARNING": 2, "INFO": 3}
	previousPriority := -1
	for i, rawTrigger := range triggers {
		trigger, ok := rawTrigger.(map[string]interface{})
		if !ok {
			return fmt.Errorf("condition_config.triggers.%d must be an object", i)
		}
		prefix := fmt.Sprintf("condition_config.triggers.%d", i)
		severity, _ := trigger["severity"].(string)
		if severity == "" {
			return fmt.Errorf("%s.severity is required for %s", prefix, conditionType)
		}
		priority, known := severityPriority[cmsAlertRuleV2CanonicalSeverity(severity)]
		if !known {
			return fmt.Errorf("%s.severity must be CRITICAL, ERROR, WARN, WARNING, or INFO", prefix)
		}
		if previousPriority >= 0 && priority < previousPriority {
			return fmt.Errorf("condition_config.triggers must follow severity priority CRITICAL > ERROR > WARN/WARNING > INFO for %s", conditionType)
		}
		previousPriority = priority
		for _, key := range []string{"condition", "count_condition", "match_field", "match_operator", "match_value", "count_operator"} {
			if value, _ := trigger[key].(string); value != "" {
				return fmt.Errorf("%s.%s is only supported for SLS_MULTI_CONDITION", prefix, key)
			}
		}
		if countThreshold, _ := trigger["count_threshold"].(int); countThreshold != 0 || configured[prefix+".count_threshold"] {
			return fmt.Errorf("%s.count_threshold is only supported for SLS_MULTI_CONDITION", prefix)
		}
		expressionType, _ := trigger["expression_type"].(string)
		logicOperator, _ := trigger["logic_operator"].(string)
		conditions, _ := trigger["conditions"].([]interface{})
		switch expressionType {
		case "SIMPLE":
			if queryName, _ := trigger["query_name"].(string); queryName == "" {
				return fmt.Errorf("%s.query_name is required for SIMPLE", prefix)
			}
			if configured[prefix+".logic_operator"] || configured[prefix+".conditions"] {
				return fmt.Errorf("%s.logic_operator and conditions are only supported for COMPOSITE", prefix)
			}
			if err := validateCmsAlertRuleV2MultiOperand(conditionType, prefix, trigger, configured, false); err != nil {
				return err
			}
		case "COMPOSITE":
			if logicOperator == "" {
				return fmt.Errorf("%s.logic_operator is required for COMPOSITE", prefix)
			}
			if len(conditions) == 0 {
				return fmt.Errorf("%s.conditions must contain at least one entry for COMPOSITE", prefix)
			}
			for _, key := range []string{"query_name", "operator"} {
				if configured[prefix+"."+key] {
					return fmt.Errorf("%s.%s is only supported for SIMPLE", prefix, key)
				}
			}
			for _, key := range []string{"threshold", "min", "max"} {
				if configured[prefix+"."+key] {
					return fmt.Errorf("%s.%s is only supported for SIMPLE", prefix, key)
				}
			}
			for j, rawCondition := range conditions {
				condition, ok := rawCondition.(map[string]interface{})
				if !ok {
					return fmt.Errorf("%s.conditions.%d must be an object", prefix, j)
				}
				childPrefix := fmt.Sprintf("%s.conditions.%d", prefix, j)
				if queryName, _ := condition["query_name"].(string); queryName == "" {
					return fmt.Errorf("%s.query_name is required", childPrefix)
				}
				if childExpressionType, _ := condition["expression_type"].(string); childExpressionType != "" && childExpressionType != "SIMPLE" {
					return fmt.Errorf("%s.expression_type must be SIMPLE", childPrefix)
				}
				if err := validateCmsAlertRuleV2MultiOperand(conditionType, childPrefix, condition, configured, conditionType == "UMODEL_METRICSET_MULTI_CONDITION"); err != nil {
					return err
				}
			}
		default:
			return fmt.Errorf("%s.expression_type must be SIMPLE or COMPOSITE for %s", prefix, conditionType)
		}
		triggerDuration, _ := trigger["duration_secs"].(int)
		if conditionType == "PROMETHEUS_MULTI_CONDITION" {
			if configured["condition_config.duration_secs"] {
				return fmt.Errorf("condition_config.duration_secs is not supported for %s; use triggers.duration_secs", conditionType)
			}
			if triggerDuration == 0 {
				return fmt.Errorf("%s.duration_secs is required for %s", prefix, conditionType)
			}
		} else if globalDuration == 0 && triggerDuration == 0 {
			return fmt.Errorf("condition_config.duration_secs or %s.duration_secs is required for %s", prefix, conditionType)
		}
	}
	return nil
}

func validateCmsAlertRuleV2QueryConfig(m map[string]interface{}, configured map[string]bool) error {
	queryType, _ := m["type"].(string)
	if configured["query_config.enable_data_complete_check"] && queryType != "PROMETHEUS_SINGLE_QUERY" && queryType != "PROMETHEUS_MULTI_QUERY" {
		return fmt.Errorf("query_config.enable_data_complete_check is only supported for PROMETHEUS_SINGLE_QUERY or PROMETHEUS_MULTI_QUERY")
	}
	if value, _ := m["window_secs"].(int); value == 0 {
		configured["query_config.window_secs"] = false
	}
	if err := validateCmsAlertRuleV2WriteFields("query_config", queryType, configured, cmsAlertRuleV2QueryWriteFields); err != nil {
		return err
	}
	if configured["query_config.group_field_list"] && m["group_type"] != "custom" {
		return fmt.Errorf("query_config.group_field_list requires query_config.group_type to be custom")
	}
	requireString := func(key string) error {
		if value, _ := m[key].(string); value == "" {
			return fmt.Errorf("query_config.%s is required when query_config.type is %s", key, queryType)
		}
		return nil
	}
	requireWindowSecs := func() error {
		value, _ := m["window_secs"].(int)
		if value == 0 {
			return fmt.Errorf("query_config.window_secs is required when query_config.type is %s", queryType)
		}
		if value < 60 || value > 86400 {
			return fmt.Errorf("query_config.window_secs must be between 60 and 86400 when query_config.type is %s", queryType)
		}
		return nil
	}
	switch queryType {
	case "UMODEL_LOGSET_QUERY":
		for _, key := range []string{"log_set", "expr"} {
			if err := requireString(key); err != nil {
				return err
			}
		}
		if err := requireWindowSecs(); err != nil {
			return err
		}
	case "UMODEL_METRICSET_QUERY":
		if err := requireWindowSecs(); err != nil {
			return err
		}
		if err := requireString("aggregate"); err != nil {
			return err
		}
	case "PROMETHEUS_MULTI_QUERY", "UMODEL_METRICSET_MULTI_QUERY":
		if err := validateCmsAlertRuleV2MultiQueries(queryType, m, configured); err != nil {
			return err
		}
	case "SLS_MULTI_QUERY":
		queries, _ := m["queries"].([]interface{})
		if len(queries) == 0 {
			return fmt.Errorf("query_config.queries must contain at least one entry for SLS_MULTI_QUERY")
		}
		joinings, _ := m["joinings"].([]interface{})
		if len(joinings) > 2 {
			return fmt.Errorf("query_config.joinings supports at most two entries")
		}
		if len(joinings) != len(queries)-1 {
			return fmt.Errorf("query_config.joinings must positionally connect consecutive queries")
		}
		for i, rawQuery := range queries {
			query, ok := rawQuery.(map[string]interface{})
			if !ok {
				return fmt.Errorf("query_config.queries.%d must be an object", i)
			}
			name, _ := query["name"].(string)
			metricSet, _ := query["metric_set"].(string)
			metric, _ := query["metric"].(string)
			labelFilters, _ := query["label_filters"].([]interface{})
			if name != "" || metricSet != "" || metric != "" || len(labelFilters) > 0 {
				return fmt.Errorf("query_config.queries.%d.name, metric_set, metric and label_filters are not supported for SLS_MULTI_QUERY", i)
			}
			if expr, _ := query["expr"].(string); expr == "" {
				return fmt.Errorf("query_config.queries.%d.expr is required", i)
			}
			window, _ := query["window"].(int)
			start, _ := query["start"].(int)
			end, _ := query["end"].(int)
			windowSet := window != 0 || configured[fmt.Sprintf("query_config.queries.%d.window", i)]
			startSet := start != 0 || configured[fmt.Sprintf("query_config.queries.%d.start", i)]
			endSet := end != 0 || configured[fmt.Sprintf("query_config.queries.%d.end", i)]
			if windowSet && (startSet || endSet) {
				return fmt.Errorf("query_config.queries.%d.window is mutually exclusive with start and end", i)
			}
			if !windowSet && !startSet && !endSet {
				return fmt.Errorf("query_config.queries.%d requires window or start/end", i)
			}
		}
		for i, rawJoining := range joinings {
			joining, ok := rawJoining.(map[string]interface{})
			if !ok {
				return fmt.Errorf("query_config.joinings.%d must be an object", i)
			}
			if joinType, _ := joining["type"].(string); joinType == "" {
				return fmt.Errorf("query_config.joinings.%d.type is required", i)
			}
			conditions, _ := joining["conditions"].([]interface{})
			for j, rawCondition := range conditions {
				condition, ok := rawCondition.(map[string]interface{})
				if !ok {
					return fmt.Errorf("query_config.joinings.%d.conditions.%d must be an object", i, j)
				}
				lhs, _ := condition["lhs_field"].(string)
				rhs, _ := condition["rhs_field"].(string)
				lhsPrefix := fmt.Sprintf("$%d.", i)
				rhsPrefix := fmt.Sprintf("$%d.", i+1)
				if !strings.HasPrefix(lhs, lhsPrefix) || len(lhs) == len(lhsPrefix) {
					return fmt.Errorf("query_config.joinings.%d.conditions.%d.lhs_field must use %s<field>", i, j, lhsPrefix)
				}
				if !strings.HasPrefix(rhs, rhsPrefix) || len(rhs) == len(rhsPrefix) {
					return fmt.Errorf("query_config.joinings.%d.conditions.%d.rhs_field must use %s<field>", i, j, rhsPrefix)
				}
				if operator, _ := condition["operator"].(string); operator == "" {
					return fmt.Errorf("query_config.joinings.%d.conditions.%d.operator is required", i, j)
				}
			}
		}
	}
	return nil
}

func cmsAlertRuleV2EscalationWriteType(m map[string]interface{}, configured map[string]bool) (string, bool, error) {
	simpleBlocks, _ := m["simple_escalation"].([]interface{})
	compositeBlocks, _ := m["composite_escalation"].([]interface{})
	hasContent := func(blocks []interface{}, keys ...string) bool {
		if len(blocks) == 0 {
			return false
		}
		block, ok := blocks[0].(map[string]interface{})
		if !ok {
			return false
		}
		for _, key := range keys {
			switch value := block[key].(type) {
			case string:
				if value != "" {
					return true
				}
			case []interface{}:
				if len(value) > 0 {
					return true
				}
			}
		}
		return false
	}
	rawSimple := configured["condition_config.simple_escalation"] && hasContent(simpleBlocks, "metric_name", "escalations")
	rawComposite := configured["condition_config.composite_escalation"] && hasContent(compositeBlocks, "relation", "escalations")
	simpleConfigured := hasContent(simpleBlocks, "metric_name", "escalations")
	compositeConfigured := hasContent(compositeBlocks, "relation", "escalations")
	if rawSimple || rawComposite {
		simpleConfigured = rawSimple
		compositeConfigured = rawComposite
	}
	escalationType, _ := m["escalation_type"].(string)
	if !configured["condition_config.escalation_type"] && !rawSimple && !rawComposite && (escalationType == "EXPRESS" || escalationType == "PROMETHEUS") {
		return "", false, nil
	}
	if configured["condition_config.escalation_type"] {
		escalationType, _ := m["escalation_type"].(string)
		if escalationType != "SIMPLE" && escalationType != "COMPOSITE" {
			return "", false, fmt.Errorf("condition_config.escalation_type must be SIMPLE or COMPOSITE for CLOUD_MONITORING_CONDITION write operations")
		}
		if escalationType == "SIMPLE" && compositeConfigured || escalationType == "COMPOSITE" && simpleConfigured {
			return "", false, fmt.Errorf("condition_config escalation blocks must match condition_config.escalation_type=%s", escalationType)
		}
		return escalationType, true, nil
	}
	if simpleConfigured && compositeConfigured {
		return "", false, fmt.Errorf("condition_config.simple_escalation and composite_escalation require an explicit condition_config.escalation_type when both are configured")
	}
	if !simpleConfigured && !compositeConfigured {
		return "", false, nil
	}
	writeType := "SIMPLE"
	if compositeConfigured {
		writeType = "COMPOSITE"
	}
	return writeType, true, nil
}

func validateCmsAlertRuleV2ConditionConfig(m map[string]interface{}, configured map[string]bool, requireEscalation bool) error {
	conditionType, _ := m["type"].(string)
	if configured["condition_config.enable_severity_suppression"] && conditionType != "UMODEL_METRICSET_MULTI_CONDITION" && conditionType != "PROMETHEUS_MULTI_CONDITION" {
		return fmt.Errorf("condition_config.enable_severity_suppression is only supported for UMODEL_METRICSET_MULTI_CONDITION or PROMETHEUS_MULTI_CONDITION")
	}
	noDataPolicy, _ := m["no_data_policy"].(string)
	noDataAlertSeverity, _ := m["no_data_alert_severity"].(string)
	noDataAlertLevel, _ := m["no_data_alert_level"].(string)
	if configured["condition_config.no_data_duration_secs"] {
		return fmt.Errorf("condition_config.no_data_duration_secs is reserved and is not supported by the Cms API")
	}
	if noDataPolicy != "" {
		supported := map[string]bool{
			"CLOUD_MONITORING_CONDITION":  true,
			"PROMETHEUS_SIMPLE_CONDITION": true,
			"PROMETHEUS_MULTI_CONDITION":  true,
			"APM_SIMPLE_CONDITION":        true,
			"APM_COMPOSITE_CONDITION":     true,
		}
		if !supported[conditionType] {
			return fmt.Errorf("condition_config.no_data_policy is not supported when condition_config.type is %s", conditionType)
		}
		if noDataPolicy == "APPEND_VALUE" && conditionType != "APM_SIMPLE_CONDITION" && conditionType != "APM_COMPOSITE_CONDITION" {
			return fmt.Errorf("condition_config.no_data_policy=APPEND_VALUE is only supported for APM conditions")
		}
	}
	if configured["condition_config.no_data_alert_severity"] && noDataAlertSeverity != "" {
		if conditionType != "PROMETHEUS_SIMPLE_CONDITION" && conditionType != "PROMETHEUS_MULTI_CONDITION" {
			return fmt.Errorf("condition_config.no_data_alert_severity is only supported for Prometheus conditions")
		}
		if noDataPolicy != "NO_DATA_TO_ALERT" {
			return fmt.Errorf("condition_config.no_data_alert_severity requires condition_config.no_data_policy=NO_DATA_TO_ALERT")
		}
	}
	if noDataAlertLevel != "" && conditionType != "SLS_MULTI_CONDITION" {
		return fmt.Errorf("condition_config.no_data_alert_level is only supported for SLS_MULTI_CONDITION")
	}
	if appendValue, _ := m["no_data_append_value"].(float64); (appendValue != 0 || configured["condition_config.no_data_append_value"]) && conditionType != "APM_SIMPLE_CONDITION" && conditionType != "APM_COMPOSITE_CONDITION" {
		return fmt.Errorf("condition_config.no_data_append_value is only supported for APM conditions")
	}
	if err := validateCmsAlertRuleV2WriteFields("condition_config", conditionType, configured, cmsAlertRuleV2ConditionWriteFields); err != nil {
		return err
	}
	requireString := func(key string) error {
		if value, _ := m[key].(string); value == "" {
			return fmt.Errorf("condition_config.%s is required for %s", key, conditionType)
		}
		return nil
	}
	requireDuration := func() error {
		if duration, _ := m["duration_secs"].(int); duration == 0 {
			return fmt.Errorf("condition_config.duration_secs is required for %s", conditionType)
		}
		return nil
	}
	threshold, _ := m["threshold"].(float64)
	thresholdSet := threshold != 0 || configured["condition_config.threshold"]
	minValue, _ := m["min"].(float64)
	maxValue, _ := m["max"].(float64)
	minSet := minValue != 0 || configured["condition_config.min"]
	maxSet := maxValue != 0 || configured["condition_config.max"]
	validateBaseline := func(requireSensitivity bool) error {
		if requireSensitivity {
			if sensitivity, _ := m["sensitivity"].(string); sensitivity == "" {
				return fmt.Errorf("condition_config.sensitivity is required for %s dynamic baseline operators", conditionType)
			}
		}
		if thresholdSet || minSet || maxSet {
			return fmt.Errorf("condition_config.threshold, min and max are not supported for %s dynamic baseline operators", conditionType)
		}
		return nil
	}
	switch conditionType {
	case "PROMETHEUS_SIMPLE_CONDITION":
		if operator, _ := m["operator"].(string); operator != "" {
			return fmt.Errorf("condition_config.operator is not supported for PROMETHEUS_SIMPLE_CONDITION; configure the comparison in PromQL")
		}
		if thresholdSet {
			return fmt.Errorf("condition_config.threshold is not supported for PROMETHEUS_SIMPLE_CONDITION; configure the comparison in PromQL")
		}
		if err := requireString("severity"); err != nil {
			return err
		}
		if err := requireDuration(); err != nil {
			return err
		}
	case "UMODEL_METRICSET_CONDITION":
		for _, key := range []string{"operator", "severity"} {
			if err := requireString(key); err != nil {
				return err
			}
		}
		if err := requireDuration(); err != nil {
			return err
		}
		operator, _ := m["operator"].(string)
		switch operator {
		case "IN_RANGE", "OUT_OF_RANGE":
			if !minSet || !maxSet {
				return fmt.Errorf("condition_config.min and max are required for UMODEL_METRICSET_CONDITION operator %s", operator)
			}
		case "ABOVE_UPPER", "BELOW_LOWER", "OUT_OF_BAND":
			if err := validateBaseline(false); err != nil {
				return err
			}
		case "PRESENT", "NOT_PRESENT":
		default:
			if !thresholdSet {
				return fmt.Errorf("condition_config.threshold is required for UMODEL_METRICSET_CONDITION operator %s", operator)
			}
		}
	case "UMODEL_METRICSET_MULTI_CONDITION", "PROMETHEUS_MULTI_CONDITION":
		if err := validateCmsAlertRuleV2MultiTriggers(conditionType, m, configured); err != nil {
			return err
		}
	case "APM_SIMPLE_CONDITION":
		for _, key := range []string{"operator", "aggregate"} {
			if err := requireString(key); err != nil {
				return err
			}
		}
		thresholdList, _ := m["threshold_list"].([]interface{})
		operator, _ := m["operator"].(string)
		if operator == "ABOVE_UPPER" || operator == "BELOW_LOWER" || operator == "OUT_OF_BAND" {
			if err := validateBaseline(true); err != nil {
				return err
			}
		} else if len(thresholdList) == 0 && !thresholdSet {
			return fmt.Errorf("condition_config.threshold or threshold_list is required for APM_SIMPLE_CONDITION")
		}
		if operator == "YOY_UP" || operator == "YOY_DOWN" {
			if err := requireString("yoy_time_unit"); err != nil {
				return err
			}
			if value, _ := m["yoy_time_value"].(int); value == 0 {
				return fmt.Errorf("condition_config.yoy_time_value is required for APM_SIMPLE_CONDITION operator %s", operator)
			}
		}
	case "APM_COMPOSITE_CONDITION":
		for _, key := range []string{"relation", "severity"} {
			if err := requireString(key); err != nil {
				return err
			}
		}
		if compareList, _ := m["compare_list"].([]interface{}); len(compareList) == 0 {
			return fmt.Errorf("condition_config.compare_list must contain at least one entry for APM_COMPOSITE_CONDITION")
		}
	case "SLS_MULTI_CONDITION":
		triggers, _ := m["triggers"].([]interface{})
		if len(triggers) == 0 {
			return fmt.Errorf("condition_config.triggers must contain at least one entry for SLS_MULTI_CONDITION")
		}
		severityPriority := map[string]int{"CRITICAL": 0, "ERROR": 1, "WARN": 2, "WARNING": 2, "INFO": 3}
		previousPriority := -1
		for i, rawTrigger := range triggers {
			trigger, ok := rawTrigger.(map[string]interface{})
			if !ok {
				return fmt.Errorf("condition_config.triggers.%d must be an object", i)
			}
			prefix := fmt.Sprintf("condition_config.triggers.%d", i)
			conditions, _ := trigger["conditions"].([]interface{})
			if expressionType, _ := trigger["expression_type"].(string); expressionType != "" || len(conditions) > 0 {
				return fmt.Errorf("%s.expression_type and conditions are not supported for SLS_MULTI_CONDITION", prefix)
			}
			for _, key := range []string{"query_name", "logic_operator"} {
				if value, _ := trigger[key].(string); value != "" {
					return fmt.Errorf("%s.%s is not supported for SLS_MULTI_CONDITION", prefix, key)
				}
			}
			for _, key := range []string{"threshold", "min", "max"} {
				value, _ := trigger[key].(float64)
				if value != 0 || configured[prefix+"."+key] {
					return fmt.Errorf("%s.%s is not supported for SLS_MULTI_CONDITION", prefix, key)
				}
			}
			for _, item := range []struct {
				key         string
				replacement string
			}{
				{"match_field", "condition"},
				{"match_operator", "condition"},
				{"match_value", "condition"},
				{"count_operator", "count_condition"},
				{"count_threshold", "count_condition"},
			} {
				if configured[fmt.Sprintf("condition_config.triggers.%d.%s", i, item.key)] {
					return fmt.Errorf("condition_config.triggers.%d.%s is deprecated and disabled on the SLS write path; use %s", i, item.key, item.replacement)
				}
			}
			for _, key := range []string{"operator", "condition", "count_condition", "severity"} {
				if value, _ := trigger[key].(string); value == "" {
					return fmt.Errorf("condition_config.triggers.%d.%s is required for SLS_MULTI_CONDITION", i, key)
				}
			}
			severity, _ := trigger["severity"].(string)
			priority, known := severityPriority[severity]
			if !known {
				return fmt.Errorf("condition_config.triggers.%d.severity must be CRITICAL, ERROR, WARN, WARNING, or INFO", i)
			}
			if priority < previousPriority {
				return fmt.Errorf("condition_config.triggers must follow severity priority CRITICAL > ERROR > WARN/WARNING > INFO for SLS_MULTI_CONDITION")
			}
			previousPriority = priority
		}
	}
	if conditionType == "UMODEL_LOGSET_CONDITION" {
		for _, key := range []string{"match_operator", "severity"} {
			if value, _ := m[key].(string); value == "" {
				return fmt.Errorf("condition_config.%s is required for UMODEL_LOGSET_CONDITION", key)
			}
		}
		if duration, _ := m["duration_secs"].(int); duration == 0 {
			return fmt.Errorf("condition_config.duration_secs is required for UMODEL_LOGSET_CONDITION")
		}
		matchOperator, _ := m["match_operator"].(string)
		if matchOperator == "CONTAINS" || matchOperator == "EQUALS" || matchOperator == "REGEX" {
			for _, key := range []string{"match_field", "match_value"} {
				if value, _ := m[key].(string); value == "" {
					return fmt.Errorf("condition_config.%s is required when condition_config.match_operator is %s", key, matchOperator)
				}
			}
		}
	}
	if conditionType == "CLOUD_MONITORING_CONDITION" {
		escalationType, _ := m["escalation_type"].(string)
		if configured["condition_config.escalation_type"] && escalationType == "" {
			return fmt.Errorf("condition_config.escalation_type is required for CLOUD_MONITORING_CONDITION")
		}
		escalationType, escalationConfigured, err := cmsAlertRuleV2EscalationWriteType(m, configured)
		if err != nil {
			return err
		}
		if requireEscalation && !escalationConfigured {
			return fmt.Errorf("condition_config.escalation_type is required for CLOUD_MONITORING_CONDITION")
		}
		if escalationConfigured && escalationType == "SIMPLE" {
			blocks, _ := m["simple_escalation"].([]interface{})
			if len(blocks) == 0 {
				return fmt.Errorf("condition_config.simple_escalation is required when condition_config.escalation_type is SIMPLE")
			}
			block, ok := blocks[0].(map[string]interface{})
			if !ok {
				return fmt.Errorf("condition_config.simple_escalation.0 must be an object")
			}
			if value, _ := block["metric_name"].(string); value == "" {
				return fmt.Errorf("condition_config.simple_escalation.0.metric_name is required for CLOUD_MONITORING_CONDITION SIMPLE")
			}
			if value, _ := block["period"].(int); value == 0 {
				return fmt.Errorf("condition_config.simple_escalation.0.period is required for CLOUD_MONITORING_CONDITION SIMPLE")
			}
			if value, _ := block["escalations"].([]interface{}); len(value) == 0 {
				return fmt.Errorf("condition_config.simple_escalation.0.escalations must contain at least one entry")
			}
		}
		if escalationConfigured && escalationType == "COMPOSITE" {
			blocks, _ := m["composite_escalation"].([]interface{})
			if len(blocks) == 0 {
				return fmt.Errorf("condition_config.composite_escalation is required when condition_config.escalation_type is COMPOSITE")
			}
			block, ok := blocks[0].(map[string]interface{})
			if !ok {
				return fmt.Errorf("condition_config.composite_escalation.0 must be an object")
			}
			for _, key := range []string{"relation", "severity"} {
				if value, _ := block[key].(string); value == "" {
					return fmt.Errorf("condition_config.composite_escalation.0.%s is required for CLOUD_MONITORING_CONDITION COMPOSITE", key)
				}
			}
			if value, _ := block["times"].(int); value == 0 {
				return fmt.Errorf("condition_config.composite_escalation.0.times is required for CLOUD_MONITORING_CONDITION COMPOSITE")
			}
			if value, _ := block["escalations"].([]interface{}); len(value) == 0 {
				return fmt.Errorf("condition_config.composite_escalation.0.escalations must contain at least one entry")
			}
		}
	}
	return nil
}

func validateCmsAlertRuleV2DatasourceConfig(m map[string]interface{}) error {
	datasourceType, _ := m["type"].(string)
	if datasourceType != "SLS" {
		return nil
	}
	if project, _ := m["project"].(string); project == "" {
		return fmt.Errorf("datasource_config.project is required for SLS")
	}
	stores, _ := m["stores"].([]interface{})
	if len(stores) == 0 {
		return fmt.Errorf("datasource_config.stores must contain at least one entry for SLS")
	}
	for i, rawStore := range stores {
		store, ok := rawStore.(map[string]interface{})
		if !ok {
			return fmt.Errorf("datasource_config.stores.%d must be an object", i)
		}
		for _, key := range []string{"store", "store_type"} {
			if value, _ := store[key].(string); value == "" {
				return fmt.Errorf("datasource_config.stores.%d.%s is required for SLS", i, key)
			}
		}
	}
	return nil
}

func cmsAlertRuleV2DiffConfigPresence(d *schema.ResourceDiff) (map[string]bool, error) {
	configured := make(map[string]bool)
	add := func(key string, path cty.Path) error {
		value, diagnostics := d.GetRawConfigAt(path)
		if diagnostics.HasError() {
			return fmt.Errorf("error retrieving raw configuration for %s", key)
		}
		configured[key] = cmsAlertRuleV2WriteFieldPresence(key, value)
		return nil
	}
	addSingletonChild := func(block, key string) error {
		parentPath := cty.GetAttrPath(block)
		parent, diagnostics := d.GetRawConfigAt(parentPath)
		if diagnostics.HasError() {
			return fmt.Errorf("error retrieving raw configuration for %s", block)
		}
		pathKey := block + "." + key
		if !parent.IsKnown() || parent.IsNull() || parent.LengthInt() == 0 {
			configured[pathKey] = false
			return nil
		}
		return add(pathKey, parentPath.Index(cty.NumberIntVal(0)).GetAttr(key))
	}
	hasSingleton := func(block string) (bool, error) {
		parent, diagnostics := d.GetRawConfigAt(cty.GetAttrPath(block))
		if diagnostics.HasError() {
			return false, fmt.Errorf("error retrieving raw configuration for %s", block)
		}
		return parent.IsKnown() && !parent.IsNull() && parent.LengthInt() > 0, nil
	}
	parentPath := cty.GetAttrPath("observe_resource_config")
	parent, diagnostics := d.GetRawConfigAt(parentPath)
	if diagnostics.HasError() {
		return nil, fmt.Errorf("error retrieving raw configuration for observe_resource_config")
	}
	if !parent.IsKnown() || parent.IsNull() || parent.LengthInt() == 0 {
		configured["observe_resource_config.relation_type"] = false
	} else if err := add("observe_resource_config.relation_type", parentPath.Index(cty.NumberIntVal(0)).GetAttr("relation_type")); err != nil {
		return nil, err
	}
	for _, key := range []string{"enable_rca", "digital_employee_name"} {
		if err := addSingletonChild("rca_config", key); err != nil {
			return nil, err
		}
	}
	if raw, ok := d.Get("query_config").([]interface{}); ok && len(raw) > 0 && raw[0] != nil {
		for _, field := range cmsAlertRuleV2QueryWriteFields {
			if err := addSingletonChild("query_config", field.name); err != nil {
				return nil, err
			}
		}
		if known, err := hasSingleton("query_config"); err != nil {
			return nil, err
		} else if known {
			if block, ok := raw[0].(map[string]interface{}); ok {
				if queries, ok := block["queries"].([]interface{}); ok {
					for i := range queries {
						for _, key := range []string{"start", "end", "window"} {
							pathKey := fmt.Sprintf("query_config.queries.%d.%s", i, key)
							path := cty.GetAttrPath("query_config").Index(cty.NumberIntVal(0)).GetAttr("queries").Index(cty.NumberIntVal(int64(i))).GetAttr(key)
							if err := add(pathKey, path); err != nil {
								return nil, err
							}
						}
					}
				}
			}
		}
	}
	if raw, ok := d.Get("condition_config").([]interface{}); ok && len(raw) > 0 && raw[0] != nil {
		for _, field := range cmsAlertRuleV2ConditionWriteFields {
			if err := addSingletonChild("condition_config", field.name); err != nil {
				return nil, err
			}
		}
		rawCondition, diagnostics := d.GetRawConfigAt(cty.GetAttrPath("condition_config"))
		if diagnostics.HasError() {
			return nil, fmt.Errorf("error retrieving raw configuration for condition_config")
		}
		for i, conditionCount := range cmsAlertRuleV2RawTriggerShape(rawCondition) {
			for _, key := range []string{"match_field", "match_operator", "match_value", "count_operator", "count_threshold", "duration_secs", "threshold", "min", "max", "query_name", "operator", "logic_operator", "conditions"} {
				pathKey := fmt.Sprintf("condition_config.triggers.%d.%s", i, key)
				path := cty.GetAttrPath("condition_config").Index(cty.NumberIntVal(0)).GetAttr("triggers").Index(cty.NumberIntVal(int64(i))).GetAttr(key)
				if err := add(pathKey, path); err != nil {
					return nil, err
				}
			}
			for j := 0; j < conditionCount; j++ {
				for _, key := range []string{"threshold", "min", "max", "abs_deviation", "sensitivity", "baseline_period"} {
					pathKey := fmt.Sprintf("condition_config.triggers.%d.conditions.%d.%s", i, j, key)
					path := cty.GetAttrPath("condition_config").Index(cty.NumberIntVal(0)).GetAttr("triggers").Index(cty.NumberIntVal(int64(i))).GetAttr("conditions").Index(cty.NumberIntVal(int64(j))).GetAttr(key)
					if err := add(pathKey, path); err != nil {
						return nil, err
					}
				}
			}
		}
	}
	return configured, nil
}

func cmsAlertRuleV2RawSingleton(d *schema.ResourceDiff, key string) (cty.Value, bool, error) {
	raw, diagnostics := d.GetRawConfigAt(cty.GetAttrPath(key))
	if diagnostics.HasError() {
		return cty.NilVal, false, fmt.Errorf("error retrieving raw configuration for %s", key)
	}
	if !raw.IsKnown() || raw.IsNull() || raw.LengthInt() == 0 {
		return cty.NilVal, false, nil
	}
	block := raw.Index(cty.NumberIntVal(0))
	if !block.IsKnown() || block.IsNull() {
		return cty.NilVal, false, nil
	}
	return block, true, nil
}

func cmsAlertRuleV2RawKnownValue(block cty.Value, key string) (cty.Value, bool) {
	value := block.GetAttr(key)
	return value, value.IsKnown() && !value.IsNull()
}

func cmsAlertRuleV2RawKnownString(block cty.Value, key string) (string, bool) {
	value, ok := cmsAlertRuleV2RawKnownValue(block, key)
	if !ok {
		return "", false
	}
	return value.AsString(), true
}

func cmsAlertRuleV2RawStringMissing(block cty.Value, key string) bool {
	value := block.GetAttr(key)
	return value.IsKnown() && (value.IsNull() || value.AsString() == "")
}

func cmsAlertRuleV2RawNumberZero(block cty.Value, key string) bool {
	value := block.GetAttr(key)
	return value.IsKnown() && (value.IsNull() || value.AsBigFloat().Sign() == 0)
}

func cmsAlertRuleV2RawKnownList(block cty.Value, key string) (cty.Value, bool) {
	return cmsAlertRuleV2RawKnownValue(block, key)
}

func cmsAlertRuleV2RawCollectionMissing(block cty.Value, key string) bool {
	value := block.GetAttr(key)
	return value.IsKnown() && (value.IsNull() || value.LengthInt() == 0)
}

func cmsAlertRuleV2NullsAsZero(value cty.Value) (cty.Value, error) {
	return cty.Transform(value, func(_ cty.Path, value cty.Value) (cty.Value, error) {
		if !value.IsKnown() || !value.IsNull() {
			return value, nil
		}
		valueType := value.Type()
		switch {
		case valueType.Equals(cty.String):
			return cty.StringVal(""), nil
		case valueType.Equals(cty.Number):
			return cty.NumberIntVal(0), nil
		case valueType.Equals(cty.Bool):
			return cty.False, nil
		case valueType.IsListType():
			return cty.ListValEmpty(valueType.ElementType()), nil
		case valueType.IsSetType():
			return cty.SetValEmpty(valueType.ElementType()), nil
		case valueType.IsMapType():
			return cty.MapValEmpty(valueType.ElementType()), nil
		default:
			return value, nil
		}
	})
}

func cmsAlertRuleV2UnchangedReadConfig(d *schema.ResourceDiff, key string) bool {
	if d.Id() == "" {
		return false
	}
	config, diagnostics := d.GetRawConfigAt(cty.GetAttrPath(key))
	if diagnostics.HasError() || !config.IsKnown() {
		return false
	}
	if config.IsNull() {
		return true
	}
	state := d.GetRawState()
	if !state.IsKnown() || state.IsNull() {
		return false
	}
	stateValue := state.GetAttr(key)
	if !stateValue.IsKnown() {
		return false
	}
	config, err := cmsAlertRuleV2NullsAsZero(config)
	if err != nil {
		return false
	}
	stateValue, err = cmsAlertRuleV2NullsAsZero(stateValue)
	return err == nil && config.RawEquals(stateValue)
}

func cmsAlertRuleV2ExplicitValueOverNull(config, state cty.Value) bool {
	if !config.IsKnown() || !state.IsKnown() {
		return true
	}
	if config.IsNull() {
		return false
	}
	if state.IsNull() || !config.Type().Equals(state.Type()) {
		return true
	}
	switch {
	case config.Type().IsObjectType():
		for name, configValue := range config.AsValueMap() {
			if !state.Type().HasAttribute(name) || cmsAlertRuleV2ExplicitValueOverNull(configValue, state.GetAttr(name)) {
				return true
			}
		}
	case config.Type().IsMapType():
		stateValues := state.AsValueMap()
		for name, configValue := range config.AsValueMap() {
			stateValue, ok := stateValues[name]
			if !ok || cmsAlertRuleV2ExplicitValueOverNull(configValue, stateValue) {
				return true
			}
		}
	case config.Type().IsListType() || config.Type().IsSetType() || config.Type().IsTupleType():
		configValues := config.AsValueSlice()
		stateValues := state.AsValueSlice()
		if len(configValues) != len(stateValues) {
			return true
		}
		for i := range configValues {
			if cmsAlertRuleV2ExplicitValueOverNull(configValues[i], stateValues[i]) {
				return true
			}
		}
	}
	return false
}

func cmsAlertRuleV2ResolvedBlockNeedsValidation(d *schema.ResourceData, key string) bool {
	if d.Id() == "" {
		return true
	}
	config, diagnostics := d.GetRawConfigAt(cty.GetAttrPath(key))
	if diagnostics.HasError() || !config.IsKnown() {
		return true
	}
	if config.IsNull() {
		return false
	}
	state := d.GetRawState()
	if !state.IsKnown() || state.IsNull() {
		return true
	}
	stateValue := state.GetAttr(key)
	if !stateValue.IsKnown() {
		return true
	}
	normalizedConfig, err := cmsAlertRuleV2NullsAsZero(config)
	if err != nil {
		return true
	}
	normalizedState, err := cmsAlertRuleV2NullsAsZero(stateValue)
	if err != nil || !normalizedConfig.RawEquals(normalizedState) {
		return true
	}
	return cmsAlertRuleV2ExplicitValueOverNull(config, stateValue)
}

func cmsAlertRuleV2ResolvedDynamicBaselineBoundaryConfigured(d *schema.ResourceData, configured map[string]bool) bool {
	block := cmsAlertRuleV2FirstMap(d.Get("condition_config"))
	if block == nil {
		return false
	}
	dynamic := func(operand map[string]interface{}) bool {
		operator, _ := operand["operator"].(string)
		return operator == "ABOVE_UPPER" || operator == "BELOW_LOWER" || operator == "OUT_OF_BAND"
	}
	boundaryConfigured := func(prefix string) bool {
		return configured[prefix+".threshold"] || configured[prefix+".min"] || configured[prefix+".max"]
	}
	if dynamic(block) && boundaryConfigured("condition_config") {
		return true
	}
	triggers, _ := block["triggers"].([]interface{})
	for i, rawTrigger := range triggers {
		trigger, _ := rawTrigger.(map[string]interface{})
		prefix := fmt.Sprintf("condition_config.triggers.%d", i)
		if dynamic(trigger) && boundaryConfigured(prefix) {
			return true
		}
		conditions, _ := trigger["conditions"].([]interface{})
		for j, rawCondition := range conditions {
			condition, _ := rawCondition.(map[string]interface{})
			if dynamic(condition) && boundaryConfigured(fmt.Sprintf("%s.conditions.%d", prefix, j)) {
				return true
			}
		}
	}
	return false
}

func validateCmsAlertRuleV2KnownQueryConfig(d *schema.ResourceDiff) error {
	unchangedRead := cmsAlertRuleV2UnchangedReadConfig(d, "query_config")
	block, ok, err := cmsAlertRuleV2RawSingleton(d, "query_config")
	if err != nil || !ok {
		return err
	}
	queryType, typeSet := cmsAlertRuleV2RawKnownString(block, "type")
	validateWindowSecs := func() error {
		windowSecs, set := cmsAlertRuleV2RawKnownValue(block, "window_secs")
		if !set {
			return nil
		}
		if windowSecs.AsBigFloat().Sign() == 0 {
			return fmt.Errorf("query_config.window_secs is required when query_config.type is %s", queryType)
		}
		value, _ := windowSecs.AsBigFloat().Int64()
		if value < 60 || value > 86400 {
			return fmt.Errorf("query_config.window_secs must be between 60 and 86400 when query_config.type is %s", queryType)
		}
		return nil
	}
	if unchangedRead {
		if typeSet && (queryType == "UMODEL_LOGSET_QUERY" || queryType == "UMODEL_METRICSET_QUERY") {
			if windowSecs := block.GetAttr("window_secs"); windowSecs.IsKnown() && windowSecs.IsNull() {
				return fmt.Errorf("query_config.window_secs is required when query_config.type is %s", queryType)
			}
			return validateWindowSecs()
		}
		return nil
	}
	if typeSet {
		configured := make(map[string]bool)
		for _, field := range cmsAlertRuleV2QueryWriteFields {
			value, _ := cmsAlertRuleV2RawKnownValue(block, field.name)
			configured["query_config."+field.name] = cmsAlertRuleV2WriteFieldPresence("query_config."+field.name, value)
		}
		if windowSecs, set := cmsAlertRuleV2RawKnownValue(block, "window_secs"); set && windowSecs.AsBigFloat().Sign() == 0 {
			configured["query_config.window_secs"] = false
		}
		if configured["query_config.enable_data_complete_check"] && queryType != "PROMETHEUS_SINGLE_QUERY" && queryType != "PROMETHEUS_MULTI_QUERY" {
			return fmt.Errorf("query_config.enable_data_complete_check is only supported for PROMETHEUS_SINGLE_QUERY or PROMETHEUS_MULTI_QUERY")
		}
		if err := validateCmsAlertRuleV2WriteFields("query_config", queryType, configured, cmsAlertRuleV2QueryWriteFields); err != nil {
			return err
		}
		if configured["query_config.group_field_list"] {
			if groupType, set := cmsAlertRuleV2RawKnownString(block, "group_type"); set && groupType != "custom" {
				return fmt.Errorf("query_config.group_field_list requires query_config.group_type to be custom")
			}
		}
		switch queryType {
		case "UMODEL_LOGSET_QUERY":
			for _, key := range []string{"log_set", "expr"} {
				if value, set := cmsAlertRuleV2RawKnownString(block, key); set && value == "" {
					return fmt.Errorf("query_config.%s is required when query_config.type is %s", key, queryType)
				}
			}
			if err := validateWindowSecs(); err != nil {
				return err
			}
		case "UMODEL_METRICSET_QUERY":
			if err := validateWindowSecs(); err != nil {
				return err
			}
			if aggregate, set := cmsAlertRuleV2RawKnownString(block, "aggregate"); set && aggregate == "" {
				return fmt.Errorf("query_config.aggregate is required when query_config.type is %s", queryType)
			}
		}
	}
	if !typeSet || queryType != "SLS_MULTI_QUERY" {
		return nil
	}
	queries, queriesSet := cmsAlertRuleV2RawKnownList(block, "queries")
	if cmsAlertRuleV2RawCollectionMissing(block, "queries") {
		return fmt.Errorf("query_config.queries must contain at least one entry for SLS_MULTI_QUERY")
	}
	joinings, joiningsSet := cmsAlertRuleV2RawKnownList(block, "joinings")
	if joiningsSet {
		if joinings.LengthInt() > 2 {
			return fmt.Errorf("query_config.joinings supports at most two entries")
		}
		if queriesSet && joinings.LengthInt() != queries.LengthInt()-1 {
			return fmt.Errorf("query_config.joinings must positionally connect consecutive queries")
		}
	}
	if queriesSet {
		for i := 0; i < queries.LengthInt(); i++ {
			query := queries.Index(cty.NumberIntVal(int64(i)))
			if !query.IsKnown() || query.IsNull() {
				continue
			}
			if cmsAlertRuleV2RawStringMissing(query, "expr") {
				return fmt.Errorf("query_config.queries.%d.expr is required", i)
			}
			window, windowSet := cmsAlertRuleV2RawKnownValue(query, "window")
			start, startSet := cmsAlertRuleV2RawKnownValue(query, "start")
			end, endSet := cmsAlertRuleV2RawKnownValue(query, "end")
			if windowSet && (startSet || endSet) {
				return fmt.Errorf("query_config.queries.%d.window is mutually exclusive with start and end", i)
			}
			if window.IsKnown() && start.IsKnown() && end.IsKnown() && !windowSet && !startSet && !endSet {
				return fmt.Errorf("query_config.queries.%d requires window or start/end", i)
			}
		}
	}
	if joiningsSet {
		for i := 0; i < joinings.LengthInt(); i++ {
			joining := joinings.Index(cty.NumberIntVal(int64(i)))
			if !joining.IsKnown() || joining.IsNull() {
				continue
			}
			if cmsAlertRuleV2RawStringMissing(joining, "type") {
				return fmt.Errorf("query_config.joinings.%d.type is required", i)
			}
			conditions, conditionsSet := cmsAlertRuleV2RawKnownList(joining, "conditions")
			if !conditionsSet {
				continue
			}
			for j := 0; j < conditions.LengthInt(); j++ {
				condition := conditions.Index(cty.NumberIntVal(int64(j)))
				if !condition.IsKnown() || condition.IsNull() {
					continue
				}
				if lhs, ok := cmsAlertRuleV2RawKnownString(condition, "lhs_field"); ok {
					prefix := fmt.Sprintf("$%d.", i)
					if !strings.HasPrefix(lhs, prefix) || len(lhs) == len(prefix) {
						return fmt.Errorf("query_config.joinings.%d.conditions.%d.lhs_field must use %s<field>", i, j, prefix)
					}
				}
				if rhs, ok := cmsAlertRuleV2RawKnownString(condition, "rhs_field"); ok {
					prefix := fmt.Sprintf("$%d.", i+1)
					if !strings.HasPrefix(rhs, prefix) || len(rhs) == len(prefix) {
						return fmt.Errorf("query_config.joinings.%d.conditions.%d.rhs_field must use %s<field>", i, j, prefix)
					}
				}
				if cmsAlertRuleV2RawStringMissing(condition, "operator") {
					return fmt.Errorf("query_config.joinings.%d.conditions.%d.operator is required", i, j)
				}
			}
		}
	}
	return nil
}

func validateCmsAlertRuleV2KnownConditionConfig(d *schema.ResourceDiff) error {
	if cmsAlertRuleV2UnchangedReadConfig(d, "condition_config") {
		return nil
	}
	block, ok, err := cmsAlertRuleV2RawSingleton(d, "condition_config")
	if err != nil || !ok {
		return err
	}
	conditionType, typeSet := cmsAlertRuleV2RawKnownString(block, "type")
	configured := make(map[string]bool)
	for _, field := range cmsAlertRuleV2ConditionWriteFields {
		value, _ := cmsAlertRuleV2RawKnownValue(block, field.name)
		configured["condition_config."+field.name] = cmsAlertRuleV2WriteFieldPresence("condition_config."+field.name, value)
	}
	if _, ok := cmsAlertRuleV2RawKnownValue(block, "no_data_duration_secs"); ok {
		return fmt.Errorf("condition_config.no_data_duration_secs is reserved and is not supported by the Cms API")
	}
	noDataPolicy, policySet := cmsAlertRuleV2RawKnownString(block, "no_data_policy")
	if policySet && noDataPolicy != "" && typeSet {
		supported := map[string]bool{
			"CLOUD_MONITORING_CONDITION":  true,
			"PROMETHEUS_SIMPLE_CONDITION": true,
			"PROMETHEUS_MULTI_CONDITION":  true,
			"APM_SIMPLE_CONDITION":        true,
			"APM_COMPOSITE_CONDITION":     true,
		}
		if !supported[conditionType] {
			return fmt.Errorf("condition_config.no_data_policy is not supported when condition_config.type is %s", conditionType)
		}
		if noDataPolicy == "APPEND_VALUE" && conditionType != "APM_SIMPLE_CONDITION" && conditionType != "APM_COMPOSITE_CONDITION" {
			return fmt.Errorf("condition_config.no_data_policy=APPEND_VALUE is only supported for APM conditions")
		}
	}
	if severity, ok := cmsAlertRuleV2RawKnownString(block, "no_data_alert_severity"); ok && severity != "" {
		if typeSet && conditionType != "PROMETHEUS_SIMPLE_CONDITION" && conditionType != "PROMETHEUS_MULTI_CONDITION" {
			return fmt.Errorf("condition_config.no_data_alert_severity is only supported for Prometheus conditions")
		}
		if policySet && noDataPolicy != "NO_DATA_TO_ALERT" {
			return fmt.Errorf("condition_config.no_data_alert_severity requires condition_config.no_data_policy=NO_DATA_TO_ALERT")
		}
	}
	if level, ok := cmsAlertRuleV2RawKnownString(block, "no_data_alert_level"); ok && level != "" && typeSet && conditionType != "SLS_MULTI_CONDITION" {
		return fmt.Errorf("condition_config.no_data_alert_level is only supported for SLS_MULTI_CONDITION")
	}
	if _, ok := cmsAlertRuleV2RawKnownValue(block, "no_data_append_value"); ok && typeSet && conditionType != "APM_SIMPLE_CONDITION" && conditionType != "APM_COMPOSITE_CONDITION" {
		return fmt.Errorf("condition_config.no_data_append_value is only supported for APM conditions")
	}
	if !typeSet {
		return nil
	}
	if err := validateCmsAlertRuleV2WriteFields("condition_config", conditionType, configured, cmsAlertRuleV2ConditionWriteFields); err != nil {
		return err
	}
	operator, operatorSet := cmsAlertRuleV2RawKnownString(block, "operator")
	dynamicBaseline := operatorSet && (operator == "ABOVE_UPPER" || operator == "BELOW_LOWER" || operator == "OUT_OF_BAND")
	if dynamicBaseline && (conditionType == "UMODEL_METRICSET_CONDITION" || conditionType == "APM_SIMPLE_CONDITION") {
		if conditionType == "APM_SIMPLE_CONDITION" && cmsAlertRuleV2RawStringMissing(block, "sensitivity") {
			return fmt.Errorf("condition_config.sensitivity is required for %s dynamic baseline operators", conditionType)
		}
		for _, key := range []string{"threshold", "min", "max"} {
			if _, ok := cmsAlertRuleV2RawKnownValue(block, key); ok {
				return fmt.Errorf("condition_config.threshold, min and max are not supported for %s dynamic baseline operators", conditionType)
			}
		}
	}
	switch conditionType {
	case "PROMETHEUS_SIMPLE_CONDITION":
		if operatorSet && operator != "" {
			return fmt.Errorf("condition_config.operator is not supported for PROMETHEUS_SIMPLE_CONDITION; configure the comparison in PromQL")
		}
		if _, ok := cmsAlertRuleV2RawKnownValue(block, "threshold"); ok {
			return fmt.Errorf("condition_config.threshold is not supported for PROMETHEUS_SIMPLE_CONDITION; configure the comparison in PromQL")
		}
		if cmsAlertRuleV2RawStringMissing(block, "severity") {
			return fmt.Errorf("condition_config.severity is required for %s", conditionType)
		}
		if cmsAlertRuleV2RawNumberZero(block, "duration_secs") {
			return fmt.Errorf("condition_config.duration_secs is required for %s", conditionType)
		}
	case "UMODEL_METRICSET_CONDITION":
		for _, key := range []string{"operator", "severity"} {
			if cmsAlertRuleV2RawStringMissing(block, key) {
				return fmt.Errorf("condition_config.%s is required for %s", key, conditionType)
			}
		}
		if cmsAlertRuleV2RawNumberZero(block, "duration_secs") {
			return fmt.Errorf("condition_config.duration_secs is required for %s", conditionType)
		}
		if operatorSet {
			switch operator {
			case "IN_RANGE", "OUT_OF_RANGE":
				for _, key := range []string{"min", "max"} {
					if value := block.GetAttr(key); value.IsKnown() && value.IsNull() {
						return fmt.Errorf("condition_config.min and max are required for UMODEL_METRICSET_CONDITION operator %s", operator)
					}
				}
			case "ABOVE_UPPER", "BELOW_LOWER", "OUT_OF_BAND", "PRESENT", "NOT_PRESENT":
			default:
				if value := block.GetAttr("threshold"); value.IsKnown() && value.IsNull() {
					return fmt.Errorf("condition_config.threshold is required for UMODEL_METRICSET_CONDITION operator %s", operator)
				}
			}
		}
	case "UMODEL_METRICSET_MULTI_CONDITION", "PROMETHEUS_MULTI_CONDITION":
		triggers, triggersSet := cmsAlertRuleV2RawKnownList(block, "triggers")
		if cmsAlertRuleV2RawCollectionMissing(block, "triggers") {
			return fmt.Errorf("condition_config.triggers must contain at least one entry for %s", conditionType)
		}
		if triggersSet {
			severityPriority := map[string]int{"CRITICAL": 0, "ERROR": 1, "WARN": 2, "WARNING": 2, "INFO": 3}
			previousPriority := -1
			for i := 0; i < triggers.LengthInt(); i++ {
				trigger := triggers.Index(cty.NumberIntVal(int64(i)))
				if !trigger.IsKnown() || trigger.IsNull() {
					previousPriority = -1
					continue
				}
				if cmsAlertRuleV2RawStringMissing(trigger, "severity") {
					return fmt.Errorf("condition_config.triggers.%d.severity is required for %s", i, conditionType)
				}
				if severity, severitySet := cmsAlertRuleV2RawKnownString(trigger, "severity"); severitySet {
					priority, known := severityPriority[cmsAlertRuleV2CanonicalSeverity(severity)]
					if !known {
						return fmt.Errorf("condition_config.triggers.%d.severity must be CRITICAL, ERROR, WARN, WARNING, or INFO", i)
					}
					if previousPriority >= 0 && priority < previousPriority {
						return fmt.Errorf("condition_config.triggers must follow severity priority CRITICAL > ERROR > WARN/WARNING > INFO for %s", conditionType)
					}
					previousPriority = priority
				}
				expressionType, expressionSet := cmsAlertRuleV2RawKnownString(trigger, "expression_type")
				if cmsAlertRuleV2RawStringMissing(trigger, "expression_type") {
					return fmt.Errorf("condition_config.triggers.%d.expression_type is required for %s", i, conditionType)
				}
				if expressionSet {
					switch expressionType {
					case "SIMPLE":
						if cmsAlertRuleV2RawStringMissing(trigger, "query_name") {
							return fmt.Errorf("condition_config.triggers.%d.query_name is required for SIMPLE", i)
						}
						if operator, ok := cmsAlertRuleV2RawKnownString(trigger, "operator"); ok && conditionType == "PROMETHEUS_MULTI_CONDITION" && (operator == "IN_RANGE" || operator == "OUT_OF_RANGE") {
							return fmt.Errorf("condition_config.triggers.%d.operator=%s is not supported for %s", i, operator, conditionType)
						}
					case "COMPOSITE":
						if cmsAlertRuleV2RawStringMissing(trigger, "logic_operator") {
							return fmt.Errorf("condition_config.triggers.%d.logic_operator is required for COMPOSITE", i)
						}
						if cmsAlertRuleV2RawCollectionMissing(trigger, "conditions") {
							return fmt.Errorf("condition_config.triggers.%d.conditions must contain at least one entry for COMPOSITE", i)
						}
						conditions, conditionsSet := cmsAlertRuleV2RawKnownList(trigger, "conditions")
						if conditionsSet {
							for j := 0; j < conditions.LengthInt(); j++ {
								condition := conditions.Index(cty.NumberIntVal(int64(j)))
								if !condition.IsKnown() || condition.IsNull() {
									continue
								}
								for _, key := range []string{"query_name", "operator"} {
									if cmsAlertRuleV2RawStringMissing(condition, key) {
										return fmt.Errorf("condition_config.triggers.%d.conditions.%d.%s is required", i, j, key)
									}
								}
								if operator, ok := cmsAlertRuleV2RawKnownString(condition, "operator"); ok && conditionType == "PROMETHEUS_MULTI_CONDITION" && (operator == "IN_RANGE" || operator == "OUT_OF_RANGE") {
									return fmt.Errorf("condition_config.triggers.%d.conditions.%d.operator=%s is not supported for %s", i, j, operator, conditionType)
								}
								if operator, ok := cmsAlertRuleV2RawKnownString(condition, "operator"); ok && (operator == "ABOVE_UPPER" || operator == "BELOW_LOWER" || operator == "OUT_OF_BAND") {
									if conditionType != "UMODEL_METRICSET_MULTI_CONDITION" {
										return fmt.Errorf("condition_config.triggers.%d.conditions.%d.operator=%s is not supported for %s", i, j, operator, conditionType)
									}
									for _, key := range []string{"threshold", "min", "max"} {
										if _, set := cmsAlertRuleV2RawKnownValue(condition, key); set {
											return fmt.Errorf("condition_config.triggers.%d.conditions.%d.%s is not supported for dynamic baseline operator %s", i, j, key, operator)
										}
									}
								}
							}
						}
					default:
						return fmt.Errorf("condition_config.triggers.%d.expression_type must be SIMPLE or COMPOSITE for %s", i, conditionType)
					}
				}
				if conditionType == "PROMETHEUS_MULTI_CONDITION" {
					if _, set := cmsAlertRuleV2RawKnownValue(block, "duration_secs"); set {
						return fmt.Errorf("condition_config.duration_secs is not supported for %s; use triggers.duration_secs", conditionType)
					}
					if cmsAlertRuleV2RawNumberZero(trigger, "duration_secs") {
						return fmt.Errorf("condition_config.triggers.%d.duration_secs is required for %s", i, conditionType)
					}
				} else {
					globalDuration := block.GetAttr("duration_secs")
					triggerDuration := trigger.GetAttr("duration_secs")
					if globalDuration.IsKnown() && triggerDuration.IsKnown() && cmsAlertRuleV2RawNumberZero(block, "duration_secs") && cmsAlertRuleV2RawNumberZero(trigger, "duration_secs") {
						return fmt.Errorf("condition_config.duration_secs or condition_config.triggers.%d.duration_secs is required for %s", i, conditionType)
					}
				}
			}
		}
	case "APM_SIMPLE_CONDITION":
		for _, key := range []string{"operator", "aggregate"} {
			if cmsAlertRuleV2RawStringMissing(block, key) {
				return fmt.Errorf("condition_config.%s is required for %s", key, conditionType)
			}
		}
		if operatorSet && !dynamicBaseline {
			thresholdList, listSet := cmsAlertRuleV2RawKnownList(block, "threshold_list")
			threshold := block.GetAttr("threshold")
			if threshold.IsKnown() && threshold.IsNull() && thresholdList.IsKnown() && (!listSet || thresholdList.LengthInt() == 0) {
				return fmt.Errorf("condition_config.threshold or threshold_list is required for APM_SIMPLE_CONDITION")
			}
		}
		if operatorSet && (operator == "YOY_UP" || operator == "YOY_DOWN") {
			if cmsAlertRuleV2RawStringMissing(block, "yoy_time_unit") {
				return fmt.Errorf("condition_config.yoy_time_unit is required for APM_SIMPLE_CONDITION operator %s", operator)
			}
			if cmsAlertRuleV2RawNumberZero(block, "yoy_time_value") {
				return fmt.Errorf("condition_config.yoy_time_value is required for APM_SIMPLE_CONDITION operator %s", operator)
			}
		}
	case "APM_COMPOSITE_CONDITION":
		for _, key := range []string{"relation", "severity"} {
			if cmsAlertRuleV2RawStringMissing(block, key) {
				return fmt.Errorf("condition_config.%s is required for %s", key, conditionType)
			}
		}
		if cmsAlertRuleV2RawCollectionMissing(block, "compare_list") {
			return fmt.Errorf("condition_config.compare_list must contain at least one entry for APM_COMPOSITE_CONDITION")
		}
	case "SLS_MULTI_CONDITION":
		triggers, triggersSet := cmsAlertRuleV2RawKnownList(block, "triggers")
		if cmsAlertRuleV2RawCollectionMissing(block, "triggers") {
			return fmt.Errorf("condition_config.triggers must contain at least one entry for SLS_MULTI_CONDITION")
		}
		if triggersSet {
			severityPriority := map[string]int{"CRITICAL": 0, "ERROR": 1, "WARN": 2, "WARNING": 2, "INFO": 3}
			previousPriority := -1
			for i := 0; i < triggers.LengthInt(); i++ {
				trigger := triggers.Index(cty.NumberIntVal(int64(i)))
				if !trigger.IsKnown() || trigger.IsNull() {
					previousPriority = -1
					continue
				}
				for _, key := range []string{"operator", "condition", "count_condition", "severity"} {
					if cmsAlertRuleV2RawStringMissing(trigger, key) {
						return fmt.Errorf("condition_config.triggers.%d.%s is required for SLS_MULTI_CONDITION", i, key)
					}
				}
				severity, severitySet := cmsAlertRuleV2RawKnownString(trigger, "severity")
				if !severitySet {
					previousPriority = -1
					continue
				}
				priority, known := severityPriority[severity]
				if !known {
					return fmt.Errorf("condition_config.triggers.%d.severity must be CRITICAL, ERROR, WARN, WARNING, or INFO", i)
				}
				if previousPriority >= 0 && priority < previousPriority {
					return fmt.Errorf("condition_config.triggers must follow severity priority CRITICAL > ERROR > WARN/WARNING > INFO for SLS_MULTI_CONDITION")
				}
				previousPriority = priority
			}
		}
	case "UMODEL_LOGSET_CONDITION":
		for _, key := range []string{"match_operator", "severity"} {
			if cmsAlertRuleV2RawStringMissing(block, key) {
				return fmt.Errorf("condition_config.%s is required for UMODEL_LOGSET_CONDITION", key)
			}
		}
		if cmsAlertRuleV2RawNumberZero(block, "duration_secs") {
			return fmt.Errorf("condition_config.duration_secs is required for UMODEL_LOGSET_CONDITION")
		}
		if matchOperator, ok := cmsAlertRuleV2RawKnownString(block, "match_operator"); ok && (matchOperator == "CONTAINS" || matchOperator == "EQUALS" || matchOperator == "REGEX") {
			for _, key := range []string{"match_field", "match_value"} {
				if cmsAlertRuleV2RawStringMissing(block, key) {
					return fmt.Errorf("condition_config.%s is required when condition_config.match_operator is %s", key, matchOperator)
				}
			}
		}
	case "CLOUD_MONITORING_CONDITION":
		escalationType, escalationSet := cmsAlertRuleV2RawKnownString(block, "escalation_type")
		if escalationSet && escalationType == "" {
			return fmt.Errorf("condition_config.escalation_type is required for CLOUD_MONITORING_CONDITION")
		}
		if escalationSet && escalationType != "SIMPLE" && escalationType != "COMPOSITE" {
			return fmt.Errorf("condition_config.escalation_type must be SIMPLE or COMPOSITE for CLOUD_MONITORING_CONDITION write operations")
		}
		simpleBlocks, simpleKnown := cmsAlertRuleV2RawKnownList(block, "simple_escalation")
		compositeBlocks, compositeKnown := cmsAlertRuleV2RawKnownList(block, "composite_escalation")
		simpleConfigured := simpleKnown && simpleBlocks.LengthInt() > 0
		compositeConfigured := compositeKnown && compositeBlocks.LengthInt() > 0
		if !escalationSet {
			if simpleConfigured && compositeConfigured {
				return fmt.Errorf("condition_config.simple_escalation and composite_escalation require an explicit condition_config.escalation_type when both are configured")
			}
			if simpleConfigured {
				escalationType, escalationSet = "SIMPLE", true
			}
			if compositeConfigured {
				escalationType, escalationSet = "COMPOSITE", true
			}
		}
		if escalationSet && (escalationType == "SIMPLE" && compositeConfigured || escalationType == "COMPOSITE" && simpleConfigured) {
			return fmt.Errorf("condition_config escalation blocks must match condition_config.escalation_type=%s", escalationType)
		}
		if escalationSet {
			key := "simple_escalation"
			if escalationType == "COMPOSITE" {
				key = "composite_escalation"
			}
			blocks, blocksSet := cmsAlertRuleV2RawKnownList(block, key)
			if cmsAlertRuleV2RawCollectionMissing(block, key) {
				return fmt.Errorf("condition_config.%s is required when condition_config.escalation_type is %s", key, escalationType)
			}
			if blocksSet && blocks.LengthInt() > 0 {
				escalation := blocks.Index(cty.NumberIntVal(0))
				if escalation.IsKnown() && !escalation.IsNull() {
					if escalationType == "SIMPLE" {
						if cmsAlertRuleV2RawStringMissing(escalation, "metric_name") {
							return fmt.Errorf("condition_config.simple_escalation.0.metric_name is required for CLOUD_MONITORING_CONDITION SIMPLE")
						}
						if cmsAlertRuleV2RawNumberZero(escalation, "period") {
							return fmt.Errorf("condition_config.simple_escalation.0.period is required for CLOUD_MONITORING_CONDITION SIMPLE")
						}
					} else {
						for _, field := range []string{"relation", "severity"} {
							if cmsAlertRuleV2RawStringMissing(escalation, field) {
								return fmt.Errorf("condition_config.composite_escalation.0.%s is required for CLOUD_MONITORING_CONDITION COMPOSITE", field)
							}
						}
						if cmsAlertRuleV2RawNumberZero(escalation, "times") {
							return fmt.Errorf("condition_config.composite_escalation.0.times is required for CLOUD_MONITORING_CONDITION COMPOSITE")
						}
					}
					if cmsAlertRuleV2RawCollectionMissing(escalation, "escalations") {
						return fmt.Errorf("condition_config.%s.0.escalations must contain at least one entry", key)
					}
				}
			}
		}
	}
	return nil
}

func validateCmsAlertRuleV2KnownDatasourceConfig(d *schema.ResourceDiff) error {
	if cmsAlertRuleV2UnchangedReadConfig(d, "datasource_config") {
		return nil
	}
	block, ok, err := cmsAlertRuleV2RawSingleton(d, "datasource_config")
	if err != nil || !ok {
		return err
	}
	datasourceType, typeSet := cmsAlertRuleV2RawKnownString(block, "type")
	if !typeSet || datasourceType != "SLS" {
		return nil
	}
	if cmsAlertRuleV2RawStringMissing(block, "project") {
		return fmt.Errorf("datasource_config.project is required for SLS")
	}
	stores, storesSet := cmsAlertRuleV2RawKnownList(block, "stores")
	if cmsAlertRuleV2RawCollectionMissing(block, "stores") {
		return fmt.Errorf("datasource_config.stores must contain at least one entry for SLS")
	}
	if storesSet {
		for i := 0; i < stores.LengthInt(); i++ {
			store := stores.Index(cty.NumberIntVal(int64(i)))
			if !store.IsKnown() || store.IsNull() {
				continue
			}
			for _, key := range []string{"store", "store_type"} {
				if cmsAlertRuleV2RawStringMissing(store, key) {
					return fmt.Errorf("datasource_config.stores.%d.%s is required for SLS", i, key)
				}
			}
		}
	}
	return nil
}

func validateCmsAlertRuleV2ObserveResourceConfig(v, datasourceV, queryV interface{}, configured map[string]bool, siblingsKnown bool) error {
	if !configured["observe_resource_config.relation_type"] {
		return nil
	}
	firstBlock := func(value interface{}) map[string]interface{} {
		raw, ok := value.([]interface{})
		if !ok || len(raw) == 0 || raw[0] == nil {
			return nil
		}
		block, _ := raw[0].(map[string]interface{})
		return block
	}
	observe := firstBlock(v)
	if observe == nil {
		return nil
	}
	relationType, _ := observe["relation_type"].(string)
	if relationType == "UMODEL_ENTITY" {
		return fmt.Errorf("observe_resource_config.relation_type=UMODEL_ENTITY is read-only and cannot be used on the write path")
	}
	if relationType == "TAG" {
		if !siblingsKnown {
			return nil
		}
		datasourceType, _ := firstBlock(datasourceV)["type"].(string)
		queryType, _ := firstBlock(queryV)["type"].(string)
		if datasourceType != "APM" || queryType != "APM_MULTI_QUERY" {
			return fmt.Errorf("observe_resource_config.relation_type=TAG requires datasource_config.type=APM and query_config.type=APM_MULTI_QUERY")
		}
	}
	return nil
}

func validateCmsAlertRuleV2MultiQueryReferences(queryV, conditionV interface{}) error {
	queryBlock := cmsAlertRuleV2FirstMap(queryV)
	conditionBlock := cmsAlertRuleV2FirstMap(conditionV)
	if queryBlock == nil || conditionBlock == nil {
		return nil
	}
	queryType, _ := queryBlock["type"].(string)
	conditionType, _ := conditionBlock["type"].(string)
	validPair := (queryType == "PROMETHEUS_MULTI_QUERY" && conditionType == "PROMETHEUS_MULTI_CONDITION") || (queryType == "UMODEL_METRICSET_MULTI_QUERY" && conditionType == "UMODEL_METRICSET_MULTI_CONDITION")
	if !validPair {
		return nil
	}
	names := make(map[string]bool)
	queries, _ := queryBlock["queries"].([]interface{})
	for _, rawQuery := range queries {
		if query, ok := rawQuery.(map[string]interface{}); ok {
			name, _ := query["name"].(string)
			names[name] = true
		}
	}
	triggers, _ := conditionBlock["triggers"].([]interface{})
	checkReference := func(path, name string) error {
		if name != "" && !names[name] {
			return fmt.Errorf("%s must reference an entry in query_config.queries by name", path)
		}
		return nil
	}
	for i, rawTrigger := range triggers {
		trigger, ok := rawTrigger.(map[string]interface{})
		if !ok {
			continue
		}
		expressionType, _ := trigger["expression_type"].(string)
		if expressionType == "SIMPLE" {
			queryName, _ := trigger["query_name"].(string)
			if err := checkReference(fmt.Sprintf("condition_config.triggers.%d.query_name", i), queryName); err != nil {
				return err
			}
		}
		if expressionType != "COMPOSITE" {
			continue
		}
		conditions, _ := trigger["conditions"].([]interface{})
		for j, rawCondition := range conditions {
			if condition, ok := rawCondition.(map[string]interface{}); ok {
				queryName, _ := condition["query_name"].(string)
				if err := checkReference(fmt.Sprintf("condition_config.triggers.%d.conditions.%d.query_name", i, j), queryName); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func validateCmsAlertRuleV2ResolvedConfig(d *schema.ResourceData, configured map[string]bool, requireEscalation bool) error {
	queryChanged := cmsAlertRuleV2ResolvedBlockNeedsValidation(d, "query_config")
	conditionChanged := cmsAlertRuleV2ResolvedBlockNeedsValidation(d, "condition_config") || cmsAlertRuleV2ResolvedDynamicBaselineBoundaryConfigured(d, configured)
	if queryChanged {
		if raw, ok := d.Get("query_config").([]interface{}); ok && len(raw) > 0 && raw[0] != nil {
			if m, ok := raw[0].(map[string]interface{}); ok {
				if err := validateCmsAlertRuleV2QueryConfig(m, configured); err != nil {
					return err
				}
			}
		}
	}
	if conditionChanged {
		if raw, ok := d.Get("condition_config").([]interface{}); ok && len(raw) > 0 && raw[0] != nil {
			if m, ok := raw[0].(map[string]interface{}); ok {
				if err := validateCmsAlertRuleV2ConditionConfig(m, configured, requireEscalation); err != nil {
					return err
				}
			}
		}
	}
	datasourceChanged := cmsAlertRuleV2ResolvedBlockNeedsValidation(d, "datasource_config")
	if datasourceChanged {
		if raw, ok := d.Get("datasource_config").([]interface{}); ok && len(raw) > 0 && raw[0] != nil {
			if m, ok := raw[0].(map[string]interface{}); ok {
				if err := validateCmsAlertRuleV2DatasourceConfig(m); err != nil {
					return err
				}
			}
		}
	}
	if err := validateCmsAlertRuleV2ObserveResourceConfig(d.Get("observe_resource_config"), d.Get("datasource_config"), d.Get("query_config"), configured, true); err != nil {
		return err
	}
	if !queryChanged && !conditionChanged {
		return nil
	}
	return validateCmsAlertRuleV2MultiQueryReferences(d.Get("query_config"), d.Get("condition_config"))
}

func cmsAlertRuleV2RcaDigitalEmployeeNameOmitted(d *schema.ResourceDiff) (bool, error) {
	parent, diagnostics := d.GetRawConfigAt(cty.GetAttrPath("rca_config"))
	if diagnostics.HasError() {
		return false, fmt.Errorf("error retrieving raw configuration for rca_config")
	}
	if !parent.IsKnown() || parent.IsNull() || parent.LengthInt() == 0 {
		return false, nil
	}
	block := parent.Index(cty.NumberIntVal(0))
	if !block.IsKnown() || block.IsNull() {
		return false, nil
	}
	value := block.GetAttr("digital_employee_name")
	return value.IsKnown() && value.IsNull(), nil
}

func customizeDiffCmsAlertRuleV2(d *schema.ResourceDiff) error {
	configured, err := cmsAlertRuleV2DiffConfigPresence(d)
	if err != nil {
		return err
	}
	preserveDigitalEmployeeName, err := cmsAlertRuleV2RcaDigitalEmployeeNameOmitted(d)
	if err != nil {
		return err
	}
	if preserveDigitalEmployeeName && d.NewValueKnown("rca_config") && d.NewValueKnown("rca_config.0.digital_employee_name") {
		oldValue, newValue := d.GetChange("rca_config")
		oldBlocks, oldOk := oldValue.([]interface{})
		newBlocks, newOk := newValue.([]interface{})
		if oldOk && newOk && len(oldBlocks) > 0 && oldBlocks[0] != nil && len(newBlocks) > 0 && newBlocks[0] != nil {
			oldBlock, oldBlockOk := oldBlocks[0].(map[string]interface{})
			newBlock, newBlockOk := newBlocks[0].(map[string]interface{})
			if oldBlockOk && newBlockOk && newBlock["digital_employee_name"] != oldBlock["digital_employee_name"] {
				updatedBlocks := append([]interface{}(nil), newBlocks...)
				updatedBlock := make(map[string]interface{}, len(newBlock)+1)
				for key, value := range newBlock {
					updatedBlock[key] = value
				}
				updatedBlock["digital_employee_name"] = oldBlock["digital_employee_name"]
				updatedBlocks[0] = updatedBlock
				if err := d.SetNew("rca_config", updatedBlocks); err != nil {
					return err
				}
			}
		}
	}
	if configured["rca_config.digital_employee_name"] && d.NewValueKnown("rca_config.0.enable_rca") && d.NewValueKnown("rca_config.0.digital_employee_name") {
		if blocks, ok := d.Get("rca_config").([]interface{}); ok && len(blocks) > 0 && blocks[0] != nil {
			if block, ok := blocks[0].(map[string]interface{}); ok && block["enable_rca"] == true && block["digital_employee_name"] == "" {
				return fmt.Errorf("rca_config.digital_employee_name must be non-empty when rca_config.enable_rca is true")
			}
		}
	}
	if err := validateCmsAlertRuleV2KnownQueryConfig(d); err != nil {
		return err
	}
	if err := validateCmsAlertRuleV2KnownConditionConfig(d); err != nil {
		return err
	}
	if err := validateCmsAlertRuleV2KnownDatasourceConfig(d); err != nil {
		return err
	}
	blockKnown := func(key string) (bool, error) {
		value, diagnostics := d.GetRawConfigAt(cty.GetAttrPath(key))
		if diagnostics.HasError() {
			return false, fmt.Errorf("error retrieving raw configuration for %s", key)
		}
		return value.IsWhollyKnown(), nil
	}
	if known, err := blockKnown("query_config"); err != nil {
		return err
	} else if known && !cmsAlertRuleV2UnchangedReadConfig(d, "query_config") {
		if raw, ok := d.Get("query_config").([]interface{}); ok && len(raw) > 0 && raw[0] != nil {
			if m, ok := raw[0].(map[string]interface{}); ok {
				if err := validateCmsAlertRuleV2QueryConfig(m, configured); err != nil {
					return err
				}
			}
		}
	}
	if known, err := blockKnown("condition_config"); err != nil {
		return err
	} else if known && !cmsAlertRuleV2UnchangedReadConfig(d, "condition_config") {
		if raw, ok := d.Get("condition_config").([]interface{}); ok && len(raw) > 0 && raw[0] != nil {
			if m, ok := raw[0].(map[string]interface{}); ok {
				if err := validateCmsAlertRuleV2ConditionConfig(m, configured, false); err != nil {
					return err
				}
			}
		}
	}
	if known, err := blockKnown("datasource_config"); err != nil {
		return err
	} else if known && !cmsAlertRuleV2UnchangedReadConfig(d, "datasource_config") {
		if raw, ok := d.Get("datasource_config").([]interface{}); ok && len(raw) > 0 && raw[0] != nil {
			if m, ok := raw[0].(map[string]interface{}); ok {
				if err := validateCmsAlertRuleV2DatasourceConfig(m); err != nil {
					return err
				}
			}
		}
	}
	if known, err := blockKnown("observe_resource_config"); err != nil {
		return err
	} else if known {
		datasourceKnown, err := blockKnown("datasource_config")
		if err != nil {
			return err
		}
		queryKnown, err := blockKnown("query_config")
		if err != nil {
			return err
		}
		if err := validateCmsAlertRuleV2ObserveResourceConfig(d.Get("observe_resource_config"), d.Get("datasource_config"), d.Get("query_config"), configured, datasourceKnown && queryKnown); err != nil {
			return err
		}
	}
	queryKnown, err := blockKnown("query_config")
	if err != nil {
		return err
	}
	conditionKnown, err := blockKnown("condition_config")
	if err != nil {
		return err
	}
	if queryKnown && conditionKnown {
		return validateCmsAlertRuleV2MultiQueryReferences(d.Get("query_config"), d.Get("condition_config"))
	}
	return nil
}

func expandCmsAlertRuleV2DatasourceConfig(v interface{}) map[string]interface{} {
	datasourceConfig := make(map[string]interface{})
	raw, ok := v.([]interface{})
	if !ok || len(raw) == 0 || raw[0] == nil {
		return datasourceConfig
	}
	m, ok := raw[0].(map[string]interface{})
	if !ok {
		return datasourceConfig
	}
	for tfKey, apiKey := range map[string]string{"type": "type", "instance_id": "instanceId", "product_category": "productCategory", "project": "project", "region_id": "regionId"} {
		if s, ok := m[tfKey].(string); ok && s != "" {
			datasourceConfig[apiKey] = s
		}
	}
	if l, ok := m["stores"].([]interface{}); ok && len(l) > 0 {
		datasourceConfig["stores"] = expandCmsAlertRuleV2ObjectList(l,
			map[string]string{"store": "store", "store_type": "storeType"}, nil, nil, nil)
	}
	return datasourceConfig
}

func expandCmsAlertRuleV2ObserveResourceConfig(v interface{}, configured map[string]bool) map[string]interface{} {
	observeResourceConfig := make(map[string]interface{})
	raw, ok := v.([]interface{})
	if !ok || len(raw) == 0 || raw[0] == nil {
		return observeResourceConfig
	}
	m, ok := raw[0].(map[string]interface{})
	if !ok {
		return observeResourceConfig
	}
	for tfKey, apiKey := range map[string]string{"entity_domain": "entityDomain", "entity_type": "entityType", "relation_type": "relationType", "namespace": "namespace", "product_category": "productCategory"} {
		if s, ok := m[tfKey].(string); ok && s != "" {
			observeResourceConfig[apiKey] = s
		}
	}
	if l, ok := m["resources"].([]interface{}); ok && (len(l) > 0 || configured["observe_resource_config.resources"]) {
		observeResourceConfig["resources"] = l
	}
	return observeResourceConfig
}

func expandCmsAlertRuleV2RcaConfig(v interface{}, configured map[string]bool) map[string]interface{} {
	rcaConfig := make(map[string]interface{})
	raw, ok := v.([]interface{})
	if !ok || len(raw) == 0 || raw[0] == nil {
		return rcaConfig
	}
	m, ok := raw[0].(map[string]interface{})
	if !ok {
		return rcaConfig
	}
	if b, ok := m["enable_rca"].(bool); ok && (b || configured["rca_config.enable_rca"]) {
		rcaConfig["enableRca"] = b
	}
	if s, ok := m["digital_employee_name"].(string); ok && (s != "" || configured["rca_config.digital_employee_name"]) {
		rcaConfig["digitalEmployeeName"] = s
	}
	return rcaConfig
}

func expandCmsAlertRuleV2QueryConfig(v interface{}, configured map[string]bool) map[string]interface{} {
	queryConfig := make(map[string]interface{})
	raw, ok := v.([]interface{})
	if !ok || len(raw) == 0 || raw[0] == nil {
		return queryConfig
	}
	m, ok := raw[0].(map[string]interface{})
	if !ok {
		return queryConfig
	}
	queryType, _ := m["type"].(string)
	if queryType != "" {
		queryConfig["type"] = queryType
	}
	for tfKey, apiKey := range map[string]string{"expr": "expr", "metric_set": "metricSet", "metric": "metric", "entity_domain": "entityDomain", "entity_type": "entityType", "namespace": "namespace", "relation_type": "relationType", "group_id": "groupId", "log_set": "logSet", "aggregate": "aggregate", "group_type": "groupType"} {
		if s, ok := m[tfKey].(string); ok && s != "" && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2QueryWriteFields, tfKey, queryType) {
			queryConfig[apiKey] = s
		}
	}
	if queryType == "PROMETHEUS_SINGLE_QUERY" || queryType == "PROMETHEUS_MULTI_QUERY" {
		if b, ok := m["enable_data_complete_check"].(bool); ok && (b || configured["query_config.enable_data_complete_check"]) {
			queryConfig["enableDataCompleteCheck"] = b
		}
	}
	if l, ok := m["group_field_list"].([]interface{}); ok && (len(l) > 0 || configured["query_config.group_field_list"]) && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2QueryWriteFields, "group_field_list", queryType) {
		queryConfig["groupFieldList"] = l
	}
	for tfKey, apiKey := range map[string]string{"window_secs": "windowSecs", "offset_secs": "offsetSecs"} {
		if n, ok := m[tfKey].(int); ok && (n != 0 || configured["query_config."+tfKey]) && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2QueryWriteFields, tfKey, queryType) {
			queryConfig[apiKey] = n
		}
	}
	if l, ok := m["queries"].([]interface{}); ok && len(l) > 0 && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2QueryWriteFields, "queries", queryType) {
		queries := make([]interface{}, 0, len(l))
		for i, item := range l {
			query, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			queryMap := make(map[string]interface{})
			switch queryType {
			case "PROMETHEUS_MULTI_QUERY", "UMODEL_METRICSET_MULTI_QUERY":
				if name, ok := query["name"].(string); ok && name != "" {
					queryMap["name"] = name
				}
				if queryType == "PROMETHEUS_MULTI_QUERY" {
					if expr, ok := query["expr"].(string); ok && expr != "" {
						queryMap["expr"] = expr
					}
				} else {
					for tfKey, apiKey := range map[string]string{"metric_set": "metricSet", "metric": "metric"} {
						if value, ok := query[tfKey].(string); ok && value != "" {
							queryMap[apiKey] = value
						}
					}
					if labelFilters, ok := query["label_filters"].([]interface{}); ok && len(labelFilters) > 0 {
						queryMap["labelFilters"] = expandCmsAlertRuleV2ObjectList(labelFilters,
							map[string]string{"name": "name", "operator": "operator", "value": "value"}, nil, nil, nil)
					}
				}
			case "SLS_MULTI_QUERY":
				for tfKey, apiKey := range map[string]string{"expr": "expr", "time_unit": "timeUnit"} {
					if value, ok := query[tfKey].(string); ok && value != "" {
						queryMap[apiKey] = value
					}
				}
				for _, key := range []string{"start", "end", "window"} {
					if n, ok := query[key].(int); ok && (n != 0 || configured[fmt.Sprintf("query_config.queries.%d.%s", i, key)]) {
						queryMap[key] = n
					}
				}
			}
			queries = append(queries, queryMap)
		}
		queryConfig["queries"] = queries
	}
	if l, ok := m["joinings"].([]interface{}); ok && len(l) > 0 && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2QueryWriteFields, "joinings", queryType) {
		joinings := make([]interface{}, 0, len(l))
		for _, item := range l {
			joining, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			out := make(map[string]interface{})
			if s, ok := joining["type"].(string); ok && s != "" {
				out["type"] = s
			}
			if conditions, ok := joining["conditions"].([]interface{}); ok && len(conditions) > 0 {
				out["conditions"] = expandCmsAlertRuleV2ObjectList(conditions,
					map[string]string{"lhs_field": "lhsField", "rhs_field": "rhsField", "operator": "operator"}, nil, nil, nil)
			}
			if len(out) > 0 {
				joinings = append(joinings, out)
			}
		}
		queryConfig["joinings"] = joinings
	}
	if l, ok := m["service_id_list"].([]interface{}); ok && len(l) > 0 && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2QueryWriteFields, "service_id_list", queryType) {
		queryConfig["serviceIdList"] = l
	}
	if l, ok := m["dimensions"].([]interface{}); ok && len(l) > 0 && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2QueryWriteFields, "dimensions", queryType) {
		queryConfig["dimensions"] = l
	}
	if l, ok := m["entity_filters"].([]interface{}); ok && len(l) > 0 && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2QueryWriteFields, "entity_filters", queryType) {
		queryConfig["entityFilters"] = expandCmsAlertRuleV2ObjectList(l,
			map[string]string{"field": "field", "operator": "operator", "value": "value"}, nil, nil, nil)
	}
	if l, ok := m["label_filters"].([]interface{}); ok && len(l) > 0 && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2QueryWriteFields, "label_filters", queryType) {
		queryConfig["labelFilters"] = expandCmsAlertRuleV2ObjectList(l,
			map[string]string{"name": "name", "operator": "operator", "value": "value"}, nil, nil, nil)
	}
	if l, ok := m["entity_fields"].([]interface{}); ok && len(l) > 0 && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2QueryWriteFields, "entity_fields", queryType) {
		queryConfig["entityFields"] = expandCmsAlertRuleV2ObjectList(l,
			map[string]string{"field": "field", "value": "value"}, nil, nil, nil)
	}
	if l, ok := m["filter_list"].([]interface{}); ok && len(l) > 0 && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2QueryWriteFields, "filter_list", queryType) {
		queryConfig["filterList"] = expandCmsAlertRuleV2ObjectList(l,
			map[string]string{"key": "key", "type": "type", "value": "value"}, nil, nil, nil)
	}
	if l, ok := m["measure_list"].([]interface{}); ok && len(l) > 0 && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2QueryWriteFields, "measure_list", queryType) {
		queryConfig["measureList"] = expandCmsAlertRuleV2ObjectList(l,
			map[string]string{"measure_code": "measureCode"},
			map[string]string{"window_secs": "windowSecs"}, nil,
			map[string]string{"group_by": "groupBy"})
	}
	return queryConfig
}

func expandCmsAlertRuleV2ConditionConfig(v interface{}, configured map[string]bool) map[string]interface{} {
	conditionConfig := make(map[string]interface{})
	raw, ok := v.([]interface{})
	if !ok || len(raw) == 0 || raw[0] == nil {
		return conditionConfig
	}
	m, ok := raw[0].(map[string]interface{})
	if !ok {
		return conditionConfig
	}
	conditionType, _ := m["type"].(string)
	if conditionType != "" {
		conditionConfig["type"] = conditionType
	}
	noDataPolicy, _ := m["no_data_policy"].(string)
	for tfKey, apiKey := range map[string]string{"severity": "severity", "operator": "operator", "aggregate": "aggregate", "relation": "relation", "yoy_time_unit": "yoyTimeUnit", "match_operator": "matchOperator", "match_field": "matchField", "match_value": "matchValue", "count_operator": "countOperator", "sensitivity": "sensitivity", "baseline_period": "baselinePeriod"} {
		if s, ok := m[tfKey].(string); ok && s != "" && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2ConditionWriteFields, tfKey, conditionType) {
			conditionConfig[apiKey] = s
		}
	}
	escalationType, escalationConfigured, _ := cmsAlertRuleV2EscalationWriteType(m, configured)
	if escalationConfigured && conditionType == "CLOUD_MONITORING_CONDITION" {
		conditionConfig["escalationType"] = escalationType
	}
	if n, ok := m["duration_secs"].(int); ok && n != 0 && conditionType != "PROMETHEUS_MULTI_CONDITION" && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2ConditionWriteFields, "duration_secs", conditionType) {
		conditionConfig["durationSecs"] = n
	}
	if n, ok := m["yoy_time_value"].(int); ok && n != 0 && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2ConditionWriteFields, "yoy_time_value", conditionType) {
		conditionConfig["yoyTimeValue"] = n
	}
	for tfKey, apiKey := range map[string]string{"count_threshold": "countThreshold", "alert_count": "alertCount"} {
		if n, ok := m[tfKey].(int); ok && (n != 0 || configured["condition_config."+tfKey]) && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2ConditionWriteFields, tfKey, conditionType) {
			conditionConfig[apiKey] = n
		}
	}
	for tfKey, apiKey := range map[string]string{"threshold": "threshold", "min": "min", "max": "max", "abs_deviation": "absDeviation"} {
		if n, ok := m[tfKey].(float64); ok && (n != 0 || configured["condition_config."+tfKey]) && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2ConditionWriteFields, tfKey, conditionType) {
			conditionConfig[apiKey] = n
		}
	}
	if b, ok := m["enable_severity_suppression"].(bool); ok && (b || configured["condition_config.enable_severity_suppression"]) && (conditionType == "UMODEL_METRICSET_MULTI_CONDITION" || conditionType == "PROMETHEUS_MULTI_CONDITION") {
		conditionConfig["enableSeveritySuppression"] = b
	}
	if n, ok := m["no_data_append_value"].(float64); ok && (n != 0 || configured["condition_config.no_data_append_value"]) && (conditionType == "APM_SIMPLE_CONDITION" || conditionType == "APM_COMPOSITE_CONDITION") {
		conditionConfig["noDataAppendValue"] = n
	}
	if s, ok := m["no_data_policy"].(string); ok && s != "" && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2ConditionWriteFields, "no_data_policy", conditionType) {
		conditionConfig["noDataPolicy"] = s
	}
	if s, ok := m["no_data_alert_severity"].(string); configured["condition_config.no_data_alert_severity"] && ok && s != "" && noDataPolicy == "NO_DATA_TO_ALERT" && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2ConditionWriteFields, "no_data_alert_severity", conditionType) {
		conditionConfig["noDataAlertSeverity"] = s
	}
	if s, ok := m["no_data_alert_level"].(string); ok && s != "" && conditionType == "SLS_MULTI_CONDITION" {
		conditionConfig["noDataAlertLevel"] = s
	}
	if l, ok := m["triggers"].([]interface{}); ok && len(l) > 0 && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2ConditionWriteFields, "triggers", conditionType) {
		triggers := make([]interface{}, 0, len(l))
		for i, item := range l {
			trigger, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			triggerMap := make(map[string]interface{})
			if severity, ok := trigger["severity"].(string); ok && severity != "" {
				triggerMap["severity"] = severity
			}
			if n, ok := trigger["duration_secs"].(int); ok && (n != 0 || configured[fmt.Sprintf("condition_config.triggers.%d.duration_secs", i)]) {
				triggerMap["durationSecs"] = n
			}
			if conditionType == "SLS_MULTI_CONDITION" {
				for tfKey, apiKey := range map[string]string{"operator": "operator", "condition": "condition", "count_condition": "countCondition"} {
					if value, ok := trigger[tfKey].(string); ok && value != "" {
						triggerMap[apiKey] = value
					}
				}
			} else {
				expressionType, _ := trigger["expression_type"].(string)
				if expressionType != "" {
					triggerMap["expressionType"] = expressionType
				}
				if expressionType == "SIMPLE" {
					for tfKey, apiKey := range map[string]string{"query_name": "queryName", "operator": "operator"} {
						if value, ok := trigger[tfKey].(string); ok && value != "" {
							triggerMap[apiKey] = value
						}
					}
					operator, _ := trigger["operator"].(string)
					for _, key := range []string{"threshold", "min", "max"} {
						switch key {
						case "threshold":
							if operator == "IN_RANGE" || operator == "OUT_OF_RANGE" || operator == "PRESENT" || operator == "NOT_PRESENT" || operator == "ABOVE_UPPER" || operator == "BELOW_LOWER" || operator == "OUT_OF_BAND" {
								continue
							}
						case "min", "max":
							if operator != "IN_RANGE" && operator != "OUT_OF_RANGE" {
								continue
							}
						}
						if n, ok := trigger[key].(float64); ok && (n != 0 || configured[fmt.Sprintf("condition_config.triggers.%d.%s", i, key)]) {
							triggerMap[key] = n
						}
					}
				}
				if expressionType == "COMPOSITE" {
					if logicOperator, ok := trigger["logic_operator"].(string); ok && logicOperator != "" {
						triggerMap["logicOperator"] = logicOperator
					}
					rawConditions, _ := trigger["conditions"].([]interface{})
					conditions := make([]interface{}, 0, len(rawConditions))
					for j, rawCondition := range rawConditions {
						condition, ok := rawCondition.(map[string]interface{})
						if !ok {
							continue
						}
						conditionMap := make(map[string]interface{})
						operator, _ := condition["operator"].(string)
						for tfKey, apiKey := range map[string]string{"query_name": "queryName", "operator": "operator"} {
							if value, ok := condition[tfKey].(string); ok && value != "" {
								conditionMap[apiKey] = value
							}
						}
						if operator == "ABOVE_UPPER" || operator == "BELOW_LOWER" || operator == "OUT_OF_BAND" {
							for tfKey, apiKey := range map[string]string{"sensitivity": "sensitivity", "baseline_period": "baselinePeriod"} {
								if value, ok := condition[tfKey].(string); ok && value != "" {
									conditionMap[apiKey] = value
								}
							}
						}
						for tfKey, apiKey := range map[string]string{"threshold": "threshold", "min": "min", "max": "max", "abs_deviation": "absDeviation"} {
							switch tfKey {
							case "threshold":
								if operator == "IN_RANGE" || operator == "OUT_OF_RANGE" || operator == "PRESENT" || operator == "NOT_PRESENT" || operator == "ABOVE_UPPER" || operator == "BELOW_LOWER" || operator == "OUT_OF_BAND" {
									continue
								}
							case "min", "max":
								if operator != "IN_RANGE" && operator != "OUT_OF_RANGE" {
									continue
								}
							case "abs_deviation":
								if operator != "ABOVE_UPPER" && operator != "BELOW_LOWER" && operator != "OUT_OF_BAND" {
									continue
								}
							}
							if n, ok := condition[tfKey].(float64); ok && (n != 0 || configured[fmt.Sprintf("condition_config.triggers.%d.conditions.%d.%s", i, j, tfKey)]) {
								conditionMap[apiKey] = n
							}
						}
						conditions = append(conditions, conditionMap)
					}
					triggerMap["conditions"] = conditions
				}
			}
			triggers = append(triggers, triggerMap)
		}
		conditionConfig["triggers"] = triggers
	}
	if l, ok := m["threshold_list"].([]interface{}); ok && len(l) > 0 && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2ConditionWriteFields, "threshold_list", conditionType) {
		conditionConfig["thresholdList"] = expandCmsAlertRuleV2ObjectList(l,
			map[string]string{"severity": "severity"}, nil,
			map[string]string{"threshold": "threshold"}, nil)
	}
	if l, ok := m["compare_list"].([]interface{}); ok && len(l) > 0 && cmsAlertRuleV2WriteFieldAllowed(cmsAlertRuleV2ConditionWriteFields, "compare_list", conditionType) {
		conditionConfig["compareList"] = expandCmsAlertRuleV2ObjectList(l,
			map[string]string{"aggregate": "aggregate", "operator": "operator", "yoy_time_unit": "yoyTimeUnit"},
			map[string]string{"yoy_time_value": "yoyTimeValue"},
			map[string]string{"threshold": "threshold"}, nil)
	}
	if l, ok := m["simple_escalation"].([]interface{}); conditionType == "CLOUD_MONITORING_CONDITION" && escalationConfigured && escalationType == "SIMPLE" && ok && len(l) > 0 && l[0] != nil {
		if sm, ok := l[0].(map[string]interface{}); ok {
			simpleEscalation := make(map[string]interface{})
			if s, ok := sm["metric_name"].(string); ok && s != "" {
				simpleEscalation["metricName"] = s
			}
			if n, ok := sm["period"].(int); ok && n != 0 {
				simpleEscalation["period"] = n
			}
			if el, ok := sm["escalations"].([]interface{}); ok && len(el) > 0 {
				simpleEscalation["escalations"] = expandCmsAlertRuleV2ObjectList(el,
					map[string]string{"comparison_operator": "comparisonOperator", "statistics": "statistics", "threshold": "threshold", "severity": "severity", "pre_condition": "preCondition"},
					map[string]string{"times": "times"}, nil, nil)
			}
			if len(simpleEscalation) > 0 {
				conditionConfig["simpleEscalation"] = simpleEscalation
			}
		}
	}
	if l, ok := m["composite_escalation"].([]interface{}); conditionType == "CLOUD_MONITORING_CONDITION" && escalationConfigured && escalationType == "COMPOSITE" && ok && len(l) > 0 && l[0] != nil {
		if cm, ok := l[0].(map[string]interface{}); ok {
			compositeEscalation := make(map[string]interface{})
			for tfKey, apiKey := range map[string]string{"relation": "relation", "severity": "severity"} {
				if s, ok := cm[tfKey].(string); ok && s != "" {
					compositeEscalation[apiKey] = s
				}
			}
			if n, ok := cm["times"].(int); ok && n != 0 {
				compositeEscalation["times"] = n
			}
			if el, ok := cm["escalations"].([]interface{}); ok && len(el) > 0 {
				compositeEscalation["escalations"] = expandCmsAlertRuleV2ObjectList(el,
					map[string]string{"comparison_operator": "comparisonOperator", "metric_name": "metricName", "statistics": "statistics", "threshold": "threshold", "pre_condition": "preCondition"},
					map[string]string{"period": "period"}, nil, nil)
			}
			if len(compositeEscalation) > 0 {
				conditionConfig["compositeEscalation"] = compositeEscalation
			}
		}
	}
	return conditionConfig
}
