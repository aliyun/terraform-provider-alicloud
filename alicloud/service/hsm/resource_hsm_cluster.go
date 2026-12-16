// Framework resource for alicloud_hsm_cluster.
//
// The lifecycle maps onto the HSM cluster management APIs of version
// 2023-11-13: Create is QuickDeployCluster (an asynchronous job polled with
// GetJob), Read is GetCluster, cluster_name and whitelist updates are
// ConfigClusterName/ConfigClusterWhitelist, and Delete is DeleteCluster.
// vpc_id, vswitch_id_list, instance_id_list and cert_managed are
// deployment-time settings, so they force replacement instead of being
// mapped onto ConfigClusterSubnet (which only allows additions and only in
// the NEW status).
package hsm

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper/wire"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const clusterTypeName = "alicloud_hsm_cluster"

// Default operation timeouts. The create covers an asynchronous deployment
// job, so it gets a much larger ceiling than the config-only update and the
// delete.
const (
	clusterDefaultCreateTimeout = 30 * time.Minute
	clusterDefaultUpdateTimeout = 10 * time.Minute
	clusterDefaultDeleteTimeout = 10 * time.Minute
	// clusterReadTimeout bounds a plain Read call outside the configured
	// operation timeouts (Read has no user-configurable timeout in the
	// timeouts block).
	clusterReadTimeout = 2 * time.Minute
)

var (
	_ resource.Resource                = &clusterResource{}
	_ resource.ResourceWithImportState = &clusterResource{}
)

func NewClusterResource() resource.Resource {
	return &clusterResource{}
}

type clusterResource struct {
	fwadapt.ResourceBase
}

type clusterResourceModel struct {
	Id                      types.String   `tfsdk:"id"`
	Timeouts                timeouts.Value `tfsdk:"timeouts"`
	ClusterName             types.String   `tfsdk:"cluster_name"`
	InstanceIdList          types.List     `tfsdk:"instance_id_list"`
	VpcId                   types.String   `tfsdk:"vpc_id"`
	VswitchIdList           types.List     `tfsdk:"vswitch_id_list"`
	Whitelist               types.List     `tfsdk:"whitelist"`
	CertManaged             types.Bool     `tfsdk:"cert_managed"`
	Status                  types.String   `tfsdk:"status"`
	CreateTime              types.Int64    `tfsdk:"create_time"`
	RegionId                types.String   `tfsdk:"region_id"`
	DeviceType              types.String   `tfsdk:"device_type"`
	ClusterCsr              types.String   `tfsdk:"cluster_csr"`
	ClusterCertificate      types.String   `tfsdk:"cluster_certificate"`
	ClusterOwnerCertificate types.String   `tfsdk:"cluster_owner_certificate"`
	Size                    types.Int64    `tfsdk:"size"`
	ClusterMode             types.Int64    `tfsdk:"cluster_mode"`
	EntityCertExpireTime    types.String   `tfsdk:"entity_cert_expire_time"`
	KmsInstanceId           types.String   `tfsdk:"kms_instance_id"`
	Zones                   types.List     `tfsdk:"zones"`
	Instances               types.List     `tfsdk:"instances"`
}

func (r *clusterResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = clusterTypeName
}

func (r *clusterResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an HSM cluster resource. Creation is an asynchronous QuickDeployCluster job that deploys the given purchased HSM instances into a new cluster.",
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
			},
			"cluster_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the cluster. It must be unique within the region; renaming is supported in place. Leading and trailing whitespace is not trimmed.",
			},
			"instance_id_list": schema.ListAttribute{
				ElementType: types.StringType,
				Required:    true,
				Validators: []validator.List{
					listvalidator.SizeAtLeast(2),
				},
				PlanModifiers: []planmodifier.List{
					hsmStringListMembershipRequiresReplace(),
				},
				Description: "The ids of at least two purchased HSM instances deployed into the cluster. Purchasing instances is out of scope of this resource, so the ids must exist before creation; the membership is fixed at deployment time, so changing the member ids forces replacement, while reordering the same ids does not.",
			},
			"vpc_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The id of the VPC the cluster is deployed in.",
			},
			"vswitch_id_list": schema.ListAttribute{
				ElementType: types.StringType,
				Required:    true,
				Validators: []validator.List{
					listvalidator.SizeAtLeast(2),
				},
				PlanModifiers: []planmodifier.List{
					hsmStringListMembershipRequiresReplace(),
				},
				Description: "The ids of at least two vSwitches in different availability zones of the VPC. The subnet membership is fixed at deployment time, so changing the member ids forces replacement, while reordering the same ids does not.",
			},
			"whitelist": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "The IP whitelist of the cluster. The create API takes a list, while the update API and the GetCluster response use a comma-separated string; the provider joins and splits the values accordingly. An update that empties the list clears the whitelist; a configured empty list stays empty, while a refresh that reads no whitelist field clears a non-empty list, so a whitelist emptied outside Terraform shows up as drift.",
			},
			"cert_managed": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
				},
				Description: "Whether the cluster certificates are managed by KMS. This is a deployment-time setting and forces replacement when changed.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the cluster: NEW, INITIALIZED, DELETED, SYNCHRONIZING or TO_DELETE.",
			},
			"create_time": schema.Int64Attribute{
				Computed:    true,
				Description: "The creation time of the cluster in milliseconds since the epoch.",
			},
			"region_id": schema.StringAttribute{
				Computed:    true,
				Description: "The region the cluster belongs to.",
			},
			"device_type": schema.StringAttribute{
				Computed:    true,
				Description: "The device type of the cluster's instances.",
			},
			"cluster_csr": schema.StringAttribute{
				Computed:    true,
				Sensitive:   true,
				Description: "The certificate signing request of the cluster.",
			},
			"cluster_certificate": schema.StringAttribute{
				Computed:    true,
				Sensitive:   true,
				Description: "The certificate of the cluster.",
			},
			"cluster_owner_certificate": schema.StringAttribute{
				Computed:    true,
				Sensitive:   true,
				Description: "The owner certificate of the cluster.",
			},
			"size": schema.Int64Attribute{
				Computed:    true,
				Description: "The size of the cluster.",
			},
			"cluster_mode": schema.Int64Attribute{
				Computed:    true,
				Description: "The mode of the cluster.",
			},
			"entity_cert_expire_time": schema.StringAttribute{
				Computed:    true,
				Description: "The expiry time of the entity certificate.",
			},
			"kms_instance_id": schema.StringAttribute{
				Computed:    true,
				Description: "The id of the KMS instance the cluster is bound to.",
			},
			"zones": schema.ListAttribute{
				ElementType: hsmZoneObjectType(),
				Computed:    true,
				Description: "The vSwitches and availability zones of the cluster.",
			},
			"instances": schema.ListAttribute{
				ElementType: hsmClusterInstanceObjectType(),
				Computed:    true,
				Description: "The HSM instances deployed in the cluster.",
			},
		},
	}
}

