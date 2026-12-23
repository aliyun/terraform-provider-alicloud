package threatdetection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	dataSetTypeName = "alicloud_threat_detection_data_set"

	// Datasets live in the cloud-siem product. The 2024-12-12 API is the only
	// version that exposes CreateDataSet/UpdateDataSet/DeleteDataSet/ListDataSets.
	dataSetProduct    = "cloud-siem"
	dataSetAPIVersion = "2024-12-12"

	// Every call rejects a request without Lang (400 "The specified Lang can not
	// be empty."), so the model default is pinned.
	dataSetLang = "zh"

	// ListDataSets caps PageSize at 100.
	dataSetPageSize = 100

	// Guards a pagination that never terminates on a full page.
	dataSetMaxPages      = 200
	dataSetMaxTotalCount = int64(1<<31 - 1)

	dataSetReadTimeout    = 5 * time.Minute
	dataSetDefaultTimeout = 5 * time.Minute
)

var (
	_ resource.Resource                = &dataSetResource{}
	_ resource.ResourceWithImportState = &dataSetResource{}
	_ resource.ResourceWithModifyPlan  = &dataSetResource{}

	errDataSetStillExists = errors.New("dataset still exists")
)

func NewDataSetResource() resource.Resource {
	return &dataSetResource{}
}

type dataSetResource struct {
	fwadapt.ResourceBase
}

type dataSetResourceModel struct {
	Id                  types.String   `tfsdk:"id"`
	Timeouts            timeouts.Value `tfsdk:"timeouts"`
	DataSetName         types.String   `tfsdk:"data_set_name"`
	DataSetDescription  types.String   `tfsdk:"data_set_description"`
	DataSetFieldKeyName types.String   `tfsdk:"data_set_field_key_name"`
	DataSetFieldNames   types.List     `tfsdk:"data_set_field_names"`
	DataSetFileName     types.String   `tfsdk:"data_set_file_name"`
	DataSetType         types.String   `tfsdk:"data_set_type"`
	DataSetStatus       types.Int64    `tfsdk:"data_set_status"`
	CreateTime          types.Int64    `tfsdk:"create_time"`
	UpdateTime          types.Int64    `tfsdk:"update_time"`
}

// dataSetFieldKeyPlanModifier preserves an existing key only while the object
// is unchanged. Initial and replacement creation derive an omitted key from the
// first planned field before RequiresReplace runs.
type dataSetFieldKeyPlanModifier struct{}

func (m dataSetFieldKeyPlanModifier) Description(context.Context) string {
	return "preserve an unchanged object's primary key, or derive it from the first planned field on initial or replacement creation"
}

func (m dataSetFieldKeyPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m dataSetFieldKeyPlanModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	var config dataSetResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() || !config.DataSetFieldKeyName.IsNull() {
		return
	}
	var plan dataSetResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !req.StateValue.IsNull() && !req.StateValue.IsUnknown() {
		var state dataSetResourceModel
		resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if plan.DataSetName.Equal(state.DataSetName) && plan.DataSetFieldNames.Equal(state.DataSetFieldNames) {
			resp.PlanValue = req.StateValue
			return
		}
	}
	if plan.DataSetFieldNames.IsNull() || plan.DataSetFieldNames.IsUnknown() {
		return
	}
	for _, element := range plan.DataSetFieldNames.Elements() {
		if element.IsUnknown() || element.IsNull() {
			// A first create may resolve these values during apply; Create derives
			// the key after the list is known. Returning here avoids converting an
			// unknown element into a provider-internal Value Conversion Error.
			return
		}
	}
	var names []string
	resp.Diagnostics.Append(plan.DataSetFieldNames.ElementsAs(ctx, &names, false)...)
	if resp.Diagnostics.HasError() || len(names) == 0 {
		return
	}
	resp.PlanValue = types.StringValue(names[0])
}

func (r *dataSetResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = dataSetTypeName
}

