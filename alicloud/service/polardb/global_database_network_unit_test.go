package polardb

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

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

func TestUnitPolarDBGlobalDatabaseNetworkRemoveStandbyCluster(t *testing.T) {
	var removeForm map[string][]string
	removeInvoked := false
	describeAfterRemove := 0
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		var response map[string]interface{}
		switch r.Form.Get("Action") {
		case "DescribeGlobalDatabaseNetwork":
			response = map[string]interface{}{
				"GDNId":          "gdn-unit",
				"DBClusterId":    "pc-unit",
				"GDNDescription": "unit",
				"GDNStatus":      "active",
				"Labels":         map[string]interface{}{"GDNVersion": "1.0"},
				"RequestId":      "test-request-id",
			}
			clusters := []interface{}{map[string]interface{}{"DBClusterId": "pc-unit"}}
			if !removeInvoked {
				clusters = append(clusters, map[string]interface{}{"DBClusterId": "pc-standby"})
			} else if describeAfterRemove == 0 {
				response["GDNStatus"] = "removing_member"
				clusters = append(clusters, map[string]interface{}{"DBClusterId": "pc-standby"})
				describeAfterRemove++
			}
			response["DBClusters"] = clusters
		case "RemoveDBClusterFromGDN":
			if removeInvoked {
				t.Errorf("RemoveDBClusterFromGDN called more than once")
			}
			removeInvoked = true
			removeForm = r.Form
			response = map[string]interface{}{"RequestId": "test-request-id"}
		case "ModifyGlobalDatabaseNetwork":
			t.Errorf("unexpected ModifyGlobalDatabaseNetwork call")
			w.WriteHeader(http.StatusBadRequest)
			response = map[string]interface{}{"Code": "UnexpectedAction"}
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
		"description":               "unit",
		"gdn_version":               "1.0",
		"enable_global_domain_name": false,
		"status":                    "active",
	})
	data.SetId("gdn-unit")
	diff, err := resource.Diff(context.Background(), data.State(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":        "pc-unit",
		"description":          "unit",
		"gdn_version":          "1.0",
		"target_db_cluster_id": "pc-standby",
		"force":                true,
	}), nil)
	if err != nil {
		t.Fatalf("diff failed: %v", err)
	}
	state, diagnostics := resource.Apply(context.Background(), data.State(), diff, client)
	if diagnostics.HasError() {
		t.Fatalf("apply failed: %#v", diagnostics)
	}
	if removeForm == nil {
		t.Fatal("expected one RemoveDBClusterFromGDN request")
	}
	for key, want := range map[string]string{
		"GDNId":       "gdn-unit",
		"DBClusterId": "pc-standby",
		"Force":       "true",
	} {
		if got := removeForm[key]; len(got) != 1 || got[0] != want {
			t.Errorf("RemoveDBClusterFromGDN %s = %v, want %q", key, got, want)
		}
	}
	if _, present := removeForm["TargetDBClusterId"]; present {
		t.Errorf("RemoveDBClusterFromGDN must not send TargetDBClusterId, got %v", removeForm["TargetDBClusterId"])
	}
	if describeAfterRemove == 0 {
		t.Fatal("removal wait did not poll while GDNStatus was removing_member")
	}
	if got := state.Attributes["target_db_cluster_id"]; got != "pc-standby" {
		t.Fatalf("target_db_cluster_id = %q, want pc-standby", got)
	}
	if got := state.Attributes["force"]; got != "true" {
		t.Fatalf("force = %q, want true", got)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkRemoveStandbyClusterSendsFalseForceWhenUnset(t *testing.T) {
	var removeForm map[string][]string
	removeInvoked := false
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		var response map[string]interface{}
		switch r.Form.Get("Action") {
		case "DescribeGlobalDatabaseNetwork":
			response = map[string]interface{}{
				"GDNId":          "gdn-unit",
				"DBClusterId":    "pc-unit",
				"GDNDescription": "unit",
				"GDNStatus":      "active",
				"Labels":         map[string]interface{}{"GDNVersion": "1.0"},
				"RequestId":      "test-request-id",
			}
			clusters := []interface{}{map[string]interface{}{"DBClusterId": "pc-unit"}}
			if !removeInvoked {
				clusters = append(clusters, map[string]interface{}{"DBClusterId": "pc-standby"})
			}
			response["DBClusters"] = clusters
		case "RemoveDBClusterFromGDN":
			removeInvoked = true
			removeForm = r.Form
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
		"description":               "unit",
		"gdn_version":               "1.0",
		"enable_global_domain_name": false,
		"status":                    "active",
	})
	data.SetId("gdn-unit")
	diff, err := resource.Diff(context.Background(), data.State(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":        "pc-unit",
		"description":          "unit",
		"gdn_version":          "1.0",
		"target_db_cluster_id": "pc-standby",
	}), nil)
	if err != nil {
		t.Fatalf("diff failed: %v", err)
	}
	_, diagnostics := resource.Apply(context.Background(), data.State(), diff, client)
	if diagnostics.HasError() {
		t.Fatalf("apply failed: %#v", diagnostics)
	}
	if removeForm == nil {
		t.Fatal("expected one RemoveDBClusterFromGDN request")
	}
	if got := removeForm["Force"]; len(got) != 1 || got[0] != "false" {
		t.Errorf("RemoveDBClusterFromGDN Force = %v, want false", got)
	}
	if got := removeForm["DBClusterId"]; len(got) != 1 || got[0] != "pc-standby" {
		t.Errorf("RemoveDBClusterFromGDN DBClusterId = %v, want pc-standby", got)
	}
	if _, present := removeForm["TargetDBClusterId"]; present {
		t.Errorf("RemoveDBClusterFromGDN must not send TargetDBClusterId, got %v", removeForm["TargetDBClusterId"])
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkClearedTargetDoesNotCallRemove(t *testing.T) {
	removeCalls := 0
	modifyCalls := 0
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		var response map[string]interface{}
		switch r.Form.Get("Action") {
		case "DescribeGlobalDatabaseNetwork":
			response = map[string]interface{}{
				"GDNId":          "gdn-unit",
				"DBClusterId":    "pc-unit",
				"GDNDescription": "unit",
				"GDNStatus":      "active",
				"Labels":         map[string]interface{}{"GDNVersion": "1.0"},
				"DBClusters":     []interface{}{map[string]interface{}{"DBClusterId": "pc-unit"}},
				"RequestId":      "test-request-id",
			}
		case "RemoveDBClusterFromGDN":
			removeCalls++
			response = map[string]interface{}{"RequestId": "test-request-id"}
		case "ModifyGlobalDatabaseNetwork":
			modifyCalls++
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
		"description":               "unit",
		"gdn_version":               "1.0",
		"enable_global_domain_name": false,
		"target_db_cluster_id":      "pc-standby",
		"force":                     true,
		"status":                    "active",
	})
	data.SetId("gdn-unit")
	diff, err := resource.Diff(context.Background(), data.State(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id": "pc-unit",
		"description":   "unit",
		"gdn_version":   "1.0",
	}), nil)
	if err != nil {
		t.Fatalf("diff failed: %v", err)
	}
	state, diagnostics := resource.Apply(context.Background(), data.State(), diff, client)
	if diagnostics.HasError() {
		t.Fatalf("apply failed: %#v", diagnostics)
	}
	if removeCalls != 0 {
		t.Fatalf("RemoveDBClusterFromGDN calls = %d, want 0 when target_db_cluster_id is cleared", removeCalls)
	}
	if modifyCalls != 0 {
		t.Fatalf("ModifyGlobalDatabaseNetwork calls = %d, want 0", modifyCalls)
	}
	if got := state.Attributes["target_db_cluster_id"]; got != "" {
		t.Fatalf("target_db_cluster_id = %q, want empty after clearing", got)
	}
	if got := state.Attributes["force"]; got != "" && got != "false" {
		t.Fatalf("force = %q, want false or unset after clearing", got)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkForceChangeOnlyDoesNotCallRemove(t *testing.T) {
	removeCalls := 0
	modifyCalls := 0
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		var response map[string]interface{}
		switch r.Form.Get("Action") {
		case "DescribeGlobalDatabaseNetwork":
			response = map[string]interface{}{
				"GDNId":          "gdn-unit",
				"DBClusterId":    "pc-unit",
				"GDNDescription": "unit",
				"GDNStatus":      "active",
				"Labels":         map[string]interface{}{"GDNVersion": "1.0"},
				"DBClusters":     []interface{}{map[string]interface{}{"DBClusterId": "pc-unit"}},
				"RequestId":      "test-request-id",
			}
		case "RemoveDBClusterFromGDN":
			removeCalls++
			response = map[string]interface{}{"RequestId": "test-request-id"}
		case "ModifyGlobalDatabaseNetwork":
			modifyCalls++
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
		"description":               "unit",
		"gdn_version":               "1.0",
		"enable_global_domain_name": false,
		"target_db_cluster_id":      "pc-standby",
		"force":                     false,
		"status":                    "active",
	})
	data.SetId("gdn-unit")
	diff, err := resource.Diff(context.Background(), data.State(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":        "pc-unit",
		"description":          "unit",
		"gdn_version":          "1.0",
		"target_db_cluster_id": "pc-standby",
		"force":                true,
	}), nil)
	if err != nil {
		t.Fatalf("diff failed: %v", err)
	}
	state, diagnostics := resource.Apply(context.Background(), data.State(), diff, client)
	if diagnostics.HasError() {
		t.Fatalf("apply failed: %#v", diagnostics)
	}
	if removeCalls != 0 {
		t.Fatalf("RemoveDBClusterFromGDN calls = %d, want 0 when only force changes", removeCalls)
	}
	if modifyCalls != 0 {
		t.Fatalf("ModifyGlobalDatabaseNetwork calls = %d, want 0", modifyCalls)
	}
	if got := state.Attributes["force"]; got != "true" {
		t.Fatalf("force = %q, want true", got)
	}
	if got := state.Attributes["target_db_cluster_id"]; got != "pc-standby" {
		t.Fatalf("target_db_cluster_id = %q, want pc-standby", got)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkCreateRejectsTargetCluster(t *testing.T) {
	resource := ResourceGlobalDatabaseNetwork()
	_, config := polarDBGDNResourceConfig(t, resource, map[string]cty.Value{
		"target_db_cluster_id": cty.StringVal("pc-standby"),
	})
	_, err := resource.Diff(context.Background(), nil, config, nil)
	if err == nil || !strings.Contains(err.Error(), "target_db_cluster_id") {
		t.Fatalf("expected create-time target_db_cluster_id rejection, got %v", err)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkCreateRejectsUnknownTargetCluster(t *testing.T) {
	resource := ResourceGlobalDatabaseNetwork()
	rawConfig, config := polarDBGDNResourceConfig(t, resource, map[string]cty.Value{
		"target_db_cluster_id": cty.UnknownVal(cty.String),
	})
	state := &sdkterraform.InstanceState{RawConfig: rawConfig}
	_, err := resource.Diff(context.Background(), state, config, nil)
	if err == nil || !strings.Contains(err.Error(), "target_db_cluster_id") {
		t.Fatalf("expected create-time unknown target_db_cluster_id rejection, got %v", err)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkCreateAllowsEmptyTargetCluster(t *testing.T) {
	resource := ResourceGlobalDatabaseNetwork()
	rawConfig, config := polarDBGDNResourceConfig(t, resource, map[string]cty.Value{
		"target_db_cluster_id": cty.StringVal(""),
	})
	state := &sdkterraform.InstanceState{RawConfig: rawConfig}
	if _, err := resource.Diff(context.Background(), state, config, nil); err != nil {
		t.Fatalf("expected explicit empty target_db_cluster_id to be allowed at create, got %v", err)
	}
}

func polarDBGlobalDatabaseNetworkTestResponse(status string, clusterIds ...string) map[string]interface{} {
	clusters := make([]interface{}, 0, len(clusterIds))
	for _, id := range clusterIds {
		clusters = append(clusters, map[string]interface{}{"DBClusterId": id})
	}
	return map[string]interface{}{
		"GDNId":          "gdn-unit",
		"DBClusterId":    "pc-unit",
		"GDNDescription": "unit",
		"GDNStatus":      status,
		"Labels":         map[string]interface{}{"GDNVersion": "1.0"},
		"DBClusters":     clusters,
		"RequestId":      "test-request-id",
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkRemovalFailureRetriesOnNextApply(t *testing.T) {
	removeCalls := 0
	removed := false
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeGlobalDatabaseNetwork":
			clusters := []string{"pc-unit", "pc-standby"}
			if removed {
				clusters = []string{"pc-unit"}
			}
			_ = json.NewEncoder(w).Encode(polarDBGlobalDatabaseNetworkTestResponse("active", clusters...))
		case "RemoveDBClusterFromGDN":
			removeCalls++
			if removeCalls == 1 {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InvalidParameter", "Message": "terminal remove failure", "RequestId": "test-request-id"})
				return
			}
			removed = true
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id"})
		default:
			t.Errorf("unexpected action: %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction"})
		}
	}))
	resource := ResourceGlobalDatabaseNetwork()
	data := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
		"db_cluster_id":             "pc-unit",
		"description":               "unit",
		"gdn_version":               "1.0",
		"enable_global_domain_name": false,
		"status":                    "active",
	})
	data.SetId("gdn-unit")
	config := sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":        "pc-unit",
		"description":          "unit",
		"gdn_version":          "1.0",
		"target_db_cluster_id": "pc-standby",
	})
	diff, err := resource.Diff(context.Background(), data.State(), config, nil)
	if err != nil {
		t.Fatalf("initial diff failed: %v", err)
	}
	state, diagnostics := resource.Apply(context.Background(), data.State(), diff, client)
	if !diagnostics.HasError() {
		t.Fatal("expected terminal RemoveDBClusterFromGDN failure")
	}
	if removeCalls != 1 {
		t.Fatalf("RemoveDBClusterFromGDN calls = %d, want 1", removeCalls)
	}
	if got := state.Attributes["target_db_cluster_id"]; got != "pc-standby" {
		t.Fatalf("state target after failed apply = %q, want planned pc-standby", got)
	}
	refreshed, diagnostics := resource.RefreshWithoutUpgrade(context.Background(), state, client)
	if diagnostics.HasError() {
		t.Fatalf("refresh after failure failed: %v", diagnostics)
	}
	if got := refreshed.Attributes["target_db_cluster_id"]; got != "" {
		t.Fatalf("pending target after refresh = %q, want cleared for retry", got)
	}
	diff, err = resource.Diff(context.Background(), refreshed, config, nil)
	if err != nil {
		t.Fatalf("retry diff failed: %v", err)
	}
	if diff == nil || diff.Attributes["target_db_cluster_id"] == nil {
		t.Fatal("expected pending removal diff after failed apply")
	}
	if got := diff.Attributes["target_db_cluster_id"].New; got != "pc-standby" {
		t.Fatalf("retry diff target = %q, want pc-standby", got)
	}
	recovered, diagnostics := resource.Apply(context.Background(), refreshed, diff, client)
	if diagnostics.HasError() {
		t.Fatalf("retry apply failed: %v", diagnostics)
	}
	if removeCalls != 2 {
		t.Fatalf("RemoveDBClusterFromGDN calls = %d, want 2 after retry", removeCalls)
	}
	if got := recovered.Attributes["target_db_cluster_id"]; got != "pc-standby" {
		t.Fatalf("recovered target = %q, want pc-standby", got)
	}
	refreshed, diagnostics = resource.RefreshWithoutUpgrade(context.Background(), recovered, client)
	if diagnostics.HasError() {
		t.Fatalf("post-recovery refresh failed: %v", diagnostics)
	}
	if got := refreshed.Attributes["target_db_cluster_id"]; got != "pc-standby" {
		t.Fatalf("post-recovery target after refresh = %q, want pc-standby", got)
	}
	diff, err = resource.Diff(context.Background(), refreshed, config, nil)
	if err != nil {
		t.Fatalf("post-recovery diff failed: %v", err)
	}
	if diff != nil && diff.Attributes["target_db_cluster_id"] != nil {
		t.Fatalf("expected no pending removal diff after recovery, got %#v", diff.Attributes["target_db_cluster_id"])
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkRemovalWaitTimeoutRetriesThenCompletesWithoutDuplicateRemove(t *testing.T) {
	removeCalls := 0
	removeAccepted := false
	removalFinished := false
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeGlobalDatabaseNetwork":
			status := "active"
			clusters := []string{"pc-unit", "pc-standby"}
			if removeAccepted && !removalFinished {
				status = "removing_member"
			}
			if removalFinished {
				clusters = []string{"pc-unit"}
			}
			_ = json.NewEncoder(w).Encode(polarDBGlobalDatabaseNetworkTestResponse(status, clusters...))
		case "RemoveDBClusterFromGDN":
			removeCalls++
			removeAccepted = true
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id"})
		default:
			t.Errorf("unexpected action: %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction"})
		}
	}))
	resource := ResourceGlobalDatabaseNetwork()
	data := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
		"db_cluster_id":             "pc-unit",
		"description":               "unit",
		"gdn_version":               "1.0",
		"enable_global_domain_name": false,
		"status":                    "active",
	})
	data.SetId("gdn-unit")
	config := sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":        "pc-unit",
		"description":          "unit",
		"gdn_version":          "1.0",
		"target_db_cluster_id": "pc-standby",
		"timeouts":             []interface{}{map[string]interface{}{"update": "1500ms"}},
	})
	diff, err := resource.Diff(context.Background(), data.State(), config, nil)
	if err != nil {
		t.Fatalf("initial diff failed: %v", err)
	}
	state, diagnostics := resource.Apply(context.Background(), data.State(), diff, client)
	if !diagnostics.HasError() {
		t.Fatal("expected removal wait timeout")
	}
	if removeCalls != 1 {
		t.Fatalf("RemoveDBClusterFromGDN calls = %d, want 1", removeCalls)
	}
	if got := state.Attributes["target_db_cluster_id"]; got != "pc-standby" {
		t.Fatalf("state target after timeout = %q, want planned pc-standby", got)
	}
	refreshed, diagnostics := resource.RefreshWithoutUpgrade(context.Background(), state, client)
	if diagnostics.HasError() {
		t.Fatalf("refresh after wait timeout failed: %v", diagnostics)
	}
	if got := refreshed.Attributes["target_db_cluster_id"]; got != "" {
		t.Fatalf("pending target after refresh = %q, want cleared for retry", got)
	}
	diff, err = resource.Diff(context.Background(), refreshed, config, nil)
	if err != nil {
		t.Fatalf("retry diff failed: %v", err)
	}
	if diff == nil || diff.Attributes["target_db_cluster_id"] == nil {
		t.Fatal("expected pending removal diff after wait timeout")
	}
	removalFinished = true
	recovered, diagnostics := resource.Apply(context.Background(), refreshed, diff, client)
	if diagnostics.HasError() {
		t.Fatalf("resume apply failed: %v", diagnostics)
	}
	if removeCalls != 1 {
		t.Fatalf("RemoveDBClusterFromGDN calls = %d, want 1 (no duplicate write after member removed)", removeCalls)
	}
	if got := recovered.Attributes["target_db_cluster_id"]; got != "pc-standby" {
		t.Fatalf("recovered target = %q, want pc-standby", got)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkRemovalInProgressDoesNotRepeatRemove(t *testing.T) {
	removeCalls := 0
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeGlobalDatabaseNetwork":
			_ = json.NewEncoder(w).Encode(polarDBGlobalDatabaseNetworkTestResponse("removing_member", "pc-unit", "pc-standby"))
		case "RemoveDBClusterFromGDN":
			removeCalls++
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id"})
		default:
			t.Errorf("unexpected action: %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction"})
		}
	}))
	resource := ResourceGlobalDatabaseNetwork()
	data := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
		"db_cluster_id":             "pc-unit",
		"description":               "unit",
		"gdn_version":               "1.0",
		"enable_global_domain_name": false,
		"target_db_cluster_id":      "pc-standby",
		"status":                    "active",
	})
	data.SetId("gdn-unit")
	refreshed, diagnostics := resource.RefreshWithoutUpgrade(context.Background(), data.State(), client)
	if diagnostics.HasError() {
		t.Fatalf("refresh failed: %v", diagnostics)
	}
	if got := refreshed.Attributes["target_db_cluster_id"]; got != "" {
		t.Fatalf("pending target after refresh = %q, want cleared for retry", got)
	}
	diff, err := resource.Diff(context.Background(), refreshed, sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":        "pc-unit",
		"description":          "unit",
		"gdn_version":          "1.0",
		"target_db_cluster_id": "pc-standby",
		"timeouts":             []interface{}{map[string]interface{}{"update": "1500ms"}},
	}), nil)
	if err != nil {
		t.Fatalf("retry diff failed: %v", err)
	}
	if diff == nil || diff.Attributes["target_db_cluster_id"] == nil {
		t.Fatal("expected pending removal diff while member is still present")
	}
	_, diagnostics = resource.Apply(context.Background(), refreshed, diff, client)
	if !diagnostics.HasError() {
		t.Fatal("expected wait timeout while member is still removing")
	}
	if removeCalls != 0 {
		t.Fatalf("RemoveDBClusterFromGDN calls = %d, want 0 while GDN is already removing the member", removeCalls)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkRemovalAlreadyCompletedConvergesWithoutRemove(t *testing.T) {
	removeCalls := 0
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeGlobalDatabaseNetwork":
			_ = json.NewEncoder(w).Encode(polarDBGlobalDatabaseNetworkTestResponse("active", "pc-unit"))
		case "RemoveDBClusterFromGDN":
			removeCalls++
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id"})
		default:
			t.Errorf("unexpected action: %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction"})
		}
	}))
	resource := ResourceGlobalDatabaseNetwork()
	data := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
		"db_cluster_id":             "pc-unit",
		"description":               "unit",
		"gdn_version":               "1.0",
		"enable_global_domain_name": false,
		"target_db_cluster_id":      "pc-standby",
		"status":                    "active",
	})
	data.SetId("gdn-unit")
	refreshed, diagnostics := resource.RefreshWithoutUpgrade(context.Background(), data.State(), client)
	if diagnostics.HasError() {
		t.Fatalf("refresh failed: %v", diagnostics)
	}
	if got := refreshed.Attributes["target_db_cluster_id"]; got != "pc-standby" {
		t.Fatalf("target after refresh = %q, want pc-standby", got)
	}
	diff, err := resource.Diff(context.Background(), refreshed, sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":        "pc-unit",
		"description":          "unit",
		"gdn_version":          "1.0",
		"target_db_cluster_id": "pc-standby",
	}), nil)
	if err != nil {
		t.Fatalf("diff failed: %v", err)
	}
	if diff != nil && diff.Attributes["target_db_cluster_id"] != nil {
		t.Fatalf("expected no removal diff after member already removed, got %#v", diff.Attributes["target_db_cluster_id"])
	}
	if removeCalls != 0 {
		t.Fatalf("RemoveDBClusterFromGDN calls = %d, want 0 when member already removed", removeCalls)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkRemovalContinuesWaitAfterPriorTimeout(t *testing.T) {
	removeCalls := 0
	describeCalls := 0
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeGlobalDatabaseNetwork":
			describeCalls++
			if describeCalls <= 2 {
				_ = json.NewEncoder(w).Encode(polarDBGlobalDatabaseNetworkTestResponse("removing_member", "pc-unit", "pc-standby"))
				return
			}
			_ = json.NewEncoder(w).Encode(polarDBGlobalDatabaseNetworkTestResponse("active", "pc-unit"))
		case "RemoveDBClusterFromGDN":
			removeCalls++
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id"})
		default:
			t.Errorf("unexpected action: %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction"})
		}
	}))
	resource := ResourceGlobalDatabaseNetwork()
	data := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
		"db_cluster_id":             "pc-unit",
		"description":               "unit",
		"gdn_version":               "1.0",
		"enable_global_domain_name": false,
		"target_db_cluster_id":      "pc-standby",
		"status":                    "active",
	})
	data.SetId("gdn-unit")
	refreshed, diagnostics := resource.RefreshWithoutUpgrade(context.Background(), data.State(), client)
	if diagnostics.HasError() {
		t.Fatalf("refresh failed: %v", diagnostics)
	}
	if got := refreshed.Attributes["target_db_cluster_id"]; got != "" {
		t.Fatalf("pending target after refresh = %q, want cleared for retry", got)
	}
	diff, err := resource.Diff(context.Background(), refreshed, sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":        "pc-unit",
		"description":          "unit",
		"gdn_version":          "1.0",
		"target_db_cluster_id": "pc-standby",
	}), nil)
	if err != nil {
		t.Fatalf("retry diff failed: %v", err)
	}
	if diff == nil || diff.Attributes["target_db_cluster_id"] == nil {
		t.Fatal("expected pending removal diff while member is still present")
	}
	recovered, diagnostics := resource.Apply(context.Background(), refreshed, diff, client)
	if diagnostics.HasError() {
		t.Fatalf("resume apply failed: %v", diagnostics)
	}
	if removeCalls != 0 {
		t.Fatalf("RemoveDBClusterFromGDN calls = %d, want 0 while GDN was already removing the member", removeCalls)
	}
	if got := recovered.Attributes["target_db_cluster_id"]; got != "pc-standby" {
		t.Fatalf("recovered target = %q, want pc-standby", got)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkRemovalRejectsTargetSameAsPrimaryCluster(t *testing.T) {
	resource := ResourceGlobalDatabaseNetwork()
	data := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
		"db_cluster_id":             "pc-unit",
		"description":               "unit",
		"gdn_version":               "1.0",
		"enable_global_domain_name": false,
		"status":                    "active",
	})
	data.SetId("gdn-unit")
	_, err := resource.Diff(context.Background(), data.State(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":        "pc-unit",
		"description":          "unit",
		"gdn_version":          "1.0",
		"target_db_cluster_id": "pc-unit",
	}), nil)
	if err == nil || !strings.Contains(err.Error(), "target_db_cluster_id") || !strings.Contains(err.Error(), "db_cluster_id") {
		t.Fatalf("expected plan-time rejection of target_db_cluster_id equal to db_cluster_id, got %v", err)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkUpdateRejectsTargetSameAsPrimaryCluster(t *testing.T) {
	apiCalls := 0
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiCalls++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction", "RequestId": "test-request-id"})
	}))
	resource := ResourceGlobalDatabaseNetwork()
	data := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
		"db_cluster_id":        "pc-unit",
		"description":          "unit",
		"gdn_version":          "1.0",
		"target_db_cluster_id": "pc-unit",
	})
	data.SetId("gdn-unit")
	err := resourceGlobalDatabaseNetworkUpdate(data, client)
	if err == nil || !strings.Contains(err.Error(), "target_db_cluster_id") || !strings.Contains(err.Error(), "db_cluster_id") {
		t.Fatalf("expected update rejection of target_db_cluster_id equal to db_cluster_id, got %v", err)
	}
	if apiCalls != 0 {
		t.Fatalf("API calls = %d, want 0 when target_db_cluster_id equals db_cluster_id", apiCalls)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkRemovalWaitsForUnrelatedRemovalThenRemovesTarget(t *testing.T) {
	removeCalls := 0
	removeInvoked := false
	describeBeforeRemove := 0
	describeAfterRemove := 0
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeGlobalDatabaseNetwork":
			if !removeInvoked {
				describeBeforeRemove++
				if describeBeforeRemove <= 2 {
					_ = json.NewEncoder(w).Encode(polarDBGlobalDatabaseNetworkTestResponse("removing_member", "pc-unit", "pc-other", "pc-standby"))
					return
				}
				_ = json.NewEncoder(w).Encode(polarDBGlobalDatabaseNetworkTestResponse("active", "pc-unit", "pc-standby"))
				return
			}
			if describeAfterRemove == 0 {
				describeAfterRemove++
				_ = json.NewEncoder(w).Encode(polarDBGlobalDatabaseNetworkTestResponse("removing_member", "pc-unit", "pc-standby"))
				return
			}
			_ = json.NewEncoder(w).Encode(polarDBGlobalDatabaseNetworkTestResponse("active", "pc-unit"))
		case "RemoveDBClusterFromGDN":
			removeCalls++
			removeInvoked = true
			if got := r.Form["DBClusterId"]; len(got) != 1 || got[0] != "pc-standby" {
				t.Errorf("RemoveDBClusterFromGDN DBClusterId = %v, want pc-standby", got)
			}
			if _, present := r.Form["TargetDBClusterId"]; present {
				t.Errorf("RemoveDBClusterFromGDN must not send TargetDBClusterId, got %v", r.Form["TargetDBClusterId"])
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id"})
		default:
			t.Errorf("unexpected action: %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction"})
		}
	}))
	resource := ResourceGlobalDatabaseNetwork()
	data := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
		"db_cluster_id":             "pc-unit",
		"description":               "unit",
		"gdn_version":               "1.0",
		"enable_global_domain_name": false,
		"status":                    "active",
	})
	data.SetId("gdn-unit")
	diff, err := resource.Diff(context.Background(), data.State(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":        "pc-unit",
		"description":          "unit",
		"gdn_version":          "1.0",
		"target_db_cluster_id": "pc-standby",
	}), nil)
	if err != nil {
		t.Fatalf("diff failed: %v", err)
	}
	state, diagnostics := resource.Apply(context.Background(), data.State(), diff, client)
	if diagnostics.HasError() {
		t.Fatalf("apply failed: %#v", diagnostics)
	}
	if removeCalls != 1 {
		t.Fatalf("RemoveDBClusterFromGDN calls = %d, want 1 after waiting for unrelated removal", removeCalls)
	}
	if describeAfterRemove == 0 {
		t.Fatal("removal wait did not poll after RemoveDBClusterFromGDN was sent")
	}
	if got := state.Attributes["target_db_cluster_id"]; got != "pc-standby" {
		t.Fatalf("target_db_cluster_id = %q, want pc-standby", got)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkRemovalFailsWhenMembershipUnknown(t *testing.T) {
	removeCalls := 0
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeGlobalDatabaseNetwork":
			response := polarDBGlobalDatabaseNetworkTestResponse("active")
			response["DBClusters"] = "unreadable"
			_ = json.NewEncoder(w).Encode(response)
		case "RemoveDBClusterFromGDN":
			removeCalls++
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id"})
		default:
			t.Errorf("unexpected action: %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction"})
		}
	}))
	resource := ResourceGlobalDatabaseNetwork()
	data := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
		"db_cluster_id":             "pc-unit",
		"description":               "unit",
		"gdn_version":               "1.0",
		"enable_global_domain_name": false,
		"status":                    "active",
	})
	data.SetId("gdn-unit")
	diff, err := resource.Diff(context.Background(), data.State(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":        "pc-unit",
		"description":          "unit",
		"gdn_version":          "1.0",
		"target_db_cluster_id": "pc-standby",
	}), nil)
	if err != nil {
		t.Fatalf("diff failed: %v", err)
	}
	_, diagnostics := resource.Apply(context.Background(), data.State(), diff, client)
	if !diagnostics.HasError() {
		t.Fatal("expected diagnostic error when membership cannot be determined")
	}
	if !strings.Contains(fmt.Sprint(diagnostics[0].Summary, diagnostics[0].Detail), "cannot determine whether") {
		t.Fatalf("expected diagnosable membership error, got %#v", diagnostics)
	}
	if removeCalls != 0 {
		t.Fatalf("RemoveDBClusterFromGDN calls = %d, want 0 when membership is unknown", removeCalls)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkReadKeepsPendingTargetWhenMembershipUnknown(t *testing.T) {
	for _, testCase := range []struct {
		name   string
		mutate func(map[string]interface{})
	}{
		{name: "missing DBClusters", mutate: func(response map[string]interface{}) { delete(response, "DBClusters") }},
		{name: "unreadable DBClusters", mutate: func(response map[string]interface{}) { response["DBClusters"] = "unreadable" }},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				if action := r.Form.Get("Action"); action != "DescribeGlobalDatabaseNetwork" {
					t.Errorf("unexpected action: %q", action)
					w.WriteHeader(http.StatusBadRequest)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction"})
					return
				}
				response := polarDBGlobalDatabaseNetworkTestResponse("active", "pc-unit")
				testCase.mutate(response)
				_ = json.NewEncoder(w).Encode(response)
			}))
			resource := ResourceGlobalDatabaseNetwork()
			data := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
				"db_cluster_id":             "pc-unit",
				"description":               "unit",
				"gdn_version":               "1.0",
				"enable_global_domain_name": false,
				"target_db_cluster_id":      "pc-standby",
				"status":                    "active",
			})
			data.SetId("gdn-unit")
			refreshed, diagnostics := resource.RefreshWithoutUpgrade(context.Background(), data.State(), client)
			if diagnostics.HasError() {
				t.Fatalf("refresh failed: %v", diagnostics)
			}
			if got := refreshed.Attributes["target_db_cluster_id"]; got != "pc-standby" {
				t.Fatalf("target after refresh with unknown membership = %q, want planned pc-standby", got)
			}
			diff, err := resource.Diff(context.Background(), refreshed, sdkterraform.NewResourceConfigRaw(map[string]interface{}{
				"db_cluster_id":        "pc-unit",
				"description":          "unit",
				"gdn_version":          "1.0",
				"target_db_cluster_id": "pc-standby",
			}), nil)
			if err != nil {
				t.Fatalf("diff failed: %v", err)
			}
			if diff != nil && diff.Attributes["target_db_cluster_id"] != nil {
				t.Fatalf("expected no pending removal diff when membership is unknown, got %#v", diff.Attributes["target_db_cluster_id"])
			}
		})
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkRemovalWaitFailsFastWhenMembershipUnknown(t *testing.T) {
	removeCalls := 0
	removeInvoked := false
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeGlobalDatabaseNetwork":
			if !removeInvoked {
				_ = json.NewEncoder(w).Encode(polarDBGlobalDatabaseNetworkTestResponse("active", "pc-unit", "pc-standby"))
				return
			}
			response := polarDBGlobalDatabaseNetworkTestResponse("active", "pc-unit")
			response["DBClusters"] = "unreadable"
			_ = json.NewEncoder(w).Encode(response)
		case "RemoveDBClusterFromGDN":
			removeCalls++
			removeInvoked = true
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id"})
		default:
			t.Errorf("unexpected action: %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction"})
		}
	}))
	resource := ResourceGlobalDatabaseNetwork()
	data := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
		"db_cluster_id":             "pc-unit",
		"description":               "unit",
		"gdn_version":               "1.0",
		"enable_global_domain_name": false,
		"status":                    "active",
	})
	data.SetId("gdn-unit")
	diff, err := resource.Diff(context.Background(), data.State(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":        "pc-unit",
		"description":          "unit",
		"gdn_version":          "1.0",
		"target_db_cluster_id": "pc-standby",
		"timeouts":             []interface{}{map[string]interface{}{"update": "30s"}},
	}), nil)
	if err != nil {
		t.Fatalf("diff failed: %v", err)
	}
	started := time.Now()
	_, diagnostics := resource.Apply(context.Background(), data.State(), diff, client)
	elapsed := time.Since(started)
	if !diagnostics.HasError() {
		t.Fatal("expected diagnostic error when membership becomes unknown during the removal wait")
	}
	if !strings.Contains(fmt.Sprint(diagnostics[0].Summary, diagnostics[0].Detail), "cannot determine whether") {
		t.Fatalf("expected diagnosable membership error, got %#v", diagnostics)
	}
	if elapsed > 15*time.Second {
		t.Fatalf("removal wait took %s, want fail fast instead of polling until timeout", elapsed)
	}
	if removeCalls != 1 {
		t.Fatalf("RemoveDBClusterFromGDN calls = %d, want 1 before membership became unknown", removeCalls)
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkRemovalFinalReadKeepsTargetWhenMembershipUnknown(t *testing.T) {
	removeCalls := 0
	removeInvoked := false
	describeAfterRemove := 0
	client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeGlobalDatabaseNetwork":
			if !removeInvoked {
				_ = json.NewEncoder(w).Encode(polarDBGlobalDatabaseNetworkTestResponse("active", "pc-unit", "pc-standby"))
				return
			}
			describeAfterRemove++
			if describeAfterRemove == 1 {
				_ = json.NewEncoder(w).Encode(polarDBGlobalDatabaseNetworkTestResponse("active", "pc-unit"))
				return
			}
			response := polarDBGlobalDatabaseNetworkTestResponse("active", "pc-unit")
			response["DBClusters"] = "unreadable"
			_ = json.NewEncoder(w).Encode(response)
		case "RemoveDBClusterFromGDN":
			removeCalls++
			removeInvoked = true
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id"})
		default:
			t.Errorf("unexpected action: %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction"})
		}
	}))
	resource := ResourceGlobalDatabaseNetwork()
	data := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
		"db_cluster_id":             "pc-unit",
		"description":               "unit",
		"gdn_version":               "1.0",
		"enable_global_domain_name": false,
		"status":                    "active",
	})
	data.SetId("gdn-unit")
	diff, err := resource.Diff(context.Background(), data.State(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":        "pc-unit",
		"description":          "unit",
		"gdn_version":          "1.0",
		"target_db_cluster_id": "pc-standby",
	}), nil)
	if err != nil {
		t.Fatalf("diff failed: %v", err)
	}
	state, diagnostics := resource.Apply(context.Background(), data.State(), diff, client)
	if diagnostics.HasError() {
		t.Fatalf("apply failed: %#v", diagnostics)
	}
	if removeCalls != 1 {
		t.Fatalf("RemoveDBClusterFromGDN calls = %d, want 1", removeCalls)
	}
	if got := state.Attributes["target_db_cluster_id"]; got != "pc-standby" {
		t.Fatalf("target after successful removal with unknown final read = %q, want planned pc-standby", got)
	}
	refreshed, diagnostics := resource.RefreshWithoutUpgrade(context.Background(), state, client)
	if diagnostics.HasError() {
		t.Fatalf("refresh after removal failed: %v", diagnostics)
	}
	if got := refreshed.Attributes["target_db_cluster_id"]; got != "pc-standby" {
		t.Fatalf("target after refresh with unknown membership = %q, want planned pc-standby", got)
	}
	diff, err = resource.Diff(context.Background(), refreshed, sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":        "pc-unit",
		"description":          "unit",
		"gdn_version":          "1.0",
		"target_db_cluster_id": "pc-standby",
	}), nil)
	if err != nil {
		t.Fatalf("post-removal diff failed: %v", err)
	}
	if diff != nil && diff.Attributes["target_db_cluster_id"] != nil {
		t.Fatalf("expected no repeated removal diff after unknown final read, got %#v", diff.Attributes["target_db_cluster_id"])
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkUnrelatedUpdateKeepsPendingTargetAndRetriesRemoval(t *testing.T) {
	for _, testCase := range []struct {
		name             string
		changedField     string
		description      string
		force            bool
		expectedValue    string
		expectedModifies int
	}{
		{name: "description-only", changedField: "description", description: "updated", force: false, expectedValue: "updated", expectedModifies: 1},
		{name: "force-only", changedField: "force", description: "unit", force: true, expectedValue: "true", expectedModifies: 0},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			removeCalls := 0
			modifyCalls := 0
			membershipKnown := false
			removed := false
			description := "unit"
			client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "DescribeGlobalDatabaseNetwork":
					response := polarDBGlobalDatabaseNetworkTestResponse("active", "pc-unit")
					if !membershipKnown {
						response["DBClusters"] = "unreadable"
					} else if !removed {
						response = polarDBGlobalDatabaseNetworkTestResponse("active", "pc-unit", "pc-standby")
					}
					response["GDNDescription"] = description
					_ = json.NewEncoder(w).Encode(response)
				case "ModifyGlobalDatabaseNetwork":
					modifyCalls++
					description = r.Form.Get("GDNDescription")
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id"})
				case "RemoveDBClusterFromGDN":
					removeCalls++
					removed = true
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id"})
				default:
					t.Errorf("unexpected action: %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction"})
				}
			}))
			resource := ResourceGlobalDatabaseNetwork()
			data := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
				"db_cluster_id":             "pc-unit",
				"description":               "unit",
				"gdn_version":               "1.0",
				"enable_global_domain_name": false,
				"target_db_cluster_id":      "pc-standby",
				"force":                     false,
				"status":                    "active",
			})
			data.SetId("gdn-unit")
			refreshed, diagnostics := resource.RefreshWithoutUpgrade(context.Background(), data.State(), client)
			if diagnostics.HasError() {
				t.Fatalf("refresh with unknown membership failed: %v", diagnostics)
			}
			if got := refreshed.Attributes["target_db_cluster_id"]; got != "pc-standby" {
				t.Fatalf("target after unknown refresh = %q, want pc-standby", got)
			}
			config := sdkterraform.NewResourceConfigRaw(map[string]interface{}{
				"db_cluster_id":        "pc-unit",
				"description":          testCase.description,
				"gdn_version":          "1.0",
				"target_db_cluster_id": "pc-standby",
				"force":                testCase.force,
			})
			diff, err := resource.Diff(context.Background(), refreshed, config, nil)
			if err != nil {
				t.Fatalf("unrelated update diff failed: %v", err)
			}
			if diff == nil || diff.Attributes[testCase.changedField] == nil {
				t.Fatalf("expected %s diff, got %#v", testCase.changedField, diff)
			}
			if diff.Attributes["target_db_cluster_id"] != nil {
				t.Fatalf("expected no target diff, got %#v", diff.Attributes["target_db_cluster_id"])
			}
			membershipKnown = true
			state, diagnostics := resource.Apply(context.Background(), refreshed, diff, client)
			if diagnostics.HasError() {
				t.Fatalf("unrelated update apply failed: %#v", diagnostics)
			}
			if removeCalls != 0 {
				t.Fatalf("RemoveDBClusterFromGDN calls = %d, want 0 for unrelated update", removeCalls)
			}
			if modifyCalls != testCase.expectedModifies {
				t.Fatalf("ModifyGlobalDatabaseNetwork calls = %d, want %d", modifyCalls, testCase.expectedModifies)
			}
			if got := state.Attributes["target_db_cluster_id"]; got != "pc-standby" {
				t.Fatalf("target after unrelated update = %q, want pc-standby", got)
			}
			if got := state.Attributes[testCase.changedField]; got != testCase.expectedValue {
				t.Fatalf("%s after update = %q, want %s", testCase.changedField, got, testCase.expectedValue)
			}
			convergedDiff, err := resource.Diff(context.Background(), state, config, nil)
			if err != nil {
				t.Fatalf("post-update diff failed: %v", err)
			}
			if convergedDiff != nil && len(convergedDiff.Attributes) != 0 {
				t.Fatalf("expected converged configuration after unrelated update, got %#v", convergedDiff.Attributes)
			}

			retryState, diagnostics := resource.RefreshWithoutUpgrade(context.Background(), state, client)
			if diagnostics.HasError() {
				t.Fatalf("known-present refresh failed: %v", diagnostics)
			}
			if got := retryState.Attributes["target_db_cluster_id"]; got != "" {
				t.Fatalf("target after known-present refresh = %q, want empty for retry", got)
			}
			retryDiff, err := resource.Diff(context.Background(), retryState, config, nil)
			if err != nil {
				t.Fatalf("removal retry diff failed: %v", err)
			}
			if retryDiff == nil || retryDiff.Attributes["target_db_cluster_id"] == nil || retryDiff.Attributes["target_db_cluster_id"].New != "pc-standby" {
				t.Fatalf("expected pending removal diff, got %#v", retryDiff)
			}
			state, diagnostics = resource.Apply(context.Background(), retryState, retryDiff, client)
			if diagnostics.HasError() {
				t.Fatalf("removal retry apply failed: %#v", diagnostics)
			}
			if removeCalls != 1 {
				t.Fatalf("RemoveDBClusterFromGDN calls = %d, want exactly 1 for retry", removeCalls)
			}
			if modifyCalls != testCase.expectedModifies {
				t.Fatalf("ModifyGlobalDatabaseNetwork calls after retry = %d, want %d", modifyCalls, testCase.expectedModifies)
			}
			if got := state.Attributes["target_db_cluster_id"]; got != "pc-standby" {
				t.Fatalf("target after completed removal = %q, want pc-standby", got)
			}
			postRemovalState, diagnostics := resource.RefreshWithoutUpgrade(context.Background(), state, client)
			if diagnostics.HasError() {
				t.Fatalf("post-removal refresh failed: %v", diagnostics)
			}
			if got := postRemovalState.Attributes["target_db_cluster_id"]; got != "pc-standby" {
				t.Fatalf("target after known-absent refresh = %q, want pc-standby", got)
			}
			finalDiff, err := resource.Diff(context.Background(), postRemovalState, config, nil)
			if err != nil {
				t.Fatalf("post-removal diff failed: %v", err)
			}
			if finalDiff != nil && len(finalDiff.Attributes) != 0 {
				t.Fatalf("expected converged configuration after removal, got %#v", finalDiff.Attributes)
			}
		})
	}
}

