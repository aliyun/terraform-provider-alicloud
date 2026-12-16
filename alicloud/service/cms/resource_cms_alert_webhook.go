package cms

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const alertWebhookTypeName = "alicloud_cms_alert_webhook"

const alertWebhookDefaultTimeout = 5 * time.Minute

var (
	_ resource.Resource                = &alertWebhookResource{}
	_ resource.ResourceWithImportState = &alertWebhookResource{}

	errAlertWebhookNotFound = stderrors.New("the specified Cms alert webhook is not found")
)

func NewAlertWebhookResource() resource.Resource {
	return &alertWebhookResource{}
}

type alertWebhookResource struct {
	fwadapt.ResourceBase
}

type alertWebhookResourceModel struct {
	Id          types.String   `tfsdk:"id"`
	Name        types.String   `tfsdk:"name"`
	Url         types.String   `tfsdk:"url"`
	Workspace   types.String   `tfsdk:"workspace"`
	Method      types.String   `tfsdk:"method"`
	ContentType types.String   `tfsdk:"content_type"`
	Headers     types.Map      `tfsdk:"headers"`
	Lang        types.String   `tfsdk:"lang"`
	Timeouts    timeouts.Value `tfsdk:"timeouts"`
}

func (r *alertWebhookResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = alertWebhookTypeName
}

func (r *alertWebhookResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			// url stays non-Sensitive: Terraform omits sensitive attribute values
			// from generated import configuration, so a Required+Sensitive url would
			// make `terraform plan` fail with "Missing Configuration for Required
			// Attribute" after an import block generates its config. The provider
			// debug logs still redact it via alertWebhookLogValue.
			"url": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"workspace": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
				},
			},
			"method": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString("POST"),
				Validators: []validator.String{
					stringvalidator.OneOf("GET", "POST"),
				},
			},
			"content_type": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString("JSON"),
				Validators: []validator.String{
					stringvalidator.OneOf("JSON", "FORM"),
				},
			},
			"headers": schema.MapAttribute{
				Optional:    true,
				Computed:    true,
				Sensitive:   true,
				ElementType: types.StringType,
			},
			"lang": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.OneOf("zh_CN", "en_US"),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.BlockAll(ctx),
		},
	}
}

func (r *alertWebhookResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan alertWebhookResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, alertWebhookDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	request, err := alertWebhookCreateRequest(plan)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: building CreateAlertWebhook request", alertWebhookTypeName), err.Error())
		return
	}
	action := "/webhook"
	requestStarted := false
	response, err := r.roaCall(ctx, action, request, false, func() (map[string]interface{}, error) {
		requestStarted = true
		return r.Meta().RoaWithContext(ctx, "POST", "Cms", "2024-03-30", action, nil, nil, request)
	})
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateAlertWebhook", alertWebhookTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, alertWebhookTypeName, action, errs.AlibabaCloudSdkGoERROR).Error()+
				alertWebhookUnknownWriteSuffix(ctx, requestStarted, err, fmt.Sprintf(" Check for a webhook named %q before retrying: a request whose response was lost may already have created it.", plan.Name.ValueString())),
		)
		return
	}
	id, _ := response["alertWebhookId"].(string)
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateAlertWebhook", alertWebhookTypeName),
			"CreateAlertWebhook returned an empty alertWebhookId; the webhook was created but cannot be tracked in state.",
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := r.waitAlertWebhook(ctx, id, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: calling ListAlertWebhooks", alertWebhookTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "/webhooks", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	state, err := alertWebhookState(object, plan)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s after create: mapping ListAlertWebhooks response", alertWebhookTypeName), err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *alertWebhookResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state alertWebhookResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, alertWebhookDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	id := state.Id.ValueString()
	object, err := r.describeAlertWebhook(ctx, id)
	if err != nil {
		if stderrors.Is(err, errAlertWebhookNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListAlertWebhooks", alertWebhookTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "/webhooks", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	next, err := alertWebhookState(object, state)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: mapping ListAlertWebhooks response", alertWebhookTypeName), err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, next)...)
}

