package pai_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	tea "github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/pai"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	tfsdk "github.com/hashicorp/terraform-plugin-framework/tfsdk"
	tftypes "github.com/hashicorp/terraform-plugin-go/tftypes"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	paiResourceLogTestRegion = "cn-hangzhou"

	paiResourceLogEASProduct = "EAS"
	paiResourceLogEASVersion = "2021-07-01"
	paiResourceLogReady      = "Ready"
	paiResourceLogInactive   = "Inactive"
	paiResourceLogDeleting   = "Deleting"
	paiResourceLogNotFound   = "InvalidResource.NotFound"

	paiResourceLogCleanupPollInterval = 2 * time.Second

	paiResourceLogUnitPath = "/api/v2/resources/cn-hangzhou/eas-r-unit/log"
)

// TestAccAliCloudPAIResourceLog_basic0 enables and disables SLS log delivery on an
// existing EAS dedicated resource group. The parent PAI/Resource Terraform resource
// is not available yet, so the test discovers a ready dedicated resource group from
// the test account instead of creating one; the resource group itself is borrowed
// and never destroyed.
//
// The resource has no optional argument besides the timeouts block, so the minimal
// valid configuration and the all-arguments configuration are equivalent; the basic
// and complete cases are merged into this single case.
func TestAccAliCloudPAIResourceLog_basic0(t *testing.T) {
	// The fixture lookup below reads the test account before resource.Test builds its
	// own TF_ACC gate, so skip explicitly first to keep a non-ACC run cloud-free.
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests are skipped unless TF_ACC is set")
	}
	resourceId := "alicloud_pai_resource_log.default"
	easResourceId := testAccPaiResourceLogPreCheck(t)

	rand := tfacctest.RandIntRange(10000, 99999)
	projectName := fmt.Sprintf("tfacc-pai-rl-%d", rand)
	secondProjectName := fmt.Sprintf("tfacc-pai-rl-%d-two", rand)
	firstLogStore := fmt.Sprintf("tfacc_pai_rl_%d_1", rand)
	secondLogStore := fmt.Sprintf("tfacc_pai_rl_%d_2", rand)

	// A run that fails before the destroy step must not leave log delivery enabled on
	// the borrowed resource group.
	t.Cleanup(func() {
		testAccPaiResourceLogRestore(t, easResourceId)
	})

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPaiResourceLogDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPaiResourceLogConfig(projectName, easResourceId, firstLogStore, secondLogStore, "first"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "id", fmt.Sprintf("%s:%s", paiResourceLogTestRegion, easResourceId)),
					resource.TestCheckResourceAttr(resourceId, "cluster_id", paiResourceLogTestRegion),
					resource.TestCheckResourceAttr(resourceId, "resource_id", easResourceId),
					resource.TestCheckResourceAttr(resourceId, "project_name", projectName),
					resource.TestCheckResourceAttr(resourceId, "log_store", firstLogStore),
					resource.TestCheckResourceAttr(resourceId, "status", paiResourceLogReady),
					// Read the delivery through the API directly so the project and Logstore
					// assertions prove what DescribeResourceLog returns, not only the plan values.
					testAccCheckPaiResourceLogDelivery(easResourceId, projectName, firstLogStore),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// No update API exists: changing the Logstore replaces the delivery.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: testAccPaiResourceLogConfig(projectName, easResourceId, firstLogStore, secondLogStore, "second"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "id", fmt.Sprintf("%s:%s", paiResourceLogTestRegion, easResourceId)),
					resource.TestCheckResourceAttr(resourceId, "log_store", secondLogStore),
					resource.TestCheckResourceAttr(resourceId, "status", paiResourceLogReady),
					testAccCheckPaiResourceLogDelivery(easResourceId, projectName, secondLogStore),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Disable the delivery outside Terraform before this step: the refresh must
				// drop it from state and the plan must recreate it from the same configuration.
				PreConfig: func() { testAccPaiResourceLogDisable(t, easResourceId) },
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionCreate),
					},
				},
				Config: testAccPaiResourceLogConfig(projectName, easResourceId, firstLogStore, secondLogStore, "second"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "log_store", secondLogStore),
					resource.TestCheckResourceAttr(resourceId, "status", paiResourceLogReady),
					testAccCheckPaiResourceLogDelivery(easResourceId, projectName, secondLogStore),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Changing the SLS project replaces the delivery as well.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: testAccPaiResourceLogProjectConfig(projectName, secondProjectName, easResourceId, firstLogStore),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "project_name", secondProjectName),
					resource.TestCheckResourceAttr(resourceId, "log_store", firstLogStore),
					resource.TestCheckResourceAttr(resourceId, "status", paiResourceLogReady),
					testAccCheckPaiResourceLogDelivery(easResourceId, secondProjectName, firstLogStore),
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

