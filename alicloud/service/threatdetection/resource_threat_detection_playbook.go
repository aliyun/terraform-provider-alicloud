package threatdetection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"reflect"
	"regexp"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &playbookResource{}
	_ resource.ResourceWithImportState = &playbookResource{}
	_ resource.ResourceWithModifyPlan  = &playbookResource{}

	playbookNamePattern = regexp.MustCompile(`^[0-9a-zA-Z_-]+$`)

	errPlaybookStillExists  = errors.New("playbook still exists")
	errPlaybookNotPublished = errors.New("playbook is not published")

	playbookParamTypeValues = []string{
		"template-ip", "template-file", "template-process", "template-host", "template-domain",
		"template-container", "template-incident", "template-alert", "custom",
	}
	playbookFieldTypeValues      = []string{"String", "Long", "Integer", "Double", "Boolean", "ip", "file", "process", "incident", "alert", "host", "domain", "container"}
	playbookOutputFieldTypes     = []string{"String", "Long", "Integer", "Double", "Boolean"}
	playbookFieldClassValues     = []string{"normal", "custom"}
	playbookTypeValues           = []string{"preset", "user", "component"}
	playbookListOrderValues      = []string{"desc", "asc"}
	playbookListOrderFieldValues = []string{"UpdateTime", "ExecutionTime"}
)

func NewPlaybookResource() resource.Resource {
	return &playbookResource{}
}

type playbookResource struct {
	fwadapt.ResourceBase
}

type playbookResourceModel struct {
	Id                    types.String                `tfsdk:"id"`
	Timeouts              timeouts.Value              `tfsdk:"timeouts"`
	PlaybookName          types.String                `tfsdk:"playbook_name"`
	PlaybookDescription   types.String                `tfsdk:"playbook_description"`
	PlaybookParamType     types.String                `tfsdk:"playbook_param_type"`
	PlaybookStatus        types.Int64                 `tfsdk:"playbook_status"`
	PlaybookTaskFlow      types.String                `tfsdk:"playbook_task_flow"`
	PlaybookInputConfigs  []playbookInputConfigModel  `tfsdk:"playbook_input_configs"`
	PlaybookOutputConfigs []playbookOutputConfigModel `tfsdk:"playbook_output_configs"`
	PlaybookType          types.String                `tfsdk:"playbook_type"`
	PlaybookVersion       types.String                `tfsdk:"playbook_version"`
	PlaybookTaskFlowUuid  types.String                `tfsdk:"playbook_task_flow_uuid"`
	PlaybookParamsExample types.String                `tfsdk:"playbook_params_example"`
	PlaybookExtension     types.String                `tfsdk:"playbook_extension"`
	CreateTime            types.String                `tfsdk:"create_time"`
	UpdateTime            types.String                `tfsdk:"update_time"`
}

type playbookInputConfigModel struct {
	FieldName        types.String `tfsdk:"field_name"`
	FieldType        types.String `tfsdk:"field_type"`
	DefaultValue     types.String `tfsdk:"default_value"`
	Required         types.Bool   `tfsdk:"required"`
	Arrayed          types.Bool   `tfsdk:"arrayed"`
	FieldPath        types.String `tfsdk:"field_path"`
	FieldCheckRegex  types.String `tfsdk:"field_check_regex"`
	FieldExample     types.String `tfsdk:"field_example"`
	FieldClass       types.String `tfsdk:"field_class"`
	FieldDescription types.String `tfsdk:"field_description"`
}

type playbookOutputConfigModel struct {
	FieldName        types.String `tfsdk:"field_name"`
	FieldType        types.String `tfsdk:"field_type"`
	FieldDescription types.String `tfsdk:"field_description"`
	DefaultValue     types.String `tfsdk:"default_value"`
	FieldExample     types.String `tfsdk:"field_example"`
}

func (r *playbookResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = playbookTypeName
}

func (r *playbookResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Threat Detection Playbook resource.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
			"playbook_input_configs": schema.ListNestedBlock{
				Description: "The input parameter configuration list of the playbook. The whole list is sent on every write and read back to verify it was applied.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"field_name":        playbookOptionalString("The name of the input field."),
						"field_type":        playbookOptionalStringWithValidator("The type of the input field. Valid values: `String`, `Long`, `Integer`, `Double`, `Boolean`, `ip`, `file`, `process`, `incident`, `alert`, `host`, `domain` and `container`.", stringvalidator.OneOf(playbookFieldTypeValues...)),
						"default_value":     playbookOptionalString("The default value of the input field."),
						"required":          playbookOptionalBool("Whether the input field is required. Defaults to `false`."),
						"arrayed":           playbookOptionalBool("Whether the input field is an array. Defaults to `false`."),
						"field_path":        playbookOptionalString("The path of the input field. The API does not return this value for top-level input fields, so the provider retains the configured value in state."),
						"field_check_regex": playbookOptionalString("The regular expression used to validate the input field."),
						"field_example":     playbookOptionalString("The example value of the input field."),
						"field_class": schema.StringAttribute{
							Optional:    true,
							Computed:    true,
							Default:     stringdefault.StaticString("normal"),
							Description: "The class of the input field. Valid values: `normal` and `custom`. Defaults to `normal`. When set to `custom`, nested `field_configs` are supported by the API but are not managed by this resource.",
							Validators: []validator.String{
								stringvalidator.OneOf(playbookFieldClassValues...),
							},
						},
						"field_description": playbookOptionalString("The description of the input field."),
					},
				},
			},
			"playbook_output_configs": schema.ListNestedBlock{
				Description: "The output parameter configuration list of the playbook. The whole list is sent on every write and read back to verify it was applied.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"field_name":        playbookOptionalString("The name of the output field."),
						"field_type":        playbookOptionalStringWithValidator("The type of the output field. Valid values: `String`, `Long`, `Integer`, `Double` and `Boolean`.", stringvalidator.OneOf(playbookOutputFieldTypes...)),
						"field_description": playbookOptionalString("The description of the output field."),
						"default_value":     playbookOptionalString("The default value of the output field."),
						"field_example":     playbookOptionalString("The example value of the output field."),
					},
				},
			},
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the playbook. It is the `PlaybookUuid` returned by the API.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"playbook_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the playbook. The name must be 2 to 128 characters long and can contain only letters, digits, underscores (_), and hyphens (-).",
				Validators: []validator.String{
					stringvalidator.LengthBetween(2, 128),
					stringvalidator.RegexMatches(playbookNamePattern, "must contain only letters, digits, underscores (_) and hyphens (-)"),
				},
			},
			"playbook_description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The description of the playbook. It must contain 1 to 512 characters when configured. When omitted at creation, no description is sent to the API. When omitted during an update, the current description is retained.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.UTF8LengthBetween(1, 512),
				},
			},
			"playbook_param_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The parameter type of the playbook. Valid values: `template-ip`, `template-file`, `template-process`, `template-host`, `template-domain`, `template-container`, `template-incident`, `template-alert` and `custom`. Defaults to `custom` at creation; when omitted during an update, the current parameter type is retained.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(playbookParamTypeValues...),
				},
			},
			"playbook_status": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The publishing status of the playbook. Valid values: `0` (not published) and `1` (published). Set it to `1` to publish the playbook. The API has no unpublish operation, so a playbook that is already published cannot be changed back to `0`.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Int64{
					int64validator.OneOf(0, 1),
				},
			},
			"playbook_task_flow": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The workflow of the playbook, as a non-empty JSON string. Use the playbook designer output for this value. When omitted at creation, the API-provided workflow is used; when omitted during an update, the current workflow is retained.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					playbookJSONValidator{},
				},
			},
			"playbook_type": schema.StringAttribute{
				Computed:    true,
				Description: "The type of the playbook. Valid values: `preset`, `user` and `component`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"playbook_version": schema.StringAttribute{
				Computed:    true,
				Description: "The version number of the playbook.",
			},
			"playbook_task_flow_uuid": schema.StringAttribute{
				Computed:    true,
				Description: "The UUID of the playbook workflow.",
			},
			"playbook_params_example": schema.StringAttribute{
				Computed:    true,
				Description: "The input example of the playbook.",
			},
			"playbook_extension": schema.StringAttribute{
				Computed:    true,
				Description: "The extension information of the playbook.",
			},
			"create_time": schema.StringAttribute{
				Computed:    true,
				Description: "The time when the playbook was created, as a millisecond timestamp.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"update_time": schema.StringAttribute{
				Computed:    true,
				Description: "The time when the playbook was last updated, as a millisecond timestamp.",
			},
		},
	}
}

