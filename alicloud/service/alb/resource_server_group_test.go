package alb_test

// collection-order: bypass health_check_config.health_check_codes -- pre-existing TypeList attribute; pure directory migration relocates the file into alicloud/service/alb without changing schema, CRUD or list-order handling — stock attribute not added or changed by this PR

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/alb"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudALBServerGroup_basic0(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"service_name":      name,
					"server_group_name": name,
					"vpc_id":            "${alicloud_vpc.default.id}",
					"sticky_session_config": []map[string]interface{}{
						{
							"sticky_session_enabled": "true",
						},
					},
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled": "true",
						},
					},
					"slow_start_config": []map[string]interface{}{
						{
							"slow_start_enabled":  "true",
							"slow_start_duration": "30",
						},
					},
					"cross_zone_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"service_name":            name,
						"server_group_name":       name,
						"vpc_id":                  acctest.CHECKSET,
						"sticky_session_config.#": "1",
						"health_check_config.#":   "1",
						"cross_zone_enabled":      "true",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"health_check_template_id"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"service_name":       "name-upd",
					"cross_zone_enabled": "false",
					"slow_start_config": []map[string]interface{}{
						{
							"slow_start_enabled":  "true",
							"slow_start_duration": "40",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"service_name":       "name-upd",
						"cross_zone_enabled": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"health_check_template_id"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"service_name": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"service_name": "name-upd",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"health_check_template_id"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"service_name": "",
				}),
				ExpectError: regexp.MustCompile(`service_name.*not be an empty string`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"service_name": acctest.REMOVEKEY,
					"slow_start_config": []map[string]interface{}{
						{
							"slow_start_enabled": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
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
					"connection_drain_config": []map[string]interface{}{
						{
							"connection_drain_enabled": "true",
							"connection_drain_timeout": "300",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain_config": []map[string]interface{}{
						{
							"connection_drain_enabled": "false",
							"connection_drain_timeout": "0",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"upstream_keepalive_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"upstream_keepalive_enabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"upstream_keepalive_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"upstream_keepalive_enabled": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scheduler": "Wlc",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scheduler": "Wlc",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scheduler": "Uch",
					"uch_config": []map[string]interface{}{
						{
							"type":  "QueryString",
							"value": "abc",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scheduler": "Uch",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_template_id": "${alicloud_alb_health_check_template.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_template_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cross_zone_enabled": "true",
					"resource_group_id":  "${data.alicloud_resource_manager_resource_groups.default.groups.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id":  acctest.CHECKSET,
						"cross_zone_enabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sticky_session_config": []map[string]interface{}{
						{
							"sticky_session_enabled": "true",
							"sticky_session_type":    "Server",
							"cookie":                 name,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sticky_session_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sticky_session_config": []map[string]interface{}{
						{
							"sticky_session_enabled": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sticky_session_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled":      "true",
							"health_check_connect_port": "46325",
							"health_check_host":         "tf-testAcc.com",
							"health_check_http_version": "HTTP1.1",
							"health_check_interval":     "2",
							"health_check_method":       "HEAD",
							"health_check_path":         "/tf-testAcc",
							"health_check_protocol":     "HTTP",
							"health_check_timeout":      "5",
							"healthy_threshold":         "3",
							"unhealthy_threshold":       "3",
							"health_check_codes":        []string{"http_2xx", "http_3xx", "http_4xx"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"servers": []map[string]interface{}{
						{
							"server_id":         "${alicloud_instance.default.id}",
							"server_type":       "Ecs",
							"server_ip":         "${alicloud_instance.default.private_ip}",
							"port":              "80",
							"remote_ip_enabled": "false",
							"weight":            "20",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"servers": []map[string]interface{}{
						{
							"server_id":         "${alicloud_instance.default.id}",
							"server_type":       "Ecs",
							"server_ip":         "${alicloud_instance.default.private_ip}",
							"port":              "80",
							"remote_ip_enabled": "false",
							"weight":            "10",
							"description":       name,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "1",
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
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"health_check_template_id"},
			},
		},
	})
}

func TestAccAliCloudALBServerGroup_basic0_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"server_group_type": "Instance",
					"protocol":          "HTTP",
					"vpc_id":            "${alicloud_vpc.default.id}",
					"scheduler":         "Wlc",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.1.id}",
					"sticky_session_config": []map[string]interface{}{
						{
							"sticky_session_enabled": "true",
							"sticky_session_type":    "Server",
							"cookie":                 name,
						},
					},
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled":      "true",
							"health_check_connect_port": "46325",
							"health_check_host":         "tf-testAcc.com",
							"health_check_http_version": "HTTP1.1",
							"health_check_interval":     "2",
							"health_check_method":       "HEAD",
							"health_check_path":         "/tf-testAcc",
							"health_check_protocol":     "HTTP",
							"health_check_timeout":      "5",
							"healthy_threshold":         "3",
							"unhealthy_threshold":       "3",
							"health_check_codes":        []string{"http_2xx", "http_3xx", "http_4xx"},
						},
					},
					"servers": []map[string]interface{}{
						{
							"server_id":         "${alicloud_instance.default.id}",
							"server_type":       "Ecs",
							"server_ip":         "${alicloud_instance.default.private_ip}",
							"port":              "80",
							"remote_ip_enabled": "false",
							"weight":            "10",
							"description":       name,
						},
					},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "ServerGroup",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name":       name,
						"server_group_type":       "Instance",
						"protocol":                "HTTP",
						"vpc_id":                  acctest.CHECKSET,
						"scheduler":               "Wlc",
						"resource_group_id":       acctest.CHECKSET,
						"sticky_session_config.#": "1",
						"health_check_config.#":   "1",
						"servers.#":               "1",
						"tags.%":                  "2",
						"tags.Created":            "TF",
						"tags.For":                "ServerGroup",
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

func TestAccAliCloudALBServerGroup_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"server_group_type": "Ip",
					"vpc_id":            "${alicloud_vpc.default.id}",
					"sticky_session_config": []map[string]interface{}{
						{
							"sticky_session_enabled": "false",
						},
					},
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name":       name,
						"server_group_type":       "Ip",
						"vpc_id":                  acctest.CHECKSET,
						"sticky_session_config.#": "1",
						"health_check_config.#":   "1",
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
					"scheduler": "Wlc",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scheduler": "Wlc",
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
					"sticky_session_config": []map[string]interface{}{
						{
							"sticky_session_enabled": "true",
							"sticky_session_type":    "Insert",
							"cookie_timeout":         "1000",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sticky_session_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sticky_session_config": []map[string]interface{}{
						{
							"sticky_session_enabled": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sticky_session_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled":      "true",
							"health_check_connect_port": "46325",
							"health_check_host":         "tf-testAcc.com",
							"health_check_http_version": "HTTP1.1",
							"health_check_interval":     "2",
							"health_check_method":       "HEAD",
							"health_check_path":         "/tf-testAcc",
							"health_check_protocol":     "HTTP",
							"health_check_timeout":      "5",
							"healthy_threshold":         "3",
							"unhealthy_threshold":       "3",
							"health_check_codes":        []string{"http_2xx", "http_3xx", "http_4xx"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"servers": []map[string]interface{}{
						{
							"server_id":         "${cidrhost(alicloud_vpc.default.cidr_block, 2)}",
							"server_type":       "Ip",
							"server_ip":         "${cidrhost(alicloud_vpc.default.cidr_block, 2)}",
							"port":              "80",
							"remote_ip_enabled": "false",
							"weight":            "10",
							"description":       name,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "1",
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
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudALBServerGroup_basic1_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"server_group_type": "Ip",
					"protocol":          "HTTP",
					"vpc_id":            "${alicloud_vpc.default.id}",
					"scheduler":         "Wlc",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.1.id}",
					"sticky_session_config": []map[string]interface{}{
						{
							"sticky_session_enabled": "true",
							"sticky_session_type":    "Insert",
							"cookie_timeout":         "1000",
						},
					},
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled":      "true",
							"health_check_connect_port": "46325",
							"health_check_host":         "tf-testAcc.com",
							"health_check_http_version": "HTTP1.1",
							"health_check_interval":     "2",
							"health_check_method":       "HEAD",
							"health_check_path":         "/tf-testAcc",
							"health_check_protocol":     "HTTP",
							"health_check_timeout":      "5",
							"healthy_threshold":         "3",
							"unhealthy_threshold":       "3",
							"health_check_codes":        []string{"http_2xx", "http_3xx", "http_4xx"},
						},
					},
					"servers": []map[string]interface{}{
						{
							"server_id":         "${cidrhost(alicloud_vpc.default.cidr_block, 2)}",
							"server_type":       "Ip",
							"server_ip":         "${cidrhost(alicloud_vpc.default.cidr_block, 2)}",
							"port":              "80",
							"remote_ip_enabled": "false",
							"weight":            "10",
							"description":       name,
						},
					},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "ServerGroup",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name":       name,
						"server_group_type":       "Ip",
						"protocol":                "HTTP",
						"vpc_id":                  acctest.CHECKSET,
						"scheduler":               "Wlc",
						"resource_group_id":       acctest.CHECKSET,
						"sticky_session_config.#": "1",
						"health_check_config.#":   "1",
						"servers.#":               "1",
						"tags.%":                  "2",
						"tags.Created":            "TF",
						"tags.For":                "ServerGroup",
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

func TestAccAliCloudALBServerGroup_basic2(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"server_group_type": "Fc",
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name":     name,
						"server_group_type":     "Fc",
						"health_check_config.#": "1",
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
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled":      "true",
							"health_check_connect_port": "80",
							"health_check_host":         "${data.alicloud_account.default.id}." + "cn-shanghai.fc.aliyuncs.com",
							"health_check_http_version": "HTTP1.1",
							"health_check_interval":     "2",
							"health_check_method":       "HEAD",
							"health_check_path":         "/",
							"health_check_timeout":      "5",
							"healthy_threshold":         "3",
							"unhealthy_threshold":       "3",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_config.#": "1",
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
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudALBServerGroup_basic2_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"server_group_type": "Fc",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.1.id}",
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled":      "true",
							"health_check_connect_port": "80",
							"health_check_host":         "${data.alicloud_account.default.id}." + "cn-shanghai.fc.aliyuncs.com",
							"health_check_http_version": "HTTP1.1",
							"health_check_interval":     "2",
							"health_check_method":       "HEAD",
							"health_check_path":         "/",
							"health_check_timeout":      "5",
							"healthy_threshold":         "3",
							"unhealthy_threshold":       "3",
						},
					},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "ServerGroup",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name":     name,
						"server_group_type":     "Fc",
						"resource_group_id":     acctest.CHECKSET,
						"health_check_config.#": "1",
						"tags.%":                "2",
						"tags.Created":          "TF",
						"tags.For":              "ServerGroup",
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

var AliCloudALBServerGroupMap0 = map[string]string{
	"server_group_type": acctest.CHECKSET,
	"scheduler":         acctest.CHECKSET,
	"resource_group_id": acctest.CHECKSET,
	"status":            acctest.CHECKSET,
}

func AliCloudALBServerGroupBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_account" "default" {
	}

	data "alicloud_resource_manager_resource_groups" "default" {
	}

	data "alicloud_instance_types" "default" {
		image_id       = data.alicloud_images.default.images.0.id
		cpu_core_count = 2
		memory_size    = 8
	}

	data "alicloud_zones" "default" {
		available_resource_creation = "Instance"
		available_instance_type     = data.alicloud_instance_types.default.instance_types.0.id
		available_disk_category     = "cloud_efficiency"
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
		cidr_block   = "192.168.0.0/24"
		zone_id      = data.alicloud_zones.default.zones.0.id
	}

	resource "alicloud_security_group" "default" {
  		name   = var.name
		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_instance" "default" {
  		image_id                   = data.alicloud_images.default.images.0.id
		instance_type              = data.alicloud_instance_types.default.instance_types.0.id
  		instance_name              = var.name
  		security_groups            = alicloud_security_group.default.*.id
  		internet_charge_type       = "PayByTraffic"
  		internet_max_bandwidth_out = "10"
		availability_zone          = data.alicloud_zones.default.zones.0.id
  		instance_charge_type       = "PostPaid"
  		system_disk_category       = "cloud_efficiency"
		vswitch_id                 = alicloud_vswitch.default.id
	}

	resource "alicloud_alb_health_check_template" "default" {
	  health_check_template_name = var.name
	}
`, name)
}

func TestAccAliCloudALBServerGroup_basic3(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupBasicDependence3)
	var servers []map[string]interface{}
	var changedServers []map[string]interface{}
	for i := 0; i < 22; i++ {
		serverId := fmt.Sprintf("${alicloud_instance.default.%d.id}", i)
		serverIp := fmt.Sprintf("${alicloud_instance.default.%d.private_ip}", i)
		serverDescription := fmt.Sprintf("name%d", i)
		servers = append(servers, map[string]interface{}{
			"server_id":         serverId,
			"server_type":       "Ecs",
			"server_ip":         serverIp,
			"port":              "80",
			"remote_ip_enabled": "false",
			"weight":            "10",
			"description":       serverDescription,
		})
	}
	for i := 2; i < 25; i++ {
		serverId := fmt.Sprintf("${alicloud_instance.default.%d.id}", i)
		serverIp := fmt.Sprintf("${alicloud_instance.default.%d.private_ip}", i)
		serverDescription := fmt.Sprintf("name%d", i)
		changedServers = append(changedServers, map[string]interface{}{
			"server_id":         serverId,
			"server_type":       "Ecs",
			"server_ip":         serverIp,
			"port":              "80",
			"remote_ip_enabled": "false",
			"weight":            "10",
			"description":       serverDescription,
		})
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"server_group_type": "Instance",
					"vpc_id":            "${alicloud_vpc.default.id}",
					"sticky_session_config": []map[string]interface{}{
						{
							"sticky_session_enabled": "false",
						},
					},
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
					"ipv6_enabled": "true",
					"servers":      servers,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name":       name,
						"server_group_type":       "Instance",
						"vpc_id":                  acctest.CHECKSET,
						"sticky_session_config.#": "1",
						"health_check_config.#":   "1",
						"servers.#":               "22",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"servers": changedServers,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "23",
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

func AliCloudALBServerGroupBasicDependence3(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_account" "default" {
	}

	data "alicloud_resource_manager_resource_groups" "default" {
	}

	data "alicloud_instance_types" "default" {
		image_id       = data.alicloud_images.default.images.0.id
		cpu_core_count = 2
		memory_size    = 8
	}

	data "alicloud_zones" "default" {
		available_resource_creation = "Instance"
		available_instance_type     = data.alicloud_instance_types.default.instance_types.0.id
		available_disk_category     = "cloud_efficiency"
	}

	data "alicloud_images" "default" {
  		name_regex  = "^ubuntu_[0-9]+_[0-9]+_x64*"
  		most_recent = true
  		owners      = "system"
	}
	
	resource "alicloud_vpc" "default" {
	  vpc_name = "${var.name}"
	  cidr_block = "172.16.0.0/12"
      enable_ipv6 = true
	}
	
	resource "alicloud_vswitch" "default" {
	  vpc_id = "${alicloud_vpc.default.id}"
	  cidr_block = "172.16.0.0/21"
	  zone_id = data.alicloud_zones.default.zones.0.id
	  vswitch_name = "${var.name}"
	}

	resource "alicloud_security_group" "default" {
  		name   = var.name
		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_instance" "default" {
        count = 25
  		image_id                   = data.alicloud_images.default.images.0.id
		instance_type              = data.alicloud_instance_types.default.instance_types.0.id
  		instance_name              = var.name
  		security_groups            = alicloud_security_group.default.*.id
  		internet_charge_type       = "PayByTraffic"
  		internet_max_bandwidth_out = "10"
		availability_zone          = data.alicloud_zones.default.zones.0.id
  		instance_charge_type       = "PostPaid"
  		system_disk_category       = "cloud_efficiency"
		vswitch_id                 = alicloud_vswitch.default.id
	}

	resource "alicloud_alb_health_check_template" "default" {
	  health_check_template_name = var.name
	}
`, name)
}

func TestAccAliCloudALBServerGroup_basic4(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupBasicDependence4)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"server_group_type": "Fc",
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
					"servers": []map[string]interface{}{
						{
							"server_id":   "acs:fc:${data.alicloud_regions.default.regions.0.id}:${data.alicloud_account.default.id}:functions/${alicloud_fcv3_function.default.function_name}",
							"server_type": "Fc",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name":     name,
						"server_group_type":     "Fc",
						"servers.#":             "1",
						"health_check_config.#": "1",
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

func AliCloudALBServerGroupBasicDependence4(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_account" "default" {
	}

	data "alicloud_regions" "default" {
  		current = true
	}

	resource "alicloud_fcv3_function" "default" {
  		memory_size = "512"
  		cpu         = 0.5
  		handler     = "index.Handler"
  		code {
    		zip_file = "UEsDBBQACAAIAAAAAAAAAAAAAAAAAAAAAAAIAAAAaW5kZXgucHmEkEFKxEAQRfd9ig9ZTCJOooIwDMwNXLqXnnQlaalUhU5lRj2KZ/FOXkESGR114bJ/P/7jV4b1xRq1hijtFpM1682cuNgPmgysbRulPT0fRxXnMtwrSPyeCdYRokSLnuMLJTTkbUqEvDMbxm1VdcRD6Tk+T1LW2ldB66knsYdA5iNX17ebm6tN2VnPhcswMPmREPuBacb+CiapLarAj9gT6/H97dVlCNScY3mtYvRkxdZlwDKDEnanPWVLdrdkeXEGlFEazVdfPVHaVeHc3N15CUwppwOJXeK7HshAB8NuOU7J6sP4SRXuH/EvbUfMiqMmDqv5M5FNSfAj/wgAAP//UEsHCPl//NYAAQAArwEAAFBLAQIUABQACAAIAAAAAAD5f/zWAAEAAK8BAAAIAAAAAAAAAAAAAAAAAAAAAABpbmRleC5weVBLBQYAAAAAAQABADYAAAA2AQAAAAA="
  		}
  		function_name = var.name
  		runtime       = "python3.9"
  		disk_size     = "512"
  		log_config {
    		log_begin_rule = "None"
  		}
	}
`, name)
}

func AliCloudALBServerGroupBasicDependenceSticky(name string) string {
	return fmt.Sprintf(`
	variable "name" {
		default = "%s"
	}

	resource "alicloud_vpc" "default" {
		vpc_name   = var.name
		cidr_block = "192.168.0.0/16"
	}
`, name)
}

// Omit the optional sticky_session_config block for the default Instance type: ALB still
// requires StickySessionEnabled, so the Provider has to send the disabled default.
func TestAccAliCloudALBServerGroup_stickySessionOmittedInstance(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupBasicDependenceSticky)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"vpc_id":            "${alicloud_vpc.default.id}",
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name":       name,
						"server_group_type":       "Instance",
						"vpc_id":                  acctest.CHECKSET,
						"sticky_session_config.#": "1",
						"sticky_session_config.0.sticky_session_enabled": "false",
						"health_check_config.#":                          "1",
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
					"sticky_session_config": []map[string]interface{}{
						{
							"sticky_session_enabled": "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sticky_session_config.#":                        "1",
						"sticky_session_config.0.sticky_session_enabled": "true",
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
					"sticky_session_config": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sticky_session_config.#":                        "1",
						"sticky_session_config.0.sticky_session_enabled": "true",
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

// Same omission scenario for the Ip server group type.
func TestAccAliCloudALBServerGroup_stickySessionOmittedIp(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupBasicDependenceSticky)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"server_group_type": "Ip",
					"vpc_id":            "${alicloud_vpc.default.id}",
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name":       name,
						"server_group_type":       "Ip",
						"vpc_id":                  acctest.CHECKSET,
						"sticky_session_config.#": "1",
						"sticky_session_config.0.sticky_session_enabled": "false",
						"health_check_config.#":                          "1",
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

// The Server cookie type still needs an explicit cookie; the defaulting fix must not
// swallow the server-side rejection.
func TestAccAliCloudALBServerGroup_stickySessionServerWithoutCookie(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupBasicDependenceSticky)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"vpc_id":            "${alicloud_vpc.default.id}",
					"sticky_session_config": []map[string]interface{}{
						{
							"sticky_session_enabled": "true",
							"sticky_session_type":    "Server",
						},
					},
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
				}),
				ExpectError: regexp.MustCompile("MissingParam.Cookie"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sticky_session_config": []map[string]interface{}{
						{
							"sticky_session_enabled": "true",
							"sticky_session_type":    "Server",
							"cookie":                 name,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sticky_session_config.#":                        "1",
						"sticky_session_config.0.sticky_session_enabled": "true",
						"sticky_session_config.0.sticky_session_type":    "Server",
						"sticky_session_config.0.cookie":                 name,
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

func TestAccAliCloudALBServerGroup_ipv6AffinityCreate(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupBasicDependenceIpv6)
	var resourceUID string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"server_group_type": "Instance",
					"vpc_id":            "${alicloud_vpc.default.id}",
					"sticky_session_config": []map[string]interface{}{
						{
							"sticky_session_enabled": "false",
						},
					},
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
					"ipv6_enabled":             "true",
					"ip_version_affinity_mode": "Affinity",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name":        name,
						"server_group_type":        "Instance",
						"ipv6_enabled":             "true",
						"ip_version_affinity_mode": "Affinity",
					}),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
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

func TestAccAliCloudALBServerGroup_ipv6AffinityCreateRejected(t *testing.T) {
	resourceId := "alicloud_alb_server_group.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupBasicDependenceNameOnly)
	rejected := regexp.MustCompile(`Mismatch\.IpVersionAffinityModeAndIpv6Enabled`)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
					"ip_version_affinity_mode": "NonAffinity",
				}),
				ExpectError: rejected,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_version_affinity_mode": "Affinity",
				}),
				ExpectError: rejected,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled":             "false",
					"ip_version_affinity_mode": "NonAffinity",
				}),
				ExpectError: rejected,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_version_affinity_mode": "Affinity",
				}),
				ExpectError: rejected,
			},
		},
	})
}

func TestAccAliCloudALBServerGroup_ipv6AffinityReplaceGuard(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupBasicDependenceIpv6)
	rejected := regexp.MustCompile(`Mismatch\.IpVersionAffinityModeAndIpv6Enabled`)
	var resourceUID, replacedUID, enabledUID string
	replacementVpc := `
resource "alicloud_vpc" "replacement" {
  vpc_name    = "${var.name}-replacement"
  cidr_block  = "192.169.0.0/16"
  enable_ipv6 = true
}
`
	retainedAffinity := func(uid *string) resource.TestCheckFunc {
		return resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(resourceId, "ipv6_enabled", "false"),
			resource.TestCheckResourceAttr(resourceId, "ip_version_affinity_mode", "Affinity"),
			testAccAliCloudALBServerGroupCheckResourceID(resourceId, uid),
		)
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"server_group_type": "Instance",
					"protocol":          "HTTP",
					"vpc_id":            "${alicloud_vpc.default.id}",
					"sticky_session_config": []map[string]interface{}{
						{
							"sticky_session_enabled": "false",
						},
					},
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
					"ipv6_enabled":             "true",
					"ip_version_affinity_mode": "Affinity",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "protocol", "HTTP"),
					resource.TestCheckResourceAttr(resourceId, "ipv6_enabled", "true"),
					resource.TestCheckResourceAttr(resourceId, "ip_version_affinity_mode", "Affinity"),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled": "false",
				}),
				Check: retainedAffinity(&resourceUID),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name + "-guard",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "server_group_name", name+"-guard"),
					retainedAffinity(&resourceUID),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"protocol":                 "HTTPS",
					"ip_version_affinity_mode": "Affinity",
				}),
				ExpectError: rejected,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"protocol":                 "HTTP",
					"ipv6_enabled":             "false",
					"ip_version_affinity_mode": "Affinity",
				}),
				Check: retainedAffinity(&resourceUID),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"protocol":                 "HTTPS",
					"ipv6_enabled":             acctest.REMOVEKEY,
					"ip_version_affinity_mode": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "protocol", "HTTPS"),
					resource.TestCheckResourceAttr(resourceId, "ipv6_enabled", "false"),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &replacedUID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"protocol":                 "HTTP",
					"ipv6_enabled":             "true",
					"ip_version_affinity_mode": "Affinity",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "protocol", "HTTP"),
					resource.TestCheckResourceAttr(resourceId, "ipv6_enabled", "true"),
					resource.TestCheckResourceAttr(resourceId, "ip_version_affinity_mode", "Affinity"),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &enabledUID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled": "false",
				}),
				Check: retainedAffinity(&enabledUID),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_type":        "Ip",
					"ip_version_affinity_mode": "Affinity",
				}),
				ExpectError: rejected,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_type":        "Instance",
					"vpc_id":                   "${alicloud_vpc.default.id}",
					"ipv6_enabled":             "false",
					"ip_version_affinity_mode": "Affinity",
				}),
				Check: retainedAffinity(&enabledUID),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":                   "${alicloud_vpc.replacement.id}",
					"ip_version_affinity_mode": "Affinity",
				}) + replacementVpc,
				ExpectError: rejected,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":                   "${alicloud_vpc.default.id}",
					"ip_version_affinity_mode": "Affinity",
				}),
				Check: retainedAffinity(&enabledUID),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudALBServerGroup_ipv6DisabledReplace(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupBasicDependenceIpv4Only)
	var resourceUID, replacedUID string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"server_group_type": "Instance",
					"protocol":          "HTTP",
					"vpc_id":            "${alicloud_vpc.default.id}",
					"sticky_session_config": []map[string]interface{}{
						{
							"sticky_session_enabled": "false",
						},
					},
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
					"ipv6_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "protocol", "HTTP"),
					resource.TestCheckResourceAttr(resourceId, "ipv6_enabled", "false"),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"protocol": "HTTPS",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "protocol", "HTTPS"),
					resource.TestCheckResourceAttr(resourceId, "ipv6_enabled", "false"),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &replacedUID),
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

func TestAccAliCloudALBServerGroup_ipv6AndAffinityMode(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupBasicDependenceIpv6)
	var resourceUID string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"server_group_type": "Instance",
					"vpc_id":            "${alicloud_vpc.default.id}",
					"sticky_session_config": []map[string]interface{}{
						{
							"sticky_session_enabled": "false",
						},
					},
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
					"ipv6_enabled":             "true",
					"ip_version_affinity_mode": "NonAffinity",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name":        name,
						"server_group_type":        "Instance",
						"ipv6_enabled":             "true",
						"ip_version_affinity_mode": "NonAffinity",
					}),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_version_affinity_mode": "Affinity",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv6_enabled":             "true",
						"ip_version_affinity_mode": "Affinity",
					}),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Disabling IPv6 while explicitly retaining the configured affinity value must be allowed.
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv6_enabled":             "false",
						"ip_version_affinity_mode": "Affinity",
					}),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_version_affinity_mode": "NonAffinity",
				}),
				ExpectError: regexp.MustCompile("Mismatch.IpVersionAffinityModeAndIpv6Enabled"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_version_affinity_mode": "Affinity",
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv6_enabled":             "true",
						"ip_version_affinity_mode": "Affinity",
					}),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Optional+Computed: removing the attribute from configuration must keep the current value.
				Config: testAccConfig(map[string]interface{}{
					"ip_version_affinity_mode": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name":        name,
						"ipv6_enabled":             "true",
						"ip_version_affinity_mode": "Affinity",
					}),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name + "-update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name":        name + "-update",
						"ipv6_enabled":             "true",
						"ip_version_affinity_mode": "Affinity",
					}),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled":             "${alicloud_vswitch.affinity_unknown.ipv6_cidr_block != \"\"}",
					"ip_version_affinity_mode": "NonAffinity",
				}) + `
data "alicloud_zones" "affinity_unknown" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vswitch" "affinity_unknown" {
  vswitch_name         = "${var.name}-unknown"
  vpc_id               = alicloud_vpc.default.id
  cidr_block           = "192.168.0.0/24"
  zone_id              = data.alicloud_zones.affinity_unknown.zones.0.id
  ipv6_cidr_block_mask = "1"
}
`,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled":             "true",
					"ip_version_affinity_mode": "NonAffinity",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name":        name + "-update",
						"ipv6_enabled":             "true",
						"ip_version_affinity_mode": "NonAffinity",
					}),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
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

func TestAccAliCloudALBServerGroup_ipv6EnabledUpdate(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupBasicDependenceIpv6)
	var resourceUID string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"server_group_type": "Instance",
					"vpc_id":            "${alicloud_vpc.default.id}",
					"sticky_session_config": []map[string]interface{}{
						{
							"sticky_session_enabled": "false",
						},
					},
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
					"ipv6_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name,
						"ipv6_enabled":      "false",
					}),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name,
						"ipv6_enabled":      "true",
					}),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name,
						"ipv6_enabled":      "false",
					}),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name,
						"ipv6_enabled":      "true",
					}),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Optional+Computed: removing the attribute from configuration retains the current value.
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name,
						"ipv6_enabled":      "true",
					}),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name + "-update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name + "-update",
						"ipv6_enabled":      "true",
						"servers.#":         "0",
					}),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name + "-update",
						"ipv6_enabled":      "false",
						"servers.#":         "0",
					}),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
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

func TestAccAliCloudALBServerGroup_ipv6EnabledVpcNotSupportIpv6(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupBasicDependenceIpv4Only)
	var resourceUID string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"server_group_type": "Instance",
					"vpc_id":            "${alicloud_vpc.default.id}",
					"sticky_session_config": []map[string]interface{}{
						{
							"sticky_session_enabled": "false",
						},
					},
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
					"ipv6_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name,
						"ipv6_enabled":      "false",
					}),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled": "true",
				}),
				ExpectError: regexp.MustCompile(`OperationDenied\.VpcNotSupportIpv6`),
			},
			{
				// The rejected update must keep the existing object and its IPv4 state.
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name,
						"ipv6_enabled":      "false",
					}),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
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

func TestAccAliCloudALBServerGroup_ipv6ServerExistsOnDisable(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupBasicDependenceIpv6VSwitch)
	var resourceUID string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"server_group_type": "Ip",
					"vpc_id":            "${alicloud_vpc.default.id}",
					"sticky_session_config": []map[string]interface{}{
						{
							"sticky_session_enabled": "false",
						},
					},
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
					"ipv6_enabled": "true",
					"servers": []map[string]interface{}{
						{
							"server_id":         "${cidrhost(alicloud_vswitch.default.ipv6_cidr_block, 128)}",
							"server_ip":         "${cidrhost(alicloud_vswitch.default.ipv6_cidr_block, 128)}",
							"server_type":       "Ip",
							"port":              "80",
							"remote_ip_enabled": "false",
							"weight":            "10",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name,
						"server_group_type": "Ip",
						"ipv6_enabled":      "true",
						"servers.#":         "1",
					}),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled": "false",
				}),
				ExpectError: regexp.MustCompile(`OperationDenied\.Ipv6ServerExists`),
			},
			{
				// The rejected downgrade must keep the existing object, dual-stack mode and IPv6 backend.
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name,
						"server_group_type": "Ip",
						"ipv6_enabled":      "true",
						"servers.#":         "1",
					}),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// A rejected IPv6 downgrade combined with a server change that keeps the IPv6 backend must not mutate remote servers first.
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled": "false",
					"servers": []map[string]interface{}{
						{
							"server_id":         "${cidrhost(alicloud_vswitch.default.ipv6_cidr_block, 128)}",
							"server_ip":         "${cidrhost(alicloud_vswitch.default.ipv6_cidr_block, 128)}",
							"server_type":       "Ip",
							"port":              "80",
							"remote_ip_enabled": "false",
							"weight":            "20",
						},
					},
				}),
				ExpectError: regexp.MustCompile(`OperationDenied\.Ipv6ServerExists`),
			},
			{
				// The rejected apply must leave the remote server weight unchanged.
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled": "true",
					"servers": []map[string]interface{}{
						{
							"server_id":         "${cidrhost(alicloud_vswitch.default.ipv6_cidr_block, 128)}",
							"server_ip":         "${cidrhost(alicloud_vswitch.default.ipv6_cidr_block, 128)}",
							"server_type":       "Ip",
							"port":              "80",
							"remote_ip_enabled": "false",
							"weight":            "10",
						},
					},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				// The same rejection must hold when server_ip is omitted from config and computed from the API.
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled": "false",
					"servers": []map[string]interface{}{
						{
							"server_id":         "${cidrhost(alicloud_vswitch.default.ipv6_cidr_block, 128)}",
							"server_type":       "Ip",
							"port":              "80",
							"remote_ip_enabled": "false",
							"weight":            "20",
						},
					},
				}),
				ExpectError: regexp.MustCompile(`OperationDenied\.Ipv6ServerExists`),
			},
			{
				// The rejected apply must leave the remote server weight unchanged when server_ip is computed.
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled": "true",
					"servers": []map[string]interface{}{
						{
							"server_id":         "${cidrhost(alicloud_vswitch.default.ipv6_cidr_block, 128)}",
							"server_ip":         "${cidrhost(alicloud_vswitch.default.ipv6_cidr_block, 128)}",
							"server_type":       "Ip",
							"port":              "80",
							"remote_ip_enabled": "false",
							"weight":            "10",
						},
					},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				// Disabling IPv6 together with removing the IPv6 backend in one apply must converge.
				Config: testAccConfig(map[string]interface{}{
					"ipv6_enabled": "false",
					"servers":      acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name": name,
						"server_group_type": "Ip",
						"ipv6_enabled":      "false",
						"servers.#":         "0",
					}),
					testAccAliCloudALBServerGroupCheckResourceID(resourceId, &resourceUID),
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

func testAccAliCloudALBServerGroupCheckResourceID(resourceId string, expected *string) resource.TestCheckFunc {
	return resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
		if value == "" {
			return fmt.Errorf("resource %s has an empty id", resourceId)
		}
		if *expected == "" {
			*expected = value
			return nil
		}
		if value != *expected {
			return fmt.Errorf("resource %s id changed from %s to %s", resourceId, *expected, value)
		}
		return nil
	})
}

func AliCloudALBServerGroupBasicDependenceNameOnly(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}
`, name)
}

func AliCloudALBServerGroupBasicDependenceIpv6(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_vpc" "default" {
  vpc_name    = var.name
  cidr_block  = "192.168.0.0/16"
  enable_ipv6 = true
}
`, name)
}

func AliCloudALBServerGroupBasicDependenceIpv4Only(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}
`, name)
}

func AliCloudALBServerGroupBasicDependenceIpv6VSwitch(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name    = var.name
  cidr_block  = "192.168.0.0/16"
  enable_ipv6 = true
}

resource "alicloud_vswitch" "default" {
  vswitch_name         = var.name
  vpc_id               = alicloud_vpc.default.id
  cidr_block           = "192.168.0.0/24"
  zone_id              = data.alicloud_zones.default.zones.0.id
  ipv6_cidr_block_mask = "1"
}
`, name)
}

func TestAccAliCloudALBServerGroup_serversBatching(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_server_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBServerGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbServerGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbservergroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBServerGroupBasicDependence0)
	// AddServersToServerGroup and RemoveServersFromServerGroup accept at most
	// 200 servers per call. Binding 201 servers exceeds the limit, so the
	// provider must split the change into batches of 200 and 1.
	var servers []map[string]interface{}
	var changedServers []map[string]interface{}
	for i := 2; i < 203; i++ {
		serverIp := fmt.Sprintf("${cidrhost(alicloud_vpc.default.cidr_block, %d)}", i)
		servers = append(servers, map[string]interface{}{
			"server_id":         serverIp,
			"server_type":       "Ip",
			"server_ip":         serverIp,
			"port":              "80",
			"remote_ip_enabled": "false",
			"weight":            "10",
		})
		changedServers = append(changedServers, map[string]interface{}{
			"server_id":         serverIp,
			"server_type":       "Ip",
			"server_ip":         serverIp,
			"port":              "80",
			"remote_ip_enabled": "false",
			"weight":            "20",
			// The weight and description change together, so the update goes
			// through UpdateServerGroupServersAttribute in place instead of a
			// remove/add round trip that detaches every backend.
			"description": "changed",
		})
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_name": name,
					"server_group_type": "Ip",
					"vpc_id":            "${alicloud_vpc.default.id}",
					"sticky_session_config": []map[string]interface{}{
						{
							"sticky_session_enabled": "false",
						},
					},
					"health_check_config": []map[string]interface{}{
						{
							"health_check_enabled": "false",
						},
					},
					"servers": servers,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_name":       name,
						"server_group_type":       "Ip",
						"vpc_id":                  acctest.CHECKSET,
						"health_check_config.#":   "1",
						"sticky_session_config.#": "1",
						"servers.#":               "201",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"servers": changedServers,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"servers.#": "201",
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
