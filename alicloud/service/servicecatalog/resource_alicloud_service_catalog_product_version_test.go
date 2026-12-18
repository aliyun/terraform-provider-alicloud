package servicecatalog_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/servicecatalog"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test ServiceCatalog ProductVersion. >>> Resource test cases, automatically generated.
// Case 产品版本测试 7448
func TestAccAliCloudServiceCatalogProductVersion_basic7448(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_service_catalog_product_version.default"
	acctest.CheckoutSupportedRegions(t, true, config.ServiceCatalogProvisionedProductSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AlicloudServiceCatalogProductVersionMap7448)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return servicecatalog.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeServiceCatalogProductVersion")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sservicecatalogproductversion%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudServiceCatalogProductVersionBasicDependence7448)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"guidance":             "Default",
					"template_url":         "oss://servicecatalog-cn-hangzhou/1466115886172051/terraform/template/tpl-bp1x4v3r44u7u7/template.json",
					"active":               "true",
					"description":          "产品版本测试",
					"product_version_name": name,
					"product_id":           "${alicloud_service_catalog_product.defaultmaeTcE.id}",
					"template_type":        "RosTerraformTemplate",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"guidance":             "Default",
						"template_url":         "oss://servicecatalog-cn-hangzhou/1466115886172051/terraform/template/tpl-bp1x4v3r44u7u7/template.json",
						"active":               "true",
						"description":          "产品版本测试",
						"product_version_name": name,
						"product_id":           acctest.CHECKSET,
						"template_type":        "RosTerraformTemplate",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"guidance":             "GuidanceAfter",
					"active":               "false",
					"description":          "产品版本测试-修改后",
					"product_version_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"guidance":             "GuidanceAfter",
						"active":               "false",
						"description":          "产品版本测试-修改后",
						"product_version_name": name + "_update",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AlicloudServiceCatalogProductVersionMap7448 = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AlicloudServiceCatalogProductVersionBasicDependence7448(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_service_catalog_product" "defaultmaeTcE" {
  provider_name = "贝熊"
  product_name  = var.name
  product_type  = "Ros"
}


`, name)
}

// Case 产品版本录入 5655
func TestAccAliCloudServiceCatalogProductVersion_basic5655(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_service_catalog_product_version.default"
	acctest.CheckoutSupportedRegions(t, true, config.ServiceCatalogProvisionedProductSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AlicloudServiceCatalogProductVersionMap5655)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return servicecatalog.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeServiceCatalogProductVersion")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sservicecatalogproductversion%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudServiceCatalogProductVersionBasicDependence5655)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"guidance":             "Default",
					"template_url":         "oss://servicecatalog-cn-hangzhou/1466115886172051/terraform/template/tpl-bp1c23hk4fv1bq/template.json",
					"description":          "产品版本测试",
					"product_version_name": name,
					"product_id":           "${alicloud_service_catalog_product.defaulthATkAc.id}",
					"template_type":        "RosTerraformTemplate",
					"active":               "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"guidance":             "Default",
						"template_url":         "oss://servicecatalog-cn-hangzhou/1466115886172051/terraform/template/tpl-bp1c23hk4fv1bq/template.json",
						"description":          "产品版本测试",
						"product_version_name": name,
						"product_id":           acctest.CHECKSET,
						"template_type":        "RosTerraformTemplate",
						"active":               "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"guidance":             "Recommended",
					"description":          "产品版本测试-修改后",
					"product_version_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"guidance":             "Recommended",
						"description":          "产品版本测试-修改后",
						"product_version_name": name + "_update",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AlicloudServiceCatalogProductVersionMap5655 = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AlicloudServiceCatalogProductVersionBasicDependence5655(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_service_catalog_product" "defaulthATkAc" {
  provider_name = "tf"
  description   = "tf-测试产品描述"
  product_name  = var.name
  product_type  = "Ros"
}


`, name)
}

// Test ServiceCatalog ProductVersion. <<< Resource test cases, automatically generated.