func (r *dataSetResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Threat Detection data set resource. The data set is created empty from `data_set_field_names`; no file upload is required.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the dataset, which equals `data_set_id` returned by `CreateDataSet`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"data_set_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the dataset. It is fixed after creation: `UpdateDataSet` cannot change it, so a change replaces the dataset.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.UTF8LengthBetween(1, 100),
				},
			},
			"data_set_description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The description of the dataset. It can be updated in place. Removing the argument from the configuration keeps the current description; the service also ignores an empty description.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.UTF8LengthBetween(1, 1000),
				},
			},
			"data_set_field_names": schema.ListAttribute{
				ElementType: types.StringType,
				Required:    true,
				Description: "The ordered fields of the dataset, as a list of 1 to 10 unique names. The dataset is created empty from this list. Changing the list or its order replaces the dataset.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
				Validators: []validator.List{
					listvalidator.SizeBetween(1, 10),
					listvalidator.UniqueValues(),
					listvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1)),
				},
			},
			"data_set_field_key_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The primary-key field of the dataset. It must be one of `data_set_field_names`. When omitted on creation, the first configured field is used; after creation or import, omission preserves the current key. Changing it, the field list, or the field order replaces the dataset.",
				PlanModifiers: []planmodifier.String{
					dataSetFieldKeyPlanModifier{},
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"data_set_file_name": schema.StringAttribute{
				Computed:    true,
				Description: "The uploaded file name recorded by the service. It is empty for datasets created from `data_set_field_names`.",
			},
			"data_set_type": schema.StringAttribute{
				Computed:    true,
				Description: "The type of the dataset. It is `custom` for datasets created by this resource.",
			},
			"data_set_status": schema.Int64Attribute{
				Computed:    true,
				Description: "The status of the dataset maintained by the service. Valid values are `0` (deleted) and `1` (enabled). It can be absent while the service has not reported a status.",
			},
			"create_time": schema.Int64Attribute{
				Computed:    true,
				Description: "The creation time of the dataset, as a Unix timestamp in milliseconds.",
			},
			"update_time": schema.Int64Attribute{
				Computed:    true,
				Description: "The last update time of the dataset, as a Unix timestamp in milliseconds.",
			},
		},
	}
}

// ModifyPlan rejects unknown replacement names, fields and keys before Terraform
// destroys the old dataset. Create repeats resolved-value checks for first-create unknowns.
func (r *dataSetResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	var plan dataSetResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// A replacement is destroy-before-create by default. Unknown replacement
	// values cannot be validated against the field list at plan time, so reject
	// them instead of allowing Terraform to destroy the old dataset first. A
	// first create keeps values that become known during apply.
	if !req.State.Raw.IsNull() {
		if plan.DataSetName.IsUnknown() {
			resp.Diagnostics.AddAttributeError(path.Root("data_set_name"),
				fmt.Sprintf("Planning %s: replacement name must be known", dataSetTypeName),
				"data_set_name must be known at plan time when the dataset already exists; use a value that is known before apply so name validation can run before any replacement.")
		}
		unknownField := plan.DataSetFieldNames.IsUnknown()
		if !unknownField && !plan.DataSetFieldNames.IsNull() {
			for _, element := range plan.DataSetFieldNames.Elements() {
				if element.IsUnknown() {
					unknownField = true
					break
				}
			}
		}
		if unknownField {
			resp.Diagnostics.AddAttributeError(path.Root("data_set_field_names"),
				fmt.Sprintf("Planning %s: replacement fields must be known", dataSetTypeName),
				"data_set_field_names must be known at plan time when the dataset already exists; use values that are known before apply so the primary-key check can run before any replacement.")
		}
		if plan.DataSetFieldKeyName.IsUnknown() {
			resp.Diagnostics.AddAttributeError(path.Root("data_set_field_key_name"),
				fmt.Sprintf("Planning %s: replacement primary key must be known", dataSetTypeName),
				"data_set_field_key_name must be known at plan time when the dataset already exists; use a value that is known before apply so the primary-key check can run before any replacement.")
		}
		if resp.Diagnostics.HasError() {
			return
		}
	}
	if plan.DataSetFieldNames.IsNull() || plan.DataSetFieldNames.IsUnknown() ||
		plan.DataSetFieldKeyName.IsUnknown() {
		return
	}
	for _, element := range plan.DataSetFieldNames.Elements() {
		if element.IsUnknown() {
			// First-create values that resolve during apply are validated in Create.
			return
		}
	}
	var names []string
	resp.Diagnostics.Append(plan.DataSetFieldNames.ElementsAs(ctx, &names, false)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var config dataSetResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	textAttribute, err := dataSetValidateResolvedTextValues(plan, config, true)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root(textAttribute),
			fmt.Sprintf("Planning %s: invalid resolved text configuration", dataSetTypeName), err.Error())
		return
	}
	_, attribute, err := dataSetValidateResolvedValues(names, plan.DataSetFieldKeyName.ValueString(), !config.DataSetFieldKeyName.IsNull())
	if err != nil {
		summary := fmt.Sprintf("Planning %s: invalid resolved field configuration", dataSetTypeName)
		if attribute == "data_set_field_key_name" && strings.Contains(err.Error(), "must be one of data_set_field_names") {
			summary = fmt.Sprintf("Planning %s: primary key is not a dataset field", dataSetTypeName)
		}
		resp.Diagnostics.AddAttributeError(path.Root(attribute), summary, err.Error())
	}
}

