package slb_test

import (
	"fmt"
	"strings"
	"testing"

	slbsdk "github.com/aliyun/alibaba-cloud-sdk-go/services/slb"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/slb"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Mechanical SLB subpackage migration; does not add or alter any TypeList ordering semantics.
// collection-order: bypass servers.server_ids -- pre-existing stock TypeList; member-order semantics unchanged by this migration

func TestAccAliCloudSlbServerGroup_basic0(t *testing.T) {
	var v *slbsdk.DescribeVServerGroupAttributeResponse
	resourceId := "alicloud_slb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudSlbServerGroupMap0)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sSlbServerGroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudGaSlbServerGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id": "${alicloud_slb_load_balancer.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "ServerGroup",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "ServerGroup",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"servers": serversMap0,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "16",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"servers": serversMap2,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"servers": serversMap1,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "10",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
		},
	})
}

func TestAccAliCloudSlbServerGroup_basic0_twin(t *testing.T) {
	var v *slbsdk.DescribeVServerGroupAttributeResponse
	resourceId := "alicloud_slb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudSlbServerGroupMap0)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sSlbServerGroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudGaSlbServerGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id": "${alicloud_slb_load_balancer.default.id}",
					"name":             name,
					"tags": map[string]string{
						"Created": "TF",
						"For":     "ServerGroup",
					},
					"delete_protection_validation": "false",
					"servers":                      serversMap0,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id": CHECKSET,
						"name":             name,
						"tags.%":           "2",
						"tags.Created":     "TF",
						"tags.For":         "ServerGroup",
						"servers.#":        "16",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
		},
	})
}

func TestAccAliCloudSlbServerGroup_basic1(t *testing.T) {
	var v *slbsdk.DescribeVServerGroupAttributeResponse
	resourceId := "alicloud_slb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudSlbServerGroupMap0)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sSlbServerGroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudGaSlbServerGroupBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id": "${alicloud_slb_load_balancer.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "ServerGroup",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "ServerGroup",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"servers": []map[string]interface{}{
						{
							"type":       "eni",
							"port":       "80",
							"weight":     "10",
							"server_ids": []string{"${alicloud_ecs_network_interface.default.id}"},
						},
						{
							"port":       "100",
							"weight":     "10",
							"server_ids": []string{"${alicloud_instance.default.id}"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
		},
	})
}

func TestAccAliCloudSlbServerGroup_basic1_twin(t *testing.T) {
	var v *slbsdk.DescribeVServerGroupAttributeResponse
	resourceId := "alicloud_slb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudSlbServerGroupMap0)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sSlbServerGroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudGaSlbServerGroupBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id": "${alicloud_slb_load_balancer.default.id}",
					"name":             name,
					"tags": map[string]string{
						"Created": "TF",
						"For":     "ServerGroup",
					},
					"delete_protection_validation": "false",
					"servers": []map[string]interface{}{
						{
							"type":       "eni",
							"port":       "80",
							"weight":     "10",
							"server_ids": []string{"${alicloud_ecs_network_interface.default.id}"},
						},
						{
							"port":       "100",
							"weight":     "10",
							"server_ids": []string{"${alicloud_instance.default.id}"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id": CHECKSET,
						"name":             name,
						"tags.%":           "2",
						"tags.Created":     "TF",
						"tags.For":         "ServerGroup",
						"servers.#":        "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
		},
	})
}

func AliCloudGaSlbServerGroupBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_slb_zones" "default" {
  		available_slb_address_type = "vpc"
	}

	data "alicloud_instance_types" "default" {
  		availability_zone    = data.alicloud_slb_zones.default.zones.0.id
  		instance_type_family = "ecs.sn1ne"
	}

	data "alicloud_images" "default" {
  		name_regex  = "^ubuntu_[0-9]+_[0-9]+_x64*"
  		most_recent = true
  		owners      = "system"
	}

	resource "alicloud_vpc" "default" {
  		vpc_name   = var.name
  		cidr_block = "192.168.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
  		vswitch_name = var.name
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = "192.168.192.0/24"
  		zone_id      = data.alicloud_slb_zones.default.zones.0.id
	}

	resource "alicloud_security_group" "default" {
  		name   = var.name
  		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_instance" "default" {
  		count                      = 16
  		image_id                   = data.alicloud_images.default.images[0].id
  		instance_type              = data.alicloud_instance_types.default.instance_types[0].id
  		instance_name              = var.name
  		security_groups            = alicloud_security_group.default.*.id
  		internet_charge_type       = "PayByTraffic"
  		internet_max_bandwidth_out = "10"
  		availability_zone          = data.alicloud_slb_zones.default.zones.0.id
  		instance_charge_type       = "PostPaid"
  		system_disk_category       = "cloud_efficiency"
  		vswitch_id                 = alicloud_vswitch.default.id
	}

	resource "alicloud_slb_load_balancer" "default" {
  		load_balancer_name = var.name
  		load_balancer_spec = "slb.s1.small"
	}
`, name)

}

func AliCloudGaSlbServerGroupBasicDependence1(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_slb_zones" "default" {
  		available_slb_address_type = "vpc"
	}

	data "alicloud_instance_types" "default" {
  		availability_zone    = data.alicloud_slb_zones.default.zones.0.id
  		instance_type_family = "ecs.sn1ne"
	}

	data "alicloud_images" "default" {
  		name_regex  = "^ubuntu_[0-9]+_[0-9]+_x64*"
  		most_recent = true
  		owners      = "system"
	}

	resource "alicloud_vpc" "default" {
  		vpc_name   = var.name
  		cidr_block = "192.168.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
  		vswitch_name = var.name
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = "192.168.192.0/24"
  		zone_id      = data.alicloud_slb_zones.default.zones.0.id
	}

	resource "alicloud_security_group" "default" {
  		name   = var.name
  		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_ecs_network_interface" "default" {
		network_interface_name = var.name
  		vswitch_id             = alicloud_vswitch.default.id
  		security_group_ids     = [alicloud_security_group.default.id]
	}

	resource "alicloud_instance" "default" {
  		image_id                   = data.alicloud_images.default.images[0].id
  		instance_type              = data.alicloud_instance_types.default.instance_types[0].id
  		instance_name              = var.name
  		security_groups            = alicloud_security_group.default.*.id
  		internet_charge_type       = "PayByTraffic"
  		internet_max_bandwidth_out = "10"
  		availability_zone          = data.alicloud_slb_zones.default.zones.0.id
  		instance_charge_type       = "PostPaid"
  		system_disk_category       = "cloud_efficiency"
  		vswitch_id                 = alicloud_vswitch.default.id
	}

	resource "alicloud_slb_load_balancer" "default" {
  		load_balancer_name = var.name
  		vswitch_id         = alicloud_vswitch.default.id
  		load_balancer_spec = "slb.s2.small"
	}
`, name)
}

var AliCloudSlbServerGroupMap0 = map[string]string{}

var serversMap0 = []map[string]interface{}{
	{
		"port":       "1",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.0.id}"},
	},
	{
		"port":       "2",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.1.id}"},
	},
	{
		"port":       "3",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.2.id}"},
	},
	{
		"port":       "4",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.3.id}"},
	},
	{
		"port":       "5",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.4.id}"},
	},
	{
		"port":       "6",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.5.id}"},
	},
	{
		"port":       "7",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.6.id}"},
	},
	{
		"port":       "8",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.7.id}"},
	},
	{
		"port":       "9",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.8.id}"},
	},
	{
		"port":       "10",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.9.id}"},
	},
	{
		"port":       "11",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.10.id}"},
	},
	{
		"port":       "12",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.11.id}"},
	},
	{
		"port":       "13",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.12.id}"},
	},
	{
		"port":       "14",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.13.id}"},
	},
	{
		"port":       "15",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.14.id}"},
	},
	{
		"port":       "16",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.15.id}"},
	},
}

