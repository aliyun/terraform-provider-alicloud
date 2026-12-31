package ros_test

import (
	"context"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ros"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const rosChangeSetTemplateBody = `{\"ROSTemplateFormatVersion\":\"2015-09-01\",\"Parameters\":{\"VpcName\":{\"Type\":\"String\"},\"VpcCidr\":{\"Type\":\"String\"}},\"Resources\":{\"Vpc\":{\"Type\":\"ALIYUN::ECS::VPC\",\"Properties\":{\"VpcName\":{\"Ref\":\"VpcName\"},\"CidrBlock\":{\"Ref\":\"VpcCidr\"}}}}}`

const rosChangeSetUpdateTemplateBody = `{\"ROSTemplateFormatVersion\":\"2015-09-01\",\"Parameters\":{\"VpcName\":{\"Type\":\"String\",\"Default\":\"tf-testacc-update\"},\"VpcCidr\":{\"Type\":\"String\",\"Default\":\"172.16.0.0/12\"}},\"Resources\":{\"Vpc\":{\"Type\":\"ALIYUN::ECS::VPC\",\"Properties\":{\"VpcName\":{\"Ref\":\"VpcName\"},\"CidrBlock\":{\"Ref\":\"VpcCidr\"}}}}}`

const rosChangeSetMinimalTemplateBody = `{\"ROSTemplateFormatVersion\":\"2015-09-01\"}`

const rosChangeSetStackPolicyBody = `{\"Statement\":[{\"Effect\":\"Allow\",\"Action\":\"Update:*\",\"Principal\":\"*\",\"Resource\":\"*\"}]}`

const rosChangeSetStackPolicyJSON = `{"Statement":[{"Effect":"Allow","Action":"Update:*","Principal":"*","Resource":"*"}]}`

func TestAccAliCloudROSChangeSet_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ros_change_set.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRosChangeSetMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ros.NewRosService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRosChangeSet")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccRosChangeSet%d", rand)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetBasicDependence)
	cleanup := newROSChangeSetStackCleanup(resourceId)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: func(state *terraform.State) error {
			return cleanup.checkDestroy(state)
		},
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": name,
					"stack_name":      name + "stack",
					"change_set_type": "CREATE",
					"description":     "Test From Terraform",
					"template_body":   rosChangeSetMinimalTemplateBody,
				}),
				Check: resource.ComposeTestCheckFunc(
					cleanup.capture(),
					testAccCheck(map[string]string{
						"change_set_name": name,
						"stack_name":      name + "stack",
						"change_set_type": "CREATE",
						"description":     "Test From Terraform",
						"template_body":   acctest.CHECKSET,
					}),
				),
			},
			{
				// Removing the required change_set_name verifies the plan
				// fails before reaching the API. The final step below
				// restores change_set_name so the post-test destroy renders
				// a valid config; the persistent attributeMap would otherwise
				// keep it deleted after REMOVEKEY, and the import step's
				// config is not used for deferred destroy.
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": acctest.REMOVEKEY,
				}),
				ExpectError: regexp.MustCompile("Missing required argument"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": name,
				}),
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notification_urls", "ram_role_name", "replacement_option", "stack_policy_body", "stack_policy_during_update_body", "stack_policy_during_update_url", "stack_policy_url", "template_url", "use_previous_parameters"},
			},
			{
				// Restoring change_set_name ensures the post-test destroy
				// renders a valid config containing the required argument.
				// The import step above does not supply the config used for
				// deferred destroy, so without this step the destroy would
				// reuse the REMOVEKEY state and fail schema validation.
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"change_set_name": name,
					}),
				),
			},
			{
				// template_url, stack policy URLs/bodies and UPDATE-only
				// fields cannot be applied together on this CREATE change
				// set, so they are rendered into a plan-only step that
				// verifies schema configuration without applying it.
				// parameters is kept in this plan-only step because the
				// CREATE change set uses the minimal template, which does not
				// declare DBPassword; its round-trip and sensitive handling
				// are covered by targeted unit tests.
				Config: testAccConfig(map[string]interface{}{
					"disable_rollback":  true,
					"notification_urls": []string{"https://tf-acc-ros-change-set.example.com/notify"},
					"parameters": []map[string]interface{}{
						{
							"parameter_key":   "DBPassword",
							"parameter_value": "S3cr3t!",
						},
					},
					"ram_role_name":                   "AliyunROSExecuteRole",
					"replacement_option":              "Enabled",
					"stack_id":                        "placeholder-stack-id",
					"stack_policy_body":               `{\"Statement\":[{\"Effect\":\"Allow\",\"Action\":\"Update:*\",\"Principal\":\"*\",\"Resource\":\"*\"}]}`,
					"stack_policy_during_update_body": `{\"Statement\":[{\"Effect\":\"Allow\",\"Action\":\"Update:*\",\"Principal\":\"*\",\"Resource\":\"*\"}]}`,
					"stack_policy_during_update_url":  "https://tf-acc-ros-change-set.example.com/policy-update.json",
					"stack_policy_url":                "https://tf-acc-ros-change-set.example.com/policy.json",
					"template_url":                    "https://tf-acc-ros-change-set.example.com/template.json",
					"timeout_in_minutes":              60,
					"use_previous_parameters":         true,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccAliCloudROSChangeSet_complete(t *testing.T) {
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
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetBasicDependence)
	cleanup := newROSChangeSetStackCleanup(resourceId)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: func(state *terraform.State) error {
			return cleanup.checkDestroy(state)
		},
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name":   name,
					"stack_name":        name + "-stack",
					"change_set_type":   "CREATE",
					"description":       "Test From Terraform",
					"template_body":     rosChangeSetTemplateBody,
					"disable_rollback":  true,
					"notification_urls": []string{"http://ros-notification.example.com/hook"},
					"parameters": []map[string]interface{}{
						{
							"parameter_key":   "VpcName",
							"parameter_value": name + "-basic",
						},
						{
							"parameter_key":   "VpcCidr",
							"parameter_value": "172.16.0.0/12",
						},
					},
					"stack_policy_body":  rosChangeSetStackPolicyBody,
					"timeout_in_minutes": 60,
				}),
				Check: resource.ComposeTestCheckFunc(
					cleanup.capture(),
					testAccCheck(map[string]string{
						"change_set_name":     name,
						"stack_name":          name + "-stack",
						"change_set_type":     "CREATE",
						"description":         "Test From Terraform",
						"disable_rollback":    "true",
						"notification_urls.#": "1",
						"parameters.#":        "2",
						"timeout_in_minutes":  "60",
					}),
					checkRosChangeSetParameters(resourceId, map[string]string{
						"VpcName": name + "-basic",
						"VpcCidr": "172.16.0.0/12",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notification_urls", "ram_role_name", "replacement_option", "stack_policy_body", "stack_policy_during_update_body", "stack_policy_during_update_url", "stack_policy_url", "template_url", "use_previous_parameters"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stack_name": name + "-stack2",
					"parameters": []map[string]interface{}{
						{
							"parameter_key":   "VpcName",
							"parameter_value": name + "-basic-modify",
						},
						{
							"parameter_key":   "VpcCidr",
							"parameter_value": "172.16.1.0/24",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					cleanup.capture(),
					testAccCheck(map[string]string{
						"stack_name":   name + "-stack2",
						"parameters.#": "2",
					}),
					checkRosChangeSetParameters(resourceId, map[string]string{
						"VpcName": name + "-basic-modify",
						"VpcCidr": "172.16.1.0/24",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notification_urls", "ram_role_name", "replacement_option", "stack_policy_body", "stack_policy_during_update_body", "stack_policy_during_update_url", "stack_policy_url", "template_url", "use_previous_parameters"},
			},
			{
				// Plan-only coverage for ram_role_name; this test does not
				// provision a RAM role.
				Config: testAccConfig(map[string]interface{}{
					"ram_role_name": "tf-testacc-ros-changeset-role",
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccAliCloudROSChangeSet_update(t *testing.T) {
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
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosChangeSetUpdateDependence)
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
					"template_body":   rosChangeSetUpdateTemplateBody,
					"parameters": []map[string]interface{}{
						{
							"parameter_key":   "VpcName",
							"parameter_value": "tf-testacc-update",
						},
						{
							"parameter_key":   "VpcCidr",
							"parameter_value": "172.16.1.0/24",
						},
					},
					"replacement_option":              "Disabled",
					"use_previous_parameters":         true,
					"stack_policy_during_update_body": rosChangeSetStackPolicyBody,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"change_set_name":                 name,
						"change_set_type":                 "UPDATE",
						"stack_id":                        acctest.CHECKSET,
						"replacement_option":              "Disabled",
						"use_previous_parameters":         "true",
						"stack_policy_during_update_body": rosChangeSetStackPolicyJSON,
						"parameters.#":                    "2",
					}),
					checkRosChangeSetParameters(resourceId, map[string]string{
						"VpcName": "tf-testacc-update",
						"VpcCidr": "172.16.1.0/24",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notification_urls", "ram_role_name", "replacement_option", "stack_policy_body", "stack_policy_during_update_body", "stack_policy_during_update_url", "stack_policy_url", "template_url", "use_previous_parameters"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name":                 name + "-policy-url",
					"stack_policy_during_update_body": acctest.REMOVEKEY,
					"stack_policy_url":                "oss://${alicloud_oss_bucket.default.bucket}/${alicloud_oss_bucket_object.policy.key}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"change_set_name":                 name + "-policy-url",
						"stack_policy_during_update_body": acctest.REMOVEKEY,
						"stack_id":                        acctest.CHECKSET,
						"stack_policy_url":                "oss://" + name + "/stack-policy.json",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notification_urls", "ram_role_name", "replacement_option", "stack_policy_body", "stack_policy_during_update_body", "stack_policy_during_update_url", "stack_policy_url", "template_url", "use_previous_parameters"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name":                name + "-during-update-url",
					"stack_policy_url":               acctest.REMOVEKEY,
					"stack_policy_during_update_url": "oss://${alicloud_oss_bucket.default.bucket}/${alicloud_oss_bucket_object.policy.key}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"change_set_name":                name + "-during-update-url",
						"stack_policy_url":               acctest.REMOVEKEY,
						"stack_id":                       acctest.CHECKSET,
						"stack_policy_during_update_url": "oss://" + name + "/stack-policy.json",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notification_urls", "ram_role_name", "replacement_option", "stack_policy_body", "stack_policy_during_update_body", "stack_policy_during_update_url", "stack_policy_url", "template_url", "use_previous_parameters"},
			},
		},
	})
}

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
	cleanup := newROSChangeSetStackCleanup(resourceId)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: func(state *terraform.State) error {
			return cleanup.checkDestroy(state)
		},
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"change_set_name": name,
					"stack_name":      name + "-stack",
					"change_set_type": "CREATE",
					"description":     "Test From Terraform",
					"template_url":    "oss://${alicloud_oss_bucket.default.bucket}/${alicloud_oss_bucket_object.template.key}",
				}),
				Check: resource.ComposeTestCheckFunc(
					cleanup.capture(),
					testAccCheck(map[string]string{
						"change_set_name": name,
						"stack_name":      name + "-stack",
						"change_set_type": "CREATE",
						"description":     "Test From Terraform",
						"template_url":    acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notification_urls", "ram_role_name", "replacement_option", "stack_policy_body", "stack_policy_during_update_body", "stack_policy_during_update_url", "stack_policy_url", "template_url", "use_previous_parameters"},
			},
		},
	})
}

func checkRosChangeSetDestroy(state *terraform.State) error {
	return checkRosChangeSetDestroyWithClient(state, acctest.Provider.Meta().(*client.AliyunClient))
}

func checkRosChangeSetDestroyWithClient(state *terraform.State, aliClient *client.AliyunClient) error {
	rosServiceClient := ros.NewRosService(aliClient)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	for _, rs := range state.RootModule().Resources {
		if "alicloud_ros_change_set" != rs.Type {
			continue
		}
		changeSetId := rs.Primary.ID
		object, err := rosServiceClient.DescribeRosChangeSetWithContext(ctx, changeSetId)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return errs.WrapError(err)
		}
		if status, ok := object["Status"].(string); ok && status == "DELETE_COMPLETE" {
			continue
		}
		return fmt.Errorf("ROS ChangeSet %s was not destroyed (status: %v)", changeSetId, object["Status"])
	}
	return nil
}

