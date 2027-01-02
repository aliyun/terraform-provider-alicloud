package apig

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	tea "github.com/alibabacloud-go/tea/tea"
	sdkErrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const (
	pluginAttachmentTypeName = "alicloud_apig_plugin_attachment"

	// pluginAttachmentTimeout is the default operation timeout used when the
	// timeouts block leaves a lifecycle unset.
	pluginAttachmentTimeout      = 5 * time.Minute
	pluginAttachmentPollInterval = 5 * time.Second
	// pluginAttachmentCreateJoinGrace bounds how long Create waits for an
	// abandoned in-flight create attempt to settle before classifying the
	// outcome or reading back.
	pluginAttachmentCreateJoinGrace = 10 * time.Second
)

// pluginAttachmentTimeoutAttrTypes mirrors the attributes of the timeouts
// block declared in the schema.
var pluginAttachmentTimeoutAttrTypes = map[string]attr.Type{
	"create": types.StringType,
	"read":   types.StringType,
	"update": types.StringType,
	"delete": types.StringType,
}

func pluginAttachmentNullTimeouts() timeouts.Value {
	return timeouts.Value{Object: types.ObjectNull(pluginAttachmentTimeoutAttrTypes)}
}

// pluginAttachmentAttachResourceTypes is the attachResourceType value set of
// CreatePluginAttachment.
var pluginAttachmentAttachResourceTypes = []string{"HttpApi", "Operation", "GatewayRoute", "Gateway", "GatewayDomain"}

var (
	_ resource.Resource                     = (*pluginAttachmentResource)(nil)
	_ resource.ResourceWithImportState      = (*pluginAttachmentResource)(nil)
	_ resource.ResourceWithConfigValidators = (*pluginAttachmentResource)(nil)
)

func NewPluginAttachmentResource() resource.Resource {
	return &pluginAttachmentResource{}
}

type pluginAttachmentResource struct {
	fwadapt.ResourceBase
}

type pluginAttachmentResourceModel struct {
	Timeouts                timeouts.Value `tfsdk:"timeouts"`
	Id                      types.String   `tfsdk:"id"`
	PluginId                types.String   `tfsdk:"plugin_id"`
	PluginConfig            types.String   `tfsdk:"plugin_config"`
	PluginConfigPlaintext   types.String   `tfsdk:"plugin_config_plaintext"`
	GatewayId               types.String   `tfsdk:"gateway_id"`
	AttachResourceType      types.String   `tfsdk:"attach_resource_type"`
	EnvironmentId           types.String   `tfsdk:"environment_id"`
	AttachResourceIds       types.List     `tfsdk:"attach_resource_ids"`
	Enable                  types.Bool     `tfsdk:"enable"`
	AttachResourceId        types.String   `tfsdk:"attach_resource_id"`
	AttachResourceNames     types.List     `tfsdk:"attach_resource_names"`
	AttachResourceParentIds types.List     `tfsdk:"attach_resource_parent_ids"`
	PluginClassInfo         types.List     `tfsdk:"plugin_class_info"`
}

func pluginAttachmentClassInfoObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"name":             types.StringType,
		"type":             types.StringType,
		"execute_stage":    types.StringType,
		"execute_priority": types.StringType,
	}}
}

func (r *pluginAttachmentResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = pluginAttachmentTypeName
}

func (r *pluginAttachmentResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		resourcevalidator.Conflicting(
			path.MatchRoot("plugin_config"),
			path.MatchRoot("plugin_config_plaintext"),
		),
	}
}

func (r *pluginAttachmentResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an APIG plugin attachment resource that attaches a plugin to gateway resources within one environment.",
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
				Description: "The ID of the plugin attachment.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"plugin_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the plugin to attach. The plugin must belong to the same gateway as `gateway_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"gateway_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the gateway instance the plugin is attached to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"attach_resource_type": schema.StringAttribute{
				Required:    true,
				Description: "The type of the attachment targets in `attach_resource_ids`. Valid values: `HttpApi`, `Operation`, `GatewayRoute`, `Gateway`, `GatewayDomain`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(pluginAttachmentAttachResourceTypes...),
				},
			},
			"environment_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the APIG environment the attachment belongs to. The API read-back does not report the environment of `Gateway` and `GatewayDomain` attachments, so an imported attachment of those types carries no stored `environment_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"attach_resource_ids": schema.ListAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "The IDs of the resources the plugin is attached to. The resource type of every ID is declared by `attach_resource_type`; the list must contain at least one ID and can be changed in place.",
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
				},
			},
			"plugin_config": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Sensitive:   true,
				Description: "The base64-encoded plugin configuration. Mutually exclusive with `plugin_config_plaintext`. Omit both to use the plugin class default or keep the stored configuration; the value reported by the API is stored in the state. Set it to an explicit empty string to clear the remote configuration; the empty value is preserved in the state so the write/read round trip stays stable.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					pluginConfigPlanModifier{},
				},
			},
			"plugin_config_plaintext": schema.StringAttribute{
				Optional:    true,
				Description: "The plugin configuration in plain text, mutually exclusive with `plugin_config`. The provider base64-encodes the value into the `pluginConfig` field of the API request, and the encoded value reported by the API is stored in `plugin_config`, so the plan shows the configuration changes in plain text while `plugin_config` keeps holding the masked value. Use this attribute instead of `plugin_config` only when the configuration carries no secret: the plain text is stored in the Terraform state and shown in the plan. Removing the attribute from the configuration keeps the stored configuration; set it to an explicit empty string to clear the remote configuration. The provider never populates this attribute from the API read-back, so declare it again after an import to keep managing the configuration through this attribute.",
			},
			"enable": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the plugin attachment is enabled. Defaults to `false` on the server when omitted, so an attachment created without this attribute is disabled and the plugin rules do not take effect on the attached resources. Set it to `true` to enable the attachment. Removing the attribute from the configuration keeps the stored value unchanged.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"attach_resource_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the first attachment target, reported by the API.",
			},
			"attach_resource_names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "The names of the attachment targets, reported by the API.",
			},
			"attach_resource_parent_ids": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "The parent resource IDs of the attachment targets, for example the HTTP API ID of an attached operation, reported by the API.",
			},
			"plugin_class_info": schema.ListAttribute{
				Computed:    true,
				ElementType: pluginAttachmentClassInfoObjectType(),
				Description: "The plugin class information of the attached plugin. Each item contains `name`, `type`, `execute_stage` and `execute_priority`.",
			},
		},
	}
}

