package cloudfirewall

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"net/url"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const (
	assetTypeName = "alicloud_cloud_firewall_asset"

	assetProduct    = "Cloudfw"
	assetAPIVersion = "2017-12-07"

	assetEnableAction  = "PutEnableFwSwitch"
	assetDisableAction = "PutDisableFwSwitch"
	assetListAction    = "DescribeAssetList"

	// DescribeAssetList only offers the fuzzy SearchItem filter, so a read pages
	// the matches and picks the entry whose InternetAddress equals the resource
	// id instead of trusting the first row.
	assetPageSize = 50

	assetDefaultTimeout = 5 * time.Minute
	assetReadTimeout    = 1 * time.Minute
	assetPollInterval   = 5 * time.Second
)

var (
	_ resource.Resource                = &assetResource{}
	_ resource.ResourceWithImportState = &assetResource{}
	_ resource.ResourceWithModifyPlan  = &assetResource{}

	errAssetNotFound = errors.New("cloud firewall asset not found")
)

func NewAssetResource() resource.Resource {
	return &assetResource{readTimeout: assetReadTimeout}
}

func NewAssetResourceWithReadTimeout(readTimeout time.Duration) resource.Resource {
	return &assetResource{readTimeout: readTimeout}
}

type assetResource struct {
	fwadapt.ResourceBase
	readTimeout time.Duration
}

type assetResourceModel struct {
	Id                 types.String   `tfsdk:"id"`
	Timeouts           timeouts.Value `tfsdk:"timeouts"`
	InternetAddress    types.String   `tfsdk:"internet_address"`
	IpVersion          types.String   `tfsdk:"ip_version"`
	MemberUid          types.Int64    `tfsdk:"member_uid"`
	AliUid             types.Int64    `tfsdk:"ali_uid"`
	BindInstanceId     types.String   `tfsdk:"bind_instance_id"`
	BindInstanceName   types.String   `tfsdk:"bind_instance_name"`
	IntranetAddress    types.String   `tfsdk:"intranet_address"`
	Name               types.String   `tfsdk:"name"`
	Note               types.String   `tfsdk:"note"`
	ProtectStatus      types.String   `tfsdk:"protect_status"`
	RegionId           types.String   `tfsdk:"region_id"`
	RegionStatus       types.String   `tfsdk:"region_status"`
	ResourceInstanceId types.String   `tfsdk:"resource_instance_id"`
	ResourceType       types.String   `tfsdk:"resource_type"`
	SgStatus           types.String   `tfsdk:"sg_status"`
	SgStatusTime       types.Int64    `tfsdk:"sg_status_time"`
	SyncStatus         types.String   `tfsdk:"sync_status"`
	Type               types.String   `tfsdk:"type"`
}

func (r *assetResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = assetTypeName
}

func (r *assetResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The resource ID, which is the public IP address of the asset.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"internet_address": schema.StringAttribute{
				Required:    true,
				Description: "The public IP address of the asset. Changing it replaces the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"ip_version": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The IP version of the asset: 4 for IPv4 and 6 for IPv6. When omitted, the address family determines the version. Changing it replaces the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("4", "6"),
				},
			},
			"member_uid": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The UID of the Cloud Firewall member account that owns the asset. Leave unset to operate on the assets of the account running Terraform; explicitly configuring that account's UID for a new or replacement resource is rejected. Same-identity import and no-op configuration retain response normalization. Changing it replaces the resource.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
					int64planmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"ali_uid": schema.Int64Attribute{
				Computed:    true,
				Description: "The UID of the main account associated with the asset. For a Cloud Firewall member-account asset, this is the main account of the member account identified by member_uid, not the member account itself.",
			},
			"bind_instance_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the cloud instance bound to the asset.",
			},
			"bind_instance_name": schema.StringAttribute{
				Computed:    true,
				Description: "The name of the cloud instance bound to the asset.",
			},
			"intranet_address": schema.StringAttribute{
				Computed:    true,
				Description: "The private IP address of the asset.",
			},
			"name": schema.StringAttribute{
				Computed:    true,
				Description: "The name of the asset.",
			},
			"note": schema.StringAttribute{
				Computed:    true,
				Description: "The reason reported when the asset cannot be protected. Valid values: REGION_NOT_SUPPORT and NETWORK_NOT_SUPPORT.",
			},
			"protect_status": schema.StringAttribute{
				Computed:    true,
				Description: "The Cloud Firewall protection status of the asset: open, opening, closed or closing.",
			},
			"region_id": schema.StringAttribute{
				Computed:    true,
				Description: "The region ID of the asset.",
			},
			"region_status": schema.StringAttribute{
				Computed:    true,
				Description: "Whether the region of the asset supports enabling Cloud Firewall protection. Valid values: enable and disable.",
			},
			"resource_instance_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the cloud resource that the asset represents.",
			},
			"resource_type": schema.StringAttribute{
				Computed:    true,
				Description: "The type of the asset, for example EIP, EcsPublicIP or NatPublicIP.",
			},
			"sg_status": schema.StringAttribute{
				Computed:    true,
				Description: "The security group status of the asset. Valid values: pass, block and unsupport.",
			},
			"sg_status_time": schema.Int64Attribute{
				Computed:    true,
				Description: "The Unix timestamp in seconds of the security group status.",
			},
			"sync_status": schema.StringAttribute{
				Computed:    true,
				Description: "Whether the asset supports traffic redirection by Cloud Firewall. Valid values: enable and disable.",
			},
			"type": schema.StringAttribute{
				Computed:    true,
				Description: "The type of the asset reported by Cloud Firewall, for example eip. The API marks this field as deprecated; resource_type carries the current classification.",
			},
		},
	}
}

