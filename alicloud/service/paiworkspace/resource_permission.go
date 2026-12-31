package paiworkspace

import (
	"context"
	stderrors "errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	permissionTypeName    = "alicloud_pai_workspace_permission"
	permissionProductCode = "AIWorkSpace"
	permissionAPIVersion  = "2021-02-04"
	permissionReadTimeout = 3 * time.Minute
)

// permissionWorkspaceAbsentCode is the only structured GetWorkspace business
// code that proves the workspace is gone ("Workspace not exists"). Other codes
// and transport errors are not absence evidence.
const permissionWorkspaceAbsentCode = "100400027"

// permissionWorkspaceDeniedCode is returned by GetPermission for permission
// denials and for workspace membership failures; it never proves absence.
const permissionWorkspaceDeniedCode = "100700008"

var (
	_ resource.Resource                = &permissionResource{}
	_ resource.ResourceWithImportState = &permissionResource{}
)

func NewPermissionResource() resource.Resource {
	return &permissionResource{}
}

// permissionResource reads one permission of a PAI workspace. The AIWorkSpace
// API exposes only GetPermission and ListPermissions, so the resource owns no
// cloud object: Create, Read and Import fetch the permission rules through
// GetPermission by code, and Delete removes the resource from Terraform state
// only.
type permissionResource struct {
	fwadapt.ResourceBase
}

type permissionResourceModel struct {
	Id                              types.String `tfsdk:"id"`
	WorkspaceId                     types.String `tfsdk:"workspace_id"`
	PermissionCode                  types.String `tfsdk:"permission_code"`
	PermissionRuleAccessibilities   types.List   `tfsdk:"permission_rule_accessibilities"`
	PermissionRuleEntityAccessTypes types.List   `tfsdk:"permission_rule_entity_access_types"`
}

type permissionRule struct {
	accessibility    string
	entityAccessType string
}

func (r *permissionResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = permissionTypeName
}

