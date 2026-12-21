package threatdetection_test

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tFacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudThreatDetectionPlaybooks_basic0(t *testing.T) {
	resourceId := "alicloud_threat_detection_playbook.default"
	dataId := "data.alicloud_threat_detection_playbooks.default"
	acctest.CheckoutSupportedRegions(t, true, playbookRegions)
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_test_threat_detection_playbooks_%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionPlaybookDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionPlaybooksIds(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(dataId, "ids.0", resourceId, "id"),
					resource.TestCheckResourceAttr(dataId, "names.#", "1"),
					resource.TestCheckResourceAttrPair(dataId, "names.0", resourceId, "playbook_name"),
					resource.TestCheckResourceAttr(dataId, "playbooks.#", "1"),
					resource.TestCheckResourceAttrPair(dataId, "playbooks.0.playbook_uuid", resourceId, "id"),
					resource.TestCheckResourceAttrPair(dataId, "playbooks.0.playbook_name", resourceId, "playbook_name"),
					resource.TestCheckResourceAttr(dataId, "playbooks.0.playbook_status", "0"),
					resource.TestCheckResourceAttr(dataId, "playbooks.0.playbook_input_configs.#", "1"),
					resource.TestCheckResourceAttr(dataId, "playbooks.0.playbook_input_configs.0.field_name", "appName"),
					resource.TestCheckResourceAttr(dataId, "playbooks.0.playbook_input_configs.0.field_type", "String"),
					resource.TestCheckResourceAttr(dataId, "playbooks.0.playbook_input_configs.0.default_value", "test"),
					resource.TestCheckResourceAttr(dataId, "playbooks.0.playbook_input_configs.0.field_class", "normal"),
					resource.TestCheckResourceAttr(dataId, "playbooks.0.playbook_input_configs.0.required", "false"),
					resource.TestCheckResourceAttr(dataId, "playbooks.0.playbook_input_configs.0.arrayed", "false"),
					resource.TestCheckResourceAttr(dataId, "playbooks.0.playbook_input_configs.0.field_check_regex", "^[a-zA-Z0-9_-]{2,128}$"),
					resource.TestCheckResourceAttr(dataId, "playbooks.0.playbook_input_configs.0.field_example", "test"),
					resource.TestCheckResourceAttr(dataId, "playbooks.0.playbook_input_configs.0.field_description", "application name"),
					resource.TestCheckResourceAttr(dataId, "playbooks.0.playbook_output_configs.#", "1"),
					resource.TestCheckResourceAttr(dataId, "playbooks.0.playbook_output_configs.0.field_name", "ip"),
					resource.TestCheckResourceAttr(dataId, "playbooks.0.playbook_output_configs.0.field_type", "String"),
					resource.TestCheckResourceAttr(dataId, "playbooks.0.playbook_output_configs.0.field_description", "Single IP"),
					resource.TestCheckResourceAttr(dataId, "playbooks.0.playbook_output_configs.0.default_value", "1.1.1.1"),
					resource.TestCheckResourceAttr(dataId, "playbooks.0.playbook_output_configs.0.field_example", "2.2.2.2"),
					resource.TestCheckResourceAttrWith(dataId, "total_count", func(v string) error {
						count, err := strconv.Atoi(v)
						if err != nil {
							return err
						}
						if count < 1 {
							return fmt.Errorf("total_count should be at least 1, got %s", v)
						}
						return nil
					}),
				),
			},
			{
				Config: testAccAliCloudThreatDetectionPlaybooksNameRegex(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "ids.#", "1"),
					resource.TestCheckResourceAttr(dataId, "names.#", "1"),
					resource.TestCheckResourceAttr(dataId, "names.0", name),
					resource.TestCheckResourceAttr(dataId, "playbooks.#", "1"),
					resource.TestCheckResourceAttrPair(dataId, "playbooks.0.playbook_uuid", resourceId, "id"),
				),
			},
			{
				Config: testAccAliCloudThreatDetectionPlaybooksNameRegexNoMatch(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "ids.#", "0"),
					resource.TestCheckResourceAttr(dataId, "names.#", "0"),
					resource.TestCheckResourceAttr(dataId, "playbooks.#", "0"),
					resource.TestCheckResourceAttrSet(dataId, "total_count"),
				),
			},
			{
				Config: testAccAliCloudThreatDetectionPlaybooksFilters(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(dataId, "ids.0", resourceId, "id"),
					resource.TestCheckResourceAttr(dataId, "playbooks.#", "1"),
					resource.TestCheckResourceAttr(dataId, "playbooks.0.playbook_param_type", "custom"),
				),
			},
			{
				Config: testAccAliCloudThreatDetectionPlaybooksExecutionWindow(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "ids.#", "0"),
					resource.TestCheckResourceAttr(dataId, "playbooks.#", "0"),
				),
			},
			{
				PreConfig: func() { time.Sleep(5 * time.Second) },
				Config:    testAccAliCloudThreatDetectionPlaybooksOrder(name, "asc", "ordering asc"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "ids.#", "2"),
					resource.TestCheckResourceAttr(dataId, "playbooks.#", "2"),
					testAccCheckThreatDetectionPlaybooksOrder(dataId, resourceId, "alicloud_threat_detection_playbook.other", "asc"),
				),
			},
			{
				PreConfig: func() { time.Sleep(5 * time.Second) },
				Config:    testAccAliCloudThreatDetectionPlaybooksOrder(name, "desc", "ordering desc"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "ids.#", "2"),
					resource.TestCheckResourceAttr(dataId, "playbooks.#", "2"),
					testAccCheckThreatDetectionPlaybooksOrder(dataId, resourceId, "alicloud_threat_detection_playbook.other", "desc"),
				),
			},
		},
	})
}

