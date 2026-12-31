package nlb_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/nlb"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudNlbServerGroup_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNLBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNLBServerGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"vpc_id":            "${data.alicloud_vpcs.default.vpcs.0.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name,
						"vpc_id":            acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_drain_enabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain_timeout": "60",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_drain_timeout": "60",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check": []map[string]interface{}{
						{
							"health_check_interval":        "2",
							"health_check_url":             "/tf-testAcc",
							"unhealthy_threshold":          "3",
							"health_check_connect_timeout": "1",
							"health_check_enabled":         "true",
							"health_check_connect_port":    "46325",
							"healthy_threshold":            "3",
							"http_check_method":            "HEAD",
							"health_check_domain":          "tf-testAcc.com",
							"health_check_http_code":       []string{"http_2xx", "http_3xx", "http_4xx"},
							"health_check_type":            "HTTP",
							"health_check_http_version":    "HTTP1.0",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check": []map[string]interface{}{
						{
							"health_check_interval":        "2",
							"health_check_url":             "/tf-testAcc",
							"unhealthy_threshold":          "3",
							"health_check_connect_timeout": "1",
							"health_check_enabled":         "true",
							"health_check_connect_port":    "46325",
							"healthy_threshold":            "3",
							"http_check_method":            "HEAD",
							"health_check_domain":          "tf-testAcc.com",
							"health_check_http_code":       []string{"http_2xx", "http_3xx", "http_4xx"},
							"health_check_type":            "HTTP",
							"health_check_http_version":    "HTTP1.0",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check": []map[string]interface{}{
						{
							"health_check_interval":        "2",
							"health_check_url":             "/tf-testAcc",
							"unhealthy_threshold":          "3",
							"health_check_connect_timeout": "1",
							"health_check_enabled":         "true",
							"health_check_connect_port":    "46325",
							"healthy_threshold":            "3",
							"http_check_method":            "HEAD",
							"health_check_domain":          "tf-testAcc.com",
							"health_check_http_code":       []string{"http_2xx", "http_3xx", "http_4xx"},
							"health_check_type":            "HTTP",
							"health_check_http_version":    "HTTP1.1",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check.#": "1",
						"health_check.0.health_check_http_version": "HTTP1.1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"preserve_client_ip_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"preserve_client_ip_enabled": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scheduler": "Tch",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scheduler": "Tch",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name + "-update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name + "-update",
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
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudNlbServerGroup_basic0_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNLBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNLBServerGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"address_ip_version":       "Ipv4",
					"any_port_enabled":         "true",
					"connection_drain_enabled": "true",
					"connection_drain_timeout": "60",
					"health_check": []map[string]interface{}{
						{
							"health_check_interval":        "2",
							"health_check_url":             "/tf-testAcc",
							"unhealthy_threshold":          "3",
							"health_check_connect_timeout": "1",
							"health_check_enabled":         "true",
							"health_check_connect_port":    "46325",
							"healthy_threshold":            "3",
							"http_check_method":            "HEAD",
							"health_check_domain":          "tf-testAcc.com",
							"health_check_http_code":       []string{"http_2xx", "http_3xx", "http_4xx"},
							"health_check_type":            "HTTP",
							"health_check_http_version":    "HTTP1.0",
						},
					},
					"preserve_client_ip_enabled": "false",
					"protocol":                   "UDP",
					"resource_group_id":          "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"scheduler":                  "Tch",
					"server_group_name":          name,
					"server_group_type":          "Ip",
					"vpc_id":                     "${data.alicloud_vpcs.default.vpcs.0.id}",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"address_ip_version":         "Ipv4",
						"any_port_enabled":           "true",
						"connection_drain_enabled":   "true",
						"connection_drain_timeout":   "60",
						"health_check.#":             "1",
						"preserve_client_ip_enabled": "false",
						"protocol":                   "UDP",
						"resource_group_id":          acctest.CHECKSET,
						"scheduler":                  "Tch",
						"server_group_name":          name,
						"server_group_type":          "Ip",
						"vpc_id":                     acctest.CHECKSET,
						"tags.%":                     "2",
						"tags.Created":               "TF",
						"tags.For":                   "Test",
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

var AliCloudNLBServerGroupMap0 = map[string]string{
	"address_ip_version":         acctest.CHECKSET,
	"health_check.#":             acctest.CHECKSET,
	"preserve_client_ip_enabled": acctest.CHECKSET,
	"protocol":                   acctest.CHECKSET,
	"region_id":                  acctest.CHECKSET,
	"resource_group_id":          acctest.CHECKSET,
	"scheduler":                  acctest.CHECKSET,
	"server_group_type":          acctest.CHECKSET,
	"status":                     acctest.CHECKSET,
}

func AliCloudNLBServerGroupBasicDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}
data "alicloud_vpcs" "default" {
    name_regex = "^default-NODELETING$"
}
data "alicloud_resource_manager_resource_groups" "default" {}
`, name)
}

func TestAccAliCloudNlbServerGroup_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNLBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNLBServerGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":            "${data.alicloud_vpcs.default.ids.0}",
					"server_group_name": "${var.name}",
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":            acctest.CHECKSET,
						"server_group_name": name,
						"health_check.#":    "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": "${var.name}_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scheduler": "Wrr",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scheduler": "Wrr",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled":         "true",
							"health_check_type":            "TCP",
							"health_check_connect_port":    "0",
							"healthy_threshold":            "2",
							"unhealthy_threshold":          "2",
							"health_check_connect_timeout": "5",
							"health_check_interval":        "10",
							"http_check_method":            "GET",
							"health_check_url":             "/test/index.html",
							"health_check_domain":          "tf-testAcc.com",
							"health_check_http_code":       []string{"http_2xx", "http_3xx", "http_4xx"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain":         "true",
					"connection_drain_timeout": "60",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_drain":         "true",
						"connection_drain_timeout": "60",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "tfTestAcc5",
						"For":     "Tftestacc 5",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "tfTestAcc5",
						"tags.For":     "Tftestacc 5",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name":        "${var.name}",
					"scheduler":                "Rr",
					"connection_drain_timeout": "100",
					"tags": map[string]string{
						"Created": "tfTestAcc6",
						"For":     "Tftestacc 6",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name":        name,
						"scheduler":                "Rr",
						"connection_drain_timeout": "100",
						"tags.%":                   "2",
						"tags.Created":             "tfTestAcc6",
						"tags.For":                 "Tftestacc 6",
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

func TestAccAliCloudNlbServerGroup_basic3734(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNlbServerGroupMap3734)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNlbServerGroupBasicDependence3734)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"vpc_id":            "${alicloud_vpc.defaultxDhVj6.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name,
						"vpc_id":            acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"preserve_client_ip_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"preserve_client_ip_enabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"protocol":          "TCP",
					"server_group_type": "Instance",
					"server_group_name": name + "_update",
					"vpc_id":            "${alicloud_vpc.defaultxDhVj6.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"protocol":          "TCP",
						"server_group_type": "Instance",
						"server_group_name": name + "_update",
						"vpc_id":            acctest.CHECKSET,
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

var AliCloudNlbServerGroupMap3734 = map[string]string{
	"status":                     acctest.CHECKSET,
	"address_ip_version":         acctest.CHECKSET,
	"scheduler":                  acctest.CHECKSET,
	"health_check.#":             acctest.CHECKSET,
	"server_group_type":          acctest.CHECKSET,
	"preserve_client_ip_enabled": acctest.CHECKSET,
	"connection_drain_enabled":   acctest.CHECKSET,
	"connection_drain_timeout":   acctest.CHECKSET,
	"any_port_enabled":           acctest.CHECKSET,
	"protocol":                   acctest.CHECKSET,
}

func AliCloudNlbServerGroupBasicDependence3734(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "defaultxDhVj6" {
  description = "ceshi"
  vpc_name    = var.name

  cidr_block = "10.0.0.0/8"
}


`, name)
}

// Case 4668

func TestAccAliCloudNlbServerGroup_basic4668(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNlbServerGroupMap4668)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNlbServerGroupBasicDependence4668)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"any_port_enabled":  "false",
					"protocol":          "UDP",
					"server_group_type": "Instance",
					"server_group_name": name,
					"vpc_id":            "${alicloud_vpc.defaultEyoN1M.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_type":            "HTTP",
							"health_check_connect_port":    "0",
							"healthy_threshold":            "2",
							"unhealthy_threshold":          "2",
							"health_check_enabled":         "true",
							"health_check_connect_timeout": "20",
							"health_check_interval":        "10",
							"health_check_domain":          "example.com",
							"health_check_url":             "/rdk",
							"health_check_http_code": []string{
								"http_2xx", "http_3xx", "http_4xx"},
							"http_check_method":         "HEAD",
							"health_check_http_version": "HTTP1.0",
						},
					},
					"scheduler":                "Qch",
					"connection_drain_timeout": "20",
					"connection_drain_enabled": "true",
					"address_ip_version":       "Ipv4",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"any_port_enabled":         "false",
						"protocol":                 "UDP",
						"server_group_type":        "Instance",
						"server_group_name":        name,
						"vpc_id":                   acctest.CHECKSET,
						"scheduler":                "Qch",
						"connection_drain_timeout": "20",
						"connection_drain_enabled": "true",
						"address_ip_version":       "Ipv4",
						"tags.%":                   "2",
						"tags.Created":             "TF",
						"tags.For":                 "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"preserve_client_ip_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"preserve_client_ip_enabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_drain_enabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scheduler": "Qch",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scheduler": "Qch",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain_timeout": "10",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_drain_timeout": "10",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain_timeout": "20",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_drain_timeout": "20",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled":         "true",
							"health_check_connect_port":    "0",
							"health_check_connect_timeout": "20",
							"health_check_interval":        "10",
							"health_check_domain":          "example.com",
							"health_check_http_code":       []string{"http_4xx"},
							"http_check_method":            "HEAD",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"preserve_client_ip_enabled": "true",
					"connection_drain_enabled":   "true",
					"any_port_enabled":           "true",
					"protocol":                   "UDP",
					"server_group_type":          "Instance",
					"server_group_name":          name + "_update",
					"vpc_id":                     "${alicloud_vpc.defaultEyoN1M.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled":         "true",
							"health_check_type":            "TCP",
							"health_check_connect_port":    "1",
							"healthy_threshold":            "2",
							"unhealthy_threshold":          "2",
							"health_check_connect_timeout": "1",
							"health_check_interval":        "5",
							"health_check_domain":          "$SERVER_IP",
							"health_check_url":             "/rdktest",
							"health_check_http_code": []string{
								"http_2xx"},
							"http_check_method": "HEAD",
						},
					},
					"scheduler":                "Qch",
					"connection_drain_timeout": "10",
					"address_ip_version":       "Ipv4",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"preserve_client_ip_enabled": "true",
						"connection_drain_enabled":   "true",
						"any_port_enabled":           "true",
						"protocol":                   "UDP",
						"server_group_type":          "Instance",
						"server_group_name":          name + "_update",
						"vpc_id":                     acctest.CHECKSET,
						"scheduler":                  "Qch",
						"connection_drain_timeout":   "10",
						"address_ip_version":         "Ipv4",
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

