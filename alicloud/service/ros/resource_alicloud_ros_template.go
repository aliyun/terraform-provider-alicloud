package ros

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync/atomic"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAlicloudRosTemplate() *schema.Resource {
	return &schema.Resource{
		Create: resourceAlicloudRosTemplateCreate,
		Read:   resourceAlicloudRosTemplateRead,
		Update: resourceAlicloudRosTemplateUpdate,
		Delete: resourceAlicloudRosTemplateDelete,
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
		},
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Schema: map[string]*schema.Schema{
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"resource_group_id": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringIsNotEmpty,
			},
			"rotate_strategy": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"None", "DeleteOldestNonSharedVersionWhenLimitExceeded"}, false),
			},
			"tags": tags.TagsSchema(),
			"template_body": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringIsJSON,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					equal, _ := helper.CompareJsonTemplateAreEquivalent(old, new)
					return equal
				},
			},
			"template_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"template_url": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"validation_options": {
				Type:     schema.TypeList,
				Optional: true,
				MinItems: 1,
				MaxItems: 1,
				Elem: &schema.Schema{
					Type:         schema.TypeString,
					ValidateFunc: validation.StringInSlice([]string{"BasicValidation"}, false),
				},
			},
		},
	}
}

var rosTemplateDescribe = func(service RosService, id string) (map[string]interface{}, error) {
	return service.DescribeRosTemplate(id)
}

func resourceAlicloudRosTemplateCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	var response map[string]interface{}
	action := "CreateTemplate"
	request := make(map[string]interface{})
	var err error
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}

	if v, ok := d.GetOk("template_body"); ok {
		request["TemplateBody"] = v
	}

	request["TemplateName"] = d.Get("template_name")
	if v, ok := d.GetOk("template_url"); ok {
		request["TemplateURL"] = v
	}
	if v, ok := d.GetOk("validation_options"); ok {
		request["ValidationOptions"] = v
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = rosTemplateRpcPostWithContext(context.Background(), client, action, request)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ros_template", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["TemplateId"]))

	return resourceAlicloudRosTemplateUpdate(d, meta)
}
func resourceAlicloudRosTemplateRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	rosService := RosService{client}
	object, err := rosTemplateDescribe(rosService, d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_ros_template rosService.DescribeRosTemplate Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	d.Set("description", object["Description"])
	d.Set("resource_group_id", object["ResourceGroupId"])
	d.Set("template_body", object["TemplateBody"])
	d.Set("template_name", object["TemplateName"])

	listTagResourcesObject, err := rosService.ListTagResources(d.Id(), "template")
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("tags", tags.TagsToMap(listTagResourcesObject))
	return nil
}
func rosTemplateUpdateRequest(d *schema.ResourceData) map[string]interface{} {
	update := false
	contentUpdate := false
	request := map[string]interface{}{
		"TemplateId": d.Id(),
	}
	// Metadata edits (description, template_name) go through UpdateTemplate
	// without the template content arguments: ROS creates a version only when
	// TemplateBody or TemplateURL is supplied, so a description-only edit must
	// not rotate away a historical version.
	if !d.IsNewResource() && d.HasChange("description") {
		update = true
		request["Description"] = d.Get("description")
	}
	if !d.IsNewResource() && d.HasChange("template_body") {
		update = true
		contentUpdate = true
		request["TemplateBody"] = d.Get("template_body")
	}
	if !d.IsNewResource() && d.HasChange("template_name") {
		update = true
		request["TemplateName"] = d.Get("template_name")
	}
	// rotate_strategy is a request-only parameter, so changing or removing it
	// must still call UpdateTemplate instead of only updating local state.
	if !d.IsNewResource() && d.HasChange("rotate_strategy") {
		update = true
	}
	if !d.IsNewResource() && d.HasChange("validation_options") {
		update = true
	}
	if !update {
		return nil
	}
	// TemplateURL belongs to version-creating updates: a template_body change
	// resends the configured URL, and a template_url change batched with other
	// updated fields applies the new URL (base semantics: such an update
	// creates a version). A metadata- or rotate-only change with an unchanged
	// URL must not resend it, otherwise it would silently create a new version;
	// a template_url-only change still does not trigger an update (legacy gap,
	// handled by a separate task).
	if contentUpdate || (!d.IsNewResource() && d.HasChange("template_url")) {
		if v, ok := d.GetOk("template_url"); ok {
			request["TemplateURL"] = v
		}
	}
	// RotateStrategy is not returned by GetTemplate and must be re-sent on every
	// update once configured; removing it falls back to the service default None.
	if v, ok := d.GetOk("rotate_strategy"); ok {
		request["RotateStrategy"] = v
	} else if d.HasChange("rotate_strategy") {
		request["RotateStrategy"] = "None"
	}
	if v, ok := d.GetOk("validation_options"); ok {
		request["ValidationOptions"] = v
	}
	return request
}

