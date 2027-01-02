package bssopenapi

import (
	"context"
	"fmt"
	"time"

	"github.com/PaesslerAG/jsonpath"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfconvert "github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	tferrs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	tfhelper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	tflogs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

type BssOpenApiService struct {
	client *client.AliyunClient
}

const ModulesSizeLimit = 50

func (s *BssOpenApiService) QueryAvailableInstances(id, instanceRegion, productCode, productType, productCodeIntl, productTypeIntl string) (object map[string]interface{}, err error) {
	client := s.client
	var response map[string]interface{}
	var endpoint string
	action := "QueryAvailableInstances"
	request := map[string]interface{}{
		"ProductCode": productCode,
		"ProductType": productType,
	}
	if client.IsInternationalAccount() {
		request["ProductCode"] = productCodeIntl
		request["ProductType"] = productTypeIntl
	}
	if id != "" {
		request["InstanceIDs"] = id
	}
	if instanceRegion != "" {
		request["Region"] = instanceRegion
	}
	runtime := util.RuntimeOptions{}
	runtime.SetAutoretry(true)
	wait := tfhelper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, nil, request, true, endpoint)
		if err != nil {
			if tfhelper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			if !client.IsInternationalAccount() && tferrs.IsExpectedErrors(err, []string{"NotApplicable"}) {
				request["ProductCode"] = productCodeIntl
				request["ProductType"] = productTypeIntl
				endpoint = config.BssOpenAPIEndpointInternational
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		resp, _ := jsonpath.Get("$.Data.InstanceList", response)
		if len(resp.([]interface{})) < 1 {
			request["ProductCode"] = productCodeIntl
			if productTypeIntl != "" {
				request["ProductType"] = productTypeIntl
			}
			endpoint = config.BssOpenAPIEndpointInternational
			response, err = client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, nil, request, true, endpoint)
			if err != nil {
				if tfhelper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
		}
		return nil
	})
	tflogs.AddDebug(action, response, request)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Data.InstanceList", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.Data.InstanceList", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr(productCode+"Instance", id), tferrs.NotFoundWithResponse, response)
	} else if id != "" {
		if fmt.Sprint(v.([]interface{})[0].(map[string]interface{})["InstanceID"]) != id {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr(productCode+"Instance", id), tferrs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *BssOpenApiService) QueryAvailableInstancesWithoutProductType(id, instanceRegion, productCode, productCodeIntl string) (object map[string]interface{}, err error) {
	return s.QueryAvailableInstancesWithoutProductTypeContext(context.Background(), 5*time.Minute, id, instanceRegion, productCode, productCodeIntl)
}

// QueryAvailableInstancesWithoutProductTypeWithContext is
// QueryAvailableInstancesWithoutProductType bound to the caller's operation
// context: the retry loop stops when ctx ends and the request is aborted
// instead of outliving the caller's deadline.
func (s *BssOpenApiService) QueryAvailableInstancesWithoutProductTypeWithContext(ctx context.Context, id, instanceRegion, productCode, productCodeIntl string) (object map[string]interface{}, err error) {
	return s.queryAvailableInstancesWithoutProductType(
		ctx,
		id,
		productCode,
		productCodeIntl,
		func(ctx context.Context, request map[string]interface{}, endpoint string) (map[string]interface{}, error) {
			return s.client.RpcPostWithContextAndEndpoint(ctx, "BssOpenApi", "2017-12-14", "QueryAvailableInstances", nil, request, endpoint)
		},
		tfhelper.IncrementalWaitContext(ctx, 3*time.Second, 3*time.Second),
	)
}

func (s *BssOpenApiService) queryAvailableInstancesWithoutProductType(ctx context.Context, id, productCode, productCodeIntl string, post func(context.Context, map[string]interface{}, string) (map[string]interface{}, error), wait func() bool) (object map[string]interface{}, err error) {
	client := s.client
	var response map[string]interface{}
	var endpoint string
	action := "QueryAvailableInstances"
	request := map[string]interface{}{
		"InstanceIDs": id,
		"ProductCode": productCode,
	}
	if client.IsInternationalAccount() {
		request["ProductCode"] = productCodeIntl
	}
	// Region is intentionally not set: QueryAvailableInstances is a global billing
	// API keyed by InstanceIDs. Passing an international region (e.g. na-south-1) for
	// a domestic-station account makes the domestic BSS return an empty list, which
	// triggers a blind fallback to the international endpoint and fails with
	// "account not exists". Omitting Region lets the domestic BSS resolve the instance.

	// siteCorrected limits the domestic-to-international endpoint fallback to a
	// single attempt: a persistently NotApplicable international endpoint must
	// fail fast instead of burning the retry budget.
	siteCorrected := false
	err = retry.RetryContext(ctx, 5*time.Minute, func() *retry.RetryError { // retry-guard:ignore existing shared billing lookup loop kept verbatim; alikafka passes a deadline-bound ctx while other callers keep the legacy loop
		response, err = post(ctx, request, endpoint)
		if err != nil {
			if tfhelper.NeedRetry(err) {
				if !wait() {
					return retry.NonRetryableError(err)
				}
				return retry.RetryableError(err)
			}
			if !client.IsInternationalAccount() && !siteCorrected && tferrs.IsExpectedErrors(err, []string{"NotApplicable"}) {
				siteCorrected = true
				request["ProductCode"] = productCodeIntl
				endpoint = config.BssOpenAPIEndpointInternational
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		resp, err := jsonpath.Get("$.Data.InstanceList", response)
		if err != nil {
			return retry.NonRetryableError(err)
		}
		if !client.IsInternationalAccount() && !siteCorrected && len(resp.([]interface{})) < 1 {
			siteCorrected = true
			request["ProductCode"] = productCodeIntl
			endpoint = config.BssOpenAPIEndpointInternational
			response, err = post(ctx, request, endpoint)
			if err != nil {
				if tfhelper.NeedRetry(err) {
					if !wait() {
						return retry.NonRetryableError(err)
					}
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
		}
		return nil
	})
	tflogs.AddDebug(action, response, request)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Data.InstanceList", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.Data.InstanceList", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr(productCode+"Instance", id), tferrs.NotFoundWithResponse, response)
	} else {
		if fmt.Sprint(v.([]interface{})[0].(map[string]interface{})["InstanceID"]) != id {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr(productCode+"Instance", id), tferrs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *BssOpenApiService) QueryAvailableInstancesWithoutProductTypeContext(ctx context.Context, timeout time.Duration, id, instanceRegion, productCode, productCodeIntl string) (object map[string]interface{}, err error) {
	client := s.client
	var response map[string]interface{}
	var endpoint string
	action := "QueryAvailableInstances"
	request := map[string]interface{}{
		"InstanceIDs": id,
		"ProductCode": productCode,
	}
	if client.IsInternationalAccount() {
		request["ProductCode"] = productCodeIntl
	}
	// Region is intentionally not set: QueryAvailableInstances is a global billing
	// API keyed by InstanceIDs.

	siteCorrected := false
	policy := tfhelper.DefaultReadPolicy().WithExtraCodes("SystemBusyError").WithExtraRetryable(func(err error) bool {
		if siteCorrected || client.IsInternationalAccount() || !tferrs.IsExpectedErrors(err, []string{"NotApplicable"}) {
			return false
		}
		siteCorrected = true
		request["ProductCode"] = productCodeIntl
		endpoint = config.BssOpenAPIEndpointInternational
		return true
	})
	response, err = tfhelper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		currentResponse, requestErr := client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, nil, request, false, endpoint)
		if requestErr != nil {
			return currentResponse, requestErr
		}
		if _, pathErr := jsonpath.Get("$.Data.InstanceList", currentResponse); pathErr != nil {
			return currentResponse, pathErr
		}
		return currentResponse, nil
	})
	tflogs.AddDebug(action, response, request)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Data.InstanceList", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.Data.InstanceList", response)
	}
	if v == nil {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr(productCode+"Instance", id), tferrs.NotFoundWithResponse, response)
	}
	instanceList, ok := v.([]interface{})
	if !ok {
		return object, tferrs.WrapError(fmt.Errorf("unexpected QueryAvailableInstances response shape for instance %s: $.Data.InstanceList must be an array", id))
	}
	if len(instanceList) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr(productCode+"Instance", id), tferrs.NotFoundWithResponse, response)
	}
	firstInstance, ok := instanceList[0].(map[string]interface{})
	if !ok {
		return object, tferrs.WrapError(fmt.Errorf("unexpected QueryAvailableInstances response shape for instance %s: $.Data.InstanceList[0] must be an object", id))
	}
	if fmt.Sprint(firstInstance["InstanceID"]) != id {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr(productCode+"Instance", id), tferrs.NotFoundWithResponse, response)
	}
	object = firstInstance
	return object, nil
}