func checkRosChangeSetParameters(resourceName string, expected map[string]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceName)
		}
		found := make(map[string]string)
		for attr, val := range rs.Primary.Attributes {
			parts := strings.Split(attr, ".")
			if len(parts) != 3 || parts[0] != "parameters" || parts[2] != "parameter_key" {
				continue
			}
			found[val] = rs.Primary.Attributes["parameters."+parts[1]+".parameter_value"]
		}
		for key, value := range expected {
			got, ok := found[key]
			if !ok || got != value {
				return fmt.Errorf("parameter %q = %q (present: %v), want %q; parameters in state: %v", key, got, ok, value, found)
			}
		}
		if len(found) != len(expected) {
			return fmt.Errorf("expected %d parameters, found %v", len(expected), found)
		}
		return nil
	}
}

var rosChangeSetStackDeleteWaitDelay = 2 * time.Second

// DeleteChangeSet is a soft delete and a CREATE change set leaves its implicit
// stack behind, so delete every stack resolved from the test's change sets and
// wait for DELETE_COMPLETE.
type rosChangeSetStackCleanup struct {
	resourceName string
	changeSetIds map[string]struct{}
	stackIds     map[string]struct{}
	client       *client.AliyunClient
}

func newROSChangeSetStackCleanup(resourceName string) *rosChangeSetStackCleanup {
	return &rosChangeSetStackCleanup{
		resourceName: resourceName,
		changeSetIds: map[string]struct{}{},
		stackIds:     map[string]struct{}{},
	}
}

