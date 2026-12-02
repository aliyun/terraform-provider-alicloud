// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package cloudmonitorservice_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudCmsAlertRulesV2DataSource(t *testing.T) {
	rand := tfacctest.RandIntRange(1000000, 9999999)

	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCmsAlertRulesV2SourceConfig(rand, map[string]string{
			"ids": `["${alicloud_cms_alert_rule_v2.default.id}"]`,
		}),
		FakeConfig: testAccCheckAlicloudCmsAlertRulesV2SourceConfig(rand, map[string]string{
			"ids": `["${alicloud_cms_alert_rule_v2.default.id}_fake"]`,
		}),
	}

	WorkspaceConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCmsAlertRulesV2SourceConfig(rand, map[string]string{
			"ids":       `["${alicloud_cms_alert_rule_v2.default.id}"]`,
			"workspace": `alicloud_cms_workspace.default.id`,
		}),
		FakeConfig: testAccCheckAlicloudCmsAlertRulesV2SourceConfig(rand, map[string]string{
			"ids":       `["${alicloud_cms_alert_rule_v2.default.id}_fake"]`,
			"workspace": `alicloud_cms_workspace.default.id`,
		}),
	}

	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCmsAlertRulesV2SourceConfig(rand, map[string]string{
			"ids":       `["${alicloud_cms_alert_rule_v2.default.id}"]`,
			"workspace": `alicloud_cms_workspace.default.id`,
		}),
		FakeConfig: testAccCheckAlicloudCmsAlertRulesV2SourceConfig(rand, map[string]string{
			"ids":       `["${alicloud_cms_alert_rule_v2.default.id}_fake"]`,
			"workspace": `alicloud_cms_workspace.default.id`,
		}),
	}

	existCheck := acctest.ResourceAttrInit(CmsAlertRulesV2CheckInfo.ResourceId, existCmsAlertRulesV2MapFunc(rand)).ResourceAttrMapUpdateSet()
	fakeCheck := acctest.ResourceAttrInit(CmsAlertRulesV2CheckInfo.ResourceId, fakeCmsAlertRulesV2MapFunc(rand)).ResourceAttrMapUpdateSet()
	steps := make([]resource.TestStep, 0, 18)
	for _, conf := range []acctest.DataSourceTestAccConfig{idsConf, WorkspaceConf, allConf} {
		for _, step := range []resource.TestStep{
			{Config: conf.ExistConfig, Check: existCheck(conf.ExistChangMap)},
			{Config: conf.FakeConfig, Check: fakeCheck(conf.FakeChangMap)},
		} {
			steps = append(steps,
				step,
				resource.TestStep{ResourceName: "alicloud_cms_alert_rule_v2.default", ImportState: true, ImportStateVerify: true},
				resource.TestStep{Config: step.Config, PlanOnly: true},
			)
		}
	}
	steps = append([]resource.TestStep{{
		Config: testAccCmsAlertRuleV2CommonDependence(fmt.Sprintf("tf-testacc%d", rand)),
		Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
	}}, steps...)
	steps = append(steps, resource.TestStep{
		Config:    allConf.FakeConfig,
		PlanOnly:  true,
		PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t),
	})
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2AdditionalCheckDestroy,
		Steps:                    steps,
	})
}

