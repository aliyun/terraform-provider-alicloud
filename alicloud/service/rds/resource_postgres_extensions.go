package rds

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const postgresExtensionsResourceTypeName = "alicloud_rds_postgres_extensions"

var (
	_ resource.Resource                   = &postgresExtensionsResource{}
	_ resource.ResourceWithConfigure      = &postgresExtensionsResource{}
	_ resource.ResourceWithImportState    = &postgresExtensionsResource{}
	_ resource.ResourceWithIdentity       = &postgresExtensionsResource{}
	_ resource.ResourceWithValidateConfig = &postgresExtensionsResource{}
)

func NewPostgresExtensionsResource() resource.Resource {
	return &postgresExtensionsResource{}
}

type postgresExtensionsResource struct {
	fwadapt.ResourceBase
}

type postgresExtensionsResourceModel struct {
	DBInstanceID types.String   `tfsdk:"db_instance_id"`
	DBName       types.String   `tfsdk:"db_name"`
	Extensions   types.Set      `tfsdk:"extensions"`
	AccountName  types.String   `tfsdk:"account_name"`
	Timeouts     timeouts.Value `tfsdk:"timeouts"`
}

type postgresExtensionsIdentityModel struct {
	DBInstanceID types.String `tfsdk:"db_instance_id"`
	DBName       types.String `tfsdk:"db_name"`
}

type postgresExtension struct {
	Name    string
	Version string
	Owner   string
}

func (r *postgresExtensionsResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = postgresExtensionsResourceTypeName
}

func (r *postgresExtensionsResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a set of extensions in one RDS PostgreSQL database. It does not modify instance parameters.",
		Attributes: map[string]schema.Attribute{
			"db_instance_id": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "The RDS PostgreSQL instance ID.",
			},
			"db_name": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "The target database name.",
			},
			"extensions": schema.SetAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "The extensions to manage in the target database. One or more extension names are supported.",
			},
			"account_name": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "The privileged account used to install extensions.",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{Create: true, Read: true, Update: true, Delete: true}),
		},
	}
}

func (r *postgresExtensionsResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = identityschema.Schema{
		Attributes: map[string]identityschema.Attribute{
			"db_instance_id": identityschema.StringAttribute{RequiredForImport: true},
			"db_name":        identityschema.StringAttribute{RequiredForImport: true},
		},
	}
}

func (r *postgresExtensionsResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config postgresExtensionsResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(validatePostgresExtensionsModel(ctx, config, false)...)
}