func (c *rosChangeSetStackCleanup) capture() resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[c.resourceName]
		if !ok {
			return fmt.Errorf("resource %s not found in state", c.resourceName)
		}
		if rs.Primary.ID != "" {
			c.changeSetIds[rs.Primary.ID] = struct{}{}
		}
		if rs.Primary.Attributes["change_set_type"] == "CREATE" {
			if stackID := rs.Primary.Attributes["stack_id"]; stackID != "" {
				c.stackIds[stackID] = struct{}{}
			}
		}
		return nil
	}
}

func (c *rosChangeSetStackCleanup) checkDestroy(state *terraform.State) error {
	aliClient := c.client
	if aliClient == nil {
		aliClient = acctest.Provider.Meta().(*client.AliyunClient)
	}
	if err := checkRosChangeSetDestroyWithClient(state, aliClient); err != nil {
		return err
	}
	for _, rs := range state.RootModule().Resources {
		if rs.Type != "alicloud_ros_change_set" || rs.Primary.ID == "" {
			continue
		}
		c.changeSetIds[rs.Primary.ID] = struct{}{}
		if rs.Primary.Attributes["change_set_type"] == "CREATE" {
			if stackID := rs.Primary.Attributes["stack_id"]; stackID != "" {
				c.stackIds[stackID] = struct{}{}
			}
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	deadline, _ := ctx.Deadline()
	rosServiceClient := ros.NewRosService(aliClient)
	for changeSetId := range c.changeSetIds {
		object, err := rosServiceClient.DescribeRosChangeSetWithContext(ctx, changeSetId)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("describing change set %s during cleanup: %w", changeSetId, err)
		}
		if !strings.EqualFold(fmt.Sprint(object["ChangeSetType"]), "CREATE") {
			continue
		}
		if stackID := fmt.Sprint(object["StackId"]); stackID != "" && stackID != "<nil>" {
			c.stackIds[stackID] = struct{}{}
		}
	}
	stackIds := make([]string, 0, len(c.stackIds))
	for stackID := range c.stackIds {
		stackIds = append(stackIds, stackID)
	}
	sort.Strings(stackIds)
	for _, stackID := range stackIds {
		_, err := helper.RetryWithPolicy(ctx, time.Until(deadline), helper.DefaultWritePolicy().WithExtraCodes("ActionInProgress"), func() (map[string]interface{}, error) {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return aliClient.RpcPostWithContext(ctx, "ROS", "2019-09-10", "DeleteStack", nil, map[string]interface{}{
				"RegionId": aliClient.RegionId,
				"StackId":  stackID,
			})
		})
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"StackNotFound"}) || errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("deleting implicit stack %s of CREATE change set: %w", stackID, err)
		}
		stateConf := helper.BuildStateConf([]string{}, []string{"DELETE_COMPLETE"}, time.Until(deadline), rosChangeSetStackDeleteWaitDelay, func() (interface{}, string, error) {
			object, err := rosServiceClient.DescribeRosStackWithContext(ctx, stackID)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"StackNotFound"}) || errs.NotFoundError(err) {
					return nil, "DELETE_COMPLETE", nil
				}
				return nil, "", err
			}
			status, ok := object["Status"].(string)
			if !ok {
				return nil, "", fmt.Errorf("stack %s has no string status", stackID)
			}
			if status == "DELETE_FAILED" {
				return object, status, fmt.Errorf("stack %s deletion failed", stackID)
			}
			return object, status, nil
		})
		if _, err := stateConf.WaitForStateContext(ctx); err != nil {
			return fmt.Errorf("waiting for implicit stack %s deletion: %w", stackID, err)
		}
	}
	return nil
}

