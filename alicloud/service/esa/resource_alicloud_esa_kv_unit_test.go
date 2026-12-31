package esa

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func esaKvTestThrottling(message string) error {
	return &tea.SDKError{Code: tea.String("Throttling"), Message: tea.String(message), StatusCode: tea.Int(400)}
}

func esaKvFastRetryBackoff(t *testing.T) {
	t.Helper()
	origRead, origWrite := esaKvReadPolicy, esaKvWritePolicy
	fasten := func(p helper.RetryPolicy) helper.RetryPolicy {
		p.InitialBackoff = time.Millisecond
		p.BackoffStep = time.Millisecond
		p.MaxBackoff = time.Millisecond
		return p
	}
	esaKvReadPolicy = fasten(origRead)
	esaKvWritePolicy = fasten(origWrite)
	t.Cleanup(func() {
		esaKvReadPolicy = origRead
		esaKvWritePolicy = origWrite
	})
}

func esaKvTestData(t *testing.T, raw map[string]interface{}) *schema.ResourceData {
	t.Helper()
	return schema.TestResourceDataRaw(t, resourceAliCloudEsaKv().Schema, raw)
}

func TestUnitAliCloudESAKvTimeoutDefaults(t *testing.T) {
	if esaKvDefaultReadTimeout != 5*time.Minute {
		t.Fatalf("default read timeout = %v, want 5m", esaKvDefaultReadTimeout)
	}
	timeouts := resourceAliCloudEsaKv().Timeouts
	if timeouts == nil || timeouts.Create == nil || *timeouts.Create != 5*time.Minute {
		t.Fatalf("resource create timeout = %v, want 5m", timeouts)
	}
	if timeouts.Update == nil || *timeouts.Update != 5*time.Minute {
		t.Fatalf("resource update timeout = %v, want 5m", timeouts.Update)
	}
	if timeouts.Delete == nil || *timeouts.Delete != 5*time.Minute {
		t.Fatalf("resource delete timeout = %v, want 5m", timeouts.Delete)
	}
	if timeouts.Read != nil {
		t.Fatalf("resource read timeout = %v, want unchanged nil", *timeouts.Read)
	}
}

func TestUnitAliCloudESAKvRetryClassification(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want helper.RetryErrorClass
	}{
		{"throttling", esaKvTestThrottling("Request was denied due to flow control"), helper.RetryClassThrottling},
		{"tooManyRequests400", &tea.SDKError{Code: tea.String("TooManyRequests"), Message: tea.String("code: 400, Too many requests.Please try again later."), StatusCode: tea.Int(400)}, helper.RetryClassCustom},
		{"tooQuickRequests400", &tea.SDKError{Code: tea.String("TooQuickRequests"), Message: tea.String("Request for putting or deleting keys are frequently submitted."), StatusCode: tea.Int(400)}, helper.RetryClassCustom},
		{"tooManyRequests429", &tea.SDKError{Code: tea.String("TooManyRequests"), Message: tea.String("Too many requests are submitted."), StatusCode: tea.Int(429)}, helper.RetryClassCustom},
		{"serviceUnavailable", &tea.SDKError{Code: tea.String("ServiceUnavailable"), Message: tea.String("unavailable"), StatusCode: tea.Int(503)}, helper.RetryClassTransientInfra},
		{"server500", &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("internal error"), StatusCode: tea.Int(500)}, helper.RetryClassServer5xx},
		{"message5xx", &tea.SDKError{Code: tea.String("SomeCode"), Message: tea.String("code: 500, boom"), StatusCode: tea.Int(400)}, helper.RetryClassServer5xx},
		{"invalidParameter", &tea.SDKError{Code: tea.String("InvalidParameter"), Message: tea.String("bad parameter"), StatusCode: tea.Int(400)}, helper.RetryClassNonRetryable},
		{"keyNotFound", &tea.SDKError{Code: tea.String("KeyNotFound"), Message: tea.String("key not found"), StatusCode: tea.Int(404)}, helper.RetryClassNonRetryable},
	}
	for _, c := range cases {
		if got := helper.ClassifyRetryError(c.err, esaKvReadPolicy.ExtraRetryable); got != c.want {
			t.Fatalf("read policy ClassifyRetryError(%s) = %v, want %v", c.name, got, c.want)
		}
		if got := helper.ClassifyRetryError(c.err, esaKvWritePolicy.ExtraRetryable); got != c.want {
			t.Fatalf("write policy ClassifyRetryError(%s) = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestUnitAliCloudESAKvServerErrorsUseBoundedReadBudget(t *testing.T) {
	t.Setenv(helper.EnvRetryMax5xx, "")
	client := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	service := EsaServiceV2{client}
	var calls int
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcGetWithContext",
		func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			calls++
			return nil, &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("internal error"), StatusCode: tea.Int(500)}
		})
	defer patches.Reset()

	var err error
	var elapsed time.Duration
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		_, err = service.DescribeEsaKvWithTimeout(context.Background(), "ns:k", 5*time.Minute)
		elapsed = time.Since(start)
	})
	if err == nil || !strings.Contains(err.Error(), "internal error") {
		t.Fatalf("error = %v, want the last GetKv API error", err)
	}
	if calls != 3 {
		t.Fatalf("GetKv calls = %d, want initial attempt plus DefaultReadPolicy 2 server-error retries", calls)
	}
	if elapsed >= time.Minute {
		t.Fatalf("elapsed = %v, want bounded 5xx retries to stop well inside the lifecycle budget", elapsed)
	}
}

func TestUnitAliCloudESAKvServerErrorsAreNotRetriedOnWrites(t *testing.T) {
	t.Setenv(helper.EnvRetryMax5xx, "")
	client := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	d := esaKvTestData(t, map[string]interface{}{"namespace": "ns", "key": "k", "value": "hello"})
	var putCalls int
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
		func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			putCalls++
			return nil, &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("internal error"), StatusCode: tea.Int(500)}
		})
	defer patches.Reset()

	var err error
	synctest.Test(t, func(t *testing.T) {
		err = esaKvCreateWithTimeout(context.Background(), d, client, 5*time.Minute)
	})
	if err == nil || !strings.Contains(err.Error(), "internal error") {
		t.Fatalf("error = %v, want write server error", err)
	}
	if putCalls != 2 {
		t.Fatalf("PutKv calls = %d, want initial attempt plus DefaultWritePolicy 1 server-error retry", putCalls)
	}
}

func TestUnitAliCloudESAKvDescribeEsaKvKeepsSingleArgContract(t *testing.T) {
	client := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	service := EsaServiceV2{client}
	var calls int
	var first time.Time
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcGetWithContext",
		func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, query, _ map[string]interface{}) (map[string]interface{}, error) {
			calls++
			if query["Namespace"] != "ns" || query["Key"] != "k" || query["RegionId"] != "cn-hangzhou" {
				return nil, fmt.Errorf("unexpected query %v", query)
			}
			if first.IsZero() {
				first = time.Now()
			}
			if time.Since(first) < 2*time.Minute {
				return nil, esaKvTestThrottling("throttled")
			}
			return map[string]interface{}{"Value": "ok"}, nil
		})
	defer patches.Reset()

	var err error
	var elapsed time.Duration
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		_, err = service.DescribeEsaKv("ns:k")
		elapsed = time.Since(start)
	})
	if err != nil {
		t.Fatalf("DescribeEsaKv returned error: %v", err)
	}
	if calls < 2 {
		t.Fatalf("GetKv calls = %d, want retries across the default budget", calls)
	}
	if elapsed < 2*time.Minute {
		t.Fatalf("elapsed = %v, want default budget to cover retries past one minute", elapsed)
	}
}

