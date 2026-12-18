package sandbox_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/sandbox"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	sdkschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func TestAccAliCloudSandboxTeam_basic(t *testing.T) {
	resourceId := "alicloud_sandbox_team.default"
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc-sbx-team-%d", rand)
	// No step configures resource_group_id: the attribute is
	// Optional+Computed, so with stringplanmodifier.UseStateForUnknown the
	// omitted attribute plans state and every update below must stay in
	// place. teamIdStable pins the create-step team_id and fails any later
	// step that silently replaced the team.
	createdTeamID := ""
	teamIDStable := func(value string) error {
		if createdTeamID == "" {
			createdTeamID = value
			return nil
		}
		if value != createdTeamID {
			return fmt.Errorf("team was replaced instead of updated in place: got %s, created %s", value, createdTeamID)
		}
		return nil
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSandboxTeamDestroy,
		Steps: []resource.TestStep{
			{
				// Explicit empty description on create: the create response
				// echoes a present empty string, which must land in state as ""
				// to match the planned value. Mapping it to null failed apply
				// with "Provider produced inconsistent result after apply".
				// This path is deliberately separate from the omitted-field
				// clear step below: description="" and omitting description
				// plan differently ("" vs null) and must both converge.
				Config: testAccSandboxTeamConfigExplicitEmpty(region, name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSandboxTeamExists(resourceId),
					resource.TestCheckResourceAttrSet(resourceId, "team_id"),
					resource.TestCheckResourceAttrWith(resourceId, "team_id", teamIDStable),
					resource.TestCheckResourceAttr(resourceId, "team_name", name),
					resource.TestCheckResourceAttr(resourceId, "plan", "eco"),
					resource.TestCheckResourceAttr(resourceId, "description", ""),
					resource.TestCheckResourceAttr(resourceId, "status", "active"),
					resource.TestCheckResourceAttrSet(resourceId, "created_time"),
					resource.TestCheckResourceAttrSet(resourceId, "user_id"),
				),
			},
			{
				// Import starts from a null description, so the imported state
				// reads the server's present empty string back as null while
				// the pre-import state holds an explicit "". An Optional
				// (non-Computed) attribute cannot distinguish a server-side
				// empty string from unset, so description is excluded from
				// import verification here.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"description"},
			},
			{
				Config: testAccSandboxTeamConfigBasic(region, name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSandboxTeamExists(resourceId),
					resource.TestCheckResourceAttrWith(resourceId, "team_id", teamIDStable),
					resource.TestCheckResourceAttr(resourceId, "team_name", name),
					resource.TestCheckResourceAttr(resourceId, "plan", "eco"),
					resource.TestCheckResourceAttr(resourceId, "description", "managed by terraform"),
					resource.TestCheckResourceAttr(resourceId, "status", "active"),
					resource.TestCheckResourceAttrSet(resourceId, "created_time"),
					resource.TestCheckResourceAttrSet(resourceId, "user_id"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccSandboxTeamConfigUpdate(region, name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSandboxTeamExists(resourceId),
					resource.TestCheckResourceAttrWith(resourceId, "team_id", teamIDStable),
					resource.TestCheckResourceAttr(resourceId, "description", "updated description"),
					resource.TestCheckResourceAttr(resourceId, "plan", "std"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// Dropping description must clear it server-side: UpdateTeam is a
				// patch, so the provider sends an explicit empty string. The
				// implicit post-apply plan check proves the removal converges
				// without a permanent diff.
				Config: testAccSandboxTeamConfigCleared(region, name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSandboxTeamExists(resourceId),
					resource.TestCheckResourceAttrWith(resourceId, "team_id", teamIDStable),
					resource.TestCheckResourceAttr(resourceId, "plan", "eco"),
					resource.TestCheckNoResourceAttr(resourceId, "description"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccSandboxTeamConfigBasic(region, name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSandboxTeamExists(resourceId),
					resource.TestCheckResourceAttrWith(resourceId, "team_id", teamIDStable),
					resource.TestCheckResourceAttr(resourceId, "plan", "eco"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// Non-empty -> explicit "" update: UpdateTeam sends
				// description="" and the echoed present empty string must land
				// in state as "" to match the plan (same failure class as the
				// create step with description=""). Separate from the omitted
				// clear step: that path plans null and converges to null.
				Config: testAccSandboxTeamConfigExplicitEmpty(region, name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSandboxTeamExists(resourceId),
					resource.TestCheckResourceAttrWith(resourceId, "team_id", teamIDStable),
					resource.TestCheckResourceAttr(resourceId, "plan", "eco"),
					resource.TestCheckResourceAttr(resourceId, "description", ""),
				),
			},
			{
				// See the import step after the description="" create: the
				// imported null description cannot match the explicit "" state.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"description"},
			},
		},
	})
}

// TestAccAliCloudSandboxTeam_complete drives the full-attribute lifecycle:
// every settable attribute carries a real value on create, including a
// concrete resource_group_id sourced from the resource manager resource
// groups data source. The pair check asserts the configured group is accepted
// and read back into state, and the import steps verify state convergence at
// each stage. The rejection step exercises the documented rejection of a plan
// outside the eco/std/pro/ent contract; a valid closing step follows it so the
// post-test destroy runs against a schema-valid config — the framework's
// destroy reuses the last step's config, which would otherwise fail plan
// validation on the rejected value and leak the team into the account quota.
func TestAccAliCloudSandboxTeam_complete(t *testing.T) {
	resourceId := "alicloud_sandbox_team.default"
	rgDataSourceId := "data.alicloud_resource_manager_resource_groups.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc-sbx-teamc-%d", rand)
	// resource_group_id carries a real value here, so the team_id stability
	// check additionally proves that the repeated identical data source value
	// does not trigger the attribute's RequiresReplace modifier.
	createdTeamID := ""
	teamIDStable := func(value string) error {
		if createdTeamID == "" {
			createdTeamID = value
			return nil
		}
		if value != createdTeamID {
			return fmt.Errorf("team was replaced instead of updated in place: got %s, created %s", value, createdTeamID)
		}
		return nil
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSandboxTeamDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccSandboxTeamConfigComplete(name, "managed by terraform", "eco"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSandboxTeamExists(resourceId),
					resource.TestCheckResourceAttrSet(resourceId, "team_id"),
					resource.TestCheckResourceAttrWith(resourceId, "team_id", teamIDStable),
					resource.TestCheckResourceAttr(resourceId, "team_name", name),
					resource.TestCheckResourceAttr(resourceId, "plan", "eco"),
					resource.TestCheckResourceAttr(resourceId, "description", "managed by terraform"),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", rgDataSourceId, "ids.1"),
					resource.TestCheckResourceAttr(resourceId, "status", "active"),
					resource.TestCheckResourceAttrSet(resourceId, "created_time"),
					resource.TestCheckResourceAttrSet(resourceId, "user_id"),
					resource.TestCheckResourceAttrSet(resourceId, "read_only"),
					resource.TestCheckResourceAttrSet(resourceId, "allow_update_team_name"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// In-place update while the config keeps referencing the same
				// resource group: the plan and description change without a
				// resource_group_id replacement.
				Config: testAccSandboxTeamConfigComplete(name, "updated description", "std"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSandboxTeamExists(resourceId),
					resource.TestCheckResourceAttrWith(resourceId, "team_id", teamIDStable),
					resource.TestCheckResourceAttr(resourceId, "plan", "std"),
					resource.TestCheckResourceAttr(resourceId, "description", "updated description"),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", rgDataSourceId, "ids.1"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// Rejection: a plan outside the documented eco/std/pro/ent
				// contract fails schema validation without reaching the API.
				Config:      testAccSandboxTeamConfigComplete(name, "updated description", "invalid-plan"),
				ExpectError: regexp.MustCompile(`value must be one of`),
			},
			{
				// Closing step: restore a valid config so the post-test destroy
				// runs against a schema-valid plan — the framework reuses the
				// last step's config for destroy, and the rejected value above
				// would fail the destroy-time validation and leak the team.
				Config: testAccSandboxTeamConfigComplete(name, "final description", "pro"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSandboxTeamExists(resourceId),
					resource.TestCheckResourceAttrWith(resourceId, "team_id", teamIDStable),
					resource.TestCheckResourceAttr(resourceId, "plan", "pro"),
					resource.TestCheckResourceAttr(resourceId, "description", "final description"),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", rgDataSourceId, "ids.1"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

// TestAccAliCloudSandboxTeam_teamNameUpdate exercises the team_name update
// path. Per the E2BTeam contract the read-only allow_update_team_name flag
// governs renames and it is the default team that does not allow renaming, so
// a freshly created (non-default) team is renamed in place; the team_id
// stability check pins the in-place property.
func TestAccAliCloudSandboxTeam_teamNameUpdate(t *testing.T) {
	resourceId := "alicloud_sandbox_team.default"
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc-sbx-teamrn-%d", rand)
	// UpdateTeam validates teamName values beyond the declared contract: a
	// 35-char rename target is rejected with InvalidParameter.TeamName while
	// create accepts 27-char names and an in-place rename to a short name
	// succeeds. Neither the API metadata nor the product docs declare the
	// length rule, so keep the rename target in the proven-accepted length
	// class instead of appending a suffix to the already-long created name.
	renamed := fmt.Sprintf("tf-sbx-rn2-%d", rand)
	createdTeamID := ""
	teamIDStable := func(value string) error {
		if createdTeamID == "" {
			createdTeamID = value
			return nil
		}
		if value != createdTeamID {
			return fmt.Errorf("team was replaced instead of updated in place: got %s, created %s", value, createdTeamID)
		}
		return nil
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSandboxTeamDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccSandboxTeamConfigBasic(region, name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSandboxTeamExists(resourceId),
					resource.TestCheckResourceAttrSet(resourceId, "team_id"),
					resource.TestCheckResourceAttrWith(resourceId, "team_id", teamIDStable),
					resource.TestCheckResourceAttr(resourceId, "team_name", name),
				),
			},
			{
				Config: testAccSandboxTeamConfigBasic(region, renamed),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSandboxTeamExists(resourceId),
					resource.TestCheckResourceAttrWith(resourceId, "team_id", teamIDStable),
					resource.TestCheckResourceAttr(resourceId, "team_name", renamed),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

func testAccSandboxTeamConfigBasic(region, name string) string {
	return fmt.Sprintf(`
variable "region" {
  default = "%s"
}

resource "alicloud_sandbox_team" "default" {
  team_name    = "%s"
  plan         = "eco"
  description  = "managed by terraform"
}
`, region, name)
}

// testAccSandboxTeamConfigCleared is the basic config with the description
// attribute removed: it drives the UpdateTeam clear path (plan null while the
// prior state carries a description).
func testAccSandboxTeamConfigCleared(region, name string) string {
	return fmt.Sprintf(`
variable "region" {
  default = "%s"
}

resource "alicloud_sandbox_team" "default" {
  team_name    = "%s"
  plan         = "eco"
}
`, region, name)
}

// testAccSandboxTeamConfigExplicitEmpty is the basic config with an explicit
// empty description. It plans description="" (unlike the omitted-field
// ConfigCleared, which plans null) and drives both the create-time echo of a
// present empty string and the non-empty -> "" update, which must keep state
// at "" to match the plan instead of nulling it.
func testAccSandboxTeamConfigExplicitEmpty(region, name string) string {
	return fmt.Sprintf(`
variable "region" {
  default = "%s"
}

resource "alicloud_sandbox_team" "default" {
  team_name    = "%s"
  plan         = "eco"
  description  = ""
}
`, region, name)
}

func testAccSandboxTeamConfigUpdate(region, name string) string {
	return fmt.Sprintf(`
variable "region" {
  default = "%s"
}

resource "alicloud_sandbox_team" "default" {
  team_name    = "%s"
  plan         = "std"
  description  = "updated description"
}
`, region, name)
}

// testAccSandboxTeamConfigComplete is the full-attribute config: every settable
// attribute carries a real value and resource_group_id is sourced from the
// resource manager resource groups data source so the attribute exercises a
// concrete group instead of the account default.
func testAccSandboxTeamConfigComplete(name, description, plan string) string {
	return fmt.Sprintf(`
data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_sandbox_team" "default" {
  team_name         = "%s"
  plan              = "%s"
  description       = "%s"
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.1
}
`, name, plan, description)
}

func testAccCheckSandboxTeamExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("not found: %s", resourceName)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("sandbox team id is empty")
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		_, err := sandbox.NewService(client).DescribeTeam(context.Background(), rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				return fmt.Errorf("sandbox team %s does not exist", rs.Primary.ID)
			}
			return fmt.Errorf("describing sandbox team %s failed: %s", rs.Primary.ID, err)
		}
		return nil
	}
}

func testAccCheckSandboxTeamDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_sandbox_team" {
			continue
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		_, err := sandbox.NewService(client).DescribeTeam(context.Background(), rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("describing sandbox team %s failed: %s", rs.Primary.ID, err)
		}
		return fmt.Errorf("sandbox team %s still exists", rs.Primary.ID)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Unit coverage (merged from resource_sandbox_team_unit_test.go to satisfy the
// companion-test layout; see scripts/ci/provider-layout.md LAYOUT002).
// ---------------------------------------------------------------------------

// Unit coverage for the fixed team lifecycle contracts (QA verification of
// MR !31031379, task 88660408):
//
//  1. Service.DeleteTeam poll: a GET that still returns the team with an
//     unknown/missing status (or a 200 envelope without the team payload)
//     surfaces a "delete result is uncertain" error instead of nil, so
//     Terraform keeps the resource in state instead of forgetting it.
//  2. Service.CreateTeam: a success envelope without a team payload (or a
//     team object without teamID) surfaces an error with terraform import
//     guidance instead of returning an identity-less object.
//  3. Non-idempotent Create: the budget-expiry late-success path tells the
//     user the result is uncertain and points at terraform import, matching
//     the in-repo ESA site_delivery_task standard.
//
// The HTTP mock reproduces the Sandbox ROA contract (path-style
// /pop/2026-08-20/teams[/{teamID}], {code,message,requestId,<payload>}
// envelope, success = code "200"). Green controls are asserted alongside the
// fixed drift scenarios so the harness itself is falsified on every run. The
// core-level cases drive the real Terraform CLI through the muxed
// SDKv2+Framework provider, matching the ESA site_delivery_task precedent.
const (
	sandboxUnitTeamID   = "team-unit-1"
	sandboxUnitTeamName = "tf-unit-sbx-team"
)

// uncertainImportGuidance is the in-repo standard shape for errors after a
// non-idempotent write whose outcome the provider cannot observe: the result
// must be called uncertain and terraform import must be suggested (see the
// ESA site_delivery_task resource for the same contract). Every phrase
// matches with flexible whitespace because the Terraform CLI wraps provider
// error messages across lines.
var uncertainImportGuidance = regexp.MustCompile(`(?s)result\s+is\s+uncertain.*terraform\s+import`)

// sandboxTeamMockClient builds a real connectivity.AliyunClient whose ROA
// requests for product "sandbox" are served by the given httptest handler.
func sandboxTeamMockClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("unit-test-access-key").SetAccessKeySecret("unit-test-secret-key"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := &sync.Map{}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	endpoints.Store("sandbox", endpoint)
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	config := &config.Config{
		AccessKey: "unit-test-access-key", SecretKey: "unit-test-secret-key", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: &sync.Map{}, SkipRegionValidation: true,
		ClientReadTimeout: 20000, ClientConnectTimeout: 5000,
	}
	client, err := tfclient.NewClient(config)
	if err != nil {
		t.Fatalf("building the local sandbox client failed: %s", err)
	}
	return client
}

func sandboxWriteJSON(t *testing.T, w http.ResponseWriter, status int, body map[string]interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Errorf("encoding mock response failed: %s", err)
	}
}

// sandboxEnvelope builds a success envelope: code "200" plus the payload keys.
func sandboxEnvelope(payload map[string]interface{}) map[string]interface{} {
	env := map[string]interface{}{"code": "200", "requestId": "unit-test-request-id"}
	for k, v := range payload {
		env[k] = v
	}
	return env
}

func sandboxErrorEnvelope(code string) map[string]interface{} {
	return map[string]interface{}{"code": code, "message": code, "requestId": "unit-test-request-id"}
}

// sandboxTeamObject is the server-side E2BTeam object as the Sandbox API
// returns it. withStatus=false models a team payload that carries no status
// field (the contract-drift shape the delete poll must reject).
func sandboxTeamObject(teamID string, status string, withStatus bool) map[string]interface{} {
	team := map[string]interface{}{
		"teamID": teamID, "teamName": sandboxUnitTeamName, "plan": "eco",
		"description": "", "createdTime": "2026-12-08T00:00:00Z", "userID": "u-1",
		"readOnly": false, "allowUpdateTeamName": true, "resourceGroupID": "",
	}
	if withStatus {
		team["status"] = status
	}
	return team
}

// ---------------------------------------------------------------------------
// Defect 1 (service level): the DeleteTeam poll's terminal semantics.
// ---------------------------------------------------------------------------

func TestUnitSandboxServiceDeleteTeamPollTerminalSemantics(t *testing.T) {
	// Each scenario scripts the DELETE response and the sequence of GET
	// responses served to the poll (the last entry repeats for further polls).
	// wantErrSubstrings is empty for the green paths; the drift scenarios
	// assert the fixed error carries the uncertainty wording plus the
	// keep-in-state guidance.
	scenarios := []struct {
		name           string
		deleteStatus   int
		deleteBody     map[string]interface{}
		getStatuses    []int
		getBodies      []map[string]interface{}
		wantErrSubstrs []string
	}{
		{
			name:         "ControlDeleteNotFoundShortCircuits",
			deleteStatus: http.StatusNotFound,
			deleteBody:   sandboxErrorEnvelope("TeamNotFound"),
			getStatuses:  []int{http.StatusNotFound},
			getBodies:    []map[string]interface{}{sandboxErrorEnvelope("TeamNotFound")},
		},
		{
			name:         "ControlDeletingThenNotFoundConverges",
			deleteStatus: http.StatusOK,
			deleteBody:   sandboxEnvelope(nil),
			getStatuses:  []int{http.StatusOK, http.StatusNotFound},
			getBodies: []map[string]interface{}{
				sandboxEnvelope(map[string]interface{}{"team": sandboxTeamObject(sandboxUnitTeamID, "deleting", true)}),
				sandboxErrorEnvelope("TeamNotFound"),
			},
		},
		{
			name:         "ControlDeleteFailedSurfacesError",
			deleteStatus: http.StatusOK,
			deleteBody:   sandboxEnvelope(nil),
			getStatuses:  []int{http.StatusOK},
			getBodies: []map[string]interface{}{
				sandboxEnvelope(map[string]interface{}{"team": sandboxTeamObject(sandboxUnitTeamID, "delete_failed", true)}),
			},
			wantErrSubstrs: []string{"delete failed"},
		},
		{
			// Fixed drift: the team is still there with a status the switch
			// does not know; DeleteTeam must fail instead of returning nil.
			name:         "DriftUnknownStatusSurfacesUncertain",
			deleteStatus: http.StatusOK,
			deleteBody:   sandboxEnvelope(nil),
			getStatuses:  []int{http.StatusOK},
			getBodies: []map[string]interface{}{
				sandboxEnvelope(map[string]interface{}{"team": sandboxTeamObject(sandboxUnitTeamID, "pending", true)}),
			},
			wantErrSubstrs: []string{"delete result is uncertain", `unexpected status "pending"`, "re-run terraform destroy"},
		},
		{
			// Fixed drift: the team payload carries no status field at all.
			name:         "DriftMissingStatusSurfacesUncertain",
			deleteStatus: http.StatusOK,
			deleteBody:   sandboxEnvelope(nil),
			getStatuses:  []int{http.StatusOK},
			getBodies: []map[string]interface{}{
				sandboxEnvelope(map[string]interface{}{"team": sandboxTeamObject(sandboxUnitTeamID, "", false)}),
			},
			wantErrSubstrs: []string{"delete result is uncertain", "re-run terraform destroy"},
		},
		{
			// Fixed drift: a 200 envelope without the team payload is no
			// deletion evidence either.
			name:           "DriftNoTeamPayloadSurfacesUncertain",
			deleteStatus:   http.StatusOK,
			deleteBody:     sandboxEnvelope(nil),
			getStatuses:    []int{http.StatusOK},
			getBodies:      []map[string]interface{}{sandboxEnvelope(nil)},
			wantErrSubstrs: []string{"delete result is uncertain", "without a team payload"},
		},
	}

	for _, tc := range scenarios {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			getCalls, deleteCalls := 0, 0
			client := sandboxTeamMockClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.Method == "DELETE":
					mu.Lock()
					deleteCalls++
					mu.Unlock()
					sandboxWriteJSON(t, w, tc.deleteStatus, tc.deleteBody)
				case r.Method == "GET" && strings.HasSuffix(r.URL.Path, "/teams/"+sandboxUnitTeamID):
					mu.Lock()
					idx := getCalls
					getCalls++
					mu.Unlock()
					if idx >= len(tc.getBodies) {
						idx = len(tc.getBodies) - 1
					}
					status := tc.getStatuses[idx]
					sandboxWriteJSON(t, w, status, tc.getBodies[idx])
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusBadRequest)
				}
			})

			err := sandbox.NewService(client).DeleteTeam(context.Background(), sandboxUnitTeamID)

			mu.Lock()
			deletes := deleteCalls
			mu.Unlock()

			if len(tc.wantErrSubstrs) == 0 {
				assert.NoError(t, err, "the green delete path must succeed")
			} else {
				if err == nil {
					t.Fatalf("expected an error containing %q, got nil", tc.wantErrSubstrs[0])
				}
				for _, substr := range tc.wantErrSubstrs {
					assert.Contains(t, err.Error(), substr)
				}
			}
			assert.GreaterOrEqual(t, deletes, 1, "the DELETE must have been issued")
		})
	}
}

// ---------------------------------------------------------------------------
// Defect 2 (service level): CreateTeam rejects a success envelope without a
// usable team payload.
// ---------------------------------------------------------------------------

func TestUnitSandboxServiceCreateTeamContractDrift(t *testing.T) {
	fullTeam := sandboxTeamObject(sandboxUnitTeamID, "active", true)
	body := map[string]interface{}{"teamName": sandboxUnitTeamName, "plan": "eco"}

	t.Run("ControlEchoedTeamObject", func(t *testing.T) {
		client := sandboxTeamMockClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method == "POST" && strings.HasSuffix(r.URL.Path, "/teams") {
				sandboxWriteJSON(t, w, http.StatusOK, sandboxEnvelope(map[string]interface{}{"team": fullTeam}))
				return
			}
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		})
		object, err := sandbox.NewService(client).CreateTeam(context.Background(), body)
		assert.NoError(t, err)
		assert.Equal(t, sandboxUnitTeamID, object["teamID"])
	})

	t.Run("DriftMissingTeamPayloadRejected", func(t *testing.T) {
		// 200/code "200" envelope with no team payload: the caller cannot know
		// what was created, so the create must fail with import guidance
		// instead of returning an identity-less object.
		client := sandboxTeamMockClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method == "POST" && strings.HasSuffix(r.URL.Path, "/teams") {
				sandboxWriteJSON(t, w, http.StatusOK, sandboxEnvelope(nil))
				return
			}
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		})
		object, err := sandbox.NewService(client).CreateTeam(context.Background(), body)
		assert.Error(t, err, "a success envelope without the team payload must not be accepted")
		assert.Nil(t, object)
		assert.Regexp(t, uncertainImportGuidance, err.Error(),
			"the error must follow the uncertain-result/terraform import standard")
	})

	t.Run("DriftTeamWithoutTeamIDRejected", func(t *testing.T) {
		teamNoID := sandboxTeamObject(sandboxUnitTeamID, "active", true)
		delete(teamNoID, "teamID")
		client := sandboxTeamMockClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method == "POST" && strings.HasSuffix(r.URL.Path, "/teams") {
				sandboxWriteJSON(t, w, http.StatusOK, sandboxEnvelope(map[string]interface{}{"team": teamNoID}))
				return
			}
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		})
		object, err := sandbox.NewService(client).CreateTeam(context.Background(), body)
		assert.Error(t, err, "a team object without teamID must not be accepted")
		assert.Nil(t, object)
		assert.Regexp(t, uncertainImportGuidance, err.Error(),
			"the error must follow the uncertain-result/terraform import standard")
	})
}

