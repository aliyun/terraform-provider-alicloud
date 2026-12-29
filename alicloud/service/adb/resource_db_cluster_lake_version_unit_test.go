package adb

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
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
	d, _ := schema.InternalMap(ResourceAdbDbClusterLakeVersion().Schema).Data(nil, nil)
	d.MarkNewResource()
	assert.Nil(t, d.Set("db_cluster_version", "5.0"))
	assert.Nil(t, d.Set("vpc_id", "vpc-mock"))
	assert.Nil(t, d.Set("vswitch_id", "vsw-mock"))
	assert.Nil(t, d.Set("zone_id", "cn-hangzhou-h"))
	assert.Nil(t, d.Set("payment_type", "PayAsYouGo"))
	assert.Nil(t, d.Set("compute_resource", "16ACU"))
	assert.Nil(t, d.Set("storage_resource", "0ACU"))
	assert.Nil(t, d.Set("source_db_cluster_id", "am-source"))
	assert.Nil(t, d.Set("backup_set_id", "bs-123"))
	assert.Nil(t, d.Set("restore_type", "backup"))
	assert.Nil(t, d.Set("restore_to_time", "2026-01-01T00:00:00Z"))
	assert.Nil(t, d.Set("routing_controller_node_size", "4"))
	assert.Nil(t, d.Set("routing_controller_node_count_paid", 2))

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
