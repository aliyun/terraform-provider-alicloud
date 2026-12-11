package dlfnext_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/dlfnext"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccDlfNextPermissionClient returns the shared provider client,
// configuring the provider from the environment on first use so a fixture
// can be created before resource.Test runs.
func testAccDlfNextPermissionClient(t *testing.T) *connectivity.AliyunClient {
	t.Helper()
	acctest.PreCheck(t)
	if acctest.Provider.Meta() == nil {
		raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"region": os.Getenv("ALICLOUD_REGION")})
		if diagnostics := acctest.Provider.Configure(context.Background(), raw); diagnostics.HasError() {
			t.Fatalf("configuring the provider for the permission test fixture: %v", diagnostics)
		}
	}
	return acctest.Provider.Meta().(*connectivity.AliyunClient)
}

// testAccDlfNextPermissionCatalogFixture creates a PAIMON catalog for the
// permission tests and returns its catalog id (clg-...). The catalog resource
// itself is delivered by a separate MR, so the fixture drives CreateCatalog
// directly. The registered cleanups revoke every permission left in the
// catalog (it is test-owned) and drop the catalog, in that order.
func testAccDlfNextPermissionCatalogFixture(t *testing.T) string {
	t.Helper()
	client := testAccDlfNextPermissionClient(t)
	catalogName := fmt.Sprintf("tf-testAccDlfPermCat%d", tfacctest.RandIntRange(1000, 9999))

	// Registered first, so it runs last: the catalog is dropped even when the
	// fixture never reaches RUNNING.
	t.Cleanup(func() { testAccDlfNextPermissionDropCatalog(t, client, catalogName) })

	body := map[string]interface{}{"name": catalogName, "type": "PAIMON"}
	if _, err := client.RoaPost("DlfNext", "2025-03-10", "/dlf/v1/catalogs", map[string]*string{}, nil, body, false); err != nil {
		t.Fatalf("creating the catalog fixture %s: %s", catalogName, err)
	}

	deadline := time.Now().Add(10 * time.Minute)
	var object map[string]interface{}
	for {
		var err error
		object, err = client.RoaGet("DlfNext", "2025-03-10", "/dlf/v1/catalogs/"+url.PathEscape(catalogName), map[string]*string{}, nil, nil)
		if err == nil {
			switch status := fmt.Sprint(object["status"]); status {
			case "RUNNING":
				catalogId := fmt.Sprint(object["id"])
				if catalogId == "" {
					t.Fatalf("catalog fixture %s is RUNNING but GetCatalog returned no id", catalogName)
				}
				// Registered second, so it runs first: permissions are revoked
				// while the catalog still exists.
				t.Cleanup(func() { testAccDlfNextPermissionRevokeAll(t, client, catalogId) })
				t.Logf("catalog fixture %s -> %s", catalogName, catalogId)
				return catalogId
			case "INITIALIZE_FAILED":
				t.Fatalf("catalog fixture %s reached INITIALIZE_FAILED: the DlfNext backend currently cannot initialize new catalogs, so permission ACC cannot proceed; the failed catalog is cleaned up by this test", catalogName)
			}
		} else if !errs.NotFoundError(err) && !helper.NeedRetry(err) && !strings.Contains(err.Error(), "is being created") {
			t.Fatalf("reading the catalog fixture %s: %s", catalogName, err)
		}
		if time.Now().After(deadline) {
			t.Fatalf("catalog fixture %s did not reach RUNNING within 10m (last status: %v)", catalogName, object)
		}
		time.Sleep(10 * time.Second)
	}
}

