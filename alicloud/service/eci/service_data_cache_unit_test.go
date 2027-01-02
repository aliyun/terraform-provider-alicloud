package eci

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnitEciDataCacheOptionsFromRaw(t *testing.T) {
	cases := []struct {
		name    string
		raw     interface{}
		want    map[string]string
		wantErr bool
	}{
		{
			name: "plain json string",
			raw:  `{"url":"https://www.example.com","revision":"main"}`,
			want: map[string]string{"url": "https://www.example.com", "revision": "main"},
		},
		{
			name: "length prefixed keys in json string",
			raw:  `{"#3#url":"https://www.example.com","#10#repoSource":"HuggingFace/Model","#6#repoId":"stabilityai/stable-diffusion-2-1"}`,
			want: map[string]string{"url": "https://www.example.com", "repoSource": "HuggingFace/Model", "repoId": "stabilityai/stable-diffusion-2-1"},
		},
		{
			name: "wrapped data source object",
			raw:  `{"type":"NAS","options":{"server":"nas.example.com","path":"/","vers":"3","options":"nolock,tcp"}}`,
			want: map[string]string{"server": "nas.example.com", "path": "/", "vers": "3", "options": "nolock,tcp"},
		},
		{
			name: "map input with prefixed keys and scalar values",
			raw:  map[string]interface{}{"#10#snapshotId": "s-123", "count": float64(2)},
			want: map[string]string{"snapshotId": "s-123", "count": "2"},
		},
		{
			name: "nil raw",
			raw:  nil,
			want: map[string]string{},
		},
		{
			name:    "invalid json string",
			raw:     "not-json",
			wantErr: true,
		},
		{
			name:    "non-object json string",
			raw:     `["url"]`,
			wantErr: true,
		},
		{
			name:    "unexpected type",
			raw:     []interface{}{"url"},
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := dataCacheOptionsFromRaw(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			for key, wantValue := range tc.want {
				if got[key] != wantValue {
					t.Fatalf("key %q: got %q, want %q", key, got[key], wantValue)
				}
			}
		})
	}
}

func TestUnitEciDataCacheOptionsRequest(t *testing.T) {
	got := dataCacheOptionsRequest(map[string]string{
		"url":    "https://www.example.com",
		"repoId": "stabilityai/stable-diffusion-2-1",
	})
	want := map[string]interface{}{
		"#3#url":    "https://www.example.com",
		"#6#repoId": "stabilityai/stable-diffusion-2-1",
	}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for key, wantValue := range want {
		if got[key] != wantValue {
			t.Fatalf("key %q: got %v, want %v", key, got[key], wantValue)
		}
	}
}

func TestUnitEciDataCacheStripOptionKeyPrefix(t *testing.T) {
	cases := map[string]string{
		"#3#url":         "url",
		"#10#repoSource": "repoSource",
		"url":            "url",
		"#abc#url":       "#abc#url",
		"#3#":            "#3#",
		"#0#":            "",
		"#":              "#",
	}
	for input, want := range cases {
		if got := dataCacheStripOptionKeyPrefix(input); got != want {
			t.Fatalf("dataCacheStripOptionKeyPrefix(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestUnitEciDataCacheObjectByID(t *testing.T) {
	items := []map[string]interface{}{
		{"DataCacheId": "edc-a"},
		{"DataCacheId": "edc-b"},
	}
	if got, ok := dataCacheObjectByID(items, "edc-b"); !ok || dataCacheObjectString(got, "DataCacheId") != "edc-b" {
		t.Fatalf("expected edc-b, got %v ok=%v", got, ok)
	}
	if _, ok := dataCacheObjectByID(items, "edc-missing"); ok {
		t.Fatalf("expected a miss for an unknown id")
	}
	if _, ok := dataCacheObjectByID(items, ""); ok {
		t.Fatalf("expected a miss for an empty id")
	}
}

func TestUnitEciDataCacheListFromResponse(t *testing.T) {
	items, err := dataCacheListFromResponse(map[string]interface{}{})
	if err != nil || len(items) != 0 {
		t.Fatalf("missing DataCaches: got %v, err %v", items, err)
	}
	items, err = dataCacheListFromResponse(map[string]interface{}{
		"DataCaches": []interface{}{map[string]interface{}{"DataCacheId": "edc-a"}},
	})
	if err != nil || len(items) != 1 {
		t.Fatalf("valid DataCaches: got %v, err %v", items, err)
	}
	if _, err := dataCacheListFromResponse(map[string]interface{}{"DataCaches": "invalid"}); err == nil {
		t.Fatalf("expected an error for a non-list DataCaches")
	}
	if _, err := dataCacheListFromResponse(map[string]interface{}{"DataCaches": []interface{}{"invalid"}}); err == nil {
		t.Fatalf("expected an error for a non-object DataCaches item")
	}
}

func TestUnitEciDataCacheListPagination(t *testing.T) {
	original := dataCacheDescribeCall
	defer func() { dataCacheDescribeCall = original }()

	requests := make([]map[string]interface{}, 0, 2)
	dataCacheDescribeCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		copied := make(map[string]interface{}, len(request))
		for key, value := range request {
			copied[key] = value
		}
		requests = append(requests, copied)
		if len(requests) == 1 {
			return map[string]interface{}{
				"DataCaches": []interface{}{map[string]interface{}{"DataCacheId": "edc-a"}},
				"NextToken":  "token-1",
			}, nil
		}
		return map[string]interface{}{
			"DataCaches": []interface{}{map[string]interface{}{"DataCacheId": "edc-b"}},
		}, nil
	}

	items, err := dataCacheList(context.Background(), &client.AliyunClient{RegionId: "cn-hangzhou"}, "test", map[string]interface{}{"Bucket": "b"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 2 || dataCacheObjectString(items[0], "DataCacheId") != "edc-a" || dataCacheObjectString(items[1], "DataCacheId") != "edc-b" {
		t.Fatalf("unexpected items: %v", items)
	}
	if len(requests) != 2 {
		t.Fatalf("expected 2 page requests, got %d", len(requests))
	}
	if requests[0]["Limit"] != dataCacheListPageSize || requests[0]["Bucket"] != "b" || requests[0]["RegionId"] != "cn-hangzhou" {
		t.Fatalf("unexpected first page request: %v", requests[0])
	}
	if _, exists := requests[0]["NextToken"]; exists {
		t.Fatalf("first page must not carry NextToken: %v", requests[0])
	}
	if requests[1]["NextToken"] != "token-1" || requests[1]["Limit"] != dataCacheListPageSize {
		t.Fatalf("unexpected second page request: %v", requests[1])
	}
}

func TestUnitEciDataCacheListRepeatedToken(t *testing.T) {
	original := dataCacheDescribeCall
	defer func() { dataCacheDescribeCall = original }()

	calls := 0
	dataCacheDescribeCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		calls++
		return map[string]interface{}{"NextToken": "token-1"}, nil
	}
	if _, err := dataCacheList(context.Background(), &client.AliyunClient{RegionId: "cn-hangzhou"}, "test", map[string]interface{}{}); err == nil || !strings.Contains(err.Error(), "repeated NextToken") {
		t.Fatalf("expected a repeated NextToken error, got %v", err)
	}
	if calls != 2 {
		t.Fatalf("expected 2 calls before detecting the repeat, got %d", calls)
	}
}

func TestUnitEciDataCacheIsNotFound(t *testing.T) {
	forbiddenWithNotFoundText := &tea.SDKError{
		StatusCode: tea.Int(403),
		Code:       tea.String("Forbidden"),
		Message:    tea.String("related parameter NotFound is not allowed"),
	}
	if dataCacheIsNotFound(forbiddenWithNotFoundText) {
		t.Fatalf("a non-404 error whose message contains NotFound must not be treated as not found")
	}
	sdk404 := &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("NotFound"), Message: tea.String("gone")}
	wrapped404 := errs.WrapErrorf(sdk404, errs.DefaultErrorMsg, "x", "y", errs.AlibabaCloudSdkGoERROR)
	if dataCacheIsNotFound(sdk404) || dataCacheIsNotFound(wrapped404) {
		t.Fatalf("a decodable gateway 404 must be reported as an error, not as an absent data cache")
	}
	responseCode404 := &tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("404"), Message: tea.String("gone")}
	if dataCacheIsNotFound(responseCode404) {
		t.Fatalf("a 2xx response carrying Code 404 must not be treated as absence")
	}
	deleteAbsenceCode := &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("InvalidParameter.NotFound"), Message: tea.String("gone")}
	if dataCacheIsNotFound(deleteAbsenceCode) {
		t.Fatalf("the DeleteDataCache absence code must not classify a Describe 404 as absence")
	}
	providerNotFound := errs.WrapErrorf(errs.NotFoundErr("EciDataCache", "edc-1"), errs.NotFoundMsg, errs.ProviderERROR)
	if !dataCacheIsNotFound(providerNotFound) {
		t.Fatalf("a provider-synthesized NotFound error must be treated as not found")
	}
	if !dataCacheIsNotFound(fmt.Errorf("describing data cache: %w", providerNotFound)) {
		t.Fatalf("a wrapped provider-synthesized NotFound error must remain not found")
	}
	if dataCacheIsNotFound(errs.Error("boom")) || dataCacheIsNotFound(nil) {
		t.Fatalf("an unrelated error must not be treated as not found")
	}
}

