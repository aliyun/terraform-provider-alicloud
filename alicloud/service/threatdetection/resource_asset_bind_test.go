package threatdetection_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/threatdetection"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tFacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test ThreatDetection AssetBind. >>> Resource test cases, automatically generated.
// Case 后付费授权绑定 10510
// lintignore: AT001
func TestAccAliCloudThreatDetectionAssetBind_basic10510(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_asset_bind.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudThreatDetectionAssetBindMap10510)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return threatdetection.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeThreatDetectionAssetBind")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccthreatdetection%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudThreatDetectionAssetBindBasicDependence10510)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"uuid":                "${data.alicloud_threat_detection_assets.default.assets.0.uuid}",
					"auth_version":        "5",
					"update_if_necessary": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"uuid":                acctest.CHECKSET,
						"auth_version":        acctest.CHECKSET,
						"update_if_necessary": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"update_if_necessary"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auth_version":        "7",
					"update_if_necessary": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auth_version":        acctest.CHECKSET,
						"update_if_necessary": "true",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"update_if_necessary"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"update_if_necessary": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"update_if_necessary": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"update_if_necessary"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"update_if_necessary": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"uuid": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"update_if_necessary"},
			},
		},
	})
}

var AlicloudThreatDetectionAssetBindMap10510 = map[string]string{}