func (r *pluginAttachmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan pluginAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := pluginAttachmentValidatePlan(plan); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: invalid configuration", pluginAttachmentTypeName), err.Error())
		return
	}
	if err := pluginAttachmentValidateResolvedConfig(plan); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: invalid configuration", pluginAttachmentTypeName), err.Error())
		return
	}
	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, pluginAttachmentTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	attachResourceIds, diags := pluginAttachmentStringList(opCtx, plan.AttachResourceIds)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if len(attachResourceIds) == 0 {
		resp.Diagnostics.AddAttributeError(
			path.Root("attach_resource_ids"),
			fmt.Sprintf("Creating %s: invalid attach_resource_ids", pluginAttachmentTypeName),
			"at least one attachment target ID is required.",
		)
		return
	}

	body := map[string]interface{}{
		"pluginId":           plan.PluginId.ValueString(),
		"gatewayId":          plan.GatewayId.ValueString(),
		"attachResourceType": plan.AttachResourceType.ValueString(),
		"environmentId":      plan.EnvironmentId.ValueString(),
		"attachResourceIds":  attachResourceIds,
	}
	if config, ok := pluginAttachmentPlannedConfig(plan); ok {
		body["pluginConfig"] = config
	}
	if !plan.Enable.IsNull() && !plan.Enable.IsUnknown() {
		body["enable"] = plan.Enable.ValueBool()
	}

	// CreatePluginAttachment carries no idempotency token, so the conservative
	// NonIdempotentWritePolicy governs retries: only pre-execution rejections
	// (429 Throttling and the declared 409 Conflict.AppClusterIsAlreadyInChanging)
	// are retried, while the contract transient 500 InternalError or a
	// transport/timeout error fails fast instead of risking a duplicate
	// attachment, and autoRetry=false keeps helper.RetryWithPolicy the single
	// owner of retries. A 5xx or lost response leaves the server-side outcome
	// unknown because the attachment may have been committed before the error,
	// so the error path runs the same filter-and-target read-back as the
	// success-without-id path and adopts a unique match; otherwise it names the
	// filters to inspect an orphan. The POST itself is bound to the operation
	// context through RoaWithContext, so a timeout or cancellation aborts the
	// in-flight HTTP exchange instead of leaving it running concurrently with the
	// read-back, and the join below waits for it to settle before the read-back
	// snapshot is taken.
	createPolicy := helper.NonIdempotentWritePolicy().WithExtraCodes("Conflict.AppClusterIsAlreadyInChanging")
	var createResponseLost atomic.Bool
	var createInFlight pluginAttachmentInFlightWrite
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), createPolicy, func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		finish := createInFlight.begin()
		callResponse, callErr := r.Meta().RoaWithContext(opCtx, "POST", pluginAttachmentProduct, pluginAttachmentAPIVersion, pluginAttachmentPath, nil, nil, body)
		if callErr != nil && pluginAttachmentCreateResponseLost(callErr) {
			createResponseLost.Store(true)
		}
		finish(callResponse, callErr)
		return callResponse, callErr
	})
	if err != nil {
		// Wait for an abandoned attempt to settle before classifying the outcome
		// or reading back: the read-back must be a snapshot taken after the last
		// dispatched write returned. A write that settled successfully within the
		// grace is this create's authoritative result.
		if joinedResponse, joinedErr, settled := createInFlight.join(pluginAttachmentCreateJoinGrace); settled {
			if joinedErr == nil && joinedResponse != nil {
				response, err = joinedResponse, nil
			} else if joinedErr != nil {
				err = joinedErr
			}
		}
	}
	logs.AddDebug(pluginAttachmentPath, pluginAttachmentRedactLogMap(response), pluginAttachmentRedactLogMap(body))

	var id string
	if err != nil {
		if !pluginAttachmentCreateOutcomeUnknown(err, createResponseLost.Load(), createPolicy) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling CreatePluginAttachment", pluginAttachmentTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, pluginAttachmentTypeName, pluginAttachmentPath, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		// The write outcome is unknown: a transient 500 or an abandoned or
		// transport-failed request may have created the attachment even though
		// this call saw an error. Read back by the configured filters and
		// targets; a unique match is adopted so the created attachment is not
		// orphaned and a later apply cannot duplicate it.
		recovered, lookupErr := pluginAttachmentFindCreated(opCtx, r.Meta(), plan, attachResourceIds)
		if lookupErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling CreatePluginAttachment", pluginAttachmentTypeName),
				fmt.Sprintf("%s; a 500 InternalError or lost response may still have created the attachment, so the write result is unknown and the read-back search failed: %s. An attachment may exist for plugin %q on gateway %q in environment %q with targets %v; inspect ListPluginAttachments with those filters and import or remove it before applying again.",
					errs.WrapErrorf(err, errs.DefaultErrorMsg, pluginAttachmentTypeName, pluginAttachmentPath, errs.AlibabaCloudSdkGoERROR).Error(),
					lookupErr, plan.PluginId.ValueString(), plan.GatewayId.ValueString(), plan.EnvironmentId.ValueString(), attachResourceIds),
			)
			return
		}
		if recovered == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling CreatePluginAttachment", pluginAttachmentTypeName),
				fmt.Sprintf("%s; the write result is unknown because a 500 InternalError or lost response may still have created the attachment, and ListPluginAttachments reports no single attachment for plugin %q on gateway %q in environment %q with targets %v. Inspect ListPluginAttachments with those filters and import or remove any orphan before applying again.",
					errs.WrapErrorf(err, errs.DefaultErrorMsg, pluginAttachmentTypeName, pluginAttachmentPath, errs.AlibabaCloudSdkGoERROR).Error(),
					plan.PluginId.ValueString(), plan.GatewayId.ValueString(), plan.EnvironmentId.ValueString(), attachResourceIds),
			)
			return
		}
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Creating %s: adopted attachment %s after an unknown create result", pluginAttachmentTypeName, recovered),
			fmt.Sprintf("CreatePluginAttachment failed with an unknown outcome (%s), but ListPluginAttachments reports a unique attachment %s for plugin %q on gateway %q in environment %q with targets %v. The attachment was adopted into the state; run terraform refresh or apply again to reconcile any remaining difference.",
				errs.WrapErrorf(err, errs.DefaultErrorMsg, pluginAttachmentTypeName, pluginAttachmentPath, errs.AlibabaCloudSdkGoERROR).Error(),
				recovered, plan.PluginId.ValueString(), plan.GatewayId.ValueString(), plan.EnvironmentId.ValueString(), attachResourceIds),
		)
		id = recovered
	} else {
		id = pluginAttachmentIDFromObject(pluginAttachmentResponseData(response))
		if id == "" {
			// The write already committed remotely, so the identity must be kept
			// when it can be resolved: an empty id with no persisted state would
			// leave an orphan that refresh and destroy can never reach. A unique
			// match on the configured filters and targets recovers the id; an
			// ambiguous or absent match fails with the exact filters to inspect
			// instead of deleting anything.
			recovered, recoverErr := pluginAttachmentFindCreated(opCtx, r.Meta(), plan, attachResourceIds)
			if recoverErr != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: CreatePluginAttachment returned no id and the read-back search failed", pluginAttachmentTypeName),
					fmt.Sprintf("CreatePluginAttachment succeeded but returned no pluginAttachmentId, and searching for the created attachment failed: %s. An attachment may exist for plugin %q on gateway %q in environment %q; inspect ListPluginAttachments with those filters before deleting anything.",
						recoverErr, plan.PluginId.ValueString(), plan.GatewayId.ValueString(), plan.EnvironmentId.ValueString()),
				)
				return
			}
			if recovered == "" {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: CreatePluginAttachment returned no id", pluginAttachmentTypeName),
					fmt.Sprintf("CreatePluginAttachment succeeded but returned no pluginAttachmentId, and the created attachment could not be resolved uniquely. An attachment may exist for plugin %q on gateway %q in environment %q with targets %v; inspect ListPluginAttachments with those filters and delete the orphan manually if it is not managed elsewhere.",
						plan.PluginId.ValueString(), plan.GatewayId.ValueString(), plan.EnvironmentId.ValueString(), attachResourceIds),
				)
				return
			}
			id = recovered
		}
	}

	object, err := pluginAttachmentWaitForAttachment(opCtx, r.Meta(), id, time.Until(deadline), plan)
	if err != nil {
		// Keep the created ID in state so the attachment stays trackable when
		// the read-back fails or does not converge.
		plan.Id = types.StringValue(id)
		plan = pluginAttachmentSettlePlanUnknowns(plan)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: calling GetPluginAttachment", pluginAttachmentTypeName),
			err.Error(),
		)
		return
	}
	if object == nil {
		// Keep the created ID in state so the attachment stays trackable when
		// the read-back lags; the next refresh reconciles it.
		plan.Id = types.StringValue(id)
		plan = pluginAttachmentSettlePlanUnknowns(plan)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Creating %s: attachment %s is not visible yet", pluginAttachmentTypeName, id),
			"CreatePluginAttachment succeeded but the attachment cannot be read back yet. Run terraform refresh to re-read it.",
		)
		return
	}

	model := pluginAttachmentStateFromObject(ctx, object, plan)
	// An apply must persist no unknown values: when the API omits an
	// optional+computed field, the planned unknown settles to null and the
	// next refresh reconciles it.
	model = pluginAttachmentSettlePlanUnknowns(model)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *pluginAttachmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state pluginAttachmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		return
	}
	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, pluginAttachmentTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	object, err := NewService(r.Meta()).DescribeApigPluginAttachment(opCtx, id)
	if err != nil {
		if errs.NotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetPluginAttachment", pluginAttachmentTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetPluginAttachment", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model := pluginAttachmentStateFromObject(ctx, object, state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *pluginAttachmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan pluginAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state pluginAttachmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := plan.Id.ValueString()
	if id == "" {
		id = state.Id.ValueString()
	}
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: missing id", pluginAttachmentTypeName),
			"cannot update the plugin attachment without an id",
		)
		return
	}
	if err := pluginAttachmentValidatePlan(plan); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: invalid configuration", pluginAttachmentTypeName), err.Error())
		return
	}
	if err := pluginAttachmentValidateResolvedConfig(plan); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: invalid configuration", pluginAttachmentTypeName), err.Error())
		return
	}
	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, pluginAttachmentTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	attachResourceIds, diags := pluginAttachmentStringList(opCtx, plan.AttachResourceIds)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := map[string]interface{}{
		"attachResourceIds": attachResourceIds,
	}
	// UpdatePluginAttachment replaces the mutable fields, so an omitted
	// optional+computed attribute must send the value planned from the prior
	// state (kept unchanged) instead of being left out, which the API would
	// treat as clearing it.
	if !plan.Enable.IsNull() && !plan.Enable.IsUnknown() {
		body["enable"] = plan.Enable.ValueBool()
	}
	if config, ok := pluginAttachmentPlannedConfig(plan); ok {
		body["pluginConfig"] = config
	}

	action := fmt.Sprintf("%s/%s", pluginAttachmentPath, id)
	// UpdatePluginAttachment targets one attachment by id, so the idempotent
	// DefaultWritePolicy governs retries; autoRetry=false keeps
	// helper.RetryWithPolicy the single owner of retries.
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultWritePolicy().WithExtraCodes("Conflict.AppClusterIsAlreadyInChanging"), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return r.Meta().RoaWithContext(opCtx, "PUT", pluginAttachmentProduct, pluginAttachmentAPIVersion, action, nil, nil, body)
	})
	logs.AddDebug(action, pluginAttachmentRedactLogMap(response), pluginAttachmentRedactLogMap(body))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdatePluginAttachment", pluginAttachmentTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	object, err := pluginAttachmentWaitForAttachment(opCtx, r.Meta(), id, time.Until(deadline), plan)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: waiting for attachment %s to converge", pluginAttachmentTypeName, id),
			err.Error(),
		)
		return
	}
	if object == nil {
		plan.Id = types.StringValue(id)
		plan = pluginAttachmentSettlePlanUnknowns(plan)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Updating %s: attachment %s is not visible yet", pluginAttachmentTypeName, id),
			"UpdatePluginAttachment succeeded but the attachment cannot be read back yet. Run terraform refresh to re-read it.",
		)
		return
	}

	model := pluginAttachmentStateFromObject(ctx, object, plan)
	model = pluginAttachmentSettlePlanUnknowns(model)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *pluginAttachmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state pluginAttachmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		return
	}
	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, pluginAttachmentTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	action := fmt.Sprintf("%s/%s", pluginAttachmentPath, id)
	// DeletePluginAttachment deletes one attachment by id; deleting an absent
	// attachment is a no-op, so the idempotent DefaultWritePolicy governs retries.
	_, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultWritePolicy().WithExtraCodes("Conflict.AppClusterIsAlreadyInChanging"), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return r.Meta().RoaWithContext(opCtx, "DELETE", pluginAttachmentProduct, pluginAttachmentAPIVersion, action, nil, nil, nil)
	})
	if err != nil {
		if errs.NotFoundError(err) || errs.IsExpectedErrors(err, pluginAttachmentNotFoundCodes) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeletePluginAttachment", pluginAttachmentTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	if err := pluginAttachmentWaitForDeletion(opCtx, r.Meta(), id, time.Until(deadline)); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for attachment %s to disappear", pluginAttachmentTypeName, id),
			err.Error(),
		)
	}
}