func (r *clusterResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan clusterResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, clusterDefaultCreateTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	// One budget for the whole create: the QuickDeployCluster call, the job
	// wait and the visibility wait all spend the same deadline instead of
	// restarting a full timeout each time.
	operationCtx, remaining, cancelOperation := hsmOperationBudget(ctx, operationTimeout)
	defer cancelOperation()

	client := r.Meta()
	service := newHsmService(client)

	clusterName := plan.ClusterName.ValueString()
	instanceIdList, instanceErr := hsmStringListValue(plan.InstanceIdList)
	if instanceErr != nil {
		resp.Diagnostics.AddAttributeError(path.Root("instance_id_list"), fmt.Sprintf("Creating %s: invalid instance_id_list", clusterTypeName), instanceErr.Error())
		return
	}
	vswitchIdList, vswitchErr := hsmStringListValue(plan.VswitchIdList)
	if vswitchErr != nil {
		resp.Diagnostics.AddAttributeError(path.Root("vswitch_id_list"), fmt.Sprintf("Creating %s: invalid vswitch_id_list", clusterTypeName), vswitchErr.Error())
		return
	}

	// The array parameters of QuickDeployCluster use the json style, so each
	// list is sent as one JSON-encoded string.
	request := map[string]interface{}{
		"ClusterName":   clusterName,
		"RegionId":      client.RegionId,
		"VpcId":         plan.VpcId.ValueString(),
		"VSwitchIdList": hsmStringSlice(vswitchIdList),
		"InstanceList":  hsmStringSlice(instanceIdList),
	}
	whitelist, whitelistErr := hsmStringListValue(plan.Whitelist)
	if whitelistErr != nil {
		resp.Diagnostics.AddAttributeError(path.Root("whitelist"), fmt.Sprintf("Creating %s: invalid whitelist", clusterTypeName), whitelistErr.Error())
		return
	}
	if len(whitelist) > 0 {
		request["WhiteList"] = hsmStringSlice(whitelist)
	}
	if !plan.CertManaged.IsNull() && !plan.CertManaged.IsUnknown() {
		request["CertManaged"] = plan.CertManaged.ValueBool()
	}

	callBudget, budgetErr := hsmBudgetForCall(remaining)
	if budgetErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: operation budget", clusterTypeName), budgetErr.Error())
		return
	}
	response, err := service.QuickDeployCluster(operationCtx, request, callBudget)
	if err != nil {
		// A deterministic rejection (validation, permissions, the documented
		// ClusterName.Exist duplicate-name answer) is reported as-is. An
		// uncertain result (transport loss, timeout, 5xx) may still have
		// deployed the cluster, so the name is looked up once in a bounded
		// detached confirmation, but a same-name match is not proof of
		// ownership: the product exposes no request correlation or idempotency
		// token, so the provider never records such a cluster in the state.
		if !hsmCreateResultUncertain(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling QuickDeployCluster", clusterTypeName),
				errs.WrapErrorf(err, "Creating %s: QuickDeployCluster failed for cluster name %s", clusterTypeName, clusterName).Error(),
			)
			return
		}
		lookupCtx, cancelLookup := hsmRecoveryContext(ctx, operationCtx)
		defer cancelLookup()
		clusterId, lookupErr := service.FindClusterIdByName(lookupCtx, clusterName, 30*time.Second)
		if lookupErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: the create result is uncertain", clusterTypeName),
				fmt.Sprintf("QuickDeployCluster failed with %v, and checking whether a cluster named %s was created despite the failure also failed: %v. The provider cannot prove whether the cluster exists or whether this request created it. Run terraform refresh (or apply again) and resolve ownership before applying any plan.", err, clusterName, lookupErr),
			)
			return
		}
		if clusterId == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: the create result is uncertain", clusterTypeName),
				fmt.Sprintf("QuickDeployCluster failed with %v, and no cluster named %s is visible, so the deployment is treated as not created. Correct the cause and apply again.", err, clusterName),
			)
			return
		}
		// A same-name cluster exists, but an uncertain failure carries no
		// request correlation, so this request's ownership of the cluster
		// cannot be proven: the candidate is reported for manual ownership
		// resolution instead of being taken over into the create state.
		hsmReportUncertainCreate(resp, err, clusterName, clusterId)
		return
	}

	job, ok := response["Job"].(map[string]interface{})
	if !ok {
		hsmReportUnfollowableJob(ctx, operationCtx, resp, &plan, service.FindClusterIdByName, service.GetCluster, clusterName, "its response does not contain a readable Job object")
		return
	}
	jobId := hsmStringValue(job["JobId"])
	if jobId == "" {
		hsmReportUnfollowableJob(ctx, operationCtx, resp, &plan, service.FindClusterIdByName, service.GetCluster, clusterName, "its response does not carry a JobId")
		return
	}

	jobBudget, budgetErr := hsmBudgetForCall(remaining)
	if budgetErr != nil {
		// The request was accepted and the job id is known, but the budget
		// ran out before the job could be waited on, so the deployment
		// result is unknown: the job may still complete and deploy the
		// cluster. The unfollowable-job recovery applies — a detached name
		// lookup records a visible cluster in the state (tainted) instead
		// of leaving an untracked cluster behind.
		hsmReportUnfollowableJob(ctx, operationCtx, resp, &plan, service.FindClusterIdByName, service.GetCluster, clusterName, "its operation budget ran out before the job wait could start")
		return
	}
	completedJob, err := service.hsmWaitForJob(operationCtx, jobId, jobBudget)
	if err != nil {
		// A job-wait failure does not prove the deployment failed: the job may
		// have reached a terminal state after the last poll, or the walk may
		// have lost its budget. Look the name up once in a bounded detached
		// confirmation so a deployed cluster is reported instead of silently
		// leaked.
		lookupCtx, cancelLookup := hsmRecoveryContext(ctx, operationCtx)
		defer cancelLookup()
		clusterId, lookupErr := service.FindClusterIdByName(lookupCtx, clusterName, 30*time.Second)
		if lookupErr == nil && clusterId != "" {
			// The deployment was accepted and the cluster is visible, so the
			// identity is recorded before the error is raised: a framework
			// create keeps state written before an error, and Terraform marks
			// such a resource tainted, so the cluster stays tracked instead of
			// leaking untracked.
			if hsmTrackAcceptedCluster(lookupCtx, resp, &plan, service.GetCluster, clusterId) {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: waiting for the deployment job", clusterTypeName),
					fmt.Sprintf("Waiting for the deployment job %s of cluster name %s failed with %v, and a cluster named %s now exists (id %s). The cluster is recorded in the Terraform state and Terraform marked it tainted, so the next `terraform apply` will destroy and recreate it; run `terraform state rm alicloud_hsm_cluster.<name>` first if this request should not own it.", jobId, clusterName, err, clusterName, clusterId),
				)
				return
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: waiting for the deployment job", clusterTypeName),
				fmt.Sprintf("Waiting for the deployment job %s of cluster name %s failed with %v, and a cluster named %s now exists (id %s) but recording it in the Terraform state failed, so it is not tracked. Import it with `terraform import alicloud_hsm_cluster.<name> %s` before applying any plan.", jobId, clusterName, err, clusterName, clusterId, clusterId),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for the deployment job", clusterTypeName),
			errs.WrapErrorf(err, "Creating %s: waiting for the deployment job %s of cluster name %s", clusterTypeName, jobId, clusterName).Error(),
		)
		return
	}

	// The job payload may carry the created cluster id; when it does not,
	// the unique cluster name identifies the created cluster.
	clusterId := hsmClusterIdFromJob(completedJob)
	if clusterId == "" {
		lookupBudget, budgetErr := hsmBudgetForCall(remaining)
		if budgetErr != nil {
			// The job succeeded, so this request owns the deployment; only
			// the cluster id is still unknown because the payload carried
			// none and the budget ran out before the name lookup. The
			// recovery below records a visible cluster in the state
			// (tainted) instead of leaving it untracked.
			hsmReportExhaustedBeforeLocating(ctx, operationCtx, resp, &plan, service.FindClusterIdByName, service.GetCluster, clusterName, jobId, budgetErr)
			return
		}
		clusterId, err = service.FindClusterIdByName(operationCtx, clusterName, lookupBudget)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: locating the created cluster", clusterTypeName),
				errs.WrapErrorf(err, "Creating %s: locating the cluster named %s after the deployment job %s succeeded", clusterTypeName, clusterName, jobId).Error(),
			)
			return
		}
		if clusterId == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: locating the created cluster", clusterTypeName),
				fmt.Sprintf("The deployment job %s of cluster name %s succeeded, but no cluster with that name is visible in region %s", jobId, clusterName, client.RegionId),
			)
			return
		}
	}

	// The job completion only proves the deployment job finished, so
	// visibility is confirmed before the state is written.
	visibleBudget, budgetErr := hsmBudgetForCall(remaining)
	if budgetErr != nil {
		// The cluster id is trusted here (it comes from this request's job
		// payload, or from the name lookup after this request's job
		// succeeded), so the cluster is recorded in the state before the
		// budget error is raised: it stays tracked (tainted) instead of
		// leaking untracked.
		hsmReportExhaustedBeforeConfirmation(ctx, operationCtx, resp, &plan, service.GetCluster, clusterId, budgetErr)
		return
	}
	cluster, err := service.hsmWaitForClusterVisible(operationCtx, clusterId, visibleBudget)
	if err != nil {
		// The deployment was accepted and the id is known; the wait may have
		// lost its budget while the cluster actually exists. One detached read
		// records the cluster in the state before the error is raised, so it
		// stays tracked (tainted) instead of leaking untracked.
		lookupCtx, cancelLookup := hsmRecoveryContext(ctx, operationCtx)
		defer cancelLookup()
		if hsmTrackAcceptedCluster(lookupCtx, resp, &plan, service.GetCluster, clusterId) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: reading the created cluster", clusterTypeName),
				fmt.Sprintf("Waiting for the cluster %s to become readable failed with %v. The cluster is recorded in the Terraform state and Terraform marked it tainted, so the next `terraform apply` will destroy and recreate it; run `terraform state rm alicloud_hsm_cluster.<name>` first if this request should not own it.", clusterId, err),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading the created cluster", clusterTypeName),
			errs.WrapErrorf(err, "Creating %s: reading the created cluster (%s) failed and recording it in the Terraform state failed, so it is not tracked; import it with `terraform import alicloud_hsm_cluster.<name> %s` before applying any plan", clusterTypeName, clusterId, clusterId).Error(),
		)
		return
	}
	model, stateErr := hsmClusterStateModel(ctx, cluster, &plan, false)
	if stateErr != nil {
		// The deployment succeeded and the id is known, so the identity is
		// recorded from the plan even though the response could not be
		// decoded: the resource stays tracked (tainted) instead of leaking
		// an unmanaged remote cluster.
		resp.Diagnostics.Append(resp.State.Set(ctx, hsmPlanFallbackStateModel(&plan, clusterId))...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: decoding the created cluster", clusterTypeName),
			errs.WrapErrorf(stateErr, "Creating %s: decoding the created cluster (%s) failed, and the cluster identity is recorded in the Terraform state from the plan with Terraform having marked it tainted, so the next `terraform apply` will destroy and recreate it; run `terraform state rm alicloud_hsm_cluster.<name>` first if this request should not own it", clusterTypeName, clusterId).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *clusterResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state clusterResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := newHsmService(r.Meta())
	cluster, err := service.GetCluster(ctx, state.Id.ValueString(), clusterReadTimeout)
	if err != nil {
		if hsmIsClusterNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetCluster", clusterTypeName),
			errs.WrapErrorf(err, "Reading %s: calling GetCluster", clusterTypeName).Error(),
		)
		return
	}
	if cluster == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	model, stateErr := hsmClusterStateModel(ctx, cluster, &state, true)
	if stateErr != nil {
		// A malformed response must not overwrite valid state: report it and
		// keep what is tracked.
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: decoding GetCluster", clusterTypeName),
			errs.WrapErrorf(stateErr, "Reading %s: decoding GetCluster", clusterTypeName).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *clusterResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.State = req.State
	var plan, state clusterResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, clusterDefaultUpdateTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	// One budget for the whole update: the config writes and the
	// confirmation read share the configured timeouts.update.
	operationCtx, remaining, cancelOperation := hsmOperationBudget(ctx, operationTimeout)
	defer cancelOperation()

	service := newHsmService(r.Meta())
	clusterId := state.Id.ValueString()

	planName := plan.ClusterName.ValueString()
	stateName := state.ClusterName.ValueString()
	if planName != stateName {
		nameBudget, budgetErr := hsmBudgetForCall(remaining)
		if budgetErr != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: operation budget", clusterTypeName), budgetErr.Error())
			return
		}
		if err := service.ConfigClusterName(operationCtx, clusterId, planName, nameBudget); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling ConfigClusterName", clusterTypeName),
				errs.WrapErrorf(err, "Updating %s: ConfigClusterName failed for cluster %s", clusterTypeName, clusterId).Error(),
			)
			return
		}
	}

	planWhitelist, whitelistErr := hsmStringListValue(plan.Whitelist)
	if whitelistErr != nil {
		resp.Diagnostics.AddAttributeError(path.Root("whitelist"), fmt.Sprintf("Updating %s: invalid whitelist", clusterTypeName), whitelistErr.Error())
		return
	}
	stateWhitelist, stateWhitelistErr := hsmStringListValue(state.Whitelist)
	if stateWhitelistErr != nil {
		resp.Diagnostics.AddAttributeError(path.Root("whitelist"), fmt.Sprintf("Updating %s: invalid state whitelist", clusterTypeName), stateWhitelistErr.Error())
		return
	}
	if !hsmStringListEqual(planWhitelist, stateWhitelist) {
		whitelistBudget, budgetErr := hsmBudgetForCall(remaining)
		if budgetErr != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: operation budget", clusterTypeName), budgetErr.Error())
			return
		}
		if err := service.ConfigClusterWhitelist(operationCtx, clusterId, planWhitelist, whitelistBudget); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling ConfigClusterWhitelist", clusterTypeName),
				errs.WrapErrorf(err, "Updating %s: ConfigClusterWhitelist failed for cluster %s", clusterTypeName, clusterId).Error(),
			)
			return
		}
	}

	// The confirmation read is the last stage of the same update: it spends
	// what is left of timeouts.update and stays attached to the caller's
	// cancellation.
	readBudget, budgetErr := hsmBudgetForCall(remaining)
	if budgetErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: operation budget exhausted", clusterTypeName),
			fmt.Sprintf("The update of %s consumed timeouts.update before the confirmation read could run, so the state was not refreshed. The cluster remains tracked; run terraform refresh (or apply again with a larger timeouts.update) to confirm the applied configuration.", clusterId),
		)
		return
	}
	cluster, err := service.GetCluster(operationCtx, clusterId, readBudget)
	if err != nil {
		if operationCtx.Err() != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: confirmation read interrupted", clusterTypeName),
				errs.WrapErrorf(err, "Updating %s: the confirmation read for %s did not finish within timeouts.update or was cancelled, so the state was not refreshed. The cluster remains tracked; run terraform refresh (or apply again with a larger timeouts.update) to confirm the applied configuration", clusterTypeName, clusterId).Error(),
			)
			return
		}
		if hsmIsClusterNotFoundError(err) {
			// Removing the resource here would return a null state from
			// Update, which the framework rejects ("Missing Resource State
			// After Update") and which would also hide the deletion from the
			// user. Keep the prior state and let Read remove the cluster from
			// it during the next refresh, once the removal is confirmed.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: the cluster no longer exists", clusterTypeName),
				fmt.Sprintf("The confirmation read of the cluster %s returned not-found, so the cluster was deleted outside Terraform. The state still tracks it; run terraform refresh (or terraform plan) so Read removes it from the state before any further change is applied.", clusterId),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling GetCluster", clusterTypeName),
			errs.WrapErrorf(err, "Updating %s: calling GetCluster", clusterTypeName).Error(),
		)
		return
	}
	if cluster == nil {
		// Same as the not-found error above: an empty answer after a
		// successful update is reported with the state kept, and the removal
		// is left to Read during the next refresh.
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: the cluster no longer exists", clusterTypeName),
			fmt.Sprintf("The confirmation read of the cluster %s returned an empty cluster, so the cluster was deleted outside Terraform. The state still tracks it; run terraform refresh (or terraform plan) so Read removes it from the state before any further change is applied.", clusterId),
		)
		return
	}
	model, stateErr := hsmClusterStateModel(ctx, cluster, &plan, false)
	if stateErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: decoding the confirmation read", clusterTypeName),
			errs.WrapErrorf(stateErr, "Updating %s: decoding the confirmation read (%s)", clusterTypeName, clusterId).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *clusterResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state clusterResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, clusterDefaultDeleteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	// One budget for the whole delete: the DeleteCluster call and the
	// gone wait spend the configured timeouts.delete.
	operationCtx, remaining, cancelOperation := hsmOperationBudget(ctx, operationTimeout)
	defer cancelOperation()

	service := newHsmService(r.Meta())
	clusterId := state.Id.ValueString()

	deleteBudget, budgetErr := hsmBudgetForCall(remaining)
	if budgetErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s: operation budget", clusterTypeName), budgetErr.Error())
		return
	}
	if err := service.DeleteHsmCluster(operationCtx, clusterId, deleteBudget); err != nil {
		if hsmIsClusterNotEmptyError(err) {
			// 403 DeleteCluster.IncorrectState: the cluster still holds
			// instances, so the object exists. Dropping it from state here
			// would make Terraform forget a live resource and hide the
			// drift, so keep the state and hand the decision back to the
			// user.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: the cluster is not empty", clusterTypeName),
				fmt.Sprintf("The HSM cluster %s still holds instances, and the product refuses to delete it on its own. The cluster still exists and stays in Terraform state. Remove its instances from the cluster first (or delete them outside Terraform), then apply again; or remove this resource from state with `terraform state rm` once you have confirmed the cluster should be managed outside this configuration.", clusterId),
			)
			return
		}
		if hsmIsClusterNotFoundError(err) {
			// Already gone; fall through so the state entry is dropped.
		} else {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling DeleteCluster", clusterTypeName),
				errs.WrapErrorf(err, "Deleting %s: DeleteCluster failed for cluster %s", clusterTypeName, clusterId).Error(),
			)
			return
		}
	}

	goneBudget, budgetErr := hsmBudgetForCall(remaining)
	if budgetErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s: operation budget", clusterTypeName), budgetErr.Error())
		return
	}
	if err := service.hsmWaitForClusterGone(operationCtx, clusterId, goneBudget); err != nil {
		if hsmIsClusterNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for gone", clusterTypeName),
			errs.WrapErrorf(err, "Deleting %s: waiting for gone (%s)", clusterTypeName, clusterId).Error(),
		)
		return
	}
	resp.State.RemoveResource(ctx)
}