// testAccDlfNextPermissionRevokeAll revokes every permission of the
// (test-owned) fixture catalog, so a failed test leaves no entries behind.
func testAccDlfNextPermissionRevokeAll(t *testing.T, client *connectivity.AliyunClient, catalogId string) {
	if acctest.Provider.Meta() == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	for _, resourceType := range []string{"CATALOG", "DATABASE", "TABLE", "FUNCTION", "VIEW"} {
		objects, err := dlfnext.FindPermissionByIdentityPage(ctx, client, catalogId, resourceType)
		if err != nil {
			t.Logf("cleanup: ListPermissions(%s, %s) failed: %s", catalogId, resourceType, err)
			continue
		}
		if len(objects) == 0 {
			continue
		}
		permissions := make([]interface{}, 0, len(objects))
		for _, raw := range objects {
			object, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			entry := map[string]interface{}{
				"principal":    fmt.Sprint(object["principal"]),
				"resourceType": fmt.Sprint(object["resourceType"]),
				"access":       fmt.Sprint(object["access"]),
			}
			for _, field := range []string{"database", "table", "function", "view"} {
				if v := fmt.Sprint(object[field]); v != "" {
					entry[field] = v
				}
			}
			permissions = append(permissions, entry)
		}
		action := "/dlf/v1/auth/permissions/" + url.PathEscape(catalogId) + "/batchrevoke"
		if _, err := client.RoaPost("DlfNext", "2025-03-10", action, map[string]*string{}, nil, map[string]interface{}{"permissions": permissions}, false); err != nil {
			t.Logf("cleanup: BatchRevokePermissions(%s, %s) failed: %s", catalogId, resourceType, err)
		}
	}
}

// testAccDlfNextPermissionDropCatalog drops the fixture catalog, tolerating
// the states observed while a catalog is being created or reaped.
func testAccDlfNextPermissionDropCatalog(t *testing.T, client *connectivity.AliyunClient, catalogName string) {
	if acctest.Provider.Meta() == nil {
		return
	}
	dropAction := "/dlf/v1/catalogs/" + url.PathEscape(catalogName)
	dropDeadline := time.Now().Add(2 * time.Minute)
	for time.Now().Before(dropDeadline) {
		_, err := client.RoaDelete("DlfNext", "2025-03-10", dropAction, map[string]*string{}, nil, nil, false)
		if err == nil {
			break
		}
		if helper.NeedRetry(err) || strings.Contains(err.Error(), "is being created") {
			time.Sleep(3 * time.Second)
			continue
		}
		t.Logf("cleanup: DropCatalog %s failed: %s", catalogName, err)
		break
	}
}

// testAccDlfNextPermissionPrincipal grants to the integration user of the
// account running the tests; the probe history confirmed the API accepts it.
func testAccDlfNextPermissionPrincipal(t *testing.T) string {
	t.Helper()
	client := testAccDlfNextPermissionClient(t)
	accountId, err := client.AccountId()
	if err != nil {
		t.Fatalf("reading the account id for the test principal: %s", err)
	}
	return fmt.Sprintf("acs:ram::%s:user/terraform_integration", accountId)
}

