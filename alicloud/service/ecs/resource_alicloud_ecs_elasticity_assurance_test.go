package ecs_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// collection-order: bypass instance_type -- pre-existing stock Required+ForceNew TypeList unchanged by this PR (identical to base ad3b149f); the resource documents and Read only a single allocated instance type, so a two-member convergent reorder apply cannot be constructed without changing stock behavior.
// collection-order: bypass zone_ids -- pre-existing stock Required+ForceNew TypeList unchanged by this PR (identical to base ad3b149f); the resource documents and Read only a single allocated zone, so a two-member convergent reorder apply cannot be constructed without changing stock behavior.

// Case 1
func TestAccAliCloudEcsElasticityAssurance_basic1716(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_elasticity_assurance.default"
	ra := resourceAttrInit(resourceId, AliCloudEcsElasticityAssuranceMap1716)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsElasticityAssurance")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sEcsElasticityAssurance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsElasticityAssuranceBasicDependence1716)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_amount":                     "1",
					"description":                         "before",
					"zone_ids":                            []string{"${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}"},
					"private_pool_options_name":           name,
					"period":                              "1",
					"private_pool_options_match_criteria": "Open",
					"instance_type":                       []string{"${data.alicloud_instance_types.default.instance_types.0.id}"},
					"period_unit":                         "Month",
					"auto_renew":                          "true",
					"auto_renew_period":                   "2",
					"auto_renew_period_unit":              "Year",
					"assurance_times":                     "Unlimited",
					"start_time":                          time.Now().Add(1 * time.Hour).Format("2006-01-02T15:04:05Z"),
					"resource_group_id":                   "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_amount":                     "1",
						"description":                         "before",
						"zone_ids.#":                          "1",
						"private_pool_options_name":           name,
						"period":                              "1",
						"private_pool_options_match_criteria": "Open",
						"instance_type.#":                     "1",
						"period_unit":                         "Month",
						"auto_renew":                          "true",
						"auto_renew_period":                   "2",
						"auto_renew_period_unit":              "Year",
						"assurance_times":                     "Unlimited",
						"start_time":                          CHECKSET,
						"resource_group_id":                   CHECKSET,
						"tags.%":                              "2",
						"tags.Created":                        "TF",
						"tags.For":                            "Test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"period", "period_unit"},
			},
		},
	})
}

func TestAccAliCloudEcsElasticityAssurance_basic1717(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_elasticity_assurance.default"
	ra := resourceAttrInit(resourceId, AliCloudEcsElasticityAssuranceMap1716)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsElasticityAssurance")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sEcsElasticityAssurance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsElasticityAssuranceBasicDependence1716)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_ids":          []string{"${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}"},
					"instance_type":     []string{"${data.alicloud_instance_types.default.instance_types.0.id}"},
					"instance_amount":   "1",
					"auto_renew":        "true",
					"auto_renew_period": "1",
					"period_unit":       "Month",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_ids.#":        "1",
						"instance_type.#":   "1",
						"instance_amount":   "1",
						"auto_renew":        "true",
						"auto_renew_period": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_pool_options_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_pool_options_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "after_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "after_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_amount": "3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_amount": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_renew": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_renew":             "true",
					"auto_renew_period":      "2",
					"auto_renew_period_unit": "Year",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew":             "true",
						"auto_renew_period":      "2",
						"auto_renew_period_unit": "Year",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": REMOVEKEY,
						"tags.For":     REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"period", "period_unit"},
			},
		},
	})
}

var AliCloudEcsElasticityAssuranceMap1716 = map[string]string{}

func AliCloudEcsElasticityAssuranceBasicDependence1716(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default"{
	status = "OK"
}

data "alicloud_instance_types" "default" {
	instance_type_family = "ecs.c6"
	cpu_core_count       = 2
	memory_size          = 4
}
`, name)
}

// Case 3: time-division elasticity assurance (PeriodUnit=Day + RecurrenceRules)
func TestAccAliCloudEcsElasticityAssurance_timeDivision(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_elasticity_assurance.default"
	ra := resourceAttrInit(resourceId, AliCloudEcsElasticityAssuranceMap1716)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsElasticityAssurance")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sEcsElasticityAssurance%d", acctest.DefaultRegionToTest, rand)
	baseTestAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsElasticityAssuranceBasicDependence1716)
	// Keep the raw HCL closing brace indented so the coverage scanner does not mistake it for the Go function end.
	otherConfig := `
resource "alicloud_ecs_elasticity_assurance" "other" {
  instance_amount                     = 1
  description                         = "other"
  zone_ids                            = [data.alicloud_instance_types.default.instance_types.0.availability_zones.0]
  private_pool_options_name           = "${var.name}-other"
  period                              = 1
  private_pool_options_match_criteria = "Open"
  instance_type                       = [data.alicloud_instance_types.default.instance_types.0.id]
  period_unit                         = "Month"
  assurance_times                     = "Unlimited"
  resource_group_id                   = data.alicloud_resource_manager_resource_groups.default.ids.0
 }
