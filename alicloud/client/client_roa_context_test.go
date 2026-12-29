package client

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/location"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/stretchr/testify/require"
)

// roaContextTestClient starts a local Cms endpoint and returns a client that
// sends its ROA requests there. The read and connect timeouts are the provider
// defaults unless a test overrides them.
func roaContextTestClient(t *testing.T, handler http.Handler, readTimeout, connectTimeout int) *AliyunClient {
	t.Helper()
	client, _ := roaContextTestClientWithConfig(t, handler, readTimeout, connectTimeout, "")
	return client
}

func roaContextTestClientWithConfig(t *testing.T, handler http.Handler, readTimeout, connectTimeout int, traceId string) (*AliyunClient, *config.Config) {
	t.Helper()
	return roaContextTestClientWithSecurityToken(t, handler, readTimeout, connectTimeout, traceId, "")
}

func roaContextTestClientWithSecurityToken(t *testing.T, handler http.Handler, readTimeout, connectTimeout int, traceId, securityToken string) (*AliyunClient, *config.Config) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	credentialType := "access_key"
	if securityToken != "" {
		credentialType = "sts"
	}
	credentialConfig := new(credentials.Config).
		SetType(credentialType).SetAccessKeyId("test-key").SetAccessKeySecret("test-secret")
	if securityToken != "" {
		credentialConfig.SetSecurityToken(securityToken)
	}
	credential, err := credentials.NewCredential(credentialConfig)
	require.NoError(t, err)

	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	config := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", SecurityToken: securityToken, Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
		ClientReadTimeout: readTimeout, ClientConnectTimeout: connectTimeout,
		TerraformTraceId: traceId,
	}
	client, err := NewClient(config)
	require.NoError(t, err)
	endpoints.Store("cms", endpoint)
	return client, config
}

// TestUnitRoaWithContextSendsSignedRequest proves the context-aware executor
// still builds a signed ROA request with the version, body and query of the
// call, and that a success response is returned in the same shape as tea-roa.
func TestUnitRoaWithContextSendsSignedRequest(t *testing.T) {
	var authorization, signatureMethod, version, method, path string
	var body map[string]interface{}
	var query map[string][]string
	client := roaContextTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		authorization = req.Header.Get("Authorization")
		signatureMethod = req.Header.Get("x-acs-signature-method")
		version = req.Header.Get("x-acs-version")
		method = req.Method
		path = req.URL.Path
		query = req.URL.Query()
		_ = json.NewDecoder(req.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"subscriptionId":"sub-1","requestId":"req-1"}`))
	}), 0, 0)

	got, err := client.RoaWithContext(context.Background(), "POST", "Cms", "2024-03-30", "/subscriptions",
		map[string]*string{"workspace": tea.String("ws-1")}, nil, map[string]interface{}{"subscriptionName": "name"})
	require.NoError(t, err)

	require.Equal(t, "POST", method)
	require.Equal(t, "/subscriptions", path)
	require.Equal(t, "2024-03-30", version)
	require.Equal(t, "HMAC-SHA1", signatureMethod)
	require.True(t, strings.HasPrefix(authorization, "acs "), "authorization header = %q", authorization)
	require.Contains(t, authorization, ":")
	require.Equal(t, []string{"ws-1"}, query["workspace"])
	require.Equal(t, "name", body["subscriptionName"])

	require.Equal(t, "sub-1", got["subscriptionId"])
}

// TestUnitRoaWithContextSignsV4WhenConfigured proves the context-aware ROA
// executor honors sign_version: with the provider-level default set to v4 the
// wire request carries the ACS4-HMAC-SHA256 signature over the real body
// digest, and the V1-only signature method header does not appear.
func TestUnitRoaWithContextSignsV4WhenConfigured(t *testing.T) {
	var authorization, date, contentSha256, signatureMethod, securityToken, version, method, path string
	var rawBody []byte
	var query map[string][]string
	client, config := roaContextTestClientWithSecurityToken(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		authorization = req.Header.Get("Authorization")
		date = req.Header.Get("x-acs-date")
		contentSha256 = req.Header.Get("x-acs-content-sha256")
		signatureMethod = req.Header.Get("x-acs-signature-method")
		securityToken = req.Header.Get("x-acs-security-token")
		version = req.Header.Get("x-acs-version")
		method = req.Method
		path = req.URL.Path
		query = req.URL.Query()
		rawBody, _ = io.ReadAll(req.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"subscriptionId":"sub-1"}`))
	}), 0, 0, "", "test-token")
	config.SignVersion.Store("default", "v4")

	got, err := client.RoaWithContext(context.Background(), "POST", "Cms", "2024-03-30", "/subscriptions",
		map[string]*string{"workspace": tea.String("ws-1")}, nil, map[string]interface{}{"subscriptionName": "name"})
	require.NoError(t, err)

	require.Equal(t, "POST", method)
	require.Equal(t, "/subscriptions", path)
	require.Equal(t, "2024-03-30", version)
	require.True(t, strings.HasPrefix(authorization, "ACS4-HMAC-SHA256"), "authorization header = %q", authorization)
	require.NotEmpty(t, date)
	require.Equal(t, fmt.Sprintf("%x", sha256.Sum256(rawBody)), contentSha256)
	require.Empty(t, signatureMethod, "the v4 path must not send the v1 signature method header")
	require.Equal(t, "test-token", securityToken)
	require.Equal(t, []string{"ws-1"}, query["workspace"])
	require.Contains(t, string(rawBody), `"subscriptionName":"name"`)

	require.Equal(t, "sub-1", got["subscriptionId"])
}