func (r *pluginAttachmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func pluginAttachmentValidatePlan(plan pluginAttachmentResourceModel) error {
	if plan.PluginId.ValueString() == "" {
		return fmt.Errorf("`plugin_id` must not be empty")
	}
	if plan.GatewayId.ValueString() == "" {
		return fmt.Errorf("`gateway_id` must not be empty")
	}
	if plan.AttachResourceType.ValueString() == "" {
		return fmt.Errorf("`attach_resource_type` must not be empty")
	}
	if plan.EnvironmentId.ValueString() == "" {
		return fmt.Errorf("`environment_id` must not be empty")
	}
	return nil
}

func pluginAttachmentStringList(ctx context.Context, value types.List) ([]string, diag.Diagnostics) {
	result := make([]string, 0)
	if value.IsNull() || value.IsUnknown() {
		return result, nil
	}
	diags := value.ElementsAs(ctx, &result, false)
	return result, diags
}

func pluginAttachmentEncodePlaintextConfig(plaintext string) string {
	return base64.StdEncoding.EncodeToString([]byte(plaintext))
}

// pluginAttachmentPlannedConfig returns the pluginConfig value a write sends
// and a read-back must report: the encoded plugin_config_plaintext when that
// attribute declares the configuration, otherwise the stored or configured
// base64 value of plugin_config.
func pluginAttachmentPlannedConfig(plan pluginAttachmentResourceModel) (string, bool) {
	if !plan.PluginConfigPlaintext.IsNull() && !plan.PluginConfigPlaintext.IsUnknown() {
		return pluginAttachmentEncodePlaintextConfig(plan.PluginConfigPlaintext.ValueString()), true
	}
	if !plan.PluginConfig.IsNull() && !plan.PluginConfig.IsUnknown() {
		return plan.PluginConfig.ValueString(), true
	}
	return "", false
}

// pluginAttachmentValidateResolvedConfig rejects a resolved plan whose
// plugin_config and plugin_config_plaintext both carry known but different
// configurations, for example when lifecycle.ignore_changes pins plugin_config
// while plugin_config_plaintext changes. The write is refused before any
// request is sent instead of diverging from the planned configuration.
func pluginAttachmentValidateResolvedConfig(plan pluginAttachmentResourceModel) error {
	if plan.PluginConfig.IsNull() || plan.PluginConfig.IsUnknown() ||
		plan.PluginConfigPlaintext.IsNull() || plan.PluginConfigPlaintext.IsUnknown() {
		return nil
	}
	if plan.PluginConfig.ValueString() != pluginAttachmentEncodePlaintextConfig(plan.PluginConfigPlaintext.ValueString()) {
		return fmt.Errorf("`plugin_config` and `plugin_config_plaintext` resolve to different configuration values; remove `plugin_config` (or its `ignore_changes` entry) or align it with `plugin_config_plaintext`")
	}
	return nil
}

type pluginConfigPlanModifier struct{}

func (m pluginConfigPlanModifier) Description(_ context.Context) string {
	return "Sets the planned plugin_config to the base64-encoded plugin_config_plaintext when that attribute supplies the configuration."
}

func (m pluginConfigPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m pluginConfigPlanModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	resp.PlanValue = req.PlanValue
	var plaintext types.String
	diags := req.Plan.GetAttribute(ctx, path.Root("plugin_config_plaintext"), &plaintext)
	resp.Diagnostics.Append(diags...)
	if diags.HasError() || plaintext.IsNull() {
		return
	}
	if plaintext.IsUnknown() {
		if req.ConfigValue.IsNull() {
			resp.PlanValue = types.StringUnknown()
		}
		return
	}
	encoded := pluginAttachmentEncodePlaintextConfig(plaintext.ValueString())
	if !req.ConfigValue.IsNull() && !req.ConfigValue.IsUnknown() && req.ConfigValue.ValueString() != encoded {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Invalid %s configuration", pluginAttachmentTypeName),
			"`plugin_config` and `plugin_config_plaintext` resolve to different configuration values; remove `plugin_config` (or its `ignore_changes` entry) or align it with `plugin_config_plaintext`",
		)
		return
	}
	resp.PlanValue = types.StringValue(encoded)
}

