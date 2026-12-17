package polardb

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const knowledgeBaseTypeName = "alicloud_polardb_knowledge_base"

// knowledgeBaseSearchModes are the retrieval modes CreateKnowledgeBase and
// UpdateKnowledgeBase document for SearchMode; balanced is the service default.
var knowledgeBaseSearchModes = []string{"balanced", "precise", "semantic", "knn", "rrf"}

// knowledgeBaseTypes are the knowledge base types CreateKnowledgeBase documents;
// PUBLIC is the service default and PERSONAL creates a personal knowledge base.
var knowledgeBaseTypes = []string{"PERSONAL", "PUBLIC"}

var (
	_ resource.Resource                = &knowledgeBaseResource{}
	_ resource.ResourceWithImportState = &knowledgeBaseResource{}
)

func NewKnowledgeBaseResource() resource.Resource {
	return &knowledgeBaseResource{}
}

type knowledgeBaseResource struct {
	fwadapt.ResourceBase
}

type knowledgeBaseResourceModel struct {
	Id                      types.String   `tfsdk:"id"`
	Timeouts                timeouts.Value `tfsdk:"timeouts"`
	KnowledgeSpaceId        types.String   `tfsdk:"knowledge_space_id"`
	Name                    types.String   `tfsdk:"name"`
	Description             types.String   `tfsdk:"description"`
	SearchMode              types.String   `tfsdk:"search_mode"`
	KnowledgeBaseType       types.String   `tfsdk:"knowledge_base_type"`
	SourceDeleteSyncEnabled types.Bool     `tfsdk:"source_delete_sync_enabled"`
	Status                  types.String   `tfsdk:"status"`
	ShardCount              types.Int64    `tfsdk:"shard_count"`
	TotalDocs               types.Int64    `tfsdk:"total_docs"`
	TotalSizeBytes          types.Int64    `tfsdk:"total_size_bytes"`
	BindingAppCount         types.Int64    `tfsdk:"binding_app_count"`
	CreationTime            types.String   `tfsdk:"creation_time"`
}

func (r *knowledgeBaseResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = knowledgeBaseTypeName
}

func (r *knowledgeBaseResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a PolarDB Knowledge Base resource.",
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
				Description: "The ID of the knowledge base. It is the same as `knowledge_base_id` returned by CreateKnowledgeBase (format: `pkb-xxxxx`).",
			},
			"knowledge_space_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The ID of the knowledge space that the knowledge base belongs to (format: `pks-xxxxx`).",
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the knowledge base.",
			},
			"description": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					// The service ignores an empty Description: an update to ""
					// is acknowledged but the attribute keeps its previous value,
					// and Terraform rejects planning a null or unknown value for
					// a known config value, so an explicit empty description
					// cannot converge. Reject it with guidance instead of
					// drifting or timing out.
					stringvalidator.LengthAtLeast(1),
				},
				Description: "The description of the knowledge base. The API ignores an empty description, so an existing description cannot be cleared: leave the field unset instead of setting it to an empty string.",
			},
			"search_mode": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(knowledgeBaseSearchModes...),
				},
				Description: "The retrieval mode of the knowledge base. Valid values: `balanced` (default), `precise`, `semantic`, `knn` and `rrf`.",
			},
			"knowledge_base_type": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(knowledgeBaseTypes...),
				},
				Description: "The type of the knowledge base. Valid values: `PUBLIC` (default) and `PERSONAL`. Changing this creates a new knowledge base.",
			},
			"source_delete_sync_enabled": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
				Description: "Whether deleting a source file also deletes its knowledge base documents. Default: `false`.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the knowledge base.",
			},
			"shard_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The number of shards in the knowledge base.",
			},
			"total_docs": schema.Int64Attribute{
				Computed:    true,
				Description: "The total number of documents in the knowledge base.",
			},
			"total_size_bytes": schema.Int64Attribute{
				Computed:    true,
				Description: "The total size of the knowledge base documents, in bytes.",
			},
			"binding_app_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The number of AI applications bound to the knowledge base.",
			},
			"creation_time": schema.StringAttribute{
				Computed:    true,
				Description: "The creation time of the knowledge base, in ISO 8601 format in UTC (e.g. `2025-03-25T09:37:10Z`).",
			},
		},
	}
}

