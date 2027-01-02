// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package rds

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudRdsCustomDeploymentSet() *schema.Resource {
	return &schema.Resource{
		CreateContext: func(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
			return diag.FromErr(resourceAliCloudRdsCustomDeploymentSetCreateContext(ctx, d, meta))
		},
		ReadContext: func(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
			return diag.FromErr(resourceAliCloudRdsCustomDeploymentSetReadContext(ctx, d, meta))
		},
		UpdateContext: func(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
			return diag.FromErr(resourceAliCloudRdsCustomDeploymentSetUpdateContext(ctx, d, meta))
		},
		DeleteContext: func(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
			return diag.FromErr(resourceAliCloudRdsCustomDeploymentSetDeleteContext(ctx, d, meta))
		},
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"custom_deployment_set_name": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"group_count": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validators.IntInSlice([]int{0, 3}),
			},
			"on_unable_to_redeploy_failed_instance": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"CancelMembershipAndStart"}, false),
			},
			"rc_instance_ids": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				Set: schema.HashString,
			},
			"deployment_set_group_no": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringMatch(regexp.MustCompile(`^[1-7]$`), "must be an integer in the range 1 to 7"),
			},
			"force": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"strategy": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"Availability"}, false),
			},
		},
	}
}

func resourceAliCloudRdsCustomDeploymentSetCreateContext(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	opCtx, cancel := context.WithTimeout(ctx, d.Timeout(schema.TimeoutCreate))
	defer cancel()
	deadline, _ := opCtx.Deadline()

	action := "CreateRCDeploymentSet"
	query := make(map[string]interface{})
	request := map[string]interface{}{
		"RegionId":    client.RegionId,
		"ClientToken": helper.BuildClientToken(action),
	}
	if v, ok := d.GetOk("custom_deployment_set_name"); ok {
		request["DeploymentSetName"] = v
	}
	if v, ok := d.GetOk("on_unable_to_redeploy_failed_instance"); ok {
		request["OnUnableToRedeployFailedInstance"] = v
	}
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}
	if v, ok := d.GetOk("strategy"); ok {
		request["Strategy"] = v
	}
	if v, ok := d.GetOkExists("group_count"); ok {
		request["GroupCount"] = v
	}
	var lastErr deploymentSetLastError
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), deploymentSetWritePolicy(), func() (map[string]interface{}, error) {
		resp, callErr := client.RpcPostWithContext(opCtx, "Rds", "2014-08-15", action, query, request)
		lastErr.record(callErr)
		return resp, callErr
	})
	if err != nil && errors.Is(err, context.DeadlineExceeded) {
		if recorded := lastErr.load(); recorded != nil {
			err = recorded
		}
	}
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_rds_custom_deployment_set", action, errs.AlibabaCloudSdkGoERROR)
	}
	if err := validateDeploymentSetBusinessEnvelope(response, action); err != nil {
		return err
	}
	deploymentSetId, ok := response["DeploymentSetId"].(string)
	if !ok || strings.TrimSpace(deploymentSetId) == "" {
		return fmt.Errorf("%s returned an invalid DeploymentSetId", action)
	}
	d.SetId(deploymentSetId)

	if v, ok := d.GetOk("rc_instance_ids"); ok {
		members := v.(*schema.Set).List()
		if err := addRCInstancesToDeploymentSet(d, opCtx, client, members, time.Until(deadline)); err != nil {
			return deploymentSetWriteErrorWithRecovery(d, meta, opCtx, err)
		}
		expected, err := normalizeDeploymentSetMembers(members)
		if err != nil {
			return err
		}
		if err := waitForDeploymentSetMembers(d, opCtx, client, deadline, expected); err != nil {
			return deploymentSetWriteErrorWithRecovery(d, meta, opCtx, err)
		}
		return nil
	}
	return readAliCloudRdsCustomDeploymentSetWithContext(d, meta, opCtx, time.Until(deadline))
}

func resourceAliCloudRdsCustomDeploymentSetReadContext(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	opCtx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	return readAliCloudRdsCustomDeploymentSetWithContext(d, meta, opCtx, time.Minute)
}