// ---------------------------------------------------------------------------
// Defect 3 (service level): non-idempotent Create retry/unknown-write
// semantics under NonIdempotentWritePolicy.
// ---------------------------------------------------------------------------

func TestUnitSandboxServiceCreateTeamRetrySemantics(t *testing.T) {
	body := map[string]interface{}{"teamName": sandboxUnitTeamName, "plan": "eco"}
	fullTeam := sandboxTeamObject(sandboxUnitTeamID, "active", true)

	t.Run("ServerErrorFailsWithoutReplay", func(t *testing.T) {
		var postCalls int32
		client := sandboxTeamMockClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method == "POST" && strings.HasSuffix(r.URL.Path, "/teams") {
				atomic.AddInt32(&postCalls, 1)
				sandboxWriteJSON(t, w, http.StatusInternalServerError, sandboxErrorEnvelope("InternalError"))
				return
			}
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		})
		_, err := sandbox.NewService(client).CreateTeam(context.Background(), body)
		assert.Error(t, err, "a committed 5xx must surface as an error")
		assert.ErrorContains(t, err, "InternalError")
		assert.EqualValues(t, 1, atomic.LoadInt32(&postCalls),
			"NonIdempotentWritePolicy must not replay a 5xx create (no duplicate resource)")
	})

	t.Run("ThrottlingRejectedBeforeExecutionIsRetried", func(t *testing.T) {
		var postCalls int32
		client := sandboxTeamMockClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method == "POST" && strings.HasSuffix(r.URL.Path, "/teams") {
				if atomic.AddInt32(&postCalls, 1) == 1 {
					sandboxWriteJSON(t, w, http.StatusTooManyRequests, sandboxErrorEnvelope("Throttling"))
					return
				}
				sandboxWriteJSON(t, w, http.StatusOK, sandboxEnvelope(map[string]interface{}{"team": fullTeam}))
				return
			}
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		})
		object, err := sandbox.NewService(client).CreateTeam(context.Background(), body)
		assert.NoError(t, err, "pre-execution throttling is retried per policy")
		assert.Equal(t, sandboxUnitTeamID, object["teamID"])
		assert.EqualValues(t, 2, atomic.LoadInt32(&postCalls))
	})

	// Budget-expiry late-success: the caller context ends while the POST is in
	// flight; the attempt is abandoned and the caller sees a context error
	// while the server still commits the create. The fixed error must tell the
	// user the result is uncertain and point at terraform import.
	t.Run("DeadlineExpiryDuringInflightCreateIsUncertainWrite", func(t *testing.T) {
		var postCalls int32
		committed := make(chan struct{})
		client := sandboxTeamMockClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method == "POST" && strings.HasSuffix(r.URL.Path, "/teams") {
				atomic.AddInt32(&postCalls, 1)
				// The server takes longer than the caller's deadline, then
				// commits the team and answers 200.
				time.Sleep(2 * time.Second)
				close(committed)
				sandboxWriteJSON(t, w, http.StatusOK, sandboxEnvelope(map[string]interface{}{"team": fullTeam}))
				return
			}
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
		defer cancel()
		object, err := sandbox.NewService(client).CreateTeam(ctx, body)
		assert.Error(t, err, "the caller sees the context error")
		assert.ErrorContains(t, err, "context deadline exceeded")
		assert.Empty(t, object, "no response is delivered to the caller")
		assert.EqualValues(t, 1, atomic.LoadInt32(&postCalls),
			"the abandoned attempt is not replayed (no duplicate create)")
		assert.Regexp(t, uncertainImportGuidance, err.Error(),
			"the error must follow the uncertain-result/terraform import standard")

		select {
		case <-committed:
			// The server committed the team AFTER the provider already
			// returned the error: a classic unknown-write orphan, which is
			// exactly the situation the import guidance addresses.
		case <-time.After(5 * time.Second):
			t.Fatal("the in-flight POST never completed; scenario setup is broken")
		}
	})
}

