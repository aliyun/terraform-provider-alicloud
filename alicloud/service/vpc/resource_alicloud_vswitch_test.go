package vpc_test

import (
	"fmt"
	"log"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func init() {
	resource.AddTestSweepers("alicloud_vswitch", &resource.Sweeper{
		Name: "alicloud_vswitch",
		F:    testSweepVSwitches,
		// When implemented, these should be removed firstly
		Dependencies: []string{
			"alicloud_instance",
			"alicloud_db_instance",
			"alicloud_slb_load_balancer",
			"alicloud_ess_scaling_group",
			"alicloud_fc_service",
			"alicloud_cs_kubernetes",
			"alicloud_kvstore_instance",
			"alicloud_route_table_attachment",
			//"alicloud_havip",
			"alicloud_ecs_network_interface",
			"alicloud_drds_instance",
			"alicloud_elasticsearch_instance",
			"alicloud_vpn_gateway",
			"alicloud_mongodb_instance",
			"alicloud_mongodb_sharding_instance",
			// alicloud_gpdb_instance sweeper is not registered (only alicloud_gpdb_elastic_instance exists)
			"alicloud_yundun_dbaudit_instance",
			"alicloud_emr_cluster",
			"alicloud_polardb_cluster",
			"alicloud_hbase_instance",
			"alicloud_cassandra_cluster",
			"alicloud_network_acl",
			"alicloud_nat_gateway",
			// alicloud_alicloud_service_mesh_service_mesh and alicloud_nlb_load_balancer
			// sweepers are not registered; remove to avoid sweeper chain failure
		},
	})
}

func testSweepVSwitches(region string) error {
	rawClient, err := sharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	client := rawClient.(*connectivity.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
		"tf-example",
		"tf_example",
		"terraform-example",
	}
	action := "DescribeVSwitches"
	var response map[string]interface{}
	request := make(map[string]interface{})
	request["PageSize"] = helper.PageSizeLarge
	request["PageNumber"] = 1
	request["RegionId"] = client.RegionId
	vswitches := make([]map[string]interface{}, 0)
	for {
		response, err = client.RpcPost("Vpc", "2016-04-28", action, nil, request, true)
		if err != nil {
			log.Printf("[ERROR] Failed to retrieve VSwitch in service list: %s", err)
			return nil
		}

		resp, err := jsonpath.Get("$.VSwitches.VSwitch", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.VSwitches.VSwitch", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			vswitches = append(vswitches, item)
		}
		if len(result) < helper.PageSizeLarge {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}

	sweeped := false
	service := NewVpcService(client)
	for _, vsw := range vswitches {
		name := fmt.Sprint(vsw["VSwitchName"])
		id := fmt.Sprint(vsw["VSwitchId"])
		skip := true
		if !sweepAll() {
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
					skip = false
					break
				}
			}
			// If a vswitch name is set by other service, it should be fetched by vpc name and deleted.
			if skip {
				if need, err := needSweepVpc(service, fmt.Sprint(vsw["VpcId"]), ""); err == nil {
					skip = !need
				}
			}
			if skip {
				log.Printf("[INFO] Skipping VSwitch: %s (%s)", name, id)
				continue
			}
		}
		log.Printf("[INFO] Deleting VSwitch: %s (%s)", name, id)
		if err := sweepVSwitch(client, id); err != nil {
			log.Printf("[ERROR] Failed to delete VSwitch (%s (%s)): %s", name, id, err)
		} else {
			sweeped = true
		}
	}
	if sweeped {
		time.Sleep(5 * time.Second)
	}
	return nil
}

