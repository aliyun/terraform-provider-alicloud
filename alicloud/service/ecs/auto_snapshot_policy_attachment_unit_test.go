package ecs

// White-box CRUD tests use an isolated loopback ECS endpoint instead of cloud credentials or gomonkey transport patches.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	testterraform "github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

type autoSnapshotPolicyAttachmentDescribeRequest struct {
	action     string
	policyID   string
	diskIDs    string
	regionID   string
	maxResults string
	nextToken  string
}

type autoSnapshotPolicyAttachmentActionError struct {
	status int
	body   string
	before func(*http.Request)
}

func autoSnapshotPolicyAttachmentFormValue(values map[string][]string, key string) string {
	for formKey, formValues := range values {
		if strings.EqualFold(formKey, key) && len(formValues) > 0 {
			return formValues[0]
		}
	}
	return ""
}

func autoSnapshotPolicyAttachmentAssociationPage(disks []string, nextToken string) string {
	items := make([]string, 0, len(disks))
	for _, disk := range disks {
		items = append(items, fmt.Sprintf(`{"AutoSnapshotPolicyId":"asp-1","DiskId":"%s"}`, disk))
	}
	page := fmt.Sprintf(`{"RequestId":"rid","AutoSnapshotPolicyAssociations":{"AutoSnapshotPolicyAssociation":[%s]}}`, strings.Join(items, ","))
	if nextToken == "" {
		return page
	}
	return strings.TrimSuffix(page, "}") + fmt.Sprintf(`,"NextToken":"%s"}`, nextToken)
}

func newAutoSnapshotPolicyAttachmentCreateData(t *testing.T, timeout time.Duration) *schema.ResourceData {
	t.Helper()
	resource := resourceAliCloudEcsAutoSnapshotPolicyAttachment()
	resource.Timeouts.Create = schema.DefaultTimeout(timeout)
	d := resource.Data(&terraform.InstanceState{Attributes: map[string]string{
		"auto_snapshot_policy_id": "asp-1",
		"disk_id":                 "d-b",
	}})
	d.MarkNewResource()
	return d
}

func assertAutoSnapshotPolicyAttachmentActions(t *testing.T, calls []autoSnapshotPolicyAttachmentDescribeRequest, expected ...string) {
	t.Helper()
	if len(calls) != len(expected) {
		t.Fatalf("action count = %d, want %d: %#v", len(calls), len(expected), calls)
	}
	for i, action := range expected {
		if calls[i].action != action {
			t.Errorf("action[%d] = %q, want %q", i, calls[i].action, action)
		}
	}
}

func newAutoSnapshotPolicyAttachmentTestClient(t *testing.T, describeResponses []string, onDescribe func(n int), actionErrors map[string][]autoSnapshotPolicyAttachmentActionError, maxRetryTimeoutSeconds ...int) (*tfclient.AliyunClient, func() []autoSnapshotPolicyAttachmentDescribeRequest) {
	t.Helper()
	var mu sync.Mutex
	var calls []autoSnapshotPolicyAttachmentDescribeRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		call := autoSnapshotPolicyAttachmentDescribeRequest{
			action:     autoSnapshotPolicyAttachmentFormValue(r.Form, "Action"),
			policyID:   autoSnapshotPolicyAttachmentFormValue(r.Form, "AutoSnapshotPolicyId"),
			diskIDs:    autoSnapshotPolicyAttachmentFormValue(r.Form, "DiskIds"),
			regionID:   autoSnapshotPolicyAttachmentFormValue(r.Form, "RegionId"),
			maxResults: autoSnapshotPolicyAttachmentFormValue(r.Form, "MaxResults"),
			nextToken:  autoSnapshotPolicyAttachmentFormValue(r.Form, "NextToken"),
		}
		mu.Lock()
		calls = append(calls, call)
		describeIndex := -1
		actionCount := 0
		describeCount := 0
		for _, prior := range calls {
			if prior.action == call.action {
				actionCount++
			}
			if prior.action == "DescribeAutoSnapshotPolicyAssociations" {
				describeCount++
			}
		}
		if call.action == "DescribeAutoSnapshotPolicyAssociations" {
			describeIndex = describeCount - 1
		}
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		if actionErrorSequence, ok := actionErrors[call.action]; ok && len(actionErrorSequence) > 0 {
			errorIndex := actionCount - 1
			if errorIndex >= len(actionErrorSequence) {
				errorIndex = len(actionErrorSequence) - 1
			}
			actionError := actionErrorSequence[errorIndex]
			if actionError.before != nil {
				actionError.before(r)
			}
			w.WriteHeader(actionError.status)
			fmt.Fprint(w, actionError.body)
			return
		}
		switch call.action {
		case "DescribeAutoSnapshotPolicyAssociations":
			if onDescribe != nil {
				onDescribe(describeCount)
			}
			if describeIndex >= 0 && describeIndex < len(describeResponses) {
				fmt.Fprint(w, describeResponses[describeIndex])
				return
			}
			fmt.Fprint(w, autoSnapshotPolicyAttachmentAssociationPage(nil, ""))
		default:
			fmt.Fprint(w, `{"RequestId":"rid"}`)
		}
	}))
	t.Cleanup(server.Close)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	rawClient := newAutoSnapshotPolicyAttachmentRawClient(t, endpoint, maxRetryTimeoutSeconds...)

	getCalls := func() []autoSnapshotPolicyAttachmentDescribeRequest {
		mu.Lock()
		defer mu.Unlock()
		out := make([]autoSnapshotPolicyAttachmentDescribeRequest, len(calls))
		copy(out, calls)
		return out
	}
	return rawClient, getCalls
}

func newAutoSnapshotPolicyAttachmentRawClient(t *testing.T, endpoint string, maxRetryTimeoutSeconds ...int) *tfclient.AliyunClient {
	t.Helper()
	t.Setenv("NO_PROXY", "127.0.0.1,"+endpoint)
	t.Setenv("no_proxy", "127.0.0.1,"+endpoint)

	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").
		SetAccessKeyId("test-access-key-id").
		SetAccessKeySecret("test-access-key-secret"))
	if err != nil {
		t.Fatalf("build credential failed: %v", err)
	}
	endpoints := new(sync.Map)
	config := config.Config{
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
	if len(maxRetryTimeoutSeconds) > 0 {
		config.MaxRetryTimeout = maxRetryTimeoutSeconds[0]
	}
	rawClient, err := tfclient.NewClient(&config)
	if err != nil {
		t.Fatalf("build client failed: %v", err)
	}
	endpoints.Store("ecs", endpoint)
	return rawClient
}