// knowledgeBaseCreateRequest builds the CreateKnowledgeBase body. Optional fields that
// are not configured (unknown at plan time) are omitted so the service applies its own
// defaults (PUBLIC, balanced); every later Read fills them from the attribute response.
func knowledgeBaseCreateRequest(plan knowledgeBaseResourceModel) map[string]interface{} {
	request := map[string]interface{}{
		"KnowledgeSpaceId": plan.KnowledgeSpaceId.ValueString(),
		"Name":             plan.Name.ValueString(),
	}
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
		request["Description"] = plan.Description.ValueString()
	}
	if !plan.SearchMode.IsNull() && !plan.SearchMode.IsUnknown() {
		request["SearchMode"] = plan.SearchMode.ValueString()
	}
	if !plan.KnowledgeBaseType.IsNull() && !plan.KnowledgeBaseType.IsUnknown() {
		request["KnowledgeBaseType"] = plan.KnowledgeBaseType.ValueString()
	}
	if !plan.SourceDeleteSyncEnabled.IsNull() && !plan.SourceDeleteSyncEnabled.IsUnknown() {
		request["SourceDeleteSyncEnabled"] = plan.SourceDeleteSyncEnabled.ValueBool()
	}
	return request
}

func (r *knowledgeBaseResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan knowledgeBaseResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, knowledgeBaseTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	request := knowledgeBaseCreateRequest(plan)
	polarDBService := NewService(r.Meta())
	response, err := polarDBService.CreateKnowledgeBase(opCtx, request)
	var knowledgeBaseId string
	if err != nil {
		if !knowledgeBaseWriteOutcomeUnknown(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling CreateKnowledgeBase", knowledgeBaseTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, plan.KnowledgeSpaceId.ValueString(), "CreateKnowledgeBase", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		// Reconcile shares the operation deadline, but its candidates are only recovery
		// hints: without an operation identity, even one identical object may predate this
		// request and must not be adopted into a new resource's state.
		candidates, reconcileErr := polarDBService.knowledgeBaseCreateCandidates(opCtx, request)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: CreateKnowledgeBase outcome is unknown", knowledgeBaseTypeName),
			fmt.Sprintf("CreateKnowledgeBase failed with an outcome that cannot prove the request was rejected (%v). The follow-up lookup in KnowledgeSpaceId=%s for Name=%q returned candidates %v (lookup error: %v). Matching attributes do not prove that this request created them, so none was adopted. The knowledge base may exist: check DescribeKnowledgeBases for that name and import the intended object before retrying, or confirm it was not created.", err, plan.KnowledgeSpaceId.ValueString(), plan.Name.ValueString(), candidates, reconcileErr),
		)
		return
	} else {
		knowledgeBaseId, _ = response["KnowledgeBaseId"].(string)
		knowledgeBaseId = strings.TrimSpace(knowledgeBaseId)
		if knowledgeBaseId == "" {
			candidates, reconcileErr := polarDBService.knowledgeBaseCreateCandidates(opCtx, request)
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: CreateKnowledgeBase returned no usable KnowledgeBaseId", knowledgeBaseTypeName),
				fmt.Sprintf("The response did not contain a non-empty string KnowledgeBaseId, so the knowledge base cannot be tracked yet. KnowledgeSpaceId=%s, Name=%q; follow-up lookup candidates: %v, lookup error: %v. Candidates are not adopted because their attributes cannot prove this request created them. The knowledge base may exist: check DescribeKnowledgeBases for that name and import the intended object before retrying.", plan.KnowledgeSpaceId.ValueString(), plan.Name.ValueString(), candidates, reconcileErr),
			)
			return
		}
	}
	// Persist the ID as soon as it is validated, before the status wait and the
	// response mapping. Every later failure path must leave the created base trackable
	// so it can be imported or deleted; Terraform marks the resource as tainted when
	// Create returns an error with an ID.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(knowledgeBaseId))...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := polarDBService.knowledgeBaseWaitForActive(opCtx, knowledgeBaseId, operationTimeout)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for the knowledge base to become active", knowledgeBaseTypeName),
			errs.WrapErrorf(err, errs.IdMsg, knowledgeBaseId).Error(),
		)
		return
	}

	model, diags := knowledgeBaseState(ctx, object)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.Id = types.StringValue(knowledgeBaseId)
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *knowledgeBaseResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state knowledgeBaseResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		return
	}

	polarDBService := NewService(r.Meta())
	object, err := polarDBService.DescribeKnowledgeBaseAttributeContext(ctx, id)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeKnowledgeBaseAttribute", knowledgeBaseTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DescribeKnowledgeBaseAttribute", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model, diags := knowledgeBaseState(ctx, object)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Keep the original state Id: the attribute response round-trips the same value,
	// but the create-time value remains authoritative if the response is malformed.
	model.Id = state.Id
	model.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// knowledgeBaseUpdateRequest builds the UpdateKnowledgeBase body from the plan and the
