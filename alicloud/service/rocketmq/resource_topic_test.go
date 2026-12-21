package rocketmq_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/rocketmq"
	vpcservice "github.com/aliyun/terraform-provider-alicloud/alicloud/service/vpc"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	testingterraform "github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Test Rocketmq Topic. >>> Resource test cases, automatically generated.
// Case 4729
func TestAccAliCloudRocketmqTopic_basic4729(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_rocketmq_topic.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRocketmqTopicMap4729)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rocketmq.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeTopic")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srocketmqtopic%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRocketmqTopicBasicDependence4729)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":  "${alicloud_rocketmq_instance.default.id}",
					"topic_name":   name,
					"message_type": "TRANSACTION",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id":  acctest.CHECKSET,
						"topic_name":   name,
						"message_type": "TRANSACTION",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"remark": "1111",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"remark": "1111",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"max_send_tps": "1500",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_send_tps": "1500",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"remark": "222",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"remark": "222",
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

var AliCloudRocketmqTopicMap4729 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"region_id":   acctest.CHECKSET,
}

func AliCloudRocketmqTopicBasicDependence4729(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "createVPC" {
  description = "example"
  cidr_block  = "172.16.0.0/12"
  vpc_name    = var.name
}

resource "alicloud_vswitch" "createVSwitch" {
  description  = "example"
  vpc_id       = alicloud_vpc.createVPC.id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_rocketmq_instance" "default" {
  product_info {
    msg_process_spec       = "rmq.u2.10xlarge"
    send_receive_ratio     = "0.3"
    message_retention_time = "70"
  }
  service_code      = "rmq"
  payment_type      = "PayAsYouGo"
  instance_name     = var.name
  sub_series_code   = "cluster_ha"
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
  remark            = "example"
  ip_whitelists     = ["192.168.0.0/16", "10.10.0.0/16", "172.168.0.0/16", "0.0.0.0/0"]
  software {
    maintain_time = "02:00-06:00"
  }
  tags = {
    Created = "TF"
    For     = "example"
  }
  series_code = "ultimate"
  network_info {
    vpc_info {
      vpc_id = alicloud_vpc.createVPC.id
      vswitches {
        vswitch_id = alicloud_vswitch.createVSwitch.id
      }
    }
    internet_info {
      internet_spec      = "enable"
      flow_out_type      = "payByBandwidth"
      flow_out_bandwidth = "30"
    }
  }
}
`, name)
}

// Case 4728
func TestAccAliCloudRocketmqTopic_basic4728(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_rocketmq_topic.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRocketmqTopicMap4728)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rocketmq.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeTopic")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srocketmqtopic%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRocketmqTopicBasicDependence4728)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":  "${alicloud_rocketmq_instance.default.id}",
					"topic_name":   name,
					"message_type": "DELAY",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id":  acctest.CHECKSET,
						"topic_name":   name,
						"message_type": "DELAY",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"remark": "1111",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"remark": "1111",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"max_send_tps": "1500",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_send_tps": "1500",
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

var AliCloudRocketmqTopicMap4728 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"region_id":   acctest.CHECKSET,
}

func AliCloudRocketmqTopicBasicDependence4728(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "createVPC" {
  description = "example"
  cidr_block  = "172.16.0.0/12"
  vpc_name    = var.name
}

resource "alicloud_vswitch" "createVSwitch" {
  description  = "example"
  vpc_id       = alicloud_vpc.createVPC.id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_rocketmq_instance" "default" {
  product_info {
    msg_process_spec       = "rmq.u2.10xlarge"
    send_receive_ratio     = "0.3"
    message_retention_time = "70"
  }
  service_code      = "rmq"
  payment_type      = "PayAsYouGo"
  instance_name     = var.name
  sub_series_code   = "cluster_ha"
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
  remark            = "example"
  ip_whitelists     = ["192.168.0.0/16", "10.10.0.0/16", "172.168.0.0/16", "0.0.0.0/0"]
  software {
    maintain_time = "02:00-06:00"
  }
  tags = {
    Created = "TF"
    For     = "example"
  }
  series_code = "ultimate"
  network_info {
    vpc_info {
      vpc_id = alicloud_vpc.createVPC.id
      vswitches {
        vswitch_id = alicloud_vswitch.createVSwitch.id
      }
    }
    internet_info {
      internet_spec      = "enable"
      flow_out_type      = "payByBandwidth"
      flow_out_bandwidth = "30"
    }
  }
}
`, name)
}

