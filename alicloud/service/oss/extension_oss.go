package oss

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"syscall"
	"time"

	sdkErrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
)

type LifecycleRuleStatus string

const (
	ExpirationStatusEnabled  = LifecycleRuleStatus("Enabled")
	ExpirationStatusDisabled = LifecycleRuleStatus("Disabled")
)

func ossNotFoundError(err error) bool {
	if e, ok := err.(oss.ServiceError); ok &&
		(e.StatusCode == 404 || strings.HasPrefix(e.Code, "NoSuch") || strings.HasPrefix(e.Message, "No Row found")) {
		return true
	}
	return false
}

// ossNoSuchBucketError reports whether err is precisely the OSS NoSuchBucket
// service error. Unlike ossNotFoundError it never matches a bare 404.
func ossNoSuchBucketError(err error) bool {
	var serviceErr oss.ServiceError
	if errors.As(err, &serviceErr) {
		return serviceErr.Code == "NoSuchBucket"
	}
	return false
}

func ossNonRetryable(err error) error {
	if err == nil {
		return nil
	}
	return &ossNonRetryableError{err: err}
}

type ossRetryResult[T any] struct {
	value       T
	originalErr error
}

// retryOssWithPolicy adapts errors for policy classification but returns the original OSS error.
func retryOssWithPolicy[T any](ctx context.Context, timeout time.Duration, policy helper.RetryPolicy, call func() (T, error)) (T, error) {
	extraRetryable := policy.ExtraRetryable
	policy.ExtraRetryable = func(err error) bool {
		var terminal *ossPolicyTerminalError
		if errors.As(err, &terminal) {
			return false
		}
		return extraRetryable != nil && extraRetryable(err)
	}
	policy = policy.WithExtraRetryable(func(err error) bool {
		var serverErr *sdkErrors.ServerError
		return errors.As(err, &serverErr) && serverErr.HttpStatus() == http.StatusBadRequest &&
			serverErr.ErrorCode() == "RequestTimeout" && strings.Contains(serverErr.Message(), "Request timeout")
	})
	result, err := helper.RetryWithPolicy(ctx, timeout, policy, func() (ossRetryResult[T], error) {
		value, callErr := call()
		return ossRetryResult[T]{value: value, originalErr: callErr}, ossRetryPolicyError(callErr)
	})
	if err != nil && result.originalErr != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
		return result.value, result.originalErr
	}
	return result.value, err
}

func ossRetryPolicyError(err error) error {
	var nonRetryable *ossNonRetryableError
	if errors.As(err, &nonRetryable) {
		return &ossPolicyTerminalError{message: nonRetryable.Error()}
	}
	if errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, syscall.EPIPE) {
		return syscall.ECONNRESET
	}
	var serviceErr oss.ServiceError
	if errors.As(err, &serviceErr) && ossRetryableServiceError(err) {
		body, marshalErr := json.Marshal(struct {
			Code    string
			Message string
		}{Code: serviceErr.Code, Message: serviceErr.Message})
		if marshalErr == nil {
			return sdkErrors.NewServerError(serviceErr.StatusCode, string(body), "")
		}
	}
	return err
}

func ossRetryableServiceError(err error) bool {
	var serviceErr oss.ServiceError
	if errors.As(err, &serviceErr) {
		if serviceErr.StatusCode == http.StatusBadRequest && serviceErr.Code == "RequestTimeout" {
			return strings.Contains(serviceErr.Message, "Request timeout")
		}
		return serviceErr.Code != "NotImplemented" &&
			(serviceErr.StatusCode >= 500 || serviceErr.Code == "Throttling")
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.ECONNREFUSED) ||
		errors.Is(err, syscall.EPIPE)
}

// concurrentUpdateBucketFailed is the transient conflict code OSS returns
// when several configuration updates hit the same bucket at once; the bucket
// configuration writes are idempotent, so retrying resolves it.
const concurrentUpdateBucketFailed = "ConcurrentUpdateBucketFailed"

// needOssBucketConfigRetry classifies request errors for OSS bucket
// configuration sub-resource writes (PutBucketVersioning and siblings):
// the shared transient-error predicate plus the OSS-scoped concurrent-update
// conflict code, which only these writes can observe. Keeping the code here
// leaves the common helper.NeedRetry free of OSS-specific retry policy.
func needOssBucketConfigRetry(err error) bool {
	return errs.IsExpectedErrors(err, []string{concurrentUpdateBucketFailed}) || helper.NeedRetry(err)
}
