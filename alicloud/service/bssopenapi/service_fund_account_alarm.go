package bssopenapi

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

// The low-available-amount alarm APIs (SetFundAccountLowAvailableAmountAlarm,
// GetFundAccountLowAvailableAmountAlarm and
// CancelFundAccountLowAvailableAmountAlarm) live on the 2023-09-30 version of
// BssOpenApi, like the bill subscription APIs.
const (
	bssFundAccountAlarmAPIVersion = "2023-09-30"
	bssFundAccountAlarmCallBudget = 5 * time.Minute
)

// bssFundAccountAlarmOwnerID is the resource ID of the alarm that addresses the
// fund account owned by the calling account: FundAccountId is omitted from
// every call, and the fund account IDs themselves are integers, so the marker
// cannot collide with a real account ID.
const bssFundAccountAlarmOwnerID = "owner"

// bssFundAccountAlarmRpcPost sends one GetFundAccountLowAvailableAmountAlarm
// request under the standard read retry policy: throttling and transient
// failures are retried inside the caller's budget, everything else fails on
// the first response.
func bssFundAccountAlarmRpcPost(ctx context.Context, client *tfclient.AliyunClient, typeName, action string, request map[string]interface{}) (map[string]interface{}, error) {
	return bssFundAccountAlarmRpcPostWithPolicy(ctx, client, typeName, action, request, helper.DefaultReadPolicy())
}

// bssFundAccountAlarmRpcPostOnce sends one alarm write under the
// non-idempotent write policy extended with the contract's transient code.
// SetFundAccountLowAvailableAmountAlarm and
// CancelFundAccountLowAvailableAmountAlarm accept no idempotency token, so
// server 5xx and transport failures fail on the first response instead of
// being replayed; the caller reconciles those outcomes with a read, because
// Set is an upsert of the whole alarm and Cancel removes the whole alarm.
// The service does report one transient outcome as a decoded 400 with Code
// "RequestTimeout": the request timed out before the service committed it,
// and the CRM contract marks it as retryable. That code is retried inside the
// call budget, and the replay converges for the same reason as the read
// reconciliation — the upsert and the removal both address the whole alarm,
// so a replay after a commit is the same end state as a first application.
func bssFundAccountAlarmRpcPostOnce(ctx context.Context, client *tfclient.AliyunClient, typeName, action string, request map[string]interface{}) (map[string]interface{}, error) {
	return bssFundAccountAlarmRpcPostWithPolicy(ctx, client, typeName, action, request, helper.NonIdempotentWritePolicy().WithExtraCodes("RequestTimeout"))
}

