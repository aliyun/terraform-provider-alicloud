package ecs

// White-box unit test for alicloud_ecs_activation, split out of the external
// ecs_test file. This test calls unexported CRUD funcs (resourceEcsActivation
// Create/Read/Delete), newInstanceDiff and the mapMerge/String aliases, so it
// must live in the internal package ecs test binary (mirroring disk_unit_test.go).
// Provider().ResourcesMap / sharedClientForRegion are replaced with the
// package-internal unitTestProviderResources / unitTestSharedClientForRegion
// copies to avoid importing acctest (import cycle: alicloud -> service/ecs).

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
)

func TestUnitAccAlicloudEcsActivation(t *testing.T) {
	p := unitTestProviderResources()
	dInit, _ := schema.InternalMap(p["alicloud_ecs_activation"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_ecs_activation"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"instance_name":         "CreateEcsActivationValue",
		"instance_count":        10,
		"description":           "CreateEcsActivationValue",
		"time_to_live_in_hours": 4,
		"ip_address_range":      "CreateEcsActivationValue",
	}
	for key, value := range attributes {
		err := dInit.Set(key, value)
		assert.Nil(t, err)
		err = dExisted.Set(key, value)
		assert.Nil(t, err)
		if err != nil {
			log.Printf("[ERROR] the field %s setting error", key)
		}
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}

	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"ActivationList": []interface{}{
			map[string]interface{}{
				"InstanceName":      "CreateEcsActivationValue",
				"DeregisteredCount": "1",
				"InstanceCount":     "10",
				"Description":       "CreateEcsActivationValue",
				"CreationTime":      "CreateEcsActivationValue",
				"ActivationId":      "EcsActivationId",
				"RegisteredCount":   "1",
				"TimeToLiveInHours": "4",
				"Disabled":          "false",
				"IpAddressRange":    "CreateEcsActivationValue",
			},
		},
	}
	CreateMockResponse := map[string]interface{}{
		"ActivationId": "EcsActivationId",
	}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       helper.String(errorCode),
			Data:       helper.String(errorCode),
			Message:    helper.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	notFoundResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_ecs_activation", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}
	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceEcsActivationCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			if action == "CreateActivation" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						_, _ = successResponseMock(ReadMockResponseDiff)
						return CreateMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceEcsActivationCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_ecs_activation"].Schema).Data(dInit.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Read
	attributesDiff := map[string]interface{}{}
	diff, err := newInstanceDiff("alicloud_ecs_activation", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_ecs_activation"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			if action == "DescribeActivations" {
				switch errorCode {
				case "{}":
					return notFoundResponseMock(errorCode)
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceEcsActivationRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewEcsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceEcsActivationDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff = map[string]interface{}{}
	diff, err = newInstanceDiff("alicloud_ecs_activation", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_ecs_activation"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteActivation" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						ReadMockResponse = map[string]interface{}{}
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceEcsActivationDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "nil":
			assert.Nil(t, err)
		}
	}
}

// newActivationWireClient points the ECS endpoint at a local fixture so the real
// request serialization and retry transport run without cloud credentials.
func newActivationWireClient(t *testing.T, endpoint string) *tfclient.AliyunClient {
	t.Helper()
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").
		SetAccessKeyId("test-access-key-id").
		SetAccessKeySecret("test-access-key-secret"))
	if err != nil {
		t.Fatalf("build credential failed: %v", err)
	}
	endpoints := new(sync.Map)
	cfg := config.Config{
		AccessKey:            "test-access-key-id",
		SecretKey:            "test-access-key-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		SkipRegionValidation: true,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
	}
	wireClient, err := tfclient.NewClient(&cfg)
	if err != nil {
		t.Fatalf("build client failed: %v", err)
	}
	endpoints.Store("ecs", strings.TrimPrefix(endpoint, "http://"))
	return wireClient
}

func newActivationWireResourceData(t *testing.T, attributes map[string]interface{}) *schema.ResourceData {
	t.Helper()
	d, err := schema.InternalMap(unitTestProviderResources()["alicloud_ecs_activation"].Schema).Data(nil, nil)
	if err != nil {
		t.Fatalf("build resource data failed: %v", err)
	}
	d.MarkNewResource()
	for key, value := range attributes {
		if err := d.Set(key, value); err != nil {
			t.Fatalf("set %s failed: %v", key, err)
		}
	}
	return d
}

