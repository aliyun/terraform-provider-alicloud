package ros

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAlicloudRosStack() *schema.Resource {
	return &schema.Resource{
		Create: resourceAlicloudRosStackCreate,
		Read:   resourceAlicloudRosStackRead,
		Update: resourceAlicloudRosStackUpdate,
		Delete: resourceAlicloudRosStackDelete,
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, v interface{}) error {
			return validateRosStackTemplateSourceExclusivity(d.GetRawConfig())
		},
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(11 * time.Minute),
			Delete: schema.DefaultTimeout(6 * time.Minute),
			Update: schema.DefaultTimeout(11 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"create_option": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"deletion_protection": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"Disabled", "Enabled"}, false),
				Default:      "Disabled",
			},
			"disable_rollback": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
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
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"parameter_key": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"parameter_value": {
							Type:      schema.TypeString,
							Required:  true,
							Sensitive: true,
						},
					},
				},
			},
			"ram_role_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"replacement_option": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"retain_all_resources": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"retain_resources": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"stack_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"stack_policy_body": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringIsJSON,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					// An unset policy and an empty policy document are
					// equivalent: ROS reports a stack without a policy as an
					// empty object and Read normalizes that to the zero
					// value, so an explicitly empty document must not produce
					// a permanent diff (nor an UpdateStack the server
					// rejects).
					if isEmptyRosStackPolicyDocument(old) && isEmptyRosStackPolicyDocument(new) {
						return true
					}
					equal, _ := helper.CompareJsonTemplateAreEquivalent(old, new)
					return equal
				},
			},
			"stack_policy_during_update_body": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"stack_policy_during_update_url": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"stack_policy_url": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"tags": tags.TagsSchema(),
			"template_body": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringIsJSON,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if suppressRosStackTemplateSourceRemoval(k, old, new, d) {
						return true
					}
					equal, _ := helper.CompareJsonTemplateAreEquivalent(old, new)
					return equal
				},
			},
			"template_id": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: suppressRosStackTemplateSourceRemoval,
			},
			"template_url": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: suppressRosStackTemplateSourceRemoval,
			},
			"template_version": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"timeout_in_minutes": {
				Type:     schema.TypeInt,
				Optional: true,
				Default:  60,
			},
			"use_previous_parameters": {
				Type:     schema.TypeBool,
				Optional: true,
			},
		},
	}
}

// suppressRosStackTemplateSourceRemoval treats removing a template source
// from the configuration as a no-op. UpdateStack keeps the current template
// when no template parameter is sent, so the template cannot be cleared and
// a removal diff could never converge; the source is simply no longer
// managed, and Read keeps mirroring the source the stack actually uses.
func suppressRosStackTemplateSourceRemoval(k, old, new string, d *schema.ResourceData) bool {
	return new == ""
}

// isEmptyRosStackPolicyDocument reports whether a stack policy value means
// "no policy": unset, an empty JSON object or an empty JSON array. Read
// normalizes such remote values to the zero value.
func isEmptyRosStackPolicyDocument(s string) bool {
	switch strings.TrimSpace(s) {
	case "", "{}", "[]":
		return true
	}
	return false
}

// validateRosStackTemplateSourceExclusivity enforces the template source
// contract: TemplateBody, TemplateURL and TemplateId supply the stack
// template exclusively, so at most one of them may be non-empty in the raw
// configuration. It runs in CustomizeDiff to reject the combination at plan
// time, and again at the Create/Update entry: the plan-time pass skips
// values unknown when the plan was made (e.g. template_id referencing a
// resource created in the same apply), so a configuration declaring two
// sources can still reach apply. It reads the raw configuration instead of
// the merged diff view — a suppressed source removal leaves the stale state
// value behind, where it would false-conflict with a newly declared
// source — and treats an explicit empty string as not set, matching GetOk
// semantics: a server-accepted configuration of one non-empty source plus
// empty placeholders must stay applicable. Two or more non-empty sources
// fail fast with a clearer message than the API would return.
func validateRosStackTemplateSourceExclusivity(raw cty.Value) error {
	if raw.IsNull() || !raw.IsKnown() || !raw.Type().IsObjectType() {
		return nil
	}
	declared := make([]string, 0, 3)
	for _, key := range []string{"template_body", "template_id", "template_url"} {
		// Guard GetAttr: a raw config without the attribute (e.g. an empty
		// object when no configuration is attached) must not panic.
		if !raw.Type().HasAttribute(key) {
			continue
		}
		value := raw.GetAttr(key)
		if !value.IsNull() && value.IsKnown() && value.AsString() != "" {
			declared = append(declared, key)
		}
	}
	if len(declared) > 1 {
		return fmt.Errorf("only one of template_body, template_url or template_id may be non-empty to specify the stack template, got: %s", strings.Join(declared, ", "))
	}
	return nil
}

