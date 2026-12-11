// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package clickhouse

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// clickHouseEnterpriseDBClusterAccountDefaultDeletionPolicy is the schema
// default of `deletion_policy`. The policy is provider-local and never
// returned by the API, so Import and Read seed the default instead of
// leaving it empty and planning a spurious update after an import.
const clickHouseEnterpriseDBClusterAccountDefaultDeletionPolicy = "DELETE"

func ResourceClickHouseEnterpriseDBClusterAccount() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudClickHouseEnterpriseDBClusterAccountCreate,
		Read:   resourceAliCloudClickHouseEnterpriseDBClusterAccountRead,
		Update: resourceAliCloudClickHouseEnterpriseDBClusterAccountUpdate,
		Delete: resourceAliCloudClickHouseEnterpriseDBClusterAccountDelete,
		Importer: &schema.ResourceImporter{
			State: func(d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
				// `deletion_policy` only rides the provider-local delete
				// decision; seed the default so the post-import plan stays
				// clean even before the first Read refresh.
				if err := d.Set("deletion_policy", clickHouseEnterpriseDBClusterAccountDefaultDeletionPolicy); err != nil {
					return nil, err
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
			"account": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"account_type": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"db_instance_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"deletion_policy": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      clickHouseEnterpriseDBClusterAccountDefaultDeletionPolicy,
				ValidateFunc: validation.StringInSlice([]string{clickHouseEnterpriseDBClusterAccountDefaultDeletionPolicy, "ABANDON"}, false),
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"dml_auth_setting": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"ddl_authority": {
							Type:     schema.TypeBool,
							Required: true,
						},
						"dml_authority": {
							Type:     schema.TypeInt,
							Required: true,
						},
						"allow_dictionaries": {
							Type:     schema.TypeList,
							Optional: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"allow_databases": {
							Type:     schema.TypeList,
							Optional: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
					},
				},
			},
			"password": {
				Type:      schema.TypeString,
				Required:  true,
				Sensitive: true,
			},
		},
	}
}

func resourceAliCloudClickHouseEnterpriseDBClusterAccountCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*connectivity.AliyunClient)

	action := "CreateAccount"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	if v, ok := d.GetOk("account"); ok {
		request["Account"] = v
	}
	if v, ok := d.GetOk("db_instance_id"); ok {
		request["DBInstanceId"] = v
	}
	request["RegionId"] = client.RegionId

	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}
	request["Password"] = d.Get("password")
	objectDataLocalMap := make(map[string]interface{})

	if v := d.Get("dml_auth_setting"); !helper.IsNil(v) {
		allowDatabases1, _ := jsonpath.Get("$[0].allow_databases", v)
		if allowDatabases1 != nil && allowDatabases1 != "" {
			objectDataLocalMap["AllowDatabases"] = allowDatabases1
		}
		dmlAuthority1, _ := jsonpath.Get("$[0].dml_authority", v)
		if dmlAuthority1 != nil && dmlAuthority1 != "" {
			objectDataLocalMap["DmlAuthority"] = dmlAuthority1
		}
		ddlAuthority1, _ := jsonpath.Get("$[0].ddl_authority", v)
		if ddlAuthority1 != nil && ddlAuthority1 != "" {
			objectDataLocalMap["DdlAuthority"] = ddlAuthority1
		}
		allowDictionaries1, _ := jsonpath.Get("$[0].allow_dictionaries", v)
		if allowDictionaries1 != nil && allowDictionaries1 != "" {
			objectDataLocalMap["AllowDictionaries"] = allowDictionaries1
		}

		objectDataLocalMapJson, err := json.Marshal(objectDataLocalMap)
		if err != nil {
			return errs.WrapError(err)
		}
		request["DmlAuthSetting"] = string(objectDataLocalMapJson)
	}

	request["AccountType"] = d.Get("account_type")
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("clickhouse", "2023-05-22", action, query, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_click_house_enterprise_db_cluster_account", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprintf("%v:%v", request["DBInstanceId"], request["Account"]))

	return resourceAliCloudClickHouseEnterpriseDBClusterAccountRead(d, meta)
}

