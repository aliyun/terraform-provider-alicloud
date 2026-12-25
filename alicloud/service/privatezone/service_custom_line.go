package privatezone

import (
	"context"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

// customLineReadTimeout bounds a single DescribeCustomLineInfo call when the caller's context
// carries no shorter deadline.
const customLineReadTimeout = 1 * time.Minute

// customLineNotExistsCodes are the error codes DescribeCustomLineInfo and DeleteCustomLine use
// for a missing custom line. The published CloudSpec online model spells the code without the
// trailing "s" ("CustomLine.NotExsit" for reads and "CustomLine.notExsit" for deletes), so the
// matcher normalizes case and accepts the regular spelling too.
var customLineNotExistsCodes = []string{"customline.notexsit", "customline.notexists"}

// customLineSpeedLimitCode is the pvtz surface-level rate-limit code; the published contract
// declares it transient_retryable and the gateway rejects the request before execution, so it
// is retried on read and write calls within the operation timeout.
const customLineSpeedLimitCode = "Sys.SpeedLimit.OutOfLimit"

// IsCustomLineNotFound reports whether err proves the custom line no longer exists. The
// RetryWithPolicy path returns the tea SDK error or a provider wrap, so typed 404s, tea codes
// and shared expected-error matches are all inspected.
func IsCustomLineNotFound(err error) bool {
	for err != nil {
		if errs.IsTypedNotFound(err) {
			return true
		}
		switch e := err.(type) {
		case *errs.ComplexError:
			err = e.Cause
			continue
		case *tea.SDKError:
			return customLineTeaCodeMatches(e)
		}
		// Other error types are safe with the shared matcher; tea errors are handled above
		// because errs.IsExpectedErrors also accepts a short code that is a prefix of the
		// expected not-exists code (for example "CustomLine"), which would erase live state.
		if errs.IsExpectedErrors(err, []string{"CustomLine.NotExsit", "CustomLine.NotExists"}) {
			return true
		}
		if wrapped, ok := err.(interface{ Unwrap() error }); ok {
			err = wrapped.Unwrap()
			continue
		}
		return false
	}
	return false
}

func customLineTeaCodeMatches(e *tea.SDKError) bool {
	if e == nil {
		return false
	}
	code := strings.ToLower(tea.StringValue(e.Code))
	data := strings.ToLower(tea.StringValue(e.Data))
	for _, expected := range customLineNotExistsCodes {
		if code == expected {
			return true
		}
		// Data carries the full JSON response; a short code such as "CustomLine" cannot contain
		// the expected dotted not-exists code, so the containment check does not widen the match.
		if data != "" && strings.Contains(data, expected) {
			return true
		}
	}
	return false
}

// DescribeCustomLineContext describes a single custom line by LineId. A typed 404 or the
// not-exists error code is returned as the provider not-found error so Framework Read can remove
// the resource from state; a malformed response is never turned into NotFound.
func (s *Service) DescribeCustomLineContext(ctx context.Context, id string) (map[string]interface{}, error) {
	action := "DescribeCustomLineInfo"
	request := map[string]interface{}{
		"LineId": id,
		"Lang":   "en",
	}
	timeout := s.client.GetRetryTimeout(customLineReadTimeout)
	if deadline, ok := ctx.Deadline(); ok {
		timeout = s.client.GetRetryTimeout(time.Until(deadline))
	}
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy().WithExtraCodes(customLineSpeedLimitCode), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return s.client.RpcPostWithContext(ctx, "pvtz", "2018-01-01", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if IsCustomLineNotFound(err) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("PrivateZone:CustomLine", id), errs.NotFoundMsg, response)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	if response == nil {
		return nil, errs.WrapErrorf(errs.Error("empty DescribeCustomLineInfo response"), errs.FailedGetAttributeMsg, id, "$", response)
	}
	return response, nil
}

// CreateCustomLine calls AddCustomLine. AddCustomLine has no ClientToken, so a repeated call is
// not idempotent: NonIdempotentWritePolicy retries only pre-execution throttling rejections.
func (s *Service) CreateCustomLine(ctx context.Context, request map[string]interface{}) (map[string]interface{}, error) {
	return s.customLineWriteCall(ctx, "AddCustomLine", request, helper.NonIdempotentWritePolicy().WithExtraCodes(customLineSpeedLimitCode))
}

// UpdateCustomLine calls UpdateCustomLine. The full ipv4s list and name are replaced, so a
// replay is idempotent and DefaultWritePolicy applies.
func (s *Service) UpdateCustomLine(ctx context.Context, request map[string]interface{}) (map[string]interface{}, error) {
	return s.customLineWriteCall(ctx, "UpdateCustomLine", request, helper.DefaultWritePolicy().WithExtraCodes(customLineSpeedLimitCode))
}

// DeleteCustomLine calls DeleteCustomLine. A missing line is handled by the caller as success.
func (s *Service) DeleteCustomLine(ctx context.Context, request map[string]interface{}) (map[string]interface{}, error) {
	return s.customLineWriteCall(ctx, "DeleteCustomLine", request, helper.DefaultWritePolicy().WithExtraCodes(customLineSpeedLimitCode))
}

func (s *Service) customLineWriteCall(ctx context.Context, action string, request map[string]interface{}, policy helper.RetryPolicy) (map[string]interface{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	timeout := time.Duration(0)
	if deadline, ok := ctx.Deadline(); ok {
		timeout = s.client.GetRetryTimeout(time.Until(deadline))
	}
	response, err := helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return s.client.RpcPostWithContext(ctx, "pvtz", "2018-01-01", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	return response, err
}

// customLineWaitForDeleted polls DescribeCustomLineInfo until the line reports NotFound. Delete
// is asynchronous, so returning right after DeleteCustomLine lets Terraform release dependents
// while the line still exists. Any non-NotFound read error aborts the wait.
func (s *Service) customLineWaitForDeleted(ctx context.Context, id string) error {
	timeout := customLineReadTimeout
	if deadline, ok := ctx.Deadline(); ok {
		timeout = time.Until(deadline)
	}
	stateConf := helper.BuildStateConf([]string{"Deleting"}, []string{"Deleted"}, timeout, 2*time.Second, func() (interface{}, string, error) {
		object, err := s.DescribeCustomLineContext(ctx, id)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				// A nil map keeps the result non-nil so the waiter evaluates the "Deleted"
				// target; a bare nil result skips target matching and fails with
				// NotFoundError after NotFoundChecks.
				return object, "Deleted", nil
			}
			return nil, "", err
		}
		return object, "Deleting", nil
	})
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}
