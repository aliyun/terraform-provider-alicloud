package polardb

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

const targetDBClusterIDCreateError = "target_db_cluster_id removes a standby cluster from an existing global database network and cannot be set when creating a new global database network"
const targetDBClusterIDSameAsPrimaryError = "target_db_cluster_id must differ from db_cluster_id: the primary cluster of a global database network cannot be removed"

func ResourceGlobalDatabaseNetwork() *schema.Resource {
	return &schema.Resource{
		Create: resourceGlobalDatabaseNetworkCreate,
		Read:   resourceGlobalDatabaseNetworkRead,
		Update: resourceGlobalDatabaseNetworkUpdate,
		Delete: resourceGlobalDatabaseNetworkDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
			Update: schema.DefaultTimeout(10 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},
		CustomizeDiff: func(_ context.Context, diff *schema.ResourceDiff, _ interface{}) error {
			if diff.Id() == "" {
				if !diff.GetRawConfig().IsNull() {
					rawTarget, diagnostics := diff.GetRawConfigAt(cty.GetAttrPath("target_db_cluster_id"))
					if diagnostics.HasError() {
						return errs.WrapError(fmt.Errorf("error retrieving target_db_cluster_id from configuration: %s", diagnostics[0].Summary))
					}
					if !rawTarget.IsNull() && (!rawTarget.IsKnown() || rawTarget.AsString() != "") {
						return fmt.Errorf("%s", targetDBClusterIDCreateError)
					}
					return nil
				}
				if v, ok := diff.GetOk("target_db_cluster_id"); ok && v.(string) != "" {
					return fmt.Errorf("%s", targetDBClusterIDCreateError)
				}
				return nil
			}
			if primaryClusterId, ok := diff.Get("db_cluster_id").(string); ok && primaryClusterId != "" {
				if targetClusterId, ok := diff.Get("target_db_cluster_id").(string); ok && targetClusterId == primaryClusterId {
					return fmt.Errorf("%s", targetDBClusterIDSameAsPrimaryError)
				}
			}
			previous, current := diff.GetChange("gdn_version")
			previousValue, _ := previous.(string)
			currentValue, _ := current.(string)
			if previousValue == "" && !diff.GetRawConfig().IsNull() {
				rawVersion, diagnostics := diff.GetRawConfigAt(cty.GetAttrPath("gdn_version"))
				if diagnostics.HasError() {
					return errs.WrapError(fmt.Errorf("error retrieving gdn_version from configuration: %s", diagnostics[0].Summary))
				}
				if !rawVersion.IsNull() && (!rawVersion.IsKnown() || currentValue != "") {
					return fmt.Errorf("cannot determine the current gdn_version for existing resource %s; refresh must read Labels.GDNVersion before setting an explicit version", diff.Id())
				}
			}
			return nil
		},
		Schema: map[string]*schema.Schema{
			"db_cluster_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"enable_global_domain_name": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"force": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"gdn_version": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringIsNotEmpty,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"target_db_cluster_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
		},
	}
}

func resourceGlobalDatabaseNetworkCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	polarDBService := Service{client}
	var response map[string]interface{}
	action := "CreateGlobalDatabaseNetwork"
	request := make(map[string]interface{})
	var err error

	request["DBClusterId"] = d.Get("db_cluster_id")

	if v, ok := d.GetOk("description"); ok {
		request["GDNDescription"] = v
	}

	if v, ok := d.GetOk("gdn_version"); ok {
		request["GDNVersion"] = v.(string)
	}

	enableGlobalDomainName, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("enable_global_domain_name"), cty.Bool)
	if err != nil {
		return errs.WrapError(err)
	}
	if enableGlobalDomainName.IsKnown() && !enableGlobalDomainName.IsNull() {
		request["EnableGlobalDomainName"] = enableGlobalDomainName.True()
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_polardb_global_database_network", action, errs.AlibabaCloudSdkGoERROR)
	}
	d.SetId(fmt.Sprint(response["GDNId"]))

	stateConf := helper.BuildStateConf([]string{"creating"}, []string{"active"}, d.Timeout(schema.TimeoutCreate), 5*time.Minute, polarDBService.PolarDBGlobalDatabaseNetworkRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceGlobalDatabaseNetworkRead(d, meta)
}

