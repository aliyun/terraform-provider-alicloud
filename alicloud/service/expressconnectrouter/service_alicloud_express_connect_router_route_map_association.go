package expressconnectrouter

import (
	"context"
	stderrors "errors"
	"fmt"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const (
	routeMapAssociationReadTimeout   = 1 * time.Minute
	routeMapAssociationStatusDeleted = "DELETED"
)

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
	errs.ServiceUnavailable,
	"Rejected.Throttling",
	errs.Throttling,
	errs.ThrottlingUser,
}

func routeMapAssociationResponseError(response map[string]interface{}, allowedCodes ...string) error {
	if response == nil {
		return nil
	}
	raw, ok := response["Code"]
	if !ok || raw == nil {
		return nil
	}
	code, ok := raw.(string)
	if !ok {
		return errs.NewProviderError(fmt.Sprint(raw), fmt.Sprintf("RouteMapAssociation API returned a non-string Code; response: %v", response))
	}
	if code == "" || code == "200" || code == "Success" || errs.IsExpectedErrorCodes(code, allowedCodes) {
		return nil
	}
	return errs.NewProviderError(code, fmt.Sprintf("%v; response: %v", response["Message"], response))
}

func routeMapAssociationHasErrorCode(err error, codes ...string) bool {
	for err != nil {
		if complexErr, ok := err.(*errs.ComplexError); ok {
			err = complexErr.Cause
			continue
		}
		var sdkErr *tea.SDKError
		if stderrors.As(err, &sdkErr) {
			return errs.IsExpectedErrorCodes(tea.StringValue(sdkErr.Code), codes)
		}
		var codedErr interface{ ErrorCode() string }
		if stderrors.As(err, &codedErr) {
			return errs.IsExpectedErrorCodes(codedErr.ErrorCode(), codes)
		}
		return false
	}
	return false
}

