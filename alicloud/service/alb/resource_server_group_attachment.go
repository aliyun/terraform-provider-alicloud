package alb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const serverGroupAttachmentTypeName = "alicloud_alb_server_group_attachment"

// serverGroupAttachmentDefaultTimeout bounds each write plus its confirmation wait.
const serverGroupAttachmentDefaultTimeout = 5 * time.Minute

// serverGroupAttachmentQueryTimeout caps a single ListServerGroupServers round trip.
const serverGroupAttachmentQueryTimeout = 1 * time.Minute

// serverGroupAttachmentRetryableCodes are the ALB busy answers shared by the add,
// attribute update and remove calls; they join the write policy's own transient classifier.
// ResourceInConfiguring covers AddServersToServerGroup, UpdateServerGroupServersAttribute
// and RemoveServersFromServerGroup; ResourceInConfiguring.BackendServer additionally
// appears on RemoveServersFromServerGroup while the backend server is still converging.
var serverGroupAttachmentRetryableCodes = []string{"SystemBusy", "IdempotenceProcessing", "IncorrectStatus.ServerGroup", "ResourceInConfiguring", "ResourceInConfiguring.BackendServer"}

// serverGroupAttachmentWriteUncertain reports whether a failed AddServersToServerGroup
// attempt cannot prove that the add was not applied. A decodable 4xx business
// refusal, an undecodable 3xx/4xx rejection (ErrRpcRejectedResponse) and a
// throttling answer are pre-execution refusals: the service did not change the
// server group. A transport level failure, a transient infrastructure answer, a
// 5xx and any of the retried busy codes leave the outcome unknown, and so does a
// response whose body could not be decoded (ErrUnreadableResponse) even when its
// 2xx status classifies the error as non-retryable. The caller must consult this
// per attempt: the retry chain may end with a definite 4xx refusal that erases an
// earlier ambiguous answer, and only the recorded fact preserves the distinction.
func serverGroupAttachmentWriteUncertain(err error, extra func(error) bool) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, connectivity.ErrUnreadableResponse) {
		return true
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		// A transport level failure (dial, TLS, reset or timeout) never proves
		// the request was not applied. It is detected by type rather than by
		// the scheme dependent message, so an http test endpoint behaves like
		// the https endpoint used in production.
		return true
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		// RetryWithPolicy abandons the in-flight attempt and returns the
		// operation context's own error bare when the deadline or a
		// cancellation ends the wait. The abandoned call keeps running and may
		// still land on the service, and this bare error never passes through
		// the closure's per-attempt classification: ClassifyRetryError reads it
		// as non-retryable, which says nothing about whether the write was
		// applied. A deadline wrapped in a transport error is already covered
		// by the branch above.
		return true
	}
	switch helper.ClassifyRetryError(err, extra) {
	case helper.RetryClassTransientInfra, helper.RetryClassServer5xx, helper.RetryClassCustom:
		return true
	default:
		return false
	}
}

// serverGroupAttachmentStatusAvailable is the terminal add state of a backend
// server; the ListServerGroupServers contract reports Adding, Configuring and
// Removing while a change is still in flight.
const serverGroupAttachmentStatusAvailable = "Available"

var (
	_ resource.Resource                   = &serverGroupAttachmentResource{}
	_ resource.ResourceWithImportState    = &serverGroupAttachmentResource{}
	_ resource.ResourceWithValidateConfig = &serverGroupAttachmentResource{}
	_ resource.ResourceWithModifyPlan     = &serverGroupAttachmentResource{}
)

func NewServerGroupAttachmentResource() resource.Resource {
	return &serverGroupAttachmentResource{}
}

type serverGroupAttachmentResource struct {
	fwadapt.ResourceBase
}

// serverGroupAttachmentResourceModel is the plan/state model of one backend server
// attached to one ALB server group.
type serverGroupAttachmentResourceModel struct {
	Id              types.String   `tfsdk:"id"`
	Timeouts        timeouts.Value `tfsdk:"timeouts"`
	ServerGroupId   types.String   `tfsdk:"server_group_id"`
	ServerId        types.String   `tfsdk:"server_id"`
	ServerIp        types.String   `tfsdk:"server_ip"`
	ServerType      types.String   `tfsdk:"server_type"`
	Port            types.Int64    `tfsdk:"port"`
	Weight          types.Int64    `tfsdk:"weight"`
	Description     types.String   `tfsdk:"description"`
	RemoteIpEnabled types.Bool     `tfsdk:"remote_ip_enabled"`
	Status          types.String   `tfsdk:"status"`
}

// serverGroupAttachmentId identifies one backend server entry inside one server
// group; its String form is the resource ID.
type serverGroupAttachmentId struct {
	serverGroupId string
	serverId      string
	serverIp      string
	serverType    string
	port          int64
}

func (id serverGroupAttachmentId) String() string {
	return fmt.Sprintf("%s_%s_%s_%s_%d", id.serverGroupId, id.serverId, id.serverIp, id.serverType, id.port)
}