func (r *dataSetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan dataSetResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, dataSetDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	names, ok := dataSetFieldNamesFromPlan(ctx, plan, resp)
	if !ok {
		return
	}
	var config dataSetResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	textAttribute, err := dataSetValidateResolvedTextValues(plan, config, false)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root(textAttribute),
			fmt.Sprintf("Creating %s: invalid resolved text configuration", dataSetTypeName), err.Error())
		return
	}
	keyName, attribute, err := dataSetValidateResolvedValues(names, plan.DataSetFieldKeyName.ValueString(), !config.DataSetFieldKeyName.IsNull())
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root(attribute),
			fmt.Sprintf("Creating %s: invalid resolved field configuration", dataSetTypeName), err.Error())
		return
	}
	fieldNames, err := json.Marshal(names)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("data_set_field_names"),
			fmt.Sprintf("Creating %s: encoding data_set_field_names", dataSetTypeName), err.Error())
		return
	}

	action := "CreateDataSet"
	request := map[string]interface{}{
		"Lang":                dataSetLang,
		"RegionId":            dataSetRegion(r.Meta()),
		"DataSetName":         plan.DataSetName.ValueString(),
		"DataSetFieldKeyName": keyName,
		"DataSetFieldNames":   string(fieldNames),
		"DataSetType":         "custom",
	}
	if !plan.DataSetDescription.IsNull() && !plan.DataSetDescription.IsUnknown() && plan.DataSetDescription.ValueString() != "" {
		request["DataSetDescription"] = plan.DataSetDescription.ValueString()
	}

	response, err := dataSetResourceCall(opCtx, r.Meta(), action, request, dataSetTypeName, operationTimeout, helper.NonIdempotentWritePolicy())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", dataSetTypeName, action),
			err.Error()+dataSetRecoveryHint(plan.DataSetName.ValueString()),
		)
		return
	}
	statistic, _ := response["DataSetRecordStatistic"].(map[string]interface{})
	dataSetId, _ := statistic["DataSetId"].(string)
	if dataSetId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: parsing the dataset ID from %s response", dataSetTypeName, action),
			fmt.Sprintf("the response contains no DataSetId, response: %v%s", tfclient.RedactLogValue(response), dataSetRecoveryHint(plan.DataSetName.ValueString())),
		)
		return
	}

	model := dataSetResourceStateFromPlan(plan, dataSetId, keyName, names)
	if waitErr := dataSetResourceWaitForVisible(opCtx, r.Meta(), dataSetId, operationTimeout); waitErr != nil {
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Creating %s: waiting for %s to become visible", dataSetTypeName, dataSetId),
			fmt.Sprintf("the dataset was created but the listing did not confirm it before the wait ended; the configured values stay in state until the next refresh: %s", waitErr),
		)
	}
	if object, findErr := dataSetResourceFind(opCtx, r.Meta(), dataSetId); findErr == nil {
		mapped, mapErr := dataSetResourceState(object, dataSetId, &model)
		if mapErr != nil {
			model.Timeouts = plan.Timeouts
			resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: reading back %s", dataSetTypeName, dataSetId),
				mapErr.Error()+dataSetRecoveryHint(plan.DataSetName.ValueString()),
			)
			return
		}
		model = mapped
	} else if !errs.IsProviderNotFound(findErr) {
		// The create response already carries the identity, so keep the resource in
		// state and let the next refresh reconcile the service-side fields.
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Creating %s: reading back %s", dataSetTypeName, dataSetId),
			fmt.Sprintf("the dataset was created but the read-back failed; the configured values stay in state until the next refresh: %s", findErr),
		)
	}
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *dataSetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state dataSetResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		return
	}

	readCtx, cancel := context.WithTimeout(ctx, dataSetReadTimeout)
	defer cancel()
	object, err := dataSetResourceFind(readCtx, r.Meta(), id)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: %s", dataSetTypeName, id),
			err.Error(),
		)
		return
	}
	if dataSetType, ok := object["DataSetType"].(string); ok && dataSetType != "" && dataSetType != "custom" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: dataset %s is not custom", dataSetTypeName, id),
			fmt.Sprintf("this resource manages empty custom datasets only, but dataset %s has type %q; remove it from state with `terraform state rm` instead of managing it here.", id, dataSetType),
		)
		return
	}

	model, err := dataSetResourceState(object, id, &state)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: mapping ListDataSets response", dataSetTypeName),
			err.Error(),
		)
		return
	}
	model.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *dataSetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan dataSetResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state dataSetResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, dataSetDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	// Only data_set_description is updatable; the name, fields and primary key are
	// ForceNew, and the type/status are maintained by the service.
	if !plan.DataSetDescription.Equal(state.DataSetDescription) {
		var config dataSetResourceModel
		resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
		if resp.Diagnostics.HasError() {
			return
		}
		textAttribute, err := dataSetValidateResolvedTextValues(plan, config, false)
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root(textAttribute),
				fmt.Sprintf("Updating %s: invalid resolved text configuration", dataSetTypeName), err.Error())
			return
		}
		action := "UpdateDataSet"
		request := map[string]interface{}{
			"Lang":               dataSetLang,
			"RegionId":           dataSetRegion(r.Meta()),
			"DataSetId":          plan.Id.ValueString(),
			"DataSetDescription": plan.DataSetDescription.ValueString(),
		}
		if _, err := dataSetResourceCall(opCtx, r.Meta(), action, request, dataSetTypeName, operationTimeout, helper.DefaultWritePolicy()); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling %s", dataSetTypeName, action),
				err.Error(),
			)
			return
		}
	}

	object, err := dataSetResourceFind(opCtx, r.Meta(), plan.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading %s after update", dataSetTypeName, plan.Id.ValueString()),
			err.Error(),
		)
		return
	}
	model, err := dataSetResourceState(object, plan.Id.ValueString(), &plan)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: mapping ListDataSets response", dataSetTypeName),
			err.Error(),
		)
		return
	}
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *dataSetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state dataSetResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, dataSetDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	action := "DeleteDataSet"
	request := map[string]interface{}{
		"Lang":      dataSetLang,
		"RegionId":  dataSetRegion(r.Meta()),
		"DataSetId": id,
	}
	if _, err := dataSetResourceCall(opCtx, r.Meta(), action, request, dataSetTypeName, operationTimeout, helper.DefaultWritePolicy()); err != nil {
		// Deleting a dataset that is already gone can be reported as a generic
		// no-permission error, so confirm the dataset is really invisible before
		// treating the delete as complete.
		exists, verifyErr := dataSetResourceExists(opCtx, r.Meta(), id)
		if verifyErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling %s", dataSetTypeName, action),
				fmt.Sprintf("%s; verifying whether the dataset still exists: %s", err, verifyErr),
			)
			return
		}
		if exists {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling %s", dataSetTypeName, action),
				err.Error(),
			)
			return
		}
	}

	policy := helper.DefaultReadPolicy().WithExtraRetryable(func(err error) bool {
		return errors.Is(err, errDataSetStillExists)
	})
	err := helper.Retry(opCtx, operationTimeout, policy, func() error {
		if err := opCtx.Err(); err != nil {
			return err
		}
		_, err := dataSetResourceFind(opCtx, r.Meta(), id)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				return nil
			}
			return err
		}
		return fmt.Errorf("%w: %s", errDataSetStillExists, id)
	})
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the dataset to disappear", dataSetTypeName),
			err.Error(),
		)
	}
}

