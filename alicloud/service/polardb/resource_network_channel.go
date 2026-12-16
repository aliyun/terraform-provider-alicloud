package polardb

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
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
	networkChannelTypeName = "alicloud_polardb_network_channel"
	networkChannelTimeout  = 10 * time.Minute
	// A channel write lands on a cluster that runs a maintenance window of
	// tens of minutes once the cluster has gained the channel (observed past
	// 85 minutes), and the service refuses channel writes during the window.
	// The create and delete defaults therefore cover the observed window so the
	// default configuration can finish instead of timing out; the read keeps
	// the plain budget because it never has to outlast the window.
	networkChannelCreateTimeout = 90 * time.Minute
	networkChannelDeleteTimeout = 120 * time.Minute
)

// The service's answers can lag the write it applied, so the reads that confirm
// a create or a delete are polled for a bounded window.
var (
	networkChannelConfirmTimeout   = 60 * time.Second
	networkChannelReconcileTimeout = 30 * time.Second
	networkChannelPollInterval     = 3 * time.Second
	// A cluster's maintenance window lasts tens of minutes, so the wait for
	// the cluster to become operable polls far more sparsely than the confirm
	// windows do.
	networkChannelClusterPollInterval = 30 * time.Second
	// An import of a channel hidden by that maintenance window waits for the
	// cluster to become operable again. The budget is its own: the read
	// timeout the configuration carries does not reach the import, because
	// the imported state holds only the ID, and the observed windows already
	// run past an hour.
	networkChannelImportSettleTimeout = 90 * time.Minute
)

var (
	_ resource.Resource                = &networkChannelResource{}
	_ resource.ResourceWithImportState = &networkChannelResource{}
)

// NewNetworkChannelResource returns the PolarDB network channel resource.
func NewNetworkChannelResource() resource.Resource {
	return &networkChannelResource{}
}

type networkChannelResource struct {
	fwadapt.ResourceBase
}

type networkChannelResourceModel struct {
	Id                types.String   `tfsdk:"id"`
	Timeouts          timeouts.Value `tfsdk:"timeouts"`
	DBClusterId       types.String   `tfsdk:"db_cluster_id"`
	ChannelName       types.String   `tfsdk:"channel_name"`
	TargetDBClusterId types.String   `tfsdk:"target_db_cluster_id"`
	TargetIp          types.String   `tfsdk:"target_ip"`
	TargetPort        types.String   `tfsdk:"target_port"`
	Notes             types.String   `tfsdk:"notes"`
	VpcId             types.String   `tfsdk:"vpc_id"`
	SecurityGroupId   types.String   `tfsdk:"security_group_id"`
	ResourceGroupId   types.String   `tfsdk:"resource_group_id"`
	EniId             types.String   `tfsdk:"eni_id"`
	TargetType        types.String   `tfsdk:"target_type"`
	RegionId          types.String   `tfsdk:"region_id"`
}

// The service exposes no ModifyNetworkChannel, so every writable argument
// replaces the channel. Echoed arguments additionally keep the configured value
// on refresh because the read does not always carry them back.
var networkChannelNameRegex = regexp.MustCompile(`^[a-z0-9]([a-z0-9_]{0,62}[a-z0-9])?$`)

func (r *networkChannelResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = networkChannelTypeName
}