// pluginAttachmentSettlePlanUnknowns settles the attributes a plan cannot know
// yet to their known null so a state persisted without a read-back carries no
// unknown values; the next refresh fills them.
func pluginAttachmentSettlePlanUnknowns(plan pluginAttachmentResourceModel) pluginAttachmentResourceModel {
	if plan.PluginConfig.IsUnknown() {
		plan.PluginConfig = types.StringNull()
	}
	if plan.PluginConfigPlaintext.IsUnknown() {
		plan.PluginConfigPlaintext = types.StringNull()
	}
	if plan.Enable.IsUnknown() {
		plan.Enable = types.BoolNull()
	}
	if plan.AttachResourceId.IsUnknown() {
		plan.AttachResourceId = types.StringNull()
	}
	if plan.AttachResourceNames.IsUnknown() {
		plan.AttachResourceNames = types.ListNull(types.StringType)
	}
	if plan.AttachResourceParentIds.IsUnknown() {
		plan.AttachResourceParentIds = types.ListNull(types.StringType)
	}
	if plan.PluginClassInfo.IsUnknown() {
		plan.PluginClassInfo = types.ListNull(pluginAttachmentClassInfoObjectType())
	}
	return plan
}

func pluginAttachmentResponseData(response map[string]interface{}) map[string]interface{} {
	data, _ := response["data"].(map[string]interface{})
	return data
}

