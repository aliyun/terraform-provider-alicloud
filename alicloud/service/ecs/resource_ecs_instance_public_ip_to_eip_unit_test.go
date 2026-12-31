package ecs

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

// TestUnitEcsInstancePublicIpToEipWriteRejected verifies the classification
// boundary of a ConvertNatPublicIpToEip write error: the outcomes that prove
// the endpoint did not perform the write (the transport sentinels and the
// decodable 4xx business rejections that are not conflict codes) fail
// immediately, while the genuinely ambiguous outcomes (transport timeouts,
// undecodable responses, decodable 5xx and the conflict codes the API answers
// while a previous request is still processing or once the conversion already
// took effect) keep the reconciliation wait.
func TestUnitEcsInstancePublicIpToEipWriteRejected(t *testing.T) {
	testCases := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "nil",
			err:      nil,
			expected: false,
		},
		{
			name:     "rpc_rejected_response_sentinel",
			err:      fmt.Errorf("calling Ecs: %w", tfclient.ErrRpcRejectedResponse),
			expected: true,
		},
		{
			name:     "rpc_request_not_sent_sentinel",
			err:      fmt.Errorf("calling Ecs: %w", tfclient.ErrRpcRequestNotSent),
			expected: true,
		},
		{
			name:     "decodable_403_business_rejection",
			err:      fmt.Errorf("calling Ecs: %w", &tea.SDKError{Code: tea.String("InvalidInstanceId.NotFound"), StatusCode: tea.Int(403)}),
			expected: true,
		},
		{
			name:     "decodable_400_business_rejection",
			err:      fmt.Errorf("calling Ecs: %w", &tea.SDKError{Code: tea.String("InvalidParameter.CloudboxNotSupported"), StatusCode: tea.Int(400)}),
			expected: true,
		},
		{
			name:     "decodable_404_business_rejection",
			err:      fmt.Errorf("calling Ecs: %w", &tea.SDKError{Code: tea.String("InvalidInstance.IpAddressMissing"), StatusCode: tea.Int(404)}),
			expected: true,
		},
		{
			name:     "decodable_403_forbidden_rejection",
			err:      fmt.Errorf("calling Ecs: %w", &tea.SDKError{Code: tea.String("Forbidden.RiskControl"), StatusCode: tea.Int(403)}),
			expected: true,
		},
		{
			name:     "decodable_429_throttling_is_a_pre_execution_rejection",
			err:      fmt.Errorf("calling Ecs: %w", &tea.SDKError{Code: tea.String("Throttling"), StatusCode: tea.Int(429)}),
			expected: true,
		},
		{
			name:     "decodable_409_operation_conflict_is_ambiguous",
			err:      fmt.Errorf("calling Ecs: %w", &tea.SDKError{Code: tea.String("OperationConflict"), StatusCode: tea.Int(409)}),
			expected: false,
		},
		{
			name:     "decodable_409_token_processing_is_ambiguous",
			err:      fmt.Errorf("calling Ecs: %w", &tea.SDKError{Code: tea.String("TokenProcessing"), StatusCode: tea.Int(409)}),
			expected: false,
		},
		{
			name:     "decodable_409_invalid_operation_conflict_is_ambiguous",
			err:      fmt.Errorf("calling Ecs: %w", &tea.SDKError{Code: tea.String("InvalidOperation.Conflict"), StatusCode: tea.Int(409)}),
			expected: false,
		},
		{
			name:     "conflict_code_without_status_is_ambiguous",
			err:      fmt.Errorf("calling Ecs: %w", &tea.SDKError{Code: tea.String("TokenProcessing")}),
			expected: false,
		},
		{
			name:     "decodable_500_is_ambiguous",
			err:      fmt.Errorf("calling Ecs: %w", &tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(500)}),
			expected: false,
		},
		{
			name:     "decodable_503_is_ambiguous",
			err:      fmt.Errorf("calling Ecs: %w", &tea.SDKError{Code: tea.String("ServiceUnavailable"), StatusCode: tea.Int(503)}),
			expected: false,
		},
		{
			name:     "context_deadline_exceeded_is_ambiguous",
			err:      fmt.Errorf("calling Ecs: %w", context.DeadlineExceeded),
			expected: false,
		},
		{
			name:     "context_canceled_is_ambiguous",
			err:      fmt.Errorf("calling Ecs: %w", context.Canceled),
			expected: false,
		},
		{
			name:     "unreadable_response_is_ambiguous",
			err:      fmt.Errorf("calling Ecs: %w", tfclient.ErrUnreadableResponse),
			expected: false,
		},
		{
			name:     "plain_transport_error_is_ambiguous",
			err:      fmt.Errorf("calling Ecs: %w", fmt.Errorf("i/o timeout")),
			expected: false,
		},
		{
			name:     "sdk_error_without_status_and_without_conflict_code_is_ambiguous",
			err:      fmt.Errorf("calling Ecs: %w", &tea.SDKError{Code: tea.String("UnknownError")}),
			expected: false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := instancePublicIpToEipWriteRejected(testCase.err)
			assert.Equal(t, testCase.expected, got, "instancePublicIpToEipWriteRejected(%v) = %v, want %v", testCase.err, got, testCase.expected)
		})
	}
}