func (r *permissionResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a PAI Workspace Permission resource. The resource is a read-only view of one permission of a workspace and does not create any cloud object.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the resource, in the format `<workspace_id>:<permission_code>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"workspace_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the PAI workspace. Changing this forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"permission_code": schema.StringAttribute{
				Required:    true,
				Description: "The region-unique code of the permission, for example `PaiDLC:ListJobs`. Changing this forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"permission_rule_accessibilities": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "The `Accessibility` values of the permission rules, in the same order as `permission_rule_entity_access_types`.",
			},
			"permission_rule_entity_access_types": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "The `EntityAccessType` values of the permission rules, in the same order as `permission_rule_accessibilities`.",
			},
		},
	}
}

func (r *permissionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan permissionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceId := plan.WorkspaceId.ValueString()
	permissionCode := plan.PermissionCode.ValueString()
	if err := validatePathSegment("workspace_id", workspaceId, false); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("workspace_id"), "Invalid workspace_id", err.Error())
		return
	}
	if err := validatePathSegment("permission_code", permissionCode, true); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("permission_code"), "Invalid permission_code", err.Error())
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, permissionReadTimeout)
	defer cancel()
	rules, found, err := getPermission(opCtx, r.Meta(), workspaceId, permissionCode)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling GetPermission", permissionTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, workspaceId+":"+permissionCode, "GetPermission", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if !found {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: permission or workspace not found", permissionTypeName),
			fmt.Sprintf("Permission code %q was not found in workspace %q", permissionCode, workspaceId),
		)
		return
	}

	next, diags := permissionModelFromRules(ctx, workspaceId, permissionCode, rules)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *permissionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state permissionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceId := state.WorkspaceId.ValueString()
	permissionCode := state.PermissionCode.ValueString()
	if workspaceId == "" || permissionCode == "" {
		var err error
		workspaceId, permissionCode, err = splitPermissionId(state.Id.ValueString())
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid resource ID", permissionTypeName),
				err.Error(),
			)
			return
		}
	}

	opCtx, cancel := context.WithTimeout(ctx, permissionReadTimeout)
	defer cancel()
	rules, found, err := getPermission(opCtx, r.Meta(), workspaceId, permissionCode)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetPermission", permissionTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, workspaceId+":"+permissionCode, "GetPermission", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}

	next, diags := permissionModelFromRules(ctx, workspaceId, permissionCode, rules)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *permissionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Both configurable attributes force replacement, so an in-place update
	// cannot be planned. The method is required by the resource.Resource
	// interface.
}

func (r *permissionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning(
		fmt.Sprintf("Deleting %s", permissionTypeName),
		"The PAI Workspace Permission API is read-only, so this resource is removed from Terraform state only. No permission or other cloud object is deleted.",
	)
}

func (r *permissionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	workspaceId, permissionCode, err := splitPermissionId(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: invalid import ID", permissionTypeName),
			err.Error(),
		)
		return
	}

	// Import addresses one permission code directly through GetPermission.
	// Permission codes are catalog entries that may contain a colon, and the
	// collection list is caller-scoped with no documented paging controls, so it
	// is not used as the import existence check.
	opCtx, cancel := context.WithTimeout(ctx, permissionReadTimeout)
	defer cancel()
	rules, found, err := getPermission(opCtx, r.Meta(), workspaceId, permissionCode)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: calling GetPermission", permissionTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, req.ID, "GetPermission", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if !found {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: permission not found", permissionTypeName),
			fmt.Sprintf("Permission code %q was not found by GetPermission in workspace %q", permissionCode, workspaceId),
		)
		return
	}

	next, diags := permissionModelFromRules(ctx, workspaceId, permissionCode, rules)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), next.Id)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("workspace_id"), next.WorkspaceId)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("permission_code"), next.PermissionCode)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("permission_rule_accessibilities"), next.PermissionRuleAccessibilities)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("permission_rule_entity_access_types"), next.PermissionRuleEntityAccessTypes)...)
}

// splitPermissionId parses the workspace_id:permission_code identity. The split
// is limited to two parts because permission_code itself contains a colon, for
// example PaiDLC:ListJobs.
func splitPermissionId(id string) (string, string, error) {
	parts := strings.SplitN(id, ":", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("expected an import ID in the form <workspace_id>:<permission_code>, got %q", id)
	}
	workspaceId := parts[0]
	permissionCode := parts[1]
	if err := validatePathSegment("workspace_id", workspaceId, false); err != nil {
		return "", "", err
	}
	if err := validatePathSegment("permission_code", permissionCode, true); err != nil {
		return "", "", err
	}
	return workspaceId, permissionCode, nil
}

// validatePathSegment rejects values that cannot be represented in the
// compound ID. workspace_id may not contain a colon because it is the divider
// of <workspace_id>:<permission_code>; reserved path characters are allowed
// and escaped once when the request path is built. permission_code may contain
// a colon, for example PaiDLC:ListJobs.
func validatePathSegment(name, value string, allowColon bool) error {
	if value == "" {
		return fmt.Errorf("%s must be a non-empty value", name)
	}
	if !allowColon && strings.Contains(value, ":") {
		return fmt.Errorf("%s must not contain ':'", name)
	}
	return nil
}

func permissionActionPath(workspaceId, permissionCode string) string {
	return fmt.Sprintf("/api/v1/workspaces/%s/permissions/%s", url.PathEscape(workspaceId), url.PathEscape(permissionCode))
}

func workspaceActionPath(workspaceId string) string {
	return fmt.Sprintf("/api/v1/workspaces/%s", url.PathEscape(workspaceId))
}

func permissionRemainingTimeout(ctx context.Context) (time.Duration, error) {
	timeout := permissionReadTimeout
	if deadline, ok := ctx.Deadline(); ok {
		timeout = time.Until(deadline)
		if timeout <= 0 {
			return 0, context.DeadlineExceeded
		}
	}
	return timeout, nil
}

// permissionSDKError extracts a structured tea.SDKError from err. Classification
// must not fall back to matching error text: transport errors include the
// request URL, so a workspace id containing an absence code would otherwise
// turn a network failure into absence.
func permissionSDKError(err error) *tea.SDKError {
	if err == nil {
		return nil
	}
	var sdkErr *tea.SDKError
	if stderrors.As(err, &sdkErr) {
		return sdkErr
	}
	return nil
}

// permissionIsWorkspaceAbsentError reports whether err is the structured
// workspace-missing code returned by GetWorkspace. Nothing else proves the
// workspace is absent.
func permissionIsWorkspaceAbsentError(err error) bool {
	sdkErr := permissionSDKError(err)
	return sdkErr != nil && tea.StringValue(sdkErr.Code) == permissionWorkspaceAbsentCode
}

// permissionShouldProbeParent reports whether a structured GetPermission
// response suggests the workspace may be gone and therefore needs an
// independent workspace lookup. Transport errors and arbitrary error text never
// trigger the probe.
func permissionShouldProbeParent(err error) bool {
	sdkErr := permissionSDKError(err)
	if sdkErr == nil {
		return false
	}
	code := tea.StringValue(sdkErr.Code)
	if code == permissionWorkspaceAbsentCode || code == permissionWorkspaceDeniedCode {
		return true
	}
	return tea.IntValue(sdkErr.StatusCode) == http.StatusNotFound
}

// permissionWorkspaceAbsent asks GetWorkspace whether the parent workspace is
// really absent. Only the verified workspace-missing codes prove absence; a
// successful read, a permission denial, or any other error leaves the answer
// unknown so the caller keeps state and returns the original GetPermission
// error.
func permissionWorkspaceAbsent(ctx context.Context, client *tfclient.AliyunClient, workspaceId string) bool {
	timeout, err := permissionRemainingTimeout(ctx)
	if err != nil {
		return false
	}
	action := workspaceActionPath(workspaceId)
	probeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	response, err := helper.RetryWithPolicy(probeCtx, timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		if err := probeCtx.Err(); err != nil {
			return nil, err
		}
		return client.RoaWithContext(probeCtx, "GET", permissionProductCode, permissionAPIVersion, action, nil, nil, nil)
	})
	if logs.DebugOn() {
		logs.AddDebug(action, response, map[string]interface{}{"WorkspaceId": workspaceId})
	}
	if err != nil {
		return permissionIsWorkspaceAbsentError(err)
	}
	// A successful GetWorkspace response proves the parent exists, even if its
	// body does not echo WorkspaceId.
	return false
}

func getPermission(ctx context.Context, client *tfclient.AliyunClient, workspaceId, permissionCode string) ([]permissionRule, bool, error) {
	action := permissionActionPath(workspaceId, permissionCode)
	request := map[string]interface{}{
		"WorkspaceId":    workspaceId,
		"PermissionCode": permissionCode,
	}
	timeout, err := permissionRemainingTimeout(ctx)
	if err != nil {
		return nil, false, err
	}
	// One operation budget bounds the retry loop, and the same context aborts the
	// HTTP exchange already on the wire when the deadline expires or the caller
	// cancels. RoaWithContext performs a single request per attempt, so
	// RetryWithPolicy stays the only retry owner.
	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	response, err := helper.RetryWithPolicy(requestCtx, timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		if err := requestCtx.Err(); err != nil {
			return nil, err
		}
		return client.RoaWithContext(requestCtx, "GET", permissionProductCode, permissionAPIVersion, action, nil, nil, nil)
	})
	if logs.DebugOn() {
		logs.AddDebug(action, response, request)
	}
	if err != nil {
		if permissionShouldProbeParent(err) && permissionWorkspaceAbsent(ctx, client, workspaceId) {
			return nil, false, nil
		}
		return nil, false, err
	}
	if response == nil {
		return nil, false, fmt.Errorf("GetPermission returned an empty response")
	}
	if echoed, ok := response["PermissionCode"].(string); !ok || echoed != permissionCode {
		return nil, false, fmt.Errorf("GetPermission response PermissionCode %v does not match the requested %q", response["PermissionCode"], permissionCode)
	}
	raw, exists := response["PermissionRules"]
	if !exists || raw == nil {
		// The public response schema does not mark PermissionRules required and
		// defines no zero-rule sample, so a matching PermissionCode without the
		// list is treated as a permission with no rules rather than rejected.
		return []permissionRule{}, true, nil
	}
	rules, parseErr := permissionRulesFromRaw(raw)
	if parseErr != nil {
		return nil, false, fmt.Errorf("GetPermission returned an unexpected PermissionRules payload: %w", parseErr)
	}
	return rules, true, nil
}

func permissionRulesFromRaw(raw interface{}) ([]permissionRule, error) {
	if raw == nil {
		return nil, fmt.Errorf("expected an array, got <nil>")
	}
	items, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("expected an array, got %T", raw)
	}
	rules := make([]permissionRule, 0, len(items))
	for index, item := range items {
		rule, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("rule %d was %T, expected an object", index, item)
		}
		accessibility, ok := rule["Accessibility"].(string)
		if !ok {
			return nil, fmt.Errorf("rule %d Accessibility was missing or not a string", index)
		}
		entityAccessType, ok := rule["EntityAccessType"].(string)
		if !ok {
			return nil, fmt.Errorf("rule %d EntityAccessType was missing or not a string", index)
		}
		rules = append(rules, permissionRule{
			accessibility:    accessibility,
			entityAccessType: entityAccessType,
		})
	}
	// The two computed lists are paired by position, so sort the rules once and
	// split them afterwards; the API does not define a meaningful order.
	sort.SliceStable(rules, func(i, j int) bool {
		if rules[i].accessibility != rules[j].accessibility {
			return rules[i].accessibility < rules[j].accessibility
		}
		return rules[i].entityAccessType < rules[j].entityAccessType
	})
	return rules, nil
}

func permissionModelFromRules(ctx context.Context, workspaceId, permissionCode string, rules []permissionRule) (permissionResourceModel, diag.Diagnostics) {
	accessibilities := make([]string, 0, len(rules))
	entityAccessTypes := make([]string, 0, len(rules))
	for _, rule := range rules {
		accessibilities = append(accessibilities, rule.accessibility)
		entityAccessTypes = append(entityAccessTypes, rule.entityAccessType)
	}

	var diags diag.Diagnostics

	accessibilityList, accessibilityDiags := types.ListValueFrom(ctx, types.StringType, accessibilities)
	diags.Append(accessibilityDiags...)
	if diags.HasError() {
		return permissionResourceModel{}, diags
	}

	entityAccessTypeList, entityAccessTypeDiags := types.ListValueFrom(ctx, types.StringType, entityAccessTypes)
	diags.Append(entityAccessTypeDiags...)
	if diags.HasError() {
		return permissionResourceModel{}, diags
	}

	return permissionResourceModel{
		Id:                              types.StringValue(workspaceId + ":" + permissionCode),
		WorkspaceId:                     types.StringValue(workspaceId),
		PermissionCode:                  types.StringValue(permissionCode),
		PermissionRuleAccessibilities:   accessibilityList,
		PermissionRuleEntityAccessTypes: entityAccessTypeList,
	}, diags
}
