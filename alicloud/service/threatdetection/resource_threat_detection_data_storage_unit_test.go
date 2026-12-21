package threatdetection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	sdkerrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	resourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	testresource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	assert "github.com/stretchr/testify/assert"
)

func TestUnitThreatDetectionDataStorageStateKeepsPriorWhenResponseOmitsFields(t *testing.T) {
	prior := dataStorageResourceModel{
		Id:                          types.StringValue("cn-hangzhou"),
		DataStorageRegionId:         types.StringValue("cn-shanghai"),
		LogProject:                  types.StringValue("aliyun-cloudsiem-data-cn-shanghai"),
		MultiAccountDeliveryEnabled: types.BoolValue(true),
		ConfigurationVersion:        types.Int64Value(7),
		TargetProject:               types.StringValue("aliyun-cloudsiem-data-cn-shanghai"),
		DeliveryStatus:              types.StringNull(),
	}
	for _, testCase := range []struct {
		name       string
		logProject interface{}
	}{
		{name: "omitted"},
		{name: "empty", logProject: ""},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			data := map[string]interface{}{"DataStorageRegionId": "cn-shanghai"}
			if testCase.logProject != nil {
				data["LogProject"] = testCase.logProject
			}
			object := map[string]interface{}{"Data": data}
			model, err := dataStorageState(object, "cn-hangzhou", prior)
			assert.NoError(t, err)
			assert.True(t, model.LogProject.IsNull())
			assert.Equal(t, prior.MultiAccountDeliveryEnabled, model.MultiAccountDeliveryEnabled)
			assert.Equal(t, prior.ConfigurationVersion, model.ConfigurationVersion)
			assert.Equal(t, prior.TargetProject, model.TargetProject)
		})
	}
}

func TestUnitThreatDetectionDataStorageRegionRejectsWhitespace(t *testing.T) {
	r := &dataStorageResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	attribute := schemaResp.Schema.Attributes["data_storage_region_id"].(resourceschema.StringAttribute)
	for _, tc := range []struct {
		value   string
		wantErr bool
	}{
		{value: "cn-shanghai"},
		{value: "", wantErr: true},
		{value: " cn-shanghai", wantErr: true},
		{value: "cn-shanghai ", wantErr: true},
		{value: "cn shanghai", wantErr: true},
	} {
		t.Run(fmt.Sprintf("value_%q", tc.value), func(t *testing.T) {
			var validationResp validator.StringResponse
			request := validator.StringRequest{
				Path:           path.Root("data_storage_region_id"),
				PathExpression: path.MatchRoot("data_storage_region_id"),
				ConfigValue:    types.StringValue(tc.value),
			}
			for _, attributeValidator := range attribute.Validators {
				attributeValidator.ValidateString(context.Background(), request, &validationResp)
			}
			if validationResp.Diagnostics.HasError() != tc.wantErr {
				t.Fatalf("region %q diagnostics = %v, want error %t", tc.value, validationResp.Diagnostics, tc.wantErr)
			}
		})
	}
}

func TestUnitThreatDetectionDataStorageRejectsUnknownMultiAccountUpdate(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(server.Close)
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(server.URL, "http://") }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })

	r := &dataStorageResource{}
	configureResp := &fwresource.ConfigureResponse{}
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: newDataStorageWireClient(t)}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the unknown-update fixture: %v", configureResp.Diagnostics)
	}
	schemaResp := &fwresource.SchemaResponse{}
	r.Schema(context.Background(), fwresource.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the unknown-update schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("unknown-update schema type is %T", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	planValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	stateValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		planValues[name] = tftypes.NewValue(attributeType, nil)
		stateValues[name] = tftypes.NewValue(attributeType, nil)
	}
	planValues["data_storage_region_id"] = tftypes.NewValue(tftypes.String, "cn-hangzhou")
	planValues["multi_account_delivery_enabled"] = tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue)
	stateValues["id"] = tftypes.NewValue(tftypes.String, "cn-hangzhou")
	stateValues["data_storage_region_id"] = tftypes.NewValue(tftypes.String, "cn-hangzhou")
	stateValues["multi_account_delivery_enabled"] = tftypes.NewValue(tftypes.Bool, true)
	resp := &fwresource.UpdateResponse{}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, planValues)},
		State:  tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, stateValues)},
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, planValues)},
	}, resp)
	if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics[0].Summary(), "unknown multi-account delivery switch") {
		t.Fatalf("unknown update diagnostics: %v", resp.Diagnostics)
	}
	if requests != 0 {
		t.Fatalf("unknown switch issued %d cloud requests, want zero", requests)
	}
}

func TestUnitThreatDetectionDataStorageCreateUsesApplyTimeConfig(t *testing.T) {
	currentRegion := "cn-hangzhou"
	enabled := false
	version := int64(41)
	reads := 0
	writeForms := make([]url.Values, 0, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing apply-time Create request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case dataStorageGetAction:
			reads++
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{
				"DataStorageRegionId": currentRegion,
				"DeliverySettings": map[string]interface{}{
					"Enabled": enabled, "ConfigurationVersion": version, "TargetProject": "project-current",
				},
			}}); err != nil {
				t.Errorf("encoding apply-time Create read: %v", err)
			}
		case dataStorageUpdateAction:
			writeForms = append(writeForms, r.Form)
			if region := r.Form.Get("DataStorageRegionId"); region != "" {
				currentRegion = region
			}
			if r.Form.Has("MultiAccountDeliveryEnabled") {
				enabled = r.Form.Get("MultiAccountDeliveryEnabled") == "true"
				version++
			}
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "apply-time-create"}); err != nil {
				t.Errorf("encoding apply-time Create write: %v", err)
			}
		}
	}))
	t.Cleanup(server.Close)
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(server.URL, "http://") }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })

	r := &dataStorageResource{}
	configureResp := &fwresource.ConfigureResponse{}
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: newDataStorageWireClient(t)}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the apply-time Create fixture: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	objectType := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	planValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		planValues[name] = tftypes.NewValue(attributeType, nil)
	}
	planValues["data_storage_region_id"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	planValues["multi_account_delivery_enabled"] = tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue)
	configValues := make(map[string]tftypes.Value, len(planValues))
	for name, value := range planValues {
		configValues[name] = value
	}
	configValues["data_storage_region_id"] = tftypes.NewValue(tftypes.String, "cn-shanghai")
	configValues["multi_account_delivery_enabled"] = tftypes.NewValue(tftypes.Bool, true)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, planValues)},
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, configValues)},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("creating with apply-time config: %v", resp.Diagnostics)
	}
	if reads != 4 || len(writeForms) != 2 {
		t.Fatalf("apply-time Create reads=%d writes=%d, want 4/2", reads, len(writeForms))
	}
	assert.Equal(t, "cn-shanghai", writeForms[0].Get("DataStorageRegionId"))
	assert.Equal(t, "true", writeForms[1].Get("MultiAccountDeliveryEnabled"))
	assert.Equal(t, "41", writeForms[1].Get("ConfigurationVersion"))
	var model dataStorageResourceModel
	if diags := resp.State.Get(context.Background(), &model); diags.HasError() {
		t.Fatalf("decoding apply-time Create state: %v", diags)
	}
	assert.Equal(t, "cn-shanghai", model.DataStorageRegionId.ValueString())
	assert.True(t, model.MultiAccountDeliveryEnabled.ValueBool())
	assert.Equal(t, int64(42), model.ConfigurationVersion.ValueInt64())
}

func TestUnitThreatDetectionDataStorageUpdateUsesApplyTimeConfig(t *testing.T) {
	enabled := false
	version := int64(41)
	reads, writes := 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing apply-time Update request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case dataStorageGetAction:
			reads++
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{
				"DataStorageRegionId": "cn-hangzhou",
				"DeliverySettings": map[string]interface{}{
					"Enabled": enabled, "ConfigurationVersion": version, "TargetProject": "project-current",
				},
			}}); err != nil {
				t.Errorf("encoding apply-time Update read: %v", err)
			}
		case dataStorageUpdateAction:
			writes++
			enabled = r.Form.Get("MultiAccountDeliveryEnabled") == "true"
			version++
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "apply-time-update"}); err != nil {
				t.Errorf("encoding apply-time Update write: %v", err)
			}
		}
	}))
	t.Cleanup(server.Close)
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(server.URL, "http://") }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })

	r := &dataStorageResource{}
	configureResp := &fwresource.ConfigureResponse{}
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: newDataStorageWireClient(t)}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the apply-time Update fixture: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	objectType := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	planValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	stateValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	configValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		planValues[name] = tftypes.NewValue(attributeType, nil)
		stateValues[name] = tftypes.NewValue(attributeType, nil)
		configValues[name] = tftypes.NewValue(attributeType, nil)
	}
	planValues["data_storage_region_id"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	planValues["multi_account_delivery_enabled"] = tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue)
	planValues["configuration_version"] = tftypes.NewValue(tftypes.Number, tftypes.UnknownValue)
	planValues["target_project"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	stateValues["id"] = tftypes.NewValue(tftypes.String, "cn-hangzhou")
	stateValues["data_storage_region_id"] = tftypes.NewValue(tftypes.String, "cn-hangzhou")
	stateValues["multi_account_delivery_enabled"] = tftypes.NewValue(tftypes.Bool, false)
	stateValues["configuration_version"] = tftypes.NewValue(tftypes.Number, int64(41))
	stateValues["target_project"] = tftypes.NewValue(tftypes.String, "project-current")
	configValues["data_storage_region_id"] = tftypes.NewValue(tftypes.String, "cn-hangzhou")
	configValues["multi_account_delivery_enabled"] = tftypes.NewValue(tftypes.Bool, true)
	state := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, stateValues)}
	resp := &fwresource.UpdateResponse{State: state}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, planValues)},
		State:  state,
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, configValues)},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("updating with apply-time config: %v", resp.Diagnostics)
	}
	if reads != 3 || writes != 1 {
		t.Fatalf("apply-time Update reads=%d writes=%d, want 3/1", reads, writes)
	}
	var model dataStorageResourceModel
	if diags := resp.State.Get(context.Background(), &model); diags.HasError() {
		t.Fatalf("decoding apply-time Update state: %v", diags)
	}
	assert.True(t, model.MultiAccountDeliveryEnabled.ValueBool())
	assert.Equal(t, int64(42), model.ConfigurationVersion.ValueInt64())
}

