package esa

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const routineEnvironmentVariablesTypeName = "alicloud_esa_routine_environment_variables"

const routineEnvironmentVariablesPageSize = 50

const routineEnvironmentVariablesReadTimeout = 5 * time.Minute

// routineEnvironmentVariablesMaxPages bounds pagination so a server that never
// reports a terminal page fails closed instead of returning a partial set.
const routineEnvironmentVariablesMaxPages = 1000

// Contract-declared transient 400 errors: retry them within the operation budget.
var (
	routineEnvironmentVariablesReadPolicy = helper.DefaultReadPolicy().
						WithExtraCodes("InternalException", "InternalOperationError", "Site.ServiceBusy", "TooManyRequests", "LockFailed")
	routineEnvironmentVariablesWritePolicy = helper.DefaultWritePolicy().
						WithExtraCodes("InternalException", "InternalOperationError", "UserOperationStatusIsLocked", "Site.ServiceBusy", "TooManyRequests", "LockFailed")
)

var (
	_ resource.Resource                = &routineEnvironmentVariablesResource{}
	_ resource.ResourceWithImportState = &routineEnvironmentVariablesResource{}
)

var routineEnvironmentVariablesItemAttrTypes = map[string]attr.Type{
	"type":  types.StringType,
	"value": types.StringType,
}

func NewRoutineEnvironmentVariablesResource() resource.Resource {
	return &routineEnvironmentVariablesResource{}
}

type routineEnvironmentVariablesResource struct {
	fwadapt.ResourceBase
}

type routineEnvironmentVariablesResourceModel struct {
	Id                   types.String   `tfsdk:"id"`
	Timeouts             timeouts.Value `tfsdk:"timeouts"`
	Env                  types.String   `tfsdk:"env"`
	RoutineName          types.String   `tfsdk:"routine_name"`
	EnvironmentVariables types.Map      `tfsdk:"environment_variables"`
	Count                types.Int64    `tfsdk:"environment_variable_count"`
}

func (r *routineEnvironmentVariablesResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = routineEnvironmentVariablesTypeName
}

func (r *routineEnvironmentVariablesResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the environment variables of an ESA Routine environment.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"routine_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the Routine.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"env": schema.StringAttribute{
				Required:    true,
				Description: "The environment name. Valid values: `production` and `staging`.",
				Validators: []validator.String{
					stringvalidator.OneOf("production", "staging"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"environment_variables": schema.MapAttribute{
				Optional:    true,
				Computed:    true,
				Sensitive:   true,
				ElementType: types.ObjectType{AttrTypes: routineEnvironmentVariablesItemAttrTypes},
				Description: "The environment variables. The map key is the variable name and the value contains the " +
					"variable `type` (`plain_text` or `secret_text`) and `value`.",
			},
			"environment_variable_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The number of environment variables.",
			},
		},
	}
}

func (r *routineEnvironmentVariablesResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan routineEnvironmentVariablesResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiags := plan.Timeouts.Create(ctx, 10*time.Minute)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	routineName := plan.RoutineName.ValueString()
	env := plan.Env.ValueString()
	known := !plan.EnvironmentVariables.IsUnknown() && !plan.EnvironmentVariables.IsNull()
	var vars map[string]interface{}
	if known {
		var err error
		vars, err = routineEnvironmentVariablesToAPI(plan.EnvironmentVariables)
		if err != nil {
			resp.Diagnostics.AddError("Building SetRoutineEnvironmentVariables request", err.Error())
			return
		}
		plan.Count = types.Int64Value(int64(len(vars)))
	} else {
		plan.EnvironmentVariables = types.MapNull(types.ObjectType{AttrTypes: routineEnvironmentVariablesItemAttrTypes})
	}

	plan.Id = types.StringValue(routineEnvironmentVariablesId(routineName, env))
	// Save a fully known identity before writing so a partial Create remains recoverable.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if known {
		existing, err := routineEnvironmentVariablesList(opCtx, r.Meta(), routineName, env, "")
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: listing existing keys", routineEnvironmentVariablesTypeName),
				errs.WrapErrorf(err, "Creating %s: listing existing keys", routineEnvironmentVariablesTypeName).Error(),
			)
			return
		}
		removed := routineEnvironmentVariablesRemovedKeys(existing, vars)
		if len(removed) > 0 {
			if err := routineEnvironmentVariablesDelete(opCtx, r.Meta(), routineName, env, removed); err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: deleting unmanaged keys", routineEnvironmentVariablesTypeName),
					errs.WrapErrorf(err, "Creating %s: deleting unmanaged keys", routineEnvironmentVariablesTypeName).Error(),
				)
				return
			}
		}
		if err := routineEnvironmentVariablesSet(opCtx, r.Meta(), routineName, env, vars); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s", routineEnvironmentVariablesTypeName),
				errs.WrapErrorf(err, "Creating %s", routineEnvironmentVariablesTypeName).Error(),
			)
			return
		}
	}

	if err := routineEnvironmentVariablesReadInto(opCtx, r.Meta(), &plan); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading after create", routineEnvironmentVariablesTypeName),
			errs.WrapErrorf(err, "Creating %s: reading after create", routineEnvironmentVariablesTypeName).Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *routineEnvironmentVariablesResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state routineEnvironmentVariablesResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	routineName, env, ok := routineEnvironmentVariablesParseId(state.Id.ValueString())
	if !ok {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", routineEnvironmentVariablesTypeName),
			fmt.Sprintf("Unexpected resource ID %q, want <routine_name>:<env>", state.Id.ValueString()),
		)
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, routineEnvironmentVariablesReadTimeout)
	defer cancel()

	if err := routineEnvironmentVariablesReadInto(opCtx, r.Meta(), &state); err != nil {
		if isRoutineEnvironmentVariablesNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", routineEnvironmentVariablesTypeName),
			errs.WrapErrorf(err, "Reading %s", routineEnvironmentVariablesTypeName).Error(),
		)
		return
	}

	state.RoutineName = types.StringValue(routineName)
	state.Env = types.StringValue(env)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *routineEnvironmentVariablesResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state routineEnvironmentVariablesResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiags := plan.Timeouts.Update(ctx, 10*time.Minute)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	routineName := plan.RoutineName.ValueString()
	env := plan.Env.ValueString()
	known := !plan.EnvironmentVariables.IsUnknown() && !plan.EnvironmentVariables.IsNull()

	if known {
		newVars, err := routineEnvironmentVariablesToAPI(plan.EnvironmentVariables)
		if err != nil {
			resp.Diagnostics.AddError("Building SetRoutineEnvironmentVariables request", err.Error())
			return
		}
		existing, err := routineEnvironmentVariablesList(opCtx, r.Meta(), routineName, env, "")
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: listing existing keys", routineEnvironmentVariablesTypeName),
				errs.WrapErrorf(err, "Updating %s: listing existing keys", routineEnvironmentVariablesTypeName).Error(),
			)
			return
		}

		removed := routineEnvironmentVariablesRemovedKeys(existing, newVars)
		if len(removed) > 0 {
			if err := routineEnvironmentVariablesDelete(opCtx, r.Meta(), routineName, env, removed); err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Updating %s: deleting removed keys", routineEnvironmentVariablesTypeName),
					errs.WrapErrorf(err, "Updating %s: deleting removed keys", routineEnvironmentVariablesTypeName).Error(),
				)
				return
			}
		}

		if err := routineEnvironmentVariablesSet(opCtx, r.Meta(), routineName, env, newVars); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s", routineEnvironmentVariablesTypeName),
				errs.WrapErrorf(err, "Updating %s", routineEnvironmentVariablesTypeName).Error(),
			)
			return
		}
	} else {
		// Adopt live values without clearing them, retaining prior secrets during refresh.
		plan.EnvironmentVariables = state.EnvironmentVariables
	}

	if err := routineEnvironmentVariablesReadInto(opCtx, r.Meta(), &plan); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading after update", routineEnvironmentVariablesTypeName),
			errs.WrapErrorf(err, "Updating %s: reading after update", routineEnvironmentVariablesTypeName).Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func routineEnvironmentVariablesRemovedKeys(existing, planned map[string]interface{}) []string {
	removed := make([]string, 0)
	for key := range existing {
		if _, ok := planned[key]; !ok {
			removed = append(removed, key)
		}
	}
	sort.Strings(removed)
	return removed
}

func (r *routineEnvironmentVariablesResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state routineEnvironmentVariablesResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiags := state.Timeouts.Delete(ctx, 10*time.Minute)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	routineName, env, ok := routineEnvironmentVariablesParseId(state.Id.ValueString())
	if !ok {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s", routineEnvironmentVariablesTypeName),
			fmt.Sprintf("Unexpected resource ID %q, want <routine_name>:<env>", state.Id.ValueString()),
		)
		return
	}

	existing, err := routineEnvironmentVariablesList(opCtx, r.Meta(), routineName, env, "")
	if err != nil {
		if isRoutineEnvironmentVariablesNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: listing keys", routineEnvironmentVariablesTypeName),
			errs.WrapErrorf(err, "Deleting %s: listing keys", routineEnvironmentVariablesTypeName).Error(),
		)
		return
	}

	keys := make([]string, 0, len(existing))
	for key := range existing {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		return
	}

	if err := routineEnvironmentVariablesDelete(opCtx, r.Meta(), routineName, env, keys); err != nil {
		if isRoutineEnvironmentVariablesNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s", routineEnvironmentVariablesTypeName),
			errs.WrapErrorf(err, "Deleting %s", routineEnvironmentVariablesTypeName).Error(),
		)
		return
	}
}

func (r *routineEnvironmentVariablesResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// routineEnvironmentVariablesReadInto refreshes model from the live API. An empty
// variable set is a valid state: the resource exists whenever List succeeds, and
// only a not-found error from the Routine marks it gone.
func routineEnvironmentVariablesReadInto(ctx context.Context, client *client.AliyunClient, model *routineEnvironmentVariablesResourceModel) error {
	routineName, env, ok := routineEnvironmentVariablesParseId(model.Id.ValueString())
	if !ok {
		return fmt.Errorf("unexpected resource ID %q, want <routine_name>:<env>", model.Id.ValueString())
	}
	vars, err := routineEnvironmentVariablesList(ctx, client, routineName, env, "")
	if err != nil {
		return err
	}
	model.EnvironmentVariables = routineEnvironmentVariablesFromAPIPreservingSecrets(vars, model.EnvironmentVariables)
	model.Count = types.Int64Value(int64(len(vars)))
	return nil
}

// routineEnvironmentVariablesFromAPIPreservingSecrets rebuilds the map from the
// API response, but keeps the previously stored value for secret_text variables
// because the List API does not return secret values in cleartext.
func routineEnvironmentVariablesFromAPIPreservingSecrets(raw map[string]interface{}, prior types.Map) types.Map {
	elemType := types.ObjectType{AttrTypes: routineEnvironmentVariablesItemAttrTypes}
	priorElems := map[string]attr.Value{}
	if !prior.IsNull() && !prior.IsUnknown() {
		priorElems = prior.Elements()
	}
	elems := make(map[string]attr.Value, len(raw))
	for key, value := range raw {
		item, ok := value.(map[string]interface{})
		if !ok {
			continue
		}
		varType := routineEnvironmentVariablesToStr(item["Type"])
		v := routineEnvironmentVariablesToStr(item["Value"])
		if strings.EqualFold(varType, "secret_text") {
			if pv, ok := priorElems[key]; ok {
				if po, ok := pv.(types.Object); ok {
					if s, ok := po.Attributes()["value"].(types.String); ok {
						v = s.ValueString()
					}
				}
			}
		}
		elems[key] = types.ObjectValueMust(routineEnvironmentVariablesItemAttrTypes, map[string]attr.Value{
			"type":  types.StringValue(varType),
			"value": types.StringValue(v),
		})
	}
	return types.MapValueMust(elemType, elems)
}

func routineEnvironmentVariablesSet(ctx context.Context, client *client.AliyunClient, routineName, env string, vars map[string]interface{}) error {
	request := map[string]interface{}{
		"Name": routineName,
		"Env":  env,
	}
	payload, err := json.Marshal(vars)
	if err != nil {
		return err
	}
	request["EnvironmentVariables"] = string(payload)

	action := "SetRoutineEnvironmentVariables"
	response, err := helper.RetryWithPolicy(ctx, 0, routineEnvironmentVariablesWritePolicy, func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "ESA", "2024-09-10", action, nil, request)
	})
	if err != nil {
		return err
	}

	if rawSetKeys, present := response["SetKeys"]; present {
		setKeys, err := routineEnvironmentVariablesStringList(rawSetKeys)
		if err != nil {
			return fmt.Errorf("%s returned invalid SetKeys: %w", action, err)
		}
		ack := make(map[string]bool, len(setKeys))
		for _, key := range setKeys {
			ack[key] = true
		}
		missing := make([]string, 0)
		for key := range vars {
			if !ack[key] {
				missing = append(missing, key)
			}
		}
		if len(missing) > 0 {
			sort.Strings(missing)
			return fmt.Errorf("%s did not acknowledge keys: %v", action, missing)
		}
		return nil
	}
	if len(vars) > 0 {
		existing, err := routineEnvironmentVariablesList(ctx, client, routineName, env, "")
		if err != nil {
			return fmt.Errorf("verifying %s: %w", action, err)
		}
		missing := make([]string, 0)
		for key := range vars {
			if _, ok := existing[key]; !ok {
				missing = append(missing, key)
			}
		}
		if len(missing) > 0 {
			sort.Strings(missing)
			return fmt.Errorf("%s did not persist keys: %v", action, missing)
		}
	}
	return nil
}

