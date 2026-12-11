package emrserverlessspark

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const workspaceTypeName = "alicloud_emr_serverless_spark_workspace"

// These are the defaults the timeouts accessors return when the configuration
// omits the `timeouts` block: workspaceCreateTimeout waits for the STARTING ->
// RUNNING transition after create, workspaceUpdateTimeout bounds a single
// update call, and workspaceDeleteTimeout follows the asynchronous TERMINATED
// detection of the product. They are package variables, and the create wait's
// initial delay is split out, so the local wait-failure tests can shrink them
// the same way the polardb wait tests override their wait knobs.
var (
	workspaceCreateTimeout = 10 * time.Minute
	workspaceCreateDelay   = 20 * time.Second
	workspaceUpdateTimeout = 5 * time.Minute
	workspaceDeleteTimeout = 10 * time.Minute
)

var (
	_ resource.Resource                = &workspaceResource{}
	_ resource.ResourceWithImportState = &workspaceResource{}
)

func NewWorkspaceResource() resource.Resource {
	return &workspaceResource{}
}

type workspaceResource struct {
	fwadapt.ResourceBase
}

type workspaceResourceModel struct {
	Id                      types.String   `tfsdk:"id"`
	WorkspaceId             types.String   `tfsdk:"workspace_id"`
	WorkspaceName           types.String   `tfsdk:"workspace_name"`
	Cu                      types.Int64    `tfsdk:"cu"`
	PaymentType             types.String   `tfsdk:"payment_type"`
	OssBucket               types.String   `tfsdk:"oss_bucket"`
	DlfCatalogId            types.String   `tfsdk:"dlf_catalog_id"`
	DlfType                 types.String   `tfsdk:"dlf_type"`
	RamRoleName             types.String   `tfsdk:"ram_role_name"`
	AutoStartSessionCluster types.Bool     `tfsdk:"auto_start_session_cluster"`
	ResourceGroupId         types.String   `tfsdk:"resource_group_id"`
	ClientToken             types.String   `tfsdk:"client_token"`
	Tags                    types.Map      `tfsdk:"tags"`
	Status                  types.String   `tfsdk:"status"`
	CreateTime              types.String   `tfsdk:"create_time"`
	RegionId                types.String   `tfsdk:"region_id"`
	Timeouts                timeouts.Value `tfsdk:"timeouts"`
}

func (r *workspaceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = workspaceTypeName
}

func (r *workspaceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an EMR Serverless Spark Workspace resource.",
		MarkdownDescription: "Provides an EMR Serverless Spark Workspace resource.\n\n" +
			"> **NOTE:** Available since v2.5.0.",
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
				Description: "ID of the workspace. Same value as `workspace_id`.",
			},
			"workspace_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the workspace, e.g. `w-01xxxxxx`.",
			},
			"workspace_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the workspace. The name must be 1 to 64 characters in length and can contain letters, digits, hyphens (-) and underscores (_).",
			},
			"cu": schema.Int64Attribute{
				Required:    true,
				Description: "The number of compute units (CUs) that are reserved for the workspace. The default quota upper limit is 5000 CUs; submit a ticket to raise the quota.",
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
			},
			"payment_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The payment type of the workspace. Valid value: `PayAsYouGo`.",
				Validators: []validator.String{
					stringvalidator.OneOf("PayAsYouGo"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"oss_bucket": schema.StringAttribute{
				// Computed because GetWorkspace echoes the server-side storage
				// location, so a config that omits it must not plan a change
				// against the value read back after creation. UseStateForUnknown
				// keeps an omitted value planned as the state value instead of
				// unknown, which would otherwise trip RequiresReplace's
				// unknown-plan guard on every later apply.
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The Object Storage Service (OSS) URI that stores the data and logs of the workspace, e.g. `oss://<bucket-name>/`. Modifying this field triggers replacement of the workspace.",
			},
			"dlf_catalog_id": schema.StringAttribute{
				// Computed because GetWorkspace echoes the server-side DLF
				// catalog when one is attached, so a config that omits it must
				// not plan a change against the value read back after creation;
				// see oss_bucket for why the RequiresReplace pair also carries
				// UseStateForUnknown.
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the Data Lake Formation (DLF) catalog used by the workspace. Modifying this field triggers replacement of the workspace.",
			},
			"dlf_type": schema.StringAttribute{
				// Computed because GetWorkspace always echoes the server-side
				// default ("1.0") even when the create request omits dlfType;
				// see oss_bucket for why the RequiresReplace pair also carries
				// UseStateForUnknown.
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The metadata service type of the workspace, e.g. `1.0`. Set it together with `dlf_catalog_id` when the workspace uses a DLF catalog. Modifying this field triggers replacement of the workspace.",
			},
			"ram_role_name": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The name of the RAM role used by the workspace. The role must exist and its trust policy must allow the spark.emr-serverless.aliyuncs.com service to assume it. Modifying this field triggers replacement of the workspace.",
			},
			"auto_start_session_cluster": schema.BoolAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
				},
				Description: "Specifies whether to automatically start a session cluster when the workspace is created. The value is only sent on creation and is never returned by the API, so refresh keeps the configured value. Modifying this field triggers replacement of the workspace.",
			},
			"resource_group_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The ID of the resource group to which the workspace belongs.",
			},
			"client_token": schema.StringAttribute{
				Optional:    true,
				Description: "The client token that is used to ensure the idempotency of the request. The token is only sent on creation and is never returned by the API, so refresh keeps the configured value.",
			},
			"tags": schema.MapAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A mapping of tags to assign to the workspace.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the workspace. Valid values: `STARTING`, `RUNNING` and `TERMINATED`.",
			},
			"create_time": schema.StringAttribute{
				Computed:    true,
				Description: "The creation time of the workspace, in epoch milliseconds.",
			},
			"region_id": schema.StringAttribute{
				Computed:    true,
				Description: "The region ID of the workspace.",
			},
		},
	}
}

