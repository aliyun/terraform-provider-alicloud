package ga

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
)

const (
	resourceAttachmentCreateTimeout = 5 * time.Minute
	resourceAttachmentDeleteTimeout = 5 * time.Minute
	resourceAttachmentReadTimeout   = 5 * time.Minute
	resourceAttachmentPollInterval  = 5 * time.Second
)

// getResourceAttachment performs one read of the association described by the
// four identity fields. It never retries: the caller owns the single lifecycle
// deadline and decides through pollResourceAttachment whether to try again. The
// operation context reaches the HTTP request, so a cancelled or expired
// operation returns instead of waiting for the provider-wide client timeout.
func getResourceAttachment(ctx context.Context, client *client.AliyunClient, acceleratorId, resourceType, resourceRegionId, resourceId string) (map[string]interface{}, error) {
	request := map[string]interface{}{
		"AcceleratorId":              acceleratorId,
		"RegionId":                   client.RegionId,
		"AssociatedResourceType":     resourceType,
		"AssociatedResourceRegionId": resourceRegionId,
		"AssociatedResourceId":       resourceId,
	}
	response, err := client.RpcPostWithContext(ctx, "Ga", "2019-11-20", "GetGlobalAcceleratorResources", nil, request)
	return resourceAttachmentRecord(response, err, acceleratorId, resourceType, resourceRegionId, resourceId)
}

// resourceAttachmentRecord converts one read result into the matching
// association. A missing accelerator means all of its associations are gone,
// so it is reported as "not found". A malformed list or element is an error and
// is never turned into "not found": Read must keep the ID, Delete must not
// report success and CheckDestroy must not pass on an abnormal response.
func resourceAttachmentRecord(response map[string]interface{}, callErr error, acceleratorId, resourceType, resourceRegionId, resourceId string) (map[string]interface{}, error) {
	if callErr != nil {
		if isAcceleratorNotExist(callErr) {
			return nil, nil
		}
		return nil, callErr
	}
	rawRecords, present := response["AssociatedResources"]
	if !present {
		return nil, fmt.Errorf("AssociatedResources is missing from the GetGlobalAcceleratorResources response")
	}
	if rawRecords == nil {
		return nil, fmt.Errorf("AssociatedResources is null in the GetGlobalAcceleratorResources response")
	}
	records, ok := rawRecords.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected AssociatedResources type %T in the GetGlobalAcceleratorResources response", rawRecords)
	}
	for _, item := range records {
		record, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("unexpected AssociatedResources element type %T in the GetGlobalAcceleratorResources response", item)
		}
		// The list is already scoped by the request's AcceleratorId, and the
		// response omits AcceleratorId when it is empty. Verify it only when the
		// field is actually returned. Values are trimmed before comparing: a
		// decorated echo (the published response example itself carries a
		// trailing newline) must not turn a returned record into "not found",
		// which would drop the resource from state and skip the unbind call.
		if rawRecordAcceleratorId, present := record["AcceleratorId"]; present {
			recordAcceleratorId, ok := rawRecordAcceleratorId.(string)
			if !ok {
				return nil, fmt.Errorf("unexpected AcceleratorId type %T in the GetGlobalAcceleratorResources response", rawRecordAcceleratorId)
			}
			if trimmed := strings.TrimSpace(recordAcceleratorId); trimmed != "" && trimmed != acceleratorId {
				continue
			}
		}
		recordResourceType, err := attachmentField(record, "AssociatedResourceType")
		if err != nil {
			return nil, err
		}
		recordResourceRegionId, err := attachmentField(record, "AssociatedResourceRegionId")
		if err != nil {
			return nil, err
		}
		recordResourceId, err := attachmentField(record, "AssociatedResourceId")
		if err != nil {
			return nil, err
		}
		if recordResourceType == resourceType && recordResourceRegionId == resourceRegionId && recordResourceId == resourceId {
			if _, _, err := optionalAttachmentField(record, "AssociatedMode"); err != nil {
				return nil, err
			}
			if _, _, err := optionalAttachmentField(record, "State"); err != nil {
				return nil, err
			}
			return record, nil
		}
	}
	return nil, nil
}