func TestUnitAliCloudESAKvReadRetriesPastOneMinuteWithinLifecycleBudget(t *testing.T) {
	client := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	d := esaKvTestData(t, map[string]interface{}{"namespace": "ns", "key": "k", "value": "old"})
	d.SetId("ns:k")

	var calls int
	var firstCall time.Time
	var callDeadline time.Time
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcGetWithContext",
		func(_ *tfclient.AliyunClient, ctx context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			calls++
			if firstCall.IsZero() {
				firstCall = time.Now()
				callDeadline, _ = ctx.Deadline()
			}
			if time.Since(firstCall) < 2*time.Minute {
				return nil, &tea.SDKError{Code: tea.String("TooManyRequests"), Message: tea.String("code: 400, Too many requests.Please try again later."), StatusCode: tea.Int(400)}
			}
			return map[string]interface{}{"Value": "refreshed"}, nil
		})
	defer patches.Reset()

	var err error
	var elapsed time.Duration
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		err = resourceAliCloudEsaKvRead(d, client)
		elapsed = time.Since(start)
	})
	if err != nil {
		t.Fatalf("read returned error: %v", err)
	}
	if calls < 2 {
		t.Fatalf("GetKv calls = %d, want retries", calls)
	}
	if callDeadline.Sub(firstCall) < 4*time.Minute {
		t.Fatalf("read budget = %v, want lifecycle 5 minute budget", callDeadline.Sub(firstCall))
	}
	if elapsed < 2*time.Minute {
		t.Fatalf("elapsed = %v, want retries to continue past two minutes", elapsed)
	}
	if got := d.Get("value"); got != "refreshed" {
		t.Fatalf("state value = %v, want refreshed", got)
	}
	if d.Id() != "ns:k" || d.Get("namespace") != "ns" || d.Get("key") != "k" {
		t.Fatalf("state id=%q namespace=%v key=%v", d.Id(), d.Get("namespace"), d.Get("key"))
	}
}

func TestUnitAliCloudESAKvReadBudgetExhaustedRetainsLastAPIError(t *testing.T) {
	client := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	service := EsaServiceV2{client}
	var calls int
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcGetWithContext",
		func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			calls++
			return nil, esaKvTestThrottling("flow control request id req-kv-1")
		})
	defer patches.Reset()

	var err error
	var elapsed time.Duration
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		_, err = service.DescribeEsaKvWithTimeout(context.Background(), "ns:k", 5*time.Minute)
		elapsed = time.Since(start)
	})
	if err == nil {
		t.Fatal("want error after lifecycle budget exhausted")
	}
	if !strings.Contains(err.Error(), "flow control request id req-kv-1") {
		t.Fatalf("error %v does not retain the last GetKv API error", err)
	}
	if calls < 2 {
		t.Fatalf("GetKv calls = %d, want retries before exhaustion", calls)
	}
	if elapsed < 5*time.Minute-5*time.Second || elapsed > 5*time.Minute+5*time.Second {
		t.Fatalf("elapsed = %v, want ~5m budget", elapsed)
	}
}

func TestUnitAliCloudESAKvCreateRecordsStateWhenTailReadRecovers(t *testing.T) {
	client := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	d := esaKvTestData(t, map[string]interface{}{"namespace": "ns", "key": "k", "value": "hello"})
	var putCalls, getCalls int
	var putDeadline, getDeadline time.Time
	var firstGet time.Time
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
		func(_ *tfclient.AliyunClient, ctx context.Context, _, _, apiName string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			putCalls++
			if apiName != "PutKv" {
				return nil, fmt.Errorf("unexpected write action %q", apiName)
			}
			putDeadline, _ = ctx.Deadline()
			return map[string]interface{}{"RequestId": "put-1"}, nil
		})
	defer patches.Reset()
	patches.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcGetWithContext",
		func(_ *tfclient.AliyunClient, ctx context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			getCalls++
			if firstGet.IsZero() {
				firstGet = time.Now()
				getDeadline, _ = ctx.Deadline()
			}
			if time.Since(firstGet) < 2*time.Minute {
				return nil, esaKvTestThrottling("throttled")
			}
			return map[string]interface{}{"Value": "read-back-value"}, nil
		})

	var err error
	var elapsed time.Duration
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		err = esaKvCreateWithTimeout(context.Background(), d, client, 5*time.Minute)
		elapsed = time.Since(start)
	})
	if err != nil {
		t.Fatalf("create returned error: %v", err)
	}
	if putCalls != 1 {
		t.Fatalf("PutKv calls = %d, want 1", putCalls)
	}
	if getCalls < 2 {
		t.Fatalf("GetKv calls = %d, want retries before recovering", getCalls)
	}
	if d.Id() != "ns:k" || d.Get("value") != "read-back-value" {
		t.Fatalf("state id=%q value=%v", d.Id(), d.Get("value"))
	}
	if !putDeadline.Before(getDeadline) {
		t.Fatalf("write deadline %v must be before tail read deadline %v", putDeadline, getDeadline)
	}
	if getDeadline.Sub(putDeadline) < esaKvTailReadBudget-2*time.Second {
		t.Fatalf("reserved tail read budget = %v, want at least %v", getDeadline.Sub(putDeadline), esaKvTailReadBudget)
	}
	if elapsed < 2*time.Minute {
		t.Fatalf("elapsed = %v, want tail read to retry past one minute before success", elapsed)
	}
}

func TestUnitAliCloudESAKvCreateSharesLifecycleBudget(t *testing.T) {
	client := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	d := esaKvTestData(t, map[string]interface{}{"namespace": "ns", "key": "k", "value": "hello"})
	var putCalls, getCalls int
	var putDeadline, readDeadline time.Time
	var firstGetRemaining time.Duration
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
		func(_ *tfclient.AliyunClient, ctx context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			putCalls++
			putDeadline, _ = ctx.Deadline()
			time.Sleep(2 * time.Minute)
			return map[string]interface{}{"RequestId": "put-1"}, nil
		})
	defer patches.Reset()
	patches.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcGetWithContext",
		func(_ *tfclient.AliyunClient, ctx context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			getCalls++
			if getCalls == 1 {
				readDeadline, _ = ctx.Deadline()
				firstGetRemaining = time.Until(readDeadline)
			}
			return nil, esaKvTestThrottling("throttled")
		})

	var err error
	var elapsed time.Duration
	var start time.Time
	synctest.Test(t, func(t *testing.T) {
		start = time.Now()
		err = esaKvCreateWithTimeout(context.Background(), d, client, 5*time.Minute)
		elapsed = time.Since(start)
	})
	if err == nil {
		t.Fatal("want error when the shared lifecycle budget is exhausted")
	}
	if !strings.Contains(err.Error(), "throttled") {
		t.Fatalf("error %v missing last GetKv API error", err)
	}
	if putCalls != 1 {
		t.Fatalf("PutKv calls = %d, want 1", putCalls)
	}
	if getCalls < 2 {
		t.Fatalf("GetKv calls = %d, want retries in the remaining budget", getCalls)
	}
	if putDeadline.Sub(start) < 4*time.Minute-2*time.Second || putDeadline.Sub(start) > 4*time.Minute+2*time.Second {
		t.Fatalf("write deadline offset = %v, want ~4m of the 5m lifecycle budget", putDeadline.Sub(start))
	}
	if !readDeadline.After(putDeadline) || readDeadline.Sub(putDeadline) < esaKvTailReadBudget-2*time.Second {
		t.Fatalf("tail read deadline %v vs write deadline %v, want at least %v reserved", readDeadline, putDeadline, esaKvTailReadBudget)
	}
	if elapsed < 5*time.Minute-5*time.Second || elapsed > 5*time.Minute+5*time.Second {
		t.Fatalf("elapsed = %v, want total create bounded by the shared 5m timeout", elapsed)
	}
	if firstGetRemaining < 2*time.Minute-10*time.Second || firstGetRemaining > 3*time.Minute+10*time.Second {
		t.Fatalf("tail read remaining budget = %v, want ~3m after writing for 2m", firstGetRemaining)
	}
}