// ---------------------------------------------------------------------------
// Core-level harness: the real Terraform CLI through the muxed
// SDKv2+Framework provider, with the mock client injected via SetMeta.
// ---------------------------------------------------------------------------

const sandboxTeamCoreConfig = `
resource "alicloud_sandbox_team" "default" {
  team_name = "` + sandboxUnitTeamName + `"
  plan      = "eco"
}
`

func sandboxTeamCoreProviderFactories(t *testing.T, client *tfclient.AliyunClient) map[string]func() (tfprotov5.ProviderServer, error) {
	t.Helper()
	primary := &sdkschema.Provider{}
	primary.SetMeta(client)
	factory, err := provider.ProtoV5ProviderServerFactory(context.Background(), primary)
	if err != nil {
		t.Fatalf("building the muxed provider server failed: %s", err)
	}
	return map[string]func() (tfprotov5.ProviderServer, error){
		"alicloud": func() (tfprotov5.ProviderServer, error) {
			return factory(), nil
		},
	}
}

// sandboxTeamCoreMock is a stateful Sandbox API stand-in for the core-level
// tests. The server holds a real team object: POST creates it, GET returns it
// (with the scripted status shape), DELETE accepts it. driftDeletes counts
// the initial DELETE calls that do NOT remove the team server-side while the
// GET still answers 200: the first such destroy attempt must fail, and the
// post-test destroy (the next DELETE) converges so the test itself cleans up.
// Requests addressed to an empty team id (the identity-less resource case)
// get the same 404 a real server returns for a malformed path, and are
// counted in emptyIDRequests.
type sandboxTeamCoreMock struct {
	mu sync.Mutex

	postCalls       int
	getCalls        int
	deleteCalls     int
	emptyIDRequests int
	putCalls        int
	// getCallsAfterPut counts the GETs on the team path issued after the
	// first PUT: the drift update test uses it to prove the prior team ID
	// survived the failed apply (the next refresh still queries it).
	getCallsAfterPut int

	// team is the server-side object; nil until POST succeeds.
	team map[string]interface{}
	// postResponse replaces the default POST success envelope.
	postResponse func() (int, map[string]interface{})
	// getStatus replaces the default GET success envelope; the scripted
	// shape survives all polls while the team exists.
	getStatus func() (int, map[string]interface{})
	// driftDeletes is the number of initial DELETEs that keep the team
	// server-side (0 removes on the first DELETE).
	driftDeletes int
	// putNotFound makes every PUT answer 404 and remove the team
	// server-side: the update races an external deletion that happened
	// between the plan and the apply.
	putNotFound bool
}