func (r *workspaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan workspaceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// One budget covers the whole create: the write retries and the
	// STARTING -> RUNNING wait are both part of the operation the user
	// configures with timeouts.create, so they share a single deadline and
	// the wait runs on whatever budget the write leaves.
	createTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, workspaceCreateTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	deadline := time.Now().Add(createTimeout)

	action := "/api/v1/workspaces"
	request := map[string]interface{}{
		"workspaceName": plan.WorkspaceName.ValueString(),
		// The catalog declares resourceSpec.cu as a string; sending a JSON
		// number makes the server reject the request.
		"resourceSpec": map[string]interface{}{
			"cu": strconv.FormatInt(plan.Cu.ValueInt64(), 10),
		},
	}
	if !plan.PaymentType.IsNull() && plan.PaymentType.ValueString() != "" {
		request["paymentType"] = plan.PaymentType.ValueString()
	}
	if plan.ClientToken.IsNull() || plan.ClientToken.ValueString() == "" {
		request["clientToken"] = helper.BuildClientToken(action)
	} else {
		request["clientToken"] = plan.ClientToken.ValueString()
	}
	if !plan.OssBucket.IsNull() && plan.OssBucket.ValueString() != "" {
		request["ossBucket"] = plan.OssBucket.ValueString()
	}
	if !plan.DlfCatalogId.IsNull() && plan.DlfCatalogId.ValueString() != "" {
		request["dlfCatalogId"] = plan.DlfCatalogId.ValueString()
	}
	if !plan.DlfType.IsNull() && plan.DlfType.ValueString() != "" {
		request["dlfType"] = plan.DlfType.ValueString()
	}
	if !plan.RamRoleName.IsNull() && plan.RamRoleName.ValueString() != "" {
		request["ramRoleName"] = plan.RamRoleName.ValueString()
	}
	if !plan.AutoStartSessionCluster.IsNull() {
		request["autoStartSessionCluster"] = plan.AutoStartSessionCluster.ValueBool()
	}
	if !plan.ResourceGroupId.IsNull() && plan.ResourceGroupId.ValueString() != "" {
		request["resourceGroupId"] = plan.ResourceGroupId.ValueString()
	}
	// tags is Optional+Computed: when the configuration omits it the plan
	// carries an unknown value, not null, and converting an unknown map into
	// map[string]string fails with a Value Conversion Error. The tag payload
	// is skipped instead: the create request stays valid without tags and
	// GetWorkspace fills the computed value afterwards.
	if !plan.Tags.IsNull() && !plan.Tags.IsUnknown() {
		// The target must be map[string]string: reflecting into
		// map[string]interface{} fails with "don't know how to reflect
		// tftypes.String into interface {}".
		tagsMap := make(map[string]string)
		resp.Diagnostics.Append(plan.Tags.ElementsAs(ctx, &tagsMap, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if len(tagsMap) > 0 {
			request["tag"] = sparkTagListFromMap(tagsMap)
		}
	}

	// A pre-cancelled context must not reach the SDK: the write would run
	// the full round trip and the retry backoff would keep running after
	// the apply is already gone.
	if err := ctx.Err(); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: context cancelled before calling CreateWorkspace", workspaceTypeName),
			err.Error(),
		)
		return
	}

	// The create call always carries a clientToken (user-supplied or
	// generated), so retrying the same request within the write policy is
	// idempotent server-side; the SDK auto-retry stays off.
	response, err := helper.RetryWithPolicy(ctx, time.Until(deadline), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return r.Meta().RoaPost(EmrServerlessSparkProduct, EmrServerlessSparkVersion, action, map[string]*string{
			"regionId": helper.StringPointer(r.Meta().RegionId),
		}, nil, request, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateWorkspace", workspaceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, workspaceTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// Without an id the apply owns nothing: no state is written and no
	// name-based adoption of an existing workspace is attempted, because a
	// workspace carrying the same name may belong to someone else. Only a
	// user-supplied client_token makes retrying an ambiguous request provably
	// idempotent; the auto-generated token differs per apply, so the risk of a
	// repeat create is surfaced by this error instead of being hidden behind a
	// takeover.
	workspaceId, _ := response["workspaceId"].(string)
	if workspaceId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading workspaceId", workspaceTypeName),
			fmt.Sprintf("%s returned no workspaceId: %v", action, response),
		)
		return
	}

	// The workspace becomes usable asynchronously. DescribeWorkspace normalizes
	// a TERMINATED workspace to NotFound, so a workspace that fails to start
	// surfaces here as an unexpected-state wait error instead of a fail-state.
	service := NewService(r.Meta())
	// The workspace exists server-side from the moment CreateWorkspace returns
	// its id, so every failure below must still persist that identity: the
	// partial state keeps the resource owned by this apply (and Terraform core
	// taints it), so the next plan refreshes exactly this workspace and a
	// replacement destroys it by id instead of creating a second billable
	// workspace out of a name-based guess.
	persistPartialIdentity := func() {
		partial := workspaceModelWithoutUnknowns(plan)
		partial.Id = types.StringValue(workspaceId)
		partial.WorkspaceId = types.StringValue(workspaceId)
		resp.Diagnostics.Append(resp.State.Set(ctx, partial)...)
	}
	// The wait runs on the budget the create request left on the shared
	// deadline. With nothing left the workspace keeps its identity and the
	// create fails on the budget instead of quietly waiting a second full
	// timeout.
	waitTimeout := time.Until(deadline)
	if waitTimeout <= 0 {
		persistPartialIdentity()
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for workspace %s to become RUNNING", workspaceTypeName, workspaceId),
			fmt.Sprintf("the timeouts.create budget of %s was exhausted by the create request; the workspace id %s is kept in the state so the next apply refreshes it instead of creating another", createTimeout, workspaceId),
		)
		return
	}
	stateConf := helper.BuildStateConf([]string{"STARTING"}, []string{"RUNNING"}, waitTimeout, workspaceCreateDelay,
		service.WorkspaceStateRefreshFunc(ctx, workspaceId, "workspaceStatus", nil))
	if object, derr := stateConf.WaitForState(); derr != nil {
		persistPartialIdentity()
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for workspace %s to become RUNNING", workspaceTypeName, workspaceId),
			errs.WrapErrorf(derr, errs.IdMsg, workspaceId).Error(),
		)
		return
	} else if object != nil {
		state, merr := workspaceStateFromAPI(ctx, object.(map[string]interface{}), &plan)
		if merr != nil {
			persistPartialIdentity()
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: reading workspace %s", workspaceTypeName, workspaceId),
				merr.Error(),
			)
			return
		}
		state.ClientToken = plan.ClientToken
		state.AutoStartSessionCluster = plan.AutoStartSessionCluster
		resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
		return
	}
	persistPartialIdentity()
	resp.Diagnostics.AddError(
		fmt.Sprintf("Creating %s: waiting for workspace %s to become RUNNING", workspaceTypeName, workspaceId),
		"the workspace disappeared while waiting for it to start",
	)
}