// prior state. UpdateKnowledgeBase accepts only Name, Description, SearchMode and
// SourceDeleteSyncEnabled, so a field that did not change is omitted and keeps its
// current service value; KnowledgeSpaceId and KnowledgeBaseType are create-only and are
// enforced as replacement by the schema. A plan value that is null or unknown (the user
// removed the field from the configuration) is also omitted: it carries no new value to
// send, and the API has no "reset to default" semantics for these fields.
func knowledgeBaseUpdateRequest(plan, state knowledgeBaseResourceModel) (map[string]interface{}, bool) {
	request := map[string]interface{}{
		"KnowledgeBaseId": plan.Id.ValueString(),
	}
	update := false
	if !plan.Name.IsNull() && !plan.Name.IsUnknown() && plan.Name != state.Name {
		update = true
		request["Name"] = plan.Name.ValueString()
	}
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() && plan.Description != state.Description {
		update = true
		request["Description"] = plan.Description.ValueString()
	}
	if !plan.SearchMode.IsNull() && !plan.SearchMode.IsUnknown() && plan.SearchMode != state.SearchMode {
		update = true
		request["SearchMode"] = plan.SearchMode.ValueString()
	}
	if !plan.SourceDeleteSyncEnabled.IsNull() && !plan.SourceDeleteSyncEnabled.IsUnknown() && plan.SourceDeleteSyncEnabled != state.SourceDeleteSyncEnabled {
		update = true
		request["SourceDeleteSyncEnabled"] = plan.SourceDeleteSyncEnabled.ValueBool()
	}
	return request, update
}

func (r *knowledgeBaseResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan knowledgeBaseResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state knowledgeBaseResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, knowledgeBaseTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	id := plan.Id.ValueString()
	request, update := knowledgeBaseUpdateRequest(plan, state)

	polarDBService := NewService(r.Meta())
	var object map[string]interface{}
	var err error
	if update {
		_, err = polarDBService.UpdateKnowledgeBase(opCtx, request)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling UpdateKnowledgeBase", knowledgeBaseTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "UpdateKnowledgeBase", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		// UpdateKnowledgeBase acknowledges without a completion token; wait for the
		// described attributes to settle to the requested values so the state written
		// here cannot lag behind the plan.
		object, err = polarDBService.knowledgeBaseWaitForUpdated(opCtx, id, request, operationTimeout)
	} else {
		object, err = polarDBService.DescribeKnowledgeBaseAttributeContext(opCtx, id)
	}
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update: calling DescribeKnowledgeBaseAttribute", knowledgeBaseTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DescribeKnowledgeBaseAttribute", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model, diags := knowledgeBaseState(ctx, object)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.Id = types.StringValue(id)
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *knowledgeBaseResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state knowledgeBaseResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, knowledgeBaseTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	id := state.Id.ValueString()
	polarDBService := NewService(r.Meta())
	request := map[string]interface{}{
		"KnowledgeBaseId": id,
	}
	_, err := polarDBService.DeleteKnowledgeBase(opCtx, request)
	if err != nil {
		// Either not-exists spelling (the Delete contract publishes
		// InvalidKnowledgeBase.NotFound, the model declares InvalidKnowledgeBaseId.NotFound)
		// means the base is already gone.
		if IsKnowledgeBaseNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteKnowledgeBase", knowledgeBaseTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DeleteKnowledgeBase", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	// DeleteKnowledgeBase only accepts the request; poll until the attribute read
	// reports the base gone so Terraform does not release the knowledge space while
	// the base still exists.
	if waitErr := polarDBService.knowledgeBaseWaitForDeleted(opCtx, id, operationTimeout); waitErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the knowledge base to disappear", knowledgeBaseTypeName),
			errs.WrapErrorf(waitErr, errs.IdMsg, id).Error(),
		)
		return
	}
}