func TestUnitAliCloudESAKvUpdateSharesLifecycleBudget(t *testing.T) {
	client := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	d := esaKvTestData(t, map[string]interface{}{"namespace": "ns", "key": "k", "value": "new", "url": "https://example.com/kv.json"})
	d.SetId("ns:k")
	var actions []string
	deadlines := map[string]time.Time{}
	var getCalls int
	var readDeadline time.Time
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
		func(_ *tfclient.AliyunClient, ctx context.Context, _, _, apiName string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			actions = append(actions, apiName)
			if deadline, ok := ctx.Deadline(); ok {
				deadlines[apiName] = deadline
			}
			time.Sleep(time.Minute)
			return map[string]interface{}{"RequestId": apiName}, nil
		})
	defer patches.Reset()
	patches.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcGetWithContext",
		func(_ *tfclient.AliyunClient, ctx context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			getCalls++
			if readDeadline.IsZero() {
				readDeadline, _ = ctx.Deadline()
			}
			return nil, esaKvTestThrottling("throttled")
		})

	var err error
	var elapsed time.Duration
	var start time.Time
	synctest.Test(t, func(t *testing.T) {
		start = time.Now()
		err = esaKvUpdateWithTimeout(context.Background(), d, client, 5*time.Minute)
		elapsed = time.Since(start)
	})
	if err == nil {
		t.Fatal("want error when the shared update lifecycle budget is exhausted")
	}
	if len(actions) != 2 || actions[0] != "PutKv" || actions[1] != "PutKvWithHighCapacity" {
		t.Fatalf("write actions = %v, want PutKv then PutKvWithHighCapacity", actions)
	}
	if getCalls < 2 {
		t.Fatalf("GetKv calls = %d, want retries before budget exhaustion", getCalls)
	}
	if deadlines["PutKv"].Sub(start) < 2*time.Minute-2*time.Second || deadlines["PutKv"].Sub(start) > 2*time.Minute+2*time.Second {
		t.Fatalf("first write deadline offset = %v, want ~2m slice", deadlines["PutKv"].Sub(start))
	}
	if deadlines["PutKvWithHighCapacity"].Sub(start) < 4*time.Minute-2*time.Second || deadlines["PutKvWithHighCapacity"].Sub(start) > 4*time.Minute+2*time.Second {
		t.Fatalf("second write deadline offset = %v, want ~4m slice", deadlines["PutKvWithHighCapacity"].Sub(start))
	}
	if readDeadline.Sub(start) < 5*time.Minute-2*time.Second || readDeadline.Sub(start) > 5*time.Minute+2*time.Second {
		t.Fatalf("tail read deadline offset = %v, want the 5m lifecycle deadline", readDeadline.Sub(start))
	}
	if !deadlines["PutKv"].Before(deadlines["PutKvWithHighCapacity"]) || !deadlines["PutKvWithHighCapacity"].Before(readDeadline) {
		t.Fatalf("update deadlines not ordered within the lifecycle budget: %v read=%v", deadlines, readDeadline)
	}
	if elapsed < 5*time.Minute-5*time.Second || elapsed > 5*time.Minute+5*time.Second {
		t.Fatalf("elapsed = %v, want total update bounded by the shared 5m timeout", elapsed)
	}
}

func TestUnitAliCloudESAKvRetryAttemptContextUsesRetryTimeout(t *testing.T) {
	var attemptDeadline time.Time
	var callStart time.Time
	var err error
	var elapsed time.Duration
	synctest.Test(t, func(t *testing.T) {
		outerCtx, outerCancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer outerCancel()
		start := time.Now()
		_, err = esaKvRetry(outerCtx, 300*time.Millisecond, helper.DefaultWritePolicy(), func(ctx context.Context) (map[string]interface{}, error) {
			callStart = time.Now()
			attemptDeadline, _ = ctx.Deadline()
			<-ctx.Done()
			return nil, ctx.Err()
		})
		elapsed = time.Since(start)
	})
	if err == nil {
		t.Fatal("want error when the retry timeout aborts the in-flight attempt")
	}
	if !strings.Contains(err.Error(), "context deadline exceeded") {
		t.Fatalf("error = %v, want context deadline exceeded", err)
	}
	if budget := attemptDeadline.Sub(callStart); budget < 250*time.Millisecond || budget > 400*time.Millisecond {
		t.Fatalf("attempt ctx budget = %v, want the 300ms retry timeout rather than the 5m operation deadline", budget)
	}
	if elapsed < 250*time.Millisecond || elapsed > time.Second {
		t.Fatalf("elapsed = %v, want the retry timeout to abort the in-flight attempt", elapsed)
	}
}

func TestUnitAliCloudESAKvTailReadKeepsReservedBudgetAfterSlowWrite(t *testing.T) {
	client := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	d := esaKvTestData(t, map[string]interface{}{"namespace": "ns", "key": "k", "value": "hello"})
	var putCalls, getCalls int
	var putDeadline time.Time
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
		func(_ *tfclient.AliyunClient, ctx context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			putCalls++
			putDeadline, _ = ctx.Deadline()
			if wait := time.Until(putDeadline) - 20*time.Second; wait > 0 {
				timer := time.NewTimer(wait)
				defer timer.Stop()
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-timer.C:
				}
			}
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return map[string]interface{}{"RequestId": "put-1"}, nil
		})
	defer patches.Reset()
	patches.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcGetWithContext",
		func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			getCalls++
			if getCalls <= 4 {
				return nil, esaKvTestThrottling("throttled")
			}
			return map[string]interface{}{"Value": "read-back-value"}, nil
		})

	var err error
	var elapsed time.Duration
	var start time.Time
	synctest.Test(t, func(t *testing.T) {
		start = time.Now()
		err = esaKvCreateWithTimeout(context.Background(), d, client, 5*time.Minute)
		elapsed = time.Since(start)
	})
	if err != nil {
		t.Fatalf("create returned error after slow write and transient tail read failures: %v", err)
	}
	if putCalls != 1 || getCalls != 5 {
		t.Fatalf("PutKv calls=%d GetKv calls=%d, want 1 and 5", putCalls, getCalls)
	}
	if d.Id() != "ns:k" || d.Get("value") != "read-back-value" {
		t.Fatalf("state id=%q value=%v", d.Id(), d.Get("value"))
	}
	if putDeadline.Sub(start) < 4*time.Minute-2*time.Second || putDeadline.Sub(start) > 4*time.Minute+2*time.Second {
		t.Fatalf("write deadline offset = %v, want ~4m slice of the 5m lifecycle budget", putDeadline.Sub(start))
	}
	if elapsed > 5*time.Minute {
		t.Fatalf("elapsed = %v, want create within the 5m lifecycle timeout", elapsed)
	}
}

func TestUnitAliCloudESAKvUpdateWritesKeepTheirSlicesAndTailReadBudget(t *testing.T) {
	client := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	d := esaKvTestData(t, map[string]interface{}{"namespace": "ns", "key": "k", "value": "new", "url": "https://example.com/kv.json"})
	d.SetId("ns:k")
	var putCalls, highCapacityCalls, getCalls int
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
		func(_ *tfclient.AliyunClient, ctx context.Context, _, _, apiName string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			deadline, _ := ctx.Deadline()
			switch apiName {
			case "PutKv":
				putCalls++
				if wait := time.Until(deadline) - 20*time.Second; wait > 0 {
					timer := time.NewTimer(wait)
					defer timer.Stop()
					select {
					case <-ctx.Done():
						return nil, ctx.Err()
					case <-timer.C:
					}
				}
				if err := ctx.Err(); err != nil {
					return nil, err
				}
				return map[string]interface{}{"RequestId": apiName}, nil
			case "PutKvWithHighCapacity":
				highCapacityCalls++
				time.Sleep(25 * time.Second)
				if err := ctx.Err(); err != nil {
					return nil, err
				}
				return map[string]interface{}{"RequestId": apiName}, nil
			default:
				return nil, fmt.Errorf("unexpected write action %q", apiName)
			}
		})
	defer patches.Reset()
	patches.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcGetWithContext",
		func(_ *tfclient.AliyunClient, ctx context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			getCalls++
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return map[string]interface{}{"Value": "final-value"}, nil
		})

	var err error
	var elapsed time.Duration
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		err = esaKvUpdateWithTimeout(context.Background(), d, client, 5*time.Minute)
		elapsed = time.Since(start)
	})
	if err != nil {
		t.Fatalf("update returned error: %v", err)
	}
	if putCalls != 1 || highCapacityCalls != 1 || getCalls != 1 {
		t.Fatalf("PutKv calls=%d PutKvWithHighCapacity calls=%d GetKv calls=%d, want 1/1/1", putCalls, highCapacityCalls, getCalls)
	}
	if d.Get("value") != "final-value" {
		t.Fatalf("state value = %v, want final-value", d.Get("value"))
	}
	if elapsed > 5*time.Minute {
		t.Fatalf("elapsed = %v, want update within the 5m lifecycle timeout", elapsed)
	}
}