func (r *networkChannelResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	replaceEchoed := []planmodifier.String{stringplanmodifier.UseStateForUnknown(), stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{
		Description: "Provides a PolarDB Network Channel resource, which is the network channel of one cluster to a target database. The service exposes no update operation for a channel, so changing any argument destroys the channel and creates another one.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{Create: true, Read: true, Delete: true}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the resource. It is formatted as `<db_cluster_id>:<channel_name>`, or `<db_cluster_id>:<channel_name>:<vpc_id>` when the configuration sets the VPC; the ID carries the VPC only then, so the reads of the resource scope themselves the same way.",
				// The ID is composed of arguments that all replace the
				// resource, so a replacement plans an unknown ID: carrying the
				// prior ID into the plan would make the create register the
				// replacement under the identity of the channel it destroyed.
			},
			"db_cluster_id": schema.StringAttribute{
				Required:      true,
				Description:   "The ID of the source cluster that owns the channel.",
				PlanModifiers: replace,
			},
			"channel_name": schema.StringAttribute{
				Required:      true,
				Description:   "The name of the channel. It consists of lowercase letters, digits and underscores, starts and ends with a letter or a digit, and is at most 64 characters long. Together with `db_cluster_id` it identifies the channel, so a same-named channel on the cluster blocks the create.",
				PlanModifiers: replace,
				Validators: []validator.String{
					stringvalidator.RegexMatches(networkChannelNameRegex, "must consist of lowercase letters, digits and underscores, start and end with a letter or a digit, and be 1 to 64 characters long"),
				},
			},
			"target_db_cluster_id": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "The ID of the target cluster when the channel points at another PolarDB cluster. Mutually exclusive with `target_ip` and `target_port`.",
				PlanModifiers: replaceEchoed,
				// The read echoes every target argument back, so a refresh that
				// carries all of them would otherwise only be refused by the
				// service at apply time. The conflicts are checked while planning.
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("target_ip"), path.MatchRoot("target_port")),
				},
			},
			"target_ip": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "The IP address of the target database when the channel points at an external database. Mutually exclusive with `target_db_cluster_id`.",
				PlanModifiers: replaceEchoed,
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("target_db_cluster_id")),
				},
			},
			"target_port": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "The port of the target database when the channel points at an external database. Mutually exclusive with `target_db_cluster_id`.",
				PlanModifiers: replaceEchoed,
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("target_db_cluster_id")),
				},
			},
			"notes": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "The remarks of the channel.",
				PlanModifiers: replaceEchoed,
			},
			"vpc_id": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "The ID of the VPC the channel belongs to. The service does not report the VPC of every channel, so a channel whose VPC is not reported still matches a read that carries this argument. When the service does report VPCs and the same channel name exists in several VPCs of one cluster, include the VPC in the import ID so the read identifies one channel; same-named channels whose VPC is not reported cannot be told apart.",
				PlanModifiers: replaceEchoed,
			},
			"security_group_id": schema.StringAttribute{
				Optional:      true,
				Description:   "The ID of the security group the channel uses. The service does not return this argument, so it is kept as configured after creation and an import does not restore it.",
				PlanModifiers: replace,
			},
			"resource_group_id": schema.StringAttribute{
				Optional:      true,
				Description:   "The ID of the resource group the channel belongs to. The service does not return this argument, so it is kept as configured after creation and an import does not restore it.",
				PlanModifiers: replace,
			},
			"eni_id": schema.StringAttribute{
				Computed:      true,
				Description:   "The ID of the elastic network interface the service attaches to the channel, returned by the service.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"target_type": schema.StringAttribute{
				Computed:      true,
				Description:   "The type of the target, returned by the service.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"region_id": schema.StringAttribute{
				Computed:      true,
				Description:   "The region of the channel, returned by the service.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *networkChannelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan networkChannelResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiags := plan.Timeouts.Create(ctx, networkChannelCreateTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	dbClusterId := plan.DBClusterId.ValueString()
	channelName := plan.ChannelName.ValueString()
	vpcId := networkChannelPlanVpc(&plan)

	// Record what the cluster already holds before the write. The channel name
	// identifies the channel on the cluster, so a same-named channel found after
	// a failed create is only adopted when it was absent before the call.
	existing, existingErr := networkChannelFind(opCtx, r.Meta(), dbClusterId, channelName, vpcId)
	if existingErr == nil && existing != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: the channel already exists", networkChannelTypeName),
			fmt.Sprintf("DescribeNetworkChannel reports a channel named %s on cluster %s. Import it with `terraform import <resource address> %s` to manage it, or delete it before creating a new one. No channel was created by this call.", channelName, dbClusterId, networkChannelResourceId(dbClusterId, channelName, vpcId)),
		)
		return
	}

	var response map[string]interface{}
	var err error
	for {
		response, err = networkChannelRpcPostWithPolicy(opCtx, r.Meta(), networkChannelTypeName, "CreateNetworkChannel", networkChannelCreateRequest(&plan, r.Meta().RegionId), networkChannelWritePolicy())
		if err == nil {
			break
		}
		// The write was refused because the cluster is not operable: a cluster
		// in its maintenance window refuses channel writes, so the channel was
		// not created and there is nothing to reconcile. Wait for the cluster
		// to leave the window and try again, as the delete does; the operation
		// context bounds the whole wait and the refusal is reported when it
		// ends first.
		if !networkChannelClusterStatusDenied(err) {
			break
		}
		if !networkChannelAwaitClusterOperable(opCtx, r.Meta(), dbClusterId) {
			break
		}
	}
	if err != nil {
		if networkChannelUnconfirmedWrite(err) {
			// The request may have been applied even though the call failed. Reconcile
			// before reporting the failure: a channel the service created is otherwise
			// an orphan that a later retry can only reach through the preflight check.
			// The preflight read may itself have failed (existingErr != nil), so a
			// channel the reconcile shows now cannot be attributed to this create
			// with certainty. Its identity is kept anyway: the retry that would
			// reach the channel through the preflight refusal can only manage it
			// through a manual import, so the identity stays in state — the same
			// retention the other unconfirmed paths follow — and the diagnostics
			// disclose the uncertain attribution instead of dropping a channel
			// the service may hold.
			channel, findErr := networkChannelWaitForCreated(opCtx, r.Meta(), dbClusterId, channelName, vpcId, networkChannelReconcileTimeout)
			if findErr != nil {
				// The write's outcome is unknown and the reconcile window did not
				// show the channel, so the channel's identity stays in state no
				// matter how the reads answered — the same rule the accepted
				// write follows below: a channel the service created from
				// this write must not become an orphan a retry can only reach
				// through the preflight refusal. A later read settles the fate
				// either way: it enriches the channel, and a read whose absence
				// the service corroborates — the cluster gone, or its channel
				// list demonstrably reported without ours — removes the resource
				// from the state.
				corroborated, clusterErr := networkChannelAbsenceCorroborated(opCtx, r.Meta(), dbClusterId, channelName, vpcId)
				state := networkChannelStateFromObject(nil, &plan)
				state.Id = networkChannelStateId(dbClusterId, channelName, vpcId, plan.Id)
				if clusterErr != nil {
					resp.Diagnostics.AddError(
						fmt.Sprintf("Creating %s: the result of CreateNetworkChannel is unknown", networkChannelTypeName),
						fmt.Sprintf("The request may have been applied, but the channel named %s on cluster %s could not be read back within %s: %v, and the cluster's status could not be settled either: %v. The channel's identity is kept in state so it stays managed; refresh the resource to read it. The original error was: %v", channelName, dbClusterId, networkChannelReconcileTimeout, findErr, clusterErr, err),
					)
				} else if corroborated {
					resp.Diagnostics.AddWarning(
						fmt.Sprintf("Creating %s: the result of CreateNetworkChannel is unknown", networkChannelTypeName),
						fmt.Sprintf("The request may have been applied, but no channel named %s appears on cluster %s within %s and the service reports the cluster's channels with none of that name among them: %v. The channel's identity is kept in state from the unconfirmed write; refresh the resource — a read either enriches the channel or removes the resource on the same corroborated absence. The original error was: %v", channelName, dbClusterId, networkChannelReconcileTimeout, findErr, err),
					)
				} else {
					resp.Diagnostics.AddWarning(
						fmt.Sprintf("Creating %s: the result of CreateNetworkChannel is unknown", networkChannelTypeName),
						fmt.Sprintf("The request may have been applied, and DescribeNetworkChannel has not shown the channel named %s on cluster %s within %s: %v. The cluster may still be hiding the channel — a cluster that has just gained a channel runs a maintenance window in which the service hides its channels — so the channel's identity is kept in state from the unconfirmed write and a later read enriches it. The original error was: %v", channelName, dbClusterId, networkChannelReconcileTimeout, findErr, err),
					)
				}
				resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
				return
			}
			state := networkChannelStateFromObject(channel, &plan)
			state.Id = networkChannelStateId(dbClusterId, channelName, vpcId, plan.Id)
			// The preflight answer decides what the reconcile can claim: a
			// preflight that proved the channel absent attributes the channel
			// the reconcile shows to this create, and a preflight that failed
			// can only say the channel is present now and may have existed
			// before the call.
			attribution := fmt.Sprintf("a channel named %s that was absent before the call is present now", channelName)
			if existingErr != nil {
				attribution = fmt.Sprintf("a channel named %s is present now, and the read that preceded the call failed (%v), so it may have existed before the call", channelName, existingErr)
			}
			resp.Diagnostics.AddWarning(
				fmt.Sprintf("Creating %s: reconciled an unconfirmed result", networkChannelTypeName),
				fmt.Sprintf("CreateNetworkChannel failed with %v, but %s. Its identity is kept in state so it stays managed instead of becoming an orphan.", err, attribution),
			)
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateNetworkChannel", networkChannelTypeName),
			err.Error(),
		)
		return
	}
	// CreateNetworkChannel answers only with a RequestId; the state comes from
	// DescribeNetworkChannel.
	_ = response

	channel, findErr := networkChannelWaitForCreated(opCtx, r.Meta(), dbClusterId, channelName, vpcId, networkChannelConfirmTimeout)
	if findErr != nil {
		// The write was accepted, so its identity stays in state no matter how
		// the confirming read answered: a channel the service created must not
		// become an orphan, and not even an empty answer corroborated over the
		// cluster's channel list can overturn the acceptance. The cluster's
		// status answer was observed to be inconsistent with its channel
		// visibility around the window: one create answered Running while the
		// channel the accepted write had just created stayed hidden, and the
		// cluster entered its maintenance window right afterwards and refused
		// writes for tens of minutes (cluster pc-bp135su31542vrl6g,
		// 2026-12-03). The read that never showed the channel is therefore
		// reported as a warning, and a later read settles the fate either way:
		// outside the window it enriches the channel, and a read whose absence
		// the service corroborates — the cluster gone, or its channel list
		// demonstrably reported without ours — removes the resource from the
		// state. A cluster answer that cannot be read at all is an error, but
		// one that keeps the channel managed.
		corroborated, clusterErr := networkChannelAbsenceCorroborated(opCtx, r.Meta(), dbClusterId, channelName, vpcId)
		state := networkChannelStateFromObject(nil, &plan)
		state.Id = networkChannelStateId(dbClusterId, channelName, vpcId, plan.Id)
		if clusterErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: the channel was created but could not be confirmed", networkChannelTypeName),
				fmt.Sprintf("CreateNetworkChannel was accepted, but the channel named %s on cluster %s could not be read back within %s: %v, and the cluster's status could not be settled either: %v. The channel's identity is kept in state so it stays managed; refresh the resource to read it.", channelName, dbClusterId, networkChannelConfirmTimeout, findErr, clusterErr),
			)
		} else if corroborated {
			resp.Diagnostics.AddWarning(
				fmt.Sprintf("Creating %s: the channel was created but could not be confirmed", networkChannelTypeName),
				fmt.Sprintf("CreateNetworkChannel was accepted, but no channel named %s appears on cluster %s within %s and the service reports the cluster's channels with none of that name among them: %v. The channel's identity is kept in state from the accepted write; refresh the resource — a read outside the cluster's maintenance window either enriches it or removes the resource on the same corroborated absence.", channelName, dbClusterId, networkChannelConfirmTimeout, findErr),
			)
		} else {
			resp.Diagnostics.AddWarning(
				fmt.Sprintf("Creating %s: the channel was created but is not readable yet", networkChannelTypeName),
				fmt.Sprintf("CreateNetworkChannel was accepted, but DescribeNetworkChannel has not shown the channel named %s on cluster %s within %s: %v. The cluster is not Running yet — a cluster that has just gained a channel runs a maintenance window in which the service hides its channels — so the channel is kept in state from the create and a later read enriches it.", channelName, dbClusterId, networkChannelConfirmTimeout, findErr),
			)
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		return
	}
	state := networkChannelStateFromObject(channel, &plan)
	state.Id = networkChannelStateId(dbClusterId, channelName, vpcId, plan.Id)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// networkChannelReadResult records what the shared lookup proved about the