func TestUnitThreatDetectionDataStorageReadNotFoundRemovesState(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeDataStorageNotFound(t, w)
	}))
	t.Cleanup(server.Close)
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(server.URL, "http://") }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })

	r := &dataStorageResource{}
	configureResp := &fwresource.ConfigureResponse{}
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: newDataStorageWireClient(t)}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the not-found Read fixture: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	objectType := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	values["id"] = tftypes.NewValue(tftypes.String, "cn-hangzhou")
	values["data_storage_region_id"] = tftypes.NewValue(tftypes.String, "cn-shanghai")
	state := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, values)}
	resp := &fwresource.ReadResponse{State: state}
	r.Read(context.Background(), fwresource.ReadRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading a not-found singleton: %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("Read retained state after InvalidDataStorage.NotFound")
	}
}

func TestUnitThreatDetectionDataStorageReadEmptyRegionRetainsState(t *testing.T) {
	for _, tc := range []struct {
		name   string
		object map[string]interface{}
	}{
		{name: "missing data", object: map[string]interface{}{}},
		{name: "empty region", object: map[string]interface{}{"Data": map[string]interface{}{"DataStorageRegionId": ""}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(tc.object); err != nil {
					t.Errorf("encoding empty-region response: %v", err)
				}
			}))
			t.Cleanup(server.Close)
			previousEndpoint := dataStorageEndpoint
			dataStorageEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(server.URL, "http://") }
			t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })

			r := &dataStorageResource{}
			configureResp := &fwresource.ConfigureResponse{}
			r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: newDataStorageWireClient(t)}, configureResp)
			if configureResp.Diagnostics.HasError() {
				t.Fatalf("configuring the empty-region Read fixture: %v", configureResp.Diagnostics)
			}
			var schemaResp fwresource.SchemaResponse
			r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
			objectType := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
			values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
			for name, attributeType := range objectType.AttributeTypes {
				values[name] = tftypes.NewValue(attributeType, nil)
			}
			values["id"] = tftypes.NewValue(tftypes.String, "cn-hangzhou")
			values["data_storage_region_id"] = tftypes.NewValue(tftypes.String, "cn-shanghai")
			values["log_project"] = tftypes.NewValue(tftypes.String, "prior-project")
			state := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, values)}
			resp := &fwresource.ReadResponse{State: state}
			r.Read(context.Background(), fwresource.ReadRequest{State: state}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("reading an empty-region singleton: %v", resp.Diagnostics)
			}
			if resp.State.Raw.IsNull() {
				t.Fatal("Read removed the singleton for a successful empty-region response")
			}
			var model dataStorageResourceModel
			if diags := resp.State.Get(context.Background(), &model); diags.HasError() {
				t.Fatalf("decoding empty-region state: %v", diags)
			}
			assert.Equal(t, "cn-hangzhou", model.Id.ValueString())
			assert.True(t, model.DataStorageRegionId.IsNull())
			assert.True(t, model.LogProject.IsNull())
		})
	}
}

func TestUnitThreatDetectionDataStorageCreateNotFoundReturnsErrorWithoutWrite(t *testing.T) {
	reads, writes := 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing not-found Create request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch r.Form.Get("Action") {
		case dataStorageGetAction:
			reads++
			writeDataStorageNotFound(t, w)
		case dataStorageUpdateAction:
			writes++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	t.Cleanup(server.Close)
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(server.URL, "http://") }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })

	r := &dataStorageResource{}
	configureResp := &fwresource.ConfigureResponse{}
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: newDataStorageWireClient(t)}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the not-found Create fixture: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	objectType := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	values["data_storage_region_id"] = tftypes.NewValue(tftypes.String, "cn-shanghai")
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan: tfsdk.Plan{
			Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, values),
		},
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, values)},
	}, resp)
	if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics[0].Summary(), "storage is not configured") {
		t.Fatalf("Create NotFound diagnostics: %v", resp.Diagnostics)
	}
	if reads != 1 || writes != 0 {
		t.Fatalf("Create reads=%d writes=%d, want 1/0", reads, writes)
	}
}

func TestUnitThreatDetectionDataStorageUpdateNotFoundReturnsErrorWithoutWrite(t *testing.T) {
	reads, writes := 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing not-found Update request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch r.Form.Get("Action") {
		case dataStorageGetAction:
			reads++
			writeDataStorageNotFound(t, w)
		case dataStorageUpdateAction:
			writes++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	t.Cleanup(server.Close)
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(server.URL, "http://") }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })

	r := &dataStorageResource{}
	configureResp := &fwresource.ConfigureResponse{}
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: newDataStorageWireClient(t)}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the not-found Update fixture: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	objectType := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	planValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	stateValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		planValues[name] = tftypes.NewValue(attributeType, nil)
		stateValues[name] = tftypes.NewValue(attributeType, nil)
	}
	planValues["data_storage_region_id"] = tftypes.NewValue(tftypes.String, "cn-shanghai")
	stateValues["id"] = tftypes.NewValue(tftypes.String, "cn-hangzhou")
	stateValues["data_storage_region_id"] = tftypes.NewValue(tftypes.String, "cn-shanghai")
	state := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, stateValues)}
	resp := &fwresource.UpdateResponse{State: state}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, planValues)},
		State:  state,
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, planValues)},
	}, resp)
	if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics[0].Summary(), "storage is not configured") {
		t.Fatalf("Update NotFound diagnostics: %v", resp.Diagnostics)
	}
	if reads != 1 || writes != 0 {
		t.Fatalf("Update reads=%d writes=%d, want 1/0", reads, writes)
	}
}

func TestUnitThreatDetectionDataStorageUpdateRealizesRegionDrift(t *testing.T) {
	current := "cn-hangzhou"
	reads, writes := 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing region-drift request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case dataStorageGetAction:
			reads++
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{
				"DataStorageRegionId": current,
			}}); err != nil {
				t.Errorf("encoding region-drift read: %v", err)
			}
		case dataStorageUpdateAction:
			writes++
			current = r.Form.Get("DataStorageRegionId")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "region-drift-write"}); err != nil {
				t.Errorf("encoding region-drift write: %v", err)
			}
		}
	}))
	t.Cleanup(server.Close)
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(server.URL, "http://") }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })

	r := &dataStorageResource{}
	configureResp := &fwresource.ConfigureResponse{}
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: newDataStorageWireClient(t)}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the region-drift fixture: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	objectType := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	planValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	stateValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		planValues[name] = tftypes.NewValue(attributeType, nil)
		stateValues[name] = tftypes.NewValue(attributeType, nil)
	}
	planValues["data_storage_region_id"] = tftypes.NewValue(tftypes.String, "cn-shanghai")
	stateValues["id"] = tftypes.NewValue(tftypes.String, "cn-hangzhou")
	stateValues["data_storage_region_id"] = tftypes.NewValue(tftypes.String, "cn-shanghai")
	state := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, stateValues)}
	resp := &fwresource.UpdateResponse{State: state}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, planValues)},
		State:  state,
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, planValues)},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("realizing region drift: %v", resp.Diagnostics)
	}
	if reads != 2 || writes != 1 {
		t.Fatalf("region drift reads=%d writes=%d, want 2/1", reads, writes)
	}
	var model dataStorageResourceModel
	if diags := resp.State.Get(context.Background(), &model); diags.HasError() {
		t.Fatalf("reading realized region state: %v", diags)
	}
	assert.Equal(t, "cn-shanghai", model.DataStorageRegionId.ValueString())
}

func TestUnitThreatDetectionDataStorageUpdateRejectsStaleDeliveryVersion(t *testing.T) {
	writes := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing stale-version request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case dataStorageGetAction:
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{
				"DataStorageRegionId": "cn-hangzhou",
				"DeliverySettings": map[string]interface{}{
					"Enabled": false, "ConfigurationVersion": int64(88),
					"TargetProject": "project-after-drift", "TargetRegion": "cn-hangzhou",
				},
			}}); err != nil {
				t.Errorf("encoding stale-version read: %v", err)
			}
		case dataStorageUpdateAction:
			writes++
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	t.Cleanup(server.Close)
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(server.URL, "http://") }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })

	r := &dataStorageResource{}
	configureResp := &fwresource.ConfigureResponse{}
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: newDataStorageWireClient(t)}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the stale-version fixture: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	objectType := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	planValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	stateValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		planValues[name] = tftypes.NewValue(attributeType, nil)
		stateValues[name] = tftypes.NewValue(attributeType, nil)
	}
	for _, values := range []map[string]tftypes.Value{planValues, stateValues} {
		values["data_storage_region_id"] = tftypes.NewValue(tftypes.String, "cn-hangzhou")
		values["multi_account_delivery_enabled"] = tftypes.NewValue(tftypes.Bool, true)
		values["configuration_version"] = tftypes.NewValue(tftypes.Number, int64(86))
	}
	stateValues["id"] = tftypes.NewValue(tftypes.String, "cn-hangzhou")
	state := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, stateValues)}
	resp := &fwresource.UpdateResponse{State: state}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, planValues)},
		State:  state,
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, planValues)},
	}, resp)
	if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics[0].Summary(), "delivery settings changed remotely") {
		t.Fatalf("stale delivery version diagnostics: %v", resp.Diagnostics)
	}
	if writes != 0 {
		t.Fatalf("stale delivery version issued %d writes, want zero", writes)
	}
}