func TestAccAliCloudVPCVSwitch_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vswitch.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVswitchMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcService(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVswitch")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svswitch%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVswitchBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},

		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_id":    "${data.alicloud_zones.default.zones.0.id}",
					"vpc_id":     "${alicloud_vpc.default.id}",
					"cidr_block": "${cidrsubnet(alicloud_vpc.default.cidr_block, 4, 2)}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_id":    acctest.CHECKSET,
						"vpc_id":     acctest.CHECKSET,
						"cidr_block": acctest.CHECKSET,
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
					"description": name + "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vswitch_name": name + "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vswitch_name": name + "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name,
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
					"vswitch_name": "${var.name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":  name,
						"vswitch_name": name,
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudVPCVSwitch_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vswitch.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVswitchMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcService(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVswitch")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svswitch%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVswitchBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},

		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_id":      "${data.alicloud_zones.default.zones.0.id}",
					"vpc_id":       "${alicloud_vpc.default.id}",
					"cidr_block":   "${cidrsubnet(alicloud_vpc.default.cidr_block, 4, 2)}",
					"description":  name,
					"vswitch_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_id":      acctest.CHECKSET,
						"vpc_id":       acctest.CHECKSET,
						"cidr_block":   acctest.CHECKSET,
						"description":  name,
						"vswitch_name": name,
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

func TestAccAliCloudVPCVSwitch_basic2(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vswitch.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVswitchMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcService(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVswitch")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svswitch%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVswitchBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},

		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"availability_zone": "${data.alicloud_zones.default.zones.0.id}",
					"vpc_id":            "${alicloud_vpc.default.id}",
					"cidr_block":        "${cidrsubnet(alicloud_vpc.default.cidr_block, 4, 2)}",
					"description":       name,
					"name":              name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"availability_zone": acctest.CHECKSET,
						"vpc_id":            acctest.CHECKSET,
						"cidr_block":        acctest.CHECKSET,
						"description":       name,
						"name":              name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"name": name + "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name": name + "1",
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

func TestAccAliCloudVPCVSwitch_basic3(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vswitch.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVswitchMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcService(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVswitch")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svswitch%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVswitchBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},

		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"availability_zone":    "${data.alicloud_zones.default.zones.0.id}",
					"vpc_id":               "${alicloud_vpc.default.id}",
					"cidr_block":           "${cidrsubnet(alicloud_vpc.default.cidr_block, 4, 2)}",
					"enable_ipv6":          "true",
					"ipv6_cidr_block_mask": "64",
					"description":          name,
					"name":                 name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"availability_zone":    acctest.CHECKSET,
						"vpc_id":               acctest.CHECKSET,
						"cidr_block":           acctest.CHECKSET,
						"name":                 name,
						"ipv6_cidr_block_mask": "64",
						"ipv6_cidr_block":      acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"enable_ipv6", "ipv6_cidr_block_mask"},
			},
		},
	})
}

func TestAccAliCloudVPCVSwitch_basic4(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vswitch.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVswitchMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcService(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVswitch")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svswitch%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVswitchBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},

		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"availability_zone": "${data.alicloud_zones.default.zones.0.id}",
					"vpc_id":            "${alicloud_vpc.default.id}",
					"cidr_block":        "${cidrsubnet(alicloud_vpc.default.cidr_block, 4, 2)}",
					"description":       name,
					"name":              name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"availability_zone": acctest.CHECKSET,
						"vpc_id":            acctest.CHECKSET,
						"cidr_block":        acctest.CHECKSET,
						"name":              name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ipv6":          "true",
					"ipv6_cidr_block_mask": "8",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_ipv6":          "true",
						"ipv6_cidr_block_mask": "8",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ipv6": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_ipv6": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ipv6":          "true",
					"ipv6_cidr_block_mask": "10",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_ipv6":          "true",
						"ipv6_cidr_block_mask": "10",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"enable_ipv6", "ipv6_cidr_block_mask"},
			},
		},
	})
}