func resourceAliCloudClickHouseEnterpriseDBClusterAccountRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	clickHouseServiceV2 := NewService(client)

	objectRaw, err := clickHouseServiceV2.DescribeClickHouseEnterpriseDBClusterAccount(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_click_house_enterprise_db_cluster_account DescribeClickHouseEnterpriseDBClusterAccount Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	dmlAuthSettingMaps := make([]map[string]interface{}, 0)
	dmlAuthSettingMap := make(map[string]interface{})

	dmlAuthSettingMap["ddl_authority"] = objectRaw["DdlAuthority"]
	dmlAuthSettingMap["dml_authority"] = objectRaw["DmlAuthority"]

	allowDatabasesRaw, _ := jsonpath.Get("$.AllowDatabases", objectRaw)
	if allowDatabasesRaw != nil {
		allowDatabasesFiltered := make([]interface{}, 0)
		for _, allowDatabase := range allowDatabasesRaw.([]interface{}) {
			if fmt.Sprint(allowDatabase) != "system" {
				allowDatabasesFiltered = append(allowDatabasesFiltered, allowDatabase)
			}
		}
		dmlAuthSettingMap["allow_databases"] = allowDatabasesFiltered
	}
	allowDictionariesRaw, _ := jsonpath.Get("$.AllowDictionaries", objectRaw)
	dmlAuthSettingMap["allow_dictionaries"] = allowDictionariesRaw
	dmlAuthSettingMaps = append(dmlAuthSettingMaps, dmlAuthSettingMap)
	if err := d.Set("dml_auth_setting", dmlAuthSettingMaps); err != nil {
		return err
	}

	objectRaw, err = clickHouseServiceV2.DescribeEnterpriseDBClusterAccountDescribeAccounts(d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}

	d.Set("account_type", convertClickHouseEnterpriseDBClusterAccountDataAccountsAccountTypeResponse(objectRaw["AccountType"]))
	d.Set("description", objectRaw["Description"])
	d.Set("account", objectRaw["Account"])

	parts := strings.Split(d.Id(), ":")
	d.Set("db_instance_id", parts[0])

	// `deletion_policy` is provider-local and never returned by the API; seed
	// the default so states created or imported before it was tracked keep a
	// clean plan too. An explicit value in the state, including ABANDON, is
	// preserved untouched so the delete-side opt-out survives refreshes.
	if d.Get("deletion_policy").(string) == "" {
		d.Set("deletion_policy", clickHouseEnterpriseDBClusterAccountDefaultDeletionPolicy)
	}

	return nil
}

func resourceAliCloudClickHouseEnterpriseDBClusterAccountUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	d.Partial(true)

	var err error
	parts := strings.Split(d.Id(), ":")
	action := "ModifyAccountAuthority"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["Account"] = parts[1]
	request["DBInstanceId"] = parts[0]
	request["RegionId"] = client.RegionId
	if d.HasChange("dml_auth_setting") {
		update = true
	}
	objectDataLocalMap := make(map[string]interface{})

	if v := d.Get("dml_auth_setting"); v != nil {
		allowDatabases1, _ := jsonpath.Get("$[0].allow_databases", d.Get("dml_auth_setting"))
		if allowDatabases1 != nil && (d.HasChange("dml_auth_setting.0.allow_databases") || allowDatabases1 != "") {
			objectDataLocalMap["AllowDatabases"] = allowDatabases1
		}
		dmlAuthority1, _ := jsonpath.Get("$[0].dml_authority", v)
		if dmlAuthority1 != nil && (d.HasChange("dml_auth_setting.0.dml_authority") || dmlAuthority1 != "") {
			objectDataLocalMap["DmlAuthority"] = dmlAuthority1
		}
		ddlAuthority1, _ := jsonpath.Get("$[0].ddl_authority", v)
		if ddlAuthority1 != nil && (d.HasChange("dml_auth_setting.0.ddl_authority") || ddlAuthority1 != "") {
			objectDataLocalMap["DdlAuthority"] = ddlAuthority1
		}
		allowDictionaries1, _ := jsonpath.Get("$[0].allow_dictionaries", d.Get("dml_auth_setting"))
		if allowDictionaries1 != nil && (d.HasChange("dml_auth_setting.0.allow_dictionaries") || allowDictionaries1 != "") {
			objectDataLocalMap["AllowDictionaries"] = allowDictionaries1
		}

		objectDataLocalMapJson, err := json.Marshal(objectDataLocalMap)
		if err != nil {
			return errs.WrapError(err)
		}
		request["DmlAuthSetting"] = string(objectDataLocalMapJson)
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("clickhouse", "2023-05-22", action, query, request, true)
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
	action = "ModifyAccountDescription"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["Account"] = parts[1]
	request["DBInstanceId"] = parts[0]
	request["RegionId"] = client.RegionId
	if d.HasChange("description") {
		update = true
	}
	request["Description"] = d.Get("description")
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("clickhouse", "2023-05-22", action, query, request, true)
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
	action = "ResetAccountPassword"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["Account"] = parts[1]
	request["DBInstanceId"] = parts[0]
	request["RegionId"] = client.RegionId
	if d.HasChange("password") {
		update = true
	}
	request["Password"] = d.Get("password")
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("clickhouse", "2023-05-22", action, query, request, true)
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

	d.Partial(false)
	return resourceAliCloudClickHouseEnterpriseDBClusterAccountRead(d, meta)
}

