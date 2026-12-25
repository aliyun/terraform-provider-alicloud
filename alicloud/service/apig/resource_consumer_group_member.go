package apig

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	consumerGroupMemberAPIVersion = "2024-03-27"
	// All three operations are synchronous. Bound retries and pagination together.
	consumerGroupMemberTimeout = 5 * time.Minute
)

var (
	_ resource.Resource                = (*consumerGroupMemberResource)(nil)
	_ resource.ResourceWithImportState = (*consumerGroupMemberResource)(nil)
)

func NewConsumerGroupMemberResource() resource.Resource {
	return &consumerGroupMemberResource{}
}

type consumerGroupMemberResource struct {
	fwadapt.ResourceBase
}

type consumerGroupMemberModel struct {
	Id              types.String `tfsdk:"id"`
	ConsumerGroupId types.String `tfsdk:"consumer_group_id"`
	ConsumerId      types.String `tfsdk:"consumer_id"`
}

func (r *consumerGroupMemberResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "alicloud_apig_consumer_group_member"
}

func (r *consumerGroupMemberResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a single consumer membership in an APIG consumer group.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, Description: "The consumer group ID and consumer ID separated by a slash."},
			"consumer_group_id": schema.StringAttribute{
				Required: true, Description: "The ID of the existing consumer group.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"consumer_id": schema.StringAttribute{
				Required: true, Description: "The ID of the existing consumer.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *consumerGroupMemberResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan consumerGroupMemberModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := plan.ConsumerGroupId.ValueString() + "/" + plan.ConsumerId.ValueString()
	ctx, cancel := context.WithTimeout(ctx, consumerGroupMemberTimeout)
	defer cancel()
	accepted, err := changeConsumerGroupMember(ctx, r.Meta(), id, true)
	if accepted {
		// Preserve the acknowledged identity if the subsequent read fails.
		plan.Id = types.StringValue(id)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
	if err != nil {
		resp.Diagnostics.AddError("Adding `alicloud_apig_consumer_group_member`", err.Error())
	}
}

func (r *consumerGroupMemberResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state consumerGroupMemberModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	group, consumer, ok := splitConsumerGroupMemberID(state.Id.ValueString())
	if !ok {
		resp.Diagnostics.AddError("Invalid `alicloud_apig_consumer_group_member` ID", "Expected `consumer_group_id/consumer_id`.")
		return
	}
	ctx, cancel := context.WithTimeout(ctx, consumerGroupMemberTimeout)
	defer cancel()
	present, err := consumerGroupMemberExists(ctx, r.Meta(), group, consumer)
	if err != nil {
		resp.Diagnostics.AddError("Reading `alicloud_apig_consumer_group_member`", err.Error())
		return
	}
	if !present {
		resp.State.RemoveResource(ctx)
		return
	}
	state.ConsumerGroupId = types.StringValue(group)
	state.ConsumerId = types.StringValue(consumer)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *consumerGroupMemberResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Unexpected `alicloud_apig_consumer_group_member` update", "Changing `consumer_group_id` or `consumer_id` requires replacement.")
}

func (r *consumerGroupMemberResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state consumerGroupMemberModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, consumerGroupMemberTimeout)
	defer cancel()
	if _, err := changeConsumerGroupMember(ctx, r.Meta(), state.Id.ValueString(), false); err != nil {
		resp.Diagnostics.AddError("Removing `alicloud_apig_consumer_group_member`", err.Error())
	}
}

func (r *consumerGroupMemberResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	group, consumer, ok := splitConsumerGroupMemberID(req.ID)
	if !ok {
		resp.Diagnostics.AddError("Invalid `alicloud_apig_consumer_group_member` ID", "Expected `consumer_group_id/consumer_id`.")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &consumerGroupMemberModel{
		Id:              types.StringValue(req.ID),
		ConsumerGroupId: types.StringValue(group),
		ConsumerId:      types.StringValue(consumer),
	})...)
}

func splitConsumerGroupMemberID(id string) (string, string, bool) {
	group, consumer, ok := strings.Cut(id, "/")
	return group, consumer, ok && consumerGroupMemberLabel.MatchString(group) && consumerGroupMemberLabel.MatchString(consumer)
}

// ROA error responses can carry the service envelope in SDKError.Data.
// Never include the raw envelope or a consumer credential in diagnostics.
func consumerGroupMemberResponse(response map[string]interface{}, err error) (map[string]interface{}, error) {
	var remote *tea.SDKError
	if errors.As(err, &remote) {
		if response == nil {
			_ = json.Unmarshal([]byte(tea.StringValue(remote.Data)), &response)
		}
		// ROA may stringify an absent Code as "<nil>" before looking at code.
		if code := tea.StringValue(remote.Code); code == "" || code == "<nil>" {
			if value, ok := response["code"].(string); ok && consumerGroupMemberLabel.MatchString(value) {
				remote.Code = tea.String(value)
			}
		}
		// RetryWithPolicy logs the last error on exhaustion. Keep the typed
		// status and code for classification without logging the raw envelope.
		remote.SetErrMsg("APIG consumer group membership" + consumerGroupMemberErrorDetail(err))
	}
	return response, err
}

