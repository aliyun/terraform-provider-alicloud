package threatdetection

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
)

func TestUnitThreatDetectionPlaybookEmptyResponseIsNotAbsence(t *testing.T) {
	for _, tc := range []struct {
		name     string
		response map[string]interface{}
	}{
		{name: "nil response", response: nil},
		{name: "missing object", response: map[string]interface{}{}},
		{name: "null object", response: map[string]interface{}{"Playbook": nil}},
		{name: "empty object", response: map[string]interface{}{"Playbook": map[string]interface{}{}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := playbookResponseObject(tc.response, "playbook-id")
			if err == nil || errs.IsProviderNotFound(err) {
				t.Fatalf("empty response must return an unrelated error, got %v", err)
			}
		})
	}
	object, err := playbookResponseObject(map[string]interface{}{"Playbook": map[string]interface{}{"PlaybookUuid": "playbook-id"}}, "playbook-id")
	if err != nil || object["PlaybookUuid"] != "playbook-id" {
		t.Fatalf("valid response failed: object=%v err=%v", object, err)
	}
}

func TestUnitThreatDetectionPlaybookListPagination(t *testing.T) {
	firstPage := make([]string, 100)
	for i := range firstPage {
		firstPage[i] = fmt.Sprintf("id-%03d", i)
	}

	t.Run("target on later page", func(t *testing.T) {
		var pages []int
		items, total, err := listPlaybooks(context.Background(), nil, func(_ context.Context, request map[string]interface{}) (map[string]interface{}, error) {
			page := request["PageNumber"].(int)
			pages = append(pages, page)
			if page == 1 {
				return playbookTestListResponse(firstPage, 101), nil
			}
			return playbookTestListResponse([]string{"target"}, 101), nil
		})
		if err != nil || total != 101 || len(items) != 101 || items[100]["PlaybookUuid"] != "target" {
			t.Fatalf("later-page read failed: len=%d total=%d err=%v", len(items), total, err)
		}
		if !reflect.DeepEqual(pages, []int{1, 2}) {
			t.Fatalf("requested pages %v, want [1 2]", pages)
		}
	})

	t.Run("exhaustion without target", func(t *testing.T) {
		calls := 0
		items, _, err := listPlaybooks(context.Background(), nil, func(_ context.Context, request map[string]interface{}) (map[string]interface{}, error) {
			calls++
			if request["PageNumber"].(int) == 1 {
				return playbookTestListResponse(firstPage, 101), nil
			}
			return playbookTestListResponse([]string{"other"}, 101), nil
		})
		if err != nil || len(items) != 101 || calls != 2 {
			t.Fatalf("complete traversal without a target failed: len=%d calls=%d err=%v", len(items), calls, err)
		}
		for _, item := range items {
			if item["PlaybookUuid"] == "missing" {
				t.Fatal("unexpected target was returned")
			}
		}
	})

	t.Run("true zero total", func(t *testing.T) {
		items, total, err := listPlaybooks(context.Background(), nil, func(context.Context, map[string]interface{}) (map[string]interface{}, error) {
			return playbookTestListResponse(nil, 0), nil
		})
		if err != nil || total != 0 || len(items) != 0 {
			t.Fatalf("zero total must complete empty: items=%v total=%d err=%v", items, total, err)
		}
	})

	t.Run("missing total", func(t *testing.T) {
		_, _, err := listPlaybooks(context.Background(), nil, func(context.Context, map[string]interface{}) (map[string]interface{}, error) {
			return map[string]interface{}{"Playbooks": []interface{}{}}, nil
		})
		if err == nil || !strings.Contains(err.Error(), "TotalCount") {
			t.Fatalf("missing TotalCount must fail, got %v", err)
		}
	})

	t.Run("invalid total", func(t *testing.T) {
		_, _, err := listPlaybooks(context.Background(), nil, func(context.Context, map[string]interface{}) (map[string]interface{}, error) {
			return playbookTestListResponse(nil, "invalid"), nil
		})
		if err == nil || !strings.Contains(err.Error(), "TotalCount") {
			t.Fatalf("invalid TotalCount must fail, got %v", err)
		}
	})

	t.Run("duplicate page makes no progress", func(t *testing.T) {
		calls := 0
		_, _, err := listPlaybooks(context.Background(), nil, func(context.Context, map[string]interface{}) (map[string]interface{}, error) {
			calls++
			return playbookTestListResponse(firstPage, 101), nil
		})
		if err == nil || !strings.Contains(err.Error(), "did not advance") || calls != 2 {
			t.Fatalf("duplicate page must fail without a partial result: calls=%d err=%v", calls, err)
		}
	})

	t.Run("max page guard", func(t *testing.T) {
		calls := 0
		items, _, err := listPlaybooks(context.Background(), nil, func(_ context.Context, request map[string]interface{}) (map[string]interface{}, error) {
			calls++
			page := request["PageNumber"].(int)
			ids := make([]string, 100)
			for i := range ids {
				ids[i] = fmt.Sprintf("page-%03d-id-%03d", page, i)
			}
			return playbookTestListResponse(ids, 100000), nil
		})
		if err == nil || !strings.Contains(err.Error(), "did not terminate") || calls != playbookListMaxPages || items != nil {
			t.Fatalf("max-page guard must reject incomplete results: items=%v calls=%d err=%v", items, calls, err)
		}
	})
}

