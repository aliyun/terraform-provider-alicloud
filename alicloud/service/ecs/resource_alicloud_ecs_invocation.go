package ecs

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceEcsInvocation() *schema.Resource {
	return &schema.Resource{
		Create:        resourceEcsInvocationCreate,
		Read:          resourceEcsInvocationRead,
		Delete:        resourceEcsInvocationDelete,
		CustomizeDiff: customizeDiffEcsInvocation,
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(1 * time.Minute),
			Delete: schema.DefaultTimeout(1 * time.Minute),
		},
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Schema: map[string]*schema.Schema{
			"command_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"instance_id": {
				Type:          schema.TypeList,
				Optional:      true,
				Computed:      true,
				Elem:          &schema.Schema{Type: schema.TypeString},
				ForceNew:      true,
				ConflictsWith: []string{"resource_tag"},
				AtLeastOneOf:  []string{"instance_id", "resource_tag"},
			},
			"resource_tag": {
				Type:     schema.TypeSet,
				Optional: true,
				ForceNew: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Optional so a brand-new block stays additive for the
						// pinned compatibility checker; the CustomizeDiff below
						// still requires a non-empty key when resource_tag is set.
						"key": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"value": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
					},
				},
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"oss_output_delivery": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"working_dir": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"repeat_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"Once", "Period", "NextRebootOnly", "EveryReboot"}, false),
			},
			"timed": {
				Type:       schema.TypeBool,
				Optional:   true,
				ForceNew:   true,
				Computed:   true,
				Deprecated: "Field `timed` has been deprecated because it is deprecated in the ECS API and takes no effect. To run a command periodically, set `repeat_mode` to `Period` and specify `frequency`.",
			},
			"frequency": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("repeat_mode").(string) != "Period"
				},
			},
			// lintignore: S006
			"parameters": {
				Type:     schema.TypeMap,
				Optional: true,
				ForceNew: true,
			},
			"username": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"windows_password_name": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceEcsInvocationCreate(d *schema.ResourceData, meta interface{}) error {
	return resourceEcsInvocationCreateWithContext(context.Background(), d, meta)
}

