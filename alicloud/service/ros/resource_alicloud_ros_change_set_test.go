package ros_test

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ros"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The template used by CREATE change sets in the basic test declares a VPC
// resource (logical id "Vpc") with two Parameters so that the parameters set
// can be modified across steps and both parameter_key and parameter_value are
// exercised by the coverage gate. Inner quotes are backslash-escaped so the
// coverage checker can unmarshal the config map as JSON.
const testAccRosChangeSetTemplateBody = `{\"ROSTemplateFormatVersion\":\"2015-09-01\",\"Parameters\":{\"VpcName\":{\"Type\":\"String\"},\"VpcCidr\":{\"Type\":\"String\",\"Default\":\"172.16.0.0/12\"}},\"Resources\":{\"Vpc\":{\"Type\":\"ALIYUN::ECS::VPC\",\"Properties\":{\"VpcName\":{\"Ref\":\"VpcName\"},\"CidrBlock\":{\"Ref\":\"VpcCidr\"}}}}}`

const testAccRosChangeSetStackPolicyBody = `{\"Statement\":[{\"Action\":\"Update:*\",\"Resource\":\"*\",\"Effect\":\"Allow\",\"Principal\":\"*\"}]}`

const testAccRosChangeSetMinimalTemplateBody = `{\"ROSTemplateFormatVersion\":\"2015-09-01\"}`

const testAccRosChangeSetImportTemplateBody = `{\"ROSTemplateFormatVersion\":\"2015-09-01\",\"Parameters\":{\"VpcName\":{\"Type\":\"String\"}},\"Resources\":{\"Vpc\":{\"Type\":\"ALIYUN::ECS::VPC\",\"DeletionPolicy\":\"Retain\",\"Properties\":{\"VpcName\":{\"Ref\":\"VpcName\"},\"CidrBlock\":\"172.16.0.0/12\"}}}}`

const testAccRosChangeSetUpdateTemplateBody = `{\"ROSTemplateFormatVersion\":\"2015-09-01\",\"Parameters\":{\"VpcName\":{\"Type\":\"String\",\"Default\":\"tf-testacc-update\"},\"VpcCidr\":{\"Type\":\"String\",\"Default\":\"172.16.0.0/12\"}},\"Resources\":{\"Vpc\":{\"Type\":\"ALIYUN::ECS::VPC\",\"Properties\":{\"VpcName\":{\"Ref\":\"VpcName\"},\"CidrBlock\":{\"Ref\":\"VpcCidr\"}}}}}`

const testAccRosChangeSetNullDefaultJSONTemplateBody = `{\"ROSTemplateFormatVersion\":\"2015-09-01\",\"Parameters\":{\"VpcName\":{\"Type\":\"String\"},\"Nullable\":{\"Type\":\"String\",\"Default\":null}},\"Resources\":{\"Vpc\":{\"Type\":\"ALIYUN::ECS::VPC\",\"Properties\":{\"VpcName\":{\"Ref\":\"VpcName\"},\"CidrBlock\":\"172.16.0.0/12\"}}}}`

const testAccRosChangeSetNullDefaultYAMLTemplateBody = "ROSTemplateFormatVersion: 2015-09-01\\nParameters:\\n  VpcName:\\n    Type: String\\n  Nullable:\\n    Type: String\\n    Default: null\\nResources:\\n  Vpc:\\n    Type: ALIYUN::ECS::VPC\\n    Properties:\\n      VpcName:\\n        Ref: VpcName\\n      CidrBlock: 172.16.0.0/12\\n"

// TestAccAliCloudROSChangeSet_basic covers the minimal valid CREATE change
// set configuration, the missing-required-name negative case and a successful
// Import. The broad attribute matrix lives in
// TestAccAliCloudROSChangeSet_complete.
func TestAccAliCloudROSChangeSet_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ros_change_set.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRosChangeSetMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ros.NewRosService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRosChangeSet")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetGenericDependence)
	associatedStackCleanup := newRosChangeSetAssociatedStackCleanup(resourceId)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             func(state *terraform.State) error { return associatedStackCleanup.checkDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": name,
					"stack_name":      name + "stack",
					"change_set_type": "CREATE",
					"template_body":   testAccRosChangeSetMinimalTemplateBody,
				}),
				Check: resource.ComposeTestCheckFunc(
					associatedStackCleanup.capture(),
					testAccCheck(map[string]string{
						"change_set_name": name,
						"stack_name":      name + "stack",
						"change_set_type": "CREATE",
						"template_body":   acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: rosChangeSetImportStateVerifyIgnore,
			},
			{
				// Removing the required change_set_name verifies the plan
				// fails before reaching the API. The final step restores
				// change_set_name so the post-test destroy renders a valid
				// config.
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": acctest.REMOVEKEY,
				}),
				ExpectError: regexp.MustCompile("Missing required argument"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": name,
				}),
			},
			{
				// A resource created without config-only attributes must plan a
				// replacement when one is added: the import-only diff suppression
				// must not hide additions on normally applied resources.
				Config: testAccConfig(map[string]interface{}{
					"parallelism": 10,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
			},
		},
	})
}