var serversMap1 = []map[string]interface{}{
	{
		"port":       "1",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.0.id}"},
	},
	{
		"port":       "2",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.1.id}"},
	},
	{
		"port":       "3",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.2.id}"},
	},
	{
		"port":       "4",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.3.id}"},
	},
	{
		"port":       "5",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.4.id}"},
	},
	{
		"port":       "6",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.5.id}"},
	},
	{
		"port":       "7",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.6.id}"},
	},
	{
		"port":       "8",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.7.id}"},
	},
	{
		"port":       "9",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.8.id}"},
	},
	{
		"port":       "10",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.9.id}"},
	},
}

var serversMap2 = []map[string]interface{}{
	{
		"port":       "15",
		"weight":     "10",
		"server_ids": []string{"${alicloud_instance.default.14.id}"},
	},
}

func TestAccAliCloudSlbServerGroup_serversEci(t *testing.T) {
	var v *slbsdk.DescribeVServerGroupAttributeResponse
	resourceId := "alicloud_slb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudSlbServerGroupMap0)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	// ECI ContainerGroupName only accepts lowercase letters, digits and hyphens.
	name := fmt.Sprintf("tf-testacc%sslbservergroupeci%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudSlbServerGroupEciConfigDependence)
	config := testAccConfig(map[string]interface{}{
		"load_balancer_id": "${alicloud_slb_load_balancer.default.id}",
		"servers": []map[string]interface{}{
			{
				"type":       "eci",
				"port":       "80",
				"weight":     "100",
				"server_ids": []string{"${alicloud_eci_container_group.default.id}"},
			},
		},
	})
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "servers.*", map[string]string{
						"type": "eci",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
		},
	})
}

func AliCloudSlbServerGroupEciConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_slb_zones" "default" {
	available_slb_address_type = "vpc"
}

resource "alicloud_vpc" "default" {
	vpc_name   = var.name
	cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default" {
	vswitch_name = var.name
	vpc_id       = alicloud_vpc.default.id
	cidr_block   = "192.168.0.0/24"
	zone_id      = data.alicloud_slb_zones.default.zones.0.id
}

resource "alicloud_security_group" "default" {
	name   = var.name
	vpc_id = alicloud_vpc.default.id
}

resource "alicloud_slb_load_balancer" "default" {
	load_balancer_name = var.name
	vswitch_id         = alicloud_vswitch.default.id
	load_balancer_spec = "slb.s2.small"
	address_type       = "intranet"
}

resource "alicloud_eci_container_group" "default" {
	container_group_name = var.name
	vswitch_id           = alicloud_vswitch.default.id
	security_group_id    = alicloud_security_group.default.id
	containers {
		image             = "registry-vpc.%s.aliyuncs.com/eci_open/nginx:alpine"
		name              = "nginx"
		image_pull_policy = "IfNotPresent"
		commands          = ["/bin/sh", "-c", "sleep 9999"]
		ports {
			port     = 80
			protocol = "TCP"
		}
	}
}
`, name, acctest.DefaultRegionToTest)
}

func TestUnitAlicloudSlbServerGroupServerTypeValidation(t *testing.T) {
	cases := []struct {
		name    string
		ctype   string
		wantErr bool
	}{
		{name: "ecs", ctype: "ecs", wantErr: false},
		{name: "eni", ctype: "eni", wantErr: false},
		{name: "eci", ctype: "eci", wantErr: false},
		{name: "invalid", ctype: "instance", wantErr: true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			servers := []interface{}{
				map[string]interface{}{
					"type":       c.ctype,
					"port":       80,
					"weight":     100,
					"server_ids": []interface{}{"eci-test"},
				},
			}
			diags := slb.ResourceServerGroup().Validate(sdkterraform.NewResourceConfigRaw(map[string]interface{}{
				"load_balancer_id": "lb-test",
				"servers":          servers,
			}))
			var messages []string
			for _, d := range diags {
				messages = append(messages, d.Summary+" "+d.Detail)
			}
			report := strings.Join(messages, " | ")

			if gotErr := diags.HasError(); gotErr != c.wantErr {
				t.Fatalf("type %q: want validation error %v, got %v: %s", c.ctype, c.wantErr, gotErr, report)
			}
		})
	}
}