func TestUnitAliCloudECSAutoSnapshotPolicyAttachment(t *testing.T) {
	resourceSchema := unitTestProviderResources()["alicloud_ecs_auto_snapshot_policy_attachment"].Schema
	previousVisibilityDelay := ecsAutoSnapshotPolicyAttachmentVisibilityDelay
	previousVisibilityPollInterval := ecsAutoSnapshotPolicyAttachmentVisibilityPollInterval
	previousWritePolicy := ecsAutoSnapshotPolicyAttachmentWritePolicy
	ecsAutoSnapshotPolicyAttachmentVisibilityDelay = time.Millisecond
	ecsAutoSnapshotPolicyAttachmentVisibilityPollInterval = time.Millisecond
	ecsAutoSnapshotPolicyAttachmentWritePolicy = func() helper.RetryPolicy {
		policy := helper.DefaultWritePolicy()
		policy.InitialBackoff = time.Millisecond
		policy.BackoffStep = time.Millisecond
		policy.MaxBackoff = time.Millisecond
		return policy
	}
	t.Cleanup(func() {
		ecsAutoSnapshotPolicyAttachmentVisibilityDelay = previousVisibilityDelay
		ecsAutoSnapshotPolicyAttachmentVisibilityPollInterval = previousVisibilityPollInterval
		ecsAutoSnapshotPolicyAttachmentWritePolicy = previousWritePolicy
	})
	newData := func(newResource bool) *schema.ResourceData {
		d := schema.TestResourceDataRaw(t, resourceSchema, map[string]interface{}{
			"auto_snapshot_policy_id": "asp-1",
			"disk_id":                 "d-b",
		})
		d.SetId("asp-1:d-b")
		if newResource {
			d.MarkNewResource()
		}
		return d
	}
	t.Run("ApplyOutcomeUnknownClassification", func(t *testing.T) {
		tests := []struct {
			name string
			err  error
			want bool
		}{
			{name: "RequestNotSent", err: fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, context.Canceled), want: false},
			{name: "RejectedResponse", err: fmt.Errorf("%w: %w", tfclient.ErrRpcRejectedResponse, context.DeadlineExceeded), want: false},
			{name: "Unreadable2xx", err: &tfclient.UnreadableResponseError{StatusCode: http.StatusOK, Cause: fmt.Errorf("%w: empty body", tfclient.ErrUnreadableResponse)}, want: true},
			{name: "Unreadable408", err: &tfclient.UnreadableResponseError{StatusCode: http.StatusRequestTimeout, Cause: fmt.Errorf("%w: empty body", tfclient.ErrUnreadableResponse)}, want: true},
			{name: "Unreadable400", err: fmt.Errorf("%w: status 400: empty body", tfclient.ErrRpcRejectedResponse), want: false},
			{name: "CanceledAfterDispatch", err: context.Canceled, want: true},
			{name: "DeadlineAfterDispatch", err: context.DeadlineExceeded, want: true},
			{name: "Terminal", err: fmt.Errorf("terminal business rejection"), want: false},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				if got := ecsAutoSnapshotPolicyAttachmentApplyOutcomeUnknown(tc.err); got != tc.want {
					t.Errorf("ApplyOutcomeUnknown() = %v, want %v", got, tc.want)
				}
			})
		}
	})

	t.Run("CreateRejectsCallbackEntryAfterExecutorReturn", func(t *testing.T) {
		previousRetry := ecsAutoSnapshotPolicyAttachmentApplyRetryWithPolicy
		previousApply := ecsAutoSnapshotPolicyAttachmentApply
		releaseCallback := make(chan struct{})
		callbackResult := make(chan error, 1)
		rpcCalls := 0
		ecsAutoSnapshotPolicyAttachmentApply = func(ctx context.Context, client *tfclient.AliyunClient, action string, query, request map[string]interface{}) (map[string]interface{}, error) {
			rpcCalls++
			return nil, context.Canceled
		}
		ecsAutoSnapshotPolicyAttachmentApplyRetryWithPolicy = func(ctx context.Context, timeout time.Duration, policy helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
			go func() {
				<-releaseCallback
				_, err := call()
				callbackResult <- err
			}()
			return nil, context.DeadlineExceeded
		}
		t.Cleanup(func() {
			ecsAutoSnapshotPolicyAttachmentApplyRetryWithPolicy = previousRetry
			ecsAutoSnapshotPolicyAttachmentApply = previousApply
		})
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, nil)
		d := newAutoSnapshotPolicyAttachmentCreateData(t, 2*time.Second)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient); err == nil || !strings.Contains(err.Error(), "context deadline exceeded") {
			t.Fatalf("error = %v, want executor deadline", err)
		}
		close(releaseCallback)
		select {
		case err := <-callbackResult:
			if err == nil || !strings.Contains(err.Error(), "rpc request was not sent") {
				t.Errorf("late callback error = %v, want not-sent sentinel", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("late callback did not finish")
		}
		if rpcCalls != 0 {
			t.Errorf("RPC calls = %d, want no dispatch after executor return", rpcCalls)
		}
		if d.Id() != "" {
			t.Errorf("id = %q, want empty", d.Id())
		}
		if calls := getCalls(); len(calls) != 0 {
			t.Errorf("unexpected late actions: %#v", calls)
		}
	})

	t.Run("CreateBackoffExpiryAfterDefiniteThrottlingStaysFailFast", func(t *testing.T) {
		previousRetry := ecsAutoSnapshotPolicyAttachmentApplyRetryWithPolicy
		previousApply := ecsAutoSnapshotPolicyAttachmentApply
		rpcCalls := 0
		ecsAutoSnapshotPolicyAttachmentApply = func(ctx context.Context, client *tfclient.AliyunClient, action string, query, request map[string]interface{}) (map[string]interface{}, error) {
			rpcCalls++
			return nil, &tea.SDKError{Code: tea.String("Throttling"), Message: tea.String("request is throttled")}
		}
		ecsAutoSnapshotPolicyAttachmentApplyRetryWithPolicy = func(ctx context.Context, timeout time.Duration, policy helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
			_, callErr := call()
			if callErr == nil {
				t.Fatal("expected definite Throttling response")
			}
			return nil, context.DeadlineExceeded
		}
		t.Cleanup(func() {
			ecsAutoSnapshotPolicyAttachmentApplyRetryWithPolicy = previousRetry
			ecsAutoSnapshotPolicyAttachmentApply = previousApply
		})
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, nil)
		d := newAutoSnapshotPolicyAttachmentCreateData(t, 2*time.Second)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient); err == nil || !strings.Contains(err.Error(), "context deadline exceeded") {
			t.Fatalf("error = %v, want parent deadline after definite Throttling", err)
		}
		if rpcCalls != 1 {
			t.Errorf("RPC calls = %d, want one definite response", rpcCalls)
		}
		if d.Id() != "" {
			t.Errorf("id = %q, want empty", d.Id())
		}
		if calls := getCalls(); len(calls) != 0 {
			t.Errorf("unexpected recovery actions: %#v", calls)
		}
	})

	t.Run("CreateRealBackoffParentCancellationAfterThrottlingStaysFailFast", func(t *testing.T) {
		previousWritePolicy := ecsAutoSnapshotPolicyAttachmentWritePolicy
		previousApply := ecsAutoSnapshotPolicyAttachmentApply
		previousWriteContext := ecsAutoSnapshotPolicyAttachmentCreateWriteContext
		applyReturned := make(chan struct{})
		rpcCalls := 0
		ecsAutoSnapshotPolicyAttachmentWritePolicy = func() helper.RetryPolicy {
			policy := helper.DefaultWritePolicy()
			policy.InitialBackoff = 10 * time.Second
			policy.BackoffStep = 10 * time.Second
			policy.MaxBackoff = 10 * time.Second
			return policy
		}
		ecsAutoSnapshotPolicyAttachmentApply = func(ctx context.Context, client *tfclient.AliyunClient, action string, query, request map[string]interface{}) (map[string]interface{}, error) {
			rpcCalls++
			close(applyReturned)
			return nil, &tea.SDKError{Code: tea.String("Throttling"), Message: tea.String("request is throttled")}
		}
		var cancelWrite context.CancelFunc
		ecsAutoSnapshotPolicyAttachmentCreateWriteContext = func(opCtx context.Context) (context.Context, context.CancelFunc) {
			writeCtx, cancel := previousWriteContext(opCtx)
			cancelWrite = cancel
			return writeCtx, cancel
		}
		t.Cleanup(func() {
			ecsAutoSnapshotPolicyAttachmentWritePolicy = previousWritePolicy
			ecsAutoSnapshotPolicyAttachmentApply = previousApply
			ecsAutoSnapshotPolicyAttachmentCreateWriteContext = previousWriteContext
		})
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, nil)
		d := newAutoSnapshotPolicyAttachmentCreateData(t, 10*time.Second)
		createResult := make(chan error, 1)
		go func() {
			createResult <- resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient)
		}()
		select {
		case <-applyReturned:
		case <-time.After(2 * time.Second):
			t.Fatal("initial Throttling response did not return")
		}
		<-time.After(50 * time.Millisecond)
		cancelWrite()
		if err := <-createResult; err == nil || !strings.Contains(err.Error(), "context canceled") {
			t.Fatalf("error = %v, want parent cancellation during real backoff", err)
		}
		if rpcCalls != 1 {
			t.Errorf("RPC calls = %d, want only the initial Apply", rpcCalls)
		}
		if d.Id() != "" {
			t.Errorf("id = %q, want empty", d.Id())
		}
		if calls := getCalls(); len(calls) != 0 {
			t.Errorf("unexpected recovery actions: %#v", calls)
		}
	})

	t.Run("CreateRpcSentinelResponsesStayFailFast", func(t *testing.T) {
		tests := []struct {
			name string
			err  error
			text string
		}{
			{name: "RequestNotSent", err: fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, context.Canceled), text: "rpc request was not sent"},
			{name: "RejectedResponse", err: fmt.Errorf("%w: %w", tfclient.ErrRpcRejectedResponse, context.DeadlineExceeded), text: "rpc request was rejected"},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				previousApply := ecsAutoSnapshotPolicyAttachmentApply
				rpcCalls := 0
				ecsAutoSnapshotPolicyAttachmentApply = func(ctx context.Context, client *tfclient.AliyunClient, action string, query, request map[string]interface{}) (map[string]interface{}, error) {
					rpcCalls++
					return nil, tc.err
				}
				t.Cleanup(func() {
					ecsAutoSnapshotPolicyAttachmentApply = previousApply
				})
				rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, nil)
				d := newAutoSnapshotPolicyAttachmentCreateData(t, 2*time.Second)
				if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient); err == nil || !strings.Contains(err.Error(), tc.text) {
					t.Fatalf("error = %v, want original %s", err, tc.text)
				}
				if rpcCalls != 1 {
					t.Errorf("RPC calls = %d, want one", rpcCalls)
				}
				if d.Id() != "" {
					t.Errorf("id = %q, want empty", d.Id())
				}
				if calls := getCalls(); len(calls) != 0 {
					t.Errorf("unexpected recovery actions: %#v", calls)
				}
			})
		}
	})

	t.Run("CreateZeroDurationExpiresBeforeApply", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, nil)
		d := newAutoSnapshotPolicyAttachmentCreateData(t, 0)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient); err == nil || !strings.Contains(err.Error(), "context deadline exceeded") {
			t.Fatalf("error = %v, want zero-duration deadline", err)
		}
		if d.Id() != "" {
			t.Errorf("id = %q, want empty", d.Id())
		}
		if calls := getCalls(); len(calls) != 0 {
			t.Fatalf("actions = %#v, want no Apply or Read", calls)
		}
	})

	t.Run("CreateNormal", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, []string{
			autoSnapshotPolicyAttachmentAssociationPage([]string{"d-b"}, ""),
		}, nil, nil)
		d := newData(true)
		assert.Nil(t, resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient))
		assert.Equal(t, "asp-1:d-b", d.Id())
		assertAutoSnapshotPolicyAttachmentActions(t, getCalls(), "ApplyAutoSnapshotPolicy", "DescribeAutoSnapshotPolicyAssociations")
	})
	t.Run("CreateRecoversUnreadableApplyResponse", func(t *testing.T) {
		tests := []struct {
			name   string
			status int
			body   string
		}{
			{name: "EmptyBody", status: http.StatusOK, body: ""},
			{name: "NonObjectJSON", status: http.StatusOK, body: `[]`},
			{name: "RequestTimeout", status: http.StatusRequestTimeout, body: ""},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
					"ApplyAutoSnapshotPolicy": {
						{status: tc.status, body: tc.body},
					},
					"DescribeAutoSnapshotPolicyAssociations": {
						{status: http.StatusOK, body: autoSnapshotPolicyAttachmentAssociationPage([]string{"d-b"}, "")},
					},
				})
				d := newAutoSnapshotPolicyAttachmentCreateData(t, 2*time.Second)
				if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient); err != nil {
					t.Fatalf("create should recover an unreadable Apply response: %v", err)
				}
				if d.Id() != "asp-1:d-b" {
					t.Errorf("id = %q, want recovered association ID", d.Id())
				}
				assertAutoSnapshotPolicyAttachmentActions(t, getCalls(), "ApplyAutoSnapshotPolicy", "DescribeAutoSnapshotPolicyAssociations")
			})
		}
	})
	t.Run("CreateUnreadableRejectedResponseStaysFailFast", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
			"ApplyAutoSnapshotPolicy": {
				{status: http.StatusBadRequest, body: ""},
			},
		})
		d := newAutoSnapshotPolicyAttachmentCreateData(t, 2*time.Second)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient); err == nil {
			t.Fatal("create should preserve an unreadable rejection as a definite failure")
		}
		if d.Id() != "" {
			t.Errorf("id = %q, want empty after explicit rejection", d.Id())
		}
		assertAutoSnapshotPolicyAttachmentActions(t, getCalls(), "ApplyAutoSnapshotPolicy")
	})
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
			"ApplyAutoSnapshotPolicy": {
				{status: http.StatusBadRequest, body: `{"Code":"loadEndpoint error","Message":"loadEndpoint error"}`},
			},
		})
		d := newData(true)
		assert.NotNil(t, resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient))
		assertAutoSnapshotPolicyAttachmentActions(t, getCalls(), "ApplyAutoSnapshotPolicy")
	})
	t.Run("CreateAbnormal", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
			"ApplyAutoSnapshotPolicy": {
				{status: http.StatusBadRequest, body: `{"Code":"Throttling","Message":"throttling"}`},
				{status: http.StatusBadRequest, body: `{"Code":"NonRetryableError","Message":"non retryable"}`},
			},
		})
		d := newData(true)
		assert.NotNil(t, resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient))
		assertAutoSnapshotPolicyAttachmentActions(t, getCalls(), "ApplyAutoSnapshotPolicy", "ApplyAutoSnapshotPolicy")
	})
	t.Run("CreateNonRetryableError", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
			"ApplyAutoSnapshotPolicy": {
				{status: http.StatusBadRequest, body: `{"Code":"NonRetryableError","Message":"non retryable"}`},
			},
		})
		d := newData(true)
		assert.NotNil(t, resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient))
		assertAutoSnapshotPolicyAttachmentActions(t, getCalls(), "ApplyAutoSnapshotPolicy")
	})
	t.Run("DeleteMockNormal", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, nil)
		d := newData(false)
		assert.Nil(t, resourceAliCloudEcsAutoSnapshotPolicyAttachmentDelete(d, rawClient))
		assertAutoSnapshotPolicyAttachmentActions(t, getCalls(), "CancelAutoSnapshotPolicy")
	})
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
			"CancelAutoSnapshotPolicy": {
				{status: http.StatusBadRequest, body: `{"Code":"loadEndpoint error","Message":"loadEndpoint error"}`},
			},
		})
		d := newData(false)
		assert.NotNil(t, resourceAliCloudEcsAutoSnapshotPolicyAttachmentDelete(d, rawClient))
		assertAutoSnapshotPolicyAttachmentActions(t, getCalls(), "CancelAutoSnapshotPolicy")
	})
	t.Run("DeleteMockAbnormal", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
			"CancelAutoSnapshotPolicy": {
				{status: http.StatusBadRequest, body: `{"Code":"Throttling","Message":"throttling"}`},
				{status: http.StatusBadRequest, body: `{"Code":"NonRetryableError","Message":"non retryable"}`},
			},
		})
		d := newData(false)
		assert.NotNil(t, resourceAliCloudEcsAutoSnapshotPolicyAttachmentDelete(d, rawClient))
		assertAutoSnapshotPolicyAttachmentActions(t, getCalls(), "CancelAutoSnapshotPolicy", "CancelAutoSnapshotPolicy")
	})
	t.Run("ReadDescribeEcsAutoSnapshotPolicyAttachmentNotFound", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, []string{
			autoSnapshotPolicyAttachmentAssociationPage(nil, ""),
		}, nil, nil)
		d := newData(false)
		assert.Nil(t, resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient))
		assert.Empty(t, d.Id())
		assertAutoSnapshotPolicyAttachmentActions(t, getCalls(), "DescribeAutoSnapshotPolicyAssociations")
	})
	t.Run("ReadDescribeAutoSnapshotPolicyAttachmentAbnormal", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
			"DescribeAutoSnapshotPolicyAssociations": {
				{status: http.StatusBadRequest, body: `{"Code":"NonRetryableError","Message":"non retryable"}`},
			},
		})
		d := newData(false)
		assert.NotNil(t, resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient))
		assert.Equal(t, "asp-1:d-b", d.Id())
		assertAutoSnapshotPolicyAttachmentActions(t, getCalls(), "DescribeAutoSnapshotPolicyAssociations")
	})
	t.Run("Read", testUnitAliCloudECSAutoSnapshotPolicyAttachmentRead)
}

