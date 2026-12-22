package ram_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudRamMfaDevices_basic(t *testing.T) {
	name := fmt.Sprintf("tfacc-ds-mfa-%d", tfacctest.RandIntRange(10000, 99999))
	missingName := fmt.Sprintf("tfacc-ds-mfa-missing-%d", tfacctest.RandIntRange(10000, 99999))
	missingSerial := "acs:ram::0000000000000000:mfa/not-exist"

	deviceId := "alicloud_ram_mfa_device.default"
	dataSourceId := "data.alicloud_ram_mfa_devices.default"
	var createdSerials []string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRamMFADeviceDestroy(&createdSerials),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudRamMfaDevicesConfigByNameRegex(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "mfa_devices.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "mfa_devices.0.virtual_mfa_device_name", name),
					resource.TestCheckResourceAttrPair(dataSourceId, "mfa_devices.0.serial_number", deviceId, "id"),
					resource.TestCheckResourceAttrPair(dataSourceId, "ids.0", deviceId, "id"),
					resource.TestCheckResourceAttrSet(dataSourceId, "id"),
					testAccCaptureRamMFADeviceIds(&createdSerials, deviceId),
				),
			},
			{
				Config: testAccAliCloudRamMfaDevicesConfigByIds(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "mfa_devices.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(dataSourceId, "mfa_devices.0.serial_number", deviceId, "id"),
				),
			},
			{
				Config: testAccAliCloudRamMfaDevicesConfigEmptyIds(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "mfa_devices.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttrSet(dataSourceId, "id"),
				),
			},
			{
				Config: testAccAliCloudRamMfaDevicesConfigPartialIds(name, missingSerial),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "mfa_devices.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "2"),
					resource.TestCheckResourceAttrPair(dataSourceId, "ids.0", deviceId, "id"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.1", missingSerial),
					resource.TestCheckResourceAttrPair(dataSourceId, "mfa_devices.0.serial_number", deviceId, "id"),
				),
			},
			{
				Config: testAccAliCloudRamMfaDevicesConfigNoMatch(name, missingName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "mfa_devices.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttrSet(dataSourceId, "id"),
				),
			},
			{
				// A custom read timeout is accepted and kept in the data source state.
				Config: testAccAliCloudRamMfaDevicesConfigWithTimeouts(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "mfa_devices.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "timeouts.read", "4m"),
					resource.TestCheckResourceAttrPair(dataSourceId, "mfa_devices.0.serial_number", deviceId, "id"),
				),
			},
		},
	})
}

func testAccAliCloudRamMfaDevicesConfigByNameRegex(name string) string {
	return fmt.Sprintf(`
resource "alicloud_ram_mfa_device" "default" {
  virtual_mfa_device_name = "%[1]s"
}

data "alicloud_ram_mfa_devices" "default" {
  name_regex = "^${alicloud_ram_mfa_device.default.virtual_mfa_device_name}$"
}
`, name)
}

func testAccAliCloudRamMfaDevicesConfigByIds(name string) string {
	return fmt.Sprintf(`
resource "alicloud_ram_mfa_device" "default" {
  virtual_mfa_device_name = "%[1]s"
}

data "alicloud_ram_mfa_devices" "default" {
  ids = [alicloud_ram_mfa_device.default.id]
}
`, name)
}

func testAccAliCloudRamMfaDevicesConfigEmptyIds(name string) string {
	return fmt.Sprintf(`
resource "alicloud_ram_mfa_device" "default" {
  virtual_mfa_device_name = "%[1]s"
}

data "alicloud_ram_mfa_devices" "default" {
  name_regex = "^${alicloud_ram_mfa_device.default.virtual_mfa_device_name}$"
  ids        = []
}
`, name)
}

func testAccAliCloudRamMfaDevicesConfigPartialIds(name, missingSerial string) string {
	return fmt.Sprintf(`
resource "alicloud_ram_mfa_device" "default" {
  virtual_mfa_device_name = "%[1]s"
}

data "alicloud_ram_mfa_devices" "default" {
  ids = [alicloud_ram_mfa_device.default.id, "%[2]s"]
}
`, name, missingSerial)
}

func testAccAliCloudRamMfaDevicesConfigNoMatch(name, missingName string) string {
	return fmt.Sprintf(`
resource "alicloud_ram_mfa_device" "default" {
  virtual_mfa_device_name = "%[1]s"
}

data "alicloud_ram_mfa_devices" "default" {
  name_regex = "^%[2]s$"
}
`, name, missingName)
}

func testAccAliCloudRamMfaDevicesConfigWithTimeouts(name string) string {
	return fmt.Sprintf(`
resource "alicloud_ram_mfa_device" "default" {
  virtual_mfa_device_name = "%[1]s"
}

data "alicloud_ram_mfa_devices" "default" {
  name_regex = "^${alicloud_ram_mfa_device.default.virtual_mfa_device_name}$"

  timeouts {
    read = "4m"
  }
}
`, name)
}
