package resourcemanager

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/stretchr/testify/assert"
)

// The public Create entry cannot shorten d.Timeout or stop an attempt in
// flight, so the budget-exhaustion, unreadable-response and transport-error
// classification of CreateResourceAccount errors is exercised directly on the
// unexported decision function.
func TestUnitResourceAccountCreateErrorClassification(t *testing.T) {
	const displayName = "unit-test-account"
	sdkError := func(code, message string, status int) error {
		return &tea.SDKError{
			Code:       tea.String(code),
			Data:       tea.String(code),
			Message:    tea.String(message),
			StatusCode: tea.Int(status),
		}
	}

	t.Run("BudgetExhaustedAfterThrottlingKeepsLastRejection", func(t *testing.T) {
		rejection := sdkError("Throttling", "code: 429, Request was denied due to request throttling. request id: req-throttle", 429)
		err := resourceAccountCreateError(rejection, displayName)
		assert.ErrorContains(t, err, "Throttling")
		assert.ErrorContains(t, err, "req-throttle")
		assert.ErrorContains(t, err, "no member account was created")
		assert.ErrorContains(t, err, "was rejected")
		assert.NotContains(t, err.Error(), "may have been created")
	})

	t.Run("BudgetExhaustedAfterExtraCodeRejectionKeepsLastRejection", func(t *testing.T) {
		rejection := sdkError("ConcurrentCallNotSupported", "code: 409, A concurrent call is not supported. request id: req-concurrent", 409)
		err := resourceAccountCreateError(rejection, displayName)
		assert.ErrorContains(t, err, "ConcurrentCallNotSupported")
		assert.ErrorContains(t, err, "req-concurrent")
		assert.ErrorContains(t, err, "no member account was created")
		assert.NotContains(t, err.Error(), "may have been created")
	})

	t.Run("BudgetExpiredWithAttemptInFlightIsAmbiguous", func(t *testing.T) {
		err := resourceAccountCreateError(context.DeadlineExceeded, displayName)
		assert.ErrorContains(t, err, "may have been created")
		assert.ErrorContains(t, err, "terraform import alicloud_resource_manager_account.<name> <account_id>")
	})

	t.Run("BudgetExpiredBeforeRequestSentIsDefinitive", func(t *testing.T) {
		notSent := fmt.Errorf("%w: %w", client.ErrRpcRequestNotSent, context.DeadlineExceeded)
		err := resourceAccountCreateError(notSent, displayName)
		assert.ErrorContains(t, err, "was not sent")
		assert.ErrorContains(t, err, "no member account was created")
		assert.NotContains(t, err.Error(), "may have been created")
	})

	t.Run("ServerErrorIsAmbiguous", func(t *testing.T) {
		serverErr := sdkError("InternalError", "code: 500, An internal exception occurred, please try again later. request id: req-500", 500)
		err := resourceAccountCreateError(serverErr, displayName)
		assert.ErrorContains(t, err, "InternalError")
		assert.ErrorContains(t, err, "req-500")
		assert.ErrorContains(t, err, "may have been created")
	})

	t.Run("UnreadableSuccessResponseIsAmbiguous", func(t *testing.T) {
		unreadable := &client.UnreadableResponseError{
			StatusCode: 200,
			Cause:      fmt.Errorf("%w: status 200: malformed body", client.ErrUnreadableResponse),
		}
		err := resourceAccountCreateError(unreadable, displayName)
		assert.ErrorContains(t, err, "rpc response body could not be decoded")
		assert.ErrorContains(t, err, "may have been created")
		assert.ErrorContains(t, err, "terraform import alicloud_resource_manager_account.<name> <account_id>")
	})

	t.Run("TransportErrorIsAmbiguous", func(t *testing.T) {
		// The http scheme keeps the message out of the retryPostRegex
		// classification, so this case only reaches the ambiguous branch when
		// the transport error type itself is recognised.
		transportErr := &url.Error{Op: "Post", URL: "http://127.0.0.1:1/", Err: errors.New("connect: connection refused")}
		err := resourceAccountCreateError(transportErr, displayName)
		assert.ErrorContains(t, err, "connection refused")
		assert.ErrorContains(t, err, "may have been created")
	})

	t.Run("ExistingDisplayNameIsNotAdopted", func(t *testing.T) {
		conflict := sdkError("InvalidParameter.Account.DisplayName.AlreadyUsed", "code: 409, The displayname of account has been used. request id: req-conflict", 409)
		err := resourceAccountCreateError(conflict, displayName)
		assert.ErrorContains(t, err, "does not adopt")
		assert.ErrorContains(t, err, "terraform import alicloud_resource_manager_account.<name> <account_id>")
		assert.NotContains(t, err.Error(), "may have been created")
	})

	t.Run("ExistenceConflictFailsFastWithImportGuidance", func(t *testing.T) {
		conflict := sdkError("EntityAlreadyExists.ResourceDirectory.Account", "code: 409, The email address that the system generates when you create a member account already exists. request id: req-email", 409)
		err := resourceAccountCreateError(conflict, displayName)
		assert.ErrorContains(t, err, "already exists")
		assert.ErrorContains(t, err, "does not adopt")
		assert.ErrorContains(t, err, "terraform import alicloud_resource_manager_account.<name> <account_id>")
		assert.NotContains(t, err.Error(), "no member account was created")
	})

	t.Run("WideErrorCodeIsNotMistakenForDisplayNameConflict", func(t *testing.T) {
		wide := sdkError("InvalidParameter", "code: 400, Some other invalid parameter. request id: req-wide", 400)
		err := resourceAccountCreateError(wide, displayName)
		assert.ErrorContains(t, err, "CreateResourceAccount")
		assert.NotContains(t, err.Error(), "does not adopt")
		assert.NotContains(t, err.Error(), "terraform import alicloud_resource_manager_account")
		assert.NotContains(t, err.Error(), "may have been created")
	})
}
