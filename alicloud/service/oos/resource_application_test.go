package oos_test

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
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
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/oos"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	testterraform "github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func init() {
	resource.AddTestSweepers(
		"alicloud_oos_application",
		&resource.Sweeper{
			Name: "alicloud_oos_application",
			F:    testSweepOOSApplication,
		})
}

func testSweepOOSApplication(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	client := rawClient.(*tfclient.AliyunClient)
	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}
	action := "ListApplications"
	request := map[string]interface{}{}
	request["MaxResults"] = helper.PageSizeXLarge

	var response map[string]interface{}
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(1*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("oos", "2019-06-01", action, nil, request, true)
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

		resp, err := jsonpath.Get("$.Applications", response)
		totalCount, formatErr := convert.FormatInt(response["TotalCount"])
		if formatErr != nil {
			return formatErr
		}
		if totalCount != 0 && err != nil {
			log.Printf("[ERROR] Getting resource %s attribute by path %s failed!!! Body: %v.", "$.Applications", action, err)
			return nil
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})

			if _, ok := item["Name"]; !ok {
				continue
			}
			skip := true
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(item["Name"].(string)), strings.ToLower(prefix)) {
					skip = false
				}
			}
			if skip {
				log.Printf("[INFO] Skipping OOS Application: %s", item["Name"].(string))
				continue
			}
			action := "DeleteApplication"
			request := map[string]interface{}{
				"Name": item["Name"],
			}
			_, err = client.RpcPost("oos", "2019-06-01", action, nil, request, false)
			if err != nil {
				log.Printf("[ERROR] Failed to delete OOS Application (%s): %s", item["Name"].(string), err)
			}
			log.Printf("[INFO] Delete OOS Application success: %s ", item["Name"].(string))
		}
		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}
	return nil
}

func TestAccAliCloudOOSApplication_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_oos_application.default"
	acctest.CheckoutSupportedRegions(t, true, config.OOSApplicationSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AlicloudOOSApplicationMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return oos.NewOosService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeOosApplication")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%soosapplication%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudOOSApplicationBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"application_name":  name,
					"description":       name,
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
					"tags": map[string]string{
						"Created": "Tf1",
						"For":     "test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"application_name":  name,
						"description":       name,
						"resource_group_id": acctest.CHECKSET,
						"tags.%":            "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_alarm_rules_before_update"},
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"application_name": name + "-renamed",
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"application_name": name,
					"description":      name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "update",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_alarm_rules_before_update"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "Tf2",
						"From":    "Tf2",
						"For":     "test1",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%": "3",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_alarm_rules_before_update"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name,
					"tags": map[string]string{
						"Created": "Tf1",
						"For":     "test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name,
						"tags.%":      "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_alarm_rules_before_update"},
			},
		},
	})
}

func TestAccAliCloudOOSApplication_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_oos_application.default"
	acctest.CheckoutSupportedRegions(t, true, config.OOSApplicationSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AlicloudOOSApplicationMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return oos.NewOosService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeOosApplication")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%soosapplication%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudOOSApplicationBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"application_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"application_name": name,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_alarm_rules_before_update"},
			},
		},
	})
}

