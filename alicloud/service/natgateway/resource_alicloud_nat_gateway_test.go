package natgateway_test

import (
	"context"
	"fmt"
	"log"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/agiledragon/gomonkey/v2"
	client "github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	natgateway "github.com/aliyun/terraform-provider-alicloud/alicloud/service/natgateway"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	tfresource "github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func init() {
	resource.AddTestSweepers("alicloud_nat_gateway", &resource.Sweeper{
		Name: "alicloud_nat_gateway",
		F:    testSweepNatGateways,
		// When implemented, these should be removed firstly
		Dependencies: []string{
			"alicloud_cs_kubernetes",
		},
	})
}

func testSweepNatGateways(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting AliCloud client: %s", err)
	}
	client := rawClient.(*tfclient.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
		"tf_test_",
		"tf-test-",
	}

	var response map[string]interface{}
	action := "DescribeNatGateways"
	request := map[string]interface{}{
		"RegionId": client.RegionId,
	}
	request["PageSize"] = helper.PageSizeLarge
	request["PageNumber"] = 1
	natGatewayIds := make([]string, 0)
	for {
		response, err = client.RpcPost("Vpc", "2016-04-28", action, nil, request, true)
		if err != nil {
			return fmt.Errorf("Error retrieving Nat Gateways: %s", err)
		}

		resp, err := jsonpath.Get("$.NatGateways.NatGateway", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.NatGateways.NatGateway", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			name := fmt.Sprint(item["Name"])
			id := fmt.Sprint(item["NatGatewayId"])
			skip := true
			if !sweep.SweepAll() {
				for _, prefix := range prefixes {
					if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
						skip = false
						break
					}
				}
				if skip {
					log.Printf("[INFO] Skipping Nat Gateway: %s (%s)", name, id)
					continue
				}
			}
			natGatewayIds = append(natGatewayIds, id)
		}
		if len(result) < helper.PageSizeLarge {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}

	for _, id := range natGatewayIds {
		log.Printf("[INFO] Deleting Nat Gateway:  (%s)", id)
		action := "DeleteNatGateway"
		request := map[string]interface{}{
			"NatGatewayId": id,
			"RegionId":     client.RegionId,
		}
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			_, err = client.RpcPost("Vpc", "2016-04-28", action, nil, request, false)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"DependencyViolation.BandwidthPackages"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		if err != nil {
			log.Printf("[ERROR] Failed to delete Nat Gateway (%s): %v", id, err)
		}
	}
	return nil
}

func TestAccAliCloudNatGateway_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nat_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNatGatewayMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return natgateway.NewVpcService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeNatGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snatgateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNatGatewayBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"eu-central-1"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":           "${alicloud_vpc.default.id}",
					"nat_gateway_name": "${var.name}",
					"nat_type":         "Enhanced",
					"vswitch_id":       "${alicloud_vswitch.default.id}",
					"eip_bind_mode":    "MULTI_BINDED",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":           acctest.CHECKSET,
						"nat_gateway_name": name,
						"nat_type":         "Enhanced",
						"vswitch_id":       acctest.CHECKSET,
						"eip_bind_mode":    "MULTI_BINDED",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"specification": "Middle",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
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
					"nat_gateway_name": name + "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nat_gateway_name": name + "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"nat_type":   "Enhanced",
					"vswitch_id": "${alicloud_vswitch.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nat_type":   "Enhanced",
						"vswitch_id": acctest.CHECKSET,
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
					"eip_bind_mode": "NAT",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"eip_bind_mode": "NAT",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"deletion_protection": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deletion_protection": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"icmp_reply_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"icmp_reply_enabled": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"icmp_reply_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"icmp_reply_enabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"specification":    "Small",
					"description":      name,
					"nat_gateway_name": name,
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
					"deletion_protection": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"specification":       "",
						"description":         name,
						"nat_gateway_name":    name,
						"tags.%":              "2",
						"tags.Created":        "TF-update",
						"tags.For":            "Test-update",
						"deletion_protection": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "force"},
			},
		},
	})
}

func TestAccAliCloudNatGateway_CreateWithTags(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nat_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNatGatewayMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return natgateway.NewVpcService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeNatGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snatgateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNatGatewayBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"eu-central-1"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":           "${alicloud_vpc.default.id}",
					"nat_gateway_name": "${var.name}",
					"nat_type":         "Enhanced",
					"vswitch_id":       "${alicloud_vswitch.default.id}",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":           acctest.CHECKSET,
						"nat_gateway_name": name,
						"nat_type":         "Enhanced",
						"vswitch_id":       acctest.CHECKSET,
						"tags.%":           "2",
						"tags.Created":     "TF",
						"tags.For":         "Test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "force"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"Env":     "Prod",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     acctest.REMOVEKEY,
						"tags.Env":     "Prod",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "force"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.Env":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "force"},
			},
		},
	})
}

// CreateNatGateway rejects a tag whose value is empty, so a configuration with
// an empty-valued tag keeps the legacy binding: the non-empty tags ride on the
// CreateNatGateway request and the empty-valued tag is bound with TagResources
// once the gateway is created.
func TestAccAliCloudNatGateway_CreateWithEmptyTagValue(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nat_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNatGatewayMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return natgateway.NewVpcService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeNatGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snatgateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNatGatewayBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"eu-central-1"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":           "${alicloud_vpc.default.id}",
					"nat_gateway_name": "${var.name}",
					"nat_type":         "Enhanced",
					"vswitch_id":       "${alicloud_vswitch.default.id}",
					"tags": map[string]string{
						"Created": "TF",
						"Empty":   "",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":           acctest.CHECKSET,
						"nat_gateway_name": name,
						"nat_type":         "Enhanced",
						"vswitch_id":       acctest.CHECKSET,
						"tags.%":           "2",
						"tags.Created":     "TF",
						"tags.Empty":       "",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "force"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"Empty":   "",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.Empty":   "",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "force"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.Empty":   acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "force"},
			},
		},
	})
}

// CreateNatGateway rejects tags with an empty value, so the provider binds
// such tags through a TagResources call once the gateway is available. When
// that call is rejected, the gateway must stay managed with its ID instead of
// being deleted or forgotten: Terraform records the partially created gateway
// as tainted and the next plan replaces it instead of adopting an unlabeled
// gateway. TagResources rejects keys that start with the reserved "aliyun"
// prefix or exceed 128 characters; those tags never reach CreateNatGateway
// because their values are empty.
func TestAccAliCloudNatGateway_CreateEmptyTagValueTagResourcesFailure(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nat_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNatGatewayMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return natgateway.NewVpcService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeNatGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snatgateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNatGatewayBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"eu-central-1"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":           "${alicloud_vpc.default.id}",
					"nat_gateway_name": "${var.name}",
					"nat_type":         "Enhanced",
					"vswitch_id":       "${alicloud_vswitch.default.id}",
					"tags": map[string]string{
						"aliyunReserved":         "",
						strings.Repeat("k", 130): "",
					},
				}),
				ExpectError: regexp.MustCompile(`(?i)TagResources|InvalidTagKey|InvalidTagValue|InvalidParameter|SizeLimitExceeded`),
			},
			{
				// Core must keep the partially created gateway and mark it
				// tainted: an explicit refresh still finds it with its ID in
				// state instead of dropping an already billed gateway.
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				Check: func(s *tfresource.State) error {
					rs, ok := s.RootModule().Resources[resourceId]
					if !ok || rs.Primary == nil || rs.Primary.ID == "" {
						return fmt.Errorf("the failed create did not keep a managed gateway %s in state", resourceId)
					}
					if !rs.Primary.Tainted {
						return fmt.Errorf("the failed create must leave %s tainted", resourceId)
					}
					return nil
				},
			},
			{
				// The refreshed state carries no tags, so this tag-free
				// configuration matches it attribute for attribute: a non-empty
				// plan can then only come from the taint Terraform set on the
				// gateway whose create failed, which forces its replacement
				// instead of adopting it.
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				// The replacement apply recovers the gateway with a valid tag
				// set and converges to an empty plan before the import check.
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":           acctest.CHECKSET,
						"nat_gateway_name": name,
						"nat_type":         "Enhanced",
						"vswitch_id":       acctest.CHECKSET,
						"tags.%":           "1",
						"tags.Created":     "TF",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "force"},
			},
		},
	})
}