func (r *alertWebhookResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state, config alertWebhookResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, alertWebhookDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	request, err := alertWebhookUpdateRequest(plan, state, config)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: building UpdateAlertWebhook request", alertWebhookTypeName), err.Error())
		return
	}
	id := state.Id.ValueString()
	action := fmt.Sprintf("/webhook/%s", url.PathEscape(id))
	_, err = r.roaCall(ctx, action, request, true, func() (map[string]interface{}, error) {
		return r.Meta().RoaWithContext(ctx, "PATCH", "Cms", "2024-03-30", action, nil, nil, request)
	})
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateAlertWebhook", alertWebhookTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	object, err := r.waitAlertWebhook(ctx, id, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update: calling ListAlertWebhooks", alertWebhookTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "/webhooks", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	next, err := alertWebhookState(object, plan)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s after update: mapping ListAlertWebhooks response", alertWebhookTypeName), err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, next)...)
}

func (r *alertWebhookResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state alertWebhookResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, alertWebhookDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	id := state.Id.ValueString()
	encoded, err := json.Marshal([]string{id})
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s: encoding webhook ID", alertWebhookTypeName), err.Error())
		return
	}
	action := "/webhooks"
	query := map[string]*string{"webhookIds": helper.StringPointer(string(encoded))}
	var rawErr error
	_, err = r.roaCall(ctx, action, query, true, func() (map[string]interface{}, error) {
		response, callErr := r.Meta().RoaWithContext(ctx, "DELETE", "Cms", "2024-03-30", action, query, nil, nil)
		rawErr = callErr
		return response, callErr
	})
	if err != nil {
		if alertWebhookIsResourceNotFound(rawErr) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteAlertWebhooks", alertWebhookTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	for {
		_, err = r.describeAlertWebhook(ctx, id)
		if stderrors.Is(err, errAlertWebhookNotFound) {
			return
		}
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: confirming absence with ListAlertWebhooks", alertWebhookTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		if err := subscriptionSleep(ctx, 3*time.Second); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: confirming absence with ListAlertWebhooks", alertWebhookTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}
}

func (r *alertWebhookResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *alertWebhookResource) roaCall(ctx context.Context, action string, logPayload interface{}, replay bool, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
	wait := subscriptionBackoff(ctx)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		response, err := call()
		if err == nil {
			logs.AddDebug(action, alertWebhookLogValue(response), alertWebhookLogValue(logPayload))
			return response, nil
		}
		if !(subscriptionRetryable(err) || subscriptionThrottled(err)) || !replay {
			logs.AddDebug(action, alertWebhookLogValue(response), alertWebhookLogValue(logPayload))
			return response, err
		}
		if !wait() {
			// The retry window closed with the last attempt still failing.
			// ctx.Err() alone would bury the last server answer and its
			// RequestId, so the last error rides along for diagnosis; both stay
			// wrapped for errors.Is and errors.As, and callers that classify by
			// context still see the deadline first.
			return nil, fmt.Errorf("%w; the retry window closed after the last attempt failed: %w", ctx.Err(), err)
		}
	}
}

func alertWebhookIsResourceNotFound(err error) bool {
	var sdkErr *tea.SDKError
	if !stderrors.As(err, &sdkErr) {
		return false
	}
	return tea.IntValue(sdkErr.StatusCode) == http.StatusNotFound && tea.StringValue(sdkErr.Code) == "ResourceNotFound"
}

func alertWebhookUnknownWriteSuffix(ctx context.Context, requestStarted bool, err error, detail string) string {
	if !requestStarted || !alertWebhookWriteOutcomeUnknown(ctx, err) {
		return ""
	}
	return " The server-side result of the write is unknown." + detail
}

func alertWebhookWriteOutcomeUnknown(ctx context.Context, err error) bool {
	if ctx.Err() != nil {
		return true
	}
	var sdkErr *tea.SDKError
	if stderrors.As(err, &sdkErr) {
		status := tea.IntValue(sdkErr.StatusCode)
		if status >= http.StatusInternalServerError || (status >= http.StatusMultipleChoices && status < http.StatusBadRequest) {
			return true
		}
		return subscriptionThrottled(err)
	}
	var transportErr *connectivity.RoaTransportError
	var decodeErr *connectivity.RoaResponseDecodeError
	return stderrors.As(err, &transportErr) || stderrors.As(err, &decodeErr)
}

