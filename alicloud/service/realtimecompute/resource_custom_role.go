package realtimecompute

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const (
	customRoleTypeName = "alicloud_realtime_compute_custom_role"
	customRoleTimeout  = 5 * time.Minute
)

var (
	_ resource.Resource                = &customRoleResource{}
	_ resource.ResourceWithImportState = &customRoleResource{}
)

func NewCustomRoleResource() resource.Resource {
	return &customRoleResource{}
}

type customRoleResource struct {
	fwadapt.ResourceBase
}

type customRoleResourceModel struct {
	ResourceId      types.String `tfsdk:"workspace"`
	Namespace       types.String `tfsdk:"namespace"`
	RoleName        types.String `tfsdk:"custom_role_name"`
	Description     types.String `tfsdk:"description"`
	PolicyIds       types.Set    `tfsdk:"policy_ids"`
	DeniedPolicyIds types.Set    `tfsdk:"denied_policy_ids"`
	Id              types.String `tfsdk:"id"`
	RoleId          types.String `tfsdk:"custom_role_id"`
}

func (r *customRoleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = customRoleTypeName
}

func (r *customRoleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Realtime Compute Custom Role resource.",
		Attributes: map[string]schema.Attribute{
			"workspace": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The workspace ID.",
			},
			"namespace": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The name of the namespace.",
			},
			"custom_role_name": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The name of the custom role.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "The description of the custom role.",
			},
			"policy_ids": schema.SetAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "The list of IDs of the policies that are directly granted to the role.",
			},
			"denied_policy_ids": schema.SetAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "The list of IDs of the policies that are directly denied to the role.",
			},
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The resource ID in terraform of Custom Role. It formats as `<resource_id>:<namespace>:<role_id>`.",
			},
			"custom_role_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the custom role.",
			},
		},
	}
}

func (r *customRoleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan customRoleResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resourceId := plan.ResourceId.ValueString()
	namespace := plan.Namespace.ValueString()

	policyIds, diags := customRoleSetToStrings(ctx, plan.PolicyIds)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if len(policyIds) < 1 {
		resp.Diagnostics.AddAttributeError(path.Root("policy_ids"),
			fmt.Sprintf("Invalid %s", customRoleTypeName),
			"policy_ids is required and must contain at least one element.")
		return
	}

	request := map[string]interface{}{
		"roleName":  plan.RoleName.ValueString(),
		"policyIds": policyIds,
	}

	if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
		request["description"] = plan.Description.ValueString()
	}

	if !plan.DeniedPolicyIds.IsNull() && !plan.DeniedPolicyIds.IsUnknown() {
		deniedPolicyIds, d := customRoleSetToStrings(ctx, plan.DeniedPolicyIds)
		resp.Diagnostics.Append(d...)
		if resp.Diagnostics.HasError() {
			return
		}
		request["deniedPolicyIds"] = deniedPolicyIds
	}

	action := fmt.Sprintf("/gateway/v2/namespaces/%s/rbac/custom-role/full", namespace)
	header := map[string]*string{"workspace": helper.StringPointer(resourceId)}
	query := map[string]*string{}

	var response map[string]interface{}
	var err error
	wait := helper.IncrementalWait(5*time.Second, 3*time.Second)
	err = retry.RetryContext(ctx, customRoleTimeout, func() *retry.RetryError {
		response, err = r.Meta().RoaPost("ververica", "2022-07-18", action, query, header, request, true)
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
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", customRoleTypeName, action),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, customRoleTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	if fmt.Sprint(response["success"]) == "false" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", customRoleTypeName, action),
			fmt.Sprintf("The %s response reported a business failure: %v", action, response),
		)
		return
	}

	roleIdRaw, pathErr := jsonpath.Get("$.data.roleId", response)
	if pathErr != nil || roleIdRaw == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading roleId", customRoleTypeName),
			fmt.Sprintf("The %s response did not contain a usable roleId: %v", action, response),
		)
		return
	}

	id := fmt.Sprintf("%v:%v:%v", resourceId, namespace, roleIdRaw)

	realtimeComputeServiceV2 := Service{r.Meta()}
	object, err := realtimeComputeServiceV2.DescribeRealtimeComputeCustomRole(id)
	if err != nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: calling DescribeCustomRole", customRoleTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DescribeCustomRole", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	state, stateDiags := customRoleState(object, id)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *customRoleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state customRoleResourceModel
	realtimeComputeServiceV2 := Service{r.Meta()}

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		return
	}

	object, err := realtimeComputeServiceV2.DescribeRealtimeComputeCustomRole(id)
	if err != nil {
		if errs.NotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeCustomRole", customRoleTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DescribeCustomRole", errs.AlibabaCloudSdkGoERROR).Error(),
		)

		return
	}

	if object == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	state, diags := customRoleState(object, id)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *customRoleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state customRoleResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	parts := strings.Split(id, ":")
	if len(parts) != 3 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: invalid ID", customRoleTypeName),
			fmt.Sprintf("Expected an ID of the form <resource_id>:<namespace>:<role_id>, got %q.", id),
		)
		return
	}

	action := fmt.Sprintf("/gateway/v2/namespaces/%s/rbac/custom-role/%s/full", parts[1], parts[2])
	header := map[string]*string{"workspace": helper.StringPointer(parts[0])}
	query := map[string]*string{}
	request := map[string]interface{}{}
	update := false

	if !plan.Description.Equal(state.Description) {
		update = true
		request["description"] = plan.Description.ValueString()
	}

	if !plan.PolicyIds.Equal(state.PolicyIds) {
		update = true
		policyIds, diags := customRoleSetToStrings(ctx, plan.PolicyIds)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		if len(policyIds) < 1 {
			resp.Diagnostics.AddAttributeError(path.Root("policy_ids"),
				fmt.Sprintf("Invalid %s", customRoleTypeName),
				"policy_ids is required and must contain at least one element.")
			return
		}
		request["policyIds"] = policyIds
	}

	if !plan.DeniedPolicyIds.Equal(state.DeniedPolicyIds) {
		update = true
		deniedPolicyIds, diags := customRoleSetToStrings(ctx, plan.DeniedPolicyIds)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		if deniedPolicyIds == nil {
			deniedPolicyIds = []string{}
		}
		request["deniedPolicyIds"] = deniedPolicyIds
	}

	if update {
		var response map[string]interface{}
		var err error
		wait := helper.IncrementalWait(5*time.Second, 3*time.Second)
		err = retry.RetryContext(ctx, customRoleTimeout, func() *retry.RetryError {
			response, err = r.Meta().RoaPut("ververica", "2022-07-18", action, query, header, request, true)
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
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling %s", customRoleTypeName, action),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}

		if fmt.Sprint(response["success"]) == "false" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling %s", customRoleTypeName, action),
				fmt.Sprintf("The %s response reported a business failure: %v", action, response),
			)
			return
		}
	}

	realtimeComputeServiceV2 := Service{r.Meta()}
	object, err := realtimeComputeServiceV2.DescribeRealtimeComputeCustomRole(id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update: calling DescribeCustomRole", customRoleTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DescribeCustomRole", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model, stateDiags := customRoleState(object, id)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *customRoleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state customRoleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	parts := strings.Split(id, ":")
	if len(parts) != 3 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: invalid ID", customRoleTypeName),
			fmt.Sprintf("Expected an ID of the form <resource_id>:<namespace>:<role_id>, got %q.", id),
		)
		return
	}

	action := fmt.Sprintf("/gateway/v2/namespaces/%s/rbac/custom-role/%s", parts[1], parts[2])
	header := map[string]*string{"workspace": helper.StringPointer(parts[0])}
	query := map[string]*string{}

	var response map[string]interface{}
	var err error
	wait := helper.IncrementalWait(5*time.Second, 3*time.Second)
	err = retry.RetryContext(ctx, customRoleTimeout, func() *retry.RetryError {
		response, err = r.Meta().RoaDelete("ververica", "2022-07-18", action, query, header, nil, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, nil)

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"990301"}) || errs.NotFoundError(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling %s", customRoleTypeName, action),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	if response != nil && fmt.Sprint(response["success"]) == "false" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling %s", customRoleTypeName, action),
			fmt.Sprintf("The %s response reported a business failure: %v", action, response),
		)
		return
	}
}