func TestAccAliCloudOOSApplication_alarmConfig(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_oos_application.default"
	acctest.CheckoutSupportedRegions(t, true, config.OOSApplicationSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AlicloudOOSApplicationMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return oos.NewOosService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeOosApplication")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%soosapplication%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudOOSApplicationAlarmConfigDependence)
	workingDir := t.TempDir()
	persistentImportTarget := ""
	t.Cleanup(func() {
		if !t.Failed() || persistentImportTarget == "" {
			return
		}
		cleanupOOSApplicationAfterFailedImport(t, acctest.Provider.Meta().(*tfclient.AliyunClient), true, persistentImportTarget)
	})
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
					"application_name":                 name,
					"application_source":               `{\"Platform\":\"gitee\",\"Owner\":\"aliyun-computenest\",\"RepoName\":\"aliyun-computenest/java-springboot-demo\",\"Name\":\"java-springboot-demo\"}`,
					"service_id":                       "${data.alicloud_compute_nest_service_instances.default.service_instances.0.service.0.service_id}",
					"deployment_type":                  "ECS",
					"delete_alarm_rules_before_update": false,
					"alarm_config": []map[string]interface{}{
						{
							"template_ids":     []string{"${alicloud_cms_metric_rule_template.default.id}"},
							"health_check_url": "/healthcheck/tcp50122",
							"contact_groups":   []string{"${alicloud_cms_alarm_contact_group.default.id}"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"application_name":   name,
						"application_source": `{"Platform":"gitee","Owner":"aliyun-computenest","RepoName":"aliyun-computenest/java-springboot-demo","Name":"java-springboot-demo"}`,
						"deployment_type":    "ECS",
						"alarm_config.#":     "1",
					}),
					resource.TestCheckResourceAttr(resourceId, "alarm_config.0.health_check_url", "/healthcheck/tcp50122"),
					resource.TestCheckTypeSetElemAttrPair(resourceId, "alarm_config.0.template_ids.*", "alicloud_cms_metric_rule_template.default", "id"),
					resource.TestCheckTypeSetElemAttrPair(resourceId, "alarm_config.0.contact_groups.*", "alicloud_cms_alarm_contact_group.default", "id"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_alarm_rules_before_update"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"application_source":               `{\"Platform\":\"gitee\",\"Owner\":\"aliyun-computenest\",\"RepoName\":\"aliyun-computenest/java-springboot-demo\",\"Name\":\"updated\"}`,
					"delete_alarm_rules_before_update": true,
					"alarm_config": []map[string]interface{}{
						{
							"template_ids":     []string{"${alicloud_cms_metric_rule_template.default0.id}"},
							"health_check_url": "/healthcheck/tcp50123",
							"contact_groups":   []string{"${alicloud_cms_alarm_contact_group.default0.id}"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"application_source":               `{"Platform":"gitee","Owner":"aliyun-computenest","RepoName":"aliyun-computenest/java-springboot-demo","Name":"updated"}`,
						"delete_alarm_rules_before_update": "true",
						"alarm_config.#":                   "1",
					}),
					resource.TestCheckResourceAttr(resourceId, "alarm_config.0.health_check_url", "/healthcheck/tcp50123"),
					resource.TestCheckTypeSetElemAttrPair(resourceId, "alarm_config.0.template_ids.*", "alicloud_cms_metric_rule_template.default0", "id"),
					resource.TestCheckTypeSetElemAttrPair(resourceId, "alarm_config.0.contact_groups.*", "alicloud_cms_alarm_contact_group.default0", "id"),
				),
			},
			{
				ResourceName: resourceId,
				ImportState:  true,
				ImportStateIdFunc: func(state *testterraform.State) (string, error) {
					resourceState, ok := state.RootModule().Resources[resourceId]
					if !ok || resourceState.Primary == nil || resourceState.Primary.ID == "" {
						return "", fmt.Errorf("OOS Application %s is missing from the pre-import state", resourceId)
					}
					if err := testAccRemoveOOSApplicationFromState(workingDir, resourceState.Primary.ID); err != nil {
						return "", err
					}
					persistentImportTarget = resourceState.Primary.ID
					return resourceState.Primary.ID, nil
				},
				ImportStateVerify:       true,
				ImportStatePersist:      true,
				ImportStateVerifyIgnore: []string{"delete_alarm_rules_before_update"},
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"application_source":               acctest.REMOVEKEY,
					"service_id":                       acctest.REMOVEKEY,
					"deployment_type":                  acctest.REMOVEKEY,
					"delete_alarm_rules_before_update": acctest.REMOVEKEY,
					"alarm_config":                     acctest.REMOVEKEY,
				}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"delete_alarm_rules_before_update": true,
					"alarm_config":                     []map[string]interface{}{{}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delete_alarm_rules_before_update": "true",
						"alarm_config.#":                   "1",
						"alarm_config.0.health_check_url":  "",
						"alarm_config.0.template_ids.#":    "0",
						"alarm_config.0.contact_groups.#":  "0",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_alarm_rules_before_update"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"delete_alarm_rules_before_update": true,
					"alarm_config": []map[string]interface{}{
						{
							"health_check_url": "/healthcheck/tcp50124",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delete_alarm_rules_before_update": "true",
						"alarm_config.#":                   "1",
						"alarm_config.0.health_check_url":  "/healthcheck/tcp50124",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_alarm_rules_before_update"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description":                      name + "update",
					"delete_alarm_rules_before_update": true,
					"alarm_config": []map[string]interface{}{
						{
							"health_check_url": "/healthcheck/tcp50124",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":                      name + "update",
						"delete_alarm_rules_before_update": "true",
						"alarm_config.#":                   "1",
						"alarm_config.0.health_check_url":  "/healthcheck/tcp50124",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_alarm_rules_before_update"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"delete_alarm_rules_before_update": false,
					"alarm_config":                     acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delete_alarm_rules_before_update": "false",
						"alarm_config.#":                   "1",
						"alarm_config.0.health_check_url":  "/healthcheck/tcp50124",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_alarm_rules_before_update"},
			},
		},
	})
}

func testAccOOSApplicationAlarmConfigContractConfig(name, mode string) string {
	alarmConfig := ""
	switch mode {
	case "nonempty":
		alarmConfig = `alarm_config {
  health_check_url = "/healthcheck/zero-block"
}`
	case "dynamic_empty":
		alarmConfig = `dynamic "alarm_config" {
  for_each = []
  content {}
}`
	case "empty":
		alarmConfig = `alarm_config {}`
	case "omit":
		alarmConfig = ""
	default:
		panic("unknown OOS Application alarm_config test mode")
	}
	return fmt.Sprintf(`
resource "alicloud_oos_application" "default" {
  application_name = %q
  description      = "DEL-04 contract regression"
  %s
}
`, name, alarmConfig)
}

func TestAccAliCloudOOSApplication_alarmConfigZeroBlock(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_oos_application.default"
	acctest.CheckoutSupportedRegions(t, true, config.OOSApplicationSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AlicloudOOSApplicationMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return oos.NewOosService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeOosApplication")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%soosapplication%d", acctest.DefaultRegionToTest, rand)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccOOSApplicationAlarmConfigContractConfig(name, "nonempty"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alarm_config.#":                  "1",
						"alarm_config.0.health_check_url": "/healthcheck/zero-block",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: testAccOOSApplicationAlarmConfigContractConfig(name, "dynamic_empty"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alarm_config.#":                  "1",
						"alarm_config.0.health_check_url": "/healthcheck/zero-block",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: testAccOOSApplicationAlarmConfigContractConfig(name, "empty"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alarm_config.#":                  "1",
						"alarm_config.0.health_check_url": "",
						"alarm_config.0.template_ids.#":   "0",
						"alarm_config.0.contact_groups.#": "0",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: testAccOOSApplicationAlarmConfigContractConfig(name, "omit"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alarm_config.#":                  "1",
						"alarm_config.0.health_check_url": "",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

var AlicloudOOSApplicationMap0 = map[string]string{}

func AlicloudOOSApplicationBasicDependence0(name string) string {
	return fmt.Sprintf(` 
variable "name" {
  default = "%s"
}
data "alicloud_resource_manager_resource_groups" "default" {
  name_regex = "default"
}

`, name)
}

func AlicloudOOSApplicationAlarmConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}
data "alicloud_resource_manager_resource_groups" "default" {
  name_regex = "default"
}
data "alicloud_compute_nest_service_instances" "default" {
  name_regex = "^tf-test-backup-dep$"
}
resource "alicloud_cms_alarm_contact_group" "default" {
  alarm_contact_group_name = "${var.name}-group-a"
}
resource "alicloud_cms_alarm_contact_group" "default0" {
  alarm_contact_group_name = "${var.name}-group-b"
}
resource "alicloud_cms_metric_rule_template" "default" {
  metric_rule_template_name = "${var.name}-template-a"
  alert_templates {
    category    = "ecs"
    metric_name = "cpu_total"
    namespace   = "acs_ecs_dashboard"
    rule_name   = "${var.name}-rule-a"
    escalations {
      critical {
        comparison_operator = "GreaterThanThreshold"
        statistics          = "Average"
        threshold           = "90"
        times               = "1"
      }
    }
  }
}
resource "alicloud_cms_metric_rule_template" "default0" {
  metric_rule_template_name = "${var.name}-template-b"
  alert_templates {
    category    = "ecs"
    metric_name = "cpu_total"
    namespace   = "acs_ecs_dashboard"
    rule_name   = "${var.name}-rule-b"
    escalations {
      critical {
        comparison_operator = "GreaterThanThreshold"
        statistics          = "Average"
        threshold           = "90"
        times               = "1"
      }
    }
  }
}
`, name)
}

func TestUnitAlicloudOOSApplication(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	d, _ := schema.InternalMap(p["alicloud_oos_application"].Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p["alicloud_oos_application"].Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	for key, value := range map[string]interface{}{
		"application_name":                 "application_name",
		"description":                      "description",
		"resource_group_id":                "resource_group_id",
		"application_source":               `{"Platform":"github","Owner":"githubUser","RepoName":"githubUser/repoName"}`,
		"service_id":                       "service-79538e30e44541b699d8",
		"deployment_type":                  "ECS",
		"delete_alarm_rules_before_update": false,
		"alarm_config": []interface{}{map[string]interface{}{
			"template_ids":     []interface{}{"template-id"},
			"health_check_url": "/healthcheck",
			"contact_groups":   []interface{}{"contact-group"},
		}},
		"tags": map[string]string{
			"Created": "Tf1",
			"For":     "test",
		},
	} {
		err := dCreate.Set(key, value)
		assert.Nil(t, err)
		err = d.Set(key, value)
		assert.Nil(t, err)
	}
	t.Run("ReadBackSchemaComputed", func(t *testing.T) {
		for _, key := range []string{"application_source", "service_id", "deployment_type", "alarm_config"} {
			assert.True(t, p["alicloud_oos_application"].Schema[key].Computed, key)
		}
		assert.False(t, p["alicloud_oos_application"].Schema["application_name"].ForceNew)
	})
	t.Run("ApplicationSourceValidation", func(t *testing.T) {
		validate := p["alicloud_oos_application"].Schema["application_source"].ValidateFunc
		for _, value := range []string{"", "not-json", "[]", "null", "true", "0", `""`} {
			_, errors := validate(value, "application_source")
			assert.NotEmpty(t, errors, value)
		}
		_, errors := validate(`{"Platform":"github","Owner":"githubUser","RepoName":"githubUser/repoName"}`, "application_source")
		assert.Empty(t, errors)
	})
	// Explicit test account fields keep the mocked lifecycle hermetic.
	t.Setenv("ALICLOUD_ACCESS_KEY", "test-access")
	t.Setenv("ALICLOUD_SECRET_KEY", "test-secret")
	t.Setenv("ALICLOUD_SECURITY_TOKEN", "")
	t.Setenv("ALICLOUD_ACCOUNT_ID", "1234567890123456")
	t.Setenv("ALICLOUD_ACCOUNT_TYPE", "Domestic")
	t.Setenv("ALIBABA_CLOUD_ENDPOINT_OOS", "oos.cn-hangzhou.aliyuncs.com")
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-hangzhou"
	}
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"Application": map[string]interface{}{
			"Description":     "description",
			"Name":            "MockName",
			"ResourceGroupId": "resource_group_id",
			"Tags": map[string]interface{}{
				"Created": "Tf1",
				"For":     "test",
			},
			"ApplicationSource": `{"Platform":"github","Owner":"githubUser","RepoName":"githubUser/repoName"}`,
			"ServiceId":         "service-79538e30e44541b699d8",
			"DeploymentType":    "ECS",
			"AlarmConfig": map[string]interface{}{
				"TemplateIds":    []interface{}{"template-id"},
				"HealthCheckUrl": "/healthcheck",
				"ContactGroups":  []interface{}{"contact-group"},
			},
		},
	}

	responseMock := map[string]func(errorCode string) (map[string]interface{}, error){
		"RetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       tea.String(errorCode),
				Data:       tea.String(errorCode),
				Message:    tea.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"NotFoundError": func(errorCode string) (map[string]interface{}, error) {
			return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_oos_application", "MockName"))
		},
		"NoRetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       tea.String(errorCode),
				Data:       tea.String(errorCode),
				Message:    tea.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"CreateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"UpdateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"DeleteNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"ReadNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
	}
	t.Run("ApplicationSourceRejectedBeforeWrite", func(t *testing.T) {
		rpcCalls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, _ string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			rpcCalls++
			return nil, nil
		})
		defer patches.Reset()
		diags := acctest.Provider.ValidateResource("alicloud_oos_application", terraform.NewResourceConfigRaw(map[string]interface{}{
			"application_name":   "MockName",
			"application_source": "",
		}))
		assert.True(t, diags.HasError())
		assert.Contains(t, fmt.Sprint(diags), "application_source")
		assert.Zero(t, rpcCalls)
	})
	t.Run("PersistentImportCleanupOwnership", func(t *testing.T) {
		actions := []string{}
		typedClient := rawClient.(*tfclient.AliyunClient)
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, body map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			actionName := tea.StringValue(action)
			actions = append(actions, actionName)
			if actionName == "GetApplication" {
				return map[string]interface{}{"Application": map[string]interface{}{"Name": "MockName"}}, nil
			}
			if actionName == "DeleteApplication" {
				assert.Equal(t, "MockName", body["Name"])
				assert.Equal(t, typedClient.RegionId, body["RegionId"])
			}
			return map[string]interface{}{}, nil
		})
		defer patches.Reset()
		cleanupOOSApplicationAfterFailedImport(t, typedClient, false, "MockName")
		cleanupOOSApplicationAfterFailedImport(t, typedClient, true, "")
		assert.Empty(t, actions)
		cleanupOOSApplicationAfterFailedImport(t, typedClient, true, "MockName")
		assert.Equal(t, []string{"GetApplication", "DeleteApplication"}, actions)
	})
	// Create
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, _ string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       tea.String("loadEndpoint error"),
				Data:       tea.String("loadEndpoint error"),
				Message:    tea.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := oos.ResourceAlicloudOosApplicationCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := oos.ResourceAlicloudOosApplicationCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := false
		var requestBody map[string]interface{}
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, body map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if tea.StringValue(action) == "CreateApplication" {
				requestBody = body
			}
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := oos.ResourceAlicloudOosApplicationCreate(dCreate, rawClient)
		patches.Reset()
		assert.Nil(t, err)
		assert.Equal(t, `{"Platform":"github","Owner":"githubUser","RepoName":"githubUser/repoName"}`, requestBody["ApplicationSource"])
		assert.Equal(t, "service-79538e30e44541b699d8", requestBody["ServiceId"])
		assert.Equal(t, "ECS", requestBody["DeploymentType"])
		assert.JSONEq(t, `{"TemplateIds":["template-id"],"HealthCheckUrl":"/healthcheck","ContactGroups":["contact-group"]}`, requestBody["AlarmConfig"].(string))
		assert.Equal(t, `{"Platform":"github","Owner":"githubUser","RepoName":"githubUser/repoName"}`, dCreate.Get("application_source"))
		assert.Equal(t, "service-79538e30e44541b699d8", dCreate.Get("service_id"))
		assert.Equal(t, "ECS", dCreate.Get("deployment_type"))
		alarmConfig := dCreate.Get("alarm_config").([]interface{})[0].(map[string]interface{})
		assert.Equal(t, "/healthcheck", alarmConfig["health_check_url"])
		assert.Equal(t, []interface{}{"template-id"}, alarmConfig["template_ids"].(*schema.Set).List())
		assert.Equal(t, []interface{}{"contact-group"}, alarmConfig["contact_groups"].(*schema.Set).List())
	})

	// Set ID for Update and Delete Method
	d.SetId("MockName")
	// Update
	t.Run("UpdateClientAbnormal", func(t *testing.T) {
		priorState := d.State()
		diff := terraform.NewInstanceDiff()
		diff.Attributes["description"] = &terraform.ResourceAttrDiff{Old: "description", New: "description_update"}
		resourceData, _ := schema.InternalMap(p["alicloud_oos_application"].Schema).Data(priorState, diff)
		resourceData.SetId(d.Id())
		updateCalled := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, action string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			if action == "UpdateApplication" {
				updateCalled = true
				return nil, &tea.SDKError{
					Code:       tea.String("loadEndpoint error"),
					Data:       tea.String("loadEndpoint error"),
					Message:    tea.String("loadEndpoint error"),
					StatusCode: tea.Int(400),
				}
			}
			return responseMock["ReadNormal"]("")
		})

		err := oos.ResourceAlicloudOosApplicationUpdate(resourceData, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
		assert.True(t, updateCalled)
	})

	t.Run("UpdateApplicationAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"description", "tags", "application_source", "delete_alarm_rules_before_update"} {
			switch p["alicloud_oos_application"].Schema[key].Type {
			case schema.TypeString:
				value := d.Get(key).(string) + "_update"
				if key == "application_source" {
					value = `{"Platform":"github","Owner":"githubUser","RepoName":"githubUser/repoNameUpdated"}`
				}
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: value}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeInt:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.Itoa(d.Get(key).(int)), New: strconv.Itoa(3)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_oos_application"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		err := oos.ResourceAlicloudOosApplicationUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateApplicationNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"description", "tags", "application_source", "delete_alarm_rules_before_update"} {
			switch p["alicloud_oos_application"].Schema[key].Type {
			case schema.TypeString:
				value := d.Get(key).(string) + "_update"
				if key == "application_source" {
					value = `{"Platform":"github","Owner":"githubUser","RepoName":"githubUser/repoNameUpdated"}`
				}
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: value}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeInt:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.Itoa(d.Get(key).(int)), New: strconv.Itoa(3)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_oos_application"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		retryFlag := false
		noRetryFlag := false
		var requestBody map[string]interface{}
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, body map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if tea.StringValue(action) == "UpdateApplication" {
				requestBody = body
			}
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		err := oos.ResourceAlicloudOosApplicationUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.Nil(t, err)
		assert.Equal(t, `{"Platform":"github","Owner":"githubUser","RepoName":"githubUser/repoNameUpdated"}`, requestBody["ApplicationSource"])
		assert.Equal(t, true, requestBody["DeleteAlarmRulesBeforeUpdate"])
	})

	t.Run("UpdateApplicationKeepsDeleteAlarmRulesEnabled", func(t *testing.T) {
		priorState := d.State()
		priorState.Attributes["delete_alarm_rules_before_update"] = "true"
		diff := terraform.NewInstanceDiff()
		diff.Attributes["description"] = &terraform.ResourceAttrDiff{Old: "description", New: "description_update"}
		resourceData, _ := schema.InternalMap(p["alicloud_oos_application"].Schema).Data(priorState, diff)
		resourceData.SetId(d.Id())
		var requestBody map[string]interface{}
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, body map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if tea.StringValue(action) == "UpdateApplication" {
				requestBody = body
			}
			return responseMock["UpdateNormal"]("")
		})
		err := oos.ResourceAlicloudOosApplicationUpdate(resourceData, rawClient)
		patches.Reset()
		assert.Nil(t, err)
		assert.Equal(t, "description_update", requestBody["Description"])
		assert.Equal(t, true, requestBody["DeleteAlarmRulesBeforeUpdate"])
		assert.JSONEq(t, `{"TemplateIds":["template-id"],"HealthCheckUrl":"/healthcheck","ContactGroups":["contact-group"]}`, requestBody["AlarmConfig"].(string))
	})

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, _ string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       tea.String("loadEndpoint error"),
				Data:       tea.String("loadEndpoint error"),
				Message:    tea.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := oos.ResourceAlicloudOosApplicationDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := oos.ResourceAlicloudOosApplicationDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := oos.ResourceAlicloudOosApplicationDelete(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	t.Run("DeleteIsExpectedErrors", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("EntityNotExists.Application")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := oos.ResourceAlicloudOosApplicationDelete(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	//Read
	t.Run("ReadZeroAlarmConfig", func(t *testing.T) {
		resourceData, _ := schema.InternalMap(p["alicloud_oos_application"].Schema).Data(nil, nil)
		resourceData.SetId("MockName")
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return map[string]interface{}{"Application": map[string]interface{}{
				"Name":        "MockName",
				"AlarmConfig": map[string]interface{}{"HealthCheckUrl": ""},
			}}, nil
		})
		err := oos.ResourceAlicloudOosApplicationRead(resourceData, rawClient)
		patches.Reset()
		assert.Nil(t, err)
		configs := resourceData.Get("alarm_config").([]interface{})
		if assert.Len(t, configs, 1) {
			config := configs[0].(map[string]interface{})
			assert.Equal(t, "", config["health_check_url"])
			assert.Empty(t, config["template_ids"].(*schema.Set).List())
			assert.Empty(t, config["contact_groups"].(*schema.Set).List())
		}
	})

	t.Run("ReadDescribeOosApplicationNotFound", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			NotFoundFlag := true
			noRetryFlag := false
			if NotFoundFlag {
				return responseMock["NotFoundError"]("ResourceNotfound")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NoRetryError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := oos.ResourceAlicloudOosApplicationRead(d, rawClient)
		patcheDorequest.Reset()
		assert.Nil(t, err)
	})

	t.Run("ReadDescribeOosApplicationAbnormal", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			retryFlag := false
			noRetryFlag := true
			if retryFlag {
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := oos.ResourceAlicloudOosApplicationRead(d, rawClient)
		patcheDorequest.Reset()
		assert.NotNil(t, err)
	})
}

func cleanupOOSApplicationAfterFailedImport(t *testing.T, applicationClient *tfclient.AliyunClient, failed bool, target string) {
	if !failed || target == "" {
		return
	}
	_, err := oos.NewOosService(applicationClient).DescribeOosApplication(target)
	if errs.NotFoundError(err) {
		return
	}
	if err != nil {
		t.Errorf("check OOS Application %s after failed persistent import: %v", target, err)
		return
	}
	_, err = applicationClient.RpcPost("oos", "2019-06-01", "DeleteApplication", nil, map[string]interface{}{
		"Name":     target,
		"RegionId": applicationClient.RegionId,
	}, false)
	if err != nil && !errs.NotFoundError(err) {
		t.Errorf("delete OOS Application %s after failed persistent import: %v", target, err)
	}
}

func testAccRemoveOOSApplicationFromState(workingDir, expectedID string) error {
	statePaths, err := filepath.Glob(filepath.Join(workingDir, "work*", "terraform.tfstate"))
	if err != nil {
		return fmt.Errorf("locate OOS Application test state: %w", err)
	}
	type stateResource struct {
		Mode      string `json:"mode"`
		Type      string `json:"type"`
		Name      string `json:"name"`
		Instances []struct {
			Attributes map[string]interface{} `json:"attributes"`
		} `json:"instances"`
	}
	var selectedPath string
	var selectedState map[string]json.RawMessage
	var selectedResources []json.RawMessage
	for _, statePath := range statePaths {
		stateBytes, err := os.ReadFile(statePath)
		if err != nil {
			return fmt.Errorf("read OOS Application test state: %w", err)
		}
		var state map[string]json.RawMessage
		if err := json.Unmarshal(stateBytes, &state); err != nil {
			return fmt.Errorf("decode OOS Application test state: %w", err)
		}
		var resources []json.RawMessage
		if err := json.Unmarshal(state["resources"], &resources); err != nil {
			return fmt.Errorf("decode OOS Application test state resources: %w", err)
		}
		targetFound := false
		fixtureFound := false
		for _, rawResource := range resources {
			var resource stateResource
			if err := json.Unmarshal(rawResource, &resource); err != nil {
				return fmt.Errorf("decode OOS Application test state resource: %w", err)
			}
			if resource.Mode != "managed" {
				continue
			}
			if resource.Type == "alicloud_cms_metric_rule_template" && resource.Name == "default0" {
				fixtureFound = true
			}
			if resource.Type == "alicloud_oos_application" && resource.Name == "default" && len(resource.Instances) == 1 && resource.Instances[0].Attributes["application_name"] == expectedID {
				targetFound = true
			}
		}
		if targetFound && fixtureFound {
			if selectedPath != "" {
				return fmt.Errorf("found multiple OOS Application main test states")
			}
			selectedPath = statePath
			selectedState = state
			selectedResources = resources
		}
	}
	if selectedPath == "" {
		return fmt.Errorf("OOS Application main test state with its CMS fixture was not found")
	}

	remaining := make([]json.RawMessage, 0, len(selectedResources))
	removed := 0
	for _, rawResource := range selectedResources {
		var resource stateResource
		if err := json.Unmarshal(rawResource, &resource); err != nil {
			return fmt.Errorf("decode selected OOS Application state resource: %w", err)
		}
		if resource.Mode == "managed" && resource.Type == "alicloud_oos_application" && resource.Name == "default" {
			removed++
			continue
		}
		remaining = append(remaining, rawResource)
	}
	if removed != 1 {
		return fmt.Errorf("expected one alicloud_oos_application.default state entry, got %d", removed)
	}
	selectedState["resources"], err = json.Marshal(remaining)
	if err != nil {
		return fmt.Errorf("encode OOS Application test state resources: %w", err)
	}
	updatedState, err := json.Marshal(selectedState)
	if err != nil {
		return fmt.Errorf("encode OOS Application test state: %w", err)
	}
	stateInfo, err := os.Stat(selectedPath)
	if err != nil {
		return fmt.Errorf("stat OOS Application test state: %w", err)
	}
	temporaryState, err := os.CreateTemp(filepath.Dir(selectedPath), ".terraform.tfstate-")
	if err != nil {
		return fmt.Errorf("create temporary OOS Application test state: %w", err)
	}
	temporaryStatePath := temporaryState.Name()
	defer os.Remove(temporaryStatePath)
	if _, err := temporaryState.Write(updatedState); err != nil {
		temporaryState.Close()
		return fmt.Errorf("write temporary OOS Application test state: %w", err)
	}
	if err := temporaryState.Chmod(stateInfo.Mode().Perm()); err != nil {
		temporaryState.Close()
		return fmt.Errorf("set temporary OOS Application test state permissions: %w", err)
	}
	if err := temporaryState.Close(); err != nil {
		return fmt.Errorf("close temporary OOS Application test state: %w", err)
	}
	if err := os.Rename(temporaryStatePath, selectedPath); err != nil {
		return fmt.Errorf("replace OOS Application test state: %w", err)
	}
	return nil
}
