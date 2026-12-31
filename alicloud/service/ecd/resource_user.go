package ecd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func ResourceUser() *schema.Resource {
	return &schema.Resource{
		Create: resourceUserCreate,
		Read:   resourceUserRead,
		Update: resourceUserUpdate,
		Delete: resourceUserDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Schema: map[string]*schema.Schema{
			"auto_lock_time": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"business_channel": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"email": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"end_user_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"group_id_list": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"is_local_admin": {
				Type:     schema.TypeBool,
				Optional: true,
				ForceNew: true,
			},
			"logout_session": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"org_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"owner_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"CreateFromManager", "Normal"}, false),
			},
			"password": {
				Type:      schema.TypeString,
				Optional:  true,
				ForceNew:  true,
				Sensitive: true,
			},
			"password_expire_days": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validation.IntBetween(30, 365),
			},
			"phone": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"real_nick_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"remark": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"Unlocked", "Locked"}, false),
			},
			"user_password": {
				Type:      schema.TypeString,
				Optional:  true,
				ForceNew:  true,
				Sensitive: true,
			},
		},
	}
}

// Map ECD's HTTP 400 INTERNAL_ERROR to the bounded generic-5xx retry class.
type ecdUserRetryableInternalError struct{ err error }

func (e ecdUserRetryableInternalError) Error() string       { return e.err.Error() }
func (e ecdUserRetryableInternalError) Unwrap() error       { return e.err }
func (e ecdUserRetryableInternalError) HTTPStatusCode() int { return 500 }

type ecdUserNonRetryableCreateError struct{ err error }

// Keep recovery causes as text so their retry classification cannot replay Create.
func (e ecdUserNonRetryableCreateError) Error() string       { return e.err.Error() }
func (e ecdUserNonRetryableCreateError) HTTPStatusCode() int { return 400 }

func ecdUserHasExactInternalErrorCode(err error) bool {
	var sdkErr *tea.SDKError
	return errors.As(err, &sdkErr) && tea.StringValue(sdkErr.Code) == "INTERNAL_ERROR"
}

func resourceUserCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	action := "CreateUsers"
	request := make(map[string]interface{})
	var err error
	endUserId := fmt.Sprint(d.Get("end_user_id"))
	if ecdUserRawConfigHasValue(d, "logout_session") {
		targetStatus, explicit := ecdUserStatusTarget(d)
		if !explicit || targetStatus != "Locked" {
			return fmt.Errorf("configuring logout_session requires an explicit status = \"Locked\" configuration in the same apply; no CreateUsers request was sent")
		}
	}
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutCreate))
	defer cancel()
	businessChannel := fmt.Sprint(d.Get("business_channel"))
	edsUserService := EdsUserService{client}
	if _, err = edsUserService.DescribeEcdUserWithContext(opCtx, endUserId, businessChannel); err == nil {
		return errs.WrapErrorf(fmt.Errorf("ExistedEndUserId: the account already exists and was left unchanged, verify it matches the configuration and import it with `terraform import alicloud_ecd_user.<name> %s`, or use another end_user_id", endUserId), errs.DefaultErrorMsg, "alicloud_ecd_user", action, errs.AlibabaCloudSdkGoERROR)
	} else if !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}

	requestUsers := make(map[string]interface{})
	requestUsersMap := make([]interface{}, 0)

	requestUsers["Email"] = d.Get("email")
	requestUsers["EndUserId"] = d.Get("end_user_id")
	if v, ok := d.GetOk("phone"); ok {
		requestUsers["Phone"] = v
	}
	if v, ok := d.GetOk("user_password"); ok {
		requestUsers["Password"] = v
	}
	if v, ok := d.GetOk("owner_type"); ok {
		requestUsers["OwnerType"] = v
	}
	if v, ok := d.GetOk("org_id"); ok {
		requestUsers["OrgId"] = v
	}
	if v, ok := d.GetOk("real_nick_name"); ok {
		requestUsers["RealNickName"] = v
	}
	if v, ok := d.GetOk("remark"); ok {
		requestUsers["Remark"] = v
	}
	if v, ok := d.GetOk("group_id_list"); ok {
		requestUsers["GroupIdList"] = expandEcdUserGroupIdList(v)
	}

	requestUsersMap = append(requestUsersMap, requestUsers)
	request["Users"] = requestUsersMap
	if v, ok := d.GetOk("business_channel"); ok {
		request["BusinessChannel"] = v
	}
	if v, ok := d.GetOk("password"); ok {
		request["Password"] = v
	}
	if v, ok := d.GetOkExists("is_local_admin"); ok {
		request["IsLocalAdmin"] = v
	}
	if v, ok := d.GetOk("auto_lock_time"); ok {
		request["AutoLockTime"] = v
	}
	if v, ok := d.GetOk("password_expire_days"); ok {
		request["PasswordExpireDays"] = strconv.Itoa(v.(int))
	}
	// Non-throttling transient replays first pass through Describe recovery; transport, INTERNAL_ERROR and 5xx retries are capped at one.
	policy := helper.NonIdempotentWritePolicy()
	policy.MaxTransientInfraRetries = 1
	policy.MaxServer5xxRetries = 1
	response, err = helper.RetryWithPolicy(opCtx, 0, policy, func() (map[string]interface{}, error) {
		createResponse, createErr := client.RpcPostWithContext(opCtx, "eds-user", "2021-03-08", action, nil, request)
		if createErr == nil {
			return createResponse, nil
		}
		if errs.IsExpectedErrors(createErr, []string{"Throttling"}) {
			return nil, createErr
		}
		if object, describeErr := edsUserService.DescribeEcdUserWithContext(opCtx, endUserId, businessChannel); describeErr == nil {
			if ownershipErr := ecdUserCreateOwnershipMismatch(d, object); ownershipErr != nil {
				return nil, ecdUserNonRetryableCreateError{err: fmt.Errorf("CreateUsers returned %w and DescribeUsers found account %s, but ownership verification failed: %w; the account was left unchanged and out of Terraform state, verify its owner and configuration and import it with `terraform import alicloud_ecd_user.<name> %s`, or remove it after confirming its owner", createErr, endUserId, ownershipErr, endUserId)}
			}
			return nil, ecdUserNonRetryableCreateError{err: fmt.Errorf("CreateUsers returned %w and DescribeUsers found account %s; the account was left unchanged and out of Terraform state, verify its configuration and import it with `terraform import alicloud_ecd_user.<name> %s`", createErr, endUserId, endUserId)}
		} else if !errs.NotFoundError(describeErr) {
			return nil, ecdUserNonRetryableCreateError{err: fmt.Errorf("CreateUsers returned %w; recovery DescribeUsers failed: %w; the Create result is unknown and no further Create was sent, check the account before retrying; if it appears, verify its ownership and configuration and import it with `terraform import alicloud_ecd_user.<name> %s`", createErr, describeErr, endUserId)}
		}
		if ecdUserHasExactInternalErrorCode(createErr) {
			return nil, ecdUserRetryableInternalError{err: createErr}
		}
		if helper.ClassifyRetryError(createErr, nil) != helper.RetryClassNonRetryable {
			return nil, createErr
		}
		return nil, ecdUserNonRetryableCreateError{err: fmt.Errorf("CreateUsers returned %w and the recovery DescribeUsers did not find account %s; the Create result is unknown and no further Create was sent, check the account again before retrying; if it appears, verify its ownership and configuration and import it with `terraform import alicloud_ecd_user.<name> %s`", createErr, endUserId, endUserId)}
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ecd_user", action, errs.AlibabaCloudSdkGoERROR)
	}
	if createResult, ok := response["CreateResult"].(map[string]interface{}); ok {
		if failedUsers, ok := createResult["FailedUsers"].([]interface{}); ok {
			for _, item := range failedUsers {
				failed, ok := item.(map[string]interface{})
				if !ok {
					continue
				}
				if failedUserId, ok := failed["EndUserId"]; ok && fmt.Sprint(failedUserId) == fmt.Sprint(requestUsers["EndUserId"]) {
					if fmt.Sprint(failed["ErrorCode"]) == "ExistedEndUserId" {
						if object, describeErr := edsUserService.DescribeEcdUserWithContext(opCtx, endUserId, businessChannel); describeErr == nil {
							if ownershipErr := ecdUserCreateOwnershipMismatch(d, object); ownershipErr == nil {
								return errs.WrapErrorf(fmt.Errorf("%v: %v; the account already exists and was left unchanged and out of Terraform state, verify it matches the configuration and import it with `terraform import alicloud_ecd_user.<name> %s`, or use another end_user_id", failed["ErrorCode"], failed["ErrorMessage"], endUserId), errs.DefaultErrorMsg, "alicloud_ecd_user", action, errs.AlibabaCloudSdkGoERROR)
							} else {
								return errs.WrapErrorf(fmt.Errorf("%v: %v; ownership verification failed: %v; the account was left unchanged and out of Terraform state, verify its owner and configuration and import it with `terraform import alicloud_ecd_user.<name> %s`, or use another end_user_id", failed["ErrorCode"], failed["ErrorMessage"], ownershipErr, endUserId), errs.DefaultErrorMsg, "alicloud_ecd_user", action, errs.AlibabaCloudSdkGoERROR)
							}
						} else if !errs.NotFoundError(describeErr) {
							return errs.WrapErrorf(fmt.Errorf("%v: %v; recovery DescribeUsers failed: %w; the Create result is unknown and no further Create was sent, check the account before retrying; if it appears, verify its ownership and configuration and import it with `terraform import alicloud_ecd_user.<name> %s`", failed["ErrorCode"], failed["ErrorMessage"], describeErr, endUserId), errs.DefaultErrorMsg, "alicloud_ecd_user", action, errs.AlibabaCloudSdkGoERROR)
						}
						return errs.WrapErrorf(fmt.Errorf("%v: %v; the account already exists and was left unchanged and out of Terraform state, verify it matches the configuration and import it with `terraform import alicloud_ecd_user.<name> %s`, or use another end_user_id", failed["ErrorCode"], failed["ErrorMessage"], endUserId), errs.DefaultErrorMsg, "alicloud_ecd_user", action, errs.AlibabaCloudSdkGoERROR)
					}
					return errs.WrapErrorf(fmt.Errorf("%v: %v", failed["ErrorCode"], failed["ErrorMessage"]), errs.DefaultErrorMsg, "alicloud_ecd_user", action, errs.AlibabaCloudSdkGoERROR)
				}
			}
		}
	}

	d.SetId(endUserId)

	waitTimeout := d.Timeout(schema.TimeoutCreate)
	if deadline, ok := opCtx.Deadline(); ok {
		waitTimeout = time.Until(deadline)
	}
	stateConf := helper.BuildStateConf([]string{}, []string{"Unlocked", "Locked"}, waitTimeout, 5*time.Second, edsUserService.EcdUserStateRefreshFuncWithContext(opCtx, d.Id(), businessChannel))
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceUserUpdate(d, meta)
}
func ecdUserCreateOwnershipMismatch(d *schema.ResourceData, object map[string]interface{}) error {
	if targetStatus, explicit := ecdUserStatusTarget(d); explicit {
		actualStatus, err := ecdUserRemoteStatus(object)
		if err != nil {
			return fmt.Errorf("status could not be verified: %w", err)
		}
		expectedInitialStatus := targetStatus
		if targetStatus == "Locked" {
			expectedInitialStatus = "Unlocked"
		}
		if actualStatus != expectedInitialStatus {
			return fmt.Errorf("status does not match the configured value")
		}
	}
	for _, check := range []struct {
		name  string
		field string
	}{
		{name: "end_user_id", field: "EndUserId"},
		{name: "email", field: "Email"},
	} {
		if configured := d.Get(check.name); fmt.Sprint(object[check.field]) != fmt.Sprint(configured) {
			return fmt.Errorf("%s does not match the configured value", check.name)
		}
	}
	for _, check := range []struct {
		name  string
		field string
	}{
		{name: "phone", field: "Phone"},
		{name: "owner_type", field: "OwnerType"},
		{name: "org_id", field: "OrgId"},
		{name: "real_nick_name", field: "RealNickName"},
		{name: "remark", field: "Remark"},
	} {
		if !ecdUserRawConfigHasValue(d, check.name) {
			continue
		}
		configured := fmt.Sprint(d.Get(check.name))
		actual, exists := object[check.field]
		if configured == "" && (!exists || actual == nil || actual == "") {
			continue
		}
		if !exists || actual == nil || fmt.Sprint(actual) != configured {
			return fmt.Errorf("%s does not match the configured value", check.name)
		}
	}
	if ecdUserRawConfigHasValue(d, "password_expire_days") {
		configured := d.Get("password_expire_days").(int)
		actual, err := convert.FormatInt(object["PasswordExpireDays"])
		if err != nil {
			return fmt.Errorf("password_expire_days could not be verified: %w", err)
		}
		if actual != configured {
			return fmt.Errorf("password_expire_days does not match the configured value")
		}
	}
	if ecdUserRawConfigHasValue(d, "group_id_list") {
		expected := expandEcdUserGroupIdList(d.Get("group_id_list"))
		actual := flattenEcdUserGroupIdList(object["Groups"])
		actualById := make(map[string]struct{}, len(actual))
		for _, groupId := range actual {
			actualById[groupId] = struct{}{}
		}
		matched := len(expected) == len(actual)
		for _, groupId := range expected {
			if _, ok := actualById[groupId]; !ok {
				matched = false
			}
		}
		if !matched {
			return fmt.Errorf("group_id_list does not match the configured set")
		}
	}
	return nil
}

