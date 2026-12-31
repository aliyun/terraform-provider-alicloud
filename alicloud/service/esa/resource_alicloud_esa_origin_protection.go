// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package esa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	validators "github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudEsaOriginProtection() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudEsaOriginProtectionCreate,
		Read:   resourceAliCloudEsaOriginProtectionRead,
		Update: resourceAliCloudEsaOriginProtectionUpdate,
		Delete: resourceAliCloudEsaOriginProtectionDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, meta interface{}) error {
			return esaOriginProtectionValidateMutualExclusion(fmt.Sprint(d.Get("auto_confirm_ip_list")), fmt.Sprint(d.Get("origin_converge")))
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Read:   schema.DefaultTimeout(esaOriginProtectionDefaultReadTimeout),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"auto_confirm_ip_list": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"on", "off"}, false),
			},
			"origin_converge": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"on", "off"}, false),
			},
			"site_id": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: esaOriginProtectionValidateSiteID,
			},
		},
	}
}

var (
	// ESA/2024-09-10 OpenAPI documents FunctionArgError and InvalidParameter.Configs
	// as invalid input, while InternalException is the only HTTP 400 code with
	// explicit retry-later semantics ("Failed to call the service. Try again later
	// or contact technical support."). Retry that code on HTTP 400 only when the
	// response message carries the contract wording; every other code, message,
	// status or prefix variant stays terminal or keeps its bounded shared budget.
	esaOriginProtectionTransientRetryCode    = "InternalException"
	esaOriginProtectionTransientRetryMessage = "Try again later"

	// CreateOriginProtection has no idempotency token, so ambiguous 5xx and transport
	// failures are never replayed; only explicit contract transient 400 rejections and
	// throttling retry, and any replay re-reads the remote protection first.
	esaOriginProtectionCreatePolicy = helper.NonIdempotentWritePolicy().WithExtraRetryable(esaOriginProtectionIsTransientRetryCode)
	// SiteId scopes one protection object; uniqueness conflicts and pre-replay reads make bounded retries converge on that object.
	esaOriginProtectionUpdatePolicy = helper.DefaultWritePolicy().WithExtraRetryable(esaOriginProtectionIsTransientRetryCode)
	esaOriginProtectionReadPolicy   = helper.DefaultReadPolicy().WithExtraRetryable(esaOriginProtectionIsTransientRetryCode)
	esaOriginProtectionDeletePolicy = helper.DefaultWritePolicy().WithExtraRetryable(esaOriginProtectionIsTransientRetryCode)
)

const (
	esaOriginProtectionDefaultReadTimeout = 5 * time.Minute
	esaOriginProtectionCreateJoinGrace    = 30 * time.Second
)

func esaOriginProtectionIsTransientRetryCode(err error) bool {
	for err != nil {
		switch e := err.(type) {
		case *tea.SDKError:
			if tea.IntValue(e.StatusCode) != http.StatusBadRequest {
				return false
			}
			if tea.StringValue(e.Code) != esaOriginProtectionTransientRetryCode {
				return false
			}
			return strings.Contains(tea.StringValue(e.Message), esaOriginProtectionTransientRetryMessage)
		case *errs.ComplexError:
			err = e.Cause
		case errs.ComplexError:
			err = e.Cause
		default:
			return false
		}
	}
	return false
}

type esaOriginProtectionCreateResult struct {
	object map[string]interface{}
	err    error
}

func esaOriginProtectionValidateMutualExclusion(autoConfirmIPList, originConverge string) error {
	if autoConfirmIPList == "on" && originConverge == "on" {
		return fmt.Errorf("auto_confirm_ip_list and origin_converge cannot both be on (FunctionArgConflict.OriginProtection)")
	}
	return nil
}

func esaOriginProtectionValidateSiteID(value interface{}, key string) ([]string, []error) {
	id, err := strconv.ParseInt(value.(string), 10, 64)
	if err != nil || id < 1 {
		return nil, []error{fmt.Errorf("%s must be a positive integer (>=1)", key)}
	}
	return nil, nil
}

func resourceAliCloudEsaOriginProtectionCreate(d *schema.ResourceData, meta interface{}) error {
	return esaOriginProtectionCreateWithBudget(d, meta, d.Timeout(schema.TimeoutCreate), esaOriginProtectionCreateJoinGrace, nil, nil)
}