func TestUnitAliCloudECSAutoSnapshotPolicyAttachmentDelete(t *testing.T) {
	const (
		policyID = "sp-unit-multi-policy"
		diskID   = "d-unit-multi-policy"
	)
	tests := []struct {
		name       string
		id         string
		wantErr    bool
		wantPolicy string
		wantDisk   string
	}{
		{
			name:       "multi-policy disk cancels only the policy carried by the state ID",
			id:         policyID + ":" + diskID,
			wantPolicy: policyID,
			wantDisk:   diskID,
		},
		{name: "missing separator", id: policyID + "-" + diskID, wantErr: true},
		{name: "empty policy id", id: ":" + diskID, wantErr: true},
		{name: "empty disk id", id: policyID + ":", wantErr: true},
		{name: "only separator", id: ":", wantErr: true},
		{name: "extra separator", id: policyID + ":" + diskID + ":extra", wantErr: true},
		{name: "empty id", id: "", wantErr: true},
		{name: "whitespace policy id", id: " :" + diskID, wantErr: true},
		{name: "whitespace disk id", id: policyID + ": ", wantErr: true},
		{name: "padded policy id", id: " " + policyID + ":" + diskID, wantErr: true},
		{name: "padded disk id", id: policyID + ":" + diskID + " ", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, nil)
			d := schema.TestResourceDataRaw(t, unitTestProviderResources()["alicloud_ecs_auto_snapshot_policy_attachment"].Schema, map[string]interface{}{})
			d.SetId(tt.id)
			err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentDelete(d, rawClient)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an Invalid Resource Id error for %q, got nil", tt.id)
				}
				if !strings.Contains(err.Error(), "Invalid Resource Id") {
					t.Fatalf("error = %v, want an Invalid Resource Id error", err)
				}
				if got := len(getCalls()); got != 0 {
					t.Fatalf("requests = %d, want 0 for malformed ID %q", got, tt.id)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			calls := getCalls()
			if len(calls) != 1 {
				t.Fatalf("requests = %d, want 1", len(calls))
			}
			if calls[0].action != "CancelAutoSnapshotPolicy" {
				t.Errorf("Action = %q, want CancelAutoSnapshotPolicy", calls[0].action)
			}
			if calls[0].policyID != tt.wantPolicy {
				t.Errorf("autoSnapshotPolicyId = %q, want %q", calls[0].policyID, tt.wantPolicy)
			}
			if want := `["` + tt.wantDisk + `"]`; calls[0].diskIDs != want {
				t.Errorf("diskIds = %q, want %q", calls[0].diskIDs, want)
			}
			if calls[0].regionID != "cn-hangzhou" {
				t.Errorf("regionId = %q, want cn-hangzhou", calls[0].regionID)
			}
		})
	}
}