func TestAccAliCloudNatGateway_NetworkType(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nat_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNatGatewayMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return natgateway.NewVpcService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeNatGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snatgateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNatGatewayBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"eu-central-1"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":               "${alicloud_vpc.default.id}",
					"nat_gateway_name":     "${var.name}",
					"nat_type":             "Enhanced",
					"vswitch_id":           "${alicloud_vswitch.default.id}",
					"internet_charge_type": "PayByLcu",
					"network_type":         "intranet",
					"private_link_enabled": "true",
					"access_mode": []map[string]interface{}{
						{
							"mode_value":  "tunnel",
							"tunnel_type": "geneve",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":               acctest.CHECKSET,
						"nat_gateway_name":     name,
						"nat_type":             "Enhanced",
						"network_type":         "intranet",
						"internet_charge_type": "PayByLcu",
						"vswitch_id":           acctest.CHECKSET,
						"private_link_enabled": "true",
						"access_mode.#":        "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "force"},
			},
		},
	})
}

func TestAccAliCloudNatGateway_AvailabilityMode(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nat_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNatGatewayMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return natgateway.NewVpcService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeNatGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snatgateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNatGatewayBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"eu-central-1"})
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// availability_mode is set to CrossAZ (cross-zone DR), which is also the
				// API default, so this exercises the CrossAZ branch and confirms it is
				// read back correctly along with the Read wiring.
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":            "${alicloud_vpc.default.id}",
					"nat_gateway_name":  "${var.name}",
					"nat_type":          "Enhanced",
					"vswitch_id":        "${alicloud_vswitch.default.id}",
					"availability_mode": "CrossAZ",
					"force":             "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":            acctest.CHECKSET,
						"nat_gateway_name":  name,
						"nat_type":          "Enhanced",
						"vswitch_id":        acctest.CHECKSET,
						"availability_mode": "CrossAZ",
						"force":             "true",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "force"},
			},
		},
	})
}

// TestAccAliCloudNatGateway_AvailabilityModeSingleAZ covers explicitly setting
// availability_mode = SingleAZ (single-zone DR).
//
// NOTE: single-zone NAT is an account-level entitlement. On accounts without it,
// CreateNatGateway returns InvalidParameter.SingleZone ("current user not support
// create single zone nat"). This test pins the entitled account via
// ALICLOUD_ACCESS_KEY_1/SECRET_KEY_1: the keys are embedded in an explicit
// provider block so the default ALICLOUD_ACCESS_KEY cannot override them, and
// the env vars are also overridden so every SDK client init path uses the
// entitled account (mirrors resource_manager_handshake_acceptance_test.go).
func TestAccAliCloudNatGateway_AvailabilityModeSingleAZ(t *testing.T) {
	ak1 := strings.TrimSpace(os.Getenv("ALICLOUD_ACCESS_KEY_1"))
	sk1 := strings.TrimSpace(os.Getenv("ALICLOUD_SECRET_KEY_1"))
	if ak1 == "" || sk1 == "" {
		t.Skipf("Skipping: set ALICLOUD_ACCESS_KEY_1/SECRET_KEY_1 to run single-zone NAT on an entitled account")
	}
	// Override the default credential env so every code path that reads
	// ALICLOUD_ACCESS_KEY (acctest.PreCheck, SDK client init) uses the
	// single-zone-NAT-entitled account.
	os.Setenv("ALICLOUD_ACCESS_KEY", ak1)
	os.Setenv("ALICLOUD_SECRET_KEY", sk1)

	var v map[string]interface{}
	resourceId := "alicloud_nat_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNatGatewayMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return natgateway.NewVpcService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeNatGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snatgateway%d", acctest.DefaultRegionToTest, rand)
	// Explicit provider credentials so the default ALICLOUD_ACCESS_KEY cannot
	// override the single-zone-NAT-entitled account pinned by ALICLOUD_ACCESS_KEY_1.
	singleZoneNatDependence := func(n string) string {
		return fmt.Sprintf(`
	provider "alicloud" {
	  access_key = "%s"
	  secret_key = "%s"
	}

%s
`, ak1, sk1, AliCloudNatGatewayBasicDependence0(n))
	}
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, singleZoneNatDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"eu-central-1"})
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":            "${alicloud_vpc.default.id}",
					"nat_gateway_name":  "${var.name}",
					"nat_type":          "Enhanced",
					"vswitch_id":        "${alicloud_vswitch.default.id}",
					"availability_mode": "SingleAZ",
					"force":             "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":            acctest.CHECKSET,
						"nat_gateway_name":  name,
						"nat_type":          "Enhanced",
						"vswitch_id":        acctest.CHECKSET,
						"availability_mode": "SingleAZ",
						"force":             "true",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "force"},
			},
		},
	})
}

func TestAccAliCloudNatGateway_PayByLcu(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nat_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNatGatewayMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return natgateway.NewVpcService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeNatGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snatgateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNatGatewayBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"eu-central-1"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":               "${alicloud_vpc.default.id}",
					"nat_gateway_name":     "${var.name}",
					"internet_charge_type": "PayByLcu",
					"nat_type":             "Enhanced",
					"vswitch_id":           "${alicloud_vswitch.default.id}",
					"icmp_reply_enabled":   "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":               acctest.CHECKSET,
						"nat_gateway_name":     name,
						"internet_charge_type": "PayByLcu",
						"nat_type":             "Enhanced",
						"vswitch_id":           acctest.CHECKSET,
						"icmp_reply_enabled":   "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"specification": "Middle",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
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
					"nat_gateway_name": name + "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nat_gateway_name": name + "1",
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
					"deletion_protection": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deletion_protection": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description":      name,
					"nat_gateway_name": name,
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
					"deletion_protection": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"specification":       "",
						"description":         name,
						"nat_gateway_name":    name,
						"tags.%":              "2",
						"tags.Created":        "TF-update",
						"tags.For":            "Test-update",
						"deletion_protection": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "force"},
			},
		},
	})
}

// TestAccAliCloudNatGateway_defaultNatType reproduces the configuration from
// GitHub #5747: a gateway created without nat_type used to fail with the
// context-free PRICE.PRICING_PLAN_RESULT_NOT_FOUND / InvalidParameter because
// the create request was priced as the discontinued Normal offering. The
// create now defaults NatType to Enhanced, so the same configuration
// succeeds, and an explicit "Normal" is rejected at plan time with the reason
// instead of a server-side pricing refusal — both on a fresh create and on
// the replacement a ForceNew change (the vpc_id change in the last step)
// re-plans as a create. The PayByLcu variant of the same first create runs
// in its own test below: appending internet_charge_type in a second step
// whose first step may already read PayByLcu back does not guarantee a
// second create, so each variant is a first create of its own.
func TestAccAliCloudNatGateway_defaultNatType(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nat_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNatGatewayMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return natgateway.NewVpcService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeNatGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snatgateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNatGatewayBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"eu-central-1"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// An explicit "Normal" is rejected at plan time with the
				// reason instead of reaching the server, where Normal is no
				// longer sold. The plan error aborts the apply, so nothing
				// from this step's configuration is created.
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":           "${alicloud_vpc.default.id}",
					"nat_gateway_name": "${var.name}",
					"vswitch_id":       "${alicloud_vswitch.default.id}",
					"nat_type":         "Normal",
				}),
				ExpectError: regexp.MustCompile(`no longer sold`),
			},
			{
				// The customer's configuration: no nat_type, vswitch_id set.
				// The created gateway must be enhanced, not a Normal-priced
				// pricing refusal. The config is written out by hand because
				// the suite's config builder merges the per-step maps
				// cumulatively: the nat_type the first step set would survive
				// an omitted key here and re-trigger the plan rejection under
				// test.
				Config: fmt.Sprintf(`
%[1]s
resource "alicloud_nat_gateway" "default" {
	vpc_id           = alicloud_vpc.default.id
	vswitch_id       = alicloud_vswitch.default.id
	nat_gateway_name = var.name
}
`, AliCloudNatGatewayBasicDependence0(name)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":           acctest.CHECKSET,
						"nat_gateway_name": name,
						"nat_type":         "Enhanced",
						"vswitch_id":       acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "force"},
			},
			{
				// Rebuilding with an explicit "Normal": the vpc_id change is
				// ForceNew, so the replacement is re-planned as a create and
				// rejected with the reason there, before the existing
				// enhanced gateway is destroyed. The plan error also aborts
				// this step's apply, so the replacement vpc/vswitch are never
				// created.
				Config: fmt.Sprintf(`
%[1]s
resource "alicloud_vpc" "replacement" {
	vpc_name   = "tf-testacc-replacement-%[2]d"
	cidr_block = "192.168.0.0/16"
}
resource "alicloud_vswitch" "replacement" {
	vpc_id       = alicloud_vpc.replacement.id
	cidr_block   = "192.168.0.0/21"
	zone_id      = data.alicloud_zones.default.zones.0.id
	vswitch_name = "tf-testacc-replacement-%[2]d"
}
resource "alicloud_nat_gateway" "default" {
	vpc_id           = alicloud_vpc.replacement.id
	vswitch_id       = alicloud_vswitch.replacement.id
	nat_gateway_name = var.name
	nat_type         = "Normal"
}
`, AliCloudNatGatewayBasicDependence0(name), rand),
				ExpectError: regexp.MustCompile(`no longer sold`),
			},
		},
	})
}

