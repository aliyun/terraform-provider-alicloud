// Package mongodb. This file is generated automatically. Please do not modify it manually, thank you!
package mongodb

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAliCloudMongodbBackup() *schema.Resource {
	resource := &schema.Resource{
		Create: resourceAliCloudMongodbBackupCreate,
		Read:   resourceAliCloudMongodbBackupRead,
		Delete: resourceAliCloudMongodbBackupDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(23 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"db_instance_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"backup_method": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"Snapshot", "Physical", "Logical"}, false),
			},
			"backup_retention_period": {
				Type:     schema.TypeInt,
				Optional: true,
				ForceNew: true,
			},
			"backup_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"backup_job_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"backup_type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"backup_mode": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"backup_size": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"backup_db_names": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"backup_start_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"backup_end_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"backup_download_url": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"backup_intranet_download_url": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
	resource.SchemaVersion = 1
	resource.StateUpgraders = []schema.StateUpgrader{{
		Version: 0,
		Type:    resource.CoreConfigSchema().ImpliedType(),
		Upgrade: resourceAliCloudMongodbBackupStateUpgradeV0,
	}}
	return resource
}

func resourceAliCloudMongodbBackupStateUpgradeV0(_ context.Context, rawState map[string]interface{}, _ interface{}) (map[string]interface{}, error) {
	id, _ := rawState["id"].(string)
	if !isLegacyMongodbBackupID(id) {
		return rawState, nil
	}
	instanceID := legacyMongodbBackupInstanceID(id)
	backupID, _ := rawState["backup_id"].(string)
	backupID = strings.TrimSpace(backupID)
	if instanceID == "" || backupID == "" {
		return rawState, nil
	}
	rawState["id"] = fmt.Sprintf("%s:%s", instanceID, backupID)
	return rawState, nil
}

func resourceAliCloudMongodbBackupCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)

	action := "CreateBackup"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	if v, ok := d.GetOk("db_instance_id"); ok {
		request["DBInstanceId"] = v
	}
	request["RegionId"] = client.RegionId

	if v, ok := d.GetOk("backup_method"); ok {
		request["BackupMethod"] = v
	}
	if v, ok := d.GetOkExists("backup_retention_period"); ok {
		request["BackupRetentionPeriod"] = v
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Dds", "2015-12-01", action, query, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_mongodb_backup", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprintf("%v", request["DBInstanceId"]))

	backupJobID := ""
	if v, ok := response["BackupJobId"]; ok && v != nil {
		backupJobID = fmt.Sprint(v)
	}
	mongodbServiceV2 := NewMongodbServiceV2(client)
	stateConf := helper.BuildStateConf([]string{}, []string{"#CHECKSET"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, mongodbServiceV2.DescribeAsyncCreatedMongodbBackupStateRefreshFunc(d, response, backupJobID))
	jobDetail, err := stateConf.WaitForState()
	if err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id(), jobDetail)
	}

	jobObject, _ := jobDetail.(map[string]interface{})
	backup, ok := createdMongodbBackup(jobObject, backupJobID)
	if !ok {
		return fmt.Errorf("failed to get BackupId after create")
	}
	backupId := backup["BackupId"]
	if backupId == nil || fmt.Sprint(backupId) == "" {
		return fmt.Errorf("failed to get BackupId after create")
	}
	d.SetId(fmt.Sprintf("%v:%v", request["DBInstanceId"], backupId))

	setMongodbBackupAttributes(d, backup, request["DBInstanceId"])
	return nil
}