func TestUnitAliCloudESAKvTerminalErrorsAreNotRetried(t *testing.T) {
	client := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	d := esaKvTestData(t, map[string]interface{}{"namespace": "ns", "key": "k", "value": "hello"})
	var putCalls, getCalls int
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
		func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			putCalls++
			return nil, &tea.SDKError{Code: tea.String("InvalidParameter"), Message: tea.String("bad value"), StatusCode: tea.Int(400)}
		})
	defer patches.Reset()
	patches.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcGetWithContext",
		func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			getCalls++
			return nil, &tea.SDKError{Code: tea.String("InvalidParameter"), Message: tea.String("bad namespace"), StatusCode: tea.Int(400)}
		})

	var err error
	var elapsed time.Duration
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		err = esaKvCreateWithTimeout(context.Background(), d, client, 5*time.Minute)
		elapsed = time.Since(start)
	})
	if err == nil || !strings.Contains(err.Error(), "InvalidParameter") {
		t.Fatalf("create error = %v, want InvalidParameter", err)
	}
	if putCalls != 1 || getCalls != 0 {
		t.Fatalf("PutKv calls=%d GetKv calls=%d, want terminal write failure without retries or tail read", putCalls, getCalls)
	}
	if elapsed > time.Second {
		t.Fatalf("create elapsed = %v, want terminal error to fail fast", elapsed)
	}

	d.SetId("ns:k")
	var readErr error
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		readErr = resourceAliCloudEsaKvRead(d, client)
		elapsed = time.Since(start)
	})
	if readErr == nil || !strings.Contains(readErr.Error(), "InvalidParameter") {
		t.Fatalf("read error = %v, want InvalidParameter", readErr)
	}
	if getCalls != 1 {
		t.Fatalf("GetKv calls = %d, want terminal read error without retries", getCalls)
	}
	if elapsed > time.Second {
		t.Fatalf("read elapsed = %v, want terminal error to fail fast", elapsed)
	}
}

var esaKvCoreType = tftypes.Object{AttributeTypes: map[string]tftypes.Type{
	"id":             tftypes.String,
	"expiration":     tftypes.Number,
	"expiration_ttl": tftypes.Number,
	"isbase":         tftypes.Bool,
	"key":            tftypes.String,
	"namespace":      tftypes.String,
	"url":            tftypes.String,
	"value":          tftypes.String,
	"timeouts": tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"create": tftypes.String,
		"update": tftypes.String,
		"delete": tftypes.String,
	}},
}}

func esaKvCoreObject(t *testing.T, attributes map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(esaKvCoreType.AttributeTypes))
	for name, attributeType := range esaKvCoreType.AttributeTypes {
		if value, ok := attributes[name]; ok {
			values[name] = value
		} else {
			values[name] = tftypes.NewValue(attributeType, nil)
		}
	}
	return tftypes.NewValue(esaKvCoreType, values)
}

func esaKvCoreDynamic(t *testing.T, value tftypes.Value) *tfprotov5.DynamicValue {
	t.Helper()
	dynamic, err := tfprotov5.NewDynamicValue(esaKvCoreType, value)
	if err != nil {
		t.Fatal(err)
	}
	return &dynamic
}

func esaKvCoreNull(t *testing.T) *tfprotov5.DynamicValue {
	t.Helper()
	return esaKvCoreDynamic(t, tftypes.NewValue(esaKvCoreType, nil))
}

func esaKvCoreHasError(diagnostics []*tfprotov5.Diagnostic) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			return true
		}
	}
	return false
}

func TestUnitAliCloudESAKvConfiguredTimeoutBoundsCreate(t *testing.T) {
	esaKvFastRetryBackoff(t)
	cases := []struct {
		name    string
		timeout time.Duration
	}{
		{name: "short", timeout: 250 * time.Millisecond},
		{name: "longer", timeout: 600 * time.Millisecond},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
			var getCalls int
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
				func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
					return map[string]interface{}{"RequestId": "put-1"}, nil
				})
			defer patches.Reset()
			patches.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcGetWithContext",
				func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
					getCalls++
					return nil, esaKvTestThrottling("throttled")
				})

			provider := &schema.Provider{ResourcesMap: map[string]*schema.Resource{
				"alicloud_esa_kv": resourceAliCloudEsaKv(),
			}}
			provider.SetMeta(client)
			server := provider.GRPCProvider()
			attributes := map[string]tftypes.Value{
				"namespace": tftypes.NewValue(tftypes.String, "ns"),
				"key":       tftypes.NewValue(tftypes.String, "k"),
				"value":     tftypes.NewValue(tftypes.String, "hello"),
				"timeouts": tftypes.NewValue(esaKvCoreType.AttributeTypes["timeouts"], map[string]tftypes.Value{
					"create": tftypes.NewValue(tftypes.String, tc.timeout.String()),
					"update": tftypes.NewValue(tftypes.String, nil),
					"delete": tftypes.NewValue(tftypes.String, nil),
				}),
			}
			config := esaKvCoreDynamic(t, esaKvCoreObject(t, attributes))
			ctx := context.Background()
			plan, err := server.PlanResourceChange(ctx, &tfprotov5.PlanResourceChangeRequest{
				TypeName: "alicloud_esa_kv", PriorState: esaKvCoreNull(t), ProposedNewState: config, Config: config,
			})
			if err != nil {
				t.Fatal(err)
			}
			if esaKvCoreHasError(plan.Diagnostics) {
				t.Fatalf("plan failed: %v", plan.Diagnostics)
			}
			start := time.Now()
			applied, err := server.ApplyResourceChange(ctx, &tfprotov5.ApplyResourceChangeRequest{
				TypeName: "alicloud_esa_kv", PriorState: esaKvCoreNull(t), PlannedState: plan.PlannedState, Config: config, PlannedPrivate: plan.PlannedPrivate, PlannedIdentity: plan.PlannedIdentity,
			})
			elapsed := time.Since(start)
			if err != nil {
				t.Fatal(err)
			}
			if !esaKvCoreHasError(applied.Diagnostics) {
				t.Fatal("create must fail when the tail read exhausts the configured timeout")
			}
			if getCalls < 2 {
				t.Fatalf("GetKv calls = %d, want retries within the configured timeout", getCalls)
			}
			if elapsed < tc.timeout/2 || elapsed > tc.timeout+2*time.Second {
				t.Fatalf("elapsed = %v, want bounded by the configured %v timeout", elapsed, tc.timeout)
			}
		})
	}
}

const esaKvUnitContentURL = "https://example.com/esa-kv-value.json"

func TestUnitAliCloudESAKvSchemaAllowsMissingContentSource(t *testing.T) {
	resource := resourceAliCloudEsaKv()
	testCases := []struct {
		name  string
		attrs map[string]interface{}
	}{
		{name: "value-only", attrs: map[string]interface{}{"namespace": "ns", "key": "k", "value": "example_value"}},
		{name: "url-only", attrs: map[string]interface{}{"namespace": "ns", "key": "k", "url": esaKvUnitContentURL}},
		{name: "both-content-sources", attrs: map[string]interface{}{"namespace": "ns", "key": "k", "value": "example_value", "url": esaKvUnitContentURL}},
		{name: "no-content-source", attrs: map[string]interface{}{"namespace": "ns", "key": "k"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			diags := resource.Validate(terraform.NewResourceConfigRaw(testCase.attrs))
			if diags.HasError() {
				t.Fatalf("unexpected validation diagnostics: %v", diags)
			}
		})
	}
}

