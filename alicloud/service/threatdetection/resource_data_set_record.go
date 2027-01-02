package threatdetection

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"net"
	"net/url"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	dataSetRecordTypeName = "alicloud_threat_detection_data_set_record"

	// Dataset records live in the cloud-siem product. The 2024-12-12 API is the
	// only version that exposes CreateDataSetRecord/ListDataSetRecords/DeleteDataSetRecord.
	dataSetRecordProduct    = "cloud-siem"
	dataSetRecordAPIVersion = "2024-12-12"

	// ListDataSetRecords rejects a request without Lang (400 "The specified Lang
	// can not be empty."), so an unset lang argument uses this default.
	dataSetRecordLang = "zh"

	// ListDataSetRecords caps PageSize at 100.
	dataSetRecordPageSize = 100

	// Guards a pagination that never terminates on a full page.
	dataSetRecordMaxPages = 200

	dataSetRecordReadTimeout    = 5 * time.Minute
	dataSetRecordDefaultTimeout = 5 * time.Minute
)

var (
	errDataSetRecordCreateOutcomeUnknown                                            = stderrors.New("an earlier create attempt had an unknown outcome")
	_                                    resource.Resource                          = &dataSetRecordResource{}
	_                                    resource.ResourceWithImportState           = &dataSetRecordResource{}
	_                                    resource.ResourceWithModifyPlan            = &dataSetRecordResource{}
	_                                    basetypes.StringTypable                    = dataSetRecordValuesType{}
	_                                    basetypes.StringValuable                   = dataSetRecordValuesValue{}
	_                                    basetypes.StringValuableWithSemanticEquals = dataSetRecordValuesValue{}
	_                                    validator.String                           = dataSetRecordValuesValidator{}
)

func NewDataSetRecordResource() resource.Resource {
	return &dataSetRecordResource{}
}

type dataSetRecordResource struct {
	fwadapt.ResourceBase
}

type dataSetRecordResourceModel struct {
	Id                  types.String             `tfsdk:"id"`
	Timeouts            timeouts.Value           `tfsdk:"timeouts"`
	DataSetId           types.String             `tfsdk:"data_set_id"`
	DataSetRecordId     types.String             `tfsdk:"data_set_record_id"`
	DataSetRecordValues dataSetRecordValuesValue `tfsdk:"data_set_record_values"`
	Lang                types.String             `tfsdk:"lang"`
}

// dataSetRecordValuesType is the custom string type of data_set_record_values.
// It exists so the value can report semantic equality: the server returns the
// record values as its own canonical JSON text, which can differ from the
// configured document (key order, whitespace) without describing a different
// record. Without semantic equality the ForceNew attribute would plan a
// replacement on every run.
type dataSetRecordValuesType struct {
	basetypes.StringType
}

func (t dataSetRecordValuesType) Equal(o attr.Type) bool {
	other, ok := o.(dataSetRecordValuesType)
	if !ok {
		return false
	}
	return t.StringType.Equal(other.StringType)
}

func (t dataSetRecordValuesType) String() string {
	return "dataSetRecordValuesType"
}

func (t dataSetRecordValuesType) ValueFromString(ctx context.Context, in basetypes.StringValue) (basetypes.StringValuable, diag.Diagnostics) {
	return dataSetRecordValuesValue{StringValue: in}, nil
}

func (t dataSetRecordValuesType) ValueFromTerraform(ctx context.Context, in tftypes.Value) (attr.Value, error) {
	attrValue, err := t.StringType.ValueFromTerraform(ctx, in)
	if err != nil {
		return nil, err
	}
	stringValue, ok := attrValue.(basetypes.StringValue)
	if !ok {
		return nil, fmt.Errorf("unexpected value type of %T", attrValue)
	}
	return dataSetRecordValuesValue{StringValue: stringValue}, nil
}

func (t dataSetRecordValuesType) ValueType(ctx context.Context) attr.Value {
	return dataSetRecordValuesValue{}
}

type dataSetRecordValuesValue struct {
	basetypes.StringValue
}

func (v dataSetRecordValuesValue) Type(ctx context.Context) attr.Type {
	return dataSetRecordValuesType{}
}

func (v dataSetRecordValuesValue) Equal(o attr.Value) bool {
	other, ok := o.(dataSetRecordValuesValue)
	if !ok {
		return false
	}
	return v.StringValue.Equal(other.StringValue)
}

