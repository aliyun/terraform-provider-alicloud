package vpngateway_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/vpc"
	credential "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/sdkv2"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/vpngateway"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func init() {
	resource.AddTestSweepers("alicloud_vpn_customer_gateway", &resource.Sweeper{
		Name: "alicloud_vpn_customer_gateway",
		F:    testSweepVPNCustomerGateways,
	})
}

func testSweepVPNCustomerGateways(region string) error {
	rawClient, err := vpngatewayTestClientForRegion(region)
	if err != nil {
		return errs.WrapError(err)
	}
	client := rawClient.(*connectivity.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
		"tf_test_",
		"tf-test-",
		"testAcc",
	}

	var gws []vpc.CustomerGateway
	request := vpc.CreateDescribeCustomerGatewaysRequest()
	request.RegionId = client.RegionId
	request.PageSize = requests.NewInteger(helper.PageSizeLarge)
	request.PageNumber = requests.NewInteger(1)
	for {
		raw, err := client.WithVpcClient(func(vpcClient *vpc.Client) (interface{}, error) {
			return vpcClient.DescribeCustomerGateways(request)
		})
		if err != nil {
			return errs.WrapError(err)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		response, _ := raw.(*vpc.DescribeCustomerGatewaysResponse)
		if len(response.CustomerGateways.CustomerGateway) < 1 {
			break
		}
		gws = append(gws, response.CustomerGateways.CustomerGateway...)

		if len(response.CustomerGateways.CustomerGateway) < helper.PageSizeLarge {
			break
		}

		page, err := helper.GetNextpageNumber(request.PageNumber)
		if err != nil {
			return errs.WrapError(err)
		}
		request.PageNumber = page
	}

	sweeped := false
	for _, v := range gws {
		name := v.Name
		id := v.CustomerGatewayId
		skip := true
		if !vpngatewaySweepAll() {
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
					skip = false
					break
				}
			}
			if skip {
				log.Printf("[INFO] Skipping VPN Customer Gateway: %s (%s)", name, id)
				continue
			}
		}
		sweeped = true
		log.Printf("[INFO] Deleting VPN Customer Gateway: %s (%s)", name, id)
		req := vpc.CreateDeleteCustomerGatewayRequest()
		req.CustomerGatewayId = id
		_, err := client.WithVpcClient(func(vpcClient *vpc.Client) (interface{}, error) {
			return vpcClient.DeleteCustomerGateway(req)
		})
		if err != nil {
			log.Printf("[ERROR] Failed to delete VPN Customer Gateway (%s (%s)): %s", name, id, err)
		}
	}
	if sweeped {
		time.Sleep(5 * time.Second)
	}
	return nil
}

func testAccCheckVpnCustomerGatewayDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	vpnGatewayService := vpngateway.NewVPNGatewayServiceV2(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_vpn_customer_gateway" {
			continue
		}

		_, err := vpnGatewayService.DescribeVPNGatewayCustomerGateway(rs.Primary.ID)

		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return errs.WrapError(err)
		}
	}

	return nil
}

func TestAccAliCloudVPNCustomerGatewayBasic(t *testing.T) {
	var v vpc.DescribeCustomerGatewayResponse

	resourceId := "alicloud_vpn_customer_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	serviceFunc := func() interface{} {
		return vpngateway.NewVpnGatewayService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckVpnCustomerGatewayDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccVpnCustomerGatewayConfigBasic(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":        fmt.Sprintf("tf-testAccVpnCgwName%d", rand),
						"description": "",
						"ip_address":  "43.104.22.228",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccVpnCustomerGatewayConfig_name(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name": fmt.Sprintf("tf-testAccVpnCgwName%d_change", rand),
					}),
				),
			},
			{
				Config: testAccVpnCustomerGatewayConfig_description(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": fmt.Sprintf("tf-testAccVpnCgwName%d_change", rand),
					}),
				),
			},
			{
				Config: testAccVpnCustomerGatewayConfig_all(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":        fmt.Sprintf("tf-testAccVpnCgwName%d", rand),
						"description": fmt.Sprintf("tf-testAccVpnCgwName%d", rand),
					}),
				),
			},
		},
	})
}

