// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package oss

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceAliCloudOssBucketPolicy() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudOssBucketPolicyCreate,
		Read:   resourceAliCloudOssBucketPolicyRead,
		Update: resourceAliCloudOssBucketPolicyUpdate,
		Delete: resourceAliCloudOssBucketPolicyDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"bucket": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"policy": {
				Type:     schema.TypeString,
				Required: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					equal, _ := helper.CompareJsonTemplateAreEquivalent(old, new)
					return equal
				},
			},
		},
	}
}

func resourceAliCloudOssBucketPolicyCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*connectivity.AliyunClient)

	action := fmt.Sprintf("/?policy")
	var request string
	var response map[string]interface{}
	query := make(map[string]*string)
	body := ""
	hostMap := make(map[string]*string)
	var err error
	request = ""
	hostMap["bucket"] = helper.StringPointer(d.Get("bucket").(string))

	request = d.Get("policy").(string)
	body = request
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.Do("Oss", helper.JsonXmlParam("PUT", "2019-05-17", "PutBucketPolicy", action), query, body, nil, hostMap, false)
		if err != nil {
			if needOssBucketConfigRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_oss_bucket_policy", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(*hostMap["bucket"]))

	return resourceAliCloudOssBucketPolicyRead(d, meta)
}

// errStaleBucketPolicy marks a post-write read-back that still returns the
// previous policy content: a stale OSS data center answers 200 with the old
// policy instead of 404, so the read must retry on content mismatch too.
var errStaleBucketPolicy = errors.New("stale bucket policy: read-back still differs from the written policy")

func resourceAliCloudOssBucketPolicyRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	ossServiceV2 := OssServiceV2{client}

	var objectRaw map[string]interface{}
	if d.IsNewResource() || d.HasChange("policy") {
		// PutBucketPolicy returns success before the policy is readable in
		// every OSS data center, so GetBucketPolicy briefly answers 404
		// NoSuchBucketPolicy; helper.NeedRetry does not classify 404 as
		// transient. On updates a stale data center can instead answer 200
		// with the OLD policy content, which would silently overwrite the
		// just-written policy in state. A read that follows a policy write
		// waits inside the operation timeout for the policy to appear — and,
		// on the update path, to match the written content — instead of
		// failing the create or reverting state.
		timeout := d.Timeout(schema.TimeoutCreate)
		expected := ""
		if !d.IsNewResource() {
			timeout = d.Timeout(schema.TimeoutUpdate)
			expected = d.Get("policy").(string)
		}
		if timeout <= 0 {
			// The extra-retryable 404 maps to an unlimited retry budget, so
			// a non-positive operation timeout must still bound the wait.
			timeout = 30 * time.Second
		}
		err := helper.Retry(context.Background(), timeout,
			helper.DefaultReadPolicy().WithExtraRetryable(func(err error) bool {
				return errs.NotFoundError(err) || errors.Is(err, errStaleBucketPolicy)
			}),
			func() error {
				var err error
				objectRaw, err = ossServiceV2.DescribeOssBucketPolicy(d.Id())
				if err != nil {
					return err
				}
				if expected != "" {
					if equal, _ := helper.CompareJsonTemplateAreEquivalent(convert.ConvertMapToJsonStringIgnoreError(objectRaw), expected); !equal {
						return errStaleBucketPolicy
					}
				}
				return nil
			})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "GetBucketPolicy", errs.ProviderERROR)
		}
	} else {
		var err error
		objectRaw, err = ossServiceV2.DescribeOssBucketPolicy(d.Id())
		if err != nil {
			if errs.NotFoundError(err) {
				log.Printf("[DEBUG] Resource alicloud_oss_bucket_policy DescribeOssBucketPolicy Failed!!! %s", err)
				d.SetId("")
				return nil
			}
			return errs.WrapError(err)
		}
	}

	d.Set("policy", convert.ConvertMapToJsonStringIgnoreError(objectRaw))
	d.Set("bucket", d.Id())

	return nil
}

func resourceAliCloudOssBucketPolicyUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	var request string
	var response map[string]interface{}
	var query map[string]*string
	var body string
	update := false
	action := fmt.Sprintf("/?policy")
	var err error
	request = ""
	query = make(map[string]*string)
	body = ""
	hostMap := make(map[string]*string)
	hostMap["bucket"] = helper.StringPointer(d.Id())
	if d.HasChange("policy") {
		update = true
	}
	request = d.Get("policy").(string)
	body = request
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.Do("Oss", helper.JsonXmlParam("PUT", "2019-05-17", "PutBucketPolicy", action), query, body, nil, hostMap, false)
			if err != nil {
				if needOssBucketConfigRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return resourceAliCloudOssBucketPolicyRead(d, meta)
}

func resourceAliCloudOssBucketPolicyDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*connectivity.AliyunClient)
	action := fmt.Sprintf("/?policy")
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	body := make(map[string]interface{})
	hostMap := make(map[string]*string)
	var err error
	request = make(map[string]interface{})
	hostMap["bucket"] = helper.StringPointer(d.Id())

	body = request
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.Do("Oss", helper.JsonXmlParam("DELETE", "2019-05-17", "DeleteBucketPolicy", action), query, body, nil, hostMap, false)
		if err != nil {
			if needOssBucketConfigRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}
