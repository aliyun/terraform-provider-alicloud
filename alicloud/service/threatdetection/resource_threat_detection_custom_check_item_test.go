package threatdetection_test

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/threatdetection"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const customCheckItemTestRuleIndented = `{
  "AssociatedData": {
    "ToDataList": [
      {
        "DataName": "ACS_ECS_Instance",
        "PropertyPath": "InstanceId",
        "FromPropertyPath": "InstanceId"
      }
    ]
  },
  "MatchProperty": {
    "Operator": "AND",
    "MatchProperties": [
      {
        "DataName": "ACS_ECS_Disk",
        "PropertyPath": "InstanceId",
        "MatchOperator": "EQ",
        "MatchPropertyValue": "testId"
      },
      {
        "DataName": "ACS_ECS_Instance",
        "PropertyPath": "InstanceId",
        "MatchOperator": "EQ",
        "MatchPropertyValue": "testInstanceId"
      }
    ]
  }
}`

const customCheckItemTestRule = `{"AssociatedData":{"ToDataList":[{"DataName":"ACS_ECS_Instance","PropertyPath":"InstanceId","FromPropertyPath":"InstanceId"}]},"MatchProperty":{"Operator":"AND","MatchProperties":[{"DataName":"ACS_ECS_Disk","PropertyPath":"InstanceId","MatchOperator":"EQ","MatchPropertyValue":"testId"},{"DataName":"ACS_ECS_Instance","PropertyPath":"InstanceId","MatchOperator":"EQ","MatchPropertyValue":"testInstanceId"}]}}`

const customCheckItemTestRuleAwsInstance = `{"MatchProperty":{"Operator":"AND","MatchProperties":[{"DataName":"AWS_EC2_Instance","PropertyPath":"InstanceId","MatchOperator":"EQ","MatchPropertyValue":"testAwsInstanceId"}]}}`

func TestAccAliCloudThreatDetectionCustomCheckItem_basic(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	resourceId := "alicloud_threat_detection_custom_check_item.default"
	rand := tfacctest.RandIntRange(1, 9999)
	name := fmt.Sprintf("tfacc%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		CheckDestroy:             testAccCheckCustomCheckItemDestroy,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccThreatDetectionCustomCheckItemBasic(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "check_show_name", name),
					resource.TestCheckResourceAttr(resourceId, "vendor", "ALIYUN"),
					resource.TestCheckResourceAttr(resourceId, "instance_type", "ECS"),
					resource.TestCheckResourceAttr(resourceId, "instance_sub_type", "DISK"),
					resource.TestCheckResourceAttr(resourceId, "risk_level", "HIGH"),
					resource.TestCheckResourceAttr(resourceId, "status", "RELEASE"),
					resource.TestCheckResourceAttr(resourceId, "section_ids.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "section_ids.0", "740"),
					resource.TestCheckResourceAttr(resourceId, "check_rule", customCheckItemTestRule),
					resource.TestCheckNoResourceAttr(resourceId, "remark"),
					resource.TestCheckResourceAttr(resourceId, "description.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "assist_info.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "solution.#", "0"),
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

func TestAccAliCloudThreatDetectionCustomCheckItem_complete(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	resourceId := "alicloud_threat_detection_custom_check_item.default"
	rand := tfacctest.RandIntRange(1, 9999)
	name := fmt.Sprintf("tfacc%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		CheckDestroy:             testAccCheckCustomCheckItemDestroy,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccThreatDetectionCustomCheckItemComplete(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "check_show_name", name),
					resource.TestCheckResourceAttr(resourceId, "vendor", "ALIYUN"),
					resource.TestCheckResourceAttr(resourceId, "instance_type", "ECS"),
					resource.TestCheckResourceAttr(resourceId, "instance_sub_type", "DISK"),
					resource.TestCheckResourceAttr(resourceId, "risk_level", "MEDIUM"),
					resource.TestCheckResourceAttr(resourceId, "status", "RELEASE"),
					resource.TestCheckResourceAttr(resourceId, "section_ids.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "section_ids.0", "740"),
					resource.TestCheckResourceAttr(resourceId, "section_ids.1", "739"),
					resource.TestCheckResourceAttr(resourceId, "remark", "tfacccomplete"),
					resource.TestCheckResourceAttr(resourceId, "check_rule", customCheckItemTestRule),
					resource.TestCheckResourceAttr(resourceId, "description.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "description.0.type", "text"),
					resource.TestCheckResourceAttr(resourceId, "description.0.value", "custom check item description"),
					resource.TestCheckResourceAttr(resourceId, "assist_info.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "assist_info.0.type", "text"),
					resource.TestCheckResourceAttr(resourceId, "assist_info.0.value", "custom check item assist info"),
					resource.TestCheckResourceAttr(resourceId, "solution.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "solution.0.type", "text"),
					resource.TestCheckResourceAttr(resourceId, "solution.0.value", "custom check item solution"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"section_ids"},
				ImportStateCheck:        testAccCheckCustomCheckItemImportedSectionIds(739, 740),
			},
		},
	})
}

func TestAccAliCloudThreatDetectionCustomCheckItem_update(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	resourceId := "alicloud_threat_detection_custom_check_item.default"
	rand := tfacctest.RandIntRange(1, 9999)
	name := fmt.Sprintf("tfacc%d", rand)
	var stableId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		CheckDestroy:             testAccCheckCustomCheckItemDestroy,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccThreatDetectionCustomCheckItemEditable(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "check_show_name", name),
					resource.TestCheckResourceAttr(resourceId, "vendor", "ALIYUN"),
					resource.TestCheckResourceAttr(resourceId, "instance_type", "ECS"),
					resource.TestCheckResourceAttr(resourceId, "instance_sub_type", "DISK"),
					resource.TestCheckResourceAttr(resourceId, "risk_level", "HIGH"),
					resource.TestCheckResourceAttr(resourceId, "status", "EDIT"),
					resource.TestCheckResourceAttr(resourceId, "section_ids.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "remark", "tfaccupdate"),
					resource.TestCheckResourceAttr(resourceId, "description.#", "1"),
					testAccCheckCustomCheckItemCaptureID(&stableId),
					testAccCheckCustomCheckItemRemoteScope(resourceId, "ALIYUN", "ECS", "DISK"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccThreatDetectionCustomCheckItemEditableUpdated(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					testAccCheckCustomCheckItemIDStable(&stableId),
					resource.TestCheckResourceAttr(resourceId, "check_show_name", name+"-update"),
					resource.TestCheckResourceAttr(resourceId, "vendor", "AWS"),
					resource.TestCheckResourceAttr(resourceId, "instance_type", "EC2"),
					resource.TestCheckResourceAttr(resourceId, "instance_sub_type", "Instance"),
					resource.TestCheckResourceAttr(resourceId, "risk_level", "LOW"),
					resource.TestCheckResourceAttr(resourceId, "status", "RELEASE"),
					resource.TestCheckResourceAttr(resourceId, "section_ids.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "section_ids.1", "739"),
					resource.TestCheckResourceAttr(resourceId, "remark", "tfaccupdate2"),
					resource.TestCheckResourceAttr(resourceId, "description.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "description.0.value", "updated description"),
					resource.TestCheckResourceAttr(resourceId, "assist_info.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "solution.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "solution.0.value", "updated solution"),
					resource.TestCheckResourceAttr(resourceId, "check_rule", customCheckItemTestRuleAwsInstance),
					testAccCheckCustomCheckItemRemoteScope(resourceId, "AWS", "EC2", "Instance"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"section_ids"},
				ImportStateCheck:        testAccCheckCustomCheckItemImportedSectionIds(739, 740),
			},
			{
				Config:      testAccThreatDetectionCustomCheckItemEditableReleasedModified(name),
				ExpectError: regexp.MustCompile(`released custom check item`),
			},
			{
				Config: testAccThreatDetectionCustomCheckItemEditableUpdatedTimeouts(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					testAccCheckCustomCheckItemIDStable(&stableId),
					resource.TestCheckResourceAttr(resourceId, "vendor", "AWS"),
					resource.TestCheckResourceAttr(resourceId, "instance_type", "EC2"),
					resource.TestCheckResourceAttr(resourceId, "instance_sub_type", "Instance"),
					resource.TestCheckResourceAttr(resourceId, "remark", "tfaccupdate2"),
					resource.TestCheckResourceAttr(resourceId, "status", "RELEASE"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"section_ids", "timeouts"},
				ImportStateCheck:        testAccCheckCustomCheckItemImportedSectionIds(739, 740),
			},
			{
				Config: testAccThreatDetectionCustomCheckItemEditableCleared(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					testAccCheckCustomCheckItemIDStable(&stableId),
					resource.TestCheckResourceAttr(resourceId, "check_show_name", name+"-update"),
					resource.TestCheckResourceAttr(resourceId, "vendor", "ALIYUN"),
					resource.TestCheckResourceAttr(resourceId, "instance_type", "ECS"),
					resource.TestCheckResourceAttr(resourceId, "instance_sub_type", "DISK"),
					resource.TestCheckNoResourceAttr(resourceId, "remark"),
					resource.TestCheckResourceAttr(resourceId, "description.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "assist_info.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "solution.#", "0"),
					testAccCheckCustomCheckItemRemoteScope(resourceId, "ALIYUN", "ECS", "DISK"),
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

func TestAccAliCloudThreatDetectionCustomCheckItem_jsonFormat(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	resourceId := "alicloud_threat_detection_custom_check_item.default"
	rand := tfacctest.RandIntRange(1, 9999)
	name := fmt.Sprintf("tfaccfmt%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		CheckDestroy:             testAccCheckCustomCheckItemDestroy,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccThreatDetectionCustomCheckItemIndentedRule(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "check_show_name", name),
					testAccCheckCustomCheckItemJSONAttr(resourceId, "check_rule", customCheckItemTestRuleIndented),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"check_rule"},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 {
						return fmt.Errorf("expected 1 imported state, got %d", len(states))
					}
					attributes := states[0].Attributes
					if attributes["check_show_name"] != name {
						return fmt.Errorf("imported check_show_name = %q, want %q", attributes["check_show_name"], name)
					}
					if attributes["section_ids.#"] != "1" || attributes["section_ids.0"] != "740" {
						return fmt.Errorf("imported section_ids = [%s]:%q, want exact [740]", attributes["section_ids.#"], attributes["section_ids.0"])
					}
					if err := customCheckItemJSONsEqual(attributes["check_rule"], customCheckItemTestRuleIndented); err != nil {
						return fmt.Errorf("imported check_rule: %w", err)
					}
					return nil
				},
			},
		},
	})
}

func testAccCheckCustomCheckItemJSONAttr(resourceId, attributeName, expected string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		resourceState, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		actual, ok := resourceState.Primary.Attributes[attributeName]
		if !ok {
			return fmt.Errorf("attribute %s of %s is absent from state", attributeName, resourceId)
		}
		if err := customCheckItemJSONsEqual(actual, expected); err != nil {
			return fmt.Errorf("attribute %s of %s: %w", attributeName, resourceId, err)
		}
		return nil
	}
}

func customCheckItemJSONsEqual(actual, expected string) error {
	var actualValue, expectedValue interface{}
	if err := json.Unmarshal([]byte(actual), &actualValue); err != nil {
		return fmt.Errorf("actual value is not valid JSON: %s", err)
	}
	if err := json.Unmarshal([]byte(expected), &expectedValue); err != nil {
		return fmt.Errorf("expected value is not valid JSON: %s", err)
	}
	if !reflect.DeepEqual(actualValue, expectedValue) {
		return fmt.Errorf("JSON values are not semantically equal: got %q", actual)
	}
	return nil
}

func testAccCheckCustomCheckItemCaptureID(target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		resourceState, ok := s.RootModule().Resources["alicloud_threat_detection_custom_check_item.default"]
		if !ok {
			return fmt.Errorf("resource alicloud_threat_detection_custom_check_item.default not found in state")
		}
		if resourceState.Primary.ID == "" {
			return fmt.Errorf("resource alicloud_threat_detection_custom_check_item.default has an empty ID")
		}
		*target = resourceState.Primary.ID
		return nil
	}
}

func testAccCheckCustomCheckItemIDStable(expected *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		resourceState, ok := s.RootModule().Resources["alicloud_threat_detection_custom_check_item.default"]
		if !ok {
			return fmt.Errorf("resource alicloud_threat_detection_custom_check_item.default not found in state")
		}
		if *expected == "" {
			return fmt.Errorf("no earlier custom check item ID was captured")
		}
		if resourceState.Primary.ID != *expected {
			return fmt.Errorf("custom check item ID changed from %s to %s; update must not replace the item", *expected, resourceState.Primary.ID)
		}
		return nil
	}
}

func testAccCheckCustomCheckItemRemoteScope(resourceId, vendor, instanceType, instanceSubType string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		resourceState, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		service := threatdetection.NewService(client)
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		object, err := service.DescribeCustomCheckItem(ctx, resourceState.Primary.ID)
		if err != nil {
			return err
		}
		if object == nil {
			return fmt.Errorf("custom check item %s was not found during the remote scope check", resourceState.Primary.ID)
		}
		expected := map[string]string{
			"Vendor":          vendor,
			"InstanceType":    instanceType,
			"InstanceSubType": instanceSubType,
		}
		for key, want := range expected {
			got, _ := object[key].(string)
			if got != want {
				return fmt.Errorf("remote %s of custom check item %s = %q, want %q", key, resourceState.Primary.ID, got, want)
			}
		}
		return nil
	}
}

func testAccCheckCustomCheckItemImportedSectionIds(expected ...int64) resource.ImportStateCheckFunc {
	return func(states []*terraform.InstanceState) error {
		if len(states) != 1 {
			return fmt.Errorf("expected 1 imported state, got %d", len(states))
		}
		attributes := states[0].Attributes
		wantCount := fmt.Sprintf("%d", len(expected))
		if attributes["section_ids.#"] != wantCount {
			return fmt.Errorf("imported section_ids.# = %q, want %s", attributes["section_ids.#"], wantCount)
		}
		seen := make(map[int64]struct{}, len(expected))
		for index, want := range expected {
			raw, ok := attributes[fmt.Sprintf("section_ids.%d", index)]
			if !ok {
				return fmt.Errorf("imported state is missing section_ids.%d", index)
			}
			if raw != fmt.Sprintf("%d", want) {
				return fmt.Errorf("imported section_ids.%d = %q, want %d", index, raw, want)
			}
			seen[want] = struct{}{}
		}
		if len(seen) != len(expected) {
			return fmt.Errorf("expected section IDs %v are not unique", expected)
		}
		return nil
	}
}

func testAccCheckCustomCheckItemDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	service := threatdetection.NewService(client)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_threat_detection_custom_check_item" {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		object, err := service.DescribeCustomCheckItem(ctx, rs.Primary.ID)
		cancel()
		if err != nil {
			return err
		}
		if object != nil {
			return fmt.Errorf("the custom check item %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

func testAccThreatDetectionCustomCheckItemBasic(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_custom_check_item" "default" {
  section_ids       = [740]
  vendor            = "ALIYUN"
  instance_type     = "ECS"
  instance_sub_type = "DISK"
  check_show_name   = %q
  risk_level        = "HIGH"
  status            = "RELEASE"
  check_rule        = %q
}
`, name, customCheckItemTestRule)
}