// parseServerGroupAttachmentId splits the resource ID back into its parts. The
// underscore only reliably delimits the parts that cannot contain one: a server
// group ID is an sgp-… identifier, and the trailing server IP, server type and
// port never carry underscores either. The server ID in the middle is free
// form — the Function Compute ARN of an Fc backend names a function whose name
// may contain underscores — so it is taken as the whole span between the server
// group ID and the three trailing parts instead of a single split field.
func parseServerGroupAttachmentId(resourceId string) (serverGroupAttachmentId, error) {
	id := serverGroupAttachmentId{}
	groupEnd := strings.Index(resourceId, "_")
	if groupEnd < 0 {
		return id, fmt.Errorf("invalid resource ID %q: no underscore after the server group ID", resourceId)
	}
	id.serverGroupId = resourceId[:groupEnd]
	rest := resourceId[groupEnd+1:]
	portStart := strings.LastIndex(rest, "_")
	if portStart < 0 {
		return id, fmt.Errorf("invalid resource ID %q: no underscore before the port part", resourceId)
	}
	port, err := strconv.ParseInt(rest[portStart+1:], 10, 64)
	if err != nil {
		return id, fmt.Errorf("invalid resource ID %q: invalid port part %q", resourceId, rest[portStart+1:])
	}
	id.port = port
	rest = rest[:portStart]
	typeStart := strings.LastIndex(rest, "_")
	if typeStart < 0 {
		return id, fmt.Errorf("invalid resource ID %q: no underscore before the server type part", resourceId)
	}
	id.serverType = rest[typeStart+1:]
	rest = rest[:typeStart]
	serverEnd := strings.LastIndex(rest, "_")
	if serverEnd < 0 {
		return id, fmt.Errorf("invalid resource ID %q: no underscore before the server IP part", resourceId)
	}
	id.serverIp = rest[serverEnd+1:]
	id.serverId = rest[:serverEnd]
	if id.serverGroupId == "" {
		return id, fmt.Errorf("invalid resource ID %q: empty server group ID", resourceId)
	}
	if id.serverId == "" {
		return id, fmt.Errorf("invalid resource ID %q: empty server ID", resourceId)
	}
	return id, nil
}

func (r *serverGroupAttachmentResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = serverGroupAttachmentTypeName
}

func (r *serverGroupAttachmentResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Attaches one backend server to an ALB server group and manages its weight and description in place. Every identity argument change reattaches the server. It only manages the single server it describes, and must not be combined with the servers block of alicloud_alb_server_group on the same server group.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The resource ID in format `<server_group_id>_<server_id>_<server_ip>_<server_type>_<port>`.",
			},
			"server_group_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The ID of the ALB server group that the backend server is attached to.",
			},
			"server_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The ID of the backend server: an ECS instance ID, ENI ID, ECI instance ID, IP address or Function Compute ARN depending on server_type.",
			},
			"server_ip": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					// Terraform core hands an unset Optional+Computed attribute
					// to the provider as unknown on update, so a plain
					// RequiresReplace would compare unknown against the state
					// and demand a reattach of every in-place update. The
					// settled value is carried over instead, and only a
					// configured change reattaches.
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplaceIfConfigured(),
				},
				Description: "The IP address of the backend server. Defaults to server_id when server_type is Ip; the assigned value is read back for the other types that carry one.",
			},
			"server_type": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("Ecs", "Eni", "Eci", "Ip", "Fc"),
				},
				Description: "The type of the backend server. Valid values: `Ecs`, `Eni`, `Eci`, `Ip` and `Fc`.",
			},
			"port": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Int64{
					// See server_ip: an unset port arrives unknown on update
					// and must not look like a change; a Fc backend never
					// configures a port, so its carried-over state settles the
					// plan instead of forcing a reattach.
					int64planmodifier.UseStateForUnknown(),
					int64planmodifier.RequiresReplaceIfConfigured(),
				},
				Validators: []validator.Int64{
					int64validator.Between(1, 65535),
				},
				Description: "The port of the backend server. Required when server_type is not `Fc`, and not used by `Fc` backends.",
			},
			"weight": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				Validators: []validator.Int64{
					int64validator.Between(0, 100),
				},
				Description: "The weight of the backend server. Valid values: `0` to `100`. Default value: `100`. Not used by `Fc` backends.",
			},
			"description": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(2, 256),
				},
				Description: "The description of the backend server, 2 to 256 characters in length. Once set it cannot be cleared: the API rejects empty values, only non-empty updates are applied, and removing the argument from the configuration keeps the current description.",
			},
			"remote_ip_enabled": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Bool{
					// See server_ip: the read-back value carries over when the
					// argument is left out, and only a configured change
					// reattaches.
					boolplanmodifier.UseStateForUnknown(),
					boolplanmodifier.RequiresReplaceIfConfigured(),
				},
				Description: "Specifies whether remote IP preservation is enabled for the backend server. It takes effect only when server_type is Ip: for the other server types the server group always reports it as false, and setting it to true with a non-Ip server_type is rejected at plan time. Changing it reattaches the server.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The add state of the backend server: `Adding`, `Available`, `Configuring` or `Removing`. Create and update wait for the entry to settle before reporting, while a read reports the status the server group list returns at that moment.",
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

