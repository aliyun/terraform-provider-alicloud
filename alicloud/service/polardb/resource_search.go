// Package polardb. This file implements the framework-native
// alicloud_polardb_search resource: the PolarDB Search engine AutoETL of one
// cluster database. The lifecycle contract comes from the CloudSpec Search
// model (polardb 2017-08-01): create is EnableSearchAutoETL, read is
// DescribeSearchAutoETLStatus, update is UpgradeSearchVersion through
// upgrade_policy, and delete is DisableSearchAutoETL. The resource identity
// follows the lifecycle keys the model's APIs send: DBClusterId together with
// DbName, joined as "<db_cluster_id>:<db_name>" the way
// alicloud_polardb_database joins its cluster-scoped identity.
package polardb

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const searchTypeName = "alicloud_polardb_search"

var (
	_ resource.Resource                = &searchResource{}
	_ resource.ResourceWithImportState = &searchResource{}
)

func NewSearchResource() resource.Resource {
	return &searchResource{}
}

type searchResource struct {
	fwadapt.ResourceBase
}

type searchResourceModel struct {
	Id             types.String   `tfsdk:"id"`
	Timeouts       timeouts.Value `tfsdk:"timeouts"`
	DBClusterId    types.String   `tfsdk:"db_cluster_id"`
	DbName         types.String   `tfsdk:"db_name"`
	UpgradePolicy  types.String   `tfsdk:"upgrade_policy"`
	RegionId       types.String   `tfsdk:"region_id"`
	Enabled        types.String   `tfsdk:"enabled"`
	EnabledAt      types.String   `tfsdk:"enabled_at"`
	CurrentCluster types.String   `tfsdk:"current_cluster"`
	SearchCluster  types.String   `tfsdk:"search_cluster"`
	FlinkCluster   types.String   `tfsdk:"flink_cluster"`
	Gdn            types.String   `tfsdk:"gdn"`
	LinkSummary    types.String   `tfsdk:"link_summary"`
}

func (r *searchResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = searchTypeName
}

func (r *searchResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a PolarDB Search AutoETL resource. The resource enables the Search engine AutoETL of one PolarDB cluster database, reports its status and upgrades the cluster Search version through upgrade_policy.",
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
				Description: "The ID of the Search AutoETL resource, in the format `<db_cluster_id>:<db_name>`.",
			},
			"db_cluster_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The ID of the PolarDB cluster the Search engine belongs to. It is the Search instance identity the CloudSpec model keys on.",
			},
			"db_name": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The database on the cluster whose Search AutoETL is managed. The enable, status and disable APIs all address the AutoETL by cluster and database.",
			},
			"upgrade_policy": schema.StringAttribute{
				Optional:    true,
				Description: "The Search version upgrade policy sent to UpgradeSearchVersion when this attribute changes. Removing it from the configuration does not downgrade the version.",
			},
			"region_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The region of the PolarDB cluster.",
			},
			"enabled": schema.StringAttribute{
				Computed:    true,
				Description: "Whether the Search AutoETL is enabled on the database.",
			},
			"enabled_at": schema.StringAttribute{
				Computed:    true,
				Description: "The time the Search AutoETL was enabled.",
			},
			"current_cluster": schema.StringAttribute{
				Computed:    true,
				Description: "The current PolarDB cluster information reported by the AutoETL status.",
			},
			"search_cluster": schema.StringAttribute{
				Computed:    true,
				Description: "The associated PolarSearch node information reported by the AutoETL status.",
			},
			"flink_cluster": schema.StringAttribute{
				Computed:    true,
				Description: "The Flink deployment information reported by the AutoETL status.",
			},
			"gdn": schema.StringAttribute{
				Computed:    true,
				Description: "The GDN information reported by the AutoETL status.",
			},
			"link_summary": schema.StringAttribute{
				Computed:    true,
				Description: "The AutoETL link summary reported by the status query.",
			},
		},
	}
}

// searchParseId splits the composite resource ID into the cluster and database
// keys the lifecycle APIs send. Exactly one separator is allowed, so a
// malformed ID never reaches an API as a silently wrong key.
func searchParseId(id string) (string, string, error) {
	cluster, database, found := strings.Cut(id, ":")
	if !found || cluster == "" || database == "" || strings.Contains(database, ":") {
		return "", "", fmt.Errorf("the Search AutoETL ID %q is not in the format <db_cluster_id>:<db_name>", id)
	}
	return cluster, database, nil
}

