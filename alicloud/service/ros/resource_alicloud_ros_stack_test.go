package ros_test

import (
	"fmt"
	"log"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ros"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func init() {
	resource.AddTestSweepers(
		"alicloud_ros_stack",
		&resource.Sweeper{
			Name: "alicloud_ros_stack",
			F:    testSweepRosStack,
		})
}

func testSweepRosStack(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return errs.WrapErrorf(err, "Error getting Alicloud client.")
	}
	client := rawClient.(*client.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf-testacc",
		"tf-example",
		"tf_example",
		"terraform-example",
	}
	request := map[string]interface{}{
		"PageSize":   helper.PageSizeLarge,
		"PageNumber": 1,
		"RegionId":   region,
	}
	var response map[string]interface{}
	action := "ListStacks"
	for {
		response, err = client.RpcPost("ROS", "2019-09-10", action, nil, request, true)
		if err != nil {
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_ros_stack", action, errs.AlibabaCloudSdkGoERROR)
		}
		resp, err := jsonpath.Get("$.Stacks", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.Stacks", response)
		}
		sweeped := false
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			skip := true
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(item["StackName"].(string)), strings.ToLower(prefix)) && item["Status"].(string) != "DELETE_COMPLETE" {
					skip = false
				}
			}
			if skip {
				log.Printf("[INFO] Skipping Ros Stack: %s", item["StackName"].(string))
				continue
			}
			sweeped = true
			action = "DeleteStack"
			request := map[string]interface{}{
				"StackId":  item["StackId"],
				"RegionId": region,
			}
			_, err = client.RpcPost("ROS", "2019-09-10", action, nil, request, false)
			if err != nil {
				log.Printf("[ERROR] Failed to delete Ros Stack (%s): %s", item["StackName"].(string), err)
			}
			if sweeped {
				// Waiting 5 seconds to ensure Ros Stack have been deleted.
				time.Sleep(5 * time.Second)
			}
			log.Printf("[INFO] Delete Ros Stack success: %s ", item["StackName"].(string))
		}
		if len(result) < helper.PageSizeLarge {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}
	return nil
}

