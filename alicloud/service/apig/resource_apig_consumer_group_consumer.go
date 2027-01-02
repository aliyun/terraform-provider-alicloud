package apig

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	consumerGroupConsumerTypeName = "alicloud_apig_consumer_group_consumer"
	consumerGroupConsumerTimeout  = 5 * time.Minute
	// consumerGroupConsumerScanLimitPages bounds the ListConsumerGroupConsumers
	// walk: a server that keeps returning full pages cannot turn the lookup
	// into an endless loop, and reaching the bound fails the lookup instead of
	// reporting the membership as absent.
	consumerGroupConsumerScanLimitPages = 1000
	// consumerGroupConsumerNotFoundCode is the documented business code a
	// consumer group endpoint answers with when the consumer group does not
	// exist.
	consumerGroupConsumerNotFoundCode = "NotFound.ConsumerGroupNotFound"
	// consumerGroupConsumerRecordNotFoundCode is the exact business code the
	// deployed APIG service answers a missing resource with on HTTP 404.
	consumerGroupConsumerRecordNotFoundCode = "DatabaseError.RecordNotFound"
)

var (
	_ resource.Resource                = &consumerGroupConsumerResource{}
	_ resource.ResourceWithImportState = &consumerGroupConsumerResource{}
)

func NewConsumerGroupConsumerResource() resource.Resource {
	return &consumerGroupConsumerResource{}
}

type consumerGroupConsumerResource struct {
	fwadapt.ResourceBase
}

type consumerGroupConsumerIdentifierValidator struct{}

func (consumerGroupConsumerIdentifierValidator) Description(context.Context) string {
	return "must be a non-empty identifier without whitespace, the characters '/', '?', '#', ':', or the path segments '.' and '..'"
}

func (v consumerGroupConsumerIdentifierValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (consumerGroupConsumerIdentifierValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if err := consumerGroupConsumerIdentifierError(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Attribute Value", err.Error())
	}
}

func consumerGroupConsumerIdentifierError(value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("must be non-empty and must not contain only whitespace")
	}
	if strings.IndexFunc(value, unicode.IsSpace) >= 0 {
		return fmt.Errorf("must not contain whitespace")
	}
	if strings.ContainsAny(value, "/?#:") {
		return fmt.Errorf("must not contain '/', '?', '#', or ':'")
	}
	if value == "." || value == ".." {
		return fmt.Errorf("must not be the path segment %q", value)
	}
	return nil
}

type consumerGroupConsumerResourceModel struct {
	Id              types.String `tfsdk:"id"`
	ConsumerGroupId types.String `tfsdk:"consumer_group_id"`
	ConsumerId      types.String `tfsdk:"consumer_id"`
	Name            types.String `tfsdk:"name"`
	Description     types.String `tfsdk:"description"`
	Enable          types.Bool   `tfsdk:"enable"`
	DeployStatus    types.String `tfsdk:"deploy_status"`
	JoinTimestamp   types.Int64  `tfsdk:"join_timestamp"`
}

func (r *consumerGroupConsumerResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = consumerGroupConsumerTypeName
}

func (r *consumerGroupConsumerResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an API Gateway (APIG) Consumer Group Consumer resource that manages one consumer membership in one consumer group.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the consumer group membership. The value is formatted as `<consumer_group_id>:<consumer_id>`.",
			},
			"consumer_group_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					consumerGroupConsumerIdentifierValidator{},
				},
				Description: "The ID of the consumer group that the consumer belongs to. It must be non-empty, must not contain whitespace, must not contain `/`, `?`, `#`, or `:`, and must not be `.` or `..`. Changes to this field trigger replacement.",
			},
			"consumer_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					consumerGroupConsumerIdentifierValidator{},
				},
				Description: "The ID of the consumer that is a member of the consumer group. It must be non-empty, must not contain whitespace, must not contain `/`, `?`, `#`, or `:`, and must not be `.` or `..`. Changes to this field trigger replacement.",
			},
			"name": schema.StringAttribute{
				Computed:    true,
				Description: "The name of the consumer.",
			},
			"description": schema.StringAttribute{
				Computed:    true,
				Description: "The description of the consumer.",
			},
			"enable": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the consumer is enabled.",
			},
			"deploy_status": schema.StringAttribute{
				Computed:    true,
				Description: "The deployment status of the consumer. Valid values: `Processing`, `Failed`, `Success`.",
			},
			"join_timestamp": schema.Int64Attribute{
				Computed:    true,
				Description: "The time when the consumer joined the consumer group, in milliseconds.",
			},
		},
	}
}