// ModifyPlan rejects an explicitly configured running account UID when a create
// or replacement needs a new scope. Import-generated configuration for the same
// identity keeps the response normalization used by Read and Delete.
func (r *assetResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	// Only a configured member_uid is a scope decision: the planned value can also
	// be the account UID that a previous read stored in the state.
	var config, plan, state assetResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if !req.State.Raw.IsNull() {
		resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	if !config.InternetAddress.IsUnknown() {
		if err := assetValidateAddressAndVersion(config.InternetAddress.ValueString(), config.IpVersion.ValueString()); err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Planning %s: invalid address configuration", assetTypeName), err.Error())
			return
		}
	}
	configuredMemberUid := assetInt64FromState(config.MemberUid)
	priorMemberUid := assetInt64FromState(state.MemberUid)
	createOrReplace := req.State.Raw.IsNull()
	if !createOrReplace {
		createOrReplace = !plan.InternetAddress.Equal(state.InternetAddress) ||
			!plan.IpVersion.Equal(state.IpVersion) ||
			!plan.MemberUid.Equal(state.MemberUid)
	}
	if createOrReplace {
		if _, err := r.assetConfiguredMemberScope(configuredMemberUid); err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Planning %s: invalid member_uid", assetTypeName), err.Error())
			return
		}
	} else if _, err := r.assetMemberScope(configuredMemberUid); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Planning %s: invalid member_uid", assetTypeName), err.Error())
		return
	}
	if req.State.Raw.IsNull() {
		return
	}
	memberScopeRemoved := false
	if config.MemberUid.IsNull() && priorMemberUid > 0 {
		client := r.Meta()
		if client != nil {
			accountId, err := client.AccountId()
			if err != nil {
				resp.Diagnostics.AddError(fmt.Sprintf("Planning %s: invalid member_uid", assetTypeName), fmt.Sprintf("the previous member scope cannot be compared with the account running Terraform: %s", err))
				return
			}
			memberScopeRemoved = accountId != "" && accountId != strconv.FormatInt(priorMemberUid, 10)
		}
	}
	if config.IpVersion.IsNull() {
		newVersion := assetIPVersionForAddress(config.InternetAddress.ValueString())
		priorVersion := assetKnownString(state.IpVersion)
		familyChanged := newVersion != "" && !priorVersion.IsNull() && priorVersion.ValueString() != newVersion
		addressChanged := config.InternetAddress.IsUnknown() || !assetSameAddress(config.InternetAddress.ValueString(), state.InternetAddress.ValueString())
		missingPriorReplaced := priorVersion.IsNull() && (addressChanged || memberScopeRemoved)
		if familyChanged || config.InternetAddress.IsUnknown() || missingPriorReplaced {
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("ip_version"), types.StringUnknown())...)
			resp.RequiresReplace = append(resp.RequiresReplace, path.Root("ip_version"))
		}
	}
	if memberScopeRemoved {
		// Removing a configured member scope must replace the resource with the
		// running account scope. Keep the new value unknown so apply can return the
		// actual UID without disagreeing with the plan.
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("member_uid"), types.Int64Unknown())...)
		resp.RequiresReplace = append(resp.RequiresReplace, path.Root("member_uid"))
	}
}