func TestAccAliCloudVPNCustomerGatewayMulti(t *testing.T) {
	var v vpc.DescribeCustomerGatewayResponse

	resourceId := "alicloud_vpn_customer_gateway.default.4"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	serviceFunc := func() interface{} {
		return vpngateway.NewVpnGatewayService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckVpnCustomerGatewayDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccVpnCustomerGatewayConfig_multi(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":        fmt.Sprintf("tf-testAccVpnCgwName%d", rand),
						"description": "",
						"ip_address":  "43.104.22.225",
					}),
				),
			},
		},
	})
}

func testAccVpnCustomerGatewayConfigBasic(rand int) string {
	return fmt.Sprintf(`
resource "alicloud_vpn_customer_gateway" "default" {
	name = "tf-testAccVpnCgwName%d"
	ip_address = "43.104.22.228"
}
`, rand)
}

func testAccVpnCustomerGatewayConfig_name(rand int) string {
	return fmt.Sprintf(`
resource "alicloud_vpn_customer_gateway" "default" {
	name = "tf-testAccVpnCgwName%d_change"
	ip_address = "43.104.22.228"
}
`, rand)
}

func testAccVpnCustomerGatewayConfig_description(rand int) string {
	return fmt.Sprintf(`
resource "alicloud_vpn_customer_gateway" "default" {
	name = "tf-testAccVpnCgwName%d_change"
	ip_address = "43.104.22.228"
	description = "tf-testAccVpnCgwName%d_change"
}
`, rand, rand)
}

func testAccVpnCustomerGatewayConfig_all(rand int) string {
	return fmt.Sprintf(`
resource "alicloud_vpn_customer_gateway" "default" {
	name = "tf-testAccVpnCgwName%d"
	ip_address = "43.104.22.228"
	description = "tf-testAccVpnCgwName%d"
}
`, rand, rand)
}

func testAccVpnCustomerGatewayConfig_multi(rand int) string {
	return fmt.Sprintf(`
resource "alicloud_vpn_customer_gateway" "default" {
	count = 5
	name = "tf-testAccVpnCgwName%d"
	ip_address = "43.104.22.${ 221 + count.index }"
}
`, rand)
}

func TestAccAliCloudVPNCustomerGateway_basic2(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpn_customer_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpnCustomerGatewayMap3)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVPNGatewayCustomerGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sgateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpnCustomerGatewayBasicDependence3)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":       name,
					"ip_address": "192.104.22.228",
					"asn":        "12345",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":       name,
						"ip_address": "192.104.22.228",
						"asn":        "12345",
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

var AlicloudVpnCustomerGatewayMap3 = map[string]string{}

