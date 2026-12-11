// Package apig. This file is generated automatically. Please do not modify it manually, thank you!
package apig

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourcePolicy() *schema.Resource {
	return &schema.Resource{
		Create: resourcePolicyCreate,
		Read:   resourcePolicyRead,
		Update: resourcePolicyUpdate,
		Delete: resourcePolicyDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		// Standalone mode carries the conditional-required rule of the v2 CRUD
		// family: the CreatePolicy and UpdatePolicy bodies both require name,
		// while the v1 create-and-attach APIs accept a request without one.
		// The plan therefore rejects a standalone configuration whose
		// policy_name is empty — creating without the name and removing the
		// name from an existing standalone policy alike — instead of letting
		// apply send a request the service answers with 400.
		//
		// Attach mode is not checked here: a list whose elements reference
		// resources the same apply creates is unknown at plan time and reads
		// as an empty list, so the pair and mode discrimination stays with the
		// schema's RequiredWith for known-value mismatches and with the
		// authoritative create-time guards once the values resolve.
		//
		// A policy_name that itself waits on the same apply is likewise
		// unknown and reads as an empty string, so the plan check defers while
		// it or attach_resource_type is unresolved and the create/update
		// guards decide once the value is known.
		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, v interface{}) error {
			return policyValidateStandaloneNamePlan(
				diff.NewValueKnown("policy_name"), diff.NewValueKnown("attach_resource_type"),
				diff.Get("attach_resource_type").(string),
				convert.ConvertToInterfaceArray(diff.Get("attach_resource_ids")),
				diff.Get("policy_name").(string))
		},
		Schema: map[string]*schema.Schema{
			"attach_resource_ids": {
				Type:         schema.TypeList,
				Optional:     true,
				ForceNew:     true,
				Elem:         &schema.Schema{Type: schema.TypeString},
				RequiredWith: []string{"attach_resource_type"},
			},
			"attach_resource_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				RequiredWith: []string{"attach_resource_ids"},
			},
			"environment_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"gateway_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"policy_class_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"policy_class_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"policy_config": {
				Type:     schema.TypeString,
				Required: true,
			},
			"policy_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
		},
	}
}

// policyAttachMode reports whether the configuration declares the
// create-and-attach mode: a non-empty attach_resource_type and a non-empty
// attach_resource_ids must both be present. Omitting both creates a
// standalone policy through the v2 CreatePolicy API and leaves the mounts to
// alicloud_apig_policy_attachment; setting both keeps the original
// CreateAndAttachPolicy behavior.
func policyAttachMode(attachResourceType string, attachResourceIds []interface{}) bool {
	return attachResourceType != "" && len(attachResourceIds) > 0
}

// policyValidateAttachConfig rejects configurations that set only one of
// attach_resource_type and attach_resource_ids: the v1 create-and-attach APIs
// need both, and the v2 standalone APIs accept neither. The schema declares
// the same constraint structurally through RequiredWith, so an ordinary
// mismatch already fails the plan; this create-time guard stays authoritative
// for the shapes RequiredWith cannot see — an explicitly empty
// attach_resource_ids counts as set for the schema validator, so it passes
// the plan and must be rejected here.
func policyValidateAttachConfig(attachResourceType string, attachResourceIds []interface{}) error {
	if (attachResourceType != "") != (len(attachResourceIds) > 0) {
		return fmt.Errorf("'attach_resource_type' and 'attach_resource_ids' must be set together: set both to create the policy and attach it in one step, or omit both to create a standalone policy whose mounts are managed by alicloud_apig_policy_attachment")
	}
	return nil
}

// policyValidateStandaloneName rejects an empty policy_name outside the
// create-and-attach mode: the v2 CreatePolicy and UpdatePolicy bodies both
// declare name required, so a standalone policy must carry a name on every
// write, while the v1 CreateAndAttachPolicy family accepts a request without
// one. The plan-time check (policyValidateStandaloneNamePlan) rejects the same
// configuration shapes once their values are known; this guard stays
// authoritative for values that resolve after the plan and for requests that
// reach apply without a plan validation, in the same layered style as
// policyValidateAttachConfig.
func policyValidateStandaloneName(attachMode bool, policyName string) error {
	if !attachMode && policyName == "" {
		return fmt.Errorf("'policy_name' is required when 'attach_resource_type' and 'attach_resource_ids' are omitted (standalone mode): the APIG CreatePolicy and UpdatePolicy APIs require name; set the attach fields to create and attach the policy in one step, or provide 'policy_name'")
	}
	return nil
}

// policyValidateStandaloneNamePlan is the plan-time half of the standalone
// name rule. diff.Get reads a plan-time unknown as its zero value, so a
// policy_name the same apply resolves looks empty here and an unknown
// attach_resource_type hides a declared attach mode; while either is still
// unknown the check stays silent and the create and update guards decide
// once the values resolve. A known attach configuration — non-empty type or
// ids — keeps the v1 contract that leaves the name optional.
func policyValidateStandaloneNamePlan(policyNameKnown, attachTypeKnown bool, attachResourceType string, attachResourceIds []interface{}, policyName string) error {
	if !policyNameKnown || !attachTypeKnown {
		return nil
	}
	if attachResourceType != "" || len(attachResourceIds) > 0 {
		return nil
	}
	return policyValidateStandaloneName(policyAttachMode(attachResourceType, attachResourceIds), policyName)
}

func resourcePolicyCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*connectivity.AliyunClient)

	attachResourceType := d.Get("attach_resource_type").(string)
	attachResourceIds := convert.ConvertToInterfaceArray(d.Get("attach_resource_ids"))
	if err := policyValidateAttachConfig(attachResourceType, attachResourceIds); err != nil {
		return err
	}
	attachMode := policyAttachMode(attachResourceType, attachResourceIds)
	if err := policyValidateStandaloneName(attachMode, d.Get("policy_name").(string)); err != nil {
		return err
	}

	// A standalone policy is created through the v2 CreatePolicy API; a policy
	// created and attached in one step keeps the original v1
	// CreateAndAttachPolicy call. The v2 API body carries only the policy
	// itself (name, className, config), so the attach and scoping fields are
	// added in attach mode alone.
	action := "/v1/policies"
	if !attachMode {
		action = "/v2/policies"
	}
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	body := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	if attachMode {
		if v, ok := d.GetOk("environment_id"); ok {
			request["environmentId"] = v
		}
		request["attachResourceType"] = attachResourceType
		if v, ok := d.GetOk("gateway_id"); ok {
			request["gatewayId"] = v
		}
	}
	if v, ok := d.GetOk("policy_name"); ok {
		request["name"] = v
	}
	if attachMode {
		request["attachResourceIds"] = attachResourceIds
	}

	request["className"] = d.Get("policy_class_name")
	request["config"] = d.Get("policy_config")
	body = request
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RoaPost("APIG", "2024-03-27", action, query, nil, body, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"Conflict.DomainIsProcessing"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_apig_policy", action, errs.AlibabaCloudSdkGoERROR)
	}

	id, _ := jsonpath.Get("$.data.policyId", response)
	d.SetId(fmt.Sprint(id))

	return resourcePolicyRead(d, meta)
}

func resourcePolicyRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	apigServiceV2 := NewService(client)

	objectRaw, err := apigServiceV2.DescribeApigPolicy(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_apig_policy DescribeApigPolicy Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("policy_class_id", objectRaw["classId"])
	d.Set("policy_class_name", objectRaw["className"])
	d.Set("policy_config", objectRaw["config"])
	d.Set("policy_name", objectRaw["name"])

	return nil
}

func resourcePolicyUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	var body map[string]interface{}
	update := false

	var err error
	policyId := d.Id()
	// Both attach fields are ForceNew, so an update keeps the API family the
	// resource was created with: attach mode updates through the v1
	// UpdateAndAttachPolicy API, standalone mode through the v2 UpdatePolicy
	// API, whose body carries only the policy itself (name, config).
	attachMode := policyAttachMode(d.Get("attach_resource_type").(string), convert.ConvertToInterfaceArray(d.Get("attach_resource_ids")))
	if err := policyValidateStandaloneName(attachMode, d.Get("policy_name").(string)); err != nil {
		return err
	}
	action := fmt.Sprintf("/v1/policies/%s", policyId)
	if !attachMode {
		action = fmt.Sprintf("/v2/policies/%s", policyId)
	}
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})

	if attachMode {
		if v, ok := d.GetOk("environment_id"); ok {
			request["environmentId"] = v
		}
		request["attachResourceType"] = d.Get("attach_resource_type")
	}
	if d.HasChange("policy_name") {
		update = true
	}
	if v, ok := d.GetOk("policy_name"); ok || d.HasChange("policy_name") {
		request["name"] = v
	}
	if attachMode {
		if v, ok := d.GetOk("attach_resource_ids"); ok {
			attachResourceIdsMapsArray := convert.ConvertToInterfaceArray(v)

			request["attachResourceIds"] = attachResourceIdsMapsArray
		}

		if v, ok := d.GetOk("gateway_id"); ok {
			request["gatewayId"] = v
		}
	}
	if d.HasChange("policy_config") {
		update = true
	}
	request["config"] = d.Get("policy_config")
	body = request
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RoaPut("APIG", "2024-03-27", action, query, nil, body, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"Conflict.DomainIsProcessing"}) || helper.NeedRetry(err) {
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

	return resourcePolicyRead(d, meta)
}

func resourcePolicyDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*connectivity.AliyunClient)
	policyId := d.Id()
	// The delete keeps the API family the state records: attach mode keeps the
	// original v1 DetachAndDeletePolicy semantics, standalone mode deletes
	// through the v2 DeletePolicy API. Imported policies read back without the
	// attach fields (GetPolicy returns the policy itself, never its mounts)
	// and therefore delete standalone.
	attachMode := policyAttachMode(d.Get("attach_resource_type").(string), convert.ConvertToInterfaceArray(d.Get("attach_resource_ids")))
	action := fmt.Sprintf("/v1/policies/%s", policyId)
	if !attachMode {
		action = fmt.Sprintf("/v2/policies/%s", policyId)
	}
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	var err error
	request = make(map[string]interface{})

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RoaDelete("APIG", "2024-03-27", action, query, nil, nil, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"Conflict.DomainIsProcessing"}) || helper.NeedRetry(err) {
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
