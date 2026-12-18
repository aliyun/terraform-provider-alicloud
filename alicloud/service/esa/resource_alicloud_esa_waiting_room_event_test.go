package esa_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	esa "github.com/aliyun/terraform-provider-alicloud/alicloud/service/esa"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test ESA WaitingRoomEvent. >>> Resource test cases, automatically generated.
// Case resource_WaitingRoomEvent_test
func TestAccAliCloudESAWaitingRoomEventresource_WaitingRoomEvent_test(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_waiting_room_event.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudESAWaitingRoomEventresource_WaitingRoomEvent_testMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEsaWaitingRoomEvent")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sESAWaitingRoomEvent%d", acctest.DefaultRegionToTest, rand)

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudESAWaitingRoomEventresource_WaitingRoomEvent_testBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"status":                         "off",
					"site_id":                        "${alicloud_esa_site.default.id}",
					"json_response_enable":           "off",
					"description":                    "测试1",
					"waiting_room_type":              "default",
					"end_time":                       "1719863200",
					"disable_session_renewal_enable": "off",
					"pre_queue_start_time":           "",
					"start_time":                     "1719763200",
					"random_pre_queue_enable":        "off",
					"waiting_room_event_name":        "WaitingRoomEvent_example",
					"queuing_status_code":            "200",
					"custom_page_html":               "",
					"new_users_per_minute":           "200",
					"session_duration":               "5",
					"language":                       "zhcn",
					"pre_queue_enable":               "off",
					"total_active_users":             "300",
					"waiting_room_id":                "${alicloud_esa_waiting_room.default.waiting_room_id}",
					"queuing_method":                 "fifo",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status":                         "off",
					"json_response_enable":           "off",
					"description":                    "测试1",
					"waiting_room_type":              "default",
					"end_time":                       "1719963200",
					"disable_session_renewal_enable": "off",
					"pre_queue_start_time":           "",
					"start_time":                     "1719763200",
					"random_pre_queue_enable":        "off",
					"waiting_room_event_name":        "WaitingRoomEvent_example1",
					"queuing_status_code":            "202",
					"custom_page_html":               "",
					"new_users_per_minute":           "200",
					"session_duration":               "5",
					"language":                       "zhcn",
					"pre_queue_enable":               "on",
					"total_active_users":             "300",
					"queuing_method":                 "fifo",
				}),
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
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AliCloudESAWaitingRoomEventresource_WaitingRoomEvent_testMap = map[string]string{
	"id": acctest.CHECKSET,
}

func AliCloudESAWaitingRoomEventresource_WaitingRoomEvent_testBasicDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_esa_sites" "default" {
  plan_subscribe_type = "enterpriseplan"
}

resource "alicloud_esa_site" "default" {
  site_name   = "${lower(var.name)}.com"
  instance_id = data.alicloud_esa_sites.default.sites.0.instance_id
  coverage    = "overseas"
  access_type = "NS"
}

resource "alicloud_esa_waiting_room" "default" {
  status                         = "off"
  site_id                        = alicloud_esa_site.default.id
  json_response_enable           = "off"
  description                    = "example"
  waiting_room_type              = "default"
  disable_session_renewal_enable = "off"
  cookie_name                    = "__aliwaitingroom_example"
  waiting_room_name              = "waitingroom_example"
  queue_all_enable               = "off"
  queuing_status_code            = "200"
  custom_page_html               = ""
  new_users_per_minute           = "200"
  session_duration               = "5"
  language                       = "zhcn"
  total_active_users             = "300"
  queuing_method                 = "fifo"
  host_name_and_path {
    domain    = "sub_domain.com"
    path      = "/example"
    subdomain = "example_sub_domain.com."
  }
}

`, name)
}

// Test ESA WaitingRoomEvent. <<< Resource test cases, automatically generated.