func (r *consumerGroupConsumerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan consumerGroupConsumerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	groupId := plan.ConsumerGroupId.ValueString()
	consumerId := plan.ConsumerId.ValueString()
	id := consumerGroupConsumerId(groupId, consumerId)

	opCtx, cancelOp := context.WithTimeout(ctx, consumerGroupConsumerTimeout)
	defer cancelOp()
	deadline, _ := opCtx.Deadline()

	action := consumerGroupConsumerActionPath(groupId, "/batch-add")
	body := map[string]interface{}{
		"consumerIds": []string{consumerId},
	}
	var requestAttempted atomic.Bool
	var unknownOutcomeAttempt atomic.Bool
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), consumerGroupConsumerWritePolicy, func() (map[string]interface{}, error) {
		if ctxErr := opCtx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		requestAttempted.Store(true)
		callResponse, callErr := r.Meta().RoaPost("APIG", "2024-03-27", action, map[string]*string{}, nil, body, false)
		if callErr != nil && consumerGroupConsumerWriteOutcomeUnknown(callErr, true) {
			unknownOutcomeAttempt.Store(true)
		}
		return callResponse, callErr
	})
	logs.AddDebug(action, response, body)
	if err == nil {
		err = consumerGroupConsumerResponseError(response, action)
		if err != nil && consumerGroupConsumerResponseCode(response) == "" {
			unknownOutcomeAttempt.Store(true)
		}
	}
	writeOutcomeUnknown := err != nil && consumerGroupConsumerWriteOutcomeUnknown(err, requestAttempted.Load())
	uncertainWrite := writeOutcomeUnknown || unknownOutcomeAttempt.Load()

	if err != nil {
		detail := errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error()
		if !uncertainWrite {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling BatchAddConsumerGroupConsumers", consumerGroupConsumerTypeName),
				detail,
			)
			return
		}
		r.reportUncertainCreateOutcome(resp, opCtx, deadline, groupId, consumerId, id, fmt.Sprintf("BatchAddConsumerGroupConsumers failed: %s", detail))
		return
	}

	outcome, outcomeErr := consumerGroupConsumerBatchOutcome(response, groupId, consumerId, "BatchAddConsumerGroupConsumers")
	if outcomeErr != nil {
		if uncertainWrite {
			r.reportUncertainCreateOutcome(resp, opCtx, deadline, groupId, consumerId, id, fmt.Sprintf("BatchAddConsumerGroupConsumers failed after an earlier attempt of this apply ended with an unknown write outcome: %s", outcomeErr.Error()))
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling BatchAddConsumerGroupConsumers", consumerGroupConsumerTypeName),
			outcomeErr.Error(),
		)
		return
	}
	if outcome.skipped {
		if uncertainWrite {
			r.reportUncertainCreateOutcome(resp, opCtx, deadline, groupId, consumerId, id, fmt.Sprintf("BatchAddConsumerGroupConsumers reported consumer %s in skippedConsumerIds after an earlier attempt of this apply ended with an unknown write outcome", consumerId))
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: refusing to take over a pre-existing membership", consumerGroupConsumerTypeName),
			fmt.Sprintf("BatchAddConsumerGroupConsumers reported consumer %s in skippedConsumerIds — the consumer already belongs to consumer group %s — so the membership is not created or taken over by this apply: nothing was changed. Adopt the existing membership into this resource's state with terraform import using the composite id %s (see the import section), or remove the membership on the server, and apply again.", consumerId, groupId, id),
		)
		return
	}
	if !outcome.succeeded {
		if uncertainWrite {
			r.reportUncertainCreateOutcome(resp, opCtx, deadline, groupId, consumerId, id, fmt.Sprintf("BatchAddConsumerGroupConsumers answered success without naming consumer %s in successConsumerIds or skippedConsumerIds after an earlier attempt of this apply ended with an unknown write outcome", consumerId))
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: unconfirmed BatchAddConsumerGroupConsumers response", consumerGroupConsumerTypeName),
			fmt.Sprintf("BatchAddConsumerGroupConsumers answered success without naming consumer %s in successConsumerIds or skippedConsumerIds, so this apply cannot prove it created the membership of consumer %s in consumer group %s: nothing is tracked. If the membership was committed, adopt it into this resource's state with terraform import using the composite id %s (see the import section), or remove it on the server, and apply again.", consumerId, consumerId, groupId, id),
		)
		return
	}

	item, err := r.describeConsumerGroupConsumer(opCtx, groupId, consumerId, time.Until(deadline))
	if err != nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: calling ListConsumerGroupConsumers", consumerGroupConsumerTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "ListConsumerGroupConsumers", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if item == nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: calling ListConsumerGroupConsumers", consumerGroupConsumerTypeName),
			fmt.Sprintf("BatchAddConsumerGroupConsumers reported no failure, but consumer %s is not listed in consumer group %s, so the membership cannot be confirmed; the id %s is kept in state so the next refresh can reconcile it", consumerId, groupId, id),
		)
		return
	}

	model, diags := consumerGroupConsumerState(groupId, consumerId, item)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// reportUncertainCreateOutcome handles a create whose outcome is unknown: an
