package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/location"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
)

// newContextRPCTestClient builds a client whose foasconsole endpoint is the given local stub, so the
// context-aware RPC path is exercised without real credentials or network access.
func newContextRPCTestClient(t *testing.T, endpoint string) *AliyunClient {
	t.Helper()
	return newContextRPCTestClientWithTimeouts(t, endpoint, 0, 0)
}

// newContextRPCTestClientWithTimeouts is newContextRPCTestClient with explicit client timeouts in
// milliseconds, matching the provider's client_connect_timeout / client_read_timeout wiring.
func newContextRPCTestClientWithTimeouts(t *testing.T, endpoint string, connectTimeoutMs int, readTimeoutMs int) *AliyunClient {
	t.Helper()
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").
		SetAccessKeyId("test-access-key-id").
		SetAccessKeySecret("test-access-key-secret"))
	if err != nil {
		t.Fatalf("build credential failed: %v", err)
	}
	endpoints := new(sync.Map)
	cfg := config.Config{
		AccessKey:            "test-access-key-id",
		SecretKey:            "test-access-key-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		SkipRegionValidation: true,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		ClientConnectTimeout: connectTimeoutMs,
		ClientReadTimeout:    readTimeoutMs,
	}
	client, err := NewClient(&cfg)
	if err != nil {
		t.Fatalf("build client failed: %v", err)
	}
	// The context-aware RPC path resolves the host through the endpoint cache.
	endpoints.Store("foasconsole", strings.TrimPrefix(endpoint, "http://"))
	return client
}

// TestUnitRpcPostWithContextInFlightRequestHonoursBudget pins the HTTP-level half of the operation
// budget: a request that is already in flight has to stop at the remaining deadline or at a lifecycle
// cancellation. The retry loop alone only stops new attempts, so these cases point the client at a
// server that never answers.
func TestUnitRpcPostWithContextInFlightRequestHonoursBudget(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})
	client := newContextRPCTestClient(t, server.URL)

	t.Run("remaining deadline bounds the request", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		defer cancel()
		started := time.Now()
		_, err := client.RpcPostWithContext(ctx, "foasconsole", "2019-06-01", "CreateNamespace", nil, map[string]interface{}{})
		if err == nil {
			t.Fatalf("a hung request must not report success")
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("error = %v, want context.DeadlineExceeded in its chain", err)
		}
		if elapsed := time.Since(started); elapsed > 3*time.Second {
			t.Fatalf("the hung request returned after %s; the remaining budget was not applied to the HTTP attempt", elapsed)
		}
	})

	t.Run("cancellation interrupts the request", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			time.Sleep(150 * time.Millisecond)
			cancel()
		}()
		started := time.Now()
		_, err := client.RpcPostWithContext(ctx, "foasconsole", "2019-06-01", "CreateNamespace", nil, map[string]interface{}{})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want context.Canceled", err)
		}
		if elapsed := time.Since(started); elapsed > 3*time.Second {
			t.Fatalf("the cancelled request returned after %s", elapsed)
		}
	})
}

func TestUnitRpcPostWithContextUncachedEndpointPreservesContextError(t *testing.T) {
	originalDescribe := describeLocationEndpoints
	t.Cleanup(func() { describeLocationEndpoints = originalDescribe })

	t.Run("cancellation", func(t *testing.T) {
		client := newContextRPCTestClient(t, "http://127.0.0.1:1")
		client.config.LocationEndpoint = "location.test"
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		describeLocationEndpoints = func(_ context.Context, _ *location.Client, _ *location.DescribeEndpointsRequest, _, _ time.Duration, _ *http.Transport, _ *url.URL) (*location.DescribeEndpointsResponse, error) {
			cancel()
			return nil, ctx.Err()
		}
		_, err := client.RpcPostWithContext(ctx, "vvpuncached", "2019-06-01", "DescribeNamespaces", nil, nil)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want context.Canceled in its chain", err)
		}
	})

	t.Run("deadline", func(t *testing.T) {
		client := newContextRPCTestClient(t, "http://127.0.0.1:1")
		client.config.LocationEndpoint = "location.test"
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
		defer cancel()
		describeLocationEndpoints = func(_ context.Context, _ *location.Client, _ *location.DescribeEndpointsRequest, _, _ time.Duration, _ *http.Transport, _ *url.URL) (*location.DescribeEndpointsResponse, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}
		_, err := client.RpcPostWithContext(ctx, "vvpuncached", "2019-06-01", "DescribeNamespaces", nil, nil)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("error = %v, want context.DeadlineExceeded in its chain", err)
		}
	})
}

