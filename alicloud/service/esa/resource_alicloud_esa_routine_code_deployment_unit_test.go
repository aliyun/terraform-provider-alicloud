package esa

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func esaRoutineCodeDeploymentUnitFastCreatePolicy(t *testing.T) {
	t.Helper()
	old := esaRoutineCodeDeploymentCreatePolicy
	esaRoutineCodeDeploymentCreatePolicy.InitialBackoff = time.Millisecond
	esaRoutineCodeDeploymentCreatePolicy.BackoffStep = time.Millisecond
	esaRoutineCodeDeploymentCreatePolicy.MaxBackoff = time.Millisecond
	t.Cleanup(func() { esaRoutineCodeDeploymentCreatePolicy = old })
}

func esaRoutineCodeDeploymentUnitCreateResourceData(t *testing.T) *schema.ResourceData {
	t.Helper()
	return schema.TestResourceDataRaw(t, resourceAliCloudEsaRoutineCodeDeployment().Schema, map[string]interface{}{
		"routine_name": "routine-test",
		"env":          "staging",
		"strategy":     "percentage",
		"code_versions": []interface{}{
			map[string]interface{}{
				"code_version": "1",
				"percentage":   100,
			},
		},
	})
}

func esaRoutineCodeDeploymentUnitGetRoutineResponse() map[string]interface{} {
	return map[string]interface{}{
		"RequestId": "req-get-routine",
		"Envs": []interface{}{
			map[string]interface{}{
				"Env": "staging",
				"CodeDeploy": map[string]interface{}{
					"Strategy": "percentage",
					"DeployId": "deployment-1",
					"CodeVersions": []interface{}{
						map[string]interface{}{
							"CodeVersion": "1",
							"Percentage":  100,
						},
					},
				},
			},
		},
	}
}

func TestUnitAliCloudESARoutineCodeDeploymentCreateRetriesContractTransientCodes(t *testing.T) {
	esaRoutineCodeDeploymentUnitFastCreatePolicy(t)
	for _, code := range []string{"InternalException", "InternalOperationError", "RoutineUserServiceStatusHalt", "Site.ServiceBusy", "TooManyRequests", "LockFailed"} {
		t.Run(code, func(t *testing.T) {
			var createCalls, getRoutineCalls int32
			apiClient, _ := newEsaRoutineCodeDeploymentUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case "CreateRoutineCodeDeployment":
					if atomic.AddInt32(&createCalls, 1) == 1 {
						esaRoutineCodeDeploymentUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": code, "Message": "transient", "RequestId": "req-create"})
						return
					}
					if got := r.Form.Get("Name"); got != "routine-test" {
						t.Errorf("Create Name = %q, want routine-test", got)
					}
					if got := r.Form.Get("Env"); got != "staging" {
						t.Errorf("Create Env = %q, want staging", got)
					}
					if got := r.Form.Get("Strategy"); got != "percentage" {
						t.Errorf("Create Strategy = %q, want percentage", got)
					}
					var codeVersions []map[string]interface{}
					if err := json.Unmarshal([]byte(r.Form.Get("CodeVersions")), &codeVersions); err != nil {
						t.Errorf("decode CodeVersions: %v", err)
					} else if len(codeVersions) != 1 || codeVersions[0]["CodeVersion"] != "1" || codeVersions[0]["Percentage"] != float64(100) {
						t.Errorf("CodeVersions = %v, want one version 1 at 100 percent", codeVersions)
					}
					esaRoutineCodeDeploymentUnitJSON(t, w, http.StatusOK, map[string]interface{}{"DeploymentId": "deployment-1", "RequestId": "req-create"})
				case "GetRoutine":
					atomic.AddInt32(&getRoutineCalls, 1)
					if got := r.Form.Get("Name"); got != "routine-test" {
						t.Errorf("GetRoutine Name = %q, want routine-test", got)
					}
					esaRoutineCodeDeploymentUnitJSON(t, w, http.StatusOK, esaRoutineCodeDeploymentUnitGetRoutineResponse())
				default:
					esaRoutineCodeDeploymentUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction", "Message": r.Form.Get("Action")})
				}
			})
			d := esaRoutineCodeDeploymentUnitCreateResourceData(t)
			if err := resourceAliCloudEsaRoutineCodeDeploymentCreate(d, apiClient); err != nil {
				t.Fatalf("Create did not recover from %s: %v", code, err)
			}
			if got := atomic.LoadInt32(&createCalls); got != 2 {
				t.Fatalf("CreateRoutineCodeDeployment calls = %d, want 2", got)
			}
			if got := atomic.LoadInt32(&getRoutineCalls); got != 1 {
				t.Fatalf("GetRoutine calls = %d, want 1", got)
			}
			if d.Id() != "routine-test:staging" {
				t.Fatalf("resource id = %q, want routine-test:staging", d.Id())
			}
			if got := d.Get("deployment_id"); got != "deployment-1" {
				t.Fatalf("deployment_id = %v, want deployment-1", got)
			}
		})
	}
}

