package threatdetection_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tFacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudThreatDetectionProduct_basic(t *testing.T) {
	resourceId := "alicloud_threat_detection_product.default"
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccthreatdetectionproduct%d", rand)
	nameUpdate := fmt.Sprintf("tfaccthreatdetectionproductu%d", rand)
	vendor := fmt.Sprintf("tfaccproductvendor%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionProductDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccThreatDetectionProductConfigBasic(name, vendor),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrSet(resourceId, "product_id"),
					resource.TestCheckResourceAttrPair(resourceId, "product_id", resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "product_name", name),
					resource.TestCheckResourceAttr(resourceId, "vendor_name", vendor),
					resource.TestCheckResourceAttr(resourceId, "product_type", "custom"),
					resource.TestCheckResourceAttr(resourceId, "lang", "zh"),
					resource.TestCheckResourceAttrSet(resourceId, "vendor_id"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "update_time"),
					resource.TestCheckResourceAttrSet(resourceId, "total_data_ingestion_count"),
					resource.TestCheckResourceAttrSet(resourceId, "enabled_data_ingestion_count"),
					resource.TestCheckResourceAttrSet(resourceId, "abnormal_data_ingestion_count"),
					resource.TestCheckResourceAttrSet(resourceId, "allow_add_data_ingestion"),
				),
			},
			{
				// ListProducts does not return VendorName or Lang for custom products, so an
				// import cannot round-trip these input-only arguments.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vendor_name", "lang"},
			},
			{
				Config: testAccThreatDetectionProductConfigBasic(nameUpdate, vendor),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "product_name", nameUpdate),
					resource.TestCheckResourceAttr(resourceId, "vendor_name", vendor),
					resource.TestCheckResourceAttrSet(resourceId, "update_time"),
				),
			},
			{
				// ListProducts does not return VendorName or Lang for custom products, so an
				// import cannot round-trip these input-only arguments.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vendor_name", "lang"},
			},
		},
	})
}

func TestAccAliCloudThreatDetectionProduct_complete(t *testing.T) {
	resourceId := "alicloud_threat_detection_product.default"
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccthreatdetectionproductc%d", rand)
	vendor := fmt.Sprintf("tfaccvendor%d", rand)
	vendorUpdate := fmt.Sprintf("tfaccvendoru%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionProductDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccThreatDetectionProductConfigComplete(name, vendor, "en"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "product_name", name),
					resource.TestCheckResourceAttr(resourceId, "vendor_name", vendor),
					resource.TestCheckResourceAttr(resourceId, "lang", "en"),
					resource.TestCheckResourceAttr(resourceId, "product_type", "custom"),
					resource.TestCheckResourceAttrSet(resourceId, "vendor_id"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
				),
			},
			{
				// ListProducts does not return VendorName or Lang for custom products, so an
				// import cannot round-trip these input-only arguments.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vendor_name", "lang"},
			},
			{
				// Removing the optional lang argument keeps the previously configured value
				// (en), which distinguishes retention from falling back to the zh default.
				Config: testAccThreatDetectionProductConfigBasic(name, vendor),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "vendor_name", vendor),
					resource.TestCheckResourceAttr(resourceId, "lang", "en"),
				),
			},
			{
				Config: testAccThreatDetectionProductConfigComplete(name, vendorUpdate, "zh"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "vendor_name", vendorUpdate),
					resource.TestCheckResourceAttr(resourceId, "lang", "zh"),
					resource.TestCheckResourceAttrSet(resourceId, "update_time"),
				),
			},
			{
				// ListProducts does not return VendorName or Lang for custom products, so an
				// import cannot round-trip these input-only arguments.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vendor_name", "lang"},
			},
		},
	})
}

func TestAccAliCloudThreatDetectionProduct_hongKong(t *testing.T) {
	resourceId := "alicloud_threat_detection_product.default"
	dataSourceId := "data.alicloud_threat_detection_products.default"
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccthreatdetectionproducthk%d", rand)
	nameUpdate := fmt.Sprintf("tfaccthreatdetectionproducthku%d", rand)
	vendor := fmt.Sprintf("tfaccproductvendorhk%d", rand)
	vendorUpdate := fmt.Sprintf("tfaccproductvendorhku%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionProductDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccThreatDetectionProductConfigHongKong(name, vendor),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "product_id"),
					resource.TestCheckResourceAttr(resourceId, "product_name", name),
					resource.TestCheckResourceAttr(resourceId, "vendor_name", vendor),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(dataSourceId, "products.0.product_id", resourceId, "product_id"),
					testAccCheckThreatDetectionProductVisibleAt(resourceId, "cn-hangzhou", "cloud-siem.cn-shanghai.aliyuncs.com"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vendor_name", "lang"},
			},
			{
				Config: testAccThreatDetectionProductConfigHongKong(nameUpdate, vendorUpdate),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "product_name", nameUpdate),
					resource.TestCheckResourceAttr(resourceId, "vendor_name", vendorUpdate),
					resource.TestCheckResourceAttrPair(dataSourceId, "products.0.product_id", resourceId, "product_id"),
					resource.TestCheckResourceAttrPair(dataSourceId, "products.0.product_name", resourceId, "product_name"),
					testAccCheckThreatDetectionProductVisibleAt(resourceId, "cn-hangzhou", "cloud-siem.cn-shanghai.aliyuncs.com"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vendor_name", "lang"},
			},
		},
	})
}

