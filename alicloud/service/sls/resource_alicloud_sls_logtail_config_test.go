// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package sls_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/sls"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/stretchr/testify/require"
)

func TestUnitAliCloudSlsLogtailConfigDebugOmitsPayload(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var debug bytes.Buffer
	original := log.Writer()
	log.SetOutput(&debug)
	t.Cleanup(func() { log.SetOutput(original) })

	const (
		password = "fake-nested-password-sentinel"
		sample   = "fake-log-sample-sentinel"
		detail   = `{"plugins":[{"password":"` + password + `"}]}`
	)
	var mu sync.Mutex
	writes := map[string]map[string]json.RawMessage{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch req.Method + " " + req.URL.Path {
		case "POST /configs", "PUT /configs/test-config":
			var body map[string]json.RawMessage
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
				t.Error(err)
				http.Error(w, "invalid request", http.StatusBadRequest)
				return
			}
			writes[req.Method] = body
			_, _ = fmt.Fprint(w, `{}`)
		case "GET /configs/test-config":
			_, _ = fmt.Fprintf(w, `{"configName":"test-config","inputType":"plugin","inputDetail":%s,"logSample":%q,"outputType":"LogService"}`, detail, sample)
		case "DELETE /configs/test-config":
			_, _ = fmt.Fprint(w, `{}`)
		default:
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
			http.NotFound(w, req)
		}
	}))
	defer server.Close()
	client := newSLSMockClient(t, server.URL)
	r := slsSDKResource(t, "alicloud_sls_logtail_config")
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"project_name": "test-project", "logtail_config_name": "test-config", "input_type": "plugin", "input_detail": detail, "log_sample": sample,
	})
	require.NoError(t, r.Create(d, client))
	updated := `{"plugins":[{"password":"` + password + `","mode":"new"}]}`
	diff, err := r.Diff(context.Background(), d.State(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"project_name": "test-project", "logtail_config_name": "test-config", "input_type": "plugin", "input_detail": updated, "log_sample": sample, "output_type": "LogService",
	}), client)
	require.NoError(t, err)
	require.NotNil(t, diff)
	require.False(t, diff.RequiresNew())
	_, diags := r.Apply(context.Background(), d.State(), diff, client)
	require.False(t, diags.HasError(), "%v", diags)
	require.NoError(t, r.Delete(d, client))

	mu.Lock()
	defer mu.Unlock()
	require.JSONEq(t, detail, string(writes[http.MethodPost]["inputDetail"]))
	require.JSONEq(t, updated, string(writes[http.MethodPut]["inputDetail"]))
	require.Contains(t, debug.String(), "test-config")
	require.False(t, strings.Contains(debug.String(), password), "DEBUG log contained the synthetic password")
	require.False(t, strings.Contains(debug.String(), sample), "DEBUG log contained the synthetic log sample")
}

