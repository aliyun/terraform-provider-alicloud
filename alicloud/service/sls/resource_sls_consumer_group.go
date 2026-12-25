package sls

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const (
	consumerGroupTypeName        = "alicloud_sls_consumer_group"
	consumerGroupIdSeparator     = ":"
	consumerGroupApiVersion      = "2020-12-30"
	consumerGroupDefaultTimeout  = 5 * time.Minute
	consumerGroupCreateJoinGrace = 30 * time.Second
	consumerGroupCreateReadGrace = 30 * time.Second
	consumerGroupPollInterval    = 2 * time.Second
	consumerGroupWaitPending     = "pending"
	consumerGroupWaitMatched     = "matched"
)

var (
	_ resource.Resource                = &consumerGroupResource{}
	_ resource.ResourceWithImportState = &consumerGroupResource{}

	consumerGroupNotFoundCodes = []string{"ProjectNotExist", "LogStoreNotExist", "ConsumerGroupNotExist"}
)

func NewConsumerGroupResource() resource.Resource {
	return &consumerGroupResource{}
}

type consumerGroupResource struct {
	fwadapt.ResourceBase
}

type consumerGroupResourceModel struct {
	Id       types.String   `tfsdk:"id"`
	Timeouts timeouts.Value `tfsdk:"timeouts"`
	Project  types.String   `tfsdk:"project"`
	Logstore types.String   `tfsdk:"logstore"`
	Name     types.String   `tfsdk:"name"`
	Timeout  types.Int64    `tfsdk:"timeout"`
	Order    types.Bool     `tfsdk:"order"`
}

func (r *consumerGroupResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = consumerGroupTypeName
}

func (r *consumerGroupResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Log Service (SLS) consumer group resource. A consumer group is identified by the project, " +
			"the logstore and its name, and is removed from the state when the remote consumer group no longer exists.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The resource ID, in the form `<project>:<logstore>:<consumer_group_name>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"project": schema.StringAttribute{
				Required:    true,
				Description: "The name of the Log Service project that the logstore belongs to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"logstore": schema.StringAttribute{
				Required:    true,
				Description: "The name of the logstore that the consumer group belongs to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the consumer group. The name must be unique in the project.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"timeout": schema.Int64Attribute{
				Required:    true,
				Description: "The consume timeout in seconds. A consumer is removed when no heartbeat is received within the timeout.",
			},
			"order": schema.BoolAttribute{
				Required:    true,
				Description: "Whether the logstore shards are consumed in order. `true` consumes shards in order; `false` consumes all shards concurrently.",
			},
		},
	}
}