// serverGroupAttachmentRejectFcArguments reports the arguments that the Function
// Compute backend contract reserves for the server group. The add of an Fc
// server sends neither a server IP, a port nor a weight, and
// ListServerGroupServers reports no server IP for the entry, so a configured
// server_ip builds a resource ID the list can never match back: the attachment
// stops reconciling and the backend drifts out of management. The server type is
// passed by the caller because ValidateConfig reads it from the configuration
// while Create and ModifyPlan settle it from the plan.
func serverGroupAttachmentRejectFcArguments(serverType string, model *serverGroupAttachmentResourceModel, diagnostics *diag.Diagnostics) {
	if serverType != "Fc" {
		return
	}
	if !model.ServerIp.IsNull() && !model.ServerIp.IsUnknown() {
		diagnostics.AddAttributeError(path.Root("server_ip"), "Invalid server_ip", "server_ip must not be set when server_type is Fc: function compute backends are attached by their ARN alone and the server group reports no server IP for them, so a configured server_ip can never be matched back and the attachment drifts out of management.")
	}
	if !model.Port.IsNull() && !model.Port.IsUnknown() {
		diagnostics.AddAttributeError(path.Root("port"), "Invalid port", "port must not be set when server_type is Fc: function compute backends are attached without a port.")
	}
	if !model.Weight.IsNull() && !model.Weight.IsUnknown() {
		diagnostics.AddAttributeError(path.Root("weight"), "Invalid weight", "weight must not be set when server_type is Fc: function compute backends are attached without a weight.")
	}
}

// serverGroupAttachmentRejectRemoteIpEnabled refuses a remote_ip_enabled of
// true for every backend but Ip. The add contract accepts the argument for
// ServerType Ip only, and ListServerGroupServers always reports false for the
// other backends, so a configured true never converges: the reattach its plan
// modifier schedules detaches the live backend server first, the re-add
// repeats the same configuration, and the next plan asks for the replacement
// all over again — an existing binding is even detached before the re-add can
// be refused. An explicit false matches the value the server group reports for
// non Ip backends and stays valid. The server type is passed by the caller
// because ValidateConfig reads it from the configuration while Create and
// ModifyPlan settle it from the plan; an unsettled (empty) server type is left
// to the caller that can settle it.
func serverGroupAttachmentRejectRemoteIpEnabled(serverType string, model *serverGroupAttachmentResourceModel, diagnostics *diag.Diagnostics) {
	if serverType == "" || serverType == "Ip" {
		return
	}
	if !model.RemoteIpEnabled.IsNull() && !model.RemoteIpEnabled.IsUnknown() && model.RemoteIpEnabled.ValueBool() {
		diagnostics.AddAttributeError(path.Root("remote_ip_enabled"), "Invalid remote_ip_enabled", fmt.Sprintf("remote_ip_enabled must not be set to true when server_type is %s: remote IP preservation takes effect only for Ip backends and the server group always reports it as false for the other server types, so a configured true would reattach the server on every apply without ever converging. Leave remote_ip_enabled out, or set it to false.", serverType))
	}
}

// serverGroupAttachmentRequirePort refuses a non Fc configuration that leaves
// the port out. The port is part of the backend identity — the resource ID and
// the add request both carry it — so a configuration that never spells it out
// cannot describe the backend it manages: the port has no computed source to
// settle from, and the apply-side fallback would fail the apply only after the
// identity change the missing port schedules already destroyed the old binding
// — an existing Fc binding replaced by an Ip or Ecs one is detached before the
// re-add is refused. Only a null port is refused: an unknown port — a dynamic
// expression — settles before the apply and stays valid. The server type is
// passed by the caller because ValidateConfig reads it from the configuration
// while ModifyPlan settles it from the plan; the model is the configuration.
func serverGroupAttachmentRequirePort(serverType string, model *serverGroupAttachmentResourceModel, diagnostics *diag.Diagnostics) {
	if serverType == "" || serverType == "Fc" {
		return
	}
	if model.Port.IsNull() {
		diagnostics.AddAttributeError(path.Root("port"), "Missing port", fmt.Sprintf("port is required when server_type is %s: only Fc backends are attached without a port. Add the port to the configuration — a binding switched to %s without one is detached before the re-add fails.", serverType, serverType))
	}
}

// ValidateConfig refuses an Fc configuration that spells out any of the
// arguments the Function Compute backend contract leaves to the server group,
// a remote_ip_enabled of true on every backend but Ip, and a non Fc
// configuration that leaves the port out. The refusal lands inside terraform
// plan, before any write request can leave: on an existing Fc binding, the
// port's reattach plan modifier would otherwise plan a detach of the live
// backend first, and the create-side check would only refuse the rebuild after
// the backend is already removed; a configured server_ip, refused only at
// create time today, builds an identity the list can never match back and the
// attachment drifts out of management. A remote_ip_enabled of true never
// converges on a non Ip backend — the list always reports false — so the plan
// its modifier requires would reattach the server on every apply. A non Fc
// configuration without a port has no computed source to settle the port from
// either: the create-side check would fail the apply the same late, after the
// change already detached the old binding.
func (r *serverGroupAttachmentResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config serverGroupAttachmentResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	serverGroupAttachmentRejectFcArguments(config.ServerType.ValueString(), &config, &resp.Diagnostics)
	serverGroupAttachmentRejectRemoteIpEnabled(config.ServerType.ValueString(), &config, &resp.Diagnostics)
	serverGroupAttachmentRequirePort(config.ServerType.ValueString(), &config, &resp.Diagnostics)
}

