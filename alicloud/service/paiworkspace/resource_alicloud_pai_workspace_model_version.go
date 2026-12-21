// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package paiworkspace

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func ResourcePaiWorkspaceModelVersion() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudPaiWorkspaceModelVersionCreate,
		Read:   resourceAliCloudPaiWorkspaceModelVersionRead,
		Update: resourceAliCloudPaiWorkspaceModelVersionUpdate,
		Delete: resourceAliCloudPaiWorkspaceModelVersionDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"approval_status": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"distillation_spec": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringIsJSON,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					equal, _ := helper.CompareJsonTemplateAreEquivalent(old, new)
					return equal
				},
				StateFunc: func(v interface{}) string {
					jsonString, _ := validators.NormalizeJsonString(v)
					return jsonString
				},
			},
			// lintignore: S006
			"extra_info": {
				Type:     schema.TypeMap,
				Optional: true,
			},
			"format_type": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"framework_type": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			// lintignore: S006
			"inference_spec": {
				Type:     schema.TypeMap,
				Optional: true,
			},
			"labels": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"value": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"key": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
			// lintignore: S006
			"metrics": {
				Type:     schema.TypeMap,
				Optional: true,
			},
			"model_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"options": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"source_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"source_type": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			// lintignore: S006
			"training_spec": {
				Type:     schema.TypeMap,
				Optional: true,
			},
			"uri": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"version_description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"version_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
		},
	}
}

func resourceAliCloudPaiWorkspaceModelVersionCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	ModelId := d.Get("model_id")
	action := fmt.Sprintf("/api/v1/models/%s/versions", ModelId)
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	body := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	if v, ok := d.GetOk("version_name"); ok {
		request["VersionName"] = v
	}

	if v, ok := d.GetOk("extra_info"); ok {
		request["ExtraInfo"] = v
	}
	request["Uri"] = d.Get("uri")
	if v, ok := d.GetOk("labels"); ok {
		labelsMapsArray := make([]interface{}, 0)
		for _, dataLoop := range v.([]interface{}) {
			dataLoopTmp := dataLoop.(map[string]interface{})
			dataLoopMap := make(map[string]interface{})
			dataLoopMap["Key"] = dataLoopTmp["key"]
			dataLoopMap["Value"] = dataLoopTmp["value"]
			labelsMapsArray = append(labelsMapsArray, dataLoopMap)
		}
		request["Labels"] = labelsMapsArray
	}

	if v, ok := d.GetOk("version_description"); ok {
		request["VersionDescription"] = v
	}
	if v, ok := d.GetOk("format_type"); ok {
		request["FormatType"] = v
	}
	if v, ok := d.GetOk("framework_type"); ok {
		request["FrameworkType"] = v
	}
	if v, ok := d.GetOk("options"); ok {
		request["Options"] = v
	}
	if v, ok := d.GetOk("training_spec"); ok {
		request["TrainingSpec"] = v
	}
	if v, ok := d.GetOk("inference_spec"); ok {
		request["InferenceSpec"] = v
	}
	if v, ok := d.GetOk("source_type"); ok {
		request["SourceType"] = v
	}
	if v, ok := d.GetOk("source_id"); ok {
		request["SourceId"] = v
	}
	if v, ok := d.GetOk("approval_status"); ok {
		request["ApprovalStatus"] = v
	}
	if v, ok := d.GetOk("metrics"); ok {
		request["Metrics"] = v
	}
	if v, ok := d.GetOk("distillation_spec"); ok {
		distillationSpec := convert.ConvertJsonStringToObject(v)
		if distillationSpec == nil {
			return fmt.Errorf("distillation_spec must be a JSON object")
		}
		request["DistillationSpec"] = distillationSpec
	}
	body = request
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RoaPost("AIWorkSpace", "2021-02-04", action, query, nil, body, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_pai_workspace_model_version", action, errs.AlibabaCloudSdkGoERROR)
	}

	VersionNameVar, _ := jsonpath.Get("$.VersionName", response)
	d.SetId(fmt.Sprintf("%v:%v", ModelId, VersionNameVar))

	return resourceAliCloudPaiWorkspaceModelVersionRead(d, meta)
}

func resourceAliCloudPaiWorkspaceModelVersionRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	paiWorkspaceServiceV2 := NewService(client)

	objectRaw, err := paiWorkspaceServiceV2.DescribePaiWorkspaceModelVersion(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_pai_workspace_model_version DescribePaiWorkspaceModelVersion Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("approval_status", objectRaw["ApprovalStatus"])
	d.Set("extra_info", objectRaw["ExtraInfo"])
	d.Set("format_type", objectRaw["FormatType"])
	d.Set("framework_type", objectRaw["FrameworkType"])
	d.Set("inference_spec", objectRaw["InferenceSpec"])
	d.Set("metrics", objectRaw["Metrics"])
	d.Set("options", objectRaw["Options"])
	d.Set("source_id", objectRaw["SourceId"])
	d.Set("source_type", objectRaw["SourceType"])
	d.Set("training_spec", objectRaw["TrainingSpec"])
	if v, ok := objectRaw["DistillationSpec"]; ok && v != nil {
		d.Set("distillation_spec", convert.ConvertObjectToJsonString(v))
	} else {
		d.Set("distillation_spec", "")
	}
	d.Set("uri", objectRaw["Uri"])
	d.Set("version_description", objectRaw["VersionDescription"])
	d.Set("version_name", objectRaw["VersionName"])

	labelsRaw := objectRaw["Labels"]
	labelsMaps := make([]map[string]interface{}, 0)
	if labelsRaw != nil {
		for _, labelsChildRaw := range labelsRaw.([]interface{}) {
			labelsMap := make(map[string]interface{})
			labelsChildRaw := labelsChildRaw.(map[string]interface{})
			labelsMap["key"] = labelsChildRaw["Key"]
			labelsMap["value"] = labelsChildRaw["Value"]

			labelsMaps = append(labelsMaps, labelsMap)
		}
	}
	if err := d.Set("labels", labelsMaps); err != nil {
		return err
	}

	parts := strings.Split(d.Id(), ":")
	d.Set("model_id", parts[0])

	return nil
}

