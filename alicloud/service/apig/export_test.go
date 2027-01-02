package apig

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// export_test.go exposes internal helpers (gateway renewal and elastic policy
// waiter/not-found/request checks) to the external apig_test package, so the
// resource unit tests can stay in the same-stem ACC files (package apig_test)
// as required by the product-package test organization rule. These are
// test-only aliases compiled only into the test binary; the production API
// and behavior are unchanged.

var (
	ApigRetryCallForTest                     = apigRetryCall
	GatewayRenewalInstancePageForTest        = gatewayRenewalInstancePage
	GatewayRenewalErrorCauseForTest          = gatewayRenewalErrorCause
	GatewayRenewalConvergedForTest           = gatewayRenewalConverged
	GatewayRenewalTotalCountForTest          = gatewayRenewalTotalCount
	GatewayRenewalAttributesInConfigForTest  = gatewayRenewalAttributesInConfig
	GatewayRenewalPageSizeForTest            = gatewayRenewalPageSize
	CheckGatewayRenewalPaymentTypeForTest    = checkGatewayRenewalPaymentType
	CheckGatewayRenewalCompanionInRawForTest = checkGatewayRenewalCompanionInRawConfig
	CheckGatewayRenewalPeriodStatusForTest   = checkGatewayRenewalPeriodStatus
	SetGatewayRenewalForTest                 = setGatewayRenewal
	SetGatewayRenewalWithPostForTest         = setGatewayRenewalWithPost
	SetGatewayRenewalWithCallsForTest        = setGatewayRenewalWithCalls
	SetGatewayRenewalStateForTest            = setGatewayRenewalState
	ResourceGatewayReadWithDeadlineForTest   = resourceGatewayReadWithDeadline
	ResourceGatewayUpdateForTest             = resourceGatewayUpdate
	UpdateGatewayLogConfigForTest            = updateGatewayLogConfig
	WaitForGatewayRenewalConvergenceForTest  = waitForGatewayRenewalConvergence
	GatewayUpdateFinalReadReserveForTest     = gatewayUpdateFinalReadReserve
	GatewayReadFeatureQueryReserveForTest    = gatewayReadFeatureQueryReserve
	GatewayReadRenewalLookupBudgetForTest    = gatewayReadRenewalLookupBudget
)

// GatewayRenewalCreateTailWindow is the create-tail replay window of terminal
// SetRenewal refusals, exported for the renewal unit tests.
const GatewayRenewalCreateTailWindow = gatewayRenewalCreateTailWindow

func DescribeGatewayQueryAvailableInstancesByIDWithPostForTest(s *Service, id string, retryTimeout time.Duration, post func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error)) (map[string]interface{}, error) {
	return s.describeGatewayQueryAvailableInstancesByIDWithPost(id, retryTimeout, post)
}

func GatewayQuotaRuleIsNotFoundForTest(err error) bool {
	return gatewayQuotaRuleIsNotFound(err)
}

func GatewayQuotaRuleResponseDataForTest(response map[string]interface{}, gatewayId, ruleId string) (map[string]interface{}, bool, error) {
	return gatewayQuotaRuleResponseData(response, gatewayId, ruleId)
}

func GatewayQuotaRuleAcceptedForTest(response map[string]interface{}, gatewayId, action string) (string, string) {
	ruleId, diags := gatewayQuotaRuleAccepted(response, gatewayId, action)
	if diags.HasError() {
		return ruleId, diags[0].Summary() + ": " + diags[0].Detail()
	}
	return ruleId, ""
}

func GatewayQuotaRuleCollectSubjectsForTest(fetch func(page int) (map[string]interface{}, error), data map[string]interface{}, gatewayId, ruleId string) ([]string, []string, error) {
	return gatewayQuotaRuleCollectSubjects(fetch, data, gatewayId, ruleId)
}

