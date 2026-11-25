package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
		})
	}
}

func TestUnitRoaGetWithContextErrorBodyShape(t *testing.T) {
	cases := []struct {
		name       string
		status     int
		body       string
		errContain string
	}{
		{name: "json null preserves http error", status: http.StatusBadRequest, body: "null", errContain: "400"},
		{name: "json object preserves business error", status: http.StatusBadRequest, body: `{"Code":"InvalidRequest","Message":"bad request"}`, errContain: "InvalidRequest"},
		{name: "json array is rejected", status: http.StatusBadRequest, body: "[]", errContain: "instead of a JSON object"},
		{name: "json string is rejected", status: http.StatusInternalServerError, body: `"bad"`, errContain: "instead of a JSON object"},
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
		})
	}
}
