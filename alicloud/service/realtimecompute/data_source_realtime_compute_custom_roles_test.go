package realtimecompute_test

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudRealtimeComputeCustomRoles_basic0(t *testing.T) {
	dataId := "data.alicloud_realtime_compute_custom_roles.default"
	region := "cn-hangzhou"
	if err := os.Setenv("ALICLOUD_REGION", region); err != nil {
		t.Fatalf("setting ALICLOUD_REGION failed: %s", err)
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srtcrds%d", strings.ReplaceAll(region, "-", ""), rand)
	namespace := fmt.Sprintf("tf-testacc-ds-ns-%d", rand)
	firstRole := fmt.Sprintf("tf-testacc-cr-%d-a", rand)
	secondRole := fmt.Sprintf("tf-testacc-cr-%d-b", rand)
	prefix := fmt.Sprintf("^tf-testacc-cr-%d-", rand)
	zone := realtimeComputeTestZone(region)
	fixture := testAccAliCloudRealtimeComputeVvpNamespaceMinimal0(name, namespace, zone, 8, 32, 2, 8)

	var workspaceID string
	var wantNames []string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccRealtimeComputeVvpRequireExplicitSharedNetwork(t, region, zone)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: resource.ComposeTestCheckFunc(
			testAccCheckRealtimeComputeCustomRoleDestroy,
			testAccCheckRealtimeComputeVvpNamespaceFixtureDestroy(false),
		),
		Steps: []resource.TestStep{
			{
				Config: fixture,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_realtime_compute_vvp_instance.default", "id"),
					testAccRealtimeComputeCustomRoleCaptureWorkspace(&workspaceID),
				),
			},
			{
				PreConfig: func() {
					policies := testAccRealtimeComputeCustomRolePolicies(t, region, workspaceID)
					testAccRealtimeComputeCustomRoleSetPolicyEnv(t, []string{policies[0]}, []string{})
				},
				Config: testAccAliCloudRealtimeComputeCustomRolesConfig(fixture, firstRole, secondRole, "^"+firstRole+"$"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "names.#", "1"),
					resource.TestCheckResourceAttr(dataId, "names.0", firstRole),
					resource.TestCheckResourceAttr(dataId, "roles.#", "1"),
					resource.TestCheckResourceAttr(dataId, "roles.0.role_name", firstRole),
					resource.TestCheckResourceAttr(dataId, "roles.0.description", "first role managed by the data source test"),
					resource.TestCheckResourceAttr(dataId, "roles.0.pre_defined", "false"),
					resource.TestCheckResourceAttrSet(dataId, "roles.0.created_at"),
					resource.TestCheckResourceAttrSet(dataId, "roles.0.modified_at"),
					resource.TestCheckResourceAttrPair(dataId, "roles.0.role_id", "alicloud_realtime_compute_custom_role.a", "role_id"),
				),
			},
			{
				Config: testAccAliCloudRealtimeComputeCustomRolesConfig(fixture, firstRole, secondRole, "^"+secondRole+"$"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "names.#", "1"),
					resource.TestCheckResourceAttr(dataId, "names.0", secondRole),
					resource.TestCheckResourceAttrPair(dataId, "roles.0.role_id", "alicloud_realtime_compute_custom_role.b", "role_id"),
				),
			},
			{
				Config: testAccAliCloudRealtimeComputeCustomRolesConfig(fixture, firstRole, secondRole, "^no-such-role$"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "names.#", "0"),
					resource.TestCheckResourceAttr(dataId, "roles.#", "0"),
				),
			},
			{
				PreConfig: func() {
					wantNames = []string{firstRole, secondRole}
				},
				Config: testAccAliCloudRealtimeComputeCustomRolesConfig(fixture, firstRole, secondRole, prefix),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "names.#", "2"),
					resource.TestCheckResourceAttr(dataId, "roles.#", "2"),
					testAccRealtimeComputeCustomRolesCheckNames(dataId, &wantNames),
				),
			},
			{
				// Without name_regex the collection is not filtered; the namespace may also hold
				// predefined roles, so only the created roles are asserted to be present.
				PreConfig: func() {
					wantNames = []string{firstRole, secondRole}
				},
				Config: testAccAliCloudRealtimeComputeCustomRolesConfig(fixture, firstRole, secondRole, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccRealtimeComputeCustomRolesCheckContains(dataId, &wantNames),
				),
			},
		},
	})
}

