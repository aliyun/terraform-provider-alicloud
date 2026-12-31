package threatdetection_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudThreatDetectionCustomCheckItemsDataSource(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	rand := tfacctest.RandIntRange(1, 9999)
	name := fmt.Sprintf("tfacc%d", rand)
	// The second item shares the first name as a prefix so the fuzzy service filter returns both and the provider exact-name filter keeps one.
	secondName := fmt.Sprintf("tfacc%dsecond", rand)

	byNameId := "data.alicloud_threat_detection_custom_check_items.by_name"
	byIdsId := "data.alicloud_threat_detection_custom_check_items.by_ids"
	byTypesId := "data.alicloud_threat_detection_custom_check_items.by_types"
	byStatusesId := "data.alicloud_threat_detection_custom_check_items.by_statuses"
	noMatchId := "data.alicloud_threat_detection_custom_check_items.no_match"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		CheckDestroy:             testAccCheckCustomCheckItemDestroy,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccThreatDetectionCustomCheckItemsDataSource(name, secondName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(byNameId, "items.#", "1"),
					resource.TestCheckResourceAttr(byNameId, "ids.#", "1"),
					resource.TestCheckResourceAttr(byNameId, "total_count", "2"),
					resource.TestCheckResourceAttr(byNameId, "items.0.check_show_name", name),
					resource.TestCheckResourceAttr(byNameId, "items.0.vendor", "ALIYUN"),
					resource.TestCheckResourceAttr(byNameId, "items.0.instance_type", "ECS"),
					resource.TestCheckResourceAttr(byNameId, "items.0.instance_sub_type", "DISK"),
					resource.TestCheckResourceAttr(byNameId, "items.0.risk_level", "HIGH"),
					resource.TestCheckResourceAttr(byNameId, "items.0.status", "RELEASE"),
					resource.TestCheckResourceAttr(byNameId, "items.0.check_type", "CUSTOM"),
					resource.TestCheckResourceAttr(byNameId, "items.0.check_rule", customCheckItemTestRule),
					resource.TestCheckResourceAttr(byNameId, "items.0.remark", "tfaccdatasource"),
					resource.TestCheckResourceAttr(byNameId, "items.0.description_type", "text"),
					resource.TestCheckResourceAttr(byNameId, "items.0.description_value", "datasource description"),
					resource.TestCheckResourceAttr(byNameId, "items.0.assist_info_type", "text"),
					resource.TestCheckResourceAttr(byNameId, "items.0.assist_info_value", "datasource assist info"),
					resource.TestCheckResourceAttr(byNameId, "items.0.solution_type", "text"),
					resource.TestCheckResourceAttr(byNameId, "items.0.solution_value", "datasource solution"),
					resource.TestCheckResourceAttrPair(byNameId, "items.0.remark", "alicloud_threat_detection_custom_check_item.default", "remark"),
					resource.TestCheckResourceAttrPair(byNameId, "items.0.description_type", "alicloud_threat_detection_custom_check_item.default", "description.0.type"),
					resource.TestCheckResourceAttrPair(byNameId, "items.0.description_value", "alicloud_threat_detection_custom_check_item.default", "description.0.value"),
					resource.TestCheckResourceAttrPair(byNameId, "items.0.assist_info_type", "alicloud_threat_detection_custom_check_item.default", "assist_info.0.type"),
					resource.TestCheckResourceAttrPair(byNameId, "items.0.assist_info_value", "alicloud_threat_detection_custom_check_item.default", "assist_info.0.value"),
					resource.TestCheckResourceAttrPair(byNameId, "items.0.solution_type", "alicloud_threat_detection_custom_check_item.default", "solution.0.type"),
					resource.TestCheckResourceAttrPair(byNameId, "items.0.solution_value", "alicloud_threat_detection_custom_check_item.default", "solution.0.value"),
					resource.TestCheckResourceAttrPair(byNameId, "items.0.id", "alicloud_threat_detection_custom_check_item.default", "id"),
					resource.TestCheckResourceAttr(byIdsId, "items.#", "1"),
					resource.TestCheckResourceAttr(byIdsId, "ids.#", "1"),
					resource.TestCheckResourceAttr(byIdsId, "items.0.remark", "tfaccdatasource"),
					resource.TestCheckResourceAttrPair(byIdsId, "items.0.id", "alicloud_threat_detection_custom_check_item.default", "id"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_custom_check_items.by_ids_duplicate", "items.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_custom_check_items.by_ids_duplicate", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_custom_check_items.by_ids_no_match", "items.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_custom_check_items.by_ids_no_match", "ids.#", "0"),
					resource.TestCheckResourceAttr(byTypesId, "items.#", "1"),
					resource.TestCheckResourceAttr(byStatusesId, "items.#", "1"),
					resource.TestCheckResourceAttr(noMatchId, "items.#", "0"),
					resource.TestCheckResourceAttr(noMatchId, "ids.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_custom_check_items.by_status_edit", "items.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_custom_check_items.by_types_system", "items.#", "0"),
					testAccCheckCustomCheckItemsContains("data.alicloud_threat_detection_custom_check_items.all", "alicloud_threat_detection_custom_check_item.default"),
					testAccCheckCustomCheckItemsContains("data.alicloud_threat_detection_custom_check_items.all", "alicloud_threat_detection_custom_check_item.second"),
				),
			},
		},
	})
}

