package config

import (
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	sdkauthcredentials "github.com/aliyun/alibaba-cloud-sdk-go/sdk/auth/credentials"
	"github.com/stretchr/testify/assert"
)

// assumeRoleStsRequest is what a fake STS AssumeRole endpoint received for one hit.
type assumeRoleStsRequest struct {
	AccessKeyId     string
	SecurityToken   string
	RoleArn         string
	RoleSessionName string
	ExternalId      string
	DurationSeconds string
}

// assumeRoleStsRecorder records one assumeRoleStsRequest per STS hit.
type assumeRoleStsRecorder struct {
	mu   sync.Mutex
	hits []assumeRoleStsRequest
}

func (rec *assumeRoleStsRecorder) record(r *http.Request) (int, error) {
	if err := r.ParseForm(); err != nil {
		return 0, err
	}
	rec.mu.Lock()
	defer rec.mu.Unlock()
	rec.hits = append(rec.hits, assumeRoleStsRequest{
		AccessKeyId:     r.FormValue("AccessKeyId"),
		SecurityToken:   r.FormValue("SecurityToken"),
		RoleArn:         r.FormValue("RoleArn"),
		RoleSessionName: r.FormValue("RoleSessionName"),
		ExternalId:      r.FormValue("ExternalId"),
		DurationSeconds: r.FormValue("DurationSeconds"),
	})
	return len(rec.hits), nil
}

func (rec *assumeRoleStsRecorder) snapshot() []assumeRoleStsRequest {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	hits := make([]assumeRoleStsRequest, len(rec.hits))
	copy(hits, rec.hits)
	return hits
}

// newAssumeRoleStsServer starts a TLS server emulating the STS AssumeRole
// endpoint. Hit n issues session credentials whose values encode the hit
// number, so chained hops can be told apart.
func newAssumeRoleStsServer(t *testing.T, rec *assumeRoleStsRecorder) *httptest.Server {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n, err := rec.record(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		response := fmt.Sprintf(`{
			"Credentials": {
				"AccessKeyId": "STS.chainAK%d",
				"AccessKeySecret": "chainSK%d",
				"SecurityToken": "chainToken%d",
				"Expiration": %q
			}
		}`, n, n, n, time.Now().Add(time.Hour).UTC().Format("2006-01-02T15:04:05Z"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(response))
	}))
	t.Cleanup(server.Close)
	return server
}

// trustStsCertFile makes the credentials-go HTTP client trust the test TLS
// server. Unlike the OIDC path in this package, credentials-go's
// ram_role_arn provider builds its own http.Client with a fresh transport
// (no TLSClientConfig, so swapping http.DefaultTransport has no effect) and
// hardcodes the HTTPS scheme; the only hook is the process-wide root pool,
// which reads SSL_CERT_FILE on first use.
func trustStsCertFile(t *testing.T, server *httptest.Server) {
	t.Helper()
	certPem := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	certFile := filepath.Join(t.TempDir(), "sts-test-ca.pem")
	if err := os.WriteFile(certFile, certPem, 0o600); err != nil {
		t.Fatalf("writing STS test CA to %s failed: %v", certFile, err)
	}
	t.Setenv("SSL_CERT_FILE", certFile)
}

