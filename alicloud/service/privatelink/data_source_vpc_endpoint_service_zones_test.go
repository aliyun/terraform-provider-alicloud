package privatelink_test

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const testAccPrivatelinkVpcEndpointServiceZonesOutputFile = "./tf-testAcc-privatelink-service-zones-output.json"

// testAccPrivatelinkVpcEndpointServiceZonesDependence creates an NLB-backed
// VPC endpoint service with backend resources in two zones, so the service
// reports exactly those two availability zones.
func testAccPrivatelinkVpcEndpointServiceZonesDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_nlb_zones" "default" {}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "10.0.0.0/8"
}

resource "alicloud_vswitch" "zone_a" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = data.alicloud_nlb_zones.default.zones.0.id
  cidr_block = "10.1.0.0/16"
}

resource "alicloud_vswitch" "zone_b" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = data.alicloud_nlb_zones.default.zones.1.id
  cidr_block = "10.2.0.0/16"
}

resource "alicloud_nlb_load_balancer" "default" {
  load_balancer_name = "${var.name}-1"
  vpc_id             = alicloud_vpc.default.id
  address_type       = "Intranet"

  zone_mappings {
    vswitch_id = alicloud_vswitch.zone_a.id
    zone_id    = data.alicloud_nlb_zones.default.zones.0.id
  }

  zone_mappings {
    vswitch_id = alicloud_vswitch.zone_b.id
    zone_id    = data.alicloud_nlb_zones.default.zones.1.id
  }
}

resource "alicloud_privatelink_vpc_endpoint_service" "default" {
  service_description    = var.name
  service_resource_type  = "nlb"
  auto_accept_connection = true

  resource {
    resource_id   = alicloud_nlb_load_balancer.default.id
    resource_type = "nlb"
    zone_id       = data.alicloud_nlb_zones.default.zones.0.id
  }

  resource {
    resource_id   = alicloud_nlb_load_balancer.default.id
    resource_type = "nlb"
    zone_id       = data.alicloud_nlb_zones.default.zones.1.id
  }

  depends_on = [alicloud_nlb_load_balancer.default]
}
`, name)
}

// TestAccAliCloudPrivatelinkVpcEndpointServiceZonesDataSource_basic queries
// the zones of an existing NLB-backed endpoint service, then repeats the
// query with output_file to exercise the JSON export.
func TestAccAliCloudPrivatelinkVpcEndpointServiceZonesDataSource_basic(t *testing.T) {
	resourceId := "data.alicloud_privatelink_vpc_endpoint_service_zones.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sprivatelinkservicezones%d", acctest.DefaultRegionToTest, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, connectivity.PrivateLinkRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					os.Remove(testAccPrivatelinkVpcEndpointServiceZonesOutputFile)
				},
				Config: fmt.Sprintf(`
%[1]s

data "alicloud_privatelink_vpc_endpoint_service_zones" "default" {
  service_id = alicloud_privatelink_vpc_endpoint_service.default.id
}
`, testAccPrivatelinkVpcEndpointServiceZonesDependence(name)),
				Check: resource.ComposeTestCheckFunc(
					acctest.CheckAlicloudDataSourceID(resourceId),
					resource.TestCheckResourceAttrPair(resourceId, "id", "alicloud_privatelink_vpc_endpoint_service.default", "id"),
					resource.TestCheckResourceAttr(resourceId, "zones.#", "2"),
					testAccCheckPrivatelinkVpcEndpointServiceZones(resourceId),
				),
			},
			{
				PreConfig: func() {
					os.Remove(testAccPrivatelinkVpcEndpointServiceZonesOutputFile)
				},
				Config: fmt.Sprintf(`
%[1]s

data "alicloud_privatelink_vpc_endpoint_service_zones" "default" {
  service_id = alicloud_privatelink_vpc_endpoint_service.default.id
  output_file = "%[2]s"
}
`, testAccPrivatelinkVpcEndpointServiceZonesDependence(name), testAccPrivatelinkVpcEndpointServiceZonesOutputFile),
				Check: resource.ComposeTestCheckFunc(
					acctest.CheckAlicloudDataSourceID(resourceId),
					resource.TestCheckResourceAttrPair(resourceId, "id", "alicloud_privatelink_vpc_endpoint_service.default", "id"),
					resource.TestCheckResourceAttr(resourceId, "zones.#", "2"),
					testAccCheckPrivatelinkVpcEndpointServiceZones(resourceId),
					resource.TestCheckResourceAttr(resourceId, "output_file", testAccPrivatelinkVpcEndpointServiceZonesOutputFile),
					testAccCheckPrivatelinkVpcEndpointServiceZonesOutputFile(resourceId),
				),
			},
		},
	})
}

// TestAccAliCloudPrivatelinkVpcEndpointServiceZonesDataSource_missingService
// queries a service that does not exist: the data source must fail with a
// clear error instead of returning an empty zone list.
func TestAccAliCloudPrivatelinkVpcEndpointServiceZonesDataSource_missingService(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, connectivity.PrivateLinkRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
data "alicloud_privatelink_vpc_endpoint_service_zones" "default" {
  service_id = "epsrv-does-not-exist"
}
`,
				// Pin the contract not-found branch: only the
				// EndpointServiceNotFound diagnostic says the service does
				// not exist, so any other API failure fails this test.
				ExpectError: regexp.MustCompile(`(?i)does not exist`),
			},
		},
	})
}

