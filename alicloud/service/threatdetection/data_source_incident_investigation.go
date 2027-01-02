package threatdetection

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	incidentInvestigationTypeName = "alicloud_threat_detection_incident_investigation"
	incidentInvestigationAction   = "GetIncidentInvestigation"
	incidentInvestigationProduct  = "cloud-siem"
	incidentInvestigationVersion  = "2024-12-12"
)

// incidentInvestigationReadBudget is the default operation budget for one
// read; max_retry_timeout overrides it when configured.
var incidentInvestigationReadBudget = 5 * time.Minute

var (
	_ datasource.DataSource              = &incidentInvestigationDataSource{}
	_ datasource.DataSourceWithConfigure = &incidentInvestigationDataSource{}
)

// NewIncidentInvestigationDataSource builds the framework data source that
// reads the AI investigation report of one incident through the public
// GetIncidentInvestigation API.
func NewIncidentInvestigationDataSource() datasource.DataSource {
	return &incidentInvestigationDataSource{}
}

type incidentInvestigationDataSource struct {
	fwadapt.DataSourceBase
}

type incidentInvestigationModel struct {
	Id                              types.String `tfsdk:"id"`
	IncidentUuid                    types.String `tfsdk:"incident_uuid"`
	IncidentInvestigationId         types.String `tfsdk:"incident_investigation_id"`
	IncidentInvestigationDisplayId  types.String `tfsdk:"incident_investigation_display_id"`
	IncidentInvestigationAlertName  types.String `tfsdk:"incident_investigation_alert_name"`
	IncidentInvestigationStatus     types.String `tfsdk:"incident_investigation_status"`
	IncidentInvestigationSummary    types.String `tfsdk:"incident_investigation_summary"`
	IncidentInvestigationConclusion types.String `tfsdk:"incident_investigation_conclusion"`
	IncidentInvestigationStartTime  types.Int64  `tfsdk:"incident_investigation_start_time"`
	IncidentInvestigationEndTime    types.Int64  `tfsdk:"incident_investigation_end_time"`
	IncidentInvestigationReport     types.String `tfsdk:"incident_investigation_report"`
	IncidentInvestigationOutput     types.String `tfsdk:"incident_investigation_output"`
	Lang                            types.String `tfsdk:"lang"`
	RoleFor                         types.Int64  `tfsdk:"role_for"`
	RegionId                        types.String `tfsdk:"region_id"`
}

func (d *incidentInvestigationDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = incidentInvestigationTypeName
}

func (d *incidentInvestigationDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides the AI investigation report of a Threat Detection incident. It reads the latest successful investigation " +
			"of the incident, or a specific report when `incident_investigation_id` or `incident_investigation_display_id` is given.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the returned incident investigation report. It equals the returned report ID when a report is found, and the queried `incident_uuid` when no report is found.",
			},
			"incident_uuid": schema.StringAttribute{
				Required:    true,
				Description: "The globally unique ID of the incident. It can be obtained from the `IncidentUuid` field returned by the `ListIncidents` API or the Threat Detection console.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"incident_investigation_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The ID of the AI investigation report. When set, the report with this ID is queried and this value is kept; it must not be empty. When omitted, the latest successful investigation of the incident is returned and this attribute is set to its ID. It takes precedence over `incident_investigation_display_id`.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"incident_investigation_display_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The display ID of the AI investigation report. It must not be empty. It is used only when `incident_investigation_id` is not set.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"incident_investigation_alert_name": schema.StringAttribute{
				Computed:    true,
				Description: "The name of the alert that triggered the AI investigation.",
			},
			"incident_investigation_status": schema.StringAttribute{
				Computed:    true,
				Description: "The judgement category of the AI investigation report. Valid values: `real_attack`, `blocked`, `false_positive` and `insufficient_information_to_evaluate`.",
			},
			"incident_investigation_summary": schema.StringAttribute{
				Computed:    true,
				Description: "The summary of the AI investigation report.",
			},
			"incident_investigation_conclusion": schema.StringAttribute{
				Computed:    true,
				Description: "The conclusion of the AI investigation.",
			},
			"incident_investigation_start_time": schema.Int64Attribute{
				Computed:    true,
				Description: "The start time of the AI investigation, as a Unix timestamp in seconds.",
			},
			"incident_investigation_end_time": schema.Int64Attribute{
				Computed:    true,
				Description: "The end time of the AI investigation, as a Unix timestamp in seconds.",
			},
			"incident_investigation_report": schema.StringAttribute{
				Computed:    true,
				Description: "The content of the AI investigation report, in JSON format. The fields inside the JSON document depend on the report version.",
			},
			"incident_investigation_output": schema.StringAttribute{
				Computed:    true,
				Description: "The output of the AI investigation, in JSON format. The fields inside the JSON document depend on the report version.",
			},
			"lang": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The language of the response. Valid values: `zh` (default) and `en`.",
				Validators: []validator.String{
					stringvalidator.OneOf("zh", "en"),
				},
			},
			"role_for": schema.Int64Attribute{
				Optional:    true,
				Description: "The ID of the member whose view the administrator switches to.",
			},
			"region_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The region ID of the Threat Detection data management center. Valid values: `cn-hangzhou` (Chinese mainland assets) and `ap-southeast-1` (assets outside the Chinese mainland). Defaults to the management center that matches the provider region.",
				Validators: []validator.String{
					stringvalidator.OneOf("cn-hangzhou", "ap-southeast-1"),
				},
			},
		},
	}
}

