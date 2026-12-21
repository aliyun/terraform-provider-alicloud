package sls_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/sls"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// Log Service (SLS) is enabled once per Alibaba Cloud account and cannot be
// disabled through the published API, so these tests do not restore a pre-test
// baseline: an account that did not have Log Service enabled ends the run with
// it enabled. A failed run needs no rollback or cleanup: there is no disable or
// restore API, the service stays enabled for the account, and re-running the
// test converges on the already-enabled account. The OpenSlsService and
// GetSlsService status APIs are served only in the China (Shanghai) and
// Singapore regions, so the tests pin cn-shanghai through the region precheck.
//
// Tests that manage the same account-level service must run serially and must
// not call t.Parallel().
func preCheckSlsService(t *testing.T) {
	acctest.PreCheckWithRegions(t, true, []config.Region{config.Shanghai})
	// PreCheck runs before any Terraform command, so the shared provider has not been
	// configured yet and Meta() is nil; configure it from the environment once. The
	// account ID is resolved lazily by the resource Create (inside its create budget),
	// so this helper does not warm the cached account ID before Create runs.
	if acctest.Provider.Meta() == nil {
		raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{})
		if diagnostics := acctest.Provider.Configure(context.Background(), raw); diagnostics.HasError() {
			t.Fatalf("configuring the provider: %v", diagnostics)
		}
	}
}

func TestAccAliCloudSlsService_basic(t *testing.T) {
	resourceId := "alicloud_sls_service.default"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { preCheckSlsService(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSlsServiceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccSlsServiceBasic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSlsServiceId(resourceId),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("status"), knownvalue.StringExact("Opened")),
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// complete configures the only configurable argument, the create timeout, so the
// custom value is consumed by Create before the step sequence removes it again
// through Update.
func TestAccAliCloudSlsService_complete(t *testing.T) {
	resourceId := "alicloud_sls_service.default"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { preCheckSlsService(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSlsServiceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccSlsServiceWithCreateTimeout("10m"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSlsServiceId(resourceId),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("status"), knownvalue.StringExact("Opened")),
				},
			},
			// Import after creating with timeouts configured: only the id survives the import and
			// the rest of the state is rebuilt from the live service; the timeouts block is
			// configuration, not remote state, so it is excluded from the import verification.
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			// Removing timeouts restores the default create budget through Update, which reads
			// the live service instead of persisting the Computed attributes from the plan.
			{
				Config: testAccSlsServiceBasic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSlsServiceId(resourceId),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("status"), knownvalue.StringExact("Opened")),
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// testAccCheckSlsServiceId verifies the resource ID is the account ID. The expected
// account ID is read after apply, so Create exercises the cold account ID lookup inside
// its operation budget.
func testAccCheckSlsServiceId(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceName)
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		accountId, err := client.AccountId()
		if err != nil {
			return fmt.Errorf("resolving the account ID: %w", err)
		}
		if rs.Primary.Attributes["id"] != accountId {
			return fmt.Errorf("the resource %s has ID %q, but the account ID is %q", resourceName, rs.Primary.Attributes["id"], accountId)
		}
		return nil
	}
}

// testAccCheckSlsServiceDestroy verifies the documented destroy behavior: deleting the resource
// only removes it from the state, and Log Service stays enabled for the account.
func testAccCheckSlsServiceDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_sls_service" {
			continue
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		response, err := client.Do("Sls", helper.RoaParam("GET", "2020-12-30", "GetSlsService", "/slsservice"), nil, nil, nil, nil, false)
		if err != nil {
			return fmt.Errorf("checking destroy of %s %s: %w", rs.Type, rs.Primary.ID, err)
		}
		enabled := false
		switch v := response["enabled"].(type) {
		case bool:
			enabled = v
		case string:
			enabled, _ = strconv.ParseBool(v)
		}
		if !enabled {
			return fmt.Errorf("Log Service is not enabled after destroying %s %s, but destroy must only remove the resource from the state", rs.Type, rs.Primary.ID)
		}
	}
	return nil
}

func testAccSlsServiceBasic() string {
	return `
resource "alicloud_sls_service" "default" {
}
`
}

func testAccSlsServiceWithCreateTimeout(create string) string {
	return fmt.Sprintf(`
resource "alicloud_sls_service" "default" {
  timeouts {
    create = %q
  }
}
`, create)
}

