package apig

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"sync/atomic"
	"time"

	"github.com/alibabacloud-go/tea/tea"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const (
	gatewayFeatureTypeName = "alicloud_apig_gateway_feature"
	// gatewayFeatureDefaultTimeout is the fallback for every operation when the
	// user leaves the corresponding timeouts block unset.
	gatewayFeatureDefaultTimeout = 5 * time.Minute
	// gatewayFeatureLogConfigName is owned by alicloud_apig_gateway.log_config;
	// managing it here as well would double-write the same server-side value.
	gatewayFeatureLogConfigName = "log-config"
)

var gatewayFeaturePollInterval = 3 * time.Second

var (
	_ resource.Resource                = &gatewayFeatureResource{}
	_ resource.ResourceWithImportState = &gatewayFeatureResource{}
)

func NewGatewayFeatureResource() resource.Resource {
	return &gatewayFeatureResource{}
}

type gatewayFeatureResource struct {
	fwadapt.ResourceBase
}

type gatewayFeatureResourceModel struct {
	Timeouts    timeouts.Value `tfsdk:"timeouts"`
	Id          types.String   `tfsdk:"id"`
	GatewayId   types.String   `tfsdk:"gateway_id"`
	FeatureName types.String   `tfsdk:"feature_name"`
	Value       types.String   `tfsdk:"value"`
}

func (r *gatewayFeatureResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = gatewayFeatureTypeName
}