func (r *workspaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state workspaceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := NewService(r.Meta()).DescribeWorkspace(ctx, state.Id.ValueString())
	if err != nil {
		if errs.NotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetWorkspace", workspaceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), "GetWorkspace", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model, merr := workspaceStateFromAPI(ctx, object, &state)
	if merr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing workspace %s", workspaceTypeName, state.Id.ValueString()),
			merr.Error(),
		)
		return
	}
	// client_token and auto_start_session_cluster are write-only:
	// GetWorkspace never returns them, so refresh keeps the previously
	// configured values. ram_role_name IS returned by GetWorkspace, so it is
	// read straight from the API response.
	model.ClientToken = state.ClientToken
	model.AutoStartSessionCluster = state.AutoStartSessionCluster
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *workspaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state workspaceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// UpdateWorkspace is a single synchronous write; timeouts.update bounds
	// its retries.
	updateTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, workspaceUpdateTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	action := "/api/v1/workspaces/update"
	// UpdateWorkspace only accepts the mutable attributes; the payload carries
	// every updatable value so a partial server-side application is visible
	// in the refreshed state.
	request := map[string]interface{}{
		"workspaceId":   plan.Id.ValueString(),
		"workspaceName": plan.WorkspaceName.ValueString(),
		"cu":            plan.Cu.ValueInt64(),
	}
	if !plan.ResourceGroupId.IsNull() && plan.ResourceGroupId.ValueString() != "" {
		request["resourceGroupId"] = plan.ResourceGroupId.ValueString()
	}
	// resource_group_id is Optional+Computed with no plan modifier, so a
	// configuration that omits it plans an unknown value while the state
	// carries the group the server assigned; diffing that unknown against the
	// state reads as a group change and fired UpdateWorkspace on every
	// unrelated apply (the tags-only apply with the group omitted, QA comment
	// 264984987 on MR 31376074). The group only drives an update when the
	// planned value is known and differs from the state, the same guard the
	// tag sync below applies to its unknown plan value.
	update := !plan.WorkspaceName.Equal(state.WorkspaceName) ||
		!plan.Cu.Equal(state.Cu) ||
		(!plan.ResourceGroupId.IsUnknown() && !plan.ResourceGroupId.Equal(state.ResourceGroupId))
	if update {
		// A pre-cancelled context must not send the update at all: the
		// write would fail after the round trip and the retry backoff
		// would keep running after the apply is already gone.
		if err := ctx.Err(); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: context cancelled before calling UpdateWorkspace", workspaceTypeName),
				err.Error(),
			)
			return
		}

		// UpdateWorkspace applies by workspaceId, so the write policy bounds
		// the retries with the SDK auto-retry disabled.
		response, err := helper.RetryWithPolicy(ctx, updateTimeout, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			return r.Meta().RoaPost(EmrServerlessSparkProduct, EmrServerlessSparkVersion, action, map[string]*string{
				"regionId": helper.StringPointer(r.Meta().RegionId),
			}, nil, request, false)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling UpdateWorkspace", workspaceTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, plan.Id.ValueString(), action, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}

	// plan.Tags is unknown when the configuration omits tags; diffing an
	// unknown plan value against the state would read it as "remove every
	// tag", so the whole tag sync is skipped until refresh fills the value.
	if !plan.Tags.IsUnknown() && !plan.Tags.Equal(state.Tags) {
		planTags := make(map[string]string)
		if !plan.Tags.IsNull() {
			resp.Diagnostics.Append(plan.Tags.ElementsAs(ctx, &planTags, false)...)
			if resp.Diagnostics.HasError() {
				return
			}
		}
		stateTags := make(map[string]string)
		if !state.Tags.IsNull() {
			resp.Diagnostics.Append(state.Tags.ElementsAs(ctx, &stateTags, false)...)
			if resp.Diagnostics.HasError() {
				return
			}
		}
		// Both new keys and same-key value changes go through TagWorkspace:
		// the tag API overwrites the stored value, so a value change must be
		// resent or the refresh would keep writing the old value back.
		added := make(map[string]interface{}, len(planTags))
		for key, value := range planTags {
			if stateValue, exists := stateTags[key]; !exists || stateValue != value {
				added[key] = value
			}
		}
		removed := make([]string, 0)
		for key := range stateTags {
			if _, exists := planTags[key]; !exists {
				removed = append(removed, key)
			}
		}
		service := NewService(r.Meta())
		if len(removed) > 0 {
			if err := service.UntagWorkspace(ctx, plan.Id.ValueString(), removed); err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Updating %s: calling UntagResources", workspaceTypeName),
					err.Error(),
				)
				return
			}
		}
		if len(added) > 0 {
			if err := service.TagWorkspace(ctx, plan.Id.ValueString(), added); err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Updating %s: calling TagResources", workspaceTypeName),
					err.Error(),
				)
				return
			}
		}
	}

	object, err := NewService(r.Meta()).DescribeWorkspace(ctx, plan.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetWorkspace", workspaceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, plan.Id.ValueString(), "GetWorkspace", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model, merr := workspaceStateFromAPI(ctx, object, &plan)
	if merr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: parsing workspace %s", workspaceTypeName, plan.Id.ValueString()),
			merr.Error(),
		)
		return
	}
	model.ClientToken = plan.ClientToken
	model.AutoStartSessionCluster = plan.AutoStartSessionCluster
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *workspaceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state workspaceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// The asynchronous TERMINATED wait is the delete operation, so
	// timeouts.delete bounds it.
	deleteTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, workspaceDeleteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewService(r.Meta())
	err := service.DeleteWorkspace(ctx, state.Id.ValueString())
	if err != nil {
		if errs.NotFoundError(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteWorkspace", workspaceTypeName),
			err.Error(),
		)
		return
	}

	// Deletion is asynchronous: the workspace reaches TERMINATED (and then
	// disappears) after the delete call returns.
	stateConf := helper.BuildStateConf([]string{"STARTING", "RUNNING", "TERMINATING"}, []string{""}, deleteTimeout, 20*time.Second,
		service.WorkspaceStateRefreshFunc(ctx, state.Id.ValueString(), "workspaceStatus", []string{}))
	if _, derr := stateConf.WaitForState(); derr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for workspace %s to disappear", workspaceTypeName, state.Id.ValueString()),
			errs.WrapErrorf(derr, errs.IdMsg, state.Id.ValueString()).Error(),
		)
	}
}

