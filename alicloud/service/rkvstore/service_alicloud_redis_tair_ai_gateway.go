package rkvstore

import (
	"context"
	"fmt"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

// Tair AI gateway instance service calls. The R-kvstore private API family for the Tair AI
// gateway has no SDK types in the vendored alibaba-cloud-sdk-go, so every call goes through
// client.RpcPostWithContext on the R-kvstore 2015-01-01 RPC gateway with plain parameter maps,
// and retried by the shared helper.RetryRpcPost write path.

const (
	// tairAIGatewayReadTimeout bounds one retrying DescribeTairAIGatewayInstanceAttribute when
	// the caller carries no shorter deadline; it matches the read budget of the other
	// RedisServiceV2 describe methods.
	tairAIGatewayReadTimeout = 1 * time.Minute
	// tairAIGatewayWriteTimeout bounds one retrying write call (Create/Delete) when the caller
	// did not resolve a timeout from the resource's timeouts block.
	tairAIGatewayWriteTimeout = 10 * time.Minute
)

// DescribeTairAIGatewayInstance describes one Tair AI gateway instance by id through
// DescribeTairAIGatewayInstanceAttribute. A typed not-found code or an empty DBInstanceAttribute
// list is turned into a provider NotFound error so the Framework Read path can remove the
// resource from state; a malformed body is reported as an error instead.
func (s *RedisServiceV2) DescribeTairAIGatewayInstance(ctx context.Context, id string) (object map[string]interface{}, err error) {
	client := s.client
	action := "DescribeTairAIGatewayInstanceAttribute"
	request := map[string]interface{}{
		"InstanceId": id,
		"RegionId":   client.RegionId,
	}

	response, err := helper.RetryRpcPost(ctx, action, func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "R-kvstore", "2015-01-01", action, nil, request)
	}, tairAIGatewayReadTimeout, helper.NeedRetry)
	// The describe response carries the sensitive ApiKey: it is stripped from the debug log copy
	// and from every error message, never from the response returned to the caller.
	logs.AddDebug(action, tairAIGatewaySanitizedResponse(response), request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidInstanceId.NotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("RedisTairAIGatewayInstance", id), errs.NotFoundMsg, tairAIGatewaySanitizedResponse(response))
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Instances.DBInstanceAttribute[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Instances.DBInstanceAttribute[*]", tairAIGatewaySanitizedResponse(response))
	}
	items, ok := v.([]interface{})
	if !ok {
		return object, errs.WrapErrorf(fmt.Errorf("%v is not an array", v), errs.FailedGetAttributeMsg, id, "$.Instances.DBInstanceAttribute[*]", tairAIGatewaySanitizedResponse(response))
	}
	if len(items) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("RedisTairAIGatewayInstance", id), errs.NotFoundMsg, tairAIGatewaySanitizedResponse(response))
	}
	object, ok = items[0].(map[string]interface{})
	if !ok {
		return object, errs.WrapErrorf(fmt.Errorf("the first DBInstanceAttribute is %T, want an object", items[0]), errs.FailedGetAttributeMsg, id, "$.Instances.DBInstanceAttribute[0]", tairAIGatewaySanitizedResponse(response))
	}
	return object, nil
}

// CreateTairAIGatewayInstance calls CreateTairAIGatewayInstance with the caller-built request map.
// The request, including its single ClientToken, is built by the caller before this call so every
// retry of the same logical create reuses the same token.
func (s *RedisServiceV2) CreateTairAIGatewayInstance(ctx context.Context, request map[string]interface{}) (response map[string]interface{}, err error) {
	return s.writeTairAIGateway(ctx, "CreateTairAIGatewayInstance", request)
}

// DeleteTairAIGatewayInstance calls DeleteTairAIGatewayInstance with the caller-built request map.
// A successful call only means the service accepted the delete; call
// TairAIGatewayInstanceWaitForDeleted when the instance must be observably gone before dependents
// are released.
func (s *RedisServiceV2) DeleteTairAIGatewayInstance(ctx context.Context, request map[string]interface{}) (response map[string]interface{}, err error) {
	return s.writeTairAIGateway(ctx, "DeleteTairAIGatewayInstance", request)
}

// tairAIGatewayNeedRetry adds the write-path codes the R-kvstore gateway service rejects a
// concurrent order with to the shared helper.NeedRetry classification: the create/delete calls
// are serialized per account and can answer CanNotAcquireLock or Task.Conflict while a sibling
// operation is still settling, which the same package already retries for the kvstore and redis
// instance resources.
func tairAIGatewayNeedRetry(err error) bool {
	return errs.IsExpectedErrors(err, []string{"CanNotAcquireLock", "Task.Conflict"}) || helper.NeedRetry(err)
}

func (s *RedisServiceV2) writeTairAIGateway(ctx context.Context, action string, request map[string]interface{}) (response map[string]interface{}, err error) {
	client := s.client
	response, err = helper.RetryRpcPost(ctx, action, func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "R-kvstore", "2015-01-01", action, nil, request)
	}, tairAIGatewayWriteTimeout, tairAIGatewayNeedRetry)
	// The write responses can carry the sensitive ApiKey: the debug log copy is sanitized, never
	// the response returned to the caller.
	logs.AddDebug(action, tairAIGatewaySanitizedResponse(response), request)
	return response, err
}