var AliCloudNlbServerGroupMap4668 = map[string]string{
	"status":                     acctest.CHECKSET,
	"address_ip_version":         acctest.CHECKSET,
	"scheduler":                  acctest.CHECKSET,
	"health_check.#":             acctest.CHECKSET,
	"server_group_type":          acctest.CHECKSET,
	"preserve_client_ip_enabled": acctest.CHECKSET,
	"connection_drain_enabled":   acctest.CHECKSET,
	"connection_drain_timeout":   acctest.CHECKSET,
	"any_port_enabled":           acctest.CHECKSET,
	"protocol":                   acctest.CHECKSET,
}

func AliCloudNlbServerGroupBasicDependence4668(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "defaultEyoN1M" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name

}


`, name)
}

// Case 4639

func TestAccAliCloudNlbServerGroup_basic4639(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNlbServerGroupMap4639)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNlbServerGroupBasicDependence4639)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"vpc_id":            "${alicloud_vpc.testsr.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name,
						"vpc_id":            acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"preserve_client_ip_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"preserve_client_ip_enabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_drain_enabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scheduler": "Wrr",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scheduler": "Wrr",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain_timeout": "10",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_drain_timeout": "10",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scheduler": "Rr",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scheduler": "Rr",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain_timeout": "20",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_drain_timeout": "20",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scheduler": "Wrr",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scheduler": "Wrr",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scheduler": "Tch",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scheduler": "Tch",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"preserve_client_ip_enabled": "true",
					"connection_drain_enabled":   "true",
					"any_port_enabled":           "true",
					"protocol":                   "TCP",
					"server_group_type":          "Instance",
					"server_group_name":          name + "_update",
					"vpc_id":                     "${alicloud_vpc.testsr.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled":         "true",
							"health_check_type":            "TCP",
							"health_check_connect_port":    "1",
							"healthy_threshold":            "2",
							"unhealthy_threshold":          "2",
							"health_check_connect_timeout": "1",
							"health_check_interval":        "5",
							"health_check_domain":          "$SERVER_IP",
							"health_check_url":             "/rdktest",
							"health_check_http_code": []string{
								"http_2xx"},
							"http_check_method": "HEAD",
						},
					},
					"scheduler":                "Wrr",
					"connection_drain_timeout": "10",
					"address_ip_version":       "Ipv4",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"preserve_client_ip_enabled": "true",
						"connection_drain_enabled":   "true",
						"any_port_enabled":           "true",
						"protocol":                   "TCP",
						"server_group_type":          "Instance",
						"server_group_name":          name + "_update",
						"vpc_id":                     acctest.CHECKSET,
						"scheduler":                  "Wrr",
						"connection_drain_timeout":   "10",
						"address_ip_version":         "Ipv4",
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

var AliCloudNlbServerGroupMap4639 = map[string]string{
	"status":                     acctest.CHECKSET,
	"address_ip_version":         acctest.CHECKSET,
	"scheduler":                  acctest.CHECKSET,
	"health_check.#":             acctest.CHECKSET,
	"server_group_type":          acctest.CHECKSET,
	"preserve_client_ip_enabled": acctest.CHECKSET,
	"connection_drain_enabled":   acctest.CHECKSET,
	"connection_drain_timeout":   acctest.CHECKSET,
	"any_port_enabled":           acctest.CHECKSET,
	"protocol":                   acctest.CHECKSET,
}

func AliCloudNlbServerGroupBasicDependence4639(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "testsr" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name

}


`, name)
}

