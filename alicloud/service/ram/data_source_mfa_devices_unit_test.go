package ram

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// TestUnitMFADevicesDataSourcePreservesConfiguredIds proves that an explicitly
// configured ids list is kept in state as configured while an omitted ids list
// is filled with the matched serial numbers.
func TestUnitMFADevicesDataSourcePreservesConfiguredIds(t *testing.T) {
	const serialA = "acs:ram::1234567890:mfa/device-a"
	const serialB = "acs:ram::1234567890:mfa/device-b"
	ctx := context.Background()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if r.Form.Get("Action") != mfaDeviceListAction {
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"RequestId":"req-list","IsTruncated":false,"VirtualMFADevices":{"VirtualMFADevice":[{"SerialNumber":"` + serialA + `"},{"SerialNumber":"` + serialB + `"}]}}`))
	}))
	t.Cleanup(server.Close)
	client := newMFADevicesDataSourceRPCTestClient(t, server.URL)

	cases := []struct {
		name        string
		ids         *[]string
		wantIds     []string
		wantDevices int
	}{
		{
			name:        "omitted ids lists matched serials",
			ids:         nil,
			wantIds:     []string{serialA, serialB},
			wantDevices: 2,
		},
		{
			name:        "explicit empty ids matches no devices",
			ids:         &[]string{},
			wantIds:     []string{},
			wantDevices: 0,
		},
		{
			name:        "explicit ids keep configured values and order",
			ids:         &[]string{serialB, "acs:ram::1234567890:mfa/missing"},
			wantIds:     []string{serialB, "acs:ram::1234567890:mfa/missing"},
			wantDevices: 1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ds := NewMfaDevicesDataSource()
			configurable, ok := ds.(fwdatasource.DataSourceWithConfigure)
			if !ok {
				t.Fatalf("%T does not implement datasource.DataSourceWithConfigure", ds)
			}
			var configureResp fwdatasource.ConfigureResponse
			configurable.Configure(ctx, fwdatasource.ConfigureRequest{ProviderData: client}, &configureResp)
			if configureResp.Diagnostics.HasError() {
				t.Fatalf("configure data source: %v", configureResp.Diagnostics)
			}
			var schemaResp fwdatasource.SchemaResponse
			ds.Schema(ctx, fwdatasource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("build schema: %v", schemaResp.Diagnostics)
			}
			objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
			if !ok {
				t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
			}
			config := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
			for name, attributeType := range objectType.AttributeTypes {
				config[name] = tftypes.NewValue(attributeType, nil)
			}
			if tc.ids != nil {
				values := make([]tftypes.Value, 0, len(*tc.ids))
				for _, id := range *tc.ids {
					values = append(values, tftypes.NewValue(tftypes.String, id))
				}
				config["ids"] = tftypes.NewValue(objectType.AttributeTypes["ids"], values)
			}
			resp := &fwdatasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
			ds.Read(ctx, fwdatasource.ReadRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, config)}}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Read diagnostics: %v", resp.Diagnostics)
			}
			var actual mfaDevicesDataSourceModel
			if diags := resp.State.Get(ctx, &actual); diags.HasError() {
				t.Fatalf("read Write value: %v", diags)
			}
			var gotIds []string
			if diags := actual.Ids.ElementsAs(ctx, &gotIds, false); diags.HasError() {
				t.Fatalf("decode ids: %v", diags)
			}
			if len(gotIds) != len(tc.wantIds) {
				t.Fatalf("state ids = %v, want %v", gotIds, tc.wantIds)
			}
			for i := range tc.wantIds {
				if gotIds[i] != tc.wantIds[i] {
					t.Fatalf("state ids = %v, want %v", gotIds, tc.wantIds)
				}
			}
			if len(actual.MfaDevices) != tc.wantDevices {
				t.Fatalf("matched devices = %d, want %d", len(actual.MfaDevices), tc.wantDevices)
			}
			if actual.Id.IsNull() || actual.Id.ValueString() == "" {
				t.Fatal("state id is empty")
			}
		})
	}
}

// TestUnitMFADevicesDataSourceListEntryWithoutSerialIsError proves that a
// listed device entry without a usable SerialNumber fails the read instead of
// being silently dropped from the returned list.
func TestUnitMFADevicesDataSourceListEntryWithoutSerialIsError(t *testing.T) {
	const serialA = "acs:ram::1234567890:mfa/device-a"
	ctx := context.Background()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if r.Form.Get("Action") != mfaDeviceListAction {
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"RequestId":"req-list","IsTruncated":false,"VirtualMFADevices":{"VirtualMFADevice":[{"SerialNumber":"` + serialA + `"},{"ActivateDate":"2020-10-16T06:02:09Z"}]}}`))
	}))
	t.Cleanup(server.Close)
	client := newMFADevicesDataSourceRPCTestClient(t, server.URL)

	ds := NewMfaDevicesDataSource()
	configurable, ok := ds.(fwdatasource.DataSourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement datasource.DataSourceWithConfigure", ds)
	}
	var configureResp fwdatasource.ConfigureResponse
	configurable.Configure(ctx, fwdatasource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configure data source: %v", configureResp.Diagnostics)
	}
	var schemaResp fwdatasource.SchemaResponse
	ds.Schema(ctx, fwdatasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	config := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		config[name] = tftypes.NewValue(attributeType, nil)
	}
	resp := &fwdatasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
	ds.Read(ctx, fwdatasource.ReadRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, config)}}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Read to fail when a listed device entry has no usable SerialNumber")
	}
	foundSerialError := false
	for _, d := range resp.Diagnostics.Errors() {
		if strings.Contains(d.Detail(), "without a usable SerialNumber") {
			foundSerialError = true
		}
	}
	if !foundSerialError {
		t.Fatalf("Read diagnostics = %v, want an error about the missing SerialNumber", resp.Diagnostics)
	}
}