// TestAccAliCloudROSChangeSet_complete covers the CREATE-compatible attribute
// matrix, resources_to_import and a parameter modify step. Every successful
// create/update configuration step is followed by an Import verification, and
// the modify step asserts that the ForceNew change set is replaced with a new
// identity.
func TestAccAliCloudROSChangeSet_complete(t *testing.T) {
	var v map[string]interface{}
	var firstChangeSetId string
	var currentChangeSetId string
	resourceId := "alicloud_ros_change_set.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRosChangeSetMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ros.NewRosService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRosChangeSet")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetBasicDependence)
	associatedStackCleanup := newRosChangeSetAssociatedStackCleanup(resourceId)
	captureChangeSetId := func(target *string) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			rs, ok := s.RootModule().Resources[resourceId]
			if !ok {
				return fmt.Errorf("resource %s not found in state", resourceId)
			}
			*target = rs.Primary.ID
			return nil
		}
	}
	checkReplaceChangeSetId := func() resource.TestCheckFunc {
		return func(s *terraform.State) error {
			rs, ok := s.RootModule().Resources[resourceId]
			if !ok {
				return fmt.Errorf("resource %s not found in state", resourceId)
			}
			if firstChangeSetId == "" {
				return fmt.Errorf("previous change set ID was not captured")
			}
			if rs.Primary.ID == firstChangeSetId {
				return fmt.Errorf("expected a replacement change set, but ID stayed %s", firstChangeSetId)
			}
			return nil
		}
	}
	persistedImportId := func(*terraform.State) (string, error) {
		if currentChangeSetId == "" {
			return "", fmt.Errorf("current change set ID was not captured")
		}
		return currentChangeSetId, nil
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             func(state *terraform.State) error { return associatedStackCleanup.checkDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name":   name,
					"stack_name":        name + "stack",
					"change_set_type":   "CREATE",
					"description":       "Test From Terraform",
					"template_body":     testAccRosChangeSetTemplateBody,
					"disable_rollback":  true,
					"notification_urls": []string{"http://ros-notification.example.com/hook"},
					"parallelism":       10,
					"parameters": []map[string]interface{}{
						{"parameter_key": "VpcName", "parameter_value": name + "-basic"},
						{"parameter_key": "VpcCidr", "parameter_value": "172.16.0.0/12"},
					},
					"ram_role_name":     "${alicloud_ram_role.default.role_name}",
					"resource_group_id": "${alicloud_resource_manager_resource_group.default.id}",
					"stack_policy_body": testAccRosChangeSetStackPolicyBody,
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
					"timeout_in_minutes": 60,
				}),
				Check: resource.ComposeTestCheckFunc(
					associatedStackCleanup.capture(),
					testAccCheck(map[string]string{
						"change_set_name":   name,
						"stack_name":        name + "stack",
						"change_set_type":   "CREATE",
						"description":       "Test From Terraform",
						"disable_rollback":  "true",
						"parallelism":       "10",
						"tags.%":            "2",
						"tags.Created":      "TF",
						"tags.For":          "Test",
						"parameters.#":      "2",
						"resource_group_id": acctest.CHECKSET,
						"ram_role_name":     acctest.CHECKSET,
						"stack_policy_body": acctest.CHECKSET,
					}),
					captureChangeSetId(&firstChangeSetId),
					captureChangeSetId(&currentChangeSetId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: rosChangeSetImportStateVerifyIgnore,
			},
			{
				Config: AlicloudRosChangeSetBasicDependence(name) + `
removed {
  from = alicloud_ros_change_set.default
  lifecycle {
    destroy = false
  }
}
`,
			},
			{
				Config:             testAccConfig(map[string]interface{}{}),
				ResourceName:       resourceId,
				ImportState:        true,
				ImportStateIdFunc:  persistedImportId,
				ImportStatePersist: true,
				ImportStateCheck:   func(states []*terraform.InstanceState) error { return associatedStackCleanup.captureImported(states) },
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stack_name": name + "stack-import-1",
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					associatedStackCleanup.capture(),
					testAccCheck(map[string]string{
						"parallelism":         "10",
						"notification_urls.#": "1",
						"stack_name":          name + "stack-import-1",
					}),
					captureChangeSetId(&currentChangeSetId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: rosChangeSetImportStateVerifyIgnore,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// The persisted imported state must not suppress this replacement.
				// stack_name moves to a new placeholder stack and the parameters
				// set keeps the same count of two entries while the VpcName value
				// changes, so parameter_key/parameter_value are in testModifySet.
				Config: testAccConfig(map[string]interface{}{
					"stack_name": name + "stack2",
					"parameters": []map[string]interface{}{
						{"parameter_key": "VpcName", "parameter_value": name + "-basic-modify"},
						{"parameter_key": "VpcCidr", "parameter_value": "172.16.0.0/12"},
					},
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					associatedStackCleanup.capture(),
					testAccCheck(map[string]string{
						"change_set_name": name,
						"stack_name":      name + "stack2",
						"change_set_type": "CREATE",
						"parameters.#":    "2",
					}),
					checkReplaceChangeSetId(),
					captureChangeSetId(&currentChangeSetId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: rosChangeSetImportStateVerifyIgnore,
			},
			{
				Config: AlicloudRosChangeSetBasicDependence(name) + `
removed {
  from = alicloud_ros_change_set.default
  lifecycle {
    destroy = false
  }
}
`,
			},
			{
				Config:             testAccConfig(map[string]interface{}{}),
				ResourceName:       resourceId,
				ImportState:        true,
				ImportStateIdFunc:  persistedImportId,
				ImportStatePersist: true,
				ImportStateCheck:   func(states []*terraform.InstanceState) error { return associatedStackCleanup.captureImported(states) },
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stack_name": name + "stack-import-2",
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					associatedStackCleanup.capture(),
					captureChangeSetId(&currentChangeSetId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: rosChangeSetImportStateVerifyIgnore,
			},
			{
				// Changing a config-only attribute after import and recreation must still plan a replacement.
				Config: testAccConfig(map[string]interface{}{
					"parallelism": 20,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
			},
		},
	})
}

// TestAccAliCloudROSChangeSet_parameterDefaultValue covers a parameter that is
// explicitly configured with the same value as the template default. Read keeps
// the effective parameter set returned by GetChangeSet, so the explicit entry
// stays in state, the post-apply plan stays empty and the imported state matches.
// Removing the explicit default-equal entry afterwards must not produce a plan
// diff while the effective value still equals the template default.
func TestAccAliCloudROSChangeSet_parameterDefaultValue(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ros_change_set.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRosChangeSetMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ros.NewRosService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRosChangeSet")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetParameterDefaultDependence)
	associatedStackCleanup := newRosChangeSetAssociatedStackCleanup(resourceId)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             func(state *terraform.State) error { return associatedStackCleanup.checkDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": name,
					"stack_name":      name + "stack",
					"change_set_type": "CREATE",
					"description":     "Test From Terraform",
					"template_body":   testAccRosChangeSetTemplateBody,
					"parameters": []map[string]interface{}{
						{"parameter_key": "VpcName", "parameter_value": name},
						{"parameter_key": "VpcCidr", "parameter_value": "172.16.0.0/12"},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					associatedStackCleanup.capture(),
					testAccCheck(map[string]string{
						"change_set_name": name,
						"stack_name":      name + "stack",
						"change_set_type": "CREATE",
						"parameters.#":    "2",
					}),
					checkRosChangeSetParameters(resourceId, map[string]string{
						"VpcName": name,
						"VpcCidr": "172.16.0.0/12",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: rosChangeSetImportStateVerifyIgnore,
			},
			{
				// Remove the explicit entry whose value equals the template
				// default: the plan must stay empty and the effective
				// parameters keep the template default.
				Config: testAccConfig(map[string]interface{}{
					"parameters": []map[string]interface{}{
						{"parameter_key": "VpcName", "parameter_value": name},
					},
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"parameters.#": "2",
					}),
					checkRosChangeSetParameters(resourceId, map[string]string{
						"VpcName": name,
						"VpcCidr": "172.16.0.0/12",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: rosChangeSetImportStateVerifyIgnore,
			},
		},
	})
}

func TestAccAliCloudROSChangeSet_parameterNullDefault(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ros_change_set.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRosChangeSetMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ros.NewRosService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRosChangeSet")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetParameterDefaultDependence)
	associatedStackCleanup := newRosChangeSetAssociatedStackCleanup(resourceId)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             func(state *terraform.State) error { return associatedStackCleanup.checkDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": name,
					"stack_name":      name + "stack-json",
					"change_set_type": "CREATE",
					"template_body":   testAccRosChangeSetNullDefaultJSONTemplateBody,
					"parameters": []map[string]interface{}{
						{"parameter_key": "VpcName", "parameter_value": name},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					associatedStackCleanup.capture(),
					testAccCheck(map[string]string{"change_set_type": "CREATE"}),
					checkRosChangeSetParameters(resourceId, map[string]string{"VpcName": name}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: rosChangeSetImportStateVerifyIgnore,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stack_name":    name + "stack-yaml",
					"template_body": testAccRosChangeSetNullDefaultYAMLTemplateBody,
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace)},
				},
				Check: resource.ComposeTestCheckFunc(
					associatedStackCleanup.capture(),
					checkRosChangeSetParameters(resourceId, map[string]string{"VpcName": name}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: rosChangeSetImportStateVerifyIgnore,
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// TestAccAliCloudROSChangeSet_import covers the IMPORT change set scenario with
// resources_to_import, whose ResourceIdentifier is sent as a JSON string map.
func TestAccAliCloudROSChangeSet_import(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ros_change_set.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRosChangeSetMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ros.NewRosService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRosChangeSet")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetImportDependence)
	associatedStackCleanup := newRosChangeSetAssociatedStackCleanup(resourceId)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             func(state *terraform.State) error { return associatedStackCleanup.checkDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": name,
					"stack_name":      name + "stack",
					"change_set_type": "IMPORT",
					"description":     "Test From Terraform",
					"template_body":   testAccRosChangeSetImportTemplateBody,
					"parameters": []map[string]interface{}{
						{"parameter_key": "VpcName", "parameter_value": name},
					},
					"resources_to_import": []map[string]interface{}{
						{
							"resource_identifier": map[string]interface{}{"VpcId": "${alicloud_vpc.default.id}"},
							"logical_resource_id": "Vpc",
							"resource_type":       "ALIYUN::ECS::VPC",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					associatedStackCleanup.capture(),
					testAccCheck(map[string]string{
						"change_set_name":       name,
						"stack_name":            name + "stack",
						"change_set_type":       "IMPORT",
						"resources_to_import.#": "1",
						"parameters.#":          "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: rosChangeSetImportStateVerifyIgnore,
			},
		},
	})
}

// TestAccAliCloudROSChangeSet_templateId covers the template_id +
// template_version scenario (template sourced from a ROS template fixture).
func TestAccAliCloudROSChangeSet_templateId(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ros_change_set.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRosChangeSetMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ros.NewRosService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRosChangeSet")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetTemplateDependence)
	associatedStackCleanup := newRosChangeSetAssociatedStackCleanup(resourceId)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             func(state *terraform.State) error { return associatedStackCleanup.checkDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name":  name,
					"stack_name":       name + "stack",
					"change_set_type":  "CREATE",
					"description":      "Test From Terraform",
					"template_id":      "${data.alicloud_ros_templates.default.templates.0.template_id}",
					"template_version": "${data.alicloud_ros_templates.default.templates.0.template_version}",
					"parameters": []map[string]interface{}{
						{"parameter_key": "VpcName", "parameter_value": name},
						{"parameter_key": "VpcCidr", "parameter_value": "172.16.0.0/12"},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					associatedStackCleanup.capture(),
					testAccCheck(map[string]string{
						"change_set_name": name,
						"stack_name":      name + "stack",
						"change_set_type": "CREATE",
						"template_id":     acctest.CHECKSET,
						"parameters.#":    "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: rosChangeSetImportStateVerifyIgnore,
			},
		},
	})
}

// TestAccAliCloudROSChangeSet_templateIdNoVersion covers template_id without
// template_version: the one-way constraint requires template_id when
// template_version is set, but template_id alone stays valid. The scenario is
// verified and imported.
func TestAccAliCloudROSChangeSet_templateIdNoVersion(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ros_change_set.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRosChangeSetMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ros.NewRosService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRosChangeSet")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetTemplateDependence)
	associatedStackCleanup := newRosChangeSetAssociatedStackCleanup(resourceId)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             func(state *terraform.State) error { return associatedStackCleanup.checkDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": name,
					"stack_name":      name + "stack",
					"change_set_type": "CREATE",
					"description":     "Test From Terraform",
					"template_id":     "${data.alicloud_ros_templates.default.templates.0.template_id}",
					"parameters": []map[string]interface{}{
						{"parameter_key": "VpcName", "parameter_value": name},
						{"parameter_key": "VpcCidr", "parameter_value": "172.16.0.0/12"},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					associatedStackCleanup.capture(),
					testAccCheck(map[string]string{
						"change_set_name": name,
						"stack_name":      name + "stack",
						"change_set_type": "CREATE",
						"template_id":     acctest.CHECKSET,
						"parameters.#":    "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: rosChangeSetImportStateVerifyIgnore,
			},
		},
	})
}

// TestAccAliCloudROSChangeSet_templateScratch covers the template_scratch_id
// scenario (template sourced from a ROS resource import scratch).
func TestAccAliCloudROSChangeSet_templateScratch(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ros_change_set.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRosChangeSetMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ros.NewRosService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRosChangeSet")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetScratchDependence)
	associatedStackCleanup := newRosChangeSetAssociatedStackCleanup(resourceId)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             func(state *terraform.State) error { return associatedStackCleanup.checkDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name":     name,
					"stack_name":          name + "stack",
					"change_set_type":     "IMPORT",
					"description":         "Test From Terraform",
					"template_scratch_id": "${alicloud_ros_template_scratch.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					associatedStackCleanup.capture(),
					testAccCheck(map[string]string{
						"change_set_name":     name,
						"stack_name":          name + "stack",
						"change_set_type":     "IMPORT",
						"template_scratch_id": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: rosChangeSetImportStateVerifyIgnore,
			},
		},
	})
}

// TestAccAliCloudROSChangeSet_update covers the UPDATE change set scenario
// against an existing stack: use_previous_parameters, parameters overwrite,
// replacement_option, taint_resources and the temporary during-update stack
// policy. Step 3 changes only the value of a configured parameter and asserts
// that the ForceNew change set is replaced with a new identity. Every
// successful create/update step is followed by an Import verification. The
// final direct API conflict step (MultipleParameter for both the body and URL
// temporary stack policy) is rejected by the service.
func TestAccAliCloudROSChangeSet_update(t *testing.T) {
	var v map[string]interface{}
	var firstChangeSetId string
	resourceId := "alicloud_ros_change_set.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRosChangeSetMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ros.NewRosService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRosChangeSet")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetUpdateDependence)
	captureChangeSetId := func(target *string) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			rs, ok := s.RootModule().Resources[resourceId]
			if !ok {
				return fmt.Errorf("resource %s not found in state", resourceId)
			}
			*target = rs.Primary.ID
			return nil
		}
	}
	checkReplaceChangeSetId := func() resource.TestCheckFunc {
		return func(s *terraform.State) error {
			rs, ok := s.RootModule().Resources[resourceId]
			if !ok {
				return fmt.Errorf("resource %s not found in state", resourceId)
			}
			if firstChangeSetId == "" {
				return fmt.Errorf("previous change set ID was not captured")
			}
			if rs.Primary.ID == firstChangeSetId {
				return fmt.Errorf("expected a replacement change set, but ID stayed %s", firstChangeSetId)
			}
			return nil
		}
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             checkRosChangeSetDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": name,
					"change_set_type": "UPDATE",
					"stack_id":        "${alicloud_ros_stack.default.id}",
					"description":     "Test From Terraform",
					"template_body":   testAccRosChangeSetUpdateTemplateBody,
					"parameters": []map[string]interface{}{
						{"parameter_key": "VpcName", "parameter_value": "tf-testacc-update"},
						{"parameter_key": "VpcCidr", "parameter_value": "172.16.1.0/24"},
					},
					"replacement_option":              "Disabled",
					"taint_resources":                 []string{"Vpc"},
					"use_previous_parameters":         true,
					"stack_policy_during_update_body": testAccRosChangeSetStackPolicyBody,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"change_set_name":         name,
						"change_set_type":         "UPDATE",
						"stack_id":                acctest.CHECKSET,
						"taint_resources.#":       "1",
						"use_previous_parameters": "true",
					}),
					checkRosChangeSetParameters(resourceId, map[string]string{
						"VpcName": "tf-testacc-update",
						"VpcCidr": "172.16.1.0/24",
					}),
					captureChangeSetId(&firstChangeSetId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: rosChangeSetImportStateVerifyIgnore,
			},
			{
				// Changing only the VpcCidr value keeps the configured
				// parameter count at two and must still replace the ForceNew
				// change set instead of planning an in-place update; the new
				// change set identity is asserted.
				Config: testAccConfig(map[string]interface{}{
					"parameters": []map[string]interface{}{
						{"parameter_key": "VpcName", "parameter_value": "tf-testacc-update"},
						{"parameter_key": "VpcCidr", "parameter_value": "172.16.2.0/24"},
					},
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"change_set_name": name,
						"change_set_type": "UPDATE",
						"stack_id":        acctest.CHECKSET,
					}),
					checkRosChangeSetParameters(resourceId, map[string]string{
						"VpcName": "tf-testacc-update",
						"VpcCidr": "172.16.2.0/24",
					}),
					checkReplaceChangeSetId(),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: rosChangeSetImportStateVerifyIgnore,
			},
			{
				// StackPolicyDuringUpdateBody from step 1 is still in the
				// accumulated config, so adding the URL parameter sends both
				// and the UPDATE change set is rejected with MultipleParameter.
				Config: testAccConfig(map[string]interface{}{
					"stack_policy_during_update_url": "https://ros-stack-policy.example.com/policy.json",
				}),
				ExpectError: regexp.MustCompile("MultipleParameter"),
			},
		},
	})
}

// TestAccAliCloudROSChangeSet_tags covers tags creation and read-back. A tag
// key with the sae.do.not.delete. prefix is accepted and echoed by ROS, so it
// must round-trip through Read without triggering a replacement plan.
func TestAccAliCloudROSChangeSet_tags(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ros_change_set.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRosChangeSetMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ros.NewRosService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRosChangeSet")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetTagsDependence)
	associatedStackCleanup := newRosChangeSetAssociatedStackCleanup(resourceId)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             func(state *terraform.State) error { return associatedStackCleanup.checkDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": name,
					"stack_name":      name + "stack",
					"change_set_type": "CREATE",
					"description":     "Test From Terraform",
					"template_body":   testAccRosChangeSetMinimalTemplateBody,
					"tags": map[string]string{
						"Created":                "TF",
						"For":                    "Test",
						`"sae.do.not.delete.tf"`: "keep",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					associatedStackCleanup.capture(),
					testAccCheck(map[string]string{
						"change_set_name":           name,
						"stack_name":                name + "stack",
						"change_set_type":           "CREATE",
						"tags.%":                    "3",
						"tags.Created":              "TF",
						"tags.For":                  "Test",
						"tags.sae.do.not.delete.tf": "keep",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: rosChangeSetImportStateVerifyIgnore,
			},
		},
	})
}

// TestAccAliCloudROSChangeSet_templateUrl covers a successful template_url
// lifecycle against a controllable template hosted on OSS. The change set is
// created from the URL and verified, then imported.
func TestAccAliCloudROSChangeSet_templateUrl(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ros_change_set.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRosChangeSetMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ros.NewRosService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRosChangeSet")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetTemplateUrlDependence)
	associatedStackCleanup := newRosChangeSetAssociatedStackCleanup(resourceId)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             func(state *terraform.State) error { return associatedStackCleanup.checkDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": name,
					"stack_name":      name + "stack",
					"change_set_type": "CREATE",
					"description":     "Test From Terraform",
					"template_url":    "oss://${alicloud_oss_bucket.default.bucket}/${alicloud_oss_bucket_object.default.key}",
				}),
				Check: resource.ComposeTestCheckFunc(
					associatedStackCleanup.capture(),
					testAccCheck(map[string]string{
						"change_set_name": name,
						"stack_name":      name + "stack",
						"change_set_type": "CREATE",
						"template_url":    acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: rosChangeSetImportStateVerifyIgnore,
			},
		},
	})
}

