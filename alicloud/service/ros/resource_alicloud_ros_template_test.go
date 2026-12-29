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
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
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
		"alicloud_ros_template",
		&resource.Sweeper{
			Name: "alicloud_ros_template",
			F:    testSweepRosTemplate,
		})
}

func testSweepRosTemplate(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return errs.WrapErrorf(err, "Error getting Alicloud client.")
	}
	client := rawClient.(*tfclient.AliyunClient)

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
	}
	var response map[string]interface{}
	action := "ListTemplates"
	for {
		response, err = client.RpcPost("ROS", "2019-09-10", action, nil, request, true)
		if err != nil {
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_ros_template", action, errs.AlibabaCloudSdkGoERROR)
		}
		resp, err := jsonpath.Get("$.Templates", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.Templates", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			skip := true
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(item["TemplateName"].(string)), strings.ToLower(prefix)) {
					skip = false
				}
			}
			if skip {
				log.Printf("[INFO] Skipping Ros Template: %s", item["TemplateName"].(string))
				continue
			}
			action = "DeleteTemplate"
			request := map[string]interface{}{
				"TemplateId": item["TemplateId"],
			}
			_, err = client.RpcPost("ROS", "2019-09-10", action, nil, request, false)
			if err != nil {
				log.Printf("[ERROR] Failed to delete Ros Template (%s): %s", item["TemplateName"].(string), err)
			}
			// Waiting 5 seconds to ensure Ros Template have been deleted.
			time.Sleep(5 * time.Second)

			log.Printf("[INFO] Delete Ros Template success: %s ", item["TemplateName"].(string))
		}
		if len(result) < helper.PageSizeLarge {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}
	return nil
}

