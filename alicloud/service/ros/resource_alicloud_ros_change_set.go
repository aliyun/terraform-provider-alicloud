package ros

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net"
	"net/url"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	yamlV3 "gopkg.in/yaml.v3"
)

var rosChangeSetCreateWaitDelay = 60 * time.Second

// Indirection keeps unit tests able to intercept RPC calls regardless of wrapper inlining.
var (
	rosChangeSetRpcPostWithContext = func(client *client.AliyunClient, ctx context.Context, apiProductCode, apiVersion, apiName string, query, body map[string]interface{}) (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, apiProductCode, apiVersion, apiName, query, body)
	}
	rosChangeSetRpcPost = func(client *client.AliyunClient, apiProductCode, apiVersion, apiName string, query, body map[string]interface{}, autoRetry bool) (map[string]interface{}, error) {
		return client.RpcPost(apiProductCode, apiVersion, apiName, query, body, autoRetry)
	}
)

// tfproviderlint v0.31.0 classifies a resource that registers CreateContext
// without a legacy Create field as a data source; this is a resource schema.
//
// lintignore: S024
func resourceAlicloudRosChangeSet() *schema.Resource {
	resource := &schema.Resource{
		CreateContext: resourceAlicloudRosChangeSetCreate,
		Read:          resourceAlicloudRosChangeSetRead,
		Delete:        resourceAlicloudRosChangeSetDelete,
		CustomizeDiff: resourceAlicloudRosChangeSetCustomizeDiff,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(11 * time.Minute),
			Delete: schema.DefaultTimeout(20 * time.Minute),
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
			"recreate_config_only_state": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"notification_urls": {
				Type:     schema.TypeSet,
				Optional: true,
				MaxItems: 5,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				ForceNew: true,
			},
			"parallelism": {
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.IntAtLeast(0),
			},
			"parameters": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				MaxItems: 200,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"parameter_key": {
							Type:     schema.TypeString,
							Required: true,
							// SDKv2 does not propagate the parent set's ForceNew
							// to *schema.Resource elements; mark the fields so a
							// parameter-only change still replaces the change set.
							ForceNew: true,
						},
						"parameter_value": {
							Type:      schema.TypeString,
							Required:  true,
							Sensitive: true,
							ForceNew:  true,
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
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"resources_to_import": {
				Type:     schema.TypeSet,
				Optional: true,
				MaxItems: 300,
				ForceNew: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"resource_identifier": {
							Type:     schema.TypeMap,
							Optional: true,
							ForceNew: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"logical_resource_id": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"resource_type": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
					},
				},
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
			"tags": {
				Type:     schema.TypeMap,
				Optional: true,
				Computed: true,
				ForceNew: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"taint_resources": {
				Type:     schema.TypeSet,
				Optional: true,
				MaxItems: 100,
				ForceNew: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"template_body": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
				// Explicit empty string keeps the base zero-value semantics
				// (treated as unset). Non-empty values accept JSON or YAML;
				// source-count validation stays in CustomizeDiff/Create so
				// existing and imported configurations remain plan-able.
				ValidateFunc: func(v interface{}, k string) (ws []string, es []error) {
					if s, ok := v.(string); ok && s == "" {
						return nil, nil
					}
					return validators.ValidateYamlString(v, k)
				},
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if new == "" {
						for _, attr := range []string{"template_url", "template_id", "template_scratch_id"} {
							if v, ok := d.GetOk(attr); ok && fmt.Sprint(v) != "" {
								return true
							}
						}
					}
					return rosChangeSetTemplateBodiesEquivalent(old, new)
				},
			},
			"template_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"template_scratch_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"template_url": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"template_version": {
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
		SchemaVersion: 1,
	}
	// V0 keeps the same schema, so its implied type doubles as the legacy state type.
	resource.StateUpgraders = []schema.StateUpgrader{
		{
			Version: 0,
			Type:    resource.CoreConfigSchema().ImpliedType(),
			Upgrade: resourceAlicloudRosChangeSetStateUpgradeV0,
		},
	}
	return resource
}

// resourceAlicloudRosChangeSetStateUpgradeV0 drops the response-derived stack_name
// earlier versions recorded for UPDATE change sets; StackName only applies to CREATE/IMPORT.
func resourceAlicloudRosChangeSetStateUpgradeV0(_ context.Context, rawState map[string]interface{}, _ interface{}) (map[string]interface{}, error) {
	changeSetType, _ := rawState["change_set_type"].(string)
	if strings.EqualFold(changeSetType, "UPDATE") {
		rawState["stack_name"] = ""
	}
	return rawState, nil
}

func resourceAlicloudRosChangeSetCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*client.AliyunClient)
	rosService := RosService{client}
	action := "CreateChangeSet"
	request := make(map[string]interface{})
	if ctx == nil {
		ctx = context.Background()
	}
	if err := rosChangeSetValidateCreateTemplateSource(d); err != nil {
		return diag.FromErr(err)
	}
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

	if parallelism, ok, err := rosChangeSetConfiguredParallelism(d); err != nil {
		return diag.FromErr(err)
	} else if ok {
		request["Parallelism"] = parallelism
	}

	parametersList, err := rosChangeSetConfiguredParameters(d)
	if err != nil {
		return diag.FromErr(err)
	}
	if len(parametersList) > 0 {
		request["Parameters"] = parametersList
	}

	if v, ok := d.GetOk("ram_role_name"); ok {
		request["RamRoleName"] = v
	}

	request["RegionId"] = client.RegionId
	if v, ok := d.GetOk("replacement_option"); ok {
		request["ReplacementOption"] = v
	}

	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}

	if v, ok := d.GetOk("resources_to_import"); ok {
		resourcesToImport := make([]map[string]interface{}, 0, len(v.(*schema.Set).List()))
		for _, j := range v.(*schema.Set).List() {
			item := j.(map[string]interface{})
			identifier, ok := item["resource_identifier"].(map[string]interface{})
			if !ok || len(identifier) == 0 {
				return diag.FromErr(errs.WrapErrorf(errs.Error("resource_identifier is required for each resources_to_import entry"), errs.DefaultErrorMsg, "alicloud_ros_change_set", action, errs.ProviderERROR))
			}
			logicalResourceId, _ := item["logical_resource_id"].(string)
			if logicalResourceId == "" {
				return diag.FromErr(errs.WrapErrorf(errs.Error("logical_resource_id is required for each resources_to_import entry"), errs.DefaultErrorMsg, "alicloud_ros_change_set", action, errs.ProviderERROR))
			}
			resourceType, _ := item["resource_type"].(string)
			if resourceType == "" {
				return diag.FromErr(errs.WrapErrorf(errs.Error("resource_type is required for each resources_to_import entry"), errs.DefaultErrorMsg, "alicloud_ros_change_set", action, errs.ProviderERROR))
			}
			// ResourceIdentifier is a string-to-string map serialized as a JSON
			// string; the API rejects a plain resource id value.
			identifierStr, err := convert.ConvertMaptoJsonString(identifier)
			if err != nil {
				return diag.FromErr(errs.WrapError(err))
			}
			resourcesToImport = append(resourcesToImport, map[string]interface{}{
				"ResourceIdentifier": identifierStr,
				"LogicalResourceId":  logicalResourceId,
				"ResourceType":       resourceType,
			})
		}
		request["ResourcesToImport"] = resourcesToImport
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

	if v, ok := d.GetOk("tags"); ok {
		tagsList := make([]map[string]interface{}, 0)
		for key, val := range v.(map[string]interface{}) {
			tagsList = append(tagsList, map[string]interface{}{
				"Key":   key,
				"Value": fmt.Sprint(val),
			})
		}
		request["Tags"] = tagsList
	}

	if v, ok := d.GetOk("taint_resources"); ok {
		request["TaintResources"] = v.(*schema.Set).List()
	}

	if v, ok := rosChangeSetRawString(d.GetRawConfig(), "template_body"); ok && v != "" {
		request["TemplateBody"] = v
	}

	if v, ok := d.GetOk("template_id"); ok {
		request["TemplateId"] = v
	}

	if v, ok := d.GetOk("template_scratch_id"); ok {
		request["TemplateScratchId"] = v
	}

	if v, ok := d.GetOk("template_url"); ok {
		request["TemplateURL"] = v
	}

	if v, ok := d.GetOk("template_version"); ok {
		request["TemplateVersion"] = v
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
	response, err := rosChangeSetCreateChangeSet(opCtx, client, action, request)
	if err != nil {
		switch {
		case errors.Is(err, context.Canceled):
			return diag.FromErr(errs.WrapErrorf(err, "Creating alicloud_ros_change_set %s was canceled before completion; the cancellation and the last recorded attempt error are kept as the cause", d.Get("change_set_name")))
		case errors.Is(err, context.DeadlineExceeded):
			return diag.FromErr(errs.WrapErrorf(err, "Timeout: creating alicloud_ros_change_set %s did not complete within the create timeout; the budget deadline and the last recorded attempt error are kept as the cause", d.Get("change_set_name")))
		default:
			return diag.FromErr(errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ros_change_set", action, errs.AlibabaCloudSdkGoERROR))
		}
	}
	logs.AddDebug(action, response, request)

	d.SetId(fmt.Sprint(response["ChangeSetId"]))
	if err := d.Set("recreate_config_only_state", false); err != nil {
		return diag.FromErr(err)
	}
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return diag.FromErr(errs.WrapErrorf(context.DeadlineExceeded, errs.IdMsg, d.Id()))
	}
	stateConf := helper.BuildStateConf([]string{}, []string{"CREATE_COMPLETE"}, remaining, rosChangeSetWaitDelay(remaining, rosChangeSetCreateWaitDelay), rosService.RosChangeSetStateRefreshFuncWithContext(opCtx, d.Id(), []string{}))
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		return diag.FromErr(errs.WrapErrorf(err, errs.IdMsg, d.Id()))
	}

	return diag.FromErr(resourceAlicloudRosChangeSetReadWithContext(opCtx, d, meta))
}

