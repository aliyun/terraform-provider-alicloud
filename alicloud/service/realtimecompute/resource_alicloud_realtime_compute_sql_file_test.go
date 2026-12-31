package realtimecompute_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/realtimecompute"
	"github.com/hashicorp/go-cty/cty"
	schema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test RealtimeCompute SqlFile. >>> Resource test cases, automatically generated.
// Case SqlFile lifecycle test
func TestAccAliCloudRealtimeComputeSqlFile_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_realtime_compute_sql_file.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRealtimeComputeSqlFileMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return realtimecompute.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRealtimeComputeSqlFile")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccrealtimecompute%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRealtimeComputeSqlFileBasicDependence0)
	var rootParentID string
	stableParentID := resource.TestCheckResourceAttrWith(resourceId, "parent_id", func(value string) error {
		if value == "" {
			return fmt.Errorf("parent_id is empty")
		}
		if rootParentID == "" {
			rootParentID = value
			return nil
		}
		if value != rootParentID {
			return fmt.Errorf("parent_id changed from %q to %q", rootParentID, value)
		}
		return nil
	})
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-beijing"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"workspace":            "${alicloud_realtime_compute_vvp_instance.default.resource_id}",
					"namespace":            "${alicloud_realtime_compute_vvp_instance.default.vvp_instance_name}-default",
					"name":                 name,
					"sql_script":           "SELECT 1;",
					"description":          "tf acc test sql file",
					"batch_mode":           "true",
					"session_cluster_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                 name,
						"sql_script":           "SELECT 1;",
						"description":          "tf acc test sql file",
						"batch_mode":           "true",
						"session_cluster_name": name,
						"workspace":            acctest.CHECKSET,
						"namespace":            acctest.CHECKSET,
						"parent_id":            acctest.CHECKSET,
					}),
					stableParentID,
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"workspace":            "${alicloud_realtime_compute_vvp_instance.default.resource_id}",
					"namespace":            "${alicloud_realtime_compute_vvp_instance.default.vvp_instance_name}-default",
					"name":                 name + "_update",
					"sql_script":           "SELECT 2;",
					"description":          "tf acc test sql file update",
					"batch_mode":           "false",
					"session_cluster_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                 name + "_update",
						"sql_script":           "SELECT 2;",
						"description":          "tf acc test sql file update",
						"batch_mode":           "false",
						"session_cluster_name": name + "_update",
					}),
					stableParentID,
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// description is Optional: removing it from configuration clears the
				// attribute in state. The serialized Update request body for the
				// cleared value is pinned by
				// TestUnitRealtimeComputeSqlFileUpdateRequestShape.
				Config: testAccConfig(map[string]interface{}{
					"description": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "",
					}),
					stableParentID,
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// This step changes only name while description stays absent from
				// configuration with an empty state value; it asserts the state-level
				// conversion, and the serialized request body is pinned by
				// TestUnitRealtimeComputeSqlFileUpdateRequestShape.
				Config: testAccConfig(map[string]interface{}{
					"name": name + "_update2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name": name + "_update2",
					}),
					stableParentID,
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// A single-field change must not reset the other updatable attributes.
				Config: testAccConfig(map[string]interface{}{
					"description": "tf acc test sql file single field update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "tf acc test sql file single field update",
					}),
					stableParentID,
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// parent_id is Optional+Computed and the accumulated test config
				// never sets it, so REMOVEKEY is a no-op here; this step asserts the
				// root-folder parent_id captured at create time stays unchanged.
				Config: testAccConfig(map[string]interface{}{
					"description": "tf acc test sql file parent removed",
					"parent_id":   acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "tf acc test sql file parent removed",
					}),
					stableParentID,
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// batch_mode is Optional+Computed: removing it from configuration
				// produces no diff, so this step does not invoke Update and only
				// asserts the prior state value is retained. The sent body shape for
				// batch_mode (omitted when empty, current value when set) is pinned
				// by TestUnitRealtimeComputeSqlFileUpdateRequestShape.
				Config: testAccConfig(map[string]interface{}{
					"batch_mode": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"batch_mode": "false",
					}),
					stableParentID,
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

var AlicloudRealtimeComputeSqlFileMap0 = map[string]string{
	"sql_file_id": acctest.CHECKSET,
}