// testAccCheckPrivatelinkVpcEndpointServiceZones verifies that the zones of
// the data source are exactly the two zones backing the endpoint service,
// regardless of the order in which the API returns them.
func testAccCheckPrivatelinkVpcEndpointServiceZones(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		attrs := s.RootModule().Resources[resourceId].Primary.Attributes
		count, ok := attrs["zones.#"]
		if !ok {
			return fmt.Errorf("zones.# is not set in %s", resourceId)
		}
		var size int
		if _, err := fmt.Sscanf(count, "%d", &size); err != nil {
			return fmt.Errorf("parsing zones.# %q in %s: %s", count, resourceId, err)
		}
		if size != 2 {
			return fmt.Errorf("expected 2 zones in %s, got %d", resourceId, size)
		}
		zones := make(map[string]bool, size)
		for i := 0; i < size; i++ {
			zone := attrs[fmt.Sprintf("zones.%d", i)]
			if zone == "" {
				return fmt.Errorf("zones.%d is empty in %s", i, resourceId)
			}
			if zones[zone] {
				return fmt.Errorf("duplicate zone %q in %s", zone, resourceId)
			}
			zones[zone] = true
		}

		nlbZones := s.RootModule().Resources["data.alicloud_nlb_zones.default"].Primary.Attributes
		for _, key := range []string{"zones.0.id", "zones.1.id"} {
			expected := nlbZones[key]
			if expected == "" {
				return fmt.Errorf("%s is not set in data.alicloud_nlb_zones.default", key)
			}
			if !zones[expected] {
				return fmt.Errorf("expected zone %q in %s, got %#v", expected, resourceId, zones)
			}
		}
		return nil
	}
}

// testAccCheckPrivatelinkVpcEndpointServiceZonesOutputFile verifies that the
// exported JSON matches the zones in the data source state.
func testAccCheckPrivatelinkVpcEndpointServiceZonesOutputFile(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		content, err := os.ReadFile(testAccPrivatelinkVpcEndpointServiceZonesOutputFile)
		if err != nil {
			return fmt.Errorf("reading output file %s: %s", testAccPrivatelinkVpcEndpointServiceZonesOutputFile, err)
		}
		var exported []map[string]interface{}
		if err := json.Unmarshal(content, &exported); err != nil {
			return fmt.Errorf("parsing output file %s: %s", testAccPrivatelinkVpcEndpointServiceZonesOutputFile, err)
		}

		attrs := s.RootModule().Resources[resourceId].Primary.Attributes
		size, ok := attrs["zones.#"]
		if !ok {
			return fmt.Errorf("zones.# is not set in %s", resourceId)
		}
		var expected int
		if _, err := fmt.Sscanf(size, "%d", &expected); err != nil {
			return fmt.Errorf("parsing zones.# %q in %s: %s", size, resourceId, err)
		}
		if len(exported) != expected {
			return fmt.Errorf("expected %d zones in output file %s, got %d", expected, testAccPrivatelinkVpcEndpointServiceZonesOutputFile, len(exported))
		}

		exportedZones := make(map[string]bool, len(exported))
		for _, item := range exported {
			zone, _ := item["zone_id"].(string)
			if zone == "" {
				return fmt.Errorf("empty zone_id in output file %s: %#v", testAccPrivatelinkVpcEndpointServiceZonesOutputFile, item)
			}
			exportedZones[zone] = true
		}
		for i := 0; i < expected; i++ {
			zone := attrs[fmt.Sprintf("zones.%d", i)]
			if !exportedZones[zone] {
				return fmt.Errorf("zone %q from %s is missing in output file %s", zone, resourceId, testAccPrivatelinkVpcEndpointServiceZonesOutputFile)
			}
		}
		return nil
	}
}
