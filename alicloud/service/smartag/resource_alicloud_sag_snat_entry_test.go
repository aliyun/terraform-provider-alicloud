package smartag_test

import (
	"fmt"
	"os"
	"testing"

	smartagsdk "github.com/aliyun/alibaba-cloud-sdk-go/services/smartag"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/smartag"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudSagSnatEntry_basic(t *testing.T) {
	var snat smartagsdk.SnatEntry
	resourceId := "alicloud_sag_snat_entry.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	serviceFunc := func() interface{} {
		return smartag.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &snat, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testSagSnatEntryName-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceSagSnatEntryDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.SmartagSupportedRegions)
			acctest.PreCheckWithEnvVariable(t, "SAG_INSTANCE_ID")
		},

		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"sag_id":     os.Getenv("SAG_INSTANCE_ID"),
					"cidr_block": "192.168.7.0/24",
					"snat_ip":    "192.0.0.2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sag_id":     os.Getenv("SAG_INSTANCE_ID"),
						"cidr_block": "192.168.7.0/24",
						"snat_ip":    "192.0.0.2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sag_id":     os.Getenv("SAG_INSTANCE_ID"),
					"cidr_block": "192.168.10.0/24",
					"snat_ip":    "192.169.0.2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sag_id":     os.Getenv("SAG_INSTANCE_ID"),
						"cidr_block": "192.168.10.0/24",
						"snat_ip":    "192.169.0.2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sag_id":     os.Getenv("SAG_INSTANCE_ID"),
					"cidr_block": "172.16.7.0/24",
					"snat_ip":    "128.0.0.2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sag_id":     os.Getenv("SAG_INSTANCE_ID"),
						"cidr_block": "172.16.7.0/24",
						"snat_ip":    "128.0.0.2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sag_id":     os.Getenv("SAG_INSTANCE_ID"),
					"cidr_block": "172.16.10.0/24",
					"snat_ip":    "172.32.0.2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sag_id":     os.Getenv("SAG_INSTANCE_ID"),
						"cidr_block": "172.16.10.0/24",
						"snat_ip":    "172.32.0.2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sag_id":     os.Getenv("SAG_INSTANCE_ID"),
					"cidr_block": "10.7.0.0/24",
					"snat_ip":    "1.0.0.2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sag_id":     os.Getenv("SAG_INSTANCE_ID"),
						"cidr_block": "10.7.0.0/24",
						"snat_ip":    "1.0.0.2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sag_id":     os.Getenv("SAG_INSTANCE_ID"),
					"cidr_block": "10.10.0.0/24",
					"snat_ip":    "11.0.0.2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sag_id":     os.Getenv("SAG_INSTANCE_ID"),
						"cidr_block": "10.10.0.0/24",
						"snat_ip":    "11.0.0.2",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudSagSnatEntry_multi(t *testing.T) {
	var snat smartagsdk.SnatEntry
	resourceId := "alicloud_sag_snat_entry.default.4"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	serviceFunc := func() interface{} {
		return smartag.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &snat, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testSagSnatEntryName-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceSagSnatEntryDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.SmartagSupportedRegions)
			acctest.PreCheckWithEnvVariable(t, "SAG_INSTANCE_ID")
		},

		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"sag_id":     os.Getenv("SAG_INSTANCE_ID"),
					"count":      "5",
					"cidr_block": fmt.Sprintf("192.168.%s.0/24", "${count.index}"),
					"snat_ip":    fmt.Sprintf("192.0.0.%s", "${count.index}"),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sag_id":     os.Getenv("SAG_INSTANCE_ID"),
						"cidr_block": "192.168.4.0/24",
						"snat_ip":    "192.0.0.4",
					}),
				),
			},
		},
	})
}

func resourceSagSnatEntryDependence(name string) string {
	return ""
}
