// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package threatdetection

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/tidwall/sjson"
)

func resourceAliCloudThreatDetectionAssetBind() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudThreatDetectionAssetBindCreate,
		Read:   resourceAliCloudThreatDetectionAssetBindRead,
		Update: resourceAliCloudThreatDetectionAssetBindUpdate,
		Delete: resourceAliCloudThreatDetectionAssetBindDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"auth_version": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"update_if_necessary": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"uuid": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
		},
	}
}

func threatDetectionAssetBindResultError(action string, response map[string]interface{}) error {
	value, ok := response["ResultCode"]
	if !ok {
		return nil
	}
	resultCode, err := convert.FormatInt(value)
	if err != nil {
		return err
	}
	if resultCode != 0 {
		return fmt.Errorf("%s returned business failure ResultCode=%d (RequestId: %s)", action, resultCode, fmt.Sprint(response["RequestId"]))
	}
	return nil
}

func resourceAliCloudThreatDetectionAssetBindCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "UpdatePostPaidBindRel"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	objectDataLocalMap := make(map[string]interface{})

	if v, ok := d.GetOkExists("auth_version"); ok {
		objectDataLocalMap["Version"] = v
	}

	if v, ok := d.GetOkExists("uuid"); ok {
		objectDataLocalMap["UuidList"] = v
	}

	BindActionMap := make([]interface{}, 0)
	BindActionMap = append(BindActionMap, objectDataLocalMap)
	request["BindAction"] = BindActionMap

	if v, ok := d.GetOkExists("update_if_necessary"); ok {
		request["UpdateIfNecessary"] = v
	}

	jsonString := convert.ConvertObjectToJsonString(request)
	jsonString, _ = sjson.Set(jsonString, "BindAction.0.UuidList.0", d.Get("uuid"))
	_ = json.Unmarshal([]byte(jsonString), &request)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Sas", "2018-12-03", action, query, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_threat_detection_asset_bind", action, errs.AlibabaCloudSdkGoERROR)
	}
	if err := threatDetectionAssetBindResultError(action, response); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_threat_detection_asset_bind", action, errs.AlibabaCloudSdkGoERROR)
	}

	id, _ := jsonpath.Get("BindAction[0].UuidList[0]", request)
	d.SetId(fmt.Sprint(id))

	return resourceAliCloudThreatDetectionAssetBindRead(d, meta)
}

func resourceAliCloudThreatDetectionAssetBindRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	threatDetectionServiceV2 := ServiceV2{client}

	objectRaw, err := threatDetectionServiceV2.DescribeThreatDetectionAssetBind(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_threat_detection_asset_bind DescribeThreatDetectionAssetBind Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("auth_version", objectRaw["AuthVersion"])
	d.Set("uuid", objectRaw["Uuid"])

	d.Set("uuid", d.Id())

	return nil
}

func resourceAliCloudThreatDetectionAssetBindUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false

	var err error
	action := "UpdatePostPaidBindRel"
	request = make(map[string]interface{})
	query = make(map[string]interface{})

	objectDataLocalMap := make(map[string]interface{})

	if d.HasChange("auth_version") {
		update = true
		objectDataLocalMap["Version"] = d.Get("auth_version")
	}

	if d.HasChange("uuid") {
		update = true
		objectDataLocalMap["UuidList"] = d.Get("uuid")
	}

	if d.HasChange("update_if_necessary") {
		update = true
		if _, exists := objectDataLocalMap["Version"]; !exists {
			if rawValue, diags := d.GetRawConfigAt(cty.GetAttrPath("auth_version")); !diags.HasError() && rawValue.IsKnown() && !rawValue.IsNull() {
				objectDataLocalMap["Version"] = d.Get("auth_version")
			}
		}
	}

	if update {
		if d.HasChange("update_if_necessary") {
			request["UpdateIfNecessary"] = d.Get("update_if_necessary")
		} else if rawValue, diags := d.GetRawConfigAt(cty.GetAttrPath("update_if_necessary")); !diags.HasError() && rawValue.IsKnown() && !rawValue.IsNull() && rawValue.True() {
			request["UpdateIfNecessary"] = true
		}
	}

	BindActionMap := make([]interface{}, 0)
	BindActionMap = append(BindActionMap, objectDataLocalMap)
	request["BindAction"] = BindActionMap

	jsonString := convert.ConvertObjectToJsonString(request)
	jsonString, _ = sjson.Set(jsonString, "BindAction.0.UuidList.0", d.Id())
	_ = json.Unmarshal([]byte(jsonString), &request)

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Sas", "2018-12-03", action, query, request, true)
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
		if err := threatDetectionAssetBindResultError(action, response); err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return resourceAliCloudThreatDetectionAssetBindRead(d, meta)
}

func resourceAliCloudThreatDetectionAssetBindDelete(d *schema.ResourceData, meta interface{}) error {
	log.Printf("[WARN] Cannot destroy resource AliCloud Resource Asset Bind. Terraform will remove this resource from the state file, however resources may remain.")
	return nil
}