type playbookJSONValidator struct{}

func (playbookJSONValidator) Description(context.Context) string {
	return "string must be a valid JSON document"
}

func (v playbookJSONValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (playbookJSONValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if !json.Valid([]byte(req.ConfigValue.ValueString())) {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid JSON document", "The playbook_task_flow value must be a valid JSON document.")
	}
}

func (r *playbookResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || req.State.Raw.IsNull() {
		return
	}
	var plan, state playbookResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() || playbookPlanHasWriteChanges(&plan, &state) {
		return
	}
	plan.PlaybookVersion = state.PlaybookVersion
	plan.PlaybookTaskFlow = state.PlaybookTaskFlow
	plan.PlaybookTaskFlowUuid = state.PlaybookTaskFlowUuid
	plan.PlaybookParamsExample = state.PlaybookParamsExample
	plan.PlaybookExtension = state.PlaybookExtension
	plan.UpdateTime = state.UpdateTime
	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

func (r *playbookResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config playbookResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := validatePlaybookConfigsKnown(plan.PlaybookInputConfigs, plan.PlaybookOutputConfigs); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", playbookTypeName), err.Error())
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, playbookWriteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	request := map[string]interface{}{
		playbookNameName:      plan.PlaybookName.ValueString(),
		playbookParamTypeName: "custom",
	}
	if !config.PlaybookDescription.IsNull() {
		request[playbookDescriptionName] = plan.PlaybookDescription.ValueString()
	}
	if !config.PlaybookParamType.IsNull() {
		request[playbookParamTypeName] = plan.PlaybookParamType.ValueString()
	}
	if !config.PlaybookTaskFlow.IsNull() {
		request[playbookTaskFlowName] = plan.PlaybookTaskFlow.ValueString()
	}
	// CreatePlaybook declares these lists as flat indexed parameters, so the
	// expanded slice is passed through and flattened by the RPC client.
	// UpdatePlaybook declares them as JSON, so update encodes them as a JSON
	// string; both write shapes match the read path's array.
	if len(plan.PlaybookInputConfigs) > 0 {
		request[playbookInputConfigsName] = expandPlaybookInputConfigs(plan.PlaybookInputConfigs)
	}
	if len(plan.PlaybookOutputConfigs) > 0 {
		request[playbookOutputConfigsName] = expandPlaybookOutputConfigs(plan.PlaybookOutputConfigs)
	}

	response, err := playbookRpc(opCtx, r.Meta(), playbookAPIVersion, "CreatePlaybook", request, time.Until(deadline), helper.NonIdempotentWritePolicy())
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", playbookTypeName), err.Error())
		return
	}
	playbookId := playbookString(response, playbookUuidName)
	if playbookId.IsNull() {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: parsing PlaybookUuid from CreatePlaybook response", playbookTypeName),
			fmt.Sprintf("the response contains no PlaybookUuid, response: %v", redactPlaybookResponse(response)),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), playbookId.ValueString())...)

	if playbookPublishRequested(plan.PlaybookStatus) {
		if err := r.publishPlaybook(opCtx, playbookId.ValueString(), plan.PlaybookDescription.ValueString(), deadline); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: publishing playbook %s", playbookTypeName, playbookId.ValueString()),
				err.Error(),
			)
			return
		}
	}

	object, err := r.describePlaybook(opCtx, playbookId.ValueString(), deadline)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create", playbookTypeName),
			err.Error(),
		)
		return
	}
	if err := verifyPlaybookConfigs(plan.PlaybookInputConfigs, plan.PlaybookOutputConfigs, object); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: verifying parameter configurations", playbookTypeName),
			err.Error(),
		)
		return
	}
	state := playbookStateFromObject(object, &plan)
	state.Timeouts = plan.Timeouts

	// The nested blocks cannot be computed over protocol version 5 without
	// feeding server-normalized values back into the plan; the applied state
	// keeps the planned representation after the read-back verification above.
	state.PlaybookInputConfigs = plan.PlaybookInputConfigs
	state.PlaybookOutputConfigs = plan.PlaybookOutputConfigs
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *playbookResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state playbookResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readCtx, cancel := context.WithTimeout(ctx, playbookReadTimeout)
	defer cancel()
	deadline, _ := readCtx.Deadline()

	object, err := r.describePlaybook(readCtx, state.Id.ValueString(), deadline)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", playbookTypeName),
			err.Error(),
		)
		return
	}
	model := playbookStateFromObject(object, &state)
	model.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *playbookResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state, config playbookResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := validatePlaybookConfigsKnown(plan.PlaybookInputConfigs, plan.PlaybookOutputConfigs); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", playbookTypeName), err.Error())
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, playbookWriteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	// UpdatePlaybook edits the draft; a playbook that must stay published is
	// republished after any update so the online version carries the new draft.
	publishNeeded := playbookPublishNeeded(&plan, &state)
	if !publishNeeded && playbookUnpublishRejected(plan.PlaybookStatus, state.PlaybookStatus) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: changing playbook_status from 1 to 0", playbookTypeName),
			"the API has no unpublish operation. Keep `playbook_status = 1` for a published playbook or delete and recreate it as an unpublished playbook.",
		)
		return
	}

	if playbookUpdateChanged(&plan, &state) {
		request := map[string]interface{}{
			playbookUuidName:        state.Id.ValueString(),
			playbookNameName:        plan.PlaybookName.ValueString(),
			playbookDescriptionName: playbookEffectiveString(plan.PlaybookDescription, state.PlaybookDescription),
			playbookParamTypeName:   playbookEffectiveString(plan.PlaybookParamType, state.PlaybookParamType),
			playbookTaskFlowName:    playbookEffectiveString(plan.PlaybookTaskFlow, state.PlaybookTaskFlow),
		}
		inputConfigs, err := encodePlaybookInputConfigs(plan.PlaybookInputConfigs)
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: encoding playbook_input_configs", playbookTypeName), err.Error())
			return
		}
		outputConfigs, err := encodePlaybookOutputConfigs(plan.PlaybookOutputConfigs)
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: encoding playbook_output_configs", playbookTypeName), err.Error())
			return
		}
		request[playbookInputConfigsName] = inputConfigs
		request[playbookOutputConfigsName] = outputConfigs

		if _, err := playbookRpc(opCtx, r.Meta(), playbookAPIVersion, "UpdatePlaybook", request, time.Until(deadline), helper.DefaultWritePolicy()); err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", playbookTypeName), err.Error())
			return
		}
	}

	if publishNeeded {
		description := playbookEffectiveString(plan.PlaybookDescription, state.PlaybookDescription)
		if err := r.publishPlaybook(opCtx, state.Id.ValueString(), description, deadline); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: publishing playbook %s", playbookTypeName, state.Id.ValueString()),
				err.Error(),
			)
			return
		}
	}

	object, err := r.describePlaybook(opCtx, state.Id.ValueString(), deadline)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s after update", playbookTypeName), err.Error())
		return
	}
	if err := verifyPlaybookConfigs(plan.PlaybookInputConfigs, plan.PlaybookOutputConfigs, object); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: verifying parameter configurations", playbookTypeName),
			err.Error(),
		)
		return
	}
	model := playbookStateFromObject(object, &plan)
	model.Timeouts = plan.Timeouts
	model.PlaybookInputConfigs = plan.PlaybookInputConfigs
	model.PlaybookOutputConfigs = plan.PlaybookOutputConfigs
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *playbookResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state playbookResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, playbookWriteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	if err := NewService(r.Meta()).DeletePlaybook(opCtx, state.Id.ValueString(), deadline); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s", playbookTypeName),
			err.Error(),
		)
		return
	}

	_, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultReadPolicy().WithExtraRetryable(playbookPendingRetryable), func() (struct{}, error) {
		if _, readErr := r.describePlaybook(opCtx, state.Id.ValueString(), deadline); readErr != nil {
			if errs.IsProviderNotFound(readErr) {
				return struct{}{}, nil
			}
			return struct{}{}, readErr
		}
		return struct{}{}, fmt.Errorf("%w: %s", errPlaybookStillExists, state.Id.ValueString())
	})
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for %s to disappear", playbookTypeName, state.Id.ValueString()),
			err.Error(),
		)
	}
}