func TestUnitEciDataCacheDeleteUsesContractAbsence(t *testing.T) {
	originalDescribe := dataCacheDescribeCall
	originalDelete := dataCacheDeleteCall
	defer func() {
		dataCacheDescribeCall = originalDescribe
		dataCacheDeleteCall = originalDelete
	}()

	c := &client.AliyunClient{RegionId: "cn-hangzhou"}
	deleteCalls := 0
	dataCacheDeleteCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		deleteCalls++
		return map[string]interface{}{}, nil
	}
	gateway404 := &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("NotFound"), Message: tea.String("gateway gone")}
	dataCacheDescribeCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		return nil, gateway404
	}
	if err := dataCacheDelete(context.Background(), c, "test", "edc-1", c.RegionId, "", ""); err == nil || !strings.Contains(err.Error(), "gateway gone") {
		t.Fatalf("a gateway 404 during the delete pre-describe must fail: %v", err)
	}
	if deleteCalls != 0 {
		t.Fatalf("a gateway 404 must fail instead of reporting a completed delete, got %d delete calls", deleteCalls)
	}

	dataCacheDescribeCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		return map[string]interface{}{"DataCaches": []interface{}{}}, nil
	}
	if err := dataCacheDelete(context.Background(), c, "test", "edc-1", c.RegionId, "", ""); err != nil {
		t.Fatalf("a successful empty Describe must remain a completed delete pre-check: %v", err)
	}
	if deleteCalls != 0 {
		t.Fatalf("an absent data cache must not send DeleteDataCache, got %d delete calls", deleteCalls)
	}

	responseCode404 := &tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("404"), Message: tea.String("gone")}
	dataCacheDescribeCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		return map[string]interface{}{"DataCaches": []interface{}{map[string]interface{}{"DataCacheId": "edc-1"}}}, nil
	}
	dataCacheDeleteCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		deleteCalls++
		return nil, responseCode404
	}
	if err := dataCacheDelete(context.Background(), c, "test", "edc-1", c.RegionId, "bucket-a", "/eci/a"); err == nil {
		t.Fatalf("a 2xx Code 404 DeleteDataCache response must not be reported as a completed delete")
	}
	if deleteCalls != 1 {
		t.Fatalf("expected one DeleteDataCache call, got %d", deleteCalls)
	}

	deleteAbsence := errs.WrapErrorf(
		&tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("InvalidParameter.NotFound"), Message: tea.String("data cache not found")},
		errs.DefaultErrorMsg, "test", "DeleteDataCache", errs.AlibabaCloudSdkGoERROR)
	dataCacheDeleteCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		deleteCalls++
		return nil, deleteAbsence
	}
	if err := dataCacheDelete(context.Background(), c, "test", "edc-1", c.RegionId, "bucket-a", "/eci/a"); err != nil {
		t.Fatalf("the DeleteDataCache absence code must make delete idempotent: %v", err)
	}
	if deleteCalls != 2 {
		t.Fatalf("expected the second DeleteDataCache call, got %d", deleteCalls)
	}

	otherNotFound := errs.WrapErrorf(
		&tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("NotFound"), Message: tea.String("gateway gone")},
		errs.DefaultErrorMsg, "test", "DeleteDataCache", errs.AlibabaCloudSdkGoERROR)
	dataCacheDeleteCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		deleteCalls++
		return nil, otherNotFound
	}
	if err := dataCacheDelete(context.Background(), c, "test", "edc-1", c.RegionId, "bucket-a", "/eci/a"); err == nil {
		t.Fatalf("a 404 with another code must still fail the delete")
	}
}