func TestUnitPolarDBGlobalDatabaseNetworkWaitersHonorMaxRetryTimeout(t *testing.T) {
	for _, testCase := range []struct {
		name string
		wait func(context.Context, Service, *tfclient.AliyunClient, time.Time) error
	}{
		{
			name: "wait active",
			wait: func(ctx context.Context, service Service, client *tfclient.AliyunClient, deadline time.Time) error {
				return polarDBGlobalDatabaseNetworkWaitActive(ctx, service, client, "gdn-unit", deadline)
			},
		},
		{
			name: "wait member removed",
			wait: func(ctx context.Context, service Service, client *tfclient.AliyunClient, deadline time.Time) error {
				return polarDBGlobalDatabaseNetworkWaitMemberRemoved(ctx, service, client, "gdn-unit", "pc-standby", deadline)
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			calls := 0
			client := polarDBLocalClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %v", err)
				}
				calls++
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"Code":      "Throttling",
					"Message":   "injected throttling",
					"RequestId": "test-request-id",
				})
			}), 1)
			started := time.Now()
			err := testCase.wait(context.Background(), Service{client}, client, time.Now().Add(30*time.Second))
			if err == nil {
				t.Fatal("expected persistent throttling to fail at the provider retry timeout")
			}
			if elapsed := time.Since(started); elapsed > 10*time.Second {
				t.Fatalf("waiter took %s with max_retry_timeout=1s and %d calls, want the provider retry window", elapsed, calls)
			}
			if calls == 0 {
				t.Fatal("waiter did not reach DescribeGlobalDatabaseNetwork")
			}
		})
	}
}