func (r *dataSetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// dataSetResourceCall issues one cloud-siem RPC action through the shared
// retrying path with the lifecycle context. Business parameters go in the body
// slot.
func dataSetResourceCall(ctx context.Context, client *tfclient.AliyunClient, action string, body map[string]interface{}, invoker string, timeout time.Duration, policy helper.RetryPolicy) (map[string]interface{}, error) {
	response, err := helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPostWithContext(ctx, dataSetProduct, dataSetAPIVersion, action, nil, body)
	})
	logs.AddDebug(action, tfclient.RedactLogValue(response), tfclient.RedactLogValue(body))
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, invoker, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// dataSetResourceFind returns the dataset whose DataSetId matches the resource
// identity. ListDataSets returns an empty list for a missing ID; a dataset that
// is reported with status 0 counts as deleted.
func dataSetResourceFind(ctx context.Context, client *tfclient.AliyunClient, id string) (map[string]interface{}, error) {
	if id == "" {
		return nil, fmt.Errorf("the dataset identity is empty")
	}
	items, err := dataSetResourceList(ctx, client, id)
	if err != nil {
		return nil, err
	}
	for index, item := range items {
		value, ok := item["DataSetId"]
		itemID, valid := value.(string)
		if !ok || !valid || itemID == "" {
			return nil, fmt.Errorf("ListDataSets returned no usable DataSetId at DataSets[%d]", index)
		}
		if itemID == id {
			status, present, err := dataSetResourceStatusValue(item["DataSetStatus"])
			if err != nil {
				return nil, err
			}
			if present && status == 0 {
				return nil, errs.WrapErrorf(errs.NotFoundErr("DataSet", id), errs.NotFoundMsg, id)
			}
			return item, nil
		}
	}
	return nil, errs.WrapErrorf(errs.NotFoundErr("DataSet", id), errs.NotFoundMsg, id)
}

