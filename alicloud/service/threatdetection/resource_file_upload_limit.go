// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package threatdetection

import (
	"context"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAliCloudThreatDetectionFileUploadLimit() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudThreatDetectionFileUploadLimitCreate,
		Read:   resourceAliCloudThreatDetectionFileUploadLimitRead,
		Update: resourceAliCloudThreatDetectionFileUploadLimitUpdate,
		Delete: resourceAliCloudThreatDetectionFileUploadLimitDelete,
		Importer: &schema.ResourceImporter{
			StateContext: func(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
				parts := strings.SplitN(d.Id(), ":", 2)
				if len(parts) == 2 {
					if parts[0] == "" {
						return nil, fmt.Errorf("invalid import id %q: missing resource id", d.Id())
					}
					if _, errs := validation.All(validation.StringIsNotEmpty, validators.ValidateNullableIntBetween(1, math.MaxInt64))(parts[1], "resource_directory_account_id"); len(errs) > 0 {
						return nil, fmt.Errorf("invalid import id %q: %v", d.Id(), errs[0])
					}
					d.SetId(parts[0])
					if err := d.Set("resource_directory_account_id", parts[1]); err != nil {
						return nil, err
					}
				}
				return []*schema.ResourceData{d}, nil
			},
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"limit": {
				Type:         schema.TypeInt,
				Required:     true,
				ValidateFunc: validators.IntBetween(100, 10000),
			},
			"resource_directory_account_id": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.All(validation.StringIsNotEmpty, validators.ValidateNullableIntBetween(1, math.MaxInt64)),
			},
		},
	}
}

func resourceAliCloudThreatDetectionFileUploadLimitCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*tfclient.AliyunClient)

	action := "CreateFileUploadLimit"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	request["Limit"] = d.Get("limit")
	resourceDirectoryAccountId, hasResourceDirectoryAccountId, err := threatDetectionFileUploadLimitResourceDirectoryAccountID(d)
	if err != nil {
		return errs.WrapError(err)
	}
	if hasResourceDirectoryAccountId {
		request["ResourceDirectoryAccountId"] = resourceDirectoryAccountId
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Sas", "2018-12-03", action, query, request, true)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_threat_detection_file_upload_limit", action, errs.AlibabaCloudSdkGoERROR)
	}

	accountId, err := meta.(*tfclient.AliyunClient).AccountId()
	d.SetId(fmt.Sprint(accountId))

	return resourceAliCloudThreatDetectionFileUploadLimitRead(d, meta)
}

func threatDetectionFileUploadLimitResourceDirectoryAccountID(d *schema.ResourceData) (int64, bool, error) {
	value, ok := d.GetOk("resource_directory_account_id")
	if !ok {
		return 0, false, nil
	}
	accountId, err := strconv.ParseInt(value.(string), 10, 64)
	if err != nil {
		return 0, false, err
	}
	return accountId, true, nil
}

func resourceAliCloudThreatDetectionFileUploadLimitRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	threatDetectionServiceV2 := ServiceV2{client}

	var objectRaw map[string]interface{}
	var err error
	if resourceDirectoryAccountId, ok := d.GetOk("resource_directory_account_id"); ok {
		objectRaw, err = threatDetectionServiceV2.DescribeThreatDetectionFileUploadLimit(d.Id(), resourceDirectoryAccountId.(string))
	} else {
		objectRaw, err = threatDetectionServiceV2.DescribeThreatDetectionFileUploadLimit(d.Id())
	}
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_threat_detection_file_upload_limit DescribeThreatDetectionFileUploadLimit Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("limit", objectRaw["Limit"])

	return nil
}

func resourceAliCloudThreatDetectionFileUploadLimitUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	action := "UpdateFileUploadLimit"
	var err error
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	if d.HasChange("limit") {
		update = true
	}
	request["Limit"] = d.Get("limit")
	resourceDirectoryAccountId, hasResourceDirectoryAccountId, err := threatDetectionFileUploadLimitResourceDirectoryAccountID(d)
	if err != nil {
		return errs.WrapError(err)
	}
	if hasResourceDirectoryAccountId {
		request["ResourceDirectoryAccountId"] = resourceDirectoryAccountId
	}
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Sas", "2018-12-03", action, query, request, true)

			if err != nil {
				if helper.NeedRetry(err) {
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

	return resourceAliCloudThreatDetectionFileUploadLimitRead(d, meta)
}

func resourceAliCloudThreatDetectionFileUploadLimitDelete(d *schema.ResourceData, meta interface{}) error {
	log.Printf("[WARN] Cannot destroy resource AliCloud Resource File Upload Limit. Terraform will remove this resource from the state file, however resources may remain.")
	return nil
}
