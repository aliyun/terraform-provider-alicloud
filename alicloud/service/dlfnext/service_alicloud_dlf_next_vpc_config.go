package dlfnext

import (
	"context"
	"fmt"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

// vpcConfigAction is the single endpoint both VPC configuration APIs use.
const vpcConfigAction = "/dlf/v1/auth/vpc"

// vpcConfigService wraps the DlfNext trusted-VPC configuration APIs. The type
// is named per batch so this file stays compilable alongside the parallel
// catalog and permission deliveries before all changes reach master.
type vpcConfigService struct {
	client *connectivity.AliyunClient
}

func newVpcConfigService(client *connectivity.AliyunClient) *vpcConfigService {
	return &vpcConfigService{client: client}
}

// vpcConfigVpcLister lists the whole trusted-VPC set of the account/region.
type vpcConfigVpcLister func(timeout time.Duration) ([]interface{}, error)

// GetVpcConfigWithTimeout lists the trusted VPC entries (vpcId, createdAt,
// extendedOptions) of the current account and region. The API has no
// parameters; entries are matched by vpcId client-side.
func (s *vpcConfigService) GetVpcConfigWithTimeout(ctx context.Context, timeout time.Duration) ([]interface{}, error) {
	// A non-positive budget must fail fast (R-ERR-03, formal review F-01 of
	// review_d3b7e71638f63722a24053fc1d511be1): RetryWithPolicy installs no
	// deadline for timeout<=0, so the list would retry without bound and the
	// caller would read the outer cancel as its own failure. The guard wraps
	// the bare budget error so the failure names the call that never ran
	// (review 266068858) instead of a context error without attribution.
	if err := vpcConfigOperationBudgetError(ctx, timeout); err != nil {
		return nil, errs.WrapErrorf(err, "vpc-config: operation budget exhausted before issuing %s", vpcConfigAction)
	}
	client := s.client
	request := make(map[string]interface{})
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy().WithExtraRetryable(vpcConfigNeedsRetry), func() (map[string]interface{}, error) {
		return client.RoaGetNoRetry("DlfNext", "2025-03-10", vpcConfigAction, make(map[string]*string), nil, nil)
	})
	logs.AddDebug(vpcConfigAction, response, request)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, "vpc-config", vpcConfigAction, errs.AlibabaCloudSdkGoERROR)
	}
	if v, ok := response["trustedVpcs"].([]interface{}); ok {
		return v, nil
	}
	return nil, nil
}