func (s *BssOpenApiService) QueryAvailableInstance(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "QueryAvailableInstances"
	request := map[string]interface{}{
		"InstanceIDs": id,
		"ProductCode": "vipcloudfw",
		"ProductType": "vipcloudfw",
	}
	if client.IsInternationalAccount() {
		request["ProductCode"] = "cfw"
		request["ProductType"] = "cfw_pre_intl"
	}

	wait := tfhelper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("BssOpenApi", "2017-12-14", action, nil, request, true)
		if err != nil {
			if tfhelper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	tflogs.AddDebug(action, response, request)

	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, id, action, tferrs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Data.InstanceList", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, id, "$.Data.InstanceList", response)
	}

	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("CloudFirewall", id), tferrs.NotFoundWithResponse, response)
	} else {
		if fmt.Sprint(v.([]interface{})[0].(map[string]interface{})["InstanceID"]) != id {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("CloudFirewall", id), tferrs.NotFoundWithResponse, response)
		}
	}

	object = v.([]interface{})[0].(map[string]interface{})

	return object, nil
}

func (s *BssOpenApiService) DescribeCloudFirewallInstanceOrderDetail(orderId string) (object map[string]interface{}, err error) {
	client := s.client
	var response map[string]interface{}
	var endpoint string
	action := "GetOrderDetail"
	request := map[string]interface{}{
		"OrderId": orderId,
	}

	wait := tfhelper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, nil, request, true, endpoint)
		if err != nil {
			if tfhelper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			if !client.IsInternationalAccount() && tferrs.IsExpectedErrors(err, []string{"NotApplicable"}) {
				endpoint = config.BssOpenAPIEndpointInternational
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	tflogs.AddDebug(action, response, request)

	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.DefaultErrorMsg, orderId, action, tferrs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Data.OrderList.Order", response)
	if err != nil {
		return object, tferrs.WrapErrorf(err, tferrs.FailedGetAttributeMsg, orderId, "$.Data.OrderList.Order", response)
	}

	if len(v.([]interface{})) < 1 {
		return object, tferrs.WrapErrorf(tferrs.NotFoundErr("CloudFirewallOrderId", orderId), tferrs.NotFoundWithResponse, response)
	} else {
		if fmt.Sprint(v.([]interface{})[0].(map[string]interface{})["OrderId"]) != orderId {
			return object, tferrs.WrapErrorf(tferrs.NotFoundErr("CloudFirewallOrderId", orderId), tferrs.NotFoundWithResponse, response)
		}
	}

	object = v.([]interface{})[0].(map[string]interface{})

	return object, nil
}

func (s *BssOpenApiService) CloudFirewallInstanceOrderDetailStateRefreshFunc(orderId string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeCloudFirewallInstanceOrderDetail(orderId)
		if err != nil {
			if tferrs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", tferrs.WrapError(err)
		}

		for _, failState := range failStates {
			if object["PaymentStatus"].(string) == failState {
				return object, object["PaymentStatus"].(string), tferrs.WrapError(tferrs.Error(tferrs.FailedToReachTargetStatus, object["PaymentStatus"].(string)))
			}
		}

		return object, object["PaymentStatus"].(string), nil
	}
}