func TestUnitThreatDetectionDataStorageUpdateRealizesSwitchDrift(t *testing.T) {
	enabled := false
	version := int64(88)
	writes := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing switch-drift request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case dataStorageGetAction:
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{
				"DataStorageRegionId": "cn-hangzhou",
				"DeliverySettings": map[string]interface{}{
					"Enabled": enabled, "ConfigurationVersion": version,
					"TargetProject": "project-current", "TargetRegion": "cn-hangzhou",
				},
			}}); err != nil {
				t.Errorf("encoding switch-drift read: %v", err)
			}
		case dataStorageUpdateAction:
			writes++
			enabled = true
			version++
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "switch-drift-write"}); err != nil {
				t.Errorf("encoding switch-drift write: %v", err)
			}
		}
	}))
	t.Cleanup(server.Close)
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(server.URL, "http://") }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })

	r := &dataStorageResource{}
	configureResp := &fwresource.ConfigureResponse{}
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: newDataStorageWireClient(t)}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the switch-drift fixture: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	objectType := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	planValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	stateValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		planValues[name] = tftypes.NewValue(attributeType, nil)
		stateValues[name] = tftypes.NewValue(attributeType, nil)
	}
	for _, values := range []map[string]tftypes.Value{planValues, stateValues} {
		values["data_storage_region_id"] = tftypes.NewValue(tftypes.String, "cn-hangzhou")
		values["multi_account_delivery_enabled"] = tftypes.NewValue(tftypes.Bool, true)
	}
	planValues["configuration_version"] = tftypes.NewValue(tftypes.Number, tftypes.UnknownValue)
	stateValues["id"] = tftypes.NewValue(tftypes.String, "cn-hangzhou")
	stateValues["configuration_version"] = tftypes.NewValue(tftypes.Number, int64(88))
	state := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, stateValues)}
	resp := &fwresource.UpdateResponse{State: state}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, planValues)},
		State:  state,
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, planValues)},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("realizing switch drift: %v", resp.Diagnostics)
	}
	if writes != 1 {
		t.Fatalf("switch drift issued %d writes, want 1", writes)
	}
	var model dataStorageResourceModel
	if diags := resp.State.Get(context.Background(), &model); diags.HasError() {
		t.Fatalf("reading realized switch state: %v", diags)
	}
	assert.True(t, model.MultiAccountDeliveryEnabled.ValueBool())
	assert.Equal(t, int64(89), model.ConfigurationVersion.ValueInt64())
}

func TestUnitThreatDetectionDataStorageUpdateSkipsUnreadableUnchangedSwitch(t *testing.T) {
	reads, writes := 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing unreadable-settings request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case dataStorageGetAction:
			reads++
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{
				"DataStorageRegionId":   "cn-hangzhou",
				"DeliverySettingsError": "settings temporarily unavailable",
			}}); err != nil {
				t.Errorf("encoding unreadable-settings read: %v", err)
			}
		case dataStorageUpdateAction:
			writes++
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "unexpected-write"}); err != nil {
				t.Errorf("encoding unreadable-settings write: %v", err)
			}
		}
	}))
	t.Cleanup(server.Close)
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(server.URL, "http://") }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })

	r := &dataStorageResource{}
	configureResp := &fwresource.ConfigureResponse{}
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: newDataStorageWireClient(t)}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the unreadable-settings fixture: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	objectType := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	planValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	stateValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		planValues[name] = tftypes.NewValue(attributeType, nil)
		stateValues[name] = tftypes.NewValue(attributeType, nil)
	}
	for _, values := range []map[string]tftypes.Value{planValues, stateValues} {
		values["data_storage_region_id"] = tftypes.NewValue(tftypes.String, "cn-hangzhou")
		values["multi_account_delivery_enabled"] = tftypes.NewValue(tftypes.Bool, true)
		values["configuration_version"] = tftypes.NewValue(tftypes.Number, int64(7))
		values["target_project"] = tftypes.NewValue(tftypes.String, "prior-project")
	}
	stateValues["id"] = tftypes.NewValue(tftypes.String, "cn-hangzhou")
	state := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, stateValues)}
	resp := &fwresource.UpdateResponse{State: state}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, planValues)},
		State:  state,
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, planValues)},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("updating with unreadable unchanged settings: %v", resp.Diagnostics)
	}
	if reads != 1 || writes != 0 {
		t.Fatalf("unreadable unchanged settings reads=%d writes=%d, want 1/0", reads, writes)
	}
	var model dataStorageResourceModel
	if diags := resp.State.Get(context.Background(), &model); diags.HasError() {
		t.Fatalf("decoding unreadable-settings state: %v", diags)
	}
	assert.True(t, model.MultiAccountDeliveryEnabled.ValueBool())
	assert.Equal(t, int64(7), model.ConfigurationVersion.ValueInt64())
	assert.Equal(t, "prior-project", model.TargetProject.ValueString())
}

func TestUnitThreatDetectionDataStorageUpdatePreservesAcceptedRegionOnSwitchFailure(t *testing.T) {
	currentRegion := "cn-hangzhou"
	reads, writes := 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing accepted-region request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case dataStorageGetAction:
			reads++
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{
				"DataStorageRegionId":   currentRegion,
				"DeliverySettingsError": "settings temporarily unavailable",
			}}); err != nil {
				t.Errorf("encoding accepted-region read: %v", err)
			}
		case dataStorageUpdateAction:
			writes++
			currentRegion = r.Form.Get("DataStorageRegionId")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "region-accepted"}); err != nil {
				t.Errorf("encoding accepted-region write: %v", err)
			}
		}
	}))
	t.Cleanup(server.Close)
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(server.URL, "http://") }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })

	r := &dataStorageResource{}
	configureResp := &fwresource.ConfigureResponse{}
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: newDataStorageWireClient(t)}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the accepted-region fixture: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	objectType := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	planValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	stateValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		planValues[name] = tftypes.NewValue(attributeType, nil)
		stateValues[name] = tftypes.NewValue(attributeType, nil)
	}
	for _, values := range []map[string]tftypes.Value{planValues, stateValues} {
		values["data_storage_region_id"] = tftypes.NewValue(tftypes.String, "cn-shanghai")
	}
	planValues["multi_account_delivery_enabled"] = tftypes.NewValue(tftypes.Bool, true)
	stateValues["id"] = tftypes.NewValue(tftypes.String, "cn-hangzhou")
	stateValues["multi_account_delivery_enabled"] = tftypes.NewValue(tftypes.Bool, false)
	state := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, stateValues)}
	resp := &fwresource.UpdateResponse{State: state}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, planValues)},
		State:  state,
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, planValues)},
	}, resp)
	if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics[0].Summary(), "calling UpdateDataStorage") {
		t.Fatalf("accepted-region switch failure diagnostics: %v", resp.Diagnostics)
	}
	if reads != 3 || writes != 1 {
		t.Fatalf("accepted-region failure reads=%d writes=%d, want 3/1", reads, writes)
	}
	var model dataStorageResourceModel
	if diags := resp.State.Get(context.Background(), &model); diags.HasError() {
		t.Fatalf("decoding accepted-region failure state: %v", diags)
	}
	assert.Equal(t, "cn-shanghai", model.DataStorageRegionId.ValueString())
	assert.False(t, model.MultiAccountDeliveryEnabled.ValueBool())
}

func TestUnitThreatDetectionDataStorageMultiAccountWireSerialization(t *testing.T) {
	forms := make([]url.Values, 0, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing the wire request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		forms = append(forms, r.Form)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "wire-test"}); err != nil {
			t.Errorf("encoding the wire response: %v", err)
		}
	}))
	defer server.Close()

	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	client := newDataStorageWireClient(t)

	calls := []struct {
		enabled bool
		version int64
		project string
	}{
		{enabled: false, version: 41, project: "project-before-refresh"},
		{enabled: true, version: 43, project: "project-after-refresh"},
	}
	deadline := time.Now().Add(time.Minute)
	for _, call := range calls {
		if err := dataStorageUpdateMultiAccountWithEndpoint(context.Background(), client, endpoint, "cn-hangzhou", call.enabled, call.version, call.project, deadline); err != nil {
			t.Fatalf("writing the wire fixture: %v", err)
		}
	}
	if len(forms) != len(calls) {
		t.Fatalf("captured %d requests, want %d", len(forms), len(calls))
	}
	for i, call := range calls {
		form := forms[i]
		assert.Equal(t, "UpdateDataStorage", form.Get("Action"))
		assert.Equal(t, "cn-hangzhou", form.Get("RegionId"))
		assert.Equal(t, "zh", form.Get("Lang"))
		assert.Equal(t, fmt.Sprintf("%t", call.enabled), form.Get("MultiAccountDeliveryEnabled"))
		assert.Equal(t, fmt.Sprintf("%d", call.version), form.Get("ConfigurationVersion"))
		assert.Equal(t, call.project, form.Get("TargetProject"))
		_, regionSent := form["DataStorageRegionId"]
		_, legacyStatusSent := form["DeliveryStatus"]
		assert.False(t, regionSent, "DataStorageRegionId must be absent, not present-empty")
		assert.False(t, legacyStatusSent, "DeliveryStatus must be absent, not present-empty")
	}
	assert.NotEqual(t, forms[0].Get("ConfigurationVersion"), forms[1].Get("ConfigurationVersion"))
	assert.NotEqual(t, forms[0].Get("TargetProject"), forms[1].Get("TargetProject"))
}

func TestUnitThreatDetectionDataStorageCancelsInflightRPC(t *testing.T) {
	started := make(chan struct{})
	cancelled := make(chan struct{})
	var startedOnce, cancelledOnce sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("reading cancellation fixture body: %v", err)
			return
		}
		startedOnce.Do(func() { close(started) })
		<-r.Context().Done()
		cancelledOnce.Do(func() { close(cancelled) })
	}))
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})

	endpoint := strings.TrimPrefix(server.URL, "http://")
	client := newDataStorageWireClient(t)
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- dataStorageUpdateMultiAccountWithEndpoint(ctx, client, endpoint, "cn-hangzhou", true, 41, "project-a", time.Now().Add(10*time.Second))
	}()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("the RPC did not reach the test server")
	}
	cancel()
	select {
	case err := <-errCh:
		assert.ErrorIs(t, err, context.Canceled)
	case <-time.After(5 * time.Second):
		t.Fatal("cancelling the operation did not interrupt the in-flight RPC")
	}
	select {
	case <-cancelled:
	case <-time.After(5 * time.Second):
		t.Fatal("the HTTP request context was not cancelled")
	}
}

func TestUnitThreatDetectionDataStorageWaitersPreserveNotFound(t *testing.T) {
	reads := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing waiter not-found request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if r.Form.Get("Action") != dataStorageGetAction {
			t.Errorf("unexpected waiter Action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		reads++
		writeDataStorageNotFound(t, w)
	}))
	t.Cleanup(server.Close)
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(server.URL, "http://") }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })
	wireClient := newDataStorageWireClient(t)

	for _, testCase := range []struct {
		name string
		wait func() error
	}{
		{
			name: "region",
			wait: func() error {
				_, err := dataStorageWaitForRegion(context.Background(), wireClient, "cn-hangzhou", "cn-shanghai", time.Now().Add(1200*time.Millisecond))
				return err
			},
		},
		{
			name: "multi_account",
			wait: func() error {
				_, err := dataStorageWaitForMultiAccount(context.Background(), wireClient, "cn-hangzhou", true, time.Now().Add(1200*time.Millisecond))
				return err
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			readsBefore := reads
			err := testCase.wait()
			if err == nil || !strings.Contains(err.Error(), dataStorageNotFound) {
				t.Fatalf("waiter error = %v, want %s", err, dataStorageNotFound)
			}
			if strings.Contains(err.Error(), "timeout while waiting") {
				t.Fatalf("NotFound was hidden by a generic wait timeout: %v", err)
			}
			if got := reads - readsBefore; got != 1 {
				t.Fatalf("waiter NotFound reads = %d, want 1", got)
			}
		})
	}
}

