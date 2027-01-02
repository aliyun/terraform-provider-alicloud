package threatdetection

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type incidentInvestigationUnitHarness struct {
	dataSource datasource.DataSource
	schema     datasourceschema.Schema
	objectType tftypes.Object
}

func newIncidentInvestigationUnitHarness(t *testing.T, client *tfclient.AliyunClient) *incidentInvestigationUnitHarness {
	t.Helper()
	ctx := context.Background()
	ds := NewIncidentInvestigationDataSource()
	if client != nil {
		configurable, ok := ds.(datasource.DataSourceWithConfigure)
		require.True(t, ok, "%T does not implement datasource.DataSourceWithConfigure", ds)
		var configureResp datasource.ConfigureResponse
		configurable.Configure(ctx, datasource.ConfigureRequest{ProviderData: client}, &configureResp)
		require.False(t, configureResp.Diagnostics.HasError(), "configure diagnostics: %v", configureResp.Diagnostics)
	}
	var schemaResp datasource.SchemaResponse
	ds.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
	require.False(t, schemaResp.Diagnostics.HasError(), "schema diagnostics: %v", schemaResp.Diagnostics)
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	require.True(t, ok, "schema type is %T", schemaResp.Schema.Type().TerraformType(ctx))
	return &incidentInvestigationUnitHarness{dataSource: ds, schema: schemaResp.Schema, objectType: objectType}
}

func (h *incidentInvestigationUnitHarness) configValue(overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(h.objectType.AttributeTypes))
	for name, attributeType := range h.objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(h.objectType, values)
}

func (h *incidentInvestigationUnitHarness) read(ctx context.Context, overrides map[string]tftypes.Value, deferralAllowed bool) *datasource.ReadResponse {
	req := datasource.ReadRequest{
		Config:             tfsdk.Config{Schema: h.schema, Raw: h.configValue(overrides)},
		ClientCapabilities: datasource.ReadClientCapabilities{DeferralAllowed: deferralAllowed},
	}
	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: h.schema, Raw: tftypes.NewValue(h.objectType, nil)}}
	h.dataSource.Read(ctx, req, resp)
	return resp
}

func (h *incidentInvestigationUnitHarness) stringValue(name, value string) tftypes.Value {
	return tftypes.NewValue(h.objectType.AttributeTypes[name], value)
}

func incidentInvestigationUnitDiagnosticText(resp *datasource.ReadResponse) string {
	parts := make([]string, 0, resp.Diagnostics.ErrorsCount())
	for _, diagnostic := range resp.Diagnostics.Errors() {
		parts = append(parts, diagnostic.Summary()+": "+diagnostic.Detail())
	}
	return strings.Join(parts, "; ")
}

func incidentInvestigationUnitStateString(t *testing.T, resp *datasource.ReadResponse, name string) types.String {
	t.Helper()
	var value types.String
	diagnostics := resp.State.GetAttribute(context.Background(), path.Root(name), &value)
	require.False(t, diagnostics.HasError(), "state attribute %s diagnostics: %v", name, diagnostics)
	return value
}

func incidentInvestigationUnitStateInt64(t *testing.T, resp *datasource.ReadResponse, name string) types.Int64 {
	t.Helper()
	var value types.Int64
	diagnostics := resp.State.GetAttribute(context.Background(), path.Root(name), &value)
	require.False(t, diagnostics.HasError(), "state attribute %s diagnostics: %v", name, diagnostics)
	return value
}

type incidentInvestigationUnitForms struct {
	mu    sync.Mutex
	forms []map[string]string
}

func (f *incidentInvestigationUnitForms) record(t *testing.T, r *http.Request) {
	t.Helper()
	if err := r.ParseForm(); err != nil {
		t.Errorf("parsing RPC form: %s", err)
		return
	}
	form := make(map[string]string, len(r.Form))
	for key, values := range r.Form {
		if len(values) > 0 {
			form[key] = values[0]
		}
	}
	f.mu.Lock()
	f.forms = append(f.forms, form)
	f.mu.Unlock()
}

func (f *incidentInvestigationUnitForms) last(t *testing.T) map[string]string {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	require.NotEmpty(t, f.forms, "no RPC request was sent")
	return f.forms[len(f.forms)-1]
}

