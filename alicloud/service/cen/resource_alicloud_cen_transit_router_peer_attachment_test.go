package cen_test

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cen"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func TestAccAliCloudCenTransitRouterPeerAttachment_basic(t *testing.T) {
	resourceId := "alicloud_cen_transit_router_peer_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCenTransitRouterPeerAttachmentMap)
	testAccCheck := ra.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccCenTransitRouterPeerAttachment%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCenTransitRouterPeerAttachmentBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, connectivity.CenTRSupportRegions)
		},

		CheckDestroy:      testAccCheckCenTransitRouterPeerAttachmentDestroy,
		ProviderFactories: acctest.SDKProviderFactoriesMultiRegion(3),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"cen_id":                         "${alicloud_cen_instance.default.id}",
					"transit_router_id":              "${alicloud_cen_transit_router.default_0.transit_router_id}",
					"peer_transit_router_id":         "${alicloud_cen_transit_router.default_1.transit_router_id}",
					"peer_transit_router_region_id":  cenTRPeerAttachmentAltRegion(),
					"transit_router_attachment_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cen_id":                         acctest.CHECKSET,
						"peer_transit_router_id":         acctest.CHECKSET,
						"transit_router_id":              acctest.CHECKSET,
						"peer_transit_router_region_id":  cenTRPeerAttachmentAltRegion(),
						"transit_router_attachment_name": name,
					}),
				),
			},
			// This step can not work in the multi region.
			//{
			//	ResourceName:            resourceId,
			//	ImportState:             true,
			//	ImportStateVerify:       true,
			//	ImportStateVerifyIgnore: []string{"dry_run"},
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"transit_router_attachment_description": "tf-testaccdescription",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"transit_router_attachment_description": "tf-testaccdescription",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"transit_router_attachment_name": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"transit_router_attachment_name": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_publish_route_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_publish_route_enabled": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cen_bandwidth_package_id": "${alicloud_cen_bandwidth_package.default.id}",
					"bandwidth":                `2`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cen_bandwidth_package_id": acctest.CHECKSET,
						"bandwidth":                "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_publish_route_enabled":            `true`,
					"bandwidth":                             `5`,
					"transit_router_attachment_description": "desp",
					"transit_router_attachment_name":        name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_publish_route_enabled":            "true",
						"bandwidth":                             "5",
						"transit_router_attachment_description": "desp",
						"transit_router_attachment_name":        name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"default_link_type": "Gold",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"default_link_type": "Gold",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "acceptance test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
						"Updated": "TF",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "3",
						"tags.Created": "TF",
						"tags.For":     "acceptance test",
						"tags.Updated": "TF",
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
						"tags.Updated": acctest.REMOVEKEY,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudCenTransitRouterPeerAttachment_basic1(t *testing.T) {
	resourceId := "alicloud_cen_transit_router_peer_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCenTransitRouterPeerAttachmentMap)
	testAccCheck := ra.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccCenTransitRouterPeerAttachment%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCenTransitRouterPeerAttachmentBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, connectivity.CenTRSupportRegions)
		},

		CheckDestroy:      testAccCheckCenTransitRouterPeerAttachmentDestroy,
		ProviderFactories: acctest.SDKProviderFactoriesMultiRegion(3),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"cen_id":                                "${alicloud_cen_instance.default.id}",
					"transit_router_id":                     "${alicloud_cen_transit_router.default_0.transit_router_id}",
					"peer_transit_router_id":                "${alicloud_cen_transit_router.default_1.transit_router_id}",
					"peer_transit_router_region_id":         cenTRPeerAttachmentAltRegion(),
					"transit_router_peer_attachment_name":   name,
					"auto_publish_route_enabled":            "false",
					"bandwidth":                             `5`,
					"cen_bandwidth_package_id":              "${alicloud_cen_bandwidth_package.default.id}",
					"dry_run":                               "false",
					"transit_router_attachment_description": "desp",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cen_id":                                acctest.CHECKSET,
						"peer_transit_router_id":                acctest.CHECKSET,
						"transit_router_id":                     acctest.CHECKSET,
						"peer_transit_router_region_id":         cenTRPeerAttachmentAltRegion(),
						"transit_router_peer_attachment_name":   name,
						"auto_publish_route_enabled":            "false",
						"bandwidth":                             `5`,
						"cen_bandwidth_package_id":              acctest.CHECKSET,
						"dry_run":                               "false",
						"transit_router_attachment_description": "desp",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"transit_router_peer_attachment_name": name + "_Update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"transit_router_peer_attachment_name": name + "_Update",
					}),
				),
			},
		},
	})
}