// testAccPaiResourceLogPreCheck pins the test to cn-hangzhou, discovers a ready EAS
// dedicated resource group and verifies that its log delivery is disabled before the
// test starts. The discovery is read-only; the resource group is not created by this
// test because the PAI/Resource Terraform resource is not available yet.
func testAccPaiResourceLogPreCheck(t *testing.T) string {
	acctest.PreCheckWithRegions(t, true, []config.Region{config.Hangzhou})
	if acctest.Provider.Meta() == nil {
		raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"region": paiResourceLogTestRegion})
		if diagnostics := acctest.Provider.Configure(context.Background(), raw); diagnostics.HasError() {
			t.Fatalf("configuring the provider for the EAS resource group lookup: %v", diagnostics)
		}
	}
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)

	easResourceId, err := paiResourceLogFindDedicatedResourceGroup(client)
	if err != nil {
		t.Fatalf("looking up an existing EAS dedicated resource group in %s: %v", paiResourceLogTestRegion, err)
	}
	if easResourceId == "" {
		t.Fatalf("no ready EAS dedicated resource group was found in %s; the PAI/Resource Terraform resource is not available yet, so this test needs a pre-existing dedicated resource group in the test account", paiResourceLogTestRegion)
	}

	status, err := testAccPaiResourceLogDeliveryStatus(client, paiResourceLogTestRegion, easResourceId)
	if err != nil {
		t.Fatalf("reading the initial log delivery status of EAS resource group %s: %v", easResourceId, err)
	}
	if !paiResourceLogIsClosedStatus(status) {
		t.Fatalf("EAS resource group %s in %s reports log delivery status %q, want %q before running this test because the test toggles that account-level setting", easResourceId, paiResourceLogTestRegion, status, paiResourceLogInactive)
	}
	return easResourceId
}

