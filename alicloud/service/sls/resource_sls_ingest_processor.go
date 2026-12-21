package sls

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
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

const (
	ingestProcessorTypeName       = "alicloud_sls_ingest_processor"
	ingestProcessorProduct        = "Sls"
	ingestProcessorAPIVersion     = "2020-12-30"
	ingestProcessorQpsLimitCode   = "MetaOperationQpsLimitExceeded"
	ingestProcessorDefaultTimeout = 5 * time.Minute
)

var (
	_ resource.Resource                = &ingestProcessorResource{}
	_ resource.ResourceWithImportState = &ingestProcessorResource{}
)

func NewIngestProcessorResource() resource.Resource {
	return &ingestProcessorResource{}
}

type ingestProcessorResource struct {
	fwadapt.ResourceBase
}

type ingestProcessorResourceModel struct {
	Id            types.String                        `tfsdk:"id"`
	Timeouts      timeouts.Value                      `tfsdk:"timeouts"`
	ProjectName   types.String                        `tfsdk:"project_name"`
	ProcessorName types.String                        `tfsdk:"processor_name"`
	DisplayName   types.String                        `tfsdk:"display_name"`
	Description   types.String                        `tfsdk:"description"`
	Configuration []ingestProcessorConfigurationModel `tfsdk:"configuration"`
}

type ingestProcessorConfigurationModel struct {
	Spl       types.String `tfsdk:"spl"`
	ParseFail types.String `tfsdk:"parse_fail"`
}

// ingestProcessorConfigurationRequiredValidator delegates the missing-block
// check to the official listvalidator.IsRequired(). The named validator type is
// kept because the repository schema analyzers recognize a required nested
// block only through a validator type whose name ends in RequiredValidator
// (scripts/internal/frameworkschema/frameworkschema.go hasRequiredValidator).
type ingestProcessorConfigurationRequiredValidator struct{}

func (v ingestProcessorConfigurationRequiredValidator) Description(ctx context.Context) string {
	return listvalidator.IsRequired().Description(ctx)
}

func (v ingestProcessorConfigurationRequiredValidator) MarkdownDescription(ctx context.Context) string {
	return listvalidator.IsRequired().MarkdownDescription(ctx)
}

func (v ingestProcessorConfigurationRequiredValidator) ValidateList(ctx context.Context, req validator.ListRequest, resp *validator.ListResponse) {
	listvalidator.IsRequired().ValidateList(ctx, req, resp)
}

func (r *ingestProcessorResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = ingestProcessorTypeName
}

func (r *ingestProcessorResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Log Service (SLS) Ingest Processor resource.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
			"configuration": schema.ListNestedBlock{
				Description: "The SPL processing configuration of the ingest processor. Exactly one `configuration` block is required.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"spl": schema.StringAttribute{
							Required:    true,
							Description: "The SPL statement used to transform the ingested data.",
						},
						"parse_fail": schema.StringAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.String{
								stringplanmodifier.UseStateForUnknown(),
							},
							Validators: []validator.String{
								stringvalidator.OneOf("keep", "drop"),
							},
							Description: "The action taken when the SPL statement fails to process a record. Valid values: `keep` retains the original data and `drop` discards the original data. When omitted, the value reported by the service is used; removing the attribute after it has been set retains its current value.",
						},
					},
				},
				Validators: []validator.List{
					ingestProcessorConfigurationRequiredValidator{},
					listvalidator.SizeAtLeast(1),
					listvalidator.SizeAtMost(1),
				},
			},
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the ingest processor. The value is formulated as `<project_name>:<processor_name>`.",
			},
			"project_name": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The name of the Log Service (SLS) project that contains the ingest processor. Changing this forces a new resource to be created.",
			},
			"processor_name": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The name of the ingest processor. It must be unique within the project. Changing this forces a new resource to be created.",
			},
			"display_name": schema.StringAttribute{
				Required:    true,
				Description: "The display name of the ingest processor.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
				Description: "The description of the ingest processor. Defaults to `\"\"`. When omitted or set to an empty string, the description is cleared.",
			},
		},
	}
}