// attempt may have committed the membership while the response was lost, the
// retry answered skipped, or the answer named no result. The listing is
// queried in the remaining create budget for the diagnostic only; the
// membership is never taken over because the API carries no client token and
// no deterministic ownership key, so every branch fails without writing state
// and points at the import path.
func (r *consumerGroupConsumerResource) reportUncertainCreateOutcome(resp *resource.CreateResponse, opCtx context.Context, deadline time.Time, groupId, consumerId, id, reason string) {
	item, queryErr := r.describeConsumerGroupConsumer(opCtx, groupId, consumerId, time.Until(deadline))
	switch {
	case queryErr != nil:
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: confirming the membership after an uncertain write", consumerGroupConsumerTypeName),
			fmt.Sprintf("%s, so the write outcome is unknown, and the confirming ListConsumerGroupConsumers call failed: %s. Nothing is tracked: if the write committed the membership, adopt it into this resource's state with terraform import using the composite id %s (see the import section), or remove it on the server, and apply again.", reason, queryErr.Error(), id),
		)
	case item != nil:
		joined := "an unreported timestamp"
		if raw := item["joinTimestamp"]; raw != nil {
			joined = fmt.Sprintf("%v", raw)
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: refusing to take over a membership after an uncertain write", consumerGroupConsumerTypeName),
			fmt.Sprintf("%s, so whether this apply created the membership is unknown, and ListConsumerGroupConsumers lists consumer %s in consumer group %s with joinTimestamp %s. The membership is not taken over and nothing is tracked: adopt it into this resource's state with terraform import using the composite id %s (see the import section) if this apply created it, or remove it on the server, then apply again.", reason, consumerId, groupId, joined, id),
		)
	default:
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: confirming the membership after an uncertain write", consumerGroupConsumerTypeName),
			fmt.Sprintf("%s, so the write outcome is unknown, and consumer %s is not listed in consumer group %s within the remaining create budget. Nothing is tracked: if the write committed the membership, adopt it into this resource's state with terraform import using the composite id %s (see the import section), or remove it on the server, and apply again.", reason, consumerId, groupId, id),
		)
	}
}