func resourceGlobalDatabaseNetworkRead(d *schema.ResourceData, meta interface{}) error {
	return resourceGlobalDatabaseNetworkReadWithPendingTargetPolicy(d, meta, true)
}

func resourceGlobalDatabaseNetworkReadWithPendingTargetPolicy(d *schema.ResourceData, meta interface{}, clearPendingTarget bool) error {
	client := meta.(*client.AliyunClient)
	polarDBService := Service{client}
	object, err := polarDBService.DescribePolarDBGlobalDatabaseNetwork(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	d.Set("db_cluster_id", object["DBClusterId"])
	d.Set("description", object["GDNDescription"])
	if labels, ok := object["Labels"].(map[string]interface{}); ok {
		if v, ok := labels["GDNVersion"]; ok {
			d.Set("gdn_version", fmt.Sprint(v))
		}
	}
	d.Set("status", object["GDNStatus"])
	globalDomainName, _ := object["GlobalDomainName"].(string)
	d.Set("enable_global_domain_name", strings.TrimSpace(globalDomainName) != "")
	if clearPendingTarget {
		if targetClusterId, ok := d.GetOk("target_db_cluster_id"); ok && targetClusterId.(string) != "" {
			present, known := polarDBGlobalDatabaseNetworkMemberPresent(object, targetClusterId.(string))
			if known && present {
				if err := d.Set("target_db_cluster_id", ""); err != nil {
					return errs.WrapError(err)
				}
			}
		}
	}

	return nil
}

func resourceGlobalDatabaseNetworkUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	polarDBService := Service{client}
	if targetClusterId, ok := d.GetOk("target_db_cluster_id"); ok {
		if targetClusterId.(string) == d.Get("db_cluster_id").(string) {
			return errs.WrapError(fmt.Errorf("%s", targetDBClusterIDSameAsPrimaryError))
		}
	}
	operationCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutUpdate))
	defer cancel()
	deadline, _ := operationCtx.Deadline()
	update := false
	request := map[string]interface{}{
		"GDNId": d.Id(),
	}

	if d.HasChange("description") {
		update = true
		if v, ok := d.GetOk("description"); ok {
			request["GDNDescription"] = v
		}
	}

	if d.HasChange("enable_global_domain_name") {
		update = true
		request["EnableGlobalDomainName"] = d.Get("enable_global_domain_name").(bool)
	}

	if update {
		action := "ModifyGlobalDatabaseNetwork"
		response, err := helper.RetryWithPolicy(operationCtx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			if ctxErr := operationCtx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	if d.HasChange("target_db_cluster_id") {
		if v, ok := d.GetOk("target_db_cluster_id"); ok {
			if err := polarDBGlobalDatabaseNetworkRemoveMember(operationCtx, polarDBService, client, d.Id(), v.(string), d.Get("force"), deadline); err != nil {
				return err
			}
		}
	}

	return resourceGlobalDatabaseNetworkReadWithPendingTargetPolicy(d, meta, false)
}

func polarDBGlobalDatabaseNetworkRemoveMember(ctx context.Context, service Service, aliyunClient *client.AliyunClient, gdnId, targetClusterId string, force interface{}, deadline time.Time) error {
	for {
		object, err := service.DescribePolarDBGlobalDatabaseNetworkWithTimeout(ctx, gdnId, aliyunClient.GetRetryTimeout(time.Until(deadline)))
		if err != nil {
			return errs.WrapError(err)
		}
		present, known := polarDBGlobalDatabaseNetworkMemberPresent(object, targetClusterId)
		if fmt.Sprint(object["GDNStatus"]) == "active" {
			if !known {
				return polarDBGlobalDatabaseNetworkMembershipUnknownError(gdnId, targetClusterId)
			}
			if !present {
				return nil
			}
			if err := polarDBGlobalDatabaseNetworkSendRemoveRequest(ctx, aliyunClient, gdnId, targetClusterId, force, deadline); err != nil {
				return err
			}
			return polarDBGlobalDatabaseNetworkWaitMemberRemoved(ctx, service, aliyunClient, gdnId, targetClusterId, deadline)
		}
		if err := polarDBGlobalDatabaseNetworkWaitActive(ctx, service, aliyunClient, gdnId, deadline); err != nil {
			return err
		}
	}
}

func polarDBGlobalDatabaseNetworkSendRemoveRequest(ctx context.Context, aliyunClient *client.AliyunClient, gdnId, targetClusterId string, force interface{}, deadline time.Time) error {
	action := "RemoveDBClusterFromGDN"
	request := map[string]interface{}{
		"GDNId":       gdnId,
		"DBClusterId": targetClusterId,
		"Force":       force,
	}
	response, err := helper.RetryWithPolicy(ctx, aliyunClient.GetRetryTimeout(time.Until(deadline)), helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return aliyunClient.RpcPost("polardb", "2017-08-01", action, nil, request, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, gdnId, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

func polarDBGlobalDatabaseNetworkWaitActive(ctx context.Context, service Service, aliyunClient *client.AliyunClient, gdnId string, deadline time.Time) error {
	stateConf := helper.BuildStateConf([]string{"removing_member", "creating", "locked"}, []string{"active"}, time.Until(deadline), 2*time.Second, func() (interface{}, string, error) {
		object, err := service.DescribePolarDBGlobalDatabaseNetworkWithTimeout(ctx, gdnId, aliyunClient.GetRetryTimeout(time.Until(deadline)))
		if err != nil {
			return nil, "", errs.WrapError(err)
		}
		return object, fmt.Sprint(object["GDNStatus"]), nil
	})
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, gdnId)
	}
	return nil
}

func polarDBGlobalDatabaseNetworkWaitMemberRemoved(ctx context.Context, service Service, aliyunClient *client.AliyunClient, gdnId, targetClusterId string, deadline time.Time) error {
	stateConf := helper.BuildStateConf([]string{"removing_member", "creating", "locked", "active"}, []string{"removed"}, time.Until(deadline), 2*time.Second, func() (interface{}, string, error) {
		object, err := service.DescribePolarDBGlobalDatabaseNetworkWithTimeout(ctx, gdnId, aliyunClient.GetRetryTimeout(time.Until(deadline)))
		if err != nil {
			return nil, "", errs.WrapError(err)
		}
		status := fmt.Sprint(object["GDNStatus"])
		if status != "active" {
			return object, status, nil
		}
		present, known := polarDBGlobalDatabaseNetworkMemberPresent(object, targetClusterId)
		if !known {
			return nil, "", polarDBGlobalDatabaseNetworkMembershipUnknownError(gdnId, targetClusterId)
		}
		if !present {
			return object, "removed", nil
		}
		return object, "active", nil
	})
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, gdnId)
	}
	return nil
}