func (r *ingestProcessorResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ingestProcessorResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, ingestProcessorDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	if len(plan.Configuration) == 0 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: missing configuration", ingestProcessorTypeName),
			"configuration must be configured with exactly one element",
		)
		return
	}

	projectName := plan.ProjectName.ValueString()
	processorName := plan.ProcessorName.ValueString()
	pathName := ingestProcessorPath(processorName)
	body := ingestProcessorRequestBody(plan.DisplayName.ValueString(), plan.Description, plan.Configuration[0])
	if _, err := callIngestProcessorAPI(opCtx, r.Meta(), ingestProcessorWriteRetryPolicy(), "PUT", "PutIngestProcessor", pathName, projectName, body, time.Until(deadline)); err != nil {
		if ingestProcessorWriteOutcomeUncertain(err) {
			// Persist the known identity so Terraform can refresh, adopt or
			// destroy a processor that the server may have created before the
			// response was lost.
			tracked := ingestProcessorTrackedModel(plan, projectName+":"+processorName)
			resp.Diagnostics.Append(resp.State.Set(ctx, tracked)...)
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling PutIngestProcessor", ingestProcessorTypeName),
			errs.WrapErrorf(err, "Creating %s: calling PutIngestProcessor", ingestProcessorTypeName).Error(),
		)
		return
	}

	// Persist the known identity before the read-back so a failed or delayed
	// read does not lose the processor that was already written: Terraform keeps
	// the resource tracked (tainted) and it can be imported or destroyed.
	tracked := ingestProcessorTrackedModel(plan, projectName+":"+processorName)
	resp.Diagnostics.Append(resp.State.Set(ctx, tracked)...)
	if resp.Diagnostics.HasError() {
		return
	}

	model, err := waitIngestProcessorVisible(opCtx, r.Meta(), projectName, processorName, &plan, deadline)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading after create", ingestProcessorTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *ingestProcessorResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ingestProcessorResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	projectName, processorName, err := parseIngestProcessorID(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: invalid resource ID", ingestProcessorTypeName),
			err.Error(),
		)
		return
	}

	model, found, err := fetchIngestProcessorState(ctx, r.Meta(), projectName, processorName, &state, ingestProcessorDefaultTimeout)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetIngestProcessor", ingestProcessorTypeName),
			err.Error(),
		)
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *ingestProcessorResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state ingestProcessorResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, ingestProcessorDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	if len(plan.Configuration) == 0 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: missing configuration", ingestProcessorTypeName),
			"configuration must be configured with exactly one element",
		)
		return
	}

	projectName := plan.ProjectName.ValueString()
	processorName := plan.ProcessorName.ValueString()
	pathName := ingestProcessorPath(processorName)
	body := ingestProcessorRequestBody(plan.DisplayName.ValueString(), plan.Description, plan.Configuration[0])
	if _, err := callIngestProcessorAPI(opCtx, r.Meta(), ingestProcessorWriteRetryPolicy(), "PUT", "PutIngestProcessor", pathName, projectName, body, time.Until(deadline)); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling PutIngestProcessor", ingestProcessorTypeName),
			errs.WrapErrorf(err, "Updating %s: calling PutIngestProcessor", ingestProcessorTypeName).Error(),
		)
		return
	}

	model, err := waitIngestProcessorVisible(opCtx, r.Meta(), projectName, processorName, &plan, deadline)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading after update", ingestProcessorTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *ingestProcessorResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ingestProcessorResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, ingestProcessorDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	projectName, processorName, err := parseIngestProcessorID(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: invalid resource ID", ingestProcessorTypeName),
			err.Error(),
		)
		return
	}

	pathName := ingestProcessorPath(processorName)
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	if _, err := callIngestProcessorAPI(opCtx, r.Meta(), ingestProcessorWriteRetryPolicy(), "DELETE", "DeleteIngestProcessor", pathName, projectName, nil, time.Until(deadline)); err != nil {
		gone, absenceErr := ingestProcessorAbsence(err)
		if !gone {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling DeleteIngestProcessor", ingestProcessorTypeName),
				errs.WrapErrorf(absenceErr, "Deleting %s: calling DeleteIngestProcessor", ingestProcessorTypeName).Error(),
			)
			return
		}
	}
}