func TestUnitAliCloudSlsLogtailConfigLargeInteger(t *testing.T) {
	const before = `{"nested":[{"offset":9007199254740992}],"name":"logtail"}`
	const after = `{"nested":[{"offset":9007199254740993}],"name":"logtail"}`
	const equivalent = `{ "name": "logtail", "nested": [{ "offset": 9007199254740993.0 }] }`
	var mu sync.Mutex
	remote := json.RawMessage(before)
	writes := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch req.Method + " " + req.URL.Path {
		case "GET /configs/test-config":
			fmt.Fprintf(w, `{"configName":"test-config","inputType":"plugin","inputDetail":%s,"outputType":"LogService"}`, remote)
		case "PUT /configs/test-config":
			var request struct {
				InputDetail json.RawMessage `json:"inputDetail"`
			}
			if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
				t.Error(err)
				http.Error(w, "invalid request", http.StatusBadRequest)
				return
			}
			writes++
			remote = request.InputDetail
			fmt.Fprint(w, `{}`)
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			http.NotFound(w, req)
		}
	}))
	defer server.Close()
	client := newSLSMockClient(t, server.URL)
	r := slsSDKResource(t, "alicloud_sls_logtail_config")
	d := r.Data(nil)
	d.SetId("test-project:test-config")
	require.NoError(t, r.Read(d, client))
	require.Contains(t, d.Get("input_detail"), "9007199254740992")
	attrs := map[string]interface{}{
		"project_name": "test-project", "logtail_config_name": "test-config", "input_type": "plugin", "output_type": "LogService", "input_detail": after,
	}
	ctx := context.Background()
	diff, err := r.Diff(ctx, d.State(), sdkterraform.NewResourceConfigRaw(attrs), client)
	require.NoError(t, err)
	require.NotNil(t, diff)
	require.Contains(t, diff.Attributes, "input_detail")
	require.False(t, diff.RequiresNew())
	state, diags := r.Apply(ctx, d.State(), diff, client)
	require.False(t, diags.HasError(), "%v", diags)
	require.Equal(t, d.Id(), state.ID)
	require.Contains(t, state.Attributes["input_detail"], "9007199254740993")
	attrs["input_detail"] = equivalent
	diff, err = r.Diff(ctx, state, sdkterraform.NewResourceConfigRaw(attrs), client)
	require.NoError(t, err)
	if diff != nil {
		require.NotContains(t, diff.Attributes, "input_detail")
	}
	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, 1, writes)
	require.Contains(t, string(remote), `"offset":9007199254740993`)
}

func TestUnitAliCloudSlsLogtailConfigResponseDetails(t *testing.T) {
	const (
		id          = "test-project:test-config"
		inputDetail = `{"filePattern":"old*.log"}`
	)
	for _, tc := range []struct {
		name, fields, invalidField string
	}{
		{name: "invalid_input", fields: `,"inputDetail":"bad-value","outputDetail":{"logstoreName":"test-store"}`, invalidField: "inputDetail"},
		{name: "invalid_output", fields: `,"inputDetail":{"filePattern":"changed*.log"},"outputDetail":"bad-value"`, invalidField: "outputDetail"},
		{name: "omitted"},
		{name: "null", fields: `,"inputDetail":null,"outputDetail":null`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if req.Method != http.MethodGet || req.URL.Path != "/configs/test-config" {
					t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
					http.NotFound(w, req)
					return
				}
				_, _ = fmt.Fprintf(w, `{"configName":"test-config","inputType":"file","outputType":"LogService","logSample":"new sample"%s}`, tc.fields)
			}))
			defer server.Close()
			client := newSLSMockClient(t, server.URL)
			r := slsSDKResource(t, "alicloud_sls_logtail_config")
			attrs := map[string]interface{}{
				"project_name": "test-project", "logtail_config_name": "test-config", "input_type": "file",
				"input_detail": inputDetail, "output_type": "LogService", "log_sample": "old sample",
				"output_detail": []interface{}{map[string]interface{}{"logstore_name": "test-store"}},
			}
			d := schema.TestResourceDataRaw(t, r.Schema, attrs)
			d.SetId(id)
			state := d.State()
			t.Run("read", func(t *testing.T) {
				data := r.Data(state)
				var err error
				require.NotPanics(t, func() { err = r.Read(data, client) })
				if tc.invalidField == "" {
					require.NoError(t, err)
					require.Equal(t, inputDetail, data.Get("input_detail"))
					require.Empty(t, data.Get("output_detail"))
					return
				}
				require.ErrorContains(t, err, tc.invalidField)
				require.NotContains(t, err.Error(), "bad-value")
				require.Equal(t, id, data.Id())
				require.Equal(t, state.Attributes, data.State().Attributes)
			})
			if tc.invalidField == "" {
				return
			}
			t.Run("update", func(t *testing.T) {
				attrs["log_sample"] = "new sample"
				diff, err := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(attrs), client)
				require.NoError(t, err)
				require.NotNil(t, diff)
				require.Contains(t, diff.Attributes, "log_sample")
				require.NotContains(t, diff.Attributes, "input_detail")
				require.False(t, diff.RequiresNew())
				_, diags := r.Apply(context.Background(), state, diff, client)
				require.True(t, diags.HasError(), "%v", diags)
				require.Contains(t, fmt.Sprint(diags), tc.invalidField)
				require.NotContains(t, fmt.Sprint(diags), "bad-value")
			})
		})
	}
}

