package threatdetection

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	webLockBindTypeName = "alicloud_threat_detection_web_lock_bind"

	webLockBindCreateTimeout = 5 * time.Minute
	webLockBindUpdateTimeout = 5 * time.Minute
	webLockBindDeleteTimeout = 10 * time.Minute

	webLockBindReconcileTimeout = 20 * time.Second
)

var (
	_ resource.Resource                   = &webLockBindResource{}
	_ resource.ResourceWithImportState    = &webLockBindResource{}
	_ resource.ResourceWithValidateConfig = &webLockBindResource{}
)

// NewWebLockBindResource returns the alicloud_threat_detection_web_lock_bind
// framework resource factory.
func NewWebLockBindResource() resource.Resource {
	return &webLockBindResource{}
}

type webLockBindResource struct {
	fwadapt.ResourceBase
}

type webLockBindResourceModel struct {
	Id                types.String   `tfsdk:"id"`
	Uuid              types.String   `tfsdk:"uuid"`
	Dir               types.String   `tfsdk:"dir"`
	Mode              types.String   `tfsdk:"mode"`
	DefenceMode       types.String   `tfsdk:"defence_mode"`
	LocalBackupDir    types.String   `tfsdk:"local_backup_dir"`
	ExclusiveDir      types.String   `tfsdk:"exclusive_dir"`
	ExclusiveFile     types.String   `tfsdk:"exclusive_file"`
	ExclusiveFileType types.String   `tfsdk:"exclusive_file_type"`
	InclusiveFileType types.String   `tfsdk:"inclusive_file_type"`
	Status            types.String   `tfsdk:"status"`
	Lang              types.String   `tfsdk:"lang"`
	Timeouts          timeouts.Value `tfsdk:"timeouts"`
}

func (r *webLockBindResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = webLockBindTypeName
}

// ValidateConfig enforces the mode-dependent parameters required by the
// ModifyWebLockStart contract before any cloud call is made.
func (r *webLockBindResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config webLockBindResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() || config.Mode.IsNull() || config.Mode.IsUnknown() {
		return
	}
	missing := func(value types.String) bool {
		return value.IsNull() || (!value.IsUnknown() && strings.TrimSpace(value.ValueString()) == "")
	}
	switch config.Mode.ValueString() {
	case "blacklist":
		for name, value := range map[string]types.String{
			"exclusive_dir":       config.ExclusiveDir,
			"exclusive_file":      config.ExclusiveFile,
			"exclusive_file_type": config.ExclusiveFileType,
		} {
			if missing(value) {
				resp.Diagnostics.AddAttributeError(path.Root(name), "Missing required argument",
					fmt.Sprintf("`%s` must be configured when `mode` is `blacklist`.", name))
			}
		}
	case "whitelist":
		if missing(config.InclusiveFileType) {
			resp.Diagnostics.AddAttributeError(path.Root("inclusive_file_type"), "Missing required argument",
				"`inclusive_file_type` must be configured when `mode` is `whitelist`.")
		}
	}
}