// dataSetResourceWaitForVisible waits until ListDataSets reports the new
// dataset. If the wait fails, Create still saves the returned service ID with
// plan-derived fallback values so a later refresh can reconcile the object.
func dataSetResourceWaitForVisible(ctx context.Context, client *tfclient.AliyunClient, id string, timeout time.Duration) error {
	policy := helper.DefaultReadPolicy().WithExtraRetryable(func(err error) bool {
		return errs.IsProviderNotFound(err)
	})
	return helper.Retry(ctx, timeout, policy, func() error {
		if err := ctx.Err(); err != nil {
			return err
		}
		_, err := dataSetResourceFind(ctx, client, id)
		return err
	})
}

func dataSetResourceExists(ctx context.Context, client *tfclient.AliyunClient, id string) (bool, error) {
	_, err := dataSetResourceFind(ctx, client, id)
	if err == nil {
		return true, nil
	}
	if errs.IsProviderNotFound(err) {
		return false, nil
	}
	return false, err
}

func dataSetResourceListDeadline(ctx context.Context) time.Time {
	if deadline, ok := ctx.Deadline(); ok {
		return deadline
	}
	return time.Now().Add(dataSetReadTimeout)
}

func dataSetResourceList(ctx context.Context, client *tfclient.AliyunClient, id string) ([]map[string]interface{}, error) {
	deadline := dataSetResourceListDeadline(ctx)
	items := make([]map[string]interface{}, 0)
	seen := 0
	totalCount := 0
	hasTotalCount := false
	for page := 1; page <= dataSetMaxPages; page++ {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, fmt.Errorf("no time left to list datasets")
		}
		pageCtx, cancel := context.WithTimeout(ctx, remaining)
		request := map[string]interface{}{
			"Lang":       dataSetLang,
			"RegionId":   dataSetRegion(client),
			"PageNumber": page,
			"PageSize":   dataSetPageSize,
		}
		if id != "" {
			request["DataSetId"] = id
		}
		response, err := dataSetResourceCall(pageCtx, client, "ListDataSets", request, dataSetTypeName, remaining, helper.DefaultReadPolicy())
		cancel()
		if err != nil {
			return nil, err
		}
		pageItems, itemsErr := dataSetResourceItems(response)
		if itemsErr != nil {
			return nil, itemsErr
		}
		items = append(items, pageItems...)
		total, hasTotal, totalErr := dataSetResourceTotalCount(response)
		if totalErr != nil {
			return nil, totalErr
		}
		if hasTotal {
			totalCount = total
			hasTotalCount = true
		}
		seen += len(pageItems)
		if hasTotalCount {
			if seen > totalCount {
				return nil, fmt.Errorf("ListDataSets observed %d rows exceeding TotalCount %d on page %d", seen, totalCount, page)
			}
			if len(pageItems) == 0 && seen < totalCount {
				return nil, fmt.Errorf("ListDataSets returned an empty page %d with TotalCount %d", page, totalCount)
			}
			if seen == totalCount {
				return items, nil
			}
		}
		if len(pageItems) < dataSetPageSize {
			if hasTotalCount && seen < totalCount {
				return nil, fmt.Errorf("ListDataSets returned a short page %d (%d items) before TotalCount %d", page, len(pageItems), totalCount)
			}
			return items, nil
		}
	}
	return nil, fmt.Errorf("the dataset listing did not complete within %d pages (%d entries scanned)", dataSetMaxPages, seen)
}

// dataSetResourceItems decodes the DataSets member. A missing or null member is
// a valid empty page; a present but wrong-shaped member or a non-object element
// is contract drift and must not be treated as an empty result (which would
// synthesize NotFound and remove a live resource from state).
func dataSetResourceItems(response map[string]interface{}) ([]map[string]interface{}, error) {
	raw, ok := response["DataSets"]
	if !ok || raw == nil {
		return []map[string]interface{}{}, nil
	}
	values, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("ListDataSets returned DataSets of type %T, not a list", raw)
	}
	items := make([]map[string]interface{}, 0, len(values))
	for index, value := range values {
		item, ok := value.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("ListDataSets returned %T at DataSets[%d], not an object", value, index)
		}
		items = append(items, item)
	}
	return items, nil
}