// TestAccAliCloudROSChangeSet_templateBodyUrlConflict verifies that
// template_body and template_url cannot be configured together: the create-time
// template source validation rejects the pair during plan, before any request
// is sent to ROS.
func TestAccAliCloudROSChangeSet_templateBodyUrlConflict(t *testing.T) {
	resourceId := "alicloud_ros_change_set.default"
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetConflictDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             checkRosChangeSetDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": name,
					"stack_name":      name + "stack",
					"change_set_type": "CREATE",
					"description":     "Test From Terraform",
					"template_body":   testAccRosChangeSetMinimalTemplateBody,
					"template_url":    "https://ros-template.example.com/template.json",
				}),
				ExpectError: regexp.MustCompile("(?s)only one of\\s+`template_body,template_id,template_scratch_id,template_url`\\s+can be\\s+specified"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_url": acctest.REMOVEKEY,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// TestAccAliCloudROSChangeSet_stackPolicyUrlConflict covers stack_policy_url by
// sending StackPolicyBody and StackPolicyURL in the same request. The API
// rejects the request before creating any resource, so the case leaves no
// residue.
func TestAccAliCloudROSChangeSet_stackPolicyUrlConflict(t *testing.T) {
	resourceId := "alicloud_ros_change_set.default"
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetConflictDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             checkRosChangeSetDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name":   name,
					"stack_name":        name + "stack",
					"change_set_type":   "CREATE",
					"description":       "Test From Terraform",
					"template_body":     testAccRosChangeSetMinimalTemplateBody,
					"stack_policy_body": testAccRosChangeSetStackPolicyBody,
					"stack_policy_url":  "https://ros-stack-policy.example.com/policy.json",
				}),
				ExpectError: regexp.MustCompile("MultipleParameter"),
			},
		},
	})
}

