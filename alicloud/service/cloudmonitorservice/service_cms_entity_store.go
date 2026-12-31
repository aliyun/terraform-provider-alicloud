// This file is hand-written from the Cms 2024-03-30 CloudSpec EntityStore definitions.
package cloudmonitorservice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

// errCmsWorkspaceAbsent marks the absence of the parent workspace in the
// provider NotFound error, naming the workspace instead of the entity store.
// Callers keep the same bounded unconfirmed tolerance for it as for an absent
// entity store, because the Create read-back may observe either code while the
// store is not yet visible.
var errCmsWorkspaceAbsent = errors.New("cms entity store workspace absent")

func cmsWorkspaceAbsentError(workspaceName string) error {
	return fmt.Errorf("%w: %w", errCmsWorkspaceAbsent, errs.NotFoundErr("Cms:Workspace", workspaceName))
}

// entityStoreRateLimitCode is the CMS account-level rate limit rejection. The
// CMS 417 FrequencyLimit code is neither 429 nor a "Throttling" substring, so a
// request that trips it would otherwise fail hard instead of waiting and
// retrying; the same code is registered by the contact operations of this
// product package.
const entityStoreRateLimitCode = "FrequencyLimit"

// cmsEntityStoreRateLimited reports whether err is the CMS account-level rate
// limit rejection. Only the structured error code counts: the shared
// WithExtraCodes helper also matches code prefixes and payload or message
// substrings, so a workspace name containing the literal "FrequencyLimit"
// would turn a transport failure or an unrelated rejection into a custom retry
// with an unbounded budget. On the non-idempotent Create that repeats a POST
// that may already have applied, and on Read/Delete it keeps retrying a real
// rejection until the operation deadline.
func cmsEntityStoreRateLimited(err error) bool {
	if err == nil {
		return false
	}
	var sdkErr *tea.SDKError
	if !errors.As(err, &sdkErr) {
		return false
	}
	for _, code := range cmsEntityStoreErrorCodes(sdkErr) {
		if code == entityStoreRateLimitCode {
			return true
		}
	}
	return false
}

// entityStoreReadBackTimeout bounds the wait for a just-created entity store to
// become readable. CreateEntityStore is synchronous, but a read issued right
// after it can briefly observe EntityStoreNotExist.
const entityStoreReadBackTimeout = 30 * time.Second

// roaEntityStore performs one EntityStore ROA request and validates the business
// envelope of the response. RoaWithContext returns an HTTP 2xx body as a success
// unless the shared envelope helper detects a failure, which it does not for an
// error envelope whose Message is missing, null or empty; the explicit check here
// keeps such a body from being read as an entity store object by Read or as a
// completed delete by Delete.
func (s *CmsServiceV2) roaEntityStore(ctx context.Context, method, action string, query map[string]*string, body interface{}) (map[string]interface{}, error) {
	response, err := s.client.RoaWithContext(ctx, method, entityStoreProduct, entityStoreAPIVersion, action, query, nil, body)
	if err != nil {
		return nil, err
	}
	if envelopeErr := cmsEntityStoreEnvelopeError(response); envelopeErr != nil {
		return nil, envelopeErr
	}
	return response, nil
}

// cmsEntityStoreEnvelopeError reports a business failure carried by an HTTP 2xx
// body. Only an explicit success marker, or a body without Code/Success fields,
// is a success: Code (or code) must hold a success marker and Success (or
// success), when present, must not be false. The returned error has the same
// shape as the shared ROA 2xx envelope error, so the callers classify it with
// the same expected-code rules.
func cmsEntityStoreEnvelopeError(response map[string]interface{}) error {
	if len(response) == 0 {
		return nil
	}
	codeValue, hasCode := cmsEntityStoreEnvelopeField(response, "Code")
	successValue, hasSuccess := cmsEntityStoreEnvelopeField(response, "Success")
	code, scalarCode := cmsEntityStoreEnvelopeCode(codeValue)
	if !hasCode || !scalarCode || code == "" {
		hasCode = false
	}
	failure := false
	if isSuccess, ok := cmsEntityStoreEnvelopeBool(successValue); hasSuccess && ok && !isSuccess {
		failure = true
	}
	if hasCode && !cmsEntityStoreEnvelopeCodeSuccess(code) {
		failure = true
	}
	if !failure {
		return nil
	}
	message := ""
	if value, ok := cmsEntityStoreEnvelopeField(response, "Message"); ok && value != nil {
		message = fmt.Sprint(value)
	}
	return tea.NewSDKError(map[string]interface{}{
		"statusCode": http.StatusOK,
		"code":       code,
		"message":    message,
		"data":       response,
	})
}