func dataSetResourceTotalCount(response map[string]interface{}) (int, bool, error) {
	raw, ok := response["TotalCount"]
	if !ok || raw == nil {
		return 0, false, nil
	}
	switch v := raw.(type) {
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) || math.Trunc(v) != v || v < 0 || v > float64(dataSetMaxTotalCount) {
			return 0, false, fmt.Errorf("ListDataSets returned TotalCount %v, not a non-negative int32", v)
		}
		return int(v), true, nil
	case int:
		if v < 0 || int64(v) > dataSetMaxTotalCount {
			return 0, false, fmt.Errorf("ListDataSets returned TotalCount %d, not a non-negative int32", v)
		}
		return v, true, nil
	case int64:
		if v < 0 || v > dataSetMaxTotalCount {
			return 0, false, fmt.Errorf("ListDataSets returned TotalCount %d, not a non-negative int32", v)
		}
		return int(v), true, nil
	default:
		return 0, false, fmt.Errorf("ListDataSets returned TotalCount of type %T, not a number", raw)
	}
}

func dataSetResourceStatusValue(raw interface{}) (int64, bool, error) {
	if raw == nil {
		return 0, false, nil
	}
	switch v := raw.(type) {
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) || math.Trunc(v) != v || v < 0 || v > float64(dataSetMaxTotalCount) {
			return 0, false, fmt.Errorf("ListDataSets returned DataSetStatus %v, not a non-negative int32", v)
		}
		return int64(v), true, nil
	case int:
		if v < 0 || int64(v) > dataSetMaxTotalCount {
			return 0, false, fmt.Errorf("ListDataSets returned DataSetStatus %d, not a non-negative int32", v)
		}
		return int64(v), true, nil
	case int64:
		if v < 0 || v > dataSetMaxTotalCount {
			return 0, false, fmt.Errorf("ListDataSets returned DataSetStatus %d, not a non-negative int32", v)
		}
		return v, true, nil
	default:
		return 0, false, fmt.Errorf("ListDataSets returned DataSetStatus of type %T, not a number", raw)
	}
}

// dataSetNamesInPriorOrder keeps the configured order in state when the service
// returns the same field set in a different order. A configured reorder still
// plans a replacement; only a server-side reorder is normalized away.
func dataSetNamesInPriorOrder(names []string, prior *dataSetResourceModel) []string {
	if prior == nil || prior.DataSetFieldNames.IsNull() || prior.DataSetFieldNames.IsUnknown() {
		return names
	}
	priorNames := make([]string, 0, len(prior.DataSetFieldNames.Elements()))
	for _, element := range prior.DataSetFieldNames.Elements() {
		text, ok := element.(types.String)
		if !ok || text.IsNull() || text.IsUnknown() {
			return names
		}
		priorNames = append(priorNames, text.ValueString())
	}
	if len(priorNames) != len(names) {
		return names
	}
	seen := make(map[string]struct{}, len(names))
	for _, name := range names {
		seen[name] = struct{}{}
	}
	for _, name := range priorNames {
		if _, ok := seen[name]; !ok {
			return names
		}
	}
	return priorNames
}

// dataSetFieldNamesFromPlan preserves null elements as empty strings so the
// resolved-value validator reports the same constraint as for an empty value.
func dataSetFieldNamesFromPlan(ctx context.Context, plan dataSetResourceModel, resp *resource.CreateResponse) ([]string, bool) {
	if plan.DataSetFieldNames.IsNull() {
		return nil, true
	}
	if plan.DataSetFieldNames.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("data_set_field_names"),
			fmt.Sprintf("Creating %s: unresolved field list", dataSetTypeName),
			"data_set_field_names must be known before CreateDataSet is called.")
		return nil, false
	}
	names := make([]string, 0, len(plan.DataSetFieldNames.Elements()))
	for index, element := range plan.DataSetFieldNames.Elements() {
		value, ok := element.(types.String)
		if !ok {
			resp.Diagnostics.AddAttributeError(path.Root("data_set_field_names"),
				fmt.Sprintf("Creating %s: invalid field element", dataSetTypeName),
				fmt.Sprintf("data_set_field_names[%d] has type %T, not string.", index, element))
			return nil, false
		}
		if value.IsUnknown() {
			resp.Diagnostics.AddAttributeError(path.Root("data_set_field_names"),
				fmt.Sprintf("Creating %s: unresolved field element", dataSetTypeName),
				fmt.Sprintf("data_set_field_names[%d] must be known before CreateDataSet is called.", index))
			return nil, false
		}
		if value.IsNull() {
			names = append(names, "")
			continue
		}
		names = append(names, value.ValueString())
	}
	return names, true
}