func (r *searchResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan searchResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, 10*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	dbClusterId := plan.DBClusterId.ValueString()
	dbName := plan.DbName.ValueString()
	if dbClusterId == "" || dbName == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: missing identity", searchTypeName),
			fmt.Sprintf("db_cluster_id and db_name are both required to address the Search AutoETL, got cluster %q database %q", dbClusterId, dbName),
		)
		return
	}

	// Persist the composite identity before the asynchronous wait so a timeout
	// still leaves the created AutoETL addressable by the next refresh. The
	// computed attributes stay null until the wait answers: state written on a
	// failed create must not carry unknown values.
	plan.Id = types.StringValue(searchResourceId(dbClusterId, dbName))
	plan.RegionId = types.StringValue(r.Meta().RegionId)
	plan.Enabled = types.StringNull()
	plan.EnabledAt = types.StringNull()
	plan.CurrentCluster = types.StringNull()
	plan.SearchCluster = types.StringNull()
	plan.FlinkCluster = types.StringNull()
	plan.Gdn = types.StringNull()
	plan.LinkSummary = types.StringNull()
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	if err := searchEnableAutoETL(opCtx, r.Meta(), dbClusterId, dbName, operationTimeout); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling EnableSearchAutoETL", searchTypeName),
			errs.WrapErrorf(err, "Creating %s: calling EnableSearchAutoETL for cluster %s database %s", searchTypeName, dbClusterId, dbName).Error(),
		)
		return
	}
	data, err := searchWaitForAutoETLEnabled(opCtx, r.Meta(), dbClusterId, dbName, "", time.Until(deadlineOf(opCtx)))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for the AutoETL to become enabled", searchTypeName),
			fmt.Sprintf("The Search AutoETL of cluster %s database %s did not report enabled within %s: %v", dbClusterId, dbName, operationTimeout, err),
		)
		return
	}
	// A policy configured at create time is sent as part of the create: the
	// state records upgrade_policy as the last policy handed to
	// UpgradeSearchVersion, so recording the configured value without sending
	// it would leave the plan without a difference and the policy would never
	// reach the cluster.
	if upgradePolicy := plan.UpgradePolicy.ValueString(); upgradePolicy != "" {
		if err := searchUpgradeVersion(opCtx, r.Meta(), dbClusterId, upgradePolicy, operationTimeout); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling UpgradeSearchVersion", searchTypeName),
				errs.WrapErrorf(err, "Creating %s: calling UpgradeSearchVersion for cluster %s", searchTypeName, dbClusterId).Error(),
			)
			return
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, searchResourceState(data, &plan))...)
}

func (r *searchResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state searchResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dbClusterId, dbName, err := searchParseId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing the ID", searchTypeName),
			err.Error(),
		)
		return
	}
	data, err := searchAutoETLStatus(ctx, r.Meta(), dbClusterId, dbName, "")
	if err != nil {
		if searchNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeSearchAutoETLStatus", searchTypeName),
			errs.WrapErrorf(err, "Reading %s: calling DescribeSearchAutoETLStatus for cluster %s database %s", searchTypeName, dbClusterId, dbName).Error(),
		)
		return
	}
	// The resource is the enabled AutoETL: a status that answers disabled means
	// the AutoETL was switched off outside Terraform, so the resource is gone.
	if !searchAutoETLEnabled(data) {
		resp.State.RemoveResource(ctx)
		return
	}
	state.DBClusterId = types.StringValue(dbClusterId)
	state.DbName = types.StringValue(dbName)
	// An imported state carries only the ID, so region_id is null there and is
	// filled from the client region the way create writes it; a recorded region
	// keeps its value, so a refresh never relocates the resource.
	if state.RegionId.IsNull() {
		state.RegionId = types.StringValue(r.Meta().RegionId)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, searchResourceState(data, &state))...)
}

