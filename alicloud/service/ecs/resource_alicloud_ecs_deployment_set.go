package ecs

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudEcsDeploymentSet() *schema.Resource {
	return &schema.Resource{
		Create:        resourceAliCloudEcsDeploymentSetCreate,
		Read:          resourceAliCloudEcsDeploymentSetRead,
		Update:        resourceAliCloudEcsDeploymentSetUpdate,
		Delete:        resourceAliCloudEcsDeploymentSetDelete,
		CustomizeDiff: resourceAliCloudEcsDeploymentSetCustomizeDiff,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Schema: map[string]*schema.Schema{
			"strategy": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Availability", "AvailabilityGroup", "LowLatency"}, false),
			},
			"deployment_set_name": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringMatch(regexp.MustCompile(`^([\w\\:\-]){2,128}$`), "\t\nThe name of the deployment set.\n\nThe name must be 2 to 128 characters in length and can contain letters, digits, colons (:), underscores (_), and hyphens (-)."),
			},
			"description": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringLenBetween(2, 256),
			},
			"on_unable_to_redeploy_failed_instance": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"CancelMembershipAndStart", "KeepStopped"}, false),
			},
			"domain": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Default"}, false),
				Deprecated:   "Field `domain` has been deprecated from provider version 1.243.0.",
			},
			"granularity": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Host", "Sw", "Rack"}, false),
				Deprecated:   "Field `granularity` has been deprecated from provider version 1.243.0.",
			},
			"group_count": {
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.IntBetween(1, 7),
			},
			"type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"host", "sw", "rack"}, false),
			},
			"affinity": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntBetween(1, 10),
			},
		},
	}
}

func resourceAliCloudEcsDeploymentSetCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	action := "CreateDeploymentSet"
	request := make(map[string]interface{})
	var err error

	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken("CreateDeploymentSet")

	if v, ok := d.GetOk("strategy"); ok {
		request["Strategy"] = v
	}

	if v, ok := d.GetOk("deployment_set_name"); ok {
		request["DeploymentSetName"] = v
	}

	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}

	if v, ok := d.GetOk("on_unable_to_redeploy_failed_instance"); ok {
		request["OnUnableToRedeployFailedInstance"] = v
	}

	if v, ok := d.GetOk("domain"); ok {
		request["Domain"] = v
	}

	if v, ok := d.GetOk("granularity"); ok {
		request["Granularity"] = v
	}

	if hasDeploymentSetConfigValue(d, "group_count") {
		if err := checkDeploymentSetGroupCount(d.Get("strategy"), true); err != nil {
			return err
		}
		request["GroupCount"] = d.Get("group_count")
	}

	if hasDeploymentSetConfigValue(d, "type") {
		if err := checkDeploymentSetType(d.Get("strategy"), true); err != nil {
			return err
		}
		request["Type"] = d.Get("type")
	}

	if hasDeploymentSetConfigValue(d, "affinity") {
		if err := checkDeploymentSetAffinity(d.Get("strategy"), true); err != nil {
			return err
		}
		request["Affinity"] = d.Get("affinity")
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ecs_deployment_set", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["DeploymentSetId"]))

	return resourceAliCloudEcsDeploymentSetRead(d, meta)
}

func resourceAliCloudEcsDeploymentSetRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	ecsService := Service{client}

	object, err := ecsService.DescribeEcsDeploymentSet(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_ecs_deployment_set ecsService.DescribeEcsDeploymentSet Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("strategy", object["DeploymentStrategy"])
	d.Set("deployment_set_name", object["DeploymentSetName"])
	d.Set("description", object["DeploymentSetDescription"])
	d.Set("domain", convertEcsDeploymentSetDomainResponse(object["Domain"]))
	d.Set("granularity", convertEcsDeploymentSetGranularityResponse(object["Granularity"]))

	if v, ok := object["GroupCount"]; ok && v != nil {
		groupCount, err := convert.FormatInt(v)
		if err != nil {
			return errs.WrapError(err)
		}
		if groupCount > 0 {
			d.Set("group_count", groupCount)
		} else {
			clearDeploymentSetFieldPrior(d, "group_count", 0)
		}
	} else {
		clearDeploymentSetFieldPrior(d, "group_count", 0)
	}

	if v, ok := object["Type"]; ok && v != nil {
		if value, ok := v.(string); ok && value != "" {
			d.Set("type", convertDeploymentSetTypeResponse(value))
		} else {
			clearDeploymentSetFieldPrior(d, "type", "")
		}
	} else {
		clearDeploymentSetFieldPrior(d, "type", "")
	}

	if v, ok := object["Affinity"]; ok && v != nil {
		affinity, err := convert.FormatInt(v)
		if err != nil {
			return errs.WrapError(err)
		}
		if affinity > 0 {
			d.Set("affinity", affinity)
		} else {
			clearDeploymentSetFieldPrior(d, "affinity", 0)
		}
	} else {
		clearDeploymentSetFieldPrior(d, "affinity", 0)
	}

	return nil
}