// UpdateVpcConfigWithTimeout applies one batch: each update entry carries the
// new full extendedOptions map of its VPC (the API replaces the options
// wholesale and resets createdAt), each removal entry drops the VPC entry.
func (s *vpcConfigService) UpdateVpcConfigWithTimeout(ctx context.Context, updates []interface{}, removals []interface{}, timeout time.Duration) error {
	// Same fast-fail as the list (F-01): a non-positive budget must surface
	// as DeadlineExceeded instead of an unbounded write retry.
	if err := vpcConfigOperationBudgetError(ctx, timeout); err != nil {
		return err
	}
	client := s.client
	request := map[string]interface{}{}
	if len(updates) > 0 {
		request["updates"] = updates
	}
	if len(removals) > 0 {
		request["removals"] = removals
	}
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultWritePolicy().WithExtraRetryable(vpcConfigNeedsRetry), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RoaPost("DlfNext", "2025-03-10", vpcConfigAction, make(map[string]*string), nil, request, false)
	})
	logs.AddDebug(vpcConfigAction, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "vpc-config", vpcConfigAction, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// vpcConfigNeedsRetry is the transient-error policy behind a local name so the
// retry policy reads in one place.
func vpcConfigNeedsRetry(err error) bool {
	return helper.ClassifyRetryError(err, nil) != helper.RetryClassNonRetryable
}

// vpcConfigOperationBudgetError guards an API call behind a timeout budget
// (the same contract as catalogOperationBudgetError, formal review F-01 of
// review_d3b7e71638f63722a24053fc1d511be1): a budget that is already spent
// returns DeadlineExceeded before any request, so an exhausted or zero
// operation timeout cannot silently degrade into an unbounded retry or a
// zero-iteration verification that reads as a business failure.
func vpcConfigOperationBudgetError(ctx context.Context, timeout time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if timeout <= 0 {
		return context.DeadlineExceeded
	}
	return nil
}

// vpcConfigExplicitClientError reports a non-retryable client-side rejection
// through the ComplexError wrapper the service adds: such an answer proves the
// server refused the request before any state changed, so the caller may treat
// the entry as definitely not written. Any 4xx answer other than 429 counts
// (review 266068859: 404/409/422-class rejections are just as conclusive as
// 400/401/403), while 429, 5xx and transport loss leave the write outcome
// unknown. ComplexError carries no Unwrap method, so the chain is walked
// manually.
func vpcConfigExplicitClientError(err error) bool {
	if err == nil {
		return false
	}
	if vpcConfigNeedsRetry(err) {
		return false
	}
	for err != nil {
		if e, ok := err.(*errs.ComplexError); ok {
			err = e.Cause
			continue
		}
		if e, ok := err.(*tea.SDKError); ok {
			status := tea.IntValue(e.StatusCode)
			return status >= 400 && status < 500 && status != 429
		}
		return false
	}
	return false
}

// vpcConfigStringValue stringifies an API value with a nil guard.
func vpcConfigStringValue(v interface{}) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

// vpcConfigOptionsFromObject reads the extendedOptions map of one trusted-VPC
// entry, normalizing absent and empty maps to nil.
func vpcConfigOptionsFromObject(object map[string]interface{}) map[string]string {
	raw, ok := object["extendedOptions"].(map[string]interface{})
	if !ok || len(raw) == 0 {
		return nil
	}
	options := make(map[string]string, len(raw))
	for key, value := range raw {
		options[key] = vpcConfigStringValue(value)
	}
	return options
}

// vpcConfigOptionsEqual compares two option maps, treating nil and empty as
// equivalent so a remote echo without the empty map does not read as drift.
func vpcConfigOptionsEqual(want, remote map[string]string) bool {
	if len(want) != len(remote) {
		return false
	}
	for key, value := range want {
		remoteValue, exists := remote[key]
		if !exists || remoteValue != value {
			return false
		}
	}
	return true
}

// vpcConfigEntry is one trusted-VPC entry as read from GetVpcConfig.
type vpcConfigEntry struct {
	vpcId           string
	createdAt       string
	extendedOptions map[string]string
}

func vpcConfigEntryFromObject(object map[string]interface{}) vpcConfigEntry {
	return vpcConfigEntry{
		vpcId:           vpcConfigStringValue(object["vpcId"]),
		createdAt:       vpcConfigStringValue(object["createdAt"]),
		extendedOptions: vpcConfigOptionsFromObject(object),
	}
}

// VpcConfigEntryInfo is the exported projection of one trusted-VPC entry used
// by the acceptance checks to verify the real GetVpcConfig state.
type VpcConfigEntryInfo struct {
	VpcId           string
	CreatedAt       string
	ExtendedOptions map[string]string
}

// FindVpcConfigEntry returns the trusted-VPC entry of one VPC, or nil when the
// VPC has no entry.
func FindVpcConfigEntry(ctx context.Context, client *connectivity.AliyunClient, vpcId string) (*VpcConfigEntryInfo, error) {
	service := newVpcConfigService(client)
	objects, err := service.GetVpcConfigWithTimeout(ctx, vpcConfigReadTimeout)
	if err != nil {
		return nil, err
	}
	for _, raw := range objects {
		object, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		if entry := vpcConfigEntryFromObject(object); entry.vpcId == vpcId {
			return &VpcConfigEntryInfo{
				VpcId:           entry.vpcId,
				CreatedAt:       entry.createdAt,
				ExtendedOptions: entry.extendedOptions,
			}, nil
		}
	}
	return nil, nil
}