// testUnitAliCloudECSAutoSnapshotPolicyAttachmentRead exercises collection reads with an isolated loopback endpoint.
func testUnitAliCloudECSAutoSnapshotPolicyAttachmentRead(t *testing.T) {
	resourceSchema := unitTestProviderResources()["alicloud_ecs_auto_snapshot_policy_attachment"].Schema
	previousVisibilityDelay := ecsAutoSnapshotPolicyAttachmentVisibilityDelay
	ecsAutoSnapshotPolicyAttachmentVisibilityDelay = time.Millisecond
	t.Cleanup(func() {
		ecsAutoSnapshotPolicyAttachmentVisibilityDelay = previousVisibilityDelay
	})

	newData := func(t *testing.T) *schema.ResourceData {
		t.Helper()
		d := schema.TestResourceDataRaw(t, resourceSchema, map[string]interface{}{
			"auto_snapshot_policy_id": "asp-1",
			"disk_id":                 "d-b",
		})
		d.SetId("asp-1:d-b")
		return d
	}

	t.Run("SelectsTargetAfterEarlierAssociation", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, []string{autoSnapshotPolicyAttachmentAssociationPage([]string{"d-a", "d-b"}, "")}, nil, nil)
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err != nil {
			t.Fatalf("read failed: %v", err)
		}
		if got := d.Get("disk_id").(string); got != "d-b" {
			t.Errorf("disk_id = %q, want d-b (must not take the first association)", got)
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want asp-1:d-b (Read must succeed for the selected association)", d.Id())
		}
		calls := getCalls()
		if len(calls) != 1 {
			t.Fatalf("describe calls = %d, want 1", len(calls))
		}
		call := calls[0]
		if call.action != "DescribeAutoSnapshotPolicyAssociations" {
			t.Errorf("action = %q, want DescribeAutoSnapshotPolicyAssociations", call.action)
		}
		if call.policyID != "asp-1" {
			t.Errorf("AutoSnapshotPolicyId = %q, want asp-1", call.policyID)
		}
		if call.regionID != "cn-hangzhou" {
			t.Errorf("RegionId = %q, want cn-hangzhou", call.regionID)
		}
		if call.maxResults != "100" {
			t.Errorf("MaxResults = %q, want 100", call.maxResults)
		}
		if call.nextToken != "" {
			t.Errorf("first page NextToken = %q, want empty", call.nextToken)
		}
	})

	t.Run("NotFoundWhenOnlyOtherAssociationRemains", func(t *testing.T) {
		rawClient, _ := newAutoSnapshotPolicyAttachmentTestClient(t, []string{autoSnapshotPolicyAttachmentAssociationPage([]string{"d-a"}, "")}, nil, nil)
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err != nil {
			t.Fatalf("read should clear a missing attachment, got error: %v", err)
		}
		if d.Id() != "" {
			t.Errorf("id = %q, want cleared when the target disk is absent", d.Id())
		}
		if got := d.Get("disk_id").(string); got == "d-a" {
			t.Errorf("disk_id was bound to the wrong association %q", got)
		}
	})

	t.Run("PaginatesToTargetOnLaterPage", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, []string{
			autoSnapshotPolicyAttachmentAssociationPage([]string{"d-a"}, "tok-2"),
			autoSnapshotPolicyAttachmentAssociationPage([]string{"d-b"}, ""),
		}, nil, nil)
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err != nil {
			t.Fatalf("read failed: %v", err)
		}
		if got := d.Get("disk_id").(string); got != "d-b" {
			t.Errorf("disk_id = %q, want d-b from the second page", got)
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want asp-1:d-b (later page must satisfy the Read, not clear it)", d.Id())
		}
		calls := getCalls()
		if len(calls) != 2 {
			t.Fatalf("describe calls = %d, want 2", len(calls))
		}
		if calls[0].nextToken != "" {
			t.Errorf("first page NextToken = %q, want empty", calls[0].nextToken)
		}
		if calls[1].nextToken != "tok-2" {
			t.Errorf("second page NextToken = %q, want tok-2", calls[1].nextToken)
		}
	})

	t.Run("SkipsMalformedUnrelatedItemsAndFindsTarget", func(t *testing.T) {
		rawClient, _ := newAutoSnapshotPolicyAttachmentTestClient(t, []string{`{"AutoSnapshotPolicyAssociations":{"AutoSnapshotPolicyAssociation":[null,{"AutoSnapshotPolicyId":"asp-1"},{"DiskId":null},{"DiskId":123},{"DiskId":"d-a"},{"AutoSnapshotPolicyId":"asp-1","DiskId":"d-b"}]}}`}, nil, nil)
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err != nil {
			t.Fatalf("read should skip unrelated malformed entries and return the valid target: %v", err)
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want asp-1:d-b", d.Id())
		}
		if got := d.Get("auto_snapshot_policy_id").(string); got != "asp-1" {
			t.Errorf("auto_snapshot_policy_id = %q, want asp-1", got)
		}
		if got := d.Get("disk_id").(string); got != "d-b" {
			t.Errorf("disk_id = %q, want d-b", got)
		}
		if got := d.Get("region_id").(string); got != "cn-hangzhou" {
			t.Errorf("region_id = %q, want cn-hangzhou", got)
		}
	})

	t.Run("SkipsMalformedEarlierPageAndFindsTargetOnLaterPage", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, []string{
			`{"AutoSnapshotPolicyAssociations":{"AutoSnapshotPolicyAssociation":[null,{"AutoSnapshotPolicyId":"asp-1"}]},"NextToken":"tok-2"}`,
			autoSnapshotPolicyAttachmentAssociationPage([]string{"d-b"}, ""),
		}, nil, nil)
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err != nil {
			t.Fatalf("read should continue past a malformed earlier page: %v", err)
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want asp-1:d-b from the later page", d.Id())
		}
		calls := getCalls()
		if len(calls) != 2 {
			t.Fatalf("describe calls = %d, want 2", len(calls))
		}
		if calls[1].nextToken != "tok-2" {
			t.Errorf("second page NextToken = %q, want tok-2", calls[1].nextToken)
		}
	})

	t.Run("MismatchedPolicyIdentityDoesNotClearState", func(t *testing.T) {
		rawClient, _ := newAutoSnapshotPolicyAttachmentTestClient(t, []string{`{"AutoSnapshotPolicyAssociations":{"AutoSnapshotPolicyAssociation":[{"AutoSnapshotPolicyId":"asp-other","DiskId":"d-b"}]}}`}, nil, nil)
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err == nil {
			t.Fatal("expected a conflicting target identity to fail rather than clear state")
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want preserved on conflicting identity", d.Id())
		}
	})

	t.Run("SkipsMismatchedPolicyAndFindsValidTarget", func(t *testing.T) {
		rawClient, _ := newAutoSnapshotPolicyAttachmentTestClient(t, []string{`{"AutoSnapshotPolicyAssociations":{"AutoSnapshotPolicyAssociation":[{"AutoSnapshotPolicyId":"asp-other","DiskId":"d-b"},{"AutoSnapshotPolicyId":"asp-1","DiskId":"d-b"}]}}`}, nil, nil)
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err != nil {
			t.Fatalf("read should continue past a conflicting entry and return the valid target: %v", err)
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want the valid target association", d.Id())
		}
		if got := d.Get("auto_snapshot_policy_id").(string); got != "asp-1" {
			t.Errorf("auto_snapshot_policy_id = %q, want asp-1", got)
		}
	})

	t.Run("OtherDiskWithConflictingPolicyDoesNotClearState", func(t *testing.T) {
		rawClient, _ := newAutoSnapshotPolicyAttachmentTestClient(t, []string{`{"AutoSnapshotPolicyAssociations":{"AutoSnapshotPolicyAssociation":[{"AutoSnapshotPolicyId":"asp-other","DiskId":"d-a"}]}}`}, nil, nil)
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err == nil {
			t.Fatal("expected a response inconsistent with the policy filter to fail rather than clear state")
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want preserved on filter-inconsistent response", d.Id())
		}
	})

	t.Run("MalformedNonTargetPolicyIdentityDoesNotClearState", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			item string
		}{
			{name: "missing", item: `{"DiskId":"d-a"}`},
			{name: "null", item: `{"AutoSnapshotPolicyId":null,"DiskId":"d-a"}`},
			{name: "empty", item: `{"AutoSnapshotPolicyId":"","DiskId":"d-a"}`},
			{name: "wrong_type", item: `{"AutoSnapshotPolicyId":123,"DiskId":"d-a"}`},
		} {
			t.Run(tc.name, func(t *testing.T) {
				rawClient, _ := newAutoSnapshotPolicyAttachmentTestClient(t, []string{`{"AutoSnapshotPolicyAssociations":{"AutoSnapshotPolicyAssociation":[` + tc.item + `]}}`}, nil, nil)
				d := newData(t)
				if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err == nil {
					t.Fatal("expected malformed non-target policy identity to fail rather than clear state")
				}
				if d.Id() != "asp-1:d-b" {
					t.Errorf("id = %q, want preserved on malformed non-target identity", d.Id())
				}
			})
		}
	})

	t.Run("OtherDiskWithConflictingPolicyBeforeValidTargetDoesNotBlock", func(t *testing.T) {
		rawClient, _ := newAutoSnapshotPolicyAttachmentTestClient(t, []string{`{"AutoSnapshotPolicyAssociations":{"AutoSnapshotPolicyAssociation":[{"AutoSnapshotPolicyId":"asp-other","DiskId":"d-a"},{"AutoSnapshotPolicyId":"asp-1","DiskId":"d-b"}]}}`}, nil, nil)
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err != nil {
			t.Fatalf("read should continue past a filter-inconsistent entry and return the valid target: %v", err)
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want the valid target association", d.Id())
		}
	})

	t.Run("NotFoundAfterExhaustingPages", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, []string{
			autoSnapshotPolicyAttachmentAssociationPage([]string{"d-a"}, "tok-2"),
			autoSnapshotPolicyAttachmentAssociationPage([]string{"d-c"}, ""),
		}, nil, nil)
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err != nil {
			t.Fatalf("read should clear a missing attachment, got error: %v", err)
		}
		if d.Id() != "" {
			t.Errorf("id = %q, want cleared after exhausting pages without the target", d.Id())
		}
		if calls := getCalls(); len(calls) != 2 {
			t.Fatalf("describe calls = %d, want 2", len(calls))
		}
	})

	// The paginated Read shares one deadline across pages. Once the parent budget
	// ends, a page that still advertises NextToken must not trigger another request.
	t.Run("ExpiredBudgetStopsBeforeNextPage", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, []string{
			autoSnapshotPolicyAttachmentAssociationPage([]string{"d-a"}, "tok-2"),
		}, func(n int) {
			if n == 1 {
				cancel()
			}
		}, nil)
		service := ServiceV2{client: rawClient}
		if _, err := service.describeEcsAutoSnapshotPolicyAttachment(ctx, "asp-1:d-b"); err == nil {
			t.Fatal("expected an error once the shared budget is exhausted")
		}
		if calls := getCalls(); len(calls) != 1 {
			t.Fatalf("describe calls = %d, want 1 (no second page after the budget ended)", len(calls))
		}
	})

	t.Run("ReadMapsBusinessNotFoundCodeToMissingAttachment", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
			"DescribeAutoSnapshotPolicyAssociations": {{status: http.StatusBadRequest, body: `{"Code":"InvalidAutoSnapshotPolicyId.NotFound","Message":"policy deleted"}`}},
		})
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err != nil {
			t.Fatalf("read should treat the business NotFound code as missing, got %v", err)
		}
		if d.Id() != "" {
			t.Errorf("id = %q, want cleared for the business NotFound code", d.Id())
		}
		if calls := getCalls(); len(calls) != 1 {
			t.Fatalf("describe calls = %d, want 1 without retrying NotFound", len(calls))
		}
	})

	t.Run("DeleteMapsBusinessNotFoundCodeToIdempotentSuccess", func(t *testing.T) {
		rawClient, _ := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
			"CancelAutoSnapshotPolicy": {{status: http.StatusBadRequest, body: `{"Code":"InvalidDiskId.NotFound","Message":"disk deleted"}`}},
		})
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentDelete(d, rawClient); err != nil {
			t.Fatalf("delete should be idempotent for the business NotFound code, got %v", err)
		}
	})

	t.Run("DeleteMapsDeletedPolicyCodeToIdempotentSuccess", func(t *testing.T) {
		rawClient, _ := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
			"CancelAutoSnapshotPolicy": {{status: http.StatusForbidden, body: `{"Code":"InvalidOperation.SnapshotPolicyHasDeleted","Message":"policy deleted"}`}},
		})
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentDelete(d, rawClient); err != nil {
			t.Fatalf("delete should be idempotent when the policy is already deleted, got %v", err)
		}
	})

	t.Run("ReadMapsDiskNotFoundCodeToMissingAttachment", func(t *testing.T) {
		rawClient, _ := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
			"DescribeAutoSnapshotPolicyAssociations": {{status: http.StatusBadRequest, body: `{"Code":"InvalidDiskId.NotFound","Message":"disk deleted"}`}},
		})
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err != nil {
			t.Fatalf("read should treat the disk NotFound code as missing, got %v", err)
		}
		if d.Id() != "" {
			t.Errorf("id = %q, want cleared for the disk NotFound code", d.Id())
		}
	})

	t.Run("TerminalBusinessCodesRejectBroadMatches", func(t *testing.T) {
		tests := []struct {
			name     string
			action   string
			status   int
			code     string
			message  string
			isDelete bool
		}{
			{name: "ReadParentPolicyCode", action: "DescribeAutoSnapshotPolicyAssociations", status: http.StatusBadRequest, code: "InvalidAutoSnapshotPolicyId", message: "invalid policy"},
			{name: "ReadParentDiskCode", action: "DescribeAutoSnapshotPolicyAssociations", status: http.StatusBadRequest, code: "InvalidDiskId", message: "invalid disk"},
			{name: "ReadUnrelatedCodeWithNotFoundInData", action: "DescribeAutoSnapshotPolicyAssociations", status: http.StatusBadRequest, code: "InvalidParameter", message: "InvalidAutoSnapshotPolicyId.NotFound"},
			{name: "ReadRegionNotFoundHTTP404", action: "DescribeAutoSnapshotPolicyAssociations", status: http.StatusNotFound, code: "InvalidRegionId.NotFound", message: "region is invalid"},
			{name: "ReadPermissionError", action: "DescribeAutoSnapshotPolicyAssociations", status: http.StatusForbidden, code: "AccessDenied", message: "access denied"},
			{name: "DeleteUnrelatedCodeWithNotFoundInData", action: "CancelAutoSnapshotPolicy", status: http.StatusBadRequest, code: "InvalidParameter", message: "InvalidDiskId.NotFound", isDelete: true},
			{name: "DeleteParentOperationCode", action: "CancelAutoSnapshotPolicy", status: http.StatusBadRequest, code: "InvalidOperation", message: "invalid operation", isDelete: true},
			{name: "DeleteParentDiskCode", action: "CancelAutoSnapshotPolicy", status: http.StatusBadRequest, code: "InvalidDiskId", message: "invalid disk", isDelete: true},
			{name: "DeleteUnrelatedCodeWithDeletedPolicyInData", action: "CancelAutoSnapshotPolicy", status: http.StatusBadRequest, code: "InvalidOperation.Other", message: "InvalidOperation.SnapshotPolicyHasDeleted", isDelete: true},
			{name: "DeleteRegionNotFoundHTTP404", action: "CancelAutoSnapshotPolicy", status: http.StatusNotFound, code: "InvalidRegionId.NotFound", message: "region is invalid", isDelete: true},
			{name: "DeletePermissionError", action: "CancelAutoSnapshotPolicy", status: http.StatusForbidden, code: "AccessDenied", message: "access denied", isDelete: true},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
					tc.action: {{status: tc.status, body: fmt.Sprintf(`{"Code":%q,"Message":%q}`, tc.code, tc.message)}},
				})
				d := newData(t)
				var err error
				if tc.isDelete {
					err = resourceAliCloudEcsAutoSnapshotPolicyAttachmentDelete(d, rawClient)
				} else {
					err = resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient)
				}
				if err == nil {
					t.Fatalf("expected %s %s to remain an error", tc.action, tc.code)
				}
				if d.Id() != "asp-1:d-b" {
					t.Errorf("id = %q, want preserved on non-terminal error", d.Id())
				}
				if !tc.isDelete {
					if calls := getCalls(); len(calls) != 1 {
						t.Fatalf("describe calls = %d, want 1 without retrying terminal errors", len(calls))
					}
				}
			})
		}
	})

	t.Run("MaxRetryTimeoutBoundsPersistentThrottling", func(t *testing.T) {
		previousWritePolicy := ecsAutoSnapshotPolicyAttachmentWritePolicy
		previousReadPolicy := ecsAutoSnapshotPolicyAttachmentReadPolicy
		shortenBackoff := func(policy helper.RetryPolicy) helper.RetryPolicy {
			policy.InitialBackoff = 20 * time.Millisecond
			policy.BackoffStep = 20 * time.Millisecond
			policy.MaxBackoff = 20 * time.Millisecond
			return policy
		}
		ecsAutoSnapshotPolicyAttachmentWritePolicy = func() helper.RetryPolicy {
			return shortenBackoff(helper.DefaultWritePolicy())
		}
		ecsAutoSnapshotPolicyAttachmentReadPolicy = func() helper.RetryPolicy {
			return shortenBackoff(helper.DefaultReadPolicy())
		}
		t.Cleanup(func() {
			ecsAutoSnapshotPolicyAttachmentWritePolicy = previousWritePolicy
			ecsAutoSnapshotPolicyAttachmentReadPolicy = previousReadPolicy
		})
		tests := []struct {
			name      string
			action    string
			operation string
		}{
			{name: "Create", action: "ApplyAutoSnapshotPolicy", operation: "create"},
			{name: "Read", action: "DescribeAutoSnapshotPolicyAssociations", operation: "read"},
			{name: "Delete", action: "CancelAutoSnapshotPolicy", operation: "delete"},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
					tc.action: {{status: http.StatusBadRequest, body: `{"Code":"Throttling","Message":"request is throttled"}`}},
				}, 1)
				d := newData(t)
				if tc.operation == "create" {
					d = newAutoSnapshotPolicyAttachmentCreateData(t, 4*time.Second)
				}
				started := time.Now()
				var err error
				switch tc.operation {
				case "create":
					err = resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient)
				case "read":
					err = resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient)
				case "delete":
					err = resourceAliCloudEcsAutoSnapshotPolicyAttachmentDelete(d, rawClient)
				}
				elapsed := time.Since(started)
				if err == nil {
					t.Fatal("persistent throttling must remain an error")
				}
				if elapsed < 500*time.Millisecond || elapsed >= 8*time.Second {
					t.Errorf("elapsed = %v, want the configured 1s retry cap rather than fail-fast or the lifecycle timeout", elapsed)
				}
				calls := getCalls()
				if len(calls) < 2 {
					t.Fatalf("calls = %d, want at least 2 attempts before the retry cap", len(calls))
				}
				for i, call := range calls {
					if call.action != tc.action {
						t.Errorf("action[%d] = %q, want %q", i, call.action, tc.action)
					}
				}
				if tc.operation == "create" {
					if d.Id() != "" {
						t.Errorf("id = %q, want empty when only definite Throttling responses precede expiry", d.Id())
					}
				} else if d.Id() != "asp-1:d-b" {
					t.Errorf("id = %q, want preserved after retry exhaustion", d.Id())
				}
			})
		}
	})

	t.Run("CreateRetriesInitiallyMissingAssociationUntilVisible", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, []string{
			autoSnapshotPolicyAttachmentAssociationPage(nil, ""),
			autoSnapshotPolicyAttachmentAssociationPage([]string{"d-b"}, ""),
		}, nil, nil)
		d := newAutoSnapshotPolicyAttachmentCreateData(t, 20*time.Second)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient); err != nil {
			t.Fatalf("create should wait for the new association to become visible, got %v", err)
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want preserved after eventual visibility", d.Id())
		}
		if got := d.Get("disk_id").(string); got != "d-b" {
			t.Errorf("disk_id = %q, want d-b", got)
		}
		calls := getCalls()
		if len(calls) != 3 {
			t.Fatalf("actions = %d, want 3 (Apply, initial NotFound, visible Read)", len(calls))
		}
		for i, action := range []string{"ApplyAutoSnapshotPolicy", "DescribeAutoSnapshotPolicyAssociations", "DescribeAutoSnapshotPolicyAssociations"} {
			if calls[i].action != action {
				t.Errorf("action[%d] = %q, want %q", i, calls[i].action, action)
			}
		}
	})

	t.Run("CreateRetriesBusinessNotFoundUntilVisible", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
			"DescribeAutoSnapshotPolicyAssociations": {
				{status: http.StatusBadRequest, body: `{"Code":"InvalidAutoSnapshotPolicyId.NotFound","Message":"policy is not yet visible"}`},
				{status: http.StatusOK, body: autoSnapshotPolicyAttachmentAssociationPage([]string{"d-b"}, "")},
			},
		})
		d := newAutoSnapshotPolicyAttachmentCreateData(t, 20*time.Second)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient); err != nil {
			t.Fatalf("create should retry the business NotFound until the association is visible, got %v", err)
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want preserved after business NotFound recovery", d.Id())
		}
		calls := getCalls()
		if len(calls) != 3 {
			t.Fatalf("actions = %d, want 3 (Apply, business NotFound, visible Read)", len(calls))
		}
	})

	t.Run("CreateLateApplySuccessStillReadsAssociation", func(t *testing.T) {
		previousDelay := ecsAutoSnapshotPolicyAttachmentVisibilityDelay
		previousWritePolicy := ecsAutoSnapshotPolicyAttachmentWritePolicy
		previousWriteContext := ecsAutoSnapshotPolicyAttachmentCreateWriteContext
		type createDeadlines struct {
			operation time.Time
			write     time.Time
		}
		writeContextCh := make(chan createDeadlines, 1)
		readContextCh := make(chan createDeadlines, 1)
		ecsAutoSnapshotPolicyAttachmentCreateWriteContext = func(opCtx context.Context) (context.Context, context.CancelFunc) {
			writeCtx, cancelWrite := previousWriteContext(opCtx)
			operationDeadline, operationOK := opCtx.Deadline()
			writeDeadline, writeOK := writeCtx.Deadline()
			if !operationOK || !writeOK {
				t.Errorf("Create contexts must expose operation and write deadlines")
			}
			writeContextCh <- createDeadlines{operation: operationDeadline, write: writeDeadline}
			return writeCtx, cancelWrite
		}
		ecsAutoSnapshotPolicyAttachmentVisibilityDelay = 250 * time.Millisecond
		ecsAutoSnapshotPolicyAttachmentWritePolicy = func() helper.RetryPolicy {
			policy := helper.DefaultWritePolicy()
			policy.InitialBackoff = 20 * time.Millisecond
			policy.BackoffStep = 20 * time.Millisecond
			policy.MaxBackoff = 20 * time.Millisecond
			return policy
		}
		t.Cleanup(func() {
			ecsAutoSnapshotPolicyAttachmentVisibilityDelay = previousDelay
			ecsAutoSnapshotPolicyAttachmentWritePolicy = previousWritePolicy
			ecsAutoSnapshotPolicyAttachmentCreateWriteContext = previousWriteContext
		})
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
			"ApplyAutoSnapshotPolicy": {
				{status: http.StatusBadRequest, body: `{"Code":"InvalidOperation.Conflict","Message":"retry apply"}`},
				{status: http.StatusOK, body: `{"RequestId":"rid"}`, before: func(r *http.Request) {
					deadlines := <-writeContextCh
					readContextCh <- deadlines
					if deadlines.write.IsZero() {
						return
					}
					timer := time.NewTimer(time.Until(deadlines.write.Add(-20 * time.Millisecond)))
					defer timer.Stop()
					select {
					case <-timer.C:
					case <-r.Context().Done():
					}
				}},
			},
			"DescribeAutoSnapshotPolicyAssociations": {
				{status: http.StatusOK, body: autoSnapshotPolicyAttachmentAssociationPage([]string{"d-b"}, ""), before: func(_ *http.Request) {
					deadlines := <-readContextCh
					if reserve := deadlines.operation.Sub(deadlines.write); reserve < 150*time.Millisecond {
						t.Errorf("tail Read reserve = %v, want at least 150ms after the write deadline", reserve)
					}
				}},
			},
		})
		d := newAutoSnapshotPolicyAttachmentCreateData(t, 400*time.Millisecond)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient); err != nil {
			t.Fatalf("create should read an immediately visible association after a late Apply success: %v", err)
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want preserved after late Apply success", d.Id())
		}
		calls := getCalls()
		if len(calls) != 3 {
			t.Fatalf("actions = %d, want 3 (conflict, successful Apply, immediate Read): %#v", len(calls), calls)
		}
		for i, action := range []string{"ApplyAutoSnapshotPolicy", "ApplyAutoSnapshotPolicy", "DescribeAutoSnapshotPolicyAssociations"} {
			if calls[i].action != action {
				t.Errorf("action[%d] = %q, want %q", i, calls[i].action, action)
			}
		}
	})

	t.Run("CreateRecoversAssociationAfterWriteDeadline", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
			"ApplyAutoSnapshotPolicy": {
				{status: http.StatusOK, body: `{"RequestId":"rid"}`, before: func(r *http.Request) {
					<-r.Context().Done()
				}},
			},
			"DescribeAutoSnapshotPolicyAssociations": {
				{status: http.StatusOK, body: autoSnapshotPolicyAttachmentAssociationPage([]string{"d-b"}, "")},
			},
		})
		d := newAutoSnapshotPolicyAttachmentCreateData(t, 400*time.Millisecond)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient); err != nil {
			t.Fatalf("create should recover an association accepted at the write deadline: %v", err)
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want recovered association ID", d.Id())
		}
		assertAutoSnapshotPolicyAttachmentActions(t, getCalls(), "ApplyAutoSnapshotPolicy", "DescribeAutoSnapshotPolicyAssociations")
	})

	t.Run("CreateRecoversLateApplySuccessAfterRetryExecutorTimeout", func(t *testing.T) {
		previousRetry := ecsAutoSnapshotPolicyAttachmentApplyRetryWithPolicy
		previousApply := ecsAutoSnapshotPolicyAttachmentApply
		applyStarted := make(chan struct{})
		executorReturned := make(chan struct{})
		releaseApply := make(chan struct{})
		callResult := make(chan error, 1)
		applyCalls := 0
		ecsAutoSnapshotPolicyAttachmentApplyRetryWithPolicy = func(ctx context.Context, timeout time.Duration, policy helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
			go func() {
				_, err := call()
				callResult <- err
			}()
			select {
			case <-applyStarted:
			case <-time.After(2 * time.Second):
				t.Error("Apply callback was not registered")
			}
			close(executorReturned)
			return nil, context.DeadlineExceeded
		}
		ecsAutoSnapshotPolicyAttachmentApply = func(ctx context.Context, client *tfclient.AliyunClient, action string, query, request map[string]interface{}) (map[string]interface{}, error) {
			applyCalls++
			close(applyStarted)
			<-releaseApply
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return map[string]interface{}{"RequestId": "rid"}, nil
		}
		t.Cleanup(func() {
			ecsAutoSnapshotPolicyAttachmentApplyRetryWithPolicy = previousRetry
			ecsAutoSnapshotPolicyAttachmentApply = previousApply
		})
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
			"DescribeAutoSnapshotPolicyAssociations": {
				{status: http.StatusOK, body: autoSnapshotPolicyAttachmentAssociationPage([]string{"d-b"}, "")},
			},
		})
		d := newAutoSnapshotPolicyAttachmentCreateData(t, 2*time.Second)
		createResult := make(chan error, 1)
		go func() {
			createResult <- resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient)
		}()
		select {
		case <-executorReturned:
		case <-time.After(2 * time.Second):
			t.Fatal("retry executor did not return after Apply registration")
		}
		close(releaseApply)
		if err := <-createResult; err != nil {
			t.Fatalf("create should recover a late successful Apply after the retry executor timeout: %v", err)
		}
		if err := <-callResult; err != nil {
			t.Fatalf("joined Apply result = %v, want actual success", err)
		}
		if applyCalls != 1 {
			t.Errorf("Apply calls = %d, want exactly one", applyCalls)
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want recovered association ID", d.Id())
		}
		assertAutoSnapshotPolicyAttachmentActions(t, getCalls(), "DescribeAutoSnapshotPolicyAssociations")
	})

	t.Run("CreateRecoversAssociationAfterRetryableErrorBudget", func(t *testing.T) {
		tests := []struct {
			name       string
			status     int
			code       string
			applyCalls int
		}{
			{name: "TransientInfrastructure", status: http.StatusServiceUnavailable, code: "ServiceUnavailable", applyCalls: 4},
			{name: "GenericServerError", status: http.StatusInternalServerError, code: "InternalError", applyCalls: 2},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
					"ApplyAutoSnapshotPolicy": {
						{status: tc.status, body: fmt.Sprintf(`{"Code":%q,"Message":"apply outcome unknown"}`, tc.code)},
					},
					"DescribeAutoSnapshotPolicyAssociations": {
						{status: http.StatusOK, body: autoSnapshotPolicyAttachmentAssociationPage([]string{"d-b"}, "")},
					},
				})
				d := newAutoSnapshotPolicyAttachmentCreateData(t, 2*time.Second)
				if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient); err != nil {
					t.Fatalf("create should recover a visible association after an ambiguous Apply error: %v", err)
				}
				if d.Id() != "asp-1:d-b" {
					t.Errorf("id = %q, want recovered association ID", d.Id())
				}
				calls := getCalls()
				if len(calls) != tc.applyCalls+1 {
					t.Fatalf("action count = %d, want %d Apply attempts and one recovery Read: %#v", len(calls), tc.applyCalls, calls)
				}
				for i := 0; i < tc.applyCalls; i++ {
					if calls[i].action != "ApplyAutoSnapshotPolicy" {
						t.Errorf("action[%d] = %q, want ApplyAutoSnapshotPolicy", i, calls[i].action)
					}
				}
				if calls[tc.applyCalls].action != "DescribeAutoSnapshotPolicyAssociations" {
					t.Errorf("last action = %q, want recovery Read", calls[tc.applyCalls].action)
				}
			})
		}
	})

	t.Run("CreateRecoversAssociationWhenTerminalErrorFollowsUnknownOutcome", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
			"ApplyAutoSnapshotPolicy": {
				{status: http.StatusServiceUnavailable, body: `{"Code":"ServiceUnavailable","Message":"apply outcome unknown"}`},
				{status: http.StatusBadRequest, body: `{"Code":"NonRetryableError","Message":"terminal rejection"}`},
			},
			"DescribeAutoSnapshotPolicyAssociations": {
				{status: http.StatusOK, body: autoSnapshotPolicyAttachmentAssociationPage([]string{"d-b"}, "")},
			},
		})
		d := newAutoSnapshotPolicyAttachmentCreateData(t, 2*time.Second)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient); err != nil {
			t.Fatalf("create should recover an association from an earlier ambiguous Apply attempt: %v", err)
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want recovered association ID", d.Id())
		}
		assertAutoSnapshotPolicyAttachmentActions(t, getCalls(), "ApplyAutoSnapshotPolicy", "ApplyAutoSnapshotPolicy", "DescribeAutoSnapshotPolicyAssociations")
	})

	t.Run("CreateDoesNotInventIdWhenWriteExpiresBeforeApply", func(t *testing.T) {
		previousWriteContext := ecsAutoSnapshotPolicyAttachmentCreateWriteContext
		ecsAutoSnapshotPolicyAttachmentCreateWriteContext = func(opCtx context.Context) (context.Context, context.CancelFunc) {
			writeCtx, cancel := context.WithCancel(opCtx)
			cancel()
			return writeCtx, cancel
		}
		t.Cleanup(func() {
			ecsAutoSnapshotPolicyAttachmentCreateWriteContext = previousWriteContext
		})
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, nil)
		d := newAutoSnapshotPolicyAttachmentCreateData(t, 2*time.Second)
		err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient)
		if err == nil || !strings.Contains(err.Error(), "context canceled") {
			t.Fatalf("error = %v, want the original canceled write context", err)
		}
		if d.Id() != "" {
			t.Errorf("id = %q, want empty because no Apply attempt was made", d.Id())
		}
		if calls := getCalls(); len(calls) != 0 {
			t.Fatalf("actions = %#v, want no Apply or recovery Read", calls)
		}
	})

	t.Run("CreateTerminalApplyNearWriteDeadlineStaysFailFast", func(t *testing.T) {
		previousRetry := ecsAutoSnapshotPolicyAttachmentApplyRetryWithPolicy
		previousApply := ecsAutoSnapshotPolicyAttachmentApply
		previousWriteContext := ecsAutoSnapshotPolicyAttachmentCreateWriteContext
		var cancelWrite context.CancelFunc
		ecsAutoSnapshotPolicyAttachmentCreateWriteContext = func(opCtx context.Context) (context.Context, context.CancelFunc) {
			writeCtx, cancel := previousWriteContext(opCtx)
			cancelWrite = cancel
			return writeCtx, cancel
		}
		ecsAutoSnapshotPolicyAttachmentApply = func(ctx context.Context, client *tfclient.AliyunClient, action string, query, request map[string]interface{}) (map[string]interface{}, error) {
			return nil, fmt.Errorf("terminal business rejection")
		}
		ecsAutoSnapshotPolicyAttachmentApplyRetryWithPolicy = func(ctx context.Context, timeout time.Duration, policy helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
			_, err := call()
			cancelWrite()
			return nil, err
		}
		t.Cleanup(func() {
			ecsAutoSnapshotPolicyAttachmentApplyRetryWithPolicy = previousRetry
			ecsAutoSnapshotPolicyAttachmentApply = previousApply
			ecsAutoSnapshotPolicyAttachmentCreateWriteContext = previousWriteContext
		})
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, nil)
		d := newAutoSnapshotPolicyAttachmentCreateData(t, 2*time.Second)
		err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient)
		if err == nil || !strings.Contains(err.Error(), "terminal business rejection") {
			t.Fatalf("error = %v, want terminal Apply rejection", err)
		}
		if d.Id() != "" {
			t.Errorf("id = %q, want empty for a completed terminal Apply response", d.Id())
		}
		if calls := getCalls(); len(calls) != 0 {
			t.Fatalf("unexpected recovery actions: %#v", calls)
		}
	})

	t.Run("CreateUnknownApplyWithoutAssociationReturnsOriginalErrorAndPreservesId", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
			"ApplyAutoSnapshotPolicy": {
				{status: http.StatusServiceUnavailable, body: `{"Code":"ServiceUnavailable","Message":"apply outcome unknown"}`},
				{status: http.StatusBadRequest, body: `{"Code":"NonRetryableError","Message":"terminal rejection"}`},
			},
		})
		d := newAutoSnapshotPolicyAttachmentCreateData(t, 2*time.Second)
		err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient)
		if err == nil || !strings.Contains(err.Error(), "NonRetryableError") {
			t.Fatalf("error = %v, want the original terminal Apply error", err)
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want preserved while an earlier Apply outcome remains unknown", d.Id())
		}
		calls := getCalls()
		if len(calls) < 3 {
			t.Fatalf("action count = %d, want two Apply attempts and at least one recovery Read: %#v", len(calls), calls)
		}
		assertAutoSnapshotPolicyAttachmentActions(t, calls[:2], "ApplyAutoSnapshotPolicy", "ApplyAutoSnapshotPolicy")
		for _, call := range calls[2:] {
			if call.action != "DescribeAutoSnapshotPolicyAssociations" {
				t.Errorf("unexpected action after the terminal Apply error: %q", call.action)
			}
		}
	})

	t.Run("CreateRegionNotFoundReturnsErrorAndPreservesId", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, map[string][]autoSnapshotPolicyAttachmentActionError{
			"DescribeAutoSnapshotPolicyAssociations": {
				{status: http.StatusNotFound, body: `{"Code":"InvalidRegionId.NotFound","Message":"region is invalid"}`},
			},
		})
		d := newAutoSnapshotPolicyAttachmentCreateData(t, 20*time.Millisecond)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient); err == nil {
			t.Fatal("expected InvalidRegionId.NotFound to remain an error rather than trigger visibility waiting")
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want preserved on region error", d.Id())
		}
		calls := getCalls()
		if len(calls) != 2 {
			t.Fatalf("actions = %d, want Apply and one Describe without retrying region NotFound", len(calls))
		}
	})

	t.Run("CreatePersistentNotFoundTimesOutAndPreservesId", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, nil, nil, nil)
		d := newAutoSnapshotPolicyAttachmentCreateData(t, 20*time.Millisecond)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d, rawClient); err == nil {
			t.Fatal("expected persistent NotFound to return a timeout error")
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want preserved after the visibility wait expires", d.Id())
		}
		calls := getCalls()
		if len(calls) < 2 {
			t.Fatalf("actions = %d, want Apply and at least one Describe before the short test deadline", len(calls))
		}
		if calls[0].action != "ApplyAutoSnapshotPolicy" || calls[1].action != "DescribeAutoSnapshotPolicyAssociations" {
			t.Errorf("unexpected actions: %#v", calls)
		}
	})

	t.Run("MalformedEarlierPageWithLegalEmptyLaterPageReturnsErrorPreservesId", func(t *testing.T) {
		rawClient, getCalls := newAutoSnapshotPolicyAttachmentTestClient(t, []string{
			`{"AutoSnapshotPolicyAssociations":{"AutoSnapshotPolicyAssociation":[null]},"NextToken":"tok-2"}`,
			`{"AutoSnapshotPolicyAssociations":{"AutoSnapshotPolicyAssociation":[]}}`,
		}, nil, nil)
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err == nil {
			t.Fatal("expected malformed evidence to forbid NotFound even after a later legal empty page")
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want preserved when absence cannot be proven", d.Id())
		}
		if calls := getCalls(); len(calls) != 2 {
			t.Fatalf("describe calls = %d, want 2", len(calls))
		}
	})

	t.Run("MissingDiskIdentityReturnsErrorPreservesId", func(t *testing.T) {
		rawClient, _ := newAutoSnapshotPolicyAttachmentTestClient(t, []string{`{"AutoSnapshotPolicyAssociations":{"AutoSnapshotPolicyAssociation":[{"AutoSnapshotPolicyId":"asp-1"}]}}`}, nil, nil)
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err == nil {
			t.Fatal("expected a missing DiskId response field to fail rather than clear state")
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want preserved on malformed response", d.Id())
		}
	})

	t.Run("BackfillsPolicyIdentityAndRegionWhenResponseOmitsPolicyId", func(t *testing.T) {
		rawClient, _ := newAutoSnapshotPolicyAttachmentTestClient(t, []string{`{"AutoSnapshotPolicyAssociations":{"AutoSnapshotPolicyAssociation":[{"DiskId":"d-b"}]}}`}, nil, nil)
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err != nil {
			t.Fatalf("read should backfill the queried policy identity, got %v", err)
		}
		if got := d.Get("auto_snapshot_policy_id").(string); got != "asp-1" {
			t.Errorf("auto_snapshot_policy_id = %q, want asp-1", got)
		}
		if got := d.Get("disk_id").(string); got != "d-b" {
			t.Errorf("disk_id = %q, want d-b", got)
		}
		if got := d.Get("region_id").(string); got != "cn-hangzhou" {
			t.Errorf("region_id = %q, want cn-hangzhou", got)
		}
	})

	t.Run("MissingAssociationCollectionReturnsErrorPreservesId", func(t *testing.T) {
		rawClient, _ := newAutoSnapshotPolicyAttachmentTestClient(t, []string{`{}`}, nil, nil)
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err == nil {
			t.Fatal("expected a missing association collection to fail rather than clear state")
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want preserved on malformed response", d.Id())
		}
	})

	t.Run("NullDiskIdentityReturnsErrorPreservesId", func(t *testing.T) {
		rawClient, _ := newAutoSnapshotPolicyAttachmentTestClient(t, []string{`{"AutoSnapshotPolicyAssociations":{"AutoSnapshotPolicyAssociation":[{"DiskId":null}]}}`}, nil, nil)
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err == nil {
			t.Fatal("expected a null DiskId to fail rather than clear state")
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want preserved on null DiskId", d.Id())
		}
	})

	t.Run("NullPolicyIdentityBackfillsTargetAndRegion", func(t *testing.T) {
		rawClient, _ := newAutoSnapshotPolicyAttachmentTestClient(t, []string{`{"AutoSnapshotPolicyAssociations":{"AutoSnapshotPolicyAssociation":[{"DiskId":"d-b","AutoSnapshotPolicyId":null}]}}`}, nil, nil)
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err != nil {
			t.Fatalf("read should backfill a null policy identity, got %v", err)
		}
		if got := d.Get("auto_snapshot_policy_id").(string); got != "asp-1" {
			t.Errorf("auto_snapshot_policy_id = %q, want asp-1", got)
		}
		if got := d.Get("region_id").(string); got != "cn-hangzhou" {
			t.Errorf("region_id = %q, want cn-hangzhou", got)
		}
	})

	t.Run("NullAssociationCollectionReturnsErrorPreservesId", func(t *testing.T) {
		rawClient, _ := newAutoSnapshotPolicyAttachmentTestClient(t, []string{`{"AutoSnapshotPolicyAssociations":null}`}, nil, nil)
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err == nil {
			t.Fatal("expected a null association collection to fail rather than clear state")
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want preserved on null collection", d.Id())
		}
	})

	t.Run("WrongShapeAssociationCollectionReturnsErrorPreservesId", func(t *testing.T) {
		rawClient, _ := newAutoSnapshotPolicyAttachmentTestClient(t, []string{`{"AutoSnapshotPolicyAssociations":{"AutoSnapshotPolicyAssociation":{}}}`}, nil, nil)
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err == nil {
			t.Fatal("expected a wrong-shaped association collection to fail rather than clear state")
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want preserved on wrong-shaped collection", d.Id())
		}
	})

	t.Run("MalformedAssociationItemReturnsErrorPreservesId", func(t *testing.T) {
		rawClient, _ := newAutoSnapshotPolicyAttachmentTestClient(t, []string{`{"AutoSnapshotPolicyAssociations":{"AutoSnapshotPolicyAssociation":[null]}}`}, nil, nil)
		d := newData(t)
		if err := resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d, rawClient); err == nil {
			t.Fatal("expected a malformed association item to fail rather than clear state")
		}
		if d.Id() != "asp-1:d-b" {
			t.Errorf("id = %q, want preserved on malformed item", d.Id())
		}
	})
}