func AlicloudVpnCustomerGatewayBasicDependence3(name string) string {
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

// Test VPNGateway CustomerGateway. >>> Resource test cases, automatically generated.
// Case 3650
func TestAccAliCloudVPNGatewayCustomerGateway_basic3650(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpn_customer_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVPNGatewayCustomerGatewayMap3650)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVPNGatewayCustomerGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpngatewaycustomergateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVPNGatewayCustomerGatewayBasicDependence3650)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_address":            "1.1.1.1",
					"customer_gateway_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ip_address":            "1.1.1.1",
						"customer_gateway_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "defaultCustomerGateway",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "defaultCustomerGateway",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"customer_gateway_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"customer_gateway_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "defaultCustomerGateway_new",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "defaultCustomerGateway_new",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"customer_gateway_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"customer_gateway_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description":           "defaultCustomerGateway",
					"ip_address":            "1.1.1.1",
					"asn":                   "1111",
					"customer_gateway_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":           "defaultCustomerGateway",
						"ip_address":            "1.1.1.1",
						"asn":                   "1111",
						"customer_gateway_name": name + "_update",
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
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AlicloudVPNGatewayCustomerGatewayMap3650 = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AlicloudVPNGatewayCustomerGatewayBasicDependence3650(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


`, name)
}

// Case 3650  twin
func TestAccAliCloudVPNGatewayCustomerGateway_basic3650_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpn_customer_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVPNGatewayCustomerGatewayMap3650)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVPNGatewayCustomerGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpngatewaycustomergateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVPNGatewayCustomerGatewayBasicDependence3650)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":           "defaultCustomerGateway_new",
					"ip_address":            "1.1.1.1",
					"asn":                   "1111",
					"customer_gateway_name": name,
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":           "defaultCustomerGateway_new",
						"ip_address":            "1.1.1.1",
						"asn":                   "1111",
						"customer_gateway_name": name,
						"tags.%":                "2",
						"tags.Created":          "TF",
						"tags.For":              "Test",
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

// Case 3650 resource_group_id
func TestAccAliCloudVPNGatewayCustomerGateway_resourceGroup3650(t *testing.T) {
	var v map[string]interface{}
	var customerGatewayId string
	resourceId := "alicloud_vpn_customer_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVPNGatewayCustomerGatewayMap3650)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVPNGatewayCustomerGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%svpngatewaycustomergateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, customerGatewayResourceGroupDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_address":            "${alicloud_eip_address.default.ip_address}",
					"customer_gateway_name": name,
					"resource_group_id":     "",
				}),
				ExpectError: regexp.MustCompile(`expected "resource_group_id" to not be an empty string`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_address":            "${alicloud_eip_address.default.ip_address}",
					"customer_gateway_name": name,
					"resource_group_id":     "${alicloud_resource_manager_resource_group.change.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ip_address":            acctest.CHECKSET,
						"customer_gateway_name": name,
						"resource_group_id":     acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "alicloud_resource_manager_resource_group.change", "id"),
					testAccCheckCustomerGatewayIdStable(resourceId, &customerGatewayId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_address":            "${alicloud_eip_address.default.ip_address}",
					"customer_gateway_name": name,
					"resource_group_id":     "${alicloud_resource_manager_resource_group.change2.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "alicloud_resource_manager_resource_group.change2", "id"),
					testAccCheckCustomerGatewayIdStable(resourceId, &customerGatewayId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_address":            "${alicloud_eip_address.default.ip_address}",
					"customer_gateway_name": name,
					"resource_group_id":     "",
				}),
				ExpectError: regexp.MustCompile(`expected "resource_group_id" to not be an empty string`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_address":            "${alicloud_eip_address.default.ip_address}",
					"customer_gateway_name": name,
					"resource_group_id":     "${alicloud_resource_manager_resource_group.change2.id}",
				}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_address":            "${alicloud_eip_address.default.ip_address}",
					"customer_gateway_name": name,
					"resource_group_id":     "${alicloud_resource_manager_resource_group.change.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ip_address":            acctest.CHECKSET,
						"customer_gateway_name": name,
						"resource_group_id":     acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "alicloud_resource_manager_resource_group.change", "id"),
					testAccCheckCustomerGatewayIdStable(resourceId, &customerGatewayId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_address":            "${alicloud_eip_address.default.ip_address}",
					"customer_gateway_name": name,
					"resource_group_id":     acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "alicloud_resource_manager_resource_group.change", "id"),
					testAccCheckCustomerGatewayIdStable(resourceId, &customerGatewayId),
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

func TestUnitVPNGatewayCustomerGatewayCreateResourceGroupWire(t *testing.T) {
	r := sdkv2.Provider().ResourcesMap["alicloud_vpn_customer_gateway"]
	r.Timeouts.Create = schema.DefaultTimeout(time.Second)
	var mu sync.Mutex
	actions := make([]string, 0)
	client := customerGatewayUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
		if err := req.ParseForm(); err != nil {
			t.Errorf("parse RPC request: %v", err)
			return
		}
		action := req.Form.Get("Action")
		mu.Lock()
		actions = append(actions, action)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "CreateCustomerGateway":
			if got := req.PostForm.Get("ResourceGroupId"); got != "rg-a" {
				t.Errorf("Create ResourceGroupId = %q, want rg-a", got)
			}
			_, _ = w.Write([]byte(`{"RequestId":"mock","CustomerGatewayId":"cgw-unit"}`))
		case "DescribeCustomerGateway":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "mock", "CustomerGatewayId": "cgw-unit", "CreateTime": 1,
				"Name": "before", "Description": "before", "IpAddress": "1.1.1.11", "ResourceGroupId": "rg-read",
				"Tags": map[string]interface{}{"Tag": []map[string]interface{}{}},
			})
		default:
			t.Errorf("unexpected RPC action: %s", action)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"UnexpectedAction","Message":"unit-test"}`))
		}
	})

	d := r.Data(nil)
	if err := d.Set("ip_address", "1.1.1.11"); err != nil {
		t.Fatal(err)
	}
	if err := d.Set("customer_gateway_name", "before"); err != nil {
		t.Fatal(err)
	}
	if err := d.Set("description", "before"); err != nil {
		t.Fatal(err)
	}
	if err := d.Set("resource_group_id", "rg-a"); err != nil {
		t.Fatal(err)
	}
	if err := r.Create(d, client); err != nil {
		t.Fatal(err)
	}
	if got := d.Id(); got != "cgw-unit" {
		t.Errorf("customer gateway ID = %q, want cgw-unit", got)
	}
	if got := d.Get("resource_group_id"); got != "rg-read" {
		t.Errorf("resource_group_id after Describe = %q, want rg-read", got)
	}
	mu.Lock()
	gotActions := append([]string(nil), actions...)
	mu.Unlock()
	wantActions := []string{"CreateCustomerGateway", "DescribeCustomerGateway"}
	if strings.Join(gotActions, ",") != strings.Join(wantActions, ",") {
		t.Fatalf("RPC sequence = %v, want %v", gotActions, wantActions)
	}
}