func esaOriginProtectionCreateWithBudget(d *schema.ResourceData, meta interface{}, timeout, joinGrace time.Duration, refreshBarrier func(), retryTimeoutOverride func(time.Duration) time.Duration) error {
	if err := esaOriginProtectionValidateMutualExclusion(fmt.Sprint(d.Get("auto_confirm_ip_list")), fmt.Sprint(d.Get("origin_converge"))); err != nil {
		return err
	}
	client := meta.(*client.AliyunClient)
	opCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	settlementDeadline := deadline.Add(joinGrace)

	action := "CreateOriginProtection"
	var request map[string]interface{}
	var err error
	request = make(map[string]interface{})
	if v, ok := d.GetOk("site_id"); ok {
		request["SiteId"] = v
	}
	if v, ok := d.GetOk("auto_confirm_ip_list"); ok {
		request["AutoConfirmIPList"] = v
	}

	createResults := make(chan esaOriginProtectionCreateResult, 1)
	createOnce := func(ctx context.Context) (map[string]interface{}, error) {
		select {
		case <-createResults:
		default:
		}
		requestCtx, requestCancel := context.WithDeadline(context.WithoutCancel(ctx), settlementDeadline)
		defer requestCancel()
		object, createErr := client.RpcPostWithContext(requestCtx, "ESA", "2024-09-10", action, nil, request)
		logs.AddDebug(action, object, request)
		createResults <- esaOriginProtectionCreateResult{object: object, err: createErr}
		return object, createErr
	}
	readOnce := func(ctx context.Context) (map[string]interface{}, error) {
		query := map[string]interface{}{"SiteId": fmt.Sprint(request["SiteId"])}
		body := make(map[string]interface{})
		object, readErr := client.RpcGetWithContext(ctx, "ESA", "2024-09-10", "GetOriginProtection", query, body)
		logs.AddDebug("GetOriginProtection", object, query)
		return object, readErr
	}
	retryTimeout := client.GetRetryTimeout
	if retryTimeoutOverride != nil {
		retryTimeout = retryTimeoutOverride
	}
	adoptedRemote, _, err := esaOriginProtectionRetryCreate(opCtx, time.Until(deadline), retryTimeout, esaOriginProtectionCreatePolicy, createOnce, readOnce, func(attempts int, createErr error) (map[string]interface{}, error) {
		if attempts == 0 {
			return nil, createErr
		}
		deadlineExceeded := errors.Is(createErr, context.DeadlineExceeded)
		settlementRequired := deadlineExceeded || opCtx.Err() != nil
		if deadlineExceeded {
			result, joinErr, completed := esaOriginProtectionJoinCreate(opCtx, settlementDeadline, createResults)
			if completed {
				if joinErr == nil {
					d.SetId(fmt.Sprint(request["SiteId"]))
					if fmt.Sprint(result["OriginProtection"]) == "on" {
						return result, nil
					}
					return nil, nil
				}
				createErr = joinErr
			}
		}
		recoveryCtx := opCtx
		recoveryTimeout := time.Until(deadline)
		if settlementRequired {
			var recoveryCancel context.CancelFunc
			recoveryCtx, recoveryCancel = context.WithDeadline(context.WithoutCancel(opCtx), settlementDeadline)
			defer recoveryCancel()
			recoveryTimeout = time.Until(settlementDeadline)
		}
		describe := func(ctx context.Context, remaining time.Duration, siteID string) (map[string]interface{}, error) {
			query := map[string]interface{}{"SiteId": siteID}
			request := make(map[string]interface{})
			return helper.RetryWithPolicy(ctx, client.GetRetryTimeout(remaining), esaOriginProtectionReadPolicy, func() (map[string]interface{}, error) {
				return client.RpcGetWithContext(ctx, "ESA", "2024-09-10", "GetOriginProtection", query, request)
			})
		}
		recoveryInterval := time.Second
		if recoveryTimeout > 0 && recoveryTimeout < 2*time.Second {
			recoveryInterval = recoveryTimeout / 2
		}
		return esaOriginProtectionRecoverCreate(recoveryCtx, d, createErr, describe, attempts, recoveryTimeout, recoveryInterval)
	})
	if err != nil {
		return err
	}

	if d.Id() == "" {
		d.SetId(fmt.Sprint(request["SiteId"]))
	}
	if opCtx.Err() != nil {
		settlementCtx, settlementCancel := context.WithDeadline(context.WithoutCancel(opCtx), settlementDeadline)
		defer settlementCancel()
		return resourceAliCloudEsaOriginProtectionUpdateWithAutoConfirm(settlementCtx, d, meta, adoptedRemote, time.Until(settlementDeadline))
	}
	if refreshBarrier != nil {
		refreshBarrier()
	}

	return resourceAliCloudEsaOriginProtectionUpdateWithAutoConfirm(opCtx, d, meta, adoptedRemote, time.Until(deadline))
}