func consumerGroupAbsent(response map[string]interface{}, err error, group string) bool {
	var apiError *tea.SDKError
	if !errors.As(err, &apiError) || len(response) == 0 {
		return false
	}
	groupNotFound := tea.StringValue(apiError.Code)
	// Some ROA responses only contain a lower-case code in the error data.
	if code, ok := response["code"].(string); ok && code != "" {
		groupNotFound = code
	}

	switch groupNotFound {
	case "ResourceNotFound.ConsumerGroup", "NotFound.ConsumerGroupNotFound":
	default:
		return false
	}
	status := tea.IntValue(apiError.StatusCode)
	if status != http.StatusNotFound {
		return false
	}

	// This list has no consumer selector. Only an explicit, consistent parent
	// outcome can prove absence when the list itself is unavailable.
	for _, key := range []string{"Code", "code"} {
		if code, present := response[key]; present && code != groupNotFound {
			return false
		}
	}
	for _, key := range []string{"Success", "success"} {
		if flag, present := response[key]; present && flag != false && flag != "false" {
			return false
		}
	}
	if raw := response["data"]; raw != nil {
		data, ok := raw.(map[string]interface{})
		if !ok || !consumerGroupEchoMatches(data, group) {
			return false
		}
	}
	return consumerGroupEchoMatches(response, group)
}

func consumerGroupMembersPath(group string) string {
	return "/v1/consumer-groups/" + url.PathEscape(group) + "/consumers"
}

func consumerGroupEchoMatches(record map[string]interface{}, group string) bool {
	parent, present := record["consumerGroupId"]
	return !present || parent == group
}

// changeConsumerGroupMember sends exactly one ID. It reports whether an add
// was acknowledged, independently of whether a subsequent read succeeded.
func changeConsumerGroupMember(ctx context.Context, client *tfclient.AliyunClient, identity string, add bool) (bool, error) {
	action := "batch-remove"
	if add {
		action = "batch-add"
	}
	group, consumer, ok := splitConsumerGroupMemberID(identity)
	if !ok {
		return false, fmt.Errorf("membership requires a valid `consumer_group_id/consumer_id` identity")
	}

	body := map[string]interface{}{"consumerIds": []string{consumer}}
	path := consumerGroupMembersPath(group) + "/" + action
	// Both actions skip a member already in the requested state. A later
	// rejection cannot rule out a committed write on an earlier attempt.
	var uncertain atomic.Bool
	response, err := helper.RetryWithPolicy(ctx, consumerGroupMemberTimeout, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		result, err := consumerGroupMemberResponse(client.RoaWithContext(ctx, http.MethodPost, "APIG", consumerGroupMemberAPIVersion, path, nil, nil, body))
		if err != nil && consumerGroupMemberOutcomeUnknown(err) {
			uncertain.Store(true)
		}
		return result, err
	})
	if err == nil {
		// A retry can fail at the item level even with an HTTP 200 response.
		err = checkConsumerGroupMemberReceipt(response, group, consumer)
		if err != nil && !uncertain.Load() {
			return false, fmt.Errorf("membership `%s` `%s`: %w", action, identity, err)
		}
	} else if !add && consumerGroupAbsent(response, err, group) {
		return false, nil
	}
	if err != nil {
		detail := consumerGroupMemberErrorDetail(err)
		if ctx.Err() == nil && !uncertain.Load() {
			return false, fmt.Errorf("membership `%s` `%s` rejected%s", action, identity, detail)
		}
		if ctx.Err() == nil {
			present, readErr := consumerGroupMemberExists(ctx, client, group, consumer)
			if readErr != nil {
				return false, fmt.Errorf("membership `%s` `%s` outcome unknown%s; reconcile before retry: %w", action, identity, detail, readErr)
			}
			if present == add {
				return add, nil
			}
		}
		return false, fmt.Errorf("membership `%s` `%s` outcome unknown%s; verify the group membership before retry", action, identity, detail)
	}

	present, err := consumerGroupMemberExists(ctx, client, group, consumer)
	if err != nil {
		return add, fmt.Errorf("accepted membership `%s` for `%s` could not be verified; refresh before retry: %w", action, identity, err)
	}
	if add && !present {
		return add, fmt.Errorf("accepted membership `%s` is not yet visible; refresh before retry", identity)
	}
	if !add && present {
		return false, fmt.Errorf("membership `%s` is still present after accepted removal; refresh before retry", identity)
	}
	return add, nil
}

var consumerGroupMemberLabel = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

func consumerGroupMemberOutcomeUnknown(err error) bool {
	var apiError *tea.SDKError
	if errors.As(err, &apiError) {
		status := tea.IntValue(apiError.StatusCode)
		// ROA also maps a service error in a 200 envelope to SDKError.
		return status == http.StatusRequestTimeout || status >= 500 ||
			(status == http.StatusOK && tea.StringValue(apiError.Code) == "InternalError")
	}
	var transport *tfclient.RoaTransportError
	var decode *tfclient.RoaResponseDecodeError
	var network *url.Error
	return errors.As(err, &transport) || errors.As(err, &decode) || errors.As(err, &network) ||
		errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
}

