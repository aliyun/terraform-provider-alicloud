package realtimecompute_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/realtimecompute"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// TestAccAliCloudRealtimeComputeCustomRole_basic0 merges the basic and complete scenarios: every
// configurable attribute is either required or carries a provider default, so the first role step
// already exercises the full configurable surface and the later steps cover the updates.
func TestAccAliCloudRealtimeComputeCustomRole_basic0(t *testing.T) {
	resourceId := "alicloud_realtime_compute_custom_role.default"
	// Pin Hangzhou: it is the region the product's own VvpInstance test targets and where the
	// parent workspace provisioning is known to work.
	region := "cn-hangzhou"
	if err := os.Setenv("ALICLOUD_REGION", region); err != nil {
		t.Fatalf("setting ALICLOUD_REGION failed: %s", err)
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	// Workspace and namespace names, and the OSS bucket derived from them, only accept lowercase
	// letters, digits and hyphens.
	name := fmt.Sprintf("tf-testacc%srtccr%d", strings.ReplaceAll(region, "-", ""), rand)
	namespace := fmt.Sprintf("tf-testacc-ns-%d", rand)
	roleName := fmt.Sprintf("tf-testacc-role-%d", rand)
	renamedRole := fmt.Sprintf("tf-testacc-role-new-%d", rand)
	createdDescription := "created by the acceptance test"
	updatedDescription := "updated by the acceptance test"
	zone := realtimeComputeTestZone(region)
	fixture := testAccAliCloudRealtimeComputeVvpNamespaceMinimal0(name, namespace, zone, 8, 32, 2, 8)

	var workspaceID string
	var policies []string
	var granted []string
	var denied []string
	var firstRoleID string

	setPolicies := func(grants, denials []string) {
		granted = grants
		denied = denials
		testAccRealtimeComputeCustomRoleSetPolicyEnv(t, granted, denied)
	}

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
				// The parent workspace and namespace come first; the later steps add the role on top.
				Config: fixture,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_realtime_compute_vvp_instance.default", "id"),
					testAccRealtimeComputeCustomRoleCaptureWorkspace(&workspaceID),
				),
			},
			{
				PreConfig: func() {
					policies = testAccRealtimeComputeCustomRolePolicies(t, region, workspaceID)
					if len(policies) > 1 {
						setPolicies([]string{policies[0], policies[1]}, []string{})
					} else {
						setPolicies([]string{policies[0]}, []string{})
					}
				},
				Config: testAccAliCloudRealtimeComputeCustomRoleConfig(fixture, roleName, createdDescription),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "role_id"),
					resource.TestCheckResourceAttr(resourceId, "role_name", roleName),
					resource.TestCheckResourceAttr(resourceId, "description", createdDescription),
					resource.TestCheckResourceAttrPair(resourceId, "workspace", "alicloud_realtime_compute_vvp_instance.default", "resource_id"),
					resource.TestCheckResourceAttrPair(resourceId, "namespace", "alicloud_realtime_compute_vvp_namespace.default", "namespace"),
					resource.TestCheckResourceAttrSet(resourceId, "created_at"),
					resource.TestCheckResourceAttrSet(resourceId, "modified_at"),
					testAccRealtimeComputeCustomRoleCheckPolicySets(resourceId, &granted, &denied),
					testAccRealtimeComputeCustomRoleCheckDeniedPolicies(resourceId, &denied),
					testAccRealtimeComputeCustomRoleCheckDirectPolicies(resourceId, &granted),
					resource.TestCheckResourceAttr(resourceId, "pre_defined", "false"),
					testAccRealtimeComputeCustomRoleCaptureRoleID(&firstRoleID),
					resource.TestCheckResourceAttr("data.alicloud_realtime_compute_custom_roles.default", "names.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_realtime_compute_custom_roles.default", "names.0", roleName),
					resource.TestCheckResourceAttr("data.alicloud_realtime_compute_custom_roles.default", "roles.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_realtime_compute_custom_roles.default", "roles.0.role_name", roleName),
					resource.TestCheckResourceAttrPair("data.alicloud_realtime_compute_custom_roles.default", "roles.0.role_id", resourceId, "role_id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				PreConfig: func() {
					switch {
					case len(policies) > 2:
						// Change the grant set and deny a policy that is not granted, so the
						// in-place policy/denial update is exercised without a grant/deny conflict.
						setPolicies([]string{policies[1], policies[2]}, []string{policies[0]})
					case len(policies) > 1:
						// Two policies: change the grant and deny the other one.
						setPolicies([]string{policies[1]}, []string{policies[0]})
					default:
						// Only one policy is available: keep the direct grant and exercise the
						// description change; the policy/denial update stays unverified.
						setPolicies([]string{policies[0]}, []string{})
					}
				},
				Config: testAccAliCloudRealtimeComputeCustomRoleConfig(fixture, roleName, updatedDescription),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", updatedDescription),
					testAccRealtimeComputeCustomRoleCheckPolicySets(resourceId, &granted, &denied),
					testAccRealtimeComputeCustomRoleCheckDeniedPolicies(resourceId, &denied),
					testAccRealtimeComputeCustomRoleCheckDirectPolicies(resourceId, &granted),
					testAccRealtimeComputeCustomRoleCheckRoleIDUnchanged(resourceId, &firstRoleID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				PreConfig: func() {
					if len(policies) > 1 {
						setPolicies([]string{policies[0], policies[1]}, []string{})
					} else {
						setPolicies([]string{policies[0]}, []string{})
					}
				},
				Config: testAccAliCloudRealtimeComputeCustomRoleConfig(fixture, roleName, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", ""),
					testAccRealtimeComputeCustomRoleCheckPolicySets(resourceId, &granted, &denied),
					testAccRealtimeComputeCustomRoleCheckDeniedPolicies(resourceId, &denied),
					testAccRealtimeComputeCustomRoleCheckDirectPolicies(resourceId, &granted),
					testAccRealtimeComputeCustomRoleCheckRoleIDUnchanged(resourceId, &firstRoleID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// role_name is immutable; changing it replaces the role and removes the old one.
				PreConfig: func() {
					if len(policies) > 1 {
						setPolicies([]string{policies[0], policies[1]}, []string{})
					} else {
						setPolicies([]string{policies[0]}, []string{})
					}
				},
				Config: testAccAliCloudRealtimeComputeCustomRoleConfig(fixture, renamedRole, updatedDescription),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "role_name", renamedRole),
					resource.TestCheckResourceAttr(resourceId, "description", updatedDescription),
					testAccRealtimeComputeCustomRoleCheckPolicySets(resourceId, &granted, &denied),
					testAccRealtimeComputeCustomRoleCheckDeniedPolicies(resourceId, &denied),
					testAccRealtimeComputeCustomRoleCheckDirectPolicies(resourceId, &granted),
					testAccRealtimeComputeCustomRoleReplaced(resourceId, &firstRoleID),
					resource.TestCheckResourceAttr("data.alicloud_realtime_compute_custom_roles.default", "names.0", renamedRole),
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

// testAccRealtimeComputeCustomRolePolicies reads the workspace policy catalogue so the test can
// grant real policy IDs instead of hard-coded placeholders.
func testAccRealtimeComputeCustomRolePolicies(t *testing.T, region, workspace string) []string {
	t.Helper()
	client, err := testAccRealtimeComputeVvpSharedNetworkClient(context.Background(), region)
	if err != nil {
		t.Fatalf("configuring the provider for the policy lookup failed: %s", err)
	}
	header := map[string]*string{"workspace": helper.StringPointer(workspace)}
	response, err := client.RoaGetNoRetry("ververica", "2022-07-18", "/gateway/v2/rbac/policies", nil, header, nil)
	if err != nil {
		t.Fatalf("ListPolicies failed: %s", err)
	}
	if success, ok := response["success"].(bool); ok && !success {
		t.Fatalf("ListPolicies reported failure: %v", response)
	}
	raw, ok := response["data"].([]interface{})
	if !ok {
		t.Fatalf("ListPolicies data has unexpected shape %T", response["data"])
	}
	ids := make([]string, 0, len(raw))
	seen := make(map[string]struct{}, len(raw))
	for index, row := range raw {
		object, ok := row.(map[string]interface{})
		if !ok {
			t.Fatalf("ListPolicies row %d has unexpected type %T", index, row)
		}
		if state, ok := object["state"].(string); ok && state != "" && state != "ENABLE" {
			continue
		}
		policyID, _ := object["policyId"].(string)
		if policyID == "" {
			continue
		}
		if _, duplicate := seen[policyID]; duplicate {
			continue
		}
		seen[policyID] = struct{}{}
		ids = append(ids, policyID)
	}
	if len(ids) == 0 {
		t.Fatal("ListPolicies returned no enabled policy IDs; the acceptance test cannot create a role")
	}
	return ids
}

func testAccRealtimeComputeCustomRoleSetPolicyEnv(t *testing.T, granted, denied []string) {
	t.Helper()
	grantedJSON, err := json.Marshal(granted)
	if err != nil {
		t.Fatalf("encoding granted policy ids failed: %s", err)
	}
	deniedJSON, err := json.Marshal(denied)
	if err != nil {
		t.Fatalf("encoding denied policy ids failed: %s", err)
	}
	t.Setenv("TF_VAR_custom_role_policy_ids", string(grantedJSON))
	t.Setenv("TF_VAR_custom_role_denied_policy_ids", string(deniedJSON))
}

func testAccAliCloudRealtimeComputeCustomRoleConfig(fixture, roleName, description string) string {
	return fixture + fmt.Sprintf(`

variable "custom_role_policy_ids" {
  type = set(string)
}

variable "custom_role_denied_policy_ids" {
  type = set(string)
}

resource "alicloud_realtime_compute_custom_role" "default" {
  workspace         = alicloud_realtime_compute_vvp_instance.default.resource_id
  namespace         = alicloud_realtime_compute_vvp_namespace.default.namespace
  role_name         = %q
  description       = %q
  policy_ids        = var.custom_role_policy_ids
  denied_policy_ids = var.custom_role_denied_policy_ids
}

data "alicloud_realtime_compute_custom_roles" "default" {
  workspace = alicloud_realtime_compute_vvp_instance.default.resource_id
  namespace = alicloud_realtime_compute_vvp_namespace.default.namespace
  name_regex  = "^%s$"

  depends_on = [alicloud_realtime_compute_custom_role.default]
}
`, roleName, description, roleName)
}

func testAccRealtimeComputeCustomRoleCheckPolicySets(roleID string, granted, denied *[]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[roleID]
		if !ok {
			return fmt.Errorf("cannot find %s in state", roleID)
		}
		if err := testAccRealtimeComputeCustomRoleCheckStringCollection(rs, "policy_ids", *granted); err != nil {
			return err
		}
		return testAccRealtimeComputeCustomRoleCheckStringCollection(rs, "denied_policy_ids", *denied)
	}
}

// testAccRealtimeComputeCustomRoleCheckStringCollection compares a set-typed attribute with the
// wanted members. Terraform stores a primitive set as <prefix>.# and <prefix>.<hash>, so the values
// are collected by prefix instead of by position.
func testAccRealtimeComputeCustomRoleCheckStringCollection(rs *terraform.ResourceState, prefix string, want []string) error {
	count, err := strconv.Atoi(rs.Primary.Attributes[prefix+".#"])
	if err != nil {
		return fmt.Errorf("reading %s.# failed: %s", prefix, err)
	}
	if count != len(want) {
		return fmt.Errorf("%s.# = %d, expected %d", prefix, count, len(want))
	}
	got := make([]string, 0, count)
	for key, value := range rs.Primary.Attributes {
		if key == prefix+".#" || !strings.HasPrefix(key, prefix+".") {
			continue
		}
		if strings.Contains(strings.TrimPrefix(key, prefix+"."), ".") {
			continue
		}
		got = append(got, value)
	}
	if !testAccRealtimeComputeCustomRoleSameSet(got, want) {
		return fmt.Errorf("%s = %v, expected the members %v", prefix, got, want)
	}
	return nil
}

func testAccRealtimeComputeCustomRoleSameSet(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	seen := make(map[string]int, len(left))
	for _, value := range left {
		seen[value]++
	}
	for _, value := range right {
		if seen[value] == 0 {
			return false
		}
		seen[value]--
	}
	return true
}

// testAccRealtimeComputeCustomRoleCheckDirectPolicies asserts every planned direct grant appears in
// the effective policy view with source DIRECT, instead of only checking that it is present.
func testAccRealtimeComputeCustomRoleCheckDirectPolicies(roleID string, granted *[]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[roleID]
		if !ok {
			return fmt.Errorf("cannot find %s in state", roleID)
		}
		count, err := strconv.Atoi(rs.Primary.Attributes["policies.#"])
		if err != nil {
			return fmt.Errorf("reading policies.# failed: %s", err)
		}
		for _, policyID := range *granted {
			found := false
			for index := 0; index < count; index++ {
				if rs.Primary.Attributes[fmt.Sprintf("policies.%d.policy_id", index)] == policyID &&
					rs.Primary.Attributes[fmt.Sprintf("policies.%d.source", index)] == "DIRECT" {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("the effective policies do not contain %s with source DIRECT", policyID)
			}
		}
		return nil
	}
}

func testAccRealtimeComputeCustomRoleCheckDeniedPolicies(roleID string, denied *[]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[roleID]
		if !ok {
			return fmt.Errorf("cannot find %s in state", roleID)
		}
		count, err := strconv.Atoi(rs.Primary.Attributes["denied_policies.#"])
		if err != nil {
			return fmt.Errorf("reading denied_policies.# failed: %s", err)
		}
		if count != len(*denied) {
			return fmt.Errorf("denied_policies.# = %d, expected %d", count, len(*denied))
		}
		want := make(map[string]struct{}, len(*denied))
		for _, policyID := range *denied {
			want[policyID] = struct{}{}
		}
		for index := 0; index < count; index++ {
			policyID := rs.Primary.Attributes[fmt.Sprintf("denied_policies.%d.policy_id", index)]
			if _, ok := want[policyID]; !ok {
				return fmt.Errorf("denied_policies contains the unexpected policy %s", policyID)
			}
		}
		return nil
	}
}

