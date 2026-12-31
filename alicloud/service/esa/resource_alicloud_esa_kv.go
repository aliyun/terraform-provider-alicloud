// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package esa

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const (
	esaKvDefaultReadTimeout = 5 * time.Minute
	esaKvTailReadBudget     = 1 * time.Minute
)

var (
	esaKvReadPolicy  = helper.DefaultReadPolicy().WithExtraCodes("TooManyRequests", "TooQuickRequests")
	esaKvWritePolicy = helper.DefaultWritePolicy().WithExtraCodes("TooManyRequests", "TooQuickRequests")
)

func esaKvWriteDeadlines(deadline time.Time, timeout time.Duration, writes int) []time.Time {
	if writes <= 0 {
		return nil
	}
	reserve := esaKvTailReadBudget
	if half := timeout / 2; reserve > half {
		reserve = half
	}
	writeTotal := timeout - reserve
	if writeTotal <= 0 {
		writeTotal = timeout
	}
	per := writeTotal / time.Duration(writes)
	start := deadline.Add(-timeout)
	deadlines := make([]time.Time, writes)
	for i := range deadlines {
		deadlines[i] = start.Add(per * time.Duration(i+1))
	}
	deadlines[writes-1] = start.Add(writeTotal)
	return deadlines
}

func esaKvRetry(ctx context.Context, timeout time.Duration, policy helper.RetryPolicy, call func(context.Context) (map[string]interface{}, error)) (map[string]interface{}, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if timeout <= 0 {
		if deadline, ok := ctx.Deadline(); ok {
			timeout = time.Until(deadline)
		} else {
			timeout = esaKvDefaultReadTimeout
		}
	}
	attemptCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var lastErrMu sync.Mutex
	var lastErr error
	response, err := helper.RetryWithPolicy(attemptCtx, timeout, policy, func() (map[string]interface{}, error) {
		if err := attemptCtx.Err(); err != nil {
			return nil, err
		}
		resp, callErr := call(attemptCtx)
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

func resourceAliCloudEsaKv() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudEsaKvCreate,
		Read:   resourceAliCloudEsaKvRead,
		Update: resourceAliCloudEsaKvUpdate,
		Delete: resourceAliCloudEsaKvDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"expiration": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"expiration_ttl": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"isbase": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"key": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"namespace": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"url": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"value": {
				Type:      schema.TypeString,
				Optional:  true,
				Computed:  true,
				Sensitive: true,
			},
		},
	}
}

func resourceAliCloudEsaKvCreate(d *schema.ResourceData, meta interface{}) error {
	return esaKvCreateWithTimeout(context.Background(), d, meta, d.Timeout(schema.TimeoutCreate))
}

