package ddosbgp

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type ipsMockCall struct {
	product     string
	version     string
	action      string
	pageNo      int
	pageSize    int
	productName string
	instanceId  string
	regionId    string
	ctxDeadline bool
}

type ipsRpcMock struct {
	mu       sync.Mutex
	calls    []ipsMockCall
	attempts map[int]int
}

func (m *ipsRpcMock) Calls() []ipsMockCall {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]ipsMockCall(nil), m.calls...)
}

func patchIpsRpcPost(t *testing.T, handle func(call ipsMockCall, attempt int) (map[string]interface{}, error)) (*ipsRpcMock, func()) {
	t.Helper()
	mock := &ipsRpcMock{attempts: make(map[int]int)}
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPostWithContext", func(_ *client.AliyunClient, ctx context.Context, product, version, action string, _ map[string]interface{}, request map[string]interface{}) (map[string]interface{}, error) {
		call := ipsMockCall{
			product: product,
			version: version,
			action:  action,
		}
		_, call.ctxDeadline = ctx.Deadline()
		call.pageNo, _ = request["PageNo"].(int)
		call.pageSize, _ = request["PageSize"].(int)
		call.productName, _ = request["ProductName"].(string)
		call.instanceId, _ = request["InstanceId"].(string)
		call.regionId, _ = request["RegionId"].(string)

		mock.mu.Lock()
		mock.calls = append(mock.calls, call)
		mock.attempts[call.pageNo]++
		attempt := mock.attempts[call.pageNo]
		mock.mu.Unlock()

		return handle(call, attempt)
	})
	return mock, patches.Reset
}

func ipsRetryableError() error {
	return &tea.SDKError{
		Code:       tea.String("ServiceUnavailable"),
		Message:    tea.String("ServiceUnavailable"),
		StatusCode: tea.Int(503),
	}
}

func ipsThrottlingError() error {
	return &tea.SDKError{
		Code:       tea.String("Throttling.User"),
		Message:    tea.String("Request was denied due to user flow control."),
		StatusCode: tea.Int(429),
	}
}

func ipsNonRetryableError() error {
	return &tea.SDKError{
		Code:       tea.String("InvalidParameter"),
		Message:    tea.String("InvalidParameter"),
		StatusCode: tea.Int(400),
	}
}

func TestUnitIpsReadPaginatesAllPages(t *testing.T) {
	d := schema.TestResourceDataRaw(t, dataSourceAlicloudDdosbgpIps().Schema, map[string]interface{}{
		"instance_id": "ddosbgp-1",
		"page_size":   2,
	})
	mock, reset := patchIpsRpcPost(t, func(call ipsMockCall, attempt int) (map[string]interface{}, error) {
		switch call.pageNo {
		case 1:
			return map[string]interface{}{
				"Success": true,
				"IpList": []interface{}{
					map[string]interface{}{"Ip": "1.1.1.1", "Product": "EIP", "Status": "normal"},
					map[string]interface{}{"Ip": "1.1.1.2", "Product": "ECS", "Status": "hole_begin"},
				},
			}, nil
		case 2:
			return map[string]interface{}{
				"Success": true,
				"IpList": []interface{}{
					map[string]interface{}{"Ip": "1.1.1.3", "Product": "SLB", "Status": "normal"},
				},
			}, nil
		default:
			return nil, fmt.Errorf("unexpected page %d", call.pageNo)
		}
	})
	defer reset()

	if err := readIps(d, &client.AliyunClient{RegionId: "cn-hangzhou"}, time.Minute, helper.DefaultReadPolicy()); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	calls := mock.Calls()
	if len(calls) != 2 || calls[0].pageNo != 1 || calls[1].pageNo != 2 {
		t.Fatalf("expected one request per page [1 2], got %+v", calls)
	}
	for _, call := range calls {
		if !call.ctxDeadline {
			t.Fatalf("RpcPostWithContext must receive the shared deadline, got %+v", call)
		}
		if call.product != "ddosbgp" || call.version != "2018-07-20" || call.action != "DescribePackIpList" {
			t.Fatalf("unexpected request identity %+v", call)
		}
		if call.pageSize != 2 {
			t.Fatalf("page size = %d, want 2", call.pageSize)
		}
		if call.instanceId != "ddosbgp-1" || call.regionId != "cn-hangzhou" {
			t.Fatalf("unexpected request scope %+v", call)
		}
	}
	wantIds := []interface{}{"ddosbgp-1:1.1.1.1", "ddosbgp-1:1.1.1.2", "ddosbgp-1:1.1.1.3"}
	if got := d.Get("ids").([]interface{}); !reflect.DeepEqual(got, wantIds) {
		t.Fatalf("ids = %v, want %v", got, wantIds)
	}
	ips := d.Get("ips").([]interface{})
	if len(ips) != 3 {
		t.Fatalf("ips len = %d, want 3", len(ips))
	}
	third := ips[2].(map[string]interface{})
	if third["instance_id"] != "ddosbgp-1" || third["id"] != "ddosbgp-1:1.1.1.3" || third["ip"] != "1.1.1.3" || third["product"] != "SLB" || third["status"] != "normal" {
		t.Fatalf("unexpected third ip mapping: %v", third)
	}
	if wantID := helper.DataResourceIdHash([]string{"ddosbgp-1:1.1.1.1", "ddosbgp-1:1.1.1.2", "ddosbgp-1:1.1.1.3"}); d.Id() != wantID {
		t.Fatalf("data source id = %s, want %s", d.Id(), wantID)
	}
}