func GatewayQuotaRuleSubjectConflictForTest(subjectType types.String, consumerIds, consumerGroupIds types.Set) (string, string) {
	return gatewayQuotaRuleSubjectConflict(subjectType, consumerIds, consumerGroupIds)
}

func GatewayQuotaRulePeriodConflictForTest(windowAlignment, periodType types.String, periodMultiplier types.Int64) (string, string) {
	return gatewayQuotaRulePeriodConflict(windowAlignment, periodType, periodMultiplier)
}

func GatewayQuotaRulesHasNextPageForTest(collected, totalSize, pageLength, serverPageSize, requestedPageSize int) bool {
	return gatewayQuotaRulesHasNextPage(collected, totalSize, pageLength, serverPageSize, requestedPageSize)
}

func GatewayQuotaRulesPeriodMultiplierForTest(item map[string]interface{}) (int64, bool) {
	value := gatewayQuotaRulesPeriodMultiplier(item)
	if value.IsNull() || value.IsUnknown() {
		return 0, false
	}
	return value.ValueInt64(), true
}

// ElasticPolicyExpectationForTest describes the planned writable fields the
// elastic policy waiter must observe; it lets unit tests drive the waiter
// without constructing a full framework plan.
type ElasticPolicyExpectationForTest struct {
	GatewayId                 string
	Enabled                   bool
	ElasticType               *string
	MaxUnits                  *int64
	LoadWarningThreshold      *bool
	TimePolicyList            []string
	EnableScaleTimePolicyList []string
}

func (e ElasticPolicyExpectationForTest) model() gatewayElasticPolicyResourceModel {
	model := gatewayElasticPolicyResourceModel{
		GatewayId:                 types.StringValue(e.GatewayId),
		ElasticEnabled:            types.BoolValue(e.Enabled),
		ElasticType:               types.StringNull(),
		MaxUnits:                  types.Int64Null(),
		LoadWarningThreshold:      types.BoolNull(),
		TimePolicyList:            types.ListNull(types.ObjectType{AttrTypes: gatewayElasticTimePolicyAttrTypes}),
		EnableScaleTimePolicyList: types.ListNull(types.ObjectType{AttrTypes: gatewayElasticScaleTimePolicyAttrTypes}),
	}
	if e.ElasticType != nil {
		model.ElasticType = types.StringValue(*e.ElasticType)
	}
	if e.MaxUnits != nil {
		model.MaxUnits = types.Int64Value(*e.MaxUnits)
	}
	if e.LoadWarningThreshold != nil {
		model.LoadWarningThreshold = types.BoolValue(*e.LoadWarningThreshold)
	}
	if len(e.TimePolicyList) > 0 {
		values := make([]attr.Value, 0, len(e.TimePolicyList))
		for _, entry := range e.TimePolicyList {
			parts := strings.Split(entry, "|")
			units, _ := strconv.ParseInt(parts[0], 10, 64)
			values = append(values, types.ObjectValueMust(gatewayElasticTimePolicyAttrTypes, map[string]attr.Value{
				"units":      types.Int64Value(units),
				"start_time": types.StringValue(parts[1]),
				"end_time":   types.StringValue(parts[2]),
			}))
		}
		model.TimePolicyList = types.ListValueMust(types.ObjectType{AttrTypes: gatewayElasticTimePolicyAttrTypes}, values)
	}
	if len(e.EnableScaleTimePolicyList) > 0 {
		values := make([]attr.Value, 0, len(e.EnableScaleTimePolicyList))
		for _, entry := range e.EnableScaleTimePolicyList {
			parts := strings.Split(entry, "|")
			values = append(values, types.ObjectValueMust(gatewayElasticScaleTimePolicyAttrTypes, map[string]attr.Value{
				"start_time": types.StringValue(parts[0]),
				"end_time":   types.StringValue(parts[1]),
			}))
		}
		model.EnableScaleTimePolicyList = types.ListValueMust(types.ObjectType{AttrTypes: gatewayElasticScaleTimePolicyAttrTypes}, values)
	}
	return model
}