func TestUnitAliCloudSlsLogtailConfigOutputDetailTelemetryType(t *testing.T) {
	for _, tc := range []struct {
		name       string
		configured bool
	}{
		{name: "configured", configured: true},
		{name: "omitted"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			outputDetail := map[string]interface{}{"logstoreName": "test-store"}
			if tc.configured {
				outputDetail["telemetryType"] = "logs"
			}
			current := map[string]interface{}{
				"configName": "test-config", "inputType": "file", "outputType": "LogService",
				"inputDetail": map[string]interface{}{"filePattern": "access*.log"}, "outputDetail": outputDetail,
			}
			var postBody map[string]interface{}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch req.Method + " " + req.URL.Path {
				case "POST /configs":
					if err := json.NewDecoder(req.Body).Decode(&postBody); err != nil {
						t.Error(err)
						http.Error(w, "invalid body", http.StatusBadRequest)
						return
					}
					_, _ = fmt.Fprint(w, `{}`)
				case "GET /configs/test-config":
					_ = json.NewEncoder(w).Encode(current)
				default:
					t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
					http.NotFound(w, req)
				}
			}))
			defer server.Close()
			client := newSLSMockClient(t, server.URL)
			r := slsSDKResource(t, "alicloud_sls_logtail_config")
			output := map[string]interface{}{"logstore_name": "test-store"}
			if tc.configured {
				output["telemetry_type"] = "logs"
			}
			d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
				"project_name": "test-project", "logtail_config_name": "test-config", "input_type": "file",
				"input_detail": `{"filePattern":"access*.log"}`, "output_type": "LogService",
				"output_detail": []interface{}{output},
			})
			require.NoError(t, r.Create(d, client))
			body, ok := postBody["outputDetail"].(map[string]interface{})
			require.True(t, ok)
			if tc.configured {
				require.Equal(t, "logs", body["telemetryType"])
				require.Equal(t, "logs", d.Get("output_detail.0.telemetry_type"))
			} else {
				require.NotContains(t, body, "telemetryType")
				require.Empty(t, d.Get("output_detail.0.telemetry_type"))
			}
		})
	}
}