// Case 4727
func TestAccAliCloudRocketmqTopic_basic4727(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_rocketmq_topic.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRocketmqTopicMap4727)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rocketmq.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeTopic")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srocketmqtopic%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRocketmqTopicBasicDependence4727)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":  "${alicloud_rocketmq_instance.default.id}",
					"topic_name":   name,
					"message_type": "FIFO",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id":  acctest.CHECKSET,
						"topic_name":   name,
						"message_type": "FIFO",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"remark": "1111",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"remark": "1111",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"max_send_tps": "1500",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_send_tps": "1500",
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

var AliCloudRocketmqTopicMap4727 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"region_id":   acctest.CHECKSET,
}

func AliCloudRocketmqTopicBasicDependence4727(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "createVPC" {
  description = "example"
  cidr_block  = "172.16.0.0/12"
  vpc_name    = var.name
}

resource "alicloud_vswitch" "createVSwitch" {
  description  = "example"
  vpc_id       = alicloud_vpc.createVPC.id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_rocketmq_instance" "default" {
  product_info {
    msg_process_spec       = "rmq.u2.10xlarge"
    send_receive_ratio     = "0.3"
    message_retention_time = "70"
  }
  service_code      = "rmq"
  payment_type      = "PayAsYouGo"
  instance_name     = var.name
  sub_series_code   = "cluster_ha"
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
  remark            = "example"
  ip_whitelists     = ["192.168.0.0/16", "10.10.0.0/16", "172.168.0.0/16", "0.0.0.0/0"]
  software {
    maintain_time = "02:00-06:00"
  }
  tags = {
    Created = "TF"
    For     = "example"
  }
  series_code = "ultimate"
  network_info {
    vpc_info {
      vpc_id = alicloud_vpc.createVPC.id
      vswitches {
        vswitch_id = alicloud_vswitch.createVSwitch.id
      }
    }
    internet_info {
      internet_spec      = "enable"
      flow_out_type      = "payByBandwidth"
      flow_out_bandwidth = "30"
    }
  }
}
`, name)
}

// Case 4416
func TestAccAliCloudRocketmqTopic_basic4416(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_rocketmq_topic.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRocketmqTopicMap4416)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rocketmq.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeTopic")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srocketmqtopic%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRocketmqTopicBasicDependence4416)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":  "${alicloud_rocketmq_instance.default.id}",
					"topic_name":   name,
					"message_type": "NORMAL",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id":  acctest.CHECKSET,
						"topic_name":   name,
						"message_type": "NORMAL",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"remark": "1111",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"remark": "1111",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"remark": "2222",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"remark": "2222",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"max_send_tps": "1500",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_send_tps": "1500",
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

var AliCloudRocketmqTopicMap4416 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"region_id":   acctest.CHECKSET,
}

func AliCloudRocketmqTopicBasicDependence4416(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "createVPC" {
  description = "example"
  cidr_block  = "172.16.0.0/12"
  vpc_name    = var.name
}

resource "alicloud_vswitch" "createVSwitch" {
  description  = "example"
  vpc_id       = alicloud_vpc.createVPC.id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_rocketmq_instance" "default" {
  product_info {
    msg_process_spec       = "rmq.u2.10xlarge"
    send_receive_ratio     = "0.3"
    message_retention_time = "70"
  }
  service_code      = "rmq"
  payment_type      = "PayAsYouGo"
  instance_name     = var.name
  sub_series_code   = "cluster_ha"
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
  remark            = "example"
  ip_whitelists     = ["192.168.0.0/16", "10.10.0.0/16", "172.168.0.0/16", "0.0.0.0/0"]
  software {
    maintain_time = "02:00-06:00"
  }
  tags = {
    Created = "TF"
    For     = "example"
  }
  series_code = "ultimate"
  network_info {
    vpc_info {
      vpc_id = alicloud_vpc.createVPC.id
      vswitches {
        vswitch_id = alicloud_vswitch.createVSwitch.id
      }
    }
    internet_info {
      internet_spec      = "enable"
      flow_out_type      = "payByBandwidth"
      flow_out_bandwidth = "30"
    }
  }
}
`, name)
}

