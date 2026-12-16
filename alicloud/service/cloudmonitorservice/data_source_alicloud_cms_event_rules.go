package cloudmonitorservice

import (
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func dataSourceAlicloudCmsEventRules() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlicloudCmsEventRulesRead,
		Schema: map[string]*schema.Schema{
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
			},
			"name_prefix": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"name_regex": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringIsValidRegExp,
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
				ValidateFunc: validation.StringInSlice([]string{"DISABLED", "ENABLED"}, false),
			},
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"names": {
				Type:     schema.TypeList,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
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
						"event_rule_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"description": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"event_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"group_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"silence_time": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"event_pattern": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"event_type_list": {
										Type:     schema.TypeList,
										Computed: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
									"level_list": {
										Type:     schema.TypeList,
										Computed: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
									"name_list": {
										Type:     schema.TypeList,
										Computed: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
									"product": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"sql_filter": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"keyword_filter": {
										Type:     schema.TypeSet,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"key_words": {
													Type:     schema.TypeList,
													Computed: true,
													Elem:     &schema.Schema{Type: schema.TypeString},
												},
												"relation": {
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
	}
}

func dataSourceAlicloudCmsEventRulesRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)

	action := "DescribeEventRuleList"
	request := make(map[string]interface{})
	helper.SetPagingRequest(d, request, helper.PageSizeLarge)
	if v, ok := d.GetOk("name_prefix"); ok {
		request["NamePrefix"] = v
	}
	var objects []map[string]interface{}
	var eventRuleNameRegex *regexp.Regexp
	if v, ok := d.GetOk("name_regex"); ok {
		r, err := regexp.Compile(v.(string))
		if err != nil {
			return errs.WrapError(err)
		}
		eventRuleNameRegex = r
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
	status, statusOk := d.GetOk("status")
	var response map[string]interface{}
	var err error
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("Cms", "2019-01-01", action, nil, request, false)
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
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_cms_event_rules", action, errs.AlibabaCloudSdkGoERROR)
		}
		resp, err := jsonpath.Get("$.EventRules.EventRule", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.EventRules.EventRule", response)
		}
		result, ok := resp.([]interface{})
		if !ok && resp != nil {
			return errs.WrapError(fmt.Errorf("DescribeEventRuleList response $.EventRules.EventRule has unexpected type %T", resp))
		}
		for idx, v := range result {
			item, ok := v.(map[string]interface{})
			if !ok {
				return errs.WrapError(fmt.Errorf("DescribeEventRuleList response $.EventRules.EventRule[%d] has unexpected type %T", idx, v))
			}
			if eventRuleNameRegex != nil && !eventRuleNameRegex.MatchString(fmt.Sprint(item["Name"])) {
				continue
			}
			if len(idsMap) > 0 {
				if _, ok := idsMap[fmt.Sprint(item["Name"])]; !ok {
					continue
				}
			}
			if statusOk && status.(string) != "" {
				if state, _ := item["State"].(string); state != status.(string) {
					continue
				}
			}
			objects = append(objects, item)
		}
		if len(result) < request["PageSize"].(int) {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}
	ids := make([]string, 0)
	names := make([]interface{}, 0)
	s := make([]map[string]interface{}, 0)
	for idx, object := range objects {
		silenceTime, _ := strconv.Atoi(fmt.Sprint(object["SilenceTime"]))
		mapping := map[string]interface{}{
			"id":              fmt.Sprint(object["Name"]),
			"event_rule_name": fmt.Sprint(object["Name"]),
			"description":     object["Description"],
			"event_type":      object["EventType"],
			"group_id":        object["GroupId"],
			"silence_time":    silenceTime,
			"status":          object["State"],
		}
		if v, ok := object["EventPattern"]; ok && v != nil {
			ruleContext := fmt.Sprintf("event rule %q (index %d)", fmt.Sprint(object["Name"]), idx)
			eventPatternMap, err := parseCmsEventRulesEventPattern(v)
			if err != nil {
				return errs.WrapError(fmt.Errorf("DescribeEventRuleList response %s: %w", ruleContext, err))
			}
			if keywordFilter, ok := object["KeywordFilter"]; ok && keywordFilter != nil {
				keywordFilterMaps, err := parseCmsEventRulesKeywordFilter(keywordFilter)
				if err != nil {
					return errs.WrapError(fmt.Errorf("DescribeEventRuleList response %s: %w", ruleContext, err))
				}
				if keywordFilterMaps != nil {
					eventPatternMap["keyword_filter"] = keywordFilterMaps
				}
			}
			eventPatternMaps := []map[string]interface{}{eventPatternMap}
			mapping["event_pattern"] = eventPatternMaps
		}
		ids = append(ids, fmt.Sprint(mapping["id"]))
		names = append(names, object["Name"])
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

// parseCmsEventRulesEventPattern converts one DescribeEventRuleList EventPattern
// payload into the data source mapping. The optional list wrappers may be
// missing, null or empty; a present field with an unexpected type is reported
// instead of panicking or being silently dropped.
func parseCmsEventRulesEventPattern(raw interface{}) (map[string]interface{}, error) {
	eventPattern, ok := raw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("DescribeEventRuleList response EventPattern has unexpected type %T", raw)
	}
	eventPatternMap := make(map[string]interface{})
	for _, field := range []struct {
		apiKey    string
		schemaKey string
	}{
		{apiKey: "EventTypeList", schemaKey: "event_type_list"},
		{apiKey: "LevelList", schemaKey: "level_list"},
		{apiKey: "NameList", schemaKey: "name_list"},
	} {
		values, err := parseCmsEventRulesPatternList(eventPattern, field.apiKey)
		if err != nil {
			return nil, err
		}
		eventPatternMap[field.schemaKey] = values
	}
	eventPatternMap["product"] = eventPattern["Product"]
	eventPatternMap["sql_filter"] = eventPattern["SQLFilter"]
	if keywordFilter, ok := eventPattern["KeywordFilter"]; ok && keywordFilter != nil {
		keywordFilterMaps, err := parseCmsEventRulesKeywordFilter(keywordFilter)
		if err != nil {
			return nil, err
		}
		if keywordFilterMaps != nil {
			eventPatternMap["keyword_filter"] = keywordFilterMaps
		}
	}
	return eventPatternMap, nil
}

func parseCmsEventRulesPatternList(eventPattern map[string]interface{}, key string) ([]interface{}, error) {
	raw, ok := eventPattern[key]
	if !ok || raw == nil {
		return []interface{}{}, nil
	}
	wrapper, ok := raw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("DescribeEventRuleList response EventPattern.%s has unexpected type %T", key, raw)
	}
	inner, ok := wrapper[key]
	if !ok || inner == nil {
		return []interface{}{}, nil
	}
	values, ok := inner.([]interface{})
	if !ok {
		return nil, fmt.Errorf("DescribeEventRuleList response EventPattern.%s.%s has unexpected type %T", key, key, inner)
	}
	for idx, value := range values {
		if _, ok := value.(string); !ok {
			return nil, fmt.Errorf("DescribeEventRuleList response EventPattern.%s.%s[%d] has unexpected type %T", key, key, idx, value)
		}
	}
	return values, nil
}

func parseCmsEventRulesKeywordFilter(raw interface{}) ([]map[string]interface{}, error) {
	keywordFilterObject, ok := raw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("DescribeEventRuleList response KeywordFilter has unexpected type %T", raw)
	}
	keyWords := []interface{}{}
	hasContent := false
	if keywords, ok := keywordFilterObject["Keywords"]; ok && keywords != nil {
		values, err := parseCmsEventRulesKeywordList(keywords)
		if err != nil {
			return nil, err
		}
		keyWords = values
		if len(keyWords) > 0 {
			hasContent = true
		}
	}
	relation := ""
	if value, ok := keywordFilterObject["Relation"]; ok && value != nil {
		stringValue, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("DescribeEventRuleList response KeywordFilter.Relation has unexpected type %T", value)
		}
		relation = stringValue
	}
	if !hasContent {
		return nil, nil
	}
	keywordFilterMap := map[string]interface{}{
		"key_words": keyWords,
		"relation":  relation,
	}
	return []map[string]interface{}{keywordFilterMap}, nil
}

// parseCmsEventRulesKeywordList accepts both the documented {"Keywords": [...]}
// wrapper and a bare string list, reporting other shapes instead of letting the
// later d.Set call fail without field context.
func parseCmsEventRulesKeywordList(raw interface{}) ([]interface{}, error) {
	if wrapper, ok := raw.(map[string]interface{}); ok {
		inner, ok := wrapper["Keywords"]
		if !ok || inner == nil {
			return []interface{}{}, nil
		}
		raw = inner
	}
	values, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("DescribeEventRuleList response KeywordFilter.Keywords has unexpected type %T", raw)
	}
	for idx, value := range values {
		if _, ok := value.(string); !ok {
			return nil, fmt.Errorf("DescribeEventRuleList response KeywordFilter.Keywords[%d] has unexpected type %T", idx, value)
		}
	}
	return values, nil
}
