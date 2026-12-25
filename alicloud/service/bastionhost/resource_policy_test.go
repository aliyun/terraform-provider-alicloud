package bastionhost_test

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/bastionhost"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccBastionhostPolicyConfigDependence bootstraps the bastion host
// instance every policy needs. The instance carries a paid license, so an
// instance that already exists on the account is reused instead of buying
// another one; the same reuse pattern the sibling sub-object tests of this
// package follow.
func testAccBastionhostPolicyConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_bastionhost_instances" "default" {}

data "alicloud_vpcs" "default" {
	name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
	vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_security_group" "default" {
	count  = length(data.alicloud_bastionhost_instances.default.ids) > 0 ? 0 : 1
	vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_bastionhost_instance" "default" {
	count              = length(data.alicloud_bastionhost_instances.default.ids) > 0 ? 0 : 1
	description        = var.name
	license_code       = "bhah_ent_50_asset"
	plan_code          = "cloudbastion"
	storage            = "5"
	bandwidth          = "5"
	period             = "1"
	vswitch_id         = data.alicloud_vswitches.default.ids.0
	security_group_ids = [alicloud_security_group.default.0.id]
}

locals {
	instance_id = length(data.alicloud_bastionhost_instances.default.ids) > 0 ? data.alicloud_bastionhost_instances.default.ids.0 : alicloud_bastionhost_instance.default.0.id
}
`, name)
}

func TestAccAliCloudBastionhostPolicy_basic(t *testing.T) {
	resourceId := "alicloud_bastionhost_policy.default"
	name := fmt.Sprintf("tf-testAccBastionhostPolicy%d", tfacctest.RandIntRange(10000, 999999))
	dependence := testAccBastionhostPolicyConfigDependence(name)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBastionhostPolicyDestroy,
		Steps: []resource.TestStep{
			{
				// The minimal policy carries only the required attributes. The
				// API assigns its default priority, which the read-back stores.
				Config: dependence + fmt.Sprintf(`
resource "alicloud_bastionhost_policy" "default" {
	instance_id = local.instance_id
	policy_name = var.name
}