// TestUnitEcsInstancePublicIpToEipPostConversionRejected pins the
// classification boundary of the post-conversion rejections: the decodable 4xx
// codes the ConvertNatPublicIpToEip API answers once the conversion has already
// taken effect (a concurrent conversion raced between the precheck and the
// call) route the create to the reconciliation wait instead of the immediate
// failure, together with the conflict codes and the other ambiguous outcomes.
// The status bounds keep the conflict status, the decodable 5xx and the errors
// without a status out of the set, so they stay with their own classification.
func TestUnitEcsInstancePublicIpToEipPostConversionRejected(t *testing.T) {
	testCases := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "nil",
			err:      nil,
			expected: false,
		},
		{
			name:     "decodable_403_forbidden_invalid_public_bandwidth",
			err:      fmt.Errorf("calling Ecs: %w", &tea.SDKError{Code: tea.String("Forbidden.InvalidPublicBandwidth"), StatusCode: tea.Int(403)}),
			expected: true,
		},
		{
			name:     "decodable_404_invalid_instance_ip_address_missing",
			err:      fmt.Errorf("calling Ecs: %w", &tea.SDKError{Code: tea.String("InvalidInstance.IpAddressMissing"), StatusCode: tea.Int(404)}),
			expected: true,
		},
		{
			name:     "decodable_403_operation_denied",
			err:      fmt.Errorf("calling Ecs: %w", &tea.SDKError{Code: tea.String("OperationDenied"), StatusCode: tea.Int(403)}),
			expected: true,
		},
		{
			name:     "post_conversion_code_at_500_is_not_a_post_conversion_rejection",
			err:      fmt.Errorf("calling Ecs: %w", &tea.SDKError{Code: tea.String("OperationDenied"), StatusCode: tea.Int(500)}),
			expected: false,
		},
		{
			name:     "post_conversion_code_at_409_stays_a_conflict",
			err:      fmt.Errorf("calling Ecs: %w", &tea.SDKError{Code: tea.String("OperationDenied"), StatusCode: tea.Int(409)}),
			expected: false,
		},
		{
			name:     "other_decodable_403_is_not_a_post_conversion_rejection",
			err:      fmt.Errorf("calling Ecs: %w", &tea.SDKError{Code: tea.String("Forbidden.RiskControl"), StatusCode: tea.Int(403)}),
			expected: false,
		},
		{
			name:     "post_conversion_code_without_status_is_not_a_post_conversion_rejection",
			err:      fmt.Errorf("calling Ecs: %w", &tea.SDKError{Code: tea.String("InvalidInstance.IpAddressMissing")}),
			expected: false,
		},
		{
			name:     "conflict_code_is_not_a_post_conversion_rejection",
			err:      fmt.Errorf("calling Ecs: %w", &tea.SDKError{Code: tea.String("OperationConflict"), StatusCode: tea.Int(409)}),
			expected: false,
		},
		{
			name:     "transport_sentinel_is_not_a_post_conversion_rejection",
			err:      fmt.Errorf("calling Ecs: %w", tfclient.ErrRpcRejectedResponse),
			expected: false,
		},
		{
			name:     "context_error_is_not_a_post_conversion_rejection",
			err:      fmt.Errorf("calling Ecs: %w", context.DeadlineExceeded),
			expected: false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := instancePublicIpToEipPostConversionRejected(testCase.err)
			assert.Equal(t, testCase.expected, got, "instancePublicIpToEipPostConversionRejected(%v) = %v, want %v", testCase.err, got, testCase.expected)
		})
	}
}