// paiResourceLogFindDedicatedResourceGroup returns the first ready dedicated resource
// group of the provider region, chosen deterministically by ID.
func paiResourceLogFindDedicatedResourceGroup(client *tfclient.AliyunClient) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	query := map[string]*string{
		"PageNumber":   helper.StringPointer("1"),
		"PageSize":     helper.StringPointer("100"),
		"ResourceType": helper.StringPointer("Dedicated"),
	}
	response, err := helper.RetryWithPolicy(ctx, time.Minute, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RoaGetNoRetry(paiResourceLogEASProduct, paiResourceLogEASVersion, "/api/v2/resources", query, nil, nil)
	})
	if err != nil {
		return "", err
	}
	items, _ := response["Resources"].([]interface{})
	ids := make([]string, 0)
	for _, item := range items {
		object, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if status, _ := object["Status"].(string); status != "ResourceReady" {
			continue
		}
		if resourceType, _ := object["ResourceType"].(string); resourceType != "Dedicated" {
			continue
		}
		if clusterId, _ := object["ClusterId"].(string); clusterId != client.RegionId {
			continue
		}
		if id, _ := object["ResourceId"].(string); id != "" {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	if len(ids) == 0 {
		return "", nil
	}
	return ids[0], nil
}

// paiResourceLogIsClosedStatus reports whether a DescribeResourceLog status proves
// the delivery is disabled. Only the explicit Inactive state qualifies: Ready,
// Creating, Deleting, empty and unknown statuses are not closed.
func paiResourceLogIsClosedStatus(status string) bool {
	return status == paiResourceLogInactive
}

// paiResourceLogCleanupAction picks the cleanup behavior for an observed status:
// wait when the delivery is already being disabled, disable every other state that
// is not proven closed (Ready, Creating, empty or unknown status), and do nothing
// only for the explicit Inactive state.
func paiResourceLogCleanupAction(status string) string {
	if paiResourceLogIsClosedStatus(status) {
		return "none"
	}
	if status == paiResourceLogDeleting {
		return "wait"
	}
	return "delete"
}

// paiResourceLogIsNotFound mirrors the production not-found contract: only a typed
// HTTP 404 or the exact InvalidResource.NotFound code counts as absent.
func paiResourceLogIsNotFound(err error) bool {
	if err == nil {
		return false
	}
	var sdkErr *tea.SDKError
	if errors.As(err, &sdkErr) {
		return tea.IntValue(sdkErr.StatusCode) == 404 || tea.StringValue(sdkErr.Code) == paiResourceLogNotFound
	}
	var complexErr *errs.ComplexError
	if errors.As(err, &complexErr) {
		return paiResourceLogIsNotFound(complexErr.Cause)
	}
	return false
}

// testAccPaiResourceLogRestore disables log delivery unless it is already proven
// closed. It runs after the test whether it passed or failed, so it must handle
// transitional states, report disable and read errors, and confirm the terminal
// Inactive (or typed NotFound) state instead of trusting any non-Ready status.
func testAccPaiResourceLogRestore(t *testing.T, easResourceId string) {
	t.Helper()
	if acctest.Provider.Meta() == nil {
		return
	}
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	if err := testAccPaiResourceLogEnsureClosed(ctx, client, paiResourceLogTestRegion, easResourceId); err != nil {
		t.Errorf("restoring log delivery of the borrowed EAS resource group %s: %v", easResourceId, err)
	}
}

// testAccPaiResourceLogEnsureClosed disables the delivery when its observed status
// is not proven closed, waits for transitional states, and verifies the terminal
// Inactive or typed NotFound state. Errors from the disable call and from reads are
// returned unless a fresh read proves the delivery is closed.
func testAccPaiResourceLogEnsureClosed(ctx context.Context, client *tfclient.AliyunClient, clusterId, resourceId string) error {
	status, err := testAccPaiResourceLogDeliveryStatus(client, clusterId, resourceId)
	if err != nil {
		if paiResourceLogIsNotFound(err) {
			return nil
		}
		return fmt.Errorf("reading the log delivery status: %w", err)
	}
	if paiResourceLogCleanupAction(status) == "delete" {
		if _, deleteErr := testAccPaiResourceLogDelete(ctx, client, clusterId, resourceId); deleteErr != nil && !paiResourceLogIsNotFound(deleteErr) {
			reconciled, readErr := testAccPaiResourceLogDeliveryStatus(client, clusterId, resourceId)
			if readErr != nil {
				if paiResourceLogIsNotFound(readErr) {
					return nil
				}
				return fmt.Errorf("reading the log delivery status after the disable error: %w", readErr)
			}
			switch paiResourceLogCleanupAction(reconciled) {
			case "none":
				return nil
			case "delete":
				return fmt.Errorf("disabling the log delivery (status %q): %w", status, deleteErr)
			}
		}
	}
	return testAccPaiResourceLogWaitClosed(ctx, client, clusterId, resourceId)
}

// testAccPaiResourceLogWaitClosed polls the delivery until it reports the explicit
// Inactive state or a typed NotFound, or until the context deadline expires.
func testAccPaiResourceLogWaitClosed(ctx context.Context, client *tfclient.AliyunClient, clusterId, resourceId string) error {
	for {
		status, err := testAccPaiResourceLogDeliveryStatus(client, clusterId, resourceId)
		if err != nil {
			if paiResourceLogIsNotFound(err) {
				return nil
			}
			return fmt.Errorf("reading the log delivery status while waiting for it to close: %w", err)
		}
		if paiResourceLogIsClosedStatus(status) {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("log delivery is still %q, want %q: %w", status, paiResourceLogInactive, ctx.Err())
		case <-time.After(paiResourceLogCleanupPollInterval):
		}
	}
}

func testAccPaiResourceLogDelete(ctx context.Context, client *tfclient.AliyunClient, clusterId, resourceId string) (map[string]interface{}, error) {
	return helper.RetryWithPolicy(ctx, 5*time.Minute, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		return client.RoaDelete(paiResourceLogEASProduct, paiResourceLogEASVersion,
			fmt.Sprintf("/api/v2/resources/%s/%s/log", clusterId, resourceId), nil, nil, nil, false)
	})
}

