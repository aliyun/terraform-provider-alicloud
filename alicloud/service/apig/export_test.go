package apig

import (
	"context"
	"time"
)

// export_test.go exposes the renewal helpers to the external apig_test package
// so the resource unit tests can stay in the same-stem ACC file
// (resource_alicloud_apig_gateway_test.go, package apig_test) as required by the
// product-package test organization rule. These are test-only aliases compiled
// only into the test binary; the production API and behavior are unchanged.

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
