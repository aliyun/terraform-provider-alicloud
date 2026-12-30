package nas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
)

func TestUnitAgenticSpaceParseId(t *testing.T) {
	cases := []struct {
		name    string
		id      string
		wantFs  string
		wantSp  string
		wantErr bool
	}{
		{name: "valid", id: "31a8e4fs:agentic-abc", wantFs: "31a8e4fs", wantSp: "agentic-abc"},
		{name: "missing separator", id: "agentic-abc", wantErr: true},
		{name: "too many parts", id: "fs:agentic:extra", wantErr: true},
		{name: "empty file system id", id: ":agentic-abc", wantErr: true},
		{name: "empty agentic space id", id: "fs:", wantErr: true},
		{name: "empty id", id: "", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fs, sp, err := agenticSpaceParseId(tc.id)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("agenticSpaceParseId(%q) expected error, got (%q, %q)", tc.id, fs, sp)
				}
				return
			}
			if err != nil {
				t.Fatalf("agenticSpaceParseId(%q) unexpected error: %s", tc.id, err)
			}
			if fs != tc.wantFs || sp != tc.wantSp {
				t.Fatalf("agenticSpaceParseId(%q) = (%q, %q), want (%q, %q)", tc.id, fs, sp, tc.wantFs, tc.wantSp)
			}
		})
	}
}

func TestUnitAgenticSpaceQuotaLimits(t *testing.T) {
	cases := []struct {
		name    string
		object  map[string]interface{}
		wantFc  int64
		wantSz  int64
		wantErr bool
	}{
		{
			name: "decoded json numbers",
			object: map[string]interface{}{
				"Quota": map[string]interface{}{
					"FileCountLimit": json.Number("10000"),
					"SizeLimit":      json.Number("10737418240"),
				},
			},
			wantFc: 10000,
			wantSz: 10737418240,
		},
		{
			name:    "missing quota",
			object:  map[string]interface{}{},
			wantErr: true,
		},
		{
			name:    "null quota",
			object:  map[string]interface{}{"Quota": nil},
			wantErr: true,
		},
		{
			name:    "quota not an object",
			object:  map[string]interface{}{"Quota": "quota"},
			wantErr: true,
		},
		{
			name: "missing file count limit",
			object: map[string]interface{}{
				"Quota": map[string]interface{}{
					"SizeLimit": json.Number("10737418240"),
				},
			},
			wantErr: true,
		},
		{
			name: "non-integer file count limit",
			object: map[string]interface{}{
				"Quota": map[string]interface{}{
					"FileCountLimit": json.Number("10000.5"),
					"SizeLimit":      json.Number("10737418240"),
				},
			},
			wantErr: true,
		},
		{
			name: "fractional float size limit",
			object: map[string]interface{}{
				"Quota": map[string]interface{}{
					"FileCountLimit": float64(10000),
					"SizeLimit":      float64(10737418240.5),
				},
			},
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fc, sz, err := agenticSpaceQuotaLimits(tc.object)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("agenticSpaceQuotaLimits expected error, got (%d, %d)", fc, sz)
				}
				return
			}
			if err != nil {
				t.Fatalf("agenticSpaceQuotaLimits unexpected error: %s", err)
			}
			if fc != tc.wantFc || sz != tc.wantSz {
				t.Fatalf("agenticSpaceQuotaLimits = (%d, %d), want (%d, %d)", fc, sz, tc.wantFc, tc.wantSz)
			}
		})
	}
}

func TestUnitAgenticSpaceInt64Value(t *testing.T) {
	cases := []struct {
		name    string
		raw     interface{}
		want    int64
		wantErr bool
	}{
		{name: "nil", raw: nil, want: 0},
		{name: "json number", raw: json.Number("42"), want: 42},
		{name: "json number overflow", raw: json.Number("99999999999999999999999999"), wantErr: true},
		{name: "float", raw: float64(7), want: 7},
		{name: "fractional float", raw: float64(7.5), wantErr: true},
		{name: "string", raw: "42", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := agenticSpaceInt64Value(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("agenticSpaceInt64Value(%v) expected error, got %d", tc.raw, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("agenticSpaceInt64Value(%v) unexpected error: %s", tc.raw, err)
			}
			if got != tc.want {
				t.Fatalf("agenticSpaceInt64Value(%v) = %d, want %d", tc.raw, got, tc.want)
			}
		})
	}
}

