package ram

import (
	"log"
	"time"

	"encoding/json"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceSecurityPreference() *schema.Resource {
	return &schema.Resource{
		Create: ResourceSecurityPreferenceCreate,
		Read:   ResourceSecurityPreferenceRead,
		Update: ResourceSecurityPreferenceUpdate,
		Delete: ResourceSecurityPreferenceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"allow_user_to_change_password": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"allow_user_to_login_with_passkey": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"allow_user_to_manage_access_keys": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"allow_user_to_manage_mfa_devices": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"allow_user_to_manage_personal_ding_talk": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"allow_user_to_manage_service_credentials": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"enable_save_mfa_ticket": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"login_network_masks": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"login_session_duration": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"max_idle_days_for_access_keys": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"max_idle_days_for_users": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"mfa_operation_for_login": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"operation_for_risk_login": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"verification_types": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"enforce_mfa_for_login": {
				Type:       schema.TypeBool,
				Optional:   true,
				Computed:   true,
				Deprecated: "This property has been deprecated as it is no longer supported by Aliyun.",
			},
		},
	}
}

func ResourceSecurityPreferenceCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "SetSecurityPreference"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	if v, ok := d.GetOkExists("allow_user_to_manage_mfa_devices"); ok {
		request["AllowUserToManageMFADevices"] = v
	}
	if v, ok := d.GetOkExists("login_session_duration"); ok {
		request["LoginSessionDuration"] = v
	}
	if v, ok := d.GetOkExists("max_idle_days_for_access_keys"); ok {
		request["MaxIdleDaysForAccessKeys"] = v
	}
	if v, ok := d.GetOkExists("allow_user_to_manage_personal_ding_talk"); ok {
		request["AllowUserToManagePersonalDingTalk"] = v
	}
	if v, ok := d.GetOkExists("allow_user_to_manage_service_credentials"); ok {
		request["AllowUserToManageServiceCredentials"] = v
	}
	if v, ok := d.GetOk("operation_for_risk_login"); ok {
		request["OperationForRiskLogin"] = v
	}
	if v, ok := d.GetOk("verification_types"); ok {
		verificationTypesMapsArray := convert.ConvertToInterfaceArray(v)

		verificationTypesMapsJson, err := json.Marshal(verificationTypesMapsArray)
		if err != nil {
			return errs.WrapError(err)
		}
		request["VerificationTypes"] = string(verificationTypesMapsJson)
	}

	if v, ok := d.GetOkExists("allow_user_to_change_password"); ok {
		request["AllowUserToChangePassword"] = v
	}
	if v, ok := d.GetOkExists("enable_save_mfa_ticket"); ok {
		request["EnableSaveMFATicket"] = v
	}
	if v, ok := d.GetOk("login_network_masks"); ok {
		request["LoginNetworkMasks"] = v
	}
	if v, ok := d.GetOkExists("allow_user_to_login_with_passkey"); ok {
		request["AllowUserToLoginWithPasskey"] = v
	}

	if v, ok := d.GetOk("mfa_operation_for_login"); ok {
		request["MFAOperationForLogin"] = v
	}
	if v, ok := d.GetOkExists("allow_user_to_manage_access_keys"); ok {
		request["AllowUserToManageAccessKeys"] = v
	}
	if v, ok := d.GetOkExists("max_idle_days_for_users"); ok {
		request["MaxIdleDaysForUsers"] = v
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Ims", "2019-08-15", action, query, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ram_security_preference", action, errs.AlibabaCloudSdkGoERROR)
	}

	accountId, err := client.AccountId()
	d.SetId(accountId)

	return ResourceSecurityPreferenceRead(d, meta)
}

func ResourceSecurityPreferenceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	ramServiceV2 := RamServiceV2{client}

	objectRaw, err := ramServiceV2.DescribeRamSecurityPreference(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_ram_security_preference DescribeRamSecurityPreference Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	accessKeyPreferenceRawObj, _ := jsonpath.Get("$.AccessKeyPreference", objectRaw)
	accessKeyPreferenceRaw := make(map[string]interface{})
	if accessKeyPreferenceRawObj != nil {
		accessKeyPreferenceRaw = accessKeyPreferenceRawObj.(map[string]interface{})
	}
	d.Set("allow_user_to_manage_access_keys", accessKeyPreferenceRaw["AllowUserToManageAccessKeys"])
	d.Set("allow_user_to_manage_service_credentials", accessKeyPreferenceRaw["AllowUserToManageServiceCredentials"])

	loginProfilePreferenceRawObj, _ := jsonpath.Get("$.LoginProfilePreference", objectRaw)
	loginProfilePreferenceRaw := make(map[string]interface{})
	if loginProfilePreferenceRawObj != nil {
		loginProfilePreferenceRaw = loginProfilePreferenceRawObj.(map[string]interface{})
	}
	d.Set("allow_user_to_change_password", loginProfilePreferenceRaw["AllowUserToChangePassword"])
	d.Set("allow_user_to_login_with_passkey", loginProfilePreferenceRaw["AllowUserToLoginWithPasskey"])
	d.Set("enable_save_mfa_ticket", loginProfilePreferenceRaw["EnableSaveMFATicket"])
	d.Set("login_network_masks", loginProfilePreferenceRaw["LoginNetworkMasks"])
	d.Set("login_session_duration", loginProfilePreferenceRaw["LoginSessionDuration"])
	d.Set("mfa_operation_for_login", loginProfilePreferenceRaw["MFAOperationForLogin"])
	d.Set("operation_for_risk_login", loginProfilePreferenceRaw["OperationForRiskLogin"])

	mFAPreferenceRawObj, _ := jsonpath.Get("$.MFAPreference", objectRaw)
	mFAPreferenceRaw := make(map[string]interface{})
	if mFAPreferenceRawObj != nil {
		mFAPreferenceRaw = mFAPreferenceRawObj.(map[string]interface{})
	}
	d.Set("allow_user_to_manage_mfa_devices", mFAPreferenceRaw["AllowUserToManageMFADevices"])

	maxIdleDaysRawObj, _ := jsonpath.Get("$.MaxIdleDays", objectRaw)
	maxIdleDaysRaw := make(map[string]interface{})
	if maxIdleDaysRawObj != nil {
		maxIdleDaysRaw = maxIdleDaysRawObj.(map[string]interface{})
	}
	d.Set("max_idle_days_for_access_keys", maxIdleDaysRaw["MaxIdleDaysForAccessKeys"])
	d.Set("max_idle_days_for_users", maxIdleDaysRaw["MaxIdleDaysForUsers"])

	personalInfoPreferenceRawObj, _ := jsonpath.Get("$.PersonalInfoPreference", objectRaw)
	personalInfoPreferenceRaw := make(map[string]interface{})
	if personalInfoPreferenceRawObj != nil {
		personalInfoPreferenceRaw = personalInfoPreferenceRawObj.(map[string]interface{})
	}
	d.Set("allow_user_to_manage_personal_ding_talk", personalInfoPreferenceRaw["AllowUserToManagePersonalDingTalk"])

	verificationTypesRaw, _ := jsonpath.Get("$.VerificationPreference.VerificationTypes", objectRaw)
	d.Set("verification_types", verificationTypesRaw)

	return nil
}

func ResourceSecurityPreferenceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false

	var err error
	action := "SetSecurityPreference"
	request = make(map[string]interface{})
	query = make(map[string]interface{})

	if d.HasChange("allow_user_to_manage_mfa_devices") {
		update = true
		request["AllowUserToManageMFADevices"] = d.Get("allow_user_to_manage_mfa_devices")
	}

	if d.HasChange("login_session_duration") {
		update = true
	}
	request["LoginSessionDuration"] = d.Get("login_session_duration")

	if d.HasChange("max_idle_days_for_access_keys") {
		update = true
		request["MaxIdleDaysForAccessKeys"] = d.Get("max_idle_days_for_access_keys")
	}

	if d.HasChange("allow_user_to_manage_personal_ding_talk") {
		update = true
		request["AllowUserToManagePersonalDingTalk"] = d.Get("allow_user_to_manage_personal_ding_talk")
	}

	if d.HasChange("allow_user_to_manage_service_credentials") {
		update = true
		request["AllowUserToManageServiceCredentials"] = d.Get("allow_user_to_manage_service_credentials")
	}

	if d.HasChange("operation_for_risk_login") {
		update = true
		request["OperationForRiskLogin"] = d.Get("operation_for_risk_login")
	}

	if d.HasChange("verification_types") {
		update = true
		if v, ok := d.GetOk("verification_types"); ok || d.HasChange("verification_types") {
			verificationTypesMapsArray := convert.ConvertToInterfaceArray(v)

			verificationTypesMapsJson, err := json.Marshal(verificationTypesMapsArray)
			if err != nil {
				return errs.WrapError(err)
			}
			request["VerificationTypes"] = string(verificationTypesMapsJson)
		}
	}

	if d.HasChange("allow_user_to_change_password") {
		update = true
		request["AllowUserToChangePassword"] = d.Get("allow_user_to_change_password")
	}

	if d.HasChange("enable_save_mfa_ticket") {
		update = true
		request["EnableSaveMFATicket"] = d.Get("enable_save_mfa_ticket")
	}

	if d.HasChange("login_network_masks") {
		update = true
	}
	request["LoginNetworkMasks"] = d.Get("login_network_masks")

	if d.HasChange("allow_user_to_login_with_passkey") {
		update = true
		request["AllowUserToLoginWithPasskey"] = d.Get("allow_user_to_login_with_passkey")
	}

	if d.HasChange("mfa_operation_for_login") {
		update = true
		request["MFAOperationForLogin"] = d.Get("mfa_operation_for_login")
	}

	if d.HasChange("allow_user_to_manage_access_keys") {
		update = true
		request["AllowUserToManageAccessKeys"] = d.Get("allow_user_to_manage_access_keys")
	}

	if d.HasChange("max_idle_days_for_users") {
		update = true
		request["MaxIdleDaysForUsers"] = d.Get("max_idle_days_for_users")
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Ims", "2019-08-15", action, query, request, true)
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

	return ResourceSecurityPreferenceRead(d, meta)
}

func ResourceSecurityPreferenceDelete(d *schema.ResourceData, meta interface{}) error {
	log.Printf("[WARN] Cannot destroy resource AliCloud Resource Security Preference. Terraform will remove this resource from the state file, however resources may remain.")
	return nil
}
