package adb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

func TestUnitAdbSslReadyState(t *testing.T) {
	cases := []struct {
		name       string
		sslEnabled string
		object     map[string]interface{}
		expected   string
	}{
		{
			name:       "ready_with_both_fields",
			sslEnabled: "true",
			object: map[string]interface{}{
				"ConnectionString": "conn-ssl.example.com",
				"ExpireTime":       "2026-12-01T00:00:00Z",
			},
			expected: "true",
		},
		{
			name:       "missing_connection_string",
			sslEnabled: "true",
			object: map[string]interface{}{
				"ExpireTime": "2026-12-01T00:00:00Z",
			},
			expected: "provisioning",
		},
		{
			name:       "nil_connection_string",
			sslEnabled: "true",
			object: map[string]interface{}{
				"ConnectionString": nil,
				"ExpireTime":       "2026-12-01T00:00:00Z",
			},
			expected: "provisioning",
		},
		{
			name:       "empty_connection_string",
			sslEnabled: "true",
			object: map[string]interface{}{
				"ConnectionString": "",
				"ExpireTime":       "2026-12-01T00:00:00Z",
			},
			expected: "provisioning",
		},
		{
			name:       "missing_expire_time",
			sslEnabled: "true",
			object: map[string]interface{}{
				"ConnectionString": "conn-ssl.example.com",
			},
			expected: "provisioning",
		},
		{
			name:       "nil_expire_time",
			sslEnabled: "true",
			object: map[string]interface{}{
				"ConnectionString": "conn-ssl.example.com",
				"ExpireTime":       nil,
			},
			expected: "provisioning",
		},
		{
			name:       "empty_expire_time",
			sslEnabled: "true",
			object: map[string]interface{}{
				"ConnectionString": "conn-ssl.example.com",
				"ExpireTime":       "",
			},
			expected: "provisioning",
		},
		{
			name:       "disabled_ssl",
			sslEnabled: "false",
			object:     map[string]interface{}{},
			expected:   "false",
		},
		{
			name:       "disabled_ssl_with_stale_fields",
			sslEnabled: "false",
			object: map[string]interface{}{
				"ConnectionString": "stale-conn",
				"ExpireTime":       "stale-time",
			},
			expected: "false",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result := sslReadyState(c.sslEnabled, c.object)
			assert.Equal(t, c.expected, result)
		})
	}
}

// TestUnitAdbSslWaiterPendingStates locks in the waiter tolerance for the
// previous boolean SSL state: the pending list must contain the
// pre-modification value for the direction of the change, so a stale first
// read after ModifyDBClusterSSL keeps polling instead of failing the waiter
// with UnexpectedStateError.
func TestUnitAdbSslWaiterPendingStates(t *testing.T) {
	assert.Equal(t, []string{"provisioning", "false"}, sslWaiterPendingStates("true"))
	assert.Equal(t, []string{"provisioning", "true"}, sslWaiterPendingStates("false"))
}

// TestUnitAdbSslWaiterSequences replays the observed SSL state sequences
// through the real Plugin SDK state-change waiter configured with the
// production pending-state list: false → provisioning → true when enabling
// (the first read may still report the pre-enable false, then the
// certificate is provisioning) and true → false when disabling (the first
// read may still report the pre-disable true with complete certificate
// metadata). The waiter must poll through every scripted observation and
// reach the target state. MinTimeout, Delay and PollInterval are shortened
// to keep the unit test fast; they do not affect which states are
// tolerated. No cloud credentials are required.
func TestUnitAdbSslWaiterSequences(t *testing.T) {
	cases := []struct {
		name     string
		target   string
		sequence []string
	}{
		{
			name:     "enable tolerates stale false then provisioning",
			target:   "true",
			sequence: []string{"false", "provisioning", "true"},
		},
		{
			name:     "disable tolerates stale true",
			target:   "false",
			sequence: []string{"true", "false"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			remaining := make([]string, len(c.sequence))
			copy(remaining, c.sequence)
			refresh := func() (interface{}, string, error) {
				state := remaining[0]
				remaining = remaining[1:]
				return map[string]interface{}{"SSLEnabled": state}, state, nil
			}
			stateConf := &retry.StateChangeConf{
				Pending:      sslWaiterPendingStates(c.target),
				Target:       []string{c.target},
				Refresh:      refresh,
				Timeout:      10 * time.Second,
				Delay:        0,
				MinTimeout:   time.Millisecond,
				PollInterval: time.Millisecond,
			}
			_, err := stateConf.WaitForStateContext(context.Background())
			assert.NoError(t, err)
			assert.Empty(t, remaining, "every scripted observation must be consumed by the waiter")
		})
	}
}

// TestUnitAdbDbClusterLakeVersionCreateRestoreRequestMapping drives the real
// Create function (create → Running waiter → Update tail → Read) against a
// local RPC server and pins the restore attributes' request mapping:
// source_db_cluster_id, backup_set_id, restore_type and restore_to_time are
// send-only inputs of CreateDBCluster, so the only real evidence for them is
// the Create request body. The ACC case
// TestAccAliCloudADBDBClusterLakeVersion_restore cannot verify this mapping
// against the real cloud without a real source cluster and backup set: the
// Update path has no branch for these attributes and the Describe API does
// not return them, so a deleted Create mapping would leave that ACC green.
// This test fails if any of the four mappings is removed. No cloud
// credentials are required: the waiter and Read are served by the same local
// server (DescribeDBClusterAttribute returns Running immediately). It also
// pins the RoutingControllerNodeSize/RoutingControllerNodeCountPaid Create
// mappings: the pair is required together for an RC purchase, and a dropped
// mapping only surfaces in the cloud as a 400 at Create.
func TestUnitAdbDbClusterLakeVersionCreateRestoreRequestMapping(t *testing.T) {
	res := ResourceAdbDbClusterLakeVersion()
	rawConfig := map[string]interface{}{
		"db_cluster_version":                 "5.0",
		"vpc_id":                             "vpc-mock",
		"vswitch_id":                         "vsw-mock",
		"zone_id":                            "cn-hangzhou-h",
		"payment_type":                       "PayAsYouGo",
		"compute_resource":                   "16ACU",
		"storage_resource":                   "0ACU",
		"source_db_cluster_id":               "am-source",
		"backup_set_id":                      "bs-123",
		"restore_type":                       "backup",
		"restore_to_time":                    "2026-01-01T00:00:00Z",
		"routing_controller_node_size":       "4",
		"routing_controller_node_count_paid": 2,
	}
	diff, err := res.Diff(context.Background(), nil, sdktf.NewResourceConfigRaw(rawConfig), nil)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = adbLakeVersionRawConfigValue(t, res, rawConfig)
	d, err := schema.InternalMap(res.Schema).Data(nil, diff)
	if err != nil {
		t.Fatal(err)
	}
	d.MarkNewResource()
	for key, value := range rawConfig {
		assert.Nil(t, d.Set(key, value))
	}

	clusterId := "am-bp1mockrestore0001"
	cluster := map[string]interface{}{
		"DBClusterId":     clusterId,
		"DBClusterStatus": "Running",
		"DBVersion":       "5.0",
		"VPCId":           "vpc-mock",
		"VSwitchId":       "vsw-mock",
		"ZoneId":          "cn-hangzhou-h",
		"PayType":         "Postpaid",
		"ComputeResource": "16ACU",
		"StorageResource": "0ACU",
		"Engine":          "ADB",
	}

	var requestMutex sync.Mutex
	var createQuery, createBody url.Values
	createCaptured := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		var response map[string]interface{}
		switch r.Form.Get("Action") {
		case "CreateDBCluster":
			requestMutex.Lock()
			createQuery = r.URL.Query()
			createBody = r.PostForm
			createCaptured = true
			requestMutex.Unlock()
			response = map[string]interface{}{"DBClusterId": clusterId}
		case "DescribeDBClusterAttribute":
			response = map[string]interface{}{
				"Items": map[string]interface{}{
					"DBCluster": []interface{}{cluster},
				},
			}
		case "DescribeClusterAccessWhiteList":
			response = map[string]interface{}{
				"Items": map[string]interface{}{
					"IPArray": []interface{}{
						map[string]interface{}{"SecurityIPList": "127.0.0.1"},
					},
				},
			}
		case "DescribeDBClusterSSL":
			response = map[string]interface{}{"SSLEnabled": false}
		default:
			t.Errorf("unexpected action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			response = map[string]interface{}{"Code": "UnexpectedAction"}
		}
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	clientConfig := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	rawClient, err := tfclient.NewClient(clientConfig)
	if err != nil {
		t.Fatalf("building the local client failed: %s", err)
	}
	endpoints.Store("adb", endpoint)

	assert.Nil(t, ResourceAdbDbClusterLakeVersionCreate(d, rawClient))
	assert.Equal(t, clusterId, d.Id())

	requestMutex.Lock()
	captured := createCaptured
	query := createQuery
	body := createBody
	requestMutex.Unlock()
	assert.True(t, captured, "CreateDBCluster request was not captured")
	assert.Equal(t, "am-source", body.Get("SourceDbClusterId"))
	assert.Equal(t, "bs-123", body.Get("BackupSetId"))
	assert.Equal(t, "backup", body.Get("RestoreType"))
	assert.Equal(t, "2026-01-01T00:00:00Z", body.Get("RestoreToTime"))
	for _, key := range []string{"SourceDbClusterId", "BackupSetId", "RestoreType", "RestoreToTime"} {
		assert.NotContains(t, query, key)
	}
	// The RC pair is required together for an RC purchase: pin both Create
	// mappings so removing either one fails here, mirroring the cloud-side
	// InvalidParameter.RoutingControllerNodeSize rejection that broke the
	// twin/restore ACC cases before the fields existed.
	assert.Equal(t, "4", body.Get("RoutingControllerNodeSize"))
	assert.Equal(t, "2", body.Get("RoutingControllerNodeCountPaid"))
	for _, key := range []string{"RoutingControllerNodeSize", "RoutingControllerNodeCountPaid"} {
		assert.NotContains(t, query, key)
	}
}

func adbLakeVersionRawConfigValue(t *testing.T, res *schema.Resource, config map[string]interface{}) cty.Value {
	t.Helper()
	attrTypes := res.CoreConfigSchema().ImpliedType().AttributeTypes()
	attrs := make(map[string]cty.Value, len(attrTypes))
	for name, attrType := range attrTypes {
		attrs[name] = cty.NullVal(attrType)
	}
	for key, raw := range config {
		attrType, ok := attrTypes[key]
		if !ok {
			t.Fatalf("unknown schema attribute %q", key)
		}
		switch {
		case attrType.Equals(cty.String):
			attrs[key] = cty.StringVal(fmt.Sprint(raw))
		case attrType.Equals(cty.Number):
			value, ok := raw.(int)
			if !ok {
				t.Fatalf("attribute %q expects int, got %T", key, raw)
			}
			attrs[key] = cty.NumberIntVal(int64(value))
		case attrType.Equals(cty.Bool):
			value, ok := raw.(bool)
			if !ok {
				t.Fatalf("attribute %q expects bool, got %T", key, raw)
			}
			attrs[key] = cty.BoolVal(value)
		default:
			t.Fatalf("unsupported attribute type for %q", key)
		}
	}
	return cty.ObjectVal(attrs)
}

func newADBLakeVersionUnitClient(t *testing.T, serverURL string) *tfclient.AliyunClient {
	t.Helper()
	for _, name := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(name, "")
	}
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("unit-test-access-key").SetAccessKeySecret("unit-test-access-key-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(serverURL, "http://")
	rawClient, err := tfclient.NewClient(&config.Config{
		AccessKey: "unit-test-access-key", SecretKey: "unit-test-access-key-secret", Credential: credential,
		RegionId: "cn-beijing", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("adb", endpoint)
	return rawClient
}

func adbLakeVersionRunningClusterResponse(clusterId string) string {
	return `{"Items":{"DBCluster":[{"DBClusterId":"` + clusterId + `","DBClusterStatus":"Running","DBVersion":"5.0","PayType":"Postpaid","VPCId":"vpc-mock","VSwitchId":"vsw-mock","ZoneId":"cn-beijing-h","ComputeResource":"16ACU","StorageResource":"0ACU","Engine":"ADB"}]}}`
}

func TestUnitAdbDbClusterLakeVersionCreateRoutingControllerUnconfigured(t *testing.T) {
	res := ResourceAdbDbClusterLakeVersion()
	config := map[string]interface{}{
		"db_cluster_version": "5.0",
		"vpc_id":             "vpc-mock",
		"vswitch_id":         "vsw-mock",
		"zone_id":            "cn-beijing-h",
		"payment_type":       "PayAsYouGo",
		"compute_resource":   "16ACU",
		"storage_resource":   "0ACU",
	}
	diff, err := res.Diff(context.Background(), nil, sdktf.NewResourceConfigRaw(config), nil)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = adbLakeVersionRawConfigValue(t, res, config)
	d, err := schema.InternalMap(res.Schema).Data(nil, diff)
	if err != nil {
		t.Fatal(err)
	}
	d.MarkNewResource()
	for key, value := range config {
		if err := d.Set(key, value); err != nil {
			t.Fatal(err)
		}
	}
	clusterId := "am-rc-create-unconfigured"
	var mu sync.Mutex
	var createForm url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "CreateDBCluster":
			mu.Lock()
			createForm = r.PostForm
			mu.Unlock()
			_, _ = w.Write([]byte(`{"DBClusterId":"` + clusterId + `"}`))
		case "DescribeDBClusterAttribute":
			_, _ = w.Write([]byte(adbLakeVersionRunningClusterResponse(clusterId)))
		case "DescribeClusterAccessWhiteList":
			_, _ = w.Write([]byte(`{"Items":{"IPArray":[{"SecurityIPList":"127.0.0.1"}]}}`))
		case "DescribeDBClusterSSL":
			_, _ = w.Write([]byte(`{"SSLEnabled":false}`))
		default:
			t.Errorf("unexpected action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"UnexpectedAction","Message":"unexpected action"}`))
		}
	}))
	t.Cleanup(server.Close)
	client := newADBLakeVersionUnitClient(t, server.URL)
	if err := ResourceAdbDbClusterLakeVersionCreate(d, client); err != nil {
		t.Fatalf("create failed: %s", err)
	}
	mu.Lock()
	form := createForm
	mu.Unlock()
	if form.Has("RoutingControllerNodeSize") || form.Has("RoutingControllerNodeCountPaid") {
		t.Fatalf("unconfigured RC pair must not be sent on create: %v", form)
	}
}