func (r *clusterResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if strings.TrimSpace(req.ID) == "" {
		resp.Diagnostics.AddError(fmt.Sprintf("Importing %s: invalid cluster id", clusterTypeName), "The cluster id must be a non-empty HSM ClusterId.")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// hsmClusterGetter reads one cluster by id within a bounded timeout; unit
// tests substitute their own implementation.
type hsmClusterGetter func(ctx context.Context, clusterId string, timeout time.Duration) (map[string]interface{}, error)

// hsmClusterNameFinder looks a cluster id up by its unique name within a
// bounded timeout; unit tests substitute their own implementation.
type hsmClusterNameFinder func(ctx context.Context, name string, timeout time.Duration) (string, error)

// hsmTrackAcceptedCluster records the given cluster in the create state: it
// reads the cluster once in a bounded context, and when the response is
// readable it writes the decoded shape; when the read or the decoding fails
// it falls back to the planned identity, so the id stays tracked. A framework
// create keeps state written before an error and Terraform marks such a
// resource tainted, so a create that fails after the deployment was accepted
// leaves a tracked resource (destroyed and recreated by the next apply)
// instead of an untracked remote cluster. It reports whether the state was
// written.
func hsmTrackAcceptedCluster(ctx context.Context, resp *resource.CreateResponse, plan *clusterResourceModel, getCluster hsmClusterGetter, clusterId string) bool {
	cluster, err := getCluster(ctx, clusterId, 10*time.Second)
	if err == nil && cluster != nil {
		if model, stateErr := hsmClusterStateModel(ctx, cluster, plan, false); stateErr == nil {
			resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
			return !resp.Diagnostics.HasError()
		}
	}
	// The cluster exists (its id is known) but its shape could not be read or
	// decoded. Record the planned identity anyway so the resource stays
	// tracked (tainted); the next refresh recovers the remote shape.
	resp.Diagnostics.Append(resp.State.Set(ctx, hsmPlanFallbackStateModel(plan, clusterId))...)
	return !resp.Diagnostics.HasError()
}

// hsmReportUncertainCreate reports a create whose failure left the result
// uncertain while a same-name cluster is already visible. The product exposes
// no request correlation or idempotency token, so a same-name match cannot
// prove this request created the cluster; the provider therefore never writes
// such a cluster into the create state — recording it would mark the resource
// tainted and the next apply would destroy a cluster that may belong to
// another request. Instead the error lists the candidate id and the manual
// ownership check (and terraform import) the operator must run first.
func hsmReportUncertainCreate(resp *resource.CreateResponse, callErr error, clusterName, clusterId string) {
	resp.Diagnostics.AddError(
		fmt.Sprintf("Creating %s: the create result is uncertain", clusterTypeName),
		fmt.Sprintf("QuickDeployCluster failed with %v, and a cluster named %s now exists (id %s). The product exposes no request correlation or idempotency token, so this provider cannot prove which request created it, and the cluster was NOT recorded in the Terraform state. Verify with the account owner whether the failed request created this cluster; if it did, track it with `terraform import alicloud_hsm_cluster.<name> %s` before applying any plan. If the cluster belongs to another request, correct the cause (for example choose another cluster_name) and apply again.", callErr, clusterName, clusterId, clusterId),
	)
}

// hsmReportExhaustedBeforeConfirmation handles a create walk whose operation
// budget ran out after the deployment was accepted and the cluster id became
// trusted (from this request's job payload, or from the name lookup after
// this request's job succeeded) but before the visibility wait could run. The
// cluster is recorded in the state in a bounded detached context — a
// framework create keeps state written before an error and Terraform marks
// such a resource tainted — so it stays tracked instead of leaking untracked.
func hsmReportExhaustedBeforeConfirmation(callerCtx, operationCtx context.Context, resp *resource.CreateResponse, plan *clusterResourceModel, getCluster hsmClusterGetter, clusterId string, budgetErr error) {
	lookupCtx, cancelLookup := hsmRecoveryContext(callerCtx, operationCtx)
	defer cancelLookup()
	if hsmTrackAcceptedCluster(lookupCtx, resp, plan, getCluster, clusterId) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: operation budget", clusterTypeName),
			fmt.Sprintf("The operation budget ran out after the cluster %s was created, before its visibility could be confirmed: %v. The cluster is recorded in the Terraform state and Terraform marked it tainted, so the next `terraform apply` will destroy and recreate it; run `terraform state rm alicloud_hsm_cluster.<name>` first if this request should not own it.", clusterId, budgetErr),
		)
		return
	}
	resp.Diagnostics.AddError(
		fmt.Sprintf("Creating %s: operation budget", clusterTypeName),
		fmt.Sprintf("The operation budget ran out after the cluster %s was created, before its visibility could be confirmed, and recording it in the Terraform state failed: %v. The cluster is not tracked; import it with `terraform import alicloud_hsm_cluster.<name> %s` before applying any plan.", clusterId, budgetErr, clusterId),
	)
}

