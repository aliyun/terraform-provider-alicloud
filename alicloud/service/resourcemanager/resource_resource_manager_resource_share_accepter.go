// Handwritten Framework resource: the receiver side of a Resource Manager
// resource share. See resource_alicloud_governance_service_activation.go for
// the Framework layout this file follows.
package resourcemanager

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const resourceShareAccepterTypeName = "alicloud_resource_manager_resource_share_accepter"

// Default operation timeouts: accepting an invitation involves a propagation
// window of roughly two minutes before the invitation becomes visible, and the
// eventual consistency after acceptance takes about five seconds, so the
// default matches the shared target association budget of ten minutes.
const resourceShareAccepterDefaultTimeout = 10 * time.Minute

// Poll interval for the invitation propagation and the receiver side
// visibility waits.
const resourceShareAccepterPollInterval = 5 * time.Second

// Update is an optional method of resource.Resource, and
// terraform-plugin-framework does not define a ResourceWithUpdate interface to
// assert it separately, so the two assertions below are the complete set.
var (
	_ resource.Resource                = &resourceShareAccepterResource{}
	_ resource.ResourceWithImportState = &resourceShareAccepterResource{}
)

func NewResourceShareAccepterResource() resource.Resource {
	return &resourceShareAccepterResource{}
}

type resourceShareAccepterResource struct {
	fwadapt.ResourceBase
}

type resourceShareAccepterResourceModel struct {
	Id                        types.String   `tfsdk:"id"`
	Timeouts                  timeouts.Value `tfsdk:"timeouts"`
	ResourceShareId           types.String   `tfsdk:"resource_share_id"`
	ResourceShareInvitationId types.String   `tfsdk:"resource_share_invitation_id"`
	SenderAccountId           types.String   `tfsdk:"sender_account_id"`
	ReceiverAccountId         types.String   `tfsdk:"receiver_account_id"`
	ResourceShareName         types.String   `tfsdk:"resource_share_name"`
	Status                    types.String   `tfsdk:"status"`
	// The computed lists are types.List instead of concrete model slices,
	// because their plan values are unknown and a concrete slice cannot
	// hold unknown values during Plan.Get.
	SharedResources         types.List `tfsdk:"shared_resources"`
	InvitationFailedDetails types.List `tfsdk:"invitation_failed_details"`
}

type resourceShareAccepterSharedResourceModel struct {
	ResourceId            types.String `tfsdk:"resource_id"`
	ResourceType          types.String `tfsdk:"resource_type"`
	ResourceArn           types.String `tfsdk:"resource_arn"`
	ResourceStatus        types.String `tfsdk:"resource_status"`
	ResourceStatusMessage types.String `tfsdk:"resource_status_message"`
}

type resourceShareAccepterInvitationFailedModel struct {
	ResourceId         types.String `tfsdk:"resource_id"`
	ResourceType       types.String `tfsdk:"resource_type"`
	ResourceArn        types.String `tfsdk:"resource_arn"`
	OperationType      types.String `tfsdk:"operation_type"`
	AssociateType      types.String `tfsdk:"associate_type"`
	Status             types.String `tfsdk:"status"`
	StatusMessage      types.String `tfsdk:"status_message"`
	FailureReason      types.String `tfsdk:"failure_reason"`
	FailureDescription types.String `tfsdk:"failure_description"`
}

var resourceShareAccepterSharedResourceObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"resource_id":             types.StringType,
	"resource_type":           types.StringType,
	"resource_arn":            types.StringType,
	"resource_status":         types.StringType,
	"resource_status_message": types.StringType,
}}

var resourceShareAccepterInvitationFailedObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"resource_id":         types.StringType,
	"resource_type":       types.StringType,
	"resource_arn":        types.StringType,
	"operation_type":      types.StringType,
	"associate_type":      types.StringType,
	"status":              types.StringType,
	"status_message":      types.StringType,
	"failure_reason":      types.StringType,
	"failure_description": types.StringType,
}}

func (r *resourceShareAccepterResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = resourceShareAccepterTypeName
}

func (r *resourceShareAccepterResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the resource share that was accepted. It equals resource_share_id; the invitation record is cleaned up after acceptance, so it cannot be the resource ID.",
			},
			"resource_share_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The ID of the resource share to accept. The receiver needs nothing but this ID: the invitation is discovered through ListResourceShareInvitations filtered by the share ID.",
			},
			"resource_share_invitation_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the accepted resource share invitation. The last known ID is kept when the invitation record has been cleaned up.",
			},
			"sender_account_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the account that owns the resource share and sent the invitation. The last known ID is kept when the invitation record has been cleaned up.",
			},
			"receiver_account_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the account that received and accepted the invitation. It is the target of the receiver-side DisassociateResourceShare call when this resource is destroyed.",
			},
			"resource_share_name": schema.StringAttribute{
				Computed:    true,
				Description: "The name of the resource share as seen by the receiver.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the resource share invitation, e.g. Accepted. The last known status is kept when the invitation record has been cleaned up.",
			},
			"shared_resources": schema.ListAttribute{
				Computed:    true,
				ElementType: resourceShareAccepterSharedResourceObjectType,
				Description: "The resources shared through the resource share, listed from the receiver side through ListSharedResources with ResourceOwner OtherAccounts.",
			},
			"invitation_failed_details": schema.ListAttribute{
				Computed:    true,
				ElementType: resourceShareAccepterInvitationFailedObjectType,
				Description: "The failure details attached to the resource share invitation, e.g. resources that could not be associated.",
			},
		},
	}
}

