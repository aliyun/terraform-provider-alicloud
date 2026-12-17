package directmail

import (
	"context"
	"fmt"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"log"
)

func ResourceMailAddress() *schema.Resource {
	return &schema.Resource{
		Create: ResourceMailAddressCreate,
		Read:   ResourceMailAddressRead,
		Update: ResourceMailAddressUpdate,
		Delete: ResourceMailAddressDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		ValidateRawResourceConfigFuncs: []schema.ValidateRawResourceConfigFunc{
			validation.PreferWriteOnlyAttribute(cty.GetAttrPath("password"), cty.GetAttrPath("password_wo")),
		},
		Schema: map[string]*schema.Schema{
			"account_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"sendtype": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"batch", "trigger"}, false),
			},
			"reply_address": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"config_set_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"password": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"password_wo": {
				Type:          schema.TypeString,
				Optional:      true,
				WriteOnly:     true,
				RequiredWith:  []string{"password_wo_version"},
				ConflictsWith: []string{"password"},
			},
			"password_wo_version": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.IntAtLeast(1),
				RequiredWith: []string{"password_wo"},
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func ResourceMailAddressCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	action := "CreateMailAddress"
	request := make(map[string]interface{})
	var err error

	request["AccountName"] = d.Get("account_name")
	request["Sendtype"] = d.Get("sendtype")

	if v, ok := d.GetOk("reply_address"); ok {
		request["ReplyAddress"] = v
	}

	response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutCreate), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPost("Dm", "2015-11-23", action, nil, request, true)
	})

	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_direct_mail_mail_address", action, errs.AlibabaCloudSdkGoERROR)
	}

	mailAddressId := fmt.Sprint(response["MailAddressId"])

	if v, ok := d.GetOk("config_set_id"); ok {
		action = "ConfigSetRelationFromAddress"
		request = make(map[string]interface{})
		request["FromAddress"] = d.Get("account_name")
		request["Id"] = v

		response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutCreate), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			return client.RpcPost("Dm", "2015-11-23", action, nil, request, true)
		})

		logs.AddDebug(action, response, request)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	if v, ok := d.GetOk("password"); ok {
		action = "ModifyMailAddress"
		request = make(map[string]interface{})
		request["MailAddressId"] = mailAddressId
		request["Password"] = v

		response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutCreate), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			return client.RpcPost("Dm", "2015-11-23", action, nil, request, true)
		})

		logs.AddDebug(action, response, request)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	if woValue, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("password_wo"), cty.String); err != nil {
		return errs.WrapError(err)
	} else if !woValue.IsNull() {
		action = "ModifyMailAddress"
		request = make(map[string]interface{})
		request["MailAddressId"] = mailAddressId
		request["Password"] = woValue.AsString()

		response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutCreate), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			return client.RpcPost("Dm", "2015-11-23", action, nil, request, true)
		})

		logs.AddDebug(action, response, request)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	d.SetId(mailAddressId)

	return ResourceMailAddressRead(d, meta)
}

func ResourceMailAddressRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	dmService := NewDmService(client)

	object, err := dmService.DescribeDirectMailMailAddress(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_direct_mail_mail_address dmService.DescribeDirectMailMailAddress Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("account_name", object["AccountName"])
	d.Set("sendtype", object["Sendtype"])
	d.Set("reply_address", object["ReplyAddress"])
	d.Set("config_set_id", object["ConfigSetId"])
	d.Set("status", object["AccountStatus"])

	return nil
}

func ResourceMailAddressUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	var err error

	d.Partial(true)

	update := false
	request := map[string]interface{}{
		"MailAddressId": d.Id(),
	}

	if d.HasChange("reply_address") {
		update = true

		if v, ok := d.GetOk("reply_address"); ok {
			request["ReplyAddress"] = v
		}
	}

	if d.HasChange("password") {
		update = true

		if v, ok := d.GetOk("password"); ok {
			request["Password"] = v
		}
	}

	if d.HasChange("password_wo_version") {
		update = true

		if woValue, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("password_wo"), cty.String); err != nil {
			return errs.WrapError(err)
		} else if !woValue.IsNull() {
			request["Password"] = woValue.AsString()
		}
	}

	if update {
		action := "ModifyMailAddress"

		response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutUpdate), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			return client.RpcPost("Dm", "2015-11-23", action, nil, request, true)
		})

		logs.AddDebug(action, response, request)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	if d.HasChange("config_set_id") {
		oldValue, newValue := d.GetChange("config_set_id")
		oldConfigSetId := oldValue.(string)
		newConfigSetId := newValue.(string)

		if oldConfigSetId != "" {
			action := "ConfigSetCancelRelationFromAddress"

			configSetCancelRelationFromAddressReq := map[string]interface{}{
				"FromAddress": d.Get("account_name"),
				"Id":          oldConfigSetId,
			}

			response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutUpdate), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
				return client.RpcPost("Dm", "2015-11-23", action, nil, configSetCancelRelationFromAddressReq, true)
			})

			logs.AddDebug(action, response, configSetCancelRelationFromAddressReq)

			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}

		if newConfigSetId != "" {
			action := "ConfigSetRelationFromAddress"

			configSetRelationFromAddressReq := map[string]interface{}{
				"FromAddress": d.Get("account_name"),
				"Id":          newConfigSetId,
			}

			response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutUpdate), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
				return client.RpcPost("Dm", "2015-11-23", action, nil, configSetRelationFromAddressReq, true)
			})

			logs.AddDebug(action, response, configSetRelationFromAddressReq)

			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}
	}

	d.Partial(false)

	return ResourceMailAddressRead(d, meta)
}

func ResourceMailAddressDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	action := "DeleteMailAddress"
	var response map[string]interface{}
	var err error

	request := map[string]interface{}{
		"MailAddressId": d.Id(),
	}

	response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutDelete), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPost("Dm", "2015-11-23", action, nil, request, true)
	})

	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidMailAddressId.Malformed"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}
