package sls_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"

	sls "github.com/aliyun/aliyun-log-go-sdk"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	slssvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/sls"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/denverdino/aliyungo/cs"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/stretchr/testify/require"
)

func TestAccAliCloudSlsProject_governanceRedundancyZRS(t *testing.T) {
	const resourceID = "alicloud_log_project.default"
	name := tfacctest.RandomWithPrefix("tf-testacc-sls-governance")
	t.Logf("SLS governance test project: %s", name)
	testAccConfig := acctest.ResourceTestAccConfig(resourceID, name, resourceLogProjectConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Hangzhou})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"project_name":         name,
					"description":          "Terraform SLS ZRS acceptance test",
					"data_redundancy_type": "ZRS",
				}),
				Check: resource.TestCheckResourceAttr(resourceID, "data_redundancy_type", "ZRS"),
			},
			{ResourceName: resourceID, ImportState: true, ImportStateVerify: true},
		},
	})
}

func TestAccAliCloudSlsProject_governanceRecycleBin(t *testing.T) {
	const resourceID = "alicloud_log_project.default"
	name := tfacctest.RandomWithPrefix("tf-testacc-sls-governance")
	t.Logf("SLS governance test project: %s", name)
	testAccConfig := acctest.ResourceTestAccConfig(resourceID, name, resourceLogProjectConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { acctest.PreCheck(t) },
		ProviderFactories: acctest.SDKProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"project_name":        name,
					"description":         "Terraform SLS recycle bin acceptance test",
					"recycle_bin_enabled": true,
				}),
				Check: resource.TestCheckResourceAttr(resourceID, "recycle_bin_enabled", "true"),
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceID, plancheck.ResourceActionUpdate)},
				},
				Config: testAccConfig(map[string]interface{}{
					"recycle_bin_enabled": false,
				}),
				Check: resource.TestCheckResourceAttr(resourceID, "recycle_bin_enabled", "false"),
			},
			{ResourceName: resourceID, ImportState: true, ImportStateVerify: true},
		},
	})
}

func logProjectResource(t *testing.T) *schema.Resource {
	t.Helper()
	return slsSDKResource(t, "alicloud_log_project")
}

func slsSDKResource(t *testing.T, name string) *schema.Resource {
	t.Helper()
	for _, registration := range slssvc.ServicePackage().SDKResources {
		if registration.TypeName == name {
			return registration.Factory()
		}
	}
	t.Fatalf("%s is not registered", name)
	return nil
}