// StringSemanticEquals reports whether the two documents describe the same
// record values, ignoring key order and whitespace.
func (v dataSetRecordValuesValue) StringSemanticEquals(ctx context.Context, newValuable basetypes.StringValuable) (bool, diag.Diagnostics) {
	newValue, ok := newValuable.(dataSetRecordValuesValue)
	if !ok || v.IsNull() || v.IsUnknown() || newValue.IsNull() || newValue.IsUnknown() {
		return false, nil
	}
	return dataSetRecordValuesEquivalent(v.ValueString(), newValue.ValueString()), nil
}

func newDataSetRecordValuesValue(values string) dataSetRecordValuesValue {
	return dataSetRecordValuesValue{StringValue: basetypes.NewStringValue(values)}
}

// dataSetRecordValuesEquivalent ignores JSON object key order, whitespace and
// numeric spelling while comparing all numbers by exact mathematical value.
func dataSetRecordValuesEquivalent(a, b string) bool {
	if a == b {
		return true
	}
	decode := func(raw string) (interface{}, bool) {
		decoder := json.NewDecoder(strings.NewReader(raw))
		decoder.UseNumber()
		var value interface{}
		if err := decoder.Decode(&value); err != nil {
			return nil, false
		}
		var trailing interface{}
		if err := decoder.Decode(&trailing); !stderrors.Is(err, io.EOF) {
			return nil, false
		}
		return value, true
	}
	av, ok := decode(a)
	if !ok {
		return false
	}
	bv, ok := decode(b)
	return ok && dataSetRecordJSONValuesEqual(av, bv)
}

func dataSetRecordJSONValuesEqual(a, b interface{}) bool {
	switch av := a.(type) {
	case json.Number:
		bv, ok := b.(json.Number)
		if !ok {
			return false
		}
		ar, aok := new(big.Rat).SetString(av.String())
		br, bok := new(big.Rat).SetString(bv.String())
		return aok && bok && ar.Cmp(br) == 0
	case map[string]interface{}:
		bv, ok := b.(map[string]interface{})
		if !ok || len(av) != len(bv) {
			return false
		}
		for key, aValue := range av {
			bValue, exists := bv[key]
			if !exists || !dataSetRecordJSONValuesEqual(aValue, bValue) {
				return false
			}
		}
		return true
	case []interface{}:
		bv, ok := b.([]interface{})
		if !ok || len(av) != len(bv) {
			return false
		}
		for i := range av {
			if !dataSetRecordJSONValuesEqual(av[i], bv[i]) {
				return false
			}
		}
		return true
	default:
		return reflect.DeepEqual(a, b)
	}
}

// dataSetRecordValuesValidator rejects a value that is not a JSON object at plan
// time, so a malformed document fails locally instead of after the write.
type dataSetRecordValuesValidator struct{}

func (dataSetRecordValuesValidator) Description(context.Context) string {
	return "must be a JSON object string; the target dataset validates its primary-key field during creation"
}

func (v dataSetRecordValuesValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (dataSetRecordValuesValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if err := validateDataSetRecordValuesObject(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid data_set_record_values", err.Error())
	}
}

func validateDataSetRecordValuesObject(raw string) error {
	var document map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &document); err != nil {
		return fmt.Errorf("data_set_record_values must be a JSON object string: %w", err)
	}
	if document == nil {
		return fmt.Errorf("data_set_record_values must be a JSON object, not null")
	}
	return nil
}

type dataSetRecordValuesRequiresReplace struct{}

func (m dataSetRecordValuesRequiresReplace) Description(context.Context) string {
	return "replace the record only when the JSON document changes semantically"
}

func (m dataSetRecordValuesRequiresReplace) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m dataSetRecordValuesRequiresReplace) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() || req.PlanValue.Equal(req.StateValue) {
		return
	}
	if req.PlanValue.IsNull() || req.StateValue.IsNull() || req.StateValue.IsUnknown() {
		return
	}
	// Match RequiresReplace for unknown updates so saved and final plans keep the same action.
	if req.PlanValue.IsUnknown() {
		resp.RequiresReplace = true
		return
	}
	if dataSetRecordValuesEquivalent(req.PlanValue.ValueString(), req.StateValue.ValueString()) {
		resp.PlanValue = req.StateValue
		return
	}
	resp.RequiresReplace = true
}

func (r *dataSetRecordResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = dataSetRecordTypeName
}