func TestUnitThreatDetectionPlaybookMergeDuplicateNames(t *testing.T) {
	base := map[string]interface{}{playbookInputConfigsName: []interface{}{
		map[string]interface{}{"FieldName": "same", "FieldType": "String", "FieldCheckRegex": "string-rule"},
		map[string]interface{}{"FieldName": "same", "FieldType": "Integer", "FieldCheckRegex": "integer-rule"},
	}}
	versioned := map[string]interface{}{playbookInputConfigsName: []interface{}{
		map[string]interface{}{"FieldName": "same", "FieldType": "Integer"},
		map[string]interface{}{"FieldName": "same", "FieldType": "String"},
	}}
	mergePlaybookVersionConfigs(versioned, base)
	items := versioned[playbookInputConfigsName].([]interface{})
	if got := items[0].(map[string]interface{})["FieldCheckRegex"]; got != "integer-rule" {
		t.Fatalf("first duplicate received %v, want integer-rule", got)
	}
	if got := items[1].(map[string]interface{})["FieldCheckRegex"]; got != "string-rule" {
		t.Fatalf("second duplicate received %v, want string-rule", got)
	}

	ambiguous := map[string]interface{}{playbookInputConfigsName: []interface{}{
		map[string]interface{}{"FieldName": "same"},
	}}
	mergePlaybookVersionConfigs(ambiguous, base)
	if got := ambiguous[playbookInputConfigsName].([]interface{})[0].(map[string]interface{})["FieldCheckRegex"]; got != nil {
		t.Fatalf("ambiguous duplicate match must not copy another member's regex, got %v", got)
	}
}

func TestUnitThreatDetectionPlaybookDeleteAbsence(t *testing.T) {
	for _, tc := range []struct {
		name       string
		deleteCode string
		getCode    string
		wantGet    bool
		wantNil    bool
	}{
		{name: "read absence code", deleteCode: playbookNotFoundErrorCode, wantNil: true},
		{name: "confirmed delete absence", deleteCode: playbookDeleteInvalidParameterErrorCode, getCode: playbookNotFoundErrorCode, wantGet: true, wantNil: true},
		{name: "provider not found delete absence", deleteCode: playbookDeleteInvalidParameterErrorCode, getCode: "provider-not-found", wantGet: true, wantNil: true},
		{name: "existing object is permission error", deleteCode: playbookDeleteInvalidParameterErrorCode, getCode: "object", wantGet: true, wantNil: false},
		{name: "absence confirmation failure", deleteCode: playbookDeleteInvalidParameterErrorCode, getCode: "Playbook.External.StatusError", wantGet: true, wantNil: false},
		{name: "unrelated error", deleteCode: "Playbook.External.StatusError", wantNil: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rpc := func(context.Context, *tfclient.AliyunClient, string, string, map[string]interface{}, time.Duration, helper.RetryPolicy) (map[string]interface{}, error) {
				return nil, errs.WrapErrorf(&tea.SDKError{Code: tea.String(tc.deleteCode)}, errs.DefaultErrorMsg, "playbook-id", "DeletePlaybook", errs.AlibabaCloudSdkGoERROR)
			}
			getCalled := false
			get := func(context.Context, string, string, time.Duration) (map[string]interface{}, error) {
				getCalled = true
				if tc.getCode == "object" {
					return map[string]interface{}{"PlaybookType": "preset"}, nil
				}
				if tc.getCode == "provider-not-found" {
					return nil, errs.WrapErrorf(errs.NotFoundErr("ThreatDetectionPlaybook", "playbook-id"), errs.NotFoundMsg, "ThreatDetectionPlaybook")
				}
				return nil, &tea.SDKError{Code: tea.String(tc.getCode)}
			}
			err := deletePlaybook(context.Background(), nil, "playbook-id", time.Now().Add(time.Minute), rpc, get)
			if (err == nil) != tc.wantNil {
				t.Fatalf("delete error=%v, wantNil=%t", err, tc.wantNil)
			}
			if getCalled != tc.wantGet {
				t.Fatalf("get called=%t, want %t", getCalled, tc.wantGet)
			}
		})
	}
	if isPlaybookNotFoundError(&tea.SDKError{Code: tea.String(playbookDeleteInvalidParameterErrorCode)}) {
		t.Fatal("DeletePlaybook InvalidParameter must not broaden the GetPlaybook absence mapping")
	}
}