func TestUnitAliCloudLogProjectPolicyValidation(t *testing.T) {
	r := logProjectResource(t)
	for _, tc := range []struct {
		name, policy string
		wantError    bool
	}{
		{"empty_string", "", false},
		{"empty_object", "{}", false},
		{"numeric_condition", `{"Condition":{"NumericEquals":{"count":1e400}}}`, false},
		{"malformed", `{"Statement":}`, true},
		{"trailing_document", `{} {}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diags := r.Validate(sdkterraform.NewResourceConfigRaw(map[string]interface{}{
				"project_name": "test-project", "policy": tc.policy,
			}))
			require.Equal(t, tc.wantError, diags.HasError(), "%v", diags)
			if tc.wantError {
				require.Contains(t, diags[0].Summary, "policy")
				require.Contains(t, diags[0].Summary, "JSON")
			}
		})
	}
}

func TestUnitAliCloudLogProjectDataRedundancyTypeValidation(t *testing.T) {
	r := logProjectResource(t)
	for _, tc := range []struct {
		name, value string
		wantError   bool
	}{
		{"lrs", "LRS", false},
		{"zrs", "ZRS", false},
		{"empty", "", true},
		{"lowercase", "zrs", true},
		{"unknown", "XYZ", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diags := r.Validate(sdkterraform.NewResourceConfigRaw(map[string]interface{}{
				"project_name": "test-project", "data_redundancy_type": tc.value,
			}))
			require.Equal(t, tc.wantError, diags.HasError(), "%v", diags)
		})
	}
}

// TestUnitAliCloudLogProjectDataRedundancyTypeCreate pins the CreateProject
// request body on the wire: an explicit data_redundancy_type must be sent as
// dataRedundancyType, and an omitted argument must leave the key absent.
// Cloud ACC cannot discriminate here: in multi-AZ regions (the ACC fixture
// regions) the service reports ZRS regardless of the sent value, so this
// mock test is the evidence that the provider actually transmits the field.
func TestUnitAliCloudLogProjectDataRedundancyTypeCreate(t *testing.T) {
	r := logProjectResource(t)
	for _, tc := range []struct {
		name      string
		explicit  bool
		wantValue string
	}{
		{"sends_explicit_value", true, "ZRS"},
		{"omits_when_unset", false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var createBody map[string]interface{}
			var mu sync.Mutex
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				switch request.Method + " " + request.URL.Path {
				case "POST /":
					body, err := io.ReadAll(request.Body)
					if err != nil {
						t.Error(err)
					}
					decoded := make(map[string]interface{})
					if err := json.Unmarshal(body, &decoded); err != nil {
						t.Errorf("CreateProject body is not JSON: %s", body)
					}
					createBody = decoded
				case "GET /":
					fmt.Fprint(w, `{"projectName":"test-project","dataRedundancyType":"ZRS"}`)
				case "GET /tags":
					fmt.Fprint(w, `{"tagResources":[]}`)
				case "GET /policy":
					fmt.Fprint(w, `{}`)
				default:
					t.Errorf("unexpected request %s %s", request.Method, request.URL.Path)
					http.NotFound(w, request)
				}
			}))
			defer server.Close()

			// Both SLS clients use project-prefixed hostnames. Route them to the local API.
			t.Setenv("HTTP_PROXY", server.URL)
			credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").SetAccessKeyId("test-ak").SetAccessKeySecret("test-sk"))
			require.NoError(t, err)
			conf := config.Config{
				RegionId:             "cn-hangzhou",
				AccountType:          "Domestic",
				Credential:           credential,
				AccessKey:            "test-ak",
				SecretKey:            "test-sk",
				SkipRegionValidation: true,
				Protocol:             "http",
				Endpoints:            new(sync.Map),
				SignVersion:          new(sync.Map),
			}
			client, err := client.NewClient(&conf)
			require.NoError(t, err)
			proxy, err := url.Parse(server.URL)
			require.NoError(t, err)
			conf.Endpoints.Store("sls", "sls.invalid:"+proxy.Port())
			_, err = client.WithLogClient(func(c *sls.Client) (interface{}, error) {
				c.Endpoint = "http://sls.invalid"
				transport := &http.Transport{Proxy: http.ProxyURL(proxy)}
				t.Cleanup(transport.CloseIdleConnections)
				c.SetHTTPClient(&http.Client{Transport: transport})
				return nil, nil
			})
			require.NoError(t, err)

			attrs := map[string]interface{}{"project_name": "test-project"}
			redundancy := cty.NullVal(cty.String)
			if tc.explicit {
				attrs["data_redundancy_type"] = tc.wantValue
				redundancy = cty.StringVal(tc.wantValue)
			}
			ctx := context.Background()
			diff, err := r.Diff(ctx, nil, sdkterraform.NewResourceConfigRaw(attrs), client)
			require.NoError(t, err)
			require.NotNil(t, diff)
			diff.RawConfig = cty.ObjectVal(map[string]cty.Value{"data_redundancy_type": redundancy})
			state, diags := r.Apply(ctx, nil, diff, client)
			require.False(t, diags.HasError(), "%v", diags)
			require.Equal(t, "test-project", state.ID)

			mu.Lock()
			body := createBody
			mu.Unlock()
			require.NotNil(t, body)
			require.Equal(t, "test-project", body["projectName"])
			if tc.explicit {
				require.Equal(t, tc.wantValue, body["dataRedundancyType"])
			} else {
				require.NotContains(t, body, "dataRedundancyType")
			}
			require.Equal(t, "ZRS", state.Attributes["data_redundancy_type"])
		})
	}
}

func logProjectUnitRawConfigValue(r *schema.Resource, attrs map[string]interface{}) cty.Value {
	schemaType := r.CoreConfigSchema().ImpliedType()
	values := make(map[string]cty.Value, len(schemaType.AttributeTypes()))
	for name, attrType := range schemaType.AttributeTypes() {
		values[name] = cty.NullVal(attrType)
	}
	for key, value := range attrs {
		switch typed := value.(type) {
		case string:
			values[key] = cty.StringVal(typed)
		case bool:
			values[key] = cty.BoolVal(typed)
		}
	}
	return cty.ObjectVal(values)
}

func newLogProjectUnitClient(t *testing.T, server *httptest.Server) *client.AliyunClient {
	t.Helper()
	t.Setenv("HTTP_PROXY", server.URL)
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").SetAccessKeyId("test-ak").SetAccessKeySecret("test-sk"))
	require.NoError(t, err)
	conf := config.Config{
		RegionId:             "cn-hangzhou",
		AccountType:          "Domestic",
		Credential:           credential,
		AccessKey:            "test-ak",
		SecretKey:            "test-sk",
		SkipRegionValidation: true,
		Protocol:             "http",
		Endpoints:            new(sync.Map),
		SignVersion:          new(sync.Map),
	}
	c, err := client.NewClient(&conf)
	require.NoError(t, err)
	proxy, err := url.Parse(server.URL)
	require.NoError(t, err)
	conf.Endpoints.Store("sls", "sls.invalid:"+proxy.Port())
	_, err = c.WithLogClient(func(lc *sls.Client) (interface{}, error) {
		lc.Endpoint = "http://sls.invalid"
		transport := &http.Transport{Proxy: http.ProxyURL(proxy)}
		t.Cleanup(transport.CloseIdleConnections)
		lc.SetHTTPClient(&http.Client{Transport: transport})
		return nil, nil
	})
	require.NoError(t, err)
	return c
}

// TestUnitAliCloudLogProjectRecycleBinEnabledCreate pins the CreateProject
// request body on the wire: an explicitly configured recycle_bin_enabled value
// (including false) must be sent as recycleBinEnabled, while an omitted
// argument must leave the key absent.
func TestUnitAliCloudLogProjectRecycleBinEnabledCreate(t *testing.T) {
	r := logProjectResource(t)
	boolPtr := func(v bool) *bool { return &v }
	for _, tc := range []struct {
		name          string
		configured    *bool
		wantInRequest bool
		wantValue     bool
	}{
		{"omits_when_unset", nil, false, false},
		{"sends_explicit_false", boolPtr(false), true, false},
		{"sends_explicit_true", boolPtr(true), true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var createBody map[string]interface{}
			var mu sync.Mutex
			remoteRecycle := false
			if tc.configured != nil {
				remoteRecycle = *tc.configured
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				switch request.Method + " " + request.URL.Path {
				case "POST /":
					body, err := io.ReadAll(request.Body)
					if err != nil {
						t.Error(err)
					}
					decoded := make(map[string]interface{})
					if err := json.Unmarshal(body, &decoded); err != nil {
						t.Errorf("CreateProject body is not JSON: %s", body)
					}
					createBody = decoded
					fmt.Fprint(w, `{}`)
				case "GET /":
					fmt.Fprintf(w, `{"projectName":"test-project","recycleBinEnabled":%t}`, remoteRecycle)
				case "GET /tags":
					fmt.Fprint(w, `{"tagResources":[]}`)
				case "GET /policy":
					fmt.Fprint(w, `{}`)
				default:
					t.Errorf("unexpected request %s %s", request.Method, request.URL.Path)
					http.NotFound(w, request)
				}
			}))
			defer server.Close()

			cli := newLogProjectUnitClient(t, server)
			attrs := map[string]interface{}{"project_name": "test-project"}
			if tc.configured != nil {
				attrs["recycle_bin_enabled"] = *tc.configured
			}
			config := sdkterraform.NewResourceConfigRaw(attrs)
			diff, err := r.Diff(context.Background(), nil, config, cli)
			require.NoError(t, err)
			diff.RawConfig = logProjectUnitRawConfigValue(r, attrs)
			state, diags := r.Apply(context.Background(), nil, diff, cli)
			require.False(t, diags.HasError(), "%v", diags)

			mu.Lock()
			body := createBody
			mu.Unlock()
			require.NotNil(t, body)
			require.Equal(t, "test-project", body["projectName"])
			if tc.wantInRequest {
				require.Contains(t, body, "recycleBinEnabled")
				require.Equal(t, tc.wantValue, body["recycleBinEnabled"])
			} else {
				require.NotContains(t, body, "recycleBinEnabled")
			}
			require.Equal(t, fmt.Sprintf("%t", remoteRecycle), state.Attributes["recycle_bin_enabled"])
		})
	}
}

func TestUnitAliCloudLogProjectRecycleBinRefreshPreservesState(t *testing.T) {
	var mu sync.Mutex
	reads := 0
	responses := []string{`,"recycleBinEnabled":true`, ``, `,"recycleBinEnabled":null`, `,"recycleBinEnabled":false`}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch req.Method + " " + req.URL.Path {
		case "GET /":
			if reads >= len(responses) {
				t.Error("unexpected Project read")
				http.NotFound(w, req)
				return
			}
			fmt.Fprintf(w, `{"projectName":"test-project"%s}`, responses[reads])
			reads++
		case "GET /tags":
			fmt.Fprint(w, `{"tagResources":[]}`)
		case "GET /policy":
			fmt.Fprint(w, `{}`)
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			http.NotFound(w, req)
		}
	}))
	defer server.Close()
	client := newSLSMockClient(t, server.URL)
	r := logProjectResource(t)
	d := r.Data(nil)
	d.SetId("test-project")
	config := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"project_name": d.Id(), "recycle_bin_enabled": true})
	for _, want := range []string{"true", "true", "true", "false"} {
		require.NoError(t, r.Read(d, client))
		state := d.State()
		require.Equal(t, want, state.Attributes["recycle_bin_enabled"])
		diff, err := r.Diff(context.Background(), state, config, client)
		require.NoError(t, err)
		if want == "true" {
			if diff != nil {
				require.NotContains(t, diff.Attributes, "recycle_bin_enabled")
			}
		} else {
			require.NotNil(t, diff)
			require.Contains(t, diff.Attributes, "recycle_bin_enabled")
		}
		d = r.Data(state)
	}
}

// TestUnitAliCloudLogProjectRecycleBinEnabledUpdate pins the UpdateProject
// request body on the wire across multi-step transitions: a description-only
// update omits an unset recycle_bin_enabled, an explicit recycle_bin_enabled
// change is sent together with the required description, and an unrelated
// update after removing the argument keeps the remote value without writing
// the field back.
func TestUnitAliCloudLogProjectRecycleBinEnabledUpdate(t *testing.T) {
	r := logProjectResource(t)
	boolPtr := func(v bool) *bool { return &v }
	type expectedPut struct {
		called  bool
		desc    string
		recycle *bool
	}
	for _, tc := range []struct {
		name      string
		steps     []map[string]interface{}
		wantPuts  []expectedPut
		wantState map[string]string
	}{
		{
			name: "description_only_update_omits_unset_recycle",
			steps: []map[string]interface{}{
				{"project_name": "test-project", "description": "one"},
				{"project_name": "test-project", "description": "two"},
			},
			wantPuts: []expectedPut{{called: true, desc: "two", recycle: nil}},
			wantState: map[string]string{
				"description":         "two",
				"recycle_bin_enabled": "false",
			},
		},
		{
			name: "recycle_change_sends_description_and_value",
			steps: []map[string]interface{}{
				{"project_name": "test-project", "recycle_bin_enabled": false},
				{"project_name": "test-project", "recycle_bin_enabled": true},
				{"project_name": "test-project", "recycle_bin_enabled": false},
			},
			wantPuts: []expectedPut{
				{called: true, desc: "", recycle: boolPtr(true)},
				{called: true, desc: "", recycle: boolPtr(false)},
			},
			wantState: map[string]string{
				"recycle_bin_enabled": "false",
			},
		},
		{
			name: "removed_recycle_survives_unrelated_update",
			steps: []map[string]interface{}{
				{"project_name": "test-project", "recycle_bin_enabled": true},
				{"project_name": "test-project"},
				{"project_name": "test-project", "description": "two"},
			},
			wantPuts: []expectedPut{
				{called: false},
				{called: true, desc: "two", recycle: nil},
			},
			wantState: map[string]string{
				"description":         "two",
				"recycle_bin_enabled": "true",
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var putBodies []map[string]interface{}
			var mu sync.Mutex
			remoteRecycle := false
			if configured, ok := tc.steps[0]["recycle_bin_enabled"].(bool); ok {
				remoteRecycle = configured
			}
			remoteDesc, _ := tc.steps[0]["description"].(string)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				switch request.Method + " " + request.URL.Path {
				case "POST /":
					fmt.Fprint(w, `{}`)
				case "PUT /":
					body, err := io.ReadAll(request.Body)
					if err != nil {
						t.Error(err)
					}
					decoded := make(map[string]interface{})
					if err := json.Unmarshal(body, &decoded); err != nil {
						t.Errorf("UpdateProject body is not JSON: %s", body)
					}
					putBodies = append(putBodies, decoded)
					if v, ok := decoded["description"].(string); ok {
						remoteDesc = v
					}
					if v, ok := decoded["recycleBinEnabled"].(bool); ok {
						remoteRecycle = v
					}
					fmt.Fprint(w, `{}`)
				case "GET /":
					fmt.Fprintf(w, `{"projectName":"test-project","description":%q,"recycleBinEnabled":%t}`, remoteDesc, remoteRecycle)
				case "GET /tags":
					fmt.Fprint(w, `{"tagResources":[]}`)
				case "GET /policy":
					fmt.Fprint(w, `{}`)
				default:
					t.Errorf("unexpected request %s %s", request.Method, request.URL.Path)
					http.NotFound(w, request)
				}
			}))
			defer server.Close()

			cli := newLogProjectUnitClient(t, server)
			firstConfig := sdkterraform.NewResourceConfigRaw(tc.steps[0])
			diff, err := r.Diff(context.Background(), nil, firstConfig, cli)
			require.NoError(t, err)
			diff.RawConfig = logProjectUnitRawConfigValue(r, tc.steps[0])
			state, diags := r.Apply(context.Background(), nil, diff, cli)
			require.False(t, diags.HasError(), "%v", diags)

			for index, step := range tc.steps[1:] {
				mu.Lock()
				putsBefore := len(putBodies)
				mu.Unlock()
				stepConfig := sdkterraform.NewResourceConfigRaw(step)
				diff, err = r.Diff(context.Background(), state, stepConfig, cli)
				require.NoError(t, err)
				if diff != nil && len(diff.Attributes) > 0 {
					diff.RawConfig = logProjectUnitRawConfigValue(r, step)
					state, diags = r.Apply(context.Background(), state, diff, cli)
					require.False(t, diags.HasError(), "%v", diags)
				}
				mu.Lock()
				stepBodies := append([]map[string]interface{}(nil), putBodies[putsBefore:]...)
				mu.Unlock()
				want := tc.wantPuts[index]
				if !want.called {
					require.Empty(t, stepBodies, "transition %d: expected no UpdateProject call", index+1)
					continue
				}
				require.Len(t, stepBodies, 1, "transition %d: expected one UpdateProject call", index+1)
				require.Equal(t, want.desc, stepBodies[0]["description"])
				if want.recycle != nil {
					require.Contains(t, stepBodies[0], "recycleBinEnabled")
					require.Equal(t, *want.recycle, stepBodies[0]["recycleBinEnabled"])
				} else {
					require.NotContains(t, stepBodies[0], "recycleBinEnabled")
				}
			}

			mu.Lock()
			finalRecycle := remoteRecycle
			mu.Unlock()
			for key, want := range tc.wantState {
				require.Equal(t, want, state.Attributes[key])
			}
			require.Equal(t, fmt.Sprintf("%t", finalRecycle), state.Attributes["recycle_bin_enabled"])
		})
	}
}

func TestUnitAliCloudLogProjectPolicyDiff(t *testing.T) {
	r := logProjectResource(t)
	const policy = `{"Version":"1","Statement":[{"Effect":"Deny","Action":["log:PostLogStoreLogs"],"Resource":"acs:log:*:*:project/test-project/*"}]}`
	for _, tc := range []struct {
		name       string
		old, new   string
		wantChange bool
	}{
		{"whitespace", policy, "\n  " + strings.ReplaceAll(policy, ",", ",\n  ") + "\n", false},
		{"key_order", policy, `{"Statement":[{"Resource":"acs:log:*:*:project/test-project/*","Action":["log:PostLogStoreLogs"],"Effect":"Deny"}],"Version":"1"}`, false},
		{"changed_action", policy, strings.ReplaceAll(policy, "log:PostLogStoreLogs", "log:GetLogStoreLogs"), true},
		{"remove_policy", policy, "", true},
		{"set_policy", "", policy, true},
		{"invalid_json", policy, "{invalid", true},
		{"omitted_vs_empty_object", "{  }", "", false},
		{"empty_string_vs_empty_object", "", "{}", false},
		{"null_is_not_empty_object", "null", "{}", true},
		{"distinct_integer_conditions", `{"limit":9007199254740992}`, `{"limit":9007199254740993}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
				"project_name": "test-project", "policy": tc.old,
			})
			d.SetId("test-project")
			diff, err := r.Diff(context.Background(), d.State(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{
				"project_name": "test-project", "policy": tc.new,
			}), nil)
			if err != nil {
				t.Fatal(err)
			}
			changed := diff != nil && diff.Attributes["policy"] != nil
			if changed != tc.wantChange {
				t.Fatalf("policy changed = %t, want %t; diff = %#v", changed, tc.wantChange, diff)
			}
		})
	}
}

