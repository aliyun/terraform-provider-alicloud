package sslcertificateservice

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	warehouseTypeName = "alicloud_ssl_certificates_service_warehouse"

	// Default per-operation budgets. The schema timeouts block lets a
	// configuration override them through the official accessor.
	warehouseCreateTimeout = 5 * time.Minute
	warehouseReadTimeout   = 2 * time.Minute
	warehouseDeleteTimeout = 5 * time.Minute
	// warehouseReconcileTimeout bounds the ListWarehouse candidate lookup used
	// only to point at existing warehouses for an intentional import when a
	// CreateWarehouse response cannot prove which warehouse it created.
	warehouseReconcileTimeout = 2 * time.Minute

	warehouseWaitPending = "pending"
	warehouseWaitVisible = "visible"
)

// warehouseVisibilityPollInterval is the delay between ListWarehouse reads
// while waiting for a new warehouse to become visible.
var warehouseVisibilityPollInterval = 3 * time.Second

// warehouseTypes are the warehouse types accepted by CreateWarehouse.Type. The
// names come from the API enum; ListWarehouse.WarehouseType is written back to
// `type` only when it reports one of these values.
var warehouseTypes = []string{
	"uploadedAuthorityCertificate",
	"pcaCertificate",
	"uploadedCertificate",
	"personal",
	"ssl",
	"pcaAuthorityCertificate",
}

var (
	_ resource.Resource                = &warehouseResource{}
	_ resource.ResourceWithImportState = &warehouseResource{}
)

func NewWarehouseResource() resource.Resource {
	return &warehouseResource{}
}

type warehouseResource struct {
	fwadapt.ResourceBase
}

// warehouseBizEquivalent reports whether two biz values describe the same
// CreateWarehouse request: an omitted (null) value and an explicit empty string
// both omit Biz from the request.
func warehouseBizEquivalent(a, b types.String) bool {
	normalize := func(value types.String) string {
		if value.IsNull() || value.IsUnknown() {
			return ""
		}
		return value.ValueString()
	}
	return normalize(a) == normalize(b)
}

// warehouseBizRequiresReplaceModifier marks biz for replacement only when the
// two values describe different CreateWarehouse requests. An empty string and an
// omitted value are equivalent, so switching between them stays an in-place
// update instead of destroying and recreating an identical warehouse.
type warehouseBizRequiresReplaceModifier struct{}

func (warehouseBizRequiresReplaceModifier) Description(context.Context) string {
	return "Requires replacement when biz changes to a different value; an empty string and an omitted value are equivalent."
}

func (m warehouseBizRequiresReplaceModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (warehouseBizRequiresReplaceModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	// Do not replace on resource creation or destroy.
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	if req.PlanValue.Equal(req.StateValue) {
		return
	}
	// An unknown planned value that differs from the prior state must plan a
	// replacement just like the builtin RequiresReplace modifier: the in-place
	// Update path only accepts the empty-string/omitted equivalence.
	if req.PlanValue.IsUnknown() || req.ConfigValue.IsUnknown() || req.StateValue.IsUnknown() {
		resp.RequiresReplace = true
		return
	}
	if !warehouseBizEquivalent(req.ConfigValue, req.StateValue) {
		resp.RequiresReplace = true
	}
}

type warehouseResourceModel struct {
	Id                  types.String   `tfsdk:"id"`
	Timeouts            timeouts.Value `tfsdk:"timeouts"`
	WarehouseInstanceId types.String   `tfsdk:"warehouse_instance_id"`
	Name                types.String   `tfsdk:"name"`
	Type                types.String   `tfsdk:"type"`
	Biz                 types.String   `tfsdk:"biz"`
}

func (r *warehouseResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = warehouseTypeName
}

func (r *warehouseResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an SSL Certificates Service certificate warehouse. A warehouse groups certificates of one " +
			"type for management; it is created, listed and deleted through CreateWarehouse, ListWarehouse and DeleteWarehouse. " +
			"There is no update API, so every argument replaces the warehouse, except that `biz` treats an empty string as " +
			"unset and switching between an empty string and an omitted value updates the state in place.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Read:   true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the certificate warehouse, which is its WarehouseInstanceId.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"warehouse_instance_id": schema.StringAttribute{
				Computed:    true,
				Description: "The WarehouseInstanceId of the certificate warehouse, returned by CreateWarehouse.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the certificate warehouse. Changing it replaces the warehouse.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"type": schema.StringAttribute{
				Required: true,
				Description: "The type of the certificate warehouse. Valid values: `uploadedAuthorityCertificate` (an uploaded CA " +
					"certificate), `pcaCertificate` (a certificate issued by a PCA), `uploadedCertificate` (an uploaded SSL " +
					"certificate), `personal` (an SSL personal test certificate), `ssl` (an SSL certificate) and " +
					"`pcaAuthorityCertificate` (the CA certificate of a PCA instance). Changing it replaces the warehouse. " +
					"ListWarehouse returns the type as WarehouseType; the provider refreshes it when the returned value is one " +
					"of the values above, which also recovers `type` on import. A reported value outside this set keeps the " +
					"configured value with a warning, and an import fails because the reported type cannot be mapped.",
				Validators: []validator.String{
					stringvalidator.OneOf(warehouseTypes...),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"biz": schema.StringAttribute{
				Optional: true,
				Description: "The intended use of the certificate warehouse, for example `contract`. It is only accepted by " +
					"CreateWarehouse and is not returned by ListWarehouse, so the configured value is kept after the initial " +
					"apply and is not recovered on import. An empty string is treated as unset. Changing it replaces the warehouse.",
				PlanModifiers: []planmodifier.String{
					warehouseBizRequiresReplaceModifier{},
				},
			},
		},
	}
}

func (r *warehouseResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan warehouseResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, warehouseCreateTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	// One deadline covers the write and the visibility wait.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	action := "CreateWarehouse"
	request := map[string]interface{}{
		"Name": plan.Name.ValueString(),
		"Type": plan.Type.ValueString(),
	}
	if !plan.Biz.IsNull() && !plan.Biz.IsUnknown() && plan.Biz.ValueString() != "" {
		request["Biz"] = plan.Biz.ValueString()
	}

	// CreateWarehouse has no ClientToken, so a lost response cannot be told apart
	// from a request that was never processed: the write is issued once and only
	// pre-execution refusals and throttling are retried.
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), warehouseCreatePolicy(), func() (map[string]interface{}, error) {
		return r.Meta().RpcPostWithContext(opCtx, warehouseProduct, warehouseAPIVersion, action, nil, request)
	})
	logs.AddDebug(action, response, request)
	id := ""
	if err != nil {
		if !warehouseCreateOutcomeUnknown(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling CreateWarehouse", warehouseTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, warehouseTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: CreateWarehouse outcome is unknown", warehouseTypeName),
			fmt.Sprintf("The CreateWarehouse request ended with an unknown outcome (%v), so the provider cannot prove that this request created a warehouse. %s", err, warehouseCreateImportGuidance(ctx, r.Meta(), plan.Name.ValueString(), plan.Type.ValueString())),
		)
		return
	}
	rawId, ok := response["WarehouseInstanceId"].(string)
	if !ok || rawId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading WarehouseInstanceId", warehouseTypeName),
			fmt.Sprintf("CreateWarehouse returned a non-string or empty WarehouseInstanceId (%T %v), so the provider cannot identify the created warehouse. %s", response["WarehouseInstanceId"], response["WarehouseInstanceId"], warehouseCreateImportGuidance(ctx, r.Meta(), plan.Name.ValueString(), plan.Type.ValueString())),
		)
		return
	}
	id = rawId

	// Persist the identity before the read-back so a read failure leaves a
	// manageable warehouse in state instead of an untracked one.
	plan.Id = types.StringValue(id)
	plan.WarehouseInstanceId = types.StringValue(id)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := waitForWarehouseVisible(opCtx, r.Meta(), id, deadline)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: calling ListWarehouse", warehouseTypeName),
			err.Error(),
		)
		return
	}

	model, warning, err := warehouseState(object, id, plan)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: mapping ListWarehouse response", warehouseTypeName),
			err.Error(),
		)
		return
	}
	if warning != "" {
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Reading %s after create: mapping ListWarehouse response", warehouseTypeName),
			warning,
		)
	}
	// Keep the configured name in the create result: the planned value is known
	// to Terraform core, and any server-side normalization would otherwise fail
	// apply with an inconsistent result. Later refreshes compare the API value.
	model.Name = plan.Name
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *warehouseResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state warehouseResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, warehouseReadTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	object, err := NewSslCertificatesServiceServiceV2(r.Meta()).DescribeSslCertificatesServiceWarehouseContext(opCtx, id)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListWarehouse", warehouseTypeName),
			err.Error(),
		)
		return
	}

	model, warning, err := warehouseState(object, id, state)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: mapping ListWarehouse response", warehouseTypeName),
			err.Error(),
		)
		return
	}
	if warning != "" {
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Reading %s: mapping ListWarehouse response", warehouseTypeName),
			warning,
		)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// Update is reachable only for timeouts changes and for switching biz between
