package ecs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	instancePublicIpToEipTypeName = "alicloud_ecs_instance_public_ip_to_eip"

	// instancePublicIpToEipTimeout is the default Create timeout: one budget for the
	// whole operation, spent by the pre-conversion state polls, the
	// ConvertNatPublicIpToEip retries and the EIP visibility wait. Delete calls no
	// API, so it declares no timeout.
	instancePublicIpToEipTimeout = 10 * time.Minute

	// The classic public IP of a newly created instance or of one whose public
	// bandwidth was just raised is reported by DescribeInstances with a delay, and
	// so are the EIP address and its allocation ID right after the conversion.
	// instancePublicIpToEipPollDelay is the Delay of the shared state waiter, not
	// the interval between the polls: it postpones the first poll of every wait
	// by 2 seconds, so a read issued right after a write or an allocation does
	// not race the propagation delay, and the waiter itself spaces the following
	// polls with its MinTimeout. Each wait spends the remaining budget of the
	// create deadline instead of a budget of its own.
	instancePublicIpToEipPollDelay = 2 * time.Second

	// instancePublicIpToEipReadBudget caps the transient-error retries of one
	// DescribeInstances read in Read and Update, which declare no timeout of their
	// own: a context without a deadline would otherwise make the unbounded
	// throttling budget of the read policy turn a refresh into an endless loop on
	// an endpoint that keeps throttling.
	instancePublicIpToEipReadBudget = 10 * time.Minute

	// instancePublicIpToEipPrecheckBudget bounds the wait for the classic public
	// IP address before the conversion: an instance that keeps reporting neither a
	// classic public IP address nor an EIP after this confirmation window gets the
	// business precondition error instead of spending the whole create budget on
	// it, while an address that is merely still propagating (a recently created
	// instance or a recently raised public bandwidth) has the window to appear.
	// The window never extends past the create budget: a create timeout shorter
	// than the window ends the wait at the budget instead, and that outcome gets
	// the same business precondition error rather than a bare timeout error — a
	// longer budget does not create an address on an instance whose public
	// bandwidth is zero.
	instancePublicIpToEipPrecheckBudget = 2 * time.Minute

	// instancePublicIpToEipConflictRetryBudget bounds the retries of the conflict
	// codes the ConvertNatPublicIpToEip write answers: a transient conflict (a
	// previous request on the same instance still processing) resolves within the
	// window and the conversion completes in the same apply, while a conflict that
	// persists for the whole window (the conversion already took effect, or an
	// unrelated operation holds the instance longer) stops replaying the
	// non-idempotent write and falls through to the reconciliation wait, which
	// confirms the conversion or reports the write error. The window never extends
	// past the create budget: a create timeout shorter than the window spends the
	// whole budget instead.
	instancePublicIpToEipConflictRetryBudget = 3 * time.Minute
)

var (
	_ resource.Resource                = &instancePublicIpToEipResource{}
	_ resource.ResourceWithImportState = &instancePublicIpToEipResource{}
)

func NewInstancePublicIpToEipResource() resource.Resource {
	return &instancePublicIpToEipResource{}
}

// instancePublicIpToEipResource is a managed resource with action semantics: applying
// it converts the classic public IP address of one VPC-connected ECS instance to an
// EIP (ConvertNatPublicIpToEip keeps the IP address and changes only the address
// type). The resource is a managed resource rather than an Action because the
// conversion result must be exposed as state attributes — the allocation ID and the
// EIP address of the converted EIP are read back through DescribeInstances and
// recorded as computed attributes, so the configuration can hand the address over to
// alicloud_eip_address. The API converts a single instance, so batches are declared
// with for_each on this resource rather than an API-level batch parameter. The
// conversion has no reverse API: deleting the resource removes only the state record
// and the instance keeps the EIP address, which the documentation hands over to
// alicloud_eip_address through an import runbook instead.
type instancePublicIpToEipResource struct {
	fwadapt.ResourceBase
}

type instancePublicIpToEipResourceModel struct {
	Id           types.String   `tfsdk:"id"`
	InstanceId   types.String   `tfsdk:"instance_id"`
	IpAddress    types.String   `tfsdk:"ip_address"`
	AllocationId types.String   `tfsdk:"allocation_id"`
	Timeouts     timeouts.Value `tfsdk:"timeouts"`
}

func (r *instancePublicIpToEipResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = instancePublicIpToEipTypeName
}

func (r *instancePublicIpToEipResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Converts the classic public IP address of a VPC-connected ECS instance to an EIP. The IP address stays the same and only the address type changes; the conversion is one-way and removing the resource from the configuration does not convert the EIP address back or release it.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"instance_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The ID of the ECS instance whose classic public IP address is converted to an EIP address. The instance must be VPC-connected, have a classic public IP address allocated, be in the Running or Stopped status, have a public bandwidth of at least 1 Mbit/s and belong to an account without overdue payments. Changing this field triggers replacement: the state record of the previous instance is removed and the classic public IP address of the new instance is converted.",
			},
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the ECS instance. The value is the same as instance_id.",
			},
			"ip_address": schema.StringAttribute{
				Computed:    true,
				Description: "The public IP address of the instance: the classic public IP address before the conversion and the EIP address after the conversion. The conversion keeps the IP address unchanged.",
			},
			"allocation_id": schema.StringAttribute{
				Computed:    true,
				Description: "The allocation ID of the converted EIP address. Pass it to `terraform import alicloud_eip_address.<name>` to take the EIP address over into an alicloud_eip_address resource, which then manages and can release the EIP address; this resource never releases it.",
			},
		},
	}
}

