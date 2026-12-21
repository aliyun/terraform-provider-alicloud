package sls_test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	sls "github.com/aliyun/aliyun-log-go-sdk"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	dashboardResourceId         = "alicloud_sls_dashboard.default"
	dashboardDescriptionOmitted = "__OMIT__"
)

func TestAccAliCloudSlsDashboard_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(100000, 999999)
	projectName := fmt.Sprintf("tf-testacc-sls-dashboard-%d", rand)
	dashboardName := fmt.Sprintf("dashboard%d", rand)
	displayName := fmt.Sprintf("dashboard-display-%d", rand)
	updatedDisplayName := fmt.Sprintf("dashboard-display-updated-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.SlsTestRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckDashboardDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccDashboardBasicConfig(projectName, dashboardName, displayName, dashboardDescriptionOmitted, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(dashboardResourceId, "id"),
					resource.TestCheckResourceAttrPair(dashboardResourceId, "project_name", "alicloud_log_project.default", "project_name"),
					resource.TestCheckResourceAttr(dashboardResourceId, "dashboard_name", dashboardName),
					resource.TestCheckResourceAttr(dashboardResourceId, "display_name", displayName),
					resource.TestCheckResourceAttr(dashboardResourceId, "charts.#", "0"),
				),
			},
			{
				ResourceName:      dashboardResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(dashboardResourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: testAccDashboardBasicConfig(projectName, dashboardName, updatedDisplayName, "updated description", `  charts {
    title   = "basic-chart-updated"
    type    = "map"
    search  = jsonencode({
      logstore = "example-logstore"
      query    = "* | select count(*) as total where total > 0"
      start    = "-2h"
      end      = "now"
    })
    display = jsonencode({
      xAxis  = ["time"]
      yAxis  = ["total"]
      xPos   = 1
      yPos   = 1
      width  = 12
      height = 8
    })
    action  = jsonencode({
      type = "drilldown"
    })
  }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dashboardResourceId, "display_name", updatedDisplayName),
					resource.TestCheckResourceAttr(dashboardResourceId, "description", "updated description"),
					resource.TestCheckResourceAttr(dashboardResourceId, "charts.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(dashboardResourceId, "charts.*", map[string]string{
						"title": "basic-chart-updated",
						"type":  "map",
					}),
				),
			},
			{
				ResourceName:      dashboardResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudSlsDashboard_complete(t *testing.T) {
	rand := tfacctest.RandIntRange(100000, 999999)
	projectName := fmt.Sprintf("tf-testacc-sls-dashboard-full-%d", rand)
	dashboardName := fmt.Sprintf("dashboard-full-%d", rand)
	displayName := fmt.Sprintf("dashboard-full-display-%d", rand)
	updatedDisplayName := fmt.Sprintf("dashboard-full-display-updated-%d", rand)
	finalCharts := `  charts {
    title   = "complete-chart-four"
    type    = "linepro"
    search  = jsonencode({
      logstore = "example-logstore"
      query    = "* | select count(*) as count"
      start    = "-1h"
      end      = "now"
    })
    display = jsonencode({
      xAxis  = ["time"]
      yAxis  = ["count"]
      xPos   = 0
      yPos   = 0
      width  = 10
      height = 8
    })
    action  = jsonencode({
      type = "drilldown"
    })
  }`
	semanticCharts := `  charts {
    title   = "complete-chart-three"
    type    = "linepro"
    search  = jsonencode({})
    display = jsonencode({})
    action  = jsonencode({})
  }

  charts {
    title   = "complete-chart-five"
    type    = "map"
    search  = jsonencode({})
    display = jsonencode({
      xPos = 0
    })
    action  = jsonencode({})
  }`

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.SlsTestRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckDashboardDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccDashboardCompleteConfig(projectName, dashboardName, displayName, "initial description", `  attribute = {
    type  = "grid"
    theme = "dark"
  }
`, `  charts {
    title   = "complete-chart-one"
    type    = "linepro"
    search  = jsonencode({
      logstore = "example-logstore"
      query    = "* | select count(*) as count"
      start    = "-1h"
      end      = "now"
    })
    display = jsonencode({
      xAxis  = ["time"]
      yAxis  = ["count"]
      xPos   = 0
      yPos   = 0
      width  = 10
      height = 8
    })
    action  = jsonencode({
      type = "drilldown"
    })
  }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(dashboardResourceId, "id"),
					resource.TestCheckResourceAttr(dashboardResourceId, "display_name", displayName),
					resource.TestCheckResourceAttr(dashboardResourceId, "description", "initial description"),
					resource.TestCheckResourceAttr(dashboardResourceId, "attribute.type", "grid"),
					resource.TestCheckResourceAttr(dashboardResourceId, "attribute.theme", "dark"),
					resource.TestCheckResourceAttr(dashboardResourceId, "charts.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(dashboardResourceId, "charts.*", map[string]string{
						"title": "complete-chart-one",
						"type":  "linepro",
					}),
				),
			},
			{
				ResourceName:      dashboardResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(dashboardResourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: testAccDashboardCompleteConfig(projectName, dashboardName, updatedDisplayName, "updated description", `  attribute = {
    type  = "free"
    theme = "light"
  }
`, `  charts {
    title   = "complete-chart-two"
    type    = "map"
    search  = jsonencode({
      logstore = "example-logstore"
      query    = "* | select count(*) as total where total > 0"
      start    = "-2h"
      end      = "now"
    })
    display = jsonencode({
      xAxis  = ["time"]
      yAxis  = ["total"]
      xPos   = 1
      yPos   = 2
      width  = 12
      height = 9
    })
    action  = jsonencode({
      type = "redirect"
    })
  }

  charts {
    title   = "complete-chart-three"
    type    = "linepro"
    search  = jsonencode({})
    display = jsonencode({})
    action  = jsonencode({})
  }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dashboardResourceId, "display_name", updatedDisplayName),
					resource.TestCheckResourceAttr(dashboardResourceId, "description", "updated description"),
					resource.TestCheckResourceAttr(dashboardResourceId, "attribute.type", "free"),
					resource.TestCheckResourceAttr(dashboardResourceId, "attribute.theme", "light"),
					resource.TestCheckResourceAttr(dashboardResourceId, "charts.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(dashboardResourceId, "charts.*", map[string]string{
						"title": "complete-chart-two",
						"type":  "map",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(dashboardResourceId, "charts.*", map[string]string{
						"title":   "complete-chart-three",
						"type":    "linepro",
						"search":  "{}",
						"display": "{}",
						"action":  "{}",
					}),
				),
			},
			{
				ResourceName:      dashboardResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(dashboardResourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: testAccDashboardCompleteConfig(projectName, dashboardName, updatedDisplayName, "updated description", `  attribute = {
    type  = "free"
    theme = "light"
  }
`, semanticCharts),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dashboardResourceId, "charts.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(dashboardResourceId, "charts.*", map[string]string{
						"title":   "complete-chart-three",
						"type":    "linepro",
						"search":  "{}",
						"display": "{}",
						"action":  "{}",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(dashboardResourceId, "charts.*", map[string]string{
						"title":   "complete-chart-five",
						"type":    "map",
						"search":  "{}",
						"display": `{"xPos":0}`,
						"action":  "{}",
					}),
				),
			},
			{
				ResourceName:            dashboardResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"charts"},
				ImportStateCheck: testAccCheckDashboardImportedCharts(map[string]map[string]string{
					"complete-chart-three": {
						"type":    "linepro",
						"search":  "{}",
						"display": "{}",
						"action":  "{}",
					},
					"complete-chart-five": {
						"type":    "map",
						"search":  "{}",
						"display": "{}",
						"action":  "{}",
					},
				}),
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(dashboardResourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: testAccDashboardCompleteConfig(projectName, dashboardName, updatedDisplayName, "restored description", "", finalCharts),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckTypeSetElemNestedAttrs(dashboardResourceId, "charts.*", map[string]string{
						"title": "complete-chart-four",
						"type":  "linepro",
					}),
					resource.TestCheckResourceAttr(dashboardResourceId, "description", "restored description"),
					resource.TestCheckResourceAttr(dashboardResourceId, "attribute.type", "free"),
				),
			},
			{
				ResourceName:      dashboardResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(dashboardResourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: testAccDashboardCompleteConfig(projectName, dashboardName, updatedDisplayName, dashboardDescriptionOmitted, "", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dashboardResourceId, "charts.#", "0"),
					resource.TestCheckResourceAttr(dashboardResourceId, "description", "restored description"),
				),
			},
			{
				ResourceName:      dashboardResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(dashboardResourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: testAccDashboardCompleteConfig(projectName, dashboardName, updatedDisplayName, "", "", finalCharts),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dashboardResourceId, "display_name", updatedDisplayName),
					resource.TestCheckResourceAttr(dashboardResourceId, "description", ""),
					resource.TestCheckTypeSetElemNestedAttrs(dashboardResourceId, "charts.*", map[string]string{
						"title": "complete-chart-four",
						"type":  "linepro",
					}),
				),
			},
			{
				ResourceName:      dashboardResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudSlsDashboard_complete_existing(t *testing.T) {
	rand := tfacctest.RandIntRange(100000, 999999)
	projectName := fmt.Sprintf("tf-testacc-sls-dashboard-exist-%d", rand)
	dashboardName := fmt.Sprintf("dashboard-exist-%d", rand)
	displayName := fmt.Sprintf("dashboard-exist-display-%d", rand)
	updatedDisplayName := fmt.Sprintf("dashboard-exist-display-updated-%d", rand)
	charts := `  charts {
    title   = "existing-chart"
    type    = "linepro"
    search  = jsonencode({
      logstore = "example-logstore"
      query    = "* | select count(*) as count"
      start    = "-1h"
      end      = "now"
    })
    display = jsonencode({
      xAxis  = ["time"]
      yAxis  = ["count"]
      xPos   = 0
      yPos   = 0
      width  = 10
      height = 8
    })
    action  = jsonencode({})
  }`
	attributeStrings := `  attribute = {
    num  = "1"
    flag = "true"
    obj  = "{\"k\":\"x\"}"
    arr  = "[1,2]"
  }
`

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.SlsTestRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckDashboardDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccDashboardProjectConfig(projectName),
			},
			{
				PreConfig: func() {
					testAccCreateDashboardOutOfBand(t, projectName, dashboardName, "preexisting-display")
				},
				Config:      testAccDashboardCompleteConfig(projectName, dashboardName, displayName, dashboardDescriptionOmitted, "", charts),
				ExpectError: regexp.MustCompile(`already exists`),
			},
			{
				PreConfig: func() {
					testAccCheckDashboardOutOfBandUnchanged(t, projectName, dashboardName, "preexisting-display")
					testAccDeleteDashboardOutOfBand(t, projectName, dashboardName)
				},
				Config: testAccDashboardCompleteConfig(projectName, dashboardName, displayName, dashboardDescriptionOmitted, "", charts),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(dashboardResourceId, "id"),
					resource.TestCheckResourceAttr(dashboardResourceId, "display_name", displayName),
					resource.TestCheckResourceAttr(dashboardResourceId, "description", ""),
					resource.TestCheckResourceAttr(dashboardResourceId, "attribute.%", "0"),
					resource.TestCheckResourceAttr(dashboardResourceId, "charts.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(dashboardResourceId, "charts.*", map[string]string{
						"title": "existing-chart",
						"type":  "linepro",
					}),
				),
			},
			{
				ResourceName:      dashboardResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDashboardCompleteConfig(projectName, dashboardName, displayName, dashboardDescriptionOmitted, `  attribute = {
    seed = null
  }
`, charts),
				ExpectError: regexp.MustCompile(`must be a non-null string`),
			},
			{
				PreConfig: func() {
					testAccRewriteDashboardAttributeOutOfBand(t, projectName, dashboardName)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(dashboardResourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: testAccDashboardCompleteConfig(projectName, dashboardName, updatedDisplayName, dashboardDescriptionOmitted, attributeStrings, charts),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dashboardResourceId, "display_name", updatedDisplayName),
					resource.TestCheckResourceAttr(dashboardResourceId, "description", ""),
					resource.TestCheckResourceAttr(dashboardResourceId, "attribute.num", "1"),
					testAccCheckDashboardAttributeWireStrings,
				),
			},
			{
				ResourceName:      dashboardResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(dashboardResourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: testAccDashboardCompleteConfig(projectName, dashboardName, updatedDisplayName, dashboardDescriptionOmitted, `  attribute = {}
`, charts),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dashboardResourceId, "attribute.%", "0"),
					resource.TestCheckResourceAttr(dashboardResourceId, "description", ""),
					resource.TestCheckResourceAttr(dashboardResourceId, "display_name", updatedDisplayName),
				),
			},
			{
				ResourceName:      dashboardResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckDashboardImportedCharts(expected map[string]map[string]string) resource.ImportStateCheckFunc {
	return func(states []*terraform.InstanceState) error {
		if len(states) != 1 {
			return fmt.Errorf("expected 1 imported dashboard state, got %d", len(states))
		}
		charts := map[string]map[string]string{}
		for key, value := range states[0].Attributes {
			parts := strings.Split(key, ".")
			if len(parts) != 3 || parts[0] != "charts" {
				continue
			}
			hash, field := parts[1], parts[2]
			chart, ok := charts[hash]
			if !ok {
				chart = map[string]string{}
				charts[hash] = chart
			}
			chart[field] = value
		}
		if len(charts) != len(expected) {
			return fmt.Errorf("imported dashboard has %d chart objects, want %d", len(charts), len(expected))
		}
		for title, want := range expected {
			var actual map[string]string
			for _, chart := range charts {
				if chart["title"] == title {
					actual = chart
					break
				}
			}
			if actual == nil {
				return fmt.Errorf("imported dashboard is missing chart %q", title)
			}
			for field, wantValue := range want {
				if actual[field] != wantValue {
					return fmt.Errorf("imported chart %q %s = %q, want %q", title, field, actual[field], wantValue)
				}
			}
		}
		return nil
	}
}

func testAccCreateDashboardOutOfBand(t *testing.T, projectName, dashboardName, displayName string) {
	t.Helper()
	aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
	body, err := json.Marshal(map[string]interface{}{
		"dashboardName": dashboardName,
		"displayName":   displayName,
		"description":   "preexisting description",
		"attribute":     map[string]string{"seed": "1"},
		"charts":        []interface{}{},
	})
	if err != nil {
		t.Fatalf("marshal out-of-band dashboard: %s", err)
	}
	_, err = aliyunClient.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
		return nil, slsClient.CreateDashboardString(projectName, string(body))
	})
	if err != nil {
		t.Fatalf("create out-of-band dashboard %s: %s", dashboardName, err)
	}
}

func testAccCheckDashboardOutOfBandUnchanged(t *testing.T, projectName, dashboardName, wantDisplayName string) {
	t.Helper()
	aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
	raw, err := aliyunClient.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
		return slsClient.GetDashboardString(projectName, dashboardName)
	})
	if err != nil {
		t.Fatalf("read out-of-band dashboard %s after rejected create: %s", dashboardName, err)
	}
	object := map[string]interface{}{}
	content, _ := raw.(string)
	if err := json.Unmarshal([]byte(content), &object); err != nil {
		t.Fatalf("decode out-of-band dashboard %s: %s", dashboardName, err)
	}
	if got, _ := object["displayName"].(string); got != wantDisplayName {
		t.Fatalf("existing dashboard %s displayName = %q, want %q (existing dashboard was modified)", dashboardName, got, wantDisplayName)
	}
	if got, _ := object["description"].(string); got != "preexisting description" {
		t.Fatalf("existing dashboard %s description = %q, want %q (existing dashboard was modified)", dashboardName, got, "preexisting description")
	}
	attribute, ok := object["attribute"].(map[string]interface{})
	if !ok || attribute["seed"] != "1" {
		t.Fatalf("existing dashboard %s attribute = %#v, want seed=1 (existing dashboard was modified)", dashboardName, object["attribute"])
	}
	charts, _ := object["charts"].([]interface{})
	if len(charts) != 0 {
		t.Fatalf("existing dashboard %s charts = %#v, want empty", dashboardName, object["charts"])
	}
}

func testAccDeleteDashboardOutOfBand(t *testing.T, projectName, dashboardName string) {
	t.Helper()
	aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
	_, err := aliyunClient.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
		return nil, slsClient.DeleteDashboard(projectName, dashboardName)
	})
	if err != nil && !errs.IsExpectedErrors(err, []string{"DashboardNotExist", "ProjectNotExist"}) {
		t.Fatalf("delete out-of-band dashboard %s: %s", dashboardName, err)
	}
}

func testAccDeleteProjectOutOfBand(t *testing.T, projectName string) {
	t.Helper()
	aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
	_, err := aliyunClient.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
		return nil, slsClient.DeleteProject(projectName)
	})
	if err != nil && !errs.IsExpectedErrors(err, []string{"ProjectNotExist"}) {
		t.Fatalf("delete out-of-band project %s: %s", projectName, err)
	}
}

func testAccRewriteDashboardAttributeOutOfBand(t *testing.T, projectName, dashboardName string) {
	t.Helper()
	aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
	raw, err := aliyunClient.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
		return slsClient.GetDashboardString(projectName, dashboardName)
	})
	if err != nil {
		t.Fatalf("read dashboard %s before out-of-band attribute rewrite: %s", dashboardName, err)
	}
	object := map[string]interface{}{}
	if err := json.Unmarshal([]byte(raw.(string)), &object); err != nil {
		t.Fatalf("decode dashboard %s: %s", dashboardName, err)
	}
	object["attribute"] = map[string]interface{}{
		"num":  1,
		"flag": true,
		"obj":  map[string]interface{}{"k": "x"},
		"arr":  []interface{}{1, 2},
	}
	body, err := json.Marshal(object)
	if err != nil {
		t.Fatalf("marshal rewritten dashboard %s: %s", dashboardName, err)
	}
	_, err = aliyunClient.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
		return nil, slsClient.UpdateDashboardString(projectName, dashboardName, string(body))
	})
	if err != nil {
		t.Fatalf("rewrite dashboard %s attribute out of band: %s", dashboardName, err)
	}
}

func testAccCheckDashboardAttributeWireStrings(s *terraform.State) error {
	rs, ok := s.RootModule().Resources[dashboardResourceId]
	if !ok {
		return fmt.Errorf("resource %s not found in state", dashboardResourceId)
	}
	parts, err := helper.ParseResourceId(rs.Primary.ID, 2)
	if err != nil {
		return err
	}
	aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
	raw, err := aliyunClient.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
		return slsClient.GetDashboardString(parts[0], parts[1])
	})
	if err != nil {
		return err
	}
	object := map[string]interface{}{}
	content, _ := raw.(string)
	if err := json.Unmarshal([]byte(content), &object); err != nil {
		return err
	}
	attribute, ok := object["attribute"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("expected dashboard attribute object, got %T", object["attribute"])
	}
	for key, want := range map[string]string{
		"num":  "1",
		"flag": "true",
		"obj":  `{"k":"x"}`,
		"arr":  "[1,2]",
	} {
		if value, ok := attribute[key].(string); !ok || value != want {
			return fmt.Errorf("expected string attribute %s=%q, got %T %v", key, want, attribute[key], attribute[key])
		}
	}
	return nil
}

func testAccDashboardProjectConfig(projectName string) string {
	return fmt.Sprintf(`
resource "alicloud_log_project" "default" {
  project_name = "%s"
  description  = "terraform sls dashboard test project"
}
`, projectName)
}

func testAccDashboardBasicConfig(projectName, dashboardName, displayName, description, charts string) string {
	extra := ""
	if description != dashboardDescriptionOmitted {
		extra += fmt.Sprintf("  description    = %q\n", description)
	}
	return testAccDashboardProjectConfig(projectName) + fmt.Sprintf(`
resource "alicloud_sls_dashboard" "default" {
  project_name   = alicloud_log_project.default.project_name
  dashboard_name = "%s"
  display_name   = "%s"
%s
%s
}
`, dashboardName, displayName, extra, charts)
}

func testAccDashboardCompleteConfig(projectName, dashboardName, displayName, description, attribute, charts string) string {
	extra := ""
	if description != dashboardDescriptionOmitted {
		extra += fmt.Sprintf("  description = %q\n", description)
	}
	return testAccDashboardProjectConfig(projectName) + fmt.Sprintf(`
resource "alicloud_sls_dashboard" "default" {
  project_name   = alicloud_log_project.default.project_name
  dashboard_name = "%s"
  display_name   = "%s"
%s%s
%s
}
`, dashboardName, displayName, extra, attribute, charts)
}

func testAccCheckDashboardDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		switch rs.Type {
		case "alicloud_sls_dashboard":
			parts, err := helper.ParseResourceId(rs.Primary.ID, 2)
			if err != nil {
				return err
			}
			_, err = client.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
				return slsClient.GetDashboardString(parts[0], parts[1])
			})
			if err == nil {
				return fmt.Errorf("SLS dashboard %s still exists", rs.Primary.ID)
			}
			if !errs.IsExpectedErrors(err, []string{"DashboardNotExist", "ProjectNotExist"}) {
				return err
			}
		case "alicloud_log_project":
			projectName := rs.Primary.Attributes["project_name"]
			if projectName == "" {
				projectName = rs.Primary.ID
			}
			_, err := client.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
				return slsClient.GetProject(projectName)
			})
			if err == nil {
				return fmt.Errorf("SLS project %s still exists", projectName)
			}
			if !errs.IsExpectedErrors(err, []string{"ProjectNotExist"}) {
				return err
			}
		}
	}
	return nil
}

func TestAccAliCloudSlsDashboard_complete_out_of_band_delete(t *testing.T) {
	rand := tfacctest.RandIntRange(100000, 999999)
	projectName := fmt.Sprintf("tf-testacc-sls-dashboard-oob-%d", rand)
	dashboardName := fmt.Sprintf("dashboard-oob-%d", rand)
	displayName := fmt.Sprintf("dashboard-oob-display-%d", rand)
	charts := `  charts {
    title   = "oob-chart"
    type    = "linepro"
    search  = jsonencode({})
    display = jsonencode({})
    action  = jsonencode({})
  }`
	dashboardConfig := testAccDashboardBasicConfig(projectName, dashboardName, displayName, dashboardDescriptionOmitted, charts)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.SlsTestRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckDashboardDestroy,
		Steps: []resource.TestStep{
			{
				Config: dashboardConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(dashboardResourceId, "id"),
					resource.TestCheckResourceAttr(dashboardResourceId, "charts.#", "1"),
				),
			},
			{
				ResourceName:      dashboardResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				PreConfig: func() {
					testAccDeleteDashboardOutOfBand(t, projectName, dashboardName)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(dashboardResourceId, plancheck.ResourceActionCreate),
					},
				},
				Config: dashboardConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(dashboardResourceId, "id"),
					resource.TestCheckResourceAttr(dashboardResourceId, "charts.#", "1"),
				),
			},
			{
				ResourceName:      dashboardResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				PreConfig: func() {
					testAccDeleteProjectOutOfBand(t, projectName)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(dashboardResourceId, plancheck.ResourceActionCreate),
					},
				},
				Config: dashboardConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(dashboardResourceId, "id"),
					resource.TestCheckResourceAttr(dashboardResourceId, "charts.#", "1"),
				),
			},
			{
				ResourceName:      dashboardResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				PreConfig: func() {
					testAccDeleteDashboardOutOfBand(t, projectName, dashboardName)
				},
				Config:  dashboardConfig,
				Destroy: true,
			},
		},
	})
}

func TestAccAliCloudSlsDashboard_delete_absent(t *testing.T) {
	rand := tfacctest.RandIntRange(100000, 999999)
	projectName := fmt.Sprintf("tf-testacc-sls-dashboard-absent-%d", rand)
	dashboardName := fmt.Sprintf("dashboard-absent-%d", rand)
	displayName := fmt.Sprintf("dashboard-absent-display-%d", rand)
	charts := `  charts {
    title   = "absent-chart"
    type    = "linepro"
    search  = jsonencode({})
    display = jsonencode({})
    action  = jsonencode({})
  }`
	dashboardConfig := testAccDashboardBasicConfig(projectName, dashboardName, displayName, dashboardDescriptionOmitted, charts)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.SlsTestRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckDashboardDestroy,
		AdditionalCLIOptions: &resource.AdditionalCLIOptions{
			Plan: resource.PlanOptions{
				NoRefresh: true,
			},
		},
		Steps: []resource.TestStep{
			{
				Config: dashboardConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(dashboardResourceId, "id"),
					resource.TestCheckResourceAttr(dashboardResourceId, "charts.#", "1"),
				),
			},
			{
				ResourceName:      dashboardResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				PreConfig: func() {
					testAccDeleteDashboardOutOfBand(t, projectName, dashboardName)
				},
				Config:  dashboardConfig,
				Destroy: true,
			},
		},
	})
}
