package paiworkspace

import (
	"context"
	stderrors "errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const configTypeName = "alicloud_pai_workspace_config"

// configDefaultTimeout is the default operation budget used when the timeouts
// block does not configure the operation. Create and Update cover the write
// and its read-back with one budget; Read bounds its single call and Delete
// bounds the DeleteConfig call. The operations are synchronous, so no state
// waiter is involved.
const configDefaultTimeout = 5 * time.Minute

// configReconcileWindow and configReconcileInterval bound the independent
// read-back that settles an ambiguous write failure. UpdateConfig and
// DeleteConfig carry no client token, so a request aborted with the operation
// context may still be processed by the service; the window covers that
// server-side processing tail so a commit that lands just after the deadline
// is adopted. Create additionally keeps the identity in state when the
// reconciliation stays inconclusive, so a later commit remains trackable.
var (
	configReconcileWindow   = 60 * time.Second
	configReconcileInterval = 2 * time.Second
)

// configReconcileReadTimeout caps one GetConfig call of a reconciliation so
// several observations fit inside configReconcileWindow.
var configReconcileReadTimeout = 10 * time.Second

// configDeleteVerifyWindow and configDeleteVerifyReadTimeout bound the
// confirmation read-back that follows a successful DeleteConfig. DeleteConfig
// already succeeded, so the verification runs on its own budget instead of the
// delete timeout: a delete that consumed the configured timeout still gets a
// full confirmation window. Delete only returns success once the read-back
// proves the addressed entry is gone; a read that cannot confirm it fails the
// delete and keeps the resource in state.
var (
	configDeleteVerifyWindow      = 30 * time.Second
	configDeleteVerifyReadTimeout = 10 * time.Second
)

// configInjectedLabelKeys are the label keys PAI adds to GetConfig responses
// on its own: the service echoes the category as "system.categoryName". The
// key is service-owned: UpdateConfig rejects a request that carries both
// CategoryName and a "system.categoryName" label, so it can never be
// configured and is dropped when reading responses. Every other key, including
// keys starting with "system.", belongs to the user.
var configInjectedLabelKeys = map[string]bool{
	"system.categoryName": true,
}

// configCategoryNames mirrors the documented category set of the AIWorkSpace
// 2021-02-04 UpdateConfig/GetConfig contract.
var configCategoryNames = []string{
	"CommonResourceConfig",
	"DLCAutoRecycle",
	"DLCPriorityConfig",
	"DSWPriorityConfig",
	"QuotaMaximumDuration",
	"CommonTagConfig",
}

// configLabelAttrTypes declares the element fields of the labels set next to
// the schema, so the docs consistency checker can resolve the element object
// type from this file alone.
var configLabelAttrTypes = map[string]attr.Type{
	"key":   types.StringType,
	"value": types.StringType,
}

var (
	_ resource.Resource                = (*configResource)(nil)
	_ resource.ResourceWithImportState = (*configResource)(nil)
)

func NewConfigResource() resource.Resource {
	return &configResource{}
}

type configResource struct {
	fwadapt.ResourceBase
}

// configResourceModel is the Terraform state shape. The composite ID is
// "<workspace_id>:<category_name>:<config_key>", carrying the identity that
// GetConfig (path plus query) and DeleteConfig (path plus query) need.
type configResourceModel struct {
	Id              types.String   `tfsdk:"id"`
	WorkspaceId     types.String   `tfsdk:"workspace_id"`
	CategoryName    types.String   `tfsdk:"category_name"`
	ConfigKey       types.String   `tfsdk:"config_key"`
	ConfigValue     types.String   `tfsdk:"config_value"`
	Labels          types.Set      `tfsdk:"labels"`
	GmtCreateTime   types.String   `tfsdk:"gmt_create_time"`
	GmtModifiedTime types.String   `tfsdk:"gmt_modified_time"`
	Timeouts        timeouts.Value `tfsdk:"timeouts"`
}

func (r *configResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = configTypeName
}

func (r *configResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a PAI Workspace Config resource. A configuration is a key/value entry scoped to a PAI workspace and grouped under a category. PAI has no dedicated create API: `UpdateConfig` upserts the entry, so Create and Update call the same operation. Create rejects a configuration that already exists; import it instead. A soft-deleted configuration counts as absent.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the resource, in the format `<workspace_id>:<category_name>:<config_key>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"workspace_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the PAI workspace that owns the configuration. Changing this creates a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^[^:]+$`), "must not contain ':'"),
				},
			},
			"category_name": schema.StringAttribute{
				Required:    true,
				Description: "The category of the configuration. Valid values: `CommonResourceConfig`, `DLCAutoRecycle`, `DLCPriorityConfig`, `DSWPriorityConfig`, `QuotaMaximumDuration` and `CommonTagConfig`. Each `config_key` is accepted only under its matching category, for example `tempStoragePath` under `CommonResourceConfig` or `isAutoRecycle` under `DLCAutoRecycle`. Changing this creates a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(configCategoryNames...),
				},
			},
			"config_key": schema.StringAttribute{
				Required:    true,
				Description: "The key of the configuration. Documented keys are `tempStoragePath` (category `CommonResourceConfig`), `isAutoRecycle` (`DLCAutoRecycle`), `priorityConfig` (`DLCPriorityConfig` or `DSWPriorityConfig`), `quotaMaximumDuration` (`QuotaMaximumDuration`) and `predefinedTags` (predefined tags applied to resources created in the workspace). The key must not contain `:` or `/`. Changing this creates a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^[^:/]+$`), "must not contain ':' or '/'"),
				},
			},
			"config_value": schema.StringAttribute{
				Required:    true,
				Description: "The value of the configuration. The accepted format depends on `config_key` and is defined by the workspace capability that the key configures; PAI stores the value verbatim, so configure exactly the format that capability expects. For `tempStoragePath` the documented value is an OSS URI such as `oss://bucket.oss-cn-hangzhou.aliyuncs.com/path/`.",
			},
			"gmt_create_time": schema.StringAttribute{
				Computed:    true,
				Description: "The time the configuration was created, in UTC.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"gmt_modified_time": schema.StringAttribute{
				Computed: true,
				// No UseStateForUnknown: every UpdateConfig advances this timestamp,
				// so a value pinned from the prior state would contradict the value
				// the following Read stores.
				Description: "The time the configuration was last modified, in UTC.",
			},
			"labels": schema.SetAttribute{
				ElementType: types.ObjectType{AttrTypes: configLabelAttrTypes},
				Optional:    true,
				Computed:    true,
				Validators: []validator.Set{
					configLabelValidator{},
				},
				PlanModifiers: []planmodifier.Set{
					configRetainedLabelsPlanModifier{},
				},
				Description: "The labels of the configuration, each with a `key` and a `value`. PAI returns labels in a server-determined order, so they are modeled as an unordered set: adding or changing a label is detected as a change, while reordering alone is not. Any key is accepted, including keys that use the `system.` prefix, except `system.categoryName`: PAI adds that label to GetConfig responses itself and UpdateConfig rejects a request that carries both `category_name` and that label. PAI keeps labels that are absent from an in-place update and merges labels from an existing entry, so an in-place update that removes a tracked label or clears all labels is rejected, while labels merged on the remote entry outside the configured set are reported as a warning and are not recorded in state. Replacing the resource with a different identity creates a new entry with the configured labels. Omitting the attribute keeps the current labels unchanged.",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Read:   true,
				Update: true,
				Delete: true,
			}),
		},
	}
}

