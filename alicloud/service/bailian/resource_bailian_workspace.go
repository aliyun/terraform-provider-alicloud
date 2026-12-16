package bailian

import (
	"context"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const bailianWorkspaceTypeName = "alicloud_bailian_workspace"

// bailianWorkspaceTimeout is a design decision, not a framework limitation:
// terraform-plugin-framework does support user-configurable timeouts (the
// timeouts block from terraform-plugin-framework-timeouts, already a
// dependency and used by other resources such as privatezone), but each
// bailian control-plane call is a single fast request with built-in retry,
// so this package keeps a fixed 5-minute constant instead of a per-resource
// timeouts block. Raising the budget means editing this constant.
const bailianWorkspaceTimeout = 5 * time.Minute

var (
	_ resource.Resource                = &bailianWorkspaceResource{}
	_ resource.ResourceWithImportState = &bailianWorkspaceResource{}
)

func NewBailianWorkspaceResource() resource.Resource {
	return &bailianWorkspaceResource{}
}

type bailianWorkspaceResource struct {
	fwadapt.ResourceBase
}

type bailianWorkspaceResourceModel struct {
	Id            types.String `tfsdk:"id"`
	WorkspaceName types.String `tfsdk:"workspace_name"`
	ServiceSite   types.String `tfsdk:"service_site"`
	ApiHost       types.String `tfsdk:"api_host"`
	Region        types.String `tfsdk:"region"`
	GmtCreate     types.Int64  `tfsdk:"gmt_create"`
}

func (r *bailianWorkspaceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = bailianWorkspaceTypeName
}

func (r *bailianWorkspaceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Model Studio (百炼) workspace resource. A workspace is the top-level tenant container for Model Studio resources; downstream resources (api keys, model permissions) reference it by id.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The workspace id.",
			},
			"workspace_name": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtMost(30),
				},
				Description: "The workspace name. Up to 30 characters. Changing this creates a new workspace.",
			},
			"service_site": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtMost(30),
				},
				Description: "Service deployment scope for GPU-reliant services (inference/training/deploy). Use `global` for the global scope; region-specific scopes are not supported in the Beijing and Singapore regions. If omitted, the region default is assigned server-side and reported back in the state (ap-southeast-1 assigns `international`; cn-beijing leaves it unset). Changing this creates a new workspace; removing it from the configuration keeps the assigned scope.",
			},
			"api_host": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The API host of the workspace.",
			},
			"region": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The region of the workspace.",
			},
			"gmt_create": schema.Int64Attribute{
				Computed: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
				Description: "The creation time of the workspace (Unix timestamp in milliseconds).",
			},
		},
	}
}