func TestUnitAliCloudESAKvCreateContentSource(t *testing.T) {
	testCases := []struct {
		name       string
		attrs      map[string]interface{}
		wantAction string
		wantValue  string
		wantURL    string
		wantErr    string
	}{
		{name: "value-only", attrs: map[string]interface{}{"namespace": "ns", "key": "k", "value": "example_value"}, wantAction: "PutKv", wantValue: "example_value"},
		{name: "url-only", attrs: map[string]interface{}{"namespace": "ns", "key": "k", "url": esaKvUnitContentURL}, wantAction: "PutKvWithHighCapacity", wantURL: esaKvUnitContentURL},
		{name: "both-content-sources", attrs: map[string]interface{}{"namespace": "ns", "key": "k", "value": "example_value", "url": esaKvUnitContentURL}, wantErr: "only one of `url,value` can be specified"},
		{name: "no-content-source", attrs: map[string]interface{}{"namespace": "ns", "key": "k"}, wantErr: "one of `url,value` must be specified"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var writeActions []string
			var writeForm url.Values
			readCalls := 0
			client, requests := newEsaKvUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "PutKv", "PutKvWithHighCapacity":
					writeActions = append(writeActions, r.Form.Get("Action"))
					writeForm = r.Form
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "write"})
				case "GetKv":
					readCalls++
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "read", "Value": "example_value"})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})

			d := schema.TestResourceDataRaw(t, resourceAliCloudEsaKv().Schema, testCase.attrs)
			d.MarkNewResource()
			err := resourceAliCloudEsaKvCreate(d, client)

			if testCase.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
					t.Fatalf("create error = %v, want error containing %q", err, testCase.wantErr)
				}
				if len(writeActions) != 0 || readCalls != 0 || atomic.LoadInt32(requests) != 0 || d.Id() != "" {
					t.Fatalf("write actions = %v, read calls = %d, requests = %d, id = %q, want no API call and no state", writeActions, readCalls, atomic.LoadInt32(requests), d.Id())
				}
				return
			}
			if err != nil {
				t.Fatalf("create error = %v", err)
			}
			if len(writeActions) != 1 || writeActions[0] != testCase.wantAction {
				t.Fatalf("write actions = %v, want single %q", writeActions, testCase.wantAction)
			}
			if atomic.LoadInt32(requests) != 2 {
				t.Fatalf("requests = %d, want 1 write and 1 read", atomic.LoadInt32(requests))
			}
			if writeForm.Get("Namespace") != "ns" || writeForm.Get("Key") != "k" {
				t.Fatalf("write request Namespace=%q Key=%q", writeForm.Get("Namespace"), writeForm.Get("Key"))
			}
			if testCase.wantValue != "" && (writeForm.Get("Value") != testCase.wantValue || writeForm.Has("Url")) {
				t.Fatalf("write request Value=%q Url=%q, want Value=%q without Url", writeForm.Get("Value"), writeForm.Get("Url"), testCase.wantValue)
			}
			if testCase.wantURL != "" && (writeForm.Get("Url") != testCase.wantURL || writeForm.Has("Value")) {
				t.Fatalf("write request Url=%q Value=%q, want Url=%q without Value", writeForm.Get("Url"), writeForm.Get("Value"), testCase.wantURL)
			}
			if readCalls != 1 || d.Id() != "ns:k" {
				t.Fatalf("read calls = %d, id = %q, want 1 read and id ns:k", readCalls, d.Id())
			}
		})
	}
}

func TestUnitAliCloudESAKvCreateRawConfigContentSource(t *testing.T) {
	nullRawConfig := func() map[string]cty.Value {
		return map[string]cty.Value{
			"namespace":      cty.StringVal("ns"),
			"key":            cty.StringVal("k"),
			"expiration":     cty.NullVal(cty.Number),
			"expiration_ttl": cty.NullVal(cty.Number),
			"isbase":         cty.NullVal(cty.Bool),
			"url":            cty.NullVal(cty.String),
			"value":          cty.NullVal(cty.String),
		}
	}
	testCases := []struct {
		name        string
		configAttrs map[string]interface{}
		rawConfig   map[string]cty.Value
		wantAction  string
		wantField   string
		wantValue   string
		wantErr     string
	}{
		{
			name:        "value-only",
			configAttrs: map[string]interface{}{"namespace": "ns", "key": "k", "value": "example_value"},
			rawConfig: func() map[string]cty.Value {
				raw := nullRawConfig()
				raw["value"] = cty.StringVal("example_value")
				return raw
			}(),
			wantAction: "PutKv",
			wantField:  "Value",
			wantValue:  "example_value",
		},
		{
			name:        "url-only",
			configAttrs: map[string]interface{}{"namespace": "ns", "key": "k", "url": esaKvUnitContentURL},
			rawConfig: func() map[string]cty.Value {
				raw := nullRawConfig()
				raw["url"] = cty.StringVal(esaKvUnitContentURL)
				return raw
			}(),
			wantAction: "PutKvWithHighCapacity",
			wantField:  "Url",
			wantValue:  esaKvUnitContentURL,
		},
		{
			name:        "both-content-sources",
			configAttrs: map[string]interface{}{"namespace": "ns", "key": "k", "value": "example_value", "url": esaKvUnitContentURL},
			rawConfig: func() map[string]cty.Value {
				raw := nullRawConfig()
				raw["value"] = cty.StringVal("example_value")
				raw["url"] = cty.StringVal(esaKvUnitContentURL)
				return raw
			}(),
			wantErr: "only one of `url,value` can be specified",
		},
		{
			name:        "no-content-source",
			configAttrs: map[string]interface{}{"namespace": "ns", "key": "k"},
			rawConfig:   nullRawConfig(),
			wantErr:     "one of `url,value` must be specified",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var writeActions []string
			var writeForm url.Values
			readCalls := 0
			apiClient, requests := newEsaKvUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "PutKv", "PutKvWithHighCapacity":
					writeActions = append(writeActions, r.Form.Get("Action"))
					writeForm = r.Form
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "write"})
				case "GetKv":
					readCalls++
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "read", "Value": "example_value"})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})

			resource := resourceAliCloudEsaKv()
			state := &terraform.InstanceState{}
			diff, err := resource.Diff(context.Background(), state, terraform.NewResourceConfigRaw(testCase.configAttrs), apiClient)
			if err != nil {
				t.Fatalf("diff error: %v", err)
			}
			if diff == nil || diff.Empty() {
				t.Fatal("want a create diff for the new resource")
			}
			diff.RawConfig = cty.ObjectVal(testCase.rawConfig)
			newState, diags := resource.Apply(context.Background(), state, diff, apiClient)

			if testCase.wantErr != "" {
				var details []string
				for _, diagnostic := range diags {
					details = append(details, diagnostic.Summary, diagnostic.Detail)
				}
				if !diags.HasError() || !strings.Contains(strings.Join(details, "\n"), testCase.wantErr) {
					t.Fatalf("diagnostics = %v, want error containing %q", diags, testCase.wantErr)
				}
				if len(writeActions) != 0 || readCalls != 0 || atomic.LoadInt32(requests) != 0 {
					t.Fatalf("write actions = %v, read calls = %d, requests = %d, want no API call", writeActions, readCalls, atomic.LoadInt32(requests))
				}
				if newState != nil && newState.ID != "" {
					t.Fatalf("state ID = %q, want empty state", newState.ID)
				}
				return
			}
			if diags.HasError() {
				t.Fatalf("apply diagnostics: %v", diags)
			}
			if len(writeActions) != 1 || writeActions[0] != testCase.wantAction {
				t.Fatalf("write actions = %v, want single %q", writeActions, testCase.wantAction)
			}
			if readCalls != 1 || atomic.LoadInt32(requests) != 2 {
				t.Fatalf("read calls = %d, requests = %d, want 1 write and 1 read", readCalls, atomic.LoadInt32(requests))
			}
			if writeForm.Get(testCase.wantField) != testCase.wantValue {
				t.Fatalf("write %s = %q, want %q", testCase.wantField, writeForm.Get(testCase.wantField), testCase.wantValue)
			}
			if testCase.wantField == "Value" && writeForm.Has("Url") {
				t.Fatalf("write Url = %q, want absent", writeForm.Get("Url"))
			}
			if testCase.wantField == "Url" && writeForm.Has("Value") {
				t.Fatalf("write Value = %q, want absent", writeForm.Get("Value"))
			}
			if newState == nil || newState.ID != "ns:k" {
				t.Fatalf("state = %#v, want id ns:k", newState)
			}
		})
	}
}