func (r *assetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config assetResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	address := plan.InternetAddress.ValueString()
	if address == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: missing identity", assetTypeName),
			"internet_address must be a non-empty public IP address",
		)
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, assetDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	// One deadline covers the write and the wait for the open protection status.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	ipVersionValue := config.IpVersion
	if ipVersionValue.IsUnknown() {
		ipVersionValue = plan.IpVersion
	}
	ipVersion := ""
	if !ipVersionValue.IsNull() && !ipVersionValue.IsUnknown() {
		ipVersion = ipVersionValue.ValueString()
	}
	if ipVersion == "" {
		ipVersion = assetIPVersionForAddress(address)
	}
	if ipVersion != "" {
		// A replacement can inherit the previous address family's version. The
		// configured value or the new address determines the version actually used.
		plan.IpVersion = types.StringValue(ipVersion)
	} else {
		plan.IpVersion = ipVersionValue
	}
	if err := assetValidateAddressAndVersion(address, ipVersion); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: invalid address configuration", assetTypeName), err.Error())
		return
	}
	// A replacement plan can inherit the previous Computed member_uid. Only the
	// configuration decides the member scope of the new create.
	memberUidValue := config.MemberUid
	if memberUidValue.IsUnknown() {
		memberUidValue = plan.MemberUid
	}
	memberUid, err := r.assetConfiguredMemberScope(assetInt64FromState(memberUidValue))
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: invalid member_uid", assetTypeName), err.Error())
		return
	}
	plan.MemberUid = memberUidValue
	if _, err := r.assetMemberUid(nil, plan.MemberUid); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: resolving the running account UID", assetTypeName), err.Error())
		return
	}

	request := assetWriteRequest(assetEnableAction, address, ipVersion, memberUid)
	writeTimeout := assetWriteBudget(deadline)
	if writeTimeout <= 0 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: operation timeout", assetTypeName),
			fmt.Sprintf("The create budget of %s was exhausted before %s could be issued", operationTimeout, assetEnableAction),
		)
		return
	}
	var writeOutcomeUnknown atomic.Bool
	response, err := helper.RetryRpcPost(opCtx, assetEnableAction, func() (map[string]interface{}, error) {
		response, err := r.Meta().RpcPostWithContext(opCtx, assetProduct, assetAPIVersion, assetEnableAction, nil, request)
		if assetWriteOutcomeUnknown(err) {
			writeOutcomeUnknown.Store(true)
		}
		return response, err
	}, writeTimeout, assetWriteRetryable)
	logs.AddDebug(assetEnableAction, response, request)
	persistUnknownIdentity := func() {
		stateValue, stateErr := r.assetStateFromObject(map[string]interface{}{"InternetAddress": address}, plan)
		if stateErr != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: mapping asset state", assetTypeName), stateErr.Error())
			return
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, stateValue)...)
	}
	if err != nil {
		// A later rejection cannot erase an earlier attempt whose outcome is unknown.
		if writeOutcomeUnknown.Load() || assetWriteOutcomeUnknown(err) {
			persistUnknownIdentity()
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", assetTypeName, assetEnableAction),
			errs.WrapErrorf(err, "Creating %s: calling %s", assetTypeName, assetEnableAction).Error(),
		)
		return
	}
	if abnormal := assetAbnormalResources(response); len(abnormal) > 0 {
		if writeOutcomeUnknown.Load() {
			persistUnknownIdentity()
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", assetTypeName, assetEnableAction),
			fmt.Sprintf("%s rejected the asset %s: AbnormalResourceStatusList is %v", assetEnableAction, address, abnormal),
		)
		return
	}

	// Persist the allocated identity before the asynchronous protection switch:
	// the asset exists remotely from here on, so a failing wait must leave
	// Terraform a resource to taint and destroy. Only known values are written,
	// because a state carrying unknowns would be rejected before it could be
	// tainted.
	stateValue, err := r.assetStateFromObject(map[string]interface{}{"InternetAddress": address}, plan)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: mapping asset state", assetTypeName), err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, stateValue)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := r.waitForProtectStatus(opCtx, address, memberUid, "open", time.Until(deadline))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for protect_status open", assetTypeName),
			err.Error(),
		)
		return
	}
	stateValue, err = r.assetStateFromObject(object, plan)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: mapping asset state", assetTypeName), err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, stateValue)...)
}

func (r *assetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state assetResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		id = state.InternetAddress.ValueString()
	}
	if err := assetValidateAddressAndVersion(id, state.IpVersion.ValueString()); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: invalid address configuration", assetTypeName), err.Error())
		return
	}
	memberUid, err := r.assetMemberScope(assetInt64FromState(state.MemberUid))
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: invalid member scope", assetTypeName), err.Error())
		return
	}
	object, err := r.describeAsset(ctx, id, memberUid, r.readTimeout)
	if err != nil {
		if errors.Is(err, errAssetNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", assetTypeName, assetListAction),
			errs.WrapErrorf(err, "Reading %s: calling %s", assetTypeName, assetListAction).Error(),
		)
		return
	}
	newState, err := r.assetStateFromObject(object, state)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: mapping asset state", assetTypeName), err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
}