func AlicloudRealtimeComputeSqlFileBasicDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "default" {
  is_default = false
  cidr_block = "172.16.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  is_default   = false
  vpc_id       = alicloud_vpc.default.id
  zone_id      = "cn-beijing-g"
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name
}

resource "alicloud_oss_bucket" "default" {
}

resource "alicloud_realtime_compute_vvp_instance" "default" {
  vvp_instance_name = var.name
  storage {
    oss {
      bucket = alicloud_oss_bucket.default.id
    }
  }
  vpc_id      = alicloud_vpc.default.id
  vswitch_ids = ["${alicloud_vswitch.default.id}"]
  resource_spec {
    cpu       = "4"
    memory_gb = "16"
  }
  payment_type = "PayAsYouGo"
  zone_id     = alicloud_vswitch.default.zone_id
}
`, name)
}

// Test RealtimeCompute SqlFile. <<< Resource test cases, automatically generated.

type sqlFileUnitRecordedRequest struct {
	Method string
	Path   string
	Query  url.Values
	Body   map[string]interface{}
}

type sqlFileUnitRecorder struct {
	mu       sync.Mutex
	requests []sqlFileUnitRecordedRequest
}

func (r *sqlFileUnitRecorder) add(req sqlFileUnitRecordedRequest) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests = append(r.requests, req)
}

func (r *sqlFileUnitRecorder) snapshot() []sqlFileUnitRecordedRequest {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]sqlFileUnitRecordedRequest(nil), r.requests...)
}

// sqlFileUnitMockServer stubs the ververica ROA endpoints used by the SqlFile
// resource. A PATCH merges the request body into the stored object, mirroring
// the field-level merge semantics of UpdateSqlFile, and the follow-up Read
// echoes the stored object back.
func sqlFileUnitMockServer(t *testing.T, recorder *sqlFileUnitRecorder, initialObject map[string]interface{}) *httptest.Server {
	t.Helper()
	var mu sync.Mutex
	stored := make(map[string]interface{}, len(initialObject))
	for k, v := range initialObject {
		stored[k] = v
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var body map[string]interface{}
		if req.Body != nil {
			raw, err := io.ReadAll(req.Body)
			if err != nil {
				t.Errorf("read request body: %v", err)
			}
			if len(raw) > 0 {
				if err := json.Unmarshal(raw, &body); err != nil {
					t.Errorf("decode request body: %v", err)
				}
			}
		}
		recorder.add(sqlFileUnitRecordedRequest{Method: req.Method, Path: req.URL.Path, Query: req.URL.Query(), Body: body})
		w.Header().Set("Content-Type", "application/json")
		switch {
		case req.Method == http.MethodGet && strings.HasSuffix(req.URL.Path, "/folder"):
			_, _ = w.Write([]byte(`{"success":true,"data":{"folderId":"root-folder-1"}}`))
		case req.Method == http.MethodPost:
			mu.Lock()
			for k, v := range body {
				stored[k] = v
			}
			stored["workspace"] = "unit-ws"
			stored["namespace"] = "unit-ns"
			stored["sqlFileId"] = "unit-file"
			mu.Unlock()
			_, _ = w.Write([]byte(`{"success":true,"data":{"workspace":"unit-ws","namespace":"unit-ns","sqlFileId":"unit-file"}}`))
		case req.Method == http.MethodPatch:
			mu.Lock()
			for k, v := range body {
				stored[k] = v
			}
			mu.Unlock()
			_, _ = w.Write([]byte(`{"success":true}`))
		case req.Method == http.MethodGet:
			mu.Lock()
			payload, err := json.Marshal(map[string]interface{}{"success": true, "data": stored})
			mu.Unlock()
			if err != nil {
				t.Errorf("encode response: %v", err)
			}
			_, _ = w.Write(payload)
		default:
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"InvalidParameter","Message":"unexpected request"}`))
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func sqlFileUnitTestClient(t *testing.T, serverURL string) *client.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("test-key").
		SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(serverURL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	endpoints := new(sync.Map)
	cfg := &config.Config{
		AccessKey:            "test-key",
		SecretKey:            "test-secret",
		Credential:           credential,
		RegionId:             "cn-beijing",
		AccountId:            "1234567890123456",
		AccountType:          "test",
		Protocol:             "http",
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		SkipRegionValidation: true,
	}
	apiClient, err := client.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("ververica", endpoint)
	return apiClient
}

