package apig

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// TestUnitApigRouteDomainIdsConfigured guards the publish-time distinction
// between an omitted `domain_ids` and an explicitly configured one (including
// an explicit empty list, which clears the route's domains). An empty list
// must NOT be treated as "not configured", otherwise the default sub-domain
// auto-binding silently re-binds domains the user just removed.
func TestUnitApigRouteDomainIdsConfigured(t *testing.T) {
	domainIds := func(v cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{"domain_ids": v})
	}
	for _, tc := range []struct {
		name string
		raw  cty.Value
		want bool
	}{
		{"no raw config", cty.NilVal, false},
		{"null raw config", cty.NullVal(cty.EmptyObject), false},
		{"omitted domain_ids", domainIds(cty.NullVal(cty.List(cty.String))), false},
		{"unknown domain_ids", domainIds(cty.UnknownVal(cty.List(cty.String))), false},
		{"explicit empty list", domainIds(cty.ListValEmpty(cty.String)), true},
		{"explicit non-empty list", domainIds(cty.ListVal([]cty.Value{cty.StringVal("d-1")})), true},
	} {
		if got := apigRouteDomainIdsConfigured(tc.raw); got != tc.want {
			t.Errorf("%s: apigRouteDomainIdsConfigured() = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestUnitApigRouteDescribeResultClassification covers the response/error
// classification of DescribeApigRoute without a client: the original error
// wins over an empty response, only the exact NotFound.RouteNotFound code maps
// to NotFound, and empty/missing/non-object $.data payloads return an ordinary
// error. A 404 with another code stays an ordinary error even though
// errs.NotFoundError matches the wrapped 404 cause; errs.IsProviderNotFound, which
// the route consumers use, reports only the classified NotFound. A missing
// parent HTTP API returns DatabaseError.RecordNotFound, which routeDescribeResult
// keeps as an ordinary error for DescribeApigRoute to corroborate with the
// parent HTTP API lookup.
func TestUnitApigRouteDescribeResultClassification(t *testing.T) {
	const routeID = "http-api-1:route-1"
	const action = "/v1/http-apis/http-api-1/routes/route-1"

	notFound := &tea.SDKError{
		Code:       tea.String("NotFound.RouteNotFound"),
		StatusCode: tea.Int(http.StatusNotFound),
		Message:    tea.String("route not found"),
	}
	recordNotFound := &tea.SDKError{
		Code:       tea.String("DatabaseError.RecordNotFound"),
		StatusCode: tea.Int(http.StatusNotFound),
		Message:    tea.String("Record not found."),
	}
	databaseError := &tea.SDKError{
		Code:       tea.String("DatabaseError"),
		StatusCode: tea.Int(http.StatusBadRequest),
		Message:    tea.String("database error"),
	}
	dataContainingRouteNotFound := &tea.SDKError{
		Code:       tea.String("InvalidParameter.RouteId"),
		StatusCode: tea.Int(http.StatusBadRequest),
		Message:    tea.String("bad route id"),
		Data:       tea.String("NotFound.RouteNotFound"),
	}
	otherErr := &tea.SDKError{
		Code:       tea.String("InvalidParameter.RouteId"),
		StatusCode: tea.Int(http.StatusBadRequest),
		Message:    tea.String("bad route id"),
	}
	otherNotFoundStatusErr := &tea.SDKError{
		Code:       tea.String("InvalidHttpApiId"),
		StatusCode: tea.Int(http.StatusNotFound),
		Message:    tea.String("invalid http api"),
	}

	cases := []struct {
		name              string
		response          map[string]interface{}
		err               error
		wantRouteNotFound bool
		wantNotFoundError bool
		forbidSubstr      []string
		wantSubstr        []string
		wantObject        map[string]interface{}
	}{
		{
			name:       "nil response with nil error is an ordinary payload error",
			wantSubstr: []string{routeID, "$.data"},
		},
		{
			name:       "nil response keeps non-NotFound error",
			err:        otherErr,
			wantSubstr: []string{"InvalidParameter.RouteId", "bad route id"},
		},
		{
			name:              "nil response keeps 404 with a non-RouteNotFound code",
			err:               otherNotFoundStatusErr,
			wantRouteNotFound: false,
			wantNotFoundError: true,
			wantSubstr:        []string{"InvalidHttpApiId", "invalid http api"},
			forbidSubstr:      []string{"ResourceNotfound"},
		},
		{
			name:              "nil response with NotFound.RouteNotFound stays NotFound",
			err:               notFound,
			wantRouteNotFound: true,
			wantNotFoundError: true,
		},
		{
			name:              "nil response with parent API DatabaseError.RecordNotFound keeps the original error",
			err:               recordNotFound,
			wantRouteNotFound: false,
			wantNotFoundError: true,
			wantSubstr:        []string{"DatabaseError.RecordNotFound", "Record not found."},
			forbidSubstr:      []string{"ResourceNotfound"},
		},
		{
			name:         "nil response with DatabaseError prefix code keeps the original error",
			err:          databaseError,
			wantSubstr:   []string{"DatabaseError", "database error"},
			forbidSubstr: []string{"ResourceNotfound"},
		},
		{
			name:              "nil response with RouteNotFound only inside Data keeps the original error",
			err:               dataContainingRouteNotFound,
			wantRouteNotFound: false,
			wantSubstr:        []string{"InvalidParameter.RouteId", "bad route id"},
			forbidSubstr:      []string{"ResourceNotfound"},
		},
		{
			name:              "non-nil response with NotFound.RouteNotFound stays NotFound",
			response:          map[string]interface{}{"code": "NotFound.RouteNotFound"},
			err:               notFound,
			wantRouteNotFound: true,
			wantNotFoundError: true,
		},
		{
			name:       "missing $.data",
			response:   map[string]interface{}{"code": "Ok"},
			wantSubstr: []string{routeID, "$.data"},
		},
		{
			name:       "null $.data",
			response:   map[string]interface{}{"code": "Ok", "data": nil},
			wantSubstr: []string{routeID, "$.data", "missing or null"},
		},
		{
			name:       "empty $.data object",
			response:   map[string]interface{}{"code": "Ok", "data": map[string]interface{}{}},
			wantSubstr: []string{routeID, "$.data", "empty $.data object"},
		},
		{
			name:       "array $.data",
			response:   map[string]interface{}{"code": "Ok", "data": []interface{}{"route-1"}},
			wantSubstr: []string{routeID, "$.data", "unexpected $.data type"},
		},
		{
			name:       "string $.data",
			response:   map[string]interface{}{"code": "Ok", "data": "route-1"},
			wantSubstr: []string{routeID, "$.data", "unexpected $.data type"},
		},
		{
			name:       "number $.data",
			response:   map[string]interface{}{"code": "Ok", "data": 7},
			wantSubstr: []string{routeID, "$.data", "unexpected $.data type"},
		},
		{
			name:       "normal route object",
			response:   map[string]interface{}{"code": "Ok", "data": map[string]interface{}{"routeId": "route-1", "name": "route-name"}},
			wantObject: map[string]interface{}{"routeId": "route-1", "name": "route-name"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			object, err := routeDescribeResult(routeID, action, tc.response, tc.err)
			if tc.wantObject != nil {
				if err != nil {
					t.Fatalf("routeDescribeResult() error = %v, want nil", err)
				}
				if len(object) != len(tc.wantObject) {
					t.Fatalf("routeDescribeResult() object = %v, want %v", object, tc.wantObject)
				}
				for k, want := range tc.wantObject {
					if object[k] != want {
						t.Fatalf("routeDescribeResult() object[%q] = %v, want %v", k, object[k], want)
					}
				}
				return
			}
			if err == nil {
				t.Fatalf("routeDescribeResult() error = nil, want error")
			}
			if got := errs.IsProviderNotFound(err); got != tc.wantRouteNotFound {
				t.Fatalf("errs.IsProviderNotFound(%v) = %v, want %v", err, got, tc.wantRouteNotFound)
			}
			if got := errs.NotFoundError(err); got != tc.wantNotFoundError {
				t.Fatalf("errs.NotFoundError(%v) = %v, want %v", err, got, tc.wantNotFoundError)
			}
			for _, sub := range tc.wantSubstr {
				if !strings.Contains(err.Error(), sub) {
					t.Fatalf("error %q does not contain %q", err.Error(), sub)
				}
			}
			for _, sub := range tc.forbidSubstr {
				if strings.Contains(err.Error(), sub) {
					t.Fatalf("error %q must not contain %q", err.Error(), sub)
				}
			}
		})
	}
}

func newRouteDescribeUnitClient(t *testing.T, routeStatus int, routeBody string, parentStatus int, parentBody string) *tfclient.AliyunClient {
	t.Helper()
	return newRouteDescribeUnitHandlerClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		status, body := routeStatus, routeBody
		if !strings.Contains(r.URL.Path, "/routes/") {
			status, body = parentStatus, parentBody
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
}

func newRouteDescribeUnitHandlerClient(t *testing.T, handler http.Handler) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build unit credential: %s", err)
	}
	endpoints := new(sync.Map)
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatalf("build unit client: %s", err)
	}
	endpoints.Store("apig", endpoint)
	return client
}

// TestUnitApigRouteDescribeResponseClassification drives DescribeApigRoute
// through a local ROA endpoint: an HTTP 4xx ROA error returns (nil, err), which
// the buggy order turned into NotFound, and an abnormal 200 $.data payload
// used to panic on the unchecked map assertion. The parent API endpoint is
// routed separately so DatabaseError.RecordNotFound is only classified as a
// gone route when the parent HTTP API lookup returns the exact same code.
func TestUnitApigRouteDescribeResponseClassification(t *testing.T) {
	const routeID = "http-api-1:route-1"
	const parentExistsBody = `{"code":"Ok","data":{"httpApiId":"http-api-1"}}`
	const recordNotFoundBody = `{"code":"DatabaseError.RecordNotFound","message":"Record not found."}`

	cases := []struct {
		name              string
		status            int
		body              string
		parentStatus      int
		parentBody        string
		wantRouteNotFound bool
		wantNotFoundError bool
		forbidSubstr      []string
		wantSubstr        []string
		wantRouteID       string
	}{
		{
			name:       "nil, err: 400 error is kept",
			status:     http.StatusBadRequest,
			body:       `{"code":"InvalidParameter.RouteId","message":"bad route id"}`,
			wantSubstr: []string{"InvalidParameter.RouteId", "bad route id"},
		},
		{
			name:              "nil, err: 404 with a non-RouteNotFound code is kept",
			status:            http.StatusNotFound,
			body:              `{"code":"InvalidHttpApiId","message":"invalid http api"}`,
			wantRouteNotFound: false,
			wantNotFoundError: true,
			wantSubstr:        []string{"InvalidHttpApiId", "invalid http api"},
			forbidSubstr:      []string{"ResourceNotfound"},
		},
		{
			name:              "nil, err: RecordNotFound 404 with parent API present keeps the original error",
			status:            http.StatusNotFound,
			body:              recordNotFoundBody,
			parentStatus:      http.StatusOK,
			parentBody:        parentExistsBody,
			wantRouteNotFound: false,
			wantNotFoundError: true,
			wantSubstr:        []string{"DatabaseError.RecordNotFound", "Record not found."},
			forbidSubstr:      []string{"ResourceNotfound"},
		},
		{
			name:              "nil, err: RecordNotFound 404 with parent API also missing is route NotFound",
			status:            http.StatusNotFound,
			body:              recordNotFoundBody,
			parentStatus:      http.StatusNotFound,
			parentBody:        recordNotFoundBody,
			wantRouteNotFound: true,
			wantNotFoundError: true,
		},
		{
			name:              "nil, err: RecordNotFound 404 with parent lookup forbidden keeps the original error",
			status:            http.StatusNotFound,
			body:              recordNotFoundBody,
			parentStatus:      http.StatusForbidden,
			parentBody:        `{"code":"AccessDenied","message":"denied"}`,
			wantRouteNotFound: false,
			wantNotFoundError: true,
			wantSubstr:        []string{"DatabaseError.RecordNotFound", "Record not found."},
			forbidSubstr:      []string{"ResourceNotfound"},
		},
		{
			name:              "nil, err: RecordNotFound 404 with parent prefix code keeps the original error",
			status:            http.StatusNotFound,
			body:              recordNotFoundBody,
			parentStatus:      http.StatusBadRequest,
			parentBody:        `{"code":"DatabaseError","message":"database error"}`,
			wantRouteNotFound: false,
			wantNotFoundError: true,
			wantSubstr:        []string{"DatabaseError.RecordNotFound", "Record not found."},
			forbidSubstr:      []string{"ResourceNotfound"},
		},
		{
			name:              "nil, err: RecordNotFound 404 with parent Data match keeps the original error",
			status:            http.StatusNotFound,
			body:              recordNotFoundBody,
			parentStatus:      http.StatusBadRequest,
			parentBody:        `{"code":"InvalidParameter.ApiId","message":"bad api id","data":"DatabaseError.RecordNotFound"}`,
			wantRouteNotFound: false,
			wantNotFoundError: true,
			wantSubstr:        []string{"DatabaseError.RecordNotFound", "Record not found."},
			forbidSubstr:      []string{"ResourceNotfound"},
		},
		{
			name:         "nil, err: DatabaseError prefix code keeps the original error",
			status:       http.StatusBadRequest,
			body:         `{"code":"DatabaseError","message":"database error"}`,
			wantSubstr:   []string{"DatabaseError", "database error"},
			forbidSubstr: []string{"ResourceNotfound"},
		},
		{
			name:       "nil, err: forbidden error is kept",
			status:     http.StatusForbidden,
			body:       `{"code":"Forbidden.NoPermission","message":"permission denied"}`,
			wantSubstr: []string{"Forbidden.NoPermission", "permission denied"},
		},
		{
			name:              "nil, NotFound.RouteNotFound stays NotFound",
			status:            http.StatusNotFound,
			body:              `{"code":"NotFound.RouteNotFound","message":"route not found"}`,
			wantRouteNotFound: true,
			wantNotFoundError: true,
		},
		{
			name:       "missing $.data",
			status:     http.StatusOK,
			body:       `{"code":"Ok"}`,
			wantSubstr: []string{routeID, "$.data"},
		},
		{
			name:       "null $.data",
			status:     http.StatusOK,
			body:       `{"code":"Ok","data":null}`,
			wantSubstr: []string{routeID, "$.data"},
		},
		{
			name:       "empty $.data object",
			status:     http.StatusOK,
			body:       `{"code":"Ok","data":{}}`,
			wantSubstr: []string{routeID, "$.data"},
		},
		{
			name:       "array $.data",
			status:     http.StatusOK,
			body:       `{"code":"Ok","data":[{"routeId":"r-1"}]}`,
			wantSubstr: []string{routeID, "$.data"},
		},
		{
			name:       "string $.data",
			status:     http.StatusOK,
			body:       `{"code":"Ok","data":"route-1"}`,
			wantSubstr: []string{routeID, "$.data"},
		},
		{
			name:       "number $.data",
			status:     http.StatusOK,
			body:       `{"code":"Ok","data":7}`,
			wantSubstr: []string{routeID, "$.data"},
		},
		{
			name:        "normal route object",
			status:      http.StatusOK,
			body:        `{"code":"Ok","data":{"routeId":"r-1","name":"route-name"}}`,
			wantRouteID: "r-1",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parentStatus, parentBody := tc.parentStatus, tc.parentBody
			if parentStatus == 0 {
				parentStatus, parentBody = http.StatusOK, parentExistsBody
			}
			client := newRouteDescribeUnitClient(t, tc.status, tc.body, parentStatus, parentBody)
			object, err := NewService(client).DescribeApigRoute(routeID)
			if tc.wantRouteID != "" {
				if err != nil {
					t.Fatalf("DescribeApigRoute() error = %v, want nil", err)
				}
				if got := object["routeId"]; got != tc.wantRouteID {
					t.Fatalf("DescribeApigRoute() object[routeId] = %v, want %q", got, tc.wantRouteID)
				}
				return
			}
			if err == nil {
				t.Fatalf("DescribeApigRoute() error = nil, want error")
			}
			if got := errs.IsProviderNotFound(err); got != tc.wantRouteNotFound {
				t.Fatalf("errs.IsProviderNotFound(%v) = %v, want %v", err, got, tc.wantRouteNotFound)
			}
			if got := errs.NotFoundError(err); got != tc.wantNotFoundError {
				t.Fatalf("errs.NotFoundError(%v) = %v, want %v", err, got, tc.wantNotFoundError)
			}
			for _, sub := range tc.wantSubstr {
				if !strings.Contains(err.Error(), sub) {
					t.Fatalf("error %q does not contain %q", err.Error(), sub)
				}
			}
			for _, sub := range tc.forbidSubstr {
				if strings.Contains(err.Error(), sub) {
					t.Fatalf("error %q must not contain %q", err.Error(), sub)
				}
			}
		})
	}
}