// TestUnitEcsInstancePublicIpToEipMissingAddressDiagnosis pins the verdict the
// precheck reports for an instance that kept answering with no public address at
// all: a cancelled apply keeps the operation-ended error (the diagnosis would
// misattribute the cancellation to the business precondition), while both a
// confirmation window that ended on its own and a create budget that expired
// during the wait — the create timeout shorter than the window the third
// formal review round re-measured — get the business precondition diagnosis
// with the no-conversion guarantee, so the actionable verdict is reached at any
// create budget.
func TestUnitEcsInstancePublicIpToEipMissingAddressDiagnosis(t *testing.T) {
	t.Run("cancelled apply keeps the operation ended error", func(t *testing.T) {
		var diags diag.Diagnostics
		instancePublicIpToEipReportMissingAddress(&diags, context.Canceled, "i-abc123")
		errs := diags.Errors()
		assert.Len(t, errs, 1, "the cancelled precheck reports exactly one error, got %d", len(errs))
		if len(errs) == 1 {
			assert.Contains(t, errs[0].Summary(), "create timeout expired while waiting for the public IP address", "summary = %q", errs[0].Summary())
			assert.Contains(t, errs[0].Detail(), "cancelled", "detail = %q", errs[0].Detail())
			assert.NotContains(t, errs[0].Summary(), "has no classic public IP address", "summary = %q", errs[0].Summary())
		}
	})
	t.Run("create budget expired during the wait gets the business diagnosis", func(t *testing.T) {
		var diags diag.Diagnostics
		instancePublicIpToEipReportMissingAddress(&diags, context.DeadlineExceeded, "i-abc123")
		errs := diags.Errors()
		assert.Len(t, errs, 1, "the expired precheck reports exactly one error, got %d", len(errs))
		if len(errs) == 1 {
			assert.Contains(t, errs[0].Summary(), "instance i-abc123 has no classic public IP address", "summary = %q", errs[0].Summary())
			assert.Contains(t, errs[0].Detail(), "until the create timeout (including the state checks before the conversion) expired", "detail = %q", errs[0].Detail())
			assert.Contains(t, errs[0].Detail(), "no conversion was performed", "detail = %q", errs[0].Detail())
			assert.Contains(t, errs[0].Detail(), "public bandwidth of at least 1 Mbit/s", "detail = %q", errs[0].Detail())
		}
	})
	t.Run("confirmation window ended on its own gets the business diagnosis", func(t *testing.T) {
		var diags diag.Diagnostics
		instancePublicIpToEipReportMissingAddress(&diags, nil, "i-abc123")
		errs := diags.Errors()
		assert.Len(t, errs, 1, "the ended precheck window reports exactly one error, got %d", len(errs))
		if len(errs) == 1 {
			assert.Contains(t, errs[0].Summary(), "instance i-abc123 has no classic public IP address", "summary = %q", errs[0].Summary())
			assert.Contains(t, errs[0].Detail(), "within the confirmation window before the conversion", "detail = %q", errs[0].Detail())
			assert.Contains(t, errs[0].Detail(), "public bandwidth of at least 1 Mbit/s", "detail = %q", errs[0].Detail())
		}
	})
}