func (r *customRoleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func customRoleState(object map[string]interface{}, id string) (customRoleResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	model := customRoleResourceModel{
		Id:          types.StringValue(id),
		RoleId:      customRoleStringValue(object["roleId"]),
		RoleName:    customRoleStringValue(object["roleName"]),
		Description: customRoleStringValue(object["description"]),
	}

	if parts := strings.Split(id, ":"); len(parts) == 3 {
		model.ResourceId = types.StringValue(parts[0])
		model.Namespace = types.StringValue(parts[1])
	}

	// policies from DescribeCustomRole is the effective view: it contains both
	// directly assigned items (source == "DIRECT") and sub-policy expanded items
	// (source == "SUB_POLICY"). policy_ids only tracks the directly assigned ones.
	directPolicyIds := make([]string, 0)
	policyItems := make([]attr.Value, 0)
	if rawList, ok := object["policies"].([]interface{}); ok {
		for _, raw := range rawList {
			child, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			source := convert.Interface2String(child["source"])
			if source == "DIRECT" {
				directPolicyIds = append(directPolicyIds, convert.Interface2String(child["policyId"]))
			}
		}
	}

	policyIdsSet, policyIdsDiags := customRoleStringSetValue(directPolicyIds)
	diags.Append(policyIdsDiags...)
	model.PolicyIds = policyIdsSet

	deniedPolicyIds := make([]string, 0)
	deniedItems := make([]attr.Value, 0)
	if rawList, ok := object["deniedPolicies"].([]interface{}); ok {
		for _, raw := range rawList {
			child, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}

			deniedPolicyIds = append(deniedPolicyIds, convert.Interface2String(child["policyId"]))
		}
	}

	deniedIdsSet, deniedIdsDiags := customRoleStringSetValue(deniedPolicyIds)
	diags.Append(deniedIdsDiags...)
	model.DeniedPolicyIds = deniedIdsSet

	return model, diags
}

func customRoleSetToStrings(ctx context.Context, set types.Set) ([]string, diag.Diagnostics) {
	if set.IsNull() || set.IsUnknown() {
		return nil, nil
	}

	var out []string
	diags := set.ElementsAs(ctx, &out, false)

	return out, diags
}

func customRoleStringSetValue(raw []string) (types.Set, diag.Diagnostics) {
	items := make([]attr.Value, 0, len(raw))
	for _, s := range raw {
		items = append(items, types.StringValue(s))
	}
	return types.SetValue(types.StringType, items)
}

func customRoleInt64Value(raw interface{}) types.Int64 {
	switch v := raw.(type) {
	case float64:
		return types.Int64Value(int64(v))
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return types.Int64Value(n)
		}
	case int:
		return types.Int64Value(int64(v))
	case int64:
		return types.Int64Value(v)
	case string:
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return types.Int64Value(n)
		}
	}

	return types.Int64Null()
}

func customRoleStringValue(raw interface{}) types.String {
	if s, ok := raw.(string); ok && s != "" {
		return types.StringValue(s)
	}
	return types.StringNull()
}