func (m *sandboxTeamCoreMock) handle(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		path := r.URL.Path
		switch {
		case r.Method == "POST" && path == "/pop/2026-08-20/teams":
			m.postCalls++
			status, body := http.StatusOK, sandboxEnvelope(map[string]interface{}{"team": m.teamForCreate()})
			if m.postResponse != nil {
				status, body = m.postResponse()
			}
			if status == http.StatusOK {
				if team, ok := body["team"].(map[string]interface{}); ok {
					m.team = team
				} else if m.team == nil {
					// The scripted POST committed a server-side object even
					// though the envelope does not echo it.
					m.team = sandboxTeamObject(sandboxUnitTeamID, "active", true)
				}
			}
			sandboxWriteJSON(t, w, status, body)
		case r.Method == "GET" && path == "/pop/2026-08-20/teams/":
			// Read/Describe with an empty (null) id.
			m.getCalls++
			m.emptyIDRequests++
			sandboxWriteJSON(t, w, http.StatusNotFound, sandboxErrorEnvelope("TeamNotFound"))
		case r.Method == "GET" && strings.HasPrefix(path, "/pop/2026-08-20/teams/"):
			m.getCalls++
			if m.putCalls > 0 {
				m.getCallsAfterPut++
			}
			if m.team == nil {
				sandboxWriteJSON(t, w, http.StatusNotFound, sandboxErrorEnvelope("TeamNotFound"))
				return
			}
			status, body := http.StatusOK, sandboxEnvelope(map[string]interface{}{"team": m.team})
			if m.getStatus != nil {
				status, body = m.getStatus()
			}
			sandboxWriteJSON(t, w, status, body)
		case r.Method == "PUT" && strings.HasPrefix(path, "/pop/2026-08-20/teams/"):
			m.putCalls++
			if m.putNotFound || m.team == nil {
				// The team was deleted externally after the plan: the PUT
				// answers 404 and the team is gone server-side for every
				// later GET too.
				if m.putNotFound {
					m.team = nil
				}
				sandboxWriteJSON(t, w, http.StatusNotFound, sandboxErrorEnvelope("TeamNotFound"))
				return
			}
			// The real API patches the team with the UpdateTeamInput and
			// echoes the updated object.
			var body map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decoding the update request body failed: %s", err)
			}
			for k, v := range body {
				m.team[k] = v
			}
			sandboxWriteJSON(t, w, http.StatusOK, sandboxEnvelope(map[string]interface{}{"team": m.team}))
		case r.Method == "DELETE" && path == "/pop/2026-08-20/teams/":
			// Delete with an empty (null) id: a malformed request the real
			// server answers with 404.
			m.deleteCalls++
			m.emptyIDRequests++
			sandboxWriteJSON(t, w, http.StatusNotFound, sandboxErrorEnvelope("TeamNotFound"))
		case r.Method == "DELETE" && strings.HasSuffix(path, "/teams/"+sandboxUnitTeamID):
			m.deleteCalls++
			if m.deleteCalls > m.driftDeletes {
				m.team = nil
			}
			sandboxWriteJSON(t, w, http.StatusOK, sandboxEnvelope(nil))
		default:
			t.Errorf("unexpected request %s %s", r.Method, path)
			sandboxWriteJSON(t, w, http.StatusBadRequest, sandboxErrorEnvelope("UnexpectedRequest"))
		}
	}
}

