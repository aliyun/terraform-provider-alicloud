package bailian

import (
	"fmt"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
)

// TestUnitBailianWorkspaceGone* guard the F-06 fix: DeleteWorkspace reports an
// already-deleted workspace as HTTP 400 Workspace.Illegal.Parameter /
// "Workspace is null", which neither bailianNotFoundCodes nor NotFoundError
// classifies. The classification is the code+message combination — the code
// alone also covers genuine parameter misuse, and a message alone could come
// from a different code — so any other shape stays an ordinary failure.

// bailianGoneSDKError builds the error shape the tea client surfaces for a
// 400 ModelStudio response. Data is set (the repo's IsExpectedErrors
// dereferences it) and StatusCode mirrors the real transport status.
func bailianGoneSDKError(code, message string) error {
	return &tea.SDKError{
		StatusCode: tea.Int(400),
		Code:       tea.String(code),
		Message:    tea.String(message),
		Data:       tea.String(""),
	}
}

func TestUnitBailianWorkspaceGoneCombinationClassified(t *testing.T) {
	err := bailianGoneSDKError("Workspace.Illegal.Parameter", "Workspace is null")
	if !bailianIsWorkspaceGone(err) {
		t.Fatal("expected the Workspace.Illegal.Parameter + \"Workspace is null\" combination to classify as gone")
	}
	// The pre-fix classification missed exactly this shape; if either leg
	// starts matching it, the guard this fix adds would be vacuous.
	if errs.IsExpectedErrors(err, bailianNotFoundCodes) {
		t.Fatal("bailianNotFoundCodes unexpectedly matched the delete-absence shape; the guard would be vacuous")
	}
	if errs.NotFoundError(err) {
		t.Fatal("NotFoundError unexpectedly matched the delete-absence shape; the guard would be vacuous")
	}
}

func TestUnitBailianWorkspaceGoneSameCodeDifferentMessageStaysFailure(t *testing.T) {
	if bailianIsWorkspaceGone(bailianGoneSDKError("Workspace.Illegal.Parameter", "workspaceName must match the naming rules")) {
		t.Fatal("a genuine Workspace.Illegal.Parameter parameter error must stay an ordinary failure")
	}
}

func TestUnitBailianWorkspaceGoneOtherCodeSameMessageStaysFailure(t *testing.T) {
	if bailianIsWorkspaceGone(bailianGoneSDKError("InvalidParameter", "Workspace is null")) {
		t.Fatal("a different code must stay an ordinary failure even with a similar message")
	}
}

func TestUnitBailianWorkspaceGoneNilAndUnrelated(t *testing.T) {
	if bailianIsWorkspaceGone(nil) {
		t.Fatal("nil must not classify as gone")
	}
	if bailianIsWorkspaceGone(bailianGoneSDKError("InternalError", "boom")) {
		t.Fatal("an unrelated SDKError must not classify as gone")
	}
}

func TestUnitBailianWorkspaceGoneWrappedAndTextFallback(t *testing.T) {
	// The resource Delete classifies the error retry.Retry returns; the
	// SDKError may sit inside a wrapper, so errors.As must find it.
	if !bailianIsWorkspaceGone(fmt.Errorf("DeleteWorkspace: %w", bailianGoneSDKError("Workspace.Illegal.Parameter", "Workspace is null"))) {
		t.Fatal("expected the wrapped delete-absence error to classify as gone")
	}
	if bailianIsWorkspaceGone(fmt.Errorf("DeleteWorkspace: %w", bailianGoneSDKError("Workspace.Illegal.Parameter", "other message"))) {
		t.Fatal("a wrapped same-code error with a different message must stay an ordinary failure")
	}
	// No SDKError inside: the full-text fallback decides.
	if !bailianIsWorkspaceGone(fmt.Errorf("DeleteWorkspace failed: code Workspace.Illegal.Parameter, message Workspace is null")) {
		t.Fatal("expected the text-only absence shape to classify as gone")
	}
	if bailianIsWorkspaceGone(fmt.Errorf("DeleteWorkspace failed: code Workspace.Illegal.Parameter, message workspaceName is invalid")) {
		t.Fatal("a text-only same-code error with a different message must stay an ordinary failure")
	}
}

// TestUnitBailianApiKeyGone* guard the api_key half of F-06: ModelStudio
// reports a deleted API key as code 160012 / "KEY_NOT_FOUND:API-key not
// exist." — GetApiKey carries it as an HTTP 400 and DeleteApiKey returns HTTP
// 200 with the error in the body. NotFoundError matches the case-sensitive
// "NotFound", and the 400-path SDKError carries no Data for the
// bailianNotFoundCodes substrings, so the combination classifier decides.

func TestUnitBailianApiKeyGoneCombinationClassified(t *testing.T) {
	err := bailianGoneSDKError("160012", "KEY_NOT_FOUND:API-key not exist.")
	if !bailianIsApiKeyGone(err) {
		t.Fatal("expected the 160012 + \"not exist\" combination to classify as gone")
	}
	if errs.NotFoundError(err) {
		t.Fatal("NotFoundError unexpectedly matched the api-key absence shape; the guard would be vacuous")
	}
}

func TestUnitBailianApiKeyGoneSameCodeDifferentMessageStaysFailure(t *testing.T) {
	if bailianIsApiKeyGone(bailianGoneSDKError("160012", "api key quota exceeded")) {
		t.Fatal("a genuine 160012 error must stay an ordinary failure")
	}
}

func TestUnitBailianApiKeyGoneOtherCodeSameMessageStaysFailure(t *testing.T) {
	if bailianIsApiKeyGone(bailianGoneSDKError("160013", "KEY_NOT_FOUND:API-key not exist.")) {
		t.Fatal("a different code must stay an ordinary failure even with the absence message")
	}
}

func TestUnitBailianApiKeyGoneNilWrappedAndTextFallback(t *testing.T) {
	if bailianIsApiKeyGone(nil) {
		t.Fatal("nil must not classify as gone")
	}
	if !bailianIsApiKeyGone(fmt.Errorf("GetApiKey: %w", bailianGoneSDKError("160012", "KEY_NOT_FOUND:API-key not exist."))) {
		t.Fatal("expected the wrapped api-key absence error to classify as gone")
	}
	if bailianIsApiKeyGone(fmt.Errorf("GetApiKey: %w", bailianGoneSDKError("160012", "api key quota exceeded"))) {
		t.Fatal("a wrapped 160012 error with a different message must stay an ordinary failure")
	}
	if !bailianIsApiKeyGone(fmt.Errorf("GetApiKey failed: code 160012, message KEY_NOT_FOUND:API-key not exist.")) {
		t.Fatal("expected the text-only absence shape to classify as gone")
	}
	if bailianIsApiKeyGone(fmt.Errorf("GetApiKey failed: code 160012, message quota exceeded")) {
		t.Fatal("a text-only 160012 error with a different message must stay an ordinary failure")
	}
}