func TestUnitEciDataCachePathAlreadyUsed(t *testing.T) {
	conflict := &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InvalidParameter"), Message: tea.String("The specified Path is not valid for path already used")}
	if !dataCachePathAlreadyUsed(conflict) {
		t.Fatalf("the exact path-release conflict must be retryable")
	}
	wrapped := errs.WrapErrorf(conflict, errs.DefaultErrorMsg, "test", "CreateDataCache", errs.AlibabaCloudSdkGoERROR)
	if !dataCachePathAlreadyUsed(wrapped) {
		t.Fatalf("the wrapped path-release conflict must remain retryable")
	}
	for _, err := range []error{
		&tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InvalidParameter"), Message: tea.String("path is invalid")},
		&tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("IncorrectStatus"), Message: tea.String("path already used")},
		&tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("Forbidden"), Message: tea.String("path already used")},
	} {
		if dataCachePathAlreadyUsed(err) {
			t.Fatalf("an unrelated error must not become retryable: %v", err)
		}
	}
	request := map[string]interface{}{"DataSource": map[string]interface{}{
		"Options": map[string]interface{}{"#11#accessToken": "path already used"},
	}}
	redacted := dataCacheRedactRPCError(&tea.SDKError{
		StatusCode: tea.Int(400), Code: tea.String("InvalidParameter"), Message: tea.String("path already used"),
		Data: tea.String(`accessToken=path already used`),
	}, request)
	if !dataCachePathAlreadyUsed(redacted) {
		t.Fatalf("redaction must preserve the exact path-release retry classification: %v", redacted)
	}
	if strings.Contains(redacted.Error(), "accessToken=path already used") {
		t.Fatalf("redacted path conflict retained the credential echo: %v", redacted)
	}
}

func TestUnitEciDataCacheCreateRejectsWriteConflictRetries(t *testing.T) {
	for _, code := range []string{"IncorrectStatus", "OperationConflict"} {
		t.Run(code, func(t *testing.T) {
			calls := 0
			c := dataCacheUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if err := r.ParseForm(); err != nil {
					t.Errorf("parsing CreateDataCache form: %v", err)
				}
				if r.Form.Get("ClientToken") != "token-a" {
					t.Errorf("CreateDataCache changed ClientToken: %q", r.Form.Get("ClientToken"))
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprintf(w, `{"Code":%q,"Message":"definite conflict","RequestId":"req-unit"}`, code)
			})
			_, err := dataCacheCreateCall(context.Background(), c, "test", map[string]interface{}{"ClientToken": "token-a"})
			if err == nil || calls != 1 {
				t.Fatalf("%s must not be replayed: calls=%d err=%v", code, calls, err)
			}
		})
	}
}

func TestUnitEciDataCacheCreatePathRetrySurvivesRedaction(t *testing.T) {
	calls := 0
	c := dataCacheUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing CreateDataCache form: %v", err)
		}
		if r.Form.Get("ClientToken") != "token-a" {
			t.Errorf("CreateDataCache changed ClientToken: %q", r.Form.Get("ClientToken"))
		}
		w.Header().Set("Content-Type", "application/json")
		if calls == 1 {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"Code":"InvalidParameter","Message":"path already used","Data":"accessToken=path already used","RequestId":"req-unit"}`)
			return
		}
		fmt.Fprint(w, `{"DataCacheId":"edc-recovered","RequestId":"req-unit"}`)
	})
	response, err := dataCacheCreateCall(context.Background(), c, "test", map[string]interface{}{
		"ClientToken": "token-a",
		"DataSource":  map[string]interface{}{"Options": map[string]interface{}{"#11#accessToken": "path already used"}},
	})
	if err != nil || calls != 2 || fmt.Sprint(response["DataCacheId"]) != "edc-recovered" {
		t.Fatalf("exact path conflict must survive redaction and replay once: calls=%d response=%v err=%v", calls, response, err)
	}
}

func TestUnitEciDataCacheLoaderLookupRetriesTransientError(t *testing.T) {
	calls := 0
	c := dataCacheUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		if calls == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"Code":"InternalError","Message":"boom","RequestId":"req-unit"}`)
			return
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing DescribeContainerGroups form: %v", err)
		}
		if got := r.Form.Get("ContainerGroupIds"); got != `["eci-loader"]` {
			t.Errorf("DescribeContainerGroups ContainerGroupIds=%q", got)
		}
		fmt.Fprint(w, `{"ContainerGroups":[{"ContainerGroupId":"eci-loader","SecurityGroupId":"sg-loader","VSwitchId":"vsw-loader"}],"RequestId":"req-unit"}`)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	securityGroup, vswitch, err := dataCacheBackfillLoaderNetworkIdentity(ctx, c, "eci-loader", types.StringNull(), types.StringNull())
	if err != nil || calls != 2 || securityGroup.ValueString() != "sg-loader" || vswitch.ValueString() != "vsw-loader" {
		t.Fatalf("a transient 5xx must be retried under the read policy: calls=%d sg=%v vsw=%v err=%v", calls, securityGroup, vswitch, err)
	}
}

func TestUnitEciDataCacheLoaderLookupSurfacesErrors(t *testing.T) {
	for _, test := range []struct {
		name       string
		status     int
		body       string
		deadline   time.Duration
		wantSingle bool
	}{
		{name: "access denied", status: http.StatusForbidden, body: `{"Code":"AccessDenied","Message":"denied","RequestId":"req-unit"}`, wantSingle: true},
		{name: "server error", status: http.StatusInternalServerError, body: `{"Code":"InternalError","Message":"boom","RequestId":"req-unit"}`, deadline: 500 * time.Millisecond},
		{name: "throttling", status: http.StatusBadRequest, body: `{"Code":"Throttling","Message":"rate limited","RequestId":"req-unit"}`, deadline: 500 * time.Millisecond},
		{name: "unexpected container groups type", status: http.StatusOK, body: `{"ContainerGroups":"unexpected","RequestId":"req-unit"}`, wantSingle: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			calls := 0
			c := dataCacheUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(test.status)
				fmt.Fprint(w, test.body)
			})
			ctx := context.Background()
			if test.deadline > 0 {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, test.deadline)
				defer cancel()
			}
			securityGroup, vswitch, err := dataCacheBackfillLoaderNetworkIdentity(ctx, c, "eci-loader", types.StringNull(), types.StringNull())
			if err == nil {
				t.Fatalf("a loader lookup failure must surface, got sg=%v vsw=%v", securityGroup, vswitch)
			}
			if calls == 0 || (test.wantSingle && calls != 1) {
				t.Fatalf("unexpected DescribeContainerGroups call count: %d", calls)
			}
			if !securityGroup.IsNull() || !vswitch.IsNull() {
				t.Fatalf("a failed loader lookup must leave the fields untouched: sg=%v vsw=%v", securityGroup, vswitch)
			}
		})
	}
}