// ModifyPlan guards the same Fc contract — the remote_ip_enabled contract of
// every other non Ip backend, and the port contract of every non Fc backend —
// for a server type the configuration cannot settle itself: a server_type that
// references another resource's computed attribute arrives unknown in the
// configuration — ValueString reads it as empty, so ValidateConfig cannot
// check — and only the plan resolves it. The guard reads the arguments from
// the configuration, not from the plan: Terraform core hands an argument the
// configuration leaves out to the provider as its state carry-over — for an
// Fc backend the server IP the group assigned — which must not be mistaken
// for a violation; a carried-over remote_ip_enabled reads false for non Ip
// backends anyway. The missing-port guard reads the port from the
// configuration for the same reason: an unset port on an existing non Fc
// binding is settled by the state carry-over in the plan, so only the
// configuration's null port proves the argument is missing. A server type the
// configuration spells out stays ValidateConfig's share of the contract, so
// the violations are never reported twice.
func (r *serverGroupAttachmentResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		// A destroy plan carries no values to validate.
		return
	}
	var config, plan serverGroupAttachmentResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !config.ServerType.IsUnknown() {
		// Known — spelled out or null — the configuration settles the server
		// type itself (null cannot happen for a required argument outside
		// partial-config validation), so ValidateConfig owns the contract.
		return
	}
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	serverGroupAttachmentRejectFcArguments(plan.ServerType.ValueString(), &config, &resp.Diagnostics)
	serverGroupAttachmentRejectRemoteIpEnabled(plan.ServerType.ValueString(), &config, &resp.Diagnostics)
	serverGroupAttachmentRequirePort(plan.ServerType.ValueString(), &config, &resp.Diagnostics)
}