func readAliCloudRdsCustomDeploymentSetWithContext(d *schema.ResourceData, meta interface{}, ctx context.Context, timeout time.Duration) error {
	rdsServiceV2 := RdsServiceV2{meta.(*client.AliyunClient)}
	objectRaw, err := rdsServiceV2.DescribeRdsCustomDeploymentSetWithContext(ctx, d.Id(), timeout)
	if err != nil {
		if !d.IsNewResource() && isDeploymentSetDescribeNotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_rds_custom_deployment_set DescribeRdsCustomDeploymentSet Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	return applyDeploymentSetRead(d, objectRaw)
}

func applyDeploymentSetRead(d *schema.ResourceData, objectRaw map[string]interface{}) error {
	if objectRaw["DeploymentSetName"] != nil {
		d.Set("custom_deployment_set_name", objectRaw["DeploymentSetName"])
	}
	if objectRaw["DeploymentSetDescription"] != nil {
		d.Set("description", objectRaw["DeploymentSetDescription"])
	}
	if objectRaw["Domain"] != nil {
		d.Set("status", objectRaw["Domain"])
	}
	strategy := objectRaw["DeploymentStrategy"]
	if strategy == nil {
		strategy = objectRaw["Strategy"]
	}
	if strategy != nil {
		d.Set("strategy", strategy)
	}
	members, err := deploymentSetMemberIDs(objectRaw)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DescribeRdsCustomDeploymentSet", errs.AlibabaCloudSdkGoERROR)
	}
	if err := d.Set("rc_instance_ids", members); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "rc_instance_ids", errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

func deploymentSetMemberIDs(objectRaw map[string]interface{}) ([]string, error) {
	rawContainer, exists := objectRaw["InstanceIds"]
	if !exists {
		return []string{}, nil
	}
	container, ok := rawContainer.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("InstanceIds is not an object")
	}
	rcInstanceIdsRaw, exists := container["InstanceId"]
	if !exists {
		return []string{}, nil
	}
	if rcInstanceIdsRaw == nil {
		return nil, fmt.Errorf("InstanceIds.InstanceId is null")
	}
	return normalizeDeploymentSetMembers(rcInstanceIdsRaw)
}

func normalizeDeploymentSetMembers(raw interface{}) ([]string, error) {
	if raw == nil {
		return []string{}, nil
	}
	var values []interface{}
	switch typed := raw.(type) {
	case []interface{}:
		values = typed
	case []string:
		values = make([]interface{}, len(typed))
		for i := range typed {
			values[i] = typed[i]
		}
	default:
		return nil, fmt.Errorf("%v is not a valid InstanceIds list", raw)
	}
	members := make([]string, 0, len(values))
	for i, value := range values {
		member, ok := value.(string)
		if !ok || strings.TrimSpace(member) == "" {
			return nil, fmt.Errorf("InstanceIds.InstanceId[%d] is not a non-empty string", i)
		}
		members = append(members, member)
	}
	return members, nil
}

func sameDeploymentSetMembers(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	counts := make(map[string]int, len(got))
	for _, member := range got {
		counts[member]++
	}
	for _, member := range want {
		counts[member]--
	}
	for _, count := range counts {
		if count != 0 {
			return false
		}
	}
	return true
}

func waitForDeploymentSetMembers(d *schema.ResourceData, opCtx context.Context, client *client.AliyunClient, deadline time.Time, expected []string) error {
	if err := opCtx.Err(); err != nil {
		return err
	}
	rdsServiceV2 := RdsServiceV2{client}
	var lastErr deploymentSetLastError
	var refreshMu sync.Mutex
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"converged"}, time.Until(deadline), 3*time.Second, func() (interface{}, string, error) {
		refreshMu.Lock()
		defer refreshMu.Unlock()
		if err := opCtx.Err(); err != nil {
			return nil, "", err
		}
		object, err := rdsServiceV2.DescribeRdsCustomDeploymentSetWithContext(opCtx, d.Id(), time.Until(deadline))
		lastErr.record(err)
		if err != nil {
			return nil, "", err
		}
		if err := applyDeploymentSetRead(d, object); err != nil {
			return nil, "", err
		}
		members, err := deploymentSetMemberIDs(object)
		if err != nil {
			return nil, "", err
		}
		if sameDeploymentSetMembers(members, expected) {
			return object, "converged", nil
		}
		return object, "pending", nil
	})
	if _, err := customDeploymentSetWaitForStateContext(stateConf, opCtx); err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			recorded := loadDeploymentSetErrorAfterCompletion(&refreshMu, &lastErr)
			if recorded != nil && !errors.Is(recorded, context.Canceled) && !errors.Is(recorded, context.DeadlineExceeded) {
				err = recorded
			}
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "wait for RC instance membership convergence", errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