func writeDataStorageNotFound(t *testing.T, w http.ResponseWriter) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"Code": "InvalidDataStorage.NotFound", "Message": "The log storage configuration does not exist",
	}); err != nil {
		t.Errorf("encoding not-found fixture: %v", err)
	}
}

func newDataStorageWireClient(t *testing.T) *client.AliyunClient {
	t.Helper()
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	wireClient, err := client.NewClient(&clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: new(sync.Map), SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return wireClient
}

func TestUnitThreatDetectionDataStorageRetriesOnlyOperationInProgress(t *testing.T) {
	policy := dataStorageWritePolicy()
	for _, tc := range []struct {
		name string
		err  error
		want helper.RetryErrorClass
	}{
		{
			name: "operation in progress",
			err:  errors.New("code: 403, Another request is processing. Please try again later."),
			want: helper.RetryClassCustom,
		},
		{
			name: "wrapped operation in progress",
			err:  fmt.Errorf("update failed: %w", errors.New("Another request is processing. Please try again later.")),
			want: helper.RetryClassCustom,
		},
		{
			name: "unrelated forbidden",
			err:  errors.New("code: 403, Forbidden"),
			want: helper.RetryClassNonRetryable,
		},
		{
			name: "similar business error",
			err:  errors.New("Another request is still processing"),
			want: helper.RetryClassNonRetryable,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, helper.ClassifyRetryError(tc.err, policy.ExtraRetryable))
		})
	}
}

func TestUnitThreatDetectionDataStorageDetectsDeliveryConfigurationConflicts(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{name: "coded conflict", err: errors.New("OperationDenied.CentralizedDeliveryConfigChanged"), want: true},
		{name: "returned conflict message", err: errors.New("code: 403, Configuration or target project changed. Reload before saving."), want: true},
		{name: "wrapped conflict message", err: fmt.Errorf("update: %w", errors.New("Configuration or target project changed. Reload before saving.")), want: true},
		{name: "contract invalid parameter", err: errors.New("code: 400, InvalidParameter, version_current"), want: true},
		{name: "unrelated invalid parameter", err: errors.New("code: 400, InvalidParameter, Lang is invalid"), want: false},
		{name: "processing conflict", err: errors.New("Another request is processing. Please try again later."), want: false},
		{name: "unrelated forbidden", err: errors.New("code: 403, Forbidden"), want: false},
		{name: "nil", err: nil, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, dataStorageDeliveryConfigurationChanged(tc.err))
		})
	}
}

func TestUnitThreatDetectionDataStorageRefreshesInvalidParameterVersionConflict(t *testing.T) {
	readCount := 0
	writeForms := make([]url.Values, 0, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing version-conflict request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case dataStorageGetAction:
			readCount++
			version := int64(42)
			enabled := false
			targetProject := "project-after-refresh"
			if readCount == 1 {
				version = 41
				targetProject = "project-before-refresh"
			} else if readCount >= 3 {
				version = 43
				enabled = true
			}
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{
				"DataStorageRegionId": "cn-shanghai",
				"DeliverySettings": map[string]interface{}{
					"Enabled": enabled, "ConfigurationVersion": version,
					"TargetProject": targetProject, "TargetRegion": "cn-shanghai",
				},
			}}); err != nil {
				t.Errorf("encoding version-conflict read: %v", err)
			}
		case dataStorageUpdateAction:
			writeForms = append(writeForms, r.Form)
			if len(writeForms) == 1 {
				w.WriteHeader(http.StatusBadRequest)
				if err := json.NewEncoder(w).Encode(map[string]interface{}{
					"Code": "InvalidParameter", "Message": "ConfigurationVersion does not match version_current",
				}); err != nil {
					t.Errorf("encoding version-conflict error: %v", err)
				}
				return
			}
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "version-refreshed"}); err != nil {
				t.Errorf("encoding refreshed write: %v", err)
			}
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	}))
	t.Cleanup(server.Close)
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(server.URL, "http://") }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })

	object, err := dataStorageSetMultiAccount(context.Background(), newDataStorageWireClient(t), "cn-hangzhou", true, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatalf("refreshing the version conflict: %v", err)
	}
	if len(writeForms) != 2 {
		t.Fatalf("captured %d writes, want 2", len(writeForms))
	}
	assert.Equal(t, "41", writeForms[0].Get("ConfigurationVersion"))
	assert.Equal(t, "42", writeForms[1].Get("ConfigurationVersion"))
	assert.Equal(t, "project-before-refresh", writeForms[0].Get("TargetProject"))
	assert.Equal(t, "project-after-refresh", writeForms[1].Get("TargetProject"))
	assert.True(t, dataStorageParseDeliverySettings(object).Enabled)
}

func TestUnitThreatDetectionDataStorageCreateWriteErrorPreservesIdentity(t *testing.T) {
	ctx := context.Background()
	r := &dataStorageResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema type is %T", schemaResp.Schema.Type().TerraformType(ctx))
	}
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	raw := tftypes.NewValue(objectType, values)
	plan := tfsdk.Plan{Schema: schemaResp.Schema, Raw: raw}
	var tracked dataStorageResourceModel
	if diags := plan.Get(ctx, &tracked); diags.HasError() {
		t.Fatalf("reading the plan: %v", diags)
	}
	tracked.Id = types.StringValue("cn-hangzhou")
	tracked.DataStorageRegionId = types.StringValue("cn-shanghai")
	tracked.LogProject = types.StringNull()
	tracked.MultiAccountDeliveryEnabled = types.BoolNull()
	tracked.ConfigurationVersion = types.Int64Null()
	tracked.TargetProject = types.StringNull()
	tracked.DeliveryStatus = types.StringNull()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: raw}}

	dataStorageCreateWriteError(ctx, resp, tracked, errors.New("write response lost"))

	if !resp.Diagnostics.HasError() {
		t.Fatal("Create write error did not return an error diagnostic")
	}
	var got dataStorageResourceModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("reading the preserved state: %v", diags)
	}
	assert.Equal(t, "cn-hangzhou", got.Id.ValueString())
	assert.Equal(t, "cn-shanghai", got.DataStorageRegionId.ValueString())
	assert.False(t, got.Id.IsUnknown())
	assert.False(t, got.MultiAccountDeliveryEnabled.IsUnknown())
	assert.Equal(t, tracked.Timeouts, got.Timeouts)
}

type dataStorageCountingResource struct {
	fwresource.ResourceWithConfigure
	creates *int
	deletes *int
}

func (r *dataStorageCountingResource) ModifyPlan(ctx context.Context, req fwresource.ModifyPlanRequest, resp *fwresource.ModifyPlanResponse) {
	if modifier, ok := r.ResourceWithConfigure.(fwresource.ResourceWithModifyPlan); ok {
		modifier.ModifyPlan(ctx, req, resp)
	}
}

func (r *dataStorageCountingResource) Create(ctx context.Context, req fwresource.CreateRequest, resp *fwresource.CreateResponse) {
	(*r.creates)++
	r.ResourceWithConfigure.Create(ctx, req, resp)
}

func (r *dataStorageCountingResource) Delete(ctx context.Context, req fwresource.DeleteRequest, resp *fwresource.DeleteResponse) {
	(*r.deletes)++
	r.ResourceWithConfigure.Delete(ctx, req, resp)
}

type dataStorageProtocolProvider struct {
	client  *client.AliyunClient
	creates *int
	deletes *int
}

func (p *dataStorageProtocolProvider) Metadata(_ context.Context, _ fwprovider.MetadataRequest, resp *fwprovider.MetadataResponse) {
	resp.TypeName = "alicloud"
}

func (p *dataStorageProtocolProvider) Schema(_ context.Context, _ fwprovider.SchemaRequest, resp *fwprovider.SchemaResponse) {
	resp.Schema = providerschema.Schema{Attributes: map[string]providerschema.Attribute{
		"region": providerschema.StringAttribute{Optional: true},
	}}
}

func (p *dataStorageProtocolProvider) Configure(_ context.Context, _ fwprovider.ConfigureRequest, resp *fwprovider.ConfigureResponse) {
	resp.ResourceData = p.client
	resp.DataSourceData = p.client
}

func (p *dataStorageProtocolProvider) Resources(context.Context) []func() fwresource.Resource {
	if p.creates != nil && p.deletes != nil {
		return []func() fwresource.Resource{func() fwresource.Resource {
			return &dataStorageCountingResource{ResourceWithConfigure: NewDataStorageResource().(fwresource.ResourceWithConfigure), creates: p.creates, deletes: p.deletes}
		}}
	}
	return []func() fwresource.Resource{NewDataStorageResource}
}

func (p *dataStorageProtocolProvider) DataSources(context.Context) []func() fwdatasource.DataSource {
	return nil
}

func dataStorageProtocolRequireNoError(t *testing.T, operation string, diagnostics []*tfprotov5.Diagnostic) {
	t.Helper()
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("%s: %s: %s", operation, diagnostic.Summary, diagnostic.Detail)
		}
	}
}

func newDataStorageProtocolServer(t *testing.T, wireClient *client.AliyunClient) tfprotov5.ProviderServer {
	t.Helper()
	server := providerserver.NewProtocol5(&dataStorageProtocolProvider{client: wireClient})()
	providerType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"region": tftypes.String}}
	config, err := tfprotov5.NewDynamicValue(providerType, tftypes.NewValue(providerType, map[string]tftypes.Value{
		"region": tftypes.NewValue(tftypes.String, "cn-hangzhou"),
	}))
	if err != nil {
		t.Fatalf("encoding provider configuration: %v", err)
	}
	resp, err := server.ConfigureProvider(context.Background(), &tfprotov5.ConfigureProviderRequest{Config: &config})
	if err != nil {
		t.Fatalf("ConfigureProvider: %v", err)
	}
	dataStorageProtocolRequireNoError(t, "ConfigureProvider", resp.Diagnostics)
	return server
}