func (r *consumerGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan consumerGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, consumerGroupDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	project := plan.Project.ValueString()
	logstore := plan.Logstore.ValueString()
	name := plan.Name.ValueString()
	id := consumerGroupId(project, logstore, name)
	state := plan
	state.Id = types.StringValue(id)
	matchesPlan := func(object map[string]interface{}) bool {
		return consumerGroupMatchesPlan(plan, object)
	}
	setPlannedState := func() bool {
		resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
		return !resp.Diagnostics.HasError()
	}

	client := r.Meta()
	action := consumerGroupPath(logstore, "")
	hostMap := map[string]*string{
		"project": helper.StringPointer(project),
	}
	query := make(map[string]*string)
	// A same-name consumer group that already exists before this request cannot
	// be proven to belong to this create, so Create refuses to touch it.
	if _, preErr := r.findConsumerGroup(opCtx, time.Until(deadline), project, logstore, name); preErr != nil {
		if !consumerGroupAbsent(preErr) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: checking existing consumer groups", consumerGroupTypeName),
				errs.WrapErrorf(preErr, errs.DefaultErrorMsg, id, "ListConsumerGroup", errs.AlibabaCloudSdkGoERROR).Error()+
					". The provider could not confirm whether a consumer group with this name already exists and refuses to create one that could be adopted without ownership proof.",
			)
			return
		}
	} else {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: consumer group already exists", consumerGroupTypeName),
			fmt.Sprintf("A consumer group %s already exists; refusing to create, adopt, or modify it. Import the existing consumer group if it should be managed by Terraform.", id),
		)
		return
	}
	// CreateConsumerGroup has no idempotency token, so a 5xx or lost response is
	// never replayed. If the operation expires with the request still in flight,
	// only that request's own result is joined; a same-name List result is never
	// treated as ownership proof.
	var createDispatched atomic.Bool
	_, err, readDeadline := consumerGroupCreateWithJoin(opCtx, consumerGroupCreateJoinGrace, func(callCtx context.Context) (map[string]interface{}, error) {
		if err := callCtx.Err(); err != nil {
			return nil, err
		}
		createDispatched.Store(true)
		return client.DoWithContext(callCtx, "Sls", helper.RoaParam("POST", consumerGroupApiVersion, "CreateConsumerGroup", action), query, map[string]interface{}{
			"consumerGroup": name,
			"timeout":       plan.Timeout.ValueInt64(),
			"order":         plan.Order.ValueBool(),
		}, nil, hostMap)
	})
	if err != nil {
		if consumerGroupHasDeclaredCode(err, "ConsumerGroupAlreadyExist") {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: consumer group already exists", consumerGroupTypeName),
				fmt.Sprintf("CreateConsumerGroup reported that a consumer group %s already exists; refusing to adopt or modify it. Import the existing consumer group if it should be managed by Terraform.", id),
			)
			return
		}
		detail := errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "CreateConsumerGroup", errs.AlibabaCloudSdkGoERROR).Error()
		if createDispatched.Load() && consumerGroupCreateOutcomeUncertain(err) {
			detail += " The request outcome is unknown and the provider cannot prove that a same-name consumer group belongs to this request, so nothing has been recorded in state. Check the consumer group with ListConsumerGroup and run terraform import if it exists."
			if opCtx.Err() != nil {
				detail += fmt.Sprintf(" The provider already waited up to %s for the dispatched request's own result.", consumerGroupCreateJoinGrace)
			}
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateConsumerGroup", consumerGroupTypeName),
			detail,
		)
		return
	}

	// The server accepted this exact request, so the identity is persisted before
	// the post-write read to keep the created consumer group in state.
	if !setPlannedState() {
		return
	}
	readDeadline, readDeadlineRenewed := consumerGroupCreateReadDeadline(time.Now(), readDeadline)
	readCtx := opCtx
	readWindow := "timeouts.create"
	if opCtx.Err() != nil || readDeadlineRenewed {
		var readCancel context.CancelFunc
		readCtx, readCancel = context.WithDeadline(context.WithoutCancel(ctx), readDeadline)
		defer readCancel()
		readWindow = "the bounded post-create confirmation window"
		if opCtx.Err() != nil {
			resp.Diagnostics.AddWarning(
				fmt.Sprintf("Creating %s: recovered after operation timeout", consumerGroupTypeName),
				fmt.Sprintf("CreateConsumerGroup returned success for %s during the bounded in-flight request recovery window; the identity has been recorded in state.", id),
			)
		}
	}
	object, readErr := r.waitForConsumerGroupMatch(readCtx, readDeadline, project, logstore, name, matchesPlan)
	switch {
	case readErr == nil && matchesPlan(object):
		resp.Diagnostics.Append(resp.State.Set(ctx, consumerGroupState(state, object))...)
	case readErr == nil:
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateConsumerGroup", consumerGroupTypeName),
			fmt.Sprintf("CreateConsumerGroup succeeded for %s, but ListConsumerGroup returned settings that differ from the plan. The resource id has been recorded in state; run terraform refresh/plan to reconcile the actual settings.", id),
		)
	default:
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling ListConsumerGroup", consumerGroupTypeName),
			errs.WrapErrorf(readErr, errs.DefaultErrorMsg, id, "ListConsumerGroup", errs.AlibabaCloudSdkGoERROR).Error()+
				". CreateConsumerGroup succeeded, but the consumer group did not become readable with the planned settings within "+readWindow+". The resource id "+id+" has been recorded in state; run terraform refresh/plan to reconcile the created consumer group instead of importing it manually.",
		)
	}
}