`
	testAccConfig := func(attributes map[string]interface{}) string {
		return baseTestAccConfig(attributes) + otherConfig
	}
	createdId := ""
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		IDRefreshName:            resourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					// The capacity is scaled down together with the schedule change below, so the update
					// path proves that InstanceAmount and other attributes are sent in separate requests.
					"instance_amount":                     "2",
					"zone_ids":                            []string{"${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}"},
					"instance_type":                       []string{"${data.alicloud_instance_types.default.instance_types.0.id}"},
					"private_pool_options_name":           name,
					"private_pool_options_match_criteria": "Open",
					"period":                              "7",
					"period_unit":                         "Day",
					"assurance_times":                     "Unlimited",
					"recurrence_rules": []map[string]interface{}{
						{
							// The documented permitted schedule change exercised by the update step
							// below starts from this weekly rule.
							"recurrence_type":  "Weekly",
							"recurrence_value": "1,2",
							"start_hour":       "4",
							"end_hour":         "8",
						},
						{
							// start_hour 0 is the documented lower bound and must survive Create and Read
							// instead of being treated as an omitted optional attribute.
							"recurrence_type":  "Daily",
							"recurrence_value": "1",
							"start_hour":       "0",
							"end_hour":         "4",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_amount":                     "2",
						"zone_ids.#":                          "1",
						"instance_type.#":                     "1",
						"private_pool_options_name":           name,
						"private_pool_options_match_criteria": "Open",
						"period":                              "7",
						"period_unit":                         "Day",
						"assurance_times":                     "Unlimited",
						"recurrence_rules.#":                  "2",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "recurrence_rules.*", map[string]string{
						"recurrence_type":  "Weekly",
						"recurrence_value": "1,2",
						"start_hour":       "4",
						"end_hour":         "8",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "recurrence_rules.*", map[string]string{
						"recurrence_type":  "Daily",
						"recurrence_value": "1",
						"start_hour":       "0",
						"end_hour":         "4",
					}),
					func(s *terraform.State) error {
						if rs := s.RootModule().Resources[resourceId]; rs != nil {
							createdId = rs.Primary.ID
						}
						if createdId == "" {
							return fmt.Errorf("the created assurance ID is missing from state")
						}
						return nil
					},
					testAccCheckEcsElasticityAssuranceReadIdentity(resourceId, "alicloud_ecs_elasticity_assurance.other"),
				),
			},
			{
				// Every successful create or update configuration step is followed by an import check.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"period_derived"},
			},
			{
				// A plannable import removes the old state in a copied working directory. An explicit
				// period matching the derived value now marks the value as configured in place
				// (period_derived true -> false, no API write), so the import plan reports that
				// one-time state adoption instead of being a no-op.
				ResourceName: resourceId,
				Config: testAccConfig(map[string]interface{}{
					"period": "7",
				}),
				ImportState:        true,
				ImportStateKind:    resource.ImportBlockWithID,
				ExpectNonEmptyPlan: true,
			},
			{
				// Omitting period after import retains the derived remote value instead of turning the
				// optional attribute's zero value into an in-place period change.
				ResourceName: resourceId,
				Config: testAccConfig(map[string]interface{}{
					"period": REMOVEKEY,
				}),
				ImportState:        true,
				ImportStateKind:    resource.ImportBlockWithID,
				ExpectNonEmptyPlan: false,
			},
			{
				// Omitting period_unit after import retains the derived remote value instead of
				// turning the optional attribute into an in-place period_unit change.
				ResourceName: resourceId,
				Config: testAccConfig(map[string]interface{}{
					"period_unit": REMOVEKEY,
				}),
				ImportState:        true,
				ImportStateKind:    resource.ImportBlockWithID,
				ExpectNonEmptyPlan: false,
			},
			{
				// The rules are stored as a set, so declaring the same rules in a different order must
				// produce an empty plan instead of proposing a change to the assurance.
				Config: testAccConfig(map[string]interface{}{
					"period":      "7",
					"period_unit": "Day",
					"recurrence_rules": []map[string]interface{}{
						{
							"recurrence_type":  "Daily",
							"recurrence_value": "1",
							"start_hour":       "0",
							"end_hour":         "4",
						},
						{
							"recurrence_type":  "Weekly",
							"recurrence_value": "1,2",
							"start_hour":       "4",
							"end_hour":         "8",
						},
					},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				// Removing the whole recurrence_rules block from an existing Day assurance must hit
				// the conditional requirement at plan time; the plan errors before apply, so the
				// existing object keeps its ID (asserted in the apply step below) and no write is sent.
				Config: testAccConfig(map[string]interface{}{
					"recurrence_rules": REMOVEKEY,
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s).*recurrence_rules must be specified when period_unit is Day.*`),
			},
			{
				// An explicit empty recurrence_rules collection is the second shape of the same
				// contract and must be rejected by the same conditional requirement without a write.
				Config: fmt.Sprintf(`
%s

resource "alicloud_ecs_elasticity_assurance" "default" {
  instance_amount                     = 2
  zone_ids                            = ["${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}"]
  instance_type                       = ["${data.alicloud_instance_types.default.instance_types.0.id}"]
  private_pool_options_name           = "%s"
  private_pool_options_match_criteria = "Open"
  period                              = 7
  period_unit                         = "Day"
  assurance_times                     = "Unlimited"
  dynamic "recurrence_rules" {
    for_each = []
    content {
      start_hour       = 0
      end_hour         = 4
      recurrence_type  = "Daily"
      recurrence_value = "1"
    }
  }
}
%s
`, AliCloudEcsElasticityAssuranceBasicDependence1716(name), name, otherConfig),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s).*recurrence_rules must be specified when period_unit is Day.*`),
			},
			{
				// A schedule change that keeps the total assured duration is applied in place: the
				// documented example moves Weekly 1,2 04:00-08:00 to Weekly 3,4 10:00-14:00. The Daily
				// rule becomes an equivalent seven-day Weekly rule at a different hour, preserving total
				// duration while modifying every rule field. The action
				// assertion proves the assurance is updated instead of replaced. PlanOnly steps skip the
				// pre-apply hook, so the action is asserted on the non-refresh plan.
				Config: testAccConfig(map[string]interface{}{
					"instance_amount": "1",
					"recurrence_rules": []map[string]interface{}{
						{
							"recurrence_type":  "Weekly",
							"recurrence_value": "3,4",
							"start_hour":       "10",
							"end_hour":         "14",
						},
						{
							"recurrence_type":  "Weekly",
							"recurrence_value": "0,1,2,3,4,5,6",
							"start_hour":       "1",
							"end_hour":         "5",
						},
					},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				// The permitted update converges after apply and keeps the assurance: the schedule is
				// replaced in place and the capacity is scaled down in the same apply, which the service
				// only allows in a separate request from the schedule.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"instance_amount": "1",
					"recurrence_rules": []map[string]interface{}{
						{
							"recurrence_type":  "Weekly",
							"recurrence_value": "3,4",
							"start_hour":       "10",
							"end_hour":         "14",
						},
						{
							"recurrence_type":  "Weekly",
							"recurrence_value": "0,1,2,3,4,5,6",
							"start_hour":       "1",
							"end_hour":         "5",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_amount":    "1",
						"recurrence_rules.#": "2",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "recurrence_rules.*", map[string]string{
						"recurrence_type":  "Weekly",
						"recurrence_value": "3,4",
						"start_hour":       "10",
						"end_hour":         "14",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "recurrence_rules.*", map[string]string{
						"recurrence_type":  "Weekly",
						"recurrence_value": "0,1,2,3,4,5,6",
						"start_hour":       "1",
						"end_hour":         "5",
					}),
					func(s *terraform.State) error {
						rs := s.RootModule().Resources[resourceId]
						if rs == nil {
							return fmt.Errorf("the assurance is missing from state after the permitted update")
						}
						if rs.Primary.ID != createdId {
							return fmt.Errorf("the permitted schedule change replaced the assurance: expected ID %s, got %s", createdId, rs.Primary.ID)
						}
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"period_derived"},
			},
			{
				// Changing period of an existing time-division assurance is expressed as a replacement,
				// so a single plan/apply recreates the assurance with the new purchase duration instead
				// of failing during planning. PlanOnly steps skip the pre-apply hook, so the action is
				// asserted on the non-refresh plan.
				Config: testAccConfig(map[string]interface{}{
					"period": "8",
					"recurrence_rules": []map[string]interface{}{
						{
							"recurrence_type":  "Weekly",
							"recurrence_value": "3,4",
							"start_hour":       "10",
							"end_hour":         "14",
						},
						{
							"recurrence_type":  "Weekly",
							"recurrence_value": "0,1,2,3,4,5,6",
							"start_hour":       "1",
							"end_hour":         "5",
						},
					},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
			},
			{
				Config: AliCloudEcsElasticityAssuranceBasicDependence1716(name) + otherConfig,
				Check:  testAccCheckEcsElasticityAssuranceNotFoundWithOther(&createdId, "alicloud_ecs_elasticity_assurance.other"),
			},
		},
	})
}

// Case 3b: monthly recurrence rules are created, read back and imported
func TestAccAliCloudEcsElasticityAssurance_timeDivisionMonthly(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_elasticity_assurance.default"
	ra := resourceAttrInit(resourceId, AliCloudEcsElasticityAssuranceMap1716)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsElasticityAssurance")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sEcsElasticityAssurance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsElasticityAssuranceBasicDependence1716)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_amount":                     "1",
					"zone_ids":                            []string{"${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}"},
					"instance_type":                       []string{"${data.alicloud_instance_types.default.instance_types.0.id}"},
					"private_pool_options_name":           name,
					"private_pool_options_match_criteria": "Open",
					"period":                              "30",
					"period_unit":                         "Day",
					"assurance_times":                     "Unlimited",
					"recurrence_rules": []map[string]interface{}{
						{
							"recurrence_type":  "Monthly",
							"recurrence_value": "1-15",
							"start_hour":       "0",
							"end_hour":         "8",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_amount":    "1",
						"period":             "30",
						"period_unit":        "Day",
						"recurrence_rules.#": "1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "recurrence_rules.*", map[string]string{
						"recurrence_type":  "Monthly",
						"recurrence_value": "1-15",
						"start_hour":       "0",
						"end_hour":         "8",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"period_derived"},
			},
		},
	})
}

// Case 4: invalid recurrence_rules must be rejected at plan time without crashing the provider
func TestAccAliCloudEcsElasticityAssurance_timeDivisionInvalidRules(t *testing.T) {
	resourceId := "alicloud_ecs_elasticity_assurance.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sEcsElasticityAssurance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsElasticityAssuranceBasicDependence1716)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_amount":                     "1",
					"zone_ids":                            []string{"${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}"},
					"instance_type":                       []string{"${data.alicloud_instance_types.default.instance_types.0.id}"},
					"private_pool_options_name":           name,
					"private_pool_options_match_criteria": "Open",
					"period":                              "7",
					"period_unit":                         "Day",
					"assurance_times":                     "Unlimited",
					"recurrence_rules": []map[string]interface{}{
						{
							"start_hour": "8",
						},
					},
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s).*recurrence_rules\.0: (start_hour|end_hour|recurrence_type|recurrence_value) must be specified.*`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"recurrence_rules": []map[string]interface{}{
						{
							"recurrence_type":  "Daily",
							"recurrence_value": "1",
							"start_hour":       "8",
							"end_hour":         "10",
						},
					},
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s).*at least 4 hours.*`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"period_unit": "Month",
					"recurrence_rules": []map[string]interface{}{
						{
							"recurrence_type":  "Daily",
							"recurrence_value": "1",
							"start_hour":       "8",
							"end_hour":         "12",
						},
					},
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s).*recurrence_rules can only be specified when period_unit is Day.*`),
			},
			{
				// recurrence_value is validated against the documented format of each recurrence_type
				Config: testAccConfig(map[string]interface{}{
					"period_unit": "Day",
					"recurrence_rules": []map[string]interface{}{
						{
							"recurrence_type":  "Daily",
							"recurrence_value": "32",
							"start_hour":       "8",
							"end_hour":         "12",
						},
					},
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s).*recurrence_value.*between 1 and 31.*`),
			},
			{
				// period is validated per period_unit: Month accepts 1 to 9 only
				Config: testAccConfig(map[string]interface{}{
					"period_unit":      "Month",
					"period":           "30",
					"recurrence_rules": REMOVEKEY,
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s).*when period_unit is Month, the value must be between 1 and 9.*`),
			},
			{
				// Weekly recurrence_value accepts days 0 to 6 only
				Config: testAccConfig(map[string]interface{}{
					"period_unit": "Day",
					"recurrence_rules": []map[string]interface{}{
						{
							"recurrence_type":  "Weekly",
							"recurrence_value": "7",
							"start_hour":       "8",
							"end_hour":         "12",
						},
					},
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s).*recurrence_value.*between 0 and 6.*`),
			},
			{
				// Monthly recurrence_value must be an ascending A-B range
				Config: testAccConfig(map[string]interface{}{
					"period_unit": "Day",
					"recurrence_rules": []map[string]interface{}{
						{
							"recurrence_type":  "Monthly",
							"recurrence_value": "5-1",
							"start_hour":       "8",
							"end_hour":         "12",
						},
					},
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s).*recurrence_value.*1 <= A <= B <= 31.*`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"period":      REMOVEKEY,
					"period_unit": "Day",
					"recurrence_rules": []map[string]interface{}{
						{
							"recurrence_type":  "Daily",
							"recurrence_value": "1",
							"start_hour":       "0",
							"end_hour":         "24",
						},
					},
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s).*when period_unit is Day, the value must be between 1 and 365.*`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"period":      "6",
					"period_unit": "Day",
					"recurrence_rules": []map[string]interface{}{
						{
							"recurrence_type":  "Daily",
							"recurrence_value": "1",
							"start_hour":       "0",
							"end_hour":         "24",
						},
					},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				// The service computes cumulative active time, so this reaches Create and must be rejected before purchase.
				Config: testAccConfig(map[string]interface{}{
					"period":      "7",
					"period_unit": "Day",
					"recurrence_rules": []map[string]interface{}{
						{
							"recurrence_type":  "Weekly",
							"recurrence_value": "1",
							"start_hour":       "0",
							"end_hour":         "4",
						},
					},
				}),
				ExpectError: regexp.MustCompile(`(?s).*cumulative assured time must be at least 10% of the total period.*`),
			},
			{
				// The schema caps the schedule at 20 rules.
				Config: testAccConfig(map[string]interface{}{
					"recurrence_rules": elasticityAssuranceConfiguredRules(21),
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s).*(Too many recurrence_rules blocks|No more than 20).*`),
			},
			{
				// Hour 24 and a valid Monthly range must pass plan-time validation.
				Config: testAccConfig(map[string]interface{}{
					"period":      "7",
					"period_unit": "Day",
					"recurrence_rules": []map[string]interface{}{
						{
							"recurrence_type":  "Monthly",
							"recurrence_value": "1-5",
							"start_hour":       "16",
							"end_hour":         "24",
						},
					},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// Case 5: the raw-config boundary checks behind CustomizeDiff are reachable from the resource's
// public lifecycle, so these regressions live in this acceptance-test file instead of an
// internal-package test.
func TestAccAliCloudEcsElasticityAssurance_timeDivisionRuleBoundaries(t *testing.T) {
	resourceId := "alicloud_ecs_elasticity_assurance.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sEcsElasticityAssurance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsElasticityAssuranceBasicDependence1716)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				// An attribute that is explicitly null must still be reported as missing. The decoded
				// rule cannot tell an omitted attribute from its zero value, so the check reads the
				// raw config inside CustomizeDiff.
				Config: fmt.Sprintf(`
%s

resource "alicloud_ecs_elasticity_assurance" "default" {
  instance_amount                     = 1
  zone_ids                            = ["${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}"]
  instance_type                       = ["${data.alicloud_instance_types.default.instance_types.0.id}"]
  private_pool_options_name           = "%s"
  private_pool_options_match_criteria = "Open"
  period                              = 7
  period_unit                         = "Day"
  assurance_times                     = "Unlimited"
  recurrence_rules {
    start_hour       = 8
    end_hour         = 12
    recurrence_type  = "Daily"
    recurrence_value = null
  }
}
`, AliCloudEcsElasticityAssuranceBasicDependence1716(name), name),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s).*recurrence_value must be specified.*`),
			},
			{
				// Hour 0 is a valid start hour and must reach the raw-config check as a real value
				// instead of being mistaken for an omitted attribute. The four-hour span keeps the
				// decoded rule check valid.
				Config: testAccConfig(map[string]interface{}{
					"instance_amount": "1",
					"zone_ids":        []string{"${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}"},
					"instance_type":   []string{"${data.alicloud_instance_types.default.instance_types.0.id}"},
					"period":          "7",
					"period_unit":     "Day",
					"assurance_times": "Unlimited",
					"recurrence_rules": []map[string]interface{}{
						{
							"recurrence_type":  "Daily",
							"recurrence_value": "1",
							"start_hour":       "0",
							"end_hour":         "4",
						},
					},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// Case 6: plan-time validation is deferred while period_unit or the rule hour bounds are unknown
func TestAccAliCloudEcsElasticityAssurance_timeDivisionUnknownValues(t *testing.T) {
	resourceId := "alicloud_ecs_elasticity_assurance.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sEcsElasticityAssurance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsElasticityAssuranceUnknownDependence1716)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_amount":                     "1",
					"zone_ids":                            []string{"${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}"},
					"instance_type":                       []string{"${data.alicloud_instance_types.default.instance_types.0.id}"},
					"private_pool_options_name":           name,
					"private_pool_options_match_criteria": "Open",
					"period":                              "1",
					"period_unit":                         "${alicloud_vpc.default.id}",
					"assurance_times":                     "Unlimited",
					"recurrence_rules": []map[string]interface{}{
						{
							"recurrence_type":  "Daily",
							"recurrence_value": "1",
							"start_hour":       "${length(alicloud_vpc.default.id)}",
							"end_hour":         "${length(alicloud_vpc.default.id) + 24}",
						},
					},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"period_unit": "Day",
					"period":      "7",
					"recurrence_rules": []map[string]interface{}{
						{
							"recurrence_type":  "Daily",
							"recurrence_value": "1",
							"start_hour":       "${alicloud_vpc.default.id}",
							"end_hour":         "12",
						},
					},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				// The values resolve only at apply time, so the plan-time check yields and Create
				// re-runs the same validation, which rejects the 1 hour span before calling the API.
				Config: testAccConfig(map[string]interface{}{
					"period_unit": "Day",
					"period":      "7",
					"recurrence_rules": []map[string]interface{}{
						{
							"recurrence_type":  "Daily",
							"recurrence_value": "1",
							"start_hour":       "${8 + length(alicloud_vpc.default.id) * 0}",
							"end_hour":         "${9 + length(alicloud_vpc.default.id) * 0}",
						},
					},
				}),
				ExpectError: regexp.MustCompile(`(?s).*at least 4 hours.*`),
			},
		},
	})
}

func testAccCheckEcsElasticityAssuranceReadIdentity(resourceId, otherResourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		service := ecs.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
		for _, resourceName := range []string{resourceId, otherResourceId} {
			rs, ok := s.RootModule().Resources[resourceName]
			if !ok {
				return fmt.Errorf("%s is missing from state", resourceName)
			}
			object, err := service.DescribeEcsElasticityAssurance(rs.Primary.ID)
			if err != nil {
				return fmt.Errorf("reading %s (%s): %w", resourceName, rs.Primary.ID, err)
			}
			if got := fmt.Sprint(object["PrivatePoolOptionsId"]); got != rs.Primary.ID {
				return fmt.Errorf("reading %s returned the wrong assurance: expected %s, got %s", resourceName, rs.Primary.ID, got)
			}
		}
		return nil
	}
}

func testAccCheckEcsElasticityAssuranceNotFoundWithOther(id *string, otherResourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if id == nil || *id == "" {
			return fmt.Errorf("the deleted assurance ID was not captured")
		}
		service := ecs.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
		object, err := service.DescribeEcsElasticityAssurance(*id)
		if err == nil {
			return fmt.Errorf("deleted assurance %s is still returned with ID %s", *id, object["PrivatePoolOptionsId"])
		}
		if !errs.NotFoundError(err) {
			return fmt.Errorf("reading deleted assurance %s: %w", *id, err)
		}
		other, ok := s.RootModule().Resources[otherResourceId]
		if !ok {
			return fmt.Errorf("%s is missing from state", otherResourceId)
		}
		otherObject, err := service.DescribeEcsElasticityAssurance(other.Primary.ID)
		if err != nil {
			return fmt.Errorf("reading coexisting assurance %s: %w", other.Primary.ID, err)
		}
		if got := fmt.Sprint(otherObject["PrivatePoolOptionsId"]); got != other.Primary.ID {
			return fmt.Errorf("coexisting assurance read returned the wrong ID: expected %s, got %s", other.Primary.ID, got)
		}
		return nil
	}
}

func AliCloudEcsElasticityAssuranceUnknownDependence1716(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_instance_types" "default" {
	instance_type_family = "ecs.c6"
	cpu_core_count       = 2
	memory_size          = 4
}

resource "alicloud_vpc" "default" {
	vpc_name   = var.name
	cidr_block = "172.16.0.0/12"
}
`, name)
}

// The recurrence_rules boundary checks below drive the registered resource through its public
// factory and plugin-testing interfaces, so they stay in this file per the product package test
// standard instead of introducing a separate unit test file.

func elasticityAssuranceConfiguredRules(count int) []map[string]interface{} {
	rules := make([]map[string]interface{}, 0, count)
	for i := 0; i < count; i++ {
		rules = append(rules, map[string]interface{}{
			"recurrence_type":  "Daily",
			"recurrence_value": "1",
			"start_hour":       i,
			"end_hour":         24,
		})
	}
	return rules
}

func elasticityAssuranceUnitConfig(periodUnit string, period int, rules ...map[string]interface{}) map[string]interface{} {
	config := map[string]interface{}{
		"instance_amount": 1,
		"instance_type":   []interface{}{"ecs.c6.large"},
		"zone_ids":        []interface{}{"cn-hangzhou-h"},
	}
	if periodUnit != "" {
		config["period_unit"] = periodUnit
	}
	if period > 0 {
		config["period"] = period
	}
	if len(rules) > 0 {
		rawRules := make([]interface{}, 0, len(rules))
		for _, rule := range rules {
			rawRules = append(rawRules, rule)
		}
		config["recurrence_rules"] = rawRules
	}
	return config
}

func elasticityAssuranceUnitRule(startHour, endHour int, recurrenceType, recurrenceValue string) map[string]interface{} {
	rule := map[string]interface{}{
		"start_hour":       startHour,
		"end_hour":         endHour,
		"recurrence_type":  recurrenceType,
		"recurrence_value": recurrenceValue,
	}
	if startHour < 0 {
		rule["start_hour"] = nil
	}
	if endHour < 0 {
		rule["end_hour"] = nil
	}
	if recurrenceType == "" {
		rule["recurrence_type"] = nil
	}
	if recurrenceValue == "" {
		rule["recurrence_value"] = nil
	}
	return rule
}

func TestUnitAliCloudEcsElasticityAssuranceSchema(t *testing.T) {
	elasticityAssuranceResource := acctest.Provider.ResourcesMap["alicloud_ecs_elasticity_assurance"]
	if elasticityAssuranceResource == nil {
		t.Fatal("the elasticity assurance resource is not registered in the provider")
	}
	for _, testCase := range []struct {
		name    string
		config  map[string]interface{}
		wantErr bool
	}{
		{name: "valid day configuration", config: elasticityAssuranceUnitConfig("Day", 7, elasticityAssuranceUnitRule(8, 12, "Daily", "1"))},
		{name: "start hour zero is valid", config: elasticityAssuranceUnitConfig("Day", 7, elasticityAssuranceUnitRule(0, 4, "Daily", "1"))},
		{name: "end hour 24 and monthly range are valid", config: elasticityAssuranceUnitConfig("Day", 30, elasticityAssuranceUnitRule(16, 24, "Monthly", "1-15"))},
		{name: "recurrence rules are capped at twenty", config: elasticityAssuranceUnitConfig("Day", 7, elasticityAssuranceConfiguredRules(21)...), wantErr: true},
		{name: "day period above the schema range", config: elasticityAssuranceUnitConfig("Day", 366), wantErr: true},
		{name: "period unit must be a known value", config: elasticityAssuranceUnitConfig("Week", 7), wantErr: true},
		{name: "hour must be within a day", config: elasticityAssuranceUnitConfig("Day", 7, elasticityAssuranceUnitRule(8, 25, "Daily", "1")), wantErr: true},
		{name: "required attributes are enforced", config: map[string]interface{}{"period_unit": "Day"}, wantErr: true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			diags := elasticityAssuranceResource.Validate(sdktf.NewResourceConfigRaw(testCase.config))
			if testCase.wantErr != diags.HasError() {
				t.Fatalf("unexpected validation result: %v", diags)
			}
		})
	}
}