func GatewayElasticPolicyIsNotFoundForTest(err error) bool {
	return gatewayElasticPolicyIsNotFound(err)
}

func GatewayElasticPolicyEnabledValueForTest(data map[string]interface{}) (bool, error) {
	return gatewayElasticPolicyEnabledValue(data)
}

func GatewayElasticPolicyWaitMatchedForTest(ctx context.Context, fetch func(context.Context, time.Time) (map[string]interface{}, error), expectation ElasticPolicyExpectationForTest, deadline time.Time, interval time.Duration) (map[string]interface{}, error) {
	model := expectation.model()
	return gatewayElasticPolicyWaitMatched(ctx, fetch, &model, deadline, interval)
}

// ElasticPolicyRequestBodyForTest describes one elastic policy request so unit
// tests can pin the explicit-empty and explicit-false write semantics.
type ElasticPolicyRequestBodyForTest struct {
	Enabled                   bool
	ElasticType               *string
	MaxUnits                  *int64
	LoadWarningThreshold      *bool
	TimePolicyList            *[]string
	EnableScaleTimePolicyList *[]string
}

func GatewayElasticPolicyRequestBodyForTest(input ElasticPolicyRequestBodyForTest) (map[string]interface{}, string) {
	model := gatewayElasticPolicyResourceModel{
		ElasticEnabled:            types.BoolValue(input.Enabled),
		ElasticType:               types.StringNull(),
		MaxUnits:                  types.Int64Null(),
		LoadWarningThreshold:      types.BoolNull(),
		TimePolicyList:            types.ListNull(types.ObjectType{AttrTypes: gatewayElasticTimePolicyAttrTypes}),
		EnableScaleTimePolicyList: types.ListNull(types.ObjectType{AttrTypes: gatewayElasticScaleTimePolicyAttrTypes}),
	}
	if input.ElasticType != nil {
		model.ElasticType = types.StringValue(*input.ElasticType)
	}
	if input.MaxUnits != nil {
		model.MaxUnits = types.Int64Value(*input.MaxUnits)
	}
	if input.LoadWarningThreshold != nil {
		model.LoadWarningThreshold = types.BoolValue(*input.LoadWarningThreshold)
	}
	if input.TimePolicyList != nil {
		values := make([]attr.Value, 0, len(*input.TimePolicyList))
		for _, entry := range *input.TimePolicyList {
			parts := strings.Split(entry, "|")
			units, _ := strconv.ParseInt(parts[0], 10, 64)
			values = append(values, types.ObjectValueMust(gatewayElasticTimePolicyAttrTypes, map[string]attr.Value{
				"units":      types.Int64Value(units),
				"start_time": types.StringValue(parts[1]),
				"end_time":   types.StringValue(parts[2]),
			}))
		}
		model.TimePolicyList = types.ListValueMust(types.ObjectType{AttrTypes: gatewayElasticTimePolicyAttrTypes}, values)
	}
	if input.EnableScaleTimePolicyList != nil {
		values := make([]attr.Value, 0, len(*input.EnableScaleTimePolicyList))
		for _, entry := range *input.EnableScaleTimePolicyList {
			parts := strings.Split(entry, "|")
			values = append(values, types.ObjectValueMust(gatewayElasticScaleTimePolicyAttrTypes, map[string]attr.Value{
				"start_time": types.StringValue(parts[0]),
				"end_time":   types.StringValue(parts[1]),
			}))
		}
		model.EnableScaleTimePolicyList = types.ListValueMust(types.ObjectType{AttrTypes: gatewayElasticScaleTimePolicyAttrTypes}, values)
	}
	body, diags := gatewayElasticPolicyRequest(context.Background(), model, nil)
	if diags.HasError() {
		return nil, diags[0].Summary() + ": " + diags[0].Detail()
	}
	return body, ""
}