func resourceAliCloudMongodbBackupRead(d *schema.ResourceData, meta interface{}) error {
	id, ok := resolveMongodbBackupID(d)
	if !ok {
		return legacyMongodbBackupIDError(d.Id())
	}
	if id != d.Id() {
		log.Printf("[INFO] alicloud_mongodb_backup: recovering legacy resource ID %q as %q", d.Id(), id)
		d.SetId(id)
	}
	client := meta.(*client.AliyunClient)
	dbInstanceID, _, err := parseMongodbBackupID(id)
	if err != nil {
		return err
	}
	mongodbServiceV2 := NewMongodbServiceV2(client)

	objectRaw, err := mongodbServiceV2.DescribeMongodbBackup(id)
	if err != nil {
		if !d.IsNewResource() && isMongodbBackupNotFound(err) {
			log.Printf("[DEBUG] Resource alicloud_mongodb_backup DescribeMongodbBackup Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	setMongodbBackupAttributes(d, objectRaw, dbInstanceID)
	return nil
}

func setMongodbBackupAttributes(d *schema.ResourceData, objectRaw map[string]interface{}, instanceID interface{}) {
	d.Set("backup_db_names", objectRaw["BackupDBNames"])
	d.Set("backup_download_url", objectRaw["BackupDownloadURL"])
	d.Set("backup_intranet_download_url", objectRaw["BackupIntranetDownloadURL"])
	d.Set("backup_job_id", objectRaw["BackupJobId"])
	if v, ok := objectRaw["BackupMethod"]; ok && v != nil {
		d.Set("backup_method", v)
	}
	d.Set("backup_mode", objectRaw["BackupMode"])
	d.Set("backup_size", objectRaw["BackupSize"])
	d.Set("backup_type", objectRaw["BackupType"])
	d.Set("status", objectRaw["BackupStatus"])
	d.Set("backup_id", objectRaw["BackupId"])
	d.Set("backup_start_time", objectRaw["BackupStartTime"])
	d.Set("backup_end_time", objectRaw["BackupEndTime"])
	d.Set("db_instance_id", instanceID)
}

func parseMongodbBackupID(id string) (string, string, error) {
	parts := strings.Split(strings.TrimSpace(id), ":")
	if len(parts) != 2 {
		return "", "", errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 2, len(parts)))
	}
	dbInstanceID := strings.TrimSpace(parts[0])
	backupID := strings.TrimSpace(parts[1])
	if dbInstanceID == "" || backupID == "" {
		return "", "", errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected non-empty db_instance_id and backup_id", id))
	}
	return dbInstanceID, backupID, nil
}

func isLegacyMongodbBackupID(id string) bool {
	parts := strings.Split(strings.TrimSpace(id), ":")
	if len(parts) == 1 {
		return parts[0] != ""
	}
	return len(parts) == 2 && parts[0] != "" && strings.TrimSpace(parts[1]) == ""
}

func legacyMongodbBackupInstanceID(id string) string {
	return strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(id), ":"))
}

func resolveMongodbBackupID(d *schema.ResourceData) (string, bool) {
	id := d.Id()
	if !isLegacyMongodbBackupID(id) {
		return id, true
	}
	instanceID := legacyMongodbBackupInstanceID(id)
	backupID, _ := d.Get("backup_id").(string)
	backupID = strings.TrimSpace(backupID)
	if instanceID == "" || backupID == "" {
		return id, false
	}
	return fmt.Sprintf("%s:%s", instanceID, backupID), true
}

func legacyMongodbBackupIDError(id string) error {
	return fmt.Errorf("alicloud_mongodb_backup state ID %q is a legacy incomplete ID without backup identity; refusing to drop the resource or skip DeleteBackup silently. To keep managing the backup, re-import it with \"terraform state rm <address>\" followed by \"terraform import <address> <db_instance_id>:<backup_id>\"; state that already carries the backup_id attribute rebuilds its ID automatically. If the backup no longer exists, remove the stale entry with \"terraform state rm <address>\"", id)
}

func resourceAliCloudMongodbBackupDelete(d *schema.ResourceData, meta interface{}) error {
	id, ok := resolveMongodbBackupID(d)
	if !ok {
		return legacyMongodbBackupIDError(d.Id())
	}
	if id != d.Id() {
		log.Printf("[INFO] alicloud_mongodb_backup: recovering legacy resource ID %q as %q for delete", d.Id(), id)
		d.SetId(id)
	}
	client := meta.(*client.AliyunClient)
	dbInstanceID, backupID, err := parseMongodbBackupID(id)
	if err != nil {
		return err
	}
	action := "DeleteBackup"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	request = make(map[string]interface{})
	request["BackupId"] = backupID
	request["DBInstanceId"] = dbInstanceID
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Dds", "2015-12-01", action, query, request, true)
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
		if isMongodbBackupNotFound(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}

// isMongodbBackupNotFound reports whether err proves the backup can no longer
// be managed. Only a provider-built NotFound (a decoded
// InvalidBackupSet.NotMatched code or an empty backup list) or a decodable
// business not-found code counts: backup-not-found codes from the backup APIs,
// and instance-not-found codes when the parent instance is gone. A bare HTTP
// 404 or an unrelated error whose message happens to contain "NotFound" stays
// an error so live backups keep their state and destroy never reports success
// for an unexecuted DeleteBackup.
func isMongodbBackupNotFound(err error) bool {
	if errs.IsProviderNotFound(err) {
		return true
	}
	for err != nil {
		switch typed := err.(type) {
		case *tea.SDKError:
			switch tea.StringValue(typed.Code) {
			case "BackupSetNotFound", "InvalidBackupSet.NotMatched", "InvalidDBInstanceId.NotFound", "DBS.AliyunInstanceNotFound":
				return true
			}
			return false
		case *errs.ComplexError:
			err = typed.Cause
		case interface{ Unwrap() error }:
			err = typed.Unwrap()
		default:
			return false
		}
	}
	return false
}