const elasticityAssuranceUnitTestID = "eap-unit-test"

// The remote EndTime of a time-division assurance can move later (for example after a renewal).
// Refreshing a configured Day assurance whose state already holds the purchased period must keep
// that period so the following plan stays empty instead of failing on an in-place period change.
func TestUnitAliCloudEcsElasticityAssuranceReadKeepsConfiguredPeriodAfterRemoteExtension(t *testing.T) {
	elasticityAssuranceResource := acctest.Provider.ResourcesMap["alicloud_ecs_elasticity_assurance"]
	if elasticityAssuranceResource == nil {
		t.Fatal("the elasticity assurance resource is not registered in the provider")
	}
	testResource := elasticityAssuranceUnitTestClient(t)
	configured := map[string]interface{}{
		"instance_amount":        1,
		"instance_type":          []interface{}{"ecs.c6.large"},
		"zone_ids":               []interface{}{"cn-hangzhou-h"},
		"period":                 7,
		"period_unit":            "Day",
		"auto_renew_period":      1,
		"auto_renew_period_unit": "Month",
		"recurrence_rules": []interface{}{
			map[string]interface{}{
				"start_hour":       0,
				"end_hour":         4,
				"recurrence_type":  "Daily",
				"recurrence_value": "1",
			},
		},
	}

	t.Run("configured period survives a remote end time extension", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, elasticityAssuranceResource.Schema, configured)
		d.SetId(elasticityAssuranceUnitTestID)
		refreshed, diags := elasticityAssuranceResource.RefreshWithoutUpgrade(context.Background(), d.State(), testResource)
		if diags.HasError() {
			t.Fatalf("refresh failed: %v", diags)
		}
		if got := refreshed.Attributes["period"]; got != "7" {
			t.Fatalf("period after refresh = %q, want 7", got)
		}
		if got := refreshed.Attributes["period_unit"]; got != "Day" {
			t.Fatalf("period_unit after refresh = %q, want Day", got)
		}
		if got := refreshed.Attributes["period_derived"]; got == "true" {
			t.Fatalf("period_derived = %q, want false for a configured period", got)
		}
		diff, err := elasticityAssuranceResource.Diff(context.Background(), refreshed, sdktf.NewResourceConfigRaw(configured), nil)
		if err != nil {
			t.Fatalf("plan after remote extension failed: %v", err)
		}
		if diff != nil && !diff.Empty() {
			t.Fatalf("expected an empty plan after remote extension, got %#v", diff)
		}
		changed := make(map[string]interface{}, len(configured))
		for k, v := range configured {
			changed[k] = v
		}
		changed["period"] = 8
		replacement, err := elasticityAssuranceResource.Diff(context.Background(), refreshed, sdktf.NewResourceConfigRaw(changed), nil)
		if err != nil {
			t.Fatalf("plan changing a configured period should plan a replacement: %v", err)
		}
		if replacement == nil || !replacement.RequiresNew() {
			t.Fatalf("expected changing a configured period to require replacement, got %#v", replacement)
		}
	})

	t.Run("period is derived when the state carries none", func(t *testing.T) {
		unset := map[string]interface{}{
			"instance_amount":        1,
			"instance_type":          []interface{}{"ecs.c6.large"},
			"zone_ids":               []interface{}{"cn-hangzhou-h"},
			"auto_renew_period":      1,
			"auto_renew_period_unit": "Month",
		}
		d := schema.TestResourceDataRaw(t, elasticityAssuranceResource.Schema, unset)
		d.SetId(elasticityAssuranceUnitTestID)
		refreshed, diags := elasticityAssuranceResource.RefreshWithoutUpgrade(context.Background(), d.State(), testResource)
		if diags.HasError() {
			t.Fatalf("refresh failed: %v", diags)
		}
		if got := refreshed.Attributes["period"]; got != "38" {
			t.Fatalf("derived period = %q, want 38", got)
		}
		if got := refreshed.Attributes["period_unit"]; got != "Day" {
			t.Fatalf("period_unit after refresh = %q, want Day", got)
		}
		if got := refreshed.Attributes["period_derived"]; got != "true" {
			t.Fatalf("period_derived after derivation = %q, want true", got)
		}
		again, diags := elasticityAssuranceResource.RefreshWithoutUpgrade(context.Background(), refreshed, testResource)
		if diags.HasError() {
			t.Fatalf("second refresh failed: %v", diags)
		}
		if got := again.Attributes["period"]; got != "38" {
			t.Fatalf("period after second refresh = %q, want 38", got)
		}
		if got := again.Attributes["period_derived"]; got != "true" {
			t.Fatalf("period_derived after second refresh = %q, want true", got)
		}
	})
}

