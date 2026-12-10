package client

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	util "github.com/alibabacloud-go/tea-utils/service"
	tea "github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/endpoints"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ots"
	otsTunnel "github.com/aliyun/aliyun-tablestore-go-sdk/tunnel"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/stretchr/testify/assert"
)

func newOtsEndpointClient(t *testing.T, regionId, otsEndpoint, otsOpenapiEndpoint string) *AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("access-key").
		SetAccessKeySecret("secret-key"))
	if err != nil {
		t.Fatalf("create credential: %v", err)
	}
	endpoints := &sync.Map{}
	if otsEndpoint != "" {
		endpoints.Store("ots", otsEndpoint)
	}
	return &AliyunClient{
		RegionId: regionId,
		config: &config.Config{
			RegionId:           regionId,
			Credential:         credential,
			Endpoints:          endpoints,
			OtsEndpoint:        otsEndpoint,
			OtsOpenapiEndpoint: otsOpenapiEndpoint,
		},
		otsTunnelConnByInstanceName: make(map[string]otsTunnel.TunnelClient),
	}
}

func clearOtsEndpointEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{"OTS_ENDPOINT", "ALIBABA_CLOUD_ENDPOINT_OTS", "ALIBABA_CLOUD_ENDPOINT_TABLESTORE", "TABLESTORE_ENDPOINT", "TF_ENDPOINT_PATH"} {
		t.Setenv(key, "")
	}
}