func (r *consumerGroupConsumerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state consumerGroupConsumerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	groupId := state.ConsumerGroupId.ValueString()
	consumerId := state.ConsumerId.ValueString()
	if strings.TrimSpace(groupId) == "" || strings.TrimSpace(consumerId) == "" {
		parsedGroupId, parsedConsumerId, err := consumerGroupConsumerParseId(state.Id.ValueString())
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: parsing id", consumerGroupConsumerTypeName),
				err.Error(),
			)
			return
		}
		groupId, consumerId = parsedGroupId, parsedConsumerId
	}

	opCtx, cancelOp := context.WithTimeout(ctx, consumerGroupConsumerTimeout)
	defer cancelOp()
	deadline, _ := opCtx.Deadline()
	item, err := r.describeConsumerGroupConsumer(opCtx, groupId, consumerId, time.Until(deadline))
	if err != nil {
		if consumerGroupConsumerIsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListConsumerGroupConsumers", consumerGroupConsumerTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, consumerGroupConsumerId(groupId, consumerId), "ListConsumerGroupConsumers", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if item == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	model, diags := consumerGroupConsumerState(groupId, consumerId, item)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *consumerGroupConsumerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var state consumerGroupConsumerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	groupId := state.ConsumerGroupId.ValueString()
	consumerId := state.ConsumerId.ValueString()
	if strings.TrimSpace(groupId) == "" || strings.TrimSpace(consumerId) == "" {
		parsedGroupId, parsedConsumerId, err := consumerGroupConsumerParseId(state.Id.ValueString())
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: parsing id", consumerGroupConsumerTypeName),
				err.Error(),
			)
			return
		}
		groupId, consumerId = parsedGroupId, parsedConsumerId
	}

	opCtx, cancelOp := context.WithTimeout(ctx, consumerGroupConsumerTimeout)
	defer cancelOp()
	deadline, _ := opCtx.Deadline()
	item, err := r.describeConsumerGroupConsumer(opCtx, groupId, consumerId, time.Until(deadline))
	if err != nil {
		if consumerGroupConsumerIsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling ListConsumerGroupConsumers", consumerGroupConsumerTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, consumerGroupConsumerId(groupId, consumerId), "ListConsumerGroupConsumers", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if item == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	model, diags := consumerGroupConsumerState(groupId, consumerId, item)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *consumerGroupConsumerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state consumerGroupConsumerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	groupId := state.ConsumerGroupId.ValueString()
	consumerId := state.ConsumerId.ValueString()
	if strings.TrimSpace(groupId) == "" || strings.TrimSpace(consumerId) == "" {
		parsedGroupId, parsedConsumerId, err := consumerGroupConsumerParseId(state.Id.ValueString())
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: parsing id", consumerGroupConsumerTypeName),
				err.Error(),
			)
			return
		}
		groupId, consumerId = parsedGroupId, parsedConsumerId
	}

	opCtx, cancelOp := context.WithTimeout(ctx, consumerGroupConsumerTimeout)
	defer cancelOp()
	deadline, _ := opCtx.Deadline()

	action := consumerGroupConsumerActionPath(groupId, "/batch-remove")
	body := map[string]interface{}{
		"consumerIds": []string{consumerId},
	}
	// BatchRemoveConsumerGroupConsumers answers a consumer that is not a member
	// with skippedConsumerIds instead of an error, so the call is idempotent.
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), consumerGroupConsumerWritePolicy, func() (map[string]interface{}, error) {
		if ctxErr := opCtx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return r.Meta().RoaPost("APIG", "2024-03-27", action, map[string]*string{}, nil, body, false)
	})
	logs.AddDebug(action, response, body)
	if err == nil {
		err = consumerGroupConsumerResponseError(response, action)
	}
	if err != nil {
		if consumerGroupConsumerIsNotFound(err) {
			// The consumer group is already gone: the membership is gone with it.
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling BatchRemoveConsumerGroupConsumers", consumerGroupConsumerTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, consumerGroupConsumerId(groupId, consumerId), action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	outcome, outcomeErr := consumerGroupConsumerBatchOutcome(response, groupId, consumerId, "BatchRemoveConsumerGroupConsumers")
	if outcomeErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling BatchRemoveConsumerGroupConsumers", consumerGroupConsumerTypeName),
			outcomeErr.Error(),
		)
		return
	}
	if outcome.confirmed() {
		return
	}
	// The answer named the consumer in neither list, so it proves nothing about
	// the removal: confirm through the listing before reporting success. An
	// unconfirmed removal fails the destroy and keeps the state so it can be
	// retried instead of silently dropping a live membership.
	item, confirmErr := r.describeConsumerGroupConsumer(opCtx, groupId, consumerId, time.Until(deadline))
	if confirmErr != nil {
		if consumerGroupConsumerIsNotFound(confirmErr) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: confirming the removal: calling ListConsumerGroupConsumers", consumerGroupConsumerTypeName),
			fmt.Sprintf("BatchRemoveConsumerGroupConsumers named consumer %s in neither successConsumerIds nor skippedConsumerIds, so the removal is not proven, and the confirming ListConsumerGroupConsumers call failed: %s; the resource stays in state so the destroy can be retried", consumerId, confirmErr.Error()),
		)
		return
	}
	if item != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: confirming the removal: calling ListConsumerGroupConsumers", consumerGroupConsumerTypeName),
			fmt.Sprintf("BatchRemoveConsumerGroupConsumers named consumer %s in neither successConsumerIds nor skippedConsumerIds, and consumer %s is still listed in consumer group %s, so the membership was not removed; the resource stays in state so the destroy can be retried", consumerId, consumerId, groupId),
		)
		return
	}
}

