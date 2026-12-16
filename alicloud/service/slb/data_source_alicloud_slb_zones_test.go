package slb_test

import (
	"testing"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/slb"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAlicloudSLBZonesDataSource_basic(t *testing.T) {
	resourceId := "data.alicloud_slb_zones.default"
	zoneMatrixId := "data.alicloud_slb_zones.zone_matrix"

	// The unfiltered data source returns the zone pairs actually sold in the
	// region. Deriving the filter values from it keeps the fixture independent
	// of which zones the region sells and of their order.
	zoneSetChecks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttrSet(resourceId, "ids.#"),
		resource.TestCheckResourceAttrSet(resourceId, "zones.#"),
		resource.TestCheckResourceAttrSet(resourceId, "zones.0.master_zone_id"),
		resource.TestCheckResourceAttrSet(resourceId, "zones.0.slave_zone_id"),
		resource.TestCheckResourceAttrSet(resourceId, "zones.0.supported_resources.#"),
		resource.TestCheckResourceAttrSet(resourceId, "zones.0.supported_resources.0.address_type"),
		resource.TestCheckResourceAttrSet(resourceId, "zones.0.supported_resources.0.address_ip_version"),
	}

	addressTypeConfig := dataSourceslbZonesConfigDependence() + `
data "alicloud_slb_zones" "default" {
  available_slb_address_type = "vpc"
}
`
	ipVersionConfig := dataSourceslbZonesConfigDependence() + `
data "alicloud_slb_zones" "default" {
  available_slb_address_ip_version = "ipv4"
}
`
	masterZoneIdConfig := dataSourceslbZonesConfigDependence() + `
data "alicloud_slb_zones" "default" {
  master_zone_id = data.alicloud_slb_zones.zone_matrix.zones.0.master_zone_id
}
`
	slaveZoneIdConfig := dataSourceslbZonesConfigDependence() + `
data "alicloud_slb_zones" "default" {
  slave_zone_id = data.alicloud_slb_zones.zone_matrix.zones.0.slave_zone_id
}
`
	allConfig := dataSourceslbZonesConfigDependence() + `
data "alicloud_slb_zones" "default" {
  available_slb_address_type       = "vpc"
  available_slb_address_ip_version = "ipv4"
}
`

	masterZoneIdChecks := append([]resource.TestCheckFunc{
		resource.TestCheckResourceAttrPair(resourceId, "zones.0.master_zone_id", zoneMatrixId, "zones.0.master_zone_id"),
	}, zoneSetChecks...)
	slaveZoneIdChecks := append([]resource.TestCheckFunc{
		resource.TestCheckResourceAttrPair(resourceId, "zones.0.slave_zone_id", zoneMatrixId, "zones.0.slave_zone_id"),
	}, zoneSetChecks...)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { acctest.PreCheck(t) },
		ProviderFactories: acctest.SDKProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: addressTypeConfig,
				Check:  resource.ComposeTestCheckFunc(zoneSetChecks...),
			},
			{
				Config: ipVersionConfig,
				Check:  resource.ComposeTestCheckFunc(zoneSetChecks...),
			},
			{
				Config: masterZoneIdConfig,
				Check:  resource.ComposeTestCheckFunc(masterZoneIdChecks...),
			},
			{
				Config: slaveZoneIdConfig,
				Check:  resource.ComposeTestCheckFunc(slaveZoneIdChecks...),
			},
			{
				Config: allConfig,
				Check:  resource.ComposeTestCheckFunc(zoneSetChecks...),
			},
		},
	})
}

func TestUnitAlicloudSLBZonesAddressType(t *testing.T) {
	addressTypeSchema := slb.DataSourceZones().Schema["available_slb_address_type"]
	for _, value := range []string{"vpc", "classic_intranet", "classic_internet", "Vpc"} {
		if _, errs := addressTypeSchema.ValidateFunc(value, "available_slb_address_type"); len(errs) > 0 {
			t.Fatalf("ValidateFunc(%q) returned unexpected errors: %v", value, errs)
		}
	}
}

func dataSourceslbZonesConfigDependence() string {
	return `
		data "alicloud_slb_zones" "zone_matrix" {}
	`
}
