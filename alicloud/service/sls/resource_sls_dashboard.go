package sls

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	sdkerrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	sls "github.com/aliyun/aliyun-log-go-sdk"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	dashboardTypeName       = "alicloud_sls_dashboard"
	dashboardDefaultTimeout = 5 * time.Minute
)

var (
	_ resource.Resource                = &dashboardResource{}
	_ resource.ResourceWithImportState = &dashboardResource{}
)

// Protocol 5 does not support nested attributes, so the chart list is declared
// as a nested block and the free-form chart objects are carried as JSON strings.
var dashboardChartAttrTypes = map[string]attr.Type{
	"title":   types.StringType,
	"type":    types.StringType,
	"search":  types.StringType,
	"display": types.StringType,
	"action":  types.StringType,
}

func NewDashboardResource() resource.Resource {
	return &dashboardResource{}
}

type dashboardResource struct {
	fwadapt.ResourceBase
}

type dashboardResourceModel struct {
	Id            types.String   `tfsdk:"id"`
	Timeouts      timeouts.Value `tfsdk:"timeouts"`
	ProjectName   types.String   `tfsdk:"project_name"`
	DashboardName types.String   `tfsdk:"dashboard_name"`
	DisplayName   types.String   `tfsdk:"display_name"`
	Description   types.String   `tfsdk:"description"`
	Attribute     types.Map      `tfsdk:"attribute"`
	Charts        types.Set      `tfsdk:"charts"`
}

func (r *dashboardResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = dashboardTypeName
}