func rosChangeSetConfiguredParameters(d *schema.ResourceData) ([]map[string]interface{}, error) {
	rawConfig := d.GetRawConfig()
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute("parameters") {
		return nil, nil
	}
	rawParameters := rawConfig.GetAttr("parameters")
	if rawParameters.IsNull() {
		return nil, nil
	}
	if !rawParameters.IsWhollyKnown() {
		return nil, fmt.Errorf("parameters must be known at apply time")
	}
	parameters := make([]map[string]interface{}, 0, rawParameters.LengthInt())
	for it := rawParameters.ElementIterator(); it.Next(); {
		_, element := it.Element()
		if element.IsNull() || !element.Type().IsObjectType() {
			continue
		}
		parameters = append(parameters, map[string]interface{}{
			"ParameterKey":   element.GetAttr("parameter_key").AsString(),
			"ParameterValue": element.GetAttr("parameter_value").AsString(),
		})
	}
	return parameters, nil
}

const (
	// rosChangeSetReconcileTimeout bounds the same-token CreateChangeSet
	// reconciliation after the create deadline or a transient failure left
	// the first request's server-side outcome unknown.
	rosChangeSetReconcileTimeout = 30 * time.Second
)

// errRosChangeSetMissingChangeSetID marks a decodable 2xx CreateChangeSet
// response that carries no ChangeSetId. The service may still have created the
// change set, so the outcome is unknown rather than a definite failure and the
// same-token reconciliation path must run to recover the ID.
var errRosChangeSetMissingChangeSetID = errors.New("CreateChangeSet response contained no ChangeSetId")

// rosChangeSetCreateChangeSet runs CreateChangeSet with the shared write
// retry policy and a single ClientToken generated once by the caller. When
// RetryWithPolicy abandons an in-flight attempt on context deadline or
// cancellation, or a retryable failure leaves the server-side outcome
// unknown, it reconciles once more with the same ClientToken under a fresh
// bounded context. The ROS idempotency contract then returns the change set
// already accepted by the service (or creates it once if the first attempt
// never reached the server), so the caller keeps a ChangeSetId instead of
// leaving an untracked change set and stack behind.
func rosChangeSetCreateChangeSet(opCtx context.Context, client *client.AliyunClient, action string, request map[string]interface{}) (map[string]interface{}, error) {
	deadline, _ := opCtx.Deadline()
	if err := opCtx.Err(); err != nil {
		return nil, err
	}
	requestCtx, requestCancel := context.WithTimeout(opCtx, client.GetRetryTimeout(time.Until(deadline)))
	defer requestCancel()
	policy := helper.DefaultWritePolicy().WithExtraCodes("ActionInProgress")
	var attempts int32
	var lastAttemptErrMu sync.Mutex
	var lastServiceErr error
	var lastTransportErr error
	response, err := helper.RetryWithPolicy(requestCtx, 0, policy, func() (map[string]interface{}, error) {
		if err := requestCtx.Err(); err != nil {
			return nil, err
		}
		atomic.AddInt32(&attempts, 1)
		resp, callErr := rosChangeSetRpcPostWithContext(client, requestCtx, "ROS", "2019-09-10", action, nil, request)
		if callErr != nil {
			if !errors.Is(callErr, context.Canceled) && !errors.Is(callErr, context.DeadlineExceeded) {
				lastAttemptErrMu.Lock()
				if rosChangeSetTransportError(callErr) {
					lastTransportErr = callErr
				} else {
					lastServiceErr = callErr
				}
				lastAttemptErrMu.Unlock()
			}
			return nil, callErr
		}
		return resp, nil
	})
	if err == nil {
		if id := rosChangeSetResponseID(response); id != "" {
			return response, nil
		}
		err = errRosChangeSetMissingChangeSetID
		response = nil
	}
	lastAttemptErrMu.Lock()
	serviceErr := lastServiceErr
	transportErr := lastTransportErr
	lastAttemptErrMu.Unlock()
	cause := errors.Join(serviceErr, transportErr, err)
	attemptsDone := int(atomic.LoadInt32(&attempts))
	if !rosChangeSetCreateOutcomeUnknown(opCtx, err, policy, attemptsDone) {
		return response, cause
	}
	if opCtx.Err() == nil && (errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)) {
		return response, cause
	}
	if (errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)) && (attemptsDone != 1 || serviceErr != nil || transportErr != nil) {
		return response, cause
	}
	log.Printf("[WARN] CreateChangeSet outcome unknown after retry (%v); reconciling with the same ClientToken", err)
	reconciled, reconcileErr := rosChangeSetReconcileCreate(opCtx, client, action, request)
	if reconcileErr != nil {
		log.Printf("[WARN] CreateChangeSet same-token reconciliation failed: %v", reconcileErr)
		return response, cause
	}
	return reconciled, nil
}