func TestUnitEciDataCacheRpcAttemptErrorKeepsSentAttemptsUncertain(t *testing.T) {
	if err := dataCacheRpcAttemptError(context.Background(), false); err != nil {
		t.Fatalf("a live context must allow the attempt: %v", err)
	}
	if err := dataCacheRpcAttemptError(context.Background(), true); err != nil {
		t.Fatalf("a live context must allow the next attempt: %v", err)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	notSent := dataCacheRpcAttemptError(canceled, false)
	if !errors.Is(notSent, client.ErrRpcRequestNotSent) {
		t.Fatalf("an expired context before any attempt must report the request as not sent: %v", notSent)
	}
	if dataCacheCreateOutcomeUncertain(notSent) {
		t.Fatalf("a request that was never sent must not trigger recovery replay: %v", notSent)
	}
	expiredAfterSend := dataCacheRpcAttemptError(canceled, true)
	if errors.Is(expiredAfterSend, client.ErrRpcRequestNotSent) {
		t.Fatalf("a retry that could not start after a sent attempt must not be classified as not sent: %v", expiredAfterSend)
	}
	if !errors.Is(expiredAfterSend, context.Canceled) || !dataCacheCreateOutcomeUncertain(expiredAfterSend) {
		t.Fatalf("an attempt that was already sent must keep the context outcome for recovery: %v", expiredAfterSend)
	}
	deadline, deadlineCancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer deadlineCancel()
	expiredAfterDeadline := dataCacheRpcAttemptError(deadline, true)
	if errors.Is(expiredAfterDeadline, client.ErrRpcRequestNotSent) || !errors.Is(expiredAfterDeadline, context.DeadlineExceeded) || !dataCacheCreateOutcomeUncertain(expiredAfterDeadline) {
		t.Fatalf("a deadline after a sent attempt must stay uncertain and replayable: %v", expiredAfterDeadline)
	}
	wrapped := errs.WrapErrorf(expiredAfterDeadline, errs.DefaultErrorMsg, "test", "CreateDataCache", errs.AlibabaCloudSdkGoERROR)
	if !dataCacheCreateOutcomeUncertain(wrapped) {
		t.Fatalf("the provider-wrapped outcome must still trigger same-token recovery: %v", wrapped)
	}
	sentinel := fmt.Errorf("%w: %w", client.ErrRpcRequestNotSent, context.DeadlineExceeded)
	if got := dataCacheRpcRetryOutcome(sentinel, context.DeadlineExceeded, true); !errors.Is(got, context.DeadlineExceeded) || errors.Is(got, client.ErrRpcRequestNotSent) {
		t.Fatalf("a not-sent sentinel after a sent attempt must keep the context outcome: %v", got)
	}
	if got := errs.WrapErrorf(sentinel, errs.DefaultErrorMsg, "test", "CreateDataCache", errs.AlibabaCloudSdkGoERROR); !dataCacheErrorIsNotSent(got) {
		t.Fatalf("a provider-wrapped sentinel must stay detectable: %v", got)
	}
	if got := dataCacheRpcRetryOutcome(sentinel, nil, true); !errors.Is(got, client.ErrRpcRequestNotSent) {
		t.Fatalf("without a context outcome the sentinel must be preserved: %v", got)
	}
	if got := dataCacheRpcRetryOutcome(sentinel, context.DeadlineExceeded, false); !errors.Is(got, client.ErrRpcRequestNotSent) {
		t.Fatalf("a request that was never sent must stay not sent even when the context ended: %v", got)
	}
	if got := dataCacheRpcRetryOutcome(errors.New("terminal rejection"), context.DeadlineExceeded, true); got == nil || got.Error() != "terminal rejection" {
		t.Fatalf("an unrelated failure must not be rewritten: %v", got)
	}
}

func dataCacheUnitTestClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	c, err := client.NewClient(&clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("eci", endpoint)
	return c
}

func TestUnitEciDataCacheRefreshNotFound(t *testing.T) {
	original := dataCacheDescribeCall
	defer func() { dataCacheDescribeCall = original }()
	dataCacheDescribeCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		return map[string]interface{}{}, nil
	}
	c := &client.AliyunClient{RegionId: "cn-hangzhou"}

	result, state, err := dataCacheStateRefreshFunc(context.Background(), c, "test", "edc-missing", nil, dataCacheNotFoundPending, time.Now().Add(time.Minute))()
	if err != nil || result == nil || state != "Creating" {
		t.Fatalf("create wait must poll during the NotFound grace period, got result=%v state=%q err=%v", result, state, err)
	}
	result, state, err = dataCacheStateRefreshFunc(context.Background(), c, "test", "edc-missing", nil, dataCacheNotFoundPending, time.Now().Add(-time.Minute))()
	if err == nil || result != nil || !strings.Contains(err.Error(), "create visibility grace ended") {
		t.Fatalf("create wait must end when the NotFound grace expires, got result=%v state=%q err=%v", result, state, err)
	}
	result, state, err = dataCacheStateRefreshFunc(context.Background(), c, "test", "edc-missing", nil, dataCacheNotFoundGone, time.Time{})()
	if err != nil || result != nil || state != "" {
		t.Fatalf("delete wait must treat NotFound as gone, got result=%v state=%q err=%v", result, state, err)
	}

	dataCacheDescribeCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		return nil, &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("NotFound"), Message: tea.String("gateway gone")}
	}
	result, state, err = dataCacheStateRefreshFunc(context.Background(), c, "test", "edc-missing", nil, dataCacheNotFoundGone, time.Time{})()
	if err == nil || result != nil || state != "" {
		t.Fatalf("a gateway 404 must fail the delete wait instead of reporting absence: result=%v state=%q err=%v", result, state, err)
	}
	result, state, err = dataCacheStateRefreshFunc(context.Background(), c, "test", "edc-missing", nil, dataCacheNotFoundPending, time.Now().Add(time.Minute))()
	if err == nil || result != nil || state != "" {
		t.Fatalf("a gateway 404 must fail the create wait instead of polling the visibility grace: result=%v state=%q err=%v", result, state, err)
	}
}