func (r *resourceShareAccepterResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan resourceShareAccepterResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, resourceShareAccepterDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The resource share ID is the resource ID. An accepted invitation record
	// is cleaned up after a while, so it cannot be the durable identity.
	id := plan.ResourceShareId.ValueString()
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Accepting %s: missing identity", resourceShareAccepterTypeName),
			"The resource share ID is empty, so the share cannot be accepted",
		)
		return
	}

	// Persist the allocated identity before any polling stage so a timeout or
	// cancellation does not lose the share the plan refers to.
	trackedPlan := plan
	trackedPlan.Id = types.StringValue(id)
	resourceShareAccepterNullUnknownComputed(&trackedPlan)
	resp.Diagnostics.Append(resp.State.Set(ctx, trackedPlan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// One deadline covers the whole create: the invitation propagation window,
	// the acceptance, the invitation status wait and the receiver side
	// visibility wait all spend from it.
	opCtx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()

	state, diags := resourceShareAccepterAcceptShare(opCtx, r.Meta(), id)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	state.Id = types.StringValue(id)
	state.ResourceShareId = types.StringValue(id)
	state.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *resourceShareAccepterResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state resourceShareAccepterResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		id = state.ResourceShareId.ValueString()
	}
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: missing identity", resourceShareAccepterTypeName),
			"Neither id nor resource_share_id is set, so the resource share cannot be read",
		)
		return
	}
	if state.ResourceShareId.IsNull() || state.ResourceShareId.ValueString() == "" {
		state.ResourceShareId = types.StringValue(id)
	}

	visible, diags := resourceShareAccepterReadModel(ctx, r.Meta(), id, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !visible {
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update only ever follows a timeouts change, because resource_share_id
// replaces the resource. The live share is read back the same way as the Read,
// and the new timeouts are carried over from the plan.
func (r *resourceShareAccepterResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state resourceShareAccepterResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		id = state.ResourceShareId.ValueString()
	}
	if id == "" {
		id = plan.ResourceShareId.ValueString()
	}
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: missing identity", resourceShareAccepterTypeName),
			"Neither id nor resource_share_id is set, so the resource share cannot be read",
		)
		return
	}

	state.Id = types.StringValue(id)
	state.ResourceShareId = types.StringValue(id)
	state.Timeouts = plan.Timeouts

	visible, diags := resourceShareAccepterReadModel(ctx, r.Meta(), id, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !visible {
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// resourceShareAccepterReadModel refreshes the receiver side view of the given
// resource share into the state. It returns visible=false once the receiver
// cannot list the share among the shares owned by other accounts, or once the
// listed share no longer reports the Active status: the receiver side entry
// keeps the Pending status of a fresh invitation until it is accepted, so a
// share that is visible as Pending is an invitation the account has not
// accepted — a revoked and re-shared target leaves exactly this state behind.
// Returning visible=false drops the stale entry from the state, so the next
// plan proposes a re-create and the apply re-accepts the pending invitation,
// which is the only convergence the framework offers for a resource whose
// writable surface is the resource share ID alone. The invisibility is
// confirmed by a second listing, and the non-Active status is re-read after a
// poll interval, because a transiently empty result or the flip to Active of
// a just-accepted share would otherwise remove a live resource from the
// state. The import is read only: importing a share that was never accepted
// fails as a non-existent resource, and importing an accepted share refreshes
// it.
func resourceShareAccepterReadModel(ctx context.Context, client *connectivity.AliyunClient, id string, state *resourceShareAccepterResourceModel) (bool, diag.Diagnostics) {
	var diags diag.Diagnostics
	share, visible, err := resourceShareAccepterFindShareConfirmed(ctx, client, id)
	if err != nil {
		diags.AddError(fmt.Sprintf("Reading %s: calling ListResourceShares", resourceShareAccepterTypeName), err.Error())
		return false, diags
	}
	if !visible {
		return false, diags
	}
	if resourceShareAccepterString(share["ResourceShareStatus"]) != "Active" {
		select {
		case <-ctx.Done():
			diags.AddError(
				fmt.Sprintf("Reading %s: confirming the receiver side status of the resource share", resourceShareAccepterTypeName),
				fmt.Sprintf("The status of the resource share %s could not be confirmed: %s. The resource is kept in the state; retry the refresh.", id, ctx.Err()),
			)
			return false, diags
		case <-time.After(resourceShareAccepterPollInterval):
		}
		reRead, stillVisible, reErr := resourceShareAccepterFindShare(ctx, client, id)
		if reErr != nil {
			diags.AddError(fmt.Sprintf("Reading %s: calling ListResourceShares", resourceShareAccepterTypeName), reErr.Error())
			return false, diags
		}
		if !stillVisible || resourceShareAccepterString(reRead["ResourceShareStatus"]) != "Active" {
			return false, diags
		}
		share = reRead
	}

	state.ResourceShareName = types.StringValue(resourceShareAccepterString(share["ResourceShareName"]))

	// The invitation record is refreshed best-effort: it is cleaned up some
	// time after acceptance, and the previously recorded values are kept when
	// it is gone. The refresh is anchored on the invitation this accepter
	// recorded: a revoked-and-re-invited share lists the cancelled record of
	// the old invitation next to the accepted one, and the listing order is
	// not part of the contract, so the refresh must not adopt whichever
	// record happens to be listed last.
	invitation, found, err := resourceShareAccepterReadInvitation(ctx, client, id, state.ResourceShareInvitationId.ValueString())
	if err != nil {
		diags.AddError(fmt.Sprintf("Reading %s: calling ListResourceShareInvitations", resourceShareAccepterTypeName), err.Error())
		return false, diags
	}
	if found {
		diags.Append(resourceShareAccepterRefreshInvitation(ctx, state, invitation)...)
	}
	if state.ReceiverAccountId.IsNull() || state.ReceiverAccountId.ValueString() == "" {
		if accountId, accountErr := client.AccountId(); accountErr == nil && accountId != "" {
			state.ReceiverAccountId = types.StringValue(accountId)
		}
	}

	sharedResources, err := resourceShareAccepterListSharedResources(ctx, client, id)
	if err != nil {
		diags.AddError(fmt.Sprintf("Reading %s: calling ListSharedResources", resourceShareAccepterTypeName), err.Error())
		return false, diags
	}
	sharedResourcesList, listDiags := resourceShareAccepterSharedResourcesList(ctx, sharedResources)
	diags.Append(listDiags...)
	state.SharedResources = sharedResourcesList

	return true, diags
}

func (r *resourceShareAccepterResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state resourceShareAccepterResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, resourceShareAccepterDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := r.Meta()
	id := state.Id.ValueString()
	if id == "" {
		id = state.ResourceShareId.ValueString()
	}
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: missing identity", resourceShareAccepterTypeName),
			"Neither id nor resource_share_id is set, so the resource share cannot be left",
		)
		return
	}

	// The disassociation target is the receiver account. The invitation record
	// is the usual source, but it is cleaned up after acceptance, so the caller
	// identity of the current provider is the fallback.
	target := state.ReceiverAccountId.ValueString()
	if target == "" {
		if accountId, err := client.AccountId(); err == nil && accountId != "" {
			target = accountId
		}
	}
	if target == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: missing receiver account", resourceShareAccepterTypeName),
			"Neither receiver_account_id nor the caller identity of the provider could resolve the account that should leave the resource share",
		)
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()

	// Leaving the share is a receiver side operation on a share owned by
	// another account, so the call is issued with the OtherAccounts owner
	// scope: with the default Self scope the service looks for a share owned
	// by the caller and answers EntityNotExists.ResourceShare even while the
	// receiver association is still live, which completed the destroy with
	// the receiver still inside the share. The identifiers are supplied in
	// the query string and the form body like the acceptance call, because
	// the gateway of this product reads this family of actions from either
	// side.
	request := map[string]interface{}{
		"ResourceShareId": id,
		"ResourceOwner":   "OtherAccounts",
		"Targets":         []string{target},
		"RegionId":        client.RegionId,
	}
	query := map[string]interface{}{
		"ResourceShareId": id,
		"ResourceOwner":   "OtherAccounts",
	}
	_, leaveErr := resourceShareAccepterRpcPostWithQuery(opCtx, client, helper.DefaultWritePolicy(), "DisassociateResourceShare", query, request)

	// The receiver side listing decides the delete, not the return of the
	// leave call alone: an EntityNotExists.* answer may mean the share or the
	// association is already gone, and a successful call still needs the
	// disassociation to take effect. A confirmation failure — including a
	// context cancellation — is reported as an error, so the resource stays
	// in the state instead of being dropped while the association may still
	// be live.
	_, visible, findErr := resourceShareAccepterFindShareConfirmed(opCtx, client, id)
	if findErr != nil {
		detail := "The receiver side visibility of the resource share could not be confirmed after the leave call, so the outcome of the delete is unknown. Retry the destroy."
		if leaveErr != nil {
			detail = fmt.Sprintf("The leave call returned: %s. %s", leaveErr.Error(), detail)
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: confirming the receiver left the resource share", resourceShareAccepterTypeName),
			detail,
		)
		return
	}
	if !visible {
		// The receiver cannot list the share anymore, which also settles an
		// EntityNotExists answer of the leave call as an idempotent success.
		return
	}

	// The share is still visible to the receiver. A leave error that is not
	// EntityNotExists means the receiver could not leave: the service
	// contract only lets a receiver leave a share shared from outside the
	// resource directory, while a share inside a resource directory, or a
	// share containing resource types that do not support leaving, must be
	// removed by the owner account. The resource is kept in the state so the
	// share keeps being tracked.
	if leaveErr != nil && !resourceShareAccepterIsEntityNotExists(leaveErr) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: leaving the resource share", resourceShareAccepterTypeName),
			fmt.Sprintf("The account %s did not leave the resource share %s: the disassociation failed and the share is still visible to the receiver, so the resource is kept in the state. Note the service contract: a receiver may only leave a share shared from outside the resource directory; a share inside a resource directory, or a share containing resource types that do not support leaving, must be removed by the owner account. Original error: %s", target, id, leaveErr.Error()),
		)
		return
	}

	// The receiver has left the share once the share disappears from the
	// receiver side listing. A Disassociated association record is accepted as
	// the end state as well: such records are cleaned up automatically after
	// 48 to 96 hours instead of disappearing immediately. A Failed record is
	// NOT a success terminal: the disassociation did not take effect and the
	// receiver may still have access to the share, so it is reported as an
	// error instead of removing the resource from the state.
	for {
		if err := opCtx.Err(); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: waiting for the receiver to leave the resource share", resourceShareAccepterTypeName),
				fmt.Sprintf("The resource share %s is still visible to the account %s after %s. Check the share association status on the owner side; the receiver may only leave through DisassociateResourceShare", id, target, deleteTimeout),
			)
			return
		}
		_, visible, err := resourceShareAccepterFindShareConfirmed(opCtx, client, id)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling ListResourceShares", resourceShareAccepterTypeName),
				err.Error(),
			)
			return
		}
		if !visible {
			return
		}
		if status, assocErr := resourceShareAccepterFindAssociation(opCtx, client, id, target); assocErr == nil {
			if status == "Disassociated" {
				return
			}
			if status == "Failed" {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Deleting %s: the share association failed", resourceShareAccepterTypeName),
					fmt.Sprintf("The association of the resource share %s for the account %s is in the Failed state and the share is still visible to the receiver, so the disassociation did not take effect. Check the association on the owner side and retry the deletion once it is Disassociated.", id, target),
				)
				return
			}
		}
		select {
		case <-opCtx.Done():
		case <-time.After(resourceShareAccepterPollInterval):
		}
	}
}