func sqlFileUnitRequestOf(t *testing.T, requests []sqlFileUnitRecordedRequest, method, path string) sqlFileUnitRecordedRequest {
	t.Helper()
	var found []sqlFileUnitRecordedRequest
	for _, request := range requests {
		if request.Method == method && request.Path == path {
			found = append(found, request)
		}
	}
	if len(found) != 1 {
		t.Fatalf("found %d %s %s requests, want 1; all requests: %#v", len(found), method, path, requests)
	}
	return found[0]
}

func sqlFileUnitRequestCount(requests []sqlFileUnitRecordedRequest, method, path string) int {
	count := 0
	for _, request := range requests {
		if request.Method == method && request.Path == path {
			count++
		}
	}
	return count
}

func sqlFileUnitAssertBodyValue(t *testing.T, body map[string]interface{}, key string, want interface{}) {
	t.Helper()
	got, ok := body[key]
	if !ok {
		t.Fatalf("request body is missing %q: %#v", key, body)
	}
	if got != want {
		t.Fatalf("request body %q = %#v, want %#v", key, got, want)
	}
}

func sqlFileUnitAssertBodyMissing(t *testing.T, body map[string]interface{}, key string) {
	t.Helper()
	if got, ok := body[key]; ok {
		t.Fatalf("request body must omit %q, got %#v: %#v", key, got, body)
	}
}

// sqlFileUnitRawConfig mirrors the protocol layer, which hands the evaluated
// configuration to the provider as cty raw config before Apply; the schema
// test helpers do not populate it, so the fixture sets it explicitly.
func sqlFileUnitRawConfig(r *schema.Resource, configRaw map[string]interface{}) cty.Value {
	attributes := make(map[string]cty.Value)
	for name, attributeType := range r.CoreConfigSchema().ImpliedType().AttributeTypes() {
		if value, ok := configRaw[name]; ok {
			attributes[name] = cty.StringVal(fmt.Sprint(value))
		} else {
			attributes[name] = cty.NullVal(attributeType)
		}
	}
	return cty.ObjectVal(attributes)
}