func ecdUserRemoteStatus(object map[string]interface{}) (string, error) {
	rawStatus, ok := object["Status"]
	if !ok || rawStatus == nil {
		return "", fmt.Errorf("DescribeUsers omitted Status for user %s; refusing to assume it is unlocked", object["EndUserId"])
	}
	unsupported := func() (string, error) {
		return "", fmt.Errorf("DescribeUsers returned unsupported Status %#v for user %s", rawStatus, object["EndUserId"])
	}
	var actualStatus int64
	switch value := rawStatus.(type) {
	case string:
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return unsupported()
		}
		actualStatus = parsed
	case json.Number:
		parsed, err := strconv.ParseInt(value.String(), 10, 64)
		if err != nil {
			return unsupported()
		}
		actualStatus = parsed
	case int:
		actualStatus = int64(value)
	case int32:
		actualStatus = int64(value)
	case int64:
		actualStatus = value
	case float32:
		if value == 0 {
			return "Unlocked", nil
		}
		if value == 9 {
			return "Locked", nil
		}
		return unsupported()
	case float64:
		if value == 0 {
			return "Unlocked", nil
		}
		if value == 9 {
			return "Locked", nil
		}
		return unsupported()
	default:
		return unsupported()
	}
	if actualStatus == 0 {
		return "Unlocked", nil
	}
	if actualStatus == 9 {
		return "Locked", nil
	}
	return unsupported()
}