// Case 4662

func TestAccAliCloudNlbServerGroup_basic4662(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNlbServerGroupMap4662)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNlbServerGroupBasicDependence4662)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"vpc_id":            "${alicloud_vpc.defaultEyoN1M.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name,
						"vpc_id":            acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"preserve_client_ip_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"preserve_client_ip_enabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_drain_enabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scheduler": "Wrr",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scheduler": "Wrr",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain_timeout": "10",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_drain_timeout": "10",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain_timeout": "20",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_drain_timeout": "20",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"preserve_client_ip_enabled": "true",
					"connection_drain_enabled":   "true",
					"any_port_enabled":           "true",
					"protocol":                   "TCP_UDP",
					"server_group_type":          "Instance",
					"server_group_name":          name + "_update",
					"vpc_id":                     "${alicloud_vpc.defaultEyoN1M.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled":         "true",
							"health_check_type":            "TCP",
							"health_check_connect_port":    "1",
							"healthy_threshold":            "2",
							"unhealthy_threshold":          "2",
							"health_check_connect_timeout": "1",
							"health_check_interval":        "5",
							"health_check_domain":          "$SERVER_IP",
							"health_check_url":             "/rdktest",
							"health_check_http_code": []string{
								"http_2xx", "http_4xx"},
							"http_check_method": "HEAD",
						},
					},
					"scheduler":                "Wrr",
					"connection_drain_timeout": "10",
					"address_ip_version":       "DualStack",
					"resource_group_id":        "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"preserve_client_ip_enabled": "true",
						"connection_drain_enabled":   "true",
						"any_port_enabled":           "true",
						"protocol":                   "TCP_UDP",
						"server_group_type":          "Instance",
						"server_group_name":          name + "_update",
						"vpc_id":                     acctest.CHECKSET,
						"scheduler":                  "Wrr",
						"connection_drain_timeout":   "10",
						"address_ip_version":         "DualStack",
						"resource_group_id":          acctest.CHECKSET,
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

var AliCloudNlbServerGroupMap4662 = map[string]string{
	"status":                     acctest.CHECKSET,
	"address_ip_version":         acctest.CHECKSET,
	"scheduler":                  acctest.CHECKSET,
	"health_check.#":             acctest.CHECKSET,
	"server_group_type":          acctest.CHECKSET,
	"preserve_client_ip_enabled": acctest.CHECKSET,
	"connection_drain_enabled":   acctest.CHECKSET,
	"connection_drain_timeout":   acctest.CHECKSET,
	"any_port_enabled":           acctest.CHECKSET,
	"protocol":                   acctest.CHECKSET,
}

func AliCloudNlbServerGroupBasicDependence4662(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "defaultEyoN1M" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name

  enable_ipv6 = true
}

data "alicloud_resource_manager_resource_groups" "default"{
	status = "OK"
}

`, name)
}

// Case 5353

func TestAccAliCloudNlbServerGroup_basic5353(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNlbServerGroupMap5353)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNlbServerGroupBasicDependence5353)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"vpc_id":            "${alicloud_vpc.sgtestnlb.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name,
						"vpc_id":            acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_drain_enabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain_timeout": "10",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_drain_timeout": "10",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain_enabled": "true",
					"any_port_enabled":         "true",
					"protocol":                 "TCP",
					"server_group_type":        "Ip",
					"server_group_name":        name + "_update",
					"vpc_id":                   "${alicloud_vpc.sgtestnlb.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled":         "true",
							"health_check_type":            "HTTP",
							"health_check_connect_port":    "1",
							"healthy_threshold":            "2",
							"unhealthy_threshold":          "2",
							"health_check_connect_timeout": "1",
							"health_check_interval":        "5",
							"health_check_domain":          "$SERVER_IP",
							"health_check_url":             "/rdktest",
							"health_check_http_code": []string{
								"http_2xx"},
							"http_check_method":         "HEAD",
							"health_check_http_version": "HTTP1.0",
						},
					},
					"connection_drain_timeout": "10",
					"address_ip_version":       "Ipv4",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_drain_enabled": "true",
						"any_port_enabled":         "true",
						"protocol":                 "TCP",
						"server_group_type":        "Ip",
						"server_group_name":        name + "_update",
						"vpc_id":                   acctest.CHECKSET,
						"connection_drain_timeout": "10",
						"address_ip_version":       "Ipv4",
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

var AliCloudNlbServerGroupMap5353 = map[string]string{
	"status":                     acctest.CHECKSET,
	"address_ip_version":         acctest.CHECKSET,
	"scheduler":                  acctest.CHECKSET,
	"health_check.#":             acctest.CHECKSET,
	"server_group_type":          acctest.CHECKSET,
	"preserve_client_ip_enabled": acctest.CHECKSET,
	"connection_drain_enabled":   acctest.CHECKSET,
	"connection_drain_timeout":   acctest.CHECKSET,
	"any_port_enabled":           acctest.CHECKSET,
	"protocol":                   acctest.CHECKSET,
}

func AliCloudNlbServerGroupBasicDependence5353(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "sgtestnlb" {
  description = "nlb tf用例测试"
  cidr_block  = "172.16.0.0/12"
  vpc_name    = var.name

}


`, name)
}

// Case 3734  twin

