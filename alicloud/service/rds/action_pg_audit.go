package rds

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/action/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/action"
	actionschema "github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

var (
	_ action.ActionWithConfigure      = &pgAuditAction{}
	_ action.ActionWithValidateConfig = &pgAuditAction{}
)

type pgAuditAction struct {
	fwadapt.ActionBase
}

type pgAuditConfigModel struct {
	DBInstanceID types.String   `tfsdk:"db_instance_id"`
	DBName       types.String   `tfsdk:"db_name"`
	Enabled      types.Bool     `tfsdk:"enabled"`
	AccountName  types.String   `tfsdk:"account_name"`
	Timeouts     timeouts.Value `tfsdk:"timeouts"`
}

func NewPgAuditAction() action.Action {
	return &pgAuditAction{}
}

func (a *pgAuditAction) Metadata(_ context.Context, _ action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = "alicloud_rds_pg_audit"
}

func (a *pgAuditAction) Schema(ctx context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = actionschema.Schema{
		Description: "Enables or disables the pgAudit extension in a target RDS PostgreSQL database, corresponding to CREATE EXTENSION or DROP EXTENSION pgaudit. Does not modify audit logging parameters.",
		Attributes: map[string]actionschema.Attribute{
			"db_instance_id": actionschema.StringAttribute{
				Required: true, Description: "The RDS PostgreSQL instance ID.",
			},
			"db_name": actionschema.StringAttribute{
				Required: true, Description: "The target database name. Each invocation operates on a single database.",
			},
			"enabled": actionschema.BoolAttribute{
				Required: true, Description: "The invocation direction: true enables the extension, and false disables it. This is not a continuously managed desired state.",
			},
			"account_name": actionschema.StringAttribute{
				Optional: true, Description: "The privileged account that owns the extension. Required when enabled is true; unused when enabled is false.",
			},
		},
		Blocks: map[string]actionschema.Block{
			"timeouts": timeouts.Block(ctx),
		},
	}
}

func (a *pgAuditAction) ValidateConfig(ctx context.Context, req action.ValidateConfigRequest, resp *action.ValidateConfigResponse) {
	var config pgAuditConfigModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(config.validate(false)...)
}