func (r *workspaceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// workspaceStateFromAPI maps a GetWorkspace $.workspace object onto the
// resource model. The write-only attributes are deliberately left null and
// every caller overlays the plan/state value before writing state;
// ram_role_name IS returned by GetWorkspace, so it maps like every other
// read-back field. The timeouts block never comes back from the API, so the
// model starts from a null block and the prior plan/state value is carried
// over, keeping a configured delete timeout in the state that Delete later
// reads. tags is the other prior-sensitive field: sparkTagsReconciled keeps
// an explicitly configured empty tag map from collapsing to null.
func workspaceStateFromAPI(ctx context.Context, object map[string]interface{}, prior *workspaceResourceModel) (workspaceResourceModel, error) {
	str := func(key string) types.String {
		if v, ok := object[key].(string); ok && v != "" {
			return types.StringValue(v)
		}
		return types.StringNull()
	}
	cu, err := workspaceCuFromAPI(object)
	if err != nil {
		return workspaceResourceModel{}, err
	}
	ossBucket := types.StringNull()
	if v, ok := object["storage"].(string); ok && v != "" {
		ossBucket = types.StringValue(v)
	}
	// The tea-roa client decodes numbers as json.Number, int or float64
	// depending on the transport, so every numeric encoding must map back to
	// the documented epoch-millisecond string.
	createTime := types.StringNull()
	switch v := object["createTime"].(type) {
	case json.Number:
		createTime = types.StringValue(v.String())
	case float64:
		createTime = types.StringValue(strconv.FormatInt(int64(v), 10))
	case int:
		createTime = types.StringValue(strconv.Itoa(v))
	case int64:
		createTime = types.StringValue(strconv.FormatInt(v, 10))
	}
	model := workspaceResourceModel{
		Id:              str("workspaceId"),
		WorkspaceId:     str("workspaceId"),
		WorkspaceName:   str("workspaceName"),
		Cu:              cu,
		PaymentType:     str("paymentType"),
		OssBucket:       ossBucket,
		DlfCatalogId:    str("dlfCatalogId"),
		DlfType:         str("dlfType"),
		RamRoleName:     str("ramRoleName"),
		ResourceGroupId: str("resourceGroupId"),
		Tags:            sparkTagsReconciled(ctx, object["tags"], prior),
		Status:          str("workspaceStatus"),
		CreateTime:      createTime,
		RegionId:        str("regionId"),
		Timeouts: timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
			"create": types.StringType,
			"update": types.StringType,
			"delete": types.StringType,
		})},
	}
	if prior != nil {
		model.Timeouts = prior.Timeouts
	}
	return model, nil
}