func TestUnitEciDataCacheUpdateRefresh(t *testing.T) {
	original := dataCacheDescribeCall
	defer func() { dataCacheDescribeCall = original }()
	prior := dataCacheResourceModel{
		Size:             types.Int64Value(20),
		DataSource:       testUnitDataCacheDataSourceList(map[string]string{"url": "https://old.example.com", "accessToken": "old-secret"}),
		ContainerGroupId: types.StringValue("eci-old"),
	}
	plan := dataCacheResourceModel{
		Size:             types.Int64Value(30),
		DataSource:       testUnitDataCacheDataSourceList(map[string]string{"url": "https://new.example.com", "accessToken": "new-secret"}),
		ContainerGroupId: types.StringValue("eci-old"),
	}
	c := &client.AliyunClient{RegionId: "cn-hangzhou"}
	responses := []map[string]interface{}{
		{"Status": "UpdateFailed", "Size": 20, "ContainerGroupId": "eci-old", "DataSource": map[string]interface{}{"Type": "URL", "Options": `{"url":"https://old.example.com","accessToken":"******"}`}},
		{"Status": "Available", "Size": 20, "ContainerGroupId": "eci-old", "DataSource": map[string]interface{}{"Type": "URL", "Options": `{"url":"https://old.example.com","accessToken":"******"}`}},
		{"Status": "Available", "Size": 30, "ContainerGroupId": "eci-new", "DataSource": map[string]interface{}{"Type": "URL", "Options": `{"url":"https://new.example.com","accessToken":"******"}`}},
	}
	calls := 0
	dataCacheDescribeCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		response := responses[calls]
		calls++
		return map[string]interface{}{"DataCaches": []interface{}{map[string]interface{}{
			"DataCacheId":      "edc-1",
			"Status":           response["Status"],
			"Size":             response["Size"],
			"ContainerGroupId": response["ContainerGroupId"],
			"DataSource":       response["DataSource"],
		}}}, nil
	}
	refresh := dataCacheUpdateStateRefreshFunc(context.Background(), c, "test", "edc-1", plan, prior, time.Now().Add(time.Minute))
	for index, wantState := range []string{"Updating", "Updating", "Available"} {
		_, state, err := refresh()
		if err != nil || state != wantState {
			t.Fatalf("update refresh %d: state=%q err=%v, want %q", index, state, err, wantState)
		}
	}

	dataCacheDescribeCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		return map[string]interface{}{"DataCaches": []interface{}{map[string]interface{}{"DataCacheId": "edc-1", "Status": "UpdateFailed"}}}, nil
	}
	refresh = dataCacheUpdateStateRefreshFunc(context.Background(), c, "test", "edc-1", plan, prior, time.Now().Add(-time.Minute))
	if _, _, err := refresh(); err == nil || !strings.Contains(err.Error(), "UpdateFailed") {
		t.Fatalf("an UpdateFailed state beyond the transition grace must fail: %v", err)
	}

	dataCacheDescribeCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		return map[string]interface{}{}, nil
	}
	refresh = dataCacheUpdateStateRefreshFunc(context.Background(), c, "test", "edc-1", plan, prior, time.Now().Add(time.Minute))
	if _, _, err := refresh(); err == nil || !dataCacheIsNotFound(err) {
		t.Fatalf("update NotFound must return immediately: %v", err)
	}

	dataCacheDescribeCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		return map[string]interface{}{"DataCaches": []interface{}{map[string]interface{}{"DataCacheId": "edc-1", "Status": "Failed"}}}, nil
	}
	if _, _, err := refresh(); err == nil || !strings.Contains(err.Error(), "Failed") {
		t.Fatalf("a real Failed status must remain terminal: %v", err)
	}
}

func TestUnitEciDataCacheUpdateUnobservableChanges(t *testing.T) {
	original := dataCacheDescribeCall
	defer func() { dataCacheDescribeCall = original }()
	cases := []struct {
		name             string
		plan             dataCacheResourceModel
		prior            dataCacheResourceModel
		dataSource       interface{}
		containerGroupId string
		statuses         []string
	}{
		{
			name:             "masked secret change can complete synchronously",
			plan:             dataCacheResourceModel{DataSource: testUnitDataCacheDataSourceList(map[string]string{"url": "https://www.example.com", "accessToken": "new-secret"}), ContainerGroupId: types.StringValue("eci-old")},
			prior:            dataCacheResourceModel{DataSource: testUnitDataCacheDataSourceList(map[string]string{"url": "https://www.example.com", "accessToken": "old-secret"}), ContainerGroupId: types.StringValue("eci-old")},
			dataSource:       map[string]interface{}{"Type": "URL", "Options": `{"url":"https://www.example.com","accessToken":"******"}`},
			containerGroupId: "eci-new",
			statuses:         []string{"Available"},
		},
		{
			name:             "omitted planned option can complete synchronously",
			plan:             dataCacheResourceModel{DataSource: testUnitDataCacheDataSourceList(map[string]string{"url": "https://new.example.com"}), ContainerGroupId: types.StringValue("eci-old")},
			prior:            dataCacheResourceModel{DataSource: testUnitDataCacheDataSourceList(map[string]string{"url": "https://old.example.com"}), ContainerGroupId: types.StringValue("eci-old")},
			dataSource:       map[string]interface{}{"Type": "URL", "Options": `{}`},
			containerGroupId: "eci-new",
			statuses:         []string{"Available"},
		},
		{
			name:             "equivalent mount path can complete synchronously",
			plan:             dataCacheResourceModel{DataSource: testUnitDataCacheDataSourceListWithType("OSS", map[string]string{"path": "two/"}), ContainerGroupId: types.StringValue("eci-old")},
			prior:            dataCacheResourceModel{DataSource: testUnitDataCacheDataSourceListWithType("OSS", map[string]string{"path": "one/"}), ContainerGroupId: types.StringValue("eci-old")},
			dataSource:       map[string]interface{}{"Type": "OSS", "Options": `{"path":"two"}`},
			containerGroupId: "eci-new",
			statuses:         []string{"Available"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			dataCacheDescribeCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
				object := map[string]interface{}{"DataCacheId": "edc-1", "Status": tc.statuses[calls]}
				if tc.dataSource != nil {
					object["DataSource"] = tc.dataSource
				}
				if tc.containerGroupId != "" {
					object["ContainerGroupId"] = tc.containerGroupId
				}
				calls++
				return map[string]interface{}{"DataCaches": []interface{}{object}}, nil
			}
			refresh := dataCacheUpdateStateRefreshFunc(context.Background(), &client.AliyunClient{RegionId: "cn-hangzhou"}, "test", "edc-1", tc.plan, tc.prior, time.Now().Add(time.Minute))
			for index, status := range tc.statuses {
				want := status
				if status == "UpdateFailed" {
					want = "Updating"
				}
				_, state, err := refresh()
				if err != nil || state != want {
					t.Fatalf("refresh %d: state=%q err=%v, want %q", index, state, err, want)
				}
			}
		})
	}
}

func TestUnitEciDataCacheUpdateObservedUsesContractCompletion(t *testing.T) {
	for _, tc := range []struct {
		name  string
		plan  dataCacheResourceModel
		prior dataCacheResourceModel
	}{
		{
			name:  "security group change",
			plan:  dataCacheResourceModel{SecurityGroupId: types.StringValue("sg-new")},
			prior: dataCacheResourceModel{SecurityGroupId: types.StringValue("sg-old"), ContainerGroupId: types.StringValue("eci-old")},
		},
		{
			name:  "vswitch change",
			plan:  dataCacheResourceModel{VSwitchId: types.StringValue("vsw-new")},
			prior: dataCacheResourceModel{VSwitchId: types.StringValue("vsw-old"), ContainerGroupId: types.StringValue("eci-old")},
		},
		{
			name:  "eip change",
			plan:  dataCacheResourceModel{EipInstanceId: types.StringValue("eip-new")},
			prior: dataCacheResourceModel{EipInstanceId: types.StringValue("eip-old"), ContainerGroupId: types.StringValue("eci-old")},
		},
		{
			name:  "retention change",
			plan:  dataCacheResourceModel{RetentionDays: types.Int64Value(10)},
			prior: dataCacheResourceModel{RetentionDays: types.Int64Value(7), ExpireDateTime: types.StringValue("2026-01-08T00:00:00Z"), ContainerGroupId: types.StringValue("eci-old")},
		},
		{
			name:  "reconfigured equal write-only fields after import",
			plan:  dataCacheResourceModel{RetentionDays: types.Int64Value(7), SecurityGroupId: types.StringValue("sg-a"), VSwitchId: types.StringValue("vsw-a"), EipInstanceId: types.StringValue("eip-a")},
			prior: dataCacheResourceModel{RetentionDays: types.Int64Null(), SecurityGroupId: types.StringNull(), VSwitchId: types.StringNull(), EipInstanceId: types.StringNull(), ContainerGroupId: types.StringValue("eci-old"), ExpireDateTime: types.StringValue("2026-01-08T00:00:00Z")},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			object := map[string]interface{}{"ContainerGroupId": "eci-old", "ExpireDateTime": "2026-01-08T00:00:00Z"}
			observed, err := dataCacheUpdateObserved(context.Background(), object, tc.plan, tc.prior)
			if err != nil || !observed {
				t.Fatalf("an available update without loader or expiration side effects must complete: observed=%t err=%v", observed, err)
			}
		})
	}
}