// TestUnitEcsInstancePublicIpToEipWritePolicyRetriesConflictCodes pins the
// retry composition of the ConvertNatPublicIpToEip write: the conflict codes
// the API answers while a previous request is still processing (and once the
// conversion already took effect) must be retryable under the policy the create
// passes to helper.RetryWithPolicy, so a transient conflict resolves within the
// conflict retry window instead of failing the write at the first response. The
// same codes under the bare non-idempotent policy stay non-retryable, which is
// what proves WithExtraCodes is what makes them retryable, and a decodable
// business rejection stays non-retryable under the composed policy, so a
// deterministic 4xx is never replayed. The errors are bare SDK errors, the
// shape RpcPostWithContext returns for a decodable business response: the code
// matching of the retry policy runs on direct type assertions, so a wrapped
// error would classify as non-retryable regardless of its code.
func TestUnitEcsInstancePublicIpToEipWritePolicyRetriesConflictCodes(t *testing.T) {
	barePolicy := helper.NonIdempotentWritePolicy()
	writePolicy := barePolicy.WithExtraCodes(instancePublicIpToEipWriteConflictCodes...)
	conflictError := func(code string, status int) error {
		return &tea.SDKError{Code: tea.String(code), StatusCode: tea.Int(status)}
	}
	for _, code := range instancePublicIpToEipWriteConflictCodes {
		t.Run("conflict code "+code+" is retried by the write policy", func(t *testing.T) {
			class := helper.ClassifyRetryError(conflictError(code, 409), writePolicy.ExtraRetryable)
			assert.NotEqual(t, helper.RetryClassNonRetryable, class, "conflict code %s must be retryable under the composed write policy", code)
			assert.NotEqual(t, helper.RetryClassThrottling, class, "conflict code %s is a conflict, not throttling", code)
		})
		t.Run("conflict code "+code+" stays non-retryable without the extra codes", func(t *testing.T) {
			class := helper.ClassifyRetryError(conflictError(code, 409), barePolicy.ExtraRetryable)
			assert.Equal(t, helper.RetryClassNonRetryable, class, "conflict code %s must not be retryable under the bare non-idempotent policy", code)
		})
	}
	t.Run("decodable business rejection stays non-retryable", func(t *testing.T) {
		class := helper.ClassifyRetryError(conflictError("InvalidInstanceId.NotFound", 403), writePolicy.ExtraRetryable)
		assert.Equal(t, helper.RetryClassNonRetryable, class, "a decodable 4xx business rejection must not be replayed")
	})
}

// TestUnitEcsInstancePublicIpToEipAllocationGapWarning pins the shared warning
// of the two conversion paths that can stop before the allocation ID is
// visible: the post-success confirmation and the failure reconciliation. The
// warning must be surfaced (not an error and not silent), because the empty
// allocation_id it reports is what the takeover runbook needs.
func TestUnitEcsInstancePublicIpToEipAllocationGapWarning(t *testing.T) {
	var diags diag.Diagnostics
	instancePublicIpToEipWarnAllocationGap(&diags)
	warnings := diags.Warnings()
	assert.Len(t, warnings, 1, "the allocation gap must surface exactly one warning, got %d", len(warnings))
	assert.Empty(t, diags.Errors(), "the allocation gap is a warning, not an error")
	if len(warnings) == 1 {
		assert.Contains(t, warnings[0].Summary(), "Confirming the EIP address", "summary = %q", warnings[0].Summary())
		assert.Contains(t, warnings[0].Detail(), "allocation ID", "detail = %q", warnings[0].Detail())
		assert.Contains(t, warnings[0].Detail(), "next refresh", "detail = %q", warnings[0].Detail())
	}
}