var AlicloudRosChangeSetMap = map[string]string{
	"status": acctest.CHECKSET,
}

func AlicloudRosChangeSetBasicDependence(name string) string {
	return ""
}

func AlicloudRosChangeSetUpdateDependence(name string) string {
	return fmt.Sprintf(`
resource "alicloud_oss_bucket" "default" {
  bucket = "%[1]s"
}

resource "alicloud_oss_bucket_object" "policy" {
  bucket  = alicloud_oss_bucket.default.bucket
  key     = "stack-policy.json"
  content = "%[2]s"
}

resource "alicloud_ros_stack" "default" {
  stack_name    = "%[1]s-stack"
  template_body = "%[3]s"
  parameters {
    parameter_key   = "VpcName"
    parameter_value = "tf-testacc-update"
  }
  parameters {
    parameter_key   = "VpcCidr"
    parameter_value = "172.16.0.0/12"
  }
  timeout_in_minutes = 10
  stack_policy_body  = "%[2]s"
}
`, name, rosChangeSetStackPolicyBody, rosChangeSetUpdateTemplateBody)
}

func AlicloudRosChangeSetTemplateUrlDependence(name string) string {
	return fmt.Sprintf(`
resource "alicloud_oss_bucket" "default" {
  bucket = "%[1]s"
}

resource "alicloud_oss_bucket_object" "template" {
  bucket  = alicloud_oss_bucket.default.bucket
  key     = "template.json"
  content = "%[2]s"
}
`, name, rosChangeSetMinimalTemplateBody)
}