func TestAccAliCloudROSStack_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ros_stack.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRosStackMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ros.NewRosService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRosStack")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sAlicloudRosStack%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosStackBasicDependence)
	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: func(state *terraform.State) error {
			rosServiceClient := ros.NewRosService(acctest.Provider.Meta().(*client.AliyunClient))
			for _, rs := range state.RootModule().Resources {
				if "alicloud_ros_stack" != rs.Type {
					continue
				}
				stackId := rs.Primary.ID
				stack, err := rosServiceClient.DescribeRosStack(stackId)
				if err != nil {
					if errs.NotFoundError(err) {
						continue
					}
					return errs.WrapError(err)
				}
				// A stack is only gone once GetStack reports DELETE_COMPLETE
				// (or no longer exists); any other surviving status must
				// fail the destroy check instead of silently passing.
				if status, ok := stack["Status"]; !ok || status != "DELETE_COMPLETE" {
					return fmt.Errorf("stack %s still exists with status %v", stackId, status)
				}
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"create_option":           "KeepStackOnCreationComplete",
					"deletion_protection":     "Disabled",
					"disable_rollback":        "false",
					"retain_all_resources":    "true",
					"use_previous_parameters": "true",
					"stack_name":              name,
					"stack_policy_body":       `{\"Statement\": [{\"Action\": \"Update:Delete\", \"Resource\": \"*\", \"Effect\": \"Allow\", \"Principal\": \"*\"}]}`,
					"template_body":           `{\"ROSTemplateFormatVersion\":\"2015-09-01\", \"Parameters\": {\"VpcName\": {\"Type\": \"String\"},\"InstanceType\": {\"Type\": \"String\"}}}`,
					"tags": map[string]string{
						"Created": "TF",
						"For":     "ROS",
					},
					"notification_urls": []string{"http://tf-testacc.example.com/ros-event"},
					"retain_resources":  []string{},
					"parameters": []map[string]interface{}{
						{
							"parameter_key":   "VpcName",
							"parameter_value": "VpcName",
						},
						{
							"parameter_key":   "InstanceType",
							"parameter_value": "InstanceType",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"stack_name":        name,
						"stack_policy_body": acctest.CHECKSET,
						"tags.%":            "2",
						"tags.Created":      "TF",
						"tags.For":          "ROS",
						"parameters.#":      "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"create_option", "notification_urls", "ram_role_name", "replacement_option", "retain_all_resources", "retain_resources", "stack_policy_during_update_body", "stack_policy_body", "stack_policy_during_update_url", "stack_policy_url", "tags", "template_url", "use_previous_parameters"},
			},
			{
				// Plan-only step documenting the alternative template source and
				// the update-only policy/role options without applying them: the
				// URLs are not resolvable in the test account, and no RAM role is
				// provisioned for the test. template_url is mutually exclusive
				// with template_body, so it cannot be merged into the applied
				// steps above. A raw config is used on purpose: the shared config
				// builder accumulates attributes across steps, which would merge
				// template_url into the template_body of the applied steps and
				// be rejected at plan time as conflicting. The embedded HCL is
				// indented inside the raw string: a column-zero `}` line would
				// be mistaken for the end of the enclosing test function by the
				// coverage scanner.
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				Config: fmt.Sprintf(`
	resource "alicloud_ros_stack" "default" {
	  stack_name                      = "%s"
	  template_url                    = "https://tf-testacc-example.oss-cn-hangzhou.aliyuncs.com/ros/template.json"
	  stack_policy_url                = "https://tf-testacc-example.oss-cn-hangzhou.aliyuncs.com/ros/stack-policy.json"
	  stack_policy_during_update_body = "{\"Statement\": [{\"Action\": \"Update:Modify\", \"Resource\": \"*\", \"Effect\": \"Allow\", \"Principal\": \"*\"}]}"
	  stack_policy_during_update_url  = "https://tf-testacc-example.oss-cn-hangzhou.aliyuncs.com/ros/stack-policy-during-update.json"
	  replacement_option              = "Enabled"
	  ram_role_name                   = "tf-testacc-ros-stack-role"
	}
`, name),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disable_rollback":  "true",
					"stack_policy_body": `{\"Statement\": [{\"Action\": \"Update:*\", \"Resource\": \"*\", \"Effect\": \"Allow\", \"Principal\": \"*\"}]}`,
					"template_body":     `{\"ROSTemplateFormatVersion\":\"2015-09-01\", \"Description\" : \"模板描述信息，可用于说明模板的适用场景、架构说明等。\", \"Parameters\": {\"VpcName\": {\"Type\": \"String\"},\"InstanceType\": {\"Type\": \"String\"}}}`,
					"parameters": []map[string]interface{}{
						{
							"parameter_key":   "VpcName",
							"parameter_value": "tf-testacc",
						},
						{
							"parameter_key":   "InstanceType",
							"parameter_value": "ECS",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"stack_policy_body": acctest.CHECKSET,
						"parameters.#":      "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF_Update",
						"For":     "ROS Update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF_Update",
						"tags.For":     "ROS Update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stack_policy_body": `{\"Statement\": [{\"Action\": \"Update:Delete\", \"Resource\": \"*\", \"Effect\": \"Allow\", \"Principal\": \"*\"}]}`,
					"template_body":     `{\"ROSTemplateFormatVersion\":\"2015-09-01\", \"Parameters\": {\"VpcName\": {\"Type\": \"String\"},\"InstanceType\": {\"Type\": \"String\"}}}`,
					"parameters": []map[string]interface{}{
						{
							"parameter_key":   "VpcName",
							"parameter_value": "VpcName",
						},
						{
							"parameter_key":   "InstanceType",
							"parameter_value": "InstanceType",
						},
					},
					"timeout_in_minutes": "50",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"stack_policy_body":  acctest.CHECKSET,
						"timeout_in_minutes": "50",
						"parameters.#":       "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "ROS",
					},
					"timeout_in_minutes": "60",
					"stack_policy_body":  `{\"Statement\": [{\"Action\": \"Update:*\", \"Resource\": \"*\", \"Effect\": \"Allow\", \"Principal\": \"*\"}]}`,
					"template_body":      `{\"ROSTemplateFormatVersion\":\"2015-09-01\", \"Description\" : \"模板描述信息，可用于说明模板的适用场景、架构说明等。\", \"Parameters\": {\"VpcName\": {\"Type\": \"String\"},\"InstanceType\": {\"Type\": \"String\"}}}`,
					"parameters": []map[string]interface{}{
						{
							"parameter_key":   "VpcName",
							"parameter_value": "tf-testacc",
						},
						{
							"parameter_key":   "InstanceType",
							"parameter_value": "ECS",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":             "2",
						"tags.Created":       "TF",
						"tags.For":           "ROS",
						"timeout_in_minutes": "60",
						"stack_policy_body":  acctest.CHECKSET,
						"parameters.#":       "2",
					}),
				),
			},
		},
	})
}

