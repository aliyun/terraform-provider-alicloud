package esa_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	esa "github.com/aliyun/terraform-provider-alicloud/alicloud/service/esa"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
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
						"latest_code_version": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"code", "code_description", "deploy_env"},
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
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"code", "code_description", "deploy_env"},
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