func (r *dataSetRecordResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Threat Detection dataset record resource.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the dataset record, in the format `<data_set_id>:<data_set_record_id>`.",
			},
			"data_set_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the dataset that contains the record. Changing this value creates a new record.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"data_set_record_values": schema.StringAttribute{
				CustomType:  dataSetRecordValuesType{},
				Required:    true,
				Description: "The record values, as a JSON object string matching the target dataset fields. The service validates the primary-key field during creation. Changing the values creates a new record.",
				PlanModifiers: []planmodifier.String{
					dataSetRecordValuesRequiresReplace{},
				},
				Validators: []validator.String{
					dataSetRecordValuesValidator{},
				},
			},
			"data_set_record_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the record, which is the primary-key value of the record.",
			},
			"lang": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The language of the API response messages. Valid values: `zh` and `en`. Defaults to `zh`. It is sent as `Lang` on the create, read and delete requests. Removing the argument keeps the previously configured value.",
				Validators: []validator.String{
					stringvalidator.OneOf("zh", "en"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *dataSetRecordResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var plan, state dataSetRecordResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.DataSetId.IsNull() || plan.DataSetId.IsUnknown() || state.DataSetId.IsNull() || state.DataSetId.IsUnknown() ||
		plan.DataSetRecordValues.IsNull() || plan.DataSetRecordValues.IsUnknown() || state.DataSetRecordValues.IsNull() || state.DataSetRecordValues.IsUnknown() {
		return
	}
	if plan.DataSetId.ValueString() != state.DataSetId.ValueString() ||
		!dataSetRecordValuesEquivalent(plan.DataSetRecordValues.ValueString(), state.DataSetRecordValues.ValueString()) {
		return
	}
	if plan.Id.IsUnknown() {
		plan.Id = state.Id
	}
	if plan.DataSetRecordId.IsUnknown() {
		plan.DataSetRecordId = state.DataSetRecordId
	}
	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

func (r *dataSetRecordResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan dataSetRecordResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, dataSetRecordDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	dataSetId := plan.DataSetId.ValueString()
	lang := dataSetRecordEffectiveLang(plan.Lang)
	action := "CreateDataSetRecord"
	request := map[string]interface{}{
		"Lang":                lang,
		"DataSetId":           dataSetId,
		"DataSetRecordValues": plan.DataSetRecordValues.ValueString(),
		"ClientToken":         helper.BuildClientToken(action),
	}

	attemptTimeout := operationTimeout / 2
	if attemptTimeout <= 0 {
		attemptTimeout = operationTimeout
	}
	attemptCtx, attemptCancel := context.WithTimeout(opCtx, attemptTimeout)
	response, err := dataSetRecordCall(attemptCtx, r.Meta(), action, request, dataSetRecordTypeName, attemptTimeout, helper.DefaultWritePolicy())
	attemptCancel()
	if err != nil {
		if !dataSetRecordCreateOutcomeUnknown(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling %s", dataSetRecordTypeName, action),
				err.Error()+dataSetRecordRecoveryHint(dataSetId),
			)
			return
		}
		recordId, recoveryErr := dataSetRecordRecoverCreate(opCtx, r.Meta(), action, request, operationTimeout)
		if recoveryErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: recovering %s", dataSetRecordTypeName, action),
				fmt.Sprintf("%s; %s%s", err, recoveryErr, dataSetRecordRecoveryHint(dataSetId)),
			)
			return
		}
		dataSetRecordKeepRecoveredCreate(ctx, resp, plan, dataSetId, recordId, err.Error())
		return
	}
	recordId, _ := response["Data"].(string)
	if recordId == "" {
		recoveredId, recoveryErr := dataSetRecordRecoverCreate(opCtx, r.Meta(), action, request, operationTimeout)
		if recoveryErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: parsing the record ID from %s response", dataSetRecordTypeName, action),
				fmt.Sprintf("the response contains no record primary-key value, response: %v; %s%s", tfclient.RedactLogValue(response), recoveryErr, dataSetRecordRecoveryHint(dataSetId)),
			)
			return
		}
		dataSetRecordKeepRecoveredCreate(ctx, resp, plan, dataSetId, recoveredId, fmt.Sprintf("the %s response contains no record primary-key value", action))
		return
	}

	id := dataSetRecordId(dataSetId, recordId)
	// The create response carries the primary-key value, which is the record
	// identity, so the state is written even if the listing lags. A refresh then
	// uses the listing and fills the canonical values.
	model := dataSetRecordStateFromPlan(plan, dataSetId, recordId)
	if object, findErr := dataSetRecordFindWithLang(opCtx, r.Meta(), dataSetId, recordId, lang); findErr == nil {
		model = dataSetRecordState(object, dataSetId, recordId, &plan)
	} else if !errs.IsProviderNotFound(findErr) {
		// The create response already returned the record identity, so keep the
		// resource in state and let the next refresh reconcile instead of
		// orphaning a record that exists.
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Creating %s: reading back %s", dataSetRecordTypeName, id),
			fmt.Sprintf("the record was created but the read-back failed; the planned values stay in state until the next refresh: %s", findErr),
		)
	}
	model.Id = types.StringValue(id)
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// dataSetRecordCreateOutcomeUnknown distinguishes a rejected write from a write
// whose result could not be observed. Only the latter may replay the request.
func dataSetRecordCreateOutcomeUnknown(err error) bool {
	for err != nil {
		if stderrors.Is(err, errDataSetRecordCreateOutcomeUnknown) {
			return true
		}
		if stderrors.Is(err, tfclient.ErrRpcRequestNotSent) || stderrors.Is(err, tfclient.ErrRpcRejectedResponse) {
			return false
		}
		var sdkErr *tea.SDKError
		if stderrors.As(err, &sdkErr) {
			status := tea.IntValue(sdkErr.StatusCode)
			return status >= 500 && status < 600
		}
		if stderrors.Is(err, tfclient.ErrUnreadableResponse) || stderrors.Is(err, context.DeadlineExceeded) || stderrors.Is(err, context.Canceled) || stderrors.Is(err, io.EOF) {
			return true
		}
		var urlErr *url.Error
		if stderrors.As(err, &urlErr) {
			return true
		}
		var opErr *net.OpError
		if stderrors.As(err, &opErr) {
			return true
		}
		if e, ok := err.(*errs.ComplexError); ok {
			err = e.Cause
			continue
		}
		return strings.Contains(strings.ToLower(err.Error()), "timeout while waiting for state to become")
	}
	return false
}

