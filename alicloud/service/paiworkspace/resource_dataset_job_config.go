package paiworkspace

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	datasetJobConfigTypeName = "alicloud_pai_workspace_dataset_job_config"

	datasetJobConfigDefaultTimeout = 5 * time.Minute
)

var (
	_ resource.Resource                   = &datasetJobConfigResource{}
	_ resource.ResourceWithImportState    = &datasetJobConfigResource{}
	_ resource.ResourceWithModifyPlan     = &datasetJobConfigResource{}
	_ resource.ResourceWithValidateConfig = &datasetJobConfigResource{}
)

func NewDatasetJobConfigResource() resource.Resource {
	return &datasetJobConfigResource{}
}

type datasetJobConfigResource struct {
	fwadapt.ResourceBase
}

// datasetJobConfigResourceModel is the tfsdk model of
// alicloud_pai_workspace_dataset_job_config. The composite id
// "<workspace_id>:<dataset_id>:<dataset_job_config_id>" carries every key the
// Get/Delete calls need; dataset_version is create-only and is not returned by
// GetDatasetJobConfig, so it is carried over from the prior state on refresh.
type datasetJobConfigResourceModel struct {
	Id                 types.String   `tfsdk:"id"`
	DatasetId          types.String   `tfsdk:"dataset_id"`
	DatasetJobConfigId types.String   `tfsdk:"dataset_job_config_id"`
	WorkspaceId        types.String   `tfsdk:"workspace_id"`
	ConfigType         types.String   `tfsdk:"config_type"`
	Config             types.Map      `tfsdk:"config"`
	DatasetVersion     types.String   `tfsdk:"dataset_version"`
	CreateTime         types.String   `tfsdk:"create_time"`
	ModifyTime         types.String   `tfsdk:"modify_time"`
	Timeouts           timeouts.Value `tfsdk:"timeouts"`
}

func (r *datasetJobConfigResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = datasetJobConfigTypeName
}

func (r *datasetJobConfigResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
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
			},
			"dataset_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"dataset_job_config_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// workspace_id is the scope component of the composite id used by
			// Get and Delete; changing it would silently address a different
			// config, so it replaces the resource.
			"workspace_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			// config_type selects the Config schema the service validates, and
			// the two supported types expect different Config documents, so it
			// is replaced together with the configuration rather than mutated
			// in place.
			"config_type": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.OneOf("MultimodalIntelligentTag", "MultimodalSemanticIndex"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			// The API models Config as a JSON string whose two documented shapes
			// depend on config_type. It is modeled as a map of strings keyed by the
			// API's documented JSON fields (`apiKey`, `defaultModelId`,
			// `defaultModelVersion`): protocol 5 (the SDKv2-shared muxed server)
			// cannot express nested attributes, and an ObjectType element would
			// force every variant field to appear in the configuration. A map keeps
			// the object structure without requiring unused fields, and the map is
			// serialized to the JSON object sent to the API. ValidateConfig enforces
			// the per-type keys and values. The value is marked sensitive because
			// the documents carry credentials; it is Optional+Computed because
			// Terraform omits sensitive values from import-generated configuration,
			// and ValidateConfig/ModifyPlan require a valid config on create.
			"config": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Sensitive:   true,
				PlanModifiers: []planmodifier.Map{
					mapplanmodifier.UseStateForUnknown(),
				},
			},
			// dataset_version is a create-only input: CreateDatasetJobConfig
			// accepts it, while GetDatasetJobConfig does not return it and
			// UpdateDatasetJobConfig does not accept it.
			"dataset_version": schema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"create_time": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"modify_time": schema.StringAttribute{
				Computed: true,
			},
		},
	}
}

func (r *datasetJobConfigResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config datasetJobConfigResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.Config.IsNull() || config.Config.IsUnknown() {
		return
	}
	if err := datasetJobConfigValidateValue(config.ConfigType, config.Config); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("config"), "Invalid config", err.Error())
	}
}

