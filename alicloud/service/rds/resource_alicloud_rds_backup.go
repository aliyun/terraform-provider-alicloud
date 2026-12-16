package rds

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudRdsBackup() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudRdsBackupCreate,
		Read:   resourceAliCloudRdsBackupRead,
		Update: resourceAliCloudRdsBackupUpdate,
		Delete: resourceAliCloudRdsBackupDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"backup_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"backup_job_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"backup_method": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"backup_retention_period": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"backup_strategy": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"backup_type": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"db_instance_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"db_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"expect_expire_time": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				RequiredWith:     []string{"backup_retention_period"},
				DiffSuppressFunc: expectExpireTimeDiffSuppressFunc,
				ValidateFunc:     validateExpectExpireTime,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"store_status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"remove_from_state": {
				Type:     schema.TypeBool,
				Optional: true,
			},
		},
	}
}

func resourceAliCloudRdsBackupCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*connectivity.AliyunClient)
	rdsService := RdsService{client}
	// ModifyBackupSetExpireTime only applies to backup sets created with a
	// retention period (SQL Server single-database physical full backups);
	// the schema-level RequiredWith on expect_expire_time already rejects
	// the combination at plan time on every path. Keep this check as
	// defense in depth so CreateBackup is never issued for a backup set
	// that would be rejected when setting expect_expire_time, which would
	// leave an orphan backup set behind.
	if v, ok := d.GetOk("expect_expire_time"); ok && v.(string) != "" {
		if _, ok := d.GetOk("backup_retention_period"); !ok {
			return errs.WrapError(fmt.Errorf("expect_expire_time requires backup_retention_period to be set on the same backup set. Remove expect_expire_time, or set backup_retention_period (7 to 730 days, or -1 for permanent retention) so the backup set is eligible for an extended expire time"))
		}
	}
	action := "CreateBackup"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["RegionId"] = client.RegionId

	if v, ok := d.GetOk("backup_method"); ok {
		request["BackupMethod"] = v
	}
	if v, ok := d.GetOkExists("backup_retention_period"); ok {
		request["BackupRetentionPeriod"] = v
	}
	request["DBInstanceId"] = d.Get("db_instance_id")
	if v, ok := d.GetOk("backup_strategy"); ok {
		request["BackupStrategy"] = v
	}
	if v, ok := d.GetOk("backup_type"); ok {
		request["BackupType"] = v
	}
	if v, ok := d.GetOk("db_name"); ok {
		request["DBName"] = v
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, query, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"BackupJobExists"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_rds_backup", action, errs.AlibabaCloudSdkGoERROR)
	}
	stateConf := helper.BuildStateConf([]string{}, []string{"Finished"}, d.Timeout(schema.TimeoutCreate), 20*time.Second, rdsService.RdsBackupStateRefreshFunc(d.Get("db_instance_id").(string), response["BackupJobId"].(string), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	// Wait one minute because the query API(DescribeBackups) has not been synchronized when the backup status is Finished
	time.Sleep(1 * time.Minute)
	object, err := rdsService.DescribeBackupTasks(d.Get("db_instance_id").(string), response["BackupJobId"].(string))
	d.SetId(fmt.Sprint(request["DBInstanceId"], ":", object["BackupId"].(string)))
	if err := d.Set("backup_job_id", response["BackupJobId"].(string)); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_rds_backup", "SetBackupJobId", errs.AlibabaCloudSdkGoERROR)
	}
	if v, ok := d.GetOk("expect_expire_time"); ok {
		if err := modifyRdsBackupSetExpireTime(d, meta, d.Timeout(schema.TimeoutCreate), request["DBInstanceId"].(string), fmt.Sprint(object["BackupId"]), v.(string)); err != nil {
			// The backup set has already been created and is not persisted to state on
			// failure; tell the user how to adopt it instead of creating a duplicate.
			return errs.WrapErrorf(err, "the backup set %s has already been created, but setting expect_expire_time failed; import it with `terraform import alicloud_rds_backup.<name> %s` to adopt it, or wait for the retention period to clean it up", d.Id(), d.Id())
		}
		// DescribeBackups does not return ExpectExpireTime for every applicable
		// backup set (observed on cn-hangzhou), and Read keeps the state value
		// when the response omits the field; persist the value just accepted by
		// ModifyBackupSetExpireTime so the plan converges instead of proposing
		// an in-place update on every run.
		d.Set("expect_expire_time", v.(string))
	}

	return resourceAliCloudRdsBackupRead(d, meta)
}

func resourceAliCloudRdsBackupRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	rdsServiceV2 := RdsServiceV2{client}

	objectRaw, err := rdsServiceV2.DescribeRdsBackup(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_rds_backup DescribeRdsBackup Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("backup_method", objectRaw["BackupMethod"])
	d.Set("backup_type", objectRaw["BackupType"])
	d.Set("db_instance_id", objectRaw["DBInstanceId"])
	d.Set("status", objectRaw["MetaStatus"])
	d.Set("store_status", objectRaw["StoreStatus"])
	d.Set("backup_id", objectRaw["BackupId"])
	// DescribeBackups returns ExpectExpireTime only for some applicable backup
	// sets (observed to be omitted on cn-hangzhou while returned on
	// cn-beijing); when the response omits the field, keep the value already in
	// state instead of writing an empty value back, so a configured
	// expect_expire_time does not produce a permanent in-place diff that would
	// re-call ModifyBackupSetExpireTime on every apply.
	if v, ok := objectRaw["ExpectExpireTime"]; ok && v != nil && fmt.Sprint(v) != "" {
		d.Set("expect_expire_time", v)
	}

	return nil
}

func resourceAliCloudRdsBackupUpdate(d *schema.ResourceData, meta interface{}) error {
	if d.HasChange("expect_expire_time") {
		// The API only supports extending the expire time; it has no "clear" semantics
		// (ExpectExpireTime cannot be earlier than the current expire time), so removing
		// the attribute from the configuration is rejected locally instead of sending an
		// empty value to a required parameter.
		oldValue, newValue := d.GetChange("expect_expire_time")
		if oldValue != "" && newValue == "" {
			return errs.WrapError(fmt.Errorf("expect_expire_time cannot be removed once set. ModifyBackupSetExpireTime only extends the expire time; set a later UTC time point (yyyy-MM-ddTHH:mmZ) instead"))
		}
		// The resource ID is a composite "DBInstanceId:BackupId"; ModifyBackupSetExpireTime
		// needs both parts.
		parts, err := helper.ParseResourceId(d.Id(), 2)
		if err != nil {
			return errs.WrapError(err)
		}
		if err := modifyRdsBackupSetExpireTime(d, meta, d.Timeout(schema.TimeoutUpdate), parts[0], parts[1], newValue.(string)); err != nil {
			return err
		}
		// Persist the accepted value: Read keeps the existing state value when
		// DescribeBackups omits the field, so without this the plan would keep
		// proposing the same in-place update (ACube F-03).
		d.Set("expect_expire_time", newValue.(string))
	}

	return resourceAliCloudRdsBackupRead(d, meta)
}

// validateExpectExpireTime enforces the documented yyyy-MM-ddTHH:mmZ format at
// plan time. ModifyBackupSetExpireTime silently truncates seconds, so a
// configured value with non-zero seconds (e.g. 2030-01-01T00:00:30Z) is sent
// as an instant up to 59s earlier than configured; in regions where
// DescribeBackups returns ExpectExpireTime the state then never matches the
// configuration, producing a permanent diff and a repeated Modify call on
// every apply. Rejecting anything but zero-second UTC Z values up front keeps
// the round trip convergent. The zero-seconds RFC3339 form is accepted because
// Read writes the server-serialized value (with seconds) back into state and
// users copy it into the configuration.
func validateExpectExpireTime(v interface{}, k string) ([]string, []error) {
	value, ok := v.(string)
	if !ok || value == "" {
		return nil, nil
	}
	if _, err := time.Parse("2006-01-02T15:04Z", value); err == nil {
		return nil, nil
	}
	if strings.HasSuffix(value, "Z") {
		if t, err := time.Parse(time.RFC3339, value); err == nil && t.Second() == 0 && t.Nanosecond() == 0 {
			return nil, nil
		}
	}
	return nil, []error{fmt.Errorf("%q must be a UTC time point in the yyyy-MM-ddTHH:mmZ format (Z suffix, minute precision; non-zero seconds are truncated by the API and would never converge)", value)}
}