func TestUnitRoaWithContextUncachedEndpointHonoursCancellation(t *testing.T) {
	originalDescribe := describeLocationEndpoints
	t.Cleanup(func() { describeLocationEndpoints = originalDescribe })

	var cmsRequests int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&cmsRequests, 1)
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	client := newContextRPCTestClient(t, server.URL)
	client.config.LocationEndpoint = "location.test"

	started := make(chan struct{})
	release := make(chan struct{})
	defer close(release)
	var startedOnce sync.Once
	describeLocationEndpoints = func(ctx context.Context, _ *location.Client, _ *location.DescribeEndpointsRequest, _, _ time.Duration, _ *http.Transport, _ *url.URL) (*location.DescribeEndpointsResponse, error) {
		startedOnce.Do(func() { close(started) })
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-release:
			return nil, errors.New("location discovery released")
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := client.RoaWithContext(ctx, "DELETE", "Cms", "2024-03-30", "/subscriptions/sub-1", nil, nil, nil)
		done <- err
	}()

	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("cold Location discovery did not start")
	}
	start := time.Now()
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want context.Canceled in its chain", err)
		}
		if elapsed := time.Since(start); elapsed > 3*time.Second {
			t.Fatalf("cold Location discovery returned after %s; operation cancellation was not applied", elapsed)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("RoaWithContext did not return after operation cancellation during cold Location discovery")
	}
	if got := atomic.LoadInt32(&cmsRequests); got != 0 {
		t.Fatalf("CMS requests = %d, want zero when endpoint discovery is cancelled", got)
	}
}

// TestUnitRpcPostWithContextCancelStopsFurtherRequests proves that lifecycle cancellation reaches the
// actual HTTP request: the test synchronizes on the request arriving at the server, cancels the
// context, and then waits for the server-side request context to end. It also asserts that no second
// request is issued, because the caller owns the only retry loop.
func TestUnitRpcPostWithContextCancelStopsFurtherRequests(t *testing.T) {
	var mu sync.Mutex
	requests := 0
	started := make(chan struct{}, 1)
	finished := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		mu.Unlock()
		started <- struct{}{}
		<-r.Context().Done()
		finished <- struct{}{}
	}))
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})
	client := newContextRPCTestClient(t, server.URL)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, err := client.RpcPostWithContext(ctx, "foasconsole", "2019-06-01", "CreateNamespace", nil, map[string]interface{}{})
		result <- err
	}()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatalf("the request never reached the server")
	}
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want context.Canceled", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("the cancelled call did not return")
	}
	select {
	case <-finished:
	case <-time.After(5 * time.Second):
		t.Fatalf("cancelling the lifecycle did not end the in-flight HTTP request")
	}
	time.Sleep(300 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if requests != 1 {
		t.Fatalf("HTTP attempts = %d, want exactly 1 after cancellation (no further retry or write)", requests)
	}
}

// TestUnitRpcPostWithContextResponseBodyShape pins how a context-aware RPC response body is decoded.
// An empty body is a successful call without payload (the range of products that answer 200 with no
// body), while a body that is not a JSON object must fail with an error instead of panicking. Before
// this guard AssertAsMap panicked on nil and on every non-map value.
func TestUnitRpcPostWithContextResponseBodyShape(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		wantErr    bool
		errContain string
	}{
		{name: "empty body is an empty result", body: "", wantErr: false},
		{name: "json null stays an empty result", body: "null", wantErr: false},
		{name: "json array is rejected", body: "[]", wantErr: true, errContain: "instead of a JSON object"},
		{name: "json string is rejected", body: `"ok"`, wantErr: true, errContain: "instead of a JSON object"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(tc.body))
			}))
			t.Cleanup(server.Close)
			client := newContextRPCTestClient(t, server.URL)

			result, err := client.RpcPostWithContext(context.Background(), "foasconsole", "2019-06-01", "DescribeNamespaces", nil, map[string]interface{}{})
			if tc.wantErr {
				if err == nil {
					t.Fatalf("body %q must report an error", tc.body)
				}
				if !strings.Contains(err.Error(), tc.errContain) {
					t.Fatalf("error = %v, want it to contain %q", err, tc.errContain)
				}
				return
			}
			if err != nil {
				t.Fatalf("body %q returned an unexpected error: %v", tc.body, err)
			}
			if result == nil {
				t.Fatalf("body %q returned a nil result map", tc.body)
			}
			if _, ok := result["_headers"]; !ok {
				t.Fatalf("body %q did not produce the response headers entry", tc.body)
			}
		})
	}
}