// TestAccAliCloudROSChangeSet_parametersLimit rejects more than the API's 200
// CreateChangeSet Parameters entries during configuration validation, before
// any cloud request is sent.
func TestAccAliCloudROSChangeSet_parametersLimit(t *testing.T) {
	resourceId := "alicloud_ros_change_set.default"
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetLimitDependence)
	parameters := make([]map[string]interface{}, 0, 201)
	for i := 0; i < 201; i++ {
		parameters = append(parameters, map[string]interface{}{
			"parameter_key":   fmt.Sprintf("Param%03d", i),
			"parameter_value": "value",
		})
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             checkRosChangeSetDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": name,
					"stack_name":      name + "stack",
					"change_set_type": "CREATE",
					"template_body":   testAccRosChangeSetMinimalTemplateBody,
					"parameters":      parameters,
				}),
				ExpectError: regexp.MustCompile(`No more than 200 "parameters" blocks are allowed`),
			},
		},
	})
}

// TestAccAliCloudROSChangeSet_tagsLimit rejects more than the API's 20 Tags
// entries at plan time (TypeMap has no MaxItems in SDKv2).
func TestAccAliCloudROSChangeSet_tagsLimit(t *testing.T) {
	resourceId := "alicloud_ros_change_set.default"
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetLimitDependence)
	tags := make(map[string]string, 21)
	for i := 0; i < 21; i++ {
		tags[fmt.Sprintf("Key%02d", i)] = "value"
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             checkRosChangeSetDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": name,
					"stack_name":      name + "stack",
					"change_set_type": "CREATE",
					"template_body":   testAccRosChangeSetMinimalTemplateBody,
					"tags":            tags,
				}),
				ExpectError: regexp.MustCompile("tags supports at most 20 entries"),
			},
		},
	})
}