func routineEnvironmentVariablesDelete(ctx context.Context, client *client.AliyunClient, routineName, env string, keys []string) error {
	request := map[string]interface{}{
		"Name": routineName,
		"Env":  env,
	}
	payload, err := json.Marshal(keys)
	if err != nil {
		return err
	}
	request["EnvironmentVariableKeys"] = string(payload)

	action := "DeleteRoutineEnvironmentVariables"
	response, err := helper.RetryWithPolicy(ctx, 0, routineEnvironmentVariablesWritePolicy, func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "ESA", "2024-09-10", action, nil, request)
	})
	if err != nil {
		return err
	}
	if rawFailedKeys, present := response["FailedKeys"]; present {
		failed, err := routineEnvironmentVariablesStringList(rawFailedKeys)
		if err != nil {
			return fmt.Errorf("%s returned invalid FailedKeys: %w", action, err)
		}
		if len(failed) > 0 {
			return fmt.Errorf("%s failed to delete keys: %v", action, failed)
		}
	}
	if rawDeletedKeys, present := response["DeletedKeys"]; present {
		deleted, err := routineEnvironmentVariablesStringList(rawDeletedKeys)
		if err != nil {
			return fmt.Errorf("%s returned invalid DeletedKeys: %w", action, err)
		}
		ack := make(map[string]bool, len(deleted))
		for _, key := range deleted {
			ack[key] = true
		}
		missing := make([]string, 0)
		for _, key := range keys {
			if !ack[key] {
				missing = append(missing, key)
			}
		}
		if len(missing) > 0 {
			return fmt.Errorf("%s did not acknowledge deleted keys: %v", action, missing)
		}
		return nil
	}
	if len(keys) > 0 {
		existing, err := routineEnvironmentVariablesList(ctx, client, routineName, env, "")
		if err != nil {
			return fmt.Errorf("verifying %s: %w", action, err)
		}
		remaining := make([]string, 0)
		for _, key := range keys {
			if _, ok := existing[key]; ok {
				remaining = append(remaining, key)
			}
		}
		if len(remaining) > 0 {
			return fmt.Errorf("%s left keys present: %v", action, remaining)
		}
	}
	return nil
}

func routineEnvironmentVariablesList(ctx context.Context, client *client.AliyunClient, routineName, env, keyword string) (map[string]interface{}, error) {
	merged := map[string]interface{}{}
	action := "ListRoutineEnvironmentVariables"
	for page := 1; page <= routineEnvironmentVariablesMaxPages; page++ {
		request := map[string]interface{}{
			"Name":       routineName,
			"Env":        env,
			"PageNumber": page,
			"PageSize":   routineEnvironmentVariablesPageSize,
		}
		if keyword != "" {
			request["KeyWord"] = keyword
		}
		response, err := helper.RetryWithPolicy(ctx, 0, routineEnvironmentVariablesReadPolicy, func() (map[string]interface{}, error) {
			return client.RpcPostWithContext(ctx, "ESA", "2024-09-10", action, nil, request)
		})
		if err != nil {
			return nil, err
		}
		rawField, present := response["EnvironmentVariables"]
		if !present {
			return nil, fmt.Errorf("%s omitted EnvironmentVariables", action)
		}
		if rawField == nil {
			return nil, fmt.Errorf("%s returned null EnvironmentVariables", action)
		}
		raw, ok := rawField.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("%s returned EnvironmentVariables as %T, want an object", action, rawField)
		}
		pageItems := 0
		for key, value := range raw {
			if _, ok := value.(map[string]interface{}); !ok {
				return nil, fmt.Errorf("%s returned element %q as %T, want an object", action, key, value)
			}
			merged[key] = value
			pageItems++
		}
		if rawTotal, present := response["TotalCount"]; present {
			total, ok := routineEnvironmentVariablesToInt64OK(rawTotal)
			if !ok {
				return nil, fmt.Errorf("%s returned invalid TotalCount %#v", action, rawTotal)
			}
			if int64(len(merged)) > total {
				return nil, fmt.Errorf("%s returned %d merged keys, exceeding TotalCount %d", action, len(merged), total)
			}
			if int64(len(merged)) == total {
				return merged, nil
			}
			if pageItems == 0 {
				return nil, fmt.Errorf("%s returned an empty page with %d of %d keys", action, len(merged), total)
			}
		} else if pageItems == 0 {
			// Without TotalCount, only an empty page proves completion.
			return merged, nil
		}
	}
	return nil, fmt.Errorf("%s exceeded %d pages", action, routineEnvironmentVariablesMaxPages)
}