func TestUnitAliCloudLogProjectPolicyLifecycle(t *testing.T) {
	const project = "test-project"
	const policy = `{"Version":"1","Statement":[{"Effect":"Deny","Action":["log:PostLogStoreLogs"],"Resource":"*"}]}`
	r := logProjectResource(t)
	for _, tc := range []struct {
		name, remote, config, method, want string
	}{
		{"restore_external_deletion", "{}", policy, http.MethodPost, policy},
		{"remove_argument", policy, "", http.MethodDelete, "{}"},
		{"set_empty_object", policy, "{ }", http.MethodDelete, "{}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			remote := tc.remote
			var writes []string
			var mu sync.Mutex
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				switch request.Method + " " + request.URL.Path {
				case "GET /":
					fmt.Fprint(w, `{"projectName":"test-project"}`)
				case "GET /tags":
					fmt.Fprint(w, `{"tagResources":[]}`)
				case "GET /policy":
					fmt.Fprint(w, remote)
				case "POST /policy":
					body, err := io.ReadAll(request.Body)
					if err != nil {
						t.Error(err)
					}
					remote = string(body)
					writes = append(writes, request.Method)
				case "DELETE /policy":
					remote = "{}"
					writes = append(writes, request.Method)
				default:
					t.Errorf("unexpected request %s %s", request.Method, request.URL.Path)
					http.NotFound(w, request)
				}
			}))
			defer server.Close()

			// Both SLS clients use project-prefixed hostnames. Route them to the local API.
			client := newSLSMockClient(t, server.URL)

			ctx := context.Background()
			d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"project_name": project, "policy": policy})
			d.SetId(project)
			require.NoError(t, r.Read(d, client))
			require.Equal(t, tc.remote, d.Get("policy"))
			attrs := map[string]interface{}{"project_name": project}
			if tc.config != "" {
				attrs["policy"] = tc.config
			}
			config := sdkterraform.NewResourceConfigRaw(attrs)
			state := d.State()
			diff, err := r.Diff(ctx, state, config, client)
			require.NoError(t, err)
			require.NotNil(t, diff)
			require.Contains(t, diff.Attributes, "policy")
			result, diags := r.Apply(ctx, state, diff, client)
			require.False(t, diags.HasError(), "%v", diags)
			mu.Lock()
			methods := append([]string(nil), writes...)
			mu.Unlock()
			require.Equal(t, []string{tc.method}, methods)
			require.Equal(t, tc.want, result.Attributes["policy"])
			diff, err = r.Diff(ctx, result, config, client)
			require.NoError(t, err)
			if diff != nil {
				require.NotContains(t, diff.Attributes, "policy")
			}
		})
	}
}