// TestAccAliCloudROSChangeSet_notificationUrlsLimit rejects more than the
// API's 5 NotificationURLs entries during configuration validation, before
// any cloud request is sent.
func TestAccAliCloudROSChangeSet_notificationUrlsLimit(t *testing.T) {
	resourceId := "alicloud_ros_change_set.default"
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetLimitDependence)
	urls := make([]string, 0, 6)
	for i := 0; i < 6; i++ {
		urls = append(urls, fmt.Sprintf("http://ros-notification-%d.example.com/hook", i))
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             checkRosChangeSetDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name":   name,
					"stack_name":        name + "stack",
					"change_set_type":   "CREATE",
					"template_body":     testAccRosChangeSetMinimalTemplateBody,
					"notification_urls": urls,
				}),
				ExpectError: regexp.MustCompile(`(?s)notification_urls supports 5 item.*declared`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"notification_urls": acctest.REMOVEKEY,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// TestAccAliCloudROSChangeSet_taintResourcesLimit rejects more than the API's
// 100 TaintResources entries during configuration validation, before any
// cloud request is sent.
func TestAccAliCloudROSChangeSet_taintResourcesLimit(t *testing.T) {
	resourceId := "alicloud_ros_change_set.default"
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetLimitDependence)
	resources := make([]string, 0, 101)
	for i := 0; i < 101; i++ {
		resources = append(resources, fmt.Sprintf("Resource%d", i))
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             checkRosChangeSetDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": name,
					"stack_name":      name + "stack",
					"change_set_type": "CREATE",
					"template_body":   testAccRosChangeSetMinimalTemplateBody,
					"taint_resources": resources,
				}),
				ExpectError: regexp.MustCompile(`(?s)taint_resources supports 100 item.*declared`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"taint_resources": acctest.REMOVEKEY,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// TestAccAliCloudROSChangeSet_resourcesToImportLimit rejects more than the
// API's 300 ResourcesToImport entries during configuration validation, before
// any cloud request is sent.
func TestAccAliCloudROSChangeSet_resourcesToImportLimit(t *testing.T) {
	resourceId := "alicloud_ros_change_set.default"
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetLimitDependence)
	entries := make([]map[string]interface{}, 0, 301)
	for i := 0; i < 301; i++ {
		entries = append(entries, map[string]interface{}{
			"resource_identifier": map[string]interface{}{"VpcId": fmt.Sprintf("vpc-%d", i)},
			"logical_resource_id": fmt.Sprintf("Vpc%d", i),
			"resource_type":       "ALIYUN::ECS::VPC",
		})
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             checkRosChangeSetDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name":     name,
					"stack_name":          name + "stack",
					"change_set_type":     "IMPORT",
					"template_body":       testAccRosChangeSetMinimalTemplateBody,
					"resources_to_import": entries,
				}),
				ExpectError: regexp.MustCompile(`No more than 300 "resources_to_import" blocks are allowed`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resources_to_import": acctest.REMOVEKEY,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// TestAccAliCloudROSChangeSet_parallelismNegative rejects a negative
// parallelism value during configuration validation, before any cloud request
// is sent.
func TestAccAliCloudROSChangeSet_parallelismNegative(t *testing.T) {
	resourceId := "alicloud_ros_change_set.default"
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetLimitDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             checkRosChangeSetDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": name,
					"stack_name":      name + "stack",
					"change_set_type": "CREATE",
					"template_body":   testAccRosChangeSetMinimalTemplateBody,
					"parallelism":     -1,
				}),
				ExpectError: regexp.MustCompile(`expected parallelism to be at least \(0\), got -1`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"parallelism": acctest.REMOVEKEY,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// TestAccAliCloudROSChangeSet_resourcesToImportRequired rejects every
// incomplete resources_to_import entry at plan time: missing and explicitly
// empty resource_identifier, logical_resource_id and resource_type.
func TestAccAliCloudROSChangeSet_resourcesToImportRequired(t *testing.T) {
	resourceId := "alicloud_ros_change_set.default"
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetLimitDependence)
	resourceIdentifierRequired := regexp.MustCompile("resource_identifier is required for each resources_to_import entry")
	logicalResourceIdRequired := regexp.MustCompile("logical_resource_id is required for each resources_to_import entry")
	resourceTypeRequired := regexp.MustCompile("resource_type is required for each resources_to_import entry")
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             checkRosChangeSetDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": name,
					"stack_name":      name + "stack",
					"change_set_type": "IMPORT",
					"template_body":   testAccRosChangeSetMinimalTemplateBody,
					"resources_to_import": []map[string]interface{}{
						{
							"logical_resource_id": "Vpc",
							"resource_type":       "ALIYUN::ECS::VPC",
						},
					},
				}),
				ExpectError: resourceIdentifierRequired,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resources_to_import": []map[string]interface{}{
						{
							"resource_identifier": map[string]interface{}{},
							"logical_resource_id": "Vpc",
							"resource_type":       "ALIYUN::ECS::VPC",
						},
					},
				}),
				ExpectError: resourceIdentifierRequired,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resources_to_import": []map[string]interface{}{
						{
							"resource_identifier": map[string]interface{}{"VpcId": "vpc-123456"},
							"resource_type":       "ALIYUN::ECS::VPC",
						},
					},
				}),
				ExpectError: logicalResourceIdRequired,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resources_to_import": []map[string]interface{}{
						{
							"resource_identifier": map[string]interface{}{"VpcId": "vpc-123456"},
							"logical_resource_id": "",
							"resource_type":       "ALIYUN::ECS::VPC",
						},
					},
				}),
				ExpectError: logicalResourceIdRequired,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resources_to_import": []map[string]interface{}{
						{
							"resource_identifier": map[string]interface{}{"VpcId": "vpc-123456"},
							"logical_resource_id": "Vpc",
						},
					},
				}),
				ExpectError: resourceTypeRequired,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resources_to_import": []map[string]interface{}{
						{
							"resource_identifier": map[string]interface{}{"VpcId": "vpc-123456"},
							"logical_resource_id": "Vpc",
							"resource_type":       "",
						},
					},
				}),
				ExpectError: resourceTypeRequired,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resources_to_import": acctest.REMOVEKEY,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// TestAccAliCloudROSChangeSet_templateSourceExclusive rejects every invalid