func TestAccAliCloudROSTemplate_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ros_template.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRosTemplateMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ros.NewRosService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeRosTemplate")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sAlicloudRosTemplate%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosTemplateBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"template_name": name,
					"template_body": `{\"ROSTemplateFormatVersion\":\"2015-09-01\", \"Parameters\": {\"VpcName\": {\"Type\": \"String\"},\"InstanceType\": {\"Type\": \"String\"}}}`,
					"tags": map[string]string{
						"Created": "TF",
						"For":     "ROS",
					},
					"description": "test for ros template",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"template_name": name,
						"template_body": acctest.CHECKSET,
						"tags.%":        "2",
						"tags.Created":  "TF",
						"tags.For":      "ROS",
						"description":   "test for ros template",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"template_url", "template_body"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_body": `{\"ROSTemplateFormatVersion\":\"2015-09-01\"}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"template_body": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"template_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "test for ros template update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "test for ros template update",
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
					"template_name": name,
					"template_body": `{\"ROSTemplateFormatVersion\":\"2015-09-01\", \"Parameters\": {\"VpcName\": {\"Type\": \"String\"},\"InstanceType\": {\"Type\": \"String\"}}}`,
					"tags": map[string]string{
						"Created": "TF",
						"For":     "ROS",
					},
					"description": "test for ros template"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"template_name": name,
						"template_body": acctest.CHECKSET,
						"tags.%":        "2",
						"tags.Created":  "TF",
						"tags.For":      "ROS",
						"description":   "test for ros template"}),
				),
			},
			{
				// ROS fetches TemplateURL server-side at apply time and rejects
				// requests that set both TemplateBody and TemplateURL, so the
				// template_url attribute is covered by a plan-only step that
				// renders it into the config without ever applying it.
				Config: testAccConfig(map[string]interface{}{
					"template_url": "https://tf-acc-ros-template.example.com/template.json",
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccAliCloudROSTemplate_complete_rotate_strategy(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ros_template.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRosTemplateMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ros.NewRosService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeRosTemplate")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sAlicloudRosTemplateRotate%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosTemplateBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"template_name":   name,
					"template_body":   `{\"ROSTemplateFormatVersion\":\"2015-09-01\", \"Parameters\": {\"VpcName\": {\"Type\": \"String\"}}}`,
					"description":     "test for ros template",
					"rotate_strategy": "DeleteOldestNonSharedVersionWhenLimitExceeded",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"template_name":   name,
						"template_body":   acctest.CHECKSET,
						"description":     "test for ros template",
						"rotate_strategy": "DeleteOldestNonSharedVersionWhenLimitExceeded",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"template_url", "template_body", "rotate_strategy"},
			},
			{
				// template_body is the only server-visible change in this step,
				// so the UpdateTemplate request relies on the configured
				// rotate_strategy being re-sent even though its value is
				// unchanged.
				Config: testAccConfig(map[string]interface{}{
					"template_body": `{\"ROSTemplateFormatVersion\":\"2015-09-01\", \"Parameters\": {\"VpcName\": {\"Type\": \"String\"},\"InstanceType\": {\"Type\": \"String\"}}}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"template_body":   acctest.CHECKSET,
						"rotate_strategy": "DeleteOldestNonSharedVersionWhenLimitExceeded",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"template_url", "template_body", "rotate_strategy"},
			},
			{
				// rotate_strategy is a request-only parameter, so switching its
				// value sends the new strategy through UpdateTemplate without
				// TemplateBody; the template version stays unchanged.
				Config: testAccConfig(map[string]interface{}{
					"rotate_strategy": "None",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rotate_strategy": "None",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"template_url", "template_body", "rotate_strategy"},
			},
			{
				// Removing the attribute sends RotateStrategy=None through
				// UpdateTemplate and must not break the apply.
				Config: testAccConfig(map[string]interface{}{
					"rotate_strategy": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rotate_strategy": acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"template_url", "template_body", "rotate_strategy"},
			},
		},
	})
}

func TestAccAliCloudROSTemplate_complete_rotate_strategy_version_limit(t *testing.T) {
	var v map[string]interface{}
	var versionQuota int
	var versionCount int
	resourceId := "alicloud_ros_template.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRosTemplateMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ros.NewRosService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeRosTemplate")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sAlicloudRosTemplateLimit%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosTemplateBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"template_name":   name,
					"template_body":   `{\"ROSTemplateFormatVersion\":\"2015-09-01\"}`,
					"description":     "test for ros template",
					"rotate_strategy": "DeleteOldestNonSharedVersionWhenLimitExceeded",
				}),
				// The pump helper below intentionally mutates the template body
				// server-side while filling the version quota, so the post-apply
				// refresh plan is expected to keep reporting that drift until a
				// later step converges it.
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"template_name":   name,
						"template_body":   acctest.CHECKSET,
						"description":     "test for ros template",
						"rotate_strategy": "DeleteOldestNonSharedVersionWhenLimitExceeded",
					}),
					testAccCheckRosTemplatePumpVersions(resourceId, &versionQuota),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"template_url", "template_body", "rotate_strategy"},
			},
			{
				// Without rotate_strategy the server keeps the default None
				// strategy, so updating the template at the version quota
				// fails with the same RequestLimitExceeded error customers hit
				// before this parameter was supported.
				Config: testAccConfig(map[string]interface{}{
					"template_body":   `{\"ROSTemplateFormatVersion\":\"2015-09-01\", \"Parameters\": {\"VpcName\": {\"Type\": \"String\"}}}`,
					"rotate_strategy": acctest.REMOVEKEY,
				}),
				ExpectError: regexp.MustCompile("RequestLimitExceeded"),
			},
			{
				// rotate_strategy is unchanged in this step, so the rotation
				// that lets the update succeed at the quota depends on the
				// provider re-sending the configured value in every
				// UpdateTemplate request.
				Config: testAccConfig(map[string]interface{}{
					"template_body":   `{\"ROSTemplateFormatVersion\":\"2015-09-01\", \"Parameters\": {\"VpcName\": {\"Type\": \"String\"},\"InstanceType\": {\"Type\": \"String\"}}}`,
					"rotate_strategy": "DeleteOldestNonSharedVersionWhenLimitExceeded",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"template_body":   acctest.CHECKSET,
						"rotate_strategy": "DeleteOldestNonSharedVersionWhenLimitExceeded",
					}),
					testAccCheckRosTemplateVersionCount(resourceId, &versionQuota),
					testAccCheckRosTemplateRecordVersionCount(resourceId, &versionCount),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"template_url", "template_body", "rotate_strategy"},
			},
			{
				// A description-only edit sends no template content through
				// UpdateTemplate, so it must not create — or, with rotation
				// enabled at the quota, rotate away — a template version.
				Config: testAccConfig(map[string]interface{}{
					"description": "test for ros template metadata only",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":     "test for ros template metadata only",
						"rotate_strategy": "DeleteOldestNonSharedVersionWhenLimitExceeded",
					}),
					testAccCheckRosTemplateVersionUnchanged(resourceId, &versionCount),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"template_url", "template_body", "rotate_strategy"},
			},
		},
	})
}