// Update only ever follows a timeouts change: every other argument replaces the
// resource. The live asset is read back instead of persisting the Computed
// attributes of the plan, and the new timeouts are carried over from the plan.
func (r *assetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state assetResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := assetValidateAddressAndVersion(state.Id.ValueString(), state.IpVersion.ValueString()); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: invalid address configuration", assetTypeName), err.Error())
		return
	}
	memberUid, err := r.assetMemberScope(assetInt64FromState(state.MemberUid))
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: invalid member scope", assetTypeName), err.Error())
		return
	}
	object, err := r.describeAsset(ctx, state.Id.ValueString(), memberUid, r.readTimeout)
	if err != nil {
		if errors.Is(err, errAssetNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling %s", assetTypeName, assetListAction),
			errs.WrapErrorf(err, "Updating %s: calling %s", assetTypeName, assetListAction).Error(),
		)
		return
	}
	newState, err := r.assetStateFromObject(object, plan)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: mapping asset state", assetTypeName), err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
}

func (r *assetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state assetResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	address := state.InternetAddress.ValueString()
	if address == "" {
		address = state.Id.ValueString()
	}
	if address == "" {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, assetDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	if err := assetValidateAddressAndVersion(address, state.IpVersion.ValueString()); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s: invalid address configuration", assetTypeName), err.Error())
		return
	}
	memberUid, err := r.assetMemberScope(assetInt64FromState(state.MemberUid))
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s: invalid member scope", assetTypeName), err.Error())
		return
	}
	ipVersion := state.IpVersion.ValueString()
	if ipVersion == "" {
		// The write API documents no default for IpVersion, and a resource that
		// was imported, or whose create was interrupted before the read, can reach
		// Delete without one. Read the asset first so the disable request
		// addresses the same address space instead of the server default.
		budget := time.Until(deadline)
		if budget > r.readTimeout {
			budget = r.readTimeout
		}
		object, err := r.describeAsset(opCtx, address, memberUid, budget)
		if err != nil {
			if errors.Is(err, errAssetNotFound) {
				return
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling %s", assetTypeName, assetListAction),
				errs.WrapErrorf(err, "Deleting %s: calling %s", assetTypeName, assetListAction).Error(),
			)
			return
		}
		if raw, ok := object["IpVersion"]; ok {
			ipVersion = assetIpVersion(raw, types.StringNull()).ValueString()
		}
	}
	if ipVersion == "" {
		ipVersion = assetIPVersionForAddress(address)
	}
	request := assetWriteRequest(assetDisableAction, address, ipVersion, memberUid)
	writeTimeout := assetWriteBudget(deadline)
	if writeTimeout <= 0 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: operation timeout", assetTypeName),
			fmt.Sprintf("The delete budget of %s was exhausted before %s could be issued", operationTimeout, assetDisableAction),
		)
		return
	}
	response, err := helper.RetryRpcPost(opCtx, assetDisableAction, func() (map[string]interface{}, error) {
		return r.Meta().RpcPostWithContext(opCtx, assetProduct, assetAPIVersion, assetDisableAction, nil, request)
	}, writeTimeout, assetWriteRetryable)
	logs.AddDebug(assetDisableAction, response, request)
	if err != nil {
		budget := time.Until(deadline)
		if budget > r.readTimeout {
			budget = r.readTimeout
		}
		if budget > 0 {
			if _, describeErr := r.describeAsset(opCtx, address, memberUid, budget); errors.Is(describeErr, errAssetNotFound) {
				return
			}
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling %s", assetTypeName, assetDisableAction),
			errs.WrapErrorf(err, "Deleting %s: calling %s", assetTypeName, assetDisableAction).Error(),
		)
		return
	}
	if abnormal := assetAbnormalResources(response); len(abnormal) > 0 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling %s", assetTypeName, assetDisableAction),
			fmt.Sprintf("%s rejected the asset %s: AbnormalResourceStatusList is %v", assetDisableAction, address, abnormal),
		)
		return
	}

	if _, err := r.waitForProtectStatus(opCtx, address, memberUid, "closed", time.Until(deadline)); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for protect_status closed", assetTypeName),
			err.Error(),
		)
	}
}