func (d *incidentInvestigationDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	// A configuration that still carries unknown values cannot be turned into a
	// complete query: the request builder treats an unknown value as absent, so
	// the read would answer a wider question than the one asked and could write
	// that answer to state. Defer until the values are known when the client
	// supports it; otherwise stop before any request is sent.
	if !req.Config.Raw.IsFullyKnown() {
		if req.ClientCapabilities.DeferralAllowed {
			resp.Deferred = &datasource.Deferred{Reason: datasource.DeferredReasonDataSourceConfigUnknown}
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the configuration is not known yet", incidentInvestigationTypeName),
			"The configuration still contains unknown values, so the query cannot be sent. Apply the configuration that defines them and read the data source again.",
		)
		return
	}

	var model incidentInvestigationModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := d.Meta()

	lang := "zh"
	if !model.Lang.IsNull() {
		lang = model.Lang.ValueString()
	}
	regionId := NewService(client).DetectionRuleRegion()
	if !model.RegionId.IsNull() {
		regionId = model.RegionId.ValueString()
	}

	// The API rejects a request without Lang, and RegionId selects the data
	// management center, so both are always sent. Configured selectors are sent
	// as configured; the report ID takes precedence over the display ID.
	request := map[string]interface{}{
		"IncidentUuid": model.IncidentUuid.ValueString(),
		"Lang":         lang,
		"RegionId":     regionId,
	}
	if !model.IncidentInvestigationId.IsNull() {
		request["IncidentInvestigationId"] = model.IncidentInvestigationId.ValueString()
	}
	if !model.IncidentInvestigationDisplayId.IsNull() {
		request["IncidentInvestigationDisplayId"] = model.IncidentInvestigationDisplayId.ValueString()
	}
	if !model.RoleFor.IsNull() {
		request["RoleFor"] = model.RoleFor.ValueInt64()
	}

	endpoint := detectionRuleEndpoint(regionId)
	// One operation context owns the whole read: max_retry_timeout (or the
	// default budget) is resolved once and the same deadline goes to the retry
	// loop and to the in-flight RPC, so neither can outlive it.
	budget := client.GetRetryTimeout(incidentInvestigationReadBudget)
	if budget <= 0 {
		budget = incidentInvestigationReadBudget
	}
	opCtx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	response, err := helper.RetryWithPolicy(opCtx, 0, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPostWithContextAndEndpoint(opCtx, incidentInvestigationProduct, incidentInvestigationVersion, incidentInvestigationAction, nil, request, endpoint)
	})
	logs.AddDebug(incidentInvestigationAction, response, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", incidentInvestigationTypeName, incidentInvestigationAction),
			errs.WrapErrorf(err, errs.DataDefaultErrorMsg, incidentInvestigationTypeName, incidentInvestigationAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	state := model
	// lang and region_id are Optional+Computed, so writing back the effective
	// values keeps the plan stable while surfacing what the request used.
	state.Lang = types.StringValue(lang)
	state.RegionId = types.StringValue(regionId)

	reportObject, hasReportObject := response["IncidentInvestigation"]
	var object map[string]interface{}
	if hasReportObject {
		typed, ok := reportObject.(map[string]interface{})
		if !ok {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid %s response", incidentInvestigationTypeName, incidentInvestigationAction),
				fmt.Sprintf("The %s response field IncidentInvestigation must be an object, got %T. The API omits the field or returns an empty object when no investigation exists.", incidentInvestigationAction, reportObject),
			)
			return
		}
		object = typed
	}
	if len(object) == 0 {
		// The API returns an empty object or omits the field when the incident
		// has no matching investigation. Keep the queried incident UUID as a
		// stable ID, keep the inputs, and leave the report attributes null
		// instead of failing.
		incidentInvestigationApplyEmpty(&state)
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		return
	}

	reportId := incidentInvestigationString(object, "IncidentInvestigationId")
	displayId := incidentInvestigationString(object, "IncidentInvestigationDisplayId")
	// Only fill the Optional+Computed selectors when the configuration left
	// them null. A configured value is kept even when the API ignores it because
	// another selector took precedence.
	if model.IncidentInvestigationId.IsNull() {
		state.IncidentInvestigationId = reportId
	}
	if model.IncidentInvestigationDisplayId.IsNull() {
		state.IncidentInvestigationDisplayId = displayId
	}
	state.IncidentInvestigationAlertName = incidentInvestigationString(object, "IncidentInvestigationAlertName")
	state.IncidentInvestigationStatus = incidentInvestigationString(object, "IncidentInvestigationStatus")
	state.IncidentInvestigationSummary = incidentInvestigationString(object, "IncidentInvestigationSummary")
	state.IncidentInvestigationConclusion = incidentInvestigationString(object, "IncidentInvestigationConclusion")
	state.IncidentInvestigationStartTime = incidentInvestigationInt64(object, "IncidentInvestigationStartTime")
	state.IncidentInvestigationEndTime = incidentInvestigationInt64(object, "IncidentInvestigationEndTime")
	state.IncidentInvestigationReport = incidentInvestigationString(object, "IncidentInvestigationReport")
	state.IncidentInvestigationOutput = incidentInvestigationString(object, "IncidentInvestigationOutput")

	// Derive the identity from the returned report identity, independent of any
	// configured selector.
	if !reportId.IsNull() && reportId.ValueString() != "" {
		state.Id = reportId
	} else if !displayId.IsNull() && displayId.ValueString() != "" {
		state.Id = displayId
	} else {
		state.Id = types.StringValue(model.IncidentUuid.ValueString())
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// incidentInvestigationApplyEmpty records a "no investigation" result: the
// incident UUID becomes the stable ID, the inputs are preserved, and the report
// attributes become null so the plan stays stable.
func incidentInvestigationApplyEmpty(state *incidentInvestigationModel) {
	state.Id = types.StringValue(state.IncidentUuid.ValueString())
	state.IncidentInvestigationAlertName = types.StringNull()
	state.IncidentInvestigationStatus = types.StringNull()
	state.IncidentInvestigationSummary = types.StringNull()
	state.IncidentInvestigationConclusion = types.StringNull()
	state.IncidentInvestigationStartTime = types.Int64Null()
	state.IncidentInvestigationEndTime = types.Int64Null()
	state.IncidentInvestigationReport = types.StringNull()
	state.IncidentInvestigationOutput = types.StringNull()
}

func incidentInvestigationString(object map[string]interface{}, key string) types.String {
	value, ok := object[key]
	if !ok || value == nil {
		return types.StringNull()
	}
	if s, ok := value.(string); ok {
		return types.StringValue(s)
	}
	// Report and output are JSON documents; if one arrives decoded rather than
	// as a JSON string, serialize it as JSON instead of Go's map formatting.
	if raw, err := json.Marshal(value); err == nil {
		return types.StringValue(string(raw))
	}
	return types.StringValue(fmt.Sprint(value))
}

func incidentInvestigationInt64(object map[string]interface{}, key string) types.Int64 {
	value, ok := object[key]
	if !ok || value == nil {
		return types.Int64Null()
	}
	switch v := value.(type) {
	case float64:
		return types.Int64Value(int64(v))
	case float32:
		return types.Int64Value(int64(v))
	case int:
		return types.Int64Value(int64(v))
	case int32:
		return types.Int64Value(int64(v))
	case int64:
		return types.Int64Value(v)
	case string:
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return types.Int64Null()
		}
		return types.Int64Value(parsed)
	default:
		parsed, err := strconv.ParseInt(fmt.Sprint(v), 10, 64)
		if err != nil {
			return types.Int64Null()
		}
		return types.Int64Value(parsed)
	}
}