func paiResourceLogDescribe(client *tfclient.AliyunClient, clusterId, resourceId string) (map[string]interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	return helper.RetryWithPolicy(ctx, time.Minute, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RoaGetNoRetry(paiResourceLogEASProduct, paiResourceLogEASVersion,
			fmt.Sprintf("/api/v2/resources/%s/%s/log", clusterId, resourceId), nil, nil, nil)
	})
}

func testAccPaiResourceLogDeliveryStatus(client *tfclient.AliyunClient, clusterId, resourceId string) (string, error) {
	object, err := paiResourceLogDescribe(client, clusterId, resourceId)
	if err != nil {
		return "", err
	}
	status, _ := object["Status"].(string)
	return status, nil
}

// testAccCheckPaiResourceLogDelivery reads the delivery through the API instead of the
// Terraform state, so the project, Logstore and status assertions prove what
// DescribeResourceLog returns.
func testAccCheckPaiResourceLogDelivery(easResourceId, projectName, logStore string) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		object, err := paiResourceLogDescribe(client, paiResourceLogTestRegion, easResourceId)
		if err != nil {
			return fmt.Errorf("reading the log delivery of EAS resource group %s: %w", easResourceId, err)
		}
		project, _ := object["Project"].(string)
		if project == "" {
			project, _ = object["ProjectName"].(string)
		}
		if project != projectName {
			return fmt.Errorf("DescribeResourceLog reports project %q, want %q", project, projectName)
		}
		if store, _ := object["LogStore"].(string); store != logStore {
			return fmt.Errorf("DescribeResourceLog reports Logstore %q, want %q", store, logStore)
		}
		if status, _ := object["Status"].(string); status != paiResourceLogReady {
			return fmt.Errorf("DescribeResourceLog reports status %q, want %q", status, paiResourceLogReady)
		}
		return nil
	}
}

// testAccPaiResourceLogDisable turns the delivery off outside Terraform for the drift step.
func testAccPaiResourceLogDisable(t *testing.T, easResourceId string) {
	t.Helper()
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	if _, err := testAccPaiResourceLogDelete(ctx, client, paiResourceLogTestRegion, easResourceId); err != nil && !paiResourceLogIsNotFound(err) {
		t.Fatalf("disabling log delivery before the drift step: %v", err)
	}
	// The disable is asynchronous: wait for the settled Inactive state so the next
	// plan refresh observes the drift instead of a transient Deleting state.
	if err := testAccPaiResourceLogWaitClosed(ctx, client, paiResourceLogTestRegion, easResourceId); err != nil {
		t.Fatalf("waiting for the log delivery to become Inactive before the drift step: %v", err)
	}
}

// testAccCheckPaiResourceLogDestroy confirms that log delivery is no longer enabled.
// The resource group is borrowed, so it is still present with status Inactive; a
// typed NotFound also proves the delivery is gone. Every other status, including
// Creating, Deleting and an empty or missing status, is a destroy failure.
func testAccCheckPaiResourceLogDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_pai_resource_log" {
			continue
		}
		clusterId, resourceId, err := testAccPaiResourceLogParseId(rs.Primary.ID)
		if err != nil {
			return err
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		status, err := testAccPaiResourceLogDeliveryStatus(client, clusterId, resourceId)
		if err != nil {
			if paiResourceLogIsNotFound(err) {
				continue
			}
			return fmt.Errorf("checking the destroyed log delivery %s: %w", rs.Primary.ID, err)
		}
		if !paiResourceLogIsClosedStatus(status) {
			return fmt.Errorf("the log delivery %s reports status %q after destroy, want %q or a typed NotFound", rs.Primary.ID, status, paiResourceLogInactive)
		}
	}
	return nil
}

func testAccPaiResourceLogParseId(id string) (string, string, error) {
	for i := 0; i < len(id); i++ {
		if id[i] == ':' {
			if i == 0 || i == len(id)-1 {
				break
			}
			return id[:i], id[i+1:], nil
		}
	}
	return "", "", fmt.Errorf("unexpected log delivery ID %q, expected <cluster_id>:<resource_id>", id)
}

// testAccPaiResourceLogProjectConfig switches the delivery to a second SLS project
// so the project_name replacement path is exercised.
func testAccPaiResourceLogProjectConfig(projectName, secondProjectName, easResourceId, logStore string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = %[1]q
}

resource "alicloud_log_project" "default" {
  project_name = %[2]q
  description  = %[2]q
}