// TestUnitEcsInstancePublicIpToEipConfirmedAddress pins the address recorded
// right after the conversion is confirmed effective: the address
// DescribeInstances reports (the classic address wins while both are reported,
// which never happens post-conversion, but pins the precedence), and the
// classic address observed before the conversion while the converted EIP
// address is still propagating and the classic address is already gone.
func TestUnitEcsInstancePublicIpToEipConfirmedAddress(t *testing.T) {
	testCases := []struct {
		name            string
		instance        map[string]interface{}
		classicPublicIp string
		want            string
	}{
		{
			name:            "EIP address visible",
			instance:        map[string]interface{}{"EipAddress": map[string]interface{}{"IpAddress": "47.98.100.1", "AllocationId": "eip-abc123"}},
			classicPublicIp: "47.98.100.1",
			want:            "47.98.100.1",
		},
		{
			name:            "allocation-only visibility keeps the classic address",
			instance:        map[string]interface{}{"EipAddress": map[string]interface{}{"AllocationId": "eip-abc123"}},
			classicPublicIp: "47.98.100.1",
			want:            "47.98.100.1",
		},
		{
			name:            "no reported address keeps the classic address",
			instance:        map[string]interface{}{"InstanceId": "i-abc123"},
			classicPublicIp: "47.98.100.1",
			want:            "47.98.100.1",
		},
		{
			name:            "no reported address and no classic address records empty",
			instance:        map[string]interface{}{"InstanceId": "i-abc123"},
			classicPublicIp: "",
			want:            "",
		},
		{
			name:            "nil instance keeps the classic address",
			instance:        nil,
			classicPublicIp: "47.98.100.1",
			want:            "47.98.100.1",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := instancePublicIpToEipConfirmedAddress(testCase.instance, testCase.classicPublicIp)
			assert.Equal(t, testCase.want, got, "instancePublicIpToEipConfirmedAddress(%v, %q) = %q, want %q", testCase.instance, testCase.classicPublicIp, got, testCase.want)
		})
	}
}

// TestUnitEcsInstancePublicIpToEipRecordedAddresses pins the persistence rules
// of the computed address attributes across a refresh: the remote view whenever
// the instance reports an address or an allocation ID, the last known address
// kept only inside the allocation-only visibility window right after a
// conversion, and the zeroed pair once the instance reports neither.
func TestUnitEcsInstancePublicIpToEipRecordedAddresses(t *testing.T) {
	strPtr := func(v string) types.String { return types.StringValue(v) }
	testCases := []struct {
		name            string
		instance        map[string]interface{}
		priorIpAddress  types.String
		priorAllocation types.String
		wantIpAddress   string
		wantAllocation  string
	}{
		{
			name: "classic public IP visible records the remote view with no allocation",
			instance: map[string]interface{}{
				"PublicIpAddress": map[string]interface{}{"IpAddress": []interface{}{"47.98.100.1"}},
			},
			priorIpAddress:  types.StringNull(),
			priorAllocation: types.StringNull(),
			wantIpAddress:   "47.98.100.1",
			wantAllocation:  "",
		},
		{
			name: "converted instance records both the EIP address and the allocation ID",
			instance: map[string]interface{}{
				"EipAddress": map[string]interface{}{"IpAddress": "47.98.100.1", "AllocationId": "eip-abc123"},
			},
			priorIpAddress:  strPtr("47.98.100.1"),
			priorAllocation: strPtr(""),
			wantIpAddress:   "47.98.100.1",
			wantAllocation:  "eip-abc123",
		},
		{
			name: "allocation-only visibility keeps the last known address",
			instance: map[string]interface{}{
				"EipAddress": map[string]interface{}{"IpAddress": "", "AllocationId": "eip-abc123"},
			},
			priorIpAddress:  strPtr("47.98.100.1"),
			priorAllocation: strPtr(""),
			wantIpAddress:   "47.98.100.1",
			wantAllocation:  "eip-abc123",
		},
		{
			name: "allocation-only visibility with a null prior records an empty address",
			instance: map[string]interface{}{
				"EipAddress": map[string]interface{}{"AllocationId": "eip-abc123"},
			},
			priorIpAddress:  types.StringNull(),
			priorAllocation: types.StringNull(),
			wantIpAddress:   "",
			wantAllocation:  "eip-abc123",
		},
		{
			name: "allocation-only visibility with an empty prior address keeps the empty string",
			instance: map[string]interface{}{
				"EipAddress": map[string]interface{}{"AllocationId": "eip-abc123"},
			},
			priorIpAddress:  strPtr(""),
			priorAllocation: strPtr(""),
			wantIpAddress:   "",
			wantAllocation:  "eip-abc123",
		},
		{
			name:            "neither reported zeroes both attributes whatever the state recorded",
			instance:        map[string]interface{}{"InstanceId": "i-abc123"},
			priorIpAddress:  strPtr("47.98.100.1"),
			priorAllocation: strPtr("eip-abc123"),
			wantIpAddress:   "",
			wantAllocation:  "",
		},
		{
			name:            "neither reported on a fresh import records the converged empty strings",
			instance:        map[string]interface{}{"InstanceId": "i-abc123"},
			priorIpAddress:  types.StringNull(),
			priorAllocation: types.StringNull(),
			wantIpAddress:   "",
			wantAllocation:  "",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			ipAddress, allocationId := instancePublicIpToEipRecordedAddresses(testCase.instance, testCase.priorIpAddress, testCase.priorAllocation)
			assert.Equal(t, testCase.wantIpAddress, ipAddress.ValueString(), "recorded ip_address = %q, want %q", ipAddress.ValueString(), testCase.wantIpAddress)
			assert.Equal(t, testCase.wantAllocation, allocationId.ValueString(), "recorded allocation_id = %q, want %q", allocationId.ValueString(), testCase.wantAllocation)
		})
	}
}

