package cloudmonitorservice_test

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudmonitorservice"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	sdkschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const cmsEntityStoreResourceId = "alicloud_cms_entity_store.default"

// TestAccAliCloudCmsEntityStore_basic covers the default create, read, import,
// timeouts-only update and workspace replacement lifecycles.
func TestAccAliCloudCmsEntityStore_basic(t *testing.T) {
	// The provider's debug channel records the ROA action path and the masked
	// GetEntityStore response, proving the workspace identity and regionId wire mapping.
	t.Setenv("DEBUG", "terraform")
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacc-cms-entity-store-%d", rand)
	replacedName := fmt.Sprintf("%s-replaced", name)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Hangzhou})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckCmsEntityStoreDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCmsEntityStoreConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "id", name),
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "workspace_name", name),
					resource.TestCheckResourceAttrPair(cmsEntityStoreResourceId, "workspace_name",
						"alicloud_cms_workspace.default", "workspace_name"),
					resource.TestCheckResourceAttrSet(cmsEntityStoreResourceId, "region_id"),
				),
			},
			{
				ResourceName:      cmsEntityStoreResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccCmsEntityStoreConfigWithTimeouts(name, "10m", "10m"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(cmsEntityStoreResourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "id", name),
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "timeouts.create", "10m"),
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "timeouts.delete", "10m"),
				),
			},
			{
				ResourceName:      cmsEntityStoreResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccCmsEntityStoreConfig(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(cmsEntityStoreResourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "id", name),
					resource.TestCheckNoResourceAttr(cmsEntityStoreResourceId, "timeouts.create"),
					resource.TestCheckNoResourceAttr(cmsEntityStoreResourceId, "timeouts.delete"),
				),
			},
			{
				ResourceName:      cmsEntityStoreResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccCmsEntityStoreConfigWithTimeouts(replacedName, "10m", "10m"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(cmsEntityStoreResourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "id", replacedName),
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "workspace_name", replacedName),
					resource.TestCheckResourceAttrSet(cmsEntityStoreResourceId, "region_id"),
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "timeouts.create", "10m"),
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "timeouts.delete", "10m"),
				),
			},
			{
				ResourceName:      cmsEntityStoreResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudCmsEntityStore_complete(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacc-cms-entity-store-complete-%d", rand)
	replacedName := fmt.Sprintf("%s-replaced", name)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Hangzhou})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckCmsEntityStoreDestroy,
		Steps: []resource.TestStep{
			{
				Config:      testAccCmsEntityStoreConfigWithDryRun(name, true),
				ExpectError: regexp.MustCompile("DryRunOperation"),
			},
			{
				Config: testAccCmsEntityStoreConfigWithDryRun(name, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "id", name),
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "workspace_name", name),
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "dry_run", "false"),
					resource.TestCheckResourceAttrSet(cmsEntityStoreResourceId, "region_id"),
				),
			},
			{
				ResourceName:            cmsEntityStoreResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config:      testAccCmsEntityStoreConfigWithDryRun(name, true),
				ExpectError: regexp.MustCompile("existing managed entity store"),
			},
			{
				Config:      testAccCmsEntityStoreConfigWithDryRun(replacedName, true),
				ExpectError: regexp.MustCompile("existing managed entity store"),
			},
			{
				Config:      testAccCmsEntityStoreConfigWithUnknownDryRun(replacedName),
				ExpectError: regexp.MustCompile("dry_run must be known before updating or replacing an existing entity store"),
			},
			{
				Config: testAccCmsEntityStoreConfigWithDryRun(name, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "id", name),
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "dry_run", "false"),
				),
			},
			{
				ResourceName:            cmsEntityStoreResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
		},
	})
}

func testAccCheckCmsEntityStoreDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	service := cloudmonitorservice.NewCmsServiceV2(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_cms_entity_store" {
			continue
		}
		object, err := service.DescribeCmsEntityStore(context.Background(), rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("describing CMS entity store %s failed: %s", rs.Primary.ID, err)
		}
		if object != nil {
			return fmt.Errorf("CMS entity store %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

func testAccCmsEntityStoreConfig(name string) string {
	return testAccCmsEntityStoreConfigWithTimeouts(name, "", "")
}

func testAccCmsEntityStoreConfigWithTimeouts(name, createTimeout, deleteTimeout string) string {
	return testAccCmsEntityStoreConfigWithOptions(name, createTimeout, deleteTimeout, "")
}

func testAccCmsEntityStoreConfigWithDryRun(name string, dryRun bool) string {
	return testAccCmsEntityStoreConfigWithDryRunExpression(name, fmt.Sprintf("%t", dryRun))
}

func testAccCmsEntityStoreConfigWithDryRunExpression(name, expression string) string {
	return testAccCmsEntityStoreConfigWithOptions(name, "", "", expression)
}

func testAccCmsEntityStoreConfigWithUnknownDryRun(name string) string {
	return testAccCmsEntityStoreConfigWithDryRunExpression(name, `alicloud_cms_workspace.dry_run_trigger.region_id != ""`) + fmt.Sprintf(`
resource "alicloud_cms_workspace" "dry_run_trigger" {
  workspace_name = "%s-trigger"
  sls_project    = alicloud_log_project.default.project_name
}
`, name)
}

func testAccCmsEntityStoreConfigWithOptions(name, createTimeout, deleteTimeout, dryRunExpression string) string {
	dryRunBlock := ""
	if dryRunExpression != "" {
		dryRunBlock = fmt.Sprintf("  dry_run = %s\n", dryRunExpression)
	}
	timeoutsBlock := ""
	if createTimeout != "" || deleteTimeout != "" {
		timeoutsBlock = fmt.Sprintf(`
  timeouts {
    create = %q
    delete = %q
  }
`, createTimeout, deleteTimeout)
	}
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_log_project" "default" {
  project_name = var.name
}

resource "alicloud_cms_workspace" "default" {
  workspace_name = var.name
  sls_project    = alicloud_log_project.default.project_name
}

resource "alicloud_cms_entity_store" "default" {
  workspace_name = alicloud_cms_workspace.default.workspace_name
%s
%s
}
`, name, dryRunBlock, timeoutsBlock)
}

// The unit scenarios below drive the resource through its public entry
// (NewEntityStoreResource plus Configure, Create, Read and Delete) against an
// isolated HTTP endpoint, so the private-state recovery behaviour is asserted
// on the same path the provider uses.

const (
	cmsEntityStoreUnitWorkspace   = "tfacc-cms-entity-store-unit"
	cmsEntityStoreUnconfirmedKey  = "create_readback_unconfirmed"
	cmsEntityStoreNotExistPayload = "EntityStoreNotExist"
)

type cmsEntityStoreFakeAPI struct {
	handler func(method string, w http.ResponseWriter, r *http.Request)
}

func (f *cmsEntityStoreFakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.handler(r.Method, w, r)
}

type cmsEntityStoreHarness struct {
	t        *testing.T
	client   *client.AliyunClient
	resource frameworkresource.Resource
	schema   schema.Schema
}

type cmsEntityStoreUnitModel struct {
	Id            types.String   `tfsdk:"id"`
	WorkspaceName types.String   `tfsdk:"workspace_name"`
	RegionId      types.String   `tfsdk:"region_id"`
	DryRun        types.Bool     `tfsdk:"dry_run"`
	Timeouts      timeouts.Value `tfsdk:"timeouts"`
}

func newCmsEntityStoreHarness(t *testing.T, api *cmsEntityStoreFakeAPI) *cmsEntityStoreHarness {
	t.Helper()
	server := httptest.NewServer(api)
	t.Cleanup(server.Close)
	return newCmsEntityStoreHarnessForEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
}

func newCmsEntityStoreHarnessForEndpoint(t *testing.T, endpoint string) *cmsEntityStoreHarness {
	t.Helper()
	return newCmsEntityStoreHarnessForEndpointProtocol(t, endpoint, "http")
}

func newCmsEntityStoreHarnessForEndpointProtocol(t *testing.T, endpoint, protocol string) *cmsEntityStoreHarness {
	t.Helper()

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("test-access-key").
		SetAccessKeySecret("test-access-secret"))
	if err != nil {
		t.Fatalf("building the test credential: %s", err)
	}
	endpoints := new(sync.Map)
	t.Setenv("NO_PROXY", endpoint)
	conf := &config.Config{
		AccessKey:            "test-access-key",
		SecretKey:            "test-access-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             protocol,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		SkipRegionValidation: true,
	}
	providerClient, err := client.NewClient(conf)
	if err != nil {
		t.Fatalf("building the isolated test client: %s", err)
	}
	endpoints.Store("cms", endpoint)

	r := cloudmonitorservice.NewEntityStoreResource()
	ctx := context.Background()
	var schemaResp frameworkresource.SchemaResponse
	r.Schema(ctx, frameworkresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the resource schema: %v", schemaResp.Diagnostics)
	}
	configurable, ok := r.(frameworkresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("the resource does not accept provider configuration")
	}
	configureResp := frameworkresource.ConfigureResponse{}
	configurable.Configure(ctx, frameworkresource.ConfigureRequest{ProviderData: providerClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	return &cmsEntityStoreHarness{t: t, client: providerClient, resource: r, schema: schemaResp.Schema}
}

// Framework initializes private state in production; reflection avoids importing its internal package here.
func cmsEntityStoreInitializePrivate(target any) {
	field := reflect.ValueOf(target).Elem().FieldByName("Private")
	field.Set(reflect.New(field.Type().Elem()))
}

func cmsEntityStoreCopyPrivate(source, target any) {
	if source == nil {
		return
	}
	sourceField := reflect.ValueOf(source).Elem().FieldByName("Private")
	reflect.ValueOf(target).Elem().FieldByName("Private").Set(sourceField)
}

func (h *cmsEntityStoreHarness) create(ctx context.Context, workspace string) *frameworkresource.CreateResponse {
	h.t.Helper()
	return h.createWithTimeouts(ctx, workspace, cmsEntityStoreUnitNullTimeouts())
}

func (h *cmsEntityStoreHarness) createWithTimeouts(ctx context.Context, workspace string, configuredTimeouts timeouts.Value) *frameworkresource.CreateResponse {
	h.t.Helper()
	return h.createWithConfig(ctx, workspace, configuredTimeouts, types.BoolNull())
}

func (h *cmsEntityStoreHarness) createWithDryRun(ctx context.Context, workspace string, dryRun types.Bool) *frameworkresource.CreateResponse {
	h.t.Helper()
	return h.createWithConfig(ctx, workspace, cmsEntityStoreUnitNullTimeouts(), dryRun)
}

func (h *cmsEntityStoreHarness) createWithConfig(ctx context.Context, workspace string, configuredTimeouts timeouts.Value, dryRun types.Bool) *frameworkresource.CreateResponse {
	h.t.Helper()
	plan := tfsdk.Plan{Schema: h.schema}
	if diags := plan.Set(ctx, cmsEntityStoreUnitModel{
		Id:            types.StringNull(),
		WorkspaceName: types.StringValue(workspace),
		RegionId:      types.StringUnknown(),
		DryRun:        dryRun,
		Timeouts:      configuredTimeouts,
	}); diags.HasError() {
		h.t.Fatalf("building the create plan: %v", diags)
	}
	resp := frameworkresource.CreateResponse{State: tfsdk.State{Schema: h.schema}}
	cmsEntityStoreInitializePrivate(&resp)
	h.resource.Create(ctx, frameworkresource.CreateRequest{
		Plan:   plan,
		Config: tfsdk.Config{Schema: h.schema},
	}, &resp)
	return &resp
}

func (h *cmsEntityStoreHarness) read(ctx context.Context, source any, state tfsdk.State) *frameworkresource.ReadResponse {
	h.t.Helper()
	req := frameworkresource.ReadRequest{State: state}
	cmsEntityStoreInitializePrivate(&req)
	cmsEntityStoreCopyPrivate(source, &req)
	resp := frameworkresource.ReadResponse{State: state}
	cmsEntityStoreInitializePrivate(&resp)
	cmsEntityStoreCopyPrivate(source, &resp)
	h.resource.Read(ctx, req, &resp)
	return &resp
}

func (h *cmsEntityStoreHarness) updateWithDryRun(ctx context.Context, workspace string, planDryRun, stateDryRun types.Bool) *frameworkresource.UpdateResponse {
	h.t.Helper()
	state := h.stateWithDryRun(ctx, workspace, "cn-hangzhou", stateDryRun)
	plan := tfsdk.Plan{Schema: h.schema}
	if diags := plan.Set(ctx, cmsEntityStoreUnitModel{
		Id:            types.StringValue(workspace),
		WorkspaceName: types.StringValue(workspace),
		RegionId:      types.StringValue("cn-hangzhou"),
		DryRun:        planDryRun,
		Timeouts:      cmsEntityStoreUnitNullTimeouts(),
	}); diags.HasError() {
		h.t.Fatalf("building the update plan: %v", diags)
	}
	req := frameworkresource.UpdateRequest{State: state, Plan: plan}
	cmsEntityStoreInitializePrivate(&req)
	resp := frameworkresource.UpdateResponse{State: state}
	cmsEntityStoreInitializePrivate(&resp)
	h.resource.(interface {
		Update(context.Context, frameworkresource.UpdateRequest, *frameworkresource.UpdateResponse)
	}).Update(ctx, req, &resp)
	return &resp
}

func (h *cmsEntityStoreHarness) delete(ctx context.Context, source any, state tfsdk.State) *frameworkresource.DeleteResponse {
	h.t.Helper()
	req := frameworkresource.DeleteRequest{State: state}
	cmsEntityStoreInitializePrivate(&req)
	cmsEntityStoreCopyPrivate(source, &req)
	resp := frameworkresource.DeleteResponse{State: state}
	cmsEntityStoreInitializePrivate(&resp)
	cmsEntityStoreCopyPrivate(source, &resp)
	h.resource.Delete(ctx, req, &resp)
	return &resp
}

func cmsEntityStoreUnitTimeoutTypes() map[string]attr.Type {
	return map[string]attr.Type{"create": types.StringType, "delete": types.StringType}
}

func cmsEntityStoreUnitNullTimeouts() timeouts.Value {
	return timeouts.Value{Object: types.ObjectNull(cmsEntityStoreUnitTimeoutTypes())}
}

func cmsEntityStoreUnitConfiguredTimeouts(createTimeout, deleteTimeout string) timeouts.Value {
	return timeouts.Value{Object: types.ObjectValueMust(cmsEntityStoreUnitTimeoutTypes(), map[string]attr.Value{
		"create": types.StringValue(createTimeout),
		"delete": types.StringValue(deleteTimeout),
	})}
}

func (h *cmsEntityStoreHarness) stateWithWorkspace(ctx context.Context, workspace, region string) tfsdk.State {
	h.t.Helper()
	return h.stateWithDryRun(ctx, workspace, region, types.BoolNull())
}

func (h *cmsEntityStoreHarness) stateWithDryRun(ctx context.Context, workspace, region string, dryRun types.Bool) tfsdk.State {
	h.t.Helper()
	state := tfsdk.State{Schema: h.schema}
	if diags := state.Set(ctx, cmsEntityStoreUnitModel{
		Id:            types.StringValue(workspace),
		WorkspaceName: types.StringValue(workspace),
		RegionId:      types.StringValue(region),
		DryRun:        dryRun,
		Timeouts:      cmsEntityStoreUnitNullTimeouts(),
	}); diags.HasError() {
		h.t.Fatalf("building the state: %v", diags)
	}
	return state
}

func writeCmsEntityStoreJSON(w http.ResponseWriter, status int, body map[string]interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func cmsEntityStoreDiagnosticsContainError(diags diag.Diagnostics, want string) bool {
	for _, d := range diags.Errors() {
		if strings.Contains(d.Summary(), want) || strings.Contains(d.Detail(), want) {
			return true
		}
	}
	return false
}

func cmsEntityStoreDiagnosticsContainWarning(diags diag.Diagnostics, want string) bool {
	for _, d := range diags.Warnings() {
		if strings.Contains(d.Summary(), want) || strings.Contains(d.Detail(), want) {
			return true
		}
	}
	return false
}

const cmsEntityStoreUnconfirmedInitialMarker = "2"

func TestUnitAliCloudCmsEntityStoreDryRunCreate(t *testing.T) {
	tests := []struct {
		name             string
		dryRun           types.Bool
		wantQuery        string
		wantQueryPresent bool
		wantPrecheck     bool
	}{
		{name: "omitted", dryRun: types.BoolNull()},
		{name: "false", dryRun: types.BoolValue(false), wantQuery: "false", wantQueryPresent: true},
		{name: "true", dryRun: types.BoolValue(true), wantQuery: "true", wantQueryPresent: true, wantPrecheck: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var postCalls, getCalls atomic.Int32
			api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
				switch method {
				case http.MethodPost:
					postCalls.Add(1)
					query := r.URL.Query()
					if got := query.Has("dryRun"); got != tc.wantQueryPresent {
						t.Errorf("dryRun query presence = %t, want %t", got, tc.wantQueryPresent)
					}
					if got := query.Get("dryRun"); got != tc.wantQuery {
						t.Errorf("dryRun query = %q, want %q", got, tc.wantQuery)
					}
					if tc.wantPrecheck {
						writeCmsEntityStoreJSON(w, http.StatusBadRequest, map[string]interface{}{
							"Code":      "DryRunOperation",
							"Message":   "Request validation has been passed with DryRun flag set.",
							"RequestId": "req-unit-dry-run",
						})
						return
					}
					writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{"workspaceName": cmsEntityStoreUnitWorkspace})
				case http.MethodGet:
					getCalls.Add(1)
					writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{
						"workspaceName": cmsEntityStoreUnitWorkspace,
						"regionId":      "cn-hangzhou",
					})
				default:
					w.WriteHeader(http.StatusMethodNotAllowed)
				}
			}}
			h := newCmsEntityStoreHarness(t, api)
			ctx := context.Background()
			createResp := h.createWithDryRun(ctx, cmsEntityStoreUnitWorkspace, tc.dryRun)
			if tc.wantPrecheck {
				if !createResp.Diagnostics.HasError() || !cmsEntityStoreDiagnosticsContainError(createResp.Diagnostics, "DryRunOperation") {
					t.Fatalf("dry-run precheck must return DryRunOperation: %v", createResp.Diagnostics)
				}
				if !createResp.State.Raw.IsNull() {
					t.Fatalf("dry-run precheck must not persist state: %#v", createResp.State.Raw)
				}
				if getCalls.Load() != 0 {
					t.Fatalf("dry-run precheck must not start a read-back, got %d reads", getCalls.Load())
				}
			} else {
				if createResp.Diagnostics.HasError() {
					t.Fatalf("creating with dry_run %s: %v", tc.name, createResp.Diagnostics)
				}
				var state cmsEntityStoreUnitModel
				if diags := createResp.State.Get(ctx, &state); diags.HasError() {
					t.Fatalf("reading the created state: %v", diags)
				}
				if !state.DryRun.Equal(tc.dryRun) {
					t.Fatalf("created dry_run = %s, want %s", state.DryRun.String(), tc.dryRun.String())
				}
			}
			if postCalls.Load() != 1 {
				t.Fatalf("CreateEntityStore calls = %d, want 1", postCalls.Load())
			}
		})
	}
}

func TestUnitAliCloudCmsEntityStoreDryRunRead(t *testing.T) {
	for _, tc := range []struct {
		name   string
		dryRun types.Bool
	}{
		{name: "imported", dryRun: types.BoolNull()},
		{name: "configured_false", dryRun: types.BoolValue(false)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
				writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{
					"workspaceName": cmsEntityStoreUnitWorkspace,
					"regionId":      "cn-hangzhou",
				})
			}}
			h := newCmsEntityStoreHarness(t, api)
			ctx := context.Background()
			readResp := h.read(ctx, nil, h.stateWithDryRun(ctx, cmsEntityStoreUnitWorkspace, "cn-hangzhou", tc.dryRun))
			if readResp.Diagnostics.HasError() {
				t.Fatalf("refreshing dry_run %s: %v", tc.name, readResp.Diagnostics)
			}
			var state cmsEntityStoreUnitModel
			if diags := readResp.State.Get(ctx, &state); diags.HasError() {
				t.Fatalf("reading the refreshed state: %v", diags)
			}
			if !state.DryRun.Equal(tc.dryRun) {
				t.Fatalf("refreshed dry_run = %s, want %s", state.DryRun.String(), tc.dryRun.String())
			}
		})
	}
}

func TestUnitAliCloudCmsEntityStoreDryRunFailuresDoNotPersistIdentity(t *testing.T) {
	for _, tc := range []struct {
		name            string
		status          int
		closeConnection bool
		wantError       string
	}{
		{name: "internal_error", status: http.StatusInternalServerError},
		{name: "post_send_transport_failure", closeConnection: true},
		{name: "unexpected_success", status: http.StatusOK, wantError: "unexpected success"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var postCalls, getCalls atomic.Int32
			api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
				if method == http.MethodGet {
					getCalls.Add(1)
					writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{"workspaceName": cmsEntityStoreUnitWorkspace})
					return
				}
				postCalls.Add(1)
				if tc.closeConnection {
					hijacker, ok := w.(http.Hijacker)
					if !ok {
						t.Error("the dry-run test server does not support hijacking")
						return
					}
					conn, _, err := hijacker.Hijack()
					if err != nil {
						t.Errorf("hijacking the dry-run response: %s", err)
						return
					}
					_ = conn.Close()
					return
				}
				body := map[string]interface{}{"workspaceName": cmsEntityStoreUnitWorkspace}
				if tc.status != http.StatusOK {
					body["Code"] = "InternalError"
					body["Message"] = "synthetic dry-run result"
				}
				writeCmsEntityStoreJSON(w, tc.status, body)
			}}
			h := newCmsEntityStoreHarness(t, api)
			createResp := h.createWithDryRun(context.Background(), cmsEntityStoreUnitWorkspace, types.BoolValue(true))
			if !createResp.Diagnostics.HasError() {
				t.Fatal("a failed or unexpected dry-run result must fail Create")
			}
			if tc.wantError != "" && !cmsEntityStoreDiagnosticsContainError(createResp.Diagnostics, tc.wantError) {
				t.Fatalf("dry-run error must contain %q: %v", tc.wantError, createResp.Diagnostics)
			}
			if !createResp.State.Raw.IsNull() {
				t.Fatalf("dry-run must never retain an identity: %#v", createResp.State.Raw)
			}
			if postCalls.Load() != 1 || getCalls.Load() != 0 {
				t.Fatalf("dry-run calls = POST %d, GET %d; want 1, 0", postCalls.Load(), getCalls.Load())
			}
		})
	}
}

func TestUnitAliCloudCmsEntityStoreDryRunModifyPlan(t *testing.T) {
	for _, tc := range []struct {
		name          string
		planWorkspace string
		stateExists   bool
		dryRun        types.Bool
		wantError     bool
	}{
		{name: "initial_create", planWorkspace: cmsEntityStoreUnitWorkspace, dryRun: types.BoolValue(true)},
		{name: "initial_create_unknown", planWorkspace: cmsEntityStoreUnitWorkspace, dryRun: types.BoolUnknown()},
		{name: "existing_update", planWorkspace: cmsEntityStoreUnitWorkspace, stateExists: true, dryRun: types.BoolValue(true), wantError: true},
		{name: "existing_update_unknown", planWorkspace: cmsEntityStoreUnitWorkspace, stateExists: true, dryRun: types.BoolUnknown(), wantError: true},
		{name: "workspace_replacement", planWorkspace: "tfacc-cms-entity-store-replacement", stateExists: true, dryRun: types.BoolValue(true), wantError: true},
		{name: "workspace_replacement_unknown", planWorkspace: "tfacc-cms-entity-store-replacement", stateExists: true, dryRun: types.BoolUnknown(), wantError: true},
		{name: "normal_replacement", planWorkspace: "tfacc-cms-entity-store-replacement", stateExists: true, dryRun: types.BoolValue(false)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{})
			}}
			h := newCmsEntityStoreHarness(t, api)
			ctx := context.Background()
			state := tfsdk.State{Schema: h.schema}
			if tc.stateExists {
				state = h.stateWithDryRun(ctx, cmsEntityStoreUnitWorkspace, "cn-hangzhou", types.BoolValue(false))
			}
			plan := tfsdk.Plan{Schema: h.schema}
			if diags := plan.Set(ctx, cmsEntityStoreUnitModel{
				Id:            types.StringValue(tc.planWorkspace),
				WorkspaceName: types.StringValue(tc.planWorkspace),
				RegionId:      types.StringValue("cn-hangzhou"),
				DryRun:        tc.dryRun,
				Timeouts:      cmsEntityStoreUnitNullTimeouts(),
			}); diags.HasError() {
				t.Fatalf("building the plan: %v", diags)
			}
			resp := frameworkresource.ModifyPlanResponse{}
			h.resource.(frameworkresource.ResourceWithModifyPlan).ModifyPlan(ctx, frameworkresource.ModifyPlanRequest{Plan: plan, State: state}, &resp)
			if got := resp.Diagnostics.HasError(); got != tc.wantError {
				t.Fatalf("ModifyPlan error = %t, want %t: %v", got, tc.wantError, resp.Diagnostics)
			}
			if calls.Load() != 0 {
				t.Fatalf("ModifyPlan must not call the service, got %d calls", calls.Load())
			}
		})
	}
}

func TestUnitAliCloudCmsEntityStoreDryRunExistingRejectsWithoutMutation(t *testing.T) {
	var calls atomic.Int32
	api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{"workspaceName": cmsEntityStoreUnitWorkspace})
	}}
	h := newCmsEntityStoreHarness(t, api)
	ctx := context.Background()
	updateResp := h.updateWithDryRun(ctx, cmsEntityStoreUnitWorkspace, types.BoolValue(true), types.BoolValue(false))
	if !updateResp.Diagnostics.HasError() || !cmsEntityStoreDiagnosticsContainError(updateResp.Diagnostics, "existing managed entity store") {
		t.Fatalf("applying dry_run=true to an existing store must fail safely: %v", updateResp.Diagnostics)
	}
	if calls.Load() != 0 {
		t.Fatalf("the rejected transition must not call Create, Read or Delete, got %d calls", calls.Load())
	}
	var state cmsEntityStoreUnitModel
	if diags := updateResp.State.Get(ctx, &state); diags.HasError() {
		t.Fatalf("reading the preserved state: %v", diags)
	}
	if state.Id.ValueString() != cmsEntityStoreUnitWorkspace || !state.DryRun.Equal(types.BoolValue(false)) {
		t.Fatalf("the rejected transition must preserve the existing state: %#v", state)
	}
}

func TestUnitAliCloudCmsEntityStoreDryRunLocalTransitions(t *testing.T) {
	for _, tc := range []struct {
		name       string
		planValue  types.Bool
		stateValue types.Bool
	}{
		{name: "configure_false", planValue: types.BoolValue(false), stateValue: types.BoolNull()},
		{name: "omit", planValue: types.BoolNull(), stateValue: types.BoolValue(false)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var postCalls, deleteCalls atomic.Int32
			api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
				switch method {
				case http.MethodPost:
					postCalls.Add(1)
				case http.MethodDelete:
					deleteCalls.Add(1)
				}
				writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{
					"workspaceName": cmsEntityStoreUnitWorkspace,
					"regionId":      "cn-hangzhou",
				})
			}}
			h := newCmsEntityStoreHarness(t, api)
			ctx := context.Background()
			updateResp := h.updateWithDryRun(ctx, cmsEntityStoreUnitWorkspace, tc.planValue, tc.stateValue)
			if updateResp.Diagnostics.HasError() {
				t.Fatalf("updating the local dry-run setting: %v", updateResp.Diagnostics)
			}
			var state cmsEntityStoreUnitModel
			if diags := updateResp.State.Get(ctx, &state); diags.HasError() {
				t.Fatalf("reading the updated state: %v", diags)
			}
			if !state.DryRun.Equal(tc.planValue) {
				t.Fatalf("updated dry_run = %s, want %s", state.DryRun.String(), tc.planValue.String())
			}
			if postCalls.Load() != 0 || deleteCalls.Load() != 0 {
				t.Fatalf("local dry-run transitions must not mutate the service: POST %d, DELETE %d", postCalls.Load(), deleteCalls.Load())
			}
		})
	}
}

func TestUnitAliCloudCmsEntityStoreConfiguredOperationTimeouts(t *testing.T) {
	for _, operation := range []string{http.MethodPost, http.MethodDelete} {
		t.Run(operation, func(t *testing.T) {
			var calls atomic.Int32
			api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
				if method == operation {
					calls.Add(1)
					select {
					case <-r.Context().Done():
					case <-time.After(2 * time.Second):
						writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{})
					}
					return
				}
				writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{
					"workspaceName": cmsEntityStoreUnitWorkspace,
					"regionId":      "cn-hangzhou",
				})
			}}
			h := newCmsEntityStoreHarness(t, api)
			ctx := context.Background()
			configured := cmsEntityStoreUnitConfiguredTimeouts("50ms", "50ms")

			start := time.Now()
			if operation == http.MethodPost {
				createResp := h.createWithTimeouts(ctx, cmsEntityStoreUnitWorkspace, configured)
				if !createResp.Diagnostics.HasError() {
					t.Fatal("the configured create timeout must cancel the in-flight write")
				}
				var created cmsEntityStoreUnitModel
				if diags := createResp.State.Get(ctx, &created); diags.HasError() {
					t.Fatalf("reading the retained state: %v", diags)
				}
				got, diags := created.Timeouts.Create(ctx, time.Minute)
				if diags.HasError() || got != 50*time.Millisecond {
					t.Fatalf("the configured create timeout was not preserved: timeout=%v diagnostics=%v", got, diags)
				}
			} else {
				state := h.stateWithWorkspace(ctx, cmsEntityStoreUnitWorkspace, "cn-hangzhou")
				var model cmsEntityStoreUnitModel
				if diags := state.Get(ctx, &model); diags.HasError() {
					t.Fatalf("reading the initial state: %v", diags)
				}
				model.Timeouts = configured
				if diags := state.Set(ctx, &model); diags.HasError() {
					h.t.Fatalf("configuring the delete timeout: %v", diags)
				}
				deleteResp := h.delete(ctx, nil, state)
				if !deleteResp.Diagnostics.HasError() {
					t.Fatal("the configured delete timeout must cancel the in-flight delete")
				}
			}
			if elapsed := time.Since(start); elapsed >= 1500*time.Millisecond {
				t.Fatalf("the configured 50ms timeout was not applied to %s: elapsed=%v", operation, elapsed)
			}
			if got := calls.Load(); got != 1 {
				t.Fatalf("%s calls = %d, want 1", operation, got)
			}
		})
	}
}

// ci:terraform-cli
func TestUnitAliCloudCmsEntityStoreCreateUnknownOutcomePersistsThroughCore(t *testing.T) {
	var posts, deletes atomic.Int32
	var committed, visible atomic.Bool
	api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
		switch method {
		case http.MethodPost:
			call := posts.Add(1)
			committed.Store(true)
			if call == 1 {
				writeCmsEntityStoreJSON(w, http.StatusInternalServerError, map[string]interface{}{
					"Code":    "InternalError",
					"Message": "the committed write response was lost",
				})
				return
			}
			writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{})
		case http.MethodGet:
			if committed.Load() && visible.Load() {
				writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{
					"workspaceName": cmsEntityStoreUnitWorkspace,
					"regionId":      "cn-hangzhou",
				})
				return
			}
			writeCmsEntityStoreJSON(w, http.StatusNotFound, map[string]interface{}{
				"Code":    cmsEntityStoreNotExistPayload,
				"Message": "visibility is still unconfirmed",
			})
		case http.MethodDelete:
			deletes.Add(1)
			committed.Store(false)
			writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{})
		}
	}}
	h := newCmsEntityStoreHarness(t, api)
	config := fmt.Sprintf(`
resource "alicloud_cms_entity_store" "default" {
  workspace_name = %q
}
`, cmsEntityStoreUnitWorkspace)
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: cmsEntityStoreCoreProviderFactories(t, h.client),
		Steps: []resource.TestStep{
			{
				Config:      config,
				ExpectError: regexp.MustCompile(`result of the write is unknown`),
			},
			{
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				Check: func(s *terraform.State) error {
					rs, ok := s.RootModule().Resources[cmsEntityStoreResourceId]
					if !ok || rs.Primary.ID != cmsEntityStoreUnitWorkspace {
						return fmt.Errorf("the failed Create identity was not persisted through Core: %#v", rs)
					}
					if !rs.Primary.Tainted {
						return fmt.Errorf("the failed Create state must remain tainted for replacement or destroy recovery")
					}
					if got := posts.Load(); got != 1 {
						return fmt.Errorf("refresh repeated CreateEntityStore: POST calls = %d, want 1", got)
					}
					return nil
				},
			},
			{
				PreConfig: func() { visible.Store(true) },
				Config:    config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(cmsEntityStoreResourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "id", cmsEntityStoreUnitWorkspace),
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "region_id", "cn-hangzhou"),
					func(s *terraform.State) error {
						if got := posts.Load(); got != 2 {
							return fmt.Errorf("the replacement apply must issue exactly one new POST, got total %d", got)
						}
						if got := deletes.Load(); got != 1 {
							return fmt.Errorf("the replacement apply must delete the old instance once, got %d", got)
						}
						return nil
					},
				),
			},
			{
				Config:  config,
				Destroy: true,
			},
		},
	})
	if got := posts.Load(); got != 2 {
		t.Fatalf("CreateEntityStore calls = %d, want the failed initial call plus one replacement", got)
	}
	if got := deletes.Load(); got != 2 {
		t.Fatalf("DeleteEntityStore calls = %d, want replacement delete plus final cleanup", got)
	}
	if committed.Load() {
		t.Fatal("the recovered destroy did not remove the committed server-side object")
	}
}

// ci:terraform-cli
func TestUnitAliCloudCmsEntityStoreUnconfirmedTimeoutsUpdateThroughCore(t *testing.T) {
	var posts, deletes atomic.Int32
	var committed, visible atomic.Bool
	api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
		switch method {
		case http.MethodPost:
			posts.Add(1)
			committed.Store(true)
			writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{})
		case http.MethodGet:
			if committed.Load() && visible.Load() {
				writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{
					"workspaceName": cmsEntityStoreUnitWorkspace,
					"regionId":      "cn-hangzhou",
				})
				return
			}
			writeCmsEntityStoreJSON(w, http.StatusNotFound, map[string]interface{}{
				"Code":    cmsEntityStoreNotExistPayload,
				"Message": "visibility is still unconfirmed",
			})
		case http.MethodDelete:
			deletes.Add(1)
			committed.Store(false)
			writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{})
		}
	}}
	h := newCmsEntityStoreHarness(t, api)
	config := func(createTimeout string) string {
		return fmt.Sprintf(`
resource "alicloud_cms_entity_store" "default" {
  workspace_name = %q
  timeouts {
    create = %q
  }
}
`, cmsEntityStoreUnitWorkspace, createTimeout)
	}
	updatedConfig := fmt.Sprintf(`
resource "alicloud_cms_entity_store" "default" {
  workspace_name = %q
  timeouts {
    create = "10m"
    delete = "10m"
  }
}
`, cmsEntityStoreUnitWorkspace)
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: cmsEntityStoreCoreProviderFactories(t, h.client),
		Steps: []resource.TestStep{
			{
				Config: config("200ms"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "id", cmsEntityStoreUnitWorkspace),
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "timeouts.create", "200ms"),
					func(s *terraform.State) error {
						rs := s.RootModule().Resources[cmsEntityStoreResourceId]
						if rs == nil || rs.Primary.Tainted {
							return fmt.Errorf("an unconfirmed read-back warning must leave an untainted state for the timeouts-only Update")
						}
						return nil
					},
				),
			},
			{
				Config: updatedConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(cmsEntityStoreResourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "id", cmsEntityStoreUnitWorkspace),
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "timeouts.create", "10m"),
					resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "timeouts.delete", "10m"),
				),
			},
			{
				PreConfig: func() { visible.Store(true) },
				Config:    updatedConfig,
				Check:     resource.TestCheckResourceAttr(cmsEntityStoreResourceId, "region_id", "cn-hangzhou"),
			},
			{
				Config:  updatedConfig,
				Destroy: true,
			},
		},
	})
	if got := posts.Load(); got != 1 {
		t.Fatalf("CreateEntityStore calls = %d, want 1 across refresh, Update and recovery", got)
	}
	if got := deletes.Load(); got != 1 {
		t.Fatalf("DeleteEntityStore calls = %d, want 1 for final cleanup", got)
	}
	if committed.Load() {
		t.Fatal("the final destroy did not remove the mock server-side object")
	}
}

func cmsEntityStoreCoreProviderFactories(t *testing.T, providerClient *client.AliyunClient) map[string]func() (tfprotov5.ProviderServer, error) {
	t.Helper()
	primary := &sdkschema.Provider{}
	primary.SetMeta(providerClient)
	factory, err := provider.ProtoV5ProviderServerFactory(context.Background(), primary)
	if err != nil {
		t.Fatalf("building the muxed provider server: %v", err)
	}
	return map[string]func() (tfprotov5.ProviderServer, error){
		"alicloud": func() (tfprotov5.ProviderServer, error) {
			return factory(), nil
		},
	}
}

// TestUnitAliCloudCmsEntityStoreUnconfirmedReadBackKeepsIdentity covers the
// bounded recovery contract of a create whose read-back never confirmed
// visibility: the created identity and its private unconfirmed marker survive
// unconfirmed refreshes (each refresh consumes one unit of the allowance), the
// first visible read restores the computed region and clears the marker, and
// only then does a NotFound read prove deletion and drop the state.
func TestUnitAliCloudCmsEntityStoreUnconfirmedReadBackKeepsIdentity(t *testing.T) {
	visible := false
	api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
		switch method {
		case http.MethodPost:
			writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{
				"workspaceName": cmsEntityStoreUnitWorkspace,
			})
		case http.MethodGet:
			if !visible {
				writeCmsEntityStoreJSON(w, http.StatusNotFound, map[string]interface{}{
					"Code":      cmsEntityStoreNotExistPayload,
					"Message":   "the entity store does not exist",
					"RequestId": "req-unit-not-found",
				})
				return
			}
			writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{
				"workspaceName": cmsEntityStoreUnitWorkspace,
				"regionId":      "cn-hangzhou",
			})
		default:
			writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{})
		}
	}}
	h := newCmsEntityStoreHarness(t, api)
	ctx := context.Background()

	createResp := h.create(ctx, cmsEntityStoreUnitWorkspace)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("an inconclusive read-back must keep the resource without failing Create: %v", createResp.Diagnostics)
	}
	if !cmsEntityStoreDiagnosticsContainWarning(createResp.Diagnostics, "not visible in GetEntityStore") {
		t.Fatalf("expected the not-yet-visible warning, got %v", createResp.Diagnostics)
	}
	var created cmsEntityStoreUnitModel
	if diags := createResp.State.Get(ctx, &created); diags.HasError() {
		t.Fatalf("reading the created state: %v", diags)
	}
	if created.Id.ValueString() != cmsEntityStoreUnitWorkspace || created.WorkspaceName.ValueString() != cmsEntityStoreUnitWorkspace {
		t.Fatalf("created identity must be retained: id=%q workspace_name=%q", created.Id.ValueString(), created.WorkspaceName.ValueString())
	}
	if !created.RegionId.IsNull() {
		t.Fatalf("unobserved region_id must stay null: %v", created.RegionId)
	}
	marker, markerDiags := createResp.Private.GetKey(ctx, cmsEntityStoreUnconfirmedKey)
	if markerDiags.HasError() || string(marker) != cmsEntityStoreUnconfirmedInitialMarker {
		t.Fatalf("Create must mark the read-back as unconfirmed with its refresh allowance: marker=%q diagnostics=%v", marker, markerDiags)
	}

	// An unconfirmed resource stays destroyable: Delete treats an absent
	// entity store as already deleted.
	deleteResp := h.delete(ctx, createResp, createResp.State)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("an unconfirmed resource must stay destroyable: %v", deleteResp.Diagnostics)
	}

	readResp := h.read(ctx, createResp, createResp.State)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read must not treat an unconfirmed NotFound as deletion or fail the refresh: %v", readResp.Diagnostics)
	}
	if !cmsEntityStoreDiagnosticsContainWarning(readResp.Diagnostics, "not visible") {
		t.Fatalf("Read must surface the unconfirmed visibility as a warning: %v", readResp.Diagnostics)
	}
	var retained cmsEntityStoreUnitModel
	if diags := readResp.State.Get(ctx, &retained); diags.HasError() {
		t.Fatalf("reading the retained state: %v", diags)
	}
	if retained.Id.ValueString() != cmsEntityStoreUnitWorkspace {
		t.Fatalf("an unconfirmed NotFound read must keep the created identity, got %q", retained.Id.ValueString())
	}
	marker, markerDiags = readResp.Private.GetKey(ctx, cmsEntityStoreUnconfirmedKey)
	if markerDiags.HasError() || string(marker) != "1" {
		t.Fatalf("Read must consume one unit of the unconfirmed allowance: marker=%q diagnostics=%v", marker, markerDiags)
	}

	visible = true
	visibleResp := h.read(ctx, readResp, readResp.State)
	if visibleResp.Diagnostics.HasError() {
		t.Fatalf("a visible refresh must recover the entity store: %v", visibleResp.Diagnostics)
	}
	var recovered cmsEntityStoreUnitModel
	if diags := visibleResp.State.Get(ctx, &recovered); diags.HasError() {
		t.Fatalf("reading the recovered state: %v", diags)
	}
	if recovered.Id.ValueString() != cmsEntityStoreUnitWorkspace || recovered.RegionId.ValueString() != "cn-hangzhou" {
		t.Fatalf("the visible refresh must restore the computed region: id=%q region_id=%q", recovered.Id.ValueString(), recovered.RegionId.ValueString())
	}
	marker, markerDiags = visibleResp.Private.GetKey(ctx, cmsEntityStoreUnconfirmedKey)
	if markerDiags.HasError() || len(marker) != 0 {
		t.Fatalf("the visible refresh must clear the unconfirmed marker: marker=%q diagnostics=%v", marker, markerDiags)
	}

	visible = false
	deletedResp := h.read(ctx, visibleResp, visibleResp.State)
	if deletedResp.Diagnostics.HasError() {
		t.Fatalf("a confirmed NotFound after visibility must not error: %v", deletedResp.Diagnostics)
	}
	if !deletedResp.State.Raw.IsNull() {
		t.Fatalf("a confirmed NotFound after visibility must remove the state: %#v", deletedResp.State.Raw)
	}
}

// TestUnitAliCloudCmsEntityStoreUnconfirmedReadBackConvergesToAbsence pins the
// bounded tolerance of the unconfirmed marker: a write whose read-back never
// confirmed visibility may still have applied, so the identity survives the
// early unconfirmed refreshes; once the allowance is exhausted the explicit
// EntityStoreNotExist absence proves the store does not exist, Read drops the
// state and marker, and the next plan recreates the resource instead of
// keeping a phantom identity that only destroy or manual state surgery could
// clear.
func TestUnitAliCloudCmsEntityStoreUnconfirmedReadBackConvergesToAbsence(t *testing.T) {
	var posts atomic.Int32
	api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
		switch method {
		case http.MethodPost:
			posts.Add(1)
			writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{
				"workspaceName": cmsEntityStoreUnitWorkspace,
			})
		case http.MethodGet:
			writeCmsEntityStoreJSON(w, http.StatusNotFound, map[string]interface{}{
				"Code":      cmsEntityStoreNotExistPayload,
				"Message":   "the entity store does not exist",
				"RequestId": "req-unit-not-found",
			})
		default:
			writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{})
		}
	}}
	h := newCmsEntityStoreHarness(t, api)
	ctx := context.Background()

	createResp := h.create(ctx, cmsEntityStoreUnitWorkspace)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("an inconclusive read-back must keep the resource without failing Create: %v", createResp.Diagnostics)
	}
	marker, markerDiags := createResp.Private.GetKey(ctx, cmsEntityStoreUnconfirmedKey)
	if markerDiags.HasError() || string(marker) != cmsEntityStoreUnconfirmedInitialMarker {
		t.Fatalf("Create must mark the read-back as unconfirmed with its refresh allowance: marker=%q diagnostics=%v", marker, markerDiags)
	}

	// The bounded allowance keeps the identity with a warning and counts down.
	state, source := createResp.State, any(createResp)
	for _, wantMarker := range []string{"1", "0"} {
		readResp := h.read(ctx, source, state)
		if readResp.Diagnostics.HasError() {
			t.Fatalf("an unconfirmed refresh within the allowance must not fail: %v", readResp.Diagnostics)
		}
		if !cmsEntityStoreDiagnosticsContainWarning(readResp.Diagnostics, "not visible") {
			t.Fatalf("an unconfirmed refresh within the allowance must warn: %v", readResp.Diagnostics)
		}
		var retained cmsEntityStoreUnitModel
		if diags := readResp.State.Get(ctx, &retained); diags.HasError() {
			t.Fatalf("reading the retained state: %v", diags)
		}
		if retained.Id.ValueString() != cmsEntityStoreUnitWorkspace {
			t.Fatalf("an unconfirmed refresh within the allowance must keep the identity, got %q", retained.Id.ValueString())
		}
		marker, markerDiags = readResp.Private.GetKey(ctx, cmsEntityStoreUnconfirmedKey)
		if markerDiags.HasError() || string(marker) != wantMarker {
			t.Fatalf("the unconfirmed refresh must count the allowance down to %q: marker=%q diagnostics=%v", wantMarker, marker, markerDiags)
		}
		state, source = readResp.State, readResp
	}

	// The next absent refresh exhausts the allowance: the explicit absence
	// answer wins and the state is dropped for the next plan to recreate it.
	exhaustedResp := h.read(ctx, source, state)
	if exhaustedResp.Diagnostics.HasError() {
		t.Fatalf("the absence answer that ends the allowance must not error: %v", exhaustedResp.Diagnostics)
	}
	if !exhaustedResp.State.Raw.IsNull() {
		t.Fatalf("once the unconfirmed allowance is exhausted the state must be removed: %#v", exhaustedResp.State.Raw)
	}
	if posts.Load() != 1 {
		t.Fatalf("refreshing must not create another entity store: POST calls = %d, want 1", posts.Load())
	}
}

// TestUnitAliCloudCmsEntityStoreCreateUnknownOutcomeRetainsIdentity covers a
// Create whose write response is lost: the deterministic workspace identity is
// retained with the unconfirmed marker, an invisible refresh keeps it, and the
// first visible refresh recovers the computed region.
func TestUnitAliCloudCmsEntityStoreCreateUnknownOutcomeRetainsIdentity(t *testing.T) {
	visible := false
	api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
		switch method {
		case http.MethodPost:
			writeCmsEntityStoreJSON(w, http.StatusInternalServerError, map[string]interface{}{
				"Code":      "InternalError",
				"Message":   "the write response was lost",
				"RequestId": "req-unit-unknown",
			})
		case http.MethodGet:
			if !visible {
				writeCmsEntityStoreJSON(w, http.StatusNotFound, map[string]interface{}{
					"Code":      cmsEntityStoreNotExistPayload,
					"Message":   "the entity store does not exist",
					"RequestId": "req-unit-not-found",
				})
				return
			}
			writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{
				"workspaceName": cmsEntityStoreUnitWorkspace,
				"regionId":      "cn-hangzhou",
			})
		default:
			writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{})
		}
	}}
	h := newCmsEntityStoreHarness(t, api)
	ctx := context.Background()

	createResp := h.create(ctx, cmsEntityStoreUnitWorkspace)
	if !createResp.Diagnostics.HasError() || !cmsEntityStoreDiagnosticsContainError(createResp.Diagnostics, "result of the write is unknown") {
		t.Fatalf("a lost write outcome must remain unknown, got %v", createResp.Diagnostics)
	}
	var created cmsEntityStoreUnitModel
	if diags := createResp.State.Get(ctx, &created); diags.HasError() {
		t.Fatalf("reading the retained state: %v", diags)
	}
	if created.Id.ValueString() != cmsEntityStoreUnitWorkspace || created.WorkspaceName.ValueString() != cmsEntityStoreUnitWorkspace {
		t.Fatalf("an unknown outcome must retain the deterministic identity: id=%q workspace_name=%q", created.Id.ValueString(), created.WorkspaceName.ValueString())
	}
	if !created.RegionId.IsNull() {
		t.Fatalf("the unobserved region_id must settle to null: %v", created.RegionId)
	}
	marker, markerDiags := createResp.Private.GetKey(ctx, cmsEntityStoreUnconfirmedKey)
	if markerDiags.HasError() || string(marker) != cmsEntityStoreUnconfirmedInitialMarker {
		t.Fatalf("an unknown outcome must mark the read-back unconfirmed: marker=%q diagnostics=%v", marker, markerDiags)
	}

	readResp := h.read(ctx, createResp, createResp.State)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("an invisible refresh must keep the retained identity without failing the refresh: %v", readResp.Diagnostics)
	}
	if !cmsEntityStoreDiagnosticsContainWarning(readResp.Diagnostics, "not visible") {
		t.Fatalf("an invisible refresh must surface the unconfirmed visibility as a warning: %v", readResp.Diagnostics)
	}
	var retained cmsEntityStoreUnitModel
	if diags := readResp.State.Get(ctx, &retained); diags.HasError() {
		t.Fatalf("reading the retained state: %v", diags)
	}
	if retained.Id.ValueString() != cmsEntityStoreUnitWorkspace {
		t.Fatalf("an invisible refresh must retain the identity, got %q", retained.Id.ValueString())
	}

	visible = true
	recoveredResp := h.read(ctx, readResp, readResp.State)
	if recoveredResp.Diagnostics.HasError() {
		t.Fatalf("a visible refresh must recover the entity store: %v", recoveredResp.Diagnostics)
	}
	var recovered cmsEntityStoreUnitModel
	if diags := recoveredResp.State.Get(ctx, &recovered); diags.HasError() {
		t.Fatalf("reading the recovered state: %v", diags)
	}
	if recovered.RegionId.ValueString() != "cn-hangzhou" {
		t.Fatalf("the visible refresh must restore the computed region, got %q", recovered.RegionId.ValueString())
	}
	marker, markerDiags = recoveredResp.Private.GetKey(ctx, cmsEntityStoreUnconfirmedKey)
	if markerDiags.HasError() || len(marker) != 0 {
		t.Fatalf("the visible refresh must clear the unconfirmed marker: marker=%q diagnostics=%v", marker, markerDiags)
	}
}

// TestUnitAliCloudCmsEntityStoreCreateDefiniteRejectionKeepsStateEmpty pins the
// boundary of the unknown-outcome retention: a definitive client-side rejection
// must not persist the identity.
func TestUnitAliCloudCmsEntityStoreCreateDefiniteRejectionKeepsStateEmpty(t *testing.T) {
	api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
		writeCmsEntityStoreJSON(w, http.StatusBadRequest, map[string]interface{}{
			"Code":      "InvalidParameter",
			"Message":   "the request was rejected",
			"RequestId": "req-unit-rejected",
		})
	}}
	h := newCmsEntityStoreHarness(t, api)
	ctx := context.Background()

	createResp := h.create(ctx, cmsEntityStoreUnitWorkspace)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("a definite rejection must fail Create")
	}
	if cmsEntityStoreDiagnosticsContainError(createResp.Diagnostics, "result of the write is unknown") {
		t.Fatalf("a definite rejection must not be reported as an unknown outcome: %v", createResp.Diagnostics)
	}
	if !createResp.State.Raw.IsNull() {
		t.Fatalf("a definite rejection must not persist the identity: %#v", createResp.State.Raw)
	}
}

// TestUnitAliCloudCmsEntityStoreReadDoesNotTreatUnrelated404AsDeletion pins the
// precise NotFound classification: only the contract absence codes may clear
// state; an unrelated 404 or a message mentioning NotFound keeps the identity
// and surfaces the error.
func TestUnitAliCloudCmsEntityStoreReadDoesNotTreatUnrelated404AsDeletion(t *testing.T) {
	for _, payload := range []map[string]interface{}{
		{"Code": "InvalidRoute", "Message": "gateway route not found", "RequestId": "req-unit-route"},
		{"Code": "Forbidden.RAM", "Message": "ResourceNotFound in policy evaluation", "RequestId": "req-unit-auth"},
	} {
		api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
			status := http.StatusNotFound
			if payload["Code"] == "Forbidden.RAM" {
				status = http.StatusForbidden
			}
			writeCmsEntityStoreJSON(w, status, payload)
		}}
		h := newCmsEntityStoreHarness(t, api)
		ctx := context.Background()
		state := h.stateWithWorkspace(ctx, cmsEntityStoreUnitWorkspace, "cn-hangzhou")

		readResp := h.read(ctx, nil, state)
		if !readResp.Diagnostics.HasError() {
			t.Fatalf("a non-absence error (%v) must be reported as an error", payload["Code"])
		}
		var retained cmsEntityStoreUnitModel
		if diags := readResp.State.Get(ctx, &retained); diags.HasError() {
			t.Fatalf("reading the retained state: %v", diags)
		}
		if retained.Id.ValueString() != cmsEntityStoreUnitWorkspace {
			t.Fatalf("a non-absence error (%v) must not clear state, got id=%q", payload["Code"], retained.Id.ValueString())
		}
	}
}

// TestUnitAliCloudCmsEntityStoreDeletePinpointsAbsenceHandling covers the
// Delete callback: the two contract absence codes are treated as already
// deleted, while a real error is reported.
func TestUnitAliCloudCmsEntityStoreDeletePinpointsAbsenceHandling(t *testing.T) {
	for _, code := range []string{cmsEntityStoreNotExistPayload, "WorkspaceNotExist"} {
		t.Run(code, func(t *testing.T) {
			api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
				if method != http.MethodDelete {
					t.Fatalf("unexpected %s request", method)
				}
				writeCmsEntityStoreJSON(w, http.StatusNotFound, map[string]interface{}{
					"Code":      code,
					"Message":   "absent",
					"RequestId": "req-unit-delete-absent",
				})
			}}
			h := newCmsEntityStoreHarness(t, api)
			ctx := context.Background()
			resp := h.delete(ctx, nil, h.stateWithWorkspace(ctx, cmsEntityStoreUnitWorkspace, "cn-hangzhou"))
			if resp.Diagnostics.HasError() {
				t.Fatalf("Delete must treat %s as already deleted: %v", code, resp.Diagnostics)
			}
		})
	}

	api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
		writeCmsEntityStoreJSON(w, http.StatusBadRequest, map[string]interface{}{
			"Code":      "InvalidParameter",
			"Message":   "delete rejected",
			"RequestId": "req-unit-delete-error",
		})
	}}
	h := newCmsEntityStoreHarness(t, api)
	ctx := context.Background()
	errorResp := h.delete(ctx, nil, h.stateWithWorkspace(ctx, cmsEntityStoreUnitWorkspace, "cn-hangzhou"))
	if !errorResp.Diagnostics.HasError() {
		t.Fatal("Delete must report a real error instead of swallowing it")
	}

	unrelatedAPI := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
		writeCmsEntityStoreJSON(w, http.StatusNotFound, map[string]interface{}{
			"Code":      "InvalidRoute",
			"Message":   "gateway route not found",
			"RequestId": "req-unit-delete-route",
		})
	}}
	unrelatedHarness := newCmsEntityStoreHarness(t, unrelatedAPI)
	unrelatedResp := unrelatedHarness.delete(ctx, nil, unrelatedHarness.stateWithWorkspace(ctx, cmsEntityStoreUnitWorkspace, "cn-hangzhou"))
	if !unrelatedResp.Diagnostics.HasError() {
		t.Fatal("Delete must report an unrelated 404 instead of treating it as deleted")
	}
}

// TestUnitAliCloudCmsEntityStoreCreateThrottledRejectionDoesNotRetainIdentity
// pins the boundary between a throttled rejection (the write was not applied)
// and an unknown write outcome.
func TestUnitAliCloudCmsEntityStoreCreateThrottledRejectionDoesNotRetainIdentity(t *testing.T) {
	api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
		writeCmsEntityStoreJSON(w, http.StatusTooManyRequests, map[string]interface{}{
			"Code":      "Throttling",
			"Message":   "request throttled",
			"RequestId": "req-unit-throttled",
		})
	}}
	h := newCmsEntityStoreHarness(t, api)
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	createResp := h.create(ctx, cmsEntityStoreUnitWorkspace)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("a persistent throttle must fail Create")
	}
	if cmsEntityStoreDiagnosticsContainError(createResp.Diagnostics, "result of the write is unknown") {
		t.Fatalf("a throttled rejection must not be reported as an unknown outcome: %v", createResp.Diagnostics)
	}
	if !createResp.State.Raw.IsNull() {
		t.Fatalf("a throttled rejection must not persist the identity: %#v", createResp.State.Raw)
	}
}

// TestUnitAliCloudCmsEntityStoreWorkspaceAbsentSharesUnconfirmedTolerance pins
// the consistent WorkspaceNotExist semantics of Create and Read: a create whose
// read-back answers WorkspaceNotExist keeps the identity with a warning and the
// unconfirmed marker, and the following refreshes consume the same bounded
// allowance before the absence answer removes the state. A confirmed resource
// without the marker still converges on WorkspaceNotExist immediately.
func TestUnitAliCloudCmsEntityStoreWorkspaceAbsentSharesUnconfirmedTolerance(t *testing.T) {
	var posts atomic.Int32
	api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
		switch method {
		case http.MethodPost:
			posts.Add(1)
			writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{
				"workspaceName": cmsEntityStoreUnitWorkspace,
			})
		default:
			writeCmsEntityStoreJSON(w, http.StatusNotFound, map[string]interface{}{
				"Code":      "WorkspaceNotExist",
				"Message":   "the parent workspace does not exist",
				"RequestId": "req-unit-workspace-absent",
			})
		}
	}}
	h := newCmsEntityStoreHarness(t, api)

	// Bound the Create read-back budget so the test does not wait the full
	// read-back window: the POST succeeds while the read-back keeps observing
	// the parent workspace absence.
	createCtx, cancelCreate := context.WithTimeout(context.Background(), 1200*time.Millisecond)
	defer cancelCreate()
	createResp := h.create(createCtx, cmsEntityStoreUnitWorkspace)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("a WorkspaceNotExist read-back must keep the created resource without failing Create: %v", createResp.Diagnostics)
	}
	if !cmsEntityStoreDiagnosticsContainWarning(createResp.Diagnostics, "not visible in GetEntityStore") {
		t.Fatalf("Create must surface the unconfirmed WorkspaceNotExist read-back as a warning: %v", createResp.Diagnostics)
	}
	var created cmsEntityStoreUnitModel
	if diags := createResp.State.Get(context.Background(), &created); diags.HasError() {
		t.Fatalf("reading the created state: %v", diags)
	}
	if created.Id.ValueString() != cmsEntityStoreUnitWorkspace || created.WorkspaceName.ValueString() != cmsEntityStoreUnitWorkspace {
		t.Fatalf("Create must retain the identity on WorkspaceNotExist: id=%q workspace_name=%q", created.Id.ValueString(), created.WorkspaceName.ValueString())
	}
	if !created.RegionId.IsNull() {
		t.Fatalf("the unobserved region_id must stay null: %v", created.RegionId)
	}
	marker, markerDiags := createResp.Private.GetKey(context.Background(), cmsEntityStoreUnconfirmedKey)
	if markerDiags.HasError() || string(marker) != cmsEntityStoreUnconfirmedInitialMarker {
		t.Fatalf("Create must mark the WorkspaceNotExist read-back as unconfirmed: marker=%q diagnostics=%v", marker, markerDiags)
	}

	// Read applies the same tolerance: the identity survives the allowance with
	// a warning and counts down, then the absence answer removes the state.
	readState, source := createResp.State, any(createResp)
	for _, wantMarker := range []string{"1", "0"} {
		readResp := h.read(context.Background(), source, readState)
		if readResp.Diagnostics.HasError() {
			t.Fatalf("an unconfirmed WorkspaceNotExist refresh within the allowance must not fail: %v", readResp.Diagnostics)
		}
		if !cmsEntityStoreDiagnosticsContainWarning(readResp.Diagnostics, "not visible") {
			t.Fatalf("an unconfirmed WorkspaceNotExist refresh within the allowance must warn: %v", readResp.Diagnostics)
		}
		var retained cmsEntityStoreUnitModel
		if diags := readResp.State.Get(context.Background(), &retained); diags.HasError() {
			t.Fatalf("reading the retained state: %v", diags)
		}
		if retained.Id.ValueString() != cmsEntityStoreUnitWorkspace {
			t.Fatalf("an unconfirmed WorkspaceNotExist refresh within the allowance must keep the identity, got %q", retained.Id.ValueString())
		}
		marker, markerDiags = readResp.Private.GetKey(context.Background(), cmsEntityStoreUnconfirmedKey)
		if markerDiags.HasError() || string(marker) != wantMarker {
			t.Fatalf("the unconfirmed refresh must count the allowance down to %q: marker=%q diagnostics=%v", wantMarker, marker, markerDiags)
		}
		readState, source = readResp.State, readResp
	}
	exhaustedResp := h.read(context.Background(), source, readState)
	if exhaustedResp.Diagnostics.HasError() {
		t.Fatalf("the WorkspaceNotExist answer that ends the allowance must not error: %v", exhaustedResp.Diagnostics)
	}
	if !exhaustedResp.State.Raw.IsNull() {
		t.Fatalf("once the unconfirmed allowance is exhausted WorkspaceNotExist must remove the state: %#v", exhaustedResp.State.Raw)
	}
	if posts.Load() != 1 {
		t.Fatalf("refreshing must not create another entity store: POST calls = %d, want 1", posts.Load())
	}

	// A confirmed resource without the marker converges on WorkspaceNotExist
	// immediately.
	confirmedState := h.stateWithWorkspace(context.Background(), cmsEntityStoreUnitWorkspace, "cn-hangzhou")
	confirmedResp := h.read(context.Background(), nil, confirmedState)
	if confirmedResp.Diagnostics.HasError() {
		t.Fatalf("a confirmed WorkspaceNotExist read must not fail: %v", confirmedResp.Diagnostics)
	}
	if !confirmedResp.State.Raw.IsNull() {
		t.Fatalf("a confirmed WorkspaceNotExist read must remove the state: %#v", confirmedResp.State.Raw)
	}
}

// TestUnitAliCloudCmsEntityStoreCreateReadBackBudgetExpiryIsUnconfirmedWarning
// pins the read-back deadline contract: once CreateEntityStore succeeded, a
// read-back budget that runs out while the store is still not visible leaves
// visibility unconfirmed, so Create warns and keeps the identity with its marker
// instead of reporting a create failure.
func TestUnitAliCloudCmsEntityStoreCreateReadBackBudgetExpiryIsUnconfirmedWarning(t *testing.T) {
	var posts atomic.Int32
	api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
		switch method {
		case http.MethodPost:
			posts.Add(1)
			writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{
				"workspaceName": cmsEntityStoreUnitWorkspace,
			})
		default:
			writeCmsEntityStoreJSON(w, http.StatusNotFound, map[string]interface{}{
				"Code":      cmsEntityStoreNotExistPayload,
				"Message":   "the entity store does not exist",
				"RequestId": "req-unit-not-found",
			})
		}
	}}
	h := newCmsEntityStoreHarness(t, api)

	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 1200*time.Millisecond)
	defer cancel()
	createResp := h.create(ctx, cmsEntityStoreUnitWorkspace)
	elapsed := time.Since(start)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("an expired read-back budget must not fail Create: %v", createResp.Diagnostics)
	}
	if !cmsEntityStoreDiagnosticsContainWarning(createResp.Diagnostics, "not visible in GetEntityStore") {
		t.Fatalf("an expired read-back budget must warn that visibility is unconfirmed: %v", createResp.Diagnostics)
	}
	if elapsed > 5*time.Second {
		t.Fatalf("Create should stop at the read-back budget, took %s", elapsed)
	}
	var created cmsEntityStoreUnitModel
	if diags := createResp.State.Get(context.Background(), &created); diags.HasError() {
		t.Fatalf("reading the created state: %v", diags)
	}
	if created.Id.ValueString() != cmsEntityStoreUnitWorkspace || created.WorkspaceName.ValueString() != cmsEntityStoreUnitWorkspace {
		t.Fatalf("an expired read-back budget must retain the identity: id=%q workspace_name=%q", created.Id.ValueString(), created.WorkspaceName.ValueString())
	}
	if !created.RegionId.IsNull() {
		t.Fatalf("the unobserved region_id must stay null: %v", created.RegionId)
	}
	marker, markerDiags := createResp.Private.GetKey(context.Background(), cmsEntityStoreUnconfirmedKey)
	if markerDiags.HasError() || string(marker) != cmsEntityStoreUnconfirmedInitialMarker {
		t.Fatalf("an expired read-back budget must set the unconfirmed marker: marker=%q diagnostics=%v", marker, markerDiags)
	}
	if posts.Load() != 1 {
		t.Fatalf("the create must be sent once: POST calls = %d, want 1", posts.Load())
	}
}

// TestUnitAliCloudCmsEntityStoreCreatePreSendFailureKeepsStateEmpty pins the
// boundary between an unknown write outcome and a request that provably never
// reached the service: a dial failure, an unfollowed redirect and a TLS
// handshake answer that never looked like TLS are definitive rejections and
// must not retain the identity or the unconfirmed marker.
func TestUnitAliCloudCmsEntityStoreCreatePreSendFailureKeepsStateEmpty(t *testing.T) {
	t.Run("dial failure", func(t *testing.T) {
		server := httptest.NewServer(&cmsEntityStoreFakeAPI{handler: func(string, http.ResponseWriter, *http.Request) {}})
		endpoint := strings.TrimPrefix(server.URL, "http://")
		server.Close()
		h := newCmsEntityStoreHarnessForEndpoint(t, endpoint)
		ctx := context.Background()

		createResp := h.create(ctx, cmsEntityStoreUnitWorkspace)
		if !createResp.Diagnostics.HasError() {
			t.Fatal("a dial failure must fail Create")
		}
		if cmsEntityStoreDiagnosticsContainError(createResp.Diagnostics, "result of the write is unknown") {
			t.Fatalf("a request that never reached the service must not be reported as an unknown outcome: %v", createResp.Diagnostics)
		}
		if !createResp.State.Raw.IsNull() {
			t.Fatalf("a request that never reached the service must not persist the identity: %#v", createResp.State.Raw)
		}
	})

	t.Run("unfollowed redirect", func(t *testing.T) {
		api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Location", "http://redirect.invalid/entitystore")
			w.WriteHeader(http.StatusFound)
		}}
		h := newCmsEntityStoreHarness(t, api)
		ctx := context.Background()

		createResp := h.create(ctx, cmsEntityStoreUnitWorkspace)
		if !createResp.Diagnostics.HasError() {
			t.Fatal("an unfollowed redirect must fail Create")
		}
		if cmsEntityStoreDiagnosticsContainError(createResp.Diagnostics, "result of the write is unknown") {
			t.Fatalf("an unfollowed redirect must not be reported as an unknown outcome: %v", createResp.Diagnostics)
		}
		if !createResp.State.Raw.IsNull() {
			t.Fatalf("an unfollowed redirect must not persist the identity: %#v", createResp.State.Raw)
		}
	})

	// A TLS handshake that fails because the server answered with a non-TLS
	// first record is the only RecordHeaderError shape that proves the request
	// was never sent: Go reports it with Conn set to the underlying connection.
	// The answer deliberately does not start with "HTTP/": net/http rewrites a
	// plaintext HTTP answer into its own scheme-mismatch error instead of
	// surfacing the typed RecordHeaderError.
	t.Run("non-TLS first handshake record", func(t *testing.T) {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("starting the non-TLS endpoint: %s", err)
		}
		t.Cleanup(func() { _ = listener.Close() })
		go func() {
			for {
				conn, acceptErr := listener.Accept()
				if acceptErr != nil {
					return
				}
				go func(conn net.Conn) {
					defer conn.Close()
					_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
					hello := make([]byte, 4096)
					_, _ = conn.Read(hello)
					_, _ = conn.Write([]byte("SSH-2.0-not-a-tls-server\r\n"))
				}(conn)
			}
		}()
		h := newCmsEntityStoreHarnessForEndpointProtocol(t, listener.Addr().String(), "HTTPS")
		ctx := context.Background()

		createResp := h.create(ctx, cmsEntityStoreUnitWorkspace)
		if !createResp.Diagnostics.HasError() {
			t.Fatal("a handshake that never looked like TLS must fail Create")
		}
		if cmsEntityStoreDiagnosticsContainError(createResp.Diagnostics, "result of the write is unknown") {
			t.Fatalf("a non-TLS handshake answer proves the request was never sent and must not be reported as an unknown outcome: %v", createResp.Diagnostics)
		}
		if !createResp.State.Raw.IsNull() {
			t.Fatalf("a non-TLS handshake answer must not persist the identity: %#v", createResp.State.Raw)
		}
	})
}

// TestUnitAliCloudCmsEntityStoreCreateCancelRaceNeverDropsDeliveredIdentity
// pins the create timeout race: when the operation context ends while a
// delivered attempt is still in flight and that attempt settles after the retry
// loop stopped waiting, Create must keep the deterministic identity with the
// unconfirmed marker instead of failing as a definite rejection and leaving an
// orphan.
func TestUnitAliCloudCmsEntityStoreCreateCancelRaceNeverDropsDeliveredIdentity(t *testing.T) {
	const iterations = 100
	for i := 0; i < iterations; i++ {
		arrived := make(chan struct{})
		release := make(chan struct{})
		var arrivedOnce sync.Once
		api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
			switch method {
			case http.MethodPost:
				arrivedOnce.Do(func() { close(arrived) })
				<-release
				writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{
					"workspaceName": cmsEntityStoreUnitWorkspace,
				})
			case http.MethodGet:
				writeCmsEntityStoreJSON(w, http.StatusNotFound, map[string]interface{}{
					"Code":      cmsEntityStoreNotExistPayload,
					"Message":   "the entity store does not exist",
					"RequestId": "req-unit-not-found",
				})
			default:
				writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{})
			}
		}}
		h := newCmsEntityStoreHarness(t, api)
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan *frameworkresource.CreateResponse, 1)
		go func() {
			done <- h.create(ctx, cmsEntityStoreUnitWorkspace)
		}()
		select {
		case <-arrived:
		case <-time.After(5 * time.Second):
			cancel()
			close(release)
			t.Fatalf("iteration %d: the create request never reached the endpoint", i)
		}
		cancel()
		close(release)
		var createResp *frameworkresource.CreateResponse
		select {
		case createResp = <-done:
		case <-time.After(10 * time.Second):
			t.Fatalf("iteration %d: Create did not return after cancellation", i)
		}
		if createResp.State.Raw.IsNull() {
			t.Fatalf("iteration %d: a delivered CreateEntityStore must not drop the identity: diagnostics=%v", i, createResp.Diagnostics)
		}
		var created cmsEntityStoreUnitModel
		if diags := createResp.State.Get(context.Background(), &created); diags.HasError() {
			t.Fatalf("iteration %d: reading the retained state: %v", i, diags)
		}
		if created.Id.ValueString() != cmsEntityStoreUnitWorkspace {
			t.Fatalf("iteration %d: the retained identity must be the workspace name, got %q", i, created.Id.ValueString())
		}
		marker, markerDiags := createResp.Private.GetKey(context.Background(), cmsEntityStoreUnconfirmedKey)
		if markerDiags.HasError() || string(marker) != cmsEntityStoreUnconfirmedInitialMarker {
			t.Fatalf("iteration %d: a delivered create whose read-back never ran must keep the unconfirmed marker: marker=%q diagnostics=%v", i, marker, markerDiags)
		}
	}
}

// TestUnitAliCloudCmsEntityStoreReadRejectsEmptyMessageErrorEnvelope pins the
// business envelope check on 2xx responses: a body that reports a failure Code
// or Success=false must not be read as an existing entity store just because its
// Message is missing, null or empty; the contract absence code still maps to
// NotFound.
func TestUnitAliCloudCmsEntityStoreReadRejectsEmptyMessageErrorEnvelope(t *testing.T) {
	for _, tc := range []struct {
		name    string
		payload map[string]interface{}
	}{
		{name: "failure code with empty message", payload: map[string]interface{}{"Code": "InternalError", "Message": ""}},
		{name: "failure code without message", payload: map[string]interface{}{"Code": "InternalError"}},
		{name: "success false with null message", payload: map[string]interface{}{"Success": false, "Message": nil}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
				writeCmsEntityStoreJSON(w, http.StatusOK, tc.payload)
			}}
			h := newCmsEntityStoreHarness(t, api)
			ctx := context.Background()
			state := h.stateWithWorkspace(ctx, cmsEntityStoreUnitWorkspace, "cn-hangzhou")

			readResp := h.read(ctx, nil, state)
			if !readResp.Diagnostics.HasError() {
				t.Fatalf("a 2xx error envelope must fail Read instead of being read as an entity store: %v", readResp.Diagnostics)
			}
			var retained cmsEntityStoreUnitModel
			if diags := readResp.State.Get(ctx, &retained); diags.HasError() {
				t.Fatalf("reading the retained state: %v", diags)
			}
			if retained.Id.ValueString() != cmsEntityStoreUnitWorkspace {
				t.Fatalf("a 2xx error envelope must not clear the state, got id=%q", retained.Id.ValueString())
			}
		})
	}

	api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
		writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{
			"Code":      cmsEntityStoreNotExistPayload,
			"Message":   "",
			"RequestId": "req-unit-envelope-absent",
		})
	}}
	h := newCmsEntityStoreHarness(t, api)
	ctx := context.Background()
	absentResp := h.read(ctx, nil, h.stateWithWorkspace(ctx, cmsEntityStoreUnitWorkspace, "cn-hangzhou"))
	if absentResp.Diagnostics.HasError() {
		t.Fatalf("the contract absence code in a 2xx envelope must map to NotFound, not an error: %v", absentResp.Diagnostics)
	}
	if !absentResp.State.Raw.IsNull() {
		t.Fatalf("the contract absence code in a 2xx envelope must remove the state: %#v", absentResp.State.Raw)
	}
}

// TestUnitAliCloudCmsEntityStoreDeleteRejectsEmptyMessageErrorEnvelope pins the
// business envelope check on Delete: a 2xx body reporting a failure must not be
// treated as a completed delete, while the contract absence code still counts as
// already deleted.
func TestUnitAliCloudCmsEntityStoreDeleteRejectsEmptyMessageErrorEnvelope(t *testing.T) {
	for _, tc := range []struct {
		name    string
		payload map[string]interface{}
	}{
		{name: "failure code with empty message", payload: map[string]interface{}{"Code": "InternalError", "Message": ""}},
		{name: "success false with null message", payload: map[string]interface{}{"Success": false, "Message": nil}},
		{name: "unrelated failure code", payload: map[string]interface{}{"Code": "InvalidRoute", "Message": ""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
				writeCmsEntityStoreJSON(w, http.StatusOK, tc.payload)
			}}
			h := newCmsEntityStoreHarness(t, api)
			ctx := context.Background()
			resp := h.delete(ctx, nil, h.stateWithWorkspace(ctx, cmsEntityStoreUnitWorkspace, "cn-hangzhou"))
			if !resp.Diagnostics.HasError() {
				t.Fatalf("a 2xx error envelope must fail Delete instead of being treated as deleted: %v", resp.Diagnostics)
			}
		})
	}

	api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
		writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{
			"Code":      cmsEntityStoreNotExistPayload,
			"Message":   "",
			"RequestId": "req-unit-envelope-delete-absent",
		})
	}}
	h := newCmsEntityStoreHarness(t, api)
	ctx := context.Background()
	absentResp := h.delete(ctx, nil, h.stateWithWorkspace(ctx, cmsEntityStoreUnitWorkspace, "cn-hangzhou"))
	if absentResp.Diagnostics.HasError() {
		t.Fatalf("the contract absence code in a 2xx envelope must count as deleted: %v", absentResp.Diagnostics)
	}
}

// TestUnitAliCloudCmsEntityStoreAbsenceRequiresExactContractCode pins the
// absence classification: only an exact contract code in a structured error
// field (SDKError code or the gateway payload code) with a 404 status or a 2xx
// business envelope error counts as absent. Unrelated rejections whose message
// merely echoes a code literal, and code prefixes, keep the resource and report
// the error.
func TestUnitAliCloudCmsEntityStoreAbsenceRequiresExactContractCode(t *testing.T) {
	rejections := []struct {
		name    string
		status  int
		payload map[string]interface{}
	}{
		{
			name:   "forbidden message echoing the absence code",
			status: http.StatusForbidden,
			payload: map[string]interface{}{
				"Code":    "Forbidden.RAM",
				"Message": "the workspace tfacc-cms-entity-store-unit EntityStoreNotExist is not authorized",
			},
		},
		{
			name:   "code prefix only",
			status: http.StatusNotFound,
			payload: map[string]interface{}{
				"Code":    "EntityStore",
				"Message": "gateway route mismatch",
			},
		},
		{
			name:   "unrelated 404 message mentioning the absence code",
			status: http.StatusNotFound,
			payload: map[string]interface{}{
				"Code":    "InvalidRoute",
				"Message": "route for EntityStoreNotExist not matched (WorkspaceNotExist)",
			},
		},
	}
	for _, tc := range rejections {
		t.Run(tc.name, func(t *testing.T) {
			api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
				writeCmsEntityStoreJSON(w, tc.status, tc.payload)
			}}
			h := newCmsEntityStoreHarness(t, api)
			ctx := context.Background()
			state := h.stateWithWorkspace(ctx, cmsEntityStoreUnitWorkspace, "cn-hangzhou")

			readResp := h.read(ctx, nil, state)
			if !readResp.Diagnostics.HasError() {
				t.Fatalf("a non-absence rejection must fail Read instead of clearing the state: %v", readResp.Diagnostics)
			}
			var retained cmsEntityStoreUnitModel
			if diags := readResp.State.Get(ctx, &retained); diags.HasError() {
				t.Fatalf("reading the retained state: %v", diags)
			}
			if retained.Id.ValueString() != cmsEntityStoreUnitWorkspace {
				t.Fatalf("a non-absence rejection must not clear the state, got id=%q", retained.Id.ValueString())
			}
			deleteResp := h.delete(ctx, nil, state)
			if !deleteResp.Diagnostics.HasError() {
				t.Fatalf("Delete must report the rejection instead of treating it as deleted: %v", deleteResp.Diagnostics)
			}
		})
	}

	absences := []struct {
		name    string
		payload map[string]interface{}
	}{
		{
			name: "gateway payload workspace absence",
			payload: map[string]interface{}{
				"schemaVersion": "v1",
				"message":       "The specified workspace tfacc-cms-entity-store-unit does not exist.",
				"error_code":    "WorkspaceNotExist",
				"status_code":   404,
				"request_id":    "req-unit-real-404",
			},
		},
		{
			name: "gateway payload entity store absence",
			payload: map[string]interface{}{
				"schemaVersion": "v1",
				"message":       "The entity store of workspace tfacc-cms-entity-store-unit is absent.",
				"error_code":    "EntityStoreNotExist",
				"status_code":   404,
				"request_id":    "req-unit-real-404",
			},
		},
	}
	for _, tc := range absences {
		t.Run(tc.name, func(t *testing.T) {
			api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
				writeCmsEntityStoreJSON(w, http.StatusNotFound, tc.payload)
			}}
			h := newCmsEntityStoreHarness(t, api)
			ctx := context.Background()
			state := h.stateWithWorkspace(ctx, cmsEntityStoreUnitWorkspace, "cn-hangzhou")

			readResp := h.read(ctx, nil, state)
			if readResp.Diagnostics.HasError() {
				t.Fatalf("the documented absence answer must converge Read: %v", readResp.Diagnostics)
			}
			if !readResp.State.Raw.IsNull() {
				t.Fatalf("the documented absence answer must remove the state: %#v", readResp.State.Raw)
			}
			deleteResp := h.delete(ctx, nil, state)
			if deleteResp.Diagnostics.HasError() {
				t.Fatalf("the documented absence answer must count as deleted: %v", deleteResp.Diagnostics)
			}
		})
	}
}

// TestUnitAliCloudCmsEntityStoreCreatePostSendTransportFailureKeepsIdentity pins
// the unknown-outcome boundary after the request was sent: a transport failure
// while reading the response (the server closed the connection without an
// answer) may still have applied the write and must retain the identity with the
// unconfirmed marker instead of reporting a definitive rejection.
func TestUnitAliCloudCmsEntityStoreCreatePostSendTransportFailureKeepsIdentity(t *testing.T) {
	api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
		if method == http.MethodPost {
			if hijacker, ok := w.(http.Hijacker); ok {
				conn, _, err := hijacker.Hijack()
				if err == nil {
					_ = conn.Close()
					return
				}
			}
		}
		writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{})
	}}
	h := newCmsEntityStoreHarness(t, api)
	ctx := context.Background()

	createResp := h.create(ctx, cmsEntityStoreUnitWorkspace)
	if !createResp.Diagnostics.HasError() || !cmsEntityStoreDiagnosticsContainError(createResp.Diagnostics, "result of the write is unknown") {
		t.Fatalf("a post-send transport failure must keep the outcome unknown, got %v", createResp.Diagnostics)
	}
	var created cmsEntityStoreUnitModel
	if diags := createResp.State.Get(ctx, &created); diags.HasError() {
		t.Fatalf("reading the retained state: %v", diags)
	}
	if created.Id.ValueString() != cmsEntityStoreUnitWorkspace {
		t.Fatalf("a post-send transport failure must retain the deterministic identity, got %q", created.Id.ValueString())
	}
	marker, markerDiags := createResp.Private.GetKey(ctx, cmsEntityStoreUnconfirmedKey)
	if markerDiags.HasError() || string(marker) != cmsEntityStoreUnconfirmedInitialMarker {
		t.Fatalf("a post-send transport failure must mark the read-back unconfirmed: marker=%q diagnostics=%v", marker, markerDiags)
	}
}

// TestUnitAliCloudCmsEntityStoreCreateResponseRecordHeaderErrorKeepsIdentity
// checks for TLS errors after delivery. The server completes the TLS
// handshake and receives the POST, then writes a raw record header the client
// cannot parse (a wrong record version or an oversized length). Go reports
// tls.RecordHeaderError with a nil Conn for both, which proves nothing about
// delivery, so Create must keep the deterministic identity with the unconfirmed
// marker instead of reporting a definitive rejection.
//
// The case needs the test server certificate trusted by the system root pool,
// which Go reads from SSL_CERT_FILE once per process; it re-runs itself in a
// child test process so no other test can load the pool first.
func TestUnitAliCloudCmsEntityStoreCreateResponseRecordHeaderErrorKeepsIdentity(t *testing.T) {
	const helperEnv = "CMS_ENTITY_STORE_TLS_RECORD_HELPER"
	if os.Getenv(helperEnv) != "1" {
		command := exec.Command(os.Args[0], "-test.run=^TestUnitAliCloudCmsEntityStoreCreateResponseRecordHeaderErrorKeepsIdentity$")
		for _, entry := range os.Environ() {
			if !strings.HasPrefix(entry, helperEnv+"=") {
				command.Env = append(command.Env, entry)
			}
		}
		command.Env = append(command.Env, helperEnv+"=1")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("the isolated TLS record-header run failed: %s\n%s", err, output)
		}
		return
	}

	for _, tc := range []struct {
		name   string
		record [5]byte
	}{
		// A record version other than 0x0303 is wrong for both TLS 1.2 and TLS 1.3.
		{name: "wrong version", record: [5]byte{0x17, 0x03, 0x01, 0x00, 0x00}},
		// A length above the maximum ciphertext overflows the record layer.
		{name: "oversized record", record: [5]byte{0x17, 0x03, 0x03, 0xff, 0xff}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var posts atomic.Int32
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost {
					writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{})
					return
				}
				posts.Add(1)
				hijacker, ok := w.(http.Hijacker)
				if !ok {
					t.Errorf("the TLS test server cannot hijack the delivered connection")
					return
				}
				conn, _, err := hijacker.Hijack()
				if err != nil {
					t.Errorf("hijacking the delivered TLS connection: %s", err)
					return
				}
				defer conn.Close()
				tlsConn, ok := conn.(*tls.Conn)
				if !ok {
					t.Errorf("the hijacked connection is %T, want *tls.Conn", conn)
					return
				}
				// Write the malformed record header on the raw connection so the
				// client's record layer, not the HTTP server, raises the error.
				raw := tlsConn.NetConn()
				if _, err := raw.Write(tc.record[:]); err != nil {
					t.Errorf("writing the malformed record header: %s", err)
					return
				}
				_ = raw.Close()
			}))
			t.Cleanup(server.Close)
			certificatePath := filepath.Join(t.TempDir(), "ca.pem")
			certificatePEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
			if err := os.WriteFile(certificatePath, certificatePEM, 0600); err != nil {
				t.Fatalf("writing the trusted test certificate: %s", err)
			}
			t.Setenv("SSL_CERT_FILE", certificatePath)

			h := newCmsEntityStoreHarnessForEndpointProtocol(t, strings.TrimPrefix(server.URL, "https://"), "HTTPS")
			ctx := context.Background()
			createResp := h.create(ctx, cmsEntityStoreUnitWorkspace)
			if posts.Load() == 0 {
				t.Fatalf("the POST was not delivered before the response header was corrupted: %v", createResp.Diagnostics)
			}
			if !createResp.Diagnostics.HasError() || !cmsEntityStoreDiagnosticsContainError(createResp.Diagnostics, "result of the write is unknown") {
				t.Fatalf("a response-phase record-header error must keep the outcome unknown, got %v", createResp.Diagnostics)
			}
			var created cmsEntityStoreUnitModel
			if diags := createResp.State.Get(ctx, &created); diags.HasError() {
				t.Fatalf("reading the retained state: %v", diags)
			}
			if created.Id.ValueString() != cmsEntityStoreUnitWorkspace {
				t.Fatalf("a response-phase record-header error must retain the deterministic identity, got %q", created.Id.ValueString())
			}
			if !created.RegionId.IsNull() {
				t.Fatalf("a response-phase record-header error must not fabricate a region, got %q", created.RegionId.ValueString())
			}
			marker, markerDiags := createResp.Private.GetKey(ctx, cmsEntityStoreUnconfirmedKey)
			if markerDiags.HasError() || string(marker) != cmsEntityStoreUnconfirmedInitialMarker {
				t.Fatalf("a response-phase record-header error must mark the read-back unconfirmed: marker=%q diagnostics=%v", marker, markerDiags)
			}
		})
	}
}

// TestUnitAliCloudCmsEntityStoreCreateNonJSONRejectionIsDefinitive checks how
// the ROA helper handles errors. It decodes the body before checking the status,
// so a 3xx/4xx rejection with a non-JSON body arrives as a decode error that
// still carries the HTTP status. Create must treat that answer as a definitive
// rejection without writing any identity, while a 2xx answer whose body cannot
// be decoded stays an unknown outcome that keeps the identity.
func TestUnitAliCloudCmsEntityStoreCreateNonJSONRejectionIsDefinitive(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		headers map[string]string
		body    string
	}{
		{
			name:    "400 html body",
			status:  http.StatusBadRequest,
			headers: map[string]string{"Content-Type": "text/html"},
			body:    "<html><body>Bad Request</body></html>",
		},
		{
			name:    "403 plain text body",
			status:  http.StatusForbidden,
			headers: map[string]string{"Content-Type": "text/plain"},
			body:    "Forbidden",
		},
		{
			name:    "302 redirect plain text body",
			status:  http.StatusFound,
			headers: map[string]string{"Location": "http://redirect.invalid/entitystore", "Content-Type": "text/plain"},
			body:    "Found",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
				if method != http.MethodPost {
					writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{})
					return
				}
				for key, value := range tc.headers {
					w.Header().Set(key, value)
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}}
			h := newCmsEntityStoreHarness(t, api)
			createResp := h.create(context.Background(), cmsEntityStoreUnitWorkspace)
			if !createResp.Diagnostics.HasError() {
				t.Fatalf("a %d rejection must fail Create", tc.status)
			}
			if cmsEntityStoreDiagnosticsContainError(createResp.Diagnostics, "result of the write is unknown") {
				t.Fatalf("a received %d rejection is definitive even when its body is not JSON: %v", tc.status, createResp.Diagnostics)
			}
			if !createResp.State.Raw.IsNull() {
				t.Fatalf("a received %d rejection must not persist the identity: %#v", tc.status, createResp.State.Raw)
			}
		})
	}

	t.Run("2xx undecodable body stays unknown", func(t *testing.T) {
		api := &cmsEntityStoreFakeAPI{handler: func(method string, w http.ResponseWriter, r *http.Request) {
			if method != http.MethodPost {
				writeCmsEntityStoreJSON(w, http.StatusOK, map[string]interface{}{})
				return
			}
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("<html><body>ok</body></html>"))
		}}
		h := newCmsEntityStoreHarness(t, api)
		ctx := context.Background()
		createResp := h.create(ctx, cmsEntityStoreUnitWorkspace)
		if !createResp.Diagnostics.HasError() || !cmsEntityStoreDiagnosticsContainError(createResp.Diagnostics, "result of the write is unknown") {
			t.Fatalf("a 2xx answer whose body cannot be decoded must stay an unknown outcome, got %v", createResp.Diagnostics)
		}
		var created cmsEntityStoreUnitModel
		if diags := createResp.State.Get(ctx, &created); diags.HasError() {
			t.Fatalf("reading the retained state: %v", diags)
		}
		if created.Id.ValueString() != cmsEntityStoreUnitWorkspace {
			t.Fatalf("a 2xx undecodable answer must retain the deterministic identity, got %q", created.Id.ValueString())
		}
		marker, markerDiags := createResp.Private.GetKey(ctx, cmsEntityStoreUnconfirmedKey)
		if markerDiags.HasError() || string(marker) != cmsEntityStoreUnconfirmedInitialMarker {
			t.Fatalf("a 2xx undecodable answer must mark the read-back unconfirmed: marker=%q diagnostics=%v", marker, markerDiags)
		}
	})
}
