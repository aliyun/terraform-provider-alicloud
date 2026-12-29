package oss

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"syscall"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
)

// TestUnitAliCloudOssBucketRetryClassification covers the retry predicate added
// for the bucket create/delete paths. It stays next to extension_oss.go because
// its cases include parse failures, DNS errors and raw transport errors that the
// resource CRUD entrypoints cannot produce deterministically.
func TestUnitAliCloudOssBucketRetryClassification(t *testing.T) {
	for _, tc := range []struct {
		name      string
		err       error
		retryable bool
	}{
		{name: "nil"},
		{name: "parse", err: errors.New("invalid XML")},
		{name: "forbidden", err: oss.ServiceError{StatusCode: 403, Code: "AccessDenied"}},
		{name: "request_timeout", err: oss.ServiceError{StatusCode: 400, Code: "RequestTimeout", Message: "Request timeout"}, retryable: true},
		{name: "request_timeout_non_transient_message", err: oss.ServiceError{StatusCode: 400, Code: "RequestTimeout", Message: "Invalid argument"}},
		{name: "not_implemented", err: oss.ServiceError{StatusCode: 501, Code: "NotImplemented"}},
		{name: "other_not_found", err: oss.ServiceError{StatusCode: 404, Code: "NoSuchKey"}},
		{name: "eof", err: fmt.Errorf("transport: %w", io.EOF), retryable: true},
		{name: "reset", err: &net.OpError{Op: "read", Net: "tcp", Err: syscall.ECONNRESET}, retryable: true},
		{name: "refused", err: &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED}, retryable: true},
		{name: "epipe", err: &net.OpError{Op: "write", Net: "tcp", Err: syscall.EPIPE}, retryable: true},
		{name: "timeout", err: &net.DNSError{IsTimeout: true}, retryable: true},
		{name: "permanent_dns", err: &net.DNSError{IsNotFound: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ossRetryableServiceError(tc.err); got != tc.retryable {
				t.Fatalf("expected retryable=%t, got %t for %v", tc.retryable, got, tc.err)
			}
		})
	}
}