func attachmentField(record map[string]interface{}, field string) (string, error) {
	value, present := record[field]
	if !present {
		return "", fmt.Errorf("%s is missing from an AssociatedResources element in the GetGlobalAcceleratorResources response", field)
	}
	if value == nil {
		return "", fmt.Errorf("%s is null in an AssociatedResources element in the GetGlobalAcceleratorResources response", field)
	}
	text, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("unexpected %s type %T in an AssociatedResources element in the GetGlobalAcceleratorResources response", field, value)
	}
	return strings.TrimSpace(text), nil
}

func optionalAttachmentField(record map[string]interface{}, field string) (string, bool, error) {
	value, present := record[field]
	if !present {
		return "", false, nil
	}
	if value == nil {
		return "", false, fmt.Errorf("%s is null in the matching AssociatedResources element in the GetGlobalAcceleratorResources response", field)
	}
	text, ok := value.(string)
	if !ok {
		return "", false, fmt.Errorf("unexpected %s type %T in the matching AssociatedResources element in the GetGlobalAcceleratorResources response", field, value)
	}
	if strings.TrimSpace(text) == "" {
		return "", false, fmt.Errorf("%s is empty in the matching AssociatedResources element in the GetGlobalAcceleratorResources response", field)
	}
	return strings.TrimSpace(text), true, nil
}

var errResourceAttachmentNotReady = errors.New("resource attachment is not ready")

// pollResourceAttachment applies the shared read policy to both transient
// failures and associations that are not yet visible or settled.
func pollResourceAttachment(ctx context.Context, interval time.Duration, action func() (bool, error)) error {
	policy := helper.DefaultReadPolicy()
	policy.InitialBackoff = interval
	policy.BackoffStep = interval
	policy.MaxBackoff = interval
	policy = policy.WithExtraRetryable(func(err error) bool {
		return errors.Is(err, errResourceAttachmentNotReady) || isAcceleratorStateError(err)
	})
	_, err := helper.RetryWithPolicy(ctx, 0, policy, func() (struct{}, error) {
		done, err := action()
		if err != nil {
			return struct{}{}, err
		}
		if done {
			return struct{}{}, nil
		}
		return struct{}{}, errResourceAttachmentNotReady
	})
	return err
}

type resourceAttachmentWriteAttempt struct {
	mu      sync.Mutex
	started bool
	lastErr error
}

func (a *resourceAttachmentWriteAttempt) begin() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.started = true
	a.lastErr = nil
}

func (a *resourceAttachmentWriteAttempt) finish(err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.lastErr = err
}

func (a *resourceAttachmentWriteAttempt) snapshot() (bool, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.started, a.lastErr
}

// applyResourceAttachmentWrite replays only definite rejections and observes
// unknown outcomes without replaying them.
func applyResourceAttachmentWrite(ctx context.Context, write func() error, effect func() (bool, error), action string) error {
	policy := helper.NonIdempotentWritePolicy()
	policy.InitialBackoff = resourceAttachmentPollInterval
	policy.BackoffStep = resourceAttachmentPollInterval
	policy.MaxBackoff = resourceAttachmentPollInterval
	policy = policy.WithExtraCodes("StateError.Accelerator")
	attempt := &resourceAttachmentWriteAttempt{}
	_, writeErr := helper.RetryWithPolicy(ctx, 0, policy, func() (struct{}, error) {
		attempt.begin()
		err := write()
		attempt.finish(err)
		return struct{}{}, err
	})
	if writeErr == nil {
		return nil
	}
	started, lastErr := attempt.snapshot()
	if errors.Is(lastErr, client.ErrRpcRequestNotSent) {
		return lastErr
	}
	if errors.Is(writeErr, client.ErrRpcRequestNotSent) {
		return writeErr
	}
	if errors.Is(writeErr, context.DeadlineExceeded) || errors.Is(writeErr, context.Canceled) {
		if started && (lastErr == nil || errors.Is(lastErr, context.DeadlineExceeded) || errors.Is(lastErr, context.Canceled)) {
			return observeResourceAttachmentEffect(ctx, effect, action, writeErr)
		}
		return writeErr
	}
	if isAcceleratorStateError(lastErr) || errors.Is(lastErr, client.ErrRpcRejectedResponse) || helper.ClassifyRetryError(lastErr, nil) == helper.RetryClassThrottling {
		return lastErr
	}
	classifiedErr := writeErr
	if lastErr != nil {
		classifiedErr = lastErr
	}
	if isUnknownResourceAttachmentWriteError(classifiedErr) || helper.ClassifyRetryError(classifiedErr, nil) != helper.RetryClassNonRetryable {
		return observeResourceAttachmentEffect(ctx, effect, action, classifiedErr)
	}
	return writeErr
}