func (r *playbookResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importCtx, cancel := context.WithTimeout(ctx, playbookReadTimeout)
	defer cancel()
	deadline, _ := importCtx.Deadline()
	object, err := r.describePlaybook(importCtx, req.ID, deadline)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Importing %s", playbookTypeName), err.Error())
		return
	}
	if err := validatePlaybookImportType(object); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Importing %s", playbookTypeName), err.Error())
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func validatePlaybookImportType(object map[string]interface{}) error {
	playbookType := playbookString(object, "PlaybookType").ValueString()
	if playbookType != "user" {
		return fmt.Errorf("only user playbooks can be imported and managed; playbook_type is %q", playbookType)
	}
	return nil
}

// describePlaybook reads the playbook for a diagnostics path within the
// caller's operation deadline.
func (r *playbookResource) describePlaybook(ctx context.Context, id string, deadline time.Time) (map[string]interface{}, error) {
	return NewService(r.Meta()).DescribePlaybook(ctx, id, deadline)
}

// publishPlaybook publishes the playbook and waits until GetPlaybook reports
// the published status, so the applied state is consistent with a configured
// `playbook_status = 1`. The description is sent as the publish release note
// after truncation to the API limit.
func (r *playbookResource) publishPlaybook(ctx context.Context, id, description string, deadline time.Time) error {
	if err := NewService(r.Meta()).PublishPlaybook(ctx, id, description, deadline); err != nil {
		return err
	}
	_, err := helper.RetryWithPolicy(ctx, time.Until(deadline), helper.DefaultReadPolicy().WithExtraRetryable(playbookPendingRetryable), func() (struct{}, error) {
		object, readErr := r.describePlaybook(ctx, id, deadline)
		if readErr != nil {
			return struct{}{}, readErr
		}
		if playbookInt64(object, playbookStatusName).ValueInt64() == 1 {
			return struct{}{}, nil
		}
		return struct{}{}, fmt.Errorf("%w: %s", errPlaybookNotPublished, id)
	})
	return err
}

func playbookPendingRetryable(err error) bool {
	return errors.Is(err, errPlaybookStillExists) || errors.Is(err, errPlaybookNotPublished)
}

func playbookOptionalString(description string) schema.StringAttribute {
	return schema.StringAttribute{
		Optional:    true,
		Description: description,
	}
}