func TestUnitAgenticSpaceNotFoundError(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "plain error", err: errors.New("boom"), want: false},
		{name: "exact agentic space code", err: tea.NewSDKError(map[string]interface{}{"code": "InvalidAgenticSpace.NotFound", "statusCode": 400, "message": "missing"}), want: true},
		{name: "exact file system code", err: tea.NewSDKError(map[string]interface{}{"code": "InvalidFileSystem.NotFound", "statusCode": 404, "message": "missing"}), want: true},
		{name: "exact fset code", err: tea.NewSDKError(map[string]interface{}{"code": "InvalidFsetId.NotFound", "statusCode": 404, "message": "missing"}), want: true},
		{name: "exact fileset code", err: tea.NewSDKError(map[string]interface{}{"code": "InvalidFilesetId.NotFound", "statusCode": 400, "message": "missing"}), want: true},
		{name: "provider error exact code", err: errs.NewProviderError("InvalidAgenticSpace.NotFound", "missing"), want: true},
		{name: "provider error prefix only", err: errs.NewProviderError("InvalidAgenticSpace", "missing"), want: false},
		{name: "prefix code is not notfound", err: tea.NewSDKError(map[string]interface{}{"code": "InvalidFileSystem", "statusCode": 400, "message": "bad"}), want: false},
		{name: "longer code is not notfound", err: tea.NewSDKError(map[string]interface{}{"code": "InvalidAgenticSpace.NotFound.Extra", "statusCode": 400, "message": "bad"}), want: false},
		{name: "substring in message is not notfound", err: tea.NewSDKError(map[string]interface{}{"code": "OperationDenied.FilesetNotSupported", "statusCode": 403, "message": "see InvalidAgenticSpace.NotFound"}), want: false},
		{name: "unlisted forbidden", err: tea.NewSDKError(map[string]interface{}{"code": "OperationDenied.FilesetNotSupported", "statusCode": 403, "message": "denied"}), want: false},
		{name: "unlisted invalid parameter", err: tea.NewSDKError(map[string]interface{}{"code": "InvalidParameter", "statusCode": 400, "message": "invalid"}), want: false},
		{name: "http 404 with unlisted code", err: tea.NewSDKError(map[string]interface{}{"code": "InvalidParameter", "statusCode": 404, "message": "not found"}), want: true},
		{name: "http 404 with empty code", err: tea.NewSDKError(map[string]interface{}{"statusCode": 404, "message": "not found"}), want: true},
		{name: "envelope code 404", err: tea.NewSDKError(map[string]interface{}{"code": "404", "statusCode": 200, "message": "not found"}), want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := agenticSpaceIsNotFoundError(tc.err); got != tc.want {
				t.Fatalf("agenticSpaceIsNotFoundError(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestUnitAgenticSpaceHasErrorCode(t *testing.T) {
	codes := []string{"InvalidAgenticSpace.NotFound"}
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "exact sdk code", err: tea.NewSDKError(map[string]interface{}{"code": "InvalidAgenticSpace.NotFound", "statusCode": 400, "message": "missing"}), want: true},
		{name: "prefix sdk code", err: tea.NewSDKError(map[string]interface{}{"code": "InvalidAgenticSpace", "statusCode": 400, "message": "missing"}), want: false},
		{name: "substring sdk message", err: tea.NewSDKError(map[string]interface{}{"code": "InvalidParameter", "statusCode": 400, "message": "InvalidAgenticSpace.NotFound"}), want: false},
		{name: "exact provider error", err: errs.NewProviderError("InvalidAgenticSpace.NotFound", "missing"), want: true},
		{name: "data payload hit", err: tea.NewSDKError(map[string]interface{}{"code": "Other", "statusCode": 400, "message": "bad", "data": map[string]interface{}{"RequestId": "InvalidAgenticSpace.NotFound"}}), want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := agenticSpaceHasErrorCode(tc.err, codes); got != tc.want {
				t.Fatalf("agenticSpaceHasErrorCode(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestUnitAgenticSpaceGetObject(t *testing.T) {
	id := "fs-1:agentic-1"
	object, err := agenticSpaceGetObject(map[string]interface{}{
		"AgenticSpace": map[string]interface{}{
			"AgenticSpaceId": "agentic-1",
			"Status":         "Running",
		},
	}, id)
	if err != nil || object == nil || object["AgenticSpaceId"] != "agentic-1" {
		t.Fatalf("agenticSpaceGetObject(valid) = (%v, %v), want object and nil error", object, err)
	}

	for _, response := range []map[string]interface{}{
		{},
		{"AgenticSpace": nil},
	} {
		_, err := agenticSpaceGetObject(response, id)
		if err == nil || errs.IsProviderNotFound(err) || !agenticSpaceObjectMissing(err) {
			t.Fatalf("agenticSpaceGetObject(%v) error = %v, want non-NotFound missing-object error", response, err)
		}
	}
	_, err = agenticSpaceGetObject(nil, id)
	if err == nil || errs.IsProviderNotFound(err) || agenticSpaceObjectMissing(err) {
		t.Fatalf("agenticSpaceGetObject(nil response) error = %v, want plain non-NotFound error", err)
	}
	_, err = agenticSpaceGetObject(map[string]interface{}{"AgenticSpace": "invalid"}, id)
	if err == nil || errs.IsProviderNotFound(err) || agenticSpaceObjectMissing(err) {
		t.Fatalf("agenticSpaceGetObject(non-object) error = %v, want plain non-NotFound error", err)
	}
	if _, err := agenticSpaceGetObject(map[string]interface{}{
		"AgenticSpace": map[string]interface{}{"Status": "Deleted"},
	}, id); err == nil || !errs.IsProviderNotFound(err) {
		t.Fatalf("agenticSpaceGetObject(Deleted status) error = %v, want provider NotFound", err)
	}
}

func TestUnitAgenticSpaceDeleteRefresh(t *testing.T) {
	ctx := context.Background()
	deadline := time.Now().Add(time.Minute)
	cases := []struct {
		name       string
		status     int
		body       string
		wantResult bool
		wantState  string
		wantErr    bool
	}{
		{
			name:       "missing object keeps polling",
			status:     http.StatusOK,
			body:       `{"RequestId":"req-1"}`,
			wantResult: true,
			wantState:  "Deleting",
		},
		{
			name:       "null object keeps polling",
			status:     http.StatusOK,
			body:       `{"RequestId":"req-1","AgenticSpace":null}`,
			wantResult: true,
			wantState:  "Deleting",
		},
		{
			name:       "deleting object keeps polling",
			status:     http.StatusOK,
			body:       `{"RequestId":"req-1","AgenticSpace":{"Status":"Deleting"}}`,
			wantResult: true,
			wantState:  "Deleting",
		},
		{
			name:       "deleted object converges",
			status:     http.StatusOK,
			body:       `{"RequestId":"req-1","AgenticSpace":{"Status":"Deleted"}}`,
			wantResult: false,
			wantState:  "",
		},
		{
			name:       "contract notfound error converges",
			status:     http.StatusNotFound,
			body:       `{"RequestId":"req-1","Code":"InvalidFileSystem.NotFound","Message":"The specified file system does not exist."}`,
			wantResult: false,
			wantState:  "",
		},
		{
			name:    "unrelated api error propagates",
			status:  http.StatusForbidden,
			body:    `{"RequestId":"req-1","Code":"OperationDenied.FilesetNotSupported","Message":"The operation is not supported."}`,
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requestCount := 0
			client := newAgenticSpacesUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				requestCount++
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request form: %v", err)
				}
				if got := r.Form.Get("Action"); got != "GetAgenticSpace" {
					t.Errorf("Action = %q, want GetAgenticSpace", got)
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			})
			result, state, err := agenticSpaceDeleteRefresh(ctx, client, "fs-1", "agentic-1", deadline)
			if tc.wantErr {
				if err == nil {
					t.Fatal("agenticSpaceDeleteRefresh error = nil, want error")
				}
				if requestCount != 1 {
					t.Fatalf("GetAgenticSpace requests = %d, want 1", requestCount)
				}
				return
			}
			if err != nil {
				t.Fatalf("agenticSpaceDeleteRefresh unexpected error: %s", err)
			}
			if (result != nil) != tc.wantResult || state != tc.wantState {
				t.Fatalf("agenticSpaceDeleteRefresh = (%v, %q), want result!=nil=%v state %q", result, state, tc.wantResult, tc.wantState)
			}
			if requestCount != 1 {
				t.Fatalf("GetAgenticSpace requests = %d, want 1", requestCount)
			}
		})
	}
}