func (a *pgAuditAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var config pgAuditConfigModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(config.validate(true)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if a.Meta() == nil {
		resp.Diagnostics.AddError("Provider Meta Not Injected", "The pgAudit action did not receive the provider client. Please report this issue to the provider developers.")
		return
	}

	timeout, diagnostics := config.invokeTimeout(ctx)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	progress := func(message string) {
		if resp.SendProgress != nil {
			resp.SendProgress(action.InvokeProgressEvent{Message: message})
		}
	}
	if err := a.setPgAudit(ctx, config, timeout, progress); err != nil {
		resp.Diagnostics.AddError("Error invoking alicloud_rds_pg_audit", fmt.Sprintf("Instance `%s`, database `%s`, enabled=`%t`: %s. The operation may already have been accepted. Check the extension status before retrying. This action does not modify `pgaudit.log` or automatically roll back changes.", config.DBInstanceID.ValueString(), config.DBName.ValueString(), config.Enabled.ValueBool(), err))
		return
	}
	status := "disabled"
	if config.Enabled.ValueBool() {
		status = "enabled"
	}
	progress(fmt.Sprintf("pgAudit extension is %s in database %s", status, config.DBName.ValueString()))
}

func (config pgAuditConfigModel) invokeTimeout(ctx context.Context) (time.Duration, diag.Diagnostics) {
	timeout := 10 * time.Minute
	if config.Enabled.ValueBool() {
		timeout = 20 * time.Minute
	}
	return config.Timeouts.Invoke(ctx, timeout)
}

func (config pgAuditConfigModel) validate(invoking bool) diag.Diagnostics {
	var diagnostics diag.Diagnostics
	for _, attr := range []struct {
		name  string
		value types.String
	}{
		{"db_instance_id", config.DBInstanceID},
		{"db_name", config.DBName},
	} {
		if attr.value.IsUnknown() && !invoking {
			continue
		}
		value := attr.value.ValueString()
		if attr.value.IsNull() || attr.value.IsUnknown() || value == "" || strings.TrimSpace(value) != value || strings.ContainsAny(value, ",\r\n\t") {
			diagnostics.AddAttributeError(path.Root(attr.name), "Invalid Action Configuration", "`"+attr.name+"` must be a known, non-empty single identifier without commas, line breaks, tabs, or leading or trailing whitespace.")
		}
	}
	if config.Enabled.IsNull() || (invoking && config.Enabled.IsUnknown()) {
		diagnostics.AddAttributeError(path.Root("enabled"), "Invalid Action Configuration", "`enabled` must be a known boolean value.")
	}
	if config.Enabled.ValueBool() {
		if config.AccountName.IsUnknown() && !invoking {
			return diagnostics
		}
		if config.AccountName.IsNull() || config.AccountName.IsUnknown() || strings.TrimSpace(config.AccountName.ValueString()) == "" {
			diagnostics.AddAttributeError(path.Root("account_name"), "Missing Account Name", "A privileged `account_name` is required when `enabled` is `true`.")
		}
	}
	return diagnostics
}

func (a *pgAuditAction) setPgAudit(ctx context.Context, config pgAuditConfigModel, timeout time.Duration, progress func(string)) error {
	response, err := a.pgAuditRequest(ctx, "DescribeDBInstanceAttribute", map[string]interface{}{
		"DBInstanceId": config.DBInstanceID.ValueString(),
	})
	if err != nil {
		return err
	}
	instance, err := pgAuditInstance(response)
	if err != nil {
		return err
	}
	if config.Enabled.ValueBool() {
		if err := pgAuditValidateVersion(instance); err != nil {
			return err
		}
	}
	status := instance["DBInstanceStatus"].(string)
	if status != "Running" {
		return fmt.Errorf("cannot operate on `pgAudit` while the instance status is `%s`; retry when the instance is `Running`", status)
	}
	response, err = a.pgAuditRequest(ctx, "DescribeParameters", map[string]interface{}{
		"DBInstanceId": config.DBInstanceID.ValueString(),
	})
	if err != nil {
		return err
	}
	if err := pgAuditValidatePreload(response); err != nil {
		return err
	}
	response, err = a.pgAuditRequest(ctx, "DescribePostgresExtensions", map[string]interface{}{
		"DBInstanceId": config.DBInstanceID.ValueString(),
		"DBName":       config.DBName.ValueString(),
	})
	if err != nil {
		return err
	}
	installed, err := pgAuditInstalled(response)
	if err != nil {
		return err
	}
	if installed == config.Enabled.ValueBool() {
		return nil
	}

	api := "DeletePostgresExtensions"
	request := map[string]interface{}{
		"DBInstanceId": config.DBInstanceID.ValueString(),
		"DBNames":      config.DBName.ValueString(),
		"Extensions":   "pgaudit",
	}
	if config.Enabled.ValueBool() {
		api = "CreatePostgresExtensions"
		request["AccountName"] = config.AccountName.ValueString()
		progress(fmt.Sprintf("Enabling pgAudit extension in database %s", config.DBName.ValueString()))
	} else {
		progress(fmt.Sprintf("Disabling pgAudit extension in database %s", config.DBName.ValueString()))
	}
	request["ClientToken"] = helper.BuildClientToken(api)
	if _, err = a.pgAuditRequest(ctx, api, request); err != nil {
		return err
	}
	stateConf := &retry.StateChangeConf{
		Pending:    []string{},
		Target:     []string{"Completed"},
		Timeout:    timeout,
		MinTimeout: 10 * time.Second,
		Refresh: func() (interface{}, string, error) {
			response, err := a.pgAuditRequest(ctx, "DescribeDBInstanceAttribute", map[string]interface{}{
				"DBInstanceId": config.DBInstanceID.ValueString(),
			})
			if err != nil {
				return nil, "", err
			}
			instance, err := pgAuditInstance(response)
			if err != nil {
				return nil, "", err
			}
			status := instance["DBInstanceStatus"].(string)
			if status == "Deleting" || status == "Released" {
				return nil, "", fmt.Errorf("cannot operate on `pgAudit` while the instance status is `%s`", status)
			}
			if status != "Running" {
				return instance, status, nil
			}
			response, err = a.pgAuditRequest(ctx, "DescribePostgresExtensions", map[string]interface{}{
				"DBInstanceId": config.DBInstanceID.ValueString(),
				"DBName":       config.DBName.ValueString(),
			})
			if err != nil {
				return nil, "", err
			}
			installed, err := pgAuditInstalled(response)
			if err != nil {
				return nil, "", err
			}
			if installed != config.Enabled.ValueBool() {
				return response, "ExtensionPending", nil
			}
			return response, "Completed", nil
		},
	}
	_, err = stateConf.WaitForStateContext(ctx)
	return err
}

func (a *pgAuditAction) pgAuditRequest(ctx context.Context, api string, request map[string]interface{}) (map[string]interface{}, error) {
	return helper.RetryRpcPost(ctx, api, func() (map[string]interface{}, error) {
		return a.Meta().RpcPostWithContext(ctx, "rds", "2014-08-15", api, map[string]interface{}{}, request)
	}, time.Minute, helper.NeedRetry)
}

func pgAuditInstance(response map[string]interface{}) (map[string]interface{}, error) {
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
		return nil, fmt.Errorf("pgAudit action supports only `PostgreSQL`, got Engine `%v`", instance["Engine"])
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
		return fmt.Errorf("pgAudit prerequisite not satisfied: the primary instance `shared_preload_libraries` must already include `pgaudit` before invoking the action; current value `%s`", strings.Trim(value, "'\""))
	}
	return fmt.Errorf("pgAudit prerequisite not satisfied: DescribeParameters did not return `shared_preload_libraries`; configure it to include `pgaudit` on the primary instance before invoking the action")
}

func pgAuditInstalled(response map[string]interface{}) (bool, error) {
	extensions, ok := response["InstalledExtensions"].([]interface{})
	if !ok {
		return false, fmt.Errorf("DescribePostgresExtensions response is missing a valid `InstalledExtensions` list")
	}
	installed := false
	for _, raw := range extensions {
		extension, ok := raw.(map[string]interface{})
		if !ok {
			return false, fmt.Errorf("`InstalledExtensions` contains an invalid entry")
		}
		name, ok := extension["Name"].(string)
		if !ok || name == "" {
			return false, fmt.Errorf("`InstalledExtensions` entry is missing `Name`")
		}
		if name == "pgaudit" {
			installed = true
		}
	}
	return installed, nil
}
