package oos

import (
	"fmt"
	"log"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func ResourceExecution() *schema.Resource {
	return &schema.Resource{
		Create: resourceAlicloudOosExecutionCreate,
		Read:   resourceAlicloudOosExecutionRead,
		Delete: resourceAlicloudOosExecutionDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(11 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"counters": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"create_date": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"end_date": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"executed_by": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"is_parent": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"loop_mode": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"mode": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"Automatic", "Debug"}, false),
				Default:      "Automatic",
			},
			"outputs": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"parameters": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Default:      "{}",
				ValidateFunc: validation.StringIsJSON,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					equal, _ := helper.CompareJsonTemplateAreEquivalent(old, new)
					return equal
				},
			},
			"parent_execution_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"ram_role": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"safety_check": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"start_date": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"status_message": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"template_content": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"template_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"template_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"template_version": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"tags": tags.TagsSchemaForceNew(),
			"update_date": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceAlicloudOosExecutionCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	var response map[string]interface{}
	action := "StartExecution"
	request := make(map[string]interface{})
	var err error
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}

	if v, ok := d.GetOk("loop_mode"); ok {
		request["LoopMode"] = v
	}

	if v, ok := d.GetOk("mode"); ok {
		request["Mode"] = v
	}

	if v, ok := d.GetOk("parameters"); ok {
		request["Parameters"] = v
	}

	if v, ok := d.GetOk("parent_execution_id"); ok {
		request["ParentExecutionId"] = v
	}

	request["RegionId"] = client.RegionId
	if v, ok := d.GetOk("safety_check"); ok {
		request["SafetyCheck"] = v
	}

	if v, ok := d.GetOk("template_content"); ok {
		request["TemplateContent"] = v
	}

	if v, ok := d.GetOk("tags"); ok {
		respJson, err := convert.ConvertMaptoJsonString(v.(map[string]interface{}))
		if err != nil {
			return errs.WrapError(err)
		}
		request["Tags"] = respJson
	}

	request["TemplateName"] = d.Get("template_name")
	if v, ok := d.GetOk("template_version"); ok {
		request["TemplateVersion"] = v
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("oos", "2019-06-01", action, nil, request, false)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_oos_execution", action, errs.AlibabaCloudSdkGoERROR)
	}
	responseExecution := response["Execution"].(map[string]interface{})
	d.SetId(fmt.Sprint(responseExecution["ExecutionId"]))
	oosService := OosService{client}
	// The execution is not always visible in ListExecutions immediately after
	// StartExecution, so poll until it can be read back to determine its type.
	// This visibility check uses a short bounded window derived from the create
	// timeout, so a user-configured budget below the cap is never exceeded by
	// the pre-poll alone.
	visibilityWindow := 2 * time.Minute
	if createTimeout := d.Timeout(schema.TimeoutCreate); createTimeout < visibilityWindow {
		visibilityWindow = createTimeout
	}
	var execution map[string]interface{}
	err = retry.Retry(visibilityWindow, func() *retry.RetryError {
		execution, err = oosService.DescribeOosExecution(d.Id())
		if err != nil {
			// DescribeOosExecution wraps RPC errors with WrapErrorf, and
			// helper.NeedRetry does not unwrap them, so classify throttling
			// and server-side errors by code here: the execution already
			// exists at this point and failing the poll would taint it.
			if errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"Throttling", "Throttling.User", "ServiceUnavailable", "InternalError"}) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	// Waiting means the execution is parked until an external condition is met
	// (trigger schedule, approval, or Debug step), so it is creation-complete
	// for every execution instead of pending until timeout. Trigger executions
	// also cycle back through Running between waits, so Running is
	// creation-complete for them as well.
	pendingStates := []string{"Started", "Queued", "Running"}
	targetStates := []string{"Waiting", "Success", "Failed", "Cancelled"}
	if oosIsTriggerExecutionCategory(fmt.Sprint(execution["Category"])) {
		pendingStates = []string{"Started", "Queued"}
		targetStates = []string{"Waiting", "Running", "Success", "Failed", "Cancelled"}
	}
	stateConf := helper.BuildStateConf(pendingStates, targetStates, d.Timeout(schema.TimeoutCreate), 3*time.Second, oosService.OosExecutionStateRefreshFunc(d.Id(), "Status", []string{}))
	if _, waitErr := stateConf.WaitForState(); waitErr != nil {
		// The wait error already reports the last observed status; add the
		// category that selected this state policy so an execution read back
		// without a trigger category is visible when diagnosing timeouts.
		return errs.WrapErrorf(fmt.Errorf("%w (execution category: %s)", waitErr, fmt.Sprint(execution["Category"])), errs.IdMsg, d.Id())
	}

	return resourceAlicloudOosExecutionRead(d, meta)
}