func resourceAliCloudClickHouseEnterpriseDBClusterAccountDelete(d *schema.ResourceData, meta interface{}) error {
	// The provider-local deletion_policy is checked before anything else so
	// that an explicit ABANDON recorded in the prior state never reaches the
	// DeleteAccount request. See clickHouseEnterpriseDBClusterAccountAbandonDelete
	// for the contract.
	if clickHouseEnterpriseDBClusterAccountAbandonDelete(d) {
		return nil
	}

	client := meta.(*connectivity.AliyunClient)
	parts := strings.Split(d.Id(), ":")
	action := "DeleteAccount"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["Account"] = parts[1]
	request["DBInstanceId"] = parts[0]
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("clickhouse", "2023-05-22", action, query, request, true)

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
		if clickHouseEnterpriseDBClusterAccountCollectedWithCluster(fmt.Sprint(d.Get("account_type")), err) {
			return clickHouseEnterpriseDBClusterAccountStandaloneDeleteRejected(parts, err)
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}

// clickHouseEnterpriseDBClusterAccountAbandonDelete reports whether the
// account is opted out of the DeleteAccount call through the provider-local
// deletion_policy. Only an explicit ABANDON recorded in the prior state
// abandons the account: Delete then returns success before calling
// DeleteAccount, which removes the account from the Terraform state while the
// cloud account keeps existing. The policy is never sent to the cloud side
// and changing it on an existing account only updates the state in place
// without any account mutation API, so a customer applies ABANDON once (or
// declares it at creation) and a later removal of the resource block, or a
// whole-stack terraform destroy, skips the account delete; the privileged
// account is then collected together with its cluster once the cluster is
// released, and it stays live and untracked if only the account block is
// removed or the cluster release fails. The default DELETE, including a
// missing value in state written before the field existed, keeps calling
// DeleteAccount and keeps the standalone-delete protection of a SuperAccount.
func clickHouseEnterpriseDBClusterAccountAbandonDelete(d *schema.ResourceData) bool {
	return d.Get("deletion_policy") == "ABANDON"
}

// clickHouseEnterpriseDBClusterAccountStandaloneDeleteRejected turns a
// DeleteAccount call that the cloud side rejected with IncorrectAccountType
// for a SuperAccount into an explicit delete failure. A SuperAccount cannot
// be deleted on its own: the cloud side only collects it together with its
// cluster, so a delete while the cluster is retained is a rejection, not a
// completed deletion. Per the governance ruling of Aone 89713150 the
// rejected delete is reported as a failed delete with recovery guidance
// instead of silently detaching the resource from the Terraform state:
// returning the error keeps the resource in the state, which matches the
// cloud side where the account still exists, and the original 403 rejection
// with its RequestId stays the error cause. Releasing the cluster, either
// by destroying the alicloud_click_house_enterprise_db_cluster resource or
// out of band, removes the account on the cloud side, and the next refresh
// then removes the resource from the state through the regular not-found
// path of the account read.
func clickHouseEnterpriseDBClusterAccountStandaloneDeleteRejected(parts []string, deleteErr error) error {
	return errs.WrapErrorf(deleteErr, "the SuperAccount %s on cluster %s cannot be deleted on its own: the cloud side only collects it together with its cluster, so the delete failed and the account is kept in the Terraform state. Release the cluster first (destroy the alicloud_click_house_enterprise_db_cluster resource or release the cluster out of band) and refresh the state: once the cluster is released the account is removed on the cloud side and the resource is removed from the state through the regular not-found path", parts[1], parts[0])
}

// clickHouseEnterpriseDBClusterAccountCollectedWithCluster reports whether a
// failed DeleteAccount call means the account is collected together with its
// cluster instead of being deletable on its own. The cloud side rejects
// deleting a SuperAccount on its own (403 IncorrectAccountType) and
// cascade-cleans it when the cluster is deleted. Only a SuperAccount whose
// DeleteAccount error code matches IncorrectAccountType exactly is classified
// as such; other 403 or error codes keep failing, and NormalAccount deletion
// is unchanged.
func clickHouseEnterpriseDBClusterAccountCollectedWithCluster(accountType string, err error) bool {
	if accountType != "SuperAccount" {
		return false
	}
	return errs.IsExpectedErrors(err, []string{"IncorrectAccountType"})
}

func convertClickHouseEnterpriseDBClusterAccountDataAccountsAccountTypeResponse(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "1":
		return "NormalAccount"
	case "6":
		return "SuperAccount"
	}
	return source
}