func pluginAttachmentIDFromObject(object map[string]interface{}) string {
	id, _ := object["pluginAttachmentId"].(string)
	return id
}

func pluginAttachmentStateFromObject(ctx context.Context, object map[string]interface{}, prior pluginAttachmentResourceModel) pluginAttachmentResourceModel {
	model := prior
	if model.Timeouts.Object.IsNull() {
		model.Timeouts = pluginAttachmentNullTimeouts()
	}

	if id := pluginAttachmentIDFromObject(object); id != "" {
		model.Id = types.StringValue(id)
	}

	attachResourceIds, attachResourceNames, attachResourceType := pluginAttachmentResourceInfos(object)
	if len(attachResourceIds) > 0 {
		if priorIds, diags := pluginAttachmentStringList(ctx, prior.AttachResourceIds); !diags.HasError() {
			attachResourceIds, attachResourceNames = pluginAttachmentAlignOrder(attachResourceIds, attachResourceNames, priorIds)
		}
		model.AttachResourceIds = pluginAttachmentListValue(ctx, attachResourceIds)
		model.AttachResourceId = types.StringValue(attachResourceIds[0])
	} else {
		model.AttachResourceId = types.StringNull()
		if prior.AttachResourceIds.IsNull() || prior.AttachResourceIds.IsUnknown() {
			model.AttachResourceIds = types.ListNull(types.StringType)
		}
	}
	if len(attachResourceNames) > 0 {
		model.AttachResourceNames = pluginAttachmentListValue(ctx, attachResourceNames)
	} else {
		model.AttachResourceNames = types.ListNull(types.StringType)
	}
	if attachResourceType != "" {
		model.AttachResourceType = types.StringValue(attachResourceType)
	}

	parentIds := make([]string, 0)
	if parentResourceInfo, ok := object["parentResourceInfo"].(map[string]interface{}); ok {
		if apiInfo, ok := parentResourceInfo["apiInfo"].(map[string]interface{}); ok {
			if v, _ := apiInfo["httpApiId"].(string); v != "" {
				parentIds = append(parentIds, v)
			}
		}
	}
	if len(parentIds) > 0 {
		model.AttachResourceParentIds = pluginAttachmentListValue(ctx, parentIds)
	} else {
		model.AttachResourceParentIds = types.ListNull(types.StringType)
	}

	environmentId, gatewayId := pluginAttachmentEnvironmentInfo(object)
	if environmentId != "" {
		model.EnvironmentId = types.StringValue(environmentId)
	}
	if gatewayId != "" {
		model.GatewayId = types.StringValue(gatewayId)
	}

	if v, _ := object["pluginId"].(string); v != "" {
		model.PluginId = types.StringValue(v)
	}
	if raw, ok := object["pluginConfig"]; ok {
		config, _ := raw.(string)
		model.PluginConfig = types.StringValue(config)
	} else {
		// An absent pluginConfig means the remote configuration is cleared; keep
		// the empty string instead of null so an explicit empty configuration in
		// the plan matches the state instead of showing a permanent diff.
		model.PluginConfig = types.StringValue("")
	}
	model.Enable = types.BoolValue(false)
	if v, ok := object["enable"].(bool); ok {
		model.Enable = types.BoolValue(v)
	}

	model.PluginClassInfo = pluginAttachmentClassInfoList(object["pluginClassInfo"])
	return model
}