// rosChangeSetCreateOutcomeUnknown reports whether a failed CreateChangeSet
// may still have been accepted by the service:
//   - a provably unsent final attempt only counts when an earlier attempt was
//     already dispatched (whose outcome can then be unknown);
//   - an unreadable response or a 2xx response without ChangeSetId means the
//     service answered but the write outcome is not decodable as a result, so
//     the change set may have been applied;
//   - a deadline/cancellation error after a dispatched attempt covers both the
//     create context ending and the inner retry-timeout expiring early when
//     max_retry_timeout is configured below the create budget;
//   - exhausted retryable classes (5xx, transport, throttling) cannot prove
//     the service rejected the write.
func rosChangeSetCreateOutcomeUnknown(opCtx context.Context, err error, policy helper.RetryPolicy, attempts int) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, client.ErrRpcRequestNotSent) {
		return attempts > 1
	}
	if attempts == 0 {
		return false
	}
	if errors.Is(err, errRosChangeSetMissingChangeSetID) {
		return true
	}
	if errors.Is(err, client.ErrUnreadableResponse) {
		return true
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	if opCtx.Err() != nil {
		return true
	}
	return helper.ClassifyRetryError(err, policy.ExtraRetryable) != helper.RetryClassNonRetryable
}

// rosChangeSetReconcileCreate retries CreateChangeSet with the original
// request and ClientToken under a detached bounded context so a server-accepted
// write can still be adopted after the create deadline or cancellation.
func rosChangeSetReconcileCreate(ctx context.Context, client *client.AliyunClient, action string, request map[string]interface{}) (map[string]interface{}, error) {
	reconcileCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), rosChangeSetReconcileTimeout)
	defer cancel()
	policy := helper.DefaultWritePolicy().WithExtraCodes("ActionInProgress")
	response, err := helper.RetryWithPolicy(reconcileCtx, 0, policy, func() (map[string]interface{}, error) {
		return rosChangeSetRpcPostWithContext(client, reconcileCtx, "ROS", "2019-09-10", action, nil, request)
	})
	if err != nil {
		return nil, err
	}
	if id := rosChangeSetResponseID(response); id == "" {
		return nil, fmt.Errorf("same-token CreateChangeSet reconciliation returned no ChangeSetId")
	}
	return response, nil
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

func rosChangeSetResponseID(response map[string]interface{}) string {
	if response == nil {
		return ""
	}
	id := fmt.Sprint(response["ChangeSetId"])
	if id == "" || id == "<nil>" {
		return ""
	}
	return id
}

// rosChangeSetWaitDelay bounds the status waiter's initial delay by half of
// its budget so at least one refresh poll still fits before the deadline. A
// fixed 60s delay would time out with zero polls whenever a configured create
// timeout is shorter than two minutes.
func rosChangeSetWaitDelay(remaining, defaultDelay time.Duration) time.Duration {
	if remaining <= 0 {
		return 0
	}
	if half := remaining / 2; half < defaultDelay {
		return half
	}
	return defaultDelay
}
func resourceAlicloudRosChangeSetRead(d *schema.ResourceData, meta interface{}) error {
	return resourceAlicloudRosChangeSetReadWithContext(nil, d, meta)
}

func resourceAlicloudRosChangeSetReadWithContext(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	rosService := RosService{client}
	var object map[string]interface{}
	var err error
	if ctx == nil {
		object, err = rosService.DescribeRosChangeSet(d.Id())
	} else {
		object, err = rosService.DescribeRosChangeSetWithContext(ctx, d.Id())
	}
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_ros_change_set rosService.DescribeRosChangeSet Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	if status, ok := object["Status"].(string); ok && status == "DELETE_COMPLETE" {
		log.Printf("[DEBUG] Resource alicloud_ros_change_set %s is in DELETE_COMPLETE status, removing from state", d.Id())
		d.SetId("")
		return nil
	}
	return resourceAlicloudRosChangeSetSetState(d, object)
}

func resourceAlicloudRosChangeSetSetState(d *schema.ResourceData, object map[string]interface{}) error {
	d.Set("change_set_name", object["ChangeSetName"])
	d.Set("change_set_type", object["ChangeSetType"])
	d.Set("description", object["Description"])
	d.Set("disable_rollback", object["DisableRollback"])

	configuredParameters := rosChangeSetConfiguredParameterKeys(d)
	parameters := make([]map[string]interface{}, 0)
	if parametersRaw, ok := object["Parameters"].([]interface{}); ok {
		for _, item := range parametersRaw {
			parameter, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			key := fmt.Sprint(parameter["ParameterKey"])
			if rosChangeSetPseudoParameterKey(key) {
				if _, configured := configuredParameters[key]; !configured {
					continue
				}
			}
			value := ""
			if rawValue, ok := parameter["ParameterValue"]; ok && rawValue != nil {
				value = fmt.Sprint(rawValue)
			}
			parameters = append(parameters, map[string]interface{}{
				"parameter_key":   key,
				"parameter_value": value,
			})
		}
	}
	if err := d.Set("parameters", parameters); err != nil {
		return errs.WrapError(err)
	}
	resourceGroupId := ""
	if v, ok := object["ResourceGroupId"]; ok && v != nil {
		resourceGroupId = fmt.Sprint(v)
	}
	if err := d.Set("resource_group_id", resourceGroupId); err != nil {
		return errs.WrapError(err)
	}
	d.Set("stack_id", object["StackId"])
	if !strings.EqualFold(fmt.Sprint(object["ChangeSetType"]), "UPDATE") || !rosChangeSetStackNameConfigured(d) {
		d.Set("stack_name", object["StackName"])
	}
	d.Set("status", object["Status"])
	if err := d.Set("tags", rosChangeSetTagsToMap(object["Tags"])); err != nil {
		return errs.WrapError(err)
	}
	d.Set("template_body", object["TemplateBody"])
	timeout_in_minutesVal, err := convert.FormatInt(object["TimeoutInMinutes"])
	if err != nil {
		return err
	}
	d.Set("timeout_in_minutes", timeout_in_minutesVal)
	return nil
}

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