// TestAccAliCloudNatGateway_payByLcuDefaultNatType is the second independent
// first-create variant of GitHub #5747: a gateway created without nat_type
// but with internet_charge_type = "PayByLcu", which only an enhanced gateway
// supports. The create must be sent with NatType=Enhanced — the request body
// is asserted by TestUnitNatGatewayCreateDefaultsNatTypeToEnhanced and its
// PayByLcu companion — so the create no longer hits the
// PayByLcu-only-enhanced InvalidParameter.
func TestAccAliCloudNatGateway_payByLcuDefaultNatType(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nat_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNatGatewayMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return natgateway.NewVpcService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeNatGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snatgateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNatGatewayBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"eu-central-1"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// The customer's second configuration: PayByLcu without
				// nat_type, as a first create of its own rather than a
				// second step that may not re-create anything.
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":               "${alicloud_vpc.default.id}",
					"nat_gateway_name":     "${var.name}",
					"vswitch_id":           "${alicloud_vswitch.default.id}",
					"internet_charge_type": "PayByLcu",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":               acctest.CHECKSET,
						"nat_gateway_name":     name,
						"nat_type":             "Enhanced",
						"vswitch_id":           acctest.CHECKSET,
						"internet_charge_type": "PayByLcu",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "force"},
			},
		},
	})
}

func TestAccAliCloudNatGateway_basic1(t *testing.T) {
	t.Skipf("The PrePaid Nat Gateway has not supported any more.")
	var v map[string]interface{}
	resourceId := "alicloud_nat_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNatGatewayMap2)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return natgateway.NewVpcService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeNatGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snatgateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNatGatewayBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"eu-central-1"})
			acctest.PreCheck(t)
			acctest.PreCheckWithTime(t, []int{1})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":               "${data.alicloud_vpcs.default.ids.0}",
					"name":                 name,
					"nat_type":             "Enhanced",
					"vswitch_id":           "${data.alicloud_vswitches.default.vswitches.0.id}",
					"description":          name,
					"network_type":         "internet",
					"payment_type":         "Subscription",
					"period":               "12",
					"internet_charge_type": "PayBySpec",
					"specification":        "Middle",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":               acctest.CHECKSET,
						"name":                 name,
						"nat_type":             "Enhanced",
						"vswitch_id":           acctest.CHECKSET,
						"description":          name,
						"network_type":         "internet",
						"payment_type":         acctest.CHECKSET,
						"internet_charge_type": "PayBySpec",
						"specification":        "Middle",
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
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "force"},
			},
		},
	})
}

func TestAccAliCloudNatGateway_basic2(t *testing.T) {
	t.Skipf("The PrePaid Nat Gateway has not supported any more.")
	var v map[string]interface{}
	resourceId := "alicloud_nat_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNatGatewayMap2)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return natgateway.NewVpcService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeNatGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snatgateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNatGatewayBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"eu-central-1"})
			acctest.PreCheck(t)
			acctest.PreCheckWithTime(t, []int{1})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":               "${data.alicloud_vpcs.default.ids.0}",
					"name":                 name,
					"nat_type":             "Enhanced",
					"vswitch_id":           "${data.alicloud_vswitches.default.vswitches.0.id}",
					"description":          name,
					"network_type":         "internet",
					"instance_charge_type": "PrePaid",
					"period":               "5",
					"internet_charge_type": "PayBySpec",
					"specification":        "Middle",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":               acctest.CHECKSET,
						"name":                 name,
						"nat_type":             "Enhanced",
						"vswitch_id":           acctest.CHECKSET,
						"description":          name,
						"network_type":         "internet",
						"instance_charge_type": acctest.CHECKSET,
						"internet_charge_type": "PayBySpec",
						"specification":        "Middle",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "force", "period"},
			},
		},
	})
}

var AliCloudNatGatewayMap0 = map[string]string{
	"description":          "",
	"dry_run":              acctest.NOSET,
	"force":                acctest.NOSET,
	"forward_table_ids":    acctest.CHECKSET,
	"internet_charge_type": "PayByLcu",
	"nat_type":             "Normal",
	"payment_type":         "PayAsYouGo",
	"period":               acctest.NOSET,
	"snat_table_ids":       acctest.CHECKSET,
	"specification":        "",
	"status":               "Available",
	"tags.%":               "0",
	"vswitch_id":           "",
	"deletion_protection":  "false",
}

func AliCloudNatGatewayBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_zones" "default" {
  		available_resource_creation = "VSwitch"
	}

	resource "alicloud_vpc" "default" {
		vpc_name   = var.name
  		cidr_block = "172.16.0.0/12"
	}

	resource "alicloud_vswitch" "default" {
  		vpc_id       = alicloud_vpc.default.id
		cidr_block   = "172.16.0.0/21"
  		zone_id      = data.alicloud_zones.default.zones.0.id
  		vswitch_name = var.name
	}