func TestUnitEciDataCacheUpdateObservedRequiresContractObservableFields(t *testing.T) {
	for _, tc := range []struct {
		name      string
		plan      dataCacheResourceModel
		prior     dataCacheResourceModel
		stale     map[string]interface{}
		refreshed map[string]interface{}
	}{
		{
			name:      "name",
			plan:      dataCacheResourceModel{Name: types.StringValue("new-name")},
			prior:     dataCacheResourceModel{Name: types.StringValue("old-name"), ContainerGroupId: types.StringValue("eci-old")},
			stale:     map[string]interface{}{"Name": "old-name", "ContainerGroupId": "eci-new"},
			refreshed: map[string]interface{}{"Name": "new-name", "ContainerGroupId": "eci-new"},
		},
		{
			name:      "bucket",
			plan:      dataCacheResourceModel{Bucket: types.StringValue("new-bucket")},
			prior:     dataCacheResourceModel{Bucket: types.StringValue("old-bucket"), ContainerGroupId: types.StringValue("eci-old")},
			stale:     map[string]interface{}{"Bucket": "old-bucket", "ContainerGroupId": "eci-new"},
			refreshed: map[string]interface{}{"Bucket": "new-bucket", "ContainerGroupId": "eci-new"},
		},
		{
			name:      "size",
			plan:      dataCacheResourceModel{Size: types.Int64Value(30)},
			prior:     dataCacheResourceModel{Size: types.Int64Value(20), ContainerGroupId: types.StringValue("eci-old")},
			stale:     map[string]interface{}{"Size": 20, "ContainerGroupId": "eci-new"},
			refreshed: map[string]interface{}{"Size": 30, "ContainerGroupId": "eci-new"},
		},
		{
			name: "data source",
			plan: dataCacheResourceModel{DataSource: testUnitDataCacheDataSourceList(map[string]string{"url": "https://new.example.com"})},
			prior: dataCacheResourceModel{
				DataSource:       testUnitDataCacheDataSourceList(map[string]string{"url": "https://old.example.com"}),
				ContainerGroupId: types.StringValue("eci-old"),
			},
			stale:     map[string]interface{}{"ContainerGroupId": "eci-new", "DataSource": map[string]interface{}{"Type": "URL", "Options": `{"url":"https://old.example.com"}`}},
			refreshed: map[string]interface{}{"ContainerGroupId": "eci-new", "DataSource": map[string]interface{}{"Type": "URL", "Options": `{"url":"https://new.example.com"}`}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			observed, err := dataCacheUpdateObserved(context.Background(), tc.stale, tc.plan, tc.prior)
			if err != nil || observed {
				t.Fatalf("a stale observable field must leave the update pending: observed=%t err=%v", observed, err)
			}
			observed, err = dataCacheUpdateObserved(context.Background(), tc.refreshed, tc.plan, tc.prior)
			if err != nil || !observed {
				t.Fatalf("reflecting the planned observable field must complete the update: observed=%t err=%v", observed, err)
			}
		})
	}
}

func TestUnitEciDataCacheUpdateObservedAcceptsMaskedDataSourceWithoutLoader(t *testing.T) {
	prior := dataCacheResourceModel{
		DataSource:       testUnitDataCacheDataSourceList(map[string]string{"url": "https://www.example.com", "accessToken": "old-secret"}),
		ContainerGroupId: types.StringValue("eci-old"),
	}
	plan := dataCacheResourceModel{
		DataSource:       testUnitDataCacheDataSourceList(map[string]string{"url": "https://www.example.com", "accessToken": "new-secret"}),
		ContainerGroupId: types.StringValue("eci-old"),
	}
	object := map[string]interface{}{
		"ContainerGroupId": "eci-old",
		"DataSource":       map[string]interface{}{"Type": "URL", "Options": `{"url":"https://www.example.com","accessToken":"******"}`},
	}
	observed, err := dataCacheUpdateObserved(context.Background(), object, plan, prior)
	if err != nil || !observed {
		t.Fatalf("an unchanged loader with a masked credential update must complete: observed=%t err=%v", observed, err)
	}
	object["ContainerGroupId"] = "eci-new"
	observed, err = dataCacheUpdateObserved(context.Background(), object, plan, prior)
	if err != nil || !observed {
		t.Fatalf("a replaced loader must not be required for completion: observed=%t err=%v", observed, err)
	}
}

func TestUnitEciDataCacheUpdateObservedAcceptsNormalizedDataSourceType(t *testing.T) {
	prior := dataCacheResourceModel{
		DataSource: testUnitDataCacheDataSourceListWithType("URL", map[string]string{"url": "https://old.example.com"}),
	}
	plan := dataCacheResourceModel{
		DataSource: testUnitDataCacheDataSourceListWithType("url", map[string]string{"url": "https://new.example.com"}),
	}
	object := map[string]interface{}{
		"ContainerGroupId": "eci-old",
		"DataSource":       map[string]interface{}{"Type": "URL", "Options": `{"url":"https://new.example.com"}`},
	}
	observed, err := dataCacheUpdateObserved(context.Background(), object, plan, prior)
	if err != nil || !observed {
		t.Fatalf("a normalized data source type with the applied option must complete the update: observed=%t err=%v", observed, err)
	}
	object["DataSource"] = map[string]interface{}{"Type": "NAS", "Options": `{"url":"https://new.example.com"}`}
	observed, err = dataCacheUpdateObserved(context.Background(), object, plan, prior)
	if err != nil || observed {
		t.Fatalf("a genuinely different data source type must keep the update pending: observed=%t err=%v", observed, err)
	}
	object["DataSource"] = map[string]interface{}{"Type": "URL", "Options": `{"url":"https://old.example.com"}`}
	observed, err = dataCacheUpdateObserved(context.Background(), object, plan, prior)
	if err != nil || observed {
		t.Fatalf("a genuinely different data source option must keep the update pending: observed=%t err=%v", observed, err)
	}
}

