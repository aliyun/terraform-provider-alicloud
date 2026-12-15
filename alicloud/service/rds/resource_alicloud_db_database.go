// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package rds

import (
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAliCloudRdsDatabase() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudRdsDatabaseCreate,
		Read:   resourceAliCloudRdsDatabaseRead,
		Update: resourceAliCloudRdsDatabaseUpdate,
		Delete: resourceAliCloudRdsDatabaseDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"instance_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"data_base_name": {
				Type:          schema.TypeString,
				Optional:      true,
				ForceNew:      true,
				Computed:      true,
				ValidateFunc:  validation.StringMatch(regexp.MustCompile(`^[a-z][a-z0-9_-]*[a-z0-9]$`), "The name can consist of lowercase letters, numbers, underscores, and middle lines, and must begin with letters and end with letters or numbers"),
				ConflictsWith: []string{"name"},
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"name": {
				Type:          schema.TypeString,
				ForceNew:      true,
				Optional:      true,
				Computed:      true,
				ValidateFunc:  validation.StringMatch(regexp.MustCompile(`^[a-z][a-z0-9_-]*[a-z0-9]$`), "The name can consist of lowercase letters, numbers, underscores, and middle lines, and must begin with letters and end with letters or numbers"),
				Deprecated:    "Field 'name' has been deprecated from provider version 1.266.0. New field 'data_base_name' instead.",
				ConflictsWith: []string{"data_base_name"},
			},
			"character_set": {
				Type:     schema.TypeString,
				Optional: true,
				Default:  "utf8",
				ForceNew: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if strings.ToLower(old) == strings.ToLower(new) {
						return true
					}
					newArray := strings.Split(new, ",")
					oldArray := strings.Split(old, ",")
					if d.Id() != "" && len(oldArray) > 1 && len(newArray) == 1 && strings.ToLower(newArray[0]) == strings.ToLower(oldArray[0]) {
						return true
					}
					/*
					  SQLServer creates a database, when a non native engine character set is passed in, the SDK will assign the default character set.
					*/
					if old == "Chinese_PRC_CI_AS" && new == "utf8" {
						return true
					}
					return false
				},
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"account_name": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"account_privilege": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				RequiredWith: []string{"account_name"},
				ValidateFunc: validation.StringInSlice([]string{"ReadOnly", "ReadWrite", "DDLOnly", "DMLOnly", "DBOwner"}, false),
			},
			"collation_name": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
		},
	}
}

func resourceAliCloudRdsDatabaseCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*connectivity.AliyunClient)

	action := "CreateDatabase"
	var request map[string]interface{}
	var response map[string]interface{}
	var err error
	request = make(map[string]interface{})
	if v, ok := d.GetOk("instance_id"); ok {
		request["DBInstanceId"] = v
	}

	if v, ok := d.GetOk("data_base_name"); ok {
		request["DBName"] = v
	} else if v, ok := d.GetOk("name"); ok {
		request["DBName"] = v
	} else {
		return errs.WrapError(errs.Error(`[ERROR] Argument "name" or "data_base_name" must be set one!`))
	}
	request["RegionId"] = client.RegionId

	if v, ok := d.GetOk("character_set"); ok {
		request["CharacterSetName"] = v
	}
	if v, ok := d.GetOk("description"); ok {
		request["DBDescription"] = v
	}
	if v, ok := d.GetOk("collation_name"); ok {
		request["CollationName"] = v
	}
	if v, ok := d.GetOk("account_name"); ok {
		request["AccountName"] = v
	}
	if v, ok := d.GetOk("account_privilege"); ok {
		request["AccountPrivilege"] = v
	}

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"OperationDenied.OutofUsage", "OperationDenied.DBInstanceStatus", "OperationDenied.DBClusterStatus", "OperationDenied.DBStatus", "InternalError"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_db_database", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprintf("%v:%v", request["DBInstanceId"], request["DBName"]))

	return resourceAliCloudRdsDatabaseRead(d, meta)
}

func resourceAliCloudRdsDatabaseRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	rdsServiceV2 := RdsServiceV2{client}

	objectRaw, err := rdsServiceV2.DescribeRdsDatabase(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_db_database DescribeRdsDatabase Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("description", objectRaw["DBDescription"])
	d.Set("status", objectRaw["DBStatus"])
	d.Set("data_base_name", objectRaw["DBName"])
	d.Set("name", objectRaw["DBName"])
	d.Set("instance_id", objectRaw["DBInstanceId"])

	if string(PostgreSQL) == objectRaw["Engine"] {
		var strArray = []string{objectRaw["CharacterSetName"].(string), objectRaw["Collate"].(string), objectRaw["Ctype"].(string)}
		postgreSQLCharacterSet := strings.Join(strArray, ",")
		d.Set("character_set", postgreSQLCharacterSet)
	} else {
		d.Set("character_set", objectRaw["CharacterSetName"])
	}
	return nil
}

func resourceAliCloudRdsDatabaseUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false

	var err error
	parts := strings.Split(d.Id(), ":")
	action := "ModifyDBDescription"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["DBInstanceId"] = parts[0]
	request["DBName"] = parts[1]
	request["RegionId"] = client.RegionId
	request["SourceIp"] = client.SourceIp

	if d.HasChange("description") {
		update = true
		request["DBDescription"] = d.Get("description")
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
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
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return resourceAliCloudRdsDatabaseRead(d, meta)
}

func resourceAliCloudRdsDatabaseDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*connectivity.AliyunClient)
	rdsService := RdsService{client}
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	action := "DeleteDatabase"
	request := map[string]interface{}{
		"RegionId":     client.RegionId,
		"DBInstanceId": parts[0],
		"DBName":       parts[1],
		"SourceIp":     client.SourceIp,
	}
	// The delete retries and completion waiter share the configured timeout.
	deadline := time.Now().Add(d.Timeout(schema.TimeoutDelete))
	deleted := false
	err = retry.Retry(time.Until(deadline), func() *retry.RetryError {
		instance, parentErr := rdsService.describeRdsParentInstance(parts[0], 0)
		if parentErr != nil {
			if errs.NotFoundError(parentErr) {
				return nil
			}
			if isRdsRetryableQueryError(parentErr) {
				return retry.RetryableError(parentErr)
			}
			return retry.NonRetryableError(parentErr)
		}
		if instance["DBInstanceStatus"] != "Running" {
			// Deleting is in progress; only confirmed absence completes deletion.
			return retry.RetryableError(fmt.Errorf("parent instance status is %v", instance["DBInstanceStatus"]))
		}
		response, deleteErr := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if deleteErr == nil {
			logs.AddDebug(action, response, request)
			deleted = true
			return nil
		}
		if errs.NotFoundError(deleteErr) || rdsErrorHasCode(deleteErr, "InvalidDBInstanceId.NotFound", "InvalidDBInstanceName.NotFound", "InvalidDBName.NotFound") {
			return nil
		}
		if errs.IsExpectedErrors(deleteErr, []string{"OperationDenied.DBInstanceStatus", "OperationDenied.ReadDBInstanceStatus", "IncorrectDBInstanceState"}) {
			confirmed := rdsService.confirmRdsChildError(parts[0], deleteErr)
			if errs.NotFoundError(confirmed) {
				return nil
			}
			if confirmed != deleteErr && !isRdsRetryableQueryError(confirmed) {
				return retry.NonRetryableError(confirmed)
			}
			return retry.RetryableError(confirmed)
		}
		if helper.NeedRetry(deleteErr) {
			return retry.RetryableError(deleteErr)
		}
		return retry.NonRetryableError(errs.WrapErrorf(deleteErr, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR))
	})
	if err != nil {
		if !time.Now().Before(deadline) {
			return errs.WrapErrorf(err, "timeout deleting RDS database %s", d.Id())
		}
		return errs.WrapError(err)
	}
	if !deleted {
		return nil
	}
	return errs.WrapError(rdsService.waitForDBDatabaseUntil(d.Id(), Deleted, deadline))
}