`, name)
}

// natGatewayUnitDescribeSingle returns a DescribeNatGateways payload whose
// single gateway is already Available and carries the identity fields Read
// dereferences.
func natGatewayUnitDescribeSingle(id string) map[string]interface{} {
	return map[string]interface{}{
		"NatGateways": map[string]interface{}{
			"NatGateway": []interface{}{
				map[string]interface{}{
					"NatGatewayId":       id,
					"Name":               "tf-test-unit-natgateway",
					"NatType":            "Enhanced",
					"InstanceChargeType": "PostPaid",
					"InternetChargeType": "PayByLcu",
					"NetworkType":        "internet",
					"Spec":               "",
					"Status":             "Available",
					"VpcId":              "vpc-mock",
					"DeletionProtection": false,
					"IcmpReplyEnabled":   false,
					"PrivateLinkEnabled": false,
					"ForwardTableIds":    map[string]interface{}{"ForwardTableId": []interface{}{}},
					"SnatTableIds":       map[string]interface{}{"SnatTableId": []interface{}{}},
					"NatGatewayPrivateInfo": map[string]interface{}{
						"VswitchId": "vsw-mock",
					},
				},
			},
		},
	}
}

// natGatewayUnitPatchCreate patches the tea-rpc dispatcher so CreateNatGateway
// is answered by create, while the reads that follow a successful create
// report describeID as Available. No real network call is made.
func natGatewayUnitPatchCreate(describeID string, create func(attempt int) (map[string]interface{}, error)) *gomonkey.Patches {
	attempt := 0
	return gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
		switch *action {
		case "CreateNatGateway":
			attempt++
			return create(attempt)
		case "DescribeNatGateways":
			return natGatewayUnitDescribeSingle(describeID), nil
		case "ListTagResources":
			return map[string]interface{}{"TagResources": map[string]interface{}{"TagResource": []interface{}{}}}, nil
		}
		return map[string]interface{}{}, nil
	})
}

// natGatewayUnitApplyCreate drives the public Diff/Apply create entry with a
// compressed create timeout. That timeout is the budget the CreateNatGateway
// retry loop runs under, so a slow mocked response can reproduce a create the
// server answered after its budget had already expired. The create budget also
// bounds the post-create Available wait, whose first poll happens after the
// helper's fixed five second delay, so it cannot be squeezed below that.
func natGatewayUnitApplyCreate(t *testing.T, rawClient *tfclient.AliyunClient, createTimeout time.Duration) (*terraform.InstanceState, error) {
	t.Helper()

	r := acctest.Provider.ResourcesMap["alicloud_nat_gateway"]
	config := terraform.NewResourceConfigRaw(map[string]interface{}{
		"vpc_id":           "vpc-mock",
		"vswitch_id":       "vsw-mock",
		"nat_type":         "Enhanced",
		"nat_gateway_name": "tf-test-unit-natgateway",
		"timeouts": []interface{}{
			map[string]interface{}{"create": createTimeout.String()},
		},
	})
	diff, err := r.Diff(context.Background(), nil, config, rawClient)
	if err != nil {
		t.Fatalf("building the create diff: %v", err)
	}
	state, diags := r.Apply(context.Background(), nil, diff, rawClient)
	if diags.HasError() {
		messages := make([]string, 0, len(diags))
		for _, d := range diags {
			if d.Severity == diag.Error {
				messages = append(messages, d.Summary)
			}
		}
		return state, fmt.Errorf("%s", strings.Join(messages, "; "))
	}
	return state, nil
}

// natGatewayUnitCreateBudget is long enough for the fixed five second delay
// before the first Available poll, so the grace cases below can assert state
// and error without the post-create wait masking the retry outcome.
const natGatewayUnitCreateBudget = 7 * time.Second

// The create retry must consume a CreateNatGateway response that lands just
// after the retry budget expired: helper.RetryWithPolicy abandons the
// in-flight attempt at the deadline and returns the context error, and
// dropping that late response would leave an orphaned gateway the next apply
// cannot adopt: the server-side dedup keys on the ClientToken, which a fresh
// apply rebuilds.
func TestUnitNatGatewayCreateRetryConsumesLateSuccessAfterDeadline(t *testing.T) {
	rawClient := unitTestMockClient(t)
	patches := natGatewayUnitPatchCreate("ngw-late", func(int) (map[string]interface{}, error) {
		// The server accepts the create but answers after the budget expired,
		// within the grace.
		time.Sleep(natGatewayUnitCreateBudget + 500*time.Millisecond)
		return map[string]interface{}{"NatGatewayId": "ngw-late"}, nil
	})
	defer patches.Reset()

	state, err := natGatewayUnitApplyCreate(t, rawClient, natGatewayUnitCreateBudget)
	if err != nil {
		t.Fatalf("expected the late response to be consumed, got error: %v", err)
	}
	if state == nil || state.ID != "ngw-late" {
		t.Fatalf("expected the late gateway ID in state, got: %#v", state)
	}
}

// A late attempt that fails must not replace the deadline error and must not
// leave an ID behind.
func TestUnitNatGatewayCreateRetryKeepsDeadlineErrorOnLateFailure(t *testing.T) {
	rawClient := unitTestMockClient(t)
	definitive := &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InvalidVpcId.NotFound"), Message: tea.String("late create failure")}
	patches := natGatewayUnitPatchCreate("", func(int) (map[string]interface{}, error) {
		time.Sleep(natGatewayUnitCreateBudget + 500*time.Millisecond)
		return nil, definitive
	})
	defer patches.Reset()

	state, err := natGatewayUnitApplyCreate(t, rawClient, natGatewayUnitCreateBudget)
	if err == nil || !strings.Contains(err.Error(), context.DeadlineExceeded.Error()) {
		t.Fatalf("expected the deadline error to stand, got: %v", err)
	}
	if strings.Contains(err.Error(), definitive.Error()) {
		t.Fatalf("the late attempt failure must not replace the deadline error: %v", err)
	}
	if state != nil && state.ID != "" {
		t.Fatalf("expected no managed ID, got: %s", state.ID)
	}
}

// The grace must expire: an attempt that stays silent past the grace keeps the
// deadline error instead of making the create wait forever.
func TestUnitNatGatewayCreateRetryKeepsDeadlineErrorAfterGraceExpiry(t *testing.T) {
	rawClient := unitTestMockClient(t)
	release := make(chan struct{})
	patches := natGatewayUnitPatchCreate("", func(int) (map[string]interface{}, error) {
		<-release
		return map[string]interface{}{"NatGatewayId": "ngw-too-late"}, nil
	})
	defer func() {
		close(release)
		patches.Reset()
	}()

	started := time.Now()
	state, err := natGatewayUnitApplyCreate(t, rawClient, natGatewayUnitCreateBudget)
	elapsed := time.Since(started)
	if err == nil || !strings.Contains(err.Error(), context.DeadlineExceeded.Error()) {
		t.Fatalf("expected the deadline error to stand, got: %v", err)
	}
	if state != nil && state.ID != "" {
		t.Fatalf("expected no managed ID, got: %s", state.ID)
	}
	// The abandoned attempt never answered, so the create returned only after
	// the 30s grace elapsed on top of the budget. Allow 10s of scheduling jitter,
	// but reject an implementation that extends the grace or waits for the attempt.
	if elapsed < natGatewayUnitCreateBudget+29*time.Second {
		t.Fatalf("the grace expiry must be waited out, returned after %v", elapsed)
	}
	if elapsed > natGatewayUnitCreateBudget+40*time.Second {
		t.Fatalf("the grace expiry must return within the scheduling tolerance, returned after %v", elapsed)
	}
}

// A response inside the budget is unaffected by the grace handling.
func TestUnitNatGatewayCreateRetrySuccessWithinBudgetUnchanged(t *testing.T) {
	rawClient := unitTestMockClient(t)
	patches := natGatewayUnitPatchCreate("ngw-immediate", func(int) (map[string]interface{}, error) {
		return map[string]interface{}{"NatGatewayId": "ngw-immediate"}, nil
	})
	defer patches.Reset()

	state, err := natGatewayUnitApplyCreate(t, rawClient, natGatewayUnitCreateBudget)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state == nil || state.ID != "ngw-immediate" {
		t.Fatalf("expected the gateway ID in state, got: %#v", state)
	}
}

// A non-deadline failure surfaces immediately and skips the grace.
func TestUnitNatGatewayCreateRetryNonDeadlineErrorSkipsGrace(t *testing.T) {
	rawClient := unitTestMockClient(t)
	definitive := &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InvalidVpcId.NotFound"), Message: tea.String("create rejected")}
	patches := natGatewayUnitPatchCreate("", func(int) (map[string]interface{}, error) {
		return nil, definitive
	})
	defer patches.Reset()

	started := time.Now()
	state, err := natGatewayUnitApplyCreate(t, rawClient, natGatewayUnitCreateBudget)
	if err == nil || !strings.Contains(err.Error(), "create rejected") {
		t.Fatalf("expected the attempt error to surface, got: %v", err)
	}
	if state != nil && state.ID != "" {
		t.Fatalf("expected no managed ID, got: %s", state.ID)
	}
	if elapsed := time.Since(started); elapsed >= 5*time.Second {
		t.Fatalf("a non-deadline error must surface without waiting the grace, waited %v", elapsed)
	}
}

// When the first attempt is retried and the second one is still in flight at
// the deadline, the grace must observe the latest attempt rather than the
// already-recorded failure of the first.
func TestUnitNatGatewayCreateRetryConsumesLateSuccessAfterRetry(t *testing.T) {
	rawClient := unitTestMockClient(t)
	throttled := &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("Throttling.User"), Message: tea.String("throttled")}
	patches := natGatewayUnitPatchCreate("ngw-second-attempt", func(attempt int) (map[string]interface{}, error) {
		if attempt == 1 {
			return nil, throttled
		}
		// Longer than the remaining budget whatever the throttling jitter, so
		// the second attempt is still in flight when the deadline fires.
		time.Sleep(natGatewayUnitCreateBudget + time.Second)
		return map[string]interface{}{"NatGatewayId": "ngw-second-attempt"}, nil
	})
	defer patches.Reset()

	state, err := natGatewayUnitApplyCreate(t, rawClient, natGatewayUnitCreateBudget)
	if err != nil {
		t.Fatalf("expected the second attempt's late response to be consumed, got error: %v", err)
	}
	if state == nil || state.ID != "ngw-second-attempt" {
		t.Fatalf("expected the second attempt's gateway ID in state, got: %#v", state)
	}
}

var AliCloudNatGatewayMap1 = map[string]string{
	"description":         "",
	"dry_run":             acctest.NOSET,
	"force":               acctest.NOSET,
	"forward_table_ids":   acctest.CHECKSET,
	"nat_type":            "Enhanced",
	"payment_type":        "PayAsYouGo",
	"period":              acctest.NOSET,
	"snat_table_ids":      acctest.CHECKSET,
	"status":              "Available",
	"tags.%":              "0",
	"deletion_protection": "false",
}

var AliCloudNatGatewayMap2 = map[string]string{
	"description":         acctest.CHECKSET,
	"dry_run":             acctest.NOSET,
	"force":               acctest.NOSET,
	"forward_table_ids":   acctest.CHECKSET,
	"nat_type":            acctest.CHECKSET,
	"payment_type":        acctest.CHECKSET,
	"snat_table_ids":      acctest.CHECKSET,
	"status":              "Available",
	"tags.%":              "0",
	"vswitch_id":          "",
	"deletion_protection": "false",
}

func AliCloudNatGatewayBasicDependence1(name string) string {
	return fmt.Sprintf(`
	variable "name" {
		default = "%s"
	}

	data "alicloud_vpcs" "default"	{
		name_regex = "default-NODELETING"
	}

	data "alicloud_vswitches" "default" {
		vpc_id = "${data.alicloud_vpcs.default.ids.0}"
	}