var AlicloudRosStackMap = map[string]string{
	"deletion_protection": "Disabled",
	"status":              acctest.CHECKSET,
}

func TestAccAliCloudROSStack_templateId(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ros_stack.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRosStackMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ros.NewRosService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRosStack")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sAlicloudRosStackTpl%d", acctest.DefaultRegionToTest, rand)
	stackConfig := func(templateVersion string, templateBody string) string {
		// The embedded HCL is indented inside the raw string: a column-zero
		// `}` line would be mistaken for the end of the enclosing test
		// function by the coverage scanner.
		return fmt.Sprintf(`
	resource "alicloud_ros_template" "default" {
	  template_name = "%s-template"
	  template_body = "{\"ROSTemplateFormatVersion\": \"2015-09-01\"%s}"
	}

	resource "alicloud_ros_stack" "default" {
	  stack_name       = "%s"
	  template_id      = alicloud_ros_template.default.id
	  template_version = "%s"
	}
`, name, templateBody, name, templateVersion)
	}
	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: func(state *terraform.State) error {
			rosServiceClient := ros.NewRosService(acctest.Provider.Meta().(*client.AliyunClient))
			for _, rs := range state.RootModule().Resources {
				if "alicloud_ros_stack" != rs.Type {
					continue
				}
				stackId := rs.Primary.ID
				stack, err := rosServiceClient.DescribeRosStack(stackId)
				if err != nil {
					if errs.NotFoundError(err) {
						continue
					}
					return errs.WrapError(err)
				}
				// A stack is only gone once GetStack reports DELETE_COMPLETE
				// (or no longer exists); any other surviving status must
				// fail the destroy check instead of silently passing.
				if status, ok := stack["Status"]; !ok || status != "DELETE_COMPLETE" {
					return fmt.Errorf("stack %s still exists with status %v", stackId, status)
				}
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				// Deploy the explicit non-default version v1 while it is the
				// only version of the template.
				Config: stackConfig("v1", `, \"Description\": \"first version\"`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"stack_name":         name,
						"template_id":        acctest.CHECKSET,
						"template_version":   "v1",
						"timeout_in_minutes": "60",
					}),
				),
			},
			{
				// Updating the template body creates template version v2, but
				// the stack stays pinned to the explicit non-default version
				// v1: the remote check proves the deployed content and the
				// version actually in use instead of only the local state.
				Config: stackConfig("v1", `, \"Description\": \"second version\"`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"stack_name":       name,
						"template_id":      acctest.CHECKSET,
						"template_version": "v1",
					}),
					testAccCheckRosStackRemoteTemplate(resourceId, "first version", "second version", "v1"),
				),
			},
			{
				// Import backfills template_id from GetStack, so it is no
				// longer ignored and a distorted import fails the check; only
				// template_version stays ignored because Read keeps the
				// configured value instead of writing the remote version into
				// an unspecified field.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"template_version"},
			},
			{
				// Update the stack to the new template version and verify the
				// remote content and version move to v2.
				Config: stackConfig("v2", `, \"Description\": \"second version\"`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"stack_name":       name,
						"template_id":      acctest.CHECKSET,
						"template_version": "v2",
					}),
					testAccCheckRosStackRemoteTemplate(resourceId, "second version", "first version", "v2"),
				),
			},
			{
				// The three template sources are mutually exclusive and one
				// of them is required: combinations of two or more non-empty
				// sources are rejected at plan time by the raw-config
				// exclusivity check, while a missing source is rejected by
				// the provider before the request is sent, matching the
				// CreateStack/UpdateStack contract.
				Config: fmt.Sprintf(`
	resource "alicloud_ros_stack" "default" {
	  stack_name    = "%s"
	  template_body = "{\"ROSTemplateFormatVersion\": \"2015-09-01\"}"
	  template_id   = "tpl-conflict-test"
	}
`, name),
				ExpectError: regexp.MustCompile(`only one of template_body, template_url or template_id may be non-empty`),
			},
			{
				// Legacy configuration shape: template_version paired with an
				// inline template_body and no template_id keeps applying
				// instead of being rejected; the version is silently not sent
				// to the API and the stack switches to the inline body.
				Config: fmt.Sprintf(`
	resource "alicloud_ros_template" "default" {
	  template_name = "%s-template"
	  template_body = "{\"ROSTemplateFormatVersion\": \"2015-09-01\", \"Description\": \"second version\"}"
	}

	resource "alicloud_ros_stack" "default" {
	  stack_name       = "%s"
	  template_body    = "{\"ROSTemplateFormatVersion\": \"2015-09-01\", \"Description\": \"legacy inline body\"}"
	  template_version = "v1"
	}
`, name, name),
				// The shared check map accumulates across steps, so the
				// template_id/template_version entries asserted by the
				// template_id steps above must be dropped or overridden here
				// where the legacy configuration uses an inline body instead.
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"stack_name":       name,
						"template_id":      acctest.REMOVEKEY,
						"template_version": "v1",
					}),
					resource.TestCheckResourceAttr(resourceId, "template_id", ""),
					testAccCheckRosStackRemoteTemplate(resourceId, "legacy inline body", "second version", ""),
				),
			},
			{
				// A missing template source is fatal only at create time,
				// where CreateStack genuinely requires one: an update
				// without any source keeps the remote template, which the
				// legacy step above relies on and imported stacks with
				// non-template-only configurations depend on. The guard is
				// therefore exercised on a fresh resource while the
				// existing stack keeps its configuration unchanged.
				Config: fmt.Sprintf(`
	resource "alicloud_ros_template" "default" {
	  template_name = "%s-template"
	  template_body = "{\"ROSTemplateFormatVersion\": \"2015-09-01\", \"Description\": \"second version\"}"
	}

	resource "alicloud_ros_stack" "default" {
	  stack_name       = "%s"
	  template_body    = "{\"ROSTemplateFormatVersion\": \"2015-09-01\", \"Description\": \"legacy inline body\"}"
	  template_version = "v1"
	}

	resource "alicloud_ros_stack" "missing" {
	  stack_name = "%s-missing"
	}
`, name, name, name),
				ExpectError: regexp.MustCompile(`one of template_body, template_url or template_id must be set`),
			},
		},
	})
}