var existCmsAlertRulesV2MapFunc = func(rand int) map[string]string {
	return map[string]string{
		"rules.#":                                         "1",
		"rules.0.created_at":                              acctest.CHECKSET,
		"rules.0.observe_resource_type":                   acctest.CHECKSET,
		"rules.0.datasource_type":                         acctest.CHECKSET,
		"rules.0.datasource_config.#":                     acctest.CHECKSET,
		"rules.0.display_name":                            acctest.CHECKSET,
		"rules.0.notify_config.#":                         acctest.CHECKSET,
		"rules.0.status":                                  acctest.CHECKSET,
		"rules.0.observe_resource_global_scope":           acctest.CHECKSET,
		"rules.0.action_integration_config.#":             acctest.CHECKSET,
		"rules.0.severity_levels":                         acctest.CHECKSET,
		"rules.0.query_config.#":                          acctest.CHECKSET,
		"rules.0.enabled":                                 acctest.CHECKSET,
		"rules.0.alert_rule_v2_id":                        acctest.CHECKSET,
		"rules.0.updated_at":                              acctest.CHECKSET,
		"rules.0.content_template":                        acctest.CHECKSET,
		"rules.0.schedule_config.#":                       acctest.CHECKSET,
		"rules.0.arms_integration_config.#":               acctest.CHECKSET,
		"rules.0.condition_config.#":                      acctest.CHECKSET,
		"rules.0.observe_resource_config.#":               "1",
		"rules.0.observe_resource_config.0.relation_type": "ALL",
		"rules.0.observe_resource_config.0.resources.#":   "0",
		"rules.0.query_config.0.entity_domain":            "apm",
		"rules.0.query_config.0.entity_type":              "apm.service",
		"rules.0.rca_config.#":                            "1",
		"rules.0.rca_config.0.enable_rca":                 "false",
		"rules.0.rca_config.0.digital_employee_name":      "employee-a",
		"rules.0.query_config.0.label_filters.0.name":     "app",
		"rules.0.query_config.0.label_filters.1.name":     "env",
		"rules.0.query_config.0.window_secs":              "60",
		"rules.0.query_config.0.aggregate":                "AVG",
		"rules.0.workspace":                               acctest.CHECKSET,
	}
}

var fakeCmsAlertRulesV2MapFunc = func(rand int) map[string]string {
	return map[string]string{
		"rules.#": "0",
	}
}

var CmsAlertRulesV2CheckInfo = acctest.DataSourceAttr{
	ResourceId:   "data.alicloud_cms_alert_rules_v2.default",
	ExistMapFunc: existCmsAlertRulesV2MapFunc,
	FakeMapFunc:  fakeCmsAlertRulesV2MapFunc,
}

func testAccCheckAlicloudCmsAlertRulesV2SourceConfig(rand int, attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}
	config := fmt.Sprintf(`
variable "name" {
	default = "tf-testacc%d"
}

%s

resource "alicloud_cms_alert_rule_v2" "default" {
  content_template = "umodel test alert on $${metric}"
  schedule_config {
    type          = "FIXED"
    interval_secs = "60"
  }
  datasource_config {
    type = "UMODEL"
  }
  action_integration_config {
    enabled = false
  }
  arms_integration_config {
    enabled = false
  }
  query_config {
    entity_type   = "apm.service"
    type          = "UMODEL_METRICSET_QUERY"
    entity_domain = "apm"
    metric        = "request_count"
    window_secs   = 60
    aggregate     = "AVG"
    label_filters {
      operator = "="
      value    = "web-server"
      name     = "app"
    }
    label_filters {
      operator = "="
      value    = "production"
      name     = "env"
    }
    metric_set = "apm.metric.apm.service"
  }
  display_name = "regression-umodel-10"
  enabled      = true
  notify_config {
    type = "DIRECT_NOTIFY"
    channels {
      type        = "GROUP"
      identifiers = [var.cms_notification_group_id]
    }
  }
  condition_config {
    operator      = "GT"
    type          = "UMODEL_METRICSET_CONDITION"
    severity      = "CRITICAL"
    duration_secs = "60"
    threshold     = 90
  }
  observe_resource_config {
    relation_type = "ALL"
    resources     = []
  }
  rca_config {
    enable_rca            = false
    digital_employee_name = "employee-a"
  }
  workspace = alicloud_cms_workspace.default.id
}

data "alicloud_cms_alert_rules_v2" "default" {
%s
}
`, rand, testAccCmsAlertRuleV2CommonDependencies(), strings.Join(pairs, "\n   "))
	return config
}

func TestUnitCmsAlertRulesV2SourceConfigUsesFixtureRegion(t *testing.T) {
	config := testAccCheckAlicloudCmsAlertRulesV2SourceConfig(123456, map[string]string{})
	if strings.Contains(config, "%!s(") {
		t.Fatalf("generated Data Source config contains a formatting error: %s", config)
	}
	if !strings.Contains(config, `region = "cn-shanghai"`) {
		t.Fatalf("generated Data Source config does not use cn-shanghai")
	}
	if !strings.Contains(config, `cms = "`+testAccCmsAlertRuleV2CmsEndpoint+`"`) {
		t.Fatalf("generated Data Source config does not pin the Shanghai CMS endpoint")
	}
}