func pluginAttachmentEnvironmentInfo(object map[string]interface{}) (string, string) {
	environmentId := ""
	gatewayId := ""
	if environmentInfo, ok := object["environmentInfo"].(map[string]interface{}); ok {
		environmentId, _ = environmentInfo["environmentId"].(string)
		if gatewayInfo, ok := environmentInfo["gatewayInfo"].(map[string]interface{}); ok {
			gatewayId, _ = gatewayInfo["gatewayId"].(string)
		}
	}
	if environmentId == "" {
		environmentId, _ = object["environmentId"].(string)
	}
	if gatewayId == "" {
		if gatewayInfo, ok := object["gatewayInfo"].(map[string]interface{}); ok {
			gatewayId, _ = gatewayInfo["gatewayId"].(string)
		}
	}
	if gatewayId == "" {
		gatewayId, _ = object["gatewayId"].(string)
	}
	return environmentId, gatewayId
}

func pluginAttachmentClassInfoList(raw interface{}) types.List {
	info, ok := raw.(map[string]interface{})
	if !ok || len(info) == 0 {
		return types.ListNull(pluginAttachmentClassInfoObjectType())
	}
	name, _ := info["name"].(string)
	classType, _ := info["type"].(string)
	executeStage, _ := info["executeStage"].(string)
	executePriority := pluginAttachmentNumberString(info["executePriority"])
	item, diags := types.ObjectValue(pluginAttachmentClassInfoObjectType().AttrTypes, map[string]attr.Value{
		"name":             pluginAttachmentStringValue(name),
		"type":             pluginAttachmentStringValue(classType),
		"execute_stage":    pluginAttachmentStringValue(executeStage),
		"execute_priority": pluginAttachmentStringValue(executePriority),
	})
	if diags.HasError() {
		return types.ListNull(pluginAttachmentClassInfoObjectType())
	}
	return types.ListValueMust(pluginAttachmentClassInfoObjectType(), []attr.Value{item})
}

func pluginAttachmentListValue(ctx context.Context, values []string) types.List {
	list, diags := types.ListValueFrom(ctx, types.StringType, values)
	if diags.HasError() {
		return types.ListNull(types.StringType)
	}
	return list
}

func pluginAttachmentStringValue(value string) types.String {
	if value == "" {
		return types.StringNull()
	}
	return types.StringValue(value)
}