// an empty string and an omitted value: the warehouse has no update API, so
// every other argument change is marked RequiresReplace. Both in-place cases
// keep the same remote warehouse and only record the new values in state.
func (r *warehouseResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state warehouseResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !plan.Name.Equal(state.Name) || !plan.Type.Equal(state.Type) || !warehouseBizEquivalent(plan.Biz, state.Biz) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s is not supported", warehouseTypeName),
			"The certificate warehouse has no update API. Only a change to the timeouts block, or switching `biz` between an empty string and an omitted value, can be applied in place; every other argument change is marked RequiresReplace so Terraform replaces the warehouse instead.",
		)
		return
	}
	plan.Id = state.Id
	plan.WarehouseInstanceId = state.WarehouseInstanceId
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *warehouseResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state warehouseResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, warehouseDeleteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	id := state.Id.ValueString()
	action := "DeleteWarehouse"
	request := map[string]interface{}{
		"WarehouseInstanceId": id,
	}
	// DeleteWarehouse is idempotent; an explicit not-found answer means the
	// warehouse is already gone, so destroy succeeds instead of failing.
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), warehouseDeletePolicy(), func() (map[string]interface{}, error) {
		return r.Meta().RpcPostWithContext(opCtx, warehouseProduct, warehouseAPIVersion, action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if isWarehouseNotFoundError(err) {
			return
		}
		if isWarehouseDeleteProtectionError(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: warehouse %s is delete-protected", warehouseTypeName, id),
				fmt.Sprintf("DeleteWarehouse answered InvalidStatus.DeleteProtection. According to the SSL Certificates Service guide, only a reset certificate warehouse can be deleted, and resetting is a console operation with no public API; the provider therefore does not retry this error. Reset the warehouse in the console, then run terraform destroy again. Original error: %v", err),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteWarehouse", warehouseTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
}

func (r *warehouseResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if err := validateWarehouseId(req.ID); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: invalid warehouse instance ID", warehouseTypeName),
			fmt.Sprintf("%s. Pass the WarehouseInstanceId returned by CreateWarehouse or ListWarehouse, for example cas-wh-Q7ID6V.", err.Error()),
		)
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// warehouseCreateOutcomeUnknown reports whether a failed CreateWarehouse attempt
// may still have created the warehouse server-side: the API has no ClientToken,
// so an InternalError code, an unreadable response, a transport failure, a
// deadline or a 5xx answer cannot prove the request was not applied. An explicit
// 4xx business refusal or a request that was never sent stays a definite failure.
func warehouseCreateOutcomeUnknown(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, client.ErrRpcRequestNotSent) || errors.Is(err, client.ErrRpcRejectedResponse) {
		return false
	}
	if errors.Is(err, client.ErrUnreadableResponse) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var unreadable *client.UnreadableResponseError
	if errors.As(err, &unreadable) {
		return true
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return true
	}
	var sdkErr *tea.SDKError
	if errors.As(err, &sdkErr) && (tea.IntValue(sdkErr.StatusCode) >= 500 || tea.StringValue(sdkErr.Code) == "InternalError") {
		return true
	}
	switch helper.ClassifyRetryError(err, nil) {
	case helper.RetryClassTransientInfra, helper.RetryClassServer5xx:
		return true
	default:
		return false
	}
}

// isWarehouseDeleteProtectionError reports whether DeleteWarehouse refused the
// delete because the warehouse has not been reset. The official guide states
// that only a reset certificate warehouse can be deleted and resetting is a
// console operation with no public API, so the provider treats this as a
// terminal external-action requirement instead of retrying.
func isWarehouseDeleteProtectionError(err error) bool {
	if err == nil {
		return false
	}
	var sdkErr *tea.SDKError
	if !errors.As(err, &sdkErr) {
		return false
	}
	return tea.StringValue(sdkErr.Code) == "InvalidStatus.DeleteProtection"
}

// warehouseCreateImportGuidance points the user at existing warehouses for an
// intentional import after a Create whose ownership cannot be proven. Even a
// unique same-name match with a matching type does not prove this Create
// request created the warehouse, so no candidate is ever recorded in state.
func warehouseCreateImportGuidance(ctx context.Context, meta *client.AliyunClient, name, typ string) string {
	candidates, err := lookupWarehouseCandidatesByNameType(ctx, meta, name, typ)
	switch {
	case err != nil:
		return fmt.Sprintf("The follow-up lookup by name %q also failed: %v. Check the Alibaba Cloud console for a warehouse named %q of type %q; if one exists, import it with `terraform import %s.<local_name> <WarehouseInstanceId>`.", name, err, name, typ, warehouseTypeName)
	case len(candidates) == 0:
		return fmt.Sprintf("ListWarehouse found no warehouse named %q of type %q. The request may still be in progress, so check the Alibaba Cloud console before retrying. If a warehouse does appear, import it with `terraform import %s.<local_name> <WarehouseInstanceId>` instead of creating a duplicate.", name, typ, warehouseTypeName)
	case len(candidates) == 1:
		return fmt.Sprintf("ListWarehouse found warehouse %q (requested type %q) with WarehouseInstanceId %q. Ownership cannot be proven from this Create response, so it is not written to state. If it is the warehouse you intended to create, import it with `terraform import %s.<local_name> %s`; otherwise check the console before retrying.", name, typ, candidates[0], warehouseTypeName, candidates[0])
	default:
		return fmt.Sprintf("ListWarehouse found same-name warehouse candidates for %q (requested type %q) with WarehouseInstanceIds %s. Ownership cannot be proven from this Create response, so none is written to state. If one of them is the intended warehouse, import it with `terraform import %s.<local_name> <WarehouseInstanceId>`.", name, typ, strings.Join(candidates, ", "), warehouseTypeName)
	}
}

// lookupWarehouseCandidatesByNameType returns the WarehouseInstanceIds of
// same-name warehouses whose reported WarehouseType matches the requested type
// or is outside the CreateWarehouse enum. ListWarehouse may report a type such
// as pcaCaCert that CreateWarehouse cannot accept, so only a different accepted
// type is excluded. It only informs the import guidance; it never adopts a
// warehouse into state.
func lookupWarehouseCandidatesByNameType(ctx context.Context, meta *client.AliyunClient, name, typ string) ([]string, error) {
	lookupCtx, cancel := context.WithTimeout(ctx, warehouseReconcileTimeout)
	defer cancel()
	items, err := NewSslCertificatesServiceServiceV2(meta).ListWarehouseMatchesByNameContext(lookupCtx, name)
	if err != nil {
		return nil, err
	}
	var matches []string
	for _, item := range items {
		id, _ := item["WarehouseInstanceId"].(string)
		if id == "" {
			continue
		}
		reported, _ := item["WarehouseType"].(string)
		if reported == typ || !warehouseTypeAccepted(reported) {
			matches = append(matches, id)
		}
	}
	return matches, nil
}

// warehouseState maps a ListWarehouse item into the tfsdk model. name is read
// back. type is refreshed from WarehouseType when the response reports one of
// the values CreateWarehouse accepts, which also recovers it on import; a
// reported value outside that set cannot be mapped, so an import fails with an
// explicit diagnostic while a refresh keeps the configured value and returns a
// warning instead of silently overwriting it. Non-string WarehouseType is
// response drift and fails like an unreadable WarehouseName. biz is never
// returned and is kept. Timeouts carried by the prior model are preserved.
func warehouseState(object map[string]interface{}, id string, source warehouseResourceModel) (warehouseResourceModel, string, error) {
	name, ok := object["WarehouseName"].(string)
	if !ok {
		return warehouseResourceModel{}, "", fmt.Errorf("WarehouseName is required in the ListWarehouse response, got %T %v", object["WarehouseName"], object["WarehouseName"])
	}
	warehouseType := source.Type
	warning := ""
	hasConfiguredType := !source.Type.IsNull() && !source.Type.IsUnknown() && source.Type.ValueString() != ""
	rawType, present := object["WarehouseType"]
	if !present || rawType == nil {
		if !hasConfiguredType {
			return warehouseResourceModel{}, "", fmt.Errorf("WarehouseType is required in the ListWarehouse response, got %T %v", object["WarehouseType"], object["WarehouseType"])
		}
		warning = "ListWarehouse response omitted WarehouseType; the configured type is kept"
	} else {
		reported, isString := rawType.(string)
		if !isString {
			return warehouseResourceModel{}, "", fmt.Errorf("WarehouseType is required in the ListWarehouse response as a string, got %T %v", rawType, rawType)
		}
		switch {
		case warehouseTypeAccepted(reported):
			warehouseType = types.StringValue(reported)
		case !hasConfiguredType:
			return warehouseResourceModel{}, "", fmt.Errorf("ListWarehouse reported WarehouseType %q, which is not accepted by CreateWarehouse.Type and cannot be recovered on import", reported)
		default:
			warning = fmt.Sprintf("ListWarehouse reported WarehouseType %q, which is not accepted by CreateWarehouse.Type; the configured type %q is kept", reported, source.Type.ValueString())
		}
	}
	return warehouseResourceModel{
		Id:                  types.StringValue(id),
		Timeouts:            source.Timeouts,
		WarehouseInstanceId: types.StringValue(id),
		Name:                types.StringValue(name),
		Type:                warehouseType,
		Biz:                 source.Biz,
	}, warning, nil
}

// warehouseTypeAccepted reports whether value is one of the types accepted by
// CreateWarehouse.Type.
func warehouseTypeAccepted(value string) bool {
	for _, accepted := range warehouseTypes {
		if value == accepted {
			return true
		}
	}
	return false
}

// waitForWarehouseVisible polls ListWarehouse until the new warehouse is
// visible. Only a not-found result keeps waiting; any other read error is
// returned immediately. The wait shares the create deadline and uses the shared
// state waiter instead of a private polling loop.
func waitForWarehouseVisible(ctx context.Context, client *client.AliyunClient, id string, deadline time.Time) (map[string]interface{}, error) {
	service := NewSslCertificatesServiceServiceV2(client)
	budget := time.Until(deadline)
	if budget <= 0 {
		return nil, fmt.Errorf("the warehouse %s is not visible via ListWarehouse within the create deadline", id)
	}
	stateConf := helper.BuildStateConf(
		[]string{warehouseWaitPending},
		[]string{warehouseWaitVisible},
		budget,
		warehouseVisibilityPollInterval,
		func() (interface{}, string, error) {
			object, err := service.DescribeSslCertificatesServiceWarehouseContext(ctx, id)
			if err == nil {
				return object, warehouseWaitVisible, nil
			}
			if errs.IsProviderNotFound(err) {
				// StateChangeConf treats a nil result as "not found" and aborts
				// after NotFoundChecks polls; return a non-nil pending marker so
				// the wait stays bounded by the shared deadline instead.
				return warehouseWaitPending, warehouseWaitPending, nil
			}
			return nil, "", err
		},
	)
	stateConf.PollInterval = warehouseVisibilityPollInterval
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("waiting for warehouse %s to become visible via ListWarehouse: %w", id, err)
	}
	object, ok := raw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("the warehouse %s is not visible via ListWarehouse: unexpected wait result %T", id, raw)
	}
	return object, nil
}