func esaOriginProtectionCreateBaseline(read func() (map[string]interface{}, error)) error {
	object, err := read()
	if err == nil {
		value, ok := object["OriginProtection"]
		if !ok || value == nil {
			return nil
		}
		switch fmt.Sprint(value) {
		case "", "off":
			return nil
		case "on":
			return fmt.Errorf("ConfigConflicts: OriginProtection is already on for this SiteId; import the existing resource instead of creating it")
		default:
			return fmt.Errorf("GetOriginProtection returned unsupported state %q", value)
		}
	}
	if errs.IsExpectedErrors(err, []string{"OriginProtectionNotExist"}) || errs.NotFoundError(err) {
		return nil
	}
	return err
}

func esaOriginProtectionRetryCreate(ctx context.Context, timeout time.Duration, retryTimeout func(time.Duration) time.Duration, policy helper.RetryPolicy, create, read func(context.Context) (map[string]interface{}, error), recover func(int, error) (map[string]interface{}, error)) (map[string]interface{}, int, error) {
	opCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	readWithPolicy := func() (map[string]interface{}, error) {
		return helper.RetryWithPolicy(opCtx, retryTimeout(time.Until(deadline)), esaOriginProtectionReadPolicy, func() (map[string]interface{}, error) {
			return read(opCtx)
		})
	}
	if err := esaOriginProtectionCreateBaseline(readWithPolicy); err != nil {
		return nil, 0, err
	}
	attempts := 0
	result, err := helper.RetryWithPolicy(opCtx, retryTimeout(time.Until(deadline)), policy, func() (map[string]interface{}, error) {
		attempts++
		return esaOriginProtectionCreateAttempt(attempts, func() (map[string]interface{}, error) {
			return create(opCtx)
		}, func() (map[string]interface{}, error) {
			return readWithPolicy()
		})
	})
	if err != nil {
		object, recoveryErr := recover(attempts, err)
		return object, attempts, recoveryErr
	}
	if fmt.Sprint(result["OriginProtection"]) == "on" {
		return result, attempts, nil
	}
	return nil, attempts, nil
}

func esaOriginProtectionJoinCreate(ctx context.Context, deadline time.Time, results <-chan esaOriginProtectionCreateResult) (map[string]interface{}, error, bool) {
	if results == nil {
		return nil, context.DeadlineExceeded, false
	}
	joinCtx, cancel := context.WithDeadline(context.WithoutCancel(ctx), deadline)
	defer cancel()
	select {
	case result := <-results:
		return result.object, result.err, true
	case <-joinCtx.Done():
		return nil, joinCtx.Err(), false
	}
}

func esaOriginProtectionCreateAttempt(attempt int, create, read func() (map[string]interface{}, error)) (map[string]interface{}, error) {
	if attempt > 1 {
		object, err := read()
		if err == nil {
			value, ok := object["OriginProtection"]
			if !ok || value == nil {
				return create()
			}
			switch fmt.Sprint(value) {
			case "on":
				return object, nil
			case "", "off":
			default:
				return nil, fmt.Errorf("GetOriginProtection returned unsupported state %q", value)
			}
		}
		if err != nil && !errs.IsExpectedErrors(err, []string{"OriginProtectionNotExist"}) && !errs.NotFoundError(err) {
			return nil, err
		}
	}
	return create()
}