func TestAccAliCloudVPCVSwitch_basic5(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vswitch.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVswitchMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcService(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVswitch")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svswitch%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVswitchBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},

		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"availability_zone": "${data.alicloud_zones.default.zones.0.id}",
					"vpc_id":            "${alicloud_vpc.default.id}",
					"cidr_block":        "${cidrsubnet(alicloud_vpc.default.cidr_block, 4, 2)}",
					"description":       name,
					"name":              name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"availability_zone": acctest.CHECKSET,
						"vpc_id":            acctest.CHECKSET,
						"cidr_block":        acctest.CHECKSET,
						"name":              name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ipv6":          "true",
					"ipv6_cidr_block_mask": "8",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_ipv6":          "true",
						"ipv6_cidr_block_mask": "8",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_cidr_block_mask": "10",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv6_cidr_block_mask": "10",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ipv6":          acctest.REMOVEKEY,
					"ipv6_cidr_block_mask": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_ipv6":          acctest.REMOVEKEY,
						"ipv6_cidr_block_mask": acctest.REMOVEKEY,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ipv6": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_ipv6": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"availability_zone":    "${data.alicloud_zones.default.zones.0.id}",
					"vpc_id":               "${alicloud_vpc.default.id}",
					"cidr_block":           "${cidrsubnet(alicloud_vpc.default.cidr_block, 4, 2)}",
					"enable_ipv6":          "true",
					"ipv6_cidr_block_mask": "6",
					"description":          name,
					"name":                 name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"availability_zone":    acctest.CHECKSET,
						"vpc_id":               acctest.CHECKSET,
						"cidr_block":           acctest.CHECKSET,
						"enable_ipv6":          "true",
						"name":                 name,
						"ipv6_cidr_block_mask": "6",
						"ipv6_cidr_block":      acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"enable_ipv6", "ipv6_cidr_block_mask"},
			},
		},
	})
}

// TestAccAliCloudVPCVSwitch_ipv6MaskRemoval — scenario ① (mask removal).
// With ipv6_cidr_block_mask as Optional-only, removing it from config drove the int
// to 0 with HasChange=true, so the Update sent "Ipv6CidrBlock":0 to
// ModifyVSwitchAttribute and the backend re-assigned subnet 0 (reproduced bug).
// After making the attribute Optional+Computed, removing it from config produces NO
// diff (Terraform keeps the prior value), HasChange is false, the block is skipped,
// and no Ipv6CidrBlock is sent — so the already-assigned IPv6 CIDR must stay
// unchanged. We capture the assigned CIDR after step 0 and assert it does not change
// after the mask is removed: fails on the old (Optional-only) code, passes with the
// Computed fix.
func TestAccAliCloudVPCVSwitch_ipv6MaskRemoval(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vswitch.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVswitchMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcService(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVswitch")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svswitch%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVswitchBasicDependence0)

	var ipv6Before string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			// Step 0: create the vswitch with IPv6 enabled and an explicit mask = 1 (user scenario).
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_id":              "${data.alicloud_zones.default.zones.0.id}",
					"vpc_id":               "${alicloud_vpc.default.id}",
					"cidr_block":           "${cidrsubnet(alicloud_vpc.default.cidr_block, 4, 2)}",
					"enable_ipv6":          "true",
					"ipv6_cidr_block_mask": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_id":              acctest.CHECKSET,
						"vpc_id":               acctest.CHECKSET,
						"cidr_block":           acctest.CHECKSET,
						"enable_ipv6":          "true",
						"ipv6_cidr_block_mask": "1",
						"ipv6_cidr_block":      acctest.CHECKSET,
					}),
					// Capture the IPv6 CIDR the backend assigned, so we can assert it is not changed below.
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok {
							return fmt.Errorf("resource not found: %s", resourceId)
						}
						ipv6Before = rs.Primary.Attributes["ipv6_cidr_block"]
						return nil
					},
				),
			},
			// Step 1: remove ONLY ipv6_cidr_block_mask from the config (enable_ipv6 stays true).
			// Per the report, the Modify API must not carry Ipv6CidrBlock, so the assigned
			// IPv6 CIDR must stay identical. If the bug exists, the provider sends
			// Ipv6CidrBlock=0 and the CIDR flips to subnet 0, failing this assertion.
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_cidr_block_mask": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPtr(resourceId, "ipv6_cidr_block", &ipv6Before),
				),
			},
		},
	})
}