func testDataStorageProtocolUpdatePlanConsistency(
	t *testing.T,
	providerServer tfprotov5.ProviderServer,
	priorOverrides, configOverrides map[string]tftypes.Value,
	plannedUnknown []string,
	plannedKnown, finalKnown map[string]tftypes.Value,
) {
	t.Helper()
	ctx := context.Background()
	var schemaResp fwresource.SchemaResponse
	NewDataStorageResource().Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building update protocol schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("update protocol schema type is %T", schemaResp.Schema.Type().TerraformType(ctx))
	}
	nullValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		nullValues[name] = tftypes.NewValue(attributeType, nil)
	}
	clone := func(values map[string]tftypes.Value) map[string]tftypes.Value {
		cloned := make(map[string]tftypes.Value, len(values))
		for name, value := range values {
			cloned[name] = value
		}
		return cloned
	}
	applyOverrides := func(values, overrides map[string]tftypes.Value) {
		for name, value := range overrides {
			values[name] = value
		}
	}
	priorValues := clone(nullValues)
	applyOverrides(priorValues, priorOverrides)
	proposedValues := clone(priorValues)
	applyOverrides(proposedValues, configOverrides)
	configValues := clone(nullValues)
	applyOverrides(configValues, configOverrides)
	timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("update protocol timeouts type is %T", objectType.AttributeTypes["timeouts"])
	}
	timeoutValues := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for name, attributeType := range timeoutsType.AttributeTypes {
		timeoutValues[name] = tftypes.NewValue(attributeType, nil)
	}
	timeoutValues["update"] = tftypes.NewValue(tftypes.String, "30m")
	timeoutValue := tftypes.NewValue(timeoutsType, timeoutValues)
	proposedValues["timeouts"] = timeoutValue
	configValues["timeouts"] = timeoutValue

	priorState, err := tfprotov5.NewDynamicValue(objectType, tftypes.NewValue(objectType, priorValues))
	if err != nil {
		t.Fatalf("encoding update prior state: %v", err)
	}
	proposedState, err := tfprotov5.NewDynamicValue(objectType, tftypes.NewValue(objectType, proposedValues))
	if err != nil {
		t.Fatalf("encoding update proposed state: %v", err)
	}
	config, err := tfprotov5.NewDynamicValue(objectType, tftypes.NewValue(objectType, configValues))
	if err != nil {
		t.Fatalf("encoding update configuration: %v", err)
	}
	planRequest := &tfprotov5.PlanResourceChangeRequest{
		TypeName: dataStorageTypeName, PriorState: &priorState, ProposedNewState: &proposedState, Config: &config,
	}
	firstPlan, err := providerServer.PlanResourceChange(ctx, planRequest)
	if err != nil {
		t.Fatalf("first update PlanResourceChange: %v", err)
	}
	dataStorageProtocolRequireNoError(t, "first update PlanResourceChange", firstPlan.Diagnostics)
	secondPlan, err := providerServer.PlanResourceChange(ctx, planRequest)
	if err != nil {
		t.Fatalf("second update PlanResourceChange: %v", err)
	}
	dataStorageProtocolRequireNoError(t, "second update PlanResourceChange", secondPlan.Diagnostics)
	firstValue, err := firstPlan.PlannedState.Unmarshal(objectType)
	if err != nil {
		t.Fatalf("decoding first update plan: %v", err)
	}
	secondValue, err := secondPlan.PlannedState.Unmarshal(objectType)
	if err != nil {
		t.Fatalf("decoding second update plan: %v", err)
	}
	if !secondValue.Equal(firstValue) {
		t.Fatal("the apply-time update plan differs from the first planned state")
	}
	var plannedAttributes map[string]tftypes.Value
	if err := firstValue.As(&plannedAttributes); err != nil {
		t.Fatalf("decoding first update plan attributes: %v", err)
	}
	for _, name := range plannedUnknown {
		value := plannedAttributes[name]
		if value.IsKnown() || value.IsNull() {
			t.Errorf("planned %s = %s, want unknown", name, value.String())
		}
	}
	for name, want := range plannedKnown {
		if got := plannedAttributes[name]; !got.Equal(want) {
			t.Errorf("planned %s = %s, want %s", name, got.String(), want.String())
		}
	}

	applied, err := providerServer.ApplyResourceChange(ctx, &tfprotov5.ApplyResourceChangeRequest{
		TypeName: dataStorageTypeName, PriorState: &priorState, PlannedState: firstPlan.PlannedState,
		Config: &config, PlannedPrivate: firstPlan.PlannedPrivate,
	})
	if err != nil {
		t.Fatalf("update ApplyResourceChange: %v", err)
	}
	dataStorageProtocolRequireNoError(t, "update ApplyResourceChange", applied.Diagnostics)
	if applied.NewState == nil {
		t.Fatal("update ApplyResourceChange returned no state")
	}
	appliedValue, err := applied.NewState.Unmarshal(objectType)
	if err != nil {
		t.Fatalf("decoding update applied state: %v", err)
	}
	var appliedAttributes map[string]tftypes.Value
	if err := appliedValue.As(&appliedAttributes); err != nil {
		t.Fatalf("decoding update applied attributes: %v", err)
	}
	for name, want := range finalKnown {
		if got := appliedAttributes[name]; !got.Equal(want) {
			t.Errorf("applied %s = %s, want %s", name, got.String(), want.String())
		}
	}

	nextPlan, err := providerServer.PlanResourceChange(ctx, &tfprotov5.PlanResourceChangeRequest{
		TypeName: dataStorageTypeName, PriorState: applied.NewState, ProposedNewState: applied.NewState, Config: &config,
	})
	if err != nil {
		t.Fatalf("post-update PlanResourceChange: %v", err)
	}
	dataStorageProtocolRequireNoError(t, "post-update PlanResourceChange", nextPlan.Diagnostics)
	nextValue, err := nextPlan.PlannedState.Unmarshal(objectType)
	if err != nil {
		t.Fatalf("decoding post-update plan: %v", err)
	}
	if !nextValue.Equal(appliedValue) {
		t.Fatal("the applied update still has a non-empty subsequent plan")
	}
}

func TestUnitThreatDetectionDataStorageProtocolUpdateUnreadableSettingsBecomeReadable(t *testing.T) {
	reads, writes := 0, 0
	wireServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing readable-settings request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case dataStorageGetAction:
			reads++
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{
				"DataStorageRegionId": "cn-hangzhou",
				"DeliverySettings": map[string]interface{}{
					"Enabled": true, "ConfigurationVersion": int64(9), "TargetProject": "project-after-recovery",
				},
			}}); err != nil {
				t.Errorf("encoding readable-settings response: %v", err)
			}
		case dataStorageUpdateAction:
			writes++
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "unexpected-readable-settings-write"}); err != nil {
				t.Errorf("encoding readable-settings write: %v", err)
			}
		}
	}))
	t.Cleanup(wireServer.Close)
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(wireServer.URL, "http://") }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })

	testDataStorageProtocolUpdatePlanConsistency(
		t,
		newDataStorageProtocolServer(t, newDataStorageWireClient(t)),
		map[string]tftypes.Value{
			"id":                     tftypes.NewValue(tftypes.String, "cn-hangzhou"),
			"data_storage_region_id": tftypes.NewValue(tftypes.String, "cn-hangzhou"),
		},
		map[string]tftypes.Value{
			"data_storage_region_id": tftypes.NewValue(tftypes.String, "cn-hangzhou"),
		},
		[]string{"multi_account_delivery_enabled", "configuration_version", "target_project"},
		map[string]tftypes.Value{
			"data_storage_region_id": tftypes.NewValue(tftypes.String, "cn-hangzhou"),
		},
		map[string]tftypes.Value{
			"id":                             tftypes.NewValue(tftypes.String, "cn-hangzhou"),
			"data_storage_region_id":         tftypes.NewValue(tftypes.String, "cn-hangzhou"),
			"multi_account_delivery_enabled": tftypes.NewValue(tftypes.Bool, true),
			"configuration_version":          tftypes.NewValue(tftypes.Number, int64(9)),
			"target_project":                 tftypes.NewValue(tftypes.String, "project-after-recovery"),
		},
	)
	if reads != 1 || writes != 0 {
		t.Fatalf("readable-settings transition reads=%d writes=%d, want 1/0", reads, writes)
	}
}

func TestUnitThreatDetectionDataStorageProtocolUpdateUnpredictedRegionWrite(t *testing.T) {
	currentRegion := "cn-hangzhou"
	version := int64(86)
	targetProject := "project-before-region-write"
	reads, writes := 0, 0
	wireServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing unpredicted-region request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case dataStorageGetAction:
			reads++
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{
				"DataStorageRegionId": currentRegion,
				"DeliverySettings": map[string]interface{}{
					"Enabled": true, "ConfigurationVersion": version, "TargetProject": targetProject,
				},
			}}); err != nil {
				t.Errorf("encoding unpredicted-region response: %v", err)
			}
		case dataStorageUpdateAction:
			writes++
			currentRegion = r.Form.Get("DataStorageRegionId")
			version = 87
			targetProject = "project-after-region-write"
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "unpredicted-region-write"}); err != nil {
				t.Errorf("encoding unpredicted-region write: %v", err)
			}
		}
	}))
	t.Cleanup(wireServer.Close)
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(wireServer.URL, "http://") }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })

	testDataStorageProtocolUpdatePlanConsistency(
		t,
		newDataStorageProtocolServer(t, newDataStorageWireClient(t)),
		map[string]tftypes.Value{
			"id":                             tftypes.NewValue(tftypes.String, "cn-hangzhou"),
			"data_storage_region_id":         tftypes.NewValue(tftypes.String, "cn-shanghai"),
			"multi_account_delivery_enabled": tftypes.NewValue(tftypes.Bool, true),
			"configuration_version":          tftypes.NewValue(tftypes.Number, int64(86)),
			"target_project":                 tftypes.NewValue(tftypes.String, "project-before-region-write"),
		},
		map[string]tftypes.Value{
			"data_storage_region_id": tftypes.NewValue(tftypes.String, "cn-shanghai"),
		},
		[]string{"configuration_version", "target_project"},
		map[string]tftypes.Value{
			"data_storage_region_id":         tftypes.NewValue(tftypes.String, "cn-shanghai"),
			"multi_account_delivery_enabled": tftypes.NewValue(tftypes.Bool, true),
		},
		map[string]tftypes.Value{
			"id":                             tftypes.NewValue(tftypes.String, "cn-hangzhou"),
			"data_storage_region_id":         tftypes.NewValue(tftypes.String, "cn-shanghai"),
			"multi_account_delivery_enabled": tftypes.NewValue(tftypes.Bool, true),
			"configuration_version":          tftypes.NewValue(tftypes.Number, int64(87)),
			"target_project":                 tftypes.NewValue(tftypes.String, "project-after-region-write"),
		},
	)
	if reads != 2 || writes != 1 {
		t.Fatalf("unpredicted-region transition reads=%d writes=%d, want 2/1", reads, writes)
	}
}

