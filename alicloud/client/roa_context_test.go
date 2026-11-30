package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
)

func TestUnitRoaGetWithContextResponseBodyShape(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		wantErr    bool
		errContain string
	}{
		{name: "empty body", body: ""},
		{name: "json null", body: "null"},
		{name: "json object", body: `{"Success":true}`},
		{name: "json array", body: "[]", wantErr: true, errContain: "instead of a JSON object"},
		{name: "json string", body: `"ok"`, wantErr: true, errContain: "instead of a JSON object"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tc.body))
			}))
			t.Cleanup(server.Close)
			client := newContextRPCTestClient(t, server.URL)

			result, err := client.RoaGetWithContext(context.Background(), "foasconsole", "2019-06-01", "/test", nil, nil, nil)
			if tc.wantErr {
				if err == nil || !strings.Contains(err.Error(), tc.errContain) {
					t.Fatalf("error = %v, want it to contain %q", err, tc.errContain)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result == nil {
				t.Fatal("result is nil")
			}
			if tc.name == "json object" && result["Success"] != true {
				t.Fatalf("object response was not unwrapped: %#v", result)
			}
		})
	}
}

func TestUnitRoaGetWithContextRedirectResponse(t *testing.T) {
	// The transport never follows a signed redirect (see contextHTTPClient), so
	// every 3xx answer must be reported as an error instead of a success.
	for _, status := range []int{http.StatusMovedPermanently, http.StatusFound, http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Location", "https://elsewhere.example.com")
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"Success":true}`))
		}))
		t.Cleanup(server.Close)
		client := newContextRPCTestClient(t, server.URL)

		result, err := client.RoaGetWithContext(context.Background(), "foasconsole", "2019-06-01", "/test", nil, nil, nil)
		if err == nil {
			t.Fatalf("status %d: redirect was treated as success: %#v", status, result)
		}
		if !strings.Contains(err.Error(), "not followed across a redirect") || !strings.Contains(err.Error(), fmt.Sprintf("status %d", status)) {
			t.Fatalf("status %d: error = %v, want redirect rejection with status", status, err)
		}
		var sdkErr *tea.SDKError
		if errors.As(err, &sdkErr) {
			t.Fatalf("status %d: redirect rejection should not be a business SDKError: %v", status, err)
		}
	}
}

func TestUnitRoaGetWithContextErrorBodyShape(t *testing.T) {
	cases := []struct {
		name       string
		status     int
		body       string
		errContain string
	}{
		{name: "empty body preserves client error", status: http.StatusBadRequest, body: "", errContain: "400"},
		{name: "json null preserves client error", status: http.StatusBadRequest, body: "null", errContain: "400"},
		{name: "json object preserves business error", status: http.StatusBadRequest, body: `{"Code":"InvalidRequest","Message":"bad request"}`, errContain: "InvalidRequest"},
		{name: "json array preserves client error", status: http.StatusBadRequest, body: "[]", errContain: "instead of a JSON object"},
		{name: "json string preserves client error", status: http.StatusBadRequest, body: `"bad"`, errContain: "instead of a JSON object"},
		{name: "empty body preserves retry classification", status: http.StatusInternalServerError, body: "", errContain: "500"},
		{name: "json null preserves retry classification", status: http.StatusInternalServerError, body: "null", errContain: "500"},
		{name: "json object preserves retry classification", status: http.StatusInternalServerError, body: `{"Code":"ServiceUnavailable","Message":"try later"}`, errContain: "ServiceUnavailable"},
		{name: "json array preserves retry classification", status: http.StatusInternalServerError, body: "[]", errContain: "instead of a JSON object"},
		{name: "json string preserves retry classification", status: http.StatusInternalServerError, body: `"bad"`, errContain: "instead of a JSON object"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			t.Cleanup(server.Close)
			client := newContextRPCTestClient(t, server.URL)

			_, err := client.RoaGetWithContext(context.Background(), "foasconsole", "2019-06-01", "/test", nil, nil, nil)
			if err == nil || !strings.Contains(err.Error(), tc.errContain) {
				t.Fatalf("error = %v, want it to contain %q", err, tc.errContain)
			}
			var sdkErr *tea.SDKError
			if !errors.As(err, &sdkErr) {
				t.Fatalf("error type = %T, want *tea.SDKError", err)
			}
			if got := tea.IntValue(sdkErr.StatusCode); got != tc.status {
				t.Fatalf("status code = %d, want %d", got, tc.status)
			}
			if got, want := helper.NeedRetry(err), tc.status >= 500; got != want {
				t.Fatalf("NeedRetry = %t, want %t for %v", got, want, err)
			}
		})
	}
}