const autoSnapshotPolicyAttachmentCoreAddress = "alicloud_ecs_auto_snapshot_policy_attachment.default"
const autoSnapshotPolicyAttachmentCoreConfig = `
resource "alicloud_ecs_auto_snapshot_policy_attachment" "default" {
  auto_snapshot_policy_id = "asp-1"
  disk_id                 = "d-b"
  timeouts {
    create = "250ms"
  }
}
`

type autoSnapshotPolicyAttachmentCoreMock struct {
	mu                sync.Mutex
	visible           bool
	applyCalls        int
	describeCalls     int
	deleteCalls       int
	describePolicyIDs []string
	writeActions      []string
}

func (m *autoSnapshotPolicyAttachmentCoreMock) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		m.mu.Lock()
		defer m.mu.Unlock()
		switch r.FormValue("Action") {
		case "ApplyAutoSnapshotPolicy":
			m.applyCalls++
			m.writeActions = append(m.writeActions, "ApplyAutoSnapshotPolicy")
			if m.applyCalls == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
				fmt.Fprint(w, `{"Code":"ServiceUnavailable","Message":"apply outcome unknown"}`)
				return
			}
			if m.applyCalls == 2 {
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprint(w, `{"Code":"NonRetryableError","Message":"terminal rejection"}`)
				return
			}
			fmt.Fprint(w, `{"RequestId":"rid"}`)
		case "DescribeAutoSnapshotPolicyAssociations":
			m.describeCalls++
			m.describePolicyIDs = append(m.describePolicyIDs, r.FormValue("AutoSnapshotPolicyId"))
			if m.visible {
				fmt.Fprint(w, autoSnapshotPolicyAttachmentAssociationPage([]string{"d-b"}, ""))
				return
			}
			fmt.Fprint(w, autoSnapshotPolicyAttachmentAssociationPage(nil, ""))
		case "CancelAutoSnapshotPolicy":
			m.deleteCalls++
			m.writeActions = append(m.writeActions, "CancelAutoSnapshotPolicy")
			fmt.Fprint(w, `{"RequestId":"rid"}`)
		default:
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"Code":"UnexpectedAction","Message":"unexpected action"}`)
		}
	})
}

func (m *autoSnapshotPolicyAttachmentCoreMock) setVisible(visible bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.visible = visible
}

func (m *autoSnapshotPolicyAttachmentCoreMock) counts() (int, int, int, []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	policyIDs := append([]string(nil), m.describePolicyIDs...)
	return m.applyCalls, m.describeCalls, m.deleteCalls, policyIDs
}

func (m *autoSnapshotPolicyAttachmentCoreMock) writes() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.writeActions...)
}

func autoSnapshotPolicyAttachmentCoreTerraformPath(t *testing.T) string {
	t.Helper()
	terraformPath, err := exec.LookPath("terraform")
	if err != nil {
		terraformPath = "/code/terraform-cli/1.17.2/terraform"
	}
	if _, err := os.Stat(terraformPath); err != nil {
		t.Skipf("Terraform CLI is unavailable in this unit-test runner; the Provider Run quick job executes the Core recovery scenario: %v", err)
	}
	return terraformPath
}

func autoSnapshotPolicyAttachmentCoreWorkDir(t *testing.T, baseDir string) string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(baseDir, "work*"))
	if err != nil {
		t.Fatalf("locating Core working directory: %v", err)
	}
	for _, match := range matches {
		if info, err := os.Stat(match); err == nil && info.IsDir() {
			return match
		}
	}
	t.Fatalf("no Core working directory found under %s", baseDir)
	return ""
}

type autoSnapshotPolicyAttachmentCoreStateInstance struct {
	Attributes map[string]interface{} `json:"attributes"`
	Status     string                 `json:"status"`
	Tainted    bool                   `json:"tainted"`
}

type autoSnapshotPolicyAttachmentCoreStateResource struct {
	Mode      string                                          `json:"mode"`
	Type      string                                          `json:"type"`
	Name      string                                          `json:"name"`
	Instances []autoSnapshotPolicyAttachmentCoreStateInstance `json:"instances"`
}

type autoSnapshotPolicyAttachmentCoreStateFile struct {
	Resources []autoSnapshotPolicyAttachmentCoreStateResource `json:"resources"`
}

func autoSnapshotPolicyAttachmentCoreReadState(t *testing.T, baseDir string) autoSnapshotPolicyAttachmentCoreStateFile {
	t.Helper()
	path := filepath.Join(autoSnapshotPolicyAttachmentCoreWorkDir(t, baseDir), "terraform.tfstate")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading Core state file: %v", err)
	}
	var state autoSnapshotPolicyAttachmentCoreStateFile
	if err := json.Unmarshal(raw, &state); err != nil {
		t.Fatalf("decoding Core state: %v", err)
	}
	return state
}

func autoSnapshotPolicyAttachmentCoreRequireEmptyState(t *testing.T, baseDir string) {
	t.Helper()
	path := filepath.Join(autoSnapshotPolicyAttachmentCoreWorkDir(t, baseDir), "terraform.tfstate")
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		t.Fatalf("reading rejected configuration state: %v", err)
	}
	var state autoSnapshotPolicyAttachmentCoreStateFile
	if err := json.Unmarshal(raw, &state); err != nil {
		t.Fatalf("decoding rejected configuration state: %v", err)
	}
	if len(state.Resources) != 0 {
		t.Fatalf("Core state resources = %#v, want no persisted identity", state.Resources)
	}
}

func autoSnapshotPolicyAttachmentCoreRequireState(t *testing.T, baseDir string, wantTainted bool) autoSnapshotPolicyAttachmentCoreStateInstance {
	t.Helper()
	state := autoSnapshotPolicyAttachmentCoreReadState(t, baseDir)
	for _, resource := range state.Resources {
		if resource.Mode != "managed" || resource.Type != "alicloud_ecs_auto_snapshot_policy_attachment" || resource.Name != "default" {
			continue
		}
		if len(resource.Instances) != 1 {
			t.Fatalf("Core state has %d instances, want 1", len(resource.Instances))
		}
		instance := resource.Instances[0]
		if got := instance.Attributes["id"]; got != "asp-1:d-b" {
			t.Fatalf("Core state id = %v, want asp-1:d-b", got)
		}
		if got := instance.Attributes["auto_snapshot_policy_id"]; got != "asp-1" {
			t.Fatalf("Core state policy = %v, want asp-1", got)
		}
		if got := instance.Attributes["disk_id"]; got != "d-b" {
			t.Fatalf("Core state disk = %v, want d-b", got)
		}
		tainted := instance.Tainted || instance.Status == "tainted"
		if tainted != wantTainted {
			t.Fatalf("Core state tainted = %v, want %v (raw status %q, tainted field %v)", tainted, wantTainted, instance.Status, instance.Tainted)
		}
		return instance
	}
	t.Fatalf("Core state does not contain %s", autoSnapshotPolicyAttachmentCoreAddress)
	return autoSnapshotPolicyAttachmentCoreStateInstance{}
}

// ci:terraform-cli
func TestUnitAliCloudECSAutoSnapshotPolicyAttachmentFailedCreateThroughCore(t *testing.T) {
	previousVisibilityDelay := ecsAutoSnapshotPolicyAttachmentVisibilityDelay
	previousVisibilityPollInterval := ecsAutoSnapshotPolicyAttachmentVisibilityPollInterval
	previousWritePolicy := ecsAutoSnapshotPolicyAttachmentWritePolicy
	ecsAutoSnapshotPolicyAttachmentVisibilityDelay = time.Millisecond
	ecsAutoSnapshotPolicyAttachmentVisibilityPollInterval = time.Millisecond
	ecsAutoSnapshotPolicyAttachmentWritePolicy = func() helper.RetryPolicy {
		policy := helper.DefaultWritePolicy()
		policy.InitialBackoff = time.Millisecond
		policy.BackoffStep = time.Millisecond
		policy.MaxBackoff = time.Millisecond
		return policy
	}
	t.Cleanup(func() {
		ecsAutoSnapshotPolicyAttachmentVisibilityDelay = previousVisibilityDelay
		ecsAutoSnapshotPolicyAttachmentVisibilityPollInterval = previousVisibilityPollInterval
		ecsAutoSnapshotPolicyAttachmentWritePolicy = previousWritePolicy
	})

	mock := &autoSnapshotPolicyAttachmentCoreMock{}
	server := httptest.NewServer(mock.handler())
	t.Cleanup(server.Close)
	client := newAutoSnapshotPolicyAttachmentRawClient(t, strings.TrimPrefix(server.URL, "http://"))
	provider := &schema.Provider{ResourcesMap: map[string]*schema.Resource{
		"alicloud_ecs_auto_snapshot_policy_attachment": resourceAliCloudEcsAutoSnapshotPolicyAttachment(),
	}}
	provider.SetMeta(client)
	factories := map[string]func() (tfprotov5.ProviderServer, error){
		"alicloud": func() (tfprotov5.ProviderServer, error) {
			return schema.NewGRPCProviderServer(provider), nil
		},
	}
	baseDir := t.TempDir()
	terraformPath := autoSnapshotPolicyAttachmentCoreTerraformPath(t)
	t.Setenv("TF_ACC_TERRAFORM_PATH", terraformPath)
	resource.Test(t, resource.TestCase{
		IsUnitTest:               true,
		WorkingDir:               baseDir,
		ProtoV5ProviderFactories: factories,
		CheckDestroy: func(state *testterraform.State) error {
			applyCalls, _, deleteCalls, _ := mock.counts()
			if applyCalls != 3 {
				return fmt.Errorf("Apply calls = %d, want two initial attempts plus the reviewed tainted replacement", applyCalls)
			}
			if deleteCalls != 2 {
				return fmt.Errorf("Delete calls = %d, want the tainted replacement and final cleanup", deleteCalls)
			}
			wantWrites := "ApplyAutoSnapshotPolicy,ApplyAutoSnapshotPolicy,CancelAutoSnapshotPolicy,ApplyAutoSnapshotPolicy,CancelAutoSnapshotPolicy"
			if got := strings.Join(mock.writes(), ","); got != wantWrites {
				return fmt.Errorf("write sequence = %s, want %s", got, wantWrites)
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config:      autoSnapshotPolicyAttachmentCoreConfig,
				ExpectError: regexp.MustCompile("NonRetryableError"),
			},
			{
				PreConfig: func() {
					autoSnapshotPolicyAttachmentCoreRequireState(t, baseDir, true)
					applyCalls, describeCalls, deleteCalls, _ := mock.counts()
					if applyCalls != 2 || describeCalls == 0 || deleteCalls != 0 {
						t.Fatalf("failed Create calls apply=%d describe=%d delete=%d, want 2/>0/0", applyCalls, describeCalls, deleteCalls)
					}
					mock.setVisible(true)
				},
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(autoSnapshotPolicyAttachmentCoreAddress, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(autoSnapshotPolicyAttachmentCoreAddress, "id", "asp-1:d-b"),
					resource.TestCheckResourceAttr(autoSnapshotPolicyAttachmentCoreAddress, "auto_snapshot_policy_id", "asp-1"),
					resource.TestCheckResourceAttr(autoSnapshotPolicyAttachmentCoreAddress, "disk_id", "d-b"),
				),
			},
			{
				PreConfig: func() {
					autoSnapshotPolicyAttachmentCoreRequireState(t, baseDir, true)
					applyCalls, _, deleteCalls, policyIDs := mock.counts()
					if applyCalls != 2 || deleteCalls != 0 {
						t.Fatalf("refresh issued unexpected writes apply=%d delete=%d", applyCalls, deleteCalls)
					}
					for _, policyID := range policyIDs {
						if policyID != "asp-1" {
							t.Fatalf("refresh queried policy %q, want asp-1", policyID)
						}
					}
				},
				Config: autoSnapshotPolicyAttachmentCoreConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(autoSnapshotPolicyAttachmentCoreAddress, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(autoSnapshotPolicyAttachmentCoreAddress, "id", "asp-1:d-b"),
					resource.TestCheckResourceAttr(autoSnapshotPolicyAttachmentCoreAddress, "auto_snapshot_policy_id", "asp-1"),
					resource.TestCheckResourceAttr(autoSnapshotPolicyAttachmentCoreAddress, "disk_id", "d-b"),
					func(state *testterraform.State) error {
						rs := state.RootModule().Resources[autoSnapshotPolicyAttachmentCoreAddress]
						if rs == nil || rs.Primary == nil || rs.Primary.Tainted {
							return fmt.Errorf("tainted replacement state is missing or still tainted")
						}
						applyCalls, _, deleteCalls, _ := mock.counts()
						if applyCalls != 3 || deleteCalls != 1 {
							return fmt.Errorf("replacement calls apply=%d delete=%d, want exactly one reviewed replacement", applyCalls, deleteCalls)
						}
						wantWrites := "ApplyAutoSnapshotPolicy,ApplyAutoSnapshotPolicy,CancelAutoSnapshotPolicy,ApplyAutoSnapshotPolicy"
						if got := strings.Join(mock.writes(), ","); got != wantWrites {
							return fmt.Errorf("replacement write sequence = %s, want %s", got, wantWrites)
						}
						return nil
					},
				),
			},
		},
	})
}

// ci:terraform-cli
func TestUnitAliCloudECSAutoSnapshotPolicyAttachmentEmptyIdentityThroughCore(t *testing.T) {
	tests := []struct {
		name     string
		field    string
		policyId string
		diskId   string
	}{
		{name: "EmptyPolicy", field: "auto_snapshot_policy_id", policyId: "", diskId: "d-b"},
		{name: "EmptyDisk", field: "disk_id", policyId: "asp-1", diskId: ""},
		{name: "WhitespacePolicy", field: "auto_snapshot_policy_id", policyId: " ", diskId: "d-b"},
		{name: "WhitespaceDisk", field: "disk_id", policyId: "asp-1", diskId: " "},
		{name: "LeadingPolicy", field: "auto_snapshot_policy_id", policyId: " asp-1", diskId: "d-b"},
		{name: "TrailingPolicy", field: "auto_snapshot_policy_id", policyId: "asp-1 ", diskId: "d-b"},
		{name: "LeadingDisk", field: "disk_id", policyId: "asp-1", diskId: " d-b"},
		{name: "TrailingDisk", field: "disk_id", policyId: "asp-1", diskId: "d-b "},
		{name: "ColonPolicy", field: "auto_snapshot_policy_id", policyId: "asp:1", diskId: "d-b"},
		{name: "ColonDisk", field: "disk_id", policyId: "asp-1", diskId: "d:b"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mock := &autoSnapshotPolicyAttachmentCoreMock{}
			server := httptest.NewServer(mock.handler())
			t.Cleanup(server.Close)
			client := newAutoSnapshotPolicyAttachmentRawClient(t, strings.TrimPrefix(server.URL, "http://"))
			provider := &schema.Provider{ResourcesMap: map[string]*schema.Resource{
				"alicloud_ecs_auto_snapshot_policy_attachment": resourceAliCloudEcsAutoSnapshotPolicyAttachment(),
			}}
			provider.SetMeta(client)
			factories := map[string]func() (tfprotov5.ProviderServer, error){
				"alicloud": func() (tfprotov5.ProviderServer, error) {
					return schema.NewGRPCProviderServer(provider), nil
				},
			}
			baseDir := t.TempDir()
			terraformPath := autoSnapshotPolicyAttachmentCoreTerraformPath(t)
			t.Setenv("TF_ACC_TERRAFORM_PATH", terraformPath)
			config := fmt.Sprintf(`
