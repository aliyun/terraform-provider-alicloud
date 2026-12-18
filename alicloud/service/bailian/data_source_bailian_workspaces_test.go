package bailian_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/bailian"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// bailianTestEndpoints / bailianTestSignVersion back the standalone test
// client. They stay empty (zero sync.Map): the connectivity client resolves the
// ModelStudio ROA endpoint from product+region by default, the same path the
// provider-configured client takes when no explicit endpoints are set.
var (
	bailianTestEndpoints   sync.Map
	bailianTestSignVersion sync.Map
)

// bailianTestClient builds a configured *connectivity.AliyunClient straight from
// the ALICLOUD_* env vars. acctest.Provider.Meta() is nil until terraform
// configures the provider during the first TestStep, so it cannot be used in
// PreCheck (which runs before any step). This mirrors the
// threatdetectionTestClientForRegion pattern so the workspaces data source
// acceptance test can provision a workspace out-of-band without a managed
// workspace resource — the package declares data sources only.
func bailianTestClient(region string) (*client.AliyunClient, error) {
	accessKey := os.Getenv("ALICLOUD_ACCESS_KEY")
	secretKey := os.Getenv("ALICLOUD_SECRET_KEY")
	if accessKey == "" || secretKey == "" {
		return nil, fmt.Errorf("empty ALICLOUD_ACCESS_KEY/ALICLOUD_SECRET_KEY")
	}
	securityToken := os.Getenv("ALICLOUD_SECURITY_TOKEN")

	conf := config.Config{
		Region:      config.Region(region),
		RegionId:    region,
		AccessKey:   accessKey,
		SecretKey:   secretKey,
		Protocol:    "HTTPS",
		Endpoints:   &bailianTestEndpoints,
		SignVersion: &bailianTestSignVersion,
	}
	if securityToken != "" {
		conf.SecurityToken = securityToken
	}
	credentialConfig := new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId(accessKey).
		SetAccessKeySecret(secretKey)
	if v := strings.TrimSpace(securityToken); v != "" {
		credentialConfig.SetType("sts").SetSecurityToken(v)
	}
	credential, err := credentials.NewCredential(credentialConfig)
	if err != nil {
		return nil, err
	}
	conf.Credential = credential
	// The client extraction refactor (6d520a130) moved Config.Client() to
	// connectivity.NewClient(*config.Config); the fields are unchanged.
	return client.NewClient(&conf)
}