func TestUnitAliCloudESAKvExistingWithoutContentSourceDiff(t *testing.T) {
	resource := resourceAliCloudEsaKv()
	state := &terraform.InstanceState{ID: "ns:k", Attributes: map[string]string{
		"id":        "ns:k",
		"namespace": "ns",
		"key":       "k",
		"value":     "example_value",
	}}
	diff, err := resource.Diff(context.Background(), state, terraform.NewResourceConfigRaw(map[string]interface{}{"namespace": "ns", "key": "k"}), nil)
	if err != nil {
		t.Fatalf("diff error: %v", err)
	}
	if diff != nil && !diff.Empty() {
		t.Fatalf("diff = %#v, want empty plan for existing resource without content source in config", diff)
	}
}

var esaKvCreateContentCases = []struct {
	name   string
	action string
	attrs  map[string]interface{}
	field  string
	value  string
}{
	{name: "value-only", action: "PutKv", attrs: map[string]interface{}{"namespace": "ns", "key": "k", "value": "example_value"}, field: "Value", value: "example_value"},
	{name: "url-only", action: "PutKvWithHighCapacity", attrs: map[string]interface{}{"namespace": "ns", "key": "k", "url": esaKvUnitContentURL}, field: "Url", value: esaKvUnitContentURL},
}

var esaKvTransient429Codes = []string{"TooManyRequests", "TooQuickRequests"}

func TestUnitAliCloudESAKvCreateWrite429ThenSuccess(t *testing.T) {
	for _, tc := range esaKvCreateContentCases {
		for _, code := range esaKvTransient429Codes {
			t.Run(tc.name+"/"+code, func(t *testing.T) {
				esaKvFastRetryBackoff(t)
				var writeActions []string
				var payloads []url.Values
				readCalls := 0
				apiClient, requests := newEsaKvUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					switch r.Form.Get("Action") {
					case "PutKv", "PutKvWithHighCapacity":
						writeActions = append(writeActions, r.Form.Get("Action"))
						payloads = append(payloads, r.Form)
						if len(writeActions) == 1 {
							w.WriteHeader(http.StatusTooManyRequests)
							_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": code, "Message": "提交太频繁，请稍候再试", "RequestId": "rate-limit"})
							return
						}
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "write"})
					case "GetKv":
						readCalls++
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "read", "Value": "read-back-value"})
					default:
						t.Errorf("unexpected action %q", r.Form.Get("Action"))
						w.WriteHeader(http.StatusBadRequest)
					}
				})

				d := esaKvTestData(t, tc.attrs)
				d.MarkNewResource()
				err := esaKvCreateWithTimeout(context.Background(), d, apiClient, 5*time.Minute)
				if err != nil {
					t.Fatalf("create error: %v", err)
				}
				if len(writeActions) != 2 || writeActions[0] != tc.action || writeActions[1] != tc.action {
					t.Fatalf("write actions = %v, want exactly 2 attempts of %s", writeActions, tc.action)
				}
				if len(payloads) != 2 {
					t.Fatalf("payloads = %d, want 2 attempts", len(payloads))
				}
				if payloads[0].Get(tc.field) != tc.value || payloads[1].Get(tc.field) != tc.value || payloads[0].Get(tc.field) != payloads[1].Get(tc.field) {
					t.Fatalf("payload mismatch across attempts: first %s=%q second %s=%q", tc.field, payloads[0].Get(tc.field), tc.field, payloads[1].Get(tc.field))
				}
				if payloads[0].Get("Namespace") != "ns" || payloads[0].Get("Key") != "k" || payloads[1].Get("Namespace") != "ns" || payloads[1].Get("Key") != "k" {
					t.Fatalf("Namespace/Key drifted across attempts: %v / %v", payloads[0], payloads[1])
				}
				if readCalls != 1 || atomic.LoadInt32(requests) != 3 {
					t.Fatalf("read calls = %d, requests = %d, want 2 writes + 1 read", readCalls, atomic.LoadInt32(requests))
				}
				if d.Id() != "ns:k" {
					t.Fatalf("id = %q, want ns:k", d.Id())
				}
				if d.Get("value") != "read-back-value" {
					t.Fatalf("state value = %v, want read-back-value from tail GetKv", d.Get("value"))
				}
			})
		}
	}
}

func TestUnitAliCloudESAKvValueSensitive(t *testing.T) {
	resourceSchema := resourceAliCloudEsaKv().Schema
	valueSchema := resourceSchema["value"]
	if !valueSchema.Sensitive {
		t.Fatal("value must be Sensitive so plan and state output hide the KV value")
	}
	if valueSchema.Type != schema.TypeString || !valueSchema.Optional || !valueSchema.Computed || valueSchema.Required || valueSchema.ForceNew {
		t.Fatalf("value schema attributes changed: %#v", valueSchema)
	}
	for _, name := range []string{"expiration", "expiration_ttl", "isbase", "key", "namespace", "url"} {
		if resourceSchema[name].Sensitive {
			t.Fatalf("%s must stay readable", name)
		}
	}
}

func TestUnitAliCloudESAKvCreateWrite429Exhaustion(t *testing.T) {
	for _, tc := range esaKvCreateContentCases {
		for _, code := range esaKvTransient429Codes {
			t.Run(tc.name+"/"+code, func(t *testing.T) {
				esaKvFastRetryBackoff(t)
				var writeActions []string
				readCalls := 0
				apiClient, requests := newEsaKvUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					switch r.Form.Get("Action") {
					case "PutKv", "PutKvWithHighCapacity":
						writeActions = append(writeActions, r.Form.Get("Action"))
						w.WriteHeader(http.StatusTooManyRequests)
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": code, "Message": "提交太频繁，请稍候再试", "RequestId": fmt.Sprintf("rate-limit-attempt-%d", len(writeActions))})
					case "GetKv":
						readCalls++
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "read", "Value": "read-back-value"})
					default:
						t.Errorf("unexpected action %q", r.Form.Get("Action"))
						w.WriteHeader(http.StatusBadRequest)
					}
				})

				d := esaKvTestData(t, tc.attrs)
				d.MarkNewResource()
				err := esaKvCreateWithTimeout(context.Background(), d, apiClient, 200*time.Millisecond)
				if err == nil {
					t.Fatal("want deadline error after repeated 429 writes")
				}
				if !strings.Contains(err.Error(), code) {
					t.Fatalf("error = %v, want last API code %s", err, code)
				}
				esaKvAssertLastAttemptMarker(t, err, len(writeActions))
				if len(writeActions) < 2 {
					t.Fatalf("write attempts = %d, want at least 2 before deadline", len(writeActions))
				}
				for _, action := range writeActions {
					if action != tc.action {
						t.Fatalf("unexpected write action %q in %v", action, writeActions)
					}
				}
				if readCalls != 0 {
					t.Fatalf("tail read calls = %d, want 0 after write never succeeds", readCalls)
				}
				if d.Id() != "" {
					t.Fatalf("id = %q, want empty after write failure", d.Id())
				}
				if atomic.LoadInt32(requests) != int32(len(writeActions)) {
					t.Fatalf("requests = %d, want only write attempts (%d)", atomic.LoadInt32(requests), len(writeActions))
				}
			})
		}
	}
}

func TestUnitAliCloudESAKvCreateTailRead429ExhaustionKeepsID(t *testing.T) {
	for _, tc := range esaKvCreateContentCases {
		for _, code := range esaKvTransient429Codes {
			t.Run(tc.name+"/"+code, func(t *testing.T) {
				esaKvFastRetryBackoff(t)
				var writeActions []string
				readCalls := 0
				apiClient, _ := newEsaKvUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					switch r.Form.Get("Action") {
					case "PutKv", "PutKvWithHighCapacity":
						writeActions = append(writeActions, r.Form.Get("Action"))
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "write"})
					case "GetKv":
						readCalls++
						w.WriteHeader(http.StatusTooManyRequests)
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": code, "Message": "提交太频繁，请稍候再试", "RequestId": fmt.Sprintf("rate-limit-attempt-%d", readCalls)})
					default:
						t.Errorf("unexpected action %q", r.Form.Get("Action"))
						w.WriteHeader(http.StatusBadRequest)
					}
				})

				d := esaKvTestData(t, tc.attrs)
				d.MarkNewResource()
				err := esaKvCreateWithTimeout(context.Background(), d, apiClient, 200*time.Millisecond)
				if err == nil {
					t.Fatal("want deadline error from repeated GetKv 429")
				}
				if !strings.Contains(err.Error(), code) {
					t.Fatalf("error = %v, want last GetKv API code %s", err, code)
				}
				esaKvAssertLastAttemptMarker(t, err, readCalls)
				if len(writeActions) != 1 || writeActions[0] != tc.action {
					t.Fatalf("write actions = %v, want exactly one successful %s", writeActions, tc.action)
				}
				if readCalls < 2 {
					t.Fatalf("read calls = %d, want at least two GetKv attempts to prove retry", readCalls)
				}
				if d.Id() != "ns:k" {
					t.Fatalf("id = %q, want preserved ns:k", d.Id())
				}
			})
		}
	}
}