resource "alicloud_ecs_auto_snapshot_policy_attachment" "default" {
  auto_snapshot_policy_id = %q
  disk_id                 = %q
}
`, tc.policyId, tc.diskId)
			negativeVerified := false
			resource.Test(t, resource.TestCase{
				IsUnitTest:               true,
				WorkingDir:               baseDir,
				ProtoV5ProviderFactories: factories,
				Steps: []resource.TestStep{
					{
						Config:      config,
						ExpectError: regexp.MustCompile(tc.field),
					},
					{
						PreConfig: func() {
							autoSnapshotPolicyAttachmentCoreRequireEmptyState(t, baseDir)
							applyCalls, describeCalls, deleteCalls, _ := mock.counts()
							if applyCalls != 0 || describeCalls != 0 || deleteCalls != 0 {
								t.Fatalf("Apply/Read/Delete calls = %d/%d/%d, want no unreviewed operation", applyCalls, describeCalls, deleteCalls)
							}
							if writes := mock.writes(); len(writes) != 0 {
								t.Fatalf("writes = %#v, want none", writes)
							}
							negativeVerified = true
						},
						Config:      config,
						ExpectError: regexp.MustCompile(tc.field),
					},
				},
			})
			if !negativeVerified {
				t.Fatal("the second step did not verify the rejected configuration's state")
			}
		})
	}
}