// TestUnitRpcPostWithContextErrorBodyStatusCode pins the error path for a business error that carries
// a JSON StatusCode. json.Unmarshal decodes the value as float64 because UseNumber is not enabled,
// and the shared formatError used to assert *int there, which panicked instead of returning the SDKError.
func TestUnitRpcPostWithContextErrorBodyStatusCode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"Code":"InvalidNamespace","Message":"bad namespace","StatusCode":400}`))
	}))
	t.Cleanup(server.Close)
	client := newContextRPCTestClient(t, server.URL)

	_, err := client.RpcPostWithContext(context.Background(), "foasconsole", "2019-06-01", "CreateNamespace", nil, map[string]interface{}{})
	if err == nil {
		t.Fatalf("a business error body must report an error")
	}
	if !strings.Contains(err.Error(), "InvalidNamespace") {
		t.Fatalf("error = %v, want it to carry the product code", err)
	}
	if !strings.Contains(err.Error(), "400") {
		t.Fatalf("error = %v, want it to carry the body StatusCode", err)
	}
}

// TestUnitRpcPostWithContextUsesConfiguredReadTimeout proves the new entry honours the provider's
// client_read_timeout: with a 300ms read timeout a server that never sends a response must surface an
// error long before the 5s operation deadline, instead of waiting for the context budget.
func TestUnitRpcPostWithContextUsesConfiguredReadTimeout(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(func() {
		close(release)
		server.CloseClientConnections()
		server.Close()
	})
	client := newContextRPCTestClientWithTimeouts(t, server.URL, 2000, 300)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	started := time.Now()
	_, err := client.RpcPostWithContext(ctx, "foasconsole", "2019-06-01", "DescribeNamespaces", nil, map[string]interface{}{})
	elapsed := time.Since(started)
	if err == nil {
		t.Fatalf("a hung response must report an error")
	}
	if ctx.Err() != nil {
		t.Fatalf("the 5s operation context ended (%v); the configured read timeout must end the attempt first", ctx.Err())
	}
	if elapsed > 2*time.Second {
		t.Fatalf("the attempt returned after %s; client_read_timeout=300ms was not applied", elapsed)
	}
}

// TestUnitRpcGetWithContextUseNumberPreservesJSONNumber pins the GET counterpart of
// RpcPostWithContextUseNumber: response numbers stay json.Number so large integer IDs are not
// decoded as float64 and turned into scientific notation by fmt.Sprint, including values above
// the float64 exact-integer bound (2^53).
func TestUnitRpcGetWithContextUseNumberPreservesJSONNumber(t *testing.T) {
	var mu sync.Mutex
	var methods []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		methods = append(methods, r.Method)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ContactId":12345678,"PreciseId":9007199254740993,"Items":[{"ContactId":87654321}]}`))
	}))
	t.Cleanup(server.Close)
	client := newContextRPCTestClient(t, server.URL)

	result, err := client.RpcGetWithContextUseNumber(context.Background(), "foasconsole", "2019-06-01", "DescribeContacts", nil, nil)
	if err != nil {
		t.Fatalf("RpcGetWithContextUseNumber returned an unexpected error: %v", err)
	}
	mu.Lock()
	gotMethods := append([]string(nil), methods...)
	mu.Unlock()
	if len(gotMethods) != 1 || gotMethods[0] != http.MethodGet {
		t.Fatalf("HTTP methods = %v, want exactly one GET request", gotMethods)
	}
	value, ok := result["ContactId"].(json.Number)
	if !ok {
		t.Fatalf("ContactId = %T(%v), want json.Number", result["ContactId"], result["ContactId"])
	}
	if value.String() != "12345678" {
		t.Fatalf("ContactId = %q, want 12345678", value.String())
	}
	if formatted := fmt.Sprint(value); formatted != "12345678" {
		t.Fatalf("fmt.Sprint(ContactId) = %q, want 12345678", formatted)
	}
	precise, ok := result["PreciseId"].(json.Number)
	if !ok {
		t.Fatalf("PreciseId = %T(%v), want json.Number above the float64 exact-integer bound", result["PreciseId"], result["PreciseId"])
	}
	if precise.String() != "9007199254740993" {
		t.Fatalf("PreciseId = %q, want 9007199254740993 without float64 rounding", precise.String())
	}
	items, ok := result["Items"].([]interface{})
	if !ok || len(items) != 1 {
		t.Fatalf("Items = %T(%v), want one element", result["Items"], result["Items"])
	}
	item, ok := items[0].(map[string]interface{})
	if !ok {
		t.Fatalf("Items[0] = %T, want map[string]interface{}", items[0])
	}
	nested, ok := item["ContactId"].(json.Number)
	if !ok || nested.String() != "87654321" {
		t.Fatalf("Items[0].ContactId = %T(%v), want json.Number 87654321", item["ContactId"], item["ContactId"])
	}
}