func (r *assetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if err := assetValidateAddressAndVersion(req.ID, ""); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Importing %s: invalid address configuration", assetTypeName), err.Error())
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// assetWriteRequest builds the request of PutEnableFwSwitch and
// PutDisableFwSwitch. IpaddrList is the only batch scope that is sent: the two
// APIs also accept RegionList and ResourceTypeList as alternative scopes, and
// sending more than one of them would switch the protection of assets beyond
// this resource. The ClientToken is built once so a retried attempt repeats the
// same logical request.
func assetWriteRequest(action, address, ipVersion string, memberUid int64) map[string]interface{} {
	request := map[string]interface{}{
		"IpaddrList":  []string{address},
		"ClientToken": helper.BuildClientToken(action),
	}
	if ipVersion != "" {
		request["IpVersion"] = ipVersion
	}
	if memberUid > 0 {
		request["MemberUid"] = fmt.Sprint(memberUid)
	}
	return request
}

// assetWriteRetryable covers the transient codes of the two write APIs (error
// tables read from the published definition on 2026-11-18) plus the provider
// wide 5xx, throttling and network classification.
func assetWriteRetryable(err error) bool {
	return errs.IsExpectedErrors(err, []string{
		"IdempotentToken.Processing",
		"ErrorDBTxError",
		"ErrorDBSelect",
		"ErrorRecordLog",
		"ErrorBandwidthPenalty",
	}) || helper.NeedRetry(err)
}

// assetWriteOutcomeUnknown classifies one attempt; Create retains identity if any attempt is unknown.
func assetWriteOutcomeUnknown(err error) bool {
	if err == nil {
		return false
	}
	cause := assetErrorCause(err)
	if errors.Is(cause, connectivity.ErrRpcRejectedResponse) {
		return false
	}
	// The service answered with a body that could not be decoded, so it cannot
	// prove whether the switch was applied.
	if errors.Is(cause, connectivity.ErrUnreadableResponse) {
		return true
	}
	// Any failure the write path retried may come from a request that already
	// reached the service, so a transient business code (a 409
	// IdempotentToken.Processing whose earlier attempt is still being processed,
	// for example) must keep the identity too.
	if assetWriteRetryable(cause) {
		return true
	}
	// An exhausted wait is reported with the retry helper's own timeout type; the
	// attempts already sent may have switched the protection.
	var timeoutErr *retry.TimeoutError
	if errors.As(cause, &timeoutErr) {
		return true
	}
	// A transport level failure (dial, TLS, reset or timeout) never proves that
	// the request was not applied.
	var urlErr *url.Error
	if errors.As(cause, &urlErr) {
		return true
	}
	return errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded)
}

// assetErrorCause unwraps the diagnostic wrapper of the retry helper so the
// classification sees the original transport or service error.
func assetErrorCause(err error) error {
	if complexErr, ok := err.(*errs.ComplexError); ok && complexErr.Cause != nil {
		return complexErr.Cause
	}
	return err
}

// assetReadRetryable retries the transient failures of DescribeAssetList,
// including a 5xx whose body could not be decoded; an undecodable 4xx is not
// retried, because the service did answer the request. ErrorDBSelect is the
// only 400 the listing API documents: it reports an internal database query
// error that clears by itself, so a single failure must not abort a read or a
// wait that still has budget left.
func assetReadRetryable(err error) bool {
	if helper.NeedRetry(err) {
		return true
	}
	if errs.IsExpectedErrors(err, []string{"ErrorDBSelect"}) {
		return true
	}
	cause := assetErrorCause(err)
	var unreadable *connectivity.UnreadableResponseError
	if errors.As(cause, &unreadable) {
		return unreadable.StatusCode >= 500
	}
	return errors.Is(cause, connectivity.ErrUnreadableResponse)
}

// assetWriteBudget bounds a write by the remaining operation budget, so the
// wait that follows still has time to observe the protection switch.
func assetWriteBudget(deadline time.Time) time.Duration {
	remaining := time.Until(deadline)
	if remaining > 2*time.Minute {
		return 2 * time.Minute
	}
	return remaining
}

// assetAbnormalResources returns the AbnormalResourceStatusList of a write
// response when the API reports that some of the requested assets could not be
// switched; a missing or empty list means the write succeeded.
func assetAbnormalResources(response map[string]interface{}) []interface{} {
	list, _ := response["AbnormalResourceStatusList"].([]interface{})
	return list
}