var rosChangeSetReplacementForceNewAttributes = []string{
	"change_set_name",
	"change_set_type",
	"description",
	"disable_rollback",
	"resource_group_id",
	"stack_id",
	"stack_name",
	"tags",
	"template_body",
	"timeout_in_minutes",
}

func rosChangeSetReplacementPlanned(d *schema.ResourceDiff, rawConfig cty.Value) bool {
	if rawConfig.IsNull() {
		return false
	}
	if !rawConfig.IsKnown() {
		return true
	}
	if !rawConfig.Type().IsObjectType() {
		return false
	}
	for _, attr := range rosChangeSetReplacementForceNewAttributes {
		if rosChangeSetForceNewChanged(d, attr) || rosChangeSetRawForceNewUnknown(rawConfig, attr) {
			return true
		}
	}
	for _, attr := range rosChangeSetConfigOnlyForceNewAttributes {
		if rosChangeSetForceNewChanged(d, attr) || rosChangeSetRawForceNewUnknown(rawConfig, attr) || rosChangeSetRawForceNewConfiguredButStateMissing(d, rawConfig, attr) {
			return true
		}
	}
	return rosChangeSetTemplateBodyRemovalRequiresReplacement(d, rawConfig)
}

func rosChangeSetTemplateBodyRemovalRequiresReplacement(d *schema.ResourceDiff, rawConfig cty.Value) bool {
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute("template_body") || !rawConfig.GetAttr("template_body").IsNull() {
		return false
	}
	for _, attr := range []string{"template_url", "template_id", "template_scratch_id"} {
		if rawConfig.Type().HasAttribute(attr) && !rawConfig.GetAttr(attr).IsNull() {
			return false
		}
	}
	rawState := d.GetRawState()
	if rawState.IsNull() || !rawState.IsKnown() || !rawState.Type().IsObjectType() || !rawState.Type().HasAttribute("template_body") {
		return false
	}
	templateBody := rawState.GetAttr("template_body")
	if templateBody.IsNull() || !templateBody.IsKnown() || templateBody.Type() != cty.String || templateBody.AsString() == "" {
		return false
	}
	if rawState.Type().HasAttribute("recreate_config_only_state") && !rawState.GetAttr("recreate_config_only_state").IsNull() {
		return true
	}
	if rawState.Type().HasAttribute("resources_to_import") {
		resources := rawState.GetAttr("resources_to_import")
		if !resources.IsNull() && resources.IsKnown() && resources.LengthInt() == 0 {
			return false
		}
	}
	for _, attr := range rosChangeSetConfigOnlyForceNewAttributes {
		if rawState.Type().HasAttribute(attr) && rosChangeSetRawStateValueConfigured(rawState.GetAttr(attr)) {
			return true
		}
	}
	return true
}

func rosChangeSetRawStateValueConfigured(value cty.Value) bool {
	if value.IsNull() {
		return false
	}
	if !value.IsKnown() {
		return true
	}
	if value.Type() == cty.String {
		return value.AsString() != ""
	}
	if value.Type().IsSetType() || value.Type().IsListType() || value.Type().IsMapType() {
		return value.LengthInt() > 0
	}
	return true
}

func rosChangeSetConfigOnlyNeedsRecreation(d *schema.ResourceDiff, rawConfig cty.Value) bool {
	for _, attr := range rosChangeSetConfigOnlyForceNewAttributes {
		if rosChangeSetRawForceNewConfiguredButStateMissing(d, rawConfig, attr) {
			return true
		}
	}
	return false
}

func rosChangeSetRawForceNewConfiguredButStateMissing(d *schema.ResourceDiff, rawConfig cty.Value, attr string) bool {
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute(attr) || rawConfig.GetAttr(attr).IsNull() {
		return false
	}
	rawState := d.GetRawState()
	if rawState.IsNull() || !rawState.IsKnown() || !rawState.Type().IsObjectType() {
		return false
	}
	if !rawState.Type().HasAttribute(attr) {
		return true
	}
	return rawState.GetAttr(attr).IsNull()
}

func rosChangeSetTemplateBodiesEquivalent(first, second string) bool {
	var left yamlV3.Node
	if err := yamlV3.Unmarshal([]byte(first), &left); err != nil {
		return false
	}
	var right yamlV3.Node
	if err := yamlV3.Unmarshal([]byte(second), &right); err != nil {
		return false
	}
	return rosChangeSetCanonicalYAMLNode(&left) == rosChangeSetCanonicalYAMLNode(&right)
}