// hsmReportUnfollowableJob handles a QuickDeployCluster answer whose job
// cannot be followed (no readable Job object, no JobId, or an operation
// budget that ran out before the job wait could start). The request was
// accepted, so the deployment may still run: the cluster name is looked up
// once in a bounded detached context, and a visible cluster is recorded in
// the state (tainted) before the error is raised.
func hsmReportUnfollowableJob(callerCtx, operationCtx context.Context, resp *resource.CreateResponse, plan *clusterResourceModel, findClusterByName hsmClusterNameFinder, getCluster hsmClusterGetter, clusterName, reason string) {
	lookupCtx, cancelLookup := hsmRecoveryContext(callerCtx, operationCtx)
	defer cancelLookup()
	clusterId, lookupErr := findClusterByName(lookupCtx, clusterName, 30*time.Second)
	if lookupErr == nil && clusterId != "" && hsmTrackAcceptedCluster(lookupCtx, resp, plan, getCluster, clusterId) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: following the deployment job", clusterTypeName),
			fmt.Sprintf("QuickDeployCluster succeeded for cluster name %s, but %s, so the deployment job cannot be followed. A cluster named %s is already visible (id %s) and is recorded in the Terraform state; Terraform marked it tainted, so the next `terraform apply` will destroy and recreate it. Run `terraform state rm alicloud_hsm_cluster.<name>` first if this request should not own it.", clusterName, reason, clusterName, clusterId),
		)
		return
	}
	resp.Diagnostics.AddError(
		fmt.Sprintf("Creating %s: following the deployment job", clusterTypeName),
		fmt.Sprintf("QuickDeployCluster succeeded for cluster name %s, but %s, so the deployment job cannot be followed. No cluster with that name is visible yet, so the deployment result is unknown. Run terraform refresh (or apply again) and resolve ownership before applying any plan.", clusterName, reason),
	)
}