func (r *alertWebhookResource) describeAlertWebhook(ctx context.Context, id string) (map[string]interface{}, error) {
	encoded, err := json.Marshal([]string{id})
	if err != nil {
		return nil, err
	}
	const pageSize = 1
	var found map[string]interface{}
	for pageNumber := 1; ; pageNumber++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		query := map[string]*string{
			"webhookIds": helper.StringPointer(string(encoded)),
			"pageNumber": helper.StringPointer(strconv.Itoa(pageNumber)),
			"pageSize":   helper.StringPointer(strconv.Itoa(pageSize)),
		}
		response, err := r.roaCall(ctx, "/webhooks", query, true, func() (map[string]interface{}, error) {
			return r.Meta().RoaWithContext(ctx, "GET", "Cms", "2024-03-30", "/webhooks", query, nil, nil)
		})
		if err != nil {
			if alertWebhookIsResourceNotFound(err) {
				return nil, errAlertWebhookNotFound
			}
			return nil, err
		}
		raw, exists := response["webhooks"]
		if !exists || raw == nil {
			return nil, fmt.Errorf("ListAlertWebhooks response does not contain a verifiable webhooks array")
		}
		items, ok := raw.([]interface{})
		if !ok {
			return nil, fmt.Errorf("ListAlertWebhooks webhooks has unexpected type %T", raw)
		}
		for _, item := range items {
			object, ok := item.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("ListAlertWebhooks returned an element of type %T", item)
			}
			returnedId, _ := object["webhookId"].(string)
			if returnedId == "" {
				return nil, fmt.Errorf("ListAlertWebhooks returned an element without webhookId")
			}
			if returnedId != id {
				continue
			}
			if found == nil {
				found = object
			}
		}
		total, hasTotal, err := alertWebhookTotal(response["total"])
		if err != nil {
			return nil, err
		}
		if found != nil && (len(items) < pageSize || (hasTotal && int64(pageNumber*pageSize) >= total)) {
			return found, nil
		}
		if len(items) < pageSize || (hasTotal && int64(pageNumber*pageSize) >= total) {
			return nil, errAlertWebhookNotFound
		}
	}
}

func alertWebhookLogValue(value interface{}) interface{} {
	switch typed := value.(type) {
	case map[string]interface{}:
		out := make(map[string]interface{}, len(typed))
		for key, item := range typed {
			if key == "url" || key == "headers" {
				out[key] = "<redacted>"
				continue
			}
			out[key] = alertWebhookLogValue(item)
		}
		return out
	case map[string]*string:
		out := make(map[string]*string, len(typed))
		for key, item := range typed {
			if key == "url" || key == "headers" {
				out[key] = helper.StringPointer("<redacted>")
				continue
			}
			out[key] = item
		}
		return out
	case []interface{}:
		out := make([]interface{}, len(typed))
		for index, item := range typed {
			out[index] = alertWebhookLogValue(item)
		}
		return out
	case string:
		if strings.TrimSpace(typed) == "" {
			return typed
		}
	}
	return connectivity.RedactLogValue(value)
}

func alertWebhookTotal(value interface{}) (int64, bool, error) {
	switch typed := value.(type) {
	case nil:
		return 0, false, nil
	case float64:
		if typed < 0 || typed != float64(int64(typed)) {
			return 0, false, fmt.Errorf("ListAlertWebhooks returned invalid total %v", typed)
		}
		return int64(typed), true, nil
	case json.Number:
		total, err := typed.Int64()
		if err != nil || total < 0 {
			return 0, false, fmt.Errorf("ListAlertWebhooks returned invalid total %q", typed)
		}
		return total, true, nil
	case string:
		total, err := strconv.ParseInt(typed, 10, 64)
		if err != nil || total < 0 {
			return 0, false, fmt.Errorf("ListAlertWebhooks returned invalid total %q", typed)
		}
		return total, true, nil
	default:
		return 0, false, fmt.Errorf("ListAlertWebhooks total has unexpected type %T", value)
	}
}

func (r *alertWebhookResource) waitAlertWebhook(ctx context.Context, id string, request map[string]interface{}) (map[string]interface{}, error) {
	for {
		object, err := r.describeAlertWebhook(ctx, id)
		if err == nil && alertWebhookRequestVisible(object, request) {
			return object, nil
		}
		if err != nil && !stderrors.Is(err, errAlertWebhookNotFound) {
			return nil, err
		}
		if err := subscriptionSleep(ctx, 3*time.Second); err != nil {
			return nil, err
		}
	}
}

