package vpcpeer_test

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	credential "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/vpcpeer"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func init() {
	resource.AddTestSweepers(
		"alicloud_vpc_peer_connection",
		&resource.Sweeper{
			Name: "alicloud_vpc_peer_connection",
			F:    testSweepVpcPeerConnection,
		})
}

func testSweepVpcPeerConnection(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting AliCloud client: %s", err)
	}
	client := rawClient.(*tfclient.AliyunClient)
	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}
	action := "ListVpcPeerConnections"
	request := map[string]interface{}{}
	request["RegionId"] = client.RegionId

	request["MaxResults"] = helper.PageSizeLarge

	var response map[string]interface{}
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(1*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("VpcPeer", "2022-01-01", action, nil, request, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			log.Printf("[ERROR] %s get an error: %#v", action, err)
			return nil
		}

		resp, err := jsonpath.Get("$.VpcPeerConnects", response)

		if err != nil {
			log.Printf("[ERROR] Getting resource %s attribute by path %s failed!!! Body: %v.", "$.VpcPeerConnects", action, err)
			return nil
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})

			skip := true
			for _, prefix := range prefixes {
				if item["Name"] == nil || strings.HasPrefix(strings.ToLower(item["Name"].(string)), strings.ToLower(prefix)) {
					skip = false
				}
			}
			if item["Name"] == nil {
				item["Name"] = ""
			}
			if skip {
				log.Printf("[INFO] Skipping Vpc Peer Connection: %s", item["Name"].(string))
				continue
			}
			action := "DeleteVpcPeerConnection"
			request := map[string]interface{}{
				"InstanceId": item["InstanceId"],
			}
			_, err = client.RpcPost("VpcPeer", "2022-01-01", action, nil, request, true)
			if err != nil {
				log.Printf("[ERROR] Failed to delete Vpc Peer Connection (%s): %s", item["Name"].(string), err)
			}
			log.Printf("[INFO] Delete Vpc Peer Connection success: %s ", item["Name"].(string))
		}
		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}
	return nil
}

func TestAccAliCloudVPCPeerConnection_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_peer_connection.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudVPCPeerConnectionMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpcpeer.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeVpcPeerPeerConnection")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcpeerconnection%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudVPCPeerConnectionBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":              "${alicloud_vpc.requesting.id}",
					"accepting_vpc_id":    "${alicloud_vpc.accepting.id}",
					"accepting_region_id": "${data.alicloud_regions.default.regions.0.id}",
					"accepting_ali_uid":   "${data.alicloud_account.default.id}",
					//"link_type":           "Gold",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":              acctest.CHECKSET,
						"accepting_vpc_id":    acctest.CHECKSET,
						"accepting_region_id": acctest.CHECKSET,
						"accepting_ali_uid":   acctest.CHECKSET,
						//"link_type":           "Gold",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
					//"link_type":         "Silver",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
						//"link_type":         "Silver",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"peer_connection_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"peer_connection_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Activated",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Activated",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "PeerConnection",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "PeerConnection",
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
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudVPCPeerConnection_basic0_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_peer_connection.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudVPCPeerConnectionMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpcpeer.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeVpcPeerPeerConnection")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcpeerconnection%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudVPCPeerConnectionBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":               "${alicloud_vpc.requesting.id}",
					"accepting_vpc_id":     "${alicloud_vpc.accepting.id}",
					"accepting_region_id":  "${data.alicloud_regions.default.regions.0.id}",
					"accepting_ali_uid":    "${data.alicloud_account.default.id}",
					"resource_group_id":    "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
					"peer_connection_name": name,
					"description":          name,
					"status":               "Activated",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "PeerConnection",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":               acctest.CHECKSET,
						"accepting_vpc_id":     acctest.CHECKSET,
						"accepting_region_id":  acctest.CHECKSET,
						"accepting_ali_uid":    acctest.CHECKSET,
						"resource_group_id":    acctest.CHECKSET,
						"peer_connection_name": name,
						"description":          name,
						"status":               "Activated",
						"tags.%":               "2",
						"tags.Created":         "TF",
						"tags.For":             "PeerConnection",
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