func AlicloudThreatDetectionAssetBindBasicDependence10510(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_threat_detection_assets" "default" {
  machine_types = "ecs"
}
`, name)
}

// Test ThreatDetection AssetBind. <<< Resource test cases, automatically generated.

func assetBindTestResource() *schema.Resource {
	for _, registered := range threatdetection.ServicePackage().SDKResources {
		if registered.TypeName == "alicloud_threat_detection_asset_bind" {
			return registered.Factory()
		}
	}
	return nil
}

func newAssetBindWireClient(t *testing.T, endpoint string) *client.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build dummy credential: %s", err)
	}
	endpoints := new(sync.Map)
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	apiClient, err := client.NewClient(cfg)
	if err != nil {
		t.Fatalf("build client: %s", err)
	}
	endpoints.Store("sas", endpoint)
	return apiClient
}

func assetBindRawConfigValue(config map[string]interface{}) cty.Value {
	values := map[string]cty.Value{
		"auth_version":        cty.NullVal(cty.Number),
		"update_if_necessary": cty.NullVal(cty.Bool),
		"uuid":                cty.NullVal(cty.String),
	}
	if value, ok := config["auth_version"]; ok {
		values["auth_version"] = cty.NumberIntVal(int64(value.(int)))
	}
	if value, ok := config["update_if_necessary"]; ok {
		values["update_if_necessary"] = cty.BoolVal(value.(bool))
	}
	if value, ok := config["uuid"]; ok {
		values["uuid"] = cty.StringVal(value.(string))
	}
	return cty.ObjectVal(values)
}

func TestUnitThreatDetectionAssetBindUpdateRequestVersion(t *testing.T) {
	const assetID = "asset-update-version"
	tests := []struct {
		name            string
		initial         map[string]string
		config          map[string]interface{}
		wantFlag        string
		wantAuthVersion string
	}{
		{
			name:     "false_to_true_without_auth_version",
			initial:  map[string]string{"update_if_necessary": "false"},
			config:   map[string]interface{}{"uuid": assetID, "update_if_necessary": true},
			wantFlag: "true",
		},
		{
			name:     "true_to_false_without_auth_version",
			initial:  map[string]string{"update_if_necessary": "true"},
			config:   map[string]interface{}{"uuid": assetID, "update_if_necessary": false},
			wantFlag: "false",
		},
		{
			name:     "remove_without_auth_version",
			initial:  map[string]string{"update_if_necessary": "true"},
			config:   map[string]interface{}{"uuid": assetID},
			wantFlag: "false",
		},
		{
			name:            "with_auth_version",
			initial:         map[string]string{"auth_version": "7", "update_if_necessary": "false"},
			config:          map[string]interface{}{"uuid": assetID, "auth_version": 7, "update_if_necessary": true},
			wantFlag:        "true",
			wantAuthVersion: "7",
		},
		{
			name:            "auth_version_only_with_constant_true",
			initial:         map[string]string{"auth_version": "5", "update_if_necessary": "true"},
			config:          map[string]interface{}{"uuid": assetID, "auth_version": 7, "update_if_necessary": true},
			wantFlag:        "true",
			wantAuthVersion: "7",
		},
		{
			name:            "auth_version_only_with_constant_false",
			initial:         map[string]string{"auth_version": "5", "update_if_necessary": "false"},
			config:          map[string]interface{}{"uuid": assetID, "auth_version": 7, "update_if_necessary": false},
			wantAuthVersion: "7",
		},
		{
			name:            "auth_version_only_without_flag",
			initial:         map[string]string{"auth_version": "5"},
			config:          map[string]interface{}{"uuid": assetID, "auth_version": 7},
			wantAuthVersion: "7",
		},
		{
			name:            "constant_true_target_version_five",
			initial:         map[string]string{"auth_version": "7", "update_if_necessary": "true"},
			config:          map[string]interface{}{"uuid": assetID, "auth_version": 5, "update_if_necessary": true},
			wantFlag:        "true",
			wantAuthVersion: "5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var updates []url.Values
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse form: %s", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "UpdatePostPaidBindRel":
					updates = append(updates, r.Form)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-update"})
				case "DescribeAssetDetailByUuid":
					detail := map[string]interface{}{"Uuid": assetID}
					if tt.wantAuthVersion != "" {
						detail["AuthVersion"] = tt.config["auth_version"]
					}
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"AssetDetail": detail})
				default:
					t.Errorf("unexpected Action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()
			endpoint := strings.TrimPrefix(server.URL, "http://")
			t.Setenv("NO_PROXY", endpoint)
			apiClient := newAssetBindWireClient(t, endpoint)
			r := assetBindTestResource()
			if r == nil {
				t.Fatal("alicloud_threat_detection_asset_bind is not registered")
			}

			attributes := map[string]string{"id": assetID, "uuid": assetID}
			for key, value := range tt.initial {
				attributes[key] = value
			}
			state := &terraform.InstanceState{ID: assetID, Attributes: attributes}
			diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(tt.config), nil)
			if err != nil {
				t.Fatalf("diff update: %s", err)
			}
			if diff == nil || diff.Empty() || diff.RequiresNew() {
				t.Fatalf("configuration change must be an in-place update, diff = %#v", diff)
			}
			diff.RawConfig = assetBindRawConfigValue(tt.config)
			if _, diags := r.Apply(context.Background(), state, diff, apiClient); diags.HasError() {
				t.Fatalf("apply update: %v", diags)
			}
			if len(updates) != 1 {
				t.Fatalf("UpdatePostPaidBindRel request count = %d, want 1", len(updates))
			}
			request := updates[0]
			if tt.wantFlag == "" {
				if request.Has("UpdateIfNecessary") {
					t.Fatalf("UpdateIfNecessary must be omitted for an unchanged false or omitted argument; request = %#v", request)
				}
			} else if got := request.Get("UpdateIfNecessary"); got != tt.wantFlag {
				t.Fatalf("UpdateIfNecessary = %q, want %q; request = %#v", got, tt.wantFlag, request)
			}
			if got := request.Get("BindAction.1.UuidList.1"); got != assetID {
				t.Fatalf("BindAction.1.UuidList.1 = %q, want %q; request = %#v", got, assetID, request)
			}
			if tt.wantAuthVersion == "" {
				if request.Has("BindAction.1.Version") {
					t.Fatalf("Version must be omitted without auth_version; request = %#v", request)
				}
			} else if got := request.Get("BindAction.1.Version"); got != tt.wantAuthVersion {
				t.Fatalf("BindAction.1.Version = %q, want %q; request = %#v", got, tt.wantAuthVersion, request)
			}
		})
	}
}

func TestUnitThreatDetectionAssetBindReadMissingAuthVersion(t *testing.T) {
	const assetID = "asset-read-missing-version"
	for _, withNull := range []bool{false, true} {
		name := "omitted"
		if withNull {
			name = "null"
		}
		t.Run(name, func(t *testing.T) {
			var updates []url.Values
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse form: %s", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "UpdatePostPaidBindRel":
					updates = append(updates, r.Form)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-update"})
				case "DescribeAssetDetailByUuid":
					detail := map[string]interface{}{"Uuid": assetID}
					if withNull {
						detail["AuthVersion"] = nil
					}
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"AssetDetail": detail})
				default:
					t.Errorf("unexpected Action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()
			endpoint := strings.TrimPrefix(server.URL, "http://")
			t.Setenv("NO_PROXY", endpoint)
			apiClient := newAssetBindWireClient(t, endpoint)
			r := assetBindTestResource()
			if r == nil {
				t.Fatal("alicloud_threat_detection_asset_bind is not registered")
			}

			state := &terraform.InstanceState{ID: assetID, Attributes: map[string]string{
				"id": assetID, "uuid": assetID, "auth_version": "7", "update_if_necessary": "false",
			}}
			refreshed, diags := r.RefreshWithoutUpgrade(context.Background(), state, apiClient)
			if diags.HasError() {
				t.Fatalf("refresh: %v", diags)
			}
			if got := refreshed.Attributes["auth_version"]; got != "0" {
				t.Fatalf("refreshed auth_version = %q, want 0", got)
			}
			diff, err := r.Diff(context.Background(), refreshed, terraform.NewResourceConfigRaw(map[string]interface{}{
				"uuid": assetID, "auth_version": 7, "update_if_necessary": false,
			}), nil)
			if err != nil {
				t.Fatalf("diff refreshed state: %s", err)
			}
			if diff == nil {
				t.Fatal("missing remote AuthVersion must produce a diff")
			}
			change := diff.Attributes["auth_version"]
			if change == nil || change.Old != "0" || change.New != "7" {
				t.Fatalf("missing remote AuthVersion must expose 0 -> 7 drift, diff = %#v", diff)
			}

			updateConfig := map[string]interface{}{"uuid": assetID, "update_if_necessary": true}
			updateDiff, err := r.Diff(context.Background(), refreshed, terraform.NewResourceConfigRaw(updateConfig), nil)
			if err != nil {
				t.Fatalf("diff flag-only update after refresh: %s", err)
			}
			if updateDiff == nil || updateDiff.Empty() {
				t.Fatal("flag-only update after refresh must produce a diff")
			}
			updateDiff.RawConfig = assetBindRawConfigValue(updateConfig)
			if _, diags := r.Apply(context.Background(), refreshed, updateDiff, apiClient); diags.HasError() {
				t.Fatalf("apply flag-only update after refresh: %v", diags)
			}
			if len(updates) != 1 {
				t.Fatalf("UpdatePostPaidBindRel request count = %d, want 1", len(updates))
			}
			if got := updates[0].Get("UpdateIfNecessary"); got != "true" {
				t.Fatalf("UpdateIfNecessary = %q, want true", got)
			}
			if got := updates[0].Get("BindAction.1.UuidList.1"); got != assetID {
				t.Fatalf("BindAction.1.UuidList.1 = %q, want %q", got, assetID)
			}
			if updates[0].Has("BindAction.1.Version") {
				t.Fatalf("refreshed zero state must not send Version without configured auth_version; request = %#v", updates[0])
			}
		})
	}
}

func TestUnitThreatDetectionAssetBindResultCode(t *testing.T) {
	const assetID = "asset-result-code"
	tests := []struct {
		name       string
		resultCode int
		httpStatus int
		wantError  string
	}{
		{name: "success", resultCode: 0, httpStatus: http.StatusOK},
		{name: "invalid_parameter", resultCode: 1, httpStatus: http.StatusOK, wantError: "ResultCode=1"},
		{name: "missing_server_authorization", resultCode: 2, httpStatus: http.StatusOK, wantError: "ResultCode=2"},
		{name: "missing_core_authorization", resultCode: 3, httpStatus: http.StatusOK, wantError: "ResultCode=3"},
		{name: "postpaid_not_enabled", resultCode: 4, httpStatus: http.StatusOK, wantError: "ResultCode=4"},
		{name: "account_suspended", resultCode: 5, httpStatus: http.StatusOK, wantError: "ResultCode=5"},
		{name: "serverless_not_enabled", resultCode: 6, httpStatus: http.StatusOK, wantError: "ResultCode=6"},
		{name: "post_host_unavailable", resultCode: 7, httpStatus: http.StatusOK, wantError: "ResultCode=7"},
		{name: "binding_exception", resultCode: -1, httpStatus: http.StatusOK, wantError: "ResultCode=-1"},
		{name: "http_error", resultCode: 0, httpStatus: http.StatusBadRequest, wantError: "InvalidTest"},
	}

	for _, operation := range []string{"create", "update"} {
		for _, tt := range tests {
			t.Run(operation+"/"+tt.name, func(t *testing.T) {
				updateCount := 0
				readCount := 0
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if err := r.ParseForm(); err != nil {
						t.Errorf("parse form: %s", err)
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					switch r.Form.Get("Action") {
					case "UpdatePostPaidBindRel":
						updateCount++
						w.WriteHeader(tt.httpStatus)
						response := map[string]interface{}{"RequestId": "test-result-code"}
						if tt.httpStatus == http.StatusOK {
							response["ResultCode"] = tt.resultCode
						} else {
							response["Code"] = "InvalidTest"
							response["Message"] = "synthetic HTTP failure"
						}
						_ = json.NewEncoder(w).Encode(response)
					case "DescribeAssetDetailByUuid":
						readCount++
						_ = json.NewEncoder(w).Encode(map[string]interface{}{
							"AssetDetail": map[string]interface{}{"Uuid": assetID, "AuthVersion": 7},
						})
					default:
						t.Errorf("unexpected Action %q", r.Form.Get("Action"))
						w.WriteHeader(http.StatusBadRequest)
					}
				}))
				defer server.Close()
				endpoint := strings.TrimPrefix(server.URL, "http://")
				t.Setenv("NO_PROXY", endpoint)
				apiClient := newAssetBindWireClient(t, endpoint)
				r := assetBindTestResource()
				if r == nil {
					t.Fatal("alicloud_threat_detection_asset_bind is not registered")
				}

				config := map[string]interface{}{"uuid": assetID, "auth_version": 7, "update_if_necessary": true}
				state := &terraform.InstanceState{}
				if operation == "update" {
					state = &terraform.InstanceState{ID: assetID, Attributes: map[string]string{
						"id": assetID, "uuid": assetID, "auth_version": "7", "update_if_necessary": "false",
					}}
				}
				diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
				if err != nil {
					t.Fatalf("diff %s: %s", operation, err)
				}
				if diff == nil || diff.Empty() {
					t.Fatalf("%s configuration must produce a diff", operation)
				}
				diff.RawConfig = assetBindRawConfigValue(config)
				newState, diags := r.Apply(context.Background(), state, diff, apiClient)
				if updateCount != 1 {
					t.Fatalf("UpdatePostPaidBindRel request count = %d, want 1", updateCount)
				}
				if tt.wantError != "" {
					if !diags.HasError() {
						t.Fatalf("%s must fail for %s", operation, tt.name)
					}
					if got := fmt.Sprint(diags); !strings.Contains(got, tt.wantError) {
						t.Fatalf("%s error = %s, want substring %q", operation, got, tt.wantError)
					} else if tt.httpStatus == http.StatusOK && !strings.Contains(got, "RequestId: test-result-code") {
						t.Fatalf("%s error = %s, want original RequestId", operation, got)
					}
					if readCount != 0 {
						t.Fatalf("DescribeAssetDetailByUuid request count = %d, want 0 after failed write", readCount)
					}
					if operation == "create" && newState != nil && newState.ID != "" {
						t.Fatalf("failed create must not set a resource ID, state = %#v", newState)
					}
					return
				}
				if diags.HasError() {
					t.Fatalf("apply %s: %v", operation, diags)
				}
				if readCount != 1 {
					t.Fatalf("DescribeAssetDetailByUuid request count = %d, want 1 after successful write", readCount)
				}
				if newState == nil || newState.ID != assetID {
					t.Fatalf("successful %s state ID = %v, want %s", operation, newState, assetID)
				}
			})
		}
	}
}

func TestUnitThreatDetectionAssetBindMissingResultCode(t *testing.T) {
	const assetID = "asset-missing-result-code"
	tests := []struct {
		name              string
		response          map[string]interface{}
		remoteAuthVersion int
		wantConverged     bool
	}{
		{
			name:              "missing_result_code",
			response:          map[string]interface{}{"RequestId": "test-missing-result-code"},
			remoteAuthVersion: 7,
			wantConverged:     true,
		},
		{
			name:              "bind_count_only",
			response:          map[string]interface{}{"RequestId": "test-bind-count-only", "BindCount": 1},
			remoteAuthVersion: 7,
			wantConverged:     true,
		},
		{
			name:              "missing_result_code_partial_effect",
			response:          map[string]interface{}{"RequestId": "test-missing-partial"},
			remoteAuthVersion: 5,
		},
		{
			name:              "bind_count_only_partial_effect",
			response:          map[string]interface{}{"RequestId": "test-bind-count-partial", "BindCount": 1},
			remoteAuthVersion: 5,
		},
		{
			name:              "zero_result_code_partial_effect",
			response:          map[string]interface{}{"RequestId": "test-zero-partial", "ResultCode": 0, "BindCount": 1},
			remoteAuthVersion: 5,
		},
	}

	for _, operation := range []string{"create", "update"} {
		for _, tt := range tests {
			t.Run(operation+"/"+tt.name, func(t *testing.T) {
				updateCount := 0
				readCount := 0
				var readUUIDs []string
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if err := r.ParseForm(); err != nil {
						t.Errorf("parse form: %s", err)
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					switch r.Form.Get("Action") {
					case "UpdatePostPaidBindRel":
						updateCount++
						_ = json.NewEncoder(w).Encode(tt.response)
					case "DescribeAssetDetailByUuid":
						readCount++
						readUUIDs = append(readUUIDs, r.Form.Get("Uuid"))
						_ = json.NewEncoder(w).Encode(map[string]interface{}{
							"AssetDetail": map[string]interface{}{"Uuid": assetID, "AuthVersion": tt.remoteAuthVersion},
						})
					default:
						t.Errorf("unexpected Action %q", r.Form.Get("Action"))
						w.WriteHeader(http.StatusBadRequest)
					}
				}))
				defer server.Close()
				endpoint := strings.TrimPrefix(server.URL, "http://")
				t.Setenv("NO_PROXY", endpoint)
				apiClient := newAssetBindWireClient(t, endpoint)
				r := assetBindTestResource()
				if r == nil {
					t.Fatal("alicloud_threat_detection_asset_bind is not registered")
				}

				config := map[string]interface{}{"uuid": assetID, "auth_version": 7, "update_if_necessary": true}
				state := &terraform.InstanceState{}
				if operation == "update" {
					state = &terraform.InstanceState{ID: assetID, Attributes: map[string]string{
						"id": assetID, "uuid": assetID, "auth_version": "7", "update_if_necessary": "false",
					}}
				}
				diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
				if err != nil {
					t.Fatalf("diff %s: %s", operation, err)
				}
				if diff == nil || diff.Empty() {
					t.Fatalf("%s configuration must produce a diff", operation)
				}
				diff.RawConfig = assetBindRawConfigValue(config)
				newState, diags := r.Apply(context.Background(), state, diff, apiClient)
				if updateCount != 1 {
					t.Fatalf("UpdatePostPaidBindRel request count = %d, want 1 without replay", updateCount)
				}
				if readCount != 1 {
					t.Fatalf("DescribeAssetDetailByUuid request count = %d, want 1 after accepted write", readCount)
				}
				if len(readUUIDs) != 1 || readUUIDs[0] != assetID {
					t.Fatalf("DescribeAssetDetailByUuid UUIDs = %v, want [%s]", readUUIDs, assetID)
				}
				if tt.wantConverged && diags.HasError() {
					t.Fatalf("apply %s: %v", operation, diags)
				}
				if !tt.wantConverged && diags.HasError() {
					return
				}
				if newState == nil || newState.ID != assetID {
					t.Fatalf("%s state ID = %v, want %s", operation, newState, assetID)
				}
				if got := newState.Attributes["auth_version"]; got != fmt.Sprint(tt.remoteAuthVersion) {
					t.Fatalf("%s state auth_version = %q, want remote value %d", operation, got, tt.remoteAuthVersion)
				}

				nextDiff, err := r.Diff(context.Background(), newState, terraform.NewResourceConfigRaw(config), nil)
				if err != nil {
					t.Fatalf("diff after %s: %s", operation, err)
				}
				if tt.wantConverged {
					if nextDiff != nil && !nextDiff.Empty() {
						t.Fatalf("matching remote version must converge, diff = %#v", nextDiff)
					}
					return
				}
				if nextDiff == nil || nextDiff.Empty() {
					t.Fatal("partial effect must not be reported as converged success")
				}
				change := nextDiff.Attributes["auth_version"]
				if change == nil || change.Old != fmt.Sprint(tt.remoteAuthVersion) || change.New != "7" {
					t.Fatalf("partial effect must expose remote %d -> configured 7, diff = %#v", tt.remoteAuthVersion, nextDiff)
				}
			})
		}
	}
}

func TestUnitThreatDetectionAssetBindCreateRequest(t *testing.T) {
	const assetID = "asset-create-request"
	tests := []struct {
		name        string
		setFlag     bool
		flagValue   bool
		wantPresent bool
		wantFlag    string
	}{
		{name: "omitted"},
		{name: "explicit_false", setFlag: true, flagValue: false, wantPresent: true, wantFlag: "false"},
		{name: "explicit_true", setFlag: true, flagValue: true, wantPresent: true, wantFlag: "true"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			updateCount := 0
			readCount := 0
			var request url.Values
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse form: %s", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "UpdatePostPaidBindRel":
					updateCount++
					request = r.Form
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-create-request", "ResultCode": 0})
				case "DescribeAssetDetailByUuid":
					readCount++
					_ = json.NewEncoder(w).Encode(map[string]interface{}{
						"AssetDetail": map[string]interface{}{"Uuid": assetID, "AuthVersion": 5},
					})
				default:
					t.Errorf("unexpected Action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()
			endpoint := strings.TrimPrefix(server.URL, "http://")
			t.Setenv("NO_PROXY", endpoint)
			apiClient := newAssetBindWireClient(t, endpoint)
			r := assetBindTestResource()
			if r == nil {
				t.Fatal("alicloud_threat_detection_asset_bind is not registered")
			}

			config := map[string]interface{}{"uuid": assetID, "auth_version": 5}
			if tt.setFlag {
				config["update_if_necessary"] = tt.flagValue
			}
			state := &terraform.InstanceState{}
			diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
			if err != nil {
				t.Fatalf("diff create: %s", err)
			}
			if diff == nil || diff.Empty() {
				t.Fatal("create configuration must produce a diff")
			}
			diff.RawConfig = assetBindRawConfigValue(config)
			newState, diags := r.Apply(context.Background(), state, diff, apiClient)
			if diags.HasError() {
				t.Fatalf("apply create: %v", diags)
			}
			if updateCount != 1 || readCount != 1 {
				t.Fatalf("request counts update=%d read=%d, want 1 each", updateCount, readCount)
			}
			if request == nil || request.Has("UpdateIfNecessary") != tt.wantPresent {
				t.Fatalf("UpdateIfNecessary presence does not match configuration; request = %#v", request)
			}
			if tt.wantPresent && request.Get("UpdateIfNecessary") != tt.wantFlag {
				t.Fatalf("UpdateIfNecessary = %q, want %q; request = %#v", request.Get("UpdateIfNecessary"), tt.wantFlag, request)
			}
			if request.Get("BindAction.1.Version") != "5" || request.Get("BindAction.1.UuidList.1") != assetID {
				t.Fatalf("Create BindAction does not match configuration; request = %#v", request)
			}
			if newState == nil || newState.ID != assetID {
				t.Fatalf("create state ID = %v, want %s", newState, assetID)
			}
		})
	}
}