func TestUnitIpsReadFiltersAndDefaults(t *testing.T) {
	d := schema.TestResourceDataRaw(t, dataSourceAlicloudDdosbgpIps().Schema, map[string]interface{}{
		"instance_id":  "ddosbgp-2",
		"ids":          []interface{}{"ddosbgp-2:10.0.0.2", "ddosbgp-2:10.0.0.3"},
		"status":       "normal",
		"product_name": "EIP",
		"page_number":  3,
	})
	mock, reset := patchIpsRpcPost(t, func(call ipsMockCall, attempt int) (map[string]interface{}, error) {
		if call.pageNo != 3 {
			return nil, fmt.Errorf("unexpected page %d", call.pageNo)
		}
		return map[string]interface{}{
			"Success": true,
			"IpList": []interface{}{
				map[string]interface{}{"Ip": "10.0.0.1", "Product": "EIP", "Status": "normal"},
				map[string]interface{}{"Ip": "10.0.0.2", "Product": "EIP", "Status": "normal"},
				map[string]interface{}{"Ip": "10.0.0.3", "Product": "EIP", "Status": "hole_begin"},
			},
		}, nil
	})
	defer reset()

	if err := readIps(d, &client.AliyunClient{}, time.Minute, helper.DefaultReadPolicy()); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	calls := mock.Calls()
	if len(calls) != 1 {
		t.Fatalf("expected a single request, got %+v", calls)
	}
	call := calls[0]
	if call.pageNo != 3 || call.pageSize != helper.PageSizeLarge || call.productName != "EIP" || call.instanceId != "ddosbgp-2" {
		t.Fatalf("unexpected request parameters: %+v", call)
	}
	wantIds := []interface{}{"ddosbgp-2:10.0.0.2"}
	if got := d.Get("ids").([]interface{}); !reflect.DeepEqual(got, wantIds) {
		t.Fatalf("ids = %v, want %v", got, wantIds)
	}
}

func TestUnitIpsReadRetryBudgetBounded(t *testing.T) {
	d := schema.TestResourceDataRaw(t, dataSourceAlicloudDdosbgpIps().Schema, map[string]interface{}{
		"instance_id": "ddosbgp-3",
		"page_size":   2,
	})
	mock, reset := patchIpsRpcPost(t, func(call ipsMockCall, attempt int) (map[string]interface{}, error) {
		return nil, ipsRetryableError()
	})
	defer reset()

	policy := helper.DefaultReadPolicy()
	policy.InitialBackoff = time.Millisecond
	policy.BackoffStep = time.Millisecond
	policy.MaxBackoff = 2 * time.Millisecond

	start := time.Now()
	err := readIps(d, &client.AliyunClient{}, 5*time.Second, policy)
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected read to fail after the retry budget was exhausted")
	}
	calls := mock.Calls()
	if len(calls) != 4 {
		t.Fatalf("attempts = %d, want 4 (initial attempt plus 3 transient-infra retries)", len(calls))
	}
	for _, call := range calls {
		if call.pageNo != 1 {
			t.Fatalf("unexpected page request %d after retry budget exhaustion", call.pageNo)
		}
		if !call.ctxDeadline {
			t.Fatalf("RpcPostWithContext must receive the shared deadline, got %+v", call)
		}
	}
	if elapsed > time.Second {
		t.Fatalf("read took %s with a short backoff, want a bounded retry budget", elapsed)
	}
	for _, want := range []string{"alicloud_ddosbgp_ips", "DescribePackIpList", string(errs.AlibabaCloudSdkGoERROR)} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q lost existing wrapping token %q", err.Error(), want)
		}
	}
	if d.Id() != "" {
		t.Fatalf("failed read must not set an id, got %q", d.Id())
	}
}