const slsServiceUnitAccountId = "123456789012345678"

// slsServiceUnitServer scripts the STS and SLS endpoints for the resource unit
// tests. GetCallerIdentity is served on "/" with the Action query parameter,
// while OpenSlsService and GetSlsService share the "/slsservice" ROA path and
// are distinguished by their HTTP method.
type slsServiceUnitServer struct {
	mu    sync.Mutex
	calls map[string]int
	sts   func(attempt int) (int, string)
	open  func(attempt int) (int, string)
	get   func(attempt int) (int, string)
}

func (s *slsServiceUnitServer) count(action string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.calls == nil {
		return 0
	}
	return s.calls[action]
}

func slsServiceUnitStartServer(t *testing.T, script *slsServiceUnitServer) string {
	t.Helper()
	for _, proxy := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(proxy, "")
	}
	script.mu.Lock()
	if script.calls == nil {
		script.calls = map[string]int{}
	}
	script.mu.Unlock()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		action := ""
		switch {
		case r.URL.Path == "/slsservice" && r.Method == http.MethodPost:
			action = "OpenSlsService"
		case r.URL.Path == "/slsservice" && r.Method == http.MethodGet:
			action = "GetSlsService"
		case r.URL.Path == "/" && r.URL.Query().Get("Action") == "GetCallerIdentity":
			action = "GetCallerIdentity"
		default:
			t.Errorf("unexpected request: %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		script.mu.Lock()
		script.calls[action]++
		attempt := script.calls[action]
		script.mu.Unlock()
		status, body := http.StatusOK, "{}"
		switch action {
		case "GetCallerIdentity":
			if script.sts != nil {
				status, body = script.sts(attempt)
			}
		case "OpenSlsService":
			if script.open != nil {
				status, body = script.open(attempt)
			}
		case "GetSlsService":
			if script.get != nil {
				status, body = script.get(attempt)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	return endpoint
}

func slsServiceUnitResource(t *testing.T, script *slsServiceUnitServer) fwresource.Resource {
	t.Helper()
	endpoint := slsServiceUnitStartServer(t, script)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("building test credential: %v", err)
	}
	endpoints := new(sync.Map)
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-shanghai", AccountType: "Normal", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
		StsEndpoint: endpoint, ClientConnectTimeout: 1000, ClientReadTimeout: 1000,
	}
	apiClient, err := client.NewClient(cfg)
	if err != nil {
		t.Fatalf("building test client: %v", err)
	}
	endpoints.Store("log", endpoint)
	r := sls.NewSlsServiceResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: apiClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	return r
}

func slsServiceUnitSchemaAndType(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Object) {
	t.Helper()
	ctx := context.Background()
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	return schemaResp.Schema, objType
}

func slsServiceUnitCreatePlan(t *testing.T, objectType tftypes.Object, createTimeout string) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attrType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	for _, name := range []string{"id", "enabled", "status"} {
		values[name] = tftypes.NewValue(objectType.AttributeTypes[name], tftypes.UnknownValue)
	}
	if createTimeout != "" {
		timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
		if !ok {
			t.Fatalf("timeouts attribute type is %T, want tftypes.Object", objectType.AttributeTypes["timeouts"])
		}
		timeoutValues := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
		for name, attrType := range timeoutsType.AttributeTypes {
			timeoutValues[name] = tftypes.NewValue(attrType, nil)
		}
		timeoutValues["create"] = tftypes.NewValue(timeoutsType.AttributeTypes["create"], createTimeout)
		values["timeouts"] = tftypes.NewValue(timeoutsType, timeoutValues)
	}
	return tftypes.NewValue(objectType, values)
}

func slsServiceUnitReadState(t *testing.T, objectType tftypes.Object, id string) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attrType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["id"] = tftypes.NewValue(objectType.AttributeTypes["id"], id)
	values["enabled"] = tftypes.NewValue(objectType.AttributeTypes["enabled"], true)
	values["status"] = tftypes.NewValue(objectType.AttributeTypes["status"], "Opened")
	return tftypes.NewValue(objectType, values)
}

func slsServiceUnitRunCreate(t *testing.T, r fwresource.Resource, resourceSchema fwschema.Schema, planValue tftypes.Value) *fwresource.CreateResponse {
	t.Helper()
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(planValue.Type(), nil)}}
	r.Create(context.Background(), req, resp)
	return resp
}