func resourceAliCloudPaiWorkspaceModelVersionUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	var body map[string]interface{}
	update := false
	d.Partial(true)

	var err error
	parts := strings.Split(d.Id(), ":")
	ModelId := parts[0]
	VersionName := parts[1]
	action := fmt.Sprintf("/api/v1/models/%s/versions/%s", ModelId, VersionName)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})

	if d.HasChange("version_description") {
		update = true
	}
	if v, ok := d.GetOk("version_description"); ok {
		request["VersionDescription"] = v
	}
	if d.HasChange("metrics") {
		update = true
	}
	if v, ok := d.GetOk("metrics"); ok {
		request["Metrics"] = v
	}
	if d.HasChange("training_spec") {
		update = true
	}
	if v, ok := d.GetOk("training_spec"); ok {
		request["TrainingSpec"] = v
	}
	if d.HasChange("inference_spec") {
		update = true
	}
	if v, ok := d.GetOk("inference_spec"); ok {
		request["InferenceSpec"] = v
	}
	if d.HasChange("distillation_spec") {
		update = true
	}
	if v, ok := d.GetOk("distillation_spec"); ok {
		distillationSpec := convert.ConvertJsonStringToObject(v)
		if distillationSpec == nil {
			return fmt.Errorf("distillation_spec must be a JSON object")
		}
		request["DistillationSpec"] = distillationSpec
	}
	if d.HasChange("options") {
		update = true
	}
	if v, ok := d.GetOk("options"); ok {
		request["Options"] = v
	}
	if d.HasChange("source_type") {
		update = true
	}
	if v, ok := d.GetOk("source_type"); ok {
		request["SourceType"] = v
	}
	if d.HasChange("source_id") {
		update = true
	}
	if v, ok := d.GetOk("source_id"); ok {
		request["SourceId"] = v
	}
	if d.HasChange("approval_status") {
		update = true
	}
	if v, ok := d.GetOk("approval_status"); ok {
		request["ApprovalStatus"] = v
	}
	if d.HasChange("extra_info") {
		update = true
	}
	if v, ok := d.GetOk("extra_info"); ok {
		request["ExtraInfo"] = v
	}
	body = request
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RoaPut("AIWorkSpace", "2021-02-04", action, query, nil, body, true)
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

	if d.HasChange("labels") {
		oldEntry, newEntry := d.GetChange("labels")
		removed := oldEntry
		added := newEntry

		if len(removed.([]interface{})) > 0 {
			action = fmt.Sprintf("/api/v1/models/%s/versions/%s/labels", ModelId, VersionName)
			request = make(map[string]interface{})
			query = make(map[string]*string)
			body = make(map[string]interface{})

			localData := removed.([]interface{})
			labelsMapsArray := make([]interface{}, 0)
			for _, dataLoop := range localData {
				dataLoopTmp := dataLoop.(map[string]interface{})
				labelsMapsArray = append(labelsMapsArray, dataLoopTmp["key"])
			}
			query["LabelKeys"] = helper.StringPointer(convert.ConvertListToCommaSeparate(labelsMapsArray))

			body = request
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RoaDelete("AIWorkSpace", "2021-02-04", action, query, nil, body, true)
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

		if len(added.([]interface{})) > 0 {
			action = fmt.Sprintf("/api/v1/models/%s/versions/%s/labels", ModelId, VersionName)
			request = make(map[string]interface{})
			query = make(map[string]*string)
			body = make(map[string]interface{})

			localData := added.([]interface{})
			labelsMapsArray := make([]interface{}, 0)
			for _, dataLoop := range localData {
				dataLoopTmp := dataLoop.(map[string]interface{})
				dataLoopMap := make(map[string]interface{})
				dataLoopMap["Value"] = dataLoopTmp["value"]
				dataLoopMap["Key"] = dataLoopTmp["key"]
				labelsMapsArray = append(labelsMapsArray, dataLoopMap)
			}
			request["Labels"] = labelsMapsArray

			body = request
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RoaPost("AIWorkSpace", "2021-02-04", action, query, nil, body, true)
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
	}

	d.Partial(false)
	return resourceAliCloudPaiWorkspaceModelVersionRead(d, meta)
}

func resourceAliCloudPaiWorkspaceModelVersionDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	parts := strings.Split(d.Id(), ":")
	ModelId := parts[0]
	VersionName := parts[1]
	action := fmt.Sprintf("/api/v1/models/%s/versions/%s", ModelId, VersionName)
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	var err error
	request = make(map[string]interface{})

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RoaDelete("AIWorkSpace", "2021-02-04", action, query, nil, nil, true)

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