func (m *sandboxTeamCoreMock) teamForCreate() map[string]interface{} {
	return sandboxTeamObject(sandboxUnitTeamID, "active", true)
}

func (m *sandboxTeamCoreMock) snapshot() (postCalls, getCalls, deleteCalls int, team map[string]interface{}, emptyIDRequests int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.postCalls, m.getCalls, m.deleteCalls, m.team, m.emptyIDRequests
}

// putSnapshot exposes the PUT-path counters separately so the existing
// snapshot() call sites stay unchanged.
func (m *sandboxTeamCoreMock) putSnapshot() (putCalls, getCallsAfterPut int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.putCalls, m.getCallsAfterPut
}

// ci:terraform-cli
// The cases below drive resource.UnitTest, which runs the real Terraform CLI,
// so they are marked for Quick instead of the Compile job's go-only selector
// (see scripts/ci/changed-unit-tests.md and the ESA precedent).
func TestUnitSandboxTeamCreateDriftThroughCore(t *testing.T) {
	t.Run("ControlFullEchoCreatesAndDestroys", func(t *testing.T) {
		mock := &sandboxTeamCoreMock{}
		client := sandboxTeamMockClient(t, mock.handle(t))
		resource.UnitTest(t, resource.TestCase{
			ProtoV5ProviderFactories: sandboxTeamCoreProviderFactories(t, client),
			Steps: []resource.TestStep{{
				Config: sandboxTeamCoreConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_sandbox_team.default", "id", sandboxUnitTeamID),
					resource.TestCheckResourceAttr("alicloud_sandbox_team.default", "team_name", sandboxUnitTeamName),
					resource.TestCheckResourceAttr("alicloud_sandbox_team.default", "status", "active"),
				),
			}},
		})
		postCalls, _, deleteCalls, team, emptyID := mock.snapshot()
		assert.EqualValues(t, 1, postCalls, "control create must issue exactly one POST")
		assert.EqualValues(t, 1, deleteCalls, "the post-test destroy must issue exactly one DELETE")
		assert.Nil(t, team, "control destroy must remove the server-side team")
		assert.Zero(t, emptyID, "the control lifecycle never issues identity-less requests")
	})

	t.Run("DriftCreateResponseMissingTeamPayloadRejected", func(t *testing.T) {
		// The server commits the team (a later GET would return it) but the
		// create response is a 200 envelope without the team payload. The
		// fixed Create must fail apply with the uncertain/import guidance
		// instead of finishing with a null id: the resource never lands in
		// state, no identity-less lifecycle request is ever issued and the
		// user is told to import the team that may exist server-side.
		mock := &sandboxTeamCoreMock{
			postResponse: func() (int, map[string]interface{}) {
				return http.StatusOK, sandboxEnvelope(nil)
			},
		}
		client := sandboxTeamMockClient(t, mock.handle(t))
		resource.UnitTest(t, resource.TestCase{
			ProtoV5ProviderFactories: sandboxTeamCoreProviderFactories(t, client),
			Steps: []resource.TestStep{{
				Config:      sandboxTeamCoreConfig,
				ExpectError: uncertainImportGuidance,
			}},
		})
		postCalls, _, deleteCalls, team, emptyID := mock.snapshot()
		assert.NotNil(t, team, "the server-side team was committed")
		assert.EqualValues(t, 1, postCalls, "the drift create must issue exactly one POST")
		assert.Zero(t, deleteCalls, "the failed create leaves no state, so no destroy is issued")
		assert.Zero(t, emptyID, "the failed create never produces identity-less requests")
	})

	t.Run("DriftCreateResponseTeamWithoutTeamIDRejected", func(t *testing.T) {
		teamNoID := sandboxTeamObject(sandboxUnitTeamID, "active", true)
		delete(teamNoID, "teamID")
		mock := &sandboxTeamCoreMock{
			postResponse: func() (int, map[string]interface{}) {
				return http.StatusOK, sandboxEnvelope(map[string]interface{}{"team": teamNoID})
			},
		}
		client := sandboxTeamMockClient(t, mock.handle(t))
		resource.UnitTest(t, resource.TestCase{
			ProtoV5ProviderFactories: sandboxTeamCoreProviderFactories(t, client),
			Steps: []resource.TestStep{{
				Config:      sandboxTeamCoreConfig,
				ExpectError: uncertainImportGuidance,
			}},
		})
		postCalls, _, deleteCalls, team, emptyID := mock.snapshot()
		assert.NotNil(t, team, "the server-side team was committed")
		assert.EqualValues(t, 1, postCalls, "the drift create must issue exactly one POST")
		assert.Zero(t, deleteCalls, "the failed create leaves no state, so no destroy is issued")
		assert.Zero(t, emptyID, "the failed create never produces identity-less requests")
	})
}