func TestAccAliCloudCmsAlertRulesV2DataSourcePrometheusNoData(t *testing.T) {
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	query := `
  query_config {
    type = "PROMETHEUS_SINGLE_QUERY"
    expr = "sum(rate(http_requests_total[5m])) > 1"
  }
`
	condition := `
  condition_config {
    type                   = "PROMETHEUS_SIMPLE_CONDITION"
    severity               = "CRITICAL"
    duration_secs          = 60
    no_data_policy         = "NO_DATA_TO_ALERT"
    no_data_alert_severity = "WARNING"
  }
`
	config := testAccCmsAlertRuleV2AdditionalConfig(name, testAccCmsAlertRuleV2PrometheusInstanceDependencies, `  datasource_config {
    type        = "PROMETHEUS"
    instance_id = alicloud_cms_prometheus_instance.default.id
  }`, query, condition, "", "") + `
data "alicloud_cms_alert_rules_v2" "default" {
  ids = [alicloud_cms_alert_rule_v2.default.id]
}
`
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2AdditionalCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.no_data_policy", "NO_DATA_TO_ALERT"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.no_data_alert_severity", "WARNING"),
				),
			},
			{ResourceName: "alicloud_cms_alert_rule_v2.default", ImportState: true, ImportStateVerify: true},
			{Config: config, PlanOnly: true, PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t)},
		},
	})
}

func TestAccAliCloudCmsAlertRulesV2DataSourceApmAppendZero(t *testing.T) {
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	condition := `
  condition_config {
    type                 = "APM_SIMPLE_CONDITION"
    operator             = "GT"
    aggregate            = "SUM"
    no_data_policy       = "APPEND_VALUE"
    no_data_append_value = 0
    threshold_list {
      severity  = "CRITICAL"
      threshold = 1000
    }
  }
`
	config := testAccCmsAlertRuleV2ApmAdditionalConfig(name, "", `  datasource_config { type = "APM" }`, testAccCmsAlertRuleV2ApmQuery, condition, "", "") + `
data "alicloud_cms_alert_rules_v2" "default" {
  ids = [alicloud_cms_alert_rule_v2.default.id]
}
`
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccCmsAlertRuleV2PrepareApmServices(t, name)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2AdditionalCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.no_data_policy", "APPEND_VALUE"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.no_data_append_value", "0"),
				),
			},
			{ResourceName: "alicloud_cms_alert_rule_v2.default", ImportState: true, ImportStateVerify: true},
			{Config: config, PlanOnly: true, PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t)},
		},
	})
}

const testAccCmsAlertRulesV2ReadTarget = `
data "alicloud_cms_alert_rules_v2" "default" {
  ids = [alicloud_cms_alert_rule_v2.default.id]
}
`

func testAccCmsAlertRulesV2AdditionalDataSourceRun(t *testing.T, name, config string, checks ...resource.TestCheckFunc) {
	t.Helper()
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2AdditionalCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{Config: config, Check: resource.ComposeTestCheckFunc(checks...)},
			{ResourceName: "alicloud_cms_alert_rule_v2.default", ImportState: true, ImportStateVerify: true},
			{Config: config, PlanOnly: true, PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t)},
		},
	})
}

func TestAccAliCloudCmsAlertRulesV2DataSourceUmodelRange(t *testing.T) {
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	condition := `
  condition_config {
    type          = "UMODEL_METRICSET_CONDITION"
    operator      = "IN_RANGE"
    severity      = "CRITICAL"
    duration_secs = 60
    min           = 1
    max           = 90
  }
`
	dependencies := `
resource "alicloud_cms_monitor_group" "default" {
  monitor_group_name = var.name
}
`
	observe := `
  observe_resource_config {
    relation_type    = "GROUP_V1"
    resources        = [alicloud_cms_monitor_group.default.id]
    entity_domain = "apm"
    entity_type   = "apm.service"
  }
`
	config := testAccCmsAlertRuleV2AdditionalConfig(name, dependencies, `  datasource_config { type = "UMODEL" }`, testAccCmsAlertRuleV2MetricQuery, condition, observe, "") + testAccCmsAlertRulesV2ReadTarget
	testAccCmsAlertRulesV2AdditionalDataSourceRun(t, name, config,
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.#", "1"),
		resource.TestCheckResourceAttrPair("data.alicloud_cms_alert_rules_v2.default", "rules.0.alert_rule_v2_id", "alicloud_cms_alert_rule_v2.default", "id"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.operator", "IN_RANGE"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.min", "1"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.max", "90"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.observe_resource_config.0.relation_type", "GROUP_V1"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.observe_resource_config.0.entity_domain", "apm"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.observe_resource_config.0.entity_type", "apm.service"),
	)
}