data "alicloud_bastionhost_policies" "default" {
	instance_id = local.instance_id
	policy_name = var.name
	depends_on  = [alicloud_bastionhost_policy.default]
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(resourceId, "id", regexp.MustCompile(`^[^:]+:[^:]+$`)),
					resource.TestCheckResourceAttr(resourceId, "policy_name", name),
					resource.TestCheckResourceAttr(resourceId, "priority", "1"),
					// GetPolicy keeps a never-set comment as a present empty
					// string, so the comment reads back as "" rather than
					// being absent from the state.
					resource.TestCheckResourceAttr(resourceId, "comment", ""),
					// The data source lists the policy created by this step.
					resource.TestCheckResourceAttr("data.alicloud_bastionhost_policies.default", "policies.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_bastionhost_policies.default", "names.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_bastionhost_policies.default", "names.0", name),
					resource.TestCheckResourceAttr("data.alicloud_bastionhost_policies.default", "policies.0.policy_name", name),
					resource.TestCheckResourceAttr("data.alicloud_bastionhost_policies.default", "policies.0.priority", "1"),
					testAccCheckBastionhostPolicyListId("data.alicloud_bastionhost_policies.default", "ids.0", resourceId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The comment appears and the policy is renamed in place.
				Config: dependence + fmt.Sprintf(`
resource "alicloud_bastionhost_policy" "default" {
	instance_id = local.instance_id
	policy_name = "%s-updated"
	comment     = "terraform test policy comment"
}
`, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "policy_name", name+"-updated"),
					resource.TestCheckResourceAttr(resourceId, "comment", "terraform test policy comment"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The comment is removed from the configuration. It is
				// Optional+Computed with UseStateForUnknown, so the plan keeps
				// the applied comment and the modify request resends it: the
				// comment stays instead of being cleared by the patch-style
				// empty form.
				Config: dependence + fmt.Sprintf(`
resource "alicloud_bastionhost_policy" "default" {
	instance_id = local.instance_id
	policy_name = "%s-updated"
}
`, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "policy_name", name+"-updated"),
					resource.TestCheckResourceAttr(resourceId, "comment", "terraform test policy comment"),
				),
			},
			{
				// The comment is cleared by setting it to the empty string.
				// ModifyPolicy is a patch-style update: an omitted comment is
				// kept and the empty string clears it, and the read-back
				// keeps the empty string in the state. Removing the attribute
				// instead would not clear it: comment is Optional+Computed,
				// so a configuration removal produces no plan change and the
				// prior value stays.
				Config: dependence + fmt.Sprintf(`
resource "alicloud_bastionhost_policy" "default" {
	instance_id = local.instance_id
	policy_name = "%s-updated"
	comment     = ""
}
`, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "policy_name", name+"-updated"),
					resource.TestCheckResourceAttr(resourceId, "comment", ""),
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

func TestAccAliCloudBastionhostPolicy_complete(t *testing.T) {
	resourceId := "alicloud_bastionhost_policy.default"
	name := fmt.Sprintf("tf-testAccBastionhostPolicy%d", tfacctest.RandIntRange(10000, 999999))
	dependence := testAccBastionhostPolicyConfigDependence(name)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBastionhostPolicyDestroy,
		Steps: []resource.TestStep{
			{
				Config: dependence + fmt.Sprintf(`
resource "alicloud_bastionhost_policy" "default" {
	instance_id = local.instance_id
	policy_name = var.name
	comment     = "terraform test complete policy"
	priority    = 5
	timeouts {
		create = "10m"
		update = "10m"
		delete = "10m"
	}
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(resourceId, "id", regexp.MustCompile(`^[^:]+:[^:]+$`)),
					resource.TestCheckResourceAttr(resourceId, "policy_name", name),
					resource.TestCheckResourceAttr(resourceId, "comment", "terraform test complete policy"),
					resource.TestCheckResourceAttr(resourceId, "priority", "5"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// The priority and the comment change in place.
				Config: dependence + fmt.Sprintf(`
resource "alicloud_bastionhost_policy" "default" {
	instance_id = local.instance_id
	policy_name = var.name
	comment     = "terraform test updated policy"
	priority    = 10
	timeouts {
		create = "10m"
		update = "10m"
		delete = "10m"
	}
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "policy_name", name),
					resource.TestCheckResourceAttr(resourceId, "comment", "terraform test updated policy"),
					resource.TestCheckResourceAttr(resourceId, "priority", "10"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// The data source filters by exact policy name and reads the
				// policy with its updated attributes. by_ids passes the
				// composite resource ID the resource exports directly, so the
				// step is also the cloud regression for the ids filter's
				// composite-ID normalization (formal review F-14); the
				// to_file data source exercises the output_file path.
				Config: dependence + fmt.Sprintf(`
resource "alicloud_bastionhost_policy" "default" {
	instance_id = local.instance_id
	policy_name = var.name
	comment     = "terraform test updated policy"
	priority    = 10
	timeouts {
		create = "10m"
		update = "10m"
		delete = "10m"
	}
}

data "alicloud_bastionhost_policies" "by_name" {
	instance_id = local.instance_id
	policy_name = var.name
	depends_on  = [alicloud_bastionhost_policy.default]
}

data "alicloud_bastionhost_policies" "by_regex" {
	instance_id = local.instance_id
	name_regex  = "^${var.name}$"
	depends_on  = [alicloud_bastionhost_policy.default]
}

data "alicloud_bastionhost_policies" "by_ids" {
	instance_id = local.instance_id
	ids         = [alicloud_bastionhost_policy.default.id]
	depends_on  = [alicloud_bastionhost_policy.default]
}

data "alicloud_bastionhost_policies" "to_file" {
	instance_id = local.instance_id
	policy_name = var.name
	output_file = "/tmp/bastionhost-policies.json"
	depends_on  = [alicloud_bastionhost_policy.default]
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_bastionhost_policies.by_name", "policies.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_bastionhost_policies.by_name", "policies.0.comment", "terraform test updated policy"),
					resource.TestCheckResourceAttr("data.alicloud_bastionhost_policies.by_name", "policies.0.policy_name", name),
					resource.TestCheckResourceAttr("data.alicloud_bastionhost_policies.by_name", "policies.0.priority", "10"),
					testAccCheckBastionhostPolicyListId("data.alicloud_bastionhost_policies.by_name", "ids.0", resourceId),
					resource.TestCheckResourceAttr("data.alicloud_bastionhost_policies.by_regex", "policies.#", "1"),
					testAccCheckBastionhostPolicyListId("data.alicloud_bastionhost_policies.by_regex", "ids.0", resourceId),
					resource.TestCheckResourceAttr("data.alicloud_bastionhost_policies.by_ids", "policies.#", "1"),
					testAccCheckBastionhostPolicyListId("data.alicloud_bastionhost_policies.by_ids", "ids.0", resourceId),
					resource.TestCheckResourceAttr("data.alicloud_bastionhost_policies.by_ids", "policies.0.policy_name", name),
					resource.TestCheckResourceAttr("data.alicloud_bastionhost_policies.to_file", "policies.#", "1"),
				),
			},
			{
				// The priority is removed from the configuration. It is
				// Optional+Computed with UseStateForUnknown, so the plan keeps
				// the state value and the modify request resends it: the
				// priority stays 10 instead of falling back to the API default.
				Config: dependence + fmt.Sprintf(`
resource "alicloud_bastionhost_policy" "default" {
	instance_id = local.instance_id
	policy_name = var.name
	comment     = "terraform test updated policy"
	timeouts {
		create = "10m"
		update = "10m"
		delete = "10m"
	}
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "policy_name", name),
					resource.TestCheckResourceAttr(resourceId, "comment", "terraform test updated policy"),
					resource.TestCheckResourceAttr(resourceId, "priority", "10"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

// TestAccAliCloudBastionhostPolicyTwoWriterSameName pins the two-writer
// regression of the P0 ownership review (#267965399): a second writer applying
// the same template as the first — identical explicit comment and priority in
// one variant, both fields omitted (the API assigns the same defaults) in the
// other — fails against the first writer's policy, its state stays empty of
// any policy ID, and the policy the failure reported is the first writer's
// own: the failed writer never owns it, so nothing of its teardown touches it
// and the first writer, the creator, is the one whose destroy cleans it up
// (CheckDestroy). The attribute-identical shape is the point: the two
// writers' values are indistinguishable, which is exactly why no attribute
// match — name, comment or priority, explicit or defaulted — may ever stand
// in for ownership of a policy.
func TestAccAliCloudBastionhostPolicyTwoWriterSameName(t *testing.T) {
	writer1 := "alicloud_bastionhost_policy.writer1"
	writer2 := "alicloud_bastionhost_policy.writer2"

	// checkWriterTwoAbsent proves the acceptance's core: after the failed
	// apply, the second writer's resource carries no policy ID in the state —
	// the failure reported a policy that belongs to the first writer, and a
	// destroy driven from this state cannot delete it.
	checkWriterTwoAbsent := func(s *terraform.State) error {
		if rs, ok := s.RootModule().Resources[writer2]; ok {
			return fmt.Errorf("%s is in the state with ID %q: a failed create must not write any policy ID into the state", writer2, rs.Primary.ID)
		}
		return nil
	}

	variants := []struct {
		name   string
		config string
	}{
		{"identical explicit comment and priority", `
	comment     = "two writers, one template"
	priority    = 7
`},
		{"both writers omit comment and priority", ""},
	}
	for _, variant := range variants {
		t.Run(variant.name, func(t *testing.T) {
			name := fmt.Sprintf("tf-testAccBastionhostPolicy2w%d", tfacctest.RandIntRange(10000, 999999))
			dependence := testAccBastionhostPolicyConfigDependence(name)
			policy := func(label string, dependsOnWriter1 bool) string {
				dependsOn := ""
				if dependsOnWriter1 {
					dependsOn = "\tdepends_on  = [alicloud_bastionhost_policy.writer1]\n"
				}
				return fmt.Sprintf(`
resource "alicloud_bastionhost_policy" "%s" {
	instance_id = local.instance_id
	policy_name = var.name
%s%s
}`, label, variant.config, dependsOn)
			}

			resource.Test(t, resource.TestCase{
				PreCheck: func() {
					acctest.PreCheck(t)
				},
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
				CheckDestroy:             testAccCheckBastionhostPolicyDestroy,
				Steps: []resource.TestStep{
					{
						// Both writers apply the same template. The first
						// writer's create lands; the second writer's create is
						// answered with the server's PolicyAlreadyExists
						// rejection, so the apply fails and the second writer
						// must end with no policy ID in the state.
						Config: dependence + policy("writer1", false) + policy("writer2", true),
						ExpectError: regexp.MustCompile(
							`(?i)(PolicyAlreadyExists|already exists)`),
					},
					{
						// The second writer's resource is dropped from the
						// configuration — a no-op for the state, because the
						// failed create wrote nothing there — and the first
						// writer's policy is still exactly what it created.
						Config: dependence + policy("writer1", false),
						Check: resource.ComposeTestCheckFunc(
							resource.TestMatchResourceAttr(writer1, "id", regexp.MustCompile(`^[^:]+:[^:]+$`)),
							resource.TestCheckResourceAttr(writer1, "policy_name", name),
							checkWriterTwoAbsent,
						),
					},
				},
			})
		})
	}
}

// TestAccAliCloudBastionhostPolicyShortCreateTimeoutPreExisting pins the
// QA-suggested short-create-timeout regression of the P0 ownership review
// (#267965399): a create whose timeouts.create is far too short runs against
// a same-name policy that already exists (writer1 landed first), so the
// outcome is a predictable failure either way — the server's same-name
// rejection, or the deadline abandoning the in-flight call whose listing is
// terminal with no candidates. Both routes end the apply with an error, no
// policy ID in the failed writer's state, and writer1's policy untouched: a
// policy the pre-create snapshot already held is never reported as this
// create's landing, let alone adopted, so nothing of the failed writer's
// teardown can touch it.
func TestAccAliCloudBastionhostPolicyShortCreateTimeoutPreExisting(t *testing.T) {
	writer1 := "alicloud_bastionhost_policy.writer1"
	writer2 := "alicloud_bastionhost_policy.writer2"
	name := fmt.Sprintf("tf-testAccBastionhostPolicyST%d", tfacctest.RandIntRange(10000, 999999))
	dependence := testAccBastionhostPolicyConfigDependence(name)

	// checkWriterTwoAbsent proves the acceptance's core: after the failed
	// apply, the short-timeout writer's resource carries no policy ID in the
	// state — neither a pre-existing policy's ID nor a candidate's — so a
	// destroy driven from this state cannot delete writer1's policy.
	checkWriterTwoAbsent := func(s *terraform.State) error {
		if rs, ok := s.RootModule().Resources[writer2]; ok {
			return fmt.Errorf("%s is in the state with ID %q: a failed create must not write any policy ID into the state", writer2, rs.Primary.ID)
		}
		return nil
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBastionhostPolicyDestroy,
		Steps: []resource.TestStep{
			{
				// Writer1 lands its policy first; writer2 then applies the same
				// name under a 2s create timeout — too short to absorb any
				// latency, exactly the shape that risks an abandoned in-flight
				// create.
				Config: dependence + fmt.Sprintf(`
resource "alicloud_bastionhost_policy" "writer1" {
	instance_id = local.instance_id
	policy_name = var.name
}

resource "alicloud_bastionhost_policy" "writer2" {
	instance_id = local.instance_id
	policy_name = var.name
	timeouts {
		create = "2s"
	}
	depends_on = [alicloud_bastionhost_policy.writer1]
}
`),
				ExpectError: regexp.MustCompile(
					`(?i)(PolicyAlreadyExists|already exists|context deadline exceeded)`),
			},
			{
				// The short-timeout writer is dropped from the configuration —
				// a no-op for the state, because the failed create wrote
				// nothing there — and writer1's policy is still exactly what it
				// created.
				Config: dependence + fmt.Sprintf(`
resource "alicloud_bastionhost_policy" "writer1" {
	instance_id = local.instance_id
	policy_name = var.name
}
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(writer1, "id", regexp.MustCompile(`^[^:]+:[^:]+$`)),
					resource.TestCheckResourceAttr(writer1, "policy_name", name),
					checkWriterTwoAbsent,
				),
			},
		},
	})
}

// testAccCheckBastionhostPolicyListId proves the data source lists the given
// resource's policy by its bare policy ID.
func testAccCheckBastionhostPolicyListId(dataSourceId, attribute, resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("%s not found in state", resourceId)
		}
		parts := strings.SplitN(rs.Primary.ID, ":", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid policy ID %q", rs.Primary.ID)
		}
		ds, ok := s.RootModule().Resources[dataSourceId]
		if !ok {
			return fmt.Errorf("%s not found in state", dataSourceId)
		}
		if got := ds.Primary.Attributes[attribute]; got != parts[1] {
			return fmt.Errorf("%s[%s] = %q, want the policy %q of %s", dataSourceId, attribute, got, parts[1], resourceId)
		}
		return nil
	}
}

// testAccCheckBastionhostPolicyDestroy verifies the deleted policy is gone.
// The describe goes through the same helper the resource Read uses, so a
// missing policy or a released instance reads back as a not-found error. The
// bastion host API intermittently throttles while the stack teardown is still
// in progress, which would fail the whole test even though the policy is gone,
// so throttling errors are retried a few times before the check fails.
func testAccCheckBastionhostPolicyDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_bastionhost_policy" {
			continue
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		svc := bastionhost.NewService(client)
		var err error
		for attempt := 0; ; attempt++ {
			// The tests never scope a policy to a project, so the describe
			// omits ProjectId (0).
			_, err = svc.DescribePolicy(context.Background(), rs.Primary.ID, 0)
			if err == nil || attempt == 4 || !testAccBastionhostPolicyTransientError(err) {
				break
			}
			time.Sleep(5 * time.Second)
		}
		if err != nil {
			// The not-found the delete wait confirmed reaches this check as
			// the sentinel policyDescribeOnce wraps around the classified
			// answer, which errs.NotFoundError's top-level type switch cannot
			// see through — the package's own classifier recognizes it.
			if errs.NotFoundError(err) || bastionhost.IsPolicyNotFound(err) {
				continue
			}
			return fmt.Errorf("describing policy %s failed: %s", rs.Primary.ID, err)
		}
		return fmt.Errorf("policy %s still exists", rs.Primary.ID)
	}
	return nil
}

// testAccBastionhostPolicyTransientError reports whether an error of the
// policy describe is a transient one worth retrying inside the destroy check.
func testAccBastionhostPolicyTransientError(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "Throttling") ||
		strings.Contains(msg, "ServiceUnavailable") ||
		strings.Contains(msg, "InternalError")
}