// Importing or refreshing a time-division assurance whose state carries no period must not fail
// when the remote interval cannot be represented as a valid purchase period, for example after a
// renewal extends the interval past 365 days or when the interval is unparseable.
func TestUnitAliCloudEcsElasticityAssuranceReadToleratesUnderivablePeriod(t *testing.T) {
	elasticityAssuranceResource := acctest.Provider.ResourcesMap["alicloud_ecs_elasticity_assurance"]
	if elasticityAssuranceResource == nil {
		t.Fatal("the elasticity assurance resource is not registered in the provider")
	}
	unset := map[string]interface{}{
		"instance_amount":        1,
		"instance_type":          []interface{}{"ecs.c6.large"},
		"zone_ids":               []interface{}{"cn-hangzhou-h"},
		"auto_renew_period":      1,
		"auto_renew_period_unit": "Month",
	}
	for _, testCase := range []struct {
		name   string
		mutate func(map[string]interface{})
	}{
		{
			name: "renewed interval beyond the day purchase limit",
			mutate: func(assurance map[string]interface{}) {
				assurance["StartTime"] = "2026-01-01T00:00Z"
				assurance["EndTime"] = "2028-01-02T00:00Z"
			},
		},
		{
			name: "unparseable end time",
			mutate: func(assurance map[string]interface{}) {
				assurance["EndTime"] = "not-a-timestamp"
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			assurance := elasticityAssuranceUnitRemoteAssurance()
			testCase.mutate(assurance)
			d := schema.TestResourceDataRaw(t, elasticityAssuranceResource.Schema, unset)
			d.SetId(elasticityAssuranceUnitTestID)
			refreshed, diags := elasticityAssuranceResource.RefreshWithoutUpgrade(context.Background(), d.State(), elasticityAssuranceUnitTestClientWithAssurance(t, assurance))
			if diags.HasError() {
				t.Fatalf("refresh failed: %v", diags)
			}
			if got := refreshed.Attributes["period_unit"]; got != "Day" {
				t.Fatalf("period_unit after refresh = %q, want Day", got)
			}
			if got, ok := refreshed.Attributes["period"]; ok && got != "" && got != "0" {
				t.Fatalf("period should stay unset when it cannot be derived, got %q", got)
			}
		})
	}
}