func (r *webLockBindResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					webLockBindIDPlanModifier{},
				},
			},
			"uuid": schema.StringAttribute{
				Required:    true,
				Description: "The UUID of the server to bind the tamper protection to.",
				Validators: []validator.String{
					webLockBindNonEmptyStringValidator{},
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"dir": schema.StringAttribute{
				Required:    true,
				Description: "The protected directory. Separate multiple directories with commas. The service stores the path with a trailing slash, so `/data` and `/data/` are treated as the same directory.",
				Validators: []validator.String{
					webLockBindNonEmptyStringValidator{},
				},
				PlanModifiers: []planmodifier.String{
					webLockBindDirPlanModifier{},
				},
			},
			"mode": schema.StringAttribute{
				Required:    true,
				Description: "The protection mode. Valid values: `whitelist`, `blacklist`.",
				Validators: []validator.String{
					stringvalidator.OneOf("whitelist", "blacklist"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"defence_mode": schema.StringAttribute{
				Required:    true,
				Description: "The defence mode. Valid values: `block`, `audit`.",
				Validators: []validator.String{
					stringvalidator.OneOf("block", "audit"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"local_backup_dir": schema.StringAttribute{
				Required:    true,
				Description: "The local backup directory used to back up the protected directory.",
				Validators: []validator.String{
					webLockBindNonEmptyStringValidator{},
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"exclusive_dir": schema.StringAttribute{
				Optional:    true,
				Description: "The excluded directories that do not require protection, separated by commas. Configure it when `mode` is `blacklist`.",
				Validators: []validator.String{
					webLockBindPathListValidator{},
					webLockBindNonEmptyStringValidator{},
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"exclusive_file": schema.StringAttribute{
				Optional:    true,
				Description: "The excluded files that do not require protection, separated by commas. Configure it when `mode` is `blacklist`.",
				Validators: []validator.String{
					webLockBindPathListValidator{},
					webLockBindNonEmptyStringValidator{},
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"exclusive_file_type": schema.StringAttribute{
				Optional:    true,
				Description: "The excluded file types. Separate multiple types with semicolons. Valid values: `php`, `jsp`, `asp`, `aspx`, `js`, `cgi`, `html`, `htm`, `xml`, `shtml`, `shtm`, `jpg`, `gif`, `png`. Configure it when `mode` is `blacklist`.",
				Validators: []validator.String{
					webLockBindNonEmptyStringValidator{},
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"inclusive_file_type": schema.StringAttribute{
				Optional:    true,
				Description: "The protected file types. Separate multiple types with semicolons. Valid values: `php`, `jsp`, `asp`, `aspx`, `js`, `cgi`, `html`, `htm`, `xml`, `shtml`, `shtm`, `jpg`, `gif`, `png`. Configure it when `mode` is `whitelist`.",
				Validators: []validator.String{
					webLockBindNonEmptyStringValidator{},
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"status": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The server-level protection status. Valid values: `on`, `off`. The status is shared by every protection configuration on the server; when omitted, the status reported by the service is kept.",
				Validators: []validator.String{
					stringvalidator.OneOf("on", "off"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"lang": schema.StringAttribute{
				Optional:    true,
				Description: "The language of the request and response for status changes. Valid values: `zh`, `en`.",
				Validators: []validator.String{
					stringvalidator.OneOf("zh", "en"),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
	}
}

func (r *webLockBindResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan webLockBindResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, webLockBindCreateTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	uuid := plan.Uuid.ValueString()
	svc := NewSasService(r.Meta())

	// Create must not adopt a configuration that already exists for the
	// planned directory: that configuration belongs to another owner (or a
	// previous manual binding), and managing it from here would silently take
	// it over and later delete it.
	existing, err := svc.FindWebLockBindConfig(opCtx, uuid, plan.Dir.ValueString(), deadline)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: checking existing configurations", webLockBindTypeName), err.Error())
		return
	}
	if existing != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: configuration already exists", webLockBindTypeName),
			fmt.Sprintf("Server %s already has a Web Lock configuration for directory %q; import the existing configuration instead of creating a duplicate.", uuid, plan.Dir.ValueString()))
		return
	}

	request := map[string]interface{}{
		"Uuid":           uuid,
		"Dir":            plan.Dir.ValueString(),
		"Mode":           plan.Mode.ValueString(),
		"DefenceMode":    plan.DefenceMode.ValueString(),
		"LocalBackupDir": plan.LocalBackupDir.ValueString(),
	}
	webLockBindSetOptional(request, "ExclusiveFileType", plan.ExclusiveFileType)
	webLockBindSetOptional(request, "InclusiveFileType", plan.InclusiveFileType)
	// ModifyWebLockStart rejects a bare path for ExclusiveDir/ExclusiveFile
	// (IllegalParam); the service expects a JSON-encoded array string.
	if v, ok := webLockBindKnownString(plan.ExclusiveDir); ok {
		request["ExclusiveDir"] = webLockBindEncodeListParam(v)
	}
	if v, ok := webLockBindKnownString(plan.ExclusiveFile); ok {
		request["ExclusiveFile"] = webLockBindEncodeListParam(v)
	}

	createAction := "ModifyWebLockStart"
	createErr := svc.StartWebLockBind(opCtx, request, deadline)
	if webLockBindIsBindingExistsError(createErr) {
		createAction = "ModifyWebLockCreateConfig"
		createErr = svc.CreateWebLockConfig(opCtx, request, deadline)
	}
	if createErr != nil {
		// Only an ambiguous failure (the demonstrated NeedBuy side effect, a
		// server error, unreadable response or transport interruption) can have
		// created the configuration. Definitive rejections are returned as-is;
		// an ambiguous failure is reconciled by looking up the configuration and
		// adopting it only when it matches the planned configuration.
		if !webLockBindStartOutcomeUnknown(createErr) {
			resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: calling %s", webLockBindTypeName, createAction), createErr.Error())
			return
		}
		// Reconciliation and the remaining create operations have their own short
		// read budget: the failed non-idempotent write may have exhausted the
		// lifecycle deadline after creating the remote configuration.
		reconcileCtx, reconcileCancel := context.WithTimeout(ctx, webLockBindReconcileTimeout)
		defer reconcileCancel()
		opCtx = reconcileCtx
		deadline, _ = opCtx.Deadline()
		adopted, adoptErr := svc.FindWebLockBindConfigForAdopt(opCtx, uuid, plan.Dir.ValueString(), deadline)
		if adoptErr != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: calling %s", webLockBindTypeName, createAction),
				fmt.Sprintf("%s; the configuration lookup after the failed call failed: %v", createErr.Error(), adoptErr))
			return
		}
		if adopted == nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: calling %s", webLockBindTypeName, createAction),
				fmt.Sprintf("%s; the configuration lookup after the failed call did not find a remote configuration for directory %q; verify the server before retrying or import an existing configuration", createErr.Error(), plan.Dir.ValueString()))
			return
		}
		if !webLockBindConfigMatchesPlan(adopted, plan) {
			resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: calling %s", webLockBindTypeName, createAction),
				fmt.Sprintf("%s; %s failed and the remote configuration found for directory %q does not match the planned configuration", createErr.Error(), createAction, plan.Dir.ValueString()))
			return
		}
	}

	// Persist identity and the known configuration before the follow-up calls
	// so an error leaves a manageable resource whose directory is still known
	// even when the server has several Web Lock configurations.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(uuid))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("uuid"), types.StringValue(uuid))...)
	for name, value := range map[string]types.String{
		"dir":                 plan.Dir,
		"mode":                plan.Mode,
		"defence_mode":        plan.DefenceMode,
		"local_backup_dir":    plan.LocalBackupDir,
		"exclusive_dir":       plan.ExclusiveDir,
		"exclusive_file":      plan.ExclusiveFile,
		"exclusive_file_type": plan.ExclusiveFileType,
		"inclusive_file_type": plan.InclusiveFileType,
		"status":              plan.Status,
		"lang":                plan.Lang,
	} {
		if value.IsUnknown() {
			continue
		}
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(name), value)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	if status, ok := webLockBindKnownString(plan.Status); ok {
		var err error
		if status == webLockBindStatusOn {
			err = svc.ensureWebLockProtectionOn(opCtx, uuid, webLockBindKnownStringOrEmpty(plan.Lang), deadline)
		} else {
			err = svc.SetWebLockBindStatus(opCtx, uuid, status, webLockBindKnownStringOrEmpty(plan.Lang), deadline)
			if err == nil {
				err = svc.WaitWebLockBindStatus(opCtx, uuid, status, deadline)
			}
		}
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: ensuring status %s", webLockBindTypeName, status), err.Error())
			return
		}
	}

	model, err := r.readWebLockBind(opCtx, svc, uuid, plan.Dir, plan.Lang, deadline)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s after create", webLockBindTypeName), err.Error())
		return
	}
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *webLockBindResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state webLockBindResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		return
	}

	readCtx, cancel := context.WithTimeout(ctx, webLockBindReadBudget)
	defer cancel()
	deadline, _ := readCtx.Deadline()

	svc := NewSasService(r.Meta())
	model, err := r.readWebLockBind(readCtx, svc, id, state.Dir, state.Lang, deadline)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s", webLockBindTypeName), err.Error())
		return
	}
	model.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *webLockBindResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan webLockBindResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	var state webLockBindResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, webLockBindUpdateTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	id := plan.Id.ValueString()
	svc := NewSasService(r.Meta())
	lang := webLockBindKnownStringOrEmpty(plan.Lang)

	// Only status and lang are updatable; every configuration field is ForceNew.
	// An unchanged status is not rewritten: lang-only updates must not depend on
	// a shared-switch write or reapply a stale value after out-of-band changes.
	if status, ok := webLockBindKnownString(plan.Status); ok && status != webLockBindKnownStringOrEmpty(state.Status) {
		var err error
		if status == webLockBindStatusOn {
			err = svc.ensureWebLockProtectionOn(opCtx, id, lang, deadline)
		} else {
			err = svc.SetWebLockBindStatus(opCtx, id, status, lang, deadline)
			if err == nil {
				err = svc.WaitWebLockBindStatus(opCtx, id, status, deadline)
			}
		}
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: ensuring status %s", webLockBindTypeName, status), err.Error())
			return
		}
	}

	model, err := r.readWebLockBind(opCtx, svc, id, plan.Dir, plan.Lang, deadline)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s after update", webLockBindTypeName), err.Error())
		return
	}
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *webLockBindResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state webLockBindResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, webLockBindDeleteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	svc := NewSasService(r.Meta())
	selector := webLockBindSelectorFromModel(state)
	if err := svc.DeleteWebLockBind(opCtx, id, selector, webLockBindKnownStringOrEmpty(state.Lang), deadline); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s", webLockBindTypeName), err.Error())
		return
	}
}

func (r *webLockBindResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// A server may host several Web Lock configurations. Import by <uuid>
	// selects the only configuration; when multiple exist, import by
	// <uuid>:<dir> selects the protected directory.
	if uuid, dir, ok := strings.Cut(req.ID, ":"); ok {
		uuid = strings.TrimSpace(uuid)
		dir = strings.TrimSpace(dir)
		if uuid != "" && dir != "" {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), uuid)...)
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("uuid"), uuid)...)
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("dir"), dir)...)
			return
		}
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *webLockBindResource) readWebLockBind(ctx context.Context, svc *SasService, id string, preserveDir, lang types.String, deadline time.Time) (webLockBindResourceModel, error) {
	dir := webLockBindKnownStringOrEmpty(preserveDir)
	object, err := svc.DescribeWebLockBindContext(ctx, id, dir, deadline)
	if err != nil {
		return webLockBindResourceModel{}, err
	}
	model := webLockBindState(object)
	// The service appends a trailing slash to the stored directory. Keep the
	// configured or prior spelling when only trailing slashes differ so a
	// successful apply and later plans stay consistent.
	if !preserveDir.IsNull() && !preserveDir.IsUnknown() {
		raw := preserveDir.ValueString()
		if model.Dir.ValueString() != "" && webLockBindNormalizeDir(raw) == webLockBindNormalizeDir(model.Dir.ValueString()) {
			model.Dir = types.StringValue(raw)
		}
	}
	// lang is write-only: it is not returned by the API, so reusing the planned
	// or prior value keeps a configured language from planning a diff each run.
	model.Lang = lang
	return model, nil
}

