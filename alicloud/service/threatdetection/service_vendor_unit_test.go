package threatdetection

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
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
)

type vendorUnitRecorder struct {
	mu    sync.Mutex
	calls map[string]int
	forms map[string][]url.Values
}

func (r *vendorUnitRecorder) record(action string, form url.Values) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.calls == nil {
		r.calls = make(map[string]int)
	}
	if r.forms == nil {
		r.forms = make(map[string][]url.Values)
	}
	r.calls[action]++
	r.forms[action] = append(r.forms[action], form)
}

func (r *vendorUnitRecorder) count(action string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.calls[action]
}

func (r *vendorUnitRecorder) formsFor(action string) []url.Values {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]url.Values(nil), r.forms[action]...)
}

// newVendorUnitServer builds a real AliyunClient pointed at a local stub of the
// cloud-siem RPC gateway so the vendor service code runs its genuine request,
// retry and decoding path in unit tests.
func newVendorUnitServer(t *testing.T, handler func(action string, form url.Values) (int, string), configure func(*tfconfig.Config)) (*tfclient.AliyunClient, *vendorUnitRecorder) {
	t.Helper()
	recorder := &vendorUnitRecorder{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing request form: %s", err)
		}
		action := r.Form.Get("Action")
		recorder.record(action, r.Form)
		status, body := handler(action, r.Form)
		w.Header().Set("Content-Type", "application/json")
		if status != 0 {
			w.WriteHeader(status)
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("unit-test-access-key").
		SetAccessKeySecret("unit-test-access-key-secret"))
	if err != nil {
		t.Fatalf("building credential: %s", err)
	}
	var endpoints sync.Map
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints.Store("cloud_siem", endpoint)
	cfg := &tfconfig.Config{
		SkipRegionValidation: true,
		RegionId:             "cn-hangzhou",
		Protocol:             "HTTP",
		AccountType:          "Normal",
		AccessKey:            "unit-test-access-key",
		SecretKey:            "unit-test-access-key-secret",
		Credential:           credential,
		Endpoints:            &endpoints,
		SignVersion:          &sync.Map{},
	}
	if configure != nil {
		configure(cfg)
	}
	client, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatalf("building transport client: %s", err)
	}
	return client, recorder
}

func vendorUnitVendor(id, name string) map[string]interface{} {
	now := time.Now().UnixMilli()
	return map[string]interface{}{
		"VendorId":   id,
		"VendorName": name,
		"VendorType": "custom",
		"CreateTime": now,
		"UpdateTime": now,
	}
}