func TestUnitRoaWithContextPreservesConfiguredUserAgent(t *testing.T) {
	for _, tc := range []struct {
		name    string
		traceId string
	}{
		{name: "empty trace", traceId: ""},
		{name: "nonempty trace", traceId: "trace-123"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var userAgent string
			client, config := roaContextTestClientWithConfig(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				userAgent = req.Header.Get("User-Agent")
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"subscriptionId":"sub-1"}`))
			}), 0, 0, tc.traceId)

			_, err := client.RoaWithContext(context.Background(), "GET", "Cms", "2024-03-30", "/subscriptions/sub-1", nil, nil, nil)
			require.NoError(t, err)
			require.True(t, strings.HasSuffix(userAgent, config.UserAgent()),
				"User-Agent = %q, configured suffix = %q", userAgent, config.UserAgent())
		})
	}
}

// TestUnitRoaWithContextAbortsOnCancel proves an operation cancellation aborts
// the in-flight request instead of waiting for the server or the deadline.
func TestUnitRoaWithContextAbortsOnCancel(t *testing.T) {
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	client := roaContextTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		started <- struct{}{}
		select {
		case <-req.Context().Done():
		case <-release:
		case <-time.After(5 * time.Second):
		}
	}), 0, 0)
	defer close(release)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := client.RoaWithContext(ctx, "POST", "Cms", "2024-03-30", "/subscriptions", nil, nil, map[string]interface{}{"subscriptionName": "name"})
		done <- err
	}()

	<-started
	start := time.Now()
	cancel()
	select {
	case err := <-done:
		require.Error(t, err)
		require.Less(t, time.Since(start), 3*time.Second, "the cancelled request must not wait for the server")
	case <-time.After(10 * time.Second):
		t.Fatal("RoaWithContext did not return after the operation was cancelled")
	}
}

// TestUnitRoaWithContextAbortsOnDeadline proves the operation deadline aborts
// the in-flight request even though the configured read timeout is longer.
func TestUnitRoaWithContextAbortsOnDeadline(t *testing.T) {
	client := roaContextTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		select {
		case <-req.Context().Done():
		case <-time.After(5 * time.Second):
		}
	}), 60000, 60000)

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := client.RoaWithContext(ctx, "POST", "Cms", "2024-03-30", "/subscriptions", nil, nil, map[string]interface{}{"subscriptionName": "name"})
	require.Error(t, err)
	require.Less(t, time.Since(start), 3*time.Second, "the deadline must bound the HTTP request")
}

// TestUnitRoaWithContextKeepsConfiguredReadTimeout proves the executor does not
// lengthen the configured read timeout when the operation deadline is longer.
func TestUnitRoaWithContextKeepsConfiguredReadTimeout(t *testing.T) {
	client := roaContextTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		select {
		case <-req.Context().Done():
		case <-time.After(5 * time.Second):
		}
	}), 200, 200)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	start := time.Now()
	_, err := client.RoaWithContext(ctx, "GET", "Cms", "2024-03-30", "/subscriptions/sub-1", nil, nil, nil)
	require.Error(t, err)
	require.Less(t, time.Since(start), 3*time.Second, "the configured read timeout must still apply")
}

// TestUnitRoaWithContextMapsServiceErrors proves a 4xx answer still becomes the
// SDK error the caller classifies as a definitive rejection, and 204 returns an
// empty result.
func TestUnitRoaWithContextMapsServiceErrors(t *testing.T) {
	var status int32 = http.StatusBadRequest
	client := roaContextTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if atomic.LoadInt32(&status) == http.StatusNoContent {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(int(atomic.LoadInt32(&status)))
		_, _ = w.Write([]byte(`{"Code":"InvalidParameterValue","Message":"bad workspace","RequestId":"req-1"}`))
	}), 0, 0)

	_, err := client.RoaWithContext(context.Background(), "POST", "Cms", "2024-03-30", "/subscriptions", nil, nil, map[string]interface{}{"subscriptionName": "name"})
	require.Error(t, err)
	sdkErr, ok := err.(*tea.SDKError)
	require.True(t, ok, "error type = %T", err)
	require.Equal(t, "InvalidParameterValue", tea.StringValue(sdkErr.Code))
	require.Equal(t, http.StatusBadRequest, tea.IntValue(sdkErr.StatusCode))

	atomic.StoreInt32(&status, http.StatusNoContent)
	got, err := client.RoaWithContext(context.Background(), "DELETE", "Cms", "2024-03-30", "/subscriptions/sub-1", nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, got)
}

func TestUnitRoaWithContextMapsErrorPayloadKeys(t *testing.T) {
	for _, tc := range []struct {
		name      string
		payload   string
		wantCode  string
		wantText  string
		requestID string
	}{
		{name: "uppercase", payload: `{"Code":"InvalidParameterValue","Message":"bad workspace","RequestId":"req-1"}`, wantCode: "InvalidParameterValue", wantText: "bad workspace", requestID: "req-1"},
		{name: "lowercase", payload: `{"code":"DatabaseError.RecordNotFound","message":"record missing","requestId":"req-2"}`, wantCode: "DatabaseError.RecordNotFound", wantText: "record missing", requestID: "req-2"},
		{name: "null uppercase falls back", payload: `{"Code":null,"code":"NotFound.RouteNotFound","Message":null,"message":"route missing","RequestId":null,"requestId":"req-3"}`, wantCode: "NotFound.RouteNotFound", wantText: "route missing", requestID: "req-3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := roaContextTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(tc.payload))
			}), 0, 0)

			_, err := client.RoaWithContext(context.Background(), "GET", "Cms", "2024-03-30", "/subscriptions/sub-1", nil, nil, nil)
			var sdkErr *tea.SDKError
			require.True(t, errors.As(err, &sdkErr), "error = %v", err)
			require.Equal(t, tc.wantCode, tea.StringValue(sdkErr.Code))
			require.Equal(t, http.StatusBadRequest, tea.IntValue(sdkErr.StatusCode))
			require.Contains(t, tea.StringValue(sdkErr.Message), tc.wantText)
			require.Contains(t, tea.StringValue(sdkErr.Message), tc.requestID)
		})
	}
}

// TestUnitRoaWithContextReportsDecodeFailure proves a success status with a
// truncated body returns a plain error, which the resource classifies as an
// unknown write outcome, instead of a successful empty result.
func TestUnitRoaWithContextReportsDecodeFailure(t *testing.T) {
	client := roaContextTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"subscriptionId":`))
	}), 0, 0)

	_, err := client.RoaWithContext(context.Background(), "POST", "Cms", "2024-03-30", "/subscriptions", nil, nil, map[string]interface{}{"subscriptionName": "name"})
	require.Error(t, err)
	var sdkErr *tea.SDKError
	require.False(t, errors.As(err, &sdkErr), "a decode failure must not look like a service rejection: %v", err)
	var decodeErr *RoaResponseDecodeError
	require.True(t, errors.As(err, &decodeErr), "error type = %T", err)
	require.Equal(t, http.StatusOK, decodeErr.StatusCode)
}

