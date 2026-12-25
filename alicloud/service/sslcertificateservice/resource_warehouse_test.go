package sslcertificateservice_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/sslcertificateservice"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const warehouseTestResourceId = "alicloud_ssl_certificates_service_warehouse.default"
const warehouseTestSecondaryResourceId = "alicloud_ssl_certificates_service_warehouse.secondary"

// TestAccAliCloudSslCertificatesServiceWarehouse_basic covers the minimum
// configuration, import, and the replacement that a name change forces.
func TestAccAliCloudSslCertificatesServiceWarehouse_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccwarehouse%d", rand)
	var firstId string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSslCertificatesServiceWarehouseDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccSslCertificatesServiceWarehouseConfig(name, "uploadedCertificate", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(warehouseTestResourceId, "name", name),
					resource.TestCheckResourceAttr(warehouseTestResourceId, "type", "uploadedCertificate"),
					resource.TestCheckResourceAttrSet(warehouseTestResourceId, "id"),
					resource.TestCheckResourceAttrPair(warehouseTestResourceId, "id", warehouseTestResourceId, "warehouse_instance_id"),
					captureWarehouseId(warehouseTestResourceId, &firstId),
				),
			},
			{
				ResourceName:            warehouseTestResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"biz"},
			},
			// timeouts is the only mutable argument: changing it reaches Update,
			// which must keep the existing warehouse instead of calling an update API.
			{
				Config: testAccSslCertificatesServiceWarehouseTimeoutsConfig(name, "uploadedCertificate"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(warehouseTestResourceId, "name", name),
					resource.TestCheckResourceAttr(warehouseTestResourceId, "type", "uploadedCertificate"),
					resource.TestCheckResourceAttr(warehouseTestResourceId, "timeouts.create", "10m"),
					resource.TestCheckResourceAttr(warehouseTestResourceId, "timeouts.read", "3m"),
					resource.TestCheckResourceAttr(warehouseTestResourceId, "timeouts.delete", "10m"),
					checkWarehouseKept(warehouseTestResourceId, &firstId),
				),
			},
			{
				ResourceName:            warehouseTestResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"biz", "timeouts"},
			},
			{
				Config: testAccSslCertificatesServiceWarehouseTimeoutsConfig(name, "uploadedCertificate", "12m"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(warehouseTestResourceId, "timeouts.create", "12m"),
					resource.TestCheckResourceAttr(warehouseTestResourceId, "timeouts.read", "3m"),
					resource.TestCheckResourceAttr(warehouseTestResourceId, "timeouts.delete", "12m"),
					checkWarehouseKept(warehouseTestResourceId, &firstId),
				),
			},
			{
				ResourceName:            warehouseTestResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"biz", "timeouts"},
			},
			// Removing the timeouts block is also an in-place update: the
			// warehouse stays while the block returns to null.
			{
				Config: testAccSslCertificatesServiceWarehouseConfig(name, "uploadedCertificate", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(warehouseTestResourceId, "name", name),
					resource.TestCheckNoResourceAttr(warehouseTestResourceId, "timeouts.create"),
					resource.TestCheckNoResourceAttr(warehouseTestResourceId, "timeouts.read"),
					resource.TestCheckNoResourceAttr(warehouseTestResourceId, "timeouts.delete"),
					checkWarehouseKept(warehouseTestResourceId, &firstId),
				),
			},
			{
				ResourceName:            warehouseTestResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"biz", "timeouts"},
			},
			{
				Config: testAccSslCertificatesServiceWarehouseConfig(name+"new", "uploadedCertificate", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(warehouseTestResourceId, "name", name+"new"),
					checkWarehouseReplaced(warehouseTestResourceId, &firstId),
				),
			},
			{
				ResourceName:            warehouseTestResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"biz"},
			},
		},
	})
}