// TestUnitCommonSetAuthByAssumeRole_Chain 验证链式 assume_role：首跳用基础凭证
// AssumeRole 主角色，后续每一跳用上一跳的会话凭证 AssumeRole 下一个角色，
// 最终 AccessKey/SecretKey/SecurityToken 是最后一跳的会话值。
func TestUnitCommonSetAuthByAssumeRole_Chain(t *testing.T) {
	rec := &assumeRoleStsRecorder{}
	server := newAssumeRoleStsServer(t, rec)
	trustStsCertFile(t, server)

	config := &Config{
		AccessKey:                "rootAK",
		SecretKey:                "rootSK",
		RamRoleArn:               "acs:ram::123456789012:role/first-role",
		RamRoleSessionName:       "first",
		RamRoleSessionExpiration: 1800,
		AssumeRoleChain: []AssumeRole{
			{
				RoleArn:           "acs:ram::123456789012:role/second-role",
				SessionName:       "second",
				Policy:            `{"Version":"1"}`,
				ExternalId:        "ext-1",
				SessionExpiration: 1800,
			},
		},
		StsEndpoint: strings.TrimPrefix(server.URL, "https://"),
	}

	err := config.setAuthByAssumeRole()
	assert.NoError(t, err, "chained assume_role resolution should succeed")

	// The provider ends up with the last hop's session credentials.
	assert.Equal(t, "STS.chainAK2", config.AccessKey)
	assert.Equal(t, "chainSK2", config.SecretKey)
	assert.Equal(t, "chainToken2", config.SecurityToken)
	assert.NotNil(t, config.Credential)

	hits := rec.snapshot()
	if assert.Len(t, hits, 2, "one STS call per hop") {
		// First hop assumes the primary role with the base credentials.
		assert.Equal(t, "rootAK", hits[0].AccessKeyId)
		assert.Empty(t, hits[0].SecurityToken)
		assert.Equal(t, "acs:ram::123456789012:role/first-role", hits[0].RoleArn)
		assert.Equal(t, "first", hits[0].RoleSessionName)
		// Second hop assumes the chained role with the first hop's session.
		assert.Equal(t, "STS.chainAK1", hits[1].AccessKeyId)
		assert.Equal(t, "chainToken1", hits[1].SecurityToken)
		assert.Equal(t, "acs:ram::123456789012:role/second-role", hits[1].RoleArn)
		assert.Equal(t, "second", hits[1].RoleSessionName)
		assert.Equal(t, "ext-1", hits[1].ExternalId)
		assert.Equal(t, "1800", hits[1].DurationSeconds)
	}
}

// TestUnitCommonSetAuthByAssumeRole_ChainHopError 验证链上某跳 AssumeRole 失败时
// 报错带该跳的角色 ARN，可定位到具体失败环节。
func TestUnitCommonSetAuthByAssumeRole_ChainHopError(t *testing.T) {
	var hits int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&hits, 1) == 1 {
			response := fmt.Sprintf(`{
				"Credentials": {
					"AccessKeyId": "STS.chainAK1",
					"AccessKeySecret": "chainSK1",
					"SecurityToken": "chainToken1",
					"Expiration": %q
				}
			}`, time.Now().Add(time.Hour).UTC().Format("2006-01-02T15:04:05Z"))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(response))
			return
		}
		// Second hop gets a response without credentials.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	}))
	t.Cleanup(server.Close)
	trustStsCertFile(t, server)

	config := &Config{
		AccessKey:                "rootAK",
		SecretKey:                "rootSK",
		RamRoleArn:               "acs:ram::123456789012:role/first-role",
		RamRoleSessionName:       "first",
		RamRoleSessionExpiration: 1800,
		AssumeRoleChain: []AssumeRole{
			{
				RoleArn:           "acs:ram::123456789012:role/second-role",
				SessionName:       "second",
				SessionExpiration: 1800,
			},
		},
		StsEndpoint: strings.TrimPrefix(server.URL, "https://"),
	}

	err := config.setAuthByAssumeRole()
	if assert.Error(t, err, "a failing chained hop must surface an error") {
		assert.Contains(t, err.Error(), "acs:ram::123456789012:role/second-role")
		assert.Contains(t, err.Error(), "refresh assume_role chain credential")
	}
}

// TestUnitCommonSetAuthByAssumeRole_ChainWithoutPrimary 验证链式 assume_role
// 缺少主跳（无 role_arn 或无基础凭证）时报错，而不是静默丢弃链。
func TestUnitCommonSetAuthByAssumeRole_ChainWithoutPrimary(t *testing.T) {
	config := &Config{
		AccessKey: "rootAK",
		SecretKey: "rootSK",
		AssumeRoleChain: []AssumeRole{
			{RoleArn: "acs:ram::123456789012:role/second-role", SessionName: "second", SessionExpiration: 1800},
		},
	}
	err := config.setAuthByAssumeRole()
	if assert.Error(t, err, "a chain without a primary role must surface an error") {
		assert.Contains(t, err.Error(), "chained assume_role blocks require the first assume_role block to resolve a non-empty role_arn")
		assert.Contains(t, err.Error(), "1 chained hop(s) would be silently ignored")
	}
}