func (r *ingestProcessorResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func ingestProcessorReadRetryPolicy() helper.RetryPolicy {
	return helper.DefaultReadPolicy().WithExtraCodes(ingestProcessorQpsLimitCode)
}

func ingestProcessorWriteRetryPolicy() helper.RetryPolicy {
	return helper.DefaultWritePolicy().WithExtraCodes(ingestProcessorQpsLimitCode)
}

func callIngestProcessorAPI(ctx context.Context, aliyunClient *client.AliyunClient, policy helper.RetryPolicy, method, apiAction, pathName, projectName string, body interface{}, timeout time.Duration) (map[string]interface{}, error) {
	retryTimeout := aliyunClient.GetRetryTimeout(timeout)
	opCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	response, err := helper.RetryWithPolicy(opCtx, retryTimeout, policy, func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		hostMap := map[string]*string{
			"project": helper.StringPointer(projectName),
		}
		query := map[string]*string{}
		response, err := aliyunClient.DoWithContext(opCtx, ingestProcessorProduct, helper.RoaParam(method, ingestProcessorAPIVersion, apiAction, pathName), query, body, nil, hostMap)
		if err != nil {
			return response, err
		}
		if envelopeErr := ingestProcessorResponseError(response); envelopeErr != nil {
			return response, envelopeErr
		}
		return response, nil
	})
	if err != nil {
		return nil, err
	}
	logs.AddDebug(apiAction, response, body)
	return response, nil
}

func fetchIngestProcessorState(ctx context.Context, aliyunClient *client.AliyunClient, projectName, processorName string, prior *ingestProcessorResourceModel, timeout time.Duration) (ingestProcessorResourceModel, bool, error) {
	pathName := ingestProcessorPath(processorName)
	object, err := callIngestProcessorAPI(ctx, aliyunClient, ingestProcessorReadRetryPolicy(), "GET", "GetIngestProcessor", pathName, projectName, nil, timeout)
	if err != nil {
		gone, absenceErr := ingestProcessorAbsence(err)
		if gone {
			return ingestProcessorResourceModel{}, false, nil
		}
		return ingestProcessorResourceModel{}, false, errs.WrapErrorf(absenceErr, "calling GetIngestProcessor for %s:%s", projectName, processorName)
	}
	if err := ingestProcessorObjectValid(object); err != nil {
		return ingestProcessorResourceModel{}, false, errs.WrapErrorf(err, "GetIngestProcessor returned an invalid response for %s:%s", projectName, processorName)
	}
	return ingestProcessorStateFromObject(object, projectName, processorName, prior), true, nil
}

// waitIngestProcessorVisible polls GetIngestProcessor within the shared
// operation deadline until the written processor is readable, so an eventually
// consistent endpoint is not reported as a failed create/update.
func waitIngestProcessorVisible(ctx context.Context, aliyunClient *client.AliyunClient, projectName, processorName string, prior *ingestProcessorResourceModel, deadline time.Time) (ingestProcessorResourceModel, error) {
	stateConf := helper.BuildStateConf([]string{"missing"}, []string{"found"}, time.Until(deadline), 0, func() (interface{}, string, error) {
		model, found, err := fetchIngestProcessorState(ctx, aliyunClient, projectName, processorName, prior, time.Until(deadline))
		if err != nil {
			return nil, "", err
		}
		if !found {
			return ingestProcessorResourceModel{}, "missing", nil
		}
		return model, "found", nil
	})
	result, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return ingestProcessorResourceModel{}, fmt.Errorf("waiting for GetIngestProcessor to return %s:%s: %w", projectName, processorName, err)
	}
	model, ok := result.(ingestProcessorResourceModel)
	if !ok {
		return ingestProcessorResourceModel{}, fmt.Errorf("unexpected GetIngestProcessor wait result for %s:%s", projectName, processorName)
	}
	return model, nil
}