// newPublicIpToEipDescribeTestService builds an ECS service whose Ecs endpoint
// is the given local stub, so instancePublicIpToEipDescribe is exercised
// without real credentials or network access.
func newPublicIpToEipDescribeTestService(t *testing.T, endpoint string) *Service {
	t.Helper()
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("test-key").
		SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("create test credential: %v", err)
	}
	endpoints := new(sync.Map)
	client, err := tfclient.NewClient(&config.Config{
		AccessKey:            "test-key",
		SecretKey:            "test-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		ClientReadTimeout:    6 * 60 * 1000,
		ClientConnectTimeout: 60000,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatalf("create loopback client: %v", err)
	}
	endpoints.Store("ecs", strings.TrimPrefix(endpoint, "http://"))
	return NewService(client)
}

// TestUnitEcsInstancePublicIpToEipDescribe pins the contract of the raw read:
// an answer describing the requested instance is returned as found, an empty
// or absent instance list is the absence of the instance (found=false, no
// error), an answer that does not decode into the documented shape or that
// describes a different instance stays an error, and a cancelled operation
// aborts the HTTP round trip with the context error instead of leaking it.
func TestUnitEcsInstancePublicIpToEipDescribe(t *testing.T) {
	instanceId := "i-abc123"
	describeBody := func(instances string) string {
		return fmt.Sprintf(`{"RequestId":"req-1","Instances":{"Instance":%s}}`, instances)
	}

	testCases := []struct {
		name      string
		body      string
		wantFound bool
		wantErr   bool
	}{
		{
			name:      "the requested instance is found",
			body:      describeBody(fmt.Sprintf(`[{"InstanceId":%q,"Status":"Running"}]`, instanceId)),
			wantFound: true,
		},
		{
			name:      "an empty instance list is the absence of the instance",
			body:      describeBody(`[]`),
			wantFound: false,
		},
		{
			name:      "an absent Instances node is the absence of the instance",
			body:      `{"RequestId":"req-1"}`,
			wantFound: false,
		},
		{
			name:    "an Instances node that is not a list is an error",
			body:    describeBody(`{"Unexpected":true}`),
			wantErr: true,
		},
		{
			name:    "an instance item that is not an object is an error",
			body:    describeBody(`["not-an-object"]`),
			wantErr: true,
		},
		{
			name:    "an item describing a different instance is an error",
			body:    describeBody(`[{"InstanceId":"i-other"}]`),
			wantErr: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(testCase.body))
			}))
			t.Cleanup(server.Close)
			svc := newPublicIpToEipDescribeTestService(t, server.URL)

			instance, found, err := instancePublicIpToEipDescribe(context.Background(), svc, instanceId)
			if testCase.wantErr {
				assert.Error(t, err, "instancePublicIpToEipDescribe must report an error for body %s", testCase.body)
				assert.False(t, found, "an error answer must not report the instance as found")
				return
			}
			assert.NoError(t, err, "instancePublicIpToEipDescribe must not report an error for body %s", testCase.body)
			assert.Equal(t, testCase.wantFound, found, "found = %v, want %v for body %s", found, testCase.wantFound, testCase.body)
			if testCase.wantFound {
				assert.Equal(t, instanceId, instancePublicIpToEipString(instance, "InstanceId"), "the returned instance must describe %s", instanceId)
			} else {
				assert.Nil(t, instance, "an absent instance must return a nil snapshot, got %v", instance)
			}
		})
	}

	t.Run("a cancelled operation aborts the round trip with the context error", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		svc := newPublicIpToEipDescribeTestService(t, "http://127.0.0.1:1")
		instance, found, err := instancePublicIpToEipDescribe(ctx, svc, instanceId)
		assert.Error(t, err, "a cancelled operation must not report success")
		assert.True(t, errors.Is(err, context.Canceled), "error = %v, want context.Canceled in its chain", err)
		assert.False(t, found, "a cancelled operation must not report the instance as found")
		assert.Nil(t, instance, "a cancelled operation must return a nil snapshot")
	})
}