func playbookOptionalStringWithValidator(description string, validators ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{
		Optional:    true,
		Description: description,
		Validators:  validators,
	}
}

func playbookOptionalBool(description string) schema.BoolAttribute {
	return schema.BoolAttribute{
		Optional:    true,
		Computed:    true,
		Default:     booldefault.StaticBool(false),
		Description: description,
	}
}

func playbookPublishRequested(status types.Int64) bool {
	return !status.IsNull() && !status.IsUnknown() && status.ValueInt64() == 1
}

func playbookUnpublishRequested(status types.Int64) bool {
	return !status.IsNull() && !status.IsUnknown() && status.ValueInt64() == 0
}

func playbookUnpublishRejected(plan, state types.Int64) bool {
	return playbookPublishRequested(state) && playbookUnpublishRequested(plan)
}

func playbookEffectiveString(plan, state types.String) string {
	if !plan.IsNull() && !plan.IsUnknown() {
		return plan.ValueString()
	}
	if !state.IsNull() && !state.IsUnknown() {
		return state.ValueString()
	}
	return ""
}

type playbookJSONObjectMember struct {
	name  string
	value interface{}
}

type playbookJSONObject []playbookJSONObjectMember

func playbookTaskFlowEqual(left, right types.String) bool {
	if left.Equal(right) {
		return true
	}
	if left.IsNull() || left.IsUnknown() || right.IsNull() || right.IsUnknown() {
		return false
	}
	leftValue, leftErr := decodePlaybookJSON(left.ValueString())
	rightValue, rightErr := decodePlaybookJSON(right.ValueString())
	if leftErr != nil || rightErr != nil {
		return false
	}
	return playbookJSONEqual(leftValue, rightValue)
}

func decodePlaybookJSON(raw string) (interface{}, error) {
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	value, err := parsePlaybookJSONValue(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("playbook task flow contains multiple JSON values")
		}
		return nil, err
	}
	return value, nil
}

func parsePlaybookJSONValue(decoder *json.Decoder) (interface{}, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	delimiter, ok := token.(json.Delim)
	if !ok {
		return token, nil
	}
	switch delimiter {
	case '{':
		members := playbookJSONObject{}
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return nil, err
			}
			key, ok := keyToken.(string)
			if !ok {
				return nil, fmt.Errorf("playbook task flow object key is not a string")
			}
			value, err := parsePlaybookJSONValue(decoder)
			if err != nil {
				return nil, err
			}
			members = append(members, playbookJSONObjectMember{name: key, value: value})
		}
		if _, err := decoder.Token(); err != nil {
			return nil, err
		}
		return members, nil
	case '[':
		values := []interface{}{}
		for decoder.More() {
			value, err := parsePlaybookJSONValue(decoder)
			if err != nil {
				return nil, err
			}
			values = append(values, value)
		}
		if _, err := decoder.Token(); err != nil {
			return nil, err
		}
		return values, nil
	default:
		return nil, fmt.Errorf("unexpected JSON delimiter %q", delimiter)
	}
}

func playbookJSONEqual(left, right interface{}) bool {
	switch leftValue := left.(type) {
	case playbookJSONObject:
		rightValue, ok := right.(playbookJSONObject)
		if !ok || len(leftValue) != len(rightValue) {
			return false
		}
		for index, member := range leftValue {
			seen := false
			for previous := 0; previous < index; previous++ {
				if leftValue[previous].name == member.name {
					seen = true
					break
				}
			}
			if seen {
				continue
			}
			leftMembers := playbookJSONMembersNamed(leftValue, member.name)
			rightMembers := playbookJSONMembersNamed(rightValue, member.name)
			if len(leftMembers) != len(rightMembers) {
				return false
			}
			for i := range leftMembers {
				if !playbookJSONEqual(leftMembers[i].value, rightMembers[i].value) {
					return false
				}
			}
		}
		return true
	case []interface{}:
		rightValue, ok := right.([]interface{})
		if !ok || len(leftValue) != len(rightValue) {
			return false
		}
		for i := range leftValue {
			if !playbookJSONEqual(leftValue[i], rightValue[i]) {
				return false
			}
		}
		return true
	case json.Number:
		rightValue, ok := right.(json.Number)
		if !ok {
			return false
		}
		leftNumber, leftOK := new(big.Rat).SetString(leftValue.String())
		rightNumber, rightOK := new(big.Rat).SetString(rightValue.String())
		return leftOK && rightOK && leftNumber.Cmp(rightNumber) == 0
	default:
		return reflect.DeepEqual(left, right)
	}
}

func playbookJSONMembersNamed(object playbookJSONObject, name string) []playbookJSONObjectMember {
	members := []playbookJSONObjectMember{}
	for _, member := range object {
		if member.name == name {
			members = append(members, member)
		}
	}
	return members
}

func playbookPlanHasWriteChanges(plan, state *playbookResourceModel) bool {
	if !plan.PlaybookName.Equal(state.PlaybookName) ||
		!plan.PlaybookDescription.Equal(state.PlaybookDescription) ||
		!plan.PlaybookParamType.Equal(state.PlaybookParamType) ||
		!plan.PlaybookStatus.Equal(state.PlaybookStatus) ||
		!playbookTaskFlowEqual(plan.PlaybookTaskFlow, state.PlaybookTaskFlow) ||
		!playbookInputConfigsEqual(plan.PlaybookInputConfigs, state.PlaybookInputConfigs) ||
		!playbookOutputConfigsEqual(plan.PlaybookOutputConfigs, state.PlaybookOutputConfigs) {
		return true
	}
	return playbookPublishRequested(plan.PlaybookStatus) && playbookPlanHasExactConfigurationChanges(plan, state)
}

func playbookPublishNeeded(plan, state *playbookResourceModel) bool {
	return playbookPublishRequested(plan.PlaybookStatus) && playbookPlanHasWriteChanges(plan, state)
}

func playbookPlanHasExactConfigurationChanges(plan, state *playbookResourceModel) bool {
	if !plan.PlaybookName.Equal(state.PlaybookName) ||
		!plan.PlaybookDescription.Equal(state.PlaybookDescription) ||
		!plan.PlaybookParamType.Equal(state.PlaybookParamType) ||
		!plan.PlaybookStatus.Equal(state.PlaybookStatus) ||
		!playbookTaskFlowEqual(plan.PlaybookTaskFlow, state.PlaybookTaskFlow) {
		return true
	}
	return !playbookInputConfigsPlanEqual(plan.PlaybookInputConfigs, state.PlaybookInputConfigs) ||
		!playbookOutputConfigsPlanEqual(plan.PlaybookOutputConfigs, state.PlaybookOutputConfigs)
}

