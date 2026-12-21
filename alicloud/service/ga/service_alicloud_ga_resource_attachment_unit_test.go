package ga

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
)

func TestUnitGaResourceAttachmentRequestNotSentIsDeterminate(t *testing.T) {
	requestErr := fmt.Errorf("%w: %w", client.ErrRpcRequestNotSent, context.Canceled)
	writes := 0
	effectReads := 0
	err := applyResourceAttachmentWrite(
		context.Background(),
		func() error {
			writes++
			return requestErr
		},
		func() (bool, error) {
			effectReads++
			return false, nil
		},
		"AssociateResources",
	)
	if !errors.Is(err, client.ErrRpcRequestNotSent) || !errors.Is(err, context.Canceled) {
		t.Fatalf("the definite not-sent error must be preserved, got %v", err)
	}
	if isUnknownResourceAttachmentOutcome(err) {
		t.Fatalf("a request that was never sent must not become an unknown outcome: %v", err)
	}
	if writes != 1 {
		t.Fatalf("the definite rejection must not be replayed: got %d attempts", writes)
	}
	if effectReads != 0 {
		t.Fatalf("a request that was never sent must not trigger effect observation: got %d reads", effectReads)
	}
}