// hsmReportExhaustedBeforeLocating handles a create walk whose operation
// budget ran out after the deployment job succeeded but before the created
// cluster could be located by name (the job payload carried no cluster id).
// The job's success proves this request owns the deployment, so the cluster
// name is looked up once in a bounded detached context and a visible cluster
// is recorded in the state (tainted) before the error is raised — it stays
// tracked instead of leaking untracked. A cluster that is not visible yet,
// or a lookup that itself fails, is reported with the recovery guidance.
func hsmReportExhaustedBeforeLocating(callerCtx, operationCtx context.Context, resp *resource.CreateResponse, plan *clusterResourceModel, findClusterByName hsmClusterNameFinder, getCluster hsmClusterGetter, clusterName, jobId string, budgetErr error) {
	lookupCtx, cancelLookup := hsmRecoveryContext(callerCtx, operationCtx)
	defer cancelLookup()
	clusterId, lookupErr := findClusterByName(lookupCtx, clusterName, 30*time.Second)
	if lookupErr == nil && clusterId != "" {
		if hsmTrackAcceptedCluster(lookupCtx, resp, plan, getCluster, clusterId) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: operation budget", clusterTypeName),
				fmt.Sprintf("The operation budget ran out after the deployment job %s of cluster name %s succeeded, before the created cluster could be located: %v. A cluster named %s now exists (id %s) and is recorded in the Terraform state; Terraform marked it tainted, so the next `terraform apply` will destroy and recreate it. Run `terraform state rm alicloud_hsm_cluster.<name>` first if this request should not own it.", jobId, clusterName, budgetErr, clusterName, clusterId),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: operation budget", clusterTypeName),
			fmt.Sprintf("The operation budget ran out after the deployment job %s of cluster name %s succeeded, before the created cluster could be located, and recording the visible cluster (id %s) in the Terraform state failed: %v. The cluster is not tracked; import it with `terraform import alicloud_hsm_cluster.<name> %s` before applying any plan.", jobId, clusterName, clusterId, budgetErr, clusterId),
		)
		return
	}
	if lookupErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: operation budget", clusterTypeName),
			fmt.Sprintf("The operation budget ran out after the deployment job %s of cluster name %s succeeded, before the created cluster could be located: %v. Checking whether a cluster named %s was created also failed: %v. The provider cannot confirm the deployment result. Run terraform refresh (or apply again) and resolve ownership before applying any plan.", jobId, clusterName, budgetErr, clusterName, lookupErr),
		)
		return
	}
	resp.Diagnostics.AddError(
		fmt.Sprintf("Creating %s: operation budget", clusterTypeName),
		fmt.Sprintf("The operation budget ran out after the deployment job %s of cluster name %s succeeded, before the created cluster could be located: %v. No cluster with that name is visible yet, so the deployment result is not confirmed. Run terraform refresh (or apply again) and resolve ownership before applying any plan.", jobId, clusterName, budgetErr),
	)
}

