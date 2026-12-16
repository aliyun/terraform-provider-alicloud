package alb_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/alb"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudAlbLoadBalancer_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_load_balancer.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlbLoadBalancerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeAlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salb%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAlbLoadBalancerBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_edition":  "Basic",
					"address_type":           "Internet",
					"vpc_id":                 "${alicloud_vpc.default.id}",
					"address_allocated_mode": "Fixed",
					"load_balancer_billing_config": []map[string]interface{}{
						{
							"pay_type": "PayAsYouGo",
						},
					},
					"zone_mappings": []map[string]interface{}{
						{
							"vswitch_id": "${alicloud_vswitch.zone_a.id}",
							"zone_id":    "${alicloud_vswitch.zone_a.zone_id}",
						},
						{
							"vswitch_id": "${alicloud_vswitch.zone_b.id}",
							"zone_id":    "${alicloud_vswitch.zone_b.zone_id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_edition":          "Basic",
						"address_type":                   "Internet",
						"vpc_id":                         acctest.CHECKSET,
						"address_allocated_mode":         "Fixed",
						"load_balancer_billing_config.#": "1",
						"zone_mappings.#":                "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"deletion_protection_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deletion_protection_enabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"deletion_protection_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deletion_protection_enabled": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_edition": "Standard",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_edition": "Standard",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"address_type": "Intranet",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"address_type": "Intranet",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"deletion_protection_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deletion_protection_enabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"deletion_protection_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deletion_protection_enabled": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"modification_protection_config": []map[string]interface{}{
						{
							"status": "ConsoleProtection",
							"reason": name,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"modification_protection_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"modification_protection_config": []map[string]interface{}{
						{
							"status": "NonProtection",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"modification_protection_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"access_log_config": []map[string]interface{}{
						{
							"log_project": "${alicloud_log_store.default.project}",
							"log_store":   "${alicloud_log_store.default.name}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_log_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"access_log_config": []map[string]interface{}{
						{
							"log_project": "${alicloud_log_store.update.project}",
							"log_store":   "${alicloud_log_store.update.name}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_log_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"access_log_config": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_log_config.#": "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"access_log_config": []map[string]interface{}{
						{
							"log_project": "${alicloud_log_store.default.project}",
							"log_store":   "${alicloud_log_store.default.name}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_log_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_mappings": []map[string]interface{}{
						{
							"vswitch_id": "${alicloud_vswitch.zone_a.id}",
							"zone_id":    "${alicloud_vswitch.zone_a.zone_id}",
							"eip_type":   "Common",
						},
						{
							"vswitch_id": "${alicloud_vswitch.zone_c.id}",
							"zone_id":    "${alicloud_vswitch.zone_c.zone_id}",
							"eip_type":   "Common",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_mappings.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "LoadBalancer",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "LoadBalancer",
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

func TestAccAliCloudAlbLoadBalancer_basic0_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_load_balancer.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlbLoadBalancerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeAlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salb%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAlbLoadBalancerBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_edition":       "Basic",
					"address_type":                "Internet",
					"vpc_id":                      "${alicloud_vpc.default.id}",
					"address_allocated_mode":      "Fixed",
					"address_ip_version":          "IPv4",
					"bandwidth_package_id":        "${alicloud_common_bandwidth_package.default.id}",
					"resource_group_id":           "${data.alicloud_resource_manager_resource_groups.default.groups.1.id}",
					"load_balancer_name":          name,
					"deletion_protection_enabled": "false",
					"load_balancer_billing_config": []map[string]interface{}{
						{
							"pay_type": "PayAsYouGo",
						},
					},
					"modification_protection_config": []map[string]interface{}{
						{
							"status": "ConsoleProtection",
							"reason": name,
						},
					},
					"access_log_config": []map[string]interface{}{
						{
							"log_project": "${alicloud_log_store.default.project}",
							"log_store":   "${alicloud_log_store.default.name}",
						},
					},
					"zone_mappings": []map[string]interface{}{
						{
							"vswitch_id": "${alicloud_vswitch.zone_a.id}",
							"zone_id":    "${alicloud_vswitch.zone_a.zone_id}",
						},
						{
							"vswitch_id": "${alicloud_vswitch.zone_b.id}",
							"zone_id":    "${alicloud_vswitch.zone_b.zone_id}",
						},
					},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "LoadBalancer",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_edition":            "Basic",
						"address_type":                     "Internet",
						"vpc_id":                           acctest.CHECKSET,
						"address_allocated_mode":           "Fixed",
						"address_ip_version":               "IPv4",
						"bandwidth_package_id":             acctest.CHECKSET,
						"resource_group_id":                acctest.CHECKSET,
						"load_balancer_name":               name,
						"deletion_protection_enabled":      "false",
						"load_balancer_billing_config.#":   "1",
						"modification_protection_config.#": "1",
						"access_log_config.#":              "1",
						"zone_mappings.#":                  "2",
						"tags.%":                           "2",
						"tags.Created":                     "TF",
						"tags.For":                         "LoadBalancer",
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

func TestAccAliCloudAlbLoadBalancer_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_load_balancer.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlbLoadBalancerMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeAlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salb%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAlbLoadBalancerBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_edition":  "Basic",
					"address_type":           "Internet",
					"vpc_id":                 "${alicloud_vpc_ipv6_gateway.default.vpc_id}",
					"address_allocated_mode": "Fixed",
					"address_ip_version":     "DualStack",
					"load_balancer_billing_config": []map[string]interface{}{
						{
							"pay_type": "PayAsYouGo",
						},
					},
					"zone_mappings": []map[string]interface{}{
						{
							"vswitch_id":       "${alicloud_vswitch.zone_a.id}",
							"zone_id":          "${alicloud_vswitch.zone_a.zone_id}",
							"eip_type":         "Common",
							"allocation_id":    "${alicloud_eip.zone_a.id}",
							"intranet_address": "192.168.10.1",
						},
						{
							"vswitch_id": "${alicloud_vswitch.zone_b.id}",
							"zone_id":    "${alicloud_vswitch.zone_b.zone_id}",
						},
					},
					"deletion_protection_config": []map[string]interface{}{
						{
							"enabled": "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_edition":          "Basic",
						"address_type":                   "Internet",
						"vpc_id":                         acctest.CHECKSET,
						"address_allocated_mode":         "Fixed",
						"address_ip_version":             "DualStack",
						"load_balancer_billing_config.#": "1",
						"zone_mappings.#":                "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"deletion_protection_config": []map[string]interface{}{
						{
							"enabled": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deletion_protection_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_mappings": []map[string]interface{}{
						{
							"vswitch_id":       "${alicloud_vswitch.zone_a.id}",
							"zone_id":          "${alicloud_vswitch.zone_a.zone_id}",
							"eip_type":         "Common",
							"allocation_id":    "${alicloud_eip.zone_a.id}",
							"intranet_address": "192.168.10.1",
						},
						{
							"vswitch_id":       "${alicloud_vswitch.zone_c.id}",
							"zone_id":          "${alicloud_vswitch.zone_c.zone_id}",
							"eip_type":         "Common",
							"allocation_id":    "${alicloud_eip.zone_c.id}",
							"intranet_address": "192.168.192.1",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_mappings.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_mappings": []map[string]interface{}{
						{
							"vswitch_id":       "${alicloud_vswitch.zone_b.id}",
							"zone_id":          "${alicloud_vswitch.zone_b.zone_id}",
							"eip_type":         "Common",
							"allocation_id":    "${alicloud_eip.zone_b.id}",
							"intranet_address": "192.168.176.169",
						},
						{
							"vswitch_id":       "${alicloud_vswitch.zone_a.id}",
							"zone_id":          "${alicloud_vswitch.zone_a.zone_id}",
							"eip_type":         "Common",
							"allocation_id":    "${alicloud_eip.zone_a.id}",
							"intranet_address": "192.168.10.1",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_mappings.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_edition": "Standard",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_edition": "Standard",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"address_type": "Intranet",
					"zone_mappings": []map[string]interface{}{
						{
							"vswitch_id":       "${alicloud_vswitch.zone_a.id}",
							"zone_id":          "${alicloud_vswitch.zone_a.zone_id}",
							"intranet_address": "192.168.10.1",
						},
						{
							"vswitch_id":       "${alicloud_vswitch.zone_c.id}",
							"zone_id":          "${alicloud_vswitch.zone_c.zone_id}",
							"intranet_address": "192.168.192.1",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"address_type": "Intranet",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"address_type": "Intranet",
					"zone_mappings": []map[string]interface{}{
						{
							"vswitch_id":       "${alicloud_vswitch.zone_a.id}",
							"zone_id":          "${alicloud_vswitch.zone_a.zone_id}",
							"intranet_address": "192.168.10.1",
						},
						{
							"vswitch_id": "${alicloud_vswitch.zone_b.id}",
							"zone_id":    "${alicloud_vswitch.zone_b.zone_id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"address_type": "Intranet",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_address_type": "Internet",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv6_address_type": "Internet",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_address_type": "Intranet",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv6_address_type": "Intranet",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"modification_protection_config": []map[string]interface{}{
						{
							"status": "ConsoleProtection",
							"reason": name,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"modification_protection_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"modification_protection_config": []map[string]interface{}{
						{
							"status": "NonProtection",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"modification_protection_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"access_log_config": []map[string]interface{}{
						{
							"log_project": "${alicloud_log_store.default.project}",
							"log_store":   "${alicloud_log_store.default.name}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_log_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"access_log_config": []map[string]interface{}{
						{
							"log_project": "${alicloud_log_store.update.project}",
							"log_store":   "${alicloud_log_store.update.name}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_log_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"access_log_config": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_log_config.#": "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"access_log_config": []map[string]interface{}{
						{
							"log_project": "${alicloud_log_store.default.project}",
							"log_store":   "${alicloud_log_store.default.name}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_log_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "LoadBalancer",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "LoadBalancer",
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

func TestAccAliCloudAlbLoadBalancer_basic1_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_load_balancer.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlbLoadBalancerMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeAlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salb%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAlbLoadBalancerBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_edition":       "Basic",
					"address_type":                "Internet",
					"vpc_id":                      "${alicloud_vpc_ipv6_gateway.default.vpc_id}",
					"address_allocated_mode":      "Fixed",
					"address_ip_version":          "DualStack",
					"ipv6_address_type":           "Internet",
					"bandwidth_package_id":        "${alicloud_common_bandwidth_package.default.id}",
					"resource_group_id":           "${data.alicloud_resource_manager_resource_groups.default.groups.1.id}",
					"load_balancer_name":          name,
					"deletion_protection_enabled": "false",
					"load_balancer_billing_config": []map[string]interface{}{
						{
							"pay_type": "PayAsYouGo",
						},
					},
					"modification_protection_config": []map[string]interface{}{
						{
							"status": "ConsoleProtection",
							"reason": name,
						},
					},
					"access_log_config": []map[string]interface{}{
						{
							"log_project": "${alicloud_log_store.default.project}",
							"log_store":   "${alicloud_log_store.default.name}",
						},
					},
					"zone_mappings": []map[string]interface{}{
						{
							"vswitch_id":       "${alicloud_vswitch.zone_a.id}",
							"zone_id":          "${alicloud_vswitch.zone_a.zone_id}",
							"eip_type":         "Common",
							"allocation_id":    "${alicloud_eip.zone_a.id}",
							"intranet_address": "192.168.10.1",
						},
						{
							"vswitch_id": "${alicloud_vswitch.zone_b.id}",
							"zone_id":    "${alicloud_vswitch.zone_b.zone_id}",
						},
					},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "LoadBalancer",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_edition":            "Basic",
						"address_type":                     "Internet",
						"vpc_id":                           acctest.CHECKSET,
						"address_allocated_mode":           "Fixed",
						"address_ip_version":               "DualStack",
						"ipv6_address_type":                "Internet",
						"bandwidth_package_id":             acctest.CHECKSET,
						"resource_group_id":                acctest.CHECKSET,
						"load_balancer_name":               name,
						"deletion_protection_enabled":      "false",
						"load_balancer_billing_config.#":   "1",
						"modification_protection_config.#": "1",
						"access_log_config.#":              "1",
						"zone_mappings.#":                  "2",
						"tags.%":                           "2",
						"tags.Created":                     "TF",
						"tags.For":                         "LoadBalancer",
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

func TestAccAliCloudAlbLoadBalancer_basic2(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_load_balancer.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlbLoadBalancerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeAlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salb%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAlbLoadBalancerBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_edition":  "StandardWithWaf",
					"address_type":           "Internet",
					"vpc_id":                 "${alicloud_vpc.default.id}",
					"address_allocated_mode": "Fixed",
					"load_balancer_billing_config": []map[string]interface{}{
						{
							"pay_type": "PayAsYouGo",
						},
					},
					"zone_mappings": []map[string]interface{}{
						{
							"vswitch_id": "${alicloud_vswitch.zone_a.id}",
							"zone_id":    "${alicloud_vswitch.zone_a.zone_id}",
						},
						{
							"vswitch_id": "${alicloud_vswitch.zone_b.id}",
							"zone_id":    "${alicloud_vswitch.zone_b.zone_id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_edition":          "StandardWithWaf",
						"address_type":                   "Internet",
						"vpc_id":                         acctest.CHECKSET,
						"address_allocated_mode":         "Fixed",
						"load_balancer_billing_config.#": "1",
						"zone_mappings.#":                "2",
					}),
				),
			},
			{
				ResourceName: resourceId,
				// intranet_address_hc_status is populated asynchronously after
				// creation: the apply-time state may still hold an empty value
				// while the import-time read already reports "Healthy".
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"zone_mappings.0.load_balancer_addresses.0.intranet_address_hc_status", "zone_mappings.1.load_balancer_addresses.0.intranet_address_hc_status"},
			},
		},
	})
}

func TestAccAliCloudAlbLoadBalancer_editionUpgrade(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_load_balancer.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlbLoadBalancerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeAlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salb%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAlbLoadBalancerBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_edition":  "Standard",
					"address_type":           "Internet",
					"vpc_id":                 "${alicloud_vpc.default.id}",
					"address_allocated_mode": "Fixed",
					"load_balancer_billing_config": []map[string]interface{}{
						{
							"pay_type": "PayAsYouGo",
						},
					},
					"zone_mappings": []map[string]interface{}{
						{
							"vswitch_id": "${alicloud_vswitch.zone_a.id}",
							"zone_id":    "${alicloud_vswitch.zone_a.zone_id}",
						},
						{
							"vswitch_id": "${alicloud_vswitch.zone_b.id}",
							"zone_id":    "${alicloud_vswitch.zone_b.zone_id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_edition":          "Standard",
						"address_type":                   "Internet",
						"vpc_id":                         acctest.CHECKSET,
						"address_allocated_mode":         "Fixed",
						"load_balancer_billing_config.#": "1",
						"zone_mappings.#":                "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"zone_mappings.0.load_balancer_addresses.0.intranet_address_hc_status", "zone_mappings.1.load_balancer_addresses.0.intranet_address_hc_status"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_edition": "StandardWithWaf",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_edition": "StandardWithWaf",
						"address_type":          "Internet",
						"vpc_id":                acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"zone_mappings.0.load_balancer_addresses.0.intranet_address_hc_status", "zone_mappings.1.load_balancer_addresses.0.intranet_address_hc_status"},
			},
		},
	})
}

var AliCloudAlbLoadBalancerMap0 = map[string]string{
	"address_ip_version": acctest.CHECKSET,
	"resource_group_id":  acctest.CHECKSET,
	"dns_name":           acctest.CHECKSET,
	"status":             acctest.CHECKSET,
	"create_time":        acctest.CHECKSET,
}

var AliCloudAlbLoadBalancerMap1 = map[string]string{
	"address_ip_version": acctest.CHECKSET,
	"ipv6_address_type":  acctest.CHECKSET,
	"resource_group_id":  acctest.CHECKSET,
	"dns_name":           acctest.CHECKSET,
	"status":             acctest.CHECKSET,
	"create_time":        acctest.CHECKSET,
}

func AliCloudAlbLoadBalancerBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_resource_manager_resource_groups" "default" {
	}

	data "alicloud_alb_zones" "default" {
	}

	resource "alicloud_vpc" "default" {
  		vpc_name   = var.name
  		cidr_block = "192.168.0.0/16"
	}

	resource "alicloud_vswitch" "zone_a" {
  		vswitch_name = var.name
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = "192.168.0.0/18"
  		zone_id      = data.alicloud_alb_zones.default.zones.0.id
	}

	resource "alicloud_vswitch" "zone_b" {
  		vswitch_name = var.name
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = "192.168.128.0/18"
  		zone_id      = data.alicloud_alb_zones.default.zones.1.id
	}

	resource "alicloud_vswitch" "zone_c" {
  		vswitch_name = var.name
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = "192.168.192.0/18"
  		zone_id      = data.alicloud_alb_zones.default.zones.2.id
	}

	resource "alicloud_common_bandwidth_package" "default" {
  		bandwidth            = 1000
  		internet_charge_type = "PayByBandwidth"
	}

	resource "alicloud_log_project" "default" {
  		name = var.name
	}

	resource "alicloud_log_store" "default" {
  		project = alicloud_log_project.default.name
  		name    = var.name
	}

	resource "alicloud_log_project" "update" {
  		name = "${var.name}-update"
	}

	resource "alicloud_log_store" "update" {
  		project = alicloud_log_project.update.name
  		name    = "${var.name}-update"
	}
`, name)
}

func AliCloudAlbLoadBalancerBasicDependence1(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_resource_manager_resource_groups" "default" {
	}

	data "alicloud_alb_zones" "default" {
	}

	resource "alicloud_vpc" "default" {
  		vpc_name    = var.name
  		cidr_block  = "192.168.0.0/16"
  		enable_ipv6 = "true"
	}

	resource "alicloud_eip" "zone_a" {
	  bandwidth            = "10"
	  internet_charge_type = "PayByTraffic"
	}

	resource "alicloud_eip" "zone_b" {
	  bandwidth            = "10"
	  internet_charge_type = "PayByTraffic"
	}

	resource "alicloud_eip" "zone_c" {
	  bandwidth            = "10"
	  internet_charge_type = "PayByTraffic"
	}

	resource "alicloud_eipanycast_anycast_eip_address" "zone_c" {
	  bandwidth                = 200
	  service_location         = "international"
	  internet_charge_type     = "PayByTraffic"
	  payment_type             = "PayAsYouGo"
	}

	resource "alicloud_vswitch" "zone_a" {
  		vswitch_name         = var.name
  		vpc_id               = alicloud_vpc.default.id
  		cidr_block           = "192.168.0.0/18"
  		zone_id              = data.alicloud_alb_zones.default.zones.0.id
  		ipv6_cidr_block_mask = "6"
	}

	resource "alicloud_vswitch" "zone_b" {
  		vswitch_name         = var.name
  		vpc_id               = alicloud_vpc.default.id
  		cidr_block           = "192.168.128.0/18"
  		zone_id              = data.alicloud_alb_zones.default.zones.1.id
  		ipv6_cidr_block_mask = "8"
	}

	resource "alicloud_vswitch" "zone_c" {
  		vswitch_name         = var.name
  		vpc_id               = alicloud_vpc.default.id
  		cidr_block           = "192.168.192.0/24"
  		zone_id              = data.alicloud_alb_zones.default.zones.2.id
  		ipv6_cidr_block_mask = "18"
	}

	resource "alicloud_vpc_ipv6_gateway" "default" {
  		ipv6_gateway_name = var.name
  		vpc_id            = alicloud_vpc.default.id
	}

	resource "alicloud_common_bandwidth_package" "default" {
  		bandwidth            = 1000
  		internet_charge_type = "PayByBandwidth"
	}

	resource "alicloud_log_project" "default" {
  		name = var.name
	}

	resource "alicloud_log_store" "default" {
  		project = alicloud_log_project.default.name
  		name    = var.name
	}

	resource "alicloud_log_project" "update" {
  		name = "${var.name}-update"
	}

	resource "alicloud_log_store" "update" {
  		project = alicloud_log_project.update.name
  		name    = "${var.name}-update"
	}
`, name)
}

func TestAccAliCloudAlbLoadBalancer_completeBandwidthPackageIndependent(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_load_balancer.default"
	attachmentResourceId := "alicloud_alb_load_balancer_common_bandwidth_package_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlbLoadBalancerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeAlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salb%d", acctest.DefaultRegionToTest, rand)
	testAccConfigWithAttachment := acctest.ResourceTestAccConfig(resourceId, name, bandwidthPackageIndependentDependenceWithAttachment)
	testAccConfigWithoutAttachment := acctest.ResourceTestAccConfig(resourceId, name, bandwidthPackageIndependentDependence)

	var loadBalancerId, defaultBandwidthPackageId string
	captureIds := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		loadBalancerId = rs.Primary.ID
		bandwidthPackageRs, ok := s.RootModule().Resources["alicloud_common_bandwidth_package.default"]
		if !ok {
			return fmt.Errorf("not found: alicloud_common_bandwidth_package.default")
		}
		defaultBandwidthPackageId = bandwidthPackageRs.Primary.ID
		return nil
	}
	checkLoadBalancerNotReplaced := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.ID != loadBalancerId {
			return fmt.Errorf("expected alicloud_alb_load_balancer to keep ID %s, got %s", loadBalancerId, rs.Primary.ID)
		}
		return nil
	}
	checkLoadBalancerReplaced := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.ID == loadBalancerId {
			return fmt.Errorf("expected alicloud_alb_load_balancer to be replaced, ID stayed %s", loadBalancerId)
		}
		loadBalancerId = rs.Primary.ID
		return nil
	}
	checkAttachmentRemoved := func(s *terraform.State) error {
		if _, ok := s.RootModule().Resources[attachmentResourceId]; ok {
			return fmt.Errorf("expected %s to be removed from state", attachmentResourceId)
		}
		return nil
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// AC1: create an ALB and bind a shared bandwidth package independently.
				Config: testAccConfigWithAttachment(map[string]interface{}{
					"load_balancer_edition":  "Basic",
					"address_type":           "Internet",
					"vpc_id":                 "${alicloud_vpc.default.id}",
					"address_allocated_mode": "Fixed",
					"load_balancer_name":     name,
					"load_balancer_billing_config": []map[string]interface{}{
						{
							"pay_type": "PayAsYouGo",
						},
					},
					"zone_mappings": []map[string]interface{}{
						{
							"vswitch_id": "${alicloud_vswitch.zone_a.id}",
							"zone_id":    "${alicloud_vswitch.zone_a.zone_id}",
						},
						{
							"vswitch_id": "${alicloud_vswitch.zone_b.id}",
							"zone_id":    "${alicloud_vswitch.zone_b.zone_id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					captureIds,
					resource.TestCheckResourceAttrPair(attachmentResourceId, "load_balancer_id", resourceId, "id"),
					resource.TestCheckResourceAttrPair(attachmentResourceId, "bandwidth_package_id", "alicloud_common_bandwidth_package.default", "id"),
					checkLoadBalancerBandwidthPackageId(&loadBalancerId, &defaultBandwidthPackageId),
				),
			},
			{
				// AC1: refresh reads the independently bound bandwidth package into state without a replacement plan.
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					checkLoadBalancerBandwidthPackageId(&loadBalancerId, &defaultBandwidthPackageId),
					resource.TestCheckResourceAttrPair(resourceId, "bandwidth_package_id", "alicloud_common_bandwidth_package.default", "id"),
					resource.TestCheckResourceAttrPair(attachmentResourceId, "load_balancer_id", resourceId, "id"),
					resource.TestCheckResourceAttrPair(attachmentResourceId, "bandwidth_package_id", "alicloud_common_bandwidth_package.default", "id"),
				),
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				// AC6: importing the ALB produces the same state as the refreshed independent binding.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      attachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// AC6: planning against the imported ALB with independent attachment is a no-op.
				Config: testAccConfigWithAttachment(map[string]interface{}{
					"load_balancer_name": name,
				}),
				ResourceName:       resourceId,
				ImportState:        true,
				ImportStateKind:    resource.ImportBlockWithID,
				ExpectNonEmptyPlan: false,
			},
			{
				// AC4: replacing the ALB for another ForceNew attribute keeps the independent binding without inline creation.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: testAccConfigWithAttachment(map[string]interface{}{
					"vpc_id": "${alicloud_vpc.second.id}",
					"zone_mappings": []map[string]interface{}{
						{
							"vswitch_id": "${alicloud_vswitch.second_a.id}",
							"zone_id":    "${alicloud_vswitch.second_a.zone_id}",
						},
						{
							"vswitch_id": "${alicloud_vswitch.second_b.id}",
							"zone_id":    "${alicloud_vswitch.second_b.zone_id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					checkLoadBalancerReplaced,
					resource.TestCheckResourceAttrPair(attachmentResourceId, "load_balancer_id", resourceId, "id"),
					resource.TestCheckResourceAttrPair(attachmentResourceId, "bandwidth_package_id", "alicloud_common_bandwidth_package.default", "id"),
					checkLoadBalancerBandwidthPackageId(&loadBalancerId, &defaultBandwidthPackageId),
				),
			},
			{
				// Refresh after replacement reads the independently bound bandwidth package back into state.
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					checkLoadBalancerNotReplaced,
					checkLoadBalancerBandwidthPackageId(&loadBalancerId, &defaultBandwidthPackageId),
					resource.TestCheckResourceAttrPair(resourceId, "bandwidth_package_id", "alicloud_common_bandwidth_package.default", "id"),
					resource.TestCheckResourceAttrPair(attachmentResourceId, "load_balancer_id", resourceId, "id"),
					resource.TestCheckResourceAttrPair(attachmentResourceId, "bandwidth_package_id", "alicloud_common_bandwidth_package.default", "id"),
				),
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      attachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// AC5: destroying the attachment detaches the bandwidth package and leaves the ALB in place.
				Config: testAccConfigWithoutAttachment(map[string]interface{}{
					"load_balancer_edition":  "Basic",
					"address_type":           "Internet",
					"vpc_id":                 "${alicloud_vpc.second.id}",
					"address_allocated_mode": "Fixed",
					"load_balancer_name":     name,
					"load_balancer_billing_config": []map[string]interface{}{
						{
							"pay_type": "PayAsYouGo",
						},
					},
					"zone_mappings": []map[string]interface{}{
						{
							"vswitch_id": "${alicloud_vswitch.second_a.id}",
							"zone_id":    "${alicloud_vswitch.second_a.zone_id}",
						},
						{
							"vswitch_id": "${alicloud_vswitch.second_b.id}",
							"zone_id":    "${alicloud_vswitch.second_b.zone_id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					checkLoadBalancerNotReplaced,
					checkAttachmentRemoved,
					checkLoadBalancerBandwidthPackageId(&loadBalancerId, nil),
				),
			},
			{
				// AC5: refresh after detaching clears the read-back bandwidth package from state without a plan diff.
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					checkLoadBalancerNotReplaced,
					checkAttachmentRemoved,
					checkLoadBalancerBandwidthPackageId(&loadBalancerId, nil),
					checkLoadBalancerBandwidthPackageStateCleared(resourceId),
				),
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudAlbLoadBalancer_completeBandwidthPackageInline(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_load_balancer.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlbLoadBalancerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeAlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salb%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, bandwidthPackageInlineDependence)

	var loadBalancerId, defaultBandwidthPackageId, secondBandwidthPackageId string
	captureIds := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		loadBalancerId = rs.Primary.ID
		bandwidthPackageRs, ok := s.RootModule().Resources["alicloud_common_bandwidth_package.default"]
		if !ok {
			return fmt.Errorf("not found: alicloud_common_bandwidth_package.default")
		}
		defaultBandwidthPackageId = bandwidthPackageRs.Primary.ID
		secondBandwidthPackageRs, ok := s.RootModule().Resources["alicloud_common_bandwidth_package.second"]
		if !ok {
			return fmt.Errorf("not found: alicloud_common_bandwidth_package.second")
		}
		secondBandwidthPackageId = secondBandwidthPackageRs.Primary.ID
		return nil
	}
	checkLoadBalancerNotReplaced := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.ID != loadBalancerId {
			return fmt.Errorf("expected alicloud_alb_load_balancer to keep ID %s, got %s", loadBalancerId, rs.Primary.ID)
		}
		return nil
	}
	checkLoadBalancerReplaced := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.ID == loadBalancerId {
			return fmt.Errorf("expected alicloud_alb_load_balancer to be replaced, ID stayed %s", loadBalancerId)
		}
		loadBalancerId = rs.Primary.ID
		return nil
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// AC2: an inline bandwidth package is created, read back and converges.
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_edition":  "Basic",
					"address_type":           "Internet",
					"vpc_id":                 "${alicloud_vpc.default.id}",
					"address_allocated_mode": "Fixed",
					"load_balancer_name":     name,
					"bandwidth_package_id":   "${alicloud_common_bandwidth_package.default.id}",
					"load_balancer_billing_config": []map[string]interface{}{
						{
							"pay_type": "PayAsYouGo",
						},
					},
					"zone_mappings": []map[string]interface{}{
						{
							"vswitch_id": "${alicloud_vswitch.zone_a.id}",
							"zone_id":    "${alicloud_vswitch.zone_a.zone_id}",
						},
						{
							"vswitch_id": "${alicloud_vswitch.zone_b.id}",
							"zone_id":    "${alicloud_vswitch.zone_b.zone_id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					captureIds,
					resource.TestCheckResourceAttrPair(resourceId, "bandwidth_package_id", "alicloud_common_bandwidth_package.default", "id"),
					checkLoadBalancerBandwidthPackageId(&loadBalancerId, &defaultBandwidthPackageId),
				),
			},
			{
				// AC6: importing the inline bound ALB produces the applied state.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// AC6: declaring the imported bandwidth package ID plans a no-op.
				Config: testAccConfig(map[string]interface{}{
					"bandwidth_package_id": "${alicloud_common_bandwidth_package.default.id}",
				}),
				ResourceName:       resourceId,
				ImportState:        true,
				ImportStateKind:    resource.ImportBlockWithID,
				ExpectNonEmptyPlan: false,
			},
			{
				// AC4: changing the declared bandwidth package keeps the ForceNew replacement behavior.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"bandwidth_package_id": "${alicloud_common_bandwidth_package.second.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					checkLoadBalancerReplaced,
					resource.TestCheckResourceAttrPair(resourceId, "bandwidth_package_id", "alicloud_common_bandwidth_package.second", "id"),
					checkLoadBalancerBandwidthPackageId(&loadBalancerId, &secondBandwidthPackageId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// AC5 (disclosed): removing bandwidth_package_id keeps the binding and does not replace the ALB.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"bandwidth_package_id": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					checkLoadBalancerNotReplaced,
					resource.TestCheckResourceAttrPair(resourceId, "bandwidth_package_id", "alicloud_common_bandwidth_package.second", "id"),
					checkLoadBalancerBandwidthPackageId(&loadBalancerId, &secondBandwidthPackageId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Re-declaring the value already present in state is a no-op.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"bandwidth_package_id": "${alicloud_common_bandwidth_package.second.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					checkLoadBalancerNotReplaced,
					resource.TestCheckResourceAttrPair(resourceId, "bandwidth_package_id", "alicloud_common_bandwidth_package.second", "id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// AC7: an out-of-band detach is still surfaced as a real ForceNew replacement plan.
				PreConfig: func() {
					testAccDetachLoadBalancerBandwidthPackage(t, loadBalancerId, secondBandwidthPackageId)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_name": name,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func bandwidthPackageIndependentDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_alb_zones" "default" {
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "zone_a" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.0.0/18"
  zone_id      = data.alicloud_alb_zones.default.zones.0.id
}

resource "alicloud_vswitch" "zone_b" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.128.0/18"
  zone_id      = data.alicloud_alb_zones.default.zones.1.id
}

resource "alicloud_common_bandwidth_package" "default" {
  bandwidth            = "2"
  internet_charge_type = "PayByBandwidth"
}

resource "alicloud_vpc" "second" {
  vpc_name   = "${var.name}-second"
  cidr_block = "10.10.0.0/16"
}

resource "alicloud_vswitch" "second_a" {
  vswitch_name = "${var.name}-second-a"
  vpc_id       = alicloud_vpc.second.id
  cidr_block   = "10.10.0.0/18"
  zone_id      = data.alicloud_alb_zones.default.zones.0.id
}

resource "alicloud_vswitch" "second_b" {
  vswitch_name = "${var.name}-second-b"
  vpc_id       = alicloud_vpc.second.id
  cidr_block   = "10.10.128.0/18"
  zone_id      = data.alicloud_alb_zones.default.zones.1.id
}
`, name)
}

func bandwidthPackageIndependentDependenceWithAttachment(name string) string {
	return bandwidthPackageIndependentDependence(name) + `
resource "alicloud_alb_load_balancer_common_bandwidth_package_attachment" "default" {
  bandwidth_package_id = alicloud_common_bandwidth_package.default.id
  load_balancer_id     = alicloud_alb_load_balancer.default.id
}
`
}

func bandwidthPackageInlineDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_alb_zones" "default" {
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "zone_a" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.0.0/18"
  zone_id      = data.alicloud_alb_zones.default.zones.0.id
}

resource "alicloud_vswitch" "zone_b" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.128.0/18"
  zone_id      = data.alicloud_alb_zones.default.zones.1.id
}

resource "alicloud_common_bandwidth_package" "default" {
  bandwidth            = "2"
  internet_charge_type = "PayByBandwidth"
}

resource "alicloud_common_bandwidth_package" "second" {
  bandwidth            = "2"
  internet_charge_type = "PayByBandwidth"
}
`, name)
}

func checkLoadBalancerBandwidthPackageId(loadBalancerId *string, expectedBandwidthPackageId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		expected := ""
		if expectedBandwidthPackageId != nil {
			expected = *expectedBandwidthPackageId
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		albService := alb.NewAlbService(client)
		deadline := time.Now().Add(time.Minute)
		var last interface{}
		for {
			object, err := albService.DescribeAlbLoadBalancer(*loadBalancerId)
			if err == nil {
				actual := ""
				if v, ok := object["BandwidthPackageId"]; ok && v != nil {
					actual = fmt.Sprint(v)
				}
				last = object["BandwidthPackageId"]
				if actual == expected {
					return nil
				}
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("expected ALB %s bandwidth_package_id %q, got %v", *loadBalancerId, expected, last)
			}
			time.Sleep(3 * time.Second)
		}
	}
}

func checkLoadBalancerBandwidthPackageStateCleared(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if v, ok := rs.Primary.Attributes["bandwidth_package_id"]; ok && v != "" {
			return fmt.Errorf("expected bandwidth_package_id to be cleared in state, got %q", v)
		}
		return nil
	}
}

func testAccDetachLoadBalancerBandwidthPackage(t *testing.T, loadBalancerId, bandwidthPackageId string) {
	t.Helper()
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	request := map[string]interface{}{
		"LoadBalancerId":     loadBalancerId,
		"BandwidthPackageId": bandwidthPackageId,
		"RegionId":           client.RegionId,
	}
	if _, err := client.RpcPost("Alb", "2020-06-16", "DetachCommonBandwidthPackageFromLoadBalancer", nil, request, true); err != nil {
		t.Fatalf("failed to detach bandwidth package %s from ALB %s: %s", bandwidthPackageId, loadBalancerId, err)
	}
	albService := alb.NewAlbService(client)
	deadline := time.Now().Add(3 * time.Minute)
	for {
		object, err := albService.DescribeAlbLoadBalancer(loadBalancerId)
		if err == nil {
			bandwidthPackageIdRaw, ok := object["BandwidthPackageId"]
			detached := !ok || bandwidthPackageIdRaw == nil || fmt.Sprint(bandwidthPackageIdRaw) == ""
			if detached && fmt.Sprint(object["LoadBalancerStatus"]) == "Active" {
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for bandwidth package %s to detach from ALB %s", bandwidthPackageId, loadBalancerId)
		}
		time.Sleep(3 * time.Second)
	}
}

func TestUnitAliCloudAlbLoadBalancerUnknownBandwidthPackageId(t *testing.T) {
	resourceSchema := alb.ResourceLoadBalancer()
	diff := &sdkterraform.InstanceDiff{
		RawConfig: cty.ObjectVal(map[string]cty.Value{
			"bandwidth_package_id": cty.UnknownVal(cty.String),
		}),
	}
	d, err := schema.InternalMap(resourceSchema.Schema).Data(nil, diff)
	if err != nil {
		t.Fatalf("failed to build resource data: %v", err)
	}
	err = resourceSchema.Create(d, &connectivity.AliyunClient{})
	if err == nil || !strings.Contains(err.Error(), "bandwidth_package_id is still unknown at apply time") {
		t.Fatalf("expected unknown bandwidth_package_id create error, got %v", err)
	}
}