func vendorUnitListBody(vendors []map[string]interface{}, token string) string {
	payload := map[string]interface{}{"RequestId": "req-list", "Vendors": vendors}
	if token != "" {
		payload["NextToken"] = token
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func TestUnitThreatDetectionVendorDataCenter(t *testing.T) {
	cases := map[string]string{
		"cn-hangzhou":    "cn-hangzhou",
		"cn-beijing":     "cn-hangzhou",
		"cn-hongkong":    "ap-southeast-1",
		"ap-southeast-1": "ap-southeast-1",
		"us-west-1":      "ap-southeast-1",
	}
	for region, want := range cases {
		if got := threatDetectionVendorDataCenter(region); got != want {
			t.Fatalf("threatDetectionVendorDataCenter(%q) = %q, want %q", region, got, want)
		}
	}
}

func TestUnitThreatDetectionVendorConversions(t *testing.T) {
	if got := threatDetectionVendorString([]byte("vd-a")); got != "vd-a" {
		t.Fatalf("threatDetectionVendorString([]byte) = %q", got)
	}
	if got := threatDetectionVendorString(nil); got != "" {
		t.Fatalf("threatDetectionVendorString(nil) = %q, want empty", got)
	}
	if got := threatDetectionVendorString(float64(123)); got != "123" {
		t.Fatalf("threatDetectionVendorString(float64) = %q, want 123", got)
	}
	if got := threatDetectionVendorInt64(float64(42)); got != 42 {
		t.Fatalf("threatDetectionVendorInt64(float64) = %d, want 42", got)
	}
	if got := threatDetectionVendorInt64("43"); got != 43 {
		t.Fatalf("threatDetectionVendorInt64(string) = %d, want 43", got)
	}
	if got := threatDetectionVendorInt64("not-a-number"); got != 0 {
		t.Fatalf("threatDetectionVendorInt64(invalid) = %d, want 0", got)
	}
}

func TestUnitThreatDetectionVendorListPagination(t *testing.T) {
	baseRequest := map[string]interface{}{"RegionId": "cn-hangzhou", "Lang": "en"}

	t.Run("merges pages, de-duplicates and finds a later-page vendor", func(t *testing.T) {
		pages := map[string]struct {
			vendors []map[string]interface{}
			next    string
		}{
			"":        {vendors: []map[string]interface{}{vendorUnitVendor("vd-a", "alpha"), vendorUnitVendor("vd-b", "beta")}, next: "token-1"},
			"token-1": {vendors: []map[string]interface{}{vendorUnitVendor("vd-b", "beta"), vendorUnitVendor("vd-c", "gamma")}},
		}
		client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
			if action != "ListVendors" {
				return 400, `{"Code":"Unexpected","Message":"unexpected action"}`
			}
			page, ok := pages[form.Get("NextToken")]
			if !ok {
				return 400, `{"Code":"Unexpected","Message":"unexpected token"}`
			}
			return 200, vendorUnitListBody(page.vendors, page.next)
		}, nil)

		vendors, err := listThreatDetectionVendors(context.Background(), client, baseRequest, 30*time.Second)
		if err != nil {
			t.Fatalf("listing vendors: %v", err)
		}
		if len(vendors) != 3 {
			t.Fatalf("listed %d vendors, want 3 after de-duplication", len(vendors))
		}
		if got := recorder.count("ListVendors"); got != 2 {
			t.Fatalf("ListVendors calls = %d, want 2", got)
		}
		object, err := DescribeThreatDetectionVendor(context.Background(), client, "vd-c", nil, 30*time.Second)
		if err != nil || object == nil || threatDetectionVendorString(object["VendorName"]) != "gamma" {
			t.Fatalf("later-page vendor = %v, err = %v", object, err)
		}
	})

	t.Run("traversal ends without match", func(t *testing.T) {
		client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
			if form.Get("NextToken") == "" {
				return 200, vendorUnitListBody([]map[string]interface{}{vendorUnitVendor("vd-a", "alpha")}, "token-1")
			}
			return 200, vendorUnitListBody([]map[string]interface{}{vendorUnitVendor("vd-b", "beta")}, "")
		}, nil)
		object, err := DescribeThreatDetectionVendor(context.Background(), client, "vd-missing", nil, 30*time.Second)
		if err != nil || object != nil {
			t.Fatalf("missing vendor = %v, err = %v, want nil, nil", object, err)
		}
		if got := recorder.count("ListVendors"); got != 2 {
			t.Fatalf("ListVendors calls = %d, want 2", got)
		}
	})

	t.Run("repeated NextToken reports non-convergence", func(t *testing.T) {
		client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
			if form.Get("NextToken") == "" {
				return 200, vendorUnitListBody([]map[string]interface{}{vendorUnitVendor("vd-a", "alpha")}, "token-1")
			}
			return 200, vendorUnitListBody([]map[string]interface{}{vendorUnitVendor("vd-b", "beta")}, "token-1")
		}, nil)
		_, err := listThreatDetectionVendors(context.Background(), client, baseRequest, 30*time.Second)
		if err == nil || !strings.Contains(err.Error(), "repeated NextToken") {
			t.Fatalf("repeated token error = %v", err)
		}
		if got := recorder.count("ListVendors"); got != 2 {
			t.Fatalf("ListVendors calls = %d, want 2", got)
		}
	})

	t.Run("pagination page limit reports non-convergence", func(t *testing.T) {
		page := 0
		client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
			page++
			return 200, vendorUnitListBody([]map[string]interface{}{vendorUnitVendor(fmt.Sprintf("vd-%d", page), "name")}, fmt.Sprintf("token-%d", page))
		}, nil)
		_, err := listThreatDetectionVendors(context.Background(), client, baseRequest, 30*time.Second)
		if err == nil || !strings.Contains(err.Error(), "pagination did not converge after 100 pages") {
			t.Fatalf("page limit error = %v", err)
		}
		if got := recorder.count("ListVendors"); got != 100 {
			t.Fatalf("ListVendors calls = %d, want 100", got)
		}
	})

	t.Run("unexpected Vendors type is rejected", func(t *testing.T) {
		client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
			return 200, `{"RequestId":"req-list","Vendors":{"Vendor":[]}}`
		}, nil)
		_, err := listThreatDetectionVendors(context.Background(), client, baseRequest, 30*time.Second)
		if err == nil || !strings.Contains(err.Error(), "unexpected type") {
			t.Fatalf("unexpected Vendors type error = %v", err)
		}
		if got := recorder.count("ListVendors"); got != 1 {
			t.Fatalf("ListVendors calls = %d, want 1", got)
		}
	})

	t.Run("malformed vendor entry is rejected", func(t *testing.T) {
		cases := []struct {
			name string
			body string
			want string
		}{
			{"non-object entry", `{"RequestId":"req-list","Vendors":["vd-a"]}`, "unexpected type"},
			{"entry without VendorId", `{"RequestId":"req-list","Vendors":[{"VendorName":"alpha"}]}`, "without VendorId"},
			{"numeric VendorId", `{"RequestId":"req-list","Vendors":[{"VendorId":123,"VendorName":"alpha"}]}`, "invalid VendorId"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				client, _ := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
					return 200, tc.body
				}, nil)
				_, err := listThreatDetectionVendors(context.Background(), client, baseRequest, 30*time.Second)
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("malformed entry error = %v, want %q", err, tc.want)
				}
			})
		}
	})

	t.Run("absent Vendors field is an empty page", func(t *testing.T) {
		client, _ := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
			return 200, `{"RequestId":"req-list"}`
		}, nil)
		vendors, err := listThreatDetectionVendors(context.Background(), client, baseRequest, 30*time.Second)
		if err != nil || len(vendors) != 0 {
			t.Fatalf("empty page = %v, err = %v", vendors, err)
		}
	})
}