func TestUnitOtsEndpointWithInstance(t *testing.T) {
	cases := []struct {
		name     string
		endpoint string
		instance string
		want     string
	}{
		{
			name:     "custom DNS proxy host is used unchanged",
			endpoint: "ots-proxy.example.com",
			instance: "myinstance",
			want:     "ots-proxy.example.com",
		},
		{
			name:     "custom DNS proxy host with scheme, port and path is used unchanged",
			endpoint: "https://ots-proxy.example.com:8443/api",
			instance: "myinstance",
			want:     "https://ots-proxy.example.com:8443/api",
		},
		{
			name:     "scheme is preserved on custom hosts",
			endpoint: "https://ots.example.com",
			instance: "myinstance",
			want:     "https://ots.example.com",
		},
		{
			name:     "upper case scheme is preserved on custom hosts",
			endpoint: "HTTPS://ots.example.com",
			instance: "myinstance",
			want:     "HTTPS://ots.example.com",
		},
		{
			name:     "instance scoped endpoint is kept",
			endpoint: "https://myinstance.cn-hangzhou.ots.aliyuncs.com",
			instance: "myinstance",
			want:     "https://myinstance.cn-hangzhou.ots.aliyuncs.com",
		},
		{
			name:     "instance label match is case insensitive",
			endpoint: "https://MyInstance.cn-hangzhou.ots.aliyuncs.com",
			instance: "myinstance",
			want:     "https://MyInstance.cn-hangzhou.ots.aliyuncs.com",
		},
		{
			name:     "custom instance domain is used unchanged",
			endpoint: "table-data.corp.example.com",
			instance: "myinstance",
			want:     "table-data.corp.example.com",
		},
		{
			name:     "port is preserved on custom hosts",
			endpoint: "http://tablestore.invalid:8080",
			instance: "myinstance",
			want:     "http://tablestore.invalid:8080",
		},
		{
			name:     "instance host with port is kept",
			endpoint: "http://myinstance:8080",
			instance: "myinstance",
			want:     "http://myinstance:8080",
		},
		{
			name:     "custom single label host with port is used unchanged",
			endpoint: "http://tablestore:8080",
			instance: "myinstance",
			want:     "http://tablestore:8080",
		},
		{
			name:     "instance host with port and path is kept",
			endpoint: "https://myinstance:8443/base",
			instance: "myinstance",
			want:     "https://myinstance:8443/base",
		},
		{
			name:     "path is preserved on custom hosts",
			endpoint: "https://ots.example.com/base",
			instance: "myinstance",
			want:     "https://ots.example.com/base",
		},
		{
			name:     "IPv4 literal with port and path is kept",
			endpoint: "http://127.0.0.1:8080/base",
			instance: "myinstance",
			want:     "http://127.0.0.1:8080/base",
		},
		{
			name:     "IPv6 literal with port and path is kept",
			endpoint: "http://[::1]:8080/base",
			instance: "myinstance",
			want:     "http://[::1]:8080/base",
		},
		{
			name:     "scoped IPv6 literal with URL encoded zone is kept",
			endpoint: "http://[fe80::1%25eth0]:8080/base",
			instance: "myinstance",
			want:     "http://[fe80::1%25eth0]:8080/base",
		},
		{
			name:     "openapi style host is used unchanged",
			endpoint: "ots.cn-hangzhou.aliyuncs.com",
			instance: "myinstance",
			want:     "ots.cn-hangzhou.aliyuncs.com",
		},
		{
			name:     "tablestore openapi host is used unchanged",
			endpoint: "tablestore.cn-hangzhou.aliyuncs.com",
			instance: "myinstance",
			want:     "tablestore.cn-hangzhou.aliyuncs.com",
		},
		{
			name:     "host without a region label is used unchanged",
			endpoint: "https://ots.aliyuncs.com",
			instance: "myinstance",
			want:     "https://ots.aliyuncs.com",
		},
		{
			name:     "official regional shared host gets instance prefix",
			endpoint: "cn-hangzhou.ots.aliyuncs.com",
			instance: "myinstance",
			want:     "myinstance.cn-hangzhou.ots.aliyuncs.com",
		},
		{
			name:     "official regional shared host with scheme is expanded",
			endpoint: "https://cn-hangzhou.ots.aliyuncs.com",
			instance: "myinstance",
			want:     "https://myinstance.cn-hangzhou.ots.aliyuncs.com",
		},
		{
			name:     "official regional shared host with port is expanded",
			endpoint: "http://cn-hangzhou.ots.aliyuncs.com:8080",
			instance: "myinstance",
			want:     "http://myinstance.cn-hangzhou.ots.aliyuncs.com:8080",
		},
		{
			name:     "official regional shared host with path is expanded",
			endpoint: "https://cn-hangzhou.ots.aliyuncs.com/base",
			instance: "myinstance",
			want:     "https://myinstance.cn-hangzhou.ots.aliyuncs.com/base",
		},
		{
			name:     "official regional shared host match is case insensitive",
			endpoint: "CN-Hangzhou.Ots.Aliyuncs.Com",
			instance: "myinstance",
			want:     "myinstance.CN-Hangzhou.Ots.Aliyuncs.Com",
		},
		{
			name:     "template placeholder with scheme, port and path is replaced",
			endpoint: "https://{instance}.ots-proxy.example.com:8443/api",
			instance: "myinstance",
			want:     "https://myinstance.ots-proxy.example.com:8443/api",
		},
		{
			name:     "template placeholder in bare host is replaced",
			endpoint: "{instance}.cn-hangzhou.ots.example.com",
			instance: "myinstance",
			want:     "myinstance.cn-hangzhou.ots.example.com",
		},
		{
			name:     "template placeholder with official host form is replaced",
			endpoint: "https://{instance}.cn-hangzhou.ots.aliyuncs.com",
			instance: "myinstance",
			want:     "https://myinstance.cn-hangzhou.ots.aliyuncs.com",
		},
		{
			name:     "template placeholder without an instance is kept",
			endpoint: "https://{instance}.ots-proxy.example.com",
			instance: "",
			want:     "https://{instance}.ots-proxy.example.com",
		},
		{
			name:     "empty instance keeps endpoint",
			endpoint: "https://ots.example.com",
			instance: "",
			want:     "https://ots.example.com",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, otsEndpointWithInstance(c.endpoint, c.instance))
		})
	}
}