// TestAccAliCloudBailianWorkspacesDataSource_basic verifies the workspaces data
// source performs a real ListWorkspaces query and asserts the parsed attributes
// of a workspace created out-of-band. The package declares data sources only —
// no managed workspace resource — so the workspace is provisioned directly via
// the service.
func TestAccAliCloudBailianWorkspacesDataSource_basic(t *testing.T) {
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	if region != "cn-beijing" {
		t.Skip("bailian workspace APIs are only available in cn-beijing")
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccbailianws%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			client, err := bailianTestClient(region)
			if err != nil {
				t.Fatalf("building bailian test client: %s", err)
			}
			svc := bailian.NewService(client)
			id, err := svc.CreateWorkspace(name, "global")
			if err != nil {
				t.Fatalf("creating bailian workspace %q for data source test: %s", name, err)
			}
			// The cleanup is registered with the created id before the
			// post-create wait below: a failure inside that wait must still
			// sweep the workspace, and a failed cleanup must fail the test —
			// the workspace lives outside Terraform state, so a logged-only
			// failure would leave it leaked behind a passing test.
			registerBailianWorkspaceCleanup(t, svc, id, name)
			// Wait for the workspace to become listable so the data source
			// query sees it, mirroring the resource Create's post-create read.
			if err := retry.Retry(5*time.Minute, func() *retry.RetryError {
				if _, e := svc.DescribeWorkspace(id); e != nil {
					if errs.NotFoundError(e) {
						return retry.RetryableError(e)
					}
					return retry.NonRetryableError(e)
				}
				return nil
			}); err != nil {
				t.Fatalf("waiting for bailian workspace %s to become listable: %s", id, err)
			}
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				// The workspace_name filter is a keyword fuzzy search; the
				// unique name only matches the workspace just created, so the
				// list has exactly one element with the expected attributes.
				Config: testAccAliCloudBailianWorkspacesDataSourceFilter(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.alicloud_bailian_workspaces.default", "id"),
					resource.TestCheckResourceAttr("data.alicloud_bailian_workspaces.default", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_bailian_workspaces.default", "names.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_bailian_workspaces.default", "names.0", name),
					resource.TestCheckResourceAttr("data.alicloud_bailian_workspaces.default", "workspaces.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_bailian_workspaces.default", "workspaces.0.workspace_name", name),
					resource.TestCheckResourceAttr("data.alicloud_bailian_workspaces.default", "workspaces.0.service_site", "global"),
					resource.TestCheckResourceAttrSet("data.alicloud_bailian_workspaces.default", "workspaces.0.workspace_id"),
					resource.TestCheckResourceAttrSet("data.alicloud_bailian_workspaces.default", "workspaces.0.api_host"),
					resource.TestCheckResourceAttrSet("data.alicloud_bailian_workspaces.default", "workspaces.0.region"),
					resource.TestCheckResourceAttrSet("data.alicloud_bailian_workspaces.default", "workspaces.0.gmt_create"),
				),
			},
			{
				// output_file path: the raw results are written to a file and
				// the data source still produces a well-formed result.
				Config: testAccAliCloudBailianWorkspacesDataSourceOutputFile(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.alicloud_bailian_workspaces.default", "id"),
					resource.TestCheckResourceAttr("data.alicloud_bailian_workspaces.default", "workspaces.#", "1"),
				),
			},
		},
	})
}

func testAccAliCloudBailianWorkspacesDataSourceFilter(name string) string {
	return fmt.Sprintf(`
data "alicloud_bailian_workspaces" "default" {
  workspace_name = "%s"
}
`, name)
}

func testAccAliCloudBailianWorkspacesDataSourceOutputFile(name string) string {
	return fmt.Sprintf(`
data "alicloud_bailian_workspaces" "default" {
  workspace_name = "%s"
  output_file    = "/tmp/tf-test-acc-bailian-workspaces.json"
}
`, name)
}