// TestUnitIpsReadSharesRetryBudgetAcrossPages drives the pagination with
// slow successful pages: pages 1 and 2 consume most of the shared budget, so
// the page-3 response that needs 400ms arrives after the single 900ms deadline.
// A per-page budget reset would let page 3 and the following short page finish
// successfully; a shared deadline must fail the read at the shared budget.
func TestUnitIpsReadSharesRetryBudgetAcrossPages(t *testing.T) {
	d := schema.TestResourceDataRaw(t, dataSourceAlicloudDdosbgpIps().Schema, map[string]interface{}{
		"instance_id": "ddosbgp-4",
		"page_size":   2,
	})
	fullPage := func(page int) map[string]interface{} {
		return map[string]interface{}{
			"Success": true,
			"IpList": []interface{}{
				map[string]interface{}{"Ip": fmt.Sprintf("10.0.%d.1", page), "Product": "EIP", "Status": "normal"},
				map[string]interface{}{"Ip": fmt.Sprintf("10.0.%d.2", page), "Product": "EIP", "Status": "normal"},
			},
		}
	}
	mock, reset := patchIpsRpcPost(t, func(call ipsMockCall, attempt int) (map[string]interface{}, error) {
		switch call.pageNo {
		case 1, 2:
			time.Sleep(300 * time.Millisecond)
			return fullPage(call.pageNo), nil
		case 3:
			time.Sleep(400 * time.Millisecond)
			return fullPage(3), nil
		default:
			return map[string]interface{}{
				"Success": true,
				"IpList": []interface{}{
					map[string]interface{}{"Ip": "10.0.9.1", "Product": "EIP", "Status": "normal"},
				},
			}, nil
		}
	})
	defer reset()

	timeout := 900 * time.Millisecond
	start := time.Now()
	err := readIps(d, &client.AliyunClient{}, timeout, helper.DefaultReadPolicy())
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected the shared retry budget to end the read with an error")
	}
	if elapsed < 700*time.Millisecond {
		t.Fatalf("read ended after %s before the shared budget could be consumed", elapsed)
	}
	if elapsed > 1500*time.Millisecond {
		t.Fatalf("read took %s, want the shared %s deadline to bound all pages", elapsed, timeout)
	}
	calls := mock.Calls()
	if len(calls) < 2 || len(calls) > 3 || calls[0].pageNo != 1 || calls[1].pageNo != 2 {
		t.Fatalf("expected pages [1 2 3] with no page after the shared budget, got %+v", calls)
	}
	for _, call := range calls {
		if call.pageNo > 3 {
			t.Fatalf("pagination advanced past the failed page after budget exhaustion: %+v", calls)
		}
		if !call.ctxDeadline {
			t.Fatalf("RpcPostWithContext must receive the shared deadline, got %+v", call)
		}
	}
	if d.Id() != "" {
		t.Fatalf("failed read must not set an id, got %q", d.Id())
	}
}