func TestAccAliCloudROSTemplate_complete_resource_group_and_validation(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ros_template.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRosTemplateMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ros.NewRosService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeRosTemplate")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sAlicloudRosTemplateGovernance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRosTemplateGovernanceDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"template_name":      name,
					"template_body":      `{\"ROSTemplateFormatVersion\":\"2015-09-01\",\"Parameters\":{\"VpcName\":{\"Type\":\"String\"}}}`,
					"description":        "test for ros template governance",
					"resource_group_id":  "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"validation_options": []string{"BasicValidation"},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "ROS",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"template_name":        name,
						"template_body":        acctest.CHECKSET,
						"description":          "test for ros template governance",
						"validation_options.#": "1",
						"validation_options.0": "BasicValidation",
						"tags.%":               "2",
						"tags.Created":         "TF",
						"tags.For":             "ROS",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "data.alicloud_resource_manager_resource_groups.default", "ids.0"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"template_url", "template_body", "validation_options"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_body":     `{\"ROSTemplateFormatVersion\":\"2015-09-01\",\"Parameters\":{\"VpcName\":{\"Type\":\"String\"},\"InstanceType\":{\"Type\":\"String\"}}}`,
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"template_body":        acctest.CHECKSET,
						"validation_options.#": "1",
						"validation_options.0": "BasicValidation",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "data.alicloud_resource_manager_resource_groups.default", "ids.1"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"template_url", "template_body", "validation_options"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": acctest.REMOVEKEY,
				}),
				Check: resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "data.alicloud_resource_manager_resource_groups.default", "ids.1"),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"template_url", "template_body", "validation_options"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "test for ros template governance without resource group",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "test for ros template governance without resource group",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "data.alicloud_resource_manager_resource_groups.default", "ids.1"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"template_url", "template_body", "validation_options"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "data.alicloud_resource_manager_resource_groups.default", "ids.0"),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"template_url", "template_body", "validation_options"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"validation_options": acctest.REMOVEKEY,
				}),
				Check: testAccCheck(map[string]string{
					"validation_options.#": "0",
					"validation_options.0": acctest.REMOVEKEY,
				}),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"template_url", "template_body", "validation_options"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"validation_options": []string{"BasicValidation"},
					"description":        "test for ros template governance update",
				}),
				Check: testAccCheck(map[string]string{
					"validation_options.#": "1",
					"validation_options.0": "BasicValidation",
					"description":          "test for ros template governance update",
				}),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"template_url", "template_body", "validation_options"},
			},
		},
	})
}

func AlicloudRosTemplateGovernanceDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}
`, name)
}

// testAccCheckRosTemplatePumpVersions pumps unique template bodies through
// UpdateTemplate until the template reaches its version quota, which surfaces
// as the same RequestLimitExceeded error customers hit on real templates, and
// records the observed quota for the later rotation check.
func testAccCheckRosTemplatePumpVersions(resourceId string, quota *int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		templateId := rs.Primary.ID
		reachedQuota := false
		// The create step already produced the first version, so the bound
		// only guards against a much larger quota than expected.
		for i := 0; i < 150 && !reachedQuota; i++ {
			request := map[string]interface{}{
				"TemplateId": templateId,
				// a unique body per call guarantees a new version each time
				"TemplateBody": fmt.Sprintf(`{"ROSTemplateFormatVersion":"2015-09-01","Parameters":{"Pump%d":{"Type":"String"}}}`, i),
				// keep the description constant so later reads still match the
				// configuration of this test
				"Description": "test for ros template",
			}
			for attempt := 0; attempt < 6; attempt++ {
				_, err := client.RpcPost("ROS", "2019-09-10", "UpdateTemplate", nil, request, false)
				if err == nil {
					break
				}
				if errs.IsExpectedErrors(err, []string{"RequestLimitExceeded"}) {
					reachedQuota = true
					break
				}
				// The pump fires a burst of UpdateTemplate calls on a shared
				// account, so the server may apply user flow control before the
				// version quota is reached; wait out the flow-control window.
				if errs.IsExpectedErrors(err, []string{"Throttling"}) && attempt < 5 {
					time.Sleep(30 * time.Second)
					continue
				}
				// TemplateBeingProcessed is a documented transient error of
				// UpdateTemplate and helper.NeedRetry does not cover it, so it
				// is retried here alongside other server-side errors.
				if (helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"TemplateBeingProcessed"})) && attempt < 2 {
					time.Sleep(2 * time.Second)
					continue
				}
				return fmt.Errorf("pumping UpdateTemplate on template %s failed: %v", templateId, err)
			}
			if reachedQuota {
				break
			}
			time.Sleep(200 * time.Millisecond)
		}
		if !reachedQuota {
			return fmt.Errorf("template %s did not reach the version quota within 150 UpdateTemplate calls", templateId)
		}
		count, err := testAccCountRosTemplateVersions(client, templateId)
		if err != nil {
			return err
		}
		*quota = count
		log.Printf("[INFO] alicloud_ros_template %s reached the version quota of %d versions", templateId, count)
		return nil
	}
}

// testAccCountRosTemplateVersions counts all template versions by walking the
// ListTemplateVersions NextToken pagination.
func testAccCountRosTemplateVersions(client *tfclient.AliyunClient, templateId string) (int, error) {
	count := 0
	nextToken := ""
	for page := 0; page < 20; page++ {
		request := map[string]interface{}{
			"TemplateId": templateId,
			"MaxResults": helper.PageSizeLarge,
		}
		if nextToken != "" {
			request["NextToken"] = nextToken
		}
		response, err := client.RpcPost("ROS", "2019-09-10", "ListTemplateVersions", nil, request, true)
		if err != nil {
			return 0, fmt.Errorf("listing template versions of template %s failed: %v", templateId, err)
		}
		resp, err := jsonpath.Get("$.Versions", response)
		if err != nil {
			return 0, fmt.Errorf("getting attribute $.Versions from ListTemplateVersions response %v failed: %v", response, err)
		}
		result, _ := resp.([]interface{})
		count += len(result)
		token, _ := response["NextToken"].(string)
		if token == "" {
			break
		}
		nextToken = token
		if page == 19 {
			return 0, fmt.Errorf("listing template versions of template %s did not terminate within 20 pages", templateId)
		}
	}
	return count, nil
}

// testAccCheckRosTemplateVersionCount verifies the rotation deleted at least
// one old version: a successful update at the quota can only keep the count
// at or below the recorded quota.
func testAccCheckRosTemplateVersionCount(resourceId string, quota *int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		count, err := testAccCountRosTemplateVersions(client, rs.Primary.ID)
		if err != nil {
			return err
		}
		if count > *quota {
			return fmt.Errorf("alicloud_ros_template %s has %d template versions after the rotation update, expected at most the quota of %d", rs.Primary.ID, count, *quota)
		}
		log.Printf("[INFO] alicloud_ros_template %s holds %d template versions after the rotation update (quota %d)", rs.Primary.ID, count, *quota)
		return nil
	}
}

// testAccCheckRosTemplateRecordVersionCount records the current version count
// so a later step can assert that a metadata-only edit left it unchanged.
func testAccCheckRosTemplateRecordVersionCount(resourceId string, count *int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		recorded, err := testAccCountRosTemplateVersions(client, rs.Primary.ID)
		if err != nil {
			return err
		}
		*count = recorded
		log.Printf("[INFO] alicloud_ros_template %s recorded %d template versions", rs.Primary.ID, recorded)
		return nil
	}
}

// testAccCheckRosTemplateVersionUnchanged asserts a metadata-only edit did
// not create a template version: UpdateTemplate without TemplateBody or
// TemplateURL must keep the version count exactly where the previous check
// recorded it.
func testAccCheckRosTemplateVersionUnchanged(resourceId string, recorded *int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		count, err := testAccCountRosTemplateVersions(client, rs.Primary.ID)
		if err != nil {
			return err
		}
		if count != *recorded {
			return fmt.Errorf("alicloud_ros_template %s has %d template versions after the description-only edit, expected the recorded %d", rs.Primary.ID, count, *recorded)
		}
		log.Printf("[INFO] alicloud_ros_template %s kept %d template versions after the description-only edit", rs.Primary.ID, count)
		return nil
	}
}

var AlicloudRosTemplateMap = map[string]string{}

func AlicloudRosTemplateBasicDependence(name string) string {
	return ""
}
