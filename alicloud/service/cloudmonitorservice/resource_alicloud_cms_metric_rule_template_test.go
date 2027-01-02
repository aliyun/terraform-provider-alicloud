package cloudmonitorservice_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudmonitorservice"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func init() {
	resource.AddTestSweepers(
		"alicloud_cms_metric_rule_template",
		&resource.Sweeper{
			Name: "alicloud_cms_metric_rule_template",
			F:    testSweepCmsMetricRuleTemplate,
		})
}

func testSweepCmsMetricRuleTemplate(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting AliCloud client: %s", err)
	}
	client := rawClient.(*tfclient.AliyunClient)
	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}
	action := "DescribeMetricRuleTemplateList"
	request := map[string]interface{}{}
	request["PageSize"] = helper.PageSizeLarge
	request["PageNumber"] = 1
	var response map[string]interface{}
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
			log.Printf("[ERROR] %s get an error: %#v", action, err)
			return nil
		}

		resp, err := jsonpath.Get("$.Templates.Template", response)

		total, formatErr := convert.FormatInt(response["Total"])
		if formatErr != nil {
			return formatErr
		}
		if total != 0 && err != nil {
			log.Printf("[ERROR] Getting resource %s attribute by path %s failed!!! Body: %v.", "$.Templates.Template", action, err)
			return nil
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})

			skip := true
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(item["Name"].(string)), strings.ToLower(prefix)) {
					skip = false
				}
			}
			if skip {
				log.Printf("[INFO] Skipping Cms Metric Rule Template: %s", item["Name"].(string))
				continue
			}

			action := "DeleteMetricRuleTemplate"
			request := map[string]interface{}{
				"TemplateId": item["TemplateId"],
			}
			_, err = client.RpcPost("Cms", "2019-01-01", action, nil, request, false)
			if err != nil {
				log.Printf("[ERROR] Failed to delete Cms Metric Rule Template (%s): %s", item["Name"].(string), err)
			}
			log.Printf("[INFO] Delete Cms Metric Rule Template success: %s ", item["Name"].(string))
		}
		if len(result) < helper.PageSizeLarge {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}
	return nil
}

