package apig_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Both groups have no grants. The test owns the disabled consumer and its membership.
func TestAccAliCloudApigConsumerGroupMember_basic(t *testing.T) {
	name := fmt.Sprintf("tf-testacc-apig-member-%d", tfacctest.RandIntRange(100000, 999999))
	const addr = "alicloud_apig_consumer_group_member.test"
	const consumer = "alicloud_apig_consumer.test"
	const group = "alicloud_apig_consumer_group.test"
	base := fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_apig_consumer" "test" {
  name         = var.name
  gateway_type = "AI"
  enable       = false

  apikey_identity_config {
    type = "Apikey"
    apikey_sources {
      source = "Default"
    }
    credentials {
      generate_mode = "System"
    }
  }
}

resource "alicloud_apig_consumer_group" "test" {
  name         = var.name
  gateway_type = "AI"
}

resource "alicloud_apig_consumer_group" "second" {
  name         = "${var.name}-second"
  gateway_type = "AI"
}
`, name)
	joined := base + `
resource "alicloud_apig_consumer_group_member" "test" {
  consumer_group_id = alicloud_apig_consumer_group.test.id
  consumer_id       = alicloud_apig_consumer.test.id
}
`
	const second = "alicloud_apig_consumer_group.second"
	moved := strings.Replace(joined, group+".id", second+".id", 1)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             resource.ComposeTestCheckFunc(testAccCheckApigConsumerGroupDestroy, testAccCheckApigConsumerDestroy),
		Steps: []resource.TestStep{
			{Config: joined, Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrPair(addr, "consumer_group_id", group, "id"),
				resource.TestCheckResourceAttrPair(addr, "consumer_id", consumer, "id"),
				resource.TestCheckResourceAttr(consumer, "enable", "false"),
				resource.TestMatchResourceAttr(addr, "id", regexp.MustCompile("^csg-[a-zA-Z0-9-]+/cs-[a-zA-Z0-9-]+$")),
			)},
			{ResourceName: addr, ImportState: true, ImportStateVerify: true},
			{Config: joined, PlanOnly: true},
			{Config: moved, Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrPair(addr, "consumer_group_id", second, "id"),
				resource.TestCheckResourceAttrPair(addr, "consumer_id", consumer, "id"),
			)},
			{RefreshState: true, Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(group, "consumer_count", "0"),
				resource.TestCheckResourceAttr(second, "consumer_count", "1"),
			)},
			{Config: base, Check: resource.TestCheckResourceAttr(group, "name", name)},
			{RefreshState: true, Check: resource.TestCheckResourceAttr(second, "consumer_count", "0")},
		},
	})
}
