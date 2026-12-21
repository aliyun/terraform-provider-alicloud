package alb_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/alb"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/eip"
	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The ALB API omits EipType for Intranet instances; Read must keep the zone and
// address level eip_type empty instead of synthesizing a prior or default value.
func testAccCheckAliCloudAlbLoadBalancerIntranetZoneEipTypeEmpty(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("can't find resource %s", resourceId)
		}
		zoneIDs := map[string]string{}
		eipTypes := map[string]string{}
		nested := map[string]map[string]string{}
		for key, value := range rs.Primary.Attributes {
			if !strings.HasPrefix(key, "zone_mappings.") {
				continue
			}
			parts := strings.Split(key, ".")
			switch {
			case len(parts) == 3 && parts[2] == "zone_id":
				zoneIDs[parts[1]] = value
			case len(parts) == 3 && parts[2] == "eip_type":
				eipTypes[parts[1]] = value
			case len(parts) == 5 && parts[2] == "load_balancer_addresses" && parts[4] == "eip_type":
				if nested[parts[1]] == nil {
					nested[parts[1]] = map[string]string{}
				}
				nested[parts[1]][parts[3]] = value
			}
		}
		if len(zoneIDs) == 0 {
			return fmt.Errorf("%s: no zone_mappings elements in state", resourceId)
		}
		for idx, zoneID := range zoneIDs {
			if zoneID == "" {
				return fmt.Errorf("%s zone_mappings.%s: zone_id is empty", resourceId, idx)
			}
			if v := eipTypes[idx]; v != "" {
				return fmt.Errorf("%s zone_mappings.%s (%s): eip_type = %q, want empty", resourceId, idx, zoneID, v)
			}
			addresses, ok := nested[idx]
			if !ok || len(addresses) == 0 {
				return fmt.Errorf("%s zone_mappings.%s (%s): no load_balancer_addresses eip_type in state", resourceId, idx, zoneID)
			}
			for addrIdx, v := range addresses {
				if v != "" {
					return fmt.Errorf("%s zone_mappings.%s (%s): load_balancer_addresses.%s.eip_type = %q, want empty", resourceId, idx, zoneID, addrIdx, v)
				}
			}
		}
		return nil
	}
}

// Read must project eip_type from the GetLoadBalancerAttribute response for both
// levels, so the zone_mappings element and its first nested address always agree.
func testAccCheckAliCloudAlbLoadBalancerZoneEipTypeConsistent(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("can't find resource %s", resourceId)
		}
		parents := map[string]string{}
		nested := map[string]string{}
		zoneIDs := map[string]string{}
		for key, value := range rs.Primary.Attributes {
			if !strings.HasPrefix(key, "zone_mappings.") {
				continue
			}
			parts := strings.Split(key, ".")
			switch {
			case len(parts) == 3 && parts[2] == "eip_type":
				parents[parts[1]] = value
			case len(parts) == 3 && parts[2] == "zone_id":
				zoneIDs[parts[1]] = value
			case len(parts) == 5 && parts[2] == "load_balancer_addresses" && parts[3] == "0" && parts[4] == "eip_type":
				nested[parts[1]] = value
			}
		}
		if len(zoneIDs) == 0 {
			return fmt.Errorf("%s: no zone_mappings elements in state", resourceId)
		}
		for idx, zoneID := range zoneIDs {
			parent := parents[idx]
			child, ok := nested[idx]
			if !ok {
				return fmt.Errorf("%s zone_mappings.%s (%s): load_balancer_addresses.0.eip_type missing", resourceId, idx, zoneID)
			}
			if parent != child {
				return fmt.Errorf("%s zone_mappings.%s (%s): eip_type %q != load_balancer_addresses.0.eip_type %q", resourceId, idx, zoneID, parent, child)
			}
		}
		return nil
	}
}

func TestAccAliCloudAlbLoadBalancer_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_load_balancer.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlbLoadBalancerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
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
					testAccCheckAliCloudAlbLoadBalancerZoneEipTypeConsistent(resourceId),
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
					testAccCheckAliCloudAlbLoadBalancerZoneEipTypeConsistent(resourceId),
					testAccCheckAliCloudAlbLoadBalancerIntranetZoneEipTypeEmpty(resourceId),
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
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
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
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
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
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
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
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salb%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAlbLoadBalancerBasicDependence0)
	var priorAttributes map[string]string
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
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			{
				ResourceName: resourceId,
				// intranet_address_hc_status is populated asynchronously after
				// creation: the apply-time state may still hold an empty value
				// while the import-time read already reports "Healthy".
				ImportState:      true,
				ImportStateCheck: testAccCheckAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
			},
		},
	})
}

func TestAccAliCloudAlbLoadBalancer_editionUpgrade(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_load_balancer.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlbLoadBalancerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salb%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAlbLoadBalancerBasicDependence0)
	var priorAttributes map[string]string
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
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			{
				ResourceName:     resourceId,
				ImportState:      true,
				ImportStateCheck: testAccCheckAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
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
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			{
				ResourceName:     resourceId,
				ImportState:      true,
				ImportStateCheck: testAccCheckAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
			},
		},
	})
}

func testAccCheckAliCloudAlbLoadBalancerZoneMappingsVSwitches(resourceId string, vswitchRefs ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("can't find resource %s", resourceId)
		}
		expected := map[string]bool{}
		for _, ref := range vswitchRefs {
			vsw, ok := s.RootModule().Resources[ref]
			if !ok {
				return fmt.Errorf("can't find vswitch %s", ref)
			}
			expected[vsw.Primary.ID] = true
		}
		got := map[string]bool{}
		for key, value := range rs.Primary.Attributes {
			if !strings.HasPrefix(key, "zone_mappings.") {
				continue
			}
			parts := strings.Split(key, ".")
			if len(parts) == 3 && parts[2] == "vswitch_id" {
				got[value] = true
			}
		}
		if len(got) != len(expected) {
			return fmt.Errorf("%s: zone_mappings vswitch ids = %v, want %v", resourceId, got, expected)
		}
		for id := range expected {
			if !got[id] {
				return fmt.Errorf("%s: zone_mappings missing vswitch id %s (got %v)", resourceId, id, got)
			}
		}
		return nil
	}
}

func testAccAliCloudAlbLoadBalancerZoneMappingBlock(zoneID, vswitchID, intranetAddress string) string {
	optional := ""
	if intranetAddress != "" {
		optional = fmt.Sprintf("\n    intranet_address = %q", intranetAddress)
	}
	return fmt.Sprintf(`
  zone_mappings {
    zone_id    = %s
    vswitch_id = %s%s
  }`, zoneID, vswitchID, optional)
}

func testAccAliCloudAlbLoadBalancerZoneMappingsBlocks(pairs ...[2]string) string {
	var b strings.Builder
	for _, pair := range pairs {
		b.WriteString(testAccAliCloudAlbLoadBalancerZoneMappingBlock(pair[0], pair[1], ""))
	}
	return b.String()
}

func testAccAliCloudAlbLoadBalancerZoneMappingAttrValue(s *terraform.State, resourceId, vswitchRef, attribute string) (string, error) {
	rs, ok := s.RootModule().Resources[resourceId]
	if !ok || rs.Primary == nil {
		return "", fmt.Errorf("can't find resource %s", resourceId)
	}
	vsw, ok := s.RootModule().Resources[vswitchRef]
	if !ok || vsw.Primary == nil {
		return "", fmt.Errorf("can't find vswitch %s", vswitchRef)
	}
	for key, value := range rs.Primary.Attributes {
		if !strings.HasPrefix(key, "zone_mappings.") || !strings.HasSuffix(key, ".vswitch_id") || value != vsw.Primary.ID {
			continue
		}
		prefix := strings.TrimSuffix(key, ".vswitch_id")
		return rs.Primary.Attributes[prefix+"."+attribute], nil
	}
	return "", fmt.Errorf("%s has no zone mapping for %s (%s)", resourceId, vswitchRef, vsw.Primary.ID)
}

func testAccCheckAliCloudAlbLoadBalancerZoneMappingAttr(resourceId, vswitchRef, attribute, expected string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		got, err := testAccAliCloudAlbLoadBalancerZoneMappingAttrValue(s, resourceId, vswitchRef, attribute)
		if err != nil {
			return err
		}
		if got != expected {
			return fmt.Errorf("%s %s for %s = %q, want %q", resourceId, attribute, vswitchRef, got, expected)
		}
		return nil
	}
}

var testAccAliCloudAlbLoadBalancerImportAsyncLeaf = regexp.MustCompile(`^zone_mappings\.\d+\.load_balancer_addresses\.\d+\.intranet_address_hc_status$`)

func testAccAliCloudAlbLoadBalancerImportAttributes(attributes map[string]string) map[string]string {
	normalized := make(map[string]string)
	for key, value := range attributes {
		if key == "id" || (value == "0" && (strings.HasSuffix(key, ".#") || strings.HasSuffix(key, ".%"))) || key == "timeouts" || strings.HasPrefix(key, "timeouts.") || testAccAliCloudAlbLoadBalancerImportAsyncLeaf.MatchString(key) {
			continue
		}
		parts := strings.SplitN(key, ".", 3)
		if len(parts) == 3 && parts[0] == "zone_mappings" && parts[1] != "#" {
			prefix := parts[0] + "." + parts[1] + "."
			zoneId := attributes[prefix+"zone_id"]
			vswitchId := attributes[prefix+"vswitch_id"]
			if zoneId != "" && vswitchId != "" {
				key = "zone_mappings." + zoneId + "|" + vswitchId + "." + parts[2]
			}
		}
		normalized[key] = value
	}
	return normalized
}

func testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId string, prior *map[string]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("can't find resource %s for import comparison", resourceId)
		}
		captured := make(map[string]string, len(rs.Primary.Attributes))
		for key, value := range rs.Primary.Attributes {
			captured[key] = value
		}
		*prior = captured
		return nil
	}
}

func testAccCheckAliCloudAlbLoadBalancerImportState(resourceId string, prior *map[string]string) resource.ImportStateCheckFunc {
	return func(states []*terraform.InstanceState) error {
		if len(*prior) == 0 || (*prior)["id"] == "" {
			return fmt.Errorf("%s has no captured pre-import state", resourceId)
		}
		if len(states) != 1 || states[0] == nil || states[0].ID != (*prior)["id"] {
			return fmt.Errorf("%s imported states do not contain exactly the original ID %q", resourceId, (*prior)["id"])
		}
		expected := testAccAliCloudAlbLoadBalancerImportAttributes(*prior)
		actual := testAccAliCloudAlbLoadBalancerImportAttributes(states[0].Attributes)
		if diff := cmp.Diff(expected, actual); diff != "" {
			return fmt.Errorf("%s import state mismatch (-original +imported):\n%s", resourceId, diff)
		}
		return nil
	}
}

func testAccAliCloudAlbLoadBalancerImportStep(resourceId string, prior *map[string]string) resource.TestStep {
	return resource.TestStep{
		ResourceName: resourceId,
		ImportState:  true,
		// Compare hash-keyed TypeSet state and exclude only the asynchronous health-check leaf.
		ImportStateCheck: testAccCheckAliCloudAlbLoadBalancerImportState(resourceId, prior),
	}
}