func testAccCheckCustomCheckItemsContains(dataSourceId, resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		dataSource, ok := s.RootModule().Resources[dataSourceId]
		if !ok {
			return fmt.Errorf("data source %s not found in state", dataSourceId)
		}
		resourceState, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		expectedId := resourceState.Primary.ID
		count := 0
		if raw, ok := dataSource.Primary.Attributes["items.#"]; ok && raw != "" {
			if _, err := fmt.Sscanf(raw, "%d", &count); err != nil {
				return fmt.Errorf("unexpected items count %q on %s", raw, dataSourceId)
			}
		}
		for index := 0; index < count; index++ {
			if dataSource.Primary.Attributes[fmt.Sprintf("items.%d.id", index)] == expectedId {
				return nil
			}
		}
		return fmt.Errorf("expected %s to contain custom check item %s among %d items", dataSourceId, expectedId, count)
	}
}

func testAccThreatDetectionCustomCheckItemsDataSource(name, secondName string) string {
	return testAccThreatDetectionCustomCheckItemDataSourceFixture(name) + fmt.Sprintf(`
resource "alicloud_threat_detection_custom_check_item" "second" {
  section_ids       = [740]
  vendor            = "ALIYUN"
  instance_type     = "ECS"
  instance_sub_type = "DISK"
  check_show_name   = %q
  risk_level        = "HIGH"
  status            = "RELEASE"
  check_rule        = %q
}
`, secondName, customCheckItemTestRule) + fmt.Sprintf(`
data "alicloud_threat_detection_custom_check_items" "by_name" {
  check_show_name = %q
  lang            = "zh"
  depends_on = [
    alicloud_threat_detection_custom_check_item.default,
    alicloud_threat_detection_custom_check_item.second,
  ]
}

data "alicloud_threat_detection_custom_check_items" "by_ids" {
  ids        = [alicloud_threat_detection_custom_check_item.default.id]
  depends_on = [alicloud_threat_detection_custom_check_item.default]
}

data "alicloud_threat_detection_custom_check_items" "by_ids_duplicate" {
  ids        = [alicloud_threat_detection_custom_check_item.default.id, alicloud_threat_detection_custom_check_item.default.id]
  depends_on = [alicloud_threat_detection_custom_check_item.default]
}

data "alicloud_threat_detection_custom_check_items" "by_ids_no_match" {
  ids        = ["1"]
  depends_on = [alicloud_threat_detection_custom_check_item.default]
}

data "alicloud_threat_detection_custom_check_items" "by_types" {
  check_show_name = %q
  check_types     = ["CUSTOM"]
  depends_on      = [alicloud_threat_detection_custom_check_item.default]
}

data "alicloud_threat_detection_custom_check_items" "by_statuses" {
  check_show_name = %q
  statuses        = ["RELEASE"]
  depends_on      = [alicloud_threat_detection_custom_check_item.default]
}

data "alicloud_threat_detection_custom_check_items" "by_status_edit" {
  check_show_name = %q
  statuses        = ["EDIT"]
  depends_on      = [alicloud_threat_detection_custom_check_item.default]
}

data "alicloud_threat_detection_custom_check_items" "by_types_system" {
  check_show_name = %q
  check_types     = ["SYSTEM"]
  depends_on      = [alicloud_threat_detection_custom_check_item.default]
}

data "alicloud_threat_detection_custom_check_items" "no_match" {
  check_show_name = "%s-nomatch"
  depends_on      = [alicloud_threat_detection_custom_check_item.default]
}

data "alicloud_threat_detection_custom_check_items" "all" {
  depends_on = [
    alicloud_threat_detection_custom_check_item.default,
    alicloud_threat_detection_custom_check_item.second,
  ]
}
`, name, name, name, name, name, name)
}

func testAccThreatDetectionCustomCheckItemDataSourceFixture(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_custom_check_item" "default" {
  section_ids       = [740]
  vendor            = "ALIYUN"
  instance_type     = "ECS"
  instance_sub_type = "DISK"
  check_show_name   = %q
  risk_level        = "HIGH"
  status            = "RELEASE"
  remark            = "tfaccdatasource"
  check_rule        = %q
  description {
    type  = "text"
    value = "datasource description"
  }
  assist_info {
    type  = "text"
    value = "datasource assist info"
  }
  solution {
    type  = "text"
    value = "datasource solution"
  }
}
`, name, customCheckItemTestRule)
}