func TestAccAliCloudNlbServerGroup_basic3734_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNlbServerGroupMap3734)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNlbServerGroupBasicDependence3734)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"preserve_client_ip_enabled": "true",
					"protocol":                   "TCP",
					"server_group_type":          "Instance",
					"server_group_name":          name,
					"vpc_id":                     "${alicloud_vpc.defaultxDhVj6.id}",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"preserve_client_ip_enabled": "true",
						"protocol":                   "TCP",
						"server_group_type":          "Instance",
						"server_group_name":          name,
						"vpc_id":                     acctest.CHECKSET,
						"tags.%":                     "2",
						"tags.Created":               "TF",
						"tags.For":                   "Test",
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

// Case 4668  twin

func TestAccAliCloudNlbServerGroup_basic4668_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNlbServerGroupMap4668)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNlbServerGroupBasicDependence4668)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"any_port_enabled":  "false",
					"protocol":          "UDP",
					"server_group_type": "Instance",
					"server_group_name": name,
					"vpc_id":            "${alicloud_vpc.defaultEyoN1M.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_type":            "HTTP",
							"health_check_connect_port":    "0",
							"healthy_threshold":            "2",
							"unhealthy_threshold":          "2",
							"health_check_enabled":         "true",
							"health_check_connect_timeout": "20",
							"health_check_interval":        "10",
							"health_check_domain":          "example.com",
							"health_check_url":             "/rdk",
							"health_check_http_code": []string{
								"http_2xx", "http_3xx", "http_4xx"},
							"http_check_method":         "HEAD",
							"health_check_http_version": "HTTP1.0",
						},
					},
					"scheduler":                "Qch",
					"connection_drain_timeout": "20",
					"connection_drain_enabled": "true",
					"address_ip_version":       "Ipv4",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"any_port_enabled":         "false",
						"protocol":                 "UDP",
						"server_group_type":        "Instance",
						"server_group_name":        name,
						"vpc_id":                   acctest.CHECKSET,
						"scheduler":                "Qch",
						"connection_drain_timeout": "20",
						"connection_drain_enabled": "true",
						"address_ip_version":       "Ipv4",
						"tags.%":                   "2",
						"tags.Created":             "TF",
						"tags.For":                 "Test",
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

// Case 4639  twin

func TestAccAliCloudNlbServerGroup_basic4639_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNlbServerGroupMap4639)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNlbServerGroupBasicDependence4639)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"any_port_enabled":  "false",
					"protocol":          "TCP",
					"server_group_type": "Instance",
					"server_group_name": name,
					"vpc_id":            "${alicloud_vpc.testsr.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled":         "true",
							"health_check_type":            "HTTP",
							"health_check_connect_port":    "0",
							"healthy_threshold":            "2",
							"unhealthy_threshold":          "2",
							"health_check_connect_timeout": "20",
							"health_check_interval":        "10",
							"health_check_domain":          "example.com",
							"health_check_url":             "/rdk",
							"health_check_http_code": []string{
								"http_2xx", "http_3xx", "http_4xx"},
							"http_check_method":         "HEAD",
							"health_check_http_version": "HTTP1.0",
						},
					},
					"scheduler":                "Tch",
					"connection_drain_timeout": "20",
					"connection_drain_enabled": "true",
					"address_ip_version":       "Ipv4",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"any_port_enabled":         "false",
						"protocol":                 "TCP",
						"server_group_type":        "Instance",
						"server_group_name":        name,
						"vpc_id":                   acctest.CHECKSET,
						"scheduler":                "Tch",
						"connection_drain_timeout": "20",
						"address_ip_version":       "Ipv4",
						"tags.%":                   "2",
						"tags.Created":             "TF",
						"tags.For":                 "Test",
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

// Case 4662  twin

func TestAccAliCloudNlbServerGroup_basic4662_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNlbServerGroupMap4662)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNlbServerGroupBasicDependence4662)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"any_port_enabled":  "false",
					"protocol":          "TCP_UDP",
					"server_group_type": "Instance",
					"server_group_name": name,
					"vpc_id":            "${alicloud_vpc.defaultEyoN1M.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled":         "true",
							"health_check_type":            "HTTP",
							"health_check_connect_port":    "0",
							"healthy_threshold":            "2",
							"unhealthy_threshold":          "2",
							"health_check_connect_timeout": "20",
							"health_check_interval":        "10",
							"health_check_domain":          "example.com",
							"health_check_url":             "/rdk",
							"health_check_http_code": []string{
								"http_2xx", "http_3xx", "http_4xx"},
							"http_check_method":         "HEAD",
							"health_check_http_version": "HTTP1.0",
						},
					},
					"scheduler":                "Wrr",
					"connection_drain_enabled": "true",
					"connection_drain_timeout": "20",
					"address_ip_version":       "DualStack",
					"resource_group_id":        "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"any_port_enabled":         "false",
						"protocol":                 "TCP_UDP",
						"server_group_type":        "Instance",
						"server_group_name":        name,
						"vpc_id":                   acctest.CHECKSET,
						"scheduler":                "Wrr",
						"connection_drain_timeout": "20",
						"address_ip_version":       "DualStack",
						"resource_group_id":        acctest.CHECKSET,
						"tags.%":                   "2",
						"tags.Created":             "TF",
						"tags.For":                 "Test",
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

// Case 5353  twin

func TestAccAliCloudNlbServerGroup_basic5353_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNlbServerGroupMap5353)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNlbServerGroupBasicDependence5353)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain_enabled": "true",
					"any_port_enabled":         "true",
					"protocol":                 "UDP",
					"server_group_type":        "Ip",
					"server_group_name":        name,
					"vpc_id":                   "${alicloud_vpc.sgtestnlb.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled":         "true",
							"health_check_type":            "UDP",
							"health_check_connect_port":    "1",
							"healthy_threshold":            "2",
							"unhealthy_threshold":          "2",
							"health_check_connect_timeout": "1",
							"health_check_interval":        "5",
							"health_check_domain":          "$SERVER_IP",
							"health_check_url":             "/rdktest",
							"health_check_http_code": []string{
								"http_2xx"},
							"http_check_method": "HEAD",
							"health_check_req":  "example",
							"health_check_exp":  "example",
						},
					},
					"connection_drain_timeout": "10",
					"address_ip_version":       "Ipv4",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_drain_enabled": "true",
						"any_port_enabled":         "true",
						"protocol":                 "UDP",
						"server_group_type":        "Ip",
						"server_group_name":        name,
						"vpc_id":                   acctest.CHECKSET,
						"connection_drain_timeout": "10",
						"address_ip_version":       "Ipv4",
						"tags.%":                   "2",
						"tags.Created":             "TF",
						"tags.For":                 "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled":         "true",
							"health_check_type":            "UDP",
							"health_check_connect_port":    "1",
							"healthy_threshold":            "2",
							"unhealthy_threshold":          "2",
							"health_check_connect_timeout": "1",
							"health_check_interval":        "5",
							"health_check_domain":          "$SERVER_IP",
							"health_check_url":             "/rdktest",
							"health_check_http_code": []string{
								"http_2xx"},
							"http_check_method": "HEAD",
							"health_check_req":  "example-change",
							"health_check_exp":  "example-change",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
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