func (r *consumerGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state consumerGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	project, logstore, name, err := consumerGroupParseId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", consumerGroupTypeName),
			err.Error(),
		)
		return
	}

	object, err := r.findConsumerGroup(ctx, consumerGroupDefaultTimeout, project, logstore, name)
	if err != nil {
		if consumerGroupAbsent(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListConsumerGroup", consumerGroupTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), "ListConsumerGroup", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model := consumerGroupState(state, object)
	model.Id = state.Id
	model.Project = types.StringValue(project)
	model.Logstore = types.StringValue(logstore)
	model.Name = types.StringValue(name)
	model.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *consumerGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state consumerGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, consumerGroupDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	project, logstore, name, err := consumerGroupParseId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s", consumerGroupTypeName),
			err.Error(),
		)
		return
	}

	client := r.Meta()
	action := consumerGroupPath(logstore, name)
	hostMap := map[string]*string{
		"project": helper.StringPointer(project),
	}
	query := make(map[string]*string)
	_, err = helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return client.DoWithContext(opCtx, "Sls", helper.RoaParam("PUT", consumerGroupApiVersion, "UpdateConsumerGroup", action), query, map[string]interface{}{
			"timeout": plan.Timeout.ValueInt64(),
			"order":   plan.Order.ValueBool(),
		}, nil, hostMap)
	})
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateConsumerGroup", consumerGroupTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), "UpdateConsumerGroup", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model := plan
	model.Id = state.Id
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	matchesPlan := func(object map[string]interface{}) bool {
		return consumerGroupMatchesPlan(model, object)
	}
	object, readErr := r.waitForConsumerGroupMatch(opCtx, deadline, project, logstore, name, matchesPlan)
	if readErr == nil && matchesPlan(object) {
		resp.Diagnostics.Append(resp.State.Set(ctx, consumerGroupState(model, object))...)
		return
	}
	// The write succeeded but its confirmation did not converge within the
	// operation budget: a stale or failed read must neither overwrite the
	// planned state nor be reported as success.
	detail := "the read-back returned different settings"
	if readErr != nil {
		detail = "the read-back failed: " + readErr.Error()
	}
	resp.Diagnostics.AddError(
		fmt.Sprintf("Updating %s: post-write confirmation incomplete", consumerGroupTypeName),
		fmt.Sprintf("UpdateConsumerGroup succeeded for %s, but the confirmation read could not verify the planned timeout/order within timeouts.update (%s). The planned values have been kept in state; run terraform refresh/plan to confirm the applied settings.", state.Id.ValueString(), detail),
	)
}