var AliCloudCenTransitRouterPeerAttachmentMap = map[string]string{
	"auto_publish_route_enabled":            acctest.CHECKSET,
	"bandwidth":                             acctest.CHECKSET,
	"cen_bandwidth_package_id":              "",
	"cen_id":                                acctest.CHECKSET,
	"dry_run":                               acctest.NOSET,
	"force":                                 acctest.NOSET,
	"peer_transit_router_id":                acctest.CHECKSET,
	"peer_transit_router_region_id":         cenTRPeerAttachmentAltRegion(),
	"resource_type":                         "TR",
	"status":                                "Attached",
	"transit_router_attachment_description": "",
	"transit_router_attachment_name":        acctest.CHECKSET,
	"transit_router_id":                     acctest.CHECKSET,
}

func testAccCheckCenTransitRouterPeerAttachmentDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	cenServiceV2 := cen.NewCenServiceV2(client)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_cen_transit_router_peer_attachment" {
			continue
		}
		_, err := cenServiceV2.DescribeCenTransitRouterPeerAttachment(rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return err
		}
		return fmt.Errorf("CEN Transit Router Peer Attachment still exists: %s", rs.Primary.ID)
	}
	return nil
}

func testAccCheckCenTransitRouterPeerAttachmentExistsWithProviders(n string, res map[string]interface{}, providers *[]*schema.Provider) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("No alicloud_cen_transit_router_peer_attachment ID is set")
		}
		for _, provider := range *providers {
			if provider.Meta() == nil {
				continue
			}

			client := provider.Meta().(*connectivity.AliyunClient)
			cbnService := cen.NewCbnService(client)

			resp, err := cbnService.DescribeCenTransitRouterPeerAttachment(rs.Primary.ID)
			if err != nil {
				if errs.NotFoundError(err) {
					continue
				}
				return err
			}
			res = resp
			return nil
		}
		return fmt.Errorf("alicloud_cen_transit_router_peer_attachment not found")
	}
}

func testAccCheckCenTransitRouterPeerAttachmentDestroyWithProviders(providers *[]*schema.Provider) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, provider := range *providers {
			if provider.Meta() == nil {
				continue
			}
			if err := testAccCheckCenTransitRouterPeerAttachmentDestroyWithProvider(s, provider); err != nil {
				return err
			}
		}
		return nil
	}
}

func testAccCheckCenTransitRouterPeerAttachmentDestroyWithProvider(s *terraform.State, provider *schema.Provider) error {

	client := provider.Meta().(*connectivity.AliyunClient)
	cbnService := cen.NewCbnService(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_cen_transit_router_peer_attachment" {
			continue
		}
		resp, err := cbnService.DescribeCenTransitRouterPeerAttachment(rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return err
		} else {
			return fmt.Errorf("Transit Router Attachment still exist,  ID %s ", fmt.Sprint(resp["TransitRouterAttachmentId"]))
		}
	}

	return nil
}

// cenTRPeerAttachmentAltRegion returns the region used by the alicloudalt
// provider in the ACC dependency templates. A transit router is unique per
// region on one CEN, so the alternate must differ from the effective default
// test region: when ALICLOUD_REGION is unset the suite defaults the region to
// cn-beijing, which collides with the historically hardcoded alternate
// cn-beijing and makes alicloud_cen_transit_router.default_1 fail with
// InstanceExist.TransitRouterInstance. In every other case the historical
// cn-beijing alternate is kept so regular CI region coverage is unchanged.
func cenTRPeerAttachmentAltRegion() string {
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	if region == "cn-beijing" {
		return "cn-hangzhou"
	}
	return "cn-beijing"
}