// Case IpVersionAffinityMode

func TestAccAliCloudNlbServerGroup_basicIpVersionAffinityMode(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNlbServerGroupMapIpVersionAffinityMode)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNlbServerGroupBasicDependenceIpVersionAffinityMode)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name":        name,
					"vpc_id":                   "${alicloud_vpc.default.id}",
					"address_ip_version":       "DualStack",
					"ip_version_affinity_mode": "NonAffinity",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name":        name,
						"vpc_id":                   acctest.CHECKSET,
						"address_ip_version":       "DualStack",
						"ip_version_affinity_mode": "NonAffinity",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_version_affinity_mode": "Affinity",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ip_version_affinity_mode": "Affinity",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_version_affinity_mode": "NonAffinity",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ip_version_affinity_mode": "NonAffinity",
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

// Case IpVersionAffinityMode twin

func TestAccAliCloudNlbServerGroup_basicIpVersionAffinityMode_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNlbServerGroupMapIpVersionAffinityMode)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNlbServerGroupBasicDependenceIpVersionAffinityMode)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"any_port_enabled":  "false",
					"protocol":          "TCP_UDP",
					"server_group_type": "Instance",
					"server_group_name": name,
					"vpc_id":            "${alicloud_vpc.default.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled":         "true",
							"health_check_type":            "HTTP",
							"health_check_connect_port":    "0",
							"healthy_threshold":            "2",
							"unhealthy_threshold":          "2",
							"health_check_connect_timeout": "20",
							"health_check_interval":        "10",
							"health_check_domain":          "example.com",
							"health_check_url":             "/rdk",
							"health_check_http_code": []string{
								"http_2xx", "http_3xx", "http_4xx"},
							"http_check_method":         "HEAD",
							"health_check_http_version": "HTTP1.0",
						},
					},
					"scheduler":                "Wrr",
					"connection_drain_enabled": "true",
					"connection_drain_timeout": "20",
					"address_ip_version":       "DualStack",
					"ip_version_affinity_mode": "Affinity",
					"resource_group_id":        "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"any_port_enabled":         "false",
						"protocol":                 "TCP_UDP",
						"server_group_type":        "Instance",
						"server_group_name":        name,
						"vpc_id":                   acctest.CHECKSET,
						"scheduler":                "Wrr",
						"connection_drain_timeout": "20",
						"address_ip_version":       "DualStack",
						"ip_version_affinity_mode": "Affinity",
						"resource_group_id":        acctest.CHECKSET,
						"tags.%":                   "2",
						"tags.Created":             "TF",
						"tags.For":                 "Test",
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

var AliCloudNlbServerGroupMapIpVersionAffinityMode = map[string]string{
	"status":                     acctest.CHECKSET,
	"address_ip_version":         acctest.CHECKSET,
	"ip_version_affinity_mode":   acctest.CHECKSET,
	"scheduler":                  acctest.CHECKSET,
	"health_check.#":             acctest.CHECKSET,
	"server_group_type":          acctest.CHECKSET,
	"preserve_client_ip_enabled": acctest.CHECKSET,
	"connection_drain_enabled":   acctest.CHECKSET,
	"connection_drain_timeout":   acctest.CHECKSET,
	"any_port_enabled":           acctest.CHECKSET,
	"protocol":                   acctest.CHECKSET,
}

func AliCloudNlbServerGroupBasicDependenceIpVersionAffinityMode(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name

  enable_ipv6 = true
}

data "alicloud_resource_manager_resource_groups" "default"{
	status = "OK"
}