// channel.
type networkChannelReadResult int

const (
	// networkChannelReadFound means DescribeNetworkChannel returned the channel.
	networkChannelReadFound networkChannelReadResult = iota
	// networkChannelReadAbsent means the channel is gone: the owning cluster no
	// longer exists, or the service positively reports the cluster's channels
	// with no channel of that name among them.
	networkChannelReadAbsent
	// networkChannelReadUnsettled means the empty answer is inconclusive
	// because the cluster is not Running yet: its maintenance window can hide
	// the channels. The caller keeps the state until a later read settles the
	// fate.
	networkChannelReadUnsettled
)

// networkChannelResolve looks the channel up from the model's identity. Read
// and Update share it so the absence settlement lives in one place.
func (r *networkChannelResource) networkChannelResolve(ctx context.Context, model *networkChannelResourceModel) (map[string]interface{}, networkChannelReadResult, error) {
	dbClusterId, channelName, vpcId, err := networkChannelIdentity(model.Id.ValueString())
	if err != nil {
		return nil, networkChannelReadUnsettled, err
	}
	if vpcId == "" {
		vpcId = networkChannelPlanVpc(model)
	}
	channel, err := networkChannelFind(ctx, r.Meta(), dbClusterId, channelName, vpcId)
	if err != nil {
		// A missing cluster takes the channel with it. Only the verified
		// business code counts; any other failure keeps the diagnostics.
		if networkChannelClusterGone(err) {
			return nil, networkChannelReadAbsent, nil
		}
		return nil, networkChannelReadUnsettled, err
	}
	if channel != nil {
		return channel, networkChannelReadFound, nil
	}
	// An empty answer is not always a delete: a cluster that has just gained a
	// channel can hide it for the maintenance window, so the removal needs the
	// corroboration the shared absence proof requires.
	corroborated, err := networkChannelAbsenceCorroborated(ctx, r.Meta(), dbClusterId, channelName, vpcId)
	if err != nil {
		return nil, networkChannelReadUnsettled, err
	}
	if corroborated {
		return nil, networkChannelReadAbsent, nil
	}
	return nil, networkChannelReadUnsettled, nil
}