func (r *resourceShareAccepterResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// resourceShareAccepterAcceptShare accepts the pending invitation for the
// given share on behalf of the current provider account and returns the state
// once the acceptance has taken effect.
//
// The invitation becomes visible in ListResourceShareInvitations only after a
// propagation window of roughly two minutes, so the whole share acceptance is
// one bounded loop. The receiver side entry of the share carries the
// acceptance state: its status stays Pending until this account accepts the
// invitation and becomes Active afterwards, so the loop only ends on the
// Active status. A share that is visible as Active without a Pending
// invitation is accepted as well: that covers a re-create after the invitation
// record was cleaned up, the InvitationStatus.AlreadyAccepted error and the
// auto-accepted shares inside a resource directory.
func resourceShareAccepterAcceptShare(ctx context.Context, client *connectivity.AliyunClient, id string) (*resourceShareAccepterResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	accepting := fmt.Sprintf("Accepting %s: resource share %s", resourceShareAccepterTypeName, id)
	state := &resourceShareAccepterResourceModel{}
	var share map[string]interface{}
	var invitation map[string]interface{}
	// The observed facts of the polling are kept so a timeout can report what
	// actually happened instead of failing silently: how many rounds ran, what
	// the receiver side share and invitation entries reported and which error
	// the acceptance returned last.
	rounds := 0
	shareSeen := "the share was never visible to this account"
	invitationSeen := "no invitation of the share was visible to this account"
	acceptError := "the acceptance was never attempted"

	for {
		if err := ctx.Err(); err != nil {
			diags.AddError(accepting, fmt.Sprintf("the resource share %s was not accepted by this account within the create timeout after %d polling rounds; the resource share invitations need up to two minutes to propagate after the owner creates the shared target, and the receiver side share entry becomes Active only after the invitation is accepted, so check that the owner account has shared the share with this account, that the invitation was not rejected or expired, and that this is the share's region. Observed while polling: %s; %s; %s.", id, rounds, shareSeen, invitationSeen, acceptError))
			return nil, diags
		}
		rounds++

		foundShare, visible, err := resourceShareAccepterFindShare(ctx, client, id)
		if err != nil {
			diags.AddError(accepting, err.Error())
			return nil, diags
		}
		if visible {
			share = foundShare
			shareSeen = "the receiver side share entry reported the status " + resourceShareAccepterString(share["ResourceShareStatus"])
			// The receiver side entry of the share is visible with a Pending
			// status before the invitation is accepted, so the visibility
			// alone is not the acceptance: keep waiting for the invitation to
			// be accepted and for the entry to report Active.
			if resourceShareAccepterString(share["ResourceShareStatus"]) == "Active" {
				break
			}
		}

		foundInvitation, invitationFound, err := resourceShareAccepterFindInvitation(ctx, client, id)
		if err != nil {
			diags.AddError(accepting, err.Error())
			return nil, diags
		}
		if invitationFound {
			invitation = foundInvitation
			invitationSeen = "the invitation " + resourceShareAccepterString(invitation["ResourceShareInvitationId"]) + " reported the status " + resourceShareAccepterString(invitation["Status"])
			switch resourceShareAccepterString(invitation["Status"]) {
			case "Pending":
				// The acceptance is idempotent: a concurrent acceptance of the
				// same invitation reports InvitationStatus.AlreadyAccepted,
				// and an invitation record that was cleaned up after it was
				// accepted reports EntityNotExists.ResourceShareInvitation.
				// Both are settled by the next round of the loop through the
				// invitation status or the receiver side visibility.
				// The invitation ID is the only contract parameter and it is
				// declared as a query parameter, while this gateway applies
				// the form body parameters of the other ResourceSharing
				// actions, so the ID is supplied in both positions: whichever
				// side the accept handler reads, it sees the same value.
				acceptRequest := map[string]interface{}{
					"ResourceShareInvitationId": resourceShareAccepterString(invitation["ResourceShareInvitationId"]),
				}
				if _, err := resourceShareAccepterRpcPostWithQuery(ctx, client, helper.DefaultWritePolicy(), "AcceptResourceShareInvitation", acceptRequest, acceptRequest); err != nil {
					acceptError = "the acceptance returned " + err.Error()
					if errs.IsExpectedErrors(err, []string{"InvitationStatus.AlreadyAccepted", "EntityNotExists.ResourceShareInvitation"}) {
						invitation = nil
					} else {
						diags.AddError(accepting, err.Error())
						return nil, diags
					}
				} else {
					acceptError = "the acceptance returned no error"
				}
			// A Cancelled invitation is one the owner revoked before it was
			// accepted: the re-association contract leaves the cancelled
			// record next to the newly issued Pending invitation, and
			// resourceShareAccepterFindInvitation prefers the Pending one, so
			// this terminal only fires when the owner revoked the share
			// without sharing it again.
			case "Rejected", "Deleted", "Expired", "Cancelled":
				diags.AddError(accepting, fmt.Sprintf("the invitation for the resource share %s is %s, so this account cannot accept it; ask the owner to share the resource again", id, resourceShareAccepterString(invitation["Status"])))
				return nil, diags
			}
		}

		select {
		case <-ctx.Done():
		case <-time.After(resourceShareAccepterPollInterval):
		}
	}

	// The invitation status is eventually consistent after the acceptance: the
	// record keeps reporting Pending for a few seconds after the acceptance
	// returned, and the share being visible to the receiver does not imply the
	// flip, so wait for the record to settle before it is read into the state.
	// The accepted invitation is looked up by its identity: a revoked and
	// re-invited share lists the cancelled record of the old invitation next
	// to the fresh one, and the listing order of the records is not part of
	// the contract, so a single-record lookup could keep returning the
	// cancelled one and the settle loop would give up with the stale Pending
	// observation. A spent deadline or a cleaned up record keeps the last
	// observed invitation, because the acceptance itself has already
	// succeeded.
	settled := invitation == nil || resourceShareAccepterString(invitation["Status"]) != "Pending"
	for !settled {
		select {
		case <-ctx.Done():
			settled = true
		case <-time.After(resourceShareAccepterPollInterval):
			observed, found, observeErr := resourceShareAccepterFindInvitationById(ctx, client, id, resourceShareAccepterString(invitation["ResourceShareInvitationId"]))
			if observeErr == nil && found {
				invitation = observed
				settled = resourceShareAccepterString(invitation["Status"]) != "Pending"
			} else {
				settled = true
			}
		}
	}

	// The share is visible: refresh the invitation derived fields best-effort,
	// because the invitation record may have been cleaned up already. The
	// refresh only adopts the accepted invitation itself, or — when no
	// invitation was ever observed, e.g. the resource directory auto
	// acceptance with a still listed record — an Accepted record: the
	// cancelled record of a revoked-and-re-invited share must not overwrite
	// the accepted state.
	if invitation != nil {
		refreshed, found, err := resourceShareAccepterFindInvitationById(ctx, client, id, resourceShareAccepterString(invitation["ResourceShareInvitationId"]))
		if err == nil && found {
			invitation = refreshed
		}
	} else {
		refreshed, found, err := resourceShareAccepterFindAcceptedInvitation(ctx, client, id)
		if err == nil && found {
			invitation = refreshed
		}
	}
	if invitation != nil {
		diags.Append(resourceShareAccepterRefreshInvitation(ctx, state, invitation)...)
	} else {
		// A share that is accepted without a visible invitation record — the
		// resource directory auto-acceptance or a record cleaned up after the
		// acceptance — still needs every invitation derived attribute written
		// as an explicit null: a zero value attr.Value cannot be converted by
		// State.Set, so the create would fail after the acceptance succeeded.
		state.ResourceShareInvitationId = types.StringNull()
		state.SenderAccountId = types.StringNull()
		state.ReceiverAccountId = types.StringNull()
		state.Status = types.StringNull()
		state.InvitationFailedDetails = types.ListNull(resourceShareAccepterInvitationFailedObjectType)
		if accountId, accountErr := client.AccountId(); accountErr == nil && accountId != "" {
			state.ReceiverAccountId = types.StringValue(accountId)
		}
	}
	state.ResourceShareName = types.StringValue(resourceShareAccepterString(share["ResourceShareName"]))

	sharedResources, err := resourceShareAccepterListSharedResources(ctx, client, id)
	if err != nil {
		diags.AddError(accepting, err.Error())
		return nil, diags
	}
	sharedResourcesList, listDiags := resourceShareAccepterSharedResourcesList(ctx, sharedResources)
	diags.Append(listDiags...)
	state.SharedResources = sharedResourcesList

	if diags.HasError() {
		return nil, diags
	}
	return state, diags
}

// resourceShareAccepterRefreshInvitation copies the invitation derived fields
// into the state. The conversion diagnostics of the failure details list are
// propagated instead of being swallowed into a null list.
func resourceShareAccepterRefreshInvitation(ctx context.Context, state *resourceShareAccepterResourceModel, invitation map[string]interface{}) diag.Diagnostics {
	var diags diag.Diagnostics
	state.ResourceShareInvitationId = types.StringValue(resourceShareAccepterString(invitation["ResourceShareInvitationId"]))
	state.SenderAccountId = types.StringValue(resourceShareAccepterString(invitation["SenderAccountId"]))
	state.ReceiverAccountId = types.StringValue(resourceShareAccepterString(invitation["ReceiverAccountId"]))
	state.Status = types.StringValue(resourceShareAccepterString(invitation["Status"]))
	failedDetailsList, listDiags := resourceShareAccepterInvitationFailedDetailsList(ctx, invitation["InvitationFailedDetails"])
	diags.Append(listDiags...)
	state.InvitationFailedDetails = failedDetailsList
	return diags
}

// resourceShareAccepterRpcPost issues one ResourceSharing RPC call with the
// given retry policy. Retry is owned by this caller through helper.RetryWithPolicy,
// so the transport makes exactly one attempt per call.
//
// The business parameters are passed in the form body, which is the shape the
// provider uses for every other ResourceSharing caller: the gateway of this
// product applies the filters and the identifiers of the list and
// association actions from the form body, while the same parameters in the
// query string are dropped — a query-placed call succeeds but reports the
// account's unfiltered, empty view, which the receiver side polling would
// read as a share that was never shared.
func resourceShareAccepterRpcPost(ctx context.Context, client *connectivity.AliyunClient, policy helper.RetryPolicy, action string, request map[string]interface{}) (map[string]interface{}, error) {
	return resourceShareAccepterRpcPostWithQuery(ctx, client, policy, action, nil, request)
}

// resourceShareAccepterRpcPostWithQuery issues one ResourceSharing RPC call
// that additionally carries its parameters in the query string. The accept
// action declares its invitation ID as a query parameter, so its call site
// supplies the parameters in both positions; see the accept call for why.
func resourceShareAccepterRpcPostWithQuery(ctx context.Context, client *connectivity.AliyunClient, policy helper.RetryPolicy, action string, query map[string]interface{}, request map[string]interface{}) (map[string]interface{}, error) {
	response, err := helper.RetryWithPolicy(ctx, resourceShareAccepterRpcBudget(ctx), policy, func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "ResourceSharing", "2020-01-10", action, query, request)
	})
	if err != nil {
		return nil, err
	}
	logs.AddDebug(action, response, request)
	return response, nil
}