func TestUnitAliCloudSlsLogtailConfigInPlace(t *testing.T) {
	for _, registration := range sls.ServicePackage().SDKResources {
		if registration.TypeName != "alicloud_sls_logtail_config" {
			continue
		}
		r := registration.Factory()
		const id = "test-project:test-config"
		output := map[string]interface{}{"logstoreName": "test-store", "telemetryType": "logs"}
		current := map[string]interface{}{
			"configName": "test-config", "inputType": "file", "outputType": "LogService",
			"inputDetail":  map[string]interface{}{"filePattern": "old*.log"},
			"outputDetail": output, "logSample": "sample", "createTime": 1700000000,
		}
		var mu sync.Mutex
		var writes []map[string]interface{}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			mu.Lock()
			defer mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			switch req.Method + " " + req.URL.Path {
			case "GET /configs/test-config":
				_ = json.NewEncoder(w).Encode(current)
			case "PUT /configs/test-config":
				var body map[string]interface{}
				if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
					t.Error(err)
					http.Error(w, "invalid body", http.StatusBadRequest)
					return
				}
				writes = append(writes, body)
				for key, value := range body {
					current[key] = value
				}
				_, _ = fmt.Fprint(w, `{}`)
			default:
				t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
				http.NotFound(w, req)
			}
		}))
		defer server.Close()
		t.Setenv("HTTP_PROXY", server.URL)
		endpoint, err := url.Parse(server.URL)
		require.NoError(t, err)
		credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").SetAccessKeyId("test-ak").SetAccessKeySecret("test-sk"))
		require.NoError(t, err)
		conf := config.Config{
			RegionId: "cn-hangzhou", AccountType: "Domestic", Credential: credential,
			AccessKey: "test-ak", SecretKey: "test-sk", SkipRegionValidation: true, Protocol: "http",
			Endpoints: new(sync.Map), SignVersion: new(sync.Map),
		}
		client, err := client.NewClient(&conf)
		require.NoError(t, err)
		conf.Endpoints.Store("sls", "sls.invalid:"+endpoint.Port())

		d := r.Data(nil)
		d.SetId(id)
		require.NoError(t, r.Read(d, client))
		require.Equal(t, "logs", d.Get("output_detail.0.telemetry_type"))
		ctx := context.Background()
		attrs := map[string]interface{}{
			"project_name": "test-project", "logtail_config_name": "test-config", "input_type": "file", "output_type": "LogService",
			"input_detail": `{"filePattern":"new*.log","key":["field1"],"filterRegex":["404"]}`, "log_sample": "",
			"output_detail": []interface{}{map[string]interface{}{"logstore_name": "test-store"}},
		}
		config := sdkterraform.NewResourceConfigRaw(attrs)
		diff, err := r.Diff(ctx, d.State(), config, client)
		require.NoError(t, err)
		require.NotNil(t, diff)
		require.False(t, diff.RequiresNew(), "changing input_detail and log_sample must not replace the config")
		state, diags := r.Apply(ctx, d.State(), diff, client)
		require.False(t, diags.HasError(), "%v", diags)
		require.Equal(t, id, state.ID)
		const normalized = `{"filePattern":"new*.log","key":["field1"],"filterRegex":["404"]}`
		require.JSONEq(t, normalized, state.Attributes["input_detail"])
		require.Empty(t, state.Attributes["log_sample"])
		unchanged, err := r.Diff(ctx, state, config, client)
		require.NoError(t, err)
		if unchanged != nil {
			require.NotContains(t, unchanged.Attributes, "input_detail")
		}

		attrs["input_detail"] = `{"filePattern":"new*.log","key":["field1"],"filterRegex":[404]}`
		typedDiff, err := r.Diff(ctx, state, sdkterraform.NewResourceConfigRaw(attrs), client)
		require.NoError(t, err)
		require.NotNil(t, typedDiff)
		require.Contains(t, typedDiff.Attributes, "input_detail")

		delete(attrs, "input_detail")
		attrs["log_sample"] = "another sample"
		diff, err = r.Diff(ctx, state, sdkterraform.NewResourceConfigRaw(attrs), client)
		require.NoError(t, err)
		require.NotNil(t, diff)
		require.False(t, diff.RequiresNew())
		state, diags = r.Apply(ctx, state, diff, client)
		require.False(t, diags.HasError(), "%v", diags)
		require.Equal(t, id, state.ID)
		require.JSONEq(t, normalized, state.Attributes["input_detail"])

		mu.Lock()
		defer mu.Unlock()
		detail := map[string]interface{}{"filePattern": "new*.log", "key": []interface{}{"field1"}, "filterRegex": []interface{}{"404"}}
		require.Equal(t, []map[string]interface{}{
			{"configName": "test-config", "inputType": "file", "outputType": "LogService", "inputDetail": detail, "outputDetail": output, "logSample": ""},
			{"configName": "test-config", "inputType": "file", "outputType": "LogService", "inputDetail": detail, "outputDetail": output, "logSample": "another sample"},
		}, writes)
		return
	}
	t.Fatal("alicloud_sls_logtail_config is not registered")
}