func TestUnitAliCloudLogProjectGovernanceFields(t *testing.T) {
	const project = "test-project"
	const description = "existing description"
	r := logProjectResource(t)
	for _, tc := range []struct {
		name          string
		create        bool
		configured    cty.Value
		createWithLRS bool
		changeDesc    bool
		ignoreRecycle bool
		wantWrite     map[string]interface{}
	}{
		{"create_omitted", true, cty.NullVal(cty.Bool), false, false, false, map[string]interface{}{"projectName": project, "description": description}},
		{"create_false_and_lrs", true, cty.False, true, false, false, map[string]interface{}{"projectName": project, "description": description, "recycleBinEnabled": false, "dataRedundancyType": "LRS"}},
		{"update_false", false, cty.False, false, false, false, map[string]interface{}{"description": description, "recycleBinEnabled": false}},
		{"update_description_only", false, cty.NullVal(cty.Bool), false, true, false, map[string]interface{}{"description": "changed"}},
		{"update_description_without_resending_unchanged_setting", false, cty.True, false, true, false, map[string]interface{}{"description": "changed"}},
		{"update_description_ignoring_recycle_bin", false, cty.False, false, true, true, map[string]interface{}{"description": "changed"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var writes []map[string]interface{}
			remoteDesc, recycle := description, true
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				switch req.Method + " " + req.URL.Path {
				case "POST /", "PUT /":
					var body map[string]interface{}
					if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
						t.Error(err)
						http.Error(w, "invalid JSON", http.StatusBadRequest)
						return
					}
					writes = append(writes, body)
					remoteDesc, _ = body["description"].(string)
					if enabled, ok := body["recycleBinEnabled"].(bool); ok {
						recycle = enabled
					}
					fmt.Fprint(w, `{}`)
				case "GET /":
					fmt.Fprintf(w, `{"projectName":%q,"description":%q,"recycleBinEnabled":%t,"dataRedundancyType":"LRS"}`, project, remoteDesc, recycle)
				case "GET /tags":
					fmt.Fprint(w, `{"tagResources":[]}`)
				case "GET /policy":
					fmt.Fprint(w, `{}`)
				default:
					t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
					http.NotFound(w, req)
				}
			}))
			defer server.Close()
			client := newSLSMockClient(t, server.URL)
			ctx := context.Background()
			desiredDesc := description
			if tc.changeDesc {
				desiredDesc = "changed"
			}
			attrs := map[string]interface{}{"project_name": project, "description": desiredDesc}
			redundancy := cty.NullVal(cty.String)
			if tc.createWithLRS {
				attrs["data_redundancy_type"] = "LRS"
				redundancy = cty.StringVal("LRS")
			}
			if !tc.configured.IsNull() {
				attrs["recycle_bin_enabled"] = tc.ignoreRecycle || tc.configured.True()
			}
			config := sdkterraform.NewResourceConfigRaw(attrs)
			var state *sdkterraform.InstanceState
			if !tc.create {
				d := r.Data(nil)
				d.SetId(project)
				require.NoError(t, r.Read(d, client))
				state = d.State()
				require.Equal(t, "true", state.Attributes["recycle_bin_enabled"])
			}
			diff, err := r.Diff(ctx, state, config, client)
			require.NoError(t, err)
			require.NotNil(t, diff)
			diff.RawConfig = cty.ObjectVal(map[string]cty.Value{"data_redundancy_type": redundancy, "recycle_bin_enabled": tc.configured})
			if !tc.create {
				require.False(t, diff.RequiresNew())
				diff.RawState = cty.ObjectVal(map[string]cty.Value{"recycle_bin_enabled": cty.True})
				if tc.ignoreRecycle {
					diff.RawPlan = diff.RawState
				}
			}
			result, diags := r.Apply(ctx, state, diff, client)
			require.False(t, diags.HasError(), "%v", diags)
			mu.Lock()
			got := append([]map[string]interface{}(nil), writes...)
			mu.Unlock()
			require.Equal(t, []map[string]interface{}{tc.wantWrite}, got)
			require.Equal(t, project, result.ID)
			require.Equal(t, "LRS", result.Attributes["data_redundancy_type"])
			require.Equal(t, fmt.Sprint(tc.ignoreRecycle || tc.configured.IsNull() || tc.configured.True()), result.Attributes["recycle_bin_enabled"])
			require.Equal(t, desiredDesc, result.Attributes["description"])
			next, err := r.Diff(ctx, result, config, client)
			require.NoError(t, err)
			if next != nil {
				require.NotContains(t, next.Attributes, "data_redundancy_type")
				require.NotContains(t, next.Attributes, "recycle_bin_enabled")
			}
		})
	}
}