func AliCloudCenTransitRouterPeerAttachmentBasicDependence(name string) string {
	return fmt.Sprintf(`

variable "name" {
	default = "%s"
}

%s

resource "alicloud_cen_instance" "default" {
  name = var.name
  protection_level = "REDUCED"
}

resource "alicloud_cen_bandwidth_package" "default" {
  bandwidth                  = 5
  cen_bandwidth_package_name = var.name
  geographic_region_a_id     = "China"
  geographic_region_b_id     = "China"
}

resource "alicloud_cen_bandwidth_package_attachment" "default" {
  instance_id          = alicloud_cen_instance.default.id
  bandwidth_package_id = alicloud_cen_bandwidth_package.default.id
}

resource "alicloud_cen_transit_router" "default_0" {
  cen_id = alicloud_cen_bandwidth_package_attachment.default.instance_id
  transit_router_name = "${var.name}-00"
}

resource "alicloud_cen_transit_router" "default_1" {
  provider = alicloudalt
  cen_id = alicloud_cen_transit_router.default_0.cen_id
  transit_router_name = "${var.name}-01"
}

`, name, acctest.ConfigAlternateRegionProvider(cenTRPeerAttachmentAltRegion()))
}

// ForceDependence extends BasicDependence with a transit router route table
// and a route table association attached to the peer attachment under test,
// so the force case exercises the deletion flow with the dependency graph
// present in the configuration. The dependency lives in a template function
// instead of an inline fmt.Sprintf concatenation because the coverage rate
// scanner terminates Test function tracking at column-zero braces.
func AliCloudCenTransitRouterPeerAttachmentForceDependence(name string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_cen_transit_router_route_table" "default" {
  transit_router_id = alicloud_cen_transit_router.default_0.transit_router_id
}

resource "alicloud_cen_transit_router_route_table_association" "default" {
  transit_router_attachment_id  = alicloud_cen_transit_router_peer_attachment.default.transit_router_attachment_id
  transit_router_route_table_id = alicloud_cen_transit_router_route_table.default.transit_router_route_table_id
}
`, AliCloudCenTransitRouterPeerAttachmentBasicDependence(name))
}

func AliCloudCenTransitRouterPeerAttachmentBasicDependenceMutile(name string) string {
	return fmt.Sprintf(`

variable "name" {
	default = "%s"
}

%s

resource "alicloud_cen_instance" "default" {
  provider = alicloudalt2
  name = var.name
  protection_level = "REDUCED"
}

resource "alicloud_cen_bandwidth_package" "default" {
  provider = alicloudalt2
  bandwidth                  = 5
  cen_bandwidth_package_name = var.name
  geographic_region_a_id     = "China"
  geographic_region_b_id     = "China"
}

resource "alicloud_cen_bandwidth_package_attachment" "default" {
  provider = alicloudalt2
  instance_id          = alicloud_cen_instance.default.id
  bandwidth_package_id = alicloud_cen_bandwidth_package.default.id
}

resource "alicloud_cen_transit_router" "default_0" {
  provider = alicloudalt2
  cen_id = alicloud_cen_bandwidth_package_attachment.default.instance_id
  transit_router_name = "${var.name}-00"
}

resource "alicloud_cen_transit_router" "default_1" {
  cen_id = alicloud_cen_transit_router.default_0.cen_id
  transit_router_name = "${var.name}-01"
}