func testAccThreatDetectionCustomCheckItemComplete(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_custom_check_item" "default" {
  section_ids       = [740, 739]
  vendor            = "ALIYUN"
  instance_type     = "ECS"
  instance_sub_type = "DISK"
  check_show_name   = %q
  risk_level        = "MEDIUM"
  status            = "RELEASE"
  remark            = "tfacccomplete"
  check_rule        = %q
  description {
    type  = "text"
    value = "custom check item description"
  }
  assist_info {
    value = "custom check item assist info"
  }
  solution {
    type  = "text"
    value = "custom check item solution"
  }
}
`, name, customCheckItemTestRule)
}

func testAccThreatDetectionCustomCheckItemIndentedRule(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_custom_check_item" "default" {
  section_ids       = [740]
  vendor            = "ALIYUN"
  instance_type     = "ECS"
  instance_sub_type = "DISK"
  check_show_name   = %q
  risk_level        = "HIGH"
  status            = "EDIT"
  check_rule        = %q
}
`, name, customCheckItemTestRuleIndented)
}

func testAccThreatDetectionCustomCheckItemEditable(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_custom_check_item" "default" {
  section_ids       = [740]
  vendor            = "ALIYUN"
  instance_type     = "ECS"
  instance_sub_type = "DISK"
  check_show_name   = %q
  risk_level        = "HIGH"
  status            = "EDIT"
  remark            = "tfaccupdate"
  check_rule        = %q
  description {
    type  = "text"
    value = "initial description"
  }
}
`, name, customCheckItemTestRule)
}

func testAccThreatDetectionCustomCheckItemEditableUpdated(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_custom_check_item" "default" {
  section_ids       = [740, 739]
  vendor            = "AWS"
  instance_type     = "EC2"
  instance_sub_type = "Instance"
  check_show_name   = "%s-update"
  risk_level        = "LOW"
  status            = "RELEASE"
  remark            = "tfaccupdate2"
  check_rule        = %q
  description {
    type  = "text"
    value = "updated description"
  }
  assist_info {
    type  = "text"
    value = "updated assist info"
  }
  solution {
    type  = "text"
    value = "updated solution"
  }
}
`, name, customCheckItemTestRuleAwsInstance)
}