// ci:terraform-cli
func TestUnitSandboxTeamDeletePollDriftThroughCore(t *testing.T) {
	// The team is created normally, then a destroy step runs while the mock
	// keeps the team server-side: the DELETE is accepted but the GET still
	// answers 200 with a team payload that carries no status field. The fixed
	// DeleteTeam poll must fail the destroy with the uncertain-result error
	// (ExpectError on the destroy step), keeping the resource in state; the
	// post-test destroy then issues a second DELETE that converges, proving
	// the error is a stop-and-look signal rather than a permanent wedge.
	mock := &sandboxTeamCoreMock{
		driftDeletes: 1,
		getStatus: func() (int, map[string]interface{}) {
			// After the drift DELETE the server still holds the team; the
			// payload carries no status field at all.
			return http.StatusOK, sandboxEnvelope(map[string]interface{}{
				"team": sandboxTeamObject(sandboxUnitTeamID, "", false),
			})
		},
	}
	client := sandboxTeamMockClient(t, mock.handle(t))
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: sandboxTeamCoreProviderFactories(t, client),
		Steps: []resource.TestStep{
			{
				Config: sandboxTeamCoreConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_sandbox_team.default", "id", sandboxUnitTeamID),
					resource.TestCheckResourceAttr("alicloud_sandbox_team.default", "status", "active"),
				),
			},
			{
				// The drift destroy: DeleteTeam observes no deletion evidence
				// and must surface the uncertainty instead of returning nil.
				// The CLI wraps the provider message across lines, so every
				// expected phrase matches with flexible whitespace.
				Config:      sandboxTeamCoreConfig,
				Destroy:     true,
				ExpectError: regexp.MustCompile(`(?s)delete\s+result\s+is\s+uncertain.*re-run\s+terraform\s+destroy`),
			},
		},
	})
	postCalls, _, deleteCalls, team, emptyID := mock.snapshot()
	assert.EqualValues(t, 1, postCalls, "the control create must issue exactly one POST")
	assert.EqualValues(t, 2, deleteCalls,
		"the drift destroy and the converging post-test destroy must each issue one DELETE")
	assert.Nil(t, team, "the post-test destroy converges and removes the server-side team")
	assert.Zero(t, emptyID, "the lifecycle never issues identity-less requests")
}