// TestUnitRealtimeComputeSqlFileUpdateRequestShape pins the serialized
// UpdateSqlFile request bodies for the optional-zero and fallback conversions
// through the public resource entry (Diff/Apply against an isolated HTTP stub).
func TestUnitRealtimeComputeSqlFileUpdateRequestShape(t *testing.T) {
	const (
		workspace    = "unit-ws"
		namespace    = "unit-ns"
		sqlFileID    = "unit-file"
		rootFolderID = "root-folder-1"
		folderPath   = "/api/v2/namespaces/unit-ns/folder"
		sqlFilePath  = "/api/v2/namespaces/unit-ns/sql-file/unit-file"
	)

	baseState := func() map[string]string {
		return map[string]string{
			"id":                   workspace + ":" + namespace + ":" + sqlFileID,
			"workspace":            workspace,
			"namespace":            namespace,
			"sql_file_id":          sqlFileID,
			"name":                 "unit-name",
			"sql_script":           "SELECT 1;",
			"session_cluster_name": "unit-cluster",
			"description":          "",
			"batch_mode":           "false",
			"parent_id":            rootFolderID,
		}
	}
	baseConfig := func() map[string]interface{} {
		return map[string]interface{}{
			"workspace":            workspace,
			"namespace":            namespace,
			"name":                 "unit-name",
			"sql_script":           "SELECT 1;",
			"session_cluster_name": "unit-cluster",
		}
	}
	initialObject := func(stateAttrs map[string]string) map[string]interface{} {
		object := map[string]interface{}{
			"workspace":          workspace,
			"namespace":          namespace,
			"sqlFileId":          sqlFileID,
			"name":               stateAttrs["name"],
			"sqlScript":          stateAttrs["sql_script"],
			"sessionClusterName": stateAttrs["session_cluster_name"],
			"description":        stateAttrs["description"],
			"parentId":           stateAttrs["parent_id"],
		}
		if stateAttrs["batch_mode"] != "" {
			object["batchMode"] = stateAttrs["batch_mode"]
		}
		return object
	}

	runUpdate := func(t *testing.T, mutateState func(map[string]string), mutateConfig func(map[string]interface{})) []sqlFileUnitRecordedRequest {
		t.Helper()
		stateAttrs := baseState()
		if mutateState != nil {
			mutateState(stateAttrs)
		}
		configRaw := baseConfig()
		if mutateConfig != nil {
			mutateConfig(configRaw)
		}
		recorder := &sqlFileUnitRecorder{}
		server := sqlFileUnitMockServer(t, recorder, initialObject(stateAttrs))
		apiClient := sqlFileUnitTestClient(t, server.URL)
		r := realtimecompute.ResourceRealtimeComputeSqlFile()
		prior := &sdktf.InstanceState{ID: stateAttrs["id"], Attributes: stateAttrs}

		diff, err := r.Diff(context.Background(), prior, sdktf.NewResourceConfigRaw(configRaw), apiClient)
		if err != nil {
			t.Fatalf("Diff() error: %v", err)
		}
		if diff == nil || diff.Empty() {
			t.Fatalf("expected a non-empty plan for config %#v", configRaw)
		}
		if diff.RequiresNew() {
			t.Fatalf("update unexpectedly requires replacement: %#v", diff)
		}
		if got := len(recorder.snapshot()); got != 0 {
			t.Fatalf("Diff() issued %d requests, want 0", got)
		}
		diff.RawConfig = sqlFileUnitRawConfig(r, configRaw)

		next, diags := r.Apply(context.Background(), prior, diff, apiClient)
		if diags.HasError() {
			t.Fatalf("Apply() diagnostics: %v", diags)
		}
		if next == nil || next.ID != prior.ID {
			t.Fatalf("Apply() state id = %#v, want %q", next, prior.ID)
		}
		return recorder.snapshot()
	}

	t.Run("unchanged empty description is omitted from the update body", func(t *testing.T) {
		requests := runUpdate(t,
			func(state map[string]string) { state["description"] = "" },
			func(cfg map[string]interface{}) { cfg["name"] = "unit-name-updated" },
		)
		patch := sqlFileUnitRequestOf(t, requests, http.MethodPatch, sqlFilePath)
		sqlFileUnitAssertBodyValue(t, patch.Body, "name", "unit-name-updated")
		sqlFileUnitAssertBodyValue(t, patch.Body, "sqlScript", "SELECT 1;")
		sqlFileUnitAssertBodyValue(t, patch.Body, "sessionClusterName", "unit-cluster")
		sqlFileUnitAssertBodyMissing(t, patch.Body, "description")
		sqlFileUnitAssertBodyValue(t, patch.Body, "batchMode", "false")
		sqlFileUnitAssertBodyValue(t, patch.Body, "parentId", rootFolderID)
		if got := sqlFileUnitRequestCount(requests, http.MethodGet, folderPath); got != 0 {
			t.Fatalf("folder lookup count = %d, want 0", got)
		}
	})

	t.Run("unchanged empty session_cluster_name is omitted from the update body", func(t *testing.T) {
		requests := runUpdate(t,
			func(state map[string]string) { state["session_cluster_name"] = "" },
			func(cfg map[string]interface{}) {
				cfg["name"] = "unit-name-updated"
				cfg["session_cluster_name"] = ""
			},
		)
		patch := sqlFileUnitRequestOf(t, requests, http.MethodPatch, sqlFilePath)
		sqlFileUnitAssertBodyMissing(t, patch.Body, "sessionClusterName")
		sqlFileUnitAssertBodyValue(t, patch.Body, "name", "unit-name-updated")
		sqlFileUnitAssertBodyValue(t, patch.Body, "sqlScript", "SELECT 1;")
	})

	t.Run("unchanged empty sql_script is omitted from the update body", func(t *testing.T) {
		requests := runUpdate(t,
			func(state map[string]string) { state["sql_script"] = "" },
			func(cfg map[string]interface{}) {
				cfg["name"] = "unit-name-updated"
				cfg["sql_script"] = ""
			},
		)
		patch := sqlFileUnitRequestOf(t, requests, http.MethodPatch, sqlFilePath)
		sqlFileUnitAssertBodyMissing(t, patch.Body, "sqlScript")
		sqlFileUnitAssertBodyValue(t, patch.Body, "name", "unit-name-updated")
		sqlFileUnitAssertBodyValue(t, patch.Body, "sessionClusterName", "unit-cluster")
	})

	t.Run("unchanged explicit empty description keeps an out-of-band remote description", func(t *testing.T) {
		stateAttrs := baseState()
		stateAttrs["description"] = ""
		remoteObject := initialObject(stateAttrs)
		remoteObject["description"] = "remote-only description"
		recorder := &sqlFileUnitRecorder{}
		server := sqlFileUnitMockServer(t, recorder, remoteObject)
		apiClient := sqlFileUnitTestClient(t, server.URL)
		r := realtimecompute.ResourceRealtimeComputeSqlFile()
		prior := &sdktf.InstanceState{ID: stateAttrs["id"], Attributes: stateAttrs}
		configRaw := baseConfig()
		configRaw["name"] = "unit-name-updated"
		configRaw["description"] = ""

		diff, err := r.Diff(context.Background(), prior, sdktf.NewResourceConfigRaw(configRaw), apiClient)
		if err != nil {
			t.Fatalf("Diff() error: %v", err)
		}
		diff.RawConfig = sqlFileUnitRawConfig(r, configRaw)
		next, diags := r.Apply(context.Background(), prior, diff, apiClient)
		if diags.HasError() {
			t.Fatalf("Apply() diagnostics: %v", diags)
		}
		if next == nil {
			t.Fatalf("Apply() returned nil state")
		}
		patch := sqlFileUnitRequestOf(t, recorder.snapshot(), http.MethodPatch, sqlFilePath)
		sqlFileUnitAssertBodyMissing(t, patch.Body, "description")
		if got := next.Attributes["description"]; got != "remote-only description" {
			t.Fatalf("description after update = %q, want %q", got, "remote-only description")
		}
	})

	t.Run("unchanged explicitly configured empty description is omitted from the update body", func(t *testing.T) {
		requests := runUpdate(t,
			func(state map[string]string) { state["description"] = "" },
			func(cfg map[string]interface{}) {
				cfg["name"] = "unit-name-updated"
				cfg["description"] = ""
			},
		)
		patch := sqlFileUnitRequestOf(t, requests, http.MethodPatch, sqlFilePath)
		sqlFileUnitAssertBodyMissing(t, patch.Body, "description")
	})

	t.Run("changed description to explicit empty clears the remote value", func(t *testing.T) {
		stateAttrs := baseState()
		stateAttrs["description"] = "old description"
		remoteObject := initialObject(stateAttrs)
		recorder := &sqlFileUnitRecorder{}
		server := sqlFileUnitMockServer(t, recorder, remoteObject)
		apiClient := sqlFileUnitTestClient(t, server.URL)
		r := realtimecompute.ResourceRealtimeComputeSqlFile()
		prior := &sdktf.InstanceState{ID: stateAttrs["id"], Attributes: stateAttrs}
		configRaw := baseConfig()
		configRaw["name"] = "unit-name-updated"
		configRaw["description"] = ""

		diff, err := r.Diff(context.Background(), prior, sdktf.NewResourceConfigRaw(configRaw), apiClient)
		if err != nil {
			t.Fatalf("Diff() error: %v", err)
		}
		diff.RawConfig = sqlFileUnitRawConfig(r, configRaw)
		next, diags := r.Apply(context.Background(), prior, diff, apiClient)
		if diags.HasError() {
			t.Fatalf("Apply() diagnostics: %v", diags)
		}
		if next == nil {
			t.Fatalf("Apply() returned nil state")
		}
		patch := sqlFileUnitRequestOf(t, recorder.snapshot(), http.MethodPatch, sqlFilePath)
		sqlFileUnitAssertBodyValue(t, patch.Body, "description", "")
		if got := next.Attributes["description"]; got != "" {
			t.Fatalf("description after update = %q, want empty", got)
		}
	})

	t.Run("removed description is serialized as empty string", func(t *testing.T) {
		requests := runUpdate(t,
			func(state map[string]string) { state["description"] = "old description" },
			nil,
		)
		patch := sqlFileUnitRequestOf(t, requests, http.MethodPatch, sqlFilePath)
		sqlFileUnitAssertBodyValue(t, patch.Body, "description", "")
		if got := sqlFileUnitRequestCount(requests, http.MethodGet, folderPath); got != 0 {
			t.Fatalf("folder lookup count = %d, want 0", got)
		}
	})

	t.Run("configured description is serialized verbatim", func(t *testing.T) {
		requests := runUpdate(t,
			func(state map[string]string) { state["description"] = "old description" },
			func(cfg map[string]interface{}) { cfg["description"] = "new description" },
		)
		patch := sqlFileUnitRequestOf(t, requests, http.MethodPatch, sqlFilePath)
		sqlFileUnitAssertBodyValue(t, patch.Body, "description", "new description")
	})

	t.Run("empty batch_mode state omits batchMode", func(t *testing.T) {
		requests := runUpdate(t,
			func(state map[string]string) { state["batch_mode"] = "" },
			func(cfg map[string]interface{}) { cfg["name"] = "unit-name-updated" },
		)
		patch := sqlFileUnitRequestOf(t, requests, http.MethodPatch, sqlFilePath)
		sqlFileUnitAssertBodyMissing(t, patch.Body, "batchMode")
		sqlFileUnitAssertBodyMissing(t, patch.Body, "description")
	})

	t.Run("configured batch_mode is serialized", func(t *testing.T) {
		requests := runUpdate(t,
			func(state map[string]string) { state["batch_mode"] = "false" },
			func(cfg map[string]interface{}) { cfg["batch_mode"] = "true" },
		)
		patch := sqlFileUnitRequestOf(t, requests, http.MethodPatch, sqlFilePath)
		sqlFileUnitAssertBodyValue(t, patch.Body, "batchMode", "true")
	})

	t.Run("explicit empty batch_mode keeps the computed state value", func(t *testing.T) {
		requests := runUpdate(t,
			nil,
			func(cfg map[string]interface{}) {
				cfg["name"] = "unit-name-updated"
				cfg["batch_mode"] = ""
			},
		)
		patch := sqlFileUnitRequestOf(t, requests, http.MethodPatch, sqlFilePath)
		sqlFileUnitAssertBodyValue(t, patch.Body, "batchMode", "false")
	})

	t.Run("unchanged empty parent_id omits parentId without folder lookup", func(t *testing.T) {
		requests := runUpdate(t,
			func(state map[string]string) { state["parent_id"] = "" },
			func(cfg map[string]interface{}) { cfg["name"] = "unit-name-updated" },
		)
		if got := sqlFileUnitRequestCount(requests, http.MethodGet, folderPath); got != 0 {
			t.Fatalf("folder lookup count = %d, want 0", got)
		}
		patch := sqlFileUnitRequestOf(t, requests, http.MethodPatch, sqlFilePath)
		sqlFileUnitAssertBodyMissing(t, patch.Body, "parentId")
	})

	t.Run("configured parent_id is serialized without folder lookup", func(t *testing.T) {
		requests := runUpdate(t,
			nil,
			func(cfg map[string]interface{}) { cfg["parent_id"] = "folder-2" },
		)
		if got := sqlFileUnitRequestCount(requests, http.MethodGet, folderPath); got != 0 {
			t.Fatalf("folder lookup count = %d, want 0", got)
		}
		patch := sqlFileUnitRequestOf(t, requests, http.MethodPatch, sqlFilePath)
		sqlFileUnitAssertBodyValue(t, patch.Body, "parentId", "folder-2")
	})

	t.Run("explicit empty parent_id keeps the computed state value", func(t *testing.T) {
		requests := runUpdate(t,
			nil,
			func(cfg map[string]interface{}) {
				cfg["name"] = "unit-name-updated"
				cfg["parent_id"] = ""
			},
		)
		if got := sqlFileUnitRequestCount(requests, http.MethodGet, folderPath); got != 0 {
			t.Fatalf("folder lookup count = %d, want 0", got)
		}
		patch := sqlFileUnitRequestOf(t, requests, http.MethodPatch, sqlFilePath)
		sqlFileUnitAssertBodyValue(t, patch.Body, "parentId", rootFolderID)
	})

	t.Run("timeouts-only diff skips PATCH and folder lookup", func(t *testing.T) {
		stateAttrs := baseState()
		recorder := &sqlFileUnitRecorder{}
		server := sqlFileUnitMockServer(t, recorder, initialObject(stateAttrs))
		apiClient := sqlFileUnitTestClient(t, server.URL)
		r := realtimecompute.ResourceRealtimeComputeSqlFile()
		prior := &sdktf.InstanceState{ID: stateAttrs["id"], Attributes: stateAttrs}
		diff := &sdktf.InstanceDiff{Meta: map[string]interface{}{
			schema.TimeoutKey: map[string]interface{}{
				schema.TimeoutCreate: 5 * time.Minute,
				schema.TimeoutUpdate: 5 * time.Minute,
				schema.TimeoutDelete: 5 * time.Minute,
			},
		}}

		if _, diags := r.Apply(context.Background(), prior, diff, apiClient); diags.HasError() {
			t.Fatalf("Apply() diagnostics: %v", diags)
		}
		requests := recorder.snapshot()
		if got := sqlFileUnitRequestCount(requests, http.MethodPatch, sqlFilePath); got != 0 {
			t.Fatalf("PATCH count = %d, want 0; requests: %#v", got, requests)
		}
		if got := sqlFileUnitRequestCount(requests, http.MethodGet, folderPath); got != 0 {
			t.Fatalf("folder lookup count = %d, want 0; requests: %#v", got, requests)
		}
		if got := sqlFileUnitRequestCount(requests, http.MethodGet, sqlFilePath); got != 1 {
			t.Fatalf("read count = %d, want 1; requests: %#v", got, requests)
		}
	})
}