type unknownResourceAttachmentOutcomeError struct {
	error
}

func isUnknownResourceAttachmentOutcome(err error) bool {
	var unknownErr *unknownResourceAttachmentOutcomeError
	return errors.As(err, &unknownErr)
}

// observeResourceAttachmentEffect waits for the effect of a write whose outcome
// is unknown. It never sends the write again: waiting for the effect is the only
// safe action when the service may already have accepted the request. If the
// effect never appears before the deadline, the original failure is kept and the
// error states explicitly that the outcome is unknown, so the operator inspects
// the object instead of assuming the request was not applied.
func observeResourceAttachmentEffect(ctx context.Context, effect func() (bool, error), action string, writeErr error) error {
	observeErr := pollResourceAttachment(ctx, resourceAttachmentPollInterval, effect)
	if observeErr == nil {
		return nil
	}
	return &unknownResourceAttachmentOutcomeError{error: fmt.Errorf("the %s request outcome is unknown: the request failed with %v and its effect did not become visible before the deadline, so it was not replayed automatically (%w)", action, writeErr, observeErr)}
}

// associateResourceAttachment binds the resource to the accelerator.
//
// The request carries no ClientToken: AssociateResources declares none, and no
// duplicate-request guarantee is documented for the same four-part identity.
// Replay safety therefore comes from the single-write policy in
// applyResourceAttachmentWrite: a retry happens only after a definite rejection,
// never after an unknown outcome.
func associateResourceAttachment(ctx context.Context, client *client.AliyunClient, acceleratorId, resourceType, resourceRegionId, resourceId string) error {
	existing, err := getResourceAttachmentWithRetry(ctx, client, acceleratorId, resourceType, resourceRegionId, resourceId)
	if err != nil {
		return err
	}
	if existing != nil {
		return fmt.Errorf("the association of accelerator %s to %s %s in %s already exists; refusing to adopt it through Create", acceleratorId, resourceType, resourceId, resourceRegionId)
	}
	request := map[string]interface{}{
		"AcceleratorId":              acceleratorId,
		"AssociatedResourceType":     resourceType,
		"AssociatedResourceRegionId": resourceRegionId,
		"AssociatedResourceId":       resourceId,
		"RegionId":                   client.RegionId,
	}
	return applyResourceAttachmentWrite(ctx,
		func() error {
			_, err := client.RpcPostWithContext(ctx, "Ga", "2019-11-20", "AssociateResources", nil, request)
			return err
		},
		func() (bool, error) {
			record, err := getResourceAttachment(ctx, client, acceleratorId, resourceType, resourceRegionId, resourceId)
			if err != nil {
				return false, err
			}
			return record != nil, nil
		},
		"AssociateResources")
}

// disassociateResourceAttachment unbinds the resource. A vanished accelerator
// means the delete is already done. The same single-write policy applies: only a
// definite rejection is retried, an unknown outcome is observed.
func disassociateResourceAttachment(ctx context.Context, client *client.AliyunClient, acceleratorId, resourceType, resourceRegionId, resourceId string) error {
	request := map[string]interface{}{
		"AcceleratorId":              acceleratorId,
		"AssociatedResourceType":     resourceType,
		"AssociatedResourceRegionId": resourceRegionId,
		"AssociatedResourceId":       resourceId,
		"RegionId":                   client.RegionId,
	}
	return applyResourceAttachmentWrite(ctx,
		func() error {
			_, err := client.RpcPostWithContext(ctx, "Ga", "2019-11-20", "DisassociateResources", nil, request)
			if err != nil && isResourceAttachmentNotFoundError(err) {
				return nil
			}
			return err
		},
		func() (bool, error) {
			record, err := getResourceAttachment(ctx, client, acceleratorId, resourceType, resourceRegionId, resourceId)
			if err != nil {
				return false, err
			}
			return resourceAttachmentDeleteComplete(record)
		},
		"DisassociateResources")
}