// configRetainedLabelsPlanModifier keeps the current labels when an update
// omits the attribute. UpdateConfig merges labels, so an omitted attribute
// must retain the state labels; a configured set is planned as-is and an
// in-place update that would drop a label key is rejected by Update before the
// write. Plan-time rejection is not used because the plan cannot distinguish an
// in-place update from a replacement forced by Terraform (tainted, -replace,
// replace_triggered_by), where a fresh entry should take the configured labels.
type configRetainedLabelsPlanModifier struct{}

func (m configRetainedLabelsPlanModifier) Description(context.Context) string {
	return "Retains the labels of the state when the attribute is omitted."
}

func (m configRetainedLabelsPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m configRetainedLabelsPlanModifier) PlanModifySet(ctx context.Context, req planmodifier.SetRequest, resp *planmodifier.SetResponse) {
	// On create there is no prior state to retain; the configured value is
	// what Create sends.
	if req.State.Raw.IsNull() {
		return
	}
	if req.ConfigValue.IsNull() {
		// The attribute is omitted: keep the current labels.
		if req.StateValue.IsNull() {
			resp.PlanValue = types.SetNull(types.ObjectType{AttrTypes: configLabelAttrTypes})
			return
		}
		resp.PlanValue = req.StateValue
		return
	}
}

// configLabelValidator requires a key and a value for every label and rejects
// duplicate keys. Any key is allowed, including keys with the "system." prefix,
// except the service-owned "system.categoryName" key: UpdateConfig rejects a
// request that carries both CategoryName and that label.
type configLabelValidator struct{}

func (v configLabelValidator) Description(context.Context) string {
	return "Each label must configure a unique key and a value."
}

func (v configLabelValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v configLabelValidator) ValidateSet(ctx context.Context, req validator.SetRequest, resp *validator.SetResponse) {
	if summary, detail := configLabelsSemanticError(req.ConfigValue); summary != "" {
		resp.Diagnostics.AddAttributeError(path.Root("labels"), summary, detail)
	}
}

func configLabelsSemanticError(labels types.Set) (string, string) {
	if labels.IsNull() || labels.IsUnknown() {
		return "", ""
	}
	seen := make(map[string]bool)
	for _, element := range labels.Elements() {
		object, ok := element.(types.Object)
		if !ok || object.IsNull() {
			return "Invalid label", "Each label must configure both `key` and `value`."
		}
		if object.IsUnknown() {
			// An element derived from another value resolves at apply time.
			continue
		}
		key, keyOk := object.Attributes()["key"].(types.String)
		value, valueOk := object.Attributes()["value"].(types.String)
		if !keyOk || !valueOk || key.IsNull() || value.IsNull() {
			return "Invalid label", "Each label must configure both `key` and `value`."
		}
		if key.ValueString() == "system.categoryName" {
			return "Invalid label", "The label key \"system.categoryName\" is reserved: PAI adds it to GetConfig responses itself and UpdateConfig rejects a request that carries both category_name and that label. Remove this key from labels."
		}
		if seen[key.ValueString()] {
			return "Duplicate label key", fmt.Sprintf("The label key %q is configured more than once; PAI keeps one value per key, so the state would not match the configuration.", key.ValueString())
		}
		seen[key.ValueString()] = true
	}
	return "", ""
}

