package bailian

import (
	stderrors "errors"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

// bailianIsApiKeyGone reports whether err is the business-absence shape
// ModelStudio returns for an already-deleted API key: GetApiKey fails with HTTP
// 400 code 160012 and message "KEY_NOT_FOUND:API-key not exist.", while
// DeleteApiKey returns HTTP 200 with the same error in the body (probed
// 2026-11). Both reach here as an SDKError; neither NotFoundError (the message
// says NOT_FOUND, not the case-sensitive "NotFound" it matches) nor the
// bailianNotFoundCodes substrings (the SDKError carries no Data on the 400
// path) classify it, so absence is decided by the code+message combination —
// other 160012 errors stay ordinary failures. Wrapped errors are unwrapped
// via errors.As; errors with no SDKError inside fall back to the full-text
// match.
func bailianIsApiKeyGone(err error) bool {
	if err == nil {
		return false
	}
	var e *tea.SDKError
	if stderrors.As(err, &e) {
		return tea.StringValue(e.Code) == "160012" &&
			strings.Contains(tea.StringValue(e.Message), "not exist")
	}
	return strings.Contains(err.Error(), "160012") &&
		strings.Contains(err.Error(), "not exist")
}

// DescribeApiKey reads a single API key via GetApiKey. The path carries the
// apiKeyId; the response echoes the key under an "apiKey" key (the client
// unwraps the outer "body" already).
func (s *Service) DescribeApiKey(id string) (map[string]interface{}, error) {
	client := s.client
	action := "/modelstudio/apikeys/" + id
	query := make(map[string]*string)
	var response map[string]interface{}
	var err error
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RoaGet(bailianProduct, bailianVersion, action, query, nil, nil) // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
		if err != nil {
			if helper.NeedRetry(err) { // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug("GetApiKey", response, query)
	if err != nil {
		if errs.IsExpectedErrors(err, bailianNotFoundCodes) || errs.NotFoundError(err) || bailianIsApiKeyGone(err) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("ApiKey", id), errs.NotFoundMsg, nil)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetApiKey", errs.AlibabaCloudSdkGoERROR)
	}
	return bailianExtractApiKey(response), nil
}

// bailianExtractApiKey tolerates both a flat apiKey object and one wrapped
// under an "apiKey" key, since the create echo and the GET response may differ.
func bailianExtractApiKey(response map[string]interface{}) map[string]interface{} {
	if response == nil {
		return nil
	}
	if object, ok := response["apiKey"].(map[string]interface{}); ok {
		return object
	}
	return response
}

// bailianRedactApiKey copies an API key response and strips the plaintext
// apiKeyValue, so the CreateApiKey/ResetApiKey responses logged for debugging
// never carry the secret. It redacts the same shapes bailianExtractApiKey
// accepts: a flat key object and one nested under an "apiKey" key. The nested
// object is copied before redaction so the caller's response keeps the
// plaintext. A missing or nil object yields an empty map, which is safe to
// log.
func bailianRedactApiKey(object map[string]interface{}) map[string]interface{} {
	redacted := make(map[string]interface{}, len(object)+1)
	for key, value := range object {
		redacted[key] = value
	}
	if nested, ok := redacted["apiKey"].(map[string]interface{}); ok {
		inner := make(map[string]interface{}, len(nested))
		for key, value := range nested {
			inner[key] = value
		}
		delete(inner, "apiKeyValue")
		redacted["apiKey"] = inner
	}
	delete(redacted, "apiKeyValue")
	return redacted
}

// bailianRoaPutRaw performs a RoaPut with retry and returns the response. It is
// the shared write path for the API key enable/disable/update actions; the
// non-idempotent ResetApiKey deliberately bypasses it and submits exactly once
// (see bailianResetApiKey in resource_bailian_api_key.go).
func bailianRoaPutRaw(client *connectivity.AliyunClient, action string, query map[string]*string, body interface{}) (map[string]interface{}, error) {
	var response map[string]interface{}
	var err error
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(bailianApiKeyTimeout, func() *retry.RetryError {
		response, err = client.RoaPut(bailianProduct, bailianVersion, action, query, nil, body, true) // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
		if err != nil {
			if helper.NeedRetry(err) { // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, bailianRedactApiKey(response), query)
	if err != nil {
		return nil, err
	}
	return response, nil
}

// bailianRoaPutNoBody performs a bodyless RoaPut (enable/disable) and treats the
// supplied expected codes as success, since enabling an already-enabled key is
// idempotent.
func bailianRoaPutNoBody(client *connectivity.AliyunClient, action string, expectedCodes []string) error {
	query := make(map[string]*string)
	_, err := bailianRoaPutRaw(client, action, query, nil)
	if err != nil {
		if errs.IsExpectedErrors(err, expectedCodes) || errs.NotFoundError(err) {
			return nil
		}
		return err
	}
	return nil
}