// resourceShareAccepterRpcBudget bounds a single retry cycle by the remaining
// operation budget: a lifecycle operation shares one deadline across all of
// its calls, and no call should outlive it.
func resourceShareAccepterRpcBudget(ctx context.Context) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining > 0 {
			return remaining
		}
	}
	return resourceShareAccepterPollInterval
}

// resourceShareAccepterReadInvitation returns the invitation record the
// accepter refresh should adopt: the recorded invitation when its id is
// known, or the best matching record of the share otherwise.
func resourceShareAccepterReadInvitation(ctx context.Context, client *connectivity.AliyunClient, id string, invitationId string) (map[string]interface{}, bool, error) {
	if invitationId != "" {
		return resourceShareAccepterFindInvitationById(ctx, client, id, invitationId)
	}
	return resourceShareAccepterFindInvitation(ctx, client, id)
}

// resourceShareAccepterFindInvitation returns the invitation of the given
// share for the current account, or found=false when the share has no
// invitation record visible to this account.
//
// Re-associating the same target keeps the cancelled invitation of the
// previous association next to the newly issued Pending invitation, so the
// Pending one wins: a cancelled invitation cannot be accepted and acting on it
// would idle the create until the timeout. An already accepted invitation is
// preferred over the remaining records: the listing order of the records is
// not part of the contract, and an accepted record next to a cancelled one
// must be reported regardless of which one the listing happens to return
// last. Otherwise the latest record is returned so that its status can be
// reported. More than one Pending invitation is ambiguous and reported as an
// error.
func resourceShareAccepterFindInvitation(ctx context.Context, client *connectivity.AliyunClient, id string) (map[string]interface{}, bool, error) {
	invitations, err := resourceShareAccepterListInvitations(ctx, client, id)
	if err != nil {
		return nil, false, err
	}
	var pending, accepted, latest map[string]interface{}
	for _, invitation := range invitations {
		latest = invitation
		switch resourceShareAccepterString(invitation["Status"]) {
		case "Pending":
			if pending != nil {
				return nil, false, fmt.Errorf("multiple pending invitations for the resource share %s are visible to this account, so the invitation to accept is ambiguous; ask the owner to check the share invitations", id)
			}
			pending = invitation
		case "Accepted":
			accepted = invitation
		}
	}
	if pending != nil {
		return pending, true, nil
	}
	if accepted != nil {
		return accepted, true, nil
	}
	if latest != nil {
		return latest, true, nil
	}
	return nil, false, nil
}