func esaOriginProtectionRecoverCreate(ctx context.Context, d *schema.ResourceData, createErr error, describe func(context.Context, time.Duration, string) (map[string]interface{}, error), createAttempts int, timeout, interval time.Duration) (map[string]interface{}, error) {
	wrappedCreateErr := func() error {
		return errs.WrapErrorf(createErr, errs.DefaultErrorMsg, "alicloud_esa_origin_protection", "CreateOriginProtection", errs.AlibabaCloudSdkGoERROR)
	}
	duplicateAfterRetry := createAttempts > 1 && errs.IsExpectedErrors(createErr, []string{"ConfigConflicts"})
	unknownResponse := errors.Is(createErr, client.ErrUnreadableResponse)
	if !errors.Is(createErr, context.DeadlineExceeded) && !duplicateAfterRetry && !unknownResponse && helper.ClassifyRetryError(createErr, esaOriginProtectionCreatePolicy.ExtraRetryable) == helper.RetryClassNonRetryable {
		return nil, wrappedCreateErr()
	}

	opCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	siteID := fmt.Sprint(d.Get("site_id"))
	stateConf := helper.BuildStateConf([]string{"notfound", "off"}, []string{"on"}, timeout, interval, func() (interface{}, string, error) {
		object, readErr := describe(opCtx, time.Until(deadline), siteID)
		if readErr != nil {
			if errs.IsExpectedErrors(readErr, []string{"OriginProtectionNotExist"}) || errs.NotFoundError(readErr) {
				return object, "notfound", nil
			}
			return nil, "", readErr
		}
		if fmt.Sprint(object["OriginProtection"]) == "on" {
			return object, "on", nil
		}
		return object, "off", nil
	})
	waitResult, waitErr := stateConf.WaitForStateContext(opCtx)
	if waitErr != nil {
		recoveryErr := fmt.Errorf("%w; GetOriginProtection recovery did not confirm a committed protection: %v", createErr, waitErr)
		return nil, errs.WrapErrorf(recoveryErr, errs.DefaultErrorMsg, "alicloud_esa_origin_protection", "CreateOriginProtection", errs.AlibabaCloudSdkGoERROR)
	}
	d.SetId(siteID)
	object, _ := waitResult.(map[string]interface{})
	return object, nil
}

func esaOriginProtectionSiteIDString(value interface{}) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case json.Number:
		return typed.String()
	default:
		return fmt.Sprint(value)
	}
}

func resourceAliCloudEsaOriginProtectionRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutRead))
	defer cancel()
	deadline, _ := opCtx.Deadline()

	return esaOriginProtectionReadWithDeadline(opCtx, d, client, deadline)
}

func esaOriginProtectionReadWithDeadline(ctx context.Context, d *schema.ResourceData, client *client.AliyunClient, deadline time.Time) error {
	esaServiceV2 := EsaServiceV2{client}

	remaining := time.Until(deadline)
	if remaining <= 0 {
		return errs.WrapError(context.DeadlineExceeded)
	}
	timeout := client.GetRetryTimeout(remaining)
	if timeout <= 0 {
		timeout = remaining
	}

	objectRaw, err := esaServiceV2.DescribeEsaOriginProtectionWithTimeout(ctx, d.Id(), timeout)
	if err != nil {
		if !d.IsNewResource() && (errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"OriginProtectionNotExist"})) {
			log.Printf("[DEBUG] Resource alicloud_esa_origin_protection DescribeEsaOriginProtection Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	if !d.IsNewResource() && esaOriginProtectionAbsentSnapshot(objectRaw) {
		d.SetId("")
		return nil
	}

	d.Set("auto_confirm_ip_list", objectRaw["AutoConfirmIPList"])
	d.Set("origin_converge", objectRaw["OriginConverge"])
	if v, ok := objectRaw["SiteId"]; ok {
		d.Set("site_id", esaOriginProtectionSiteIDString(v))
	}

	d.Set("site_id", d.Id())

	return nil
}

func esaOriginProtectionShouldUpdateAutoConfirm(isNew, hasChange, adopted bool) bool {
	return hasChange && (adopted || !isNew)
}