func webLockBindState(object map[string]interface{}) webLockBindResourceModel {
	id := webLockBindPrepareValue(object["Uuid"])
	return webLockBindResourceModel{
		Id:                id,
		Uuid:              id,
		Dir:               webLockBindDirValue(object["Dir"]),
		Mode:              webLockBindPrepareValue(object["Mode"]),
		DefenceMode:       webLockBindPrepareValue(object["DefenceMode"]),
		LocalBackupDir:    webLockBindPrepareValue(object["LocalBackupDir"]),
		ExclusiveDir:      webLockBindDecodeListParam(object["ExclusiveDir"]),
		ExclusiveFile:     webLockBindDecodeListParam(object["ExclusiveFile"]),
		ExclusiveFileType: webLockBindPrepareValue(object["ExclusiveFileType"]),
		InclusiveFileType: webLockBindPrepareValue(object["InclusiveFileType"]),
		Status:            webLockBindPrepareValue(object["Status"]),
	}
}

// webLockBindDirValue canonicalizes the directory read from the service so the
// stored state does not keep the trailing slash the service appends.
func webLockBindDirValue(raw interface{}) types.String {
	value := webLockBindPrepareValue(raw)
	if value.IsNull() {
		return value
	}
	return types.StringValue(webLockBindNormalizeDir(value.ValueString()))
}