func (r *knowledgeBaseResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// knowledgeBaseString maps a response value to a types.String. A missing field reads
// as nil and maps to null, and an empty string round-trips as "" so a service that
// stores an empty value is reflected faithfully instead of differing from the null
// state on every plan.
func knowledgeBaseString(raw interface{}) types.String {
	if raw == nil {
		return types.StringNull()
	}
	if s, ok := raw.(string); ok {
		return types.StringValue(s)
	}
	return types.StringValue(fmt.Sprint(raw))
}

// knowledgeBaseInt64 maps a response number to a types.Int64; nil maps to null.
func knowledgeBaseInt64(raw interface{}) types.Int64 {
	if raw == nil {
		return types.Int64Null()
	}
	switch v := raw.(type) {
	case json.Number:
		parsed, err := v.Int64()
		if err == nil {
			return types.Int64Value(parsed)
		}
		return types.Int64Null()
	case float64:
		return types.Int64Value(int64(v))
	case int64:
		return types.Int64Value(v)
	case int:
		return types.Int64Value(int64(v))
	default:
		var parsed int64
		if _, err := fmt.Sscanf(fmt.Sprint(v), "%d", &parsed); err == nil {
			return types.Int64Value(parsed)
		}
		return types.Int64Null()
	}
}

// knowledgeBaseBool maps a response boolean to a types.Bool; nil maps to null.
func knowledgeBaseBool(raw interface{}) types.Bool {
	if raw == nil {
		return types.BoolNull()
	}
	if b, ok := raw.(bool); ok {
		return types.BoolValue(b)
	}
	return types.BoolNull()
}

// knowledgeBaseState maps a DescribeKnowledgeBaseAttribute response object to the
// resource model. The attribute contract returns every writable field, so the mapped
// model is authoritative for Optional+Computed values.
func knowledgeBaseState(ctx context.Context, object map[string]interface{}) (knowledgeBaseResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	model := knowledgeBaseResourceModel{
		Id:                      knowledgeBaseString(object["KnowledgeBaseId"]),
		KnowledgeSpaceId:        knowledgeBaseString(object["KnowledgeSpaceId"]),
		Name:                    knowledgeBaseString(object["Name"]),
		Description:             knowledgeBaseString(object["Description"]),
		SearchMode:              knowledgeBaseString(object["SearchMode"]),
		KnowledgeBaseType:       knowledgeBaseString(object["KnowledgeBaseType"]),
		SourceDeleteSyncEnabled: knowledgeBaseBool(object["SourceDeleteSyncEnabled"]),
		Status:                  knowledgeBaseString(object["Status"]),
		ShardCount:              knowledgeBaseInt64(object["ShardCount"]),
		TotalDocs:               knowledgeBaseInt64(object["TotalDocs"]),
		TotalSizeBytes:          knowledgeBaseInt64(object["TotalSizeBytes"]),
		BindingAppCount:         knowledgeBaseInt64(object["BindingAppCount"]),
		CreationTime:            knowledgeBaseString(object["CreationTime"]),
	}
	return model, diags
}