// TestUnitRpcGetWithContextKeepsFloat64Decoding confirms the existing GET path is unchanged:
// RpcGetWithContext still decodes JSON numbers as float64.
func TestUnitRpcGetWithContextKeepsFloat64Decoding(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ContactId":12345678,"PreciseId":9007199254740993}`))
	}))
	t.Cleanup(server.Close)
	client := newContextRPCTestClient(t, server.URL)

	result, err := client.RpcGetWithContext(context.Background(), "foasconsole", "2019-06-01", "DescribeContacts", nil, nil)
	if err != nil {
		t.Fatalf("RpcGetWithContext returned an unexpected error: %v", err)
	}
	if value, ok := result["ContactId"].(float64); !ok || value != 12345678 {
		t.Fatalf("ContactId = %T(%v), want float64(12345678)", result["ContactId"], result["ContactId"])
	}
	if _, ok := result["PreciseId"].(float64); !ok {
		t.Fatalf("PreciseId = %T(%v), want float64 on the existing GET path", result["PreciseId"], result["PreciseId"])
	}
}

func TestUnitRpcGetWithContextUseNumberInFlightRequestHonoursBudget(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})
	client := newContextRPCTestClient(t, server.URL)

	t.Run("remaining deadline bounds the request", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		defer cancel()
		started := time.Now()
		_, err := client.RpcGetWithContextUseNumber(ctx, "foasconsole", "2019-06-01", "DescribeContacts", nil, nil)
		if err == nil {
			t.Fatalf("a hung request must not report success")
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("error = %v, want context.DeadlineExceeded in its chain", err)
		}
		if elapsed := time.Since(started); elapsed > 3*time.Second {
			t.Fatalf("the hung request returned after %s; the remaining budget was not applied to the HTTP attempt", elapsed)
		}
	})

	t.Run("cancellation interrupts the request", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			time.Sleep(150 * time.Millisecond)
			cancel()
		}()
		started := time.Now()
		_, err := client.RpcGetWithContextUseNumber(ctx, "foasconsole", "2019-06-01", "DescribeContacts", nil, nil)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want context.Canceled", err)
		}
		if elapsed := time.Since(started); elapsed > 3*time.Second {
			t.Fatalf("the cancelled request returned after %s", elapsed)
		}
	})
}

func TestUnitRpcGetWithContextUseNumberCancelStopsFurtherRequests(t *testing.T) {
	var mu sync.Mutex
	requests := 0
	started := make(chan struct{}, 1)
	finished := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		mu.Unlock()
		started <- struct{}{}
		<-r.Context().Done()
		finished <- struct{}{}
	}))
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})
	client := newContextRPCTestClient(t, server.URL)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, err := client.RpcGetWithContextUseNumber(ctx, "foasconsole", "2019-06-01", "DescribeContacts", nil, nil)
		result <- err
	}()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatalf("the request never reached the server")
	}
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want context.Canceled", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("the cancelled call did not return")
	}
	select {
	case <-finished:
	case <-time.After(5 * time.Second):
		t.Fatalf("cancelling the lifecycle did not end the in-flight HTTP request")
	}
	time.Sleep(300 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if requests != 1 {
		t.Fatalf("HTTP attempts = %d, want exactly 1 after cancellation", requests)
	}
}

func TestUnitRpcGetWithContextUseNumberRejectsNilContextBeforeSend(t *testing.T) {
	var requests int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(server.Close)
	client := newContextRPCTestClient(t, server.URL)

	//nolint:staticcheck // this call deliberately exercises the nil-context rejection path
	_, err := client.RpcGetWithContextUseNumber(nil, "foasconsole", "2019-06-01", "DescribeContacts", nil, nil)
	if !errors.Is(err, ErrRpcRequestNotSent) {
		t.Fatalf("error = %v, want ErrRpcRequestNotSent in its chain", err)
	}
	if !strings.Contains(err.Error(), "nil context") {
		t.Fatalf("error = %v, want it to name the nil context cause", err)
	}
	if got := atomic.LoadInt32(&requests); got != 0 {
		t.Fatalf("requests = %d, want no transport call for a nil context", got)
	}
}

