package sdkv2

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	sdkendpoints "github.com/aliyun/alibaba-cloud-sdk-go/sdk/endpoints"
	r_kvstore "github.com/aliyun/alibaba-cloud-sdk-go/services/r-kvstore"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
)

const kvstoreEndpointTestRegion = "cn-hangzhou"

// startKvstoreEndpointServer serves a terminal JSON error for every request
// and records the hosts it served, standing in for the R-KVStore API: what
// matters to these tests is only where the SDK traffic went. The returned
// servedHosts snapshot is taken after the SDK call, and callErr is the error
// the call returned so a failure explains why nothing arrived.
func startKvstoreEndpointServer(t *testing.T) (host func() string, servedHosts func() []string) {
	t.Helper()
	var mu sync.Mutex
	var hosts []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hosts = append(hosts, r.Host)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"Code":"InvalidInstanceId.NotFound","Message":"kvstore endpoint wiring test","RequestId":"test"}`)
	}))
	t.Cleanup(server.Close)
	want := strings.TrimPrefix(server.URL, "http://")
	return func() string {
			return want
		}, func() []string {
			mu.Lock()
			defer mu.Unlock()
			return append([]string(nil), hosts...)
		}
}

// prepareKvstoreProviderEnv isolates provider endpoint resolution from the
// host environment: credentials, region, both endpoint env forms
// (ALIBABA_CLOUD_ENDPOINT_R_KVSTORE and the legacy R_KVSTORE_ENDPOINT), and
// proxies. It also snapshots the process-global legacy-SDK endpoint mapping
// that WithRKvstoreClient registers, restoring it afterwards so this test's
// local server port does not leak into other tests in this package.
func prepareKvstoreProviderEnv(t *testing.T) {
	t.Helper()
	clearCredentialEnv(t)
	t.Setenv("ALICLOUD_REGION", "")
	t.Setenv("ALIBABA_CLOUD_REGION", "")
	t.Setenv("ALIBABA_CLOUD_ENDPOINT_R_KVSTORE", "")
	t.Setenv("R_KVSTORE_ENDPOINT", "")
	for _, variable := range []string{"HTTP_PROXY", "HTTPS_PROXY", "http_proxy", "https_proxy", "ALL_PROXY", "all_proxy", "TF_ENDPOINT_PATH"} {
		t.Setenv(variable, "")
	}
	t.Setenv("NO_PROXY", "*")
	t.Setenv("no_proxy", "*")

	savedMapping := sdkendpoints.GetEndpointFromMap(kvstoreEndpointTestRegion, "r-kvstore")
	t.Cleanup(func() {
		_ = sdkendpoints.AddEndpointMapping(kvstoreEndpointTestRegion, "r-kvstore", savedMapping)
	})
}

// configureRKvstoreProvider runs providerConfigure with an endpoints block
// built from the given values and returns the configured client plus the
// block as the provider saw it, for failure messages.
func configureRKvstoreProvider(t *testing.T, host func() string, endpoints map[string]interface{}) (*connectivity.AliyunClient, map[string]interface{}) {
	t.Helper()
	// A "" value is replaced with the test server host, so each case only
	// spells out the keys it exercises and the values that must lose. The
	// returned configured map keeps the substituted values for failure
	// messages.
	configured := make(map[string]interface{}, len(endpoints))
	for key, val := range endpoints {
		if val == "" {
			val = host()
		}
		configured[key] = val
	}
	raw := map[string]interface{}{
		"access_key": "test-access-key",
		"secret_key": "test-secret-key",
		"region":     kvstoreEndpointTestRegion,
		"protocol":   "HTTP",
		"endpoints":  []interface{}{configured},
	}
	return configureProvider(t, raw), configured
}

// requireRKvstoreTrafficReached asserts every served request hit the test
// server. When nothing arrived the SDK call error is printed, which is the
// only clue about where the call actually went.
func requireRKvstoreTrafficReached(t *testing.T, want func() string, served []string, callErr error, configured map[string]interface{}) {
	t.Helper()
	if len(served) == 0 {
		t.Fatalf("no request reached the R-KVStore endpoint %q configured through %v; SDK call error: %v", want(), configured, callErr)
	}
	for _, host := range served {
		if host != want() {
			t.Fatalf("R-KVStore request host = %q, want the configured endpoint %q", host, want())
		}
	}
}

// callRKvstoreDescribeViaLegacySDK runs one R-KVStore call through the legacy
// SDK client, the path the provider's r-kvstore resources use. The client's
// domain comes from the process-global mapping WithRKvstoreClient fills from
// the resolved endpoint.
func callRKvstoreDescribeViaLegacySDK(client *connectivity.AliyunClient) error {
	_, err := client.WithRKvstoreClient(func(r_kvstoreClient *r_kvstore.Client) (interface{}, error) {
		request := r_kvstore.CreateDescribeDBInstanceNetInfoRequest()
		request.InstanceId = "i-kvstore-endpoint-wiring"
		return r_kvstoreClient.DescribeDBInstanceNetInfo(request)
	})
	return err
}

// callRKvstoreCreateViaTeaRpc runs one R-KVStore CreateInstance call through
// the Tea RPC client — the path that actually fired in ticket #78056841's
// ActionTrail events. It resolves the endpoint under the "r_kvstore" product
// key just like the legacy SDK.
func callRKvstoreCreateViaTeaRpc(client *connectivity.AliyunClient) error {
	_, err := client.RpcPost("R-kvstore", "2015-01-01", "CreateInstance",
		map[string]interface{}{"InstanceName": "kvstore-endpoint-wiring"}, nil, false)
	return err
}

// The deprecatedEndpointMap fallback keeps r_kvstore > redisa > kvstore: when
// the r_kvstore key itself is blank, the first non-blank alias fills it, so an
// explicit r_kvstore always wins and a blank value is not a configuration.
// Every case below drives providerConfigure end to end and asserts the SDK
// traffic reached the configured local server.
func TestUnitProviderConfigure_RKvstoreEndpointFallbackPriority_LegacySDK(t *testing.T) {
	for _, testCase := range []struct {
		name      string
		endpoints map[string]interface{}
	}{
		{
			// The index documentation promises that endpoints.kvstore selects
			// the R-KVStore (Redis) endpoint; the fallback feeds the documented
			// key into the "r_kvstore" product code the SDK resolves.
			name:      "kvstore only drives the SDK",
			endpoints: map[string]interface{}{"kvstore": ""},
		},
		{
			name:      "explicit r_kvstore drives the SDK",
			endpoints: map[string]interface{}{"r_kvstore": ""},
		},
		{
			// The deprecated redisa key fills r_kvstore through the real
			// providerConfigure fallback, not a pre-filled fixture.
			name:      "deprecated redisa only drives the SDK",
			endpoints: map[string]interface{}{"redisa": ""},
		},
		{
			// r_kvstore > redisa > kvstore: an explicit r_kvstore value wins
			// over both aliases.
			name: "r_kvstore wins over redisa and kvstore",
			endpoints: map[string]interface{}{
				"r_kvstore": "",
				"redisa":    "redisa-alias.example.com",
				"kvstore":   "kvstore-alias.example.com",
			},
		},
		{
			// r_kvstore > redisa > kvstore: the deprecated redisa alias wins
			// over the kvstore alias when both coexist.
			name: "redisa wins over kvstore",
			endpoints: map[string]interface{}{
				"redisa":  "",
				"kvstore": "kvstore-alias.example.com",
			},
		},
		{
			// Whitespace boundary: a whitespace-only r_kvstore is not a
			// configuration, so the kvstore alias fills it.
			name: "blank r_kvstore yields to kvstore",
			endpoints: map[string]interface{}{
				"r_kvstore": " ",
				"kvstore":   "",
			},
		},
		{
			// Whitespace boundary: a whitespace-only redisa is skipped by the
			// ordered fallback, so the kvstore alias fills r_kvstore.
			name: "blank redisa yields to kvstore",
			endpoints: map[string]interface{}{
				"redisa":  "  ",
				"kvstore": "",
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			prepareKvstoreProviderEnv(t)
			host, servedHosts := startKvstoreEndpointServer(t)
			client, configured := configureRKvstoreProvider(t, host, testCase.endpoints)

			callErr := callRKvstoreDescribeViaLegacySDK(client)
			requireRKvstoreTrafficReached(t, host, servedHosts(), callErr, configured)
		})
	}
}

// The same fallback priority holds on the Tea RPC path that ticket #78056841
// actually triggered (CreateInstance through RpcPost): both SDKs resolve the
// endpoint from the same providerConfigured "r_kvstore" key.
func TestUnitProviderConfigure_RKvstoreEndpointFallbackPriority_TeaRpc(t *testing.T) {
	for _, testCase := range []struct {
		name      string
		endpoints map[string]interface{}
	}{
		{
			// The ticket's exact symptom: a kvstore-only endpoints block sent
			// CreateInstance to the public endpoint; it must reach the
			// configured host instead.
			name:      "kvstore only drives the Tea RPC call",
			endpoints: map[string]interface{}{"kvstore": ""},
		},
		{
			name: "r_kvstore wins over redisa and kvstore",
			endpoints: map[string]interface{}{
				"r_kvstore": "",
				"redisa":    "redisa-alias.example.com",
				"kvstore":   "kvstore-alias.example.com",
			},
		},
		{
			name: "redisa wins over kvstore",
			endpoints: map[string]interface{}{
				"redisa":  "",
				"kvstore": "kvstore-alias.example.com",
			},
		},
		{
			name: "blank r_kvstore yields to kvstore",
			endpoints: map[string]interface{}{
				"r_kvstore": " ",
				"kvstore":   "",
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			prepareKvstoreProviderEnv(t)
			host, servedHosts := startKvstoreEndpointServer(t)
			client, configured := configureRKvstoreProvider(t, host, testCase.endpoints)

			callErr := callRKvstoreCreateViaTeaRpc(client)
			requireRKvstoreTrafficReached(t, host, servedHosts(), callErr, configured)
		})
	}
}

// The fallback stores the alias value trimmed, matching how every
// config.XxxEndpoint field normalizes the same block.
func TestUnitProviderConfigure_KvstoreAliasValueFillsTrimmed(t *testing.T) {
	prepareKvstoreProviderEnv(t)
	host, servedHosts := startKvstoreEndpointServer(t)

	endpoints := map[string]interface{}{"kvstore": " " + host() + " "}
	client, configured := configureRKvstoreProvider(t, host, endpoints)

	callErr := callRKvstoreDescribeViaLegacySDK(client)
	requireRKvstoreTrafficReached(t, host, servedHosts(), callErr, configured)
}
