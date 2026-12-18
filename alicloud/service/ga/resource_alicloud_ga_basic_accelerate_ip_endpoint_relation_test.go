package ga_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ga"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudGaBasicAccelerateIpEndpointRelation_basic0(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, config.GaSupportRegions)
	resourceId := "alicloud_ga_basic_accelerate_ip_endpoint_relation.default"
	ra := acctest.ResourceAttrInit(resourceId, resourceAlicloudGaBasicAccelerateIpEndpointRelationMap)
	var providers []*schema.Provider
	providerFactories := map[string]func() (*schema.Provider, error){
		"alicloud": func() (*schema.Provider, error) {
			p := acctest.Provider
			providers = append(providers, p)
			return p, nil
		},
	}
	testAccCheck := ra.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccGaBasicAccelerateIpEndpointRelation-name%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceAlicloudGaBasicAccelerateIpEndpointRelationBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithTime(t, []int{1})
		},
		ProviderFactories: providerFactories,
		CheckDestroy:      testAccCheckGaBasicAccelerateIpEndpointRelationDestroyWithProviders(&providers),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"accelerator_id":   "${alicloud_ga_basic_accelerate_ip.default.accelerator_id}",
					"accelerate_ip_id": "${alicloud_ga_basic_accelerate_ip.default.id}",
					"endpoint_id":      "${alicloud_ga_basic_endpoint.default.endpoint_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckGaBasicAccelerateIpEndpointRelationExistsWithProviders(resourceId, v, &providers),
					testAccCheck(map[string]string{
						"accelerator_id":   acctest.CHECKSET,
						"accelerate_ip_id": acctest.CHECKSET,
						"endpoint_id":      acctest.CHECKSET,
					}),
				),
			},
		},
	})
}

func testAccCheckGaBasicAccelerateIpEndpointRelationDestroyWithProviders(providers *[]*schema.Provider) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, provider := range *providers {
			if provider.Meta() == nil {
				continue
			}
			if err := testAccCheckGaBasicAccelerateIpEndpointRelationDestroyWithProvider(s, provider); err != nil {
				return err
			}
		}
		return nil
	}
}

func testAccCheckGaBasicAccelerateIpEndpointRelationDestroyWithProvider(s *terraform.State, provider *schema.Provider) error {
	client := provider.Meta().(*client.AliyunClient)
	gaService := ga.NewService(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_ga_basic_accelerate_ip_endpoint_relation" {
			continue
		}
		resp, err := gaService.DescribeGaBasicAccelerateIpEndpointRelation(rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return err
		} else {
			return fmt.Errorf("Ga Basic Accelerate Ip Endpoint Relation still exist,  ID %s ", fmt.Sprintf("%v:%v:%v", resp["AcceleratorId"], resp["AccelerateIpId"], resp["EndpointId"]))
		}
	}

	return nil
}

func testAccCheckGaBasicAccelerateIpEndpointRelationExistsWithProviders(n string, res map[string]interface{}, providers *[]*schema.Provider) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("No alicloud_ga_basic_accelerate_ip_endpoint_relation ID is set")
		}
		for _, provider := range *providers {
			if provider.Meta() == nil {
				continue
			}

			client := provider.Meta().(*client.AliyunClient)
			gaService := ga.NewService(client)

			resp, err := gaService.DescribeGaBasicAccelerateIpEndpointRelation(rs.Primary.ID)
			if err != nil {
				if errs.NotFoundError(err) {
					continue
				}
				return err
			}
			res = resp
			return nil
		}
		return fmt.Errorf("alicloud_ga_basic_accelerate_ip_endpoint_relation not found")
	}
}

var resourceAlicloudGaBasicAccelerateIpEndpointRelationMap = map[string]string{
	"status": acctest.CHECKSET,
}

func resourceAlicloudGaBasicAccelerateIpEndpointRelationBasicDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	provider "alicloud" {
  		alias  = "sz"
  		region = "cn-shenzhen"
	}

	provider "alicloud" {
  		alias  = "hz"
  		region = "cn-hangzhou"
	}

	data "alicloud_vpcs" "default" {
  		provider   = "alicloud.sz"
  		name_regex = "default-NODELETING"
	}

	data "alicloud_vswitches" "default" {
  		provider = "alicloud.sz"
  		vpc_id   = data.alicloud_vpcs.default.ids.0
	}

	resource "alicloud_security_group" "default" {
  		provider = "alicloud.sz"
  		vpc_id   = data.alicloud_vpcs.default.ids.0
	}

	resource "alicloud_ecs_network_interface" "default" {
  		provider           = "alicloud.sz"
  		vswitch_id         = data.alicloud_vswitches.default.ids.0
  		security_group_ids = [alicloud_security_group.default.id]
	}

	resource "alicloud_ga_basic_accelerator" "default" {
  		duration               = 1
  		pricing_cycle          = "Month"
  		basic_accelerator_name = var.name
  		description            = var.name
  		bandwidth_billing_type = "CDT"
  		auto_pay               = true
  		auto_use_coupon        = "true"
  		auto_renew             = false
  		auto_renew_duration    = 1
	}

	resource "alicloud_ga_basic_ip_set" "default" {
  		accelerator_id       = alicloud_ga_basic_accelerator.default.id
  		accelerate_region_id = "cn-hangzhou"
  		isp_type             = "BGP"
  		bandwidth            = "5"
	}

	resource "alicloud_ga_basic_accelerate_ip" "default" {
  		accelerator_id = alicloud_ga_basic_ip_set.default.accelerator_id
  		ip_set_id      = alicloud_ga_basic_ip_set.default.id
	}

	resource "alicloud_ga_basic_endpoint_group" "default" {
  		accelerator_id        = alicloud_ga_basic_accelerator.default.id
  		endpoint_group_region = "cn-shenzhen"
	}

	resource "alicloud_ga_basic_endpoint" "default" {
  		accelerator_id            = alicloud_ga_basic_accelerator.default.id
  		endpoint_group_id         = alicloud_ga_basic_endpoint_group.default.id
  		endpoint_type             = "ENI"
  		endpoint_address          = alicloud_ecs_network_interface.default.id
  		endpoint_sub_address_type = "primary"
  		endpoint_sub_address      = "192.168.0.1"
  		basic_endpoint_name       = var.name
	}
`, name)
}