func testAccThreatDetectionProductConfigHongKong(name, vendor string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hongkong"
}

resource "alicloud_threat_detection_product" "default" {
  product_name = "%s"
  vendor_name  = "%s"
}

data "alicloud_threat_detection_products" "default" {
  product_ids = [alicloud_threat_detection_product.default.product_id]
}
`, name, vendor)
}

func testAccThreatDetectionProductConfigBasic(name, vendor string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_product" "default" {
  product_name = var.name
  vendor_name  = "%s"
}
`, name, vendor)
}

func testAccThreatDetectionProductConfigComplete(name, vendor, lang string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_product" "default" {
  product_name = var.name
  vendor_name  = "%s"
  lang         = "%s"
}
`, name, vendor, lang)
}

func testAccCheckThreatDetectionProductVisibleAt(resourceId, region, endpoint string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("Threat Detection product %s is absent from state", resourceId)
		}
		id := strings.TrimSpace(rs.Primary.Attributes["product_id"])
		if id == "" {
			id = strings.TrimSpace(rs.Primary.ID)
		}
		if id == "" {
			return fmt.Errorf("Threat Detection product %s has no ProductId", resourceId)
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		found, err := testAccThreatDetectionProductFindWanted(ctx, client, region, endpoint, map[string]struct{}{id: {}})
		if err != nil {
			return fmt.Errorf("checking Threat Detection product %s is visible in %s: %s", id, region, err)
		}
		if _, ok := found[id]; !ok {
			return fmt.Errorf("Threat Detection product %s is not visible in %s through %s", id, region, endpoint)
		}
		return nil
	}
}

func testAccCheckThreatDetectionProductDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	region := testAccThreatDetectionProductRegion(client)
	endpoint := "cloud-siem.cn-shanghai.aliyuncs.com"
	if !strings.HasPrefix(client.RegionId, "cn-") {
		endpoint = "cloud-siem.ap-southeast-1.aliyuncs.com"
	}
	wanted := make(map[string]struct{})
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_threat_detection_product" {
			continue
		}
		id := strings.TrimSpace(rs.Primary.Attributes["product_id"])
		if id == "" {
			id = strings.TrimSpace(rs.Primary.ID)
		}
		if id == "" {
			continue
		}
		wanted[id] = struct{}{}
	}
	if len(wanted) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	found, err := testAccThreatDetectionProductFindWanted(ctx, client, region, endpoint, wanted)
	if err != nil {
		return fmt.Errorf("checking Threat Detection products were removed: %s", err)
	}
	for id := range found {
		return fmt.Errorf("Threat Detection product %s still exists after destroy", id)
	}
	return nil
}

// The gateway does not honor ProductIds, so match IDs only after paginating the full view.
func testAccThreatDetectionProductFindWanted(ctx context.Context, client *client.AliyunClient, region, endpoint string, wanted map[string]struct{}) (map[string]struct{}, error) {
	found := make(map[string]struct{})
	seenTokens := make(map[string]struct{})
	nextToken := ""
	for {
		request := map[string]interface{}{
			"RegionId": region,
			"Lang":     "zh",
		}
		if nextToken != "" {
			request["NextToken"] = nextToken
		}
		response, err := client.RpcPostWithContextAndEndpoint(ctx, "cloud-siem", "2024-12-12", "ListProducts", nil, request, endpoint)
		if err != nil {
			return nil, err
		}
		raw, ok := response["Products"]
		if ok && raw != nil {
			items, ok := raw.([]interface{})
			if !ok {
				return nil, fmt.Errorf("Products is %T, not a list", raw)
			}
			for _, item := range items {
				object, ok := item.(map[string]interface{})
				if !ok {
					continue
				}
				if productId, ok := object["ProductId"].(string); ok {
					productId = strings.TrimSpace(productId)
					if _, match := wanted[productId]; match {
						found[productId] = struct{}{}
					}
				}
			}
		}
		rawToken, hasToken := response["NextToken"]
		if !hasToken || rawToken == nil {
			return found, nil
		}
		next, ok := rawToken.(string)
		if !ok {
			return nil, fmt.Errorf("NextToken is %T, not a string", rawToken)
		}
		if next == "" {
			return found, nil
		}
		if _, repeated := seenTokens[next]; repeated {
			return nil, fmt.Errorf("ListProducts returned NextToken %q twice", next)
		}
		seenTokens[next] = struct{}{}
		nextToken = next
	}
}

func testAccThreatDetectionProductRegion(client *client.AliyunClient) string {
	if !strings.HasPrefix(client.RegionId, "cn-") {
		return "ap-southeast-1"
	}
	return "cn-hangzhou"
}