func (r *datasetJobConfigResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// A destroy plan has no configuration to validate.
	if req.Plan.Raw.IsNull() {
		return
	}
	if req.State.Raw.IsNull() {
		// A create must provide config. Read the configured value rather than
		// the plan so an omitted Optional+Computed attribute (unknown in the
		// plan) is still rejected at plan time instead of only during apply.
		var config datasetJobConfigResourceModel
		resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if config.Config.IsNull() && !config.Config.IsUnknown() {
			resp.Diagnostics.AddAttributeError(
				path.Root("config"),
				"Missing required argument",
				"The config attribute is required when creating a dataset job config; it may be omitted only when importing an existing one.",
			)
			return
		}
		if !config.Config.IsNull() && !config.Config.IsUnknown() {
			if err := datasetJobConfigValidateValue(config.ConfigType, config.Config); err != nil {
				resp.Diagnostics.AddAttributeError(path.Root("config"), "Invalid config", err.Error())
			}
		}
		return
	}
	var plan datasetJobConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state datasetJobConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Changing config_type replaces the resource: Terraform destroys the old
	// config before Create runs, so the config that Create will actually use
	// (including a value carried from prior state) must be known and valid for
	// the new config_type at plan time. In-place updates only touch the remote
	// object and may still defer unknown config values to apply.
	configTypeChanging := !plan.ConfigType.IsNull() && !plan.ConfigType.IsUnknown() &&
		!state.ConfigType.IsNull() && !state.ConfigType.IsUnknown() &&
		plan.ConfigType.ValueString() != state.ConfigType.ValueString()
	if configTypeChanging {
		if plan.Config.IsNull() || plan.Config.IsUnknown() {
			resp.Diagnostics.AddAttributeError(
				path.Root("config"),
				"Invalid config",
				"When config_type changes the config must be known and valid for the new config_type at plan time; set an explicit config so the existing config is not destroyed before validation.",
			)
			return
		}
	} else if plan.Config.IsNull() || plan.Config.IsUnknown() {
		return
	}
	if err := datasetJobConfigValidateValue(plan.ConfigType, plan.Config); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("config"), "Invalid config", err.Error())
	}
}

func (r *datasetJobConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan datasetJobConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	datasetId := plan.DatasetId.ValueString()
	if plan.Config.IsNull() || plan.Config.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("config"),
			"Missing required argument",
			"The config attribute must be known and non-empty when creating a dataset job config; it may be omitted only when importing an existing one.",
		)
		return
	}
	if err := datasetJobConfigValidateValue(plan.ConfigType, plan.Config); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("config"), "Invalid config", err.Error())
		return
	}
	configJSON, err := datasetJobConfigConfigJSON(plan.Config)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("config"), "Invalid config", err.Error())
		return
	}
	body := map[string]interface{}{
		"WorkspaceId": plan.WorkspaceId.ValueString(),
		"ConfigType":  plan.ConfigType.ValueString(),
		"Config":      configJSON,
	}
	if !plan.DatasetVersion.IsNull() {
		body["DatasetVersion"] = plan.DatasetVersion.ValueString()
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, datasetJobConfigDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	service := NewService(r.Meta())
	rawConfigId, err := service.CreateDatasetJobConfigContext(opCtx, datasetId, body)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateDatasetJobConfig", datasetJobConfigTypeName),
			err.Error(),
		)
		return
	}

	id := fmt.Sprintf("%s:%s:%s", plan.WorkspaceId.ValueString(), datasetId, rawConfigId)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := service.DescribeDatasetJobConfigContext(opCtx, id)
	if err != nil {
		// The remote config exists and its id is known; keep that identity in
		// state so the object stays manageable instead of becoming an orphan.
		resp.Diagnostics.Append(resp.State.Set(ctx, datasetJobConfigPartialModel(plan, id, rawConfigId))...)
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Reading %s after create failed", datasetJobConfigTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetDatasetJobConfig", errs.AlibabaCloudSdkGoERROR).Error()+"; the created id was kept in state and will be refreshed on the next plan",
		)
		return
	}
	model, err := datasetJobConfigState(object, id, plan.DatasetVersion)
	if err != nil {
		// The remote config was created and its id is known even though the
		// response could not be mapped; keep the known identity in state so the
		// object can be refreshed or destroyed instead of becoming an orphan.
		resp.Diagnostics.Append(resp.State.Set(ctx, datasetJobConfigPartialModel(plan, id, rawConfigId))...)
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Reading %s after create returned an unusable response", datasetJobConfigTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetDatasetJobConfig", errs.AlibabaCloudSdkGoERROR).Error()+"; the created id was kept in state and will be refreshed on the next plan",
		)
		return
	}
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *datasetJobConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state datasetJobConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		return
	}
	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, datasetJobConfigDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	object, err := NewService(r.Meta()).DescribeDatasetJobConfigContext(opCtx, id)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetDatasetJobConfig", datasetJobConfigTypeName),
			err.Error(),
		)
		return
	}

	model, err := datasetJobConfigState(object, id, state.DatasetVersion)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: mapping GetDatasetJobConfig response", datasetJobConfigTypeName),
			err.Error(),
		)
		return
	}
	model.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *datasetJobConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan datasetJobConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := plan.Id.ValueString()

	// UpdateDatasetJobConfig carries the whole configuration; send every
	// non-key field even when only config changed so a partial body does not
	// clear the untouched values. An omitted config keeps the prior value
	// instead of sending an empty string.
	var state datasetJobConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	config := plan.Config
	if config.IsNull() || config.IsUnknown() {
		config = state.Config
	}
	if config.IsNull() || config.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("config"),
			"Missing required argument",
			"UpdateDatasetJobConfig requires a non-empty config; set it in the configuration.",
		)
		return
	}
	if err := datasetJobConfigValidateValue(plan.ConfigType, config); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("config"), "Invalid config", err.Error())
		return
	}
	configJSON, err := datasetJobConfigConfigJSON(config)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("config"), "Invalid config", err.Error())
		return
	}
	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, datasetJobConfigDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	body := map[string]interface{}{
		"WorkspaceId": plan.WorkspaceId.ValueString(),
		"ConfigType":  plan.ConfigType.ValueString(),
		"Config":      configJSON,
	}
	service := NewService(r.Meta())
	if err := service.UpdateDatasetJobConfigContext(opCtx, id, body); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateDatasetJobConfig", datasetJobConfigTypeName),
			err.Error(),
		)
		return
	}

	// The update is already committed remotely; read the new configuration
	// with an independent budget so an exhausted operation deadline cannot turn
	// the applied update into a failed apply with stale state.
	readCtx, cancelRead := datasetJobConfigRecoveryContext(opCtx)
	defer cancelRead()
	object, err := service.DescribeDatasetJobConfigContext(readCtx, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading the updated config", datasetJobConfigTypeName),
			err.Error(),
		)
		return
	}
	model, err := datasetJobConfigState(object, id, plan.DatasetVersion)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: mapping GetDatasetJobConfig response", datasetJobConfigTypeName),
			err.Error(),
		)
		return
	}
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *datasetJobConfigResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state datasetJobConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, datasetJobConfigDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	service := NewService(r.Meta())
	if err := service.DeleteDatasetJobConfigContext(opCtx, id); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteDatasetJobConfig", datasetJobConfigTypeName),
			err.Error(),
		)
		return
	}

	stateConf := helper.BuildStateConf([]string{"Available"}, []string{}, time.Until(deadline), time.Second, service.DatasetJobConfigStateRefreshFuncContext(opCtx, id))
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the config to be removed", datasetJobConfigTypeName),
			errs.WrapErrorf(err, errs.IdMsg, id).Error(),
		)
		return
	}
}

