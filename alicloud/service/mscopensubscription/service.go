package mscopensubscription

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/PaesslerAG/jsonpath"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

// Service wraps the MscOpenSubscription API calls used by the resources
// and data sources of this package.
type Service struct {
	client *tfclient.AliyunClient
}

// NewService is the exported constructor: the client field stays unexported,
// so callers outside the package (including the flat layout's acceptance
// tests) build values with it.
func NewService(client *tfclient.AliyunClient) *Service {
	return &Service{client: client}
}

func (s *Service) GetContact(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "GetContact"
	request := map[string]interface{}{
		"ContactId": id,
		"Locale":    "en",
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcGet("MscOpenSubscription", "2021-07-13", action, request, nil)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	if errs.IsExpectedErrorCodes(fmt.Sprint(response["Code"]), []string{"ResourceNotFound"}) {
		return object, errs.WrapErrorf(errs.NotFoundErr("MscSub:Contact", id), errs.NotFoundMsg, errs.ProviderERROR)
	}
	v, err := jsonpath.Get("$.Contact", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Contact", response)
	}
	object = v.(map[string]interface{})
	return object, nil
}

func (s *Service) DescribeContact(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "GetContact"
	request := map[string]interface{}{
		"ContactId": id,
		"Locale":    "en",
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcGet("MscOpenSubscription", "2021-07-13", action, request, nil)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"ResourceNotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("MscSub:Contact", id), errs.NotFoundMsg, errs.ProviderERROR)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.Contact", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Contact", response)
	}
	object = v.(map[string]interface{})
	return object, nil
}

func (s *Service) DescribeSubscription(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "GetSubscriptionItem"
	request := map[string]interface{}{
		"ItemId": id,
		"Locale": "en",
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcGet("MscOpenSubscription", "2021-07-13", action, request, nil)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.SubscriptionItem", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.SubscriptionItem", response)
	}
	object = v.(map[string]interface{})
	return object, nil
}

func (s *Service) DescribeWebhook(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "GetWebhook"
	request := map[string]interface{}{
		"WebhookId": id,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcGet("MscOpenSubscription", "2021-07-13", action, request, nil)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"ResourceNotFound"}) {
			return nil, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.Webhook", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Webhook", response)
	}
	object = v.(map[string]interface{})
	return object, nil
}

// SendContactVerificationMessage sends (or resends) the verification message of
// a contact through one channel: type 1 targets the mobile number, type 2 the
// email address. It backs the framework action form of the type; unlike the
// deprecated data source read it runs only on explicit invoke, never during
// plan. Whether the service re-issues a message to an already-verified contact
// is not documented and has not been verified, so every send is treated as a
// message that may reach the contact again. The API has no idempotency token,
// so after a 5xx or transport failure the send state is unknown and a retry
// could deliver a second message; the policy is therefore the conservative
// NonIdempotentWritePolicy instead of DefaultWritePolicy: throttling
// rejections (answered before the request executes) keep retrying, while 5xx
// and transport errors fail immediately and the caller can invoke the action
// again explicitly. The SDK auto-retry is off so the single-layer policy owns
// every retry decision. The response body carries no dedicated success
// payload beyond RequestId — which the action reports through SendProgress —
// but it does carry business failure markers (Success=false, non-zero Result)
// that sendVerificationMessageBusinessError turns into an error, so a 2xx
// answer never reports a sent message on a rejected send.
func (s *Service) SendContactVerificationMessage(ctx context.Context, id string, sendType int) (map[string]interface{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	action := "SendVerificationMessage"
	request := map[string]interface{}{
		"ContactId": id,
		"Type":      sendType,
		"Locale":    "en",
	}
	response, err := helper.RetryWithPolicy(ctx, 5*time.Minute, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return s.client.RpcGetNoRetry("MscOpenSubscription", "2021-07-13", action, request, nil)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	if businessErr := sendVerificationMessageBusinessError(action, response); businessErr != nil {
		return nil, errs.WrapErrorf(businessErr, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// sendVerificationMessageBusinessError reports the business failure markers
// SendVerificationMessage answers with inside an HTTP 2xx body: contact-level
// rejections are not mapped to transport or error-code failures (a missing
// contact returns 200 with Success=true and Result=-2, a rejected send
// returns 200 with Success=false), so both the framework action and the
// deprecated data source must inspect the body before reporting a sent
// message.
func sendVerificationMessageBusinessError(action string, response map[string]interface{}) error {
	if success, ok := response["Success"]; ok && fmt.Sprint(success) == "false" {
		return fmt.Errorf("%s failed, response: %v", action, response)
	}
	result, ok := response["Result"]
	if !ok {
		return nil
	}
	nonZero := false
	switch value := result.(type) {
	case float64:
		nonZero = value != 0
	case int:
		nonZero = value != 0
	case int64:
		nonZero = value != 0
	case json.Number:
		number, parseErr := value.Float64()
		nonZero = parseErr == nil && number != 0
	case string:
		number, parseErr := strconv.ParseFloat(value, 64)
		nonZero = parseErr == nil && number != 0
	}
	if nonZero {
		return fmt.Errorf("%s failed, response: %v", action, response)
	}
	return nil
}