// ci:terraform-cli
// TestUnitSandboxTeamUpdateNotFoundThroughCore reproduces the P1 review finding
// on MR !31031379 (task 88660408): the team exists at plan time and is deleted
// externally before the apply, so UpdateTeam's PUT answers 404. The fixed
// Update keeps the prior state instead of removing it: apply fails with an
// error that names the team and tells the user to re-run plan, the prior team
// ID survives the failed apply (the next refresh still queries it), and the
// next plan's refresh detects the deletion and proposes the recreate.
func TestUnitSandboxTeamUpdateNotFoundThroughCore(t *testing.T) {
	updatedConfig := `
resource "alicloud_sandbox_team" "default" {
  team_name = "` + sandboxUnitTeamName + `"
  plan      = "std"
}
`
	// The CLI wraps the provider message across lines, so every expected
	// phrase matches with flexible whitespace.
	teamMissingGuidance := regexp.MustCompile(`(?s)team-unit-1.*not\s+found.*re-run\s+terraform\s+plan`)

	t.Run("ControlUpdateInPlaceSucceeds", func(t *testing.T) {
		mock := &sandboxTeamCoreMock{}
		client := sandboxTeamMockClient(t, mock.handle(t))
		resource.UnitTest(t, resource.TestCase{
			ProtoV5ProviderFactories: sandboxTeamCoreProviderFactories(t, client),
			Steps: []resource.TestStep{
				{
					Config: sandboxTeamCoreConfig,
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("alicloud_sandbox_team.default", "id", sandboxUnitTeamID),
						resource.TestCheckResourceAttr("alicloud_sandbox_team.default", "plan", "eco"),
					),
				},
				{
					// Green control for the PUT route: the update lands in
					// place and the echoed team converges with the plan.
					Config: updatedConfig,
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("alicloud_sandbox_team.default", "id", sandboxUnitTeamID),
						resource.TestCheckResourceAttr("alicloud_sandbox_team.default", "plan", "std"),
					),
				},
			},
		})
		postCalls, _, deleteCalls, team, emptyID := mock.snapshot()
		putCalls, _ := mock.putSnapshot()
		assert.EqualValues(t, 1, postCalls, "the control lifecycle creates exactly one team")
		assert.EqualValues(t, 1, putCalls, "the control update issues exactly one PUT")
		assert.EqualValues(t, 1, deleteCalls, "the post-test destroy issues exactly one DELETE")
		assert.Nil(t, team, "the post-test destroy removes the server-side team")
		assert.Zero(t, emptyID, "the control lifecycle never issues identity-less requests")
	})

	t.Run("DriftUpdateAgainstDeletedTeamKeepsState", func(t *testing.T) {
		mock := &sandboxTeamCoreMock{putNotFound: true}
		client := sandboxTeamMockClient(t, mock.handle(t))
		resource.UnitTest(t, resource.TestCase{
			ProtoV5ProviderFactories: sandboxTeamCoreProviderFactories(t, client),
			Steps: []resource.TestStep{
				{
					// Plan time: the team exists and the update is planned.
					Config: sandboxTeamCoreConfig,
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("alicloud_sandbox_team.default", "id", sandboxUnitTeamID),
						resource.TestCheckResourceAttr("alicloud_sandbox_team.default", "plan", "eco"),
					),
				},
				{
					// Apply time: the team was deleted externally, UpdateTeam
					// answers 404 and the fixed Update must fail apply with
					// the team-missing guidance instead of silently removing
					// the resource from state.
					Config:      updatedConfig,
					ExpectError: teamMissingGuidance,
				},
				{
					// The next plan refreshes: Read sees the team gone and
					// removes the resource from state, so the plan proposes
					// the recreate. PlanOnly pins the assertion to the plan
					// diff itself: on an applying step plugin-testing checks
					// ExpectNonEmptyPlan against the post-apply plan, which
					// converges here and would always be empty.
					Config:             sandboxTeamCoreConfig,
					PlanOnly:           true,
					ExpectNonEmptyPlan: true,
				},
				{
					// Applying the same config recreates the team (the mock's
					// POST counter proves the recreate was executed) and the
					// post-apply plans converge empty.
					Config: sandboxTeamCoreConfig,
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("alicloud_sandbox_team.default", "id", sandboxUnitTeamID),
						resource.TestCheckResourceAttr("alicloud_sandbox_team.default", "plan", "eco"),
					),
				},
			},
		})
		postCalls, _, deleteCalls, team, emptyID := mock.snapshot()
		putCalls, getsAfterPut := mock.putSnapshot()
		assert.EqualValues(t, 2, postCalls, "the drift lifecycle recreates the team after the failed update")
		assert.EqualValues(t, 1, putCalls, "the drift update issues exactly one PUT")
		assert.GreaterOrEqual(t, getsAfterPut, 1,
			"the prior team ID must survive the failed apply: the next refresh still queries it")
		assert.EqualValues(t, 1, deleteCalls, "the post-test destroy issues exactly one DELETE")
		assert.Nil(t, team, "the post-test destroy removes the server-side team")
		assert.Zero(t, emptyID, "the lifecycle never issues identity-less requests")
	})
}