`, name, acctest.ConfigNamedRegionalProvider(acctest.ProviderNameAlicloudAlt2, "eu-central-1"))
}

func TestAccAliCloudCenTransitRouterPeerAttachment_basic2(t *testing.T) {
	resourceId := "alicloud_cen_transit_router_peer_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCenTransitRouterPeerAttachmentMap)
	testAccCheck := ra.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccCenTransitRouterPeerAttachment%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCenTransitRouterPeerAttachmentBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, connectivity.CenTRSupportRegions)
		},

		CheckDestroy:      testAccCheckCenTransitRouterPeerAttachmentDestroy,
		ProviderFactories: acctest.SDKProviderFactoriesMultiRegion(3),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_type":                  "TR",
					"cen_id":                         "${alicloud_cen_instance.default.id}",
					"transit_router_id":              "${alicloud_cen_transit_router.default_0.transit_router_id}",
					"peer_transit_router_id":         "${alicloud_cen_transit_router.default_1.transit_router_id}",
					"peer_transit_router_region_id":  cenTRPeerAttachmentAltRegion(),
					"transit_router_attachment_name": name,
					"bandwidth":                      "5",
					"bandwidth_type":                 "DataTransfer",
					"default_link_type":              "Platinum",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cen_id":                         acctest.CHECKSET,
						"peer_transit_router_id":         acctest.CHECKSET,
						"transit_router_id":              acctest.CHECKSET,
						"resource_type":                  "TR",
						"peer_transit_router_region_id":  cenTRPeerAttachmentAltRegion(),
						"transit_router_attachment_name": name,
						"bandwidth_type":                 "DataTransfer",
						"default_link_type":              "Platinum",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"default_link_type": "Gold",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"default_link_type": "Gold",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth_type":           "BandwidthPackage",
					"cen_bandwidth_package_id": "${alicloud_cen_bandwidth_package.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth_type":           "BandwidthPackage",
						"cen_bandwidth_package_id": acctest.CHECKSET,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudCenTransitRouterPeerAttachment_force(t *testing.T) {
	resourceId := "alicloud_cen_transit_router_peer_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCenTransitRouterPeerAttachmentMap)
	testAccCheck := ra.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccCenTransitRouterPeerAttachment%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCenTransitRouterPeerAttachmentForceDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, connectivity.CenTRSupportRegions)
		},

		CheckDestroy:      testAccCheckCenTransitRouterPeerAttachmentDestroy,
		ProviderFactories: acctest.SDKProviderFactoriesMultiRegion(3),
		Steps: []resource.TestStep{
			{
				// Step 1 keeps force unset: the shared
				// AliCloudCenTransitRouterPeerAttachmentMap holds
				// "force": NOSET, so this step asserts the attribute stays
				// absent from state when it is not configured.
				Config: testAccConfig(map[string]interface{}{
					"cen_id":                              "${alicloud_cen_instance.default.id}",
					"transit_router_id":                   "${alicloud_cen_transit_router.default_0.transit_router_id}",
					"peer_transit_router_id":              "${alicloud_cen_transit_router.default_1.transit_router_id}",
					"peer_transit_router_region_id":       cenTRPeerAttachmentAltRegion(),
					"transit_router_peer_attachment_name": name,
					"bandwidth":                           `5`,
					"cen_bandwidth_package_id":            "${alicloud_cen_bandwidth_package.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cen_id":                 acctest.CHECKSET,
						"peer_transit_router_id": acctest.CHECKSET,
						"transit_router_id":      acctest.CHECKSET,
						// This case configures cen_bandwidth_package_id (unlike the
						// basic family that leaves it unset), so override the shared
						// map's empty expectation.
						"cen_bandwidth_package_id":            acctest.CHECKSET,
						"peer_transit_router_region_id":       cenTRPeerAttachmentAltRegion(),
						"transit_router_peer_attachment_name": name,
					}),
				),
			},
			{
				// Step 2 switches force to true; the final destroy of the
				// attachment then issues DeleteTransitRouterPeerAttachment
				// with Force = true. Terraform destroys resources in reverse
				// apply order, so the route table association that references
				// the attachment is destroyed BEFORE the attachment itself
				// and no dependency is left at deletion time. The case
				// therefore verifies the deletion request succeeds with
				// force = true and the resource reaches the deleted state; it
				// does NOT verify force-deletion semantics while dependencies
				// still exist. Request-level assertions for the Force
				// parameter are covered by the DeleteForceRequest subtests in
				// TestUnitAliCloudCenTransitRouterPeerAttachment.
				Config: testAccConfig(map[string]interface{}{
					"force": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"force": "true",
					}),
				),
			},
		},
	})
}

func TestUnitAliCloudCenTransitRouterPeerAttachment(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	d, _ := schema.InternalMap(p["alicloud_cen_transit_router_peer_attachment"].Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p["alicloud_cen_transit_router_peer_attachment"].Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	for key, value := range map[string]interface{}{
		"cen_id":                                "cen_id",
		"transit_router_id":                     "transit_router_id",
		"peer_transit_router_id":                "peer_transit_router_id",
		"peer_transit_router_region_id":         "cn-beijing",
		"transit_router_attachment_name":        "transit_router_attachment_name",
		"auto_publish_route_enabled":            false,
		"bandwidth":                             2,
		"bandwidth_type":                        "BandwidthPackage",
		"cen_bandwidth_package_id":              "cen_bandwidth_package_id",
		"dry_run":                               false,
		"force":                                 true,
		"resource_type":                         "TR",
		"transit_router_attachment_description": "transit_router_attachment_description",
	} {
		err := dCreate.Set(key, value)
		assert.Nil(t, err)
		err = d.Set(key, value)
		assert.Nil(t, err)
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*connectivity.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"TransitRouterAttachments": []interface{}{
			map[string]interface{}{
				"Status":                             "Attached",
				"TransitRouterAttachmentId":          "MockTransitRouterAttachmentId",
				"CenId":                              "cen_id",
				"AutoPublishRouteEnabled":            false,
				"Bandwidth":                          2,
				"BandwidthType":                      "BandwidthPackage",
				"CenBandwidthPackageId":              "cen_bandwidth_package_id",
				"PeerTransitRouterId":                "peer_transit_router_region_id",
				"PeerTransitRouterRegionId":          "peer_transit_router_region_id",
				"ResourceType":                       "TR",
				"TransitRouterAttachmentDescription": "transit_router_attachment_description",
				"TransitRouterAttachmentName":        "transit_router_attachment_name",
				"TransitRouterId":                    "transit_router_id",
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
		"NotFoundError": func(errorCode string) (map[string]interface{}, error) {
			return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_cen_transit_router_peer_attachment", "MockTransitRouterAttachmentId"))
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
			result["TransitRouterAttachmentId"] = "MockTransitRouterAttachmentId"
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
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "NewCbnClient", func(_ *connectivity.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := cen.ResourceAliCloudCenTransitRouterPeerAttachmentCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Operation.Blocking")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := cen.ResourceAliCloudCenTransitRouterPeerAttachmentCreate(d, rawClient)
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
		err := cen.ResourceAliCloudCenTransitRouterPeerAttachmentCreate(dCreate, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Set ID for Update and Delete Method
	d.SetId(fmt.Sprint("MockCenId", ":", "MockTransitRouterAttachmentId"))
	// Update
	t.Run("UpdateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "NewCbnClient", func(_ *connectivity.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})

		err := cen.ResourceAliCloudCenTransitRouterPeerAttachmentUpdate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateModifyCenAttributeAbnormal", func(t *testing.T) {
		diff := sdktf.NewInstanceDiff()
		for _, key := range []string{"auto_publish_route_enabled", "bandwidth", "dry_run", "cen_bandwidth_package_id", "transit_router_attachment_description", "transit_router_attachment_name"} {
			switch p["alicloud_cen_transit_router_peer_attachment"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &sdktf.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &sdktf.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeInt:
				diff.Attributes[key] = &sdktf.ResourceAttrDiff{Old: strconv.Itoa(d.Get(key).(int)), New: strconv.Itoa(3)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &sdktf.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &sdktf.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &sdktf.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_cen_transit_router_peer_attachment"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Operation.Blocking")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		err := cen.ResourceAliCloudCenTransitRouterPeerAttachmentUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateModifyCenAttributeAttributeNormal", func(t *testing.T) {
		diff := sdktf.NewInstanceDiff()
		for _, key := range []string{"auto_publish_route_enabled", "bandwidth", "dry_run", "cen_bandwidth_package_id", "transit_router_attachment_description", "transit_router_attachment_name"} {
			switch p["alicloud_cen_transit_router_peer_attachment"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &sdktf.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &sdktf.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeInt:
				diff.Attributes[key] = &sdktf.ResourceAttrDiff{Old: strconv.Itoa(d.Get(key).(int)), New: strconv.Itoa(3)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &sdktf.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &sdktf.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &sdktf.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_cen_transit_router_peer_attachment"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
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
		err := cen.ResourceAliCloudCenTransitRouterPeerAttachmentUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "NewCbnClient", func(_ *connectivity.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := cen.ResourceAliCloudCenTransitRouterPeerAttachmentDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Operation.Blocking")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := cen.ResourceAliCloudCenTransitRouterPeerAttachmentDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockNormal", func(t *testing.T) {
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
			return responseMock["DeleteNormal"]("")
		})
		patcheDescribeCenTransitRouterPeerAttachment := gomonkey.ApplyMethod(reflect.TypeOf(cen.NewCbnService(nil)), "DescribeCenTransitRouterPeerAttachment", func(*cen.CbnService, string) (map[string]interface{}, error) {
			return responseMock["NotFoundError"]("ResourceNotfound")
		})
		err := cen.ResourceAliCloudCenTransitRouterPeerAttachmentDelete(d, rawClient)
		patches.Reset()
		patcheDescribeCenTransitRouterPeerAttachment.Reset()
		assert.Nil(t, err)
	})

	t.Run("DeleteNonRetryableError", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := cen.ResourceAliCloudCenTransitRouterPeerAttachmentDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("DeleteMockParseResourceId", func(t *testing.T) {
		resourceData1, _ := schema.InternalMap(p["alicloud_cen_transit_router_peer_attachment"].Schema).Data(nil, nil)
		resourceData1.SetId("MockId")
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("RetryError")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := cen.ResourceAliCloudCenTransitRouterPeerAttachmentDelete(resourceData1, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("DeleteForceRequest", func(t *testing.T) {
		// The DeleteTransitRouterPeerAttachment request always carries Force:
		// an unset attribute and an explicit false both materialize to false,
		// which is equivalent to the API contract default (Force defaults to
		// false), and force = true is sent as true. The value is captured from
		// the request body passed to DoRequest (the second map argument of the
		// RPC client).
		for _, tt := range []struct {
			name          string
			forceValue    interface{}
			wantForceBody interface{}
		}{
			{"ForceUnset", nil, false},
			{"ForceExplicitFalse", false, false},
			{"ForceExplicitTrue", true, true},
		} {
			t.Run(tt.name, func(t *testing.T) {
				dForce, _ := schema.InternalMap(p["alicloud_cen_transit_router_peer_attachment"].Schema).Data(nil, nil)
				dForce.SetId(fmt.Sprint("MockCenId", ":", "MockTransitRouterAttachmentId"))
				if tt.forceValue != nil {
					err := dForce.Set("force", tt.forceValue)
					assert.Nil(t, err)
				}
				var gotForce, gotAttachmentId interface{}
				patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, body map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
					gotForce = body["Force"]
					gotAttachmentId = body["TransitRouterAttachmentId"]
					return responseMock["DeleteNormal"]("")
				})
				// The delete waiter polls CenServiceV2.DescribeCenTransitRouterPeerAttachment
				// (not the CbnService method), so the NotFound patch must target the
				// v2 service for the waiter to converge.
				patcheDescribeCenTransitRouterPeerAttachment := gomonkey.ApplyMethod(reflect.TypeOf(cen.NewCenServiceV2(nil)), "DescribeCenTransitRouterPeerAttachment", func(*cen.CenServiceV2, string) (map[string]interface{}, error) {
					return responseMock["NotFoundError"]("ResourceNotfound")
				})
				err := cen.ResourceAliCloudCenTransitRouterPeerAttachmentDelete(dForce, rawClient)
				patches.Reset()
				patcheDescribeCenTransitRouterPeerAttachment.Reset()
				assert.Nil(t, err)
				assert.Equal(t, tt.wantForceBody, gotForce)
				assert.Equal(t, "MockTransitRouterAttachmentId", gotAttachmentId)
			})
		}
	})

	//Read
	t.Run("ReadDescribeCenInstanceNotFound", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			NotFoundFlag := true
			noRetryFlag := false
			if NotFoundFlag {
				return responseMock["NotFoundError"]("ResourceNotfound")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NoRetryError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := cen.ResourceAliCloudCenTransitRouterPeerAttachmentRead(d, rawClient)
		patcheDorequest.Reset()
		assert.Nil(t, err)
	})

	t.Run("ReadDescribeCenInstanceAbnormal", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			retryFlag := false
			noRetryFlag := true
			if retryFlag {
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := cen.ResourceAliCloudCenTransitRouterPeerAttachmentRead(d, rawClient)
		patcheDorequest.Reset()
		assert.NotNil(t, err)
	})

}

// TestUnitAliCloudCenTransitRouterPeerAttachmentResourceTypeBackfill guards
// the Read resource_type backfill policy. The API always returns "TR" for
// transit router peer attachments, while legacy configs may pin
// resource_type = "VR" (ForceNew). Read must not overwrite a non-empty state
// value, otherwise those existing users hit an endless ForceNew replacement
// loop; only an empty state (terraform import) is backfilled from the API
// response. RpcPost is patched so the case runs without cloud credentials,
// unlike TestUnitAliCloudCenTransitRouterPeerAttachment which skips when
// SharedClientForRegion has no credentials.
func TestUnitAliCloudCenTransitRouterPeerAttachmentResourceTypeBackfill(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	readMockResponse := map[string]interface{}{
		"TransitRouterAttachments": []interface{}{
			map[string]interface{}{
				"Status":                    "Attached",
				"TransitRouterAttachmentId": "MockTransitRouterAttachmentId",
				"CenId":                     "MockCenId",
				"ResourceType":              "TR",
				"RegionId":                  "cn-hangzhou",
			},
		},
	}
	// A zero-value client is enough: every RPC below is intercepted at
	// AliyunClient.RpcPost, before any credentials or endpoint resolution.
	mockClient := &connectivity.AliyunClient{}

	runRead := func(d *schema.ResourceData) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "RpcPost", func(_ *connectivity.AliyunClient, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			return readMockResponse, nil
		})
		defer patches.Reset()
		err := cen.ResourceAliCloudCenTransitRouterPeerAttachmentRead(d, mockClient)
		assert.Nil(t, err)
	}

	t.Run("ReadResourceTypeLegacyVRNoDrift", func(t *testing.T) {
		dVR, _ := schema.InternalMap(p["alicloud_cen_transit_router_peer_attachment"].Schema).Data(nil, nil)
		dVR.SetId(fmt.Sprint("MockCenId", ":", "MockTransitRouterAttachmentId"))
		err := dVR.Set("resource_type", "VR")
		assert.Nil(t, err)
		runRead(dVR)
		// The legacy state value survives the read even though the API
		// response carries "TR", so the next plan stays at zero diff and no
		// ForceNew replacement is triggered.
		assert.Equal(t, "VR", dVR.Get("resource_type"))
	})

	t.Run("ReadResourceTypeImportBackfill", func(t *testing.T) {
		dImport, _ := schema.InternalMap(p["alicloud_cen_transit_router_peer_attachment"].Schema).Data(nil, nil)
		dImport.SetId(fmt.Sprint("MockCenId", ":", "MockTransitRouterAttachmentId"))
		runRead(dImport)
		// Empty state (terraform import) is backfilled from the API response
		// so the attribute shows up after import.
		assert.Equal(t, "TR", dImport.Get("resource_type"))
	})

	t.Run("ReadResourceTypeDefaultTRUnchanged", func(t *testing.T) {
		dTR, _ := schema.InternalMap(p["alicloud_cen_transit_router_peer_attachment"].Schema).Data(nil, nil)
		dTR.SetId(fmt.Sprint("MockCenId", ":", "MockTransitRouterAttachmentId"))
		err := dTR.Set("resource_type", "TR")
		assert.Nil(t, err)
		runRead(dTR)
		assert.Equal(t, "TR", dTR.Get("resource_type"))
	})
}

func SkipTestAccAliCloudCenTransitRouterPeerAttachment_basic3(t *testing.T) {
	resourceId := "alicloud_cen_transit_router_peer_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCenTransitRouterPeerAttachmentMap)
	testAccCheck := ra.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccCenTransitRouterPeerAttachment%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCenTransitRouterPeerAttachmentBasicDependenceMutile)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, connectivity.CenTRSupportRegions)
		},

		CheckDestroy:      testAccCheckCenTransitRouterPeerAttachmentDestroy,
		ProviderFactories: acctest.SDKProviderFactoriesMultiRegion(3),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_type":                  "TR",
					"provider":                       "alicloudalt2",
					"cen_id":                         "${alicloud_cen_instance.default.id}",
					"transit_router_id":              "${alicloud_cen_transit_router.default_1.transit_router_id}",
					"peer_transit_router_id":         "${alicloud_cen_transit_router.default_0.transit_router_id}",
					"peer_transit_router_region_id":  "cn-hangzhou",
					"transit_router_attachment_name": name,
					"auto_publish_route_enabled":     "false",
					//"bandwidth":                      `5`,
					//"cen_bandwidth_package_id":              "${alicloud_cen_bandwidth_package.default.id}",
					"dry_run":                               "false",
					"transit_router_attachment_description": "desp",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_type":                  "TR",
						"cen_id":                         acctest.CHECKSET,
						"peer_transit_router_id":         acctest.CHECKSET,
						"transit_router_id":              acctest.CHECKSET,
						"peer_transit_router_region_id":  "cn-hangzhou",
						"transit_router_attachment_name": name,
						"auto_publish_route_enabled":     "false",
						//"bandwidth":                      `5`,
						//"cen_bandwidth_package_id":              acctest.CHECKSET,
						"dry_run":                               "false",
						"transit_router_attachment_description": "desp",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth_type": "DataTransfer",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth_type": "DataTransfer",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth_type": "BandwidthPackage",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth_type": "BandwidthPackage",
					}),
				),
			},
		},
	})
}

// Test Cen TransitRouterPeerAttachment. >>> Resource test cases, automatically generated.
var AliCloudCenTransitRouterPeerAttachmentMap6600 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AliCloudCenTransitRouterPeerAttachmentBasicDependence6600(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_cen_instance" "default3Y1UVp" {
  description       = "铂金链路支持Terraform"
  cen_instance_name = var.name
}

resource "alicloud_cen_transit_router" "defaultcmzeKb" {
  cen_id                     = alicloud_cen_instance.default3Y1UVp.id
  transit_router_name        = var.name
  transit_router_description = "铂金链路支持Terraform"
}

resource "alicloud_cen_transit_router" "defaultlAxHgL" {
  cen_id                     = alicloud_cen_instance.default3Y1UVp.id
  transit_router_name        = var.name
  transit_router_description = "铂金链路支持Terraform"
}


`, name)
}