func TestAccAliCloudDlfNextPermission_basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Set TF_ACC to run this acceptance test")
	}
	catalogId := testAccDlfNextPermissionCatalogFixture(t)
	principal := testAccDlfNextPermissionPrincipal(t)
	resourceId := "alicloud_dlf_next_permission.default"
	permissionId := fmt.Sprintf("%s|%s|CATALOG|||||SELECT", catalogId, principal)
	expireTime := "2027-06-01T00:00:00Z"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAlicloudDlfNextPermissionDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccDlfNextPermissionConfig(catalogId, principal, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextPermissionExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "id", permissionId),
					resource.TestCheckResourceAttr(resourceId, "catalog_id", catalogId),
					resource.TestCheckResourceAttr(resourceId, "principal", principal),
					resource.TestCheckResourceAttr(resourceId, "resource_type", "CATALOG"),
					resource.TestCheckResourceAttr(resourceId, "access", "SELECT"),
					testAccAlicloudDlfNextPermissionRemoteExpireTime(resourceId, ""),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// The grant is an upsert: updating expire_time refreshes the
				// existing entry instead of recreating it.
				Config: testAccDlfNextPermissionConfig(catalogId, principal, expireTime),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextPermissionExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "expire_time", expireTime),
					testAccAlicloudDlfNextPermissionRemoteExpireTime(resourceId, expireTime),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// Explicit empty values round-trip: the request is identical to
				// the omitted form (nothing is sent), but the state must keep
				// the explicit empties instead of flipping to null, otherwise
				// apply fails with "Provider produced inconsistent result after
				// apply" and every plan re-proposes the same change.
				// column_masking is a nested block here, so its empty form is
				// the omitted block; a block cannot carry an explicit empty.
				Config: testAccDlfNextPermissionConfigWithExplicitEmptyValues(catalogId, principal, expireTime),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextPermissionExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "expire_time", expireTime),
					resource.TestCheckResourceAttr(resourceId, "database", ""),
					resource.TestCheckResourceAttr(resourceId, "column_names.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "excluded_column_names.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "row_filter_expression", ""),
					resource.TestCheckResourceAttr(resourceId, "row_filter_predicate", ""),
					testAccAlicloudDlfNextPermissionRemoteExpireTime(resourceId, expireTime),
				),
			},
			{
				// Import cannot recover the user's explicit-empty intent: the
				// imported state legitimately reads the entry back with the
				// attributes omitted.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
					"database",
					"column_names",
					"excluded_column_names",
					"column_masking",
					"row_filter_expression",
					"row_filter_predicate",
				},
			},
			{
				Config: testAccDlfNextPermissionWithDataSourceConfig(catalogId, principal, expireTime, fmt.Sprintf("  principal = %q\n  access = \"SELECT\"", principal)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_permissions.default", "permissions.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_permissions.default", "permissions.0.id", permissionId),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_permissions.default", "permissions.0.principal", principal),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_permissions.default", "permissions.0.resource_type", "CATALOG"),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_permissions.default", "permissions.0.access", "SELECT"),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_permissions.default", "permissions.0.expire_time", expireTime),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_permissions.default", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_permissions.default", "ids.0", permissionId),
				),
			},
			{
				// A non-matching principal filter returns an empty set.
				Config: testAccDlfNextPermissionWithDataSourceConfig(catalogId, principal, expireTime, "  principal = \"acs:ram::000000000000000:user/nobody\""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_permissions.default", "permissions.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_permissions.default", "ids.#", "0"),
				),
			},
		},
	})
}

// TestAccAliCloudDlfNextPermission_qualifierRejected is a plan-and-apply check
// that a resource_type/qualifier mismatch is rejected before any API call.
func TestAccAliCloudDlfNextPermission_qualifierRejected(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
resource "alicloud_dlf_next_permission" "default" {
  catalog_id    = "clg-nonexistent"
  principal     = "acs:ram::000000000000000:user/nobody"
  resource_type = "TABLE"
  table         = "some_table"
  access        = "SELECT"
}`,
				ExpectError: regexp.MustCompile(`database is required when resource_type is TABLE`),
			},
		},
	})
}

// TestAccAliCloudDlfNextPermission_singleFieldMaskingRule keeps the doc
// example honest: a masking rule carrying only one of expression/transform
// must pass plan-time validation and reach the create logic, not be rejected
// by the schema. The catalog does not exist, so the apply fails after the
// schema check with the resource's own create error prefix.
func TestAccAliCloudDlfNextPermission_singleFieldMaskingRule(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
resource "alicloud_dlf_next_permission" "default" {
  catalog_id    = "clg-nonexistent"
  principal     = "acs:ram::000000000000000:user/nobody"
  resource_type = "TABLE"
  database      = "some_database"
  table         = "some_table"
  access        = "SELECT"
  column_masking {
    column     = "phone"
    transform  = "MASK_SHOW_LAST_4"
  }
  column_masking {
    column     = "note"
    expression = "mask_udf('note')"
  }
}`,
				ExpectError: regexp.MustCompile(`Creating alicloud_dlf_next_permission`),
			},
		},
	})
}