func TestUnitAliCloudESAKvReadLiteral429(t *testing.T) {
	for _, code := range esaKvTransient429Codes {
		t.Run("recovery/"+code, func(t *testing.T) {
			esaKvFastRetryBackoff(t)
			calls := 0
			apiClient, _ := newEsaKvUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				calls++
				if calls == 1 {
					w.WriteHeader(http.StatusTooManyRequests)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": code, "Message": "提交太频繁，请稍候再试", "RequestId": "rate-limit"})
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "read", "Value": "refreshed"})
			})
			d := esaKvTestData(t, map[string]interface{}{"namespace": "ns", "key": "k", "value": "old"})
			d.SetId("ns:k")
			deadline := time.Now().Add(2 * time.Second)
			err := esaKvReadWithDeadline(context.Background(), d, apiClient, deadline)
			if err != nil {
				t.Fatalf("read error: %v", err)
			}
			if calls != 2 {
				t.Fatalf("calls = %d, want 2 after one 429 then success", calls)
			}
			if d.Id() != "ns:k" || d.Get("namespace") != "ns" || d.Get("key") != "k" || d.Get("value") != "refreshed" {
				t.Fatalf("state id=%q namespace=%v key=%v value=%v, want preserved id and refreshed value", d.Id(), d.Get("namespace"), d.Get("key"), d.Get("value"))
			}
		})
		t.Run("exhaustion/"+code, func(t *testing.T) {
			esaKvFastRetryBackoff(t)
			calls := 0
			apiClient, _ := newEsaKvUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				calls++
				w.WriteHeader(http.StatusTooManyRequests)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": code, "Message": "提交太频繁，请稍候再试", "RequestId": fmt.Sprintf("rate-limit-attempt-%d", calls)})
			})
			d := esaKvTestData(t, map[string]interface{}{"namespace": "ns", "key": "k", "value": "old"})
			d.SetId("ns:k")
			deadline := time.Now().Add(100 * time.Millisecond)
			err := esaKvReadWithDeadline(context.Background(), d, apiClient, deadline)
			if err == nil {
				t.Fatal("want deadline error")
			}
			if !strings.Contains(err.Error(), code) {
				t.Fatalf("error = %v, want last API code %s", err, code)
			}
			esaKvAssertLastAttemptMarker(t, err, calls)
			if calls < 2 {
				t.Fatalf("calls = %d, want retries before deadline", calls)
			}
			if d.Id() != "ns:k" || d.Get("namespace") != "ns" || d.Get("key") != "k" || d.Get("value") != "old" {
				t.Fatalf("state id=%q namespace=%v key=%v value=%v, want preserved id and old value", d.Id(), d.Get("namespace"), d.Get("key"), d.Get("value"))
			}
		})
	}
}

func TestUnitAliCloudESAKvNegativeRetryTimeoutFallsBackToLifecycleBudget(t *testing.T) {
	for _, tc := range esaKvCreateContentCases {
		t.Run(tc.name, func(t *testing.T) {
			var writeActions []string
			readCalls := 0
			apiClient, requests := newEsaKvUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "PutKv", "PutKvWithHighCapacity":
					writeActions = append(writeActions, r.Form.Get("Action"))
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "write"})
				case "GetKv":
					readCalls++
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "read", "Value": "read-back-value"})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}, -1)
			d := esaKvTestData(t, tc.attrs)
			d.MarkNewResource()
			err := esaKvCreateWithTimeout(context.Background(), d, apiClient, 5*time.Minute)
			if err != nil {
				t.Fatalf("create with negative max_retry_timeout must fall back to lifecycle budget: %v", err)
			}
			if len(writeActions) != 1 || writeActions[0] != tc.action {
				t.Fatalf("write actions = %v, want exactly one %s after fallback", writeActions, tc.action)
			}
			if readCalls != 1 || atomic.LoadInt32(requests) != 2 {
				t.Fatalf("read calls = %d, requests = %d, want one write and one read", readCalls, atomic.LoadInt32(requests))
			}
			if d.Id() != "ns:k" {
				t.Fatalf("id = %q, want ns:k", d.Id())
			}
		})
	}
}

func TestUnitAliCloudESAKvNegativeRetryTimeoutDescribeEsaKv(t *testing.T) {
	calls := 0
	apiClient, requests := newEsaKvUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		calls++
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "read", "Value": "read-back-value"})
	}, -1)
	service := EsaServiceV2{client: apiClient}
	object, err := service.DescribeEsaKv("ns:k")
	if err != nil {
		t.Fatalf("DescribeEsaKv with negative max_retry_timeout must fall back to default read budget: %v", err)
	}
	if calls != 1 || atomic.LoadInt32(requests) != 1 {
		t.Fatalf("calls = %d, requests = %d, want at least one GetKv after fallback", calls, atomic.LoadInt32(requests))
	}
	if object["Value"] != "read-back-value" {
		t.Fatalf("Value = %v, want read-back-value", object["Value"])
	}

	calls = 0
	_, err = service.DescribeEsaKvWithTimeout(context.Background(), "ns:k", -time.Second)
	if err != nil {
		t.Fatalf("DescribeEsaKvWithTimeout with explicit negative timeout must fall back to lifecycle budget: %v", err)
	}
	if calls != 1 {
		t.Fatalf("calls = %d after explicit negative timeout, want at least one GetKv", calls)
	}
}

func TestUnitAliCloudESAKvRedactSensitiveValue(t *testing.T) {
	request := map[string]interface{}{
		"Namespace":  "ns",
		"Key":        "k",
		"Expiration": 360,
		"Value":      "fake-kv-request-value",
	}
	response := map[string]interface{}{
		"RequestId": "test-request-id",
		"Value":     "fake-kv-response-value",
		"Nested": map[string]interface{}{
			"Value": "fake-kv-nested-value",
			"Key":   "nested-key",
			"list":  []interface{}{map[string]interface{}{"value": "fake-kv-list-value", "Name": "keep"}},
			"maps":  []map[string]interface{}{{"VALUE": "fake-kv-maps-value", "Name": "keep-too"}},
		},
	}

	redactedRequest := redactEsaKvSensitiveValue(request).(map[string]interface{})
	if redactedRequest["Value"] != "***" || redactedRequest["Namespace"] != "ns" || redactedRequest["Key"] != "k" || redactedRequest["Expiration"] != 360 {
		t.Fatalf("request was not redacted as expected: %#v", redactedRequest)
	}
	if request["Value"] != "fake-kv-request-value" {
		t.Fatalf("redaction mutated the original request: %#v", request)
	}

	redactedResponse := redactEsaKvSensitiveValue(response).(map[string]interface{})
	if redactedResponse["Value"] != "***" || redactedResponse["RequestId"] != "test-request-id" {
		t.Fatalf("response was not redacted as expected: %#v", redactedResponse)
	}
	if response["Value"] != "fake-kv-response-value" {
		t.Fatalf("redaction mutated the original response: %#v", response)
	}
	nested := redactedResponse["Nested"].(map[string]interface{})
	if nested["Value"] != "***" || nested["Key"] != "nested-key" {
		t.Fatalf("nested value was not redacted: %#v", nested)
	}
	list := nested["list"].([]interface{})
	if list[0].(map[string]interface{})["value"] != "***" || list[0].(map[string]interface{})["Name"] != "keep" {
		t.Fatalf("list value was not redacted: %#v", list)
	}
	maps := nested["maps"].([]map[string]interface{})
	if maps[0]["VALUE"] != "***" || maps[0]["Name"] != "keep-too" {
		t.Fatalf("map list value was not redacted: %#v", maps)
	}
}