// useFastEcsActivationRetry shrinks only the backoff durations so the real
// retry budgets still run without waiting seconds per retry.
func useFastEcsActivationRetry(t *testing.T) {
	t.Helper()
	original := ecsActivationCreateRetryExecutor
	t.Cleanup(func() { ecsActivationCreateRetryExecutor = original })
	ecsActivationCreateRetryExecutor = func(ctx context.Context, timeout time.Duration, policy helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
		policy.InitialBackoff = time.Millisecond
		policy.BackoffStep = time.Millisecond
		policy.MaxBackoff = 2 * time.Millisecond
		return helper.RetryWithPolicy(ctx, timeout, policy, call)
	}
}

func TestUnitEcsActivationCreateRetriesResourceGroupConflict(t *testing.T) {
	useFastEcsActivationRetry(t)
	var mu sync.Mutex
	createCalls := 0
	var clientTokens []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "CreateActivation":
			mu.Lock()
			createCalls++
			call := createCalls
			clientTokens = append(clientTokens, r.Form.Get("ClientToken"))
			mu.Unlock()
			if got := r.Form.Get("ResourceGroupId"); got != "rg-target" {
				t.Errorf("CreateActivation ResourceGroupId = %q, want rg-target", got)
			}
			if call == 1 {
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(`{"Code":"InvalidStatus.ResourceGroup","Message":"The resource group is being created or deleted."}`))
				return
			}
			_, _ = w.Write([]byte(`{"ActivationId":"act-rg","ActivationCode":"code-rg"}`))
		case "DescribeActivations":
			if got := r.Form.Get("ActivationId"); got != "act-rg" {
				t.Errorf("DescribeActivations ActivationId = %q, want act-rg", got)
			}
			_, _ = w.Write([]byte(`{"ActivationList":[{"ActivationId":"act-rg","Description":"after-retry","ResourceGroupId":"rg-target","Disabled":false,"InstanceCount":10,"TimeToLiveInHours":4}]}`))
		default:
			t.Errorf("unexpected action %s", r.Form.Get("Action"))
		}
	}))
	defer server.Close()

	d := newActivationWireResourceData(t, map[string]interface{}{
		"resource_group_id":     "rg-target",
		"instance_count":        10,
		"description":           "after-retry",
		"time_to_live_in_hours": 4,
	})
	if err := resourceEcsActivationCreate(d, newActivationWireClient(t, server.URL)); err != nil {
		t.Fatalf("create must retry the transient resource-group conflict: %v", err)
	}
	mu.Lock()
	calls := createCalls
	tokens := append([]string(nil), clientTokens...)
	mu.Unlock()
	if calls != 2 {
		t.Fatalf("CreateActivation calls = %d, want 2 (one transient 403 then success)", calls)
	}
	if len(tokens) != 2 || tokens[0] == "" || tokens[0] != tokens[1] || len(tokens[0]) > 64 {
		t.Fatalf("CreateActivation must reuse one ASCII ClientToken across retries: %q", tokens)
	}
	if d.Id() != "act-rg" {
		t.Fatalf("resource ID = %q, want act-rg", d.Id())
	}
	if got := d.Get("activation_code").(string); got != "code-rg" {
		t.Fatalf("activation_code = %q, want code-rg", got)
	}
	if got := d.Get("resource_group_id").(string); got != "rg-target" {
		t.Fatalf("resource_group_id = %q, want rg-target", got)
	}
}