func (r *networkChannelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state networkChannelResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiags := state.Timeouts.Read(ctx, networkChannelTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	channel, result, err := r.networkChannelResolve(opCtx, &state)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", networkChannelTypeName),
			err.Error(),
		)
		return
	}
	if result == networkChannelReadAbsent {
		resp.State.RemoveResource(ctx)
		return
	}
	if result == networkChannelReadUnsettled {
		// A refresh that already carries the channel keeps its state until a
		// later read settles the fate. An import carries only the ID, so
		// answering with that skeleton would report a drift that is only the
		// maintenance window: wait for the cluster to become operable and ask
		// once more.
		if !state.DBClusterId.IsNull() {
			return
		}
		dbClusterId, channelName, vpcId, idErr := networkChannelIdentity(state.Id.ValueString())
		if idErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid resource ID", networkChannelTypeName),
				idErr.Error(),
			)
			return
		}
		if vpcId == "" {
			vpcId = networkChannelPlanVpc(&state)
		}
		// The imported state carries only the ID, but the ID already vouches for
		// the identity the read just queried with, so the skeleton state the
		// settle leaves must carry it too. Without it the next refresh sees a
		// null db_cluster_id, re-enters this import branch — each read up to the
		// import settle timeout — and a plan replaces the resource for its
		// missing Required arguments instead of waiting for the window to settle.
		state.DBClusterId = types.StringValue(dbClusterId)
		state.ChannelName = types.StringValue(channelName)
		// The imported state carries only the ID, so the accessor returns the
		// import settle default; a configured read value cannot reach this
		// branch because it means the state was created, not imported.
		settleTimeout, settleDiags := state.Timeouts.Read(ctx, networkChannelImportSettleTimeout)
		resp.Diagnostics.Append(settleDiags...)
		if resp.Diagnostics.HasError() {
			return
		}
		settleCtx, cancelSettle := context.WithTimeout(ctx, settleTimeout)
		defer cancelSettle()
		if !networkChannelAwaitClusterOperable(settleCtx, r.Meta(), dbClusterId) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: the channels of cluster %s are not readable yet", networkChannelTypeName, dbClusterId),
				fmt.Sprintf("DescribeNetworkChannel answers an empty list while cluster %s is not Running, and the cluster did not become operable again within %s. A fresh cluster runs a maintenance window for tens of minutes after a channel is created; retry the read after the window ends.", dbClusterId, settleTimeout),
			)
			return
		}
		channel, err = networkChannelFind(settleCtx, r.Meta(), dbClusterId, channelName, vpcId)
		if err != nil {
			// The cluster may disappear while the settle waits for it to become
			// operable. A missing cluster takes the channel with it — the same
			// rule the resolve lookup follows — so the import converges on the
			// absence instead of failing the read for a cluster that no longer
			// exists.
			if networkChannelClusterGone(err) {
				resp.State.RemoveResource(ctx)
				return
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s", networkChannelTypeName),
				err.Error(),
			)
			return
		}
		if channel == nil {
			// One empty answer after the cluster became operable settles the
			// absence through the shared proof: the corroboration read decides,
			// and an unsettled cluster keeps the imported identity in the state
			// — a channel the service still hides in its maintenance window
			// would otherwise fail the import it only needed to wait through —
			// and a later read settles the fate either way.
			corroborated, clusterErr := networkChannelAbsenceCorroborated(settleCtx, r.Meta(), dbClusterId, channelName, vpcId)
			if clusterErr != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Reading %s", networkChannelTypeName),
					clusterErr.Error(),
				)
				return
			}
			if corroborated {
				resp.State.RemoveResource(ctx)
				return
			}
		}
	}
	next := networkChannelStateFromObject(channel, &state)
	next.Id = state.Id
	// The import ID can carry the VPC the service does not echo for every
	// channel. Backfilling that segment keeps a configuration that sets the
	// same vpc_id from planning a replacement right after the import: the ID
	// vouches for the VPC the read just queried with, so the state carries it
	// when neither the echo nor the prior state did. An ID without the segment
	// leaves the attribute alone.
	if next.VpcId.IsNull() {
		if _, _, idVpc, idErr := networkChannelIdentity(state.Id.ValueString()); idErr == nil && idVpc != "" {
			next.VpcId = types.StringValue(idVpc)
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *networkChannelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan networkChannelResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state networkChannelResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Every identity and target argument carries RequiresReplace, so the only
	// in-place change the framework can plan is the timeouts block. An update
	// therefore refreshes the channel and keeps the planned timeouts; the
	// shared lookup keeps one absence settlement implementation for Read and
	// Update.
	channel, result, err := r.networkChannelResolve(ctx, &state)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s", networkChannelTypeName),
			err.Error(),
		)
		return
	}
	if result == networkChannelReadAbsent {
		// The framework's Update contract requires a non-null state or an
		// error: an update that emptied the state makes the framework answer
		// "Missing Resource State After Update", a provider-bug diagnostic that
		// points at the provider instead of the absent channel. Removing the
		// resource from the state belongs to Read's absence settlement, so the
		// update reports the absence and leaves the prior state for that
		// settlement instead.
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: the channel is gone", networkChannelTypeName),
			fmt.Sprintf("The channel behind ID %s no longer exists, so there is nothing to update. Refresh the state — the read removes the resource once the absence is corroborated — and apply again to recreate the channel.", state.Id.ValueString()),
		)
		return
	}
	if result == networkChannelReadUnsettled {
		// The cluster may still be hiding the channel: keep the prior state and
		// take the planned timeouts so the apply is not rejected for an empty
		// refresh.
		next := state
		next.Timeouts = plan.Timeouts
		resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
		return
	}
	next := networkChannelStateFromObject(channel, &plan)
	next.Id = state.Id
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *networkChannelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state networkChannelResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiags := state.Timeouts.Delete(ctx, networkChannelDeleteTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	dbClusterId, channelName, vpcId, err := networkChannelIdentity(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: invalid resource ID", networkChannelTypeName),
			err.Error(),
		)
		return
	}
	if vpcId == "" {
		// Read scopes its lookup with the state's vpc_id when the ID carries no
		// VPC segment — the service assigns and echoes a VPC the configuration
		// never set, so a refreshed state can carry one the two-segment ID does
		// not. The delete and its confirming read use the same identity domain:
		// without the scope, a same-named channel of another VPC on the same
		// cluster could be deleted or confirmed instead.
		vpcId = networkChannelPlanVpc(&state)
	}
	request := map[string]interface{}{
		"RegionId":    r.Meta().RegionId,
		"DBClusterId": dbClusterId,
		"ChannelName": channelName,
		"ClientToken": helper.BuildClientToken("DeleteNetworkChannel"),
	}
	if vpcId != "" {
		request["VpcId"] = vpcId
	}
	if resourceGroupId := state.ResourceGroupId.ValueString(); resourceGroupId != "" {
		request["ResourceGroupId"] = resourceGroupId
	}
	if err := networkChannelDelete(opCtx, r.Meta(), dbClusterId, channelName, vpcId, request); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteNetworkChannel", networkChannelTypeName),
			err.Error(),
		)
	}
}