func (r *configResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config configResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Labels omitted from the configuration are unconstrained (planned unknown);
	// the configuration is what UpdateConfig sends in every case.
	labels := configEffectiveLabels(plan.Labels, config.Labels)
	if configLabelsUnresolved(labels) {
		resp.Diagnostics.AddError(
			"Invalid label",
			"Each label must configure a known `key` and `value`.",
		)
		return
	}
	if summary, detail := configLabelsSemanticError(labels); summary != "" {
		resp.Diagnostics.AddAttributeError(path.Root("labels"), summary, detail)
		return
	}

	id := configID(plan.WorkspaceId.ValueString(), plan.CategoryName.ValueString(), plan.ConfigKey.ValueString())

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, configDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	// One deadline covers the whole create: the existence probe, the write and
	// the read-back spend from it instead of each taking a fresh retry budget.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	// Create must not upsert over a live entry. A same-key replacement under
	// create_before_destroy runs Create before the old instance's Delete, and
	// because DeleteConfig removes whatever entry currently holds the key, the
	// old instance would then delete the entry Create just wrote. Refuse to
	// take over an existing configuration and let the user import or destroy
	// it first. A soft-deleted record (IsDeleted=true) counts as absent.
	if _, err := DescribeConfig(opCtx, r.Meta(), id, time.Until(deadline)); err == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: configuration already exists", configTypeName),
			fmt.Sprintf("A PAI Workspace Config with ID %q already exists. Import it with `terraform import` instead of creating a new one, or destroy it first. UpdateConfig is an upsert, and a replacement that creates before destroying would otherwise delete the entry it just wrote.", id),
		)
		return
	} else if !errs.IsProviderNotFound(err) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: checking existing configuration via GetConfig", configTypeName),
			err.Error(),
		)
		return
	}

	if err := PutConfig(opCtx, r.Meta(), id, plan.WorkspaceId.ValueString(), plan.CategoryName.ValueString(), plan.ConfigKey.ValueString(), plan.ConfigValue.ValueString(), configLabelsToService(labels), time.Until(deadline)); err != nil {
		if configWriteOutcomeUnknown(err) {
			// UpdateConfig has no client token: the abandoned request may still
			// commit server-side. Reconcile in an independent budget and adopt
			// the entry the write created instead of reporting an orphan.
			object, readErr, decided := configReconcileWrite(ctx, r.Meta(), id, configReconcileWindowFor(err), func(object map[string]interface{}, readErr error) bool {
				return readErr == nil &&
					configResponseIdentityMismatch(object, plan.WorkspaceId.ValueString(), plan.CategoryName.ValueString(), plan.ConfigKey.ValueString()) == "" &&
					configResponseMatchesWrite(object, plan.ConfigValue.ValueString(), labels)
			})
			if decided {
				state, extra := configStateFromObjectWithLabels(object, plan.WorkspaceId.ValueString(), plan.CategoryName.ValueString(), plan.ConfigKey.ValueString(), labels)
				state.Timeouts = plan.Timeouts
				resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
				if len(extra) > 0 {
					resp.Diagnostics.AddWarning(
						fmt.Sprintf("Creating %s: labels were merged", configTypeName),
						fmt.Sprintf("UpdateConfig kept labels that are not in the configuration (%s): the operation upserts and merges labels of an existing entry, so labels absent from the request stay on the remote configuration. The extra labels are not recorded in state; manage them outside this resource or add them to the configuration.", strings.Join(extra, ", ")),
					)
				}
				return
			}
			// The outcome stays unknown, or the commit has not landed yet:
			// keep the identity in state either way. A refresh removes it when
			// the entry is absent, and a commit that lands after the reconcile
			// window stays manageable instead of becoming an orphan.
			identity := configIdentityState(plan, id, labels)
			resp.Diagnostics.Append(resp.State.Set(ctx, &identity)...)
			detail := err.Error()
			if readErr != nil && !errs.IsProviderNotFound(readErr) {
				detail = fmt.Sprintf("%s (reconciling the write outcome via GetConfig also failed: %s)", err.Error(), readErr.Error())
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling UpdateConfig", configTypeName),
				detail,
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling UpdateConfig", configTypeName),
			err.Error(),
		)
		return
	}

	// UpdateConfig has already upserted the remote entry. Record the identity
	// before the read-back so a failed GetConfig leaves a tainted resource in
	// state that can still be refreshed or destroyed instead of an orphan.
	identity := configIdentityState(plan, id, labels)
	resp.Diagnostics.Append(resp.State.Set(ctx, &identity)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := DescribeConfig(opCtx, r.Meta(), id, time.Until(deadline))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading back via GetConfig", configTypeName),
			err.Error()+" The configuration was already written by UpdateConfig and its identity has been retained in state so it can be refreshed or destroyed.",
		)
		return
	}

	if mismatch := configResponseIdentityMismatch(object, plan.WorkspaceId.ValueString(), plan.CategoryName.ValueString(), plan.ConfigKey.ValueString()); mismatch != "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: GetConfig read-back identity mismatch", configTypeName),
			fmt.Sprintf("UpdateConfig was sent for %q but the read-back reports a different identity (%s). The configuration identity is retained in state so it can be refreshed or destroyed; verify the service response before retrying.", id, mismatch),
		)
		return
	}

	state, extra := configStateFromObjectWithLabels(object, plan.WorkspaceId.ValueString(), plan.CategoryName.ValueString(), plan.ConfigKey.ValueString(), labels)
	state.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	if len(extra) > 0 {
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Creating %s: labels were merged", configTypeName),
			fmt.Sprintf("UpdateConfig kept labels that are not in the configuration (%s): the operation upserts and merges labels of an existing entry, so labels absent from the request stay on the remote configuration. The extra labels are not recorded in state; manage them outside this resource or add them to the configuration.", strings.Join(extra, ", ")),
		)
	}
}