// TestUnitRoaWithContextPreservesStatusOnDecodeFailure proves a non-JSON 4xx
// rejection keeps its HTTP status on the decode error so a caller can tell an
// explicit rejection from an ambiguous accepted write.
func TestUnitRoaWithContextPreservesStatusOnDecodeFailure(t *testing.T) {
	client := roaContextTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte("<html>Forbidden</html>"))
	}), 0, 0)

	_, err := client.RoaWithContext(context.Background(), "POST", "Cms", "2024-03-30", "/maintainWindows", nil, nil, map[string]interface{}{"maintainWindowName": "name"})
	require.Error(t, err)
	var decodeErr *RoaResponseDecodeError
	require.True(t, errors.As(err, &decodeErr), "error type = %T", err)
	require.Equal(t, http.StatusForbidden, decodeErr.StatusCode)
	require.Contains(t, decodeErr.Error(), "status 403")
}

// TestUnitRoaWithContextClassifiesErrorEnvelope proves a 2xx body carrying a
// non-success envelope is a service error, exactly like the sibling ROA path.
func TestUnitRoaWithContextClassifiesErrorEnvelope(t *testing.T) {
	client := roaContextTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Code":"InvalidParameterValue","Message":"rejected","RequestId":"req-envelope"}`))
	}), 0, 0)

	_, err := client.RoaWithContext(context.Background(), "POST", "Cms", "2024-03-30", "/subscriptions", nil, nil, map[string]interface{}{"subscriptionName": "name"})
	require.Error(t, err)
	var sdkErr *tea.SDKError
	require.True(t, errors.As(err, &sdkErr), "a non-success envelope must be a service error: %v", err)
	require.Equal(t, "InvalidParameterValue", tea.StringValue(sdkErr.Code))
}