// TestAccAliCloudSslCertificatesServiceWarehouse_complete covers every
// configurable argument, two warehouses in the same account (so a Read that
// bound the wrong list item would fail its own name check), and the
// replacements forced by changing and then removing biz.
func TestAccAliCloudSslCertificatesServiceWarehouse_complete(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccwarehouse%d", rand)
	secondaryName := fmt.Sprintf("tfaccwarehouse%db", rand)
	var primaryId, secondaryId string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSslCertificatesServiceWarehouseDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccSslCertificatesServiceWarehouseCompleteConfig(name, secondaryName, "uploadedCertificate", "contract"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(warehouseTestResourceId, "name", name),
					resource.TestCheckResourceAttr(warehouseTestResourceId, "type", "uploadedCertificate"),
					resource.TestCheckResourceAttr(warehouseTestResourceId, "biz", "contract"),
					resource.TestCheckResourceAttr(warehouseTestSecondaryResourceId, "name", secondaryName),
					resource.TestCheckResourceAttrSet(warehouseTestSecondaryResourceId, "id"),
					captureWarehouseId(warehouseTestResourceId, &primaryId),
					captureWarehouseId(warehouseTestSecondaryResourceId, &secondaryId),
					checkWarehouseIdsDiffer(&primaryId, &secondaryId),
				),
			},
			{
				ResourceName:            warehouseTestResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"biz"},
			},
			{
				Config: testAccSslCertificatesServiceWarehouseCompleteConfig(name, secondaryName, "pcaCertificate", "trade"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(warehouseTestResourceId, "type", "pcaCertificate"),
					resource.TestCheckResourceAttr(warehouseTestResourceId, "biz", "trade"),
					checkWarehouseReplaced(warehouseTestResourceId, &primaryId),
					resource.TestCheckResourceAttr(warehouseTestSecondaryResourceId, "name", secondaryName),
					checkWarehouseKept(warehouseTestSecondaryResourceId, &secondaryId),
				),
			},
			{
				ResourceName:            warehouseTestResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"biz"},
			},
			{
				Config: testAccSslCertificatesServiceWarehouseCompleteConfig(name, secondaryName, "pcaCertificate", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(warehouseTestResourceId, "biz"),
					checkWarehouseReplaced(warehouseTestResourceId, &primaryId),
					resource.TestCheckResourceAttr(warehouseTestSecondaryResourceId, "name", secondaryName),
					checkWarehouseKept(warehouseTestSecondaryResourceId, &secondaryId),
				),
			},
			{
				ResourceName:            warehouseTestResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"biz"},
			},
		},
	})
}

func testAccCheckSslCertificatesServiceWarehouseDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	service := sslcertificateservice.NewSslCertificatesServiceServiceV2(client)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_ssl_certificates_service_warehouse" {
			continue
		}
		if _, err := service.DescribeSslCertificatesServiceWarehouseContext(ctx, rs.Primary.ID); err != nil {
			if errs.IsProviderNotFound(err) {
				continue
			}
			return fmt.Errorf("checking destroy of %s %s: %w", rs.Type, rs.Primary.ID, err)
		}
		return fmt.Errorf("%s %s still exists after destroy", rs.Type, rs.Primary.ID)
	}
	return nil
}

func captureWarehouseId(resourceId string, target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("%s is not in state", resourceId)
		}
		*target = rs.Primary.ID
		return nil
	}
}

func checkWarehouseReplaced(resourceId string, previous *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("%s is not in state", resourceId)
		}
		if rs.Primary.ID == *previous {
			return fmt.Errorf("%s was expected to be replaced, but its id is still %s", resourceId, rs.Primary.ID)
		}
		*previous = rs.Primary.ID
		return nil
	}
}

func checkWarehouseKept(resourceId string, expected *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("%s is not in state", resourceId)
		}
		if rs.Primary.ID != *expected {
			return fmt.Errorf("%s was expected to keep id %s, got %s", resourceId, *expected, rs.Primary.ID)
		}
		return nil
	}
}

func checkWarehouseIdsDiffer(primary, secondary *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if *primary == "" || *secondary == "" {
			return fmt.Errorf("both warehouses must have an id, got %q and %q", *primary, *secondary)
		}
		if *primary == *secondary {
			return fmt.Errorf("two warehouses share the id %s", *primary)
		}
		return nil
	}
}

func testAccSslCertificatesServiceWarehouseConfig(name, warehouseType, biz string) string {
	bizConfig := ""
	if biz != "" {
		bizConfig = fmt.Sprintf("\n  biz  = %q", biz)
	}
	return fmt.Sprintf(`
resource "alicloud_ssl_certificates_service_warehouse" "default" {
  name = %q
  type = %q%s
}
`, name, warehouseType, bizConfig)
}

func testAccSslCertificatesServiceWarehouseTimeoutsConfig(name, warehouseType string, overrides ...string) string {
	createTimeout, deleteTimeout := "10m", "10m"
	if len(overrides) > 0 {
		createTimeout, deleteTimeout = overrides[0], overrides[0]
	}
	return fmt.Sprintf(`
resource "alicloud_ssl_certificates_service_warehouse" "default" {
  name = %q
  type = %q

  timeouts {
    create = %q
    read   = "3m"
    delete = %q
  }
}
`, name, warehouseType, createTimeout, deleteTimeout)
}

func testAccSslCertificatesServiceWarehouseCompleteConfig(name, secondaryName, primaryType, biz string) string {
	bizConfig := ""
	if biz != "" {
		bizConfig = fmt.Sprintf("\n  biz  = %q", biz)
	}
	return fmt.Sprintf(`
resource "alicloud_ssl_certificates_service_warehouse" "default" {
  name = %q
  type = %q%s
}

resource "alicloud_ssl_certificates_service_warehouse" "secondary" {
  name = %q
  type = "uploadedCertificate"
}
`, name, primaryType, bizConfig, secondaryName)
}