func (r *configResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state configResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceId, categoryName, configKey, ok := parseConfigID(state.Id.ValueString())
	if !ok {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: invalid resource ID", configTypeName),
			fmt.Sprintf("The resource ID %q must be <workspace_id>:<category_name>:<config_key>.", state.Id.ValueString()),
		)
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, configDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := DescribeConfig(ctx, r.Meta(), state.Id.ValueString(), operationTimeout)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetConfig", configTypeName),
			err.Error(),
		)
		return
	}

	if mismatch := configResponseIdentityMismatch(object, workspaceId, categoryName, configKey); mismatch != "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: GetConfig response identity mismatch", configTypeName),
			fmt.Sprintf("GetConfig was called for %q but the response reports a different identity (%s). State keeps the addressed identity; verify the service response before retrying.", state.Id.ValueString(), mismatch),
		)
		return
	}

	next := configStateFromObject(object, workspaceId, categoryName, configKey, state.Labels)
	next.Timeouts = state.Timeouts
	var ignored []string
	next.Labels, ignored = configLabelsForRead(object["Labels"], state.Labels)
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
	if len(ignored) > 0 {
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Reading %s: labels not tracked by this resource", configTypeName),
			fmt.Sprintf("The remote configuration holds labels outside the labels tracked in state (%s). UpdateConfig merges labels and cannot remove them, so these keys are not recorded in state; manage them outside this resource or add them to the configuration.", strings.Join(ignored, ", ")),
		)
	}
}

func (r *configResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state, config configResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	labels := configEffectiveLabels(plan.Labels, config.Labels)
	if configLabelsUnresolved(labels) {
		resp.Diagnostics.AddError(
			"Invalid label",
			"Each label must configure a known `key` and `value`.",
		)
		return
	}
	if summary, detail := configLabelsSemanticError(labels); summary != "" {
		resp.Diagnostics.AddAttributeError(path.Root("labels"), summary, detail)
		return
	}

	// A labels value that was unknown at plan time reaches this point resolved;
	// re-check here so a removal cannot reach the wire either way.
	if configLabelsMissingKey(state.Labels, labels) {
		resp.Diagnostics.AddError(
			"Labels cannot be removed",
			"UpdateConfig keeps labels that are absent from the request, so this resource cannot remove individual labels or clear all labels. Omit the labels attribute to keep the current labels unchanged, or send a list that contains every current label.",
		)
		return
	}

	// workspace_id, category_name and config_key are all ForceNew, so Update
	// only runs when config_value or labels changed. UpdateConfig upserts the
	// entry and merges Labels: labels absent from the request stay on the
	// configuration, so a removal must never reach the wire.
	id := configID(plan.WorkspaceId.ValueString(), plan.CategoryName.ValueString(), plan.ConfigKey.ValueString())

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, configDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	// One deadline covers the whole update: the write and the read-back spend
	// from it instead of each taking a fresh retry budget.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	if err := PutConfig(opCtx, r.Meta(), id, plan.WorkspaceId.ValueString(), plan.CategoryName.ValueString(), plan.ConfigKey.ValueString(), plan.ConfigValue.ValueString(), configLabelsToService(labels), time.Until(deadline)); err != nil {
		if configWriteOutcomeUnknown(err) {
			// The abandoned write may have committed: reconcile in an
			// independent budget and adopt the observed result when the
			// update took effect.
			object, readErr, decided := configReconcileWrite(ctx, r.Meta(), id, configReconcileWindowFor(err), func(object map[string]interface{}, readErr error) bool {
				return readErr == nil &&
					configResponseIdentityMismatch(object, plan.WorkspaceId.ValueString(), plan.CategoryName.ValueString(), plan.ConfigKey.ValueString()) == "" &&
					configResponseMatchesWrite(object, plan.ConfigValue.ValueString(), labels)
			})
			if decided {
				next, extra := configStateFromObjectWithLabels(object, plan.WorkspaceId.ValueString(), plan.CategoryName.ValueString(), plan.ConfigKey.ValueString(), labels)
				next.Timeouts = plan.Timeouts
				resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
				if len(extra) > 0 {
					resp.Diagnostics.AddWarning(
						fmt.Sprintf("Updating %s: labels were merged", configTypeName),
						fmt.Sprintf("UpdateConfig kept labels that are not in the configuration (%s): the operation merges labels of the existing entry, so labels absent from the request stay on the remote configuration. The extra labels are not recorded in state; manage them outside this resource or add them to the configuration.", strings.Join(extra, ", ")),
					)
				}
				return
			}
			detail := err.Error()
			if readErr != nil && !errs.IsProviderNotFound(readErr) {
				detail = fmt.Sprintf("%s (reconciling the write outcome via GetConfig also failed: %s)", err.Error(), readErr.Error())
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling UpdateConfig", configTypeName),
				detail,
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateConfig", configTypeName),
			err.Error(),
		)
		return
	}

	object, err := DescribeConfig(opCtx, r.Meta(), id, time.Until(deadline))
	if err != nil {
		// UpdateConfig succeeded, so a NotFound here is a read-after-write race,
		// not a removed resource. Keep the identity in state and report it so a
		// retry can reconcile instead of silently dropping management.
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading back via GetConfig", configTypeName),
			err.Error(),
		)
		return
	}

	if mismatch := configResponseIdentityMismatch(object, plan.WorkspaceId.ValueString(), plan.CategoryName.ValueString(), plan.ConfigKey.ValueString()); mismatch != "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: GetConfig read-back identity mismatch", configTypeName),
			fmt.Sprintf("UpdateConfig was sent for %q but the read-back reports a different identity (%s). State keeps the addressed identity; verify the service response before retrying.", id, mismatch),
		)
		return
	}

	next, extra := configStateFromObjectWithLabels(object, plan.WorkspaceId.ValueString(), plan.CategoryName.ValueString(), plan.ConfigKey.ValueString(), labels)
	next.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
	if len(extra) > 0 {
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Updating %s: labels were merged", configTypeName),
			fmt.Sprintf("UpdateConfig kept labels that are not in the configuration (%s): the operation merges labels of the existing entry, so labels absent from the request stay on the remote configuration. The extra labels are not recorded in state; manage them outside this resource or add them to the configuration.", strings.Join(extra, ", ")),
		)
	}
}