// TestUnitDlfNextPermissionMaskingRulesAreIndividuallyOptional pins the shape
// F-04 fixed: column_masking is a nested block whose rule fields are
// individually optional (protocol 5 mux cannot express nested attributes, see
// alicloud_pvtz_inbound_endpoint), so a single-field rule is a valid
// configuration.
func TestUnitDlfNextPermissionMaskingRulesAreIndividuallyOptional(t *testing.T) {
	resourceSchemaResp := fwresource.SchemaResponse{}
	dlfnext.NewPermissionResource().Schema(context.Background(), fwresource.SchemaRequest{}, &resourceSchemaResp)
	block, ok := resourceSchemaResp.Schema.Blocks["column_masking"].(schema.SetNestedBlock)
	if !ok {
		t.Fatal("column_masking must be a nested block")
	}
	column, ok := block.NestedObject.Attributes["column"].(schema.StringAttribute)
	if !ok {
		t.Fatal("column_masking rule attribute \"column\" must be a string attribute")
	}
	if !column.Required {
		t.Fatal("column_masking rule attribute \"column\" must be required")
	}
	for _, name := range []string{"expression", "transform"} {
		nested, ok := block.NestedObject.Attributes[name].(schema.StringAttribute)
		if !ok {
			t.Fatalf("column_masking rule attribute %q must be a string attribute", name)
		}
		if nested.Required {
			t.Fatalf("column_masking rule attribute %q must not be required: a single-field masking rule must validate", name)
		}
		if !nested.Optional {
			t.Fatalf("column_masking rule attribute %q must be optional", name)
		}
	}

	dataSchemaResp := datasource.SchemaResponse{}
	dlfnext.NewPermissionsDataSource().Schema(context.Background(), datasource.SchemaRequest{}, &dataSchemaResp)
	permissions, ok := dataSchemaResp.Schema.Attributes["permissions"].(datasourceschema.ListAttribute)
	if !ok {
		t.Fatal("the permissions output must be a list of objects mirroring the resource")
	}
	itemType, ok := permissions.ElementType.(types.ObjectType)
	if !ok {
		t.Fatal("the permissions elements must be objects")
	}
	maskingType, ok := itemType.AttrTypes["column_masking"].(types.SetType)
	if !ok {
		t.Fatal("the permissions output column_masking must be a set of rule objects mirroring the resource")
	}
	ruleType, ok := maskingType.ElemType.(types.ObjectType)
	if !ok {
		t.Fatal("the permissions output column_masking elements must be objects")
	}
	for _, name := range []string{"column", "expression", "transform"} {
		// types.StringType is a package variable, so compare attr.Type
		// values instead of a type assertion.
		if ruleType.AttrTypes[name] != types.StringType {
			t.Fatalf("permissions column_masking rule field %q must be a string", name)
		}
	}
}

func TestUnitDlfNextPermissionExpireTimeValidation(t *testing.T) {
	schemaResp := fwresource.SchemaResponse{}
	dlfnext.NewPermissionResource().Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	attribute, ok := schemaResp.Schema.Attributes["expire_time"].(schema.StringAttribute)
	if !ok {
		t.Fatal("expire_time must be a string attribute")
	}
	if len(attribute.Validators) == 0 {
		t.Fatal("expire_time must reject formats the API contract does not leave open")
	}

	for _, tc := range []struct {
		name      string
		value     types.String
		wantError bool
	}{
		{name: "omitted", value: types.StringNull()},
		{name: "unknown computed value", value: types.StringUnknown()},
		{name: "RFC3339 Z", value: types.StringValue("2027-06-01T00:00:00Z")},
		{name: "millisecond timestamp from the API doc example", value: types.StringValue("1767000000000")},
		{name: "second timestamp rejected", value: types.StringValue("1767000000"), wantError: true},
		{name: "offset timezone", value: types.StringValue("2027-06-01T00:00:00+08:00"), wantError: true},
		{name: "date only", value: types.StringValue("2027-06-01"), wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hasError := false
			for _, attributeValidator := range attribute.Validators {
				validatorResp := validator.StringResponse{}
				attributeValidator.ValidateString(context.Background(), validator.StringRequest{
					Path:        path.Root("expire_time"),
					ConfigValue: tc.value,
				}, &validatorResp)
				hasError = hasError || validatorResp.Diagnostics.HasError()
			}
			if hasError != tc.wantError {
				t.Fatalf("expire_time validation error = %v, want %v", hasError, tc.wantError)
			}
		})
	}
}