// cmsEntityStoreEnvelopeField reads a response field in the two spellings the
// gateway uses.
func cmsEntityStoreEnvelopeField(response map[string]interface{}, name string) (interface{}, bool) {
	if value, ok := response[name]; ok {
		return value, true
	}
	value, ok := response[strings.ToLower(name)]
	return value, ok
}

// cmsEntityStoreEnvelopeCode renders a scalar Code value.
func cmsEntityStoreEnvelopeCode(value interface{}) (string, bool) {
	switch typed := value.(type) {
	case string:
		return typed, true
	case json.Number:
		return typed.String(), true
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64), true
	case float32:
		return strconv.FormatFloat(float64(typed), 'f', -1, 32), true
	case int:
		return strconv.Itoa(typed), true
	case int64:
		return strconv.FormatInt(typed, 10), true
	}
	return "", false
}

// cmsEntityStoreEnvelopeCodeSuccess reports whether code is an explicit success
// marker. The markers mirror the shared envelope helper.
func cmsEntityStoreEnvelopeCodeSuccess(code string) bool {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "success", "ok", "200", "0":
		return true
	}
	return false
}

// cmsEntityStoreEnvelopeBool reads a Success value; only an explicit boolean (or
// its string spelling) is recognized.
func cmsEntityStoreEnvelopeBool(value interface{}) (bool, bool) {
	switch typed := value.(type) {
	case bool:
		return typed, true
	case string:
		switch strings.ToLower(strings.TrimSpace(typed)) {
		case "true":
			return true, true
		case "false":
			return false, true
		}
	}
	return false, false
}

// cmsEntityStoreAbsentCode reports whether err is a documented absence answer
// carrying one of codes. Only a structured code counts: the exact SDKError code
// or one of the gateway payload's code fields (error_code, errorCode, Code,
// code), together with a 404 status or a 2xx business envelope error produced
// by roaEntityStore. The shared expected-error helper also accepts code prefixes
// and payload substrings, which can turn an unrelated rejection (for example a
// 403 whose message echoes a workspace name containing the code) into a false
// absence.
func cmsEntityStoreAbsentCode(err error, codes ...string) (string, bool) {
	if err == nil {
		return "", false
	}
	var sdkErr *tea.SDKError
	if !errors.As(err, &sdkErr) {
		return "", false
	}
	status := cmsEntityStoreErrorStatus(sdkErr)
	if status != http.StatusNotFound && status != http.StatusOK {
		return "", false
	}
	candidates := cmsEntityStoreErrorCodes(sdkErr)
	for _, expected := range codes {
		for _, candidate := range candidates {
			if candidate == expected {
				return expected, true
			}
		}
	}
	return "", false
}

// cmsEntityStoreErrorStatus returns the HTTP status of an API error, honoring
// the status_code the Cms gateway reports inside the error payload when the
// envelope itself reports a success status.
func cmsEntityStoreErrorStatus(sdkErr *tea.SDKError) int {
	status := tea.IntValue(sdkErr.StatusCode)
	data := tea.StringValue(sdkErr.Data)
	if data == "" {
		return status
	}
	var payload map[string]interface{}
	if json.Unmarshal([]byte(data), &payload) != nil {
		return status
	}
	for _, key := range []string{"status_code", "statusCode", "httpCode"} {
		if parsed, ok := cmsEntityStoreEnvelopeStatusCode(payload[key]); ok && parsed >= http.StatusBadRequest {
			return parsed
		}
	}
	return status
}

// cmsEntityStoreEnvelopeStatusCode parses a numeric payload status field.
func cmsEntityStoreEnvelopeStatusCode(value interface{}) (int, bool) {
	switch typed := value.(type) {
	case float64:
		return int(typed), true
	case json.Number:
		parsed, err := typed.Int64()
		if err != nil {
			return 0, false
		}
		return int(parsed), true
	case int:
		return typed, true
	}
	return 0, false
}

// cmsEntityStoreErrorCodes lists the structured business codes an API error
// carries: the exact SDKError code and the code fields of the error payload.
// Messages are never searched for a code.
func cmsEntityStoreErrorCodes(sdkErr *tea.SDKError) []string {
	var codes []string
	if code := tea.StringValue(sdkErr.Code); code != "" {
		codes = append(codes, code)
	}
	data := tea.StringValue(sdkErr.Data)
	if data == "" {
		return codes
	}
	var payload map[string]interface{}
	if json.Unmarshal([]byte(data), &payload) != nil {
		return codes
	}
	for _, key := range []string{"error_code", "errorCode", "Code", "code"} {
		value, ok := payload[key]
		if !ok || value == nil {
			continue
		}
		switch typed := value.(type) {
		case string:
			if typed != "" && !helper.InArray(typed, codes) {
				codes = append(codes, typed)
			}
		}
	}
	return codes
}

