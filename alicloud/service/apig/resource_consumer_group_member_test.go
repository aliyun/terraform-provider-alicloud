package apig_test

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The consumer is supplied by the test environment. The group has no grants.
func TestAccAliCloudApigConsumerGroupMember_basic(t *testing.T) {
	consumer := os.Getenv("ALICLOUD_APIG_TEST_CONSUMER_ID")
	if consumer == "" {
		t.Skip("ALICLOUD_APIG_TEST_CONSUMER_ID must identify a disposable AI consumer")
	}
	if !regexp.MustCompile("^cs-[a-zA-Z0-9-]+$").MatchString(consumer) {
		t.Fatal("Invalid APIG test consumer ID")
	}
	name := fmt.Sprintf("tf-testacc-apig-member-%d", tfacctest.RandIntRange(100000, 999999))
	const addr = "alicloud_apig_consumer_group_member.test"
	const group = "alicloud_apig_consumer_group.test"
	base := fmt.Sprintf(`
variable "name" {
  default = "%s"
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
	joined := base + fmt.Sprintf(`
resource "alicloud_apig_consumer_group_member" "test" {
  consumer_group_id = alicloud_apig_consumer_group.test.id
  consumer_id       = "%s"
}
`, consumer)
	const second = "alicloud_apig_consumer_group.second"
	moved := strings.Replace(joined, group+".id", second+".id", 1)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigConsumerGroupDestroy,
		Steps: []resource.TestStep{
			{Config: joined, Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrPair(addr, "consumer_group_id", group, "id"),
				resource.TestCheckResourceAttr(addr, "consumer_id", consumer),
				resource.TestMatchResourceAttr(addr, "id", regexp.MustCompile("^csg-[a-zA-Z0-9-]+/"+regexp.QuoteMeta(consumer)+"$")),
			)},
			{ResourceName: addr, ImportState: true, ImportStateVerify: true},
			{Config: joined, PlanOnly: true},
			{Config: moved, Check: resource.TestCheckResourceAttrPair(addr, "consumer_group_id", second, "id")},
			{RefreshState: true, Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(group, "consumer_count", "0"),
				resource.TestCheckResourceAttr(second, "consumer_count", "1"),
			)},
			{Config: base, Check: resource.TestCheckResourceAttr(group, "name", name)},
			{RefreshState: true, Check: resource.TestCheckResourceAttr(second, "consumer_count", "0")},
		},
	})
}