func TestUnitRoaWithContextClassifiesErrorEnvelopeStatusCodeTypes(t *testing.T) {
	for _, tc := range []struct {
		name       string
		payload    string
		wantStatus int
	}{
		{name: "number", payload: `{"Code":"InvalidParameterValue","Message":"rejected","StatusCode":400}`, wantStatus: http.StatusBadRequest},
		{name: "null", payload: `{"Code":"InvalidParameterValue","Message":"rejected","StatusCode":null}`, wantStatus: http.StatusOK},
		{name: "string", payload: `{"Code":"InvalidParameterValue","Message":"rejected","StatusCode":"400"}`, wantStatus: http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := roaContextTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tc.payload))
			}), 0, 0)

			_, err := client.RoaWithContext(context.Background(), "POST", "Cms", "2024-03-30", "/subscriptions", nil, nil, nil)
			var sdkErr *tea.SDKError
			require.True(t, errors.As(err, &sdkErr), "error = %v", err)
			require.Equal(t, "InvalidParameterValue", tea.StringValue(sdkErr.Code))
			require.Equal(t, tc.wantStatus, tea.IntValue(sdkErr.StatusCode))
		})
	}
}

func TestUnitRoaWithContextDoesNotLogCredentials(t *testing.T) {
	if os.Getenv("ROA_CONTEXT_DEBUG_HELPER") == "1" {
		client, _ := roaContextTestClientWithSecurityToken(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}), 0, 0, "", "test-security-token")
		var accessKeyId, securityToken, authorization, proxyAuthorization string
		proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			accessKeyId = req.Header.Get("x-acs-accesskey-id")
			securityToken = req.Header.Get("x-acs-security-token")
			authorization = req.Header.Get("authorization")
			proxyAuthorization = req.Header.Get("Proxy-Authorization")
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"subscriptionId":"sub-1"}`))
		}))
		t.Cleanup(proxy.Close)
		t.Setenv("NO_PROXY", "")
		t.Setenv("no_proxy", "")
		t.Setenv("HTTP_PROXY", "http://proxy-user:proxy-pass@"+strings.TrimPrefix(proxy.URL, "http://"))
		_, err := client.RoaWithContext(context.Background(), "GET", "Cms", "2024-03-30", "/subscriptions/sub-1", nil, nil, nil)
		require.NoError(t, err)
		require.Equal(t, "test-key", accessKeyId)
		require.Equal(t, "test-security-token", securityToken)
		require.NotEmpty(t, authorization)
		require.Equal(t, "Basic "+base64.StdEncoding.EncodeToString([]byte("proxy-user:proxy-pass")), proxyAuthorization)

		t.Run("https connect", func(t *testing.T) {
			var sourceAccessKeyId, sourceSecurityToken, sourceAuthorization, sourceProxyAuthorization string
			target := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				sourceAccessKeyId = req.Header.Get("x-acs-accesskey-id")
				sourceSecurityToken = req.Header.Get("x-acs-security-token")
				sourceAuthorization = req.Header.Get("authorization")
				sourceProxyAuthorization = req.Header.Get("Proxy-Authorization")
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"subscriptionId":"sub-1"}`))
			}))
			t.Cleanup(target.Close)
			certificatePath := filepath.Join(t.TempDir(), "ca.pem")
			certificatePEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: target.Certificate().Raw})
			require.NoError(t, os.WriteFile(certificatePath, certificatePEM, 0600))
			t.Setenv("SSL_CERT_FILE", certificatePath)

			credential, err := credentials.NewCredential(new(credentials.Config).
				SetType("sts").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret").SetSecurityToken("test-security-token"))
			require.NoError(t, err)
			config := &config.Config{
				AccessKey: "test-key", SecretKey: "test-secret", SecurityToken: "test-security-token", Credential: credential,
				RegionId: "cn-hangzhou", AccountType: "test", Protocol: "HTTPS",
				Endpoints: new(sync.Map), SignVersion: new(sync.Map), SkipRegionValidation: true,
			}
			client, err := NewClient(config)
			require.NoError(t, err)
			config.Endpoints.Store("cms", strings.TrimPrefix(target.URL, "https://"))

			var connectProxyAuthorization string
			var targetConnection, clientConnection net.Conn
			proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if req.Method != http.MethodConnect {
					w.WriteHeader(http.StatusMethodNotAllowed)
					return
				}
				connectProxyAuthorization = req.Header.Get("Proxy-Authorization")
				if connectProxyAuthorization == "" {
					w.WriteHeader(http.StatusProxyAuthRequired)
					return
				}
				targetConnection, err = net.Dial("tcp", req.Host)
				if err != nil {
					w.WriteHeader(http.StatusBadGateway)
					return
				}
				hijacker, ok := w.(http.Hijacker)
				if !ok {
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				clientConnection, _, err = hijacker.Hijack()
				if err != nil {
					return
				}
				_, _ = clientConnection.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))
				go func() {
					_, _ = io.Copy(targetConnection, clientConnection)
				}()
				_, _ = io.Copy(clientConnection, targetConnection)
			}))
			t.Cleanup(func() {
				if clientConnection != nil {
					_ = clientConnection.Close()
				}
				if targetConnection != nil {
					_ = targetConnection.Close()
				}
				proxy.Close()
			})
			t.Setenv("NO_PROXY", "")
			t.Setenv("no_proxy", "")
			t.Setenv("HTTP_PROXY", "")
			t.Setenv("HTTPS_PROXY", "http://proxy-user:proxy-pass@"+strings.TrimPrefix(proxy.URL, "http://"))

			_, err = client.RoaWithContext(context.Background(), "GET", "Cms", "2024-03-30", "/subscriptions/sub-1", nil, nil, nil)
			require.NoError(t, err)
			require.Equal(t, "test-key", sourceAccessKeyId)
			require.Equal(t, "test-security-token", sourceSecurityToken)
			require.NotEmpty(t, sourceAuthorization)
			require.Empty(t, sourceProxyAuthorization)
			require.Equal(t, "Basic "+base64.StdEncoding.EncodeToString([]byte("proxy-user:proxy-pass")), connectProxyAuthorization)
		})
		return
	}

	command := exec.Command(os.Args[0], "-test.run=^TestUnitRoaWithContextDoesNotLogCredentials$")
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "DEBUG=") && !strings.HasPrefix(entry, "ROA_CONTEXT_DEBUG_HELPER=") {
			command.Env = append(command.Env, entry)
		}
	}
	command.Env = append(command.Env, "DEBUG=dara", "ROA_CONTEXT_DEBUG_HELPER=1")
	output, err := command.CombinedOutput()
	require.NoError(t, err, string(output))
	for _, forbidden := range []string{"test-key", "test-security-token", "proxy-user", "proxy-pass", "authorization", "Proxy-Authorization", "Basic ", "x-acs-accesskey-id", "x-acs-security-token"} {
		require.NotContains(t, string(output), forbidden)
	}
}