// oosIsTriggerExecutionCategory reports whether the execution is launched by a
// trigger (timer/event/alarm), whose parent execution cycles between Waiting
// and Running until the trigger end date.
func oosIsTriggerExecutionCategory(category string) bool {
	switch category {
	case "TimerTrigger", "EventTrigger", "AlarmTrigger":
		return true
	}
	return false
}
func resourceAlicloudOosExecutionRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	oosService := OosService{client}
	object, err := oosService.DescribeOosExecution(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_oos_execution oosService.DescribeOosExecution Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	// ListExecutions returns Counters as an object, while the schema exposes it
	// as a JSON string like parameters; convert instead of panicking in d.Set.
	// A conversion failure is logged instead of swallowed so a malformed value
	// is diagnosable, and counters is left unset rather than failing Read on a
	// cosmetic computed field.
	if v, ok := object["Counters"].(map[string]interface{}); ok {
		counters, err := convert.ConvertMapFloat64ToJsonString(v)
		if err != nil {
			log.Printf("[WARN] Resource alicloud_oos_execution convert Counters to JSON string failed: %s", err)
		} else {
			d.Set("counters", counters)
		}
	} else {
		d.Set("counters", object["Counters"])
	}
	d.Set("create_date", object["CreateDate"])
	d.Set("description", object["Description"])
	d.Set("end_date", object["EndDate"])
	d.Set("executed_by", object["ExecutedBy"])
	d.Set("is_parent", object["IsParent"])
	d.Set("loop_mode", object["LoopMode"])
	d.Set("mode", object["Mode"])
	d.Set("outputs", object["Outputs"])
	if v, ok := object["Parameters"].(map[string]interface{}); ok {
		params, _ := convert.ConvertMaptoJsonString(v)
		d.Set("parameters", params)
	} else {
		d.Set("parameters", object["Parameters"])
	}
	d.Set("parent_execution_id", object["ParentExecutionId"])
	d.Set("ram_role", object["RamRole"])
	d.Set("safety_check", object["SafetyCheck"])
	d.Set("start_date", object["StartDate"])
	d.Set("status", object["Status"])
	d.Set("status_message", object["StatusMessage"])
	d.Set("template_content", object["TemplateContent"])
	d.Set("template_id", object["TemplateId"])
	d.Set("template_name", object["TemplateName"])
	d.Set("template_version", object["TemplateVersion"])
	if v, ok := object["Tags"].(map[string]interface{}); ok {
		d.Set("tags", tags.TagsToMap(v))
	}
	d.Set("update_date", object["UpdateDate"])
	return nil
}
func resourceAlicloudOosExecutionDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	action := "DeleteExecutions"
	request := map[string]interface{}{
		"ExecutionIds": convert.ConvertListToJsonString(convert.ConvertListStringToListInterface([]string{d.Id()})),
	}

	request["RegionId"] = client.RegionId
	err := oosDeleteExecutions(client, request, d.Timeout(schema.TimeoutDelete))
	if err == nil {
		return nil
	}
	// DeleteExecutions refuses executions that have not reached a terminal
	// state, e.g. trigger executions waiting for their schedule, with
	// Execution.DeleteFailed; retry with Force so they can be destroyed.
	if !errs.IsExpectedErrors(err, []string{"Execution.DeleteFailed"}) {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	request["Force"] = true
	if err := oosDeleteExecutions(client, request, d.Timeout(schema.TimeoutDelete)); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

func oosDeleteExecutions(client *tfclient.AliyunClient, request map[string]interface{}, timeout time.Duration) error {
	var response map[string]interface{}
	var err error
	action := "DeleteExecutions"
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(timeout, func() *retry.RetryError {
		response, err = client.RpcPost("oos", "2019-06-01", action, nil, request, false)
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
	return err
}
