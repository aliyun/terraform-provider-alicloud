package polardb

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

// TestUnitAlicloudPolarDBGlobalDatabaseNetwork was moved from the external test
// package (resource_global_database_network_test.go, package polardb_test) into
// the package-internal test so it can reach the unexported CRUD funcs
// (resourceGlobalDatabaseNetworkCreate/Read/Update/Delete in
// resource_global_database_network.go) and the re-homed newInstanceDiff helper
// directly, mirroring the service/ecs disk_unit_test.go split. The root
// acctest.Provider.ResourcesMap is replaced by unitTestProviderResources()
// (acc_common_internal_test.go) to avoid the
// acctest -> alicloud -> provider/registry -> service/polardb import cycle;
// the production aliases String / GetNotFoundMessage / mapMerge (common.go) are
// referenced unqualified from the same package. Behavior is unchanged.
func TestUnitAlicloudPolarDBGlobalDatabaseNetwork(t *testing.T) {
	p := unitTestProviderResources()
	dInit, _ := schema.InternalMap(p["alicloud_polardb_global_database_network"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_polardb_global_database_network"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"db_cluster_id": "CreatePolarDBGDNValue",
		"description":   "CreatePolarDBGDNValue",
	}
	for key, value := range attributes {
		err := dInit.Set(key, value)
		assert.Nil(t, err)
		err = dExisted.Set(key, value)
		assert.Nil(t, err)
		if err != nil {
			log.Printf("[ERROR] the field %s setting error", key)
		}
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}

	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		// DescribeGlobalDatabaseNetwork
		"GDNStatus":      "active",
		"GDNDescription": "CreatePolarDBGDNValue",
		"DBClusters": []interface{}{
			map[string]interface{}{
				"DBClusterId": "CreatePolarDBGDNValue",
			},
		},
	}
	CreateMockResponse := map[string]interface{}{}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       helper.String(errorCode),
			Data:       helper.String(errorCode),
			Message:    helper.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	notFoundResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_polardb_global_database_network", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}
	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewPolarDBClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceGlobalDatabaseNetworkCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateGlobalDatabaseNetwork" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						successResponseMock(ReadMockResponseDiff)
						return CreateMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceGlobalDatabaseNetworkCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_polardb_global_database_network"].Schema).Data(dInit.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Update
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewPolarDBClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceGlobalDatabaseNetworkUpdate(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff := map[string]interface{}{
		"description": "PutPolarDBGDNValue",
	}
	diff, err := newInstanceDiff("alicloud_polardb_global_database_network", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_polardb_global_database_network"].Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// DescribeGlobalDatabaseNetwork Response
		"GDNDescription": "PutPolarDBGDNValue",
		"DBClusters": []interface{}{
			map[string]interface{}{
				"DBClusterId": "CreatePolarDBGDNValue",
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "ModifyGlobalDatabaseNetwork" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						return successResponseMock(ReadMockResponseDiff)
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceGlobalDatabaseNetworkUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_polardb_global_database_network"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Read
	diff, err = newInstanceDiff("alicloud_polardb_global_database_network", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_polardb_global_database_network"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DescribeGlobalDatabaseNetwork" {
				switch errorCode {
				case "{}":
					return notFoundResponseMock(errorCode)
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceGlobalDatabaseNetworkRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewPolarDBClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceGlobalDatabaseNetworkDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff = map[string]interface{}{}
	diff, err = newInstanceDiff("alicloud_polardb_global_database_network", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_polardb_global_database_network"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteGlobalDatabaseNetwork" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						ReadMockResponse = map[string]interface{}{}
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			if *action == "DescribeGlobalDatabaseNetwork" {
				return notFoundResponseMock("{}")
			}
			return ReadMockResponse, nil
		})
		err := resourceGlobalDatabaseNetworkDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "nil":
			assert.Nil(t, err)
		}
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkImportDisableGlobalDomain(t *testing.T) {
	enabled := true
	modifyCalls := 0
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeGlobalDatabaseNetwork":
			response := map[string]interface{}{
				"RequestId":      "test-request-id",
				"DBClusterId":    "pc-unit",
				"GDNDescription": "unit",
				"GDNStatus":      "active",
				"Labels":         map[string]interface{}{"GDNVersion": "1.0"},
			}
			if enabled {
				response["GlobalDomainName"] = "gdn-unit.example"
			}
			if err := json.NewEncoder(w).Encode(response); err != nil {
				t.Errorf("write Describe response: %v", err)
			}
		case "ModifyGlobalDatabaseNetwork":
			modifyCalls++
			values, present := r.Form["EnableGlobalDomainName"]
			if !present || len(values) != 1 || values[0] != "false" {
				t.Errorf("Modify EnableGlobalDomainName = %v (present=%t), want explicit false", values, present)
			}
			enabled = false
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id"}); err != nil {
				t.Errorf("write Modify response: %v", err)
			}
		default:
			t.Errorf("unexpected action: %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction"})
		}
	}))

	resource := ResourceGlobalDatabaseNetwork()
	imported := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{"db_cluster_id": "pc-unit"})
	imported.SetId("gdn-unit")
	if err := resourceGlobalDatabaseNetworkRead(imported, client); err != nil {
		t.Fatalf("read imported GDN: %v", err)
	}
	if got := imported.Get("enable_global_domain_name"); got != true {
		t.Fatalf("imported enable_global_domain_name = %v, want true from GlobalDomainName", got)
	}

	state := imported.State()
	config := map[string]interface{}{
		"db_cluster_id":             "pc-unit",
		"description":               "unit",
		"gdn_version":               "1.0",
		"enable_global_domain_name": false,
	}
	diff, err := resource.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(config), nil)
	if err != nil {
		t.Fatalf("plan imported true to explicit false: %v", err)
	}
	if diff == nil || diff.Attributes["enable_global_domain_name"] == nil {
		t.Fatal("imported true to explicit false produced no update diff")
	}
	change := diff.Attributes["enable_global_domain_name"]
	if change.Old != "true" || change.New != "false" {
		t.Fatalf("enable_global_domain_name diff = %#v, want true -> false", change)
	}

	applied, diagnostics := resource.Apply(context.Background(), state, diff, client)
	if diagnostics.HasError() {
		t.Fatalf("apply imported true to explicit false: %v", diagnostics)
	}
	if modifyCalls != 1 {
		t.Fatalf("ModifyGlobalDatabaseNetwork calls = %d, want 1", modifyCalls)
	}
	if got := applied.Attributes["enable_global_domain_name"]; got != "false" {
		t.Fatalf("applied enable_global_domain_name = %q, want false", got)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkImportKeepsGlobalDomainWhenUnspecified(t *testing.T) {
	modifyCalls := 0
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		if r.Form.Get("Action") == "ModifyGlobalDatabaseNetwork" {
			modifyCalls++
		}
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"GDNId":            "gdn-unit",
			"DBClusterId":      "pc-unit",
			"GDNDescription":   "unit",
			"GDNStatus":        "active",
			"GlobalDomainName": "gdn-unit.example",
			"Labels":           map[string]interface{}{"GDNVersion": "1.0"},
			"RequestId":        "test-request-id",
		}); err != nil {
			t.Errorf("write Describe response: %v", err)
		}
	}))
	resource := ResourceGlobalDatabaseNetwork()
	imported := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{"db_cluster_id": "pc-unit"})
	imported.SetId("gdn-unit")
	if err := resourceGlobalDatabaseNetworkRead(imported, client); err != nil {
		t.Fatalf("read imported GDN: %v", err)
	}
	if got := imported.Get("enable_global_domain_name"); got != true {
		t.Fatalf("imported enable_global_domain_name = %v, want true", got)
	}
	diff, err := resource.Diff(context.Background(), imported.State(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id": "pc-unit",
		"description":   "unit",
		"gdn_version":   "1.0",
	}), nil)
	if err != nil {
		t.Fatalf("plan imported GDN with global domain omitted: %v", err)
	}
	if diff != nil {
		if change := diff.Attributes["enable_global_domain_name"]; change != nil {
			t.Fatalf("omitted global domain produced an update: %#v", change)
		}
	}
	if modifyCalls != 0 {
		t.Fatalf("omitted global domain caused %d Modify calls, want 0", modifyCalls)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkMissingVersionDoesNotReplace(t *testing.T) {
	includeVersion := true
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		response := map[string]interface{}{
			"GDNId":          "gdn-unit",
			"DBClusterId":    "pc-unit",
			"GDNDescription": "unit",
			"GDNStatus":      "active",
			"RequestId":      "test-request-id",
		}
		if includeVersion {
			response["Labels"] = map[string]interface{}{"GDNVersion": "1.0"}
		}
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("write Describe response: %v", err)
		}
	}))
	resource := ResourceGlobalDatabaseNetwork()
	config := map[string]interface{}{
		"db_cluster_id":             "pc-unit",
		"description":               "unit",
		"gdn_version":               "1.0",
		"enable_global_domain_name": false,
	}
	data := schema.TestResourceDataRaw(t, resource.Schema, config)
	data.SetId("gdn-unit")
	if err := resourceGlobalDatabaseNetworkRead(data, client); err != nil {
		t.Fatalf("read versioned GDN: %v", err)
	}
	includeVersion = false
	if err := resourceGlobalDatabaseNetworkRead(data, client); err != nil {
		t.Fatalf("read GDN with missing Labels: %v", err)
	}
	if got := data.Get("gdn_version"); got != "1.0" {
		t.Fatalf("gdn_version after missing Labels = %q, want preserved 1.0", got)
	}
	diff, err := resource.Diff(context.Background(), data.State(), sdkterraform.NewResourceConfigRaw(config), nil)
	if err != nil {
		t.Fatalf("plan GDN after missing Labels: %v", err)
	}
	if diff != nil {
		if change := diff.Attributes["gdn_version"]; change != nil && change.RequiresNew {
			t.Fatalf("missing Labels unexpectedly forced replacement: %#v", change)
		}
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkImportMissingVersionPlanSafety(t *testing.T) {
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"GDNId":          "gdn-unit",
			"DBClusterId":    "pc-unit",
			"GDNDescription": "unit",
			"GDNStatus":      "active",
			"RequestId":      "test-request-id",
		}); err != nil {
			t.Errorf("write Describe response: %v", err)
		}
	}))
	for _, testCase := range []struct {
		name      string
		version   cty.Value
		wantError bool
	}{
		{name: "omitted", version: cty.NullVal(cty.String)},
		{name: "known explicit", version: cty.StringVal("1.0"), wantError: true},
		{name: "unknown explicit", version: cty.UnknownVal(cty.String), wantError: true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			resource := ResourceGlobalDatabaseNetwork()
			imported := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{"db_cluster_id": "pc-unit"})
			imported.SetId("gdn-unit")
			if err := resourceGlobalDatabaseNetworkRead(imported, client); err != nil {
				t.Fatalf("read imported GDN without Labels: %v", err)
			}
			rawConfig, config := polarDBGDNResourceConfig(t, resource, map[string]cty.Value{
				"description":               cty.StringVal("unit"),
				"gdn_version":               testCase.version,
				"enable_global_domain_name": cty.False,
			})
			state := imported.State()
			state.RawConfig = rawConfig
			diff, err := resource.Diff(context.Background(), state, config, nil)
			if testCase.wantError {
				if err == nil || !strings.Contains(err.Error(), "cannot determine the current gdn_version") {
					t.Fatalf("expected an explicit-version safety error instead of replacement, got diff=%#v err=%v", diff, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("plan imported GDN with version omitted: %v", err)
			}
			if diff != nil {
				if change := diff.Attributes["gdn_version"]; change != nil && change.RequiresNew {
					t.Fatalf("omitted version unexpectedly forced replacement: %#v", change)
				}
			}
		})
	}
}