func TestUnitRoaWithContextRejectsRedirect(t *testing.T) {
	var redirectedRequests int32
	client := roaContextTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/subscriptions/sub-1" {
			atomic.AddInt32(&redirectedRequests, 1)
			_, _ = w.Write([]byte(`{"subscriptionId":"sub-1"}`))
			return
		}
		w.Header().Set("Location", "/subscriptions/sub-1")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusFound)
		_, _ = w.Write([]byte(`{"Code":"Found","Message":"redirect"}`))
	}), 0, 0)

	_, err := client.RoaWithContext(context.Background(), "GET", "Cms", "2024-03-30", "/subscriptions", nil, nil, nil)
	var sdkErr *tea.SDKError
	require.True(t, errors.As(err, &sdkErr), "error = %v", err)
	require.Equal(t, http.StatusFound, tea.IntValue(sdkErr.StatusCode))
	require.Zero(t, atomic.LoadInt32(&redirectedRequests))
}

// TestUnitRoaWithContextAcceptsNonObjectBodies proves a normal success body is
// returned and that a non-object body (array, scalar) is an empty result
// instead of a panic.
func TestUnitRoaWithContextAcceptsNonObjectBodies(t *testing.T) {
	status := int32(http.StatusOK)
	client := roaContextTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(int(atomic.LoadInt32(&status)))
		if atomic.LoadInt32(&status) == http.StatusOK {
			_, _ = w.Write([]byte(`[]`))
			return
		}
		_, _ = w.Write([]byte(`{"subscriptionId":"sub-1"}`))
	}), 0, 0)

	got, err := client.RoaWithContext(context.Background(), "GET", "Cms", "2024-03-30", "/subscriptions/sub-1", nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.Empty(t, got)

	atomic.StoreInt32(&status, http.StatusCreated)
	got, err = client.RoaWithContext(context.Background(), "GET", "Cms", "2024-03-30", "/subscriptions/sub-1", nil, nil, nil)
	require.NoError(t, err)
	require.Equal(t, "sub-1", got["subscriptionId"])
}

