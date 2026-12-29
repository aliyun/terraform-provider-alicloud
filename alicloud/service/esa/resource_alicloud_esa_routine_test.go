package esa_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/esa"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Test ESA Routine.
func TestAccAliCloudESARoutine_basic(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_esa_routine.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudESARoutineMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEsaRoutine")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tftestacc%d", rand)
	var latestCodeVersion string

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudESARoutineBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":             name,
					"description":      "tf-test-routine",
					"has_assets":       true,
					"code":             "addEventListener('fetch', e => e.respondWith(new Response('v1')))",
					"code_description": "version 1",
					"deploy_env":       "staging",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":                acctest.CHECKSET,
						"has_assets":          "true",
						"code":                acctest.CHECKSET,
						"code_description":    "version 1",
						"deploy_env":          "staging",
						"latest_code_version": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"code":             "addEventListener('fetch', e => e.respondWith(new Response('v2')))",
					"code_description": "version 2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"code":                acctest.CHECKSET,
						"code_description":    "version 2",
						"latest_code_version": acctest.CHECKSET,
					}),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok || rs.Primary == nil {
							return fmt.Errorf("resource %s not found in state", resourceId)
						}
						latestCodeVersion = rs.Primary.Attributes["latest_code_version"]
						if latestCodeVersion == "" {
							return fmt.Errorf("latest_code_version is empty after update")
						}
						return nil
					},
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"deploy_env": "production",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"code_description":    "version 2",
						"deploy_env":          "production",
						"latest_code_version": acctest.CHECKSET,
					}),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok || rs.Primary == nil {
							return fmt.Errorf("resource %s not found in state", resourceId)
						}
						got := rs.Primary.Attributes["latest_code_version"]
						if got == "" || got == latestCodeVersion {
							return fmt.Errorf("latest_code_version = %q, want a new version after deploy_env update (previous %s)", got, latestCodeVersion)
						}
						latestCodeVersion = got
						return nil
					},
				),
			},
			{
				ResourceName: resourceId,
				ImportState:  true,
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 || states[0] == nil {
						return fmt.Errorf("expected one imported routine state, got %d", len(states))
					}
					attrs := states[0].Attributes
					// Routine source content is not returned by the API, so the imported code stays empty.
					for field, want := range map[string]string{
						"name":                name,
						"description":         "tf-test-routine",
						"has_assets":          "true",
						"code_description":    "version 2",
						"deploy_env":          "production",
						"latest_code_version": latestCodeVersion,
						"code":                "",
					} {
						if got := attrs[field]; got != want {
							return fmt.Errorf("imported state %s = %q, want %q", field, got, want)
						}
					}
					if attrs["create_time"] == "" {
						return fmt.Errorf("imported state create_time is empty")
					}
					return nil
				},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"code": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"code":                acctest.REMOVEKEY,
						"code_description":    "version 2",
						"deploy_env":          "production",
						"latest_code_version": acctest.CHECKSET,
					}),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok || rs.Primary == nil {
							return fmt.Errorf("resource %s not found in state", resourceId)
						}
						if got := rs.Primary.Attributes["latest_code_version"]; got != latestCodeVersion {
							return fmt.Errorf("latest_code_version changed from %s to %s after import verification and re-apply", latestCodeVersion, got)
						}
						return nil
					},
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"code_description": acctest.REMOVEKEY,
					"deploy_env":       acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"code_description":    "version 2",
						"deploy_env":          "production",
						"latest_code_version": acctest.CHECKSET,
					}),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok || rs.Primary == nil {
							return fmt.Errorf("resource %s not found in state", resourceId)
						}
						if got := rs.Primary.Attributes["latest_code_version"]; got != latestCodeVersion {
							return fmt.Errorf("latest_code_version changed from %s to %s after omitting code_description and deploy_env", latestCodeVersion, got)
						}
						return nil
					},
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"deploy_env": "staging",
				}),
				ExpectError: regexp.MustCompile(`code_description and deploy_env can only be updated together with code`),
			},
		},
	})
}

var AliCloudESARoutineMap = map[string]string{
	"id":                  acctest.CHECKSET,
	"create_time":         acctest.CHECKSET,
	"latest_code_version": acctest.CHECKSET,
}