func pluginAttachmentNumberString(raw interface{}) string {
	switch value := raw.(type) {
	case int:
		return strconv.Itoa(value)
	case int32:
		return strconv.FormatInt(int64(value), 10)
	case int64:
		return strconv.FormatInt(value, 10)
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64)
	case json.Number:
		return value.String()
	case string:
		return value
	}
	return ""
}

// pluginAttachmentFindCreated searches for the attachment created by a write
// whose response omitted the id. It narrows by the configured plugin, gateway
// and environment and only accepts an item whose target set matches, so an
// ambiguous result stays unresolved instead of adopting an unrelated object.
func pluginAttachmentFindCreated(ctx context.Context, client *tfclient.AliyunClient, plan pluginAttachmentResourceModel, attachResourceIds []string) (string, error) {
	filters := map[string]*string{
		"pluginId":      helper.StringPointer(plan.PluginId.ValueString()),
		"gatewayId":     helper.StringPointer(plan.GatewayId.ValueString()),
		"environmentId": helper.StringPointer(plan.EnvironmentId.ValueString()),
	}
	items, err := NewService(client).ListApigPluginAttachments(ctx, filters)
	if err != nil {
		return "", err
	}
	matches := make([]string, 0, 1)
	for _, item := range items {
		itemIds, _, itemType := pluginAttachmentResourceInfos(item)
		if itemType != "" && itemType != plan.AttachResourceType.ValueString() {
			continue
		}
		if !pluginAttachmentSameIds(itemIds, attachResourceIds) {
			continue
		}
		if id := pluginAttachmentIDFromObject(item); id != "" {
			matches = append(matches, id)
		}
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	return "", nil
}

// pluginAttachmentCreateResponseLost reports whether a failed
// CreatePluginAttachment call lost its response before the client could read
// the server's verdict: a transport-level post failure, a plain SDK client
// timeout, an SDK Client.Timeout message or the context-bound ROA transport
// wrapper. Only such failures, the bare context error of a deadline that
// abandoned an in-flight request, and the contract transient 500
// InternalError can leave the write committed on the server while this call
// sees an error.
func pluginAttachmentCreateResponseLost(err error) bool {
	if err == nil {
		return false
	}
	message := err.Error()
	if strings.HasPrefix(message, "Post http://") || strings.HasPrefix(message, `Post "http://`) ||
		strings.HasPrefix(message, "Post https://") || strings.HasPrefix(message, `Post "https://`) {
		return true
	}
	var transportErr *tfclient.RoaTransportError
	if errors.As(err, &transportErr) {
		return true
	}
	if e, ok := err.(*sdkErrors.ClientError); ok && e.ErrorCode() == sdkErrors.TimeoutErrorCode {
		return true
	}
	if e, ok := err.(*tea.SDKError); ok && strings.Contains(tea.StringValue(e.Message), "Client.Timeout") {
		return true
	}
	return false
}

// pluginAttachmentCreateOutcomeUnknown reports whether a failed
// CreatePluginAttachment call may have committed the attachment on the
// server. It covers a lost response, an abandoned in-flight request (bare
// context error), the contract's transient 500 InternalError
// (RetryClassServer5xx) and transport/infrastructure failures
// (RetryClassTransientInfra). Throttling rejections and the declared
// Conflict.AppClusterIsAlreadyInChanging are explicit server verdicts that
// the request was not applied, so they stay on the plain error path.
func pluginAttachmentCreateOutcomeUnknown(err error, responseLost bool, policy helper.RetryPolicy) bool {
	if responseLost || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	switch helper.ClassifyRetryError(err, policy.ExtraRetryable) {
	case helper.RetryClassServer5xx, helper.RetryClassTransientInfra:
		return true
	default:
		return false
	}
}

// pluginAttachmentAlignOrder reorders ids and names to the given order when
// both slices describe the same unique ID set, so create and update keep the
// configured order instead of the API response order.
func pluginAttachmentAlignOrder(ids, names, order []string) ([]string, []string) {
	if len(ids) == 0 || len(ids) != len(order) {
		return ids, names
	}
	index := make(map[string]int, len(ids))
	for i, id := range ids {
		if _, duplicate := index[id]; duplicate {
			return ids, names
		}
		index[id] = i
	}
	orderedIds := make([]string, 0, len(order))
	orderedNames := make([]string, 0, len(names))
	seen := make(map[string]bool, len(ids))
	for _, id := range order {
		i, ok := index[id]
		if !ok || seen[id] {
			return ids, names
		}
		seen[id] = true
		orderedIds = append(orderedIds, id)
		name := ""
		if i < len(names) {
			name = names[i]
		}
		orderedNames = append(orderedNames, name)
	}
	return orderedIds, orderedNames
}

func pluginAttachmentSameIds(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	set := make(map[string]bool, len(left))
	for _, value := range left {
		set[value] = true
	}
	for _, value := range right {
		if !set[value] {
			return false
		}
	}
	return true
}

// pluginAttachmentInFlightWrite tracks one in-flight Create attempt so Create
// can wait for an abandoned attempt to settle before classifying its outcome
// or reading back.
type pluginAttachmentInFlightWrite struct {
	mu       sync.Mutex
	done     chan struct{}
	response map[string]interface{}
	err      error
	recorded bool
}

// begin marks a Create attempt as in flight and returns the function that
// records its result and clears the in-flight marker.
func (w *pluginAttachmentInFlightWrite) begin() func(map[string]interface{}, error) {
	done := make(chan struct{})
	w.mu.Lock()
	w.done = done
	w.response, w.err, w.recorded = nil, nil, false
	w.mu.Unlock()
	return func(response map[string]interface{}, err error) {
		w.mu.Lock()
		w.response, w.err = response, err
		w.recorded = true
		w.done = nil
		w.mu.Unlock()
		close(done)
	}
}

// join waits up to grace for a still-running attempt to settle and reports the
// last recorded result; it reports settled=false when no attempt was launched
// or a still-running attempt outlived the grace. A result already recorded
// before the retry loop returned is returned even when no attempt is running.
func (w *pluginAttachmentInFlightWrite) join(grace time.Duration) (map[string]interface{}, error, bool) {
	w.mu.Lock()
	if w.recorded {
		response, err := w.response, w.err
		w.mu.Unlock()
		return response, err, true
	}
	done := w.done
	w.mu.Unlock()
	if done == nil {
		return nil, nil, false
	}
	timer := time.NewTimer(grace)
	defer timer.Stop()
	select {
	case <-done:
	case <-timer.C:
		return nil, nil, false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.recorded {
		return nil, nil, false
	}
	return w.response, w.err, true
}

// pluginAttachmentWaitForAttachment waits until the attachment is readable and
// its read-back matches the values this apply planned. Asynchronous reconfigure
// can make the attachment readable while enable, plugin_config or the targets
// still report the previous values, so only a snapshot consistent with the
// known plan fields is accepted; otherwise the waiter keeps polling until the
// operation deadline.
func pluginAttachmentWaitForAttachment(ctx context.Context, client *tfclient.AliyunClient, id string, timeout time.Duration, plan pluginAttachmentResourceModel) (map[string]interface{}, error) {
	if timeout <= 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, nil
	}
	service := NewService(client)
	var staleReadBack atomic.Bool
	stateConf := helper.BuildStateConf(
		[]string{"pending"},
		[]string{"present"},
		timeout,
		pluginAttachmentPollInterval,
		func() (interface{}, string, error) {
			object, err := service.DescribeApigPluginAttachment(ctx, id)
			if err != nil {
				if errs.NotFoundError(err) {
					// A non-nil sentinel keeps StateChangeConf polling until the
					// timeout instead of counting toward its not-found budget.
					return map[string]interface{}{}, "pending", nil
				}
				return nil, "", err
			}
			if !pluginAttachmentObjectSettled(ctx, object, plan) {
				staleReadBack.Store(true)
				return map[string]interface{}{}, "pending", nil
			}
			return object, "present", nil
		},
	)
	stateConf.PollInterval = pluginAttachmentPollInterval
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		var timeoutErr *retry.TimeoutError
		if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &timeoutErr) {
			if staleReadBack.Load() {
				return nil, fmt.Errorf("attachment %s is readable but enable, plugin_config or attach_resource_ids still do not match the planned values after %s", id, timeout)
			}
			return nil, nil
		}
		return nil, err
	}
	object, _ := raw.(map[string]interface{})
	if len(object) == 0 {
		return nil, nil
	}
	return object, nil
}