func (r *consumerGroupConsumerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	groupId, consumerId, err := consumerGroupConsumerParseId(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s", consumerGroupConsumerTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(consumerGroupConsumerId(groupId, consumerId)))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("consumer_group_id"), types.StringValue(groupId))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("consumer_id"), types.StringValue(consumerId))...)
}

// describeConsumerGroupConsumer walks ListConsumerGroupConsumers and returns
// the listed entry of the target consumer, or nil when the completed listing
// does not hold it. The walk ends on the completeness signals the contract
// echoes in data — totalSize and the honored pageSize — so a server that caps
// the page size below the requested one cannot truncate the listing; a stuck
// pagination or a listing that stays full past the scan limit fails the lookup
// so an unreadable listing is never reported as an absent membership. When the
// reported totalSize shrinks while the pages are walked, the page boundaries
// may have shifted under the scan, so a completed miss is re-scanned once
// before the membership is reported absent.
func (r *consumerGroupConsumerResource) describeConsumerGroupConsumer(ctx context.Context, groupId, consumerId string, budget time.Duration) (map[string]interface{}, error) {
	item, totalSizeDropped, err := r.scanConsumerGroupConsumers(ctx, groupId, consumerId, budget)
	if err != nil || item != nil || !totalSizeDropped {
		return item, err
	}
	item, rescanDropped, err := r.scanConsumerGroupConsumers(ctx, groupId, consumerId, budget)
	if err != nil || item != nil || !rescanDropped {
		return item, err
	}
	return nil, fmt.Errorf("the consumers of consumer group %s shrank during both complete pagination scans (totalSize dropped again on the rescan) and consumer %s was not listed, so the membership cannot be confirmed while the listing is changing", groupId, consumerId)
}

func (r *consumerGroupConsumerResource) scanConsumerGroupConsumers(ctx context.Context, groupId, consumerId string, budget time.Duration) (map[string]interface{}, bool, error) {
	action := consumerGroupConsumerActionPath(groupId, "")
	seen := make(map[string]bool)
	maxTotalSize := 0
	totalSizeDropped := false
	for pageNumber := 1; ; pageNumber++ {
		if pageNumber > consumerGroupConsumerScanLimitPages {
			return nil, totalSizeDropped, fmt.Errorf("the consumers of consumer group %s span more than %d pages of %d consumers (page %d was still full), which is beyond the scan limit, so the membership of %s cannot be confirmed",
				groupId, consumerGroupConsumerScanLimitPages, helper.PageSizeLarge, pageNumber, consumerId)
		}
		callBudget := budget
		if deadline, ok := ctx.Deadline(); ok {
			if remaining := time.Until(deadline); remaining < callBudget {
				callBudget = remaining
			}
		}
		if callBudget <= 0 {
			return nil, totalSizeDropped, context.DeadlineExceeded
		}
		query := map[string]*string{
			"pageNumber": helper.StringPointer(strconv.Itoa(pageNumber)),
			"pageSize":   helper.StringPointer(strconv.Itoa(helper.PageSizeLarge)),
		}
		response, err := helper.RetryWithPolicy(ctx, callBudget, consumerGroupConsumerReadPolicy, func() (map[string]interface{}, error) {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return r.Meta().RoaGetNoRetry("APIG", "2024-03-27", action, query, nil, nil)
		})
		logs.AddDebug(action, response, query)
		if err != nil {
			return nil, totalSizeDropped, err
		}
		if responseErr := consumerGroupConsumerResponseError(response, action); responseErr != nil {
			return nil, totalSizeDropped, responseErr
		}
		page, err := consumerGroupConsumerPageItems(response, groupId)
		if err != nil {
			return nil, totalSizeDropped, err
		}
		fresh := 0
		for index, raw := range page {
			object, ok := raw.(map[string]interface{})
			if !ok {
				return nil, totalSizeDropped, fmt.Errorf("data.items entry %d of the consumers of consumer group %s is not an object (%T), so the listing contract is broken", index, groupId, raw)
			}
			entryId := fmt.Sprint(object["consumerId"])
			if entryId == "" || entryId == "<nil>" {
				return nil, totalSizeDropped, fmt.Errorf("data.items entry %d of the consumers of consumer group %s carries no usable consumerId (got %v), so the listing contract is broken", index, groupId, object["consumerId"])
			}
			if seen[entryId] {
				continue
			}
			seen[entryId] = true
			fresh++
			if entryId == consumerId {
				return object, totalSizeDropped, nil
			}
		}
		totalSize, echoedPageSize := consumerPageSignal(response)
		var dropped bool
		maxTotalSize, dropped = consumerGroupConsumerTrackTotalSize(maxTotalSize, totalSize)
		totalSizeDropped = totalSizeDropped || dropped
		advance, advanceErr := consumerGroupConsumerWalkContinue(len(page), totalSize, echoedPageSize, len(seen), pageNumber)
		if advanceErr != nil {
			return nil, totalSizeDropped, advanceErr
		}
		if !advance {
			break
		}
		if fresh == 0 {
			return nil, totalSizeDropped, fmt.Errorf("the server pagination for the consumers of consumer group %s is not advancing: page %d is full yet holds no consumer the scan has not already seen, so the membership of %s cannot be confirmed", groupId, pageNumber, consumerId)
		}
	}
	return nil, totalSizeDropped, nil
}

// consumerGroupConsumerTrackTotalSize tracks the largest totalSize the scan
// has seen and reports whether the current page's totalSize shrank below it —
// the signal that members were removed while the pages were walked so the page
// boundaries may have shifted and a completed miss deserves one rescan.
func consumerGroupConsumerTrackTotalSize(maxTotalSize, totalSize int) (int, bool) {
	if totalSize <= 0 {
		return maxTotalSize, false
	}
	if maxTotalSize > 0 && totalSize < maxTotalSize {
		return maxTotalSize, true
	}
	if totalSize > maxTotalSize {
		return totalSize, false
	}
	return maxTotalSize, false
}

// consumerGroupConsumerWalkContinue decides whether the listing walk requests
// the next page: reaching totalSize ends the walk, an empty page while the
// count still has room left fails it, the echoed pageSize tells whether a page
// was short for the size the server really used, and only a response that
// echoes neither signal falls back to the requested page size.
func consumerGroupConsumerWalkContinue(pageItems, totalSize, echoedPageSize, seen, pageNumber int) (bool, error) {
	if totalSize > 0 {
		if seen >= totalSize {
			return false, nil
		}
		if pageItems == 0 {
			return false, fmt.Errorf("the server reports %d consumers for the query but page %d returned no items, so the listing cannot be completed and the membership cannot be confirmed", totalSize, pageNumber)
		}
		return true, nil
	}
	if echoedPageSize > 0 {
		return pageItems >= echoedPageSize, nil
	}
	return pageItems >= helper.PageSizeLarge, nil
}

// consumerGroupConsumerBatchResult reports how a BatchAddConsumerGroupConsumers
// or BatchRemoveConsumerGroupConsumers response classified the target consumer.
type consumerGroupConsumerBatchResult struct {
	succeeded bool
	skipped   bool
}

// confirmed reports whether the response itself named the target consumer in
// successConsumerIds or skippedConsumerIds.
func (r consumerGroupConsumerBatchResult) confirmed() bool {
	return r.succeeded || r.skipped
}

// consumerGroupConsumerBatchOutcome interprets a BatchAddConsumerGroupConsumers
// or BatchRemoveConsumerGroupConsumers response for one consumer: an entry in
// failedConsumerIds fails the call. The target must be explicitly named in
// successConsumerIds or skippedConsumerIds to be confirmed — the service omits
// the lists that hold no ids, so an empty or data-less answer confirms nothing
// and the caller reads the listing back instead of treating it as a success.
func consumerGroupConsumerBatchOutcome(response map[string]interface{}, groupId, consumerId, action string) (consumerGroupConsumerBatchResult, error) {
	var result consumerGroupConsumerBatchResult
	if failed := consumerGroupConsumerBatchIds(response, "failedConsumerIds"); len(failed) > 0 {
		return result, fmt.Errorf("%s reported failedConsumerIds %v, so consumer %s did not reach the requested membership state of consumer group %s", action, failed, consumerId, groupId)
	}
	result.succeeded = consumerGroupConsumerBatchIdsContain(response, "successConsumerIds", consumerId)
	result.skipped = consumerGroupConsumerBatchIdsContain(response, "skippedConsumerIds", consumerId)
	return result, nil
}

// consumerGroupConsumerBatchIds collects one of the consumer id lists from a
// BatchAddConsumerGroupConsumers or BatchRemoveConsumerGroupConsumers response.
// A missing or null list counts as empty: the service omits the lists that hold
// no ids.
func consumerGroupConsumerBatchIds(response map[string]interface{}, field string) []string {
	data, ok := response["data"].(map[string]interface{})
	if !ok {
		return nil
	}
	raw := convert.ConvertToInterfaceArray(data[field])
	ids := make([]string, 0, len(raw))
	for _, item := range raw {
		if value, ok := item.(string); ok && value != "" {
			ids = append(ids, value)
		}
	}
	return ids
}

func consumerGroupConsumerBatchIdsContain(response map[string]interface{}, field, consumerId string) bool {
	for _, id := range consumerGroupConsumerBatchIds(response, field) {
		if id == consumerId {
			return true
		}
	}
	return false
}

func consumerGroupConsumerId(groupId, consumerId string) string {
	return fmt.Sprintf("%s:%s", groupId, consumerId)
}

func consumerGroupConsumerActionPath(groupId, suffix string) string {
	return fmt.Sprintf("/v1/consumer-groups/%s/consumers%s", url.PathEscape(groupId), suffix)
}

func consumerGroupConsumerParseId(id string) (string, string, error) {
	parts := strings.Split(id, ":")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid %s id %q, expected format <consumer_group_id>:<consumer_id> with a single ':' separator", consumerGroupConsumerTypeName, id)
	}
	for _, part := range parts {
		if err := consumerGroupConsumerIdentifierError(part); err != nil {
			return "", "", fmt.Errorf("invalid %s id %q: %s", consumerGroupConsumerTypeName, id, err.Error())
		}
	}
	if consumerGroupConsumerId(parts[0], parts[1]) != id {
		return "", "", fmt.Errorf("invalid %s id %q: the composite id does not round-trip", consumerGroupConsumerTypeName, id)
	}
	return parts[0], parts[1], nil
}