func testAccAliCloudThreatDetectionPlaybooksResource(name string) string {
	return testAccAliCloudThreatDetectionPlaybooksResourceWithOtherDescription(name, "other")
}

func testAccAliCloudThreatDetectionPlaybooksResourceWithOtherDescription(name, otherDescription string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_playbook" "default" {
  playbook_name        = var.name
  playbook_description = "data source fixture"
  playbook_param_type  = "custom"

  playbook_input_configs {
    field_name        = "appName"
    field_type        = "String"
    default_value     = "test"
    required          = false
    arrayed           = false
    field_path        = "xx.appName"
    field_check_regex = "^[a-zA-Z0-9_-]{2,128}$"
    field_example     = "test"
    field_class       = "normal"
    field_description = "application name"
  }

  playbook_output_configs {
    field_name        = "ip"
    field_type        = "String"
    field_description = "Single IP"
    default_value     = "1.1.1.1"
    field_example     = "2.2.2.2"
  }
}

resource "alicloud_threat_detection_playbook" "other" {
  playbook_name        = "${var.name}_other"
  playbook_description = %q
  playbook_param_type  = "custom"
}
`, name, otherDescription)
}

func testAccAliCloudThreatDetectionPlaybooksIds(name string) string {
	return testAccAliCloudThreatDetectionPlaybooksResource(name) + `
data "alicloud_threat_detection_playbooks" "default" {
  ids = [alicloud_threat_detection_playbook.default.id]
}
`
}

func testAccAliCloudThreatDetectionPlaybooksNameRegex(name string) string {
	return testAccAliCloudThreatDetectionPlaybooksResource(name) + fmt.Sprintf(`
data "alicloud_threat_detection_playbooks" "default" {
  name_regex = "^%s$"
}
`, name)
}

func testAccAliCloudThreatDetectionPlaybooksNameRegexNoMatch(name string) string {
	return testAccAliCloudThreatDetectionPlaybooksResource(name) + fmt.Sprintf(`
data "alicloud_threat_detection_playbooks" "default" {
  name_regex = "^tf_no_such_playbook_%s$"
}
`, name)
}

func testAccAliCloudThreatDetectionPlaybooksFilters(name string) string {
	return testAccAliCloudThreatDetectionPlaybooksResource(name) + `