func TestAccAliCloudCmsAlertRulesV2DataSourceUmodelDynamicBaseline(t *testing.T) {
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	condition := `
  condition_config {
    type            = "UMODEL_METRICSET_CONDITION"
    operator        = "OUT_OF_BAND"
    severity        = "CRITICAL"
    duration_secs   = 60
    sensitivity     = "MEDIUM"
    baseline_period = "DAILY"
    abs_deviation   = 1.5
  }
`
	config := testAccCmsAlertRuleV2AdditionalConfig(name, "", `  datasource_config { type = "UMODEL" }`, testAccCmsAlertRuleV2MetricQuery, condition, "", "") + testAccCmsAlertRulesV2ReadTarget
	testAccCmsAlertRulesV2AdditionalDataSourceRun(t, name, config,
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.#", "1"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.operator", "OUT_OF_BAND"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.sensitivity", "MEDIUM"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.baseline_period", "DAILY"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.abs_deviation", "1.5"),
	)
}

func TestAccAliCloudCmsAlertRulesV2DataSourcePrometheusMulti(t *testing.T) {
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	query := `
  query_config {
    type = "PROMETHEUS_MULTI_QUERY"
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
	condition := `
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
  }
`
	config := testAccCmsAlertRuleV2AdditionalConfig(name, testAccCmsAlertRuleV2PrometheusInstanceDependencies, `  datasource_config {
    type        = "PROMETHEUS"
    instance_id = alicloud_cms_prometheus_instance.default.id
  }`, query, condition, "", "") + testAccCmsAlertRulesV2ReadTarget
	testAccCmsAlertRulesV2AdditionalDataSourceRun(t, name, config,
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.#", "1"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.type", "PROMETHEUS_MULTI_QUERY"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.queries.0.name", "$A"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.queries.1.expr", "rate(http_requests_total[5m])"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.enable_severity_suppression", "true"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.0.expression_type", "SIMPLE"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.0.query_name", "$A"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.0.operator", "GT"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.0.threshold", "0"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.0.duration_secs", "60"),
	)
}

func TestAccAliCloudCmsAlertRulesV2DataSourceUmodelMulti(t *testing.T) {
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
	condition := `
  condition_config {
    type          = "UMODEL_METRICSET_MULTI_CONDITION"
    duration_secs = 60
    triggers {
      expression_type = "COMPOSITE"
      logic_operator  = "OR"
      severity        = "CRITICAL"
      conditions {
        query_name = "$A"
        operator   = "IN_RANGE"
        min        = 1
        max        = 90
      }
      conditions {
        query_name      = "$B"
        operator        = "OUT_OF_BAND"
        sensitivity     = "MEDIUM"
        baseline_period = "DAILY"
        abs_deviation   = 0.5
      }
    }
    triggers {
      expression_type = "SIMPLE"
      query_name      = "$A"
      operator        = "IN_RANGE"
      min             = 1
      max             = 90
      duration_secs   = 60
      severity        = "WARNING"
    }
  }