func dataSetValidateResolvedTextValues(plan, config dataSetResourceModel, allowUnknown bool) (string, error) {
	if plan.DataSetName.IsUnknown() {
		if !allowUnknown {
			return "data_set_name", fmt.Errorf("data_set_name must be known before CreateDataSet is called")
		}
	} else if plan.DataSetName.IsNull() {
		return "data_set_name", fmt.Errorf("data_set_name must not be null")
	} else if length := utf8.RuneCountInString(plan.DataSetName.ValueString()); length < 1 || length > 100 {
		return "data_set_name", fmt.Errorf("data_set_name must contain between 1 and 100 UTF-8 characters, got %d", length)
	}

	if config.DataSetDescription.IsNull() {
		return "", nil
	}
	if plan.DataSetDescription.IsUnknown() {
		if allowUnknown {
			return "", nil
		}
		return "data_set_description", fmt.Errorf("data_set_description must be known before CreateDataSet is called")
	}
	if plan.DataSetDescription.IsNull() {
		return "data_set_description", fmt.Errorf("data_set_description must contain between 1 and 1000 UTF-8 characters, got 0")
	}
	if length := utf8.RuneCountInString(plan.DataSetDescription.ValueString()); length < 1 || length > 1000 {
		return "data_set_description", fmt.Errorf("data_set_description must contain between 1 and 1000 UTF-8 characters, got %d", length)
	}
	return "", nil
}

func dataSetValidateResolvedValues(names []string, keyName string, keyConfigured bool) (string, string, error) {
	if len(names) < 1 || len(names) > 10 {
		return "", "data_set_field_names", fmt.Errorf("data_set_field_names must contain between 1 and 10 fields, got %d", len(names))
	}
	seen := make(map[string]struct{}, len(names))
	for index, name := range names {
		if name == "" {
			return "", "data_set_field_names", fmt.Errorf("data_set_field_names[%d] must not be empty", index)
		}
		if _, ok := seen[name]; ok {
			return "", "data_set_field_names", fmt.Errorf("data_set_field_names contains duplicate field %q", name)
		}
		seen[name] = struct{}{}
	}
	resolvedKey := keyName
	if keyConfigured {
		if resolvedKey == "" {
			return "", "data_set_field_key_name", fmt.Errorf("data_set_field_key_name must not be empty when explicitly configured")
		}
	} else if resolvedKey == "" {
		resolvedKey = names[0]
	}
	if !dataSetContains(names, resolvedKey) {
		return "", "data_set_field_key_name", fmt.Errorf("data_set_field_key_name %q must be one of data_set_field_names %v", resolvedKey, names)
	}
	return resolvedKey, "", nil
}

func dataSetContains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

// dataSetResourceState maps a ListDataSets item into the tfsdk model. The
// required name and field list must come back from the service; a missing value
// would plan a replacement on every refresh, so it fails the read instead.
func dataSetResourceState(object map[string]interface{}, id string, prior *dataSetResourceModel) (dataSetResourceModel, error) {
	var model dataSetResourceModel
	if prior != nil {
		model.Timeouts = prior.Timeouts
	}
	model.Id = types.StringValue(id)

	name, ok := object["DataSetName"].(string)
	if !ok || name == "" {
		return model, fmt.Errorf("ListDataSets returned no usable DataSetName for %s", id)
	}
	model.DataSetName = types.StringValue(name)

	names, err := dataSetNamesFromResponse(object["DataSetFieldNames"])
	if err != nil {
		return model, fmt.Errorf("ListDataSets returned unusable DataSetFieldNames for %s: %w", id, err)
	}
	names = dataSetNamesInPriorOrder(names, prior)
	model.DataSetFieldNames = types.ListValueMust(types.StringType, dataSetStringValues(names))

	keyName := ""
	if v, ok := object["DataSetFieldKeyName"].(string); ok {
		keyName = v
	}
	if keyName == "" && prior != nil && !prior.DataSetFieldKeyName.IsNull() && !prior.DataSetFieldKeyName.IsUnknown() {
		keyName = prior.DataSetFieldKeyName.ValueString()
	}
	if keyName == "" && len(names) > 0 {
		keyName = names[0]
	}
	if keyName == "" {
		return model, fmt.Errorf("ListDataSets returned no usable DataSetFieldKeyName for %s", id)
	}
	model.DataSetFieldKeyName = types.StringValue(keyName)

	model.DataSetDescription = dataSetDescriptionValue(object["DataSetDescription"], prior)
	model.DataSetFileName = dataSetStringValue(object["DataSetFileName"])
	model.DataSetType = dataSetStringValue(object["DataSetType"])
	model.DataSetStatus = dataSetOptionalInt64(object["DataSetStatus"])
	model.CreateTime = dataSetOptionalInt64(object["CreateTime"])
	model.UpdateTime = dataSetOptionalInt64(object["UpdateTime"])
	return model, nil
}