`, name)
}

func TestAccAliCloudNlbServerGroup_healthCheckHttpCodeOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNLBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNLBServerGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"vpc_id":            "${data.alicloud_vpcs.default.vpcs.0.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled":   "true",
							"health_check_type":      "HTTP",
							"health_check_http_code": []string{"http_2xx", "http_3xx"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check.#": "1",
						"health_check.0.health_check_http_code.#": "2",
						"health_check.0.health_check_http_code.0": "http_2xx",
						"health_check.0.health_check_http_code.1": "http_3xx",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"vpc_id":            "${data.alicloud_vpcs.default.vpcs.0.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled":   "true",
							"health_check_type":      "HTTP",
							"health_check_http_code": []string{"http_3xx", "http_2xx"},
						},
					},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"vpc_id":            "${data.alicloud_vpcs.default.vpcs.0.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled":   "true",
							"health_check_type":      "HTTP",
							"health_check_http_code": []string{"http_3xx", "http_2xx"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check.#": "1",
						"health_check.0.health_check_http_code.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"vpc_id":            "${data.alicloud_vpcs.default.vpcs.0.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled":   "true",
							"health_check_type":      "HTTP",
							"health_check_http_code": []string{"http_2xx", "http_3xx", "http_4xx"},
						},
					},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"vpc_id":            "${data.alicloud_vpcs.default.vpcs.0.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled":   "true",
							"health_check_type":      "HTTP",
							"health_check_http_code": []string{"http_2xx", "http_3xx", "http_4xx"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check.#": "1",
						"health_check.0.health_check_http_code.#": "3",
						"health_check.0.health_check_http_code.0": "http_2xx",
						"health_check.0.health_check_http_code.1": "http_3xx",
						"health_check.0.health_check_http_code.2": "http_4xx",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudNlbServerGroup_healthCheckHttpCodeOrderCreation(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNLBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNLBServerGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"vpc_id":            "${data.alicloud_vpcs.default.vpcs.0.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled":   "true",
							"health_check_type":      "HTTP",
							"health_check_http_code": []string{"http_3xx", "http_2xx"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check.#": "1",
						"health_check.0.health_check_http_code.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled":   "true",
							"health_check_type":      "HTTP",
							"health_check_http_code": []string{"http_3xx", "http_2xx"},
						},
					},
				}),
				PlanOnly: true,
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check.#": "1",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudNlbServerGroup_servers(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNlbServerGroupServersMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNlbServerGroupServersBasicDependence)

	// initialServers keeps an unset weight on every entry so the schema
	// default of 100 is covered, and a distinct description and port on
	// separate entries so both members exercise the set hash.
	initialServers := []map[string]interface{}{
		{
			"server_id":   "172.16.0.1",
			"server_type": "Ip",
			"server_ip":   "172.16.0.1",
			"port":        "80",
			"description": "tf-testacc-nlb-sg-desc-a",
		},
		{
			"server_id":   "172.16.0.2",
			"server_type": "Ip",
			"server_ip":   "172.16.0.2",
			"port":        "80",
			"description": "tf-testacc-nlb-sg-desc-c",
		},
		{
			"server_id":   "172.16.0.3",
			"server_type": "Ip",
			"server_ip":   "172.16.0.3",
			"port":        "8080",
			"description": "tf-testacc-nlb-sg-desc-d",
		},
	}
	// updatedServers re-declares the set after the argument has been left
	// undeclared by the REMOVEKEY step: removing 172.16.0.4 and re-adding
	// 172.16.0.3 cover that a re-declared set takes ownership again, while the
	// 172.16.0.1 and 172.16.0.2 entries keep the weight and description the
	// earlier in-place update applied, so taking ownership back does not
	// rebuild unchanged backends.
	updatedServers := []map[string]interface{}{
		{
			"server_id":   "172.16.0.1",
			"server_type": "Ip",
			"server_ip":   "172.16.0.1",
			"port":        "80",
			"description": "tf-testacc-nlb-sg-desc-b",
		},
		{
			"server_id":   "172.16.0.2",
			"server_type": "Ip",
			"server_ip":   "172.16.0.2",
			"port":        "80",
			"description": "tf-testacc-nlb-sg-desc-c",
			"weight":      "50",
		},
		{
			"server_id":   "172.16.0.3",
			"server_type": "Ip",
			"server_ip":   "172.16.0.3",
			"port":        "8080",
			"description": "tf-testacc-nlb-sg-desc-d",
		},
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"server_group_type": "Ip",
					"vpc_id":            "${alicloud_vpc.sgservers.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
					"servers": initialServers,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "3",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "servers.*", map[string]string{
						"server_id":   "172.16.0.1",
						"server_ip":   "172.16.0.1",
						"port":        "80",
						"weight":      "100",
						"description": "tf-testacc-nlb-sg-desc-a",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "servers.*", map[string]string{
						"server_id": "172.16.0.2",
						"server_ip": "172.16.0.2",
						"port":      "80",
						"weight":    "100",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "servers.*", map[string]string{
						"server_id": "172.16.0.3",
						"server_ip": "172.16.0.3",
						"port":      "8080",
						"weight":    "100",
					}),
				),
			},
			{
				// Plan-time validation (formal review F-01): a zero port is
				// only valid on a server group with any_port_enabled, and
				// this group leaves it unset, so the plan is rejected
				// without any API call.
				Config: testAccConfig(map[string]interface{}{
					"servers": []map[string]interface{}{
						{
							"server_id":   "172.16.0.1",
							"server_type": "Ip",
							"server_ip":   "172.16.0.1",
							"port":        "0",
						},
					},
				}),
				ExpectError: regexp.MustCompile(`port must be 1 to 65535 unless any_port_enabled is true`),
			},
			{
				// Plan-time validation (formal review F-02): an all-port
				// forwarding group must not carry a backend port, the API
				// rejects the combination with
				// IllegalParam.RSPortConflictWithServerGroup.
				Config: testAccConfig(map[string]interface{}{
					"any_port_enabled": "true",
					"servers": []map[string]interface{}{
						{
							"server_id":   "172.16.0.1",
							"server_type": "Ip",
							"server_ip":   "172.16.0.1",
							"port":        "80",
						},
					},
				}),
				ExpectError: regexp.MustCompile(`port must be 0 or omitted when any_port_enabled is true`),
			},
			{
				// Plan-time validation (formal review F-02): an Ip-type
				// entry requires server_ip. The any_port_enabled key is
				// removed again because testAccConfig merges its map across
				// steps: leaving it set would keep the group an all-port
				// group in every later config and make their nonzero ports
				// fail the plan before the checks those steps exercise.
				Config: testAccConfig(map[string]interface{}{
					"any_port_enabled": acctest.REMOVEKEY,
					"servers": []map[string]interface{}{
						{
							"server_id":   "172.16.0.1",
							"server_type": "Ip",
							"port":        "80",
						},
					},
				}),
				ExpectError: regexp.MustCompile(`server_ip is required when server_type is Ip`),
			},
			{
				// Plan-time validation (formal review F-02): every entry
				// requires server_type.
				Config: testAccConfig(map[string]interface{}{
					"servers": []map[string]interface{}{
						{
							"server_id": "172.16.0.1",
							"server_ip": "172.16.0.1",
							"port":      "80",
						},
					},
				}),
				ExpectError: regexp.MustCompile(`server_type is required for each servers entry`),
			},
			{
				// Plan-time validation (formal review F-02): a non-empty
				// description is bounded to the API's 2-256 characters.
				Config: testAccConfig(map[string]interface{}{
					"servers": []map[string]interface{}{
						{
							"server_id":   "172.16.0.1",
							"server_type": "Ip",
							"server_ip":   "172.16.0.1",
							"port":        "80",
							"description": "x",
						},
					},
				}),
				ExpectError: regexp.MustCompile(`description must be 2 to 256 characters`),
			},
			{
				// Plan-time validation (review P1-01): the merged config
				// keeps server_group_type "Ip" from the first step, and an
				// Ip-type group only accepts Ip backends. The mismatch is
				// rejected before any API call instead of failing at
				// AddServersToServerGroup with 400 Mismatch.ServerType,
				// after the old backends are already removed.
				Config: testAccConfig(map[string]interface{}{
					"servers": []map[string]interface{}{
						{
							"server_id":   "i-17216001",
							"server_type": "Ecs",
							"port":        "80",
						},
					},
				}),
				ExpectError: regexp.MustCompile(`server_type must be "Ip" when server_group_type is "Ip", got "Ecs"`),
			},
			{
				// Plan-time validation (review P1-02): the set hash covers
				// weight and description while the API identity does not,
				// so declaring the same backend twice with a different
				// weight is rejected before the batched add fails with 400
				// DuplicatedParam.Server.
				Config: testAccConfig(map[string]interface{}{
					"servers": []map[string]interface{}{
						{
							"server_id":   "172.16.0.1",
							"server_type": "Ip",
							"server_ip":   "172.16.0.1",
							"port":        "80",
						},
						{
							"server_id":   "172.16.0.1",
							"server_type": "Ip",
							"server_ip":   "172.16.0.1",
							"port":        "80",
							"weight":      "50",
						},
					},
				}),
				ExpectError: regexp.MustCompile(`servers\.2: duplicate backend server`),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The updated set is written inline instead of referencing the
				// updatedServers variable: the coverage checker's standard
				// template parser only reads attributes from literal Config
				// maps, so this step is what registers every servers entry
				// field for both attribute and modification coverage.
				Config: testAccConfig(map[string]interface{}{
					"servers": []map[string]interface{}{
						{
							"server_id":   "172.16.0.1",
							"server_type": "Ip",
							"server_ip":   "172.16.0.1",
							"port":        "80",
							"description": "tf-testacc-nlb-sg-desc-b",
						},
						{
							"server_id":   "172.16.0.2",
							"server_type": "Ip",
							"server_ip":   "172.16.0.2",
							"port":        "80",
							"description": "tf-testacc-nlb-sg-desc-c",
							"weight":      "50",
						},
						{
							"server_id":   "172.16.0.4",
							"server_type": "Ip",
							"server_ip":   "172.16.0.4",
							"port":        "80",
							"description": "tf-testacc-nlb-sg-desc-e",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "3",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "servers.*", map[string]string{
						"server_id":   "172.16.0.1",
						"server_ip":   "172.16.0.1",
						"port":        "80",
						"weight":      "100",
						"description": "tf-testacc-nlb-sg-desc-b",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "servers.*", map[string]string{
						"server_id":   "172.16.0.2",
						"server_ip":   "172.16.0.2",
						"port":        "80",
						"description": "tf-testacc-nlb-sg-desc-c",
						"weight":      "50",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "servers.*", map[string]string{
						"server_id":   "172.16.0.4",
						"server_ip":   "172.16.0.4",
						"port":        "80",
						"description": "tf-testacc-nlb-sg-desc-e",
						"weight":      "100",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Leaving the servers blocks out keeps the backend servers
				// that already exist on the group: servers is
				// Optional+Computed, so a configuration without the blocks
				// produces no diff and the plan is empty. A nested-block set
				// cannot declare an empty collection, so removing the last
				// block is covered by this same keep behavior.
				Config: testAccConfig(map[string]interface{}{
					"servers": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "3",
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
					"servers": updatedServers,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "3",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "servers.*", map[string]string{
						"server_id":   "172.16.0.1",
						"server_ip":   "172.16.0.1",
						"port":        "80",
						"description": "tf-testacc-nlb-sg-desc-b",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "servers.*", map[string]string{
						"server_id":   "172.16.0.2",
						"server_ip":   "172.16.0.2",
						"port":        "80",
						"description": "tf-testacc-nlb-sg-desc-c",
						"weight":      "50",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "servers.*", map[string]string{
						"server_id":   "172.16.0.3",
						"server_ip":   "172.16.0.3",
						"port":        "8080",
						"description": "tf-testacc-nlb-sg-desc-d",
						"weight":      "100",
					}),
				),
			},
			{
				// Formal review F-08: the API identity of a backend is the
				// ServerId/ServerType/ServerIp/Port tuple, and the service
				// accepts the same ServerId with a different ServerIp as a
				// second backend. server_ip now takes part in the set hash
				// for Ip entries, so both declared backends survive the plan
				// and the apply, instead of the second one being silently
				// merged away.
				Config: testAccConfig(map[string]interface{}{
					"servers": []map[string]interface{}{
						{
							"server_id":   "172.16.0.1",
							"server_type": "Ip",
							"server_ip":   "172.16.0.1",
							"port":        "80",
							"description": "tf-testacc-nlb-sg-desc-b",
						},
						{
							"server_id":   "172.16.0.1",
							"server_type": "Ip",
							"server_ip":   "172.16.0.9",
							"port":        "80",
							"description": "tf-testacc-nlb-sg-desc-f",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "2",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "servers.*", map[string]string{
						"server_id":   "172.16.0.1",
						"server_ip":   "172.16.0.1",
						"port":        "80",
						"description": "tf-testacc-nlb-sg-desc-b",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "servers.*", map[string]string{
						"server_id":   "172.16.0.1",
						"server_ip":   "172.16.0.9",
						"port":        "80",
						"description": "tf-testacc-nlb-sg-desc-f",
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

func TestAccAliCloudNlbServerGroup_serversBatch(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNlbServerGroupServersBatchMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNlbServerGroupServersBasicDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// 205 servers exceed the 200-server per-call limit of
				// AddServersToServerGroup, so the create is chunked into
				// 200 + 5 calls.
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"server_group_type": "Ip",
					"vpc_id":            "${alicloud_vpc.sgservers.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
					"servers": nlbServerGroupAccIpServers(205),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "205",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "servers.*", map[string]string{
						"server_id": "172.16.0.1",
						"server_ip": "172.16.0.1",
						"port":      "80",
						"weight":    "100",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "servers.*", map[string]string{
						"server_id": "172.16.0.205",
						"server_ip": "172.16.0.205",
						"port":      "80",
						"weight":    "100",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// 300 is an exact multiple of the MaxResults page size the
				// read uses, so ListServerGroupServers terminates on an
				// empty page instead of looping (bug 55967769).
				Config: testAccConfig(map[string]interface{}{
					"servers": nlbServerGroupAccIpServers(300),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "300",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "servers.*", map[string]string{
						"server_id": "172.16.1.50",
						"server_ip": "172.16.1.50",
						"port":      "80",
						"weight":    "100",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Scaling back to 200 removes 100 servers and leaves a
				// result count that is again an exact multiple of the page
				// size.
				Config: testAccConfig(map[string]interface{}{
					"servers": nlbServerGroupAccIpServers(200),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "200",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "servers.*", map[string]string{
						"server_id": "172.16.0.200",
						"server_ip": "172.16.0.200",
						"port":      "80",
						"weight":    "100",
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

// nlbServerGroupAccIpServers builds count Ip-type server entries inside the
// 172.16.0.0/12 VPC the servers tests create, which keeps the batch cases
// free of any ECS dependency. Every entry sets description so the post-apply
// state and the import state agree on the key: with the attribute unset the
// apply state drops description (planned as null) while a fresh import keeps
// the empty string the read flattens, which fails ImportStateVerify.
func nlbServerGroupAccIpServers(count int) []map[string]interface{} {
	servers := make([]map[string]interface{}, 0, count)
	for i := 0; i < count; i++ {
		ip := fmt.Sprintf("172.16.%d.%d", i/250, i%250+1)
		servers = append(servers, map[string]interface{}{
			"server_id":   ip,
			"server_type": "Ip",
			"server_ip":   ip,
			"port":        "80",
			"weight":      "100",
			"description": fmt.Sprintf("srv-%d", i),
		})
	}
	return servers
}

func AliCloudNlbServerGroupServersBasicDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "sgservers" {
  description = "nlb tf servers test"
  cidr_block  = "172.16.0.0/12"
  vpc_name    = var.name
}
`, name)
}