// resourceShareAccepterFindInvitationById returns the invitation record with
// the given invitation ID among the invitations of the share that are visible
// to the current account, or found=false once the record is no longer listed.
// The identity is the anchor of the acceptance state, so this lookup never
// depends on the listing order of the records.
func resourceShareAccepterFindInvitationById(ctx context.Context, client *connectivity.AliyunClient, id string, invitationId string) (map[string]interface{}, bool, error) {
	invitations, err := resourceShareAccepterListInvitations(ctx, client, id)
	if err != nil {
		return nil, false, err
	}
	for _, invitation := range invitations {
		if resourceShareAccepterString(invitation["ResourceShareInvitationId"]) == invitationId {
			return invitation, true, nil
		}
	}
	return nil, false, nil
}

// resourceShareAccepterFindAcceptedInvitation returns the invitation record
// of the given share that the current account has already accepted, or
// found=false when no Accepted record is visible. It backs the paths that
// never observed an invitation before the acceptance settled: a cancelled
// record of a revoked-and-re-invited share is not an acceptance.
func resourceShareAccepterFindAcceptedInvitation(ctx context.Context, client *connectivity.AliyunClient, id string) (map[string]interface{}, bool, error) {
	invitations, err := resourceShareAccepterListInvitations(ctx, client, id)
	if err != nil {
		return nil, false, err
	}
	for _, invitation := range invitations {
		if resourceShareAccepterString(invitation["Status"]) == "Accepted" {
			return invitation, true, nil
		}
	}
	return nil, false, nil
}