func TestUnitIpsReadThrottlingBoundedByDeadline(t *testing.T) {
	d := schema.TestResourceDataRaw(t, dataSourceAlicloudDdosbgpIps().Schema, map[string]interface{}{
		"instance_id": "ddosbgp-8",
		"page_size":   2,
	})
	mock, reset := patchIpsRpcPost(t, func(call ipsMockCall, attempt int) (map[string]interface{}, error) {
		return nil, ipsThrottlingError()
	})
	defer reset()

	policy := helper.DefaultReadPolicy()
	policy.InitialBackoff = time.Millisecond
	policy.BackoffStep = time.Millisecond
	policy.MaxBackoff = 2 * time.Millisecond

	start := time.Now()
	err := readIps(d, &client.AliyunClient{}, 80*time.Millisecond, policy)
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected persistent throttling to fail when the read deadline expired")
	}
	calls := mock.Calls()
	if len(calls) < 2 {
		t.Fatalf("expected throttling to be retried within the deadline, got %d attempts", len(calls))
	}
	if len(calls) > 1000 {
		t.Fatalf("throttling attempts = %d, want attempts bounded by the read deadline", len(calls))
	}
	if elapsed > time.Second {
		t.Fatalf("read took %s, want the deadline to bound throttling retries", elapsed)
	}
	for _, call := range calls {
		if call.pageNo != 1 {
			t.Fatalf("unexpected page request %d during throttling retries", call.pageNo)
		}
		if !call.ctxDeadline {
			t.Fatalf("RpcPostWithContext must receive the shared deadline, got %+v", call)
		}
	}
	if d.Id() != "" {
		t.Fatalf("failed read must not set an id, got %q", d.Id())
	}
}

func TestUnitIpsReadNonRetryableError(t *testing.T) {
	d := schema.TestResourceDataRaw(t, dataSourceAlicloudDdosbgpIps().Schema, map[string]interface{}{
		"instance_id": "ddosbgp-5",
	})
	mock, reset := patchIpsRpcPost(t, func(call ipsMockCall, attempt int) (map[string]interface{}, error) {
		return nil, ipsNonRetryableError()
	})
	defer reset()

	start := time.Now()
	err := readIps(d, &client.AliyunClient{}, 5*time.Second, helper.DefaultReadPolicy())
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected a non-retryable error")
	}
	if calls := mock.Calls(); len(calls) != 1 {
		t.Fatalf("non-retryable error must fail fast, got %d attempts", len(calls))
	}
	if elapsed > time.Second {
		t.Fatalf("non-retryable error took %s, want immediate failure", elapsed)
	}
	for _, want := range []string{"alicloud_ddosbgp_ips", "DescribePackIpList", string(errs.AlibabaCloudSdkGoERROR), "InvalidParameter"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q lost expected token %q", err.Error(), want)
		}
	}
}

func TestUnitIpsReadSuccessFalseAndEmptyResult(t *testing.T) {
	t.Run("success false", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, dataSourceAlicloudDdosbgpIps().Schema, map[string]interface{}{
			"instance_id": "ddosbgp-6",
		})
		mock, reset := patchIpsRpcPost(t, func(call ipsMockCall, attempt int) (map[string]interface{}, error) {
			return map[string]interface{}{"Success": false, "IpList": []interface{}{}}, nil
		})
		defer reset()
		err := readIps(d, &client.AliyunClient{}, time.Second, helper.DefaultReadPolicy())
		if err == nil || !strings.Contains(err.Error(), "DescribePackIpList failed, response") {
			t.Fatalf("expected the Success=false error, got %v", err)
		}
		if calls := mock.Calls(); len(calls) != 1 {
			t.Fatalf("Success=false must not retry, got %+v", calls)
		}
	})

	t.Run("empty result", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, dataSourceAlicloudDdosbgpIps().Schema, map[string]interface{}{
			"instance_id": "ddosbgp-7",
		})
		mock, reset := patchIpsRpcPost(t, func(call ipsMockCall, attempt int) (map[string]interface{}, error) {
			return map[string]interface{}{"Success": true, "IpList": []interface{}{}}, nil
		})
		defer reset()
		if err := readIps(d, &client.AliyunClient{}, time.Second, helper.DefaultReadPolicy()); err != nil {
			t.Fatalf("empty result must succeed, got %v", err)
		}
		if calls := mock.Calls(); len(calls) != 1 {
			t.Fatalf("empty result must stop after the first page, got %+v", calls)
		}
		if got := d.Get("ids").([]interface{}); len(got) != 0 {
			t.Fatalf("ids = %v, want empty", got)
		}
		if wantID := helper.DataResourceIdHash([]string{}); d.Id() != wantID {
			t.Fatalf("data source id = %s, want %s", d.Id(), wantID)
		}
	})
}