func TestUnitApigRouteDescribeSharesDeadlineWithParentLookup(t *testing.T) {
	const routeID = "http-api-1:route-1"
	const recordNotFoundBody = `{"code":"DatabaseError.RecordNotFound","message":"Record not found."}`
	var parentRequests atomic.Int32

	client := newRouteDescribeUnitHandlerClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if !strings.Contains(r.URL.Path, "/routes/") {
			parentRequests.Add(1)
			select {
			case <-time.After(2 * time.Second):
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(recordNotFoundBody))
			case <-r.Context().Done():
			}
			return
		}
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(recordNotFoundBody))
	}))

	started := time.Now()
	_, err := NewService(client).describeApigRoute(context.Background(), routeID, time.Second)
	elapsed := time.Since(started)
	if err == nil {
		t.Fatal("DescribeApigRoute() error = nil, want the original route error")
	}
	if errs.IsProviderNotFound(err) {
		t.Fatalf("DescribeApigRoute() error = %v, want unconfirmed parent absence to stay an ordinary error", err)
	}
	if !strings.Contains(err.Error(), "DatabaseError.RecordNotFound") {
		t.Fatalf("DescribeApigRoute() error = %q, want original route error code", err)
	}
	if elapsed >= 1600*time.Millisecond {
		t.Fatalf("DescribeApigRoute() took %s, parent lookup restarted the operation budget", elapsed)
	}
	if got := parentRequests.Load(); got != 1 {
		t.Fatalf("parent lookup requests = %d, want 1", got)
	}
}