// waitResourceAttachmentActive polls until the association reports active. The
// record can stay invisible for a short while after AssociateResources returns.
func waitResourceAttachmentActive(ctx context.Context, client *client.AliyunClient, acceleratorId, resourceType, resourceRegionId, resourceId string) (map[string]interface{}, error) {
	var result map[string]interface{}
	err := pollResourceAttachment(ctx, resourceAttachmentPollInterval, func() (bool, error) {
		record, err := getResourceAttachment(ctx, client, acceleratorId, resourceType, resourceRegionId, resourceId)
		if err != nil {
			return false, err
		}
		if record == nil {
			return false, nil
		}
		state, present, err := optionalAttachmentField(record, "State")
		if err != nil {
			return false, err
		}
		if !present {
			return false, nil
		}
		switch state {
		case "active":
			result = record
			return true, nil
		case "wafRelease":
			return false, fmt.Errorf("the WAF instance %s bound to accelerator %s has been released", resourceId, acceleratorId)
		default:
			return false, nil
		}
	})
	return result, err
}

// wafRelease is terminal because the associated WAF instance has already been
// released. Delete must not issue another write or wait for the record to disappear.
func resourceAttachmentDeleteComplete(record map[string]interface{}) (bool, error) {
	if record == nil {
		return true, nil
	}
	state, present, err := optionalAttachmentField(record, "State")
	if err != nil {
		return false, err
	}
	return present && state == "wafRelease", nil
}

// waitResourceAttachmentDeleted polls until the association disappears or reaches
// the terminal wafRelease state.
func waitResourceAttachmentDeleted(ctx context.Context, client *client.AliyunClient, acceleratorId, resourceType, resourceRegionId, resourceId string) error {
	return pollResourceAttachment(ctx, resourceAttachmentPollInterval, func() (bool, error) {
		record, err := getResourceAttachment(ctx, client, acceleratorId, resourceType, resourceRegionId, resourceId)
		if err != nil {
			return false, err
		}
		return resourceAttachmentDeleteComplete(record)
	})
}

// getResourceAttachmentWithRetry retries only transient read failures. A
// missing accelerator stays a missing association rather than an error.
func getResourceAttachmentWithRetry(ctx context.Context, client *client.AliyunClient, acceleratorId, resourceType, resourceRegionId, resourceId string) (map[string]interface{}, error) {
	var result map[string]interface{}
	err := pollResourceAttachment(ctx, resourceAttachmentPollInterval, func() (bool, error) {
		record, err := getResourceAttachment(ctx, client, acceleratorId, resourceType, resourceRegionId, resourceId)
		if err != nil {
			return false, err
		}
		result = record
		return true, nil
	})
	return result, err
}

// isAcceleratorNotExist reports the error returned when the accelerator itself
// is gone, which also means its associations are gone.
func isAcceleratorNotExist(err error) bool {
	var sdkErr *tea.SDKError
	return errors.As(err, &sdkErr) && tea.StringValue(sdkErr.Code) == "NotExist.Accelerator"
}

// isResourceAttachmentNotFoundError accepts only GA's authoritative absence errors.
func isResourceAttachmentNotFoundError(err error) bool {
	var sdkErr *tea.SDKError
	if !errors.As(err, &sdkErr) {
		return false
	}
	code := tea.StringValue(sdkErr.Code)
	return code == "NotExist.Accelerator" || code == "NotExist.AssociateResource"
}

// isAcceleratorStateError reports the definite rejection raised while the
// accelerator is not ready for the change. The service refused the request, so
// replaying it after the poll interval is safe.
func isAcceleratorStateError(err error) bool {
	return errs.IsExpectedErrors(err, []string{"StateError.Accelerator"})
}

func isUnknownResourceAttachmentWriteError(err error) bool {
	return errors.Is(err, client.ErrUnreadableResponse) && !errors.Is(err, client.ErrRpcRejectedResponse)
}