func testAccAlicloudDlfNextPermissionExists(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no DlfNext Permission ID is set")
		}
		return testAccDlfNextPermissionRemoteMatches(rs.Primary.ID)
	}
}

// testAccDlfNextPermissionRemoteMatches re-reads the permission by the state
// id through the real ListPermissions API.
func testAccDlfNextPermissionRemoteMatches(id string) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	object, err := dlfnext.FindPermissionByIdentity(context.Background(), client,
		rsField(id, 0), rsField(id, 1), rsField(id, 2), rsField(id, 3), rsField(id, 4), rsField(id, 5), rsField(id, 6), rsField(id, 7))
	if err != nil {
		return fmt.Errorf("listing permissions: %s", err)
	}
	if object == nil {
		return fmt.Errorf("DlfNext Permission %s does not exist (real ListPermissions)", id)
	}
	return nil
}

func rsField(id string, index int) string {
	parts := strings.Split(id, "|")
	if index >= len(parts) {
		return ""
	}
	return parts[index]
}

func testAccAlicloudDlfNextPermissionRemoteExpireTime(resourceId, want string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		object, err := dlfnext.FindPermissionByIdentity(context.Background(), client,
			rsField(rs.Primary.ID, 0), rsField(rs.Primary.ID, 1), rsField(rs.Primary.ID, 2), rsField(rs.Primary.ID, 3), rsField(rs.Primary.ID, 4), rsField(rs.Primary.ID, 5), rsField(rs.Primary.ID, 6), rsField(rs.Primary.ID, 7))
		if err != nil {
			return fmt.Errorf("listing permissions: %s", err)
		}
		if object == nil {
			return fmt.Errorf("DlfNext Permission %s does not exist (real ListPermissions)", rs.Primary.ID)
		}
		got := ""
		if v, ok := object["expireTime"]; ok && v != nil {
			switch value := v.(type) {
			case string:
				got = value
			case float64:
				// F-09 (formal review of review_b632a4f35a6e3296981cd831a761dfa8):
				// the echo can arrive as a JSON number, which the plain
				// fmt.Sprint would render in scientific notation.
				got = strconv.FormatFloat(value, 'f', -1, 64)
			case json.Number:
				got = value.String()
			default:
				got = fmt.Sprint(v)
			}
		}
		if !testAccDlfNextPermissionExpireTimeDenotes(got, want) {
			return fmt.Errorf("remote expireTime = %q, want %q (real ListPermissions)", got, want)
		}
		return nil
	}
}

// testAccDlfNextPermissionExpireTimeDenotes compares two expireTime
// representations by the instant they denote: the same value reaches the
// provider as an ISO 8601 string or as epoch milliseconds, and the acceptance
// checks must not depend on which one the service echoed.
func testAccDlfNextPermissionExpireTimeDenotes(got, want string) bool {
	if got == want {
		return true
	}
	gotTime, gotErr := time.Parse(time.RFC3339, got)
	if gotErr != nil {
		if ms, err := strconv.ParseInt(got, 10, 64); err == nil && len(got) == 13 {
			gotTime = time.UnixMilli(ms).UTC()
		} else {
			return false
		}
	}
	wantTime, wantErr := time.Parse(time.RFC3339, want)
	return wantErr == nil && gotTime.Equal(wantTime)
}