func TestAccAliCloudVPCPeerConnection_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_peer_connection.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudVPCPeerConnectionMap0)
	testAccCheck := ra.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcpeerconnection%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudVPCPeerConnectionBasicDependence1)
	_ = v
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactoriesAlternate(),
		CheckDestroy:      testAccCheckVPCPeerConnectionDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":              "${alicloud_vpc.requesting.id}",
					"accepting_vpc_id":    "${alicloud_vpc.accepting.id}",
					"accepting_region_id": "${data.alicloud_regions.default.regions.0.id}",
					"accepting_ali_uid":   "${data.alicloud_account.default.id}",
					"force_delete":        "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":              acctest.CHECKSET,
						"accepting_vpc_id":    acctest.CHECKSET,
						"accepting_region_id": acctest.CHECKSET,
						"accepting_ali_uid":   acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth": "200",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth": "200",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"force_delete": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"force_delete": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"peer_connection_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"peer_connection_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Activated",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Activated",
					}),
				),
			},
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"status": "Rejected",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheckVPCPeerConnectionExistsWithProviders(resourceId, v, &providers),
			//		testAccCheck(map[string]string{
			//			"status": "Rejected",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "PeerConnection",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "PeerConnection",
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
		},
	})
}

func TestAccAliCloudVPCPeerConnection_basic1_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_peer_connection.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudVPCPeerConnectionMap0)
	testAccCheck := ra.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcpeerconnection%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudVPCPeerConnectionBasicDependence1)
	_ = v
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactoriesAlternate(),
		CheckDestroy:      testAccCheckVPCPeerConnectionDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":               "${alicloud_vpc.requesting.id}",
					"accepting_vpc_id":     "${alicloud_vpc.accepting.id}",
					"accepting_region_id":  "${data.alicloud_regions.default.regions.0.id}",
					"accepting_ali_uid":    "${data.alicloud_account.default.id}",
					"bandwidth":            "200",
					"resource_group_id":    "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
					"peer_connection_name": name,
					"description":          name,
					"status":               "Activated",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "PeerConnection",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":               acctest.CHECKSET,
						"accepting_vpc_id":     acctest.CHECKSET,
						"accepting_region_id":  acctest.CHECKSET,
						"accepting_ali_uid":    acctest.CHECKSET,
						"bandwidth":            "200",
						"resource_group_id":    acctest.CHECKSET,
						"peer_connection_name": name,
						"description":          name,
						"status":               "Activated",
						"tags.%":               "2",
						"tags.Created":         "TF",
						"tags.For":             "PeerConnection",
					}),
				),
			},
		},
	})
}

var AliCloudVPCPeerConnectionMap0 = map[string]string{
	"bandwidth":         acctest.CHECKSET,
	"resource_group_id": acctest.CHECKSET,
	"status":            acctest.CHECKSET,
	"create_time":       acctest.CHECKSET,
}

// TestAccAliCloudVPCPeerConnection_defaultAcceptingAttributes verifies the
// omitted-argument behavior: when accepting_ali_uid and accepting_region_id
// are both omitted, the provider auto-fills the current account UID (queried
// via STS GetCallerIdentity) and the requester region so a same-account,
// same-region peering connection can be created; the filled values are read
// back into the state from the Describe API.
func TestAccAliCloudVPCPeerConnection_defaultAcceptingAttributes(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_peer_connection.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudVPCPeerConnectionMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpcpeer.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeVpcPeerPeerConnection")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcpeerconnection%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudVPCPeerConnectionBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":           "${alicloud_vpc.requesting.id}",
					"accepting_vpc_id": "${alicloud_vpc.accepting.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":              acctest.CHECKSET,
						"accepting_vpc_id":    acctest.CHECKSET,
						"accepting_ali_uid":   acctest.CHECKSET,
						"accepting_region_id": acctest.CHECKSET,
					}),
					// Both attributes are omitted above, so the Computed
					// defaults must resolve to the current account and the
					// current region rather than merely being present.
					resource.TestCheckResourceAttrPair(resourceId, "accepting_ali_uid", "data.alicloud_account.default", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "accepting_region_id", "data.alicloud_regions.default", "regions.0.id"),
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

// TestAccAliCloudVPCPeerConnection_linkType exercises the cross-region
// link_type field (Platinum/Gold) end-to-end: Create with Gold, then Update to
// Platinum. link_type is only valid for cross-region peer connections (see
// VpcPeer 2022-01-01 CreateVpcPeerConnection LinkType), so the dependence
// places the accepting VPC in cn-hangzhou via the alternate provider; the
// requesting VPC stays in the default test region (cn-beijing), making the
// peer connection cross-region so link_type is accepted. Values
// Platinum/Gold are the documented enum; Silver is not a published value and
// is intentionally not used. The cross-region layout mirrors the proven
// basic1/Dependence1 setup.
func TestAccAliCloudVPCPeerConnection_linkType(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_peer_connection.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudVPCPeerConnectionMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpcpeer.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeVpcPeerPeerConnection")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcpeerconnection%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudVPCPeerConnectionLinkTypeDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactoriesAlternate(),
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":              "${alicloud_vpc.requesting.id}",
					"accepting_vpc_id":    "${alicloud_vpc.accepting.id}",
					"accepting_region_id": "${data.alicloud_regions.default.regions.0.id}",
					"accepting_ali_uid":   "${data.alicloud_account.default.id}",
					"link_type":           "Gold",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":              acctest.CHECKSET,
						"accepting_vpc_id":    acctest.CHECKSET,
						"accepting_region_id": acctest.CHECKSET,
						"accepting_ali_uid":   acctest.CHECKSET,
						"link_type":           "Gold",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"link_type": "Platinum",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"link_type": "Platinum",
					}),
				),
			},
		},
	})
}