// TestAccAliCloudVPCVSwitch_ipv6MaskSetZero — scenario ② (explicit mask = 0).
// After making ipv6_cidr_block_mask Optional+Computed, this checks whether a user can
// still EXPLICITLY set the mask to 0. On SDK v1.17.2 (no GetRawConfig) the zero value
// of an Optional+Computed int is the ambiguous case, so this is exactly what might
// regress. We create with mask=1, then set mask=0, and expect it to take effect:
// ipv6_cidr_block_mask=0 in state AND the backend re-assigns subnet 0 (ipv6_cidr_block
// changes from the captured value). The tf-debug.log confirms whether
// ModifyVSwitchAttribute actually received Ipv6CidrBlock:0. If v1 swallows the explicit
// 0, this test fails and tells us Computed alone is not enough to keep 0 settable.
func TestAccAliCloudVPCVSwitch_ipv6MaskSetZero(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vswitch.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVswitchMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcService(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVswitch")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svswitch%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVswitchBasicDependence0)

	var ipv6Before string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			// Step 0: create with IPv6 enabled and an explicit mask = 1.
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_id":              "${data.alicloud_zones.default.zones.0.id}",
					"vpc_id":               "${alicloud_vpc.default.id}",
					"cidr_block":           "${cidrsubnet(alicloud_vpc.default.cidr_block, 4, 2)}",
					"enable_ipv6":          "true",
					"ipv6_cidr_block_mask": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_ipv6":          "true",
						"ipv6_cidr_block_mask": "1",
						"ipv6_cidr_block":      acctest.CHECKSET,
					}),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok {
							return fmt.Errorf("resource not found: %s", resourceId)
						}
						ipv6Before = rs.Primary.Attributes["ipv6_cidr_block"]
						return nil
					},
				),
			},
			// Step 1: explicitly set mask = 0 (enable_ipv6 stays true). Desired behaviour:
			// the 0 is applied (ipv6_cidr_block_mask=0) and the backend re-assigns subnet 0,
			// so ipv6_cidr_block changes. If the explicit 0 is swallowed, both checks fail.
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_cidr_block_mask": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv6_cidr_block_mask": "0",
					}),
					func(s *terraform.State) error {
						got := s.RootModule().Resources[resourceId].Primary.Attributes["ipv6_cidr_block"]
						if got == ipv6Before {
							return fmt.Errorf("ipv6_cidr_block did not change after setting mask=0 (still %q): the explicit 0 was not pushed to the backend", got)
						}
						return nil
					},
				),
			},
		},
	})
}

func TestAccAliCloudVPCVSwitch_enableIpv6FalseAfterComputedTrue(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vswitch.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVswitchMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcService(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVswitch")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svswitch%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVswitchBasicDependence0)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_id":              "${data.alicloud_zones.default.zones.0.id}",
					"vpc_id":               "${alicloud_vpc.default.id}",
					"cidr_block":           "${cidrsubnet(alicloud_vpc.default.cidr_block, 4, 2)}",
					"ipv6_cidr_block_mask": "4",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "enable_ipv6", "true"),
					resource.TestCheckResourceAttr(resourceId, "ipv6_cidr_block_mask", "4"),
					resource.TestCheckResourceAttrSet(resourceId, "ipv6_cidr_block"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ipv6":          false,
					"ipv6_cidr_block_mask": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "enable_ipv6", "false"),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok {
							return fmt.Errorf("resource not found: %s", resourceId)
						}
						if got := rs.Primary.Attributes["ipv6_cidr_block"]; got != "" {
							return fmt.Errorf("expected ipv6_cidr_block to be empty after enable_ipv6=false, got %q", got)
						}
						return nil
					},
				),
			},
		},
	})
}

func TestAccAliCloudVPCVSwitch_ipv6EnableZeroMaskFromDisabled(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vswitch.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVswitchMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcService(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVswitch")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svswitch%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVswitchBasicDependence0)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_id":    "${data.alicloud_zones.default.zones.0.id}",
					"vpc_id":     "${alicloud_vpc.default.id}",
					"cidr_block": "${cidrsubnet(alicloud_vpc.default.cidr_block, 4, 2)}",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "enable_ipv6", "false"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ipv6":          true,
					"ipv6_cidr_block_mask": 0,
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "enable_ipv6", "true"),
					resource.TestCheckResourceAttr(resourceId, "ipv6_cidr_block_mask", "0"),
					resource.TestCheckResourceAttrSet(resourceId, "ipv6_cidr_block"),
				),
			},
		},
	})
}