func (r *instancePublicIpToEipResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan instancePublicIpToEipResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, instancePublicIpToEipTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	// One deadline for the whole create: the pre-conversion polls, the
	// ConvertNatPublicIpToEip retries and the EIP visibility waits all spend the same
	// budget instead of restarting a full timeout each time.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	instanceId := plan.InstanceId.ValueString()
	if instanceId == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("instance_id"),
			fmt.Sprintf("Creating %s: empty instance_id", instancePublicIpToEipTypeName),
			"instance_id must be the ID of an existing ECS instance.",
		)
		return
	}
	ecsService := NewService(r.Meta())

	instance, found, err := instancePublicIpToEipRead(opCtx, ecsService, instanceId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling DescribeInstances", instancePublicIpToEipTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, instancePublicIpToEipTypeName, "DescribeInstances", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if !found {
		// DescribeInstances has no instance-not-found error code: an empty filtered
		// list is the definitive business absence, reported as a precondition error
		// instead of a raw API error.
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: the ECS instance %s does not exist", instancePublicIpToEipTypeName, instanceId),
			"DescribeInstances answered no instance for the requested instance_id. The instance was released or deleted, or the ID is wrong; the conversion needs an existing VPC-connected ECS instance.",
		)
		return
	}

	// Idempotency: an instance that already has an EIP (converted earlier or
	// associated externally) needs no conversion, so the create succeeds without
	// calling the API again. The EIP address itself is reported with a delay after
	// the conversion, so an existing EipAddress block counts as converted whether
	// or not its IpAddress field is visible yet: the allocation ID alone already
	// proves the conversion cannot run again.
	eipAddress, allocationId, _ := instancePublicIpToEipAttribute(instance)
	if eipAddress != "" || allocationId != "" {
		plan.Id = plan.InstanceId
		plan.IpAddress = types.StringValue(instancePublicIpToEipPublicIp(instance))
		plan.AllocationId = types.StringValue(allocationId)
		resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
		return
	}

	if instancePublicIpToEipString(instance, "InstanceNetworkType") == "classic" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Converting %s: instance %s is not VPC-connected", instancePublicIpToEipTypeName, instanceId),
			"ConvertNatPublicIpToEip only applies to VPC-connected instances; the network type of the instance is classic.",
		)
		return
	}

	// The classic public IP address of a newly created instance or of one whose
	// public bandwidth was just raised is reported with a delay, so wait within a
	// bounded confirmation window before rejecting the conversion: an instance
	// that keeps reporting neither a classic public IP address nor an EIP after
	// the window gets the business precondition error below, while an instance
	// whose address is merely still propagating has the window to appear. The
	// wait also ends on a visible allocation ID: an EIP whose address has not
	// appeared yet still proves the conversion was already done. The window never
	// extends past the create budget. The wait is skipped when the snapshot read
	// above already shows an address (eipAddress and allocationId were both empty
	// here, so the condition reduces to the classic address): waiting on an
	// already satisfied condition would only spend the first poll delay for
	// nothing.
	if _, _, classic := instancePublicIpToEipAttribute(instance); classic == "" {
		precheckCtx, precheckCancel := context.WithTimeout(opCtx, instancePublicIpToEipPrecheckBudget)
		waited, _, waitErr := waitInstancePublicIpToEip(precheckCtx, ecsService, instanceId, func(i map[string]interface{}) bool {
			eip, allocation, classic := instancePublicIpToEipAttribute(i)
			return classic != "" || eip != "" || allocation != ""
		})
		precheckCancel()
		if waitErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling DescribeInstances", instancePublicIpToEipTypeName),
				errs.WrapErrorf(waitErr, errs.DefaultErrorMsg, instancePublicIpToEipTypeName, "DescribeInstances", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		// A graceful expiry (the confirmation window or the create budget ended)
		// keeps the snapshot read before the wait when the wait never observed a
		// response, so the verdict below judges a real instance instead of a nil
		// one.
		if waited != nil {
			instance = waited
		}
	}
	eipAddress, allocationId, _ = instancePublicIpToEipAttribute(instance)
	if eipAddress != "" || allocationId != "" {
		plan.Id = plan.InstanceId
		plan.IpAddress = types.StringValue(instancePublicIpToEipPublicIp(instance))
		plan.AllocationId = types.StringValue(allocationId)
		resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
		return
	}
	classicPublicIp := instancePublicIpToEipPublicIp(instance)
	if classicPublicIp == "" {
		// The instance kept reporting no public address at all: report the precheck
		// verdict, which keeps the operation-ended error only for a cancelled apply
		// and gives the business precondition diagnosis both when the confirmation
		// window ended on its own and when the create budget ended first (a create
		// timeout shorter than the window).
		instancePublicIpToEipReportMissingAddress(&resp.Diagnostics, opCtx.Err(), instanceId)
		return
	}

	// An instance outside the Running/Stopped statuses is usually in a transitional
	// state (bandwidth modification or order processing); the definitive verdict
	// belongs to ConvertNatPublicIpToEip, so the wait ends without failing. The
	// wait is skipped when the current snapshot already shows a stable status,
	// so a settled instance does not pay the first poll delay for nothing.
	if status := instancePublicIpToEipString(instance, "Status"); status != "Running" && status != "Stopped" {
		if _, _, err = waitInstancePublicIpToEip(opCtx, ecsService, instanceId, func(i map[string]interface{}) bool {
			status := instancePublicIpToEipString(i, "Status")
			return status == "Running" || status == "Stopped"
		}); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling DescribeInstances", instancePublicIpToEipTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, instancePublicIpToEipTypeName, "DescribeInstances", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}

	// The state checks are done but the operation may have ended inside them
	// (a cancelled apply or an expired create budget both surface here, because
	// the waits above end gracefully on the deadline): calling the write API
	// with an ended context would only fail with a bare context error and an
	// ambiguous non-idempotent write, so the ended operation is reported before
	// the call instead, together with the guarantee that no conversion took
	// place.
	if opCtx.Err() != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: operation ended before calling ConvertNatPublicIpToEip", instancePublicIpToEipTypeName),
			"The apply was cancelled or the create timeout expired during the state checks before the conversion, so ConvertNatPublicIpToEip was not called and no conversion took place. No EIP address was created or billed; retry the apply, or raise the create timeout if the instance reports its public IP address or its status slowly.",
		)
		return
	}

	action := "ConvertNatPublicIpToEip"
	request := map[string]interface{}{
		"RegionId":   r.Meta().RegionId,
		"InstanceId": instanceId,
	}
	// ConvertNatPublicIpToEip has no ClientToken, so the write is non-idempotent and
	// only pre-execution throttling rejections and the conflict codes above are
	// retried. The conflicts are the case worth retrying: the API answers them
	// while a previous request on the same instance is still processing and once
	// the conversion has already taken effect, so a write that hits one may have
	// been performed — but replaying is safe here, because the endpoint performs
	// the conversion at most once: after a previous ConvertNatPublicIpToEip took
	// effect the retry keeps hitting the same conflict code instead of converting
	// a second address, and once an unrelated previous request completes the
	// retry performs the conversion. The retries are bounded by
	// instancePublicIpToEipConflictRetryBudget instead of the whole create budget:
	// a conflict that persists for the whole window (the conversion already took
	// effect, or an unrelated operation holds the instance longer than the window)
	// stops replaying the non-idempotent write and falls through to the error path
	// below, which reconciles by waiting for the EIP address within the remaining
	// create budget and otherwise reports the write error. Every other outcome
	// stops at the first response: the deterministic rejections (the request never
	// reached the endpoint, or a decodable 4xx business rejection that is neither
	// a conflict code nor a post-conversion code) fail immediately, while the
	// genuinely ambiguous ones — transport timeouts, undecodable responses,
	// decodable 5xx, and the post-conversion codes the API answers once the
	// conversion has already taken effect — are reconciled by the same error path.
	// A create that is retried by the next apply finds the EIP address in the
	// precheck and skips the call. RpcPostWithContext binds the HTTP round trip to
	// the conflict retry window, so a cancelled or expired apply aborts the
	// in-flight request instead of leaving it running in the background; the single
	// retry owner stays RetryWithPolicy.
	conflictRetryCtx, conflictRetryCancel := context.WithTimeout(opCtx, instancePublicIpToEipConflictRetryBudget)
	response, err := helper.RetryWithPolicy(conflictRetryCtx, 0, helper.NonIdempotentWritePolicy().WithExtraCodes(instancePublicIpToEipWriteConflictCodes...), func() (map[string]interface{}, error) {
		return r.Meta().RpcPostWithContext(conflictRetryCtx, "Ecs", "2014-05-26", action, nil, request)
	})
	conflictRetryCancel()
	logs.AddDebug(action, response, request)
	if err != nil {
		// A write the endpoint provably never performed — the request was not sent
		// (the lifecycle context ended before transport began), the endpoint
		// explicitly rejected it without a decodable business error (a signed
		// request is never followed across a redirect; a 4xx whose body could not
		// be decoded), or the endpoint answered a decodable 4xx business rejection
		// that is neither a conflict code nor a post-conversion code — is a
		// deterministic rejection: no EIP can become visible from it, so waiting
		// for one would only spend the remaining create budget polling before
		// reporting the same error, and an EIP made visible by anything else in
		// the meantime would be misattributed to this rejected call as a success.
		// Fail with the original error instead of reconciling. The ambiguous
		// outcomes below — transport timeouts, undecodable responses, decodable
		// 5xx, the conflict codes the API answers both while a previous request is
		// still processing and once the conversion has already taken effect, and
		// the post-conversion codes the API answers once the conversion took effect
		// and the instance no longer holds a classic public IP address — are the
		// ones whose result is not a proof of rejection and keep the
		// reconciliation wait.
		if instancePublicIpToEipWriteRejected(err) && !instancePublicIpToEipPostConversionRejected(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Converting %s: calling ConvertNatPublicIpToEip", instancePublicIpToEipTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, instancePublicIpToEipTypeName, "ConvertNatPublicIpToEip", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		// The write is non-idempotent and the error is an ambiguous outcome: the API
		// has no ClientToken, and the conflict codes above are answered after the
		// conversion was executed too, so the write error does not prove the write
		// was rejected — the retries may have stopped on the window without the
		// conflict resolving, or the response may be a timeout, an undecodable
		// body or a decodable 5xx from the very first attempt. The post-conversion
		// codes are the same ambiguity from the other side: the precheck above
		// confirmed a classic public IP address on the instance, so a rejection
		// that answers a missing classic public IP address means the conversion
		// took effect between the precheck and the call (for instance a
		// concurrent ConvertNatPublicIpToEip), and the reconciliation turns the
		// apply into the same idempotent success the precheck itself would have
		// reported. Re-read the instance within the remaining create budget
		// instead: the EIP address becomes visible with the same delay as after a
		// success response, so waiting for it rather than reading once keeps the
		// resource identity whenever the conversion actually took effect, while a
		// rejected conversion reports no EIP and the wait expires into the
		// original error. Only responses read after the failed call count as
		// evidence of its effect: the instance snapshot taken before the call
		// describes the pre-conversion state, so the wait never evaluates the
		// condition on it.
		reconciled, eipFound, waitErr := waitInstancePublicIpToEip(opCtx, ecsService, instanceId, func(i map[string]interface{}) bool {
			eip, allocation, _ := instancePublicIpToEipAttribute(i)
			return eip != "" || allocation != ""
		})
		if waitErr == nil && eipFound {
			_, allocationId, _ = instancePublicIpToEipAttribute(reconciled)
			plan.Id = plan.InstanceId
			plan.IpAddress = types.StringValue(instancePublicIpToEipConfirmedAddress(reconciled, classicPublicIp))
			plan.AllocationId = types.StringValue(allocationId)
			if allocationId == "" {
				// The reconciliation stops as soon as the conversion is confirmed
				// effective, which can happen while the EIP address is visible and
				// its allocation ID is not: surface the gap exactly like the
				// post-success confirmation instead of silently succeeding with an
				// empty allocation_id.
				instancePublicIpToEipWarnAllocationGap(&resp.Diagnostics)
			}
			resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Converting %s: calling ConvertNatPublicIpToEip", instancePublicIpToEipTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, instancePublicIpToEipTypeName, "ConvertNatPublicIpToEip", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// ConvertNatPublicIpToEip is synchronous (a success response carries only a
	// RequestId), but the EIP address and its allocation ID become visible in
	// DescribeInstances with a delay. Confirm them within the remaining create
	// budget, on responses read after the call only: the pre-conversion snapshot
	// is not evidence of the conversion's effect. The condition requires both
	// the address and the allocation ID: stopping at the first one to appear
	// would record an empty allocation_id in the state, which the takeover
	// runbook needs to import the EIP into alicloud_eip_address. A pair that has
	// not appeared by the deadline keeps the resource identity: the conversion
	// is already effective, the state keeps the observed address and the next
	// refresh completes the pair. A confirmation read that still fails after its
	// own transient retries fails the create instead: a read that keeps failing
	// is a real error rather than a convergence delay, and a warning would let
	// the apply succeed with an unconfirmed state; the next apply re-enters
	// through the idempotency precheck and records the pair without calling
	// ConvertNatPublicIpToEip again. An apply cancelled while the pair is being
	// confirmed keeps the resource identity too, with a warning: the conversion
	// is already effective, so the cancelled lifecycle is not a business failure.
	instance, _, err = waitInstancePublicIpToEip(opCtx, ecsService, instanceId, func(i map[string]interface{}) bool {
		eip, allocation, _ := instancePublicIpToEipAttribute(i)
		return eip != "" && allocation != ""
	})
	if err != nil {
		if errors.Is(err, context.Canceled) {
			// The conversion is effective and the apply was cancelled while its
			// effect was being confirmed: persist the resource identity with the
			// attributes observed so far instead of failing without a state
			// record. The observed values are the classic address observed before
			// the conversion together with the EIP attributes observed during the
			// confirmation (both empty while the EIP address was not visible
			// yet), and the next refresh completes them.
			_, observedAllocation, _ := instancePublicIpToEipAttribute(instance)
			plan.Id = plan.InstanceId
			plan.IpAddress = types.StringValue(instancePublicIpToEipConfirmedAddress(instance, classicPublicIp))
			plan.AllocationId = types.StringValue(observedAllocation)
			resp.Diagnostics.AddWarning(
				fmt.Sprintf("Creating %s: the apply was cancelled after the conversion", instancePublicIpToEipTypeName),
				fmt.Sprintf("The classic public IP address of instance %s was converted to an EIP address and the conversion is effective, but the apply was cancelled while the EIP address was being confirmed in DescribeInstances. The state records the resource with the public IP address observed for the instance and the allocation ID observed so far (empty while the EIP address was not visible yet); the next refresh re-reads the instance and completes both attributes, which the takeover runbook needs. The EIP address keeps being billed as an EIP either way.", instanceId),
			)
			resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Confirming the EIP address of %s: calling DescribeInstances", instancePublicIpToEipTypeName),
			fmt.Sprintf("%s. The conversion is already effective, so the EIP address keeps being billed as an EIP either way; the next apply re-enters through the idempotency precheck and records the EIP address and its allocation ID without calling ConvertNatPublicIpToEip again. Retry the apply, or run terraform refresh first once the instance reports the pair.",
				errs.WrapErrorf(err, errs.DefaultErrorMsg, instancePublicIpToEipTypeName, "DescribeInstances", errs.AlibabaCloudSdkGoERROR).Error()),
		)
		return
	}
	_, allocationId, _ = instancePublicIpToEipAttribute(instance)
	publicIp := instancePublicIpToEipConfirmedAddress(instance, classicPublicIp)
	if allocationId == "" {
		// An address-only visibility (the pair has not appeared by the deadline):
		// the conversion is effective, the state keeps the observed address, and
		// the next refresh completes the pair. The allocation ID is what the
		// takeover runbook imports, so the gap is surfaced instead of silently
		// recording an empty attribute.
		instancePublicIpToEipWarnAllocationGap(&resp.Diagnostics)
	}

	plan.Id = plan.InstanceId
	plan.IpAddress = types.StringValue(publicIp)
	plan.AllocationId = types.StringValue(allocationId)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *instancePublicIpToEipResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state instancePublicIpToEipResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The read keeps retrying transient errors (throttling, service unavailable,
	// connection resets) within its own budget, because a refresh must not fail on
	// a single blip between two successful reads. Read declares no timeout of its
	// own, so the budget is capped here instead.
	readCtx, cancel := context.WithTimeout(ctx, instancePublicIpToEipReadBudget)
	defer cancel()
	instance, found, err := instancePublicIpToEipRead(readCtx, NewService(r.Meta()), state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeInstances", instancePublicIpToEipTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, instancePublicIpToEipTypeName, "DescribeInstances", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	// DescribeInstances has no instance-not-found error code: a success response
	// whose filtered instance list is empty or absent is the definitive business
	// absence of the instance, so the state record is removed. A raw HTTP 404 from
	// a gateway or a proxy and an error whose message merely mentions NotFound are
	// reported as errors instead, because neither proves the instance is gone:
	// clearing the state on them would plan a re-creation of the conversion.
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}

	// The recorded addresses follow the remote view whenever the instance reports
	// an address or an allocation ID: the last known address is kept only inside
	// the allocation-only visibility window right after a conversion. When the
	// instance reports neither, both computed attributes are zeroed whether or not
	// an allocation ID was ever recorded: the address was released or unbound
	// outside Terraform (or the imported instance no longer has one), and the empty
	// values expose the drift in the next plan instead of the state silently
	// keeping a stale address, which the delete warning and the takeover runbook
	// would otherwise point at a no longer existing allocation.
	state.IpAddress, state.AllocationId = instancePublicIpToEipRecordedAddresses(instance, state.IpAddress, state.AllocationId)
	// An import fills only id; backfill instance_id from the instance the id
	// describes so the refreshed state is complete.
	state.InstanceId = types.StringValue(instancePublicIpToEipString(instance, "InstanceId"))
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// Update is reachable only for a timeouts-only change: instance_id triggers
// replacement and every other attribute is Computed, so nothing the conversion
// manages can change in place. ip_address and allocation_id are unknown in that
// plan, so the live instance is read back instead of persisting the unknown
// values. The update always returns a non-empty state: an instance that no longer
// exists fails it with an error diagnostic (the refresh removes the record), and
// an empty state after a successful update is a framework contract violation.
func (r *instancePublicIpToEipResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state instancePublicIpToEipResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The read keeps retrying transient errors within its own budget, exactly like
	// the read of Read: an apply must not fail on a single blip between two
	// successful reads. Update declares no timeout of its own, so the budget is
	// capped here instead.
	readCtx, cancel := context.WithTimeout(ctx, instancePublicIpToEipReadBudget)
	defer cancel()
	instance, found, err := instancePublicIpToEipRead(readCtx, NewService(r.Meta()), state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling DescribeInstances", instancePublicIpToEipTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, instancePublicIpToEipTypeName, "DescribeInstances", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	// An absent instance is an error here, never a state removal: Update must
	// return a non-empty state, and removing it without a diagnostic makes the
	// framework fail the apply with Missing Resource State After Update while
	// the stale state record stays. The refresh removes the record of a deleted
	// instance instead, through the absence verdict of Read.
	if !found {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: the ECS instance %s does not exist", instancePublicIpToEipTypeName, state.Id.ValueString()),
			"The ECS instance described by this resource was released or deleted outside Terraform. Refresh the state (terraform refresh) or run a new plan: the refresh removes the resource record of a deleted instance, and the following apply then plans the conversion for the instance of the configuration.",
		)
		return
	}

	// The read-back applies the persistence rules of Read: the remote view whenever
	// the instance reports an address or an allocation ID, the last known address
	// only within the allocation-only visibility window right after a conversion,
	// and the zeroed values once the instance reports neither an address nor an
	// allocation ID. The plan's unknown values are never persisted.
	state.IpAddress, state.AllocationId = instancePublicIpToEipRecordedAddresses(instance, state.IpAddress, state.AllocationId)
	state.InstanceId = types.StringValue(instancePublicIpToEipString(instance, "InstanceId"))
	state.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// Delete implements resource.Resource.
func (r *instancePublicIpToEipResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// ConvertNatPublicIpToEip has no reverse API, so deleting the resource removes
	// only the state record: the instance keeps its EIP address. Take the EIP
	// address over into alicloud_eip_address (see the import runbook in the
	// documentation) to manage and release it; the schema and the documentation
	// disclose this. When the state records the allocation ID of the converted
	// EIP address, warn about the address left behind, because it keeps being
	// billed until the takeover. A refresh that no longer finds the address on the
	// instance zeroes both attributes, so that warning never points at an
	// allocation that was released or unbound outside Terraform. A state that
	// records an address without an allocation ID was written while the EIP pair
	// was not fully visible yet (a cancelled apply or a confirmation that ran out
	// of budget): the converted EIP address may still be allocated and billed even
	// though the state cannot identify it, so the destroy warns about that gap as
	// well instead of removing the record silently.
	var state instancePublicIpToEipResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if allocation := state.AllocationId.ValueString(); allocation != "" {
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Deleting %s", instancePublicIpToEipTypeName),
			fmt.Sprintf("The converted EIP address (%s) is not released: the instance keeps it and it continues to be billed. To manage and release it, import it into an alicloud_eip_address resource (terraform import alicloud_eip_address.<name> %s) as described in the documentation.", allocation, allocation),
		)
	} else if publicIp := state.IpAddress.ValueString(); publicIp != "" {
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Deleting %s", instancePublicIpToEipTypeName),
			"The state records a public IP address but no allocation ID for the converted EIP address, so this resource cannot hand the address over. Refresh the state (terraform refresh) before removing the resource: the refresh re-reads the instance and completes the allocation ID, which the alicloud_eip_address takeover runbook needs. Without the takeover, the converted EIP address stays allocated and billed.",
		)
	}
}

func (r *instancePublicIpToEipResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// instancePublicIpToEipWriteConflictCodes lists the decodable business codes the
// ConvertNatPublicIpToEip API answers while a previous request on the same
// instance is still processing (HTTP 409: OperationConflict, denied due to a
// conflict with a previous request; TokenProcessing, the previous token request
// is still processing; InvalidOperation.Conflict, the ECS task of the instance
// is conflicted). The API also answers them once the conversion has already
// taken effect, so their result is genuinely ambiguous: a write that hits one of
// them may have been performed. The create retried these codes within
// instancePublicIpToEipConflictRetryBudget for exactly that reason, and
// instancePublicIpToEipWriteRejected keeps them ambiguous.
var instancePublicIpToEipWriteConflictCodes = []string{"OperationConflict", "TokenProcessing", "InvalidOperation.Conflict"}

// instancePublicIpToEipWriteRejected reports whether a ConvertNatPublicIpToEip
// write error is a deterministic rejection — the endpoint provably did not
// perform the write. The transport-level sentinels cover the request never
// being sent (the lifecycle context ended before transport began) and the
// endpoint rejecting it without a decodable business error (a signed request is
// never followed across a redirect; a 4xx whose body could not be decoded). A
// decodable 4xx business error is a deterministic rejection unless its code or
// status is one of the conflict codes above: a decodable business rejection
// carries the API's verdict, and no EIP can become visible from it. The
// remaining outcomes — transport timeouts (context errors, network errors), any
// undecodable response other than a 4xx rejection, decodable 5xx, and the
// conflict codes — leave the write's result unknown and stay ambiguous.
func instancePublicIpToEipWriteRejected(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, tfclient.ErrRpcRejectedResponse) || errors.Is(err, tfclient.ErrRpcRequestNotSent) {
		return true
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	if errors.Is(err, tfclient.ErrUnreadableResponse) {
		return false
	}
	var sdkErr *tea.SDKError
	if !errors.As(err, &sdkErr) {
		return false
	}
	status := tea.IntValue(sdkErr.StatusCode)
	if status >= 500 || status == 409 {
		return false
	}
	// The code comparison runs on the error extracted above, not on the possibly
	// wrapped err: the conflict codes are exact API codes, and a decodable
	// conflict rejection stays ambiguous at any status.
	for _, conflict := range instancePublicIpToEipWriteConflictCodes {
		if tea.StringValue(sdkErr.Code) == conflict {
			return false
		}
	}
	return status >= 400
}

// instancePublicIpToEipPostConversionRejectedCodes lists the decodable business
// codes the ConvertNatPublicIpToEip API answers once the conversion has already
// taken effect and the instance no longer holds a classic public IP address:
// InvalidInstance.IpAddressMissing (the instance reports no classic public IP
// address left to convert), OperationDenied (the operation is denied for an
// instance without a classic public IP address) and Forbidden.InvalidPublicBandwidth
// (the endpoint answers HTTP 403 once the conversion cleared the classic public
// bandwidth of the instance). The precheck before the write confirms a classic
// public IP address on the instance, so a write that hits one of these codes
// raced a conversion that took effect between the precheck and the call — the
// same race the conflict codes answer from the processing side — and the
// rejection is not a proof that the write was not performed.
var instancePublicIpToEipPostConversionRejectedCodes = []string{
	"InvalidInstance.IpAddressMissing",
	"OperationDenied",
	"Forbidden.InvalidPublicBandwidth",
}

// instancePublicIpToEipPostConversionRejected reports whether a decodable 4xx
// ConvertNatPublicIpToEip rejection carries one of the post-conversion codes:
// the create routes these rejections to the reconciliation wait instead of
// failing immediately, so an apply that raced a concurrent conversion records
// the converted EIP address in the state (the idempotent success the precheck
// itself would have reported) instead of losing track of it until the next
// apply. The status bounds exclude the conflict status and the server-side
// failures, which the other classifications already keep ambiguous, and the
// code comparison runs on the extracted SDK error, matching the exact API codes.
func instancePublicIpToEipPostConversionRejected(err error) bool {
	if err == nil {
		return false
	}
	var sdkErr *tea.SDKError
	if !errors.As(err, &sdkErr) {
		return false
	}
	status := tea.IntValue(sdkErr.StatusCode)
	if status < 400 || status == 409 || status >= 500 {
		return false
	}
	for _, code := range instancePublicIpToEipPostConversionRejectedCodes {
		if tea.StringValue(sdkErr.Code) == code {
			return true
		}
	}
	return false
}

// instancePublicIpToEipAttribute extracts the public address view of a
// DescribeInstances instance item: the EIP address, the EIP allocation ID and
// the classic public IP address.
func instancePublicIpToEipAttribute(instance map[string]interface{}) (eipAddress, allocationId, classicPublicIp string) {
	if eip, ok := instance["EipAddress"].(map[string]interface{}); ok {
		if v, ok := eip["IpAddress"].(string); ok {
			eipAddress = v
		}
		if v, ok := eip["AllocationId"].(string); ok {
			allocationId = v
		}
	}
	if public, ok := instance["PublicIpAddress"].(map[string]interface{}); ok {
		if ips, ok := public["IpAddress"].([]interface{}); ok && len(ips) > 0 {
			if v, ok := ips[0].(string); ok {
				classicPublicIp = v
			}
		}
	}
	return eipAddress, allocationId, classicPublicIp
}

// instancePublicIpToEipPublicIp returns the current public IP address of the
// instance: the classic public IP address while it is allocated, the EIP address
// after the conversion.
func instancePublicIpToEipPublicIp(instance map[string]interface{}) string {
	eipAddress, _, classicPublicIp := instancePublicIpToEipAttribute(instance)
	if classicPublicIp != "" {
		return classicPublicIp
	}
	return eipAddress
}

// instancePublicIpToEipConfirmedAddress returns the public address the state
// records right after the conversion is confirmed effective: the address
// DescribeInstances reports for the instance, and the classic address observed
// before the conversion while the converted EIP address is still propagating and
// the classic address is already gone from the responses, because the conversion
// never changes the IP address.
func instancePublicIpToEipConfirmedAddress(instance map[string]interface{}, classicPublicIp string) string {
	if publicIp := instancePublicIpToEipPublicIp(instance); publicIp != "" {
		return publicIp
	}
	return classicPublicIp
}

// instancePublicIpToEipWarnAllocationGap surfaces a conversion that is already
// effective while DescribeInstances reports no allocation ID for it: the state
// records an empty allocation_id, which the alicloud_eip_address takeover
// runbook needs, so the gap is reported instead of silently succeeding. Shared
// by the post-success confirmation and the failure reconciliation, which both
// stop as soon as the conversion is confirmed effective.
func instancePublicIpToEipWarnAllocationGap(diags *diag.Diagnostics) {
	diags.AddWarning(
		fmt.Sprintf("Confirming the EIP address of %s", instancePublicIpToEipTypeName),
		"The conversion is effective but DescribeInstances did not report the EIP address together with its allocation ID within the create budget spent confirming it. The state keeps the public IP address observed for the instance and an empty allocation ID; the next refresh re-reads the instance and completes the address and the allocation ID, which the takeover runbook needs.",
	)
}

// instancePublicIpToEipReportMissingAddress reports the precheck verdict for an
// instance that kept reporting neither a classic public IP address nor an EIP
// address before the conversion. A cancelled apply keeps the operation-ended
// error: reporting a missing classic public IP address would misattribute the
// cancellation to the business precondition. A create budget that expired during
// the confirmation wait gets the same business diagnosis as a confirmation
// window that ended on its own: the wait ran until the budget ended without ever
// observing a response showing an address, an instance whose address were merely
// propagating would have reported it within the window in practice, and a
// longer budget does not create an address on an instance whose public bandwidth
// is zero — so the actionable verdict is the business precondition, with the
// propagation caveat kept for an instance that was just created or just had its
// public bandwidth raised.
func instancePublicIpToEipReportMissingAddress(diags *diag.Diagnostics, opCtxErr error, instanceId string) {
	if opCtxErr != nil && !errors.Is(opCtxErr, context.DeadlineExceeded) {
		// The apply was cancelled before any response showing an address was
		// observed: reporting a missing classic public IP address would
		// misattribute the cancelled apply to the business precondition, so the
		// ended operation is reported instead.
		diags.AddError(
			fmt.Sprintf("Creating %s: create timeout expired while waiting for the public IP address of instance %s", instancePublicIpToEipTypeName, instanceId),
			"The create operation ended before DescribeInstances reported any public IP address of the instance: no conversion was performed, so no EIP address was created or billed. The apply was cancelled or the create timeout (including the state checks before the conversion) expired; retry the apply, or raise the create timeout if the instance reports its public IP address slowly (a recently created instance or a recently raised public bandwidth).",
		)
		return
	}
	if opCtxErr != nil {
		// The create budget ended while the confirmation wait was still running
		// (a create timeout shorter than the confirmation window): the diagnosis
		// is the business precondition, not the ended budget — the guarantee that
		// no conversion was performed stays in the message.
		diags.AddError(
			fmt.Sprintf("Converting %s: instance %s has no classic public IP address", instancePublicIpToEipTypeName, instanceId),
			"ConvertNatPublicIpToEip converts an allocated classic public IP address to an EIP address. DescribeInstances reported neither a classic public IP address nor an EIP address for the instance until the create timeout (including the state checks before the conversion) expired: no conversion was performed, so no EIP address was created or billed. Allocate a classic public IP address to the instance first (a VPC-connected instance with a public bandwidth of at least 1 Mbit/s); if the instance was just created or its public bandwidth was just raised, its address may still be propagating: retry the apply or raise the create timeout.",
		)
		return
	}
	diags.AddError(
		fmt.Sprintf("Converting %s: instance %s has no classic public IP address", instancePublicIpToEipTypeName, instanceId),
		"ConvertNatPublicIpToEip converts an allocated classic public IP address to an EIP address. DescribeInstances reported neither a classic public IP address nor an EIP address for the instance within the confirmation window before the conversion. Allocate a classic public IP address to the instance first (a VPC-connected instance with a public bandwidth of at least 1 Mbit/s); if the instance was just created or its public bandwidth was just raised, retry the apply once the address is reported.",
	)
}

// instancePublicIpToEipRecordedAddresses returns the address view the state records
// after reading the instance. The allocation ID follows the remote view whenever
// the instance reports one, and the address follows the remote view whenever the
// instance reports an address. In the allocation-only visibility window right after
// a conversion (the EipAddress block exists but its IpAddress field has not
// appeared yet) the last known address is kept instead of recording an empty one,
// because the conversion never changes the IP address; the next refresh records the
// address once it appears. When the instance reports neither an address nor an
// allocation ID, both attributes are recorded as empty whether or not an allocation
// ID was recorded before: a recorded address that the instance no longer reports
// was released or unbound outside Terraform (or the imported instance never had
// one), and the empty values expose the drift in the next plan instead of the state
// silently keeping a stale address. A null prior value (an import fills only id) is
// recorded as the empty string instead of staying null: a null computed attribute
// turns unknown in every plan, which reports an in-place update on each apply,
// while an empty string converges.
func instancePublicIpToEipRecordedAddresses(instance map[string]interface{}, priorIpAddress, priorAllocationId types.String) (ipAddress, allocationId types.String) {
	remoteIpAddress := instancePublicIpToEipPublicIp(instance)
	_, remoteAllocationId, _ := instancePublicIpToEipAttribute(instance)
	if remoteIpAddress != "" {
		// The instance reports a public address (classic or EIP): record the remote
		// view of both attributes.
		return types.StringValue(remoteIpAddress), types.StringValue(remoteAllocationId)
	}
	if remoteAllocationId != "" {
		// Allocation-only visibility window: the remote allocation ID is the truth,
		// and the last known address is kept because the conversion never changes
		// the IP address.
		if priorIpAddress.IsNull() {
			return types.StringValue(""), types.StringValue(remoteAllocationId)
		}
		return priorIpAddress, types.StringValue(remoteAllocationId)
	}
	// The instance reports neither an address nor an allocation ID, regardless of
	// what the state recorded before: an address that was recorded earlier was
	// released or unbound outside Terraform, and an imported instance whose
	// address is gone must not keep the imported value either. Recording both as
	// empty keeps the computed attributes truthful to the remote view; the next
	// refresh corrects them once the instance reports an address again (for
	// instance an EIP whose visibility lags behind its allocation ID).
	return types.StringValue(""), types.StringValue("")
}

// instancePublicIpToEipString reads a plain string attribute from a
// DescribeInstances instance item.
func instancePublicIpToEipString(instance map[string]interface{}, key string) string {
	if v, ok := instance[key].(string); ok {
		return v
	}
	return ""
}

// instancePublicIpToEipInstanceView carries the outcome of one DescribeInstances
// read through helper.RetryWithPolicy, whose generic call signature cannot return
// the extra found flag directly.
type instancePublicIpToEipInstanceView struct {
	instance map[string]interface{}
	found    bool
}

// instancePublicIpToEipDescribe reads the instance view of one DescribeInstances
// response: the read API of the resource filters on the requested instance ID,
// so the response describes exactly that instance or none. DescribeInstances has
// no instance-not-found error code: a filter that matches no instance is a
// success response whose instance list is empty or whose Instances node is
// absent, and that absence is reported as found=false instead of an error, so
// the callers decide between removing the state record and reporting a missing
// instance. A response whose Instances node exists but does not decode into the
// documented instance list shape, or an item that describes a different instance
// than the one requested, is an inconsistent answer rather than an absence and
// stays an error.
func instancePublicIpToEipDescribe(ctx context.Context, svc *Service, instanceId string) (map[string]interface{}, bool, error) {
	action := "DescribeInstances"
	request := map[string]interface{}{
		"RegionId":    svc.client.RegionId,
		"InstanceIds": convert.ConvertListToJsonString([]interface{}{instanceId}),
	}
	// The HTTP round trip is bound to the caller's ctx: a cancelled or expired
	// operation aborts the in-flight request instead of leaving it running in the
	// background. The call is a single attempt, because the transient-error
	// retries of the read call sites are owned by the instancePublicIpToEip
	// wrapper around helper.RetryWithPolicy, so the SDK must not retry on its own.
	response, err := svc.client.RpcPostWithContext(ctx, "Ecs", "2014-05-26", action, nil, request)
	if err != nil {
		return nil, false, err
	}
	logs.AddDebug(action, response, request)
	if _, ok := response["Instances"]; !ok {
		return nil, false, nil
	}
	items, err := jsonpath.Get("$.Instances.Instance", response)
	if err != nil {
		return nil, false, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, instanceId, "$.Instances.Instance", response)
	}
	list, ok := items.([]interface{})
	if !ok {
		return nil, false, fmt.Errorf("DescribeInstances answered an Instances.Instance node that is not a list for instance %s: %v", instanceId, items)
	}
	if len(list) == 0 {
		return nil, false, nil
	}
	instance, ok := list[0].(map[string]interface{})
	if !ok {
		return nil, false, fmt.Errorf("DescribeInstances answered an instance item that is not an object for instance %s: %v", instanceId, list[0])
	}
	if got := instancePublicIpToEipString(instance, "InstanceId"); got != instanceId {
		return nil, false, fmt.Errorf("DescribeInstances answered instance %s where %s was requested", got, instanceId)
	}
	return instance, true, nil
}

// instancePublicIpToEipRead reads one DescribeInstances response under the standard
// read retry policy: a single throttling answer, transient infrastructure or
// network blip or generic 5xx between two successful reads is not a convergence
// delay and must not abort a wait or a refresh that is still within its budget, so
// those errors are retried within the budget of ctx (unbounded throttling retries,
// a few transient and 5xx retries with backoff). The decodable business errors are
// never classified as transient, so the rejection handling of the callers is
// unchanged; the absence of the instance is carried by the found flag instead of an
// error code, because DescribeInstances reports a filter that matches no instance
// as an empty list on a success response. The retry owner of these read call sites
// is this wrapper.
func instancePublicIpToEipRead(ctx context.Context, svc *Service, instanceId string) (map[string]interface{}, bool, error) {
	view, err := helper.RetryWithPolicy(ctx, 0, helper.DefaultReadPolicy(), func() (instancePublicIpToEipInstanceView, error) {
		instance, found, err := instancePublicIpToEipDescribe(ctx, svc, instanceId)
		if err != nil {
			return instancePublicIpToEipInstanceView{}, err
		}
		return instancePublicIpToEipInstanceView{instance: instance, found: found}, nil
	})
	if err != nil {
		return nil, false, err
	}
	return view.instance, view.found, nil
}

// instancePublicIpToEipPollDeadlineExpired reports whether err is the wait
// context ending because its budget was exhausted (the read was abandoned
// mid-retry by RetryWithPolicy returning the context error) rather than a read
// failure: the wait then expires gracefully and the caller judges the last
// observed state, exactly as when the deadline is hit between two polls. A
// cancellation of the apply is handled by the caller of this predicate before
// it runs, so in practice only DeadlineExceeded reaches the graceful expiry.
func instancePublicIpToEipPollDeadlineExpired(waitCtx context.Context, err error) bool {
	return waitCtx.Err() != nil && (errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded))
}

// waitInstancePublicIpToEip polls DescribeInstances with the shared state waiter
// until cond holds on a response read after the wait started: the post-write waits
// confirm the effect of a ConvertNatPublicIpToEip call, so a snapshot taken before
// the wait is not evidence of it and the condition is always evaluated on fresh
// responses. ctx carries the operation deadline and the waiter spends the remaining
// budget of it: the waiter's Delay (instancePublicIpToEipPollDelay) postpones the
// first poll so a read issued right after a write does not race the propagation
// delay, and the waiter's MinTimeout spaces the following polls. Each poll runs
// under the read retry policy of instancePublicIpToEipRead, so a transient read
// failure between two successful reads does not abort the wait, while a read that
// still fails after those retries is a failure, not a convergence delay, and ends
// the wait with that error. An instance that stops answering DescribeInstances
// within the wait was released or deleted: the wait ends with an error so the
// caller reports the missing instance instead of a deadline. A cancellation of the
// apply is always propagated as context.Canceled: swallowing it would misreport a
// cancelled apply as a business verdict of the caller. A wait that ends without
// cond holding — the operation budget is exhausted — is reported through the found
// flag without an error, together with the last response read, for the caller to
// judge: the pre-conversion waits let ConvertNatPublicIpToEip deliver the
// definitive verdict, the failure reconciliation reports the original write error,
// and the post-success confirmation is best-effort.
func waitInstancePublicIpToEip(ctx context.Context, svc *Service, instanceId string, cond func(map[string]interface{}) bool) (map[string]interface{}, bool, error) {
	deadline, _ := ctx.Deadline()
	var latest map[string]interface{}
	var refreshErr error
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"visible"}, time.Until(deadline), instancePublicIpToEipPollDelay, func() (interface{}, string, error) {
		instance, found, err := instancePublicIpToEipRead(ctx, svc, instanceId)
		if err != nil {
			refreshErr = err
			return nil, "", err
		}
		if !found {
			// DescribeInstances reports a filter that matches no instance as an
			// empty list on a success response: an empty answer within the wait is
			// the instance being gone, not a pending state.
			refreshErr = fmt.Errorf("DescribeInstances answered no instance %s within the wait: the instance was released or deleted", instanceId)
			return nil, "", refreshErr
		}
		latest = instance
		if cond(instance) {
			return instance, "visible", nil
		}
		return instance, "pending", nil
	})
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		// A cancelled apply is propagated instead of being folded into a graceful
		// expiry: the callers keep failing the create as cancelled, so an
		// interrupted operation is never misreported as a business verdict. A
		// poll that failed because the operation budget was exhausted is the
		// deadline being hit, not a read failure: the wait ends without an error
		// and the caller judges the last observed response. Any other poll error
		// — a read that still fails after its own transient retries, or an
		// instance that stopped answering DescribeInstances — is the wait
		// failure instead.
		if errors.Is(ctx.Err(), context.Canceled) {
			return latest, false, ctx.Err()
		}
		if refreshErr != nil && !instancePublicIpToEipPollDeadlineExpired(ctx, refreshErr) {
			return latest, false, refreshErr
		}
		return latest, false, nil
	}
	if instance, ok := raw.(map[string]interface{}); ok {
		return instance, true, nil
	}
	return latest, true, nil
}