// consumerGroupConsumerIsNotFound reports whether err carries a verdict that
// the consumer group no longer exists: the exact NotFound.ConsumerGroupNotFound
// or DatabaseError.RecordNotFound business code, or a typed tea SDK 404 whose
// code is empty or the literal "404". An explicit non-404 HTTP 4xx/5xx is
// never an absence verdict — errs.IsTypedNotFound also accepts Code "404" on
// any status — so the status is excluded before the business code is read, and
// DatabaseError.RecordNotFound is limited to the confirmed 404 or body-level
// 2xx/status-less envelopes. The ComplexError chain is walked manually because
// ComplexError does not implement Unwrap.
func consumerGroupConsumerIsNotFound(err error) bool {
	for err != nil {
		var sdkErr *tea.SDKError
		if stderrors.As(err, &sdkErr) {
			code := tea.StringValue(sdkErr.Code)
			status := tea.IntValue(sdkErr.StatusCode)
			if status >= 400 && status < 600 && status != 404 {
				return false
			}
			switch code {
			case consumerGroupConsumerNotFoundCode:
				return true
			case consumerGroupConsumerRecordNotFoundCode:
				return status == 404 || status == 0 || (status >= 200 && status < 300)
			}
			if code == "" {
				return status == 404
			}
			if code == "404" {
				return status == 404 || status == 0 || (status >= 200 && status < 300)
			}
			return false
		}
		e, ok := err.(*errs.ComplexError)
		if !ok {
			return false
		}
		err = e.Cause
	}
	return false
}