func TestUnitAliCloudOssBucketRetryWithPolicyBudgets(t *testing.T) {
	for _, tc := range []struct {
		name         string
		policy       helper.RetryPolicy
		err          error
		wantAttempts int
		wantCode     string
		wantEOF      bool
		wantErr      error
	}{
		{name: "read_generic_500", policy: helper.DefaultReadPolicy(), err: oss.ServiceError{StatusCode: 500, Code: "InternalError"}, wantAttempts: 3, wantCode: "InternalError"},
		{name: "write_generic_500", policy: helper.DefaultWritePolicy(), err: oss.ServiceError{StatusCode: 500, Code: "InternalError"}, wantAttempts: 2, wantCode: "InternalError"},
		{name: "not_implemented", policy: helper.DefaultReadPolicy(), err: oss.ServiceError{StatusCode: 501, Code: "NotImplemented"}, wantAttempts: 1, wantCode: "NotImplemented"},
		{name: "request_timeout_message_mismatch", policy: helper.DefaultReadPolicy(), err: oss.ServiceError{StatusCode: 400, Code: "RequestTimeout", Message: "Invalid argument"}, wantAttempts: 1, wantCode: "RequestTimeout"},
		{name: "transport_eof", policy: helper.DefaultReadPolicy(), err: io.EOF, wantAttempts: 4, wantEOF: true},
		{name: "transport_connection_refused", policy: helper.DefaultReadPolicy(), err: &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED}, wantAttempts: 4, wantErr: syscall.ECONNREFUSED},
		{name: "transport_epipe", policy: helper.DefaultReadPolicy(), err: &net.OpError{Op: "write", Net: "tcp", Err: syscall.EPIPE}, wantAttempts: 4, wantErr: syscall.EPIPE},
		{name: "terminal_transport", policy: helper.DefaultReadPolicy(), err: ossNonRetryable(io.EOF), wantAttempts: 1, wantEOF: true},
		{name: "terminal_transport_with_extra_codes", policy: helper.DefaultWritePolicy().WithExtraCodes("BucketNotEmpty"), err: ossNonRetryable(fmt.Errorf("cleanup BucketNotEmpty: %w", io.EOF)), wantAttempts: 1, wantEOF: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			policy := tc.policy
			policy.InitialBackoff = time.Millisecond
			policy.BackoffStep = time.Millisecond
			policy.MaxBackoff = 3 * time.Millisecond
			attempts := 0
			_, err := retryOssWithPolicy(context.Background(), time.Second, policy, func() (struct{}, error) {
				attempts++
				return struct{}{}, tc.err
			})
			if attempts != tc.wantAttempts {
				t.Fatalf("expected %d attempts, got %d (error %v)", tc.wantAttempts, attempts, err)
			}
			if tc.wantCode != "" {
				var serviceErr oss.ServiceError
				if !errors.As(err, &serviceErr) || serviceErr.Code != tc.wantCode {
					t.Fatalf("expected original OSS error code %q, got %v", tc.wantCode, err)
				}
			}
			if tc.wantEOF && !errors.Is(err, io.EOF) {
				t.Fatalf("expected original EOF, got %v", err)
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected original transport error %v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestUnitAliCloudOssBucketRetryWithPolicyRecovers(t *testing.T) {
	for _, tc := range []struct {
		name         string
		err          error
		failAttempts int
		wantAttempts int
	}{
		{name: "request_timeout", err: oss.ServiceError{StatusCode: 400, Code: "RequestTimeout", Message: "Request timeout"}, failAttempts: 1, wantAttempts: 2},
		{name: "throttling", err: oss.ServiceError{StatusCode: 400, Code: "Throttling", Message: "rate limited"}, failAttempts: 2, wantAttempts: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			policy := helper.DefaultReadPolicy()
			policy.InitialBackoff = time.Millisecond
			policy.BackoffStep = time.Millisecond
			policy.MaxBackoff = 3 * time.Millisecond
			attempts := 0
			_, err := retryOssWithPolicy(context.Background(), time.Second, policy, func() (struct{}, error) {
				attempts++
				if attempts <= tc.failAttempts {
					return struct{}{}, tc.err
				}
				return struct{}{}, nil
			})
			if err != nil || attempts != tc.wantAttempts {
				t.Fatalf("expected recovery after %d attempts, got %d (error %v)", tc.wantAttempts, attempts, err)
			}
		})
	}
}

func TestUnitAliCloudOssBucketRetryWithPolicyHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	attempts := 0
	_, err := retryOssWithPolicy(ctx, time.Second, helper.DefaultReadPolicy(), func() (struct{}, error) {
		attempts++
		return struct{}{}, nil
	})
	if !errors.Is(err, context.Canceled) || attempts != 0 {
		t.Fatalf("expected cancellation before an attempt, got attempts=%d error=%v", attempts, err)
	}
}

// OSS bucket configuration sub-resources (PutBucketVersioning and siblings)
// fail with ConcurrentUpdateBucketFailed when independent resources update
// the same bucket at once. Their write retries route through
// needOssBucketConfigRetry, which classifies the conflict as transient while
// the shared helper.NeedRetry predicate stays free of OSS retry policy.
func TestUnitNeedOssBucketConfigRetryRetriesConcurrentUpdateConflict(t *testing.T) {
	conflict := &tea.SDKError{
		Code:    tea.String("ConcurrentUpdateBucketFailed"),
		Message: tea.String("The bucket is being updated concurrently. Please try again later."),
		Data:    tea.String(""),
	}
	if !needOssBucketConfigRetry(conflict) {
		t.Fatal("the OSS bucket configuration retry predicate did not classify ConcurrentUpdateBucketFailed as retryable")
	}
	if helper.NeedRetry(conflict) {
		t.Fatal("the shared NeedRetry predicate must not classify the OSS conflict code as retryable")
	}

	// A fatal OSS code keeps failing fast, so the whitelist did not loosen
	// non-conflict error handling.
	fatal := &tea.SDKError{Code: tea.String("NoSuchBucket"), Message: tea.String("The specified bucket does not exist."), Data: tea.String("")}
	if needOssBucketConfigRetry(fatal) {
		t.Fatal("the OSS bucket configuration retry predicate classified NoSuchBucket as retryable")
	}
	if needOssBucketConfigRetry(nil) {
		t.Fatal("the OSS bucket configuration retry predicate classified a nil error as retryable")
	}
}