// dataSetRecordRecoverCreate accepts identity only from an identical
// ClientToken replay. A matching list row cannot prove which writer created it.
func dataSetRecordRecoverCreate(ctx context.Context, client *tfclient.AliyunClient, action string, request map[string]interface{}, timeout time.Duration) (string, error) {
	policy := helper.DefaultWritePolicy().WithExtraRetryable(dataSetRecordCreateOutcomeUnknown)
	response, replayErr := dataSetRecordCall(ctx, client, action, request, dataSetRecordTypeName, timeout, policy)
	if replayErr != nil {
		return "", fmt.Errorf("same-ClientToken replay failed without authoritative record identity: %w", replayErr)
	}
	if recordId, _ := response["Data"].(string); recordId != "" {
		return recordId, nil
	}
	return "", fmt.Errorf("the same-ClientToken replay response contains no record primary-key value")
}

func dataSetRecordKeepRecoveredCreate(ctx context.Context, resp *resource.CreateResponse, plan dataSetRecordResourceModel, dataSetId, recordId, cause string) {
	model := dataSetRecordStateFromPlan(plan, dataSetId, recordId)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
	resp.Diagnostics.AddError(
		fmt.Sprintf("Creating %s: recovered record identity", dataSetRecordTypeName),
		fmt.Sprintf("%s. The provider recovered record ID %q and kept it in state so Terraform can continue managing or destroying the resource instead of leaving an unmanaged record", cause, recordId),
	)
}

