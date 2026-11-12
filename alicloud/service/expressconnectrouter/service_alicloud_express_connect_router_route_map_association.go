package expressconnectrouter

import (
	"context"
	"fmt"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const routeMapAssociationReadTimeout = 1 * time.Minute

// routeMapAssociationTransientErrors are the codes that report a concurrent
// operation on the same ECR/RouteMap rather than a settled failure. Reads,
// lists and deletes share them so a lock or a forced delete in flight is
// retried instead of being surfaced as a failure or misread as NotFound.
var routeMapAssociationTransientErrors = []string{
	"IncorrectStatus.Ecr",
	"IncorrectStatus.EcrAssociation",
	"IncorrectStatus.EcrRegion",
	"OperationDenied.ForceDeleting",
	"Conflict.Lock",
	"InternalErrorTemp",
}

// DescribeRouteMapAssociation returns the RouteMapAssociation
// identified by the composite id "EcrId:AssociationId". ListRouteMapAssociations
// is a collection API, so the target is selected by its exact AssociationId and
// EcrId instead of the first returned item.
func (s *Service) DescribeRouteMapAssociation(id string) (object map[string]interface{}, err error) {
	return s.DescribeRouteMapAssociationContext(context.Background(), id)
}

func (s *Service) DescribeRouteMapAssociationContext(ctx context.Context, id string) (object map[string]interface{}, err error) {
	client := s.client
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		return object, errs.WrapError(fmt.Errorf("invalid RouteMapAssociation Resource Id %q: %s", id, err))
	}
	ecrId := parts[0]
	associationId := parts[1]
	action := "ListRouteMapAssociations"
	request := map[string]interface{}{
		"EcrId":         ecrId,
		"AssociationId": associationId,
		"ClientToken":   helper.BuildClientToken(action),
	}
	response, err := helper.RetryRpcPost(ctx, action, func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "ExpressConnectRouter", "2023-09-01", action, map[string]interface{}{}, request)
	}, routeMapAssociationReadTimeout, func(callErr error) bool {
		return errs.IsExpectedErrors(callErr, routeMapAssociationTransientErrors) || helper.NeedRetry(callErr)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		// A transport-level ResourceNotFound is definitive. A successful RPC
		// carrying the Code only in its body is classified after the collection
		// container is validated, so a malformed body cannot be turned
		// into NotFound.
		if errs.IsExpectedErrors(err, []string{"ResourceNotFound.AssociationId"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("RouteMapAssociation", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	// The documented contract returns RouteMapAssociationList as an array.
	// Read the raw container instead of a "[*]" projection: jsonpath turns a
	// scalar into an empty list, which would classify contract drift as
	// NotFound. Only a confirmed array that is empty or lacks the requested
	// AssociationId means the association is gone.
	raw, err := jsonpath.Get("$.RouteMapAssociationList", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.RouteMapAssociationList", response)
	}
	list, ok := raw.([]interface{})
	if !ok {
		return object, errs.WrapErrorf(fmt.Errorf("unexpected RouteMapAssociationList response type %T", raw), errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	// A body-level ResourceNotFound code is only meaningful after the collection
	// container has been validated. Checking it before the container shape would
	// let a malformed or missing container be turned into a false NotFound.
	code, _ := jsonpath.Get("$.Code", response)
	if helper.InArray(fmt.Sprint(code), []string{"ResourceNotFound.AssociationId"}) {
		return object, errs.WrapErrorf(errs.NotFoundErr("RouteMapAssociation", id), errs.NotFoundMsg, response)
	}

	if len(list) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("RouteMapAssociation", id), errs.NotFoundMsg, response)
	}
	for _, item := range list {
		m, ok := item.(map[string]interface{})
		if !ok {
			return object, errs.WrapErrorf(fmt.Errorf("unexpected RouteMapAssociationList element type %T", item), errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
		itemAssociationId, ok := m["AssociationId"].(string)
		if !ok || itemAssociationId == "" {
			return object, errs.WrapErrorf(fmt.Errorf("RouteMapAssociationList item has a non-string or empty AssociationId: %T %v", m["AssociationId"], m["AssociationId"]), errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
		if itemAssociationId != associationId {
			continue
		}
		itemEcrId, ok := m["EcrId"].(string)
		if !ok || itemEcrId == "" {
			return object, errs.WrapErrorf(fmt.Errorf("RouteMapAssociationList item has a non-string or empty EcrId: %T %v", m["EcrId"], m["EcrId"]), errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
		if itemEcrId != ecrId {
			continue
		}
		return m, nil
	}
	return object, errs.WrapErrorf(errs.NotFoundErr("RouteMapAssociation", id), errs.NotFoundMsg, response)
}

// RouteMapAssociationStateRefreshFunc polls the
// RouteMapAssociation status. A NotFound from Describe is mapped to the empty
// status so the wait-for-gone delete path can terminate; any other error is
// surfaced unchanged. The caller's context bounds every poll so a cancelled
// operation stops instead of running until the timeout.
func (s *Service) RouteMapAssociationStateRefreshFunc(ctx context.Context, id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeRouteMapAssociationContext(ctx, id)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		v, err := jsonpath.Get(field, object)
		if err != nil {
			return nil, "", errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, field, object)
		}
		currentStatus := fmt.Sprint(v)
		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DeleteRouteMapAssociation issues the delete call for the
// association identified by the composite id "EcrId:AssociationId". A
// confirmed ResourceNotFound means the association is already gone. The caller
// (resource Delete and the sweeper) decides whether to wait for the gone state.
func (s *Service) DeleteRouteMapAssociation(id string) error {
	return s.DeleteRouteMapAssociationContext(context.Background(), id)
}

func (s *Service) DeleteRouteMapAssociationContext(ctx context.Context, id string) error {
	client := s.client
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		return errs.WrapError(fmt.Errorf("invalid RouteMapAssociation Resource Id %q: %s", id, err))
	}
	action := "DeleteRouteMapAssociation"
	request := map[string]interface{}{
		"EcrId":         parts[0],
		"AssociationId": parts[1],
		"ClientToken":   helper.BuildClientToken(action),
	}
	response, err := helper.RetryRpcPost(ctx, action, func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "ExpressConnectRouter", "2023-09-01", action, map[string]interface{}{}, request)
	}, routeMapAssociationTimeout, func(callErr error) bool {
		return errs.IsExpectedErrors(callErr, routeMapAssociationTransientErrors) || helper.NeedRetry(callErr)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"ResourceNotFound.AssociationId"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}