// networkChannelDelete removes the channel and confirms its absence. The
// service refuses the write with OperationDenied.DBClusterStatus while the
// owning cluster is not operable — a fresh cluster runs a maintenance window
// for tens of minutes — and it hides the cluster's channels in that window, so
// both the write and the confirming read wait for the cluster to settle within
// the operation's deadline instead of failing the destroy while the window
// lasts.
func networkChannelDelete(ctx context.Context, client *connectivity.AliyunClient, dbClusterId, channelName, vpcId string, request map[string]interface{}) error {
	for {
		_, err := networkChannelRpcPostWithPolicy(ctx, client, networkChannelTypeName, "DeleteNetworkChannel", request, networkChannelWritePolicy())
		if err == nil {
			// The delete answer is only an acceptance: poll until the channel
			// no longer appears, so dependent resources are not released while
			// it still exists. The confirmation runs inside the lifecycle
			// delete budget the caller's context carries — a cluster in its
			// maintenance window hides the channel for tens of minutes, and the
			// delete the service accepted must keep converging through that
			// window instead of failing on a confirm window of its own.
			return networkChannelWaitForDeleted(ctx, client, dbClusterId, channelName, vpcId)
		}
		// The cluster that owns the channel is gone, so the channel is gone
		// with it: the delete is idempotently done. Only the verified business
		// code for a missing cluster counts; other failures keep the error.
		if networkChannelClusterGone(err) {
			return nil
		}
		if !networkChannelClusterStatusDenied(err) {
			// A previous attempt or an outside actor may have removed the
			// channel already; confirm the absence before reporting the
			// failure. The confirming read needs the same proof a
			// state-removing read requires: a cluster in its maintenance
			// window hides its channels, so only a settled absence — the
			// cluster gone, or its channel list reporting the removal —
			// completes the destroy; the write's own failure is reported
			// instead of a completion nothing vouches for.
			channel, findErr := networkChannelFind(ctx, client, dbClusterId, channelName, vpcId)
			if findErr == nil && channel == nil {
				if corroborated, clusterErr := networkChannelAbsenceCorroborated(ctx, client, dbClusterId, channelName, vpcId); clusterErr == nil && corroborated {
					return nil
				}
			}
			// The cluster may also have disappeared between the delete and the
			// confirming read, which removes the channel the same way.
			if networkChannelClusterGone(findErr) {
				return nil
			}
			return err
		}
		// The write was refused because the cluster is not operable yet, so the
		// channel still exists. Wait for the cluster to leave the window and
		// try again; the operation context bounds the whole wait.
		if !networkChannelAwaitClusterOperable(ctx, client, dbClusterId) {
			return err
		}
	}
}