func (r *dataSetRecordResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state dataSetRecordResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	dataSetId, recordId, err := dataSetRecordIdParts(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing the resource ID", dataSetRecordTypeName),
			err.Error(),
		)
		return
	}

	readCtx, cancel := context.WithTimeout(ctx, dataSetRecordReadTimeout)
	defer cancel()
	lang := dataSetRecordEffectiveLang(state.Lang)
	object, err := dataSetRecordFindWithLang(readCtx, r.Meta(), dataSetId, recordId, lang)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: %s", dataSetRecordTypeName, state.Id.ValueString()),
			err.Error(),
		)
		return
	}

	model := dataSetRecordState(object, dataSetId, recordId, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *dataSetRecordResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state dataSetRecordResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// The record data arguments force a new record, so Update only handles
	// timeouts and lang edits. Computed identity can be unknown in this plan,
	// so use the immutable prior-state identity for the read-back.
	dataSetId, recordId, err := dataSetRecordIdParts(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: parsing the resource ID", dataSetRecordTypeName),
			err.Error(),
		)
		return
	}
	readCtx, cancel := context.WithTimeout(ctx, dataSetRecordReadTimeout)
	defer cancel()
	lang := dataSetRecordEffectiveLang(plan.Lang)
	object, err := dataSetRecordFindWithLang(readCtx, r.Meta(), dataSetId, recordId, lang)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: the record is gone", dataSetRecordTypeName),
				fmt.Sprintf("The record behind ID %s no longer exists, so there is nothing to update. Refresh the state and apply again to recreate the record before changing its timeouts.", state.Id.ValueString()),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading %s", dataSetRecordTypeName, state.Id.ValueString()),
			err.Error(),
		)
		return
	}
	model := dataSetRecordState(object, dataSetId, recordId, &plan)
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *dataSetRecordResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state dataSetRecordResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	dataSetId, recordId, err := dataSetRecordIdParts(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: parsing the resource ID", dataSetRecordTypeName),
			err.Error(),
		)
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, dataSetRecordDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	recordIds, err := json.Marshal([]string{recordId})
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: encoding the record ID", dataSetRecordTypeName),
			err.Error(),
		)
		return
	}
	lang := dataSetRecordEffectiveLang(state.Lang)
	action := "DeleteDataSetRecord"
	request := map[string]interface{}{
		"Lang":             lang,
		"DataSetId":        dataSetId,
		"DataSetRecordIds": string(recordIds),
		"RegionId":         dataSetRecordRegion(r.Meta().RegionId),
	}
	if _, err := dataSetRecordCall(opCtx, r.Meta(), action, request, dataSetRecordTypeName, operationTimeout, helper.DefaultWritePolicy()); err != nil {
		// A deleted parent dataset makes the delete fail with a generic
		// no-permission error instead of a not-found error, so confirm the
		// record is really gone before treating the delete as complete. A
		// genuine permission failure leaves the record visible and is reported.
		exists, verifyErr := dataSetRecordExists(opCtx, r.Meta(), dataSetId, recordId, lang)
		if verifyErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling %s", dataSetRecordTypeName, action),
				fmt.Sprintf("%s; verifying whether the record still exists: %s", err, verifyErr),
			)
			return
		}
		if exists {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling %s", dataSetRecordTypeName, action),
				err.Error(),
			)
			return
		}
	}

	// The delete may be asynchronous: return only once the listing no longer
	// reports the record.
	policy := helper.DefaultReadPolicy().WithExtraRetryable(func(err error) bool {
		return strings.Contains(err.Error(), "still exists")
	})
	err = helper.Retry(opCtx, operationTimeout, policy, func() error {
		if err := opCtx.Err(); err != nil {
			return err
		}
		_, err := dataSetRecordFindWithLang(opCtx, r.Meta(), dataSetId, recordId, lang)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				return nil
			}
			return err
		}
		return fmt.Errorf("dataset record %s:%s still exists", dataSetId, recordId)
	})
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the record to disappear", dataSetRecordTypeName),
			err.Error(),
		)
	}
}

