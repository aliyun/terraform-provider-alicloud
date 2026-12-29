package ros

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// rosChangeSetCreateWaitDelay is the initial poll delay while Create waits for
// CREATE_COMPLETE; tests override it so the wait phase does not take a minute.
var rosChangeSetCreateWaitDelay = 60 * time.Second

// tfproviderlint v0.31.0 classifies a resource that registers CreateContext
// without a legacy Create field as a data source; this is a resource schema.
//
// lintignore: S024
func resourceAlicloudRosChangeSet() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceAlicloudRosChangeSetCreate,
		Read:          resourceAlicloudRosChangeSetRead,
		Delete:        resourceAlicloudRosChangeSetDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(11 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"change_set_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"change_set_type": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Default:  "UPDATE",
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"disable_rollback": {
				Type:     schema.TypeBool,
				Optional: true,
				ForceNew: true,
			},
			"notification_urls": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				ForceNew: true,
			},
			"parameters": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"parameter_key": {
							Type:     schema.TypeString,
							Required: true,
						},
						"parameter_value": {
							Type:      schema.TypeString,
							Required:  true,
							Sensitive: true,
						},
					},
				},
				ForceNew: true,
			},
			"ram_role_name": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"replacement_option": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"stack_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"stack_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"stack_policy_body": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringIsJSON,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					equal, _ := helper.CompareJsonTemplateAreEquivalent(old, new)
					return equal
				},
			},
			"stack_policy_during_update_body": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"stack_policy_during_update_url": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"stack_policy_url": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"template_body": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringIsJSON,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if new == "" {
						templateURL, ok := d.GetOk("template_url")
						return ok && templateURL.(string) != ""
					}
					equal, _ := helper.CompareJsonTemplateAreEquivalent(old, new)
					return equal
				},
			},
			"template_url": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"timeout_in_minutes": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"use_previous_parameters": {
				Type:     schema.TypeBool,
				Optional: true,
				ForceNew: true,
			},
		},
	}
}

func resourceAlicloudRosChangeSetCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*client.AliyunClient)
	rosService := RosService{client}
	action := "CreateChangeSet"
	request := make(map[string]interface{})
	request["ChangeSetName"] = d.Get("change_set_name")
	if v, ok := d.GetOk("change_set_type"); ok {
		request["ChangeSetType"] = v
	}

	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}

	if v, ok := d.GetOkExists("disable_rollback"); ok {
		request["DisableRollback"] = v
	}

	if v, ok := d.GetOk("notification_urls"); ok {
		request["NotificationURLs"] = v.(*schema.Set).List()
	}

	if v, ok := d.GetOk("parameters"); ok {
		parameters := make([]map[string]interface{}, 0)
		for _, item := range v.(*schema.Set).List() {
			parameter := item.(map[string]interface{})
			parameters = append(parameters, map[string]interface{}{
				"ParameterKey":   parameter["parameter_key"],
				"ParameterValue": parameter["parameter_value"],
			})
		}
		request["Parameters"] = parameters
	}

	if v, ok := d.GetOk("ram_role_name"); ok {
		request["RamRoleName"] = v
	}

	request["RegionId"] = client.RegionId
	if v, ok := d.GetOk("replacement_option"); ok {
		request["ReplacementOption"] = v
	}

	if v, ok := d.GetOk("resources_to_import"); ok {
		request["ResourcesToImport"] = v.(*schema.Set).List()
	}

	if v, ok := d.GetOk("stack_id"); ok {
		request["StackId"] = v
	}

	if v, ok := d.GetOk("stack_name"); ok {
		request["StackName"] = v
	}

	if v, ok := d.GetOk("stack_policy_body"); ok {
		request["StackPolicyBody"] = v
	}

	if v, ok := d.GetOk("stack_policy_during_update_body"); ok {
		request["StackPolicyDuringUpdateBody"] = v
	}

	if v, ok := d.GetOk("stack_policy_during_update_url"); ok {
		request["StackPolicyDuringUpdateURL"] = v
	}

	if v, ok := d.GetOk("stack_policy_url"); ok {
		request["StackPolicyURL"] = v
	}

	if v, ok := d.GetOk("template_body"); ok {
		request["TemplateBody"] = v
	}

	if v, ok := d.GetOk("template_url"); ok {
		request["TemplateURL"] = v
	}

	if v, ok := d.GetOk("timeout_in_minutes"); ok {
		request["TimeoutInMinutes"] = v
	}

	if v, ok := d.GetOkExists("use_previous_parameters"); ok {
		request["UsePreviousParameters"] = v
	}

	request["ClientToken"] = helper.BuildClientToken("CreateChangeSet")

	opCtx, cancel := context.WithTimeout(ctx, d.Timeout(schema.TimeoutCreate))
	defer cancel()
	deadline, _ := opCtx.Deadline()

	// The retry budget (which honors max_retry_timeout) also bounds the request
	// context: RetryWithPolicy abandons an attempt when the budget ends, so a
	// request bound to the longer operation context could still create the
	// change set after the caller reported a timeout without an ID.
	requestCtx, requestCancel := context.WithTimeout(opCtx, client.GetRetryTimeout(time.Until(deadline)))
	defer requestCancel()

	// 409 ActionInProgress means another stack operation is still running, so
	// retry it within the create timeout instead of failing on the first
	// conflict. Other 4xx errors (for example ChangeSetExists) stay terminal.
	// RpcPostWithContext issues exactly one HTTP request per attempt, keeping
	// RetryWithPolicy the single owner of retry decisions.
	var lastAttemptErrMu sync.Mutex
	var lastServiceErr error
	var lastTransportErr error
	policy := helper.DefaultWritePolicy().WithExtraCodes("ActionInProgress")
	response, err := helper.RetryWithPolicy(requestCtx, 0, policy, func() (map[string]interface{}, error) {
		if err := requestCtx.Err(); err != nil {
			return nil, err
		}
		response, callErr := client.RpcPostWithContext(requestCtx, "ROS", "2019-09-10", action, nil, request)
		if callErr != nil && !errors.Is(callErr, context.Canceled) && !errors.Is(callErr, context.DeadlineExceeded) {
			lastAttemptErrMu.Lock()
			if rosChangeSetTransportError(callErr) {
				lastTransportErr = callErr
			} else {
				lastServiceErr = callErr
			}
			lastAttemptErrMu.Unlock()
		}
		if callErr != nil {
			return nil, callErr
		}
		logs.AddDebug(action, response, request)
		return response, nil
	})
	if err != nil {
		lastAttemptErrMu.Lock()
		serviceErr := lastServiceErr
		transportErr := lastTransportErr
		lastAttemptErrMu.Unlock()
		switch {
		case errors.Is(err, context.Canceled):
			cause := rosChangeSetCreateAttemptCause(serviceErr, transportErr, err)
			return diag.FromErr(errs.WrapErrorf(cause, "Creating alicloud_ros_change_set %s was canceled before completion; the cancellation and the last recorded attempt error are kept as the cause", d.Get("change_set_name")))
		case errors.Is(err, context.DeadlineExceeded):
			cause := rosChangeSetCreateAttemptCause(serviceErr, transportErr, err)
			return diag.FromErr(errs.WrapErrorf(cause, "Timeout: creating alicloud_ros_change_set %s did not complete within the create timeout; the budget deadline and the last recorded attempt error are kept as the cause", d.Get("change_set_name")))
		default:
			return diag.FromErr(errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ros_change_set", action, errs.AlibabaCloudSdkGoERROR))
		}
	}

	d.SetId(fmt.Sprint(response["ChangeSetId"]))
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return diag.FromErr(errs.WrapErrorf(context.DeadlineExceeded, errs.IdMsg, d.Id()))
	}
	waitDelay := rosChangeSetCreateWaitDelay
	if remaining/2 < waitDelay {
		waitDelay = remaining / 2
	}
	stateConf := helper.BuildStateConf([]string{}, []string{"CREATE_COMPLETE"}, remaining, waitDelay, rosService.RosChangeSetStateRefreshFuncWithContext(opCtx, d.Id(), []string{}))
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		return diag.FromErr(errs.WrapErrorf(err, errs.IdMsg, d.Id()))
	}

	return diag.FromErr(resourceAlicloudRosChangeSetReadWithContext(opCtx, d, meta))
}

func rosChangeSetTransportError(err error) bool {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr)
}

func rosChangeSetCreateAttemptCause(serviceErr, transportErr, ctxErr error) error {
	return errors.Join(serviceErr, transportErr, ctxErr)
}
func resourceAlicloudRosChangeSetRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	rosService := RosService{client}
	object, err := rosService.DescribeRosChangeSet(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_ros_change_set rosService.DescribeRosChangeSet Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	return resourceAlicloudRosChangeSetSetState(d, object)
}

func resourceAlicloudRosChangeSetReadWithContext(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	if err := ctx.Err(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	cli := meta.(*client.AliyunClient)
	rosService := RosService{cli}
	object, err := rosService.DescribeRosChangeSetWithContext(ctx, d.Id())
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return errs.WrapErrorf(ctxErr, errs.IdMsg, d.Id())
		}
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "GetChangeSet", errs.AlibabaCloudSdkGoERROR)
	}
	if err := resourceAlicloudRosChangeSetSetState(d, object); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}