// describeAsset finds the asset whose InternetAddress equals id. The list API
// only supports the fuzzy SearchItem filter, so the matches are read page by
// page and the identity is proven by the address instead of taking the first
// row. The stored form of an address is not part of the contract, so a walk
// that finds nothing with the canonical spelling repeats it with the configured
// or imported literal before the asset is reported as missing.
func (r *assetResource) describeAsset(ctx context.Context, id string, memberUid int64, timeout time.Duration) (map[string]interface{}, error) {
	if id == "" {
		return nil, fmt.Errorf("the asset id is empty")
	}
	if timeout <= 0 {
		return nil, fmt.Errorf("no time left to describe the asset %s", id)
	}
	opCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	deadline := time.Now().Add(timeout)
	searches := []string{id}
	if ip := net.ParseIP(id); ip != nil {
		searches[0] = ip.String()
		if searches[0] != id {
			searches = append(searches, id)
		}
	}
	var lastResponse map[string]interface{}
	for _, search := range searches {
		asset, response, err := r.describeAssetPages(opCtx, id, memberUid, search, deadline)
		if response != nil {
			lastResponse = response
		}
		if err != nil {
			return nil, err
		}
		if asset != nil {
			return asset, nil
		}
	}
	return nil, fmt.Errorf("%w: %s (last response: %v)", errAssetNotFound, id, lastResponse)
}

// describeAssetPages reads the listing one page at a time until the target is
// found or the listing is exhausted. One deadline bounds the whole walk, so a
// slow or unexpectedly long listing cannot multiply the caller's budget.
func (r *assetResource) describeAssetPages(ctx context.Context, id string, memberUid int64, search string, deadline time.Time) (map[string]interface{}, map[string]interface{}, error) {
	var lastResponse map[string]interface{}
	seen := 0
	for page := 1; ; page++ {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, lastResponse, fmt.Errorf("no time left to describe the asset %s", id)
		}
		request := map[string]interface{}{
			"CurrentPage": page,
			"PageSize":    assetPageSize,
			"SearchItem":  search,
		}
		// DescribeAssetList defaults IpVersion to 4, so every read pins the address family.
		if ipVersion := assetIPVersionForAddress(id); ipVersion != "" {
			request["IpVersion"] = ipVersion
		}
		if memberUid > 0 {
			request["MemberUid"] = memberUid
		}
		response, err := helper.RetryRpcPost(ctx, assetListAction, func() (map[string]interface{}, error) {
			return r.Meta().RpcPostWithContextUseNumber(ctx, assetProduct, assetAPIVersion, assetListAction, nil, request)
		}, remaining, assetReadRetryable)
		logs.AddDebug(assetListAction, response, request)
		if err != nil {
			return nil, lastResponse, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, assetListAction, errs.AlibabaCloudSdkGoERROR)
		}
		lastResponse = response

		assets := assetList(response)
		for _, asset := range assets {
			if address, _ := asset["InternetAddress"].(string); assetSameAddress(address, id) {
				return asset, response, nil
			}
		}
		seen += len(assets)
		if total, ok := assetTotalCount(response); ok {
			if seen >= total {
				return nil, response, nil
			}
		} else if len(assets) < assetPageSize {
			return nil, response, nil
		}
	}
}

// assetSameAddress compares two address literals by their parsed value, so a
// response address written in another valid form of the same IPv6 address still
// identifies the asset.
func assetSameAddress(a, b string) bool {
	if a == b {
		return true
	}
	ipA, ipB := net.ParseIP(a), net.ParseIP(b)
	return ipA != nil && ipB != nil && ipA.Equal(ipB)
}

// waitForProtectStatus polls the asset until its protection reaches target. A
// return of (nil, nil) means the asset is gone from the listing, which only
// satisfies the closed target of a delete.
func (r *assetResource) waitForProtectStatus(ctx context.Context, address string, memberUid int64, target string, budget time.Duration) (map[string]interface{}, error) {
	if budget <= 0 {
		return nil, fmt.Errorf("no time left to wait for the protection of the asset %s to become %q", address, target)
	}
	deadline := time.Now().Add(budget)
	lastStatus := ""
	var lastErr error
	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			break
		}
		if remaining > r.readTimeout {
			remaining = r.readTimeout
		}
		object, err := r.describeAsset(ctx, address, memberUid, remaining)
		switch {
		case err == nil:
			status, _ := object["ProtectStatus"].(string)
			lastStatus = status
			if status == target {
				return object, nil
			}
		case errors.Is(err, errAssetNotFound):
			lastStatus = "not-found"
			if target == "closed" {
				return nil, nil
			}
		default:
			lastErr = err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(assetPollInterval):
		}
	}
	detail := ""
	if lastErr != nil {
		detail = fmt.Sprintf(", last error: %v", lastErr)
	}
	return nil, fmt.Errorf("the asset %s did not reach the protection status %q within %s (last status: %q%s)", address, target, budget, lastStatus, detail)
}