func TestUnitThreatDetectionDataStorageProtocolCreateErrorState(t *testing.T) {
	ctx := context.Background()
	current := "cn-hangzhou"
	updates := 0
	wireServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing protocol fixture request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case dataStorageGetAction:
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{
				"DataStorageRegionId": current,
				"LogProject":          "aliyun-cloudsiem-data-" + current,
			}}); err != nil {
				t.Errorf("encoding read fixture: %v", err)
			}
		case dataStorageUpdateAction:
			updates++
			current = r.Form.Get("DataStorageRegionId")
			if _, err := w.Write([]byte("{")); err != nil {
				t.Errorf("writing malformed update fixture: %v", err)
			}
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	}))
	defer wireServer.Close()
	endpoint := strings.TrimPrefix(wireServer.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return endpoint }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })
	providerServer := newDataStorageProtocolServer(t, newDataStorageWireClient(t))

	var schemaResp fwresource.SchemaResponse
	NewDataStorageResource().Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building protocol schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema type is %T", schemaResp.Schema.Type().TerraformType(ctx))
	}
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	values["data_storage_region_id"] = tftypes.NewValue(tftypes.String, "cn-shanghai")
	config, err := tfprotov5.NewDynamicValue(objectType, tftypes.NewValue(objectType, values))
	if err != nil {
		t.Fatalf("encoding resource configuration: %v", err)
	}
	nullState, err := tfprotov5.NewDynamicValue(objectType, tftypes.NewValue(objectType, nil))
	if err != nil {
		t.Fatalf("encoding null state: %v", err)
	}
	plan, err := providerServer.PlanResourceChange(ctx, &tfprotov5.PlanResourceChangeRequest{
		TypeName: dataStorageTypeName, PriorState: &nullState, ProposedNewState: &config, Config: &config,
	})
	if err != nil {
		t.Fatalf("PlanResourceChange (create): %v", err)
	}
	dataStorageProtocolRequireNoError(t, "PlanResourceChange (create)", plan.Diagnostics)
	applied, err := providerServer.ApplyResourceChange(ctx, &tfprotov5.ApplyResourceChangeRequest{
		TypeName: dataStorageTypeName, PriorState: &nullState, PlannedState: plan.PlannedState,
		Config: &config, PlannedPrivate: plan.PlannedPrivate,
	})
	if err != nil {
		t.Fatalf("ApplyResourceChange (create): %v", err)
	}
	hasError := false
	for _, diagnostic := range applied.Diagnostics {
		hasError = hasError || diagnostic.Severity == tfprotov5.DiagnosticSeverityError
	}
	if !hasError {
		t.Fatal("the malformed update response did not produce an error diagnostic")
	}
	if applied.NewState == nil {
		t.Fatal("Create returned an error without state")
	}
	appliedValue, err := applied.NewState.Unmarshal(objectType)
	if err != nil {
		t.Fatalf("decoding Create state: %v", err)
	}
	var appliedAttrs map[string]tftypes.Value
	if err := appliedValue.As(&appliedAttrs); err != nil {
		t.Fatalf("decoding Create attributes: %v", err)
	}
	var id, region string
	if err := appliedAttrs["id"].As(&id); err != nil {
		t.Fatalf("reading Create ID: %v", err)
	}
	if err := appliedAttrs["data_storage_region_id"].As(&region); err != nil {
		t.Fatalf("reading Create region: %v", err)
	}
	if id != "cn-hangzhou" || region != "cn-shanghai" {
		t.Fatalf("Create state id=%q region=%q, want cn-hangzhou and cn-shanghai", id, region)
	}
	updatesAfterCreate := updates

	read, err := providerServer.ReadResource(ctx, &tfprotov5.ReadResourceRequest{TypeName: dataStorageTypeName, CurrentState: applied.NewState})
	if err != nil {
		t.Fatalf("ReadResource after Create error: %v", err)
	}
	dataStorageProtocolRequireNoError(t, "ReadResource after Create error", read.Diagnostics)
	if read.NewState == nil {
		t.Fatal("Read did not retain the recovered identity")
	}
	readValue, err := read.NewState.Unmarshal(objectType)
	if err != nil {
		t.Fatalf("decoding refreshed state: %v", err)
	}
	plannedAfterRead, err := providerServer.PlanResourceChange(ctx, &tfprotov5.PlanResourceChangeRequest{
		TypeName: dataStorageTypeName, PriorState: read.NewState, ProposedNewState: read.NewState, Config: &config,
	})
	if err != nil {
		t.Fatalf("PlanResourceChange after Create error: %v", err)
	}
	dataStorageProtocolRequireNoError(t, "PlanResourceChange after Create error", plannedAfterRead.Diagnostics)
	if len(plannedAfterRead.RequiresReplace) != 0 {
		t.Fatalf("recovered singleton requires replacement: %v", plannedAfterRead.RequiresReplace)
	}
	plannedValue, err := plannedAfterRead.PlannedState.Unmarshal(objectType)
	if err != nil {
		t.Fatalf("decoding subsequent plan: %v", err)
	}
	if !plannedValue.Equal(readValue) {
		t.Fatal("the refreshed singleton still has a non-empty subsequent plan")
	}
	if updates != updatesAfterCreate {
		t.Fatalf("Read/Plan issued another region write: before=%d after=%d", updatesAfterCreate, updates)
	}
}

func TestUnitThreatDetectionDataStorageCoreCreateErrorRecovery(t *testing.T) {
	current := "cn-hangzhou"
	updates := 0
	wireServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing Core fixture request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case dataStorageGetAction:
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{
				"DataStorageRegionId": current,
				"LogProject":          "aliyun-cloudsiem-data-" + current,
			}}); err != nil {
				t.Errorf("encoding Core read fixture: %v", err)
			}
		case dataStorageUpdateAction:
			updates++
			current = r.Form.Get("DataStorageRegionId")
			if updates == 1 {
				if _, err := w.Write([]byte("{")); err != nil {
					t.Errorf("writing malformed Core update fixture: %v", err)
				}
				return
			}
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "core-recovery"}); err != nil {
				t.Errorf("encoding Core recovery fixture: %v", err)
			}
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	}))
	t.Cleanup(func() {
		wireServer.CloseClientConnections()
		wireServer.Close()
	})
	endpoint := strings.TrimPrefix(wireServer.URL, "http://")
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return endpoint }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })
	wireClient := newDataStorageWireClient(t)
	creates, deletes := 0, 0
	provider := &dataStorageProtocolProvider{client: wireClient, creates: &creates, deletes: &deletes}
	config := `
provider "alicloud" {
  region = "cn-hangzhou"
}
resource "alicloud_threat_detection_data_storage" "default" {
  data_storage_region_id = "cn-shanghai"
}
`
	address := "alicloud_threat_detection_data_storage.default"
	terraformPath, err := exec.LookPath("terraform")
	if err != nil {
		terraformPath = "/code/terraform-cli/1.17.2/terraform"
	}
	if _, err := os.Stat(terraformPath); err != nil {
		t.Skipf("Terraform CLI is unavailable in this unit-test runner; the Provider Run quick job executes the Core recovery scenario: %v", err)
	}
	t.Setenv("TF_ACC_TERRAFORM_PATH", terraformPath)
	testresource.Test(t, testresource.TestCase{
		IsUnitTest: true,
		ProtoV5ProviderFactories: map[string]func() (tfprotov5.ProviderServer, error){
			"alicloud": func() (tfprotov5.ProviderServer, error) {
				return providerserver.NewProtocol5(provider)(), nil
			},
		},
		Steps: []testresource.TestStep{
			{
				Config:      config,
				ExpectError: regexp.MustCompile("calling UpdateDataStorage"),
			},
			{
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				RefreshPlanChecks: testresource.RefreshPlanChecks{
					PostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(address, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: func(state *terraform.State) error {
					rs, ok := state.RootModule().Resources[address]
					if !ok || rs.Primary == nil {
						return fmt.Errorf("Create error state is absent")
					}
					if rs.Primary.ID != "cn-hangzhou" {
						return fmt.Errorf("Create error ID=%q, want cn-hangzhou", rs.Primary.ID)
					}
					if !rs.Primary.Tainted {
						return fmt.Errorf("Create error resource is not tainted")
					}
					return nil
				},
			},
			{
				Config: config,
				Check: testresource.ComposeTestCheckFunc(
					testresource.TestCheckResourceAttr(address, "id", "cn-hangzhou"),
					testresource.TestCheckResourceAttr(address, "data_storage_region_id", "cn-shanghai"),
					func(state *terraform.State) error {
						rs := state.RootModule().Resources[address]
						if rs == nil || rs.Primary == nil || rs.Primary.Tainted {
							return fmt.Errorf("recovery Apply did not produce an untainted resource state")
						}
						if creates != 2 || deletes != 1 || updates != 1 {
							return fmt.Errorf("recovery lifecycle creates=%d deletes=%d updates=%d, want 2/1/1", creates, deletes, updates)
						}
						return nil
					},
				),
			},
		},
	})

	ctx := context.Background()
	directCreates, directDeletes := 0, 0
	direct := &dataStorageCountingResource{
		ResourceWithConfigure: NewDataStorageResource().(fwresource.ResourceWithConfigure),
		creates:               &directCreates,
		deletes:               &directDeletes,
	}
	configureResp := &fwresource.ConfigureResponse{}
	direct.Configure(ctx, fwresource.ConfigureRequest{ProviderData: &client.AliyunClient{}}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the direct forwarding fixture: %v", configureResp.Diagnostics)
	}
	modifyResp := &fwresource.ModifyPlanResponse{}
	direct.ModifyPlan(ctx, fwresource.ModifyPlanRequest{}, modifyResp)
	if modifyResp.Diagnostics.HasError() {
		t.Fatalf("forwarding ModifyPlan: %v", modifyResp.Diagnostics)
	}
	schemaResp := &fwresource.SchemaResponse{}
	direct.Schema(ctx, fwresource.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the direct forwarding schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("direct forwarding schema type is %T", schemaResp.Schema.Type().TerraformType(ctx))
	}
	nullValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		nullValues[name] = tftypes.NewValue(attributeType, nil)
	}
	createResp := &fwresource.CreateResponse{}
	direct.Create(ctx, fwresource.CreateRequest{
		Plan: tfsdk.Plan{
			Schema: schemaResp.Schema,
			Raw:    tftypes.NewValue(objectType, nullValues),
		},
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nullValues)},
	}, createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("direct Create forwarding did not reach the resource validation")
	}
	deleteResp := &fwresource.DeleteResponse{}
	direct.Delete(ctx, fwresource.DeleteRequest{}, deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("forwarding Delete: %v", deleteResp.Diagnostics)
	}
	if directCreates != 1 || directDeletes != 1 {
		t.Fatalf("direct forwarding creates=%d deletes=%d, want 1/1", directCreates, directDeletes)
	}
}