func resourceAlicloudRosChangeSetSetState(d *schema.ResourceData, object map[string]interface{}) error {
	d.Set("change_set_name", object["ChangeSetName"])
	d.Set("change_set_type", object["ChangeSetType"])
	d.Set("description", object["Description"])
	d.Set("disable_rollback", object["DisableRollback"])

	// GetChangeSet echoes the documented ROS runtime pseudo parameters (for
	// example ALIYUN::Region) that the user never configured; drop only those
	// unconfigured pseudo parameters so an explicitly configured ALIYUN::-
	// prefixed user parameter survives a plain import read.
	configuredParameters := rosChangeSetConfiguredParameterKeys(d)
	parameters := make([]map[string]interface{}, 0)
	if rawParameters, ok := object["Parameters"].([]interface{}); ok {
		for _, v := range rawParameters {
			parameter := v.(map[string]interface{})
			key := fmt.Sprint(parameter["ParameterKey"])
			if rosChangeSetPseudoParameterKey(key) {
				if _, configured := configuredParameters[key]; !configured {
					continue
				}
			}
			parameters = append(parameters, map[string]interface{}{
				"parameter_key":   key,
				"parameter_value": parameter["ParameterValue"],
			})
		}
	}
	if err := d.Set("parameters", parameters); err != nil {
		return errs.WrapError(err)
	}
	d.Set("stack_id", object["StackId"])
	// stack_name only takes effect for CREATE and IMPORT change sets. For
	// UPDATE change sets GetChangeSet echoes the referenced stack name, so an
	// explicitly configured value must win over the echo; when the attribute is
	// not configured, the echo is recorded as the computed value.
	if !strings.EqualFold(fmt.Sprint(object["ChangeSetType"]), "UPDATE") || !rosChangeSetStackNameConfigured(d) {
		d.Set("stack_name", object["StackName"])
	}
	d.Set("status", object["Status"])
	d.Set("template_body", object["TemplateBody"])
	timeout_in_minutesVal, err := convert.FormatInt(object["TimeoutInMinutes"])
	if err != nil {
		return err
	}
	d.Set("timeout_in_minutes", timeout_in_minutesVal)
	return nil
}

// rosPseudoParameterKeys lists the runtime pseudo parameters provided by ROS.
var rosPseudoParameterKeys = map[string]struct{}{
	"ALIYUN::StackName":       {},
	"ALIYUN::StackId":         {},
	"ALIYUN::Region":          {},
	"ALIYUN::AccountId":       {},
	"ALIYUN::TenantId":        {},
	"ALIYUN::ResourceGroupId": {},
	"ALIYUN::NoValue":         {},
	"ALIYUN::Index":           {},
}

func rosChangeSetPseudoParameterKey(key string) bool {
	_, ok := rosPseudoParameterKeys[key]
	return ok
}

func rosChangeSetStackNameConfigured(d *schema.ResourceData) bool {
	if rawConfig := d.GetRawConfig(); !rawConfig.IsNull() && rawConfig.IsKnown() && rawConfig.Type().IsObjectType() && rawConfig.Type().HasAttribute("stack_name") {
		if !rawConfig.GetAttr("stack_name").IsNull() {
			return true
		}
	}
	v, ok := d.GetOk("stack_name")
	if !ok {
		return false
	}
	s, ok := v.(string)
	return ok && s != ""
}

func rosChangeSetConfiguredParameterKeys(d *schema.ResourceData) map[string]struct{} {
	if keys, ok := rosChangeSetRawConfigParameterKeys(d.GetRawConfig()); ok {
		return keys
	}
	// A plain refresh carries no raw configuration; fall back to the parameters
	// already tracked in state so a configured pseudo parameter is not filtered away.
	keys := make(map[string]struct{})
	if v, ok := d.GetOk("parameters"); ok {
		for _, item := range v.(*schema.Set).List() {
			parameter, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if key, ok := parameter["parameter_key"].(string); ok && key != "" {
				keys[key] = struct{}{}
			}
		}
	}
	return keys
}

func rosChangeSetRawConfigParameterKeys(rawConfig cty.Value) (map[string]struct{}, bool) {
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute("parameters") {
		return nil, false
	}
	parameters := rawConfig.GetAttr("parameters")
	if parameters.IsNull() {
		return map[string]struct{}{}, true
	}
	if !parameters.IsKnown() || !parameters.CanIterateElements() {
		return nil, false
	}
	keys := make(map[string]struct{})
	for it := parameters.ElementIterator(); it.Next(); {
		_, item := it.Element()
		if item.IsNull() || !item.IsKnown() || !item.Type().IsObjectType() || !item.Type().HasAttribute("parameter_key") {
			continue
		}
		keyVal := item.GetAttr("parameter_key")
		if keyVal.IsKnown() && !keyVal.IsNull() && keyVal.Type() == cty.String && keyVal.AsString() != "" {
			keys[keyVal.AsString()] = struct{}{}
		}
	}
	return keys, true
}
func resourceAlicloudRosChangeSetDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	action := "DeleteChangeSet"
	var response map[string]interface{}
	var err error
	request := map[string]interface{}{
		"ChangeSetId": d.Id(),
	}

	request["RegionId"] = client.RegionId
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("ROS", "2019-09-10", action, nil, request, false)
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
		if errs.IsExpectedErrors(err, []string{"ChangeSetNotFound"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}