func rosChangeSetCanonicalYAMLNode(node *yamlV3.Node) string {
	if node == nil {
		return "null"
	}
	if node.Kind == yamlV3.DocumentNode {
		if len(node.Content) == 0 {
			return "null"
		}
		return rosChangeSetCanonicalYAMLNode(node.Content[0])
	}
	if node.Kind == yamlV3.AliasNode {
		return rosChangeSetCanonicalYAMLNode(node.Alias)
	}
	if node.Kind == yamlV3.MappingNode {
		members := make(map[string]string, len(node.Content)/2)
		for i := 0; i+1 < len(node.Content); i += 2 {
			members[node.Content[i].Value] = rosChangeSetCanonicalYAMLNode(node.Content[i+1])
		}
		keys := make([]string, 0, len(members))
		for key := range members {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, key := range keys {
			encoded, _ := json.Marshal(key)
			parts = append(parts, string(encoded)+":"+members[key])
		}
		return "{" + strings.Join(parts, ",") + "}"
	}
	if node.Kind == yamlV3.SequenceNode {
		parts := make([]string, 0, len(node.Content))
		for _, item := range node.Content {
			parts = append(parts, rosChangeSetCanonicalYAMLNode(item))
		}
		return "[" + strings.Join(parts, ",") + "]"
	}
	switch node.Tag {
	case "!!null":
		return "null"
	case "!!bool":
		if strings.EqualFold(node.Value, "true") {
			return "true"
		}
		return "false"
	case "!!int", "!!float":
		value := strings.ReplaceAll(node.Value, "_", "")
		if rational, ok := new(big.Rat).SetString(value); ok {
			return rational.RatString()
		}
		if number, ok := new(big.Float).SetString(value); ok {
			if rational, _ := number.Rat(nil); rational != nil {
				return rational.RatString()
			}
		}
	}
	encoded, _ := json.Marshal(node.Value)
	return string(encoded)
}

func rosChangeSetForceNewChanged(d *schema.ResourceDiff, attr string) bool {
	if attr != "template_body" && attr != "stack_policy_body" {
		return d.HasChange(attr)
	}
	oldRaw, newRaw := d.GetChange(attr)
	oldValue, newValue := fmt.Sprint(oldRaw), fmt.Sprint(newRaw)
	if oldValue == newValue {
		return false
	}
	if oldValue == "" || newValue == "" {
		return true
	}
	if attr == "template_body" {
		return !rosChangeSetTemplateBodiesEquivalent(oldValue, newValue)
	}
	equal, err := helper.CompareJsonTemplateAreEquivalent(oldValue, newValue)
	return err != nil || !equal
}

func rosChangeSetRawForceNewUnknown(rawConfig cty.Value, attr string) bool {
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute(attr) {
		return false
	}
	value := rawConfig.GetAttr(attr)
	return !value.IsNull() && !value.IsWhollyKnown()
}

func rosChangeSetResourcesToImportUnresolved(rawConfig cty.Value) bool {
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute("resources_to_import") {
		return false
	}
	value := rawConfig.GetAttr("resources_to_import")
	return !value.IsNull() && !value.IsWhollyKnown()
}

func rosChangeSetTagsUnresolved(rawConfig cty.Value) bool {
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute("tags") {
		return false
	}
	value := rawConfig.GetAttr("tags")
	return !value.IsNull() && !value.IsWhollyKnown()
}

func rosChangeSetTemplateVersionUnresolved(rawConfig cty.Value) bool {
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute("template_version") {
		return false
	}
	value := rawConfig.GetAttr("template_version")
	return !value.IsNull() && !value.IsWhollyKnown()
}

func rosChangeSetAddNullDefaultParameters(d *schema.ResourceDiff, rawConfig cty.Value) error {
	if rawConfig.IsNull() || !rawConfig.IsKnown() || rosChangeSetRawParametersUnresolved(rawConfig) {
		return nil
	}
	templateBody, ok := rosChangeSetRawString(rawConfig, "template_body")
	if !ok || strings.TrimSpace(templateBody) == "" {
		return nil
	}
	defaults, parsed := rosChangeSetTemplateDefaultParameters(templateBody)
	if !parsed {
		return nil
	}
	merged := make([]interface{}, 0)
	configured := make(map[string]struct{})
	if rawConfig.Type().HasAttribute("parameters") {
		parameters := rawConfig.GetAttr("parameters")
		if !parameters.IsNull() && parameters.IsKnown() && parameters.CanIterateElements() {
			for it := parameters.ElementIterator(); it.Next(); {
				_, element := it.Element()
				if element.IsNull() || !element.IsKnown() || !element.Type().IsObjectType() {
					continue
				}
				key := ""
				if element.Type().HasAttribute("parameter_key") {
					if v := element.GetAttr("parameter_key"); v.IsKnown() && !v.IsNull() && v.Type() == cty.String {
						key = v.AsString()
					}
				}
				value := ""
				if element.Type().HasAttribute("parameter_value") {
					if v := element.GetAttr("parameter_value"); v.IsKnown() && !v.IsNull() && v.Type() == cty.String {
						value = v.AsString()
					}
				}
				configured[key] = struct{}{}
				merged = append(merged, map[string]interface{}{"parameter_key": key, "parameter_value": value})
			}
		}
	}
	added := false
	for key, defaultValue := range defaults {
		if defaultValue.jsonKind != "null" {
			continue
		}
		if _, ok := configured[key]; ok {
			continue
		}
		merged = append(merged, map[string]interface{}{"parameter_key": key, "parameter_value": ""})
		added = true
	}
	if !added {
		return nil
	}
	return d.SetNew("parameters", merged)
}

// resourceAlicloudRosChangeSetCustomizeDiff retains only effective parameters
// proven to be template defaults or inherited with use_previous_parameters.
func resourceAlicloudRosChangeSetCustomizeDiff(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	rawConfig := d.GetRawConfig()
	creating := d.Id() == ""
	if !rawConfig.IsNull() && rawConfig.IsKnown() && rawConfig.Type().IsObjectType() && rawConfig.Type().HasAttribute("recreate_config_only_state") && !rawConfig.GetAttr("recreate_config_only_state").IsNull() {
		return fmt.Errorf("alicloud_ros_change_set: recreate_config_only_state is provider-internal and cannot be configured")
	}
	if !creating && rosChangeSetConfigOnlyNeedsRecreation(d, rawConfig) {
		if err := d.SetNew("recreate_config_only_state", true); err != nil {
			return err
		}
	} else if creating {
		if err := d.SetNew("recreate_config_only_state", false); err != nil {
			return err
		}
	}
	// The exactly-one template source contract only applies when creating a
	// new change set. Existing/imported resources without a configured source
	// must keep planning, refreshing and destroying (base-compatible domain).
	if err := rosChangeSetValidateTemplateSource(rawConfig, creating); err != nil {
		return err
	}
	if err := rosChangeSetValidateTags(rawConfig); err != nil {
		return err
	}
	if err := rosChangeSetValidateResourcesToImport(rawConfig); err != nil {
		return err
	}
	if creating {
		if err := rosChangeSetAddNullDefaultParameters(d, rawConfig); err != nil {
			return err
		}
		return nil
	}
	replacement := rosChangeSetReplacementPlanned(d, rawConfig)
	if !replacement {
		if rosChangeSetRawParametersUnresolved(rawConfig) {
			return nil
		}
		merged, changed, suppress, err := rosChangeSetMergeEffectiveParameters(d, rawConfig)
		if err != nil {
			return err
		}
		if !changed {
			if suppress {
				return d.SetNew("parameters", merged)
			}
			return nil
		}
		if err := d.SetNew("parameters", merged); err != nil {
			return err
		}
		replacement = true
	}
	if replacement {
		if err := rosChangeSetValidateReplacementTemplateSource(rawConfig); err != nil {
			return err
		}
		if rosChangeSetResourcesToImportUnresolved(rawConfig) {
			return fmt.Errorf("alicloud_ros_change_set: resources_to_import values must be known at plan time to replace an existing change set safely")
		}
		if rosChangeSetTagsUnresolved(rawConfig) {
			return fmt.Errorf("alicloud_ros_change_set: tags must be known at plan time to replace an existing change set safely")
		}
		if rosChangeSetTemplateVersionUnresolved(rawConfig) {
			templateId, known := rosChangeSetRawString(rawConfig, "template_id")
			if !known || templateId == "" {
				return fmt.Errorf("alicloud_ros_change_set: template_version requires a known non-empty template_id before replacing an existing change set")
			}
		}
	}
	return rosChangeSetAddNullDefaultParameters(d, rawConfig)
}

func rosChangeSetMergeEffectiveParameters(d *schema.ResourceDiff, rawConfig cty.Value) ([]interface{}, bool, bool, error) {
	oldRaw, newRaw := d.GetChange("parameters")
	oldSet, oldOK := oldRaw.(*schema.Set)
	newSet, newOK := newRaw.(*schema.Set)
	if oldOK && oldSet != nil && (!newOK || newSet == nil) {
		newSet = schema.NewSet(oldSet.F, nil)
		newOK = true
	}
	if newOK && newSet != nil && (!oldOK || oldSet == nil) {
		oldSet = schema.NewSet(newSet.F, nil)
		oldOK = true
	}
	if !oldOK || !newOK || oldSet == nil || newSet == nil {
		return nil, false, false, nil
	}
	parametersRemoved := !rawConfig.IsNull() && rawConfig.IsKnown() && rawConfig.Type().IsObjectType() && rawConfig.Type().HasAttribute("parameters") && rawConfig.GetAttr("parameters").IsNull()
	if parametersRemoved {
		newSet = schema.NewSet(oldSet.F, nil)
	}
	templateBody := d.Get("template_body")
	if templateBody == nil || fmt.Sprint(templateBody) == "" {
		oldTemplateBody, _ := d.GetChange("template_body")
		templateBody = oldTemplateBody
	}
	defaults, _ := rosChangeSetTemplateDefaultParameters(templateBody)
	usePreviousParameters, usePreviousKnown := rosChangeSetRawBool(rawConfig, "use_previous_parameters")
	if !usePreviousKnown {
		usePreviousParameters = false
	}
	changeSetType, typeKnown := rosChangeSetRawString(rawConfig, "change_set_type")
	if !typeKnown {
		if v, ok := d.Get("change_set_type").(string); ok && v != "" {
			changeSetType = v
		} else {
			changeSetType = "UPDATE"
		}
	}
	if strings.EqualFold(changeSetType, "CREATE") {
		usePreviousParameters = false
	}
	retainAllUnconfigured := usePreviousParameters
	configured := make(map[string]struct{}, newSet.Len())
	merged := make([]interface{}, 0, newSet.Len()+oldSet.Len())
	for _, item := range newSet.List() {
		parameter, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		configured[fmt.Sprint(parameter["parameter_key"])] = struct{}{}
		merged = append(merged, parameter)
	}
	added := false
	for _, item := range oldSet.List() {
		parameter, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		key := fmt.Sprint(parameter["parameter_key"])
		if _, ok := configured[key]; ok {
			continue
		}
		defaultValue, hasDefault := defaults[key]
		if retainAllUnconfigured || (hasDefault && rosChangeSetParameterValueMatchesDefault(fmt.Sprint(parameter["parameter_value"]), defaultValue)) {
			merged = append(merged, parameter)
			added = true
		}
	}
	finalSet := schema.NewSet(oldSet.F, merged)
	return merged, !finalSet.Equal(oldSet), added || parametersRemoved, nil
}

// rosChangeSetConfigOnlyForceNewAttributes lists create-only inputs that
// GetChangeSet does not return.
var rosChangeSetConfigOnlyForceNewAttributes = []string{
	"notification_urls",
	"parallelism",
	"ram_role_name",
	"replacement_option",
	"resources_to_import",
	"stack_policy_body",
	"stack_policy_during_update_body",
	"stack_policy_during_update_url",
	"stack_policy_url",
	"taint_resources",
	"template_id",
	"template_scratch_id",
	"template_url",
	"template_version",
	"use_previous_parameters",
}

// rosChangeSetRawBool reads a known boolean attribute from the raw
// configuration, reporting whether it was present and known.
func rosChangeSetRawBool(rawConfig cty.Value, attr string) (bool, bool) {
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute(attr) {
		return false, false
	}
	value := rawConfig.GetAttr(attr)
	if value.IsNull() || !value.IsKnown() || value.Type() != cty.Bool {
		return false, false
	}
	return value.True(), true
}

// rosChangeSetRawString reads a known string attribute from the raw
// configuration, reporting whether it was present and known.
func rosChangeSetRawString(rawConfig cty.Value, attr string) (string, bool) {
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute(attr) {
		return "", false
	}
	value := rawConfig.GetAttr(attr)
	if value.IsNull() || !value.IsKnown() || value.Type() != cty.String {
		return "", false
	}
	return value.AsString(), true
}

// rosChangeSetValidateReplacementTemplateSource rejects ambiguous or invalid
// source sets before SDKv2 destroys the existing object during replacement.
func rosChangeSetValidateReplacementTemplateSource(rawConfig cty.Value) error {
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() {
		return nil
	}
	sources := make([]string, 0, 4)
	for _, attr := range []string{"template_body", "template_url", "template_id", "template_scratch_id"} {
		if !rawConfig.Type().HasAttribute(attr) {
			continue
		}
		value := rawConfig.GetAttr(attr)
		if value.IsNull() {
			continue
		}
		if !value.IsKnown() {
			return fmt.Errorf("alicloud_ros_change_set: template source values must be known at plan time to replace an existing change set safely")
		}
		if value.Type() != cty.String {
			continue
		}
		if value.AsString() != "" {
			sources = append(sources, attr)
		}
	}
	switch len(sources) {
	case 0:
		return fmt.Errorf("alicloud_ros_change_set: one of `template_body,template_id,template_scratch_id,template_url` must be specified to replace an existing change set")
	case 1:
		return nil
	default:
		return fmt.Errorf("alicloud_ros_change_set: only one of `template_body,template_id,template_scratch_id,template_url` can be specified")
	}
}

// rosChangeSetRawParametersUnresolved reports whether the configured
// parameters contain unknown values. DiffFieldReader materializes unknown
// element fields as zero strings, so writing the merged set back would turn
// them into known empty values; leave the diff untouched in that case.
func rosChangeSetRawParametersUnresolved(rawConfig cty.Value) bool {
	if rawConfig.IsNull() || !rawConfig.IsKnown() {
		return false
	}
	if !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute("parameters") {
		return false
	}
	parameters := rawConfig.GetAttr("parameters")
	if parameters.IsNull() {
		return false
	}
	if !parameters.IsKnown() {
		return true
	}
	if !parameters.CanIterateElements() {
		return false
	}
	for it := parameters.ElementIterator(); it.Next(); {
		_, element := it.Element()
		if element.IsNull() {
			continue
		}
		if !element.IsKnown() {
			return true
		}
		if !element.Type().IsObjectType() {
			continue
		}
		for _, attr := range []string{"parameter_key", "parameter_value"} {
			if element.Type().HasAttribute(attr) && !element.GetAttr(attr).IsKnown() {
				return true
			}
		}
	}
	return false
}

// rosChangeSetValidateTemplateSource enforces the CreateChangeSet template
// source contract using effective (non-empty) values only, matching the base
// zero-value semantics where an explicitly configured empty string is treated
// as unset. The exactly-one source requirement is applied only when creating a
// new change set (creating is true), so minimal or imported configurations
// without a template source keep planning, refreshing and destroying. Unknown
// values defer the source-count check to Create time, and a non-empty
// template_version still requires a non-empty template_id.
func rosChangeSetValidateTemplateSource(rawConfig cty.Value, creating bool) error {
	if rawConfig.IsNull() || !rawConfig.IsKnown() {
		return nil
	}
	if !rawConfig.Type().IsObjectType() {
		return nil
	}
	nonEmptyString := func(attr string) (present bool, known bool, value string) {
		if !rawConfig.Type().HasAttribute(attr) {
			return false, true, ""
		}
		v := rawConfig.GetAttr(attr)
		if v.IsNull() {
			return false, true, ""
		}
		if !v.IsKnown() {
			return false, false, ""
		}
		if v.Type() != cty.String {
			return true, true, ""
		}
		s := v.AsString()
		return s != "", true, s
	}
	sources := make([]string, 0, 4)
	allKnown := true
	for _, attr := range []string{"template_body", "template_url", "template_id", "template_scratch_id"} {
		present, known, _ := nonEmptyString(attr)
		if !known {
			allKnown = false
			continue
		}
		if present {
			sources = append(sources, attr)
		}
	}
	if allKnown {
		if len(sources) > 1 {
			return fmt.Errorf("alicloud_ros_change_set: only one of `template_body,template_id,template_scratch_id,template_url` can be specified")
		}
		if creating && len(sources) == 0 {
			return fmt.Errorf("alicloud_ros_change_set: one of `template_body,template_id,template_scratch_id,template_url` must be specified")
		}
	}
	hasVersion, versionKnown, _ := nonEmptyString("template_version")
	hasTemplateId, idKnown, _ := nonEmptyString("template_id")
	if hasVersion && versionKnown && idKnown && !hasTemplateId {
		return fmt.Errorf("alicloud_ros_change_set: `template_version` requires `template_id`")
	}
	return nil
}

// rosChangeSetValidateCreateTemplateSource repeats the effective template
// source contract at Create time so a replacement creation that could not be
// validated as a new resource still fails before any API call. It reads the raw
// configuration so only user-configured, non-empty values count (explicit empty
// strings stay equivalent to unset, matching the request builder's GetOk).
func rosChangeSetValidateCreateTemplateSource(d *schema.ResourceData) error {
	return rosChangeSetValidateTemplateSource(d.GetRawConfig(), true)
}

// rosChangeSetValidateTags enforces the documented CreateChangeSet tag count.
func rosChangeSetValidateTags(rawConfig cty.Value) error {
	if rawConfig.IsNull() || !rawConfig.IsKnown() {
		return nil
	}
	if !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute("tags") {
		return nil
	}
	tagsValue := rawConfig.GetAttr("tags")
	if tagsValue.IsNull() || !tagsValue.IsKnown() {
		return nil
	}
	if tagsValue.LengthInt() > 20 {
		return fmt.Errorf("alicloud_ros_change_set: tags supports at most 20 entries, got %d", tagsValue.LengthInt())
	}
	return nil
}

func rosChangeSetTagsToMap(raw interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	collect := func(tag map[string]interface{}) {
		key, value := rosChangeSetTagEntry(tag)
		if key == "" {
			return
		}
		result[key] = rosChangeSetTagValueString(value)
	}
	switch v := raw.(type) {
	case map[string]interface{}:
		for key, value := range v {
			result[key] = rosChangeSetTagValueString(value)
		}
	case []interface{}:
		for _, item := range v {
			if tag, ok := item.(map[string]interface{}); ok {
				collect(tag)
			}
		}
	case []map[string]interface{}:
		for _, tag := range v {
			collect(tag)
		}
	default:
		if raw != nil {
			log.Printf("[WARN] alicloud_ros_change_set: unexpected Tags type %T", raw)
		}
	}
	return result
}

func rosChangeSetTagValueString(value interface{}) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}