func TestUnitThreatDetectionPlaybookRemainingOperationBudget(t *testing.T) {
	const operationTimeout = 30 * time.Minute
	for _, tc := range []struct {
		name   string
		action string
		call   func(playbookRpcRunner, time.Time) error
	}{
		{
			name:   "publish",
			action: "PublishPlaybook",
			call: func(rpc playbookRpcRunner, deadline time.Time) error {
				return publishPlaybook(context.Background(), nil, "playbook-id", "description", deadline, rpc)
			},
		},
		{
			name:   "delete",
			action: "DeletePlaybook",
			call: func(rpc playbookRpcRunner, deadline time.Time) error {
				return deletePlaybook(context.Background(), nil, "playbook-id", deadline, rpc, nil)
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var gotTimeout time.Duration
			var gotAction string
			rpc := func(_ context.Context, _ *tfclient.AliyunClient, _ string, action string, _ map[string]interface{}, timeout time.Duration, _ helper.RetryPolicy) (map[string]interface{}, error) {
				gotAction = action
				gotTimeout = timeout
				return map[string]interface{}{}, nil
			}
			if err := tc.call(rpc, time.Now().Add(operationTimeout)); err != nil {
				t.Fatalf("write with injected RPC failed: %v", err)
			}
			if gotAction != tc.action {
				t.Fatalf("action=%q, want %q", gotAction, tc.action)
			}
			if gotTimeout <= 0 || gotTimeout >= operationTimeout {
				t.Fatalf("timeout=%s, want a positive remainder below %s", gotTimeout, operationTimeout)
			}
		})
	}
}

func TestUnitThreatDetectionPlaybookSequentialReadBudget(t *testing.T) {
	const operationTimeout = 30 * time.Minute
	var gotTimeouts []time.Duration
	var gotVersions []string
	get := func(_ context.Context, _ string, versionType string, timeout time.Duration) (map[string]interface{}, error) {
		gotVersions = append(gotVersions, versionType)
		gotTimeouts = append(gotTimeouts, timeout)
		return map[string]interface{}{playbookStatusName: 1}, nil
	}
	if _, err := describePlaybook(context.Background(), "playbook-id", time.Now().Add(operationTimeout), get); err != nil {
		t.Fatalf("sequential read failed: %v", err)
	}
	if !reflect.DeepEqual(gotVersions, []string{"", "Online"}) {
		t.Fatalf("read versions=%v, want unscoped then Online", gotVersions)
	}
	if len(gotTimeouts) != 2 {
		t.Fatalf("read timeout count=%d, want 2", len(gotTimeouts))
	}
	for i, timeout := range gotTimeouts {
		if timeout <= 0 || timeout >= operationTimeout {
			t.Fatalf("read %d timeout=%s, want a positive remainder below %s", i, timeout, operationTimeout)
		}
	}
	if gotTimeouts[1] >= gotTimeouts[0] {
		t.Fatalf("second read reset the budget: first=%s second=%s", gotTimeouts[0], gotTimeouts[1])
	}
}

func TestUnitThreatDetectionPlaybookPublishDescriptionRequest(t *testing.T) {
	for _, tc := range []struct {
		name        string
		description string
		want        string
		wantPresent bool
	}{
		{name: "empty omitted"},
		{name: "long ascii truncated", description: strings.Repeat("x", 129), want: strings.Repeat("x", 128), wantPresent: true},
		{name: "long multibyte truncated", description: strings.Repeat("汉", 200), want: strings.Repeat("汉", 128), wantPresent: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rpc := func(_ context.Context, _ *tfclient.AliyunClient, _, action string, request map[string]interface{}, _ time.Duration, _ helper.RetryPolicy) (map[string]interface{}, error) {
				if action != "PublishPlaybook" {
					t.Fatalf("action=%q", action)
				}
				got, present := request["Description"]
				if present != tc.wantPresent {
					t.Fatalf("Description present=%t, want %t; request=%#v", present, tc.wantPresent, request)
				}
				if present && got != tc.want {
					t.Fatalf("Description=%q, want %q", got, tc.want)
				}
				return map[string]interface{}{}, nil
			}
			if err := publishPlaybook(context.Background(), nil, "playbook-id", tc.description, time.Now().Add(time.Minute), rpc); err != nil {
				t.Fatalf("publish returned error: %v", err)
			}
		})
	}
}

func playbookTestListResponse(ids []string, total interface{}) map[string]interface{} {
	items := make([]interface{}, 0, len(ids))
	for _, id := range ids {
		items = append(items, map[string]interface{}{"PlaybookUuid": id})
	}
	return map[string]interface{}{"Playbooks": items, "TotalCount": total}
}