resource "alicloud_log_project" "second" {
  project_name = %[3]q
  description  = %[3]q
}

resource "alicloud_log_store" "second" {
  project_name  = alicloud_log_project.second.project_name
  logstore_name = %[4]q
}

resource "alicloud_pai_resource_log" "default" {
  cluster_id   = %[1]q
  resource_id  = %[5]q
  project_name = alicloud_log_project.second.project_name
  log_store    = alicloud_log_store.second.logstore_name
}
`, paiResourceLogTestRegion, projectName, secondProjectName, logStore, easResourceId)
}

// testAccPaiResourceLogConfig builds the SLS project and two Logstores the resource
// switches between, plus the log delivery itself. Both Logstores exist from the first
// step so the replacement step only changes the resource argument.
func testAccPaiResourceLogConfig(projectName, easResourceId, firstLogStore, secondLogStore, logStoreRef string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = %[1]q
}

resource "alicloud_log_project" "default" {
  project_name = %[2]q
  description  = %[2]q
}

resource "alicloud_log_store" "first" {
  project_name  = alicloud_log_project.default.project_name
  logstore_name = %[3]q
}

resource "alicloud_log_store" "second" {
  project_name  = alicloud_log_project.default.project_name
  logstore_name = %[4]q
}

resource "alicloud_pai_resource_log" "default" {
  cluster_id   = %[1]q
  resource_id  = %[5]q
  project_name = alicloud_log_project.default.project_name
  log_store    = alicloud_log_store.%[6]s.logstore_name
}
`, paiResourceLogTestRegion, projectName, firstLogStore, secondLogStore, easResourceId, logStoreRef)
}

// paiResourceLogUnitRequestRecorder records the HTTP method and path of every
// request the mock EAS endpoint receives.
type paiResourceLogUnitRequestRecorder struct {
	mu       sync.Mutex
	requests []string
}

func (r *paiResourceLogUnitRequestRecorder) record(method, path string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests = append(r.requests, method+" "+path)
}

func (r *paiResourceLogUnitRequestRecorder) snapshot() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.requests...)
}

func (r *paiResourceLogUnitRequestRecorder) count(entry string) int {
	count := 0
	for _, request := range r.snapshot() {
		if request == entry {
			count++
		}
	}
	return count
}

func (r *paiResourceLogUnitRequestRecorder) countPrefix(prefix string) int {
	count := 0
	for _, request := range r.snapshot() {
		if strings.HasPrefix(request, prefix) {
			count++
		}
	}
	return count
}

// newPaiResourceLogUnitClient points the EAS product endpoint at a local mock
// server and returns the client plus the request recorder.
func newPaiResourceLogUnitClient(t *testing.T, handler http.HandlerFunc) (*tfclient.AliyunClient, *paiResourceLogUnitRequestRecorder) {
	t.Helper()
	recorder := &paiResourceLogUnitRequestRecorder{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recorder.record(r.Method, r.URL.Path)
		handler(w, r)
	}))
	t.Cleanup(server.Close)

	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("unit-test-key").SetAccessKeySecret("unit-test-secret"))
	if err != nil {
		t.Fatalf("building unit credential: %s", err)
	}
	endpoints := new(sync.Map)
	cfg := &config.Config{
		AccessKey: "unit-test-key", SecretKey: "unit-test-secret", Credential: credential,
		RegionId: paiResourceLogTestRegion, AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatalf("building unit client: %s", err)
	}
	endpoints.Store("eas", endpoint)
	return client, recorder
}

func newPaiResourceLogUnitResource(t *testing.T, client *tfclient.AliyunClient) (fwresource.Resource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	r := pai.NewResourceLogResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement ResourceWithConfigure", r)
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	return r, schemaResp.Schema, objectType
}