func TestAccAliCloudCmsMetricRuleTemplate_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_metric_rule_template.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCmsMetricRuleTemplateMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCmsMetricRuleTemplate")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudmonitorservicemetricruletemplate%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCmsMetricRuleTemplateBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"metric_rule_template_name": name,
					"group_id":                  "${alicloud_cms_monitor_group.default.id}",
					"append_mode":               "all",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"metric_rule_template_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name,
					"group_id":    "${alicloud_cms_monitor_group.default.id}",
					"append_mode": "append",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name,
					}),
				),
			},
			{
				// Removing append_mode re-applies the template in the server
				// default `all` mode (full rebuild, see the doc NOTE) and must
				// clear the write-only value from the state.
				Config: testAccConfig(map[string]interface{}{
					"append_mode": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"append_mode": "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"alert_templates": []map[string]interface{}{
						{
							"rule_name":   name,
							"metric_name": "cpu_total",
							"namespace":   "acs_ecs_dashboard",
							"category":    "ecs",
							"escalations": []map[string]interface{}{
								{
									"critical": []map[string]interface{}{
										{
											"comparison_operator": "GreaterThanThreshold",
											"statistics":          "Average",
											"threshold":           "90",
											"times":               "1",
										},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alert_templates.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"alert_templates": []map[string]interface{}{
						{
							"rule_name":   name,
							"metric_name": "cpu_total",
							"namespace":   "acs_ecs_dashboard",
							"category":    "ecs",
							"webhook":     "https://www.aliyun.com",
							"escalations": []map[string]interface{}{
								{
									"info": []map[string]interface{}{
										{
											"comparison_operator": "GreaterThanOrEqualToThreshold",
											"statistics":          "Minimum",
											"threshold":           "20",
											"times":               "3",
										},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alert_templates.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"alert_templates": []map[string]interface{}{
						{
							"rule_name":   name,
							"metric_name": "cpu_total",
							"namespace":   "acs_ecs_dashboard",
							"category":    "ecs",
							"webhook":     "https://www.aliyun.com",
							"escalations": []map[string]interface{}{
								{
									"warn": []map[string]interface{}{
										{
											"comparison_operator": "LessThanOrEqualToThreshold",
											"statistics":          "Average",
											"threshold":           "30",
											"times":               "5",
										},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alert_templates.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"alert_templates": []map[string]interface{}{
						{
							"rule_name":   name,
							"metric_name": "cpu_total",
							"namespace":   "acs_ecs_dashboard",
							"category":    "ecs",
							"webhook":     "https://www.aliyun.com",
							"escalations": []map[string]interface{}{
								{
									"critical": []map[string]interface{}{
										{
											"comparison_operator": "GreaterThanOrEqualToThreshold",
											"statistics":          "Average",
											"threshold":           "90",
											"times":               "1",
										},
									},
									"info": []map[string]interface{}{
										{
											"comparison_operator": "GreaterThanOrEqualToThreshold",
											"statistics":          "Minimum",
											"threshold":           "20",
											"times":               "3",
										},
									},
									"warn": []map[string]interface{}{
										{
											"comparison_operator": "LessThanOrEqualToThreshold",
											"statistics":          "Average",
											"threshold":           "30",
											"times":               "5",
										},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alert_templates.#": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"group_id", "apply_mode", "append_mode", "notify_level", "silence_time", "webhook", "enable_start_time", "enable_end_time", "alert_templates.0.period"},
			},
		},
	})
}

func TestAccAliCloudCmsMetricRuleTemplate_basic0_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_metric_rule_template.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCmsMetricRuleTemplateMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCmsMetricRuleTemplate")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudmonitorservicemetricruletemplate%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCmsMetricRuleTemplateBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"metric_rule_template_name": name,
					"description":               name,
					"group_id":                  "${alicloud_cms_monitor_group.default.id}",
					"apply_mode":                "GROUP_INSTANCE_FIRST",
					"append_mode":               "append",
					"notify_level":              "2",
					"silence_time":              "80000",
					"webhook":                   "https://www.aliyun.com",
					"enable_start_time":         "00",
					"enable_end_time":           "23",
					"alert_templates": []map[string]interface{}{
						{
							"rule_name":   name,
							"metric_name": "cpu_total",
							"namespace":   "acs_ecs_dashboard",
							"category":    "ecs",
							"webhook":     "https://www.aliyun.com",
							"escalations": []map[string]interface{}{
								{
									"critical": []map[string]interface{}{
										{
											"comparison_operator": "GreaterThanOrEqualToThreshold",
											"statistics":          "Average",
											"threshold":           "90",
											"times":               "1",
										},
									},
									"info": []map[string]interface{}{
										{
											"comparison_operator": "GreaterThanOrEqualToThreshold",
											"statistics":          "Minimum",
											"threshold":           "20",
											"times":               "3",
										},
									},
									"warn": []map[string]interface{}{
										{
											"comparison_operator": "LessThanOrEqualToThreshold",
											"statistics":          "Average",
											"threshold":           "30",
											"times":               "5",
										},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"metric_rule_template_name": name,
						"description":               name,
						"alert_templates.#":         "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"group_id", "apply_mode", "append_mode", "notify_level", "silence_time", "webhook", "enable_start_time", "enable_end_time", "alert_templates.0.period"},
			},
		},
	})
}

func TestAccAliCloudCmsMetricRuleTemplate_periodSelector(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_metric_rule_template.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCmsMetricRuleTemplateMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCmsMetricRuleTemplate")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudmonitorservicemetricruletemplate%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCmsMetricRuleTemplateBasicDependence0)
	workingDir := t.TempDir()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		WorkingDir:        workingDir,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"metric_rule_template_name": name,
					"alert_templates": []map[string]interface{}{
						{
							"rule_name":   name,
							"metric_name": "cpu_total",
							"namespace":   "acs_ecs_dashboard",
							"category":    "ecs",
							"period":      60,
							"selector":    `{\"mount\":\"/data\",\"disk\":\"/\"}`,
							"escalations": []map[string]interface{}{
								{
									"critical": []map[string]interface{}{
										{
											"comparison_operator": "GreaterThanThreshold",
											"statistics":          "Average",
											"threshold":           "90",
											"times":               "1",
										},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alert_templates.#": "1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "alert_templates.*", map[string]string{
						"rule_name":   name,
						"metric_name": "cpu_total",
						"namespace":   "acs_ecs_dashboard",
						"category":    "ecs",
						"period":      "60",
						"selector":    `{"mount":"/data","disk":"/"}`,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"alert_templates": []map[string]interface{}{
						{
							"rule_name":   name,
							"metric_name": "cpu_total",
							"namespace":   "acs_ecs_dashboard",
							"category":    "ecs",
							"period":      120,
							"selector":    `{\"disk\":\"/data\"}`,
							"escalations": []map[string]interface{}{
								{
									"critical": []map[string]interface{}{
										{
											"comparison_operator": "GreaterThanThreshold",
											"statistics":          "Average",
											"threshold":           "90",
											"times":               "1",
										},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alert_templates.#": "1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "alert_templates.*", map[string]string{
						"rule_name":   name,
						"metric_name": "cpu_total",
						"namespace":   "acs_ecs_dashboard",
						"category":    "ecs",
						"period":      "120",
						"selector":    `{"disk":"/data"}`,
					}),
				),
			},
			{
				// period is write-only (DescribeMetricRuleTemplateAttribute does not
				// return it), so the imported state cannot carry the configured value.
				// Ignore the alert_templates set in the state comparison and verify its
				// import-visible selector through ImportStateCheck. The persisted import
				// runs terraform import in the test case working directory, whose state
				// still manages the resource, so the state entry is removed first.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStatePersist:      true,
				ImportStateVerifyIgnore: []string{"alert_templates"},
				ImportStateIdFunc: func(state *terraform.State) (string, error) {
					resourceState, ok := state.RootModule().Resources[resourceId]
					if !ok || resourceState.Primary == nil || resourceState.Primary.ID == "" {
						return "", fmt.Errorf("CMS Metric Rule Template %s is missing from the pre-import state", resourceId)
					}
					if err := testAccRemoveCmsMetricRuleTemplateFromState(workingDir); err != nil {
						return "", err
					}
					return resourceState.Primary.ID, nil
				},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					var imported *terraform.InstanceState
					for _, state := range states {
						if state != nil && state.Ephemeral.Type == "alicloud_cms_metric_rule_template" {
							imported = state
							break
						}
					}
					if imported == nil {
						return fmt.Errorf("imported state has no alicloud_cms_metric_rule_template instance")
					}
					for suffix, expected := range map[string]string{
						".rule_name":   name,
						".metric_name": "cpu_total",
						".namespace":   "acs_ecs_dashboard",
						".category":    "ecs",
					} {
						matched := false
						for k, v := range imported.Attributes {
							if strings.HasPrefix(k, "alert_templates.") && strings.HasSuffix(k, suffix) && v == expected {
								matched = true
								break
							}
						}
						if !matched {
							return fmt.Errorf("imported state has no alert_templates%s %q", suffix, expected)
						}
					}
					foundSelector := false
					for k, v := range imported.Attributes {
						if strings.HasPrefix(k, "alert_templates.") && strings.HasSuffix(k, ".selector") {
							if v != `{"disk":"/data"}` {
								return fmt.Errorf("unexpected imported alert_templates selector %q", v)
							}
							foundSelector = true
						}
					}
					if !foundSelector {
						return fmt.Errorf("imported state has no alert_templates selector")
					}
					return nil
				},
			},
			{
				// Re-applying the configuration on the imported state fills the
				// missing write-only period with an in-place update only.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"alert_templates": []map[string]interface{}{
						{
							"rule_name":   name,
							"metric_name": "cpu_total",
							"namespace":   "acs_ecs_dashboard",
							"category":    "ecs",
							"period":      120,
							"selector":    `{\"disk\":\"/data\"}`,
							"escalations": []map[string]interface{}{
								{
									"critical": []map[string]interface{}{
										{
											"comparison_operator": "GreaterThanThreshold",
											"statistics":          "Average",
											"threshold":           "90",
											"times":               "1",
										},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alert_templates.#": "1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "alert_templates.*", map[string]string{
						"rule_name":   name,
						"metric_name": "cpu_total",
						"namespace":   "acs_ecs_dashboard",
						"category":    "ecs",
						"period":      "120",
						"selector":    `{"disk":"/data"}`,
					}),
				),
			},
			{
				// Removing period and selector omits both request keys and converges
				// because ModifyMetricRuleTemplate clears the selector on omission.
				Config: testAccConfig(map[string]interface{}{
					"alert_templates": []map[string]interface{}{
						{
							"rule_name":   name,
							"metric_name": "cpu_total",
							"namespace":   "acs_ecs_dashboard",
							"category":    "ecs",
							"escalations": []map[string]interface{}{
								{
									"critical": []map[string]interface{}{
										{
											"comparison_operator": "GreaterThanThreshold",
											"statistics":          "Average",
											"threshold":           "90",
											"times":               "1",
										},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alert_templates.#": "1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "alert_templates.*", map[string]string{
						"rule_name":   name,
						"metric_name": "cpu_total",
						"namespace":   "acs_ecs_dashboard",
						"category":    "ecs",
						"selector":    "",
					}),
					testAccCheckCmsMetricRuleTemplateAlertTemplatesPeriodCleared(resourceId),
				),
			},
		},
	})
}

var AliCloudCmsMetricRuleTemplateMap0 = map[string]string{
	"rest_version": acctest.CHECKSET,
}

func AliCloudCmsMetricRuleTemplateBasicDependence0(name string) string {
	return fmt.Sprintf(` 
	variable "name" {
  		default = "%s"
	}

	resource "alicloud_cms_alarm_contact_group" "default" {
  		alarm_contact_group_name = var.name
  		describe                 = "tf-testacc"
  		contacts                 = ["test1", "test2", "test3"]
	}

	resource "alicloud_cms_monitor_group" "default" {
  		monitor_group_name = var.name
  		contact_groups     = [alicloud_cms_alarm_contact_group.default.id]
	}
`, name)
}

func TestUnitAliCloudCmsMetricRuleTemplate(t *testing.T) {
	p := unitTestProviderResources()
	dInit, _ := schema.InternalMap(p["alicloud_cms_metric_rule_template"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_cms_metric_rule_template"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"alert_templates": []map[string]interface{}{
			{
				"category":    "CreateMetricRuleTemplateValue",
				"metric_name": "CreateMetricRuleTemplateValue",
				"namespace":   "CreateMetricRuleTemplateValue",
				"rule_name":   "CreateMetricRuleTemplateValue",
				"webhook":     "CreateMetricRuleTemplateValue",
				"escalations": []map[string]interface{}{
					{
						"critical": []map[string]interface{}{
							{
								"comparison_operator": "CreateMetricRuleTemplateValue",
								"statistics":          "CreateMetricRuleTemplateValue",
								"threshold":           "CreateMetricRuleTemplateValue",
								"times":               "CreateMetricRuleTemplateValue",
							},
						},
						"info": []map[string]interface{}{
							{
								"comparison_operator": "CreateMetricRuleTemplateValue",
								"statistics":          "CreateMetricRuleTemplateValue",
								"threshold":           "CreateMetricRuleTemplateValue",
								"times":               "CreateMetricRuleTemplateValue",
							},
						},
						"warn": []map[string]interface{}{
							{
								"comparison_operator": "CreateMetricRuleTemplateValue",
								"statistics":          "CreateMetricRuleTemplateValue",
								"threshold":           "CreateMetricRuleTemplateValue",
								"times":               "CreateMetricRuleTemplateValue",
							},
						},
					},
				},
			},
		},
		"description":               "CreateMetricRuleTemplateValue",
		"metric_rule_template_name": "CreateMetricRuleTemplateValue",
	}
	for key, value := range attributes {
		err := dInit.Set(key, value)
		assert.Nil(t, err)
		err = dExisted.Set(key, value)
		assert.Nil(t, err)
		if err != nil {
			log.Printf("[ERROR] the field %s setting error", key)
		}
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		// DescribeMetricRuleTemplateAttribute
		"Resource": map[string]interface{}{
			"AlertTemplates": map[string]interface{}{
				"AlertTemplate": []interface{}{
					map[string]interface{}{
						"Category":   "CreateMetricRuleTemplateValue",
						"Webhook":    "CreateMetricRuleTemplateValue",
						"Namespace":  "CreateMetricRuleTemplateValue",
						"RuleName":   "CreateMetricRuleTemplateValue",
						"MetricName": "CreateMetricRuleTemplateValue",
						"Escalations": map[string]interface{}{
							"Critical": map[string]interface{}{
								"ComparisonOperator": "CreateMetricRuleTemplateValue",
								"Statistics":         "CreateMetricRuleTemplateValue",
								"Threshold":          "CreateMetricRuleTemplateValue",
								"Times":              "CreateMetricRuleTemplateValue",
							},
							"Info": map[string]interface{}{
								"ComparisonOperator": "CreateMetricRuleTemplateValue",
								"Statistics":         "CreateMetricRuleTemplateValue",
								"Threshold":          "CreateMetricRuleTemplateValue",
								"Times":              "CreateMetricRuleTemplateValue",
							},
							"Warn": map[string]interface{}{
								"ComparisonOperator": "CreateMetricRuleTemplateValue",
								"Statistics":         "CreateMetricRuleTemplateValue",
								"Threshold":          "CreateMetricRuleTemplateValue",
								"Times":              "CreateMetricRuleTemplateValue",
							},
						},
					},
				},
			},
			"Description": "CreateMetricRuleTemplateValue",
			"Name":        "CreateMetricRuleTemplateValue",
			"RestVersion": "CreateMetricRuleTemplateValue",
		},
		"Success": "true",
		"Id":      "CreateMetricRuleTemplateValue",
	}
	CreateMockResponse := map[string]interface{}{
		// CreateMetricRuleTemplate
		"Success": "true",
		"Id":      "CreateMetricRuleTemplateValue",
	}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       helper.String(errorCode),
			Data:       helper.String(errorCode),
			Message:    helper.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	notFoundResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_cms_metric_rule_template", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewCmsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = p["alicloud_cms_metric_rule_template"].Create(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{
		// DescribeMetricRuleTemplateAttribute Response
		"Alarms": map[string]interface{}{
			"Alarm": []interface{}{
				map[string]interface{}{
					"RuleId": "CreateMetricRuleTemplateValue",
				},
			},
		},
		"Code":    200,
		"Message": "Message",
	}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateMetricRuleTemplate" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						successResponseMock(ReadMockResponseDiff)
						return CreateMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := p["alicloud_cms_metric_rule_template"].Create(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_cms_metric_rule_template"].Schema).Data(dInit.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Update
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewCmsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = p["alicloud_cms_metric_rule_template"].Update(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	// ApplyMetricRuleTemplate without group_id
	// NewInstanceDiff writes the diff values into the attributes map in place,
	// so the guard case works on a copy to keep the shared map clean for the
	// success path below.
	guardAttributes := make(map[string]interface{}, len(attributes))
	for key, value := range attributes {
		guardAttributes[key] = value
	}
	guardDiff, err := acctest.NewInstanceDiff("alicloud_cms_metric_rule_template", guardAttributes, map[string]interface{}{
		"append_mode": "append",
	}, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_cms_metric_rule_template"].Schema).Data(dInit.State(), guardDiff)
	err = p["alicloud_cms_metric_rule_template"].Update(dExisted, rawClient)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "group_id")
	// ApplyMetricRuleTemplate
	attributesDiff := map[string]interface{}{
		"group_id":          "ApplyMetricRuleTemplateValue",
		"apply_mode":        "ApplyMetricRuleTemplateValue",
		"append_mode":       "append",
		"enable_end_time":   "ApplyMetricRuleTemplateValue",
		"enable_start_time": "ApplyMetricRuleTemplateValue",
		"notify_level":      "ApplyMetricRuleTemplateValue",
		"silence_time":      60,
		"webhook":           "ApplyMetricRuleTemplateValue",
	}
	diff, err := acctest.NewInstanceDiff("alicloud_cms_metric_rule_template", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_cms_metric_rule_template"].Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// DescribeMetricRuleTemplateAttribute Response
		"Resource": map[string]interface{}{
			"GroupId":         "ApplyMetricRuleTemplateValue",
			"ApplyMode":       "ApplyMetricRuleTemplateValue",
			"AppendMode":      "append",
			"EnableEndTime":   "ApplyMetricRuleTemplateValue",
			"EnableStartTime": "ApplyMetricRuleTemplateValue",
			"NotifyLevel":     "ApplyMetricRuleTemplateValue",
			"SilenceTime":     60,
			"Webhook":         "ApplyMetricRuleTemplateValue",
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "ApplyMetricRuleTemplate" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						return successResponseMock(ReadMockResponseDiff)
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := p["alicloud_cms_metric_rule_template"].Update(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_cms_metric_rule_template"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// ModifyMetricRuleTemplate
	attributesDiff = map[string]interface{}{
		"rest_version":              "ModifyMetricRuleTemplateValue",
		"description":               "ModifyMetricRuleTemplateValue",
		"metric_rule_template_name": "ModifyMetricRuleTemplateValue",
		"alert_templates": []map[string]interface{}{
			{
				"category":    "ModifyMetricRuleTemplateValue",
				"metric_name": "ModifyMetricRuleTemplateValue",
				"namespace":   "ModifyMetricRuleTemplateValue",
				"rule_name":   "ModifyMetricRuleTemplateValue",
				"webhook":     "ModifyMetricRuleTemplateValue",
				"escalations": []map[string]interface{}{
					{
						"critical": []map[string]interface{}{
							{
								"comparison_operator": "ModifyMetricRuleTemplateValue",
								"statistics":          "ModifyMetricRuleTemplateValue",
								"threshold":           "ModifyMetricRuleTemplateValue",
								"times":               "ModifyMetricRuleTemplateValue",
							},
						},
						"info": []map[string]interface{}{
							{
								"comparison_operator": "ModifyMetricRuleTemplateValue",
								"statistics":          "ModifyMetricRuleTemplateValue",
								"threshold":           "ModifyMetricRuleTemplateValue",
								"times":               "ModifyMetricRuleTemplateValue",
							},
						},
						"warn": []map[string]interface{}{
							{
								"comparison_operator": "ModifyMetricRuleTemplateValue",
								"statistics":          "ModifyMetricRuleTemplateValue",
								"threshold":           "ModifyMetricRuleTemplateValue",
								"times":               "ModifyMetricRuleTemplateValue",
							},
						},
					},
				},
			},
		},
	}
	diff, err = acctest.NewInstanceDiff("alicloud_cms_metric_rule_template", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_cms_metric_rule_template"].Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// DescribeMetricRuleTemplateAttribute Response
		"Resource": map[string]interface{}{
			"AlertTemplates": map[string]interface{}{
				"AlertTemplate": []interface{}{
					map[string]interface{}{
						"Category":   "ModifyMetricRuleTemplateValue",
						"Webhook":    "ModifyMetricRuleTemplateValue",
						"Namespace":  "ModifyMetricRuleTemplateValue",
						"RuleName":   "ModifyMetricRuleTemplateValue",
						"MetricName": "ModifyMetricRuleTemplateValue",
						"Escalations": map[string]interface{}{
							"Critical": map[string]interface{}{
								"ComparisonOperator": "ModifyMetricRuleTemplateValue",
								"Statistics":         "ModifyMetricRuleTemplateValue",
								"Threshold":          "ModifyMetricRuleTemplateValue",
								"Times":              "ModifyMetricRuleTemplateValue",
							},
							"Info": map[string]interface{}{
								"ComparisonOperator": "ModifyMetricRuleTemplateValue",
								"Statistics":         "ModifyMetricRuleTemplateValue",
								"Threshold":          "ModifyMetricRuleTemplateValue",
								"Times":              "ModifyMetricRuleTemplateValue",
							},
							"Warn": map[string]interface{}{
								"ComparisonOperator": "ModifyMetricRuleTemplateValue",
								"Statistics":         "ModifyMetricRuleTemplateValue",
								"Threshold":          "ModifyMetricRuleTemplateValue",
								"Times":              "ModifyMetricRuleTemplateValue",
							},
						},
					},
				},
			},
			"Description": "ModifyMetricRuleTemplateValue",
			"Name":        "ModifyMetricRuleTemplateValue",
			"RestVersion": "ModifyMetricRuleTemplateValue",
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "ModifyMetricRuleTemplate" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						return successResponseMock(ReadMockResponseDiff)
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := p["alicloud_cms_metric_rule_template"].Update(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_cms_metric_rule_template"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Read
	errorCodes = []string{"nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DescribeMetricRuleTemplateAttribute" {
				switch errorCode {
				case "{}":
					return notFoundResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := p["alicloud_cms_metric_rule_template"].Read(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewCmsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = p["alicloud_cms_metric_rule_template"].Delete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteMetricRuleTemplate" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						ReadMockResponse = map[string]interface{}{
							"Code":    "",
							"Success": "true",
						}
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := p["alicloud_cms_metric_rule_template"].Delete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "nil":
			assert.Nil(t, err)
		}
	}

}

func TestUnitAliCloudCmsMetricRuleTemplateAlertTemplatesPeriodSelector(t *testing.T) {
	p := unitTestProviderResources()
	rawClient := &tfclient.AliyunClient{}
	resourceSchema := p["alicloud_cms_metric_rule_template"].Schema
	readMockResponse := map[string]interface{}{
		"Resource": map[string]interface{}{
			"AlertTemplates": map[string]interface{}{
				"AlertTemplate": []interface{}{
					map[string]interface{}{
						"Category":   "CreateMetricRuleTemplateValue",
						"Webhook":    "CreateMetricRuleTemplateValue",
						"Namespace":  "CreateMetricRuleTemplateValue",
						"RuleName":   "CreateMetricRuleTemplateValue",
						"MetricName": "CreateMetricRuleTemplateValue",
						"Selector":   map[string]interface{}{"disk": "/"},
						"Escalations": map[string]interface{}{
							"Critical": map[string]interface{}{
								"ComparisonOperator": "GreaterThanThreshold",
								"Statistics":         "Average",
								"Threshold":          "90",
								"Times":              "1",
							},
						},
					},
				},
			},
			"Description": "CreateMetricRuleTemplateValue",
			"Name":        "CreateMetricRuleTemplateValue",
			"RestVersion": "CreateMetricRuleTemplateValue",
		},
		"Success": "true",
		"Id":      "CreateMetricRuleTemplateValue",
	}
	createMockResponse := map[string]interface{}{
		"Success": "true",
		"Id":      "CreateMetricRuleTemplateValue",
	}

	var actions []string
	var bodies []map[string]interface{}
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}, autoRetry bool) (map[string]interface{}, error) {
		actions = append(actions, apiName)
		bodies = append(bodies, body)
		switch apiName {
		case "CreateMetricRuleTemplate", "ModifyMetricRuleTemplate", "ApplyMetricRuleTemplate":
			return createMockResponse, nil
		default:
			return readMockResponse, nil
		}
	})
	defer patches.Reset()

	lastBody := func(action string) map[string]interface{} {
		for i := len(actions) - 1; i >= 0; i-- {
			if actions[i] == action {
				return bodies[i]
			}
		}
		t.Fatalf("no %s request captured", action)
		return nil
	}

	create := func(attributes map[string]interface{}) *schema.ResourceData {
		d, _ := schema.InternalMap(resourceSchema).Data(nil, nil)
		d.MarkNewResource()
		for key, value := range attributes {
			assert.Nil(t, d.Set(key, value))
		}
		assert.Nil(t, p["alicloud_cms_metric_rule_template"].Create(d, rawClient))
		return d
	}

	dCreated := create(map[string]interface{}{
		"metric_rule_template_name": "CreateMetricRuleTemplateValue",
		"alert_templates": []map[string]interface{}{
			{
				"rule_name":   "CreateMetricRuleTemplateValue",
				"metric_name": "CreateMetricRuleTemplateValue",
				"namespace":   "CreateMetricRuleTemplateValue",
				"category":    "CreateMetricRuleTemplateValue",
				"webhook":     "CreateMetricRuleTemplateValue",
				"period":      60,
				"selector":    `{"disk":"/"}`,
			},
		},
	})
	createdTemplates, ok := lastBody("CreateMetricRuleTemplate")["AlertTemplates"].([]map[string]interface{})
	if !assert.True(t, ok) || !assert.Len(t, createdTemplates, 1) {
		return
	}
	assert.Equal(t, 60, createdTemplates[0]["Period"])
	assert.Equal(t, `{"disk":"/"}`, createdTemplates[0]["Selector"])
	createdStateTemplates, ok := dCreated.Get("alert_templates").(*schema.Set).List()[0].(map[string]interface{})
	if assert.True(t, ok) {
		assert.Equal(t, `{"disk":"/"}`, createdStateTemplates["selector"])
	}

	create(map[string]interface{}{
		"metric_rule_template_name": "CreateMetricRuleTemplateValue",
		"alert_templates": []map[string]interface{}{
			{
				"rule_name":   "CreateMetricRuleTemplateValue",
				"metric_name": "CreateMetricRuleTemplateValue",
				"namespace":   "CreateMetricRuleTemplateValue",
				"category":    "CreateMetricRuleTemplateValue",
			},
		},
	})
	plainTemplates := lastBody("CreateMetricRuleTemplate")["AlertTemplates"].([]map[string]interface{})
	if !assert.Len(t, plainTemplates, 1) {
		return
	}
	_, hasPeriod := plainTemplates[0]["Period"]
	_, hasSelector := plainTemplates[0]["Selector"]
	assert.False(t, hasPeriod)
	assert.False(t, hasSelector)

	diff, err := acctest.NewInstanceDiff("alicloud_cms_metric_rule_template", map[string]interface{}{
		"metric_rule_template_name": "CreateMetricRuleTemplateValue",
		"alert_templates": []map[string]interface{}{
			{
				"rule_name":   "CreateMetricRuleTemplateValue",
				"metric_name": "CreateMetricRuleTemplateValue",
				"namespace":   "CreateMetricRuleTemplateValue",
				"category":    "CreateMetricRuleTemplateValue",
				"webhook":     "CreateMetricRuleTemplateValue",
				"period":      60,
				"selector":    `{"disk":"/"}`,
			},
		},
	}, map[string]interface{}{
		"alert_templates": []map[string]interface{}{
			{
				"rule_name":   "CreateMetricRuleTemplateValue",
				"metric_name": "CreateMetricRuleTemplateValue",
				"namespace":   "CreateMetricRuleTemplateValue",
				"category":    "CreateMetricRuleTemplateValue",
				"webhook":     "CreateMetricRuleTemplateValue",
				"period":      120,
				"selector":    `{"disk":"/data"}`,
			},
		},
	}, dCreated.State())
	if !assert.Nil(t, err) {
		return
	}
	dUpdated, _ := schema.InternalMap(resourceSchema).Data(dCreated.State(), diff)
	assert.Nil(t, p["alicloud_cms_metric_rule_template"].Update(dUpdated, rawClient))
	modifiedTemplates := lastBody("ModifyMetricRuleTemplate")["AlertTemplates"].([]map[string]interface{})
	if !assert.Len(t, modifiedTemplates, 1) {
		return
	}
	assert.Equal(t, 120, modifiedTemplates[0]["Period"])
	assert.Equal(t, `{"disk":"/data"}`, modifiedTemplates[0]["Selector"])

	removalDiff, err := acctest.NewInstanceDiff("alicloud_cms_metric_rule_template", map[string]interface{}{
		"metric_rule_template_name": "CreateMetricRuleTemplateValue",
		"alert_templates": []map[string]interface{}{
			{
				"rule_name":   "CreateMetricRuleTemplateValue",
				"metric_name": "CreateMetricRuleTemplateValue",
				"namespace":   "CreateMetricRuleTemplateValue",
				"category":    "CreateMetricRuleTemplateValue",
				"webhook":     "CreateMetricRuleTemplateValue",
				"period":      120,
				"selector":    `{"disk":"/data"}`,
			},
		},
	}, map[string]interface{}{
		"alert_templates": []map[string]interface{}{
			{
				"rule_name":   "CreateMetricRuleTemplateValue",
				"metric_name": "CreateMetricRuleTemplateValue",
				"namespace":   "CreateMetricRuleTemplateValue",
				"category":    "CreateMetricRuleTemplateValue",
				"webhook":     "CreateMetricRuleTemplateValue",
			},
		},
	}, dUpdated.State())
	if !assert.Nil(t, err) {
		return
	}
	dRemoved, _ := schema.InternalMap(resourceSchema).Data(dUpdated.State(), removalDiff)
	assert.Nil(t, p["alicloud_cms_metric_rule_template"].Update(dRemoved, rawClient))
	removedTemplates := lastBody("ModifyMetricRuleTemplate")["AlertTemplates"].([]map[string]interface{})
	if !assert.Len(t, removedTemplates, 1) {
		return
	}
	_, hasRemovedPeriod := removedTemplates[0]["Period"]
	_, hasRemovedSelector := removedTemplates[0]["Selector"]
	assert.False(t, hasRemovedPeriod)
	assert.False(t, hasRemovedSelector)

	criticalAttributes := map[string]interface{}{
		"metric_rule_template_name": "CreateMetricRuleTemplateValue",
		"alert_templates": []map[string]interface{}{
			{
				"rule_name":   "CreateMetricRuleTemplateValue",
				"metric_name": "CreateMetricRuleTemplateValue",
				"namespace":   "CreateMetricRuleTemplateValue",
				"category":    "CreateMetricRuleTemplateValue",
				"escalations": []map[string]interface{}{
					{
						"critical": []map[string]interface{}{
							{
								"comparison_operator": "GreaterThanThreshold",
								"statistics":          "Average",
								"threshold":           "90",
								"times":               "1",
							},
						},
					},
				},
			},
		},
	}
	dCritical := create(criticalAttributes)
	escalationDiff, err := acctest.NewInstanceDiff("alicloud_cms_metric_rule_template", criticalAttributes, map[string]interface{}{
		"alert_templates": []map[string]interface{}{
			{
				"rule_name":   "CreateMetricRuleTemplateValue",
				"metric_name": "CreateMetricRuleTemplateValue",
				"namespace":   "CreateMetricRuleTemplateValue",
				"category":    "CreateMetricRuleTemplateValue",
				"escalations": []map[string]interface{}{
					{
						"info": []map[string]interface{}{
							{
								"comparison_operator": "GreaterThanOrEqualToThreshold",
								"statistics":          "Minimum",
								"threshold":           "20",
								"times":               "3",
							},
						},
					},
				},
			},
		},
	}, dCritical.State())
	if !assert.Nil(t, err) {
		return
	}
	dEscalation, _ := schema.InternalMap(resourceSchema).Data(dCritical.State(), escalationDiff)
	assert.Nil(t, p["alicloud_cms_metric_rule_template"].Update(dEscalation, rawClient))
	escalationTemplates := lastBody("ModifyMetricRuleTemplate")["AlertTemplates"].([]map[string]interface{})
	if !assert.Len(t, escalationTemplates, 1) {
		return
	}
	escalations, ok := escalationTemplates[0]["Escalations"].(map[string]interface{})
	if assert.True(t, ok) {
		assert.Contains(t, escalations, "Info")
		assert.NotContains(t, escalations, "Critical")
		assert.NotContains(t, escalations, "Warn")
	}

	realDiff, err := p["alicloud_cms_metric_rule_template"].Diff(context.Background(), dCritical.State(), sdktf.NewResourceConfigRaw(map[string]interface{}{
		"metric_rule_template_name": "CreateMetricRuleTemplateValue",
		"alert_templates": []interface{}{
			map[string]interface{}{
				"rule_name":   "CreateMetricRuleTemplateValue",
				"metric_name": "CreateMetricRuleTemplateValue",
				"namespace":   "CreateMetricRuleTemplateValue",
				"category":    "CreateMetricRuleTemplateValue",
				"escalations": []interface{}{
					map[string]interface{}{
						"info": []interface{}{
							map[string]interface{}{
								"comparison_operator": "GreaterThanOrEqualToThreshold",
								"statistics":          "Minimum",
								"threshold":           "20",
								"times":               "3",
							},
						},
					},
				},
			},
		},
	}), rawClient)
	if assert.Nil(t, err) && assert.NotNil(t, realDiff) {
		dReal, _ := schema.InternalMap(resourceSchema).Data(dCritical.State(), realDiff)
		assert.Nil(t, p["alicloud_cms_metric_rule_template"].Update(dReal, rawClient))
		realTemplates := lastBody("ModifyMetricRuleTemplate")["AlertTemplates"].([]map[string]interface{})
		if assert.Len(t, realTemplates, 1) {
			realEscalations, ok := realTemplates[0]["Escalations"].(map[string]interface{})
			if assert.True(t, ok) {
				assert.Contains(t, realEscalations, "Info")
				assert.NotContains(t, realEscalations, "Critical")
				assert.NotContains(t, realEscalations, "Warn")
			}
		}
	}
}

// The test case pins WorkingDir, so terraform-plugin-testing stores the state
// under work*/terraform.tfstate.
func testAccRemoveCmsMetricRuleTemplateFromState(workingDir string) error {
	statePaths, err := filepath.Glob(filepath.Join(workingDir, "work*", "terraform.tfstate"))
	if err != nil {
		return fmt.Errorf("locate CMS Metric Rule Template test state: %w", err)
	}
	if len(statePaths) != 1 {
		return fmt.Errorf("expected one CMS Metric Rule Template test state, got %d", len(statePaths))
	}
	statePath := statePaths[0]
	stateBytes, err := os.ReadFile(statePath)
	if err != nil {
		return fmt.Errorf("read CMS Metric Rule Template test state: %w", err)
	}

	var state map[string]json.RawMessage
	if err := json.Unmarshal(stateBytes, &state); err != nil {
		return fmt.Errorf("decode CMS Metric Rule Template test state: %w", err)
	}
	var resources []json.RawMessage
	if err := json.Unmarshal(state["resources"], &resources); err != nil {
		return fmt.Errorf("decode CMS Metric Rule Template test state resources: %w", err)
	}

	remaining := make([]json.RawMessage, 0, len(resources))
	removed := 0
	for _, rawResource := range resources {
		var resource struct {
			Mode string `json:"mode"`
			Type string `json:"type"`
			Name string `json:"name"`
		}
		if err := json.Unmarshal(rawResource, &resource); err != nil {
			return fmt.Errorf("decode CMS Metric Rule Template test state resource: %w", err)
		}
		if resource.Mode == "managed" && resource.Type == "alicloud_cms_metric_rule_template" && resource.Name == "default" {
			removed++
			continue
		}
		remaining = append(remaining, rawResource)
	}
	if removed != 1 {
		return fmt.Errorf("expected one alicloud_cms_metric_rule_template.default state entry, got %d", removed)
	}

	state["resources"], err = json.Marshal(remaining)
	if err != nil {
		return fmt.Errorf("encode CMS Metric Rule Template test state resources: %w", err)
	}
	updatedState, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("encode CMS Metric Rule Template test state: %w", err)
	}
	return testAccReplaceCmsMetricRuleTemplateState(statePath, updatedState)
}

func testAccReplaceCmsMetricRuleTemplateState(statePath string, updatedState []byte) error {
	stateInfo, err := os.Stat(statePath)
	if err != nil {
		return fmt.Errorf("stat CMS Metric Rule Template test state: %w", err)
	}
	temporaryState, err := os.CreateTemp(filepath.Dir(statePath), ".terraform.tfstate-")
	if err != nil {
		return fmt.Errorf("create temporary CMS Metric Rule Template test state: %w", err)
	}
	temporaryStatePath := temporaryState.Name()
	defer os.Remove(temporaryStatePath)
	if _, err := temporaryState.Write(updatedState); err != nil {
		temporaryState.Close()
		return fmt.Errorf("write temporary CMS Metric Rule Template test state: %w", err)
	}
	if err := temporaryState.Chmod(stateInfo.Mode().Perm()); err != nil {
		temporaryState.Close()
		return fmt.Errorf("set temporary CMS Metric Rule Template test state permissions: %w", err)
	}
	if err := temporaryState.Close(); err != nil {
		return fmt.Errorf("close temporary CMS Metric Rule Template test state: %w", err)
	}
	if err := os.Rename(temporaryStatePath, statePath); err != nil {
		return fmt.Errorf("replace CMS Metric Rule Template test state: %w", err)
	}
	return nil
}

func testAccCheckCmsMetricRuleTemplateAlertTemplatesPeriodCleared(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("can't find resource by id: %s", resourceId)
		}
		for key, value := range rs.Primary.Attributes {
			if strings.HasPrefix(key, "alert_templates.") && strings.HasSuffix(key, ".period") && value != "" && value != "0" {
				return fmt.Errorf("expected alert_templates period to be cleared, got %s=%q", key, value)
			}
		}
		return nil
	}
}