data "alicloud_threat_detection_playbooks" "default" {
  ids           = [alicloud_threat_detection_playbook.default.id]
  status        = 0
  playbook_type = "user"
  param_types   = ["custom"]
  order         = "desc"
  order_field   = "UpdateTime"
}
`
}

func testAccAliCloudThreatDetectionPlaybooksExecutionWindow(name string) string {
	return testAccAliCloudThreatDetectionPlaybooksResource(name) + `
data "alicloud_threat_detection_playbooks" "default" {
  ids                  = [alicloud_threat_detection_playbook.default.id]
  execution_start_time = 1
  execution_end_time   = 1
}
`
}

func testAccAliCloudThreatDetectionPlaybooksOrder(name, order, otherDescription string) string {
	return testAccAliCloudThreatDetectionPlaybooksResourceWithOtherDescription(name, otherDescription) + fmt.Sprintf(`
data "alicloud_threat_detection_playbooks" "default" {
  name_regex  = "^%s"
  order       = %q
  order_field = "UpdateTime"

  depends_on = [
    alicloud_threat_detection_playbook.default,
    alicloud_threat_detection_playbook.other,
  ]
}
`, name, order)
}

func testAccCheckThreatDetectionPlaybooksOrder(dataId, defaultId, otherId, order string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		resources := s.RootModule().Resources
		data, ok := resources[dataId]
		if !ok || data.Primary == nil {
			return fmt.Errorf("data source %s was not found", dataId)
		}
		defaultResource, ok := resources[defaultId]
		if !ok || defaultResource.Primary == nil {
			return fmt.Errorf("resource %s was not found", defaultId)
		}
		otherResource, ok := resources[otherId]
		if !ok || otherResource.Primary == nil {
			return fmt.Errorf("resource %s was not found", otherId)
		}
		if order != "asc" && order != "desc" {
			return fmt.Errorf("unsupported test order %q", order)
		}

		firstUpdateTime, err := strconv.ParseInt(data.Primary.Attributes["playbooks.0.update_time"], 10, 64)
		if err != nil {
			return fmt.Errorf("parsing first list update_time: %w", err)
		}
		secondUpdateTime, err := strconv.ParseInt(data.Primary.Attributes["playbooks.1.update_time"], 10, 64)
		if err != nil {
			return fmt.Errorf("parsing second list update_time: %w", err)
		}
		if firstUpdateTime == secondUpdateTime {
			return fmt.Errorf("list update_time values must differ to verify ordering, both are %d; default=%s/Get=%s other=%s/Get=%s listUUIDs=%s,%s", firstUpdateTime, defaultResource.Primary.ID, defaultResource.Primary.Attributes["update_time"], otherResource.Primary.ID, otherResource.Primary.Attributes["update_time"], data.Primary.Attributes["playbooks.0.playbook_uuid"], data.Primary.Attributes["playbooks.1.playbook_uuid"])
		}
		if (order == "asc" && firstUpdateTime > secondUpdateTime) || (order == "desc" && firstUpdateTime < secondUpdateTime) {
			return fmt.Errorf("list update_time order %d, %d does not satisfy %s", firstUpdateTime, secondUpdateTime, order)
		}
		for i := 0; i < 2; i++ {
			id := data.Primary.Attributes[fmt.Sprintf("ids.%d", i)]
			if uuid := data.Primary.Attributes[fmt.Sprintf("playbooks.%d.playbook_uuid", i)]; id != uuid {
				return fmt.Errorf("ids.%d = %s does not match playbooks.%d.playbook_uuid = %s", i, id, i, uuid)
			}
		}

		remaining := map[string]struct{}{defaultResource.Primary.ID: {}, otherResource.Primary.ID: {}}
		for i := 0; i < 2; i++ {
			delete(remaining, data.Primary.Attributes[fmt.Sprintf("ids.%d", i)])
		}
		if len(remaining) != 0 {
			return fmt.Errorf("ordered results did not contain both fixture playbooks")
		}
		return nil
	}
}
