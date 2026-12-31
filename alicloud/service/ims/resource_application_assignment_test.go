package ims_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestUnitApplicationAssignmentProviderSchema(t *testing.T) {
	factory := acctest.ProtoV5ProviderFactories()["alicloud"]
	server, err := factory()
	if err != nil {
		t.Fatal(err)
	}
	response, err := server.GetProviderSchema(t.Context(), &tfprotov5.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response.ResourceSchemas["alicloud_ims_application_assignment"] == nil {
		t.Fatal("alicloud_ims_application_assignment is missing from the provider schema")
	}
}

func TestAccAliCloudImsApplicationAssignment_basic(t *testing.T) {
	const address = "alicloud_ims_application_assignment.default"
	const appIDEnv = "ALICLOUD_IMS_ASSIGNMENT_APP_ID"
	appID := os.Getenv(appIDEnv)
	name := fmt.Sprintf("tf-testacc%d", tfacctest.RandIntRange(100000, 999999))

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			// The fixture application must already be configured for on-demand assignment.
			acctest.PreCheckWithEnvVariable(t, appIDEnv)
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
data "alicloud_ims_default_domain" "default" {}

resource "alicloud_ims_user" "default" {
  user_principal_name = "%[1]s@${data.alicloud_ims_default_domain.default.default_domain}"
  display_name        = "%[1]s"
}

resource "alicloud_ims_application_assignment" "default" {
  app_id         = %[2]q
  principal_type = "user"
  principal_name = alicloud_ims_user.default.user_principal_name
}
`, name, appID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(address, "id"),
					resource.TestCheckResourceAttr(address, "app_id", appID),
					resource.TestCheckResourceAttr(address, "principal_type", "user"),
					resource.TestCheckResourceAttrPair(address, "principal_name", "alicloud_ims_user.default", "user_principal_name"),
				),
			},
			{
				ResourceName:      address,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