func polarDBGlobalDatabaseNetworkMembershipUnknownError(gdnId, targetClusterId string) error {
	return errs.WrapErrorf(fmt.Errorf("cannot determine whether %s is still a member of global database network %s because DBClusters is missing or unreadable", targetClusterId, gdnId), errs.DefaultErrorMsg, gdnId, "DescribeGlobalDatabaseNetwork", errs.AlibabaCloudSdkGoERROR)
}

func polarDBGlobalDatabaseNetworkMemberPresent(object map[string]interface{}, targetClusterId string) (bool, bool) {
	clusters, ok := object["DBClusters"].([]interface{})
	if !ok {
		return false, false
	}
	unknown := false
	for _, item := range clusters {
		cluster, ok := item.(map[string]interface{})
		if !ok {
			unknown = true
			continue
		}
		if fmt.Sprint(cluster["DBClusterId"]) == targetClusterId {
			return true, true
		}
	}
	return false, !unknown
}

func resourceGlobalDatabaseNetworkDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	polarDBService := Service{client}
	action := "DeleteGlobalDatabaseNetwork"
	var response map[string]interface{}
	var err error
	request := map[string]interface{}{
		"GDNId": d.Id(),
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
		if err != nil {
			if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"MemberNumber.NotSupport"}) {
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

	stateConf := helper.BuildStateConf([]string{"deleting"}, []string{}, d.Timeout(schema.TimeoutDelete), 3*time.Minute, polarDBService.PolarDBGlobalDatabaseNetworkRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}