func (r *serverGroupAttachmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan serverGroupAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	serverType := plan.ServerType.ValueString()
	// ValidateConfig and ModifyPlan normally refuse this configuration inside
	// terraform plan already; these checks are the apply-side last line of
	// defense for calls that reach Create anyway — an SDK-driven apply or a
	// hand-built plan — and the server_ip guard keeps the identity matchable
	// by the list even when they do not. The remote_ip_enabled guard keeps an
	// unreachable non Ip configuration from re-adding a backend the list will
	// keep reporting as disabled.
	serverGroupAttachmentRejectFcArguments(serverType, &plan, &resp.Diagnostics)
	serverGroupAttachmentRejectRemoteIpEnabled(serverType, &plan, &resp.Diagnostics)
	if serverType != "Fc" && (plan.Port.IsNull() || plan.Port.IsUnknown()) {
		resp.Diagnostics.AddAttributeError(path.Root("port"), "Missing port", "port is required when server_type is one of Ecs, Eni, Eci and Ip.")
	}
	if resp.Diagnostics.HasError() {
		return
	}

	if serverType == "Ip" && (plan.ServerIp.IsNull() || plan.ServerIp.IsUnknown()) {
		// For Ip servers the server id and the server ip are the same address.
		plan.ServerIp = plan.ServerId
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, serverGroupAttachmentDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	attachmentId := serverGroupAttachmentId{
		serverGroupId: plan.ServerGroupId.ValueString(),
		serverId:      plan.ServerId.ValueString(),
		serverIp:      plan.ServerIp.ValueString(),
		serverType:    serverType,
	}
	if !plan.Port.IsNull() && !plan.Port.IsUnknown() {
		attachmentId.port = plan.Port.ValueInt64()
	}

	server := map[string]interface{}{
		"ServerId":   attachmentId.serverId,
		"ServerType": serverType,
	}
	if !plan.RemoteIpEnabled.IsNull() && !plan.RemoteIpEnabled.IsUnknown() {
		server["RemoteIpEnabled"] = plan.RemoteIpEnabled.ValueBool()
	}
	if description := plan.Description.ValueString(); description != "" {
		server["Description"] = description
	}
	if serverType != "Fc" {
		if attachmentId.port > 0 {
			server["Port"] = attachmentId.port
		}
		if !plan.Weight.IsNull() && !plan.Weight.IsUnknown() {
			server["Weight"] = plan.Weight.ValueInt64()
		}
		if attachmentId.serverIp != "" {
			server["ServerIp"] = attachmentId.serverIp
		}
	}
	request := map[string]interface{}{
		"ServerGroupId": attachmentId.serverGroupId,
		// The token is rebuilt per apply, so it is stable across the retries of
		// this request but not across applies, and it cannot serve as an
		// idempotent recovery key for a re-submitted plan.
		"ClientToken": helper.BuildClientToken("AddServersToServerGroup"),
		"Servers":     []interface{}{server},
	}
	client := r.Meta()

	// Pre-write check: refuse to (re)create an identity that already exists in
	// the server group. An entry present before the add was even attempted
	// belongs to someone else - another config, an import left undone or a
	// concurrent writer - and adopting it would silently own that backend.
	// A failed check aborts before any write, so the next apply retries clean.
	if preexisting, preErr := albServerGroupAttachmentEntry(opCtx, client, attachmentId); preErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", serverGroupAttachmentTypeName), errs.WrapErrorf(preErr, errs.DefaultErrorMsg, attachmentId.String(), "ListServerGroupServers", errs.AlibabaCloudSdkGoERROR).Error())
		return
	} else if preexisting != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", serverGroupAttachmentTypeName), fmt.Sprintf("%s already exists in the server group. Refusing to create a duplicate identity over an existing backend server. Import the existing entry to take it over: terraform import alicloud_alb_server_group_attachment.example %q. Do not import alicloud_alb_server_group %q for this: the group resource does not adopt this entry, and without inline servers blocks its next update removes the backend server from the group.", attachmentId.String(), attachmentId.String(), attachmentId.serverGroupId))
		return
	}

	writePolicy := helper.DefaultWritePolicy().WithExtraCodes(serverGroupAttachmentRetryableCodes...)
	// sawAmbiguousCommit records whether any attempt of this write could not
	// prove that the add was not applied. It is set inside the retry closure,
	// whose attempt RetryWithPolicy may abandon mid-flight when the operation
	// deadline fires: the abandoned goroutine keeps running and can set the
	// flag after the retry loop has returned, so the flag is guarded by a
	// mutex instead of relying on the attempts themselves being sequential.
	// The final error alone must not decide: a chain that landed the add on an
	// earlier ambiguous attempt (timeout, 5xx, undecodable response) can end
	// with a definite 4xx refusal from a later retry, and only the recorded
	// fact keeps that case from degenerating into a lost identity. The bare
	// context error of an abandoned chain is equally indecisive, so the final
	// error is classified as well.
	ambiguousCommitMu := sync.Mutex{}
	sawAmbiguousCommit := false
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), writePolicy, func() (map[string]interface{}, error) {
		attempt, attemptErr := client.RpcPostWithContext(opCtx, "Alb", "2020-06-16", "AddServersToServerGroup", nil, request)
		if serverGroupAttachmentWriteUncertain(attemptErr, writePolicy.ExtraRetryable) {
			ambiguousCommitMu.Lock()
			sawAmbiguousCommit = true
			ambiguousCommitMu.Unlock()
		}
		return attempt, attemptErr
	})
	if err != nil {
		ambiguousCommitMu.Lock()
		ambiguous := sawAmbiguousCommit
		ambiguousCommitMu.Unlock()
		if ambiguous || serverGroupAttachmentWriteUncertain(err, writePolicy.ExtraRetryable) {
			// The write may have landed even though it reported an error. Look
			// the entry up with the parent context: opCtx may be the very
			// deadline that failed the attempt, and a fresh read budget is the
			// only way the lookup can succeed. Absent before the write and
			// present after it is the strongest ownership evidence this
			// contract offers, so the entry is kept under the planned identity
			// with the error attached; a failed lookup keeps the plan without
			// an id and the next refresh or apply converges from real state.
			entry, lookupErr := albServerGroupAttachmentEntry(ctx, client, attachmentId)
			if lookupErr != nil {
				log.Printf("[WARN] Resource %s AddServersToServerGroup returned an ambiguous error (%v) and the reconciliation lookup failed: %v", attachmentId.String(), err, lookupErr)
			}
			if entry != nil {
				plan.Id = types.StringValue(attachmentId.String())
				resp.Diagnostics.Append(resp.State.Set(ctx, serverGroupAttachmentKnownModel(plan))...)
			}
		}
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", serverGroupAttachmentTypeName), errs.WrapErrorf(err, errs.DefaultErrorMsg, attachmentId.String(), "AddServersToServerGroup", errs.AlibabaCloudSdkGoERROR).Error())
		return
	}
	// The add is asynchronous: the response only reports the accepted job, so
	// dumping it alongside the list polls below traces a job that is accepted
	// but never reaches the server group.
	log.Printf("[DEBUG] Resource %s AddServersToServerGroup response: %v", attachmentId.String(), response)

	plan.Id = types.StringValue(attachmentId.String())

	entry, waitErr := r.waitForServerGroupEntry(opCtx, attachmentId, serverGroupAttachmentWantWeight(&plan), plan.Description.ValueString(), time.Until(deadline))
	if waitErr != nil || entry == nil {
		// The add was acknowledged: keep the planned identity in state with the
		// error so the attachment stays managed and the next refresh or destroy
		// reconciles it instead of leaving an orphaned backend server behind.
		resp.Diagnostics.Append(resp.State.Set(ctx, serverGroupAttachmentKnownModel(plan))...)
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: waiting for the server to appear in the server group", serverGroupAttachmentTypeName), errs.WrapErrorf(waitErr, errs.IdMsg, attachmentId.String()).Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, serverGroupAttachmentState(entry, &plan))...)
}

func (r *serverGroupAttachmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state serverGroupAttachmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	attachmentId, err := parseServerGroupAttachmentId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: parsing resource ID", serverGroupAttachmentTypeName), err.Error())
		return
	}
	entry, err := albServerGroupAttachmentEntry(ctx, r.Meta(), attachmentId)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s", serverGroupAttachmentTypeName), errs.WrapErrorf(err, errs.IdMsg, state.Id.ValueString()).Error())
		return
	}
	if entry == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, serverGroupAttachmentState(entry, &state))...)
}

