// Package hbr. This file is generated automatically. Please do not modify it manually, thank you!
package hbr

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func validateHbrCrossAccountConfiguration(crossAccountType, roleName, alias string) error {
	if crossAccountType == "" {
		crossAccountType = "CROSS_ACCOUNT"
	}
	switch crossAccountType {
	case "CROSS_ACCOUNT":
		if roleName == "" {
			return fmt.Errorf("cross_account_role_name is required when cross_account_type is CROSS_ACCOUNT")
		}
		if alias == "" {
			return fmt.Errorf("alias is required when cross_account_type is CROSS_ACCOUNT")
		}
	case "CROSS_ACCOUNT_BY_RD":
		if roleName != "" {
			return fmt.Errorf("cross_account_role_name is not supported when cross_account_type is CROSS_ACCOUNT_BY_RD")
		}
		if alias != "" {
			return fmt.Errorf("alias is not supported when cross_account_type is CROSS_ACCOUNT_BY_RD")
		}
	}
	return nil
}

func ResourceCrossAccount() *schema.Resource {
	return &schema.Resource{
		Create: ResourceCrossAccountCreate,
		Read:   ResourceCrossAccountRead,
		Delete: ResourceCrossAccountDelete,
		CustomizeDiff: func(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
			rawConfig := d.GetRawConfig()
			if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() {
				return nil
			}
			typeValue := rawConfig.GetAttr("cross_account_type")
			roleValue := rawConfig.GetAttr("cross_account_role_name")
			aliasValue := rawConfig.GetAttr("alias")
			if !typeValue.IsKnown() || !roleValue.IsKnown() || !aliasValue.IsKnown() {
				return nil
			}
			rawState := d.GetRawState()
			stateAttr := func(value cty.Value, name string) cty.Value {
				if value.IsNull() && !rawState.IsNull() && rawState.Type().IsObjectType() {
					return rawState.GetAttr(name)
				}
				return value
			}
			typeValue = stateAttr(typeValue, "cross_account_type")
			crossAccountType := "CROSS_ACCOUNT"
			if !typeValue.IsNull() {
				crossAccountType = typeValue.AsString()
			}
			if crossAccountType == "CROSS_ACCOUNT" {
				roleValue = stateAttr(roleValue, "cross_account_role_name")
				aliasValue = stateAttr(aliasValue, "alias")
			}
			roleName := ""
			if !roleValue.IsNull() {
				roleName = roleValue.AsString()
			}
			alias := ""
			if !aliasValue.IsNull() {
				alias = aliasValue.AsString()
			}
			return validateHbrCrossAccountConfiguration(crossAccountType, roleName, alias)
		},
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"alias": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"create_time": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"cross_account_role_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"cross_account_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"CROSS_ACCOUNT", "CROSS_ACCOUNT_BY_RD"}, false),
			},
			"cross_account_user_id": {
				Type:     schema.TypeInt,
				Required: true,
				ForceNew: true,
			},
		},
	}
}

func ResourceCrossAccountCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "AddCrossAccount"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	crossAccountType := d.Get("cross_account_type").(string)
	if crossAccountType == "" {
		crossAccountType = "CROSS_ACCOUNT"
	}
	if err := validateHbrCrossAccountConfiguration(crossAccountType, d.Get("cross_account_role_name").(string), d.Get("alias").(string)); err != nil {
		return err
	}
	request["CrossAccountType"] = crossAccountType
	if v, ok := d.GetOk("cross_account_user_id"); ok {
		request["CrossAccountUserId"] = v
	}
	if v, ok := d.GetOk("cross_account_role_name"); ok {
		request["CrossAccountRoleName"] = v
	}

	if v, ok := d.GetOk("alias"); ok {
		request["Alias"] = v
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("hbr", "2017-09-08", action, query, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_hbr_cross_account", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprintf("%v:%v", d.Get("cross_account_user_id"), d.Get("cross_account_role_name")))

	return ResourceCrossAccountRead(d, meta)
}

func ResourceCrossAccountRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	hbrServiceV2 := HbrServiceV2{client}

	objectRaw, err := hbrServiceV2.DescribeHbrCrossAccount(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_hbr_cross_account DescribeHbrCrossAccount Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	if objectRaw["Alias"] != nil && objectRaw["CrossAccountType"] != "CROSS_ACCOUNT_BY_RD" {
		d.Set("alias", objectRaw["Alias"])
	} else if strings.HasSuffix(d.Id(), ":") {
		d.Set("alias", "")
	}
	if objectRaw["CreatedTime"] != nil {
		d.Set("create_time", objectRaw["CreatedTime"])
	}
	if objectRaw["CrossAccountRoleName"] != nil {
		d.Set("cross_account_role_name", objectRaw["CrossAccountRoleName"])
	} else if strings.HasSuffix(d.Id(), ":") {
		d.Set("cross_account_role_name", "")
	}
	if objectRaw["CrossAccountUserId"] != nil {
		d.Set("cross_account_user_id", objectRaw["CrossAccountUserId"])
	}
	if objectRaw["CrossAccountType"] != nil {
		d.Set("cross_account_type", objectRaw["CrossAccountType"])
	}

	return nil
}

func ResourceCrossAccountDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	parts := strings.Split(d.Id(), ":")
	if len(parts) != 2 {
		return fmt.Errorf("invalid CrossAccount ID %q; expected <cross_account_user_id>:<cross_account_role_name>", d.Id())
	}
	action := "DeleteCrossAccount"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["CrossAccountUserId"] = parts[0]
	roleName := d.Get("cross_account_role_name").(string)
	if roleName == "" {
		roleName = parts[1]
	}
	request["CrossAccountRoleName"] = roleName
	crossAccountType := d.Get("cross_account_type").(string)
	if crossAccountType != "" {
		request["CrossAccountType"] = crossAccountType
	}

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("hbr", "2017-09-08", action, query, request, true)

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