// hsmStringListMembershipRequiresReplace forces replacement only when the
// list membership changes. The product reports the deployment lists in its
// own order, so an order-only difference — for example the state recovered
// from the Instances and Zones collections after an import — must not plan a
// destructive replacement; it converges through the regular update, where the
// planned order is written into the state.
func hsmStringListMembershipRequiresReplace() planmodifier.List {
	return listplanmodifier.RequiresReplaceIf(
		func(ctx context.Context, req planmodifier.ListRequest, resp *listplanmodifier.RequiresReplaceIfFuncResponse) {
			if req.PlanValue.IsUnknown() || req.StateValue.IsUnknown() {
				// The membership cannot be compared until the values are
				// known; this modifier does not force a replacement.
				return
			}
			if hsmStringListHasUnknownElements(req.PlanValue) || hsmStringListHasUnknownElements(req.StateValue) {
				// The list length is known but individual elements are not —
				// for example [var.existing_vsw, alicloud_vswitch.new.id]
				// during a create. The membership cannot be compared yet, so
				// this modifier does not error; it conservatively requires a
				// replacement while the tracked list is non-empty, and a
				// create (null state) simply waits for the values to resolve.
				resp.RequiresReplace = !req.StateValue.IsNull() && len(req.StateValue.Elements()) > 0
				return
			}
			planValues, planErr := hsmStringListValue(req.PlanValue)
			if planErr != nil {
				resp.Diagnostics.AddAttributeError(req.Path,
					"Comparing the planned list membership",
					planErr.Error(),
				)
				return
			}
			stateValues, stateErr := hsmStringListValue(req.StateValue)
			if stateErr != nil {
				resp.Diagnostics.AddAttributeError(req.Path,
					"Comparing the tracked list membership",
					stateErr.Error(),
				)
				return
			}
			resp.RequiresReplace = !hsmStringListEqual(planValues, stateValues)
		},
		"If the membership of this attribute changes, Terraform will destroy and recreate the resource. Reordering the same values does not force replacement.",
		"If the membership of this attribute changes, Terraform will destroy and recreate the resource. Reordering the same values does not force replacement.",
	)
}

// hsmOperationBudget bounds one lifecycle operation. Every stage of the
// operation (RPC, job wait, visibility/gone wait) spends the same deadline
// instead of restarting a full timeout, so the configured
// timeouts.<operation> is a ceiling for the whole operation and a cancelled
// Terraform lifecycle still aborts the stage in flight.
func hsmOperationBudget(ctx context.Context, timeout time.Duration) (context.Context, func() time.Duration, context.CancelFunc) {
	deadline := time.Now().Add(timeout)
	operationCtx, cancel := context.WithDeadline(ctx, deadline)
	return operationCtx, func() time.Duration { return time.Until(deadline) }, cancel
}

// hsmStringListValue reads a known list of strings. A null or unknown list is
// an empty slice; an element that is null or unknown is an error because the
// request cannot be built from a value Terraform has not resolved.
func hsmStringListValue(list types.List) ([]string, error) {
	if list.IsNull() || list.IsUnknown() {
		return nil, nil
	}
	values := make([]string, 0, len(list.Elements()))
	for i, element := range list.Elements() {
		value, ok := element.(types.String)
		if !ok {
			return nil, fmt.Errorf("element %d has unexpected type %T", i, element)
		}
		if value.IsNull() || value.IsUnknown() {
			return nil, fmt.Errorf("element %d must be a known string", i)
		}
		if value.ValueString() == "" {
			return nil, fmt.Errorf("element %d must be a non-empty string", i)
		}
		values = append(values, value.ValueString())
	}
	return values, nil
}

// hsmStringListHasUnknownElements reports whether a known list still carries
// individual unknown elements — for example a planned
// [var.existing_vsw, alicloud_vswitch.new.id] whose second element has not
// resolved yet. Such a list is neither null nor wholly unknown, but its
// membership cannot be compared either, so the plan modifiers treat it as
// not-yet-comparable instead of rejecting the plan.
func hsmStringListHasUnknownElements(list types.List) bool {
	if list.IsNull() || list.IsUnknown() {
		return false
	}
	for _, element := range list.Elements() {
		if value, ok := element.(types.String); ok && value.IsUnknown() {
			return true
		}
	}
	return false
}

// hsmStringListEqual compares two string lists ignoring order, because the
// server reports the whitelist as one string whose order is not contractual.
func hsmStringListEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	counts := make(map[string]int, len(a))
	for _, v := range a {
		counts[v]++
	}
	for _, v := range b {
		counts[v]--
		if counts[v] < 0 {
			return false
		}
	}
	return true
}

// hsmKnownEmptyStringList reports whether the list is a known empty list of
// strings — the configured `whitelist = []` — as opposed to null, unknown or
// a non-empty list.
func hsmKnownEmptyStringList(list types.List) bool {
	if list.IsNull() || list.IsUnknown() {
		return false
	}
	return len(list.Elements()) == 0
}

// hsmEmptyOrClearedWhitelist resolves the whitelist attribute when the remote
// reports an empty whitelist — an empty string or an omitted field, which the
// provider cannot tell apart. A known empty prior list stays the empty list,
// so the Optional attribute configured as `whitelist = []` neither flips to
// null (a null state against a known empty plan is an apply inconsistency,
// and a null state against an empty plan is a permanent diff) nor hides a
// drift. A non-empty prior list is cleared to null on a refresh so the drift
// stays visible, and preserved on an apply confirmation so the written state
// matches the applied plan; the next refresh then exposes the drift. A null
// or unknown prior has nothing to preserve and becomes null.
func hsmEmptyOrClearedWhitelist(prior types.List, refresh bool) types.List {
	if hsmKnownEmptyStringList(prior) {
		return prior
	}
	if refresh {
		return types.ListNull(types.StringType)
	}
	return prior
}