func testAccCheckAlicloudDlfNextPermissionDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_dlf_next_permission" {
			continue
		}
		object, err := dlfnext.FindPermissionByIdentity(context.Background(), client,
			rsField(rs.Primary.ID, 0), rsField(rs.Primary.ID, 1), rsField(rs.Primary.ID, 2), rsField(rs.Primary.ID, 3), rsField(rs.Primary.ID, 4), rsField(rs.Primary.ID, 5), rsField(rs.Primary.ID, 6), rsField(rs.Primary.ID, 7))
		if err != nil {
			return fmt.Errorf("checking DlfNext Permission destroy: %s", err)
		}
		if object != nil {
			return fmt.Errorf("DlfNext Permission still exists: %s", rs.Primary.ID)
		}
	}
	return nil
}

func testAccDlfNextPermissionConfig(catalogId, principal, expireTime string) string {
	expireLine := ""
	if expireTime != "" {
		expireLine = fmt.Sprintf("  expire_time = %q\n", expireTime)
	}
	return fmt.Sprintf(`
resource "alicloud_dlf_next_permission" "default" {
  catalog_id    = %q
  principal     = %q
  resource_type = "CATALOG"
  access        = "SELECT"
%s}`, catalogId, principal, expireLine)
}

// testAccDlfNextPermissionConfigWithExplicitEmptyValues keeps the plain config
// shape but writes the optional content attributes as explicit empty values:
// the request carries nothing extra, yet the state must round-trip the
// explicit empties. column_masking is a nested block, whose empty form is
// simply the omitted block.
func testAccDlfNextPermissionConfigWithExplicitEmptyValues(catalogId, principal, expireTime string) string {
	return fmt.Sprintf(`
resource "alicloud_dlf_next_permission" "default" {
  catalog_id            = %q
  principal             = %q
  resource_type         = "CATALOG"
  access                = "SELECT"
  expire_time           = %q
  database              = ""
  column_names          = []
  excluded_column_names = []
  row_filter_expression = ""
  row_filter_predicate  = ""
}`, catalogId, principal, expireTime)
}

func testAccDlfNextPermissionWithDataSourceConfig(catalogId, principal, expireTime string, filterLines string) string {
	return testAccDlfNextPermissionConfig(catalogId, principal, expireTime) + fmt.Sprintf(`
data "alicloud_dlf_next_permissions" "default" {
  catalog_id    = alicloud_dlf_next_permission.default.catalog_id
  resource_type = "CATALOG"
%s
}
`, filterLines)
}