func (r *dataSetRecordResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// dataSetRecordCall issues one cloud-siem RPC action through the shared retrying
// path with the lifecycle context. Business parameters go in the body slot.
func dataSetRecordCall(ctx context.Context, client *tfclient.AliyunClient, action string, body map[string]interface{}, invoker string, timeout time.Duration, policy helper.RetryPolicy) (map[string]interface{}, error) {
	var attempted atomic.Bool
	var lastAttemptDefinite atomic.Bool
	var unknownOutcome atomic.Bool
	if action == "CreateDataSetRecord" {
		policy = policy.WithExtraRetryable(func(err error) bool {
			if dataSetRecordCreateOutcomeUnknown(err) {
				unknownOutcome.Store(true)
			}
			return false
		})
	}
	response, err := helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		attempted.Store(true)
		lastAttemptDefinite.Store(false)
		response, err := client.RpcPostWithContext(ctx, dataSetRecordProduct, dataSetRecordAPIVersion, action, nil, body)
		if action == "CreateDataSetRecord" && !dataSetRecordCreateOutcomeUnknown(err) {
			lastAttemptDefinite.Store(true)
		}
		return response, err
	})
	if err != nil && !attempted.Load() && ctx.Err() != nil {
		err = fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, err)
	}
	if err != nil && action == "CreateDataSetRecord" && attempted.Load() && lastAttemptDefinite.Load() && !unknownOutcome.Load() && (stderrors.Is(err, context.Canceled) || stderrors.Is(err, context.DeadlineExceeded)) {
		err = fmt.Errorf("%w: %w", tfclient.ErrRpcRejectedResponse, err)
	}
	if err != nil && action == "CreateDataSetRecord" && unknownOutcome.Load() {
		err = fmt.Errorf("%w: %w", errDataSetRecordCreateOutcomeUnknown, err)
	}
	logs.AddDebug(action, tfclient.RedactLogValue(response), tfclient.RedactLogValue(body))
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, invoker, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// dataSetRecordFind returns the record whose DataSetId and DataSetRecordId match
// the resource identity. ListDataSetRecords offers a DataSetRecordId filter, but
// the identity is still checked on every returned row; an incomplete listing is
// reported as an error instead of a not-found so Read never drops a record that
// may still exist.
func dataSetRecordFind(ctx context.Context, client *tfclient.AliyunClient, dataSetId, recordId string) (map[string]interface{}, error) {
	return dataSetRecordFindWithLang(ctx, client, dataSetId, recordId, dataSetRecordLang)
}

func dataSetRecordFindWithLang(ctx context.Context, client *tfclient.AliyunClient, dataSetId, recordId, lang string) (map[string]interface{}, error) {
	if dataSetId == "" || recordId == "" {
		return nil, fmt.Errorf("the dataset record identity is incomplete: data set %q, record %q", dataSetId, recordId)
	}
	items, err := dataSetRecordListWithLang(ctx, client, dataSetId, recordId, lang)
	if err != nil {
		// A dataset deleted outside Terraform also removes every record in it; the
		// list call reports DataSet.Not.Exist as not-found for Read, while Update
		// returns an actionable error and preserves the prior state.
		if errs.IsExpectedErrors(err, []string{"DataSet.Not.Exist"}) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("DataSetRecord", recordId), errs.NotFoundMsg, recordId)
		}
		return nil, err
	}
	for _, item := range items {
		if v, ok := item["DataSetId"].(string); ok && v == dataSetId {
			if id, ok := item["DataSetRecordId"].(string); ok && id == recordId {
				return item, nil
			}
		}
	}
	return nil, errs.WrapErrorf(errs.NotFoundErr("DataSetRecord", recordId), errs.NotFoundMsg, recordId)
}

// dataSetRecordExists reports whether the record is still visible. A missing
// record, or a missing parent dataset, is reported as (false, nil).
func dataSetRecordExists(ctx context.Context, client *tfclient.AliyunClient, dataSetId, recordId, lang string) (bool, error) {
	_, err := dataSetRecordFindWithLang(ctx, client, dataSetId, recordId, lang)
	if err == nil {
		return true, nil
	}
	if errs.IsProviderNotFound(err) {
		return false, nil
	}
	return false, err
}

// pageFetcher reads one page of a listing. It exists so the pagination driver
// can be exercised without a cloud client.
type pageFetcher func(ctx context.Context, page int, timeout time.Duration) (map[string]interface{}, error)

// dataSetRecordList reads the listing page by page. With recordId set the API is
// expected to return at most the matching record; the loop still terminates on a
// short page or TotalCount so a server that ignores the filter cannot make the
// caller read only the first page. A listing that does not finish within the page
// guard is an error, not an empty result.
func dataSetRecordList(ctx context.Context, client *tfclient.AliyunClient, dataSetId, recordId string) ([]map[string]interface{}, error) {
	return dataSetRecordListWithLang(ctx, client, dataSetId, recordId, dataSetRecordLang)
}