func TestUnitAdbDbClusterLakeVersionUpdateRoutingControllerRequest(t *testing.T) {
	baseConfig := map[string]interface{}{
		"db_cluster_version":                 "5.0",
		"vpc_id":                             "vpc-mock",
		"vswitch_id":                         "vsw-mock",
		"zone_id":                            "cn-beijing-h",
		"payment_type":                       "PayAsYouGo",
		"compute_resource":                   "16ACU",
		"storage_resource":                   "0ACU",
		"routing_controller_node_size":       "4",
		"routing_controller_node_count_paid": 2,
	}
	cases := []struct {
		name         string
		mutate       func(map[string]interface{})
		wantSize     string
		wantCount    string
		wantNoRCPair bool
	}{
		{"explicit_zero_count", func(c map[string]interface{}) {
			c["routing_controller_node_count_paid"] = 0
		}, "4", "0", false},
		{"configured_pair", func(c map[string]interface{}) {
			c["routing_controller_node_size"] = "8"
			c["routing_controller_node_count_paid"] = 4
		}, "8", "4", false},
		{"size_only_uses_state_companion", func(c map[string]interface{}) {
			c["routing_controller_node_size"] = "8"
			delete(c, "routing_controller_node_count_paid")
		}, "8", "2", false},
		{"unrelated_update_omits_rc_pair", func(c map[string]interface{}) {
			c["compute_resource"] = "32ACU"
			delete(c, "routing_controller_node_size")
			delete(c, "routing_controller_node_count_paid")
		}, "", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := ResourceAdbDbClusterLakeVersion()
			dOld := schema.TestResourceDataRaw(t, res.Schema, baseConfig)
			dOld.SetId("am-rc-update")
			oldState := dOld.State()
			oldState.RawConfig = adbLakeVersionRawConfigValue(t, res, baseConfig)
			oldState.RawState = adbLakeVersionRawConfigValue(t, res, baseConfig)
			newConfig := make(map[string]interface{}, len(baseConfig))
			for key, value := range baseConfig {
				newConfig[key] = value
			}
			tc.mutate(newConfig)
			diff, err := res.Diff(context.Background(), oldState, sdktf.NewResourceConfigRaw(newConfig), nil)
			if err != nil {
				t.Fatal(err)
			}
			if diff.Empty() {
				t.Fatal("expected a non-empty update diff")
			}
			diff.RawConfig = adbLakeVersionRawConfigValue(t, res, newConfig)
			diff.RawState = oldState.RawState
			dUpdate, err := schema.InternalMap(res.Schema).Data(oldState, diff)
			if err != nil {
				t.Fatal(err)
			}
			var mu sync.Mutex
			var modifyForm url.Values
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "ModifyDBCluster":
					mu.Lock()
					modifyForm = r.PostForm
					mu.Unlock()
					_, _ = w.Write([]byte(`{}`))
				case "DescribeDBClusterAttribute":
					_, _ = w.Write([]byte(adbLakeVersionRunningClusterResponse("am-rc-update")))
				case "DescribeClusterAccessWhiteList":
					_, _ = w.Write([]byte(`{"Items":{"IPArray":[{"SecurityIPList":"127.0.0.1"}]}}`))
				case "DescribeDBClusterSSL":
					_, _ = w.Write([]byte(`{"SSLEnabled":false}`))
				default:
					t.Errorf("unexpected action: %s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"Code":"UnexpectedAction","Message":"unexpected action"}`))
				}
			}))
			t.Cleanup(server.Close)
			client := newADBLakeVersionUnitClient(t, server.URL)
			if err := ResourceAdbDbClusterLakeVersionUpdate(dUpdate, client); err != nil {
				t.Fatalf("update failed: %s", err)
			}
			mu.Lock()
			form := modifyForm
			mu.Unlock()
			if form == nil {
				t.Fatal("ModifyDBCluster was not called")
			}
			if tc.wantNoRCPair {
				if form.Has("RoutingControllerNodeSize") || form.Has("RoutingControllerNodeCountPaid") {
					t.Fatalf("unconfigured RC pair must not be sent on an unrelated update: %v", form)
				}
				return
			}
			if got := form.Get("RoutingControllerNodeSize"); got != tc.wantSize {
				t.Fatalf("RoutingControllerNodeSize = %q, want %q (form=%v)", got, tc.wantSize, form)
			}
			if got := form.Get("RoutingControllerNodeCountPaid"); got != tc.wantCount {
				t.Fatalf("RoutingControllerNodeCountPaid = %q, want %q (form=%v)", got, tc.wantCount, form)
			}
		})
	}
}