func testAccRealtimeComputeCustomRoleCaptureWorkspace(target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["alicloud_realtime_compute_vvp_instance.default"]
		if !ok {
			return fmt.Errorf("cannot find alicloud_realtime_compute_vvp_instance.default in state")
		}
		*target = rs.Primary.Attributes["resource_id"]
		if *target == "" {
			return fmt.Errorf("the Realtime Compute workspace has no resource_id")
		}
		return nil
	}
}

func testAccRealtimeComputeCustomRoleCaptureRoleID(target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["alicloud_realtime_compute_custom_role.default"]
		if !ok {
			return fmt.Errorf("cannot find alicloud_realtime_compute_custom_role.default in state")
		}
		*target = rs.Primary.Attributes["role_id"]
		if *target == "" {
			return fmt.Errorf("the custom role has no role_id")
		}
		return nil
	}
}

func testAccRealtimeComputeCustomRoleCheckRoleIDUnchanged(roleID string, captured *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[roleID]
		if !ok {
			return fmt.Errorf("cannot find %s in state", roleID)
		}
		if got := rs.Primary.Attributes["role_id"]; got != *captured {
			return fmt.Errorf("role_id changed from %q to %q after an in-place update", *captured, got)
		}
		return nil
	}
}

// testAccRealtimeComputeCustomRoleReplaced proves the rename produced a new role and removed the old
// one, instead of silently keeping the previous role in the namespace.
func testAccRealtimeComputeCustomRoleReplaced(roleID string, previousRoleID *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[roleID]
		if !ok {
			return fmt.Errorf("cannot find %s in state", roleID)
		}
		currentRoleID := rs.Primary.Attributes["role_id"]
		if currentRoleID == *previousRoleID {
			return fmt.Errorf("role_id stayed %q after the role name changed", currentRoleID)
		}
		workspace := rs.Primary.Attributes["workspace"]
		namespace := rs.Primary.Attributes["namespace"]
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		oldID := fmt.Sprintf("%s:%s:%s", workspace, namespace, *previousRoleID)
		object, err := realtimecompute.DescribeRealtimeComputeCustomRole(client, oldID)
		if err != nil {
			return fmt.Errorf("checking the replaced role %s failed: %s", oldID, err)
		}
		if object != nil {
			return fmt.Errorf("the replaced role %s still exists", oldID)
		}
		*previousRoleID = currentRoleID
		return nil
	}
}

func testAccCheckRealtimeComputeCustomRoleDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_realtime_compute_custom_role" {
			continue
		}
		object, err := realtimecompute.DescribeRealtimeComputeCustomRole(client, rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("describing the destroyed role %s failed: %s", rs.Primary.ID, err)
		}
		if object != nil {
			return fmt.Errorf("the custom role %s still exists after destroy", rs.Primary.ID)
		}
	}
	return nil
}