func TestUnitOtsDataEndpoint(t *testing.T) {
	t.Run("configured DNS proxy endpoint is used unchanged", func(t *testing.T) {
		clearOtsEndpointEnv(t)
		client := newOtsEndpointClient(t, "cn-hangzhou-idpt-5", "ots-proxy.example.com", "")
		assert.Equal(t, "ots-proxy.example.com", client.otsDataEndpoint("myinstance"))
	})

	t.Run("configured reverse proxy endpoint with scheme, port and path is used unchanged", func(t *testing.T) {
		clearOtsEndpointEnv(t)
		client := newOtsEndpointClient(t, "cn-hangzhou", "https://ots-proxy.example.com:8443/api", "")
		assert.Equal(t, "https://ots-proxy.example.com:8443/api", client.otsDataEndpoint("demo"))
	})

	t.Run("configured official regional shared host is expanded for the instance", func(t *testing.T) {
		clearOtsEndpointEnv(t)
		client := newOtsEndpointClient(t, "cn-hangzhou", "cn-hangzhou.ots.aliyuncs.com", "")
		assert.Equal(t, "myinstance.cn-hangzhou.ots.aliyuncs.com", client.otsDataEndpoint("myinstance"))
	})

	t.Run("configured template endpoint is expanded for the instance", func(t *testing.T) {
		clearOtsEndpointEnv(t)
		client := newOtsEndpointClient(t, "cn-hangzhou", "https://{instance}.ots-proxy.example.com:8443/api", "")
		assert.Equal(t, "https://myinstance.ots-proxy.example.com:8443/api", client.otsDataEndpoint("myinstance"))
	})

	t.Run("configured instance endpoint is kept", func(t *testing.T) {
		clearOtsEndpointEnv(t)
		client := newOtsEndpointClient(t, "cn-hangzhou", "https://myinstance.cn-hangzhou.ots.aliyuncs.com", "")
		assert.Equal(t, "https://myinstance.cn-hangzhou.ots.aliyuncs.com", client.otsDataEndpoint("myinstance"))
	})

	t.Run("environment regional shared host is expanded for the instance", func(t *testing.T) {
		clearOtsEndpointEnv(t)
		t.Setenv("OTS_ENDPOINT", "cn-hangzhou.ots.aliyuncs.com")
		client := newOtsEndpointClient(t, "cn-hangzhou", "", "")
		assert.Equal(t, "myinstance.cn-hangzhou.ots.aliyuncs.com", client.otsDataEndpoint("myinstance"))
	})

	t.Run("environment DNS proxy endpoint is used unchanged", func(t *testing.T) {
		clearOtsEndpointEnv(t)
		t.Setenv("OTS_ENDPOINT", "ots-proxy.example.com")
		client := newOtsEndpointClient(t, "cn-hangzhou", "", "")
		assert.Equal(t, "ots-proxy.example.com", client.otsDataEndpoint("myinstance"))
	})

	t.Run("openapi endpoint does not change the data endpoint", func(t *testing.T) {
		clearOtsEndpointEnv(t)
		client := newOtsEndpointClient(t, "cn-hangzhou", "", "tablestore-intranet.cn-hangzhou.example.com")
		assert.Equal(t, "myinstance.cn-hangzhou.ots.aliyuncs.com", client.otsDataEndpoint("myinstance"))
	})

	t.Run("default endpoint is used when nothing is configured", func(t *testing.T) {
		clearOtsEndpointEnv(t)
		client := newOtsEndpointClient(t, "cn-hangzhou", "", "")
		assert.Equal(t, "myinstance.cn-hangzhou.ots.aliyuncs.com", client.otsDataEndpoint("myinstance"))
	})
}

// TestUnitOtsDataEndpointIsolatedPerAlias reproduces two provider aliases in
// the same region that configure different OTS data-plane endpoints. The data
// endpoint of each alias must follow its own ots endpoint configuration.
func TestUnitOtsDataEndpointIsolatedPerAlias(t *testing.T) {
	clearOtsEndpointEnv(t)
	const regionId = "cn-ots-data-alias-isolation-unit-test"
	clientA := newOtsEndpointClient(t, regionId, "ots-proxy-a.example.com", "")
	clientB := newOtsEndpointClient(t, regionId, "ots-proxy-b.example.com", "")
	assert.Equal(t, "ots-proxy-a.example.com", clientA.otsDataEndpoint("instance"))
	assert.Equal(t, "ots-proxy-b.example.com", clientB.otsDataEndpoint("instance"))
	assert.Equal(t, clientA.otsDataEndpoint("instance"), clientA.otsDataEndpoint("instance"))
}