func rosChangeSetTagEntry(tag map[string]interface{}) (string, interface{}) {
	for _, pair := range [][2]string{
		{"TagKey", "TagValue"},
		{"Key", "Value"},
		{"tag_key", "tag_value"},
		{"tagKey", "tagValue"},
		{"key", "value"},
	} {
		if key, ok := tag[pair[0]].(string); ok {
			return key, tag[pair[1]]
		}
	}
	return "", nil
}

// rosChangeSetConfiguredParallelism distinguishes an omitted parallelism from
// an explicit zero. The schema keeps parallelism Optional without a Default so
// d.Get would materialize the zero value for an omitted argument, while the
// CreateChangeSet contract treats an omitted UPDATE value (keep the previous
// setting) differently from an explicit zero (reset). The raw configuration is
// therefore the only source that can tell the two apart.
func rosChangeSetConfiguredParallelism(d *schema.ResourceData) (int, bool, error) {
	rawConfig := d.GetRawConfig()
	if rawConfig.IsNull() {
		return 0, false, nil
	}
	rawValue, diagnostics := d.GetRawConfigAt(cty.GetAttrPath("parallelism"))
	if diagnostics.HasError() {
		return 0, false, fmt.Errorf("error retrieving parallelism from configuration: %s", diagnostics[0].Summary)
	}
	if !rawValue.IsKnown() {
		return 0, false, fmt.Errorf("parallelism is still unknown at apply time")
	}
	if rawValue.IsNull() {
		return 0, false, nil
	}
	if rawValue.Type() != cty.Number {
		return 0, false, fmt.Errorf("unexpected parallelism configuration type %s", rawValue.Type().FriendlyName())
	}
	value, _ := rawValue.AsBigFloat().Int64()
	return int(value), true, nil
}