func TestUnitAliCloudROSChangeSetStackCleanupResolvesCreateStack(t *testing.T) {
	for _, tc := range []struct {
		name            string
		resourceID      string
		changeSetType   string
		stackID         string
		wantDeleteStack bool
	}{
		{
			name:            "create resolves implicit stack without stack_id in state",
			resourceID:      "change-set-id",
			changeSetType:   "CREATE",
			stackID:         "stack-id",
			wantDeleteStack: true,
		},
		{
			name:            "update never deletes the borrowed stack",
			resourceID:      "update-change-set-id",
			changeSetType:   "UPDATE",
			stackID:         "borrowed-stack-id",
			wantDeleteStack: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			oldDelay := rosChangeSetStackDeleteWaitDelay
			rosChangeSetStackDeleteWaitDelay = 10 * time.Millisecond
			defer func() { rosChangeSetStackDeleteWaitDelay = oldDelay }()

			rawClient := &client.AliyunClient{RegionId: "cn-hangzhou"}
			var mu sync.Mutex
			deleteStacks := make([]string, 0)
			describeStackCalls := 0
			rpcPatches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, callCtx context.Context, _, _, action string, _, request map[string]interface{}) (map[string]interface{}, error) {
				switch action {
				case "GetChangeSet":
					return map[string]interface{}{
						"ChangeSetId":   tc.resourceID,
						"ChangeSetType": tc.changeSetType,
						"StackId":       tc.stackID,
						"Status":        "DELETE_COMPLETE",
					}, nil
				case "DeleteStack":
					mu.Lock()
					deleteStacks = append(deleteStacks, fmt.Sprint(request["StackId"]))
					mu.Unlock()
					return map[string]interface{}{"RequestId": "test-request-id"}, nil
				case "GetStack":
					mu.Lock()
					describeStackCalls++
					mu.Unlock()
					return map[string]interface{}{"StackId": fmt.Sprint(request["StackId"]), "Status": "DELETE_COMPLETE"}, nil
				default:
					return nil, fmt.Errorf("unexpected action %s", action)
				}
			})
			defer rpcPatches.Reset()

			state := &terraform.State{Modules: []*terraform.ModuleState{{
				Path: []string{"root"},
				Resources: map[string]*terraform.ResourceState{
					"alicloud_ros_change_set.default": {
						Type: "alicloud_ros_change_set",
						Primary: &terraform.InstanceState{
							ID:         tc.resourceID,
							Attributes: map[string]string{"change_set_type": tc.changeSetType},
						},
					},
				},
			}}}
			cleanup := newROSChangeSetStackCleanup("alicloud_ros_change_set.default")
			cleanup.client = rawClient

			if err := cleanup.checkDestroy(state); err != nil {
				t.Fatalf("checkDestroy() error = %v", err)
			}
			mu.Lock()
			deleted := append([]string(nil), deleteStacks...)
			polls := describeStackCalls
			mu.Unlock()
			if tc.wantDeleteStack {
				if !reflect.DeepEqual(deleted, []string{tc.stackID}) {
					t.Fatalf("deleted stacks = %v, want [%s]", deleted, tc.stackID)
				}
				if polls < 1 {
					t.Fatalf("GetStack polls = %d, want at least 1", polls)
				}
			} else {
				if len(deleted) != 0 {
					t.Fatalf("deleted stacks = %v, want none", deleted)
				}
				if polls != 0 {
					t.Fatalf("GetStack polls = %d, want 0", polls)
				}
			}
		})
	}
}