func TestUnitOtsRoaClientEndpoint(t *testing.T) {
	t.Run("openapi endpoint is used without scheme", func(t *testing.T) {
		clearOtsEndpointEnv(t)
		client := newOtsEndpointClient(t, "cn-hangzhou-idpt-5", "", "https://tablestore-intranet.invalid/")
		conn, err := client.NewOtsRoaClient("tablestore")
		assert.NoError(t, err)
		if assert.NotNil(t, conn.EndpointHost) {
			assert.Equal(t, "tablestore-intranet.invalid", *conn.EndpointHost)
		}
	})

	t.Run("data endpoint does not change the openapi endpoint", func(t *testing.T) {
		clearOtsEndpointEnv(t)
		client := newOtsEndpointClient(t, "cn-hangzhou", "https://myinstance.cn-hangzhou.ots.aliyuncs.com", "")
		conn, err := client.NewOtsRoaClient("tablestore")
		assert.NoError(t, err)
		if assert.NotNil(t, conn.EndpointHost) {
			assert.Equal(t, "tablestore.cn-hangzhou.aliyuncs.com", *conn.EndpointHost)
		}
	})

	t.Run("default openapi endpoint is used when nothing is configured", func(t *testing.T) {
		clearOtsEndpointEnv(t)
		client := newOtsEndpointClient(t, "cn-hangzhou", "", "")
		conn, err := client.NewOtsRoaClient("tablestore")
		assert.NoError(t, err)
		if assert.NotNil(t, conn.EndpointHost) {
			assert.Equal(t, "tablestore.cn-hangzhou.aliyuncs.com", *conn.EndpointHost)
		}
	})
}

func TestUnitOtsOpenapiEndpointForV1Client(t *testing.T) {
	clearOtsEndpointEnv(t)
	const regionId = "cn-ots-openapi-unit-test"
	client := newOtsEndpointClient(t, regionId,
		"https://shared-ots.invalid",
		"https://tablestore-intranet.invalid")
	var otsClient *ots.Client
	if _, err := client.WithOtsClient(func(c *ots.Client) (interface{}, error) {
		otsClient = c
		return nil, nil
	}); err != nil {
		t.Fatalf("initialize the OTS v1 client: %v", err)
	}
	if assert.NotNil(t, otsClient) {
		assert.Equal(t, "tablestore-intranet.invalid", otsClient.Domain)
	}
	assert.Empty(t, endpoints.GetEndpointFromMap(regionId, "ots"))
}

func TestUnitOtsOpenapiEndpointFallsBackToOtsForV1Client(t *testing.T) {
	clearOtsEndpointEnv(t)
	const regionId = "cn-ots-openapi-fallback-unit-test"
	client := newOtsEndpointClient(t, regionId, "https://shared-ots.invalid", "")
	var otsClient *ots.Client
	if _, err := client.WithOtsClient(func(c *ots.Client) (interface{}, error) {
		otsClient = c
		return nil, nil
	}); err != nil {
		t.Fatalf("initialize the OTS v1 client: %v", err)
	}
	if assert.NotNil(t, otsClient) {
		assert.Equal(t, "shared-ots.invalid", otsClient.Domain)
	}
	assert.Empty(t, endpoints.GetEndpointFromMap(regionId, "ots"))
}