// TestAccAliCloudVPCVSwitch_ipv6EnableNoMask: enabling IPv6 on an existing vswitch
// (enable_ipv6 false -> true) WITHOUT ipv6_cidr_block_mask must fail fast with a clear
// provider error — instead of silently sending Ipv6CidrBlock=0 (forcing subnet 0) or
// letting the backend return the opaque MissingParam.Ipv6CidrBlock. The ModifyVSwitchAttribute
// API requires Ipv6CidrBlock whenever EnableIPv6=true.
func TestAccAliCloudVPCVSwitch_ipv6EnableNoMask(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vswitch.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVswitchMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcService(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVswitch")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svswitch%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVswitchBasicDependence0)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			// Step 0: create the vswitch without IPv6.
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_id":    "${data.alicloud_zones.default.zones.0.id}",
					"vpc_id":     "${alicloud_vpc.default.id}",
					"cidr_block": "${cidrsubnet(alicloud_vpc.default.cidr_block, 4, 2)}",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "enable_ipv6", "false"),
				),
			},
			// Step 1: enable IPv6 with NO ipv6_cidr_block_mask -> must error (not silently use 0).
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ipv6": true,
				}),
				ExpectError: regexp.MustCompile("ipv6_cidr_block_mask.*is required when enabling"),
			},
		},
	})
}

// TestAccAliCloudVPCVSwitch_ipv6EnableWithMask: enabling IPv6 on an existing vswitch WITH
// ipv6_cidr_block_mask set works normally — Ipv6CidrBlock is sent with the user's value.
func TestAccAliCloudVPCVSwitch_ipv6EnableWithMask(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vswitch.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVswitchMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcService(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVswitch")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svswitch%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVswitchBasicDependence0)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			// Step 0: create the vswitch without IPv6.
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_id":    "${data.alicloud_zones.default.zones.0.id}",
					"vpc_id":     "${alicloud_vpc.default.id}",
					"cidr_block": "${cidrsubnet(alicloud_vpc.default.cidr_block, 4, 2)}",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "enable_ipv6", "false"),
				),
			},
			// Step 1: enable IPv6 WITH a mask -> succeeds.
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ipv6":          true,
					"ipv6_cidr_block_mask": 8,
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "enable_ipv6", "true"),
					resource.TestCheckResourceAttr(resourceId, "ipv6_cidr_block_mask", "8"),
					resource.TestCheckResourceAttrSet(resourceId, "ipv6_cidr_block"),
				),
			},
		},
	})
}

// TestAccAliCloudVPCVSwitch_ipv6MaskWhileDisabled: setting/changing ipv6_cidr_block_mask while
// IPv6 is disabled (enable_ipv6 is not true and not changing) must NOT enable IPv6. The mask
// only takes effect when enable_ipv6 is true; it must never silently turn IPv6 on by itself.
func TestAccAliCloudVPCVSwitch_ipv6MaskWhileDisabled(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vswitch.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVswitchMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcService(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVswitch")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svswitch%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVswitchBasicDependence0)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			// Step 0: create without IPv6.
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_id":    "${data.alicloud_zones.default.zones.0.id}",
					"vpc_id":     "${alicloud_vpc.default.id}",
					"cidr_block": "${cidrsubnet(alicloud_vpc.default.cidr_block, 4, 2)}",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "enable_ipv6", "false"),
				),
			},
			// Step 1: set ipv6_cidr_block_mask but DON'T enable IPv6 -> IPv6 must stay disabled
			// (enable_ipv6 stays false); the mask is recorded but has no effect.
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_cidr_block_mask": 8,
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "enable_ipv6", "false"),
					resource.TestCheckResourceAttr(resourceId, "ipv6_cidr_block_mask", "8"),
				),
			},
		},
	})
}

