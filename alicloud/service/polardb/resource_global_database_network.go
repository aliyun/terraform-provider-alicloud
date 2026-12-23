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
			Update: schema.DefaultTimeout(3 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},
		CustomizeDiff: func(_ context.Context, diff *schema.ResourceDiff, _ interface{}) error {
			if diff.Id() == "" {
				return nil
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

	return nil
}

func resourceGlobalDatabaseNetworkUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	var err error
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
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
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
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return resourceGlobalDatabaseNetworkRead(d, meta)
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