func (r *serverGroupAttachmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state serverGroupAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	attachmentId, err := parseServerGroupAttachmentId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: parsing resource ID", serverGroupAttachmentTypeName), err.Error())
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, serverGroupAttachmentDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	// Only weight and description are updatable in place through
	// UpdateServerGroupServersAttribute; identity arguments require replacement.
	server := map[string]interface{}{
		"ServerId":   attachmentId.serverId,
		"ServerType": attachmentId.serverType,
	}
	if attachmentId.port > 0 {
		server["Port"] = attachmentId.port
	}
	if attachmentId.serverIp != "" {
		server["ServerIp"] = attachmentId.serverIp
	}
	if !plan.Weight.IsNull() && !plan.Weight.IsUnknown() && attachmentId.serverType != "Fc" {
		server["Weight"] = plan.Weight.ValueInt64()
	}
	if description := plan.Description.ValueString(); description != "" {
		server["Description"] = description
	}
	request := map[string]interface{}{
		"ServerGroupId": attachmentId.serverGroupId,
		"ClientToken":   helper.BuildClientToken("UpdateServerGroupServersAttribute"),
		"Servers":       []interface{}{server},
	}
	client := r.Meta()
	if _, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultWritePolicy().WithExtraCodes(serverGroupAttachmentRetryableCodes...), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(opCtx, "Alb", "2020-06-16", "UpdateServerGroupServersAttribute", nil, request)
	}); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", serverGroupAttachmentTypeName), errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), "UpdateServerGroupServersAttribute", errs.AlibabaCloudSdkGoERROR).Error())
		return
	}

	entry, waitErr := r.waitForServerGroupEntry(opCtx, attachmentId, serverGroupAttachmentWantWeight(&plan), plan.Description.ValueString(), time.Until(deadline))
	if waitErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: waiting for the new attributes to take effect", serverGroupAttachmentTypeName), errs.WrapErrorf(waitErr, errs.IdMsg, state.Id.ValueString()).Error())
		return
	}
	if entry == nil {
		// The server left the group mid-update: report it gone so the next
		// refresh reconciles instead of writing back stale attributes.
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, serverGroupAttachmentState(entry, &plan))...)
}

func (r *serverGroupAttachmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state serverGroupAttachmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	attachmentId, err := parseServerGroupAttachmentId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s: parsing resource ID", serverGroupAttachmentTypeName), err.Error())
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, serverGroupAttachmentDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	client := r.Meta()

	// Idempotent delete: a missing entry or a missing group means there is
	// nothing to detach.
	entry, err := albServerGroupAttachmentEntry(opCtx, client, attachmentId)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s", serverGroupAttachmentTypeName), errs.WrapErrorf(err, errs.IdMsg, state.Id.ValueString()).Error())
		return
	}
	if entry == nil {
		return
	}

	server := map[string]interface{}{
		"ServerId":   attachmentId.serverId,
		"ServerType": attachmentId.serverType,
	}
	if attachmentId.port > 0 {
		server["Port"] = attachmentId.port
	}
	if attachmentId.serverIp != "" {
		server["ServerIp"] = attachmentId.serverIp
	}
	request := map[string]interface{}{
		"ServerGroupId": attachmentId.serverGroupId,
		"ClientToken":   helper.BuildClientToken("RemoveServersFromServerGroup"),
		"Servers":       []interface{}{server},
	}
	if _, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultWritePolicy().WithExtraCodes(serverGroupAttachmentRetryableCodes...), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(opCtx, "Alb", "2020-06-16", "RemoveServersFromServerGroup", nil, request)
	}); err != nil {
		if errs.IsExpectedErrors(err, []string{"ResourceNotFound.ServerGroup"}) || errs.NotFoundError(err) {
			return
		}
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s", serverGroupAttachmentTypeName), errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), "RemoveServersFromServerGroup", errs.AlibabaCloudSdkGoERROR).Error())
		return
	}
	if waitErr := r.waitForServerGroupEntryAbsent(opCtx, attachmentId, time.Until(deadline)); waitErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s: waiting for the server to leave the server group", serverGroupAttachmentTypeName), errs.WrapErrorf(waitErr, errs.IdMsg, state.Id.ValueString()).Error())
		return
	}
}

func (r *serverGroupAttachmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// DescribeAlbServerGroupAttachment queries the single backend server described by
// the resource ID; it is the read entry used by the acceptance test harness.
func (s *AlbServiceV2) DescribeAlbServerGroupAttachment(id string) (object map[string]interface{}, err error) {
	attachmentId, err := parseServerGroupAttachmentId(id)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.IdMsg, id)
	}
	entry, err := albServerGroupAttachmentEntry(context.Background(), s.client, attachmentId)
	if err != nil {
		return object, err
	}
	if entry == nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("ServerGroupAttachment", id), errs.NotFoundMsg, id)
	}
	return entry, nil
}