func AliCloudVPCPeerConnectionLinkTypeDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	provider "alicloudalt" {
  		region = "cn-hangzhou"
	}

	data "alicloud_regions" "default" {
  		provider = alicloudalt
  		current  = true
	}

	data "alicloud_account" "default" {
	}

	resource "alicloud_vpc" "requesting" {
  		vpc_name    = var.name
  		enable_ipv6 = "true"
	}

	resource "alicloud_vpc" "accepting" {
  		provider    = alicloudalt
  		vpc_name    = var.name
  		enable_ipv6 = "true"
	}
`, name)
}

func AliCloudVPCPeerConnectionBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_regions" "default" {
  		current = true
	}

	data "alicloud_account" "default" {
	}

	data "alicloud_resource_manager_resource_groups" "default" {
	}

	resource "alicloud_vpc" "requesting" {
  		vpc_name    = var.name
  		enable_ipv6 = "true"
	}

	resource "alicloud_vpc" "accepting" {
  		vpc_name    = var.name
  		enable_ipv6 = "true"
	}
`, name)
}

func AliCloudVPCPeerConnectionBasicDependence1(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	provider "alicloudalt" {
  		region = "cn-hangzhou"
	}

	data "alicloud_regions" "default" {
  		provider = alicloudalt
  		current  = true
	}

	data "alicloud_account" "default" {
	}

	data "alicloud_resource_manager_resource_groups" "default" {
	}

	resource "alicloud_vpc" "requesting" {
  		vpc_name    = var.name
  		enable_ipv6 = "true"
	}

	resource "alicloud_vpc" "accepting" {
  		provider    = alicloudalt
  		vpc_name    = var.name
  		enable_ipv6 = "true"
	}
`, name)
}

func testAccCheckVPCPeerConnectionDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	service := vpcpeer.NewService(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_vpc_peer_connection" {
			continue
		}

		_, err := service.DescribeVpcPeerPeerConnection(rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return err
		}
	}

	return nil
}

func testAccCheckVPCPeerConnectionDestroyWithProviders(providers *[]*schema.Provider) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, provider := range *providers {
			if provider.Meta() == nil {
				continue
			}

			if err := testAccCheckVPCPeerConnectionDestroyWithProvider(s, provider); err != nil {
				return err
			}
		}
		return nil
	}
}

func testAccCheckVPCPeerConnectionDestroyWithProvider(s *terraform.State, provider *schema.Provider) error {
	client := provider.Meta().(*tfclient.AliyunClient)
	service := vpcpeer.NewService(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_vpc_peer_connection" {
			continue
		}

		_, err := service.DescribeVpcPeerPeerConnection(rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return err
		}
	}

	return nil
}

func testAccCheckVPCPeerConnectionExistsWithProviders(n string, res map[string]interface{}, providers *[]*schema.Provider) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("No alicloud_vpc_peer_connection id is set")
		}

		for _, provider := range *providers {
			if provider.Meta() == nil {
				continue
			}

			client := provider.Meta().(*tfclient.AliyunClient)
			service := vpcpeer.NewService(client)

			resp, err := service.DescribeVpcPeerPeerConnection(rs.Primary.ID)
			if err != nil {
				if errs.NotFoundError(err) {
					continue
				}
				return err
			}

			res = resp

			return nil
		}

		return fmt.Errorf("alicloud_vpc_peer_connection not found")
	}
}

func TestUnitAccAliCloudVpcPeerConnection(t *testing.T) {
	resourceSchema := vpcpeer.ResourcePeerConnection()
	dInit, _ := schema.InternalMap(resourceSchema.Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(resourceSchema.Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"peer_connection_name": "CreateVpcPeerConnectionValue",
		"vpc_id":               "CreateVpcPeerConnectionValue",
		"accepting_ali_uid":    1,
		"accepting_region_id":  "CreateVpcPeerConnectionValue",
		"accepting_vpc_id":     "CreateVpcPeerConnectionValue",
		"description":          "CreateVpcPeerConnectionValue",
		"bandwidth":            100,
		"dry_run":              false,
	}
	for key, value := range attributes {
		err := dInit.Set(key, value)
		assert.Nil(t, err)
		err = dExisted.Set(key, value)
		assert.Nil(t, err)
		if err != nil {
			log.Printf("[ERROR] the field %s setting error", key)
		}
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}

	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"InstanceId":        "CreateVpcPeerConnectionValue",
		"Name":              "CreateVpcPeerConnectionValue",
		"Description":       "CreateVpcPeerConnectionValue",
		"AcceptingOwnerUid": 1,
		"RegionId":          "CreateVpcPeerConnectionValue",
		"AcceptingRegionId": "CreateVpcPeerConnectionValue",
		"Bandwidth":         100,
		"Status":            "Activated",
		"BizStatus":         "Normal",
		"Vpc": map[string]interface{}{
			"VpcId": "CreateVpcPeerConnectionValue",
		},
		"AcceptingVpc": map[string]interface{}{
			"VpcId": "CreateVpcPeerConnectionValue",
		},
	}
	CreateMockResponse := map[string]interface{}{
		"InstanceId": "CreateVpcPeerConnectionValue",
	}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       tea.String(errorCode),
			Data:       tea.String(errorCode),
			Message:    tea.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	notFoundResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_vpc_peer_connection", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}
	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewVpcpeerClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       tea.String("loadEndpoint error"),
			Data:       tea.String("loadEndpoint error"),
			Message:    tea.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceSchema.Create(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateVpcPeerConnection" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						successResponseMock(ReadMockResponseDiff)
						return CreateMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceSchema.Create(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(resourceSchema.Schema).Data(dInit.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Update
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewVpcpeerClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       tea.String("loadEndpoint error"),
			Data:       tea.String("loadEndpoint error"),
			Message:    tea.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceSchema.Update(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff := map[string]interface{}{
		"peer_connection_name": "UpdateVpcPeerConnectionValue",
		"description":          "UpdateVpcPeerConnectionValue",
		"bandwidth":            200,
	}
	diff, err := acctest.NewInstanceDiff("alicloud_vpc_peer_connection", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(resourceSchema.Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		"Name":        "UpdateVpcPeerConnectionValue",
		"Description": "UpdateVpcPeerConnectionValue",
		"Bandwidth":   200,
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "ModifyVpcPeerConnection" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						return successResponseMock(ReadMockResponseDiff)
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceSchema.Update(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(resourceSchema.Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Read
	diff, err = acctest.NewInstanceDiff("alicloud_vpc_peer_connection", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(resourceSchema.Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "GetVpcPeerConnectionAttribute" {
				switch errorCode {
				case "{}":
					return notFoundResponseMock(errorCode)
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceSchema.Read(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewVpcpeerClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       tea.String("loadEndpoint error"),
			Data:       tea.String("loadEndpoint error"),
			Message:    tea.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceSchema.Delete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff = map[string]interface{}{}
	diff, err = acctest.NewInstanceDiff("alicloud_vpc_peer_connection", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(resourceSchema.Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteVpcPeerConnection" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						ReadMockResponse = map[string]interface{}{}
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			if *action == "GetVpcPeerConnectionAttribute" {
				return notFoundResponseMock("{}")
			}
			return ReadMockResponse, nil
		})
		err := resourceSchema.Delete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "nil":
			assert.Nil(t, err)
		}
	}
}

// Test VpcPeer PeerConnection. >>> Resource test cases, automatically generated.
// Case 接入TF 7960
func TestAccAliCloudVpcPeerPeerConnection_basic7960(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_peer_connection.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpcPeerPeerConnectionMap7960)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpcpeer.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeVpcPeerPeerConnection")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcpeerpeerconnection%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpcPeerPeerConnectionBasicDependence7960)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-beijing"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"accepting_vpc_id":     "${alicloud_vpc.defaultPcQrL1.id}",
					"description":          "tf-testacc-28",
					"vpc_id":               "${alicloud_vpc.defaultQka2zR.id}",
					"resource_group_id":    "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"accepting_region_id":  acctest.DefaultRegionToTest,
					"accepting_ali_uid":    "1511928242963727",
					"peer_connection_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"accepting_vpc_id":     acctest.CHECKSET,
						"description":          acctest.CHECKSET,
						"vpc_id":               acctest.CHECKSET,
						"resource_group_id":    acctest.CHECKSET,
						"accepting_region_id":  acctest.CHECKSET,
						"accepting_ali_uid":    "1511928242963727",
						"peer_connection_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "tf-testacc-808",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": acctest.CHECKSET,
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
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
		},
	})
}

var AlicloudVpcPeerPeerConnectionMap7960 = map[string]string{
	"create_time": acctest.CHECKSET,
	"region_id":   acctest.CHECKSET,
}

func AlicloudVpcPeerPeerConnectionBasicDependence7960(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "defaultQka2zR" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vpc" "defaultPcQrL1" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = format("%%s1", var.name)
}


`, name)
}