func TestUnitAliCloudLogProjectRedundancyPlan(t *testing.T) {
	r := logProjectResource(t)
	d := r.Data(nil)
	d.SetId("test-project")
	require.NoError(t, d.Set("project_name", "test-project"))
	require.NoError(t, d.Set("data_redundancy_type", "LRS"))
	config := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"project_name": "test-project", "data_redundancy_type": "ZRS"})
	diff, err := r.Diff(context.Background(), d.State(), config, nil)
	require.NoError(t, err)
	require.True(t, diff.RequiresNew())
	invalid := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"project_name": "test-project", "data_redundancy_type": "invalid"})
	require.True(t, r.Validate(invalid).HasError())
}

func newSLSMockClient(t *testing.T, endpoint string) *client.AliyunClient {
	t.Helper()
	t.Setenv("HTTP_PROXY", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").SetAccessKeyId("test-ak").SetAccessKeySecret("test-sk"))
	require.NoError(t, err)
	conf := config.Config{
		RegionId:             "cn-hangzhou",
		AccountType:          "Domestic",
		Credential:           credential,
		AccessKey:            "test-ak",
		SecretKey:            "test-sk",
		SkipRegionValidation: true,
		Protocol:             "http",
		Endpoints:            new(sync.Map),
		SignVersion:          new(sync.Map),
	}
	client, err := client.NewClient(&conf)
	require.NoError(t, err)
	proxy, err := url.Parse(endpoint)
	require.NoError(t, err)
	conf.Endpoints.Store("sls", "sls.invalid:"+proxy.Port())
	_, err = client.WithLogClient(func(c *sls.Client) (interface{}, error) {
		c.Endpoint = "http://sls.invalid"
		transport := &http.Transport{Proxy: http.ProxyURL(proxy)}
		t.Cleanup(transport.CloseIdleConnections)
		c.SetHTTPClient(&http.Client{Transport: transport})
		return nil, nil
	})
	require.NoError(t, err)
	return client
}

func init() {
	resource.AddTestSweepers("alicloud_log_project", &resource.Sweeper{
		Name: "alicloud_log_project",
		F:    testSweepLogProjects,
	})
}

func testSweepLogProjects(region string) error {
	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
		"tf-example",
		"tf_example",
		"terraform-example",
		"tf_test_",
		"tf-test-",
		"k8s-log-",
		"dbaudit",
		"kms-log-",
	}
	return testSweepLogProjectsWithPrefixAndSuffix(region, prefixes, []string{})
}