func TestUnitEciDataCacheEquivalentOSSSourceDoesNotRequireLoader(t *testing.T) {
	plan := dataCacheResourceModel{
		Size: types.Int64Value(30), DataSource: testUnitDataCacheDataSourceListWithType("OSS", map[string]string{"path": "one/"}),
	}
	prior := dataCacheResourceModel{
		Size: types.Int64Value(20), DataSource: testUnitDataCacheDataSourceListWithType("OSS", map[string]string{"path": "/one/"}), ContainerGroupId: types.StringValue("eci-current"),
	}
	observed, err := dataCacheUpdateObserved(context.Background(), map[string]interface{}{"Size": 30, "ContainerGroupId": "eci-current"}, plan, prior)
	if err != nil || !observed {
		t.Fatalf("an unrelated size update must not wait for a no-op OSS source rewrite: observed=%t err=%v", observed, err)
	}
}

func TestUnitEciDataCacheRPCErrorRedactsDataSourceOptions(t *testing.T) {
	token := "token/with secret"
	freeForm := "free\"secret"
	request := map[string]interface{}{"DataSource": map[string]interface{}{
		"Type": "URL",
		"Options": map[string]interface{}{
			"#11#accessToken": token,
			"#3#url":          "https://unit-user:unit-password@example.com/model",
			"#4#note":         freeForm,
		},
	}}
	message := fmt.Sprintf("token=%s encoded=%s note=free\\\"secret url=https://unit-user:unit-password@example.com/model", token, url.QueryEscape(token))
	sdkErr := &tea.SDKError{Code: tea.String("InvalidParameter"), StatusCode: tea.Int(400), Message: tea.String(message), Data: tea.String(message)}
	redacted := dataCacheRedactRPCError(sdkErr, request)
	for _, secret := range []string{token, url.QueryEscape(token), freeForm, `free\"secret`, "unit-user", "unit-password"} {
		if strings.Contains(redacted.Error(), secret) {
			t.Fatalf("RPC error retained DataSource secret %q: %v", secret, redacted)
		}
	}
	var classified *tea.SDKError
	if !errors.As(redacted, &classified) || tea.StringValue(classified.Code) != "InvalidParameter" {
		t.Fatalf("redaction must preserve SDK error classification: %T %v", redacted, redacted)
	}
	for _, tc := range []struct {
		payload string
		secret  string
	}{
		{payload: `{"DataSource":{"Options":"{\"akSecret\":\"old-secret\"}"}}`, secret: "old-secret"},
		{payload: `{"akSecret":"old-secret"}`, secret: "old-secret"},
		{payload: `accessToken='secret'`, secret: "secret"},
		{payload: `{"accessToken":"abc&def"}`, secret: "abc&def"},
	} {
		structural := dataCacheRedactRPCError(&tea.SDKError{Code: tea.String("InvalidParameter"), StatusCode: tea.Int(400), Data: tea.String(tc.payload)}, map[string]interface{}{"RegionId": "cn-hangzhou"})
		if strings.Contains(structural.Error(), tc.secret) {
			t.Fatalf("error without request DataSource values retained a credential: %v", structural)
		}
	}
	wrapped := dataCacheRedactRPCError(fmt.Errorf("note=free\"secret: %w", context.DeadlineExceeded), request)
	if !errors.Is(wrapped, context.DeadlineExceeded) || strings.Contains(wrapped.Error(), freeForm) {
		t.Fatalf("generic redaction must preserve the cause without retaining secrets: %v", wrapped)
	}
}

func TestUnitEciDataCacheDebugLogRedactsDataSourceOptions(t *testing.T) {
	var buffer bytes.Buffer
	previousWriter := log.Writer()
	log.SetOutput(&buffer)
	t.Cleanup(func() { log.SetOutput(previousWriter) })
	t.Setenv("DEBUG", "terraform")

	response := map[string]interface{}{
		"RequestId": "req-unit",
		"DataCaches": []interface{}{
			map[string]interface{}{
				"DataCacheId": "edc-json",
				"DataSource": map[string]interface{}{
					"Type":    "URL",
					"Options": `{"url":"https://unit-user:unit-password@example.com/model","accessToken":"token-secret","note":"free-form-secret"}`,
				},
			},
			map[string]interface{}{
				"DataCacheId": "edc-map",
				"DataSource": map[string]interface{}{
					"Type":    "URL",
					"Options": map[string]interface{}{"#3#url": "https://map-user:map-password@example.com"},
				},
			},
			map[string]interface{}{
				"DataCacheId": "edc-invalid",
				"DataSource":  map[string]interface{}{"Options": "unterminated-secret"},
			},
		},
	}
	request := map[string]interface{}{
		"DataCacheId": "edc-json",
		"DataSource": map[string]interface{}{
			"Type": "URL",
			"Options": map[string]interface{}{
				"#3#url": "https://request-user:request-password@example.com",
				"note":   "request-secret",
			},
		},
	}
	dataCacheAddDebug("DescribeDataCaches", response, request)

	output := buffer.String()
	for _, secret := range []string{
		"unit-user", "unit-password", "token-secret", "free-form-secret",
		"map-user", "map-password", "unterminated-secret",
		"request-user", "request-password", "request-secret",
	} {
		if strings.Contains(output, secret) {
			t.Fatalf("the debug log leaked %q", secret)
		}
	}
	for _, kept := range []string{"DescribeDataCaches", "req-unit", "edc-json", "edc-map", "URL", "#3#url"} {
		if !strings.Contains(output, kept) {
			t.Fatalf("the redacted debug log dropped %q", kept)
		}
	}
}

func TestUnitEciDataCacheTypeAndOptionsRejectsNonObject(t *testing.T) {
	if _, _, err := dataCacheTypeAndOptions(map[string]interface{}{"DataSource": "not-an-object"}); err == nil {
		t.Fatalf("a non-object DataSource must return an error")
	}
	dsType, options, err := dataCacheTypeAndOptions(map[string]interface{}{
		"DataSource": map[string]interface{}{"Type": "URL", "Options": `{"url":"https://www.example.com"}`},
	})
	if err != nil || dsType != "URL" || options["url"] != "https://www.example.com" {
		t.Fatalf("unexpected result: type=%q options=%v err=%v", dsType, options, err)
	}
	if dsType, _, err := dataCacheTypeAndOptions(map[string]interface{}{}); err != nil || dsType != "" {
		t.Fatalf("missing DataSource must be empty without error, got %q %v", dsType, err)
	}
}

func TestUnitEciDataCacheRefreshDeleteRequiresAbsence(t *testing.T) {
	original := dataCacheDescribeCall
	defer func() { dataCacheDescribeCall = original }()
	dataCacheDescribeCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		return map[string]interface{}{
			"DataCaches": []interface{}{map[string]interface{}{"DataCacheId": "edc-1", "Status": "Cleaned"}},
		}, nil
	}
	c := &client.AliyunClient{RegionId: "cn-hangzhou"}
	result, state, err := dataCacheStateRefreshFunc(context.Background(), c, "test", "edc-1", nil, dataCacheNotFoundGone, time.Time{})()
	if err != nil || result == nil || state != "Cleaned" {
		t.Fatalf("delete completion requires actual absence rather than a status claim, got result=%v state=%q err=%v", result, state, err)
	}
}