// Case 4729  twin
func TestAccAliCloudRocketmqTopic_basic4729_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_rocketmq_topic.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRocketmqTopicMap4729)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rocketmq.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeTopic")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srocketmqtopic%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRocketmqTopicBasicDependence4729)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":  "${alicloud_rocketmq_instance.default.id}",
					"message_type": "TRANSACTION",
					"topic_name":   name,
					"remark":       "1111",
					"max_send_tps": "1500",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id":  acctest.CHECKSET,
						"message_type": "TRANSACTION",
						"topic_name":   name,
						"remark":       "1111",
						"max_send_tps": "1500",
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

// Case 4728  twin
func TestAccAliCloudRocketmqTopic_basic4728_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_rocketmq_topic.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRocketmqTopicMap4728)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rocketmq.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeTopic")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srocketmqtopic%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRocketmqTopicBasicDependence4728)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":  "${alicloud_rocketmq_instance.default.id}",
					"message_type": "DELAY",
					"topic_name":   name,
					"remark":       "1111",
					"max_send_tps": "1500",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id":  acctest.CHECKSET,
						"message_type": "DELAY",
						"topic_name":   name,
						"remark":       "1111",
						"max_send_tps": "1500",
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

// Case 4727  twin
func TestAccAliCloudRocketmqTopic_basic4727_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_rocketmq_topic.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRocketmqTopicMap4727)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rocketmq.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeTopic")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srocketmqtopic%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRocketmqTopicBasicDependence4727)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":  "${alicloud_rocketmq_instance.default.id}",
					"message_type": "FIFO",
					"topic_name":   name,
					"remark":       "1111",
					"max_send_tps": "1500",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id":  acctest.CHECKSET,
						"message_type": "FIFO",
						"topic_name":   name,
						"remark":       "1111",
						"max_send_tps": "1500",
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

// Case 4416  twin
func TestAccAliCloudRocketmqTopic_basic4416_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_rocketmq_topic.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRocketmqTopicMap4416)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rocketmq.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeTopic")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srocketmqtopic%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRocketmqTopicBasicDependence4416)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":  "${alicloud_rocketmq_instance.default.id}",
					"message_type": "NORMAL",
					"topic_name":   name,
					"remark":       "2222",
					"max_send_tps": "1500",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id":  acctest.CHECKSET,
						"message_type": "NORMAL",
						"topic_name":   name,
						"remark":       "2222",
						"max_send_tps": "1500",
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

// Test Rocketmq Topic. <<< Resource test cases, automatically generated.

// Case supported fixture: representative lifecycle on a supported instance config
// (reuses the verified-passing Instance_basic4101 instance configuration, without
// the deprecated software.maintain_time / ip_whitelists fields that cause non-refresh
// plan drift). Validates Topic Create/Read/Update/Import/Delete.
func TestAccAliCloudRocketmqTopic_basicSupported(t *testing.T) {
	var v map[string]interface{}
	var created []testAccRocketmqTopicResource
	resourceId := "alicloud_rocketmq_topic.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRocketmqTopicMapSupported)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rocketmq.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeTopic")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srocketmqtopic%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRocketmqTopicBasicDependenceSupported)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.DomesticSite)
			acctest.PreCheckWithRegions(t, true, config.RocketMQSupportRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			rac.CheckResourceDestroy(),
			testAccCheckRocketmqTopicResourcesReleased(&created),
		),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":  "${alicloud_rocketmq_instance.default.id}",
					"topic_name":   name,
					"message_type": "NORMAL",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id":  acctest.CHECKSET,
						"topic_name":   name,
						"message_type": "NORMAL",
					}),
					testAccCaptureRocketmqTopicResources(&created),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"remark": "1111",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"remark": "1111",
					}),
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
					"lite_topic_expiration": "30",
				}),
				ExpectError: regexp.MustCompile(`lite_topic_expiration requires message_type = "LITE"`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lite_topic_expiration": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"message_type":          "NORMAL",
						"lite_topic_expiration": acctest.NOSET,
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

var AliCloudRocketmqTopicMapSupported = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"region_id":   acctest.CHECKSET,
}

