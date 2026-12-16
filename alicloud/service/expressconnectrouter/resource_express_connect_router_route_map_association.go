package expressconnectrouter

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	routeMapAssociationTypeName = "alicloud_express_connect_router_route_map_association"
	// routeMapAssociationTimeout bounds each internal wait (create, update and
	// delete). terraform-plugin-framework has no resource-level default timeout
	// unless a timeouts block is declared, which this resource does not offer.
	routeMapAssociationTimeout = 5 * time.Minute
)

// routeMapAssociationStatusActive is the Active value of the association status
// enum declared by the CloudSpec model; the sibling association types use the
// same upper-case values.
const (
	routeMapAssociationStatusActive   = "ACTIVE"
	routeMapAssociationStatusDeleting = "DELETING"
)

var (
	_ resource.Resource                = &routeMapAssociationResource{}
	_ resource.ResourceWithImportState = &routeMapAssociationResource{}
)

func NewRouteMapAssociationResource() resource.Resource {
	return &routeMapAssociationResource{}
}

type routeMapAssociationResource struct {
	fwadapt.ResourceBase
}

// routeMapAssociationResourceModel is the tfsdk model for the RouteMapAssociation
// resource. The composite id "EcrId:AssociationId" carries the two key fields
// needed by every CRUD call, so ecr_id and association_id are derived from it
// rather than trusted to the API echo alone.
type routeMapAssociationResourceModel struct {
	Id            types.String `tfsdk:"id"`
	EcrId         types.String `tfsdk:"ecr_id"`
	AssociationId types.String `tfsdk:"association_id"`
	RouteMapId    types.String `tfsdk:"route_map_id"`
	RegionIdList  types.Set    `tfsdk:"region_id_list"`
	Status        types.String `tfsdk:"status"`
}

func (r *routeMapAssociationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = routeMapAssociationTypeName
}

func (r *routeMapAssociationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"ecr_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"association_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"route_map_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			// region_id_list is the only updatable field: it is present in the
			// UpdateRouteMapAssociation request and absent from the create-only
			// RouteMapId, so changes apply in place instead of forcing a
			// replacement. It is modelled as a set so users cannot depend on an
			// element order the provider does not guarantee; the API field itself
			// is an array. It is Optional+Computed so the provider can refresh the
			// API value when the user leaves it unset without planning a perpetual
			// diff.
			"region_id_list": schema.SetAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.UseStateForUnknown(),
				},
			},
			"status": schema.StringAttribute{
				Computed: true,
			},
		},
	}
}