func (r *consumerGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state consumerGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, consumerGroupDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	project, logstore, name, err := consumerGroupParseId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s", consumerGroupTypeName),
			err.Error(),
		)
		return
	}

	client := r.Meta()
	action := consumerGroupPath(logstore, name)
	hostMap := map[string]*string{
		"project": helper.StringPointer(project),
	}
	query := make(map[string]*string)
	_, err = helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return client.DoWithContext(opCtx, "Sls", helper.RoaParam("DELETE", consumerGroupApiVersion, "DeleteConsumerGroup", action), query, nil, nil, hostMap)
	})
	if err != nil {
		if consumerGroupAbsent(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteConsumerGroup", consumerGroupTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), "DeleteConsumerGroup", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
}

func (r *consumerGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// waitForConsumerGroupMatch polls ListConsumerGroup until the named consumer
// group is listed with the planned settings, bounded by the operation deadline.
// Read errors and not-yet-matching settings keep the poll running until the
// deadline. The waited-for object is taken from WaitForStateContext itself;
// when the deadline expires the last observation is reported exactly: a
// mismatched object returns a nil error, and a failed read returns that read
// error instead of hiding it behind an older observation. The observation is
// guarded because the refresh callback runs on the waiter's goroutine, which
// is not necessarily joined when the wait returns.
func (r *consumerGroupResource) waitForConsumerGroupMatch(opCtx context.Context, deadline time.Time, project, logstore, name string, match func(map[string]interface{}) bool) (map[string]interface{}, error) {
	var (
		observation sync.Mutex
		lastObject  map[string]interface{}
		lastErr     error
	)
	record := func(object map[string]interface{}, err error) {
		observation.Lock()
		lastObject = object
		lastErr = err
		observation.Unlock()
	}
	observed := func() (map[string]interface{}, error) {
		observation.Lock()
		defer observation.Unlock()
		return lastObject, lastErr
	}
	stateConf := consumerGroupStateConf(deadline, consumerGroupPollInterval, func() (interface{}, string, error) {
		if err := opCtx.Err(); err != nil {
			return nil, "", err
		}
		object, err := r.findConsumerGroup(opCtx, time.Until(deadline), project, logstore, name)
		if err != nil {
			record(nil, err)
			return nil, consumerGroupWaitPending, nil
		}
		record(object, nil)
		if match(object) {
			return object, consumerGroupWaitMatched, nil
		}
		return object, consumerGroupWaitPending, nil
	})
	result, waitErr := stateConf.WaitForStateContext(opCtx)
	if waitErr == nil {
		if object, ok := result.(map[string]interface{}); ok && object != nil {
			return object, nil
		}
	}
	if ctxErr := opCtx.Err(); ctxErr != nil && errors.Is(ctxErr, context.Canceled) {
		return nil, ctxErr
	}
	observedObject, observedErr := observed()
	if observedObject != nil {
		return observedObject, nil
	}
	if observedErr != nil {
		return nil, observedErr
	}
	return nil, fmt.Errorf("the operation deadline expired before ListConsumerGroup could observe consumer group %s", name)
}

func consumerGroupStateConf(deadline time.Time, pollInterval time.Duration, refresh retry.StateRefreshFunc) *retry.StateChangeConf {
	remaining := time.Until(deadline)
	stateConf := helper.BuildStateConf([]string{consumerGroupWaitPending}, []string{consumerGroupWaitMatched}, remaining, 0, refresh)
	stateConf.PollInterval = pollInterval
	// Nil observations from failed reads must not exhaust NotFoundChecks before the operation deadline.
	stateConf.NotFoundChecks = int(remaining/pollInterval) + 1
	if stateConf.NotFoundChecks < 1 {
		stateConf.NotFoundChecks = 1
	}
	return stateConf
}

// findConsumerGroup lists the consumer groups of a logstore and returns the
// entry whose name matches. ListConsumerGroup is the only read API for this
// object; a missing entry is reported as NotFound so Read removes the state.
func (r *consumerGroupResource) findConsumerGroup(ctx context.Context, timeout time.Duration, project, logstore, name string) (map[string]interface{}, error) {
	opCtx := ctx
	if timeout > 0 {
		var cancel context.CancelFunc
		opCtx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	client := r.Meta()
	action := consumerGroupPath(logstore, "")
	hostMap := map[string]*string{
		"project": helper.StringPointer(project),
	}
	query := make(map[string]*string)
	response, err := helper.RetryWithPolicy(opCtx, 0, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.DoWithContext(opCtx, "Sls", helper.RoaParam("GET", consumerGroupApiVersion, "ListConsumerGroup", action), query, nil, nil, hostMap)
	})
	if err != nil {
		if consumerGroupHasDeclaredAbsenceCode(err) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("ConsumerGroup", name), errs.NotFoundMsg, response)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, name, "ListConsumerGroup", errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response)

	items, ok := response["body"].([]interface{})
	if !ok {
		return nil, errs.WrapErrorf(
			fmt.Errorf("unexpected ListConsumerGroup response body type %T", response["body"]),
			errs.DefaultErrorMsg, name, "ListConsumerGroup", errs.AlibabaCloudSdkGoERROR,
		)
	}
	for _, item := range items {
		object, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if value, ok := consumerGroupName(object); ok && value == name {
			return object, nil
		}
	}
	return nil, errs.WrapErrorf(errs.NotFoundErr("ConsumerGroup", name), errs.NotFoundMsg, response)
}

func consumerGroupPath(logstore, name string) string {
	if name == "" {
		return fmt.Sprintf("/logstores/%s/consumergroups", logstore)
	}
	return fmt.Sprintf("/logstores/%s/consumergroups/%s", logstore, name)
}

func consumerGroupId(project, logstore, name string) string {
	return strings.Join([]string{project, logstore, name}, consumerGroupIdSeparator)
}

func consumerGroupParseId(id string) (project, logstore, name string, err error) {
	parts := strings.SplitN(id, consumerGroupIdSeparator, 3)
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return "", "", "", fmt.Errorf("invalid %s resource ID %q: want the form <project>%s<logstore>%s<consumer-group-name>", consumerGroupTypeName, id, consumerGroupIdSeparator, consumerGroupIdSeparator)
	}
	return parts[0], parts[1], parts[2], nil
}

// consumerGroupAbsent reports whether err proves the consumer group is gone:
// an exact contract-declared absence code, the NotFound synthesized by
// findConsumerGroup, or a typed 404 response.
func consumerGroupAbsent(err error) bool {
	for current := err; current != nil; {
		if consumerGroupHasDeclaredAbsenceCode(current) || errs.IsProviderNotFound(current) || errs.IsTypedNotFound(current) {
			return true
		}
		complexErr, ok := current.(*errs.ComplexError)
		if !ok {
			return false
		}
		current = complexErr.Cause
	}
	return false
}

func consumerGroupHasDeclaredAbsenceCode(err error) bool {
	for _, code := range consumerGroupNotFoundCodes {
		if consumerGroupHasDeclaredCode(err, code) {
			return true
		}
	}
	return false
}

func consumerGroupHasDeclaredCode(err error, expected string) bool {
	for current := err; current != nil; {
		if sdkErr, ok := current.(*tea.SDKError); ok && tea.StringValue(sdkErr.Code) == expected {
			return true
		}
		complexErr, ok := current.(*errs.ComplexError)
		if !ok {
			return false
		}
		current = complexErr.Cause
	}
	return false
}

type consumerGroupCreateCallResult struct {
	response map[string]interface{}
	err      error
}

func consumerGroupCreateReadDeadline(now, returnedDeadline time.Time) (time.Time, bool) {
	if returnedDeadline.After(now) {
		return returnedDeadline, false
	}
	return now.Add(consumerGroupCreateReadGrace), true
}