func TestUnitAliCloudSlsLogtailConfigTimestampDiffSuppress(t *testing.T) {
	cases := []struct {
		name     string
		old      string
		new      string
		existing bool
		expected bool
	}{
		{"existing resource suppresses decimal readback diff", "1797180237", "1700000000", true, true},
		{"existing resource suppresses non-decimal configured timestamp", "1797180237", "2025-01-01T00:00:00Z", true, true},
		{"existing resource suppresses empty readback", "", "1700000000", true, true},
		{"existing resource suppresses zero readback", "0", "1700000000", true, true},
		{"existing resource suppresses non-numeric readback", "none", "1700000000", true, true},
		{"existing resource keeps identical timestamps unsuppressed", "1700000000", "1700000000", true, false},
		{"existing resource suppresses removed configured timestamp", "1700000000", "", true, true},
		{"create plan keeps configured timestamp", "", "1700000000", false, false},
		{"create plan with zero old keeps configured timestamp", "0", "1700000000", false, false},
		{"create plan keeps non-decimal configured timestamp", "", "2025-01-01T00:00:00Z", false, false},
	}
	resourceSchema := acctest.Provider.ResourcesMap["alicloud_sls_logtail_config"].Schema
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, resourceSchema, map[string]interface{}{})
			if c.existing {
				d.SetId("project-for-logtail-terraform:config")
			}
			for _, field := range []string{"create_time", "last_modify_time"} {
				if got := resourceSchema[field].DiffSuppressFunc(field, c.old, c.new, d); got != c.expected {
					t.Fatalf("%s suppress(%q, %q) = %v, want %v", field, c.old, c.new, got, c.expected)
				}
			}
		})
	}
}

func TestUnitAliCloudSlsLogtailConfigTimestampSchema(t *testing.T) {
	resourceSchema := acctest.Provider.ResourcesMap["alicloud_sls_logtail_config"].Schema
	for _, field := range []string{"create_time", "last_modify_time"} {
		attr, ok := resourceSchema[field]
		if !ok {
			t.Fatalf("schema field %q is missing", field)
		}
		if !attr.Optional || !attr.Computed || !attr.ForceNew {
			t.Fatalf("schema field %q must stay Optional+Computed+ForceNew, got optional=%v computed=%v forceNew=%v", field, attr.Optional, attr.Computed, attr.ForceNew)
		}
		if attr.DiffSuppressFunc == nil {
			t.Fatalf("schema field %q must declare a DiffSuppressFunc", field)
		}
	}
}