// template source combination during plan validation, before any cloud request
// is sent: no effective source, each conflicting pair of the four documented
// alternatives and template_version without template_id. Explicit empty strings
// keep the base zero-value semantics and count as unset.
func TestAccAliCloudROSChangeSet_templateSourceExclusive(t *testing.T) {
	resourceId := "alicloud_ros_change_set.default"
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-ros-changeset-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetLimitDependence)
	onlyOneSource := regexp.MustCompile("(?s)only one of\\s+`template_body,template_id,template_scratch_id,template_url`\\s+can be\\s+specified")
	oneSourceRequired := regexp.MustCompile("(?s)one of\\s+`template_body,template_id,template_scratch_id,template_url`\\s+must be\\s+specified")
	versionRequiresTemplateId := regexp.MustCompile("(?s)`template_version`\\s+requires\\s+`template_id`")
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             checkRosChangeSetDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": name,
					"stack_name":      name + "stack",
					"change_set_type": "CREATE",
				}),
				ExpectError: oneSourceRequired,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_id": "",
				}),
				ExpectError: oneSourceRequired,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_id":   acctest.REMOVEKEY,
					"template_body": testAccRosChangeSetMinimalTemplateBody,
					"template_url":  "https://ros-template.example.com/template.json",
				}),
				ExpectError: onlyOneSource,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_url": acctest.REMOVEKEY,
					"template_id":  "template-id-1",
				}),
				ExpectError: onlyOneSource,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_id":         acctest.REMOVEKEY,
					"template_scratch_id": "scratch-id-1",
				}),
				ExpectError: onlyOneSource,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_body":       acctest.REMOVEKEY,
					"template_scratch_id": acctest.REMOVEKEY,
					"template_id":         "template-id-1",
					"template_url":        "https://ros-template.example.com/template.json",
				}),
				ExpectError: onlyOneSource,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_url":        acctest.REMOVEKEY,
					"template_scratch_id": "scratch-id-1",
				}),
				ExpectError: onlyOneSource,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_id":  acctest.REMOVEKEY,
					"template_url": "https://ros-template.example.com/template.json",
				}),
				ExpectError: onlyOneSource,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_url":        acctest.REMOVEKEY,
					"template_scratch_id": acctest.REMOVEKEY,
					"template_body":       testAccRosChangeSetMinimalTemplateBody,
					"template_version":    "v1",
				}),
				ExpectError: versionRequiresTemplateId,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_body":    acctest.REMOVEKEY,
					"template_id":      "template-id-1",
					"template_version": "",
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_id":      acctest.REMOVEKEY,
					"template_body":    "",
					"template_url":     "https://ros-template.example.com/template.json",
					"template_version": acctest.REMOVEKEY,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_url":  acctest.REMOVEKEY,
					"template_body": acctest.REMOVEKEY,
				}),
				ExpectError: oneSourceRequired,
			},
		},
	})
}