// TestUnitOtsOpenapiEndpointIsolatedPerAlias reproduces two provider aliases in
// the same region that configure different OTS openapi endpoints and alternate
// requests. The wire host of each request must follow its own alias endpoint.
func TestUnitOtsOpenapiEndpointIsolatedPerAlias(t *testing.T) {
	const helperEnv = "OTS_OPENAPI_ALIAS_ISOLATION_TEST_HELPER"
	const mappingFileEnv = "OTS_OPENAPI_ALIAS_ISOLATION_MAPPING_FILE"
	const regionId = "cn-ots-alias-isolation-unit-test"
	const hostA = "tablestore-openapi-a.invalid"
	const hostB = "tablestore-openapi-b.invalid"

	if os.Getenv(helperEnv) == "1" {
		clientA := newOtsEndpointClient(t, regionId, "", "http://"+hostA)
		clientB := newOtsEndpointClient(t, regionId, "", "http://"+hostB)
		clientA.config.Protocol = "HTTP"
		clientB.config.Protocol = "HTTP"

		var otsA, otsB *ots.Client
		if _, err := clientA.WithOtsClient(func(c *ots.Client) (interface{}, error) {
			otsA = c
			return nil, nil
		}); err != nil {
			t.Fatalf("initialize OTS client A: %v", err)
		}
		if _, err := clientB.WithOtsClient(func(c *ots.Client) (interface{}, error) {
			otsB = c
			return nil, nil
		}); err != nil {
			t.Fatalf("initialize OTS client B: %v", err)
		}
		// Record what the shared SDK endpoint mapping holds after both aliases
		// are configured, so the parent process can assert that configuring an
		// alias leaves no process wide state behind.
		if path := os.Getenv(mappingFileEnv); path != "" {
			if err := os.WriteFile(path, []byte(endpoints.GetEndpointFromMap(regionId, "ots")), 0o600); err != nil {
				t.Fatalf("write endpoint mapping evidence: %v", err)
			}
		}
		// The proxy answers every request with 204; the SDK may report a body
		// or unmarshal error, but only the captured wire host matters here.
		for i := 0; i < 2; i++ {
			requestA := ots.CreateListInstanceRequest()
			requestA.RegionId = regionId
			_, _ = otsA.ListInstance(requestA)

			requestB := ots.CreateListInstanceRequest()
			requestB.RegionId = regionId
			_, _ = otsB.ListInstance(requestB)
		}
		return
	}

	requests := make(chan string, 8)
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case requests <- r.URL.Host:
		default:
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer proxy.Close()

	mappingFile := filepath.Join(t.TempDir(), "endpoint-mapping.txt")
	t.Setenv(helperEnv, "1")
	t.Setenv(mappingFileEnv, mappingFile)
	t.Setenv("HTTP_PROXY", proxy.URL)
	t.Setenv("http_proxy", "")
	t.Setenv("HTTPS_PROXY", "")
	t.Setenv("https_proxy", "")
	t.Setenv("NO_PROXY", "")
	t.Setenv("no_proxy", "")
	t.Setenv("REQUEST_METHOD", "")
	clearOtsEndpointEnv(t)
	cmd := exec.Command(os.Args[0], "-test.run=^TestUnitOtsOpenapiEndpointIsolatedPerAlias$")
	cmd.Env = os.Environ()
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("OTS alias isolation subprocess failed: %v\n%s", err, output)
	}

	want := []string{hostA, hostB, hostA, hostB}
	var got []string
	for len(got) < len(want) {
		select {
		case host := <-requests:
			got = append(got, host)
		case <-time.After(30 * time.Second):
			t.Fatalf("captured %d of %d OTS requests, hosts: %v", len(got), len(want), got)
		}
	}
	assert.Equal(t, want, got, "each alias must keep its own OTS openapi host across alternating requests")

	mapping, err := os.ReadFile(mappingFile)
	assert.NoError(t, err)
	assert.Empty(t, strings.TrimSpace(string(mapping)), "configuring an OTS openapi endpoint must not write the process wide endpoint mapping")
}