func esaKvCreateWithTimeout(ctx context.Context, d *schema.ResourceData, meta interface{}, timeout time.Duration) error {
	client := meta.(*client.AliyunClient)
	hasValue, hasURL := esaKvConfiguredContentSources(d)
	if hasValue && hasURL {
		return fmt.Errorf("alicloud_esa_kv: only one of `url,value` can be specified, but both were specified")
	}
	if !hasValue && !hasURL {
		return fmt.Errorf("alicloud_esa_kv: one of `url,value` must be specified")
	}

	opCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	writes := 0
	if hasValue {
		writes++
	}
	if hasURL {
		writes++
	}
	writeDeadlines := esaKvWriteDeadlines(deadline, timeout, writes)
	writeIndex := 0

	if hasValue {
		action := "PutKv"
		query := make(map[string]interface{})
		request := make(map[string]interface{})
		if v, ok := d.GetOk("namespace"); ok {
			request["Namespace"] = v
		}
		if v, ok := d.GetOk("key"); ok {
			request["Key"] = v
		}
		request["RegionId"] = client.RegionId
		if v, ok := d.GetOkExists("expiration_ttl"); ok {
			request["ExpirationTtl"] = v
		}
		if v, ok := d.GetOkExists("expiration"); ok {
			request["Expiration"] = v
		}
		if v, ok := d.GetOkExists("isbase"); ok {
			request["Base64"] = v
		}
		request["Value"] = d.Get("value")
		writeDeadline := writeDeadlines[writeIndex]
		writeIndex++
		writeCtx, writeCancel := context.WithDeadline(opCtx, writeDeadline)
		response, err := esaKvRetry(writeCtx, client.GetRetryTimeout(time.Until(writeDeadline)), esaKvWritePolicy, func(ctx context.Context) (map[string]interface{}, error) {
			return client.RpcPostWithContext(ctx, "ESA", "2024-09-10", action, query, request)
		})
		writeCancel()
		logs.AddDebug(action, redactEsaKvSensitiveValue(response), redactEsaKvSensitiveValue(request))
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_esa_kv", action, errs.AlibabaCloudSdkGoERROR)
		}
		d.SetId(fmt.Sprintf("%v:%v", request["Namespace"], request["Key"]))
	}

	if hasURL {
		action := "PutKvWithHighCapacity"
		query := make(map[string]interface{})
		request := make(map[string]interface{})
		if v, ok := d.GetOk("namespace"); ok {
			request["Namespace"] = v
		}
		if v, ok := d.GetOk("key"); ok {
			request["Key"] = v
		}
		request["RegionId"] = client.RegionId
		request["Url"] = d.Get("url")
		writeDeadline := writeDeadlines[writeIndex]
		writeIndex++
		writeCtx, writeCancel := context.WithDeadline(opCtx, writeDeadline)
		response, err := esaKvRetry(writeCtx, client.GetRetryTimeout(time.Until(writeDeadline)), esaKvWritePolicy, func(ctx context.Context) (map[string]interface{}, error) {
			return client.RpcPostWithContext(ctx, "ESA", "2024-09-10", action, query, request)
		})
		writeCancel()
		logs.AddDebug(action, redactEsaKvSensitiveValue(response), redactEsaKvSensitiveValue(request))
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_esa_kv", action, errs.AlibabaCloudSdkGoERROR)
		}
		d.SetId(fmt.Sprintf("%v:%v", request["Namespace"], request["Key"]))
	}

	return esaKvReadWithDeadline(opCtx, d, meta, deadline)
}

func esaKvConfiguredContentSources(d *schema.ResourceData) (bool, bool) {
	rawConfig := d.GetRawConfig()
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() {
		_, hasValue := d.GetOk("value")
		_, hasURL := d.GetOk("url")
		return hasValue, hasURL
	}
	return !rawConfig.GetAttr("value").IsNull(), !rawConfig.GetAttr("url").IsNull()
}

func redactEsaKvSensitiveValue(value interface{}) interface{} {
	switch typed := value.(type) {
	case map[string]interface{}:
		redacted := make(map[string]interface{}, len(typed))
		for key, child := range typed {
			if strings.EqualFold(key, "Value") {
				redacted[key] = "***"
				continue
			}
			redacted[key] = redactEsaKvSensitiveValue(child)
		}
		return redacted
	case []interface{}:
		redacted := make([]interface{}, len(typed))
		for index, child := range typed {
			redacted[index] = redactEsaKvSensitiveValue(child)
		}
		return redacted
	case []map[string]interface{}:
		redacted := make([]map[string]interface{}, len(typed))
		for index, child := range typed {
			redacted[index] = redactEsaKvSensitiveValue(child).(map[string]interface{})
		}
		return redacted
	default:
		return value
	}
}