// TestUnitRealtimeComputeSqlFileCreateRequestShape pins the serialized
// CreateSqlFile request body for explicitly configured empty strings and unset
// optional fields through the public resource entry (Diff/Apply against an
// isolated HTTP stub).
func TestUnitRealtimeComputeSqlFileCreateRequestShape(t *testing.T) {
	const (
		workspace  = "unit-ws"
		namespace  = "unit-ns"
		sqlFileID  = "unit-file"
		createPath = "/api/v2/namespaces/unit-ns/sql-file"
	)
	baseConfig := func() map[string]interface{} {
		return map[string]interface{}{
			"workspace":            workspace,
			"namespace":            namespace,
			"name":                 "unit-name",
			"sql_script":           "SELECT 1;",
			"session_cluster_name": "unit-cluster",
		}
	}
	runCreate := func(t *testing.T, mutateConfig func(map[string]interface{})) []sqlFileUnitRecordedRequest {
		t.Helper()
		configRaw := baseConfig()
		if mutateConfig != nil {
			mutateConfig(configRaw)
		}
		recorder := &sqlFileUnitRecorder{}
		server := sqlFileUnitMockServer(t, recorder, map[string]interface{}{})
		apiClient := sqlFileUnitTestClient(t, server.URL)
		r := realtimecompute.ResourceRealtimeComputeSqlFile()
		prior := &sdktf.InstanceState{}

		diff, err := r.Diff(context.Background(), prior, sdktf.NewResourceConfigRaw(configRaw), apiClient)
		if err != nil {
			t.Fatalf("Diff() error: %v", err)
		}
		if diff == nil || diff.Empty() {
			t.Fatalf("expected a non-empty creation plan for config %#v", configRaw)
		}
		diff.RawConfig = sqlFileUnitRawConfig(r, configRaw)
		next, diags := r.Apply(context.Background(), prior, diff, apiClient)
		if diags.HasError() {
			t.Fatalf("Apply() diagnostics: %v", diags)
		}
		if next == nil || next.ID != workspace+":"+namespace+":"+sqlFileID {
			t.Fatalf("Apply() state id = %#v, want composed id", next)
		}
		return recorder.snapshot()
	}

	t.Run("explicit empty session_cluster_name and description are sent at create", func(t *testing.T) {
		requests := runCreate(t, func(cfg map[string]interface{}) {
			cfg["session_cluster_name"] = ""
			cfg["description"] = ""
		})
		post := sqlFileUnitRequestOf(t, requests, http.MethodPost, createPath)
		sqlFileUnitAssertBodyValue(t, post.Body, "sessionClusterName", "")
		sqlFileUnitAssertBodyValue(t, post.Body, "description", "")
		sqlFileUnitAssertBodyValue(t, post.Body, "name", "unit-name")
		sqlFileUnitAssertBodyValue(t, post.Body, "sqlScript", "SELECT 1;")
	})

	t.Run("unset description is omitted at create", func(t *testing.T) {
		requests := runCreate(t, nil)
		post := sqlFileUnitRequestOf(t, requests, http.MethodPost, createPath)
		sqlFileUnitAssertBodyMissing(t, post.Body, "description")
		sqlFileUnitAssertBodyValue(t, post.Body, "sessionClusterName", "unit-cluster")
		sqlFileUnitAssertBodyValue(t, post.Body, "name", "unit-name")
		sqlFileUnitAssertBodyValue(t, post.Body, "sqlScript", "SELECT 1;")
	})
}