func paiResourceLogUnitCreateValues(objectType tftypes.Object) (tftypes.Value, tftypes.Value) {
	planValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	configValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		planValues[name] = tftypes.NewValue(attributeType, nil)
		configValues[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range map[string]string{
		"cluster_id":   paiResourceLogTestRegion,
		"resource_id":  "eas-r-unit",
		"project_name": "unit-project",
		"log_store":    "unit-logstore",
	} {
		configValues[name] = tftypes.NewValue(objectType.AttributeTypes[name], value)
		planValues[name] = tftypes.NewValue(objectType.AttributeTypes[name], value)
	}
	planValues["id"] = tftypes.NewValue(objectType.AttributeTypes["id"], tftypes.UnknownValue)
	planValues["status"] = tftypes.NewValue(objectType.AttributeTypes["status"], tftypes.UnknownValue)
	return tftypes.NewValue(objectType, planValues), tftypes.NewValue(objectType, configValues)
}

func TestUnitPAIResourceLogTestLifecycleStatuses(t *testing.T) {
	t.Run("only explicit Inactive is a closed status", func(t *testing.T) {
		if !paiResourceLogIsClosedStatus(paiResourceLogInactive) {
			t.Fatal("Inactive must be a closed status")
		}
		for _, status := range []string{paiResourceLogReady, "Creating", paiResourceLogDeleting, "", "Unknown"} {
			if paiResourceLogIsClosedStatus(status) {
				t.Fatalf("status %q must not be treated as closed", status)
			}
		}
	})

	t.Run("cleanup action distinguishes Deleting and non-closed statuses", func(t *testing.T) {
		cases := []struct {
			status string
			want   string
		}{
			{paiResourceLogInactive, "none"},
			{paiResourceLogDeleting, "wait"},
			{paiResourceLogReady, "delete"},
			{"Creating", "delete"},
			{"", "delete"},
			{"Unknown", "delete"},
		}
		for _, tc := range cases {
			if got := paiResourceLogCleanupAction(tc.status); got != tc.want {
				t.Fatalf("paiResourceLogCleanupAction(%q) = %q, want %q", tc.status, got, tc.want)
			}
		}
	})

	t.Run("not found only accepts typed 404 or the exact code", func(t *testing.T) {
		cases := []struct {
			name string
			err  error
			want bool
		}{
			{name: "nil", err: nil, want: false},
			{name: "exact code", err: &tea.SDKError{Code: tea.String(paiResourceLogNotFound)}, want: true},
			{name: "http 404", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("Other")}, want: true},
			{name: "wrapped complex error", err: &errs.ComplexError{Cause: &tea.SDKError{Code: tea.String(paiResourceLogNotFound)}}, want: true},
			{name: "code prefix only", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InvalidResource")}, want: false},
			{name: "403 with expected text", err: &tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("Forbidden.Resource"), Message: tea.String(paiResourceLogNotFound)}, want: false},
			{name: "500 with expected data", err: &tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("InternalError"), Data: tea.String(paiResourceLogNotFound)}, want: false},
			{name: "plain error", err: errors.New("connection reset"), want: false},
		}
		for _, tc := range cases {
			if got := paiResourceLogIsNotFound(tc.err); got != tc.want {
				t.Fatalf("%s: paiResourceLogIsNotFound() = %v, want %v", tc.name, got, tc.want)
			}
		}
	})
}