func testAccThreatDetectionCustomCheckItemEditableReleasedModified(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_custom_check_item" "default" {
  section_ids       = [740, 739]
  vendor            = "AWS"
  instance_type     = "EC2"
  instance_sub_type = "Instance"
  check_show_name   = "%s-update"
  risk_level        = "LOW"
  status            = "RELEASE"
  remark            = "tfaccupdate3"
  check_rule        = %q
  description {
    type  = "text"
    value = "updated description"
  }
  assist_info {
    type  = "text"
    value = "updated assist info"
  }
  solution {
    type  = "text"
    value = "updated solution"
  }
}
`, name, customCheckItemTestRuleAwsInstance)
}

func testAccThreatDetectionCustomCheckItemEditableUpdatedTimeouts(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_custom_check_item" "default" {
  section_ids       = [740, 739]
  vendor            = "AWS"
  instance_type     = "EC2"
  instance_sub_type = "Instance"
  check_show_name   = "%s-update"
  risk_level        = "LOW"
  status            = "RELEASE"
  remark            = "tfaccupdate2"
  check_rule        = %q
  description {
    type  = "text"
    value = "updated description"
  }
  assist_info {
    type  = "text"
    value = "updated assist info"
  }
  solution {
    type  = "text"
    value = "updated solution"
  }
  timeouts {
    update = "10m"
  }
}
`, name, customCheckItemTestRuleAwsInstance)
}

func testAccThreatDetectionCustomCheckItemEditableCleared(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_custom_check_item" "default" {
  section_ids       = [740]
  vendor            = "ALIYUN"
  instance_type     = "ECS"
  instance_sub_type = "DISK"
  check_show_name   = "%s-update"
  risk_level        = "LOW"
  status            = "EDIT"
  check_rule        = %q
}
`, name, customCheckItemTestRule)
}