func TestUnitTableStoreTunnelRequestUsesInstanceEndpoint(t *testing.T) {
	const helperEnv = "TABLESTORE_TUNNEL_ENDPOINT_TEST_HELPER"
	const endpointEnv = "TABLESTORE_TUNNEL_ENDPOINT_TEST_ENDPOINT"
	if os.Getenv(helperEnv) == "1" {
		client := newOtsEndpointClient(t, "cn-hangzhou", os.Getenv(endpointEnv), "")
		if _, err := client.WithTableStoreTunnelClient("instance", func(tunnelClient otsTunnel.TunnelClient) (interface{}, error) {
			return tunnelClient.ListTunnel(&otsTunnel.ListTunnelRequest{TableName: "table"})
		}); err != nil {
			t.Fatalf("list tunnels through proxy: %v", err)
		}
		return
	}

	cases := []struct {
		name           string
		endpoint       string
		wantHost       string
		wantPath       string
		wantRequestURI string
	}{
		{
			name:           "custom DNS proxy host is used unchanged",
			endpoint:       "http://tablestore.invalid",
			wantHost:       "tablestore.invalid",
			wantPath:       "/tunnel/list",
			wantRequestURI: "http://tablestore.invalid/tunnel/list",
		},
		{
			name:           "official regional shared host gets instance prefix",
			endpoint:       "http://cn-hangzhou.ots.aliyuncs.com",
			wantHost:       "instance.cn-hangzhou.ots.aliyuncs.com",
			wantPath:       "/tunnel/list",
			wantRequestURI: "http://instance.cn-hangzhou.ots.aliyuncs.com/tunnel/list",
		},
		{
			name:           "template endpoint is expanded for the instance",
			endpoint:       "http://{instance}.tunnel-proxy.example.com:8080",
			wantHost:       "instance.tunnel-proxy.example.com:8080",
			wantPath:       "/tunnel/list",
			wantRequestURI: "http://instance.tunnel-proxy.example.com:8080/tunnel/list",
		},
		{
			name:           "IPv4 literal is used unchanged",
			endpoint:       "http://192.0.2.1:8080/base",
			wantHost:       "192.0.2.1:8080",
			wantPath:       "/base/tunnel/list",
			wantRequestURI: "http://192.0.2.1:8080/base/tunnel/list",
		},
		{
			name:           "IPv6 literal is used unchanged",
			endpoint:       "http://[2001:db8::1]:8080/base",
			wantHost:       "[2001:db8::1]:8080",
			wantPath:       "/base/tunnel/list",
			wantRequestURI: "http://[2001:db8::1]:8080/base/tunnel/list",
		},
		{
			name:           "scoped IPv6 literal is used unchanged",
			endpoint:       "http://[fe80::1%25eth0]:8080/base",
			wantHost:       "[fe80::1]:8080",
			wantPath:       "/base/tunnel/list",
			wantRequestURI: "http://[fe80::1]:8080/base/tunnel/list",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			type proxyRequest struct {
				method     string
				host       string
				path       string
				requestURI string
			}
			requests := make(chan proxyRequest, 1)
			proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				select {
				case requests <- proxyRequest{method: r.Method, host: r.URL.Host, path: r.URL.Path, requestURI: r.RequestURI}:
				default:
				}
				w.WriteHeader(http.StatusNoContent)
			}))
			defer proxy.Close()

			t.Setenv(helperEnv, "1")
			t.Setenv(endpointEnv, c.endpoint)
			t.Setenv("HTTP_PROXY", proxy.URL)
			t.Setenv("http_proxy", "")
			t.Setenv("NO_PROXY", "")
			t.Setenv("no_proxy", "")
			t.Setenv("REQUEST_METHOD", "")
			clearOtsEndpointEnv(t)
			cmd := exec.Command(os.Args[0], "-test.run=^TestUnitTableStoreTunnelRequestUsesInstanceEndpoint$")
			cmd.Env = os.Environ()
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("tunnel proxy test subprocess failed: %v\n%s", err, output)
			}

			select {
			case request := <-requests:
				assert.Equal(t, http.MethodPost, request.method)
				assert.Equal(t, c.wantHost, request.host)
				assert.Equal(t, c.wantPath, request.path)
				assert.Equal(t, c.wantRequestURI, request.requestURI)
			case <-time.After(10 * time.Second):
				t.Fatal("proxy did not receive the tunnel request")
			}
		})
	}
}

// TestUnitOtsRoaRequestUsesOpenapiEndpoint captures the actual ROA request
// produced by a custom endpoints.ots_openapi. The instance openapi lifecycle
// (create/update/delete and the describe/wait calls) all go through
// invokeOtsRestApiWithRetry -> NewOtsRoaClient("tablestore"), so the captured
// request proves the wire host instead of only the client's EndpointHost.
func TestUnitOtsRoaRequestUsesOpenapiEndpoint(t *testing.T) {
	const helperEnv = "OTS_ROA_ENDPOINT_TEST_HELPER"
	const openapiHost = "tablestore-openapi.invalid:8080"
	if os.Getenv(helperEnv) == "1" {
		client := newOtsEndpointClient(t, "cn-hangzhou-idpt-5", "", "http://"+openapiHost)
		client.teaRoaSdkConfig.SetProtocol("HTTP")
		conn, err := client.NewOtsRoaClient("tablestore")
		if err != nil {
			t.Fatalf("initialize the ROA client: %v", err)
		}
		_, err = conn.DoRequest(
			tea.String("2020-12-09"),
			nil,
			tea.String(http.MethodPost),
			tea.String("AK"),
			tea.String("/v2/openapi/createinstance"),
			nil,
			nil,
			map[string]interface{}{
				"RegionId":     "cn-hangzhou-idpt-5",
				"InstanceName": "myinstance",
			},
			&util.RuntimeOptions{
				ConnectTimeout: tea.Int(5000),
				ReadTimeout:    tea.Int(5000),
			},
		)
		if err != nil {
			t.Fatalf("create instance through proxy: %v", err)
		}
		return
	}

	type proxyRequest struct {
		method string
		host   string
		path   string
	}
	requests := make(chan proxyRequest, 1)
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case requests <- proxyRequest{method: r.Method, host: r.URL.Host, path: r.URL.Path}:
		default:
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer proxy.Close()

	t.Setenv(helperEnv, "1")
	t.Setenv("HTTP_PROXY", proxy.URL)
	t.Setenv("http_proxy", "")
	t.Setenv("NO_PROXY", "")
	t.Setenv("no_proxy", "")
	t.Setenv("REQUEST_METHOD", "")
	clearOtsEndpointEnv(t)
	cmd := exec.Command(os.Args[0], "-test.run=^TestUnitOtsRoaRequestUsesOpenapiEndpoint$")
	cmd.Env = os.Environ()
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("roa proxy test subprocess failed: %v\n%s", err, output)
	}

	select {
	case request := <-requests:
		assert.Equal(t, http.MethodPost, request.method)
		assert.Equal(t, openapiHost, request.host)
		assert.Equal(t, "/v2/openapi/createinstance", request.path)
	case <-time.After(10 * time.Second):
		t.Fatal("proxy did not receive the ROA request")
	}
}