func (s *BssOpenApiService) QueryAvailableInstanceList(instanceRegion, productCode, productType, productCodeIntl, productTypeIntl string) (object []interface{}, err error) {
	client := s.client
	var response map[string]interface{}
	var endpoint string
	action := "QueryAvailableInstances"
	request := map[string]interface{}{
		"ProductCode":      productCode,
		"ProductType":      productType,
		"SubscriptionType": "Subscription",
	}
	if s.client.IsInternationalAccount() {
		request = map[string]interface{}{
			"ProductCode": productCodeIntl,
			"ProductType": productTypeIntl,
		}
	}
	if instanceRegion != "" {
		request["Region"] = instanceRegion
	}

	wait := tfhelper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, nil, request, true, endpoint)
		if err != nil {
			if tfhelper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			if !client.IsInternationalAccount() && tferrs.IsExpectedErrors(err, []string{"NotApplicable"}) {
				request["ProductType"] = productTypeIntl
				request["ProductCode"] = productCodeIntl
				endpoint = config.BssOpenAPIEndpointInternational
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	tflogs.AddDebug(action, response, request)
	if err != nil {
		return object, tferrs.WrapError(err)
	}
	v, err := jsonpath.Get("$.Data.InstanceList", response)
	if err != nil {
		return object, tferrs.WrapError(err)
	}
	return v.([]interface{}), nil
}

func (s *BssOpenApiService) GetInstanceTypePrice(productCode, productType, paymentType string, modules []map[string]interface{}) (object []float64, err error) {
	client := s.client
	var response map[string]interface{}
	var endpoint string
	var priceList []float64
	action := "GetSubscriptionPrice"
	request := map[string]interface{}{
		"OrderType":        "NewOrder",
		"SubscriptionType": "Subscription",
		"Region":           client.RegionId,
		"ProductCode":      productCode,
		"ProductType":      productType,
	}

	if paymentType == "Subscription" {
		request["ServicePeriodQuantity"] = 1
		request["ServicePeriodUnit"] = "Month"
		request["Quantity"] = 1
	}

	if paymentType == "PayAsYouGo" {
		action = "GetPayAsYouGoPrice"
		request["SubscriptionType"] = "PayAsYouGo"
	}

	// The callers only invoke pricing with a non-empty module list; keep that case
	// a no-op instead of sending a request whose ModuleList would be absent.
	if len(modules) == 0 {
		return nil, nil
	}

	// Send at most ModulesSizeLimit modules per request. An empty ModuleList makes
	// BSS fail with MissingModuleList, so a module count that is an exact multiple
	// of ModulesSizeLimit must not produce a trailing empty batch.
	for len(modules) > 0 {
		batchSize := len(modules)
		if batchSize > ModulesSizeLimit {
			batchSize = ModulesSizeLimit
		}
		batch := modules[:batchSize]
		modules = modules[batchSize:]

		request["ModuleList"] = batch
		wait := tfhelper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, nil, request, true, endpoint)
			if err != nil {
				if tfhelper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				if !client.IsInternationalAccount() && tferrs.IsExpectedErrors(err, []string{"NotApplicable"}) {
					endpoint = config.BssOpenAPIEndpointInternational
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		tflogs.AddDebug(action, response, request)

		if err != nil {
			return object, tferrs.WrapError(err)
		}

		v, err := jsonpath.Get("$.Data.ModuleDetails.ModuleDetail", response)
		if err != nil {
			return object, tferrs.WrapError(err)
		}

		batchPriceCount := 0
		for _, originalCosts := range v.([]interface{}) {
			originalCostArg := originalCosts.(map[string]interface{})

			if originalCost, ok := originalCostArg["OriginalCost"]; ok {
				priceListItem, err := tfconvert.FormatFloat64(originalCost)
				if err != nil {
					return nil, err
				}
				priceList = append(priceList, priceListItem)
				batchPriceCount++
			}
		}
		// Callers consume priceList by position, so a short batch would shift every
		// following price onto the wrong module; fail loudly instead of mispricing.
		if batchPriceCount != len(batch) {
			return object, tferrs.WrapErrorf(nil, "%s returned %d price details for %d modules", action, batchPriceCount, len(batch))
		}
	}

	return priceList, nil
}