func esaOriginProtectionFieldConfigured(d *schema.ResourceData, key string) bool {
	rawConfig := d.GetRawConfig()
	if rawConfig != cty.NilVal && rawConfig.IsKnown() && !rawConfig.IsNull() {
		rawType := rawConfig.Type()
		if rawType.IsObjectType() && rawType.HasAttribute(key) {
			value := rawConfig.GetAttr(key)
			return value.IsKnown() && !value.IsNull()
		}
	}
	_, ok := d.GetOk(key)
	return ok
}

func esaOriginProtectionBuildUpdateRequest(d *schema.ResourceData, adoptedRemote map[string]interface{}, originConvergeChanged, includeAutoConfirm bool) map[string]interface{} {
	request := map[string]interface{}{"SiteId": d.Id()}
	originConvergeConfigured := esaOriginProtectionFieldConfigured(d, "origin_converge")
	autoConfirmConfigured := esaOriginProtectionFieldConfigured(d, "auto_confirm_ip_list")
	if originConvergeChanged || originConvergeConfigured || adoptedRemote == nil {
		request["OriginConverge"] = d.Get("origin_converge")
	} else if value, ok := adoptedRemote["OriginConverge"]; ok && value != nil {
		request["OriginConverge"] = value
	}
	if adoptedRemote != nil {
		if includeAutoConfirm || autoConfirmConfigured {
			if v, ok := d.GetOk("auto_confirm_ip_list"); ok {
				request["AutoConfirmIPList"] = v
			} else if adoptedRemote["AutoConfirmIPList"] != nil && fmt.Sprint(adoptedRemote["AutoConfirmIPList"]) != "" {
				request["AutoConfirmIPList"] = adoptedRemote["AutoConfirmIPList"]
			}
		} else if adoptedRemote["AutoConfirmIPList"] != nil && fmt.Sprint(adoptedRemote["AutoConfirmIPList"]) != "" {
			request["AutoConfirmIPList"] = adoptedRemote["AutoConfirmIPList"]
		}
	} else if includeAutoConfirm || autoConfirmConfigured {
		if v, ok := d.GetOk("auto_confirm_ip_list"); ok {
			request["AutoConfirmIPList"] = v
		}
	}
	return request
}

func esaOriginProtectionBuildValidatedUpdateRequest(d *schema.ResourceData, adoptedRemote map[string]interface{}, originConvergeChanged, includeAutoConfirm bool) (map[string]interface{}, error) {
	request := esaOriginProtectionBuildUpdateRequest(d, adoptedRemote, originConvergeChanged, includeAutoConfirm)
	autoConfirmIPList := fmt.Sprint(request["AutoConfirmIPList"])
	if adoptedRemote == nil && !includeAutoConfirm {
		autoConfirmIPList = fmt.Sprint(d.Get("auto_confirm_ip_list"))
	}
	if err := esaOriginProtectionValidateMutualExclusion(autoConfirmIPList, fmt.Sprint(request["OriginConverge"])); err != nil {
		return nil, err
	}
	return request, nil
}

func esaOriginProtectionRetry(ctx context.Context, client *client.AliyunClient, deadline time.Time, policy helper.RetryPolicy, call func(context.Context) (map[string]interface{}, error)) (map[string]interface{}, error) {
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return nil, context.DeadlineExceeded
	}
	timeout := client.GetRetryTimeout(remaining)
	if timeout <= 0 {
		timeout = remaining
	}
	var lastErrMu sync.Mutex
	var lastErr error
	response, err := helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		resp, callErr := call(ctx)
		if callErr != nil {
			lastErrMu.Lock()
			lastErr = callErr
			lastErrMu.Unlock()
		}
		return resp, callErr
	})
	if err != nil && errors.Is(err, context.DeadlineExceeded) {
		lastErrMu.Lock()
		observed := lastErr
		lastErrMu.Unlock()
		if observed != nil {
			err = fmt.Errorf("%w (last API error: %v)", err, observed)
		}
	}
	return response, err
}