func playbookInputConfigsPlanEqual(plan, state []playbookInputConfigModel) bool {
	if len(plan) != len(state) {
		return false
	}
	for i := range plan {
		if !playbookInputConfigPlanItemEqual(plan[i], state[i]) {
			return false
		}
	}
	return true
}

func playbookInputConfigPlanItemEqual(plan, state playbookInputConfigModel) bool {
	return plan.FieldName.Equal(state.FieldName) &&
		plan.FieldType.Equal(state.FieldType) &&
		plan.DefaultValue.Equal(state.DefaultValue) &&
		plan.Required.Equal(state.Required) &&
		plan.Arrayed.Equal(state.Arrayed) &&
		plan.FieldPath.Equal(state.FieldPath) &&
		plan.FieldCheckRegex.Equal(state.FieldCheckRegex) &&
		plan.FieldExample.Equal(state.FieldExample) &&
		plan.FieldClass.Equal(state.FieldClass) &&
		plan.FieldDescription.Equal(state.FieldDescription)
}

func playbookOutputConfigsPlanEqual(plan, state []playbookOutputConfigModel) bool {
	if len(plan) != len(state) {
		return false
	}
	for i := range plan {
		if !plan[i].FieldName.Equal(state[i].FieldName) ||
			!plan[i].FieldType.Equal(state[i].FieldType) ||
			!plan[i].FieldDescription.Equal(state[i].FieldDescription) ||
			!plan[i].DefaultValue.Equal(state[i].DefaultValue) ||
			!plan[i].FieldExample.Equal(state[i].FieldExample) {
			return false
		}
	}
	return true
}

func playbookUpdateChanged(plan, state *playbookResourceModel) bool {
	// ModifyPlan suppresses formatting-only no-op plans. Once another write is
	// planned, the raw planned text must be sent so post-apply state matches it.
	if !plan.PlaybookName.Equal(state.PlaybookName) ||
		!plan.PlaybookDescription.Equal(state.PlaybookDescription) ||
		!plan.PlaybookParamType.Equal(state.PlaybookParamType) ||
		!plan.PlaybookTaskFlow.Equal(state.PlaybookTaskFlow) {
		return true
	}
	return !playbookInputConfigsEqual(plan.PlaybookInputConfigs, state.PlaybookInputConfigs) ||
		!playbookOutputConfigsEqual(plan.PlaybookOutputConfigs, state.PlaybookOutputConfigs)
}

func validatePlaybookConfigsKnown(input []playbookInputConfigModel, output []playbookOutputConfigModel) error {
	for i, config := range input {
		fields := []struct {
			name  string
			value attr.Value
		}{
			{"field_name", config.FieldName},
			{"field_type", config.FieldType},
			{"default_value", config.DefaultValue},
			{"required", config.Required},
			{"arrayed", config.Arrayed},
			{"field_path", config.FieldPath},
			{"field_check_regex", config.FieldCheckRegex},
			{"field_example", config.FieldExample},
			{"field_class", config.FieldClass},
			{"field_description", config.FieldDescription},
		}
		for _, field := range fields {
			if field.value.IsUnknown() {
				return fmt.Errorf("playbook_input_configs[%d].%s must be known before writing the playbook", i, field.name)
			}
		}
	}
	for i, config := range output {
		fields := []struct {
			name  string
			value attr.Value
		}{
			{"field_name", config.FieldName},
			{"field_type", config.FieldType},
			{"field_description", config.FieldDescription},
			{"default_value", config.DefaultValue},
			{"field_example", config.FieldExample},
		}
		for _, field := range fields {
			if field.value.IsUnknown() {
				return fmt.Errorf("playbook_output_configs[%d].%s must be known before writing the playbook", i, field.name)
			}
		}
	}
	return nil
}

func expandPlaybookInputConfigs(configs []playbookInputConfigModel) []map[string]interface{} {
	items := make([]map[string]interface{}, 0, len(configs))
	for _, config := range configs {
		item := map[string]interface{}{}
		playbookPutString(item, "FieldName", config.FieldName)
		playbookPutString(item, "FieldType", config.FieldType)
		playbookPutString(item, "DefaultValue", config.DefaultValue)
		playbookPutBool(item, "Required", config.Required)
		playbookPutBool(item, "Arrayed", config.Arrayed)
		playbookPutString(item, "FieldPath", config.FieldPath)
		playbookPutString(item, "FieldCheckRegex", config.FieldCheckRegex)
		playbookPutString(item, "FieldExample", config.FieldExample)
		playbookPutString(item, "FieldClass", config.FieldClass)
		playbookPutString(item, "FieldDescription", config.FieldDescription)
		items = append(items, item)
	}
	return items
}

func expandPlaybookOutputConfigs(configs []playbookOutputConfigModel) []map[string]interface{} {
	items := make([]map[string]interface{}, 0, len(configs))
	for _, config := range configs {
		item := map[string]interface{}{}
		playbookPutString(item, "FieldName", config.FieldName)
		playbookPutString(item, "FieldType", config.FieldType)
		playbookPutString(item, "FieldDescription", config.FieldDescription)
		playbookPutString(item, "DefaultValue", config.DefaultValue)
		playbookPutString(item, "FieldExample", config.FieldExample)
		items = append(items, item)
	}
	return items
}