// TestUnitApigRouteStateRefreshNotFoundHandling guards the deploy wait: the
// route NotFound classified by DescribeApigRoute counts as a gone route,
// including DatabaseError.RecordNotFound once the parent HTTP API lookup
// confirms the parent is gone; a distinct 404, an unconfirmed RecordNotFound
// or a payload error must fail the wait instead of returning an empty pending
// status.
func TestUnitApigRouteStateRefreshNotFoundHandling(t *testing.T) {
	const routeID = "http-api-1:route-1"
	const action = "/v1/http-apis/http-api-1/routes/route-1"
	const recordNotFoundBody = `{"code":"DatabaseError.RecordNotFound","message":"Record not found."}`
	const parentExistsBody = `{"code":"Ok","data":{"httpApiId":"http-api-1"}}`

	refresh := func(call func(id string) (map[string]interface{}, error)) (interface{}, string, error) {
		return (&Service{}).ApigRouteStateRefreshFuncWithApi(routeID, "deployStatus", []string{"DeployFailed"}, call)()
	}
	refreshWithClient := func(routeStatus int, routeBody string, parentStatus int, parentBody string) (interface{}, string, error) {
		svc := NewService(newRouteDescribeUnitClient(t, routeStatus, routeBody, parentStatus, parentBody))
		return svc.ApigRouteStateRefreshFunc(routeID, "deployStatus", []string{"DeployFailed"})()
	}

	t.Run("classified NotFound reports gone", func(t *testing.T) {
		_, status, err := refresh(func(id string) (map[string]interface{}, error) {
			return routeDescribeResult(id, action, nil, &tea.SDKError{
				Code:       tea.String("NotFound.RouteNotFound"),
				StatusCode: tea.Int(http.StatusNotFound),
				Message:    tea.String("route not found"),
			})
		})
		if err != nil {
			t.Fatalf("state refresh error = %v, want nil for NotFound", err)
		}
		if status != "" {
			t.Fatalf("state refresh status = %q, want empty for NotFound", status)
		}
	})

	t.Run("parent API RecordNotFound with parent verified gone reports gone", func(t *testing.T) {
		_, status, err := refreshWithClient(http.StatusNotFound, recordNotFoundBody, http.StatusNotFound, recordNotFoundBody)
		if err != nil {
			t.Fatalf("state refresh error = %v, want nil when the parent HTTP API is also gone", err)
		}
		if status != "" {
			t.Fatalf("state refresh status = %q, want empty for a route gone with its parent", status)
		}
	})

	t.Run("parent API RecordNotFound with parent still present fails the wait", func(t *testing.T) {
		rawErr := routeDescribeResultError(t, routeID, action, nil, &tea.SDKError{
			Code:       tea.String("DatabaseError.RecordNotFound"),
			StatusCode: tea.Int(http.StatusNotFound),
			Message:    tea.String("Record not found."),
		})
		if errs.IsProviderNotFound(rawErr) {
			t.Fatalf("expected errs.IsProviderNotFound to reject an uncorroborated parent API RecordNotFound")
		}
		_, _, err := refreshWithClient(http.StatusNotFound, recordNotFoundBody, http.StatusOK, parentExistsBody)
		if err == nil {
			t.Fatalf("state refresh error = nil, want failure while the parent HTTP API still exists")
		}
	})

	t.Run("parent API RecordNotFound with failed parent lookup fails the wait", func(t *testing.T) {
		_, _, err := refreshWithClient(http.StatusNotFound, recordNotFoundBody, http.StatusForbidden, `{"code":"AccessDenied","message":"denied"}`)
		if err == nil {
			t.Fatalf("state refresh error = nil, want failure when the parent lookup does not confirm absence")
		}
	})

	t.Run("non-RouteNotFound 404 fails the wait", func(t *testing.T) {
		rawErr := routeDescribeResultError(t, routeID, action, nil, &tea.SDKError{
			Code:       tea.String("InvalidHttpApiId"),
			StatusCode: tea.Int(http.StatusNotFound),
			Message:    tea.String("invalid http api"),
		})
		if !errs.NotFoundError(rawErr) {
			t.Fatalf("expected errs.NotFoundError to match the wrapped 404 cause")
		}
		if errs.IsProviderNotFound(rawErr) {
			t.Fatalf("expected errs.IsProviderNotFound to reject a non-RouteNotFound 404")
		}
		_, _, err := refresh(func(id string) (map[string]interface{}, error) {
			return nil, rawErr
		})
		if err == nil {
			t.Fatalf("state refresh error = nil, want failure for non-RouteNotFound 404")
		}
	})

	t.Run("payload error fails the wait", func(t *testing.T) {
		_, status, err := refresh(func(id string) (map[string]interface{}, error) {
			return routeDescribeResult(id, action, map[string]interface{}{"code": "Ok"}, nil)
		})
		if err == nil {
			t.Fatalf("state refresh error = nil, want failure for abnormal payload")
		}
		if status != "" {
			t.Fatalf("state refresh status = %q, want empty on error", status)
		}
	})

	t.Run("normal route status is read", func(t *testing.T) {
		object, status, err := refresh(func(id string) (map[string]interface{}, error) {
			return map[string]interface{}{"deployStatus": "Deployed"}, nil
		})
		if err != nil {
			t.Fatalf("state refresh error = %v, want nil", err)
		}
		if status != "Deployed" {
			t.Fatalf("state refresh status = %q, want Deployed", status)
		}
		if object == nil {
			t.Fatalf("state refresh object = nil, want route object")
		}
	})
}