// albServerGroupAttachmentEntry lists the servers of the referenced group and
// returns the entry matching the attachment identity, or nil when neither the
// group nor the entry is present.
func albServerGroupAttachmentEntry(ctx context.Context, client *connectivity.AliyunClient, attachmentId serverGroupAttachmentId) (map[string]interface{}, error) {
	timeout := serverGroupAttachmentQueryTimeout
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining < timeout {
			timeout = remaining
		}
	}
	if timeout <= 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, context.DeadlineExceeded
	}
	request := map[string]interface{}{
		"ServerGroupId": attachmentId.serverGroupId,
	}
	for {
		response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy().WithExtraCodes("SystemBusy"), func() (map[string]interface{}, error) {
			return client.RpcPostWithContext(ctx, "Alb", "2020-06-16", "ListServerGroupServers", nil, request)
		})
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"ResourceNotFound.ServerGroup"}) {
				log.Printf("[DEBUG] Resource %s ListServerGroupServers: the server group is gone", attachmentId.String())
				return nil, nil
			}
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, attachmentId.String(), "ListServerGroupServers", errs.AlibabaCloudSdkGoERROR)
		}
		servers, _ := response["Servers"].([]interface{})
		for _, item := range servers {
			if server, ok := item.(map[string]interface{}); ok && serverGroupAttachmentEntryMatches(server, attachmentId) {
				return server, nil
			}
		}
		// No entry of this page matches the attachment identity: an empty page
		// or a dump of the unmatched entries tells the two cases apart in the
		// field logs.
		if len(servers) == 0 {
			log.Printf("[DEBUG] Resource %s ListServerGroupServers: no servers listed (TotalCount=%v)", attachmentId.String(), response["TotalCount"])
		}
		for _, item := range servers {
			if server, ok := item.(map[string]interface{}); ok {
				// The port prints with %T as well: a number that prints equal
				// but decodes to a type the int64 converter does not handle
				// still shows up as a type mismatch in the field logs.
				log.Printf("[DEBUG] Resource %s ListServerGroupServers: unmatched entry ServerGroupId=%v ServerId=%v ServerType=%v Port=%v(%T) ServerIp=%v Status=%v", attachmentId.String(), server["ServerGroupId"], server["ServerId"], server["ServerType"], server["Port"], server["Port"], server["ServerIp"], server["Status"])
			}
		}
		nextToken, _ := response["NextToken"].(string)
		if nextToken == "" {
			break
		}
		request["NextToken"] = nextToken
	}
	return nil, nil
}

// serverGroupAttachmentEntryMatches compares a ListServerGroupServers entry with
// the attachment identity. Fc entries carry no port, which matches the port 0 of
// the parsed ID; server_ip is compared only when the ID carries one.
func serverGroupAttachmentEntryMatches(entry map[string]interface{}, attachmentId serverGroupAttachmentId) bool {
	if entry == nil {
		return false
	}
	if fmt.Sprint(entry["ServerGroupId"]) != attachmentId.serverGroupId {
		return false
	}
	if fmt.Sprint(entry["ServerId"]) != attachmentId.serverId {
		return false
	}
	if fmt.Sprint(entry["ServerType"]) != attachmentId.serverType {
		return false
	}
	port := int64(0)
	if value, ok := serverGroupAttachmentEntryInt64(entry["Port"]); ok {
		port = value
	}
	if port != attachmentId.port {
		return false
	}
	if attachmentId.serverIp != "" && fmt.Sprint(entry["ServerIp"]) != attachmentId.serverIp {
		return false
	}
	return true
}

// serverGroupAttachmentEntryInt64 converts a JSON number of the entry into an
// int64 and reports whether the field was present.
func serverGroupAttachmentEntryInt64(value interface{}) (int64, bool) {
	switch v := value.(type) {
	case float64:
		return int64(v), true
	case int:
		return int64(v), true
	case int64:
		return v, true
	case json.Number:
		// The legacy RpcPost response decoding uses json.Decoder.UseNumber,
		// so entry numbers can arrive as json.Number instead of float64.
		if i, err := v.Int64(); err == nil {
			return i, true
		}
	}
	return 0, false
}

// serverGroupAttachmentPendingReason explains why a listed entry has not
// settled yet: a transient add or update status, or the wanted weight or
// description not visible in the list yet. An empty reason means the entry
// has settled.
func serverGroupAttachmentPendingReason(entry map[string]interface{}, wantWeight *int64, wantDescription string) string {
	if fmt.Sprint(entry["Status"]) != serverGroupAttachmentStatusAvailable {
		return fmt.Sprintf("status %q", fmt.Sprint(entry["Status"]))
	}
	if wantWeight != nil {
		weight, ok := serverGroupAttachmentEntryInt64(entry["Weight"])
		if !ok || weight != *wantWeight {
			return fmt.Sprintf("weight %v, want %d", entry["Weight"], *wantWeight)
		}
	}
	if wantDescription != "" && fmt.Sprint(entry["Description"]) != wantDescription {
		return fmt.Sprintf("description %q, want %q", fmt.Sprint(entry["Description"]), wantDescription)
	}
	return ""
}

// waitForServerGroupEntry polls until the entry exists, carries the planned
// weight and description when wanted, and has settled on the Available add
// state: the add and attribute update calls leave it in Adding or Configuring
// first, and reading that transient status would drift against a refresh.
// A listed entry is always returned as a non-nil result — the waiter counts
// nil results as not-found and gives up after its NotFoundChecks budget,
// long before the operation timeout — while only a genuinely unlisted entry
// is reported as nil.
func (r *serverGroupAttachmentResource) waitForServerGroupEntry(ctx context.Context, attachmentId serverGroupAttachmentId, wantWeight *int64, wantDescription string, timeout time.Duration) (map[string]interface{}, error) {
	stateConf := &retry.StateChangeConf{
		Pending: []string{"pending"},
		Target:  []string{"present"},
		Refresh: func() (interface{}, string, error) {
			entry, err := albServerGroupAttachmentEntry(ctx, r.Meta(), attachmentId)
			if err != nil {
				return nil, "", err
			}
			if entry == nil {
				return nil, "", nil
			}
			if reason := serverGroupAttachmentPendingReason(entry, wantWeight, wantDescription); reason != "" {
				log.Printf("[DEBUG] Resource %s waiting for the server group entry %s to settle: %s", serverGroupAttachmentTypeName, attachmentId.String(), reason)
				return entry, "pending", nil
			}
			return entry, "present", nil
		},
		Timeout:      timeout,
		Delay:        5 * time.Second,
		MinTimeout:   3 * time.Second,
		PollInterval: 5 * time.Second,
	}
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	entry, _ := raw.(map[string]interface{})
	return entry, nil
}