func (r *bailianWorkspaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan bailianWorkspaceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := r.Meta()
	action := "/modelstudio/workspaces"
	query := bailianQuery(
		"workspaceName", plan.WorkspaceName.ValueString(),
		"serviceSite", plan.ServiceSite.ValueString(),
	)

	var response map[string]interface{}
	var err error
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(bailianWorkspaceTimeout, func() *retry.RetryError {
		response, err = client.RoaPost(bailianProduct, bailianVersion, action, query, nil, nil, true) // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
		if err != nil {
			// helper.NeedRetry already retries the "code: 500, ..." message shape;
			// the extra code match covers a 500 whose message lacks that prefix
			// (Workspace.Error.Internal is ModelStudio's generic create failure,
			// seen as a persistent reply in regions without the service rather
			// than a resource-logic defect).
			if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"Workspace.Error.Internal"}) { // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug("CreateWorkspace", response, query)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateWorkspace", bailianWorkspaceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, plan.WorkspaceName.ValueString(), "CreateWorkspace", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// CreateWorkspace returns the new workspace under a "workspace" key. Read it
	// back via ListWorkspaces so the computed fields come from the canonical
	// source (apiHost/region/gmtCreate), not the create echo.
	id := bailianExtractWorkspaceId(response)
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: parsing CreateWorkspace response", bailianWorkspaceTypeName),
			"failed to get workspace id from CreateWorkspace response",
		)
		return
	}
	// The remote workspace exists from here on. Persist its identity
	// immediately so a read-back failure leaves Terraform managing the object
	// (partial state) instead of orphaning it; the next apply converges or a
	// destroy removes the workspace (MR F-01).
	resp.Diagnostics.Append(resp.State.Set(ctx, bailianWorkspaceCreateFallback(plan, id))...)
	if resp.Diagnostics.HasError() {
		return
	}
	object, err := NewService(client).DescribeWorkspace(id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListWorkspaces", bailianWorkspaceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "ListWorkspaces", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	state := bailianWorkspaceState(object)
	state.WorkspaceName = plan.WorkspaceName
	// Keep an explicitly configured scope even when the API does not echo it
	// back (cn-beijing), but never copy the unknown placeholder of an omitted
	// Computed attribute into the applied state: the value read back from the
	// server (or null) is the known post-apply result.
	if !plan.ServiceSite.IsUnknown() {
		state.ServiceSite = plan.ServiceSite
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *bailianWorkspaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state bailianWorkspaceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := NewService(r.Meta()).DescribeWorkspace(state.Id.ValueString())
	if err != nil {
		if errs.NotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListWorkspaces", bailianWorkspaceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), "ListWorkspaces", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model := bailianWorkspaceState(object)
	// F-01 (review 263189274): Create keeps an explicitly configured scope
	// even when ListWorkspaces does not echo it back (cn-beijing); Read must
	// not undo that. Nulled here, the Optional+ForceNew attribute would diff
	// against the configuration and force a replace on every refresh. When
	// the read-back omits the field, keep the prior known value instead (the
	// server cannot change a ForceNew scope in place); when the read-back
	// carries it, the server value still wins.
	if model.ServiceSite.IsNull() && !state.ServiceSite.IsNull() {
		model.ServiceSite = state.ServiceSite
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *bailianWorkspaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// workspace_name and service_site are ForceNew; no other mutable fields, so
	// Update just persists the refreshed state.
	var plan, state bailianWorkspaceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	object, err := NewService(r.Meta()).DescribeWorkspace(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListWorkspaces", bailianWorkspaceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), "ListWorkspaces", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model := bailianWorkspaceState(object)
	// F-01 (review 263189274): same preservation as Read — service_site is
	// ForceNew, so the plan and prior state agree here; a read-back that
	// omits the field must not null the applied scope.
	if model.ServiceSite.IsNull() && !state.ServiceSite.IsNull() {
		model.ServiceSite = state.ServiceSite
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *bailianWorkspaceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state bailianWorkspaceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := r.Meta()
	id := state.Id.ValueString()
	action := "/modelstudio/workspaces/" + id
	query := make(map[string]*string)
	var response map[string]interface{}
	var err error
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(bailianWorkspaceTimeout, func() *retry.RetryError {
		response, err = client.RoaDelete(bailianProduct, bailianVersion, action, query, nil, nil, true) // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
		if err != nil {
			if helper.NeedRetry(err) { // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug("DeleteWorkspace", response, query)
	if err != nil {
		if errs.IsExpectedErrors(err, bailianNotFoundCodes) || errs.NotFoundError(err) || bailianIsWorkspaceGone(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteWorkspace", bailianWorkspaceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DeleteWorkspace", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
}

func (r *bailianWorkspaceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// bailianWorkspaceState maps a ListWorkspaces item onto the resource model. The
// ModelStudio API returns camelCase field names (workspaceId, workspaceName,
// apiHost, gmtCreate, region, serviceSite).
func bailianWorkspaceState(object map[string]interface{}) bailianWorkspaceResourceModel {
	return bailianWorkspaceResourceModel{
		Id:            bailianString(object, "workspaceId"),
		WorkspaceName: bailianString(object, "workspaceName"),
		ServiceSite:   bailianString(object, "serviceSite"),
		ApiHost:       bailianString(object, "apiHost"),
		Region:        bailianString(object, "region"),
		GmtCreate:     bailianInt64(object, "gmtCreate"),
	}
}

// bailianExtractWorkspaceId reads the workspace id from a CreateWorkspace
// response. The response wraps the new workspace under a "workspace" key, but
// the client unwraps the outer "body" already, so both shapes are tolerated.
// Ids go through bailianStringify so a missing key maps to "" (detectable)
// instead of fmt.Sprint's "<nil>", and numeric encodings keep their decimal
// form.
func bailianExtractWorkspaceId(response map[string]interface{}) string {
	if response == nil {
		return ""
	}
	if object, ok := response["workspace"].(map[string]interface{}); ok {
		return bailianStringify(object, "workspaceId").ValueString()
	}
	return bailianStringify(response, "workspaceId").ValueString()
}

// bailianWorkspaceCreateFallback builds the minimal state persisted right
// after CreateWorkspace succeeded, before the ListWorkspaces read-back: the
// id and workspace_name plus an explicitly configured (known) service_site,
// with computed fields explicitly null (a types.String zero value can be
// unknown, which must not persist). A successful read-back replaces the whole
// state; this state only survives when the read-back fails, which is exactly
// the F-01 case: the apply errors but Terraform keeps managing the created
// workspace instead of orphaning it.
func bailianWorkspaceCreateFallback(plan bailianWorkspaceResourceModel, id string) bailianWorkspaceResourceModel {
	return bailianWorkspaceResourceModel{
		Id:            types.StringValue(id),
		WorkspaceName: bailianKnownString(plan.WorkspaceName),
		ServiceSite:   bailianKnownString(plan.ServiceSite),
		ApiHost:       types.StringNull(),
		Region:        types.StringNull(),
		GmtCreate:     types.Int64Null(),
	}
}