// newMFADevicesDataSourceRPCTestClient builds a client with a fixed account ID
// and the RAM endpoint pointed at endpoint so the MFA data source unit test
// does not depend on a helper defined in another entity's internal unit test
// file.
func newMFADevicesDataSourceRPCTestClient(t *testing.T, endpoint string) *tfclient.AliyunClient {
	t.Helper()
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").
		SetAccessKeyId("test-access-key-id").
		SetAccessKeySecret("test-access-key-secret"))
	if err != nil {
		t.Fatalf("build credential failed: %v", err)
	}
	endpoints := new(sync.Map)
	client, err := tfclient.NewClient(&tfconfig.Config{
		AccessKey:            "test-access-key-id",
		SecretKey:            "test-access-key-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountId:            "1234567890",
		AccountType:          "test",
		Protocol:             "http",
		SkipRegionValidation: true,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
	})
	if err != nil {
		t.Fatalf("build client failed: %v", err)
	}
	endpoints.Store("ram", strings.TrimPrefix(endpoint, "http://"))
	return client
}

// TestUnitMFADevicesDataSourceTimeouts covers the official read timeout of the
// data source: an invalid duration fails before any request is sent, while a
// configured value is applied and kept in state.
func TestUnitMFADevicesDataSourceTimeouts(t *testing.T) {
	const serialA = "acs:ram::1234567890:mfa/device-a"
	ctx := context.Background()

	ds := NewMfaDevicesDataSource()
	configurable, ok := ds.(fwdatasource.DataSourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement datasource.DataSourceWithConfigure", ds)
	}
	var schemaResp fwdatasource.SchemaResponse
	ds.Schema(ctx, fwdatasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	if _, ok := schemaResp.Schema.Blocks["timeouts"]; !ok {
		t.Fatal("schema must declare the official timeouts block")
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts attribute type is %T, want tftypes.Object", objectType.AttributeTypes["timeouts"])
	}

	t.Run("invalid read timeout fails before the list request", func(t *testing.T) {
		var requests atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"RequestId":"req-list","VirtualMFADevices":{"VirtualMFADevice":[]}}`))
		}))
		t.Cleanup(server.Close)
		client := newMFADevicesDataSourceRPCTestClient(t, server.URL)
		var configureResp fwdatasource.ConfigureResponse
		configurable.Configure(ctx, fwdatasource.ConfigureRequest{ProviderData: client}, &configureResp)
		if configureResp.Diagnostics.HasError() {
			t.Fatalf("configure data source: %v", configureResp.Diagnostics)
		}
		config := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
		for name, attributeType := range objectType.AttributeTypes {
			config[name] = tftypes.NewValue(attributeType, nil)
		}
		config["timeouts"] = tftypes.NewValue(timeoutsType, map[string]tftypes.Value{
			"read": tftypes.NewValue(tftypes.String, "not-a-duration"),
		})
		resp := &fwdatasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
		ds.Read(ctx, fwdatasource.ReadRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, config)}}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("expected Read to reject the invalid read timeout")
		}
		if requests.Load() != 0 {
			t.Fatalf("requests = %d, want 0 when the configured timeout cannot be parsed", requests.Load())
		}
	})

	t.Run("configured read timeout is applied and kept in state", func(t *testing.T) {
		var requests atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse request form: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if r.Form.Get("Action") != mfaDeviceListAction {
				t.Errorf("unexpected action %q", r.Form.Get("Action"))
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if got := r.Form.Get("Version"); got != "2015-05-01" {
				t.Errorf("request Version = %q, want 2015-05-01", got)
			}
			if r.Form.Has("MaxItems") || r.Form.Has("Marker") {
				t.Errorf("first list request must not send undeclared pagination parameters: %v", r.Form)
			}
			requests.Add(1)
			_, _ = w.Write([]byte(`{"RequestId":"req-list","VirtualMFADevices":{"VirtualMFADevice":[{"SerialNumber":"` + serialA + `"}]}}`))
		}))
		t.Cleanup(server.Close)
		client := newMFADevicesDataSourceRPCTestClient(t, server.URL)
		var configureResp fwdatasource.ConfigureResponse
		configurable.Configure(ctx, fwdatasource.ConfigureRequest{ProviderData: client}, &configureResp)
		if configureResp.Diagnostics.HasError() {
			t.Fatalf("configure data source: %v", configureResp.Diagnostics)
		}
		config := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
		for name, attributeType := range objectType.AttributeTypes {
			config[name] = tftypes.NewValue(attributeType, nil)
		}
		config["timeouts"] = tftypes.NewValue(timeoutsType, map[string]tftypes.Value{
			"read": tftypes.NewValue(tftypes.String, "30s"),
		})
		resp := &fwdatasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
		ds.Read(ctx, fwdatasource.ReadRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, config)}}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read diagnostics: %v", resp.Diagnostics)
		}
		if requests.Load() != 1 {
			t.Fatalf("requests = %d, want 1", requests.Load())
		}
		var actual mfaDevicesDataSourceModel
		if diags := resp.State.Get(ctx, &actual); diags.HasError() {
			t.Fatalf("read state: %v", diags)
		}
		if got, diags := actual.Timeouts.Read(ctx, time.Minute); diags.HasError() || got != 30*time.Second {
			t.Fatalf("state timeouts.read = %s (diags %v), want 30s", got, diags)
		}
		if len(actual.MfaDevices) != 1 || actual.MfaDevices[0].SerialNumber.ValueString() != serialA {
			t.Fatalf("matched devices = %v, want [%s]", actual.MfaDevices, serialA)
		}
	})
}