// pluginAttachmentObjectSettled reports whether a read-back object reflects the
// values this apply planned. Fields the plan cannot know yet (null or unknown)
// are not compared.
func pluginAttachmentObjectSettled(ctx context.Context, object map[string]interface{}, plan pluginAttachmentResourceModel) bool {
	if !plan.Enable.IsNull() && !plan.Enable.IsUnknown() {
		// The API omits enable when it is false, so a missing key means false.
		enable, _ := object["enable"].(bool)
		if enable != plan.Enable.ValueBool() {
			return false
		}
	}
	if config, ok := pluginAttachmentPlannedConfig(plan); ok {
		actual, _ := object["pluginConfig"].(string)
		if actual != config {
			return false
		}
	}
	if !plan.AttachResourceIds.IsNull() && !plan.AttachResourceIds.IsUnknown() {
		planned, diags := pluginAttachmentStringList(ctx, plan.AttachResourceIds)
		if !diags.HasError() && len(planned) > 0 {
			actual, _, _ := pluginAttachmentResourceInfos(object)
			if !pluginAttachmentSameIds(actual, planned) {
				return false
			}
		}
	}
	return true
}

// pluginAttachmentWaitForDeletion waits until the attachment is gone, so a
// delete step fails loudly when the attachment survives instead of leaving a
// dangling cloud object behind an empty state.
func pluginAttachmentWaitForDeletion(ctx context.Context, client *tfclient.AliyunClient, id string, timeout time.Duration) error {
	if timeout <= 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		return context.DeadlineExceeded
	}
	service := NewService(client)
	stateConf := helper.BuildStateConf(
		[]string{"present"},
		[]string{},
		timeout,
		pluginAttachmentPollInterval,
		func() (interface{}, string, error) {
			object, err := service.DescribeApigPluginAttachment(ctx, id)
			if err != nil {
				if errs.NotFoundError(err) {
					return nil, "", nil
				}
				return nil, "", err
			}
			return object, "present", nil
		},
	)
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return fmt.Errorf("plugin attachment %s still exists: %w", id, err)
	}
	return nil
}