func TestUnitAliCloudESARoutineCodeDeploymentCreateTerminalErrorsFailFast(t *testing.T) {
	esaRoutineCodeDeploymentUnitFastCreatePolicy(t)
	cases := []struct {
		name   string
		status int
		code   string
	}{
		{name: "invalid parameter", status: http.StatusBadRequest, code: "InvalidParameter"},
		{name: "routine not exist", status: http.StatusBadRequest, code: "RoutineNotExist"},
		{name: "parameter not exist", status: http.StatusBadRequest, code: "ParameterNotExist"},
		{name: "depended by others", status: http.StatusBadRequest, code: "DependedByOthers"},
		{name: "efc inflight limit reached", status: http.StatusBadRequest, code: "EfcInflightLimitReached"},
		{name: "server internal error", status: http.StatusInternalServerError, code: "InternalError"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var createCalls, getRoutineCalls int32
			apiClient, _ := newEsaRoutineCodeDeploymentUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case "CreateRoutineCodeDeployment":
					atomic.AddInt32(&createCalls, 1)
					esaRoutineCodeDeploymentUnitJSON(t, w, c.status, map[string]interface{}{"Code": c.code, "Message": "rejected", "RequestId": "req-create"})
				case "GetRoutine":
					atomic.AddInt32(&getRoutineCalls, 1)
					esaRoutineCodeDeploymentUnitJSON(t, w, http.StatusOK, esaRoutineCodeDeploymentUnitGetRoutineResponse())
				default:
					esaRoutineCodeDeploymentUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction", "Message": r.Form.Get("Action")})
				}
			})
			d := esaRoutineCodeDeploymentUnitCreateResourceData(t)
			err := resourceAliCloudEsaRoutineCodeDeploymentCreate(d, apiClient)
			if err == nil {
				t.Fatalf("Create accepted %s", c.code)
			}
			if !strings.Contains(err.Error(), c.code) {
				t.Fatalf("error %q does not carry code %s", err.Error(), c.code)
			}
			if got := atomic.LoadInt32(&createCalls); got != 1 {
				t.Fatalf("CreateRoutineCodeDeployment calls = %d, want 1", got)
			}
			if got := atomic.LoadInt32(&getRoutineCalls); got != 0 {
				t.Fatalf("GetRoutine calls = %d, want 0", got)
			}
			if d.Id() != "" {
				t.Fatalf("failed Create kept resource id %q", d.Id())
			}
		})
	}
}

func TestUnitAliCloudESARoutineCodeDeploymentCreatePolicyClassification(t *testing.T) {
	policy := esaRoutineCodeDeploymentCreatePolicy.WithExtraCodes(
		"Site.ServiceBusy",
		"TooManyRequests",
		"LockFailed",
		"InternalException",
		"InternalOperationError",
		"RoutineUserServiceStatusHalt",
	)
	cases := []struct {
		name   string
		status int
		code   string
		want   helper.RetryErrorClass
	}{
		{name: "internal exception", status: http.StatusBadRequest, code: "InternalException", want: helper.RetryClassCustom},
		{name: "internal operation error", status: http.StatusBadRequest, code: "InternalOperationError", want: helper.RetryClassCustom},
		{name: "user service status halt", status: http.StatusBadRequest, code: "RoutineUserServiceStatusHalt", want: helper.RetryClassCustom},
		{name: "service busy", status: http.StatusBadRequest, code: "Site.ServiceBusy", want: helper.RetryClassCustom},
		{name: "too many requests", status: http.StatusBadRequest, code: "TooManyRequests", want: helper.RetryClassCustom},
		{name: "lock failed", status: http.StatusBadRequest, code: "LockFailed", want: helper.RetryClassCustom},
		{name: "invalid parameter", status: http.StatusBadRequest, code: "InvalidParameter", want: helper.RetryClassNonRetryable},
		{name: "routine not exist", status: http.StatusBadRequest, code: "RoutineNotExist", want: helper.RetryClassNonRetryable},
		{name: "parameter not exist", status: http.StatusBadRequest, code: "ParameterNotExist", want: helper.RetryClassNonRetryable},
		{name: "depended by others", status: http.StatusBadRequest, code: "DependedByOthers", want: helper.RetryClassNonRetryable},
		{name: "efc inflight limit reached", status: http.StatusBadRequest, code: "EfcInflightLimitReached", want: helper.RetryClassNonRetryable},
		{name: "throttling", status: http.StatusBadRequest, code: "Throttling", want: helper.RetryClassThrottling},
		{name: "server error", status: http.StatusInternalServerError, code: "InternalError", want: helper.RetryClassServer5xx},
		{name: "service unavailable", status: http.StatusServiceUnavailable, code: "ServiceUnavailable", want: helper.RetryClassTransientInfra},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := &tea.SDKError{Code: tea.String(c.code), Message: tea.String("fixture"), StatusCode: tea.Int(c.status)}
			if got := helper.ClassifyRetryError(err, policy.ExtraRetryable); got != c.want {
				t.Fatalf("ClassifyRetryError(%s) = %v, want %v", c.code, got, c.want)
			}
		})
	}
}

func newEsaRoutineCodeDeploymentUnitClient(t *testing.T, handler func(http.ResponseWriter, *http.Request)) (*client.AliyunClient, *int32) {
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
	apiClient, err := client.NewClient(&config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("esa", endpoint)
	return apiClient, &requests
}

func esaRoutineCodeDeploymentUnitJSON(t *testing.T, w http.ResponseWriter, status int, body map[string]interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if body == nil {
		body = map[string]interface{}{}
	}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Errorf("encode response: %v", err)
	}
}