func testSweepLogProjectsWithPrefixAndSuffix(region string, prefixes, suffixes []string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	client := rawClient.(*client.AliyunClient)

	raw, err := client.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
		return slsClient.ListProject()
	})
	if err != nil {
		log.Printf("[ERROR] Error retrieving Log Projects: %s", errs.WrapError(err))
	}
	names, _ := raw.([]string)

	for _, v := range names {
		name := v
		skip := true
		if !sweep.SweepAll() {
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
					skip = false
					break
				}
			}
			if skip {
				for _, suffix := range suffixes {
					if strings.HasSuffix(strings.ToLower(name), strings.ToLower(suffix)) {
						skip = false
						break
					}
				}
			}
			// Sweep the project which from the k8s cluster
			if skip && strings.HasPrefix(name, "k8s-log-") {
				k8sId := strings.TrimPrefix(name, "k8s-log-")
				raw, err := client.WithCsClient(func(csClient *cs.Client) (interface{}, error) {
					return csClient.DescribeCluster(k8sId)
				})
				if err != nil {
					if errs.IsExpectedErrors(err, []string{"ErrorClusterNotFound"}) {
						skip = false
					} else {
						log.Printf("[ERROR] DescribeCluster got an error: %#v", err)
					}
				} else {
					cluster, _ := raw.(cs.ClusterType)
					if strings.HasPrefix(strings.ToLower(cluster.Name), "tf-testacc") || strings.HasPrefix(strings.ToLower(cluster.Name), "tf_testacc") {
						skip = false
					}
				}
			}
			if skip {
				log.Printf("[INFO] Skipping Log Project: %s", name)
				continue
			}
		}
		log.Printf("[INFO] Deleting Log Project: %s", name)
		_, err := client.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
			return nil, slsClient.DeleteProject(name)
		})
		if err != nil {
			log.Printf("[ERROR] Failed to delete Log Project (%s): %s", name, err)
		}
	}
	return nil
}
func TestAccAliCloudLogProject_basic(t *testing.T) {
	var v *sls.LogProject
	resourceId := "alicloud_log_project.default"
	ra := acctest.ResourceAttrInit(resourceId, logProjectMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacclogproject-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogProjectConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name": name,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "tf unit test",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "tf unit test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "tf unit test update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "tf unit test update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": acctest.REMOVEKEY,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy": `{\"Version\":\"1\",\"Statement\":[{\"Resource\":\"acs:log:*:*:project/exampleproject/*\",\"Effect\":\"Deny\",\"Action\":[\"log:PostLogStoreLogs\"],\"Condition\":{\"StringNotLike\":{\"acs:SourceVpc\":[\"vpc-*\"]}}}]}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy": "{\"Version\":\"1\",\"Statement\":[{\"Resource\":\"acs:log:*:*:project/exampleproject/*\",\"Effect\":\"Deny\",\"Action\":[\"log:PostLogStoreLogs\"],\"Condition\":{\"StringNotLike\":{\"acs:SourceVpc\":[\"vpc-*\"]}}}]}",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy": acctest.REMOVEKEY,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudLogProject_tags(t *testing.T) {
	var v *sls.LogProject
	resourceId := "alicloud_log_project.default"
	ra := acctest.ResourceAttrInit(resourceId, logProjectMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacclogproject-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogProjectConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name": name,
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"key1": "value1",
						"Key2": "Value2",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":    "2",
						"tags.key1": "value1",
						"tags.Key2": "Value2",
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"key1-update": "value1-update",
						"Key2-update": "Value2-update",
						"key3-new":    "value3-new",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":           "3",
						"tags.key1-update": "value1-update",
						"tags.Key2-update": "Value2-update",
						"tags.key3-new":    "value3-new",
						"tags.key1":        acctest.REMOVEKEY,
						"tags.Key2":        acctest.REMOVEKEY,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudLogProject_multi(t *testing.T) {
	var v *sls.LogProject
	resourceId := "alicloud_log_project.default.4"
	ra := acctest.ResourceAttrInit(resourceId, logProjectMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacclogproject-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogProjectConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":  name + "${count.index}",
					"count": "5",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
		},
	})
}

func TestAccAliCloudLogProject_dataRedundancyType(t *testing.T) {
	var v *sls.LogProject
	resourceId := "alicloud_log_project.default"
	ra := acctest.ResourceAttrInit(resourceId, logProjectMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacclogproject-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogProjectConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// Default creation without data_redundancy_type: the service
				// applies the region default (ZRS in multi-AZ regions such as
				// cn-beijing and cn-hangzhou, LRS in single-AZ regions), so
				// only assert that the read-back value is a valid enum value.
				Config: testAccConfig(map[string]interface{}{
					"project_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"project_name": name,
					}),
					resource.TestMatchResourceAttr(resourceId, "data_redundancy_type", regexp.MustCompile(`^(LRS|ZRS)$`)),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Explicit ZRS creation: in regions whose default is LRS the
				// config differs from the state and the ForceNew replacement
				// is exercised here; in multi-AZ regions such as cn-beijing
				// and cn-hangzhou the service already applied ZRS by default,
				// so the config matches the state and the project reads back
				// ZRS. An explicit-LRS step is intentionally not tested: in
				// multi-AZ regions the service applies ZRS even when LRS is
				// requested explicitly, which would leave a permanent diff
				// (ForceNew plus a read-back value that never matches the
				// config), so the plan would never converge.
				Config: testAccConfig(map[string]interface{}{
					"project_name":         name,
					"data_redundancy_type": "ZRS",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"project_name":         name,
						"data_redundancy_type": "ZRS",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudLogProject_recycleBinEnabled(t *testing.T) {
	var v *sls.LogProject
	resourceId := "alicloud_log_project.default"
	ra := acctest.ResourceAttrInit(resourceId, logProjectMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacclogproject-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogProjectConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"project_name":        name,
					"recycle_bin_enabled": true,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"project_name":        name,
						"recycle_bin_enabled": "true",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"project_name":        name,
					"recycle_bin_enabled": false,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"project_name":        name,
						"recycle_bin_enabled": "false",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"project_name":        name,
					"recycle_bin_enabled": true,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"project_name":        name,
						"recycle_bin_enabled": "true",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"project_name":        name,
					"recycle_bin_enabled": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"project_name":        name,
						"recycle_bin_enabled": "true",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "tf unit test",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":         "tf unit test",
						"recycle_bin_enabled": "true",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"recycle_bin_enabled": false,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":         "tf unit test",
						"recycle_bin_enabled": "false",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func resourceLogProjectConfigDependence(name string) string {
	return ""
}

var logProjectMap = map[string]string{
	"name": acctest.CHECKSET,
}

// Test Sls Project. >>> Resource test cases, automatically generated.
// Case 4209
func TestAccAliCloudSlsProject_basic4209(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_log_project.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudSlsProjectMap4209)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeSlsProject")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sslsproject%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudSlsProjectBasicDependence4209)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"project_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"project_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "${var.project_desc}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "${var.project_desc2}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description":       "${var.project_desc}",
					"project_name":      name + "update",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":       acctest.CHECKSET,
						"project_name":      name + "update",
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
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

var AlicloudSlsProjectMap4209 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AlicloudSlsProjectBasicDependence4209(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "project_desc2" {
  default = "test2"
}

variable "project_desc" {
  default = "project for test"
}

variable "project_name" {
  default = "project-test-2023823"
}

data "alicloud_resource_manager_resource_groups" "default" {}


`, name)
}