func TestUnitAdbDbClusterLakeVersionAuxiliaryReadNotFound(t *testing.T) {
	clusterId := "am-aux-404"
	for _, auxAction := range []string{"DescribeClusterAccessWhiteList", "DescribeDBClusterSSL"} {
		for _, tc := range []struct {
			name          string
			auxStatus     int
			auxCode       string
			confirmStatus int
			confirmCode   string
			wantErrCode   string
			wantCleared   bool
			wantDescribes int32
		}{
			{"bare_404_cluster_alive", http.StatusNotFound, "BillingRouteMissing", http.StatusBadRequest, "", "BillingRouteMissing", false, 2},
			{"bare_404_cluster_confirmed_absent", http.StatusNotFound, "BillingRouteMissing", http.StatusBadRequest, "InvalidDBClusterId.NotFound", "", true, 2},
			{"bare_404_confirm_not_absent", http.StatusNotFound, "BillingRouteMissing", http.StatusNotFound, "BillingRouteMissing", "BillingRouteMissing", false, 2},
			{"explicit_absent_code", http.StatusBadRequest, "InvalidDBClusterId.NotFound", http.StatusBadRequest, "InvalidDBClusterId.NotFound", "", true, 2},
		} {
			t.Run(auxAction+"/"+tc.name, func(t *testing.T) {
				var describes atomic.Int32
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if err := r.ParseForm(); err != nil {
						t.Error(err)
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					switch action := r.Form.Get("Action"); action {
					case "DescribeDBClusterAttribute":
						if describes.Add(1) == 1 || tc.confirmCode == "" {
							_, _ = w.Write([]byte(adbLakeVersionRunningClusterResponse(clusterId)))
							return
						}
						w.WriteHeader(tc.confirmStatus)
						_, _ = fmt.Fprintf(w, `{"Code":%q,"Message":"describe rejected"}`, tc.confirmCode)
					case "DescribeClusterAccessWhiteList":
						if auxAction == "DescribeClusterAccessWhiteList" {
							w.WriteHeader(tc.auxStatus)
							_, _ = fmt.Fprintf(w, `{"Code":%q,"Message":"aux query rejected"}`, tc.auxCode)
							return
						}
						_, _ = w.Write([]byte(`{"Items":{"IPArray":[{"SecurityIPList":"127.0.0.1"}]}}`))
					case "DescribeDBClusterSSL":
						if auxAction == "DescribeDBClusterSSL" {
							w.WriteHeader(tc.auxStatus)
							_, _ = fmt.Fprintf(w, `{"Code":%q,"Message":"aux query rejected"}`, tc.auxCode)
							return
						}
						_, _ = w.Write([]byte(`{"SSLEnabled":false}`))
					default:
						t.Errorf("unexpected action: %s", action)
						w.WriteHeader(http.StatusBadRequest)
						_, _ = w.Write([]byte(`{"Code":"UnexpectedAction","Message":"unexpected action"}`))
					}
				}))
				t.Cleanup(server.Close)
				client := newADBLakeVersionUnitClient(t, server.URL)
				res := ResourceAdbDbClusterLakeVersion()
				d := res.Data(nil)
				d.SetId(clusterId)
				err := ResourceAdbDbClusterLakeVersionRead(d, client)
				if tc.wantCleared {
					if err != nil {
						t.Fatalf("Read must converge when the cluster is absent: %s", err)
					}
					if d.Id() != "" {
						t.Fatalf("Read must clear the id for an absent cluster, got %q", d.Id())
					}
				} else {
					if err == nil || !strings.Contains(err.Error(), tc.wantErrCode) {
						t.Fatalf("Read must propagate the bare 404 %q for a live cluster: %v", tc.wantErrCode, err)
					}
					if d.Id() != clusterId {
						t.Fatalf("Read must keep the id for a live cluster, got %q", d.Id())
					}
				}
				if got := describes.Load(); got != tc.wantDescribes {
					t.Fatalf("DescribeDBClusterAttribute calls = %d, want %d", got, tc.wantDescribes)
				}
			})
		}
	}
}