// webLockBindPrepareValue normalizes an API value into a tfsdk string: an
// absent or empty value becomes null so an unset Optional attribute does not
// plan a diff against an empty string.
func webLockBindPrepareValue(raw interface{}) types.String {
	if raw == nil {
		return types.StringNull()
	}
	s := strings.TrimSpace(fmt.Sprint(raw))
	if s == "" || s == "<nil>" {
		return types.StringNull()
	}
	return types.StringValue(s)
}

// webLockBindEncodeListParam turns a comma-separated list of plain paths into
// the JSON array string that ModifyWebLockStart expects for ExclusiveDir and
// ExclusiveFile; the service rejects a bare path with IllegalParam. Each
// comma-separated entry becomes one array element so writing and reading the
// value back is invertible.
func webLockBindEncodeListParam(value string) string {
	items := webLockBindSplitListParam(value)
	if len(items) == 0 {
		return ""
	}
	encoded, err := json.Marshal(items)
	if err != nil {
		return value
	}
	return string(encoded)
}

func webLockBindSplitListParam(value string) []string {
	parts := strings.Split(value, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		items = append(items, part)
	}
	return items
}

// webLockBindDecodeListParam normalizes an ExclusiveDir/ExclusiveFile response
// back into the configured comma-separated plain path form. The API returns
// either a JSON array string or a plain string; array elements are joined with
// commas, the inverse of webLockBindEncodeListParam.
func webLockBindDecodeListParam(raw interface{}) types.String {
	if raw == nil {
		return types.StringNull()
	}
	s := strings.TrimSpace(fmt.Sprint(raw))
	if s == "" || s == "<nil>" {
		return types.StringNull()
	}
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		var items []string
		if err := json.Unmarshal([]byte(s), &items); err == nil {
			if len(items) == 0 {
				return types.StringNull()
			}
			for i := range items {
				items[i] = strings.TrimSpace(items[i])
			}
			return types.StringValue(strings.Join(items, ","))
		}
	}
	return types.StringValue(s)
}