func AliCloudRocketmqTopicBasicDependenceSupported(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "createVPC" {
  description = "1111"
  cidr_block  = "172.16.0.0/12"
  vpc_name    = var.name
}

resource "alicloud_vswitch" "createVSwitch" {
  description  = "1111"
  vpc_id       = alicloud_vpc.createVPC.id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_rocketmq_instance" "default" {
  service_code    = "rmq"
  series_code     = "professional"
  sub_series_code = "cluster_ha"
  payment_type    = "PayAsYouGo"
  instance_name   = var.name

  product_info {
    auto_scaling           = "false"
    msg_process_spec       = "rmq.p2.4xlarge"
    send_receive_ratio     = "0.3"
    message_retention_time = "70"
  }

  network_info {
    vpc_info {
      vpc_id     = alicloud_vpc.createVPC.id
      vswitch_id = alicloud_vswitch.createVSwitch.id
    }

    internet_info {
      internet_spec      = "enable"
      flow_out_type      = "payByBandwidth"
      flow_out_bandwidth = "30"
    }
  }
}
`, name)
}

// Case lite topic expiration: covers defaults, updates, removal, permanent retention and import.
func TestAccAliCloudRocketmqTopic_basicLiteTopicExpiration(t *testing.T) {
	var v map[string]interface{}
	var created []testAccRocketmqTopicResource
	resourceId := "alicloud_rocketmq_topic.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudRocketmqTopicMapLiteTopicExpiration)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rocketmq.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeTopic")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srocketmqtopic%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudRocketmqTopicBasicDependenceSupported)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.DomesticSite)
			acctest.PreCheckWithRegions(t, true, config.RocketMQSupportRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			rac.CheckResourceDestroy(),
			testAccCheckRocketmqTopicResourcesReleased(&created),
		),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":  "${alicloud_rocketmq_instance.default.id}",
					"topic_name":   name,
					"message_type": "LITE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id":           acctest.CHECKSET,
						"topic_name":            name,
						"message_type":          "LITE",
						"lite_topic_expiration": "-1",
					}),
					testAccCaptureRocketmqTopicResources(&created),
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
					"lite_topic_expiration": "30",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lite_topic_expiration": "30",
					}),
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
					"lite_topic_expiration": "60",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lite_topic_expiration": "60",
					}),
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
					"lite_topic_expiration": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lite_topic_expiration": "60",
					}),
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
					"lite_topic_expiration": "-1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lite_topic_expiration": "-1",
					}),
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
					"lite_topic_expiration": "20",
				}),
				ExpectError: regexp.MustCompile(`expected lite_topic_expiration to be in the range \(30 - 720\), got 20`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lite_topic_expiration": "0",
				}),
				ExpectError: regexp.MustCompile(`(?s)expected lite_topic_expiration to be one of \[-1\], got 0.*expected lite_topic_expiration to be in the range \(30 - 720\), got 0`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lite_topic_expiration": "-1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lite_topic_expiration": "-1",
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

var AliCloudRocketmqTopicMapLiteTopicExpiration = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"region_id":   acctest.CHECKSET,
}

type testAccRocketmqTopicResource struct {
	resourceType string
	id           string
}

func testAccCaptureRocketmqTopicResources(target *[]testAccRocketmqTopicResource) resource.TestCheckFunc {
	return func(s *testingterraform.State) error {
		var captured []testAccRocketmqTopicResource
		for _, address := range []string{
			"alicloud_rocketmq_topic.default",
			"alicloud_rocketmq_instance.default",
			"alicloud_vpc.createVPC",
			"alicloud_vswitch.createVSwitch",
		} {
			rs, ok := s.RootModule().Resources[address]
			if !ok {
				return fmt.Errorf("not found: %s", address)
			}
			if rs.Primary.ID == "" {
				return fmt.Errorf("no ID is set: %s", address)
			}
			captured = append(captured, testAccRocketmqTopicResource{resourceType: rs.Type, id: rs.Primary.ID})
		}
		*target = captured
		return nil
	}
}

func testAccCheckRocketmqTopicResourcesReleased(created *[]testAccRocketmqTopicResource) resource.TestCheckFunc {
	return func(s *testingterraform.State) error {
		if len(*created) == 0 {
			return fmt.Errorf("no created resources were captured")
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		rocketmqService := rocketmq.NewService(client)
		vpcService := vpcservice.NewVpcService(client)
		for _, createdResource := range *created {
			var err error
			switch createdResource.resourceType {
			case "alicloud_rocketmq_topic":
				_, err = rocketmqService.DescribeTopic(createdResource.id)
			case "alicloud_rocketmq_instance":
				_, err = rocketmqService.DescribeInstance(createdResource.id)
			case "alicloud_vpc":
				_, err = vpcService.DescribeVpc(createdResource.id)
			case "alicloud_vswitch":
				_, err = vpcService.DescribeVswitch(createdResource.id)
			default:
				return fmt.Errorf("unsupported resource type: %s", createdResource.resourceType)
			}
			if err == nil {
				return fmt.Errorf("%s %s still exists", createdResource.resourceType, createdResource.id)
			}
			if !errs.NotFoundError(err) {
				return fmt.Errorf("checking release of %s %s: %w", createdResource.resourceType, createdResource.id, err)
			}
		}
		return nil
	}
}

func TestUnitAliCloudRocketmqTopicLiteExpirationCreateWire(t *testing.T) {
	r := rocketmq.ResourceTopic()
	for _, tc := range []struct {
		name       string
		expiration *int
	}{
		{name: "omitted"},
		{name: "permanent", expiration: func() *int { v := -1; return &v }()},
		{name: "thirty_minutes", expiration: func() *int { v := 30; return &v }()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture, client := newRocketmqTraceOnFixture(t)
			config := map[string]interface{}{
				"instance_id":  "rmq-fixture-instance",
				"topic_name":   "topic-fixture",
				"message_type": "LITE",
			}
			if tc.expiration != nil {
				config["lite_topic_expiration"] = *tc.expiration
			}
			diff, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(config), nil)
			if err != nil {
				t.Fatal(err)
			}
			if diff == nil || diff.Empty() {
				t.Fatal("expected a CreateTopic diff")
			}
			if _, diags := r.Apply(context.Background(), nil, diff, client); !diags.HasError() {
				t.Fatal("expected the fixture read failure after capturing CreateTopic")
			}
			requests := fixture.captured(http.MethodPost, "/instances/rmq-fixture-instance/topics/topic-fixture")
			if len(requests) != 1 {
				t.Fatalf("CreateTopic requests = %d, want 1", len(requests))
			}
			var body map[string]interface{}
			if err := json.Unmarshal(requests[0].body, &body); err != nil {
				t.Fatal(err)
			}
			value, present := body["liteTopicExpiration"]
			if tc.expiration == nil && present {
				t.Fatalf("omitted lite_topic_expiration was serialized as %v", value)
			}
			if tc.expiration != nil && value != float64(*tc.expiration) {
				t.Fatalf("liteTopicExpiration = %v, want %d", value, *tc.expiration)
			}
		})
	}
}

func TestUnitAliCloudRocketmqTopicLiteExpirationUpdateWire(t *testing.T) {
	r := rocketmq.ResourceTopic()
	for _, tc := range []struct {
		name          string
		expiration    *int
		remark        string
		wantUpdate    bool
		wantBodyValue interface{}
	}{
		{name: "removed_argument_retains_remote_value", remark: "before"},
		{name: "unrelated_update_omits_expiration", remark: "after", wantUpdate: true},
		{name: "restore_permanent", expiration: func() *int { v := -1; return &v }(), remark: "before", wantUpdate: true, wantBodyValue: float64(-1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture, client := newRocketmqTraceOnFixture(t)
			old := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
				"instance_id":           "rmq-fixture-instance",
				"topic_name":            "topic-fixture",
				"message_type":          "LITE",
				"remark":                "before",
				"lite_topic_expiration": 60,
			})
			old.SetId("rmq-fixture-instance:topic-fixture")
			config := map[string]interface{}{
				"instance_id":  "rmq-fixture-instance",
				"topic_name":   "topic-fixture",
				"message_type": "LITE",
				"remark":       tc.remark,
			}
			if tc.expiration != nil {
				config["lite_topic_expiration"] = *tc.expiration
			}
			diff, err := r.Diff(context.Background(), old.State(), terraform.NewResourceConfigRaw(config), nil)
			if err != nil {
				t.Fatal(err)
			}
			if !tc.wantUpdate {
				if diff != nil && !diff.Empty() {
					t.Fatalf("removing an Optional+Computed argument produced a diff: %#v", diff)
				}
				if requests := fixture.captured(http.MethodPatch, "/instances/rmq-fixture-instance/topics/topic-fixture"); len(requests) != 0 {
					t.Fatalf("removal unexpectedly sent %d UpdateTopic requests", len(requests))
				}
				return
			}
			if diff == nil || diff.Empty() {
				t.Fatal("expected an UpdateTopic diff")
			}
			if _, diags := r.Apply(context.Background(), old.State(), diff, client); !diags.HasError() {
				t.Fatal("expected the fixture read failure after capturing UpdateTopic")
			}
			requests := fixture.captured(http.MethodPatch, "/instances/rmq-fixture-instance/topics/topic-fixture")
			if len(requests) != 1 {
				t.Fatalf("UpdateTopic requests = %d, want 1", len(requests))
			}
			var body map[string]interface{}
			if err := json.Unmarshal(requests[0].body, &body); err != nil {
				t.Fatal(err)
			}
			value, present := body["liteTopicExpiration"]
			if tc.wantBodyValue == nil && present {
				t.Fatalf("unrelated update serialized liteTopicExpiration as %v", value)
			}
			if tc.wantBodyValue != nil && value != tc.wantBodyValue {
				t.Fatalf("liteTopicExpiration = %v, want %v", value, tc.wantBodyValue)
			}
		})
	}
}

func TestUnitAliCloudRocketmqTopicLiteExpirationReadNormalizesUnset(t *testing.T) {
	r := rocketmq.ResourceTopic()
	for _, tc := range []struct {
		name        string
		messageType string
		value       interface{}
		valueIsSet  bool
		want        interface{}
	}{
		{name: "field_absent", messageType: "LITE", want: -1},
		{name: "numeric_zero", messageType: "LITE", value: 0, valueIsSet: true, want: -1},
		{name: "configured_value", messageType: "LITE", value: 60, valueIsSet: true, want: 60},
		{name: "non_lite_zero", messageType: "NORMAL", value: 0, valueIsSet: true, want: nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if req.Method != http.MethodGet || req.URL.Path != "/instances/rmq-fixture-instance/topics/topic-fixture" {
					t.Errorf("unexpected fixture request: %s %s", req.Method, req.URL.Path)
					w.WriteHeader(http.StatusNotFound)
					return
				}
				data := map[string]interface{}{
					"instanceId":  "rmq-fixture-instance",
					"topicName":   "topic-fixture",
					"messageType": tc.messageType,
					"status":      "RUNNING",
					"createTime":  "2026-12-11T00:00:00Z",
					"regionId":    "cn-hangzhou",
					"maxSendTps":  1000,
					"remark":      "fixture",
				}
				if tc.valueIsSet {
					data["liteTopicExpiration"] = tc.value
				}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(map[string]interface{}{"data": data}); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()

			credential, err := credentials.NewCredential(new(credentials.Config).
				SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
			if err != nil {
				t.Fatal(err)
			}
			endpoints := new(sync.Map)
			endpoint := strings.TrimPrefix(server.URL, "http://")
			t.Setenv("NO_PROXY", endpoint)
			client, err := client.NewClient(&config.Config{
				AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
				AccountId: "1234567890123456", RegionId: "cn-hangzhou", AccountType: "test",
				Protocol: "http", Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
			})
			if err != nil {
				t.Fatal(err)
			}
			endpoints.Store("rocketmq", endpoint)

			d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
				"instance_id":  "rmq-fixture-instance",
				"topic_name":   "topic-fixture",
				"message_type": tc.messageType,
			})
			d.SetId("rmq-fixture-instance:topic-fixture")
			if err := r.Read(d, client); err != nil {
				t.Fatal(err)
			}
			value, present := d.State().Attributes["lite_topic_expiration"]
			if tc.want == nil {
				if present {
					t.Fatalf("non-LITE lite_topic_expiration is present as %q", value)
				}
				return
			}
			if !present || value != fmt.Sprint(tc.want) {
				t.Fatalf("lite_topic_expiration = %q (present=%t), want %v", value, present, tc.want)
			}
		})
	}
}

func TestUnitAliCloudRocketmqTopicLiteExpirationRejectsZero(t *testing.T) {
	r := rocketmq.ResourceTopic()
	diags := r.Validate(terraform.NewResourceConfigRaw(map[string]interface{}{
		"instance_id":           "rmq-fixture-instance",
		"topic_name":            "topic-fixture",
		"message_type":          "LITE",
		"lite_topic_expiration": 0,
	}))
	if !diags.HasError() {
		t.Fatal("explicit zero passed resource validation")
	}
	validationText := ""
	for _, diagnostic := range diags {
		validationText += diagnostic.Summary + " " + diagnostic.Detail + "\n"
	}
	if !regexp.MustCompile(`(?s)expected lite_topic_expiration to be one of \[-1\], got 0.*expected lite_topic_expiration to be in the range \(30 - 720\), got 0`).MatchString(validationText) {
		t.Fatalf("explicit zero validation diagnostics = %s", validationText)
	}
}

func TestUnitAliCloudRocketmqTopicLiteExpirationRejectsFifteenToTwentyNine(t *testing.T) {
	r := rocketmq.ResourceTopic()
	for _, value := range []int{15, 20, 29} {
		t.Run(fmt.Sprint(value), func(t *testing.T) {
			diags := r.Validate(terraform.NewResourceConfigRaw(map[string]interface{}{
				"instance_id":           "rmq-fixture-instance",
				"topic_name":            "topic-fixture",
				"message_type":          "LITE",
				"lite_topic_expiration": value,
			}))
			if !diags.HasError() {
				t.Fatalf("value %d passed resource validation", value)
			}
			validationText := ""
			for _, diagnostic := range diags {
				validationText += diagnostic.Summary + " " + diagnostic.Detail + "\n"
			}
			expected := fmt.Sprintf("expected lite_topic_expiration to be in the range (30 - 720), got %d", value)
			if !strings.Contains(validationText, expected) {
				t.Fatalf("validation diagnostics = %s, want %q", validationText, expected)
			}
		})
	}
}

func TestUnitAliCloudRocketmqTopicLiteExpirationRequiresLiteMessageType(t *testing.T) {
	r := rocketmq.ResourceTopic()
	for _, tc := range []struct {
		name        string
		messageType string
		omitType    bool
		update      bool
	}{
		{name: "create_normal", messageType: "NORMAL"},
		{name: "create_omitted", omitType: true},
		{name: "update_normal", messageType: "NORMAL", update: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := map[string]interface{}{
				"instance_id":           "rmq-fixture-instance",
				"topic_name":            "topic-fixture",
				"lite_topic_expiration": 30,
			}
			if !tc.omitType {
				config["message_type"] = tc.messageType
			}
			var state *terraform.InstanceState
			if tc.update {
				old := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
					"instance_id":  "rmq-fixture-instance",
					"topic_name":   "topic-fixture",
					"message_type": "NORMAL",
					"remark":       "before",
				})
				old.SetId("rmq-fixture-instance:topic-fixture")
				state = old.State()
				config["remark"] = "after"
			}
			fixture, client := newRocketmqTraceOnFixture(t)
			diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
			diagnosticText := ""
			if err == nil {
				if diff == nil || diff.Empty() {
					t.Fatal("expected a Create or Update diff")
				}
				_, diags := r.Apply(context.Background(), state, diff, client)
				if !diags.HasError() {
					t.Fatal("non-LITE lite_topic_expiration combination was applied")
				}
				for _, diagnostic := range diags {
					diagnosticText += diagnostic.Summary + " " + diagnostic.Detail + "\n"
				}
			} else {
				diagnosticText = err.Error()
			}
			if !strings.Contains(diagnosticText, `lite_topic_expiration requires message_type = "LITE"`) {
				t.Fatalf("validation diagnostics = %s", diagnosticText)
			}
			method := http.MethodPost
			if tc.update {
				method = http.MethodPatch
			}
			if requests := fixture.captured(method, "/instances/rmq-fixture-instance/topics/topic-fixture"); len(requests) != 0 {
				t.Fatalf("invalid combination sent %d API requests", len(requests))
			}
		})
	}
}