func newIncidentInvestigationUnitClient(t *testing.T, handler http.HandlerFunc, configure func(*clientconfig.Config)) (*tfclient.AliyunClient, *int32) {
	t.Helper()
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	require.NoError(t, err)
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	cfg := &clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	if configure != nil {
		configure(cfg)
	}
	client, err := tfclient.NewClient(cfg)
	require.NoError(t, err)
	oldEndpoint := detectionRuleEndpoint
	detectionRuleEndpoint = func(region string) string { return endpoint }
	t.Cleanup(func() { detectionRuleEndpoint = oldEndpoint })
	return client, &calls
}

func newIncidentInvestigationUnitJSONClient(t *testing.T, responseObject map[string]interface{}, configure func(*clientconfig.Config)) (*tfclient.AliyunClient, *incidentInvestigationUnitForms) {
	t.Helper()
	forms := &incidentInvestigationUnitForms{}
	client, _ := newIncidentInvestigationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		forms.record(t, r)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(responseObject); err != nil {
			t.Errorf("encoding response: %s", err)
		}
	}, configure)
	return client, forms
}

func incidentInvestigationUnitTestResponseObject() map[string]interface{} {
	return map[string]interface{}{
		"IncidentInvestigation": map[string]interface{}{
			"IncidentInvestigationId":         "report-response",
			"IncidentInvestigationDisplayId":  "display-response",
			"IncidentInvestigationAlertName":  "alert-response",
			"IncidentInvestigationStatus":     "real_attack",
			"IncidentInvestigationSummary":    "summary-response",
			"IncidentInvestigationConclusion": "conclusion-response",
			"IncidentInvestigationStartTime":  1700000000,
			"IncidentInvestigationEndTime":    1700000005,
			"IncidentInvestigationReport":     `{"judgement_category":"real_attack"}`,
			"IncidentInvestigationOutput":     `{"investigation_report":"details"}`,
			"IncidentUuid":                    "incident-1",
		},
	}
}

func TestUnitIncidentInvestigationSchemaRejectsEmptySelectors(t *testing.T) {
	d := &incidentInvestigationDataSource{}
	var schemaResp datasource.SchemaResponse
	d.Schema(context.Background(), datasource.SchemaRequest{}, &schemaResp)
	require.False(t, schemaResp.Diagnostics.HasError(), schemaResp.Diagnostics)

	for _, name := range []string{"incident_investigation_id", "incident_investigation_display_id"} {
		attribute, ok := schemaResp.Schema.Attributes[name].(datasourceschema.StringAttribute)
		require.True(t, ok, name)
		for _, test := range []struct {
			name      string
			value     types.String
			wantError bool
		}{
			{name: "empty", value: types.StringValue(""), wantError: true},
			{name: "null", value: types.StringNull()},
			{name: "unknown", value: types.StringUnknown()},
			{name: "valid", value: types.StringValue("report-1")},
		} {
			response := validator.StringResponse{}
			request := validator.StringRequest{Path: path.Root(name), ConfigValue: test.value}
			for _, attributeValidator := range attribute.Validators {
				attributeValidator.ValidateString(context.Background(), request, &response)
			}
			assert.Equal(t, test.wantError, response.Diagnostics.HasError(), name+"/"+test.name)
		}
	}
}

func TestUnitIncidentInvestigationReadDefersUnknownConfig(t *testing.T) {
	client, calls := newIncidentInvestigationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected RPC request %s", r.Form.Get("Action"))
		w.WriteHeader(http.StatusBadRequest)
	}, nil)
	h := newIncidentInvestigationUnitHarness(t, client)

	for _, test := range []struct {
		name      string
		overrides map[string]tftypes.Value
	}{
		{
			name: "unknown incident_uuid",
			overrides: map[string]tftypes.Value{
				"incident_uuid": tftypes.NewValue(h.objectType.AttributeTypes["incident_uuid"], tftypes.UnknownValue),
			},
		},
		{
			name: "unknown report selector",
			overrides: map[string]tftypes.Value{
				"incident_uuid":             h.stringValue("incident_uuid", "incident-1"),
				"incident_investigation_id": tftypes.NewValue(h.objectType.AttributeTypes["incident_investigation_id"], tftypes.UnknownValue),
			},
		},
		{
			name: "unknown role_for",
			overrides: map[string]tftypes.Value{
				"incident_uuid": h.stringValue("incident_uuid", "incident-1"),
				"role_for":      tftypes.NewValue(h.objectType.AttributeTypes["role_for"], tftypes.UnknownValue),
			},
		},
	} {
		t.Run(test.name+"/defers when supported", func(t *testing.T) {
			resp := h.read(context.Background(), test.overrides, true)
			require.False(t, resp.Diagnostics.HasError(), "diagnostics: %v", resp.Diagnostics)
			require.NotNil(t, resp.Deferred)
			assert.Equal(t, datasource.DeferredReasonDataSourceConfigUnknown, resp.Deferred.Reason)
		})
		t.Run(test.name+"/diagnostic when deferral is not supported", func(t *testing.T) {
			resp := h.read(context.Background(), test.overrides, false)
			require.True(t, resp.Diagnostics.HasError())
			assert.Nil(t, resp.Deferred)
			assert.Contains(t, incidentInvestigationUnitDiagnosticText(resp), "unknown values")
		})
	}
	assert.Equal(t, int32(0), atomic.LoadInt32(calls), "unknown configuration must not send any RPC")
}