// consumerGroupConsumerResponseCode reads the business code of an ROA response
// body. The code key is lower-case in the ROA envelope and upper-case in legacy
// envelopes.
func consumerGroupConsumerResponseCode(response map[string]interface{}) string {
	value, ok := response["code"]
	if !ok {
		value, ok = response["Code"]
	}
	if !ok || value == nil {
		return ""
	}
	switch code := value.(type) {
	case string:
		return code
	case json.Number:
		return code.String()
	case float64:
		if code == math.Trunc(code) {
			return strconv.FormatInt(int64(code), 10)
		}
	case int:
		return strconv.Itoa(code)
	case int64:
		return strconv.FormatInt(code, 10)
	}
	return fmt.Sprint(value)
}

func consumerGroupConsumerIsSuccessCode(code string) bool {
	switch strings.ToLower(code) {
	case "ok", "success", "200", "0":
		return true
	}
	return false
}

// consumerGroupConsumerResponseError turns a response body whose business code
// is not a success code into the SDK error the client's formatError would build
// — the client synthesizes it only when the body also carries a message, so a
// body-level failure without a message would otherwise pass as a successful
// call and be mistaken for an honest answer. A body with no business code at
// all is a contract drift of the same severity, so both fail the call and the
// caller keeps the state instead of reading absence into it.
func consumerGroupConsumerResponseError(response map[string]interface{}, action string) error {
	code := consumerGroupConsumerResponseCode(response)
	if consumerGroupConsumerIsSuccessCode(code) {
		return nil
	}
	message, _ := response["message"].(string)
	if message == "" {
		message, _ = response["Message"].(string)
	}
	if code == "" {
		return fmt.Errorf("the %s response carries no business code (message %q), so a successful answer cannot be verified", action, message)
	}
	return &tea.SDKError{
		StatusCode: tea.Int(200),
		Code:       tea.String(code),
		Message:    tea.String(message),
	}
}