func TestUnitAliCloudEcsElasticityAssuranceReadUsesSingleBudget(t *testing.T) {
	elasticityAssuranceResource := acctest.Provider.ResourcesMap["alicloud_ecs_elasticity_assurance"]
	if elasticityAssuranceResource == nil {
		t.Fatal("the elasticity assurance resource is not registered in the provider")
	}
	stateConfig := map[string]interface{}{
		"instance_amount":        1,
		"instance_type":          []interface{}{"ecs.c6.large"},
		"zone_ids":               []interface{}{"cn-hangzhou-h"},
		"period":                 38,
		"period_unit":            "Day",
		"period_derived":         true,
		"auto_renew_period":      1,
		"auto_renew_period_unit": "Month",
	}

	t.Run("auto-renew receives only the remaining read budget", func(t *testing.T) {
		writes, autoRenewCalls := 0, 0
		testResource := elasticityAssuranceUnitTestClientWithOptions(t, elasticityAssuranceUnitRemoteAssurance(), elasticityAssuranceUnitRequestOptions{
			writeCount:     &writes,
			autoRenewCount: &autoRenewCalls,
			delays: map[string]time.Duration{
				"DescribeElasticityAssurances":                  600 * time.Millisecond,
				"DescribeElasticityAssuranceAutoRenewAttribute": 600 * time.Millisecond,
			},
			maxRetryTimeout: 1,
		})
		d := schema.TestResourceDataRaw(t, elasticityAssuranceResource.Schema, stateConfig)
		d.SetId(elasticityAssuranceUnitTestID)
		_, diags := elasticityAssuranceResource.RefreshWithoutUpgrade(context.Background(), d.State(), testResource)
		if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "context deadline exceeded") {
			t.Fatalf("expected the shared read deadline to expire during auto-renew, got %v", diags)
		}
		if autoRenewCalls != 1 {
			t.Fatalf("auto-renew calls = %d, want 1", autoRenewCalls)
		}
		if writes != 0 {
			t.Fatalf("read issued %d writes, want 0", writes)
		}
	})

	t.Run("expired primary read prevents the auto-renew request", func(t *testing.T) {
		writes, autoRenewCalls := 0, 0
		testResource := elasticityAssuranceUnitTestClientWithOptions(t, elasticityAssuranceUnitRemoteAssurance(), elasticityAssuranceUnitRequestOptions{
			writeCount:     &writes,
			autoRenewCount: &autoRenewCalls,
			delays: map[string]time.Duration{
				"DescribeElasticityAssurances": 1200 * time.Millisecond,
			},
			maxRetryTimeout: 1,
		})
		d := schema.TestResourceDataRaw(t, elasticityAssuranceResource.Schema, stateConfig)
		d.SetId(elasticityAssuranceUnitTestID)
		_, diags := elasticityAssuranceResource.RefreshWithoutUpgrade(context.Background(), d.State(), testResource)
		if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "context deadline exceeded") {
			t.Fatalf("expected the primary read deadline to expire, got %v", diags)
		}
		if autoRenewCalls != 0 {
			t.Fatalf("auto-renew calls after primary deadline = %d, want 0", autoRenewCalls)
		}
		if writes != 0 {
			t.Fatalf("read issued %d writes, want 0", writes)
		}
	})
}

func TestUnitAliCloudEcsElasticityAssuranceUpdateIssuesWritesBeforeCapacityWait(t *testing.T) {
	registered := acctest.Provider.ResourcesMap["alicloud_ecs_elasticity_assurance"]
	if registered == nil {
		t.Fatal("the elasticity assurance resource is not registered in the provider")
	}
	resourceWithTimeout := *registered
	resourceWithTimeout.Timeouts = &schema.ResourceTimeout{Update: schema.DefaultTimeout(time.Second)}

	actions := make([]string, 0)
	testResource := elasticityAssuranceUnitTestClientWithOptions(t, elasticityAssuranceUnitRemoteAssurance(), elasticityAssuranceUnitRequestOptions{
		actions: &actions,
		delays: map[string]time.Duration{
			"DescribeElasticityAssurances": 1200 * time.Millisecond,
		},
	})
	original := map[string]interface{}{
		"instance_amount":        1,
		"instance_type":          []interface{}{"ecs.c6.large"},
		"zone_ids":               []interface{}{"cn-hangzhou-h"},
		"period":                 7,
		"period_unit":            "Day",
		"auto_renew":             false,
		"auto_renew_period":      1,
		"auto_renew_period_unit": "Month",
		"recurrence_rules": []interface{}{
			map[string]interface{}{
				"start_hour":       0,
				"end_hour":         4,
				"recurrence_type":  "Daily",
				"recurrence_value": "1",
			},
		},
		"tags": map[string]interface{}{"environment": "old"},
	}
	changed := make(map[string]interface{}, len(original))
	for key, value := range original {
		changed[key] = value
	}
	changed["instance_amount"] = 2
	changed["auto_renew"] = true
	changed["tags"] = map[string]interface{}{"environment": "new"}

	d := schema.TestResourceDataRaw(t, resourceWithTimeout.Schema, original)
	d.SetId(elasticityAssuranceUnitTestID)
	diff, err := resourceWithTimeout.Diff(context.Background(), d.State(), sdktf.NewResourceConfigRaw(changed), testResource)
	if err != nil {
		t.Fatalf("plan failed: %v", err)
	}
	if diff == nil || diff.RequiresNew() {
		t.Fatalf("expected an in-place update, got %#v", diff)
	}
	_, diags := resourceWithTimeout.Apply(context.Background(), d.State(), diff, testResource)
	if !diags.HasError() {
		t.Fatal("expected the capacity wait to consume the shortened test budget")
	}

	actionIndex := func(want string) int {
		for index, action := range actions {
			if action == want {
				return index
			}
		}
		return -1
	}
	firstCapacityRead := len(actions)
	for index, action := range actions {
		if action == "DescribeElasticityAssurances" {
			firstCapacityRead = index
			break
		}
	}
	for _, action := range []string{"ModifyElasticityAssurance", "ModifyElasticityAssuranceAutoRenewAttribute", "UntagResources", "TagResources"} {
		index := actionIndex(action)
		if index < 0 || index >= firstCapacityRead {
			t.Fatalf("%s must be issued before the capacity wait; actions=%v", action, actions)
		}
	}
}