// DescribeCmsEntityStore reads the entity store of a workspace. The entity
// store is a singleton of its workspace, so the workspace name is both the
// request path parameter and the resource identity. A missing entity store or a
// missing workspace is reported as NotFound; other errors, including a
// workspace that is not available, are returned as real errors so a transient
// state is never mistaken for a deleted resource.
func (s *CmsServiceV2) DescribeCmsEntityStore(ctx context.Context, workspaceName string) (map[string]interface{}, error) {
	action := entityStoreAction(workspaceName)
	query := map[string]*string{}

	response, err := helper.RetryWithPolicy(ctx, entityStoreTimeout,
		helper.DefaultReadPolicy().WithExtraRetryable(cmsEntityStoreRateLimited),
		func() (map[string]interface{}, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return s.roaEntityStore(ctx, http.MethodGet, action, query, nil)
		})
	logs.AddDebug(action, response, nil)
	if err != nil {
		if _, absent := cmsEntityStoreAbsentCode(err, "WorkspaceNotExist"); absent {
			return nil, errs.WrapErrorf(cmsWorkspaceAbsentError(workspaceName), errs.NotFoundMsg, response)
		}
		if _, absent := cmsEntityStoreAbsentCode(err, "EntityStoreNotExist"); absent {
			return nil, errs.WrapErrorf(errs.NotFoundErr("Cms:EntityStore", workspaceName), errs.NotFoundMsg, response)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, workspaceName, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}

// WaitForCmsEntityStore waits until the entity store of a workspace is
// readable. A read issued right after CreateEntityStore can briefly observe
// EntityStoreNotExist, so NotFound is retried within timeout instead of
// failing the create; any other error is returned immediately. A store that is
// still missing at the deadline is returned as NotFound so the caller can keep
// the identity with a warning instead of tainting the resource. The read-back
// deadline expiring while a GetEntityStore call is still in flight, or when
// the retry loop stops on the operation deadline, is reported as NotFound as
// well: the create already succeeded, so an unfinished read-back leaves
// visibility unconfirmed rather than proving an error. Parent context
// cancellation is still returned as an error.
func (s *CmsServiceV2) WaitForCmsEntityStore(ctx context.Context, workspaceName string, timeout time.Duration) (map[string]interface{}, error) {
	action := entityStoreAction(workspaceName)
	query := map[string]*string{}
	policy := helper.DefaultReadPolicy().
		WithExtraRetryable(cmsEntityStoreRateLimited).
		WithExtraRetryable(func(err error) bool {
			_, absent := cmsEntityStoreAbsentCode(err, "EntityStoreNotExist", "WorkspaceNotExist")
			return absent
		})

	response, err := helper.RetryWithPolicy(ctx, timeout,
		policy,
		func() (map[string]interface{}, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return s.roaEntityStore(ctx, http.MethodGet, action, query, nil)
		})
	logs.AddDebug(action, response, nil)
	if err != nil {
		if _, absent := cmsEntityStoreAbsentCode(err, "WorkspaceNotExist"); absent {
			return nil, errs.WrapErrorf(cmsWorkspaceAbsentError(workspaceName), errs.NotFoundMsg, response)
		}
		if _, absent := cmsEntityStoreAbsentCode(err, "EntityStoreNotExist"); absent ||
			errors.Is(err, context.DeadlineExceeded) ||
			errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("Cms:EntityStore", workspaceName), errs.NotFoundMsg, response)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, workspaceName, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}

// DeleteCmsEntityStore deletes the entity store of a workspace. The call is
// idempotent: an already absent entity store, or a workspace that no longer
// exists, is treated as deleted.
func (s *CmsServiceV2) DeleteCmsEntityStore(ctx context.Context, workspaceName string, timeout time.Duration) error {
	action := entityStoreAction(workspaceName)

	response, err := helper.RetryWithPolicy(ctx, timeout,
		helper.DefaultWritePolicy().WithExtraRetryable(cmsEntityStoreRateLimited),
		func() (map[string]interface{}, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return s.roaEntityStore(ctx, http.MethodDelete, action, nil, nil)
		})
	logs.AddDebug(action, response, nil)
	if err != nil {
		if _, absent := cmsEntityStoreAbsentCode(err, "EntityStoreNotExist", "WorkspaceNotExist"); absent {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, workspaceName, action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}