func dataSetRecordListWithLang(ctx context.Context, client *tfclient.AliyunClient, dataSetId, recordId, lang string) ([]map[string]interface{}, error) {
	fetch := func(pageCtx context.Context, page int, timeout time.Duration) (map[string]interface{}, error) {
		request := map[string]interface{}{
			"Lang":       lang,
			"RegionId":   dataSetRecordRegion(client.RegionId),
			"DataSetId":  dataSetId,
			"PageNumber": page,
			"PageSize":   dataSetRecordPageSize,
			"Order":      "asc",
			"OrderField": "createtime",
		}
		if recordId != "" {
			request["DataSetRecordId"] = recordId
		}
		return dataSetRecordCall(pageCtx, client, "ListDataSetRecords", request, dataSetRecordTypeName, timeout, helper.DefaultReadPolicy())
	}
	return listPages(ctx, "dataset records of "+dataSetId, dataSetRecordItems, fetch)
}

// listPages drives a PageNumber/PageSize listing to its short page or
// TotalCount, with one shared page guard and deadline for every listing in the
// package.
func listPages(ctx context.Context, label string, extract func(map[string]interface{}) ([]map[string]interface{}, error), fetch pageFetcher) ([]map[string]interface{}, error) {
	items := make([]map[string]interface{}, 0)
	seen := 0
	totalCount := 0
	totalCountKnown := false
	for page := 1; page <= dataSetRecordMaxPages; page++ {
		pageTimeout := dataSetRecordReadTimeout
		if deadline, ok := ctx.Deadline(); ok {
			pageTimeout = time.Until(deadline)
			if pageTimeout <= 0 {
				return nil, fmt.Errorf("no time left to list %s", label)
			}
		}
		pageCtx, cancel := context.WithTimeout(ctx, pageTimeout)
		response, err := fetch(pageCtx, page, pageTimeout)
		cancel()
		if err != nil {
			return nil, err
		}
		pageItems, err := extract(response)
		if err != nil {
			return nil, err
		}
		total, present, err := dataSetRecordTotalCount(response)
		if err != nil {
			return nil, fmt.Errorf("the %s listing returned an invalid TotalCount at page %d: %w", label, page, err)
		}
		if present {
			if totalCountKnown && total != totalCount {
				return nil, fmt.Errorf("the %s listing changed total count from %d to %d at page %d; retry the read", label, totalCount, total, page)
			}
			totalCount = total
			totalCountKnown = true
			if total == 0 && len(pageItems) > 0 {
				return nil, fmt.Errorf("the %s listing reported total count 0 but page %d returned %d entries; retry the read", label, page, len(pageItems))
			}
		}
		items = append(items, pageItems...)
		seen += len(pageItems)
		if totalCountKnown && seen >= totalCount {
			unique := make(map[string]struct{}, len(items))
			for _, item := range items {
				dataSetId, _ := item["DataSetId"].(string)
				recordId, _ := item["DataSetRecordId"].(string)
				unique[dataSetId+"\x00"+recordId] = struct{}{}
			}
			if len(unique) != totalCount {
				return nil, fmt.Errorf("the %s listing returned %d unique entries for total count %d; retry the read", label, len(unique), totalCount)
			}
			return items, nil
		}
		if len(pageItems) < dataSetRecordPageSize {
			if totalCountKnown && totalCount > seen && len(pageItems) > 0 {
				continue
			}
			if totalCountKnown && totalCount > seen {
				return nil, fmt.Errorf("the %s listing made no progress at page %d (%d of %d entries scanned)", label, page, seen, totalCount)
			}
			return items, nil
		}
	}
	return nil, fmt.Errorf("the %s listing did not complete within %d pages (%d entries scanned)", label, dataSetRecordMaxPages, seen)
}

func sortDataSetItemsByStringField(items []map[string]interface{}, field string) {
	sort.Slice(items, func(i, j int) bool {
		left, _ := items[i][field].(string)
		right, _ := items[j][field].(string)
		return left < right
	})
}

func dedupeDataSetItemsByStringField(items []map[string]interface{}, field string) []map[string]interface{} {
	seen := make(map[string]struct{}, len(items))
	result := items[:0]
	for _, item := range items {
		value, _ := item[field].(string)
		if value == "" {
			result = append(result, item)
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, item)
	}
	return result
}

func dataSetRecordItems(response map[string]interface{}) ([]map[string]interface{}, error) {
	raw, ok := response["DataSetRecords"]
	if !ok || raw == nil {
		return nil, fmt.Errorf("ListDataSetRecords response is missing the DataSetRecords array")
	}
	rows, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("ListDataSetRecords response field DataSetRecords must be an array, got %T", raw)
	}
	items := make([]map[string]interface{}, 0, len(rows))
	for i, row := range rows {
		item, ok := row.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("ListDataSetRecords response row %d must be an object, got %T", i, row)
		}
		items = append(items, item)
	}
	return items, nil
}