// dataSetResourceStateFromPlan is the create fallback used when the new dataset
// is not yet visible in the listing. Computed attributes are written as null
// because the plan holds them as unknown; the next refresh fills the service
// values.
func dataSetResourceStateFromPlan(plan dataSetResourceModel, id, keyName string, names []string) dataSetResourceModel {
	description := plan.DataSetDescription
	if description.IsUnknown() {
		description = types.StringNull()
	}
	return dataSetResourceModel{
		Id:                  types.StringValue(id),
		Timeouts:            plan.Timeouts,
		DataSetName:         plan.DataSetName,
		DataSetDescription:  description,
		DataSetFieldKeyName: types.StringValue(keyName),
		DataSetFieldNames:   types.ListValueMust(types.StringType, dataSetStringValues(names)),
		DataSetFileName:     types.StringNull(),
		DataSetType:         types.StringNull(),
		DataSetStatus:       types.Int64Null(),
		CreateTime:          types.Int64Null(),
		UpdateTime:          types.Int64Null(),
	}
}

func dataSetNamesFromResponse(raw interface{}) ([]string, error) {
	text, ok := raw.(string)
	if !ok || text == "" {
		return nil, fmt.Errorf("expected a JSON string, got %T %v", raw, raw)
	}
	var names []string
	if err := json.Unmarshal([]byte(text), &names); err != nil {
		return nil, fmt.Errorf("invalid JSON %q: %w", text, err)
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("the field list is empty")
	}
	for i, name := range names {
		if name == "" {
			return nil, fmt.Errorf("field %d is empty", i)
		}
	}
	return names, nil
}

func dataSetStringValues(values []string) []attr.Value {
	result := make([]attr.Value, 0, len(values))
	for _, value := range values {
		result = append(result, types.StringValue(value))
	}
	return result
}

func dataSetStringValue(raw interface{}) types.String {
	if v, ok := raw.(string); ok && v != "" {
		return types.StringValue(v)
	}
	return types.StringNull()
}

// dataSetDescriptionValue keeps the prior description when the service omits an
// empty value, because UpdateDataSet ignores an empty DataSetDescription and the
// argument cannot be cleared through the API.
func dataSetDescriptionValue(raw interface{}, prior *dataSetResourceModel) types.String {
	if v, ok := raw.(string); ok && v != "" {
		return types.StringValue(v)
	}
	if prior != nil && !prior.DataSetDescription.IsNull() && !prior.DataSetDescription.IsUnknown() {
		return prior.DataSetDescription
	}
	return types.StringNull()
}

func dataSetOptionalInt64(raw interface{}) types.Int64 {
	if v, ok := dataSetInt64Value(raw); ok {
		return types.Int64Value(v)
	}
	return types.Int64Null()
}

func dataSetInt64Value(raw interface{}) (int64, bool) {
	switch v := raw.(type) {
	case float64:
		return int64(v), true
	case int:
		return int64(v), true
	case int64:
		return v, true
	default:
		return 0, false
	}
}

// dataSetRegion maps the provider region onto the threat analysis data
// management center that the cloud-siem 2024-12-12 API accepts.
// dataSetRegion mirrors the endpoint classification in the client config:
// cn-hongkong and every non-cn- region use the ap-southeast-1 data management
// center, the same condition that selects the international endpoint host.
func dataSetRegion(client *tfclient.AliyunClient) string {
	if client.RegionId == "cn-hongkong" || !strings.HasPrefix(client.RegionId, "cn-") {
		return "ap-southeast-1"
	}
	return "cn-hangzhou"
}

func dataSetRecoveryHint(name string) string {
	return fmt.Sprintf(". Check the Threat Detection console for a dataset named %q; if it exists, import it with `terraform import %s.default <data_set_id>`", name, dataSetTypeName)
}