func deploymentSetWriteErrorWithRecovery(d *schema.ResourceData, meta interface{}, opCtx context.Context, primary error) error {
	if opCtx.Err() != nil {
		return primary
	}
	deadline, _ := opCtx.Deadline()
	if recoveryErr := readAliCloudRdsCustomDeploymentSetWithContext(d, meta, opCtx, time.Until(deadline)); recoveryErr != nil {
		return fmt.Errorf("%w; membership recovery read failed: %v", primary, recoveryErr)
	}
	return primary
}

func resourceAliCloudRdsCustomDeploymentSetUpdateContext(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	opCtx, cancel := context.WithTimeout(ctx, d.Timeout(schema.TimeoutUpdate))
	defer cancel()
	deadline, _ := opCtx.Deadline()

	var removeIds, addIds []interface{}
	var expected []string
	membershipChanged := d.HasChange("rc_instance_ids")
	if membershipChanged {
		o, n := d.GetChange("rc_instance_ids")
		oldSet := o.(*schema.Set)
		newSet := n.(*schema.Set)
		removeIds = oldSet.Difference(newSet).List()
		addIds = newSet.Difference(oldSet).List()
		var err error
		expected, err = normalizeDeploymentSetMembers(newSet.List())
		if err != nil {
			return err
		}
	}

	oldForce, newForce := d.GetChange("force")
	of, _ := oldForce.(bool)
	nf, _ := newForce.(bool)
	oldGroupNo, newGroupNo := d.GetChange("deployment_set_group_no")
	ogn, _ := oldGroupNo.(string)
	ngn, _ := newGroupNo.(string)
	if len(addIds) == 0 && len(removeIds) == 0 && (of != nf || ogn != ngn) {
		return fmt.Errorf("`deployment_set_group_no` and `force` of alicloud_rds_custom_deployment_set only take effect when the `rc_instance_ids` membership changes; change them together with `rc_instance_ids`")
	}
	if len(removeIds) > 0 {
		if err := removeRCInstancesFromDeploymentSet(d, opCtx, client, removeIds, time.Until(deadline)); err != nil {
			return deploymentSetWriteErrorWithRecovery(d, meta, opCtx, err)
		}
	}
	if len(addIds) > 0 {
		if err := addRCInstancesToDeploymentSet(d, opCtx, client, addIds, time.Until(deadline)); err != nil {
			return deploymentSetWriteErrorWithRecovery(d, meta, opCtx, err)
		}
	}
	if membershipChanged {
		if err := waitForDeploymentSetMembers(d, opCtx, client, deadline, expected); err != nil {
			return deploymentSetWriteErrorWithRecovery(d, meta, opCtx, err)
		}
		return nil
	}
	return readAliCloudRdsCustomDeploymentSetWithContext(d, meta, opCtx, time.Until(deadline))
}

func hasDeploymentSetErrorCode(err error, codes ...string) bool {
	for err != nil {
		switch e := err.(type) {
		case *tea.SDKError:
			code := tea.StringValue(e.Code)
			for _, expected := range codes {
				if code == expected {
					return true
				}
			}
			return false
		case *errs.ComplexError:
			err = e.Cause
		case interface{ Unwrap() error }:
			err = e.Unwrap()
		default:
			return false
		}
	}
	return false
}

func isDeploymentSetAbsentError(err error) bool {
	return hasDeploymentSetErrorCode(err, "InvalidDeploymentSetId.NotFound", "DeploymentSet.NotFound")
}

var errDeploymentSetNotFound = errors.New("rds custom deployment set not found")

func newDeploymentSetNotFoundError(id string) error {
	return &errs.ComplexError{
		Err:   fmt.Errorf("%s %s", errs.ResourceNotfound, errs.NotFoundErr("CustomDeploymentSet", id)),
		Cause: errDeploymentSetNotFound,
	}
}

