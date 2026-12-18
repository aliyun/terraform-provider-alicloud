package apig_test

import (
	"fmt"
	"testing"

	"github.com/PaesslerAG/jsonpath"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const apigConsumerGroupResourceId = "alicloud_apig_consumer_group.default"

func TestAccAliCloudApigConsumerGroup_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-consumer-group-%d", rand)
	updatedName := fmt.Sprintf("tf-testacc-apig-consumer-group-%d-renamed", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		IDRefreshName:            apigConsumerGroupResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigConsumerGroupDestroy,
		Steps: []resource.TestStep{
			{
				// Creation without `description` (Optional+Computed): the plan
				// value is unknown, so the read-back must fall through to the
				// server value instead of persisting unknown into the state
				// (formal review F-01: apply must not fail with an invalid
				// result object on the minimal configuration).
				Config: testAccApigConsumerGroupNoDescriptionConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigConsumerGroupResourceId, "id"),
					resource.TestCheckResourceAttrSet(apigConsumerGroupResourceId, "consumer_group_id"),
					resource.TestCheckResourceAttr(apigConsumerGroupResourceId, "name", name),
					resource.TestCheckResourceAttr(apigConsumerGroupResourceId, "gateway_type", "API"),
					resource.TestCheckResourceAttrSet(apigConsumerGroupResourceId, "create_timestamp"),
					resource.TestCheckResourceAttrSet(apigConsumerGroupResourceId, "update_timestamp"),
				),
			},
			{
				// Import must reproduce the post-create state (no description
				// configured) from the server alone.
				ResourceName:      apigConsumerGroupResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Update transition: setting the description on an existing
				// group without one must land in the state.
				Config: testAccApigConsumerGroupConfig(name, "consumer group for terraform test"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigConsumerGroupResourceId, "name", name),
					resource.TestCheckResourceAttr(apigConsumerGroupResourceId, "description", "consumer group for terraform test"),
				),
			},
			{
				ResourceName:      apigConsumerGroupResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Update transition: name is mutable, so a rename must land in
				// the state together with the new description.
				Config: testAccApigConsumerGroupConfig(updatedName, "consumer group updated by terraform test"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigConsumerGroupResourceId, "name", updatedName),
					resource.TestCheckResourceAttr(apigConsumerGroupResourceId, "description", "consumer group updated by terraform test"),
				),
			},
			{
				// Import must reproduce the post-rename state (updated name
				// and description) from the server alone.
				ResourceName:      apigConsumerGroupResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removal transition: the provider re-sends the last known
				// description (Optional+Computed planning), so dropping
				// `description` from the config keeps the remote value in the
				// state without a permanent diff; the following import step
				// verifies the retained state against the server again.
				Config: testAccApigConsumerGroupNoDescriptionConfig(updatedName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigConsumerGroupResourceId, "name", updatedName),
					resource.TestCheckResourceAttr(apigConsumerGroupResourceId, "description", "consumer group updated by terraform test"),
				),
			},
			{
				ResourceName:      apigConsumerGroupResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckApigConsumerGroupDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_apig_consumer_group" {
			continue
		}

		action := fmt.Sprintf("/v1/consumer-groups/%s", rs.Primary.ID)
		response, err := client.RoaGet("APIG", "2024-03-27", action, map[string]*string{}, nil, nil)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"NotFound.ConsumerGroupNotFound"}) || errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("CheckDestroy (GetConsumerGroup %s): %s", rs.Primary.ID, err)
		}
		// A successful GET with an empty data body also means the group is gone.
		if _, pathErr := jsonpath.Get("$.data", response); pathErr != nil {
			continue
		}
		return fmt.Errorf("consumer group %s still exists", rs.Primary.ID)
	}
	return nil
}

func testAccApigConsumerGroupConfig(name, description string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_apig_consumer_group" "default" {
  name        = var.name
  description = "%s"
  gateway_type = "API"
}
`, name, description)
}

func testAccApigConsumerGroupNoDescriptionConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_apig_consumer_group" "default" {
  name         = var.name
  gateway_type = "API"
}
`, name)
}