func (r *datasetJobConfigResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// datasetJobConfigConfigFromAPI parses the API's JSON Config string into the
// map of strings held in state.
func datasetJobConfigConfigFromAPI(raw string) (types.Map, error) {
	nullMap := types.MapNull(types.StringType)
	if strings.TrimSpace(raw) == "" {
		return nullMap, fmt.Errorf("Config in the GetDatasetJobConfig response is empty")
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return nullMap, fmt.Errorf("Config in the GetDatasetJobConfig response is not a JSON object: %v", err)
	}
	values := map[string]attr.Value{}
	for key, rawValue := range parsed {
		if rawValue == nil {
			// A JSON null cannot be represented by the map<string> model and is
			// not silently dropped, which would make write and read non-inverse.
			return nullMap, fmt.Errorf("%s in Config is null, which cannot be mapped to a string", key)
		}
		value, ok := rawValue.(string)
		if !ok {
			return nullMap, fmt.Errorf("%s in Config is %T, not a string", key, rawValue)
		}
		values[key] = types.StringValue(value)
	}
	result, diags := types.MapValue(types.StringType, values)
	if diags.HasError() {
		return nullMap, fmt.Errorf("mapping Config: %v", diags)
	}
	return result, nil
}

// datasetJobConfigConfigJSON serializes the config map into the JSON object
// string the API expects.
func datasetJobConfigConfigJSON(config types.Map) (string, error) {
	if config.IsNull() || config.IsUnknown() {
		return "", fmt.Errorf("config is required")
	}
	elements := config.Elements()
	if len(elements) == 0 {
		return "", fmt.Errorf("config must not be empty")
	}
	payload := map[string]string{}
	for key, raw := range elements {
		value, ok := raw.(types.String)
		if !ok || value.IsNull() || value.IsUnknown() {
			return "", fmt.Errorf("config[%q] must be a known string", key)
		}
		if strings.TrimSpace(value.ValueString()) == "" {
			return "", fmt.Errorf("%s must not be empty", key)
		}
		payload[key] = value.ValueString()
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("encoding config: %v", err)
	}
	return string(encoded), nil
}

// datasetJobConfigValidateValue enforces the documented Config document: the
// required fields depend on config_type. Unknown map elements are deferred to
// apply (ValidateConfig must not reject values that are not resolvable yet),
// while required keys must still exist and not be known-empty/null at plan time.
func datasetJobConfigValidateValue(configType types.String, config types.Map) error {
	if config.IsNull() {
		return fmt.Errorf("config is required")
	}
	if config.IsUnknown() {
		return nil
	}
	elements := config.Elements()
	if len(elements) == 0 {
		return fmt.Errorf("config must not be empty")
	}
	pay := map[string]string{}
	pending := map[string]bool{}
	for key, raw := range elements {
		value, ok := raw.(types.String)
		if !ok {
			return fmt.Errorf("%s must be a string", key)
		}
		if value.IsNull() {
			return fmt.Errorf("%s must not be null", key)
		}
		if value.IsUnknown() {
			pending[key] = true
			continue
		}
		if strings.TrimSpace(value.ValueString()) == "" {
			return fmt.Errorf("%s must not be empty", key)
		}
		pay[key] = value.ValueString()
	}
	if len(pay) == 0 && len(pending) == 0 {
		return fmt.Errorf("config must not be empty")
	}
	if configType.IsNull() || configType.IsUnknown() {
		return nil
	}
	hasKey := func(key string) bool {
		return strings.TrimSpace(pay[key]) != "" || pending[key]
	}
	switch configType.ValueString() {
	case "MultimodalIntelligentTag":
		if !hasKey("apiKey") {
			return fmt.Errorf("config for MultimodalIntelligentTag must contain a non-empty apiKey string")
		}
	case "MultimodalSemanticIndex":
		if !hasKey("defaultModelId") || !hasKey("defaultModelVersion") {
			return fmt.Errorf("config for MultimodalSemanticIndex must contain non-empty defaultModelId and defaultModelVersion strings")
		}
	}
	return nil
}

// datasetJobConfigPartialModel builds a state consisting only of known values
// after a Create already committed a remote config: the generated identity and
// the planned inputs. It carries no unknown values so Terraform can persist it
// and keep the created object manageable even when the post-create read fails.
func datasetJobConfigPartialModel(plan datasetJobConfigResourceModel, id, rawConfigId string) datasetJobConfigResourceModel {
	return datasetJobConfigResourceModel{
		Id:                 types.StringValue(id),
		DatasetId:          plan.DatasetId,
		DatasetJobConfigId: types.StringValue(rawConfigId),
		WorkspaceId:        plan.WorkspaceId,
		ConfigType:         plan.ConfigType,
		Config:             plan.Config,
		DatasetVersion:     plan.DatasetVersion,
		Timeouts:           plan.Timeouts,
	}
}

// datasetJobConfigState maps a GetDatasetJobConfig response into the model.
// The composite id is the identity source for workspace_id, dataset_id and
// dataset_job_config_id so an empty API echo cannot replace configured values;
// the response is validated against it instead. dataset_version has no Get
// representation and is carried over from prior state.
func datasetJobConfigState(object map[string]interface{}, id string, priorDatasetVersion types.String) (datasetJobConfigResourceModel, error) {
	parts := strings.Split(id, ":")
	if len(parts) != 3 {
		return datasetJobConfigResourceModel{}, fmt.Errorf("invalid DatasetJobConfig Resource Id %q: expected 3 parts, got %d", id, len(parts))
	}
	workspaceId, err := datasetJobConfigIdentityValue(object, "WorkspaceId", parts[0])
	if err != nil {
		return datasetJobConfigResourceModel{}, err
	}
	datasetId, err := datasetJobConfigIdentityValue(object, "DatasetId", parts[1])
	if err != nil {
		return datasetJobConfigResourceModel{}, err
	}
	configType, err := datasetJobConfigRequiredString(object, "ConfigType")
	if err != nil {
		return datasetJobConfigResourceModel{}, err
	}
	rawConfig, ok := object["Config"].(string)
	if !ok || rawConfig == "" {
		return datasetJobConfigResourceModel{}, fmt.Errorf("Config is missing from the GetDatasetJobConfig response")
	}
	config, err := datasetJobConfigConfigFromAPI(rawConfig)
	if err != nil {
		return datasetJobConfigResourceModel{}, err
	}
	return datasetJobConfigResourceModel{
		Id:                 types.StringValue(id),
		DatasetId:          types.StringValue(datasetId),
		DatasetJobConfigId: types.StringValue(parts[2]),
		WorkspaceId:        types.StringValue(workspaceId),
		ConfigType:         configType,
		Config:             config,
		DatasetVersion:     priorDatasetVersion,
		CreateTime:         datasetJobConfigString(object["CreateTime"]),
		ModifyTime:         datasetJobConfigString(object["ModifyTime"]),
	}, nil
}

// datasetJobConfigIdentityValue validates that a key echoed by the API still
// matches the identity carried in the resource id; a missing echo falls back to
// the id because those fields are not always returned on every call.
func datasetJobConfigIdentityValue(object map[string]interface{}, field, expected string) (string, error) {
	raw, ok := object[field]
	if !ok || raw == nil {
		return expected, nil
	}
	value, ok := raw.(string)
	if !ok || value != expected {
		return "", fmt.Errorf("%s in the GetDatasetJobConfig response is %T %v, which does not match the resource id component %q", field, raw, raw, expected)
	}
	return value, nil
}

func datasetJobConfigRequiredString(object map[string]interface{}, field string) (types.String, error) {
	raw, ok := object[field]
	if !ok || raw == nil {
		return types.StringNull(), fmt.Errorf("%s is missing from the GetDatasetJobConfig response", field)
	}
	value, ok := raw.(string)
	if !ok || value == "" {
		return types.StringNull(), fmt.Errorf("%s in the GetDatasetJobConfig response is %T %v, not a non-empty string", field, raw, raw)
	}
	return types.StringValue(value), nil
}

func datasetJobConfigString(raw interface{}) types.String {
	if value, ok := raw.(string); ok && value != "" {
		return types.StringValue(value)
	}
	return types.StringNull()
}

func datasetJobConfigItemPath(datasetId, datasetJobConfigId string) string {
	return fmt.Sprintf("/api/v1/datasets/%s/datasetjobconfigs/%s", url.PathEscape(datasetId), url.PathEscape(datasetJobConfigId))
}

// datasetJobConfigPageSignature identifies a page by the config ids it
// contains; a repeated signature means PageNumber was ignored.
func datasetJobConfigPageSignature(items []interface{}) string {
	var builder strings.Builder
	builder.WriteString(strconv.Itoa(len(items)))
	for _, rawItem := range items {
		item, ok := rawItem.(map[string]interface{})
		if !ok {
			continue
		}
		id, _ := item["DatasetJobConfigId"].(string)
		builder.WriteString("|")
		builder.WriteString(id)
	}
	return builder.String()
}

// datasetJobConfigRedactResponse returns a shallow copy of a response whose
// Config values are masked, so debug logging cannot print credentials such as
// the MultimodalIntelligentTag apiKey.
func datasetJobConfigRedactResponse(response map[string]interface{}) map[string]interface{} {
	if response == nil {
		return nil
	}
	redacted := make(map[string]interface{}, len(response))
	for key, value := range response {
		redacted[key] = value
	}
	if _, ok := redacted["Config"]; ok {
		redacted["Config"] = "<redacted>"
	}
	if items, ok := redacted["DatasetJobConfigs"].([]interface{}); ok {
		redactedItems := make([]interface{}, 0, len(items))
		for _, rawItem := range items {
			item, ok := rawItem.(map[string]interface{})
			if !ok {
				redactedItems = append(redactedItems, rawItem)
				continue
			}
			redactedItem := make(map[string]interface{}, len(item))
			for key, value := range item {
				redactedItem[key] = value
			}
			if _, ok := redactedItem["Config"]; ok {
				redactedItem["Config"] = "<redacted>"
			}
			redactedItems = append(redactedItems, redactedItem)
		}
		redacted["DatasetJobConfigs"] = redactedItems
	}
	return redacted
}

// datasetJobConfigRedactBody masks Config in a request body before logging.
func datasetJobConfigRedactBody(body map[string]interface{}) map[string]interface{} {
	if body == nil {
		return nil
	}
	redacted := make(map[string]interface{}, len(body))
	for key, value := range body {
		redacted[key] = value
	}
	if _, ok := redacted["Config"]; ok {
		redacted["Config"] = "<redacted>"
	}
	return redacted
}

// datasetJobConfigTotalCount accepts the JSON number representations the ROA
// client can hand back (float64, json.Number, int, string).
func datasetJobConfigTotalCount(raw interface{}) (int, bool) {
	switch value := raw.(type) {
	case float64:
		return int(value), true
	case json.Number:
		parsed, err := value.Int64()
		return int(parsed), err == nil
	case int:
		return value, true
	case int64:
		return int(value), true
	case string:
		parsed, err := strconv.Atoi(value)
		return parsed, err == nil
	default:
		return 0, false
	}
}