// hsmClusterStateModel maps a GetCluster response object onto the resource
// model. The refresh flag selects how an omitted Whitelist is treated: during
// a refresh (Read) an omitted field clears a non-empty prior list, so drift
// stays visible when the product reports an empty whitelist by omitting the
// field; during an apply confirmation (create, update and the create-recovery
// paths, where prior is the plan) the prior value is preserved so the written
// state stays identical to the applied plan. Request-only fields
// (instance_id_list / vswitch_id_list whenever the prior state carries them)
// are preserved from the prior plan/state so a refresh does not lose them; on
// an import, which has no prior values, the two deployment lists are recovered
// from the Instances and Zones collections. A field that is present but has an
// unexpected type is an error, because mapping it to null would silently
// overwrite a valid state value.
func hsmClusterStateModel(ctx context.Context, object map[string]interface{}, prior *clusterResourceModel, refresh bool) (clusterResourceModel, error) {
	model := clusterResourceModel{
		Id:       types.StringValue(hsmStringValue(object["ClusterId"])),
		Timeouts: prior.Timeouts,
	}
	if model.Id.ValueString() == "" {
		return clusterResourceModel{}, fmt.Errorf("the GetCluster response does not carry a ClusterId")
	}
	str := func(key string) (types.String, error) {
		raw, present := object[key]
		if !present || raw == nil {
			return types.StringNull(), nil
		}
		if v, ok := raw.(string); ok {
			return types.StringValue(v), nil
		}
		return types.StringNull(), fmt.Errorf("the %s field has unexpected type %T", key, raw)
	}
	intVal := func(key string) (types.Int64, error) {
		raw, present := object[key]
		if !present || raw == nil {
			return types.Int64Null(), nil
		}
		switch v := raw.(type) {
		case int:
			return types.Int64Value(int64(v)), nil
		case int64:
			return types.Int64Value(v), nil
		case float64:
			parsed, ok := hsmStrictFloatInt(v, key)
			if !ok {
				return types.Int64Null(), fmt.Errorf("the %s field %v is not an integer", key, v)
			}
			return types.Int64Value(parsed), nil
		case string:
			parsed, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
			if err != nil {
				return types.Int64Null(), fmt.Errorf("the %s field %q is not an integer", key, v)
			}
			return types.Int64Value(parsed), nil
		default:
			return types.Int64Null(), fmt.Errorf("the %s field has unexpected type %T", key, raw)
		}
	}
	boolVal := func(key string) (types.Bool, error) {
		raw, present := object[key]
		if !present || raw == nil {
			return types.BoolNull(), nil
		}
		if v, ok := raw.(bool); ok {
			return types.BoolValue(v), nil
		}
		return types.BoolNull(), fmt.Errorf("the %s field has unexpected type %T", key, raw)
	}

	var err error
	if model.ClusterName, err = str("ClusterName"); err != nil {
		return clusterResourceModel{}, err
	}
	if model.Status, err = str("Status"); err != nil {
		return clusterResourceModel{}, err
	}
	if model.CreateTime, err = intVal("CreateTime"); err != nil {
		return clusterResourceModel{}, err
	}
	if model.RegionId, err = str("RegionId"); err != nil {
		return clusterResourceModel{}, err
	}
	if model.DeviceType, err = str("DeviceType"); err != nil {
		return clusterResourceModel{}, err
	}
	if model.ClusterCsr, err = str("ClusterCsr"); err != nil {
		return clusterResourceModel{}, err
	}
	if model.ClusterCertificate, err = str("ClusterCertificate"); err != nil {
		return clusterResourceModel{}, err
	}
	if model.ClusterOwnerCertificate, err = str("ClusterOwnerCertificate"); err != nil {
		return clusterResourceModel{}, err
	}
	if model.Size, err = intVal("Size"); err != nil {
		return clusterResourceModel{}, err
	}
	if model.ClusterMode, err = intVal("ClusterMode"); err != nil {
		return clusterResourceModel{}, err
	}
	if model.EntityCertExpireTime, err = str("EntityCertExpireTime"); err != nil {
		return clusterResourceModel{}, err
	}
	if model.KmsInstanceId, err = str("KmsInstanceId"); err != nil {
		return clusterResourceModel{}, err
	}
	if model.CertManaged, err = boolVal("CertManaged"); err != nil {
		return clusterResourceModel{}, err
	}
	if model.VpcId, err = str("VpcId"); err != nil {
		return clusterResourceModel{}, err
	}

	// The whitelist is reported as a comma-separated string; the provider
	// splits it back into the list attribute. An empty string or an omitted
	// field both mean the remote whitelist is empty, but the provider cannot
	// tell an emptied whitelist from a product that simply omits the field.
	// A known empty prior list (the configured `whitelist = []`) is therefore
	// preserved as the empty list, so an explicitly configured empty whitelist
	// does not flip to null and produce a permanent diff or an apply
	// inconsistency; a non-empty prior list is cleared to null on a refresh so
	// a real drift stays visible, and preserved on an apply confirmation so
	// the written state matches the applied plan, with the next refresh
	// exposing the drift.
	whitelistRaw, whitelistPresent := object["Whitelist"]
	if whitelistPresent && whitelistRaw != nil {
		whitelistString, ok := whitelistRaw.(string)
		if !ok {
			return clusterResourceModel{}, fmt.Errorf("the Whitelist field has unexpected type %T", whitelistRaw)
		}
		whitelist, splitErr := hsmWhitelistFromString(whitelistString)
		if splitErr != nil {
			return clusterResourceModel{}, splitErr
		}
		if whitelist == nil {
			model.Whitelist = hsmEmptyOrClearedWhitelist(prior.Whitelist, refresh)
		} else if priorValues, priorErr := hsmStringListValue(prior.Whitelist); priorErr == nil && hsmStringListEqual(whitelist, priorValues) {
			// The server order of the comma-separated string is not
			// contractual, while Terraform compares lists element by element.
			// When the entries match the prior list (which is the plan during
			// create and update), keep the requested order so the applied
			// value stays identical to the plan and the next refresh does not
			// report a spurious diff.
			model.Whitelist = prior.Whitelist
		} else {
			list, diags := types.ListValueFrom(ctx, types.StringType, whitelist)
			if diags.HasError() {
				return clusterResourceModel{}, fmt.Errorf("encoding the whitelist: %v", diags)
			}
			model.Whitelist = list
		}
	} else {
		model.Whitelist = hsmEmptyOrClearedWhitelist(prior.Whitelist, refresh)
	}

	if model.VpcId.IsNull() || model.VpcId.ValueString() == "" {
		model.VpcId = wire.KnownValue(prior.VpcId).(types.String)
	}

	// Deployment-time fields are not reported as the request collections, so
	// the prior values (which force replacement when changed) are preserved; a
	// refresh must not plan a replacement only because the product reports the
	// membership in a different order than the request. An import has no prior
	// values, though, so the membership is recovered from the Instances and
	// Zones collections: without that recovery the imported state stays null
	// and every subsequent plan would show a replacement.
	model.InstanceIdList = wire.KnownValue(prior.InstanceIdList).(types.List)
	if model.InstanceIdList.IsNull() {
		model.InstanceIdList = hsmStringListFromRows(ctx, object["Instances"], "InstanceId")
	}
	model.VswitchIdList = wire.KnownValue(prior.VswitchIdList).(types.List)
	if model.VswitchIdList.IsNull() {
		model.VswitchIdList = hsmStringListFromRows(ctx, object["Zones"], "VSwitchId")
	}
	if model.CertManaged.IsNull() {
		model.CertManaged = wire.KnownValue(prior.CertManaged).(types.Bool)
	}

	zones, zonesErr := hsmZonesListValue(ctx, object["Zones"])
	if zonesErr != nil {
		return clusterResourceModel{}, zonesErr
	}
	model.Zones = zones

	instances, instancesErr := hsmClusterInstancesListValue(ctx, object["Instances"])
	if instancesErr != nil {
		return clusterResourceModel{}, instancesErr
	}
	model.Instances = instances

	return model, nil
}

// hsmPlanFallbackStateModel builds a minimal create state from the plan for a
// cluster whose id is known but whose current shape cannot be read or decoded.
// Terraform has already resolved the planned values, so they are copied
// as-is; computed attributes the plan still reports as unknown are written as
// null (a state cannot hold unknown values) and the next refresh recovers the
// remote shape. Writing this state before the create error is raised keeps the
// deployed cluster tracked — a framework create keeps state written before an
// error and Terraform marks such a resource tainted — instead of leaking an
// unmanaged remote cluster.
func hsmPlanFallbackStateModel(plan *clusterResourceModel, clusterId string) clusterResourceModel {
	model := *plan
	model.Id = types.StringValue(clusterId)
	model.Timeouts = plan.Timeouts
	model.CertManaged = wire.KnownValue(plan.CertManaged).(types.Bool)
	model.Status = wire.KnownValue(plan.Status).(types.String)
	model.CreateTime = wire.KnownValue(plan.CreateTime).(types.Int64)
	model.RegionId = wire.KnownValue(plan.RegionId).(types.String)
	model.DeviceType = wire.KnownValue(plan.DeviceType).(types.String)
	model.ClusterCsr = wire.KnownValue(plan.ClusterCsr).(types.String)
	model.ClusterCertificate = wire.KnownValue(plan.ClusterCertificate).(types.String)
	model.ClusterOwnerCertificate = wire.KnownValue(plan.ClusterOwnerCertificate).(types.String)
	model.Size = wire.KnownValue(plan.Size).(types.Int64)
	model.ClusterMode = wire.KnownValue(plan.ClusterMode).(types.Int64)
	model.EntityCertExpireTime = wire.KnownValue(plan.EntityCertExpireTime).(types.String)
	model.KmsInstanceId = wire.KnownValue(plan.KmsInstanceId).(types.String)
	model.Zones = wire.KnownValue(plan.Zones).(types.List)
	model.Instances = wire.KnownValue(plan.Instances).(types.List)
	return model
}