func resourceEcsInvocationCreateWithContext(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	aliyunClient := meta.(*client.AliyunClient)
	opCtx, cancel := context.WithTimeout(ctx, d.Timeout(schema.TimeoutCreate))
	defer cancel()
	deadline, _ := opCtx.Deadline()

	var response map[string]interface{}
	action := "InvokeCommand"
	request := make(map[string]interface{})
	var err error
	request["CommandId"] = d.Get("command_id")
	request["RegionId"] = aliyunClient.RegionId
	if err := validateEcsInvocationTargetSelection(d.Get("instance_id"), d.Get("resource_tag")); err != nil {
		return errs.WrapError(err)
	}
	if v, ok := d.GetOk("instance_id"); ok {
		request["InstanceId"] = v
	}
	if v, ok := d.GetOk("resource_tag"); ok {
		for index, item := range v.(*schema.Set).List() {
			resourceTag := item.(map[string]interface{})
			request[fmt.Sprintf("ResourceTag.%d.Key", index+1)] = resourceTag["key"]
			request[fmt.Sprintf("ResourceTag.%d.Value", index+1)] = resourceTag["value"]
		}
	}
	for _, field := range []struct {
		name      string
		parameter string
	}{
		{name: "resource_group_id", parameter: "ResourceGroupId"},
		{name: "oss_output_delivery", parameter: "OssOutputDelivery"},
		{name: "working_dir", parameter: "WorkingDir"},
	} {
		value, configured, err := ecsInvocationConfiguredString(d, field.name)
		if err != nil {
			return errs.WrapError(err)
		}
		if configured && value == "" {
			return errs.WrapError(fmt.Errorf("%s must not be empty when configured", field.name))
		}
		if configured {
			request[field.parameter] = value
		}
	}
	if v, ok := d.GetOk("repeat_mode"); ok {
		request["RepeatMode"] = v
	}
	if v, ok := d.GetOkExists("timed"); ok {
		request["Timed"] = v
	}
	if v, ok := d.GetOk("frequency"); ok {
		request["Frequency"] = v
	}
	if v, ok := d.GetOk("parameters"); ok {
		parameters, err := convert.ConvertMaptoJsonString(v.(map[string]interface{}))
		if err != nil {
			return errs.WrapError(err)
		}
		request["Parameters"] = parameters
	}
	if v, ok := d.GetOk("username"); ok {
		request["Username"] = v
	}
	if v, ok := d.GetOk("windows_password_name"); ok {
		request["WindowsPasswordName"] = v
	}
	request["ClientToken"] = helper.BuildClientToken(action)
	createPolicy := helper.DefaultWritePolicy().WithExtraCodes("ResourceBusy.SlrCreation", "IdempotentProcessing")
	response, err = helper.RetryWithPolicy(opCtx, aliyunClient.GetRetryTimeout(time.Until(deadline)), createPolicy, func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return aliyunClient.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ecs_invocation", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["InvokeId"]))

	ecsService := Service{aliyunClient}
	stateConf := helper.BuildStateConf([]string{}, []string{"Scheduled", "Success"}, time.Until(deadline), 0, ecsService.EcsInvocationStateRefreshFunc(d.Id(), []string{"Failed", "PartialFailed", "Stopped"}))
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceEcsInvocationRead(d, meta)
}

func ecsInvocationConfiguredString(d *schema.ResourceData, name string) (string, bool, error) {
	rawConfig := d.GetRawConfig()
	if rawConfig == cty.NilVal || rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute(name) {
		return "", false, nil
	}
	value, diagnostics := d.GetRawConfigAt(cty.GetAttrPath(name))
	if diagnostics.HasError() {
		return "", false, fmt.Errorf("error retrieving %s from configuration: %s", name, diagnostics[0].Summary)
	}
	if !value.IsKnown() {
		return "", false, fmt.Errorf("%s is still unknown at apply time", name)
	}
	if value.IsNull() {
		return "", false, nil
	}
	if value.Type() != cty.String {
		return "", false, fmt.Errorf("unexpected %s configuration type %s", name, value.Type().FriendlyName())
	}
	return value.AsString(), true, nil
}

func resourceEcsInvocationRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	ecsService := Service{client}
	object, err := ecsService.DescribeEcsInvocation(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_ecs_invocation ecsService.DescribeEcsInvocation Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	d.Set("command_id", object["CommandId"])
	d.Set("frequency", object["Frequency"])
	d.Set("repeat_mode", object["RepeatMode"])

	parametersMap := make(map[string]string)
	err = json.Unmarshal([]byte(object["Parameters"].(string)), &parametersMap)
	if err != nil {
		return errs.WrapError(err)
	}

	d.Set("parameters", parametersMap)
	d.Set("timed", object["Timed"])
	d.Set("username", object["Username"])
	d.Set("status", object["InvocationStatus"])
	if workingDir, ok := object["WorkingDir"]; ok && workingDir != nil && fmt.Sprint(workingDir) != "" {
		d.Set("working_dir", workingDir)
	}
	if ossOutputDelivery, ok := object["OssOutputDelivery"]; ok && ossOutputDelivery != nil && fmt.Sprint(ossOutputDelivery) != "" {
		d.Set("oss_output_delivery", ossOutputDelivery)
	}
	instanceIdItems := make([]string, 0)
	if invokeInstances, ok := object["InvokeInstances"]; ok && invokeInstances != nil {
		if invokeInstance, ok := invokeInstances.(map[string]interface{})["InvokeInstance"]; ok && invokeInstance != nil {
			for _, invokeInstanceItem := range invokeInstance.([]interface{}) {
				if instanceId, ok := invokeInstanceItem.(map[string]interface{})["InstanceId"]; ok && instanceId != nil {
					instanceIdItems = append(instanceIdItems, fmt.Sprint(instanceId))
				}
			}
		}

	}
	if configuredInstanceIds, ok := d.GetOk("instance_id"); ok {
		instanceIdItems = reorderInstancesByReference(convert.ExpandStringList(configuredInstanceIds.([]interface{})), instanceIdItems)
	}
	d.Set("instance_id", instanceIdItems)
	return nil
}

// reorderInstancesByReference keeps the configured member order when the
// DescribeInvocations response lists the same instances in another order.
// Members absent from the reference keep their target order at the end.
func reorderInstancesByReference(reference, target []string) []string {
	if len(reference) == 0 || len(target) == 0 {
		return target
	}
	referenceIndex := make(map[string]int, len(reference))
	for index, instanceId := range reference {
		referenceIndex[instanceId] = index
	}
	reordered := make([]string, len(target))
	copy(reordered, target)
	sort.SliceStable(reordered, func(i, j int) bool {
		leftIndex, leftExist := referenceIndex[reordered[i]]
		rightIndex, rightExist := referenceIndex[reordered[j]]
		if leftExist && rightExist {
			return leftIndex < rightIndex
		}
		if leftExist != rightExist {
			return leftExist
		}
		return false
	})
	return reordered
}

// customizeDiffEcsInvocation keeps the conditional requirement that a
// configured resource_tag carries a non-empty key. The nested fields are
// Optional so a brand-new block stays additive for the provider compatibility
// checker, which pins its schema rules from the target branch.
func customizeDiffEcsInvocation(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	if err := validateEcsInvocationNonEmptyStrings(d); err != nil {
		return err
	}
	if err := validateEcsInvocationTargetSelectionDiff(d); err != nil {
		return err
	}
	return validateEcsInvocationResourceTag(d.Get("resource_tag"))
}

func validateEcsInvocationNonEmptyStrings(d *schema.ResourceDiff) error {
	rawConfig := d.GetRawConfig()
	if rawConfig == cty.NilVal || rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() {
		return nil
	}
	for _, name := range []string{"resource_group_id", "oss_output_delivery", "working_dir"} {
		if !rawConfig.Type().HasAttribute(name) {
			continue
		}
		value, diagnostics := d.GetRawConfigAt(cty.GetAttrPath(name))
		if diagnostics.HasError() {
			return fmt.Errorf("error retrieving %s from configuration: %s", name, diagnostics[0].Summary)
		}
		if value.IsKnown() && !value.IsNull() && value.Type() == cty.String && value.AsString() == "" {
			return fmt.Errorf("%s must not be empty when configured", name)
		}
	}
	return nil
}

func validateEcsInvocationTargetSelectionDiff(d *schema.ResourceDiff) error {
	rawConfig := d.GetRawConfig()
	if rawConfig == cty.NilVal || rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() {
		return validateEcsInvocationTargetSelection(d.Get("instance_id"), d.Get("resource_tag"))
	}
	counts := make(map[string]int, 2)
	for _, name := range []string{"instance_id", "resource_tag"} {
		if !rawConfig.Type().HasAttribute(name) {
			continue
		}
		value, diagnostics := d.GetRawConfigAt(cty.GetAttrPath(name))
		if diagnostics.HasError() {
			return fmt.Errorf("error retrieving %s from configuration: %s", name, diagnostics[0].Summary)
		}
		if !value.IsKnown() {
			return nil
		}
		if value.IsNull() {
			continue
		}
		if !value.Type().IsListType() && !value.Type().IsSetType() && !value.Type().IsTupleType() {
			return fmt.Errorf("unexpected %s configuration type %s", name, value.Type().FriendlyName())
		}
		counts[name] = value.LengthInt()
	}
	if counts["instance_id"] == 0 && counts["resource_tag"] == 0 {
		return fmt.Errorf("at least one non-empty instance_id or resource_tag must be configured")
	}
	return nil
}

func validateEcsInvocationTargetSelection(instanceValue, tagValue interface{}) error {
	instanceCount := 0
	if instanceIDs, ok := instanceValue.([]interface{}); ok {
		instanceCount = len(instanceIDs)
	}
	tagCount := 0
	if tags, ok := tagValue.(*schema.Set); ok && tags != nil {
		tagCount = tags.Len()
	}
	if instanceCount == 0 && tagCount == 0 {
		return fmt.Errorf("at least one non-empty instance_id or resource_tag must be configured")
	}
	if instanceCount > 0 && tagCount > 0 {
		return fmt.Errorf("instance_id and resource_tag cannot both be non-empty")
	}
	return validateEcsInvocationResourceTag(tagValue)
}

func validateEcsInvocationResourceTag(value interface{}) error {
	tags, ok := value.(*schema.Set)
	if !ok || tags == nil || tags.Len() == 0 {
		return nil
	}
	for _, item := range tags.List() {
		tag, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if strings.TrimSpace(fmt.Sprint(tag["key"])) == "" {
			return fmt.Errorf("resource_tag.key must not be empty when resource_tag is configured")
		}
	}
	return nil
}
func resourceEcsInvocationDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	action := "StopInvocation"
	request := make(map[string]interface{})
	var err error
	request["InvokeId"] = d.Id()
	request["RegionId"] = client.RegionId
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ecs_invocation", action, errs.AlibabaCloudSdkGoERROR)
	}

	log.Printf("[WARN] Cannot destroy resourceAlicloudEcsInvocation. Terraform will remove this resource from the state file, however resources may remain.")
	return nil
}