func TestUnitEcsActivationCreateRetryGatePrecision(t *testing.T) {
	useFastEcsActivationRetry(t)
	cases := []struct {
		name       string
		httpStatus int
		code       string
		message    string
		failures   int
		wantCalls  int
		wantErr    bool
	}{
		{name: "exact conflict retried then succeeds", httpStatus: http.StatusForbidden, code: "InvalidStatus.ResourceGroup", message: "resource group is being created", failures: 1, wantCalls: 2},
		{name: "idempotent request still processing", httpStatus: http.StatusForbidden, code: "IdempotentProcessing", message: "previous request is still processing", failures: 1, wantCalls: 2},
		{name: "prefix code is not enough", httpStatus: http.StatusForbidden, code: "InvalidStatus", message: "resource group is being created", failures: 1, wantCalls: 1, wantErr: true},
		{name: "code only in message is not enough", httpStatus: http.StatusForbidden, code: "OperationDenied", message: "denied: InvalidStatus.ResourceGroup", failures: 1, wantCalls: 1, wantErr: true},
		{name: "same code with another status", httpStatus: http.StatusBadRequest, code: "InvalidStatus.ResourceGroup", message: "resource group is being created", failures: 1, wantCalls: 1, wantErr: true},
		{name: "server error retried with client token", httpStatus: http.StatusInternalServerError, code: "InternalError.Dispatch", message: "dispatch failed", failures: 1, wantCalls: 2},
		{name: "two server errors then success", httpStatus: http.StatusInternalServerError, code: "InternalError.Dispatch", message: "dispatch failed", failures: 2, wantCalls: 3},
		{name: "activation quota rejection is terminal", httpStatus: http.StatusBadRequest, code: "ActivationCount.ExceedLimit", message: "regional activation quota exhausted", failures: 1, wantCalls: 1, wantErr: true},
		{name: "resource group conflict retries are bounded", httpStatus: http.StatusForbidden, code: "InvalidStatus.ResourceGroup", message: "resource group is being created", failures: 99, wantCalls: 1 + ecsActivationCreateMaxConflictRetries, wantErr: true},
		{name: "server error retries are bounded", httpStatus: http.StatusInternalServerError, code: "InternalError.Dispatch", message: "dispatch failed", failures: 99, wantCalls: 1 + ecsActivationCreateMaxServer5xxRetries, wantErr: true},
		{name: "ordinary denial is not replayed", httpStatus: http.StatusForbidden, code: "OperationDenied", message: "denied", failures: 1, wantCalls: 1, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			createCalls := 0
			var clientTokens []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request form: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "CreateActivation":
					mu.Lock()
					createCalls++
					call := createCalls
					clientTokens = append(clientTokens, r.Form.Get("ClientToken"))
					mu.Unlock()
					if call <= tc.failures {
						w.WriteHeader(tc.httpStatus)
						_, _ = w.Write([]byte(fmt.Sprintf(`{"Code":%q,"Message":%q}`, tc.code, tc.message)))
						return
					}
					_, _ = w.Write([]byte(`{"ActivationId":"act-retry","ActivationCode":"code-retry"}`))
				case "DescribeActivations":
					_, _ = w.Write([]byte(`{"ActivationList":[{"ActivationId":"act-retry","Disabled":false,"InstanceCount":10,"TimeToLiveInHours":4}]}`))
				default:
					t.Errorf("unexpected action %s", r.Form.Get("Action"))
				}
			}))
			defer server.Close()

			d := newActivationWireResourceData(t, map[string]interface{}{"resource_group_id": "rg-target"})
			err := resourceEcsActivationCreate(d, newActivationWireClient(t, server.URL))
			mu.Lock()
			calls := createCalls
			tokens := append([]string(nil), clientTokens...)
			mu.Unlock()
			if calls != tc.wantCalls {
				t.Fatalf("CreateActivation calls = %d, want %d (err=%v)", calls, tc.wantCalls, err)
			}
			if tc.wantErr && err == nil {
				t.Fatal("expected create to fail after the bounded attempts")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("expected the transient failure to converge: %v", err)
			}
			if len(tokens) != tc.wantCalls || tokens[0] == "" || len(tokens[0]) > 64 {
				t.Fatalf("CreateActivation ClientToken is missing or invalid: %q", tokens)
			}
			for _, token := range tokens[1:] {
				if token != tokens[0] {
					t.Fatalf("ClientToken changed between attempts: %q", tokens)
				}
			}
		})
	}
}