func TestUnitAliCloudESAKvDebugLogMasksValue(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var debug bytes.Buffer
	originalOutput := log.Writer()
	log.SetOutput(&debug)
	t.Cleanup(func() { log.SetOutput(originalOutput) })

	const createdValue = "fake-kv-created-value"
	const updatedValue = "fake-kv-updated-value"
	var writeForms []url.Values
	storedValue := ""
	apiClient, _ := newEsaKvUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "PutKv":
			writeForms = append(writeForms, r.Form)
			storedValue = r.Form.Get("Value")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id"})
		case "GetKv":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "test-request-id",
				"Namespace": r.Form.Get("Namespace"),
				"Key":       r.Form.Get("Key"),
				"Value":     storedValue,
			})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	d := schema.TestResourceDataRaw(t, resourceAliCloudEsaKv().Schema, map[string]interface{}{
		"namespace":      "ns",
		"key":            "k",
		"value":          createdValue,
		"expiration":     360,
		"expiration_ttl": 60,
	})
	d.MarkNewResource()
	if err := resourceAliCloudEsaKvCreate(d, apiClient); err != nil {
		t.Fatalf("create error = %v", err)
	}
	if got := d.Get("value"); got != createdValue {
		t.Fatalf("state value after create = %#v, want %q", got, createdValue)
	}
	if len(writeForms) != 1 || writeForms[0].Get("Value") != createdValue {
		t.Fatalf("wire requests = %v, want one PutKv with the real value", writeForms)
	}
	createLog := debug.String()
	if strings.Contains(createLog, createdValue) {
		t.Fatalf("create debug log leaked the KV value:\n%s", createLog)
	}
	for _, expected := range []string{`"Value":"***"`, `\"Value\":\"***\"`, `\"Namespace\":\"ns\"`, `\"Key\":\"k\"`, `\"Expiration\":360`, `\"ExpirationTtl\":60`, `"RequestId":"test-request-id"`, "PutKv Response", "GetKv Response"} {
		if !strings.Contains(createLog, expected) {
			t.Fatalf("create debug log lost %q:\n%s", expected, createLog)
		}
	}

	debug.Reset()
	diff := terraform.NewInstanceDiff()
	diff.Attributes["namespace"] = &terraform.ResourceAttrDiff{Old: "ns", New: "ns"}
	diff.Attributes["key"] = &terraform.ResourceAttrDiff{Old: "k", New: "k"}
	diff.Attributes["value"] = &terraform.ResourceAttrDiff{Old: createdValue, New: updatedValue}
	updateData, err := schema.InternalMap(resourceAliCloudEsaKv().Schema).Data(nil, diff)
	if err != nil {
		t.Fatalf("create update ResourceData: %v", err)
	}
	updateData.SetId("ns:k")
	if err := resourceAliCloudEsaKvUpdate(updateData, apiClient); err != nil {
		t.Fatalf("update error = %v", err)
	}
	if got := updateData.Get("value"); got != updatedValue {
		t.Fatalf("state value after update = %#v, want %q", got, updatedValue)
	}
	if len(writeForms) != 2 || writeForms[1].Get("Value") != updatedValue {
		t.Fatalf("wire requests = %v, want second PutKv with the updated value", writeForms)
	}
	updateLog := debug.String()
	if strings.Contains(updateLog, updatedValue) || strings.Contains(updateLog, createdValue) {
		t.Fatalf("update debug log leaked the KV value:\n%s", updateLog)
	}
	for _, expected := range []string{`"Value":"***"`, `\"Value\":\"***\"`, `\"Namespace\":\"ns\"`, `\"Key\":\"k\"`, `"RequestId":"test-request-id"`, "PutKv Response", "GetKv Response"} {
		if !strings.Contains(updateLog, expected) {
			t.Fatalf("update debug log lost %q:\n%s", expected, updateLog)
		}
	}
}

func TestUnitAliCloudESAKvMalformedID(t *testing.T) {
	updateCases := []struct {
		name  string
		attrs map[string]interface{}
	}{
		{name: "value", attrs: map[string]interface{}{"namespace": "ns", "key": "k", "value": "example_value"}},
		{name: "url", attrs: map[string]interface{}{"namespace": "ns", "key": "k", "url": esaKvUnitContentURL}},
	}
	for _, id := range []string{"f07-badid-no-colon", ""} {
		for _, testCase := range updateCases {
			t.Run("update-"+testCase.name+"-"+id, func(t *testing.T) {
				apiClient, requests := newEsaKvUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				})
				d := schema.TestResourceDataRaw(t, resourceAliCloudEsaKv().Schema, testCase.attrs)
				d.SetId(id)
				assertMalformedKvIDError(t, resourceAliCloudEsaKvUpdate(d, apiClient), id, requests)
			})
		}
		t.Run("delete-"+id, func(t *testing.T) {
			apiClient, requests := newEsaKvUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				t.Errorf("unexpected action %q", r.Form.Get("Action"))
				w.WriteHeader(http.StatusBadRequest)
			})
			d := schema.TestResourceDataRaw(t, resourceAliCloudEsaKv().Schema, map[string]interface{}{"namespace": "ns", "key": "k", "value": "example_value"})
			d.SetId(id)
			assertMalformedKvIDError(t, resourceAliCloudEsaKvDelete(d, apiClient), id, requests)
		})
	}
}

func TestUnitAliCloudESAKvDeleteValidID(t *testing.T) {
	var query url.Values
	apiClient, requests := newEsaKvUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if action := r.Form.Get("Action"); action != "DeleteKv" {
			t.Errorf("unexpected action %q", action)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		query = r.Form
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "delete"})
	})
	d := schema.TestResourceDataRaw(t, resourceAliCloudEsaKv().Schema, map[string]interface{}{"namespace": "ns", "key": "k", "value": "example_value"})
	d.SetId("ns:k")
	if err := resourceAliCloudEsaKvDelete(d, apiClient); err != nil {
		t.Fatalf("delete error = %v", err)
	}
	if atomic.LoadInt32(requests) != 1 {
		t.Fatalf("requests = %d, want 1", atomic.LoadInt32(requests))
	}
	if query.Get("Namespace") != "ns" || query.Get("Key") != "k" {
		t.Fatalf("delete request Namespace=%q Key=%q, want ns/k", query.Get("Namespace"), query.Get("Key"))
	}
}

func assertMalformedKvIDError(t *testing.T, err error, id string, requests *int32) {
	t.Helper()
	want := fmt.Sprintf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 2, len(strings.SplitN(id, ":", 2)))
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %v, want containing %q", err, want)
	}
	if got := atomic.LoadInt32(requests); got != 0 {
		t.Fatalf("requests = %d, want no cloud API call", got)
	}
}

func esaKvAssertLastAttemptMarker(t *testing.T, err error, attempts int) {
	t.Helper()
	const marker = "rate-limit-attempt-"
	idx := strings.LastIndex(err.Error(), marker)
	if idx < 0 {
		t.Fatalf("error = %v, want per-attempt marker from final API error", err)
	}
	n := 0
	if _, scanErr := fmt.Sscanf(err.Error()[idx:], marker+"%d", &n); scanErr != nil {
		t.Fatalf("error = %v, cannot parse attempt marker: %v", err, scanErr)
	}
	if n < attempts-1 || n > attempts {
		t.Fatalf("error = %v, attempt marker %d, want within last two attempts (%d-%d)", err, n, attempts-1, attempts)
	}
}

func newEsaKvUnitTestClient(t *testing.T, handler func(http.ResponseWriter, *http.Request), maxRetryTimeout ...int) (*tfclient.AliyunClient, *int32) {
	t.Helper()
	var requests int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		handler(w, r)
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
	t.Setenv("no_proxy", endpoint)
	clientConfig := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	if len(maxRetryTimeout) > 0 {
		clientConfig.MaxRetryTimeout = maxRetryTimeout[0]
	}
	apiClient, err := tfclient.NewClient(clientConfig)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("esa", endpoint)
	return apiClient, &requests
}