func encodePlaybookInputConfigs(configs []playbookInputConfigModel) (string, error) {
	encoded, err := json.Marshal(expandPlaybookInputConfigs(configs))
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

func encodePlaybookOutputConfigs(configs []playbookOutputConfigModel) (string, error) {
	encoded, err := json.Marshal(expandPlaybookOutputConfigs(configs))
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

func playbookPutString(item map[string]interface{}, key string, value types.String) {
	if !value.IsNull() && !value.IsUnknown() {
		item[key] = value.ValueString()
	}
}

func playbookPutBool(item map[string]interface{}, key string, value types.Bool) {
	if !value.IsNull() && !value.IsUnknown() {
		item[key] = value.ValueBool()
	}
}

// verifyPlaybookConfigs compares the planned parameter configurations with the
// read-back object. Unset nested values are equal to the zero values the API
// returns for them, and the comparison ignores item order so a server default
// or reorder does not fail an already-applied write, while a dropped or changed
// member still does.
func verifyPlaybookConfigs(input []playbookInputConfigModel, output []playbookOutputConfigModel, object map[string]interface{}) error {
	remoteInput := playbookInputConfigsFromObject(object, input, true)
	if !playbookInputConfigsEqual(input, remoteInput) {
		return fmt.Errorf("the server reported different playbook_input_configs than planned: planned [%s], server [%s]", playbookInputConfigsSummary(input), playbookInputConfigsSummary(remoteInput))
	}
	remoteOutput := playbookOutputConfigsFromObject(object, output, true)
	if !playbookOutputConfigsEqual(output, remoteOutput) {
		return fmt.Errorf("the server reported different playbook_output_configs than planned: planned [%s], server [%s]", playbookOutputConfigsSummary(output), playbookOutputConfigsSummary(remoteOutput))
	}
	return nil
}

func playbookInputConfigsFromObject(object map[string]interface{}, prior []playbookInputConfigModel, preserveResourceConfig bool) []playbookInputConfigModel {
	raw, ok := object[playbookInputConfigsName].([]interface{})
	if !ok {
		return nil
	}
	parsed := make([]playbookInputConfigModel, 0, len(raw))
	usedPrior := make([]bool, len(prior))
	for _, value := range raw {
		item, ok := value.(map[string]interface{})
		if !ok {
			continue
		}
		parsedItem := playbookInputConfigModel{
			FieldName:        playbookStringFromObject(item, "FieldName"),
			FieldType:        playbookStringFromObject(item, "FieldType"),
			DefaultValue:     playbookStringFromObject(item, "DefaultValue"),
			Required:         playbookBoolFromObject(item, "Required"),
			Arrayed:          playbookBoolFromObject(item, "Arrayed"),
			FieldPath:        playbookStringFromObject(item, "FieldPath"),
			FieldCheckRegex:  playbookStringFromObject(item, "FieldCheckRegex"),
			FieldExample:     playbookStringFromObject(item, "FieldExample"),
			FieldClass:       playbookStringFromObject(item, "FieldClass"),
			FieldDescription: playbookStringFromObject(item, "FieldDescription"),
		}
		if preserveResourceConfig {
			previousIndex := playbookMatchInputConfig(prior, usedPrior, parsedItem)
			previous := playbookInputConfigModel{}
			if previousIndex >= 0 {
				usedPrior[previousIndex] = true
				previous = prior[previousIndex]
			}
			parsedItem.FieldName = playbookStringPreserveNull(item, "FieldName", previous.FieldName)
			parsedItem.FieldType = playbookStringPreserveNull(item, "FieldType", previous.FieldType)
			parsedItem.DefaultValue = playbookStringPreserveNull(item, "DefaultValue", previous.DefaultValue)
			parsedItem.FieldPath = playbookFieldPathFromObject(item, previous.FieldPath)
			parsedItem.FieldCheckRegex = playbookStringPreserveNull(item, "FieldCheckRegex", previous.FieldCheckRegex)
			parsedItem.FieldExample = playbookStringPreserveNull(item, "FieldExample", previous.FieldExample)
			parsedItem.FieldDescription = playbookStringPreserveNull(item, "FieldDescription", previous.FieldDescription)
		}
		parsed = append(parsed, parsedItem)
	}
	return playbookReorderInputConfigs(prior, parsed)
}

func playbookMatchInputConfig(prior []playbookInputConfigModel, used []bool, parsed playbookInputConfigModel) int {
	name := parsed.FieldName.ValueString()
	for i, item := range prior {
		if !used[i] && item.FieldName.ValueString() == name && playbookInputConfigItemEqual(item, parsed) {
			return i
		}
	}
	for i, item := range prior {
		if !used[i] && !item.FieldName.IsNull() && !item.FieldName.IsUnknown() && item.FieldName.ValueString() == name {
			return i
		}
	}
	return -1
}

// playbookReorderInputConfigs keeps the prior (configured) order and appends
// items the server added, so a server-side reorder does not turn into a
// permanent plan difference. When there is no prior (import) the server order is
// kept as is.
func playbookReorderInputConfigs(prior, parsed []playbookInputConfigModel) []playbookInputConfigModel {
	if len(prior) == 0 || len(parsed) == 0 {
		return parsed
	}
	used := make([]bool, len(parsed))
	result := make([]playbookInputConfigModel, 0, len(parsed))
	for _, priorItem := range prior {
		if priorItem.FieldName.IsNull() || priorItem.FieldName.IsUnknown() {
			continue
		}
		match := -1
		for i, parsedItem := range parsed {
			if !used[i] && parsedItem.FieldName.ValueString() == priorItem.FieldName.ValueString() && playbookInputConfigItemEqual(priorItem, parsedItem) {
				match = i
				break
			}
		}
		if match < 0 {
			for i, parsedItem := range parsed {
				if !used[i] && !parsedItem.FieldName.IsNull() && !parsedItem.FieldName.IsUnknown() && parsedItem.FieldName.ValueString() == priorItem.FieldName.ValueString() {
					match = i
					break
				}
			}
		}
		if match >= 0 {
			used[match] = true
			result = append(result, parsed[match])
		}
	}
	for i, parsedItem := range parsed {
		if !used[i] {
			result = append(result, parsedItem)
		}
	}
	return result
}

func playbookOutputConfigsFromObject(object map[string]interface{}, prior []playbookOutputConfigModel, preserveResourceConfig bool) []playbookOutputConfigModel {
	raw, ok := object[playbookOutputConfigsName].([]interface{})
	if !ok {
		return nil
	}
	parsed := make([]playbookOutputConfigModel, 0, len(raw))
	usedPrior := make([]bool, len(prior))
	for _, value := range raw {
		item, ok := value.(map[string]interface{})
		if !ok {
			continue
		}
		parsedItem := playbookOutputConfigModel{
			FieldName:        playbookStringFromObject(item, "FieldName"),
			FieldType:        playbookStringFromObject(item, "FieldType"),
			FieldDescription: playbookStringFromObject(item, "FieldDescription"),
			DefaultValue:     playbookStringFromObject(item, "DefaultValue"),
			FieldExample:     playbookStringFromObject(item, "FieldExample"),
		}
		if preserveResourceConfig {
			previousIndex := playbookMatchOutputConfig(prior, usedPrior, parsedItem)
			previous := playbookOutputConfigModel{}
			if previousIndex >= 0 {
				usedPrior[previousIndex] = true
				previous = prior[previousIndex]
			}
			parsedItem.FieldName = playbookStringPreserveNull(item, "FieldName", previous.FieldName)
			parsedItem.FieldType = playbookStringPreserveNull(item, "FieldType", previous.FieldType)
			parsedItem.FieldDescription = playbookStringPreserveNull(item, "FieldDescription", previous.FieldDescription)
			parsedItem.DefaultValue = playbookStringPreserveNull(item, "DefaultValue", previous.DefaultValue)
			parsedItem.FieldExample = playbookStringPreserveNull(item, "FieldExample", previous.FieldExample)
		}
		parsed = append(parsed, parsedItem)
	}
	return playbookReorderOutputConfigs(prior, parsed)
}

func playbookMatchOutputConfig(prior []playbookOutputConfigModel, used []bool, parsed playbookOutputConfigModel) int {
	name := parsed.FieldName.ValueString()
	for i, item := range prior {
		if !used[i] && item.FieldName.ValueString() == name && playbookOutputConfigItemEqual(item, parsed) {
			return i
		}
	}
	for i, item := range prior {
		if !used[i] && !item.FieldName.IsNull() && !item.FieldName.IsUnknown() && item.FieldName.ValueString() == name {
			return i
		}
	}
	return -1
}

func playbookReorderOutputConfigs(prior, parsed []playbookOutputConfigModel) []playbookOutputConfigModel {
	if len(prior) == 0 || len(parsed) == 0 {
		return parsed
	}
	used := make([]bool, len(parsed))
	result := make([]playbookOutputConfigModel, 0, len(parsed))
	for _, priorItem := range prior {
		if priorItem.FieldName.IsNull() || priorItem.FieldName.IsUnknown() {
			continue
		}
		match := -1
		for i, parsedItem := range parsed {
			if !used[i] && parsedItem.FieldName.ValueString() == priorItem.FieldName.ValueString() && playbookOutputConfigItemEqual(priorItem, parsedItem) {
				match = i
				break
			}
		}
		if match < 0 {
			for i, parsedItem := range parsed {
				if !used[i] && !parsedItem.FieldName.IsNull() && !parsedItem.FieldName.IsUnknown() && parsedItem.FieldName.ValueString() == priorItem.FieldName.ValueString() {
					match = i
					break
				}
			}
		}
		if match >= 0 {
			used[match] = true
			result = append(result, parsed[match])
		}
	}
	for i, parsedItem := range parsed {
		if !used[i] {
			result = append(result, parsedItem)
		}
	}
	return result
}

// playbookInputConfigsEqual reports whether two input configuration lists hold
// the same items regardless of order. The service may return the list in a
// different order (or apply defaults) than it was written, so an ordered
// comparison would fail an already-applied write.
func playbookInputConfigsEqual(left, right []playbookInputConfigModel) bool {
	if len(left) != len(right) {
		return false
	}
	matched := make([]bool, len(right))
	for _, leftItem := range left {
		found := false
		for i, rightItem := range right {
			if matched[i] {
				continue
			}
			if playbookInputConfigItemEqual(leftItem, rightItem) {
				matched[i] = true
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func playbookInputConfigItemEqual(left, right playbookInputConfigModel) bool {
	return playbookStringEqualNullEmpty(left.FieldName, right.FieldName) &&
		playbookStringEqualNullEmpty(left.FieldType, right.FieldType) &&
		playbookStringEqualNullEmpty(left.DefaultValue, right.DefaultValue) &&
		playbookBoolEqualNullFalse(left.Required, right.Required) &&
		playbookBoolEqualNullFalse(left.Arrayed, right.Arrayed) &&
		playbookStringEqualNullEmpty(left.FieldPath, right.FieldPath) &&
		playbookStringEqualNullEmpty(left.FieldCheckRegex, right.FieldCheckRegex) &&
		playbookStringEqualNullEmpty(left.FieldExample, right.FieldExample) &&
		playbookStringEqualNullOr(left.FieldClass, right.FieldClass, "normal") &&
		playbookStringEqualNullEmpty(left.FieldDescription, right.FieldDescription)
}

// playbookOutputConfigsEqual is the order-insensitive counterpart for the
// output configuration list.
func playbookOutputConfigsEqual(left, right []playbookOutputConfigModel) bool {
	if len(left) != len(right) {
		return false
	}
	matched := make([]bool, len(right))
	for _, leftItem := range left {
		found := false
		for i, rightItem := range right {
			if matched[i] {
				continue
			}
			if playbookOutputConfigItemEqual(leftItem, rightItem) {
				matched[i] = true
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func playbookOutputConfigItemEqual(left, right playbookOutputConfigModel) bool {
	return playbookStringEqualNullEmpty(left.FieldName, right.FieldName) &&
		playbookStringEqualNullEmpty(left.FieldType, right.FieldType) &&
		playbookStringEqualNullEmpty(left.FieldDescription, right.FieldDescription) &&
		playbookStringEqualNullEmpty(left.DefaultValue, right.DefaultValue) &&
		playbookStringEqualNullEmpty(left.FieldExample, right.FieldExample)
}

func playbookStringEqualNullEmpty(left, right types.String) bool {
	leftValue := ""
	if !left.IsNull() && !left.IsUnknown() {
		leftValue = left.ValueString()
	}
	rightValue := ""
	if !right.IsNull() && !right.IsUnknown() {
		rightValue = right.ValueString()
	}
	return leftValue == rightValue
}

func playbookBoolEqualNullFalse(left, right types.Bool) bool {
	leftValue := false
	if !left.IsNull() && !left.IsUnknown() {
		leftValue = left.ValueBool()
	}
	rightValue := false
	if !right.IsNull() && !right.IsUnknown() {
		rightValue = right.ValueBool()
	}
	return leftValue == rightValue
}

func playbookInputConfigsSummary(configs []playbookInputConfigModel) string {
	parts := make([]string, 0, len(configs))
	for _, config := range configs {
		parts = append(parts, fmt.Sprintf("{field_name: %q, field_type: %q, default_value: %q, required: %v, arrayed: %v, field_path: %q, field_check_regex: %q, field_example: %q, field_class: %q, field_description: %q}",
			config.FieldName.ValueString(), config.FieldType.ValueString(), config.DefaultValue.ValueString(), config.Required.ValueBool(), config.Arrayed.ValueBool(),
			config.FieldPath.ValueString(), config.FieldCheckRegex.ValueString(), config.FieldExample.ValueString(), config.FieldClass.ValueString(), config.FieldDescription.ValueString()))
	}
	return strings.Join(parts, ", ")
}

func playbookOutputConfigsSummary(configs []playbookOutputConfigModel) string {
	parts := make([]string, 0, len(configs))
	for _, config := range configs {
		parts = append(parts, fmt.Sprintf("{field_name: %q, field_type: %q, field_description: %q, default_value: %q, field_example: %q}",
			config.FieldName.ValueString(), config.FieldType.ValueString(), config.FieldDescription.ValueString(), config.DefaultValue.ValueString(), config.FieldExample.ValueString()))
	}
	return strings.Join(parts, ", ")
}

func playbookStringFromObject(object map[string]interface{}, key string) types.String {
	if value, ok := object[key].(string); ok {
		return types.StringValue(value)
	}
	return types.StringNull()
}

func playbookFieldPathFromObject(object map[string]interface{}, prior types.String) types.String {
	if value, ok := object["FieldPath"].(string); ok && value != "" {
		return types.StringValue(value)
	}
	if prior.IsNull() || prior.IsUnknown() {
		return types.StringNull()
	}
	return prior
}

func playbookBoolFromObject(object map[string]interface{}, key string) types.Bool {
	value, ok := playbookRawBool(object[key])
	if !ok {
		return types.BoolNull()
	}
	return types.BoolValue(value)
}

// playbookStringEqualNullOr compares two string values treating null and the
// empty string as the given default value.
func playbookStringEqualNullOr(left, right types.String, defaultValue string) bool {
	normalize := func(value types.String) string {
		if value.IsNull() || value.IsUnknown() || value.ValueString() == "" {
			return defaultValue
		}
		return value.ValueString()
	}
	return normalize(left) == normalize(right)
}

func playbookStringPreserveNull(object map[string]interface{}, key string, prior types.String) types.String {
	value, ok := object[key].(string)
	if !ok || value == "" {
		if !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() == "" {
			return prior
		}
		return types.StringNull()
	}
	return types.StringValue(value)
}

func playbookRawBool(value interface{}) (bool, bool) {
	switch v := value.(type) {
	case bool:
		return v, true
	case string:
		if v == "true" {
			return true, true
		}
		if v == "false" {
			return false, true
		}
	case float64:
		if v == 1 {
			return true, true
		}
		if v == 0 {
			return false, true
		}
	case json.Number:
		if v.String() == "1" {
			return true, true
		}
		if v.String() == "0" {
			return false, true
		}
	}
	return false, false
}

// playbookStateFromObject maps a GetPlaybook response onto the resource model.
// The nested parameter lists keep the prior representation where the server
// reports the zero value for an attribute that was not configured.
func playbookStateFromObject(object map[string]interface{}, prior *playbookResourceModel) playbookResourceModel {
	model := playbookResourceModel{
		Timeouts: timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
			"create": types.StringType,
			"update": types.StringType,
			"delete": types.StringType,
		})},
		Id:                    playbookString(object, playbookUuidName),
		PlaybookName:          playbookString(object, playbookNameName),
		PlaybookDescription:   playbookString(object, playbookDescriptionName),
		PlaybookParamType:     playbookString(object, playbookParamTypeName),
		PlaybookStatus:        playbookInt64(object, playbookStatusName),
		PlaybookTaskFlow:      playbookString(object, playbookTaskFlowName),
		PlaybookType:          playbookString(object, "PlaybookType"),
		PlaybookVersion:       playbookString(object, "PlaybookVersion"),
		PlaybookTaskFlowUuid:  playbookString(object, "PlaybookTaskFlowUuid"),
		PlaybookParamsExample: playbookString(object, "PlaybookParamsExample"),
		PlaybookExtension:     playbookString(object, "PlaybookExtension"),
		CreateTime:            playbookInt64String(object, "CreateTime"),
		UpdateTime:            playbookInt64String(object, "UpdateTime"),
	}
	var priorInput []playbookInputConfigModel
	var priorOutput []playbookOutputConfigModel
	if prior != nil {
		priorInput = prior.PlaybookInputConfigs
		priorOutput = prior.PlaybookOutputConfigs
		model.Timeouts = prior.Timeouts
		model.PlaybookDescription = playbookStringPreserveNull(object, playbookDescriptionName, prior.PlaybookDescription)
		model.PlaybookTaskFlow = playbookStringPreserveNull(object, playbookTaskFlowName, prior.PlaybookTaskFlow)
	}
	model.PlaybookInputConfigs = playbookInputConfigsFromObject(object, priorInput, true)
	model.PlaybookOutputConfigs = playbookOutputConfigsFromObject(object, priorOutput, true)
	return model
}

func playbookString(object map[string]interface{}, key string) types.String {
	if value, ok := object[key].(string); ok && value != "" {
		return types.StringValue(value)
	}
	return types.StringNull()
}

func playbookInt64(object map[string]interface{}, key string) types.Int64 {
	value, ok := playbookRawInt64(object[key])
	if !ok {
		return types.Int64Null()
	}
	return types.Int64Value(value)
}

func playbookInt64String(object map[string]interface{}, key string) types.String {
	value, ok := playbookRawInt64(object[key])
	if !ok {
		return types.StringNull()
	}
	return types.StringValue(fmt.Sprintf("%d", value))
}

func playbookRawInt64(value interface{}) (int64, bool) {
	switch v := value.(type) {
	case float64:
		if v != float64(int64(v)) {
			return 0, false
		}
		return int64(v), true
	case int:
		return int64(v), true
	case int32:
		return int64(v), true
	case int64:
		return v, true
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return n, true
		}
	case string:
		var n int64
		if _, err := fmt.Sscan(v, &n); err == nil {
			return n, true
		}
	}
	return 0, false
}

func redactPlaybookResponse(response map[string]interface{}) map[string]interface{} {
	// The response carries playbook configuration, not credentials; the shared
	// redaction is still applied so an unexpected field cannot reach the log.
	return map[string]interface{}{"PlaybookUuid": response[playbookUuidName]}
}