var AliCloudNlbServerGroupServersMap = map[string]string{
	"server_group_type": "Ip",
	"status":            acctest.CHECKSET,
	"servers.#":         "3",
}

var AliCloudNlbServerGroupServersBatchMap = map[string]string{
	"server_group_type": "Ip",
	"status":            acctest.CHECKSET,
	"servers.#":         "205",
}

// TestAccAliCloudNlbServerGroup_serversEcs covers the Ecs server type on an
// Instance-type server group, complementing the Ip-type coverage of the other
// servers cases (PD acceptance AC1 requires both Instance/Ecs and Ip).
func TestAccAliCloudNlbServerGroup_serversEcs(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNlbServerGroupServersEcsMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNlbServerGroupServersEcsDependence)

	ecsServer := []map[string]interface{}{
		{
			"server_id":   "${alicloud_instance.default.id}",
			"server_type": "Ecs",
			"server_ip":   "${alicloud_instance.default.private_ip}",
			"port":        "80",
			"description": "tf-testacc-nlb-sg-ecs",
		},
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// The group starts without any server so the later add step
				// also covers attaching servers to an existing group.
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"server_group_type": "Instance",
					"vpc_id":            "${alicloud_vpc.default.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "0",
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
					"servers": ecsServer,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "1",
					}),
					// server_id and server_ip are only known after the
					// dependency instance is applied, so the element is
					// matched by regular expressions instead of the
					// literal-value check (the #CHECKSET sentinel is only
					// understood by testAccCheck, not by the SDK helpers).
					resource.TestMatchTypeSetElemNestedAttrs(resourceId, "servers.*", map[string]*regexp.Regexp{
						"server_type": regexp.MustCompile(`^Ecs$`),
						"server_id":   regexp.MustCompile(`^i-`),
						"server_ip":   regexp.MustCompile(`^172\.`),
						"port":        regexp.MustCompile(`^80$`),
						"weight":      regexp.MustCompile(`^100$`),
						"description": regexp.MustCompile(`^tf-testacc-nlb-sg-ecs$`),
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The weight change keeps server_ip out of the configuration
				// while the state carries the value Read filled from the API,
				// so the entry pairs through the server_id/server_type/port
				// members and reaches the in-place update instead of the
				// remove+add rebuild (formal review F-01).
				Config: testAccConfig(map[string]interface{}{
					"servers": []map[string]interface{}{
						{
							"server_id":   "${alicloud_instance.default.id}",
							"server_type": "Ecs",
							"port":        "80",
							"weight":      "50",
							"description": "tf-testacc-nlb-sg-ecs",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "1",
					}),
					resource.TestMatchTypeSetElemNestedAttrs(resourceId, "servers.*", map[string]*regexp.Regexp{
						"server_type": regexp.MustCompile(`^Ecs$`),
						"server_id":   regexp.MustCompile(`^i-`),
						"server_ip":   regexp.MustCompile(`^172\.`),
						"port":        regexp.MustCompile(`^80$`),
						"weight":      regexp.MustCompile(`^50$`),
						"description": regexp.MustCompile(`^tf-testacc-nlb-sg-ecs$`),
					}),
				),
			},
			{
				// Plan-time validation (review P1-01): the merged config
				// keeps server_group_type "Instance" from the first
				// step, and an Instance-type group only accepts
				// Ecs/Eni/Eci backends, so the Ip entry fails the
				// plan before any API call.
				Config: testAccConfig(map[string]interface{}{
					"servers": []map[string]interface{}{
						{
							"server_id":   "172.30.0.10",
							"server_type": "Ip",
							"server_ip":   "172.30.0.10",
							"port":        "80",
						},
					},
				}),
				ExpectError: regexp.MustCompile(`server_type must be one of "Ecs", "Eni", "Eci" when server_group_type is "Instance", got "Ip"`),
			},
			{
				// Plan-time validation (review P1-02): two entries that
				// declare the same backend with a different weight are
				// rejected; the duplicate identity is also what the
				// apply-time re-validation guards before the batched
				// add call.
				Config: testAccConfig(map[string]interface{}{
					"servers": []map[string]interface{}{
						{
							"server_id":   "${alicloud_instance.default.id}",
							"server_type": "Ecs",
							"port":        "80",
						},
						{
							"server_id":   "${alicloud_instance.default.id}",
							"server_type": "Ecs",
							"port":        "80",
							"weight":      "50",
						},
					},
				}),
				ExpectError: regexp.MustCompile(`servers\.2: duplicate backend server`),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func AliCloudNlbServerGroupServersEcsDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_efficiency"
  available_resource_creation = "VSwitch"
}

data "alicloud_instance_types" "default" {
  availability_zone    = data.alicloud_zones.default.zones[0].id
  instance_type_family = "ecs.sn1ne"
}

data "alicloud_images" "default" {
  name_regex    = "^ubuntu_[0-9]+_[0-9]+_x64*"
  most_recent   = true
  owners        = "system"
  instance_type = data.alicloud_instance_types.default.instance_types[0].id
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.30.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.30.1.0/24"
  zone_id      = data.alicloud_zones.default.zones[0].id
  vswitch_name = var.name
}

resource "alicloud_security_group" "default" {
  name   = var.name
  vpc_id = alicloud_vpc.default.id
}

resource "alicloud_instance" "default" {
  image_id                   = data.alicloud_images.default.images[0].id
  instance_type              = data.alicloud_instance_types.default.instance_types[0].id
  instance_name              = var.name
  security_groups            = [alicloud_security_group.default.id]
  internet_charge_type       = "PayByTraffic"
  internet_max_bandwidth_out = "10"
  availability_zone          = data.alicloud_zones.default.zones[0].id
  instance_charge_type       = "PostPaid"
  system_disk_category       = "cloud_efficiency"
  vswitch_id                 = alicloud_vswitch.default.id
}
`, name)
}

var AliCloudNlbServerGroupServersEcsMap = map[string]string{
	"server_group_type": "Instance",
	"status":            acctest.CHECKSET,
	"servers.#":         "1",
}

func TestAccAliCloudNlbServerGroup_healthCheckEnabledDefault(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNLBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNLBServerGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"vpc_id":            "${data.alicloud_vpcs.default.vpcs.0.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_type": "TCP",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check.#":                      "1",
						"health_check.0.health_check_enabled": "true",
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
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled": "false",
							"health_check_type":    "TCP",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check.0.health_check_enabled": "false",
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
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled": "true",
							"health_check_type":    "TCP",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check.0.health_check_enabled": "true",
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

func TestAccAliCloudNlbServerGroup_healthCheckEnabledExplicitFalse(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNLBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNLBServerGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"vpc_id":            "${data.alicloud_vpcs.default.vpcs.0.id}",
					"health_check": []map[string]interface{}{
						{
							"health_check_enabled": "false",
							"health_check_type":    "TCP",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check.#":                      "1",
						"health_check.0.health_check_enabled": "false",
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