func routineEnvironmentVariablesStringList(v interface{}) ([]string, error) {
	arr, ok := v.([]interface{})
	if !ok {
		return nil, fmt.Errorf("got %T, want an array", v)
	}
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		value, ok := item.(string)
		if !ok {
			return nil, fmt.Errorf("got element %T, want a string", item)
		}
		out = append(out, value)
	}
	return out, nil
}

func routineEnvironmentVariablesToInt64OK(v interface{}) (int64, bool) {
	switch n := v.(type) {
	case int:
		return int64(n), n >= 0
	case int32:
		return int64(n), n >= 0
	case int64:
		return n, n >= 0
	case float64:
		if n < 0 || math.IsNaN(n) || math.IsInf(n, 0) || math.Trunc(n) != n || n >= 1<<63 {
			return 0, false
		}
		return int64(n), true
	case float32:
		value := float64(n)
		if value < 0 || math.IsNaN(value) || math.IsInf(value, 0) || math.Trunc(value) != value || value >= 1<<63 {
			return 0, false
		}
		return int64(n), true
	case json.Number:
		i, err := n.Int64()
		if err != nil || i < 0 {
			return 0, false
		}
		return i, true
	case string:
		i, err := strconv.ParseInt(strings.TrimSpace(n), 10, 64)
		if err != nil || i < 0 {
			return 0, false
		}
		return i, true
	}
	return 0, false
}

func routineEnvironmentVariablesParseId(id string) (string, string, bool) {
	parts := strings.SplitN(id, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	return parts[0], parts[1], true
}

func routineEnvironmentVariablesId(routineName, env string) string {
	return routineName + ":" + env
}

func routineEnvironmentVariablesToAPI(m types.Map) (map[string]interface{}, error) {
	if m.IsNull() || m.IsUnknown() {
		return nil, fmt.Errorf("environment_variables must be known before building a write request")
	}
	result := map[string]interface{}{}
	for key, value := range m.Elements() {
		if value.IsNull() || value.IsUnknown() {
			return nil, fmt.Errorf("environment_variables[%s] must be known and non-null", key)
		}
		obj, ok := value.(types.Object)
		if !ok {
			return nil, fmt.Errorf("environment_variables[%s] is %T, want an object", key, value)
		}
		attrs := obj.Attributes()
		item := make(map[string]interface{}, 2)
		for _, attributeName := range []string{"type", "value"} {
			attribute, present := attrs[attributeName]
			if !present || attribute.IsNull() || attribute.IsUnknown() {
				return nil, fmt.Errorf("environment_variables[%s].%s must be known and non-null", key, attributeName)
			}
			value, ok := attribute.(types.String)
			if !ok {
				return nil, fmt.Errorf("environment_variables[%s].%s is %T, want a string", key, attributeName, attribute)
			}
			item[strings.ToUpper(attributeName[:1])+attributeName[1:]] = value.ValueString()
		}
		result[key] = item
	}
	return result, nil
}

func routineEnvironmentVariablesFromAPI(raw map[string]interface{}) types.Map {
	elemType := types.ObjectType{AttrTypes: routineEnvironmentVariablesItemAttrTypes}
	elems := make(map[string]attr.Value, len(raw))
	for key, value := range raw {
		item, ok := value.(map[string]interface{})
		if !ok {
			continue
		}
		elems[key] = types.ObjectValueMust(routineEnvironmentVariablesItemAttrTypes, map[string]attr.Value{
			"type":  types.StringValue(routineEnvironmentVariablesToStr(item["Type"])),
			"value": types.StringValue(routineEnvironmentVariablesToStr(item["Value"])),
		})
	}
	return types.MapValueMust(elemType, elems)
}

func routineEnvironmentVariablesToStr(v interface{}) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func isRoutineEnvironmentVariablesNotFound(err error) bool {
	var sdkErr *tea.SDKError
	return stderrors.As(err, &sdkErr) && sdkErr != nil && tea.StringValue(sdkErr.Code) == "400003"
}