func (r *routeMapAssociationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan routeMapAssociationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ecrId := plan.EcrId.ValueString()
	routeMapId := plan.RouteMapId.ValueString()
	action := "CreateRouteMapAssociation"
	request := map[string]interface{}{
		"EcrId":       ecrId,
		"RouteMapId":  routeMapId,
		"ClientToken": helper.BuildClientToken(action),
	}
	if !plan.RegionIdList.IsNull() {
		regions, err := routeMapAssociationRegionsFromSet(plan.RegionIdList)
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("region_id_list"), fmt.Sprintf("Creating %s: reading region_id_list", routeMapAssociationTypeName), err.Error())
			return
		}
		request["RegionIdList"] = regions
	}

	response, err := routeMapAssociationRpcPost(ctx, r.Meta(), action, request, routeMapAssociationTimeout)
	if err != nil {
		// The write may already be in effect: the server can process the
		// request before a transport failure, or report a duplicate with
		// ResourceAlreadyExist. Reconcile so the association stays manageable
		// instead of being orphaned with no id in state. A deterministic
		// rejection is known not to have been written, so it is reported
		// without the reconciliation query.
		hint := ""
		if routeMapAssociationCreateOutcomeUnknown(err) {
			hint = r.reconcileUnknownCreate(ctx, resp, ecrId, routeMapId)
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateRouteMapAssociation", routeMapAssociationTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, routeMapAssociationTypeName, action, errs.AlibabaCloudSdkGoERROR).Error()+hint,
		)
		return
	}

	rawAssociationId, err := jsonpath.Get("$.AssociationId", response)
	if err != nil {
		// A 2xx response means the write is in effect even though the body
		// cannot be parsed; reconcile to keep the id.
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading $.AssociationId", routeMapAssociationTypeName),
			errs.WrapErrorf(err, errs.FailedGetAttributeMsg, routeMapAssociationTypeName, "$.AssociationId", response).Error()+r.reconcileUnknownCreate(ctx, resp, ecrId, routeMapId),
		)
		return
	}
	associationId, ok := rawAssociationId.(string)
	if !ok || associationId == "" {
		// A 2xx response means the write is in effect even though the id could
		// not be read; reconcile to keep a manageable id.
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading $.AssociationId", routeMapAssociationTypeName),
			fmt.Sprintf("CreateRouteMapAssociation returned a non-string or empty AssociationId: %T %v", rawAssociationId, rawAssociationId)+r.reconcileUnknownCreate(ctx, resp, ecrId, routeMapId),
		)
		return
	}
	id := fmt.Sprintf("%s:%s", ecrId, associationId)

	stateConf := helper.BuildStateConf([]string{}, []string{routeMapAssociationStatusActive}, routeMapAssociationTimeout, 5*time.Second, NewService(r.Meta()).RouteMapAssociationStateRefreshFunc(ctx, id, "Status", []string{routeMapAssociationStatusDeleting}))
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for status %s", routeMapAssociationTypeName, routeMapAssociationStatusActive),
			errs.WrapErrorf(err, errs.IdMsg, id).Error(),
		)
		return
	}

	object, err := NewService(r.Meta()).DescribeRouteMapAssociationContext(ctx, id)
	if err != nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: calling ListRouteMapAssociations", routeMapAssociationTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "ListRouteMapAssociations", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model, err := routeMapAssociationState(object, id)
	if err != nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: mapping ListRouteMapAssociations response", routeMapAssociationTypeName),
			err.Error(),
		)
		return
	}
	routeMapAssociationPreserveEmptySet(&model, plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// reconcileUnknownCreate keeps identity for a create whose outcome is unknown
// (Q06): when the remote write is in effect but the response cannot identify
// it, the association uniquely matching the create request's EcrId and
// RouteMapId is written to state so the next plan replaces it instead of
// failing permanently on ResourceAlreadyExist. The returned hint is appended
// to the reported error: a reconciliation that fails, finds nothing, or is
// ambiguous still leaves the create result unknown, and the user is told how
// to recover a possibly orphaned association instead of re-applying blindly.
func (r *routeMapAssociationResource) reconcileUnknownCreate(ctx context.Context, resp *resource.CreateResponse, ecrId, routeMapId string) string {
	id, found, err := NewService(r.Meta()).ReconcileRouteMapAssociationByRouteMap(ctx, ecrId, routeMapId)
	switch {
	case err != nil:
		return "; the create outcome is unknown and the association could not be reconciled (ListRouteMapAssociations failed), so an orphaned association may remain: if the next apply reports ResourceAlreadyExist, recover it with `terraform import` using the \"<ecr_id>:<association_id>\" shown in the console or clean it up out of band"
	case !found:
		return "; the create outcome is unknown and no association uniquely matching this create request was found, but the remote write may still be in effect: if the next apply reports ResourceAlreadyExist, recover the association with `terraform import` using the \"<ecr_id>:<association_id>\" shown in the console or clean it up out of band"
	default:
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		return fmt.Sprintf("; the created association was reconciled as %q and saved to state, so the next apply replaces or destroys it instead of failing on ResourceAlreadyExist", id)
	}
}

func (r *routeMapAssociationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state routeMapAssociationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		return
	}

	object, err := NewService(r.Meta()).DescribeRouteMapAssociationContext(ctx, id)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		// A missing parent ECR (ResourceNotFound.EcrId) takes the association
		// with it: converging the refresh to NotFound keeps the F-01 idempotent
		// semantics closed on the read path too, so a default-refresh destroy of
		// state whose ECR was already deleted out of band is not blocked by the
		// parent's error.
		if routeMapAssociationHasErrorCode(err, "ResourceNotFound.EcrId") {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListRouteMapAssociations", routeMapAssociationTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "ListRouteMapAssociations", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// Build and validate the complete model before writing state: a
	// contract-drifted response must fail the refresh instead of replacing the
	// configured ForceNew values with empty ones.
	model, err := routeMapAssociationState(object, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: mapping ListRouteMapAssociations response", routeMapAssociationTypeName),
			err.Error(),
		)
		return
	}
	routeMapAssociationPreserveEmptySet(&model, state)
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *routeMapAssociationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan routeMapAssociationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := plan.Id.ValueString()
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: parsing id", routeMapAssociationTypeName),
			err.Error(),
		)
		return
	}
	// UpdateRouteMapAssociation carries AssociationId, EcrId and RegionIdList
	// only; RouteMapId is create-only and therefore ForceNew, so it is never
	// sent here.
	action := "UpdateRouteMapAssociation"
	request := map[string]interface{}{
		"EcrId":         parts[0],
		"AssociationId": parts[1],
		"ClientToken":   helper.BuildClientToken(action),
	}
	// An explicitly empty plan still assigns RegionIdList here; the RPC layer
	// drops empty slices, so the request carries the field absent and the
	// service clears the region scope, which the empty-scope acceptance step
	// verifies.
	if !plan.RegionIdList.IsNull() {
		regions, err := routeMapAssociationRegionsFromSet(plan.RegionIdList)
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("region_id_list"), fmt.Sprintf("Updating %s: reading region_id_list", routeMapAssociationTypeName), err.Error())
			return
		}
		request["RegionIdList"] = regions
	}

	_, err = routeMapAssociationRpcPost(ctx, r.Meta(), action, request, routeMapAssociationTimeout)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateRouteMapAssociation", routeMapAssociationTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	stateConf := helper.BuildStateConf([]string{}, []string{routeMapAssociationStatusActive}, routeMapAssociationTimeout, 5*time.Second, NewService(r.Meta()).RouteMapAssociationStateRefreshFunc(ctx, id, "Status", []string{routeMapAssociationStatusDeleting}))
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: waiting for status %s", routeMapAssociationTypeName, routeMapAssociationStatusActive),
			errs.WrapErrorf(err, errs.IdMsg, id).Error(),
		)
		return
	}

	object, err := NewService(r.Meta()).DescribeRouteMapAssociationContext(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update: calling ListRouteMapAssociations", routeMapAssociationTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "ListRouteMapAssociations", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model, err := routeMapAssociationState(object, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update: mapping ListRouteMapAssociations response", routeMapAssociationTypeName),
			err.Error(),
		)
		return
	}
	routeMapAssociationPreserveEmptySet(&model, plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *routeMapAssociationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state routeMapAssociationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if err := NewService(r.Meta()).DeleteRouteMapAssociationContext(ctx, id); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteRouteMapAssociation", routeMapAssociationTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DeleteRouteMapAssociation", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// Wait for the association to be gone: the refresh returns the empty status
	// on NotFound, and an empty target terminates the wait-for-gone path.
	stateConf := helper.BuildStateConf([]string{}, []string{}, routeMapAssociationTimeout, 5*time.Second, NewService(r.Meta()).RouteMapAssociationStateRefreshFunc(ctx, id, "Status", []string{}))
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for resource gone", routeMapAssociationTypeName),
			errs.WrapErrorf(err, errs.IdMsg, id).Error(),
		)
		return
	}
}

