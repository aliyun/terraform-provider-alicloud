package ims

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const applicationAssignmentTypeName = "alicloud_ims_application_assignment"

var (
	_ resource.Resource                = &applicationAssignmentResource{}
	_ resource.ResourceWithImportState = &applicationAssignmentResource{}

	applicationAssignmentPart = regexp.MustCompile(`^[^:\s[:cntrl:]]+$`)
)

func NewApplicationAssignmentResource() resource.Resource {
	return &applicationAssignmentResource{}
}

type applicationAssignmentResource struct {
	fwadapt.ResourceBase
}

type applicationAssignmentModel struct {
	ID            types.String `tfsdk:"id"`
	AppID         types.String `tfsdk:"app_id"`
	PrincipalType types.String `tfsdk:"principal_type"`
	PrincipalName types.String `tfsdk:"principal_name"`
}

type applicationAssignmentKey struct {
	appID, principalType, principalName string
}

func (k applicationAssignmentKey) id() string {
	return strings.Join([]string{k.appID, k.principalType, k.principalName}, ":")
}

func (k applicationAssignmentKey) request() map[string]interface{} {
	return map[string]interface{}{
		"AppId":         k.appID,
		"PrincipalType": k.principalType,
		"PrincipalName": k.principalName,
	}
}

func parseApplicationAssignmentID(id string) (applicationAssignmentKey, error) {
	parts := strings.Split(id, ":")
	if len(parts) != 3 || !applicationAssignmentPart.MatchString(parts[0]) ||
		(parts[1] != "user" && parts[1] != "role") || !applicationAssignmentPart.MatchString(parts[2]) {
		return applicationAssignmentKey{}, fmt.Errorf("expected app_id:principal_type:principal_name with principal_type user or role")
	}
	return applicationAssignmentKey{parts[0], parts[1], parts[2]}, nil
}

func (r *applicationAssignmentResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = applicationAssignmentTypeName
}

func (r *applicationAssignmentResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	identityPart := stringvalidator.RegexMatches(applicationAssignmentPart, "must be nonempty and contain no whitespace or colons")
	resp.Schema = schema.Schema{
		Description: "Grants a RAM principal access to an IMS application configured for on-demand assignment.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The assignment ID in the format app_id:principal_type:principal_name.",
			},
			"app_id": schema.StringAttribute{
				Required:      true,
				Description:   "The IMS application ID.",
				Validators:    []validator.String{identityPart},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"principal_type": schema.StringAttribute{
				Required:      true,
				Description:   "The RAM principal type: user or role.",
				Validators:    []validator.String{stringvalidator.OneOf("user", "role")},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"principal_name": schema.StringAttribute{
				Required:      true,
				Description:   "The RAM user principal name or RAM role name.",
				Validators:    []validator.String{identityPart},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *applicationAssignmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan applicationAssignmentModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	key := applicationAssignmentKey{plan.AppID.ValueString(), plan.PrincipalType.ValueString(), plan.PrincipalName.ValueString()}
	if _, err := r.callApplicationAssignment(ctx, "CreateApplicationAssignment", key.request()); err != nil {
		resp.Diagnostics.AddError("Creating IMS application assignment", err.Error())
		return
	}
	plan.ID = types.StringValue(key.id())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *applicationAssignmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state applicationAssignmentModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	key, err := parseApplicationAssignmentID(state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid IMS application assignment ID", err.Error())
		return
	}
	exists, err := applicationAssignmentExists(ctx, r.callApplicationAssignment, key)
	if err != nil {
		resp.Diagnostics.AddError("Reading IMS application assignment", err.Error())
		return
	}
	if !exists {
		resp.State.RemoveResource(ctx)
		return
	}
	state.AppID = types.StringValue(key.appID)
	state.PrincipalType = types.StringValue(key.principalType)
	state.PrincipalName = types.StringValue(key.principalName)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *applicationAssignmentResource) Update(_ context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Terraform replaces the resource when any configurable attribute changes.
	resp.State = req.State
}

func (r *applicationAssignmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state applicationAssignmentModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	key, err := parseApplicationAssignmentID(state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid IMS application assignment ID", err.Error())
		return
	}
	if _, err := r.callApplicationAssignment(ctx, "DeleteApplicationAssignment", key.request()); err != nil {
		// An assignment removed outside Terraform may already be absent.
		exists, readErr := applicationAssignmentExists(ctx, r.callApplicationAssignment, key)
		if readErr != nil || exists {
			resp.Diagnostics.AddError("Deleting IMS application assignment", err.Error())
		}
	}
}

func (r *applicationAssignmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if _, err := parseApplicationAssignmentID(req.ID); err != nil {
		resp.Diagnostics.AddError("Invalid IMS application assignment ID", err.Error())
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *applicationAssignmentResource) callApplicationAssignment(ctx context.Context, action string, request map[string]interface{}) (map[string]interface{}, error) {
	call := func() (map[string]interface{}, error) {
		return r.Meta().RpcPostWithContext(ctx, "Ims", "2019-08-15", action, nil, request)
	}
	if action == "ListApplicationAssignments" {
		return helper.RetryWithPolicy(ctx, time.Minute, helper.DefaultReadPolicy(), call)
	}
	return call()
}

func applicationAssignmentExists(ctx context.Context, call func(context.Context, string, map[string]interface{}) (map[string]interface{}, error), key applicationAssignmentKey) (bool, error) {
	request := map[string]interface{}{"AppId": key.appID}
	seen := make(map[string]bool)
	for {
		page, err := call(ctx, "ListApplicationAssignments", request)
		if err != nil {
			return false, err
		}
		group, ok := page["ApplicationAssignment"].(map[string]interface{})
		if !ok {
			return false, fmt.Errorf("ListApplicationAssignments returned an invalid ApplicationAssignment object")
		}
		if values := group["ApplicationAssignmentInfo"]; values != nil {
			rows, ok := values.([]interface{})
			if !ok {
				return false, fmt.Errorf("ListApplicationAssignments returned an invalid ApplicationAssignmentInfo array")
			}
			for _, row := range rows {
				assignment, ok := row.(map[string]interface{})
				if !ok {
					return false, fmt.Errorf("ListApplicationAssignments returned an invalid assignment record")
				}
				appID, appOK := assignment["AppId"].(string)
				principalType, typeOK := assignment["PrincipalType"].(string)
				principalName, nameOK := assignment["PrincipalName"].(string)
				if !appOK || !typeOK || !nameOK || appID == "" || principalType == "" || principalName == "" {
					return false, fmt.Errorf("ListApplicationAssignments returned an assignment record without its identity")
				}
				if appID == key.appID && principalType == key.principalType && principalName == key.principalName {
					return true, nil
				}
			}
		}
		rawToken := page["NextToken"]
		if rawToken == nil || rawToken == "" {
			return false, nil
		}
		token, ok := rawToken.(string)
		if !ok || seen[token] {
			return false, fmt.Errorf("ListApplicationAssignments returned an invalid or repeated NextToken")
		}
		seen[token] = true
		request["NextToken"] = token
	}
}