// ingestProcessorAbsence classifies a GetIngestProcessor/DeleteIngestProcessor
// error as the documented absence signal. Only HTTP 404 with the contract
// absence codes counts as gone: authorization rejections (401/403) are never a
// deletion even when the error code happens to be documented, and the real
// status of the SLS gateway response lives in the error payload
// (httpCode/statusCode).
func ingestProcessorAbsence(err error) (bool, error) {
	if err == nil {
		return false, nil
	}
	var sdkErr *tea.SDKError
	if !stderrors.As(err, &sdkErr) {
		return false, err
	}
	status := ingestProcessorHTTPStatus(sdkErr)
	code := ingestProcessorErrorCode(sdkErr)
	if status == http.StatusUnauthorized || status == http.StatusForbidden || status >= http.StatusInternalServerError {
		return false, fmt.Errorf("the ingest processor lookup was rejected with HTTP %d and code %q: %w", status, code, err)
	}
	if status == 0 {
		return false, fmt.Errorf("the ingest processor lookup returned code %q without a verifiable HTTP status: %w", code, err)
	}
	if status != http.StatusNotFound {
		return false, fmt.Errorf("the ingest processor lookup returned HTTP %d with code %q, not the documented absence response: %w", status, code, err)
	}
	switch code {
	case "ProcessorNotExist", "ProjectNotExist":
		return true, nil
	}
	return false, fmt.Errorf("the ingest processor lookup returned HTTP %d without a documented absence code (code %q): %w", status, code, err)
}

// ingestProcessorWriteOutcomeUncertain reports whether a failed write cannot
// be proven to have been rejected before reaching the service. Definite 4xx
// rejections are safe to drop; timeouts, transport failures, 5xx and status-less
// errors may have committed server-side.
func ingestProcessorWriteOutcomeUncertain(err error) bool {
	if err == nil {
		return false
	}
	if stderrors.Is(err, context.Canceled) || stderrors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var sdkErr *tea.SDKError
	if !stderrors.As(err, &sdkErr) {
		return true
	}
	status := ingestProcessorHTTPStatus(sdkErr)
	if status >= http.StatusBadRequest && status < http.StatusInternalServerError {
		return false
	}
	return true
}

// ingestProcessorResponseError converts a successful HTTP response whose body
// carries an error envelope (errorCode/errorMessage, success=false or a payload
// httpCode/statusCode >= 400) into an SDK error so callers do not treat it as a
// valid object or a completed write.
func ingestProcessorResponseError(response map[string]interface{}) error {
	if len(response) == 0 {
		return nil
	}
	code := ingestProcessorFirstString(response, "errorCode", "error_code", "code", "Code")
	message := ingestProcessorFirstString(response, "errorMessage", "error_message", "message", "Message")
	status := ingestProcessorResponseStatus(response)
	successFalse := false
	if value, ok := response["success"].(bool); ok && !value {
		successFalse = true
	}
	if value, ok := response["Success"].(bool); ok && !value {
		successFalse = true
	}
	if !successFalse && code == "" && message == "" && status < http.StatusBadRequest {
		return nil
	}
	data := ""
	if payload, err := json.Marshal(response); err == nil {
		data = string(payload)
	}
	return tea.NewSDKError(map[string]interface{}{
		"statusCode": status,
		"code":       code,
		"message":    message,
		"data":       data,
	})
}

