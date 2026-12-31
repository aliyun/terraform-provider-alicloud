package sls

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestUnitAliCloudSlsConsumerGroupCreateJoinDeadlineUsesCompletedResult(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	results := make(chan consumerGroupCreateCallResult, 1)
	results <- consumerGroupCreateCallResult{response: map[string]interface{}{"created": true}}

	result := consumerGroupCreateAfterJoinDeadline(cancel, results, context.DeadlineExceeded)

	if ctx.Err() == nil {
		t.Fatal("the retry context must be cancelled at the join deadline")
	}
	if result.err != nil {
		t.Fatalf("a completed create result must win over the join deadline, got %v", result.err)
	}
	if created, ok := result.response["created"].(bool); !ok || !created {
		t.Fatalf("the exact create response must be retained, got %v", result.response)
	}
}

func TestUnitAliCloudSlsConsumerGroupCreateJoinDeadlinePreservesCompletedError(t *testing.T) {
	conflict := &tea.SDKError{Code: tea.String("ConsumerGroupAlreadyExist"), Message: tea.String("consumer group already exists")}
	terminal := errors.New("terminal Create rejection")
	for _, tc := range []struct {
		name          string
		completedErr  error
		wantErr       error
		wantSameError bool
	}{
		{name: "declared conflict", completedErr: conflict, wantErr: conflict, wantSameError: true},
		{name: "other terminal error", completedErr: terminal, wantErr: terminal, wantSameError: true},
		{name: "cancelled abandoned call", completedErr: context.Canceled, wantErr: context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			results := make(chan consumerGroupCreateCallResult, 1)
			results <- consumerGroupCreateCallResult{err: tc.completedErr}

			result := consumerGroupCreateAfterJoinDeadline(cancel, results, context.DeadlineExceeded)

			if ctx.Err() == nil {
				t.Fatal("the retry context must be cancelled at the join deadline")
			}
			if tc.wantSameError && result.err != tc.wantErr {
				t.Fatalf("the completed API error must be preserved, got %v", result.err)
			}
			if !tc.wantSameError && !errors.Is(result.err, tc.wantErr) {
				t.Fatalf("the abandoned call must retain the operation cause, got %v", result.err)
			}
			if result.response != nil {
				t.Fatalf("a failed create must not produce a success response, got %v", result.response)
			}
		})
	}
	if !consumerGroupHasDeclaredCode(conflict, "ConsumerGroupAlreadyExist") {
		t.Fatal("the preserved conflict must remain recognizable by the Create diagnostic branch")
	}
}

func TestUnitAliCloudSlsConsumerGroupCreateRejectsPreEndedOperation(t *testing.T) {
	for _, tc := range []struct {
		name string
		ctx  context.Context
		want error
	}{
		{name: "cancelled", ctx: func() context.Context {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			return ctx
		}(), want: context.Canceled},
		{name: "expired", ctx: func() context.Context {
			ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
			defer cancel()
			return ctx
		}(), want: context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			started := time.Now()
			_, err, _ := consumerGroupCreateWithJoin(tc.ctx, time.Second, func(context.Context) (map[string]interface{}, error) {
				called = true
				return map[string]interface{}{"created": true}, nil
			})
			if !errors.Is(err, tc.want) {
				t.Fatalf("a pre-ended operation must return its cause, got %v", err)
			}
			if called {
				t.Fatal("a pre-ended operation must not invoke the Create callback or dispatch a request")
			}
			if elapsed := time.Since(started); elapsed >= time.Second {
				t.Fatalf("a pre-ended operation must not wait for the join window, elapsed=%s", elapsed)
			}
		})
	}
}

func TestUnitAliCloudSlsConsumerGroupCreateRejectsOperationEndedAfterAdmission(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	checks := 0
	operationErr := func() error {
		checks++
		err := ctx.Err()
		if checks == 1 {
			cancel()
		}
		return err
	}
	called := false
	started := time.Now()
	_, err, _ := consumerGroupCreateWithJoinAdmission(ctx, time.Second, func(context.Context) (map[string]interface{}, error) {
		called = true
		return map[string]interface{}{"created": true}, nil
	}, operationErr)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("an operation ending after admission must return its cause, got %v", err)
	}
	if called {
		t.Fatal("an operation ending after admission must not invoke the Create callback or dispatch a request")
	}
	if elapsed := time.Since(started); elapsed >= time.Second {
		t.Fatalf("an operation ending after admission must not wait for the join window, elapsed=%s", elapsed)
	}
}