func esaOriginProtectionRetryUpdate(ctx context.Context, timeout time.Duration, retryTimeout func(time.Duration) time.Duration, policy helper.RetryPolicy, update func(context.Context) (map[string]interface{}, error)) (map[string]interface{}, error) {
	opCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	var lastErrMu sync.Mutex
	var lastErr error
	response, err := helper.RetryWithPolicy(opCtx, retryTimeout(time.Until(deadline)), policy, func() (map[string]interface{}, error) {
		resp, callErr := update(opCtx)
		if callErr != nil {
			lastErrMu.Lock()
			lastErr = callErr
			lastErrMu.Unlock()
		}
		return resp, callErr
	})
	if err != nil && errors.Is(err, context.DeadlineExceeded) {
		lastErrMu.Lock()
		observed := lastErr
		lastErrMu.Unlock()
		if observed != nil {
			err = fmt.Errorf("%w (last API error: %v)", err, observed)
		}
	}
	return response, err
}

func esaOriginProtectionReadWithContext(ctx context.Context, timeout time.Duration, d *schema.ResourceData, client *client.AliyunClient) error {
	query := map[string]interface{}{"SiteId": d.Id()}
	body := make(map[string]interface{})
	return esaOriginProtectionReadWithRPC(ctx, timeout, client.GetRetryTimeout, d, func(ctx context.Context) (map[string]interface{}, error) {
		return client.RpcGetWithContext(ctx, "ESA", "2024-09-10", "GetOriginProtection", query, body)
	}, nil)
}

func esaOriginProtectionReadObjectWithRPC(ctx context.Context, timeout time.Duration, retryTimeout func(time.Duration) time.Duration, siteID string, read func(context.Context) (map[string]interface{}, error), afterAttempt func(error)) (map[string]interface{}, error) {
	opCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	query := map[string]interface{}{"SiteId": siteID}
	var lastErr error
	var lastErrMu sync.Mutex
	object, err := helper.RetryWithPolicy(opCtx, retryTimeout(time.Until(deadline)), esaOriginProtectionReadPolicy, func() (map[string]interface{}, error) {
		object, err := read(opCtx)
		lastErrMu.Lock()
		lastErr = err
		lastErrMu.Unlock()
		if afterAttempt != nil {
			afterAttempt(err)
		}
		return object, err
	})
	logs.AddDebug("GetOriginProtection", object, query)
	if err != nil {
		lastErrMu.Lock()
		terminalErr := lastErr
		lastErrMu.Unlock()
		if terminalErr != nil && err != terminalErr {
			err = errors.Join(err, terminalErr)
		}
	}
	return object, err
}

func esaOriginProtectionAbsentSnapshot(object map[string]interface{}) bool {
	value, ok := object["OriginProtection"]
	return !ok || value == nil || fmt.Sprint(value) == "" || fmt.Sprint(value) == "off"
}

func esaOriginProtectionReadWithRPC(ctx context.Context, timeout time.Duration, retryTimeout func(time.Duration) time.Duration, d *schema.ResourceData, read func(context.Context) (map[string]interface{}, error), afterAttempt func(error)) error {
	object, err := esaOriginProtectionReadObjectWithRPC(ctx, timeout, retryTimeout, d.Id(), read, afterAttempt)
	if err != nil {
		if !d.IsNewResource() && (errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"OriginProtectionNotExist"})) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	if !d.IsNewResource() && esaOriginProtectionAbsentSnapshot(object) {
		d.SetId("")
		return nil
	}
	d.Set("auto_confirm_ip_list", object["AutoConfirmIPList"])
	d.Set("origin_converge", object["OriginConverge"])
	if v, ok := object["SiteId"]; ok {
		d.Set("site_id", esaOriginProtectionSiteIDString(v))
	}
	d.Set("site_id", d.Id())
	return nil
}

func resourceAliCloudEsaOriginProtectionUpdate(d *schema.ResourceData, meta interface{}) error {
	return resourceAliCloudEsaOriginProtectionUpdateWithAutoConfirm(context.Background(), d, meta, nil, d.Timeout(schema.TimeoutUpdate))
}