func checkRosChangeSetParameters(resourceName string, expected map[string]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceName)
		}
		found := make(map[string]string)
		for attr, val := range rs.Primary.Attributes {
			if !strings.HasPrefix(attr, "parameters.") {
				continue
			}
			parts := strings.Split(attr, ".")
			if len(parts) != 3 || parts[2] != "parameter_key" {
				continue
			}
			found[val] = rs.Primary.Attributes["parameters."+parts[1]+".parameter_value"]
		}
		for key, value := range expected {
			if got, ok := found[key]; !ok || got != value {
				return fmt.Errorf("parameter %q = %q (present: %v), want %q; parameters in state: %v", key, got, ok, value, found)
			}
		}
		return nil
	}
}

func checkRosChangeSetDestroy(state *terraform.State) error {
	rosServiceClient := ros.NewRosService(acctest.Provider.Meta().(*client.AliyunClient))
	for _, rs := range state.RootModule().Resources {
		if "alicloud_ros_change_set" != rs.Type {
			continue
		}
		changeSetId := rs.Primary.ID
		deadline := time.Now().Add(60 * time.Second)
		for {
			object, err := rosServiceClient.DescribeRosChangeSet(changeSetId)
			if err != nil {
				if errs.NotFoundError(err) {
					break
				}
				return errs.WrapError(err)
			}
			if status, ok := object["Status"].(string); ok && status == "DELETE_COMPLETE" {
				break
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("ROS ChangeSet %s was not destroyed (status: %v)", changeSetId, object["Status"])
			}
			time.Sleep(2 * time.Second)
		}
	}
	return nil
}

type rosChangeSetAssociatedStackCleanup struct {
	resourceName string
	stackIds     map[string]struct{}
}

func newRosChangeSetAssociatedStackCleanup(resourceName string) *rosChangeSetAssociatedStackCleanup {
	return &rosChangeSetAssociatedStackCleanup{resourceName: resourceName, stackIds: make(map[string]struct{})}
}

func (c *rosChangeSetAssociatedStackCleanup) capture() resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[c.resourceName]
		if !ok {
			return fmt.Errorf("resource %s not found in state", c.resourceName)
		}
		changeSetType := rs.Primary.Attributes["change_set_type"]
		if (changeSetType != "CREATE" && changeSetType != "IMPORT") || rs.Primary.Attributes["stack_name"] == "" {
			return nil
		}
		stackId := rs.Primary.Attributes["stack_id"]
		if stackId == "" {
			return fmt.Errorf("change set %s has no associated stack ID", rs.Primary.ID)
		}
		c.stackIds[stackId] = struct{}{}
		return nil
	}
}

func (c *rosChangeSetAssociatedStackCleanup) captureImported(states []*terraform.InstanceState) error {
	for _, state := range states {
		if state == nil {
			continue
		}
		changeSetType := state.Attributes["change_set_type"]
		if (changeSetType != "CREATE" && changeSetType != "IMPORT") || state.Attributes["stack_name"] == "" {
			continue
		}
		stackId := state.Attributes["stack_id"]
		if stackId == "" {
			return fmt.Errorf("change set %s has no associated stack ID", state.ID)
		}
		c.stackIds[stackId] = struct{}{}
	}
	return nil
}