// Test ESA Routine with has_assets omitted, exercising the server default path.
func TestAccAliCloudESARoutine_hasAssetsDefault(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_routine.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudESARoutineMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEsaRoutine")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tftestacc%d", rand)

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudESARoutineBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":        name,
					"description": "tf-test-routine-default",
					"code":        "addEventListener('fetch', e => e.respondWith(new Response('default')))",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":       acctest.CHECKSET,
						"has_assets": "false",
					}),
				),
			},
			{
				ResourceName: resourceId,
				ImportState:  true,
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 || states[0] == nil {
						return fmt.Errorf("expected one imported routine state, got %d", len(states))
					}
					attrs := states[0].Attributes
					// Routine source content is not returned by the API, so the imported code stays empty.
					for field, want := range map[string]string{
						"name":             name,
						"description":      "tf-test-routine-default",
						"has_assets":       "false",
						"code_description": "",
						"deploy_env":       "",
						"code":             "",
					} {
						if got := attrs[field]; got != want {
							return fmt.Errorf("imported state %s = %q, want %q", field, got, want)
						}
					}
					if attrs["latest_code_version"] == "" {
						return fmt.Errorf("imported state latest_code_version is empty")
					}
					if attrs["create_time"] == "" {
						return fmt.Errorf("imported state create_time is empty")
					}
					return nil
				},
			},
		},
	})
}

func AliCloudESARoutineBasicDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}
`, name)
}

func TestUnitEsaRoutineHasAssetsRequestMatrix(t *testing.T) {
	for _, tc := range []struct {
		name       string
		configured interface{}
		wantWire   interface{}
		readback   bool
	}{
		{name: "unset_is_absent", readback: true},
		{name: "explicit_false_is_sent", configured: false, wantWire: false, readback: true},
		{name: "explicit_true_is_sent", configured: true, wantWire: true, readback: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var createCalls int32
			var hasAssetsValues []string
			var hasAssetsPresent bool
			apiClient := testUnitEsaRoutineClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse RPC request: %v", err)
					return
				}
				switch r.Form.Get("Action") {
				case "CreateRoutine":
					atomic.AddInt32(&createCalls, 1)
					values, present := r.Form["HasAssets"]
					hasAssetsPresent = present
					hasAssetsValues = append([]string(nil), values...)
					testUnitEsaRoutineWriteJSON(t, w, http.StatusOK, map[string]interface{}{"RequestId": "mock-create", "Status": "OK"})
				case "GetRoutine":
					testUnitEsaRoutineWriteJSON(t, w, http.StatusOK, map[string]interface{}{
						"RequestId": "mock-get", "CreateTime": "2026-12-20T00:00:00Z", "Description": "unit", "HasAssets": tc.readback,
					})
				case "ListRoutineCodeVersions":
					testUnitEsaRoutineWriteJSON(t, w, http.StatusOK, map[string]interface{}{"RequestId": "mock-list", "CodeVersions": []interface{}{}})
				default:
					t.Errorf("unexpected RPC action: %s", r.Form.Get("Action"))
					testUnitEsaRoutineWriteJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction", "Message": "unexpected action"})
				}
			})

			r := testUnitEsaRoutineResource(t)
			config := map[string]interface{}{"name": "unit-routine"}
			if tc.configured != nil {
				config["has_assets"] = tc.configured
			}
			d := schema.TestResourceDataRaw(t, r.Schema, config)
			if err := r.Create(d, apiClient); err != nil {
				t.Fatalf("Create returned error: %v", err)
			}
			if got := atomic.LoadInt32(&createCalls); got != 1 {
				t.Fatalf("CreateRoutine calls = %d, want 1", got)
			}
			if tc.wantWire == nil {
				if hasAssetsPresent {
					t.Fatalf("HasAssets was sent as %v, want field absent", hasAssetsValues)
				}
			} else {
				want := fmt.Sprint(tc.wantWire)
				if !hasAssetsPresent || len(hasAssetsValues) != 1 || hasAssetsValues[0] != want {
					t.Fatalf("HasAssets wire values = %v (present=%v), want [%s]", hasAssetsValues, hasAssetsPresent, want)
				}
			}
			if got := d.Get("has_assets").(bool); got != tc.readback {
				t.Fatalf("state has_assets = %v, want GetRoutine readback %v", got, tc.readback)
			}
		})
	}
}

func TestUnitEsaRoutineReadBackfillsLatestCodeVersionMetadata(t *testing.T) {
	for _, tc := range []struct {
		name            string
		versions        []interface{}
		initDescription string
		initDeployEnv   string
		wantVersion     string
		wantDescription string
		wantDeployEnv   string
	}{
		{
			name: "latest_version_metadata_backfilled",
			versions: []interface{}{
				map[string]interface{}{"CodeVersion": "1", "CodeDescription": "version 1", "DeployEnv": "staging"},
			},
			wantVersion:     "1",
			wantDescription: "version 1",
			wantDeployEnv:   "staging",
		},
		{
			name:     "no_code_version_keeps_fields_empty",
			versions: []interface{}{},
		},
		{
			name: "latest_version_without_metadata_clears_stale_state",
			versions: []interface{}{
				map[string]interface{}{"CodeVersion": "3"},
			},
			initDescription: "stale",
			initDeployEnv:   "production",
			wantVersion:     "3",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apiClient := testUnitEsaRoutineClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse RPC request: %v", err)
					return
				}
				switch r.Form.Get("Action") {
				case "GetRoutine":
					testUnitEsaRoutineWriteJSON(t, w, http.StatusOK, map[string]interface{}{
						"CreateTime": "2026-12-20T00:00:00Z", "Description": "unit", "HasAssets": false,
					})
				case "ListRoutineCodeVersions":
					testUnitEsaRoutineWriteJSON(t, w, http.StatusOK, map[string]interface{}{"CodeVersions": tc.versions})
				default:
					t.Errorf("unexpected RPC action: %s", r.Form.Get("Action"))
					testUnitEsaRoutineWriteJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction", "Message": "unexpected action"})
				}
			})

			r := testUnitEsaRoutineResource(t)
			config := map[string]interface{}{"name": "unit-routine"}
			if tc.initDescription != "" {
				config["code_description"] = tc.initDescription
			}
			if tc.initDeployEnv != "" {
				config["deploy_env"] = tc.initDeployEnv
			}
			d := schema.TestResourceDataRaw(t, r.Schema, config)
			d.SetId("unit-routine")
			if err := r.Read(d, apiClient); err != nil {
				t.Fatalf("Read returned error: %v", err)
			}
			for field, want := range map[string]string{
				"latest_code_version": tc.wantVersion,
				"code_description":    tc.wantDescription,
				"deploy_env":          tc.wantDeployEnv,
			} {
				if got := d.Get(field).(string); got != want {
					t.Fatalf("state %s = %q, want %q", field, got, want)
				}
			}
		})
	}
}

func TestUnitEsaRoutineReadLatestCodeVersionErrors(t *testing.T) {
	for _, tc := range []struct {
		name        string
		listStatus  int
		listBody    map[string]interface{}
		wantErr     string
		wantCleared bool
	}{
		{
			name:        "routine_not_exist_clears_state",
			listStatus:  http.StatusBadRequest,
			listBody:    map[string]interface{}{"Code": "RoutineNotExist", "Message": "The routine name does not exist."},
			wantCleared: true,
		},
		{
			name:       "internal_exception_propagates",
			listStatus: http.StatusBadRequest,
			listBody:   map[string]interface{}{"Code": "InternalException", "Message": "mock list failure"},
			wantErr:    "InternalException",
		},
		{
			name:       "invalid_parameter_propagates",
			listStatus: http.StatusBadRequest,
			listBody:   map[string]interface{}{"Code": "InvalidParameter", "Message": "mock list failure"},
			wantErr:    "InvalidParameter",
		},
		{
			name:       "missing_code_versions_payload_propagates",
			listStatus: http.StatusOK,
			listBody:   map[string]interface{}{"TotalCount": 0},
			wantErr:    "CodeVersions",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apiClient := testUnitEsaRoutineClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse RPC request: %v", err)
					return
				}
				switch r.Form.Get("Action") {
				case "GetRoutine":
					testUnitEsaRoutineWriteJSON(t, w, http.StatusOK, map[string]interface{}{
						"CreateTime": "2026-12-20T00:00:00Z", "Description": "unit", "HasAssets": false,
					})
				case "ListRoutineCodeVersions":
					testUnitEsaRoutineWriteJSON(t, w, tc.listStatus, tc.listBody)
				default:
					t.Errorf("unexpected RPC action: %s", r.Form.Get("Action"))
					testUnitEsaRoutineWriteJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction", "Message": "unexpected action"})
				}
			})

			r := testUnitEsaRoutineResource(t)
			d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"name": "unit-routine"})
			d.SetId("unit-routine")
			err := r.Read(d, apiClient)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("Read succeeded, want error containing %q", tc.wantErr)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("Read error = %v, want containing %q", err, tc.wantErr)
				}
				if d.Id() != "unit-routine" {
					t.Fatalf("Read cleared ID %q on propagated error", d.Id())
				}
				return
			}
			if err != nil {
				t.Fatalf("Read returned error: %v", err)
			}
			if tc.wantCleared && d.Id() != "" {
				t.Fatalf("Read kept ID %q, want cleared on absence", d.Id())
			}
		})
	}
}

func TestUnitEsaRoutineUpdateRequiresCodeForMetadataChange(t *testing.T) {
	apiClient := testUnitEsaRoutineClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse RPC request: %v", err)
			return
		}
		t.Errorf("unexpected RPC action: %s", r.Form.Get("Action"))
		testUnitEsaRoutineWriteJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction", "Message": "unexpected action"})
	})
	r := testUnitEsaRoutineResource(t)
	for _, field := range []string{"code_description", "deploy_env"} {
		t.Run(field, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"name": "unit-routine", field: "production"})
			d.SetId("unit-routine")
			err := r.Update(d, apiClient)
			if err == nil {
				t.Fatalf("Update succeeded without code, want error")
			}
			if !strings.Contains(err.Error(), "can only be updated together with code") {
				t.Fatalf("Update error = %v, want metadata-requires-code error", err)
			}
		})
	}
}

func TestUnitEsaRoutineCreateRetryPolicy(t *testing.T) {
	for _, tc := range []struct {
		name      string
		code      string
		status    int
		wantCalls int32
		wantErr   bool
	}{
		{name: "retry_internal_operation_error", code: "InternalOperationError", status: http.StatusBadRequest, wantCalls: 2},
		{name: "retry_depended_by_others", code: "DependedByOthers", status: http.StatusBadRequest, wantCalls: 2},
		{name: "retry_internal_exception", code: "InternalException", status: http.StatusBadRequest, wantCalls: 2},
		{name: "retry_user_operation_locked", code: "UserOperationStatusIsLocked", status: http.StatusBadRequest, wantCalls: 2},
		{name: "duplicate_name_is_terminal", code: "RoutineAlreadyExist", status: http.StatusBadRequest, wantCalls: 1, wantErr: true},
		{name: "invalid_parameter_is_terminal", code: "InvalidParameter", status: http.StatusBadRequest, wantCalls: 1, wantErr: true},
		{name: "server_error_is_not_replayed", code: "InternalError", status: http.StatusInternalServerError, wantCalls: 1, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var createCalls int32
			apiClient := testUnitEsaRoutineClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse RPC request: %v", err)
					return
				}
				switch r.Form.Get("Action") {
				case "CreateRoutine":
					call := atomic.AddInt32(&createCalls, 1)
					if call == 1 {
						testUnitEsaRoutineWriteJSON(t, w, tc.status, map[string]interface{}{"RequestId": "mock-create", "Code": tc.code, "Message": "mock create failure"})
						return
					}
					testUnitEsaRoutineWriteJSON(t, w, http.StatusOK, map[string]interface{}{"RequestId": "mock-create", "Status": "OK"})
				case "GetRoutine":
					testUnitEsaRoutineWriteJSON(t, w, http.StatusOK, map[string]interface{}{
						"RequestId": "mock-get", "CreateTime": "2026-12-20T00:00:00Z", "Description": "unit", "HasAssets": false,
					})
				case "ListRoutineCodeVersions":
					testUnitEsaRoutineWriteJSON(t, w, http.StatusOK, map[string]interface{}{"RequestId": "mock-list", "CodeVersions": []interface{}{}})
				default:
					t.Errorf("unexpected RPC action: %s", r.Form.Get("Action"))
					testUnitEsaRoutineWriteJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction", "Message": "unexpected action"})
				}
			})

			r := testUnitEsaRoutineResource(t)
			d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"name": "unit-routine"})
			err := r.Create(d, apiClient)
			if tc.wantErr {
				if err == nil {
					t.Fatal("Create succeeded, want terminal error")
				}
				if !strings.Contains(err.Error(), tc.code) {
					t.Fatalf("Create error = %v, want code %s", err, tc.code)
				}
			} else if err != nil {
				t.Fatalf("Create returned error after transient response: %v", err)
			}
			if got := atomic.LoadInt32(&createCalls); got != tc.wantCalls {
				t.Fatalf("CreateRoutine calls = %d, want %d", got, tc.wantCalls)
			}
		})
	}
}

func testUnitEsaRoutineResource(t *testing.T) *schema.Resource {
	t.Helper()
	for _, registered := range esa.ServicePackage().SDKResources {
		if registered.TypeName == "alicloud_esa_routine" {
			return registered.Factory()
		}
	}
	t.Fatal("alicloud_esa_routine is not registered")
	return nil
}

func testUnitEsaRoutineClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	staticCredential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("unit-test-access-key").SetAccessKeySecret("unit-test-secret-key"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := &sync.Map{}
	endpoints.Store("esa", strings.TrimPrefix(server.URL, "http://"))
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	t.Setenv("no_proxy", "127.0.0.1,localhost")
	cfg := &config.Config{
		AccessKey: "unit-test-access-key", SecretKey: "unit-test-secret-key", Credential: staticCredential,
		RegionId: "cn-hangzhou", AccountType: "ResourceOwner", Protocol: "HTTP", SkipRegionValidation: true,
		Endpoints: endpoints, SignVersion: &sync.Map{}, ClientReadTimeout: 5000, ClientConnectTimeout: 5000,
	}
	apiClient, err := client.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return apiClient
}

func testUnitEsaRoutineWriteJSON(t *testing.T, w http.ResponseWriter, status int, response map[string]interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		t.Errorf("write RPC response: %v", err)
	}
}