func (r *searchResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state searchResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, 10*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	dbClusterId, dbName, err := searchParseId(plan.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: parsing the ID", searchTypeName),
			err.Error(),
		)
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	// upgrade_policy is the only updatable attribute: UpgradeSearchVersion runs
	// when it changes and is skipped otherwise, because the AutoETL itself was
	// already created and the identity attributes replace the resource.
	if !plan.UpgradePolicy.Equal(state.UpgradePolicy) {
		upgradePolicy := plan.UpgradePolicy.ValueString()
		if upgradePolicy != "" {
			if err := searchUpgradeVersion(opCtx, r.Meta(), dbClusterId, upgradePolicy, operationTimeout); err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Updating %s: calling UpgradeSearchVersion", searchTypeName),
					errs.WrapErrorf(err, "Updating %s: calling UpgradeSearchVersion for cluster %s", searchTypeName, dbClusterId).Error(),
				)
				return
			}
		}
	}
	data, err := searchAutoETLStatus(opCtx, r.Meta(), dbClusterId, dbName, "")
	if err != nil {
		if searchNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling DescribeSearchAutoETLStatus", searchTypeName),
			errs.WrapErrorf(err, "Updating %s: calling DescribeSearchAutoETLStatus for cluster %s database %s", searchTypeName, dbClusterId, dbName).Error(),
		)
		return
	}
	if !searchAutoETLEnabled(data) {
		resp.State.RemoveResource(ctx)
		return
	}
	// region_id is written once at create from the client region; an update
	// keeps the recorded region instead of rewriting it to the current client
	// region, which would silently relocate the resource on a region switch.
	plan.RegionId = state.RegionId
	resp.Diagnostics.Append(resp.State.Set(ctx, searchResourceState(data, &plan))...)
}

func (r *searchResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state searchResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, 10*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	dbClusterId, dbName, err := searchParseId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: parsing the ID", searchTypeName),
			err.Error(),
		)
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	disableErr := searchDisableAutoETL(opCtx, r.Meta(), dbClusterId, dbName, operationTimeout)
	if disableErr != nil && !searchNotFound(disableErr) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DisableSearchAutoETL", searchTypeName),
			errs.WrapErrorf(disableErr, "Deleting %s: calling DisableSearchAutoETL for cluster %s database %s", searchTypeName, dbClusterId, dbName).Error(),
		)
		return
	}
	// Delete mirrors create's waiter: the disable is only released once the
	// status answers disabled (a synchronous disable settles on the first
	// poll), so a destroy-then-recreate of the same cluster database never
	// races an in-flight disable against the next enable. A disable that
	// already answered the cluster gone skips the wait.
	if disableErr == nil {
		if err := searchWaitForAutoETLDisabled(opCtx, r.Meta(), dbClusterId, dbName, time.Until(deadlineOf(opCtx))); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: waiting for the AutoETL to become disabled", searchTypeName),
				fmt.Sprintf("The Search AutoETL of cluster %s database %s did not report disabled within %s: %v", dbClusterId, dbName, operationTimeout, err),
			)
			return
		}
	}
}

func (r *searchResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// searchResourceId joins the cluster and database keys into the resource ID.
func searchResourceId(dbClusterId, dbName string) string {
	return fmt.Sprintf("%s:%s", dbClusterId, dbName)
}

// deadlineOf returns the context deadline, or zero when none is set.
func deadlineOf(ctx context.Context) time.Time {
	deadline, _ := ctx.Deadline()
	return deadline
}

// searchResourceState maps the DescribeSearchAutoETLStatus data object onto the
// resource model. Response fields are read by their response key; a string
// that is present but empty stays "" instead of becoming null, and the
// timeouts block is carried over from the prior plan or state.
func searchResourceState(data map[string]interface{}, prior *searchResourceModel) searchResourceModel {
	str := func(key string) types.String {
		if value, ok := data[key]; ok {
			if text, isText := value.(string); isText {
				return types.StringValue(text)
			}
			if value == nil {
				return types.StringNull()
			}
			return types.StringValue(fmt.Sprint(value))
		}
		return types.StringNull()
	}
	next := searchResourceModel{
		Id:             prior.Id,
		Timeouts:       prior.Timeouts,
		DBClusterId:    prior.DBClusterId,
		DbName:         prior.DbName,
		UpgradePolicy:  prior.UpgradePolicy,
		RegionId:       prior.RegionId,
		Enabled:        str("enabled"),
		EnabledAt:      str("enabledAt"),
		CurrentCluster: str("currentCluster"),
		SearchCluster:  str("searchCluster"),
		FlinkCluster:   str("flinkCluster"),
		Gdn:            str("gdn"),
		LinkSummary:    str("linkSummary"),
	}
	return next
}