func (c *rosChangeSetAssociatedStackCleanup) checkDestroy(state *terraform.State) error {
	if err := checkRosChangeSetDestroy(state); err != nil {
		return err
	}
	if len(c.stackIds) == 0 {
		return nil
	}
	aliClient := acctest.Provider.Meta().(*client.AliyunClient)
	rosServiceClient := ros.NewRosService(aliClient)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	deadline, _ := ctx.Deadline()
	for stackId := range c.stackIds {
		_, err := helper.RetryWithPolicy(ctx, time.Until(deadline), helper.DefaultWritePolicy().WithExtraCodes("ActionInProgress"), func() (map[string]interface{}, error) {
			return aliClient.RpcPostWithContext(ctx, "ROS", "2019-09-10", "DeleteStack", nil, map[string]interface{}{
				"RegionId": aliClient.RegionId,
				"StackId":  stackId,
			})
		})
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"StackNotFound"}) || errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("deleting associated stack %s: %w", stackId, err)
		}
		stateConf := helper.BuildStateConf([]string{}, []string{"DELETE_COMPLETE"}, time.Until(deadline), 2*time.Second, func() (interface{}, string, error) {
			object, err := rosServiceClient.DescribeRosStack(stackId)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"StackNotFound"}) || errs.NotFoundError(err) {
					return nil, "DELETE_COMPLETE", nil
				}
				return nil, "", err
			}
			status, ok := object["Status"].(string)
			if !ok {
				return nil, "", fmt.Errorf("stack %s has no string status", stackId)
			}
			if status == "DELETE_FAILED" {
				return object, status, fmt.Errorf("stack %s deletion failed", stackId)
			}
			return object, status, nil
		})
		if _, err := stateConf.WaitForStateContext(ctx); err != nil {
			return fmt.Errorf("waiting for associated stack %s deletion: %w", stackId, err)
		}
	}
	return nil
}

var AlicloudRosChangeSetMap = map[string]string{
	"status": acctest.CHECKSET,
}

var rosChangeSetImportStateVerifyIgnore = []string{
	"notification_urls", "parallelism", "ram_role_name", "replacement_option",
	"resources_to_import", "stack_policy_body",
	"stack_policy_during_update_body", "stack_policy_during_update_url",
	"stack_policy_url", "taint_resources", "template_id",
	"template_scratch_id", "template_url", "template_version",
	"use_previous_parameters", "recreate_config_only_state",
}

func AlicloudRosChangeSetBasicDependence(name string) string {
	return fmt.Sprintf(`
resource "alicloud_resource_manager_resource_group" "default" {
  display_name        = "%s"
  resource_group_name = "%s"
}

resource "alicloud_ram_role" "default" {
  role_name = "%s"
  force     = true
  assume_role_policy_document = <<EOF
{
  "Statement": [
    {
      "Action": "sts:AssumeRole",
      "Effect": "Allow",
      "Principal": {
        "Service": [
          "ros.aliyuncs.com"
        ]
      }
    }
  ],
  "Version": "1"
}
EOF
}

resource "alicloud_vpc" "default" {
  vpc_name   = "%s"
  cidr_block = "172.16.0.0/12"
}
`, name, name, name, name)
}

func AlicloudRosChangeSetImportDependence(name string) string {
	return fmt.Sprintf(`
resource "alicloud_vpc" "default" {
  vpc_name   = "%s"
  cidr_block = "172.16.0.0/12"
}
`, name)
}

func AlicloudRosChangeSetTemplateDependence(name string) string {
	return fmt.Sprintf(`
resource "alicloud_ros_template" "default" {
  template_name = "%s"
  template_body = "%s"
}

data "alicloud_ros_templates" "default" {
  ids            = [alicloud_ros_template.default.id]
  enable_details = true
}
`, name, testAccRosChangeSetTemplateBody)
}

func AlicloudRosChangeSetScratchDependence(name string) string {
	return fmt.Sprintf(`
resource "alicloud_vpc" "default" {
  vpc_name   = "%s"
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_ros_template_scratch" "default" {
  description           = "%s"
  template_scratch_type = "ResourceImport"
  source_resources {
    resource_id   = alicloud_vpc.default.id
    resource_type = "ALIYUN::ECS::VPC"
  }
  preference_parameters {
    parameter_key   = "DeletionPolicy"
    parameter_value = "Retain"
  }
}
`, name, name)
}

func AlicloudRosChangeSetUpdateDependence(name string) string {
	return fmt.Sprintf(`
resource "alicloud_ros_stack" "default" {
  stack_name    = "%[1]s-stack"
  template_body = "%[2]s"
  parameters {
    parameter_key   = "VpcName"
    parameter_value = "tf-testacc-update"
  }
  parameters {
    parameter_key   = "VpcCidr"
    parameter_value = "172.16.0.0/12"
  }
  timeout_in_minutes = 10
  // GetStackPolicy echoes an empty object for policy-less stacks, which Read
  // writes back and makes the post-apply plan non-empty; the fixture declares
  // the policy explicitly so state converges with the config.
  stack_policy_body = "%[3]s"
}
`, name, testAccRosChangeSetUpdateTemplateBody, testAccRosChangeSetStackPolicyBody)
}

func AlicloudRosChangeSetTagsDependence(name string) string {
	return ""
}

func AlicloudRosChangeSetParameterDefaultDependence(name string) string {
	return ""
}

func AlicloudRosChangeSetLimitDependence(name string) string {
	return ""
}

func AlicloudRosChangeSetConflictDependence(name string) string {
	return ""
}

func AlicloudRosChangeSetGenericDependence(name string) string {
	return ""
}

func AlicloudRosChangeSetTemplateUrlDependence(name string) string {
	return fmt.Sprintf(`
resource "alicloud_oss_bucket" "default" {
  bucket = "%[1]s"
}

resource "alicloud_oss_bucket_object" "default" {
  bucket  = alicloud_oss_bucket.default.bucket
  key     = "template.json"
  content = "%[2]s"
}
`, name, testAccRosChangeSetMinimalTemplateBody)
}
