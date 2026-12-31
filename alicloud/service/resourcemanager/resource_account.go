package resourcemanager

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/url"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceAccount() *schema.Resource {
	return &schema.Resource{
		Create: ResourceAccountCreate,
		Read:   ResourceAccountRead,
		Update: ResourceAccountUpdate,
		Delete: ResourceAccountDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"abandonable_check_id": {
				Type:          schema.TypeList,
				Optional:      true,
				ConflictsWith: []string{"abandon_able_check_id"},
				Elem:          &schema.Schema{Type: schema.TypeString},
			},
			"account_name_prefix": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"display_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"folder_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"join_method": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"join_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"modify_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"payer_account_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"resell_account_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"resell", "non_resell"}, false),
			},
			"resource_directory_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"tags": tags.TagsSchema(),
			"type": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"force_delete": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"abandon_able_check_id": {
				Type:       schema.TypeList,
				Optional:   true,
				Deprecated: "Field 'abandon_able_check_id' has been deprecated since provider version 1.248.0. New field 'abandonable_check_id' instead.",
				Elem:       &schema.Schema{Type: schema.TypeString},
			},
		},
	}
}

func ResourceAccountCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateResourceAccount"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request["Tags"] = tagsMap
	}

	if v, ok := d.GetOk("payer_account_id"); ok {
		request["PayerAccountId"] = v
	}
	request["DisplayName"] = d.Get("display_name")
	if v, ok := d.GetOk("resell_account_type"); ok {
		request["ResellAccountType"] = v
	}
	if v, ok := d.GetOk("account_name_prefix"); ok {
		request["AccountNamePrefix"] = v
	}
	if v, ok := d.GetOk("folder_id"); ok {
		request["ParentFolderId"] = v
	}
	displayName, _ := d.Get("display_name").(string)

	// CreateResourceAccount carries no idempotency token, so only pre-execution
	// rejections (throttling and the explicit concurrency conflict code in
	// resourceAccountCreatePolicy) are replayed; 5xx, InternalError, transport
	// errors and timeouts fail without retrying so an account created despite
	// the failure cannot be recreated or masked by a 409 on its display name.
	// The SDK autoRetry is disabled so this policy owns every retry decision.
	policy := resourceAccountCreatePolicy()
	retryTimeout := d.Timeout(schema.TimeoutCreate)
	ctx, cancel := context.WithTimeout(context.Background(), retryTimeout)
	defer cancel()

	// RetryWithPolicy gets its budget as timeout rather than a deadline ctx so
	// that a budget ending during backoff returns the last explicit rejection
	// instead of masking it with the context error; ctx aborts an in-flight
	// request on the same budget.
	response, err = helper.RetryWithPolicy(context.Background(), retryTimeout, policy, func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "ResourceManager", "2020-03-31", action, query, request)
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return resourceAccountCreateError(err, displayName)
	}

	id, err := jsonpath.Get("$.Account.AccountId", response)
	if err != nil || id == nil || fmt.Sprint(id) == "" {
		if err == nil {
			err = fmt.Errorf("CreateResourceAccount response does not contain $.Account.AccountId")
		}
		return errs.WrapErrorf(err, "CreateResourceAccount succeeded but the response has no AccountId: the member account %q may have been created outside Terraform state. Verify it and, if this apply created it, import it with `terraform import alicloud_resource_manager_account.<name> <account_id>`.", displayName)
	}
	d.SetId(fmt.Sprint(id))

	return ResourceAccountUpdate(d, meta)
}

// resourceAccountCreatePolicy is the single retry owner for CreateResourceAccount.
// NonIdempotentWritePolicy replays only pre-execution rejections: throttling and
// the concurrency conflict code below. ConcurrentCallNotSupported was already
// retried by this resource before the retry migration (Resource Manager rejects
// concurrent calls on the directory). 5xx, InternalError, transport errors and
// existence or payer-relationship conflicts are never replayed: an existence
// conflict (for example EntityAlreadyExists.ResourceDirectory.Account) asserts
// that an account or its generated email already exists, so replaying it would
// hammer the service for the whole create budget and hide the guidance to
// verify and import a possibly created account.
func resourceAccountCreatePolicy() helper.RetryPolicy {
	return helper.NonIdempotentWritePolicy().WithExtraCodes("ConcurrentCallNotSupported")
}