// resourceShareAccepterListInvitations returns every invitation record of the
// given share that is visible to the current account, in the listing order.
func resourceShareAccepterListInvitations(ctx context.Context, client *connectivity.AliyunClient, id string) ([]map[string]interface{}, error) {
	nextToken := ""
	var invitations []map[string]interface{}
	for {
		request := map[string]interface{}{
			"ResourceShareIds": []string{id},
			"MaxResults":       helper.PageSizeLarge,
		}
		if nextToken != "" {
			request["NextToken"] = nextToken
		}
		response, err := resourceShareAccepterRpcPost(ctx, client, helper.DefaultReadPolicy(), "ListResourceShareInvitations", request)
		if err != nil {
			return nil, err
		}
		for _, raw := range resourceShareAccepterSlice(response["ResourceShareInvitations"]) {
			invitation, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			if resourceShareAccepterString(invitation["ResourceShareId"]) != id {
				continue
			}
			invitations = append(invitations, invitation)
		}
		nextToken = resourceShareAccepterString(response["NextToken"])
		if nextToken == "" {
			return invitations, nil
		}
	}
}

// resourceShareAccepterFindShareConfirmed returns the given share, or
// visible=false only when the receiver side listing reports the share missing
// in two consecutive rounds. The listing is eventually consistent right after
// an operation and may return a transiently empty page: acting on that blip
// would drop a live resource from the state, so the invisibility is confirmed
// before it is reported. A cancelled context never reports invisibility: the
// second round would have been the confirmation, so the cancellation is
// returned as an error and the caller keeps the state.
func resourceShareAccepterFindShareConfirmed(ctx context.Context, client *connectivity.AliyunClient, id string) (map[string]interface{}, bool, error) {
	share, visible, err := resourceShareAccepterFindShare(ctx, client, id)
	if err != nil || visible {
		return share, visible, err
	}
	select {
	case <-ctx.Done():
		return share, visible, fmt.Errorf("confirming the receiver side visibility of the resource share %s was interrupted: %w", id, ctx.Err())
	case <-time.After(resourceShareAccepterPollInterval):
	}
	return resourceShareAccepterFindShare(ctx, client, id)
}

