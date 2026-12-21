package sls

import (
	"context"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	logSavedSearchTypeName    = "alicloud_log_saved_search"
	logSavedSearchTimeout     = 2 * time.Minute
	logSavedSearchReadTimeout = time.Minute
)

var (
	_ resource.Resource                = &logSavedSearchResource{}
	_ resource.ResourceWithImportState = &logSavedSearchResource{}
)

func NewLogSavedSearchResource() resource.Resource {
	return &logSavedSearchResource{}
}

type logSavedSearchResource struct {
	fwadapt.ResourceBase
}

type logSavedSearchResourceModel struct {
	Id          types.String   `tfsdk:"id"`
	Project     types.String   `tfsdk:"project"`
	Name        types.String   `tfsdk:"name"`
	Logstore    types.String   `tfsdk:"logstore"`
	SearchQuery types.String   `tfsdk:"search_query"`
	DisplayName types.String   `tfsdk:"display_name"`
	Topic       types.String   `tfsdk:"topic"`
	Timeouts    timeouts.Value `tfsdk:"timeouts"`
}

func (r *logSavedSearchResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = logSavedSearchTypeName
}

func (r *logSavedSearchResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a SLS Saved Search (Quick Search) resource.",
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
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the saved search. It is formatted as `<project>:<name>`.",
			},
			"project": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The name of the project where the saved search is created.",
			},
			"name": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.UTF8LengthBetween(3, 63),
				},
				Description: "The name of the saved search. It must be 3 to 63 characters long.",
			},
			"logstore": schema.StringAttribute{
				Required:    true,
				Description: "The logstore to which the saved search applies.",
			},
			"search_query": schema.StringAttribute{
				Required:    true,
				Description: "The query statement. You can specify a search statement and an analytics statement, separated by `|`.",
			},
			"display_name": schema.StringAttribute{
				Required:    true,
				Description: "The display name of the saved search.",
			},
			"topic": schema.StringAttribute{
				Optional: true,
				Computed: true,
				// The default keeps the planned value an empty string when the
				// attribute is removed from the configuration, so the update
				// request clears the topic filter instead of replaying the
				// prior value.
				Default:     stringdefault.StaticString(""),
				Description: "The topic of the logstore for the saved search. Defaults to an empty string, which means no topic filter; removing the attribute clears the topic.",
			},
		},
	}
}

func (r *logSavedSearchResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan logSavedSearchResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, logSavedSearchTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	service := NewService(r.Meta())
	project := plan.Project.ValueString()
	name := plan.Name.ValueString()
	id := logSavedSearchID(project, name)

	// CreateSavedSearch has no idempotency token and the name is unique within
	// the project, so an existing saved search must not be adopted.
	if _, preErr := service.DescribeLogSavedSearch(opCtx, id, time.Until(deadline)); preErr == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s", logSavedSearchTypeName),
			fmt.Sprintf("a SLS Saved Search named %s in project %s already exists; run `terraform import %s.<name> %s` to manage it instead of creating it", name, project, logSavedSearchTypeName, id),
		)
		return
	} else if !IsLogSavedSearchNotFoundError(preErr) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: checking the saved search name", logSavedSearchTypeName),
			preErr.Error(),
		)
		return
	}

	body := map[string]interface{}{
		"savedsearchName": name,
		"searchQuery":     plan.SearchQuery.ValueString(),
		"logstore":        plan.Logstore.ValueString(),
		"displayName":     plan.DisplayName.ValueString(),
		"topic":           savedSearchTopicValue(plan.Topic),
	}

	_, err := service.CreateLogSavedSearch(opCtx, project, body, time.Until(deadline))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s", logSavedSearchTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, logSavedSearchAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model, readErr := r.readLogSavedSearch(opCtx, id, plan, time.Until(deadline))
	if readErr != nil {
		// The saved search exists remotely even though the read-back failed.
		// Persist the identity so Terraform keeps tracking the object (it is
		// tainted after this error) and can destroy or replace it, instead of
		// leaving an orphan that later applies refuse to recreate.
		plan.Id = types.StringValue(id)
		resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s after create", logSavedSearchTypeName), readErr.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *logSavedSearchResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state logSavedSearchResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, logSavedSearchReadTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	model, err := r.readLogSavedSearch(opCtx, state.Id.ValueString(), state, time.Until(deadline))
	if err != nil {
		if IsLogSavedSearchNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s", logSavedSearchTypeName), err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *logSavedSearchResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state logSavedSearchResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, logSavedSearchTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	service := NewService(r.Meta())
	id := state.Id.ValueString()
	parts, err := logSavedSearchParseID(id)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", logSavedSearchTypeName), err.Error())
		return
	}

	body := map[string]interface{}{
		"savedsearchName": parts[1],
		"searchQuery":     plan.SearchQuery.ValueString(),
		"logstore":        plan.Logstore.ValueString(),
		"displayName":     plan.DisplayName.ValueString(),
		"topic":           savedSearchTopicValue(plan.Topic),
	}

	if _, err = service.UpdateLogSavedSearch(opCtx, id, body, time.Until(deadline)); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s", logSavedSearchTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, logSavedSearchNameAction(parts[1]), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model, readErr := r.readLogSavedSearch(opCtx, id, plan, time.Until(deadline))
	if readErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s after update", logSavedSearchTypeName), readErr.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *logSavedSearchResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state logSavedSearchResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, logSavedSearchTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	service := NewService(r.Meta())
	id := state.Id.ValueString()

	if _, err := service.DeleteLogSavedSearch(opCtx, id, time.Until(deadline)); err != nil {
		if IsLogSavedSearchNotFoundError(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s", logSavedSearchTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, logSavedSearchAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
	}
}

func (r *logSavedSearchResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// readLogSavedSearch maps GetSavedSearch onto the model.
func (r *logSavedSearchResource) readLogSavedSearch(ctx context.Context, id string, managedState logSavedSearchResourceModel, retryTimeout time.Duration) (*logSavedSearchResourceModel, error) {
	service := NewService(r.Meta())
	object, err := service.DescribeLogSavedSearch(ctx, id, retryTimeout)
	if err != nil {
		return nil, err
	}
	parts, err := logSavedSearchParseID(id)
	if err != nil {
		return nil, err
	}
	model := &logSavedSearchResourceModel{
		Id:          types.StringValue(id),
		Project:     types.StringValue(parts[0]),
		Name:        types.StringValue(savedSearchStringValue(object["savedsearchName"], parts[1])),
		Logstore:    types.StringValue(savedSearchStringValue(object["logstore"], "")),
		SearchQuery: types.StringValue(savedSearchStringValue(object["searchQuery"], "")),
		DisplayName: types.StringValue(savedSearchStringValue(object["displayName"], "")),
		Topic:       types.StringValue(savedSearchStringValue(object["topic"], "")),
		Timeouts:    managedState.Timeouts,
	}
	return model, nil
}

// logSavedSearchID joins project and name into the `project:name` identity.
func logSavedSearchID(project, name string) string {
	return fmt.Sprintf("%s%s%s", project, COLON_SEPARATED, name)
}

// savedSearchTopicValue maps an Optional+Computed topic to the API body:
// an unconfigured topic is sent as the empty-string API default.
func savedSearchTopicValue(topic types.String) string {
	if topic.IsNull() || topic.IsUnknown() {
		return ""
	}
	return topic.ValueString()
}

// savedSearchStringValue converts an API value to a string, falling back when
// the field is absent.
func savedSearchStringValue(v interface{}, fallback string) string {
	if v == nil {
		return fallback
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}