func TestUnitIncidentInvestigationReadSelectorAndParameterHandling(t *testing.T) {
	client, forms := newIncidentInvestigationUnitJSONClient(t, incidentInvestigationUnitTestResponseObject(), nil)
	h := newIncidentInvestigationUnitHarness(t, client)
	ctx := context.Background()

	t.Run("configured selectors, role_for and region_id are preserved", func(t *testing.T) {
		resp := h.read(ctx, map[string]tftypes.Value{
			"incident_uuid":                     h.stringValue("incident_uuid", "incident-1"),
			"incident_investigation_id":         h.stringValue("incident_investigation_id", "configured-report"),
			"incident_investigation_display_id": h.stringValue("incident_investigation_display_id", "configured-display"),
			"role_for":                          tftypes.NewValue(h.objectType.AttributeTypes["role_for"], int64(12345)),
			"region_id":                         h.stringValue("region_id", "ap-southeast-1"),
		}, false)
		require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)

		form := forms.last(t)
		assert.Equal(t, "GetIncidentInvestigation", form["Action"])
		assert.Equal(t, "incident-1", form["IncidentUuid"])
		assert.Equal(t, "configured-report", form["IncidentInvestigationId"])
		assert.Equal(t, "configured-display", form["IncidentInvestigationDisplayId"])
		assert.Equal(t, "12345", form["RoleFor"])
		assert.Equal(t, "ap-southeast-1", form["RegionId"])
		assert.Equal(t, "zh", form["Lang"])

		assert.Equal(t, "report-response", incidentInvestigationUnitStateString(t, resp, "id").ValueString())
		assert.Equal(t, "configured-report", incidentInvestigationUnitStateString(t, resp, "incident_investigation_id").ValueString())
		assert.Equal(t, "configured-display", incidentInvestigationUnitStateString(t, resp, "incident_investigation_display_id").ValueString())
		assert.Equal(t, "ap-southeast-1", incidentInvestigationUnitStateString(t, resp, "region_id").ValueString())
		assert.Equal(t, int64(12345), incidentInvestigationUnitStateInt64(t, resp, "role_for").ValueInt64())
		assert.Equal(t, "zh", incidentInvestigationUnitStateString(t, resp, "lang").ValueString())
		assert.Equal(t, "alert-response", incidentInvestigationUnitStateString(t, resp, "incident_investigation_alert_name").ValueString())
		assert.Equal(t, "real_attack", incidentInvestigationUnitStateString(t, resp, "incident_investigation_status").ValueString())
		assert.Equal(t, int64(1700000000), incidentInvestigationUnitStateInt64(t, resp, "incident_investigation_start_time").ValueInt64())
		assert.Equal(t, int64(1700000005), incidentInvestigationUnitStateInt64(t, resp, "incident_investigation_end_time").ValueInt64())
	})

	t.Run("omitted selectors are filled from the response", func(t *testing.T) {
		resp := h.read(ctx, map[string]tftypes.Value{
			"incident_uuid": h.stringValue("incident_uuid", "incident-1"),
		}, false)
		require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)

		form := forms.last(t)
		_, hasReportId := form["IncidentInvestigationId"]
		_, hasDisplayId := form["IncidentInvestigationDisplayId"]
		_, hasRoleFor := form["RoleFor"]
		assert.False(t, hasReportId)
		assert.False(t, hasDisplayId)
		assert.False(t, hasRoleFor)
		assert.Equal(t, "cn-hangzhou", form["RegionId"])
		assert.Equal(t, "zh", form["Lang"])

		assert.Equal(t, "report-response", incidentInvestigationUnitStateString(t, resp, "id").ValueString())
		assert.Equal(t, "report-response", incidentInvestigationUnitStateString(t, resp, "incident_investigation_id").ValueString())
		assert.Equal(t, "display-response", incidentInvestigationUnitStateString(t, resp, "incident_investigation_display_id").ValueString())
		assert.Equal(t, "cn-hangzhou", incidentInvestigationUnitStateString(t, resp, "region_id").ValueString())
	})

	t.Run("display selector alone is sent and preserved", func(t *testing.T) {
		resp := h.read(ctx, map[string]tftypes.Value{
			"incident_uuid":                     h.stringValue("incident_uuid", "incident-1"),
			"incident_investigation_display_id": h.stringValue("incident_investigation_display_id", "configured-display"),
		}, false)
		require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)

		form := forms.last(t)
		_, hasReportId := form["IncidentInvestigationId"]
		assert.False(t, hasReportId)
		assert.Equal(t, "configured-display", form["IncidentInvestigationDisplayId"])

		assert.Equal(t, "report-response", incidentInvestigationUnitStateString(t, resp, "id").ValueString())
		assert.Equal(t, "report-response", incidentInvestigationUnitStateString(t, resp, "incident_investigation_id").ValueString())
		assert.Equal(t, "configured-display", incidentInvestigationUnitStateString(t, resp, "incident_investigation_display_id").ValueString())
	})

	t.Run("empty response keeps configured selector and uses incident uuid as id", func(t *testing.T) {
		emptyClient, _ := newIncidentInvestigationUnitJSONClient(t, map[string]interface{}{"IncidentInvestigation": map[string]interface{}{}}, nil)
		emptyHarness := newIncidentInvestigationUnitHarness(t, emptyClient)
		resp := emptyHarness.read(ctx, map[string]tftypes.Value{
			"incident_uuid":             emptyHarness.stringValue("incident_uuid", "incident-1"),
			"incident_investigation_id": emptyHarness.stringValue("incident_investigation_id", "configured-report"),
		}, false)
		require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)
		assert.Equal(t, "incident-1", incidentInvestigationUnitStateString(t, resp, "id").ValueString())
		assert.Equal(t, "configured-report", incidentInvestigationUnitStateString(t, resp, "incident_investigation_id").ValueString())
		assert.True(t, incidentInvestigationUnitStateString(t, resp, "incident_investigation_display_id").IsNull())
		assert.True(t, incidentInvestigationUnitStateString(t, resp, "incident_investigation_alert_name").IsNull())
		assert.True(t, incidentInvestigationUnitStateInt64(t, resp, "incident_investigation_start_time").IsNull())
	})
}