func isDeploymentSetDescribeNotFoundError(err error) bool {
	if hasDeploymentSetErrorCode(err, "DeploymentSet.NotFound") {
		return true
	}
	for err != nil {
		if err == errDeploymentSetNotFound {
			return true
		}
		switch e := err.(type) {
		case *errs.ComplexError:
			err = e.Cause
		case interface{ Unwrap() error }:
			err = e.Unwrap()
		default:
			return false
		}
	}
	return false
}

func isDeploymentSetRemoveAbsentError(err error, instanceCount int) bool {
	return isDeploymentSetAbsentError(err) || instanceCount == 1 && hasDeploymentSetErrorCode(err, "InvalidDBInstanceName.NotFound")
}

func isDeploymentSetNotEmptyError(err error) bool {
	for err != nil {
		switch e := err.(type) {
		case *tea.SDKError:
			return tea.IntValue(e.StatusCode) == http.StatusBadRequest && tea.StringValue(e.Code) == "DependencyViolation.NotEmpty"
		case *errs.ComplexError:
			err = e.Cause
		case interface{ Unwrap() error }:
			err = e.Unwrap()
		default:
			return false
		}
	}
	return false
}

func isDeploymentSetTaskBusyError(err error) bool {
	for err != nil {
		switch e := err.(type) {
		case *tea.SDKError:
			return tea.IntValue(e.StatusCode) == http.StatusForbidden && tea.StringValue(e.Code) == "OperationDenied.IncorrectTaskStatus"
		case *errs.ComplexError:
			err = e.Cause
		case interface{ Unwrap() error }:
			err = e.Unwrap()
		default:
			return false
		}
	}
	return false
}

func deploymentSetWritePolicy() helper.RetryPolicy {
	return helper.DefaultWritePolicy().WithExtraRetryable(isDeploymentSetTaskBusyError)
}

func deploymentSetDeletePolicy() helper.RetryPolicy {
	return deploymentSetWritePolicy().WithExtraRetryable(isDeploymentSetNotEmptyError)
}

// deploymentSetLastError records the last API error across retry attempts.
// RetryWithPolicy may abandon an in-flight attempt when the deadline fires, so
// the closure can still run after the retry loop returned; the mutex gives the
// caller a race-free snapshot.
type deploymentSetLastError struct {
	mu  sync.Mutex
	err error
}

func loadDeploymentSetErrorAfterCompletion(locker sync.Locker, lastErr *deploymentSetLastError) error {
	locker.Lock()
	defer locker.Unlock()
	return lastErr.load()
}

func (t *deploymentSetLastError) record(err error) {
	if err == nil {
		return
	}
	t.mu.Lock()
	t.err = err
	t.mu.Unlock()
}

func (t *deploymentSetLastError) load() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.err
}