func (r *postgresExtensionsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan postgresExtensionsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(validatePostgresExtensionsModel(ctx, plan, true)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if r.Meta() == nil {
		resp.Diagnostics.AddError("Provider Meta Not Injected", "The PostgreSQL extensions resource did not receive the provider client. Please report this issue to the provider developers.")
		return
	}
	operationTimeout, diagnostics := plan.Timeouts.Create(ctx, 20*time.Minute)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	names, diagnostics := postgresExtensionsSetNames(ctx, plan.Extensions)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	installed, err := postgresExtensionsInstalled(ctx, r.Meta(), plan.DBInstanceID.ValueString(), plan.DBName.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Creating alicloud_rds_postgres_extensions: calling DescribePostgresExtensions", err.Error())
		return
	}
	missing := postgresExtensionsMissing(names, installed)
	if len(missing) > 0 {
		if err := r.validateCreatePrerequisites(ctx, plan.DBInstanceID.ValueString(), missing); err != nil {
			resp.Diagnostics.AddError("Creating alicloud_rds_postgres_extensions: prerequisites", err.Error())
			return
		}
		if err := postgresExtensionsCreate(ctx, r.Meta(), plan, missing); err != nil {
			resp.Diagnostics.AddError("Creating alicloud_rds_postgres_extensions: calling CreatePostgresExtensions", err.Error())
			return
		}
		resp.Diagnostics.Append(setPostgresExtensionsState(ctx, &resp.State, resp.Identity, plan)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if _, err := postgresExtensionsWait(ctx, r.Meta(), plan.DBInstanceID.ValueString(), plan.DBName.ValueString(), missing, true, operationTimeout); err != nil {
			resp.Diagnostics.AddError("Creating alicloud_rds_postgres_extensions: waiting for CreatePostgresExtensions", err.Error())
			return
		}
	}
	resp.Diagnostics.Append(setPostgresExtensionsState(ctx, &resp.State, resp.Identity, plan)...)
}

func (r *postgresExtensionsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state postgresExtensionsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if r.Meta() == nil {
		resp.Diagnostics.AddError("Provider Meta Not Injected", "The PostgreSQL extensions resource did not receive the provider client. Please report this issue to the provider developers.")
		return
	}
	operationTimeout, diagnostics := state.Timeouts.Read(ctx, 5*time.Minute)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	names, diagnostics := postgresExtensionsSetNames(ctx, state.Extensions)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	installed, err := postgresExtensionsInstalled(ctx, r.Meta(), state.DBInstanceID.ValueString(), state.DBName.ValueString())
	if err != nil && !postgresExtensionNotFound(err) {
		resp.Diagnostics.AddError("Reading alicloud_rds_postgres_extensions: calling DescribePostgresExtensions", err.Error())
		return
	}
	var remaining []string
	if err == nil {
		remaining = postgresExtensionsPresent(names, installed)
	}
	if len(remaining) == 0 {
		state.Extensions = postgresExtensionsSetValue(nil)
		resp.Diagnostics.Append(setPostgresExtensionsIdentity(ctx, resp.Identity, postgresExtensionsIdentityFromModel(state))...)
		resp.State.RemoveResource(ctx)
		return
	}
	state.Extensions = postgresExtensionsSetValue(remaining)
	postgresExtensionsBackfillAccount(&state, remaining, installed)
	resp.Diagnostics.Append(setPostgresExtensionsState(ctx, &resp.State, resp.Identity, state)...)
}

func (r *postgresExtensionsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var state, plan postgresExtensionsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(validatePostgresExtensionsModel(ctx, plan, true)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if r.Meta() == nil {
		resp.Diagnostics.AddError("Provider Meta Not Injected", "The PostgreSQL extensions resource did not receive the provider client. Please report this issue to the provider developers.")
		return
	}
	operationTimeout, diagnostics := plan.Timeouts.Update(ctx, 20*time.Minute)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	oldNames, diagnostics := postgresExtensionsSetNames(ctx, state.Extensions)
	resp.Diagnostics.Append(diagnostics...)
	newNames, diagnostics := postgresExtensionsSetNames(ctx, plan.Extensions)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	additions := postgresExtensionsDifference(newNames, oldNames)
	removals := postgresExtensionsDifference(oldNames, newNames)
	installed, err := postgresExtensionsInstalled(ctx, r.Meta(), plan.DBInstanceID.ValueString(), plan.DBName.ValueString())
	if err != nil && !postgresExtensionNotFound(err) {
		resp.Diagnostics.AddError("Updating alicloud_rds_postgres_extensions: calling DescribePostgresExtensions", err.Error())
		return
	}
	if postgresExtensionNotFound(err) {
		resp.Diagnostics.Append(setPostgresExtensionsIdentity(ctx, resp.Identity, postgresExtensionsIdentityFromModel(plan))...)
		resp.State.RemoveResource(ctx)
		return
	}

	missing := postgresExtensionsMissing(additions, installed)
	if len(missing) > 0 {
		if err := r.validateCreatePrerequisites(ctx, plan.DBInstanceID.ValueString(), missing); err != nil {
			resp.Diagnostics.AddError("Updating alicloud_rds_postgres_extensions: prerequisites", err.Error())
			return
		}
		if err := postgresExtensionsCreate(ctx, r.Meta(), plan, missing); err != nil {
			resp.Diagnostics.AddError("Updating alicloud_rds_postgres_extensions: calling CreatePostgresExtensions", err.Error())
			return
		}
		plan.Extensions = postgresExtensionsSetValue(postgresExtensionsNormalizeNames(append(oldNames, additions...)))
		resp.Diagnostics.Append(setPostgresExtensionsState(ctx, &resp.State, resp.Identity, plan)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if _, err := postgresExtensionsWait(ctx, r.Meta(), plan.DBInstanceID.ValueString(), plan.DBName.ValueString(), missing, true, operationTimeout); err != nil {
			resp.Diagnostics.AddError("Updating alicloud_rds_postgres_extensions: waiting for CreatePostgresExtensions", err.Error())
			return
		}
	}
	present := postgresExtensionsPresent(removals, installed)
	if len(present) > 0 {
		if err := postgresExtensionsDelete(ctx, r.Meta(), plan, present); err != nil && !postgresExtensionNotFound(err) {
			resp.Diagnostics.AddError("Updating alicloud_rds_postgres_extensions: calling DeletePostgresExtensions", err.Error())
			return
		}
		plan.Extensions = postgresExtensionsSetValue(postgresExtensionsNormalizeNames(append(oldNames, additions...)))
		resp.Diagnostics.Append(setPostgresExtensionsState(ctx, &resp.State, resp.Identity, plan)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if _, err := postgresExtensionsWait(ctx, r.Meta(), plan.DBInstanceID.ValueString(), plan.DBName.ValueString(), present, false, operationTimeout); err != nil {
			resp.Diagnostics.AddError("Updating alicloud_rds_postgres_extensions: waiting for DeletePostgresExtensions", err.Error())
			return
		}
	}
	plan.Extensions = postgresExtensionsSetValue(newNames)
	resp.Diagnostics.Append(setPostgresExtensionsState(ctx, &resp.State, resp.Identity, plan)...)
}

func (r *postgresExtensionsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state postgresExtensionsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if r.Meta() == nil {
		resp.Diagnostics.AddError("Provider Meta Not Injected", "The PostgreSQL extensions resource did not receive the provider client. Please report this issue to the provider developers.")
		return
	}
	operationTimeout, diagnostics := state.Timeouts.Delete(ctx, 10*time.Minute)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	names, diagnostics := postgresExtensionsSetNames(ctx, state.Extensions)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	installed, err := postgresExtensionsInstalled(ctx, r.Meta(), state.DBInstanceID.ValueString(), state.DBName.ValueString())
	if postgresExtensionNotFound(err) {
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Deleting alicloud_rds_postgres_extensions: calling DescribePostgresExtensions", err.Error())
		return
	}
	present := postgresExtensionsPresent(postgresExtensionsWithoutSystem(names), installed)
	if len(present) == 0 {
		return
	}
	if err := postgresExtensionsDelete(ctx, r.Meta(), state, present); err != nil && !postgresExtensionNotFound(err) {
		resp.Diagnostics.AddError("Deleting alicloud_rds_postgres_extensions: calling DeletePostgresExtensions", err.Error())
		return
	}
	if _, err := postgresExtensionsWait(ctx, r.Meta(), state.DBInstanceID.ValueString(), state.DBName.ValueString(), present, false, operationTimeout); err != nil {
		resp.Diagnostics.AddError("Deleting alicloud_rds_postgres_extensions: waiting for DeletePostgresExtensions", err.Error())
	}
}

func (r *postgresExtensionsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var identity postgresExtensionsIdentityModel
	var names []string
	identityImport := req.Identity != nil && !req.Identity.Raw.IsFullyNull()
	if identityImport {
		resp.Diagnostics.Append(req.Identity.Get(ctx, &identity)...)
	} else {
		parts := strings.Split(req.ID, ":")
		if len(parts) != 3 {
			resp.Diagnostics.AddError("Invalid Import ID", "The import ID must use the format `<db_instance_id>:<db_name>:<extension>[,<extension>...]`.")
			return
		}
		identity = postgresExtensionsIdentityModel{
			DBInstanceID: types.StringValue(parts[0]),
			DBName:       types.StringValue(parts[1]),
		}
		extensions := postgresExtensionsSetValue(strings.Split(parts[2], ","))
		resp.Diagnostics.Append(validatePostgresExtensionsSet(ctx, extensions, true)...)
		var diagnostics diag.Diagnostics
		names, diagnostics = postgresExtensionsSetNames(ctx, extensions)
		resp.Diagnostics.Append(diagnostics...)
	}
	resp.Diagnostics.Append(validatePostgresExtensionsIdentity(identity, true)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if identityImport {
		if r.Meta() == nil {
			resp.Diagnostics.AddError("Provider Meta Not Injected", "The PostgreSQL extensions resource did not receive the provider client. Please report this issue to the provider developers.")
			return
		}
		installed, err := postgresExtensionsInstalled(ctx, r.Meta(), identity.DBInstanceID.ValueString(), identity.DBName.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Importing alicloud_rds_postgres_extensions: calling DescribePostgresExtensions", err.Error())
			return
		}
		names = make([]string, 0, len(installed))
		for name := range installed {
			if name != "plpgsql" {
				names = append(names, name)
			}
		}
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("db_instance_id"), identity.DBInstanceID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("db_name"), identity.DBName)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("extensions"), postgresExtensionsSetValue(names))...)
	resp.Diagnostics.Append(setPostgresExtensionsIdentity(ctx, resp.Identity, identity)...)
}

func (r *postgresExtensionsResource) validateCreatePrerequisites(ctx context.Context, instanceID string, names []string) error {
	response, err := postgresExtensionRequest(ctx, r.Meta(), "DescribeDBInstanceAttribute", map[string]interface{}{"DBInstanceId": instanceID})
	if err != nil {
		return err
	}
	instance, err := postgresExtensionInstance(response)
	if err != nil {
		return err
	}
	if status := instance["DBInstanceStatus"]; status != "Running" {
		return fmt.Errorf("cannot manage extensions `%s` while the instance status is `%v`; retry when the instance is `Running`", strings.Join(names, ","), status)
	}
	if !slices.Contains(names, "pgaudit") {
		return nil
	}
	if err := pgAuditValidateVersion(instance); err != nil {
		return err
	}
	response, err = postgresExtensionRequest(ctx, r.Meta(), "DescribeParameters", map[string]interface{}{"DBInstanceId": instanceID})
	if err != nil {
		return err
	}
	return pgAuditValidatePreload(response)
}

func postgresExtensionRequest(ctx context.Context, client *connectivity.AliyunClient, api string, request map[string]interface{}) (map[string]interface{}, error) {
	return client.RpcPostWithContext(ctx, "rds", "2014-08-15", api, map[string]interface{}{}, request)
}

func postgresExtensionsCreate(ctx context.Context, client *connectivity.AliyunClient, model postgresExtensionsResourceModel, names []string) error {
	_, err := postgresExtensionRequest(ctx, client, "CreatePostgresExtensions", map[string]interface{}{
		"DBInstanceId": model.DBInstanceID.ValueString(),
		"DBNames":      model.DBName.ValueString(),
		"Extensions":   strings.Join(names, ","),
		"AccountName":  model.AccountName.ValueString(),
		"ClientToken":  helper.BuildClientToken("CreatePostgresExtensions"),
	})
	return err
}

func postgresExtensionsDelete(ctx context.Context, client *connectivity.AliyunClient, model postgresExtensionsResourceModel, names []string) error {
	_, err := postgresExtensionRequest(ctx, client, "DeletePostgresExtensions", map[string]interface{}{
		"DBInstanceId": model.DBInstanceID.ValueString(),
		"DBNames":      model.DBName.ValueString(),
		"Extensions":   strings.Join(names, ","),
		"ClientToken":  helper.BuildClientToken("DeletePostgresExtensions"),
	})
	return err
}

func postgresExtensionsInstalled(ctx context.Context, client *connectivity.AliyunClient, instanceID, dbName string) (map[string]postgresExtension, error) {
	response, err := postgresExtensionRequest(ctx, client, "DescribePostgresExtensions", map[string]interface{}{
		"DBInstanceId": instanceID,
		"DBName":       dbName,
	})
	if err != nil {
		return nil, err
	}
	entries, ok := response["InstalledExtensions"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("DescribePostgresExtensions response is missing a valid `InstalledExtensions` list")
	}
	installed := make(map[string]postgresExtension, len(entries))
	for _, raw := range entries {
		entry, ok := raw.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("`InstalledExtensions` contains an invalid entry")
		}
		name, ok := entry["Name"].(string)
		if !ok || name == "" {
			return nil, fmt.Errorf("`InstalledExtensions` entry is missing `Name`")
		}
		extension := postgresExtension{Name: name}
		extension.Version, _ = entry["InstalledVersion"].(string)
		extension.Owner, _ = entry["Owner"].(string)
		installed[name] = extension
	}
	return installed, nil
}

func postgresExtensionsWait(ctx context.Context, client *connectivity.AliyunClient, instanceID, dbName string, names []string, installed bool, timeout time.Duration) (map[string]postgresExtension, error) {
	var result map[string]postgresExtension
	stateConf := &retry.StateChangeConf{
		Pending:    []string{"Pending"},
		Target:     []string{"Completed"},
		Timeout:    timeout,
		MinTimeout: 2 * time.Second,
		Refresh: func() (interface{}, string, error) {
			response, err := postgresExtensionRequest(ctx, client, "DescribeDBInstanceAttribute", map[string]interface{}{"DBInstanceId": instanceID})
			if err != nil {
				return nil, "", err
			}
			instance, err := postgresExtensionInstance(response)
			if err != nil {
				return nil, "", err
			}
			if instance["DBInstanceStatus"] != "Running" {
				return instance, "Pending", nil
			}
			current, err := postgresExtensionsInstalled(ctx, client, instanceID, dbName)
			if err != nil {
				if !installed && postgresExtensionNotFound(err) {
					return map[string]postgresExtension{}, "Completed", nil
				}
				return nil, "", err
			}
			present := len(postgresExtensionsPresent(names, current))
			if (installed && present == len(names)) || (!installed && present == 0) {
				result = current
				return current, "Completed", nil
			}
			return current, "Pending", nil
		},
	}
	_, err := stateConf.WaitForStateContext(ctx)
	return result, err
}

func postgresExtensionInstance(response map[string]interface{}) (map[string]interface{}, error) {
	items, ok := response["Items"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("DescribeDBInstanceAttribute response is missing `Items`")
	}
	instances, ok := items["DBInstanceAttribute"].([]interface{})
	if !ok || len(instances) != 1 {
		return nil, fmt.Errorf("DescribeDBInstanceAttribute response must contain exactly one `DBInstanceAttribute`")
	}
	instance, ok := instances[0].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("DescribeDBInstanceAttribute response contains an invalid `DBInstanceAttribute`")
	}
	if instance["Engine"] != "PostgreSQL" {
		return nil, fmt.Errorf("PostgreSQL extensions resource supports only `PostgreSQL`, got Engine `%v`", instance["Engine"])
	}
	status, ok := instance["DBInstanceStatus"].(string)
	if !ok || status == "" {
		return nil, fmt.Errorf("DescribeDBInstanceAttribute response is missing `DBInstanceStatus`")
	}
	return instance, nil
}

func pgAuditValidateVersion(instance map[string]interface{}) error {
	engineVersion, ok := instance["EngineVersion"].(string)
	major, err := strconv.Atoi(strings.SplitN(engineVersion, ".", 2)[0])
	if !ok || err != nil || major <= 0 {
		return fmt.Errorf("pgAudit prerequisite check failed: DescribeDBInstanceAttribute returned invalid EngineVersion `%s`", engineVersion)
	}
	if major < 10 {
		return fmt.Errorf("pgAudit prerequisite not satisfied: PostgreSQL `10` or later is required, current EngineVersion `%s`", engineVersion)
	}
	kernelVersion, ok := instance["CurrentKernelVersion"].(string)
	separator := strings.LastIndex(kernelVersion, "_")
	if !ok || separator < 0 || separator == len(kernelVersion)-1 {
		return fmt.Errorf("pgAudit prerequisite check failed: DescribeDBInstanceAttribute returned invalid CurrentKernelVersion `%s`", kernelVersion)
	}
	minorVersion, err := strconv.Atoi(kernelVersion[separator+1:])
	if err != nil || len(kernelVersion[separator+1:]) != 8 {
		return fmt.Errorf("pgAudit prerequisite check failed: DescribeDBInstanceAttribute returned invalid CurrentKernelVersion `%s`", kernelVersion)
	}
	required := 20210531
	if major == 17 {
		required = 20241030
	}
	if minorVersion < required {
		return fmt.Errorf("pgAudit prerequisite not satisfied: PostgreSQL `%d` requires minor engine version `%d` or later, current CurrentKernelVersion `%s`", major, required, kernelVersion)
	}
	return nil
}

func pgAuditValidatePreload(response map[string]interface{}) error {
	running, ok := response["RunningParameters"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("DescribeParameters response is missing `RunningParameters`")
	}
	parameters, ok := running["DBInstanceParameter"].([]interface{})
	if !ok {
		return fmt.Errorf("DescribeParameters response is missing a valid `DBInstanceParameter` list")
	}
	for _, raw := range parameters {
		parameter, ok := raw.(map[string]interface{})
		if !ok {
			return fmt.Errorf("DescribeParameters response contains an invalid `DBInstanceParameter` entry")
		}
		if parameter["ParameterName"] != "shared_preload_libraries" {
			continue
		}
		value, ok := parameter["ParameterValue"].(string)
		if !ok {
			return fmt.Errorf("DescribeParameters response contains an invalid `shared_preload_libraries` value")
		}
		for _, library := range strings.Split(strings.Trim(value, "'\""), ",") {
			if strings.TrimSpace(library) == "pgaudit" {
				return nil
			}
		}
		return fmt.Errorf("pgAudit prerequisite not satisfied: the primary instance `shared_preload_libraries` must already include `pgaudit` before creating the extension; current value `%s`", strings.Trim(value, "'\""))
	}
	return fmt.Errorf("pgAudit prerequisite not satisfied: DescribeParameters did not return `shared_preload_libraries`; configure it to include `pgaudit` on the primary instance before creating the extension")
}

func setPostgresExtensionsState(ctx context.Context, state *tfsdk.State, identity *tfsdk.ResourceIdentity, model postgresExtensionsResourceModel) diag.Diagnostics {
	var diagnostics diag.Diagnostics
	diagnostics.Append(state.Set(ctx, &model)...)
	diagnostics.Append(setPostgresExtensionsIdentity(ctx, identity, postgresExtensionsIdentityFromModel(model))...)
	return diagnostics
}

func setPostgresExtensionsIdentity(ctx context.Context, target *tfsdk.ResourceIdentity, identity postgresExtensionsIdentityModel) diag.Diagnostics {
	if target == nil {
		return nil
	}
	return target.Set(ctx, identity)
}

func postgresExtensionsIdentityFromModel(model postgresExtensionsResourceModel) postgresExtensionsIdentityModel {
	return postgresExtensionsIdentityModel{
		DBInstanceID: model.DBInstanceID,
		DBName:       model.DBName,
	}
}

func postgresExtensionsBackfillAccount(model *postgresExtensionsResourceModel, names []string, installed map[string]postgresExtension) {
	if !model.AccountName.IsNull() && !model.AccountName.IsUnknown() && model.AccountName.ValueString() != "" {
		return
	}
	owner := ""
	for _, name := range names {
		extension := installed[name]
		if extension.Owner == "" || owner != "" && extension.Owner != owner {
			return
		}
		owner = extension.Owner
	}
	if owner != "" {
		model.AccountName = types.StringValue(owner)
	}
}

func validatePostgresExtensionsModel(ctx context.Context, model postgresExtensionsResourceModel, requireKnown bool) diag.Diagnostics {
	var diagnostics diag.Diagnostics
	diagnostics.Append(validatePostgresExtensionsIdentity(postgresExtensionsIdentityFromModel(model), requireKnown)...)
	diagnostics.Append(validatePostgresExtensionsSet(ctx, model.Extensions, requireKnown)...)
	diagnostics.Append(validatePostgresExtensionIdentifier("account_name", model.AccountName, requireKnown)...)
	return diagnostics
}

func validatePostgresExtensionsIdentity(identity postgresExtensionsIdentityModel, requireKnown bool) diag.Diagnostics {
	var diagnostics diag.Diagnostics
	diagnostics.Append(validatePostgresExtensionIdentifier("db_instance_id", identity.DBInstanceID, requireKnown)...)
	diagnostics.Append(validatePostgresExtensionIdentifier("db_name", identity.DBName, requireKnown)...)
	return diagnostics
}

func validatePostgresExtensionsSet(ctx context.Context, extensions types.Set, requireKnown bool) diag.Diagnostics {
	var diagnostics diag.Diagnostics
	if extensions.IsUnknown() && !requireKnown {
		return diagnostics
	}
	if extensions.IsNull() || extensions.IsUnknown() {
		diagnostics.AddAttributeError(path.Root("extensions"), "Invalid PostgreSQL Extension Configuration", "`extensions` must contain at least one known extension name.")
		return diagnostics
	}
	names, setDiagnostics := postgresExtensionsSetNames(ctx, extensions)
	diagnostics.Append(setDiagnostics...)
	if len(names) == 0 {
		diagnostics.AddAttributeError(path.Root("extensions"), "Invalid PostgreSQL Extension Configuration", "`extensions` must contain at least one extension name.")
	}
	for _, name := range names {
		diagnostics.Append(validatePostgresExtensionIdentifier("extensions", types.StringValue(name), true)...)
	}
	return diagnostics
}

func validatePostgresExtensionIdentifier(name string, value types.String, requireKnown bool) diag.Diagnostics {
	var diagnostics diag.Diagnostics
	if value.IsUnknown() && !requireKnown {
		return diagnostics
	}
	text := value.ValueString()
	if value.IsNull() || value.IsUnknown() || text == "" || strings.TrimSpace(text) != text || strings.ContainsAny(text, ",:\r\n\t") {
		diagnostics.AddAttributeError(path.Root(name), "Invalid PostgreSQL Extension Configuration", "`"+name+"` must be a known, non-empty single identifier without commas, colons, line breaks, tabs, or leading or trailing whitespace.")
	}
	return diagnostics
}

func postgresExtensionsSetNames(ctx context.Context, value types.Set) ([]string, diag.Diagnostics) {
	var names []string
	diagnostics := value.ElementsAs(ctx, &names, false)
	return postgresExtensionsNormalizeNames(names), diagnostics
}

func postgresExtensionsSetValue(names []string) types.Set {
	return types.SetValueMust(types.StringType, postgresExtensionsAttrValues(names))
}

func postgresExtensionsAttrValues(names []string) []attr.Value {
	names = postgresExtensionsNormalizeNames(names)
	values := make([]attr.Value, 0, len(names))
	for _, name := range names {
		values = append(values, types.StringValue(name))
	}
	return values
}

func postgresExtensionsNormalizeNames(names []string) []string {
	result := append([]string(nil), names...)
	sort.Strings(result)
	if len(result) < 2 {
		return result
	}
	unique := result[:1]
	for _, name := range result[1:] {
		if name != unique[len(unique)-1] {
			unique = append(unique, name)
		}
	}
	return unique
}

func postgresExtensionsDifference(left, right []string) []string {
	rightSet := make(map[string]struct{}, len(right))
	for _, name := range right {
		rightSet[name] = struct{}{}
	}
	result := make([]string, 0, len(left))
	for _, name := range left {
		if _, ok := rightSet[name]; !ok {
			result = append(result, name)
		}
	}
	return postgresExtensionsNormalizeNames(result)
}

func postgresExtensionsMissing(names []string, installed map[string]postgresExtension) []string {
	result := make([]string, 0, len(names))
	for _, name := range names {
		if _, ok := installed[name]; !ok {
			result = append(result, name)
		}
	}
	return postgresExtensionsNormalizeNames(result)
}

func postgresExtensionsPresent(names []string, installed map[string]postgresExtension) []string {
	result := make([]string, 0, len(names))
	for _, name := range names {
		if _, ok := installed[name]; ok {
			result = append(result, name)
		}
	}
	return postgresExtensionsNormalizeNames(result)
}

func postgresExtensionsWithoutSystem(names []string) []string {
	result := make([]string, 0, len(names))
	for _, name := range names {
		if name != "plpgsql" {
			result = append(result, name)
		}
	}
	return result
}

func postgresExtensionNotFound(err error) bool {
	return err != nil && rdsErrorHasCode(err,
		"InvalidDBInstanceId.NotFound",
		"InvalidDBInstanceName.NotFound",
		"InvalidDBInstanceId.NotFoundError",
		"InvalidDBName.NotFound",
		"InvalidDBInstance.NotFound",
		"InvalidDB.NotFound",
	)
}