// resourceShareAccepterFindShare returns the given share as listed by the
// receiver through ListResourceShares with ResourceOwner OtherAccounts, or
// visible=false when the receiver cannot see the share.
func resourceShareAccepterFindShare(ctx context.Context, client *connectivity.AliyunClient, id string) (map[string]interface{}, bool, error) {
	nextToken := ""
	for {
		request := map[string]interface{}{
			"ResourceShareIds": []string{id},
			"ResourceOwner":    "OtherAccounts",
			"MaxResults":       helper.PageSizeLarge,
		}
		if nextToken != "" {
			request["NextToken"] = nextToken
		}
		response, err := resourceShareAccepterRpcPost(ctx, client, helper.DefaultReadPolicy(), "ListResourceShares", request)
		if err != nil {
			return nil, false, err
		}
		for _, raw := range resourceShareAccepterSlice(response["ResourceShares"]) {
			share, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			if resourceShareAccepterString(share["ResourceShareId"]) == id {
				return share, true, nil
			}
		}
		nextToken = resourceShareAccepterString(response["NextToken"])
		if nextToken == "" {
			return nil, false, nil
		}
	}
}

// resourceShareAccepterListSharedResources lists the resources of the given
// share as seen by the receiver.
func resourceShareAccepterListSharedResources(ctx context.Context, client *connectivity.AliyunClient, id string) ([]map[string]interface{}, error) {
	sharedResources := make([]map[string]interface{}, 0)
	nextToken := ""
	for {
		request := map[string]interface{}{
			"ResourceShareIds": []string{id},
			"ResourceOwner":    "OtherAccounts",
			"MaxResults":       helper.PageSizeLarge,
		}
		if nextToken != "" {
			request["NextToken"] = nextToken
		}
		response, err := resourceShareAccepterRpcPost(ctx, client, helper.DefaultReadPolicy(), "ListSharedResources", request)
		if err != nil {
			return nil, err
		}
		for _, raw := range resourceShareAccepterSlice(response["SharedResources"]) {
			if sharedResource, ok := raw.(map[string]interface{}); ok {
				sharedResources = append(sharedResources, sharedResource)
			}
		}
		nextToken = resourceShareAccepterString(response["NextToken"])
		if nextToken == "" {
			return sharedResources, nil
		}
	}
}

// resourceShareAccepterFindAssociation returns the association status of the
// given target in the given share. The receiver side listing is best-effort in
// the delete wait, so callers tolerate its errors.
func resourceShareAccepterFindAssociation(ctx context.Context, client *connectivity.AliyunClient, id, target string) (string, error) {
	request := map[string]interface{}{
		"ResourceShareIds": []string{id},
		"Target":           target,
		"AssociationType":  "Target",
		"MaxResults":       helper.PageSizeLarge,
	}
	response, err := resourceShareAccepterRpcPost(ctx, client, helper.DefaultReadPolicy(), "ListResourceShareAssociations", request)
	if err != nil {
		return "", err
	}
	for _, raw := range resourceShareAccepterSlice(response["ResourceShareAssociations"]) {
		association, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		if resourceShareAccepterString(association["ResourceShareId"]) == id && resourceShareAccepterString(association["EntityId"]) == target {
			return resourceShareAccepterString(association["AssociationStatus"]), nil
		}
	}
	return "", fmt.Errorf("no association of the target %s in the resource share %s is visible to this account", target, id)
}