func TestUnitThreatDetectionVendorListHonorsMaxRetryTimeout(t *testing.T) {
	client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
		if action != "ListVendors" {
			return 400, `{"Code":"Unexpected","Message":"unexpected action"}`
		}
		time.Sleep(1500 * time.Millisecond)
		return 200, vendorUnitListBody([]map[string]interface{}{vendorUnitVendor("vd-a", "alpha")}, "")
	}, func(cfg *tfconfig.Config) {
		cfg.MaxRetryTimeout = 1
	})
	start := time.Now()
	_, err := DescribeThreatDetectionVendor(context.Background(), client, "vd-a", nil, 30*time.Second)
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("expected the configured max_retry_timeout to bound the request")
	}
	if elapsed > 4*time.Second {
		t.Fatalf("request took %s, want the one-second max_retry_timeout to bound it", elapsed)
	}
	if got := recorder.count("ListVendors"); got != 1 {
		t.Fatalf("ListVendors calls = %d, want 1", got)
	}
}

func TestUnitThreatDetectionVendorListHandlesTimeout(t *testing.T) {
	client, _ := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
		return 200, vendorUnitListBody([]map[string]interface{}{vendorUnitVendor("vd-a", "alpha")}, "")
	}, nil)
	start := time.Now()
	_, err := listThreatDetectionVendors(context.Background(), client, map[string]interface{}{"RegionId": "cn-hangzhou", "Lang": "en"}, 250*time.Millisecond)
	if err != nil {
		t.Fatalf("fast list failed: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("fast list took %s", elapsed)
	}
}