// resourceAccountCreateErrorCode returns the exact Alibaba Cloud error code of
// err. errs.IsExpectedErrors matches an expected code against a shorter actual
// code by prefix, so a wide code such as InvalidParameter must not be mistaken
// for a specific conflict code here.
func resourceAccountCreateErrorCode(err error) string {
	for err != nil {
		switch e := err.(type) {
		case *errs.ComplexError:
			err = e.Cause
			continue
		case *tea.SDKError:
			return tea.StringValue(e.Code)
		}
		unwrapper, ok := err.(interface{ Unwrap() error })
		if !ok {
			return ""
		}
		err = unwrapper.Unwrap()
	}
	return ""
}

// resourceAccountCreateError preserves the original CreateResourceAccount
// failure. The API exposes no idempotency token or request-level correlation,
// so an outcome that is not a proven pre-execution rejection must say the
// member account may exist and how to import it; an existing account is never
// adopted by display name.
func resourceAccountCreateError(err error, displayName string) error {
	// A success response whose body could not be decoded proves the request
	// reached the service but not whether it was applied; a transport error
	// (dial, TLS, reset or timeout) proves nothing about the outcome either.
	var urlErr *url.Error
	if errors.Is(err, client.ErrUnreadableResponse) || errors.As(err, &urlErr) {
		return resourceAccountCreateAmbiguousError(err, displayName)
	}
	if errors.Is(err, client.ErrRpcRequestNotSent) {
		return errs.WrapErrorf(err,
			"CreateResourceAccount was not sent, so no member account was created for %q.", displayName)
	}
	switch helper.ClassifyRetryError(err, resourceAccountCreatePolicy().ExtraRetryable) {
	case helper.RetryClassThrottling, helper.RetryClassCustom:
		// A retryable rejection is only returned once the create budget ran out
		// before another request was sent, so nothing was created and the last
		// rejection keeps its request id.
		return errs.WrapErrorf(err,
			"CreateResourceAccount was rejected and the create timeout expired before it could be retried, so no member account was created for %q.", displayName)
	case helper.RetryClassServer5xx, helper.RetryClassTransientInfra:
		return resourceAccountCreateAmbiguousError(err, displayName)
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		// The attempt in flight when the budget ended may have reached the
		// service before it was abandoned.
		return resourceAccountCreateAmbiguousError(err, displayName)
	}
	switch resourceAccountCreateErrorCode(err) {
	case "InvalidParameter.Account.DisplayName.AlreadyUsed":
		return errs.WrapErrorf(err,
			"Display name %q is already used in the resource directory. CreateResourceAccount is not retried and the provider does not adopt an existing account by display name: verify the account id and import it with `terraform import alicloud_resource_manager_account.<name> <account_id>`, or use another display_name.",
			displayName)
	case "EntityAlreadyExists.ResourceDirectory.Account":
		return errs.WrapErrorf(err,
			"A member account or the email generated for this request already exists in the resource directory. CreateResourceAccount is not retried and the provider does not adopt an existing account by name: verify the account for display name %q and import it with `terraform import alicloud_resource_manager_account.<name> <account_id>`, or change account_name_prefix.",
			displayName)
	}
	return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_resource_manager_account", "CreateResourceAccount", errs.AlibabaCloudSdkGoERROR)
}

func resourceAccountCreateAmbiguousError(err error, displayName string) error {
	return errs.WrapErrorf(err,
		"CreateResourceAccount ended ambiguously: member account %q may have been created. Verify it in the resource directory and, if this apply created it, import it with `terraform import alicloud_resource_manager_account.<name> <account_id>`.",
		displayName)
}

func ResourceAccountRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	resourceManagerServiceV2 := ResourceManagerServiceV2{client}

	objectRaw, err := resourceManagerServiceV2.DescribeResourceManagerAccount(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_resource_manager_account DescribeResourceManagerAccount Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("display_name", objectRaw["DisplayName"])
	d.Set("folder_id", objectRaw["FolderId"])
	d.Set("join_method", objectRaw["JoinMethod"])
	d.Set("join_time", objectRaw["JoinTime"])
	d.Set("modify_time", objectRaw["ModifyTime"])
	d.Set("resource_directory_id", objectRaw["ResourceDirectoryId"])
	d.Set("status", objectRaw["Status"])
	d.Set("type", objectRaw["Type"])

	resourcemanagerService := ResourcemanagerService{client}
	getPayerForAccountObject, err := resourcemanagerService.GetPayerForAccount(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("payer_account_id", getPayerForAccountObject["PayerAccountId"])

	listTagResourcesObject, err := resourcemanagerService.ListTagResources(d.Id(), "Account")
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("tags", tags.TagsToMap(listTagResourcesObject))

	return nil
}

func ResourceAccountUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	d.Partial(true)

	var err error
	action := "MoveAccount"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["AccountId"] = d.Id()

	if !d.IsNewResource() && d.HasChange("folder_id") {
		update = true
	}
	request["DestinationFolderId"] = d.Get("folder_id")
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("ResourceManager", "2020-03-31", action, query, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"ConcurrentCallNotSupported"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	update = false
	action = "UpdateAccount"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["AccountId"] = d.Id()

	if d.HasChange("type") {
		update = true
		request["NewAccountType"] = d.Get("type")
	}

	if !d.IsNewResource() && d.HasChange("display_name") {
		update = true
		request["NewDisplayName"] = d.Get("display_name")
	}
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("ResourceManager", "2020-03-31", action, query, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"ConcurrentCallNotSupported"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	update = false
	action = "UpdatePayerForAccount"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["AccountId"] = d.Id()

	if !d.IsNewResource() && d.HasChange("payer_account_id") {
		update = true
	}
	request["PayerAccountId"] = d.Get("payer_account_id")
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("ResourceDirectoryMaster", "2022-04-19", action, query, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"ConcurrentCallNotSupported"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	if d.HasChange("tags") {
		resourceManagerServiceV2 := ResourceManagerServiceV2{client}
		if err := resourceManagerServiceV2.SetResourceTags(d, "Account"); err != nil {
			return errs.WrapError(err)
		}
	}
	d.Partial(false)
	return ResourceAccountRead(d, meta)
}

func ResourceAccountDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	action := "DeleteAccount"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["AccountId"] = d.Id()

	if v, ok := d.GetOk("abandonable_check_id"); ok {
		abandonableCheckIdMapsArray := v.([]interface{})
		abandonableCheckIdMapsJson, err := json.Marshal(abandonableCheckIdMapsArray)
		if err != nil {
			return errs.WrapError(err)
		}
		request["AbandonableCheckId"] = string(abandonableCheckIdMapsJson)
	}

	if v, ok := d.GetOk("abandon_able_check_id"); ok {
		request["AbandonableCheckId"] = convert.ConvertListToJsonString(v.([]interface{}))
	}

	if v, ok := d.GetOkExists("force_delete"); ok && v.(bool) {
		abandonableCheckIds, err := preCheckResourceManagerAccountDelete(d, meta)
		request["AbandonableCheckId"] = convert.ConvertListToJsonString(convert.ConvertListStringToListInterface(abandonableCheckIds))
		if err != nil {
			return errs.WrapError(err)
		}
	}

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("ResourceManager", "2020-03-31", action, query, request, true)

		if err != nil {
			if errs.IsExpectedErrors(err, []string{"ConcurrentCallNotSupported", "NotSupportedOperation.PreCheckingAccount"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"EntityNotExists.ResourceDirectory"}) || errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	resourceManagerServiceV2 := ResourceManagerServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"Success", "Deleting"}, d.Timeout(schema.TimeoutDelete), 5*time.Second, resourceManagerServiceV2.DescribeAsyncResourceManagerAccountStateRefreshFunc(d, response, "$.RdAccountDeletionStatus.Status", []string{"CheckFailed", "DeleteFailed"}))
	if jobDetail, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id(), jobDetail)
	}

	return nil
}

func preCheckResourceManagerAccountDelete(d *schema.ResourceData, meta interface{}) ([]string, error) {
	client := meta.(*client.AliyunClient)
	resourceManagerService := ResourcemanagerService{client}
	var response map[string]interface{}
	action := "CheckAccountDelete"
	request := make(map[string]interface{})
	var err error
	request["AccountId"] = d.Id()
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		response, err = client.RpcPost("ResourceManager", "2020-03-31", action, nil, request, false)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"ConcurrentCallNotSupported"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_resource_manager_account", action, errs.AlibabaCloudSdkGoERROR)
	}

	stateConf := helper.BuildStateConf([]string{}, []string{"PreCheckComplete"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, resourceManagerService.ResourceManagerAccountDeletionCheckTaskStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return nil, errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	object, err := resourceManagerService.DescribeResourceManagerAccountDeletionCheckTask(d.Id())
	abandonAbleCheckIds := make([]string, 0)
	if abandonAbleChecksList, ok := object["AbandonableChecks"].([]interface{}); ok {
		for _, abandonAbleChecks := range abandonAbleChecksList {
			abandonAbleChecksArg := abandonAbleChecks.(map[string]interface{})
			if abandonAbleChecksCheckId, ok := abandonAbleChecksArg["CheckId"]; ok {
				abandonAbleCheckIds = append(abandonAbleCheckIds, fmt.Sprint(abandonAbleChecksCheckId))
			}
		}
	}
	return abandonAbleCheckIds, nil
}