// validateRosStackTemplateSource enforces the CreateStack contract on the
// stack template: TemplateBody, TemplateURL and TemplateId supply the
// template exclusively, and CreateStack genuinely requires one of them.
// Combinations of two or more non-empty template sources are rejected at
// plan time (see validateRosStackTemplateSourceExclusivity); the remaining
// case (no template source at all) is rejected here with a clearer
// message than the API would return. Update
// deliberately performs no such check: UpdateStack without template
// parameters legally keeps the current template, which legacy and imported
// configurations rely on. A template_version without a template_id is
// not rejected: legacy configurations pair it with template_body, and the
// version is simply not sent to the API (see setRosStackTemplateVersion).
func validateRosStackTemplateSource(d *schema.ResourceData) error {
	_, hasBody := d.GetOk("template_body")
	_, hasURL := d.GetOk("template_url")
	_, hasID := d.GetOk("template_id")
	if !hasBody && !hasURL && !hasID {
		return fmt.Errorf("one of template_body, template_url or template_id must be set to specify the stack template")
	}
	return nil
}

// configuredRosStackTemplateSource returns the schema key of the template
// source the raw configuration declares ("template_body", "template_id" or
// "template_url") and its configured value. The raw configuration, not the
// merged state+diff view, is authoritative for what the user wrote: Read
// keeps the state mirroring the template the remote stack uses, and a
// source dropped from the configuration is suppressed at plan time while
// its stale state value survives in the merged view, where GetOk would
// report it as still set. Reading the sources there (as the version gate
// used to) would attach a source the configuration no longer declares.
// When the raw configuration is unavailable, nothing is reported.
func configuredRosStackTemplateSource(d *schema.ResourceData) (string, string) {
	for _, key := range []string{"template_body", "template_id", "template_url"} {
		value, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath(key), cty.String)
		if err != nil {
			// A top-level string attribute cannot fail a raw-config read in a
			// real apply; treat a diagnostic as "not declared" rather than
			// guessing from the merged view.
			continue
		}
		if !value.IsNull() && value.IsKnown() && value.AsString() != "" {
			return key, value.AsString()
		}
	}
	return "", ""
}

// rosStackTemplateSourceRequestKeys maps the schema key of a template
// source to the UpdateStack/CreateStack request parameter carrying it.
var rosStackTemplateSourceRequestKeys = map[string]string{
	"template_body": "TemplateBody",
	"template_id":   "TemplateId",
	"template_url":  "TemplateURL",
}

// setRosStackTemplateVersion adds TemplateVersion to a CreateStack or
// UpdateStack request. The parameter only takes effect together with
// TemplateId, so legacy configurations that pair template_version with
// template_body or template_url keep working: the version is silently
// not sent instead of being rejected. The gate reads the configured
// template source, not the merged view: after a source switch the state
// still mirrors the old template_id, which must not attach the version
// to a request that declares another source.
func setRosStackTemplateVersion(request map[string]interface{}, d *schema.ResourceData) {
	if v, ok := d.GetOk("template_version"); ok {
		if source, _ := configuredRosStackTemplateSource(d); source == "template_id" {
			request["TemplateVersion"] = v
		}
	}
}

func resourceAlicloudRosStackCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	rosService := RosService{client}
	var response map[string]interface{}
	action := "CreateStack"
	request := make(map[string]interface{})
	var err error
	// The plan-time CustomizeDiff pass skips plan-time unknown values (see
	// validateRosStackTemplateSourceExclusivity); re-check the raw
	// configuration before sending anything to the API.
	if err := validateRosStackTemplateSourceExclusivity(d.GetRawConfig()); err != nil {
		return err
	}
	if err := validateRosStackTemplateSource(d); err != nil {
		return err
	}
	if v, ok := d.GetOk("create_option"); ok {
		request["CreateOption"] = v
	}

	if v, ok := d.GetOk("deletion_protection"); ok {
		request["DeletionProtection"] = v
	}

	if v, ok := d.GetOkExists("disable_rollback"); ok {
		request["DisableRollback"] = v
	}

	if v, ok := d.GetOk("notification_urls"); ok {
		request["NotificationURLs"] = v.(*schema.Set).List()
	}

	if v, ok := d.GetOk("parameters"); ok {
		parameters := make([]map[string]interface{}, len(v.(*schema.Set).List()))
		for i, j := range v.(*schema.Set).List() {
			parameters[i] = make(map[string]interface{})
			parameters[i]["ParameterKey"] = j.(map[string]interface{})["parameter_key"]
			parameters[i]["ParameterValue"] = j.(map[string]interface{})["parameter_value"]
		}
		request["Parameters"] = parameters
	}

	if v, ok := d.GetOk("ram_role_name"); ok {
		request["RamRoleName"] = v
	}

	request["RegionId"] = client.RegionId
	request["StackName"] = d.Get("stack_name")
	if v, ok := d.GetOk("stack_policy_body"); ok {
		request["StackPolicyBody"] = v
	}

	if v, ok := d.GetOk("stack_policy_url"); ok {
		request["StackPolicyURL"] = v
	}

	if v, ok := d.GetOk("template_body"); ok {
		request["TemplateBody"] = v
	}

	if v, ok := d.GetOk("template_id"); ok {
		request["TemplateId"] = v
	}

	if v, ok := d.GetOk("template_url"); ok {
		request["TemplateURL"] = v
	}

	setRosStackTemplateVersion(request, d)

	if v, ok := d.GetOk("timeout_in_minutes"); ok {
		request["TimeoutInMinutes"] = v
	}

	request["ClientToken"] = helper.BuildClientToken("CreateStack")
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("ROS", "2019-09-10", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ros_stack", action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)

	d.SetId(fmt.Sprint(response["StackId"]))
	stateConf := helper.BuildStateConf([]string{}, []string{"CREATE_COMPLETE"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, rosService.RosStackStateRefreshFunc(d.Id(), []string{"CREATE_FAILED", "CREATE_ROLLBACK_COMPLETE", "CREATE_ROLLBACK_FAILED"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAlicloudRosStackUpdate(d, meta)
}
func resourceAlicloudRosStackRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	rosService := RosService{client}
	stackId := d.Id()
	object, err := rosService.DescribeRosStack(stackId)
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_ros_stack rosService.DescribeRosStack Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	d.Set("deletion_protection", object["DeletionProtection"])
	d.Set("disable_rollback", object["DisableRollback"])

	parameters := make([]map[string]interface{}, 0)
	if parametersList, ok := object["Parameters"].([]interface{}); ok {
		for _, v := range parametersList {
			if m1, ok := v.(map[string]interface{}); ok {
				temp1 := map[string]interface{}{
					"parameter_key":   m1["ParameterKey"],
					"parameter_value": m1["ParameterValue"],
				}
				if !strings.HasPrefix(v.(map[string]interface{})["ParameterKey"].(string), "ALIYUN::") {
					parameters = append(parameters, temp1)
				}
			}
		}
	}
	if err := d.Set("parameters", parameters); err != nil {
		return errs.WrapError(err)
	}
	d.Set("ram_role_name", object["RamRoleName"])
	d.Set("stack_name", object["StackName"])
	d.Set("status", object["Status"])
	timeout_in_minutesVal, err := convert.FormatInt(object["TimeoutInMinutes"])
	if err != nil {
		return err
	}
	d.Set("timeout_in_minutes", timeout_in_minutesVal)

	// The template source state mirrors the template the remote stack
	// actually uses. GetStack reports only the source in use: TemplateId for
	// a custom or shared template, TemplateURL for a URL template, and
	// neither for an inline body, whose content is fetched with GetTemplate.
	// Every read clears all three source fields and writes back only what
	// the remote reports, so a source the stack no longer uses (e.g. after
	// an out-of-band switch to an inline body) is cleared as well: the next
	// plan then shows the drift and the following update re-sends the
	// configured source, re-aligning the stack with it. Conversely, removing
	// a source from the configuration converges without any update: ROS
	// cannot clear a template, and the schema-level diff suppression treats
	// such a removal as a no-op while Read keeps mirroring the source the
	// stack actually uses.
	d.Set("template_id", "")
	d.Set("template_url", "")
	d.Set("template_body", "")
	if templateID, _ := object["TemplateId"].(string); templateID != "" {
		d.Set("template_id", templateID)
		// Write back the version in use only when the configuration manages
		// it and the stack reports one: an unspecified version must not
		// absorb the remote default version, and a shared template may
		// report no version at all, in which case the configured value is
		// kept.
		if _, hasVersion := d.GetOk("template_version"); hasVersion {
			if v, _ := object["TemplateVersion"].(string); v != "" {
				d.Set("template_version", v)
			}
		}
	} else if templateURL, _ := object["TemplateURL"].(string); templateURL != "" {
		d.Set("template_url", templateURL)
	} else {
		template, err := rosService.DescribeRosTemplateByStackId(stackId)
		if err != nil {
			return errs.WrapError(err)
		}
		d.Set("template_body", template["TemplateBody"])
	}

	listTagResourcesObject, err := rosService.ListTagResources(stackId, "stack")
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("tags", tags.TagsToMap(listTagResourcesObject))

	getStackPolicyObject, err := rosService.GetStackPolicy(stackId)
	if err != nil {
		return errs.WrapError(err)
	}
	if policyBody := getStackPolicyObject["StackPolicyBody"]; policyBody != nil {
		switch v := policyBody.(type) {
		case string:
			// An empty remote policy is stored as the zero value instead of
			// being skipped: a policy removed outside Terraform then shows up
			// as drift on the next plan instead of the prior state silently
			// persisting. The zero value is equivalent to unset for diffing
			// purposes, so a stack that never had a policy shows no diff.
			if isEmptyRosStackPolicyDocument(v) {
				v = ""
			}
			d.Set("stack_policy_body", v)
		default:
			if marshaled, err := json.Marshal(v); err == nil {
				body := string(marshaled)
				if isEmptyRosStackPolicyDocument(body) {
					body = ""
				}
				d.Set("stack_policy_body", body)
			}
		}
	} else {
		// GetStackPolicy omits StackPolicyBody entirely for a stack without
		// a policy; normalize that to the zero value too, for the same drift
		// visibility as an explicitly empty remote policy.
		d.Set("stack_policy_body", "")
	}
	return nil
}

func resourceAlicloudRosStackUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	rosService := RosService{client}
	var response map[string]interface{}
	var err error
	// No template source is required here: UpdateStack accepts requests
	// without template parameters and keeps the current template, which
	// legacy configurations (template_version without template_id) and
	// imported stacks whose configuration manages only non-template
	// attributes (e.g. tags) rely on. A missing source is only fatal at
	// create time, where CreateStack genuinely requires one (see Create);
	// combinations of sources are rejected at plan time by CustomizeDiff —
	// which skips plan-time unknown values — and re-checked here so a
	// configuration declaring two sources (e.g. template_body plus a
	// template_id that was unknown at plan time) fails before any
	// UpdateStack is sent, instead of silently dropping one source and
	// desynchronizing the state.
	if err := validateRosStackTemplateSourceExclusivity(d.GetRawConfig()); err != nil {
		return err
	}
	d.Partial(true)

	if d.HasChange("tags") {
		if err := rosService.SetResourceTags(d, "stack"); err != nil {
			return errs.WrapError(err)
		}
	}
	update := false
	request := map[string]interface{}{
		"StackId": d.Id(),
	}
	request["RegionId"] = client.RegionId
	if !d.IsNewResource() && d.HasChange("disable_rollback") {
		update = true
		request["DisableRollback"] = d.Get("disable_rollback")
	}
	if !d.IsNewResource() && d.HasChange("parameters") {
		update = true
		parameters := make([]map[string]interface{}, len(d.Get("parameters").(*schema.Set).List()))
		for i, v := range d.Get("parameters").(*schema.Set).List() {
			parameters[i] = make(map[string]interface{})
			parameters[i]["ParameterKey"] = v.(map[string]interface{})["parameter_key"]
			parameters[i]["ParameterValue"] = v.(map[string]interface{})["parameter_value"]
		}
		request["Parameters"] = parameters
	}
	if !d.IsNewResource() && d.HasChange("ram_role_name") {
		update = true
		request["RamRoleName"] = d.Get("ram_role_name")
	}
	if !d.IsNewResource() && d.HasChange("stack_policy_body") {
		update = true
		request["StackPolicyBody"] = d.Get("stack_policy_body")
	}
	// A template source only triggers an update when the configuration
	// actively declares one. Dropping a source from the configuration (or
	// never declaring one, as imported stacks do) is suppressed at plan
	// time (see suppressRosStackTemplateSourceRemoval) while its stale
	// state value survives in the merged view, so the template gates and
	// the request construction below read the source the configuration
	// declares (see configuredRosStackTemplateSource), never the merged
	// view: the request carries at most the one declared source, which
	// UpdateStack requires. When no source is declared the request keeps
	// no template parameters, which the server interprets as keeping the
	// current template; an update fired by the removal alone would send a
	// pointless UpdateStack that can never converge the diff.
	if !d.IsNewResource() && d.HasChange("template_body") && d.Get("template_body") != "" {
		update = true
	}
	if !d.IsNewResource() && d.HasChange("template_id") && d.Get("template_id") != "" {
		update = true
	}
	if !d.IsNewResource() && d.HasChange("template_url") && d.Get("template_url") != "" {
		update = true
	}
	// Removing template_version while keeping template_id must fire an
	// update as well: UpdateStack with TemplateId and no TemplateVersion
	// switches the stack to the template's default version, which is the
	// convergence the removal asks for. Skipping it (as the old empty-value
	// gate did) would leave the remote on the old version until some
	// unrelated field fires an update that then switches versions out of
	// the blue.
	if source, _ := configuredRosStackTemplateSource(d); !d.IsNewResource() && d.HasChange("template_version") && source == "template_id" {
		update = true
		// The version is only sent together with a template_id (see
		// setRosStackTemplateVersion); an isolated version change without
		// one is not sent to the API, so it must not fire an UpdateStack
		// the server would reject either way. The change still lands in
		// the local state, which is the closest the API allows.
	}
	if !d.IsNewResource() && d.HasChange("timeout_in_minutes") {
		update = true
		request["TimeoutInMinutes"] = d.Get("timeout_in_minutes")
	}
	if update {
		if _, ok := d.GetOk("replacement_option"); ok {
			request["ReplacementOption"] = d.Get("replacement_option")
		}
		if _, ok := d.GetOk("stack_policy_during_update_body"); ok {
			request["StackPolicyDuringUpdateBody"] = d.Get("stack_policy_during_update_body")
		}
		if _, ok := d.GetOk("stack_policy_during_update_url"); ok {
			request["StackPolicyDuringUpdateURL"] = d.Get("stack_policy_during_update_url")
		}
		if _, ok := d.GetOk("stack_policy_url"); ok {
			request["StackPolicyURL"] = d.Get("stack_policy_url")
		}
		// Only the configuration-declared source enters the request. The
		// merged view would also report the stale mirror of a source the
		// configuration dropped or switched away from, and UpdateStack
		// rejects requests carrying more than one of TemplateBody,
		// TemplateURL and TemplateId.
		if source, value := configuredRosStackTemplateSource(d); source != "" {
			request[rosStackTemplateSourceRequestKeys[source]] = value
		}
		setRosStackTemplateVersion(request, d)
		if _, ok := d.GetOkExists("use_previous_parameters"); ok {
			request["UsePreviousParameters"] = d.Get("use_previous_parameters")
		}
		action := "UpdateStack"
		request["ClientToken"] = helper.BuildClientToken("UpdateStack")
		// A stack only accepts one action at a time; 409 ActionInProgress is a
		// transient lock held by a still-running action (e.g. the CREATE that
		// just completed), so retry until the lock is released.
		response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutUpdate), helper.DefaultWritePolicy().WithExtraCodes("ActionInProgress"), func() (map[string]interface{}, error) {
			return client.RpcPost("ROS", "2019-09-10", action, nil, request, false)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		stateConf := helper.BuildStateConf([]string{}, []string{"UPDATE_COMPLETE"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rosService.RosStackStateRefreshFunc(d.Id(), []string{"UPDATE_FAILED", "ROLLBACK_FAILED"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	d.Partial(false)
	return resourceAlicloudRosStackRead(d, meta)
}
func resourceAlicloudRosStackDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	rosService := RosService{client}
	action := "DeleteStack"
	var response map[string]interface{}
	var err error
	request := map[string]interface{}{
		"StackId": d.Id(),
	}

	if v, ok := d.GetOk("ram_role_name"); ok {
		request["RamRoleName"] = v
	}
	request["RegionId"] = client.RegionId
	if v, ok := d.GetOkExists("retain_all_resources"); ok {
		request["RetainAllResources"] = v
	}
	if v, ok := d.GetOk("retain_resources"); ok {
		request["RetainResources"] = v.(*schema.Set).List()
	}
	// 409 ActionInProgress means a previous stack action has not finished
	// yet; retry until the stack accepts the delete.
	response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutDelete), helper.DefaultWritePolicy().WithExtraCodes("ActionInProgress"), func() (map[string]interface{}, error) {
		return client.RpcPost("ROS", "2019-09-10", action, nil, request, false)
	})
	if err == nil {
		logs.AddDebug(action, response, request)
	}
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"StackNotFound"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	stateConf := helper.BuildStateConf([]string{}, []string{"DELETE_COMPLETE"}, d.Timeout(schema.TimeoutDelete), 5*time.Second, rosService.RosStackStateRefreshFunc(d.Id(), []string{"DELETE_FAILED"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}