// hsmStringListFromRows recovers one deployment-time list from a GetCluster
// collection; it is only used when the prior value is absent, which happens on
// an import. Rows without the field or with an empty value are skipped, and an
// empty result leaves the attribute null.
func hsmStringListFromRows(ctx context.Context, raw interface{}, field string) types.List {
	rows, ok := raw.([]interface{})
	if !ok {
		return types.ListNull(types.StringType)
	}
	values := make([]string, 0, len(rows))
	for _, row := range rows {
		object, ok := row.(map[string]interface{})
		if !ok {
			continue
		}
		if value := hsmStringValue(object[field]); value != "" {
			values = append(values, value)
		}
	}
	if len(values) == 0 {
		return types.ListNull(types.StringType)
	}
	list, diags := types.ListValueFrom(ctx, types.StringType, values)
	if diags.HasError() {
		return types.ListNull(types.StringType)
	}
	return list
}

// hsmStrictFloatInt converts a float64 to int64 when it is integral, finite
// and representable.
func hsmStrictFloatInt(value float64, name string) (int64, bool) {
	_ = name
	if value != value || value < float64(-1<<63) || value >= float64(1<<63) || float64(int64(value)) != value {
		return 0, false
	}
	return int64(value), true
}

// hsmWhitelistFromString splits a whitelist reported as one string into the
// list attribute values. The product documents the GetCluster Whitelist field
// as a string (for example "130.176.XX.XX") without publishing its encoding,
// so comma is used and surrounding whitespace is trimmed; this assumption is
// recorded in the delivery report. A nil result means the string was empty.
func hsmWhitelistFromString(value string) ([]string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil, nil
	}
	parts := strings.Split(trimmed, ",")
	whitelist := make([]string, 0, len(parts))
	for _, part := range parts {
		entry := strings.TrimSpace(part)
		if entry == "" {
			return nil, fmt.Errorf("the Whitelist value %q contains an empty entry", value)
		}
		whitelist = append(whitelist, entry)
	}
	return whitelist, nil
}

func hsmZoneObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"vswitch_id": types.StringType,
		"zone_id":    types.StringType,
	}}
}

func hsmClusterInstanceObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"instance_id": types.StringType,
		"node_id":     types.Int64Type,
		"master":      types.BoolType,
	}}
}

// hsmZonesListValue decodes the GetCluster Zones collection.
func hsmZonesListValue(ctx context.Context, raw interface{}) (types.List, error) {
	if raw == nil {
		return types.ListNull(hsmZoneObjectType()), nil
	}
	rows, ok := raw.([]interface{})
	if !ok {
		return types.ListNull(hsmZoneObjectType()), fmt.Errorf("the Zones field has unexpected type %T", raw)
	}
	if len(rows) == 0 {
		return types.ListNull(hsmZoneObjectType()), nil
	}
	zones := make([]attr.Value, 0, len(rows))
	for i, row := range rows {
		object, ok := row.(map[string]interface{})
		if !ok {
			return types.ListNull(hsmZoneObjectType()), fmt.Errorf("the Zones element %d has unexpected type %T", i, row)
		}
		vswitchId := hsmStringValue(object["VSwitchId"])
		zoneId := hsmStringValue(object["ZoneId"])
		if vswitchId == "" || zoneId == "" {
			return types.ListNull(hsmZoneObjectType()), fmt.Errorf("the Zones element %d must carry a VSwitchId and a ZoneId", i)
		}
		value, objDiags := types.ObjectValue(hsmZoneObjectType().AttrTypes, map[string]attr.Value{
			"vswitch_id": types.StringValue(vswitchId),
			"zone_id":    types.StringValue(zoneId),
		})
		if objDiags.HasError() {
			return types.ListNull(hsmZoneObjectType()), fmt.Errorf("encoding the Zones element %d: %v", i, objDiags)
		}
		zones = append(zones, value)
	}
	list, diags := types.ListValue(hsmZoneObjectType(), zones)
	if diags.HasError() {
		return types.ListNull(hsmZoneObjectType()), fmt.Errorf("encoding the Zones collection: %v", diags)
	}
	return list, nil
}

// hsmClusterInstancesListValue decodes the GetCluster Instances collection.
func hsmClusterInstancesListValue(ctx context.Context, raw interface{}) (types.List, error) {
	if raw == nil {
		return types.ListNull(hsmClusterInstanceObjectType()), nil
	}
	rows, ok := raw.([]interface{})
	if !ok {
		return types.ListNull(hsmClusterInstanceObjectType()), fmt.Errorf("the Instances field has unexpected type %T", raw)
	}
	if len(rows) == 0 {
		return types.ListNull(hsmClusterInstanceObjectType()), nil
	}
	instances := make([]attr.Value, 0, len(rows))
	for i, row := range rows {
		object, ok := row.(map[string]interface{})
		if !ok {
			return types.ListNull(hsmClusterInstanceObjectType()), fmt.Errorf("the Instances element %d has unexpected type %T", i, row)
		}
		instanceId := hsmStringValue(object["InstanceId"])
		if instanceId == "" {
			return types.ListNull(hsmClusterInstanceObjectType()), fmt.Errorf("the Instances element %d must carry an InstanceId", i)
		}
		master := false
		if rawMaster, present := object["Master"]; present && rawMaster != nil {
			value, ok := rawMaster.(bool)
			if !ok {
				return types.ListNull(hsmClusterInstanceObjectType()), fmt.Errorf("the Instances element %d Master field has unexpected type %T", i, rawMaster)
			}
			master = value
		}
		var nodeId types.Int64
		if rawNodeId, present := object["NodeId"]; present && rawNodeId != nil {
			switch value := rawNodeId.(type) {
			case int:
				nodeId = types.Int64Value(int64(value))
			case int64:
				nodeId = types.Int64Value(value)
			case float64:
				parsed, integral := hsmStrictFloatInt(value, "NodeId")
				if !integral {
					return types.ListNull(hsmClusterInstanceObjectType()), fmt.Errorf("the Instances element %d NodeId field %v is not an integer", i, value)
				}
				nodeId = types.Int64Value(parsed)
			default:
				return types.ListNull(hsmClusterInstanceObjectType()), fmt.Errorf("the Instances element %d NodeId field has unexpected type %T", i, rawNodeId)
			}
		} else {
			nodeId = types.Int64Null()
		}
		value, objDiags := types.ObjectValue(hsmClusterInstanceObjectType().AttrTypes, map[string]attr.Value{
			"instance_id": types.StringValue(instanceId),
			"node_id":     nodeId,
			"master":      types.BoolValue(master),
		})
		if objDiags.HasError() {
			return types.ListNull(hsmClusterInstanceObjectType()), fmt.Errorf("encoding the Instances element %d: %v", i, objDiags)
		}
		instances = append(instances, value)
	}
	list, diags := types.ListValue(hsmClusterInstanceObjectType(), instances)
	if diags.HasError() {
		return types.ListNull(hsmClusterInstanceObjectType()), fmt.Errorf("encoding the Instances collection: %v", diags)
	}
	return list, nil
}