// TestUnitBailianWorkspacesListPagination follows nextToken across pages for
// the workspaces loop the same way the models loop is covered: both pages'
// workspaces merge in order, the first request carries no nextToken, and the
// second carries the first page's token. The empty-token stop is covered by
// the basic ACC's final page.
func TestUnitBailianWorkspacesListPagination(t *testing.T) {
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/modelstudio/workspaces" {
			t.Errorf("unexpected request path %q", r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		requests = append(requests, r.URL.Query().Get("nextToken"))
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("nextToken") {
		case "":
			fmt.Fprint(w, `{"requestId":"stub-ws-page-1","code":"0","success":true,"httpStatusCode":200,"totalCount":2,"nextToken":"ws-token-2","workspaces":[{"workspaceId":"ws-page1-a","workspaceName":"page one a"}]}`)
		case "ws-token-2":
			fmt.Fprint(w, `{"requestId":"stub-ws-page-2","code":"0","success":true,"httpStatusCode":200,"totalCount":2,"workspaces":[{"workspaceId":"ws-page2-b","workspaceName":"page two b"}]}`)
		default:
			t.Errorf("unexpected nextToken %q", r.URL.Query().Get("nextToken"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)

	client := bailianModelsStubClient(t, server)
	items, err := bailian.NewService(client).ListWorkspaces(context.Background(), "")
	if err != nil {
		t.Fatalf("ListWorkspaces failed: %v", err)
	}
	if len(items) != 2 ||
		fmt.Sprint(items[0]["workspaceId"]) != "ws-page1-a" ||
		fmt.Sprint(items[1]["workspaceId"]) != "ws-page2-b" {
		t.Fatalf("expected the two stub workspaces in page order, got %v", items)
	}
	if len(requests) != 2 || requests[0] != "" || requests[1] != "ws-token-2" {
		t.Fatalf("expected the requests [ ws-token-2 ], got %v", requests)
	}
}

// TestUnitBailianWorkspacesListTokenRepeat is the same-token-echo regression
// for the workspaces loop: the server answers every page with the
// same nextToken. The old loop's token == nextToken break returned the
// truncated list as a success; this regression pins the new behavior — an
// explicit error after a bounded number of requests.
func TestUnitBailianWorkspacesListTokenRepeat(t *testing.T) {
	var requests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/modelstudio/workspaces" {
			t.Errorf("unexpected request path %q", r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		requests++
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"requestId":"stub-ws-repeat","code":"0","success":true,"httpStatusCode":200,"nextToken":"ws-token-repeat","workspaces":[{"workspaceId":"ws-repeat","workspaceName":"repeat"}]}`)
	}))
	t.Cleanup(server.Close)

	client := bailianModelsStubClient(t, server)
	items, err := bailian.NewService(client).ListWorkspaces(context.Background(), "")
	if err == nil || !strings.Contains(err.Error(), "ws-token-repeat") {
		t.Fatalf("expected a pagination loop error naming the repeated token, got items %v err %v", items, err)
	}
	if requests != 2 {
		t.Fatalf("expected exactly 2 requests (the first page plus the one that echoes its token), got %d", requests)
	}
}

// TestUnitBailianWorkspacesListTokenCycle is the two-token-cycle regression
// for the workspaces loop: page 1 hands out token-a, the token-a
// page hands out token-b, and the token-b page hands out token-a again. The
// cycle must end in an explicit error at the third response.
func TestUnitBailianWorkspacesListTokenCycle(t *testing.T) {
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/modelstudio/workspaces" {
			t.Errorf("unexpected request path %q", r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		requests = append(requests, r.URL.Query().Get("nextToken"))
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("nextToken") {
		case "":
			fmt.Fprint(w, `{"requestId":"stub-ws-cycle-1","code":"0","success":true,"httpStatusCode":200,"nextToken":"ws-token-a","workspaces":[{"workspaceId":"ws-cycle-a","workspaceName":"cycle a"}]}`)
		case "ws-token-a":
			fmt.Fprint(w, `{"requestId":"stub-ws-cycle-2","code":"0","success":true,"httpStatusCode":200,"nextToken":"ws-token-b","workspaces":[{"workspaceId":"ws-cycle-b","workspaceName":"cycle b"}]}`)
		case "ws-token-b":
			fmt.Fprint(w, `{"requestId":"stub-ws-cycle-3","code":"0","success":true,"httpStatusCode":200,"nextToken":"ws-token-a","workspaces":[{"workspaceId":"ws-cycle-c","workspaceName":"cycle c"}]}`)
		default:
			t.Errorf("unexpected nextToken %q", r.URL.Query().Get("nextToken"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)

	client := bailianModelsStubClient(t, server)
	items, err := bailian.NewService(client).ListWorkspaces(context.Background(), "")
	if err == nil || !strings.Contains(err.Error(), "ws-token-a") {
		t.Fatalf("expected a pagination loop error naming the cycling token, got items %v err %v", items, err)
	}
	if len(requests) != 3 || requests[0] != "" || requests[1] != "ws-token-a" || requests[2] != "ws-token-b" {
		t.Fatalf("expected the requests [ \"\" ws-token-a ws-token-b ], got %v", requests)
	}
}

// TestUnitBailianWorkspacesListContextCanceled is the context-cancellation
// regression for the workspaces loop: an already-canceled context stops the
// paging before the first request.
func TestUnitBailianWorkspacesListContextCanceled(t *testing.T) {
	var requests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		fmt.Fprint(w, `{}`)
	}))
	t.Cleanup(server.Close)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	client := bailianModelsStubClient(t, server)
	items, err := bailian.NewService(client).ListWorkspaces(ctx, "")
	if err == nil {
		t.Fatalf("expected a context error, got items %v", items)
	}
	if requests != 0 {
		t.Fatalf("a canceled context must stop the paging before the first request, got %d requests", requests)
	}
}

// bailianWorkspacesStateModel mirrors the workspaces data source state for
// the Read-level unit tests (the bailianModelsStateModel pattern).
type bailianWorkspacesStateModel struct {
	Id            types.String `tfsdk:"id"`
	WorkspaceName types.String `tfsdk:"workspace_name"`
	Ids           []string     `tfsdk:"ids"`
	Names         []string     `tfsdk:"names"`
	Workspaces    types.List   `tfsdk:"workspaces"`
	OutputFile    types.String `tfsdk:"output_file"`
}

// bailianWorkspacesReadViaStub drives one workspaces data source Read
// against the given stub ModelStudio endpoint and decodes the resulting
// state, mirroring bailianModelsReadViaStub (the same package stub client
// registers the same modelstudio endpoint, so it is reused directly): the
// data source is configured with the stub client, the config object is built
// from the schema, and Read runs exactly the production code path. The state
// model is only filled in when the Read did not fail.
func bailianWorkspacesReadViaStub(ctx context.Context, t *testing.T, server *httptest.Server, config map[string]interface{}) (*datasource.ReadResponse, *bailianWorkspacesStateModel) {
	t.Helper()
	client := bailianModelsStubClient(t, server)
	ds := bailian.NewBailianWorkspacesDataSource()

	configurable, ok := ds.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatal("the workspaces data source does not support Configure")
	}
	var cresp datasource.ConfigureResponse
	configurable.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: client}, &cresp)
	if cresp.Diagnostics.HasError() {
		t.Fatalf("Configure diagnostics: %+v", cresp.Diagnostics)
	}

	var sresp datasource.SchemaResponse
	ds.Schema(context.Background(), datasource.SchemaRequest{}, &sresp)
	if sresp.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %+v", sresp.Diagnostics)
	}
	objType, ok := sresp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected data source schema type %T", sresp.Schema.Type().TerraformType(context.Background()))
	}

	raw := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		raw[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range config {
		attrType, ok := objType.AttributeTypes[name]
		if !ok {
			t.Fatalf("config attribute %q is not in the schema", name)
		}
		raw[name] = tftypes.NewValue(attrType, value)
	}

	resp := &datasource.ReadResponse{
		State: tfsdk.State{
			Schema: sresp.Schema,
			Raw:    tftypes.NewValue(objType, nil),
		},
	}
	ds.Read(ctx, datasource.ReadRequest{
		Config: tfsdk.Config{Schema: sresp.Schema, Raw: tftypes.NewValue(objType, raw)},
	}, resp)
	if resp.Diagnostics.HasError() {
		return resp, nil
	}
	var state bailianWorkspacesStateModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("state decode diagnostics: %+v", diags)
	}
	return resp, &state
}

// TestUnitBailianWorkspacesReadMissingIdentity is the identity regression
// for the workspaces Read: an element whose "workspaceId" key is
// absent must fail the Read with a shape error — the old unconditional
// fmt.Sprint appended the literal "<nil>" as a fake id into ids (and through
// them into the data-source id hash).
func TestUnitBailianWorkspacesReadMissingIdentity(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"requestId":"stub-ws-read-no-id","code":"0","success":true,"httpStatusCode":200,"totalCount":1,"workspaces":[{"workspaceName":"no identity"}]}`)
	}))
	t.Cleanup(server.Close)

	resp, state := bailianWorkspacesReadViaStub(context.Background(), t, server, map[string]interface{}{
		"workspace_name": "ws-fixture",
	})
	if state != nil {
		t.Fatalf("Read must fail on an element without a workspace id, got ids %v", state.Ids)
	}
	if message := bailianFirstError(resp); !strings.Contains(message, `"workspaceId"`) {
		t.Fatalf("expected the failure to name the missing %q identity, got %q", "workspaceId", message)
	}
}