func TestUnitAdbDbClusterLakeVersionReadRoutingControllerNodeSize(t *testing.T) {
	cases := []struct {
		name  string
		value interface{}
		want  string
	}{
		{name: "number", value: float64(4), want: "4"},
		{name: "string", value: "8", want: "8"},
		{name: "absent", want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cluster := map[string]interface{}{
				"DBClusterId":                    "am-rc-read",
				"DBClusterStatus":                "Running",
				"DBVersion":                      "5.0",
				"PayType":                        "Postpaid",
				"ProductForm":                    "LegacyForm",
				"Port":                           3306,
				"RoutingControllerNodeCountPaid": 2,
			}
			if tc.value != nil {
				cluster["RoutingControllerNodeSize"] = tc.value
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "DescribeDBClusterAttribute":
					_ = json.NewEncoder(w).Encode(map[string]interface{}{
						"Items": map[string]interface{}{"DBCluster": []map[string]interface{}{cluster}},
					})
				case "DescribeClusterAccessWhiteList":
					_, _ = w.Write([]byte(`{"Items":{"IPArray":[{"SecurityIPList":"127.0.0.1"}]}}`))
				case "DescribeDBClusterSSL":
					_, _ = w.Write([]byte(`{"SSLEnabled":false}`))
				default:
					t.Errorf("unexpected action: %s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			t.Cleanup(server.Close)
			client := newADBLakeVersionUnitClient(t, server.URL)
			res := ResourceAdbDbClusterLakeVersion()
			d := res.Data(nil)
			d.SetId("am-rc-read")
			if err := ResourceAdbDbClusterLakeVersionRead(d, client); err != nil {
				t.Fatal(err)
			}
			if got := d.Get("routing_controller_node_size"); got != tc.want {
				t.Fatalf("routing_controller_node_size = %q, want %q", got, tc.want)
			}
			if got := d.Get("port"); got != "3306" {
				t.Fatalf("port = %q, want 3306", got)
			}
		})
	}
}

func TestUnitAdbReadRetryTimeout(t *testing.T) {
	if got := adbReadRetryTimeout(context.Background(), 5*time.Minute); got != 5*time.Minute {
		t.Fatalf("retry timeout without deadline = %s, want 5m", got)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	got := adbReadRetryTimeout(ctx, 5*time.Minute)
	if got <= 0 || got > 2*time.Second {
		t.Fatalf("retry timeout with deadline = %s, want remaining time within 2s", got)
	}
}

func TestUnitAdbDbClusterLakeVersionRetriesElasticPlanJobsExists(t *testing.T) {
	t.Run("modify", func(t *testing.T) {
		baseConfig := map[string]interface{}{
			"db_cluster_version": "5.0",
			"vpc_id":             "vpc-mock",
			"vswitch_id":         "vsw-mock",
			"zone_id":            "cn-beijing-h",
			"payment_type":       "PayAsYouGo",
			"compute_resource":   "16ACU",
			"storage_resource":   "0ACU",
		}
		res := ResourceAdbDbClusterLakeVersion()
		dOld := schema.TestResourceDataRaw(t, res.Schema, baseConfig)
		dOld.SetId("am-plan-jobs")
		oldState := dOld.State()
		oldState.RawConfig = adbLakeVersionRawConfigValue(t, res, baseConfig)
		oldState.RawState = adbLakeVersionRawConfigValue(t, res, baseConfig)
		newConfig := make(map[string]interface{}, len(baseConfig))
		for key, value := range baseConfig {
			newConfig[key] = value
		}
		newConfig["compute_resource"] = "32ACU"
		diff, err := res.Diff(context.Background(), oldState, sdktf.NewResourceConfigRaw(newConfig), nil)
		if err != nil {
			t.Fatal(err)
		}
		diff.RawConfig = adbLakeVersionRawConfigValue(t, res, newConfig)
		diff.RawState = oldState.RawState
		dUpdate, err := schema.InternalMap(res.Schema).Data(oldState, diff)
		if err != nil {
			t.Fatal(err)
		}
		var modifies atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "ModifyDBCluster":
				if modifies.Add(1) == 1 {
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"Code":"ACS.Cluster.ElasticPlanJobsExists","Message":"elastic plan jobs are still running"}`))
					return
				}
				_, _ = w.Write([]byte(`{}`))
			case "DescribeDBClusterAttribute":
				_, _ = w.Write([]byte(adbLakeVersionRunningClusterResponse("am-plan-jobs")))
			case "DescribeClusterAccessWhiteList":
				_, _ = w.Write([]byte(`{"Items":{"IPArray":[{"SecurityIPList":"127.0.0.1"}]}}`))
			case "DescribeDBClusterSSL":
				_, _ = w.Write([]byte(`{"SSLEnabled":false}`))
			default:
				t.Errorf("unexpected action: %s", r.Form.Get("Action"))
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"Code":"UnexpectedAction","Message":"unexpected action"}`))
			}
		}))
		t.Cleanup(server.Close)
		client := newADBLakeVersionUnitClient(t, server.URL)
		if err := ResourceAdbDbClusterLakeVersionUpdate(dUpdate, client); err != nil {
			t.Fatalf("update must retry through ACS.Cluster.ElasticPlanJobsExists: %s", err)
		}
		if got := modifies.Load(); got < 2 {
			t.Fatalf("ModifyDBCluster calls = %d, want at least 2", got)
		}
	})

	t.Run("delete", func(t *testing.T) {
		res := ResourceAdbDbClusterLakeVersion()
		res.Timeouts.Delete = schema.DefaultTimeout(60 * time.Second)
		res.Timeouts.Update = schema.DefaultTimeout(2 * time.Second)
		d := res.Data(nil)
		d.SetId("am-plan-jobs-delete")
		if err := d.Set("payment_type", "PayAsYouGo"); err != nil {
			t.Fatal(err)
		}
		var deletes atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "DeleteDBCluster":
				if deletes.Add(1) == 1 {
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"Code":"ACS.Cluster.ElasticPlanJobsExists","Message":"elastic plan jobs are still running"}`))
					return
				}
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"Code":"InvalidDBClusterId.NotFound","Message":"cluster is gone"}`))
			default:
				t.Errorf("unexpected action: %s", r.Form.Get("Action"))
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"Code":"UnexpectedAction","Message":"unexpected action"}`))
			}
		}))
		t.Cleanup(server.Close)
		client := newADBLakeVersionUnitClient(t, server.URL)
		if err := ResourceAdbDbClusterLakeVersionDelete(d, client); err != nil {
			t.Fatalf("delete must retry through ACS.Cluster.ElasticPlanJobsExists: %s", err)
		}
		if got := deletes.Load(); got != 2 {
			t.Fatalf("DeleteDBCluster calls = %d, want 2", got)
		}
	})
}

func TestUnitAdbDbClusterLakeVersionReverseProductFormForcesNew(t *testing.T) {
	res := ResourceAdbDbClusterLakeVersion()
	oldConfig := map[string]interface{}{
		"db_cluster_version":                 "5.0",
		"vpc_id":                             "vpc-mock",
		"vswitch_id":                         "vsw-mock",
		"zone_id":                            "cn-beijing-h",
		"payment_type":                       "PayAsYouGo",
		"product_form":                       "IntegrationForm",
		"product_version":                    "EnterpriseVersion",
		"reserved_node_size":                 "8ACU",
		"reserved_node_count":                3,
		"routing_controller_node_size":       "4",
		"routing_controller_node_count_paid": 2,
	}
	dOld := schema.TestResourceDataRaw(t, res.Schema, oldConfig)
	dOld.SetId("am-reverse")
	oldState := dOld.State()
	oldState.RawConfig = adbLakeVersionRawConfigValue(t, res, oldConfig)
	oldState.RawState = adbLakeVersionRawConfigValue(t, res, oldConfig)
	newConfig := make(map[string]interface{}, len(oldConfig))
	for key, value := range oldConfig {
		newConfig[key] = value
	}
	newConfig["product_form"] = "LegacyForm"
	diff, err := res.Diff(context.Background(), oldState, sdktf.NewResourceConfigRaw(newConfig), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !diff.RequiresNew() {
		t.Fatal("IntegrationForm -> LegacyForm must require a new resource")
	}
	attr, ok := diff.Attributes["product_form"]
	if !ok || !attr.RequiresNew {
		t.Fatalf("product_form diff must be marked RequiresNew, got %+v", attr)
	}
}

func TestUnitAdbDbClusterLakeVersionConvertedResourceDiffSuppress(t *testing.T) {
	res := ResourceAdbDbClusterLakeVersion()
	for _, tc := range []struct {
		name          string
		productForm   string
		legacyCompute string
		legacyStorage string
		attr          string
		old           string
		new           string
		existing      bool
		wantSuppress  bool
	}{
		{"compute_conversion_residue", "IntegrationForm", "32ACU", "0ACU", "compute_resource", "0ACU", "32ACU", true, true},
		{"compute_new_value_16acu", "IntegrationForm", "32ACU", "0ACU", "compute_resource", "0ACU", "16ACU", true, false},
		{"compute_new_value_48acu", "IntegrationForm", "32ACU", "0ACU", "compute_resource", "0ACU", "48ACU", true, false},
		{"compute_without_conversion_marker", "IntegrationForm", "", "", "compute_resource", "0ACU", "32ACU", true, false},
		{"compute_remote_footprint_changed", "IntegrationForm", "32ACU", "0ACU", "compute_resource", "64ACU", "32ACU", true, false},
		{"storage_conversion_residue", "IntegrationForm", "32ACU", "0ACU", "storage_resource", "24ACU", "0ACU", true, true},
		{"storage_new_value_24acu", "IntegrationForm", "32ACU", "0ACU", "storage_resource", "0ACU", "24ACU", true, false},
		{"storage_new_value_48acu", "IntegrationForm", "32ACU", "0ACU", "storage_resource", "0ACU", "48ACU", true, false},
		{"storage_remote_footprint_changed", "IntegrationForm", "32ACU", "0ACU", "storage_resource", "64ACU", "0ACU", true, false},
		{"legacy_form_keeps_diff", "LegacyForm", "32ACU", "0ACU", "compute_resource", "0ACU", "32ACU", true, false},
		{"unknown_form_keeps_diff", "", "32ACU", "0ACU", "compute_resource", "0ACU", "32ACU", true, false},
		{"create_plan_keeps_diff", "IntegrationForm", "32ACU", "0ACU", "compute_resource", "", "32ACU", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			newConfig := map[string]interface{}{
				"db_cluster_version":  "5.0",
				"payment_type":        "PayAsYouGo",
				"vpc_id":              "vpc-mock",
				"vswitch_id":          "vsw-mock",
				"zone_id":             "cn-beijing-h",
				"product_form":        tc.productForm,
				"product_version":     "EnterpriseVersion",
				"reserved_node_size":  "8ACU",
				"reserved_node_count": 3,
				"compute_resource":    "32ACU",
				"storage_resource":    "0ACU",
			}
			newConfig[tc.attr] = tc.new
			var oldState *sdktf.InstanceState
			if tc.existing {
				oldConfig := make(map[string]interface{}, len(newConfig)+2)
				for key, value := range newConfig {
					oldConfig[key] = value
				}
				oldConfig[tc.attr] = tc.old
				oldConfig["conversion_legacy_compute_resource"] = tc.legacyCompute
				oldConfig["conversion_legacy_storage_resource"] = tc.legacyStorage
				dOld := schema.TestResourceDataRaw(t, res.Schema, oldConfig)
				dOld.SetId("am-mock-diff-suppress")
				oldState = dOld.State()
				oldState.RawConfig = adbLakeVersionRawConfigValue(t, res, oldConfig)
				oldState.RawState = adbLakeVersionRawConfigValue(t, res, oldConfig)
			}
			diff, err := res.Diff(context.Background(), oldState, sdktf.NewResourceConfigRaw(newConfig), nil)
			if err != nil {
				t.Fatal(err)
			}
			changed := false
			var attrDiff *sdktf.ResourceAttrDiff
			if diff != nil {
				attrDiff, changed = diff.Attributes[tc.attr]
			}
			if tc.wantSuppress && changed {
				t.Fatalf("%s must suppress exact conversion residue, diff=%+v", tc.attr, attrDiff)
			}
			if !tc.wantSuppress && !changed {
				t.Fatalf("%s must remain visible, diff=%+v", tc.attr, diff)
			}
		})
	}
}

func TestUnitAdbDbClusterLakeVersionReservedScalingKeepsStorageResidue(t *testing.T) {
	res := ResourceAdbDbClusterLakeVersion()
	oldConfig := map[string]interface{}{
		"db_cluster_version":                 "5.0",
		"payment_type":                       "PayAsYouGo",
		"vpc_id":                             "vpc-mock",
		"vswitch_id":                         "vsw-mock",
		"zone_id":                            "cn-beijing-h",
		"product_form":                       "IntegrationForm",
		"product_version":                    "EnterpriseVersion",
		"reserved_node_size":                 "8ACU",
		"reserved_node_count":                3,
		"compute_resource":                   "0ACU",
		"storage_resource":                   "24ACU",
		"conversion_legacy_compute_resource": "32ACU",
		"conversion_legacy_storage_resource": "0ACU",
	}
	dOld := schema.TestResourceDataRaw(t, res.Schema, oldConfig)
	dOld.SetId("am-reserved-scale")
	oldState := dOld.State()
	oldState.RawConfig = adbLakeVersionRawConfigValue(t, res, oldConfig)
	oldState.RawState = adbLakeVersionRawConfigValue(t, res, oldConfig)
	newConfig := make(map[string]interface{}, len(oldConfig))
	for key, value := range oldConfig {
		newConfig[key] = value
	}
	delete(newConfig, "conversion_legacy_compute_resource")
	delete(newConfig, "conversion_legacy_storage_resource")
	newConfig["reserved_node_count"] = 4

	diff, err := res.Diff(context.Background(), oldState, sdktf.NewResourceConfigRaw(newConfig), nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil {
		t.Fatal("reserved-only scaling must produce a diff")
	}
	if _, ok := diff.Attributes["reserved_node_count"]; !ok {
		t.Fatal("reserved_node_count change must remain visible")
	}
	for _, attr := range []string{"compute_resource", "storage_resource"} {
		if value, ok := diff.Attributes[attr]; ok {
			t.Fatalf("%s must stay suppressed during reserved-only scaling: %+v", attr, value)
		}
	}
}

func TestUnitAdbDbClusterLakeVersionPreMarkerStateMigration(t *testing.T) {
	res := ResourceAdbDbClusterLakeVersion()
	oldConfig := map[string]interface{}{
		"db_cluster_version":  "5.0",
		"payment_type":        "PayAsYouGo",
		"vpc_id":              "vpc-mock",
		"vswitch_id":          "vsw-mock",
		"zone_id":             "cn-beijing-h",
		"product_form":        "IntegrationForm",
		"product_version":     "EnterpriseVersion",
		"reserved_node_size":  "8ACU",
		"reserved_node_count": 3,
		"compute_resource":    "0ACU",
		"storage_resource":    "24ACU",
	}
	dOld := schema.TestResourceDataRaw(t, res.Schema, oldConfig)
	dOld.SetId("am-pre-marker-state")
	oldState := dOld.State()
	oldState.RawConfig = adbLakeVersionRawConfigValue(t, res, oldConfig)
	oldState.RawState = adbLakeVersionRawConfigValue(t, res, oldConfig)

	legacyConfig := make(map[string]interface{}, len(oldConfig))
	for key, value := range oldConfig {
		legacyConfig[key] = value
	}
	legacyConfig["compute_resource"] = "32ACU"
	legacyConfig["storage_resource"] = "0ACU"
	diff, err := res.Diff(context.Background(), oldState, sdktf.NewResourceConfigRaw(legacyConfig), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, attr := range []string{"compute_resource", "storage_resource"} {
		if _, ok := diff.Attributes[attr]; !ok {
			t.Fatalf("unmigrated pre-marker state must expose %s rather than guessing provenance", attr)
		}
	}

	migratedConfig := make(map[string]interface{}, len(oldConfig))
	for key, value := range oldConfig {
		migratedConfig[key] = value
	}
	delete(migratedConfig, "compute_resource")
	delete(migratedConfig, "storage_resource")
	diff, err = res.Diff(context.Background(), oldState, sdktf.NewResourceConfigRaw(migratedConfig), nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff != nil && !diff.Empty() {
		t.Fatalf("documented pre-marker migration must produce an empty plan: %+v", diff)
	}

	migratedConfig["compute_resource"] = "16ACU"
	migratedConfig["storage_resource"] = "48ACU"
	diff, err = res.Diff(context.Background(), oldState, sdktf.NewResourceConfigRaw(migratedConfig), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, attr := range []string{"compute_resource", "storage_resource"} {
		if _, ok := diff.Attributes[attr]; !ok {
			t.Fatalf("distinct post-migration %s must remain a visible scaling request", attr)
		}
	}
}

func TestUnitAdbDbClusterLakeVersionBoundedBusinessRetries(t *testing.T) {
	policy := adbDbClusterLakeVersionBoundedWritePolicyWithWindow(0, helper.DefaultWritePolicy(), "ACS.Cluster.ElasticPlanJobsExists")
	policy.InitialBackoff = time.Millisecond
	policy.BackoffStep = time.Millisecond
	policy.MaxBackoff = 2 * time.Millisecond
	attempts := 0
	_, err := helper.RetryWithPolicy(context.Background(), time.Second, policy, func() (map[string]interface{}, error) {
		attempts++
		return nil, fmt.Errorf("ACS.Cluster.ElasticPlanJobsExists: ongoing elastic plan")
	})
	if err == nil || !errs.IsExpectedErrors(err, []string{"ACS.Cluster.ElasticPlanJobsExists"}) {
		t.Fatalf("terminal error must preserve the cloud code: %v", err)
	}
	if attempts != adbDbClusterLakeVersionMaxBusinessRetries+1 {
		t.Fatalf("attempts = %d, want %d", attempts, adbDbClusterLakeVersionMaxBusinessRetries+1)
	}

	policy = adbDbClusterLakeVersionBoundedWritePolicy(helper.DefaultWritePolicy(), "ACS.Cluster.ElasticPlanJobsExists")
	policy.InitialBackoff = time.Millisecond
	policy.BackoffStep = time.Millisecond
	policy.MaxBackoff = 2 * time.Millisecond
	attempts = 0
	_, err = helper.RetryWithPolicy(context.Background(), time.Second, policy, func() (map[string]interface{}, error) {
		attempts++
		if attempts < 12 {
			return nil, fmt.Errorf("ACS.Cluster.ElasticPlanJobsExists: ongoing elastic plan")
		}
		return map[string]interface{}{}, nil
	})
	if err != nil || attempts != 12 {
		t.Fatalf("success after the former eleventh attempt must remain possible: attempts = %d, err = %v", attempts, err)
	}

	policy = adbDbClusterLakeVersionBoundedWritePolicyWithWindow(150*time.Millisecond, helper.DefaultWritePolicy(), "ACS.Cluster.ElasticPlanJobsExists")
	policy.InitialBackoff = time.Millisecond
	policy.BackoffStep = time.Millisecond
	policy.MaxBackoff = 2 * time.Millisecond
	attempts = 0
	started := time.Now()
	_, err = helper.RetryWithPolicy(context.Background(), time.Second, policy, func() (map[string]interface{}, error) {
		attempts++
		if attempts <= adbDbClusterLakeVersionMaxBusinessRetries || time.Since(started) < 150*time.Millisecond {
			return nil, fmt.Errorf("ACS.Cluster.ElasticPlanJobsExists: ongoing elastic plan")
		}
		return map[string]interface{}{}, nil
	})
	if err != nil || attempts <= adbDbClusterLakeVersionMaxBusinessRetries || time.Since(started) < 150*time.Millisecond {
		t.Fatalf("minimum retry window was not preserved: attempts = %d, elapsed = %s, err = %v", attempts, time.Since(started), err)
	}

	policy = adbDbClusterLakeVersionBoundedWritePolicyWithWindow(time.Hour, helper.DefaultWritePolicy(), "ACS.Cluster.ElasticPlanJobsExists")
	policy.InitialBackoff = time.Millisecond
	policy.BackoffStep = time.Millisecond
	policy.MaxBackoff = 2 * time.Millisecond
	deadlineCtx, deadlineCancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer deadlineCancel()
	attempts = 0
	started = time.Now()
	_, err = helper.RetryWithPolicy(deadlineCtx, time.Second, policy, func() (map[string]interface{}, error) {
		attempts++
		return nil, fmt.Errorf("ACS.Cluster.ElasticPlanJobsExists: ongoing elastic plan")
	})
	if err == nil || !strings.Contains(err.Error(), "deadline") || time.Since(started) > time.Second {
		t.Fatalf("operation deadline must stop retries before the minimum window: attempts = %d, elapsed = %s, err = %v", attempts, time.Since(started), err)
	}

	attempts = 0
	_, err = helper.RetryWithPolicy(context.Background(), time.Second, policy, func() (map[string]interface{}, error) {
		attempts++
		return nil, fmt.Errorf("InvalidParameter: terminal")
	})
	if err == nil || attempts != 1 {
		t.Fatalf("non-retryable error attempts = %d, err = %v", attempts, err)
	}
}

func TestUnitAdbDbClusterLakeVersionDescribeWithContextRetriesTransient(t *testing.T) {
	var describes atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		if r.Form.Get("Action") != "DescribeDBClusterAttribute" {
			t.Errorf("unexpected action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if describes.Add(1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"Code":"InternalError","Message":"transient describe failure"}`))
			return
		}
		_, _ = w.Write([]byte(`{"Items":{"DBCluster":[{"DBClusterId":"am-describe-retry","DBClusterStatus":"Running","ProductForm":"IntegrationForm"}]}}`))
	}))
	t.Cleanup(server.Close)
	client := newADBLakeVersionUnitClient(t, server.URL)
	service := AdbService{client}
	object, err := service.DescribeAdbDbClusterLakeVersionWithContext(context.Background(), "am-describe-retry")
	if err != nil {
		t.Fatal(err)
	}
	if got := describes.Load(); got != 2 {
		t.Fatalf("DescribeDBClusterAttribute calls = %d, want transient retry then success", got)
	}
	if got := object["DBClusterId"]; got != "am-describe-retry" {
		t.Fatalf("returned cluster id = %v, want am-describe-retry", got)
	}
}

