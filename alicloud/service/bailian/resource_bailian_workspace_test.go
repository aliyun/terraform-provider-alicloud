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

func TestAccAliCloudBailianWorkspace_basic(t *testing.T) {
	resourceId := "alicloud_bailian_workspace.default"
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccbailianws%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBailianWorkspaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudBailianWorkspaceBasic(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "workspace_name", name),
					resource.TestCheckResourceAttr(resourceId, "service_site", "global"),
					resource.TestCheckResourceAttrSet(resourceId, "api_host"),
					resource.TestCheckResourceAttrSet(resourceId, "region"),
					resource.TestCheckResourceAttrSet(resourceId, "gmt_create"),
				),
			},
			// The alicloud_bailian_workspaces data source integration is verified
			// in the sibling datasources MR and post-merge; this resources MR only
			// registers the 4 resources, so the data source query step is omitted
			// here for independent verification.
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudBailianWorkspace_serviceSiteOmitted guards the F-02 fix:
// service_site is Optional+Computed. ap-southeast-1 assigns a server-side
// default (international) and echoes it back; with a plain Optional+ForceNew
// attribute, Read overwrote the omitted (null) value with the server default
// and every plan forced a destroy/recreate. The attribute now absorbs the
// server default, so the same configuration with service_site omitted
// re-applies with an empty plan and the workspace is not replaced.
func TestAccAliCloudBailianWorkspace_serviceSiteOmitted(t *testing.T) {
	resourceId := "alicloud_bailian_workspace.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccbailianwsomi%d", rand)

	var createdId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBailianWorkspaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudBailianWorkspaceOmittedServiceSite(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "workspace_name", name),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						createdId = value
						return nil
					}),
				),
			},
			{
				// Same configuration again: the region default reported by
				// Read must not drift against the omitted configuration, so
				// the plan stays empty and the workspace is not replaced.
				Config: testAccAliCloudBailianWorkspaceOmittedServiceSite(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if value != createdId {
							return fmt.Errorf("workspace was replaced while service_site stayed omitted: id %s became %s", createdId, value)
						}
						return nil
					}),
				),
			},
		},
	})
}

// TestAccAliCloudBailianWorkspace_serviceSiteExplicit guards the formal-review
// F-01 fix (review 263189274): Create keeps an explicitly configured scope
// even when ListWorkspaces does not echo it back, but Read and Update used to
// overwrite the applied state with the raw read-back, so a refresh whose
// response omitted serviceSite nulled it and every subsequent plan forced a
// destroy/recreate (Optional+ForceNew). Read and Update now keep the prior
// known scope when the read-back omits the field, so the same configuration
// re-applies with an empty plan, and removing the attribute keeps the
// assigned scope without a replacement.
func TestAccAliCloudBailianWorkspace_serviceSiteExplicit(t *testing.T) {
	resourceId := "alicloud_bailian_workspace.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccbailianwsexp%d", rand)

	var createdId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBailianWorkspaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudBailianWorkspaceBasic(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "service_site", "global"),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						createdId = value
						return nil
					}),
				),
			},
			{
				// Same configuration again: a refresh whose read-back omits
				// service_site must not null the applied scope, so the plan
				// stays empty and the workspace is not replaced.
				Config:             testAccAliCloudBailianWorkspaceBasic(name),
				ExpectNonEmptyPlan: false,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if value != createdId {
							return fmt.Errorf("workspace was replaced while service_site stayed configured: id %s became %s", createdId, value)
						}
						return nil
					}),
				),
			},
			{
				// Removing the attribute keeps the assigned scope: no
				// replacement either.
				Config: testAccAliCloudBailianWorkspaceOmittedServiceSite(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if value != createdId {
							return fmt.Errorf("workspace was replaced when service_site was removed: id %s became %s", createdId, value)
						}
						return nil
					}),
				),
			},
		},
	})
}

// TestAccAliCloudBailianWorkspace_deleteIdempotent guards the F-06 fix:
// DeleteWorkspace reports an already-deleted workspace as HTTP 400
// Workspace.Illegal.Parameter / "Workspace is null" rather than a 404. With
// that shape left unclassified, a destroy racing an out-of-band deletion
// failed instead of converging. The guard runs from CheckDestroy: once the
// harness destroy has removed the workspace, one more delete against the
// already-deleted id goes through SweepWorkspace — the same classification
// the resource Delete uses — and must converge on the "Workspace is null"
// reply instead of failing. Deleting out of band inside a step Check does not
// work here: the post-step refresh legitimately reports a create plan, which
// the framework rejects as a non-empty plan. Same-code parameter-misuse
// errors staying failures is guarded by the TestUnitBailian*Gone* unit tests.
func TestAccAliCloudBailianWorkspace_deleteIdempotent(t *testing.T) {
	resourceId := "alicloud_bailian_workspace.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccbailianwsdel%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBailianWorkspaceDeleteIdempotent,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudBailianWorkspaceBasic(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "workspace_name", name),
				),
			},
		},
	})
}

// testAccCheckBailianWorkspaceDeleteIdempotent wraps the workspace destroy
// check with the F-06 guard: after the harness destroy removed the workspace,
// deleting the same id again must converge through the absence classification
// instead of surfacing the 400 as a failure, then the standard destroy check
// confirms the workspace is gone.
func testAccCheckBailianWorkspaceDeleteIdempotent(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	service := bailian.NewService(client)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_bailian_workspace" {
			continue
		}
		// F-06: the workspace was deleted by the harness destroy already;
		// this delete hits the real Workspace.Illegal.Parameter /
		// "Workspace is null" reply and must classify as absence.
		if err := service.SweepWorkspace(rs.Primary.ID); err != nil {
			return fmt.Errorf("delete of already-deleted workspace %s did not converge: %s", rs.Primary.ID, err)
		}
	}
	return testAccCheckBailianWorkspaceDestroy(s)
}

func testAccCheckBailianWorkspaceDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_bailian_workspace" {
			continue
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		_, err := bailian.NewService(client).DescribeWorkspace(rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("describing bailian workspace %s failed: %s", rs.Primary.ID, err)
		}
		return fmt.Errorf("bailian workspace %s still exists", rs.Primary.ID)
	}
	return nil
}

func testAccAliCloudBailianWorkspaceBasic(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_bailian_workspace" "default" {
  workspace_name = var.name
  service_site   = "global"
}
`, name)
}

func testAccAliCloudBailianWorkspaceOmittedServiceSite(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_bailian_workspace" "default" {
  workspace_name = var.name
}
`, name)
}
