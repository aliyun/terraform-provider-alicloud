package threatdetection_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/threatdetection"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudThreatDetectionVendor_basic(t *testing.T) {
	resourceId := "alicloud_threat_detection_vendor.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccthreatdetectionvendor%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithAccountSiteType(t, acctest.DomesticSite)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionVendorDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccThreatDetectionVendorConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "vendor_name", name),
					resource.TestCheckResourceAttrSet(resourceId, "vendor_type"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "update_time"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccThreatDetectionVendorConfigWithRoleFor(name + "-update"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "vendor_name", name+"-update"),
					resource.TestCheckResourceAttr(resourceId, "role_for", "0"),
					resource.TestCheckResourceAttrSet(resourceId, "update_time"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccThreatDetectionVendorImportIDWithRoleForZero(resourceId),
			},
			{
				// Importing with <id>:0 and the same configuration must produce no plan changes.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateKind:   resource.ImportBlockWithID,
				ImportStateIdFunc: testAccThreatDetectionVendorImportIDWithRoleForZero(resourceId),
				Config:            testAccThreatDetectionVendorConfigWithRoleFor(name + "-update"),
			},
		},
	})
}

func TestAccAliCloudThreatDetectionVendor_complete(t *testing.T) {
	resourceId := "alicloud_threat_detection_vendor.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccthreatdetectionvendorcomplete%d", rand)
	var vendorID string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithAccountSiteType(t, acctest.DomesticSite)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionVendorDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccThreatDetectionVendorConfigWithRoleFor(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "vendor_name", name),
					resource.TestCheckResourceAttr(resourceId, "role_for", "0"),
					resource.TestCheckResourceAttrSet(resourceId, "vendor_type"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "update_time"),
					testAccCheckThreatDetectionVendorIDCaptured(resourceId, &vendorID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccThreatDetectionVendorImportIDWithRoleForZero(resourceId),
			},
			{
				// Importing with <id>:0 and the same configuration must produce no plan changes.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateKind:   resource.ImportBlockWithID,
				ImportStateIdFunc: testAccThreatDetectionVendorImportIDWithRoleForZero(resourceId),
				Config:            testAccThreatDetectionVendorConfigWithRoleFor(name),
			},
			{
				Config: testAccThreatDetectionVendorConfigWithRoleFor(name + "-second"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "vendor_name", name+"-second"),
					resource.TestCheckResourceAttr(resourceId, "role_for", "0"),
					testAccCheckThreatDetectionVendorIDSame(resourceId, &vendorID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccThreatDetectionVendorImportIDWithRoleForZero(resourceId),
			},
			{
				// Importing the updated state with the same configuration must produce no plan changes.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateKind:   resource.ImportBlockWithID,
				ImportStateIdFunc: testAccThreatDetectionVendorImportIDWithRoleForZero(resourceId),
				Config:            testAccThreatDetectionVendorConfigWithRoleFor(name + "-second"),
			},
			{
				// role_for is Optional: an explicit 0 and an omitted value are the
				// same administrator view, so removing it keeps the same vendor
				// instead of replacing it.
				Config: testAccThreatDetectionVendorConfig(name + "-second"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "vendor_name", name+"-second"),
					resource.TestCheckNoResourceAttr(resourceId, "role_for"),
					testAccCheckThreatDetectionVendorIDSame(resourceId, &vendorID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Importing without role_for and the configuration that omits it must produce no plan changes.
				ResourceName:    resourceId,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithID,
				Config:          testAccThreatDetectionVendorConfig(name + "-second"),
			},
		},
	})
}

// TestAccAliCloudThreatDetectionVendor_outOfBandDelete creates a vendor, deletes
// it through a direct cloud-siem DeleteVendor call (independent of the Provider
// delete path), and verifies that Terraform refresh/plan detects the absence and
// recreates the object, with cleanup afterwards.
func TestAccAliCloudThreatDetectionVendor_outOfBandDelete(t *testing.T) {
	resourceId := "alicloud_threat_detection_vendor.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccthreatdetectionvendoroob%d", rand)
	var vendorID string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithAccountSiteType(t, acctest.DomesticSite)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionVendorDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccThreatDetectionVendorConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "vendor_name", name),
					testAccCheckThreatDetectionVendorIDCaptured(resourceId, &vendorID),
				),
			},
			{
				Config: testAccThreatDetectionVendorConfig(name),
				// Plan-only proves the out-of-band delete is detected before apply.
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				PreConfig: func() {
					if vendorID == "" {
						t.Fatalf("vendor id was not captured before the out-of-band delete")
					}
					if err := testAccDeleteThreatDetectionVendorOutOfBand(vendorID, name); err != nil {
						t.Fatalf("out-of-band DeleteVendor failed: %v", err)
					}
				},
			},
			{
				Config: testAccThreatDetectionVendorConfig(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionVendorIDChanged(resourceId, &vendorID),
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

func testAccDeleteThreatDetectionVendorOutOfBand(id, name string) error {
	if id == "" {
		return fmt.Errorf("vendor id is empty")
	}
	rawClient, err := threatdetectionTestClientForRegion(acctest.DefaultRegionToTest)
	if err != nil {
		return err
	}
	client := rawClient.(*tfclient.AliyunClient)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	request := map[string]interface{}{
		"RegionId":   "cn-hangzhou",
		"Lang":       "en",
		"VendorId":   id,
		"VendorName": name,
	}
	_, err = client.RpcPostWithContext(ctx, "cloud-siem", "2024-12-12", "DeleteVendor", nil, request)
	return err
}

func testAccCheckThreatDetectionVendorDestroy(s *terraform.State) error {
	rawClient, err := threatdetectionTestClientForRegion(acctest.DefaultRegionToTest)
	if err != nil {
		return err
	}
	client := rawClient.(*tfclient.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_threat_detection_vendor" {
			continue
		}
		object, err := threatdetection.DescribeThreatDetectionVendor(context.Background(), client, rs.Primary.ID, nil, 5*time.Minute)
		if err != nil {
			return err
		}
		if object != nil {
			return fmt.Errorf("Threat Detection Vendor %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

func testAccCheckThreatDetectionVendorIDCaptured(resourceId string, vendorID *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found", resourceId)
		}
		*vendorID = rs.Primary.ID
		return nil
	}
}

func testAccCheckThreatDetectionVendorIDSame(resourceId string, vendorID *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found", resourceId)
		}
		if rs.Primary.ID != *vendorID {
			return fmt.Errorf("vendor was replaced: id %q, want %q", rs.Primary.ID, *vendorID)
		}
		return nil
	}
}

func testAccCheckThreatDetectionVendorIDChanged(resourceId string, previousID *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found", resourceId)
		}
		if previousID != nil && rs.Primary.ID == *previousID {
			return fmt.Errorf("vendor was not recreated after out-of-band delete: id %q", rs.Primary.ID)
		}
		return nil
	}
}

func testAccThreatDetectionVendorImportIDWithRoleForZero(resourceId string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return "", fmt.Errorf("resource %s not found", resourceId)
		}
		return rs.Primary.ID + ":0", nil
	}
}

func testAccThreatDetectionVendorConfig(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_vendor" "default" {
  vendor_name = %q
}
`, name)
}

func testAccThreatDetectionVendorConfigWithRoleFor(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_vendor" "default" {
  vendor_name = %q
  role_for    = 0
}
`, name)
}