// TestUnitOtsOpenapiEndpointFallbackRejectsPath covers the env/endpoints
// fallback chains of WithOtsClient and NewOtsRoaClient: a value that still
// carries a path must be rejected with the ots_openapi host-only error
// instead of silently ending up in the request host header.
func TestUnitOtsOpenapiEndpointFallbackRejectsPath(t *testing.T) {
	t.Run("WithOtsClient rejects a configured ots endpoint with path", func(t *testing.T) {
		clearOtsEndpointEnv(t)
		client := newOtsEndpointClient(t, "cn-hangzhou-idpt-5", "https://shared-ots.invalid/base", "")
		_, err := client.WithOtsClient(func(c *ots.Client) (interface{}, error) {
			return nil, nil
		})
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "ots_openapi only accepts a host")
		}
	})

	t.Run("WithOtsClient rejects an env ots endpoint with path", func(t *testing.T) {
		clearOtsEndpointEnv(t)
		t.Setenv("OTS_ENDPOINT", "shared-ots.invalid/base")
		client := newOtsEndpointClient(t, "cn-hangzhou-idpt-5", "", "")
		_, err := client.WithOtsClient(func(c *ots.Client) (interface{}, error) {
			return nil, nil
		})
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "ots_openapi only accepts a host")
		}
	})

	t.Run("WithOtsClient still accepts a host-only fallback", func(t *testing.T) {
		clearOtsEndpointEnv(t)
		t.Setenv("OTS_ENDPOINT", "shared-ots.invalid")
		client := newOtsEndpointClient(t, "cn-hangzhou-idpt-5", "", "")
		var otsClient *ots.Client
		if _, err := client.WithOtsClient(func(c *ots.Client) (interface{}, error) {
			otsClient = c
			return nil, nil
		}); err != nil {
			t.Fatalf("initialize the OTS v1 client: %v", err)
		}
		if assert.NotNil(t, otsClient) {
			assert.Equal(t, "shared-ots.invalid", otsClient.Domain)
		}
	})

	t.Run("NewOtsRoaClient rejects an explicit endpoints map value with path", func(t *testing.T) {
		clearOtsEndpointEnv(t)
		client := newOtsEndpointClient(t, "cn-hangzhou", "", "")
		client.config.Endpoints.Store("tablestore", "https://tablestore.invalid/base")
		_, err := client.NewOtsRoaClient("tablestore")
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "ots_openapi only accepts a host")
		}
	})

	t.Run("local endpoint file path reaches the host-only validator", func(t *testing.T) {
		clearOtsEndpointEnv(t)
		endpointFile := filepath.Join(t.TempDir(), "endpoints.xml")
		content := `<?xml version="1.0" encoding="UTF-8"?>
<Endpoints>
  <Endpoint name="cn-hangzhou-idpt-5">
    <RegionIds><RegionId>cn-hangzhou-idpt-5</RegionId></RegionIds>
    <Products><Product><ProductName>OTS</ProductName><DomainName>shared-ots.invalid/base</DomainName></Product></Products>
  </Endpoint>
</Endpoints>`
		if err := os.WriteFile(endpointFile, []byte(content), 0600); err != nil {
			t.Fatalf("write the local endpoint file: %v", err)
		}
		t.Setenv("TF_ENDPOINT_PATH", endpointFile)
		cfg := &config.Config{
			RegionId:             "cn-hangzhou-idpt-5",
			Endpoints:            new(sync.Map),
			SkipRegionValidation: true,
			AccessKey:            "access-key",
			SecretKey:            "secret-key",
		}
		_, _, _, _, err := cfg.Prepare(nil)
		if !assert.NoError(t, err) {
			return
		}
		client := newOtsEndpointClient(t, "cn-hangzhou-idpt-5", "", "")
		client.config = cfg
		_, err = client.WithOtsClient(func(c *ots.Client) (interface{}, error) {
			return nil, nil
		})
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "ots_openapi only accepts a host")
		}
	})

	t.Run("NewOtsRoaClient rejects an env tablestore endpoint with path", func(t *testing.T) {
		clearOtsEndpointEnv(t)
		t.Setenv("TABLESTORE_ENDPOINT", "tablestore.invalid/base")
		client := newOtsEndpointClient(t, "cn-hangzhou", "", "")
		_, err := client.NewOtsRoaClient("tablestore")
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "ots_openapi only accepts a host")
		}
	})

	t.Run("NewOtsRoaClient still accepts a host-only env fallback", func(t *testing.T) {
		clearOtsEndpointEnv(t)
		t.Setenv("TABLESTORE_ENDPOINT", "tablestore-openapi.invalid")
		client := newOtsEndpointClient(t, "cn-hangzhou", "", "")
		conn, err := client.NewOtsRoaClient("tablestore")
		assert.NoError(t, err)
		if assert.NotNil(t, conn.EndpointHost) {
			assert.Equal(t, "tablestore-openapi.invalid", *conn.EndpointHost)
		}
	})
}