// TestUnitEcsInstancePublicIpToEipWaitCancellationPropagates pins the
// cancellation contract of the shared wait: an apply cancelled before or
// during the wait fails with context.Canceled instead of the wait expiring
// gracefully, whatever the SDK state waiter does with the cancellation (it
// either returns the context error itself or reports the failed refresh,
// and both paths converge on the propagated cancellation here).
func TestUnitEcsInstancePublicIpToEipWaitCancellationPropagates(t *testing.T) {
	pendingInstance := fmt.Sprintf(`[{"InstanceId":%q,"Status":"Starting"}]`, "i-abc123")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(fmt.Sprintf(`{"RequestId":"req-1","Instances":{"Instance":%s}}`, pendingInstance)))
	}))
	t.Cleanup(server.Close)
	svc := newPublicIpToEipDescribeTestService(t, server.URL)
	cond := func(map[string]interface{}) bool { return false }

	t.Run("cancelled before the wait", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		cancel()
		instance, found, err := waitInstancePublicIpToEip(ctx, svc, "i-abc123", cond)
		assert.Error(t, err, "a cancelled apply must fail the wait")
		assert.True(t, errors.Is(err, context.Canceled), "error = %v, want context.Canceled in its chain", err)
		assert.False(t, found, "a cancelled apply must not report the condition as met")
		assert.Nil(t, instance, "a cancelled apply must return no snapshot")
	})

	t.Run("cancelled during the wait", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		go func() {
			time.Sleep(300 * time.Millisecond)
			cancel()
		}()
		instance, found, err := waitInstancePublicIpToEip(ctx, svc, "i-abc123", cond)
		assert.Error(t, err, "a cancelled apply must fail the wait")
		assert.True(t, errors.Is(err, context.Canceled), "error = %v, want context.Canceled in its chain", err)
		assert.False(t, found, "a cancelled apply must not report the condition as met")
		assert.Nil(t, instance, "a cancelled apply must return no snapshot")
	})
}

// TestUnitEcsInstancePublicIpToEipWaitDeadlineExpiresGracefully pins the
// budget contract of the shared wait: a condition that never holds ends the
// wait without an error once the operation budget is exhausted, reporting the
// last observed response for the caller to judge.
func TestUnitEcsInstancePublicIpToEipWaitDeadlineExpiresGracefully(t *testing.T) {
	pendingInstance := fmt.Sprintf(`[{"InstanceId":%q,"Status":"Starting"}]`, "i-abc123")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(fmt.Sprintf(`{"RequestId":"req-1","Instances":{"Instance":%s}}`, pendingInstance)))
	}))
	t.Cleanup(server.Close)
	svc := newPublicIpToEipDescribeTestService(t, server.URL)

	// A budget that covers the first poll delay but never reaches the second
	// poll: the wait runs one refresh and then expires on the deadline.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	instance, found, err := waitInstancePublicIpToEip(ctx, svc, "i-abc123", func(map[string]interface{}) bool { return false })
	assert.NoError(t, err, "an exhausted budget must end the wait gracefully, got %v", err)
	assert.False(t, found, "an expired wait must not report the condition as met")
	if instance != nil {
		// The waiter may or may not have observed a response before the deadline;
		// when it did, the snapshot must be the one the server answered.
		assert.Equal(t, "i-abc123", instancePublicIpToEipString(instance, "InstanceId"), "the last observed snapshot must describe the watched instance")
	}
}
