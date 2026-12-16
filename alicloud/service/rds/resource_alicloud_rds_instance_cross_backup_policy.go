package rds

import (
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAlicloudRdsInstanceCrossBackupPolicy() *schema.Resource {
	return &schema.Resource{
		Create: resourceAlicloudRdsInstanceCrossBackupPolicyCreate,
		Read:   resourceAlicloudRdsInstanceCrossBackupPolicyRead,
		Update: resourceAlicloudRdsInstanceCrossBackupPolicyUpdate,
		Delete: resourceAlicloudRdsInstanceCrossBackupPolicyDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
			Update: schema.DefaultTimeout(10 * time.Minute),
			Delete: schema.DefaultTimeout(20 * time.Minute),
		},

		Schema: map[string]*schema.Schema{
			"instance_id": {
				Type:     schema.TypeString,
				ForceNew: true,
				Required: true,
			},
			"backup_enabled": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"log_backup_enabled": {
				Type:         schema.TypeString,
				Computed:     true,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Enable", "Disabled"}, false),
			},
			"cross_backup_region": {
				Type:     schema.TypeString,
				Required: true,
			},

			"retention": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.IntBetween(7, 1825),
			},
			"backup_enabled_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"log_backup_enabled_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"db_instance_status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"lock_mode": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"retent_type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"cross_backup_type": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceAlicloudRdsInstanceCrossBackupPolicyCreate(d *schema.ResourceData, meta interface{}) error {

	d.SetId(d.Get("instance_id").(string))

	return resourceAlicloudRdsInstanceCrossBackupPolicyUpdate(d, meta)
}

func resourceAlicloudRdsInstanceCrossBackupPolicyRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	rdsService := RdsService{client}
	object, err := rdsService.DescribeInstanceCrossBackupPolicy(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	d.Set("instance_id", d.Id())
	d.Set("backup_enabled", object["BackupEnabled"])
	d.Set("log_backup_enabled", object["LogBackupEnabled"])
	d.Set("cross_backup_region", object["CrossBackupRegion"])
	retentionVal, err := convert.FormatInt(object["Retention"])
	if err != nil {
		return err
	}
	d.Set("retention", retentionVal)
	d.Set("backup_enabled_time", object["BackupEnabledTime"])
	d.Set("log_backup_enabled_time", object["LogBackupEnabledTime"])
	d.Set("db_instance_status", object["DBInstanceStatus"])
	d.Set("lock_mode", object["LockMode"])
	d.Set("retent_type", object["RetentType"])
	d.Set("cross_backup_type", object["CrossBackupType"])
	return nil
}

func resourceAlicloudRdsInstanceCrossBackupPolicyUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	if d.HasChanges("log_backup_enabled", "cross_backup_region", "retention") {
		action := "ModifyInstanceCrossBackupPolicy"
		request := map[string]interface{}{
			"RegionId":          client.RegionId,
			"DBInstanceId":      d.Id(),
			"DBProxyEndpointId": d.Get("cross_backup_region"),
			"CrossBackupType":   "1",
			"BackupEnabled":     "1",
			"RetentType":        1,
			"SourceIp":          client.SourceIp,
		}
		logBackupEnabled := d.Get("log_backup_enabled").(string)
		if logBackupEnabled == "Enable" {
			request["LogBackupEnabled"] = 1
		}
		if logBackupEnabled == "Disabled" {
			request["LogBackupEnabled"] = 0
		}
		if v, ok := d.GetOk("cross_backup_region"); ok {
			request["CrossBackupRegion"] = v
		}
		if v, ok := d.GetOk("retention"); ok {
			request["Retention"] = v
		}
		if err := retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			return nil
		}); err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	return resourceAlicloudRdsInstanceCrossBackupPolicyRead(d, meta)
}

func resourceAlicloudRdsInstanceCrossBackupPolicyDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	rdsService := RdsService{client}

	// Check if DB instance exists - if not, the policy is already gone
	_, err := rdsService.DescribeDBInstance(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
	}

	// Check if cross backup policy exists and is enabled
	object, err := rdsService.DescribeInstanceCrossBackupPolicy(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		if errs.IsExpectedErrors(err, []string{"InternalError"}) {
			return nil
		}
		return errs.WrapError(err)
	}

	// Check if backup is already disabled
	if backupEnabled, ok := object["BackupEnabled"]; ok {
		if backupEnabled.(string) == "Disabled" || backupEnabled.(string) == "0" {
			return nil
		}
	}

	// Check LockMode - if null, the policy effectively doesn't exist
	if v, ok := object["LockMode"]; ok && v.(string) == "null" {
		return nil
	}

	// Wait for DB instance to be in Running state before attempting to disable
	stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutDelete), 10*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting", "Released"}))
	if _, err := stateConf.WaitForState(); err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	// Disable the cross backup policy
	action := "ModifyInstanceCrossBackupPolicy"
	request := map[string]interface{}{
		"RegionId":         client.RegionId,
		"DBInstanceId":     d.Id(),
		"BackupEnabled":    "0",
		"LogBackupEnabled": "0",
		"SourceIp":         client.SourceIp,
	}
	if crossBackupRegion, ok := object["CrossBackupRegion"]; ok && crossBackupRegion != nil {
		request["CrossBackupRegion"] = crossBackupRegion
	}

	if err := retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutDelete)), func() *retry.RetryError {
		response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InternalError"}) {
				// Re-check if the policy is now disabled
				checkObject, checkErr := rdsService.DescribeInstanceCrossBackupPolicy(d.Id())
				if checkErr != nil && errs.NotFoundError(checkErr) {
					return nil
				}
				if checkObject != nil {
					if backupEnabled, ok := checkObject["BackupEnabled"]; ok {
						if backupEnabled.(string) == "Disabled" || backupEnabled.(string) == "0" {
							return nil
						}
					}
				}
				return retry.RetryableError(err)
			}
			if helper.NeedRetry(err) {
				return retry.RetryableError(err)
			}
			if errs.NotFoundError(err) {
				return nil
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	}); err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// ResourceAlicloudRdsInstanceCrossBackupPolicyDelete is the exported wrapper
// for the unexported Delete func, exposed for the external rds_test gomonkey
// unit test (TestUnitAlicloudRdsInstanceCrossBackupPolicy). 1:1 delegation, no
// behavior change.
func ResourceAlicloudRdsInstanceCrossBackupPolicyDelete(d *schema.ResourceData, meta interface{}) error {
	return resourceAlicloudRdsInstanceCrossBackupPolicyDelete(d, meta)
}