// TestUnitBailianWorkspacesReadMissingName is the name-position regression
// for the workspaces Read: a legal missing name keeps its entry in
// names as an empty string — names stays parallel to ids — while the
// element's own workspace_name attribute maps the omission to null.
func TestUnitBailianWorkspacesReadMissingName(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"requestId":"stub-ws-read-no-name","code":"0","success":true,"httpStatusCode":200,"totalCount":2,"workspaces":[{"workspaceId":"ws-named","workspaceName":"named","serviceSite":"global","apiHost":"dashscope.example.com","region":"cn-beijing","gmtCreate":1700000000000},{"workspaceId":"ws-nameless"}]}`)
	}))
	t.Cleanup(server.Close)

	resp, state := bailianWorkspacesReadViaStub(context.Background(), t, server, map[string]interface{}{
		"workspace_name": "ws-fixture",
	})
	if state == nil {
		t.Fatalf("Read failed: %+v", resp.Diagnostics)
	}
	if len(state.Ids) != 2 || state.Ids[0] != "ws-named" || state.Ids[1] != "ws-nameless" {
		t.Fatalf("ids = %v, want the two fixture workspace ids in order", state.Ids)
	}
	if len(state.Names) != 2 || state.Names[0] != "named" || state.Names[1] != "" {
		t.Fatalf("names = %v, want [named ] with the missing name holding its position as an empty string", state.Names)
	}
	nameless := bailianModelsObjectAt(t, state.Workspaces, 1)
	bailianModelsWantNullString(t, nameless, "workspace_name")
}

// bailianWorkspaceCleaner is the bailian.Service surface the out-of-band
// workspace cleanup depends on. The cleanup regression tests below substitute
// fakes so the failure paths are exercised without the cloud.
type bailianWorkspaceCleaner interface {
	SweepWorkspace(id string) error
	DescribeWorkspace(id string) (map[string]interface{}, error)
}

// registerBailianWorkspaceCleanup registers the t.Cleanup that deletes the
// out-of-band workspace and verifies it is really gone. A cleanup failure
// fails the test via t.Errorf: the workspace lives
// outside Terraform state, so nothing else would ever surface the leak.
func registerBailianWorkspaceCleanup(t *testing.T, cleaner bailianWorkspaceCleaner, id, name string) {
	t.Cleanup(func() {
		if err := sweepBailianWorkspaceAndWait(cleaner, id, 5*time.Minute, 10*time.Second); err != nil {
			t.Errorf("cleaning up bailian workspace %s (%s): %s", id, name, err)
		}
	})
}

// sweepBailianWorkspaceAndWait deletes the workspace and then reads it back
// until ListWorkspaces no longer returns it: the Delete API is asynchronous,
// so an accepted delete is not proof the workspace is gone (bounded
// disappearance read-back). DescribeWorkspace already retries transient list
// failures internally (DefaultReadPolicy inside listWorkspaces), so here a
// NotFound read means gone, a successful read means still visible (wait), and
// any other error fails the cleanup immediately. A workspace that is still
// visible once the timeout elapses also fails, so a stuck async deletion
// surfaces instead of leaking silently.
func sweepBailianWorkspaceAndWait(cleaner bailianWorkspaceCleaner, id string, timeout, interval time.Duration) error {
	if err := cleaner.SweepWorkspace(id); err != nil {
		return fmt.Errorf("deleting bailian workspace %s: %w", id, err)
	}
	deadline := time.Now().Add(timeout)
	for {
		_, err := cleaner.DescribeWorkspace(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil
			}
			return fmt.Errorf("reading back bailian workspace %s after delete: %w", id, err)
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("bailian workspace %s is still visible %s after the delete was accepted", id, timeout)
		}
		time.Sleep(interval)
	}
}

// fakeBailianWorkspaceCleaner drives the cleanup regression tests: sweepErr
// is returned by SweepWorkspace; describeErr, when set, is returned by
// DescribeWorkspace; otherwise a describeItem map answers a successful
// (still-visible) read, and a nil describeItem answers the NotFound-shaped
// error the real DescribeWorkspace returns for a workspace missing from the
// list result.
type fakeBailianWorkspaceCleaner struct {
	sweepErr     error
	describeErr  error
	describeItem map[string]interface{}
}

func (f *fakeBailianWorkspaceCleaner) SweepWorkspace(id string) error {
	return f.sweepErr
}

func (f *fakeBailianWorkspaceCleaner) DescribeWorkspace(id string) (map[string]interface{}, error) {
	if f.describeErr != nil {
		return nil, f.describeErr
	}
	if f.describeItem == nil {
		return nil, errs.WrapErrorf(errs.NotFoundErr("Workspace", id), errs.NotFoundMsg, nil)
	}
	return f.describeItem, nil
}

// TestUnitBailianWorkspaceCleanupSweepFailure is the cleanup-failure
// regression: a failed delete must surface as a
// cleanup error — the registration turns it into t.Errorf — instead of the
// old log line that let the test pass with a leaked workspace.
func TestUnitBailianWorkspaceCleanupSweepFailure(t *testing.T) {
	fake := &fakeBailianWorkspaceCleaner{sweepErr: fmt.Errorf("SDKError: InternalError")}
	err := sweepBailianWorkspaceAndWait(fake, "ws-sweep-fail", time.Minute, time.Second)
	if err == nil || !strings.Contains(err.Error(), "deleting bailian workspace ws-sweep-fail") {
		t.Fatalf("expected a delete failure error, got %v", err)
	}
}

// TestUnitBailianWorkspaceCleanupNotDisappearing keeps answering successful
// reads after an accepted delete: the bounded disappearance read-back must
// end in an error once the timeout elapses instead of returning success.
func TestUnitBailianWorkspaceCleanupNotDisappearing(t *testing.T) {
	fake := &fakeBailianWorkspaceCleaner{describeItem: map[string]interface{}{"workspaceId": "ws-async"}}
	err := sweepBailianWorkspaceAndWait(fake, "ws-async", 20*time.Millisecond, 5*time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "still visible") {
		t.Fatalf("expected a still-visible timeout error, got %v", err)
	}
}

// TestUnitBailianWorkspaceCleanupDisappearing covers the success path: the
// delete is accepted and the read-back observes the NotFound shape.
func TestUnitBailianWorkspaceCleanupDisappearing(t *testing.T) {
	fake := &fakeBailianWorkspaceCleaner{}
	if err := sweepBailianWorkspaceAndWait(fake, "ws-gone", time.Minute, time.Second); err != nil {
		t.Fatalf("expected a clean success, got %v", err)
	}
}

// TestUnitBailianWorkspaceCleanupReadbackError: a non-NotFound read error
// after the accepted delete must fail the cleanup immediately, not be
// swallowed into a passing test.
func TestUnitBailianWorkspaceCleanupReadbackError(t *testing.T) {
	fake := &fakeBailianWorkspaceCleaner{describeErr: fmt.Errorf("SDKError: Forbidden")}
	err := sweepBailianWorkspaceAndWait(fake, "ws-forbidden", time.Minute, time.Second)
	if err == nil || !strings.Contains(err.Error(), "reading back bailian workspace ws-forbidden") {
		t.Fatalf("expected a read-back error, got %v", err)
	}
}