func TestUnitAliCloudSlsConsumerGroupReadBudgetCancelsInFlightRequest(t *testing.T) {
	for _, proxy := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(proxy, "")
	}
	arrived := make(chan struct{})
	cancelled := make(chan struct{})
	release := make(chan struct{})
	var arrivedOnce, cancelledOnce, releaseOnce sync.Once
	var attempts atomic.Int32
	releaseFn := func() { releaseOnce.Do(func() { close(release) }) }
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/logstores/logstore-a/consumergroups" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		attempts.Add(1)
		arrivedOnce.Do(func() { close(arrived) })
		select {
		case <-r.Context().Done():
			cancelledOnce.Do(func() { close(cancelled) })
		case <-release:
		}
	}))
	defer server.Close()
	defer releaseFn()

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("building test credential: %v", err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("HTTP_PROXY", server.URL)
	t.Setenv("http_proxy", server.URL)
	t.Setenv("NO_PROXY", "")
	t.Setenv("no_proxy", "")
	endpoints := new(sync.Map)
	endpoints.Store("log", endpoint)
	apiClient, err := client.NewClient(&config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-shanghai", AccountType: "Normal", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
		StsEndpoint: endpoint, ClientConnectTimeout: 1000, ClientReadTimeout: 60000,
	})
	if err != nil {
		t.Fatalf("building test client: %v", err)
	}
	r := NewConsumerGroupResource().(*consumerGroupResource)
	var configureResp fwresource.ConfigureResponse
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: apiClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}

	start := time.Now()
	_, err = r.findConsumerGroup(context.Background(), 300*time.Millisecond, "project-a", "logstore-a", "group-a")
	elapsed := time.Since(start)
	complexErr, ok := err.(*errs.ComplexError)
	if !ok || !errors.Is(complexErr.Cause, context.DeadlineExceeded) {
		t.Fatalf("ListConsumerGroup must return the operation deadline, got %T %v", err, err)
	}
	if elapsed > 3*time.Second {
		t.Fatalf("ListConsumerGroup exceeded its 300ms budget: %s", elapsed)
	}
	select {
	case <-arrived:
	default:
		t.Fatal("the ListConsumerGroup request never reached the server")
	}
	select {
	case <-cancelled:
	case <-time.After(2 * time.Second):
		t.Fatal("the in-flight ListConsumerGroup request was not cancelled when the read budget expired")
	}
	if got := attempts.Load(); got != 1 {
		t.Fatalf("the expired read must not start another request, got %d attempts", got)
	}
}

func TestUnitAliCloudSlsConsumerGroupWaitUsesDeadlineBeyondDefaultNotFoundChecks(t *testing.T) {
	calls := 0
	stateConf := consumerGroupStateConf(time.Now().Add(time.Second), time.Millisecond, func() (interface{}, string, error) {
		calls++
		if calls <= 21 {
			return nil, consumerGroupWaitPending, nil
		}
		return map[string]interface{}{"name": "cg"}, consumerGroupWaitMatched, nil
	})

	result, err := stateConf.WaitForStateContext(context.Background())
	if err != nil {
		t.Fatalf("a transient nil observation must not stop the wait at the SDK default of 20: %v", err)
	}
	if calls != 22 || result == nil {
		t.Fatalf("the matching read must win after 21 transient observations, calls=%d result=%v", calls, result)
	}
}

func TestUnitAliCloudSlsConsumerGroupCreateReadDeadline(t *testing.T) {
	now := time.Date(2026, time.December, 21, 8, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name             string
		returnedDeadline time.Time
		want             time.Time
		wantRenewed      bool
	}{
		{
			name:             "operation deadline already expired",
			returnedDeadline: now,
			want:             now.Add(consumerGroupCreateReadGrace),
			wantRenewed:      true,
		},
		{
			name:             "join deadline already expired",
			returnedDeadline: now.Add(-time.Nanosecond),
			want:             now.Add(consumerGroupCreateReadGrace),
			wantRenewed:      true,
		},
		{
			name:             "remaining join window preserved",
			returnedDeadline: now.Add(time.Second),
			want:             now.Add(time.Second),
			wantRenewed:      false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, renewed := consumerGroupCreateReadDeadline(now, tc.returnedDeadline)
			if renewed != tc.wantRenewed || !got.Equal(tc.want) {
				t.Fatalf("deadline=%s renewed=%t, want %s and %t", got, renewed, tc.want, tc.wantRenewed)
			}
			if !got.After(now) {
				t.Fatalf("a confirmed create must receive a positive confirmation window, got %s", got)
			}
		})
	}
}