// rosChangeSetValidateResourcesToImport keeps resource_identifier,
// logical_resource_id and resource_type required for every
// resources_to_import entry at plan time. The schema keeps these members
// Optional so missing and explicitly empty values fail through the same
// attribute-specific plan-time error, and Create keeps a defensive guard for
// the same contract.
func rosChangeSetValidateResourcesToImport(rawConfig cty.Value) error {
	if rawConfig.IsNull() || !rawConfig.IsKnown() {
		return nil
	}
	if !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute("resources_to_import") {
		return nil
	}
	entries := rawConfig.GetAttr("resources_to_import")
	if entries.IsNull() || !entries.IsKnown() || !entries.CanIterateElements() {
		return nil
	}
	for it := entries.ElementIterator(); it.Next(); {
		_, element := it.Element()
		if element.IsNull() || !element.IsKnown() {
			continue
		}
		if !element.Type().IsObjectType() {
			continue
		}
		if element.Type().HasAttribute("resource_identifier") {
			identifier := element.GetAttr("resource_identifier")
			if identifier.IsNull() {
				return fmt.Errorf("alicloud_ros_change_set: resource_identifier is required for each resources_to_import entry")
			}
			if identifier.IsKnown() && identifier.LengthInt() == 0 {
				return fmt.Errorf("alicloud_ros_change_set: resource_identifier is required for each resources_to_import entry")
			}
		}
		for _, attr := range []string{"logical_resource_id", "resource_type"} {
			if !element.Type().HasAttribute(attr) {
				continue
			}
			value := element.GetAttr(attr)
			if value.IsNull() {
				return fmt.Errorf("alicloud_ros_change_set: %s is required for each resources_to_import entry", attr)
			}
			if value.IsKnown() && value.Type() == cty.String && value.AsString() == "" {
				return fmt.Errorf("alicloud_ros_change_set: %s is required for each resources_to_import entry", attr)
			}
		}
	}
	return nil
}