func (r *dashboardResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Log Service (SLS) Dashboard resource.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
			"charts": schema.SetNestedBlock{
				Description: "The charts included in the dashboard. Every chart requires title, type, search, display and action; the full set is sent on create and every update. Omit the block to manage a dashboard with no charts.",
				NestedObject: schema.NestedBlockObject{
					CustomType: dashboardChartType{},
					Attributes: map[string]schema.Attribute{
						"title": schema.StringAttribute{
							Required:    true,
							Description: "The chart title. It supports letters, digits, underscores and hyphens, must start and end with a letter or digit, and must be 2 to 64 characters long.",
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
						"type": schema.StringAttribute{
							Required:    true,
							Description: "The chart type, for example `linepro` or `map`.",
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
						"search": schema.StringAttribute{
							Required:    true,
							Description: "The query configuration of the chart as a JSON object, for example `jsonencode({ logstore = \"my-logstore\", query = \"* | select count(*)\", start = \"-1h\", end = \"now\" })`. Use `jsonencode({})` for an empty object; the key is always sent in the request.",
							Validators: []validator.String{
								dashboardJSONObjectValidator{field: "search"},
							},
						},
						"display": schema.StringAttribute{
							Required:    true,
							Description: "The display configuration of the chart as a JSON object, for example `jsonencode({ xAxis = [\"time\"], yAxis = [\"count\"], xPos = 0, yPos = 0, width = 10, height = 8 })`. Use `jsonencode({})` for an empty object; the key is always sent in the request.",
							Validators: []validator.String{
								dashboardJSONObjectValidator{field: "display"},
							},
						},
						"action": schema.StringAttribute{
							Required:    true,
							Description: "The action configuration of the chart as a JSON object, for example `jsonencode({ type = \"drilldown\" })`. Use `jsonencode({})` for an empty object; the key is always sent in the request.",
							Validators: []validator.String{
								dashboardJSONObjectValidator{field: "action"},
							},
						},
					},
				},
			},
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the dashboard. It formats as `<project_name>:<dashboard_name>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"project_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the SLS project that contains the dashboard. Changing it creates a new dashboard.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"dashboard_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the dashboard. It must be unique within the project. Changing it creates a new dashboard.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"display_name": schema.StringAttribute{
				Required:    true,
				Description: "The display name of the dashboard.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The description of the dashboard. When omitted, the value returned by the service is used; removing it keeps the current remote value. Set it to an empty string to clear it.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"attribute": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Description: "The dashboard attributes, such as the layout type, as a map of non-null string values. When omitted, the value returned by the service is used; removing the attribute from the configuration keeps the current remote value. Set it to an empty map to clear the attributes. Remotely stored non-string values are JSON-encoded into state and sent as strings on update.",
				PlanModifiers: []planmodifier.Map{
					mapplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Map{
					dashboardAttributeValidator{},
				},
			},
		},
	}
}

type dashboardJSONObjectValidator struct {
	field string
}

func (v dashboardJSONObjectValidator) Description(context.Context) string {
	return fmt.Sprintf("The %s value must be a JSON object.", v.field)
}

func (v dashboardJSONObjectValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v dashboardJSONObjectValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	raw := strings.TrimSpace(req.ConfigValue.ValueString())
	if raw == "" {
		resp.Diagnostics.AddAttributeError(req.Path, fmt.Sprintf("Invalid %s JSON", v.field), fmt.Sprintf("%s must be a JSON object, got an empty string.", v.field))
		return
	}
	var object map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &object); err != nil || object == nil {
		if err != nil {
			resp.Diagnostics.AddAttributeError(req.Path, fmt.Sprintf("Invalid %s JSON", v.field), fmt.Sprintf("%s must be a JSON object: %s", v.field, err))
			return
		}
		resp.Diagnostics.AddAttributeError(req.Path, fmt.Sprintf("Invalid %s JSON", v.field), fmt.Sprintf("%s must be a JSON object.", v.field))
	}
}

type dashboardAttributeValidator struct{}

func (dashboardAttributeValidator) Description(context.Context) string {
	return "attribute values must be non-null strings."
}

func (v dashboardAttributeValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (dashboardAttributeValidator) ValidateMap(ctx context.Context, req validator.MapRequest, resp *validator.MapResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	for key, value := range req.ConfigValue.Elements() {
		stringValue, ok := value.(types.String)
		if !ok || stringValue.IsNull() {
			resp.Diagnostics.AddAttributeError(
				req.Path,
				"Invalid attribute",
				fmt.Sprintf("attribute[%q] must be a non-null string; remove null entries from the attribute map.", key),
			)
		}
	}
}

func dashboardAttributeNullElementDiags(attribute types.Map) diag.Diagnostics {
	var diags diag.Diagnostics
	if attribute.IsNull() || attribute.IsUnknown() {
		return diags
	}
	for key, value := range attribute.Elements() {
		stringValue, ok := value.(types.String)
		if !ok || stringValue.IsNull() {
			diags.AddAttributeError(
				path.Root("attribute"),
				"Invalid attribute",
				fmt.Sprintf("attribute[%q] must be a non-null string; remove null entries from the attribute map.", key),
			)
		}
	}
	return diags
}

var dashboardReadPolicy = helper.DefaultReadPolicy()

var dashboardWritePolicy = helper.DefaultWritePolicy()

var dashboardCreatePolicy = helper.NonIdempotentWritePolicy()

// dashboardNormalizeError converts the SLS SDK error shapes into the provider
// error form understood by helper.ClassifyRetryError so structured throttling,
// transient infrastructure and 5xx responses consume their declared retry
// budgets instead of being treated as non-retryable.
func dashboardNormalizeError(err error) error {
	if err == nil {
		return nil
	}
	var slsErr *sls.Error
	if errors.As(err, &slsErr) {
		return dashboardServerError(int(slsErr.HTTPCode), slsErr.Code, slsErr.Message, slsErr.RequestID)
	}
	var badResp *sls.BadResponseError
	if errors.As(err, &badResp) {
		return dashboardServerError(badResp.HTTPCode, "BadResponse", badResp.RespBody, "")
	}
	return err
}

func dashboardServerError(statusCode int, code, message, requestID string) error {
	if code == "RequestTimeout" && statusCode != 429 {
		// RequestTimeout is a transient SLS failure; represent it like a gateway
		// timeout so the transient infrastructure budget applies.
		statusCode = 504
	}
	content, err := json.Marshal(map[string]string{
		"Code":      code,
		"Message":   message,
		"RequestId": requestID,
	})
	if err != nil {
		return fmt.Errorf("%s: %s", code, message)
	}
	return sdkerrors.NewServerError(statusCode, string(content), "")
}

func dashboardErrorCode(err error) string {
	if err == nil {
		return ""
	}
	var complexErr *errs.ComplexError
	if errors.As(err, &complexErr) {
		return dashboardErrorCode(complexErr.Cause)
	}
	var slsErr *sls.Error
	if errors.As(err, &slsErr) {
		return slsErr.Code
	}
	var serverErr *sdkerrors.ServerError
	if errors.As(err, &serverErr) {
		return serverErr.ErrorCode()
	}
	return ""
}

func dashboardErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	var complexErr *errs.ComplexError
	if errors.As(err, &complexErr) {
		return dashboardErrorMessage(complexErr.Cause)
	}
	var slsErr *sls.Error
	if errors.As(err, &slsErr) {
		return slsErr.Message
	}
	var serverErr *sdkerrors.ServerError
	if errors.As(err, &serverErr) {
		return serverErr.Message()
	}
	return ""
}

func dashboardIsNotFound(err error) bool {
	if err == nil {
		return false
	}
	switch dashboardErrorCode(err) {
	case "DashboardNotExist", "ProjectNotExist":
		return true
	}
	return errs.IsProviderNotFound(err)
}

func dashboardAlreadyExistsError(err error) bool {
	if err == nil {
		return false
	}
	switch dashboardErrorCode(err) {
	case "DashboardAlreadyExist", "DashboardAlreadyExists":
		return true
	}
	message := strings.ToLower(dashboardErrorMessage(err))
	return strings.Contains(message, "dashboard") && strings.Contains(message, "already exist")
}

func dashboardNotFound(projectName, dashboardName string) error {
	id := fmt.Sprintf("%s:%s", projectName, dashboardName)
	return errs.WrapErrorf(errs.NotFoundErr("Dashboard", id), errs.NotFoundMsg, errs.AliyunLogGoSdkERROR)
}

func dashboardMarshalJSON(value interface{}) (string, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

func dashboardDecodeJSON(raw string) (interface{}, error) {
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	var value interface{}
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	var trailing interface{}
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, fmt.Errorf("unexpected trailing JSON data")
		}
		return nil, fmt.Errorf("invalid trailing JSON data: %w", err)
	}
	return value, nil
}

var dashboardChartComparisonDefaults = map[string]interface{}{
	"logstore":    "",
	"topic":       "",
	"query":       "",
	"start":       "",
	"end":         "",
	"displayName": "",
	"xPos":        json.Number("0"),
	"yPos":        json.Number("0"),
	"width":       json.Number("0"),
	"height":      json.Number("0"),
}

var (
	_ basetypes.ObjectTypable                    = dashboardChartType{}
	_ basetypes.ObjectValuable                   = dashboardChartValue{}
	_ basetypes.ObjectValuableWithSemanticEquals = dashboardChartValue{}
)

func dashboardChartObjectType() basetypes.ObjectType {
	return basetypes.ObjectType{AttrTypes: dashboardChartAttrTypes}
}

// dashboardChartType is the element type of the charts set. The API completes
// omitted JSON fields with empty strings and zero coordinates, so the whole
// chart element compares semantically. Keeping the JSON comparison at element
// level prevents the framework from correlating one attribute of a chart with
// a different chart in the set.
type dashboardChartType struct{}

func (t dashboardChartType) TerraformType(ctx context.Context) tftypes.Type {
	return dashboardChartObjectType().TerraformType(ctx)
}

func (t dashboardChartType) ValueFromTerraform(ctx context.Context, in tftypes.Value) (attr.Value, error) {
	attrValue, err := dashboardChartObjectType().ValueFromTerraform(ctx, in)
	if err != nil {
		return nil, err
	}
	objectValue, ok := attrValue.(basetypes.ObjectValue)
	if !ok {
		return nil, fmt.Errorf("unexpected value type of %T", attrValue)
	}
	return dashboardChartValue{ObjectValue: objectValue}, nil
}

func (t dashboardChartType) ValueType(ctx context.Context) attr.Value {
	return dashboardChartValue{}
}

func (t dashboardChartType) Equal(o attr.Type) bool {
	_, ok := o.(dashboardChartType)
	return ok
}

func (t dashboardChartType) String() string {
	return "dashboardChartType"
}

func (t dashboardChartType) AttributeTypes() map[string]attr.Type {
	return dashboardChartObjectType().AttributeTypes()
}

func (t dashboardChartType) WithAttributeTypes(typs map[string]attr.Type) attr.TypeWithAttributeTypes {
	return dashboardChartObjectType().WithAttributeTypes(typs)
}

func (t dashboardChartType) ApplyTerraform5AttributePathStep(step tftypes.AttributePathStep) (interface{}, error) {
	return dashboardChartObjectType().ApplyTerraform5AttributePathStep(step)
}

func (t dashboardChartType) ValueFromObject(ctx context.Context, in basetypes.ObjectValue) (basetypes.ObjectValuable, diag.Diagnostics) {
	return dashboardChartValue{ObjectValue: in}, nil
}

type dashboardChartValue struct {
	basetypes.ObjectValue
}

func (v dashboardChartValue) Type(ctx context.Context) attr.Type {
	return dashboardChartType{}
}

func (v dashboardChartValue) Equal(o attr.Value) bool {
	other, ok := o.(dashboardChartValue)
	if !ok {
		return false
	}
	return v.ObjectValue.Equal(other.ObjectValue)
}

func (v dashboardChartValue) ObjectSemanticEquals(ctx context.Context, otherValuable basetypes.ObjectValuable) (bool, diag.Diagnostics) {
	other, ok := otherValuable.(dashboardChartValue)
	if !ok || v.IsNull() || v.IsUnknown() || other.IsNull() || other.IsUnknown() {
		return false, nil
	}
	proposed := v.Attributes()
	prior := other.Attributes()
	for _, name := range []string{"title", "type"} {
		proposedValue, proposedOK := proposed[name].(types.String)
		priorValue, priorOK := prior[name].(types.String)
		if !proposedOK || !priorOK || proposedValue.IsNull() || proposedValue.IsUnknown() || priorValue.IsNull() || priorValue.IsUnknown() {
			return false, nil
		}
		if proposedValue.ValueString() != priorValue.ValueString() {
			return false, nil
		}
	}
	for _, name := range []string{"search", "display", "action"} {
		proposedValue, proposedOK := proposed[name].(types.String)
		priorValue, priorOK := prior[name].(types.String)
		if !proposedOK || !priorOK || !dashboardChartJSONFieldSemanticEqual(proposedValue, priorValue) {
			return false, nil
		}
	}
	return true, nil
}

func dashboardChartJSONFieldSemanticEqual(proposed, prior types.String) bool {
	if proposed.IsUnknown() || prior.IsUnknown() {
		return false
	}
	if proposed.IsNull() || prior.IsNull() {
		if proposed.IsNull() && prior.IsNull() {
			return true
		}
		other := proposed
		if proposed.IsNull() {
			other = prior
		}
		key, ok := dashboardChartJSONComparisonKey(other.ValueString())
		return ok && key == "{}"
	}
	return dashboardChartJSONSemanticallyEqual(proposed.ValueString(), prior.ValueString())
}

func dashboardChartJSONSemanticallyEqual(left, right string) bool {
	leftKey, ok := dashboardChartJSONComparisonKey(left)
	if !ok {
		return false
	}
	rightKey, ok := dashboardChartJSONComparisonKey(right)
	if !ok {
		return false
	}
	return leftKey == rightKey
}

func dashboardChartJSONComparisonKey(raw string) (string, bool) {
	decoded, err := dashboardDecodeJSON(strings.TrimSpace(raw))
	if err != nil {
		return "", false
	}
	object, ok := decoded.(map[string]interface{})
	if !ok {
		return "", false
	}
	if len(object) == 0 {
		return "{}", true
	}
	for key, defaultValue := range dashboardChartComparisonDefaults {
		if current, exists := object[key]; !exists || current == nil {
			object[key] = defaultValue
		}
	}
	dashboardStripEmptyOptionalJSON(object)
	if dashboardChartJSONIsEffectivelyEmpty("", object) {
		return "{}", true
	}
	encoded, err := dashboardMarshalJSON(object)
	if err != nil {
		return "", false
	}
	return encoded, true
}

func dashboardStripEmptyOptionalJSON(object map[string]interface{}) {
	for _, key := range []string{"logstore", "topic", "query", "start", "end", "dataSourceType", "displayName"} {
		if value, ok := object[key].(string); ok && value == "" {
			delete(object, key)
		}
	}
	for _, key := range []string{"chartQueries", "xAxis", "yAxis"} {
		if value, ok := object[key].([]interface{}); ok && len(value) == 0 {
			delete(object, key)
		}
	}
}

func dashboardChartJSONIsEffectivelyEmpty(field string, object map[string]interface{}) bool {
	if len(object) == 0 {
		return true
	}
	if field == "action" {
		return false
	}
	trimmed := make(map[string]interface{}, len(object))
	for key, value := range object {
		trimmed[key] = value
	}
	dashboardStripEmptyOptionalJSON(trimmed)
	for _, key := range []string{"xPos", "yPos", "width", "height"} {
		value, ok := trimmed[key]
		if !ok {
			continue
		}
		switch number := value.(type) {
		case json.Number:
			if parsed, err := number.Float64(); err == nil && parsed == 0 {
				delete(trimmed, key)
			}
		case float64:
			if number == 0 {
				delete(trimmed, key)
			}
		case int:
			if number == 0 {
				delete(trimmed, key)
			}
		}
	}
	return len(trimmed) == 0
}

func dashboardChartJSONStorageValue(field string, raw interface{}) (types.String, error) {
	emptyValue := types.StringValue("{}")
	if raw == nil {
		return types.StringNull(), fmt.Errorf("dashboard chart %s is required and must be a JSON object", field)
	}
	encoded, err := dashboardMarshalJSON(raw)
	if err != nil {
		return types.StringNull(), fmt.Errorf("dashboard chart %s is not a JSON object: %w", field, err)
	}
	decoded, err := dashboardDecodeJSON(encoded)
	if err != nil {
		return types.StringNull(), fmt.Errorf("dashboard chart %s is not a JSON object: %w", field, err)
	}
	object, ok := decoded.(map[string]interface{})
	if !ok {
		return types.StringNull(), fmt.Errorf("dashboard chart %s is %T, expected a JSON object", field, decoded)
	}
	if field != "action" {
		dashboardStripEmptyOptionalJSON(object)
	}
	if dashboardChartJSONIsEffectivelyEmpty(field, object) {
		return emptyValue, nil
	}
	stored, err := dashboardMarshalJSON(object)
	if err != nil {
		return types.StringNull(), fmt.Errorf("dashboard chart %s could not be re-encoded: %w", field, err)
	}
	return types.StringValue(stored), nil
}

func dashboardAttributeState(raw interface{}) (types.Map, error) {
	empty := types.MapValueMust(types.StringType, map[string]attr.Value{})
	if raw == nil {
		return empty, nil
	}
	object, ok := raw.(map[string]interface{})
	if !ok {
		return types.MapNull(types.StringType), fmt.Errorf("dashboard attribute is not an object")
	}
	if len(object) == 0 {
		return empty, nil
	}
	values := make(map[string]attr.Value, len(object))
	for key, value := range object {
		if stringValue, ok := value.(string); ok {
			values[key] = types.StringValue(stringValue)
			continue
		}
		encoded, err := dashboardMarshalJSON(value)
		if err != nil {
			return types.MapNull(types.StringType), fmt.Errorf("dashboard attribute[%q]: %w", key, err)
		}
		values[key] = types.StringValue(encoded)
	}
	return types.MapValueMust(types.StringType, values), nil
}

func dashboardExpandAttribute(attribute, stateAttribute types.Map, remoteAttribute map[string]interface{}) (map[string]interface{}, error) {
	result := map[string]interface{}{}
	if attribute.IsNull() || attribute.IsUnknown() {
		for key, value := range remoteAttribute {
			if stringValue, ok := value.(string); ok {
				result[key] = stringValue
				continue
			}
			encoded, err := dashboardMarshalJSON(value)
			if err != nil {
				return nil, fmt.Errorf("dashboard attribute[%q]: %w", key, err)
			}
			result[key] = encoded
		}
		return result, nil
	}
	var priorElements map[string]attr.Value
	if !stateAttribute.IsNull() && !stateAttribute.IsUnknown() {
		priorElements = stateAttribute.Elements()
	}
	for key, value := range attribute.Elements() {
		stringValue, ok := value.(types.String)
		if !ok || stringValue.IsNull() || stringValue.IsUnknown() {
			continue
		}
		current := stringValue.ValueString()
		if remoteAttribute != nil {
			if rawValue, exists := remoteAttribute[key]; exists && priorElements != nil {
				if priorValue, ok := priorElements[key].(types.String); ok && !priorValue.IsNull() && !priorValue.IsUnknown() && priorValue.ValueString() == current {
					if rawString, ok := rawValue.(string); ok {
						if rawString == current {
							result[key] = rawValue
							continue
						}
					} else if encoded, err := dashboardMarshalJSON(rawValue); err == nil && encoded == current {
						result[key] = current
						continue
					}
				}
			}
		}
		result[key] = current
	}
	return result, nil
}

func dashboardExpandCharts(charts types.Set) ([]interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics
	result := make([]interface{}, 0)
	if charts.IsNull() || charts.IsUnknown() {
		return result, diags
	}
	for index, element := range charts.Elements() {
		chartValue, ok := element.(dashboardChartValue)
		if !ok {
			diags.AddError(fmt.Sprintf("Invalid charts[%d]", index), fmt.Sprintf("unexpected chart element type %T", element))
			continue
		}
		attributes := chartValue.Attributes()
		title, _ := attributes["title"].(types.String)
		chartType, _ := attributes["type"].(types.String)
		chart := map[string]interface{}{
			"title": title.ValueString(),
			"type":  chartType.ValueString(),
		}
		for _, name := range []string{"search", "display", "action"} {
			object := map[string]interface{}{}
			fieldValue, _ := attributes[name].(types.String)
			if !fieldValue.IsNull() && !fieldValue.IsUnknown() {
				raw := strings.TrimSpace(fieldValue.ValueString())
				if raw != "" {
					decoded, err := dashboardDecodeJSON(raw)
					if err != nil {
						diags.AddError(fmt.Sprintf("Invalid charts[%d].%s JSON", index, name), err.Error())
						continue
					}
					decodedObject, ok := decoded.(map[string]interface{})
					if !ok {
						diags.AddError(fmt.Sprintf("Invalid charts[%d].%s JSON", index, name), fmt.Sprintf("%s must be a JSON object.", name))
						continue
					}
					object = decodedObject
				}
			}
			chart[name] = object
		}
		result = append(result, chart)
	}
	return result, diags
}

func dashboardChartsState(raw interface{}) (types.Set, error) {
	empty := types.SetValueMust(dashboardChartType{}, []attr.Value{})
	if raw == nil {
		return empty, fmt.Errorf("dashboard charts is required and must be a list")
	}
	items, ok := raw.([]interface{})
	if !ok {
		return empty, fmt.Errorf("dashboard charts is not a list")
	}
	values := make([]attr.Value, 0, len(items))
	for _, item := range items {
		chart, ok := item.(map[string]interface{})
		if !ok {
			return empty, fmt.Errorf("dashboard chart element is not an object")
		}
		title, ok := chart["title"].(string)
		if !ok || title == "" {
			return empty, fmt.Errorf("dashboard chart title is not a non-empty string")
		}
		chartType, ok := chart["type"].(string)
		if !ok || chartType == "" {
			return empty, fmt.Errorf("dashboard chart type is not a non-empty string")
		}
		search, err := dashboardChartJSONStorageValue("search", chart["search"])
		if err != nil {
			return empty, fmt.Errorf("dashboard chart %q: %w", title, err)
		}
		display, err := dashboardChartJSONStorageValue("display", chart["display"])
		if err != nil {
			return empty, fmt.Errorf("dashboard chart %q: %w", title, err)
		}
		action, err := dashboardChartJSONStorageValue("action", chart["action"])
		if err != nil {
			return empty, fmt.Errorf("dashboard chart %q: %w", title, err)
		}
		values = append(values, dashboardChartValue{ObjectValue: types.ObjectValueMust(dashboardChartAttrTypes, map[string]attr.Value{
			"title":   types.StringValue(title),
			"type":    types.StringValue(chartType),
			"search":  search,
			"display": display,
			"action":  action,
		})})
	}
	return types.SetValueMust(dashboardChartType{}, values), nil
}

func dashboardValidateResponse(dashboardName string, object map[string]interface{}) error {
	responseDashboardName, ok := object["dashboardName"].(string)
	if !ok || responseDashboardName == "" {
		return fmt.Errorf("dashboardName must be a non-empty string; got %#v", object["dashboardName"])
	}
	if responseDashboardName != dashboardName {
		return fmt.Errorf("dashboardName is %q, expected %q", responseDashboardName, dashboardName)
	}
	if _, ok := object["displayName"].(string); !ok {
		return fmt.Errorf("displayName is %T, expected a string", object["displayName"])
	}
	if rawDescription, exists := object["description"]; exists && rawDescription != nil {
		if _, ok := rawDescription.(string); !ok {
			return fmt.Errorf("description is %T, expected a string", rawDescription)
		}
	}
	if _, err := dashboardAttributeState(object["attribute"]); err != nil {
		return err
	}
	if _, err := dashboardChartsState(object["charts"]); err != nil {
		return err
	}
	return nil
}

func dashboardState(id, projectName, dashboardName string, object map[string]interface{}, timeoutsValue timeouts.Value) (dashboardResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	if err := dashboardValidateResponse(dashboardName, object); err != nil {
		diags.AddError(fmt.Sprintf("Reading %s: invalid GetDashboard response", dashboardTypeName), err.Error())
		return dashboardResourceModel{}, diags
	}
	attribute, err := dashboardAttributeState(object["attribute"])
	if err != nil {
		diags.AddError(fmt.Sprintf("Reading %s: invalid attribute in GetDashboard response", dashboardTypeName), err.Error())
		return dashboardResourceModel{}, diags
	}
	model := dashboardResourceModel{
		Id:            types.StringValue(id),
		Timeouts:      timeoutsValue,
		ProjectName:   types.StringValue(projectName),
		DashboardName: types.StringValue(object["dashboardName"].(string)),
		DisplayName:   types.StringValue(object["displayName"].(string)),
		Description:   types.StringValue(""),
		Attribute:     attribute,
	}
	if rawDescription, exists := object["description"]; exists && rawDescription != nil {
		model.Description = types.StringValue(rawDescription.(string))
	}
	charts, err := dashboardChartsState(object["charts"])
	if err != nil {
		diags.AddError(fmt.Sprintf("Reading %s: invalid charts in GetDashboard response", dashboardTypeName), err.Error())
		return model, diags
	}
	model.Charts = charts
	return model, diags
}

func (r *dashboardResource) dashboardRequestBody(ctx context.Context, projectName, dashboardName string, displayName, description types.String, attribute, stateAttribute types.Map, charts types.Set, remoteObject map[string]interface{}) (string, diag.Diagnostics) {
	var diags diag.Diagnostics
	if remoteObject != nil {
		if err := dashboardValidateResponse(dashboardName, remoteObject); err != nil {
			diags.AddError(fmt.Sprintf("Building %s request body: invalid GetDashboard pre-read response", dashboardTypeName), err.Error())
			return "", diags
		}
	}
	descriptionValue := description.ValueString()
	if description.IsNull() || description.IsUnknown() {
		descriptionValue = ""
		if remoteDescription, ok := remoteObject["description"].(string); ok {
			descriptionValue = remoteDescription
		}
	}
	attributeValue, err := dashboardExpandAttribute(attribute, stateAttribute, dashboardRawAttribute(remoteObject))
	if err != nil {
		diags.AddError(fmt.Sprintf("Building %s request body", dashboardTypeName), err.Error())
		return "", diags
	}
	payload := map[string]interface{}{
		"dashboardName": dashboardName,
		"displayName":   displayName.ValueString(),
		"description":   descriptionValue,
		"attribute":     attributeValue,
	}
	chartsValue, chartDiags := dashboardExpandCharts(charts)
	diags.Append(chartDiags...)
	if diags.HasError() {
		return "", diags
	}
	payload["charts"] = chartsValue
	body, err := dashboardMarshalJSON(payload)
	if err != nil {
		diags.AddError(fmt.Sprintf("Building %s request body", dashboardTypeName), err.Error())
		return "", diags
	}
	logs.AddDebug("Dashboard", payload, map[string]interface{}{"project": projectName})
	return body, diags
}

func (r *dashboardResource) describeDashboard(ctx context.Context, projectName, dashboardName string, timeout time.Duration) (map[string]interface{}, error) {
	id := fmt.Sprintf("%s:%s", projectName, dashboardName)
	raw, err := helper.RetryWithPolicy(ctx, timeout, dashboardReadPolicy, func() (string, error) {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		response, callErr := r.Meta().WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
			return slsClient.GetDashboardString(projectName, dashboardName)
		})
		if callErr != nil {
			return "", dashboardNormalizeError(callErr)
		}
		content, _ := response.(string)
		return content, nil
	})
	if err != nil {
		if dashboardIsNotFound(err) {
			return nil, dashboardNotFound(projectName, dashboardName)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetDashboard", errs.AliyunLogGoSdkERROR)
	}
	content := strings.TrimSpace(raw)
	if content == "" {
		return nil, errs.WrapErrorf(fmt.Errorf("GetDashboard returned an empty response body"), errs.DefaultErrorMsg, id, "GetDashboard", errs.AliyunLogGoSdkERROR)
	}
	decoded, decodeErr := dashboardDecodeJSON(content)
	if decodeErr != nil {
		return nil, errs.WrapErrorf(decodeErr, errs.DefaultErrorMsg, id, "GetDashboard", errs.AliyunLogGoSdkERROR)
	}
	object, ok := decoded.(map[string]interface{})
	if !ok {
		return nil, errs.WrapErrorf(fmt.Errorf("GetDashboard returned a non-object response"), errs.DefaultErrorMsg, id, "GetDashboard", errs.AliyunLogGoSdkERROR)
	}
	if len(object) == 0 {
		return nil, errs.WrapErrorf(fmt.Errorf("GetDashboard returned an empty JSON object"), errs.DefaultErrorMsg, id, "GetDashboard", errs.AliyunLogGoSdkERROR)
	}
	if err := dashboardValidateResponse(dashboardName, object); err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetDashboard", errs.AliyunLogGoSdkERROR)
	}
	logs.AddDebug("GetDashboard", object, map[string]string{"project": projectName, "dashboard_name": dashboardName})
	return object, nil
}

func dashboardRawAttribute(object map[string]interface{}) map[string]interface{} {
	if object == nil {
		return nil
	}
	attribute, _ := object["attribute"].(map[string]interface{})
	return attribute
}

func (r *dashboardResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan dashboardResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createTimeout, timeoutDiags := plan.Timeouts.Create(ctx, dashboardDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationCtx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()
	deadline, _ := operationCtx.Deadline()

	resp.Diagnostics.Append(dashboardAttributeNullElementDiags(plan.Attribute)...)
	if resp.Diagnostics.HasError() {
		return
	}

	projectName := plan.ProjectName.ValueString()
	dashboardName := plan.DashboardName.ValueString()
	id := fmt.Sprintf("%s:%s", projectName, dashboardName)

	body, bodyDiags := r.dashboardRequestBody(ctx, projectName, dashboardName, plan.DisplayName, plan.Description, plan.Attribute, types.MapNull(types.StringType), plan.Charts, nil)
	resp.Diagnostics.Append(bodyDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := helper.RetryWithPolicy(operationCtx, time.Until(deadline), dashboardCreatePolicy, func() (string, error) {
		if err := operationCtx.Err(); err != nil {
			return "", err
		}
		_, callErr := r.Meta().WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
			return nil, slsClient.CreateDashboardString(projectName, body)
		})
		return "", dashboardNormalizeError(callErr)
	})
	if err != nil {
		if dashboardAlreadyExistsError(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: dashboard already exists", dashboardTypeName),
				fmt.Sprintf("The dashboard %s already exists in project %s. %s does not take over or modify an existing dashboard when creating a resource, so the existing dashboard was left unchanged. Import the existing dashboard with `terraform import %s.<name> %s` to manage it, or choose a different `dashboard_name`. %s",
					id, projectName, dashboardTypeName, dashboardTypeName, id, errs.WrapErrorf(err, errs.DefaultErrorMsg, dashboardTypeName, "CreateDashboard", errs.AliyunLogGoSdkERROR).Error()),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateDashboard", dashboardTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, dashboardTypeName, "CreateDashboard", errs.AliyunLogGoSdkERROR).Error(),
		)
		return
	}

	object, err := r.describeDashboard(operationCtx, projectName, dashboardName, time.Until(deadline))
	if err != nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading after create", dashboardTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetDashboard", errs.AliyunLogGoSdkERROR).Error(),
		)
		return
	}
	model, stateDiags := dashboardState(id, projectName, dashboardName, object, plan.Timeouts)
	if stateDiags.HasError() {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
	}
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *dashboardResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state dashboardResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		resp.State.RemoveResource(ctx)
		return
	}
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: invalid resource ID", dashboardTypeName),
			fmt.Sprintf("The resource ID must format as <project_name>:<dashboard_name>, got %q.", id),
		)
		return
	}
	projectName, dashboardName := parts[0], parts[1]
	object, err := r.describeDashboard(ctx, projectName, dashboardName, dashboardDefaultTimeout)
	if err != nil {
		if dashboardIsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetDashboard", dashboardTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetDashboard", errs.AliyunLogGoSdkERROR).Error(),
		)
		return
	}
	model, stateDiags := dashboardState(id, projectName, dashboardName, object, state.Timeouts)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *dashboardResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan dashboardResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state dashboardResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	updateTimeout, timeoutDiags := plan.Timeouts.Update(ctx, dashboardDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationCtx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()
	deadline, _ := operationCtx.Deadline()

	resp.Diagnostics.Append(dashboardAttributeNullElementDiags(plan.Attribute)...)
	if resp.Diagnostics.HasError() {
		return
	}

	projectName := plan.ProjectName.ValueString()
	dashboardName := plan.DashboardName.ValueString()
	id := fmt.Sprintf("%s:%s", projectName, dashboardName)

	remoteObject, err := r.describeDashboard(operationCtx, projectName, dashboardName, time.Until(deadline))
	if err != nil {
		if dashboardIsNotFound(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: dashboard not found", dashboardTypeName),
				fmt.Sprintf("The dashboard %s no longer exists (or its parent project was deleted), so the update could not be applied. Refresh the Terraform state or remove the resource from the configuration to recreate it. %s", id, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetDashboard", errs.AliyunLogGoSdkERROR).Error()),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading before update", dashboardTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetDashboard", errs.AliyunLogGoSdkERROR).Error(),
		)
		return
	}

	body, bodyDiags := r.dashboardRequestBody(ctx, projectName, dashboardName, plan.DisplayName, plan.Description, plan.Attribute, state.Attribute, plan.Charts, remoteObject)
	resp.Diagnostics.Append(bodyDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err = helper.RetryWithPolicy(operationCtx, time.Until(deadline), dashboardWritePolicy, func() (string, error) {
		if err := operationCtx.Err(); err != nil {
			return "", err
		}
		_, callErr := r.Meta().WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
			return nil, slsClient.UpdateDashboardString(projectName, dashboardName, body)
		})
		return "", dashboardNormalizeError(callErr)
	})
	if err != nil {
		if dashboardIsNotFound(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: dashboard not found", dashboardTypeName),
				fmt.Sprintf("The dashboard %s no longer exists (or its parent project was deleted), so the update could not be applied. Refresh the Terraform state or remove the resource from the configuration to recreate it. %s", id, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "UpdateDashboard", errs.AliyunLogGoSdkERROR).Error()),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateDashboard", dashboardTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "UpdateDashboard", errs.AliyunLogGoSdkERROR).Error(),
		)
		return
	}

	object, err := r.describeDashboard(operationCtx, projectName, dashboardName, time.Until(deadline))
	if err != nil {
		if dashboardIsNotFound(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: dashboard not found after update", dashboardTypeName),
				fmt.Sprintf("The dashboard %s disappeared while reading it back after the update. Refresh the Terraform state or remove the resource from the configuration to recreate it. %s", id, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetDashboard", errs.AliyunLogGoSdkERROR).Error()),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading after update", dashboardTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetDashboard", errs.AliyunLogGoSdkERROR).Error(),
		)
		return
	}
	model, stateDiags := dashboardState(id, projectName, dashboardName, object, plan.Timeouts)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *dashboardResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state dashboardResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	parts, err := helper.ParseResourceId(state.Id.ValueString(), 2)
	if err != nil || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: invalid resource ID", dashboardTypeName),
			fmt.Sprintf("The resource ID must format as <project_name>:<dashboard_name>, got %q.", state.Id.ValueString()),
		)
		return
	}
	projectName, dashboardName := parts[0], parts[1]
	id := state.Id.ValueString()

	deleteTimeout, timeoutDiags := state.Timeouts.Delete(ctx, dashboardDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationCtx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()
	deadline, _ := operationCtx.Deadline()

	_, err = helper.RetryWithPolicy(operationCtx, time.Until(deadline), dashboardWritePolicy, func() (string, error) {
		if err := operationCtx.Err(); err != nil {
			return "", err
		}
		_, callErr := r.Meta().WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
			return nil, slsClient.DeleteDashboard(projectName, dashboardName)
		})
		callErr = dashboardNormalizeError(callErr)
		if dashboardIsNotFound(callErr) {
			return "", nil
		}
		return "", callErr
	})
	if err != nil {
		if dashboardIsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteDashboard", dashboardTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DeleteDashboard", errs.AliyunLogGoSdkERROR).Error(),
		)
	}
}

func (r *dashboardResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := helper.ParseResourceId(req.ID, 2)
	if err != nil || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: invalid resource ID", dashboardTypeName),
			fmt.Sprintf("The import ID must format as <project_name>:<dashboard_name>, got %q.", req.ID),
		)
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