// rosTemplateUpdateCarriesContent reports whether the UpdateTemplate request
// carries template content (TemplateBody or TemplateURL) and therefore creates
// a version whenever the service executes it.
func rosTemplateUpdateCarriesContent(request map[string]interface{}) bool {
	_, hasBody := request["TemplateBody"]
	_, hasURL := request["TemplateURL"]
	return hasBody || hasURL
}

// rosTemplateUpdatePolicy selects the retry policy for UpdateTemplate. A
// content-carrying request has no idempotency token, so an ambiguous transport
// failure must not be replayed: a replay could create a second version after
// the first request was already committed. Only explicit pre-execution
// rejections (TemplateBeingProcessed, throttling) are retried for it. A
// metadata- or strategy-only update creates no version and keeps the
// idempotent default.
func rosTemplateUpdatePolicy(request map[string]interface{}) helper.RetryPolicy {
	if rosTemplateUpdateCarriesContent(request) {
		return helper.NonIdempotentWritePolicy().WithExtraCodes("TemplateBeingProcessed")
	}
	return helper.DefaultWritePolicy().WithExtraCodes("TemplateBeingProcessed")
}

// rosTemplateUpdateResultKnown reports whether a failed UpdateTemplate proves
// the request was not executed: TemplateBeingProcessed and throttling are
// pre-execution rejections, and other business errors are explicit refusals.
// Transport-level failures (transient infra, 5xx) and abandoned attempts
// (context cancellation, timeout) leave the outcome of a content-carrying
// update unknown.
func rosTemplateUpdateResultKnown(err error) bool {
	if err == nil {
		return true
	}
	if errors.Is(err, tfclient.ErrUnreadableResponse) {
		return false
	}
	if errors.Is(err, tfclient.ErrRpcRequestNotSent) {
		return true
	}
	// A cancelled or timed-out operation abandons an attempt that may still
	// commit server-side, so its outcome stays unknown.
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return false
	}
	switch helper.ClassifyRetryError(err, nil) {
	case helper.RetryClassThrottling, helper.RetryClassNonRetryable:
		return true
	default:
		return false
	}
}

func resourceAlicloudRosTemplateUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	rosService := RosService{client}
	var err error
	var response map[string]interface{}
	d.Partial(true)

	if d.HasChange("tags") {
		if err := rosService.SetResourceTags(d, "template"); err != nil {
			return errs.WrapError(err)
		}
	}

	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutUpdate))
	defer cancel()
	deadline, _ := opCtx.Deadline()
	if v, ok := d.GetOk("resource_group_id"); ok && !d.IsNewResource() && d.HasChange("resource_group_id") {
		action := "MoveResourceGroup"
		request := map[string]interface{}{
			"RegionId":           client.RegionId,
			"ResourceType":       "template",
			"ResourceId":         d.Id(),
			"NewResourceGroupId": v,
		}
		response, err = helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultWritePolicy().WithExtraCodes("TemplateBeingProcessed"), func() (map[string]interface{}, error) {
			return rosTemplateRpcPostWithContext(opCtx, client, action, request)
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
	}
	if request := rosTemplateUpdateRequest(d); request != nil {
		action := "UpdateTemplate"
		type updateResult struct {
			response map[string]interface{}
			err      error
		}
		var updateStarted atomic.Bool
		var updateResults atomic.Value
		response, err = helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), rosTemplateUpdatePolicy(request), func() (map[string]interface{}, error) {
			resultCh := make(chan updateResult, 1)
			updateResults.Store(resultCh)
			updateStarted.Store(true)
			callResponse, callErr := rosTemplateRpcPostWithContext(opCtx, client, action, request)
			resultCh <- updateResult{response: callResponse, err: callErr}
			return callResponse, callErr
		})
		if err != nil && (errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)) {
			if !updateStarted.Load() {
				err = fmt.Errorf("%s %w: %v", action, tfclient.ErrRpcRequestNotSent, err)
			} else if resultCh, _ := updateResults.Load().(chan updateResult); resultCh != nil {
				result := <-resultCh
				response, err = result.response, result.err
			}
		}
		if err != nil {
			if rosTemplateUpdateCarriesContent(request) && !rosTemplateUpdateResultKnown(err) {
				return errs.WrapErrorf(err, "the result of UpdateTemplate on template %s is unknown: the request carries the template content and may have created a version before the failure; check the latest template version before retrying", d.Id())
			}
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
	}
	d.Partial(false)
	return resourceAlicloudRosTemplateRead(d, meta)
}
func resourceAlicloudRosTemplateDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	action := "DeleteTemplate"
	request := map[string]interface{}{
		"TemplateId": d.Id(),
	}

	response, err := helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutDelete), helper.DefaultWritePolicy().WithExtraCodes("TemplateBeingProcessed"), func() (map[string]interface{}, error) {
		return rosTemplateRpcPostWithContext(context.Background(), client, action, request)
	})
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"ChangeSetNotFound", "StackNotFound", "TemplateNotFound"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return nil
}