func TestUnitAdbDbClusterLakeVersionConversionMarkerSurvivesWaiterFailure(t *testing.T) {
	res := ResourceAdbDbClusterLakeVersion()
	res.Timeouts.Update = schema.DefaultTimeout(50 * time.Millisecond)
	oldConfig := map[string]interface{}{
		"db_cluster_version":                 "5.0",
		"payment_type":                       "PayAsYouGo",
		"vpc_id":                             "vpc-mock",
		"vswitch_id":                         "vsw-mock",
		"zone_id":                            "cn-beijing-h",
		"product_form":                       "LegacyForm",
		"compute_resource":                   "32ACU",
		"storage_resource":                   "0ACU",
		"reserved_node_size":                 "8ACU",
		"reserved_node_count":                3,
		"routing_controller_node_size":       "4",
		"routing_controller_node_count_paid": 2,
	}
	newConfig := make(map[string]interface{}, len(oldConfig))
	for key, value := range oldConfig {
		newConfig[key] = value
	}
	newConfig["product_form"] = "IntegrationForm"
	dOld := schema.TestResourceDataRaw(t, res.Schema, oldConfig)
	dOld.SetId("am-conversion-wait-failure")
	oldState := dOld.State()
	oldState.RawConfig = adbLakeVersionRawConfigValue(t, res, oldConfig)
	oldState.RawState = adbLakeVersionRawConfigValue(t, res, oldConfig)
	diff, err := res.Diff(context.Background(), oldState, sdktf.NewResourceConfigRaw(newConfig), nil)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = adbLakeVersionRawConfigValue(t, res, newConfig)
	diff.RawState = oldState.RawState
	_, err = schema.InternalMap(res.Schema).Data(oldState, diff)
	if err != nil {
		t.Fatal(err)
	}

	var healthy atomic.Bool
	var modifies atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "ModifyDBCluster":
			modifies.Add(1)
			if r.Form.Has("ComputeResource") || r.Form.Has("StorageResource") {
				t.Errorf("conversion must not carry legacy resources: %v", r.Form)
			}
			_, _ = w.Write([]byte(`{}`))
		case "DescribeDBClusterAttribute":
			if !healthy.Load() {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"Code":"InternalError","Message":"waiter failed"}`))
				return
			}
			_, _ = w.Write([]byte(`{"Items":{"DBCluster":[{"DBClusterId":"am-conversion-wait-failure","DBClusterStatus":"Running","DBVersion":"5.0","PayType":"Postpaid","VPCId":"vpc-mock","VSwitchId":"vsw-mock","ZoneId":"cn-beijing-h","ProductForm":"IntegrationForm","ProductVersion":"EnterpriseVersion","ComputeResource":"0ACU","StorageResource":"24ACU","ReservedNodeSize":"8ACU","ReservedNodeCount":3,"RoutingControllerNodeSize":"4","RoutingControllerNodeCountPaid":2}]}}`))
		case "DescribeClusterAccessWhiteList":
			_, _ = w.Write([]byte(`{"Items":{"IPArray":[{"SecurityIPList":"127.0.0.1"}]}}`))
		case "DescribeDBClusterSSL":
			_, _ = w.Write([]byte(`{"SSLEnabled":false}`))
		default:
			t.Errorf("unexpected action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	client := newADBLakeVersionUnitClient(t, server.URL)
	stateAfterFailure, diags := res.Apply(context.Background(), oldState, diff, client)
	if !diags.HasError() {
		t.Fatal("the Running waiter failure must be returned")
	}
	if got := stateAfterFailure.Attributes["conversion_legacy_compute_resource"]; got != "32ACU" {
		t.Fatalf("compute marker after waiter failure = %q, want 32ACU", got)
	}
	if got := stateAfterFailure.Attributes["conversion_legacy_storage_resource"]; got != "0ACU" {
		t.Fatalf("storage marker after waiter failure = %q, want 0ACU", got)
	}

	healthy.Store(true)
	res.Timeouts.Update = schema.DefaultTimeout(60 * time.Second)
	dRecovered := res.Data(stateAfterFailure)
	if err := res.Read(dRecovered, client); err != nil {
		t.Fatal(err)
	}
	refreshed := dRecovered.State()
	remoteConfig := make(map[string]interface{}, len(newConfig)+2)
	for key, value := range newConfig {
		remoteConfig[key] = value
	}
	remoteConfig["compute_resource"] = "0ACU"
	remoteConfig["storage_resource"] = "24ACU"
	remoteConfig["conversion_legacy_compute_resource"] = "32ACU"
	remoteConfig["conversion_legacy_storage_resource"] = "0ACU"
	refreshed.RawConfig = adbLakeVersionRawConfigValue(t, res, newConfig)
	refreshed.RawState = adbLakeVersionRawConfigValue(t, res, remoteConfig)
	recoveredDiff, err := res.Diff(context.Background(), refreshed, sdktf.NewResourceConfigRaw(newConfig), nil)
	if err != nil {
		t.Fatal(err)
	}
	if recoveredDiff != nil {
		for _, attr := range []string{"compute_resource", "storage_resource"} {
			if value, ok := recoveredDiff.Attributes[attr]; ok {
				t.Fatalf("%s must remain conversion residue after refresh: %+v", attr, value)
			}
		}
		recoveredDiff.RawConfig = refreshed.RawConfig
		recoveredDiff.RawState = refreshed.RawState
	}
	dRecovered, err = schema.InternalMap(res.Schema).Data(refreshed, recoveredDiff)
	if err != nil {
		t.Fatal(err)
	}
	if err := res.Update(dRecovered, client); err != nil {
		t.Fatal(err)
	}
	if got := modifies.Load(); got != 1 {
		t.Fatalf("recovered apply issued %d ModifyDBCluster calls, want only the accepted conversion", got)
	}
}

func TestUnitAdbDbClusterLakeVersionConversionMarkerSurvivesResponseLoss(t *testing.T) {
	res := ResourceAdbDbClusterLakeVersion()
	res.Timeouts.Update = schema.DefaultTimeout(50 * time.Millisecond)
	oldConfig := map[string]interface{}{
		"db_cluster_version":  "5.0",
		"payment_type":        "PayAsYouGo",
		"vpc_id":              "vpc-mock",
		"vswitch_id":          "vsw-mock",
		"zone_id":             "cn-beijing-h",
		"product_form":        "LegacyForm",
		"compute_resource":    "32ACU",
		"storage_resource":    "0ACU",
		"reserved_node_size":  "8ACU",
		"reserved_node_count": 3,
	}
	newConfig := make(map[string]interface{}, len(oldConfig))
	for key, value := range oldConfig {
		newConfig[key] = value
	}
	newConfig["product_form"] = "IntegrationForm"
	dOld := schema.TestResourceDataRaw(t, res.Schema, oldConfig)
	dOld.SetId("am-conversion-response-loss")
	oldState := dOld.State()
	oldState.RawConfig = adbLakeVersionRawConfigValue(t, res, oldConfig)
	oldState.RawState = adbLakeVersionRawConfigValue(t, res, oldConfig)
	diff, err := res.Diff(context.Background(), oldState, sdktf.NewResourceConfigRaw(newConfig), nil)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = adbLakeVersionRawConfigValue(t, res, newConfig)
	diff.RawState = oldState.RawState
	_, err = schema.InternalMap(res.Schema).Data(oldState, diff)
	if err != nil {
		t.Fatal(err)
	}

	var modifies atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "ModifyDBCluster":
			modifies.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"Code":"InternalError","Message":"response lost after conversion"}`))
		case "DescribeDBClusterAttribute":
			_, _ = w.Write([]byte(`{"Items":{"DBCluster":[{"DBClusterId":"am-conversion-response-loss","DBClusterStatus":"Running","DBVersion":"5.0","PayType":"Postpaid","VPCId":"vpc-mock","VSwitchId":"vsw-mock","ZoneId":"cn-beijing-h","ProductForm":"IntegrationForm","ProductVersion":"EnterpriseVersion","ComputeResource":"0ACU","StorageResource":"24ACU","ReservedNodeSize":"8ACU","ReservedNodeCount":3}]}}`))
		case "DescribeClusterAccessWhiteList":
			_, _ = w.Write([]byte(`{"Items":{"IPArray":[{"SecurityIPList":"127.0.0.1"}]}}`))
		case "DescribeDBClusterSSL":
			_, _ = w.Write([]byte(`{"SSLEnabled":false}`))
		default:
			t.Errorf("unexpected action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	client := newADBLakeVersionUnitClient(t, server.URL)
	stateAfterFailure, diags := res.Apply(context.Background(), oldState, diff, client)
	if !diags.HasError() {
		t.Fatal("the lost ModifyDBCluster response must be returned as an error")
	}
	conversionAttempts := modifies.Load()
	if conversionAttempts < 1 || conversionAttempts > 2 {
		t.Fatalf("conversion attempts = %d, want one initial attempt and at most one retry", conversionAttempts)
	}
	if got := stateAfterFailure.Attributes["conversion_legacy_compute_resource"]; got != "32ACU" {
		t.Fatalf("compute marker after response loss = %q, want 32ACU", got)
	}
	if got := stateAfterFailure.Attributes["conversion_legacy_storage_resource"]; got != "0ACU" {
		t.Fatalf("storage marker after response loss = %q, want 0ACU", got)
	}

	res.Timeouts.Update = schema.DefaultTimeout(60 * time.Second)
	dRecovered := res.Data(stateAfterFailure)
	if err := res.Read(dRecovered, client); err != nil {
		t.Fatal(err)
	}
	refreshed := dRecovered.State()
	remoteConfig := make(map[string]interface{}, len(newConfig)+2)
	for key, value := range newConfig {
		remoteConfig[key] = value
	}
	remoteConfig["compute_resource"] = "0ACU"
	remoteConfig["storage_resource"] = "24ACU"
	remoteConfig["conversion_legacy_compute_resource"] = "32ACU"
	remoteConfig["conversion_legacy_storage_resource"] = "0ACU"
	refreshed.RawConfig = adbLakeVersionRawConfigValue(t, res, newConfig)
	refreshed.RawState = adbLakeVersionRawConfigValue(t, res, remoteConfig)
	recoveredDiff, err := res.Diff(context.Background(), refreshed, sdktf.NewResourceConfigRaw(newConfig), nil)
	if err != nil {
		t.Fatal(err)
	}
	if recoveredDiff != nil {
		for _, attr := range []string{"compute_resource", "storage_resource"} {
			if value, ok := recoveredDiff.Attributes[attr]; ok {
				t.Fatalf("%s must remain conversion residue after response-loss refresh: %+v", attr, value)
			}
		}
		recoveredDiff.RawConfig = refreshed.RawConfig
		recoveredDiff.RawState = refreshed.RawState
	}
	dRecovered, err = schema.InternalMap(res.Schema).Data(refreshed, recoveredDiff)
	if err != nil {
		t.Fatal(err)
	}
	if err := res.Update(dRecovered, client); err != nil {
		t.Fatal(err)
	}
	if got := modifies.Load(); got != conversionAttempts {
		t.Fatalf("recovered apply changed ModifyDBCluster calls from %d to %d; legacy scaling must not be sent", conversionAttempts, got)
	}
}