func resourceAliCloudEsaOriginProtectionUpdateWithAutoConfirm(ctx context.Context, d *schema.ResourceData, meta interface{}, adoptedRemote map[string]interface{}, timeout time.Duration) error {
	opCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	update := false

	var err error
	action := "UpdateOriginProtection"
	request = make(map[string]interface{})
	request["SiteId"] = d.Id()

	originConvergeChanged := d.HasChange("origin_converge")
	if originConvergeChanged {
		update = true
	}
	autoConfirmChanged := d.HasChange("auto_confirm_ip_list")
	if esaOriginProtectionShouldUpdateAutoConfirm(d.IsNewResource(), autoConfirmChanged, adoptedRemote != nil) {
		update = true
	}
	_, originConvergeConfigured := d.GetOk("origin_converge")
	adoptedOriginConverge, adoptedOriginConvergeOK := adoptedRemote["OriginConverge"]
	createSnapshotNeedsOrigin := update && d.IsNewResource() && !originConvergeConfigured && adoptedRemote != nil && (!adoptedOriginConvergeOK || adoptedOriginConverge == nil || fmt.Sprint(adoptedOriginConverge) == "")
	if (update && !d.IsNewResource() && adoptedRemote == nil) || createSnapshotNeedsOrigin {
		adoptedRemote, err = esaOriginProtectionReadObjectWithRPC(opCtx, time.Until(deadline), client.GetRetryTimeout, d.Id(), func(ctx context.Context) (map[string]interface{}, error) {
			query := map[string]interface{}{"SiteId": d.Id()}
			body := make(map[string]interface{})
			return client.RpcGetWithContext(ctx, "ESA", "2024-09-10", "GetOriginProtection", query, body)
		}, nil)
		if err != nil {
			if !d.IsNewResource() && (errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"OriginProtectionNotExist"})) {
				d.SetId("")
				return nil
			}
			return errs.WrapError(err)
		}
		if esaOriginProtectionAbsentSnapshot(adoptedRemote) {
			if !d.IsNewResource() {
				d.SetId("")
				return nil
			}
			return fmt.Errorf("GetOriginProtection returned an absent protection after creating alicloud_esa_origin_protection")
		}
		if !d.IsNewResource() && fmt.Sprint(adoptedRemote["AutoConfirmIPList"]) == "" {
			return fmt.Errorf("GetOriginProtection returned an empty AutoConfirmIPList while updating alicloud_esa_origin_protection")
		}
	}
	if createSnapshotNeedsOrigin {
		if state := fmt.Sprint(adoptedRemote["OriginProtection"]); state != "on" {
			return fmt.Errorf("GetOriginProtection returned unsupported state %q after creating alicloud_esa_origin_protection", state)
		}
		currentOrigin, ok := adoptedRemote["OriginConverge"]
		if !ok || currentOrigin == nil || fmt.Sprint(currentOrigin) == "" {
			// Create does not accept this field; its verified default is off, so an omitted response value must not fail a committed Create.
			adoptedRemote["OriginConverge"] = "off"
		}
	}
	request, err = esaOriginProtectionBuildValidatedUpdateRequest(d, adoptedRemote, originConvergeChanged && originConvergeConfigured, autoConfirmChanged)
	if err != nil {
		return err
	}
	if update {
		if value, ok := request["OriginConverge"]; !ok || value == nil || fmt.Sprint(value) == "" {
			return fmt.Errorf("origin_converge must not be empty when updating alicloud_esa_origin_protection")
		}
		response, err = esaOriginProtectionRetryUpdate(opCtx, time.Until(deadline), client.GetRetryTimeout, esaOriginProtectionUpdatePolicy, func(ctx context.Context) (map[string]interface{}, error) {
			return client.RpcPostWithContext(ctx, "ESA", "2024-09-10", action, nil, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			if !d.IsNewResource() && (errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"OriginProtectionNotExist"})) {
				d.SetId("")
				return nil
			}
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return esaOriginProtectionReadWithContext(opCtx, time.Until(deadline), d, client)
}

func resourceAliCloudEsaOriginProtectionDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutDelete))
	defer cancel()
	deadline, _ := opCtx.Deadline()

	action := "DeleteOriginProtection"
	query := make(map[string]interface{})
	request := make(map[string]interface{})
	request["SiteId"] = d.Id()

	response, err := esaOriginProtectionRetry(opCtx, client, deadline, esaOriginProtectionDeletePolicy, func(ctx context.Context) (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "ESA", "2024-09-10", action, query, request)
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"OriginProtectionNotExist"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}