// TestUnitCommonSetAuthByAssumeRole_ChainTemporaryBase 验证链式 assume_role
// 建立在短期会话凭证（如 ecs_role_name/assume_role_with_oidc/显式 security_token
// 解析出的基础凭证）之上时报错：基础凭证过期后整条链无法重解析，必须在配置期
// 拒绝而不是在运行期失效。
func TestUnitCommonSetAuthByAssumeRole_ChainTemporaryBase(t *testing.T) {
	config := &Config{
		AccessKey:                "rootAK",
		SecretKey:                "rootSK",
		SecurityToken:            "rootSessionToken",
		RamRoleArn:               "acs:ram::123456789012:role/first-role",
		RamRoleSessionExpiration: 1800,
		AssumeRoleChain: []AssumeRole{
			{RoleArn: "acs:ram::123456789012:role/second-role", SessionName: "second", SessionExpiration: 1800},
		},
	}
	err := config.setAuthByAssumeRole()
	if assert.Error(t, err, "a chain on temporary base credentials must surface an error") {
		assert.Contains(t, err.Error(), "chained assume_role blocks require long-lived base credentials")
		assert.Contains(t, err.Error(), "security token")
		assert.NotContains(t, err.Error(), "rootSessionToken", "the error must not leak the base security token")
	}
}

// TestUnitCommonSetAuthByAssumeRole_ChainNegativeExpiration 验证链跳
// session_expiration 为负数时报错，而不是把负时长当成有效缓存期。
func TestUnitCommonSetAuthByAssumeRole_ChainNegativeExpiration(t *testing.T) {
	config := &Config{
		AccessKey:                "rootAK",
		SecretKey:                "rootSK",
		RamRoleArn:               "acs:ram::123456789012:role/first-role",
		RamRoleSessionExpiration: 1800,
		AssumeRoleChain: []AssumeRole{
			{RoleArn: "acs:ram::123456789012:role/second-role", SessionName: "second", SessionExpiration: -1},
		},
	}
	err := config.setAuthByAssumeRole()
	if assert.Error(t, err, "a negative chained session_expiration must surface an error") {
		assert.Contains(t, err.Error(), "negative session_expiration")
	}
}

// TestUnitCommonSetAuthByAssumeRole_ChainShortExpirationClamp 验证按请求时长
// 计算出的缓存期低于刷新余量时被钳制到 2*margin：随后的 GetCredential 命中
// 缓存而不是每次都重跑整链。credentials-go 在构造跳凭证时即拒绝低于 900 的
// DurationSeconds，真实请求无法表达低于 900 的有效期，因此钳制语义通过直接
// 调低 baseSessionExpiration 的白盒方式验证。
func TestUnitCommonSetAuthByAssumeRole_ChainShortExpirationClamp(t *testing.T) {
	rec := &assumeRoleStsRecorder{}
	server := newAssumeRoleStsServer(t, rec)
	trustStsCertFile(t, server)

	config := &Config{
		AccessKey:                "rootAK",
		SecretKey:                "rootSK",
		RamRoleArn:               "acs:ram::123456789012:role/first-role",
		RamRoleSessionName:       "first",
		RamRoleSessionExpiration: 1800,
		AssumeRoleChain: []AssumeRole{
			{RoleArn: "acs:ram::123456789012:role/second-role", SessionName: "second", SessionExpiration: 1800},
		},
		StsEndpoint: strings.TrimPrefix(server.URL, "https://"),
	}

	err := config.setAuthByAssumeRole()
	assert.NoError(t, err, "chained assume_role resolution should succeed")
	assert.Len(t, rec.snapshot(), 2, "initial resolution: one STS call per hop")

	chain, ok := config.Credential.(*assumeRoleChainCredential)
	if !assert.True(t, ok, "the provider credential for a chain must be the chain wrapper") {
		return
	}

	// Simulate a resolution whose requested validity (60s) is below the
	// 240s clamp and force the current cache entry to expire.
	chain.mu.Lock()
	chain.baseSessionExpiration = 60
	chain.expiresAt = time.Now().Add(-time.Minute)
	chain.mu.Unlock()

	refreshed, err := chain.GetCredential()
	if assert.NoError(t, err, "a cache entry below the clamp must still refresh") {
		assert.Equal(t, "STS.chainAK4", *refreshed.AccessKeyId)
	}
	assert.Len(t, rec.snapshot(), 4, "the expired cache re-runs the whole chain once")

	// expiresIn is clamped to 2*margin (240s), so the 2-minute margin leaves a
	// 120s cache window: an immediate re-read must hit the cache.
	again, err := chain.GetCredential()
	if assert.NoError(t, err, "an immediate re-read should hit the clamped cache") {
		assert.Equal(t, "STS.chainAK4", *again.AccessKeyId)
	}
	assert.Len(t, rec.snapshot(), 4, "the clamped cache must not re-run the chain")
}