// assetList extracts the Assets array of a DescribeAssetList response.
func assetList(response map[string]interface{}) []map[string]interface{} {
	items, _ := response["Assets"].([]interface{})
	assets := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		if asset, ok := item.(map[string]interface{}); ok {
			assets = append(assets, asset)
		}
	}
	return assets
}

func assetTotalCount(response map[string]interface{}) (int, bool) {
	switch v := response["TotalCount"].(type) {
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return int(n), true
		}
	case float64:
		return int(v), true
	case int64:
		return int(v), true
	case int:
		return v, true
	case string:
		if n, err := strconv.Atoi(v); err == nil {
			return n, true
		}
	}
	return 0, false
}

// assetStateFromObject maps a DescribeAssetList entry onto the resource model.
// Identity, member scope, and IpVersion can inherit prior values when the
// response omits them; conditional string attributes mapped by assetStringValue
// become null when omitted.
func (r *assetResource) assetStateFromObject(object map[string]interface{}, prior assetResourceModel) (assetResourceModel, error) {
	address, _ := object["InternetAddress"].(string)
	// The identity is preserved from whatever is already known: the configured
	// address, or the import ID before the first read has filled the attribute.
	priorAddress := prior.InternetAddress.ValueString()
	if priorAddress == "" {
		priorAddress = prior.Id.ValueString()
	}
	identity := address
	if identity == "" {
		identity = priorAddress
	}
	// The listing reports the address in its canonical form: keeping the known
	// literal identifies the same asset and keeps the plan clean.
	if identity != "" && priorAddress != "" && assetSameAddress(priorAddress, identity) {
		identity = priorAddress
	}
	memberUid, err := r.assetMemberUid(object["MemberUid"], prior.MemberUid)
	if err != nil {
		return assetResourceModel{}, err
	}
	return assetResourceModel{
		Id:                 types.StringValue(identity),
		Timeouts:           prior.Timeouts,
		InternetAddress:    types.StringValue(identity),
		IpVersion:          assetIpVersion(object["IpVersion"], prior.IpVersion),
		MemberUid:          memberUid,
		AliUid:             assetInt64Value(object["AliUid"], types.Int64Null()),
		BindInstanceId:     assetStringValue(object["BindInstanceId"]),
		BindInstanceName:   assetStringValue(object["BindInstanceName"]),
		IntranetAddress:    assetStringValue(object["IntranetAddress"]),
		Name:               assetStringValue(object["Name"]),
		Note:               assetStringValue(object["Note"]),
		ProtectStatus:      assetStringValue(object["ProtectStatus"]),
		RegionId:           assetStringValue(object["RegionID"]),
		RegionStatus:       assetStringValue(object["RegionStatus"]),
		ResourceInstanceId: assetStringValue(object["ResourceInstanceId"]),
		ResourceType:       assetStringValue(object["ResourceType"]),
		SgStatus:           assetStringValue(object["SgStatus"]),
		SgStatusTime:       assetInt64Value(object["SgStatusTime"], types.Int64Null()),
		SyncStatus:         assetStringValue(object["SyncStatus"]),
		Type:               assetStringValue(object["Type"]),
	}, nil
}

func assetValidateAddressAndVersion(address, ipVersion string) error {
	if address == "" {
		return fmt.Errorf("internet_address must be a non-empty public IP address")
	}
	version := assetIPVersionForAddress(address)
	if version == "" {
		return fmt.Errorf("internet_address %q must be a valid IPv4 or IPv6 address", address)
	}
	ip := net.ParseIP(address)
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return fmt.Errorf("internet_address %q must be a public IP address", address)
	}
	if ipVersion != "" && ipVersion != version {
		return fmt.Errorf("ip_version %q does not match internet_address %s, which is IPv%s", ipVersion, address, version)
	}
	return nil
}

func assetIPVersionForAddress(address string) string {
	ip := net.ParseIP(address)
	if ip == nil {
		return ""
	}
	if ip.To4() != nil {
		return "4"
	}
	return "6"
}

// assetIpVersion normalizes the int32 IpVersion of the response into the string
// form of the request parameter.
func assetIpVersion(raw interface{}, prior types.String) types.String {
	if raw == nil {
		return assetKnownString(prior)
	}
	if v, ok := raw.(string); ok {
		return types.StringValue(v)
	}
	if v, ok := raw.(json.Number); ok {
		if n, err := v.Int64(); err == nil {
			return types.StringValue(strconv.FormatInt(n, 10))
		}
	}
	if f, ok := raw.(float64); ok {
		return types.StringValue(strconv.FormatInt(int64(f), 10))
	}
	return types.StringValue(fmt.Sprint(raw))
}