// TestUnitRoaWithContextRejectsScalarErrorBody proves a 4xx/5xx carrying a
// non-object body is a plain service rejection, not a panic.
func TestUnitRoaWithContextRejectsScalarErrorBody(t *testing.T) {
	client := roaContextTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`123`))
	}), 0, 0)

	_, err := client.RoaWithContext(context.Background(), "POST", "Cms", "2024-03-30", "/subscriptions", nil, nil, map[string]interface{}{"subscriptionName": "name"})
	require.Error(t, err)
	var sdkErr *tea.SDKError
	require.True(t, errors.As(err, &sdkErr), "a scalar error body must be a plain rejection: %v", err)
	require.Equal(t, http.StatusInternalServerError, tea.IntValue(sdkErr.StatusCode))
}

// TestUnitRoaWithContextWrapsCredentialFailureAsPreflightError proves a failure
// to obtain credentials is surfaced as a preflight failure so callers can
// distinguish it from an ambiguous request outcome.
func TestUnitRoaWithContextWrapsCredentialFailureAsPreflightError(t *testing.T) {
	client, cfg := roaContextTestClientWithConfig(t, http.NotFoundHandler(), 1000, 1000, "")
	cfg.Credential = &mockCredential{err: errors.New("credential unavailable")}
	_, err := client.RoaWithContext(context.Background(), "POST", "Cms", "2024-03-30", "/subscriptions", nil, nil, map[string]interface{}{"name": "demo"})
	if err == nil {
		t.Fatal("expected an error when credentials cannot be resolved")
	}
	var preflightErr *RoaPreflightError
	if !errors.As(err, &preflightErr) {
		t.Fatalf("expected *RoaPreflightError, got %T: %v", err, err)
	}
}