func TestUnitVPNGatewayCustomerGatewayCombinedUpdateWithRetry(t *testing.T) {
	r := sdkv2.Provider().ResourcesMap["alicloud_vpn_customer_gateway"]
	r.Timeouts.Update = schema.DefaultTimeout(10 * time.Second)
	oldConfig := map[string]interface{}{
		"ip_address":            "1.1.1.11",
		"customer_gateway_name": "before",
		"description":           "before",
		"resource_group_id":     "rg-a",
		"tags":                  map[string]interface{}{"env": "old", "remove": "yes"},
	}
	newConfig := map[string]interface{}{
		"ip_address":            "1.1.1.11",
		"customer_gateway_name": "after",
		"description":           "after",
		"resource_group_id":     "rg-b",
		"tags":                  map[string]interface{}{"env": "new"},
	}

	var mu sync.Mutex
	actions := make([]string, 0)
	modifyClientTokens := make([]string, 0)
	client := customerGatewayUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
		if err := req.ParseForm(); err != nil {
			t.Errorf("parse RPC request: %v", err)
			return
		}
		action := req.Form.Get("Action")
		mu.Lock()
		actions = append(actions, action)
		if action == "ModifyCustomerGatewayAttribute" {
			modifyClientTokens = append(modifyClientTokens, req.Form.Get("ClientToken"))
		}
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "ModifyCustomerGatewayAttribute":
			_, _ = w.Write([]byte(`{"RequestId":"mock"}`))
		case "MoveVpnResourceGroup":
			for key, want := range map[string]string{
				"InstanceId": "cgw-unit", "NewResourceGroupId": "rg-b", "ResourceType": "CustomerGateway",
			} {
				if got := req.PostForm.Get(key); got != want {
					t.Errorf("MoveVpnResourceGroup %s = %q, want %q", key, got, want)
				}
			}
			_, _ = w.Write([]byte(`{"RequestId":"mock"}`))
		case "UnTagResources", "TagResources":
			_, _ = w.Write([]byte(`{"RequestId":"mock"}`))
		case "DescribeCustomerGateway":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "mock", "CustomerGatewayId": "cgw-unit", "CreateTime": 1,
				"Name": "after", "Description": "after", "IpAddress": "1.1.1.11", "ResourceGroupId": "rg-b",
				"Tags": map[string]interface{}{"Tag": []map[string]interface{}{{"Key": "env", "Value": "new"}}},
			})
		default:
			t.Errorf("unexpected RPC action: %s", action)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"UnexpectedAction","Message":"unit-test"}`))
		}
	})

	old := schema.TestResourceDataRaw(t, r.Schema, oldConfig)
	old.SetId("cgw-unit")
	diff, err := r.Diff(context.Background(), old.State(), sdktf.NewResourceConfigRaw(newConfig), nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil || diff.Empty() {
		t.Fatal("combined name, resource group and tags changes produced no diff")
	}
	state, diags := r.Apply(context.Background(), old.State(), diff, client)
	if diags.HasError() {
		t.Fatalf("combined update failed: %v", diags)
	}

	mu.Lock()
	gotActions := append([]string(nil), actions...)
	gotClientTokens := append([]string(nil), modifyClientTokens...)
	mu.Unlock()
	wantActions := []string{"ModifyCustomerGatewayAttribute", "MoveVpnResourceGroup", "UnTagResources", "TagResources", "DescribeCustomerGateway"}
	if strings.Join(gotActions, ",") != strings.Join(wantActions, ",") {
		t.Fatalf("RPC sequence = %v, want %v", gotActions, wantActions)
	}
	if len(gotClientTokens) != 1 || gotClientTokens[0] == "" {
		t.Fatalf("Modify ClientTokens = %q, want one non-empty token", gotClientTokens)
	}
	if got := state.Attributes["resource_group_id"]; got != "rg-b" {
		t.Errorf("resource_group_id = %q, want rg-b", got)
	}
	if got := state.Attributes["tags.env"]; got != "new" {
		t.Errorf("tags.env = %q, want new", got)
	}
}

func customerGatewayUnitClient(t *testing.T, handler http.HandlerFunc) *connectivity.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	endpoints := &sync.Map{}
	endpoints.Store("vpc", strings.TrimPrefix(server.URL, "http://"))
	staticCredential, err := credential.NewCredential(new(credential.Config).
		SetType("access_key").SetAccessKeyId("unit-test-access-key").SetAccessKeySecret("unit-test-secret-key"))
	if err != nil {
		t.Fatal(err)
	}
	config := &connectivity.Config{
		AccessKey: "unit-test-access-key", SecretKey: "unit-test-secret-key", Credential: staticCredential,
		RegionId: "cn-hangzhou", AccountType: "ResourceOwner", Protocol: "HTTP", SkipRegionValidation: true,
		Endpoints: endpoints, SignVersion: &sync.Map{}, ClientReadTimeout: 5000, ClientConnectTimeout: 5000,
	}
	client, err := connectivity.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func testAccCheckCustomerGatewayIdStable(resourceId string, expectedId *string) resource.TestCheckFunc {
	return resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
		if *expectedId == "" {
			*expectedId = value
			return nil
		}
		if value != *expectedId {
			return fmt.Errorf("customer gateway ID changed from %s to %s", *expectedId, value)
		}
		return nil
	})
}

func customerGatewayResourceGroupDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {
  name_regex = "default"
}

resource "alicloud_resource_manager_resource_group" "change" {
  display_name        = "tf-testAcc-cgw-rg-change"
  resource_group_name = "tf-testAcc-cgw-rg-${regex("[0-9]+$", var.name)}"
}

resource "alicloud_resource_manager_resource_group" "change2" {
  display_name        = "tf-testAcc-cgw-rg-change2"
  resource_group_name = "tf-testAcc-cgw-rg2-${regex("[0-9]+$", var.name)}"
}

resource "alicloud_eip_address" "default" {
  address_name = var.name
  payment_type = "PayAsYouGo"
}

`, name)
}

// Test VPNGateway CustomerGateway. <<< Resource test cases, automatically generated.