// sparkTagsReconciled keeps the null-versus-empty distinction of the
// Optional+Computed tags attribute consistent between the plan and the state.
// A configuration that explicitly sets tags = {} plans a known empty map, so
// the final state must also be a known empty map: a null state value fails
// the apply with "Provider produced inconsistent result after apply" (HCL
// lifecycle run 58063, MR 31376074 head 0032fa96). GetWorkspace answers a
// workspace with no user tags by returning no tag array — or only system
// tags, which sparkTagsToMap filters out — and maps that to null, so the
// read-back falls back to a known empty map whenever the prior model already
// carries a known, non-null tags value: an explicit tags = {} on create, a
// tags = {} update after the last tag was untagged, and a refresh that keeps
// an applied empty map stable. A prior unknown (the configuration omitted
// tags) or null stays null so the omitted-tags behavior is unchanged, and a
// prior non-empty map whose tags disappeared server-side reads back as an
// honest empty map so the next apply re-adds the drifted tags.
func sparkTagsReconciled(ctx context.Context, raw interface{}, prior *workspaceResourceModel) types.Map {
	tags := sparkTagsToMap(ctx, raw)
	if !tags.IsNull() {
		return tags
	}
	if prior != nil && !prior.Tags.IsNull() && !prior.Tags.IsUnknown() {
		return types.MapValueMust(types.StringType, map[string]attr.Value{})
	}
	return tags
}