func (r *gatewayFeatureResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a gateway feature of an API Gateway (APIG) instance.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Read:   true,
				Update: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the gateway feature, in the format `<gateway_id>:<feature_name>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"gateway_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the gateway. Changing it forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"feature_name": schema.StringAttribute{
				Required: true,
				Description: "The name of the gateway feature, as returned by `ListGatewayFeatures` (for example `enable-gzip`). " +
					"`log-config` is managed by the `log_config` setting of `alicloud_apig_gateway` and cannot be managed here. " +
					"Changing it forces a new resource.",
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
					stringvalidator.NoneOf(gatewayFeatureLogConfigName),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"value": schema.StringAttribute{
				Required: true,
				Description: "The configuration value of the feature, passed through to `UpdateGatewayFeature` verbatim. " +
					"JSON values are compared semantically so that formatting differences do not produce a diff.",
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					gatewayFeatureValuePlanModifier{},
				},
			},
		},
	}
}

func (r *gatewayFeatureResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan gatewayFeatureResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, gatewayFeatureDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	svc := NewService(r.Meta())

	gatewayId := plan.GatewayId.ValueString()
	featureName := plan.FeatureName.ValueString()
	id := gatewayFeatureId(gatewayId, featureName)

	item, err := svc.GetApigGatewayFeatureItemWithDeadline(gatewayId, featureName, deadline)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling ListGatewayFeatures", gatewayFeatureTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, fmt.Sprintf("/v1/gateways/%s/gateway-features", gatewayId), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if item == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: the feature is not published by the gateway", gatewayFeatureTypeName),
			fmt.Sprintf("ListGatewayFeatures does not return the gateway feature %s of gateway %s; check the feature name.", featureName, gatewayId),
		)
		return
	}
	if diags := gatewayFeatureDeletable(item, gatewayId, featureName); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}

	if err := svc.UpdateApigGatewayFeatureWithDeadline(gatewayId, featureName, plan.Value.ValueString(), deadline); err != nil {
		if gatewayFeatureUpdateErrorIsUncertain(err) {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling UpdateGatewayFeature", gatewayFeatureTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, fmt.Sprintf("/v1/gateways/%s/gateway-features/%s", gatewayId, featureName), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	item, err = waitGatewayFeatureValue(opCtx, svc, gatewayId, featureName, plan.Value.ValueString(), deadline)
	if err != nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for the feature value to converge", gatewayFeatureTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, fmt.Sprintf("/v1/gateways/%s/gateway-features", gatewayId), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	remoteValue, valueErr := gatewayFeatureValueFromItem(item)
	if valueErr != nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading the converged feature value", gatewayFeatureTypeName),
			fmt.Sprintf("Gateway %s feature %s: %v", gatewayId, featureName, valueErr),
		)
		return
	}

	model := gatewayFeatureState(gatewayId, featureName, id, remoteValue, plan.Value)
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *gatewayFeatureResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state gatewayFeatureResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, featureName, err := parseGatewayFeatureId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: parsing the resource ID", gatewayFeatureTypeName), err.Error())
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, gatewayFeatureDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	deadline := time.Now().Add(operationTimeout)

	item, err := NewService(r.Meta()).GetApigGatewayFeatureItemWithDeadline(gatewayId, featureName, deadline)
	if err != nil {
		if gatewayFeatureIsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListGatewayFeatures", gatewayFeatureTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), fmt.Sprintf("/v1/gateways/%s/gateway-features", gatewayId), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if item == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	if gatewayFeatureItemUndetermined(item) {
		if !state.Value.IsNull() && !state.Value.IsUnknown() && state.Value.ValueString() != "" {
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the server does not report a determinate feature value", gatewayFeatureTypeName),
			fmt.Sprintf("Gateway %s feature %s: the server reports the feature value as Undetermined and no prior value is recorded. The resource state is kept unchanged.", gatewayId, featureName),
		)
		return
	}

	remoteValue, valueErr := gatewayFeatureValueFromItem(item)
	if valueErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the server does not report a determinate feature value", gatewayFeatureTypeName),
			fmt.Sprintf("Gateway %s feature %s: %v. The resource state is kept unchanged.", gatewayId, featureName, valueErr),
		)
		return
	}

	model := gatewayFeatureState(gatewayId, featureName, state.Id.ValueString(), remoteValue, state.Value)
	model.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *gatewayFeatureResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan gatewayFeatureResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, gatewayFeatureDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	svc := NewService(r.Meta())

	gatewayId := plan.GatewayId.ValueString()
	featureName := plan.FeatureName.ValueString()
	id := gatewayFeatureId(gatewayId, featureName)

	if err := svc.UpdateApigGatewayFeatureWithDeadline(gatewayId, featureName, plan.Value.ValueString(), deadline); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateGatewayFeature", gatewayFeatureTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, fmt.Sprintf("/v1/gateways/%s/gateway-features/%s", gatewayId, featureName), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	item, err := waitGatewayFeatureValue(opCtx, svc, gatewayId, featureName, plan.Value.ValueString(), deadline)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: waiting for the feature value to converge", gatewayFeatureTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, fmt.Sprintf("/v1/gateways/%s/gateway-features", gatewayId), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	remoteValue, valueErr := gatewayFeatureValueFromItem(item)
	if valueErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading the converged feature value", gatewayFeatureTypeName),
			fmt.Sprintf("Gateway %s feature %s: %v", gatewayId, featureName, valueErr),
		)
		return
	}

	model := gatewayFeatureState(gatewayId, featureName, id, remoteValue, plan.Value)
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *gatewayFeatureResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state gatewayFeatureResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, featureName, err := parseGatewayFeatureId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s: parsing the resource ID", gatewayFeatureTypeName), err.Error())
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, gatewayFeatureDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	svc := NewService(r.Meta())

	item, err := svc.GetApigGatewayFeatureItemWithDeadline(gatewayId, featureName, deadline)
	if err != nil {
		if gatewayFeatureIsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling ListGatewayFeatures", gatewayFeatureTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), fmt.Sprintf("/v1/gateways/%s/gateway-features", gatewayId), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if item == nil {
		return
	}

	definition, _ := item["definition"].(map[string]interface{})
	if readOnly, _ := definition["readOnly"].(bool); readOnly {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: the feature is read-only", gatewayFeatureTypeName),
			fmt.Sprintf("The gateway feature %s of gateway %s is marked readOnly by the server and cannot be reset by this resource.", featureName, gatewayId),
		)
		return
	}
	defaultValue, ok := definition["defaultValue"].(string)
	if !ok {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: the server publishes no default value", gatewayFeatureTypeName),
			fmt.Sprintf("ListGatewayFeatures does not return a defaultValue for the gateway feature %s of gateway %s, so the previous configuration cannot be restored by this resource.", featureName, gatewayId),
		)
		return
	}

	if err := svc.UpdateApigGatewayFeatureWithDeadline(gatewayId, featureName, defaultValue, deadline); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: restoring the default value", gatewayFeatureTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), fmt.Sprintf("/v1/gateways/%s/gateway-features/%s", gatewayId, featureName), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if _, err := waitGatewayFeatureValue(opCtx, svc, gatewayId, featureName, defaultValue, deadline); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: verifying the restored default value", gatewayFeatureTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), fmt.Sprintf("/v1/gateways/%s/gateway-features", gatewayId), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
}

func (r *gatewayFeatureResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	gatewayId, featureName, err := parseGatewayFeatureId(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Importing %s: parsing the import ID", gatewayFeatureTypeName), err.Error())
		return
	}
	if featureName == gatewayFeatureLogConfigName {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: the feature is managed elsewhere", gatewayFeatureTypeName),
			"The `log-config` feature is managed by the `log_config` setting of `alicloud_apig_gateway` and cannot be imported into this resource.",
		)
		return
	}
	deadline := time.Now().Add(gatewayFeatureDefaultTimeout)
	item, err := NewService(r.Meta()).GetApigGatewayFeatureItemWithDeadline(gatewayId, featureName, deadline)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: calling ListGatewayFeatures", gatewayFeatureTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, gatewayFeatureId(gatewayId, featureName), fmt.Sprintf("/v1/gateways/%s/gateway-features", gatewayId), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if item == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: the feature is not published by the gateway", gatewayFeatureTypeName),
			fmt.Sprintf("ListGatewayFeatures does not return the gateway feature %s of gateway %s.", featureName, gatewayId),
		)
		return
	}
	if diags := gatewayFeatureDeletable(item, gatewayId, featureName); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	if _, valueErr := gatewayFeatureValueFromItem(item); valueErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: the server does not report a determinate feature value", gatewayFeatureTypeName),
			fmt.Sprintf("Gateway %s feature %s: %v.", gatewayId, featureName, valueErr),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(gatewayFeatureId(gatewayId, featureName)))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("gateway_id"), types.StringValue(gatewayId))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("feature_name"), types.StringValue(featureName))...)
}

// gatewayFeatureDeletable rejects a feature that this resource could not
// restore to its default, so it is not adopted and then left undeletable.
func gatewayFeatureDeletable(item map[string]interface{}, gatewayId, featureName string) diag.Diagnostics {
	var diags diag.Diagnostics
	definition, _ := item["definition"].(map[string]interface{})
	if readOnly, _ := definition["readOnly"].(bool); readOnly {
		diags.AddError(
			fmt.Sprintf("Managing %s: the feature is read-only", gatewayFeatureTypeName),
			fmt.Sprintf("The gateway feature %s of gateway %s is marked readOnly by the server and cannot be reset on destroy.", featureName, gatewayId),
		)
		return diags
	}
	if _, ok := definition["defaultValue"].(string); !ok {
		diags.AddError(
			fmt.Sprintf("Managing %s: the server publishes no default value", gatewayFeatureTypeName),
			fmt.Sprintf("ListGatewayFeatures does not return a defaultValue for the gateway feature %s of gateway %s, so the resource could not restore the previous value on destroy.", featureName, gatewayId),
		)
	}
	return diags
}

// waitGatewayFeatureValue polls the feature list until the feature carries the
// expected value. UpdateGatewayFeature is applied asynchronously and the list
// endpoint is eventually consistent, so a single read-back can return the
// previous value and either fail the apply or hide the write. While a write is
// still propagating the server may answer valueState "Undetermined" and omit
// the value; that state is treated as pending until the deadline. When the
// wait stops after the last poll still reported Undetermined, the error names
// that persistent state instead of a bare timeout.
func waitGatewayFeatureValue(ctx context.Context, svc *Service, gatewayId, featureName, expected string, deadline time.Time) (map[string]interface{}, error) {
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return nil, fmt.Errorf("timed out waiting for gateway %s feature %s", gatewayId, featureName)
	}
	var lastUndetermined atomic.Bool
	stateConf := helper.BuildStateConf([]string{"pending", "undetermined"}, []string{"converged"}, remaining, gatewayFeaturePollInterval, func() (interface{}, string, error) {
		item, err := svc.GetApigGatewayFeatureItemWithDeadline(gatewayId, featureName, deadline)
		if err != nil {
			return nil, "", err
		}
		if item == nil {
			lastUndetermined.Store(false)
			return nil, "pending", nil
		}
		if gatewayFeatureItemUndetermined(item) {
			lastUndetermined.Store(true)
			return item, "undetermined", nil
		}
		lastUndetermined.Store(false)
		value, valueErr := gatewayFeatureValueFromItem(item)
		if valueErr != nil {
			return nil, "", fmt.Errorf("gateway %s feature %s: %w", gatewayId, featureName, valueErr)
		}
		if gatewayFeatureValueEqual(value, expected) {
			return item, "converged", nil
		}
		return item, "pending", nil
	})
	object, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		var timeoutErr *retry.TimeoutError
		if (errors.As(err, &timeoutErr) && timeoutErr.LastState == "undetermined") || lastUndetermined.Load() {
			return nil, fmt.Errorf("waiting for gateway %s feature %s to become %q: the server kept reporting the feature value as Undetermined until the wait timed out: %w", gatewayId, featureName, expected, err)
		}
		return nil, fmt.Errorf("waiting for gateway %s feature %s to become %q: %w", gatewayId, featureName, expected, err)
	}
	item, _ := object.(map[string]interface{})
	return item, nil
}

func gatewayFeatureItemUndetermined(item map[string]interface{}) bool {
	valueState, _ := item["valueState"].(string)
	return strings.EqualFold(valueState, "Undetermined")
}

// gatewayFeatureValueFromItem returns the feature value when the server
// reports a determinate string. ListGatewayFeatures answers valueState
// "Undetermined" and omits the value while a write is still propagating;
// projecting that answer as an empty string would clear the Required value in
// state. Callers that can absorb the propagation window (the convergence wait
// and Read with a known prior value) handle the Undetermined state before
// calling this determinate projection.
func gatewayFeatureValueFromItem(item map[string]interface{}) (string, error) {
	if gatewayFeatureItemUndetermined(item) {
		valueState, _ := item["valueState"].(string)
		return "", fmt.Errorf("the server reports the feature value as %q", valueState)
	}
	rawValue, hasValue := item["value"]
	if !hasValue || rawValue == nil {
		return "", fmt.Errorf("the server does not report the feature value")
	}
	value, ok := rawValue.(string)
	if !ok {
		return "", fmt.Errorf("the server reports the feature value as %T instead of a string", rawValue)
	}
	return value, nil
}

// gatewayFeatureUpdateErrorIsUncertain reports whether a failed
// UpdateGatewayFeature call may still have written the value remotely. An
// explicit 4xx rejection leaves the feature untouched, so the planned id is
// not saved; a 5xx, transport or timeout failure is indeterminate, so the id
// is kept to leave the feature observable and restorable on destroy.
func gatewayFeatureUpdateErrorIsUncertain(err error) bool {
	if err == nil {
		return false
	}
	if e, ok := err.(*errs.ComplexError); ok {
		return gatewayFeatureUpdateErrorIsUncertain(e.Cause)
	}
	if e, ok := err.(*tea.SDKError); ok {
		status := tea.IntValue(e.StatusCode)
		return status < 400 || status >= 500
	}
	if e, ok := err.(interface{ HttpStatus() int }); ok {
		status := e.HttpStatus()
		return status < 400 || status >= 500
	}
	return true
}

// gatewayFeatureState maps the observed value to the resource model. A
// configured value that is JSON-equivalent to the server value is kept
// verbatim, so formatting-only differences do not produce a permanent diff.
func gatewayFeatureState(gatewayId, featureName, id, remoteValue string, priorValue types.String) gatewayFeatureResourceModel {
	value := remoteValue
	if !priorValue.IsNull() && !priorValue.IsUnknown() && gatewayFeatureValueEqual(priorValue.ValueString(), remoteValue) {
		value = priorValue.ValueString()
	}
	return gatewayFeatureResourceModel{
		Id:          types.StringValue(id),
		GatewayId:   types.StringValue(gatewayId),
		FeatureName: types.StringValue(featureName),
		Value:       types.StringValue(value),
	}
}

func gatewayFeatureId(gatewayId, featureName string) string {
	return fmt.Sprintf("%s:%s", gatewayId, featureName)
}

func parseGatewayFeatureId(id string) (string, string, error) {
	parts := strings.SplitN(id, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("expected the resource ID in the format <gateway_id>:<feature_name>, got %q", id)
	}
	return parts[0], parts[1], nil
}

// gatewayFeatureValueEqual compares two feature values. Only structured JSON
// documents are compared semantically, so a reordered object or reformatted
// whitespace does not produce a diff; every other value, including a bare JSON
// scalar, is compared literally, so a deliberately changed literal such as
// "1.1" to "1.10" is never hidden by plan suppression.
func gatewayFeatureValueEqual(left, right string) bool {
	if left == right {
		return true
	}
	var leftValue, rightValue interface{}
	if err := gatewayFeatureDecodeJSON(left, &leftValue); err != nil {
		return false
	}
	if err := gatewayFeatureDecodeJSON(right, &rightValue); err != nil {
		return false
	}
	if !gatewayFeatureJSONStructured(leftValue) || !gatewayFeatureJSONStructured(rightValue) {
		return false
	}
	return gatewayFeatureJSONEqual(leftValue, rightValue)
}

func gatewayFeatureJSONStructured(value interface{}) bool {
	switch value.(type) {
	case map[string]interface{}, []interface{}:
		return true
	}
	return false
}

func gatewayFeatureDecodeJSON(value string, out *interface{}) error {
	decoder := json.NewDecoder(strings.NewReader(value))
	decoder.UseNumber()
	if err := decoder.Decode(out); err != nil {
		return err
	}
	var trailing interface{}
	if err := decoder.Decode(&trailing); err != io.EOF {
		return fmt.Errorf("value contains multiple JSON documents")
	}
	return nil
}

func gatewayFeatureJSONEqual(left, right interface{}) bool {
	switch leftValue := left.(type) {
	case map[string]interface{}:
		rightValue, ok := right.(map[string]interface{})
		if !ok || len(leftValue) != len(rightValue) {
			return false
		}
		for key, value := range leftValue {
			other, ok := rightValue[key]
			if !ok || !gatewayFeatureJSONEqual(value, other) {
				return false
			}
		}
		return true
	case []interface{}:
		rightValue, ok := right.([]interface{})
		if !ok || len(leftValue) != len(rightValue) {
			return false
		}
		for index := range leftValue {
			if !gatewayFeatureJSONEqual(leftValue[index], rightValue[index]) {
				return false
			}
		}
		return true
	case json.Number:
		rightValue, ok := right.(json.Number)
		if !ok {
			return false
		}
		return string(leftValue) == string(rightValue)
	default:
		return reflect.DeepEqual(left, right)
	}
}

// gatewayFeatureIsNotFound accepts only an explicit gateway deletion verdict.
// errs.NotFoundError also matches arbitrary messages containing "NotFound" and
// errs.IsExpectedErrors prefix-matches the code, so a plain Conflict or a
// message that merely mentions NotFound must not remove the resource from state.
func gatewayFeatureIsNotFound(err error) bool {
	if err == nil {
		return false
	}
	if e, ok := err.(*errs.ComplexError); ok {
		if e.Err != nil && strings.HasPrefix(e.Err.Error(), errs.ResourceNotfound) {
			return true
		}
		return gatewayFeatureIsNotFound(e.Cause)
	}
	if e, ok := err.(*tea.SDKError); ok {
		code := tea.StringValue(e.Code)
		return tea.IntValue(e.StatusCode) == http.StatusNotFound ||
			code == "NotFound.GatewayNotFound" || code == "Conflict.GatewayIsDeleted"
	}
	if e, ok := err.(*errs.ProviderError); ok {
		code := e.ErrorCode()
		return code == errs.InstanceNotFound || code == errs.RamInstanceNotFound || code == errs.NotFound
	}
	if e, ok := err.(interface{ HttpStatus() int }); ok {
		return e.HttpStatus() == http.StatusNotFound
	}
	return false
}

// gatewayFeatureValuePlanModifier keeps the prior value when the configuration
// and the state are JSON-equivalent, so a reformatted JSON value does not
// produce a permanent diff after import or a server-side re-encoding.
type gatewayFeatureValuePlanModifier struct{}

func (m gatewayFeatureValuePlanModifier) Description(ctx context.Context) string {
	return "Keeps the prior value when the planned and prior JSON values are equivalent."
}

func (m gatewayFeatureValuePlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m gatewayFeatureValuePlanModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.StateValue.IsNull() || req.StateValue.IsUnknown() {
		return
	}
	if req.PlanValue.IsNull() || req.PlanValue.IsUnknown() || req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if gatewayFeatureValueEqual(req.StateValue.ValueString(), req.PlanValue.ValueString()) {
		resp.PlanValue = req.StateValue
	}
}