// Case 4209  twin
func TestAccAliCloudSlsProject_basic4209_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_log_project.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudSlsProjectMap4209)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeSlsProject")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sslsproject%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudSlsProjectBasicDependence4209)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description":       "${var.project_desc2}",
					"project_name":      name,
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":       acctest.CHECKSET,
						"project_name":      name,
						"resource_group_id": acctest.CHECKSET,
						"tags.%":            "2",
						"tags.Created":      "TF",
						"tags.For":          "Test",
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

// Test Sls Project. <<< Resource test cases, automatically generated.

// TestAccAliCloudSlsProject_signVersionV4 is the path-A representative for
// v4 signature regression testing. It exercises the SDK v2 client.Do("Sls",
// ...) path under a provider configured with sign_version.sls = "v4" (and
// sign_version.oss = "v4"), matching the real-world provider.tf that first
// surfaced the bug:
//
//	provider "alicloud" {
//	  region = "cn-hangzhou"
//	  endpoints { log = "cn-hangzhou-acdr-ut-3.log.aliyuncs.com" }
//	  sign_version { sls = "v4" oss = "v4" }
//	}
//
// Prior to the fix in applyOpenapiSignVersion, sign_version.sls was silently
// dropped, and the acdr-ut endpoint rejected every request with
// SignatureVersionNotSupported. This test pins the hardened wiring against
// a real acdr-ut endpoint end-to-end.
//
// The companion path-B representative is TestAccAlicloudLogMachineGroup_-
// signVersionV4 (alicloud/resource_alicloud_log_machine_group_test.go),
// which exercises the legacy WithLogClient path. See that test's doc
// comment for the full coverage map across all 22 alicloud_sls_* /
// alicloud_log_* resources.
//
// The endpoint is hard-coded to cn-hangzhou-acdr-ut-3.log.aliyuncs.com
// because only a v4-only endpoint is a meaningful environment for this
// test: public regional endpoints (<region>.log.aliyuncs.com) accept v1
// and have inconsistent v4 coverage across individual SLS APIs (we
// empirically saw GetProjectPolicy return "ParameterInvalid: The signing
// region in credential is invalid" under v4 against eu-central-1 even
// though the credential-scope region matched the endpoint), which would
// produce flakes unrelated to the provider wiring we are actually testing.
// Running this test requires ALICLOUD_ACCESS_KEY whose account has access
// to cn-hangzhou-acdr-ut-3.
func TestAccAliCloudSlsProject_signVersionV4(t *testing.T) {
	t.Skip("CI accounts receive 401 Unauthorized / AccessKeyId not found from cn-hangzhou-acdr-ut-3.log.aliyuncs.com; re-enable after endpoint access is restored")

	var v map[string]interface{}
	resourceId := "alicloud_log_project.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudSlsProjectMap4209)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeSlsProject")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sslsprojv4%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudSlsProjectSignVersionV4Dependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"project_name": name,
					"description":  "${var.project_desc}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"project_name": name,
						"description":  acctest.CHECKSET,
					}),
				),
			},
			// ImportState is intentionally omitted: Terraform SDK v1's
			// EvalImportStateVerify builds a fresh eval context for the
			// post-import refresh, and inline `provider "alicloud" {...}`
			// blocks do not reliably propagate custom endpoints /
			// sign_version into it — Read then hits the default endpoint
			// and returns ProjectNotExist. The signature-version wiring is
			// already validated end-to-end by the Create step above and
			// unit-tested in TestApplyOpenapiSignVersion /
			// TestApplyLogClientSignVersion.
		},
	})
}