// convertExpectExpireTimeForModify shifts a parseable UTC time point to its
// Beijing (UTC+8) wall-clock representation. ModifyBackupSetExpireTime is
// documented to take a UTC time (yyyy-MM-ddTHH:mmZ), but the service parses
// the string as Beijing wall-clock time and ignores the Z suffix: sending
// "2027-03-07T05:50Z" made DescribeBackups report "2027-03-06T21:50:00Z",
// exactly 8 hours earlier. Shifting the configured instant by +8h before
// sending makes the expire time the service stores and reports equal the
// configured UTC instant, so the round trip converges. Unparseable values are
// returned verbatim so the service's InvalidExpectExpireTime.Format error
// surfaces unchanged.
func convertExpectExpireTimeForModify(v string) string {
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04Z"} {
		if t, err := time.Parse(layout, v); err == nil {
			return t.Add(8 * time.Hour).UTC().Format("2006-01-02T15:04Z")
		}
	}
	return v
}

// modifyRdsBackupSetExpireTime calls Rds/2014-08-15/ModifyBackupSetExpireTime to
// extend the expire time of a backup set. The API only supports SQL Server
// manual single-database physical full backups, and ExpectExpireTime cannot be
// earlier than the current expire time.
func modifyRdsBackupSetExpireTime(d *schema.ResourceData, meta interface{}, timeout time.Duration, dbInstanceId, backupId, expectExpireTime string) error {
	client := meta.(*connectivity.AliyunClient)
	action := "ModifyBackupSetExpireTime"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	request = make(map[string]interface{})
	request["DBInstanceId"] = dbInstanceId
	request["BackupId"] = backupId
	request["ExpectExpireTime"] = convertExpectExpireTimeForModify(expectExpireTime)

	// autoRetry=false keeps helper.RetryWithPolicy the single retry owner. The
	// write is idempotent (it only extends an expire time), so DefaultWritePolicy
	// applies: unbounded throttling retries, transient infra errors up to 3,
	// generic 500s at most 1, 3s/5s incremental backoff capped at 20s.
	var err error
	response, err = helper.RetryWithPolicy(context.Background(), timeout, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPost("Rds", "2014-08-15", action, query, request, false)
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

func resourceAliCloudRdsBackupDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*connectivity.AliyunClient)
	action := "DeleteBackup"
	if d.Get("store_status").(string) == "Disabled" {
		if !d.Get("remove_from_state").(bool) {
			return errs.WrapError(errs.Error("the resource can not be deleted at this time and you can set remove_from_state to true to remove it."))
		} else {
			return nil
		}
	}
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	// The resource ID is a composite "DBInstanceId:BackupId"; DeleteBackup only
	// accepts the bare backup set ID.
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	request = make(map[string]interface{})
	request["BackupId"] = parts[1]
	request["RegionId"] = client.RegionId

	request["DBInstanceId"] = d.Get("db_instance_id")
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, query, request, true)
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

// ResourceAliCloudRdsBackupCreate/Read/Update/Delete are exported wrappers for
// the unexported CRUD funcs, exposed for the external rds_test gomonkey unit
// test (TestUnitAlicloudRdsBackup) which exercises their error paths. They are
// 1:1 delegations that change no behavior; gomonkey patches the underlying
// SDK/client calls, which run inside the unexported funcs.
func ResourceAliCloudRdsBackupCreate(d *schema.ResourceData, meta interface{}) error {
	return resourceAliCloudRdsBackupCreate(d, meta)
}

func ResourceAliCloudRdsBackupRead(d *schema.ResourceData, meta interface{}) error {
	return resourceAliCloudRdsBackupRead(d, meta)
}

func ResourceAliCloudRdsBackupUpdate(d *schema.ResourceData, meta interface{}) error {
	return resourceAliCloudRdsBackupUpdate(d, meta)
}

func ResourceAliCloudRdsBackupDelete(d *schema.ResourceData, meta interface{}) error {
	return resourceAliCloudRdsBackupDelete(d, meta)
}