// resourceShareAccepterIsEntityNotExists reports an EntityNotExists.* error,
// which makes the disassociation idempotent: the share or the association is
// gone already.
func resourceShareAccepterIsEntityNotExists(err error) bool {
	if err == nil {
		return false
	}
	var sdkError *tea.SDKError
	if errors.As(err, &sdkError) && sdkError.Code != nil && strings.HasPrefix(*sdkError.Code, "EntityNotExists") {
		return true
	}
	return errs.NotFoundError(err)
}

func resourceShareAccepterSharedResources(sharedResources []map[string]interface{}) []resourceShareAccepterSharedResourceModel {
	models := make([]resourceShareAccepterSharedResourceModel, 0, len(sharedResources))
	for _, sharedResource := range sharedResources {
		models = append(models, resourceShareAccepterSharedResourceModel{
			ResourceId:            types.StringValue(resourceShareAccepterString(sharedResource["ResourceId"])),
			ResourceType:          types.StringValue(resourceShareAccepterString(sharedResource["ResourceType"])),
			ResourceArn:           types.StringValue(resourceShareAccepterString(sharedResource["ResourceArn"])),
			ResourceStatus:        types.StringValue(resourceShareAccepterString(sharedResource["ResourceStatus"])),
			ResourceStatusMessage: types.StringValue(resourceShareAccepterString(sharedResource["ResourceStatusMessage"])),
		})
	}
	return models
}

// resourceShareAccepterSharedResourcesList builds the shared_resources state
// list from the receiver side listing. The conversion diagnostics are
// propagated to the caller instead of being swallowed into a null list.
func resourceShareAccepterSharedResourcesList(ctx context.Context, sharedResources []map[string]interface{}) (types.List, diag.Diagnostics) {
	return types.ListValueFrom(ctx, resourceShareAccepterSharedResourceObjectType, resourceShareAccepterSharedResources(sharedResources))
}

func resourceShareAccepterInvitationFailedDetails(details interface{}) []resourceShareAccepterInvitationFailedModel {
	models := make([]resourceShareAccepterInvitationFailedModel, 0)
	for _, raw := range resourceShareAccepterSlice(details) {
		detail, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		models = append(models, resourceShareAccepterInvitationFailedModel{
			ResourceId:         types.StringValue(resourceShareAccepterString(detail["ResourceId"])),
			ResourceType:       types.StringValue(resourceShareAccepterString(detail["ResourceType"])),
			ResourceArn:        types.StringValue(resourceShareAccepterString(detail["ResourceArn"])),
			OperationType:      types.StringValue(resourceShareAccepterString(detail["OperationType"])),
			AssociateType:      types.StringValue(resourceShareAccepterString(detail["AssociateType"])),
			Status:             types.StringValue(resourceShareAccepterString(detail["Status"])),
			StatusMessage:      types.StringValue(resourceShareAccepterString(detail["StatusMessage"])),
			FailureReason:      types.StringValue(resourceShareAccepterString(detail["FailureReason"])),
			FailureDescription: types.StringValue(resourceShareAccepterString(detail["FailureDescription"])),
		})
	}
	return models
}

// resourceShareAccepterInvitationFailedDetailsList builds the
// invitation_failed_details state list from the invitation record. The
// conversion diagnostics are propagated to the caller instead of being
// swallowed into a null list.
func resourceShareAccepterInvitationFailedDetailsList(ctx context.Context, details interface{}) (types.List, diag.Diagnostics) {
	return types.ListValueFrom(ctx, resourceShareAccepterInvitationFailedObjectType, resourceShareAccepterInvitationFailedDetails(details))
}

// resourceShareAccepterNullUnknownComputed replaces unknown values of the
// computed attributes with null values before the identity is persisted ahead
// of the asynchronous stages.
func resourceShareAccepterNullUnknownComputed(model *resourceShareAccepterResourceModel) {
	for _, attribute := range []*types.String{
		&model.ResourceShareInvitationId,
		&model.SenderAccountId,
		&model.ReceiverAccountId,
		&model.ResourceShareName,
		&model.Status,
	} {
		if attribute.IsUnknown() {
			*attribute = types.StringNull()
		}
	}
	if model.SharedResources.IsUnknown() {
		model.SharedResources = types.ListNull(resourceShareAccepterSharedResourceObjectType)
	}
	if model.InvitationFailedDetails.IsUnknown() {
		model.InvitationFailedDetails = types.ListNull(resourceShareAccepterInvitationFailedObjectType)
	}
}

// resourceShareAccepterString converts a JSON decoded response value into a
// string. A value that is absent or not a string becomes an empty string,
// which the caller turns into the attribute default.
func resourceShareAccepterString(value interface{}) string {
	if stringValue, ok := value.(string); ok {
		return stringValue
	}
	return ""
}

func resourceShareAccepterSlice(value interface{}) []interface{} {
	if slice, ok := value.([]interface{}); ok {
		return slice
	}
	return nil
}