func TestUnitEciDataCacheListPageLimit(t *testing.T) {
	original := dataCacheDescribeCall
	defer func() { dataCacheDescribeCall = original }()

	calls := 0
	dataCacheDescribeCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		calls++
		return map[string]interface{}{
			"DataCaches": []interface{}{},
			"NextToken":  fmt.Sprintf("token-%d", calls),
		}, nil
	}
	items, err := dataCacheList(context.Background(), &client.AliyunClient{RegionId: "cn-hangzhou"}, "test", map[string]interface{}{})
	if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("page limit %d reached", dataCacheListMaxPages)) {
		t.Fatalf("expected the page limit error, got items=%v err=%v", items, err)
	}
	if dataCacheIsNotFound(err) {
		t.Fatalf("the page limit error must not be treated as NotFound: %v", err)
	}
	if items != nil {
		t.Fatalf("the page limit must not return partial success, got %v", items)
	}
	if calls != dataCacheListMaxPages {
		t.Fatalf("expected exactly %d calls before the limit error, got %d", dataCacheListMaxPages, calls)
	}
}

func TestUnitEciDataCacheDeleteOptionalFields(t *testing.T) {
	originalDescribe := dataCacheDescribeCall
	originalDelete := dataCacheDeleteCall
	defer func() {
		dataCacheDescribeCall = originalDescribe
		dataCacheDeleteCall = originalDelete
	}()

	describeCalls := 0
	dataCacheDescribeCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		describeCalls++
		return map[string]interface{}{
			"DataCaches": []interface{}{map[string]interface{}{"DataCacheId": "edc-1", "Bucket": "default"}},
		}, nil
	}
	var deleteRequest map[string]interface{}
	dataCacheDeleteCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		deleteRequest = request
		return map[string]interface{}{}, nil
	}
	c := &client.AliyunClient{RegionId: "cn-hangzhou"}
	if err := dataCacheDelete(context.Background(), c, "test", "edc-1", c.RegionId, "", ""); err != nil {
		t.Fatalf("delete with a missing optional Path must still call DeleteDataCache: %v", err)
	}
	if describeCalls != 1 {
		t.Fatalf("expected one Describe fallback, got %d", describeCalls)
	}
	if deleteRequest == nil || deleteRequest["DataCacheId"] != "edc-1" || deleteRequest["RegionId"] != "cn-hangzhou" {
		t.Fatalf("unexpected delete request identity: %v", deleteRequest)
	}
	if deleteRequest["Bucket"] != "default" {
		t.Fatalf("the Bucket returned by Describe must be preserved: %v", deleteRequest)
	}
	if _, exists := deleteRequest["Path"]; exists {
		t.Fatalf("an unavailable optional Path must not be sent: %v", deleteRequest)
	}

	describeCalls = 0
	deleteRequest = nil
	if err := dataCacheDelete(context.Background(), c, "test", "edc-1", c.RegionId, "bucket-a", "/eci/a"); err != nil {
		t.Fatalf("delete with complete optional fields failed: %v", err)
	}
	if describeCalls != 0 {
		t.Fatalf("complete state must not require a Describe fallback, got %d calls", describeCalls)
	}
	if deleteRequest["Bucket"] != "bucket-a" || deleteRequest["Path"] != "/eci/a" {
		t.Fatalf("configured optional fields must be sent: %v", deleteRequest)
	}
}

func TestUnitEciDataCacheUpdateTagsUsesTagResources(t *testing.T) {
	originalTag := dataCacheTagResourcesCall
	originalUntag := dataCacheUntagResourcesCall
	defer func() {
		dataCacheTagResourcesCall = originalTag
		dataCacheUntagResourcesCall = originalUntag
	}()

	oldTags := map[string]string{}
	newTags := map[string]string{}
	for i := 0; i < 20; i++ {
		key := fmt.Sprintf("key-%02d", i)
		oldTags[key] = "old"
		newTags[key] = "old"
	}
	newTags["key-00"] = "new"

	tagCalls := 0
	var tagRequest map[string]interface{}
	dataCacheTagResourcesCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		tagCalls++
		tagRequest = request
		return map[string]interface{}{}, nil
	}
	untagCalls := 0
	dataCacheUntagResourcesCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		untagCalls++
		return map[string]interface{}{}, nil
	}
	c := &client.AliyunClient{RegionId: "cn-hangzhou"}
	if err := dataCacheUpdateTags(context.Background(), c, "test", "edc-1", oldTags, newTags); err != nil {
		t.Fatalf("changing one of 20 tags must use TagResources, err=%v", err)
	}
	if untagCalls != 0 {
		t.Fatalf("no tag was removed, UntagResources must not be called: %d", untagCalls)
	}
	if tagCalls != 1 {
		t.Fatalf("expected one TagResources call, got %d", tagCalls)
	}
	if tagRequest["ResourceType"] != dataCacheResourceType {
		t.Fatalf("unexpected TagResources resource type: %v", tagRequest)
	}
	entries, ok := tagRequest["Tag"].([]map[string]interface{})
	if !ok || len(entries) != 1 || entries[0]["Key"] != "key-00" || entries[0]["Value"] != "new" {
		t.Fatalf("TagResources must carry only the changed tag, got %v", tagRequest["Tag"])
	}
}

func TestUnitEciDataCacheUpdateTagsRemovalOnly(t *testing.T) {
	originalTag := dataCacheTagResourcesCall
	originalUntag := dataCacheUntagResourcesCall
	defer func() {
		dataCacheTagResourcesCall = originalTag
		dataCacheUntagResourcesCall = originalUntag
	}()

	tagCalls := 0
	dataCacheTagResourcesCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		tagCalls++
		return map[string]interface{}{}, nil
	}
	untagCalls := 0
	var untagRequest map[string]interface{}
	dataCacheUntagResourcesCall = func(ctx context.Context, c *client.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
		untagCalls++
		untagRequest = request
		return map[string]interface{}{}, nil
	}
	c := &client.AliyunClient{RegionId: "cn-hangzhou"}
	if err := dataCacheUpdateTags(context.Background(), c, "test", "edc-1", map[string]string{"keep": "v", "remove": "v"}, map[string]string{"keep": "v"}); err != nil {
		t.Fatalf("removal-only update failed: %v", err)
	}
	if tagCalls != 0 || untagCalls != 1 {
		t.Fatalf("unexpected tag calls: tag=%d untag=%d", tagCalls, untagCalls)
	}
	keys, ok := untagRequest["TagKey"].([]string)
	if !ok || len(keys) != 1 || keys[0] != "remove" {
		t.Fatalf("only the removed key must be untagged: %v", untagRequest)
	}
}