func slsServiceUnitRunRead(t *testing.T, r fwresource.Resource, resourceSchema fwschema.Schema, stateValue tftypes.Value) *fwresource.ReadResponse {
	t.Helper()
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Read(context.Background(), req, resp)
	return resp
}

func slsServiceUnitRawValue(t *testing.T, raw tftypes.Value, name string) tftypes.Value {
	t.Helper()
	if raw.IsNull() {
		t.Fatalf("state is null; attribute %q is missing", name)
	}
	var values map[string]tftypes.Value
	if err := raw.As(&values); err != nil {
		t.Fatalf("decoding state attributes: %v", err)
	}
	value, ok := values[name]
	if !ok {
		t.Fatalf("state has no attribute %q", name)
	}
	return value
}

func slsServiceUnitStateString(t *testing.T, raw tftypes.Value, name string) string {
	t.Helper()
	value := slsServiceUnitRawValue(t, raw, name)
	if value.IsNull() || !value.IsKnown() {
		t.Fatalf("state attribute %q is not a known string: %v", name, value)
	}
	var out string
	if err := value.As(&out); err != nil {
		t.Fatalf("decoding state attribute %q: %v", name, err)
	}
	return out
}

func slsServiceUnitErrorsText(diagnostics diag.Diagnostics) string {
	var text strings.Builder
	for _, d := range diagnostics.Errors() {
		text.WriteString(d.Summary())
		text.WriteString("\n")
		text.WriteString(d.Detail())
		text.WriteString("\n")
	}
	return text.String()
}

// TestUnitSlsServiceCreatePersistsIdentityWhenWaitFails is the regression for
// the create identity persistence fix: once the account ID is resolved, the
// resource stores it before the remote write and wait, so a wait failure still
// leaves the state entry addressable for refresh or import.
func TestUnitSlsServiceCreatePersistsIdentityWhenWaitFails(t *testing.T) {
	script := &slsServiceUnitServer{
		sts: func(int) (int, string) {
			return http.StatusOK, fmt.Sprintf(`{"AccountId":%q,"RequestId":"req-sts"}`, slsServiceUnitAccountId)
		},
		open: func(int) (int, string) { return http.StatusOK, `{}` },
		get:  func(int) (int, string) { return http.StatusOK, `{"enabled":false,"status":"Closed"}` },
	}
	r := slsServiceUnitResource(t, script)
	resourceSchema, objectType := slsServiceUnitSchemaAndType(t, r)
	resp := slsServiceUnitRunCreate(t, r, resourceSchema, slsServiceUnitCreatePlan(t, objectType, ""))
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create succeeded although the service stayed Closed")
	}
	if got := slsServiceUnitStateString(t, resp.State.Raw, "id"); got != slsServiceUnitAccountId {
		t.Fatalf("the failed create persisted id %q, want %q", got, slsServiceUnitAccountId)
	}
	if !slsServiceUnitRawValue(t, resp.State.Raw, "enabled").IsNull() {
		t.Fatal("the failed create must not persist an unknown enabled attribute")
	}
	if !slsServiceUnitRawValue(t, resp.State.Raw, "status").IsNull() {
		t.Fatal("the failed create must not persist an unknown status attribute")
	}
	if text := slsServiceUnitErrorsText(resp.Diagnostics); !strings.Contains(text, "Closed") {
		t.Fatalf("the wait diagnostic should name the unexpected Closed state, got: %s", text)
	}
}