// networkChannelAwaitClusterOperable waits until the owning cluster is gone or
// Running, the statuses in which its channel answers settle the channel's
// fate. It reports false when the operation context ended first, leaving the
// refused write to be reported.
func networkChannelAwaitClusterOperable(ctx context.Context, client *connectivity.AliyunClient, dbClusterId string) bool {
	for {
		if status, found, err := networkChannelClusterStatus(ctx, client, dbClusterId); err == nil {
			if !found || status == networkChannelStableClusterStatus {
				return true
			}
		}
		if ctx.Err() != nil {
			return false
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(networkChannelClusterPollInterval):
		}
	}
}

func (r *networkChannelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// networkChannelIdentity splits the resource ID. The ID is
// `<db_cluster_id>:<channel_name>` or `<db_cluster_id>:<channel_name>:<vpc_id>`;
// the optional third part narrows the read when one cluster carries same-named
// channels in several VPCs.
func networkChannelIdentity(id string) (dbClusterId, channelName, vpcId string, err error) {
	parts := strings.Split(id, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return "", "", "", fmt.Errorf("the ID must be <db_cluster_id>:<channel_name> or <db_cluster_id>:<channel_name>:<vpc_id>, got %q", id)
	}
	dbClusterId, channelName, vpcId = parts[0], parts[1], ""
	if len(parts) == 3 {
		vpcId = parts[2]
	}
	if dbClusterId == "" || channelName == "" {
		return "", "", "", fmt.Errorf("the ID must carry a non-empty db_cluster_id and channel_name, got %q", id)
	}
	return dbClusterId, channelName, vpcId, nil
}

// networkChannelResourceId formats the import ID hint for a channel.
func networkChannelResourceId(dbClusterId, channelName, vpcId string) string {
	if vpcId != "" {
		return fmt.Sprintf("%s:%s:%s", dbClusterId, channelName, vpcId)
	}
	return fmt.Sprintf("%s:%s", dbClusterId, channelName)
}

// networkChannelStateId keeps the ID the state already carries and formats one
// for a freshly created channel. The ID carries the VPC only when the
// configuration set it, so later reads scope themselves the same way.
func networkChannelStateId(dbClusterId, channelName, vpcId string, prior types.String) types.String {
	if !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() != "" {
		return prior
	}
	return types.StringValue(networkChannelResourceId(dbClusterId, channelName, vpcId))
}

// networkChannelPlanVpc returns the configured VPC, or an empty string when the
// configuration leaves the VPC to the service.
func networkChannelPlanVpc(model *networkChannelResourceModel) string {
	if model.VpcId.IsNull() || model.VpcId.IsUnknown() {
		return ""
	}
	return model.VpcId.ValueString()
}

// networkChannelCreateRequest builds the CreateNetworkChannel request from the
// plan. The ClientToken makes a replay after a lost response an idempotent
// no-op, so a retry cannot create a second channel.
func networkChannelCreateRequest(plan *networkChannelResourceModel, regionId string) map[string]interface{} {
	request := map[string]interface{}{
		"RegionId":    regionId,
		"DBClusterId": plan.DBClusterId.ValueString(),
		"ChannelName": plan.ChannelName.ValueString(),
		"ClientToken": helper.BuildClientToken("CreateNetworkChannel"),
	}
	for field, value := range map[string]types.String{
		"TargetDBClusterId": plan.TargetDBClusterId,
		"TargetIp":          plan.TargetIp,
		"TargetPort":        plan.TargetPort,
		"Notes":             plan.Notes,
		"VpcId":             plan.VpcId,
		"SecurityGroupId":   plan.SecurityGroupId,
		"ResourceGroupId":   plan.ResourceGroupId,
	} {
		if !value.IsNull() && !value.IsUnknown() && value.ValueString() != "" {
			request[field] = value.ValueString()
		}
	}
	return request
}

// networkChannelStateFromObject maps one flattened channel to the resource
// model. An echoed argument whose answer is absent or empty keeps the known
// value the configuration carried, empty string included: the read does not
// always echo every argument, and writing null over a configured value would
// plan a replacement on every refresh — or, for an explicitly configured empty
// string, fail the apply's plan-versus-state consistency check. The service
// never returns `security_group_id` or `resource_group_id`, so they keep the
// configured value.
func networkChannelStateFromObject(object map[string]interface{}, prior *networkChannelResourceModel) networkChannelResourceModel {
	return networkChannelResourceModel{
		Id:                prior.Id,
		DBClusterId:       networkChannelEchoString(object["db_cluster_id"], prior.DBClusterId),
		ChannelName:       networkChannelEchoString(object["channel_name"], prior.ChannelName),
		TargetDBClusterId: networkChannelEchoString(object["target_db_cluster_id"], prior.TargetDBClusterId),
		TargetIp:          networkChannelEchoString(object["target_ip"], prior.TargetIp),
		TargetPort:        networkChannelEchoString(object["target_port"], prior.TargetPort),
		Notes:             networkChannelEchoString(object["notes"], prior.Notes),
		VpcId:             networkChannelEchoString(object["vpc_id"], prior.VpcId),
		EniId:             networkChannelObjectString(object["eni_id"]),
		TargetType:        networkChannelObjectString(object["target_type"]),
		RegionId:          networkChannelObjectString(object["region_id"]),
		SecurityGroupId:   prior.SecurityGroupId,
		ResourceGroupId:   prior.ResourceGroupId,
		Timeouts:          prior.Timeouts,
	}
}

// networkChannelEchoString reads an echoed field, falling back to the value the
// configuration carried when the answer is absent or empty. A prior value that
// is known is kept as it is, empty string included: an explicitly configured
// empty string is a known plan value, and replacing it with null would make the
// apply report an inconsistent result after the service echoes the empty notes
// back. A prior that is null or unknown (the argument was left out or is still
// computed) stays null, so the read keeps adopting whatever the service knows.
func networkChannelEchoString(raw interface{}, prior types.String) types.String {
	if text, ok := raw.(string); ok && text != "" {
		return types.StringValue(text)
	}
	if !prior.IsNull() && !prior.IsUnknown() {
		return prior
	}
	return types.StringNull()
}

// networkChannelObjectString reads a computed field that only the service
// provides.
func networkChannelObjectString(raw interface{}) types.String {
	if text, ok := raw.(string); ok && text != "" {
		return types.StringValue(text)
	}
	return types.StringNull()
}

// networkChannelWaitForCreated polls DescribeNetworkChannel until the channel
// appears. Only a channel that appears ends the wait: an empty answer does not
// prove the channel is absent — a cluster in its maintenance window hides the
// channels it holds — so the poll continues to the deadline, and the deadline
// or a cancelled context returns the read that never succeeded.
func networkChannelWaitForCreated(ctx context.Context, client *connectivity.AliyunClient, dbClusterId, channelName, vpcId string, window time.Duration) (map[string]interface{}, error) {
	deadline := time.Now().Add(window)
	var lastErr error
	for {
		channel, err := networkChannelFind(ctx, client, dbClusterId, channelName, vpcId)
		if err == nil {
			if channel != nil {
				return channel, nil
			}
		} else {
			lastErr = err
		}
		if ctx.Err() != nil || !time.Now().Before(deadline) {
			break
		}
		select {
		case <-ctx.Done():
			continue
		case <-time.After(networkChannelPollInterval):
		}
	}
	if lastErr != nil {
		return nil, fmt.Errorf("the last read failed: %w", lastErr)
	}
	return nil, fmt.Errorf("the channel did not appear in DescribeNetworkChannel within %s", window)
}

// networkChannelWaitForDeleted polls until the service settles the channel's
// absence — the same proof a state-removing read requires: the owning cluster
// is gone, or DescribeNetworkChannel without the name filter settles the
// cluster's channels (reporting them without this one, or reporting the
// cluster holds none at all — the honest empty list the only channel's delete
// leaves behind, review_d3f50489 F-02). A cluster that is not Running — the
// maintenance window a write triggers — is waited for inside the caller's
// context, which carries the lifecycle delete budget: the delete the service
// accepted owes the whole budget before the destroy reports failure, and the
// failure keeps the channel in state for a retry.
func networkChannelWaitForDeleted(ctx context.Context, client *connectivity.AliyunClient, dbClusterId, channelName, vpcId string) error {
	var lastErr error
	unprovenEmpty := false
	for {
		channel, err := networkChannelFind(ctx, client, dbClusterId, channelName, vpcId)
		if err != nil {
			// A read that failed on its own — not on the budget's own end — is
			// the failure reported at the budget's end; the context error of an
			// expired budget is the budget talking, not a read failure.
			if lastErr == nil && ctx.Err() == nil {
				lastErr = err
			}
		} else {
			// A successful read supersedes any earlier read failure.
			lastErr = nil
		}
		if err == nil && channel == nil {
			corroborated, clusterErr := networkChannelAbsenceCorroborated(ctx, client, dbClusterId, channelName, vpcId)
			switch {
			case clusterErr != nil:
				lastErr = clusterErr
			case corroborated:
				return nil
			case !networkChannelAwaitClusterOperable(ctx, client, dbClusterId):
				lastErr = fmt.Errorf("DescribeNetworkChannel answers an empty list while cluster %s is not operable and the cluster never became operable again before the delete budget ended", dbClusterId)
			default:
				// The cluster was not Running when the corroboration asked but
				// became operable by the time the wait asked — a transition in
				// flight. The next iteration settles the absence either way
				// (gone or Running); this only marks that the last observation
				// was an empty answer whose status had not settled yet, so a
				// budget that ends right now reports the unsettled state
				// instead of claiming the channel is still present.
				unprovenEmpty = true
			}
		} else if err == nil {
			// The channel is back in the answer; any earlier unproven empty
			// spell no longer describes the current observation.
			unprovenEmpty = false
		}
		// The cluster may disappear while the delete is being confirmed; the
		// channel cannot exist without it, so the delete has converged.
		if networkChannelClusterGone(err) {
			return nil
		}
		if ctx.Err() != nil {
			break
		}
		select {
		case <-ctx.Done():
			continue
		case <-time.After(networkChannelPollInterval):
		}
	}
	if unprovenEmpty {
		unproven := fmt.Errorf("the service accepted the delete of channel %s on cluster %s but the absence was not settled before the delete budget ended: DescribeNetworkChannel answered empty while the cluster's status was still settling; the channel stays in state — re-run terraform destroy, or verify the channel on the cluster and remove the resource from the state once it is gone", channelName, dbClusterId)
		if lastErr != nil {
			return fmt.Errorf("%w; the last read failed: %w", unproven, lastErr)
		}
		return unproven
	}
	if lastErr != nil {
		return fmt.Errorf("the channel named %s on cluster %s did not disappear from DescribeNetworkChannel before the delete budget ended; the last read failed: %w", channelName, dbClusterId, lastErr)
	}
	return fmt.Errorf("the channel named %s on cluster %s is still present in DescribeNetworkChannel", channelName, dbClusterId)
}