// A derived period is a best-effort reconstruction of the remote interval, so configuring the
// real purchase period after import must converge instead of being rejected as an in-place change.
// The same applies to an imported assurance whose remote interval cannot be derived: omitting
// period keeps the plan plannable, and configuring a period is accepted once.
func TestUnitAliCloudEcsElasticityAssurancePeriodPlanAfterImport(t *testing.T) {
	elasticityAssuranceResource := acctest.Provider.ResourcesMap["alicloud_ecs_elasticity_assurance"]
	if elasticityAssuranceResource == nil {
		t.Fatal("the elasticity assurance resource is not registered in the provider")
	}
	testResource := elasticityAssuranceUnitTestClient(t)
	recurrenceRules := []interface{}{
		map[string]interface{}{
			"start_hour":       0,
			"end_hour":         4,
			"recurrence_type":  "Daily",
			"recurrence_value": "1",
		},
	}
	unset := map[string]interface{}{
		"instance_amount":        1,
		"instance_type":          []interface{}{"ecs.c6.large"},
		"zone_ids":               []interface{}{"cn-hangzhou-h"},
		"auto_renew_period":      1,
		"auto_renew_period_unit": "Month",
	}
	baseConfig := map[string]interface{}{
		"instance_amount":        1,
		"instance_type":          []interface{}{"ecs.c6.large"},
		"zone_ids":               []interface{}{"cn-hangzhou-h"},
		"auto_renew_period":      1,
		"auto_renew_period_unit": "Month",
		"recurrence_rules":       recurrenceRules,
	}
	withPeriod := func(period interface{}) map[string]interface{} {
		config := make(map[string]interface{}, len(baseConfig)+2)
		for k, v := range baseConfig {
			config[k] = v
		}
		config["period"] = period
		config["period_unit"] = "Day"
		return config
	}
	protocolConfig := func(period, periodUnit cty.Value) (cty.Value, *sdktf.ResourceConfig) {
		raw := elasticityAssuranceUnitRawConfig(t, elasticityAssuranceResource, map[string]cty.Value{
			"instance_amount":        cty.NumberIntVal(1),
			"instance_type":          cty.ListVal([]cty.Value{cty.StringVal("ecs.c6.large")}),
			"zone_ids":               cty.ListVal([]cty.Value{cty.StringVal("cn-hangzhou-h")}),
			"auto_renew_period":      cty.NumberIntVal(1),
			"auto_renew_period_unit": cty.StringVal("Month"),
			"period":                 period,
			"period_unit":            periodUnit,
			"recurrence_rules": cty.SetVal([]cty.Value{
				cty.ObjectVal(map[string]cty.Value{
					"start_hour":       cty.NumberIntVal(0),
					"end_hour":         cty.NumberIntVal(4),
					"recurrence_type":  cty.StringVal("Daily"),
					"recurrence_value": cty.StringVal("1"),
				}),
			}),
		})
		return raw, sdktf.NewResourceConfigShimmed(raw, elasticityAssuranceResource.CoreConfigSchema())
	}

	t.Run("configured period replaces a derived period without recreating", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, elasticityAssuranceResource.Schema, unset)
		d.SetId(elasticityAssuranceUnitTestID)
		imported, diags := elasticityAssuranceResource.RefreshWithoutUpgrade(context.Background(), d.State(), testResource)
		if diags.HasError() {
			t.Fatalf("refresh failed: %v", diags)
		}
		if got := imported.Attributes["period"]; got != "38" {
			t.Fatalf("derived period = %q, want 38", got)
		}
		if got := imported.Attributes["period_derived"]; got != "true" {
			t.Fatalf("period_derived after import = %q, want true", got)
		}
		diff, err := elasticityAssuranceResource.Diff(context.Background(), imported, sdktf.NewResourceConfigRaw(withPeriod(7)), testResource)
		if err != nil {
			t.Fatalf("plan configuring the purchase period after import failed: %v", err)
		}
		updated, diags := elasticityAssuranceResource.Apply(context.Background(), imported, diff, testResource)
		if diags.HasError() {
			t.Fatalf("apply failed: %v", diags)
		}
		if got := updated.Attributes["period"]; got != "7" {
			t.Fatalf("period after apply = %q, want 7", got)
		}
		if got := updated.Attributes["period_derived"]; got == "true" {
			t.Fatalf("period_derived after configured period = %q, want false", got)
		}
	})

	t.Run("period change after configured period plans a replacement", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, elasticityAssuranceResource.Schema, withPeriod(7))
		d.SetId(elasticityAssuranceUnitTestID)
		refreshed, diags := elasticityAssuranceResource.RefreshWithoutUpgrade(context.Background(), d.State(), testResource)
		if diags.HasError() {
			t.Fatalf("refresh failed: %v", diags)
		}
		replacement, err := elasticityAssuranceResource.Diff(context.Background(), refreshed, sdktf.NewResourceConfigRaw(withPeriod(8)), testResource)
		if err != nil {
			t.Fatalf("plan changing a configured period should plan a replacement: %v", err)
		}
		if replacement == nil || !replacement.RequiresNew() {
			t.Fatalf("expected changing a configured period to require replacement, got %#v", replacement)
		}
	})

	t.Run("period change together with another ForceNew attribute plans a replacement", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, elasticityAssuranceResource.Schema, withPeriod(7))
		d.SetId(elasticityAssuranceUnitTestID)
		refreshed, diags := elasticityAssuranceResource.RefreshWithoutUpgrade(context.Background(), d.State(), testResource)
		if diags.HasError() {
			t.Fatalf("refresh failed: %v", diags)
		}
		config := withPeriod(8)
		config["zone_ids"] = []interface{}{"cn-hangzhou-i"}
		replacement, err := elasticityAssuranceResource.Diff(context.Background(), refreshed, sdktf.NewResourceConfigRaw(config), testResource)
		if err != nil {
			t.Fatalf("plan replacing the assurance and changing period failed: %v", err)
		}
		if replacement == nil || !replacement.RequiresNew() {
			t.Fatalf("expected the replacement plan to be allowed, got %#v", replacement)
		}
	})

	t.Run("period_unit change alone plans a replacement", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, elasticityAssuranceResource.Schema, withPeriod(7))
		d.SetId(elasticityAssuranceUnitTestID)
		refreshed, diags := elasticityAssuranceResource.RefreshWithoutUpgrade(context.Background(), d.State(), testResource)
		if diags.HasError() {
			t.Fatalf("refresh failed: %v", diags)
		}
		config := map[string]interface{}{
			"instance_amount":        1,
			"instance_type":          []interface{}{"ecs.c6.large"},
			"zone_ids":               []interface{}{"cn-hangzhou-h"},
			"auto_renew_period":      1,
			"auto_renew_period_unit": "Month",
			"period":                 7,
			"period_unit":            "Month",
		}
		replacement, err := elasticityAssuranceResource.Diff(context.Background(), refreshed, sdktf.NewResourceConfigRaw(config), testResource)
		if err != nil {
			t.Fatalf("plan changing period_unit should plan a replacement: %v", err)
		}
		if replacement == nil || !replacement.RequiresNew() {
			t.Fatalf("expected changing period_unit alone to require replacement, got %#v", replacement)
		}
	})

	t.Run("unset period after underivable import stays plannable and can be configured", func(t *testing.T) {
		assurance := elasticityAssuranceUnitRemoteAssurance()
		assurance["StartTime"] = "2026-01-01T00:00Z"
		assurance["EndTime"] = "2028-01-02T00:00Z"
		d := schema.TestResourceDataRaw(t, elasticityAssuranceResource.Schema, unset)
		d.SetId(elasticityAssuranceUnitTestID)
		imported, diags := elasticityAssuranceResource.RefreshWithoutUpgrade(context.Background(), d.State(), elasticityAssuranceUnitTestClientWithAssurance(t, assurance))
		if diags.HasError() {
			t.Fatalf("refresh failed: %v", diags)
		}
		if got, ok := imported.Attributes["period"]; ok && got != "" && got != "0" {
			t.Fatalf("period should stay unset when it cannot be derived, got %q", got)
		}
		// Direct Diff reads GetRawConfig from state.RawConfig, which the protocol layer fills with
		// the evaluated configuration before planning. Supply it here so the omitted period_unit is
		// suppressed exactly as in a real plan.
		imported.RawConfig = elasticityAssuranceUnitRawConfig(t, elasticityAssuranceResource, map[string]cty.Value{
			"instance_amount":        cty.NumberIntVal(1),
			"instance_type":          cty.ListVal([]cty.Value{cty.StringVal("ecs.c6.large")}),
			"zone_ids":               cty.ListVal([]cty.Value{cty.StringVal("cn-hangzhou-h")}),
			"auto_renew_period":      cty.NumberIntVal(1),
			"auto_renew_period_unit": cty.StringVal("Month"),
			"recurrence_rules": cty.SetVal([]cty.Value{
				cty.ObjectVal(map[string]cty.Value{
					"start_hour":       cty.NumberIntVal(0),
					"end_hour":         cty.NumberIntVal(4),
					"recurrence_type":  cty.StringVal("Daily"),
					"recurrence_value": cty.StringVal("1"),
				}),
			}),
		})
		if _, err := elasticityAssuranceResource.Diff(context.Background(), imported, sdktf.NewResourceConfigRaw(baseConfig), testResource); err != nil {
			t.Fatalf("plan omitting period and period_unit after import failed: %v", err)
		}
		imported.RawConfig = elasticityAssuranceUnitRawConfig(t, elasticityAssuranceResource, map[string]cty.Value{
			"instance_amount":        cty.NumberIntVal(1),
			"instance_type":          cty.ListVal([]cty.Value{cty.StringVal("ecs.c6.large")}),
			"zone_ids":               cty.ListVal([]cty.Value{cty.StringVal("cn-hangzhou-h")}),
			"auto_renew_period":      cty.NumberIntVal(1),
			"auto_renew_period_unit": cty.StringVal("Month"),
			"period_unit":            cty.StringVal("Day"),
			"recurrence_rules": cty.SetVal([]cty.Value{
				cty.ObjectVal(map[string]cty.Value{
					"start_hour":       cty.NumberIntVal(0),
					"end_hour":         cty.NumberIntVal(4),
					"recurrence_type":  cty.StringVal("Daily"),
					"recurrence_value": cty.StringVal("1"),
				}),
			}),
		})
		omittingPeriodConfig := make(map[string]interface{}, len(baseConfig)+1)
		for k, v := range baseConfig {
			omittingPeriodConfig[k] = v
		}
		omittingPeriodConfig["period_unit"] = "Day"
		if _, err := elasticityAssuranceResource.Diff(context.Background(), imported, sdktf.NewResourceConfigRaw(omittingPeriodConfig), testResource); err != nil {
			t.Fatalf("plan omitting period after import failed: %v", err)
		}
		imported.RawConfig = cty.NilVal
		configuredDiff, err := elasticityAssuranceResource.Diff(context.Background(), imported, sdktf.NewResourceConfigRaw(withPeriod(7)), testResource)
		if err != nil {
			t.Fatalf("plan configuring period after underivable import failed: %v", err)
		}
		updated, diags := elasticityAssuranceResource.Apply(context.Background(), imported, configuredDiff, elasticityAssuranceUnitTestClientWithAssurance(t, assurance))
		if diags.HasError() {
			t.Fatalf("apply configuring period after underivable import failed: %v", diags)
		}
		if got := updated.Attributes["period"]; got != "7" {
			t.Fatalf("period after configuring an unset imported period = %q, want 7", got)
		}
		if got := updated.Attributes["period_derived"]; got == "true" {
			t.Fatalf("period_derived after configured period = %q, want false", got)
		}
	})

	t.Run("configuring a period equal to the derived value records it as configured", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, elasticityAssuranceResource.Schema, unset)
		d.SetId(elasticityAssuranceUnitTestID)
		imported, diags := elasticityAssuranceResource.RefreshWithoutUpgrade(context.Background(), d.State(), testResource)
		if diags.HasError() {
			t.Fatalf("refresh failed: %v", diags)
		}
		if got := imported.Attributes["period"]; got != "38" {
			t.Fatalf("derived period = %q, want 38", got)
		}
		if got := imported.Attributes["period_derived"]; got != "true" {
			t.Fatalf("period_derived after import = %q, want true", got)
		}
		imported.RawConfig = elasticityAssuranceUnitRawConfig(t, elasticityAssuranceResource, map[string]cty.Value{
			"instance_amount":        cty.NumberIntVal(1),
			"instance_type":          cty.ListVal([]cty.Value{cty.StringVal("ecs.c6.large")}),
			"zone_ids":               cty.ListVal([]cty.Value{cty.StringVal("cn-hangzhou-h")}),
			"auto_renew_period":      cty.NumberIntVal(1),
			"auto_renew_period_unit": cty.StringVal("Month"),
			"period":                 cty.NumberIntVal(38),
			"period_unit":            cty.StringVal("Day"),
			"recurrence_rules": cty.SetVal([]cty.Value{
				cty.ObjectVal(map[string]cty.Value{
					"start_hour":       cty.NumberIntVal(0),
					"end_hour":         cty.NumberIntVal(4),
					"recurrence_type":  cty.StringVal("Daily"),
					"recurrence_value": cty.StringVal("1"),
				}),
			}),
		})
		adoptDiff, err := elasticityAssuranceResource.Diff(context.Background(), imported, sdktf.NewResourceConfigRaw(withPeriod(38)), testResource)
		if err != nil {
			t.Fatalf("plan configuring the derived period failed: %v", err)
		}
		if adoptDiff == nil || adoptDiff.Attributes["period_derived"] == nil {
			t.Fatalf("expected the explicit period to clear period_derived in the plan, got %#v", adoptDiff)
		}
		if adoptDiff.RequiresNew() {
			t.Fatalf("recording the configured period must not replace the assurance: %#v", adoptDiff)
		}
		adopted, diags := elasticityAssuranceResource.Apply(context.Background(), imported, adoptDiff, testResource)
		if diags.HasError() {
			t.Fatalf("apply recording the configured period failed: %v", diags)
		}
		if got := adopted.Attributes["period"]; got != "38" {
			t.Fatalf("period after recording configuration = %q, want 38", got)
		}
		if got := adopted.Attributes["period_derived"]; got == "true" {
			t.Fatalf("period_derived after configuring an equal period = %q, want false", got)
		}
		adopted.RawConfig = cty.NilVal
		replacement, err := elasticityAssuranceResource.Diff(context.Background(), adopted, sdktf.NewResourceConfigRaw(withPeriod(30)), testResource)
		if err != nil {
			t.Fatalf("plan changing a configured period should plan a replacement: %v", err)
		}
		if replacement == nil || !replacement.RequiresNew() {
			t.Fatalf("expected changing a configured period to require replacement, got %#v", replacement)
		}
	})

	t.Run("one-day remote interval remains derivable after import", func(t *testing.T) {
		assurance := elasticityAssuranceUnitRemoteAssurance()
		assurance["StartTime"] = "2026-12-19T08:47Z"
		assurance["EndTime"] = "2026-12-20T08:47Z"
		d := schema.TestResourceDataRaw(t, elasticityAssuranceResource.Schema, unset)
		d.SetId(elasticityAssuranceUnitTestID)
		imported, diags := elasticityAssuranceResource.RefreshWithoutUpgrade(context.Background(), d.State(), elasticityAssuranceUnitTestClientWithAssurance(t, assurance))
		if diags.HasError() {
			t.Fatalf("refresh failed: %v", diags)
		}
		if got := imported.Attributes["period"]; got != "1" {
			t.Fatalf("derived one-day period = %q, want 1", got)
		}
		if got := imported.Attributes["period_derived"]; got != "true" {
			t.Fatalf("period_derived after one-day import = %q, want true", got)
		}
	})

	for _, testCase := range []struct {
		name           string
		resolvedPeriod int
		nextPeriod     int
	}{
		{name: "unknown period equal to the derived value is adopted without writes", resolvedPeriod: 38, nextPeriod: 30},
		{name: "unknown period different from the derived value is adopted without writes", resolvedPeriod: 7, nextPeriod: 30},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			writes, reads := 0, 0
			testResource := elasticityAssuranceUnitTestClientWithAssuranceAndRequestCounts(t, elasticityAssuranceUnitRemoteAssurance(), &writes, &reads)
			d := schema.TestResourceDataRaw(t, elasticityAssuranceResource.Schema, unset)
			d.SetId(elasticityAssuranceUnitTestID)
			imported, diags := elasticityAssuranceResource.RefreshWithoutUpgrade(context.Background(), d.State(), testResource)
			if diags.HasError() {
				t.Fatalf("refresh failed: %v", diags)
			}
			if got := imported.Attributes["period_derived"]; got != "true" {
				t.Fatalf("period_derived after import = %q, want true", got)
			}
			rawUnknown, configUnknown := protocolConfig(cty.UnknownVal(cty.Number), cty.StringVal("Day"))
			imported.RawConfig = rawUnknown
			adoptDiff, err := elasticityAssuranceResource.SimpleDiff(context.Background(), imported, configUnknown, testResource)
			if err != nil {
				t.Fatalf("plan with an unknown explicit period failed: %v", err)
			}
			if adoptDiff == nil || adoptDiff.Attributes["period_derived"] == nil || adoptDiff.Attributes["period_derived"].New != "false" {
				t.Fatalf("expected an unknown explicit period to clear period_derived in the plan, got %#v", adoptDiff)
			}
			if adoptDiff.RequiresNew() {
				t.Fatalf("adopting a derived period must not replace the assurance: %#v", adoptDiff)
			}
			periodDiff := adoptDiff.Attributes["period"]
			if periodDiff == nil || !periodDiff.NewComputed {
				t.Fatalf("expected period to remain unknown in the plan, got %#v", periodDiff)
			}

			// Apply uses resolved planned values and does not run CustomizeDiff again.
			rawResolved, _ := protocolConfig(cty.NumberIntVal(int64(testCase.resolvedPeriod)), cty.StringVal("Day"))
			adoptDiff.RawConfig = rawResolved
			periodDiff.New = fmt.Sprint(testCase.resolvedPeriod)
			periodDiff.NewComputed = false
			readsBeforeApply := reads
			adopted, diags := elasticityAssuranceResource.Apply(context.Background(), imported, adoptDiff, testResource)
			if diags.HasError() {
				t.Fatalf("apply adopting the resolved period failed: %v", diags)
			}
			if got := adopted.Attributes["period"]; got != fmt.Sprint(testCase.resolvedPeriod) {
				t.Fatalf("period after adoption = %q, want %d", got, testCase.resolvedPeriod)
			}
			if got := adopted.Attributes["period_derived"]; got != "false" {
				t.Fatalf("period_derived after adoption = %q, want false", got)
			}
			if writes != 0 {
				t.Fatalf("adopting a derived period issued %d writes, want 0", writes)
			}
			if reads <= readsBeforeApply {
				t.Fatal("adopting a derived period did not refresh the remote state")
			}
			adopted.RawConfig = cty.NilVal
			replacement, err := elasticityAssuranceResource.Diff(context.Background(), adopted, sdktf.NewResourceConfigRaw(withPeriod(testCase.nextPeriod)), testResource)
			if err != nil {
				t.Fatalf("plan changing the adopted period failed: %v", err)
			}
			if replacement == nil || !replacement.RequiresNew() {
				t.Fatalf("expected the next known period change to require replacement, got %#v", replacement)
			}
		})
	}

	t.Run("unknown period resolving outside the Day range fails before state changes or writes", func(t *testing.T) {
		writes, reads := 0, 0
		testResource := elasticityAssuranceUnitTestClientWithAssuranceAndRequestCounts(t, elasticityAssuranceUnitRemoteAssurance(), &writes, &reads)
		d := schema.TestResourceDataRaw(t, elasticityAssuranceResource.Schema, unset)
		d.SetId(elasticityAssuranceUnitTestID)
		imported, diags := elasticityAssuranceResource.RefreshWithoutUpgrade(context.Background(), d.State(), testResource)
		if diags.HasError() {
			t.Fatalf("refresh failed: %v", diags)
		}
		rawUnknown, configUnknown := protocolConfig(cty.UnknownVal(cty.Number), cty.StringVal("Day"))
		imported.RawConfig = rawUnknown
		planned, err := elasticityAssuranceResource.SimpleDiff(context.Background(), imported, configUnknown, testResource)
		if err != nil {
			t.Fatalf("plan with an unknown explicit period failed: %v", err)
		}
		if planned == nil || planned.RequiresNew() {
			t.Fatalf("adopting a derived period must not replace the assurance: %#v", planned)
		}
		periodDiff := planned.Attributes["period"]
		if periodDiff == nil || !periodDiff.NewComputed {
			t.Fatalf("expected period to remain unknown in the plan, got %#v", periodDiff)
		}
		rawResolved, _ := protocolConfig(cty.NumberIntVal(0), cty.StringVal("Day"))
		planned.RawConfig = rawResolved
		periodDiff.New = "0"
		periodDiff.NewComputed = false
		failed, diags := elasticityAssuranceResource.Apply(context.Background(), imported, planned, testResource)
		if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "when period_unit is Day, the value must be between 1 and 365") {
			t.Fatalf("expected the resolved invalid period to fail validation, got %v", diags)
		}
		if writes != 0 {
			t.Fatalf("invalid resolved period issued %d writes, want 0", writes)
		}
		if failed == nil || failed.Attributes["period"] != "38" || failed.Attributes["period_derived"] != "true" {
			t.Fatalf("invalid adoption changed the prior state: %#v", failed)
		}
	})

	t.Run("unknown change to a configured period requires a known-value replan without writes", func(t *testing.T) {
		writes, reads := 0, 0
		testResource := elasticityAssuranceUnitTestClientWithAssuranceAndRequestCounts(t, elasticityAssuranceUnitRemoteAssurance(), &writes, &reads)
		d := schema.TestResourceDataRaw(t, elasticityAssuranceResource.Schema, withPeriod(38))
		d.SetId(elasticityAssuranceUnitTestID)
		configured, diags := elasticityAssuranceResource.RefreshWithoutUpgrade(context.Background(), d.State(), testResource)
		if diags.HasError() {
			t.Fatalf("refresh failed: %v", diags)
		}
		rawUnknown, configUnknown := protocolConfig(cty.UnknownVal(cty.Number), cty.StringVal("Day"))
		configured.RawConfig = rawUnknown
		planned, err := elasticityAssuranceResource.SimpleDiff(context.Background(), configured, configUnknown, testResource)
		if err != nil {
			t.Fatalf("plan with unknown configured period failed: %v", err)
		}
		if planned == nil || planned.RequiresNew() {
			t.Fatalf("an unknown value cannot select replacement during planning, got %#v", planned)
		}
		periodDiff := planned.Attributes["period"]
		if periodDiff == nil || !periodDiff.NewComputed {
			t.Fatalf("expected period to remain unknown in the plan, got %#v", periodDiff)
		}
		rawResolved, _ := protocolConfig(cty.NumberIntVal(30), cty.StringVal("Day"))
		planned.RawConfig = rawResolved
		periodDiff.New = "30"
		periodDiff.NewComputed = false
		_, diags = elasticityAssuranceResource.Apply(context.Background(), configured, planned, testResource)
		if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "period cannot be changed in place") {
			t.Fatalf("expected the resolved in-place change to fail safely, got %v", diags)
		}
		if writes != 0 {
			t.Fatalf("rejected unknown period change issued %d writes, want 0", writes)
		}
		configured.RawConfig = cty.NilVal
		replacement, err := elasticityAssuranceResource.Diff(context.Background(), configured, sdktf.NewResourceConfigRaw(withPeriod(30)), testResource)
		if err != nil {
			t.Fatalf("known-value replan failed: %v", err)
		}
		if replacement == nil || !replacement.RequiresNew() {
			t.Fatalf("expected the known-value replan to require replacement, got %#v", replacement)
		}
	})

	t.Run("unknown change to a configured period unit requires a known-value replan without writes", func(t *testing.T) {
		writes, reads := 0, 0
		testResource := elasticityAssuranceUnitTestClientWithAssuranceAndRequestCounts(t, elasticityAssuranceUnitRemoteAssurance(), &writes, &reads)
		d := schema.TestResourceDataRaw(t, elasticityAssuranceResource.Schema, withPeriod(7))
		d.SetId(elasticityAssuranceUnitTestID)
		configured, diags := elasticityAssuranceResource.RefreshWithoutUpgrade(context.Background(), d.State(), testResource)
		if diags.HasError() {
			t.Fatalf("refresh failed: %v", diags)
		}
		rawUnknown, configUnknown := protocolConfig(cty.NumberIntVal(7), cty.UnknownVal(cty.String))
		configured.RawConfig = rawUnknown
		planned, err := elasticityAssuranceResource.SimpleDiff(context.Background(), configured, configUnknown, testResource)
		if err != nil {
			t.Fatalf("plan with unknown configured period_unit failed: %v", err)
		}
		if planned == nil || planned.RequiresNew() {
			t.Fatalf("an unknown unit cannot select replacement during planning, got %#v", planned)
		}
		unitDiff := planned.Attributes["period_unit"]
		if unitDiff == nil || !unitDiff.NewComputed {
			t.Fatalf("expected period_unit to remain unknown in the plan, got %#v", unitDiff)
		}
		rawResolved, _ := protocolConfig(cty.NumberIntVal(7), cty.StringVal("Month"))
		planned.RawConfig = rawResolved
		unitDiff.New = "Month"
		unitDiff.NewComputed = false
		_, diags = elasticityAssuranceResource.Apply(context.Background(), configured, planned, testResource)
		if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "period_unit cannot be changed in place") {
			t.Fatalf("expected the resolved in-place unit change to fail safely, got %v", diags)
		}
		if writes != 0 {
			t.Fatalf("rejected unknown period_unit change issued %d writes, want 0", writes)
		}
		knownConfig := withPeriod(7)
		knownConfig["period_unit"] = "Month"
		delete(knownConfig, "recurrence_rules")
		configured.RawConfig = cty.NilVal
		replacement, err := elasticityAssuranceResource.Diff(context.Background(), configured, sdktf.NewResourceConfigRaw(knownConfig), testResource)
		if err != nil {
			t.Fatalf("known-value unit replan failed: %v", err)
		}
		if replacement == nil || !replacement.RequiresNew() {
			t.Fatalf("expected the known-value unit replan to require replacement, got %#v", replacement)
		}
	})
}