// TestUnitCommonSetAuthByAssumeRole_ChainTimeouts 验证链式 assume_role 的有效
// HTTP 超时在构造期一次性解析并整链共享：未配置 ClientConnectTimeout/
// ClientReadTimeout 时主跳与链跳都使用 10 秒（按毫秒传入）默认值，显式配置时
// 沿用用户值不被默认覆盖。超时单位错误（10 被当作 10 秒传入按毫秒解释的
// SetConnectTimeout/SetTimeout）曾在此潜伏，本用例锁定毫秒语义。
func TestUnitCommonSetAuthByAssumeRole_ChainTimeouts(t *testing.T) {
	for _, tc := range []struct {
		name           string
		connectTimeout int
		readTimeout    int
		wantConnect    int
		wantRead       int
	}{
		{"defaults", 0, 0, assumeRoleChainDefaultConnectTimeoutMs, assumeRoleChainDefaultReadTimeoutMs},
		{"configured", 30000, 45000, 30000, 45000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := &assumeRoleStsRecorder{}
			server := newAssumeRoleStsServer(t, rec)
			trustStsCertFile(t, server)

			config := &Config{
				AccessKey:                "rootAK",
				SecretKey:                "rootSK",
				RamRoleArn:               "acs:ram::123456789012:role/first-role",
				RamRoleSessionName:       "first",
				RamRoleSessionExpiration: 1800,
				ClientConnectTimeout:     tc.connectTimeout,
				ClientReadTimeout:        tc.readTimeout,
				AssumeRoleChain: []AssumeRole{
					{RoleArn: "acs:ram::123456789012:role/second-role", SessionName: "second", SessionExpiration: 1800},
				},
				StsEndpoint: strings.TrimPrefix(server.URL, "https://"),
			}

			err := config.setAuthByAssumeRole()
			assert.NoError(t, err, "chained assume_role resolution should succeed")

			chain, ok := config.Credential.(*assumeRoleChainCredential)
			if !assert.True(t, ok, "the provider credential for a chain must be the chain wrapper") {
				return
			}
			// baseConfig carries the primary hop's timeouts; the hop loop in
			// GetCredential applies chain.connectTimeout/readTimeout to every
			// chained hop, so asserting both pins the shared ms semantics.
			assert.Equal(t, tc.wantConnect, *chain.baseConfig.ConnectTimeout, "primary hop connect timeout")
			assert.Equal(t, tc.wantRead, *chain.baseConfig.Timeout, "primary hop read timeout")
			assert.Equal(t, tc.wantConnect, chain.connectTimeout, "chained hop connect timeout")
			assert.Equal(t, tc.wantRead, chain.readTimeout, "chained hop read timeout")
		})
	}
}