func TestUnitThreatDetectionDataStorageCreateWriteRejectionClassification(t *testing.T) {
	for _, testCase := range []struct {
		name    string
		status  int
		code    string
		message string
		want    bool
	}{
		{name: "business rejection", status: 400, code: "OperationDenied", message: "storage region change is denied", want: true},
		{name: "request timeout", status: 408, code: "RequestTimeout", message: "request timed out", want: false},
		{name: "throttling status", status: 429, code: "Throttling", message: "request was throttled", want: false},
		{name: "throttling code", status: 400, code: "Throttling.User", message: "request was throttled", want: false},
		{name: "server failure", status: 500, code: "InternalError", message: "response is not authoritative", want: false},
		{name: "processing conflict", status: 400, code: "OperationDenied", message: dataStorageAnotherRequestProcessing, want: false},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			body := fmt.Sprintf(`{"Code":%q,"Message":%q}`, testCase.code, testCase.message)
			err := sdkerrors.NewServerError(testCase.status, body, "")
			if got := dataStorageDefinitiveWriteRejection(err); got != testCase.want {
				t.Fatalf("definitive rejection = %t, want %t: %v", got, testCase.want, err)
			}
		})
	}
	for _, testCase := range []struct {
		name    string
		status  int
		code    string
		message string
		want    bool
	}{
		{name: "tea business rejection", status: 400, code: "OperationDenied", message: "storage region change is denied", want: true},
		{name: "tea request timeout", status: 408, code: "RequestTimeout", message: "request timed out", want: false},
		{name: "tea throttling", status: 429, code: "Throttling", message: "request was throttled", want: false},
		{name: "tea server failure", status: 500, code: "InternalError", message: "response is not authoritative", want: false},
		{name: "tea processing conflict", status: 400, code: "OperationDenied", message: dataStorageAnotherRequestProcessing, want: false},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			err := tea.NewSDKError(map[string]interface{}{
				"statusCode": testCase.status, "code": testCase.code, "message": testCase.message,
			})
			if got := dataStorageDefinitiveWriteRejection(err); got != testCase.want {
				t.Fatalf("tea definitive rejection = %t, want %t: %v", got, testCase.want, err)
			}
		})
	}
	unknownThenRejected := &dataStorageUnknownWriteError{error: tea.NewSDKError(map[string]interface{}{
		"statusCode": 400, "code": "OperationDenied", "message": "storage region change is denied",
	})}
	if dataStorageDefinitiveWriteRejection(unknownThenRejected) {
		t.Fatal("an earlier unknown write outcome was erased by a later definitive rejection")
	}
	wrappedThrottle := fmt.Errorf("wrapped: %w", sdkerrors.NewServerError(429, `{"Code":"Throttling","Message":"request was throttled"}`, ""))
	if dataStorageDefinitiveWriteRejection(wrappedThrottle) {
		t.Fatal("a wrapped throttling response was classified as a definitive rejection")
	}
	if dataStorageDefinitiveWriteRejection(errors.New("write response lost")) {
		t.Fatal("an unstructured transport/decode error was classified as a definitive rejection")
	}
	if dataStorageDefinitiveWriteRejection(nil) {
		t.Fatal("nil was classified as a definitive rejection")
	}
}

func TestUnitThreatDetectionDataStorageUpdateCancellationLateCompletion(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	finished := make(chan struct{})
	var startedOnce sync.Once
	var releaseOnce sync.Once
	updates := 0
	releaseWrite := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseWrite()
	wireServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing late-completion request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if r.Form.Get("Action") != dataStorageUpdateAction {
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
			return
		}
		updates++
		if updates == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Code": "InternalError", "Message": "early unknown outcome",
			}); err != nil {
				t.Errorf("encoding early unknown response: %v", err)
			}
			return
		}
		startedOnce.Do(func() { close(started) })
		<-release
		w.WriteHeader(http.StatusInternalServerError)
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"Code": "InternalError", "Message": "late unknown outcome",
		}); err != nil {
			t.Errorf("encoding late-completion response: %v", err)
		}
		close(finished)
	}))
	t.Cleanup(wireServer.Close)
	endpoint := strings.TrimPrefix(wireServer.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return endpoint }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	wireClient := newDataStorageWireClient(t)
	go func() {
		result <- dataStorageUpdate(ctx, wireClient, "cn-hangzhou", "cn-shanghai", time.Now().Add(time.Minute))
	}()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		releaseWrite()
		t.Fatal("the write did not reach the in-flight fixture")
	}
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancelled write error = %v, want context.Canceled", err)
		}
	case <-time.After(5 * time.Second):
		releaseWrite()
		t.Fatal("the write did not return after cancellation")
	}
	releaseWrite()
	select {
	case <-finished:
	case <-time.After(5 * time.Second):
		t.Fatal("the in-flight write did not complete after cancellation")
	}
	if updates != 2 {
		t.Fatalf("cancellation sequence updates=%d, want early unknown outcome and one in-flight retry", updates)
	}
}

func TestUnitThreatDetectionDataStorageProtocolCreateDefinitiveRejectionHasNoState(t *testing.T) {
	ctx := context.Background()
	current := "cn-hangzhou"
	updates := 0
	wireServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing rejection fixture request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case dataStorageGetAction:
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{
				"DataStorageRegionId": current,
				"LogProject":          "aliyun-cloudsiem-data-" + current,
			}}); err != nil {
				t.Errorf("encoding rejection read fixture: %v", err)
			}
		case dataStorageUpdateAction:
			updates++
			w.WriteHeader(http.StatusBadRequest)
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Code": "OperationDenied", "Message": "storage region change is denied",
			}); err != nil {
				t.Errorf("encoding rejection write fixture: %v", err)
			}
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	}))
	t.Cleanup(wireServer.Close)
	endpoint := strings.TrimPrefix(wireServer.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return endpoint }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })
	providerServer := newDataStorageProtocolServer(t, newDataStorageWireClient(t))

	var schemaResp fwresource.SchemaResponse
	NewDataStorageResource().Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building rejection protocol schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("rejection protocol schema type is %T", schemaResp.Schema.Type().TerraformType(ctx))
	}
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	values["data_storage_region_id"] = tftypes.NewValue(tftypes.String, "cn-shanghai")
	config, err := tfprotov5.NewDynamicValue(objectType, tftypes.NewValue(objectType, values))
	if err != nil {
		t.Fatalf("encoding rejection resource configuration: %v", err)
	}
	nullState, err := tfprotov5.NewDynamicValue(objectType, tftypes.NewValue(objectType, nil))
	if err != nil {
		t.Fatalf("encoding rejection null state: %v", err)
	}
	plan, err := providerServer.PlanResourceChange(ctx, &tfprotov5.PlanResourceChangeRequest{
		TypeName: dataStorageTypeName, PriorState: &nullState, ProposedNewState: &config, Config: &config,
	})
	if err != nil {
		t.Fatalf("PlanResourceChange (definitive rejection): %v", err)
	}
	dataStorageProtocolRequireNoError(t, "PlanResourceChange (definitive rejection)", plan.Diagnostics)
	applied, err := providerServer.ApplyResourceChange(ctx, &tfprotov5.ApplyResourceChangeRequest{
		TypeName: dataStorageTypeName, PriorState: &nullState, PlannedState: plan.PlannedState,
		Config: &config, PlannedPrivate: plan.PlannedPrivate,
	})
	if err != nil {
		t.Fatalf("ApplyResourceChange (definitive rejection): %v", err)
	}
	hasError := false
	for _, diagnostic := range applied.Diagnostics {
		hasError = hasError || diagnostic.Severity == tfprotov5.DiagnosticSeverityError
	}
	if !hasError {
		t.Fatal("the definitive rejection did not produce an error diagnostic")
	}
	if applied.NewState != nil {
		appliedValue, err := applied.NewState.Unmarshal(objectType)
		if err != nil {
			t.Fatalf("decoding rejected Create state: %v", err)
		}
		if !appliedValue.IsNull() {
			t.Fatalf("definitive rejection manufactured partial state: %s", appliedValue.String())
		}
	}
	if updates != 1 || current != "cn-hangzhou" {
		t.Fatalf("rejection updates=%d current=%q, want one rejected write and unchanged cn-hangzhou", updates, current)
	}
}