`, name)
}

// TestUnitAliCloudNatGatewayCreateTagsAndRetry covers the CreateNatGateway tag
// split: non-empty tags ride on the CreateNatGateway request while an
// empty-valued tag is bound through TagResources once the gateway is
// available, including the recovery behaviour when that binding fails (the
// gateway stays in the state and no delete is issued), and the bounded retry
// of the dependency-ready error codes on the create request, where the
// ClientToken must stay stable across attempts so a retried create replays
// the same logical request. All responses come from a mocked DoRequest, so
// no real network call is made.
func TestUnitAliCloudNatGatewayCreateTagsAndRetry(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	resourceSchema := schema.InternalMap(p["alicloud_nat_gateway"].Schema)
	rawClient := unitTestMockClient(t)

	newCreateData := func() *schema.ResourceData {
		d, _ := resourceSchema.Data(nil, nil)
		d.MarkNewResource()
		for key, value := range map[string]interface{}{
			"vpc_id":           "vpc-mock",
			"vswitch_id":       "vsw-mock",
			"nat_type":         "Enhanced",
			"nat_gateway_name": "tf-test-unit-natgateway",
			"tags":             map[string]interface{}{"Created": "TF", "Empty": ""},
		} {
			if err := d.Set(key, value); err != nil {
				t.Fatal(err)
			}
		}
		return d
	}

	describeNatGatewaysMock := map[string]interface{}{
		"NatGateways": map[string]interface{}{
			"NatGateway": []interface{}{
				map[string]interface{}{
					"NatGatewayId":       "ngw-mock",
					"Name":               "tf-test-unit-natgateway",
					"NatType":            "Enhanced",
					"InstanceChargeType": "PostPaid",
					"InternetChargeType": "PayByLcu",
					"NetworkType":        "internet",
					"Spec":               "",
					"Status":             "Available",
					"VpcId":              "vpc-mock",
					"DeletionProtection": false,
					"IcmpReplyEnabled":   false,
					"PrivateLinkEnabled": false,
					"ForwardTableIds":    map[string]interface{}{"ForwardTableId": []interface{}{}},
					"SnatTableIds":       map[string]interface{}{"SnatTableId": []interface{}{}},
					"NatGatewayPrivateInfo": map[string]interface{}{
						"VswitchId": "vsw-mock",
					},
				},
			},
		},
	}
	listTagResourcesMock := map[string]interface{}{
		"TagResources": map[string]interface{}{
			"TagResource": []interface{}{
				map[string]interface{}{"TagKey": "Created", "TagValue": "TF"},
				map[string]interface{}{"TagKey": "Empty", "TagValue": ""},
			},
		},
	}

	// natGatewayUnitRecorder captures the outgoing request bodies so the
	// subtests can assert which tags rode on CreateNatGateway and which went
	// through the post-create TagResources binding.
	type natGatewayUnitRecorder struct {
		createCalls  int
		createBodies []map[string]interface{}
		tagBodies    []map[string]interface{}
		deleteCalls  int
	}
	copyBody := func(body map[string]interface{}) map[string]interface{} {
		out := make(map[string]interface{}, len(body))
		for k, v := range body {
			out[k] = v
		}
		return out
	}
	mockError := func(code string) error {
		return &tea.SDKError{
			Code:       tea.String(code),
			Data:       tea.String(code),
			Message:    tea.String(code),
			StatusCode: tea.Int(400),
		}
	}
	// applyNatGatewayUnitPatch patches the tea-rpc client with a dispatcher
	// driven by the subtest options: the first CreateNatGateway call returns
	// createErrorCode when set, and every TagResources call returns
	// tagErrorCode when set.
	applyNatGatewayUnitPatch := func(rec *natGatewayUnitRecorder, createErrorCode, tagErrorCode string) *gomonkey.Patches {
		return gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, body map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			switch *action {
			case "CreateNatGateway":
				rec.createCalls++
				// Record every attempt, rejected or not, so the subtests can
				// assert the ClientToken stays stable across retries.
				rec.createBodies = append(rec.createBodies, copyBody(body))
				if rec.createCalls == 1 && createErrorCode != "" {
					return nil, mockError(createErrorCode)
				}
				return map[string]interface{}{"NatGatewayId": "ngw-mock"}, nil
			case "DescribeNatGateways":
				return describeNatGatewaysMock, nil
			case "TagResources":
				rec.tagBodies = append(rec.tagBodies, copyBody(body))
				if tagErrorCode != "" {
					return nil, mockError(tagErrorCode)
				}
				return map[string]interface{}{}, nil
			case "ListTagResources":
				return listTagResourcesMock, nil
			case "DeleteNatGateway":
				rec.deleteCalls++
				return map[string]interface{}{}, nil
			}
			return map[string]interface{}{}, nil
		})
	}

	t.Run("CreateSplitsEmptyValueTag", func(t *testing.T) {
		rec := &natGatewayUnitRecorder{}
		patches := applyNatGatewayUnitPatch(rec, "", "")
		defer patches.Reset()
		d := newCreateData()

		err := p["alicloud_nat_gateway"].Create(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
		assert.Equal(t, "ngw-mock", d.Id())

		// Only the non-empty tag rides on the CreateNatGateway request.
		assert.Equal(t, 1, rec.createCalls)
		assert.Equal(t, "Created", rec.createBodies[0]["Tag.1.Key"])
		assert.Equal(t, "TF", rec.createBodies[0]["Tag.1.Value"])
		for _, value := range rec.createBodies[0] {
			assert.NotEqual(t, "Empty", value)
		}

		// The empty-valued tag is bound through TagResources for the created gateway.
		assert.Equal(t, 1, len(rec.tagBodies))
		assert.Equal(t, "ngw-mock", rec.tagBodies[0]["ResourceId.1"])
		assert.Equal(t, "NATGATEWAY", rec.tagBodies[0]["ResourceType"])
		assert.Equal(t, "Empty", rec.tagBodies[0]["Tag.1.Key"])
		assert.Equal(t, "", rec.tagBodies[0]["Tag.1.Value"])
		assert.Equal(t, 0, rec.deleteCalls)
	})

	for _, code := range []string{"VpcStatusError", "OperationFailed.VSwitchStatusError", "IncorrectStatus.RouteTableStatus"} {
		t.Run("CreateRetry"+code, func(t *testing.T) {
			rec := &natGatewayUnitRecorder{}
			patches := applyNatGatewayUnitPatch(rec, code, "")
			defer patches.Reset()
			d := newCreateData()

			err := p["alicloud_nat_gateway"].Create(d, rawClient)
			patches.Reset()
			assert.Nil(t, err)
			assert.Equal(t, "ngw-mock", d.Id())
			// The dependency-ready error is retried instead of failing the create.
			assert.Equal(t, 2, rec.createCalls)
			// The ClientToken is built once outside the retry closure and stays
			// stable across attempts, so a retried create replays the same
			// logical request and the server-side idempotency dedup holds
			// instead of creating a duplicate billed gateway.
			assert.NotEmpty(t, rec.createBodies[0]["ClientToken"])
			assert.Equal(t, rec.createBodies[0]["ClientToken"], rec.createBodies[1]["ClientToken"])
			// The empty-valued tag still goes through the TagResources binding.
			assert.Equal(t, 1, len(rec.tagBodies))
			assert.Equal(t, "Empty", rec.tagBodies[0]["Tag.1.Key"])
		})
	}

	t.Run("TagFallbackFailureKeepsGateway", func(t *testing.T) {
		rec := &natGatewayUnitRecorder{}
		patches := applyNatGatewayUnitPatch(rec, "", "InvalidParameter.TagValue")
		defer patches.Reset()
		d := newCreateData()

		err := p["alicloud_nat_gateway"].Create(d, rawClient)
		patches.Reset()
		// The binding failure is reported...
		assert.NotNil(t, err)
		assert.True(t, strings.Contains(err.Error(), "TagResources"))
		// ...without deleting the gateway or clearing its ID. The gateway stays
		// in the state but is tainted, so the next apply replaces it (destroy
		// and recreate) rather than merely reconciling the tags.
		assert.Equal(t, "ngw-mock", d.Id())
		assert.Equal(t, 0, rec.deleteCalls)
	})
}

// natGatewayUnitCreateCapture holds the CreateNatGateway request body the
// recorder observed. It is a shared pointer rather than a plain map because
// the dispatcher closure fills it after the helper has already returned: a
// value return would hand the caller the nil snapshot taken at return time.
type natGatewayUnitCreateCapture struct {
	body map[string]interface{}
}

// natGatewayUnitCreateRecorder captures the outgoing CreateNatGateway body
// while answering it and the reads that follow, mirroring the dispatcher
// pattern of the retry tests above. No real network call is made.
func natGatewayUnitCreateRecorder(t *testing.T, createErr error) (*natGatewayUnitCreateCapture, *gomonkey.Patches) {
	t.Helper()
	captured := &natGatewayUnitCreateCapture{}
	patch := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, body map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
		switch *action {
		case "CreateNatGateway":
			captured.body = make(map[string]interface{}, len(body))
			for k, v := range body {
				captured.body[k] = v
			}
			if createErr != nil {
				return nil, createErr
			}
			return map[string]interface{}{"NatGatewayId": "ngw-default"}, nil
		case "DescribeNatGateways":
			return natGatewayUnitDescribeSingle("ngw-default"), nil
		case "ListTagResources":
			return map[string]interface{}{"TagResources": map[string]interface{}{"TagResource": []interface{}{}}}, nil
		}
		return map[string]interface{}{}, nil
	})
	return captured, patch
}

// A create without nat_type must be sent with NatType=Enhanced so the request
// is not priced as the discontinued Normal offering, and with VSwitchId in the
// body (GitHub #5747 repro).
func TestUnitNatGatewayCreateDefaultsNatTypeToEnhanced(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	resourceSchema := schema.InternalMap(p["alicloud_nat_gateway"].Schema)
	rawClient := unitTestMockClient(t)

	captured, patches := natGatewayUnitCreateRecorder(t, nil)
	defer patches.Reset()

	d, _ := resourceSchema.Data(nil, nil)
	d.MarkNewResource()
	for key, value := range map[string]interface{}{
		"vpc_id":           "vpc-mock",
		"vswitch_id":       "vsw-mock",
		"nat_gateway_name": "tf-test-unit-natgateway",
	} {
		if err := d.Set(key, value); err != nil {
			t.Fatal(err)
		}
	}

	err := p["alicloud_nat_gateway"].Create(d, rawClient)
	assert.Nil(t, err)
	assert.Equal(t, "ngw-default", d.Id())
	assert.Equal(t, "Enhanced", captured.body["NatType"])
	assert.Equal(t, "vsw-mock", captured.body["VSwitchId"])
}

// The PayByLcu variant of the same first create (the second configuration
// from GitHub #5747) must carry NatType=Enhanced and InternetChargeType=
// PayByLcu in the same request body: only an enhanced gateway supports
// PayByLcu, so a request priced as Normal fails at the server.
func TestUnitNatGatewayCreateSendsEnhancedWithPayByLcu(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	resourceSchema := schema.InternalMap(p["alicloud_nat_gateway"].Schema)
	rawClient := unitTestMockClient(t)

	captured, patches := natGatewayUnitCreateRecorder(t, nil)
	defer patches.Reset()

	d, _ := resourceSchema.Data(nil, nil)
	d.MarkNewResource()
	for key, value := range map[string]interface{}{
		"vpc_id":               "vpc-mock",
		"vswitch_id":           "vsw-mock",
		"nat_gateway_name":     "tf-test-unit-natgateway",
		"internet_charge_type": "PayByLcu",
	} {
		if err := d.Set(key, value); err != nil {
			t.Fatal(err)
		}
	}

	err := p["alicloud_nat_gateway"].Create(d, rawClient)
	assert.Nil(t, err)
	assert.Equal(t, "ngw-default", d.Id())
	assert.Equal(t, "Enhanced", captured.body["NatType"])
	assert.Equal(t, "PayByLcu", captured.body["InternetChargeType"])
	assert.Equal(t, "vsw-mock", captured.body["VSwitchId"])
}

// A create diff without nat_type must keep vswitch_id: the old suppression
// matched an unset nat_type (Get returns "") and dropped vswitch_id from the
// diff, so CreateNatGateway ran without VSwitchId.
func TestUnitNatGatewayCreateDiffKeepsVswitchWithoutNatType(t *testing.T) {
	rawClient := unitTestMockClient(t)
	r := acctest.Provider.ResourcesMap["alicloud_nat_gateway"]
	config := terraform.NewResourceConfigRaw(map[string]interface{}{
		"vpc_id":           "vpc-mock",
		"vswitch_id":       "vsw-mock",
		"nat_gateway_name": "tf-test-unit-natgateway",
	})

	diff, err := r.Diff(context.Background(), nil, config, rawClient)
	assert.Nil(t, err)
	if diff == nil {
		t.Fatalf("expected a create diff, got none")
	}
	vswitchDiff := diff.Attributes["vswitch_id"]
	if vswitchDiff == nil {
		t.Fatalf("expected vswitch_id in the create diff, attributes: %#v", diff.Attributes)
	}
	assert.Equal(t, "vsw-mock", vswitchDiff.New)
}

// Creating with nat_type = "Normal" must be rejected at plan time instead of
// reaching the server, where Normal is no longer sold.
func TestUnitNatGatewayDiffRejectsNormalOnCreate(t *testing.T) {
	rawClient := unitTestMockClient(t)
	r := acctest.Provider.ResourcesMap["alicloud_nat_gateway"]
	config := terraform.NewResourceConfigRaw(map[string]interface{}{
		"vpc_id":     "vpc-mock",
		"vswitch_id": "vsw-mock",
		"nat_type":   "Normal",
	})

	_, err := r.Diff(context.Background(), nil, config, rawClient)
	if err == nil || !strings.Contains(err.Error(), "no longer sold") {
		t.Fatalf("expected the create-with-Normal plan rejection, got: %v", err)
	}
}

// Changing an existing enhanced gateway back to "Normal" is no longer
// rejected at plan time: the create-time validation stays out of updates,
// so the request reaches UpdateNatGatewayNatType and the server answers it
// (Normal is discontinued server-side). The state here carries
// "access_mode.#" (see the note above the unchanged-Normal test) so the
// update plan is not mistaken for a replacement replay.
func TestUnitNatGatewayDiffLeavesUpdateToNormalToTheServer(t *testing.T) {
	rawClient := unitTestMockClient(t)
	r := acctest.Provider.ResourcesMap["alicloud_nat_gateway"]
	state := &terraform.InstanceState{
		ID: "ngw-mock",
		Attributes: map[string]string{
			"id":            "ngw-mock",
			"vpc_id":        "vpc-mock",
			"nat_type":      "Enhanced",
			"access_mode.#": "0",
		},
		RawConfig: cty.ObjectVal(map[string]cty.Value{
			"vpc_id":   cty.StringVal("vpc-mock"),
			"nat_type": cty.StringVal("Normal"),
		}),
	}
	config := terraform.NewResourceConfigRaw(map[string]interface{}{
		"vpc_id":   "vpc-mock",
		"nat_type": "Normal",
	})

	if _, err := r.SimpleDiff(context.Background(), state, config, rawClient); err != nil {
		t.Fatalf("a downgrade request must be left to the server, not rejected at plan time, got: %v", err)
	}
	if _, err := r.Diff(context.Background(), state, config, rawClient); err != nil {
		t.Fatalf("the legacy update diff must stay accepted at plan time too, got: %v", err)
	}
}

// The mock states that keep an existing gateway unchanged carry
// "access_mode.#": "0" because Read always writes the access_mode set, so a
// refreshed state carries the count key. A hand-written state without it
// makes the SDK plan the computed ForceNew set as NewComputed with
// RequiresNew, which replays the whole diff without state (handleRequiresNew)
// and turns these "existing gateway unchanged" scenarios into create-time
// validation.

// An existing Normal gateway that keeps nat_type untouched stays manageable:
// the plan is not rejected, so its state can still be updated or destroyed.
func TestUnitNatGatewayDiffKeepsExistingNormalUnchanged(t *testing.T) {
	rawClient := unitTestMockClient(t)
	r := acctest.Provider.ResourcesMap["alicloud_nat_gateway"]
	state := &terraform.InstanceState{
		ID: "ngw-mock",
		Attributes: map[string]string{
			"id":            "ngw-mock",
			"vpc_id":        "vpc-mock",
			"nat_type":      "Normal",
			"access_mode.#": "0",
		},
	}
	config := terraform.NewResourceConfigRaw(map[string]interface{}{
		"vpc_id":           "vpc-mock",
		"nat_gateway_name": "tf-test-unit-natgateway",
	})

	diff, err := r.Diff(context.Background(), state, config, rawClient)
	assert.Nil(t, err)
	if diff != nil {
		natTypeDiff := diff.Attributes["nat_type"]
		if natTypeDiff != nil && natTypeDiff.RequiresNew {
			t.Fatalf("an unchanged existing Normal gateway must not be planned for replacement: %#v", natTypeDiff)
		}
	}
}

// Creating a gateway that is (or defaults to) Enhanced without a vswitch must
// fail at plan time with a message that names the vswitch: the server rejects
// the same request at apply with a raw parameter error.
func TestUnitNatGatewayDiffRequiresVswitchForEnhancedCreate(t *testing.T) {
	rawClient := unitTestMockClient(t)
	r := acctest.Provider.ResourcesMap["alicloud_nat_gateway"]
	config := terraform.NewResourceConfigRaw(map[string]interface{}{
		"vpc_id":           "vpc-mock",
		"nat_gateway_name": "tf-test-unit-natgateway",
	})

	_, err := r.Diff(context.Background(), nil, config, rawClient)
	if err == nil || !strings.Contains(err.Error(), "`vswitch_id` is required") {
		t.Fatalf("expected the enhanced-without-vswitch plan rejection, got: %v", err)
	}
}

// natGatewayUnitUnknownValue mirrors the SDK's hcl2shim.UnknownVariableValue
// sentinel (see the hcl2shimUnknownValue note on the SDK v2 provider shim): a
// legacy ResourceConfig carrying it plans the attribute as NewComputed, which
// is how vswitch_id = alicloud_vswitch.default.id reads during CustomizeDiff
// when the vswitch is created in the same apply.
const natGatewayUnitUnknownValue = "74D93920-ED26-11E3-AC10-0800200C9A66"

// A vswitch_id that is not yet known at plan time — a reference to a vswitch
// created in the same apply, the pattern the document examples use — must not
// be rejected as a missing vswitch: GetOk reports it unset, so the plan
// defers to the apply-time value instead of erroring the create.
func TestUnitNatGatewayDiffDefersUnknownVswitchOnCreate(t *testing.T) {
	rawClient := unitTestMockClient(t)
	r := acctest.Provider.ResourcesMap["alicloud_nat_gateway"]
	config := terraform.NewResourceConfigRaw(map[string]interface{}{
		"vpc_id":           "vpc-mock",
		"vswitch_id":       natGatewayUnitUnknownValue,
		"nat_gateway_name": "tf-test-unit-natgateway",
	})

	diff, err := r.Diff(context.Background(), nil, config, rawClient)
	if err != nil {
		t.Fatalf("an unknown vswitch_id must not plan-error the create, got: %v", err)
	}
	if diff != nil {
		if vswitchDiff := diff.Attributes["vswitch_id"]; vswitchDiff == nil || !vswitchDiff.NewComputed {
			t.Fatalf("the sentinel vswitch_id must plan as NewComputed, got: %#v", vswitchDiff)
		}
	}
}

// A ForceNew change replaces the gateway: an existing Normal gateway whose
// vpc_id changed is a CreateNatGateway with an explicit Normal. Terraform
// Core plans that replacement in two rounds (the "plan contains replace, so
// re-plan against a null prior state" branch of node_resource_abstract_
// instance.go): the first round keeps the old id — the create-time
// validation deliberately stays out of it — and the re-planned create round
// rejects the explicit Normal before the old gateway is destroyed. The
// legacy flatmap path has no second Core round, so the SDK itself replays
// the replacement diff without state (schemaMap.Diff's handleRequiresNew)
// and lands on the same rejection.
func TestUnitNatGatewayDiffRejectsNormalOnReplacement(t *testing.T) {
	rawClient := unitTestMockClient(t)
	r := acctest.Provider.ResourcesMap["alicloud_nat_gateway"]
	state := &terraform.InstanceState{
		ID: "ngw-mock",
		Attributes: map[string]string{
			"id":            "ngw-mock",
			"vpc_id":        "vpc-old",
			"nat_type":      "Normal",
			"access_mode.#": "0",
		},
		RawConfig: cty.ObjectVal(map[string]cty.Value{
			"vpc_id":     cty.StringVal("vpc-new"),
			"vswitch_id": cty.StringVal("vsw-mock"),
			"nat_type":   cty.StringVal("Normal"),
		}),
	}
	config := terraform.NewResourceConfigRaw(map[string]interface{}{
		"vpc_id":     "vpc-new",
		"nat_type":   "Normal",
		"vswitch_id": "vsw-mock",
	})

	// The first round: the plan keeps the old id and must not error — the
	// replacement is still only proposed there.
	diff, err := r.SimpleDiff(context.Background(), state, config, rawClient)
	if err != nil {
		t.Fatalf("the first replacement round keeps the old id and must not error, got: %v", err)
	}
	if vpcDiff := diff.Attributes["vpc_id"]; vpcDiff == nil || !vpcDiff.RequiresNew {
		t.Fatalf("expected the vpc_id change to plan a replacement, got: %#v", vpcDiff)
	}

	// The re-planned create round Core runs for the replacement: a null
	// prior state, exactly like a fresh create.
	if _, err := r.SimpleDiff(context.Background(), nil, config, rawClient); err == nil || !strings.Contains(err.Error(), "no longer sold") {
		t.Fatalf("expected the re-planned replacement create to be rejected, got: %v", err)
	}

	// The legacy flatmap Diff replays the replacement without state and
	// reports the same rejection in one call.
	if _, err := r.Diff(context.Background(), state, config, rawClient); err == nil || !strings.Contains(err.Error(), "no longer sold") {
		t.Fatalf("expected the legacy replacement replay to be rejected, got: %v", err)
	}
}

// An existing Normal gateway whose configuration omits nat_type (it is
// Optional+Computed) and whose vpc_id changed plans a replacement. The first
// round keeps the old id and the omitted nat_type simply inherits the
// state's "Normal" there — an inherited value is not a request, so neither
// the first round nor the re-planned create round rejects it. On the
// re-planned create round (and on the legacy flatmap replay, which the SDK
// runs without state) the omitted nat_type plans as computed, and the
// replacement Create then sends the documented Enhanced default (see
// TestUnitNatGatewayCreateDefaultsNatTypeToEnhanced). SimpleDiff is the
// entry point the plugin protocol uses, with the raw configuration the
// protocol attaches to the state (nat_type null: the attribute is omitted).
func TestUnitNatGatewayDiffReplacementDefaultsOmittedNatTypeToEnhanced(t *testing.T) {
	rawClient := unitTestMockClient(t)
	r := acctest.Provider.ResourcesMap["alicloud_nat_gateway"]
	state := &terraform.InstanceState{
		ID: "ngw-mock",
		Attributes: map[string]string{
			"id":            "ngw-mock",
			"vpc_id":        "vpc-old",
			"nat_type":      "Normal",
			"access_mode.#": "0",
		},
		RawConfig: cty.ObjectVal(map[string]cty.Value{
			"vpc_id":     cty.StringVal("vpc-new"),
			"vswitch_id": cty.StringVal("vsw-mock"),
			"nat_type":   cty.NullVal(cty.String),
		}),
	}
	config := terraform.NewResourceConfigRaw(map[string]interface{}{
		"vpc_id":     "vpc-new",
		"vswitch_id": "vsw-mock",
	})

	// The first round: no rejection, the vpc_id change plans the
	// replacement, and nat_type is untouched — it is not in the diff.
	diff, err := r.SimpleDiff(context.Background(), state, config, rawClient)
	if err != nil {
		t.Fatalf("an omitted nat_type must not reject the replacement plan, got: %v", err)
	}
	if vpcDiff := diff.Attributes["vpc_id"]; vpcDiff == nil || !vpcDiff.RequiresNew {
		t.Fatalf("expected the vpc_id change to plan a replacement, got: %#v", vpcDiff)
	}
	if natTypeDiff := diff.Attributes["nat_type"]; natTypeDiff != nil {
		t.Fatalf("an omitted nat_type must not appear in the first-round replacement diff, got: %#v", natTypeDiff)
	}

	// The re-planned create round Core runs for the replacement: the
	// omitted nat_type is planned as computed, not rejected.
	replanDiff, err := r.SimpleDiff(context.Background(), nil, config, rawClient)
	if err != nil {
		t.Fatalf("the re-planned replacement create must not be rejected, got: %v", err)
	}
	if natTypeDiff := replanDiff.Attributes["nat_type"]; natTypeDiff == nil || !natTypeDiff.NewComputed {
		t.Fatalf("the re-planned replacement must defer the omitted nat_type to the create, got: %#v", natTypeDiff)
	}

	// The legacy flatmap Diff replays the replacement without state and
	// must not reject the omitted nat_type either.
	legacyDiff, err := r.Diff(context.Background(), state, config, rawClient)
	if err != nil {
		t.Fatalf("the legacy replacement replay must not reject the omitted nat_type either, got: %v", err)
	}
	if natTypeDiff := legacyDiff.Attributes["nat_type"]; natTypeDiff == nil || !natTypeDiff.NewComputed {
		t.Fatalf("the legacy replacement replay must defer the omitted nat_type to the create, got: %#v", natTypeDiff)
	}
}

// A tainted gateway is rebuilt from its unchanged configuration, and Terraform
// Core replans the rebuild as a create: it passes a null prior state to the
// provider (the ObjectTainted branch of node_resource_abstract_instance.go
// sets priorVal to null and only turns the result into a synthetic Replace
// afterwards), so the diff runs the create-time validation and the rebuild of
// a Normal gateway is rejected at plan time. The legacy flatmap path is the
// one place the rejection cannot fire: with InstanceState.Tainted the SDK
// (v2.40.1 helper/schema/schema.go, "if !result.DestroyTainted &&
// customizeDiff != nil") skips CustomizeDiff entirely — resource.go documents
// "Tainted resource: No runs (custom diff logic is skipped)" — so that path
// stays accepted at plan time and the apply-time discontinued-offering error
// guidance is the guard left for it.
func TestUnitNatGatewayDiffTaintedNormalRebuild(t *testing.T) {
	rawClient := unitTestMockClient(t)
	r := acctest.Provider.ResourcesMap["alicloud_nat_gateway"]
	// The unchanged configuration of the tainted Normal gateway.
	config := terraform.NewResourceConfigRaw(map[string]interface{}{
		"vpc_id":   "vpc-mock",
		"nat_type": "Normal",
	})

	// The replan Core requests for a tainted instance: the provider diffs
	// against a null prior state, exactly like a create.
	_, err := r.Diff(context.Background(), nil, config, rawClient)
	if err == nil || !strings.Contains(err.Error(), "no longer sold") {
		t.Fatalf("expected the tainted Normal rebuild to be rejected at plan time, got: %v", err)
	}

	// The legacy flatmap diff that carries Tainted=true skips CustomizeDiff,
	// so the plan itself must not error; the raw server error returned by the
	// rebuild Create is what guards that path.
	taintedState := &terraform.InstanceState{
		ID:      "ngw-mock",
		Tainted: true,
		Attributes: map[string]string{
			"id":            "ngw-mock",
			"vpc_id":        "vpc-mock",
			"nat_type":      "Normal",
			"access_mode.#": "0",
		},
	}
	if _, err := r.Diff(context.Background(), taintedState, config, rawClient); err != nil {
		t.Fatalf("the legacy tainted flatmap diff skips CustomizeDiff and must not error, got: %v", err)
	}
}

// A gateway whose state nat_type stayed empty (the read could not fill it)
// keeps the legacy vswitch_id suppression: surfacing the diff would only
// drive an UpdateNatGatewayNatType with an empty NatType.
func TestUnitNatGatewayDiffKeepsVswitchSuppressedWithoutNatType(t *testing.T) {
	rawClient := unitTestMockClient(t)
	r := acctest.Provider.ResourcesMap["alicloud_nat_gateway"]
	state := &terraform.InstanceState{
		ID: "ngw-mock",
		Attributes: map[string]string{
			"id":            "ngw-mock",
			"vpc_id":        "vpc-mock",
			"access_mode.#": "0",
		},
	}
	config := terraform.NewResourceConfigRaw(map[string]interface{}{
		"vpc_id":           "vpc-mock",
		"vswitch_id":       "vsw-mock",
		"nat_gateway_name": "tf-test-unit-natgateway",
	})

	diff, err := r.Diff(context.Background(), state, config, rawClient)
	assert.Nil(t, err)
	if diff != nil && diff.Attributes["vswitch_id"] != nil {
		t.Fatalf("vswitch_id must stay suppressed for an existing gateway with an empty state nat_type: %#v", diff.Attributes["vswitch_id"])
	}
}