func resourceUserRead(d *schema.ResourceData, meta interface{}) error {
	return resourceUserReadWithDescribe(d, meta, nil)
}

func resourceUserReadWithContext(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	return resourceUserReadWithDescribe(d, meta, ctx)
}

func resourceUserReadWithDescribe(d *schema.ResourceData, meta interface{}, ctx context.Context) error {
	client := meta.(*client.AliyunClient)
	businessChannel := fmt.Sprint(d.Get("business_channel"))
	edsUserService := EdsUserService{client}
	var object map[string]interface{}
	var err error
	if ctx == nil {
		object, err = edsUserService.DescribeEcdUser(d.Id(), businessChannel)
	} else {
		object, err = edsUserService.DescribeEcdUserWithContext(ctx, d.Id(), businessChannel)
	}
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_ecd_user edsUserService.DescribeEcdUser Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("end_user_id", d.Id())
	d.Set("email", object["Email"])
	d.Set("phone", object["Phone"])
	remoteStatus, err := ecdUserRemoteStatus(object)
	if err != nil {
		return err
	}
	d.Set("status", remoteStatus)
	rawConfig := d.GetRawConfig()
	if rawConfig != cty.NilVal && !rawConfig.IsNull() && rawConfig.IsKnown() && rawConfig.Type().IsObjectType() && !ecdUserRawConfigHasValue(d, "business_channel") {
		d.Set("business_channel", nil)
	}
	d.Set("owner_type", object["OwnerType"])
	d.Set("org_id", object["OrgId"])
	d.Set("real_nick_name", object["RealNickName"])
	d.Set("remark", object["Remark"])
	if v, ok := object["PasswordExpireDays"]; ok && v != nil {
		if days, formatErr := convert.FormatInt(v); formatErr == nil {
			d.Set("password_expire_days", days)
		} else if _, had := d.GetOk("password_expire_days"); had {
			d.Set("password_expire_days", nil)
		}
	} else if _, had := d.GetOk("password_expire_days"); had {
		d.Set("password_expire_days", nil)
	}
	// group_id_list is Optional+Computed: always persist the remote value,
	// including an empty set, so an imported state has no pending change.
	groupIds := flattenEcdUserGroupIdList(object["Groups"])
	if groupIds == nil {
		groupIds = []string{}
	}
	d.Set("group_id_list", groupIds)
	return nil
}
func resourceUserUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	businessChannel := fmt.Sprint(d.Get("business_channel"))
	edsUserService := EdsUserService{client}
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutUpdate))
	defer cancel()
	d.Partial(true)

	autoLockChanged := !d.IsNewResource() && d.HasChange("auto_lock_time")
	businessChannelChanged := !d.IsNewResource() && d.HasChange("business_channel")
	targetStatus, statusChanged := ecdUserStatusTarget(d)

	// Validate every precondition before issuing any remote write so a rejected
	// update never leaves a partial remote change behind.
	if autoLockChanged {
		if _, ok := d.GetOk("auto_lock_time"); !ok {
			return fmt.Errorf("removing auto_lock_time is not supported by the eds-user API; set a new value or recreate the user")
		}
		object, err := edsUserService.DescribeEcdUserWithContext(opCtx, d.Id(), businessChannel)
		if err != nil {
			return errs.WrapError(err)
		}
		remoteStatus, err := ecdUserRemoteStatus(object)
		if err != nil {
			return err
		}
		if remoteStatus == "Locked" && !(statusChanged && targetStatus == "Unlocked") {
			return fmt.Errorf("changing auto_lock_time of a locked account is not supported: the eds-user API only accepts AutoLockTime through UnlockUsers and cannot guarantee re-locking afterwards; set status to \"Unlocked\" first or recreate the user")
		}
	}

	logoutSessionNeedsWrite := (d.IsNewResource() && ecdUserLogoutSessionConfigured(d)) || (!d.IsNewResource() && d.HasChange("logout_session"))
	if logoutSessionNeedsWrite && !(statusChanged && targetStatus == "Locked") {
		return fmt.Errorf("changing logout_session requires an explicit status = \"Locked\" configuration in the same apply; no LockUsers request was sent")
	}

	if !d.IsNewResource() && d.HasChange("group_id_list") {
		oldRaw, newRaw := d.GetChange("group_id_list")
		oldSet, oldOK := oldRaw.(*schema.Set)
		newSet, newOK := newRaw.(*schema.Set)
		if oldOK && newOK {
			for _, item := range newSet.Difference(oldSet).List() {
				request := map[string]interface{}{
					"GroupId":    fmt.Sprint(item),
					"EndUserIds": []string{d.Id()},
				}
				if err := callEcdUserWriteOperation(opCtx, client, d, "UserBatchJoinGroup", request); err != nil {
					return err
				}
			}
			for _, item := range oldSet.Difference(newSet).List() {
				request := map[string]interface{}{
					"GroupId":    fmt.Sprint(item),
					"EndUserIds": []string{d.Id()},
				}
				if err := callEcdUserWriteOperation(opCtx, client, d, "UserBatchQuitGroup", request); err != nil {
					return err
				}
			}
		}
	}

	lockWritten := false
	unlockWritten := false
	// AutoLockTime is only accepted by UnlockUsers. Updating it on a locked
	// account would unlock the account and rely on a later LockUsers call that
	// can fail, so that unsafe path is refused by the pre-flight guard above
	// before any write is issued.
	if autoLockChanged {
		v, _ := d.GetOk("auto_lock_time")
		request := map[string]interface{}{
			"Users":        []string{d.Id()},
			"AutoLockTime": normalizeEcdUserAutoLockTime(fmt.Sprint(v)),
		}
		if err := callEcdUserWriteOperation(opCtx, client, d, "UnlockUsers", request); err != nil {
			return err
		}
		unlockWritten = true
		if statusChanged && targetStatus == "Locked" {
			lockRequest := map[string]interface{}{
				"Users": []string{d.Id()},
			}
			if ecdUserLogoutSessionConfigured(d) {
				lockRequest["LogoutSession"] = d.Get("logout_session")
			}
			if err := callEcdUserWriteOperation(opCtx, client, d, "LockUsers", lockRequest); err != nil {
				return err
			}
			lockWritten = true
		}
	}

	if statusChanged {
		object, err := edsUserService.DescribeEcdUserWithContext(opCtx, d.Id(), businessChannel)
		if err != nil {
			return errs.WrapError(err)
		}
		remoteStatus, err := ecdUserRemoteStatus(object)
		if err != nil {
			return err
		}
		businessChannelNeedsWrite := businessChannelChanged && ((targetStatus == "Unlocked" && !unlockWritten) || (targetStatus == "Locked" && !lockWritten))
		if remoteStatus != targetStatus || (logoutSessionNeedsWrite && targetStatus == "Locked" && !lockWritten) || businessChannelNeedsWrite {
			if targetStatus == "Unlocked" {
				request := map[string]interface{}{
					"Users": []string{d.Id()},
				}
				if v, ok := d.GetOk("auto_lock_time"); ok {
					request["AutoLockTime"] = normalizeEcdUserAutoLockTime(fmt.Sprint(v))
				}
				if err := callEcdUserWriteOperation(opCtx, client, d, "UnlockUsers", request); err != nil {
					return err
				}
				unlockWritten = true
			}
			if targetStatus == "Locked" && !lockWritten {
				request := map[string]interface{}{
					"Users": []string{d.Id()},
				}
				if ecdUserLogoutSessionConfigured(d) {
					request["LogoutSession"] = d.Get("logout_session")
				}
				if err := callEcdUserWriteOperation(opCtx, client, d, "LockUsers", request); err != nil {
					return err
				}
				lockWritten = true
			}
		}
	}

	if businessChannelChanged && !autoLockChanged && !statusChanged {
		object, err := edsUserService.DescribeEcdUserWithContext(opCtx, d.Id(), businessChannel)
		if err != nil {
			return errs.WrapError(err)
		}
		remoteStatus, err := ecdUserRemoteStatus(object)
		if err != nil {
			return err
		}
		request := map[string]interface{}{
			"Users": []string{d.Id()},
		}
		if remoteStatus == "Unlocked" {
			if v, ok := d.GetOk("auto_lock_time"); ok {
				request["AutoLockTime"] = normalizeEcdUserAutoLockTime(fmt.Sprint(v))
			}
			if err := callEcdUserWriteOperation(opCtx, client, d, "UnlockUsers", request); err != nil {
				return err
			}
		} else {
			if ecdUserLogoutSessionConfigured(d) {
				request["LogoutSession"] = d.Get("logout_session")
			}
			if err := callEcdUserWriteOperation(opCtx, client, d, "LockUsers", request); err != nil {
				return err
			}
		}
	}

	d.Partial(false)
	return resourceUserReadWithContext(opCtx, d, meta)
}