func (r *configResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state configResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceId, categoryName, configKey, ok := parseConfigID(state.Id.ValueString())
	if !ok {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: invalid resource ID", configTypeName),
			fmt.Sprintf("The resource ID %q must be <workspace_id>:<category_name>:<config_key>.", state.Id.ValueString()),
		)
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, configDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	if err := DeleteConfig(opCtx, r.Meta(), state.Id.ValueString(), workspaceId, categoryName, configKey, time.Until(deadline)); err != nil {
		if configWriteNotSent(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling DeleteConfig", configTypeName),
				err.Error(),
			)
			return
		}
		// A failed DeleteConfig may still have removed the entry (aborted
		// request, or an already soft-deleted record on retry). Read back in
		// an independent budget: an absent or soft-deleted record means the
		// delete is complete.
		window := time.Duration(0)
		if configWriteOutcomeUnknown(err) {
			window = configReconcileWindowFor(err)
		}
		object, readErr, decided := configReconcileWrite(ctx, r.Meta(), state.Id.ValueString(), window, func(_ map[string]interface{}, readErr error) bool {
			return errs.IsProviderNotFound(readErr)
		})
		if decided {
			return
		}
		detail := err.Error()
		if object != nil {
			detail = fmt.Sprintf("%s (GetConfig still reports the configuration)", err.Error())
		} else if readErr != nil && !errs.IsProviderNotFound(readErr) {
			detail = fmt.Sprintf("%s (reconciling the delete outcome via GetConfig also failed: %s)", err.Error(), readErr.Error())
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteConfig", configTypeName),
			detail,
		)
		return
	}
	// DeleteConfig answers 200 with Count=0 when its CategoryName filter
	// matches no row, so a nil error does not prove the addressed entry is
	// gone. Confirm the addressed identity before returning success on an
	// independent bounded budget; rows with the same config_key under other
	// categories are separate identities and only produce warnings.
	verifyCtx, verifyCancel := context.WithTimeout(ctx, configDeleteVerifyWindow)
	defer verifyCancel()
	warnings, err := verifyConfigDelete(verifyCtx, r.Meta(), state.Id.ValueString(), workspaceId, categoryName, configKey)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: verifying the configuration was removed", configTypeName),
			err.Error(),
		)
		return
	}
	for _, warning := range warnings {
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Deleting %s: related configuration found", configTypeName),
			warning,
		)
	}
}

// verifyConfigDelete confirms that a successful DeleteConfig call removed the
// addressed configuration identity (workspace, category, key). Delete only
// returns success once this read-back proves the addressed entry is gone: a
// still-readable entry fails the delete so the resource stays in state instead
// of silently dropping an existing configuration, and a read-back that cannot
// confirm the absence (budget exhausted or a read error, after the read policy
// retries) also fails the delete and keeps the resource in state instead of
// reporting an unconfirmed delete as successful. Rows with the same ConfigKey
// under other categories belong to separate identities, so they are reported
// as warnings rather than blocking the destroy; a sibling probe error is also
// only a warning because it affects the informational check alone.
func verifyConfigDelete(ctx context.Context, client *tfclient.AliyunClient, id, workspaceId, categoryName, configKey string) ([]string, error) {
	warnings := make([]string, 0)
	readBudget := func() time.Duration {
		budget := configDeleteVerifyReadTimeout
		if deadline, ok := ctx.Deadline(); ok {
			if remaining := time.Until(deadline); remaining < budget {
				budget = remaining
			}
		}
		return budget
	}
	budget := readBudget()
	if budget <= 0 {
		return nil, fmt.Errorf("reading back %q after DeleteConfig: verification budget exhausted", id)
	}
	if _, err := DescribeConfig(ctx, client, id, budget); err == nil {
		return nil, fmt.Errorf("DeleteConfig reported success but %q is still readable: the configuration was not removed", id)
	} else if !errs.IsProviderNotFound(err) {
		return nil, fmt.Errorf("reading back %q after DeleteConfig: %w", id, err)
	}
	for _, category := range configCategoryNames {
		if category == categoryName {
			continue
		}
		otherID := configID(workspaceId, category, configKey)
		budget := readBudget()
		if budget <= 0 {
			warnings = append(warnings, fmt.Sprintf("Could not check whether config_key %q still exists under category %q: verification budget exhausted", configKey, category))
			continue
		}
		if _, err := DescribeConfig(ctx, client, otherID, budget); err == nil {
			warnings = append(warnings, fmt.Sprintf("A configuration with the same config_key %q still exists under category %q (%q). That row is a separate identity and was not removed by this delete; remove it separately if it should not remain.", configKey, category, otherID))
		} else if !errs.IsProviderNotFound(err) {
			warnings = append(warnings, fmt.Sprintf("Could not check whether config_key %q still exists under category %q: %s", configKey, category, err))
		}
	}
	return warnings, nil
}