// Clear only an existing prior so fresh and imported non-applicable fields remain unset.
func clearDeploymentSetFieldPrior(d *schema.ResourceData, key string, value interface{}) {
	if d.IsNewResource() {
		return
	}
	state := d.GetRawState()
	if state.IsNull() || !state.IsKnown() {
		return
	}
	attribute := state.GetAttr(key)
	if !attribute.IsKnown() || attribute.IsNull() {
		return
	}
	switch key {
	case "group_count":
		d.Set("group_count", value)
	case "type":
		d.Set("type", value)
	case "affinity":
		d.Set("affinity", value)
	}
}

func resourceAliCloudEcsDeploymentSetUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	var err error
	update := false

	request := map[string]interface{}{
		"RegionId":        client.RegionId,
		"DeploymentSetId": d.Id(),
	}

	if d.HasChange("deployment_set_name") {
		update = true
	}
	if v, ok := d.GetOk("deployment_set_name"); ok {
		request["DeploymentSetName"] = v
	}

	if d.HasChange("description") {
		update = true
	}
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}

	if d.HasChange("affinity") && hasDeploymentSetConfigValue(d, "affinity") {
		update = true
		if err := checkDeploymentSetAffinity(d.Get("strategy"), true); err != nil {
			return err
		}
		request["Affinity"] = d.Get("affinity")
	}

	if update {
		action := "ModifyDeploymentSetAttribute"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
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
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return resourceAliCloudEcsDeploymentSetRead(d, meta)
}

func resourceAliCloudEcsDeploymentSetDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	action := "DeleteDeploymentSet"
	var response map[string]interface{}
	var err error

	request := map[string]interface{}{
		"RegionId":        client.RegionId,
		"DeploymentSetId": d.Id(),
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutDelete)), func() *retry.RetryError {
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}

func convertEcsDeploymentSetDomainResponse(source interface{}) interface{} {
	switch source {
	case "default":
		return "Default"
	}

	return source
}

func convertEcsDeploymentSetGranularityResponse(source interface{}) interface{} {
	switch source {
	case "host":
		return "Host"
	case "sw":
		return "Sw"
	case "rack":
		return "Rack"
	}

	return source
}

func resourceAliCloudEcsDeploymentSetCustomizeDiff(ctx context.Context, d *schema.ResourceDiff, meta interface{}) error {
	strategy, strategyKnown := deploymentSetStrategyForDiff(d)
	for _, key := range []string{"group_count", "type", "affinity"} {
		if !hasDeploymentSetConfiguredValue(d, key) {
			continue
		}
		if !strategyKnown {
			return fmt.Errorf("`strategy` must be known during planning when `%s` is set", key)
		}
		switch key {
		case "group_count":
			if err := checkDeploymentSetGroupCount(strategy, true); err != nil {
				return err
			}
		case "type":
			if err := checkDeploymentSetType(strategy, true); err != nil {
				return err
			}
		case "affinity":
			if err := checkDeploymentSetAffinity(strategy, true); err != nil {
				return err
			}
		}
	}
	return nil
}

func deploymentSetStrategyForDiff(d *schema.ResourceDiff) (interface{}, bool) {
	config := d.GetRawConfig()
	if config.IsKnown() && !config.IsNull() {
		value := config.GetAttr("strategy")
		if !value.IsKnown() {
			return nil, false
		}
		if !value.IsNull() {
			return value.AsString(), true
		}
	}
	for _, key := range []string{"strategy", "domain", "granularity", "group_count", "type"} {
		if d.HasChange(key) {
			return "", true
		}
	}
	return d.Get("strategy"), true
}

func convertDeploymentSetTypeResponse(source interface{}) interface{} {
	if value, ok := source.(string); ok {
		return strings.ToLower(value)
	}

	return source
}

func checkDeploymentSetType(strategy interface{}, hasType bool) error {
	if !hasType {
		return nil
	}
	if value, ok := strategy.(string); ok && value != "" && value != "Availability" {
		return fmt.Errorf("`type` can only be set when `strategy` is `Availability`")
	}
	return nil
}

func checkDeploymentSetGroupCount(strategy interface{}, hasGroupCount bool) error {
	if !hasGroupCount {
		return nil
	}
	if value, ok := strategy.(string); !ok || value != "AvailabilityGroup" {
		return fmt.Errorf("`group_count` can only be set when `strategy` is `AvailabilityGroup`")
	}
	return nil
}

func checkDeploymentSetAffinity(strategy interface{}, hasAffinity bool) error {
	if !hasAffinity {
		return nil
	}
	if value, ok := strategy.(string); ok && value != "" && value != "Availability" {
		return fmt.Errorf("`affinity` can only be set when `strategy` is `Availability`")
	}
	return nil
}

func hasDeploymentSetConfigValue(d interface{ GetRawConfig() cty.Value }, key string) bool {
	config := d.GetRawConfig()
	if config.IsNull() || !config.IsKnown() {
		return false
	}
	value := config.GetAttr(key)
	return value.IsKnown() && !value.IsNull()
}

func hasDeploymentSetConfiguredValue(d interface{ GetRawConfig() cty.Value }, key string) bool {
	config := d.GetRawConfig()
	if config.IsNull() || !config.IsKnown() {
		return false
	}
	return !config.GetAttr(key).IsNull()
}