// Test VpcPeer PeerConnection. <<< Resource test cases, automatically generated.

func vpcPeerConnectionUnitClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	endpoints := &sync.Map{}
	endpoints.Store("vpcpeer", strings.TrimPrefix(server.URL, "http://"))
	staticCredential, err := credential.NewCredential(new(credential.Config).
		SetType("access_key").SetAccessKeyId("unit-test-access-key").SetAccessKeySecret("unit-test-secret-key"))
	if err != nil {
		t.Fatal(err)
	}
	clientConfig := &config.Config{
		AccessKey: "unit-test-access-key", SecretKey: "unit-test-secret-key", Credential: staticCredential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http", AccountId: "123456789012345",
		Endpoints: endpoints, SignVersion: &sync.Map{}, SkipRegionValidation: true,
		ClientReadTimeout: 5000, ClientConnectTimeout: 5000,
	}
	unitClient, err := tfclient.NewClient(clientConfig)
	if err != nil {
		t.Fatal(err)
	}
	return unitClient
}

// Regression for the omitted accepting_ali_uid defect: Create must never send
// the TypeInt zero value as AcceptingAliUid. Since the defaulting change on
// master, an omitted accepting_ali_uid is auto-filled with the running account
// UID instead of being skipped, while an explicit value is still sent as-is.
func TestUnitAliCloudVpcPeerConnectionAcceptingAliUidRequest(t *testing.T) {
	for _, tc := range []struct {
		name       string
		uid        int
		configured bool
		wantValue  string
	}{
		{name: "omitted", wantValue: "123456789012345"},
		{name: "configured", uid: 1234567890, configured: true, wantValue: "1234567890"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := vpcpeer.ResourcePeerConnection()
			r.Timeouts.Create = schema.DefaultTimeout(30 * time.Second)
			var mu sync.Mutex
			createForm := map[string]string(nil)
			client := vpcPeerConnectionUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
				if err := req.ParseForm(); err != nil {
					t.Errorf("parse RPC request: %v", err)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				switch req.Form.Get("Action") {
				case "CreateVpcPeerConnection":
					form := make(map[string]string, len(req.PostForm))
					for key, values := range req.PostForm {
						if len(values) > 0 {
							form[key] = values[0]
						}
					}
					mu.Lock()
					createForm = form
					mu.Unlock()
					_, _ = w.Write([]byte(`{"RequestId":"mock","InstanceId":"pc-unit"}`))
				case "GetVpcPeerConnectionAttribute":
					_, _ = w.Write([]byte(`{"RequestId":"mock","InstanceId":"pc-unit","Status":"Activated","AcceptingOwnerUid":1234567890,"AcceptingRegionId":"cn-hangzhou","AcceptingVpcId":"vpc-accepting","VpcId":"vpc-requesting","Name":"unit-test","RegionId":"cn-hangzhou"}`))
				default:
					t.Errorf("unexpected RPC action: %s", req.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"Code":"UnexpectedAction","Message":"unit-test"}`))
				}
			})

			d := r.Data(nil)
			d.MarkNewResource()
			for key, value := range map[string]interface{}{
				"vpc_id":              "vpc-requesting",
				"accepting_region_id": "cn-hangzhou",
				"accepting_vpc_id":    "vpc-accepting",
			} {
				if err := d.Set(key, value); err != nil {
					t.Fatalf("set %s: %v", key, err)
				}
			}
			if tc.configured {
				if err := d.Set("accepting_ali_uid", tc.uid); err != nil {
					t.Fatal(err)
				}
			}
			if err := r.Create(d, client); err != nil {
				t.Fatalf("Create: %v", err)
			}

			mu.Lock()
			form := createForm
			mu.Unlock()
			if form == nil {
				t.Fatal("CreateVpcPeerConnection was not sent")
			}
			value, present := form["AcceptingAliUid"]
			if !present {
				t.Fatal("AcceptingAliUid was not sent")
			}
			if value != tc.wantValue {
				t.Fatalf("AcceptingAliUid = %q (present=%v), want %q; the original defect sent 0 when accepting_ali_uid was omitted", value, present, tc.wantValue)
			}
		})
	}
}