func addRCInstancesToDeploymentSet(d *schema.ResourceData, opCtx context.Context, client *client.AliyunClient, instanceIds []interface{}, timeout time.Duration) error {
	if len(instanceIds) < 1 {
		return nil
	}

	action := "AddRCInstancesToDeploymentSet"
	query := make(map[string]interface{})
	request := make(map[string]interface{})
	request["DeploymentSetId"] = d.Id()
	request["RegionId"] = client.RegionId
	request["RCInstanceIds"] = convert.ConvertListToCommaSeparate(instanceIds)
	if v, ok := d.GetOk("deployment_set_group_no"); ok {
		request["DeploymentSetGroupNo"] = v
	}
	// force has a schema default, so it always carries a concrete value.
	request["Force"] = d.Get("force")
	var lastErr deploymentSetLastError
	result, err := helper.RetryWithPolicy(opCtx, timeout, deploymentSetWritePolicy(), func() (deploymentSetWriteResult, error) {
		if err := opCtx.Err(); err != nil {
			return deploymentSetWriteResult{}, err
		}
		resp, statusCode, callErr := client.RpcPostWithContextStatus(opCtx, "Rds", "2014-08-15", action, query, request)
		lastErr.record(callErr)
		return deploymentSetWriteResult{response: resp, statusCode: statusCode}, callErr
	})
	if err != nil && errors.Is(err, context.DeadlineExceeded) {
		if recorded := lastErr.load(); recorded != nil {
			err = recorded
		}
	}
	logs.AddDebug(action, result.response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	if err := validateDeploymentSetBusinessEnvelope(result.response, action); err != nil {
		return err
	}
	if err := checkRCInstanceResults(result.response, result.statusCode, action, instanceIds); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// removeRCInstancesFromDeploymentSet removes the given RC instances from the
// deployment set via RemoveRCInstancesFromDeploymentSet.
func removeRCInstancesFromDeploymentSet(d *schema.ResourceData, opCtx context.Context, client *client.AliyunClient, instanceIds []interface{}, timeout time.Duration) error {
	if len(instanceIds) < 1 {
		return nil
	}

	action := "RemoveRCInstancesFromDeploymentSet"
	query := make(map[string]interface{})
	request := make(map[string]interface{})
	request["DeploymentSetId"] = d.Id()
	request["RegionId"] = client.RegionId
	request["RCInstanceIds"] = convert.ConvertListToCommaSeparate(instanceIds)
	var lastErr deploymentSetLastError
	result, err := helper.RetryWithPolicy(opCtx, timeout, deploymentSetWritePolicy(), func() (deploymentSetWriteResult, error) {
		if err := opCtx.Err(); err != nil {
			return deploymentSetWriteResult{}, err
		}
		resp, statusCode, callErr := client.RpcPostWithContextStatus(opCtx, "Rds", "2014-08-15", action, query, request)
		lastErr.record(callErr)
		return deploymentSetWriteResult{response: resp, statusCode: statusCode}, callErr
	})
	if err != nil && errors.Is(err, context.DeadlineExceeded) {
		if recorded := lastErr.load(); recorded != nil {
			err = recorded
		}
	}
	logs.AddDebug(action, result.response, request)

	if err != nil {
		if isDeploymentSetRemoveAbsentError(err, len(instanceIds)) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	if err := validateDeploymentSetBusinessEnvelope(result.response, action); err != nil {
		return err
	}
	if err := checkRCInstanceResults(result.response, result.statusCode, action, instanceIds); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

type deploymentSetWriteResult struct {
	response   map[string]interface{}
	statusCode int
}

// checkRCInstanceResults validates the per-instance outcomes reported inside an
// HTTP 200 response. Every requested ID must have exactly one successful result.
// The documented HTTP 201 response is an empty success schema and is accepted
// when Results is absent or empty.
func checkRCInstanceResults(response map[string]interface{}, statusCode int, action string, instanceIds []interface{}) error {
	resultsValue, hasResults := response["Results"]
	if !hasResults || resultsValue == nil {
		if statusCode == http.StatusCreated {
			return nil
		}
		return fmt.Errorf("%s returned no Results to verify", action)
	}
	var results []interface{}
	switch shape := resultsValue.(type) {
	case []interface{}:
		results = shape
	case map[string]interface{}:
		results = []interface{}{shape}
	default:
		return fmt.Errorf("%s returned an unrecognized Results shape %T", action, shape)
	}
	if len(results) == 0 {
		if statusCode == http.StatusCreated {
			return nil
		}
		return fmt.Errorf("%s returned no Results to verify", action)
	}

	expected := make(map[string]int, len(instanceIds))
	for _, raw := range instanceIds {
		instanceId, ok := raw.(string)
		if !ok || instanceId == "" {
			return fmt.Errorf("%s request contains an invalid RCInstanceId", action)
		}
		if _, exists := expected[instanceId]; exists {
			return fmt.Errorf("%s request contains duplicate RCInstanceId %s", action, instanceId)
		}
		expected[instanceId] = 0
	}

	var failed []string
	for _, item := range results {
		result, ok := item.(map[string]interface{})
		if !ok {
			return fmt.Errorf("%s returned an unrecognized Results entry %T", action, item)
		}
		status, ok := result["Status"].(string)
		if !ok || status == "" {
			return fmt.Errorf("%s returned a result without a parsable Status: %v", action, item)
		}
		instanceId, ok := result["RCInstanceId"].(string)
		if !ok || instanceId == "" {
			return fmt.Errorf("%s returned a result without a valid RCInstanceId", action)
		}
		if _, exists := expected[instanceId]; !exists {
			return fmt.Errorf("%s returned unexpected RCInstanceId %s", action, instanceId)
		}
		expected[instanceId]++
		if expected[instanceId] > 1 {
			return fmt.Errorf("%s returned duplicate results for RCInstanceId %s", action, instanceId)
		}
		if strings.EqualFold(status, "Success") {
			continue
		}
		// RemoveRCInstancesFromDeploymentSet entries carry no ErrorMessage.
		message, _ := result["ErrorMessage"].(string)
		if message == "" {
			failed = append(failed, fmt.Sprintf("%s(%s)", instanceId, status))
		} else {
			failed = append(failed, fmt.Sprintf("%s(%s: %s)", instanceId, status, message))
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("%s reported failed instances: %s", action, strings.Join(failed, ", "))
	}
	for instanceId, count := range expected {
		if count != 1 {
			return fmt.Errorf("%s returned no successful result for requested RCInstanceId %s", action, instanceId)
		}
	}
	return nil
}

func resourceAliCloudRdsCustomDeploymentSetDeleteContext(ctx context.Context, d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	opCtx, cancel := context.WithTimeout(ctx, d.Timeout(schema.TimeoutDelete))
	defer cancel()
	deadline, _ := opCtx.Deadline()

	// Remove the RC instances tracked in state from the deployment set first,
	// so that destroying the resource cleans up its membership as well.
	// rc_instance_ids is Computed and Read populates it with every member the
	// deployment set holds, including members added outside of this resource;
	// the raw configuration is not available during destroy, so the removal
	// cannot be narrowed to user-declared members.
	if v, ok := d.GetOk("rc_instance_ids"); ok {
		// Remove members separately so one already-absent ID cannot suppress the rest.
		for _, instanceId := range v.(*schema.Set).List() {
			if err := removeRCInstancesFromDeploymentSet(d, opCtx, client, []interface{}{instanceId}, time.Until(deadline)); err != nil {
				return err
			}
		}
	}

	action := "DeleteRCDeploymentSet"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["DeploymentSetId"] = d.Id()
	request["RegionId"] = client.RegionId

	// Membership removal is an async task: the deployment set can still
	// report members right after the removal call succeeded.
	policy := deploymentSetDeletePolicy()
	var lastErr deploymentSetLastError
	response, err = helper.RetryWithPolicy(opCtx, time.Until(deadline), policy, func() (map[string]interface{}, error) {
		resp, callErr := client.RpcPostWithContext(opCtx, "Rds", "2014-08-15", action, query, request)
		lastErr.record(callErr)
		return resp, callErr
	})
	if err != nil && errors.Is(err, context.DeadlineExceeded) {
		if recorded := lastErr.load(); recorded != nil {
			err = recorded
		}
	}
	logs.AddDebug(action, response, request)

	if err != nil {
		if isDeploymentSetAbsentError(err) {
			if absenceErr := waitForDeploymentSetAbsence(d, opCtx, client, deadline); absenceErr == nil {
				return nil
			}
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	if err := validateDeploymentSetBusinessEnvelope(response, action); err != nil {
		return err
	}
	return waitForDeploymentSetAbsence(d, opCtx, client, deadline)
}

func validateDeploymentSetBusinessEnvelope(response map[string]interface{}, action string) error {
	for _, key := range []string{"Code", "code"} {
		if code, ok := response[key]; ok {
			normalized := strings.ToLower(fmt.Sprint(code))
			if normalized != "success" && normalized != "ok" && normalized != "200" && normalized != "0" {
				return fmt.Errorf("%s returned business error code %v", action, code)
			}
		}
	}
	for _, key := range []string{"Success", "success"} {
		if success, ok := response[key]; ok && fmt.Sprint(success) != "true" {
			return fmt.Errorf("%s returned an unsuccessful response", action)
		}
	}
	return nil
}

func waitForDeploymentSetAbsence(d *schema.ResourceData, opCtx context.Context, client *client.AliyunClient, deadline time.Time) error {
	if err := opCtx.Err(); err != nil {
		return err
	}
	rdsServiceV2 := RdsServiceV2{client}
	stateConf := helper.BuildStateConf([]string{"present"}, []string{"absent"}, time.Until(deadline), 3*time.Second, func() (interface{}, string, error) {
		if err := opCtx.Err(); err != nil {
			return nil, "", err
		}
		object, err := rdsServiceV2.DescribeRdsCustomDeploymentSetWithContext(opCtx, d.Id(), time.Until(deadline))
		if err != nil {
			if isDeploymentSetDescribeNotFoundError(err) {
				return object, "absent", nil
			}
			return nil, "", err
		}
		return object, "present", nil
	})
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "wait for deployment set absence", errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}
