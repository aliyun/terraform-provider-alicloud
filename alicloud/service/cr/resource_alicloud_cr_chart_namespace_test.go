package cr_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	crsvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/cr"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudCRChartNamespace_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cr_chart_namespace.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCRChartNamespaceMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return crsvc.NewCrService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCrChartNamespace")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tftestacc%s%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCRChartNamespaceBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"namespace_name": name,
					"instance_id":    "${data.alicloud_cr_ee_instances.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"namespace_name": name,
						"instance_id":    acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"default_repo_type": "PUBLIC",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"default_repo_type": "PUBLIC",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"default_repo_type": "PRIVATE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"default_repo_type": "PRIVATE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_create_repo": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_create_repo": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"default_repo_type": "PUBLIC",
					"auto_create_repo":  "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"default_repo_type": "PUBLIC",
						"auto_create_repo":  "false",
					}),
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

var AlicloudCRChartNamespaceMap0 = map[string]string{
	"namespace_name":    acctest.CHECKSET,
	"default_repo_type": acctest.CHECKSET,
	"instance_id":       acctest.CHECKSET,
	"auto_create_repo":  acctest.CHECKSET,
}

func TestAccAliCloudCRChartNamespace_namespaceName(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cr_chart_namespace.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCRChartNamespaceMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return crsvc.NewCrService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCrChartNamespace")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tftestacc%s%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCRChartNamespaceBasicDependence0)
	namespaceID := ""
	checkNamespaceID := resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
		if namespaceID == "" {
			namespaceID = value
			return nil
		}
		if value != namespaceID {
			return fmt.Errorf("chart namespace ID changed from %q to %q", namespaceID, value)
		}
		return nil
	})
	checkRemoteAutoCreateRepo := func(want bool) resource.TestCheckFunc {
		return func(_ *terraform.State) error {
			if namespaceID == "" {
				return fmt.Errorf("chart namespace ID is empty")
			}
			object, err := crsvc.NewCrService(acctest.Provider.Meta().(*client.AliyunClient)).DescribeCrChartNamespace(namespaceID)
			if err != nil {
				return err
			}
			got, ok := object["AutoCreateRepo"].(bool)
			if !ok {
				return fmt.Errorf("GetChartNamespace AutoCreateRepo has type %T", object["AutoCreateRepo"])
			}
			if got != want {
				return fmt.Errorf("GetChartNamespace AutoCreateRepo = %t, want %t", got, want)
			}
			return nil
		}
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id": "${data.alicloud_cr_ee_instances.default.ids.0}",
				}),
				ExpectError: regexp.MustCompile("one of `chart_namespace_name,namespace_name`\\s+must\\s+be\\s+specified"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"chart_namespace_name": name,
					"namespace_name":       name,
				}),
				ExpectError: regexp.MustCompile(`conflicts with`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"namespace_name":   acctest.REMOVEKEY,
					"auto_create_repo": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"chart_namespace_name": name,
						"namespace_name":       name,
						"instance_id":          acctest.CHECKSET,
						"resource_group_id":    acctest.CHECKSET,
						"auto_create_repo":     "true",
					}),
					checkNamespaceID,
					checkRemoteAutoCreateRepo(true),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_create_repo": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_create_repo": "true",
					}),
					checkNamespaceID,
					checkRemoteAutoCreateRepo(true),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_create_repo":  acctest.REMOVEKEY,
					"default_repo_type": "PUBLIC",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_create_repo":  "true",
						"default_repo_type": "PUBLIC",
					}),
					checkNamespaceID,
					checkRemoteAutoCreateRepo(true),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_create_repo":  acctest.REMOVEKEY,
					"default_repo_type": "PRIVATE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_create_repo":  "true",
						"default_repo_type": "PRIVATE",
					}),
					checkNamespaceID,
					checkRemoteAutoCreateRepo(true),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_create_repo": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_create_repo": "false",
					}),
					checkNamespaceID,
					checkRemoteAutoCreateRepo(false),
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

var AlicloudCRChartNamespaceMap1 = map[string]string{
	"chart_namespace_name": acctest.CHECKSET,
	"namespace_name":       acctest.CHECKSET,
	"default_repo_type":    acctest.CHECKSET,
	"instance_id":          acctest.CHECKSET,
	"resource_group_id":    acctest.CHECKSET,
	"auto_create_repo":     acctest.CHECKSET,
}

func AlicloudCRChartNamespaceBasicDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_cr_ee_instances" "default" {}

`, name)
}