// TestUnitEcsActivationDescribePaginationGuards proves that an unfinished
// traversal is an error, never a NotFound that could clear a live activation.
func TestUnitEcsActivationDescribePaginationGuards(t *testing.T) {
	var mu sync.Mutex
	calls := map[string]int{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
		}
		activationId := r.Form.Get("ActivationId")
		mu.Lock()
		calls[activationId]++
		page := calls[activationId]
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch activationId {
		case "act-loop":
			_, _ = w.Write([]byte(`{"ActivationList":[{"ActivationId":"act-a"}],"NextToken":"page-2"}`))
		case "act-beyond":
			_, _ = w.Write([]byte(fmt.Sprintf(`{"ActivationList":[{"ActivationId":"act-a"}],"NextToken":"page-%d"}`, page+1)))
		default:
			t.Errorf("unexpected activation id %s", activationId)
		}
	}))
	defer server.Close()

	svc := Service{newActivationWireClient(t, server.URL)}

	object, err := svc.DescribeEcsActivation("act-loop")
	if object != nil || err == nil || errs.NotFoundError(err) {
		t.Fatalf("repeated NextToken must be a pagination error, not NotFound: object=%v err=%v", object, err)
	}

	object, err = svc.DescribeEcsActivation("act-beyond")
	if object != nil || err == nil || errs.NotFoundError(err) {
		t.Fatalf("exhausting the page guard must be an error, not NotFound: object=%v err=%v", object, err)
	}
	mu.Lock()
	loopCalls := calls["act-loop"]
	beyondCalls := calls["act-beyond"]
	mu.Unlock()
	if loopCalls != 2 {
		t.Fatalf("repeated token must stop after the second page, got %d calls", loopCalls)
	}
	if beyondCalls != ecsActivationDescribeMaxPages {
		t.Fatalf("page guard calls = %d, want %d", beyondCalls, ecsActivationDescribeMaxPages)
	}
}

// TestUnitEcsActivationDescribeSelectsTargetAcrossPages pins the identity chain
// of the collection read: the serialized request carries the target ActivationId,
// a target that is not the first item is still selected, and a target absent from
// every page is NotFound instead of binding another activation.
func TestUnitEcsActivationDescribeSelectsTargetAcrossPages(t *testing.T) {
	type describeRequest struct {
		activationId string
		nextToken    string
		maxResults   string
	}
	var mu sync.Mutex
	var requests []describeRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
		}
		if got := r.Form.Get("Action"); got != "DescribeActivations" {
			t.Errorf("unexpected action %s", got)
		}
		activationId := r.Form.Get("ActivationId")
		nextToken := r.Form.Get("NextToken")
		mu.Lock()
		requests = append(requests, describeRequest{activationId: activationId, nextToken: nextToken, maxResults: r.Form.Get("MaxResults")})
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch activationId {
		case "act-b":
			_, _ = w.Write([]byte(`{"ActivationList":[{"ActivationId":"act-a","Description":"other-first"},{"ActivationId":"act-b","Description":"target-b","ResourceGroupId":"rg-b","Disabled":true}]}`))
		case "act-c":
			if nextToken == "" {
				_, _ = w.Write([]byte(`{"ActivationList":[{"ActivationId":"act-a","Description":"other-first"}],"NextToken":"page-2"}`))
				return
			}
			_, _ = w.Write([]byte(`{"ActivationList":[{"ActivationId":"act-c","Description":"target-c"}]}`))
		case "act-missing":
			_, _ = w.Write([]byte(`{"ActivationList":[{"ActivationId":"act-a","Description":"other-first"}]}`))
		case "act-deleted":
			if nextToken == "" {
				_, _ = w.Write([]byte(`{"ActivationList":[{"ActivationId":"act-a"}],"NextToken":"page-2"}`))
				return
			}
			_, _ = w.Write([]byte(`{"ActivationList":[{"ActivationId":"act-other"}]}`))
		default:
			t.Errorf("unexpected activation id %s", activationId)
		}
	}))
	defer server.Close()

	svc := Service{newActivationWireClient(t, server.URL)}
	snapshot := func() []describeRequest {
		mu.Lock()
		defer mu.Unlock()
		return append([]describeRequest(nil), requests...)
	}

	object, err := svc.DescribeEcsActivation("act-b")
	if err != nil {
		t.Fatalf("target B exists in the returned collection: %v", err)
	}
	if fmt.Sprint(object["Description"]) != "target-b" || fmt.Sprint(object["ResourceGroupId"]) != "rg-b" {
		t.Fatalf("selected the wrong activation: %v", object)
	}
	if got := snapshot(); len(got) != 1 || got[0].activationId != "act-b" {
		t.Fatalf("serialized request must carry the target ActivationId: %+v", got)
	}

	object, err = svc.DescribeEcsActivationWithContext(context.Background(), "act-c", 30*time.Second)
	if err != nil || fmt.Sprint(object["Description"]) != "target-c" {
		t.Fatalf("target on a later page must be selected, object=%v err=%v", object, err)
	}
	if got := snapshot(); len(got) != 3 || got[1].nextToken != "" || got[2].nextToken != "page-2" || got[2].activationId != "act-c" {
		t.Fatalf("pagination must keep the target identity and follow NextToken: %+v", got)
	}

	object, err = svc.DescribeEcsActivation("act-missing")
	if object != nil || !errs.NotFoundError(err) {
		t.Fatalf("missing target must be NotFound while another activation stays in the collection, object=%v err=%v", object, err)
	}

	object, err = svc.DescribeEcsActivation("act-deleted")
	if object != nil || !errs.NotFoundError(err) {
		t.Fatalf("deleted target must be NotFound after traversing every page, object=%v err=%v", object, err)
	}
	got := snapshot()
	if len(got) != 6 {
		t.Fatalf("unexpected DescribeActivations request count: %+v", got)
	}
	for _, request := range got {
		if request.activationId == "" {
			t.Fatalf("serialized request lost ActivationId: %+v", got)
		}
		if request.maxResults != "50" {
			t.Fatalf("MaxResults must stay within the documented upper bound 50: %+v", got)
		}
	}
}