func consumerGroupMemberErrorDetail(err error) string {
	var apiError *tea.SDKError
	if !errors.As(err, &apiError) {
		return ""
	}
	detail := fmt.Sprintf(" (HTTP `%d`", tea.IntValue(apiError.StatusCode))
	if code := tea.StringValue(apiError.Code); consumerGroupMemberLabel.MatchString(code) {
		detail += ", code `" + code + "`"
	}
	var metadata struct {
		RequestID string `json:"requestId"`
	}
	_ = json.Unmarshal([]byte(tea.StringValue(apiError.Data)), &metadata)
	if consumerGroupMemberLabel.MatchString(metadata.RequestID) {
		detail += ", request ID `" + metadata.RequestID + "`"
	}
	return detail + ")"
}

func consumerGroupMemberNegativeStatus(response map[string]interface{}) bool {
	for _, key := range []string{"code", "Code"} {
		if value, present := response[key]; present {
			switch strings.ToLower(fmt.Sprint(value)) {
			case "", "ok", "success", "0", "200":
			default:
				return true
			}
		}
	}
	for _, key := range []string{"success", "Success"} {
		if value, present := response[key]; present && fmt.Sprint(value) != "true" {
			return true
		}
	}
	return false
}

func checkConsumerGroupMemberReceipt(response map[string]interface{}, group, consumer string) error {
	if consumerGroupMemberNegativeStatus(response) {
		return fmt.Errorf("untrusted batch response status; reconcile before retry")
	}

	data, ok := response["data"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("batch response lacks `data`; reconcile before retry")
	}
	if !consumerGroupEchoMatches(response, group) || !consumerGroupEchoMatches(data, group) {
		return fmt.Errorf("batch response returned a mismatched consumer group; reconcile before retry")
	}
	outcome := ""
	for _, key := range []string{"successConsumerIds", "skippedConsumerIds", "failedConsumerIds"} {
		value, present := data[key]
		if !present {
			continue
		}
		ids, valid := value.([]interface{})
		if !valid || len(ids) > 1 || len(ids) == 1 && (ids[0] != consumer || outcome != "") {
			return fmt.Errorf("untrusted batch result for the requested consumer; reconcile before retry")
		}
		if len(ids) == 1 {
			outcome = key
		}
	}
	switch outcome {
	case "successConsumerIds", "skippedConsumerIds":
		return nil
	case "failedConsumerIds":
		return fmt.Errorf("batch rejected the requested consumer")
	default:
		return fmt.Errorf("batch response does not confirm the requested consumer; reconcile before retry")
	}
}

func consumerGroupMemberExists(ctx context.Context, client *tfclient.AliyunClient, group, consumer string) (bool, error) {
	seen := map[string]bool{}
	expectedTotal := 0
	path := consumerGroupMembersPath(group)
	for page := 1; page <= 10000; page++ {
		query := map[string]*string{"pageNumber": tea.String(strconv.Itoa(page)), "pageSize": tea.String("100")}
		response, err := helper.RetryWithPolicy(ctx, consumerGroupMemberTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return consumerGroupMemberResponse(client.RoaWithContext(ctx, http.MethodGet, "APIG", consumerGroupMemberAPIVersion, path, query, nil, nil))
		})
		if err != nil {
			if page == 1 && consumerGroupAbsent(response, err, group) {
				return false, nil
			}
			detail := consumerGroupMemberErrorDetail(err)
			return false, fmt.Errorf("membership list page `%d` could not be read%s", page, detail)
		}
		if consumerGroupMemberNegativeStatus(response) {
			return false, fmt.Errorf("untrusted membership list response status at page `%d`", page)
		}
		data, _ := response["data"].(map[string]interface{})
		items, ok := data["items"].([]interface{})
		total, err := strconv.Atoi(fmt.Sprint(data["totalSize"]))
		if !ok || err != nil || total < 0 || fmt.Sprint(data["pageNumber"]) != strconv.Itoa(page) {
			return false, fmt.Errorf("invalid membership list page `%d`", page)
		}
		if page == 1 {
			expectedTotal = total
		}
		if total != expectedTotal || len(seen)+len(items) > expectedTotal || len(items) == 0 && len(seen) < expectedTotal {
			return false, fmt.Errorf("inconsistent membership list pagination at page `%d`", page)
		}
		if !consumerGroupEchoMatches(response, group) || !consumerGroupEchoMatches(data, group) {
			return false, fmt.Errorf("membership list returned a mismatched consumer group at page `%d`", page)
		}
		for _, raw := range items {
			item, _ := raw.(map[string]interface{})
			id, _ := item["consumerId"].(string)
			if id == "" || seen[id] {
				return false, fmt.Errorf("membership list returned a missing or duplicate `consumerId` at page `%d`", page)
			}
			if !consumerGroupEchoMatches(item, group) {
				return false, fmt.Errorf("membership list returned a mismatched consumer group at page `%d`", page)
			}
			seen[id] = true
		}
		if len(seen) == expectedTotal {
			return seen[consumer], nil
		}
	}
	return false, fmt.Errorf("membership list page limit reached")
}
