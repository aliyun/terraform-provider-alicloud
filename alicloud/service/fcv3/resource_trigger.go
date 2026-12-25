// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package fcv3

import (
	"encoding/json"
	"fmt"
	"log"
	"reflect"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceTrigger() *schema.Resource {
	return &schema.Resource{
		Create: resourceTriggerCreate,
		Read:   resourceTriggerRead,
		Update: resourceTriggerUpdate,
		Delete: resourceTriggerDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"function_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"http_trigger": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"url_intranet": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"url_internet": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"invocation_role": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"last_modified_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"qualifier": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"source_arn": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"target_arn": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"trigger_config": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: triggerConfigDiffSuppressFunc,
			},
			"trigger_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"trigger_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"trigger_type": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
		},
	}
}

// triggerConfigDiffSuppressFunc suppresses the diff only when state and configuration carry the
// same JSON document, ignoring key order and formatting. Read keeps the declared document in state
// while the service merely enriches triggerConfig with its own default keys, so a reordered or
// reformatted declaration stays a no-op while adding, changing or removing a declared key still
// produces an in-place update. Removing the whole argument keeps the current configuration.
func triggerConfigDiffSuppressFunc(k, old, new string, d *schema.ResourceData) bool {
	if new == "" {
		return true
	}
	equal, err := helper.CompareJsonTemplateAreEquivalent(old, new)
	if err != nil {
		return old == new
	}
	return equal
}

// triggerConfigStateValue returns the value Read keeps in state for trigger_config. The declared
// document is kept when the service reports every declared key with the same value, i.e. it only
// added keys of its own; otherwise the service value is kept so drift on declared keys stays
// visible. Import and refresh of an imported resource have no declared document and keep the
// service value.
func triggerConfigStateValue(configured, reported string) string {
	if configured == "" {
		return reported
	}
	configuredObject, err := decodeTriggerConfig(configured)
	if err != nil {
		return reported
	}
	reportedObject, err := decodeTriggerConfig(reported)
	if err != nil {
		return reported
	}
	if !triggerConfigContains(reportedObject, configuredObject) {
		return reported
	}
	return configured
}

func decodeTriggerConfig(document string) (map[string]interface{}, error) {
	object := make(map[string]interface{})
	if err := json.Unmarshal([]byte(document), &object); err != nil {
		return nil, err
	}
	return object, nil
}

// triggerConfigContains reports whether every key declared in sub is reported by sup with the same
// value. Nested objects are compared recursively so that the service adding keys inside a declared
// object is not reported as a change; arrays keep their length and are compared element by element
// so that added or removed members still produce a diff.
func triggerConfigContains(sup, sub interface{}) bool {
	switch subValue := sub.(type) {
	case map[string]interface{}:
		supValue, ok := sup.(map[string]interface{})
		if !ok {
			return false
		}
		for key, value := range subValue {
			supItem, ok := supValue[key]
			if !ok || !triggerConfigContains(supItem, value) {
				return false
			}
		}
		return true
	case []interface{}:
		supValue, ok := sup.([]interface{})
		if !ok || len(supValue) != len(subValue) {
			return false
		}
		for i := range subValue {
			if !triggerConfigContains(supValue[i], subValue[i]) {
				return false
			}
		}
		return true
	default:
		return reflect.DeepEqual(sup, sub)
	}
}

func resourceTriggerCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	deadline := time.Now().Add(d.Timeout(schema.TimeoutCreate))

	functionName := d.Get("function_name")
	action := fmt.Sprintf("/2023-03-30/functions/%s/triggers", functionName)
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	body := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	if v, ok := d.GetOk("trigger_name"); ok {
		request["triggerName"] = v
	}

	if v, ok := d.GetOk("invocation_role"); ok {
		request["invocationRole"] = v
	}
	request["triggerConfig"] = d.Get("trigger_config")
	request["triggerType"] = d.Get("trigger_type")
	if v, ok := d.GetOk("description"); ok {
		request["description"] = v
	}
	if v, ok := d.GetOk("source_arn"); ok {
		request["sourceArn"] = v
	}
	request["qualifier"] = d.Get("qualifier")
	body = request
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RoaPost("FC", "2023-03-30", action, query, nil, body, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_fcv3_trigger", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprintf("%v:%v", functionName, response["triggerName"]))

	service := NewService(client)
	if waitTimeout := triggerRemainingTimeout(deadline); waitTimeout <= 0 {
		log.Printf("[WARN] alicloud_fcv3_trigger %s skipping trigger readback waits: operation budget exhausted after create", d.Id())
	} else {
		stateConf := helper.BuildStateConf([]string{}, []string{"#CHECKSET"}, waitTimeout, 1, service.TriggerStateRefreshFunc(d.Id(), "#triggerId", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			// The write already succeeded and the id is set; a readback wait failure must not fail the create callback and leave the resource tainted.
			log.Printf("[WARN] alicloud_fcv3_trigger %s trigger readback wait did not reach #CHECKSET: %v", d.Id(), err)
		}
	}

	if desired, ok := triggerConfigTriggerEnable(d.Get("trigger_config").(string)); ok {
		if waitTimeout := triggerRemainingTimeout(deadline); waitTimeout <= 0 {
			log.Printf("[WARN] alicloud_fcv3_trigger %s skipping triggerEnable convergence wait: operation budget exhausted after create", d.Id())
		} else if err := waitTriggerEnableConverged(d.Id(), desired, waitTimeout, service.DescribeTrigger); err != nil {
			// The write already succeeded and the id is set; a readback wait failure must not fail the create callback and leave the resource tainted.
			log.Printf("[WARN] alicloud_fcv3_trigger %s triggerEnable did not converge to %t: %v", d.Id(), desired, err)
		}
	}

	return resourceTriggerRead(d, meta)
}

func resourceTriggerRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	service := NewService(client)

	objectRaw, err := service.DescribeTrigger(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_fcv3_trigger DescribeTrigger Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("create_time", objectRaw["createdTime"])
	d.Set("description", objectRaw["description"])
	d.Set("invocation_role", objectRaw["invocationRole"])
	d.Set("last_modified_time", objectRaw["lastModifiedTime"])
	d.Set("qualifier", objectRaw["qualifier"])
	d.Set("source_arn", objectRaw["sourceArn"])
	d.Set("status", objectRaw["status"])
	d.Set("target_arn", objectRaw["targetArn"])
	if reportedTriggerConfig, ok := objectRaw["triggerConfig"].(string); ok {
		configuredTriggerConfig, _ := d.Get("trigger_config").(string)
		d.Set("trigger_config", triggerConfigStateValue(configuredTriggerConfig, reportedTriggerConfig))
	} else {
		d.Set("trigger_config", objectRaw["triggerConfig"])
	}
	d.Set("trigger_id", objectRaw["triggerId"])
	d.Set("trigger_type", objectRaw["triggerType"])
	d.Set("trigger_name", objectRaw["triggerName"])

	httpTriggerMaps := make([]map[string]interface{}, 0)
	httpTriggerMap := make(map[string]interface{})
	httpTriggerRaw := make(map[string]interface{})
	if objectRaw["httpTrigger"] != nil {
		httpTriggerRaw = objectRaw["httpTrigger"].(map[string]interface{})
	}
	if len(httpTriggerRaw) > 0 {
		httpTriggerMap["url_internet"] = httpTriggerRaw["urlInternet"]
		httpTriggerMap["url_intranet"] = httpTriggerRaw["urlIntranet"]

		httpTriggerMaps = append(httpTriggerMaps, httpTriggerMap)
	}
	if objectRaw["httpTrigger"] != nil {
		if err := d.Set("http_trigger", httpTriggerMaps); err != nil {
			return err
		}
	}

	parts := strings.Split(d.Id(), ":")
	d.Set("function_name", parts[0])

	return nil
}

func resourceTriggerUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	deadline := time.Now().Add(d.Timeout(schema.TimeoutUpdate))

	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	var body map[string]interface{}
	update := false

	var err error
	parts := strings.Split(d.Id(), ":")
	functionName := parts[0]
	triggerName := parts[1]
	action := fmt.Sprintf("/2023-03-30/functions/%s/triggers/%s", functionName, triggerName)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})

	if d.HasChange("invocation_role") {
		update = true
		request["invocationRole"] = d.Get("invocation_role")
	}

	if d.HasChange("trigger_config") {
		update = true
		request["triggerConfig"] = d.Get("trigger_config")
	}

	if d.HasChange("description") {
		update = true
		request["description"] = d.Get("description")
	}

	body = request
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RoaPut("FC", "2023-03-30", action, query, nil, body, true)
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
		if d.HasChange("trigger_config") {
			if desired, ok := triggerConfigTriggerEnable(d.Get("trigger_config").(string)); ok {
				service := NewService(client)
				if waitTimeout := triggerRemainingTimeout(deadline); waitTimeout <= 0 {
					log.Printf("[WARN] alicloud_fcv3_trigger %s skipping triggerEnable convergence wait: operation budget exhausted after update", d.Id())
				} else if err := waitTriggerEnableConverged(d.Id(), desired, waitTimeout, service.DescribeTrigger); err != nil {
					return fmt.Errorf("waiting for alicloud_fcv3_trigger %s triggerEnable to converge to %t: %w", d.Id(), desired, err)
				}
			}
		}
	}

	return resourceTriggerRead(d, meta)
}

func resourceTriggerDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	parts := strings.Split(d.Id(), ":")
	functionName := parts[0]
	triggerName := parts[1]
	action := fmt.Sprintf("/2023-03-30/functions/%s/triggers/%s", functionName, triggerName)
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	var err error
	request = make(map[string]interface{})

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RoaDelete("FC", "2023-03-30", action, query, nil, nil, true)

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
		if errs.IsExpectedErrors(err, []string{"TriggerNotFound"}) || errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}

var triggerEnablePollInterval = 3 * time.Second

// triggerMinReadbackTimeout keeps a positive lower bound on the post-write readback
// budget so a write finishing with almost no operation time left does not time out
// the readback immediately and report the successful write as failed.
var triggerMinReadbackTimeout = 10 * time.Second

// triggerRemainingTimeout returns the budget left for post-write readback waits.
// Zero means the operation budget is already exhausted and callers skip the wait.
func triggerRemainingTimeout(deadline time.Time) time.Duration {
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return 0
	}
	if remaining < triggerMinReadbackTimeout {
		return triggerMinReadbackTimeout
	}
	return remaining
}

func triggerConfigTriggerEnable(triggerConfig string) (bool, bool) {
	if strings.TrimSpace(triggerConfig) == "" {
		return false, false
	}
	config, err := decodeTriggerConfig(triggerConfig)
	if err != nil {
		return false, false
	}
	value, ok := config["triggerEnable"]
	if !ok {
		return false, false
	}
	enabled, ok := value.(bool)
	return enabled, ok
}

func waitTriggerEnableConverged(id string, desired bool, timeout time.Duration, describe func(string) (map[string]interface{}, error)) error {
	desiredState := fmt.Sprintf("triggerEnable=%t", desired)
	pendingState := fmt.Sprintf("triggerEnable=%t", !desired)
	stateConf := helper.BuildStateConf([]string{pendingState}, []string{desiredState}, timeout, 0, func() (interface{}, string, error) {
		object, err := describe(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		triggerConfig, _ := object["triggerConfig"].(string)
		enabled, ok := triggerConfigTriggerEnable(triggerConfig)
		if !ok {
			// The service does not echo triggerEnable for this trigger type, so there is no observable state to wait for.
			return object, desiredState, nil
		}
		return object, fmt.Sprintf("triggerEnable=%t", enabled), nil
	})
	stateConf.PollInterval = triggerEnablePollInterval
	_, err := stateConf.WaitForState()
	return err
}