// waitForServerGroupEntryAbsent polls until the entry no longer exists. The
// empty Target makes the waiter treat a nil refresh result — the entry gone —
// as the success condition, and a listed entry is returned as a non-nil
// result so the removal transition keeps polling until the operation timeout
// instead of counting toward the not-found budget.
func (r *serverGroupAttachmentResource) waitForServerGroupEntryAbsent(ctx context.Context, attachmentId serverGroupAttachmentId, timeout time.Duration) error {
	stateConf := &retry.StateChangeConf{
		Pending: []string{"present"},
		Target:  []string{},
		Refresh: func() (interface{}, string, error) {
			entry, err := albServerGroupAttachmentEntry(ctx, r.Meta(), attachmentId)
			if err != nil {
				return nil, "", err
			}
			if entry == nil {
				return nil, "", nil
			}
			return entry, "present", nil
		},
		Timeout:      timeout,
		Delay:        5 * time.Second,
		MinTimeout:   3 * time.Second,
		PollInterval: 5 * time.Second,
	}
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

// serverGroupAttachmentState maps a ListServerGroupServers entry into the
// resource model, carrying id and timeouts over from the prior value.
func serverGroupAttachmentState(entry map[string]interface{}, prior *serverGroupAttachmentResourceModel) serverGroupAttachmentResourceModel {
	m := serverGroupAttachmentResourceModel{
		Timeouts: serverGroupAttachmentTimeoutsNull(),
	}
	if prior != nil {
		m.Id = prior.Id
		m.Timeouts = prior.Timeouts
	}
	if entry == nil {
		return m
	}
	str := func(key string) types.String {
		if value, ok := entry[key]; ok && value != nil {
			if s, ok := value.(string); ok {
				return types.StringValue(s)
			}
			return types.StringValue(fmt.Sprint(value))
		}
		return types.StringNull()
	}
	// An empty response value for description or server_ip is reported as null so
	// an unset argument does not show a permanent diff against the empty string.
	emptyAsNull := func(s types.String) types.String {
		if s.ValueString() == "" {
			return types.StringNull()
		}
		return s
	}
	m.ServerGroupId = str("ServerGroupId")
	m.ServerId = str("ServerId")
	m.ServerType = str("ServerType")
	m.Status = str("Status")
	m.Description = emptyAsNull(str("Description"))
	m.ServerIp = emptyAsNull(str("ServerIp"))
	if port, ok := serverGroupAttachmentEntryInt64(entry["Port"]); ok {
		m.Port = types.Int64Value(port)
	} else {
		m.Port = types.Int64Null()
	}
	if weight, ok := serverGroupAttachmentEntryInt64(entry["Weight"]); ok {
		m.Weight = types.Int64Value(weight)
	} else {
		m.Weight = types.Int64Null()
	}
	if value, ok := entry["RemoteIpEnabled"].(bool); ok {
		m.RemoteIpEnabled = types.BoolValue(value)
	} else {
		// The API reports remote IP preservation only for Ip backends: entries
		// of the other server types omit the field. Reporting it as not
		// enabled, rather than null, keeps an explicitly configured false
		// consistent with the planned value after apply and after import.
		m.RemoteIpEnabled = types.BoolValue(false)
	}
	return m
}

// serverGroupAttachmentTimeoutsNull is the null timeouts object matching the
// schema block, used when no prior model is available.
func serverGroupAttachmentTimeoutsNull() timeouts.Value {
	return timeouts.Value{
		Object: types.ObjectNull(map[string]attr.Type{
			"create": types.StringType,
			"update": types.StringType,
			"delete": types.StringType,
		}),
	}
}

// serverGroupAttachmentWantWeight returns the planned weight to confirm after a
// write, or nil when there is nothing to compare.
func serverGroupAttachmentWantWeight(model *serverGroupAttachmentResourceModel) *int64 {
	if model.ServerType.ValueString() == "Fc" {
		return nil
	}
	if model.Weight.IsNull() || model.Weight.IsUnknown() {
		return nil
	}
	weight := model.Weight.ValueInt64()
	return &weight
}

// serverGroupAttachmentKnownModel converts the remaining unknown computed values
// of a plan into nulls so the model can be stored as state on a failed write.
func serverGroupAttachmentKnownModel(model serverGroupAttachmentResourceModel) serverGroupAttachmentResourceModel {
	m := model
	if m.Status.IsUnknown() {
		m.Status = types.StringNull()
	}
	if m.ServerIp.IsUnknown() {
		m.ServerIp = types.StringNull()
	}
	if m.Description.IsUnknown() {
		m.Description = types.StringNull()
	}
	if m.Port.IsUnknown() {
		m.Port = types.Int64Null()
	}
	if m.Weight.IsUnknown() {
		m.Weight = types.Int64Null()
	}
	if m.RemoteIpEnabled.IsUnknown() {
		m.RemoteIpEnabled = types.BoolNull()
	}
	return m
}