// workspaceCuFromAPI reads the reserved CU count. GetWorkspace returns
// resourceSpec as a JSON string such as {"cu":100}; both a string and an
// already-decoded object are accepted.
func workspaceCuFromAPI(object map[string]interface{}) (types.Int64, error) {
	raw, ok := object["resourceSpec"]
	if !ok || raw == nil {
		return types.Int64Null(), fmt.Errorf("the workspace response is missing expected field resourceSpec")
	}
	spec := map[string]interface{}{}
	switch v := raw.(type) {
	case string:
		if v == "" {
			return types.Int64Null(), fmt.Errorf("the workspace response carries an empty resourceSpec")
		}
		if err := json.Unmarshal([]byte(v), &spec); err != nil {
			return types.Int64Null(), fmt.Errorf("the workspace resourceSpec %q is not valid JSON: %w", v, err)
		}
	case map[string]interface{}:
		spec = v
	default:
		return types.Int64Null(), fmt.Errorf("the workspace resourceSpec has type %T instead of a JSON string", raw)
	}
	value, err := sparkInt64Value(spec["cu"])
	if err != nil {
		return types.Int64Null(), fmt.Errorf("the workspace resourceSpec carries an invalid cu: %w", err)
	}
	return types.Int64Value(value), nil
}

// workspaceModelWithoutUnknowns copies a create plan into the partial model
// persisted when the workspace was already created server-side but the
// follow-up wait or read failed: the attributes the failing path never
// resolved become null, because a persisted state cannot carry unknowns. The
// next plan refreshes the resource and fills them from GetWorkspace.
func workspaceModelWithoutUnknowns(plan workspaceResourceModel) workspaceResourceModel {
	partial := plan
	partial.Id = nullIfUnknownString(plan.Id)
	partial.WorkspaceId = nullIfUnknownString(plan.WorkspaceId)
	partial.PaymentType = nullIfUnknownString(plan.PaymentType)
	partial.OssBucket = nullIfUnknownString(plan.OssBucket)
	partial.DlfCatalogId = nullIfUnknownString(plan.DlfCatalogId)
	partial.DlfType = nullIfUnknownString(plan.DlfType)
	partial.ResourceGroupId = nullIfUnknownString(plan.ResourceGroupId)
	partial.Tags = nullIfUnknownMap(plan.Tags)
	partial.Status = nullIfUnknownString(plan.Status)
	partial.CreateTime = nullIfUnknownString(plan.CreateTime)
	partial.RegionId = nullIfUnknownString(plan.RegionId)
	return partial
}

func nullIfUnknownString(value types.String) types.String {
	if value.IsUnknown() {
		return types.StringNull()
	}
	return value
}

func nullIfUnknownMap(value types.Map) types.Map {
	if value.IsUnknown() {
		return types.MapNull(types.StringType)
	}
	return value
}