func TestUnitThreatDetectionDataStorageProtocolCreateRetryHistoryPreservesIdentity(t *testing.T) {
	ctx := context.Background()
	current := "cn-hangzhou"
	updates := 0
	wireServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing retry-history fixture request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case dataStorageGetAction:
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{
				"DataStorageRegionId": current,
				"LogProject":          "aliyun-cloudsiem-data-" + current,
			}}); err != nil {
				t.Errorf("encoding retry-history read fixture: %v", err)
			}
		case dataStorageUpdateAction:
			updates++
			if updates == 1 {
				current = r.Form.Get("DataStorageRegionId")
				w.WriteHeader(http.StatusInternalServerError)
				if err := json.NewEncoder(w).Encode(map[string]interface{}{
					"Code": "InternalError", "Message": "the accepted write response is not authoritative",
				}); err != nil {
					t.Errorf("encoding retry-history unknown outcome: %v", err)
				}
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Code": "OperationDenied", "Message": "the retry is definitively rejected",
			}); err != nil {
				t.Errorf("encoding retry-history rejection: %v", err)
			}
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	}))
	t.Cleanup(wireServer.Close)
	endpoint := strings.TrimPrefix(wireServer.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return endpoint }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })
	providerServer := newDataStorageProtocolServer(t, newDataStorageWireClient(t))

	var schemaResp fwresource.SchemaResponse
	NewDataStorageResource().Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building retry-history protocol schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("retry-history protocol schema type is %T", schemaResp.Schema.Type().TerraformType(ctx))
	}
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	values["data_storage_region_id"] = tftypes.NewValue(tftypes.String, "cn-shanghai")
	config, err := tfprotov5.NewDynamicValue(objectType, tftypes.NewValue(objectType, values))
	if err != nil {
		t.Fatalf("encoding retry-history configuration: %v", err)
	}
	nullState, err := tfprotov5.NewDynamicValue(objectType, tftypes.NewValue(objectType, nil))
	if err != nil {
		t.Fatalf("encoding retry-history null state: %v", err)
	}
	plan, err := providerServer.PlanResourceChange(ctx, &tfprotov5.PlanResourceChangeRequest{
		TypeName: dataStorageTypeName, PriorState: &nullState, ProposedNewState: &config, Config: &config,
	})
	if err != nil {
		t.Fatalf("PlanResourceChange (retry history): %v", err)
	}
	dataStorageProtocolRequireNoError(t, "PlanResourceChange (retry history)", plan.Diagnostics)
	applied, err := providerServer.ApplyResourceChange(ctx, &tfprotov5.ApplyResourceChangeRequest{
		TypeName: dataStorageTypeName, PriorState: &nullState, PlannedState: plan.PlannedState,
		Config: &config, PlannedPrivate: plan.PlannedPrivate,
	})
	if err != nil {
		t.Fatalf("ApplyResourceChange (retry history): %v", err)
	}
	hasError := false
	for _, diagnostic := range applied.Diagnostics {
		hasError = hasError || diagnostic.Severity == tfprotov5.DiagnosticSeverityError
	}
	if !hasError {
		t.Fatal("the final retry rejection did not produce an error diagnostic")
	}
	if applied.NewState == nil {
		t.Fatal("an earlier unknown outcome lost the singleton state after a later rejection")
	}
	appliedValue, err := applied.NewState.Unmarshal(objectType)
	if err != nil {
		t.Fatalf("decoding retry-history state: %v", err)
	}
	if appliedValue.IsNull() {
		t.Fatal("an earlier unknown outcome produced null state after a later rejection")
	}
	var appliedAttrs map[string]tftypes.Value
	if err := appliedValue.As(&appliedAttrs); err != nil {
		t.Fatalf("decoding retry-history attributes: %v", err)
	}
	var id, region string
	if err := appliedAttrs["id"].As(&id); err != nil {
		t.Fatalf("reading retry-history ID: %v", err)
	}
	if err := appliedAttrs["data_storage_region_id"].As(&region); err != nil {
		t.Fatalf("reading retry-history region: %v", err)
	}
	if id != "cn-hangzhou" || region != "cn-shanghai" || updates != 2 || current != "cn-shanghai" {
		t.Fatalf("retry history id=%q region=%q updates=%d current=%q, want preserved identity and accepted target region", id, region, updates, current)
	}
}

func TestUnitThreatDetectionDataStorageCoreCreateDefinitiveRejectionRetriesWithoutTaint(t *testing.T) {
	current := "cn-hangzhou"
	updates := 0
	wireServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing Core rejection fixture request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case dataStorageGetAction:
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{
				"DataStorageRegionId": current,
				"LogProject":          "aliyun-cloudsiem-data-" + current,
			}}); err != nil {
				t.Errorf("encoding Core rejection read fixture: %v", err)
			}
		case dataStorageUpdateAction:
			updates++
			if updates == 1 {
				w.WriteHeader(http.StatusBadRequest)
				if err := json.NewEncoder(w).Encode(map[string]interface{}{
					"Code": "OperationDenied", "Message": "storage region change is denied",
				}); err != nil {
					t.Errorf("encoding Core rejection write fixture: %v", err)
				}
				return
			}
			current = r.Form.Get("DataStorageRegionId")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "core-rejection-retry"}); err != nil {
				t.Errorf("encoding Core rejection retry fixture: %v", err)
			}
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	}))
	t.Cleanup(func() {
		wireServer.CloseClientConnections()
		wireServer.Close()
	})
	endpoint := strings.TrimPrefix(wireServer.URL, "http://")
	previousEndpoint := dataStorageEndpoint
	dataStorageEndpoint = func(*client.AliyunClient) string { return endpoint }
	t.Cleanup(func() { dataStorageEndpoint = previousEndpoint })
	wireClient := newDataStorageWireClient(t)
	creates, deletes := 0, 0
	provider := &dataStorageProtocolProvider{client: wireClient, creates: &creates, deletes: &deletes}
	config := `
provider "alicloud" {
  region = "cn-hangzhou"
}
resource "alicloud_threat_detection_data_storage" "default" {
  data_storage_region_id = "cn-shanghai"
}
`
	address := "alicloud_threat_detection_data_storage.default"
	terraformPath, err := exec.LookPath("terraform")
	if err != nil {
		terraformPath = "/code/terraform-cli/1.17.2/terraform"
	}
	if _, err := os.Stat(terraformPath); err != nil {
		t.Skipf("Terraform CLI is unavailable in this unit-test runner; the Provider Run quick job executes the Core rejection scenario: %v", err)
	}
	t.Setenv("TF_ACC_TERRAFORM_PATH", terraformPath)
	testresource.Test(t, testresource.TestCase{
		IsUnitTest: true,
		ProtoV5ProviderFactories: map[string]func() (tfprotov5.ProviderServer, error){
			"alicloud": func() (tfprotov5.ProviderServer, error) {
				return providerserver.NewProtocol5(provider)(), nil
			},
		},
		Steps: []testresource.TestStep{
			{
				Config:      config,
				ExpectError: regexp.MustCompile("calling UpdateDataStorage"),
			},
			{
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				RefreshPlanChecks: testresource.RefreshPlanChecks{
					PostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(address, plancheck.ResourceActionCreate),
					},
				},
				Check: func(state *terraform.State) error {
					if root := state.RootModule(); root != nil {
						if rs := root.Resources[address]; rs != nil && rs.Primary != nil {
							return fmt.Errorf("definitive rejection left state id=%q tainted=%t", rs.Primary.ID, rs.Primary.Tainted)
						}
					}
					return nil
				},
			},
			{
				Config: config,
				Check: testresource.ComposeTestCheckFunc(
					testresource.TestCheckResourceAttr(address, "id", "cn-hangzhou"),
					testresource.TestCheckResourceAttr(address, "data_storage_region_id", "cn-shanghai"),
					func(state *terraform.State) error {
						rs := state.RootModule().Resources[address]
						if rs == nil || rs.Primary == nil || rs.Primary.Tainted {
							return fmt.Errorf("ordinary Create retry did not produce an untainted resource state")
						}
						if creates != 2 || deletes != 0 || updates != 2 {
							return fmt.Errorf("rejection retry lifecycle creates=%d deletes=%d updates=%d, want 2/0/2", creates, deletes, updates)
						}
						return nil
					},
				),
			},
		},
	})
}

func TestUnitThreatDetectionDataStorageUpdateUsesPlannedTimeouts(t *testing.T) {
	ctx := context.Background()
	r := &dataStorageResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema type is %T", schemaResp.Schema.Type().TerraformType(ctx))
	}
	nullValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		nullValues[name] = tftypes.NewValue(attributeType, nil)
	}
	nullRaw := tftypes.NewValue(objectType, nullValues)
	state := tfsdk.State{Schema: schemaResp.Schema, Raw: nullRaw}
	var prior dataStorageResourceModel
	if diags := state.Get(ctx, &prior); diags.HasError() {
		t.Fatalf("reading the prior state: %v", diags)
	}
	prior.LogProject = types.StringValue("prior-project")
	prior.MultiAccountDeliveryEnabled = types.BoolValue(true)

	timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts type is %T", objectType.AttributeTypes["timeouts"])
	}
	timeoutValues := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for name, attributeType := range timeoutsType.AttributeTypes {
		timeoutValues[name] = tftypes.NewValue(attributeType, nil)
	}
	timeoutValues["update"] = tftypes.NewValue(tftypes.String, "30m")
	planValues := make(map[string]tftypes.Value, len(nullValues))
	for name, value := range nullValues {
		planValues[name] = value
	}
	planValues["timeouts"] = tftypes.NewValue(timeoutsType, timeoutValues)
	plan := tfsdk.Plan{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, planValues)}
	var planned dataStorageResourceModel
	if diags := plan.Get(ctx, &planned); diags.HasError() {
		t.Fatalf("reading the plan: %v", diags)
	}

	tracked := dataStorageUpdateTrackedModel(planned, prior, "cn-hangzhou", "cn-shanghai")
	assert.Equal(t, planned.Timeouts, tracked.Timeouts)
	assert.NotEqual(t, prior.Timeouts, tracked.Timeouts)
	assert.Equal(t, "prior-project", tracked.LogProject.ValueString())
	assert.True(t, tracked.MultiAccountDeliveryEnabled.ValueBool())
	updateTimeout, diags := tracked.Timeouts.Update(ctx, dataStorageOperationTimeout)
	if diags.HasError() {
		t.Fatalf("reading the update timeout: %v", diags)
	}
	assert.Equal(t, 30*time.Minute, updateTimeout)

	planned.MultiAccountDeliveryEnabled = types.BoolValue(false)
	tracked = dataStorageUpdateTrackedModel(planned, prior, "cn-hangzhou", "cn-shanghai")
	assert.False(t, tracked.MultiAccountDeliveryEnabled.ValueBool())
	assert.Equal(t, planned.Timeouts, tracked.Timeouts)
}

func TestUnitThreatDetectionDataStorageExpiredBudgetDoesNotReset(t *testing.T) {
	_, err := dataStorageGetWithin(context.Background(), nil, "cn-hangzhou", 0)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}