`
	config := testAccCmsAlertRuleV2AdditionalConfig(name, "", `  datasource_config { type = "UMODEL" }`, query, condition, "", "") + testAccCmsAlertRulesV2ReadTarget
	testAccCmsAlertRulesV2AdditionalDataSourceRun(t, name, config,
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.#", "1"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.queries.0.metric_set", "apm.metric.apm.service"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.queries.0.metric", "request_count"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.queries.0.label_filters.0.name", "env"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.queries.0.label_filters.0.operator", "="),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.queries.0.label_filters.0.value", "prod"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.0.expression_type", "COMPOSITE"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.0.logic_operator", "OR"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.0.conditions.0.query_name", "$A"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.0.conditions.0.expression_type", "SIMPLE"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.0.conditions.0.operator", "IN_RANGE"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.0.conditions.0.min", "1"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.0.conditions.0.max", "90"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.0.conditions.1.sensitivity", "MEDIUM"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.0.conditions.1.abs_deviation", "0.5"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.0.conditions.1.baseline_period", "DAILY"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.1.expression_type", "SIMPLE"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.1.operator", "IN_RANGE"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.1.min", "1"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.1.max", "90"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.1.duration_secs", "60"),
	)
}

func TestAccAliCloudCmsAlertRulesV2DataSourceUmodelLogSet(t *testing.T) {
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
	config := testAccCmsAlertRuleV2AdditionalConfig(name, "", `  datasource_config { type = "UMODEL" }`, query, condition, "", "") + testAccCmsAlertRulesV2ReadTarget
	testAccCmsAlertRulesV2AdditionalDataSourceRun(t, name, config,
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.#", "1"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.log_set", "terraform-logset"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.window_secs", "60"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.offset_secs", "30"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.match_operator", "CONTAINS"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.match_field", "content"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.match_value", "error"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.count_operator", "GT"),
		resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.count_threshold", "0"),
	)
}

func TestAccAliCloudCmsAlertRulesV2DataSourceSlsAttributes(t *testing.T) {
	name := fmt.Sprintf("tfacccms%d", tfacctest.RandIntRange(10000, 99999))
	queries := `
    queries {
      expr      = "*"
      time_unit = "minute"
      start     = 0
      end       = 600
    }
    queries {
      expr      = "status: 500"
      time_unit = "minute"
      window    = 300
    }
`
	joinings := `
    joinings {
      type = "InnerJoin"
      conditions {
        lhs_field = "$0.id"
        rhs_field = "$1.id"
        operator  = "=="
      }
    }
`
	triggers := `
    alert_count = 2
    triggers {
      operator        = "HAS_DATA_MATCH_COUNT"
      condition       = "content: error"
      count_condition = "__count__ > 0"
      severity        = "ERROR"
    }
`
	config := testAccCmsAlertRuleV2SlsOrderConfig(name, queries, joinings, triggers, "")
	config = strings.Replace(config, `group_type = "none"`, "group_type = \"custom\"\n    group_field_list = [\"hostName\", \"content\"]", 1) + `
data "alicloud_cms_alert_rules_v2" "default" {
  ids = [alicloud_cms_alert_rule_v2.default.id]
}
`
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCmsAlertRuleV2AdditionalCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertRuleV2CommonDependence(name),
				Check:  testAccCmsAlertRuleV2PrepareNotificationTargets(t),
			},
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.datasource_config.0.stores.#", "1"),
					resource.TestCheckResourceAttrPair("data.alicloud_cms_alert_rules_v2.default", "rules.0.datasource_config.0.project", "alicloud_log_project.default", "name"),
					resource.TestCheckResourceAttrPair("data.alicloud_cms_alert_rules_v2.default", "rules.0.datasource_config.0.stores.0.store", "alicloud_log_store.a", "name"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.datasource_config.0.stores.0.store_type", "LOG"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.group_type", "custom"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.group_field_list.0", "hostName"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.group_field_list.1", "content"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.queries.0.expr", "*"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.queries.0.time_unit", "minute"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.queries.1.expr", "status: 500"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.queries.1.time_unit", "minute"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.queries.0.start", "0"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.queries.0.end", "600"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.queries.1.window", "300"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.joinings.0.type", "InnerJoin"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.joinings.0.conditions.0.lhs_field", "$0.id"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.joinings.0.conditions.0.rhs_field", "$1.id"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.query_config.0.joinings.0.conditions.0.operator", "=="),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.no_data_alert_level", "WARNING"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.alert_count", "2"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.0.operator", "HAS_DATA_MATCH_COUNT"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.0.severity", "ERROR"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.0.condition", "content: error"),
					resource.TestCheckResourceAttr("data.alicloud_cms_alert_rules_v2.default", "rules.0.condition_config.0.triggers.0.count_condition", "__count__ > 0"),
				),
			},
			{ResourceName: "alicloud_cms_alert_rule_v2.default", ImportState: true, ImportStateVerify: true},
			{Config: config, PlanOnly: true, PreConfig: testAccCmsAlertRuleV2CleanupNotificationTargets(t)},
		},
	})
}