func (r *routeMapAssociationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// routeMapAssociationState maps a ListRouteMapAssociations item into the tfsdk
// model. ecr_id and association_id come from the composite id so they are never
// overwritten by an empty API echo; route_map_id is validated because it is a
// Required ForceNew attribute and a missing value would plan a replacement loop.
func routeMapAssociationState(object map[string]interface{}, id string) (routeMapAssociationResourceModel, error) {
	parts := strings.Split(id, ":")
	if len(parts) != 2 {
		return routeMapAssociationResourceModel{}, fmt.Errorf("invalid RouteMapAssociation Resource Id %q: expected 2 parts, got %d", id, len(parts))
	}
	routeMapId, err := routeMapAssociationRequiredString(object["RouteMapId"], "RouteMapId")
	if err != nil {
		return routeMapAssociationResourceModel{}, err
	}
	regionIdList, err := routeMapAssociationRegionSet(object["RegionIdList"])
	if err != nil {
		return routeMapAssociationResourceModel{}, err
	}
	return routeMapAssociationResourceModel{
		Id:            types.StringValue(id),
		EcrId:         types.StringValue(parts[0]),
		AssociationId: types.StringValue(parts[1]),
		RouteMapId:    routeMapId,
		RegionIdList:  regionIdList,
		Status:        routeMapAssociationString(object["Status"]),
	}, nil
}

// routeMapAssociationRequiredString rejects a missing or non-string value for a
// required attribute instead of silently writing null over configured state.
func routeMapAssociationRequiredString(raw interface{}, field string) (types.String, error) {
	v, ok := raw.(string)
	if !ok || v == "" {
		return types.StringNull(), fmt.Errorf("%s is required in the ListRouteMapAssociations response, got %T %v", field, raw, raw)
	}
	return types.StringValue(v), nil
}

func routeMapAssociationString(raw interface{}) types.String {
	if v, ok := raw.(string); ok && v != "" {
		return types.StringValue(v)
	}
	return types.StringNull()
}

// routeMapAssociationRegionSet normalizes the API RegionIdList (an array of
// region id strings) into a types.Set. A null, scalar or non-string element is
// contract drift and fails the read instead of writing an empty scope over a
// configured value.
func routeMapAssociationRegionSet(raw interface{}) (types.Set, error) {
	switch v := raw.(type) {
	case nil:
		return types.SetNull(types.StringType), nil
	case []interface{}:
		elems := make([]attr.Value, 0, len(v))
		for _, item := range v {
			s, ok := item.(string)
			if !ok || s == "" {
				return types.SetNull(types.StringType), fmt.Errorf("unexpected RegionIdList element %T %v in the ListRouteMapAssociations response", item, item)
			}
			elems = append(elems, types.StringValue(s))
		}
		if len(elems) == 0 {
			return types.SetNull(types.StringType), nil
		}
		return types.SetValueMust(types.StringType, elems), nil
	default:
		return types.SetNull(types.StringType), fmt.Errorf("unexpected RegionIdList response type %T in the ListRouteMapAssociations response", raw)
	}
}

// routeMapAssociationRegionsFromSet converts the planned types.Set into the
// []interface{} the RPC client sends as RegionIdList. A null or unknown set
// yields nil so the caller can omit the field entirely; invalid elements are
// rejected rather than silently becoming an empty request.
func routeMapAssociationRegionsFromSet(value types.Set) ([]interface{}, error) {
	if value.IsNull() || value.IsUnknown() {
		return nil, nil
	}
	elems := value.Elements()
	regions := make([]interface{}, 0, len(elems))
	for i, e := range elems {
		s, ok := e.(types.String)
		if !ok || s.IsNull() || s.IsUnknown() {
			return nil, fmt.Errorf("region_id_list[%d] must be a known, non-null string", i)
		}
		regions = append(regions, s.ValueString())
	}
	return regions, nil
}

// routeMapAssociationPreserveEmptySet keeps an explicitly empty configured
// region_id_list in state. The API omits RegionIdList when it is empty, so
// normalizing it to null would plan a diff on every refresh for this
// Optional+Computed attribute. Only a genuinely empty configured set is
// preserved; a null configured set stays null.
func routeMapAssociationPreserveEmptySet(model *routeMapAssociationResourceModel, source routeMapAssociationResourceModel) {
	if model.RegionIdList.IsNull() && !source.RegionIdList.IsNull() && !source.RegionIdList.IsUnknown() && len(source.RegionIdList.Elements()) == 0 {
		model.RegionIdList = source.RegionIdList
	}
}