func resourceAliCloudEsaKvRead(d *schema.ResourceData, meta interface{}) error {
	opCtx, cancel := context.WithTimeout(context.Background(), esaKvDefaultReadTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	return esaKvReadWithDeadline(opCtx, d, meta, deadline)
}

func esaKvReadWithDeadline(ctx context.Context, d *schema.ResourceData, meta interface{}, deadline time.Time) error {
	client := meta.(*client.AliyunClient)
	esaServiceV2 := EsaServiceV2{client}

	remaining := time.Until(deadline)
	if remaining <= 0 {
		return errs.WrapError(context.DeadlineExceeded)
	}
	timeout := client.GetRetryTimeout(remaining)
	if timeout <= 0 {
		timeout = remaining
	}

	objectRaw, err := esaServiceV2.DescribeEsaKvWithTimeout(ctx, d.Id(), timeout)
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_esa_kv DescribeEsaKv Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("value", objectRaw["Value"])

	parts := strings.SplitN(d.Id(), ":", 2)
	d.Set("namespace", parts[0])
	d.Set("key", parts[1])

	return nil
}

func resourceAliCloudEsaKvUpdate(d *schema.ResourceData, meta interface{}) error {
	return esaKvUpdateWithTimeout(context.Background(), d, meta, d.Timeout(schema.TimeoutUpdate))
}

func esaKvUpdateWithTimeout(ctx context.Context, d *schema.ResourceData, meta interface{}, timeout time.Duration) error {
	client := meta.(*client.AliyunClient)
	opCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	putKvConfigured := !(d.Get("value") == "")
	highCapacityConfigured := !(d.Get("url") == "")
	writes := 0
	if d.HasChange("value") && putKvConfigured {
		writes++
	}
	if highCapacityConfigured {
		writes++
	}
	writeDeadlines := esaKvWriteDeadlines(deadline, timeout, writes)
	writeIndex := 0

	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	d.Partial(true)

	var err error
	enablePutKv := false
	checkValue00 := d.Get("value")
	if !(checkValue00 == "") {
		enablePutKv = true
	}
	parts := strings.SplitN(d.Id(), ":", 2)
	if len(parts) != 2 {
		return errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", d.Id(), 2, len(parts)))
	}
	action := "PutKv"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["Namespace"] = parts[0]
	request["Key"] = parts[1]
	request["RegionId"] = client.RegionId
	if v, ok := d.GetOk("expiration_ttl"); ok {
		request["ExpirationTtl"] = v
	}
	if v, ok := d.GetOk("expiration"); ok {
		request["Expiration"] = v
	}
	if v, ok := d.GetOk("isbase"); ok {
		request["Base64"] = v
	}
	if d.HasChange("value") {
		update = true
	}
	request["Value"] = d.Get("value")
	if update && enablePutKv {
		writeDeadline := writeDeadlines[writeIndex]
		writeIndex++
		writeCtx, writeCancel := context.WithDeadline(opCtx, writeDeadline)
		response, err = esaKvRetry(writeCtx, client.GetRetryTimeout(time.Until(writeDeadline)), esaKvWritePolicy, func(ctx context.Context) (map[string]interface{}, error) {
			return client.RpcPostWithContext(ctx, "ESA", "2024-09-10", action, query, request)
		})
		writeCancel()
		logs.AddDebug(action, redactEsaKvSensitiveValue(response), redactEsaKvSensitiveValue(request))
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	update = false
	enablePutKvWithHighCapacity := false
	checkValue00 = d.Get("url")
	if !(checkValue00 == "") {
		enablePutKvWithHighCapacity = true
	}
	parts = strings.SplitN(d.Id(), ":", 2)
	if len(parts) != 2 {
		return errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", d.Id(), 2, len(parts)))
	}
	action = "PutKvWithHighCapacity"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["Namespace"] = parts[0]
	request["Key"] = parts[1]
	request["RegionId"] = client.RegionId
	request["Url"] = d.Get("url")
	if enablePutKvWithHighCapacity {
		writeDeadline := writeDeadlines[writeIndex]
		writeIndex++
		writeCtx, writeCancel := context.WithDeadline(opCtx, writeDeadline)
		response, err = esaKvRetry(writeCtx, client.GetRetryTimeout(time.Until(writeDeadline)), esaKvWritePolicy, func(ctx context.Context) (map[string]interface{}, error) {
			return client.RpcPostWithContext(ctx, "ESA", "2024-09-10", action, query, request)
		})
		writeCancel()
		logs.AddDebug(action, redactEsaKvSensitiveValue(response), redactEsaKvSensitiveValue(request))
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	d.Partial(false)
	return esaKvReadWithDeadline(opCtx, d, meta, deadline)
}

func resourceAliCloudEsaKvDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	parts := strings.SplitN(d.Id(), ":", 2)
	if len(parts) != 2 {
		return errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", d.Id(), 2, len(parts)))
	}
	action := "DeleteKv"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	query["Namespace"] = parts[0]
	query["Key"] = parts[1]
	query["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcGet("ESA", "2024-09-10", action, query, request)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, redactEsaKvSensitiveValue(response), redactEsaKvSensitiveValue(request))

	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}