func TestUnitAliCloudSlsLogtailConfigOutputDetailDiffSuppress(t *testing.T) {
	outputDetailSchema := acctest.Provider.ResourcesMap["alicloud_sls_logtail_config"].Schema["output_detail"].Elem.(*schema.Resource)
	endpointDiffSuppress := outputDetailSchema.Schema["endpoint"].DiffSuppressFunc
	regionDiffSuppress := outputDetailSchema.Schema["region"].DiffSuppressFunc

	endpointCases := []struct {
		name   string
		old    string
		new    string
		expect bool
	}{
		{"server zone suffix, generic config", "cn-hangzhou-c-intranet.log.aliyuncs.com", "cn-hangzhou-intranet.log.aliyuncs.com", true},
		{"server zone suffix, generic public config", "cn-hangzhou-c.log.aliyuncs.com", "cn-hangzhou.log.aliyuncs.com", true},
		{"server zone suffix with other network suffix", "cn-hangzhou-c-share.log.aliyuncs.com", "cn-hangzhou-share.log.aliyuncs.com", true},
		{"config adds zone suffix", "cn-hangzhou-intranet.log.aliyuncs.com", "cn-hangzhou-c-intranet.log.aliyuncs.com", false},
		{"different zone suffixes", "cn-hangzhou-c-intranet.log.aliyuncs.com", "cn-hangzhou-b-intranet.log.aliyuncs.com", false},
		{"different regions", "cn-hangzhou-c-intranet.log.aliyuncs.com", "cn-shanghai-intranet.log.aliyuncs.com", false},
		{"different network suffix", "cn-hangzhou-c-intranet.log.aliyuncs.com", "cn-hangzhou-vpc.log.aliyuncs.com", false},
		{"server zone suffix, same non-default domain", "cn-hangzhou-c-intranet.log.alibabacloud.com", "cn-hangzhou-intranet.log.alibabacloud.com", true},
		{"different domain suffix", "cn-hangzhou-c-intranet.log.aliyuncs.com", "cn-hangzhou-intranet.log.alibabacloud.com", false},
		{"custom domain with single-letter host component", "logs-a.example.com", "logs.example.com", false},
		{"custom domain with SLS-like host", "logs-a.log.example.com", "logs.log.example.com", false},
		{"zone qualifier outside supported position", "cn-hangzhou-c-intranet-extra.log.aliyuncs.com", "cn-hangzhou-intranet-extra.log.aliyuncs.com", false},
		{"identical custom domain", "logs-a.example.com", "logs-a.example.com", true},
		{"identical values", "cn-hangzhou-c-intranet.log.aliyuncs.com", "cn-hangzhou-c-intranet.log.aliyuncs.com", true},
	}
	for _, c := range endpointCases {
		t.Run(c.name, func(t *testing.T) {
			if got := endpointDiffSuppress("output_detail.0.endpoint", c.old, c.new, nil); got != c.expect {
				t.Fatalf("endpoint suppress(%q, %q) = %v, want %v", c.old, c.new, got, c.expect)
			}
		})
	}

	regionCases := []struct {
		name   string
		old    string
		new    string
		expect bool
	}{
		{"server zone suffix, generic config", "cn-hangzhou-c", "cn-hangzhou", true},
		{"config adds zone suffix", "cn-hangzhou", "cn-hangzhou-c", false},
		{"different zone suffixes", "cn-hangzhou-c", "cn-hangzhou-b", false},
		{"different regions", "cn-hangzhou-c", "cn-shanghai", false},
		{"region ending with a word", "cn-wuhan-lr-c", "cn-wuhan-lr", true},
		{"numeric region", "ap-southeast-1-c", "ap-southeast-1", true},
	}
	for _, c := range regionCases {
		t.Run(c.name, func(t *testing.T) {
			if got := regionDiffSuppress("output_detail.0.region", c.old, c.new, nil); got != c.expect {
				t.Fatalf("region suppress(%q, %q) = %v, want %v", c.old, c.new, got, c.expect)
			}
		})
	}
}

const slsLogtailConfigTestInputDetail = `{\"adjustTimezone\":false,\"delayAlarmBytes\":0,\"delaySkipBytes\":0,\"discardNonUtf8\":false,\"discardUnmatch\":true,\"dockerFile\":false,\"enableRawLog\":false,\"enableTag\":false,\"fileEncoding\":\"utf8\",\"filePattern\":\"access*.log\",\"filterKey\":[\"key1\"],\"filterRegex\":[\"regex1\"],\"key\":[\"key1\",\"key2\"],\"localStorage\":true,\"logBeginRegex\":\".*\",\"logPath\":\"/var/log/httpd\",\"logTimezone\":\"\",\"logType\":\"common_reg_log\",\"maxDepth\":1000,\"maxSendRate\":-1,\"mergeType\":\"topic\",\"preserve\":true,\"preserveDepth\":0,\"priority\":0,\"regex\":\"(w+)(s+)\",\"sendRateExpire\":0,\"sensitive_keys\":[],\"tailExisted\":false,\"timeFormat\":\"%Y/%m/%d %H:%M:%S\",\"timeKey\":\"time\",\"topicFormat\":\"none\"}`