func routeDescribeResultError(t *testing.T, id, action string, response map[string]interface{}, err error) error {
	t.Helper()
	object, callErr := routeDescribeResult(id, action, response, err)
	if callErr == nil {
		t.Fatalf("routeDescribeResult() error = nil, want error (object %v)", object)
	}
	return callErr
}

// TestUnitApigRouteReadPreservesStateOnNonRouteNotFound404 guards the route
// Read: a distinct 404 keeps the ID and returns the error, DatabaseError.
// RecordNotFound clears the ID only after the parent HTTP API lookup confirms
// the parent is gone, and the classified NotFound still clears the ID so
// Terraform can recreate the route.
func TestUnitApigRouteReadPreservesStateOnNonRouteNotFound404(t *testing.T) {
	const routeID = "http-api-1:route-1"
	const recordNotFoundBody = `{"code":"DatabaseError.RecordNotFound","message":"Record not found."}`
	const parentExistsBody = `{"code":"Ok","data":{"httpApiId":"http-api-1"}}`
	existing := func() *schema.ResourceData {
		d := ResourceRoute().Data(&terraform.InstanceState{ID: routeID, Attributes: map[string]string{"id": routeID}})
		if d.IsNewResource() {
			t.Fatalf("expected a non-new ResourceData")
		}
		return d
	}

	t.Run("non-RouteNotFound 404 keeps id and returns error", func(t *testing.T) {
		d := existing()
		client := newRouteDescribeUnitClient(t, http.StatusNotFound, `{"code":"InvalidHttpApiId","message":"invalid http api"}`, http.StatusOK, parentExistsBody)
		if err := resourceRouteRead(d, client); err == nil {
			t.Fatalf("resourceRouteRead() error = nil, want error")
		}
		if got := d.Id(); got != routeID {
			t.Fatalf("resourceRouteRead() id = %q, want %q preserved", got, routeID)
		}
	})

	t.Run("parent API RecordNotFound with parent verified gone clears id", func(t *testing.T) {
		d := existing()
		client := newRouteDescribeUnitClient(t, http.StatusNotFound, recordNotFoundBody, http.StatusNotFound, recordNotFoundBody)
		if err := resourceRouteRead(d, client); err != nil {
			t.Fatalf("resourceRouteRead() error = %v, want nil when the parent HTTP API is also gone", err)
		}
		if got := d.Id(); got != "" {
			t.Fatalf("resourceRouteRead() id = %q, want cleared for a route gone with its parent", got)
		}
	})

	t.Run("parent API RecordNotFound with parent still present keeps id and returns error", func(t *testing.T) {
		d := existing()
		client := newRouteDescribeUnitClient(t, http.StatusNotFound, recordNotFoundBody, http.StatusOK, parentExistsBody)
		if err := resourceRouteRead(d, client); err == nil {
			t.Fatalf("resourceRouteRead() error = nil, want error while the parent HTTP API still exists")
		}
		if got := d.Id(); got != routeID {
			t.Fatalf("resourceRouteRead() id = %q, want %q preserved", got, routeID)
		}
	})

	t.Run("parent API RecordNotFound with failed parent lookup keeps id and returns error", func(t *testing.T) {
		d := existing()
		client := newRouteDescribeUnitClient(t, http.StatusNotFound, recordNotFoundBody, http.StatusForbidden, `{"code":"AccessDenied","message":"denied"}`)
		if err := resourceRouteRead(d, client); err == nil {
			t.Fatalf("resourceRouteRead() error = nil, want error when the parent lookup does not confirm absence")
		}
		if got := d.Id(); got != routeID {
			t.Fatalf("resourceRouteRead() id = %q, want %q preserved", got, routeID)
		}
	})

	t.Run("parent API RecordNotFound with parent prefix code keeps id and returns error", func(t *testing.T) {
		d := existing()
		client := newRouteDescribeUnitClient(t, http.StatusNotFound, recordNotFoundBody, http.StatusBadRequest, `{"code":"DatabaseError","message":"database error"}`)
		if err := resourceRouteRead(d, client); err == nil {
			t.Fatalf("resourceRouteRead() error = nil, want error when the parent lookup only matches a prefix code")
		}
		if got := d.Id(); got != routeID {
			t.Fatalf("resourceRouteRead() id = %q, want %q preserved", got, routeID)
		}
	})

	t.Run("parent API RecordNotFound with parent Data match keeps id and returns error", func(t *testing.T) {
		d := existing()
		client := newRouteDescribeUnitClient(t, http.StatusNotFound, recordNotFoundBody, http.StatusBadRequest, `{"code":"InvalidParameter.ApiId","message":"bad api id","data":"DatabaseError.RecordNotFound"}`)
		if err := resourceRouteRead(d, client); err == nil {
			t.Fatalf("resourceRouteRead() error = nil, want error when the parent lookup only matches response Data")
		}
		if got := d.Id(); got != routeID {
			t.Fatalf("resourceRouteRead() id = %q, want %q preserved", got, routeID)
		}
	})

	t.Run("classified NotFound clears id", func(t *testing.T) {
		d := existing()
		client := newRouteDescribeUnitClient(t, http.StatusNotFound, `{"code":"NotFound.RouteNotFound","message":"route not found"}`, http.StatusOK, parentExistsBody)
		if err := resourceRouteRead(d, client); err != nil {
			t.Fatalf("resourceRouteRead() error = %v, want nil", err)
		}
		if got := d.Id(); got != "" {
			t.Fatalf("resourceRouteRead() id = %q, want cleared for NotFound", got)
		}
	})

	t.Run("new resource keeps id and returns error for a gone route", func(t *testing.T) {
		d := existing()
		d.MarkNewResource()
		client := newRouteDescribeUnitClient(t, http.StatusNotFound, `{"code":"NotFound.RouteNotFound","message":"route not found"}`, http.StatusOK, parentExistsBody)
		if err := resourceRouteRead(d, client); err == nil {
			t.Fatalf("resourceRouteRead() error = nil, want error for a new resource")
		}
		if got := d.Id(); got != routeID {
			t.Fatalf("resourceRouteRead() id = %q, want %q preserved for a new resource", got, routeID)
		}
	})
}