// TestUnitCommonSetAuthByAssumeRole_ChainRefresh 验证最终会话临近过期时，
// 链式凭证从基础凭证重跑整条链（主跳+链跳共 2 次 STS 调用），而不是用
// 上一跳的过期快照只重发最后一跳。
func TestUnitCommonSetAuthByAssumeRole_ChainRefresh(t *testing.T) {
	rec := &assumeRoleStsRecorder{}
	server := newAssumeRoleStsServer(t, rec)
	trustStsCertFile(t, server)

	config := &Config{
		AccessKey:                "rootAK",
		SecretKey:                "rootSK",
		RamRoleArn:               "acs:ram::123456789012:role/first-role",
		RamRoleSessionName:       "first",
		RamRoleSessionExpiration: 1800,
		AssumeRoleChain: []AssumeRole{
			{
				RoleArn:           "acs:ram::123456789012:role/second-role",
				SessionName:       "second",
				SessionExpiration: 1800,
			},
		},
		StsEndpoint: strings.TrimPrefix(server.URL, "https://"),
	}

	err := config.setAuthByAssumeRole()
	assert.NoError(t, err, "chained assume_role resolution should succeed")
	assert.Len(t, rec.snapshot(), 2, "initial resolution: one STS call per hop")

	chain, ok := config.Credential.(*assumeRoleChainCredential)
	if !assert.True(t, ok, "the provider credential for a chain must be the chain wrapper") {
		return
	}

	// Force expiry: the next GetCredential must re-resolve the whole chain
	// starting from the base credentials, not just the last hop.
	chain.mu.Lock()
	chain.expiresAt = time.Now().Add(-time.Minute)
	chain.mu.Unlock()

	refreshed, err := chain.GetCredential()
	if assert.NoError(t, err, "chain refresh should re-resolve from the base credentials") {
		assert.Equal(t, "STS.chainAK4", *refreshed.AccessKeyId, "the refresh runs two fresh STS calls")
	}

	hits := rec.snapshot()
	if assert.Len(t, hits, 4, "refresh re-runs the whole chain") {
		// The refreshed primary hop starts again from the base credentials.
		assert.Equal(t, "rootAK", hits[2].AccessKeyId)
		assert.Equal(t, "acs:ram::123456789012:role/first-role", hits[2].RoleArn)
		// The refreshed chained hop uses the freshly assumed first session.
		assert.Equal(t, "STS.chainAK3", hits[3].AccessKeyId)
		assert.Equal(t, "chainToken3", hits[3].SecurityToken)
		assert.Equal(t, "acs:ram::123456789012:role/second-role", hits[3].RoleArn)
	}
}

// newFlakyAssumeRoleStsServer starts a TLS STS server that returns valid
// session credentials until the fail flag is set, then rejects every call.
func newFlakyAssumeRoleStsServer(t *testing.T, fail *int32) *httptest.Server {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.LoadInt32(fail) == 1 {
			w.WriteHeader(http.StatusForbidden)
			w.Write([]byte(`{"Code":"NoPermission","Message":"simulated failure"}`))
			return
		}
		response := fmt.Sprintf(`{
			"Credentials": {
				"AccessKeyId": "STS.flakyAK",
				"AccessKeySecret": "flakySK",
				"SecurityToken": "flakyToken",
				"Expiration": %q
			}
		}`, time.Now().Add(time.Hour).UTC().Format("2006-01-02T15:04:05Z"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(response))
	}))
	t.Cleanup(server.Close)
	return server
}

func newFlakyChainConfig(server *httptest.Server) *Config {
	return &Config{
		AccessKey:                "rootAK",
		SecretKey:                "rootSK",
		RamRoleArn:               "acs:ram::123456789012:role/first-role",
		RamRoleSessionName:       "first",
		RamRoleSessionExpiration: 1800,
		AssumeRoleChain: []AssumeRole{
			{RoleArn: "acs:ram::123456789012:role/second-role", SessionName: "second", SessionExpiration: 1800},
		},
		StsEndpoint: strings.TrimPrefix(server.URL, "https://"),
	}
}

// TestUnitCommonSetAuthByAssumeRole_ChainPrimaryHopError 验证第一跳构造或
// AssumeRole 失败时，错误携带第一跳 role_arn 且不泄露基础凭证。
func TestUnitCommonSetAuthByAssumeRole_ChainPrimaryHopError(t *testing.T) {
	var fail int32 = 1
	server := newFlakyAssumeRoleStsServer(t, &fail)
	trustStsCertFile(t, server)

	config := newFlakyChainConfig(server)
	err := config.setAuthByAssumeRole()
	if assert.Error(t, err, "a failing primary hop must surface an error") {
		assert.Contains(t, err.Error(), "acs:ram::123456789012:role/first-role")
		assert.Contains(t, err.Error(), "primary role")
		assert.NotContains(t, err.Error(), "rootAK", "the error must not leak the base access key")
		assert.NotContains(t, err.Error(), "rootSK", "the error must not leak the base secret key")
	}
}