func bssFundAccountAlarmRpcPostWithPolicy(ctx context.Context, client *tfclient.AliyunClient, typeName, action string, request map[string]interface{}, policy helper.RetryPolicy) (map[string]interface{}, error) {
	if ctxErr := ctx.Err(); ctxErr != nil {
		// The sentinel keeps the answer of the pre-execution check
		// distinguishable from a transport failure the service may still have
		// applied: this request is proven never to have left the provider.
		return nil, errs.WrapErrorf(fmt.Errorf("%s %w: %v", action, tfclient.ErrRpcRequestNotSent, ctxErr), errs.DefaultErrorMsg, typeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	opCtx, cancel := context.WithTimeout(ctx, bssFundAccountAlarmCallBudget)
	defer cancel()
	call := func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(opCtx, "BssOpenApi", bssFundAccountAlarmAPIVersion, action, nil, request)
	}
	response, err := helper.RetryWithPolicy(opCtx, 0, policy, call)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, typeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return response, nil
}

// bssFundAccountAlarmWriteNotSent reports whether a failed alarm write is
// proven never to have left the provider: the operation context ended before
// the transport began, so the request never reached the service and the
// failure is a refusal rather than an unknown outcome a read would have to
// reconcile. The pre-execution check of bssFundAccountAlarmRpcPostWithPolicy
// and the client's own context checks both wrap the sentinel into the error
// they return.
func bssFundAccountAlarmWriteNotSent(err error) bool {
	return bssReportDefinitionErrorMatches(err, tfclient.ErrRpcRequestNotSent)
}

// bssFundAccountAlarmRequest builds the form parameters the alarm calls share.
// FundAccountId is optional on every operation and defaults to the fund
// account owned by the calling account when omitted, so the owner address
// simply leaves it unset.
func bssFundAccountAlarmRequest(fundAccountId int64, owner bool) map[string]interface{} {
	request := make(map[string]interface{})
	if !owner {
		request["FundAccountId"] = fundAccountId
	}
	return request
}

// setBssOpenApiFundAccountAlarm sets the low-available-amount alarm of one
// fund account. Setting the alarm on an account that already carries one
// replaces the threshold, so the operation is an upsert.
func setBssOpenApiFundAccountAlarm(ctx context.Context, client *tfclient.AliyunClient, typeName string, fundAccountId int64, owner bool, thresholdAmount string) (map[string]interface{}, error) {
	request := bssFundAccountAlarmRequest(fundAccountId, owner)
	request["ThresholdAmount"] = thresholdAmount
	return bssFundAccountAlarmRpcPostOnce(ctx, client, typeName, "SetFundAccountLowAvailableAmountAlarm", request)
}

// getBssOpenApiFundAccountAlarm reads the alarm state of one fund account.
// Unlike Set and Cancel, which answer with a plain Boolean wrapped in Data,
// GetFundAccountLowAvailableAmountAlarm answers with the BalanceAlarmDTO at
// the top level of the response: AlarmEnabled and ThresholdAmount are root
// members. The service answers a fund account without an alarm with
// AlarmEnabled=false. AlarmEnabled is a documented member of the answer, so
// an answer that omits it breaks the response contract and is reported
// instead of being read as the disabled state: that reading would silently
// remove a managed resource on a response shape change. A member of another
// type is a contract break and is reported the same way.
func getBssOpenApiFundAccountAlarm(ctx context.Context, client *tfclient.AliyunClient, typeName string, fundAccountId int64, owner bool) (enabled bool, threshold string, err error) {
	request := bssFundAccountAlarmRequest(fundAccountId, owner)
	response, err := bssFundAccountAlarmRpcPost(ctx, client, typeName, "GetFundAccountLowAvailableAmountAlarm", request)
	if err != nil {
		return false, "", err
	}

	switch value := response["AlarmEnabled"].(type) {
	case bool:
		enabled = value
	case nil:
		// A 2xx answer that omits the documented AlarmEnabled member breaks
		// the response contract. Reading the absence as the disabled state
		// would silently remove a managed resource on a response shape change,
		// so the broken answer is reported instead of being interpreted.
		return false, "", fmt.Errorf("%s: the AlarmEnabled member of GetFundAccountLowAvailableAmountAlarm is absent", typeName)
	default:
		return false, "", fmt.Errorf("%s: the AlarmEnabled member of GetFundAccountLowAvailableAmountAlarm is %T, not a boolean", typeName, value)
	}
	if enabled {
		switch value := response["ThresholdAmount"].(type) {
		case string:
			threshold = value
		case float64:
			// The member is documented as a string, but an answer that carries
			// the amount as a JSON number is read as its decimal string instead
			// of being dropped: a dropped threshold would disable drift
			// detection and the write reconciliation silently.
			threshold = strconv.FormatFloat(value, 'f', -1, 64)
		case json.Number:
			parsed, err := value.Float64()
			if err != nil {
				return false, "", fmt.Errorf("%s: the ThresholdAmount member of GetFundAccountLowAvailableAmountAlarm is %q, not a decimal", typeName, value.String())
			}
			threshold = strconv.FormatFloat(parsed, 'f', -1, 64)
		case nil:
			// An absent member keeps the empty threshold; the caller's drift
			// detection reports an enabled alarm without a readable threshold.
		default:
			return false, "", fmt.Errorf("%s: the ThresholdAmount member of GetFundAccountLowAvailableAmountAlarm is %T, not a string or a number", typeName, value)
		}
	}
	return enabled, threshold, nil
}

// cancelBssOpenApiFundAccountAlarm cancels the low-available-amount alarm of
// one fund account.
func cancelBssOpenApiFundAccountAlarm(ctx context.Context, client *tfclient.AliyunClient, typeName string, fundAccountId int64, owner bool) (map[string]interface{}, error) {
	return bssFundAccountAlarmRpcPostOnce(ctx, client, typeName, "CancelFundAccountLowAvailableAmountAlarm", bssFundAccountAlarmRequest(fundAccountId, owner))
}

// bssFundAccountAlarmPlainBool reads the Data member of a plain Boolean
// result, which SetFundAccountLowAvailableAmountAlarm and
// CancelFundAccountLowAvailableAmountAlarm answer with. The caller decides
// what an absent member means. Set passes the documented default of true,
// because the write is verified with a read-back anyway, so the assumed
// verdict cannot stand unconfirmed; Cancel passes false, because only an
// explicit Data=true is the service's confirmation of the removal, and an
// answer without it must be reconciled with a read instead of being trusted.
func bssFundAccountAlarmPlainBool(response map[string]interface{}, typeName, action string, defaultValue bool) (bool, error) {
	value, ok := response["Data"]
	if !ok || value == nil {
		return defaultValue, nil
	}
	result, ok := value.(bool)
	if !ok {
		return false, fmt.Errorf("%s: the Data member of %s is %T, not a boolean", typeName, action, value)
	}
	return result, nil
}