// elasticityAssuranceUnitRawConfig builds the cty configuration object a real protocol plan hands
// to the provider, with every attribute omitted from values set to null.
func elasticityAssuranceUnitRawConfig(t *testing.T, resource *schema.Resource, values map[string]cty.Value) cty.Value {
	t.Helper()
	attributes := make(map[string]cty.Value)
	for name, attributeType := range resource.CoreConfigSchema().ImpliedType().AttributeTypes() {
		attributes[name] = cty.NullVal(attributeType)
	}
	for name, value := range values {
		attributes[name] = value
	}
	return cty.ObjectVal(attributes)
}

// Year keeps the base plan-time acceptance domain (1..9) so existing configurations are not
// rejected earlier than before; the service still enforces its 1..5 contract at apply time.
func TestUnitAliCloudEcsElasticityAssuranceYearPeriodKeepsBaseAcceptance(t *testing.T) {
	elasticityAssuranceResource := acctest.Provider.ResourcesMap["alicloud_ecs_elasticity_assurance"]
	if elasticityAssuranceResource == nil {
		t.Fatal("the elasticity assurance resource is not registered in the provider")
	}
	for _, period := range []int{6, 9} {
		t.Run(fmt.Sprintf("year period %d", period), func(t *testing.T) {
			config := elasticityAssuranceUnitConfig("Year", period)
			if _, err := elasticityAssuranceResource.Diff(context.Background(), nil, sdktf.NewResourceConfigRaw(config), nil); err != nil {
				t.Fatalf("plan should keep the base acceptance domain for Year period %d: %v", period, err)
			}
		})
	}
	t.Run("year period above the base domain is rejected", func(t *testing.T) {
		config := elasticityAssuranceUnitConfig("Year", 10)
		if _, err := elasticityAssuranceResource.Diff(context.Background(), nil, sdktf.NewResourceConfigRaw(config), nil); err == nil {
			t.Fatal("expected period 10 with Year to be rejected")
		}
	})
}