func TestAccAliCloudVPCVSwitch_ipv6ReenableSameMaskAfterDisable(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vswitch.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVswitchMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcService(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVswitch")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svswitch%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVswitchBasicDependence0)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_id":              "${data.alicloud_zones.default.zones.0.id}",
					"vpc_id":               "${alicloud_vpc.default.id}",
					"cidr_block":           "${cidrsubnet(alicloud_vpc.default.cidr_block, 4, 2)}",
					"enable_ipv6":          true,
					"ipv6_cidr_block_mask": 4,
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "enable_ipv6", "true"),
					resource.TestCheckResourceAttr(resourceId, "ipv6_cidr_block_mask", "4"),
					resource.TestCheckResourceAttrSet(resourceId, "ipv6_cidr_block"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ipv6":          false,
					"ipv6_cidr_block_mask": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "enable_ipv6", "false"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ipv6":          true,
					"ipv6_cidr_block_mask": 4,
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "enable_ipv6", "true"),
					resource.TestCheckResourceAttr(resourceId, "ipv6_cidr_block_mask", "4"),
					resource.TestCheckResourceAttrSet(resourceId, "ipv6_cidr_block"),
				),
			},
		},
	})
}

func TestAccAliCloudVPCVSwitch_isDefault(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vswitch.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVswitchMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcService(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVswitch")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svswitch%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudVswitchBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"is_default": "true",
					"zone_id":    "${data.alicloud_zones.default.zones.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_id": acctest.CHECKSET,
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

func TestAccAliCloudVPCVSwitch_isDefault_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vswitch.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVswitchMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcService(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVswitch")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svswitch%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudVswitchBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"is_default": "true",
					"zone_id":    "${data.alicloud_zones.default.zones.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_id": acctest.CHECKSET,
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

var AlicloudVswitchMap0 = map[string]string{}

func AlicloudVswitchBasicDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
			default = "%s"
		}

resource "alicloud_vpc" "default" {
  vpc_name   = "tf-testacc"
  cidr_block = "172.16.0.0/12"
  enable_ipv6 = "true"
}
data "alicloud_zones" "default" {
	available_resource_creation= "VSwitch"
}
`, name)
}

var AliCloudVswitchMap1 = map[string]string{
	"vpc_id":     acctest.CHECKSET,
	"cidr_block": acctest.CHECKSET,
}

func AliCloudVswitchBasicDependence1(name string) string {
	return fmt.Sprintf(`
	variable "name" {
		default = "%s"
	}

	data "alicloud_zones" "default" {
		available_resource_creation= "VSwitch"
	}
`, name)
}

func TestUnitAlicloudVPCVSwitch(t *testing.T) {
	p := Provider().ResourcesMap
	d, _ := schema.InternalMap(p["alicloud_vswitch"].Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p["alicloud_vswitch"].Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	dCreateCompletion, _ := schema.InternalMap(p["alicloud_vswitch"].Schema).Data(nil, nil)
	dCreateCompletion.MarkNewResource()
	for key, value := range map[string]interface{}{
		"cidr_block":        "cidr_block",
		"description":       "description",
		"vswitch_name":      "vswitch_name",
		"name":              "name",
		"availability_zone": "availability_zone",
		"zone_id":           "zone_id",
		"vpc_id":            "vpc_id",
	} {
		err := dCreate.Set(key, value)
		assert.Nil(t, err)
		err = d.Set(key, value)
		assert.Nil(t, err)

	}
	for keyCompletion, valueCompletion := range map[string]interface{}{
		"name":              "name",
		"availability_zone": "availability_zone",
	} {
		err := dCreateCompletion.Set(keyCompletion, valueCompletion)
		assert.Nil(t, err)
		err = d.Set(keyCompletion, valueCompletion)
		assert.Nil(t, err)

	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*connectivity.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"VSwitchId":   "MockId",
		"CidrBlock":   "cidr_block",
		"Description": "description",
		"Status":      "Available",
		"Tags": map[string]interface{}{
			"key": "value",
		},
		"VSwitchName": "vswitch_name",
		"Name":        "vswitch_name",
		"VpcId":       "vpc_id",
		"ZoneId":      "zone_id",
		//ListTagResources
		"TagResources": map[string]interface{}{
			"TagResource": []interface{}{
				map[string]interface{}{
					"ResourceId":   "resource_id",
					"ResourceType": "resource_type",
					"TagKey":       "tag_key",
					"TagValue":     "tag_value",
				},
			},
		},
	}

	responseMock := map[string]func(errorCode string) (map[string]interface{}, error){
		"RetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       helper.String(errorCode),
				Data:       helper.String(errorCode),
				Message:    helper.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"NoRetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       helper.String(errorCode),
				Data:       helper.String(errorCode),
				Message:    helper.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"CreateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			result["VSwitchId"] = "MockId"
			return result, nil
		},
		"UpdateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"DeleteNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"ReadNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
	}
	// Create
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "NewVpcClient", func(_ *connectivity.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAliCloudVpcVswitchCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("CreateAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["Normal"]("")
		})
		err := resourceAliCloudVpcVswitchCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("CreateNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := resourceAliCloudVpcVswitchCreate(dCreate, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	t.Run("CreateCompletioNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := resourceAliCloudVpcVswitchCreate(dCreateCompletion, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Update
	t.Run("UpdateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "NewVpcClient", func(_ *connectivity.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})

		err := resourceAliCloudVpcVswitchUpdate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateModifyVSwitchAttributeAbnormal", func(t *testing.T) {
		diff := sdktf.NewInstanceDiff()
		for _, key := range []string{"description", "vswitch_name", "name"} {
			diff.Attributes[key] = &sdktf.ResourceAttrDiff{Old: "OldValue", New: "NewValue"}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_vswitch"].Schema).Data(nil, diff)
		resourceData1.SetId("MockId")
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["Normal"]("")
		})
		err := resourceAliCloudVpcVswitchUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateModifyVSwitchAttributeNormal", func(t *testing.T) {
		diff := sdktf.NewInstanceDiff()
		for _, key := range []string{"description", "vswitch_name", "name", "tags"} {
			switch p["alicloud_vswitch"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &sdktf.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &sdktf.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &sdktf.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &sdktf.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &sdktf.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_vswitch"].Schema).Data(d.State(), diff)
		resourceData1.SetId("MockId")
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		err := resourceAliCloudVpcVswitchUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	t.Run("UpdateSetResourceTagsAbnormal", func(t *testing.T) {
		diff := sdktf.NewInstanceDiff()
		for _, key := range []string{"description", "vswitch_name", "name", "tags"} {
			switch p["alicloud_vswitch"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &sdktf.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &sdktf.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &sdktf.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &sdktf.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &sdktf.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_vswitch"].Schema).Data(nil, diff)
		resourceData1.SetId("MockId")
		retryFlag := false
		noRetryFlag := false
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		patcheSetResourceTags := gomonkey.ApplyMethod(reflect.TypeOf(NewVpcService(nil)), "SetResourceTags", func(*VpcService, *schema.ResourceData, string) error {
			_, err := responseMock["NoRetryError"]("NoRetryError")
			return err
		})
		err := resourceAliCloudVpcVswitchUpdate(resourceData1, rawClient)
		patcheDorequest.Reset()
		patcheSetResourceTags.Reset()
		assert.NotNil(t, err)
	})

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "NewVpcClient", func(_ *connectivity.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAliCloudVpcVswitchDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("DeleteMockAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("RetryableError")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("InvalidRegionId.NotFound")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := resourceAliCloudVpcVswitchDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("DeleteMockNormalExpectedErrors", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("InvalidVSwitchId.NotFound")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("InvalidRegionId.NotFound")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := resourceAliCloudVpcVswitchDelete(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	t.Run("DeleteMockNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("RetryableError")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("InvalidRegionId.NotFound")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := resourceAliCloudVpcVswitchDelete(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Read
	t.Run("ReadListTagResourcesAbnormal", func(t *testing.T) {
		d.SetId("MockId")
		d.Set("cidr_block", "cidr_block")
		d.Set("description", "description")
		d.Set("vswitch_name", "vswitch_name")
		d.Set("status", "Status")
		d.Set("name", "name")
		d.Set("vpc_id", "vpc_id")
		d.Set("zone_id", "zone_id")
		d.Set("availability_zone", "zone_id")
		d.Set("tags", "tags")
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			retryFlag := false
			noRetryFlag := false
			if retryFlag {
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["ReadNormal"]("")
		})
		patcheListTagResources := gomonkey.ApplyMethod(reflect.TypeOf(NewVpcService(nil)), "ListTagResources", func(*VpcService, string, string) (interface{}, error) {
			return responseMock["NoRetryError"]("NoRetryError")
		})
		err := resourceAliCloudVpcVswitchRead(d, rawClient)
		patcheDorequest.Reset()
		patcheListTagResources.Reset()
		assert.NotNil(t, err)
	})

	t.Run("ReadMockAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			retryFlag := false
			noRetryFlag := true
			if retryFlag {
				return responseMock["RetryError"]("InvalidVSwitchId.NotFound")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := resourceAliCloudVpcVswitchRead(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
}

// Case 3078
func TestAccAliCloudVPCVSwitch_basic3078(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vswitch.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpcVswitchMap3078)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVpcVswitch")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcvswitch%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpcVswitchBasicDependence3078)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"is_default":   "false",
					"zone_id":      "${data.alicloud_zones.default.zones.0.id}",
					"vpc_id":       "${alicloud_vpc.OeB4be.id}",
					"cidr_block":   "172.16.0.0/24",
					"vswitch_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_id":      acctest.CHECKSET,
						"vpc_id":       acctest.CHECKSET,
						"cidr_block":   "172.16.0.0/24",
						"vswitch_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "test",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vswitch_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vswitch_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "test-update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description":          "test",
					"zone_id":              "${data.alicloud_zones.default.zones.0.id}",
					"vpc_id":               "${alicloud_vpc.OeB4be.id}",
					"cidr_block":           "172.16.0.0/24",
					"vswitch_name":         name + "_update",
					"ipv6_cidr_block_mask": "8",
					"vpc_ipv6_cidr_block":  "${alicloud_vpc.OeB4be.ipv6_cidr_block}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":          "test",
						"zone_id":              acctest.CHECKSET,
						"vpc_id":               acctest.CHECKSET,
						"cidr_block":           "172.16.0.0/24",
						"vswitch_name":         name + "_update",
						"ipv6_cidr_block_mask": "8",
						"vpc_ipv6_cidr_block":  acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"enable_ipv6", "ipv6_cidr_block_mask", "vpc_ipv6_cidr_block"},
			},
		},
	})
}

var AlicloudVpcVswitchMap3078 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AlicloudVpcVswitchBasicDependence3078(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}
resource "alicloud_vpc" "OeB4be" {
  vpc_name    = var.name
  enable_ipv6 = true
  cidr_block  = "172.16.0.0/12"
}
data "alicloud_zones" "default" {
	available_resource_creation= "VSwitch"
}
`, name)
}

// Case 3078  twin
func TestAccAliCloudVPCVSwitch_basic3078_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vswitch.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpcVswitchMap3078)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVpcVswitch")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcvswitch%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpcVswitchBasicDependence3078)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"is_default":           "false",
					"description":          "test-update",
					"zone_id":              "${data.alicloud_zones.default.zones.0.id}",
					"vpc_id":               "${alicloud_vpc.OeB4be.id}",
					"cidr_block":           "172.16.0.0/24",
					"vswitch_name":         name,
					"ipv6_cidr_block_mask": "8",
					"vpc_ipv6_cidr_block":  "${alicloud_vpc.OeB4be.ipv6_cidr_block}",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":          "test-update",
						"zone_id":              acctest.CHECKSET,
						"vpc_id":               acctest.CHECKSET,
						"cidr_block":           "172.16.0.0/24",
						"vswitch_name":         name,
						"ipv6_cidr_block_mask": "8",
						"vpc_ipv6_cidr_block":  acctest.CHECKSET,
						"tags.%":               "2",
						"tags.Created":         "TF",
						"tags.For":             "Test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"enable_ipv6", "ipv6_cidr_block_mask", "vpc_ipv6_cidr_block"},
			},
		},
	})
}