// assertAssumeRoleSignatureRedacted guards against a redaction gap the secret
// assertions alone cannot catch: replacing known AK/SK/token values would
// already satisfy them, so every Signature= occurrence in the final error must
// carry the redaction marker, never the raw computed signature.
func assertAssumeRoleSignatureRedacted(t *testing.T, message string) {
	t.Helper()
	const redacted = "Signature=%3Credacted%3E"
	assert.NotContains(t, strings.ReplaceAll(message, redacted, ""), "Signature=",
		"every Signature query value in the error must be redacted, not the raw signature")
	if strings.Contains(message, "Signature=") {
		assert.Contains(t, message, redacted, "the Signature query value must be the redaction marker")
	}
}

// TestUnitCommonSetAuthByAssumeRole_ChainPrimaryHopNetworkErrorRedaction 验证
// 第一跳发生真实传输层失败（连接被拒绝，非 HTTP 错误响应）时，错误保留失败跳
// role_arn，但签名 URL query 中的 AccessKeyId、Signature 及基础凭证值被脱敏。
// credentials-go 把 AccessKeyId/Signature 放进请求 query，标准库 *url.Error
// 只剥离 URL password，因此该反例是 403 响应用例覆盖不到的泄密路径。
func TestUnitCommonSetAuthByAssumeRole_ChainPrimaryHopNetworkErrorRedaction(t *testing.T) {
	rec := &assumeRoleStsRecorder{}
	server := newAssumeRoleStsServer(t, rec)
	trustStsCertFile(t, server)
	endpoint := strings.TrimPrefix(server.URL, "https://")
	// Closing the listener makes the next dial fail with connection refused.
	server.Close()

	config := &Config{
		AccessKey:                "rootAK",
		SecretKey:                "rootSK",
		RamRoleArn:               "acs:ram::123456789012:role/first-role",
		RamRoleSessionName:       "first",
		RamRoleSessionExpiration: 1800,
		AssumeRoleChain: []AssumeRole{
			{RoleArn: "acs:ram::123456789012:role/second-role", SessionName: "second", SessionExpiration: 1800},
		},
		StsEndpoint: endpoint,
	}

	err := config.setAuthByAssumeRole()
	if assert.Error(t, err, "a transport-level primary hop failure must surface an error") {
		assert.Contains(t, err.Error(), "acs:ram::123456789012:role/first-role", "the failing hop role_arn must be kept")
		assert.Contains(t, err.Error(), "redacted", "the signed request URL query must be structurally redacted")
		assertAssumeRoleSignatureRedacted(t, err.Error())
		assert.NotContains(t, err.Error(), "rootAK", "the error must not leak the base access key")
		assert.NotContains(t, err.Error(), "rootSK", "the error must not leak the base secret key")
	}
}