func consumerGroupCreateWithJoin(opCtx context.Context, joinGrace time.Duration, call func(context.Context) (map[string]interface{}, error)) (map[string]interface{}, error, time.Time) {
	return consumerGroupCreateWithJoinAdmission(opCtx, joinGrace, call, opCtx.Err)
}

func consumerGroupCreateWithJoinAdmission(opCtx context.Context, joinGrace time.Duration, call func(context.Context) (map[string]interface{}, error), operationErr func() error) (map[string]interface{}, error, time.Time) {
	deadline, _ := opCtx.Deadline()
	if err := operationErr(); err != nil {
		return nil, err, deadline
	}
	retryCtx, cancel := context.WithCancel(context.WithoutCancel(opCtx))
	defer cancel()

	// Admission is linearized with the operation watcher: a callback admitted
	// before the watcher wins is the in-flight request that may be joined; a
	// callback admitted afterwards cannot dispatch a new non-idempotent write.
	var dispatchGate sync.RWMutex
	if opCtx.Done() != nil {
		go func() {
			<-opCtx.Done()
			dispatchGate.Lock()
			dispatchGate.Unlock()
		}()
	}

	results := make(chan consumerGroupCreateCallResult, 1)
	go func() {
		response, err := helper.RetryWithPolicy(retryCtx, 0, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
			dispatchGate.RLock()
			defer dispatchGate.RUnlock()
			if err := operationErr(); err != nil {
				return nil, err
			}
			if err := retryCtx.Err(); err != nil {
				return nil, err
			}
			return call(retryCtx)
		})
		results <- consumerGroupCreateCallResult{response: response, err: err}
	}()

	select {
	case result := <-results:
		return result.response, result.err, deadline
	case <-opCtx.Done():
	}

	joinDeadline := time.Now().Add(joinGrace)
	timer := time.NewTimer(time.Until(joinDeadline))
	defer timer.Stop()
	select {
	case result := <-results:
		return result.response, result.err, joinDeadline
	case <-timer.C:
		result := consumerGroupCreateAfterJoinDeadline(cancel, results, operationErr())
		if result.err == nil {
			return result.response, nil, joinDeadline
		}
		return nil, result.err, deadline
	}
}

func consumerGroupCreateAfterJoinDeadline(cancel context.CancelFunc, results <-chan consumerGroupCreateCallResult, cause error) consumerGroupCreateCallResult {
	cancel()
	result := <-results
	if errors.Is(result.err, context.Canceled) || errors.Is(result.err, context.DeadlineExceeded) {
		result.err = cause
	}
	return result
}

// consumerGroupCreateOutcomeUncertain reports whether a failed
// CreateConsumerGroup attempt may still have taken effect on the server.
func consumerGroupCreateOutcomeUncertain(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	switch helper.ClassifyRetryError(err, nil) {
	case helper.RetryClassTransientInfra, helper.RetryClassServer5xx:
		return true
	default:
		return false
	}
}

func consumerGroupMatchesPlan(plan consumerGroupResourceModel, object map[string]interface{}) bool {
	name, ok := consumerGroupName(object)
	if !ok || name != plan.Name.ValueString() {
		return false
	}
	timeout, ok := consumerGroupInt64(object["timeout"])
	if !ok || timeout != plan.Timeout.ValueInt64() {
		return false
	}
	order, ok := object["order"].(bool)
	return ok && order == plan.Order.ValueBool()
}

func consumerGroupName(object map[string]interface{}) (string, bool) {
	if value, ok := object["name"].(string); ok && value != "" {
		return value, true
	}
	return "", false
}

func consumerGroupState(prior consumerGroupResourceModel, object map[string]interface{}) consumerGroupResourceModel {
	model := prior
	model.Timeouts = prior.Timeouts
	if value, ok := consumerGroupName(object); ok {
		model.Name = types.StringValue(value)
	}
	if value, ok := consumerGroupInt64(object["timeout"]); ok {
		model.Timeout = types.Int64Value(value)
	}
	if value, ok := object["order"].(bool); ok {
		model.Order = types.BoolValue(value)
	}
	return model
}

func consumerGroupInt64(value interface{}) (int64, bool) {
	switch typed := value.(type) {
	case int:
		return int64(typed), true
	case int32:
		return int64(typed), true
	case int64:
		return typed, true
	case float64:
		return int64(typed), true
	case json.Number:
		parsed, err := typed.Int64()
		return parsed, err == nil
	case string:
		parsed, err := strconv.ParseInt(typed, 10, 64)
		return parsed, err == nil
	}
	return 0, false
}
