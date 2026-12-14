package expressconnectrouter

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"net/http"
	"net/url"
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

func routeMapAssociationErrorCode(err error) string {
	for err != nil {
		if complexErr, ok := err.(*errs.ComplexError); ok {
			err = complexErr.Cause
			continue
		}
		var sdkErr *tea.SDKError
		if stderrors.As(err, &sdkErr) {
			return tea.StringValue(sdkErr.Code)
		}
		var codedErr interface{ ErrorCode() string }
		if stderrors.As(err, &codedErr) {
			return codedErr.ErrorCode()
		}
		return ""
	}
	return ""
}

func routeMapAssociationHasErrorCode(err error, codes ...string) bool {
	return errs.IsExpectedErrorCodes(routeMapAssociationErrorCode(err), codes)
}

// routeMapAssociationErrorBody recovers the parsed response body that the
// current client contract moves into the error: a 2xx body carrying an error
// envelope is returned by the client as (nil, SDKError) with the whole body
// serialized (redacted) in SDKError.Data. The callers of
// routeMapAssociationRpcPost read that body to validate a NotFound envelope
// and to keep the response as classification evidence, so it is restored
// here while the error itself flows on unchanged. A body that cannot be
// recovered (transport failure, undecodable payload) yields nil and leaves
// the caller on the error-only path.
func routeMapAssociationErrorBody(err error) map[string]interface{} {
	var sdkErr *tea.SDKError
	if !stderrors.As(err, &sdkErr) {
		return nil
	}
	data := tea.StringValue(sdkErr.Data)
	if data == "" {
		return nil
	}
	body := make(map[string]interface{})
	if json.Unmarshal([]byte(data), &body) != nil || len(body) == 0 {
		return nil
	}
	return body
}

// routeMapAssociationCreateOutcomeUnknown reports whether a failed create may
// still have taken effect and so needs an identity reconciliation. An explicit
// rejection never does: the client contract answers a signed request that came
// back as a 3xx redirect or with a 4xx body that could not be decoded with
// ErrRpcRejectedResponse, and the addressed endpoint did not perform the
// action, so the error is reported without the reconciliation query.
// ResourceAlreadyExist.AssociationId proves a write is in effect; a transient
// code that exhausted its retries leaves the server mid-operation; a decoded
// 5xx status is a server fault whose effect is not settled. Any other decoded
// answer is a deterministic rejection: the resource was not written, so the
// caller reports the error without reconciling or entering the status wait.
// Without a server answer, the outcome stays unknown only when the request may
// already have been transmitted: a transport level failure, an undecodable
// response body, or an operation deadline that stopped observing earlier
// attempts. A failure from before the transport (context cancelled at entry,
// endpoint resolution, signing, credentials) transmitted nothing and is a
// definitive client-side failure.
func routeMapAssociationCreateOutcomeUnknown(err error) bool {
	if err == nil {
		return false
	}
	if routeMapAssociationErrorIs(err, connectivity.ErrRpcRejectedResponse) {
		return false
	}
	if routeMapAssociationHasErrorCode(err, "ResourceAlreadyExist.AssociationId") || routeMapAssociationHasErrorCode(err, routeMapAssociationTransientErrors...) {
		return true
	}
	for err != nil {
		if complexErr, ok := err.(*errs.ComplexError); ok {
			err = complexErr.Cause
			continue
		}
		var sdkErr *tea.SDKError
		if stderrors.As(err, &sdkErr) {
			// A decoded answer is classified by its status, not by whether the
			// body carried a business code: a 4xx refusal without a code is as
			// deterministic as one with it.
			return tea.IntValue(sdkErr.StatusCode) >= http.StatusInternalServerError
		}
		var urlErr *url.Error
		if stderrors.As(err, &urlErr) {
			// A transport level failure (dial, TLS, reset, timeout) never
			// proves the request was not applied.
			return true
		}
		if routeMapAssociationErrorIs(err, connectivity.ErrUnreadableResponse) {
			// The request reached the service but its body could not be
			// decoded, so the caller cannot tell whether it was applied.
			return true
		}
		// A context error that is not wrapped in a transport failure only
		// proves the operation stopped being observed: an earlier attempt may
		// already have been applied. Any other error without a server answer
		// (endpoint resolution, signing, credentials, a decoded 2xx business
		// refusal carried as ProviderError) never reached the wire, so the
		// create definitively failed.
		return stderrors.Is(err, context.DeadlineExceeded) || stderrors.Is(err, context.Canceled)
	}
	return true
}

// routeMapAssociationErrorIs reports whether err, or any level of its wrapped
// chain, matches target. The ComplexError levels built by the retry and action
// wrappers do not implement errors.Unwrap, so they are walked explicitly.
func routeMapAssociationErrorIs(err, target error) bool {
	for err != nil {
		if stderrors.Is(err, target) {
			return true
		}
		complexErr, ok := err.(*errs.ComplexError)
		if !ok {
			return false
		}
		err = complexErr.Cause
	}
	return false
}

func routeMapAssociationRpcPost(ctx context.Context, client *connectivity.AliyunClient, action string, request map[string]interface{}, timeout time.Duration, allowedCodes ...string) (map[string]interface{}, error) {
	response, err := helper.RetryRpcPost(ctx, action, func() (map[string]interface{}, error) {
		response, err := client.RpcPostWithContext(ctx, "ExpressConnectRouter", "2023-09-01", action, map[string]interface{}{}, request)
		if err != nil {
			if recovered := routeMapAssociationErrorBody(err); recovered != nil {
				return recovered, err
			}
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