// TestUnitCommonSetAuthByAssumeRole_ChainHopNetworkErrorRedaction 验证后续跳
// 真实传输层失败（服务端直接断开连接、无任何 HTTP 响应）时走同一脱敏包装：
// 错误保留该跳 role_arn，不泄露上一跳会话的 AccessKeyId/SecurityToken、
// SecretKey 或基础凭证。
func TestUnitCommonSetAuthByAssumeRole_ChainHopNetworkErrorRedaction(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.FormValue("RoleArn") == "acs:ram::123456789012:role/second-role" {
			// Drop the connection without any HTTP response so the client
			// receives a transport-level *url.Error with the signed URL.
			hijacker, ok := w.(http.Hijacker)
			if !ok {
				http.Error(w, "hijack unsupported", http.StatusInternalServerError)
				return
			}
			conn, _, err := hijacker.Hijack()
			if err == nil {
				_ = conn.Close()
			}
			return
		}
		response := fmt.Sprintf(`{
			"Credentials": {
				"AccessKeyId": "STS.chainAK1",
				"AccessKeySecret": "chainSK1",
				"SecurityToken": "chainToken1",
				"Expiration": %q
			}
		}`, time.Now().Add(time.Hour).UTC().Format("2006-01-02T15:04:05Z"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(response))
	}))
	t.Cleanup(server.Close)
	trustStsCertFile(t, server)

	config := &Config{
		AccessKey:                "rootAK",
		SecretKey:                "rootSK",
		RamRoleArn:               "acs:ram::123456789012:role/first-role",
		RamRoleSessionName:       "first",
		RamRoleSessionExpiration: 1800,
		AssumeRoleChain: []AssumeRole{
			{RoleArn: "acs:ram::123456789012:role/second-role", SessionName: "second", SessionExpiration: 1800},
		},
		StsEndpoint: strings.TrimPrefix(server.URL, "https://"),
	}

	err := config.setAuthByAssumeRole()
	if assert.Error(t, err, "a transport-level chained hop failure must surface an error") {
		assert.Contains(t, err.Error(), "acs:ram::123456789012:role/second-role", "the failing hop role_arn must be kept")
		assertAssumeRoleSignatureRedacted(t, err.Error())
		for _, secret := range []string{"STS.chainAK1", "chainSK1", "chainToken1", "rootAK", "rootSK"} {
			assert.NotContains(t, err.Error(), secret, "the error must not leak credential material")
		}
	}
}

// TestUnitCommonSetAuthByAssumeRole_ChainRefreshErrorPropagation 验证运行期
// 整链刷新失败时，共享消费方不会复用旧会话：NeedRefreshCredential 强制重建、
// AuthCredential 返回携带 role_arn 的失败凭证、GetRefreshCredentialWithError
// 返回错误、GetRefreshCredential 失败关闭为空值。
func TestUnitCommonSetAuthByAssumeRole_ChainRefreshErrorPropagation(t *testing.T) {
	var fail int32
	server := newFlakyAssumeRoleStsServer(t, &fail)
	trustStsCertFile(t, server)

	config := newFlakyChainConfig(server)
	assert.NoError(t, config.setAuthByAssumeRole(), "initial chain resolution should succeed")

	chain, ok := config.Credential.(*assumeRoleChainCredential)
	if !assert.True(t, ok, "the provider credential for a chain must be the chain wrapper") {
		return
	}

	// Force expiry, then make the next refresh fail.
	chain.mu.Lock()
	chain.expiresAt = time.Now().Add(-time.Minute)
	chain.mu.Unlock()
	atomic.StoreInt32(&fail, 1)

	assert.True(t, config.NeedRefreshCredential(), "a failing chain refresh must force a client rebuild")

	authCredential := config.AuthCredential(true)
	failedProvider, ok := authCredential.(sdkauthcredentials.CredentialsProvider)
	if !assert.True(t, ok, "a failing chain must surface a credentials provider, got %T", authCredential) {
		return
	}
	if _, err := failedProvider.GetCredentials(); assert.Error(t, err, "the failed provider must return the refresh error") {
		assert.Contains(t, err.Error(), "acs:ram::123456789012:role/first-role")
	}

	if _, err := config.CredentialWithFallback(); assert.Error(t, err, "the fallback accessor must surface the chain refresh error") {
		assert.Contains(t, err.Error(), "acs:ram::123456789012:role/first-role")
	}

	accessKey, secretKey, securityToken, err := config.GetRefreshCredentialWithError()
	if assert.Error(t, err, "the error-aware accessor must surface the refresh error") {
		assert.Contains(t, err.Error(), "acs:ram::123456789012:role/first-role")
	}
	assert.Empty(t, accessKey)
	assert.Empty(t, secretKey)
	assert.Empty(t, securityToken)

	staleAccessKey, staleSecretKey, staleToken := config.GetRefreshCredential()
	assert.Empty(t, staleAccessKey, "a failing chain must not reuse the stale access key")
	assert.Empty(t, staleSecretKey, "a failing chain must not reuse the stale secret key")
	assert.Empty(t, staleToken, "a failing chain must not reuse the stale session token")
}
