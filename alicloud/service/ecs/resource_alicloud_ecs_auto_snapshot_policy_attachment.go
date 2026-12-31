package ecs

import (
	"context"
	stderrors "errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Terminal business codes require exact structured Code equality; parent prefixes and Data text are not identities.
func ecsAutoSnapshotPolicyAttachmentHasErrorCode(err error, codes ...string) bool {
	for err != nil {
		if complexErr, ok := err.(*errs.ComplexError); ok {
			err = complexErr.Cause
			continue
		}
		var sdkErr *tea.SDKError
		if stderrors.As(err, &sdkErr) {
			return errs.IsExpectedErrorCodes(tea.StringValue(sdkErr.Code), codes)
		}
		var codedErr interface{ ErrorCode() string }
		if stderrors.As(err, &codedErr) {
			return errs.IsExpectedErrorCodes(codedErr.ErrorCode(), codes)
		}
		return false
	}
	return false
}

func ecsAutoSnapshotPolicyAttachmentIsNotFound(err error) bool {
	for err != nil {
		if complexErr, ok := err.(*errs.ComplexError); ok {
			if complexErr.Err != nil && strings.HasPrefix(complexErr.Err.Error(), errs.ResourceNotfound) {
				return true
			}
			err = complexErr.Cause
			continue
		}
		var sdkErr *tea.SDKError
		if stderrors.As(err, &sdkErr) {
			return ecsAutoSnapshotPolicyAttachmentHasErrorCode(err, "InvalidAutoSnapshotPolicyId.NotFound", "InvalidDiskId.NotFound")
		}
		return errs.NotFoundError(err)
	}
	return false
}

func ecsAutoSnapshotPolicyAttachmentApplyOutcomeUnknown(err error) bool {
	return tfclient.RpcWriteOutcomeUnknown(context.Background(), err)
}

func ecsAutoSnapshotPolicyAttachmentIdentityComponentValid(value string) bool {
	trimmed := strings.TrimSpace(value)
	return trimmed != "" && trimmed == value && !strings.Contains(value, ":")
}

func ecsAutoSnapshotPolicyAttachmentValidateIdentityComponent(value interface{}, key string) ([]string, []error) {
	if !ecsAutoSnapshotPolicyAttachmentIdentityComponentValid(value.(string)) {
		return nil, []error{fmt.Errorf("expected %s to be non-empty, have no leading or trailing whitespace, and contain no ':'", key)}
	}
	return nil, nil
}

// Hermetic tests may shorten polling/backoff and observe write deadlines without changing production defaults.
var ecsAutoSnapshotPolicyAttachmentVisibilityDelay = 3 * time.Second
var ecsAutoSnapshotPolicyAttachmentVisibilityPollInterval time.Duration
var ecsAutoSnapshotPolicyAttachmentWritePolicy = helper.DefaultWritePolicy
var ecsAutoSnapshotPolicyAttachmentApplyRetryWithPolicy = helper.RetryWithPolicy[map[string]interface{}]
var ecsAutoSnapshotPolicyAttachmentApply = func(ctx context.Context, client *tfclient.AliyunClient, action string, query, request map[string]interface{}) (map[string]interface{}, error) {
	return client.RpcPostWithContext(ctx, "Ecs", "2014-05-26", action, query, request)
}
var ecsAutoSnapshotPolicyAttachmentCreateWriteContext = func(opCtx context.Context) (context.Context, context.CancelFunc) {
	writeCtx := opCtx
	cancelWrite := context.CancelFunc(func() {})
	if deadline, ok := opCtx.Deadline(); ok {
		readReserve := time.Minute
		if remaining := time.Until(deadline); remaining < 2*readReserve {
			readReserve = remaining / 2
		}
		if readReserve > 0 {
			// A successful Apply must leave enough of the single Create budget for the mandatory tail Read.
			writeCtx, cancelWrite = context.WithDeadline(opCtx, deadline.Add(-readReserve))
		}
	}
	return writeCtx, cancelWrite
}

func resourceAliCloudEcsAutoSnapshotPolicyAttachment() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate,
		Read:   resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead,
		Delete: resourceAliCloudEcsAutoSnapshotPolicyAttachmentDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"auto_snapshot_policy_id": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: ecsAutoSnapshotPolicyAttachmentValidateIdentityComponent,
			},
			"disk_id": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: ecsAutoSnapshotPolicyAttachmentValidateIdentityComponent,
			},
			"region_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceAliCloudEcsAutoSnapshotPolicyAttachmentCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	policyId := d.Get("auto_snapshot_policy_id").(string)
	diskId := d.Get("disk_id").(string)
	resourceId := fmt.Sprintf("%s:%s", policyId, diskId)
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutCreate))
	defer cancel()
	writeCtx, cancelWrite := ecsAutoSnapshotPolicyAttachmentCreateWriteContext(opCtx)
	defer cancelWrite()

	action := "ApplyAutoSnapshotPolicy"
	request := make(map[string]interface{})
	query := make(map[string]interface{})
	request["diskIds"] = convert.ConvertListToJsonString([]interface{}{diskId})
	request["autoSnapshotPolicyId"] = policyId
	request["regionId"] = client.RegionId

	// WithExtraCodes retains the API retry declaration for compatibility checks; the predicate restricts it to exact structured codes.
	policy := ecsAutoSnapshotPolicyAttachmentWritePolicy().WithExtraCodes("InvalidOperation.Conflict")
	policy.ExtraRetryable = func(err error) bool {
		return ecsAutoSnapshotPolicyAttachmentHasErrorCode(err, "InvalidOperation.Conflict")
	}
	writeDeadline, _ := writeCtx.Deadline()
	var applyMutex sync.Mutex
	var applyCalls sync.WaitGroup
	acceptingApply := true
	var applySucceeded atomic.Bool
	var applyOutcomeUnknown atomic.Bool
	response, err := ecsAutoSnapshotPolicyAttachmentApplyRetryWithPolicy(writeCtx, client.GetRetryTimeout(time.Until(writeDeadline)), policy, func() (map[string]interface{}, error) {
		applyMutex.Lock()
		if !acceptingApply {
			applyMutex.Unlock()
			return nil, fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, context.Canceled)
		}
		applyCalls.Add(1)
		applyMutex.Unlock()
		defer applyCalls.Done()
		response, err := ecsAutoSnapshotPolicyAttachmentApply(writeCtx, client, action, query, request)
		if err == nil {
			applySucceeded.Store(true)
		} else if ecsAutoSnapshotPolicyAttachmentApplyOutcomeUnknown(err) {
			applyOutcomeUnknown.Store(true)
		}
		return response, err
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		applyMutex.Lock()
		acceptingApply = false
		applyMutex.Unlock()
		applyCalls.Wait()
		if applySucceeded.Load() || applyOutcomeUnknown.Load() {
			d.SetId(resourceId)
			if readErr := resourceAliCloudEcsAutoSnapshotPolicyAttachmentReadWithContext(opCtx, d, meta); readErr == nil {
				return nil
			}
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ecs_auto_snapshot_policy_attachment", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(resourceId)
	return resourceAliCloudEcsAutoSnapshotPolicyAttachmentReadWithContext(opCtx, d, meta)
}

func resourceAliCloudEcsAutoSnapshotPolicyAttachmentRead(d *schema.ResourceData, meta interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
	defer cancel()
	return resourceAliCloudEcsAutoSnapshotPolicyAttachmentReadWithContext(ctx, d, meta)
}

func resourceAliCloudEcsAutoSnapshotPolicyAttachmentReadWithContext(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	ecsServiceV2 := ServiceV2{client}

	var objectRaw map[string]interface{}
	var err error
	if d.IsNewResource() {
		deadline, _ := ctx.Deadline()
		visibilityDelay := ecsAutoSnapshotPolicyAttachmentVisibilityDelay
		if time.Until(deadline) <= visibilityDelay {
			// Do not let the initial delay consume the last read opportunity after a successful Apply.
			visibilityDelay = 0
		}
		stateConf := helper.BuildStateConf([]string{"pending"}, []string{"available"}, time.Until(deadline), visibilityDelay, func() (interface{}, string, error) {
			object, err := ecsServiceV2.describeEcsAutoSnapshotPolicyAttachment(ctx, d.Id())
			if err != nil {
				if ecsAutoSnapshotPolicyAttachmentIsNotFound(err) {
					return map[string]interface{}{}, "pending", nil
				}
				return nil, "", err
			}
			return object, "available", nil
		})
		stateConf.MinTimeout = ecsAutoSnapshotPolicyAttachmentVisibilityDelay
		stateConf.PollInterval = ecsAutoSnapshotPolicyAttachmentVisibilityPollInterval
		var raw interface{}
		raw, err = stateConf.WaitForStateContext(ctx)
		if err == nil {
			objectRaw = raw.(map[string]interface{})
		}
	} else {
		objectRaw, err = ecsServiceV2.describeEcsAutoSnapshotPolicyAttachment(ctx, d.Id())
	}
	if err != nil {
		if !d.IsNewResource() && ecsAutoSnapshotPolicyAttachmentIsNotFound(err) {
			log.Printf("[DEBUG] Resource alicloud_ecs_auto_snapshot_policy_attachment DescribeEcsAutoSnapshotPolicyAttachment Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("region_id", objectRaw["RegionId"])
	d.Set("auto_snapshot_policy_id", objectRaw["AutoSnapshotPolicyId"])
	d.Set("disk_id", objectRaw["DiskId"])
	return nil
}

func resourceAliCloudEcsAutoSnapshotPolicyAttachmentDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutDelete))
	defer cancel()

	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return err
	}
	policyID, diskID := parts[0], parts[1]
	if !ecsAutoSnapshotPolicyAttachmentIdentityComponentValid(policyID) || !ecsAutoSnapshotPolicyAttachmentIdentityComponentValid(diskID) {
		return errs.WrapError(fmt.Errorf("Invalid Resource Id %s. Expected non-empty autoSnapshotPolicyId and diskId separated by ':'", d.Id()))
	}
	action := "CancelAutoSnapshotPolicy"
	request := make(map[string]interface{})
	query := make(map[string]interface{})
	request["autoSnapshotPolicyId"] = policyID
	request["diskIds"] = convert.ConvertListToJsonString([]interface{}{diskID})
	request["regionId"] = client.RegionId

	// WithExtraCodes retains the API retry declaration for compatibility checks; the predicate restricts it to exact structured codes.
	policy := ecsAutoSnapshotPolicyAttachmentWritePolicy().WithExtraCodes("InvalidOperation.Conflict")
	policy.ExtraRetryable = func(err error) bool {
		return ecsAutoSnapshotPolicyAttachmentHasErrorCode(err, "InvalidOperation.Conflict")
	}
	opDeadline, _ := opCtx.Deadline()
	response, err := helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(opDeadline)), policy, func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(opCtx, "Ecs", "2014-05-26", action, query, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if ecsAutoSnapshotPolicyAttachmentIsNotFound(err) || ecsAutoSnapshotPolicyAttachmentHasErrorCode(err, "InvalidAutoSnapshotPolicyId.NotFound", "InvalidDiskId.NotFound", "InvalidOperation.SnapshotPolicyHasDeleted") {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}