// DescribeTairAIGatewayInstances lists the Tair AI gateway instances through
// DescribeTairAIGatewayInstances. The API contract declares no pagination, so the full result of
// one call is returned and any further filtering is applied by the caller.
func (s *RedisServiceV2) DescribeTairAIGatewayInstances(ctx context.Context, request map[string]interface{}) (items []map[string]interface{}, err error) {
	client := s.client
	action := "DescribeTairAIGatewayInstances"
	if request == nil {
		request = make(map[string]interface{})
	}
	request["RegionId"] = client.RegionId

	response, err := helper.RetryRpcPost(ctx, action, func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "R-kvstore", "2015-01-01", action, nil, request)
	}, tairAIGatewayReadTimeout, helper.NeedRetry)
	// The list response can carry the sensitive ApiKey: the debug log copy is sanitized, never
	// the response returned to the caller.
	logs.AddDebug(action, tairAIGatewaySanitizedResponse(response), request)
	if err != nil {
		return items, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_redis_tair_ai_gateway_instances", action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Instances.TairSemanticCacheInstances[*]", response)
	if err != nil {
		return items, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, "alicloud_redis_tair_ai_gateway_instances", "$.Instances.TairSemanticCacheInstances[*]", tairAIGatewaySanitizedResponse(response))
	}
	list, ok := v.([]interface{})
	if !ok {
		return items, errs.WrapErrorf(fmt.Errorf("%v is not an array", v), errs.FailedGetAttributeMsg, "alicloud_redis_tair_ai_gateway_instances", "$.Instances.TairSemanticCacheInstances[*]", tairAIGatewaySanitizedResponse(response))
	}
	items = make([]map[string]interface{}, 0, len(list))
	for i, raw := range list {
		item, ok := raw.(map[string]interface{})
		if !ok {
			return nil, errs.WrapErrorf(fmt.Errorf("TairSemanticCacheInstances[%d] is %T, want an object", i, raw), errs.FailedGetAttributeMsg, "alicloud_redis_tair_ai_gateway_instances", fmt.Sprintf("$.Instances.TairSemanticCacheInstances[%d]", i), tairAIGatewaySanitizedResponse(response))
		}
		items = append(items, item)
	}
	return items, nil
}

// tairAIGatewaySanitizedResponse returns a deep copy of a Tair AI gateway API response with
// every ApiKey entry removed, so a debug log never carries the private key regardless of the
// response shape: the describe, list and write responses all flow through it. The caller's
// response object is left untouched.
func tairAIGatewaySanitizedResponse(response map[string]interface{}) map[string]interface{} {
	if response == nil {
		return nil
	}
	sanitized := make(map[string]interface{}, len(response))
	for k, v := range response {
		if k == "ApiKey" {
			continue
		}
		sanitized[k] = tairAIGatewayRedactValue(v)
	}
	return sanitized
}

// tairAIGatewayRedactValue copies a nested response value, dropping every ApiKey key on the way
// down through maps and lists.
func tairAIGatewayRedactValue(value interface{}) interface{} {
	switch typed := value.(type) {
	case map[string]interface{}:
		redacted := make(map[string]interface{}, len(typed))
		for k, v := range typed {
			if k == "ApiKey" {
				continue
			}
			redacted[k] = tairAIGatewayRedactValue(v)
		}
		return redacted
	case []interface{}:
		redacted := make([]interface{}, len(typed))
		for i, v := range typed {
			redacted[i] = tairAIGatewayRedactValue(v)
		}
		return redacted
	default:
		return value
	}
}

// TairAIGatewayInstanceStateRefreshFunc polls the InstanceStatus of a Tair AI gateway instance for
// retry.StateChangeConf. A not-found instance reports state "" so the caller's create wait keeps
// polling while the instance is still being registered; the delete wait resolves "" through the
// caller's target list.
func (s *RedisServiceV2) TairAIGatewayInstanceStateRefreshFunc(ctx context.Context, id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeTairAIGatewayInstance(ctx, id)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		status := fmt.Sprint(object["InstanceStatus"])
		for _, failState := range failStates {
			if status == failState {
				return object, status, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, status))
			}
		}
		return object, status, nil
	}
}

// TairAIGatewayInstanceWaitForState polls the instance until InstanceStatus reaches one of target.
// ctx bounds the wait as well as the timeout.
func (s *RedisServiceV2) TairAIGatewayInstanceWaitForState(ctx context.Context, id string, target []string, failStates []string, timeout time.Duration) (map[string]interface{}, error) {
	stateConf := helper.BuildStateConf([]string{}, target, timeout, 5*time.Second, s.TairAIGatewayInstanceStateRefreshFunc(ctx, id, failStates))
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	if object, ok := raw.(map[string]interface{}); ok {
		return object, nil
	}
	return nil, nil
}

// TairAIGatewayInstanceWaitForDeleted polls DescribeTairAIGatewayInstanceAttribute until
// it reports NotFound. Delete is asynchronous, so returning right after DeleteTairAIGatewayInstance
// could let Terraform release dependents while the instance still exists.
func (s *RedisServiceV2) TairAIGatewayInstanceWaitForDeleted(ctx context.Context, id string, timeout time.Duration) error {
	stateConf := &retry.StateChangeConf{
		Pending: []string{"Deleting"},
		Target:  []string{"Deleted"},
		Refresh: func() (interface{}, string, error) {
			object, err := s.DescribeTairAIGatewayInstance(ctx, id)
			if err != nil {
				if errs.IsProviderNotFound(err) {
					return object, "Deleted", nil
				}
				return nil, "", errs.WrapError(err)
			}
			return object, "Deleting", nil
		},
		Timeout:    timeout,
		Delay:      2 * time.Second,
		MinTimeout: 2 * time.Second,
	}
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}