func ingestProcessorFirstString(response map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		if value, ok := response[key].(string); ok && value != "" {
			return value
		}
	}
	return ""
}

func ingestProcessorResponseStatus(response map[string]interface{}) int {
	for _, key := range []string{"httpCode", "httpStatusCode", "statusCode", "http_code", "http_status_code", "status_code"} {
		value, ok := response[key]
		if !ok {
			continue
		}
		if status, ok := ingestProcessorStatusInt(value); ok && status >= http.StatusBadRequest {
			return status
		}
	}
	return 0
}

func ingestProcessorStatusInt(value interface{}) (int, bool) {
	switch typed := value.(type) {
	case int:
		return typed, true
	case int64:
		if int64(int(typed)) == typed {
			return int(typed), true
		}
	case float64:
		if float64(int64(typed)) == typed {
			return int(typed), true
		}
	case json.Number:
		if parsed, err := typed.Int64(); err == nil && int64(int(parsed)) == parsed {
			return int(parsed), true
		}
	case string:
		if parsed, err := strconv.Atoi(typed); err == nil {
			return parsed, true
		}
	}
	return 0, false
}

// ingestProcessorHTTPStatus reads the real HTTP status of a SLS gateway error.
// The gateway answers with a 200 envelope and reports the failure status inside
// the error payload, so a status in the payload takes precedence.
func ingestProcessorHTTPStatus(sdkErr *tea.SDKError) int {
	status := tea.IntValue(sdkErr.StatusCode)
	if status >= http.StatusBadRequest {
		return status
	}
	if data := tea.StringValue(sdkErr.Data); data != "" {
		var payload struct {
			HttpCode        int `json:"httpCode"`
			StatusCode      int `json:"statusCode"`
			HttpCodeSnake   int `json:"http_code"`
			StatusCodeSnake int `json:"status_code"`
		}
		if json.Unmarshal([]byte(data), &payload) == nil {
			for _, candidate := range []int{payload.HttpCode, payload.StatusCode, payload.HttpCodeSnake, payload.StatusCodeSnake} {
				if candidate >= http.StatusBadRequest {
					return candidate
				}
			}
		}
	}
	return status
}

func ingestProcessorErrorCode(sdkErr *tea.SDKError) string {
	if code := tea.StringValue(sdkErr.Code); code != "" {
		return code
	}
	if data := tea.StringValue(sdkErr.Data); data != "" {
		var payload struct {
			ErrorCode      string `json:"errorCode"`
			ErrorCodeSnake string `json:"error_code"`
			Code           string `json:"Code"`
			CodeLower      string `json:"code"`
		}
		if json.Unmarshal([]byte(data), &payload) == nil {
			for _, candidate := range []string{payload.ErrorCode, payload.ErrorCodeSnake, payload.Code, payload.CodeLower} {
				if candidate != "" {
					return candidate
				}
			}
		}
	}
	return ""
}

func ingestProcessorObjectValid(object map[string]interface{}) error {
	if len(object) == 0 {
		return fmt.Errorf("empty response object")
	}
	if name, ok := ingestProcessorString(object, "processorName"); !ok || name == "" {
		return fmt.Errorf("response is missing processorName")
	}
	if _, ok := ingestProcessorString(object, "displayName"); !ok {
		return fmt.Errorf("response is missing displayName")
	}
	configuration, ok := object["configuration"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("response is missing configuration")
	}
	if _, ok := configuration["spl"].(string); !ok {
		return fmt.Errorf("response configuration is missing spl")
	}
	return nil
}

func parseIngestProcessorID(id string) (string, string, error) {
	parts := strings.Split(id, ":")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("unexpected format of ID (%s), expected <project_name>:<processor_name>", id)
	}
	return parts[0], parts[1], nil
}