func dataSetRecordTotalCount(response map[string]interface{}) (int, bool, error) {
	raw, ok := response["TotalCount"]
	if !ok {
		return 0, false, nil
	}
	switch v := raw.(type) {
	case int:
		if v < 0 {
			return 0, true, fmt.Errorf("TotalCount must be a non-negative integer, got %d", v)
		}
		return v, true, nil
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) || math.Trunc(v) != v || v < 0 || v >= math.Ldexp(1, strconv.IntSize-1) {
			return 0, true, fmt.Errorf("TotalCount must be a non-negative integer in the int range, got %v", v)
		}
		return int(v), true, nil
	default:
		return 0, true, fmt.Errorf("TotalCount must be a non-negative integer, got %T", raw)
	}
}

// dataSetRecordState builds the resource state from a listing entry. The prior
// model supplies the timeouts and any value the response omits, so a configured
// required attribute is never dropped from the state.
func dataSetRecordState(object map[string]interface{}, dataSetId, recordId string, prior *dataSetRecordResourceModel) dataSetRecordResourceModel {
	var model dataSetRecordResourceModel
	if prior != nil {
		model.Timeouts = prior.Timeouts
	}
	model.Id = types.StringValue(dataSetRecordId(dataSetId, recordId))
	model.DataSetId = types.StringValue(dataSetId)
	model.DataSetRecordId = types.StringValue(recordId)
	model.Lang = types.StringValue(dataSetRecordPriorLang(prior))
	values := ""
	if v, ok := object["DataSetRecordValues"].(string); ok {
		values = v
	}
	if values == "" && prior != nil && !prior.DataSetRecordValues.IsNull() && !prior.DataSetRecordValues.IsUnknown() {
		model.DataSetRecordValues = prior.DataSetRecordValues
	} else {
		model.DataSetRecordValues = newDataSetRecordValuesValue(values)
	}
	return model
}

// dataSetRecordStateFromPlan is the create fallback used when the new record is
// not yet visible in the listing: the create response's primary key is already
// the authoritative identity, so the planned values are kept instead of dropping
// the resource from state.
func dataSetRecordStateFromPlan(plan dataSetRecordResourceModel, dataSetId, recordId string) dataSetRecordResourceModel {
	return dataSetRecordResourceModel{
		Id:                  types.StringValue(dataSetRecordId(dataSetId, recordId)),
		Timeouts:            plan.Timeouts,
		DataSetId:           types.StringValue(dataSetId),
		DataSetRecordId:     types.StringValue(recordId),
		DataSetRecordValues: plan.DataSetRecordValues,
		Lang:                types.StringValue(dataSetRecordEffectiveLang(plan.Lang)),
	}
}

func dataSetRecordEffectiveLang(value types.String) string {
	if !value.IsNull() && !value.IsUnknown() {
		return value.ValueString()
	}
	return dataSetRecordLang
}

func dataSetRecordPriorLang(prior *dataSetRecordResourceModel) string {
	if prior == nil {
		return dataSetRecordLang
	}
	return dataSetRecordEffectiveLang(prior.Lang)
}

func dataSetRecordId(dataSetId, recordId string) string {
	return dataSetId + ":" + recordId
}

// dataSetRecordIdParts splits `<data_set_id>:<data_set_record_id>`. The record
// ID is the primary-key value and may itself contain a colon (for example an
// IPv6 address), so only the first separator is consumed.
func dataSetRecordIdParts(id string) (string, string, error) {
	parts := strings.SplitN(id, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("expected <data_set_id>:<data_set_record_id>, got %q", id)
	}
	return parts[0], parts[1], nil
}

// dataSetRecordRegion follows the same asset-region mapping as the cloud-siem endpoint rules.
func dataSetRecordRegion(regionId string) string {
	if regionId == "cn-hongkong" || !strings.HasPrefix(regionId, "cn-") {
		return "ap-southeast-1"
	}
	return "cn-hangzhou"
}

func dataSetRecordRecoveryHint(dataSetId string) string {
	return fmt.Sprintf(". If a record with the same primary key already exists in dataset %s, import it with `terraform import %s.default '%s:<record_id>'`", dataSetId, dataSetRecordTypeName, dataSetId)
}