func (r *configResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// configIdentityState builds the state persisted right after UpdateConfig
// succeeds and before the read-back. The identity comes from the plan, so a
// failed GetConfig keeps the resource managed instead of leaving an orphan.
func configIdentityState(plan configResourceModel, id string, labels types.Set) configResourceModel {
	return configResourceModel{
		Id:              types.StringValue(id),
		WorkspaceId:     plan.WorkspaceId,
		CategoryName:    plan.CategoryName,
		ConfigKey:       plan.ConfigKey,
		ConfigValue:     plan.ConfigValue,
		Labels:          labels,
		GmtCreateTime:   types.StringNull(),
		GmtModifiedTime: types.StringNull(),
		Timeouts:        plan.Timeouts,
	}
}

// configEffectiveLabels returns the label set that reaches the wire. When the
// planned value is unknown (labels omitted on create, or derived during plan),
// the resolved configuration is the source; otherwise the planned value is used
// (including the retained state labels of an omitted update).
func configEffectiveLabels(plan, config types.Set) types.Set {
	if plan.IsUnknown() {
		return config
	}
	return plan
}

// configLabelsUnresolved reports whether the label set cannot be mapped onto
// the wire shape: the whole set or an element is unknown, a null element, or an
// element whose key/value is null or unknown. Null elements are rejected at
// plan time by configLabelValidator; this also catches values that only resolve
// at apply time.
func configLabelsUnresolved(labels types.Set) bool {
	if labels.IsUnknown() {
		return true
	}
	if labels.IsNull() {
		return false
	}
	for _, element := range labels.Elements() {
		object, ok := element.(types.Object)
		if !ok || object.IsNull() || object.IsUnknown() {
			return true
		}
		key, keyOk := object.Attributes()["key"].(types.String)
		value, valueOk := object.Attributes()["value"].(types.String)
		if !keyOk || !valueOk || key.IsNull() || key.IsUnknown() || value.IsNull() || value.IsUnknown() {
			return true
		}
	}
	return false
}

// configAPIUserLabelKeys returns the label keys of a GetConfig response that
// count as user labels: the service-owned keys are dropped.
func configAPIUserLabelKeys(object map[string]interface{}) map[string]bool {
	keys := make(map[string]bool)
	array, ok := object["Labels"].([]interface{})
	if !ok {
		return keys
	}
	for _, item := range array {
		label, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		key, _ := label["Key"].(string)
		if key == "" || configInjectedLabelKeys[key] {
			continue
		}
		keys[key] = true
	}
	return keys
}

// configSetLabelKeys returns the label keys configured in a Terraform set.
func configSetLabelKeys(labels types.Set) map[string]bool {
	keys := make(map[string]bool)
	if labels.IsNull() || labels.IsUnknown() {
		return keys
	}
	for _, element := range labels.Elements() {
		object, ok := element.(types.Object)
		if !ok || object.IsNull() || object.IsUnknown() {
			continue
		}
		key, _ := object.Attributes()["key"].(types.String)
		if key.IsNull() || key.IsUnknown() {
			continue
		}
		keys[key.ValueString()] = true
	}
	return keys
}

// configExtraLabelKeys lists, in sorted order, the user label keys present in
// actual but absent from the configured set. UpdateConfig merges labels, so an
// extra key means the read-back set will not match the configuration.
func configExtraLabelKeys(actual map[string]bool, expected types.Set) []string {
	expectedKeys := configSetLabelKeys(expected)
	extra := make([]string, 0)
	for key := range actual {
		if !expectedKeys[key] {
			extra = append(extra, key)
		}
	}
	sort.Strings(extra)
	return extra
}

// configStateFromObject maps a GetConfig response onto the resource model. The
// identity always comes from the addressed identity passed by the caller, never
// from response fields: callers reject a response whose non-empty identity
// differs from the addressed identity before mapping, so a non-conformant 200
// cannot rebind state to another configuration. priorLabels decides whether an
// empty label collection stays an empty set (configured) or null (never
// configured), so plan and state use one shape.
func configStateFromObject(object map[string]interface{}, workspaceId, categoryName, configKey string, priorLabels types.Set) configResourceModel {
	stringValue := func(key string) types.String {
		if v, ok := object[key].(string); ok && v != "" {
			return types.StringValue(v)
		}
		return types.StringNull()
	}
	return configResourceModel{
		Id:              types.StringValue(configID(workspaceId, categoryName, configKey)),
		WorkspaceId:     types.StringValue(workspaceId),
		CategoryName:    types.StringValue(categoryName),
		ConfigKey:       types.StringValue(configKey),
		ConfigValue:     stringValueOrNull(object["ConfigValue"]),
		Labels:          configLabelsFromAPI(object["Labels"], priorLabels),
		GmtCreateTime:   stringValue("GmtCreateTime"),
		GmtModifiedTime: stringValue("GmtModifiedTime"),
	}
}

// configResponseIdentityMismatch returns a description of the first non-empty
// identity field of a GetConfig response that contradicts the addressed
// identity. A conforming response either omits the field or echoes the
// addressed value; anything else means the response does not describe the
// addressed entry, so callers must not record its value or labels for the
// addressed resource.
func configResponseIdentityMismatch(object map[string]interface{}, workspaceId, categoryName, configKey string) string {
	for _, field := range []struct {
		key       string
		addressed string
	}{
		{"WorkspaceId", workspaceId},
		{"CategoryName", categoryName},
		{"ConfigKey", configKey},
	} {
		if value, ok := object[field.key].(string); ok && value != "" && value != field.addressed {
			return fmt.Sprintf("%s %q does not match the addressed %q", field.key, value, field.addressed)
		}
	}
	return ""
}

// configStateFromObjectWithLabels maps a write read-back onto the resource
// model while keeping the configured label set authoritative. UpdateConfig
// merges labels, so the remote entry can hold extra labels that are not in the
// configuration; recording them in state would make the applied state diverge
// from the plan and turn later plans into an in-place removal that UpdateConfig
// cannot perform. When the attribute is omitted (configured is null), the
// remote labels are adopted as computed values. Extra remote label keys are
// returned so the caller can warn about them without failing the write.
func configStateFromObjectWithLabels(object map[string]interface{}, workspaceId, categoryName, configKey string, configured types.Set) (configResourceModel, []string) {
	state := configStateFromObject(object, workspaceId, categoryName, configKey, configured)
	if configured.IsNull() || configured.IsUnknown() {
		return state, nil
	}
	state.Labels = configured
	return state, configExtraLabelKeys(configAPIUserLabelKeys(object), configured)
}

// configLabelsForRead maps GetConfig labels onto the read state. Service-owned
// keys are dropped; once the state tracks a label set, only keys present in
// that set are kept, so labels merged or added outside the resource do not turn
// into an in-place removal that UpdateConfig cannot perform. Ignored keys are
// returned for a warning; a null prior adopts every user label as computed.
func configLabelsForRead(value interface{}, prior types.Set) (types.Set, []string) {
	all := configLabelsFromAPI(value, prior)
	if prior.IsNull() || prior.IsUnknown() {
		return all, nil
	}
	priorKeys := configSetLabelKeys(prior)
	elementType := types.ObjectType{AttrTypes: configLabelAttrTypes}
	kept := make([]attr.Value, 0)
	ignoredKeys := make(map[string]bool)
	for _, element := range all.Elements() {
		object, ok := element.(types.Object)
		if !ok || object.IsNull() || object.IsUnknown() {
			continue
		}
		key, _ := object.Attributes()["key"].(types.String)
		if key.IsNull() || key.IsUnknown() {
			continue
		}
		if priorKeys[key.ValueString()] {
			kept = append(kept, object)
		} else {
			ignoredKeys[key.ValueString()] = true
		}
	}
	ignored := make([]string, 0, len(ignoredKeys))
	for key := range ignoredKeys {
		ignored = append(ignored, key)
	}
	sort.Strings(ignored)
	if len(kept) == 0 {
		return types.SetValueMust(elementType, []attr.Value{}), ignored
	}
	return types.SetValueMust(elementType, kept), ignored
}

// configLabelsMissingKey reports whether required (the prior state) holds a
// label key that desired does not. UpdateConfig merges labels, so a missing key
// cannot be removed and planning it would end in an inconsistent result.
func configLabelsMissingKey(required, desired types.Set) bool {
	desiredKeys := make(map[string]bool)
	for _, element := range desired.Elements() {
		object, ok := element.(types.Object)
		if !ok || object.IsNull() || object.IsUnknown() {
			continue
		}
		key, _ := object.Attributes()["key"].(types.String)
		desiredKeys[key.ValueString()] = true
	}
	for _, element := range required.Elements() {
		object, ok := element.(types.Object)
		if !ok || object.IsNull() || object.IsUnknown() {
			continue
		}
		key, _ := object.Attributes()["key"].(types.String)
		if !desiredKeys[key.ValueString()] {
			return true
		}
	}
	return false
}

// configLabelsFromAPI converts the API Labels array into the Terraform set
// shape. Service-owned keys PAI adds on its own are dropped; every other label,
// including keys with the "system." prefix, is kept. An empty response keeps
// the prior null/empty shape so the applied state matches the plan.
func configLabelsFromAPI(value interface{}, prior types.Set) types.Set {
	elementType := types.ObjectType{AttrTypes: configLabelAttrTypes}
	elements := make([]attr.Value, 0)
	if array, ok := value.([]interface{}); ok {
		for _, item := range array {
			object, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			key, _ := object["Key"].(string)
			if configInjectedLabelKeys[key] {
				continue
			}
			elements = append(elements, types.ObjectValueMust(configLabelAttrTypes, map[string]attr.Value{
				"key":   stringValueOrNull(object["Key"]),
				"value": stringValueOrNull(object["Value"]),
			}))
		}
	}
	if len(elements) > 0 {
		return types.SetValueMust(elementType, elements)
	}
	if !prior.IsNull() && !prior.IsUnknown() {
		return types.SetValueMust(elementType, []attr.Value{})
	}
	return types.SetNull(elementType)
}

// stringValueOrNull preserves an empty string reported by the API so a
// configured empty value round-trips; only a missing/nil field becomes null.
func stringValueOrNull(value interface{}) types.String {
	if text, ok := value.(string); ok {
		return types.StringValue(text)
	}
	return types.StringNull()
}

// configWriteNotSent reports whether a failed write was refused before any
// request was sent.
func configWriteNotSent(err error) bool {
	return stderrors.Is(err, errConfigWriteNotSent)
}

// configWriteCause unwraps the diagnostic wrapper of the retry helper so the
// classification sees the original transport or service error.
func configWriteCause(err error) error {
	for {
		complex, ok := err.(*errs.ComplexError)
		if !ok || complex.Cause == nil {
			return err
		}
		err = complex.Cause
	}
}

// configReconcileWindowFor picks the reconcile budget for a failed write. A
// user cancellation ends the operation, so a single read settles the common
// case without delaying the cancellation; Create keeps the identity in state
// regardless and Update/Delete converge on retry if the write lands later.
func configReconcileWindowFor(err error) time.Duration {
	cause := configWriteCause(err)
	if stderrors.Is(cause, context.Canceled) && !stderrors.Is(cause, context.DeadlineExceeded) {
		return 0
	}
	return configReconcileWindow
}

// configWriteOutcomeUnknown reports whether a failed config write may still
// have been accepted by the server. The HTTP exchange is bound to the
// operation context, but an aborted request can already have been processed,
// and transport or server errors can follow a request the service accepted.
// UpdateConfig and DeleteConfig carry no client token, so only a read-back can
// settle what happened.
func configWriteOutcomeUnknown(err error) bool {
	if err == nil || configWriteNotSent(err) {
		return false
	}
	cause := configWriteCause(err)
	// dara rewrites the error of an in-flight exchange that ends with the
	// context to ctx.Err(), which RoaWithContext then wraps in
	// RoaRequestConfigError, so a context error always marks a request that may
	// have reached the service.
	if stderrors.Is(cause, context.DeadlineExceeded) || stderrors.Is(cause, context.Canceled) {
		return true
	}
	var transportErr *tfclient.RoaTransportError
	var decodeErr *tfclient.RoaResponseDecodeError
	if stderrors.As(cause, &transportErr) || stderrors.As(cause, &decodeErr) {
		return true
	}
	// Remaining request configuration errors (endpoint, credential, proxy)
	// happen before any request is sent and are definitive client-side failures.
	var configErr *tfclient.RoaRequestConfigError
	if stderrors.As(cause, &configErr) {
		return false
	}
	class := helper.ClassifyRetryError(cause, nil)
	return class == helper.RetryClassTransientInfra || class == helper.RetryClassServer5xx
}

// configReconcileWrite polls GetConfig in an independent budget until probe
// reports a decisive outcome or the window expires. A zero window performs a
// single observation. The context is detached from the operation deadline and
// any parent cancellation so an abandoned write can still be settled.
func configReconcileWrite(ctx context.Context, client *tfclient.AliyunClient, id string, window time.Duration, probe func(object map[string]interface{}, readErr error) bool) (object map[string]interface{}, readErr error, decided bool) {
	base := context.WithoutCancel(ctx)
	if window <= 0 {
		recCtx, cancel := context.WithTimeout(base, configReconcileReadTimeout)
		defer cancel()
		object, readErr = DescribeConfig(recCtx, client, id, configReconcileReadTimeout)
		return object, readErr, probe(object, readErr)
	}
	recCtx, cancel := context.WithTimeout(base, window)
	defer cancel()
	var mu sync.Mutex
	var lastObject map[string]interface{}
	var lastErr error
	stateConf := helper.BuildStateConf(
		[]string{"pending"},
		[]string{"done"},
		window,
		configReconcileInterval,
		func() (interface{}, string, error) {
			object, readErr := DescribeConfig(recCtx, client, id, configReconcileReadTimeout)
			mu.Lock()
			lastObject, lastErr = object, readErr
			mu.Unlock()
			// A nil object (entry absent) is returned as a typed nil map, so the
			// interface{} result is never nil: the state waiter treats a nil
			// result as "not found" and matches the target only on non-nil results.
			if probe(object, readErr) {
				return object, "done", nil
			}
			return object, "pending", nil
		},
	)
	stateConf.PollInterval = configReconcileInterval
	_, waitErr := stateConf.WaitForStateContext(recCtx)
	mu.Lock()
	defer mu.Unlock()
	if waitErr == nil && probe(lastObject, lastErr) {
		return lastObject, lastErr, true
	}
	return lastObject, lastErr, false
}

// configResponseMatchesWrite reports whether a GetConfig response already
// holds the value and configured labels a write attempted to store, which is
// how a write whose response was abandoned is recognized as committed.
func configResponseMatchesWrite(object map[string]interface{}, configValue string, labels types.Set) bool {
	if object == nil {
		return false
	}
	if value, _ := object["ConfigValue"].(string); value != configValue {
		return false
	}
	expected := make(map[string]string)
	if !labels.IsNull() && !labels.IsUnknown() {
		for _, element := range labels.Elements() {
			label, ok := element.(types.Object)
			if !ok || label.IsNull() || label.IsUnknown() {
				continue
			}
			key, _ := label.Attributes()["key"].(types.String)
			value, _ := label.Attributes()["value"].(types.String)
			expected[key.ValueString()] = value.ValueString()
		}
	}
	actual := make(map[string]string)
	if array, ok := object["Labels"].([]interface{}); ok {
		for _, item := range array {
			label, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			key, _ := label["Key"].(string)
			if key == "" {
				continue
			}
			value, _ := label["Value"].(string)
			actual[key] = value
		}
	}
	for key, value := range expected {
		if got, ok := actual[key]; !ok || got != value {
			return false
		}
	}
	return true
}

// configLabelsToService converts the Terraform labels into the API shape.
func configLabelsToService(labels types.Set) []configLabel {
	if labels.IsNull() || labels.IsUnknown() {
		return nil
	}
	out := make([]configLabel, 0, len(labels.Elements()))
	for _, element := range labels.Elements() {
		object, ok := element.(types.Object)
		if !ok || object.IsNull() || object.IsUnknown() {
			continue
		}
		key, _ := object.Attributes()["key"].(types.String)
		value, _ := object.Attributes()["value"].(types.String)
		out = append(out, configLabel{
			Key:   key.ValueString(),
			Value: value.ValueString(),
		})
	}
	return out
}

// expandConfigLabels converts the Terraform labels into the API request shape.
func expandConfigLabels(labels []configLabel) []interface{} {
	out := make([]interface{}, 0, len(labels))
	for _, label := range labels {
		out = append(out, map[string]interface{}{
			"Key":   label.Key,
			"Value": label.Value,
		})
	}
	return out
}