// TestUnitRoaWithContextWrapsEndpointFailureAsPreflightError proves a
// non-context endpoint resolution failure before the target request is built
// carries the preflight error type.
func TestUnitRoaWithContextWrapsEndpointFailureAsPreflightError(t *testing.T) {
	originalDescribe := describeLocationEndpoints
	t.Cleanup(func() { describeLocationEndpoints = originalDescribe })
	describeLocationEndpoints = func(_ context.Context, _ *location.Client, _ *location.DescribeEndpointsRequest, _, _ time.Duration, _ *http.Transport, _ *url.URL) (*location.DescribeEndpointsResponse, error) {
		return nil, errors.New("location probe rejected")
	}
	client, cfg := roaContextTestClientWithConfig(t, http.NotFoundHandler(), 1000, 1000, "")
	cfg.Endpoints.Delete("datahub")
	cfg.LocationEndpoint = "location.test"
	_, err := client.RoaWithContext(context.Background(), "POST", "DataHub", "2020-09-15", "/projects", nil, nil, map[string]interface{}{"name": "demo"})
	if err == nil {
		t.Fatal("expected an error when the endpoint cannot be resolved")
	}
	var preflightErr *RoaPreflightError
	if !errors.As(err, &preflightErr) {
		t.Fatalf("expected *RoaPreflightError, got %T: %v", err, err)
	}
}

// TestUnitRoaWithContextWrapsEndpointCancellationAsPreflightError proves a
// cancelled endpoint resolution is a preflight failure that keeps the context
// cause visible while staying distinct from an in-flight abort.
func TestUnitRoaWithContextWrapsEndpointCancellationAsPreflightError(t *testing.T) {
	originalDescribe := describeLocationEndpoints
	t.Cleanup(func() { describeLocationEndpoints = originalDescribe })
	started := make(chan struct{}, 1)
	describeLocationEndpoints = func(ctx context.Context, _ *location.Client, _ *location.DescribeEndpointsRequest, _, _ time.Duration, _ *http.Transport, _ *url.URL) (*location.DescribeEndpointsResponse, error) {
		started <- struct{}{}
		<-ctx.Done()
		return nil, ctx.Err()
	}
	client, cfg := roaContextTestClientWithConfig(t, http.NotFoundHandler(), 1000, 1000, "")
	cfg.Endpoints.Delete("datahub")
	cfg.LocationEndpoint = "location.test"
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := client.RoaWithContext(ctx, "POST", "DataHub", "2020-09-15", "/projects", nil, nil, map[string]interface{}{"name": "demo"})
		done <- err
	}()
	<-started
	cancel()
	err := <-done
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled in the chain, got: %v", err)
	}
	var preflightErr *RoaPreflightError
	if !errors.As(err, &preflightErr) {
		t.Fatalf("expected *RoaPreflightError, got %T: %v", err, err)
	}
	var configErr *RoaRequestConfigError
	if errors.As(err, &configErr) {
		t.Fatalf("a pre-request endpoint cancellation must not be wrapped as a request-config error: %v", err)
	}
}
