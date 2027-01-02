// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package cloudsso

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	tags "github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudCloudSsoUser() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudCloudSsoUserCreate,
		Read:   resourceAliCloudCloudSsoUserRead,
		Update: resourceAliCloudCloudSsoUserUpdate,
		Delete: resourceAliCloudCloudSsoUserDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, meta interface{}) error {
			if d.Id() != "" && (d.HasChange("directory_id") || d.HasChange("user_name")) {
				// A ForceNew change replaces the user, so the in-place removal and
				// reset-flag guards below do not apply to the new resource.
				return nil
			}
			if err := validatePasswordRemovalDiff(d); err != nil {
				return err
			}
			return validateRequirePasswordResetDiff(d)
		},
		Schema: map[string]*schema.Schema{
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"directory_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"display_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"email": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"external_id": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"external_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"issuer": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"first_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"generate_random_password": {
				Type:          schema.TypeBool,
				Optional:      true,
				ConflictsWith: []string{"password"},
			},
			"last_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"mfa_authentication_settings": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"mfa_devices": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"device_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"device_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"device_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"effective_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"password": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"provision_type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"require_password_reset_for_next_login": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Disabled", "Enabled"}, false),
			},
			"tags": tags.TagsSchema(),
			"update_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"user_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"user_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
		},
	}
}

func validateRequirePasswordResetDiff(d *schema.ResourceDiff) error {
	if !d.NewValueKnown("require_password_reset_for_next_login") {
		return nil
	}
	if !d.HasChange("require_password_reset_for_next_login") {
		return nil
	}
	generateKnown := d.NewValueKnown("generate_random_password")
	if generateKnown && d.Get("generate_random_password").(bool) {
		return nil
	}
	passwordKnown := d.NewValueKnown("password")
	if passwordKnown && d.HasChange("password") && d.Get("password").(string) != "" {
		return nil
	}
	if !passwordKnown || !generateKnown {
		return nil
	}
	return fmt.Errorf("changing `require_password_reset_for_next_login` requires a new `password` or `generate_random_password = true`")
}

func validatePasswordRemovalDiff(d *schema.ResourceDiff) error {
	if d.Id() == "" || !d.NewValueKnown("password") || !d.HasChange("password") {
		return nil
	}
	oldValue, _ := d.GetChange("password")
	oldPassword, _ := oldValue.(string)
	newPassword, _ := d.Get("password").(string)
	if oldPassword == "" || newPassword != "" {
		return nil
	}
	if !d.NewValueKnown("generate_random_password") {
		return nil
	}
	if d.Get("generate_random_password").(bool) {
		return nil
	}
	return fmt.Errorf("`password` cannot be removed once set: the CloudSSO API cannot clear an existing password, so removing it would not change the remote password; specify a new `password` or set `generate_random_password = true`")
}

func validatePasswordResetApply(d *schema.ResourceData) error {
	if d.HasChange("require_password_reset_for_next_login") {
		if _, ok := d.GetOk("password"); !ok || !d.HasChange("password") {
			if _, ok := d.GetOk("generate_random_password"); !ok {
				return fmt.Errorf("changing `require_password_reset_for_next_login` requires a new `password` or `generate_random_password = true`")
			}
		}
	}
	if !d.IsNewResource() && d.HasChange("password") {
		oldValue, newValue := d.GetChange("password")
		oldPassword, _ := oldValue.(string)
		newPassword, _ := newValue.(string)
		if oldPassword != "" && newPassword == "" && !d.Get("generate_random_password").(bool) {
			return fmt.Errorf("`password` cannot be removed once set: the CloudSSO API cannot clear an existing password, so removing it would not change the remote password; specify a new `password` or set `generate_random_password = true`")
		}
	}
	return nil
}

func resourceAliCloudCloudSsoUserCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	if err := validatePasswordResetApply(d); err != nil {
		return err
	}

	action := "CreateUser"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["DirectoryId"] = d.Get("directory_id")

	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request = tags.ExpandTagsToMapWithTags(request, tagsMap)
	}

	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}
	if v, ok := d.GetOk("status"); ok {
		request["Status"] = v
	}
	if v, ok := d.GetOk("first_name"); ok {
		request["FirstName"] = v
	}
	if v, ok := d.GetOk("email"); ok {
		request["Email"] = v
	}
	if v, ok := d.GetOk("display_name"); ok {
		request["DisplayName"] = v
	}
	if v, ok := d.GetOk("last_name"); ok {
		request["LastName"] = v
	}
	request["UserName"] = d.Get("user_name")
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("cloudsso", "2021-05-15", action, query, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_cloud_sso_user", action, errs.AlibabaCloudSdkGoERROR)
	}

	UserUserIdVar, _ := jsonpath.Get("$.User.UserId", response)
	d.SetId(fmt.Sprintf("%v:%v", request["DirectoryId"], UserUserIdVar))

	return resourceAliCloudCloudSsoUserUpdate(d, meta)
}

func resourceAliCloudCloudSsoUserRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	cloudSSOServiceV2 := CloudSSOServiceV2{client}

	objectRaw, err := cloudSSOServiceV2.DescribeCloudSsoUser(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_cloud_sso_user DescribeCloudSsoUser Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("create_time", objectRaw["CreateTime"])
	d.Set("description", objectRaw["Description"])
	d.Set("display_name", objectRaw["DisplayName"])
	d.Set("email", objectRaw["Email"])
	externalIds := make([]interface{}, 0)
	if externalId, ok := objectRaw["ExternalId"].(map[string]interface{}); ok && len(externalId) > 0 {
		externalIds = append(externalIds, map[string]interface{}{
			"external_id": externalId["Id"],
			"issuer":      externalId["Issuer"],
		})
	}
	d.Set("external_id", externalIds)
	d.Set("first_name", objectRaw["FirstName"])
	d.Set("last_name", objectRaw["LastName"])
	d.Set("provision_type", objectRaw["ProvisionType"])
	d.Set("status", objectRaw["Status"])
	d.Set("update_time", objectRaw["UpdateTime"])
	d.Set("user_name", objectRaw["UserName"])
	d.Set("user_id", objectRaw["UserId"])

	tagsMaps := objectRaw["Tags"]
	d.Set("tags", tags.TagsToMap(tagsMaps))

	objectRaw, err = cloudSSOServiceV2.DescribeUserGetUserMFAAuthenticationSettings(d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}

	d.Set("mfa_authentication_settings", objectRaw["UserMFAAuthenticationSettings"])

	mFADevices := make([]map[string]interface{}, 0)
	cloudssoService := CloudssoService{client}
	getResp, err := cloudssoService.ListMFADevicesForUser(d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}
	if getResp != nil {
		if mFADevicesList, ok := getResp["MFADevices"].([]interface{}); ok {
			for _, v := range mFADevicesList {
				if m1, ok := v.(map[string]interface{}); ok {
					temp1 := map[string]interface{}{
						"device_id":      m1["DeviceId"],
						"device_name":    m1["DeviceName"],
						"device_type":    m1["DeviceType"],
						"effective_time": m1["EffectiveTime"],
					}
					mFADevices = append(mFADevices, temp1)
				}
			}
		}
	}
	d.Set("mfa_devices", mFADevices)

	parts := strings.Split(d.Id(), ":")
	d.Set("directory_id", parts[0])

	return nil
}

func resourceAliCloudCloudSsoUserUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false

	if err := validatePasswordResetApply(d); err != nil {
		return err
	}
	d.Partial(true)

	var err error
	parts := strings.Split(d.Id(), ":")
	action := "UpdateUser"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["UserId"] = parts[1]
	request["DirectoryId"] = parts[0]

	if !d.IsNewResource() && d.HasChange("last_name") {
		update = true
		request["NewLastName"] = d.Get("last_name")
	}

	if !d.IsNewResource() && d.HasChange("description") {
		update = true
		request["NewDescription"] = d.Get("description")
	}

	if !d.IsNewResource() && d.HasChange("first_name") {
		update = true
		request["NewFirstName"] = d.Get("first_name")
	}

	if !d.IsNewResource() && d.HasChange("email") {
		update = true
		request["NewEmail"] = d.Get("email")
	}

	if !d.IsNewResource() && d.HasChange("display_name") {
		update = true
		request["NewDisplayName"] = d.Get("display_name")
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("cloudsso", "2021-05-15", action, query, request, true)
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
	}
	update = false
	parts = strings.Split(d.Id(), ":")
	action = "UpdateUserStatus"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["UserId"] = parts[1]
	request["DirectoryId"] = parts[0]

	if !d.IsNewResource() && d.HasChange("status") {
		update = true
		request["NewStatus"] = d.Get("status")
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("cloudsso", "2021-05-15", action, query, request, true)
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
	}
	update = false
	parts = strings.Split(d.Id(), ":")
	action = "ResetUserPassword"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["UserId"] = parts[1]
	request["DirectoryId"] = parts[0]

	if v, ok := d.GetOk("password"); ok && d.HasChange("password") {
		update = true
		request["Password"] = v
	}
	if v, ok := d.GetOk("generate_random_password"); ok && d.HasChange("generate_random_password") {
		update = true
		request["GenerateRandomPassword"] = v
	}
	if d.HasChange("require_password_reset_for_next_login") {
		if v, ok := d.GetOk("password"); ok && d.HasChange("password") {
			update = true
			request["Password"] = v
		} else if v, ok := d.GetOk("generate_random_password"); ok {
			update = true
			request["GenerateRandomPassword"] = v
		}
	}
	if update {
		if d.Get("require_password_reset_for_next_login").(bool) {
			request["RequirePasswordResetForNextLogin"] = true
		} else if d.HasChange("require_password_reset_for_next_login") {
			request["RequirePasswordResetForNextLogin"] = false
		}
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("cloudsso", "2021-05-15", action, query, request, true)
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
	}
	update = false
	parts = strings.Split(d.Id(), ":")
	action = "UpdateUserMFAAuthenticationSettings"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["UserId"] = parts[1]
	request["DirectoryId"] = parts[0]

	if d.HasChange("mfa_authentication_settings") {
		update = true
	}
	request["UserMFAAuthenticationSettings"] = d.Get("mfa_authentication_settings")
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("cloudsso", "2021-05-15", action, query, request, true)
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
	}

	if !d.IsNewResource() && d.HasChange("tags") {
		cloudSSOServiceV2 := CloudSSOServiceV2{client}
		if err := cloudSSOServiceV2.SetResourceTags(d, "user"); err != nil {
			return errs.WrapError(err)
		}
	}
	d.Partial(false)
	return resourceAliCloudCloudSsoUserRead(d, meta)
}

func resourceAliCloudCloudSsoUserDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	parts := strings.Split(d.Id(), ":")
	action := "DeleteUser"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["UserId"] = parts[1]
	request["DirectoryId"] = parts[0]

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("cloudsso", "2021-05-15", action, query, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"DeletionConflict.User.AccessAssigment"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"EntityNotExists.User"}) || errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}