// TestAccAliCloudDlfNextPermission_clearContentSemantics empirically pins the
// cloud-side semantics of clearing content fields (F-06 of formal review
// review_b632a4f35a6e3296981cd831a761dfa8): a cleared field is expressed only
// by omitting its key from the BatchGrant request, so whether the upsert
// replaces the stored content or merges into it decides whether clearing ever
// converges.
//
// The grant first carries expire_time, then the config drops it. expire_time
// is the probed content field because it is the only one the cloud verifiably
// stores on a CATALOG-level grant: an earlier probe round (ACC run on account
// 1511928242963727) had BatchGrant reject a CATALOG grant carrying columns
// with "columns is only stored on a 'COLUMN' permission", and the provider's
// resource_type validator does not model COLUMN at all (OneOf "CATALOG",
// "DATABASE", "TABLE", "FUNCTION", "VIEW"), so column-level content cannot be
// granted through this schema and is not part of the clear contract to pin.
//
// Under replacement semantics (the full-object upsert the API contract
// describes) the follow-up apply succeeds and the remote entry carries no
// expireTime. Under merge semantics the update verification itself fails with
// "the granted permission does not match the requested content" carrying the
// retained remote values. Either outcome is the empirical evidence the fix is
// decided on: replacement semantics keeps the omit-key expression, merge
// semantics switches the request to an explicit clear. The content check below
// additionally asserts the replacement contract against the real
// ListPermissions answer, so the evidence lands in the run.log regardless of
// which step surfaces it.
func TestAccAliCloudDlfNextPermission_clearContentSemantics(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Set TF_ACC to run this acceptance test")
	}
	catalogId := testAccDlfNextPermissionCatalogFixture(t)
	principal := testAccDlfNextPermissionPrincipal(t)
	resourceId := "alicloud_dlf_next_permission.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAlicloudDlfNextPermissionDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccDlfNextPermissionConfigWithContent(catalogId, principal),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextPermissionExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "expire_time", "2027-06-01T00:00:00Z"),
					testAccAlicloudDlfNextPermissionRemoteContentCleared(resourceId, false),
				),
			},
			{
				// The cleared config omits every content field, so the request
				// carries the identity only: this apply is the probe.
				Config: testAccDlfNextPermissionConfig(catalogId, principal, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextPermissionExists(resourceId),
					testAccAlicloudDlfNextPermissionRemoteContentCleared(resourceId, true),
				),
			},
		},
	})
}

// testAccDlfNextPermissionConfigWithContent grants CATALOG-level access with
// the expire_time the F-06 probe clears in the follow-up step.
func testAccDlfNextPermissionConfigWithContent(catalogId, principal string) string {
	return fmt.Sprintf(`
resource "alicloud_dlf_next_permission" "default" {
  catalog_id   = %q
  principal    = %q
  resource_type = "CATALOG"
  access       = "SELECT"
  expire_time  = "2027-06-01T00:00:00Z"
}`, catalogId, principal)
}

// testAccAlicloudDlfNextPermissionRemoteContentCleared reads the remote entry
// through the real ListPermissions API and reports its content state:
// wantCleared=true asserts the F-06 replacement contract (no expireTime) that
// decides whether the omit-key clear converges; a failure carries the retained
// values, which is the merge-semantics evidence. The columns field is still
// reported so the run.log shows what a CATALOG grant stores (nothing; the
// cloud only stores columns on the provider-unmodeled COLUMN resource type).
func testAccAlicloudDlfNextPermissionRemoteContentCleared(resourceId string, wantCleared bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		object, err := dlfnext.FindPermissionByIdentity(context.Background(), client,
			rsField(rs.Primary.ID, 0), rsField(rs.Primary.ID, 1), rsField(rs.Primary.ID, 2), rsField(rs.Primary.ID, 3), rsField(rs.Primary.ID, 4), rsField(rs.Primary.ID, 5), rsField(rs.Primary.ID, 6), rsField(rs.Primary.ID, 7))
		if err != nil {
			return fmt.Errorf("listing permissions: %s", err)
		}
		if object == nil {
			return fmt.Errorf("DlfNext Permission %s does not exist (real ListPermissions)", rs.Primary.ID)
		}
		expireTime := ""
		if v, ok := object["expireTime"]; ok && v != nil {
			switch value := v.(type) {
			case string:
				expireTime = value
			case float64:
				expireTime = strconv.FormatFloat(value, 'f', -1, 64)
			case json.Number:
				expireTime = value.String()
			default:
				expireTime = fmt.Sprint(v)
			}
		}
		columnCount := 0
		if columns, ok := object["columns"].(map[string]interface{}); ok {
			if names, ok := columns["columnNames"].([]interface{}); ok {
				columnCount = len(names)
			}
		}
		cleared := expireTime == ""
		if cleared != wantCleared {
			return fmt.Errorf("remote content (real ListPermissions): expireTime = %q, columnNames count = %d; want cleared = %v — this is the F-06 clear/merge semantics evidence", expireTime, columnCount, wantCleared)
		}
		return nil
	}
}