// rosChangeSetTemplateDefault is a template parameter default with its JSON
// type preserved so normalization only applies to the matching JSON type.
type rosChangeSetTemplateDefault struct {
	value    string
	jsonKind string
}

type rosChangeSetTemplateParameter struct {
	Default    interface{}
	HasDefault bool
}

func (p *rosChangeSetTemplateParameter) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	raw, ok := fields["Default"]
	if !ok {
		return nil
	}
	p.HasDefault = true
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.UseNumber()
	return decoder.Decode(&p.Default)
}

func (p *rosChangeSetTemplateParameter) UnmarshalYAML(node *yamlV3.Node) error {
	var fields map[string]interface{}
	if err := node.Decode(&fields); err != nil {
		return err
	}
	p.Default, p.HasDefault = fields["Default"]
	return nil
}

type rosChangeSetTemplateDocument struct {
	Parameters map[string]rosChangeSetTemplateParameter `json:"Parameters" yaml:"Parameters"`
}

// rosChangeSetTemplateDefaultParameters reads defaults from the actual JSON or
// YAML template body, including the body returned for a remote template source.
func rosChangeSetTemplateDefaultParameters(templateBody interface{}) (map[string]rosChangeSetTemplateDefault, bool) {
	defaults := make(map[string]rosChangeSetTemplateDefault)
	body, ok := templateBody.(string)
	if !ok || strings.TrimSpace(body) == "" {
		return defaults, false
	}
	var template rosChangeSetTemplateDocument
	decoder := json.NewDecoder(strings.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&template); err != nil {
		template = rosChangeSetTemplateDocument{}
		if yamlErr := yamlV3.Unmarshal([]byte(body), &template); yamlErr != nil {
			return defaults, false
		}
	}
	for key, parameter := range template.Parameters {
		if !parameter.HasDefault {
			continue
		}
		if parameter.Default == nil {
			defaults[key] = rosChangeSetTemplateDefault{jsonKind: "null"}
			continue
		}
		switch v := parameter.Default.(type) {
		case string:
			defaults[key] = rosChangeSetTemplateDefault{value: v, jsonKind: "string"}
		case json.Number:
			defaults[key] = rosChangeSetTemplateDefault{value: v.String(), jsonKind: "number"}
		case int, int64, uint64, float64:
			defaults[key] = rosChangeSetTemplateDefault{value: fmt.Sprint(v), jsonKind: "number"}
		case bool:
			if v {
				defaults[key] = rosChangeSetTemplateDefault{value: "true", jsonKind: "boolean"}
			} else {
				defaults[key] = rosChangeSetTemplateDefault{value: "false", jsonKind: "boolean"}
			}
		default:
			if raw, err := json.Marshal(v); err == nil {
				defaults[key] = rosChangeSetTemplateDefault{value: string(raw), jsonKind: "json"}
			} else {
				defaults[key] = rosChangeSetTemplateDefault{value: fmt.Sprint(v), jsonKind: "other"}
			}
		}
	}
	return defaults, true
}

// rosChangeSetParameterValueMatchesDefault compares a service effective
// parameter value with a template default while preserving the template default
// JSON type: string defaults compare exactly, numeric defaults compare
// numerically (10 vs 10.0), boolean defaults compare case-insensitively,
// and object/array defaults compare after JSON canonicalization.
func rosChangeSetParameterValueMatchesDefault(value string, defaultValue rosChangeSetTemplateDefault) bool {
	if defaultValue.jsonKind == "null" {
		return value == ""
	}
	if value == defaultValue.value {
		return true
	}
	if defaultValue.jsonKind == "string" {
		return false
	}
	valueTrimmed := strings.TrimSpace(value)
	defaultTrimmed := strings.TrimSpace(defaultValue.value)
	if valueTrimmed == defaultTrimmed {
		return true
	}
	switch defaultValue.jsonKind {
	case "boolean":
		return strings.EqualFold(valueTrimmed, defaultTrimmed)
	case "number":
		valueRational, valueOK := new(big.Rat).SetString(valueTrimmed)
		defaultRational, defaultOK := new(big.Rat).SetString(defaultTrimmed)
		return valueOK && defaultOK && valueRational.Cmp(defaultRational) == 0
	case "json":
		valueJSON, valueOK := rosChangeSetNormalizeJSONParameterValue(valueTrimmed)
		defaultJSON, defaultOK := rosChangeSetNormalizeJSONParameterValue(defaultTrimmed)
		return valueOK && defaultOK && valueJSON == defaultJSON
	default:
		return false
	}
}

func rosChangeSetNormalizeJSONParameterValue(value string) (string, bool) {
	decoder := json.NewDecoder(strings.NewReader(value))
	decoder.UseNumber()
	var parsed interface{}
	if err := decoder.Decode(&parsed); err != nil {
		return "", false
	}
	return rosChangeSetCanonicalParameterValue(parsed), true
}

func rosChangeSetCanonicalParameterValue(value interface{}) string {
	switch v := value.(type) {
	case nil:
		return "null"
	case string:
		encoded, _ := json.Marshal(v)
		return string(encoded)
	case bool:
		if v {
			return "true"
		}
		return "false"
	case json.Number:
		if rational, ok := new(big.Rat).SetString(v.String()); ok {
			return rational.RatString()
		}
		return v.String()
	case map[string]interface{}:
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, key := range keys {
			parts = append(parts, fmt.Sprintf("%q:%s", key, rosChangeSetCanonicalParameterValue(v[key])))
		}
		return "{" + strings.Join(parts, ",") + "}"
	case []interface{}:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			parts = append(parts, rosChangeSetCanonicalParameterValue(item))
		}
		return "[" + strings.Join(parts, ",") + "]"
	default:
		return fmt.Sprint(v)
	}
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
		response, err = rosChangeSetRpcPost(client, "ROS", "2019-09-10", action, nil, request, false)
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