// Test Sls LogtailConfig. >>> Resource test cases, automatically generated.
// Case Logtailconfig_terraform_覆盖度 10828
func TestAccAliCloudSlsLogtailConfig_basic10828(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_sls_logtail_config.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudSlsLogtailConfigMap10828)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return sls.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeSlsLogtailConfig")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := tfacctest.RandomWithPrefix("tf-testacc-sls-governance")
	t.Logf("SLS governance test project: %s", name)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudSlsLogtailConfigBasicDependence10828)
	inputDetail := slsLogtailConfigTestInputDetail
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"logtail_config_name": name,
					"input_type":          "file",
					"project_name":        "${alicloud_log_project.defaultuA28zS.project_name}",
					"output_detail": []map[string]interface{}{
						{
							"logstore_name":  "${alicloud_log_store.target.logstore_name}",
							"telemetry_type": "logs",
						},
					},
					"output_type":  "LogService",
					"input_detail": inputDetail,
					//"input_detail": map[string]interface{}{
					//	"\"logType\"":       "common_reg_log",
					//	"\"logPath\"":       "/var/log/httpd",
					//	"\"filePattern\"":   "access*.log",
					//	"\"localStorage\"":  true,
					//	"\"timeFormat\"":    "%Y/%m/%d %H:%M:%S",
					//	"\"logBeginRegex\"": ".*",
					//	"\"regex\"":         "(w+)(s+)",
					//	"\"key\"":           "[\\\"key1\\\",\\\"key2\\\"]",
					//	"\"filterKey\"":     "[\\\"key1\\\"]",
					//	"\"filterRegex\"":   "[\\\"regex1\\\"]",
					//	"\"fileEncoding\"":  "utf8",
					//	"\"topicFormat\"":   "none",
					//},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"logtail_config_name": name,
						"input_type":          "file",
						"project_name":        acctest.CHECKSET,
						"output_type":         "LogService",
					}),
					resource.TestCheckResourceAttr(resourceId, "output_detail.0.telemetry_type", "logs"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate)},
				},
				Config: testAccConfig(map[string]interface{}{
					"log_sample":   "updated log sample",
					"input_detail": strings.Replace(inputDetail, "access*.log", "events*.log", 1),
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "log_sample", "updated log sample"),
					resource.TestCheckResourceAttr(resourceId, "output_detail.0.telemetry_type", "logs"),
					resource.TestCheckResourceAttrWith(resourceId, "input_detail", func(value string) error {
						var detail struct {
							FilePattern string `json:"filePattern"`
							TimeFormat  string `json:"timeFormat"`
						}
						if err := json.Unmarshal([]byte(value), &detail); err != nil {
							return err
						}
						if detail.FilePattern != "events*.log" || detail.TimeFormat != "%Y/%m/%d %H:%M:%S" {
							return fmt.Errorf("unexpected filePattern %q or timeFormat %q", detail.FilePattern, detail.TimeFormat)
						}
						return nil
					}),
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

func TestAccAliCloudSlsLogtailConfig_attributes(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_sls_logtail_config.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudSlsLogtailConfigMap10828)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return sls.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeSlsLogtailConfig")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccsls%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudSlsLogtailConfigBasicDependence10828)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"logtail_config_name": name,
					"input_type":          "file",
					"project_name":        "${alicloud_log_project.defaultuA28zS.project_name}",
					"create_time":         "1700000000",
					"last_modify_time":    1700000000,
					"log_sample":          "test-sample-log-content",
					"output_detail": []map[string]interface{}{
						{
							"logstore_name": "${alicloud_log_store.target.logstore_name}",
							"endpoint":      "cn-hangzhou-intranet.log.aliyuncs.com",
							"region":        "cn-hangzhou",
						},
					},
					"output_type":  "LogService",
					"input_detail": "{\\\"adjustTimezone\\\":false,\\\"delayAlarmBytes\\\":0,\\\"delaySkipBytes\\\":0,\\\"discardNonUtf8\\\":false,\\\"discardUnmatch\\\":true,\\\"dockerFile\\\":false,\\\"enableRawLog\\\":false,\\\"enableTag\\\":false,\\\"fileEncoding\\\":\\\"utf8\\\",\\\"filePattern\\\":\\\"access*.log\\\",\\\"filterKey\\\":[\\\"key1\\\"],\\\"filterRegex\\\":[\\\"regex1\\\"],\\\"key\\\":[\\\"key1\\\",\\\"key2\\\"],\\\"localStorage\\\":true,\\\"logBeginRegex\\\":\\\".*\\\",\\\"logPath\\\":\\\"/var/log/httpd\\\",\\\"logTimezone\\\":\\\"\\\",\\\"logType\\\":\\\"common_reg_log\\\",\\\"maxDepth\\\":1000,\\\"maxSendRate\\\":-1,\\\"mergeType\\\":\\\"topic\\\",\\\"preserve\\\":true,\\\"preserveDepth\\\":0,\\\"priority\\\":0,\\\"regex\\\":\\\"(w+)(s+)\\\",\\\"sendRateExpire\\\":0,\\\"sensitive_keys\\\":[],\\\"tailExisted\\\":false,\\\"timeFormat\\\":\\\"%Y/%m/%d %H:%M:%S\\\",\\\"timeKey\\\":\\\"time\\\",\\\"topicFormat\\\":\\\"none\\\"}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"logtail_config_name": name,
						"input_type":          "file",
						"project_name":        acctest.CHECKSET,
						"output_type":         "LogService",
						"create_time":         acctest.CHECKSET,
						"last_modify_time":    acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(nil),
				PlanOnly: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"create_time": "2025-01-01T00:00:00Z",
				}),
				PlanOnly: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccAliCloudSlsLogtailConfig_outputDetailConvergence(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_sls_logtail_config.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudSlsLogtailConfigMap10828)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return sls.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeSlsLogtailConfig")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := tfacctest.RandomWithPrefix("tf-testacc-sls-convergence")
	t.Logf("SLS convergence test project: %s", name)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudSlsLogtailConfigBasicDependence10828)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"logtail_config_name": name,
					"input_type":          "file",
					"project_name":        "${alicloud_log_project.defaultuA28zS.project_name}",
					"output_detail": []map[string]interface{}{
						{
							"logstore_name":  "${alicloud_log_store.target.logstore_name}",
							"endpoint":       "cn-hangzhou-intranet.log.aliyuncs.com",
							"region":         "cn-hangzhou",
							"telemetry_type": "logs",
						},
					},
					"output_type":  "LogService",
					"input_detail": slsLogtailConfigTestInputDetail,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"logtail_config_name": name,
						"input_type":          "file",
						"project_name":        acctest.CHECKSET,
						"output_type":         "LogService",
						"create_time":         acctest.CHECKSET,
						"last_modify_time":    acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttr(resourceId, "output_detail.0.telemetry_type", "logs"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(nil),
				PlanOnly: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"output_detail": []map[string]interface{}{
						{
							"logstore_name":  "${alicloud_log_store.target.logstore_name}",
							"endpoint":       "cn-shanghai-intranet.log.aliyuncs.com",
							"region":         "cn-shanghai",
							"telemetry_type": "logs",
						},
					},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
			},
		},
	})
}

var AlicloudSlsLogtailConfigMap10828 = map[string]string{}

func AlicloudSlsLogtailConfigBasicDependence10828(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "project_name" {
  default = "project-for-logtail-terraform"
}

resource "alicloud_log_project" "defaultuA28zS" {
  description         = "project for terrafrom test"
  project_name        = var.name
  recycle_bin_enabled = false
}

resource "alicloud_log_store" "target" {
  project_name     = alicloud_log_project.defaultuA28zS.project_name
  logstore_name    = "test"
  retention_period = 7
  shard_count      = 2
}
`, name)
}

// Test Sls LogtailConfig. <<< Resource test cases, automatically generated.
