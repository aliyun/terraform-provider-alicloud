// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package kms

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudKmsKey() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudKmsKeyCreate,
		Read:   resourceAliCloudKmsKeyRead,
		Update: resourceAliCloudKmsKeyUpdate,
		Delete: resourceAliCloudKmsKeyDelete,
		CustomizeDiff: func(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
			rawConfig := d.GetRawConfig()
			if !rawConfig.IsKnown() || rawConfig.IsNull() || !rawConfig.Type().IsObjectType() {
				return nil
			}
			automatic := rawConfig.GetAttr("automatic_rotation")
			enable := rawConfig.GetAttr("enable_automatic_rotation")
			if automatic.IsKnown() && !automatic.IsNull() && enable.IsKnown() && !enable.IsNull() {
				if automatic.AsString() == "Enabled" && !enable.True() || automatic.AsString() == "Disabled" && enable.True() {
					return kmsKeyAutomaticRotationConsistencyError()
				}
			}
			return validateKmsKeyRotationPlan(d, rawConfig)
		},
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"automatic_rotation": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				ValidateFunc:     validators.StringInSlice([]string{"Enabled", "Disabled"}, false),
				DiffSuppressFunc: suppressKmsKeyDeferredRotationDiff,
			},
			"enable_automatic_rotation": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"deletion_protection": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Enabled", "Disabled"}, false),
			},
			"deletion_protection_description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"dkms_instance_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"key_spec": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"Aliyun_AES_256", "Aliyun_AES_128", "Aliyun_AES_192", "Aliyun_SM4", "RSA_2048", "RSA_3072", "EC_P256", "EC_SM2", "EC_P256K"}, false),
			},
			"key_usage": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"ENCRYPT/DECRYPT", "SIGN/VERIFY"}, false),
			},
			"key_storage_mechanism": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"HsmInternal", "HsmEncryptedDatabase"}, false),
			},
			"origin": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"Aliyun_KMS", "EXTERNAL"}, false),
			},
			"payment_type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"pending_window_in_days": {
				Type:          schema.TypeInt,
				Optional:      true,
				ValidateFunc:  validators.IntBetween(7, 366),
				ConflictsWith: []string{"deletion_window_in_days"},
			},
			"policy": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					equal, _ := helper.CompareJsonTemplateAreEquivalent(old, new)
					return equal
				},
			},
			"protection_level": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Default:      "SOFTWARE",
				ValidateFunc: validators.StringInSlice([]string{"SOFTWARE", "HSM"}, false),
			},
			"rotation_interval": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: suppressKmsKeyDisabledRotationIntervalDiff,
			},
			"status": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ValidateFunc:  validators.StringInSlice([]string{"Enabled", "Disabled", "PendingDeletion"}, false),
				ConflictsWith: []string{"key_state"},
			},
			"tags": tags.TagsSchema(),
			"arn": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"primary_key_version": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"last_rotation_date": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"next_rotation_date": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"material_expire_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"creator": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"creation_date": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"delete_date": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"deletion_window_in_days": {
				Type:          schema.TypeInt,
				Optional:      true,
				ValidateFunc:  validators.IntBetween(7, 366),
				ConflictsWith: []string{"pending_window_in_days"},
				Deprecated:    "Field `deletion_window_in_days` has been deprecated from provider version 1.85.0. New field `pending_window_in_days` instead.",
			},
			"key_state": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"status"},
				Deprecated:    "Field `key_state` has been deprecated from provider version 1.123.1. New field `status` instead.",
			},
			"is_enabled": {
				Type:       schema.TypeBool,
				Optional:   true,
				Computed:   true,
				Deprecated: "Field `is_enabled` has been deprecated from provider version 1.85.0. New field `key_state` instead.",
			},
		},
	}
}

func resourceAliCloudKmsKeyCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	if err := validateKmsKeyRotationRequest(d); err != nil {
		return err
	}

	action := "CreateKey"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}
	if v, ok := d.GetOk("key_usage"); ok {
		request["KeyUsage"] = v
	}
	if v, ok := d.GetOk("origin"); ok {
		request["Origin"] = v
	}
	if v, ok := d.GetOk("protection_level"); ok {
		request["ProtectionLevel"] = v
	}
	if v, ok := d.GetOk("rotation_interval"); ok {
		request["RotationInterval"] = v
	}
	if v, ok := d.GetOk("key_spec"); ok {
		request["KeySpec"] = v
	}
	if v, ok := d.GetOk("policy"); ok {
		request["Policy"] = v
	}
	if v, ok, err := kmsKeyAutomaticRotationRequest(d); err != nil {
		return err
	} else if ok {
		request["EnableAutomaticRotation"] = v
	}
	if v, ok := d.GetOk("dkms_instance_id"); ok {
		request["DKMSInstanceId"] = v
	}
	if v, ok := d.GetOk("key_storage_mechanism"); ok {
		request["KeyStorageMechanism"] = v
	}

	if v, ok := d.GetOk("tags"); ok {
		tagsMaps := tags.ConvertTagsForKms(v.(map[string]interface{}))
		tagsJson, err := convert.ConvertArrayObjectToJsonString(tagsMaps)
		if err != nil {
			return errs.WrapError(err)
		}

		request["Tags"] = tagsJson
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Kms", "2016-01-20", action, query, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"Forbidden.DKMSInstanceStateInvalid"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_kms_key", action, errs.AlibabaCloudSdkGoERROR)
	}

	if resp, err := jsonpath.Get("$.KeyMetadata", response); err != nil || resp == nil {
		return errs.WrapErrorf(err, errs.IdMsg, "alicloud_kms_key")
	} else {
		keyId := resp.(map[string]interface{})["KeyId"]
		d.SetId(fmt.Sprint(keyId))
	}

	return resourceAliCloudKmsKeyUpdate(d, meta)
}

func resourceAliCloudKmsKeyRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	kmsServiceV2 := KmsServiceV2{client}

	objectRaw, err := kmsServiceV2.DescribeKmsKey(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_kms_key DescribeKmsKey Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	if objectRaw["AutomaticRotation"] != nil {
		d.Set("automatic_rotation", objectRaw["AutomaticRotation"])
		keyState, _ := objectRaw["KeyState"].(string)
		d.Set("enable_automatic_rotation", kmsKeyAutomaticRotationState(d, objectRaw["AutomaticRotation"].(string), keyState))
	}
	if objectRaw["DeletionProtection"] != nil {
		d.Set("deletion_protection", objectRaw["DeletionProtection"])
	}
	d.Set("deletion_protection_description", objectRaw["DeletionProtectionDescription"])
	if objectRaw["Description"] != nil {
		d.Set("description", objectRaw["Description"])
	}

	if dkmsInstanceId, ok := objectRaw["DKMSInstanceId"].(string); ok {
		d.Set("dkms_instance_id", dkmsInstanceId)

		if dkmsInstanceId != "" {
			policy, err := kmsServiceV2.DescribeKmsKeyPolicy(d.Id())
			if err != nil {
				return errs.WrapError(err)
			}

			if keyPolicy, ok := policy["Policy"]; ok {
				d.Set("policy", keyPolicy)
			}
		}
	}

	if objectRaw["KeySpec"] != nil {
		d.Set("key_spec", objectRaw["KeySpec"])
	}
	if objectRaw["KeyUsage"] != nil {
		d.Set("key_usage", objectRaw["KeyUsage"])
	}
	if objectRaw["Origin"] != nil {
		d.Set("origin", objectRaw["Origin"])
	}
	d.Set("payment_type", "PayAsYouGo")
	if objectRaw["ProtectionLevel"] != nil {
		d.Set("protection_level", objectRaw["ProtectionLevel"])
	}
	d.Set("rotation_interval", objectRaw["RotationInterval"])
	if objectRaw["KeyState"] != nil {
		d.Set("status", objectRaw["KeyState"])
		d.Set("key_state", objectRaw["KeyState"])
		d.Set("is_enabled", convertKmsKeyIsEnabledResponse(objectRaw["KeyState"]))
	}
	if objectRaw["Arn"] != nil {
		d.Set("arn", objectRaw["Arn"])
	}
	if objectRaw["PrimaryKeyVersion"] != nil {
		d.Set("primary_key_version", objectRaw["PrimaryKeyVersion"])
	}
	if objectRaw["LastRotationDate"] != nil {
		d.Set("last_rotation_date", objectRaw["LastRotationDate"])
	}
	d.Set("next_rotation_date", objectRaw["NextRotationDate"])
	if objectRaw["MaterialExpireTime"] != nil {
		d.Set("material_expire_time", objectRaw["MaterialExpireTime"])
	}
	if objectRaw["Creator"] != nil {
		d.Set("creator", objectRaw["Creator"])
	}
	if objectRaw["CreationDate"] != nil {
		d.Set("creation_date", objectRaw["CreationDate"])
	}
	if objectRaw["DeleteDate"] != nil {
		d.Set("delete_date", objectRaw["DeleteDate"])
	}

	listTagResourcesObject, err := kmsServiceV2.ListTagResources(d.Id(), "key")
	if err != nil {
		return errs.WrapError(err)
	}

	d.Set("tags", tags.TagsToMap(listTagResourcesObject))

	return nil
}

func resourceAliCloudKmsKeyUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	if err := validateKmsKeyRotationRequest(d); err != nil {
		return err
	}
	kmsServiceV2 := KmsServiceV2{client}

	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	d.Partial(true)

	var statusTarget string

	if d.HasChange("status") {
		update = true

		if v, ok := d.GetOk("status"); ok {
			statusTarget = v.(string)
		}
	}

	if d.HasChange("key_state") {
		update = true

		if v, ok := d.GetOk("key_state"); ok {
			statusTarget = v.(string)
		}
	}

	if d.HasChange("is_enabled") {
		update = true

		if v, ok := d.GetOkExists("is_enabled"); ok {
			statusTarget = convertKmsKeyIsEnabledRequest(v)
		}
	}

	if update {
		object, err := kmsServiceV2.DescribeKmsKey(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}

		if object["KeyState"].(string) != statusTarget {
			if statusTarget == "Disabled" {
				action := "DisableKey"
				request = make(map[string]interface{})
				query = make(map[string]interface{})
				request["KeyId"] = d.Id()

				wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
				err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
					response, err = client.RpcPost("Kms", "2016-01-20", action, query, request, true)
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

				stateConf := helper.BuildStateConf([]string{}, []string{"Disabled"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, kmsServiceV2.KmsKeyStateRefreshFunc(d.Id(), "KeyState", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}
			}

			if statusTarget == "Enabled" {
				action := "EnableKey"
				request = make(map[string]interface{})
				query = make(map[string]interface{})
				request["KeyId"] = d.Id()

				wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
				err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
					response, err = client.RpcPost("Kms", "2016-01-20", action, query, request, true)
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

				stateConf := helper.BuildStateConf([]string{}, []string{"Enabled"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, kmsServiceV2.KmsKeyStateRefreshFunc(d.Id(), "KeyState", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}
			}
		}
	}
	update = false
	action := "UpdateKeyDescription"
	var err error
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["KeyId"] = d.Id()

	if !d.IsNewResource() && d.HasChange("description") {
		update = true
	}
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Kms", "2016-01-20", action, query, request, true)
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
	action = "UpdateRotationPolicy"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["KeyId"] = d.Id()

	rotationConfigDeclared := kmsKeyRotationConfigDeclared(d)
	if !d.IsNewResource() && rotationConfigDeclared && (d.HasChange("automatic_rotation") || d.HasChange("enable_automatic_rotation")) {
		update = true
	}
	if v, ok, err := kmsKeyAutomaticRotationRequest(d); err != nil {
		return err
	} else if ok && (d.IsNewResource() || rotationConfigDeclared) {
		request["EnableAutomaticRotation"] = v
	}

	if !d.IsNewResource() && rotationConfigDeclared && d.HasChange("rotation_interval") {
		update = true
	}
	if enabled, _ := request["EnableAutomaticRotation"].(bool); enabled {
		if v, ok := d.GetOk("rotation_interval"); ok {
			request["RotationInterval"] = v
		}
	}
	previousStatus, _ := d.GetChange("status")
	previousAutomaticRotation, _ := d.GetChange("automatic_rotation")
	desiredRotation, _ := request["EnableAutomaticRotation"].(bool)
	if rotationConfigDeclared && statusTarget == "Enabled" && previousStatus == "Disabled" && (previousAutomaticRotation == "Suspended" && !desiredRotation || previousAutomaticRotation == "Disabled" && desiredRotation || kmsKeyAutomaticRotationConfigured(d)) {
		update = true
	}
	if kmsKeyEffectiveStatus(d) == "Disabled" {
		update = false
	}
	if update && request["EnableAutomaticRotation"] == nil {
		return fmt.Errorf("automatic_rotation must be configured when updating automatic rotation")
	}

	if update {
		if enabled, _ := request["EnableAutomaticRotation"].(bool); enabled && request["RotationInterval"] == nil {
			return fmt.Errorf("rotation_interval must be configured when automatic rotation is enabled")
		}
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Kms", "2016-01-20", action, query, request, true)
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
	action = "SetDeletionProtection"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["KeyId"] = d.Id()

	if d.HasChange("deletion_protection_description") {
		update = true
	}
	if v, ok := d.GetOk("deletion_protection_description"); ok {
		request["DeletionProtectionDescription"] = v
	}

	if d.HasChange("deletion_protection") {
		update = true
	}
	if v, ok := d.GetOk("deletion_protection"); ok {
		request["EnableDeletionProtection"] = convertKmsKeyDeletionProtectionRequest(v)
	}
	if v, ok := d.GetOk("dkms_instance_id"); ok {
		request["KmsInstanceId"] = v
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Kms", "2016-01-20", action, query, request, true)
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
	action = "SetKeyPolicy"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["KeyId"] = d.Id()

	if !d.IsNewResource() && d.HasChange("policy") {
		update = true
	}
	if v, ok := d.GetOk("policy"); ok {
		request["Policy"] = v
	}
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Kms", "2016-01-20", action, query, request, true)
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
		if err := kmsServiceV2.SetResourceTags(d, "key"); err != nil {
			return errs.WrapError(err)
		}
	}

	d.Partial(false)
	return resourceAliCloudKmsKeyRead(d, meta)
}

func resourceAliCloudKmsKeyDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	action := "ScheduleKeyDeletion"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["KeyId"] = d.Id()

	if v, ok := d.GetOk("pending_window_in_days"); ok {
		request["PendingWindowInDays"] = v
	} else if v, ok := d.GetOk("deletion_window_in_days"); ok {
		request["PendingWindowInDays"] = v
	} else {
		return errs.WrapError(errs.Error(`[ERROR] Argument "pending_window_in_days" or "deletion_window_in_days" must be set one!`))
	}

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Kms", "2016-01-20", action, query, request, true)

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
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}

func kmsKeyAutomaticRotationRequest(d *schema.ResourceData) (interface{}, bool, error) {
	rawConfig := d.GetRawConfig()
	if rawConfig.IsKnown() && !rawConfig.IsNull() && rawConfig.Type().IsObjectType() {
		if rawConfig.Type().HasAttribute("enable_automatic_rotation") {
			value := rawConfig.GetAttr("enable_automatic_rotation")
			if value.IsKnown() && !value.IsNull() && rawConfig.Type().HasAttribute("automatic_rotation") {
				automatic := rawConfig.GetAttr("automatic_rotation")
				if automatic.IsKnown() && !automatic.IsNull() && automatic.AsString() == "Enabled" && !value.True() || automatic.IsKnown() && !automatic.IsNull() && automatic.AsString() == "Disabled" && value.True() {
					return nil, false, kmsKeyAutomaticRotationConsistencyError()
				}
			}
			if value.IsKnown() && !value.IsNull() {
				return d.Get("enable_automatic_rotation"), true, nil
			}
		}
		if rawConfig.Type().HasAttribute("automatic_rotation") {
			value := rawConfig.GetAttr("automatic_rotation")
			if value.IsKnown() && !value.IsNull() {
				return convertKmsKeyAutomaticRotationRequest(value.AsString()), true, nil
			}
		}
	}
	if !d.IsNewResource() && (d.Get("automatic_rotation").(string) == "Suspended" || d.Get("automatic_rotation").(string) == "Disabled") {
		return kmsKeyLegacyRotationBoolean(d, d.Get("automatic_rotation").(string)), true, nil
	}
	if v, ok := d.GetOk("automatic_rotation"); ok {
		return convertKmsKeyAutomaticRotationRequest(v), true, nil
	}
	if !d.IsNewResource() {
		return d.Get("enable_automatic_rotation"), true, nil
	}
	return false, false, nil
}

func kmsKeyAutomaticRotationState(d *schema.ResourceData, automaticRotation, keyState string) bool {
	if keyState != "Disabled" {
		return automaticRotation == "Enabled"
	}
	rawConfig := d.GetRawConfig()
	if rawConfig.IsKnown() && !rawConfig.IsNull() && rawConfig.Type().IsObjectType() && rawConfig.Type().HasAttribute("enable_automatic_rotation") {
		value := rawConfig.GetAttr("enable_automatic_rotation")
		if value.IsKnown() && !value.IsNull() {
			return value.True()
		}
	}
	return kmsKeyLegacyRotationBoolean(d, automaticRotation)
}

func kmsKeyLegacyRotationBoolean(d *schema.ResourceData, automaticRotation string) bool {
	rawState := d.GetRawState()
	if rawState.IsKnown() && !rawState.IsNull() && rawState.Type().IsObjectType() && rawState.Type().HasAttribute("enable_automatic_rotation") {
		value := rawState.GetAttr("enable_automatic_rotation")
		if value.IsKnown() && !value.IsNull() {
			return value.True()
		}
	}
	return automaticRotation == "Suspended"
}

func kmsKeyAutomaticRotationConfigured(d *schema.ResourceData) bool {
	rawConfig := d.GetRawConfig()
	if !rawConfig.IsKnown() || rawConfig.IsNull() || !rawConfig.Type().IsObjectType() {
		return false
	}
	for _, key := range []string{"enable_automatic_rotation", "automatic_rotation"} {
		if rawConfig.Type().HasAttribute(key) {
			value := rawConfig.GetAttr(key)
			if value.IsKnown() && !value.IsNull() {
				return true
			}
		}
	}
	return false
}

func kmsKeyRotationConfigDeclared(d *schema.ResourceData) bool {
	rawConfig := d.GetRawConfig()
	if !rawConfig.IsKnown() || rawConfig.IsNull() || !rawConfig.Type().IsObjectType() {
		return true
	}
	for _, key := range []string{"enable_automatic_rotation", "automatic_rotation", "rotation_interval"} {
		if rawConfig.Type().HasAttribute(key) && !rawConfig.GetAttr(key).IsNull() {
			return true
		}
	}
	return false
}

func suppressKmsKeyDeferredRotationDiff(_, old, new string, d *schema.ResourceData) bool {
	if new != "Enabled" && new != "Disabled" {
		return false
	}
	return old == "Suspended" || d != nil && kmsKeyEffectiveStatus(d) == "Disabled"
}

func suppressKmsKeyDisabledRotationIntervalDiff(_, _, _ string, d *schema.ResourceData) bool {
	if d == nil || d.Id() == "" {
		return false
	}
	if !kmsKeyRotationConfigDeclared(d) {
		return true
	}
	for _, key := range []string{"status", "key_state", "is_enabled"} {
		if !kmsKeyPlanValueKnown(d, key) {
			return false
		}
	}
	if kmsKeyEffectiveStatus(d) == "Disabled" {
		return true
	}
	for _, key := range []string{"enable_automatic_rotation", "automatic_rotation"} {
		if !kmsKeyPlanValueKnown(d, key) {
			return false
		}
	}
	value, ok, err := kmsKeyAutomaticRotationRequest(d)
	if err != nil || !ok {
		return false
	}
	enabled, ok := value.(bool)
	return ok && !enabled
}

func kmsKeyEffectiveStatus(d *schema.ResourceData) string {
	rawConfig := d.GetRawConfig()
	if rawConfig.IsKnown() && !rawConfig.IsNull() && rawConfig.Type().IsObjectType() {
		for _, key := range []string{"status", "key_state"} {
			if rawConfig.Type().HasAttribute(key) {
				value := rawConfig.GetAttr(key)
				if value.IsKnown() && !value.IsNull() {
					return value.AsString()
				}
			}
		}
		if rawConfig.Type().HasAttribute("is_enabled") {
			value := rawConfig.GetAttr("is_enabled")
			if value.IsKnown() && !value.IsNull() {
				return convertKmsKeyIsEnabledRequest(value.True())
			}
		}
	}
	if value, ok := d.GetOk("status"); ok {
		return value.(string)
	}
	if value, ok := d.GetOk("key_state"); ok {
		return value.(string)
	}
	return convertKmsKeyIsEnabledRequest(d.Get("is_enabled"))
}

func kmsKeyPlanValueKnown(d *schema.ResourceData, key string) bool {
	rawConfig := d.GetRawConfig()
	if !rawConfig.IsKnown() || rawConfig.IsNull() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute(key) {
		return true
	}
	return rawConfig.GetAttr(key).IsKnown()
}

func validateKmsKeyRotationPlan(d *schema.ResourceDiff, rawConfig cty.Value) error {
	enabled := false
	enabledKnown := false
	for _, key := range []string{"enable_automatic_rotation", "automatic_rotation"} {
		value := rawConfig.GetAttr(key)
		if value.IsKnown() && !value.IsNull() {
			if key == "enable_automatic_rotation" {
				enabled = value.True()
			} else {
				enabled = value.AsString() == "Enabled"
			}
			enabledKnown = true
		}
	}
	if !enabledKnown || !enabled {
		return nil
	}
	keySpec := rawConfig.GetAttr("key_spec")
	if keySpec.IsKnown() && !keySpec.IsNull() {
		switch keySpec.AsString() {
		case "Aliyun_AES_256", "Aliyun_AES_128", "Aliyun_AES_192", "Aliyun_SM4":
		default:
			return fmt.Errorf("automatic rotation is not supported for asymmetric key_spec %s", keySpec.AsString())
		}
	}
	origin := rawConfig.GetAttr("origin")
	if origin.IsKnown() && !origin.IsNull() && origin.AsString() == "EXTERNAL" {
		return fmt.Errorf("automatic rotation is not supported when origin is EXTERNAL")
	}
	storage := rawConfig.GetAttr("key_storage_mechanism")
	if storage.IsKnown() && !storage.IsNull() && storage.AsString() == "HsmInternal" {
		return fmt.Errorf("automatic rotation is not supported when key_storage_mechanism is HsmInternal")
	}
	if d.Id() != "" && kmsKeyPlanRequiresReplace(d) {
		interval := rawConfig.GetAttr("rotation_interval")
		if interval.IsKnown() && (interval.IsNull() || interval.AsString() == "") {
			return fmt.Errorf("rotation_interval must be configured when automatic rotation is enabled")
		}
		return nil
	}
	if d.Id() != "" && kmsKeyPlanEffectiveStatus(d, rawConfig) == "Disabled" {
		return nil
	}
	interval := rawConfig.GetAttr("rotation_interval")
	if !interval.IsKnown() {
		return nil
	}
	if d.Get("rotation_interval").(string) == "" {
		return fmt.Errorf("rotation_interval must be configured when automatic rotation is enabled")
	}
	return nil
}

var kmsKeyForceNewAttributes = []string{"dkms_instance_id", "key_spec", "key_usage", "key_storage_mechanism", "origin", "protection_level"}

func kmsKeyPlanRequiresReplace(d *schema.ResourceDiff) bool {
	return d.HasChanges(kmsKeyForceNewAttributes...)
}

func kmsKeyPlanEffectiveStatus(d *schema.ResourceDiff, rawConfig cty.Value) string {
	if rawConfig.IsKnown() && !rawConfig.IsNull() && rawConfig.Type().IsObjectType() {
		for _, key := range []string{"status", "key_state"} {
			if rawConfig.Type().HasAttribute(key) {
				value := rawConfig.GetAttr(key)
				if value.IsKnown() && !value.IsNull() {
					return value.AsString()
				}
			}
		}
		if rawConfig.Type().HasAttribute("is_enabled") {
			value := rawConfig.GetAttr("is_enabled")
			if value.IsKnown() && !value.IsNull() {
				return convertKmsKeyIsEnabledRequest(value.True())
			}
		}
	}
	if value, ok := d.GetOk("status"); ok {
		return value.(string)
	}
	if value, ok := d.GetOk("key_state"); ok {
		return value.(string)
	}
	return convertKmsKeyIsEnabledRequest(d.Get("is_enabled"))
}

func validateKmsKeyRotationRequest(d *schema.ResourceData) error {
	if !kmsKeyRotationConfigDeclared(d) {
		return nil
	}
	enabled, ok, err := kmsKeyAutomaticRotationRequest(d)
	if err != nil {
		return err
	}
	if ok && enabled.(bool) && (d.IsNewResource() || kmsKeyEffectiveStatus(d) != "Disabled") && d.Get("rotation_interval").(string) == "" {
		return fmt.Errorf("rotation_interval must be configured when automatic rotation is enabled")
	}
	return nil
}

func kmsKeyAutomaticRotationConsistencyError() error {
	return fmt.Errorf("automatic_rotation and enable_automatic_rotation must have consistent values: Enabled with true, or Disabled with false")
}

func convertKmsKeyAutomaticRotationRequest(source interface{}) interface{} {
	switch source {
	case "Enabled":
		return true
	case "Disabled":
		return false
	}

	return false
}

func convertKmsKeyIsEnabledRequest(source interface{}) string {
	switch source {
	case true:
		return "Enabled"
	case false:
		return "Disabled"
	}

	return ""
}

func convertKmsKeyIsEnabledResponse(source interface{}) interface{} {
	switch source {
	case "Enabled":
		return true
	case "Disabled":
		return false
	}

	return false
}

func convertKmsKeyDeletionProtectionRequest(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "Enabled":
		return true
	case "Disabled":
		return false
	}

	return false
}