func alertWebhookCreateRequest(plan alertWebhookResourceModel) (map[string]interface{}, error) {
	request := map[string]interface{}{
		"name":        plan.Name.ValueString(),
		"url":         plan.Url.ValueString(),
		"method":      plan.Method.ValueString(),
		"contentType": plan.ContentType.ValueString(),
	}
	if !plan.Workspace.IsNull() && !plan.Workspace.IsUnknown() {
		request["workspace"] = plan.Workspace.ValueString()
	}
	if !plan.Lang.IsNull() && !plan.Lang.IsUnknown() {
		request["lang"] = plan.Lang.ValueString()
	}
	if !plan.Headers.IsNull() && !plan.Headers.IsUnknown() {
		headers, err := alertWebhookExpandHeaders(plan.Headers)
		if err != nil {
			return nil, err
		}
		request["headers"] = headers
	}
	return request, nil
}

func alertWebhookUpdateRequest(plan, state, config alertWebhookResourceModel) (map[string]interface{}, error) {
	request, err := alertWebhookCreateRequest(plan)
	if err != nil {
		return nil, err
	}
	delete(request, "workspace")
	if config.Lang.IsNull() {
		delete(request, "lang")
	}
	if config.Headers.IsNull() {
		delete(request, "headers")
	}
	return request, nil
}

func alertWebhookExpandHeaders(value types.Map) (map[string]interface{}, error) {
	headers := make(map[string]interface{}, len(value.Elements()))
	for key, item := range value.Elements() {
		stringValue, ok := item.(types.String)
		if !ok || stringValue.IsNull() || stringValue.IsUnknown() {
			return nil, fmt.Errorf("header %q must be a known, non-null string", key)
		}
		headers[key] = stringValue.ValueString()
	}
	return headers, nil
}

func alertWebhookState(object map[string]interface{}, prior alertWebhookResourceModel) (alertWebhookResourceModel, error) {
	state := alertWebhookResourceModel{Timeouts: prior.Timeouts}
	id, _ := object["webhookId"].(string)
	name, _ := object["name"].(string)
	urlValue, _ := object["url"].(string)
	if id == "" || name == "" || urlValue == "" {
		return state, fmt.Errorf("ListAlertWebhooks returned an object without usable webhookId, name and url")
	}
	state.Id = types.StringValue(id)
	state.Name = types.StringValue(name)
	state.Url = types.StringValue(urlValue)
	state.Workspace = alertWebhookStringState(object, "workspace", prior.Workspace)
	state.Method = alertWebhookStringState(object, "method", prior.Method)
	state.ContentType = alertWebhookStringState(object, "contentType", prior.ContentType)
	state.Lang = alertWebhookStringState(object, "lang", prior.Lang)
	headers, err := alertWebhookHeadersState(object, prior.Headers)
	if err != nil {
		return state, err
	}
	state.Headers = headers
	return state, nil
}

func alertWebhookStringState(object map[string]interface{}, key string, prior types.String) types.String {
	if value, ok := object[key].(string); ok && value != "" {
		return types.StringValue(value)
	}
	if prior.IsUnknown() {
		return types.StringNull()
	}
	return prior
}

func alertWebhookHeadersState(object map[string]interface{}, prior types.Map) (types.Map, error) {
	raw, exists := object["headers"]
	if !exists || raw == nil {
		if prior.IsUnknown() {
			return types.MapNull(types.StringType), nil
		}
		return prior, nil
	}
	objectMap, ok := raw.(map[string]interface{})
	if !ok {
		return types.Map{}, fmt.Errorf("ListAlertWebhooks headers has unexpected type %T", raw)
	}
	elements := make(map[string]attr.Value, len(objectMap))
	for key, item := range objectMap {
		value, ok := item.(string)
		if !ok {
			return types.Map{}, fmt.Errorf("ListAlertWebhooks header %q has unexpected type %T", key, item)
		}
		elements[key] = types.StringValue(value)
	}
	value, diagnostics := types.MapValue(types.StringType, elements)
	if diagnostics.HasError() {
		return types.Map{}, fmt.Errorf("mapping ListAlertWebhooks headers: %v", diagnostics)
	}
	return value, nil
}

func alertWebhookRequestVisible(object, request map[string]interface{}) bool {
	for key, want := range request {
		actual, exists := object[key]
		if headers, ok := want.(map[string]interface{}); ok && len(headers) == 0 && (!exists || actual == nil) {
			continue
		}
		if !exists || !reflect.DeepEqual(actual, want) {
			return false
		}
	}
	return true
}