// assetKnownString turns a planned but not yet known value into null: a final
// state must not carry an unknown.
func assetKnownString(v types.String) types.String {
	if v.IsUnknown() {
		return types.StringNull()
	}
	return v
}

// assetMemberUid maps MemberUid of a DescribeAssetList entry. The response can
// report 0 or the running account UID for its own assets. A non-positive value
// keeps a known prior scope and otherwise falls back to the running account UID;
// assetMemberScope removes that UID from later member queries.
func (r *assetResource) assetMemberUid(raw interface{}, prior types.Int64) (types.Int64, error) {
	if value := assetInt64Value(raw, prior); !value.IsNull() && !value.IsUnknown() && value.ValueInt64() > 0 {
		return value, nil
	}
	if prior := assetKnownInt64(prior); !prior.IsNull() {
		return prior, nil
	}
	client := r.Meta()
	if client == nil {
		return types.Int64Null(), fmt.Errorf("the Cloud Firewall client is not configured")
	}
	accountId, err := client.AccountId()
	if err != nil {
		return types.Int64Null(), fmt.Errorf("the running account UID cannot be determined: %w", err)
	}
	uid, err := strconv.ParseInt(accountId, 10, 64)
	if err != nil || uid <= 0 {
		return types.Int64Null(), fmt.Errorf("the running account UID %q is not a positive int64", accountId)
	}
	return types.Int64Value(uid), nil
}

func assetKnownInt64(v types.Int64) types.Int64 {
	if v.IsUnknown() {
		return types.Int64Null()
	}
	return v
}

// assetInt64FromState returns the value of a configured or already known
// attribute, and 0 for a null or not yet known one, which keeps it out of the
// API request.
func assetInt64FromState(v types.Int64) int64 {
	if v.IsNull() || v.IsUnknown() {
		return 0
	}
	return v.ValueInt64()
}

// assetConfiguredMemberScope rejects an explicit own-account UID instead of
// normalizing it. Response and prior-state scopes continue through assetMemberScope.
func (r *assetResource) assetConfiguredMemberScope(memberUid int64) (int64, error) {
	memberScope, err := r.assetMemberScope(memberUid)
	if err != nil {
		return 0, err
	}
	if memberUid > 0 && memberScope == 0 {
		return 0, fmt.Errorf("member_uid %d belongs to the account running Terraform; leave member_uid unset to manage that account's assets", memberUid)
	}
	return memberScope, nil
}

// assetMemberScope removes the running account's own UID from the member scope
// used by lifecycle operations. DescribeAssetList can return that UID as asset
// data, but it is not a Cloud Firewall member account scope.
func (r *assetResource) assetMemberScope(memberUid int64) (int64, error) {
	if memberUid <= 0 {
		return 0, nil
	}
	client := r.Meta()
	if client == nil {
		return memberUid, nil
	}
	accountId, err := client.AccountId()
	if err != nil {
		return 0, fmt.Errorf("member_uid %d cannot be verified against the account running Terraform: %w", memberUid, err)
	}
	if accountId != "" && accountId == strconv.FormatInt(memberUid, 10) {
		return 0, nil
	}
	return memberUid, nil
}

func assetStringValue(raw interface{}) types.String {
	if raw == nil {
		return types.StringNull()
	}
	if v, ok := raw.(string); ok {
		return types.StringValue(v)
	}
	return types.StringValue(fmt.Sprint(raw))
}

// assetInt64Value converts a response number into an int64. DescribeAssetList
// uses json.Number to preserve the full int64 range; the float64 branch remains
// for other decoded fixtures and keeps an equivalent prior value.
func assetInt64Value(raw interface{}, prior types.Int64) types.Int64 {
	switch v := raw.(type) {
	case nil:
		if prior.IsUnknown() {
			return types.Int64Null()
		}
		return prior
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return types.Int64Value(n)
		}
	case float64:
		if !prior.IsNull() && !prior.IsUnknown() && math.Abs(float64(prior.ValueInt64())-v) < 1 {
			return prior
		}
		return types.Int64Value(int64(v))
	case int64:
		return types.Int64Value(v)
	case int:
		return types.Int64Value(int64(v))
	case string:
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return types.Int64Value(n)
		}
	}
	if prior.IsUnknown() {
		return types.Int64Null()
	}
	return prior
}