// TestUnitSlsServiceReadTypedNotFoundRemovesState pins the absence contract:
// only a typed 404 carrying the SlsServiceNotExist business code removes the
// state. A bare 404, a mismatched business code, or an unrelated 403 whose
// message merely mentions NotFound must fail the read and keep the resource.
func TestUnitSlsServiceReadTypedNotFoundRemovesState(t *testing.T) {
	cases := []struct {
		name       string
		status     int
		body       string
		wantRemove bool
	}{
		{
			name:       "typed 404 SlsServiceNotExist removes state",
			status:     http.StatusNotFound,
			body:       `{"errorCode":"SlsServiceNotExist","errorMessage":"service does not exist","requestId":"req-1"}`,
			wantRemove: true,
		},
		{
			name:       "404 with unrelated business code keeps state",
			status:     http.StatusNotFound,
			body:       `{"errorCode":"InternalError","errorMessage":"backend failed","requestId":"req-2"}`,
			wantRemove: false,
		},
		{
			name:       "403 with NotFound message keeps state",
			status:     http.StatusForbidden,
			body:       `{"errorCode":"Forbidden.RAM","errorMessage":"Resource NotFound","requestId":"req-3"}`,
			wantRemove: false,
		},
		{
			name:       "404 without business code keeps state",
			status:     http.StatusNotFound,
			body:       `{"errorMessage":"not found","requestId":"req-4"}`,
			wantRemove: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			script := &slsServiceUnitServer{
				get: func(int) (int, string) { return tc.status, tc.body },
			}
			r := slsServiceUnitResource(t, script)
			resourceSchema, objectType := slsServiceUnitSchemaAndType(t, r)
			state := slsServiceUnitReadState(t, objectType, slsServiceUnitAccountId)
			resp := slsServiceUnitRunRead(t, r, resourceSchema, state)
			if tc.wantRemove {
				if resp.Diagnostics.HasError() {
					t.Fatalf("Read returned diagnostics for a typed NotFound: %s", slsServiceUnitErrorsText(resp.Diagnostics))
				}
				if !resp.State.Raw.IsNull() {
					t.Fatal("a typed NotFound must remove the resource from state")
				}
				return
			}
			if !resp.Diagnostics.HasError() {
				t.Fatal("Read must report an error instead of treating this failure as absence")
			}
			if resp.State.Raw.IsNull() {
				t.Fatal("Read must keep the state on a non-matching error")
			}
			if got := slsServiceUnitStateString(t, resp.State.Raw, "id"); got != slsServiceUnitAccountId {
				t.Fatalf("kept state id = %q, want %q", got, slsServiceUnitAccountId)
			}
		})
	}
}

// TestUnitSlsServiceWaitStatusBoundaries covers the wait target contract:
// enabled=false never satisfies the Opened target even when status says Opened,
// Opening stays pending until Opened, and Closed fails immediately.
func TestUnitSlsServiceWaitStatusBoundaries(t *testing.T) {
	t.Run("disabled Opened status never succeeds", func(t *testing.T) {
		script := &slsServiceUnitServer{
			sts: func(int) (int, string) {
				return http.StatusOK, fmt.Sprintf(`{"AccountId":%q,"RequestId":"req-sts"}`, slsServiceUnitAccountId)
			},
			open: func(int) (int, string) { return http.StatusOK, `{}` },
			get:  func(int) (int, string) { return http.StatusOK, `{"enabled":false,"status":"Opened"}` },
		}
		r := slsServiceUnitResource(t, script)
		resourceSchema, objectType := slsServiceUnitSchemaAndType(t, r)
		resp := slsServiceUnitRunCreate(t, r, resourceSchema, slsServiceUnitCreatePlan(t, objectType, "1s"))
		if !resp.Diagnostics.HasError() {
			t.Fatal("Create succeeded with enabled=false even though status reported Opened")
		}
		if resp.State.Raw.IsNull() {
			t.Fatal("the wait failure must keep the persisted account identity")
		}
		if got := slsServiceUnitStateString(t, resp.State.Raw, "id"); got != slsServiceUnitAccountId {
			t.Fatalf("state id = %q, want %q", got, slsServiceUnitAccountId)
		}
	})

	t.Run("Opening converges to Opened", func(t *testing.T) {
		script := &slsServiceUnitServer{
			sts: func(int) (int, string) {
				return http.StatusOK, fmt.Sprintf(`{"AccountId":%q,"RequestId":"req-sts"}`, slsServiceUnitAccountId)
			},
			open: func(int) (int, string) { return http.StatusOK, `{}` },
			get: func(attempt int) (int, string) {
				if attempt == 1 {
					return http.StatusOK, `{"enabled":false,"status":"Opening"}`
				}
				return http.StatusOK, `{"enabled":true,"status":"Opened"}`
			},
		}
		r := slsServiceUnitResource(t, script)
		resourceSchema, objectType := slsServiceUnitSchemaAndType(t, r)
		resp := slsServiceUnitRunCreate(t, r, resourceSchema, slsServiceUnitCreatePlan(t, objectType, "5s"))
		if resp.Diagnostics.HasError() {
			t.Fatalf("Create failed while the service converged from Opening to Opened: %s", slsServiceUnitErrorsText(resp.Diagnostics))
		}
		if got := slsServiceUnitStateString(t, resp.State.Raw, "id"); got != slsServiceUnitAccountId {
			t.Fatalf("state id = %q, want %q", got, slsServiceUnitAccountId)
		}
		if got := slsServiceUnitStateString(t, resp.State.Raw, "status"); got != "Opened" {
			t.Fatalf("state status = %q, want Opened", got)
		}
		enabled := slsServiceUnitRawValue(t, resp.State.Raw, "enabled")
		var enabledValue bool
		if err := enabled.As(&enabledValue); err != nil || !enabledValue {
			t.Fatalf("state enabled = %v (err %v), want true", enabled, err)
		}
		if script.count("GetSlsService") < 2 {
			t.Fatalf("expected at least two GetSlsService polls for Opening to Opened, got %d", script.count("GetSlsService"))
		}
	})
}

