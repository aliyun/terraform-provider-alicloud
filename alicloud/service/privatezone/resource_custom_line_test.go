package privatezone_test

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/privatezone"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func testAccCheckPrivateZoneCustomLineDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	service := privatezone.NewService(client)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_pvtz_custom_line" {
			continue
		}
		_, err := service.DescribeCustomLineContext(context.Background(), rs.Primary.ID)
		if err == nil {
			return fmt.Errorf("PrivateZone custom line %s still exists", rs.Primary.ID)
		}
		if !errs.IsProviderNotFound(err) {
			return fmt.Errorf("unexpected error describing custom line %s: %s", rs.Primary.ID, err)
		}
	}
	return nil
}

func TestAccAliCloudPvtzCustomLine_basic(t *testing.T) {
	acctest.PreCheckWithRegions(t, true, config.TestPvtzRegions)
	resourceId := "alicloud_pvtz_custom_line.default"
	rand := tfacctest.RandIntRange(1000, 9999999)
	name := fmt.Sprintf("tf-testAcc%d", rand)
	// Custom line address segments must not overlap across any custom line in the account,
	// so each test derives its own disjoint /24 ranges.
	octet := tfacctest.RandIntRange(1, 99)
	firstRange := fmt.Sprintf("10.%d.0.0-10.%d.0.255", octet, octet)
	secondRange := fmt.Sprintf("10.%d.1.0-10.%d.1.255", octet, octet)
	thirdRange := fmt.Sprintf("10.%d.2.0-10.%d.2.255", octet, octet)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPrivateZoneCustomLineDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPvtzCustomLineConfig(name, firstRange),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "custom_line_name", name),
					resource.TestCheckResourceAttr(resourceId, "ipv4s.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "ipv4s.0", firstRange),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrSet(resourceId, "line_id"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "update_time"),
					resource.TestCheckResourceAttrPair(resourceId, "id", resourceId, "line_id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccPvtzCustomLineConfig(name+"1", firstRange),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "custom_line_name", name+"1"),
					resource.TestCheckResourceAttr(resourceId, "ipv4s.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "ipv4s.0", firstRange),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Replacing the address segments updates the custom line in place.
				Config: testAccPvtzCustomLineConfig(name+"1", secondRange, thirdRange),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "custom_line_name", name+"1"),
					resource.TestCheckResourceAttr(resourceId, "ipv4s.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "ipv4s.0", secondRange),
					resource.TestCheckResourceAttr(resourceId, "ipv4s.1", thirdRange),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccPvtzCustomLineConfig(name, firstRange, thirdRange),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "custom_line_name", name),
					resource.TestCheckResourceAttr(resourceId, "ipv4s.#", "2"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The published contract requires Ipv4s and limits it to 100 entries.
				Config:      testAccPvtzCustomLineConfig(name, testAccPvtzCustomLineManyRanges(101)...),
				ExpectError: regexp.MustCompile(`(?i)at most 100`),
			},
			{
				Config:      testAccPvtzCustomLineConfig(name),
				ExpectError: regexp.MustCompile(`(?i)at least 1`),
			},
			{
				// Restore a valid configuration so the post-test destroy runs against a valid plan.
				Config: testAccPvtzCustomLineConfig(name, firstRange, thirdRange),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "custom_line_name", name),
					resource.TestCheckResourceAttr(resourceId, "ipv4s.#", "2"),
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

func TestAccAliCloudPvtzCustomLine_complete(t *testing.T) {
	acctest.PreCheckWithRegions(t, true, config.TestPvtzRegions)
	resourceId := "alicloud_pvtz_custom_line.default"
	rand := tfacctest.RandIntRange(1000, 9999999)
	name := fmt.Sprintf("tf-testAcc%d", rand)
	// Custom line address segments must not overlap across any custom line in the account,
	// so the complete test uses its own octet band and disjoint segments.
	octet := tfacctest.RandIntRange(100, 199)
	singleIp := fmt.Sprintf("10.%d.10.10", octet)
	firstRange := fmt.Sprintf("10.%d.0.0-10.%d.0.255", octet, octet)
	secondRange := fmt.Sprintf("10.%d.1.0-10.%d.1.255", octet, octet)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPrivateZoneCustomLineDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPvtzCustomLineConfig(name, singleIp, firstRange, secondRange),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "custom_line_name", name),
					resource.TestCheckResourceAttr(resourceId, "ipv4s.#", "3"),
					resource.TestCheckResourceAttr(resourceId, "ipv4s.0", singleIp),
					resource.TestCheckResourceAttr(resourceId, "ipv4s.1", firstRange),
					resource.TestCheckResourceAttr(resourceId, "ipv4s.2", secondRange),
					resource.TestCheckResourceAttrSet(resourceId, "line_id"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "update_time"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Remove one segment and update the name in the same in-place update.
				Config: testAccPvtzCustomLineConfig(name+"1", singleIp, secondRange),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "custom_line_name", name+"1"),
					resource.TestCheckResourceAttr(resourceId, "ipv4s.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "ipv4s.0", singleIp),
					resource.TestCheckResourceAttr(resourceId, "ipv4s.1", secondRange),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccPvtzCustomLineConfig(name+"1", firstRange),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "custom_line_name", name+"1"),
					resource.TestCheckResourceAttr(resourceId, "ipv4s.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "ipv4s.0", firstRange),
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

func testAccPvtzCustomLineConfig(name string, ipv4s ...string) string {
	quoted := make([]string, 0, len(ipv4s))
	for _, ipv4 := range ipv4s {
		quoted = append(quoted, fmt.Sprintf("%q", ipv4))
	}
	return fmt.Sprintf(`
resource "alicloud_pvtz_custom_line" "default" {
  custom_line_name = %q
  ipv4s            = [%s]
}
`, name, strings.Join(quoted, ", "))
}

func testAccPvtzCustomLineManyRanges(count int) []string {
	ranges := make([]string, 0, count)
	for i := 0; i < count; i++ {
		ranges = append(ranges, fmt.Sprintf("10.%d.%d.0-10.%d.%d.255", i/250, i%250, i/250, i%250))
	}
	return ranges
}
