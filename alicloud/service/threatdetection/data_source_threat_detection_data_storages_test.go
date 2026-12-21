package threatdetection_test

import (
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudThreatDetectionDataStorages_basic0(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}
	testAccDataStorageLockSingleton(t)
	dataSourceId := "data.alicloud_threat_detection_data_storages.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionDataStoragesConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(dataSourceId, "id"),
					resource.TestCheckResourceAttr(dataSourceId, "data_storages.#", "1"),
					resource.TestCheckResourceAttrSet(dataSourceId, "data_storages.0.data_storage_region_id"),
					resource.TestCheckResourceAttrSet(dataSourceId, "data_storages.0.log_project"),
					testAccCheckDataStoragesDeliverySettings(dataSourceId),
				),
			},
		},
	})
}

// testAccCheckDataStoragesDeliverySettings compares the multi-account delivery
// attributes of the data source with a direct GetDataStorage read. The
// attributes are null when the account does not return DeliverySettings.
func testAccCheckDataStoragesDeliverySettings(dataSourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		settings, err := testAccDataStorageReadSettings()
		if err != nil {
			return fmt.Errorf("reading the multi-account delivery settings: %s", err)
		}
		if !settings.Available || !settings.HasEnabled {
			return nil
		}
		rs, ok := s.RootModule().Resources[dataSourceId]
		if !ok {
			return fmt.Errorf("%s is missing from the state", dataSourceId)
		}
		if got := rs.Primary.Attributes["data_storages.0.multi_account_delivery_enabled"]; got != strconv.FormatBool(settings.Enabled) {
			return fmt.Errorf("%s data_storages.0.multi_account_delivery_enabled is %q, but GetDataStorage reports %t", dataSourceId, got, settings.Enabled)
		}
		if got := rs.Primary.Attributes["data_storages.0.configuration_version"]; got != strconv.FormatInt(settings.ConfigurationVersion, 10) {
			return fmt.Errorf("%s data_storages.0.configuration_version is %q, but GetDataStorage reports %d", dataSourceId, got, settings.ConfigurationVersion)
		}
		if got := rs.Primary.Attributes["data_storages.0.target_project"]; got != settings.TargetProject {
			return fmt.Errorf("%s data_storages.0.target_project is %q, but GetDataStorage reports %q", dataSourceId, got, settings.TargetProject)
		}
		return nil
	}
}

const testAccAliCloudThreatDetectionDataStoragesConfig = `
provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_threat_detection_data_storages" "default" {}
`