func testAccAliCloudAlbLoadBalancerLifecycleConfig(name, lbName, zoneMappings string, ignoreZoneMappings bool) string {
	lifecycle := ""
	if ignoreZoneMappings {
		lifecycle = `
  lifecycle {
    ignore_changes = [zone_mappings]
  }`
	}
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

resource "alicloud_vswitch" "zone_a_alt" {
  vswitch_name = "${var.name}-alt"
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.64.0/18"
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

resource "alicloud_alb_load_balancer" "default" {
  load_balancer_edition  = "Basic"
  address_type           = "Internet"
  vpc_id                 = alicloud_vpc.default.id
  address_allocated_mode = "Fixed"
  load_balancer_name     = "%s"
  load_balancer_billing_config {
    pay_type = "PayAsYouGo"
  }
%s%s
}
`, name, lbName, zoneMappings, lifecycle)
}

func TestAccAliCloudAlbLoadBalancer_ignoreChangesZoneMappings(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_load_balancer.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlbLoadBalancerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbignore%d", acctest.DefaultRegionToTest, rand)
	zonesAB := testAccAliCloudAlbLoadBalancerZoneMappingBlock("alicloud_vswitch.zone_a.zone_id", "alicloud_vswitch.zone_a.id", "192.168.0.10") +
		testAccAliCloudAlbLoadBalancerZoneMappingBlock("alicloud_vswitch.zone_b.zone_id", "alicloud_vswitch.zone_b.id", "")
	zonesAltB := testAccAliCloudAlbLoadBalancerZoneMappingsBlocks(
		[2]string{"alicloud_vswitch.zone_a_alt.zone_id", "alicloud_vswitch.zone_a_alt.id"},
		[2]string{"alicloud_vswitch.zone_b.zone_id", "alicloud_vswitch.zone_b.id"},
	)
	zonesAC := testAccAliCloudAlbLoadBalancerZoneMappingsBlocks(
		[2]string{"alicloud_vswitch.zone_a.zone_id", "alicloud_vswitch.zone_a.id"},
		[2]string{"alicloud_vswitch.zone_c.zone_id", "alicloud_vswitch.zone_c.id"},
	)
	var priorAttributes map[string]string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudAlbLoadBalancerLifecycleConfig(name, name+"-one", zonesAB, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "load_balancer_name", name+"-one"),
					resource.TestCheckResourceAttr(resourceId, "zone_mappings.#", "2"),
					testAccCheckAliCloudAlbLoadBalancerZoneMappingsVSwitches(resourceId, "alicloud_vswitch.zone_a", "alicloud_vswitch.zone_b"),
					testAccCheckAliCloudAlbLoadBalancerZoneMappingAttr(resourceId, "alicloud_vswitch.zone_a", "intranet_address", "192.168.0.10"),
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			testAccAliCloudAlbLoadBalancerImportStep(resourceId, &priorAttributes),
			{
				Config: testAccAliCloudAlbLoadBalancerLifecycleConfig(name, name+"-two", zonesAltB, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "load_balancer_name", name+"-two"),
					resource.TestCheckResourceAttr(resourceId, "zone_mappings.#", "2"),
					testAccCheckAliCloudAlbLoadBalancerZoneMappingsVSwitches(resourceId, "alicloud_vswitch.zone_a", "alicloud_vswitch.zone_b"),
					testAccCheckAliCloudAlbLoadBalancerZoneMappingAttr(resourceId, "alicloud_vswitch.zone_a", "intranet_address", "192.168.0.10"),
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			testAccAliCloudAlbLoadBalancerImportStep(resourceId, &priorAttributes),
			{
				Config: testAccAliCloudAlbLoadBalancerLifecycleConfig(name, name+"-two", zonesAC, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "load_balancer_name", name+"-two"),
					resource.TestCheckResourceAttr(resourceId, "zone_mappings.#", "2"),
					testAccCheckAliCloudAlbLoadBalancerZoneMappingsVSwitches(resourceId, "alicloud_vswitch.zone_a", "alicloud_vswitch.zone_c"),
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			testAccAliCloudAlbLoadBalancerImportStep(resourceId, &priorAttributes),
			{
				Config: testAccAliCloudAlbLoadBalancerLifecycleConfig(name, name+"-three", "", false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "load_balancer_name", name+"-three"),
					resource.TestCheckResourceAttr(resourceId, "zone_mappings.#", "2"),
					testAccCheckAliCloudAlbLoadBalancerZoneMappingsVSwitches(resourceId, "alicloud_vswitch.zone_a", "alicloud_vswitch.zone_c"),
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			testAccAliCloudAlbLoadBalancerImportStep(resourceId, &priorAttributes),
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
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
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
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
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

	var priorAttributes map[string]string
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
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			// Hash-aware comparison excludes only the asynchronous health-check leaf.
			testAccAliCloudAlbLoadBalancerImportStepIgnoring(resourceId, &priorAttributes),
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
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			testAccAliCloudAlbLoadBalancerImportStepIgnoring(resourceId, &priorAttributes),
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
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			testAccAliCloudAlbLoadBalancerImportStepIgnoring(resourceId, &priorAttributes),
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
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			{
				ResourceName:     resourceId,
				ImportState:      true,
				ImportStateCheck: testAccCheckAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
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

func TestAccAliCloudAlbLoadBalancer_securityGroupIds(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_load_balancer.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlbLoadBalancerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbsecuritygroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, securityGroupIdsDependence)
	var loadBalancerId string
	var priorAttributes map[string]string
	captureId := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		loadBalancerId = rs.Primary.ID
		return nil
	}
	checkReplaced := func(s *terraform.State) error {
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
				Config: testAccConfig(map[string]interface{}{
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
					"security_group_ids": []string{"${alicloud_security_group.sg1.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					captureId,
					resource.TestCheckResourceAttr(resourceId, "security_group_ids.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(resourceId, "security_group_ids.*", "alicloud_security_group.sg1", "id"),
					testAccCheckAliCloudAlbLoadBalancerStateSecurityGroupIds(resourceId, "alicloud_security_group.sg1"),
					checkLoadBalancerSecurityGroupIds(&loadBalancerId, "alicloud_security_group.sg1"),
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			testAccAliCloudAlbLoadBalancerImportStepIgnoring(resourceId, &priorAttributes),
			{
				// Removing the argument keeps the current bindings (Optional+Computed).
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"security_group_ids": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "security_group_ids.#", "1"),
					testAccCheckAliCloudAlbLoadBalancerStateSecurityGroupIds(resourceId, "alicloud_security_group.sg1"),
					checkLoadBalancerSecurityGroupIds(&loadBalancerId, "alicloud_security_group.sg1"),
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			testAccAliCloudAlbLoadBalancerImportStepIgnoring(resourceId, &priorAttributes),
			{
				// Changing the argument forces a new instance that sends the new list on CreateLoadBalancer.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"security_group_ids": []string{"${alicloud_security_group.sg1.id}", "${alicloud_security_group.sg2.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					checkReplaced,
					resource.TestCheckResourceAttr(resourceId, "security_group_ids.#", "2"),
					resource.TestCheckTypeSetElemAttrPair(resourceId, "security_group_ids.*", "alicloud_security_group.sg1", "id"),
					resource.TestCheckTypeSetElemAttrPair(resourceId, "security_group_ids.*", "alicloud_security_group.sg2", "id"),
					testAccCheckAliCloudAlbLoadBalancerStateSecurityGroupIds(resourceId, "alicloud_security_group.sg1", "alicloud_security_group.sg2"),
					checkLoadBalancerSecurityGroupIds(&loadBalancerId, "alicloud_security_group.sg1", "alicloud_security_group.sg2"),
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			testAccAliCloudAlbLoadBalancerImportStepIgnoring(resourceId, &priorAttributes),
			{
				// A non-empty configuration that is a strict subset of the current state is rejected at plan time.
				Config: testAccConfig(map[string]interface{}{
					"security_group_ids": []string{"${alicloud_security_group.sg1.id}"},
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("security_group_ids controls the complete security group set"),
			},
			{
				// An explicit empty list forces a new instance without inline security groups.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"security_group_ids": []string{},
				}),
				Check: resource.ComposeTestCheckFunc(
					checkReplaced,
					resource.TestCheckResourceAttr(resourceId, "security_group_ids.#", "0"),
					testAccCheckAliCloudAlbLoadBalancerStateSecurityGroupIds(resourceId),
					checkLoadBalancerSecurityGroupIds(&loadBalancerId),
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			testAccAliCloudAlbLoadBalancerImportStepIgnoring(resourceId, &priorAttributes),
		},
	})
}

func TestAccAliCloudAlbLoadBalancer_retainResourceType(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_load_balancer.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlbLoadBalancerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbretain%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, retainResourceTypeDependence)
	var priorAttributes map[string]string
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
						{
							"vswitch_id": "${alicloud_vswitch.zone_c.id}",
							"zone_id":    "${alicloud_vswitch.zone_c.zone_id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "zone_mappings.#", "3"),
					testAccCheckAliCloudAlbLoadBalancerZoneMappingsVSwitches(resourceId, "alicloud_vswitch.zone_a", "alicloud_vswitch.zone_b", "alicloud_vswitch.zone_c"),
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			testAccAliCloudAlbLoadBalancerImportStepIgnoring(resourceId, &priorAttributes),
			{
				// Removing a zone sends RetainResourceType with UpdateLoadBalancerZones.
				Config: testAccConfig(map[string]interface{}{
					"retain_resource_type": []string{"eip"},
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
					resource.TestCheckResourceAttr(resourceId, "zone_mappings.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "retain_resource_type.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceId, "retain_resource_type.*", "eip"),
					testAccCheckAliCloudAlbLoadBalancerZoneMappingsVSwitches(resourceId, "alicloud_vswitch.zone_a", "alicloud_vswitch.zone_b"),
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			// Public EIP address fields are reassigned asynchronously after zone topology updates;
			// the zone count and vSwitch identity are asserted by the step checks above.
			testAccAliCloudAlbLoadBalancerImportStepIgnoringVolatileAddresses(resourceId, &priorAttributes, "retain_resource_type."),
			{
				// Changing the address type sends RetainResourceType with UpdateLoadBalancerAddressTypeConfig.
				Config: testAccConfig(map[string]interface{}{
					"address_type": "Intranet",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "address_type", "Intranet"),
					resource.TestCheckResourceAttr(resourceId, "zone_mappings.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "retain_resource_type.#", "1"),
					testAccCheckAliCloudAlbLoadBalancerZoneMappingsVSwitches(resourceId, "alicloud_vswitch.zone_a", "alicloud_vswitch.zone_b"),
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			testAccAliCloudAlbLoadBalancerImportStepIgnoringVolatileAddresses(resourceId, &priorAttributes, "retain_resource_type."),
			{
				// Removing the request-only argument clears it from state without an API call.
				Config: testAccConfig(map[string]interface{}{
					"retain_resource_type": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "zone_mappings.#", "2"),
					testAccCheckAliCloudAlbLoadBalancerZoneMappingsVSwitches(resourceId, "alicloud_vswitch.zone_a", "alicloud_vswitch.zone_b"),
					testAccCheckAliCloudAlbLoadBalancerRetainResourceTypeCleared(resourceId),
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			testAccAliCloudAlbLoadBalancerImportStepIgnoringVolatileAddresses(resourceId, &priorAttributes),
		},
	})
}

func TestAccAliCloudAlbLoadBalancer_retainResourceTypeOmittedEffects(t *testing.T) {
	testAccAliCloudAlbLoadBalancerRetainResourceTypeEffects(t, false)
}

func TestAccAliCloudAlbLoadBalancer_retainResourceTypeExplicitEmptyEffects(t *testing.T) {
	testAccAliCloudAlbLoadBalancerRetainResourceTypeEffects(t, true)
}

func testAccAliCloudAlbLoadBalancerRetainResourceTypeEffects(t *testing.T, explicitEmpty bool) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_load_balancer.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlbLoadBalancerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	mode := "omitted"
	var retainValue interface{} = acctest.REMOVEKEY
	if explicitEmpty {
		mode = "empty"
		retainValue = []string{}
	}
	name := fmt.Sprintf("tf-testacc%salbretain%s%d", acctest.DefaultRegionToTest, mode, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, retainResourceTypeDependence)
	var removedZoneAllocationIds []string
	var remainingAllocationIds []string
	var priorAttributes map[string]string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"retain_resource_type":   retainValue,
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
						{
							"vswitch_id": "${alicloud_vswitch.zone_c.id}",
							"zone_id":    "${alicloud_vswitch.zone_c.zone_id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "zone_mappings.#", "3"),
					testAccCaptureAliCloudAlbLoadBalancerZoneAllocationIds(resourceId, "alicloud_vswitch.zone_c", &removedZoneAllocationIds),
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			testAccAliCloudAlbLoadBalancerImportStepIgnoringVolatileAddresses(resourceId, &priorAttributes, "retain_resource_type."),
			{
				Config: testAccConfig(map[string]interface{}{
					"retain_resource_type": retainValue,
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
					resource.TestCheckResourceAttr(resourceId, "zone_mappings.#", "2"),
					testAccCheckAliCloudAlbLoadBalancerAllocationIdsReleased(&removedZoneAllocationIds),
					testAccCaptureAliCloudAlbLoadBalancerAllocationIds(resourceId, 2, &remainingAllocationIds),
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			testAccAliCloudAlbLoadBalancerImportStepIgnoringVolatileAddresses(resourceId, &priorAttributes, "retain_resource_type."),
			{
				Config: testAccConfig(map[string]interface{}{
					"retain_resource_type": retainValue,
					"address_type":         "Intranet",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "address_type", "Intranet"),
					testAccCheckAliCloudAlbLoadBalancerAllocationIdsReleased(&remainingAllocationIds),
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			testAccAliCloudAlbLoadBalancerImportStepIgnoringVolatileAddresses(resourceId, &priorAttributes, "retain_resource_type."),
		},
	})
}

func testAccCaptureAliCloudAlbLoadBalancerZoneAllocationIds(resourceId, vswitchResourceId string, allocationIds *[]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		vswitch, ok := s.RootModule().Resources[vswitchResourceId]
		if !ok {
			return fmt.Errorf("not found: %s", vswitchResourceId)
		}
		zoneId := vswitch.Primary.Attributes["zone_id"]
		for key, value := range rs.Primary.Attributes {
			if !strings.HasPrefix(key, "zone_mappings.") || !strings.HasSuffix(key, ".zone_id") || value != zoneId {
				continue
			}
			allocationId := rs.Primary.Attributes[strings.TrimSuffix(key, "zone_id")+"allocation_id"]
			if allocationId == "" {
				return fmt.Errorf("%s zone %s has no allocation_id", resourceId, zoneId)
			}
			*allocationIds = []string{allocationId}
			return nil
		}
		return fmt.Errorf("%s has no zone mapping for %s", resourceId, zoneId)
	}
}

func testAccCaptureAliCloudAlbLoadBalancerAllocationIds(resourceId string, wantCount int, allocationIds *[]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		unique := map[string]bool{}
		for key, value := range rs.Primary.Attributes {
			if strings.HasPrefix(key, "zone_mappings.") && strings.HasSuffix(key, ".allocation_id") && !strings.Contains(key, ".load_balancer_addresses.") && value != "" {
				unique[value] = true
			}
		}
		if len(unique) != wantCount {
			return fmt.Errorf("%s allocation IDs = %v, want %d", resourceId, unique, wantCount)
		}
		ids := make([]string, 0, len(unique))
		for id := range unique {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		*allocationIds = ids
		return nil
	}
}

func testAccCheckAliCloudAlbLoadBalancerAllocationIdsReleased(allocationIds *[]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if len(*allocationIds) == 0 {
			return fmt.Errorf("no allocation IDs captured")
		}
		service := eip.NewService(acctest.Provider.Meta().(*client.AliyunClient))
		return resource.Retry(3*time.Minute, func() *resource.RetryError {
			for _, allocationId := range *allocationIds {
				_, err := service.DescribeEipAddress(allocationId)
				if errs.NotFoundError(err) {
					continue
				}
				if err != nil {
					return resource.NonRetryableError(fmt.Errorf("describing EIP %s: %w", allocationId, err))
				}
				return resource.RetryableError(fmt.Errorf("EIP %s is still present", allocationId))
			}
			return nil
		})
	}
}

func TestAccAliCloudAlbLoadBalancer_securityGroupIdsAttachment(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_load_balancer.default"
	attachmentResourceId := "alicloud_alb_load_balancer_security_group_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlbLoadBalancerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbsgattach%d", acctest.DefaultRegionToTest, rand)
	testAccConfigWithAttachment := acctest.ResourceTestAccConfig(resourceId, name, securityGroupIdsAttachmentDependence)
	testAccConfigWithoutAttachment := acctest.ResourceTestAccConfig(resourceId, name, securityGroupIdsDependence)
	var loadBalancerId string
	var priorAttributes map[string]string
	captureId := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		loadBalancerId = rs.Primary.ID
		return nil
	}
	checkLoadBalancerKept := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.ID != loadBalancerId {
			return fmt.Errorf("expected alicloud_alb_load_balancer to keep ID %s, got %s", loadBalancerId, rs.Primary.ID)
		}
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
					captureId,
					resource.TestCheckResourceAttrPair(attachmentResourceId, "load_balancer_id", resourceId, "id"),
					resource.TestCheckResourceAttrPair(attachmentResourceId, "security_group_id", "alicloud_security_group.sg1", "id"),
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			// The load balancer read ran before the attachment joined the group;
			// the post-refresh import below verifies the full read-back state.
			testAccAliCloudAlbLoadBalancerImportStepIgnoring(resourceId, &priorAttributes, "security_group_ids."),
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "security_group_ids.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(resourceId, "security_group_ids.*", "alicloud_security_group.sg1", "id"),
					testAccCheckAliCloudAlbLoadBalancerStateSecurityGroupIds(resourceId, "alicloud_security_group.sg1"),
					checkLoadBalancerSecurityGroupIds(&loadBalancerId, "alicloud_security_group.sg1"),
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			testAccAliCloudAlbLoadBalancerImportStepIgnoring(resourceId, &priorAttributes),
			{
				ResourceName:      attachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfigWithoutAttachment(map[string]interface{}{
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
					checkLoadBalancerKept,
					checkAttachmentRemoved,
					checkLoadBalancerSecurityGroupIds(&loadBalancerId),
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
			},
			// The load balancer state keeps the pre-refresh computed binding until the refresh step below.
			testAccAliCloudAlbLoadBalancerImportStepIgnoring(resourceId, &priorAttributes, "security_group_ids."),
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					checkLoadBalancerKept,
					checkAttachmentRemoved,
					resource.TestCheckResourceAttr(resourceId, "security_group_ids.#", "0"),
					testAccCheckAliCloudAlbLoadBalancerStateSecurityGroupIds(resourceId),
					checkLoadBalancerSecurityGroupIds(&loadBalancerId),
					testAccCaptureAliCloudAlbLoadBalancerImportState(resourceId, &priorAttributes),
				),
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			testAccAliCloudAlbLoadBalancerImportStepIgnoring(resourceId, &priorAttributes),
		},
	})
}

func securityGroupIdsDependence(name string) string {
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

resource "alicloud_security_group" "sg1" {
  name   = "${var.name}-sg1"
  vpc_id = alicloud_vpc.default.id
}

resource "alicloud_security_group" "sg2" {
  name   = "${var.name}-sg2"
  vpc_id = alicloud_vpc.default.id
}
`, name)
}