func TestUnitIncidentInvestigationReadRejectsMalformedResponse(t *testing.T) {
	for name, value := range map[string]interface{}{
		"string": "not-an-object",
		"array":  []interface{}{map[string]interface{}{"IncidentInvestigationId": "report-1"}},
		"number": 42,
		"bool":   true,
		"null":   nil,
	} {
		t.Run(name, func(t *testing.T) {
			client, _ := newIncidentInvestigationUnitJSONClient(t, map[string]interface{}{"IncidentInvestigation": value}, nil)
			h := newIncidentInvestigationUnitHarness(t, client)
			resp := h.read(context.Background(), map[string]tftypes.Value{
				"incident_uuid": h.stringValue("incident_uuid", "incident-1"),
			}, false)
			require.True(t, resp.Diagnostics.HasError(), "Read accepted malformed IncidentInvestigation %T", value)
			assert.Contains(t, incidentInvestigationUnitDiagnosticText(resp), "IncidentInvestigation")
		})
	}

	for name, response := range map[string]map[string]interface{}{
		"missing field": {"RequestId": "request-1"},
		"empty object":  {"IncidentInvestigation": map[string]interface{}{}},
	} {
		t.Run(name, func(t *testing.T) {
			client, _ := newIncidentInvestigationUnitJSONClient(t, response, nil)
			h := newIncidentInvestigationUnitHarness(t, client)
			resp := h.read(context.Background(), map[string]tftypes.Value{
				"incident_uuid": h.stringValue("incident_uuid", "incident-1"),
			}, false)
			require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)
			assert.Equal(t, "incident-1", incidentInvestigationUnitStateString(t, resp, "id").ValueString())
			assert.True(t, incidentInvestigationUnitStateString(t, resp, "incident_investigation_status").IsNull())
		})
	}
}

