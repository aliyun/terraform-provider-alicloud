package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/stretchr/testify/assert"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
)

// TestUnitSlsRequestHonorsClientTimeouts pins the fix in the SLS branch of
// AliyunClient.Do. That branch rebuilds sdkConfig from an empty openapi.Config
// (required for the tmp-ak signature fix), which used to drop the
// provider-level client_connect_timeout / client_read_timeout and left the
// underlying http.Client with no total deadline. Against a server that accepts
// the request but never answers, the call must fail within the configured
// timeout budget instead of hanging until an outer resource.Retry gives up.
func TestUnitSlsRequestHonorsClientTimeouts(t *testing.T) {
	var arrived atomic.Bool
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseFn := func() { releaseOnce.Do(func() { close(release) }) }
	// Safety valve so a control run without the fix cannot deadlock the
	// binary: the elapsed-time assertion below is what fails in that run.
	go func() {
		time.Sleep(10 * time.Second)
		releaseFn()
	}()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		arrived.Store(true)
		<-release
	}))
	defer server.Close()
	defer releaseFn()

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("access-key").
		SetAccessKeySecret("secret-key"))
	assert.NoError(t, err)

	// Byte-for-byte what provider endpoints { log = ... } stores (scheme-less
	// host, the SDK prepends the protocol), so the endpoint resolution below
	// never leaves the loopback server.
	var endpoints sync.Map
	endpoints.Store("log", strings.TrimPrefix(server.URL, "http://"))

	client := &AliyunClient{
		config: &config.Config{
			RegionId:             "cn-beijing",
			Protocol:             "HTTP",
			Credential:           credential,
			ClientReadTimeout:    1000,
			ClientConnectTimeout: 1000,
			Endpoints:            &endpoints,
		},
	}

	start := time.Now()
	_, err = client.Do("Sls", helper.RoaParam("GET", "2020-12-30", "GetProject", "/"), map[string]*string{}, nil, nil, nil, false)
	elapsed := time.Since(start)

	assert.True(t, arrived.Load(), "the request should physically reach the slow server")
	assert.Error(t, err, "a stalled response must surface as an error, not block forever")
	assert.Less(t, elapsed, 8*time.Second, "the request must respect connect+read timeout instead of waiting for the 10s safety valve")
	assert.Contains(t, strings.ToLower(err.Error()), "timeout", "the error should be the client timeout, got: %v", err)
}

// TestUnitSlsDoWithContextAbortsOnDeadline proves the context-aware SLS
// OpenAPI path attaches the operation context to the HTTP exchange: a stalled
// response is abandoned when the operation deadline expires even though the
// configured read timeout is much longer, while the SLS gateway SPI signing
// path stays the one used by Do.
func TestUnitSlsDoWithContextAbortsOnDeadline(t *testing.T) {
	var arrived atomic.Bool
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseFn := func() { releaseOnce.Do(func() { close(release) }) }
	go func() {
		time.Sleep(10 * time.Second)
		releaseFn()
	}()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		arrived.Store(true)
		select {
		case <-r.Context().Done():
		case <-release:
		case <-time.After(5 * time.Second):
		}
	}))
	defer server.Close()
	defer releaseFn()

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("access-key").
		SetAccessKeySecret("secret-key"))
	assert.NoError(t, err)

	var endpoints sync.Map
	endpoints.Store("log", strings.TrimPrefix(server.URL, "http://"))

	client := &AliyunClient{
		config: &config.Config{
			RegionId:             "cn-beijing",
			Protocol:             "HTTP",
			Credential:           credential,
			ClientReadTimeout:    60000,
			ClientConnectTimeout: 60000,
			Endpoints:            &endpoints,
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err = client.DoWithContext(ctx, "Sls", helper.RoaParam("GET", "2020-12-30", "GetSlsService", "/slsservice"), nil, nil, nil, nil)
	elapsed := time.Since(start)

	assert.True(t, arrived.Load(), "the request should physically reach the slow server")
	assert.Error(t, err, "the operation deadline must abort the in-flight request")
	assert.Less(t, elapsed, 3*time.Second, "the deadline must bound the HTTP request instead of using the 60s read timeout")
}

// TestUnitSlsDoWithContextRejectsRedirect proves the context-aware SLS path
// treats a 3xx answer to a signed request as an explicit rejection: the
// redirect is not followed (credentials must not leak to another host) and the
// response is surfaced as an error instead of a successful empty body.
func TestUnitSlsDoWithContextRejectsRedirect(t *testing.T) {
	var requests atomic.Int32
	var targetRequests atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetRequests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"enabled":true,"status":"Opened"}`))
	}))
	defer target.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		http.Redirect(w, r, target.URL+"/slsservice", http.StatusFound)
	}))
	defer server.Close()

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("access-key").
		SetAccessKeySecret("secret-key"))
	assert.NoError(t, err)

	var endpoints sync.Map
	endpoints.Store("log", strings.TrimPrefix(server.URL, "http://"))

	client := &AliyunClient{
		config: &config.Config{
			RegionId:             "cn-beijing",
			Protocol:             "HTTP",
			Credential:           credential,
			ClientReadTimeout:    1000,
			ClientConnectTimeout: 1000,
			Endpoints:            &endpoints,
		},
	}

	_, err = client.DoWithContext(context.Background(), "Sls", helper.RoaParam("GET", "2020-12-30", "GetSlsService", "/slsservice"), nil, nil, nil, nil)
	assert.Error(t, err, "a redirect answer to a signed request must be rejected")
	if err != nil {
		assert.Contains(t, strings.ToLower(err.Error()), "redirect", "the error should identify the redirect rejection, got: %v", err)
	}
	assert.Equal(t, int32(1), requests.Load(), "the redirect response should be answered once")
	assert.Equal(t, int32(0), targetRequests.Load(), "the redirect target must not be requested")
}