func securityGroupIdsAttachmentDependence(name string) string {
	return securityGroupIdsDependence(name) + `
resource "alicloud_alb_load_balancer_security_group_attachment" "default" {
  security_group_id = alicloud_security_group.sg1.id
  load_balancer_id  = alicloud_alb_load_balancer.default.id
}
`
}

func retainResourceTypeDependence(name string) string {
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

resource "alicloud_vswitch" "zone_c" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.192.0/18"
  zone_id      = data.alicloud_alb_zones.default.zones.2.id
}
`, name)
}

func loadBalancerExpectedSecurityGroupIds(s *terraform.State, securityGroupResources []string) (map[string]bool, error) {
	expected := make(map[string]bool, len(securityGroupResources))
	for _, securityGroupResource := range securityGroupResources {
		rs, ok := s.RootModule().Resources[securityGroupResource]
		if !ok {
			return nil, fmt.Errorf("not found: %s", securityGroupResource)
		}
		expected[rs.Primary.ID] = true
	}
	return expected, nil
}

func securityGroupIdSetMatches(expected, actual map[string]bool) bool {
	if len(expected) != len(actual) {
		return false
	}
	for id := range expected {
		if !actual[id] {
			return false
		}
	}
	return true
}

func checkLoadBalancerSecurityGroupIds(loadBalancerId *string, securityGroupResources ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		expected, err := loadBalancerExpectedSecurityGroupIds(s, securityGroupResources)
		if err != nil {
			return err
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		albService := alb.NewAlbService(client)
		deadline := time.Now().Add(time.Minute)
		var last interface{}
		for {
			object, err := albService.DescribeAlbLoadBalancer(*loadBalancerId)
			if err == nil {
				actual := make(map[string]bool)
				if v, ok := object["SecurityGroupIds"]; ok && v != nil {
					if list, ok := v.([]interface{}); ok {
						for _, item := range list {
							actual[fmt.Sprint(item)] = true
						}
					}
				}
				last = object["SecurityGroupIds"]
				if securityGroupIdSetMatches(expected, actual) {
					return nil
				}
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("expected ALB %s security_group_ids %v, got %v", *loadBalancerId, expected, last)
			}
			time.Sleep(3 * time.Second)
		}
	}
}

func testAccCheckAliCloudAlbLoadBalancerStateSecurityGroupIds(resourceId string, securityGroupResources ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		expected, err := loadBalancerExpectedSecurityGroupIds(s, securityGroupResources)
		if err != nil {
			return err
		}
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		actual := make(map[string]bool)
		for key, value := range rs.Primary.Attributes {
			if strings.HasPrefix(key, "security_group_ids.") && key != "security_group_ids.#" && value != "" {
				actual[value] = true
			}
		}
		if !securityGroupIdSetMatches(expected, actual) {
			return fmt.Errorf("expected state security_group_ids %v, got %v", expected, actual)
		}
		return nil
	}
}

func testAccCheckAliCloudAlbLoadBalancerRetainResourceTypeCleared(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		for key, value := range rs.Primary.Attributes {
			if strings.HasPrefix(key, "retain_resource_type.") && key != "retain_resource_type.#" && value != "" {
				return fmt.Errorf("expected retain_resource_type to be cleared, got %s=%q", key, value)
			}
		}
		return nil
	}
}

func testAccAliCloudAlbLoadBalancerImportStepIgnoring(resourceId string, prior *map[string]string, ignoredPrefixes ...string) resource.TestStep {
	filter := func(attributes map[string]string) map[string]string {
		normalized := testAccAliCloudAlbLoadBalancerImportAttributes(attributes)
		for key := range normalized {
			for _, prefix := range ignoredPrefixes {
				if strings.HasPrefix(key, prefix) {
					delete(normalized, key)
				}
			}
		}
		return normalized
	}
	return testAccAliCloudAlbLoadBalancerImportStepFiltered(resourceId, prior, filter)
}

// testAccAliCloudAlbLoadBalancerImportStepIgnoringVolatileAddresses compares the full
// state except the dynamic public address/EIP leaves that are reassigned asynchronously
// after zone topology or address type updates; zone identity, counts and vSwitch ids stay compared.
func testAccAliCloudAlbLoadBalancerImportStepIgnoringVolatileAddresses(resourceId string, prior *map[string]string, ignoredPrefixes ...string) resource.TestStep {
	return testAccAliCloudAlbLoadBalancerImportStepFiltered(resourceId, prior, func(attributes map[string]string) map[string]string {
		normalized := testAccAliCloudAlbLoadBalancerImportAttributes(attributes)
		for key := range normalized {
			ignored := false
			for _, prefix := range ignoredPrefixes {
				if strings.HasPrefix(key, prefix) {
					ignored = true
					break
				}
			}
			if !ignored {
				for _, suffix := range []string{".address", ".allocation_id", ".eip_type"} {
					if strings.HasSuffix(key, suffix) {
						ignored = true
						break
					}
				}
			}
			if ignored {
				delete(normalized, key)
			}
		}
		return normalized
	})
}

func testAccAliCloudAlbLoadBalancerImportStepFiltered(resourceId string, prior *map[string]string, filter func(map[string]string) map[string]string) resource.TestStep {
	return resource.TestStep{
		ResourceName: resourceId,
		ImportState:  true,
		ImportStateCheck: func(states []*terraform.InstanceState) error {
			if len(*prior) == 0 || (*prior)["id"] == "" {
				return fmt.Errorf("%s has no captured pre-import state", resourceId)
			}
			if len(states) != 1 || states[0] == nil || states[0].ID != (*prior)["id"] {
				return fmt.Errorf("%s imported states do not contain exactly the original ID %q", resourceId, (*prior)["id"])
			}
			expected := filter(*prior)
			actual := filter(states[0].Attributes)
			if diff := cmp.Diff(expected, actual); diff != "" {
				return fmt.Errorf("%s import state mismatch (-original +imported):\n%s", resourceId, diff)
			}
			return nil
		},
	}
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
		client := acctest.Provider.Meta().(*client.AliyunClient)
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
	client := acctest.Provider.Meta().(*client.AliyunClient)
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

func TestUnitAliCloudAlbLoadBalancerImportStateComparison(t *testing.T) {
	const resourceId = "alicloud_alb_load_balancer.default"
	prior := map[string]string{
		"id":                                  "alb-test",
		"zone_mappings.#":                     "1",
		"zone_mappings.3762392087.eip_type":   "Common",
		"zone_mappings.3762392087.vswitch_id": "vsw-a",
		"zone_mappings.3762392087.load_balancer_addresses.0.intranet_address":           "192.168.0.10",
		"zone_mappings.3762392087.load_balancer_addresses.0.intranet_address_hc_status": "",
	}
	check := testAccCheckAliCloudAlbLoadBalancerImportState(resourceId, &prior)
	cases := []struct {
		name    string
		key     string
		value   string
		wantErr bool
	}{
		{name: "hash-key health status drift is excluded", key: "zone_mappings.3762392087.load_balancer_addresses.0.intranet_address_hc_status", value: "Healthy"},
		{name: "hash-key eip type drift remains visible", key: "zone_mappings.3762392087.eip_type", value: "Anycast", wantErr: true},
		{name: "hash-key vswitch drift remains visible", key: "zone_mappings.3762392087.vswitch_id", value: "vsw-b", wantErr: true},
		{name: "nested address drift remains visible", key: "zone_mappings.3762392087.load_balancer_addresses.0.intranet_address", value: "192.168.0.11", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			attributes := make(map[string]string, len(prior))
			for key, value := range prior {
				attributes[key] = value
			}
			attributes[tc.key] = tc.value
			err := check([]*terraform.InstanceState{{ID: "alb-test", Attributes: attributes}})
			if (err != nil) != tc.wantErr {
				t.Fatalf("import comparison error = %v, wantErr=%v", err, tc.wantErr)
			}
		})
	}

	t.Run("numeric TypeSet order is compared by zone and vswitch identity", func(t *testing.T) {
		prior := map[string]string{
			"id":                               "alb-test",
			"zone_mappings.#":                  "2",
			"zone_mappings.0.zone_id":          "cn-beijing-d",
			"zone_mappings.0.vswitch_id":       "vsw-d",
			"zone_mappings.0.intranet_address": "192.168.11.132",
			"zone_mappings.1.zone_id":          "cn-beijing-f",
			"zone_mappings.1.vswitch_id":       "vsw-f",
			"zone_mappings.1.intranet_address": "192.168.159.161",
		}
		imported := map[string]string{
			"zone_mappings.#":                  "2",
			"zone_mappings.0.zone_id":          "cn-beijing-f",
			"zone_mappings.0.vswitch_id":       "vsw-f",
			"zone_mappings.0.intranet_address": "192.168.159.161",
			"zone_mappings.1.zone_id":          "cn-beijing-d",
			"zone_mappings.1.vswitch_id":       "vsw-d",
			"zone_mappings.1.intranet_address": "192.168.11.132",
		}
		check := testAccCheckAliCloudAlbLoadBalancerImportState(resourceId, &prior)
		if err := check([]*terraform.InstanceState{{ID: "alb-test", Attributes: imported}}); err != nil {
			t.Fatalf("reordered TypeSet should compare equal: %v", err)
		}
		imported["zone_mappings.1.zone_id"] = "cn-beijing-a"
		if err := check([]*terraform.InstanceState{{ID: "alb-test", Attributes: imported}}); err == nil {
			t.Fatal("zone identity change must fail import comparison")
		}
	})
}

func TestUnitAliCloudAlbLoadBalancerZoneMappingsDiffScenarios(t *testing.T) {
	cases := []struct {
		name                  string
		stateEipType          string
		configEipType         string
		stateAllocationID     string
		configAllocationID    string
		stateIntranetAddress  string
		configIntranetAddress string
		wantDiff              bool
	}{
		{name: "anycast response omitted config converges", stateEipType: "Anycast"},
		{name: "intranet empty response explicit common converges", configEipType: "Common"},
		{name: "explicit common changes anycast state", stateEipType: "Anycast", configEipType: "Common", wantDiff: true},
		{name: "explicit anycast changes common state", stateEipType: "Common", configEipType: "Anycast", wantDiff: true},
		{name: "omitted optional fields inherit non-empty state", stateEipType: "Anycast", stateAllocationID: "eip-1", stateIntranetAddress: "10.0.0.1"},
		{name: "allocation only change produces zone diff", stateEipType: "Anycast", stateAllocationID: "eip-1", configAllocationID: "eip-2", stateIntranetAddress: "10.0.0.1", wantDiff: true},
		{name: "intranet address only change produces zone diff", stateEipType: "Anycast", stateAllocationID: "eip-1", stateIntranetAddress: "10.0.0.1", configIntranetAddress: "10.0.0.2", wantDiff: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := alb.ResourceLoadBalancer()
			d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
				"address_type":          "Internet",
				"load_balancer_edition": "Basic",
				"vpc_id":                "vpc-test",
				"load_balancer_billing_config": []interface{}{map[string]interface{}{
					"pay_type": "PayAsYouGo",
				}},
				"zone_mappings": []interface{}{map[string]interface{}{
					"zone_id":          "cn-hangzhou-a",
					"vswitch_id":       "vsw-a",
					"eip_type":         tc.stateEipType,
					"allocation_id":    tc.stateAllocationID,
					"intranet_address": tc.stateIntranetAddress,
				}},
			})
			d.SetId("alb-test")
			state := d.State()
			raw, config := testAccAliCloudAlbLoadBalancerRawConfig(t, []map[string]string{{
				"zone_id":          "cn-hangzhou-a",
				"vswitch_id":       "vsw-a",
				"allocation_id":    tc.configAllocationID,
				"intranet_address": tc.configIntranetAddress,
			}}, tc.configEipType, false)
			state.RawConfig = raw
			diff, err := r.Diff(context.Background(), state, config, nil)
			if err != nil {
				t.Fatalf("Diff() error: %v", err)
			}
			zoneMappingsDiff := false
			if diff != nil {
				for key, attr := range diff.Attributes {
					if strings.HasPrefix(key, "zone_mappings") && (attr.NewComputed || attr.New != attr.Old) {
						zoneMappingsDiff = true
						break
					}
				}
			}
			if zoneMappingsDiff != tc.wantDiff {
				t.Fatalf("zone_mappings diff = %v, want %v; diff=%#v", zoneMappingsDiff, tc.wantDiff, diff)
			}
		})
	}
}

func TestUnitAliCloudAlbLoadBalancerCustomizeDiffOmittedZoneMappings(t *testing.T) {
	r := alb.ResourceLoadBalancer()
	newPriorData := func(t *testing.T) *schema.ResourceData {
		t.Helper()
		return schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
			"address_type":          "Internet",
			"load_balancer_edition": "Basic",
			"vpc_id":                "vpc-test",
			"load_balancer_billing_config": []interface{}{map[string]interface{}{
				"pay_type": "PayAsYouGo",
			}},
			"zone_mappings": []interface{}{map[string]interface{}{
				"zone_id":    "cn-hangzhou-a",
				"vswitch_id": "vsw-a",
			}},
		})
	}
	cases := []struct {
		name      string
		nullZones bool
		existing  bool
		wantErr   bool
	}{
		{name: "existing resource accepts empty set", existing: true},
		{name: "existing resource accepts null", nullZones: true, existing: true},
		{name: "create rejects empty set", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := newPriorData(t)
			data.SetId("alb-test")
			state := data.State()
			if !tc.existing {
				state.ID = ""
			}
			raw, config := testAccAliCloudAlbLoadBalancerRawConfig(t, nil, "", tc.nullZones)
			state.RawConfig = raw
			_, err := r.Diff(context.Background(), state, config, nil)
			if tc.wantErr {
				if err == nil || !strings.Contains(err.Error(), "zone_mappings is required") {
					t.Fatalf("Diff() error = %v, want zone_mappings is required", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Diff() error: %v", err)
			}
		})
	}
}

func TestUnitAliCloudAlbLoadBalancerCreateRequiresZoneMappings(t *testing.T) {
	r := alb.ResourceLoadBalancer()
	newCreateData := func(t *testing.T, zoneMappings interface{}) *schema.ResourceData {
		t.Helper()
		raw := map[string]interface{}{
			"address_type":          "Internet",
			"load_balancer_edition": "Basic",
			"vpc_id":                "vpc-test",
			"load_balancer_billing_config": []interface{}{map[string]interface{}{
				"pay_type": "PayAsYouGo",
			}},
		}
		if zoneMappings != nil {
			raw["zone_mappings"] = zoneMappings
		}
		return schema.TestResourceDataRaw(t, r.Schema, raw)
	}
	for _, tc := range []struct {
		name         string
		zoneMappings interface{}
	}{
		{name: "omitted"},
		{name: "empty set", zoneMappings: []interface{}{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := r.Create(newCreateData(t, tc.zoneMappings), nil)
			if err == nil || !strings.Contains(err.Error(), "zone_mappings is required") {
				t.Fatalf("Create() error = %v, want zone_mappings is required", err)
			}
		})
	}
	t.Run("tainted rebuild reaches the create guard", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
			"address_type":          "Internet",
			"load_balancer_edition": "Basic",
			"vpc_id":                "vpc-test",
			"load_balancer_billing_config": []interface{}{map[string]interface{}{
				"pay_type": "PayAsYouGo",
			}},
			"zone_mappings": []interface{}{map[string]interface{}{
				"zone_id":    "cn-hangzhou-a",
				"vswitch_id": "vsw-a",
			}},
		})
		d.SetId("alb-tainted")
		state := d.State()
		state.Tainted = true
		raw, config := testAccAliCloudAlbLoadBalancerRawConfig(t, nil, "", false)
		state.RawConfig = raw
		if _, err := r.Diff(context.Background(), state, config, nil); err != nil {
			t.Fatalf("Diff() on tainted rebuild error: %v", err)
		}
		err := r.Create(newCreateData(t, nil), nil)
		if err == nil || !strings.Contains(err.Error(), "zone_mappings is required") {
			t.Fatalf("Create() after tainted rebuild error = %v, want zone_mappings is required", err)
		}
	})
}

func TestUnitAliCloudAlbLoadBalancerUpdateZonesResetsOptionalFields(t *testing.T) {
	var mu sync.Mutex
	var updateForm map[string]string
	updateCalls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing request form: %v", err)
			return
		}
		response := map[string]interface{}{}
		switch r.Form.Get("Action") {
		case "UpdateLoadBalancerZones":
			form := map[string]string{}
			for key, values := range r.Form {
				if len(values) > 0 {
					form[key] = values[0]
				}
			}
			mu.Lock()
			updateForm = form
			updateCalls++
			mu.Unlock()
			response["RequestId"] = "test-request-id"
		case "GetLoadBalancerAttribute":
			response["LoadBalancerStatus"] = "Active"
			response["ZoneMappings"] = []interface{}{map[string]interface{}{
				"ZoneId":                "cn-hangzhou-a",
				"VSwitchId":             "vsw-b",
				"LoadBalancerAddresses": []interface{}{},
			}}
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("writing response: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	client := testAccAliCloudAlbLoadBalancerUnitClient(t, strings.TrimPrefix(server.URL, "http://"))
	r := alb.ResourceLoadBalancer()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"address_type":          "Internet",
		"load_balancer_edition": "Basic",
		"vpc_id":                "vpc-test",
		"load_balancer_billing_config": []interface{}{map[string]interface{}{
			"pay_type": "PayAsYouGo",
		}},
		"zone_mappings": []interface{}{map[string]interface{}{
			"zone_id":          "cn-hangzhou-a",
			"vswitch_id":       "vsw-a",
			"eip_type":         "Anycast",
			"allocation_id":    "eip-1",
			"intranet_address": "10.0.0.1",
		}},
	})
	d.SetId("alb-test")
	state := d.State()
	raw, config := testAccAliCloudAlbLoadBalancerRawConfig(t, []map[string]string{{
		"zone_id":    "cn-hangzhou-a",
		"vswitch_id": "vsw-b",
	}}, "", false)
	state.RawConfig = raw
	diff, err := r.Diff(context.Background(), state, config, nil)
	if err != nil || diff == nil {
		t.Fatalf("Diff() error = %v, diff = %#v", err, diff)
	}
	diff.RawConfig = raw
	diff.RawPlan = raw
	if _, diags := r.Apply(context.Background(), state, diff, client); diags.HasError() {
		t.Fatalf("Apply() error: %v", diags)
	}
	mu.Lock()
	got := updateForm
	calls := updateCalls
	mu.Unlock()
	if calls != 1 {
		t.Fatalf("UpdateLoadBalancerZones calls = %d, want 1", calls)
	}
	if got["ZoneMappings.1.ZoneId"] != "cn-hangzhou-a" || got["ZoneMappings.1.VSwitchId"] != "vsw-b" {
		t.Fatalf("update zone identity = %q/%q, want cn-hangzhou-a/vsw-b", got["ZoneMappings.1.ZoneId"], got["ZoneMappings.1.VSwitchId"])
	}
	for _, field := range []string{"EipType", "AllocationId", "IntranetAddress"} {
		key := "ZoneMappings.1." + field
		if value := got[key]; value != "" {
			t.Fatalf("update retained %s = %q, want the old vSwitch value cleared", key, value)
		}
	}
}

func TestUnitAliCloudAlbLoadBalancerReadPreservesAddressEipType(t *testing.T) {
	cases := []struct {
		name       string
		firstType  string
		secondType string
	}{
		{name: "common first", firstType: "Common", secondType: "Anycast"},
		{name: "anycast first", firstType: "Anycast", secondType: "Common"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parsing request form: %v", err)
					return
				}
				if action := r.Form.Get("Action"); action != "GetLoadBalancerAttribute" {
					t.Errorf("unexpected action %q", action)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(map[string]interface{}{
					"LoadBalancerStatus": "Active",
					"ZoneMappings": []interface{}{map[string]interface{}{
						"ZoneId":    "cn-hangzhou-a",
						"VSwitchId": "vsw-a",
						"LoadBalancerAddresses": []interface{}{
							map[string]interface{}{"Address": "192.0.2.1", "EipType": tc.firstType},
							map[string]interface{}{"Address": "192.0.2.2", "EipType": tc.secondType},
						},
					}},
				}); err != nil {
					t.Errorf("writing response: %v", err)
				}
			}))
			t.Cleanup(server.Close)
			client := testAccAliCloudAlbLoadBalancerUnitClient(t, strings.TrimPrefix(server.URL, "http://"))
			state, diags := alb.ResourceLoadBalancer().RefreshWithoutUpgrade(context.Background(), &sdkterraform.InstanceState{ID: "alb-test", Attributes: map[string]string{}}, client)
			if diags.HasError() {
				t.Fatalf("RefreshWithoutUpgrade() error: %v", diags)
			}
			parentPattern := regexp.MustCompile(`^zone_mappings\.\d+\.eip_type$`)
			addressPattern := regexp.MustCompile(`^zone_mappings\.\d+\.load_balancer_addresses\.(\d+)\.eip_type$`)
			parent := ""
			addresses := map[string]string{}
			for key, value := range state.Attributes {
				if parentPattern.MatchString(key) {
					parent = value
				}
				if matches := addressPattern.FindStringSubmatch(key); len(matches) == 2 {
					addresses[matches[1]] = value
				}
			}
			if parent != tc.firstType {
				t.Fatalf("zone eip_type = %q, want first address %q", parent, tc.firstType)
			}
			if addresses["0"] != tc.firstType || addresses["1"] != tc.secondType {
				t.Fatalf("address eip_type values = %v, want [%q %q]", addresses, tc.firstType, tc.secondType)
			}
		})
	}
}

func testAccAliCloudAlbLoadBalancerRawConfig(t *testing.T, zones []map[string]string, eipType string, nullZones bool) (cty.Value, *sdkterraform.ResourceConfig) {
	return testAccAliCloudAlbLoadBalancerRawConfigWithAttrs(t, zones, eipType, nullZones, nil)
}

func testAccAliCloudAlbLoadBalancerRawConfigWithAttrs(t *testing.T, zones []map[string]string, eipType string, nullZones bool, overrides map[string]cty.Value) (cty.Value, *sdkterraform.ResourceConfig) {
	t.Helper()
	r := alb.ResourceLoadBalancer()
	block := r.CoreConfigSchema()
	blockType := block.ImpliedType()
	attrs := make(map[string]cty.Value, len(blockType.AttributeTypes()))
	for name, attrType := range blockType.AttributeTypes() {
		attrs[name] = cty.NullVal(attrType)
	}
	attrs["address_type"] = cty.StringVal("Internet")
	attrs["load_balancer_edition"] = cty.StringVal("Basic")
	attrs["vpc_id"] = cty.StringVal("vpc-test")
	billingType := blockType.AttributeTypes()["load_balancer_billing_config"].ElementType()
	billingAttrs := make(map[string]cty.Value, len(billingType.AttributeTypes()))
	for name, attrType := range billingType.AttributeTypes() {
		billingAttrs[name] = cty.NullVal(attrType)
	}
	billingAttrs["pay_type"] = cty.StringVal("PayAsYouGo")
	attrs["load_balancer_billing_config"] = cty.ListVal([]cty.Value{cty.ObjectVal(billingAttrs)})
	zoneType := blockType.AttributeTypes()["zone_mappings"].ElementType()
	if nullZones {
		attrs["zone_mappings"] = cty.NullVal(blockType.AttributeTypes()["zone_mappings"])
	} else {
		zoneValues := make([]cty.Value, 0, len(zones))
		for _, zone := range zones {
			zoneAttrs := make(map[string]cty.Value, len(zoneType.AttributeTypes()))
			for name, attrType := range zoneType.AttributeTypes() {
				zoneAttrs[name] = cty.NullVal(attrType)
			}
			for field, value := range zone {
				if value != "" {
					zoneAttrs[field] = cty.StringVal(value)
				}
			}
			if eipType != "" {
				zoneAttrs["eip_type"] = cty.StringVal(eipType)
			}
			zoneValues = append(zoneValues, cty.ObjectVal(zoneAttrs))
		}
		if len(zoneValues) == 0 {
			attrs["zone_mappings"] = cty.SetValEmpty(zoneType)
		} else {
			attrs["zone_mappings"] = cty.SetVal(zoneValues)
		}
	}
	for name, value := range overrides {
		attrs[name] = value
	}
	raw := cty.ObjectVal(attrs)
	return raw, sdkterraform.NewResourceConfigShimmed(raw, block)
}

type albLoadBalancerUnitRequest struct {
	action string
	form   map[string]string
}

type albLoadBalancerUnitRecorder struct {
	mu       sync.Mutex
	requests []albLoadBalancerUnitRequest
}

func (recorder *albLoadBalancerUnitRecorder) record(action string, form map[string]string) {
	recorder.mu.Lock()
	defer recorder.mu.Unlock()
	recorder.requests = append(recorder.requests, albLoadBalancerUnitRequest{action: action, form: form})
}

func (recorder *albLoadBalancerUnitRecorder) byAction(action string) []map[string]string {
	recorder.mu.Lock()
	defer recorder.mu.Unlock()
	forms := make([]map[string]string, 0)
	for _, request := range recorder.requests {
		if request.action == action {
			forms = append(forms, request.form)
		}
	}
	return forms
}

func testAccAliCloudAlbLoadBalancerUnitServer(t *testing.T, respond func(action string, form map[string]string) map[string]interface{}) (string, *albLoadBalancerUnitRecorder) {
	t.Helper()
	recorder := &albLoadBalancerUnitRecorder{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing request form: %v", err)
			return
		}
		form := map[string]string{}
		for key, values := range r.Form {
			if len(values) > 0 {
				form[key] = values[0]
			}
		}
		action := r.Form.Get("Action")
		recorder.record(action, form)
		response := respond(action, form)
		if response == nil {
			t.Errorf("unexpected action %q", action)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("writing response: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	return strings.TrimPrefix(server.URL, "http://"), recorder
}

func testAccAliCloudAlbLoadBalancerTestZoneMappings(count int) []interface{} {
	zoneNames := []string{"cn-hangzhou-a", "cn-hangzhou-b", "cn-hangzhou-c"}
	vswitchNames := []string{"vsw-a", "vsw-b", "vsw-c"}
	zoneMappings := make([]interface{}, 0, count)
	for i := 0; i < count; i++ {
		zoneMappings = append(zoneMappings, map[string]interface{}{
			"zone_id":    zoneNames[i],
			"vswitch_id": vswitchNames[i],
		})
	}
	return zoneMappings
}

func testAccAliCloudAlbLoadBalancerRawZones(count int) []map[string]string {
	zoneNames := []string{"cn-hangzhou-a", "cn-hangzhou-b", "cn-hangzhou-c"}
	vswitchNames := []string{"vsw-a", "vsw-b", "vsw-c"}
	zones := make([]map[string]string, 0, count)
	for i := 0; i < count; i++ {
		zones = append(zones, map[string]string{
			"zone_id":    zoneNames[i],
			"vswitch_id": vswitchNames[i],
		})
	}
	return zones
}

func testAccAliCloudAlbLoadBalancerReadResponse(securityGroupIds []string, zoneCount int) map[string]interface{} {
	zoneMappings := make([]interface{}, 0, zoneCount)
	zoneNames := []string{"cn-hangzhou-a", "cn-hangzhou-b", "cn-hangzhou-c"}
	vswitchNames := []string{"vsw-a", "vsw-b", "vsw-c"}
	for i := 0; i < zoneCount; i++ {
		zoneMappings = append(zoneMappings, map[string]interface{}{
			"ZoneId":                zoneNames[i],
			"VSwitchId":             vswitchNames[i],
			"LoadBalancerAddresses": []interface{}{},
		})
	}
	response := map[string]interface{}{
		"RequestId":           "test-request-id",
		"LoadBalancerStatus":  "Active",
		"LoadBalancerEdition": "Basic",
		"AddressType":         "Internet",
		"VpcId":               "vpc-test",
		"ZoneMappings":        zoneMappings,
	}
	if securityGroupIds != nil {
		response["SecurityGroupIds"] = securityGroupIds
	}
	return response
}

func TestUnitAliCloudAlbLoadBalancerSecurityGroupIdsRequests(t *testing.T) {
	t.Run("create sends the configured security groups", func(t *testing.T) {
		endpoint, recorder := testAccAliCloudAlbLoadBalancerUnitServer(t, func(action string, form map[string]string) map[string]interface{} {
			switch action {
			case "CreateLoadBalancer":
				return map[string]interface{}{"LoadBalancerId": "alb-test", "RequestId": "test-request-id"}
			case "GetLoadBalancerAttribute":
				return testAccAliCloudAlbLoadBalancerReadResponse([]string{"sg-1"}, 2)
			default:
				return nil
			}
		})
		client := testAccAliCloudAlbLoadBalancerUnitClient(t, endpoint)
		r := alb.ResourceLoadBalancer()
		state := &sdkterraform.InstanceState{}
		raw, config := testAccAliCloudAlbLoadBalancerRawConfigWithAttrs(t, testAccAliCloudAlbLoadBalancerRawZones(2), "", false, map[string]cty.Value{
			"security_group_ids": cty.SetVal([]cty.Value{cty.StringVal("sg-1")}),
		})
		diff, err := r.Diff(context.Background(), state, config, nil)
		if err != nil || diff == nil {
			t.Fatalf("Diff() error = %v, diff = %#v", err, diff)
		}
		diff.RawConfig = raw
		diff.RawPlan = raw
		newState, diags := r.Apply(context.Background(), state, diff, client)
		if diags.HasError() {
			t.Fatalf("Apply() error: %v", diags)
		}
		createForms := recorder.byAction("CreateLoadBalancer")
		if len(createForms) != 1 {
			t.Fatalf("CreateLoadBalancer calls = %d, want 1", len(createForms))
		}
		if got := createForms[0]["SecurityGroupIds.1.SecurityGroupId"]; got != "sg-1" {
			t.Fatalf("CreateLoadBalancer SecurityGroupIds.1.SecurityGroupId = %q, want sg-1", got)
		}
		if newState == nil || newState.Attributes["security_group_ids.#"] != "1" {
			t.Fatalf("state security_group_ids = %#v, want one item", newState)
		}
	})

	t.Run("create omits unconfigured or empty security groups", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			overrides map[string]cty.Value
		}{
			{name: "omitted"},
			{name: "explicit empty set", overrides: map[string]cty.Value{"security_group_ids": cty.SetValEmpty(cty.String)}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				endpoint, recorder := testAccAliCloudAlbLoadBalancerUnitServer(t, func(action string, form map[string]string) map[string]interface{} {
					switch action {
					case "CreateLoadBalancer":
						return map[string]interface{}{"LoadBalancerId": "alb-test", "RequestId": "test-request-id"}
					case "GetLoadBalancerAttribute":
						return testAccAliCloudAlbLoadBalancerReadResponse(nil, 2)
					default:
						return nil
					}
				})
				client := testAccAliCloudAlbLoadBalancerUnitClient(t, endpoint)
				r := alb.ResourceLoadBalancer()
				state := &sdkterraform.InstanceState{}
				raw, config := testAccAliCloudAlbLoadBalancerRawConfigWithAttrs(t, testAccAliCloudAlbLoadBalancerRawZones(2), "", false, tc.overrides)
				diff, err := r.Diff(context.Background(), state, config, nil)
				if err != nil || diff == nil {
					t.Fatalf("Diff() error = %v, diff = %#v", err, diff)
				}
				diff.RawConfig = raw
				diff.RawPlan = raw
				if _, diags := r.Apply(context.Background(), state, diff, client); diags.HasError() {
					t.Fatalf("Apply() error: %v", diags)
				}
				createForms := recorder.byAction("CreateLoadBalancer")
				if len(createForms) != 1 {
					t.Fatalf("CreateLoadBalancer calls = %d, want 1", len(createForms))
				}
				for key := range createForms[0] {
					if strings.HasPrefix(key, "SecurityGroupIds") {
						t.Fatalf("CreateLoadBalancer unexpectedly sent %s=%q", key, createForms[0][key])
					}
				}
			})
		}
	})

	t.Run("refresh reads the security groups back from the attribute response", func(t *testing.T) {
		endpoint, _ := testAccAliCloudAlbLoadBalancerUnitServer(t, func(action string, form map[string]string) map[string]interface{} {
			if action == "GetLoadBalancerAttribute" {
				return testAccAliCloudAlbLoadBalancerReadResponse([]string{"sg-1", "sg-2"}, 1)
			}
			return nil
		})
		client := testAccAliCloudAlbLoadBalancerUnitClient(t, endpoint)
		state, diags := alb.ResourceLoadBalancer().RefreshWithoutUpgrade(context.Background(), &sdkterraform.InstanceState{ID: "alb-test", Attributes: map[string]string{}}, client)
		if diags.HasError() {
			t.Fatalf("RefreshWithoutUpgrade() error: %v", diags)
		}
		actual := map[string]bool{}
		for key, value := range state.Attributes {
			if strings.HasPrefix(key, "security_group_ids.") && key != "security_group_ids.#" && value != "" {
				actual[value] = true
			}
		}
		if len(actual) != 2 || !actual["sg-1"] || !actual["sg-2"] || state.Attributes["security_group_ids.#"] != "2" {
			t.Fatalf("state security_group_ids = %v, want [sg-1 sg-2]", state.Attributes)
		}
	})

	t.Run("diff rejects a configured subset of externally bound security groups", func(t *testing.T) {
		r := alb.ResourceLoadBalancer()
		prior := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
			"address_type":          "Internet",
			"load_balancer_edition": "Basic",
			"vpc_id":                "vpc-test",
			"load_balancer_billing_config": []interface{}{map[string]interface{}{
				"pay_type": "PayAsYouGo",
			}},
			"zone_mappings":      testAccAliCloudAlbLoadBalancerTestZoneMappings(1),
			"security_group_ids": []interface{}{"sg-1", "sg-2"},
		})
		prior.SetId("alb-test")
		state := prior.State()
		raw, config := testAccAliCloudAlbLoadBalancerRawConfigWithAttrs(t, testAccAliCloudAlbLoadBalancerRawZones(1), "", false, map[string]cty.Value{
			"security_group_ids": cty.SetVal([]cty.Value{cty.StringVal("sg-1")}),
		})
		state.RawConfig = raw
		_, err := r.Diff(context.Background(), state, config, nil)
		if err == nil || !strings.Contains(err.Error(), "security_group_ids controls the complete security group set") {
			t.Fatalf("Diff() error = %v, want strict-superset guard", err)
		}
	})
}

func testAccAliCloudAlbLoadBalancerAssertRetainResourceType(t *testing.T, action string, form map[string]string, want string) {
	t.Helper()
	for key, value := range form {
		if !strings.HasPrefix(key, "RetainResourceType") {
			continue
		}
		if want == "" || key != "RetainResourceType.1" {
			t.Fatalf("%s contains unexpected %s = %q, want RetainResourceType absent", action, key, value)
		}
	}
	if want == "" {
		return
	}
	got, ok := form["RetainResourceType.1"]
	if !ok {
		t.Fatalf("%s is missing RetainResourceType.1, want %q", action, want)
	}
	if got != want {
		t.Fatalf("%s RetainResourceType.1 = %q, want %q", action, got, want)
	}
}

func TestUnitAliCloudAlbLoadBalancerRetainResourceTypeRequests(t *testing.T) {
	newPrior := func(t *testing.T, zoneCount int, retain bool) *sdkterraform.InstanceState {
		t.Helper()
		priorConfig := map[string]interface{}{
			"address_type":          "Internet",
			"load_balancer_edition": "Basic",
			"vpc_id":                "vpc-test",
			"load_balancer_billing_config": []interface{}{map[string]interface{}{
				"pay_type": "PayAsYouGo",
			}},
			"zone_mappings": testAccAliCloudAlbLoadBalancerTestZoneMappings(zoneCount),
		}
		if retain {
			priorConfig["retain_resource_type"] = []interface{}{"eip"}
		}
		prior := schema.TestResourceDataRaw(t, alb.ResourceLoadBalancer().Schema, priorConfig)
		prior.SetId("alb-test")
		return prior.State()
	}

	for _, tc := range []struct {
		name        string
		priorRetain bool
		overrides   map[string]cty.Value
		want        string
	}{
		{
			name:      "configured",
			overrides: map[string]cty.Value{"retain_resource_type": cty.SetVal([]cty.Value{cty.StringVal("eip")})},
			want:      "eip",
		},
		{name: "unconfigured", want: ""},
		{name: "removed", priorRetain: true, want: ""},
		{
			name:        "explicit empty",
			priorRetain: true,
			overrides:   map[string]cty.Value{"retain_resource_type": cty.SetValEmpty(cty.String)},
			want:        "",
		},
	} {
		t.Run("zone update "+tc.name, func(t *testing.T) {
			endpoint, recorder := testAccAliCloudAlbLoadBalancerUnitServer(t, func(action string, form map[string]string) map[string]interface{} {
				switch action {
				case "UpdateLoadBalancerZones":
					return map[string]interface{}{"RequestId": "test-request-id"}
				case "GetLoadBalancerAttribute":
					return testAccAliCloudAlbLoadBalancerReadResponse(nil, 2)
				default:
					return nil
				}
			})
			client := testAccAliCloudAlbLoadBalancerUnitClient(t, endpoint)
			r := alb.ResourceLoadBalancer()
			state := newPrior(t, 3, tc.priorRetain)
			raw, config := testAccAliCloudAlbLoadBalancerRawConfigWithAttrs(t, testAccAliCloudAlbLoadBalancerRawZones(2), "", false, tc.overrides)
			state.RawConfig = raw
			diff, err := r.Diff(context.Background(), state, config, nil)
			if err != nil || diff == nil {
				t.Fatalf("Diff() error = %v, diff = %#v", err, diff)
			}
			diff.RawConfig = raw
			diff.RawPlan = raw
			if _, diags := r.Apply(context.Background(), state, diff, client); diags.HasError() {
				t.Fatalf("Apply() error: %v", diags)
			}
			forms := recorder.byAction("UpdateLoadBalancerZones")
			if len(forms) != 1 {
				t.Fatalf("UpdateLoadBalancerZones calls = %d, want 1", len(forms))
			}
			testAccAliCloudAlbLoadBalancerAssertRetainResourceType(t, "UpdateLoadBalancerZones", forms[0], tc.want)
		})
	}

	for _, tc := range []struct {
		name        string
		priorRetain bool
		overrides   map[string]cty.Value
		want        string
	}{
		{
			name: "configured",
			overrides: map[string]cty.Value{
				"address_type":         cty.StringVal("Intranet"),
				"retain_resource_type": cty.SetVal([]cty.Value{cty.StringVal("eip")}),
			},
			want: "eip",
		},
		{name: "unconfigured", overrides: map[string]cty.Value{"address_type": cty.StringVal("Intranet")}, want: ""},
		{name: "removed", priorRetain: true, overrides: map[string]cty.Value{"address_type": cty.StringVal("Intranet")}, want: ""},
		{
			name:        "explicit empty",
			priorRetain: true,
			overrides: map[string]cty.Value{
				"address_type":         cty.StringVal("Intranet"),
				"retain_resource_type": cty.SetValEmpty(cty.String),
			},
			want: "",
		},
	} {
		t.Run("address type update "+tc.name, func(t *testing.T) {
			endpoint, recorder := testAccAliCloudAlbLoadBalancerUnitServer(t, func(action string, form map[string]string) map[string]interface{} {
				switch action {
				case "UpdateLoadBalancerAddressTypeConfig":
					return map[string]interface{}{"RequestId": "test-request-id"}
				case "GetLoadBalancerAttribute":
					return testAccAliCloudAlbLoadBalancerReadResponse(nil, 1)
				default:
					return nil
				}
			})
			client := testAccAliCloudAlbLoadBalancerUnitClient(t, endpoint)
			r := alb.ResourceLoadBalancer()
			state := newPrior(t, 1, tc.priorRetain)
			raw, config := testAccAliCloudAlbLoadBalancerRawConfigWithAttrs(t, testAccAliCloudAlbLoadBalancerRawZones(1), "", false, tc.overrides)
			state.RawConfig = raw
			diff, err := r.Diff(context.Background(), state, config, nil)
			if err != nil || diff == nil {
				t.Fatalf("Diff() error = %v, diff = %#v", err, diff)
			}
			diff.RawConfig = raw
			diff.RawPlan = raw
			if _, diags := r.Apply(context.Background(), state, diff, client); diags.HasError() {
				t.Fatalf("Apply() error: %v", diags)
			}
			forms := recorder.byAction("UpdateLoadBalancerAddressTypeConfig")
			if len(forms) != 1 {
				t.Fatalf("UpdateLoadBalancerAddressTypeConfig calls = %d, want 1", len(forms))
			}
			if forms[0]["AddressType"] != "Intranet" {
				t.Fatalf("UpdateLoadBalancerAddressTypeConfig AddressType = %q, want Intranet", forms[0]["AddressType"])
			}
			testAccAliCloudAlbLoadBalancerAssertRetainResourceType(t, "UpdateLoadBalancerAddressTypeConfig", forms[0], tc.want)
		})
	}

	t.Run("retain_resource_type alone does not call update APIs", func(t *testing.T) {
		endpoint, recorder := testAccAliCloudAlbLoadBalancerUnitServer(t, func(action string, form map[string]string) map[string]interface{} {
			switch action {
			case "GetLoadBalancerAttribute":
				return testAccAliCloudAlbLoadBalancerReadResponse(nil, 1)
			default:
				return nil
			}
		})
		client := testAccAliCloudAlbLoadBalancerUnitClient(t, endpoint)
		r := alb.ResourceLoadBalancer()
		state := newPrior(t, 1, false)
		raw, config := testAccAliCloudAlbLoadBalancerRawConfigWithAttrs(t, testAccAliCloudAlbLoadBalancerRawZones(1), "", false, map[string]cty.Value{
			"retain_resource_type": cty.SetVal([]cty.Value{cty.StringVal("eip")}),
		})
		state.RawConfig = raw
		diff, err := r.Diff(context.Background(), state, config, nil)
		if err != nil || diff == nil {
			t.Fatalf("Diff() error = %v, diff = %#v", err, diff)
		}
		diff.RawConfig = raw
		diff.RawPlan = raw
		if _, diags := r.Apply(context.Background(), state, diff, client); diags.HasError() {
			t.Fatalf("Apply() error: %v", diags)
		}
		if forms := recorder.byAction("UpdateLoadBalancerZones"); len(forms) != 0 {
			t.Fatalf("UpdateLoadBalancerZones calls = %d, want 0", len(forms))
		}
		if forms := recorder.byAction("UpdateLoadBalancerAddressTypeConfig"); len(forms) != 0 {
			t.Fatalf("UpdateLoadBalancerAddressTypeConfig calls = %d, want 0", len(forms))
		}
	})
}

func testAccAliCloudAlbLoadBalancerUnitClient(t *testing.T, endpoint string) *client.AliyunClient {
	t.Helper()
	for _, proxy := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(proxy, "")
	}
	t.Setenv("NO_PROXY", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	c, err := client.NewClient(&config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "Normal", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("alb", endpoint)
	return c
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
	err = resourceSchema.Create(d, &client.AliyunClient{})
	if err == nil || !strings.Contains(err.Error(), "bandwidth_package_id is still unknown at apply time") {
		t.Fatalf("expected unknown bandwidth_package_id create error, got %v", err)
	}
}
