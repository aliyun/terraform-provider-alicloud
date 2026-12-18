package ga_test

// collection-order: bypass protocols -- pre-existing multi-member TypeList attribute left untouched by this migration; convergent reorder coverage is pre-existing debt outside this change

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ga"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudGaCustomRoutingEndpointGroupDestination_basic0(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, config.GaSupportRegions)
	resourceId := "alicloud_ga_custom_routing_endpoint_group_destination.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudGaCustomRoutingEndpointGroupDestinationMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ga.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeGaCustomRoutingEndpointGroupDestination")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sGaCustomRoutingEndpointGroupDestination%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudGaCustomRoutingEndpointGroupDestinationBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"endpoint_group_id": "${alicloud_ga_custom_routing_endpoint_group.default.id}",
					"protocols":         []string{"TCP"},
					"from_port":         "1",
					"to_port":           "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"endpoint_group_id": acctest.CHECKSET,
						"protocols.#":       "1",
						"protocols.0":       "TCP",
						"from_port":         "1",
						"to_port":           "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"protocols": []string{"UDP"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"protocols.#": "1",
						"protocols.0": "UDP",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"protocols": []string{"TCP", "UDP"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"protocols.#": "2",
						"protocols.0": "TCP",
						"protocols.1": "UDP",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"from_port": "2",
					"to_port":   "3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"from_port": "2",
						"to_port":   "3",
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

var AliCloudGaCustomRoutingEndpointGroupDestinationMap = map[string]string{
	"accelerator_id": acctest.CHECKSET,
	"listener_id":    acctest.CHECKSET,
	"custom_routing_endpoint_group_destination_id": acctest.CHECKSET,
	"status": acctest.CHECKSET,
}

func AliCloudGaCustomRoutingEndpointGroupDestinationBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_vpcs" "default" {
  		name_regex = "default-NODELETING"
	}

	data "alicloud_vswitches" "default" {
  		vpc_id = data.alicloud_vpcs.default.ids.0
	}

	data "alicloud_ga_accelerators" "default" {
  		status = "active"
        bandwidth_billing_type = "BandwidthPackage"
	}
	
	resource "alicloud_ga_bandwidth_package" "default" {
  		bandwidth      = 100
  		type           = "Basic"
  		bandwidth_type = "Basic"
  		payment_type   = "PayAsYouGo"
  		billing_type   = "PayBy95"
  		ratio          = 30
	}
	
	resource "alicloud_ga_bandwidth_package_attachment" "default" {
  		accelerator_id       = data.alicloud_ga_accelerators.default.accelerators.0.id
  		bandwidth_package_id = alicloud_ga_bandwidth_package.default.id
	}
	
	resource "alicloud_ga_listener" "default" {
  		accelerator_id = alicloud_ga_bandwidth_package_attachment.default.accelerator_id
		listener_type  = "CustomRouting"
  		port_ranges {
    		from_port = 10000
    		to_port   = 16000
  		}
	}

	resource "alicloud_ga_custom_routing_endpoint_group" "default" {
  		accelerator_id                     = alicloud_ga_listener.default.accelerator_id
  		listener_id                        = alicloud_ga_listener.default.id
  		endpoint_group_region              = "%s"
  		custom_routing_endpoint_group_name = var.name
  		description                        = var.name
	}
`, name, acctest.DefaultRegionToTest)
}
