package sdkv2

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
)

const fcEndpointTestRegion = "cn-hangzhou"

// startFcEndpointServer stands in for an FC API host: it answers every
// request with a terminal JSON error and records the hosts it served. Only
// where the traffic went matters to these tests. It hands out both the raw
// server URL (scheme included) and the bare host:port form.
func startFcEndpointServer(t *testing.T) (url func() string, host func() string, servedHosts func() []string) {
	t.Helper()
	var mu sync.Mutex
	var hosts []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hosts = append(hosts, r.Host)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"Code":"InvalidParameter","Message":"fc endpoint wiring test","RequestId":"test"}`)
	}))
	t.Cleanup(server.Close)
	return func() string {
			return server.URL
		}, func() string {
			return strings.TrimPrefix(server.URL, "http://")
		}, func() []string {
			mu.Lock()
			defer mu.Unlock()
			return append([]string(nil), hosts...)
		}
}

// prepareFcProviderEnv isolates FC endpoint resolution from the host
// environment: credentials, region, both endpoint env forms for fc and
// fc_open, and proxies.
func prepareFcProviderEnv(t *testing.T) {
	t.Helper()
	clearCredentialEnv(t)
	t.Setenv("ALICLOUD_REGION", "")
	t.Setenv("ALIBABA_CLOUD_REGION", "")
	t.Setenv("ALIBABA_CLOUD_ENDPOINT_FC", "")
	t.Setenv("FC_ENDPOINT", "")
	t.Setenv("ALIBABA_CLOUD_ENDPOINT_FC_OPEN", "")
	t.Setenv("FC_OPEN_ENDPOINT", "")
	for _, variable := range []string{"HTTP_PROXY", "HTTPS_PROXY", "http_proxy", "https_proxy", "ALL_PROXY", "all_proxy", "TF_ENDPOINT_PATH"} {
		t.Setenv(variable, "")
	}
	t.Setenv("NO_PROXY", "*")
	t.Setenv("no_proxy", "*")
}

// configureFcProvider runs providerConfigure with the given endpoints block
// and returns the configured client. account_id keeps endpoint prefix
// resolution off the network.
func configureFcProvider(t *testing.T, endpoints map[string]string) *connectivity.AliyunClient {
	t.Helper()
	block := make(map[string]interface{}, len(endpoints))
	for key, val := range endpoints {
		block[key] = val
	}
	raw := map[string]interface{}{
		"access_key": "test-access-key",
		"secret_key": "test-secret-key",
		"region":     fcEndpointTestRegion,
		"account_id": "1824722478223965",
		"protocol":   "HTTP",
		"endpoints":  []interface{}{block},
	}
	return configureProvider(t, raw)
}

// callFcOpenChannel fires one FC V2 API call exactly the way
// alicloud_fc_layer_version and the fcv2 resources do: through the
// "FC-Open" ROA product code, which resolves the endpoint under the
// "fc_open" key.
func callFcOpenChannel(client *connectivity.AliyunClient) error {
	_, err := client.RoaPost("FC-Open", "2021-04-06", "/2021-04-06/layers/fc-endpoint-wiring", nil, nil, nil, false)
	return err
}

// TestUnitProviderConfigure_FcEndpointBackfillDrivesFcOpenChannel verifies
// that FC-Open uses endpoints.fc when endpoints.fc_open is unset. Each case
// starts two local servers and checks which one receives the request.
func TestUnitProviderConfigure_FcEndpointBackfillDrivesFcOpenChannel(t *testing.T) {
	for _, tc := range []struct {
		name string
		// endpoints builds the endpoints block from the two host values.
		endpoints func(fcHost, fcOpenHost string) map[string]string
		// want selects which host must receive the FC-Open traffic.
		want func(fcHost, fcOpenHost string) string
	}{
		{
			// A single endpoints.fc setting also routes FC-Open requests.
			name: "fc only backfills the fc_open channel",
			endpoints: func(fcHost, fcOpenHost string) map[string]string {
				return map[string]string{"fc": fcHost}
			},
			want: func(fcHost, fcOpenHost string) string { return fcHost },
		},
		{
			// A whitespace-only fc_open is not a configuration, so the fc
			// backfill fills it.
			name: "blank fc_open backfills from fc",
			endpoints: func(fcHost, fcOpenHost string) map[string]string {
				return map[string]string{"fc": fcHost, "fc_open": "  "}
			},
			want: func(fcHost, fcOpenHost string) string { return fcHost },
		},
		{
			// An explicit fc_open always wins: the backfill must not
			// overwrite it with the fc value.
			name: "explicit fc_open wins over fc",
			endpoints: func(fcHost, fcOpenHost string) map[string]string {
				return map[string]string{"fc": "fc-loser.example.com", "fc_open": fcOpenHost}
			},
			want: func(fcHost, fcOpenHost string) string { return fcOpenHost },
		},
		{
			// A user who only configures fc_open keeps it, exactly as
			// before the fc_open channel existed.
			name: "fc_open only is served directly",
			endpoints: func(fcHost, fcOpenHost string) map[string]string {
				return map[string]string{"fc_open": fcOpenHost}
			},
			want: func(fcHost, fcOpenHost string) string { return fcOpenHost },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prepareFcProviderEnv(t)
			// Fresh servers per case keep the served-host counters local.
			_, fcHost, fcServed := startFcEndpointServer(t)
			_, fcOpenHost, fcOpenServed := startFcEndpointServer(t)
			wantHost := tc.want(fcHost(), fcOpenHost())

			client := configureFcProvider(t, tc.endpoints(fcHost(), fcOpenHost()))
			err := callFcOpenChannel(client)

			served := append(fcServed(), fcOpenServed()...)
			if len(served) == 0 {
				t.Fatalf("no request reached any FC endpoint; want %q; call error: %v", wantHost, err)
			}
			for _, host := range served {
				if host != wantHost {
					t.Fatalf("FC request host = %q, want the configured endpoint %q", host, wantHost)
				}
			}
		})
	}
}

// TestUnitProviderConfigure_FcEndpointBackfillStripsScheme verifies that
// copying endpoints.fc to fc_open strips the URL scheme. The ROA SDK
// expects a bare host and adds the provider protocol itself.
func TestUnitProviderConfigure_FcEndpointBackfillStripsScheme(t *testing.T) {
	prepareFcProviderEnv(t)
	// httptest.Server.URL carries its http:// scheme, standing in for the
	// customer's "https://host:port" style endpoints.fc value.
	fcURL, fcHost, fcServed := startFcEndpointServer(t)

	client := configureFcProvider(t, map[string]string{"fc": fcURL()})
	err := callFcOpenChannel(client)

	served := fcServed()
	if len(served) != 1 {
		t.Fatalf("requests served = %d, want exactly 1 to the configured fc endpoint; call error: %v", len(served), err)
	}
	if served[0] != fcHost() {
		t.Fatalf("FC request host = %q, want the test server host %q", served[0], fcHost())
	}
}