// testAccCheckRosStackRemoteTemplate verifies against the remote state what
// the stack actually deploys: the template content comes from GetTemplate
// queried by stack ID and the version from GetStack. An explicit non-default
// template_version is thereby proven on the remote side instead of only in
// the local Terraform state.
func testAccCheckRosStackRemoteTemplate(resourceId, contains, notContains, expectedVersion string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no stack ID is set")
		}
		rosServiceClient := ros.NewRosService(acctest.Provider.Meta().(*client.AliyunClient))
		template, err := rosServiceClient.DescribeRosTemplateByStackId(rs.Primary.ID)
		if err != nil {
			return errs.WrapError(err)
		}
		body, _ := template["TemplateBody"].(string)
		if contains != "" && !strings.Contains(body, contains) {
			return fmt.Errorf("remote template body of stack %s expected to contain %q, got: %s", rs.Primary.ID, contains, body)
		}
		if notContains != "" && strings.Contains(body, notContains) {
			return fmt.Errorf("remote template body of stack %s expected not to contain %q, got: %s", rs.Primary.ID, notContains, body)
		}
		if expectedVersion != "" {
			stack, err := rosServiceClient.DescribeRosStack(rs.Primary.ID)
			if err != nil {
				return errs.WrapError(err)
			}
			if version, _ := stack["TemplateVersion"].(string); version != expectedVersion {
				return fmt.Errorf("remote template version of stack %s expected %q, got: %q", rs.Primary.ID, expectedVersion, version)
			}
		}
		return nil
	}
}

func AlicloudRosStackBasicDependence(name string) string {
	return ""
}