func TestUnitIncidentInvestigationReadOperationBudget(t *testing.T) {
	t.Run("default budget bounds and aborts the in-flight request", func(t *testing.T) {
		oldBudget := incidentInvestigationReadBudget
		incidentInvestigationReadBudget = 300 * time.Millisecond
		t.Cleanup(func() { incidentInvestigationReadBudget = oldBudget })

		aborted := make(chan struct{}, 1)
		client, _ := newIncidentInvestigationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			_ = r.ParseForm()
			select {
			case <-r.Context().Done():
				select {
				case aborted <- struct{}{}:
				default:
				}
			case <-time.After(2 * time.Second):
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"IncidentInvestigation":{"IncidentInvestigationId":"report-1"}}`))
			}
		}, nil)
		h := newIncidentInvestigationUnitHarness(t, client)

		start := time.Now()
		resp := h.read(context.Background(), map[string]tftypes.Value{
			"incident_uuid": h.stringValue("incident_uuid", "incident-1"),
		}, false)
		elapsed := time.Since(start)
		require.True(t, resp.Diagnostics.HasError(), "Read succeeded, want a deadline diagnostic")
		assert.Contains(t, incidentInvestigationUnitDiagnosticText(resp), "deadline exceeded")
		assert.LessOrEqual(t, elapsed, 1500*time.Millisecond)
		select {
		case <-aborted:
		case <-time.After(2 * time.Second):
			t.Fatal("the in-flight request was not aborted by the operation deadline")
		}
	})

	t.Run("max_retry_timeout overrides the default budget", func(t *testing.T) {
		aborted := make(chan struct{}, 1)
		client, _ := newIncidentInvestigationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			_ = r.ParseForm()
			select {
			case <-r.Context().Done():
				select {
				case aborted <- struct{}{}:
				default:
				}
			case <-time.After(2 * time.Second):
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"IncidentInvestigation":{"IncidentInvestigationId":"report-1"}}`))
			}
		}, func(cfg *clientconfig.Config) {
			cfg.MaxRetryTimeout = 1
		})
		h := newIncidentInvestigationUnitHarness(t, client)

		start := time.Now()
		resp := h.read(context.Background(), map[string]tftypes.Value{
			"incident_uuid": h.stringValue("incident_uuid", "incident-1"),
		}, false)
		elapsed := time.Since(start)
		require.True(t, resp.Diagnostics.HasError(), "Read succeeded, want the configured max_retry_timeout to bound the request")
		assert.Contains(t, incidentInvestigationUnitDiagnosticText(resp), "deadline exceeded")
		assert.LessOrEqual(t, elapsed, 3*time.Second)
		select {
		case <-aborted:
		case <-time.After(2 * time.Second):
			t.Fatal("the in-flight request was not aborted by max_retry_timeout")
		}
	})

	t.Run("parent cancellation aborts the in-flight request", func(t *testing.T) {
		started := make(chan struct{})
		var startOnce sync.Once
		aborted := make(chan struct{}, 1)
		client, _ := newIncidentInvestigationUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			_ = r.ParseForm()
			startOnce.Do(func() { close(started) })
			select {
			case <-r.Context().Done():
				select {
				case aborted <- struct{}{}:
				default:
				}
			case <-time.After(3 * time.Second):
			}
		}, nil)
		h := newIncidentInvestigationUnitHarness(t, client)

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		overrides := map[string]tftypes.Value{
			"incident_uuid": h.stringValue("incident_uuid", "incident-1"),
		}
		done := make(chan *datasource.ReadResponse, 1)
		go func() {
			done <- h.read(ctx, overrides, false)
		}()
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			cancel()
			t.Fatal("the request was never started")
		}
		cancel()
		var resp *datasource.ReadResponse
		select {
		case resp = <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("Read did not return after the parent context was cancelled")
		}
		require.True(t, resp.Diagnostics.HasError())
		assert.Contains(t, incidentInvestigationUnitDiagnosticText(resp), "context canceled")
		select {
		case <-aborted:
		case <-time.After(2 * time.Second):
			t.Fatal("the in-flight request was not aborted by the parent cancellation")
		}
	})
}