func webLockBindSelectorFromModel(state webLockBindResourceModel) webLockBindConfigSelector {
	return webLockBindConfigSelector{
		Dir:               webLockBindKnownStringOrEmpty(state.Dir),
		Mode:              webLockBindKnownStringOrEmpty(state.Mode),
		DefenceMode:       webLockBindKnownStringOrEmpty(state.DefenceMode),
		LocalBackupDir:    webLockBindKnownStringOrEmpty(state.LocalBackupDir),
		ExclusiveDir:      webLockBindKnownStringOrEmpty(state.ExclusiveDir),
		ExclusiveFile:     webLockBindKnownStringOrEmpty(state.ExclusiveFile),
		ExclusiveFileType: webLockBindKnownStringOrEmpty(state.ExclusiveFileType),
		InclusiveFileType: webLockBindKnownStringOrEmpty(state.InclusiveFileType),
		Status:            webLockBindKnownStringOrEmpty(state.Status),
	}
}

// webLockBindConfigMatchesPlan reports whether a remotely found configuration
// is the one this create planned, so an ambiguous ModifyWebLockStart result is
// only adopted when the remote attributes match the plan.
func webLockBindConfigMatchesPlan(object map[string]interface{}, plan webLockBindResourceModel) bool {
	if webLockBindNormalizeDir(webLockBindValueString(object["Dir"])) != webLockBindNormalizeDir(plan.Dir.ValueString()) {
		return false
	}
	checks := []struct{ remote, expected string }{
		{webLockBindValueString(object["Mode"]), webLockBindKnownStringOrEmpty(plan.Mode)},
		{webLockBindValueString(object["DefenceMode"]), webLockBindKnownStringOrEmpty(plan.DefenceMode)},
		{webLockBindValueString(object["LocalBackupDir"]), webLockBindKnownStringOrEmpty(plan.LocalBackupDir)},
		{webLockBindDecodedString(object["ExclusiveDir"]), webLockBindKnownStringOrEmpty(plan.ExclusiveDir)},
		{webLockBindDecodedString(object["ExclusiveFile"]), webLockBindKnownStringOrEmpty(plan.ExclusiveFile)},
		{webLockBindValueString(object["ExclusiveFileType"]), webLockBindKnownStringOrEmpty(plan.ExclusiveFileType)},
		{webLockBindValueString(object["InclusiveFileType"]), webLockBindKnownStringOrEmpty(plan.InclusiveFileType)},
	}
	for _, check := range checks {
		if check.remote != check.expected {
			return false
		}
	}
	return true
}

// webLockBindIDPlanModifier keeps the stored id for in-place updates but leaves
// it unknown when uuid changes, so a replacement persists the new uuid instead
// of planning the old id from state.
type webLockBindIDPlanModifier struct{}

