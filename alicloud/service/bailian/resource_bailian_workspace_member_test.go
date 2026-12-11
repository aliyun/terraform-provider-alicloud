package bailian_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/bailian"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The Bailian organization already has a non-cloud-account member
// "terraform_integration" (verified via ListOrganizationMembers: AccountId
// acc_f9c0c3bbb1904fc2a62266fea992a2fe, Roles [ORG_MEMBER], Status ACTIVE),
// so it is used as the test member. The TF_BAILIAN_MEMBER_ACCOUNT env var
// remains an optional override for local runs; the ACC environment does not set
// it, so the test runs with the hardcoded default instead of skipping.
func TestAccAliCloudBailianWorkspaceMember_basic(t *testing.T) {
	accountName := os.Getenv("TF_BAILIAN_MEMBER_ACCOUNT")
	if accountName == "" {
		accountName = "terraform_integration"
	}
	resourceId := "alicloud_bailian_workspace_member.default"
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccbailianmem%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBailianWorkspaceMemberDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudBailianWorkspaceMemberBasic(name, accountName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "account_name", accountName),
					resource.TestCheckResourceAttr(resourceId, "org_role_code", "ORG_MEMBER"),
				),
			},
			{
				Config: testAccAliCloudBailianWorkspaceMemberUpdate(name, accountName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "org_role_code", "ORG_ADMIN"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// spec_type is ForceNew and ListOrganizationMembers does not echo
				// it, so an import (which only seeds the id) cannot recover the
				// configured value; the resource preserves it on refresh instead.
				ImportStateVerifyIgnore: []string{"spec_type"},
			},
		},
	})
}

func testAccCheckBailianWorkspaceMemberDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_bailian_workspace_member" {
			continue
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		accountName := rs.Primary.Attributes["account_name"]
		_, err := bailian.NewService(client).DescribeWorkspaceMember(accountName, rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("describing bailian workspace member %s failed: %s", rs.Primary.ID, err)
		}
		return fmt.Errorf("bailian workspace member %s still exists", rs.Primary.ID)
	}
	return nil
}

// TestAccAliCloudBailianWorkspaceMember_specTypeOmitted guards the F-01 fix:
// spec_type is Optional, and omitting it must apply cleanly instead of
// persisting the planned unknown — the member id is persisted, the omitted
// field reads back unset (the server-side default applies), and a re-apply
// with the same config neither replaces the member nor drifts.
func TestAccAliCloudBailianWorkspaceMember_specTypeOmitted(t *testing.T) {
	accountName := os.Getenv("TF_BAILIAN_MEMBER_ACCOUNT")
	if accountName == "" {
		accountName = "terraform_integration"
	}
	resourceId := "alicloud_bailian_workspace_member.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccbailianmem%d", rand)
	createdId := ""

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBailianWorkspaceMemberDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudBailianWorkspaceMemberSpecTypeOmitted(name, accountName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "account_name", accountName),
					resource.TestCheckResourceAttr(resourceId, "org_role_code", "ORG_MEMBER"),
					// spec_type omitted: the server-side default applies and
					// the field reads back unset.
					resource.TestCheckNoResourceAttr(resourceId, "spec_type"),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						createdId = value
						return nil
					}),
				),
			},
			{
				// Same configuration again: no replacement while spec_type
				// stays omitted — the id must be unchanged.
				Config: testAccAliCloudBailianWorkspaceMemberSpecTypeOmitted(name, accountName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(resourceId, "spec_type"),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if value != createdId {
							return fmt.Errorf("member was replaced while spec_type stayed omitted: id %s became %s", createdId, value)
						}
						return nil
					}),
				),
			},
		},
	})
}

func testAccAliCloudBailianWorkspaceMemberBasic(name, accountName string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_bailian_workspace_member" "default" {
  account_name  = "%s"
  org_role_code = "ORG_MEMBER"
  spec_type     = "standard"
}
`, name, accountName)
}

func testAccAliCloudBailianWorkspaceMemberUpdate(name, accountName string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_bailian_workspace_member" "default" {
  account_name  = "%s"
  org_role_code = "ORG_ADMIN"
  spec_type     = "standard"
}
`, name, accountName)
}

func testAccAliCloudBailianWorkspaceMemberSpecTypeOmitted(name, accountName string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_bailian_workspace_member" "default" {
  account_name  = "%s"
  org_role_code = "ORG_MEMBER"
}
`, name, accountName)
}