// consumerGroupConsumerPageItems extracts one page of items from a
// ListConsumerGroupConsumers response for the resource lookup. Unlike the
// lenient shared consumerPageItems the consumer data sources rely on, a success
// response that carries no data envelope or no data.items (missing or null) is
// a contract drift rather than an empty page: treating it as a short page would
// end the walk and report the membership absent. Only an explicit empty list
// proves the page is honestly empty.
func consumerGroupConsumerPageItems(response map[string]interface{}, groupId string) ([]interface{}, error) {
	data, ok := response["data"].(map[string]interface{})
	if !ok {
		if response["data"] == nil {
			return nil, fmt.Errorf("the ListConsumerGroupConsumers response for consumer group %s carries no data envelope (data is missing or null), so the page cannot be inspected and the membership cannot be confirmed", groupId)
		}
		return nil, fmt.Errorf("data has unexpected type %T", response["data"])
	}
	raw, present := data["items"]
	if !present || raw == nil {
		return nil, fmt.Errorf("the ListConsumerGroupConsumers response for consumer group %s carries no data.items (the key is missing or null), so only an explicit empty list would prove the page is honestly empty and the membership cannot be confirmed", groupId)
	}
	items, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("data.items has unexpected type %T", raw)
	}
	return items, nil
}

// consumerGroupConsumerWriteOutcomeUnknown reports whether a terminal
// BatchAddConsumerGroupConsumers error leaves the write outcome unknown — the
// server may have committed the membership while the response was lost — given
// whether the failed attempt dispatched its request. It reuses the APIG write
// outcome classifier so a lost response (EOF, timeout, 5xx) is separated from
// a definite rejection (4xx, pre-send failure) exactly as the sibling
// authorization rule resource does.
func consumerGroupConsumerWriteOutcomeUnknown(err error, requestAttempted bool) bool {
	return consumerAuthorizationRuleIsWriteOutcomeUnknown(err, requestAttempted)
}

var consumerGroupConsumerWritePolicy = helper.DefaultWritePolicy()

var consumerGroupConsumerReadPolicy = helper.DefaultReadPolicy()

func consumerGroupConsumerState(groupId, consumerId string, object map[string]interface{}) (consumerGroupConsumerResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	model := consumerGroupConsumerResourceModel{
		Id:              types.StringValue(consumerGroupConsumerId(groupId, consumerId)),
		ConsumerGroupId: types.StringValue(groupId),
		ConsumerId:      types.StringValue(consumerId),
		Name:            consumerGroupConsumerString(object["name"]),
		Description:     consumerGroupConsumerString(object["description"]),
		DeployStatus:    consumerGroupConsumerString(object["deployStatus"]),
	}
	if enable, ok := object["enable"].(bool); ok {
		model.Enable = types.BoolValue(enable)
	} else {
		model.Enable = types.BoolNull()
	}
	joinTimestamp, d := consumerGroupConsumerInt64(object["joinTimestamp"], "joinTimestamp")
	diags = append(diags, d...)
	model.JoinTimestamp = joinTimestamp
	return model, diags
}

func consumerGroupConsumerString(raw interface{}) types.String {
	if value, ok := raw.(string); ok && value != "" {
		return types.StringValue(value)
	}
	return types.StringNull()
}

// consumerGroupConsumerInt64 accepts the json.Number encoding used by the ROA
// client and the float64 encoding of a plain JSON decode.
func consumerGroupConsumerInt64(raw interface{}, field string) (types.Int64, diag.Diagnostics) {
	switch value := raw.(type) {
	case nil:
		return types.Int64Null(), nil
	case json.Number:
		parsed, err := strconv.ParseInt(value.String(), 10, 64)
		if err != nil {
			return types.Int64Null(), append(diag.Diagnostics{}, consumerGroupConsumerErrorDiagf("%s is not a valid int64: %v", field, raw))
		}
		return types.Int64Value(parsed), nil
	case float64:
		return types.Int64Value(int64(value)), nil
	default:
		return types.Int64Null(), append(diag.Diagnostics{}, consumerGroupConsumerErrorDiagf("%s has unexpected type %T", field, raw))
	}
}

func consumerGroupConsumerErrorDiagf(format string, args ...interface{}) diag.Diagnostic {
	return diag.NewErrorDiagnostic(
		fmt.Sprintf("Reading %s response", consumerGroupConsumerTypeName),
		fmt.Sprintf(format, args...),
	)
}