func ecdUserStatusTarget(d *schema.ResourceData) (string, bool) {
	raw := d.GetRawConfig()
	if raw == cty.NilVal || raw.IsNull() || !raw.IsKnown() || !raw.Type().IsObjectType() || !raw.Type().HasAttribute("status") {
		return "", false
	}
	value := raw.GetAttr("status")
	if !value.IsKnown() || value.IsNull() {
		return "", false
	}
	return value.AsString(), true
}

func ecdUserRawConfigHasValue(d *schema.ResourceData, name string) bool {
	raw := d.GetRawConfig()
	if raw == cty.NilVal || raw.IsNull() || !raw.IsKnown() || !raw.Type().IsObjectType() || !raw.Type().HasAttribute(name) {
		return false
	}
	value := raw.GetAttr(name)
	return value.IsKnown() && !value.IsNull()
}

func ecdUserLogoutSessionConfigured(d *schema.ResourceData) bool {
	return ecdUserRawConfigHasValue(d, "logout_session")
}

func callEcdUserWriteOperation(ctx context.Context, client *client.AliyunClient, d *schema.ResourceData, action string, request map[string]interface{}) error {
	if v, ok := d.GetOk("business_channel"); ok {
		request["BusinessChannel"] = v
	}
	if err := ctx.Err(); err != nil {
		return errs.WrapErrorf(fmt.Errorf("%s was not sent: %w", action, err), errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	response, err := helper.RetryWithPolicy(ctx, 0, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "eds-user", "2021-03-08", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return ecdUserResultFailed(response, action, d.Id())
}

func ecdUserResultFailed(response map[string]interface{}, action, id string) error {
	result, ok := response[action+"Result"].(map[string]interface{})
	if !ok {
		return nil
	}
	failedUsers, ok := result["FailedUsers"].([]interface{})
	if !ok {
		return nil
	}
	for _, item := range failedUsers {
		failed, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if failedUserId, ok := failed["EndUserId"]; ok && fmt.Sprint(failedUserId) == id {
			return errs.WrapErrorf(fmt.Errorf("%v: %v", failed["ErrorCode"], failed["ErrorMessage"]), errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	return nil
}

// UnlockUsers only accepts a date; CreateUsers accepts date and time.
func normalizeEcdUserAutoLockTime(value string) string {
	if idx := strings.Index(value, " "); idx > 0 {
		return value[:idx]
	}
	return value
}

func expandEcdUserGroupIdList(v interface{}) []string {
	groupSet, ok := v.(*schema.Set)
	if !ok {
		return nil
	}
	result := make([]string, 0, groupSet.Len())
	for _, item := range groupSet.List() {
		if item == nil {
			continue
		}
		result = append(result, item.(string))
	}
	return result
}

func flattenEcdUserGroupIdList(v interface{}) []string {
	groups, ok := v.([]interface{})
	if !ok {
		return nil
	}
	result := make([]string, 0, len(groups))
	for _, item := range groups {
		group, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if groupId, ok := group["GroupId"]; ok && groupId != nil {
			result = append(result, fmt.Sprint(groupId))
		}
	}
	return result
}
func resourceUserDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	action := "RemoveUsers"
	var response map[string]interface{}
	var err error
	request := map[string]interface{}{
		"Users": []string{d.Id()},
	}
	if v, ok := d.GetOk("business_channel"); ok {
		request["BusinessChannel"] = v
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("eds-user", "2021-03-08", action, nil, request, false)
		if err != nil {
			if helper.NeedRetry(err) {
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
	return nil
}
func convertEcdUserStatusResponse(source string) string {
	switch source {
	case "0":
		return "Unlocked"
	case "9":
		return "Locked"
	}
	return source
}
func convertEcdUserStatusRequest(source string) string {
	switch source {
	case "Unlocked":
		return "0"
	case "Locked":
		return "9"
	}
	return source
}