func ingestProcessorTrackedModel(plan ingestProcessorResourceModel, id string) ingestProcessorResourceModel {
	tracked := plan
	tracked.Id = types.StringValue(id)
	tracked.ProjectName = ingestProcessorKnownString(plan.ProjectName)
	tracked.ProcessorName = ingestProcessorKnownString(plan.ProcessorName)
	tracked.DisplayName = ingestProcessorKnownString(plan.DisplayName)
	tracked.Description = ingestProcessorKnownString(plan.Description)
	tracked.Configuration = ingestProcessorKnownConfiguration(plan.Configuration)
	return tracked
}

func ingestProcessorKnownString(value types.String) types.String {
	if value.IsUnknown() {
		return types.StringNull()
	}
	return value
}

func ingestProcessorPath(processorName string) string {
	return fmt.Sprintf("/ingestprocessors/%s", url.PathEscape(processorName))
}

func ingestProcessorKnownConfiguration(configuration []ingestProcessorConfigurationModel) []ingestProcessorConfigurationModel {
	if len(configuration) == 0 {
		return configuration
	}
	known := make([]ingestProcessorConfigurationModel, len(configuration))
	for i, item := range configuration {
		known[i] = item
		known[i].Spl = ingestProcessorKnownString(known[i].Spl)
		known[i].ParseFail = ingestProcessorKnownString(known[i].ParseFail)
	}
	return known
}

func ingestProcessorRequestBody(displayName string, description types.String, configuration ingestProcessorConfigurationModel) map[string]interface{} {
	configurationBody := map[string]interface{}{
		"spl": configuration.Spl.ValueString(),
	}
	if !configuration.ParseFail.IsNull() && !configuration.ParseFail.IsUnknown() && configuration.ParseFail.ValueString() != "" {
		configurationBody["parseFail"] = configuration.ParseFail.ValueString()
	}
	descriptionValue := ""
	if !description.IsNull() && !description.IsUnknown() {
		descriptionValue = description.ValueString()
	}
	return map[string]interface{}{
		"displayName":   displayName,
		"description":   descriptionValue,
		"configuration": configurationBody,
	}
}

func ingestProcessorStateFromObject(object map[string]interface{}, projectName, processorName string, prior *ingestProcessorResourceModel) ingestProcessorResourceModel {
	model := ingestProcessorResourceModel{
		Timeouts: timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
			"create": types.StringType,
			"update": types.StringType,
			"delete": types.StringType,
		})},
		Id:            types.StringValue(projectName + ":" + processorName),
		ProjectName:   types.StringValue(projectName),
		ProcessorName: types.StringValue(processorName),
		DisplayName:   types.StringNull(),
		Description:   types.StringNull(),
	}
	if prior != nil {
		model.Timeouts = prior.Timeouts
	}
	if v, ok := ingestProcessorString(object, "processorName"); ok && v != "" {
		model.ProcessorName = types.StringValue(v)
	}
	if v, ok := ingestProcessorString(object, "displayName"); ok {
		model.DisplayName = types.StringValue(v)
	}
	description, _ := object["description"].(string)
	model.Description = types.StringValue(description)
	model.Configuration = ingestProcessorConfigurationFromObject(object)
	return model
}

func ingestProcessorConfigurationFromObject(object map[string]interface{}) []ingestProcessorConfigurationModel {
	raw, ok := object["configuration"].(map[string]interface{})
	if !ok {
		return nil
	}
	spl, ok := raw["spl"].(string)
	if !ok {
		return nil
	}
	parseFail := types.StringNull()
	if value, ok := raw["parseFail"].(string); ok && value != "" {
		parseFail = types.StringValue(value)
	}
	return []ingestProcessorConfigurationModel{
		{
			Spl:       types.StringValue(spl),
			ParseFail: parseFail,
		},
	}
}

func ingestProcessorString(object map[string]interface{}, key string) (string, bool) {
	if object == nil {
		return "", false
	}
	value, ok := object[key]
	if !ok || value == nil {
		return "", false
	}
	text, ok := value.(string)
	return text, ok
}