func TestUnitRpcGetWithContextUseNumberRejectsEndedContextBeforeSend(t *testing.T) {
	for _, tc := range []struct {
		name       string
		newContext func() (context.Context, context.CancelFunc)
		wantCause  error
	}{
		{
			name: "cancelled",
			newContext: func() (context.Context, context.CancelFunc) {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				return ctx, cancel
			},
			wantCause: context.Canceled,
		},
		{
			name: "deadline expired",
			newContext: func() (context.Context, context.CancelFunc) {
				return context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
			},
			wantCause: context.DeadlineExceeded,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&requests, 1)
			}))
			t.Cleanup(server.Close)
			client := newContextRPCTestClient(t, server.URL)
			ctx, cancel := tc.newContext()
			defer cancel()
			_, err := client.RpcGetWithContextUseNumber(ctx, "foasconsole", "2019-06-01", "DescribeContacts", nil, nil)
			if !errors.Is(err, ErrRpcRequestNotSent) || !errors.Is(err, tc.wantCause) {
				t.Fatalf("error = %v, want ErrRpcRequestNotSent wrapping %v", err, tc.wantCause)
			}
			if got := atomic.LoadInt32(&requests); got != 0 {
				t.Fatalf("requests = %d, want no transport call", got)
			}
		})
	}
}

// TestUnitRpcPostWithContextAndEndpoint pins the fixed-endpoint context-aware
// path used by products the Location service cannot resolve (cloud-siem). It
// must (1) skip endpoint discovery entirely, (2) send no request for an already
// cancelled context, and (3) abort an in-flight request when the lifecycle ends.
func TestUnitRpcPostWithContextAndEndpoint(t *testing.T) {
	var mu sync.Mutex
	requests := 0
	started := make(chan struct{}, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		mu.Unlock()
		started <- struct{}{}
		<-r.Context().Done()
	}))
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})
	client := newContextRPCTestClient(t, server.URL)
	endpoint := strings.TrimPrefix(server.URL, "http://")

	t.Run("pre-cancelled context sends no request", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		before := requestCount(&mu, &requests)
		_, err := client.RpcPostWithContextAndEndpoint(ctx, "cloud-siem", "2024-12-12", "ListDetectionRules", nil, map[string]interface{}{}, endpoint)
		if !errors.Is(err, context.Canceled) || !errors.Is(err, ErrRpcRequestNotSent) {
			t.Fatalf("error = %v, want context.Canceled and ErrRpcRequestNotSent", err)
		}
		if after := requestCount(&mu, &requests); after != before {
			t.Fatalf("HTTP attempts grew from %d to %d for a pre-cancelled context", before, after)
		}
	})

	t.Run("in-flight cancellation aborts the request", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		result := make(chan error, 1)
		go func() {
			_, err := client.RpcPostWithContextAndEndpoint(ctx, "cloud-siem", "2024-12-12", "ListDetectionRules", nil, map[string]interface{}{}, endpoint)
			result <- err
		}()
		select {
		case <-started:
		case <-time.After(5 * time.Second):
			t.Fatalf("the request never reached the fixed endpoint")
		}
		cancel()
		select {
		case err := <-result:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("error = %v, want context.Canceled", err)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("the cancelled call did not return")
		}
	})

	t.Run("fixed endpoint decodes a normal response", func(t *testing.T) {
		okServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"RequestId":"req-1","DetectionRules":[],"TotalCount":0}`))
		}))
		t.Cleanup(okServer.Close)
		okEndpoint := strings.TrimPrefix(okServer.URL, "http://")
		result, err := client.RpcPostWithContextAndEndpoint(context.Background(), "cloud-siem", "2024-12-12", "ListDetectionRules", nil, map[string]interface{}{}, okEndpoint)
		if err != nil {
			t.Fatalf("RpcPostWithContextAndEndpoint returned an error: %s", err)
		}
		if result["RequestId"] != "req-1" {
			t.Fatalf("RequestId = %v, want req-1", result["RequestId"])
		}
	})
}

func requestCount(mu *sync.Mutex, requests *int) int {
	mu.Lock()
	defer mu.Unlock()
	return *requests
}