func TestUnitPAIResourceLogTestCleanupTransitions(t *testing.T) {
	t.Run("creating is disabled and the terminal state is verified", func(t *testing.T) {
		var mu sync.Mutex
		status := "Creating"
		deleted := false
		client, recorder := newPaiResourceLogUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			mu.Lock()
			defer mu.Unlock()
			switch r.Method {
			case http.MethodGet:
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Status": status})
			case http.MethodDelete:
				deleted = true
				status = paiResourceLogInactive
				_ = json.NewEncoder(w).Encode(map[string]interface{}{})
			default:
				w.WriteHeader(http.StatusMethodNotAllowed)
			}
		})
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := testAccPaiResourceLogEnsureClosed(ctx, client, paiResourceLogTestRegion, "eas-r-unit"); err != nil {
			t.Fatalf("ensureClosed() = %v, want nil", err)
		}
		if !deleted {
			t.Fatal("a Creating delivery must be disabled instead of being treated as closed")
		}
		if got := recorder.count("DELETE " + paiResourceLogUnitPath); got != 1 {
			t.Fatalf("DELETE requests = %d, want 1", got)
		}
	})

	t.Run("missing status is disabled instead of being treated as closed", func(t *testing.T) {
		var mu sync.Mutex
		status := ""
		deleted := false
		client, recorder := newPaiResourceLogUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			mu.Lock()
			defer mu.Unlock()
			switch r.Method {
			case http.MethodGet:
				body := map[string]interface{}{"Project": "unit-project"}
				if status != "" {
					body["Status"] = status
				}
				_ = json.NewEncoder(w).Encode(body)
			case http.MethodDelete:
				deleted = true
				status = paiResourceLogInactive
				_ = json.NewEncoder(w).Encode(map[string]interface{}{})
			default:
				w.WriteHeader(http.StatusMethodNotAllowed)
			}
		})
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := testAccPaiResourceLogEnsureClosed(ctx, client, paiResourceLogTestRegion, "eas-r-unit"); err != nil {
			t.Fatalf("ensureClosed() = %v, want nil", err)
		}
		if !deleted {
			t.Fatal("a delivery with a missing status must not be treated as closed")
		}
		if got := recorder.count("DELETE " + paiResourceLogUnitPath); got != 1 {
			t.Fatalf("DELETE requests = %d, want 1", got)
		}
	})

	t.Run("deleting only waits for the terminal state", func(t *testing.T) {
		var mu sync.Mutex
		reads := 0
		client, recorder := newPaiResourceLogUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			mu.Lock()
			defer mu.Unlock()
			if r.Method != http.MethodGet {
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			reads++
			status := paiResourceLogDeleting
			if reads > 1 {
				status = paiResourceLogInactive
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Status": status})
		})
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := testAccPaiResourceLogEnsureClosed(ctx, client, paiResourceLogTestRegion, "eas-r-unit"); err != nil {
			t.Fatalf("ensureClosed() = %v, want nil", err)
		}
		if got := recorder.countPrefix("DELETE "); got != 0 {
			t.Fatalf("a Deleting delivery must not be disabled again, DELETE requests = %d", got)
		}
		if reads < 2 {
			t.Fatalf("ensureClosed() returned before the delivery settled, reads = %d", reads)
		}
	})

	t.Run("disable errors are propagated when the delivery stays open", func(t *testing.T) {
		client, recorder := newPaiResourceLogUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Method {
			case http.MethodGet:
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Status": "Creating"})
			case http.MethodDelete:
				w.WriteHeader(http.StatusForbidden)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "Forbidden.Resource", "Message": "no permission"})
			default:
				w.WriteHeader(http.StatusMethodNotAllowed)
			}
		})
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := testAccPaiResourceLogEnsureClosed(ctx, client, paiResourceLogTestRegion, "eas-r-unit")
		if err == nil || !strings.Contains(err.Error(), "disabling the log delivery") {
			t.Fatalf("ensureClosed() = %v, want the disable error to be propagated", err)
		}
		if got := recorder.count("DELETE " + paiResourceLogUnitPath); got != 1 {
			t.Fatalf("DELETE requests = %d, want 1", got)
		}
	})

	t.Run("an open delivery that never settles reports a timeout", func(t *testing.T) {
		client, _ := newPaiResourceLogUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodGet {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Status": paiResourceLogReady})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{})
		})
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()
		err := testAccPaiResourceLogEnsureClosed(ctx, client, paiResourceLogTestRegion, "eas-r-unit")
		if err == nil || !strings.Contains(err.Error(), "log delivery is still") {
			t.Fatalf("ensureClosed() = %v, want a non-convergence error", err)
		}
	})
}

func TestUnitPAIResourceLogCreatePrecheckTypedNotFound(t *testing.T) {
	client, recorder := newPaiResourceLogUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"Code":"InvalidResource.NotFound","Message":"the log delivery was not found","RequestId":"test-request-id"}`))
	})
	r, resourceSchema, objectType := newPaiResourceLogUnitResource(t, client)
	plan, configValue := paiResourceLogUnitCreateValues(objectType)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must report an error when the precheck returns typed InvalidResource.NotFound")
	}
	message := fmt.Sprint(resp.Diagnostics)
	for _, want := range []string{"calling DescribeResourceLog", "was not found"} {
		if !strings.Contains(message, want) {
			t.Fatalf("diagnostics %q do not contain %q", message, want)
		}
	}
	requests := recorder.snapshot()
	if len(requests) != 1 || requests[0] != "GET "+paiResourceLogUnitPath {
		t.Fatalf("requests = %v, want only the DescribeResourceLog precheck GET", requests)
	}
	if got := recorder.countPrefix("POST "); got != 0 {
		t.Fatalf("CreateResourceLog POST requests = %d, want 0", got)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("Create must not persist managed state after the precheck failure, state = %v", resp.State.Raw)
	}
}