func TestUnitThreatDetectionVendorRetryOutcomeKeepsCompletedRejection(t *testing.T) {
	throttled := tea.NewSDKError(map[string]interface{}{"statusCode": 429, "code": "Throttling.User", "message": "too many requests"})
	if got := threatDetectionVendorRetryOutcome(context.DeadlineExceeded, throttled, false); got != throttled {
		t.Fatalf("completed throttling rejection was replaced by deadline: %v", got)
	}
	if got := threatDetectionVendorRetryOutcome(fmt.Errorf("wrapped: %w", context.DeadlineExceeded), throttled, false); got != throttled {
		t.Fatalf("wrapped deadline replaced the completed throttling rejection: %v", got)
	}
	if got := threatDetectionVendorRetryOutcome(context.DeadlineExceeded, throttled, true); !errors.Is(got, context.DeadlineExceeded) {
		t.Fatalf("in-flight attempt at the deadline was treated as a completed rejection: %v", got)
	}
	if got := threatDetectionVendorRetryOutcome(context.DeadlineExceeded, nil, false); !errors.Is(got, context.DeadlineExceeded) {
		t.Fatalf("deadline without a completed attempt = %v, want deadline", got)
	}
	other := fmt.Errorf("other failure")
	if got := threatDetectionVendorRetryOutcome(other, throttled, false); got != other {
		t.Fatalf("non-context error was replaced: %v", got)
	}
}

func TestUnitThreatDetectionVendorInFlightAttemptRemainsUnknown(t *testing.T) {
	calls := 0
	var callsMu sync.Mutex
	client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
		if action != "CreateVendor" {
			return 400, `{"Code":"Unexpected","Message":"unexpected action"}`
		}
		callsMu.Lock()
		calls++
		current := calls
		callsMu.Unlock()
		if current > 1 {
			time.Sleep(600 * time.Millisecond)
		}
		return 429, `{"Code":"Throttling.User","Message":"too many requests","RequestId":"req-429"}`
	}, nil)
	policy := helper.RetryPolicy{
		MaxThrottlingRetries: helper.RetryUnlimited,
		InitialBackoff:       50 * time.Millisecond,
		MaxBackoff:           50 * time.Millisecond,
	}
	_, err := retryThreatDetectionVendorRpcPost(context.Background(), client, policy, "CreateVendor", map[string]interface{}{"RegionId": "cn-hangzhou", "Lang": "en", "VendorName": "vendor-x"}, 300*time.Millisecond)
	if !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
		t.Fatalf("attempt in flight at the retry deadline must stay unknown, got %v", err)
	}
	if !threatDetectionVendorCreateOutcomeUnknown(err) {
		t.Fatalf("in-flight deadline outcome was classified as definite: %v", err)
	}
	if got := recorder.count("CreateVendor"); got < 2 {
		t.Fatalf("CreateVendor calls = %d, want a second attempt in flight", got)
	}
}

func TestUnitThreatDetectionVendorBaseRequestCarriesRoleForOnlyWhenSet(t *testing.T) {
	client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
		return 200, vendorUnitListBody(nil, "")
	}, nil)
	role := int64(42)

	if _, err := listThreatDetectionVendors(context.Background(), client, threatDetectionVendorBaseRequest(client, nil), 30*time.Second); err != nil {
		t.Fatalf("listing without role_for: %v", err)
	}
	if _, err := listThreatDetectionVendors(context.Background(), client, threatDetectionVendorBaseRequest(client, &role), 30*time.Second); err != nil {
		t.Fatalf("listing with role_for: %v", err)
	}
	forms := recorder.formsFor("ListVendors")
	if len(forms) != 2 {
		t.Fatalf("ListVendors forms = %d, want 2", len(forms))
	}
	if _, present := forms[0]["RoleFor"]; present {
		t.Fatalf("nil role_for sent RoleFor=%q", forms[0].Get("RoleFor"))
	}
	if got := forms[0].Get("Lang"); got != "en" {
		t.Fatalf("Lang = %q, want en", got)
	}
	if got := forms[1].Get("RoleFor"); got != "42" {
		t.Fatalf("RoleFor = %q, want 42", got)
	}
	if got := forms[1].Get("Lang"); got != "en" {
		t.Fatalf("Lang = %q, want en", got)
	}
}
