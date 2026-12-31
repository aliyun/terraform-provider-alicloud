// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package cloudmonitorservice_test

import (
	"bytes"
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/sdkv2"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/arms"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudmonitorservice"
	slssvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/sls"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/go-cty/cty/convert"
	"github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Test Cms AlertRuleV2. >>> Resource test cases, automatically generated.
// Case resource_AlertRuleV2_UMODEL_test 12929
func TestAccAliCloudCmsAlertRuleV2_basic12929(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12929)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12929)
	initialRelation := ""
	updatedConfig := map[string]interface{}{
		"content_template": "umodel test alert updated on $${metric}",
		"schedule_config": []map[string]interface{}{
			{
				"type":          "FIXED",
				"interval_secs": "120",
			},
		},
		"action_integration_config": []map[string]interface{}{
			{
				"actions": []string{
					"${var.cms_alert_action_id}"},
				"enabled": "true",
			},
		},
		"arms_integration_config": []map[string]interface{}{
			{
				"enabled": "true",
			},
		},
		"query_config": []map[string]interface{}{
			{
				"entity_type":   "apm.service",
				"type":          "UMODEL_METRICSET_QUERY",
				"entity_domain": "apm",
				"metric":        "request_count",
				"label_filters": []map[string]interface{}{
					{
						"operator": "=",
						"value":    "api-gateway",
						"name":     "app",
					},
					{
						"operator": "=",
						"value":    "staging",
						"name":     "env",
					},
					{
						"operator": "=",
						"value":    "cn-hangzhou",
						"name":     "region",
					},
				},
				"metric_set":  "apm.metric.apm.service",
				"window_secs": "60",
				"aggregate":   "AVG",
			},
		},
		"display_name": "regression-umodel-10-updated",
		"enabled":      "false",
		"condition_config": []map[string]interface{}{
			{
				"operator":      "GT",
				"type":          "UMODEL_METRICSET_CONDITION",
				"severity":      "CRITICAL",
				"duration_secs": "120",
				"threshold":     "95",
			},
		},
	}
	displayOnlyConfig := make(map[string]interface{}, len(updatedConfig))
	for key, value := range updatedConfig {
		displayOnlyConfig[key] = value
	}
	displayOnlyConfig["display_name"] = "regression-umodel-10-display-only"
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationActionTargets(t, 1),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content_template": "umodel test alert on $${metric}",
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "UMODEL",
						},
					},
					"action_integration_config": []map[string]interface{}{
						{
							"enabled": "false",
						},
					},
					"arms_integration_config": []map[string]interface{}{
						{
							"enabled": "false",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"label_filters": []map[string]interface{}{
								{
									"operator": "=",
									"value":    "web-server",
									"name":     "app",
								},
								{
									"operator": "=",
									"value":    "production",
									"name":     "env",
								},
							},
							"metric_set":  "apm.metric.apm.service",
							"window_secs": "60",
							"aggregate":   "AVG",
						},
					},
					"display_name": "regression-umodel-10",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GT",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
							"threshold":     "90",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"content_template": acctest.CHECKSET,
						"display_name":     "regression-umodel-10",
						"enabled":          "true",
						"workspace":        name,
					}),
					resource.TestCheckResourceAttrWith(resourceId, "observe_resource_config.0.relation_type", func(value string) error {
						initialRelation = value
						return nil
					}),
				),
			},
			{
				Config: testAccConfig(updatedConfig),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"content_template": acctest.CHECKSET,
						"display_name":     "regression-umodel-10-updated",
						"enabled":          "false",
					}),
				),
			},
			{
				Config: testAccConfig(displayOnlyConfig),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-umodel-10-display-only",
					}),
					resource.TestCheckResourceAttrWith(resourceId, "observe_resource_config.0.relation_type", func(value string) error {
						if initialRelation == "" {
							return fmt.Errorf("CREATE observe relation was not captured")
						}
						if value != initialRelation {
							return fmt.Errorf("display-only UPDATE changed observe relation from %q to %q", initialRelation, value)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config:    testAccConfig(displayOnlyConfig),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12929 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

const testAccCmsAlertRuleV2CmsEndpoint = "metrics.cn-shanghai.aliyuncs.com"

func testAccCmsAlertRuleV2Region() string {
	return "cn-shanghai"
}

func testAccCmsAlertRuleV2ProviderConfig() map[string]interface{} {
	return map[string]interface{}{
		"region": testAccCmsAlertRuleV2Region(),
		"endpoints": []interface{}{map[string]interface{}{
			"cms": testAccCmsAlertRuleV2CmsEndpoint,
		}},
	}
}

func testAccCmsAlertRuleV2CommonDependencies() string {
	return `
provider "alicloud" {
  region = "` + testAccCmsAlertRuleV2Region() + `"
  endpoints {
    cms = "` + testAccCmsAlertRuleV2CmsEndpoint + `"
  }
}

resource "alicloud_log_project" "workspace" {
  name = "${var.name}-ws"
}

resource "alicloud_cms_workspace" "default" {
  workspace_name = var.name
  sls_project    = alicloud_log_project.workspace.name
}

variable "cms_apm_workspace" {
  default = ""
}

variable "cms_apm_service_id" {
  default = ""
}

variable "cms_apm_service_id_b" {
  default = ""
}

variable "cms_apm_service_id_c" {
  default = ""
}

variable "cms_notification_group_id" {
  default = ""
}

variable "cms_notification_group_a_id" {
  default = ""
}

variable "cms_notification_group_b_id" {
  default = ""
}

variable "cms_notification_policy_id" {
  default = ""
}

variable "cms_notification_policy_a_id" {
  default = ""
}

variable "cms_contact_id" {
  default = ""
}

variable "cms_contact_a_id" {
  default = ""
}

variable "cms_contact_b_id" {
  default = ""
}

variable "cms_alert_action_id" {
  default = ""
}

variable "cms_alert_action_a_id" {
  default = ""
}

variable "cms_alert_action_b_id" {
  default = ""
}

variable "cms_alert_action_c_id" {
  default = ""
}

variable "cms_alert_action_d_id" {
  default = ""
}

variable "cms_alert_action_e_id" {
  default = ""
}

variable "cms_alert_action_f_id" {
  default = ""
}

variable "cms_alert_action_g_id" {
  default = ""
}

variable "cms_alert_action_h_id" {
  default = ""
}

variable "cms_alert_action_i_id" {
  default = ""
}

variable "cms_webhook_id" {
  default = ""
}

variable "cms_webhook_a_id" {
  default = ""
}

variable "cms_robot_dingtalk_id" {
  default = ""
}

variable "cms_robot_dingtalk_a_id" {
  default = ""
}

variable "cms_robot_dingtalk_b_id" {
  default = ""
}

variable "cms_robot_feishu_id" {
  default = ""
}

variable "cms_robot_feishu_a_id" {
  default = ""
}

variable "cms_robot_slack_id" {
  default = ""
}

variable "cms_robot_slack_a_id" {
  default = ""
}

variable "cms_robot_weixin_id" {
  default = ""
}

variable "cms_robot_weixin_a_id" {
  default = ""
}

variable "cms_robot_weixin_b_id" {
  default = ""
}
`
}

func TestUnitCmsAlertRuleV2RegionConsistency(t *testing.T) {
	for _, workerRegion := range []string{"", "cn-hangzhou"} {
		t.Run("worker region "+workerRegion, func(t *testing.T) {
			previousDefaultRegion := acctest.DefaultRegionToTest
			t.Cleanup(func() { acctest.DefaultRegionToTest = previousDefaultRegion })
			t.Setenv("ALICLOUD_ACCESS_KEY", "test")
			t.Setenv("ALICLOUD_SECRET_KEY", "test")
			t.Setenv("ALICLOUD_REGION", workerRegion)
			config := testAccCmsAlertRuleV2CommonDependencies()
			acctest.PreCheckWithRegions(t, true, []tfconfig.Region{"cn-shanghai"})
			if got := os.Getenv("ALICLOUD_REGION"); got != "cn-shanghai" {
				t.Fatalf("precheck region = %s, want cn-shanghai", got)
			}
			if acctest.DefaultRegionToTest != "cn-shanghai" {
				t.Fatalf("default test region = %s, want cn-shanghai", acctest.DefaultRegionToTest)
			}
			if got := testAccCmsAlertRuleV2Region(); got != "cn-shanghai" {
				t.Fatalf("fixture region = %s, want cn-shanghai", got)
			}
			if !strings.Contains(config, `region = "cn-shanghai"`) {
				t.Fatalf("provider config does not use cn-shanghai")
			}
			if !strings.Contains(config, `cms = "`+testAccCmsAlertRuleV2CmsEndpoint+`"`) {
				t.Fatalf("provider config does not pin the Shanghai CMS endpoint")
			}
		})
	}
}

func TestUnitCmsAlertRuleV2CallSourceQueryParam(t *testing.T) {
	schemaResource := sdkv2.Provider().ResourcesMap["alicloud_cms_alert_rule_v2"]
	attr, ok := schemaResource.Schema["call_source"]
	if !ok {
		t.Fatal("call_source schema attribute is missing")
	}
	if attr.Type != schema.TypeString || !attr.Optional || attr.Computed || attr.Required || attr.ForceNew {
		t.Fatalf("call_source schema = %#v, want optional non-Computed non-ForceNew string", attr)
	}
	conditionValues := map[string]cty.Value{
		"type": cty.StringVal("APM_SIMPLE_CONDITION"), "operator": cty.StringVal("GT"), "aggregate": cty.StringVal("AVG"), "threshold": cty.NumberIntVal(1),
	}
	run := func(t *testing.T, options cmsAlertRuleV2PublicApplyOptions) []map[string]string {
		t.Helper()
		var queries []map[string]string
		options.capturedWriteQueries = &queries
		options.conditionValues = conditionValues
		if options.queryValues == nil {
			options.queryValues = map[string]cty.Value{}
		}
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, options); err != nil {
			t.Fatalf("public apply failed: %v", err)
		}
		return queries
	}
	decodeState := func(t *testing.T, state tfprotov5.DynamicValue) cty.Value {
		t.Helper()
		value, err := msgpack.Unmarshal(state.MsgPack, schemaResource.CoreConfigSchema().ImpliedType())
		if err != nil {
			t.Fatalf("decoding state failed: %v", err)
		}
		return value
	}
	t.Run("read preserves configured call_source independently of managedBy", func(t *testing.T) {
		tests := []struct {
			name      string
			managedBy interface{}
			omit      bool
		}{
			{name: "absent", omit: true},
			{name: "empty", managedBy: ""},
			{name: "non-string", managedBy: 123},
			{name: "different", managedBy: "integrationCenter"},
		}
		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				var capturedState tfprotov5.DynamicValue
				queries := run(t, cmsAlertRuleV2PublicApplyOptions{
					additionalTopValues: map[string]cty.Value{"call_source": cty.StringVal("bailian")},
					readResponseModifier: func(rule map[string]interface{}) {
						if test.omit {
							delete(rule, "managedBy")
							return
						}
						rule["managedBy"] = test.managedBy
					},
					standaloneRead:     true,
					standaloneReadPlan: true,
					capturedState:      &capturedState,
				})
				if len(queries) != 1 {
					t.Fatalf("write count = %d, want 1", len(queries))
				}
				if got := decodeState(t, capturedState).GetAttr("call_source"); got.IsNull() || got.AsString() != "bailian" {
					t.Fatalf("state call_source = %#v, want bailian", got)
				}
			})
		}
	})
	t.Run("never configured call_source is absent from create update and delete", func(t *testing.T) {
		var capturedState tfprotov5.DynamicValue
		queries := run(t, cmsAlertRuleV2PublicApplyOptions{
			update:             true,
			proveUpdate:        true,
			standaloneRead:     true,
			standaloneReadPlan: true,
			destroyAfterApply:  true,
			capturedState:      &capturedState,
		})
		if len(queries) != 4 {
			t.Fatalf("write count = %d, want 4", len(queries))
		}
		for index, query := range queries {
			if got, ok := query["callSource"]; ok {
				t.Fatalf("write %d must not send callSource, got %q", index, got)
			}
		}
		if got := decodeState(t, capturedState).GetAttr("call_source"); !got.IsNull() {
			t.Fatalf("state call_source = %#v, want null", got)
		}
	})
	t.Run("configured call_source is sent in create update and delete query", func(t *testing.T) {
		var capturedState tfprotov5.DynamicValue
		queries := run(t, cmsAlertRuleV2PublicApplyOptions{
			additionalTopValues:        map[string]cty.Value{"call_source": cty.StringVal("bailian")},
			update:                     true,
			proveUpdate:                true,
			proveUpdateContentTemplate: true,
			standaloneRead:             true,
			standaloneReadPlan:         true,
			destroyAfterApply:          true,
			capturedState:              &capturedState,
		})
		if len(queries) != 3 {
			t.Fatalf("write count = %d, want 3", len(queries))
		}
		for index, query := range queries {
			if got := query["callSource"]; got != "bailian" {
				t.Fatalf("write %d callSource query = %q, want bailian", index, got)
			}
		}
		if got := decodeState(t, capturedState).GetAttr("call_source"); got.IsNull() || got.AsString() != "bailian" {
			t.Fatalf("state call_source = %#v, want bailian", got)
		}
	})
	t.Run("explicit empty call_source is rejected before any write", func(t *testing.T) {
		attempts := 0
		var queries []map[string]string
		_, err := cmsAlertRuleV2PublicApplyWithOptions(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues:      conditionValues,
			queryValues:          map[string]cty.Value{"type": cty.StringVal("PROMETHEUS_SINGLE_QUERY"), "expr": cty.StringVal("up > 0")},
			additionalTopValues:  map[string]cty.Value{"call_source": cty.StringVal("")},
			validateBeforeApply:  true,
			writeAttempts:        &attempts,
			capturedWriteQueries: &queries,
		})
		if err == nil || !strings.Contains(err.Error(), "call_source") {
			t.Fatalf("explicit empty call_source error = %v, want field-specific public validation", err)
		}
		if attempts != 0 || len(queries) != 0 {
			t.Fatalf("explicit empty call_source reached the API: attempts=%d queries=%#v", attempts, queries)
		}
	})
	t.Run("removing call_source updates in place and converges", func(t *testing.T) {
		var createdState, capturedState tfprotov5.DynamicValue
		var capturedPlan tfprotov5.PlanResourceChangeResponse
		queries := run(t, cmsAlertRuleV2PublicApplyOptions{
			additionalTopValues:         map[string]cty.Value{"content_template": cty.StringVal("alert after source removal")},
			resolvedAdditionalTopValues: map[string]cty.Value{},
			createAdditionalTopValues: map[string]cty.Value{
				"call_source":      cty.StringVal("bailian"),
				"content_template": cty.StringVal("alert before source removal"),
			},
			update:               true,
			applyResolvedConfig:  true,
			standaloneRead:       true,
			standaloneReadPlan:   true,
			destroyAfterApply:    true,
			capturedCreatedState: &createdState,
			capturedState:        &capturedState,
			capturedPlan:         &capturedPlan,
		})
		if len(queries) != 3 {
			t.Fatalf("write count = %d, want 3", len(queries))
		}
		if got := queries[0]["callSource"]; got != "bailian" {
			t.Fatalf("create callSource query = %q, want bailian", got)
		}
		for index := 1; index < len(queries); index++ {
			if got, ok := queries[index]["callSource"]; ok {
				t.Fatalf("write %d must not send callSource, got %q", index, got)
			}
		}
		if len(capturedPlan.RequiresReplace) != 0 {
			t.Fatalf("removal plan requires replacement: %v", capturedPlan.RequiresReplace)
		}
		created := decodeState(t, createdState)
		current := decodeState(t, capturedState)
		if created.GetAttr("id").AsString() != current.GetAttr("id").AsString() {
			t.Fatalf("resource id changed from %s to %s", created.GetAttr("id").AsString(), current.GetAttr("id").AsString())
		}
		if got := current.GetAttr("call_source"); !got.IsNull() && got.AsString() != "" {
			t.Fatalf("state call_source = %#v, want null or empty after removal", got)
		}
	})
	t.Run("removing only call_source sends an update without the query parameter", func(t *testing.T) {
		var createdState, capturedState tfprotov5.DynamicValue
		var capturedPlan tfprotov5.PlanResourceChangeResponse
		var requests []map[string]interface{}
		queries := run(t, cmsAlertRuleV2PublicApplyOptions{
			resolvedAdditionalTopValues: map[string]cty.Value{},
			createAdditionalTopValues:   map[string]cty.Value{"call_source": cty.StringVal("bailian")},
			update:                      true,
			applyResolvedConfig:         true,
			standaloneRead:              true,
			standaloneReadPlan:          true,
			capturedCreatedState:        &createdState,
			capturedState:               &capturedState,
			capturedPlan:                &capturedPlan,
			capturedWriteRequests:       &requests,
		})
		if len(queries) != 2 || len(requests) != 2 {
			t.Fatalf("write count = %d requests = %d, want 2", len(queries), len(requests))
		}
		if got := requests[1]["action"]; got != "UPDATE" {
			t.Fatalf("second action = %#v, want UPDATE", got)
		}
		if got := queries[0]["callSource"]; got != "bailian" {
			t.Fatalf("create callSource query = %q, want bailian", got)
		}
		if got, ok := queries[1]["callSource"]; ok {
			t.Fatalf("removal update must not send callSource, got %q", got)
		}
		if len(capturedPlan.RequiresReplace) != 0 {
			t.Fatalf("removal-only plan requires replacement: %v", capturedPlan.RequiresReplace)
		}
		created := decodeState(t, createdState)
		current := decodeState(t, capturedState)
		if created.GetAttr("id").AsString() != current.GetAttr("id").AsString() {
			t.Fatalf("resource id changed from %s to %s", created.GetAttr("id").AsString(), current.GetAttr("id").AsString())
		}
		if got := current.GetAttr("call_source"); !got.IsNull() && got.AsString() != "" {
			t.Fatalf("state call_source = %#v, want null or empty after removal", got)
		}
	})
	t.Run("changing only call_source updates in place with the new query value", func(t *testing.T) {
		var createdState, capturedState tfprotov5.DynamicValue
		var capturedPlan tfprotov5.PlanResourceChangeResponse
		var requests []map[string]interface{}
		queries := run(t, cmsAlertRuleV2PublicApplyOptions{
			additionalTopValues:         map[string]cty.Value{"call_source": cty.StringVal("integrationCenter")},
			resolvedAdditionalTopValues: map[string]cty.Value{},
			createAdditionalTopValues:   map[string]cty.Value{"call_source": cty.StringVal("bailian")},
			update:                      true,
			applyResolvedConfig:         true,
			standaloneRead:              true,
			standaloneReadPlan:          true,
			capturedCreatedState:        &createdState,
			capturedState:               &capturedState,
			capturedPlan:                &capturedPlan,
			capturedWriteRequests:       &requests,
		})
		if len(queries) != 2 || len(requests) != 2 {
			t.Fatalf("write count = %d requests = %d, want 2", len(queries), len(requests))
		}
		if got := requests[1]["action"]; got != "UPDATE" {
			t.Fatalf("second action = %#v, want UPDATE", got)
		}
		if requests[0]["displayName"] != requests[1]["displayName"] || requests[0]["contentTemplate"] != requests[1]["contentTemplate"] {
			t.Fatalf("source-only update changed another request field: create=%#v update=%#v", requests[0], requests[1])
		}
		if got := queries[0]["callSource"]; got != "bailian" {
			t.Fatalf("create callSource query = %q, want bailian", got)
		}
		if got := queries[1]["callSource"]; got != "integrationCenter" {
			t.Fatalf("update callSource query = %q, want integrationCenter", got)
		}
		if len(capturedPlan.RequiresReplace) != 0 {
			t.Fatalf("source change plan requires replacement: %v", capturedPlan.RequiresReplace)
		}
		created := decodeState(t, createdState)
		current := decodeState(t, capturedState)
		if created.GetAttr("id").AsString() != current.GetAttr("id").AsString() {
			t.Fatalf("resource id changed from %s to %s", created.GetAttr("id").AsString(), current.GetAttr("id").AsString())
		}
		if got := current.GetAttr("call_source"); got.IsNull() || got.AsString() != "integrationCenter" {
			t.Fatalf("state call_source = %#v, want integrationCenter", got)
		}
	})
}

func TestUnitCmsAlertRuleV2ReadOnlyDiscriminatorsRejectUpdate(t *testing.T) {
	schemaResource := sdkv2.Provider().ResourcesMap["alicloud_cms_alert_rule_v2"]
	topType := schemaResource.CoreConfigSchema().ImpliedType()
	datasourceType := topType.AttributeTypes()["datasource_config"].ElementType()
	normalCondition := map[string]cty.Value{
		"type": cty.StringVal("APM_SIMPLE_CONDITION"), "operator": cty.StringVal("GT"), "aggregate": cty.StringVal("AVG"), "threshold": cty.NumberIntVal(1),
	}
	normalQuery := map[string]cty.Value{
		"type": cty.StringVal("PROMETHEUS_SINGLE_QUERY"), "expr": cty.StringVal("up > 0"),
	}
	normalDatasource := cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(datasourceType, map[string]cty.Value{
		"type": cty.StringVal("PROMETHEUS"),
	})})
	combinations := []struct {
		name       string
		condition  bool
		query      bool
		datasource bool
	}{
		{name: "none"},
		{name: "condition", condition: true},
		{name: "query", query: true},
		{name: "datasource", datasource: true},
		{name: "condition_query", condition: true, query: true},
		{name: "condition_datasource", condition: true, datasource: true},
		{name: "query_datasource", query: true, datasource: true},
		{name: "all", condition: true, query: true, datasource: true},
	}
	updates := []struct {
		name             string
		configure        func(create, update map[string]cty.Value)
		wantCreateSource string
		wantUpdateSource string
	}{
		{
			name: "source_add",
			configure: func(create, update map[string]cty.Value) {
				create["call_source"] = cty.NullVal(cty.String)
				update["call_source"] = cty.StringVal("bailian")
			},
			wantUpdateSource: "bailian",
		},
		{
			name: "source_change",
			configure: func(create, update map[string]cty.Value) {
				create["call_source"] = cty.StringVal("bailian")
				update["call_source"] = cty.StringVal("integrationCenter")
			},
			wantCreateSource: "bailian",
			wantUpdateSource: "integrationCenter",
		},
		{
			name: "source_remove",
			configure: func(create, update map[string]cty.Value) {
				create["call_source"] = cty.StringVal("bailian")
			},
			wantCreateSource: "bailian",
		},
		{
			name: "display_name",
			configure: func(create, update map[string]cty.Value) {
				create["display_name"] = cty.StringVal("wire-test")
				update["display_name"] = cty.StringVal("wire-test-updated")
			},
		},
		{
			name: "content_template",
			configure: func(create, update map[string]cty.Value) {
				create["content_template"] = cty.StringVal("wire-test-content")
				update["content_template"] = cty.StringVal("wire-test-content-updated")
			},
		},
	}
	assertSource := func(t *testing.T, queries []map[string]string, index int, want string) {
		t.Helper()
		got, exists := queries[index]["callSource"]
		if want == "" && exists {
			t.Fatalf("write %d unexpectedly sent callSource %q", index, got)
		}
		if want != "" && got != want {
			t.Fatalf("write %d callSource = %q, want %q", index, got, want)
		}
	}
	assertNormalBlocks := func(t *testing.T, rule map[string]interface{}, combination struct {
		name       string
		condition  bool
		query      bool
		datasource bool
	}) {
		t.Helper()
		if !combination.condition {
			condition := rule["conditionConfig"].(map[string]interface{})
			if condition["type"] != "APM_SIMPLE_CONDITION" || condition["operator"] != "GT" || condition["aggregate"] != "AVG" || condition["threshold"] != float64(1) {
				t.Fatalf("normal condition was not preserved: %#v", condition)
			}
		}
		if !combination.query {
			query := rule["queryConfig"].(map[string]interface{})
			if query["type"] != "PROMETHEUS_SINGLE_QUERY" || query["expr"] != "up > 0" {
				t.Fatalf("normal query was not preserved: %#v", query)
			}
		}
		if !combination.datasource {
			datasource := rule["datasourceConfig"].(map[string]interface{})
			if datasource["type"] != "PROMETHEUS" {
				t.Fatalf("normal datasource was not preserved: %#v", datasource)
			}
		}
	}
	for _, combination := range combinations {
		for _, update := range updates {
			t.Run(combination.name+"/"+update.name, func(t *testing.T) {
				hasUnknown := combination.condition || combination.query || combination.datasource
				additionalTopValues := map[string]cty.Value{"datasource_config": normalDatasource}
				createAdditionalTopValues := map[string]cty.Value{"datasource_config": normalDatasource}
				update.configure(createAdditionalTopValues, additionalTopValues)
				if combination.condition {
					additionalTopValues["condition_config"] = cty.NullVal(topType.AttributeTypes()["condition_config"])
				}
				if combination.query {
					additionalTopValues["query_config"] = cty.NullVal(topType.AttributeTypes()["query_config"])
				}
				if combination.datasource {
					additionalTopValues["datasource_config"] = cty.NullVal(topType.AttributeTypes()["datasource_config"])
				}
				legacyModifier := func(rule map[string]interface{}) {
					if combination.condition {
						rule["conditionConfig"] = map[string]interface{}{"type": "UNKNOWN_CONDITION", "legacyType": "v1", "legacyRaw": "original-condition"}
					}
					if combination.query {
						rule["queryConfig"] = map[string]interface{}{"type": "UNKNOWN_QUERY", "legacyType": "v1", "legacyRaw": "original-query"}
					}
					if combination.datasource {
						rule["datasourceConfig"] = map[string]interface{}{"type": "UNKNOWN", "legacyType": "v1", "legacyRaw": "original-datasource"}
					}
				}
				var requests []map[string]interface{}
				var queries []map[string]string
				var storedRules []map[string]interface{}
				var capturedPlan tfprotov5.PlanResourceChangeResponse
				options := cmsAlertRuleV2PublicApplyOptions{
					conditionValues:             normalCondition,
					queryValues:                 normalQuery,
					createConditionValues:       normalCondition,
					createQueryValues:           normalQuery,
					additionalTopValues:         additionalTopValues,
					resolvedAdditionalTopValues: map[string]cty.Value{},
					createAdditionalTopValues:   createAdditionalTopValues,
					update:                      true,
					applyResolvedConfig:         true,
					importBeforeFinalPlan:       update.name == "display_name" || update.name == "content_template",
					capturedWriteRequests:       &requests,
					capturedWriteQueries:        &queries,
					capturedStoredRules:         &storedRules,
					capturedPlan:                &capturedPlan,
				}
				if hasUnknown {
					options.storedRuleModifier = legacyModifier
					options.readResponseModifier = legacyModifier
				} else {
					options.standaloneRead = true
					options.standaloneReadPlan = true
				}
				_, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
				if hasUnknown {
					expectedError := "condition_config.type=UNKNOWN_CONDITION"
					if !combination.condition && combination.query {
						expectedError = "query_config.type=UNKNOWN_QUERY"
					} else if !combination.condition && !combination.query && combination.datasource {
						expectedError = "datasource_config.type=UNKNOWN"
					}
					if err == nil || !strings.Contains(err.Error(), expectedError+" is read-only and cannot be used on the write path") {
						t.Fatalf("legacy update error = %v, want %s rejection", err, expectedError)
					}
					if len(requests) != 1 || len(queries) != 1 || requests[0]["action"] != "CREATE" {
						t.Fatalf("legacy update issued a dangerous write: requests=%#v queries=%#v", requests, queries)
					}
				} else {
					if err != nil {
						t.Fatalf("normal update failed: %v", err)
					}
					if len(requests) != 2 || len(queries) != 2 || requests[1]["action"] != "UPDATE" {
						t.Fatalf("normal update did not reach UPDATE: requests=%#v queries=%#v", requests, queries)
					}
				}
				if len(capturedPlan.RequiresReplace) != 0 {
					t.Fatalf("update requires replacement: %v", capturedPlan.RequiresReplace)
				}
				assertSource(t, queries, 0, update.wantCreateSource)
				if !hasUnknown {
					assertSource(t, queries, 1, update.wantUpdateSource)
				}
				if len(storedRules) != 1 || storedRules[0]["uuid"] != "test-rule-id" {
					t.Fatalf("stored rule identity changed: %#v", storedRules)
				}
				stored := storedRules[0]
				assertNormalBlocks(t, stored, combination)
				legacyBlocks := []struct {
					name      string
					typeValue string
					rawValue  string
				}{
					{name: "conditionConfig", typeValue: "UNKNOWN_CONDITION", rawValue: "original-condition"},
					{name: "queryConfig", typeValue: "UNKNOWN_QUERY", rawValue: "original-query"},
					{name: "datasourceConfig", typeValue: "UNKNOWN", rawValue: "original-datasource"},
				}
				for _, block := range legacyBlocks {
					unknown := block.name == "conditionConfig" && combination.condition || block.name == "queryConfig" && combination.query || block.name == "datasourceConfig" && combination.datasource
					if !unknown {
						continue
					}
					want := map[string]interface{}{"type": block.typeValue, "legacyType": "v1", "legacyRaw": block.rawValue}
					if got := stored[block.name]; !reflect.DeepEqual(got, want) {
						t.Fatalf("legacy %s changed after rejected update: got %#v want %#v", block.name, got, want)
					}
				}
			})
		}
	}
}

func testAccCmsAlertRuleV2PrepareApmServices(t *testing.T, name string) string {
	t.Helper()
	fixtureProvider := sdkv2.Provider()
	raw := sdkterraform.NewResourceConfigRaw(testAccCmsAlertRuleV2ProviderConfig())
	if diagnostics := fixtureProvider.Configure(context.Background(), raw); diagnostics.HasError() {
		t.Fatalf("configuring the provider for APM service fixtures: %v", diagnostics)
	}
	client := fixtureProvider.Meta().(*client.AliyunClient)
	accountId, err := client.AccountId()
	if err != nil {
		t.Fatalf("reading the account for APM service fixtures: %v", err)
	}
	workspace := fmt.Sprintf("default-cms-%s-%s", accountId, testAccCmsAlertRuleV2Region())
	for _, suffix := range []string{"a", "b", "c"} {
		serviceName := name + "-" + suffix
		serviceType := "TRACE"
		register := func(serviceId string) {
			t.Cleanup(func() {
				deleteResponse, err := client.RoaDelete("Cms", "2024-03-30", fmt.Sprintf("/workspace/%s/service/%s", workspace, serviceId), nil, nil, nil, true)
				if err != nil {
					if !errs.NotFoundError(err) {
						t.Errorf("deleting APM service fixture %s: %v", serviceId, err)
					}
					return
				}
				t.Logf("deleted APM service fixture %s, RequestId=%s", serviceId, deleteResponse["requestId"])
				if _, err := client.RoaGet("Cms", "2024-03-30", fmt.Sprintf("/workspace/%s/service/%s", workspace, serviceId), nil, nil, nil); err == nil {
					t.Errorf("APM service fixture %s still exists after delete", serviceId)
				} else if !errs.NotFoundError(err) {
					t.Errorf("reading deleted APM service fixture %s: %v", serviceId, err)
				}
			})
		}
		nextToken := ""
		nextPage := func() ([]string, bool, error) {
			maxResults := "100"
			query := map[string]*string{
				"serviceName": &serviceName,
				"serviceType": &serviceType,
				"maxResults":  &maxResults,
			}
			if nextToken != "" {
				query["nextToken"] = &nextToken
			}
			listResponse, listErr := cmsAlertRuleV2FixtureRequest(t, "listing APM service "+serviceName, func() (map[string]interface{}, error) {
				return client.RoaGet("Cms", "2024-03-30", fmt.Sprintf("/workspace/%s/services", workspace), query, nil, nil)
			})
			if listErr != nil {
				return nil, false, listErr
			}
			items, _ := listResponse["services"].([]interface{})
			var serviceIds []string
			for _, item := range items {
				service, _ := item.(map[string]interface{})
				id, _ := service["serviceId"].(string)
				if id != "" && service["serviceName"] == serviceName && service["workspace"] == workspace && service["serviceType"] == "TRACE" {
					serviceIds = append(serviceIds, id)
				}
			}
			newToken, _ := listResponse["nextToken"].(string)
			if newToken != "" && newToken == nextToken {
				return nil, false, fmt.Errorf("APM service list repeated nextToken")
			}
			nextToken = newToken
			return serviceIds, nextToken == "", nil
		}
		baseline, err := cmsAlertRuleV2FixtureSnapshot(nextPage)
		if err != nil {
			t.Fatalf("snapshotting APM service fixture %s before create: %v", serviceName, err)
		}
		nextToken = ""
		response, err := client.RoaPost("Cms", "2024-03-30", fmt.Sprintf("/workspace/%s/service", workspace), nil, nil, map[string]interface{}{
			"serviceName": serviceName,
			"serviceType": "TRACE",
			"attributes":  `{"language":"java"}`,
		}, false)
		serviceId, _ := response["serviceId"].(string)
		if err != nil {
			if !cmsAlertRuleV2FixtureAmbiguousCreateError(err) {
				t.Fatalf("creating APM service fixture %s was rejected before an unknown-result outcome: %v", serviceName, err)
			}
			serviceId, err = cmsAlertRuleV2FixtureReconcile(err, baseline, nextPage, register)
			if err != nil {
				t.Fatalf("creating APM service fixture %s: %v", serviceName, err)
			}
			t.Logf("reconciled APM service fixture %s (name=%s serviceName=%s) in %s after an ambiguous create without replaying the POST", serviceId, name, serviceName, workspace)
		} else {
			if serviceId == "" {
				t.Fatalf("creating APM service fixture %s returned no serviceId: %#v", serviceName, response)
			}
			if _, existed := baseline[serviceId]; existed {
				t.Fatalf("creating APM service fixture %s returned pre-existing serviceId %s", serviceName, serviceId)
			}
			t.Logf("created APM service fixture %s (name=%s serviceName=%s) in %s, RequestId=%s", serviceId, name, serviceName, workspace, response["requestId"])
			register(serviceId)
		}
		readResponse, err := client.RoaGet("Cms", "2024-03-30", fmt.Sprintf("/workspace/%s/service/%s", workspace, serviceId), nil, nil, nil)
		if err != nil {
			t.Fatalf("reading APM service fixture %s: %v", serviceId, err)
		}
		service, _ := readResponse["service"].(map[string]interface{})
		if fmt.Sprint(service["serviceId"]) != serviceId || fmt.Sprint(service["workspace"]) != workspace {
			t.Fatalf("APM service fixture readback mismatch: %#v", readResponse)
		}
		switch suffix {
		case "a":
			t.Setenv("TF_VAR_cms_apm_service_id", serviceId)
		case "b":
			t.Setenv("TF_VAR_cms_apm_service_id_b", serviceId)
		case "c":
			t.Setenv("TF_VAR_cms_apm_service_id_c", serviceId)
		}
	}
	t.Setenv("TF_VAR_cms_apm_workspace", workspace)
	return workspace
}

func testAccCmsAlertRuleV2ApmConfig(config func(map[string]interface{}) string) func(map[string]interface{}) string {
	return func(values map[string]interface{}) string {
		values["workspace"] = "${var.cms_apm_workspace}"
		if queries, ok := values["query_config"].([]map[string]interface{}); ok {
			for _, query := range queries {
				if query["type"] == "APM_MULTI_QUERY" {
					if _, ok := query["service_id_list"]; !ok {
						query["service_id_list"] = []string{"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"}
					}
				}
			}
		}
		return config(values)
	}
}

type cmsAlertRuleV2NotificationFixture struct {
	kind     string
	id       string
	remove   func() error
	removed  bool
	disarmed bool
}

type cmsAlertRuleV2NotificationFixtureManager struct {
	client    *client.AliyunClient
	workspace string
	prefix    string
	fixtures  []*cmsAlertRuleV2NotificationFixture
}

var cmsAlertRuleV2NotificationFixtureManagers sync.Map

func (m *cmsAlertRuleV2NotificationFixtureManager) add(t *testing.T, kind, id string, remove func() error) func() {
	fixture := &cmsAlertRuleV2NotificationFixture{kind: kind, id: id, remove: remove}
	m.fixtures = append(m.fixtures, fixture)
	t.Cleanup(func() {
		if err := m.cleanupOne(fixture); err != nil {
			t.Errorf("cleaning up CMS %s fixture %s: %v", kind, id, err)
		}
	})
	return func() {
		fixture.disarmed = true
	}
}

func (m *cmsAlertRuleV2NotificationFixtureManager) cleanupOne(fixture *cmsAlertRuleV2NotificationFixture) error {
	if fixture.removed || fixture.disarmed {
		return nil
	}
	if err := fixture.remove(); err != nil {
		return err
	}
	fixture.removed = true
	return nil
}

func (m *cmsAlertRuleV2NotificationFixtureManager) cleanup() error {
	var failures []string
	for i := len(m.fixtures) - 1; i >= 0; i-- {
		if err := m.cleanupOne(m.fixtures[i]); err != nil {
			failures = append(failures, fmt.Sprintf("%s %s: %v", m.fixtures[i].kind, m.fixtures[i].id, err))
		}
	}
	if len(failures) > 0 {
		return fmt.Errorf("cleaning up CMS notification fixtures: %s", strings.Join(failures, "; "))
	}
	return nil
}

func cmsAlertRuleV2FixtureListed(response map[string]interface{}, listKey, idKey, id string) bool {
	items, _ := response[listKey].([]interface{})
	for _, item := range items {
		object, _ := item.(map[string]interface{})
		if fmt.Sprint(object[idKey]) == id {
			return true
		}
	}
	return false
}

func (m *cmsAlertRuleV2NotificationFixtureManager) checkListed(t *testing.T, kind, path, name, listKey, idKey, id string, wantPresent bool) error {
	seenItems := 0
	for pageNumber := 1; ; pageNumber++ {
		page := strconv.Itoa(pageNumber)
		pageSize := "100"
		response, err := cmsAlertRuleV2FixtureRequest(t, "reading CMS "+kind+" fixture "+id, func() (map[string]interface{}, error) {
			return m.client.RoaGet("Cms", "2024-03-30", path, map[string]*string{
				"workspace":  &m.workspace,
				"name":       &name,
				"pageNumber": &page,
				"pageSize":   &pageSize,
			}, nil, nil)
		})
		if err != nil {
			if !wantPresent && errs.NotFoundError(err) {
				return nil
			}
			return fmt.Errorf("reading CMS %s fixture %s: %w", kind, id, err)
		}
		listed := cmsAlertRuleV2FixtureListed(response, listKey, idKey, id)
		if listed {
			if !wantPresent {
				return fmt.Errorf("CMS %s fixture %s presence=true, want false", kind, id)
			}
			t.Logf("verified CMS %s fixture %s presence=true in %s, RequestId=%v", kind, id, m.workspace, response["requestId"])
			return nil
		}
		total, err := cmsAlertRuleV2FixtureTotal(response["total"])
		if err != nil {
			return fmt.Errorf("reading CMS %s fixture %s: %w", kind, id, err)
		}
		items, _ := response[listKey].([]interface{})
		seenItems += len(items)
		if len(items) == 0 || seenItems >= total {
			if wantPresent {
				return fmt.Errorf("CMS %s fixture %s presence=false, want true", kind, id)
			}
			t.Logf("verified CMS %s fixture %s absence across all pages in %s, RequestId=%v", kind, id, m.workspace, response["requestId"])
			return nil
		}
	}
}

func (m *cmsAlertRuleV2NotificationFixtureManager) removeListed(t *testing.T, kind, path, name, listKey, idKey string, body map[string]interface{}, id string) func() error {
	return func() error {
		response, err := m.client.RoaDelete("Cms", "2024-03-30", path, nil, nil, body, true)
		if err != nil && !errs.NotFoundError(err) {
			return fmt.Errorf("deleting CMS %s fixture %s: %w", kind, id, err)
		}
		if response != nil {
			t.Logf("deleted CMS %s fixture %s, RequestId=%v", kind, id, response["requestId"])
		}
		return m.checkListed(t, kind, map[string]string{"contact": "/contact", "contact group": "/contactGroups"}[kind], name, listKey, idKey, id, false)
	}
}

func cmsAlertRuleV2FixtureRequest(t *testing.T, operation string, request func() (map[string]interface{}, error)) (map[string]interface{}, error) {
	t.Helper()
	for attempt := 1; ; attempt++ {
		response, err := request()
		if err == nil || !strings.Contains(strings.ToLower(err.Error()), "frequencylimit") || attempt == 8 {
			return response, err
		}
		delay := time.Duration(1<<uint(attempt-1)) * time.Second
		if delay > 30*time.Second {
			delay = 30 * time.Second
		}
		t.Logf("%s was throttled; retrying in %s: %v", operation, delay, err)
		time.Sleep(delay)
	}
}

func cmsAlertRuleV2FixtureAmbiguousCreateError(err error) bool {
	if err == nil {
		return false
	}
	var sdkErr *tea.SDKError
	if stderrors.As(err, &sdkErr) {
		code := strings.ToLower(tea.StringValue(sdkErr.Code))
		if strings.Contains(code, "conflict") || strings.Contains(code, "alreadyexist") || strings.Contains(code, "resourceexist") {
			return false
		}
		status := tea.IntValue(sdkErr.StatusCode)
		if status >= http.StatusInternalServerError || status == http.StatusTooManyRequests {
			return true
		}
		if status >= http.StatusBadRequest && status < http.StatusInternalServerError {
			return strings.Contains(code, "frequencylimit") || strings.Contains(code, "throttl")
		}
	}
	return true
}

func cmsAlertRuleV2FixtureRoaError(t *testing.T, status int, code, message string) error {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(map[string]interface{}{"Code": code, "Message": message, "RequestId": "fixture-test"}); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	var endpoints, signVersion sync.Map
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	client, err := client.NewClient(&tfconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: &endpoints, SignVersion: &signVersion, SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("cms", endpoint)
	_, err = client.RoaPost("Cms", "2024-03-30", "/fixture-error", nil, nil, nil, false)
	if err == nil {
		t.Fatal("ROA fixture error request unexpectedly succeeded")
	}
	var sdkErr *tea.SDKError
	if !stderrors.As(err, &sdkErr) {
		t.Fatalf("ROA fixture error has type %T, want *tea.SDKError", err)
	}
	return err
}

func cmsAlertRuleV2FixtureTotal(value interface{}) (int, error) {
	total, err := strconv.Atoi(fmt.Sprint(value))
	if err != nil || total < 0 {
		return 0, fmt.Errorf("invalid fixture list total %v", value)
	}
	return total, nil
}

func cmsAlertRuleV2FixtureCreateWithID(expectedID, responseKey string, register func(string) func(), confirmOwnership func() error, request func() (map[string]interface{}, error)) (string, error) {
	disarmExpected := register(expectedID)
	response, err := request()
	if err != nil {
		if !cmsAlertRuleV2FixtureAmbiguousCreateError(err) {
			disarmExpected()
			return "", err
		}
		if confirmErr := confirmOwnership(); confirmErr != nil {
			disarmExpected()
			return "", fmt.Errorf("confirming fixture ownership after ambiguous create %v: %w", err, confirmErr)
		}
		return "", err
	}
	actualID, _ := response[responseKey].(string)
	if actualID == "" {
		disarmExpected()
		return "", fmt.Errorf("create returned no %s", responseKey)
	}
	if actualID != expectedID {
		disarmExpected()
		register(actualID)
		return "", fmt.Errorf("create returned %s=%s, expected %s", responseKey, actualID, expectedID)
	}
	return actualID, nil
}

func cmsAlertRuleV2FixtureSnapshot(nextPage func() ([]string, bool, error)) (map[string]struct{}, error) {
	ids := make(map[string]struct{})
	for {
		pageIDs, done, err := nextPage()
		if err != nil {
			return nil, err
		}
		for _, id := range pageIDs {
			if id != "" {
				ids[id] = struct{}{}
			}
		}
		if done {
			return ids, nil
		}
	}
}

func cmsAlertRuleV2FixtureReconcile(createErr error, baseline map[string]struct{}, nextPage func() ([]string, bool, error), register func(string)) (string, error) {
	if !cmsAlertRuleV2FixtureAmbiguousCreateError(createErr) {
		return "", fmt.Errorf("create was rejected before an unknown-result outcome: %w", createErr)
	}
	current, err := cmsAlertRuleV2FixtureSnapshot(nextPage)
	if err != nil {
		return "", fmt.Errorf("reconciling ambiguous create %v: %w", createErr, err)
	}
	var newIDs []string
	for id := range current {
		if _, existed := baseline[id]; !existed {
			newIDs = append(newIDs, id)
		}
	}
	if len(newIDs) != 1 {
		return "", fmt.Errorf("reconciliation found %d newly created fixtures after one ambiguous create, want exactly one: %w", len(newIDs), createErr)
	}
	selected := newIDs[0]
	register(selected)
	return selected, nil
}

func (m *cmsAlertRuleV2NotificationFixtureManager) createContact(t *testing.T, suffix string) (string, error) {
	name := m.prefix + "-" + suffix
	email := fmt.Sprintf("%s-%s@example.invalid", m.prefix, suffix)
	register := func(contactId string) {
		m.add(t, "contact", contactId, m.removeListed(t, "contact", "/contacts", name, "contacts", "contactId", map[string]interface{}{
			"contactIds": []string{contactId},
			"workspace":  m.workspace,
		}, contactId))
	}
	pageNumber := 1
	pageSize := "100"
	seenItems := 0
	nextPage := func() ([]string, bool, error) {
		page := strconv.Itoa(pageNumber)
		listResponse, listErr := cmsAlertRuleV2FixtureRequest(t, "listing CMS contact "+name, func() (map[string]interface{}, error) {
			return m.client.RoaGet("Cms", "2024-03-30", "/contact", map[string]*string{
				"workspace":  &m.workspace,
				"name":       &name,
				"pageNumber": &page,
				"pageSize":   &pageSize,
			}, nil, nil)
		})
		if listErr != nil {
			return nil, false, listErr
		}
		total, totalErr := cmsAlertRuleV2FixtureTotal(listResponse["total"])
		if totalErr != nil {
			return nil, false, totalErr
		}
		items, _ := listResponse["contacts"].([]interface{})
		seenItems += len(items)
		pageNumber++
		var contactIds []string
		for _, item := range items {
			contact, _ := item.(map[string]interface{})
			id, _ := contact["contactId"].(string)
			if id != "" && contact["name"] == name && contact["workspace"] == m.workspace && (contact["email"] == nil || contact["email"] == email) {
				contactIds = append(contactIds, id)
			}
		}
		return contactIds, len(items) == 0 || seenItems >= total, nil
	}
	baseline, err := cmsAlertRuleV2FixtureSnapshot(nextPage)
	if err != nil {
		return "", fmt.Errorf("snapshotting CMS contact fixture %s before create: %w", name, err)
	}
	pageNumber = 1
	seenItems = 0
	response, err := m.client.RoaPost("Cms", "2024-03-30", "/contact", nil, nil, map[string]interface{}{
		"name":      name,
		"email":     email,
		"lang":      "en_US",
		"workspace": m.workspace,
	}, false)
	contactId, _ := response["contactId"].(string)
	if err != nil {
		if !cmsAlertRuleV2FixtureAmbiguousCreateError(err) {
			return "", fmt.Errorf("creating CMS contact fixture %s was rejected before an unknown-result outcome: %w", name, err)
		}
		t.Logf("creating CMS contact fixture %s returned an ambiguous error; reconciling without replaying the create: %v", name, err)
		contactId, err = cmsAlertRuleV2FixtureReconcile(err, baseline, nextPage, register)
		if err != nil {
			return "", fmt.Errorf("creating CMS contact fixture %s: %w", name, err)
		}
		t.Logf("reconciled CMS contact fixture %s in %s after an ambiguous create without replaying the POST", contactId, m.workspace)
	} else {
		if contactId == "" {
			return "", fmt.Errorf("creating CMS contact fixture %s returned no contactId", name)
		}
		if _, existed := baseline[contactId]; existed {
			return "", fmt.Errorf("creating CMS contact fixture %s returned pre-existing contactId %s", name, contactId)
		}
		t.Logf("created CMS contact fixture %s in %s, RequestId=%v", contactId, m.workspace, response["requestId"])
		register(contactId)
	}
	if err := m.checkListed(t, "contact", "/contact", name, "contacts", "contactId", contactId, true); err != nil {
		return "", err
	}
	return contactId, nil
}

func (m *cmsAlertRuleV2NotificationFixtureManager) createContactGroup(t *testing.T, suffix, contactId string) (string, error) {
	name := m.prefix + "-group-" + suffix
	expectedID := name + "-id"
	register := func(groupId string) func() {
		return m.add(t, "contact group", groupId, m.removeListed(t, "contact group", "/contactGroups", name, "contactGroups", "contactGroupId", map[string]interface{}{
			"contactGroupIds": []string{groupId},
			"workspace":       m.workspace,
		}, groupId))
	}
	if err := m.checkListed(t, "contact group", "/contactGroups", name, "contactGroups", "contactGroupId", expectedID, false); err != nil {
		return "", fmt.Errorf("checking CMS contact group fixture %s before create: %w", expectedID, err)
	}
	var response map[string]interface{}
	groupId, err := cmsAlertRuleV2FixtureCreateWithID(expectedID, "contactGroupId", register, func() error {
		return m.checkListed(t, "contact group", "/contactGroups", name, "contactGroups", "contactGroupId", expectedID, true)
	}, func() (map[string]interface{}, error) {
		var err error
		response, err = m.client.RoaPost("Cms", "2024-03-30", "/contactGroup", nil, nil, map[string]interface{}{
			"contactGroupId": expectedID,
			"name":           name,
			"contacts":       []string{contactId},
			"workspace":      m.workspace,
		}, false)
		return response, err
	})
	if err != nil {
		return "", fmt.Errorf("creating CMS contact group fixture %s with pre-registered ID %s: %w", name, expectedID, err)
	}
	t.Logf("created CMS contact group fixture %s in %s, RequestId=%v", groupId, m.workspace, response["requestId"])
	if err := m.checkListed(t, "contact group", "/contactGroups", name, "contactGroups", "contactGroupId", groupId, true); err != nil {
		return "", err
	}
	return groupId, nil
}

func (m *cmsAlertRuleV2NotificationFixtureManager) createNotifyPolicy(t *testing.T, suffix, groupId string) (string, error) {
	name := m.prefix + "-policy-" + suffix
	register := func(policyId string) {
		m.add(t, "notification policy", policyId, func() error {
			deleteResponse, err := m.client.RoaDelete("Cms", "2024-03-30", "/api/eventbase/notify-policy", map[string]*string{
				"workspace": &m.workspace,
				"uuid":      &policyId,
			}, nil, nil, true)
			if err != nil && !errs.NotFoundError(err) {
				return fmt.Errorf("deleting CMS notification policy fixture %s: %w", policyId, err)
			}
			if deleteResponse != nil {
				t.Logf("deleted CMS notification policy fixture %s, RequestId=%v", policyId, deleteResponse["requestId"])
			}
			_, err = m.client.RoaGet("Cms", "2024-03-30", "/api/eventbase/notify-policy", map[string]*string{
				"workspace": &m.workspace,
				"uuid":      &policyId,
			}, nil, nil)
			if err == nil {
				return fmt.Errorf("CMS notification policy fixture %s still exists after delete", policyId)
			}
			if !errs.NotFoundError(err) {
				return fmt.Errorf("reading deleted CMS notification policy fixture %s: %w", policyId, err)
			}
			return nil
		})
	}
	nextToken := ""
	nextPage := func() ([]string, bool, error) {
		maxResults := "100"
		query := map[string]*string{
			"workspace":  &m.workspace,
			"name":       &name,
			"maxResults": &maxResults,
		}
		if nextToken != "" {
			query["nextToken"] = &nextToken
		}
		listResponse, listErr := cmsAlertRuleV2FixtureRequest(t, "listing CMS notification policy "+name, func() (map[string]interface{}, error) {
			return m.client.RoaGet("Cms", "2024-03-30", "/api/eventbase/notify-policies", query, nil, nil)
		})
		if listErr != nil {
			return nil, false, listErr
		}
		items, _ := listResponse["notifyPolicyList"].([]interface{})
		var policyIds []string
		for _, item := range items {
			candidate, _ := item.(map[string]interface{})
			id, _ := candidate["uuid"].(string)
			if id != "" && candidate["name"] == name && candidate["workspace"] == m.workspace {
				policyIds = append(policyIds, id)
			}
		}
		newToken, _ := listResponse["nextToken"].(string)
		if newToken != "" && newToken == nextToken {
			return nil, false, fmt.Errorf("CMS notification policy list repeated nextToken")
		}
		nextToken = newToken
		return policyIds, nextToken == "", nil
	}
	baseline, err := cmsAlertRuleV2FixtureSnapshot(nextPage)
	if err != nil {
		return "", fmt.Errorf("snapshotting CMS notification policy fixture %s before create: %w", name, err)
	}
	nextToken = ""
	response, err := m.client.RoaPost("Cms", "2024-03-30", "/api/eventbase/notify-policy/create", map[string]*string{
		"workspace": &m.workspace,
	}, nil, map[string]interface{}{
		"name": name,
		"subscription": map[string]interface{}{
			"subscribeLegacyEvent": true,
		},
		"notifyStrategy": map[string]interface{}{
			"groupingSetting": map[string]interface{}{
				"groupingKeys": []string{"alertname"},
			},
			"routes": []map[string]interface{}{
				{
					"channels": []map[string]interface{}{
						{
							"channelType":        "GROUP",
							"enabledSubChannels": []string{"EMAIL"},
							"receivers":          []string{groupId},
						},
					},
				},
			},
		},
	}, false)
	policy, _ := response["notifyPolicy"].(map[string]interface{})
	policyId, _ := policy["uuid"].(string)
	if err != nil {
		if !cmsAlertRuleV2FixtureAmbiguousCreateError(err) {
			return "", fmt.Errorf("creating CMS notification policy fixture %s was rejected before an unknown-result outcome: %w", name, err)
		}
		policyId, err = cmsAlertRuleV2FixtureReconcile(err, baseline, nextPage, register)
		if err != nil {
			return "", fmt.Errorf("creating CMS notification policy fixture %s: %w", name, err)
		}
		t.Logf("reconciled CMS notification policy fixture %s in %s after an ambiguous create without replaying the POST", policyId, m.workspace)
	} else {
		if policyId == "" {
			return "", fmt.Errorf("creating CMS notification policy fixture %s returned no uuid", name)
		}
		if _, existed := baseline[policyId]; existed {
			return "", fmt.Errorf("creating CMS notification policy fixture %s returned pre-existing uuid %s", name, policyId)
		}
		t.Logf("created CMS notification policy fixture %s in %s, RequestId=%v", policyId, m.workspace, response["requestId"])
		register(policyId)
	}
	enableResponse, err := cmsAlertRuleV2FixtureRequest(t, "enabling CMS notification policy "+policyId, func() (map[string]interface{}, error) {
		return m.client.RoaPut("Cms", "2024-03-30", fmt.Sprintf("/api/eventbase/notify-policy/%s/enable", policyId), map[string]*string{
			"workspace": &m.workspace,
		}, nil, nil, true)
	})
	if err != nil {
		return "", fmt.Errorf("enabling CMS notification policy fixture %s: %w", policyId, err)
	}
	t.Logf("enabled CMS notification policy fixture %s in %s, RequestId=%v", policyId, m.workspace, enableResponse["requestId"])
	readResponse, err := m.client.RoaGet("Cms", "2024-03-30", "/api/eventbase/notify-policy", map[string]*string{
		"workspace": &m.workspace,
		"uuid":      &policyId,
	}, nil, nil)
	if err != nil {
		return "", fmt.Errorf("reading CMS notification policy fixture %s: %w", policyId, err)
	}
	readPolicy, _ := readResponse["notifyPolicy"].(map[string]interface{})
	enabled, _ := readPolicy["enabled"].(bool)
	subscription, _ := readPolicy["subscription"].(map[string]interface{})
	if fmt.Sprint(readPolicy["uuid"]) != policyId || fmt.Sprint(readPolicy["workspace"]) != m.workspace || !enabled {
		return "", fmt.Errorf("CMS notification policy fixture %s readback mismatch or not enabled", policyId)
	}
	if fmt.Sprint(subscription["subscribeLegacyEvent"]) != "true" {
		return "", fmt.Errorf("CMS notification policy fixture %s did not enable legacy event subscription", policyId)
	}
	t.Logf("verified CMS notification policy fixture %s in %s, RequestId=%v", policyId, m.workspace, readResponse["requestId"])
	return policyId, nil
}

func cmsAlertRuleV2FixtureIDs(ids ...string) string {
	encoded, _ := json.Marshal(ids)
	return string(encoded)
}

func (m *cmsAlertRuleV2NotificationFixtureManager) checkIDListed(t *testing.T, kind, path, idQuery, listKey, idKey, id string, workspaceScoped, wantPresent bool) error {
	seenItems := 0
	for pageNumber := 1; ; pageNumber++ {
		ids := cmsAlertRuleV2FixtureIDs(id)
		page := strconv.Itoa(pageNumber)
		pageSize := "100"
		query := map[string]*string{idQuery: &ids, "pageNumber": &page, "pageSize": &pageSize}
		if workspaceScoped {
			query["workspace"] = &m.workspace
		}
		response, err := cmsAlertRuleV2FixtureRequest(t, "reading CMS "+kind+" fixture "+id, func() (map[string]interface{}, error) {
			return m.client.RoaGet("Cms", "2024-03-30", path, query, nil, nil)
		})
		if err != nil {
			if !wantPresent && errs.NotFoundError(err) {
				return nil
			}
			return fmt.Errorf("reading CMS %s fixture %s: %w", kind, id, err)
		}
		listed := cmsAlertRuleV2FixtureListed(response, listKey, idKey, id)
		if listed {
			if !wantPresent {
				return fmt.Errorf("CMS %s fixture %s presence=true, want false", kind, id)
			}
			t.Logf("verified CMS %s fixture %s presence=true in %s, RequestId=%v", kind, id, m.workspace, response["requestId"])
			return nil
		}
		total, err := cmsAlertRuleV2FixtureTotal(response["total"])
		if err != nil {
			return fmt.Errorf("reading CMS %s fixture %s: %w", kind, id, err)
		}
		items, _ := response[listKey].([]interface{})
		seenItems += len(items)
		if len(items) == 0 || seenItems >= total {
			if wantPresent {
				return fmt.Errorf("CMS %s fixture %s presence=false, want true", kind, id)
			}
			t.Logf("verified CMS %s fixture %s absence across all pages in %s, RequestId=%v", kind, id, m.workspace, response["requestId"])
			return nil
		}
	}
}

func (m *cmsAlertRuleV2NotificationFixtureManager) removeIDListed(t *testing.T, kind, path, idQuery, listKey, idKey, id string, workspaceScoped bool, typeName string) func() error {
	return func() error {
		ids := cmsAlertRuleV2FixtureIDs(id)
		query := map[string]*string{idQuery: &ids}
		if typeName != "" {
			query["type"] = &typeName
		}
		response, err := cmsAlertRuleV2FixtureRequest(t, "deleting CMS "+kind+" fixture "+id, func() (map[string]interface{}, error) {
			return m.client.RoaDelete("Cms", "2024-03-30", path, query, nil, nil, true)
		})
		if err != nil && !errs.NotFoundError(err) {
			return fmt.Errorf("deleting CMS %s fixture %s: %w", kind, id, err)
		}
		if response != nil {
			t.Logf("deleted CMS %s fixture %s, RequestId=%v", kind, id, response["requestId"])
		}
		return m.checkIDListed(t, kind, path, idQuery, listKey, idKey, id, workspaceScoped, false)
	}
}

func (m *cmsAlertRuleV2NotificationFixtureManager) createAlertAction(t *testing.T, suffix string) (string, error) {
	name := m.prefix + "-action-" + suffix
	expectedID := name + "-id"
	register := func(actionId string) func() {
		return m.add(t, "alert action", actionId, m.removeIDListed(t, "alert action", "/alertActions", "alertActionIds", "alertActions", "alertActionId", actionId, false, ""))
	}
	if err := m.checkIDListed(t, "alert action", "/alertActions", "alertActionIds", "alertActions", "alertActionId", expectedID, false, false); err != nil {
		return "", fmt.Errorf("checking CMS alert action fixture %s before create: %w", expectedID, err)
	}
	var response map[string]interface{}
	actionId, err := cmsAlertRuleV2FixtureCreateWithID(expectedID, "alertActionId", register, func() error {
		return m.checkIDListed(t, "alert action", "/alertActions", "alertActionIds", "alertActions", "alertActionId", expectedID, false, true)
	}, func() (map[string]interface{}, error) {
		var err error
		response, err = m.client.RoaPost("Cms", "2024-03-30", "/alertAction", nil, nil, map[string]interface{}{
			"alertActionId":   expectedID,
			"type":            "WEBHOOK",
			"alertActionName": name,
			"webhookParam": map[string]interface{}{
				"method":      "POST",
				"url":         fmt.Sprintf("https://example.com/%s", name),
				"contentType": "JSON",
			},
		}, false)
		return response, err
	})
	if err != nil {
		return "", fmt.Errorf("creating CMS alert action fixture %s with pre-registered ID %s: %w", name, expectedID, err)
	}
	t.Logf("created CMS alert action fixture %s, RequestId=%v", actionId, response["requestId"])
	if err := m.checkIDListed(t, "alert action", "/alertActions", "alertActionIds", "alertActions", "alertActionId", actionId, false, true); err != nil {
		return "", err
	}
	return actionId, nil
}

func (m *cmsAlertRuleV2NotificationFixtureManager) createWebhook(t *testing.T, suffix string) (string, error) {
	name := m.prefix + "-webhook-" + suffix
	expectedID := name + "-id"
	register := func(webhookId string) func() {
		return m.add(t, "webhook", webhookId, m.removeIDListed(t, "webhook", "/webhooks", "webhookIds", "webhooks", "webhookId", webhookId, true, ""))
	}
	if err := m.checkIDListed(t, "webhook", "/webhooks", "webhookIds", "webhooks", "webhookId", expectedID, true, false); err != nil {
		return "", fmt.Errorf("checking CMS webhook fixture %s before create: %w", expectedID, err)
	}
	var response map[string]interface{}
	webhookId, err := cmsAlertRuleV2FixtureCreateWithID(expectedID, "alertWebhookId", register, func() error {
		return m.checkIDListed(t, "webhook", "/webhooks", "webhookIds", "webhooks", "webhookId", expectedID, true, true)
	}, func() (map[string]interface{}, error) {
		var err error
		response, err = m.client.RoaPost("Cms", "2024-03-30", "/webhook", nil, nil, map[string]interface{}{
			"webhookId":   expectedID,
			"name":        name,
			"url":         fmt.Sprintf("https://example.com/%s", name),
			"method":      "POST",
			"contentType": "JSON",
			"lang":        "en_US",
			"workspace":   m.workspace,
		}, false)
		return response, err
	})
	if err != nil {
		return "", fmt.Errorf("creating CMS webhook fixture %s with pre-registered ID %s: %w", name, expectedID, err)
	}
	t.Logf("created CMS webhook fixture %s in %s, RequestId=%v", webhookId, m.workspace, response["requestId"])
	if err := m.checkIDListed(t, "webhook", "/webhooks", "webhookIds", "webhooks", "webhookId", webhookId, true, true); err != nil {
		return "", err
	}
	return webhookId, nil
}

func (m *cmsAlertRuleV2NotificationFixtureManager) createRobot(t *testing.T, suffix, typeName, url string) (string, error) {
	name := m.prefix + "-robot-" + suffix
	expectedID := name + "-id"
	register := func(robotId string) func() {
		return m.add(t, "robot", robotId, m.removeIDListed(t, "robot", "/robots", "robotIds", "robots", "robotId", robotId, true, typeName))
	}
	if err := m.checkIDListed(t, "robot", "/robots", "robotIds", "robots", "robotId", expectedID, true, false); err != nil {
		return "", fmt.Errorf("checking CMS robot fixture %s before create: %w", expectedID, err)
	}
	var response map[string]interface{}
	robotId, err := cmsAlertRuleV2FixtureCreateWithID(expectedID, "alertRobotId", register, func() error {
		return m.checkIDListed(t, "robot", "/robots", "robotIds", "robots", "robotId", expectedID, true, true)
	}, func() (map[string]interface{}, error) {
		var err error
		response, err = m.client.RoaPost("Cms", "2024-03-30", "/robot", nil, nil, map[string]interface{}{
			"robotId":   expectedID,
			"name":      name,
			"type":      typeName,
			"url":       url,
			"lang":      "en_US",
			"workspace": m.workspace,
		}, false)
		return response, err
	})
	if err != nil {
		return "", fmt.Errorf("creating CMS robot fixture %s with pre-registered ID %s: %w", name, expectedID, err)
	}
	t.Logf("created CMS robot fixture %s in %s, RequestId=%v", robotId, m.workspace, response["requestId"])
	if err := m.checkIDListed(t, "robot", "/robots", "robotIds", "robots", "robotId", robotId, true, true); err != nil {
		return "", err
	}
	return robotId, nil
}

type cmsAlertRuleV2NotificationFixtureOptions struct {
	withPolicies bool
	alertActions int
	withChannels bool
}

func testAccCmsAlertRuleV2PrepareNotificationTargets(t *testing.T) resource.TestCheckFunc {
	return testAccCmsAlertRuleV2PrepareNotificationTargetOptions(t, cmsAlertRuleV2NotificationFixtureOptions{})
}

func testAccCmsAlertRuleV2PrepareNotificationPolicyTargets(t *testing.T) resource.TestCheckFunc {
	return testAccCmsAlertRuleV2PrepareNotificationTargetOptions(t, cmsAlertRuleV2NotificationFixtureOptions{withPolicies: true})
}

func testAccCmsAlertRuleV2PrepareNotificationActionTargets(t *testing.T, count int) resource.TestCheckFunc {
	return testAccCmsAlertRuleV2PrepareNotificationTargetOptions(t, cmsAlertRuleV2NotificationFixtureOptions{alertActions: count})
}

func testAccCmsAlertRuleV2PrepareNotificationChannelTargets(t *testing.T) resource.TestCheckFunc {
	return testAccCmsAlertRuleV2PrepareNotificationTargetOptions(t, cmsAlertRuleV2NotificationFixtureOptions{withChannels: true})
}

func testAccCmsAlertRuleV2PrepareNotificationTargetOptions(t *testing.T, options cmsAlertRuleV2NotificationFixtureOptions) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		workspace := os.Getenv("TF_VAR_cms_apm_workspace")
		if workspace == "" {
			rs, ok := s.RootModule().Resources["alicloud_cms_workspace.default"]
			if !ok || rs.Primary.ID == "" {
				return fmt.Errorf("CMS workspace dependency not found in state")
			}
			workspace = rs.Primary.ID
		}
		fixtureProvider := sdkv2.Provider()
		raw := sdkterraform.NewResourceConfigRaw(testAccCmsAlertRuleV2ProviderConfig())
		if diagnostics := fixtureProvider.Configure(context.Background(), raw); diagnostics.HasError() {
			return fmt.Errorf("configuring the provider for CMS notification fixtures: %v", diagnostics)
		}
		manager := &cmsAlertRuleV2NotificationFixtureManager{
			client:    fixtureProvider.Meta().(*client.AliyunClient),
			workspace: workspace,
			prefix:    fmt.Sprintf("tfaccntf%d", tfacctest.RandIntRange(1000000, 9999999)),
		}
		if _, loaded := cmsAlertRuleV2NotificationFixtureManagers.LoadOrStore(t, manager); loaded {
			return fmt.Errorf("CMS notification fixtures have already been prepared")
		}
		groupIds := make(map[string]string)
		for _, suffix := range []string{"default", "a", "b"} {
			contactId, err := manager.createContact(t, suffix)
			if err != nil {
				return err
			}
			contactPrefix := suffix + "_"
			if suffix == "default" {
				contactPrefix = ""
			}
			t.Setenv("TF_VAR_cms_contact_"+contactPrefix+"id", contactId)
			groupId, err := manager.createContactGroup(t, suffix, contactId)
			if err != nil {
				return err
			}
			groupIds[suffix] = groupId
			t.Setenv("TF_VAR_cms_notification_group_"+map[string]string{"default": "", "a": "a_", "b": "b_"}[suffix]+"id", groupId)
		}
		if options.withPolicies {
			for _, suffix := range []string{"default", "a"} {
				policyId, err := manager.createNotifyPolicy(t, suffix, groupIds["default"])
				if err != nil {
					return err
				}
				t.Setenv("TF_VAR_cms_notification_policy_"+map[string]string{"default": "", "a": "a_"}[suffix]+"id", policyId)
			}
		}
		for _, suffix := range []string{"default", "a", "b", "c", "d", "e", "f", "g", "h", "i"}[:options.alertActions] {
			actionId, err := manager.createAlertAction(t, suffix)
			if err != nil {
				return err
			}
			actionPrefix := suffix + "_"
			if suffix == "default" {
				actionPrefix = ""
			}
			t.Setenv("TF_VAR_cms_alert_action_"+actionPrefix+"id", actionId)
		}
		if options.withChannels {
			for _, suffix := range []string{"default", "a"} {
				webhookId, err := manager.createWebhook(t, suffix)
				if err != nil {
					return err
				}
				webhookPrefix := suffix + "_"
				if suffix == "default" {
					webhookPrefix = ""
				}
				t.Setenv("TF_VAR_cms_webhook_"+webhookPrefix+"id", webhookId)
			}
			robots := []struct {
				name     string
				typeName string
				url      string
			}{
				{name: "dingtalk", typeName: "DING", url: "https://oapi.dingtalk.com/robot/send?access_token=terraform-acc"},
				{name: "dingtalk_a", typeName: "DING", url: "https://oapi.dingtalk.com/robot/send?access_token=terraform-acc-a"},
				{name: "dingtalk_b", typeName: "DING", url: "https://oapi.dingtalk.com/robot/send?access_token=terraform-acc-b"},
				{name: "feishu", typeName: "FEISHU", url: "https://open.feishu.cn/open-apis/bot/v2/hook/terraform-acc"},
				{name: "feishu_a", typeName: "FEISHU", url: "https://open.feishu.cn/open-apis/bot/v2/hook/terraform-acc-a"},
				{name: "slack", typeName: "SLACK", url: "https://hooks.slack.com/services/terraform-acc"},
				{name: "slack_a", typeName: "SLACK", url: "https://hooks.slack.com/services/terraform-acc-a"},
				{name: "weixin", typeName: "WEIXIN", url: "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=terraform-acc"},
				{name: "weixin_a", typeName: "WEIXIN", url: "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=terraform-acc-a"},
				{name: "weixin_b", typeName: "WEIXIN", url: "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=terraform-acc-b"},
			}
			for _, robot := range robots {
				robotId, err := manager.createRobot(t, robot.name, robot.typeName, robot.url)
				if err != nil {
					return err
				}
				t.Setenv("TF_VAR_cms_robot_"+robot.name+"_id", robotId)
			}
		}
		return nil
	}
}

func testAccCmsAlertRuleV2CleanupNotificationTargets(t *testing.T) func() {
	return func() {
		value, ok := cmsAlertRuleV2NotificationFixtureManagers.Load(t)
		if !ok {
			return
		}
		if err := value.(*cmsAlertRuleV2NotificationFixtureManager).cleanup(); err != nil {
			t.Errorf("cleaning up CMS notification fixtures: %v", err)
		}
	}
}

const testAccCmsAlertRuleV2PrometheusInstanceDependencies = `
resource "alicloud_cms_prometheus_instance" "default" {
  prometheus_instance_name = "${var.name}-prom"
  workspace                = alicloud_cms_workspace.default.id
}
`

func testAccCmsAlertRuleV2CommonDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

variable "cms_dimension_a" {
  type = map(string)
  default = {
    instanceId = "i-a"
  }
}

variable "cms_dimension_b" {
  type = map(string)
  default = {
    instanceId = "i-b"
  }
}
%s
`, name, testAccCmsAlertRuleV2CommonDependencies())
}

func testAccCmsAlertRuleV2PrometheusDependence(name string) string {
	return testAccCmsAlertRuleV2CommonDependence(name) + testAccCmsAlertRuleV2PrometheusInstanceDependencies
}

func testAccCmsAlertRuleV2WebhookOrderDependence(name string) string {
	return testAccCmsAlertRuleV2CommonDependence(name)
}

func testAccCmsAlertRuleV2NotifyPolicyDependence(name string) string {
	return testAccCmsAlertRuleV2CommonDependence(name)
}

func testAccCmsAlertRuleV2PrometheusNotifyPolicyDependence(name string) string {
	return testAccCmsAlertRuleV2PrometheusDependence(name)
}

func testAccCmsAlertRuleV2ChannelDependence(name string) string {
	return testAccCmsAlertRuleV2PrometheusDependence(name)
}

func AlicloudCmsAlertRuleV2BasicDependence12929(name string) string {
	return testAccCmsAlertRuleV2WebhookOrderDependence(name)
}

func testAccCmsAlertRuleV2ObserveResourceGroupDependence(name string) string {
	return testAccCmsAlertRuleV2CommonDependence(name) + `
resource "alicloud_cms_monitor_group" "default" {
  monitor_group_name = var.name
}

resource "alicloud_cms_monitor_group" "a" {
  monitor_group_name = "${var.name}-a"
}
`
}

// Case resource_AlertRuleV2_IntegrationConfig_test 12939
func TestAccAliCloudCmsAlertRuleV2_basic12939(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12939)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12939)
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationActionTargets(t, 10),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type":        "PROMETHEUS",
							"instance_id": "${alicloud_cms_prometheus_instance.default.id}",
						},
					},
					"action_integration_config": []map[string]interface{}{
						{
							"actions": []string{
								"${var.cms_alert_action_id}", "${var.cms_alert_action_a_id}", "${var.cms_alert_action_b_id}"},
							"enabled": "true",
						},
					},
					"arms_integration_config": []map[string]interface{}{
						{
							"enabled": "true",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "up > 1",
						},
					},
					"display_name": "integration-config-roundtrip-test",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "integration-config-roundtrip-test",
						"enabled":      "true",
						"workspace":    name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"action_integration_config": []map[string]interface{}{
						{
							"actions": []string{
								"${var.cms_alert_action_c_id}"},
							"enabled": "false",
						},
					},
					"arms_integration_config": []map[string]interface{}{
						{
							"enabled": "false",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "up > 2",
						},
					},
					"display_name": "integration-config-roundtrip-test-s1",
					"enabled":      "false",
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "WARNING",
							"duration_secs": "120",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "integration-config-roundtrip-test-s1",
						"enabled":      "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"action_integration_config": []map[string]interface{}{
						{
							"actions": []string{
								"${var.cms_alert_action_d_id}", "${var.cms_alert_action_e_id}", "${var.cms_alert_action_f_id}"},
							"enabled": "true",
						},
					},
					"arms_integration_config": []map[string]interface{}{
						{
							"enabled": "true",
						},
					},
					"display_name": "integration-config-roundtrip-test-s2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "integration-config-roundtrip-test-s2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"action_integration_config": []map[string]interface{}{
						{
							"actions": []string{
								"${var.cms_alert_action_g_id}", "${var.cms_alert_action_h_id}", "${var.cms_alert_action_i_id}"},
							"enabled": "true",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "up > 1",
						},
					},
					"display_name": "integration-config-roundtrip-test-s3",
					"enabled":      "true",
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "integration-config-roundtrip-test-s3",
						"enabled":      "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"action_integration_config": []map[string]interface{}{
						{
							"actions": []string{},
							"enabled": "true",
						},
					},
					"display_name": "integration-config-roundtrip-test-s4-empty",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "integration-config-roundtrip-test-s4-empty",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"action_integration_config": []map[string]interface{}{
						{
							"actions": []string{},
							"enabled": "true",
						},
					},
					"display_name": "integration-config-roundtrip-test-s4-empty",
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12939 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12939(name string) string {
	return testAccCmsAlertRuleV2PrometheusDependence(name)
}

// Case resource_AlertRuleV2_Labels_Verify_test 12938
func TestAccAliCloudCmsAlertRuleV2_basic12938(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12938)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12938)
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type":        "PROMETHEUS",
							"instance_id": "${alicloud_cms_prometheus_instance.default.id}",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "up > 1",
						},
					},
					"annotations": map[string]interface{}{
						"\"summary\"":     "CPU usage high",
						"\"description\"": "Node CPU is above 90%",
					},
					"display_name": "cloudspec_labels_verify_test",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"labels": map[string]interface{}{
						"\"severity\"": "critical",
						"\"env\"":      "test",
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "cloudspec_labels_verify_test",
						"enabled":      "true",
						"workspace":    name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "up > 2",
						},
					},
					"annotations": map[string]interface{}{
						"\"summary\"":     "CPU usage updated",
						"\"description\"": "Updated CPU alert",
						"\"runbook\"":     "https://example.com",
					},
					"display_name": "cloudspec_labels_verify_test_updated",
					"labels": map[string]interface{}{
						"\"severity\"": "warning",
						"\"team\"":     "dev",
						"\"env\"":      "staging",
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "WARNING",
							"duration_secs": "120",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "cloudspec_labels_verify_test_updated",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "up > 2",
						},
					},
					"annotations": map[string]interface{}{
						"\"summary\"":     "CPU usage updated",
						"\"description\"": "Updated CPU alert",
						"\"runbook\"":     "https://example.com",
					},
					"display_name": "cloudspec_labels_verify_test_updated",
					"labels": map[string]interface{}{
						"\"severity\"": "warning",
						"\"team\"":     "dev",
						"\"env\"":      "staging",
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "WARNING",
							"duration_secs": "120",
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12938 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12938(name string) string {
	return testAccCmsAlertRuleV2PrometheusDependence(name)
}

// Case resource_AlertRuleV2_APM_Aggregate_test 12937
func TestAccAliCloudCmsAlertRuleV2_basic12937(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12937)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := testAccCmsAlertRuleV2ApmConfig(acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12937))
	var workspace string
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			workspace = testAccCmsAlertRuleV2PrepareApmServices(t, name)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "APM",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
							"type": "APM_MULTI_QUERY",
							"filter_list": []map[string]interface{}{
								{
									"type": "ALL",
									"key":  "rpc",
								},
								{
									"type":  "EQ",
									"value": "http",
									"key":   "rpcType",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
						},
					},
					"display_name": "regression-apm-aggregate",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":  "GT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "SUM",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "CRITICAL",
									"threshold": "1000",
								},
								{
									"severity":  "WARNING",
									"threshold": "500",
								},
							},
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						return testAccCheck(map[string]string{
							"display_name": "regression-apm-aggregate",
							"enabled":      "true",
							"workspace":    workspace,
						})(s)
					},
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
							"type": "APM_MULTI_QUERY",
							"filter_list": []map[string]interface{}{
								{
									"type": "ALL",
									"key":  "rpc",
								},
								{
									"type":  "EQ",
									"value": "http",
									"key":   "rpcType",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
						},
					},
					"display_name": "regression-apm-aggregate-max",
					"condition_config": []map[string]interface{}{
						{
							"operator":  "LT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "MAX",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "WARNING",
									"threshold": "200",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-apm-aggregate-max",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
							"type": "APM_MULTI_QUERY",
							"filter_list": []map[string]interface{}{
								{
									"type": "ALL",
									"key":  "rpc",
								},
								{
									"type":  "EQ",
									"value": "http",
									"key":   "rpcType",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
						},
					},
					"display_name": "regression-apm-aggregate-p50",
					"condition_config": []map[string]interface{}{
						{
							"operator":  "GT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "P50",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "INFO",
									"threshold": "50",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-apm-aggregate-p50",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc"},
									"window_secs": "60",
								},
							},
							"type": "APM_MULTI_QUERY",
							"filter_list": []map[string]interface{}{
								{
									"type": "ALL",
									"key":  "rpc",
								},
								{
									"type":  "EQ",
									"value": "http",
									"key":   "rpcType",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
						},
					},
					"display_name": "regression-apm-aggregate-p75",
					"condition_config": []map[string]interface{}{
						{
							"operator":  "GT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "P75",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "ERROR",
									"threshold": "75",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-apm-aggregate-p75",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
							"type": "APM_MULTI_QUERY",
							"filter_list": []map[string]interface{}{
								{
									"type": "ALL",
									"key":  "rpc",
								},
								{
									"type":  "EQ",
									"value": "http",
									"key":   "rpcType",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
						},
					},
					"display_name": "regression-apm-aggregate-p90",
					"condition_config": []map[string]interface{}{
						{
							"operator":  "LT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "P90",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "WARNING",
									"threshold": "90",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-apm-aggregate-p90",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
							"type": "APM_MULTI_QUERY",
							"filter_list": []map[string]interface{}{
								{
									"type": "ALL",
									"key":  "rpc",
								},
								{
									"type":  "EQ",
									"value": "http",
									"key":   "rpcType",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
						},
					},
					"display_name": "regression-apm-aggregate-p99",
					"enabled":      "false",
					"condition_config": []map[string]interface{}{
						{
							"operator":  "GT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "P99",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "CRITICAL",
									"threshold": "99",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-apm-aggregate-p99",
						"enabled":      "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
							"type": "APM_MULTI_QUERY",
							"filter_list": []map[string]interface{}{
								{
									"type": "ALL",
									"key":  "rpc",
								},
								{
									"type":  "EQ",
									"value": "http",
									"key":   "rpcType",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
						},
					},
					"display_name": "regression-apm-aggregate-p99",
					"enabled":      "false",
					"condition_config": []map[string]interface{}{
						{
							"operator":  "GT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "P99",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "CRITICAL",
									"threshold": "99",
								},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12937 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12937(name string) string {
	return testAccCmsAlertRuleV2CommonDependence(name)
}

// Case resource_AlertRuleV2_QueryConfig_Advanced_test 12936
func TestAccAliCloudCmsAlertRuleV2_basic12936(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12936)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12936)
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "UMODEL",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"entity_filters": []map[string]interface{}{
								{
									"operator": "=",
									"field":    "regionId",
									"value":    "cn-hangzhou",
								},
								{
									"operator": "=",
									"field":    "instanceId",
									"value":    "i-bp1abc123def",
								},
							},
							"metric":      "request_count",
							"metric_set":  "apm.metric.apm.service",
							"window_secs": "60",
							"aggregate":   "AVG",
							"entity_fields": []map[string]interface{}{
								{
									"field": "name",
									"value": "my-instance",
								},
							},
						},
					},
					"display_name": "regression-queryconfig-advanced",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GT",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
							"threshold":     "90",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-queryconfig-advanced",
						"enabled":      "true",
						"workspace":    name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"entity_filters": []map[string]interface{}{
								{
									"operator": "=",
									"field":    "regionId",
									"value":    "cn-shanghai",
								},
								{
									"operator": "=",
									"field":    "instanceId",
									"value":    "i-bp2ghi456jkl",
								},
								{
									"operator": "=",
									"field":    "status",
									"value":    "Running",
								},
							},
							"metric":      "request_count",
							"metric_set":  "apm.metric.apm.service",
							"window_secs": "60",
							"aggregate":   "AVG",
							"entity_fields": []map[string]interface{}{
								{
									"field": "name",
									"value": "my-ecs-instance",
								},
								{
									"field": "hostName",
									"value": "web-server-01",
								},
							},
						},
					},
					"display_name": "regression-queryconfig-advanced-updated",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GT",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "WARNING",
							"duration_secs": "120",
							"threshold":     "95",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-queryconfig-advanced-updated",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"entity_filters": []map[string]interface{}{
								{
									"operator": "=",
									"field":    "regionId",
									"value":    "cn-shanghai",
								},
								{
									"operator": "=",
									"field":    "instanceId",
									"value":    "i-bp2ghi456jkl",
								},
								{
									"operator": "=",
									"field":    "status",
									"value":    "Running",
								},
							},
							"metric":      "request_count",
							"metric_set":  "apm.metric.apm.service",
							"window_secs": "60",
							"aggregate":   "AVG",
							"entity_fields": []map[string]interface{}{
								{
									"field": "name",
									"value": "my-ecs-instance",
								},
								{
									"field": "hostName",
									"value": "web-server-01",
								},
							},
						},
					},
					"display_name": "regression-queryconfig-advanced-updated",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GT",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "WARNING",
							"duration_secs": "120",
							"threshold":     "95",
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12936 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12936(name string) string {
	return testAccCmsAlertRuleV2CommonDependence(name)
}

// Case resource_AlertRuleV2_APM_CompareList_test 12935
func TestAccAliCloudCmsAlertRuleV2_basic12935(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12935)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := testAccCmsAlertRuleV2ApmConfig(acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12935))
	var workspace string
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			workspace = testAccCmsAlertRuleV2PrepareApmServices(t, name)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "APM",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
							"type": "APM_MULTI_QUERY",
							"filter_list": []map[string]interface{}{
								{
									"type": "ALL",
									"key":  "rpc",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
						},
					},
					"display_name": "regression-apm-comparelist",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"compare_list": []map[string]interface{}{
								{
									"operator":       "GT",
									"aggregate":      "AVG",
									"yoy_time_value": "1",
									"threshold":      "80",
									"yoy_time_unit":  "hour",
								},
							},
							"type":     "APM_COMPOSITE_CONDITION",
							"severity": "CRITICAL",
							"relation": "OR",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						return testAccCheck(map[string]string{
							"display_name": "regression-apm-comparelist",
							"enabled":      "true",
							"workspace":    workspace,
						})(s)
					},
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "regression-apm-comparelist-updated",
					"condition_config": []map[string]interface{}{
						{
							"compare_list": []map[string]interface{}{
								{
									"operator":       "GT",
									"aggregate":      "P99",
									"yoy_time_value": "24",
									"threshold":      "95",
									"yoy_time_unit":  "hour",
								},
							},
							"type":     "APM_COMPOSITE_CONDITION",
							"severity": "CRITICAL",
							"relation": "AND",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-apm-comparelist-updated",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "regression-apm-comparelist-updated",
					"condition_config": []map[string]interface{}{
						{
							"compare_list": []map[string]interface{}{
								{
									"operator":       "GT",
									"aggregate":      "P99",
									"yoy_time_value": "24",
									"threshold":      "95",
									"yoy_time_unit":  "hour",
								},
							},
							"type":     "APM_COMPOSITE_CONDITION",
							"severity": "CRITICAL",
							"relation": "AND",
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12935 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12935(name string) string {
	return testAccCmsAlertRuleV2CommonDependence(name)
}

// Case resource_AlertRuleV2_APM_Operator_test 12934
func TestAccAliCloudCmsAlertRuleV2_basic12934(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12934)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := testAccCmsAlertRuleV2ApmConfig(acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12934))
	var workspace string
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			workspace = testAccCmsAlertRuleV2PrepareApmServices(t, name)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "APM",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
							"type": "APM_MULTI_QUERY",
							"filter_list": []map[string]interface{}{
								{
									"type": "ALL",
									"key":  "rpc",
								},
								{
									"type":  "EQ",
									"value": "http",
									"key":   "rpcType",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
						},
					},
					"display_name": "regression-apm-operator",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":  "GT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "COUNT",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "CRITICAL",
									"threshold": "1000",
								},
								{
									"severity":  "WARNING",
									"threshold": "500",
								},
							},
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						return testAccCheck(map[string]string{
							"display_name": "regression-apm-operator",
							"enabled":      "true",
							"workspace":    workspace,
						})(s)
					},
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"display_name": "regression-apm-operator-gte",
					"condition_config": []map[string]interface{}{
						{
							"operator":  "GT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "MIN",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "WARNING",
									"threshold": "800",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-apm-operator-gte",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"display_name": "regression-apm-operator-lt",
					"condition_config": []map[string]interface{}{
						{
							"operator":  "LT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "CONTINUES",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "INFO",
									"threshold": "10",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-apm-operator-lt",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "regression-apm-operator-lte",
					"condition_config": []map[string]interface{}{
						{
							"operator":  "LT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "COUNT",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "WARNING",
									"threshold": "20",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-apm-operator-lte",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "regression-apm-operator-eq",
					"condition_config": []map[string]interface{}{
						{
							"operator":  "EQ",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "MIN",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "ERROR",
									"threshold": "0",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-apm-operator-eq",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"display_name": "regression-apm-operator-ne",
					"enabled":      "false",
					"condition_config": []map[string]interface{}{
						{
							"operator":  "NE",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "CONTINUES",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "CRITICAL",
									"threshold": "999",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-apm-operator-ne",
						"enabled":      "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"display_name": "regression-apm-operator-ne",
					"enabled":      "false",
					"condition_config": []map[string]interface{}{
						{
							"operator":  "NE",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "CONTINUES",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "CRITICAL",
									"threshold": "999",
								},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12934 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12934(name string) string {
	return testAccCmsAlertRuleV2CommonDependence(name)
}

// Case resource_AlertRuleV2_Prometheus_Basic_test 12933
func TestAccAliCloudCmsAlertRuleV2_basic12933(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12933)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12933)
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type":        "PROMETHEUS",
							"instance_id": "${alicloud_cms_prometheus_instance.default.id}",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "up > 1",
						},
					},
					"display_name": "regression-basic-prometheus",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-basic-prometheus",
						"enabled":      "true",
						"workspace":    name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "up > 2",
						},
					},
					"display_name": "regression-basic-prometheus-updated",
					"enabled":      "false",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "WARNING",
							"duration_secs": "120",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-basic-prometheus-updated",
						"enabled":      "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "up > 2",
						},
					},
					"display_name": "regression-basic-prometheus-updated",
					"enabled":      "false",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "WARNING",
							"duration_secs": "120",
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12933 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12933(name string) string {
	return testAccCmsAlertRuleV2PrometheusDependence(name)
}

// Case resource_AlertRuleV2_SimpleEscalation_test 12932
func TestAccAliCloudCmsAlertRuleV2_basic12932(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12932)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12932)
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "UMODEL",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"metric_set":    "apm.metric.apm.service",
							"window_secs":   "60",
							"aggregate":     "AVG",
						},
					},
					"display_name": "regression-umodel-simple-escalation",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GE",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "WARNING",
							"duration_secs": "120",
							"threshold":     "20",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-umodel-simple-escalation",
						"enabled":      "true",
						"workspace":    name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "regression-umodel-simple-escalation-updated",
					"condition_config": []map[string]interface{}{
						{
							"operator":      "LE",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "180",
							"threshold":     "90",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-umodel-simple-escalation-updated",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "regression-umodel-simple-escalation-updated",
					"condition_config": []map[string]interface{}{
						{
							"operator":      "LE",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "180",
							"threshold":     "90",
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12932 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12932(name string) string {
	return testAccCmsAlertRuleV2CommonDependence(name)
}

// Case resource_AlertRuleV2_ExpressEscalation_test 12931
func TestAccAliCloudCmsAlertRuleV2_basic12931(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12931)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12931)
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type":        "PROMETHEUS",
							"instance_id": "${alicloud_cms_prometheus_instance.default.id}",
							"region_id":   testAccCmsAlertRuleV2Region(),
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "node_memory_MemAvailable_bytes / node_memory_MemTotal_bytes < 0.2",
						},
					},
					"display_name": "regression-prom-express-escalation",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-prom-express-escalation",
						"enabled":      "true",
						"workspace":    name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "node_memory_MemAvailable_bytes / node_memory_MemTotal_bytes < 0.1",
						},
					},
					"display_name": "regression-prom-express-escalation-updated",
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "WARNING",
							"duration_secs": "120",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-prom-express-escalation-updated",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "node_memory_MemAvailable_bytes / node_memory_MemTotal_bytes < 0.1",
						},
					},
					"display_name": "regression-prom-express-escalation-updated",
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "WARNING",
							"duration_secs": "120",
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12931 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12931(name string) string {
	return testAccCmsAlertRuleV2PrometheusDependence(name)
}

// Case resource_AlertRuleV2_APM_Simple_test 12930
func TestAccAliCloudCmsAlertRuleV2_basic12930(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12930)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := testAccCmsAlertRuleV2ApmConfig(acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12930))
	var workspace string
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			workspace = testAccCmsAlertRuleV2PrepareApmServices(t, name)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "APM",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.status.count",
									"group_by": []string{
										"rpc", "status"},
									"window_secs": "60",
								},
							},
							"type": "APM_MULTI_QUERY",
							"filter_list": []map[string]interface{}{
								{
									"type":  "EQ",
									"value": "500",
									"key":   "status",
								},
								{
									"type":  "NE",
									"value": "/health",
									"key":   "rpc",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
						},
					},
					"display_name": "regression-apm-simple-8",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":  "GT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "AVG",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "CRITICAL",
									"threshold": "1000",
								},
								{
									"severity":  "WARNING",
									"threshold": "500",
								},
							},
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						return testAccCheck(map[string]string{
							"display_name": "regression-apm-simple-8",
							"enabled":      "true",
							"workspace":    workspace,
						})(s)
					},
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "120",
								},
							},
							"type": "APM_MULTI_QUERY",
							"filter_list": []map[string]interface{}{
								{
									"type":  "EQ",
									"value": "POST",
									"key":   "rpcType",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}", "${var.cms_apm_service_id_c}"},
						},
					},
					"display_name": "regression-apm-simple-8-modified",
					"condition_config": []map[string]interface{}{
						{
							"operator":  "GT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "AVG",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "WARNING",
									"threshold": "50",
								},
								{
									"severity":  "INFO",
									"threshold": "30",
								},
								{
									"severity":  "ERROR",
									"threshold": "80",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-apm-simple-8-modified",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpcType"},
									"window_secs": "120",
								},
							},
							"type": "APM_MULTI_QUERY",
							"filter_list": []map[string]interface{}{
								{
									"type":  "EQ",
									"value": "POST",
									"key":   "rpcType",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id}"},
						},
					},
					"display_name": "regression-apm-simple-8-modified-2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-apm-simple-8-modified-2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc"},
									"window_secs": "120",
								},
							},
							"type": "APM_MULTI_QUERY",
							"filter_list": []map[string]interface{}{
								{
									"type":  "EQ",
									"value": "POST",
									"key":   "rpcType",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
						},
					},
					"display_name": "regression-apm-simple-8-modified-3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-apm-simple-8-modified-3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by":     []string{},
									"window_secs":  "120",
								},
							},
							"type": "APM_MULTI_QUERY",
							"filter_list": []map[string]interface{}{
								{
									"type":  "EQ",
									"value": "POST",
									"key":   "rpcType",
								},
							},
							"service_id_list": []string{},
						},
					},
					"display_name": "regression-apm-simple-8-modified-4-empty",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-apm-simple-8-modified-4-empty",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by":     []string{},
									"window_secs":  "120",
								},
							},
							"type": "APM_MULTI_QUERY",
							"filter_list": []map[string]interface{}{
								{
									"type":  "EQ",
									"value": "POST",
									"key":   "rpcType",
								},
							},
							"service_id_list": []string{},
						},
					},
					"display_name": "regression-apm-simple-8-modified-4-empty",
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12930 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12930(name string) string {
	return testAccCmsAlertRuleV2CommonDependence(name)
}

// Case resource_AlertRuleV2_APM_YOY_test 12918
func TestAccAliCloudCmsAlertRuleV2_basic12918(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12918)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := testAccCmsAlertRuleV2ApmConfig(acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12918))
	var workspace string
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			workspace = testAccCmsAlertRuleV2PrepareApmServices(t, name)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "APM",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
							"type": "APM_MULTI_QUERY",
							"filter_list": []map[string]interface{}{
								{
									"type": "ALL",
									"key":  "rpc",
								},
								{
									"type":  "NE",
									"value": "internal",
									"key":   "rpcType",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
						},
					},
					"display_name": "regression-apm-yoy",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":       "YOY_UP",
							"type":           "APM_SIMPLE_CONDITION",
							"aggregate":      "AVG",
							"yoy_time_value": "5",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "CRITICAL",
									"threshold": "30",
								},
							},
							"yoy_time_unit": "minute",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						return testAccCheck(map[string]string{
							"display_name": "regression-apm-yoy",
							"enabled":      "true",
							"workspace":    workspace,
						})(s)
					},
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
							"type": "APM_MULTI_QUERY",
							"filter_list": []map[string]interface{}{
								{
									"type": "ALL",
									"key":  "rpc",
								},
								{
									"type":  "NE",
									"value": "internal",
									"key":   "rpcType",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id_b}", "${var.cms_apm_service_id_c}", "${var.cms_apm_service_id}"},
						},
					},
					"display_name": "regression-apm-yoy-week",
					"condition_config": []map[string]interface{}{
						{
							"operator":       "YOY_DOWN",
							"type":           "APM_SIMPLE_CONDITION",
							"aggregate":      "SUM",
							"yoy_time_value": "2",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "WARNING",
									"threshold": "20",
								},
							},
							"yoy_time_unit": "week",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-apm-yoy-week",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
							"type": "APM_MULTI_QUERY",
							"filter_list": []map[string]interface{}{
								{
									"type": "ALL",
									"key":  "rpc",
								},
								{
									"type":  "NE",
									"value": "internal",
									"key":   "rpcType",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
						},
					},
					"display_name": "regression-apm-yoy-month",
					"enabled":      "false",
					"condition_config": []map[string]interface{}{
						{
							"operator":       "YOY_UP",
							"type":           "APM_SIMPLE_CONDITION",
							"aggregate":      "MAX",
							"yoy_time_value": "1",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "ERROR",
									"threshold": "50",
								},
							},
							"yoy_time_unit": "month",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-apm-yoy-month",
						"enabled":      "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
							"type": "APM_MULTI_QUERY",
							"filter_list": []map[string]interface{}{
								{
									"type": "ALL",
									"key":  "rpc",
								},
								{
									"type":  "NE",
									"value": "internal",
									"key":   "rpcType",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
						},
					},
					"display_name": "regression-apm-yoy-month",
					"enabled":      "false",
					"condition_config": []map[string]interface{}{
						{
							"operator":       "YOY_UP",
							"type":           "APM_SIMPLE_CONDITION",
							"aggregate":      "MAX",
							"yoy_time_value": "1",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "ERROR",
									"threshold": "50",
								},
							},
							"yoy_time_unit": "month",
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12918 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12918(name string) string {
	return testAccCmsAlertRuleV2CommonDependence(name)
}

// Case resource_AlertRuleV2_Prometheus_Rich_test 12928
func TestAccAliCloudCmsAlertRuleV2_basic12928(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12928)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12928)
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content_template": "告警：$${alertName} 触发",
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type":        "PROMETHEUS",
							"instance_id": "${alicloud_cms_prometheus_instance.default.id}",
							"region_id":   testAccCmsAlertRuleV2Region(),
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "rate(http_requests_total[5m]) > 100",
						},
					},
					"display_name": "regression-enriched-1",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"utc_offset": "+08:00",
							"type":       "DIRECT_NOTIFY",
							"active_days": []string{
								"1", "2", "3", "4", "5", "6", "7"},
							"active_end_time":   "23:59",
							"silence_time_secs": "86400",
							"active_start_time": "00:00",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}", "${var.cms_notification_group_a_id}", "${var.cms_notification_group_b_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"content_template": acctest.CHECKSET,
						"display_name":     "regression-enriched-1",
						"enabled":          "true",
						"workspace":        name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content_template": "更新告警：$${alertName}",
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "rate(http_requests_total[5m]) > 200",
						},
					},
					"display_name": "regression-enriched-1-updated",
					"notify_config": []map[string]interface{}{
						{
							"utc_offset": "+08:00",
							"type":       "DIRECT_NOTIFY",
							"active_days": []string{
								"1", "2", "3", "4", "5"},
							"active_end_time":   "18:00",
							"silence_time_secs": "43200",
							"active_start_time": "09:00",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "WARNING",
							"duration_secs": "120",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"content_template": acctest.CHECKSET,
						"display_name":     "regression-enriched-1-updated",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "regression-enriched-1-m2",
					"notify_config": []map[string]interface{}{
						{
							"utc_offset": "+08:00",
							"type":       "DIRECT_NOTIFY",
							"active_days": []string{
								"1", "2", "3", "4", "5"},
							"active_end_time":   "18:00",
							"silence_time_secs": "43200",
							"active_start_time": "09:00",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}", "${var.cms_notification_group_a_id}", "${var.cms_notification_group_b_id}"},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-enriched-1-m2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "regression-enriched-1-m3",
					"notify_config": []map[string]interface{}{
						{
							"utc_offset": "+08:00",
							"type":       "DIRECT_NOTIFY",
							"active_days": []string{
								"1", "2", "3", "4", "5"},
							"active_end_time":   "18:00",
							"silence_time_secs": "43200",
							"active_start_time": "09:00",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}", "${var.cms_notification_group_a_id}"},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-enriched-1-m3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "regression-enriched-1-m4",
					"notify_config": []map[string]interface{}{
						{
							"utc_offset": "+08:00",
							"type":       "DIRECT_NOTIFY",
							"active_days": []string{
								"1", "2", "3", "4", "5"},
							"active_end_time":   "18:00",
							"silence_time_secs": "43200",
							"active_start_time": "09:00",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-enriched-1-m4",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "regression-enriched-1-m4",
					"notify_config": []map[string]interface{}{
						{
							"utc_offset": "+08:00",
							"type":       "DIRECT_NOTIFY",
							"active_days": []string{
								"1", "2", "3", "4", "5"},
							"active_end_time":   "18:00",
							"silence_time_secs": "43200",
							"active_start_time": "09:00",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12928 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12928(name string) string {
	return testAccCmsAlertRuleV2PrometheusDependence(name)
}

// Case resource_AlertRuleV2_lifecycle_test 12927
func TestAccAliCloudCmsAlertRuleV2_basic12927(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12927)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12927)
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationActionTargets(t, 1),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content_template": "alert triggered on $${metric}",
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "UMODEL",
						},
					},
					"action_integration_config": []map[string]interface{}{
						{
							"enabled": "false",
						},
					},
					"arms_integration_config": []map[string]interface{}{
						{
							"enabled": "false",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"metric_set":    "apm.metric.apm.service",
							"window_secs":   "60",
							"aggregate":     "AVG",
						},
					},
					"display_name": "cspec-lifecycle-test-rule",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GT",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
							"threshold":     "90",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"content_template": acctest.CHECKSET,
						"display_name":     "cspec-lifecycle-test-rule",
						"enabled":          "true",
						"workspace":        name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content_template": "alert updated on $${metric}",
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"action_integration_config": []map[string]interface{}{
						{
							"actions": []string{
								"${var.cms_alert_action_id}"},
							"enabled": "true",
						},
					},
					"arms_integration_config": []map[string]interface{}{
						{
							"enabled": "true",
						},
					},
					"display_name": "cspec-lifecycle-test-rule-updated",
					"enabled":      "false",
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GT",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "120",
							"threshold":     "95",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"content_template": acctest.CHECKSET,
						"display_name":     "cspec-lifecycle-test-rule-updated",
						"enabled":          "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content_template": "alert updated on $${metric}",
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"action_integration_config": []map[string]interface{}{
						{
							"actions": []string{
								"${var.cms_alert_action_id}"},
							"enabled": "true",
						},
					},
					"arms_integration_config": []map[string]interface{}{
						{
							"enabled": "true",
						},
					},
					"display_name": "cspec-lifecycle-test-rule-updated",
					"enabled":      "false",
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GT",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "120",
							"threshold":     "95",
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12927 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12927(name string) string {
	return testAccCmsAlertRuleV2CommonDependence(name)
}

// Case resource_AlertRuleV2_Prometheus_NotifyStrategies_test 12926
func TestAccAliCloudCmsAlertRuleV2_basic12926(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12926)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12926)
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationPolicyTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type":        "PROMETHEUS",
							"instance_id": "${alicloud_cms_prometheus_instance.default.id}",
							"region_id":   testAccCmsAlertRuleV2Region(),
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "up > 1",
						},
					},
					"display_name": "regression-notify-strategies",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "NOTIFY_POLICY",
							"notify_strategies": []string{
								"${var.cms_notification_policy_id}"},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-notify-strategies",
						"enabled":      "true",
						"workspace":    name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "up > 2",
						},
					},
					"display_name": "regression-notify-strategies-m1",
					"notify_config": []map[string]interface{}{
						{
							"type": "NOTIFY_POLICY",
							"notify_strategies": []string{
								"${var.cms_notification_policy_a_id}"},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "WARNING",
							"duration_secs": "120",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-notify-strategies-m1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "regression-notify-strategies-m2",
					"notify_config": []map[string]interface{}{
						{
							"type": "NOTIFY_POLICY",
							"notify_strategies": []string{
								"${var.cms_notification_policy_id}"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-notify-strategies-m2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "regression-notify-strategies-m3",
					"notify_config": []map[string]interface{}{
						{
							"type": "NOTIFY_POLICY",
							"notify_strategies": []string{
								"${var.cms_notification_policy_a_id}"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-notify-strategies-m3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "regression-notify-strategies-m4",
					"notify_config": []map[string]interface{}{
						{
							"type":              "NOTIFY_POLICY",
							"notify_strategies": []string{},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-notify-strategies-m4",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "regression-notify-strategies-m4",
					"notify_config": []map[string]interface{}{
						{
							"type":              "NOTIFY_POLICY",
							"notify_strategies": []string{},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12926 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12926(name string) string {
	return testAccCmsAlertRuleV2PrometheusNotifyPolicyDependence(name)
}

// Case delete_minimal 12925
func TestAccAliCloudCmsAlertRuleV2_basic12925(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12925)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12925)
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content_template": "minimal delete test",
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "UMODEL",
						},
					},
					"action_integration_config": []map[string]interface{}{
						{
							"enabled": "false",
						},
					},
					"arms_integration_config": []map[string]interface{}{
						{
							"enabled": "false",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"metric_set":    "apm.metric.apm.service",
							"window_secs":   "60",
							"aggregate":     "AVG",
						},
					},
					"display_name": "cspec-delete-minimal-test",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GT",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
							"threshold":     "90",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"content_template": "minimal delete test",
						"display_name":     "cspec-delete-minimal-test",
						"enabled":          "true",
						"workspace":        name,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content_template": "minimal delete test",
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "UMODEL",
						},
					},
					"action_integration_config": []map[string]interface{}{
						{
							"enabled": "false",
						},
					},
					"arms_integration_config": []map[string]interface{}{
						{
							"enabled": "false",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"metric_set":    "apm.metric.apm.service",
							"window_secs":   "60",
							"aggregate":     "AVG",
						},
					},
					"display_name": "cspec-delete-minimal-test",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GT",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
							"threshold":     "90",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12925 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12925(name string) string {
	return testAccCmsAlertRuleV2PrometheusDependence(name)
}

// Case resource_AlertRuleV2_Prometheus_Array_test 12924
func TestAccAliCloudCmsAlertRuleV2_basic12924(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12924)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12924)
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type":        "PROMETHEUS",
							"instance_id": "${alicloud_cms_prometheus_instance.default.id}",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "up > 1",
						},
					},
					"display_name": "regression-severity-array",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"utc_offset": "+08:00",
							"type":       "DIRECT_NOTIFY",
							"active_days": []string{
								"1", "2", "3", "4", "5", "6", "7"},
							"active_end_time":   "23:59",
							"active_start_time": "00:00",
							"silence_time_secs": "86400",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}", "${var.cms_notification_group_a_id}", "${var.cms_notification_group_b_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "INFO",
							"duration_secs": "60",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-severity-array",
						"enabled":      "true",
						"workspace":    name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "up > 2",
						},
					},
					"display_name": "regression-severity-array-updated",
					"notify_config": []map[string]interface{}{
						{
							"utc_offset": "+08:00",
							"type":       "DIRECT_NOTIFY",
							"active_days": []string{
								"1", "2", "3", "5", "6", "7"},
							"active_end_time":   "20:00",
							"active_start_time": "08:00",
							"silence_time_secs": "43200",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}", "${var.cms_notification_group_a_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "ERROR",
							"duration_secs": "120",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-severity-array-updated",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "up > 2",
						},
					},
					"display_name": "regression-severity-array-updated",
					"notify_config": []map[string]interface{}{
						{
							"utc_offset": "+08:00",
							"type":       "DIRECT_NOTIFY",
							"active_days": []string{
								"1", "2", "3", "5", "6", "7"},
							"active_end_time":   "20:00",
							"active_start_time": "08:00",
							"silence_time_secs": "43200",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}", "${var.cms_notification_group_a_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "ERROR",
							"duration_secs": "120",
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12924 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12924(name string) string {
	return testAccCmsAlertRuleV2PrometheusDependence(name)
}

// Case resource_AlertRuleV2_NotifyChannels_test 12923
func TestAccAliCloudCmsAlertRuleV2_basic12923(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12923)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12923)
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationChannelTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type":        "PROMETHEUS",
							"instance_id": "${alicloud_cms_prometheus_instance.default.id}",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "up == 0",
						},
					},
					"display_name": "regression-notify-channels",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"utc_offset": "+08:00",
							"type":       "DIRECT_NOTIFY",
							"active_days": []string{
								"1", "3", "5"},
							"active_end_time":   "23:59",
							"silence_time_secs": "86400",
							"active_start_time": "00:00",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}", "${var.cms_notification_group_a_id}"},
								},
								{
									"type": "DINGTALK",
									"identifiers": []string{
										"${var.cms_robot_dingtalk_id}", "${var.cms_robot_dingtalk_a_id}"},
								},
								{
									"type": "WEBHOOK",
									"identifiers": []string{
										"${var.cms_webhook_id}", "${var.cms_webhook_a_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-notify-channels",
						"enabled":      "true",
						"workspace":    name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "regression-notify-channels-m1",
					"notify_config": []map[string]interface{}{
						{
							"utc_offset": "+08:00",
							"type":       "DIRECT_NOTIFY",
							"active_days": []string{
								"1", "2", "3", "4", "5", "6", "7"},
							"active_end_time":   "23:59",
							"silence_time_secs": "86400",
							"active_start_time": "00:00",
							"channels": []map[string]interface{}{
								{
									"type": "CONTACT",
									"identifiers": []string{
										"${var.cms_contact_id}", "${var.cms_contact_a_id}", "${var.cms_contact_b_id}"},
								},
								{
									"type": "FEISHU",
									"identifiers": []string{
										"${var.cms_robot_feishu_id}", "${var.cms_robot_feishu_a_id}"},
								},
								{
									"type": "SLACK",
									"identifiers": []string{
										"${var.cms_robot_slack_id}", "${var.cms_robot_slack_a_id}"},
								},
								{
									"type": "WEIXIN",
									"identifiers": []string{
										"${var.cms_robot_weixin_id}", "${var.cms_robot_weixin_a_id}"},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-notify-channels-m1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"display_name": "regression-notify-channels-m2",
					"notify_config": []map[string]interface{}{
						{
							"utc_offset": "+08:00",
							"type":       "DIRECT_NOTIFY",
							"active_days": []string{
								"2", "4", "6"},
							"active_end_time":   "20:00",
							"silence_time_secs": "43200",
							"active_start_time": "08:00",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}", "${var.cms_notification_group_a_id}", "${var.cms_notification_group_b_id}"},
								},
								{
									"type": "DINGTALK",
									"identifiers": []string{
										"${var.cms_robot_dingtalk_id}", "${var.cms_robot_dingtalk_a_id}", "${var.cms_robot_dingtalk_b_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "WARNING",
							"duration_secs": "120",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-notify-channels-m2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"display_name": "regression-notify-channels-m3",
					"notify_config": []map[string]interface{}{
						{
							"utc_offset": "+08:00",
							"type":       "DIRECT_NOTIFY",
							"active_days": []string{
								"1", "2", "3", "4", "5"},
							"active_end_time":   "18:00",
							"silence_time_secs": "86400",
							"active_start_time": "09:00",
							"channels": []map[string]interface{}{
								{
									"type": "CONTACT",
									"identifiers": []string{
										"${var.cms_contact_id}", "${var.cms_contact_a_id}"},
								},
								{
									"type": "WEBHOOK",
									"identifiers": []string{
										"${var.cms_webhook_id}", "${var.cms_webhook_a_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-notify-channels-m3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "regression-notify-channels-m4",
					"notify_config": []map[string]interface{}{
						{
							"utc_offset": "+08:00",
							"type":       "DIRECT_NOTIFY",
							"active_days": []string{
								"1", "2", "3", "4", "5", "6", "7"},
							"active_end_time":   "23:59",
							"silence_time_secs": "86400",
							"active_start_time": "00:00",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}", "${var.cms_notification_group_a_id}"},
								},
								{
									"type": "DINGTALK",
									"identifiers": []string{
										"${var.cms_robot_dingtalk_id}", "${var.cms_robot_dingtalk_a_id}"},
								},
								{
									"type": "FEISHU",
									"identifiers": []string{
										"${var.cms_robot_feishu_id}", "${var.cms_robot_feishu_a_id}"},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-notify-channels-m4",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "90",
						},
					},
					"display_name": "regression-notify-channels-m5",
					"notify_config": []map[string]interface{}{
						{
							"utc_offset": "+08:00",
							"type":       "DIRECT_NOTIFY",
							"active_days": []string{
								"1", "3", "5", "7"},
							"active_end_time":   "22:00",
							"silence_time_secs": "86400",
							"active_start_time": "06:00",
							"channels": []map[string]interface{}{
								{
									"type": "CONTACT",
									"identifiers": []string{
										"${var.cms_contact_id}", "${var.cms_contact_a_id}", "${var.cms_contact_b_id}"},
								},
								{
									"type": "SLACK",
									"identifiers": []string{
										"${var.cms_robot_slack_id}", "${var.cms_robot_slack_a_id}"},
								},
								{
									"type": "WEIXIN",
									"identifiers": []string{
										"${var.cms_robot_weixin_id}", "${var.cms_robot_weixin_a_id}", "${var.cms_robot_weixin_b_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "WARNING",
							"duration_secs": "90",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-notify-channels-m5",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "90",
						},
					},
					"display_name": "regression-notify-channels-m5",
					"notify_config": []map[string]interface{}{
						{
							"utc_offset": "+08:00",
							"type":       "DIRECT_NOTIFY",
							"active_days": []string{
								"1", "3", "5", "7"},
							"active_end_time":   "22:00",
							"silence_time_secs": "86400",
							"active_start_time": "06:00",
							"channels": []map[string]interface{}{
								{
									"type": "CONTACT",
									"identifiers": []string{
										"${var.cms_contact_id}", "${var.cms_contact_a_id}", "${var.cms_contact_b_id}"},
								},
								{
									"type": "SLACK",
									"identifiers": []string{
										"${var.cms_robot_slack_id}", "${var.cms_robot_slack_a_id}"},
								},
								{
									"type": "WEIXIN",
									"identifiers": []string{
										"${var.cms_robot_weixin_id}", "${var.cms_robot_weixin_a_id}", "${var.cms_robot_weixin_b_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "WARNING",
							"duration_secs": "90",
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12923 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12923(name string) string {
	return testAccCmsAlertRuleV2ChannelDependence(name)
}

// Case resource_AlertRuleV2_Prometheus_DataCheck_test 12922
func TestAccAliCloudCmsAlertRuleV2_basic12922(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12922)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12922)
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type":        "PROMETHEUS",
							"instance_id": "${alicloud_cms_prometheus_instance.default.id}",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type":                       "PROMETHEUS_SINGLE_QUERY",
							"expr":                       "up > 1",
							"enable_data_complete_check": "true",
						},
					},
					"display_name": "regression-data-check",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-data-check",
						"enabled":      "true",
						"workspace":    name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type":                       "PROMETHEUS_SINGLE_QUERY",
							"expr":                       "up > 2",
							"enable_data_complete_check": "false",
						},
					},
					"display_name": "regression-data-check-updated",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "WARNING",
							"duration_secs": "120",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-data-check-updated",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "120",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type":                       "PROMETHEUS_SINGLE_QUERY",
							"expr":                       "up > 2",
							"enable_data_complete_check": "false",
						},
					},
					"display_name": "regression-data-check-updated",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "WARNING",
							"duration_secs": "120",
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12922 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12922(name string) string {
	return testAccCmsAlertRuleV2PrometheusDependence(name)
}

// Case resource_AlertRuleV2_Prometheus_Condition_test 12921
func TestAccAliCloudCmsAlertRuleV2_basic12921(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12921)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12921)
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type":        "PROMETHEUS",
							"instance_id": "${alicloud_cms_prometheus_instance.default.id}",
							"region_id":   testAccCmsAlertRuleV2Region(),
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "rate(http_errors_total[5m]) / rate(http_requests_total[5m]) > 0.05",
						},
					},
					"display_name": "regression-prom-condition-rewrite",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "WARNING",
							"duration_secs": "120",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-prom-condition-rewrite",
						"enabled":      "true",
						"workspace":    name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "rate(http_errors_total[10m]) / rate(http_requests_total[10m]) > 0.1",
						},
					},
					"display_name": "regression-prom-condition-rewrite-updated",
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "180",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-prom-condition-rewrite-updated",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type": "PROMETHEUS_SINGLE_QUERY",
							"expr": "rate(http_errors_total[10m]) / rate(http_requests_total[10m]) > 0.1",
						},
					},
					"display_name": "regression-prom-condition-rewrite-updated",
					"condition_config": []map[string]interface{}{
						{
							"type":          "PROMETHEUS_SIMPLE_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "180",
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12921 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12921(name string) string {
	return testAccCmsAlertRuleV2PrometheusDependence(name)
}

// Case resource_AlertRuleV2_EmptyArray_Repro_test 12920
func TestAccAliCloudCmsAlertRuleV2_basic12920(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12920)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12920)
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationActionTargets(t, 3),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content_template": "empty array repro test",
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "UMODEL",
						},
					},
					"action_integration_config": []map[string]interface{}{
						{
							"actions": []string{
								"${var.cms_alert_action_id}", "${var.cms_alert_action_a_id}"},
							"enabled": "true",
						},
					},
					"arms_integration_config": []map[string]interface{}{
						{
							"enabled": "false",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"metric_set":    "apm.metric.apm.service",
							"window_secs":   "60",
							"aggregate":     "AVG",
						},
					},
					"display_name": "empty-array-repro-init",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GT",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
							"threshold":     "90",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"content_template": "empty array repro test",
						"display_name":     "empty-array-repro-init",
						"enabled":          "true",
						"workspace":        name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content_template": "empty array repro test modified",
					"action_integration_config": []map[string]interface{}{
						{
							"actions": []string{
								"${var.cms_alert_action_b_id}"},
							"enabled": "true",
						},
					},
					"display_name": "empty-array-repro-modify-nonempty",
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GT",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
							"threshold":     "95",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"content_template": "empty array repro test modified",
						"display_name":     "empty-array-repro-modify-nonempty",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content_template": "empty array repro test emptied",
					"action_integration_config": []map[string]interface{}{
						{
							"actions": []string{},
							"enabled": "true",
						},
					},
					"display_name": "empty-array-repro-modify-empty-array-repro",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"content_template": "empty array repro test emptied",
						"display_name":     "empty-array-repro-modify-empty-array-repro",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content_template": "empty array repro test emptied",
					"action_integration_config": []map[string]interface{}{
						{
							"actions": []string{},
							"enabled": "true",
						},
					},
					"display_name": "empty-array-repro-modify-empty-array-repro",
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12920 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12920(name string) string {
	return testAccCmsAlertRuleV2CommonDependence(name)
}

// Case resource_AlertRuleV2_APM_Composite_test 12919
func TestAccAliCloudCmsAlertRuleV2_basic12919(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12919)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := testAccCmsAlertRuleV2ApmConfig(acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12919))
	var workspace string
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			workspace = testAccCmsAlertRuleV2PrepareApmServices(t, name)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "APM",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
							"type": "APM_MULTI_QUERY",
							"filter_list": []map[string]interface{}{
								{
									"type": "ALL",
									"key":  "rpc",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
						},
					},
					"display_name": "regression-apm-composite-rewrite",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":  "GT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "SUM",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "WARNING",
									"threshold": "5",
								},
							},
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						return testAccCheck(map[string]string{
							"display_name": "regression-apm-composite-rewrite",
							"enabled":      "true",
							"workspace":    workspace,
						})(s)
					},
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "regression-apm-composite-rewrite-updated",
					"condition_config": []map[string]interface{}{
						{
							"operator":  "GT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "SUM",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "CRITICAL",
									"threshold": "10",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "regression-apm-composite-rewrite-updated",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "regression-apm-composite-rewrite-updated",
					"condition_config": []map[string]interface{}{
						{
							"operator":  "GT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "SUM",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "CRITICAL",
									"threshold": "10",
								},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

var AlicloudCmsAlertRuleV2Map12919 = map[string]string{
	"created_at":                    acctest.CHECKSET,
	"datasource_type":               acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"observe_resource_global_scope": acctest.CHECKSET,
	"severity_levels":               acctest.CHECKSET,
	"updated_at":                    acctest.CHECKSET,
}

func AlicloudCmsAlertRuleV2BasicDependence12919(name string) string {
	return testAccCmsAlertRuleV2CommonDependence(name)
}

// Test Cms AlertRuleV2. <<< Resource test cases, automatically generated.

// TypeList order coverage for alicloud_cms_alert_rule_v2 query_config.label_filters.
func TestAccAliCloudCmsAlertRuleV2_labelFiltersOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12929)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12929)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2CombinedCheckDestroy(rac.CheckResourceDestroy()),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "UMODEL",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"metric_set":    "apm.metric.apm.service",
							"window_secs":   "60",
							"aggregate":     "AVG",
							"label_filters": []map[string]interface{}{
								{
									"operator": "=",
									"value":    "web-server",
									"name":     "app",
								},
								{
									"operator": "=",
									"value":    "production",
									"name":     "env",
								},
							},
						},
					},
					"display_name": "regression-umodel-labelorder",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GT",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
							"threshold":     "90",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"query_config.0.label_filters.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"metric_set":    "apm.metric.apm.service",
							"window_secs":   "60",
							"aggregate":     "AVG",
							"label_filters": []map[string]interface{}{
								{
									"operator": "=",
									"value":    "production",
									"name":     "env",
								},
								{
									"operator": "=",
									"value":    "web-server",
									"name":     "app",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"query_config.0.label_filters.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"metric_set":    "apm.metric.apm.service",
							"window_secs":   "60",
							"aggregate":     "AVG",
							"label_filters": []map[string]interface{}{
								{
									"operator": "=",
									"value":    "production",
									"name":     "env",
								},
								{
									"operator": "=",
									"value":    "web-server",
									"name":     "app",
								},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

// TypeList order coverage for alicloud_cms_alert_rule_v2 query_config.entity_filters.
func TestAccAliCloudCmsAlertRuleV2_entityFiltersOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12929)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12929)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2CombinedCheckDestroy(rac.CheckResourceDestroy()),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "UMODEL",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"metric_set":    "apm.metric.apm.service",
							"window_secs":   "60",
							"aggregate":     "AVG",
							"entity_filters": []map[string]interface{}{
								{
									"operator": "=",
									"field":    "regionId",
									"value":    "cn-hangzhou",
								},
								{
									"operator": "=",
									"field":    "instanceId",
									"value":    "i-bp1abc123def",
								},
							},
						},
					},
					"display_name": "regression-umodel-entityfilterorder",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GT",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
							"threshold":     "90",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"query_config.0.entity_filters.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"metric_set":    "apm.metric.apm.service",
							"window_secs":   "60",
							"aggregate":     "AVG",
							"entity_filters": []map[string]interface{}{
								{
									"operator": "=",
									"field":    "instanceId",
									"value":    "i-bp1abc123def",
								},
								{
									"operator": "=",
									"field":    "regionId",
									"value":    "cn-hangzhou",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"query_config.0.entity_filters.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"metric_set":    "apm.metric.apm.service",
							"window_secs":   "60",
							"aggregate":     "AVG",
							"entity_filters": []map[string]interface{}{
								{
									"operator": "=",
									"field":    "instanceId",
									"value":    "i-bp1abc123def",
								},
								{
									"operator": "=",
									"field":    "regionId",
									"value":    "cn-hangzhou",
								},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

// TypeList order coverage for alicloud_cms_alert_rule_v2 query_config.entity_fields.
func TestAccAliCloudCmsAlertRuleV2_entityFieldsOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12929)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12929)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2CombinedCheckDestroy(rac.CheckResourceDestroy()),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "UMODEL",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"metric_set":    "apm.metric.apm.service",
							"window_secs":   "60",
							"aggregate":     "AVG",
							"entity_fields": []map[string]interface{}{
								{
									"field": "name",
									"value": "my-instance",
								},
								{
									"field": "status",
									"value": "running",
								},
							},
						},
					},
					"display_name": "regression-umodel-entityfieldorder",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GT",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
							"threshold":     "90",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"query_config.0.entity_fields.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"metric_set":    "apm.metric.apm.service",
							"window_secs":   "60",
							"aggregate":     "AVG",
							"entity_fields": []map[string]interface{}{
								{
									"field": "status",
									"value": "running",
								},
								{
									"field": "name",
									"value": "my-instance",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"query_config.0.entity_fields.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"metric_set":    "apm.metric.apm.service",
							"window_secs":   "60",
							"aggregate":     "AVG",
							"entity_fields": []map[string]interface{}{
								{
									"field": "status",
									"value": "running",
								},
								{
									"field": "name",
									"value": "my-instance",
								},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

// TypeList order coverage for alicloud_cms_alert_rule_v2 query_config.measure_list.
func TestAccAliCloudCmsAlertRuleV2_measureListOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12929)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12929)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccCmsAlertRuleV2PrepareApmServices(t, name)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2CombinedCheckDestroy(rac.CheckResourceDestroy()),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "APM",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type":            "APM_MULTI_QUERY",
							"service_id_list": []string{"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
								{
									"measure_code": "appstat.transaction.errorrate",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "120",
								},
							},
						},
					},
					"display_name": "regression-apm-measurelistorder",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":     "APM_COMPOSITE_CONDITION",
							"relation": "AND",
							"severity": "CRITICAL",
							"compare_list": []map[string]interface{}{
								{
									"operator":  "GT",
									"aggregate": "SUM",
									"threshold": "1000",
								},
								{
									"operator":  "GT",
									"aggregate": "AVG",
									"threshold": "500",
								},
							},
						},
					},
					"workspace": "${var.cms_apm_workspace}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"query_config.0.measure_list.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type":            "APM_MULTI_QUERY",
							"service_id_list": []string{"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.errorrate",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "120",
								},
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"query_config.0.measure_list.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type":            "APM_MULTI_QUERY",
							"service_id_list": []string{"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.errorrate",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "120",
								},
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

// TypeList order coverage for alicloud_cms_alert_rule_v2 query_config.filter_list.
func TestAccAliCloudCmsAlertRuleV2_filterListOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12929)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12929)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccCmsAlertRuleV2PrepareApmServices(t, name)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2CombinedCheckDestroy(rac.CheckResourceDestroy()),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "APM",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type":            "APM_MULTI_QUERY",
							"service_id_list": []string{"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
							"filter_list": []map[string]interface{}{
								{
									"type": "ALL",
									"key":  "rpc",
								},
								{
									"type":  "EQ",
									"value": "http",
									"key":   "rpcType",
								},
							},
						},
					},
					"display_name": "regression-apm-filterlistorder",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":  "GT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "SUM",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "CRITICAL",
									"threshold": "1000",
								},
								{
									"severity":  "WARNING",
									"threshold": "500",
								},
							},
						},
					},
					"workspace": "${var.cms_apm_workspace}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"query_config.0.filter_list.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type":            "APM_MULTI_QUERY",
							"service_id_list": []string{"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
							"filter_list": []map[string]interface{}{
								{
									"type":  "EQ",
									"value": "http",
									"key":   "rpcType",
								},
								{
									"type": "ALL",
									"key":  "rpc",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"query_config.0.filter_list.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type":            "APM_MULTI_QUERY",
							"service_id_list": []string{"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
							"filter_list": []map[string]interface{}{
								{
									"type":  "EQ",
									"value": "http",
									"key":   "rpcType",
								},
								{
									"type": "ALL",
									"key":  "rpc",
								},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

// TypeList order coverage for alicloud_cms_alert_rule_v2 query_config.service_id_list.
func TestAccAliCloudCmsAlertRuleV2_serviceIdListOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12929)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12929)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccCmsAlertRuleV2PrepareApmServices(t, name)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2CombinedCheckDestroy(rac.CheckResourceDestroy()),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "APM",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "APM_MULTI_QUERY",
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
						},
					},
					"display_name": "regression-apm-serviceidlistorder",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":  "GT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "SUM",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "CRITICAL",
									"threshold": "1000",
								},
								{
									"severity":  "WARNING",
									"threshold": "500",
								},
							},
						},
					},
					"workspace": "${var.cms_apm_workspace}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"query_config.0.service_id_list.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type": "APM_MULTI_QUERY",
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id_b}", "${var.cms_apm_service_id}"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"query_config.0.service_id_list.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type": "APM_MULTI_QUERY",
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
							"service_id_list": []string{
								"${var.cms_apm_service_id_b}", "${var.cms_apm_service_id}"},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

// TypeList order coverage for alicloud_cms_alert_rule_v2 query_config.measure_list.group_by.
func TestAccAliCloudCmsAlertRuleV2_measureListGroupByOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12929)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12929)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccCmsAlertRuleV2PrepareApmServices(t, name)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2CombinedCheckDestroy(rac.CheckResourceDestroy()),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{
							"type":          "FIXED",
							"interval_secs": "60",
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "APM",
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type":            "APM_MULTI_QUERY",
							"service_id_list": []string{"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpc", "rpcType"},
									"window_secs": "60",
								},
							},
						},
					},
					"display_name": "regression-apm-groupbyorder",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{
									"type": "GROUP",
									"identifiers": []string{
										"${var.cms_notification_group_id}"},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":  "GT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "SUM",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "CRITICAL",
									"threshold": "1000",
								},
								{
									"severity":  "WARNING",
									"threshold": "500",
								},
							},
						},
					},
					"workspace": "${var.cms_apm_workspace}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"query_config.0.measure_list.0.group_by.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type":            "APM_MULTI_QUERY",
							"service_id_list": []string{"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpcType", "rpc"},
									"window_secs": "60",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"query_config.0.measure_list.0.group_by.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type":            "APM_MULTI_QUERY",
							"service_id_list": []string{"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
							"measure_list": []map[string]interface{}{
								{
									"measure_code": "appstat.transaction.rt",
									"group_by": []string{
										"rpcType", "rpc"},
									"window_secs": "60",
								},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

// TypeList order coverage for alicloud_cms_alert_rule_v2.action_integration_config.actions.
func TestAccAliCloudCmsAlertRuleV2_actionIntegrationConfigActionsOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12929)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12929)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2CombinedCheckDestroy(rac.CheckResourceDestroy()),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationActionTargets(t, 2),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{"type": "FIXED", "interval_secs": "60"},
					},
					"datasource_config": []map[string]interface{}{
						{"type": "UMODEL"},
					},
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"metric_set":    "apm.metric.apm.service",
							"window_secs":   "60",
							"aggregate":     "AVG",
						},
					},
					"display_name": "regression-actions-order",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GT",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
							"threshold":     "90",
						},
					},
					"action_integration_config": []map[string]interface{}{
						{
							"actions": []string{
								"${var.cms_alert_action_id}",
								"${var.cms_alert_action_a_id}",
							},
							"enabled": "true",
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"action_integration_config.0.actions.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"action_integration_config": []map[string]interface{}{
						{
							"actions": []string{
								"${var.cms_alert_action_a_id}",
								"${var.cms_alert_action_id}",
							},
							"enabled": "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"action_integration_config.0.actions.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"action_integration_config": []map[string]interface{}{
						{
							"actions": []string{
								"${var.cms_alert_action_a_id}",
								"${var.cms_alert_action_id}",
							},
							"enabled": "true",
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

// TypeList order coverage for alicloud_cms_alert_rule_v2.condition_config.compare_list.
func TestAccAliCloudCmsAlertRuleV2_conditionConfigCompareListOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12929)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12929)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccCmsAlertRuleV2PrepareApmServices(t, name)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2CombinedCheckDestroy(rac.CheckResourceDestroy()),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{"type": "FIXED", "interval_secs": "60"},
					},
					"datasource_config": []map[string]interface{}{
						{"type": "APM"},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "APM_MULTI_QUERY",
							"measure_list": []map[string]interface{}{
								{"measure_code": "appstat.transaction.rt", "group_by": []string{"rpc", "rpcType"}, "window_secs": "60"},
								{"measure_code": "appstat.transaction.count", "group_by": []string{"rpc", "rpcType"}, "window_secs": "120"},
							},
							"filter_list": []map[string]interface{}{
								{"type": "ALL", "key": "rpc"},
							},
							"service_id_list": []string{"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
						},
					},
					"display_name": "regression-comparelist-order",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":     "APM_COMPOSITE_CONDITION",
							"severity": "CRITICAL",
							"relation": "OR",
							"compare_list": []map[string]interface{}{
								{
									"operator":       "GT",
									"aggregate":      "AVG",
									"yoy_time_value": "1",
									"threshold":      "80",
									"yoy_time_unit":  "hour",
								},
								{
									"operator":       "LT",
									"aggregate":      "MAX",
									"yoy_time_value": "2",
									"threshold":      "60",
									"yoy_time_unit":  "day",
								},
							},
						},
					},
					"workspace": "${var.cms_apm_workspace}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"condition_config.0.compare_list.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"condition_config": []map[string]interface{}{
						{
							"type":     "APM_COMPOSITE_CONDITION",
							"severity": "CRITICAL",
							"relation": "OR",
							"compare_list": []map[string]interface{}{
								{
									"operator":       "LT",
									"aggregate":      "MAX",
									"yoy_time_value": "2",
									"threshold":      "60",
									"yoy_time_unit":  "day",
								},
								{
									"operator":       "GT",
									"aggregate":      "AVG",
									"yoy_time_value": "1",
									"threshold":      "80",
									"yoy_time_unit":  "hour",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"condition_config.0.compare_list.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"condition_config": []map[string]interface{}{
						{
							"type":     "APM_COMPOSITE_CONDITION",
							"severity": "CRITICAL",
							"relation": "OR",
							"compare_list": []map[string]interface{}{
								{
									"operator":       "LT",
									"aggregate":      "MAX",
									"yoy_time_value": "2",
									"threshold":      "60",
									"yoy_time_unit":  "day",
								},
								{
									"operator":       "GT",
									"aggregate":      "AVG",
									"yoy_time_value": "1",
									"threshold":      "80",
									"yoy_time_unit":  "hour",
								},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

// TypeList order coverage for alicloud_cms_alert_rule_v2.condition_config.threshold_list.
func TestAccAliCloudCmsAlertRuleV2_conditionConfigThresholdListOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12929)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12929)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccCmsAlertRuleV2PrepareApmServices(t, name)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2CombinedCheckDestroy(rac.CheckResourceDestroy()),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{"type": "FIXED", "interval_secs": "60"},
					},
					"datasource_config": []map[string]interface{}{
						{"type": "APM"},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "APM_MULTI_QUERY",
							"measure_list": []map[string]interface{}{
								{"measure_code": "appstat.transaction.rt", "group_by": []string{"rpc", "rpcType"}, "window_secs": "60"},
							},
							"filter_list": []map[string]interface{}{
								{"type": "ALL", "key": "rpc"},
							},
							"service_id_list": []string{"${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"},
						},
					},
					"display_name": "regression-thresholdlist-order",
					"enabled":      "true",
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"operator":  "GT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "SUM",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "CRITICAL",
									"threshold": "1000",
								},
								{
									"severity":  "WARNING",
									"threshold": "500",
								},
							},
						},
					},
					"workspace": "${var.cms_apm_workspace}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"condition_config.0.threshold_list.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"condition_config": []map[string]interface{}{
						{
							"operator":  "GT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "SUM",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "WARNING",
									"threshold": "500",
								},
								{
									"severity":  "CRITICAL",
									"threshold": "1000",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"condition_config.0.threshold_list.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"condition_config": []map[string]interface{}{
						{
							"operator":  "GT",
							"type":      "APM_SIMPLE_CONDITION",
							"aggregate": "SUM",
							"threshold_list": []map[string]interface{}{
								{
									"severity":  "WARNING",
									"threshold": "500",
								},
								{
									"severity":  "CRITICAL",
									"threshold": "1000",
								},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

// TypeList order coverage for alicloud_cms_alert_rule_v2.notify_config.active_days.
func TestAccAliCloudCmsAlertRuleV2_notifyConfigActiveDaysOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12929)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12929)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2CombinedCheckDestroy(rac.CheckResourceDestroy()),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{"type": "FIXED", "interval_secs": "60"},
					},
					"datasource_config": []map[string]interface{}{
						{"type": "UMODEL"},
					},
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"metric_set":    "apm.metric.apm.service",
							"window_secs":   "60",
							"aggregate":     "AVG",
						},
					},
					"display_name": "regression-activedays-order",
					"enabled":      "true",
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GT",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
							"threshold":     "90",
						},
					},
					"notify_config": []map[string]interface{}{
						{
							"type":        "DIRECT_NOTIFY",
							"active_days": []string{"1", "2"},
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
							},
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"notify_config.0.active_days.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"notify_config": []map[string]interface{}{
						{
							"type":        "DIRECT_NOTIFY",
							"active_days": []string{"2", "1"},
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"notify_config.0.active_days.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"notify_config": []map[string]interface{}{
						{
							"type":        "DIRECT_NOTIFY",
							"active_days": []string{"2", "1"},
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

func testAccCmsAlertRuleV2ImportedChannelsCheck() func([]*terraform.InstanceState) error {
	return func(states []*terraform.InstanceState) error {
		if len(states) != 1 {
			return fmt.Errorf("expected one imported alert rule, got %d", len(states))
		}
		service := cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
		object, err := service.DescribeCmsAlertRuleV2(states[0].ID)
		if err != nil {
			return err
		}
		expected := make(map[string]int)
		notifyConfig, _ := object["notifyConfig"].(map[string]interface{})
		channels, _ := notifyConfig["channels"].([]interface{})
		for _, raw := range channels {
			channel, _ := raw.(map[string]interface{})
			identifiers, _ := json.Marshal(channel["identifiers"])
			expected[fmt.Sprintf("%s:%s", channel["type"], identifiers)]++
		}
		attributes := states[0].Attributes
		channelCount, err := strconv.Atoi(attributes["notify_config.0.channels.#"])
		if err != nil {
			return err
		}
		actual := make(map[string]int)
		for i := 0; i < channelCount; i++ {
			prefix := fmt.Sprintf("notify_config.0.channels.%d", i)
			identifierCount, err := strconv.Atoi(attributes[prefix+".identifiers.#"])
			if err != nil {
				return err
			}
			identifiers := make([]string, 0, identifierCount)
			for j := 0; j < identifierCount; j++ {
				identifiers = append(identifiers, attributes[fmt.Sprintf("%s.identifiers.%d", prefix, j)])
			}
			identifiersJSON, _ := json.Marshal(identifiers)
			actual[fmt.Sprintf("%s:%s", attributes[prefix+".type"], identifiersJSON)]++
		}
		if !reflect.DeepEqual(expected, actual) {
			return fmt.Errorf("imported channels differ from API response: expected %v, got %v", expected, actual)
		}
		return nil
	}
}

func testAccCmsAlertRuleV2ImportedObserveResourcesCheck() func([]*terraform.InstanceState) error {
	return func(states []*terraform.InstanceState) error {
		if len(states) != 1 {
			return fmt.Errorf("expected one imported alert rule, got %d", len(states))
		}
		service := cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
		object, err := service.DescribeCmsAlertRuleV2(states[0].ID)
		if err != nil {
			return err
		}
		expected := make(map[string]int)
		observeConfig, _ := object["observeResourceConfig"].(map[string]interface{})
		resources, _ := observeConfig["resources"].([]interface{})
		for _, value := range resources {
			expected[fmt.Sprint(value)]++
		}
		attributes := states[0].Attributes
		resourceCount, err := strconv.Atoi(attributes["observe_resource_config.0.resources.#"])
		if err != nil {
			return err
		}
		actual := make(map[string]int)
		for i := 0; i < resourceCount; i++ {
			actual[attributes[fmt.Sprintf("observe_resource_config.0.resources.%d", i)]]++
		}
		if !reflect.DeepEqual(expected, actual) {
			return fmt.Errorf("imported observe resources differ from API response: expected %v, got %v", expected, actual)
		}
		return nil
	}
}

// TypeList order coverage for alicloud_cms_alert_rule_v2.notify_config.channels.
func TestAccAliCloudCmsAlertRuleV2_notifyConfigChannelsOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12929)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12929)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2CombinedCheckDestroy(rac.CheckResourceDestroy()),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{"type": "FIXED", "interval_secs": "60"},
					},
					"datasource_config": []map[string]interface{}{
						{"type": "UMODEL"},
					},
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"metric_set":    "apm.metric.apm.service",
							"window_secs":   "60",
							"aggregate":     "AVG",
						},
					},
					"display_name": "regression-channels-order",
					"enabled":      "true",
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GT",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
							"threshold":     "90",
						},
					},
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
								{"type": "CONTACT", "identifiers": []string{"${var.cms_contact_id}"}},
							},
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"notify_config.0.channels.#":      "2",
						"notify_config.0.channels.0.type": "GROUP",
						"notify_config.0.channels.1.type": "CONTACT",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notify_config.0.channels"},
				ImportStateCheck:        testAccCmsAlertRuleV2ImportedChannelsCheck(),
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "CONTACT", "identifiers": []string{"${var.cms_contact_id}"}},
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"notify_config.0.channels.#":      "2",
						"notify_config.0.channels.0.type": "CONTACT",
						"notify_config.0.channels.1.type": "GROUP",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notify_config.0.channels"},
				ImportStateCheck:        testAccCmsAlertRuleV2ImportedChannelsCheck(),
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "CONTACT", "identifiers": []string{"${var.cms_contact_id}"}},
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

func TestAccAliCloudCmsAlertRuleV2_notifyConfigChannelsOrderCoverage(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12929)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	orderCoverageConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12929)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2CombinedCheckDestroy(rac.CheckResourceDestroy()),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: orderCoverageConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{"type": "FIXED", "interval_secs": "60"},
					},
					"datasource_config": []map[string]interface{}{
						{"type": "UMODEL"},
					},
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"metric_set":    "apm.metric.apm.service",
							"window_secs":   "60",
							"aggregate":     "AVG",
						},
					},
					"display_name": "regression-channels-order",
					"enabled":      "true",
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GT",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
							"threshold":     "90",
						},
					},
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
								{"type": "CONTACT", "identifiers": []string{"${var.cms_contact_id}"}},
							},
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notify_config.0.channels"},
			},
			{
				Config:   orderCoverageConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: orderCoverageConfig(map[string]interface{}{
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "CONTACT", "identifiers": []string{"${var.cms_contact_id}"}},
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
							},
						},
					},
				}),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notify_config.0.channels"},
			},
			{
				Config:    orderCoverageConfig(map[string]interface{}{}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

// TypeList order coverage for alicloud_cms_alert_rule_v2.notify_config.channels.identifiers.
func TestAccAliCloudCmsAlertRuleV2_notifyConfigChannelsIdentifiersOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12929)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12929)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2CombinedCheckDestroy(rac.CheckResourceDestroy()),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{"type": "FIXED", "interval_secs": "60"},
					},
					"datasource_config": []map[string]interface{}{
						{"type": "UMODEL"},
					},
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"metric_set":    "apm.metric.apm.service",
							"window_secs":   "60",
							"aggregate":     "AVG",
						},
					},
					"display_name": "regression-identifiers-order",
					"enabled":      "true",
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GT",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
							"threshold":     "90",
						},
					},
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}", "${var.cms_notification_group_a_id}"}},
							},
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"notify_config.0.channels.0.identifiers.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_a_id}", "${var.cms_notification_group_id}"}},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"notify_config.0.channels.0.identifiers.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_a_id}", "${var.cms_notification_group_id}"}},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

// collection-order: bypass notify_config.notify_strategies -- pre-existing attribute outside this change; multi-entry reorder is product-invalid
// notifyStrategies accepts at most one policy, so multi-entry order coverage is not applicable.
func TestAccAliCloudCmsAlertRuleV2_notifyConfigNotifyStrategiesOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_alert_rule_v2.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCmsAlertRuleV2Map12929)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAlertRuleV2")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccCmsAlertRuleV2NotifyPolicyDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2CombinedCheckDestroy(rac.CheckResourceDestroy()),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationPolicyTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_config": []map[string]interface{}{
						{"type": "FIXED", "interval_secs": "60"},
					},
					"datasource_config": []map[string]interface{}{
						{"type": "UMODEL"},
					},
					"query_config": []map[string]interface{}{
						{
							"entity_type":   "apm.service",
							"type":          "UMODEL_METRICSET_QUERY",
							"entity_domain": "apm",
							"metric":        "request_count",
							"metric_set":    "apm.metric.apm.service",
							"window_secs":   "60",
							"aggregate":     "AVG",
						},
					},
					"display_name": "regression-notifystrategies-replacement",
					"enabled":      "true",
					"condition_config": []map[string]interface{}{
						{
							"operator":      "GT",
							"type":          "UMODEL_METRICSET_CONDITION",
							"severity":      "CRITICAL",
							"duration_secs": "60",
							"threshold":     "90",
						},
					},
					"notify_config": []map[string]interface{}{
						{
							"type":              "NOTIFY_POLICY",
							"notify_strategies": []string{"${var.cms_notification_policy_id}"},
						},
					},
					"workspace": "${alicloud_cms_workspace.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"notify_config.0.notify_strategies.#": "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"notify_config": []map[string]interface{}{
						{
							"type":              "NOTIFY_POLICY",
							"notify_strategies": []string{"${var.cms_notification_policy_a_id}"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"notify_config.0.notify_strategies.#": "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"notify_config": []map[string]interface{}{
						{
							"type":              "NOTIFY_POLICY",
							"notify_strategies": []string{"${var.cms_notification_policy_id}", "${var.cms_notification_policy_a_id}"},
						},
					},
				}),
				ExpectError: regexp.MustCompile("NotifyPolicy\\.notifyStrategies size must be <= 1"),
			},
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check: func(s *terraform.State) error {
					value, ok := cmsAlertRuleV2NotificationFixtureManagers.Load(t)
					if !ok {
						return nil
					}
					return value.(*cmsAlertRuleV2NotificationFixtureManager).cleanup()
				},
			},
			{
				Config:   testAccCmsAlertRuleV2CommonDependence(name),
				PlanOnly: true,
			},
		},
	})
}

const testAccCmsAlertRuleV2MetricQuery = `
  query_config {
    type          = "UMODEL_METRICSET_QUERY"
    entity_domain = "apm"
    entity_type   = "apm.service"
    metric_set    = "apm.metric.apm.service"
    metric        = "request_count"
    window_secs   = 60
    aggregate     = "AVG"
  }
`

const testAccCmsAlertRuleV2MetricCondition = `
  condition_config {
    type          = "UMODEL_METRICSET_CONDITION"
    operator      = "GT"
    severity      = "CRITICAL"
    duration_secs = 60
    threshold     = 90
  }
`

const testAccCmsAlertRuleV2ApmQuery = `
  query_config {
    type              = "APM_MULTI_QUERY"
    measure_list {
      measure_code = "appstat.transaction.rt"
      group_by     = ["rpc", "rpcType"]
      window_secs  = 60
    }
    filter_list {
      type = "ALL"
      key  = "rpc"
    }
    filter_list {
      type = "ALL"
      key  = "rpcType"
    }
    service_id_list = ["${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"]
  }
`

const testAccCmsAlertRuleV2ApmMultiMeasureQuery = `
  query_config {
    type              = "APM_MULTI_QUERY"
    measure_list {
      measure_code = "appstat.transaction.rt"
      group_by     = ["rpc", "rpcType"]
      window_secs  = 60
    }
    measure_list {
      measure_code = "appstat.transaction.errorrate"
      group_by     = ["rpc", "rpcType"]
      window_secs  = 120
    }
    filter_list {
      type = "ALL"
      key  = "rpc"
    }
    filter_list {
      type = "ALL"
      key  = "rpcType"
    }
    service_id_list = ["${var.cms_apm_service_id}", "${var.cms_apm_service_id_b}"]
  }
`

const testAccCmsAlertRuleV2CloudQuery = `
  query_config {
    type          = "CLOUD_MONITORING_QUERY"
    namespace     = "acs_ecs_dashboard"
    relation_type = "INSTANCE"
    dimensions = [
      { instanceId = "i-test" },
    ]
  }
`

func testAccCmsAlertRuleV2AdditionalConfig(name, dependencies, datasource, query, condition, observe, rca string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

%s

resource "alicloud_cms_alert_rule_v2" "default" {
  display_name    = var.name
  content_template = "alert on $${metric}"
  enabled         = true
  workspace       = "${alicloud_cms_workspace.default.id}"
  schedule_config {
    type          = "FIXED"
    interval_secs = 60
  }
  action_integration_config {
    enabled = false
  }
  arms_integration_config {
    enabled = false
  }
  notify_config {
    type = "DIRECT_NOTIFY"
    channels {
      type        = "GROUP"
      identifiers = [var.cms_notification_group_id]
    }
  }
%s
%s
%s
%s
%s
}
`, name, testAccCmsAlertRuleV2CommonDependencies()+dependencies, datasource, query, condition, observe, rca)
}

func testAccCmsAlertRuleV2ApmAdditionalConfig(name, dependencies, datasource, query, condition, observe, rca string) string {
	config := testAccCmsAlertRuleV2AdditionalConfig(name, dependencies, datasource, query, condition, observe, rca)
	return strings.Replace(config, `workspace       = "${alicloud_cms_workspace.default.id}"`, `workspace       = var.cms_apm_workspace`, 1)
}

func testAccCmsAlertRuleV2AdditionalCheckDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		var err error
		switch rs.Type {
		case "alicloud_cms_alert_rule_v2":
			_, err = cloudmonitorservice.NewCmsServiceV2(client).DescribeCmsAlertRuleV2(rs.Primary.ID)
		case "alicloud_cms_monitor_group":
			_, err = cloudmonitorservice.NewCmsService(client).DescribeCmsMonitorGroup(rs.Primary.ID)
		case "alicloud_cms_alarm_contact":
			_, err = cloudmonitorservice.NewCmsService(client).DescribeCmsAlarmContact(rs.Primary.ID)
		case "alicloud_cms_alarm_contact_group":
			_, err = cloudmonitorservice.NewCmsService(client).DescribeCmsAlarmContactGroup(rs.Primary.ID)
		case "alicloud_cms_workspace":
			_, err = cloudmonitorservice.NewCmsServiceV2(client).DescribeCmsWorkspace(rs.Primary.ID)
		case "alicloud_cms_prometheus_instance":
			_, err = cloudmonitorservice.NewCmsServiceV2(client).DescribeCmsPrometheusInstance(rs.Primary.ID)
		case "alicloud_arms_alert_contact":
			_, err = arms.NewService(client).DescribeArmsAlertContact(rs.Primary.ID)
		case "alicloud_arms_alert_contact_group":
			_, err = arms.NewService(client).DescribeArmsAlertContactGroup(rs.Primary.ID)
		case "alicloud_arms_webhook_contact":
			_, err = arms.NewService(client).DescribeWebhookContact(rs.Primary.ID)
		case "alicloud_arms_notification_policy":
			_, err = arms.NewServiceV2(client).DescribeArmsNotificationPolicy(rs.Primary.ID)
		case "alicloud_arms_alert_robot":
			_, err = arms.NewService(client).DescribeArmsAlertRobot(rs.Primary.ID)
		case "alicloud_log_project":
			_, err = slssvc.NewService(client).DescribeLogProject(rs.Primary.ID)
		case "alicloud_log_store":
			_, err = slssvc.NewService(client).DescribeLogStore(rs.Primary.ID)
		default:
			continue
		}
		if err == nil {
			return fmt.Errorf("%s %s still exists", rs.Type, rs.Primary.ID)
		}
		released := errs.NotFoundError(err)
		if rs.Type == "alicloud_arms_webhook_contact" || rs.Type == "alicloud_arms_notification_policy" {
			released = errs.IsProviderNotFound(err)
		}
		if !released {
			return fmt.Errorf("checking %s %s after destroy: %w", rs.Type, rs.Primary.ID, err)
		}
	}
	return nil
}

func testAccCmsAlertRuleV2CombinedCheckDestroy(originalCheckDestroy resource.TestCheckFunc) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if originalCheckDestroy != nil {
			if err := originalCheckDestroy(s); err != nil {
				return err
			}
		}
		return testAccCmsAlertRuleV2AdditionalCheckDestroy(s)
	}
}

func testAccCmsAlertRuleV2Run(t *testing.T, testCase resource.TestCase) {
	testAccCmsAlertRuleV2RunWithImportMode(t, testCase, false)
}

func testAccCmsAlertRuleV2RunWithImportMode(t *testing.T, testCase resource.TestCase, generatedImport bool) {
	t.Helper()
	testCase.Providers = nil
	testCase.ProviderFactories = nil
	testCase.ProtoV5ProviderFactories = acctest.ProtoV5ProviderFactories()
	testCase.CheckDestroy = testAccCmsAlertRuleV2CombinedCheckDestroy(testCase.CheckDestroy)
	const alertRuleMarker = `resource "alicloud_cms_alert_rule_v2" "default" {`
	dependencyConfig := ""
	lastApplyConfig := ""
	for _, step := range testCase.Steps {
		if step.Config == "" || !strings.Contains(step.Config, alertRuleMarker) {
			continue
		}
		if dependencyConfig == "" {
			dependencyConfig = step.Config[:strings.Index(step.Config, alertRuleMarker)]
		}
		if step.ExpectError == nil && !step.PlanOnly {
			lastApplyConfig = step.Config
		}
	}
	prepareNotificationTargets := dependencyConfig != "" && len(testCase.Steps) > 0 && strings.Contains(testCase.Steps[0].Config, alertRuleMarker)
	if prepareNotificationTargets {
		testCase.Steps = append([]resource.TestStep{{
			Config: dependencyConfig,
			Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
		}}, testCase.Steps...)
	}
	verifiedSteps := make([]resource.TestStep, 0, len(testCase.Steps)*3+1)
	for _, step := range testCase.Steps {
		verifiedSteps = append(verifiedSteps, step)
		if step.Config == "" || step.ExpectError != nil || step.PlanOnly || !strings.Contains(step.Config, alertRuleMarker) {
			continue
		}
		importStep := resource.TestStep{ResourceName: "alicloud_cms_alert_rule_v2.default", ImportState: true, ImportStateVerify: true}
		disabledActionIntegration := regexp.MustCompile(`(?s)action_integration_config\s*\{[^{}]*\benabled\s*=\s*false\b`).MatchString(step.Config)
		if disabledActionIntegration {
			importStep.ImportStateVerifyIgnore = []string{"action_integration_config"}
		}
		importStep.ImportStateVerifyIgnore = append(importStep.ImportStateVerifyIgnore, "call_source")
		verifiedSteps = append(verifiedSteps, importStep)
		if generatedImport {
			verifiedSteps = append(verifiedSteps, resource.TestStep{
				ResourceName:    "alicloud_cms_alert_rule_v2.default",
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithID,
				GenerateConfig:  true,
			})
		}
		verifiedSteps = append(verifiedSteps, resource.TestStep{Config: step.Config, PlanOnly: true})
	}
	if prepareNotificationTargets {
		if lastApplyConfig == "" {
			lastApplyConfig = dependencyConfig
		}
		verifiedSteps = append(verifiedSteps, resource.TestStep{
			Config:    lastApplyConfig,
			PlanOnly:  true,
			PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
		})
	}
	testCase.Steps = verifiedSteps
	resource.Test(t, testCase)
}

func testAccCmsAlertRuleV2AdditionalRun(t *testing.T, steps ...resource.TestStep) {
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Steps: steps,
	})
}

func testAccCmsAlertRuleV2AdditionalBasic(t *testing.T, config string, checks ...resource.TestCheckFunc) {
	testAccCmsAlertRuleV2AdditionalRun(t,
		resource.TestStep{Config: config, Check: resource.ComposeTestCheckFunc(checks...)},
	)
}

func testAccCmsAlertRuleV2AdditionalBasicWithGeneratedImport(t *testing.T, config string, checks ...resource.TestCheckFunc) {
	testAccCmsAlertRuleV2RunWithImportMode(t, resource.TestCase{
		PreCheck: func() { acctest.PreCheck(t) },
		Steps: []resource.TestStep{
			{Config: config, Check: resource.ComposeTestCheckFunc(checks...)},
		},
	}, true)
}

func testAccCmsAlertRuleV2ApmAdditionalBasic(t *testing.T, name, config string, checks ...resource.TestCheckFunc) {
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccCmsAlertRuleV2PrepareApmServices(t, name)
		},
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{Config: config, Check: resource.ComposeTestCheckFunc(checks...)},
			{
				Config:    config,
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

func testAccCmsAlertRuleV2CheckNoDataAPI(t *testing.T, field string, requireNoDataToAlert bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["alicloud_cms_alert_rule_v2.default"]
		if !ok {
			return fmt.Errorf("alert rule not found in state")
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		response, err := client.RoaPost("Cms", "2024-03-30", "/queryAlertRules", map[string]*string{
			"RegionId": tea.String(client.RegionId),
		}, nil, map[string]interface{}{
			"filter": map[string]interface{}{
				"uuid": map[string]interface{}{"eq": rs.Primary.ID},
			},
		}, true)
		if err != nil {
			return err
		}
		data, ok := response["data"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("QueryAlertRules data is missing")
		}
		alertRules, ok := data["alertRules"].([]interface{})
		if !ok || len(alertRules) == 0 {
			return fmt.Errorf("QueryAlertRules did not return alert rule %s", rs.Primary.ID)
		}
		alertRule, ok := alertRules[0].(map[string]interface{})
		if !ok {
			return fmt.Errorf("QueryAlertRules returned an invalid alert rule")
		}
		condition, ok := alertRule["conditionConfig"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("conditionConfig is missing from API response")
		}
		t.Logf("QueryAlertRules alertRule=%s field=%s value=%v RequestId=%v", rs.Primary.ID, field, condition[field], response["requestId"])
		if requireNoDataToAlert && condition["noDataPolicy"] != "NO_DATA_TO_ALERT" {
			return fmt.Errorf("unexpected API no-data policy: %v", condition["noDataPolicy"])
		}
		if condition[field] != "WARN" && condition[field] != "WARNING" {
			return fmt.Errorf("unexpected API no-data value: field=%s value=%v", field, condition[field])
		}
		return nil
	}
}

func TestAccAliCloudCmsAlertRuleV2_basic13068(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	config := testAccCmsAlertRuleV2AdditionalConfig(name, "", `  datasource_config { type = "UMODEL" }`, testAccCmsAlertRuleV2MetricQuery, testAccCmsAlertRuleV2MetricCondition, "", "")
	updated := strings.Replace(config, "    window_secs   = 60", "    window_secs   = 60\n    offset_secs   = 30", 1)
	testAccCmsAlertRuleV2AdditionalRun(t,
		resource.TestStep{Config: config, Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceId, "display_name", name),
			resource.TestCheckResourceAttr(resourceId, "query_config.0.window_secs", "60"),
			resource.TestCheckResourceAttr(resourceId, "query_config.0.aggregate", "AVG"),
		)},
		resource.TestStep{
			Config: updated,
			ConfigPlanChecks: resource.ConfigPlanChecks{PostApplyPreRefresh: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
			}},
			PlanOnly:           true,
			ExpectNonEmptyPlan: true,
		},
	)
}

func testAccCmsAlertRuleV2CallSourceConfig(name, callSource string) string {
	config := testAccCmsAlertRuleV2AdditionalConfig(name, "", `  datasource_config { type = "UMODEL" }`, testAccCmsAlertRuleV2MetricQuery, testAccCmsAlertRuleV2MetricCondition, "", "")
	if callSource == "" {
		return config
	}
	return strings.Replace(config, "  display_name    = var.name\n", "  display_name    = var.name\n  call_source     = \""+callSource+"\"\n", 1)
}

func TestAccAliCloudCmsAlertRuleV2_callSource(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	config := testAccCmsAlertRuleV2CallSourceConfig(name, "bailian")
	updated := strings.Replace(config, `alert on $${metric}`, `alert on $${metric} updated`, 1)
	removed := strings.Replace(testAccCmsAlertRuleV2CallSourceConfig(name, ""), `alert on $${metric}`, `alert on $${metric} source removed`, 1)
	testAccCmsAlertRuleV2AdditionalRun(t,
		resource.TestStep{
			Config: config,
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(resourceId, "call_source", "bailian"),
			),
		},
		resource.TestStep{
			Config: updated,
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
			}},
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(resourceId, "call_source", "bailian"),
				resource.TestCheckResourceAttr(resourceId, "content_template", "alert on ${metric} updated"),
			),
		},
		resource.TestStep{
			Config: removed,
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
			}},
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(resourceId, "call_source", ""),
				resource.TestCheckResourceAttr(resourceId, "content_template", "alert on ${metric} source removed"),
				resource.TestCheckResourceAttr(resourceId, "display_name", name),
			),
		},
	)
}

func TestAccAliCloudCmsAlertRuleV2_umodelConditionRange(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	config := func(min, max int) string {
		condition := fmt.Sprintf(`
  condition_config {
    type          = "UMODEL_METRICSET_CONDITION"
    operator      = "IN_RANGE"
    severity      = "CRITICAL"
    duration_secs = 60
    min           = %d
    max           = %d
  }
`, min, max)
		return testAccCmsAlertRuleV2AdditionalConfig(name, "", `  datasource_config { type = "UMODEL" }`, testAccCmsAlertRuleV2MetricQuery, condition, "", "")
	}
	testAccCmsAlertRuleV2AdditionalRun(t,
		resource.TestStep{Config: config(1, 90), Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceId, "condition_config.0.operator", "IN_RANGE"),
			resource.TestCheckResourceAttr(resourceId, "condition_config.0.min", "1"),
			resource.TestCheckResourceAttr(resourceId, "condition_config.0.max", "90"),
		)},
		resource.TestStep{
			Config: config(2, 100),
			ConfigPlanChecks: resource.ConfigPlanChecks{PostApplyPreRefresh: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
			}},
			PlanOnly:           true,
			ExpectNonEmptyPlan: true,
		},
		resource.TestStep{
			Config: config(2, 100),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
			}},
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.min", "2"),
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.max", "100"),
			),
		},
	)
}

func TestAccAliCloudCmsAlertRuleV2_umodelConditionDynamicBaseline(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	config := func(sensitivity, period string, deviation float64) string {
		sensitivityConfig := ""
		if sensitivity != "" {
			sensitivityConfig = fmt.Sprintf("sensitivity = %q", sensitivity)
		}
		condition := fmt.Sprintf(`
  condition_config {
    type            = "UMODEL_METRICSET_CONDITION"
    operator        = "OUT_OF_BAND"
    severity        = "CRITICAL"
    duration_secs   = 60
    %s
    baseline_period = %q
    abs_deviation   = %v
  }
`, sensitivityConfig, period, deviation)
		return testAccCmsAlertRuleV2AdditionalConfig(name, "", `  datasource_config { type = "UMODEL" }`, testAccCmsAlertRuleV2MetricQuery, condition, "", "")
	}
	testAccCmsAlertRuleV2AdditionalRun(t,
		resource.TestStep{Config: config("", "DAILY", 1.5), Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceId, "condition_config.0.operator", "OUT_OF_BAND"),
			resource.TestCheckResourceAttr(resourceId, "condition_config.0.sensitivity", "MEDIUM"),
			resource.TestCheckResourceAttr(resourceId, "condition_config.0.baseline_period", "DAILY"),
			resource.TestCheckResourceAttr(resourceId, "condition_config.0.abs_deviation", "1.5"),
		)},
		resource.TestStep{
			Config: config("HIGH", "WEEKLY", 2.5),
			ConfigPlanChecks: resource.ConfigPlanChecks{PostApplyPreRefresh: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
			}},
			PlanOnly:           true,
			ExpectNonEmptyPlan: true,
		},
		resource.TestStep{
			Config: config("HIGH", "WEEKLY", 2.5),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
			}},
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.sensitivity", "HIGH"),
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.baseline_period", "WEEKLY"),
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.abs_deviation", "2.5"),
			),
		},
	)
}

func TestAccAliCloudCmsAlertRuleV2_prometheusMultiSeveritySuppression(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	query := `
  query_config {
    type                      = "PROMETHEUS_MULTI_QUERY"
    enable_data_complete_check = true
    queries {
      name = "$A"
      expr = "up"
    }
    queries {
      name = "$B"
      expr = "rate(http_requests_total[5m])"
    }
  }
`
	simpleCondition := `
  condition_config {
    type                      = "PROMETHEUS_MULTI_CONDITION"
    enable_severity_suppression = true
    triggers {
      expression_type = "SIMPLE"
      query_name      = "$A"
      operator        = "GT"
      threshold       = 0
      duration_secs   = 60
      severity        = "ERROR"
    }
    triggers {
      expression_type = "SIMPLE"
      query_name      = "$B"
      operator        = "LT"
      threshold       = 100
      duration_secs   = 60
      severity        = "WARNING"
    }
  }
`
	compositeCondition := `
  condition_config {
    type                      = "PROMETHEUS_MULTI_CONDITION"
    enable_severity_suppression = false
    triggers {
      expression_type = "COMPOSITE"
      logic_operator  = "AND"
      duration_secs   = 60
      severity        = "CRITICAL"
      conditions {
        query_name = "$A"
        operator   = "GT"
        threshold  = 0
      }
      conditions {
        query_name = "$B"
        operator   = "LT"
        threshold  = 10
      }
    }
    triggers {
      expression_type = "SIMPLE"
      query_name      = "$A"
      operator        = "PRESENT"
      duration_secs   = 60
      severity        = "INFO"
    }
  }
`
	config := func(condition string) string {
		return testAccCmsAlertRuleV2AdditionalConfig(name, testAccCmsAlertRuleV2PrometheusInstanceDependencies, `  datasource_config {
    type        = "PROMETHEUS"
    instance_id = alicloud_cms_prometheus_instance.default.id
  }`, query, condition, "", "")
	}
	testAccCmsAlertRuleV2AdditionalRun(t,
		resource.TestStep{Config: config(simpleCondition), Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceId, "query_config.0.enable_data_complete_check", "true"),
			resource.TestCheckResourceAttr(resourceId, "query_config.0.queries.0.name", "$A"),
			resource.TestCheckResourceAttr(resourceId, "query_config.0.queries.1.expr", "rate(http_requests_total[5m])"),
			resource.TestCheckResourceAttr(resourceId, "condition_config.0.enable_severity_suppression", "true"),
			resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.expression_type", "SIMPLE"),
			resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.query_name", "$A"),
			resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.threshold", "0"),
			resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.1.query_name", "$B"),
			resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.1.severity", "WARNING"),
		)},
		resource.TestStep{
			Config: config(compositeCondition),
			ConfigPlanChecks: resource.ConfigPlanChecks{PostApplyPreRefresh: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
			}},
			PlanOnly:           true,
			ExpectNonEmptyPlan: true,
		},
		resource.TestStep{
			Config: config(compositeCondition),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
			}},
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.enable_severity_suppression", "false"),
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.expression_type", "COMPOSITE"),
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.logic_operator", "AND"),
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.conditions.0.query_name", "$A"),
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.conditions.0.expression_type", "SIMPLE"),
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.conditions.0.threshold", "0"),
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.conditions.1.operator", "LT"),
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.conditions.1.threshold", "10"),
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.duration_secs", "60"),
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.1.expression_type", "SIMPLE"),
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.1.operator", "PRESENT"),
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.1.severity", "INFO"),
			),
		},
	)
}

func TestAccAliCloudCmsAlertRuleV2_umodelMultiCondition(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	query := `
  query_config {
    type          = "UMODEL_METRICSET_MULTI_QUERY"
    entity_domain = "apm"
    entity_type   = "apm.service"
    queries {
      name       = "$A"
      metric_set = "apm.metric.apm.service"
      metric     = "request_count"
      label_filters {
        name     = "env"
        operator = "="
        value    = "prod"
      }
      label_filters {
        name     = "app"
        operator = "="
        value    = "web"
      }
    }
    queries {
      name       = "$B"
      metric_set = "apm.metric.apm.service"
      metric     = "request_count"
      label_filters {
        name     = "env"
        operator = "!="
        value    = "test"
      }
    }
  }
`
	simpleCondition := `
  condition_config {
    type          = "UMODEL_METRICSET_MULTI_CONDITION"
    duration_secs = 60
    triggers {
      expression_type = "SIMPLE"
      query_name      = "$A"
      operator        = "GT"
      threshold       = 1
      severity        = "ERROR"
    }
  }
`
	compositeCondition := `
  condition_config {
    type          = "UMODEL_METRICSET_MULTI_CONDITION"
    duration_secs = 60
    triggers {
      expression_type = "COMPOSITE"
      logic_operator  = "OR"
      severity        = "CRITICAL"
      conditions {
        query_name = "$A"
        operator   = "GT"
        threshold  = 1
      }
      conditions {
        query_name      = "$B"
        operator        = "OUT_OF_BAND"
        baseline_period = "DAILY"
        abs_deviation   = 0.5
      }
    }
  }
`
	config := func(condition string) string {
		return testAccCmsAlertRuleV2AdditionalConfig(name, "", `  datasource_config { type = "UMODEL" }`, query, condition, "", "")
	}
	configWithQuery := func(queryValue, condition string) string {
		return testAccCmsAlertRuleV2AdditionalConfig(name, "", `  datasource_config { type = "UMODEL" }`, queryValue, condition, "", "")
	}
	reorderedQueries := `
  query_config {
    type          = "UMODEL_METRICSET_MULTI_QUERY"
    entity_domain = "apm"
    entity_type   = "apm.service"
    queries {
      name       = "$B"
      metric_set = "apm.metric.apm.service"
      metric     = "request_count"
      label_filters {
        name     = "env"
        operator = "!="
        value    = "test"
      }
    }
    queries {
      name       = "$A"
      metric_set = "apm.metric.apm.service"
      metric     = "request_count"
      label_filters {
        name     = "env"
        operator = "="
        value    = "prod"
      }
      label_filters {
        name     = "app"
        operator = "="
        value    = "web"
      }
    }
  }
`
	reorderedLabels := `
  query_config {
    type          = "UMODEL_METRICSET_MULTI_QUERY"
    entity_domain = "apm"
    entity_type   = "apm.service"
    queries {
      name       = "$B"
      metric_set = "apm.metric.apm.service"
      metric     = "request_count"
      label_filters {
        name     = "env"
        operator = "!="
        value    = "test"
      }
    }
    queries {
      name       = "$A"
      metric_set = "apm.metric.apm.service"
      metric     = "request_count"
      label_filters {
        name     = "app"
        operator = "="
        value    = "web"
      }
      label_filters {
        name     = "env"
        operator = "="
        value    = "prod"
      }
    }
  }
`
	reorderedConditions := `
  condition_config {
    type          = "UMODEL_METRICSET_MULTI_CONDITION"
    duration_secs = 60
    triggers {
      expression_type = "COMPOSITE"
      logic_operator  = "OR"
      severity        = "CRITICAL"
      conditions {
        query_name      = "$B"
        operator        = "OUT_OF_BAND"
        baseline_period = "DAILY"
        abs_deviation   = 0.5
      }
      conditions {
        query_name = "$A"
        operator   = "GT"
        threshold  = 1
      }
    }
  }
`
	testAccCmsAlertRuleV2AdditionalRun(t,
		resource.TestStep{Config: config(simpleCondition), Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceId, "query_config.0.queries.0.name", "$A"),
			resource.TestCheckResourceAttr(resourceId, "query_config.0.queries.0.metric_set", "apm.metric.apm.service"),
			resource.TestCheckResourceAttr(resourceId, "query_config.0.queries.0.label_filters.0.value", "prod"),
			resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.expression_type", "SIMPLE"),
			resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.query_name", "$A"),
		)},
		resource.TestStep{
			Config: config(compositeCondition),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
			}},
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.expression_type", "COMPOSITE"),
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.conditions.1.operator", "OUT_OF_BAND"),
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.conditions.1.sensitivity", "MEDIUM"),
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.conditions.1.baseline_period", "DAILY"),
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.conditions.1.abs_deviation", "0.5"),
			),
		},
		resource.TestStep{
			Config: configWithQuery(reorderedQueries, compositeCondition),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
			}},
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(resourceId, "query_config.0.queries.0.name", "$B"),
				resource.TestCheckResourceAttr(resourceId, "query_config.0.queries.1.name", "$A"),
			),
		},
		resource.TestStep{
			Config: configWithQuery(reorderedLabels, compositeCondition),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
			}},
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(resourceId, "query_config.0.queries.1.label_filters.0.name", "app"),
				resource.TestCheckResourceAttr(resourceId, "query_config.0.queries.1.label_filters.1.name", "env"),
			),
		},
		resource.TestStep{
			Config: configWithQuery(reorderedLabels, reorderedConditions),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
			}},
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.conditions.0.query_name", "$B"),
				resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.conditions.1.query_name", "$A"),
			),
		},
	)
}

func TestAccAliCloudCmsAlertRuleV2_multiCompositeConditionsOrder(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccCmsAlertRuleV2CommonDependence)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2AdditionalCheckDestroy,
		Steps: []resource.TestStep{
			{Config: testAccCmsAlertRuleV2CommonDependence(name), Check: testAccCmsAlertRuleV2PrepareNotificationTargets(t)},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name":              "${var.name}",
					"content_template":          "alert on $${metric}",
					"enabled":                   "true",
					"workspace":                 "${alicloud_cms_workspace.default.id}",
					"schedule_config":           []map[string]interface{}{{"type": "FIXED", "interval_secs": "60"}},
					"action_integration_config": []map[string]interface{}{{"enabled": "false"}},
					"arms_integration_config":   []map[string]interface{}{{"enabled": "false"}},
					"notify_config": []map[string]interface{}{{
						"type":     "DIRECT_NOTIFY",
						"channels": []map[string]interface{}{{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}}},
					}},
					"datasource_config": []map[string]interface{}{{"type": "UMODEL"}},
					"query_config": []map[string]interface{}{{
						"type": "UMODEL_METRICSET_MULTI_QUERY", "entity_domain": "apm", "entity_type": "apm.service",
						"queries": []map[string]interface{}{
							{"name": "$A", "metric_set": "apm.metric.apm.service", "metric": "request_count"},
							{"name": "$B", "metric_set": "apm.metric.apm.service", "metric": "request_count"},
						},
					}},
					"condition_config": []map[string]interface{}{{
						"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": "60",
						"triggers": []map[string]interface{}{{
							"expression_type": "COMPOSITE", "logic_operator": "OR", "severity": "CRITICAL",
							"conditions": []map[string]interface{}{
								{"query_name": "$A", "operator": "GT", "threshold": "1"},
								{"query_name": "$B", "operator": "GT", "threshold": "2"},
							},
						}},
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.conditions.0.query_name", "$A"),
					resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.conditions.1.query_name", "$B"),
				),
			},
			{ResourceName: resourceId, ImportState: true, ImportStateVerify: true},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name":              "${var.name}",
					"content_template":          "alert on $${metric}",
					"enabled":                   "true",
					"workspace":                 "${alicloud_cms_workspace.default.id}",
					"schedule_config":           []map[string]interface{}{{"type": "FIXED", "interval_secs": "60"}},
					"action_integration_config": []map[string]interface{}{{"enabled": "false"}},
					"arms_integration_config":   []map[string]interface{}{{"enabled": "false"}},
					"notify_config": []map[string]interface{}{{
						"type":     "DIRECT_NOTIFY",
						"channels": []map[string]interface{}{{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}}},
					}},
					"datasource_config": []map[string]interface{}{{"type": "UMODEL"}},
					"query_config": []map[string]interface{}{{
						"type": "UMODEL_METRICSET_MULTI_QUERY", "entity_domain": "apm", "entity_type": "apm.service",
						"queries": []map[string]interface{}{
							{"name": "$A", "metric_set": "apm.metric.apm.service", "metric": "request_count"},
							{"name": "$B", "metric_set": "apm.metric.apm.service", "metric": "request_count"},
						},
					}},
					"condition_config": []map[string]interface{}{{
						"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": "60",
						"triggers": []map[string]interface{}{{
							"expression_type": "COMPOSITE", "logic_operator": "OR", "severity": "CRITICAL",
							"conditions": []map[string]interface{}{
								{"query_name": "$B", "operator": "GT", "threshold": "2"},
								{"query_name": "$A", "operator": "GT", "threshold": "1"},
							},
						}},
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.conditions.0.query_name", "$B"),
					resource.TestCheckResourceAttr(resourceId, "condition_config.0.triggers.0.conditions.1.query_name", "$A"),
				),
			},
			{ResourceName: resourceId, ImportState: true, ImportStateVerify: true},
		},
	})
}

func TestAccAliCloudCmsAlertRuleV2_multiQueryLabelFiltersOrder(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccCmsAlertRuleV2CommonDependence)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2AdditionalCheckDestroy,
		Steps: []resource.TestStep{
			{Config: testAccCmsAlertRuleV2CommonDependence(name), Check: testAccCmsAlertRuleV2PrepareNotificationTargets(t)},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name":              "${var.name}",
					"content_template":          "alert on $${metric}",
					"enabled":                   "true",
					"workspace":                 "${alicloud_cms_workspace.default.id}",
					"schedule_config":           []map[string]interface{}{{"type": "FIXED", "interval_secs": "60"}},
					"action_integration_config": []map[string]interface{}{{"enabled": "false"}},
					"arms_integration_config":   []map[string]interface{}{{"enabled": "false"}},
					"notify_config": []map[string]interface{}{{
						"type":     "DIRECT_NOTIFY",
						"channels": []map[string]interface{}{{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}}},
					}},
					"datasource_config": []map[string]interface{}{{"type": "UMODEL"}},
					"query_config": []map[string]interface{}{{
						"type": "UMODEL_METRICSET_MULTI_QUERY", "entity_domain": "apm", "entity_type": "apm.service",
						"queries": []map[string]interface{}{
							{
								"name": "$A", "metric_set": "apm.metric.apm.service", "metric": "request_count",
								"label_filters": []map[string]interface{}{
									{"name": "env", "operator": "=", "value": "prod"},
									{"name": "app", "operator": "=", "value": "web"},
								},
							},
							{
								"name": "$B", "metric_set": "apm.metric.apm.service", "metric": "request_count",
								"label_filters": []map[string]interface{}{{"name": "env", "operator": "!=", "value": "test"}},
							},
						},
					}},
					"condition_config": []map[string]interface{}{{
						"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": "60",
						"triggers": []map[string]interface{}{{
							"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "threshold": "1", "severity": "ERROR",
						}},
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "query_config.0.queries.0.label_filters.0.name", "env"),
					resource.TestCheckResourceAttr(resourceId, "query_config.0.queries.0.label_filters.1.name", "app"),
				),
			},
			{ResourceName: resourceId, ImportState: true, ImportStateVerify: true},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name":              "${var.name}",
					"content_template":          "alert on $${metric}",
					"enabled":                   "true",
					"workspace":                 "${alicloud_cms_workspace.default.id}",
					"schedule_config":           []map[string]interface{}{{"type": "FIXED", "interval_secs": "60"}},
					"action_integration_config": []map[string]interface{}{{"enabled": "false"}},
					"arms_integration_config":   []map[string]interface{}{{"enabled": "false"}},
					"notify_config": []map[string]interface{}{{
						"type":     "DIRECT_NOTIFY",
						"channels": []map[string]interface{}{{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}}},
					}},
					"datasource_config": []map[string]interface{}{{"type": "UMODEL"}},
					"query_config": []map[string]interface{}{{
						"type": "UMODEL_METRICSET_MULTI_QUERY", "entity_domain": "apm", "entity_type": "apm.service",
						"queries": []map[string]interface{}{
							{
								"name": "$A", "metric_set": "apm.metric.apm.service", "metric": "request_count",
								"label_filters": []map[string]interface{}{
									{"name": "app", "operator": "=", "value": "web"},
									{"name": "env", "operator": "=", "value": "prod"},
								},
							},
							{
								"name": "$B", "metric_set": "apm.metric.apm.service", "metric": "request_count",
								"label_filters": []map[string]interface{}{{"name": "env", "operator": "!=", "value": "test"}},
							},
						},
					}},
					"condition_config": []map[string]interface{}{{
						"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": "60",
						"triggers": []map[string]interface{}{{
							"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "threshold": "1", "severity": "ERROR",
						}},
					}},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "query_config.0.queries.0.label_filters.0.name", "app"),
					resource.TestCheckResourceAttr(resourceId, "query_config.0.queries.0.label_filters.1.name", "env"),
				),
			},
			{ResourceName: resourceId, ImportState: true, ImportStateVerify: true},
		},
	})
}

func TestAccAliCloudCmsAlertRuleV2_basic13051(t *testing.T) {
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	condition := `
  condition_config {
    type            = "CLOUD_MONITORING_CONDITION"
    escalation_type = "SIMPLE"
    no_data_policy  = "KEEP_LAST_STATE"
    simple_escalation {
      metric_name = "CPUUtilization"
      period      = 60
      escalations {
        comparison_operator = ">"
        statistics          = "Average"
        threshold           = "90"
        times               = 1
        severity            = "CRITICAL"
      }
    }
  }
`
	config := testAccCmsAlertRuleV2AdditionalConfig(name, "", `  datasource_config { type = "CLOUD_MONITORING" }`, testAccCmsAlertRuleV2CloudQuery, condition, "", "")
	testAccCmsAlertRuleV2AdditionalBasic(t, config,
		resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.no_data_policy", "KEEP_LAST_STATE"),
		resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.simple_escalation.0.escalations.#", "1"),
	)
}

func TestAccAliCloudCmsAlertRuleV2_basic13052(t *testing.T) {
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	condition := `
  condition_config {
    type            = "CLOUD_MONITORING_CONDITION"
    escalation_type = "COMPOSITE"
    no_data_policy  = "NO_DATA_TO_OK"
    composite_escalation {
      relation = "AND"
      severity = "CRITICAL"
      times    = 1
      escalations {
        metric_name         = "CPUUtilization"
        comparison_operator = ">"
        statistics          = "Average"
        threshold           = "90"
        period              = 60
      }
      escalations {
        metric_name         = "memory_usedutilization"
        comparison_operator = ">"
        statistics          = "Average"
        threshold           = "80"
        period              = 60
      }
    }
  }
`
	config := testAccCmsAlertRuleV2AdditionalConfig(name, "", `  datasource_config { type = "CLOUD_MONITORING" }`, testAccCmsAlertRuleV2CloudQuery, condition, "", "")
	testAccCmsAlertRuleV2AdditionalBasic(t, config,
		resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.no_data_policy", "NO_DATA_TO_OK"),
		resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.composite_escalation.0.escalations.#", "2"),
	)
}

func TestAccAliCloudCmsAlertRuleV2_basic13053(t *testing.T) {
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	condition := `
  condition_config {
    type                = "APM_SIMPLE_CONDITION"
    operator            = "GT"
    aggregate           = "SUM"
    no_data_policy      = "APPEND_VALUE"
    no_data_append_value = 0
    threshold_list {
      severity  = "CRITICAL"
      threshold = 1000
    }
  }
`
	config := testAccCmsAlertRuleV2ApmAdditionalConfig(name, "", `  datasource_config { type = "APM" }`, testAccCmsAlertRuleV2ApmQuery, condition, "", "")
	testAccCmsAlertRuleV2ApmAdditionalBasic(t, name, config,
		resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.no_data_policy", "APPEND_VALUE"),
		resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.no_data_append_value", "0"),
	)
}

func TestAccAliCloudCmsAlertRuleV2_basic13054(t *testing.T) {
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	condition := `
  condition_config {
    type           = "APM_COMPOSITE_CONDITION"
    relation       = "AND"
    severity       = "CRITICAL"
    no_data_policy = "NO_DATA_TO_ALERT"
    compare_list {
      operator  = "GT"
      aggregate = "SUM"
      threshold = 1000
    }
    compare_list {
      operator  = "GT"
      aggregate = "AVG"
      threshold = 500
    }
  }
`
	config := testAccCmsAlertRuleV2ApmAdditionalConfig(name, "", `  datasource_config { type = "APM" }`, testAccCmsAlertRuleV2ApmMultiMeasureQuery, condition, "", "")
	testAccCmsAlertRuleV2ApmAdditionalBasic(t, name, config,
		resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.no_data_policy", "NO_DATA_TO_ALERT"),
		resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.compare_list.#", "2"),
	)
}

func TestAccAliCloudCmsAlertRuleV2_prometheusNoDataSeverity(t *testing.T) {
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	query := `
  query_config {
    type   = "PROMETHEUS_SINGLE_QUERY"
    expr   = "sum(rate(http_requests_total[5m])) > 1"
  }
`
	condition := `
  condition_config {
    type                  = "PROMETHEUS_SIMPLE_CONDITION"
    severity              = "CRITICAL"
    duration_secs         = 60
    no_data_policy        = "NO_DATA_TO_ALERT"
    no_data_alert_severity = "WARN"
  }
`
	config := testAccCmsAlertRuleV2AdditionalConfig(name, testAccCmsAlertRuleV2PrometheusInstanceDependencies, `  datasource_config {
    type        = "PROMETHEUS"
    instance_id = alicloud_cms_prometheus_instance.default.id
  }`, query, condition, "", "")
	testAccCmsAlertRuleV2AdditionalBasicWithGeneratedImport(t, config,
		testAccCmsAlertRuleV2CheckNoDataAPI(t, "noDataAlertSeverity", true),
		resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.no_data_policy", "NO_DATA_TO_ALERT"),
		resource.TestCheckResourceAttrSet("alicloud_cms_alert_rule_v2.default", "condition_config.0.no_data_alert_severity"),
	)
}

func TestAccAliCloudCmsAlertRuleV2_noDataValidation(t *testing.T) {
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	conditions := []struct {
		config  string
		wantErr string
	}{
		{
			config: `  condition_config {
    type           = "UMODEL_METRICSET_CONDITION"
    no_data_policy = "NO_DATA_TO_ALERT"
  }`,
			wantErr: "no_data_policy is not supported",
		},
		{
			config: `  condition_config {
    type           = "UMODEL_METRICSET_MULTI_CONDITION"
    no_data_policy = "NO_DATA_TO_ALERT"
  }`,
			wantErr: "no_data_policy is not supported",
		},
		{
			config: `  condition_config {
    type                  = "UMODEL_METRICSET_CONDITION"
    no_data_alert_severity = "WARNING"
  }`,
			wantErr: "no_data_alert_severity is only supported for Prometheus",
		},
		{
			config: `  condition_config {
    type                  = "UMODEL_METRICSET_MULTI_CONDITION"
    no_data_alert_severity = "WARNING"
  }`,
			wantErr: "no_data_alert_severity is only supported for Prometheus",
		},
		{
			config: `  condition_config {
    type                 = "UMODEL_METRICSET_CONDITION"
    no_data_duration_secs = 300
  }`,
			wantErr: "no_data_duration_secs is reserved",
		},
		{
			config: `  condition_config {
    type                 = "UMODEL_METRICSET_MULTI_CONDITION"
    no_data_duration_secs = 300
  }`,
			wantErr: "no_data_duration_secs is reserved",
		},
		{
			config: `  condition_config {
    type                 = "UMODEL_METRICSET_CONDITION"
    no_data_duration_secs = 0
  }`,
			wantErr: "no_data_duration_secs is reserved",
		},
		{
			config: `  condition_config {
    type                 = "UMODEL_METRICSET_MULTI_CONDITION"
    no_data_duration_secs = 0
  }`,
			wantErr: "no_data_duration_secs is reserved",
		},
	}
	steps := make([]resource.TestStep, 0, len(conditions))
	for _, condition := range conditions {
		steps = append(steps, resource.TestStep{
			Config:      testAccCmsAlertRuleV2AdditionalConfig(name, "", `  datasource_config { type = "UMODEL" }`, testAccCmsAlertRuleV2MetricQuery, condition.config, "", ""),
			ExpectError: regexp.MustCompile(condition.wantErr),
		})
	}
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps:                    steps,
	})
}

func TestAccAliCloudCmsAlertRuleV2_slsLogDatasource(t *testing.T) {
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	dependencies := `
resource "alicloud_log_project" "default" {
  name = var.name
}
resource "alicloud_log_store" "default" {
  project = alicloud_log_project.default.name
  name    = "${var.name}-store"
}
`
	datasource := `
  datasource_config {
    type    = "SLS"
    project = alicloud_log_project.default.name
    stores {
      store      = alicloud_log_store.default.name
      store_type = "LOG"
    }
  }
`
	query := `
  query_config {
    type       = "SLS_MULTI_QUERY"
    group_type = "none"
    queries {
      expr      = "*"
      time_unit = "minute"
      start     = 0
      end       = 600
    }
  }
`
	condition := `
  condition_config {
    type               = "SLS_MULTI_CONDITION"
    alert_count        = 1
    no_data_alert_level = "WARN"
    triggers {
      operator        = "HAS_DATA_MATCH_COUNT"
      condition       = "content: error"
      count_condition = "__count__ > 0"
      severity        = "ERROR"
    }
  }
`
	config := testAccCmsAlertRuleV2AdditionalConfig(name, dependencies, datasource, query, condition, "", "")
	testAccCmsAlertRuleV2AdditionalBasicWithGeneratedImport(t, config,
		testAccCmsAlertRuleV2CheckNoDataAPI(t, "noDataAlertLevel", false),
		resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "datasource_config.0.stores.#", "1"),
		resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.queries.0.start", "0"),
		resource.TestCheckResourceAttrSet("alicloud_cms_alert_rule_v2.default", "condition_config.0.no_data_alert_level"),
	)
}

func TestAccAliCloudCmsAlertRuleV2_umodelLogSet(t *testing.T) {
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	query := `
  query_config {
    type        = "UMODEL_LOGSET_QUERY"
    log_set     = "terraform-logset"
    expr        = "* | select count(*) as total"
    window_secs = 60
    offset_secs = 30
  }
`
	condition := `
  condition_config {
    type            = "UMODEL_LOGSET_CONDITION"
    match_operator  = "CONTAINS"
    match_field     = "content"
    match_value     = "error"
    count_operator  = "GT"
    count_threshold = 0
    duration_secs   = 60
    severity        = "ERROR"
  }
`
	config := testAccCmsAlertRuleV2AdditionalConfig(name, "", `  datasource_config { type = "UMODEL" }`, query, condition, "", "")
	testAccCmsAlertRuleV2AdditionalBasic(t, config,
		resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.log_set", "terraform-logset"),
		resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.offset_secs", "30"),
		resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.match_operator", "CONTAINS"),
		resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.match_field", "content"),
		resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.match_value", "error"),
		resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.count_operator", "GT"),
		resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.count_threshold", "0"),
	)
}

func TestAccAliCloudCmsAlertRuleV2_observeResourceRca(t *testing.T) {
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	observe := `
  observe_resource_config {
    relation_type = "ALL"
    resources     = []
  }
`
	rca := `
  rca_config {
    enable_rca            = true
    digital_employee_name = "employee-a"
  }
`
	workspaceConfig := func(rca string) string {
		config := testAccCmsAlertRuleV2AdditionalConfig(name, "", `  datasource_config { type = "UMODEL" }`, testAccCmsAlertRuleV2MetricQuery, testAccCmsAlertRuleV2MetricCondition, observe, rca)
		config = strings.Replace(config, `
resource "alicloud_log_project" "workspace" {
  name = "${var.name}-ws"
}

resource "alicloud_cms_workspace" "default" {
  workspace_name = var.name
  sls_project    = alicloud_log_project.workspace.name
}
`, "", 1)
		return strings.Replace(config, `workspace       = "${alicloud_cms_workspace.default.id}"`, `workspace       = var.cms_apm_workspace`, 1)
	}
	config := workspaceConfig(rca)
	updated := workspaceConfig(`
  rca_config {
    enable_rca            = true
    digital_employee_name = "employee-b"
  }
`)
	omitted := workspaceConfig(`
  rca_config {
    enable_rca = true
  }
`)
	invalidClear := workspaceConfig(`
  rca_config {
    enable_rca            = true
    digital_employee_name = ""
  }
`)
	disabled := workspaceConfig(`
  rca_config {
    enable_rca            = false
    digital_employee_name = "employee-b"
  }
`)
	cleared := workspaceConfig(`
  rca_config {
    enable_rca            = false
    digital_employee_name = ""
  }
`)
	testAccCmsAlertRuleV2Run(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			fixtureProvider := sdkv2.Provider()
			raw := sdkterraform.NewResourceConfigRaw(testAccCmsAlertRuleV2ProviderConfig())
			if diagnostics := fixtureProvider.Configure(context.Background(), raw); diagnostics.HasError() {
				t.Fatalf("configuring the provider for the default CMS workspace: %v", diagnostics)
			}
			accountId, err := fixtureProvider.Meta().(*client.AliyunClient).AccountId()
			if err != nil {
				t.Fatalf("reading the account for the default CMS workspace: %v", err)
			}
			t.Setenv("TF_VAR_cms_apm_workspace", fmt.Sprintf("default-cms-%s-%s", accountId, testAccCmsAlertRuleV2Region()))
		},
		Steps: []resource.TestStep{
			{Config: config, Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "observe_resource_config.0.relation_type", "ALL"),
				resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "rca_config.0.digital_employee_name", "employee-a"),
			)},
			{Config: updated, Check: resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "rca_config.0.digital_employee_name", "employee-b")},
			{Config: omitted, Check: resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "rca_config.0.digital_employee_name", "employee-b")},
			{Config: invalidClear, PlanOnly: true, ExpectError: regexp.MustCompile("rca_config.digital_employee_name must be non-empty when rca_config.enable_rca is true")},
			{Config: disabled, ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction("alicloud_cms_alert_rule_v2.default", plancheck.ResourceActionReplace),
			}}, Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "rca_config.0.enable_rca", "false"),
				resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "rca_config.0.digital_employee_name", "employee-b"),
			)},
			{Config: cleared, Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "rca_config.0.enable_rca", "false"),
				resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "rca_config.0.digital_employee_name", ""),
			)},
		},
	})
}

func TestAccAliCloudCmsAlertRuleV2_queryConfigGroupRelation(t *testing.T) {
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	dependencies := `
resource "alicloud_cms_monitor_group" "default" {
  monitor_group_name = var.name
}
`
	query := `
  query_config {
    type          = "CLOUD_MONITORING_QUERY"
    namespace     = "acs_ecs_dashboard"
    relation_type = "GROUP"
    group_id      = alicloud_cms_monitor_group.default.id
  }
`
	observe := `
  observe_resource_config {
    relation_type    = "GROUP_V1"
    resources        = [alicloud_cms_monitor_group.default.id]
    namespace        = "acs_ecs_dashboard"
    product_category = "ecs"
  }
`
	condition := `
  condition_config {
    type            = "CLOUD_MONITORING_CONDITION"
    escalation_type = "SIMPLE"
    simple_escalation {
      metric_name = "CPUUtilization"
      period      = 60
      escalations {
        comparison_operator = ">"
        statistics          = "Average"
        threshold           = "90"
        times               = 1
        severity            = "CRITICAL"
      }
    }
  }
`
	config := testAccCmsAlertRuleV2AdditionalConfig(name, dependencies, `  datasource_config {
    type             = "CLOUD_MONITORING"
    product_category = "ecs"
  }`, query, condition, observe, "")
	testAccCmsAlertRuleV2AdditionalBasic(t, config,
		resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.relation_type", "GROUP"),
		resource.TestCheckResourceAttrPair("alicloud_cms_alert_rule_v2.default", "query_config.0.group_id", "alicloud_cms_monitor_group.default", "id"),
		resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "observe_resource_config.0.product_category", "ecs"),
	)
}

func TestAccAliCloudCmsAlertRuleV2_observeResourceConfigProductCategoryReplacement(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	config := func(productCategory string) string {
		namespace := "acs_ecs_dashboard"
		metricName := "CPUUtilization"
		instanceId := "i-test"
		if productCategory == "rds" {
			namespace = "acs_rds_dashboard"
			metricName = "CpuUsage"
			instanceId = "rm-test"
		}
		datasource := fmt.Sprintf(`
  datasource_config {
    type             = "CLOUD_MONITORING"
    product_category = %q
  }
`, productCategory)
		query := fmt.Sprintf(`
  query_config {
    type          = "CLOUD_MONITORING_QUERY"
    namespace     = %q
    relation_type = "INSTANCE"
    dimensions = [
      { instanceId = %q },
    ]
  }
`, namespace, instanceId)
		condition := fmt.Sprintf(`
  condition_config {
    type            = "CLOUD_MONITORING_CONDITION"
    escalation_type = "SIMPLE"
    simple_escalation {
      metric_name = %q
      period      = 60
      escalations {
        comparison_operator = ">"
        statistics          = "Average"
        threshold           = "90"
        times               = 1
        severity            = "CRITICAL"
      }
    }
  }
`, metricName)
		observe := fmt.Sprintf(`
  observe_resource_config {
    relation_type    = "CLOUD_INSTANCE"
    resources        = [%q]
    namespace        = %q
    product_category = %q
  }
`, instanceId, namespace, productCategory)
		return testAccCmsAlertRuleV2AdditionalConfig(name, "", datasource, query, condition, observe, "")
	}
	checkProductCategory := func(expected string) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			rs, ok := s.RootModule().Resources[resourceId]
			if !ok {
				return fmt.Errorf("alert rule not found in state")
			}
			service := cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
			object, err := service.DescribeCmsAlertRuleV2(rs.Primary.ID)
			if err != nil {
				return err
			}
			observe, ok := object["observeResourceConfig"].(map[string]interface{})
			if !ok {
				return fmt.Errorf("observeResourceConfig is missing from API response")
			}
			if observe["productCategory"] != expected {
				return fmt.Errorf("unexpected API observe product category: got %v, want %s", observe["productCategory"], expected)
			}
			return nil
		}
	}
	testAccCmsAlertRuleV2AdditionalRun(t,
		resource.TestStep{
			Config: config("ecs"),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(resourceId, "observe_resource_config.0.product_category", "ecs"),
				checkProductCategory("ecs"),
			),
		},
		resource.TestStep{
			Config: strings.Replace(config("ecs"), "    namespace        = \"acs_ecs_dashboard\"\n    product_category = \"ecs\"", "    namespace        = \"acs_ecs_dashboard\"\n    product_category = \"rds\"", 1),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PostApplyPreRefresh: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
				},
			},
			PlanOnly:           true,
			ExpectNonEmptyPlan: true,
		},
		resource.TestStep{
			Config: config("rds"),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
				},
			},
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(resourceId, "observe_resource_config.0.product_category", "rds"),
				checkProductCategory("rds"),
			),
		},
		resource.TestStep{
			Config: strings.Replace(config("rds"), "    namespace        = \"acs_rds_dashboard\"\n    product_category = \"rds\"", "    namespace        = \"acs_rds_dashboard\"", 1),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PostApplyPreRefresh: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionNoop),
				},
			},
			PlanOnly: true,
		},
		resource.TestStep{
			RefreshState: true,
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(resourceId, "observe_resource_config.0.product_category", "rds"),
				checkProductCategory("rds"),
			),
		},
	)
}

func TestAccAliCloudCmsAlertRuleV2_conditionConfigSimpleEscalationEscalationsOrder(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12929)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2AdditionalCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name":     "${var.name}",
					"content_template": "alert on $${metric}",
					"enabled":          "true",
					"workspace":        "${alicloud_cms_workspace.default.id}",
					"schedule_config": []map[string]interface{}{
						{"type": "FIXED", "interval_secs": "60"},
					},
					"action_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"arms_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
							},
						},
					},
					"datasource_config": []map[string]interface{}{
						{"type": "CLOUD_MONITORING"},
					},
					"query_config": []map[string]interface{}{
						{
							"type":          "CLOUD_MONITORING_QUERY",
							"namespace":     "acs_ecs_dashboard",
							"relation_type": "INSTANCE",
							"dimensions":    []string{"${var.cms_dimension_a}"},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":            "CLOUD_MONITORING_CONDITION",
							"escalation_type": "SIMPLE",
							"simple_escalation": []map[string]interface{}{
								{
									"metric_name": "CPUUtilization",
									"period":      "60",
									"escalations": []map[string]interface{}{
										{"comparison_operator": ">", "statistics": "Average", "threshold": "90", "times": "1", "severity": "CRITICAL"},
										{"comparison_operator": ">", "statistics": "Average", "threshold": "80", "times": "1", "severity": "WARNING"},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.simple_escalation.0.escalations.#", "2"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.simple_escalation.0.escalations.0.severity", "CRITICAL"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.simple_escalation.0.escalations.0.threshold", "90"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.simple_escalation.0.escalations.1.severity", "WARNING"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.simple_escalation.0.escalations.1.threshold", "80"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"action_integration_config"},
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"condition_config": []map[string]interface{}{
						{
							"type":            "CLOUD_MONITORING_CONDITION",
							"escalation_type": "SIMPLE",
							"simple_escalation": []map[string]interface{}{
								{
									"metric_name": "CPUUtilization",
									"period":      "60",
									"escalations": []map[string]interface{}{
										{"comparison_operator": ">", "statistics": "Average", "threshold": "80", "times": "1", "severity": "WARNING"},
										{"comparison_operator": ">", "statistics": "Average", "threshold": "90", "times": "1", "severity": "CRITICAL"},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.simple_escalation.0.escalations.0.severity", "WARNING"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.simple_escalation.0.escalations.0.threshold", "80"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.simple_escalation.0.escalations.1.severity", "CRITICAL"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.simple_escalation.0.escalations.1.threshold", "90"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"action_integration_config"},
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"condition_config": []map[string]interface{}{
						{
							"type":            "CLOUD_MONITORING_CONDITION",
							"escalation_type": "SIMPLE",
							"simple_escalation": []map[string]interface{}{
								{
									"metric_name": "CPUUtilization",
									"period":      "60",
									"escalations": []map[string]interface{}{
										{"comparison_operator": ">", "statistics": "Average", "threshold": "80", "times": "1", "severity": "WARNING"},
										{"comparison_operator": ">", "statistics": "Average", "threshold": "90", "times": "1", "severity": "CRITICAL"},
									},
								},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

func TestAccAliCloudCmsAlertRuleV2_conditionConfigCompositeEscalationEscalationsOrder(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12929)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2AdditionalCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name":     "${var.name}",
					"content_template": "alert on $${metric}",
					"enabled":          "true",
					"workspace":        "${alicloud_cms_workspace.default.id}",
					"schedule_config": []map[string]interface{}{
						{"type": "FIXED", "interval_secs": "60"},
					},
					"action_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"arms_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
							},
						},
					},
					"datasource_config": []map[string]interface{}{
						{"type": "CLOUD_MONITORING"},
					},
					"query_config": []map[string]interface{}{
						{
							"type":          "CLOUD_MONITORING_QUERY",
							"namespace":     "acs_ecs_dashboard",
							"relation_type": "INSTANCE",
							"dimensions":    []string{"${var.cms_dimension_a}"},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type":            "CLOUD_MONITORING_CONDITION",
							"escalation_type": "COMPOSITE",
							"composite_escalation": []map[string]interface{}{
								{
									"relation": "AND",
									"severity": "CRITICAL",
									"times":    "1",
									"escalations": []map[string]interface{}{
										{"metric_name": "CPUUtilization", "comparison_operator": ">", "statistics": "Average", "threshold": "90", "period": "60"},
										{"metric_name": "memory_usedutilization", "comparison_operator": ">", "statistics": "Average", "threshold": "80", "period": "60"},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.composite_escalation.0.escalations.#", "2"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.composite_escalation.0.escalations.0.metric_name", "CPUUtilization"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.composite_escalation.0.escalations.1.metric_name", "memory_usedutilization"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"action_integration_config"},
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"condition_config": []map[string]interface{}{
						{
							"type":            "CLOUD_MONITORING_CONDITION",
							"escalation_type": "COMPOSITE",
							"composite_escalation": []map[string]interface{}{
								{
									"relation": "AND",
									"severity": "CRITICAL",
									"times":    "1",
									"escalations": []map[string]interface{}{
										{"metric_name": "memory_usedutilization", "comparison_operator": ">", "statistics": "Average", "threshold": "80", "period": "60"},
										{"metric_name": "CPUUtilization", "comparison_operator": ">", "statistics": "Average", "threshold": "90", "period": "60"},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.composite_escalation.0.escalations.0.metric_name", "memory_usedutilization"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.composite_escalation.0.escalations.1.metric_name", "CPUUtilization"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"action_integration_config"},
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"condition_config": []map[string]interface{}{
						{
							"type":            "CLOUD_MONITORING_CONDITION",
							"escalation_type": "COMPOSITE",
							"composite_escalation": []map[string]interface{}{
								{
									"relation": "AND",
									"severity": "CRITICAL",
									"times":    "1",
									"escalations": []map[string]interface{}{
										{"metric_name": "memory_usedutilization", "comparison_operator": ">", "statistics": "Average", "threshold": "80", "period": "60"},
										{"metric_name": "CPUUtilization", "comparison_operator": ">", "statistics": "Average", "threshold": "90", "period": "60"},
									},
								},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

func testAccCmsAlertRuleV2SlsOrderDependence(name string) string {
	return testAccCmsAlertRuleV2CommonDependence(name) + `
resource "alicloud_log_project" "default" {
  name = var.name
}
resource "alicloud_log_store" "a" {
  project = alicloud_log_project.default.name
  name    = "${var.name}-a"
}
resource "alicloud_log_store" "b" {
  project = alicloud_log_project.default.name
  name    = "${var.name}-b"
}
`
}

func testAccCmsAlertRuleV2SlsOrderConfig(name, queries, joinings, triggers, stores string) string {
	dependencies := `
resource "alicloud_log_project" "default" {
  name = var.name
}
resource "alicloud_log_store" "a" {
  project = alicloud_log_project.default.name
  name    = "${var.name}-a"
}
resource "alicloud_log_store" "b" {
  project = alicloud_log_project.default.name
  name    = "${var.name}-b"
}
`
	if stores == "" {
		stores = `    stores {
      store      = alicloud_log_store.a.name
      store_type = "LOG"
    }`
	}
	datasource := fmt.Sprintf(`
  datasource_config {
    type    = "SLS"
    project = alicloud_log_project.default.name
%s
  }
`, stores)
	query := fmt.Sprintf(`
  query_config {
    type       = "SLS_MULTI_QUERY"
    group_type = "none"
%s
%s
  }
`, queries, joinings)
	condition := fmt.Sprintf(`
  condition_config {
    type                = "SLS_MULTI_CONDITION"
    no_data_alert_level = "WARNING"
%s
  }
`, triggers)
	return testAccCmsAlertRuleV2AdditionalConfig(name, dependencies, datasource, query, condition, "", "")
}

func TestAccAliCloudCmsAlertRuleV2_datasourceConfigStoresOrder(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccCmsAlertRuleV2SlsOrderDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2AdditionalCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name":     "${var.name}",
					"content_template": "alert on $${metric}",
					"enabled":          "true",
					"workspace":        "${alicloud_cms_workspace.default.id}",
					"schedule_config": []map[string]interface{}{
						{"type": "FIXED", "interval_secs": "60"},
					},
					"action_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"arms_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
							},
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "SLS", "project": "${alicloud_log_project.default.name}",
							"stores": []map[string]interface{}{
								{"store": "${alicloud_log_store.a.name}", "store_type": "LOG"},
								{"store": "${alicloud_log_store.b.name}", "store_type": "LOG"},
							},
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_QUERY", "group_type": "none",
							"queries": []map[string]interface{}{
								{"expr": "*", "time_unit": "minute", "start": "0", "end": "600"},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_CONDITION", "no_data_alert_level": "WARNING",
							"triggers": []map[string]interface{}{
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR"},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "datasource_config.0.stores.#", "2"),
					resource.TestCheckResourceAttrPair("alicloud_cms_alert_rule_v2.default", "datasource_config.0.stores.0.store", "alicloud_log_store.a", "name"),
					resource.TestCheckResourceAttrPair("alicloud_cms_alert_rule_v2.default", "datasource_config.0.stores.1.store", "alicloud_log_store.b", "name"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"datasource_config": []map[string]interface{}{
						{
							"type": "SLS", "project": "${alicloud_log_project.default.name}",
							"stores": []map[string]interface{}{
								{"store": "${alicloud_log_store.b.name}", "store_type": "LOG"},
								{"store": "${alicloud_log_store.a.name}", "store_type": "LOG"},
							},
						},
					},
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
				}},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("alicloud_cms_alert_rule_v2.default", "datasource_config.0.stores.0.store", "alicloud_log_store.b", "name"),
					resource.TestCheckResourceAttrPair("alicloud_cms_alert_rule_v2.default", "datasource_config.0.stores.1.store", "alicloud_log_store.a", "name"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"datasource_config": []map[string]interface{}{
						{
							"type": "SLS", "project": "${alicloud_log_project.default.name}",
							"stores": []map[string]interface{}{
								{"store": "${alicloud_log_store.b.name}", "store_type": "LOG"},
								{"store": "${alicloud_log_store.a.name}", "store_type": "LOG"},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

func TestAccAliCloudCmsAlertRuleV2_slsCustomGroupFieldOrder(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccCmsAlertRuleV2SlsOrderDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2AdditionalCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name":     "${var.name}",
					"content_template": "alert on $${metric}",
					"enabled":          "true",
					"workspace":        "${alicloud_cms_workspace.default.id}",
					"schedule_config": []map[string]interface{}{
						{"type": "FIXED", "interval_secs": "60"},
					},
					"action_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"arms_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
							},
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "SLS", "project": "${alicloud_log_project.default.name}",
							"stores": []map[string]interface{}{
								{"store": "${alicloud_log_store.a.name}", "store_type": "LOG"},
							},
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_QUERY", "group_type": "custom",
							"group_field_list": []string{"hostName", "content"},
							"queries": []map[string]interface{}{
								{"expr": "*", "time_unit": "minute", "start": "0", "end": "600"},
								{"expr": "status: 500", "time_unit": "minute", "window": "300"},
							},
							"joinings": []map[string]interface{}{
								{
									"type": "InnerJoin",
									"conditions": []map[string]interface{}{
										{"lhs_field": "$0.id", "rhs_field": "$1.id", "operator": "=="},
									},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_CONDITION", "no_data_alert_level": "WARNING", "alert_count": "2",
							"triggers": []map[string]interface{}{
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR"},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "query_config.0.group_type", "custom"),
					resource.TestCheckResourceAttr(resourceId, "query_config.0.group_field_list.0", "hostName"),
					resource.TestCheckResourceAttr(resourceId, "query_config.0.group_field_list.1", "content"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"status"},
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_QUERY", "group_type": "custom",
							"group_field_list": []string{"content", "hostName"},
							"queries": []map[string]interface{}{
								{"expr": "*", "time_unit": "minute", "start": "0", "end": "600"},
								{"expr": "status: 500", "time_unit": "minute", "window": "300"},
							},
							"joinings": []map[string]interface{}{
								{
									"type": "InnerJoin",
									"conditions": []map[string]interface{}{
										{"lhs_field": "$0.id", "rhs_field": "$1.id", "operator": "=="},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "query_config.0.group_type", "custom"),
					resource.TestCheckResourceAttr(resourceId, "query_config.0.group_field_list.0", "content"),
					resource.TestCheckResourceAttr(resourceId, "query_config.0.group_field_list.1", "hostName"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"status"},
			},
			{
				Config:    testAccConfig(map[string]interface{}{}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

func TestAccAliCloudCmsAlertRuleV2_queryConfigQueriesOrder(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccCmsAlertRuleV2SlsOrderDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2AdditionalCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name":     "${var.name}",
					"content_template": "alert on $${metric}",
					"enabled":          "true",
					"workspace":        "${alicloud_cms_workspace.default.id}",
					"schedule_config": []map[string]interface{}{
						{"type": "FIXED", "interval_secs": "60"},
					},
					"action_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"arms_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
							},
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "SLS", "project": "${alicloud_log_project.default.name}",
							"stores": []map[string]interface{}{
								{"store": "${alicloud_log_store.a.name}", "store_type": "LOG"},
							},
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_QUERY", "group_type": "none",
							"queries": []map[string]interface{}{
								{"expr": "*", "time_unit": "minute", "start": "0", "end": "300"},
								{"expr": "*", "time_unit": "minute", "start": "0", "end": "600"},
							},
							"joinings": []map[string]interface{}{{"type": "NoJoin"}},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_CONDITION", "no_data_alert_level": "WARNING",
							"triggers": []map[string]interface{}{
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR"},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.queries.#", "2"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.queries.0.expr", "*"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.queries.0.end", "300"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.queries.1.expr", "*"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.queries.1.end", "600"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"status"},
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_QUERY", "group_type": "none",
							"queries": []map[string]interface{}{
								{"expr": "*", "time_unit": "minute", "start": "0", "end": "600"},
								{"expr": "*", "time_unit": "minute", "start": "0", "end": "300"},
							},
							"joinings": []map[string]interface{}{{"type": "NoJoin"}},
						},
					},
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
				}},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.queries.0.expr", "*"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.queries.0.end", "600"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.queries.1.expr", "*"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.queries.1.end", "300"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"status"},
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_QUERY", "group_type": "none",
							"queries": []map[string]interface{}{
								{"expr": "*", "time_unit": "minute", "start": "0", "end": "600"},
								{"expr": "*", "time_unit": "minute", "start": "0", "end": "300"},
							},
							"joinings": []map[string]interface{}{{"type": "NoJoin"}},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

func TestAccAliCloudCmsAlertRuleV2_queryConfigJoiningsOrder(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccCmsAlertRuleV2SlsOrderDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2AdditionalCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name":     "${var.name}",
					"content_template": "alert on $${metric}",
					"enabled":          "true",
					"workspace":        "${alicloud_cms_workspace.default.id}",
					"schedule_config": []map[string]interface{}{
						{"type": "FIXED", "interval_secs": "60"},
					},
					"action_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"arms_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
							},
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "SLS", "project": "${alicloud_log_project.default.name}",
							"stores": []map[string]interface{}{
								{"store": "${alicloud_log_store.a.name}", "store_type": "LOG"},
							},
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_QUERY", "group_type": "none",
							"queries": []map[string]interface{}{
								{"expr": "*", "time_unit": "minute", "start": "0", "end": "600"},
								{"expr": "status: 200", "time_unit": "minute", "start": "0", "end": "600"},
								{"expr": "status: 500", "time_unit": "minute", "start": "0", "end": "600"},
							},
							"joinings": []map[string]interface{}{
								{"type": "CrossJoin"},
								{"type": "Concat"},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_CONDITION", "no_data_alert_level": "WARNING",
							"triggers": []map[string]interface{}{
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR"},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.joinings.#", "2"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.joinings.0.type", "CrossJoin"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.joinings.1.type", "Concat"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_QUERY", "group_type": "none",
							"queries": []map[string]interface{}{
								{"expr": "*", "time_unit": "minute", "start": "0", "end": "600"},
								{"expr": "status: 200", "time_unit": "minute", "start": "0", "end": "600"},
								{"expr": "status: 500", "time_unit": "minute", "start": "0", "end": "600"},
							},
							"joinings": []map[string]interface{}{
								{"type": "Concat"},
								{"type": "CrossJoin"},
							},
						},
					},
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
				}},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.joinings.0.type", "Concat"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.joinings.1.type", "CrossJoin"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_QUERY", "group_type": "none",
							"queries": []map[string]interface{}{
								{"expr": "*", "time_unit": "minute", "start": "0", "end": "600"},
								{"expr": "status: 200", "time_unit": "minute", "start": "0", "end": "600"},
								{"expr": "status: 500", "time_unit": "minute", "start": "0", "end": "600"},
							},
							"joinings": []map[string]interface{}{
								{"type": "CrossJoin"},
								{"type": "Concat"},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.joinings.0.type", "CrossJoin"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.joinings.1.type", "Concat"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_QUERY", "group_type": "none",
							"queries": []map[string]interface{}{
								{"expr": "*", "time_unit": "minute", "start": "0", "end": "600"},
								{"expr": "status: 200", "time_unit": "minute", "start": "0", "end": "600"},
								{"expr": "status: 500", "time_unit": "minute", "start": "0", "end": "600"},
							},
							"joinings": []map[string]interface{}{
								{"type": "CrossJoin"},
								{"type": "Concat"},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

func TestAccAliCloudCmsAlertRuleV2_queryConfigJoiningsConditionsOrder(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccCmsAlertRuleV2SlsOrderDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2AdditionalCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name":     "${var.name}",
					"content_template": "alert on $${metric}",
					"enabled":          "true",
					"workspace":        "${alicloud_cms_workspace.default.id}",
					"schedule_config": []map[string]interface{}{
						{"type": "FIXED", "interval_secs": "60"},
					},
					"action_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"arms_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
							},
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "SLS", "project": "${alicloud_log_project.default.name}",
							"stores": []map[string]interface{}{
								{"store": "${alicloud_log_store.a.name}", "store_type": "LOG"},
							},
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_QUERY", "group_type": "none",
							"queries": []map[string]interface{}{
								{"expr": "*", "time_unit": "minute", "start": "0", "end": "600"},
								{"expr": "status: 200", "time_unit": "minute", "start": "0", "end": "600"},
							},
							"joinings": []map[string]interface{}{
								{
									"type": "InnerJoin",
									"conditions": []map[string]interface{}{
										{"lhs_field": "$0.id", "rhs_field": "$1.id", "operator": "=="},
										{"lhs_field": "$0.service", "rhs_field": "$1.service", "operator": "=="},
									},
								},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_CONDITION", "no_data_alert_level": "WARNING",
							"triggers": []map[string]interface{}{
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR"},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.joinings.0.conditions.#", "2"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.joinings.0.conditions.0.lhs_field", "$0.id"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.joinings.0.conditions.1.lhs_field", "$0.service"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_QUERY", "group_type": "none",
							"queries": []map[string]interface{}{
								{"expr": "*", "time_unit": "minute", "start": "0", "end": "600"},
								{"expr": "status: 200", "time_unit": "minute", "start": "0", "end": "600"},
							},
							"joinings": []map[string]interface{}{
								{
									"type": "InnerJoin",
									"conditions": []map[string]interface{}{
										{"lhs_field": "$0.service", "rhs_field": "$1.service", "operator": "=="},
										{"lhs_field": "$0.id", "rhs_field": "$1.id", "operator": "=="},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.joinings.0.conditions.0.lhs_field", "$0.service"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.joinings.0.conditions.1.lhs_field", "$0.id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_QUERY", "group_type": "none",
							"queries": []map[string]interface{}{
								{"expr": "*", "time_unit": "minute", "start": "0", "end": "600"},
								{"expr": "status: 200", "time_unit": "minute", "start": "0", "end": "600"},
							},
							"joinings": []map[string]interface{}{
								{
									"type": "InnerJoin",
									"conditions": []map[string]interface{}{
										{"lhs_field": "$0.service", "rhs_field": "$1.service", "operator": "=="},
										{"lhs_field": "$0.id", "rhs_field": "$1.id", "operator": "=="},
									},
								},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

func TestAccAliCloudCmsAlertRuleV2_conditionConfigTriggersOrder(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccCmsAlertRuleV2SlsOrderDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2AdditionalCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name":     "${var.name}",
					"content_template": "alert on $${metric}",
					"enabled":          "true",
					"workspace":        "${alicloud_cms_workspace.default.id}",
					"schedule_config": []map[string]interface{}{
						{"type": "FIXED", "interval_secs": "60"},
					},
					"action_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"arms_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
							},
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "SLS", "project": "${alicloud_log_project.default.name}",
							"stores": []map[string]interface{}{
								{"store": "${alicloud_log_store.a.name}", "store_type": "LOG"},
							},
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_QUERY", "group_type": "none",
							"queries": []map[string]interface{}{
								{"expr": "*", "time_unit": "minute", "start": "0", "end": "600"},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_CONDITION", "no_data_alert_level": "WARNING",
							"triggers": []map[string]interface{}{
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: warn", "count_condition": "__count__ > 0", "severity": "WARNING"},
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR"},
							},
						},
					},
				}),
				ExpectError: regexp.MustCompile("severity priority"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"condition_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_CONDITION", "no_data_alert_level": "WARNING",
							"triggers": []map[string]interface{}{
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR"},
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: warn", "count_condition": "__count__ > 0", "severity": "WARNING"},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.triggers.#", "2"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.triggers.0.condition", "content: error"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.triggers.1.condition", "content: warn"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"condition_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_CONDITION", "no_data_alert_level": "WARNING",
							"triggers": []map[string]interface{}{
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error-updated", "count_condition": "__count__ > 0", "severity": "ERROR"},
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: warn-updated", "count_condition": "__count__ > 0", "severity": "WARNING"},
							},
						},
					},
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
				}},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.triggers.0.condition", "content: error-updated"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.triggers.1.condition", "content: warn-updated"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"condition_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_CONDITION", "no_data_alert_level": "WARNING",
							"triggers": []map[string]interface{}{
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error-updated", "count_condition": "__count__ > 0", "severity": "ERROR"},
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: warn-updated", "count_condition": "__count__ > 0", "severity": "WARNING"},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

func TestAccAliCloudCmsAlertRuleV2_conditionConfigTriggersCanonicalSeverityOrder(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccCmsAlertRuleV2SlsOrderDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2AdditionalCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name":     "${var.name}",
					"content_template": "alert on $${metric}",
					"enabled":          "true",
					"workspace":        "${alicloud_cms_workspace.default.id}",
					"schedule_config": []map[string]interface{}{
						{"type": "FIXED", "interval_secs": "60"},
					},
					"action_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"arms_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
							},
						},
					},
					"datasource_config": []map[string]interface{}{
						{
							"type": "SLS", "project": "${alicloud_log_project.default.name}",
							"stores": []map[string]interface{}{
								{"store": "${alicloud_log_store.a.name}", "store_type": "LOG"},
							},
						},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_QUERY", "group_type": "none",
							"queries": []map[string]interface{}{
								{"expr": "*", "time_unit": "minute", "start": "0", "end": "600"},
							},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_CONDITION", "no_data_alert_level": "WARNING",
							"triggers": []map[string]interface{}{
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: critical", "count_condition": "__count__ > 0", "severity": "CRITICAL"},
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error-a", "count_condition": "__count__ > 0", "severity": "ERROR"},
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error-b", "count_condition": "__count__ > 0", "severity": "ERROR"},
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: warn", "count_condition": "__count__ > 0", "severity": "WARN"},
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: info", "count_condition": "__count__ > 0", "severity": "INFO"},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.triggers.#", "5"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.triggers.0.severity", "CRITICAL"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.triggers.1.condition", "content: error-a"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.triggers.2.condition", "content: error-b"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.triggers.3.severity", "WARNING"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.triggers.4.severity", "INFO"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"action_integration_config", "status"},
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"condition_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_CONDITION", "no_data_alert_level": "WARNING",
							"triggers": []map[string]interface{}{
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: critical", "count_condition": "__count__ > 0", "severity": "CRITICAL"},
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error-b", "count_condition": "__count__ > 0", "severity": "ERROR"},
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error-a", "count_condition": "__count__ > 0", "severity": "ERROR"},
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: warn", "count_condition": "__count__ > 0", "severity": "WARN"},
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: info", "count_condition": "__count__ > 0", "severity": "INFO"},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.triggers.1.condition", "content: error-b"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.triggers.2.condition", "content: error-a"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.triggers.3.severity", "WARNING"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"action_integration_config", "status"},
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				ResourceName:    resourceId,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithID,
				GenerateConfig:  true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"condition_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_CONDITION", "no_data_alert_level": "WARNING",
							"triggers": []map[string]interface{}{
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: critical", "count_condition": "__count__ > 0", "severity": "CRITICAL"},
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error-a", "count_condition": "__count__ > 0", "severity": "ERROR"},
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error-b", "count_condition": "__count__ > 0", "severity": "ERROR"},
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: warn", "count_condition": "__count__ > 0", "severity": "WARNING"},
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: info", "count_condition": "__count__ > 0", "severity": "INFO"},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.triggers.1.condition", "content: error-a"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.triggers.2.condition", "content: error-b"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "condition_config.0.triggers.3.severity", "WARNING"),
				),
			},
			{
				ResourceName:    resourceId,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithID,
				GenerateConfig:  true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"condition_config": []map[string]interface{}{
						{
							"type": "SLS_MULTI_CONDITION", "no_data_alert_level": "WARNING",
							"triggers": []map[string]interface{}{
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: critical", "count_condition": "__count__ > 0", "severity": "CRITICAL"},
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error-a", "count_condition": "__count__ > 0", "severity": "ERROR"},
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error-b", "count_condition": "__count__ > 0", "severity": "ERROR"},
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: warn", "count_condition": "__count__ > 0", "severity": "WARNING"},
								{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: info", "count_condition": "__count__ > 0", "severity": "INFO"},
							},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

func TestAccAliCloudCmsAlertRuleV2_conditionConfigSeverityCanonical(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccCmsAlertRuleV2CommonDependence)
	config := func(severity string) string {
		return testAccConfig(map[string]interface{}{
			"display_name":     "${var.name}",
			"content_template": "alert on $${metric}",
			"enabled":          "true",
			"workspace":        "${alicloud_cms_workspace.default.id}",
			"schedule_config": []map[string]interface{}{
				{"type": "FIXED", "interval_secs": "60"},
			},
			"action_integration_config": []map[string]interface{}{
				{"enabled": "false"},
			},
			"arms_integration_config": []map[string]interface{}{
				{"enabled": "false"},
			},
			"notify_config": []map[string]interface{}{
				{
					"type": "DIRECT_NOTIFY",
					"channels": []map[string]interface{}{
						{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
					},
				},
			},
			"datasource_config": []map[string]interface{}{
				{"type": "UMODEL"},
			},
			"query_config": []map[string]interface{}{
				{
					"type": "UMODEL_METRICSET_QUERY", "entity_type": "apm.service", "entity_domain": "apm",
					"metric": "request_count", "window_secs": "60", "aggregate": "AVG", "metric_set": "apm.metric.apm.service",
				},
			},
			"condition_config": []map[string]interface{}{
				{
					"operator": "GT", "type": "UMODEL_METRICSET_CONDITION", "severity": severity,
					"duration_secs": "60", "threshold": "90",
				},
			},
			"observe_resource_config": []map[string]interface{}{
				{"relation_type": "ALL", "resources": []string{}},
			},
		})
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2AdditionalCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: config("WARN"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "condition_config.0.severity", "WARNING"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"action_integration_config", "status"},
			},
			{
				Config: config("WARNING"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "condition_config.0.severity", "WARNING"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"action_integration_config", "status"},
			},
			{
				Config:    config("WARNING"),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

func TestAccAliCloudCmsAlertRuleV2_queryConfigDimensionsOrder(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCmsAlertRuleV2BasicDependence12929)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2AdditionalCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name":     "${var.name}",
					"content_template": "alert on $${metric}",
					"enabled":          "true",
					"workspace":        "${alicloud_cms_workspace.default.id}",
					"schedule_config": []map[string]interface{}{
						{"type": "FIXED", "interval_secs": "60"},
					},
					"action_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"arms_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
							},
						},
					},
					"datasource_config": []map[string]interface{}{
						{"type": "CLOUD_MONITORING"},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "CLOUD_MONITORING_QUERY", "namespace": "acs_ecs_dashboard", "relation_type": "INSTANCE",
							"dimensions": []string{"${var.cms_dimension_a}", "${var.cms_dimension_b}"},
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type": "CLOUD_MONITORING_CONDITION", "escalation_type": "SIMPLE",
							"simple_escalation": []map[string]interface{}{
								{
									"metric_name": "CPUUtilization", "period": "60",
									"escalations": []map[string]interface{}{
										{"comparison_operator": ">", "statistics": "Average", "threshold": "90", "times": "1", "severity": "CRITICAL"},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.dimensions.#", "2"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.dimensions.0.instanceId", "i-a"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.dimensions.1.instanceId", "i-b"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"action_integration_config", "observe_resource_config.0.resources"},
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type": "CLOUD_MONITORING_QUERY", "namespace": "acs_ecs_dashboard", "relation_type": "INSTANCE",
							"dimensions": []string{"${var.cms_dimension_b}", "${var.cms_dimension_a}"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.dimensions.0.instanceId", "i-b"),
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "query_config.0.dimensions.1.instanceId", "i-a"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"action_integration_config", "observe_resource_config.0.resources"},
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_config": []map[string]interface{}{
						{
							"type": "CLOUD_MONITORING_QUERY", "namespace": "acs_ecs_dashboard", "relation_type": "INSTANCE",
							"dimensions": []string{"${var.cms_dimension_b}", "${var.cms_dimension_a}"},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
	t.Run("import content", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			PreCheck: func() {
				acctest.PreCheck(t)
			},
			ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
			CheckDestroy:             testAccCmsAlertRuleV2AdditionalCheckDestroy,
			Steps: []resource.TestStep{
				{
					Config: testAccCmsAlertRuleV2CommonDependence(name),
					Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
				},
				{
					Config: testAccConfig(map[string]interface{}{
						"display_name":     "${var.name}",
						"content_template": "alert on $${metric}",
						"enabled":          "true",
						"workspace":        "${alicloud_cms_workspace.default.id}",
						"schedule_config": []map[string]interface{}{
							{"type": "FIXED", "interval_secs": "60"},
						},
						"action_integration_config": []map[string]interface{}{
							{"enabled": "false"},
						},
						"arms_integration_config": []map[string]interface{}{
							{"enabled": "false"},
						},
						"notify_config": []map[string]interface{}{
							{
								"type": "DIRECT_NOTIFY",
								"channels": []map[string]interface{}{
									{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
								},
							},
						},
						"datasource_config": []map[string]interface{}{
							{"type": "CLOUD_MONITORING"},
						},
						"query_config": []map[string]interface{}{
							{
								"type": "CLOUD_MONITORING_QUERY", "namespace": "acs_ecs_dashboard", "relation_type": "INSTANCE",
								"dimensions": []string{"${var.cms_dimension_a}", "${var.cms_dimension_b}"},
							},
						},
						"condition_config": []map[string]interface{}{
							{
								"type": "CLOUD_MONITORING_CONDITION", "escalation_type": "SIMPLE",
								"simple_escalation": []map[string]interface{}{
									{
										"metric_name": "CPUUtilization", "period": "60",
										"escalations": []map[string]interface{}{
											{"comparison_operator": ">", "statistics": "Average", "threshold": "90", "times": "1", "severity": "CRITICAL"},
										},
									},
								},
							},
						},
					}),
				},
				{
					ResourceName:            resourceId,
					ImportState:             true,
					ImportStateVerify:       true,
					ImportStateVerifyIgnore: []string{"action_integration_config", "observe_resource_config.0.resources"},
					ImportStateCheck:        testAccCmsAlertRuleV2ImportedObserveResourcesCheck(),
				},
				{
					Config: testAccConfig(map[string]interface{}{
						"query_config": []map[string]interface{}{
							{
								"type": "CLOUD_MONITORING_QUERY", "namespace": "acs_ecs_dashboard", "relation_type": "INSTANCE",
								"dimensions": []string{"${var.cms_dimension_b}", "${var.cms_dimension_a}"},
							},
						},
					}),
				},
				{
					ResourceName:            resourceId,
					ImportState:             true,
					ImportStateVerify:       true,
					ImportStateVerifyIgnore: []string{"action_integration_config", "observe_resource_config.0.resources"},
					ImportStateCheck:        testAccCmsAlertRuleV2ImportedObserveResourcesCheck(),
				},
				{
					Config:    testAccConfig(map[string]interface{}{}),
					PlanOnly:  true,
					PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
				},
			},
		})
	})
}

func TestAccAliCloudCmsAlertRuleV2_observeResourceConfigResourcesOrder(t *testing.T) {
	resourceId := "alicloud_cms_alert_rule_v2.default"
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccCmsAlertRuleV2ObserveResourceGroupDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2AdditionalCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name":     "${var.name}",
					"content_template": "alert on $${metric}",
					"enabled":          "true",
					"workspace":        "${alicloud_cms_workspace.default.id}",
					"schedule_config": []map[string]interface{}{
						{"type": "FIXED", "interval_secs": "60"},
					},
					"action_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"arms_integration_config": []map[string]interface{}{
						{"enabled": "false"},
					},
					"notify_config": []map[string]interface{}{
						{
							"type": "DIRECT_NOTIFY",
							"channels": []map[string]interface{}{
								{"type": "GROUP", "identifiers": []string{"${var.cms_notification_group_id}"}},
							},
						},
					},
					"datasource_config": []map[string]interface{}{
						{"type": "UMODEL"},
					},
					"query_config": []map[string]interface{}{
						{
							"type": "UMODEL_METRICSET_QUERY", "entity_domain": "apm", "entity_type": "apm.service",
							"metric_set": "apm.metric.apm.service", "metric": "request_count", "window_secs": "60", "aggregate": "AVG",
						},
					},
					"condition_config": []map[string]interface{}{
						{
							"type": "UMODEL_METRICSET_CONDITION", "operator": "GT", "severity": "CRITICAL", "duration_secs": "60", "threshold": "90",
						},
					},
					"observe_resource_config": []map[string]interface{}{
						{
							"relation_type": "GROUP_V1",
							"resources":     []string{"${alicloud_cms_monitor_group.default.id}", "${alicloud_cms_monitor_group.a.id}"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_cms_alert_rule_v2.default", "observe_resource_config.0.resources.#", "2"),
					resource.TestCheckResourceAttrPair("alicloud_cms_alert_rule_v2.default", "observe_resource_config.0.resources.0", "alicloud_cms_monitor_group.default", "id"),
					resource.TestCheckResourceAttrPair("alicloud_cms_alert_rule_v2.default", "observe_resource_config.0.resources.1", "alicloud_cms_monitor_group.a", "id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"observe_resource_config": []map[string]interface{}{
						{
							"relation_type": "GROUP_V1",
							"resources":     []string{"${alicloud_cms_monitor_group.a.id}", "${alicloud_cms_monitor_group.default.id}"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("alicloud_cms_alert_rule_v2.default", "observe_resource_config.0.resources.0", "alicloud_cms_monitor_group.a", "id"),
					resource.TestCheckResourceAttrPair("alicloud_cms_alert_rule_v2.default", "observe_resource_config.0.resources.1", "alicloud_cms_monitor_group.default", "id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"observe_resource_config": []map[string]interface{}{
						{
							"relation_type": "GROUP_V1",
							"resources":     []string{"${alicloud_cms_monitor_group.a.id}", "${alicloud_cms_monitor_group.default.id}"},
						},
					},
				}),
				PlanOnly:  true,
				PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
			},
		},
	})
}

func TestUnitCmsAlertRuleV2ConditionValidation(t *testing.T) {
	tests := []struct {
		name    string
		config  map[string]interface{}
		wantErr string
	}{
		{
			name: "prometheus no data severity",
			config: map[string]interface{}{
				"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60, "no_data_policy": "NO_DATA_TO_ALERT", "no_data_alert_severity": "WARNING",
			},
		},
		{
			name: "prometheus top level operator forbidden",
			config: map[string]interface{}{
				"type": "PROMETHEUS_SIMPLE_CONDITION", "operator": "GT", "severity": "CRITICAL", "duration_secs": 60,
			},
			wantErr: "condition_config.operator is not supported for PROMETHEUS_SIMPLE_CONDITION",
		},
		{
			name: "prometheus top level threshold forbidden",
			config: map[string]interface{}{
				"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60, "threshold": float64(1),
			},
			wantErr: "condition_config.threshold is not supported for PROMETHEUS_SIMPLE_CONDITION",
		},
		{
			name: "cloud monitoring keep last state",
			config: map[string]interface{}{
				"type": "CLOUD_MONITORING_CONDITION", "escalation_type": "SIMPLE", "simple_escalation": []interface{}{map[string]interface{}{"metric_name": "CPUUtilization", "period": 60, "escalations": []interface{}{map[string]interface{}{"severity": "CRITICAL"}}}}, "no_data_policy": "KEEP_LAST_STATE",
			},
		},
		{
			name: "cloud monitoring simple metric required",
			config: map[string]interface{}{
				"type": "CLOUD_MONITORING_CONDITION", "escalation_type": "SIMPLE",
				"simple_escalation": []interface{}{map[string]interface{}{"period": 60, "escalations": []interface{}{map[string]interface{}{"severity": "CRITICAL"}}}},
			},
			wantErr: "simple_escalation.0.metric_name is required",
		},
		{
			name: "cloud monitoring simple period required",
			config: map[string]interface{}{
				"type": "CLOUD_MONITORING_CONDITION", "escalation_type": "SIMPLE",
				"simple_escalation": []interface{}{map[string]interface{}{"metric_name": "CPUUtilization", "escalations": []interface{}{map[string]interface{}{"severity": "CRITICAL"}}}},
			},
			wantErr: "simple_escalation.0.period is required",
		},
		{
			name: "cloud monitoring simple escalations required",
			config: map[string]interface{}{
				"type": "CLOUD_MONITORING_CONDITION", "escalation_type": "SIMPLE",
				"simple_escalation": []interface{}{map[string]interface{}{"metric_name": "CPUUtilization", "period": 60}},
			},
			wantErr: "simple_escalation.0.escalations must contain",
		},
		{
			name: "cloud monitoring composite relation required",
			config: map[string]interface{}{
				"type": "CLOUD_MONITORING_CONDITION", "escalation_type": "COMPOSITE",
				"composite_escalation": []interface{}{map[string]interface{}{"severity": "CRITICAL", "times": 1, "escalations": []interface{}{map[string]interface{}{"metric_name": "CPUUtilization"}}}},
			},
			wantErr: "composite_escalation.0.relation is required",
		},
		{
			name: "cloud monitoring composite severity required",
			config: map[string]interface{}{
				"type": "CLOUD_MONITORING_CONDITION", "escalation_type": "COMPOSITE",
				"composite_escalation": []interface{}{map[string]interface{}{"relation": "AND", "times": 1, "escalations": []interface{}{map[string]interface{}{"metric_name": "CPUUtilization"}}}},
			},
			wantErr: "composite_escalation.0.severity is required",
		},
		{
			name: "cloud monitoring composite times required",
			config: map[string]interface{}{
				"type": "CLOUD_MONITORING_CONDITION", "escalation_type": "COMPOSITE",
				"composite_escalation": []interface{}{map[string]interface{}{"relation": "AND", "severity": "CRITICAL", "escalations": []interface{}{map[string]interface{}{"metric_name": "CPUUtilization"}}}},
			},
			wantErr: "composite_escalation.0.times is required",
		},
		{
			name: "cloud monitoring composite escalations required",
			config: map[string]interface{}{
				"type": "CLOUD_MONITORING_CONDITION", "escalation_type": "COMPOSITE",
				"composite_escalation": []interface{}{map[string]interface{}{"relation": "AND", "severity": "CRITICAL", "times": 1}},
			},
			wantErr: "composite_escalation.0.escalations must contain",
		},
		{
			name: "apm append value",
			config: map[string]interface{}{
				"type": "APM_SIMPLE_CONDITION", "operator": ">", "aggregate": "AVG", "threshold": float64(1), "no_data_policy": "APPEND_VALUE", "no_data_append_value": float64(0),
			},
		},
		{
			name: "cloud monitoring read only escalation type",
			config: map[string]interface{}{
				"type": "CLOUD_MONITORING_CONDITION", "escalation_type": "EXPRESS",
			},
			wantErr: "must be SIMPLE or COMPOSITE",
		},
		{
			name: "cloud monitoring read only prometheus escalation type",
			config: map[string]interface{}{
				"type": "CLOUD_MONITORING_CONDITION", "escalation_type": "PROMETHEUS",
			},
			wantErr: "must be SIMPLE or COMPOSITE",
		},
		{
			name: "severity suppression unsupported for single condition",
			config: map[string]interface{}{
				"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60, "enable_severity_suppression": false,
			},
			wantErr: "enable_severity_suppression is not supported for PROMETHEUS_SIMPLE_CONDITION",
		},
		{
			name: "severity suppression unsupported for umodel simple condition",
			config: map[string]interface{}{
				"type": "UMODEL_METRICSET_CONDITION", "operator": "GT", "severity": "CRITICAL", "duration_secs": 60, "threshold": float64(1), "enable_severity_suppression": true,
			},
			wantErr: "enable_severity_suppression is not supported for UMODEL_METRICSET_CONDITION",
		},
		{
			name: "umodel metric policy unsupported",
			config: map[string]interface{}{
				"type": "UMODEL_METRICSET_CONDITION", "no_data_policy": "NO_DATA_TO_ALERT",
			},
			wantErr: "no_data_policy is not supported",
		},
		{
			name: "umodel multi policy unsupported",
			config: map[string]interface{}{
				"type": "UMODEL_METRICSET_MULTI_CONDITION", "no_data_policy": "NO_DATA_TO_ALERT",
			},
			wantErr: "no_data_policy is not supported",
		},
		{
			name: "umodel metric severity unsupported",
			config: map[string]interface{}{
				"type": "UMODEL_METRICSET_CONDITION", "no_data_alert_severity": "WARNING",
			},
			wantErr: "no_data_alert_severity is only supported for Prometheus",
		},
		{
			name: "umodel multi severity unsupported",
			config: map[string]interface{}{
				"type": "UMODEL_METRICSET_MULTI_CONDITION", "no_data_alert_severity": "WARNING",
			},
			wantErr: "no_data_alert_severity is only supported for Prometheus",
		},
		{
			name: "reserved duration",
			config: map[string]interface{}{
				"type": "UMODEL_METRICSET_CONDITION", "no_data_duration_secs": 300,
			},
			wantErr: "reserved",
		},
		{
			name: "umodel multi reserved duration",
			config: map[string]interface{}{
				"type": "UMODEL_METRICSET_MULTI_CONDITION", "no_data_duration_secs": 300,
			},
			wantErr: "reserved",
		},
		{
			name: "prometheus severity requires alert policy",
			config: map[string]interface{}{
				"type": "PROMETHEUS_SIMPLE_CONDITION", "no_data_policy": "KEEP_LAST_STATE", "no_data_alert_severity": "WARNING",
			},
			wantErr: "requires condition_config.no_data_policy=NO_DATA_TO_ALERT",
		},
		{
			name: "sls level remains sls specific",
			config: map[string]interface{}{
				"type": "SLS_MULTI_CONDITION", "no_data_alert_level": "ERROR", "triggers": []interface{}{map[string]interface{}{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR"}},
			},
		},
		{
			name: "sls top-level count threshold is forbidden",
			config: map[string]interface{}{
				"type": "SLS_MULTI_CONDITION", "count_threshold": 0,
				"triggers": []interface{}{map[string]interface{}{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR"}},
			},
			wantErr: "condition_config.count_threshold is not supported for SLS_MULTI_CONDITION",
		},
		{
			name: "sls explicit empty relation is forbidden",
			config: map[string]interface{}{
				"type": "SLS_MULTI_CONDITION", "relation": "",
				"triggers": []interface{}{map[string]interface{}{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR"}},
			},
			wantErr: "condition_config.relation is not supported for SLS_MULTI_CONDITION",
		},
		{
			name: "umodel multi trigger global duration",
			config: map[string]interface{}{
				"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
				"triggers": []interface{}{map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "threshold": float64(1), "severity": "ERROR"}},
			},
		},
		{
			name: "prometheus multi trigger duration",
			config: map[string]interface{}{
				"type":     "PROMETHEUS_MULTI_CONDITION",
				"triggers": []interface{}{map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "threshold": float64(1), "severity": "ERROR", "duration_secs": 60}},
			},
		},
		{
			name: "prometheus multi global duration forbidden",
			config: map[string]interface{}{
				"type": "PROMETHEUS_MULTI_CONDITION", "duration_secs": 60,
				"triggers": []interface{}{map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "threshold": float64(1), "severity": "ERROR", "duration_secs": 60}},
			},
			wantErr: "condition_config.duration_secs is not supported",
		},
		{
			name: "prometheus multi trigger duration required",
			config: map[string]interface{}{
				"type":     "PROMETHEUS_MULTI_CONDITION",
				"triggers": []interface{}{map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "threshold": float64(1), "severity": "ERROR"}},
			},
			wantErr: "triggers.0.duration_secs is required",
		},
		{
			name: "prometheus multi composite range forbidden",
			config: map[string]interface{}{
				"type": "PROMETHEUS_MULTI_CONDITION",
				"triggers": []interface{}{map[string]interface{}{
					"expression_type": "COMPOSITE", "logic_operator": "AND", "severity": "ERROR", "duration_secs": 60,
					"conditions": []interface{}{map[string]interface{}{"query_name": "$A", "operator": "IN_RANGE", "min": float64(1), "max": float64(2)}},
				}},
			},
			wantErr: "operator=IN_RANGE is not supported for PROMETHEUS_MULTI_CONDITION",
		},
		{
			name: "prometheus multi simple range forbidden",
			config: map[string]interface{}{
				"type": "PROMETHEUS_MULTI_CONDITION",
				"triggers": []interface{}{map[string]interface{}{
					"expression_type": "SIMPLE", "query_name": "$A", "operator": "IN_RANGE", "min": float64(0), "max": float64(10), "severity": "ERROR", "duration_secs": 60,
				}},
			},
			wantErr: "operator=IN_RANGE is not supported for PROMETHEUS_MULTI_CONDITION",
		},
		{
			name: "multi trigger composite expression",
			config: map[string]interface{}{
				"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
				"triggers": []interface{}{map[string]interface{}{
					"expression_type": "COMPOSITE", "logic_operator": "AND", "severity": "ERROR",
					"conditions": []interface{}{map[string]interface{}{"query_name": "$A", "operator": "GT", "threshold": float64(0)}},
				}},
			},
		},
		{
			name: "multi trigger expression required",
			config: map[string]interface{}{
				"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
				"triggers": []interface{}{map[string]interface{}{"severity": "ERROR"}},
			},
			wantErr: "triggers.0.expression_type is required",
		},
		{
			name: "multi simple query name required",
			config: map[string]interface{}{
				"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
				"triggers": []interface{}{map[string]interface{}{"expression_type": "SIMPLE", "operator": "GT", "threshold": float64(1), "severity": "ERROR"}},
			},
			wantErr: "triggers.0.query_name is required",
		},
		{
			name: "multi simple threshold required including zero presence",
			config: map[string]interface{}{
				"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
				"triggers": []interface{}{map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "severity": "ERROR"}},
			},
			wantErr: "triggers.0.threshold is required",
		},
		{
			name: "multi composite logic operator required",
			config: map[string]interface{}{
				"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
				"triggers": []interface{}{map[string]interface{}{"expression_type": "COMPOSITE", "severity": "ERROR", "conditions": []interface{}{map[string]interface{}{"query_name": "$A", "operator": "GT", "threshold": float64(1)}}}},
			},
			wantErr: "triggers.0.logic_operator is required",
		},
		{
			name: "multi composite conditions required",
			config: map[string]interface{}{
				"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
				"triggers": []interface{}{map[string]interface{}{"expression_type": "COMPOSITE", "logic_operator": "AND", "severity": "ERROR"}},
			},
			wantErr: "conditions must contain at least one entry",
		},
		{
			name: "umodel multi composite dynamic baseline defaults sensitivity",
			config: map[string]interface{}{
				"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
				"triggers": []interface{}{map[string]interface{}{
					"expression_type": "COMPOSITE", "logic_operator": "AND", "severity": "ERROR",
					"conditions": []interface{}{map[string]interface{}{"query_name": "$A", "operator": "OUT_OF_BAND"}},
				}},
			},
		},
		{
			name: "multi trigger severity order",
			config: map[string]interface{}{
				"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
				"triggers": []interface{}{
					map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "threshold": float64(1), "severity": "INFO"},
					map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$B", "operator": "GT", "threshold": float64(2), "severity": "CRITICAL"},
				},
			},
			wantErr: "severity priority",
		},
		{
			name: "multi trigger duration required",
			config: map[string]interface{}{
				"type":     "UMODEL_METRICSET_MULTI_CONDITION",
				"triggers": []interface{}{map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "threshold": float64(1), "severity": "ERROR"}},
			},
			wantErr: "duration_secs is required",
		},
		{
			name: "sls trigger severity order",
			config: map[string]interface{}{
				"type": "SLS_MULTI_CONDITION",
				"triggers": []interface{}{
					map[string]interface{}{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: warn", "count_condition": "__count__ > 0", "severity": "WARNING"},
					map[string]interface{}{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR"},
				},
			},
			wantErr: "severity priority",
		},
		{
			name: "logset match fields",
			config: map[string]interface{}{
				"type": "UMODEL_LOGSET_CONDITION", "match_operator": "CONTAINS", "duration_secs": 60, "severity": "ERROR",
			},
			wantErr: "match_field is required",
		},
		{
			name: "logset valid",
			config: map[string]interface{}{
				"type": "UMODEL_LOGSET_CONDITION", "match_operator": "CONTAINS", "match_field": "content", "match_value": "error", "duration_secs": 60, "severity": "ERROR",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := cmsAlertRuleV2PublicValidateNative(t, "condition", tt.config)
			if tt.wantErr == "" && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Fatalf("expected error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
	t.Run("cloud monitoring read-only escalation types rejected by schema", func(t *testing.T) {
		schemaResource := sdkv2.Provider().ResourcesMap["alicloud_cms_alert_rule_v2"]
		conditionResource := schemaResource.Schema["condition_config"].Elem.(*schema.Resource)
		validate := conditionResource.Schema["escalation_type"].ValidateFunc
		for _, value := range []string{"EXPRESS", "PROMETHEUS"} {
			_, validateErrs := validate(value, "condition_config.escalation_type")
			if len(validateErrs) == 0 {
				t.Fatalf("read-only escalation_type %q was accepted by schema", value)
			}
		}
		for _, value := range []string{"SIMPLE", "COMPOSITE"} {
			_, validateErrs := validate(value, "condition_config.escalation_type")
			if len(validateErrs) != 0 {
				t.Fatalf("writable escalation_type %q was rejected by schema: %v", value, validateErrs)
			}
		}
	})
	for _, conditionType := range []string{"UMODEL_METRICSET_CONDITION", "UMODEL_METRICSET_MULTI_CONDITION"} {
		t.Run(conditionType+" explicit zero reserved duration", func(t *testing.T) {
			err := cmsAlertRuleV2PublicValidateNative(t, "condition", map[string]interface{}{
				"type": conditionType, "no_data_duration_secs": 0,
			})
			if err == nil || !strings.Contains(err.Error(), "reserved") {
				t.Fatalf("explicit zero reserved duration was not rejected: %v", err)
			}
		})
	}
	t.Run("unchanged read-only no-data duration does not block unrelated update", func(t *testing.T) {
		options := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{"type": "UMODEL_METRICSET_CONDITION", "operator": "GT", "severity": "CRITICAL", "duration_secs": 60, "threshold": float64(90)},
			map[string]interface{}{"type": "UMODEL_METRICSET_QUERY", "metric_set": "apm.metric.apm.service", "metric": "request_count", "window_secs": 60, "aggregate": "AVG"},
		)
		options.update = true
		options.proveUpdate = true
		options.readResponseModifier = func(rule map[string]interface{}) {
			rule["conditionConfig"].(map[string]interface{})["noDataDurationSecs"] = 600
		}
		var requests []map[string]interface{}
		options.capturedWriteRequests = &requests
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, options); err != nil {
			t.Fatalf("display-name-only update rejected read-back duration: %v", err)
		}
		if len(requests) < 2 || requests[1]["action"] != "UPDATE" {
			t.Fatalf("expected CREATE then UPDATE, got %#v", requests)
		}
		condition := requests[1]["conditionConfig"].(map[string]interface{})
		if _, ok := condition["noDataDurationSecs"]; ok {
			t.Fatalf("update sent unsupported read-back duration: %#v", condition)
		}
		if requests[1]["displayName"] != "wire-test-updated" {
			t.Fatalf("unrelated display-name update was not applied: %#v", requests[1])
		}
	})
	t.Run("prometheus explicit zero threshold forbidden", func(t *testing.T) {
		err := cmsAlertRuleV2PublicValidateNative(t, "condition", map[string]interface{}{
			"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60, "threshold": float64(0),
		})
		if err == nil || !strings.Contains(err.Error(), "condition_config.threshold is not supported") {
			t.Fatalf("explicit zero Prometheus threshold was not rejected: %v", err)
		}
	})
	for _, message := range []string{"指定的 tfacccms65104 工作空间不存在", "workspace does not exist", "notifyConfig.channels GROUP contains nonexistent target: [tfacccms57598-cms-group]", "notifyConfig.notifyStrategies contains nonexistent target: [817701]"} {
		t.Run("dependency readiness retry "+message, func(t *testing.T) {
			options := cmsAlertRuleV2PublicNativeOptions(
				map[string]interface{}{"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60},
				map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"},
			)
			options.writeErrorMessages = []string{message}
			request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
			if err != nil {
				t.Fatalf("workspace propagation error did not converge: %v", err)
			}
			if request["action"] != "CREATE" {
				t.Fatalf("unexpected write after workspace retry: %#v", request)
			}
		})
	}
	for _, message := range []string{"notifyConfig.channels GROUP contains nonexistent target: [tfacccms57598-cms-group]", "notifyConfig.notifyStrategies contains nonexistent target: [817701]"} {
		t.Run("dependency readiness retries update "+message, func(t *testing.T) {
			options := cmsAlertRuleV2PublicNativeOptions(
				map[string]interface{}{"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60},
				map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"},
			)
			options.update = true
			options.proveUpdate = true
			options.updateWriteErrorMessages = []string{message}
			options.expectedWriteActions = []string{"CREATE", "UPDATE", "UPDATE"}
			request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
			if err != nil {
				t.Fatalf("update dependency propagation error did not converge: %v", err)
			}
			if request["action"] != "UPDATE" {
				t.Fatalf("dependency retry did not reach Update: %#v", request)
			}
		})
	}
	t.Run("other error codes are not retried", func(t *testing.T) {
		options := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60},
			map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"},
		)
		options.persistentWriteErrorCode = "Forbidden"
		options.persistentWriteError = "workspace does not exist"
		writeAttempts := 0
		options.writeAttempts = &writeAttempts
		_, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err == nil || !strings.Contains(err.Error(), "workspace does not exist") {
			t.Fatalf("non-ParameterInvalid error was not returned: %v", err)
		}
		if writeAttempts != 1 {
			t.Fatalf("non-ParameterInvalid error used %d write attempts, want 1", writeAttempts)
		}
	})
	t.Run("first Throttling.User then successful create", func(t *testing.T) {
		options := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60},
			map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"},
		)
		options.writeErrorMessages = []string{"request throttled"}
		options.writeErrorCode = "Throttling.User"
		options.writeErrorStatus = http.StatusBadRequest
		writeAttempts := 0
		options.writeAttempts = &writeAttempts
		storedRuleCount := 0
		options.storedRuleCount = &storedRuleCount
		var capturedState tfprotov5.DynamicValue
		options.capturedState = &capturedState
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err != nil {
			t.Fatalf("throttled create did not converge: %v", err)
		}
		if request["action"] != "CREATE" || writeAttempts != 2 {
			t.Fatalf("throttled create used %d attempts with request %#v, want two CREATE requests", writeAttempts, request)
		}
		if storedRuleCount != 1 {
			t.Fatalf("throttled create stored %d rules, want exactly one", storedRuleCount)
		}
		stateValue, err := msgpack.Unmarshal(capturedState.MsgPack, sdkv2.Provider().ResourcesMap["alicloud_cms_alert_rule_v2"].CoreConfigSchema().ImpliedType())
		if err != nil {
			t.Fatalf("decoding post-Create state failed: %v", err)
		}
		if id := stateValue.GetAttr("id").AsString(); id != "test-rule-id" {
			t.Fatalf("post-Create Terraform ID = %q, want test-rule-id", id)
		}
	})
	for _, transient := range []struct {
		name    string
		code    string
		message string
		status  int
	}{
		{name: "HTTP 500", code: "InternalError", message: "code: 500, upstream unavailable", status: http.StatusInternalServerError},
		{name: "HTTP 500 containing throttling text", code: "InternalError", message: "code: 500, response lost after Throttling evaluation", status: http.StatusInternalServerError},
		{name: "bare Throttling", code: "Throttling", message: "request throttled", status: http.StatusTooManyRequests},
		{name: "other Throttling prefix", code: "Throttling.Api", message: "request throttled", status: http.StatusTooManyRequests},
		{name: "ServiceUnavailable", code: "ServiceUnavailable", message: "service unavailable", status: http.StatusServiceUnavailable},
		{name: "timeout", code: "Client.Timeout", message: "Client.Timeout exceeded", status: http.StatusInternalServerError},
	} {
		t.Run("transient "+transient.name+" create error is retried", func(t *testing.T) {
			options := cmsAlertRuleV2PublicNativeOptions(
				map[string]interface{}{"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60},
				map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"},
			)
			options.writeErrorMessages = []string{transient.message}
			options.writeErrorCode = transient.code
			options.writeErrorStatus = transient.status
			writeAttempts := 0
			options.writeAttempts = &writeAttempts
			storedRuleCount := 0
			options.storedRuleCount = &storedRuleCount
			_, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
			if err != nil {
				t.Fatalf("transient create error did not converge: %v", err)
			}
			if writeAttempts != 2 {
				t.Fatalf("transient create used %d write attempts, want exactly two", writeAttempts)
			}
			if storedRuleCount != 1 {
				t.Fatalf("transient create stored %d rules, want exactly one", storedRuleCount)
			}
		})
	}
	t.Run("SDK autoRetry handles an error excluded by NeedRetry", func(t *testing.T) {
		options := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60},
			map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"},
		)
		options.writeErrorMessages = []string{"code: 500, 您已开通过"}
		options.writeErrorCode = "OrderFailed"
		options.writeErrorStatus = http.StatusInternalServerError
		writeAttempts := 0
		options.writeAttempts = &writeAttempts
		storedRuleCount := 0
		options.storedRuleCount = &storedRuleCount
		_, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err != nil {
			t.Fatalf("SDK-retried create error did not converge: %v", err)
		}
		if writeAttempts != 2 {
			t.Fatalf("SDK-retried create used %d write attempts, want exactly two", writeAttempts)
		}
		if storedRuleCount != 1 {
			t.Fatalf("SDK-retried create stored %d rules, want exactly one", storedRuleCount)
		}
	})
	for _, transient := range []struct {
		name    string
		code    string
		message string
		status  int
	}{
		{name: "HTTP 500", code: "InternalUnknownError", message: "code: 500, upstream unavailable", status: http.StatusInternalServerError},
		{name: "throttling", code: "Throttling", message: "request throttled", status: http.StatusTooManyRequests},
	} {
		t.Run("transient "+transient.name+" update is retried", func(t *testing.T) {
			options := cmsAlertRuleV2PublicNativeOptions(
				map[string]interface{}{"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60},
				map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"},
			)
			options.update = true
			options.proveUpdate = true
			options.updateWriteErrorMessages = []string{transient.message}
			options.updateWriteErrorCode = transient.code
			options.updateWriteErrorStatus = transient.status
			options.expectedWriteActions = []string{"CREATE", "UPDATE", "UPDATE"}
			request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
			if err != nil {
				t.Fatalf("transient update error did not converge: %v", err)
			}
			if request["action"] != "UPDATE" {
				t.Fatalf("transient retry did not reach UPDATE: %#v", request)
			}
		})
	}
	t.Run("terminal update error is not retried", func(t *testing.T) {
		options := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60},
			map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"},
		)
		options.update = true
		options.proveUpdate = true
		options.updateWriteErrorMessages = []string{"terminal update rejection"}
		options.updateWriteErrorCode = "Forbidden"
		options.updateWriteErrorStatus = http.StatusBadRequest
		writeAttempts := 0
		options.writeAttempts = &writeAttempts
		_, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err == nil || !strings.Contains(err.Error(), "terminal update rejection") {
			t.Fatalf("terminal update error was not returned: %v", err)
		}
		if writeAttempts != 2 {
			t.Fatalf("terminal update used %d total write attempts, want CREATE and one UPDATE", writeAttempts)
		}
	})
	t.Run("workspace validation is not retried", func(t *testing.T) {
		options := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60},
			map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"},
		)
		options.persistentWriteError = "workspace is required"
		_, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err == nil || !strings.Contains(err.Error(), "workspace is required") {
			t.Fatalf("ordinary workspace validation error was not returned: %v", err)
		}
	})
}

func TestUnitCmsAlertRuleV2QueryValidation(t *testing.T) {
	validMetric := map[string]interface{}{"type": "UMODEL_METRICSET_QUERY", "window_secs": 60, "aggregate": "AVG"}
	if err := cmsAlertRuleV2PublicValidateNative(t, "query", validMetric); err != nil {
		t.Fatalf("valid metric query rejected: %v", err)
	}
	if err := cmsAlertRuleV2PublicValidateNative(t, "query", map[string]interface{}{
		"type": "SLS_MULTI_QUERY", "group_type": "none", "group_field_list": []interface{}{"hostName"},
		"queries": []interface{}{map[string]interface{}{"expr": "*", "window": 300}},
	}); err == nil || !strings.Contains(err.Error(), "group_field_list requires query_config.group_type to be custom") {
		t.Fatalf("group_field_list without custom grouping was not rejected: %v", err)
	}
	for _, value := range []bool{false, true} {
		config := map[string]interface{}{"type": "UMODEL_METRICSET_QUERY", "window_secs": 60, "aggregate": "AVG", "enable_data_complete_check": value}
		if err := cmsAlertRuleV2PublicValidateNative(t, "query", config); err == nil || !strings.Contains(err.Error(), "enable_data_complete_check is only supported for PROMETHEUS_SINGLE_QUERY") {
			t.Fatalf("enable_data_complete_check=%t was not rejected for UMODEL_METRICSET_QUERY: %v", value, err)
		}
	}
	if err := cmsAlertRuleV2PublicValidateNative(t, "query", map[string]interface{}{"type": "UMODEL_METRICSET_QUERY"}); err == nil || !strings.Contains(err.Error(), "window_secs") {
		t.Fatalf("missing window_secs was not rejected: %v", err)
	}
	if err := cmsAlertRuleV2PublicValidateNative(t, "query", map[string]interface{}{"type": "UMODEL_METRICSET_QUERY", "window_secs": 0, "aggregate": "AVG"}); err == nil || !strings.Contains(err.Error(), "window_secs") {
		t.Fatalf("explicit zero window_secs was not rejected: %v", err)
	}
	for _, value := range []int{59, 86401} {
		if err := cmsAlertRuleV2PublicValidateNative(t, "query", map[string]interface{}{"type": "UMODEL_METRICSET_QUERY", "window_secs": value, "aggregate": "AVG"}); err == nil || !strings.Contains(err.Error(), "between 60 and 86400") {
			t.Fatalf("out-of-range metric window_secs=%d was not rejected: %v", value, err)
		}
		if err := cmsAlertRuleV2PublicValidateNative(t, "query", map[string]interface{}{"type": "UMODEL_LOGSET_QUERY", "log_set": "logset", "expr": "*", "window_secs": value}); err == nil || !strings.Contains(err.Error(), "between 60 and 86400") {
			t.Fatalf("out-of-range log-set window_secs=%d was not rejected: %v", value, err)
		}
	}
	if err := cmsAlertRuleV2PublicValidateNative(t, "query", map[string]interface{}{"type": "UMODEL_METRICSET_QUERY", "window_secs": 60, "aggregate": ""}); err == nil || !strings.Contains(err.Error(), "aggregate") {
		t.Fatalf("explicit empty aggregate was not rejected: %v", err)
	}
	if err := cmsAlertRuleV2PublicValidateNative(t, "query", map[string]interface{}{"type": "UMODEL_LOGSET_QUERY", "log_set": "logset", "expr": "*", "window_secs": 60}); err != nil {
		t.Fatalf("valid logset query rejected: %v", err)
	}
	if err := cmsAlertRuleV2PublicValidateNative(t, "query", map[string]interface{}{"type": "UMODEL_LOGSET_QUERY", "window_secs": 60}); err == nil || !strings.Contains(err.Error(), "log_set") {
		t.Fatalf("missing log_set was not rejected: %v", err)
	}
	if err := cmsAlertRuleV2PublicValidateNative(t, "query", map[string]interface{}{"type": "UMODEL_LOGSET_QUERY", "log_set": "logset", "expr": "*"}); err == nil || !strings.Contains(err.Error(), "window_secs") {
		t.Fatalf("missing log-set window_secs was not rejected: %v", err)
	}
	if err := cmsAlertRuleV2PublicValidateNative(t, "query", map[string]interface{}{"type": "UMODEL_LOGSET_QUERY", "log_set": "logset", "expr": "*", "window_secs": 0}); err == nil || !strings.Contains(err.Error(), "window_secs") {
		t.Fatalf("explicit zero log-set window_secs was not rejected: %v", err)
	}
	validPrometheusMulti := map[string]interface{}{
		"type": "PROMETHEUS_MULTI_QUERY",
		"queries": []interface{}{
			map[string]interface{}{"name": "$A", "expr": "up"},
			map[string]interface{}{"name": "$B", "expr": "rate(http_requests_total[5m])"},
		},
	}
	if err := cmsAlertRuleV2PublicValidateNative(t, "query", validPrometheusMulti); err != nil {
		t.Fatalf("valid Prometheus multi query rejected: %v", err)
	}
	validUModelMulti := map[string]interface{}{
		"type": "UMODEL_METRICSET_MULTI_QUERY",
		"queries": []interface{}{map[string]interface{}{
			"name": "$A", "metric_set": "apm.metric.apm.service", "metric": "request_count",
			"label_filters": []interface{}{map[string]interface{}{"name": "env", "operator": "=", "value": "prod"}},
		}},
	}
	if err := cmsAlertRuleV2PublicValidateNative(t, "query", validUModelMulti); err != nil {
		t.Fatalf("valid UModel multi query rejected: %v", err)
	}
	for _, testCase := range []struct {
		name    string
		config  map[string]interface{}
		wantErr string
	}{
		{
			name:    "multi query missing entries",
			config:  map[string]interface{}{"type": "PROMETHEUS_MULTI_QUERY"},
			wantErr: "queries must contain at least one entry",
		},
		{
			name:    "multi query missing name",
			config:  map[string]interface{}{"type": "PROMETHEUS_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"expr": "up"}}},
			wantErr: "queries.0.name is required",
		},
		{
			name:    "multi query duplicate name",
			config:  map[string]interface{}{"type": "PROMETHEUS_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"name": "$A", "expr": "up"}, map[string]interface{}{"name": "$A", "expr": "up"}}},
			wantErr: "name must be unique",
		},
		{
			name:    "Prometheus multi rejects UModel fields",
			config:  map[string]interface{}{"type": "PROMETHEUS_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"name": "$A", "expr": "up", "metric": "request_count"}}},
			wantErr: "supports only name and expr",
		},
		{
			name:    "UModel multi requires metric fields",
			config:  map[string]interface{}{"type": "UMODEL_METRICSET_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"name": "$A"}}},
			wantErr: "metric_set and metric are required",
		},
		{
			name:    "multi query rejects SLS fields",
			config:  map[string]interface{}{"type": "PROMETHEUS_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"name": "$A", "expr": "up", "window": 300}}},
			wantErr: "only supported for SLS_MULTI_QUERY",
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			err := cmsAlertRuleV2PublicValidateNative(t, "query", testCase.config)
			if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
				t.Fatalf("expected error containing %q, got %v", testCase.wantErr, err)
			}
		})
	}
	validSLS := map[string]interface{}{
		"type": "SLS_MULTI_QUERY",
		"queries": []interface{}{
			map[string]interface{}{"expr": "*", "window": 300},
			map[string]interface{}{"expr": "status: 500", "start": 0, "end": 300},
		},
		"joinings": []interface{}{map[string]interface{}{
			"type": "InnerJoin", "conditions": []interface{}{map[string]interface{}{"lhs_field": "$0.id", "rhs_field": "$1.id", "operator": "=="}},
		}},
	}
	if err := cmsAlertRuleV2PublicValidateNative(t, "query", validSLS); err != nil {
		t.Fatalf("valid SLS query rejected: %v", err)
	}
	if err := cmsAlertRuleV2PublicValidateNative(t, "query", map[string]interface{}{"type": "SLS_MULTI_QUERY", "queries": validSLS["queries"], "joinings": validSLS["joinings"], "window_secs": 0}); err != nil {
		t.Fatalf("inapplicable zero SLS window_secs was not treated as unset: %v", err)
	}
	for _, testCase := range []struct {
		name   string
		config map[string]interface{}
		field  string
	}{
		{
			name:   "Prometheus offset",
			config: map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0", "offset_secs": 0},
			field:  "offset_secs",
		},
		{
			name:   "SLS log set",
			config: map[string]interface{}{"type": "SLS_MULTI_QUERY", "queries": validSLS["queries"], "joinings": validSLS["joinings"], "log_set": "logset"},
			field:  "log_set",
		},
		{
			name:   "SLS window secs",
			config: map[string]interface{}{"type": "SLS_MULTI_QUERY", "queries": validSLS["queries"], "joinings": validSLS["joinings"], "window_secs": 60},
			field:  "window_secs",
		},
		{
			name:   "SLS explicit zero offset",
			config: map[string]interface{}{"type": "SLS_MULTI_QUERY", "queries": validSLS["queries"], "joinings": validSLS["joinings"], "offset_secs": 0},
			field:  "offset_secs",
		},
		{
			name:   "UModel multi aggregate rejected by current service contract",
			config: map[string]interface{}{"type": "UMODEL_METRICSET_MULTI_QUERY", "queries": validUModelMulti["queries"], "aggregate": "AVG"},
			field:  "aggregate",
		},
		{
			name:   "UModel multi window secs rejected by current service contract",
			config: map[string]interface{}{"type": "UMODEL_METRICSET_MULTI_QUERY", "queries": validUModelMulti["queries"], "window_secs": 60},
			field:  "window_secs",
		},
		{
			name:   "UModel multi explicit zero offset rejected by current service contract",
			config: map[string]interface{}{"type": "UMODEL_METRICSET_MULTI_QUERY", "queries": validUModelMulti["queries"], "offset_secs": 0},
			field:  "offset_secs",
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			err := cmsAlertRuleV2PublicValidateNative(t, "query", testCase.config)
			want := "query_config." + testCase.field + " is not supported for"
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("expected error containing %q, got %v", want, err)
			}
		})
	}
	for name, joinings := range map[string]interface{}{
		"missing": nil,
		"empty":   []interface{}{},
	} {
		t.Run("SLS two queries with "+name+" joinings", func(t *testing.T) {
			invalidJoinings := map[string]interface{}{
				"type": "SLS_MULTI_QUERY", "queries": validSLS["queries"], "joinings": joinings,
			}
			if err := cmsAlertRuleV2PublicValidateNative(t, "query", invalidJoinings); err == nil || !strings.Contains(err.Error(), "joinings must positionally connect consecutive queries") {
				t.Fatalf("%s joinings was not rejected: %v", name, err)
			}
		})
	}
	invalidSLS := map[string]interface{}{"type": "SLS_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"expr": "*", "start": 0, "end": 300, "window": 300}}}
	if err := cmsAlertRuleV2PublicValidateNative(t, "query", invalidSLS); err == nil || !strings.Contains(err.Error(), "mutually exclusive") {
		t.Fatalf("SLS window/start conflict was not rejected: %v", err)
	}
	if err := cmsAlertRuleV2PublicValidateNative(t, "datasource", map[string]interface{}{"type": "SLS", "stores": []interface{}{map[string]interface{}{"store": "store", "store_type": "LOG"}}}); err == nil || !strings.Contains(err.Error(), "project") {
		t.Fatalf("missing SLS project was not rejected: %v", err)
	}
	if err := cmsAlertRuleV2PublicValidateNative(t, "datasource", map[string]interface{}{"type": "SLS", "project": "project"}); err == nil || !strings.Contains(err.Error(), "stores") {
		t.Fatalf("missing SLS stores was not rejected: %v", err)
	}
	if err := cmsAlertRuleV2PublicValidateNative(t, "datasource", map[string]interface{}{"type": "SLS", "project": "project", "stores": []interface{}{map[string]interface{}{"store": "store", "store_type": "LOG"}}}); err != nil {
		t.Fatalf("valid SLS datasource rejected: %v", err)
	}
}

func TestUnitCmsAlertRuleV2WriteFieldMatrix(t *testing.T) {
	tests := []struct {
		kind    string
		name    string
		value   interface{}
		allowed string
		denied  string
	}{
		{kind: "query", name: "log_set", value: "logset", allowed: "UMODEL_LOGSET_QUERY", denied: "SLS_MULTI_QUERY"},
		{kind: "query", name: "group_type", value: "none", allowed: "SLS_MULTI_QUERY", denied: "UMODEL_METRICSET_QUERY"},
		{kind: "query", name: "queries", value: []interface{}{map[string]interface{}{"expr": "*", "window": 300}}, allowed: "SLS_MULTI_QUERY", denied: "PROMETHEUS_SINGLE_QUERY"},
		{kind: "query", name: "queries", value: []interface{}{map[string]interface{}{"name": "$A", "expr": "up"}}, allowed: "PROMETHEUS_MULTI_QUERY", denied: "PROMETHEUS_SINGLE_QUERY"},
		{kind: "query", name: "queries", value: []interface{}{map[string]interface{}{"name": "$A", "metric_set": "apm.metric.apm.service", "metric": "request_count"}}, allowed: "UMODEL_METRICSET_MULTI_QUERY", denied: "PROMETHEUS_SINGLE_QUERY"},
		{kind: "query", name: "joinings", value: []interface{}{map[string]interface{}{"type": "NoJoin"}}, allowed: "SLS_MULTI_QUERY", denied: "PROMETHEUS_SINGLE_QUERY"},
		{kind: "query", name: "window_secs", value: 60, allowed: "UMODEL_METRICSET_QUERY", denied: "SLS_MULTI_QUERY"},
		{kind: "query", name: "offset_secs", value: 0, allowed: "UMODEL_LOGSET_QUERY", denied: "PROMETHEUS_SINGLE_QUERY"},
		{kind: "query", name: "aggregate", value: "AVG", allowed: "UMODEL_METRICSET_QUERY", denied: "SLS_MULTI_QUERY"},
		{kind: "condition", name: "match_field", value: "content", allowed: "UMODEL_LOGSET_CONDITION", denied: "SLS_MULTI_CONDITION"},
		{kind: "condition", name: "match_operator", value: "PRESENT", allowed: "UMODEL_LOGSET_CONDITION", denied: "PROMETHEUS_SIMPLE_CONDITION"},
		{kind: "condition", name: "match_value", value: "error", allowed: "UMODEL_LOGSET_CONDITION", denied: "SLS_MULTI_CONDITION"},
		{kind: "condition", name: "count_operator", value: "GT", allowed: "UMODEL_LOGSET_CONDITION", denied: "SLS_MULTI_CONDITION"},
		{kind: "condition", name: "count_threshold", value: 0, allowed: "UMODEL_LOGSET_CONDITION", denied: "SLS_MULTI_CONDITION"},
		{kind: "condition", name: "alert_count", value: 0, allowed: "SLS_MULTI_CONDITION", denied: "UMODEL_LOGSET_CONDITION"},
		{kind: "condition", name: "abs_deviation", value: float64(0), allowed: "UMODEL_METRICSET_CONDITION", denied: "SLS_MULTI_CONDITION"},
		{kind: "condition", name: "baseline_period", value: "AUTO", allowed: "APM_SIMPLE_CONDITION", denied: "PROMETHEUS_SIMPLE_CONDITION"},
		{kind: "condition", name: "sensitivity", value: "MEDIUM", allowed: "UMODEL_METRICSET_CONDITION", denied: "SLS_MULTI_CONDITION"},
		{kind: "condition", name: "no_data_policy", value: "NO_DATA_TO_OK", allowed: "CLOUD_MONITORING_CONDITION", denied: "UMODEL_METRICSET_MULTI_CONDITION"},
		{kind: "condition", name: "no_data_alert_severity", value: "WARNING", allowed: "PROMETHEUS_SIMPLE_CONDITION", denied: "UMODEL_METRICSET_CONDITION"},
		{kind: "condition", name: "no_data_append_value", value: float64(0), allowed: "APM_SIMPLE_CONDITION", denied: "UMODEL_METRICSET_CONDITION"},
	}
	for _, tt := range tests {
		t.Run(tt.kind+"."+tt.name, func(t *testing.T) {
			allowedConfig := map[string]interface{}{"type": tt.allowed, tt.name: tt.value}
			if err := cmsAlertRuleV2PublicValidateNative(t, tt.kind, allowedConfig); err != nil && strings.Contains(err.Error(), tt.name+" is not supported") {
				t.Fatalf("allowed field was rejected for %s: %v", tt.allowed, err)
			}
			deniedConfig := map[string]interface{}{"type": tt.denied, tt.name: tt.value}
			if err := cmsAlertRuleV2PublicValidateNative(t, tt.kind, deniedConfig); err == nil || !strings.Contains(err.Error(), tt.name) {
				t.Fatalf("unsupported field was not rejected for %s: %v", tt.denied, err)
			}
		})
	}
}

func TestUnitCmsAlertRuleV2Expanders(t *testing.T) {
	options := cmsAlertRuleV2PublicNativeOptions(
		map[string]interface{}{
			"type": "SLS_MULTI_CONDITION", "no_data_alert_level": "ERROR", "alert_count": 2,
			"legacy_raw": "must-not-be-sent", "legacy_type": "must-not-be-sent",
			"triggers": []interface{}{map[string]interface{}{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR"}},
		},
		map[string]interface{}{
			"type":    "SLS_MULTI_QUERY",
			"prom_ql": "must-not-be-sent", "legacy_raw": "must-not-be-sent", "legacy_type": "must-not-be-sent",
			"queries": []interface{}{
				map[string]interface{}{"expr": "*", "start": 0, "end": 300},
				map[string]interface{}{"expr": "status: 500", "window": 300},
			},
			"joinings": []interface{}{map[string]interface{}{
				"type": "InnerJoin", "conditions": []interface{}{map[string]interface{}{"lhs_field": "$0.id", "rhs_field": "$1.id", "operator": "=="}},
			}},
		},
		map[string]interface{}{"type": "SLS", "project": "project", "stores": []interface{}{map[string]interface{}{"store": "store", "store_type": "LOG"}}},
	)
	provider := sdkv2.Provider()
	rcaType := provider.ResourcesMap["alicloud_cms_alert_rule_v2"].CoreConfigSchema().ImpliedType().AttributeTypes()["rca_config"].ElementType()
	options.additionalTopValues["rca_config"] = cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(rcaType, cmsAlertRuleV2PublicNativeMap(map[string]interface{}{
		"enable_rca": false, "digital_employee_name": "employee",
	}))})
	request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
	if err != nil {
		t.Fatalf("public expansion failed: %v", err)
	}
	query := request["queryConfig"].(map[string]interface{})
	expandedQueries := query["queries"].([]interface{})
	if expandedQueries[0].(map[string]interface{})["start"] != float64(0) {
		t.Fatalf("explicit zero SLS start was omitted: %#v", expandedQueries)
	}
	for _, key := range []string{"promQl", "legacyRaw", "legacyType", "logSet", "windowSecs", "offsetSecs"} {
		if _, ok := query[key]; ok {
			t.Fatalf("unexpected query field %s was sent", key)
		}
	}
	condition := request["conditionConfig"].(map[string]interface{})
	if condition["noDataAlertLevel"] != "ERROR" || condition["alertCount"] != float64(2) {
		t.Fatalf("SLS condition fields were not expanded: %#v", condition)
	}
	for _, key := range []string{"legacyRaw", "legacyType", "expressEscalation", "prometheus"} {
		if _, ok := condition[key]; ok {
			t.Fatalf("read-only condition field %s was sent", key)
		}
	}
	datasource := request["datasourceConfig"].(map[string]interface{})
	if datasource["project"] != "project" || len(datasource["stores"].([]interface{})) != 1 {
		t.Fatalf("SLS datasource was not expanded: %#v", datasource)
	}
	rca := request["rcaConfig"].(map[string]interface{})
	if !reflect.DeepEqual(rca, map[string]interface{}{"enableRca": false, "digitalEmployeeName": "employee"}) {
		t.Fatalf("RCA config was not expanded faithfully: %#v", rca)
	}
	t.Run("FixtureCallerIDCreateRegistersBeforeSinglePost", func(t *testing.T) {
		var registered []string
		disarmed := false
		createCalls := 0
		confirmCalls := 0
		createErr := cmsAlertRuleV2FixtureRoaError(t, http.StatusInternalServerError, "InternalError", "ambiguous")
		_, err := cmsAlertRuleV2FixtureCreateWithID("fixture-id", "alertActionId", func(id string) func() {
			registered = append(registered, id)
			return func() { disarmed = true }
		}, func() error {
			confirmCalls++
			return nil
		}, func() (map[string]interface{}, error) {
			createCalls++
			if !reflect.DeepEqual(registered, []string{"fixture-id"}) {
				t.Fatalf("cleanup was not registered before create: %#v", registered)
			}
			return nil, createErr
		})
		if err == nil || createCalls != 1 || confirmCalls != 1 || disarmed {
			t.Fatalf("ambiguous create calls=%d, confirmations=%d, disarmed=%t, err=%v", createCalls, confirmCalls, disarmed, err)
		}
	})
	t.Run("FixtureAmbiguousCreateWithoutOwnershipProofDisarmsCleanup", func(t *testing.T) {
		disarmed := false
		createCalls := 0
		confirmCalls := 0
		_, err := cmsAlertRuleV2FixtureCreateWithID("fixture-id", "alertActionId", func(id string) func() {
			return func() { disarmed = true }
		}, func() error {
			confirmCalls++
			return stderrors.New("expected ID was not created by this attempt")
		}, func() (map[string]interface{}, error) {
			createCalls++
			return nil, stderrors.New("connection reset before request application")
		})
		if err == nil || createCalls != 1 || confirmCalls != 1 || !disarmed {
			t.Fatalf("unconfirmed create calls=%d, confirmations=%d, disarmed=%t, err=%v", createCalls, confirmCalls, disarmed, err)
		}
	})
	t.Run("FixtureUnexpectedSuccessResponseDisarmsExpectedID", func(t *testing.T) {
		for _, testCase := range []struct {
			name              string
			response          map[string]interface{}
			wantRegistrations []string
		}{
			{name: "missing ID", response: map[string]interface{}{}, wantRegistrations: []string{"fixture-id"}},
			{name: "mismatched ID", response: map[string]interface{}{"alertActionId": "actual-id"}, wantRegistrations: []string{"fixture-id", "actual-id"}},
		} {
			t.Run(testCase.name, func(t *testing.T) {
				var registered []string
				var disarmed []string
				_, err := cmsAlertRuleV2FixtureCreateWithID("fixture-id", "alertActionId", func(id string) func() {
					registered = append(registered, id)
					return func() { disarmed = append(disarmed, id) }
				}, func() error {
					t.Fatal("ownership confirmation must not run after a successful response")
					return nil
				}, func() (map[string]interface{}, error) {
					return testCase.response, nil
				})
				if err == nil || !reflect.DeepEqual(registered, testCase.wantRegistrations) || !reflect.DeepEqual(disarmed, []string{"fixture-id"}) {
					t.Fatalf("unexpected success registrations=%v, disarmed=%v, err=%v", registered, disarmed, err)
				}
			})
		}
	})
	t.Run("FixtureKnownConflictDisarmsCallerIDCleanup", func(t *testing.T) {
		for _, fixture := range []struct {
			status int
			code   string
		}{{http.StatusBadRequest, "ResourceExist"}, {http.StatusConflict, "ConflictName"}} {
			createErr := cmsAlertRuleV2FixtureRoaError(t, fixture.status, fixture.code, "existing")
			registered := false
			disarmed := false
			createCalls := 0
			confirmCalls := 0
			_, err := cmsAlertRuleV2FixtureCreateWithID("fixture-id", "alertActionId", func(id string) func() {
				registered = true
				return func() { disarmed = true }
			}, func() error {
				confirmCalls++
				return nil
			}, func() (map[string]interface{}, error) {
				createCalls++
				return nil, createErr
			})
			if err == nil || createCalls != 1 || confirmCalls != 0 || !registered || !disarmed {
				t.Fatalf("known conflict calls=%d, confirmations=%d, registered=%t, disarmed=%t, err=%v", createCalls, confirmCalls, registered, disarmed, err)
			}
		}
	})
	t.Run("FixtureAmbiguousCreateReconcilesOnlyNewMatches", func(t *testing.T) {
		remaining := map[string]bool{"id-a": true, "id-b": true}
		baseline := map[string]struct{}{"id-a": {}}
		var cleanups []func()
		page := 0
		selected, err := cmsAlertRuleV2FixtureReconcile(stderrors.New("timeout after side effect"), baseline, func() ([]string, bool, error) {
			page++
			switch page {
			case 1:
				return []string{"id-a", "id-a"}, false, nil
			case 2:
				return []string{"id-b"}, true, nil
			default:
				t.Fatalf("unexpected reconciliation page %d", page)
				return nil, true, nil
			}
		}, func(id string) {
			cleanups = append(cleanups, func() { delete(remaining, id) })
		})
		if err != nil || selected != "id-b" || page != 2 || len(cleanups) != 1 {
			t.Fatalf("reconciliation selected=%q pages=%d cleanups=%d err=%v", selected, page, len(cleanups), err)
		}
		for i := len(cleanups) - 1; i >= 0; i-- {
			cleanups[i]()
		}
		if !remaining["id-a"] || remaining["id-b"] {
			t.Fatalf("cleanup did not preserve the baseline object and remove only the new object: %#v", remaining)
		}
	})
	t.Run("FixtureAmbiguousCreateLeavesBaselineOnlyMatchesUntouched", func(t *testing.T) {
		pageCalls := 0
		registered := 0
		selected, err := cmsAlertRuleV2FixtureReconcile(stderrors.New("connection reset before request application"), map[string]struct{}{"pre-existing-id": {}}, func() ([]string, bool, error) {
			pageCalls++
			return []string{"pre-existing-id"}, true, nil
		}, func(id string) {
			registered++
		})
		if err == nil || selected != "" || pageCalls != 1 || registered != 0 {
			t.Fatalf("baseline-only reconciliation selected=%q pages=%d registrations=%d err=%v", selected, pageCalls, registered, err)
		}
	})
	t.Run("FixtureAmbiguousCreateRejectsMultipleNewMatches", func(t *testing.T) {
		pageCalls := 0
		registered := 0
		selected, err := cmsAlertRuleV2FixtureReconcile(stderrors.New("timeout after side effect"), map[string]struct{}{"baseline-id": {}}, func() ([]string, bool, error) {
			pageCalls++
			return []string{"baseline-id", "new-id-a", "new-id-b"}, true, nil
		}, func(id string) {
			registered++
		})
		if err == nil || selected != "" || pageCalls != 1 || registered != 0 {
			t.Fatalf("multiple-new-match reconciliation selected=%q pages=%d registrations=%d err=%v", selected, pageCalls, registered, err)
		}
	})
	t.Run("FixtureKnownConflictDoesNotAdoptRemoteObjects", func(t *testing.T) {
		for _, fixture := range []struct {
			status int
			code   string
		}{{http.StatusBadRequest, "ResourceExist"}, {http.StatusConflict, "ConflictName"}} {
			createErr := cmsAlertRuleV2FixtureRoaError(t, fixture.status, fixture.code, "existing")
			pageCalls := 0
			registered := 0
			selected, err := cmsAlertRuleV2FixtureReconcile(createErr, map[string]struct{}{"pre-existing-id": {}}, func() ([]string, bool, error) {
				pageCalls++
				return []string{"pre-existing-id"}, true, nil
			}, func(id string) {
				registered++
			})
			if err == nil || selected != "" || pageCalls != 0 || registered != 0 {
				t.Fatalf("known conflict selected=%q pages=%d registrations=%d err=%v", selected, pageCalls, registered, err)
			}
		}
	})
	t.Run("FixtureCreateErrorClassification", func(t *testing.T) {
		definite := []error{
			cmsAlertRuleV2FixtureRoaError(t, http.StatusBadRequest, "ParameterInvalid", "bad request"),
			cmsAlertRuleV2FixtureRoaError(t, http.StatusBadRequest, "ResourceExist", "existing"),
			cmsAlertRuleV2FixtureRoaError(t, http.StatusConflict, "ConflictName", "existing"),
		}
		ambiguous := cmsAlertRuleV2FixtureRoaError(t, http.StatusInternalServerError, "InternalError", "unknown")
		for _, err := range definite {
			if cmsAlertRuleV2FixtureAmbiguousCreateError(err) {
				t.Fatalf("definite rejection was classified as ambiguous: %v", err)
			}
		}
		if !cmsAlertRuleV2FixtureAmbiguousCreateError(ambiguous) || !cmsAlertRuleV2FixtureAmbiguousCreateError(stderrors.New("connection reset")) {
			t.Fatalf("unknown-result error was not classified as ambiguous")
		}
	})
}

func TestUnitCmsAlertRuleV2ParseQueryRelations(t *testing.T) {
	options := cmsAlertRuleV2PublicNativeOptions(
		map[string]interface{}{"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60},
		map[string]interface{}{
			"type": "SLS_MULTI_QUERY",
			"queries": []interface{}{
				map[string]interface{}{"expr": "*", "start": 0, "end": 300},
				map[string]interface{}{"expr": "status: 500", "window": 300},
			},
			"joinings": []interface{}{map[string]interface{}{
				"type": "InnerJoin", "conditions": []interface{}{map[string]interface{}{"lhs_field": "$0.id", "rhs_field": "$1.id", "operator": "=="}},
			}},
		},
		map[string]interface{}{"type": "SLS", "project": "project", "stores": []interface{}{map[string]interface{}{"store": "store", "store_type": "LOG"}}},
	)
	request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
	if err != nil {
		t.Fatalf("valid public relations were rejected: %v", err)
	}
	query := request["queryConfig"].(map[string]interface{})
	if len(query["queries"].([]interface{})) != 2 || len(query["joinings"].([]interface{})) != 1 {
		t.Fatalf("public relations were not serialized: %#v", query)
	}
	options.readResponseModifier = func(rule map[string]interface{}) {
		queryConfig := rule["queryConfig"].(map[string]interface{})
		joining := queryConfig["joinings"].([]interface{})[0].(map[string]interface{})
		joining["conditions"] = []interface{}{"invalid"}
	}
	_, err = cmsAlertRuleV2PublicApplyWithOptions(t, options)
	if err == nil || !strings.Contains(err.Error(), "query_config.joinings.0.conditions.0") || !strings.Contains(err.Error(), "test-rule-id") {
		t.Fatalf("public relation error lacks path or resource ID: %v", err)
	}
	queries, _, err := cloudmonitorservice.CmsAlertRuleV2ParseQueryRelations("test-rule-id", map[string]interface{}{
		"type": "UMODEL_METRICSET_MULTI_QUERY",
		"queries": []interface{}{map[string]interface{}{
			"name": "$A", "metricSet": "apm.metric.apm.service", "metric": "request_count",
			"labelFilters": []interface{}{map[string]interface{}{"name": "env", "operator": "=", "value": "prod"}},
		}},
	})
	if err != nil {
		t.Fatalf("valid multi-query response was rejected: %v", err)
	}
	if len(queries) != 1 || queries[0]["name"] != "$A" || queries[0]["metric_set"] != "apm.metric.apm.service" || queries[0]["metric"] != "request_count" {
		t.Fatalf("multi-query identity was not preserved: %#v", queries)
	}
	labelFilters, _ := queries[0]["label_filters"].([]map[string]interface{})
	if len(labelFilters) != 1 || labelFilters[0]["name"] != "env" || labelFilters[0]["operator"] != "=" || labelFilters[0]["value"] != "prod" {
		t.Fatalf("multi-query label filters were not preserved: %#v", queries[0])
	}
	_, _, err = cloudmonitorservice.CmsAlertRuleV2ParseQueryRelations("test-rule-id", map[string]interface{}{
		"queries": []interface{}{map[string]interface{}{"labelFilters": []interface{}{"invalid"}}},
	})
	if err == nil || !strings.Contains(err.Error(), "queries.0.label_filters.0") {
		t.Fatalf("invalid multi-query label filter lacks a precise path: %v", err)
	}
}

func TestUnitCmsAlertRuleV2ExplicitZeroValues(t *testing.T) {
	apply := func(condition, query map[string]interface{}, datasource ...map[string]interface{}) map[string]interface{} {
		t.Helper()
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, cmsAlertRuleV2PublicNativeOptions(condition, query, datasource...))
		if err != nil {
			t.Fatalf("public explicit-value apply failed: %v", err)
		}
		return request
	}
	prometheusCondition := map[string]interface{}{"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60}
	prometheusQuery := map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"}
	queryRequest := apply(prometheusCondition, map[string]interface{}{
		"type": "PROMETHEUS_SINGLE_QUERY", "enable_data_complete_check": false,
	})
	query := queryRequest["queryConfig"].(map[string]interface{})
	if value, ok := query["enableDataCompleteCheck"].(bool); !ok || value {
		t.Fatalf("explicit false data-complete check was omitted: %#v", query)
	}
	if value, ok := query["offsetSecs"]; ok {
		t.Fatalf("unconfigured offset was serialized: %#v", value)
	}
	queryRequest = apply(map[string]interface{}{
		"type": "UMODEL_METRICSET_CONDITION", "operator": "GT", "severity": "ERROR", "duration_secs": 60, "threshold": float64(1),
	}, map[string]interface{}{
		"type": "UMODEL_METRICSET_QUERY", "window_secs": 60, "aggregate": "AVG", "offset_secs": 0,
	})
	query = queryRequest["queryConfig"].(map[string]interface{})
	if value, ok := query["offsetSecs"].(float64); !ok || value != 0 {
		t.Fatalf("explicit zero UModel offset was omitted: %#v", query)
	}

	conditionRequest := apply(map[string]interface{}{
		"type": "UMODEL_METRICSET_CONDITION", "operator": "GT", "severity": "ERROR", "duration_secs": 60, "threshold": float64(0),
	}, prometheusQuery)
	umodel := conditionRequest["conditionConfig"].(map[string]interface{})
	if value, ok := umodel["threshold"].(float64); !ok || value != 0 {
		t.Fatalf("explicit zero UModel threshold was omitted: %#v", umodel)
	}
	conditionRequest = apply(map[string]interface{}{
		"type": "UMODEL_METRICSET_CONDITION", "operator": "IN_RANGE", "severity": "ERROR", "duration_secs": 60, "min": float64(0), "max": float64(0),
	}, prometheusQuery)
	umodelRange := conditionRequest["conditionConfig"].(map[string]interface{})
	for _, key := range []string{"min", "max"} {
		if value, ok := umodelRange[key].(float64); !ok || value != 0 {
			t.Fatalf("explicit zero UModel range field %s was omitted: %#v", key, umodelRange)
		}
	}
	conditionRequest = apply(map[string]interface{}{
		"type": "UMODEL_METRICSET_CONDITION", "operator": "OUT_OF_BAND", "severity": "ERROR", "duration_secs": 60,
		"sensitivity": "MEDIUM", "baseline_period": "AUTO", "abs_deviation": float64(0),
	}, prometheusQuery)
	umodelBaseline := conditionRequest["conditionConfig"].(map[string]interface{})
	if value, ok := umodelBaseline["absDeviation"].(float64); !ok || value != 0 {
		t.Fatalf("explicit zero UModel absolute deviation was omitted: %#v", umodelBaseline)
	}

	conditionRequest = apply(map[string]interface{}{
		"type": "UMODEL_LOGSET_CONDITION", "match_operator": "PRESENT", "severity": "ERROR", "duration_secs": 60,
		"count_operator": "GT", "count_threshold": 0,
	}, map[string]interface{}{
		"type": "UMODEL_LOGSET_QUERY", "log_set": "logset", "expr": "*", "window_secs": 60,
	})
	umodelLogSet := conditionRequest["conditionConfig"].(map[string]interface{})
	if value, ok := umodelLogSet["countThreshold"].(float64); !ok || value != 0 {
		t.Fatalf("explicit zero UModel log-set count threshold was omitted: %#v", umodelLogSet)
	}

	slsQuery := map[string]interface{}{
		"type": "SLS_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"expr": "*", "window": 300}},
	}
	slsDatasource := map[string]interface{}{
		"type": "SLS", "project": "project", "stores": []interface{}{map[string]interface{}{"store": "store", "store_type": "LOG"}},
	}
	conditionRequest = apply(map[string]interface{}{
		"type": "SLS_MULTI_CONDITION", "alert_count": 0,
		"triggers": []interface{}{map[string]interface{}{
			"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR",
		}},
	}, slsQuery, slsDatasource)
	sls := conditionRequest["conditionConfig"].(map[string]interface{})
	if value, ok := sls["alertCount"].(float64); !ok || value != 0 {
		t.Fatalf("explicit zero SLS alert count was omitted: %#v", sls)
	}
	if value, ok := sls["countThreshold"]; ok {
		t.Fatalf("unconfigured SLS top-level count threshold was serialized: %#v", value)
	}
	slsTrigger := sls["triggers"].([]interface{})[0].(map[string]interface{})
	if value, ok := slsTrigger["countThreshold"]; ok {
		t.Fatalf("deprecated SLS trigger count threshold reached the write request: %#v", value)
	}

	conditionRequest = apply(map[string]interface{}{
		"type": "UMODEL_METRICSET_MULTI_CONDITION", "enable_severity_suppression": false, "duration_secs": 60,
		"triggers": []interface{}{map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "threshold": float64(0), "severity": "ERROR", "duration_secs": 0}},
	}, prometheusQuery)
	multi := conditionRequest["conditionConfig"].(map[string]interface{})
	if value, ok := multi["enableSeveritySuppression"].(bool); !ok || value {
		t.Fatalf("explicit false severity suppression was omitted: %#v", multi)
	}
	multiTrigger := multi["triggers"].([]interface{})[0].(map[string]interface{})
	if value, ok := multiTrigger["durationSecs"].(float64); !ok || value != 0 {
		t.Fatalf("explicit zero multi-trigger duration was omitted: %#v", multiTrigger)
	}
	if value, ok := multiTrigger["threshold"].(float64); !ok || value != 0 {
		t.Fatalf("explicit zero multi-trigger threshold was omitted: %#v", multiTrigger)
	}
	if _, ok := multiTrigger["condition"]; ok {
		t.Fatalf("SLS condition leaked into a multi-trigger request: %#v", multiTrigger)
	}

	conditionRequest = apply(map[string]interface{}{
		"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
		"triggers": []interface{}{map[string]interface{}{
			"expression_type": "COMPOSITE", "logic_operator": "AND", "severity": "ERROR",
			"conditions": []interface{}{map[string]interface{}{"query_name": "$A", "operator": "OUT_OF_BAND", "sensitivity": "HIGH", "abs_deviation": float64(0)}},
		}},
	}, map[string]interface{}{
		"type": "UMODEL_METRICSET_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"name": "$A", "metric_set": "apm.metric.apm.service", "metric": "request_count"}},
	})
	compositeTrigger := conditionRequest["conditionConfig"].(map[string]interface{})["triggers"].([]interface{})[0].(map[string]interface{})
	compositeCondition := compositeTrigger["conditions"].([]interface{})[0].(map[string]interface{})
	if value, ok := compositeCondition["absDeviation"].(float64); !ok || value != 0 {
		t.Fatalf("explicit zero composite absolute deviation was omitted: %#v", compositeCondition)
	}
	if _, ok := compositeCondition["expressionType"]; ok {
		t.Fatalf("composite child expressionType reached the write request: %#v", compositeCondition)
	}

	conditionRequest = apply(map[string]interface{}{
		"type": "APM_SIMPLE_CONDITION", "operator": "GT", "aggregate": "AVG", "threshold": float64(1),
		"no_data_policy": "APPEND_VALUE", "no_data_append_value": float64(0),
	}, prometheusQuery)
	apm := conditionRequest["conditionConfig"].(map[string]interface{})
	if value, ok := apm["noDataAppendValue"].(float64); !ok || value != 0 {
		t.Fatalf("explicit zero APM append value was omitted: %#v", apm)
	}

	conditionRequest = apply(map[string]interface{}{
		"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
		"triggers": []interface{}{map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "threshold": float64(1), "severity": "ERROR"}},
	}, prometheusQuery)
	unconfiguredMulti := conditionRequest["conditionConfig"].(map[string]interface{})
	if _, ok := unconfiguredMulti["enableSeveritySuppression"]; ok {
		t.Fatalf("unconfigured false severity suppression was sent: %#v", unconfiguredMulti)
	}
	unconfiguredTrigger := unconfiguredMulti["triggers"].([]interface{})[0].(map[string]interface{})
	if _, ok := unconfiguredTrigger["durationSecs"]; ok {
		t.Fatalf("unconfigured zero trigger duration was sent: %#v", unconfiguredTrigger)
	}
	conditionRequest = apply(map[string]interface{}{
		"type": "APM_SIMPLE_CONDITION", "operator": "GT", "aggregate": "AVG", "threshold": float64(1),
	}, prometheusQuery)
	unconfiguredApm := conditionRequest["conditionConfig"].(map[string]interface{})
	if _, ok := unconfiguredApm["noDataAppendValue"]; ok {
		t.Fatalf("unconfigured zero APM append value was sent: %#v", unconfiguredApm)
	}
	t.Run("explicit empty labels map", func(t *testing.T) {
		options := cmsAlertRuleV2PublicNativeOptions(prometheusCondition, prometheusQuery)
		options.additionalTopValues = map[string]cty.Value{
			"labels": cmsAlertRuleV2PublicNativeValue(map[string]interface{}{}),
		}
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err != nil {
			t.Fatalf("explicit empty labels map failed public apply: %v", err)
		}
		labels, ok := request["labels"].(map[string]interface{})
		if !ok || len(labels) != 0 {
			t.Fatalf("explicit empty labels map was not preserved as a present empty object: %#v", request["labels"])
		}
	})
}

func TestUnitCmsAlertRuleV2OrderedCollections(t *testing.T) {
	options := cmsAlertRuleV2PublicNativeOptions(
		map[string]interface{}{
			"type": "SLS_MULTI_CONDITION",
			"triggers": []interface{}{
				map[string]interface{}{"operator": "HAS_DATA_MATCH_COUNT", "condition": "first", "count_condition": "__count__ > 0", "severity": "ERROR"},
				map[string]interface{}{"operator": "HAS_DATA_MATCH_COUNT", "condition": "second", "count_condition": "__count__ > 0", "severity": "WARN"},
			},
		},
		map[string]interface{}{
			"type": "SLS_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"expr": "*", "window": 300}},
		},
		map[string]interface{}{
			"type": "SLS", "project": "project", "stores": []interface{}{map[string]interface{}{"store": "store", "store_type": "LOG"}},
		},
	)
	provider := sdkv2.Provider()
	topType := provider.ResourcesMap["alicloud_cms_alert_rule_v2"].CoreConfigSchema().ImpliedType()
	observeType := topType.AttributeTypes()["observe_resource_config"].ElementType()
	actionIntegrationType := topType.AttributeTypes()["action_integration_config"].ElementType()
	options.additionalTopValues["action_integration_config"] = cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(actionIntegrationType, map[string]cty.Value{
		"enabled": cty.False,
	})})
	options.additionalTopValues["observe_resource_config"] = cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(observeType, cmsAlertRuleV2PublicNativeMap(map[string]interface{}{
		"relation_type": "CLOUD_INSTANCE", "resources": []interface{}{"resource-b", "resource-a"},
		"namespace": "acs_ecs_dashboard", "product_category": "ecs",
	}))})
	var capturedState tfprotov5.DynamicValue
	options.capturedState = &capturedState
	options.readResponseModifier = func(rule map[string]interface{}) {
		delete(rule, "actionIntegrationConfig")
		condition := rule["conditionConfig"].(map[string]interface{})
		delete(condition, "severity")
		triggers := condition["triggers"].([]interface{})
		triggers[0], triggers[1] = triggers[1], triggers[0]
		triggers[0].(map[string]interface{})["severity"] = "WARNING"
		observe := rule["observeResourceConfig"].(map[string]interface{})
		resources := observe["resources"].([]interface{})
		resources[0], resources[1] = resources[1], resources[0]
	}
	request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
	if err != nil {
		t.Fatalf("public ordered-collection update failed: %v", err)
	}
	if request["action"] != "CREATE" {
		t.Fatalf("ordered-collection proof did not reach Create: %#v", request)
	}
	stateType := provider.ResourcesMap["alicloud_cms_alert_rule_v2"].CoreConfigSchema().ImpliedType()
	stateValue, err := msgpack.Unmarshal(capturedState.MsgPack, stateType)
	if err != nil {
		t.Fatalf("decoding post-Read state failed: %v", err)
	}
	condition := stateValue.AsValueMap()["condition_config"].AsValueSlice()[0].AsValueMap()
	triggers := condition["triggers"].AsValueSlice()
	if triggers[0].AsValueMap()["condition"].AsString() != "first" || triggers[1].AsValueMap()["condition"].AsString() != "second" {
		t.Fatalf("post-Read maps were not restored to configuration order: %#v", triggers)
	}
	if triggers[1].AsValueMap()["severity"].AsString() != "WARNING" {
		t.Fatalf("post-Read severity alias was not canonicalized to WARNING: %#v", triggers[1])
	}
	if !condition["relation"].IsNull() && condition["relation"].AsString() != "" {
		t.Fatalf("unconfigured SLS relation was serialized into state: %#v", condition["relation"])
	}
	if condition["severity"].AsString() != "" {
		t.Fatalf("omitted condition severity did not retain a stable empty value: %#v", condition["severity"])
	}
	actionIntegration := stateValue.AsValueMap()["action_integration_config"].AsValueSlice()
	if len(actionIntegration) != 1 || actionIntegration[0].AsValueMap()["enabled"].True() {
		t.Fatalf("configured disabled action integration was not preserved after Read: %#v", actionIntegration)
	}
	observe := stateValue.AsValueMap()["observe_resource_config"].AsValueSlice()[0].AsValueMap()
	expectedResources := cty.ListVal([]cty.Value{cty.StringVal("resource-b"), cty.StringVal("resource-a")})
	if !reflect.DeepEqual(observe["resources"], expectedResources) {
		t.Fatalf("post-Read scalar values were not restored to configuration order: %#v", observe["resources"])
	}
	t.Run("COMPOSITE children restore order across equivalent numeric encodings", func(t *testing.T) {
		compositeOptions := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{
				"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
				"triggers": []interface{}{map[string]interface{}{
					"expression_type": "COMPOSITE", "logic_operator": "AND", "severity": "ERROR",
					"conditions": []interface{}{
						map[string]interface{}{"query_name": "$A", "operator": "GT", "threshold": float64(1)},
						map[string]interface{}{"query_name": "$B", "operator": "OUT_OF_BAND", "baseline_period": "DAILY", "abs_deviation": float64(0.5)},
					},
				}},
			},
			map[string]interface{}{"type": "UMODEL_METRICSET_MULTI_QUERY", "queries": []interface{}{
				map[string]interface{}{"name": "$A", "metric_set": "apm.metric.apm.service", "metric": "request_count"},
				map[string]interface{}{"name": "$B", "metric_set": "apm.metric.apm.service", "metric": "request_count"},
			}},
		)
		compositeOptions.readResponseModifier = func(rule map[string]interface{}) {
			conditions := rule["conditionConfig"].(map[string]interface{})["triggers"].([]interface{})[0].(map[string]interface{})["conditions"].([]interface{})
			conditions[0], conditions[1] = conditions[1], conditions[0]
			conditions[0].(map[string]interface{})["sensitivity"] = "MEDIUM"
			conditions[1].(map[string]interface{})["threshold"] = json.Number("1.0")
			for _, raw := range conditions {
				delete(raw.(map[string]interface{}), "expressionType")
			}
		}
		var compositeState tfprotov5.DynamicValue
		compositeOptions.capturedState = &compositeState
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, compositeOptions); err != nil {
			t.Fatalf("COMPOSITE reordered Read failed: %v", err)
		}
		stateValue, err := msgpack.Unmarshal(compositeState.MsgPack, stateType)
		if err != nil {
			t.Fatalf("decoding COMPOSITE reordered state failed: %v", err)
		}
		condition := stateValue.AsValueMap()["condition_config"].AsValueSlice()[0].AsValueMap()
		conditions := condition["triggers"].AsValueSlice()[0].AsValueMap()["conditions"].AsValueSlice()
		if len(conditions) != 2 || conditions[0].AsValueMap()["query_name"].AsString() != "$A" || conditions[1].AsValueMap()["query_name"].AsString() != "$B" {
			t.Fatalf("COMPOSITE child order was not restored: %#v", conditions)
		}
		for i, operator := range []string{"GT", "OUT_OF_BAND"} {
			child := conditions[i].AsValueMap()
			if child["operator"].AsString() != operator || child["expression_type"].AsString() != "SIMPLE" {
				t.Fatalf("COMPOSITE child %d did not retain fixed read semantics: %#v", i, child)
			}
		}
		if conditions[1].AsValueMap()["sensitivity"].AsString() != "MEDIUM" {
			t.Fatalf("server default sensitivity was not preserved: %#v", conditions[1])
		}
	})
	t.Run("zero and missing numeric identity remains equivalent", func(t *testing.T) {
		zeroOptions := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{
				"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
				"triggers": []interface{}{map[string]interface{}{
					"expression_type": "COMPOSITE", "logic_operator": "AND", "severity": "ERROR",
					"conditions": []interface{}{
						map[string]interface{}{"query_name": "$A", "operator": "GT", "threshold": float64(0)},
						map[string]interface{}{"query_name": "$B", "operator": "OUT_OF_BAND", "baseline_period": "DAILY", "abs_deviation": float64(0.5)},
					},
				}},
			},
			map[string]interface{}{"type": "UMODEL_METRICSET_MULTI_QUERY", "queries": []interface{}{
				map[string]interface{}{"name": "$A", "metric_set": "apm.metric.apm.service", "metric": "request_count"},
				map[string]interface{}{"name": "$B", "metric_set": "apm.metric.apm.service", "metric": "request_count"},
			}},
		)
		zeroOptions.readResponseModifier = func(rule map[string]interface{}) {
			conditions := rule["conditionConfig"].(map[string]interface{})["triggers"].([]interface{})[0].(map[string]interface{})["conditions"].([]interface{})
			conditions[0], conditions[1] = conditions[1], conditions[0]
			conditions[0].(map[string]interface{})["sensitivity"] = "MEDIUM"
			conditions[1].(map[string]interface{})["threshold"] = json.Number("0.0")
			for _, raw := range conditions {
				delete(raw.(map[string]interface{}), "expressionType")
			}
		}
		var zeroState tfprotov5.DynamicValue
		zeroOptions.capturedState = &zeroState
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, zeroOptions); err != nil {
			t.Fatalf("zero-valued COMPOSITE reordered Read failed: %v", err)
		}
		stateValue, err := msgpack.Unmarshal(zeroState.MsgPack, stateType)
		if err != nil {
			t.Fatalf("decoding zero-valued COMPOSITE state failed: %v", err)
		}
		condition := stateValue.AsValueMap()["condition_config"].AsValueSlice()[0].AsValueMap()
		conditions := condition["triggers"].AsValueSlice()[0].AsValueMap()["conditions"].AsValueSlice()
		if len(conditions) != 2 || conditions[0].AsValueMap()["query_name"].AsString() != "$A" || conditions[1].AsValueMap()["query_name"].AsString() != "$B" {
			t.Fatalf("zero-valued COMPOSITE child order was not restored: %#v", conditions)
		}
	})
	t.Run("COMPOSITE and SIMPLE triggers restore order with inherited duration and normalized child identity", func(t *testing.T) {
		parentOptions := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{
				"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
				"triggers": []interface{}{
					map[string]interface{}{
						"expression_type": "COMPOSITE", "logic_operator": "AND", "severity": "CRITICAL",
						"conditions": []interface{}{
							map[string]interface{}{"query_name": "$A", "operator": "GT", "threshold": float64(0)},
							map[string]interface{}{"query_name": "$B", "operator": "OUT_OF_BAND", "baseline_period": "DAILY", "abs_deviation": float64(0.5)},
						},
					},
					map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$A", "operator": "IN_RANGE", "min": float64(1), "max": float64(90), "duration_secs": 60, "severity": "WARNING"},
				},
			},
			map[string]interface{}{"type": "UMODEL_METRICSET_MULTI_QUERY", "queries": []interface{}{
				map[string]interface{}{"name": "$A", "metric_set": "apm.metric.apm.service", "metric": "request_count"},
				map[string]interface{}{"name": "$B", "metric_set": "apm.metric.apm.service", "metric": "request_count"},
			}},
		)
		parentOptions.standaloneRead = true
		parentOptions.standaloneReadPlan = true
		parentOptions.readResponseModifier = func(rule map[string]interface{}) {
			triggers := rule["conditionConfig"].(map[string]interface{})["triggers"].([]interface{})
			triggers[0], triggers[1] = triggers[1], triggers[0]
			triggers[1].(map[string]interface{})["durationSecs"] = json.Number("60")
			conditions := triggers[1].(map[string]interface{})["conditions"].([]interface{})
			conditions[0], conditions[1] = conditions[1], conditions[0]
			conditions[0].(map[string]interface{})["sensitivity"] = "MEDIUM"
			conditions[1].(map[string]interface{})["threshold"] = json.Number("0.0")
			for _, raw := range conditions {
				delete(raw.(map[string]interface{}), "expressionType")
			}
		}
		var parentState tfprotov5.DynamicValue
		parentOptions.capturedState = &parentState
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, parentOptions); err != nil {
			t.Fatalf("reordered trigger Read failed: %v", err)
		}
		stateValue, err := msgpack.Unmarshal(parentState.MsgPack, stateType)
		if err != nil {
			t.Fatalf("decoding reordered trigger state failed: %v", err)
		}
		condition := stateValue.AsValueMap()["condition_config"].AsValueSlice()[0].AsValueMap()
		triggers := condition["triggers"].AsValueSlice()
		if len(triggers) != 2 || triggers[0].AsValueMap()["expression_type"].AsString() != "COMPOSITE" || triggers[1].AsValueMap()["expression_type"].AsString() != "SIMPLE" {
			t.Fatalf("parent trigger order was not restored: %#v", triggers)
		}
		for i, trigger := range triggers {
			duration, _ := trigger.AsValueMap()["duration_secs"].AsBigFloat().Int64()
			if duration != 60 {
				t.Fatalf("trigger %d did not retain its effective duration: %#v", i, trigger)
			}
		}
		conditions := triggers[0].AsValueMap()["conditions"].AsValueSlice()
		if len(conditions) != 2 || conditions[0].AsValueMap()["operator"].AsString() != "GT" || conditions[1].AsValueMap()["operator"].AsString() != "OUT_OF_BAND" {
			t.Fatalf("nested child order was not restored: %#v", conditions)
		}
	})
	t.Run("same-shape omitted and explicit durations retain identity after reversed Read", func(t *testing.T) {
		sameShapeOptions := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{
				"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 120,
				"triggers": []interface{}{
					map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$A", "operator": "IN_RANGE", "min": float64(1), "max": float64(90), "severity": "ERROR"},
					map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$A", "operator": "IN_RANGE", "min": float64(1), "max": float64(90), "duration_secs": 60, "severity": "ERROR"},
				},
			},
			map[string]interface{}{"type": "UMODEL_METRICSET_MULTI_QUERY", "queries": []interface{}{
				map[string]interface{}{"name": "$A", "metric_set": "apm.metric.apm.service", "metric": "request_count"},
			}},
		)
		sameShapeOptions.standaloneRead = true
		sameShapeOptions.standaloneReadPlan = true
		sameShapeOptions.readResponseModifier = func(rule map[string]interface{}) {
			triggers := rule["conditionConfig"].(map[string]interface{})["triggers"].([]interface{})
			triggers[0], triggers[1] = triggers[1], triggers[0]
			triggers[0].(map[string]interface{})["durationSecs"] = json.Number("60")
			triggers[1].(map[string]interface{})["durationSecs"] = json.Number("120")
		}
		var sameShapeState tfprotov5.DynamicValue
		sameShapeOptions.capturedState = &sameShapeState
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, sameShapeOptions); err != nil {
			t.Fatalf("same-shape duration Read failed: %v", err)
		}
		stateValue, err := msgpack.Unmarshal(sameShapeState.MsgPack, stateType)
		if err != nil {
			t.Fatalf("decoding same-shape duration state failed: %v", err)
		}
		condition := stateValue.AsValueMap()["condition_config"].AsValueSlice()[0].AsValueMap()
		triggers := condition["triggers"].AsValueSlice()
		if len(triggers) != 2 {
			t.Fatalf("same-shape duration triggers were not preserved: %#v", triggers)
		}
		for i, expectedDuration := range []int64{120, 60} {
			duration, _ := triggers[i].AsValueMap()["duration_secs"].AsBigFloat().Int64()
			if duration != expectedDuration {
				t.Fatalf("same-shape trigger %d duration = %d, want %d: %#v", i, duration, expectedDuration, triggers[i])
			}
		}
	})
	t.Run("remote WARN canonicalizes without prior state", func(t *testing.T) {
		aliasOptions := options
		aliasOptions.standaloneRead = true
		aliasOptions.standaloneReadPlan = true
		aliasOptions.standaloneReadWithoutPriorState = true
		aliasOptions.readResponseModifier = func(rule map[string]interface{}) {
			triggers := rule["conditionConfig"].(map[string]interface{})["triggers"].([]interface{})
			triggers[1].(map[string]interface{})["severity"] = "WARN"
		}
		var aliasState tfprotov5.DynamicValue
		aliasOptions.capturedState = &aliasState
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, aliasOptions); err != nil {
			t.Fatalf("remote WARN read without prior state failed: %v", err)
		}
		stateValue, err := msgpack.Unmarshal(aliasState.MsgPack, stateType)
		if err != nil {
			t.Fatalf("decoding remote WARN state failed: %v", err)
		}
		condition := stateValue.AsValueMap()["condition_config"].AsValueSlice()[0].AsValueMap()
		triggers := condition["triggers"].AsValueSlice()
		if triggers[1].AsValueMap()["severity"].AsString() != "WARNING" {
			t.Fatalf("remote WARN without prior state was not canonicalized to WARNING: %#v", triggers[1])
		}
	})
	t.Run("SLS generated config accepts inapplicable zero window_secs", func(t *testing.T) {
		generatedOptions := options
		generatedOptions.standaloneRead = true
		generatedOptions.standaloneReadPlan = true
		generatedOptions.standaloneReadWithoutPriorState = true
		generatedOptions.standaloneReadGeneratedConfig = true
		generatedOptions.readResponseModifier = func(rule map[string]interface{}) {
			rule["queryConfig"].(map[string]interface{})["windowSecs"] = 0
		}
		var generatedState tfprotov5.DynamicValue
		generatedOptions.capturedState = &generatedState
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, generatedOptions); err != nil {
			t.Fatalf("SLS generated config with inapplicable zero window_secs failed: %v", err)
		}
	})
	t.Run("duplicate expressions retain their complete time-range identity", func(t *testing.T) {
		duplicateOptions := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{
				"type": "SLS_MULTI_CONDITION",
				"triggers": []interface{}{map[string]interface{}{
					"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR",
				}},
			},
			map[string]interface{}{
				"type": "SLS_MULTI_QUERY",
				"queries": []interface{}{
					map[string]interface{}{"expr": "*", "time_unit": "second", "start": 0, "end": 300},
					map[string]interface{}{"expr": "*", "time_unit": "second", "start": 0, "end": 600},
				},
				"joinings": []interface{}{map[string]interface{}{"type": "NoJoin"}},
			},
			map[string]interface{}{"type": "SLS", "project": "project", "stores": []interface{}{map[string]interface{}{"store": "store", "store_type": "LOG"}}},
		)
		duplicateOptions.standaloneRead = true
		duplicateOptions.standaloneReadPlan = true
		duplicateOptions.readResponseModifier = func(rule map[string]interface{}) {
			queries := rule["queryConfig"].(map[string]interface{})["queries"].([]interface{})
			queries[0], queries[1] = queries[1], queries[0]
		}
		var duplicateState tfprotov5.DynamicValue
		duplicateOptions.capturedState = &duplicateState
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, duplicateOptions); err != nil {
			t.Fatalf("duplicate-expression read and following plan failed: %v", err)
		}
		stateValue, err := msgpack.Unmarshal(duplicateState.MsgPack, stateType)
		if err != nil {
			t.Fatalf("decoding duplicate-expression state failed: %v", err)
		}
		queries := stateValue.AsValueMap()["query_config"].AsValueSlice()[0].AsValueMap()["queries"].AsValueSlice()
		for i, expectedEnd := range []int64{300, 600} {
			query := queries[i].AsValueMap()
			end, _ := query["end"].AsBigFloat().Int64()
			if query["expr"].AsString() != "*" || end != expectedEnd {
				t.Fatalf("query %d lost its time-range identity after reversed Read: %#v", i, query)
			}
		}
	})
	t.Run("omitted zero start retains duplicate-expression identity", func(t *testing.T) {
		duplicateOptions := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{
				"type": "SLS_MULTI_CONDITION",
				"triggers": []interface{}{map[string]interface{}{
					"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR",
				}},
			},
			map[string]interface{}{
				"type": "SLS_MULTI_QUERY",
				"queries": []interface{}{
					map[string]interface{}{"expr": "*", "time_unit": "second", "start": 0, "end": 600},
					map[string]interface{}{"expr": "*", "time_unit": "second", "start": 60, "end": 600},
				},
				"joinings": []interface{}{map[string]interface{}{"type": "NoJoin"}},
			},
			map[string]interface{}{"type": "SLS", "project": "project", "stores": []interface{}{map[string]interface{}{"store": "store", "store_type": "LOG"}}},
		)
		duplicateOptions.standaloneRead = true
		duplicateOptions.standaloneReadPlan = true
		duplicateOptions.readResponseModifier = func(rule map[string]interface{}) {
			queries := rule["queryConfig"].(map[string]interface{})["queries"].([]interface{})
			for _, raw := range queries {
				item := raw.(map[string]interface{})
				if value, ok := item["start"]; ok && fmt.Sprint(value) == "0" {
					delete(item, "start")
				}
			}
			queries[0], queries[1] = queries[1], queries[0]
		}
		var duplicateState tfprotov5.DynamicValue
		duplicateOptions.capturedState = &duplicateState
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, duplicateOptions); err != nil {
			t.Fatalf("omitted-zero duplicate-expression read and following plan failed: %v", err)
		}
		stateValue, err := msgpack.Unmarshal(duplicateState.MsgPack, stateType)
		if err != nil {
			t.Fatalf("decoding omitted-zero duplicate-expression state failed: %v", err)
		}
		queries := stateValue.AsValueMap()["query_config"].AsValueSlice()[0].AsValueMap()["queries"].AsValueSlice()
		for i, expectedStart := range []int64{0, 60} {
			query := queries[i].AsValueMap()
			start, _ := query["start"].AsBigFloat().Int64()
			if query["expr"].AsString() != "*" || start != expectedStart {
				t.Fatalf("query %d lost its zero/nonzero start identity after reversed Read: %#v", i, query)
			}
		}
	})
	t.Run("omitted filter value matches configured empty string", func(t *testing.T) {
		filterOptions := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{
				"type": "APM_SIMPLE_CONDITION", "operator": "GT", "aggregate": "AVG", "threshold": float64(1),
			},
			map[string]interface{}{
				"type": "APM_MULTI_QUERY",
				"filter_list": []interface{}{
					map[string]interface{}{"key": "all", "type": "ALL", "value": ""},
					map[string]interface{}{"key": "service", "type": "EQ", "value": "checkout"},
				},
			},
		)
		var filterState tfprotov5.DynamicValue
		filterOptions.capturedState = &filterState
		filterOptions.readResponseModifier = func(rule map[string]interface{}) {
			rule["queryConfig"].(map[string]interface{})["filterList"] = []interface{}{
				map[string]interface{}{"key": "service", "type": "EQ", "value": "checkout"},
				map[string]interface{}{"key": "all", "type": "ALL"},
			}
		}
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, filterOptions); err != nil {
			t.Fatalf("public omitted-filter-value apply failed: %v", err)
		}
		filterStateValue, err := msgpack.Unmarshal(filterState.MsgPack, stateType)
		if err != nil {
			t.Fatalf("decoding omitted-filter-value state failed: %v", err)
		}
		query := filterStateValue.AsValueMap()["query_config"].AsValueSlice()[0].AsValueMap()
		filters := query["filter_list"].AsValueSlice()
		if len(filters) != 2 || filters[0].AsValueMap()["key"].AsString() != "all" || filters[1].AsValueMap()["key"].AsString() != "service" {
			t.Fatalf("omitted filter value changed semantic order: %#v", filters)
		}
		if filters[0].AsValueMap()["value"].AsString() != "" {
			t.Fatalf("omitted filter value did not retain the configured empty string: %#v", filters[0])
		}
	})
	t.Run("multi triggers with omitted durations preserve configured order", func(t *testing.T) {
		multiOptions := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{
				"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
				"triggers": []interface{}{
					map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "threshold": float64(1), "severity": "ERROR"},
					map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$B", "operator": "GT", "threshold": float64(2), "severity": "WARN"},
				},
			},
			map[string]interface{}{"type": "UMODEL_METRICSET_MULTI_QUERY", "queries": []interface{}{
				map[string]interface{}{"name": "$A", "metric_set": "apm.metric.apm.service", "metric": "request_count"},
				map[string]interface{}{"name": "$B", "metric_set": "apm.metric.apm.service", "metric": "request_count"},
			}},
		)
		var multiState tfprotov5.DynamicValue
		multiOptions.capturedState = &multiState
		multiOptions.readResponseModifier = func(rule map[string]interface{}) {
			triggers := rule["conditionConfig"].(map[string]interface{})["triggers"].([]interface{})
			for _, raw := range triggers {
				delete(raw.(map[string]interface{}), "durationSecs")
			}
			triggers[0], triggers[1] = triggers[1], triggers[0]
		}
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, multiOptions)
		if err != nil {
			t.Fatalf("public omitted-trigger-duration apply failed: %v", err)
		}
		if request["action"] != "CREATE" {
			t.Fatalf("omitted-trigger-duration proof did not reach Create: %#v", request)
		}
		multiStateValue, err := msgpack.Unmarshal(multiState.MsgPack, stateType)
		if err != nil {
			t.Fatalf("decoding omitted-trigger-duration state failed: %v", err)
		}
		condition := multiStateValue.AsValueMap()["condition_config"].AsValueSlice()[0].AsValueMap()
		triggers := condition["triggers"].AsValueSlice()
		if len(triggers) != 2 || triggers[0].AsValueMap()["query_name"].AsString() != "$A" || triggers[1].AsValueMap()["query_name"].AsString() != "$B" {
			t.Fatalf("omitted trigger durations changed configured order: %#v", triggers)
		}
		for i, trigger := range triggers {
			duration, _ := trigger.AsValueMap()["duration_secs"].AsBigFloat().Int64()
			if duration != 0 {
				t.Fatalf("omitted trigger duration was not preserved as the default zero value at %d: %#v", i, trigger)
			}
		}
	})
	t.Run("explicit zero trigger duration remains distinct from omitted and nonzero responses", func(t *testing.T) {
		for _, testCase := range []struct {
			name              string
			responseDuration  interface{}
			expectConfigOrder bool
		}{
			{name: "omitted response", responseDuration: nil, expectConfigOrder: false},
			{name: "explicit zero response", responseDuration: 0, expectConfigOrder: true},
			{name: "nonzero response", responseDuration: 30, expectConfigOrder: false},
		} {
			t.Run(testCase.name, func(t *testing.T) {
				multiOptions := cmsAlertRuleV2PublicNativeOptions(
					map[string]interface{}{
						"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
						"triggers": []interface{}{
							map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "threshold": float64(1), "severity": "ERROR", "duration_secs": 0},
							map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$B", "operator": "GT", "threshold": float64(2), "severity": "WARN", "duration_secs": 0},
						},
					},
					map[string]interface{}{"type": "UMODEL_METRICSET_MULTI_QUERY", "queries": []interface{}{
						map[string]interface{}{"name": "$A", "metric_set": "apm.metric.apm.service", "metric": "request_count"},
						map[string]interface{}{"name": "$B", "metric_set": "apm.metric.apm.service", "metric": "request_count"},
					}},
				)
				var multiState tfprotov5.DynamicValue
				multiOptions.capturedState = &multiState
				multiOptions.readResponseModifier = func(rule map[string]interface{}) {
					triggers := rule["conditionConfig"].(map[string]interface{})["triggers"].([]interface{})
					for _, raw := range triggers {
						item := raw.(map[string]interface{})
						delete(item, "durationSecs")
						if testCase.responseDuration != nil {
							item["durationSecs"] = testCase.responseDuration
						}
					}
					triggers[0], triggers[1] = triggers[1], triggers[0]
				}
				if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, multiOptions); err != nil {
					t.Fatalf("public explicit-zero-trigger-duration apply failed: %v", err)
				}
				multiStateValue, err := msgpack.Unmarshal(multiState.MsgPack, stateType)
				if err != nil {
					t.Fatalf("decoding explicit-zero-trigger-duration state failed: %v", err)
				}
				condition := multiStateValue.AsValueMap()["condition_config"].AsValueSlice()[0].AsValueMap()
				triggers := condition["triggers"].AsValueSlice()
				gotConfigOrder := triggers[0].AsValueMap()["query_name"].AsString() == "$A" && triggers[1].AsValueMap()["query_name"].AsString() == "$B"
				if gotConfigOrder != testCase.expectConfigOrder {
					t.Fatalf("explicit zero duration order = %v, want %v: %#v", gotConfigOrder, testCase.expectConfigOrder, triggers)
				}
			})
		}
	})
	t.Run("standalone read without raw config succeeds", func(t *testing.T) {
		multiOptions := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{
				"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
				"triggers": []interface{}{
					map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "threshold": float64(1), "severity": "ERROR"},
					map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$B", "operator": "GT", "threshold": float64(2), "severity": "WARN"},
				},
			},
			map[string]interface{}{"type": "UMODEL_METRICSET_MULTI_QUERY", "queries": []interface{}{
				map[string]interface{}{"name": "$A", "metric_set": "apm.metric.apm.service", "metric": "request_count"},
				map[string]interface{}{"name": "$B", "metric_set": "apm.metric.apm.service", "metric": "request_count"},
			}},
		)
		multiOptions.standaloneRead = true
		multiOptions.standaloneReadPlan = true
		multiOptions.readResponseModifier = func(rule map[string]interface{}) {
			triggers := rule["conditionConfig"].(map[string]interface{})["triggers"].([]interface{})
			for _, raw := range triggers {
				delete(raw.(map[string]interface{}), "durationSecs")
			}
			triggers[0], triggers[1] = triggers[1], triggers[0]
		}
		var refreshedState tfprotov5.DynamicValue
		multiOptions.capturedState = &refreshedState
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, multiOptions); err != nil {
			t.Fatalf("standalone read without raw config failed: %v", err)
		}
		multiStateValue, err := msgpack.Unmarshal(refreshedState.MsgPack, stateType)
		if err != nil {
			t.Fatalf("decoding standalone-read state failed: %v", err)
		}
		condition := multiStateValue.AsValueMap()["condition_config"].AsValueSlice()[0].AsValueMap()
		triggers := condition["triggers"].AsValueSlice()
		if len(triggers) != 2 || triggers[0].AsValueMap()["query_name"].AsString() != "$A" || triggers[1].AsValueMap()["query_name"].AsString() != "$B" {
			t.Fatalf("standalone read and following plan did not preserve configured order: %#v", triggers)
		}
		if triggers[1].AsValueMap()["severity"].AsString() != "WARNING" {
			t.Fatalf("standalone non-SLS read did not canonicalize WARN to WARNING: %#v", triggers[1])
		}
	})
}

func cmsAlertRuleV2PublicNullObject(objectType cty.Type, values map[string]cty.Value) cty.Value {
	attrs := make(map[string]cty.Value)
	for name, attrType := range objectType.AttributeTypes() {
		attrs[name] = cty.NullVal(attrType)
	}
	for name, value := range values {
		attrs[name] = cmsAlertRuleV2PublicNormalizeValue(value, objectType.AttributeTypes()[name])
	}
	return cty.ObjectVal(attrs)
}

func cmsAlertRuleV2PublicNormalizeValue(value cty.Value, targetType cty.Type) cty.Value {
	if !value.IsKnown() || value.IsNull() {
		return value
	}
	if targetType.IsObjectType() {
		return cmsAlertRuleV2PublicNullObject(targetType, value.AsValueMap())
	}
	if targetType.IsListType() && value.Type().IsTupleType() {
		elementType := targetType.ElementType()
		values := value.AsValueSlice()
		if len(values) == 0 {
			return cty.ListValEmpty(elementType)
		}
		normalized := make([]cty.Value, 0, len(values))
		for _, item := range values {
			normalized = append(normalized, cmsAlertRuleV2PublicNormalizeValue(item, elementType))
		}
		return cty.ListVal(normalized)
	}
	if targetType.IsSetType() && value.Type().IsTupleType() {
		elementType := targetType.ElementType()
		values := value.AsValueSlice()
		if len(values) == 0 {
			return cty.SetValEmpty(elementType)
		}
		normalized := make([]cty.Value, 0, len(values))
		for _, item := range values {
			normalized = append(normalized, cmsAlertRuleV2PublicNormalizeValue(item, elementType))
		}
		return cty.SetVal(normalized)
	}
	if targetType.IsMapType() {
		elementType := targetType.ElementType()
		normalized := make(map[string]cty.Value)
		for key, item := range value.AsValueMap() {
			normalized[key] = cmsAlertRuleV2PublicNormalizeValue(item, elementType)
		}
		if len(normalized) == 0 {
			return cty.MapValEmpty(elementType)
		}
		return cty.MapVal(normalized)
	}
	return value
}

func cmsAlertRuleV2PublicDynamicValue(t *testing.T, value cty.Value, valueType cty.Type) *tfprotov5.DynamicValue {
	t.Helper()
	converted, err := convert.Convert(value, valueType)
	if err != nil {
		t.Fatalf("converting public configuration failed: %v", err)
	}
	encoded, err := msgpack.Marshal(converted, valueType)
	if err != nil {
		t.Fatalf("encoding public configuration failed: %v", err)
	}
	return &tfprotov5.DynamicValue{MsgPack: encoded}
}

func cmsAlertRuleV2PublicNativeValue(value interface{}) cty.Value {
	switch typed := value.(type) {
	case nil:
		return cty.NullVal(cty.DynamicPseudoType)
	case string:
		return cty.StringVal(typed)
	case bool:
		return cty.BoolVal(typed)
	case int:
		return cty.NumberIntVal(int64(typed))
	case int64:
		return cty.NumberIntVal(typed)
	case float64:
		return cty.NumberFloatVal(typed)
	case map[string]interface{}:
		values := make(map[string]cty.Value, len(typed))
		for key, item := range typed {
			values[key] = cmsAlertRuleV2PublicNativeValue(item)
		}
		return cty.ObjectVal(values)
	case []interface{}:
		values := make([]cty.Value, 0, len(typed))
		for _, item := range typed {
			values = append(values, cmsAlertRuleV2PublicNativeValue(item))
		}
		return cty.TupleVal(values)
	case []map[string]interface{}:
		values := make([]cty.Value, 0, len(typed))
		for _, item := range typed {
			values = append(values, cmsAlertRuleV2PublicNativeValue(item))
		}
		return cty.TupleVal(values)
	case []string:
		values := make([]cty.Value, 0, len(typed))
		for _, item := range typed {
			values = append(values, cty.StringVal(item))
		}
		return cty.TupleVal(values)
	default:
		panic(fmt.Sprintf("unsupported native test value %T", value))
	}
}

func cmsAlertRuleV2PublicNativeMap(values map[string]interface{}) map[string]cty.Value {
	converted := make(map[string]cty.Value, len(values))
	for key, value := range values {
		converted[key] = cmsAlertRuleV2PublicNativeValue(value)
	}
	return converted
}

func cmsAlertRuleV2PublicNativeOptions(condition, query map[string]interface{}, datasource ...map[string]interface{}) cmsAlertRuleV2PublicApplyOptions {
	provider := sdkv2.Provider()
	topType := provider.ResourcesMap["alicloud_cms_alert_rule_v2"].CoreConfigSchema().ImpliedType()
	options := cmsAlertRuleV2PublicApplyOptions{
		conditionValues: cmsAlertRuleV2PublicNativeMap(condition),
		queryValues:     cmsAlertRuleV2PublicNativeMap(query),
	}
	if len(datasource) > 0 {
		datasourceType := topType.AttributeTypes()["datasource_config"].ElementType()
		options.additionalTopValues = map[string]cty.Value{
			"datasource_config": cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(datasourceType, cmsAlertRuleV2PublicNativeMap(datasource[0]))}),
		}
	}
	return options
}

func cmsAlertRuleV2PublicValidateNative(t *testing.T, kind string, config map[string]interface{}) error {
	t.Helper()
	condition := map[string]interface{}{"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60}
	query := map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"}
	var datasource []map[string]interface{}
	if kind == "datasource" {
		datasource = []map[string]interface{}{config}
	} else if kind == "query" {
		query = config
		if config["type"] == "SLS_MULTI_QUERY" {
			datasource = []map[string]interface{}{{
				"type": "SLS", "project": "alert-project",
				"stores": []interface{}{map[string]interface{}{"store": "alert-store", "store_type": "LOG"}},
			}}
		}
	} else {
		condition = config
	}
	_, err := cmsAlertRuleV2PublicApplyWithOptions(t, cmsAlertRuleV2PublicNativeOptions(condition, query, datasource...))
	return err
}

type cmsAlertRuleV2PublicApplyOptions struct {
	conditionValues                         map[string]cty.Value
	queryValues                             map[string]cty.Value
	resolvedConditionValues                 map[string]cty.Value
	resolvedQueryValues                     map[string]cty.Value
	createConditionValues                   map[string]cty.Value
	createQueryValues                       map[string]cty.Value
	additionalTopValues                     map[string]cty.Value
	resolvedAdditionalTopValues             map[string]cty.Value
	createAdditionalTopValues               map[string]cty.Value
	applyResolvedConfig                     bool
	update                                  bool
	proveUpdate                             bool
	returnAfterProvenUpdate                 bool
	validateBeforeApply                     bool
	proveUpdateConfigFromRaw                bool
	proveUpdateOnlyRcaClear                 bool
	proveUpdateContentTemplate              bool
	expectedWriteActions                    []string
	finalPlan                               bool
	importBeforeFinalPlan                   bool
	readResponseModifier                    func(map[string]interface{})
	storedRuleModifier                      func(map[string]interface{})
	standaloneRead                          bool
	standaloneReadPlan                      bool
	standaloneReadWithoutPriorState         bool
	standaloneReadGeneratedConfig           bool
	standaloneReadGeneratedConfigOmitWindow bool
	standaloneReadPlanOmittedTopValues      []string
	standaloneReadPlanCapture               *tfprotov5.PlanResourceChangeResponse
	skipStandaloneReadPlanEmptyCheck        bool
	planOmittedTopValues                    []string
	writeErrorMessages                      []string
	writeErrorCode                          string
	writeErrorStatus                        int
	updateWriteErrorMessages                []string
	updateWriteErrorCode                    string
	updateWriteErrorStatus                  int
	persistentWriteError                    string
	persistentWriteErrorCode                string
	persistentWriteErrorStatus              int
	writeAttempts                           *int
	storedRuleCount                         *int
	capturedWriteRequests                   *[]map[string]interface{}
	capturedWriteQueries                    *[]map[string]string
	capturedStoredRules                     *[]map[string]interface{}
	capturedCreatedState                    *tfprotov5.DynamicValue
	capturedState                           *tfprotov5.DynamicValue
	capturedPlan                            *tfprotov5.PlanResourceChangeResponse
	destroyAfterApply                       bool
}

func cmsAlertRuleV2PublicApplyResult(t *testing.T, conditionValues, queryValues map[string]cty.Value, resolvedConditionValues map[string]cty.Value, additionalTopValues ...map[string]cty.Value) (map[string]interface{}, error) {
	t.Helper()
	options := cmsAlertRuleV2PublicApplyOptions{
		conditionValues:         conditionValues,
		queryValues:             queryValues,
		resolvedConditionValues: resolvedConditionValues,
		applyResolvedConfig:     resolvedConditionValues != nil,
	}
	for _, values := range additionalTopValues {
		if options.additionalTopValues == nil {
			options.additionalTopValues = make(map[string]cty.Value)
		}
		for name, value := range values {
			options.additionalTopValues[name] = value
		}
	}
	return cmsAlertRuleV2PublicApplyWithOptions(t, options)
}

func cmsAlertRuleV2PublicApplyWithOptions(t *testing.T, options cmsAlertRuleV2PublicApplyOptions) (map[string]interface{}, error) {
	t.Helper()
	provider := sdkv2.Provider()
	schemaResource := provider.ResourcesMap["alicloud_cms_alert_rule_v2"]
	topType := schemaResource.CoreConfigSchema().ImpliedType()
	conditionType := topType.AttributeTypes()["condition_config"].ElementType()
	queryType := topType.AttributeTypes()["query_config"].ElementType()
	queryValues := make(map[string]cty.Value, len(options.queryValues)+1)
	for name, value := range options.queryValues {
		queryValues[name] = value
	}
	if _, ok := queryValues["type"]; !ok {
		queryValues["type"] = cty.StringVal("PROMETHEUS_SINGLE_QUERY")
	}
	rawValues := map[string]cty.Value{
		"display_name":     cty.StringVal("wire-test"),
		"condition_config": cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(conditionType, options.conditionValues)}),
		"query_config":     cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(queryType, queryValues)}),
	}
	for name, value := range options.additionalTopValues {
		rawValues[name] = value
	}
	raw := cmsAlertRuleV2PublicNullObject(topType, rawValues)
	configValues := rawValues
	if len(options.planOmittedTopValues) > 0 {
		configValues = make(map[string]cty.Value, len(rawValues))
		for name, value := range rawValues {
			configValues[name] = value
		}
		for _, name := range options.planOmittedTopValues {
			configValues[name] = cty.NullVal(topType.AttributeTypes()[name])
		}
	}
	config := cmsAlertRuleV2PublicDynamicValue(t, cmsAlertRuleV2PublicNullObject(topType, configValues), topType)
	priorState := cmsAlertRuleV2PublicDynamicValue(t, cty.NullVal(topType), topType)
	hasResolvedConfig := options.resolvedConditionValues != nil || options.resolvedQueryValues != nil || options.resolvedAdditionalTopValues != nil
	resolvedRaw := cty.NilVal
	createRaw := cty.NilVal
	if hasResolvedConfig {
		resolvedRawValues := make(map[string]cty.Value, len(rawValues))
		for name, value := range rawValues {
			resolvedRawValues[name] = value
		}
		if options.resolvedConditionValues != nil {
			resolvedRawValues["condition_config"] = cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(conditionType, options.resolvedConditionValues)})
		}
		if options.resolvedQueryValues != nil {
			resolvedRawValues["query_config"] = cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(queryType, options.resolvedQueryValues)})
		}
		for name, value := range options.resolvedAdditionalTopValues {
			resolvedRawValues[name] = value
		}
		resolvedRaw = cmsAlertRuleV2PublicNullObject(topType, resolvedRawValues)
		if options.update {
			createRawValues := make(map[string]cty.Value, len(resolvedRawValues))
			for name, value := range resolvedRawValues {
				createRawValues[name] = value
			}
			if options.createConditionValues != nil {
				createRawValues["condition_config"] = cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(conditionType, options.createConditionValues)})
			}
			if options.createQueryValues != nil {
				createRawValues["query_config"] = cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(queryType, options.createQueryValues)})
			}
			for name, value := range options.createAdditionalTopValues {
				createRawValues[name] = value
			}
			createRaw = cmsAlertRuleV2PublicNullObject(topType, createRawValues)
		}
	}
	if options.update && !hasResolvedConfig {
		createRaw = raw
	}

	var createRequest map[string]interface{}
	var writeActions []string
	storedRules := make([]map[string]interface{}, 0, 1)
	cloneRule := func(rule map[string]interface{}) map[string]interface{} {
		encodedRule, err := json.Marshal(rule)
		if err != nil {
			t.Error(err)
		}
		clonedRule := make(map[string]interface{})
		if err := json.Unmarshal(encodedRule, &clonedRule); err != nil {
			t.Error(err)
		}
		return clonedRule
	}
	defer func() {
		if options.capturedStoredRules != nil {
			captured := make([]map[string]interface{}, len(storedRules))
			for index, rule := range storedRules {
				captured[index] = cloneRule(rule)
			}
			*options.capturedStoredRules = captured
		}
	}()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/manageAlertRules":
			request := make(map[string]interface{})
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Error(err)
			}
			createRequest = request
			if options.capturedWriteRequests != nil {
				*options.capturedWriteRequests = append(*options.capturedWriteRequests, cloneRule(request))
			}
			if options.capturedWriteQueries != nil {
				queryValues := make(map[string]string)
				for key := range r.URL.Query() {
					queryValues[key] = r.URL.Query().Get(key)
				}
				*options.capturedWriteQueries = append(*options.capturedWriteQueries, queryValues)
			}
			action, _ := createRequest["action"].(string)
			updateAction := action == "UPDATE" || action == "PATCH"
			writeActions = append(writeActions, action)
			if options.writeAttempts != nil {
				*options.writeAttempts = len(writeActions)
			}
			message := options.persistentWriteError
			if message == "" && updateAction && len(options.updateWriteErrorMessages) > 0 {
				message = options.updateWriteErrorMessages[0]
				options.updateWriteErrorMessages = options.updateWriteErrorMessages[1:]
			} else if message == "" && len(options.writeErrorMessages) > 0 {
				message = options.writeErrorMessages[0]
				options.writeErrorMessages = options.writeErrorMessages[1:]
			}
			if action == "CREATE" && message == "" {
				rule := cloneRule(request)
				rule["uuid"] = fmt.Sprintf("test-rule-id-%d", len(storedRules)+1)
				if len(storedRules) == 0 {
					rule["uuid"] = "test-rule-id"
				}
				if callSource := r.URL.Query().Get("callSource"); callSource != "" {
					rule["managedBy"] = callSource
				}
				if options.storedRuleModifier != nil {
					options.storedRuleModifier(rule)
				}
				storedRules = append(storedRules, rule)
				if options.storedRuleCount != nil {
					*options.storedRuleCount = len(storedRules)
				}
			}
			if message != "" {
				code := "ParameterInvalid"
				if options.persistentWriteErrorCode != "" {
					code = options.persistentWriteErrorCode
				} else if updateAction && options.updateWriteErrorCode != "" {
					code = options.updateWriteErrorCode
				} else if action == "CREATE" && options.writeErrorCode != "" {
					code = options.writeErrorCode
				}
				status := options.persistentWriteErrorStatus
				if status == 0 && updateAction {
					status = options.updateWriteErrorStatus
				}
				if status == 0 && action == "CREATE" {
					status = options.writeErrorStatus
				}
				if status == 0 {
					status = http.StatusBadRequest
				}
				w.WriteHeader(status)
				if err := json.NewEncoder(w).Encode(map[string]interface{}{
					"Code": code, "Message": message, "RequestId": "test",
				}); err != nil {
					t.Error(err)
				}
				return
			}
			if updateAction {
				for index, rule := range storedRules {
					if fmt.Sprint(rule["uuid"]) == fmt.Sprint(request["uuid"]) {
						updatedRule := cloneRule(request)
						if action == "PATCH" {
							updatedRule = cloneRule(rule)
							for key, value := range request {
								updatedRule[key] = value
							}
						}
						updatedRule["uuid"] = rule["uuid"]
						if managedBy, ok := rule["managedBy"]; ok {
							updatedRule["managedBy"] = managedBy
						}
						storedRules[index] = updatedRule
					}
				}
			}
			uuid := fmt.Sprint(request["uuid"])
			if action == "CREATE" && len(storedRules) > 0 {
				uuid = fmt.Sprint(storedRules[len(storedRules)-1]["uuid"])
			}
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"data": map[string]interface{}{"alertRule": map[string]interface{}{"uuid": uuid}},
			}); err != nil {
				t.Error(err)
			}
		case "/queryAlertRules":
			request := make(map[string]interface{})
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Error(err)
			}
			filter, _ := request["filter"].(map[string]interface{})
			uuidFilter, _ := filter["uuid"].(map[string]interface{})
			displayNameFilter, _ := filter["displayName"].(map[string]interface{})
			rules := make([]interface{}, 0)
			for _, storedRule := range storedRules {
				if expected, ok := uuidFilter["eq"]; ok && fmt.Sprint(storedRule["uuid"]) != fmt.Sprint(expected) {
					continue
				}
				if expected, ok := displayNameFilter["contains"]; ok && !strings.Contains(fmt.Sprint(storedRule["displayName"]), fmt.Sprint(expected)) {
					continue
				}
				if expected, ok := request["workspace"]; ok && fmt.Sprint(storedRule["workspace"]) != fmt.Sprint(expected) {
					continue
				}
				rule := cloneRule(storedRule)
				if options.readResponseModifier != nil {
					options.readResponseModifier(rule)
				}
				rules = append(rules, rule)
			}
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"data": map[string]interface{}{"alertRules": rules},
			}); err != nil {
				t.Error(err)
			}
		default:
			http.Error(w, "unexpected path", http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	var endpoints, signVersion sync.Map
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	client, err := client.NewClient(&tfconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: &endpoints, SignVersion: &signVersion, SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("cms", endpoint)

	provider.SetMeta(client)
	providerServer := schema.NewGRPCProviderServer(provider)
	if options.validateBeforeApply {
		validated, err := providerServer.ValidateResourceTypeConfig(context.Background(), &tfprotov5.ValidateResourceTypeConfigRequest{
			TypeName: "alicloud_cms_alert_rule_v2",
			Config:   config,
		})
		if err != nil {
			return nil, fmt.Errorf("validate through the public entry failed: %v", err)
		}
		for _, item := range validated.Diagnostics {
			if item.Severity == tfprotov5.DiagnosticSeverityError {
				return nil, fmt.Errorf("validate through the public entry failed: %s: %s", item.Summary, item.Detail)
			}
		}
	}
	if options.update {
		createConfig := cmsAlertRuleV2PublicDynamicValue(t, createRaw, topType)
		createPlan, err := providerServer.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
			TypeName:         "alicloud_cms_alert_rule_v2",
			PriorState:       priorState,
			ProposedNewState: createConfig,
			Config:           createConfig,
		})
		if err != nil {
			return nil, fmt.Errorf("create plan through the public entry failed: %v", err)
		}
		for _, item := range createPlan.Diagnostics {
			if item.Severity == tfprotov5.DiagnosticSeverityError {
				return nil, fmt.Errorf("create plan through the public entry failed: %s: %s", item.Summary, item.Detail)
			}
		}
		created, err := providerServer.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
			TypeName:        "alicloud_cms_alert_rule_v2",
			PriorState:      priorState,
			PlannedState:    createPlan.PlannedState,
			Config:          createConfig,
			PlannedPrivate:  createPlan.PlannedPrivate,
			PlannedIdentity: createPlan.PlannedIdentity,
		})
		if err != nil {
			return nil, fmt.Errorf("create apply through the public entry failed: %v", err)
		}
		for _, item := range created.Diagnostics {
			if item.Severity == tfprotov5.DiagnosticSeverityError {
				return nil, fmt.Errorf("create apply through the public entry failed: %s: %s", item.Summary, item.Detail)
			}
		}
		if created.NewState == nil {
			return nil, fmt.Errorf("create apply through the public entry returned no new state")
		}
		priorState = created.NewState
		if options.capturedCreatedState != nil {
			*options.capturedCreatedState = *created.NewState
		}
		if options.capturedState != nil {
			*options.capturedState = *created.NewState
		}
		if options.proveUpdate {
			updateSource := createRaw
			if options.proveUpdateConfigFromRaw {
				updateSource = raw
			}
			updateRawValues := updateSource.AsValueMap()
			if options.proveUpdateContentTemplate {
				updateRawValues["content_template"] = cty.StringVal("wire-test-content-updated")
			} else if !options.proveUpdateOnlyRcaClear {
				updateRawValues["display_name"] = cty.StringVal("wire-test-updated")
			}
			updateConfig := cmsAlertRuleV2PublicDynamicValue(t, cmsAlertRuleV2PublicNullObject(topType, updateRawValues), topType)
			updatePlan, err := providerServer.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
				TypeName:         "alicloud_cms_alert_rule_v2",
				PriorState:       priorState,
				ProposedNewState: updateConfig,
				Config:           updateConfig,
			})
			if err != nil {
				return nil, fmt.Errorf("valid update plan through the public entry failed: %v", err)
			}
			for _, item := range updatePlan.Diagnostics {
				if item.Severity == tfprotov5.DiagnosticSeverityError {
					return nil, fmt.Errorf("valid update plan through the public entry failed: %s: %s", item.Summary, item.Detail)
				}
			}
			updated, err := providerServer.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
				TypeName:        "alicloud_cms_alert_rule_v2",
				PriorState:      priorState,
				PlannedState:    updatePlan.PlannedState,
				Config:          updateConfig,
				PlannedPrivate:  updatePlan.PlannedPrivate,
				PlannedIdentity: updatePlan.PlannedIdentity,
			})
			if err != nil {
				return nil, fmt.Errorf("valid update apply through the public entry failed: %v", err)
			}
			for _, item := range updated.Diagnostics {
				if item.Severity == tfprotov5.DiagnosticSeverityError {
					return nil, fmt.Errorf("valid update apply through the public entry failed: %s: %s", item.Summary, item.Detail)
				}
			}
			if updated.NewState == nil {
				return nil, fmt.Errorf("valid update apply through the public entry returned no new state")
			}
			expectedWriteActions := []string{"CREATE", "UPDATE"}
			if options.expectedWriteActions != nil {
				expectedWriteActions = options.expectedWriteActions
			}
			if !reflect.DeepEqual(writeActions, expectedWriteActions) {
				return nil, fmt.Errorf("valid update used lifecycle actions %v, want %v", writeActions, expectedWriteActions)
			}
			priorState = updated.NewState
			if options.capturedState != nil {
				*options.capturedState = *updated.NewState
			}
		}
	}
	if options.returnAfterProvenUpdate {
		return createRequest, nil
	}
	if options.importBeforeFinalPlan {
		if priorState == nil {
			return nil, fmt.Errorf("import before final plan requires prior state")
		}
		stateValue, err := msgpack.Unmarshal(priorState.MsgPack, topType)
		if err != nil {
			return nil, fmt.Errorf("decoding state for import before final plan failed: %v", err)
		}
		importValues := make(map[string]cty.Value, len(topType.AttributeTypes()))
		for name, attributeType := range topType.AttributeTypes() {
			importValues[name] = cty.NullVal(attributeType)
		}
		importValues["id"] = stateValue.GetAttr("id")
		imported, err := providerServer.ReadResource(context.Background(), &tfprotov5.ReadResourceRequest{
			TypeName:     "alicloud_cms_alert_rule_v2",
			CurrentState: cmsAlertRuleV2PublicDynamicValue(t, cty.ObjectVal(importValues), topType),
		})
		if err != nil {
			return nil, fmt.Errorf("import read before final plan failed: %v", err)
		}
		for _, item := range imported.Diagnostics {
			if item.Severity == tfprotov5.DiagnosticSeverityError {
				return nil, fmt.Errorf("import read before final plan failed: %s: %s", item.Summary, item.Detail)
			}
		}
		if imported.NewState == nil {
			return nil, fmt.Errorf("import read before final plan returned no state")
		}
		priorState = imported.NewState
	}
	plan, err := providerServer.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_cms_alert_rule_v2",
		PriorState:       priorState,
		ProposedNewState: config,
		Config:           config,
	})
	if err != nil {
		return nil, fmt.Errorf("plan through the public entry failed: %v", err)
	}
	for _, item := range plan.Diagnostics {
		if item.Severity == tfprotov5.DiagnosticSeverityError {
			return nil, fmt.Errorf("plan through the public entry failed: %s: %s", item.Summary, item.Detail)
		}
	}
	if options.capturedPlan != nil {
		*options.capturedPlan = *plan
	}
	applyConfig := config
	plannedState := plan.PlannedState
	resolvedConfig := config
	if hasResolvedConfig {
		resolvedConfig = cmsAlertRuleV2PublicDynamicValue(t, resolvedRaw, topType)
		plannedState = resolvedConfig
		if options.applyResolvedConfig {
			applyConfig = resolvedConfig
		}
	}
	if options.finalPlan && hasResolvedConfig {
		finalPlan, err := providerServer.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
			TypeName:         "alicloud_cms_alert_rule_v2",
			PriorState:       priorState,
			ProposedNewState: resolvedConfig,
			Config:           resolvedConfig,
		})
		if err != nil {
			return nil, fmt.Errorf("final plan through the public entry failed: %v", err)
		}
		for _, item := range finalPlan.Diagnostics {
			if item.Severity == tfprotov5.DiagnosticSeverityError {
				return nil, fmt.Errorf("final plan through the public entry failed: %s: %s", item.Summary, item.Detail)
			}
		}
		plan = finalPlan
		plannedState = finalPlan.PlannedState
	}
	applied, err := providerServer.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:        "alicloud_cms_alert_rule_v2",
		PriorState:      priorState,
		PlannedState:    plannedState,
		Config:          applyConfig,
		PlannedPrivate:  plan.PlannedPrivate,
		PlannedIdentity: plan.PlannedIdentity,
	})
	if err != nil {
		return nil, fmt.Errorf("apply through the public entry failed: %v", err)
	}
	for _, item := range applied.Diagnostics {
		if item.Severity == tfprotov5.DiagnosticSeverityError {
			return nil, fmt.Errorf("apply through the public entry failed: %s: %s", item.Summary, item.Detail)
		}
	}
	if options.standaloneRead && applied.NewState != nil {
		currentState := applied.NewState
		if options.standaloneReadWithoutPriorState {
			stateValue, err := msgpack.Unmarshal(applied.NewState.MsgPack, topType)
			if err != nil {
				return nil, fmt.Errorf("decode state for standalone read without prior state failed: %v", err)
			}
			importValues := make(map[string]cty.Value, len(topType.AttributeTypes()))
			for name, attributeType := range topType.AttributeTypes() {
				importValues[name] = cty.NullVal(attributeType)
			}
			importValues["id"] = stateValue.GetAttr("id")
			importState := cmsAlertRuleV2PublicDynamicValue(t, cty.ObjectVal(importValues), topType)
			currentState = importState
		}
		refreshed, err := providerServer.ReadResource(context.Background(), &tfprotov5.ReadResourceRequest{
			TypeName:     "alicloud_cms_alert_rule_v2",
			CurrentState: currentState,
		})
		if err != nil {
			return nil, fmt.Errorf("standalone read through the public entry failed: %v", err)
		}
		for _, item := range refreshed.Diagnostics {
			if item.Severity == tfprotov5.DiagnosticSeverityError {
				return nil, fmt.Errorf("standalone read through the public entry failed: %s: %s", item.Summary, item.Detail)
			}
		}
		if refreshed.NewState == nil {
			return nil, fmt.Errorf("standalone read through the public entry returned no new state")
		}
		if options.standaloneReadPlan {
			followingConfig := config
			if options.standaloneReadGeneratedConfig {
				stateValue, err := msgpack.Unmarshal(refreshed.NewState.MsgPack, topType)
				if err != nil {
					return nil, fmt.Errorf("decode refreshed state for generated config failed: %v", err)
				}
				queryValue := stateValue.GetAttr("query_config").Index(cty.NumberIntVal(0))
				generatedQueryValues := make(map[string]cty.Value)
				for name := range queryType.AttributeTypes() {
					generatedQueryValues[name] = queryValue.GetAttr(name)
				}
				generatedQueryValues["enable_data_complete_check"] = cty.False
				if options.standaloneReadGeneratedConfigOmitWindow {
					generatedQueryValues["window_secs"] = cty.NullVal(queryType.AttributeTypes()["window_secs"])
				}
				generatedValues := make(map[string]cty.Value)
				for name := range topType.AttributeTypes() {
					generatedValues[name] = stateValue.GetAttr(name)
				}
				generatedValues["query_config"] = cty.ListVal([]cty.Value{cty.ObjectVal(generatedQueryValues)})
				followingConfig = cmsAlertRuleV2PublicDynamicValue(t, cty.ObjectVal(generatedValues), topType)
			}
			if len(options.standaloneReadPlanOmittedTopValues) > 0 {
				omittedValues := make(map[string]cty.Value, len(rawValues))
				for name, value := range rawValues {
					omittedValues[name] = value
				}
				for _, name := range options.standaloneReadPlanOmittedTopValues {
					omittedValues[name] = cty.NullVal(topType.AttributeTypes()[name])
				}
				followingConfig = cmsAlertRuleV2PublicDynamicValue(t, cmsAlertRuleV2PublicNullObject(topType, omittedValues), topType)
			}
			followingPlan, err := providerServer.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
				TypeName:         "alicloud_cms_alert_rule_v2",
				PriorState:       refreshed.NewState,
				ProposedNewState: followingConfig,
				Config:           followingConfig,
			})
			if err != nil {
				return nil, fmt.Errorf("plan after standalone read failed: %v", err)
			}
			for _, item := range followingPlan.Diagnostics {
				if item.Severity == tfprotov5.DiagnosticSeverityError {
					return nil, fmt.Errorf("plan after standalone read failed: %s: %s", item.Summary, item.Detail)
				}
			}
			if options.standaloneReadPlanCapture != nil {
				*options.standaloneReadPlanCapture = *followingPlan
			}
			if !options.skipStandaloneReadPlanEmptyCheck {
				if len(followingPlan.RequiresReplace) != 0 {
					return nil, fmt.Errorf("plan after standalone read requires replacement: %v", followingPlan.RequiresReplace)
				}
				if followingPlan.PlannedState == nil || !bytes.Equal(followingPlan.PlannedState.MsgPack, refreshed.NewState.MsgPack) {
					return nil, fmt.Errorf("plan after standalone read is not empty")
				}
			}
		}
		if options.capturedState != nil {
			*options.capturedState = *refreshed.NewState
		}
	}
	if !options.standaloneRead && options.capturedState != nil && applied.NewState != nil {
		*options.capturedState = *applied.NewState
	}
	if options.destroyAfterApply && applied.NewState != nil {
		destroyState := cmsAlertRuleV2PublicDynamicValue(t, cty.NullVal(topType), topType)
		destroyed, err := providerServer.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
			TypeName:     "alicloud_cms_alert_rule_v2",
			PriorState:   applied.NewState,
			PlannedState: destroyState,
			Config:       destroyState,
		})
		if err != nil {
			return nil, fmt.Errorf("destroy apply through the public entry failed: %v", err)
		}
		for _, item := range destroyed.Diagnostics {
			if item.Severity == tfprotov5.DiagnosticSeverityError {
				return nil, fmt.Errorf("destroy apply through the public entry failed: %s: %s", item.Summary, item.Detail)
			}
		}
		if destroyed.NewState == nil {
			return nil, fmt.Errorf("destroy apply through the public entry returned no new state")
		}
	}
	if createRequest == nil {
		return nil, fmt.Errorf("create request was not captured")
	}
	return createRequest, nil
}

func cmsAlertRuleV2PublicApply(t *testing.T, conditionValues, queryValues map[string]cty.Value, additionalTopValues ...map[string]cty.Value) map[string]interface{} {
	t.Helper()
	request, err := cmsAlertRuleV2PublicApplyResult(t, conditionValues, queryValues, nil, additionalTopValues...)
	if err != nil {
		t.Fatal(err)
	}
	return request
}

func TestUnitCmsAlertRuleV2PublicCreateWireValues(t *testing.T) {
	tests := []struct {
		name            string
		conditionValues map[string]cty.Value
		queryValues     map[string]cty.Value
		wantQuery       map[string]interface{}
		wantCondition   map[string]interface{}
		absentQuery     []string
		absentCondition []string
	}{
		{
			name: "omitted values stay absent",
			conditionValues: map[string]cty.Value{
				"type": cty.StringVal("APM_SIMPLE_CONDITION"), "operator": cty.StringVal("GT"), "aggregate": cty.StringVal("AVG"),
				"threshold": cty.NumberIntVal(1), "no_data_policy": cty.StringVal("APPEND_VALUE"),
			},
			queryValues:     map[string]cty.Value{},
			absentQuery:     []string{"enableDataCompleteCheck", "offsetSecs"},
			absentCondition: []string{"noDataAppendValue"},
		},
		{
			name: "explicit zero and false are serialized",
			conditionValues: map[string]cty.Value{
				"type": cty.StringVal("APM_SIMPLE_CONDITION"), "operator": cty.StringVal("GT"), "aggregate": cty.StringVal("AVG"),
				"threshold": cty.NumberIntVal(0), "no_data_policy": cty.StringVal("APPEND_VALUE"), "no_data_append_value": cty.NumberIntVal(0),
			},
			queryValues: map[string]cty.Value{
				"enable_data_complete_check": cty.False,
			},
			wantQuery:     map[string]interface{}{"enableDataCompleteCheck": false},
			absentQuery:   []string{"offsetSecs"},
			wantCondition: map[string]interface{}{"threshold": float64(0), "noDataAppendValue": float64(0)},
		},
		{
			name: "nonzero and true are serialized",
			conditionValues: map[string]cty.Value{
				"type": cty.StringVal("APM_SIMPLE_CONDITION"), "operator": cty.StringVal("GT"), "aggregate": cty.StringVal("AVG"),
				"threshold": cty.NumberFloatVal(2.5), "no_data_policy": cty.StringVal("APPEND_VALUE"), "no_data_append_value": cty.NumberFloatVal(3.5),
			},
			queryValues: map[string]cty.Value{
				"enable_data_complete_check": cty.True,
			},
			wantQuery:     map[string]interface{}{"enableDataCompleteCheck": true},
			absentQuery:   []string{"offsetSecs"},
			wantCondition: map[string]interface{}{"threshold": 2.5, "noDataAppendValue": 3.5},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := cmsAlertRuleV2PublicApply(t, tt.conditionValues, tt.queryValues)
			query := request["queryConfig"].(map[string]interface{})
			condition := request["conditionConfig"].(map[string]interface{})
			for key, want := range tt.wantQuery {
				if got := query[key]; !reflect.DeepEqual(got, want) {
					t.Fatalf("queryConfig.%s = %#v, want %#v", key, got, want)
				}
			}
			for key, want := range tt.wantCondition {
				if got := condition[key]; !reflect.DeepEqual(got, want) {
					t.Fatalf("conditionConfig.%s = %#v, want %#v", key, got, want)
				}
			}
			for _, key := range tt.absentQuery {
				if value, ok := query[key]; ok {
					t.Fatalf("queryConfig.%s must be absent, got %#v", key, value)
				}
			}
			for _, key := range tt.absentCondition {
				if value, ok := condition[key]; ok {
					t.Fatalf("conditionConfig.%s must be absent, got %#v", key, value)
				}
			}
		})
	}
	t.Run("unknown nested values defer validation", func(t *testing.T) {
		schemaResource := sdkv2.Provider().ResourcesMap["alicloud_cms_alert_rule_v2"]
		topType := schemaResource.CoreConfigSchema().ImpliedType()
		conditionType := topType.AttributeTypes()["condition_config"].ElementType()
		queryType := topType.AttributeTypes()["query_config"].ElementType()
		raw := cmsAlertRuleV2PublicNullObject(topType, map[string]cty.Value{
			"display_name": cty.StringVal("unknown-test"),
			"condition_config": cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(conditionType, map[string]cty.Value{
				"type": cty.StringVal("PROMETHEUS_SIMPLE_CONDITION"), "severity": cty.UnknownVal(cty.String), "duration_secs": cty.NumberIntVal(60),
			})}),
			"query_config": cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(queryType, map[string]cty.Value{
				"type": cty.StringVal("PROMETHEUS_SINGLE_QUERY"),
			})}),
		})
		config := cmsAlertRuleV2PublicDynamicValue(t, raw, topType)
		nullState := cmsAlertRuleV2PublicDynamicValue(t, cty.NullVal(topType), topType)
		provider := &schema.Provider{ResourcesMap: map[string]*schema.Resource{
			"alicloud_cms_alert_rule_v2": schemaResource,
		}}
		plan, err := schema.NewGRPCProviderServer(provider).PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
			TypeName: "alicloud_cms_alert_rule_v2", PriorState: nullState, ProposedNewState: config, Config: config,
		})
		if err != nil {
			t.Fatalf("plan with an unknown nested value failed: %v", err)
		}
		for _, item := range plan.Diagnostics {
			if item.Severity == tfprotov5.DiagnosticSeverityError {
				t.Fatalf("plan with an unknown nested value failed: %s: %s", item.Summary, item.Detail)
			}
		}
	})
	umodel := func(values map[string]cty.Value) map[string]cty.Value {
		result := map[string]cty.Value{
			"type": cty.StringVal("UMODEL_METRICSET_CONDITION"), "operator": cty.StringVal("GT"), "severity": cty.StringVal("CRITICAL"),
			"duration_secs": cty.NumberIntVal(60), "threshold": cty.NumberIntVal(1),
		}
		for key, value := range values {
			result[key] = value
		}
		return result
	}
	prometheus := func(values map[string]cty.Value) map[string]cty.Value {
		result := map[string]cty.Value{
			"type": cty.StringVal("PROMETHEUS_SIMPLE_CONDITION"), "severity": cty.StringVal("CRITICAL"), "duration_secs": cty.NumberIntVal(60),
		}
		for key, value := range values {
			result[key] = value
		}
		return result
	}
	validationTests := []struct {
		name       string
		planned    map[string]cty.Value
		resolved   map[string]cty.Value
		wantErr    string
		wantPrefix string
	}{
		{
			name: "known forbidden policy rejects plan with unrelated unknown severity",
			planned: umodel(map[string]cty.Value{
				"no_data_policy": cty.StringVal("NO_DATA_TO_ALERT"), "severity": cty.UnknownVal(cty.String),
			}),
			wantErr: "no_data_policy is not supported", wantPrefix: "plan through the public entry failed",
		},
		{
			name: "known explicit zero reserved duration rejects plan with unrelated unknown severity",
			planned: umodel(map[string]cty.Value{
				"no_data_duration_secs": cty.NumberIntVal(0), "severity": cty.UnknownVal(cty.String),
			}),
			wantErr: "reserved", wantPrefix: "plan through the public entry failed",
		},
		{
			name: "known explicit zero Prometheus threshold rejects plan with unrelated unknown severity",
			planned: prometheus(map[string]cty.Value{
				"threshold": cty.NumberIntVal(0), "severity": cty.UnknownVal(cty.String),
			}),
			wantErr: "condition_config.threshold is not supported", wantPrefix: "plan through the public entry failed",
		},
		{
			name:     "unknown UModel policy resolves to forbidden value at apply",
			planned:  umodel(map[string]cty.Value{"no_data_policy": cty.UnknownVal(cty.String)}),
			resolved: umodel(map[string]cty.Value{"no_data_policy": cty.StringVal("NO_DATA_TO_ALERT")}),
			wantErr:  "no_data_policy is not supported", wantPrefix: "apply through the public entry failed",
		},
		{
			name:     "unknown UModel severity resolves to forbidden value at apply",
			planned:  umodel(map[string]cty.Value{"no_data_alert_severity": cty.UnknownVal(cty.String)}),
			resolved: umodel(map[string]cty.Value{"no_data_alert_severity": cty.StringVal("WARNING")}),
			wantErr:  "no_data_alert_severity is only supported for Prometheus", wantPrefix: "apply through the public entry failed",
		},
		{
			name:     "unknown reserved duration resolves to explicit zero at apply",
			planned:  umodel(map[string]cty.Value{"no_data_duration_secs": cty.UnknownVal(cty.Number)}),
			resolved: umodel(map[string]cty.Value{"no_data_duration_secs": cty.NumberIntVal(0)}),
			wantErr:  "reserved", wantPrefix: "apply through the public entry failed",
		},
		{
			name:     "unknown Prometheus operator resolves at apply",
			planned:  prometheus(map[string]cty.Value{"operator": cty.UnknownVal(cty.String)}),
			resolved: prometheus(map[string]cty.Value{"operator": cty.StringVal("GT")}),
			wantErr:  "condition_config.operator is not supported", wantPrefix: "apply through the public entry failed",
		},
		{
			name:     "unknown Prometheus threshold resolves to nonzero at apply",
			planned:  prometheus(map[string]cty.Value{"threshold": cty.UnknownVal(cty.Number)}),
			resolved: prometheus(map[string]cty.Value{"threshold": cty.NumberIntVal(1)}),
			wantErr:  "condition_config.threshold is not supported", wantPrefix: "apply through the public entry failed",
		},
		{
			name:     "unknown Prometheus threshold resolves to explicit zero at apply",
			planned:  prometheus(map[string]cty.Value{"threshold": cty.UnknownVal(cty.Number)}),
			resolved: prometheus(map[string]cty.Value{"threshold": cty.NumberIntVal(0)}),
			wantErr:  "condition_config.threshold is not supported", wantPrefix: "apply through the public entry failed",
		},
	}
	for _, tt := range validationTests {
		t.Run(tt.name, func(t *testing.T) {
			request, err := cmsAlertRuleV2PublicApplyResult(t, tt.planned, map[string]cty.Value{}, tt.resolved)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) || !strings.HasPrefix(err.Error(), tt.wantPrefix) {
				t.Fatalf("expected %s containing %q, got request=%#v err=%v", tt.wantPrefix, tt.wantErr, request, err)
			}
			if request != nil {
				t.Fatalf("invalid configuration reached the create request: %#v", request)
			}
		})
	}

	topType := sdkv2.Provider().ResourcesMap["alicloud_cms_alert_rule_v2"].CoreConfigSchema().ImpliedType()
	conditionType := topType.AttributeTypes()["condition_config"].ElementType()
	queryType := topType.AttributeTypes()["query_config"].ElementType()
	slsQueryType := queryType.AttributeTypes()["queries"].ElementType()
	joiningType := queryType.AttributeTypes()["joinings"].ElementType()
	joiningConditionType := joiningType.AttributeTypes()["conditions"].ElementType()
	slsQueryValues := func(lhs, firstExpr cty.Value) map[string]cty.Value {
		firstQuery := cmsAlertRuleV2PublicNullObject(slsQueryType, map[string]cty.Value{
			"expr": firstExpr, "window": cty.NumberIntVal(60),
		})
		secondQuery := cmsAlertRuleV2PublicNullObject(slsQueryType, map[string]cty.Value{
			"expr": cty.StringVal("* | select count(*)"), "window": cty.NumberIntVal(60),
		})
		joiningCondition := cmsAlertRuleV2PublicNullObject(joiningConditionType, map[string]cty.Value{
			"lhs_field": lhs, "rhs_field": cty.StringVal("$1.service"), "operator": cty.StringVal("=="),
		})
		joining := cmsAlertRuleV2PublicNullObject(joiningType, map[string]cty.Value{
			"type": cty.StringVal("InnerJoin"), "conditions": cty.ListVal([]cty.Value{joiningCondition}),
		})
		return map[string]cty.Value{
			"type": cty.StringVal("SLS_MULTI_QUERY"), "queries": cty.ListVal([]cty.Value{firstQuery, secondQuery}),
			"joinings": cty.ListVal([]cty.Value{joining}),
		}
	}
	datasourceType := topType.AttributeTypes()["datasource_config"].ElementType()
	storeType := datasourceType.AttributeTypes()["stores"].ElementType()
	slsDatasource := func(project, store cty.Value) cty.Value {
		storeValue := cmsAlertRuleV2PublicNullObject(storeType, map[string]cty.Value{
			"store": store, "store_type": cty.StringVal("LOG"),
		})
		return cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(datasourceType, map[string]cty.Value{
			"type": cty.StringVal("SLS"), "project": project, "stores": cty.ListVal([]cty.Value{storeValue}),
		})})
	}
	assertPublicError := func(t *testing.T, options cmsAlertRuleV2PublicApplyOptions, prefix, wantErr string) {
		t.Helper()
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err == nil || !strings.Contains(err.Error(), wantErr) || !strings.HasPrefix(err.Error(), prefix) {
			t.Fatalf("expected %s containing %q, got request=%#v err=%v", prefix, wantErr, request, err)
		}
		if request != nil {
			t.Fatalf("invalid configuration reached the write request: %#v", request)
		}
	}
	t.Run("known dynamic baseline explicit zero rejects plan with unrelated unknown severity", func(t *testing.T) {
		assertPublicError(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues: umodel(map[string]cty.Value{
				"operator": cty.StringVal("OUT_OF_BAND"), "sensitivity": cty.StringVal("MEDIUM"),
				"threshold": cty.NumberIntVal(0), "severity": cty.UnknownVal(cty.String),
			}),
		}, "plan through the public entry failed", "dynamic baseline")
	})
	t.Run("known omitted UModel dynamic baseline sensitivity plans and applies", func(t *testing.T) {
		request, err := cmsAlertRuleV2PublicApplyResult(t,
			umodel(map[string]cty.Value{
				"operator": cty.StringVal("OUT_OF_BAND"), "threshold": cty.NullVal(cty.Number), "severity": cty.UnknownVal(cty.String),
			}), nil,
			umodel(map[string]cty.Value{
				"operator": cty.StringVal("OUT_OF_BAND"), "threshold": cty.NullVal(cty.Number), "severity": cty.StringVal("ERROR"),
			}))
		if err != nil || request["action"] != "CREATE" {
			t.Fatalf("omitted UModel sensitivity was rejected: request=%#v err=%v", request, err)
		}
		if _, ok := request["conditionConfig"].(map[string]interface{})["sensitivity"]; ok {
			t.Fatalf("omitted UModel sensitivity was serialized: %#v", request)
		}
	})
	t.Run("composite dynamic baseline forbidden fields reject plan with unrelated unknown severity", func(t *testing.T) {
		schemaResource := sdkv2.Provider().ResourcesMap["alicloud_cms_alert_rule_v2"]
		topType := schemaResource.CoreConfigSchema().ImpliedType()
		conditionType := topType.AttributeTypes()["condition_config"].ElementType()
		queryType := topType.AttributeTypes()["query_config"].ElementType()
		multiQueryType := queryType.AttributeTypes()["queries"].ElementType()
		triggerType := conditionType.AttributeTypes()["triggers"].ElementType()
		childType := triggerType.AttributeTypes()["conditions"].ElementType()
		condition := func(operator, field string, fieldValue, severity cty.Value) map[string]cty.Value {
			childValues := map[string]cty.Value{
				"query_name": cty.StringVal("$A"), "operator": cty.StringVal(operator),
			}
			childValues[field] = fieldValue
			child := cmsAlertRuleV2PublicNullObject(childType, childValues)
			trigger := cmsAlertRuleV2PublicNullObject(triggerType, map[string]cty.Value{
				"expression_type": cty.StringVal("COMPOSITE"), "logic_operator": cty.StringVal("AND"), "severity": severity,
				"conditions": cty.ListVal([]cty.Value{child}),
			})
			return map[string]cty.Value{
				"type": cty.StringVal("UMODEL_METRICSET_MULTI_CONDITION"), "duration_secs": cty.NumberIntVal(60),
				"triggers": cty.ListVal([]cty.Value{trigger}),
			}
		}
		newOptions := func() cmsAlertRuleV2PublicApplyOptions {
			return cmsAlertRuleV2PublicNativeOptions(nil, map[string]interface{}{
				"type": "UMODEL_METRICSET_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"name": "$A", "metric_set": "apm.metric.apm.service", "metric": "request_count"}},
			})
		}
		planCondition := func(values map[string]cty.Value) error {
			query := cmsAlertRuleV2PublicNullObject(multiQueryType, map[string]cty.Value{
				"name": cty.StringVal("$A"), "metric_set": cty.StringVal("apm.metric.apm.service"), "metric": cty.StringVal("request_count"),
			})
			queryBlock := cmsAlertRuleV2PublicNullObject(queryType, map[string]cty.Value{
				"type": cty.StringVal("UMODEL_METRICSET_MULTI_QUERY"), "queries": cty.ListVal([]cty.Value{query}),
			})
			conditionBlock := cmsAlertRuleV2PublicNullObject(conditionType, values)
			raw := cmsAlertRuleV2PublicNullObject(topType, map[string]cty.Value{
				"display_name":     cty.StringVal("baseline-plan"),
				"query_config":     cty.ListVal([]cty.Value{queryBlock}),
				"condition_config": cty.ListVal([]cty.Value{conditionBlock}),
			})
			config := cmsAlertRuleV2PublicDynamicValue(t, raw, topType)
			nullState := cmsAlertRuleV2PublicDynamicValue(t, cty.NullVal(topType), topType)
			provider := &schema.Provider{ResourcesMap: map[string]*schema.Resource{"alicloud_cms_alert_rule_v2": schemaResource}}
			plan, err := schema.NewGRPCProviderServer(provider).PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
				TypeName: "alicloud_cms_alert_rule_v2", PriorState: nullState, ProposedNewState: config, Config: config,
			})
			if err != nil {
				return err
			}
			for _, item := range plan.Diagnostics {
				if item.Severity == tfprotov5.DiagnosticSeverityError {
					return fmt.Errorf("%s: %s", item.Summary, item.Detail)
				}
			}
			return nil
		}
		for _, operator := range []string{"ABOVE_UPPER", "BELOW_LOWER", "OUT_OF_BAND"} {
			for _, field := range []string{"threshold", "min", "max"} {
				for _, value := range []struct {
					name  string
					value cty.Value
				}{{"zero", cty.NumberIntVal(0)}, {"nonzero", cty.NumberIntVal(1)}} {
					t.Run(operator+" "+field+" "+value.name, func(t *testing.T) {
						options := newOptions()
						options.conditionValues = condition(operator, field, value.value, cty.UnknownVal(cty.String))
						assertPublicError(t, options, "plan through the public entry failed", fmt.Sprintf("conditions.0.%s is not supported for dynamic baseline operator %s", field, operator))
					})
				}
				for _, value := range []struct {
					name  string
					value cty.Value
				}{{"null", cty.NullVal(cty.Number)}, {"unknown", cty.UnknownVal(cty.Number)}} {
					t.Run(operator+" "+field+" "+value.name+" remains valid", func(t *testing.T) {
						if err := planCondition(condition(operator, field, value.value, cty.UnknownVal(cty.String))); err != nil {
							t.Fatalf("optional %s %s was rejected during plan: %v", field, value.name, err)
						}
					})
				}
			}
		}
	})
	t.Run("Prometheus multi rejects dynamic baseline regardless of sensitivity", func(t *testing.T) {
		for _, operator := range []string{"ABOVE_UPPER", "BELOW_LOWER", "OUT_OF_BAND"} {
			for _, sensitivity := range []string{"", "MEDIUM"} {
				t.Run(operator+" sensitivity "+sensitivity, func(t *testing.T) {
					child := map[string]interface{}{"query_name": "$A", "operator": operator}
					if sensitivity != "" {
						child["sensitivity"] = sensitivity
					}
					options := cmsAlertRuleV2PublicNativeOptions(map[string]interface{}{
						"type": "PROMETHEUS_MULTI_CONDITION",
						"triggers": []interface{}{map[string]interface{}{
							"expression_type": "COMPOSITE", "logic_operator": "AND", "severity": "ERROR", "duration_secs": 60,
							"conditions": []interface{}{child},
						}},
					}, map[string]interface{}{
						"type": "PROMETHEUS_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"name": "$A", "expr": "up"}},
					})
					assertPublicError(t, options, "plan through the public entry failed", fmt.Sprintf("operator=%s is not supported for PROMETHEUS_MULTI_CONDITION", operator))
				})
			}
		}
	})
	t.Run("known invalid positional joining rejects plan with unrelated unknown query expr", func(t *testing.T) {
		assertPublicError(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues: prometheus(nil),
			queryValues:     slsQueryValues(cty.StringVal("$1.wrong"), cty.UnknownVal(cty.String)),
		}, "plan through the public entry failed", "lhs_field must use $0.<field>")
	})
	t.Run("known empty SLS project rejects plan with unrelated unknown store", func(t *testing.T) {
		assertPublicError(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues: prometheus(nil),
			additionalTopValues: map[string]cty.Value{
				"datasource_config": slsDatasource(cty.StringVal(""), cty.UnknownVal(cty.String)),
			},
		}, "plan through the public entry failed", "datasource_config.project is required")
	})
	t.Run("known unsupported data complete check rejects plan", func(t *testing.T) {
		for _, value := range []bool{false, true} {
			assertPublicError(t, cmsAlertRuleV2PublicApplyOptions{
				conditionValues: prometheus(nil),
				queryValues: map[string]cty.Value{
					"type": cty.StringVal("UMODEL_METRICSET_QUERY"), "window_secs": cty.NumberIntVal(60), "aggregate": cty.StringVal("AVG"),
					"enable_data_complete_check": cty.BoolVal(value),
				},
			}, "plan through the public entry failed", "enable_data_complete_check is only supported for PROMETHEUS_SINGLE_QUERY")
		}
	})
	t.Run("known omitted Prometheus triggers reject plan with unrelated unknown policy", func(t *testing.T) {
		assertPublicError(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues: map[string]cty.Value{
				"type": cty.StringVal("UMODEL_METRICSET_MULTI_CONDITION"), "duration_secs": cty.NumberIntVal(60),
				"no_data_policy": cty.UnknownVal(cty.String),
			},
		}, "plan through the public entry failed", "condition_config.triggers must contain")
	})
	t.Run("known omitted SLS queries reject plan with unrelated unknown joinings", func(t *testing.T) {
		assertPublicError(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues: prometheus(nil),
			queryValues: map[string]cty.Value{
				"type": cty.StringVal("SLS_MULTI_QUERY"), "joinings": cty.UnknownVal(queryType.AttributeTypes()["joinings"]),
			},
		}, "plan through the public entry failed", "query_config.queries must contain")
	})
	t.Run("known omitted SLS stores reject plan with unrelated unknown region", func(t *testing.T) {
		assertPublicError(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues: prometheus(nil),
			additionalTopValues: map[string]cty.Value{
				"datasource_config": cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(datasourceType, map[string]cty.Value{
					"type": cty.StringVal("SLS"), "project": cty.StringVal("alert-project"), "region_id": cty.UnknownVal(cty.String),
				})}),
			},
		}, "plan through the public entry failed", "datasource_config.stores must contain")
	})
	t.Run("known omitted APM compare list rejects plan with unrelated unknown policy", func(t *testing.T) {
		assertPublicError(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues: map[string]cty.Value{
				"type": cty.StringVal("APM_COMPOSITE_CONDITION"), "relation": cty.StringVal("AND"), "severity": cty.StringVal("CRITICAL"),
				"no_data_policy": cty.UnknownVal(cty.String),
			},
		}, "plan through the public entry failed", "condition_config.compare_list must contain")
	})
	t.Run("known omitted cloud escalation block rejects plan with unrelated unknown policy", func(t *testing.T) {
		assertPublicError(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues: map[string]cty.Value{
				"type": cty.StringVal("CLOUD_MONITORING_CONDITION"), "escalation_type": cty.StringVal("SIMPLE"),
				"no_data_policy": cty.UnknownVal(cty.String),
			},
		}, "plan through the public entry failed", "condition_config.simple_escalation is required")
	})
	t.Run("explicit empty cloud escalation type rejects plan", func(t *testing.T) {
		assertPublicError(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues: map[string]cty.Value{
				"type": cty.StringVal("CLOUD_MONITORING_CONDITION"), "escalation_type": cty.StringVal(""),
			},
		}, "plan through the public entry failed", "escalation_type")
	})
	t.Run("known omitted nested escalations reject plan with unrelated unknown policy", func(t *testing.T) {
		escalationType := conditionType.AttributeTypes()["simple_escalation"].ElementType()
		escalation := cmsAlertRuleV2PublicNullObject(escalationType, map[string]cty.Value{
			"metric_name": cty.StringVal("CPUUtilization"), "period": cty.NumberIntVal(60),
		})
		assertPublicError(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues: map[string]cty.Value{
				"type": cty.StringVal("CLOUD_MONITORING_CONDITION"), "escalation_type": cty.StringVal("SIMPLE"),
				"simple_escalation": cty.ListVal([]cty.Value{escalation}), "no_data_policy": cty.UnknownVal(cty.String),
			},
		}, "plan through the public entry failed", "simple_escalation.0.escalations must contain")
	})
	t.Run("resolved positional joining rejects final plan", func(t *testing.T) {
		assertPublicError(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues:     prometheus(nil),
			queryValues:         slsQueryValues(cty.UnknownVal(cty.String), cty.StringVal("* | select count(*)")),
			resolvedQueryValues: slsQueryValues(cty.StringVal("$1.wrong"), cty.StringVal("* | select count(*)")),
			finalPlan:           true,
		}, "final plan through the public entry failed", "lhs_field must use $0.<field>")
	})
	t.Run("resolved SLS datasource rejects final plan", func(t *testing.T) {
		assertPublicError(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues: prometheus(nil),
			additionalTopValues: map[string]cty.Value{
				"datasource_config": slsDatasource(cty.UnknownVal(cty.String), cty.StringVal("alert-store")),
			},
			resolvedAdditionalTopValues: map[string]cty.Value{
				"datasource_config": slsDatasource(cty.StringVal(""), cty.StringVal("alert-store")),
			},
			finalPlan: true,
		}, "final plan through the public entry failed", "datasource_config.project is required")
	})
	t.Run("resolved UModel no data policy rejects public update", func(t *testing.T) {
		assertPublicError(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues: umodel(map[string]cty.Value{
				"no_data_policy": cty.UnknownVal(cty.String),
			}),
			resolvedConditionValues: umodel(map[string]cty.Value{
				"no_data_policy": cty.StringVal("NO_DATA_TO_ALERT"),
			}),
			createConditionValues: umodel(nil),
			applyResolvedConfig:   true,
			update:                true,
			proveUpdate:           true,
		}, "apply through the public entry failed", "no_data_policy is not supported")
	})
	t.Run("resolved dynamic baseline rejects public replacement validation", func(t *testing.T) {
		assertPublicError(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues: umodel(map[string]cty.Value{
				"operator": cty.StringVal("OUT_OF_BAND"), "sensitivity": cty.StringVal("MEDIUM"), "threshold": cty.UnknownVal(cty.Number),
			}),
			resolvedConditionValues: umodel(map[string]cty.Value{
				"operator": cty.StringVal("OUT_OF_BAND"), "sensitivity": cty.StringVal("MEDIUM"), "threshold": cty.NumberIntVal(0),
			}),
			createConditionValues: umodel(map[string]cty.Value{
				"operator": cty.StringVal("OUT_OF_BAND"), "sensitivity": cty.StringVal("MEDIUM"), "threshold": cty.NullVal(cty.Number),
			}),
			applyResolvedConfig: true,
			update:              true,
			proveUpdate:         true,
		}, "apply through the public entry failed", "dynamic baseline")
	})
	t.Run("resolved positional joining rejects public replacement validation", func(t *testing.T) {
		assertPublicError(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues:     prometheus(nil),
			queryValues:         slsQueryValues(cty.UnknownVal(cty.String), cty.StringVal("* | select count(*)")),
			resolvedQueryValues: slsQueryValues(cty.StringVal("$1.wrong"), cty.StringVal("* | select count(*)")),
			createQueryValues:   slsQueryValues(cty.StringVal("$0.service"), cty.StringVal("* | select count(*)")),
			applyResolvedConfig: true,
			update:              true,
		}, "apply through the public entry failed", "lhs_field must use $0.<field>")
	})
	t.Run("resolved SLS datasource rejects public replacement validation", func(t *testing.T) {
		assertPublicError(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues: prometheus(nil),
			additionalTopValues: map[string]cty.Value{
				"datasource_config": slsDatasource(cty.UnknownVal(cty.String), cty.StringVal("alert-store")),
			},
			resolvedAdditionalTopValues: map[string]cty.Value{
				"datasource_config": slsDatasource(cty.StringVal(""), cty.StringVal("alert-store")),
			},
			createAdditionalTopValues: map[string]cty.Value{
				"datasource_config": slsDatasource(cty.StringVal("alert-project"), cty.StringVal("alert-store")),
			},
			update:      true,
			proveUpdate: true,
			finalPlan:   true,
		}, "final plan through the public entry failed", "datasource_config.project is required")
	})
	t.Run("unchanged legacy UModel null query values do not write again", func(t *testing.T) {
		validQuery := map[string]cty.Value{
			"type": cty.StringVal("UMODEL_METRICSET_QUERY"), "window_secs": cty.NumberIntVal(60), "aggregate": cty.StringVal("AVG"),
		}
		writeAttempts := 0
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues:       umodel(nil),
			queryValues:           map[string]cty.Value{"type": cty.StringVal("UMODEL_METRICSET_QUERY")},
			resolvedQueryValues:   validQuery,
			createConditionValues: umodel(nil),
			createQueryValues:     validQuery,
			update:                true,
			writeAttempts:         &writeAttempts,
		})
		if err != nil {
			t.Fatalf("unchanged legacy UModel configuration failed: %v", err)
		}
		if request == nil || writeAttempts != 1 {
			t.Fatalf("unchanged legacy UModel configuration used %d writes, want only CREATE", writeAttempts)
		}
	})
	t.Run("unchanged legacy UModel log-set null window does not write again", func(t *testing.T) {
		validQuery := map[string]cty.Value{
			"type": cty.StringVal("UMODEL_LOGSET_QUERY"), "log_set": cty.StringVal("logset"), "expr": cty.StringVal("*"), "window_secs": cty.NumberIntVal(60),
		}
		writeAttempts := 0
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues:       umodel(nil),
			queryValues:           map[string]cty.Value{"type": cty.StringVal("UMODEL_LOGSET_QUERY")},
			resolvedQueryValues:   validQuery,
			createConditionValues: umodel(nil),
			createQueryValues:     validQuery,
			update:                true,
			writeAttempts:         &writeAttempts,
		})
		if err != nil {
			t.Fatalf("unchanged legacy UModel log-set configuration failed: %v", err)
		}
		if request == nil || writeAttempts != 1 {
			t.Fatalf("unchanged legacy UModel log-set configuration used %d writes, want only CREATE", writeAttempts)
		}
	})
	t.Run("unchanged legacy cloud null escalation values do not write again", func(t *testing.T) {
		escalationType := conditionType.AttributeTypes()["simple_escalation"].ElementType()
		escalationEntryType := escalationType.AttributeTypes()["escalations"].ElementType()
		escalationEntry := cmsAlertRuleV2PublicNullObject(escalationEntryType, map[string]cty.Value{
			"comparison_operator": cty.StringVal(">"), "statistics": cty.StringVal("Average"), "threshold": cty.StringVal("90"),
			"times": cty.NumberIntVal(1), "severity": cty.StringVal("CRITICAL"),
		})
		validCondition := map[string]cty.Value{
			"type": cty.StringVal("CLOUD_MONITORING_CONDITION"), "escalation_type": cty.StringVal("SIMPLE"),
			"simple_escalation": cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(escalationType, map[string]cty.Value{
				"metric_name": cty.StringVal("CPUUtilization"), "period": cty.NumberIntVal(60),
				"escalations": cty.ListVal([]cty.Value{escalationEntry}),
			})}),
		}
		writeAttempts := 0
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues:         map[string]cty.Value{"type": cty.StringVal("CLOUD_MONITORING_CONDITION")},
			resolvedConditionValues: validCondition,
			createConditionValues:   validCondition,
			update:                  true,
			writeAttempts:           &writeAttempts,
		})
		if err != nil {
			t.Fatalf("unchanged legacy cloud configuration failed: %v", err)
		}
		if request == nil || writeAttempts != 1 {
			t.Fatalf("unchanged legacy cloud configuration used %d writes, want only CREATE", writeAttempts)
		}
	})
	t.Run("new cloud rule requires configured escalation", func(t *testing.T) {
		assertPublicError(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues: map[string]cty.Value{"type": cty.StringVal("CLOUD_MONITORING_CONDITION")},
		}, "apply through the public entry failed", "condition_config.escalation_type is required")
	})
	for _, refreshed := range []struct {
		name      string
		value     string
		composite bool
	}{
		{name: "simple", value: "SIMPLE"},
		{name: "composite", value: "COMPOSITE", composite: true},
		{name: "express", value: "EXPRESS"},
		{name: "prometheus", value: "PROMETHEUS"},
		{name: "missing"},
	} {
		t.Run("refreshed "+refreshed.name+" cloud escalation permits unrelated update", func(t *testing.T) {
			escalationType := conditionType.AttributeTypes()["simple_escalation"].ElementType()
			escalationEntryType := escalationType.AttributeTypes()["escalations"].ElementType()
			escalationEntry := cmsAlertRuleV2PublicNullObject(escalationEntryType, map[string]cty.Value{
				"comparison_operator": cty.StringVal(">"), "statistics": cty.StringVal("Average"), "threshold": cty.StringVal("90"),
				"times": cty.NumberIntVal(1), "severity": cty.StringVal("CRITICAL"),
			})
			validCondition := map[string]cty.Value{
				"type": cty.StringVal("CLOUD_MONITORING_CONDITION"), "escalation_type": cty.StringVal("SIMPLE"),
				"simple_escalation": cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(escalationType, map[string]cty.Value{
					"metric_name": cty.StringVal("CPUUtilization"), "period": cty.NumberIntVal(60),
					"escalations": cty.ListVal([]cty.Value{escalationEntry}),
				})}),
			}
			legacyCondition := map[string]cty.Value{"type": cty.StringVal("CLOUD_MONITORING_CONDITION")}
			readOnly := refreshed.value == "EXPRESS" || refreshed.value == "PROMETHEUS"
			expectedWriteActions := []string{"CREATE", "UPDATE"}
			if readOnly {
				expectedWriteActions = []string{"CREATE", "PATCH"}
			}
			escalationModifier := func(rule map[string]interface{}) {
				condition := rule["conditionConfig"].(map[string]interface{})
				if refreshed.value == "" {
					delete(condition, "escalationType")
				} else {
					condition["escalationType"] = refreshed.value
				}
				if refreshed.composite {
					delete(condition, "simpleEscalation")
					condition["compositeEscalation"] = map[string]interface{}{
						"relation": "AND", "severity": "CRITICAL", "times": 1,
						"escalations": []interface{}{map[string]interface{}{
							"comparisonOperator": ">", "metricName": "CPUUtilization", "statistics": "Average", "threshold": "90", "period": 60,
						}},
					}
				}
			}
			var storedRules []map[string]interface{}
			request, err := cmsAlertRuleV2PublicApplyWithOptions(t, cmsAlertRuleV2PublicApplyOptions{
				conditionValues:          legacyCondition,
				resolvedConditionValues:  legacyCondition,
				createConditionValues:    validCondition,
				update:                   true,
				proveUpdate:              true,
				proveUpdateConfigFromRaw: true,
				expectedWriteActions:     expectedWriteActions,
				storedRuleModifier:       escalationModifier,
				readResponseModifier:     escalationModifier,
				capturedStoredRules:      &storedRules,
			})
			if err != nil {
				t.Fatalf("refreshed read-only escalation blocked an unrelated update: %v", err)
			}
			if request["action"] != expectedWriteActions[1] {
				t.Fatalf("lifecycle action = %#v, want %s", request["action"], expectedWriteActions[1])
			}
			if readOnly {
				if condition, present := request["conditionConfig"]; present {
					t.Fatalf("read-only escalation condition was unexpectedly written: %#v", condition)
				}
			} else {
				condition := request["conditionConfig"].(map[string]interface{})
				preserveSimple := refreshed.value == "SIMPLE" || refreshed.value == ""
				preserveComposite := refreshed.value == "COMPOSITE"
				for _, key := range []string{"escalationType", "simpleEscalation", "compositeEscalation"} {
					value, present := condition[key]
					expected := (key == "simpleEscalation" && preserveSimple) || (key == "compositeEscalation" && preserveComposite) || (key == "escalationType" && (preserveSimple || preserveComposite))
					if expected != present {
						t.Fatalf("unexpected preservation for %s: present=%t want=%t value=%#v condition=%#v", key, present, expected, value, condition)
					}
				}
			}
			if len(storedRules) != 1 {
				t.Fatalf("stored rule count = %d, want 1", len(storedRules))
			}
			storedCondition := storedRules[0]["conditionConfig"].(map[string]interface{})
			if readOnly && (storedCondition["escalationType"] != refreshed.value || storedCondition["simpleEscalation"] == nil) {
				t.Fatalf("unrelated PATCH changed the read-only escalation config: %#v", storedCondition)
			}
		})
	}
	simpleType := conditionType.AttributeTypes()["simple_escalation"].ElementType()
	simpleEntryType := simpleType.AttributeTypes()["escalations"].ElementType()
	simpleEntry := cmsAlertRuleV2PublicNullObject(simpleEntryType, map[string]cty.Value{
		"comparison_operator": cty.StringVal(">"), "statistics": cty.StringVal("Average"), "threshold": cty.StringVal("95"),
		"times": cty.NumberIntVal(2), "severity": cty.StringVal("ERROR"),
	})
	simpleBlock := cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(simpleType, map[string]cty.Value{
		"metric_name": cty.StringVal("CPUUtilization"), "period": cty.NumberIntVal(60),
		"escalations": cty.ListVal([]cty.Value{simpleEntry}),
	})})
	compositeType := conditionType.AttributeTypes()["composite_escalation"].ElementType()
	compositeEntryType := compositeType.AttributeTypes()["escalations"].ElementType()
	compositeEntry := cmsAlertRuleV2PublicNullObject(compositeEntryType, map[string]cty.Value{
		"metric_name": cty.StringVal("CPUUtilization"), "comparison_operator": cty.StringVal(">"),
		"statistics": cty.StringVal("Average"), "threshold": cty.StringVal("95"), "period": cty.NumberIntVal(60),
	})
	compositeBlock := cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(compositeType, map[string]cty.Value{
		"relation": cty.StringVal("AND"), "severity": cty.StringVal("ERROR"), "times": cty.NumberIntVal(2),
		"escalations": cty.ListVal([]cty.Value{compositeEntry}),
	})})
	for _, transition := range []struct {
		name          string
		initialType   string
		refreshedType string
		explicitType  bool
		targetType    string
		initialKey    string
		targetKey     string
		initialBlock  cty.Value
		targetBlock   cty.Value
	}{
		{
			name:        "configured simple block without raw escalation type updates in place",
			initialType: "SIMPLE", targetType: "SIMPLE", initialKey: "simple_escalation", targetKey: "simple_escalation",
			initialBlock: simpleBlock, targetBlock: simpleBlock,
		},
		{
			name:        "simple to composite ignores refreshed simple type",
			initialType: "SIMPLE", targetType: "COMPOSITE", initialKey: "simple_escalation", targetKey: "composite_escalation",
			initialBlock: simpleBlock, targetBlock: compositeBlock,
		},
		{
			name:        "composite to simple ignores refreshed composite type",
			initialType: "COMPOSITE", targetType: "SIMPLE", initialKey: "composite_escalation", targetKey: "simple_escalation",
			initialBlock: compositeBlock, targetBlock: simpleBlock,
		},
		{
			name: "refreshed express to inferred simple", initialType: "SIMPLE", refreshedType: "EXPRESS",
			targetType: "SIMPLE", initialKey: "simple_escalation", targetKey: "simple_escalation", initialBlock: simpleBlock, targetBlock: simpleBlock,
		},
		{
			name: "refreshed express to inferred composite", initialType: "SIMPLE", refreshedType: "EXPRESS",
			targetType: "COMPOSITE", initialKey: "simple_escalation", targetKey: "composite_escalation", initialBlock: simpleBlock, targetBlock: compositeBlock,
		},
		{
			name: "refreshed prometheus to inferred simple", initialType: "COMPOSITE", refreshedType: "PROMETHEUS",
			targetType: "SIMPLE", initialKey: "composite_escalation", targetKey: "simple_escalation", initialBlock: compositeBlock, targetBlock: simpleBlock,
		},
		{
			name: "refreshed prometheus to inferred composite", initialType: "COMPOSITE", refreshedType: "PROMETHEUS",
			targetType: "COMPOSITE", initialKey: "composite_escalation", targetKey: "composite_escalation", initialBlock: compositeBlock, targetBlock: compositeBlock,
		},
		{
			name: "refreshed express to explicit simple", initialType: "SIMPLE", refreshedType: "EXPRESS", explicitType: true,
			targetType: "SIMPLE", initialKey: "simple_escalation", targetKey: "simple_escalation", initialBlock: simpleBlock, targetBlock: simpleBlock,
		},
		{
			name: "refreshed express to explicit composite", initialType: "SIMPLE", refreshedType: "EXPRESS", explicitType: true,
			targetType: "COMPOSITE", initialKey: "simple_escalation", targetKey: "composite_escalation", initialBlock: simpleBlock, targetBlock: compositeBlock,
		},
		{
			name: "refreshed prometheus to explicit simple", initialType: "COMPOSITE", refreshedType: "PROMETHEUS", explicitType: true,
			targetType: "SIMPLE", initialKey: "composite_escalation", targetKey: "simple_escalation", initialBlock: compositeBlock, targetBlock: simpleBlock,
		},
		{
			name: "refreshed prometheus to explicit composite", initialType: "COMPOSITE", refreshedType: "PROMETHEUS", explicitType: true,
			targetType: "COMPOSITE", initialKey: "composite_escalation", targetKey: "composite_escalation", initialBlock: compositeBlock, targetBlock: compositeBlock,
		},
	} {
		t.Run(transition.name, func(t *testing.T) {
			rawCondition := map[string]cty.Value{
				"type": cty.StringVal("CLOUD_MONITORING_CONDITION"), transition.targetKey: transition.targetBlock,
			}
			if transition.explicitType {
				rawCondition["escalation_type"] = cty.StringVal(transition.targetType)
			}
			createCondition := map[string]cty.Value{
				"type": cty.StringVal("CLOUD_MONITORING_CONDITION"), "escalation_type": cty.StringVal(transition.initialType),
				transition.initialKey: transition.initialBlock,
			}
			request, err := cmsAlertRuleV2PublicApplyWithOptions(t, cmsAlertRuleV2PublicApplyOptions{
				conditionValues:          rawCondition,
				resolvedConditionValues:  rawCondition,
				createConditionValues:    createCondition,
				update:                   true,
				proveUpdate:              true,
				proveUpdateConfigFromRaw: true,
				readResponseModifier: func(rule map[string]interface{}) {
					if transition.refreshedType != "" {
						rule["conditionConfig"].(map[string]interface{})["escalationType"] = transition.refreshedType
					}
				},
			})
			if err != nil {
				t.Fatalf("raw escalation transition was rejected: %v", err)
			}
			if request["action"] != "UPDATE" {
				t.Fatalf("lifecycle did not exercise UPDATE: %#v", request)
			}
			condition := request["conditionConfig"].(map[string]interface{})
			apiKey := map[string]string{"simple_escalation": "simpleEscalation", "composite_escalation": "compositeEscalation"}[transition.targetKey]
			otherAPIKey := map[string]string{"simple_escalation": "simpleEscalation", "composite_escalation": "compositeEscalation"}[transition.initialKey]
			if condition["escalationType"] != transition.targetType || condition[apiKey] == nil {
				t.Fatalf("configured escalation transition was not written: %#v", condition)
			}
			if otherAPIKey != apiKey {
				if _, ok := condition[otherAPIKey]; ok {
					t.Fatalf("previous escalation block was written during transition: %#v", condition)
				}
			}
		})
	}
	t.Run("refreshed no data severity does not block policy transition", func(t *testing.T) {
		rawCondition := prometheus(map[string]cty.Value{"no_data_policy": cty.StringVal("NO_DATA_TO_OK")})
		resolvedCondition := prometheus(map[string]cty.Value{
			"no_data_policy": cty.StringVal("NO_DATA_TO_OK"), "no_data_alert_severity": cty.StringVal("WARNING"),
		})
		createCondition := prometheus(map[string]cty.Value{
			"no_data_policy": cty.StringVal("NO_DATA_TO_ALERT"), "no_data_alert_severity": cty.StringVal("WARNING"),
		})
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues:          rawCondition,
			resolvedConditionValues:  resolvedCondition,
			createConditionValues:    createCondition,
			update:                   true,
			proveUpdate:              true,
			proveUpdateConfigFromRaw: true,
		})
		if err != nil {
			t.Fatalf("refreshed severity blocked an in-place policy transition: %v", err)
		}
		condition := request["conditionConfig"].(map[string]interface{})
		if condition["noDataPolicy"] != "NO_DATA_TO_OK" {
			t.Fatalf("policy transition was not written: %#v", condition)
		}
		if value, ok := condition["noDataAlertSeverity"]; ok {
			t.Fatalf("unconfigured refreshed severity was written: %#v", value)
		}
	})
	t.Run("explicit Prometheus no data severity remains on the wire", func(t *testing.T) {
		request := cmsAlertRuleV2PublicApply(t, prometheus(map[string]cty.Value{
			"no_data_policy": cty.StringVal("NO_DATA_TO_ALERT"), "no_data_alert_severity": cty.StringVal("WARNING"),
		}), map[string]cty.Value{})
		condition := request["conditionConfig"].(map[string]interface{})
		if condition["noDataPolicy"] != "NO_DATA_TO_ALERT" || condition["noDataAlertSeverity"] != "WARNING" {
			t.Fatalf("legal Prometheus no-data configuration was not written: %#v", condition)
		}
	})
}

func TestUnitCmsAlertRuleV2PublicCreateMultiTriggerWireValues(t *testing.T) {
	t.Run("Prometheus multi completeness check is serialized", func(t *testing.T) {
		for _, enabled := range []bool{false, true} {
			options := cmsAlertRuleV2PublicNativeOptions(map[string]interface{}{
				"type": "PROMETHEUS_MULTI_CONDITION",
				"triggers": []interface{}{map[string]interface{}{
					"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "threshold": float64(0), "severity": "ERROR", "duration_secs": 60,
				}},
			}, map[string]interface{}{
				"type": "PROMETHEUS_MULTI_QUERY", "enable_data_complete_check": enabled,
				"queries": []interface{}{
					map[string]interface{}{"name": "$A", "expr": "up"},
					map[string]interface{}{"name": "$B", "expr": "rate(http_requests_total[5m])"},
				},
			})
			request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
			if err != nil {
				t.Fatalf("Prometheus multi completeness check=%t failed: %v", enabled, err)
			}
			query := request["queryConfig"].(map[string]interface{})
			if got, ok := query["enableDataCompleteCheck"].(bool); !ok || got != enabled {
				t.Fatalf("enableDataCompleteCheck = %#v, want %t", query["enableDataCompleteCheck"], enabled)
			}
		}
	})
	t.Run("simple UModel query and trigger", func(t *testing.T) {
		options := cmsAlertRuleV2PublicNativeOptions(map[string]interface{}{
			"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60, "enable_severity_suppression": false,
			"triggers": []interface{}{map[string]interface{}{
				"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "threshold": float64(0), "severity": "ERROR", "duration_secs": 0,
			}},
		}, map[string]interface{}{
			"type": "UMODEL_METRICSET_MULTI_QUERY",
			"queries": []interface{}{map[string]interface{}{
				"name": "$A", "metric_set": "apm.metric.apm.service", "metric": "request_count",
				"label_filters": []interface{}{map[string]interface{}{"name": "env", "operator": "=", "value": "prod"}},
			}},
		})
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err != nil {
			t.Fatalf("valid SIMPLE multi configuration failed: %v", err)
		}
		query := request["queryConfig"].(map[string]interface{})["queries"].([]interface{})[0].(map[string]interface{})
		cmsAlertRuleV2AssertWireValues(t, "query", query, map[string]interface{}{"name": "$A", "metricSet": "apm.metric.apm.service", "metric": "request_count"}, []string{"expr", "timeUnit"})
		labelFilter := query["labelFilters"].([]interface{})[0].(map[string]interface{})
		cmsAlertRuleV2AssertWireValues(t, "labelFilter", labelFilter, map[string]interface{}{"name": "env", "operator": "=", "value": "prod"}, nil)
		condition := request["conditionConfig"].(map[string]interface{})
		if value, ok := condition["enableSeveritySuppression"].(bool); !ok || value {
			t.Fatalf("explicit false severity suppression was not serialized: %#v", condition)
		}
		triggerRequest := condition["triggers"].([]interface{})[0].(map[string]interface{})
		cmsAlertRuleV2AssertWireValues(t, "trigger", triggerRequest, map[string]interface{}{
			"expressionType": "SIMPLE", "queryName": "$A", "operator": "GT", "threshold": float64(0), "durationSecs": float64(0), "severity": "ERROR",
		}, []string{"condition", "countCondition", "logicOperator", "conditions"})
	})
	t.Run("composite Prometheus query and trigger", func(t *testing.T) {
		options := cmsAlertRuleV2PublicNativeOptions(map[string]interface{}{
			"type": "PROMETHEUS_MULTI_CONDITION",
			"triggers": []interface{}{map[string]interface{}{
				"expression_type": "COMPOSITE", "logic_operator": "AND", "severity": "ERROR", "duration_secs": 60,
				"conditions": []interface{}{
					map[string]interface{}{"query_name": "$A", "operator": "GT", "threshold": float64(0)},
					map[string]interface{}{"query_name": "$B", "operator": "LT", "threshold": float64(10)},
				},
			}},
		}, map[string]interface{}{
			"type": "PROMETHEUS_MULTI_QUERY", "queries": []interface{}{
				map[string]interface{}{"name": "$A", "expr": "up"},
				map[string]interface{}{"name": "$B", "expr": "rate(http_requests_total[5m])"},
			},
		})
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err != nil {
			t.Fatalf("valid COMPOSITE multi configuration failed: %v", err)
		}
		queries := request["queryConfig"].(map[string]interface{})["queries"].([]interface{})
		cmsAlertRuleV2AssertWireValues(t, "query.0", queries[0].(map[string]interface{}), map[string]interface{}{"name": "$A", "expr": "up"}, []string{"metricSet", "metric", "labelFilters"})
		trigger := request["conditionConfig"].(map[string]interface{})["triggers"].([]interface{})[0].(map[string]interface{})
		cmsAlertRuleV2AssertWireValues(t, "trigger", trigger, map[string]interface{}{"expressionType": "COMPOSITE", "logicOperator": "AND", "durationSecs": float64(60)}, []string{"condition", "queryName", "threshold"})
		if _, ok := request["conditionConfig"].(map[string]interface{})["durationSecs"]; ok {
			t.Fatalf("Prometheus global duration was serialized: %#v", request["conditionConfig"])
		}
		conditions := trigger["conditions"].([]interface{})
		cmsAlertRuleV2AssertWireValues(t, "condition.0", conditions[0].(map[string]interface{}), map[string]interface{}{"queryName": "$A", "operator": "GT", "threshold": float64(0)}, []string{"expressionType"})
		cmsAlertRuleV2AssertWireValues(t, "condition.1", conditions[1].(map[string]interface{}), map[string]interface{}{"queryName": "$B", "operator": "LT", "threshold": float64(10)}, []string{"expressionType", "min", "max"})
	})
	t.Run("composite dynamic baseline omitted sensitivity plans and applies", func(t *testing.T) {
		conditionType := sdkv2.Provider().ResourcesMap["alicloud_cms_alert_rule_v2"].CoreConfigSchema().ImpliedType().AttributeTypes()["condition_config"].ElementType()
		triggerType := conditionType.AttributeTypes()["triggers"].ElementType()
		childType := triggerType.AttributeTypes()["conditions"].ElementType()
		triggerWithSensitivity := func(sensitivity cty.Value) cty.Value {
			child := cmsAlertRuleV2PublicNullObject(childType, map[string]cty.Value{
				"query_name": cty.StringVal("$A"), "operator": cty.StringVal("OUT_OF_BAND"), "sensitivity": sensitivity,
			})
			return cmsAlertRuleV2PublicNullObject(triggerType, map[string]cty.Value{
				"expression_type": cty.StringVal("COMPOSITE"), "logic_operator": cty.StringVal("AND"), "severity": cty.StringVal("ERROR"),
				"conditions": cty.ListVal([]cty.Value{child}),
			})
		}
		options := cmsAlertRuleV2PublicNativeOptions(nil, map[string]interface{}{
			"type": "UMODEL_METRICSET_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"name": "$A", "metric_set": "apm.metric.apm.service", "metric": "request_count"}},
		})
		options.conditionValues = map[string]cty.Value{
			"type": cty.StringVal("UMODEL_METRICSET_MULTI_CONDITION"), "duration_secs": cty.NumberIntVal(60),
			"triggers": cty.ListVal([]cty.Value{triggerWithSensitivity(cty.UnknownVal(cty.String))}),
		}
		options.resolvedConditionValues = map[string]cty.Value{
			"type": cty.StringVal("UMODEL_METRICSET_MULTI_CONDITION"), "duration_secs": cty.NumberIntVal(60),
			"triggers": cty.ListVal([]cty.Value{triggerWithSensitivity(cty.NullVal(cty.String))}),
		}
		options.applyResolvedConfig = true
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err != nil || request["action"] != "CREATE" {
			t.Fatalf("omitted composite sensitivity was rejected: request=%#v err=%v", request, err)
		}
		trigger := request["conditionConfig"].(map[string]interface{})["triggers"].([]interface{})[0].(map[string]interface{})
		child := trigger["conditions"].([]interface{})[0].(map[string]interface{})
		if _, ok := child["sensitivity"]; ok {
			t.Fatalf("omitted composite sensitivity was serialized: %#v", child)
		}
		if _, ok := child["expressionType"]; ok {
			t.Fatalf("fixed composite child expression type was serialized: %#v", child)
		}
	})
	t.Run("multi expression transitions ignore previous trigger shape", func(t *testing.T) {
		query := map[string]interface{}{
			"type": "UMODEL_METRICSET_MULTI_QUERY",
			"queries": []interface{}{
				map[string]interface{}{"name": "$A", "metric_set": "apm.metric.apm.service", "metric": "request_count"},
				map[string]interface{}{"name": "$B", "metric_set": "apm.metric.apm.service", "metric": "request_count"},
			},
		}
		simple := map[string]interface{}{
			"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
			"triggers": []interface{}{map[string]interface{}{
				"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "threshold": float64(1), "severity": "ERROR",
			}},
		}
		composite := map[string]interface{}{
			"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
			"triggers": []interface{}{map[string]interface{}{
				"expression_type": "COMPOSITE", "logic_operator": "AND", "severity": "ERROR",
				"conditions": []interface{}{
					map[string]interface{}{"query_name": "$A", "operator": "GT", "threshold": float64(1)},
					map[string]interface{}{"query_name": "$B", "operator": "OUT_OF_BAND"},
				},
			}},
		}
		oldQuery := map[string]interface{}{
			"type": "UMODEL_METRICSET_MULTI_QUERY",
			"queries": []interface{}{
				map[string]interface{}{"name": "$OLD", "metric_set": "apm.metric.apm.service", "metric": "request_count"},
			},
		}
		oldSimple := map[string]interface{}{
			"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
			"triggers": []interface{}{map[string]interface{}{
				"expression_type": "SIMPLE", "query_name": "$OLD", "operator": "GT", "threshold": float64(1), "severity": "ERROR",
			}},
		}
		oldComposite := map[string]interface{}{
			"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
			"triggers": []interface{}{map[string]interface{}{
				"expression_type": "COMPOSITE", "logic_operator": "AND", "severity": "ERROR",
				"conditions": []interface{}{map[string]interface{}{"query_name": "$OLD", "operator": "GT", "threshold": float64(1)}},
			}},
		}
		for _, transition := range []struct {
			name          string
			initial       map[string]interface{}
			target        map[string]interface{}
			targetShape   string
			forbiddenKeys []string
		}{
			{name: "SIMPLE to COMPOSITE", initial: oldSimple, target: composite, targetShape: "COMPOSITE", forbiddenKeys: []string{"queryName", "operator", "threshold"}},
			{name: "COMPOSITE to SIMPLE", initial: oldComposite, target: simple, targetShape: "SIMPLE", forbiddenKeys: []string{"logicOperator", "conditions"}},
		} {
			t.Run(transition.name, func(t *testing.T) {
				options := cmsAlertRuleV2PublicNativeOptions(transition.target, query)
				options.resolvedConditionValues = cmsAlertRuleV2PublicNativeMap(transition.target)
				options.createConditionValues = cmsAlertRuleV2PublicNativeMap(transition.initial)
				options.resolvedQueryValues = cmsAlertRuleV2PublicNativeMap(query)
				options.createQueryValues = cmsAlertRuleV2PublicNativeMap(oldQuery)
				options.update = true
				options.proveUpdate = true
				options.proveUpdateConfigFromRaw = true
				request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
				if err != nil || request["action"] != "UPDATE" {
					t.Fatalf("expression transition was rejected: request=%#v err=%v", request, err)
				}
				trigger := request["conditionConfig"].(map[string]interface{})["triggers"].([]interface{})[0].(map[string]interface{})
				if trigger["expressionType"] != transition.targetShape {
					t.Fatalf("target expression was not written: %#v", trigger)
				}
				for _, key := range transition.forbiddenKeys {
					if value, ok := trigger[key]; ok {
						t.Fatalf("previous expression field %s was written: %#v", key, value)
					}
				}
			})
		}
	})
	t.Run("SIMPLE presence operator ignores previous threshold", func(t *testing.T) {
		query := map[string]interface{}{
			"type": "PROMETHEUS_MULTI_QUERY",
			"queries": []interface{}{
				map[string]interface{}{"name": "$A", "expr": "up"},
				map[string]interface{}{"name": "$B", "expr": "up"},
			},
		}
		initial := map[string]interface{}{
			"type": "PROMETHEUS_MULTI_CONDITION",
			"triggers": []interface{}{
				map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "threshold": float64(0), "duration_secs": 60, "severity": "ERROR"},
				map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$B", "operator": "LT", "threshold": float64(100), "duration_secs": 60, "severity": "WARNING"},
			},
		}
		target := map[string]interface{}{
			"type": "PROMETHEUS_MULTI_CONDITION",
			"triggers": []interface{}{
				map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "threshold": float64(0), "duration_secs": 60, "severity": "ERROR"},
				map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$B", "operator": "PRESENT", "duration_secs": 60, "severity": "INFO"},
			},
		}
		options := cmsAlertRuleV2PublicNativeOptions(target, query)
		options.resolvedConditionValues = cmsAlertRuleV2PublicNativeMap(target)
		options.createConditionValues = cmsAlertRuleV2PublicNativeMap(initial)
		options.update = true
		options.proveUpdate = true
		options.proveUpdateConfigFromRaw = true
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err != nil || request["action"] != "UPDATE" {
			t.Fatalf("LT to PRESENT transition was rejected: request=%#v err=%v", request, err)
		}
		triggers := request["conditionConfig"].(map[string]interface{})["triggers"].([]interface{})
		second := triggers[1].(map[string]interface{})
		if second["operator"] != "PRESENT" || second["expressionType"] != "SIMPLE" {
			t.Fatalf("presence operator was not written: %#v", second)
		}
		for _, key := range []string{"threshold", "min", "max"} {
			if value, ok := second[key]; ok {
				t.Fatalf("previous numeric field %s was written for PRESENT: %#v", key, value)
			}
		}
	})
	t.Run("SIMPLE comparison to range drops previous threshold", func(t *testing.T) {
		query := map[string]interface{}{"type": "UMODEL_METRICSET_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"name": "$A", "metric_set": "apm.metric.apm.service", "metric": "request_count"}}}
		initial := map[string]interface{}{
			"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
			"triggers": []interface{}{map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "threshold": float64(1), "severity": "ERROR"}},
		}
		target := map[string]interface{}{
			"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
			"triggers": []interface{}{map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$A", "operator": "IN_RANGE", "min": float64(1), "max": float64(10), "severity": "ERROR"}},
		}
		options := cmsAlertRuleV2PublicNativeOptions(target, query)
		options.resolvedConditionValues = cmsAlertRuleV2PublicNativeMap(target)
		options.createConditionValues = cmsAlertRuleV2PublicNativeMap(initial)
		options.update = true
		options.proveUpdate = true
		options.proveUpdateConfigFromRaw = true
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err != nil || request["action"] != "UPDATE" {
			t.Fatalf("comparison to range transition was rejected: request=%#v err=%v", request, err)
		}
		trigger := request["conditionConfig"].(map[string]interface{})["triggers"].([]interface{})[0].(map[string]interface{})
		if trigger["operator"] != "IN_RANGE" || trigger["min"] != float64(1) || trigger["max"] != float64(10) {
			t.Fatalf("range fields were not written: %#v", trigger)
		}
		if _, ok := trigger["threshold"]; ok {
			t.Fatalf("previous threshold was written for range: %#v", trigger)
		}
	})
	t.Run("COMPOSITE dynamic baseline to PRESENT drops baseline fields", func(t *testing.T) {
		query := map[string]interface{}{"type": "UMODEL_METRICSET_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"name": "$A", "metric_set": "apm.metric.apm.service", "metric": "request_count"}}}
		initial := map[string]interface{}{
			"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
			"triggers": []interface{}{map[string]interface{}{
				"expression_type": "COMPOSITE", "logic_operator": "AND", "severity": "ERROR",
				"conditions": []interface{}{map[string]interface{}{"query_name": "$A", "operator": "OUT_OF_BAND", "sensitivity": "MEDIUM", "baseline_period": "DAILY", "abs_deviation": float64(0.5)}},
			}},
		}
		target := map[string]interface{}{
			"type": "UMODEL_METRICSET_MULTI_CONDITION", "duration_secs": 60,
			"triggers": []interface{}{map[string]interface{}{
				"expression_type": "COMPOSITE", "logic_operator": "AND", "severity": "ERROR",
				"conditions": []interface{}{map[string]interface{}{"query_name": "$A", "operator": "PRESENT"}},
			}},
		}
		options := cmsAlertRuleV2PublicNativeOptions(target, query)
		options.resolvedConditionValues = cmsAlertRuleV2PublicNativeMap(target)
		options.createConditionValues = cmsAlertRuleV2PublicNativeMap(initial)
		options.update = true
		options.proveUpdate = true
		options.proveUpdateConfigFromRaw = true
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err != nil || request["action"] != "UPDATE" {
			t.Fatalf("dynamic baseline to PRESENT transition was rejected: request=%#v err=%v", request, err)
		}
		child := request["conditionConfig"].(map[string]interface{})["triggers"].([]interface{})[0].(map[string]interface{})["conditions"].([]interface{})[0].(map[string]interface{})
		if child["operator"] != "PRESENT" {
			t.Fatalf("PRESENT operator was not written: %#v", child)
		}
		for _, key := range []string{"sensitivity", "baselinePeriod", "absDeviation", "threshold", "min", "max"} {
			if value, ok := child[key]; ok {
				t.Fatalf("previous baseline field %s was written for PRESENT: %#v", key, value)
			}
		}
	})
	t.Run("query reference must exist", func(t *testing.T) {
		options := cmsAlertRuleV2PublicNativeOptions(map[string]interface{}{
			"type":     "PROMETHEUS_MULTI_CONDITION",
			"triggers": []interface{}{map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$MISSING", "operator": "GT", "threshold": float64(1), "severity": "ERROR", "duration_secs": 60}},
		}, map[string]interface{}{
			"type": "PROMETHEUS_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"name": "$A", "expr": "up"}},
		})
		_, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err == nil || !strings.Contains(err.Error(), "must reference an entry in query_config.queries") {
			t.Fatalf("missing query reference was not rejected: %v", err)
		}
	})
	t.Run("composite child query reference must exist", func(t *testing.T) {
		options := cmsAlertRuleV2PublicNativeOptions(map[string]interface{}{
			"type": "PROMETHEUS_MULTI_CONDITION",
			"triggers": []interface{}{map[string]interface{}{
				"expression_type": "COMPOSITE", "logic_operator": "AND", "severity": "ERROR", "duration_secs": 60,
				"conditions": []interface{}{map[string]interface{}{"query_name": "$MISSING", "operator": "GT", "threshold": float64(0)}},
			}},
		}, map[string]interface{}{
			"type": "PROMETHEUS_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"name": "$A", "expr": "up"}},
		})
		_, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err == nil || !strings.Contains(err.Error(), "conditions.0.query_name must reference an entry") {
			t.Fatalf("missing composite child reference was not rejected: %v", err)
		}
	})
}

func cmsAlertRuleV2AssertWireValues(t *testing.T, path string, actual, want map[string]interface{}, absent []string) {
	t.Helper()
	for key, expected := range want {
		if got := actual[key]; !reflect.DeepEqual(got, expected) {
			t.Fatalf("%s.%s = %#v, want %#v", path, key, got, expected)
		}
	}
	for _, key := range absent {
		if value, ok := actual[key]; ok {
			t.Fatalf("%s.%s must be absent, got %#v", path, key, value)
		}
	}
}

func TestUnitCmsAlertRuleV2PublicCreateSlsWireValues(t *testing.T) {
	provider := sdkv2.Provider()
	schemaResource := provider.ResourcesMap["alicloud_cms_alert_rule_v2"]
	topType := schemaResource.CoreConfigSchema().ImpliedType()
	queryType := topType.AttributeTypes()["query_config"].ElementType()
	slsQueryType := queryType.AttributeTypes()["queries"].ElementType()
	conditionType := topType.AttributeTypes()["condition_config"].ElementType()
	triggerType := conditionType.AttributeTypes()["triggers"].ElementType()
	slsQuery := func(values map[string]cty.Value) cty.Value {
		values["expr"] = cty.StringVal("*")
		return cmsAlertRuleV2PublicNullObject(slsQueryType, values)
	}
	tests := []struct {
		name            string
		query           cty.Value
		conditionValues map[string]cty.Value
		wantQuery       map[string]interface{}
		wantCondition   map[string]interface{}
		absentQuery     []string
		absentCondition []string
	}{
		{
			name:  "omitted optional counts and absolute range stay absent",
			query: slsQuery(map[string]cty.Value{"window": cty.NumberIntVal(300)}),
			conditionValues: map[string]cty.Value{
				"type": cty.StringVal("SLS_MULTI_CONDITION"),
			},
			absentQuery:     []string{"start", "end"},
			absentCondition: []string{"countThreshold", "alertCount"},
		},
		{
			name:  "explicit zero range and alert count are serialized",
			query: slsQuery(map[string]cty.Value{"start": cty.NumberIntVal(0), "end": cty.NumberIntVal(600)}),
			conditionValues: map[string]cty.Value{
				"type": cty.StringVal("SLS_MULTI_CONDITION"), "alert_count": cty.NumberIntVal(0),
			},
			wantQuery:       map[string]interface{}{"start": float64(0), "end": float64(600)},
			wantCondition:   map[string]interface{}{"alertCount": float64(0)},
			absentCondition: []string{"countThreshold"},
		},
		{
			name:  "nonzero range and alert count are serialized",
			query: slsQuery(map[string]cty.Value{"start": cty.NumberIntVal(60), "end": cty.NumberIntVal(600)}),
			conditionValues: map[string]cty.Value{
				"type": cty.StringVal("SLS_MULTI_CONDITION"), "alert_count": cty.NumberIntVal(3),
			},
			wantQuery:       map[string]interface{}{"start": float64(60), "end": float64(600)},
			wantCondition:   map[string]interface{}{"alertCount": float64(3)},
			absentCondition: []string{"countThreshold"},
		},
		{
			name:  "start-only absolute range is supported",
			query: slsQuery(map[string]cty.Value{"start": cty.NumberIntVal(0)}),
			conditionValues: map[string]cty.Value{
				"type": cty.StringVal("SLS_MULTI_CONDITION"),
			},
			wantQuery:       map[string]interface{}{"start": float64(0)},
			absentQuery:     []string{"end", "window"},
			absentCondition: []string{"countThreshold", "alertCount"},
		},
		{
			name:  "end-only absolute range is supported",
			query: slsQuery(map[string]cty.Value{"end": cty.NumberIntVal(600)}),
			conditionValues: map[string]cty.Value{
				"type": cty.StringVal("SLS_MULTI_CONDITION"),
			},
			wantQuery:       map[string]interface{}{"end": float64(600)},
			absentQuery:     []string{"start", "window"},
			absentCondition: []string{"countThreshold", "alertCount"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trigger := cmsAlertRuleV2PublicNullObject(triggerType, map[string]cty.Value{
				"operator": cty.StringVal("HAS_DATA_MATCH_COUNT"), "condition": cty.StringVal("content: error"),
				"count_condition": cty.StringVal("__count__ > 0"), "severity": cty.StringVal("ERROR"),
			})
			tt.conditionValues["triggers"] = cty.ListVal([]cty.Value{trigger})
			request := cmsAlertRuleV2PublicApply(t, tt.conditionValues, map[string]cty.Value{
				"type": cty.StringVal("SLS_MULTI_QUERY"), "queries": cty.ListVal([]cty.Value{tt.query}),
			})
			query := request["queryConfig"].(map[string]interface{})
			condition := request["conditionConfig"].(map[string]interface{})
			queryRequest := query["queries"].([]interface{})[0].(map[string]interface{})
			triggerRequest := condition["triggers"].([]interface{})[0].(map[string]interface{})
			cmsAlertRuleV2AssertWireValues(t, "queryConfig.queries.0", queryRequest, tt.wantQuery, tt.absentQuery)
			cmsAlertRuleV2AssertWireValues(t, "conditionConfig", condition, tt.wantCondition, tt.absentCondition)
			cmsAlertRuleV2AssertWireValues(t, "conditionConfig.triggers.0", triggerRequest, nil, []string{"matchField", "matchOperator", "matchValue", "countOperator", "countThreshold"})
		})
	}
	t.Run("custom group fields are serialized", func(t *testing.T) {
		trigger := cmsAlertRuleV2PublicNullObject(triggerType, map[string]cty.Value{
			"operator": cty.StringVal("HAS_DATA_MATCH_COUNT"), "condition": cty.StringVal("content: error"),
			"count_condition": cty.StringVal("__count__ > 0"), "severity": cty.StringVal("ERROR"),
		})
		request := cmsAlertRuleV2PublicApply(t, map[string]cty.Value{
			"type": cty.StringVal("SLS_MULTI_CONDITION"), "triggers": cty.ListVal([]cty.Value{trigger}),
		}, map[string]cty.Value{
			"type": cty.StringVal("SLS_MULTI_QUERY"), "group_type": cty.StringVal("custom"),
			"group_field_list": cty.ListVal([]cty.Value{cty.StringVal("hostName")}),
			"queries":          cty.ListVal([]cty.Value{slsQuery(map[string]cty.Value{"window": cty.NumberIntVal(300)})}),
		})
		query := request["queryConfig"].(map[string]interface{})
		if query["groupType"] != "custom" || !reflect.DeepEqual(query["groupFieldList"], []interface{}{"hostName"}) {
			t.Fatalf("custom group fields were not preserved: %#v", query)
		}
	})
}

func TestUnitCmsAlertRuleV2PublicCreateUModelWireValues(t *testing.T) {
	queryValues := map[string]cty.Value{
		"type": cty.StringVal("UMODEL_METRICSET_QUERY"), "window_secs": cty.NumberIntVal(60), "aggregate": cty.StringVal("AVG"),
	}
	tests := []struct {
		name            string
		conditionValues map[string]cty.Value
		want            map[string]interface{}
		absent          []string
	}{
		{
			name: "presence condition omits unused numeric fields",
			conditionValues: map[string]cty.Value{
				"type": cty.StringVal("UMODEL_METRICSET_CONDITION"), "operator": cty.StringVal("PRESENT"), "severity": cty.StringVal("ERROR"), "duration_secs": cty.NumberIntVal(60),
			},
			absent: []string{"min", "max", "absDeviation"},
		},
		{
			name: "explicit zero range bounds are serialized",
			conditionValues: map[string]cty.Value{
				"type": cty.StringVal("UMODEL_METRICSET_CONDITION"), "operator": cty.StringVal("IN_RANGE"), "severity": cty.StringVal("ERROR"), "duration_secs": cty.NumberIntVal(60),
				"min": cty.NumberIntVal(0), "max": cty.NumberIntVal(0),
			},
			want: map[string]interface{}{"min": float64(0), "max": float64(0)},
		},
		{
			name: "nonzero range bounds are serialized",
			conditionValues: map[string]cty.Value{
				"type": cty.StringVal("UMODEL_METRICSET_CONDITION"), "operator": cty.StringVal("IN_RANGE"), "severity": cty.StringVal("ERROR"), "duration_secs": cty.NumberIntVal(60),
				"min": cty.NumberIntVal(1), "max": cty.NumberIntVal(2),
			},
			want: map[string]interface{}{"min": float64(1), "max": float64(2)},
		},
		{
			name: "explicit zero baseline deviation is serialized with omitted sensitivity",
			conditionValues: map[string]cty.Value{
				"type": cty.StringVal("UMODEL_METRICSET_CONDITION"), "operator": cty.StringVal("OUT_OF_BAND"), "severity": cty.StringVal("ERROR"), "duration_secs": cty.NumberIntVal(60),
				"baseline_period": cty.StringVal("AUTO"), "abs_deviation": cty.NumberIntVal(0),
			},
			want:   map[string]interface{}{"absDeviation": float64(0)},
			absent: []string{"sensitivity"},
		},
		{
			name: "nonzero baseline deviation is serialized",
			conditionValues: map[string]cty.Value{
				"type": cty.StringVal("UMODEL_METRICSET_CONDITION"), "operator": cty.StringVal("OUT_OF_BAND"), "severity": cty.StringVal("ERROR"), "duration_secs": cty.NumberIntVal(60),
				"sensitivity": cty.StringVal("MEDIUM"), "baseline_period": cty.StringVal("AUTO"), "abs_deviation": cty.NumberFloatVal(2.5),
			},
			want: map[string]interface{}{"absDeviation": 2.5},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := cmsAlertRuleV2PublicApply(t, tt.conditionValues, queryValues)
			condition := request["conditionConfig"].(map[string]interface{})
			cmsAlertRuleV2AssertWireValues(t, "conditionConfig", condition, tt.want, tt.absent)
		})
	}
}

func TestUnitCmsAlertRuleV2PublicDiscriminatorWireValues(t *testing.T) {
	tests := []struct {
		name       string
		condition  map[string]interface{}
		query      map[string]interface{}
		datasource map[string]interface{}
	}{
		{
			name: "ordinary UModel metric-set with omitted collections materialized empty",
			condition: map[string]interface{}{
				"type": "UMODEL_METRICSET_CONDITION", "operator": "GT", "severity": "ERROR", "duration_secs": 60, "threshold": float64(1),
				"triggers": []interface{}{}, "threshold_list": []interface{}{}, "compare_list": []interface{}{},
				"simple_escalation": []interface{}{}, "composite_escalation": []interface{}{},
			},
			query: map[string]interface{}{
				"type": "UMODEL_METRICSET_QUERY", "window_secs": 60, "aggregate": "AVG",
				"queries": []interface{}{}, "joinings": []interface{}{}, "service_id_list": []interface{}{},
				"dimensions": []interface{}{}, "entity_filters": []interface{}{}, "label_filters": []interface{}{},
				"entity_fields": []interface{}{}, "filter_list": []interface{}{}, "measure_list": []interface{}{},
			},
		},
		{
			name: "Prometheus simple WARNING with no-data severity",
			condition: map[string]interface{}{
				"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "WARNING", "duration_secs": 60,
				"no_data_policy": "NO_DATA_TO_ALERT", "no_data_alert_severity": "WARNING",
			},
			query: map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"},
		},
		{
			name: "SLS multi",
			condition: map[string]interface{}{
				"type": "SLS_MULTI_CONDITION",
				"triggers": []interface{}{map[string]interface{}{
					"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR",
				}},
			},
			query: map[string]interface{}{
				"type": "SLS_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"expr": "*", "window": 300}},
			},
			datasource: map[string]interface{}{
				"type": "SLS", "project": "project", "stores": []interface{}{map[string]interface{}{"store": "store", "store_type": "LOG"}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newOptions := func() cmsAlertRuleV2PublicApplyOptions {
				if tt.datasource != nil {
					return cmsAlertRuleV2PublicNativeOptions(tt.condition, tt.query, tt.datasource)
				}
				return cmsAlertRuleV2PublicNativeOptions(tt.condition, tt.query)
			}
			assertTypes := func(request map[string]interface{}, action string) {
				t.Helper()
				if request["action"] != action {
					t.Fatalf("action = %#v, want %s", request["action"], action)
				}
				query := request["queryConfig"].(map[string]interface{})
				condition := request["conditionConfig"].(map[string]interface{})
				if query["type"] != tt.query["type"] || condition["type"] != tt.condition["type"] {
					t.Fatalf("required discriminators missing from %s: query=%#v condition=%#v", action, query, condition)
				}
			}
			request, err := cmsAlertRuleV2PublicApplyWithOptions(t, newOptions())
			if err != nil {
				t.Fatalf("public Create failed: %v", err)
			}
			assertTypes(request, "CREATE")
			options := newOptions()
			options.update = true
			options.proveUpdate = true
			request, err = cmsAlertRuleV2PublicApplyWithOptions(t, options)
			if err != nil {
				t.Fatalf("public resolved Update failed: %v", err)
			}
			assertTypes(request, "UPDATE")
		})
	}
	t.Run("import-generated UModel config remains a read-only empty plan", func(t *testing.T) {
		options := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{
				"type": "UMODEL_METRICSET_CONDITION", "operator": "GT", "severity": "ERROR", "duration_secs": 60, "threshold": float64(1),
			},
			map[string]interface{}{
				"type": "UMODEL_METRICSET_QUERY", "window_secs": 60, "aggregate": "AVG",
			},
		)
		options.standaloneRead = true
		options.standaloneReadPlan = true
		options.standaloneReadGeneratedConfig = true
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, options); err != nil {
			t.Fatalf("import-generated UModel configuration was rejected: %v", err)
		}
	})
	for _, testCase := range []struct {
		name      string
		queryType string
		value     int
		omit      bool
	}{
		{name: "metric zero", queryType: "UMODEL_METRICSET_QUERY", value: 0},
		{name: "metric below range", queryType: "UMODEL_METRICSET_QUERY", value: 59},
		{name: "metric above range", queryType: "UMODEL_METRICSET_QUERY", value: 86401},
		{name: "log-set zero", queryType: "UMODEL_LOGSET_QUERY", value: 0},
		{name: "log-set below range", queryType: "UMODEL_LOGSET_QUERY", value: 59},
		{name: "log-set above range", queryType: "UMODEL_LOGSET_QUERY", value: 86401},
		{name: "metric omitted against zero state", queryType: "UMODEL_METRICSET_QUERY", value: 0, omit: true},
		{name: "log-set omitted against zero state", queryType: "UMODEL_LOGSET_QUERY", value: 0, omit: true},
	} {
		t.Run("unchanged UModel "+testCase.name+" remains validated", func(t *testing.T) {
			query := map[string]interface{}{"type": testCase.queryType, "window_secs": 60}
			if testCase.queryType == "UMODEL_METRICSET_QUERY" {
				query["aggregate"] = "AVG"
			} else {
				query["log_set"] = "logset"
				query["expr"] = "*"
			}
			options := cmsAlertRuleV2PublicNativeOptions(
				map[string]interface{}{
					"type": "UMODEL_METRICSET_CONDITION", "operator": "GT", "severity": "ERROR", "duration_secs": 60, "threshold": float64(1),
				},
				query,
			)
			options.standaloneRead = true
			options.standaloneReadPlan = true
			options.standaloneReadGeneratedConfig = true
			options.standaloneReadGeneratedConfigOmitWindow = testCase.omit
			options.readResponseModifier = func(rule map[string]interface{}) {
				rule["queryConfig"].(map[string]interface{})["windowSecs"] = testCase.value
			}
			if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, options); err == nil || !strings.Contains(err.Error(), "window_secs") {
				t.Fatalf("unchanged UModel %s was not rejected after Read: %v", testCase.name, err)
			}
		})
	}
}

func TestUnitCmsAlertRuleV2PublicCreateRcaWireValues(t *testing.T) {
	schemaResource := sdkv2.Provider().ResourcesMap["alicloud_cms_alert_rule_v2"]
	rcaType := schemaResource.CoreConfigSchema().ImpliedType().AttributeTypes()["rca_config"].ElementType()
	rcaConfigValue := func(values map[string]cty.Value) cty.Value {
		return cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(rcaType, values)})
	}
	conditionValues := func() map[string]cty.Value {
		return map[string]cty.Value{
			"type": cty.StringVal("APM_SIMPLE_CONDITION"), "operator": cty.StringVal("GT"), "aggregate": cty.StringVal("AVG"), "threshold": cty.NumberIntVal(1),
		}
	}
	request := cmsAlertRuleV2PublicApply(t, conditionValues(), map[string]cty.Value{})
	if value, ok := request["rcaConfig"]; ok {
		t.Fatalf("omitted RCA config must be absent, got %#v", value)
	}
	t.Run("enable_rca omitted inside a present block", func(t *testing.T) {
		rca := cmsAlertRuleV2PublicNullObject(rcaType, map[string]cty.Value{
			"digital_employee_name": cty.StringVal("employee"),
		})
		request := cmsAlertRuleV2PublicApply(t, conditionValues(), map[string]cty.Value{}, map[string]cty.Value{
			"rca_config": cty.ListVal([]cty.Value{rca}),
		})
		rcaRequest := request["rcaConfig"].(map[string]interface{})
		if value, ok := rcaRequest["enableRca"]; ok {
			t.Fatalf("unconfigured enable_rca was serialized as %#v", value)
		}
		if value := rcaRequest["digitalEmployeeName"]; value != "employee" {
			t.Fatalf("digitalEmployeeName = %#v, want employee", value)
		}
	})
	for _, enabled := range []bool{false, true} {
		t.Run(fmt.Sprintf("enable_rca_%t", enabled), func(t *testing.T) {
			rca := cmsAlertRuleV2PublicNullObject(rcaType, map[string]cty.Value{
				"enable_rca": cty.BoolVal(enabled), "digital_employee_name": cty.StringVal("employee"),
			})
			request := cmsAlertRuleV2PublicApply(t, conditionValues(), map[string]cty.Value{}, map[string]cty.Value{
				"rca_config": cty.ListVal([]cty.Value{rca}),
			})
			rcaRequest := request["rcaConfig"].(map[string]interface{})
			if value, ok := rcaRequest["enableRca"].(bool); !ok || value != enabled {
				t.Fatalf("rcaConfig.enableRca = %#v, want %t", rcaRequest["enableRca"], enabled)
			}
		})
	}

	t.Run("explicit empty digital_employee_name is serialized on create", func(t *testing.T) {
		request := cmsAlertRuleV2PublicApply(t, conditionValues(), map[string]cty.Value{}, map[string]cty.Value{
			"rca_config": rcaConfigValue(map[string]cty.Value{
				"digital_employee_name": cty.StringVal(""),
			}),
		})
		rcaRequest := request["rcaConfig"].(map[string]interface{})
		if got, ok := rcaRequest["digitalEmployeeName"]; !ok || got != "" {
			t.Fatalf("digitalEmployeeName = %#v, present = %v, want explicit empty string", got, ok)
		}
	})

	for _, testCase := range []struct {
		name                 string
		proveUpdateOnlyClear bool
	}{
		{name: "explicit empty digital_employee_name alone triggers update", proveUpdateOnlyClear: true},
		{name: "explicit empty digital_employee_name with unrelated update does not reuse state"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			var writeRequests []map[string]interface{}
			_, err := cmsAlertRuleV2PublicApplyWithOptions(t, cmsAlertRuleV2PublicApplyOptions{
				conditionValues: conditionValues(),
				additionalTopValues: map[string]cty.Value{
					"rca_config": rcaConfigValue(map[string]cty.Value{
						"enable_rca":            cty.BoolVal(false),
						"digital_employee_name": cty.StringVal(""),
					}),
				},
				createAdditionalTopValues: map[string]cty.Value{
					"rca_config": rcaConfigValue(map[string]cty.Value{
						"enable_rca":            cty.BoolVal(false),
						"digital_employee_name": cty.StringVal("employee-a"),
					}),
				},
				resolvedAdditionalTopValues: map[string]cty.Value{
					"rca_config": rcaConfigValue(map[string]cty.Value{
						"enable_rca":            cty.BoolVal(false),
						"digital_employee_name": cty.StringVal(""),
					}),
				},
				update:                   true,
				proveUpdate:              true,
				proveUpdateConfigFromRaw: true,
				proveUpdateOnlyRcaClear:  testCase.proveUpdateOnlyClear,
				expectedWriteActions:     []string{"CREATE", "PATCH"},
				capturedWriteRequests:    &writeRequests,
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(writeRequests) < 2 {
				t.Fatalf("captured write request count = %d, want at least 2", len(writeRequests))
			}
			clearRequest := writeRequests[1]
			if clearRequest["action"] != "PATCH" {
				t.Fatalf("explicit clear action = %#v, want PATCH", clearRequest["action"])
			}
			if !testCase.proveUpdateOnlyClear && clearRequest["displayName"] != "wire-test-updated" {
				t.Fatalf("combined clear displayName = %#v, want wire-test-updated", clearRequest["displayName"])
			}
			rcaRequest := clearRequest["rcaConfig"].(map[string]interface{})
			if got, ok := rcaRequest["digitalEmployeeName"]; !ok || got != "" {
				t.Fatalf("digitalEmployeeName = %#v, present = %v, want explicit empty string", got, ok)
			}
			if value, ok := rcaRequest["enableRca"].(bool); !ok || value {
				t.Fatalf("explicit clear must preserve enableRca=false through PATCH, got %#v", rcaRequest["enableRca"])
			}
		})
	}

	t.Run("enabled RCA requires a non-empty digital employee name", func(t *testing.T) {
		writeAttempts := 0
		_, err := cmsAlertRuleV2PublicApplyWithOptions(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues: conditionValues(),
			additionalTopValues: map[string]cty.Value{
				"rca_config": rcaConfigValue(map[string]cty.Value{
					"enable_rca":            cty.BoolVal(true),
					"digital_employee_name": cty.StringVal(""),
				}),
			},
			createAdditionalTopValues: map[string]cty.Value{
				"rca_config": rcaConfigValue(map[string]cty.Value{
					"enable_rca":            cty.BoolVal(true),
					"digital_employee_name": cty.StringVal("employee-a"),
				}),
			},
			resolvedAdditionalTopValues: map[string]cty.Value{
				"rca_config": rcaConfigValue(map[string]cty.Value{
					"enable_rca":            cty.BoolVal(true),
					"digital_employee_name": cty.StringVal(""),
				}),
			},
			update:                   true,
			proveUpdate:              true,
			proveUpdateConfigFromRaw: true,
			proveUpdateOnlyRcaClear:  true,
			writeAttempts:            &writeAttempts,
		})
		if err == nil || !strings.Contains(err.Error(), "valid update plan through the public entry failed") || !strings.Contains(err.Error(), "rca_config.digital_employee_name must be non-empty when rca_config.enable_rca is true") {
			t.Fatalf("enabled empty RCA error = %v, want update-plan non-empty name validation", err)
		}
		if writeAttempts != 1 {
			t.Fatalf("write attempts = %d, want CREATE only before plan validation", writeAttempts)
		}
	})

	t.Run("omitted digital_employee_name does not clear state", func(t *testing.T) {
		_, err := cmsAlertRuleV2PublicApplyWithOptions(t, cmsAlertRuleV2PublicApplyOptions{
			conditionValues: conditionValues(),
			additionalTopValues: map[string]cty.Value{
				"rca_config": rcaConfigValue(map[string]cty.Value{}),
			},
			createAdditionalTopValues: map[string]cty.Value{
				"rca_config": rcaConfigValue(map[string]cty.Value{
					"digital_employee_name": cty.StringVal("employee-a"),
				}),
			},
			resolvedAdditionalTopValues: map[string]cty.Value{
				"rca_config": rcaConfigValue(map[string]cty.Value{
					"digital_employee_name": cty.StringVal("employee-a"),
				}),
			},
			update:                   true,
			proveUpdate:              true,
			proveUpdateConfigFromRaw: true,
			proveUpdateOnlyRcaClear:  true,
			expectedWriteActions:     []string{"CREATE"},
		})
		if err != nil {
			t.Fatal(err)
		}
	})
	for _, missing := range []string{"block", "enable_rca", "digital_employee_name"} {
		t.Run("omitted RCA "+missing+" preserves prior state", func(t *testing.T) {
			options := cmsAlertRuleV2PublicApplyOptions{conditionValues: conditionValues()}
			options.additionalTopValues = map[string]cty.Value{
				"rca_config": rcaConfigValue(map[string]cty.Value{
					"enable_rca": cty.BoolVal(true), "digital_employee_name": cty.StringVal("employee-a"),
				}),
			}
			options.standaloneRead = true
			options.standaloneReadPlan = true
			options.readResponseModifier = func(rule map[string]interface{}) {
				switch missing {
				case "block":
					delete(rule, "rcaConfig")
				case "enable_rca":
					delete(rule["rcaConfig"].(map[string]interface{}), "enableRca")
				case "digital_employee_name":
					delete(rule["rcaConfig"].(map[string]interface{}), "digitalEmployeeName")
				}
			}
			if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, options); err != nil {
				t.Fatalf("omitted RCA %s caused an incorrect diff: %v", missing, err)
			}
		})
	}
	t.Run("explicit false RCA is not treated as omitted", func(t *testing.T) {
		options := cmsAlertRuleV2PublicApplyOptions{conditionValues: conditionValues()}
		options.additionalTopValues = map[string]cty.Value{
			"rca_config": rcaConfigValue(map[string]cty.Value{
				"enable_rca": cty.BoolVal(true), "digital_employee_name": cty.StringVal("employee-a"),
			}),
		}
		options.standaloneRead = true
		options.standaloneReadPlan = true
		options.readResponseModifier = func(rule map[string]interface{}) {
			rule["rcaConfig"].(map[string]interface{})["enableRca"] = false
		}
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, options); err == nil || !strings.Contains(err.Error(), "requires replacement") {
			t.Fatalf("explicit enableRca=false was treated as omitted: %v", err)
		}
	})
	t.Run("explicit RCA clear remains a real change", func(t *testing.T) {
		options := cmsAlertRuleV2PublicApplyOptions{conditionValues: conditionValues()}
		options.additionalTopValues = map[string]cty.Value{
			"rca_config": rcaConfigValue(map[string]cty.Value{
				"enable_rca": cty.BoolVal(false), "digital_employee_name": cty.StringVal("employee-a"),
			}),
		}
		options.standaloneRead = true
		options.standaloneReadPlan = true
		options.readResponseModifier = func(rule map[string]interface{}) {
			rule["rcaConfig"].(map[string]interface{})["digitalEmployeeName"] = ""
		}
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, options); err == nil || !strings.Contains(err.Error(), "plan after standalone read is not empty") {
			t.Fatalf("explicit empty digital employee name was treated as omitted: %v", err)
		}
	})
}

func TestUnitCmsAlertRuleV2ReadPreservesOmittedArmsIntegrationConfig(t *testing.T) {
	schemaResource := sdkv2.Provider().ResourcesMap["alicloud_cms_alert_rule_v2"]
	armsType := schemaResource.CoreConfigSchema().ImpliedType().AttributeTypes()["arms_integration_config"].ElementType()
	for _, enabled := range []bool{true, false} {
		for _, missing := range []string{"block", "enabled"} {
			t.Run(fmt.Sprintf("enabled=%t/%s", enabled, missing), func(t *testing.T) {
				options := cmsAlertRuleV2PublicNativeOptions(
					map[string]interface{}{"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60},
					map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"},
				)
				options.additionalTopValues = map[string]cty.Value{
					"arms_integration_config": cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(armsType, map[string]cty.Value{
						"enabled": cty.BoolVal(enabled),
					})}),
				}
				options.standaloneRead = true
				options.standaloneReadPlan = true
				options.readResponseModifier = func(rule map[string]interface{}) {
					if missing == "block" {
						delete(rule, "armsIntegrationConfig")
						return
					}
					delete(rule["armsIntegrationConfig"].(map[string]interface{}), "enabled")
				}
				if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, options); err != nil {
					t.Fatalf("omitted ARMS %s caused a replacement plan: %v", missing, err)
				}
			})
		}
	}
}

func TestUnitCmsAlertRuleV2PublicCreateObserveResourceWireValues(t *testing.T) {
	schemaResource := sdkv2.Provider().ResourcesMap["alicloud_cms_alert_rule_v2"]
	observeType := schemaResource.CoreConfigSchema().ImpliedType().AttributeTypes()["observe_resource_config"].ElementType()
	tests := []struct {
		name   string
		values map[string]cty.Value
		want   []interface{}
		absent bool
	}{
		{
			name:   "omitted resources stay absent",
			values: map[string]cty.Value{"relation_type": cty.StringVal("ALL")},
			absent: true,
		},
		{
			name: "explicit empty resources are serialized",
			values: map[string]cty.Value{
				"relation_type": cty.StringVal("ALL"), "resources": cmsAlertRuleV2PublicNativeValue([]interface{}{}),
			},
			want: []interface{}{},
		},
		{
			name: "nonempty resources are serialized",
			values: map[string]cty.Value{
				"relation_type": cty.StringVal("ALL"), "resources": cmsAlertRuleV2PublicNativeValue([]interface{}{"resource-a"}),
			},
			want: []interface{}{"resource-a"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			observe := cmsAlertRuleV2PublicNullObject(observeType, tt.values)
			options := cmsAlertRuleV2PublicNativeOptions(
				map[string]interface{}{"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60},
				map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"},
			)
			options.additionalTopValues = map[string]cty.Value{
				"observe_resource_config": cty.ListVal([]cty.Value{observe}),
			}
			request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
			if err != nil {
				t.Fatalf("observe-resource apply failed: %v", err)
			}
			observeRequest := request["observeResourceConfig"].(map[string]interface{})
			resources, ok := observeRequest["resources"].([]interface{})
			if tt.absent {
				if value, exists := observeRequest["resources"]; exists {
					t.Fatalf("omitted resources reached the request as %#v", value)
				}
				return
			}
			if !ok || !reflect.DeepEqual(resources, tt.want) {
				t.Fatalf("resources = %#v, want %#v", observeRequest["resources"], tt.want)
			}
		})
	}
	t.Run("unrelated update preserves observe resource config on the wire", func(t *testing.T) {
		options := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60},
			map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"},
		)
		observe := cmsAlertRuleV2PublicNullObject(observeType, map[string]cty.Value{
			"relation_type": cty.StringVal("GROUP_V1"), "resources": cmsAlertRuleV2PublicNativeValue([]interface{}{"resource-a"}),
			"namespace": cty.StringVal("acs_ecs_dashboard"), "product_category": cty.StringVal("ecs"),
		})
		options.additionalTopValues = map[string]cty.Value{"observe_resource_config": cty.ListVal([]cty.Value{observe})}
		options.resolvedAdditionalTopValues = options.additionalTopValues
		options.createAdditionalTopValues = options.additionalTopValues
		options.update = true
		options.proveUpdate = true
		options.proveUpdateConfigFromRaw = true
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err != nil || request["action"] != "UPDATE" {
			t.Fatalf("observe-resource update failed: request=%#v err=%v", request, err)
		}
		observeRequest := request["observeResourceConfig"].(map[string]interface{})
		if observeRequest["relationType"] != "GROUP_V1" || !reflect.DeepEqual(observeRequest["resources"], []interface{}{"resource-a"}) {
			t.Fatalf("unrelated update dropped writable observe config: %#v", observeRequest)
		}
	})
	t.Run("state-only UMODEL_ENTITY observe config is not written on update", func(t *testing.T) {
		options := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60},
			map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"},
		)
		options.update = true
		options.proveUpdate = true
		options.proveUpdateConfigFromRaw = true
		options.expectedWriteActions = []string{"CREATE", "PATCH"}
		readOnlyObserveModifier := func(rule map[string]interface{}) {
			rule["observeResourceConfig"] = map[string]interface{}{
				"relationType": "UMODEL_ENTITY", "resources": []interface{}{"resource-a"},
			}
		}
		options.storedRuleModifier = readOnlyObserveModifier
		options.readResponseModifier = readOnlyObserveModifier
		var storedRules []map[string]interface{}
		options.capturedStoredRules = &storedRules
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err != nil || request["action"] != "PATCH" {
			t.Fatalf("state-only observe update failed: request=%#v err=%v", request, err)
		}
		if value, ok := request["observeResourceConfig"]; ok {
			t.Fatalf("state-only UMODEL_ENTITY observe config reached PATCH: %#v", value)
		}
		if len(storedRules) != 1 || !reflect.DeepEqual(storedRules[0]["observeResourceConfig"], map[string]interface{}{
			"relationType": "UMODEL_ENTITY", "resources": []interface{}{"resource-a"},
		}) {
			t.Fatalf("state-only observe config changed after PATCH: %#v", storedRules)
		}
	})
	t.Run("fully omitted observe config is not written on update", func(t *testing.T) {
		options := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60},
			map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"},
		)
		options.update = true
		options.proveUpdate = true
		options.proveUpdateConfigFromRaw = true
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err != nil || request["action"] != "UPDATE" {
			t.Fatalf("omitted observe update failed: request=%#v err=%v", request, err)
		}
		if value, ok := request["observeResourceConfig"]; ok {
			t.Fatalf("omitted observe config reached UPDATE: %#v", value)
		}
	})
	t.Run("omitted resources preserve prior state without replacement", func(t *testing.T) {
		options := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60},
			map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"},
		)
		options.additionalTopValues = map[string]cty.Value{
			"observe_resource_config": cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(observeType, map[string]cty.Value{
				"relation_type": cty.StringVal("ALL"), "resources": cmsAlertRuleV2PublicNativeValue([]interface{}{"resource-a"}),
			})}),
		}
		options.standaloneRead = true
		options.standaloneReadPlan = true
		options.readResponseModifier = func(rule map[string]interface{}) {
			delete(rule["observeResourceConfig"].(map[string]interface{}), "resources")
		}
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, options); err != nil {
			t.Fatalf("omitted resources caused a replacement plan: %v", err)
		}
	})
	t.Run("explicit empty resources remain a real change", func(t *testing.T) {
		options := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60},
			map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"},
		)
		options.additionalTopValues = map[string]cty.Value{
			"observe_resource_config": cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(observeType, map[string]cty.Value{
				"relation_type": cty.StringVal("ALL"), "resources": cmsAlertRuleV2PublicNativeValue([]interface{}{"resource-a"}),
			})}),
		}
		options.standaloneRead = true
		options.standaloneReadPlan = true
		options.readResponseModifier = func(rule map[string]interface{}) {
			rule["observeResourceConfig"].(map[string]interface{})["resources"] = []interface{}{}
		}
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, options); err == nil || !strings.Contains(err.Error(), "requires replacement") {
			t.Fatalf("explicit empty resources were treated as omitted: %v", err)
		}
	})
}

func TestUnitCmsAlertRuleV2RejectsDeprecatedSlsTriggerFields(t *testing.T) {
	schemaResource := sdkv2.Provider().ResourcesMap["alicloud_cms_alert_rule_v2"]
	conditionType := schemaResource.CoreConfigSchema().ImpliedType().AttributeTypes()["condition_config"].ElementType()
	triggerType := conditionType.AttributeTypes()["triggers"].ElementType()
	tests := []struct {
		key         string
		value       cty.Value
		replacement string
	}{
		{key: "match_field", value: cty.StringVal("content"), replacement: "condition"},
		{key: "match_operator", value: cty.StringVal("CONTAINS"), replacement: "condition"},
		{key: "match_value", value: cty.StringVal("error"), replacement: "condition"},
		{key: "count_operator", value: cty.StringVal("GT"), replacement: "count_condition"},
		{key: "count_threshold", value: cty.NumberIntVal(0), replacement: "count_condition"},
	}
	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			triggerValues := map[string]cty.Value{
				"operator": cty.StringVal("HAS_DATA_MATCH_COUNT"), "condition": cty.StringVal("content: error"),
				"count_condition": cty.StringVal("__count__ > 0"), "severity": cty.StringVal("ERROR"),
				tt.key: tt.value,
			}
			trigger := cmsAlertRuleV2PublicNullObject(triggerType, triggerValues)
			options := cmsAlertRuleV2PublicNativeOptions(
				map[string]interface{}{
					"type": "SLS_MULTI_CONDITION", "triggers": []interface{}{},
				},
				map[string]interface{}{"type": "SLS_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"expr": "*", "window": 300}}},
				map[string]interface{}{"type": "SLS", "project": "project", "stores": []interface{}{map[string]interface{}{"store": "store", "store_type": "LOG"}}},
			)
			options.conditionValues["triggers"] = cty.ListVal([]cty.Value{trigger})
			attempts := 0
			options.writeAttempts = &attempts
			_, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
			if err == nil || !strings.Contains(err.Error(), "deprecated and disabled on the SLS write path") || !strings.Contains(err.Error(), tt.replacement) {
				t.Fatalf("deprecated %s was not rejected with replacement %s: %v", tt.key, tt.replacement, err)
			}
			if attempts != 0 {
				t.Fatalf("deprecated %s reached the API %d times", tt.key, attempts)
			}
		})
	}
}

func TestUnitCmsAlertRuleV2ObserveResourceRelationValidation(t *testing.T) {
	schemaResource := sdkv2.Provider().ResourcesMap["alicloud_cms_alert_rule_v2"]
	topType := schemaResource.CoreConfigSchema().ImpliedType()
	observeType := topType.AttributeTypes()["observe_resource_config"].ElementType()
	condition := map[string]interface{}{
		"type": "APM_SIMPLE_CONDITION", "operator": "GT", "aggregate": "AVG", "threshold": float64(1),
	}
	apmQuery := func() map[string]interface{} {
		return map[string]interface{}{
			"type": "APM_MULTI_QUERY", "service_id_list": []interface{}{"service"}, "measure_group_key": "apm.txn",
			"measure_list": []interface{}{map[string]interface{}{"measure_code": "appstat.transaction.rt", "window_secs": 60}},
		}
	}
	optionsFor := func(relation string, datasource map[string]interface{}, query map[string]interface{}) cmsAlertRuleV2PublicApplyOptions {
		options := cmsAlertRuleV2PublicNativeOptions(condition, query, datasource)
		observe := cmsAlertRuleV2PublicNullObject(observeType, map[string]cty.Value{
			"relation_type": cty.StringVal(relation), "resources": cmsAlertRuleV2PublicNativeValue([]interface{}{"service"}),
		})
		options.additionalTopValues["observe_resource_config"] = cty.ListVal([]cty.Value{observe})
		return options
	}
	t.Run("UMODEL_ENTITY is read-only", func(t *testing.T) {
		options := optionsFor("UMODEL_ENTITY", map[string]interface{}{"type": "APM"}, apmQuery())
		attempts := 0
		options.writeAttempts = &attempts
		_, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err == nil || !strings.Contains(err.Error(), "UMODEL_ENTITY is read-only") {
			t.Fatalf("read-only relation was not rejected: %v", err)
		}
		if attempts != 0 {
			t.Fatalf("read-only relation reached the API %d times", attempts)
		}
	})
	t.Run("TAG requires APM multi query", func(t *testing.T) {
		options := optionsFor("TAG", map[string]interface{}{"type": "APM"}, map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"})
		_, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err == nil || !strings.Contains(err.Error(), "query_config.type=APM_MULTI_QUERY") {
			t.Fatalf("TAG with a non-APM query was not rejected: %v", err)
		}
	})
	t.Run("TAG requires APM datasource", func(t *testing.T) {
		options := optionsFor("TAG", map[string]interface{}{"type": "PROMETHEUS"}, apmQuery())
		_, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err == nil || !strings.Contains(err.Error(), "datasource_config.type=APM") {
			t.Fatalf("TAG with a non-APM datasource was not rejected: %v", err)
		}
	})
	t.Run("TAG defers unknown siblings until apply", func(t *testing.T) {
		options := optionsFor("TAG", map[string]interface{}{"type": "APM"}, apmQuery())
		datasourceType := topType.AttributeTypes()["datasource_config"].ElementType()
		options.queryValues["type"] = cty.UnknownVal(cty.String)
		options.additionalTopValues["datasource_config"] = cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(datasourceType, map[string]cty.Value{
			"type": cty.UnknownVal(cty.String),
		})})
		options.resolvedQueryValues = cmsAlertRuleV2PublicNativeMap(apmQuery())
		options.resolvedAdditionalTopValues = map[string]cty.Value{
			"datasource_config": optionsFor("TAG", map[string]interface{}{"type": "APM"}, apmQuery()).additionalTopValues["datasource_config"],
		}
		options.applyResolvedConfig = true
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err != nil {
			t.Fatalf("TAG with unknown-at-plan and resolved-valid siblings failed: %v", err)
		}
		observe := request["observeResourceConfig"].(map[string]interface{})
		if observe["relationType"] != "TAG" {
			t.Fatalf("resolved TAG request was not preserved: %#v", observe)
		}
	})
	t.Run("valid TAG create", func(t *testing.T) {
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, optionsFor("TAG", map[string]interface{}{"type": "APM"}, apmQuery()))
		if err != nil {
			t.Fatalf("valid TAG apply failed: %v", err)
		}
		observe := request["observeResourceConfig"].(map[string]interface{})
		if observe["relationType"] != "TAG" || !reflect.DeepEqual(observe["resources"], []interface{}{"service"}) {
			t.Fatalf("valid TAG request was not preserved: %#v", observe)
		}
	})
}

func TestUnitCmsAlertRuleV2StatePresentRawNullBlocksUpdate(t *testing.T) {
	schemaResource := sdkv2.Provider().ResourcesMap["alicloud_cms_alert_rule_v2"]
	topType := schemaResource.CoreConfigSchema().ImpliedType()
	condition := map[string]interface{}{"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60}
	query := map[string]interface{}{"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0"}
	t.Run("RCA state present but raw parent omitted", func(t *testing.T) {
		rcaType := topType.AttributeTypes()["rca_config"].ElementType()
		options := cmsAlertRuleV2PublicNativeOptions(condition, query)
		options.update = true
		options.proveUpdate = true
		options.proveUpdateConfigFromRaw = true
		rca := cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(rcaType, map[string]cty.Value{
			"enable_rca": cty.True, "digital_employee_name": cty.StringVal("employee"),
		})})
		options.resolvedAdditionalTopValues = map[string]cty.Value{"rca_config": rca}
		options.createAdditionalTopValues = map[string]cty.Value{"rca_config": rca}
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err != nil {
			t.Fatalf("unrelated update with state-present raw-null RCA failed: %v", err)
		}
		if request["action"] != "UPDATE" {
			t.Fatalf("unrelated RCA update did not reach the API: %#v", request)
		}
	})
	t.Run("read-back UMODEL_ENTITY does not block unrelated update", func(t *testing.T) {
		observeType := topType.AttributeTypes()["observe_resource_config"].ElementType()
		options := cmsAlertRuleV2PublicNativeOptions(condition, query)
		options.update = true
		options.proveUpdate = true
		options.proveUpdateConfigFromRaw = true
		options.returnAfterProvenUpdate = true
		options.expectedWriteActions = []string{"CREATE", "PATCH"}
		observe := cty.ListVal([]cty.Value{cmsAlertRuleV2PublicNullObject(observeType, map[string]cty.Value{
			"relation_type": cty.StringVal("CLOUD_INSTANCE"), "resources": cmsAlertRuleV2PublicNativeValue([]interface{}{"resource-a"}),
		})})
		options.resolvedAdditionalTopValues = map[string]cty.Value{"observe_resource_config": observe}
		options.createAdditionalTopValues = map[string]cty.Value{"observe_resource_config": observe}
		readOnlyObserveModifier := func(rule map[string]interface{}) {
			observe, _ := rule["observeResourceConfig"].(map[string]interface{})
			if observe == nil {
				observe = make(map[string]interface{})
				rule["observeResourceConfig"] = observe
			}
			observe["relationType"] = "UMODEL_ENTITY"
		}
		options.storedRuleModifier = readOnlyObserveModifier
		options.readResponseModifier = readOnlyObserveModifier
		var capturedWriteRequests []map[string]interface{}
		var storedRules []map[string]interface{}
		options.capturedWriteRequests = &capturedWriteRequests
		options.capturedStoredRules = &storedRules
		_, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err != nil {
			t.Fatalf("unrelated update with read-back UMODEL_ENTITY failed: %v", err)
		}
		if len(capturedWriteRequests) != 2 {
			t.Fatalf("unrelated observe update emitted an unexpected extra write: %#v", capturedWriteRequests)
		}
		for index, updateRequest := range capturedWriteRequests[1:] {
			if updateRequest["action"] != "PATCH" {
				t.Fatalf("update %d action = %#v, want PATCH", index+1, updateRequest["action"])
			}
			if value, ok := updateRequest["observeResourceConfig"]; ok {
				t.Fatalf("read-only relation was unexpectedly written during update %d: %#v", index+1, value)
			}
		}
		if capturedWriteRequests[1]["displayName"] != "wire-test-updated" {
			t.Fatalf("second request is not the display-name PATCH: %#v", capturedWriteRequests[1])
		}
		if len(storedRules) != 1 {
			t.Fatalf("stored rule count = %d, want 1", len(storedRules))
		}
		storedObserve := storedRules[0]["observeResourceConfig"].(map[string]interface{})
		if storedObserve["relationType"] != "UMODEL_ENTITY" || !reflect.DeepEqual(storedObserve["resources"], []interface{}{"resource-a"}) {
			t.Fatalf("unrelated PATCH changed the read-only observe config: %#v", storedObserve)
		}
	})
	t.Run("SLS query state present but raw parent omitted", func(t *testing.T) {
		queryType := topType.AttributeTypes()["query_config"].ElementType()
		datasourceType := topType.AttributeTypes()["datasource_config"].ElementType()
		conditionType := topType.AttributeTypes()["condition_config"].ElementType()
		options := cmsAlertRuleV2PublicNativeOptions(
			map[string]interface{}{
				"type": "SLS_MULTI_CONDITION", "triggers": []interface{}{map[string]interface{}{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR"}},
			},
			map[string]interface{}{"type": "SLS_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"expr": "*", "start": 0, "end": 300}}},
			map[string]interface{}{"type": "SLS", "project": "project", "stores": []interface{}{map[string]interface{}{"store": "store", "store_type": "LOG"}}},
		)
		options.update = true
		options.proveUpdate = true
		options.proveUpdateConfigFromRaw = true
		queryBlock := cmsAlertRuleV2PublicNullObject(queryType, cmsAlertRuleV2PublicNativeMap(map[string]interface{}{
			"type": "SLS_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"expr": "*", "start": 0, "end": 300}},
		}))
		datasourceBlock := cmsAlertRuleV2PublicNullObject(datasourceType, cmsAlertRuleV2PublicNativeMap(map[string]interface{}{
			"type": "SLS", "project": "project", "stores": []interface{}{map[string]interface{}{"store": "store", "store_type": "LOG"}},
		}))
		conditionBlock := cmsAlertRuleV2PublicNullObject(conditionType, cmsAlertRuleV2PublicNativeMap(map[string]interface{}{
			"type": "SLS_MULTI_CONDITION", "triggers": []interface{}{map[string]interface{}{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR"}},
		}))
		options.resolvedAdditionalTopValues = map[string]cty.Value{
			"query_config":      cty.ListVal([]cty.Value{queryBlock}),
			"datasource_config": cty.ListVal([]cty.Value{datasourceBlock}),
			"condition_config":  cty.ListVal([]cty.Value{conditionBlock}),
		}
		options.createAdditionalTopValues = options.resolvedAdditionalTopValues
		options.additionalTopValues["query_config"] = cty.NullVal(topType.AttributeTypes()["query_config"])
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err != nil {
			t.Fatalf("unrelated update with state-present raw-null SLS query failed: %v", err)
		}
		if request["action"] != "UPDATE" {
			t.Fatalf("SLS query update did not reach the API: %#v", request)
		}
	})
	t.Run("data complete check state present but raw parent omitted", func(t *testing.T) {
		queryType := topType.AttributeTypes()["query_config"].ElementType()
		options := cmsAlertRuleV2PublicNativeOptions(condition, query)
		options.update = true
		options.proveUpdate = true
		options.proveUpdateConfigFromRaw = true
		queryBlock := cmsAlertRuleV2PublicNullObject(queryType, cmsAlertRuleV2PublicNativeMap(map[string]interface{}{
			"type": "PROMETHEUS_SINGLE_QUERY", "expr": "up > 0", "enable_data_complete_check": true,
		}))
		options.resolvedAdditionalTopValues = map[string]cty.Value{
			"query_config": cty.ListVal([]cty.Value{queryBlock}),
		}
		options.createAdditionalTopValues = options.resolvedAdditionalTopValues
		options.additionalTopValues = map[string]cty.Value{
			"query_config": cty.NullVal(topType.AttributeTypes()["query_config"]),
		}
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err != nil {
			t.Fatalf("unrelated update with state-present raw-null data complete check failed: %v", err)
		}
		if request["action"] != "UPDATE" {
			t.Fatalf("data complete check update did not reach the API: %#v", request)
		}
	})
	t.Run("condition state present but raw parent omitted", func(t *testing.T) {
		conditionType := topType.AttributeTypes()["condition_config"].ElementType()
		options := cmsAlertRuleV2PublicNativeOptions(condition, query)
		options.update = true
		options.proveUpdate = true
		options.proveUpdateConfigFromRaw = true
		conditionBlock := cmsAlertRuleV2PublicNullObject(conditionType, cmsAlertRuleV2PublicNativeMap(map[string]interface{}{
			"type": "PROMETHEUS_MULTI_CONDITION", "enable_severity_suppression": true,
			"triggers": []interface{}{map[string]interface{}{"expression_type": "SIMPLE", "query_name": "$A", "operator": "GT", "threshold": float64(1), "severity": "ERROR", "duration_secs": 60}},
		}))
		options.resolvedAdditionalTopValues = map[string]cty.Value{
			"condition_config": cty.ListVal([]cty.Value{conditionBlock}),
		}
		options.createAdditionalTopValues = options.resolvedAdditionalTopValues
		options.additionalTopValues = map[string]cty.Value{
			"condition_config": cty.NullVal(topType.AttributeTypes()["condition_config"]),
		}
		request, err := cmsAlertRuleV2PublicApplyWithOptions(t, options)
		if err != nil {
			t.Fatalf("unrelated update with state-present raw-null condition failed: %v", err)
		}
		if request["action"] != "UPDATE" {
			t.Fatalf("condition update did not reach the API: %#v", request)
		}
	})
	t.Run("unchanged read-back condition does not fail resolved validation", func(t *testing.T) {
		invalidReadBack := map[string]interface{}{
			"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60,
			"no_data_policy": "KEEP_LAST_STATE", "no_data_alert_severity": "WARNING",
		}
		options := cmsAlertRuleV2PublicNativeOptions(invalidReadBack, query)
		options.resolvedConditionValues = cmsAlertRuleV2PublicNativeMap(invalidReadBack)
		options.createConditionValues = cmsAlertRuleV2PublicNativeMap(map[string]interface{}{
			"type": "PROMETHEUS_SIMPLE_CONDITION", "severity": "CRITICAL", "duration_secs": 60, "no_data_policy": "KEEP_LAST_STATE",
		})
		options.update = true
		options.proveUpdate = true
		options.proveUpdateConfigFromRaw = true
		options.readResponseModifier = func(rule map[string]interface{}) {
			condition := rule["conditionConfig"].(map[string]interface{})
			condition["noDataPolicy"] = "KEEP_LAST_STATE"
			condition["noDataAlertSeverity"] = "WARNING"
		}
		var requests []map[string]interface{}
		options.capturedWriteRequests = &requests
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, options); err != nil {
			t.Fatalf("unchanged read-back condition blocked an unrelated update: %v", err)
		}
		if len(requests) < 2 || requests[1]["action"] != "UPDATE" || requests[1]["displayName"] != "wire-test-updated" {
			t.Fatalf("unrelated display-name update did not reach UPDATE: %#v", requests)
		}
	})
	t.Run("unchanged read-back query does not fail resolved validation", func(t *testing.T) {
		condition := map[string]interface{}{
			"type":     "SLS_MULTI_CONDITION",
			"triggers": []interface{}{map[string]interface{}{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR"}},
		}
		invalidReadBack := map[string]interface{}{"type": "SLS_MULTI_QUERY", "queries": []interface{}{}}
		datasource := map[string]interface{}{"type": "SLS", "project": "project", "stores": []interface{}{map[string]interface{}{"store": "store", "store_type": "LOG"}}}
		options := cmsAlertRuleV2PublicNativeOptions(condition, invalidReadBack, datasource)
		options.resolvedQueryValues = cmsAlertRuleV2PublicNativeMap(invalidReadBack)
		options.createQueryValues = cmsAlertRuleV2PublicNativeMap(map[string]interface{}{
			"type": "SLS_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"expr": "*", "start": 0, "end": 300}},
		})
		options.update = true
		options.proveUpdate = true
		options.proveUpdateConfigFromRaw = true
		options.readResponseModifier = func(rule map[string]interface{}) {
			rule["queryConfig"].(map[string]interface{})["queries"] = []interface{}{}
		}
		var requests []map[string]interface{}
		options.capturedWriteRequests = &requests
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, options); err != nil {
			t.Fatalf("unchanged read-back query blocked an unrelated update: %v", err)
		}
		if len(requests) < 2 || requests[1]["action"] != "UPDATE" || requests[1]["displayName"] != "wire-test-updated" {
			t.Fatalf("unrelated display-name update did not reach UPDATE: %#v", requests)
		}
	})
	t.Run("unchanged read-back datasource does not fail resolved validation", func(t *testing.T) {
		condition := map[string]interface{}{
			"type":     "SLS_MULTI_CONDITION",
			"triggers": []interface{}{map[string]interface{}{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR"}},
		}
		query := map[string]interface{}{"type": "SLS_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"expr": "*", "start": 0, "end": 300}}}
		invalidReadBack := map[string]interface{}{"type": "SLS", "project": "", "stores": []interface{}{}}
		options := cmsAlertRuleV2PublicNativeOptions(condition, query, invalidReadBack)
		options.resolvedAdditionalTopValues = options.additionalTopValues
		validCreate := cmsAlertRuleV2PublicNativeOptions(condition, query, map[string]interface{}{
			"type": "SLS", "project": "project", "stores": []interface{}{map[string]interface{}{"store": "store", "store_type": "LOG"}},
		})
		options.createAdditionalTopValues = validCreate.additionalTopValues
		options.update = true
		options.proveUpdate = true
		options.proveUpdateConfigFromRaw = true
		options.readResponseModifier = func(rule map[string]interface{}) {
			datasource := rule["datasourceConfig"].(map[string]interface{})
			delete(datasource, "project")
			delete(datasource, "stores")
		}
		var requests []map[string]interface{}
		options.capturedWriteRequests = &requests
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, options); err != nil {
			t.Fatalf("unchanged read-back datasource blocked an unrelated update: %v", err)
		}
		if len(requests) < 2 || requests[1]["action"] != "UPDATE" || requests[1]["displayName"] != "wire-test-updated" {
			t.Fatalf("unrelated display-name update did not reach UPDATE: %#v", requests)
		}
	})
	t.Run("raw-null datasource parent preserves legacy state during unrelated update", func(t *testing.T) {
		condition := map[string]interface{}{
			"type":     "SLS_MULTI_CONDITION",
			"triggers": []interface{}{map[string]interface{}{"operator": "HAS_DATA_MATCH_COUNT", "condition": "content: error", "count_condition": "__count__ > 0", "severity": "ERROR"}},
		}
		query := map[string]interface{}{"type": "SLS_MULTI_QUERY", "queries": []interface{}{map[string]interface{}{"expr": "*", "start": 0, "end": 300}}}
		invalidReadBack := map[string]interface{}{"type": "SLS", "project": "", "stores": []interface{}{}}
		stateOptions := cmsAlertRuleV2PublicNativeOptions(condition, query, invalidReadBack)
		validCreate := cmsAlertRuleV2PublicNativeOptions(condition, query, map[string]interface{}{
			"type": "SLS", "project": "project", "stores": []interface{}{map[string]interface{}{"store": "store", "store_type": "LOG"}},
		})
		options := cmsAlertRuleV2PublicNativeOptions(condition, query)
		options.additionalTopValues = map[string]cty.Value{
			"datasource_config": cty.NullVal(topType.AttributeTypes()["datasource_config"]),
		}
		options.resolvedAdditionalTopValues = stateOptions.additionalTopValues
		options.createAdditionalTopValues = validCreate.additionalTopValues
		options.update = true
		options.proveUpdate = true
		options.proveUpdateConfigFromRaw = true
		options.readResponseModifier = func(rule map[string]interface{}) {
			datasource := rule["datasourceConfig"].(map[string]interface{})
			delete(datasource, "project")
			delete(datasource, "stores")
		}
		var requests []map[string]interface{}
		options.capturedWriteRequests = &requests
		if _, err := cmsAlertRuleV2PublicApplyWithOptions(t, options); err != nil {
			t.Fatalf("raw-null legacy datasource blocked display-name update: %v", err)
		}
		if len(requests) < 2 || requests[1]["action"] != "UPDATE" || requests[1]["displayName"] != "wire-test-updated" {
			t.Fatalf("raw-null legacy datasource did not reach target UPDATE: %#v", requests)
		}
	})
}