func polarDBGDNResourceConfig(t *testing.T, resource *schema.Resource, values map[string]cty.Value) (cty.Value, *sdkterraform.ResourceConfig) {
	t.Helper()
	block := resource.CoreConfigSchema()
	attributes := map[string]cty.Value{}
	for name, attributeType := range block.ImpliedType().AttributeTypes() {
		attributes[name] = cty.NullVal(attributeType)
	}
	attributes["db_cluster_id"] = cty.StringVal("pc-unit")
	for name, value := range values {
		attributes[name] = value
	}
	rawConfig := cty.ObjectVal(attributes)
	return rawConfig, sdkterraform.NewResourceConfigShimmed(rawConfig, block)
}

func TestUnitPolarDBGlobalDatabaseNetworkResourceGroupNotExposed(t *testing.T) {
	if _, ok := ResourceGlobalDatabaseNetwork().Schema["resource_group_id"]; ok {
		t.Fatal("resource schema still exposes resource_group_id")
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkCreateOmitsResourceGroupAndSendsDisabledGlobalDomain(t *testing.T) {
	createCalls := 0
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		var response map[string]interface{}
		switch r.Form.Get("Action") {
		case "CreateGlobalDatabaseNetwork":
			createCalls++
			if _, present := r.Form["ResourceGroupId"]; present {
				t.Errorf("Create unexpectedly sent ResourceGroupId: %v", r.Form["ResourceGroupId"])
			}
			if values, present := r.Form["GDNVersion"]; !present || len(values) != 1 || values[0] != "1.0" {
				t.Errorf("Create GDNVersion = %v (present=%t), want configured 1.0", values, present)
			}
			if values, present := r.Form["EnableGlobalDomainName"]; !present || len(values) != 1 || values[0] != "false" {
				t.Errorf("Create EnableGlobalDomainName = %v (present=%t), want explicit false", values, present)
			}
			w.WriteHeader(http.StatusBadRequest)
			response = map[string]interface{}{"Code": "InvalidParameter", "Message": "stop after request capture", "RequestId": "test-request-id"}
		default:
			t.Errorf("unexpected action: %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			response = map[string]interface{}{"Code": "UnexpectedAction"}
		}
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	resource := ResourceGlobalDatabaseNetwork()
	rawConfig, config := polarDBGDNResourceConfig(t, resource, map[string]cty.Value{
		"description":               cty.StringVal("unit"),
		"gdn_version":               cty.StringVal("1.0"),
		"enable_global_domain_name": cty.False,
	})
	createDiff, err := resource.Diff(context.Background(), nil, config, nil)
	if err != nil {
		t.Fatalf("build Create diff: %v", err)
	}
	createDiff.RawConfig = rawConfig
	_, diagnostics := resource.Apply(context.Background(), nil, createDiff, client)
	if !diagnostics.HasError() || !strings.Contains(diagnostics[0].Summary, "InvalidParameter") {
		t.Fatalf("expected the controlled Create response after request capture, got %v", diagnostics)
	}
	if createCalls != 1 {
		t.Fatalf("CreateGlobalDatabaseNetwork calls = %d, want 1", createCalls)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkCreateOmitsOptionalFields(t *testing.T) {
	createCalls := 0
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		if r.Form.Get("Action") != "CreateGlobalDatabaseNetwork" {
			t.Errorf("unexpected action: %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction"})
			return
		}
		createCalls++
		for _, key := range []string{"GDNVersion", "EnableGlobalDomainName"} {
			if values, present := r.Form[key]; present {
				t.Errorf("Create unexpectedly sent %s for omitted configuration: %v", key, values)
			}
		}
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"Code": "InvalidParameter", "Message": "stop after request capture", "RequestId": "test-request-id",
		}); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	resource := ResourceGlobalDatabaseNetwork()
	rawConfig, config := polarDBGDNResourceConfig(t, resource, map[string]cty.Value{
		"description": cty.StringVal("unit"),
	})
	createDiff, err := resource.Diff(context.Background(), nil, config, nil)
	if err != nil {
		t.Fatalf("build Create diff with optional fields omitted: %v", err)
	}
	createDiff.RawConfig = rawConfig
	_, diagnostics := resource.Apply(context.Background(), nil, createDiff, client)
	if !diagnostics.HasError() || !strings.Contains(diagnostics[0].Summary, "InvalidParameter") {
		t.Fatalf("expected the controlled Create response after request capture, got %v", diagnostics)
	}
	if createCalls != 1 {
		t.Fatalf("CreateGlobalDatabaseNetwork calls = %d, want 1", createCalls)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkGlobalDomainOnlyUpdateDoesNotRewriteDescription(t *testing.T) {
	var modifyRequest map[string][]string
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		var response map[string]interface{}
		switch r.Form.Get("Action") {
		case "DescribeGlobalDatabaseNetwork":
			response = map[string]interface{}{
				"GDNId":            "gdn-unit",
				"DBClusterId":      "pc-unit",
				"GDNDescription":   "remote-description",
				"GDNStatus":        "active",
				"GlobalDomainName": "gdn-unit.example",
				"Labels":           map[string]interface{}{"GDNVersion": "1.0"},
				"RequestId":        "test-request-id",
			}
		case "ModifyGlobalDatabaseNetwork":
			modifyRequest = r.Form
			response = map[string]interface{}{"RequestId": "test-request-id"}
		default:
			t.Errorf("unexpected action: %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			response = map[string]interface{}{"Code": "UnexpectedAction"}
		}
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	resource := ResourceGlobalDatabaseNetwork()
	data := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
		"db_cluster_id":             "pc-unit",
		"description":               "stale-description",
		"gdn_version":               "1.0",
		"enable_global_domain_name": false,
		"status":                    "active",
	})
	data.SetId("gdn-unit")
	diff, err := resource.Diff(context.Background(), data.State(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":             "pc-unit",
		"gdn_version":               "1.0",
		"enable_global_domain_name": true,
	}), nil)
	if err != nil {
		t.Fatalf("diff failed: %v", err)
	}
	state, diagnostics := resource.Apply(context.Background(), data.State(), diff, client)
	if diagnostics.HasError() {
		t.Fatalf("apply failed: %#v", diagnostics)
	}
	if modifyRequest == nil {
		t.Fatal("expected one ModifyGlobalDatabaseNetwork request")
	}
	if _, present := modifyRequest["GDNDescription"]; present {
		t.Fatalf("expected unrelated description not to be rewritten, got %#v", modifyRequest)
	}
	if got := modifyRequest["EnableGlobalDomainName"]; len(got) != 1 || got[0] != "true" {
		t.Fatalf("expected EnableGlobalDomainName=true, got %v", got)
	}
	if got := state.Attributes["description"]; got != "remote-description" {
		t.Fatalf("expected refreshed remote description, got %q", got)
	}
}