func TestUnitEcsActivationCreateRetriesTransportFailureWithStableClientToken(t *testing.T) {
	useFastEcsActivationRetry(t)
	var mu sync.Mutex
	createCalls := 0
	var clientTokens []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "CreateActivation":
			mu.Lock()
			createCalls++
			call := createCalls
			clientTokens = append(clientTokens, r.Form.Get("ClientToken"))
			mu.Unlock()
			if call > 1 {
				_, _ = w.Write([]byte(`{"ActivationId":"act-transport","ActivationCode":"code-transport"}`))
				return
			}
			hijacker, ok := w.(http.Hijacker)
			if !ok {
				t.Error("response writer cannot hijack the connection")
				return
			}
			conn, _, err := hijacker.Hijack()
			if err != nil {
				t.Errorf("hijack failed: %v", err)
				return
			}
			_ = conn.Close()
		case "DescribeActivations":
			_, _ = w.Write([]byte(`{"ActivationList":[{"ActivationId":"act-transport","Disabled":false,"InstanceCount":10,"TimeToLiveInHours":4}]}`))
		default:
			t.Errorf("unexpected action %s", r.Form.Get("Action"))
		}
	}))
	defer server.Close()

	d := newActivationWireResourceData(t, map[string]interface{}{"resource_group_id": "rg-target"})
	if err := resourceEcsActivationCreate(d, newActivationWireClient(t, server.URL)); err != nil {
		t.Fatalf("expected the idempotent create to recover after a transport failure: %v", err)
	}
	mu.Lock()
	calls := createCalls
	tokens := append([]string(nil), clientTokens...)
	mu.Unlock()
	if calls != 2 {
		t.Fatalf("CreateActivation calls = %d, want 2", calls)
	}
	if len(tokens) != 2 || tokens[0] == "" || tokens[0] != tokens[1] {
		t.Fatalf("CreateActivation must reuse its ClientToken after a transport failure: %q", tokens)
	}
}

func TestUnitAccAlicloudEcsActivationInstanceNameValidation(t *testing.T) {
	p := unitTestProviderResources()
	validateFunc := p["alicloud_ecs_activation"].Schema["instance_name"].ValidateFunc
	assert.NotNil(t, validateFunc)

	for _, name := range []string{"ab", strings.Repeat("a", 50)} {
		_, errs := validateFunc(name, "instance_name")
		assert.Empty(t, errs, name)
	}
	for _, name := range []string{"a", strings.Repeat("a", 51)} {
		_, errs := validateFunc(name, "instance_name")
		assert.NotEmpty(t, errs, name)
	}
	_, errs := validateFunc("a", "instance_name")
	if assert.Len(t, errs, 1) {
		assert.Contains(t, errs[0].Error(), "The name must be `2` to `50` characters in length")
	}
}