// Case 铂金链路支持Terraform 6600  twin
func SkipTestAccAliCloudCenTransitRouterPeerAttachment_basic6600_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cen_transit_router_peer_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCenTransitRouterPeerAttachmentMap6600)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCenServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeCenTransitRouterPeerAttachment")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scentransitrouterpeerattachment%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCenTransitRouterPeerAttachmentBasicDependence6600)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"transit_router_attachment_name":        name,
					"default_link_type":                     "Platinum",
					"bandwidth_type":                        "DataTransfer",
					"cen_id":                                "${alicloud_cen_instance.default3Y1UVp.id}",
					"transit_router_attachment_description": "铂金链路支持Terraform - Create",
					"peer_transit_router_region_id":         acctest.DefaultRegionToTest,
					"transit_router_id":                     "${alicloud_cen_transit_router.defaultcmzeKb.id}",
					"peer_transit_router_id":                "${alicloud_cen_transit_router.defaultlAxHgL.id}",
					"bandwidth":                             "10",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"transit_router_attachment_name":        name,
						"default_link_type":                     "Platinum",
						"bandwidth_type":                        "DataTransfer",
						"cen_id":                                acctest.CHECKSET,
						"transit_router_attachment_description": "铂金链路支持Terraform - Create",
						"peer_transit_router_region_id":         acctest.CHECKSET,
						"transit_router_id":                     acctest.CHECKSET,
						"peer_transit_router_id":                acctest.CHECKSET,
						"bandwidth":                             "10",
						"tags.%":                                "2",
						"tags.Created":                          "TF",
						"tags.For":                              "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"default_link_type": "Gold",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"default_link_type": "Gold",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "acceptance test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
						"Updated": "TF",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "3",
						"tags.Created": "TF",
						"tags.For":     "acceptance test",
						"tags.Updated": "TF",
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
				ImportStateVerifyIgnore: []string{"resource_type"},
			},
		},
	})
}

// Test Cen TransitRouterPeerAttachment. <<< Resource test cases, automatically generated.