func routeMapAssociationRpcPost(ctx context.Context, client *connectivity.AliyunClient, action string, request map[string]interface{}, timeout time.Duration, allowedCodes ...string) (map[string]interface{}, error) {
	response, err := helper.RetryRpcPost(ctx, action, func() (map[string]interface{}, error) {
		response, err := client.RpcPostWithContext(ctx, "ExpressConnectRouter", "2023-09-01", action, map[string]interface{}{}, request)
		if err != nil {
			return response, err
		}
		return response, routeMapAssociationResponseError(response, allowedCodes...)
	}, timeout, func(callErr error) bool {
		return routeMapAssociationHasErrorCode(callErr, routeMapAssociationTransientErrors...) || helper.NeedRetry(callErr)
	})
	logs.AddDebug(action, response, request)
	return response, err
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
		"MaxResults":    helper.PageSizeLarge,
		"ClientToken":   helper.BuildClientToken(action),
	}
	responses := make([]map[string]interface{}, 0)
	items, err := routeMapAssociationsCollectPages(routeMapAssociationsMaxPages, func(nextToken string) ([]map[string]interface{}, string, error) {
		pageRequest := make(map[string]interface{}, len(request)+1)
		for k, v := range request {
			pageRequest[k] = v
		}
		if nextToken != "" {
			pageRequest["NextToken"] = nextToken
		}
		response, err := routeMapAssociationRpcPost(ctx, client, action, pageRequest, routeMapAssociationReadTimeout, "ResourceNotFound.AssociationId")
		if response != nil {
			responses = append(responses, response)
		}
		// A valid NotFound can have no response body; validate a body only when present.
		if err != nil && response != nil && routeMapAssociationHasErrorCode(err, "ResourceNotFound.AssociationId") {
			pageItems, parseErr := routeMapAssociationsItems(response)
			if parseErr != nil {
				return nil, "", parseErr
			}
			for _, item := range pageItems {
				itemAssociationId, ok := item["AssociationId"].(string)
				if !ok || itemAssociationId == "" {
					return nil, "", fmt.Errorf("RouteMapAssociationList item has a non-string or empty AssociationId: %T %v", item["AssociationId"], item["AssociationId"])
				}
				itemEcrId, ok := item["EcrId"].(string)
				if !ok || itemEcrId == "" {
					return nil, "", fmt.Errorf("RouteMapAssociationList item has a non-string or empty EcrId: %T %v", item["EcrId"], item["EcrId"])
				}
			}
			if _, parseErr := routeMapAssociationsNextToken(response); parseErr != nil {
				return nil, "", parseErr
			}
		}
		if err != nil {
			return nil, "", err
		}
		pageItems, err := routeMapAssociationsItems(response)
		if err != nil {
			return nil, "", err
		}
		next, err := routeMapAssociationsNextToken(response)
		if err != nil {
			return nil, "", err
		}
		return pageItems, next, nil
	})
	if err != nil {
		if routeMapAssociationHasErrorCode(err, "ResourceNotFound.AssociationId") {
			return object, errs.WrapErrorf(errs.NotFoundErr("RouteMapAssociation", id), errs.NotFoundMsg, responses)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	var matched map[string]interface{}
	for _, item := range items {
		itemAssociationId, ok := item["AssociationId"].(string)
		if !ok || itemAssociationId == "" {
			return object, errs.WrapErrorf(fmt.Errorf("RouteMapAssociationList item has a non-string or empty AssociationId: %T %v", item["AssociationId"], item["AssociationId"]), errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
		itemEcrId, ok := item["EcrId"].(string)
		if !ok || itemEcrId == "" {
			return object, errs.WrapErrorf(fmt.Errorf("RouteMapAssociationList item has a non-string or empty EcrId: %T %v", item["EcrId"], item["EcrId"]), errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
		if itemAssociationId == associationId && itemEcrId == ecrId {
			matched = item
		}
	}
	for _, response := range responses {
		if code, _ := response["Code"].(string); code == "ResourceNotFound.AssociationId" {
			return object, errs.WrapErrorf(errs.NotFoundErr("RouteMapAssociation", id), errs.NotFoundMsg, response)
		}
	}
	if matched != nil {
		if status, _ := matched["Status"].(string); status == routeMapAssociationStatusDeleted {
			return object, errs.WrapErrorf(errs.NotFoundErr("RouteMapAssociation", id), errs.NotFoundMsg, matched)
		}
		return matched, nil
	}
	return object, errs.WrapErrorf(errs.NotFoundErr("RouteMapAssociation", id), errs.NotFoundMsg, responses)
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
			if errs.IsProviderNotFound(err) {
				return nil, "", nil
			}
			// A missing parent ECR also means the association is gone: the
			// delete wait terminates on it instead of failing on the parent's
			// NotFound code.
			if routeMapAssociationHasErrorCode(err, "ResourceNotFound.EcrId") {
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

// ReconcileRouteMapAssociationByRouteMap resolves the association id for a
// create whose outcome is unknown: the remote write may already be in effect
// after a transport failure, a ResourceAlreadyExist response, or a 2xx
// response whose AssociationId could not be read. Listing with the create
// request's EcrId and RouteMapId returns the association so the caller keeps a
// manageable id instead of orphaning it. Only a unique match is reported: an
// ambiguous result is returned as not found rather than guessing an identity,
// because binding the wrong association would manage someone else's resource.
func (s *Service) ReconcileRouteMapAssociationByRouteMap(ctx context.Context, ecrId, routeMapId string) (id string, found bool, err error) {
	request := map[string]interface{}{
		"EcrId":       ecrId,
		"RouteMapId":  routeMapId,
		"MaxResults":  helper.PageSizeLarge,
		"ClientToken": helper.BuildClientToken(routeMapAssociationsAction),
	}
	items, err := routeMapAssociationsCollectPages(routeMapAssociationsMaxPages, func(nextToken string) ([]map[string]interface{}, string, error) {
		pageRequest := make(map[string]interface{}, len(request)+1)
		for k, v := range request {
			pageRequest[k] = v
		}
		if nextToken != "" {
			pageRequest["NextToken"] = nextToken
		}
		return routeMapAssociationsFetchPage(ctx, s.client, pageRequest)
	})
	if err != nil {
		return "", false, err
	}
	for _, item := range items {
		if routeMapAssociationsString(item, "EcrId") != ecrId || routeMapAssociationsString(item, "RouteMapId") != routeMapId {
			continue
		}
		associationId := routeMapAssociationsString(item, "AssociationId")
		if associationId == "" {
			continue
		}
		if found {
			// A second match makes the identity ambiguous; report not found
			// instead of saving an arbitrary one.
			return "", false, nil
		}
		id = fmt.Sprintf("%s:%s", ecrId, associationId)
		found = true
	}
	return id, found, nil
}

// DeleteRouteMapAssociation issues the delete call for the
// association identified by the composite id "EcrId:AssociationId". A
// confirmed ResourceNotFound.AssociationId, or a ResourceNotFound.EcrId for a
// parent ECR that is already gone, means the association is already gone. The
// caller (resource Delete and the sweeper) decides whether to wait for the gone
// state.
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
	_, err = routeMapAssociationRpcPost(ctx, client, action, request, routeMapAssociationTimeout)
	if err != nil {
		// A missing parent ECR (ResourceNotFound.EcrId) takes the association
		// with it, so the delete is idempotent the same way a confirmed
		// ResourceNotFound.AssociationId is.
		if routeMapAssociationHasErrorCode(err, "ResourceNotFound.AssociationId", "ResourceNotFound.EcrId") {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}