func (m webLockBindIDPlanModifier) Description(ctx context.Context) string {
	return "Keeps the stored id while uuid is unchanged and recomputes it when uuid is replaced."
}

func (m webLockBindIDPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m webLockBindIDPlanModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	if req.StateValue.IsNull() || req.StateValue.IsUnknown() {
		return
	}
	var planUUID, stateUUID types.String
	if diags := req.Plan.GetAttribute(ctx, path.Root("uuid"), &planUUID); diags.HasError() {
		return
	}
	if diags := req.State.GetAttribute(ctx, path.Root("uuid"), &stateUUID); diags.HasError() {
		return
	}
	if planUUID.IsUnknown() || planUUID.IsNull() || stateUUID.IsUnknown() || stateUUID.IsNull() {
		return
	}
	if planUUID.ValueString() != stateUUID.ValueString() {
		return
	}
	resp.PlanValue = req.StateValue
}

func webLockBindKnownString(value types.String) (string, bool) {
	if value.IsNull() || value.IsUnknown() {
		return "", false
	}
	s := strings.TrimSpace(value.ValueString())
	if s == "" {
		return "", false
	}
	return s, true
}

func webLockBindKnownStringOrEmpty(value types.String) string {
	s, _ := webLockBindKnownString(value)
	return s
}

func webLockBindSetOptional(request map[string]interface{}, key string, value types.String) {
	if s, ok := webLockBindKnownString(value); ok {
		request[key] = s
	}
}

// webLockBindDirPlanModifier implements RequiresReplace while treating values
// that differ only by trailing slashes as the same protected directory.
type webLockBindDirPlanModifier struct{}

func (m webLockBindDirPlanModifier) Description(ctx context.Context) string {
	return "Treats directories that differ only by trailing slashes as equivalent and requires replacement otherwise."
}

func (m webLockBindDirPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m webLockBindDirPlanModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.State.Raw.IsNull() {
		return
	}
	if req.Plan.Raw.IsNull() {
		return
	}
	if req.PlanValue.Equal(req.StateValue) {
		return
	}
	if req.PlanValue.IsUnknown() {
		resp.RequiresReplace = true
		return
	}
	if req.PlanValue.IsNull() || req.StateValue.IsNull() || req.StateValue.IsUnknown() {
		return
	}
	if webLockBindNormalizeDir(req.PlanValue.ValueString()) == webLockBindNormalizeDir(req.StateValue.ValueString()) {
		resp.PlanValue = req.StateValue
		return
	}
	resp.RequiresReplace = true
}

// webLockBindPathListValidator accepts comma-separated plain paths and rejects
// JSON array strings, empty entries and whitespace around an entry, so every
// accepted value round-trips through the API encoding unchanged.
type webLockBindPathListValidator struct{}

func (v webLockBindPathListValidator) Description(ctx context.Context) string {
	return "Accepts comma-separated plain paths and rejects JSON array strings, empty entries and surrounding whitespace."
}

func (v webLockBindPathListValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v webLockBindPathListValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	value := strings.TrimSpace(req.ConfigValue.ValueString())
	if len(value) >= 2 && strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid value",
			"Use comma-separated plain paths (for example `/data/a,/data/b`); a JSON array string is not accepted.",
		)
		return
	}
	for _, part := range strings.Split(value, ",") {
		if strings.TrimSpace(part) == "" || part != strings.TrimSpace(part) {
			resp.Diagnostics.AddAttributeError(
				req.Path,
				"Invalid value",
				"Every comma-separated path must be non-empty and must not have leading or trailing whitespace.",
			)
			return
		}
	}
}

// webLockBindNonEmptyStringValidator rejects empty values and surrounding
// whitespace, which would otherwise be trimmed on write or read-back and cause
// state to differ from the plan.
type webLockBindNonEmptyStringValidator struct{}

func (v webLockBindNonEmptyStringValidator) Description(ctx context.Context) string {
	return "Rejects an empty value and leading or trailing whitespace."
}

func (v webLockBindNonEmptyStringValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v webLockBindNonEmptyStringValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	raw := req.ConfigValue.ValueString()
	if strings.TrimSpace(raw) == "" {
		resp.Diagnostics.AddAttributeError(req.Path, "Empty value", "The value must not be empty or whitespace-only.")
		return
	}
	if raw != strings.TrimSpace(raw) {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid whitespace", "The value must not have leading or trailing whitespace.")
	}
}