// elasticityAssuranceUnitTestClient serves a time-division assurance whose remote interval spans 38
// days after a renewal while the configured purchase period stays 7 days.
func elasticityAssuranceUnitTestClient(t *testing.T) *client.AliyunClient {
	t.Helper()
	return elasticityAssuranceUnitTestClientWithAssurance(t, elasticityAssuranceUnitRemoteAssurance())
}

func elasticityAssuranceUnitRemoteAssurance() map[string]interface{} {
	return map[string]interface{}{
		"PrivatePoolOptionsId": elasticityAssuranceUnitTestID,
		"Status":               "Active",
		"PackageType":          "TimeDivisionElasticityAssurance",
		"StartTime":            "2026-12-19T08:47Z",
		"EndTime":              "2027-01-26T16:00Z",
		"AllocatedResources": map[string]interface{}{
			"AllocatedResource": []interface{}{
				map[string]interface{}{"InstanceType": "ecs.c6.large", "TotalAmount": 1, "zoneId": "cn-hangzhou-h"},
			},
		},
		"RecurrenceRules": map[string]interface{}{
			"RecurrenceRule": []interface{}{
				map[string]interface{}{"RecurrenceType": "Daily", "RecurrenceValue": "1", "StartHour": 0, "EndHour": 4},
			},
		},
	}
}

func elasticityAssuranceUnitTestClientWithAssurance(t *testing.T, assurance map[string]interface{}) *client.AliyunClient {
	t.Helper()
	return elasticityAssuranceUnitTestClientWithAssuranceAndRequestCounts(t, assurance, nil, nil)
}

type elasticityAssuranceUnitRequestOptions struct {
	writeCount      *int
	readCount       *int
	autoRenewCount  *int
	actions         *[]string
	delays          map[string]time.Duration
	maxRetryTimeout int
}

func elasticityAssuranceUnitTestClientWithAssuranceAndRequestCounts(t *testing.T, assurance map[string]interface{}, writeCount, readCount *int) *client.AliyunClient {
	t.Helper()
	return elasticityAssuranceUnitTestClientWithOptions(t, assurance, elasticityAssuranceUnitRequestOptions{writeCount: writeCount, readCount: readCount})
}

func elasticityAssuranceUnitTestClientWithOptions(t *testing.T, assurance map[string]interface{}, options elasticityAssuranceUnitRequestOptions) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		action := req.URL.Query().Get("Action")
		if options.actions != nil {
			*options.actions = append(*options.actions, action)
		}
		if options.writeCount != nil && action != "DescribeElasticityAssurances" && action != "DescribeElasticityAssuranceAutoRenewAttribute" {
			*options.writeCount = *options.writeCount + 1
		}
		if options.readCount != nil && (action == "DescribeElasticityAssurances" || action == "DescribeElasticityAssuranceAutoRenewAttribute") {
			*options.readCount = *options.readCount + 1
		}
		if options.autoRenewCount != nil && action == "DescribeElasticityAssuranceAutoRenewAttribute" {
			*options.autoRenewCount = *options.autoRenewCount + 1
		}
		if delay := options.delays[action]; delay > 0 {
			timer := time.NewTimer(delay)
			select {
			case <-timer.C:
			case <-req.Context().Done():
				timer.Stop()
				return
			}
		}
		switch action {
		case "DescribeElasticityAssuranceAutoRenewAttribute":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"ElasticityAssuranceRenewAttributes": map[string]interface{}{
					"ElasticityAssuranceRenewAttribute": []interface{}{
						map[string]interface{}{
							"PrivatePoolOptionsId": elasticityAssuranceUnitTestID,
							"RenewalStatus":        "Normal",
							"Period":               1,
							"PeriodUnit":           "Month",
						},
					},
				},
				"RequestId": "mock-request-id",
			})
		default:
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"ElasticityAssuranceSet": map[string]interface{}{
					"ElasticityAssuranceItem": []interface{}{assurance},
				},
				"RequestId": "mock-request-id",
			})
		}
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	cfg := &config.Config{
		AccessKey:            "test-key",
		SecretKey:            "test-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		SkipRegionValidation: true,
		MaxRetryTimeout:      options.maxRetryTimeout,
	}
	aliClient, err := client.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("ecs", endpoint)
	return aliClient
}