// AlicloudSlsProjectSignVersionV4Dependence injects an inline provider block
// targeting a v4-only SLS endpoint (cn-hangzhou-acdr-ut-3) so the test
// exercises the end-to-end wiring schema -> config.SignVersion -> openapi
// client that applyOpenapiSignVersion is responsible for.
//
// The endpoint, region and sign_version are all hard-coded. They must stay
// consistent: v4 signing puts a credential-scope region into the signature
// that the server validates against the endpoint-derived region — if the
// two drift (e.g. provider.region = "eu-central-1" but endpoint points at
// cn-hangzhou-acdr-ut-3) the server returns "ParameterInvalid: The signing
// region in credential is invalid". The provider code already derives the
// credential-scope region from the endpoint; the provider.region here is
// the account-level region the acdr-ut endpoint belongs to.
func AlicloudSlsProjectSignVersionV4Dependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

variable "project_desc" {
  default = "tf acc test for sls sign_version v4"
}

provider "alicloud" {
  skip_region_validation = true
  region = "cn-hangzhou-acdr-ut-3"
  endpoints {
    log = "cn-hangzhou-acdr-ut-3.log.aliyuncs.com"
  }
  sign_version {
    sls = "v4"
    oss = "v4"
  }
}
`, name)
}

func logProjectAssumeRoleDependence(name string) string {
	return fmt.Sprintf(`
data "alicloud_caller_identity" "current" {}

resource "alicloud_ram_role" "log_project" {
  role_name = "%[1]s"
  assume_role_policy_document = jsonencode({
    Version = "1"
    Statement = [{
      Effect = "Allow"
      Action = "sts:AssumeRole"
      Principal = { RAM = [data.alicloud_caller_identity.current.arn] }
    }]
  })
}

resource "alicloud_ram_policy" "log_project" {
  policy_name = "%[1]s"
  policy_document = jsonencode({
    Version = "1"
    Statement = [{
      Effect = "Allow"
      Action = ["log:*"]
      Resource = ["acs:log:*:${data.alicloud_caller_identity.current.account_id}:project/%[1]s"]
    }, {
      Effect = "Allow"
      Action = ["log:ListTagResources"]
      Resource = ["*"]
    }]
  })
}

resource "alicloud_ram_role_policy_attachment" "log_project" {
  role_name = alicloud_ram_role.log_project.role_name
  policy_name = alicloud_ram_policy.log_project.policy_name
  policy_type = alicloud_ram_policy.log_project.type
}

provider "alicloudalt" {
  assume_role {
    role_arn = alicloud_ram_role.log_project.arn
    session_name = "terraform-log-project-test"
  }
}

data "alicloud_caller_identity" "assumed" {
  provider = alicloudalt
  depends_on = [alicloud_ram_role_policy_attachment.log_project]
}
`, name)
}

// TestAccAliCloudProviderLog verifies the alicloud provider assume_role block.
func TestAccAliCloudProviderLog(t *testing.T) {
	var v *sls.LogProject
	resourceId := "alicloud_log_project.default"
	ra := acctest.ResourceAttrInit(resourceId, logProjectMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testacc%slogproject-%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, logProjectAssumeRoleDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactoriesAlternate(),
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":       name,
					"provider":   "alicloudalt",
					"depends_on": []string{"alicloud_ram_role_policy_attachment.log_project"},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_caller_identity.assumed", "identity_type", "AssumedRoleUser"),
					testAccCheck(map[string]string{
						"name": name,
					}),
				),
			},
		},
	})
}