func TestUnitAdbDbClusterLakeVersionConversionWithOmittedResourcesConverges(t *testing.T) {
	res := ResourceAdbDbClusterLakeVersion()
	res.Timeouts.Update = schema.DefaultTimeout(60 * time.Second)
	oldConfig := map[string]interface{}{
		"db_cluster_version":  "5.0",
		"payment_type":        "PayAsYouGo",
		"vpc_id":              "vpc-mock",
		"vswitch_id":          "vsw-mock",
		"zone_id":             "cn-beijing-h",
		"product_form":        "LegacyForm",
		"compute_resource":    "32ACU",
		"storage_resource":    "0ACU",
		"reserved_node_size":  "8ACU",
		"reserved_node_count": 3,
	}
	newConfig := make(map[string]interface{}, len(oldConfig))
	for key, value := range oldConfig {
		newConfig[key] = value
	}
	newConfig["product_form"] = "IntegrationForm"
	delete(newConfig, "compute_resource")
	delete(newConfig, "storage_resource")
	dOld := schema.TestResourceDataRaw(t, res.Schema, oldConfig)
	dOld.SetId("am-conversion-omitted")
	oldState := dOld.State()
	oldState.RawConfig = adbLakeVersionRawConfigValue(t, res, oldConfig)
	oldState.RawState = adbLakeVersionRawConfigValue(t, res, oldConfig)
	diff, err := res.Diff(context.Background(), oldState, sdktf.NewResourceConfigRaw(newConfig), nil)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = adbLakeVersionRawConfigValue(t, res, newConfig)
	diff.RawState = oldState.RawState
	dUpdate, err := schema.InternalMap(res.Schema).Data(oldState, diff)
	if err != nil {
		t.Fatal(err)
	}

	var modifies atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "ModifyDBCluster":
			modifies.Add(1)
			if r.Form.Has("ComputeResource") || r.Form.Has("StorageResource") {
				t.Errorf("omitted resources must not be sent during conversion: %v", r.Form)
			}
			_, _ = w.Write([]byte(`{}`))
		case "DescribeDBClusterAttribute":
			_, _ = w.Write([]byte(`{"Items":{"DBCluster":[{"DBClusterId":"am-conversion-omitted","DBClusterStatus":"Running","DBVersion":"5.0","PayType":"Postpaid","VPCId":"vpc-mock","VSwitchId":"vsw-mock","ZoneId":"cn-beijing-h","ProductForm":"IntegrationForm","ProductVersion":"EnterpriseVersion","ComputeResource":"0ACU","StorageResource":"24ACU","ReservedNodeSize":"8ACU","ReservedNodeCount":3}]}}`))
		case "DescribeClusterAccessWhiteList":
			_, _ = w.Write([]byte(`{"Items":{"IPArray":[{"SecurityIPList":"127.0.0.1"}]}}`))
		case "DescribeDBClusterSSL":
			_, _ = w.Write([]byte(`{"SSLEnabled":false}`))
		default:
			t.Errorf("unexpected action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	client := newADBLakeVersionUnitClient(t, server.URL)
	if err := res.Update(dUpdate, client); err != nil {
		t.Fatal(err)
	}
	if got := dUpdate.Get("conversion_legacy_compute_resource"); got != "" {
		t.Fatalf("omitted compute marker = %q, want empty", got)
	}
	if got := dUpdate.Get("conversion_legacy_storage_resource"); got != "" {
		t.Fatalf("omitted storage marker = %q, want empty", got)
	}

	refreshed := dUpdate.State()
	remoteConfig := make(map[string]interface{}, len(newConfig))
	for key, value := range newConfig {
		remoteConfig[key] = value
	}
	remoteConfig["compute_resource"] = "0ACU"
	remoteConfig["storage_resource"] = "24ACU"
	refreshed.RawConfig = adbLakeVersionRawConfigValue(t, res, newConfig)
	refreshed.RawState = adbLakeVersionRawConfigValue(t, res, remoteConfig)
	nextDiff, err := res.Diff(context.Background(), refreshed, sdktf.NewResourceConfigRaw(newConfig), nil)
	if err != nil {
		t.Fatal(err)
	}
	if nextDiff != nil && !nextDiff.Empty() {
		t.Fatalf("omitted-field conversion must converge without a marker-only plan: %+v", nextDiff)
	}
	dNext, err := schema.InternalMap(res.Schema).Data(refreshed, nextDiff)
	if err != nil {
		t.Fatal(err)
	}
	if err := res.Update(dNext, client); err != nil {
		t.Fatal(err)
	}
	if got := modifies.Load(); got != 1 {
		t.Fatalf("converged omitted-field plan issued %d ModifyDBCluster calls, want 1", got)
	}

	newConfig["compute_resource"] = "32ACU"
	newConfig["storage_resource"] = "0ACU"
	nextDiff, err = res.Diff(context.Background(), refreshed, sdktf.NewResourceConfigRaw(newConfig), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, attr := range []string{"compute_resource", "storage_resource"} {
		if _, ok := nextDiff.Attributes[attr]; !ok {
			t.Fatalf("re-added former %s must remain a visible scaling request", attr)
		}
	}
}

func TestUnitAdbDbClusterLakeVersionConversionAppliesSimultaneousScaling(t *testing.T) {
	res := ResourceAdbDbClusterLakeVersion()
	res.Timeouts.Update = schema.DefaultTimeout(60 * time.Second)
	oldConfig := map[string]interface{}{
		"db_cluster_version":  "5.0",
		"payment_type":        "PayAsYouGo",
		"vpc_id":              "vpc-mock",
		"vswitch_id":          "vsw-mock",
		"zone_id":             "cn-beijing-h",
		"product_form":        "LegacyForm",
		"compute_resource":    "32ACU",
		"storage_resource":    "0ACU",
		"reserved_node_size":  "8ACU",
		"reserved_node_count": 3,
	}
	newConfig := make(map[string]interface{}, len(oldConfig))
	for key, value := range oldConfig {
		newConfig[key] = value
	}
	newConfig["product_form"] = "IntegrationForm"
	newConfig["compute_resource"] = "48ACU"
	newConfig["storage_resource"] = "48ACU"
	dOld := schema.TestResourceDataRaw(t, res.Schema, oldConfig)
	dOld.SetId("am-conversion-scale")
	oldState := dOld.State()
	oldState.RawConfig = adbLakeVersionRawConfigValue(t, res, oldConfig)
	oldState.RawState = adbLakeVersionRawConfigValue(t, res, oldConfig)
	diff, err := res.Diff(context.Background(), oldState, sdktf.NewResourceConfigRaw(newConfig), nil)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = adbLakeVersionRawConfigValue(t, res, newConfig)
	diff.RawState = oldState.RawState
	dUpdate, err := schema.InternalMap(res.Schema).Data(oldState, diff)
	if err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	var modifyForms []url.Values
	currentCompute, currentStorage := "0ACU", "24ACU"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "ModifyDBCluster":
			modifyForms = append(modifyForms, r.Form)
			if len(modifyForms) == 1 {
				if r.Form.Has("ComputeResource") || r.Form.Has("StorageResource") {
					t.Errorf("conversion request carries legacy resources: %v", r.Form)
				}
				if r.Form.Get("ProductForm") != "IntegrationForm" {
					t.Errorf("first request must perform conversion: %v", r.Form)
				}
			} else {
				currentCompute = r.Form.Get("ComputeResource")
				currentStorage = r.Form.Get("StorageResource")
				if r.Form.Has("ProductForm") {
					t.Errorf("scaling request must not repeat conversion: %v", r.Form)
				}
			}
			_, _ = w.Write([]byte(`{}`))
		case "DescribeDBClusterAttribute":
			_, _ = fmt.Fprintf(w, `{"Items":{"DBCluster":[{"DBClusterId":"am-conversion-scale","DBClusterStatus":"Running","DBVersion":"5.0","PayType":"Postpaid","VPCId":"vpc-mock","VSwitchId":"vsw-mock","ZoneId":"cn-beijing-h","ProductForm":"IntegrationForm","ProductVersion":"EnterpriseVersion","ComputeResource":%q,"StorageResource":%q,"ReservedNodeSize":"8ACU","ReservedNodeCount":3}]}}`, currentCompute, currentStorage)
		case "DescribeClusterAccessWhiteList":
			_, _ = w.Write([]byte(`{"Items":{"IPArray":[{"SecurityIPList":"127.0.0.1"}]}}`))
		case "DescribeDBClusterSSL":
			_, _ = w.Write([]byte(`{"SSLEnabled":false}`))
		default:
			t.Errorf("unexpected action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	client := newADBLakeVersionUnitClient(t, server.URL)
	if err := res.Update(dUpdate, client); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(modifyForms) != 2 {
		t.Fatalf("ModifyDBCluster calls = %d, want conversion followed by scaling", len(modifyForms))
	}
	if got := modifyForms[1].Get("ComputeResource"); got != "48ACU" {
		t.Fatalf("second request ComputeResource = %q, want 48ACU", got)
	}
	if got := modifyForms[1].Get("StorageResource"); got != "48ACU" {
		t.Fatalf("second request StorageResource = %q, want 48ACU", got)
	}
	if got := dUpdate.Get("conversion_legacy_compute_resource"); got != "" {
		t.Fatalf("compute marker after successful scaling = %q, want empty", got)
	}
	if got := dUpdate.Get("conversion_legacy_storage_resource"); got != "" {
		t.Fatalf("storage marker after successful scaling = %q, want empty", got)
	}
	if got := dUpdate.Get("compute_resource"); got != "48ACU" {
		t.Fatalf("final compute_resource = %q, want 48ACU", got)
	}
	if got := dUpdate.Get("storage_resource"); got != "48ACU" {
		t.Fatalf("final storage_resource = %q, want 48ACU", got)
	}
}

func TestUnitAdbDbClusterLakeVersionScalingFailureRevertingLegacyValue(t *testing.T) {
	for _, tc := range []struct {
		name               string
		secondTarget       string
		remoteAfterFailure string
	}{
		{"only_conversion_applied", "0ACU", "0ACU"},
		{"scaling_applied_response_lost", "16ACU", "16ACU"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ALICLOUD_RETRY_MAX_5XX", "0")
			res := ResourceAdbDbClusterLakeVersion()
			res.Timeouts.Update = schema.DefaultTimeout(60 * time.Second)
			oldConfig := map[string]interface{}{
				"db_cluster_version":  "5.0",
				"payment_type":        "PayAsYouGo",
				"vpc_id":              "vpc-mock",
				"vswitch_id":          "vsw-mock",
				"zone_id":             "cn-beijing-h",
				"product_form":        "LegacyForm",
				"compute_resource":    "32ACU",
				"storage_resource":    "0ACU",
				"reserved_node_size":  "8ACU",
				"reserved_node_count": 3,
			}
			newConfig := make(map[string]interface{}, len(oldConfig))
			for key, value := range oldConfig {
				newConfig[key] = value
			}
			newConfig["product_form"] = "IntegrationForm"
			newConfig["compute_resource"] = tc.secondTarget
			dOld := schema.TestResourceDataRaw(t, res.Schema, oldConfig)
			dOld.SetId("am-second-write-" + tc.name)
			oldState := dOld.State()
			oldState.RawConfig = adbLakeVersionRawConfigValue(t, res, oldConfig)
			oldState.RawState = adbLakeVersionRawConfigValue(t, res, oldConfig)
			diff, err := res.Diff(context.Background(), oldState, sdktf.NewResourceConfigRaw(newConfig), nil)
			if err != nil {
				t.Fatal(err)
			}
			diff.RawConfig = adbLakeVersionRawConfigValue(t, res, newConfig)
			diff.RawState = oldState.RawState
			dUpdate, err := schema.InternalMap(res.Schema).Data(oldState, diff)
			if err != nil {
				t.Fatal(err)
			}

			var mu sync.Mutex
			var modifyForms []url.Values
			remoteCompute := "0ACU"
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				mu.Lock()
				defer mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "ModifyDBCluster":
					modifyForms = append(modifyForms, r.Form)
					if len(modifyForms) == 2 {
						remoteCompute = tc.remoteAfterFailure
						w.WriteHeader(http.StatusInternalServerError)
						_, _ = w.Write([]byte(`{"Code":"InternalError","Message":"scaling response lost"}`))
						return
					}
					remoteCompute = r.Form.Get("ComputeResource")
					_, _ = w.Write([]byte(`{}`))
				case "DescribeDBClusterAttribute":
					_, _ = fmt.Fprintf(w, `{"Items":{"DBCluster":[{"DBClusterId":%q,"DBClusterStatus":"Running","DBVersion":"5.0","PayType":"Postpaid","VPCId":"vpc-mock","VSwitchId":"vsw-mock","ZoneId":"cn-beijing-h","ProductForm":"IntegrationForm","ProductVersion":"EnterpriseVersion","ComputeResource":%q,"StorageResource":"24ACU","ReservedNodeSize":"8ACU","ReservedNodeCount":3}]}}`, dUpdate.Id(), remoteCompute)
				case "DescribeClusterAccessWhiteList":
					_, _ = w.Write([]byte(`{"Items":{"IPArray":[{"SecurityIPList":"127.0.0.1"}]}}`))
				case "DescribeDBClusterSSL":
					_, _ = w.Write([]byte(`{"SSLEnabled":false}`))
				default:
					t.Errorf("unexpected action: %s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			t.Cleanup(server.Close)
			client := newADBLakeVersionUnitClient(t, server.URL)
			if err := res.Update(dUpdate, client); err == nil {
				t.Fatal("second scaling response loss must return an error")
			}
			if got := dUpdate.Get("conversion_legacy_compute_resource"); got != "" {
				t.Fatalf("compute marker after scaling failure = %q, want empty", got)
			}
			if got := dUpdate.Get("conversion_legacy_storage_resource"); got != "0ACU" {
				t.Fatalf("unchanged storage marker after scaling failure = %q, want 0ACU", got)
			}

			if err := res.Read(dUpdate, client); err != nil {
				t.Fatal(err)
			}
			newConfig["compute_resource"] = "32ACU"
			refreshed := dUpdate.State()
			remoteConfig := make(map[string]interface{}, len(newConfig))
			for key, value := range newConfig {
				remoteConfig[key] = value
			}
			remoteConfig["compute_resource"] = tc.remoteAfterFailure
			remoteConfig["storage_resource"] = "24ACU"
			remoteConfig["conversion_legacy_compute_resource"] = ""
			remoteConfig["conversion_legacy_storage_resource"] = "0ACU"
			refreshed.RawConfig = adbLakeVersionRawConfigValue(t, res, newConfig)
			refreshed.RawState = adbLakeVersionRawConfigValue(t, res, remoteConfig)
			revertDiff, err := res.Diff(context.Background(), refreshed, sdktf.NewResourceConfigRaw(newConfig), nil)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := revertDiff.Attributes["compute_resource"]; !ok {
				t.Fatal("restoring the old Legacy value after scaling failure must produce a diff")
			}
			revertDiff.RawConfig = refreshed.RawConfig
			revertDiff.RawState = refreshed.RawState
			dRecovered, err := schema.InternalMap(res.Schema).Data(refreshed, revertDiff)
			if err != nil {
				t.Fatal(err)
			}
			if err := res.Update(dRecovered, client); err != nil {
				t.Fatal(err)
			}
			mu.Lock()
			defer mu.Unlock()
			if len(modifyForms) != 3 {
				t.Fatalf("ModifyDBCluster calls = %d, want conversion, failed scaling and explicit revert", len(modifyForms))
			}
			if got := modifyForms[2].Get("ComputeResource"); got != "32ACU" {
				t.Fatalf("reverted ComputeResource = %q, want 32ACU", got)
			}
		})
	}
}

func TestUnitAdbDbClusterLakeVersionSimultaneousScalingStopsAtDeadline(t *testing.T) {
	res := ResourceAdbDbClusterLakeVersion()
	res.Timeouts.Update = schema.DefaultTimeout(50 * time.Millisecond)
	oldConfig := map[string]interface{}{
		"db_cluster_version":  "5.0",
		"payment_type":        "PayAsYouGo",
		"vpc_id":              "vpc-mock",
		"vswitch_id":          "vsw-mock",
		"zone_id":             "cn-beijing-h",
		"product_form":        "LegacyForm",
		"compute_resource":    "32ACU",
		"storage_resource":    "0ACU",
		"reserved_node_size":  "8ACU",
		"reserved_node_count": 3,
	}
	newConfig := make(map[string]interface{}, len(oldConfig))
	for key, value := range oldConfig {
		newConfig[key] = value
	}
	newConfig["product_form"] = "IntegrationForm"
	newConfig["compute_resource"] = "48ACU"
	dOld := schema.TestResourceDataRaw(t, res.Schema, oldConfig)
	dOld.SetId("am-conversion-deadline")
	oldState := dOld.State()
	oldState.RawConfig = adbLakeVersionRawConfigValue(t, res, oldConfig)
	oldState.RawState = adbLakeVersionRawConfigValue(t, res, oldConfig)
	diff, err := res.Diff(context.Background(), oldState, sdktf.NewResourceConfigRaw(newConfig), nil)
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = adbLakeVersionRawConfigValue(t, res, newConfig)
	diff.RawState = oldState.RawState
	_, err = schema.InternalMap(res.Schema).Data(oldState, diff)
	if err != nil {
		t.Fatal(err)
	}

	var modifies atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "ModifyDBCluster":
			modifies.Add(1)
			_, _ = w.Write([]byte(`{}`))
		case "DescribeDBClusterAttribute":
			_, _ = w.Write([]byte(`{"Items":{"DBCluster":[{"DBClusterId":"am-conversion-deadline","DBClusterStatus":"Running","ProductForm":"IntegrationForm","ProductVersion":"EnterpriseVersion","ComputeResource":"0ACU","StorageResource":"24ACU","ReservedNodeSize":"8ACU","ReservedNodeCount":3}]}}`))
		case "DescribeClusterAccessWhiteList":
			_, _ = w.Write([]byte(`{"Items":{"IPArray":[{"SecurityIPList":"127.0.0.1"}]}}`))
		case "DescribeDBClusterSSL":
			_, _ = w.Write([]byte(`{"SSLEnabled":false}`))
		default:
			t.Errorf("unexpected action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	client := newADBLakeVersionUnitClient(t, server.URL)
	started := time.Now()
	_, diags := res.Apply(context.Background(), oldState, diff, client)
	if !diags.HasError() {
		t.Fatal("the shared Update deadline must stop the sequence")
	}
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("conversion sequence exceeded the shared deadline: %s", elapsed)
	}
	if got := modifies.Load(); got != 1 {
		t.Fatalf("ModifyDBCluster calls = %d, want no scaling request after deadline", got)
	}
}

func TestUnitAdbDbClusterLakeVersionAuxiliaryUpdateRetryBoundary(t *testing.T) {
	for _, tc := range []struct {
		name       string
		attr       string
		oldValue   interface{}
		newValue   interface{}
		action     string
		requestKey string
		wantValue  string
	}{
		{"whitelist", "security_ips", "127.0.0.1", "10.0.0.1", "ModifyClusterAccessWhiteList", "SecurityIps", "10.0.0.1"},
		{"ssl", "enable_ssl", false, true, "ModifyDBClusterSSL", "EnableSSL", "true"},
		{"description", "db_cluster_description", "old", "new", "ModifyDBClusterDescription", "DBClusterDescription", "new"},
		{"resource_group", "resource_group_id", "rg-old", "rg-new", "ModifyDBClusterResourceGroup", "NewResourceGroupId", "rg-new"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, mode := range []string{"expired", "terminal"} {
				t.Run(mode, func(t *testing.T) {
					res := ResourceAdbDbClusterLakeVersion()
					res.Timeouts.Update = schema.DefaultTimeout(time.Second)
					if mode == "expired" {
						res.Timeouts.Update = schema.DefaultTimeout(time.Nanosecond)
					}
					oldConfig := map[string]interface{}{
						"db_cluster_version": "5.0",
						"payment_type":       "PayAsYouGo",
						"vpc_id":             "vpc-mock",
						"vswitch_id":         "vsw-mock",
						"zone_id":            "cn-beijing-h",
						tc.attr:              tc.oldValue,
					}
					newConfig := make(map[string]interface{}, len(oldConfig))
					for key, value := range oldConfig {
						newConfig[key] = value
					}
					newConfig[tc.attr] = tc.newValue
					dOld := schema.TestResourceDataRaw(t, res.Schema, oldConfig)
					dOld.SetId("am-auxiliary-" + tc.name)
					oldState := dOld.State()
					oldState.RawConfig = adbLakeVersionRawConfigValue(t, res, oldConfig)
					oldState.RawState = adbLakeVersionRawConfigValue(t, res, oldConfig)
					diff, err := res.Diff(context.Background(), oldState, sdktf.NewResourceConfigRaw(newConfig), nil)
					if err != nil {
						t.Fatal(err)
					}
					diff.RawConfig = adbLakeVersionRawConfigValue(t, res, newConfig)
					diff.RawState = oldState.RawState
					_, err = schema.InternalMap(res.Schema).Data(oldState, diff)
					if err != nil {
						t.Fatal(err)
					}

					var calls atomic.Int32
					server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						_ = r.ParseForm()
						w.Header().Set("Content-Type", "application/json")
						if r.Form.Get("Action") != tc.action {
							t.Errorf("unexpected action: %s", r.Form.Get("Action"))
							w.WriteHeader(http.StatusBadRequest)
							return
						}
						calls.Add(1)
						if got := r.Form.Get(tc.requestKey); got != tc.wantValue {
							t.Errorf("%s = %q, want %q", tc.requestKey, got, tc.wantValue)
						}
						w.WriteHeader(http.StatusBadRequest)
						_, _ = w.Write([]byte(`{"Code":"InvalidParameter","Message":"terminal request rejection"}`))
					}))
					t.Cleanup(server.Close)
					client := newADBLakeVersionUnitClient(t, server.URL)
					_, diags := res.Apply(context.Background(), oldState, diff, client)
					if !diags.HasError() {
						t.Fatal("expired or terminally rejected update must return an error")
					}
					wantCalls := int32(1)
					if mode == "expired" {
						wantCalls = 0
					}
					if got := calls.Load(); got != wantCalls {
						t.Fatalf("%s calls = %d, want %d", tc.action, got, wantCalls)
					}
				})
			}
		})
	}
}