func testAccAliCloudRealtimeComputeCustomRolesConfig(fixture, firstRole, secondRole, nameRegex string) string {
	regexLine := ""
	if nameRegex != "" {
		regexLine = fmt.Sprintf("  name_regex = %q\n", nameRegex)
	}
	return fixture + fmt.Sprintf(`

variable "custom_role_policy_ids" {
  type = set(string)
}

variable "custom_role_denied_policy_ids" {
  type = set(string)
}

resource "alicloud_realtime_compute_custom_role" "a" {
  workspace         = alicloud_realtime_compute_vvp_instance.default.resource_id
  namespace         = alicloud_realtime_compute_vvp_namespace.default.namespace
  role_name         = %q
  description       = "first role managed by the data source test"
  policy_ids        = var.custom_role_policy_ids
  denied_policy_ids = var.custom_role_denied_policy_ids
}

resource "alicloud_realtime_compute_custom_role" "b" {
  workspace         = alicloud_realtime_compute_vvp_instance.default.resource_id
  namespace         = alicloud_realtime_compute_vvp_namespace.default.namespace
  role_name         = %q
  description       = "second role managed by the data source test"
  policy_ids        = var.custom_role_policy_ids
  denied_policy_ids = var.custom_role_denied_policy_ids
}

data "alicloud_realtime_compute_custom_roles" "default" {
  workspace = alicloud_realtime_compute_vvp_instance.default.resource_id
  namespace = alicloud_realtime_compute_vvp_namespace.default.namespace
%s
  depends_on = [
    alicloud_realtime_compute_custom_role.a,
    alicloud_realtime_compute_custom_role.b,
  ]
}
`, firstRole, secondRole, regexLine)
}

// testAccRealtimeComputeCustomRolesCheckContains asserts an unfiltered collection still carries the
// created roles without assuming that they are the only members.
func testAccRealtimeComputeCustomRolesCheckContains(dataId string, want *[]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[dataId]
		if !ok {
			return fmt.Errorf("cannot find %s in state", dataId)
		}
		count, err := strconv.Atoi(rs.Primary.Attributes["names.#"])
		if err != nil {
			return fmt.Errorf("reading names.# failed: %s", err)
		}
		found := make(map[string]bool, len(*want))
		for index := 0; index < count; index++ {
			name := rs.Primary.Attributes[fmt.Sprintf("names.%d", index)]
			for _, wanted := range *want {
				if name == wanted {
					found[wanted] = true
				}
			}
		}
		for _, wanted := range *want {
			if !found[wanted] {
				return fmt.Errorf("the unfiltered collection does not contain the role %q", wanted)
			}
		}
		return nil
	}
}

// testAccRealtimeComputeCustomRolesCheckNames asserts the filtered collection contains exactly the
// wanted role names, independent of the order the API returns them in.
func testAccRealtimeComputeCustomRolesCheckNames(dataId string, want *[]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[dataId]
		if !ok {
			return fmt.Errorf("cannot find %s in state", dataId)
		}
		count, err := strconv.Atoi(rs.Primary.Attributes["names.#"])
		if err != nil {
			return fmt.Errorf("reading names.# failed: %s", err)
		}
		if count != len(*want) {
			return fmt.Errorf("names.# = %d, expected %d", count, len(*want))
		}
		remaining := make(map[string]int, len(*want))
		for _, name := range *want {
			remaining[name]++
		}
		for index := 0; index < count; index++ {
			name := rs.Primary.Attributes[fmt.Sprintf("names.%d", index)]
			remaining[name]--
		}
		for name, left := range remaining {
			if left != 0 {
				return fmt.Errorf("the result does not contain the expected role %q", name)
			}
		}
		return nil
	}
}