func TestUnitValidateOtsOpenapiEndpoint(t *testing.T) {
	cases := []struct {
		name     string
		endpoint string
		wantErr  bool
	}{
		{name: "host only", endpoint: "tablestore-intranet.cn-hangzhou.example.com"},
		{name: "host with port", endpoint: "tablestore-intranet.cn-hangzhou.example.com:8080"},
		{name: "scheme is ignored", endpoint: "https://tablestore-intranet.cn-hangzhou.example.com"},
		{name: "trailing slash is trimmed", endpoint: "https://tablestore-intranet.cn-hangzhou.example.com/"},
		{name: "IPv4 endpoint", endpoint: "10.10.10.10"},
		{name: "IPv6 endpoint", endpoint: "[2001:db8::1]:8080"},
		{name: "empty endpoint", endpoint: ""},
		{name: "path is rejected", endpoint: "tablestore-intranet.cn-hangzhou.example.com/base", wantErr: true},
		{name: "path with scheme is rejected", endpoint: "https://tablestore-intranet.cn-hangzhou.example.com/base", wantErr: true},
		{name: "path with port and trailing slash is rejected", endpoint: "tablestore-intranet.cn-hangzhou.example.com:8080/base/", wantErr: true},
		{name: "query is rejected", endpoint: "https://tablestore-intranet.cn-hangzhou.example.com?x=1", wantErr: true},
		{name: "empty query is rejected", endpoint: "https://tablestore-intranet.cn-hangzhou.example.com?", wantErr: true},
		{name: "fragment is rejected", endpoint: "tablestore-intranet.cn-hangzhou.example.com#fragment", wantErr: true},
		{name: "empty fragment is rejected", endpoint: "https://tablestore-intranet.cn-hangzhou.example.com#", wantErr: true},
		{name: "userinfo is rejected", endpoint: "https://user:secret@tablestore-intranet.cn-hangzhou.example.com", wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := ValidateOtsOpenapiEndpoint(c.endpoint)
			if c.wantErr {
				assert.Error(t, err, "endpoint %q must be rejected", c.endpoint)
			} else {
				assert.NoError(t, err, "endpoint %q must be accepted", c.endpoint)
			}
		})
	}
}
