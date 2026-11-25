package slb

import (
	"testing"

	"github.com/alibabacloud-go/tea/tea"
)

func TestUnitLoadBalancerCreateRetryable(t *testing.T) {
	for _, code := range []string{
		"OperationFailed.TokenIsProcessing",
		"SystemBusy",
		"SDK.ServerUnreachable",
		"QueryOrderError",
		"CreateOrderTimeout",
		"TradeSyncCreateSubError",
	} {
		t.Run(code, func(t *testing.T) {
			err := &tea.SDKError{
				Code:    tea.String(code),
				Message: tea.String("please try again later"),
				Data:    tea.String(""),
			}
			if !isLoadBalancerCreateRetryable(err) {
				t.Fatalf("CreateLoadBalancer error %s was not classified as retryable", code)
			}
		})
	}

	throttling := &tea.SDKError{Code: tea.String("Throttling"), Message: tea.String("rate limit"), Data: tea.String("")}
	if !isLoadBalancerCreateRetryable(throttling) {
		t.Fatal("the existing NeedRetry classification was not preserved")
	}

	terminal := &tea.SDKError{Code: tea.String("InvalidParameter"), Message: tea.String("invalid input"), Data: tea.String("")}
	if isLoadBalancerCreateRetryable(terminal) {
		t.Fatal("InvalidParameter must keep failing fast")
	}
	if isLoadBalancerCreateRetryable(nil) {
		t.Fatal("nil must not be classified as retryable")
	}
}