// TestUnitSlsServiceAccountLookupRetriesTransientStsError covers the bounded
// retry of the cold STS GetCallerIdentity lookup in both Create and Import: a
// single transient 500 must not fail the whole operation.
func TestUnitSlsServiceAccountLookupRetriesTransientStsError(t *testing.T) {
	t.Setenv(helper.EnvRetryMax5xx, "")
	t.Run("Create", func(t *testing.T) {
		script := &slsServiceUnitServer{
			sts: func(attempt int) (int, string) {
				if attempt == 1 {
					return http.StatusInternalServerError, `{"Code":"InternalError","Message":"transient sts failure","RequestId":"req-sts-1"}`
				}
				return http.StatusOK, fmt.Sprintf(`{"AccountId":%q,"RequestId":"req-sts-2"}`, slsServiceUnitAccountId)
			},
			open: func(int) (int, string) { return http.StatusOK, `{}` },
			get:  func(int) (int, string) { return http.StatusOK, `{"enabled":true,"status":"Opened"}` },
		}
		r := slsServiceUnitResource(t, script)
		resourceSchema, objectType := slsServiceUnitSchemaAndType(t, r)
		resp := slsServiceUnitRunCreate(t, r, resourceSchema, slsServiceUnitCreatePlan(t, objectType, ""))
		if resp.Diagnostics.HasError() {
			t.Fatalf("Create failed after a transient STS 500: %s", slsServiceUnitErrorsText(resp.Diagnostics))
		}
		if script.count("GetCallerIdentity") != 2 {
			t.Fatalf("expected 2 STS GetCallerIdentity attempts, got %d", script.count("GetCallerIdentity"))
		}
		if got := slsServiceUnitStateString(t, resp.State.Raw, "id"); got != slsServiceUnitAccountId {
			t.Fatalf("state id = %q, want %q", got, slsServiceUnitAccountId)
		}
	})

	t.Run("Import", func(t *testing.T) {
		script := &slsServiceUnitServer{
			sts: func(attempt int) (int, string) {
				if attempt == 1 {
					return http.StatusInternalServerError, `{"Code":"InternalError","Message":"transient sts failure","RequestId":"req-sts-1"}`
				}
				return http.StatusOK, fmt.Sprintf(`{"AccountId":%q,"RequestId":"req-sts-2"}`, slsServiceUnitAccountId)
			},
		}
		r := slsServiceUnitResource(t, script)
		resourceSchema, objectType := slsServiceUnitSchemaAndType(t, r)
		importer, ok := r.(fwresource.ResourceWithImportState)
		if !ok {
			t.Fatalf("%T does not implement resource.ResourceWithImportState", r)
		}
		importResp := fwresource.ImportStateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
		importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: slsServiceUnitAccountId}, &importResp)
		if importResp.Diagnostics.HasError() {
			t.Fatalf("ImportState failed after a transient STS 500: %s", slsServiceUnitErrorsText(importResp.Diagnostics))
		}
		if got := slsServiceUnitStateString(t, importResp.State.Raw, "id"); got != slsServiceUnitAccountId {
			t.Fatalf("imported state id = %q, want %q", got, slsServiceUnitAccountId)
		}
		if script.count("GetCallerIdentity") != 2 {
			t.Fatalf("expected 2 STS GetCallerIdentity attempts, got %d", script.count("GetCallerIdentity"))
		}
	})
}
