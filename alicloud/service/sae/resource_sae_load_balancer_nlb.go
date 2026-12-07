package sae

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	loadBalancerNlbTypeName = "alicloud_sae_load_balancer_nlb"

	loadBalancerNlbTimeout      = 10 * time.Minute
	loadBalancerNlbPollInterval = 5 * time.Second

	loadBalancerNlbListenerStatusBounded = "Bounded"
	loadBalancerNlbListenerStatusFailed  = "Failed"
)

var errLoadBalancerNlbBindingNotFound = errors.New("the NLB binding does not exist")

var (
	_ resource.Resource                = &loadBalancerNlbResource{}
	_ resource.ResourceWithImportState = &loadBalancerNlbResource{}
)

func NewLoadBalancerNlbResource() resource.Resource {
	return &loadBalancerNlbResource{}
}

type loadBalancerNlbResource struct {
	fwadapt.ResourceBase
}

type loadBalancerNlbResourceModel struct {
	Id           types.String `tfsdk:"id"`
	AppId        types.String `tfsdk:"app_id"`
	NlbId        types.String `tfsdk:"nlb_id"`
	AddressType  types.String `tfsdk:"address_type"`
	ZoneMappings types.Set    `tfsdk:"zone_mappings"`
	Listeners    types.Set    `tfsdk:"listeners"`
	DnsName      types.String `tfsdk:"dns_name"`
	CreatedBySae types.Bool   `tfsdk:"created_by_sae"`
}

type loadBalancerNlbZoneMappingModel struct {
	VSwitchId types.String `tfsdk:"vswitch_id"`
	ZoneId    types.String `tfsdk:"zone_id"`
}

type loadBalancerNlbListenerModel struct {
	Port       types.Int64  `tfsdk:"port"`
	TargetPort types.Int64  `tfsdk:"target_port"`
	Protocol   types.String `tfsdk:"protocol"`
	CertIds    types.String `tfsdk:"cert_ids"`
}

func loadBalancerNlbZoneMappingObjectType() attr.Type {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"vswitch_id": types.StringType,
		"zone_id":    types.StringType,
	}}
}

func loadBalancerNlbListenerObjectType() attr.Type {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"port":        types.Int64Type,
		"target_port": types.Int64Type,
		"protocol":    types.StringType,
		"cert_ids":    types.StringType,
	}}
}

// loadBalancerNlbListenersValidator rejects configurations the remote binding
// cannot represent: one (protocol, port) pair is a single listener, so
// duplicates would silently overwrite each other, and cert_ids only applies to
// TCPSSL listeners.
type loadBalancerNlbListenersValidator struct{}

func (v loadBalancerNlbListenersValidator) Description(context.Context) string {
	return "Listener entries must use a supported protocol, ports in 0-65535, a unique protocol and port pair, and cert_ids only for TCPSSL."
}

func (v loadBalancerNlbListenersValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v loadBalancerNlbListenersValidator) ValidateSet(ctx context.Context, req validator.SetRequest, resp *validator.SetResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	var listeners []loadBalancerNlbListenerModel
	resp.Diagnostics.Append(req.ConfigValue.ElementsAs(ctx, &listeners, false)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := validateLoadBalancerNlbListeners(listeners); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid listeners", err.Error())
	}
}

func validateLoadBalancerNlbListeners(listeners []loadBalancerNlbListenerModel) error {
	seen := make(map[string]struct{}, len(listeners))
	for _, listener := range listeners {
		protocolKnown := !listener.Protocol.IsUnknown()
		if protocolKnown {
			switch listener.Protocol.ValueString() {
			case "TCP", "UDP", "TCPSSL":
			default:
				return fmt.Errorf("listener protocol %q is invalid; valid values: TCP, UDP, TCPSSL", listener.Protocol.ValueString())
			}
		}
		for _, port := range []types.Int64{listener.Port, listener.TargetPort} {
			if port.IsUnknown() {
				continue
			}
			if port.IsNull() {
				return fmt.Errorf("listener port must be configured; valid values: 0 to 65535")
			}
			if port.ValueInt64() < 0 || port.ValueInt64() > 65535 {
				return fmt.Errorf("listener port %d is out of range; valid values: 0 to 65535", port.ValueInt64())
			}
		}
		if protocolKnown && !listener.Port.IsUnknown() {
			key := loadBalancerNlbListenerKey(listener)
			if _, ok := seen[key]; ok {
				return fmt.Errorf("listener %s is configured more than once; each protocol and port pair must be unique because the remote binding keeps only one listener per pair", key)
			}
			seen[key] = struct{}{}
		}
		if listener.CertIds.IsNull() {
			return fmt.Errorf("listener cert_ids must be configured; use an empty string for non-TCPSSL listeners")
		}
		if protocolKnown && listener.Protocol.ValueString() != "TCPSSL" && loadBalancerNlbStringOrEmpty(listener.CertIds) != "" {
			return fmt.Errorf("listener with protocol %s sets cert_ids; cert_ids is only supported for TCPSSL listeners", listener.Protocol.ValueString())
		}
	}
	return nil
}

func validateLoadBalancerNlbListenersKnown(listeners []loadBalancerNlbListenerModel) error {
	if err := validateLoadBalancerNlbListeners(listeners); err != nil {
		return err
	}
	for index, listener := range listeners {
		if listener.Protocol.IsNull() || listener.Protocol.IsUnknown() {
			return fmt.Errorf("listener %d protocol must be known and configured before the lifecycle operation", index)
		}
		for name, port := range map[string]types.Int64{"port": listener.Port, "target_port": listener.TargetPort} {
			if port.IsNull() || port.IsUnknown() {
				return fmt.Errorf("listener %d %s must be known and configured before the lifecycle operation", index, name)
			}
		}
		if listener.CertIds.IsNull() || listener.CertIds.IsUnknown() {
			return fmt.Errorf("listener %d cert_ids must be known and configured before the lifecycle operation", index)
		}
	}
	return nil
}

func validateLoadBalancerNlbZoneMappingsKnown(zoneMappings []loadBalancerNlbZoneMappingModel) error {
	for index, zoneMapping := range zoneMappings {
		for name, value := range map[string]types.String{"vswitch_id": zoneMapping.VSwitchId, "zone_id": zoneMapping.ZoneId} {
			if value.IsNull() || value.IsUnknown() || value.ValueString() == "" {
				return fmt.Errorf("zone_mappings %d %s must be known, configured and non-empty before the lifecycle operation", index, name)
			}
		}
	}
	return nil
}

func (r *loadBalancerNlbResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = loadBalancerNlbTypeName
}

func (r *loadBalancerNlbResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Serverless App Engine (SAE) application NLB (Network Load Balancer) binding resource.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The binding ID in `<application_id>:<nlb_id>` format.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"app_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the SAE application to bind the NLB instance to. The value is used as part of the binding ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"nlb_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the NLB instance to bind to the application.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"address_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The network address type of the NLB instance. Valid values: `Internet`, `Intranet`. It is sent to `BindNlb` and is only read back from the NLB instance when it is absent from the state, for example after an import.",
				Validators: []validator.String{
					stringvalidator.OneOf("Internet", "Intranet"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplaceIfConfigured(),
				},
			},
			"zone_mappings": schema.SetAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: loadBalancerNlbZoneMappingObjectType(),
				Description: "The zone and vSwitch mappings sent to `BindNlb`. When the region supports multiple zones, at least two mappings are required; one mapping is valid only for a single-zone region. It is only read back from the NLB instance when it is absent from the state, for example after an import.",
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
				},
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.UseStateForUnknown(),
					setplanmodifier.RequiresReplaceIfConfigured(),
				},
			},
			"listeners": schema.SetAttribute{
				Required:    true,
				ElementType: loadBalancerNlbListenerObjectType(),
				Description: "The NLB listeners bound to the application. Adding a listener calls `BindNlb`; removing one calls `UnbindNlb`. Each item contains `port`, `target_port`, `protocol` and `cert_ids`; `cert_ids` must be set to an empty string unless the protocol is `TCPSSL`.",
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
					loadBalancerNlbListenersValidator{},
				},
			},
			"dns_name": schema.StringAttribute{
				Computed:    true,
				Description: "The DNS name of the NLB instance.",
			},
			"created_by_sae": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the NLB instance is created by SAE instead of being reused.",
			},
		},
	}
}

func (r *loadBalancerNlbResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan loadBalancerNlbResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	appId := plan.AppId.ValueString()
	nlbId := plan.NlbId.ValueString()

	var listeners []loadBalancerNlbListenerModel
	resp.Diagnostics.Append(plan.Listeners.ElementsAs(ctx, &listeners, false)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if len(listeners) == 0 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: invalid listeners", loadBalancerNlbTypeName),
			"at least one listener must be configured; BindNlb requires the listeners to bind to the application.",
		)
		return
	}
	if err := validateLoadBalancerNlbListenersKnown(listeners); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("listeners"), fmt.Sprintf("Creating %s: invalid listeners", loadBalancerNlbTypeName), err.Error())
		return
	}

	var addressType string
	var zoneMappings []loadBalancerNlbZoneMappingModel
	if !plan.AddressType.IsNull() && !plan.AddressType.IsUnknown() {
		addressType = plan.AddressType.ValueString()
	}
	if !plan.ZoneMappings.IsNull() && !plan.ZoneMappings.IsUnknown() {
		resp.Diagnostics.Append(plan.ZoneMappings.ElementsAs(ctx, &zoneMappings, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if err := validateLoadBalancerNlbZoneMappingsKnown(zoneMappings); err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("zone_mappings"), fmt.Sprintf("Creating %s: invalid zone_mappings", loadBalancerNlbTypeName), err.Error())
			return
		}
	}
	addressType, zoneMappings, err := loadBalancerNlbResolveNetwork(ctx, r.Meta(), nlbId, addressType, zoneMappings)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading NLB instance %s", loadBalancerNlbTypeName, nlbId),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, nlbId, "GetLoadBalancerAttribute", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	plan.AddressType = types.StringValue(addressType)
	resolvedZoneMappings, diags := types.SetValueFrom(ctx, loadBalancerNlbZoneMappingObjectType(), zoneMappings)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	plan.ZoneMappings = resolvedZoneMappings

	writeIdentity := func() {
		plan.Id = types.StringValue(appId + ":" + nlbId)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), plan.Id)...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("app_id"), plan.AppId)...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("nlb_id"), plan.NlbId)...)
	}
	if err := r.bind(ctx, appId, nlbId, listeners, zoneMappings, addressType); err != nil {
		retainIdentity, confirmErr := r.loadBalancerNlbRetainIdentityAfterBindError(ctx, appId, nlbId, listeners)
		if retainIdentity {
			writeIdentity()
		}
		bindErr := errs.WrapErrorf(err, errs.DefaultErrorMsg, appId, "BindNlb", errs.AlibabaCloudSdkGoERROR)
		if confirmErr != nil {
			bindErr = errors.Join(bindErr, fmt.Errorf("confirming the binding after BindNlb failed: %w", confirmErr))
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling BindNlb", loadBalancerNlbTypeName),
			bindErr.Error(),
		)
		return
	}

	writeIdentity()
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.waitForListeners(ctx, appId, nlbId, listeners, nil); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for the listeners to become available", loadBalancerNlbTypeName),
			err.Error(),
		)
		return
	}

	model, err := r.refresh(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: calling DescribeApplicationNlbs", loadBalancerNlbTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, appId, "DescribeApplicationNlbs", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *loadBalancerNlbResource) loadBalancerNlbRetainIdentityAfterBindError(ctx context.Context, appId, nlbId string, listeners []loadBalancerNlbListenerModel) (bool, error) {
	instance, _, found, err := r.describeInstance(ctx, appId, nlbId)
	if err != nil {
		if errs.NotFoundError(err) {
			return false, nil
		}
		return true, err
	}
	if !found {
		return false, nil
	}
	statuses, err := loadBalancerNlbListenerStatuses(instance)
	if err != nil {
		return true, err
	}
	for _, listener := range listeners {
		if _, ok := statuses[loadBalancerNlbListenerKey(listener)]; ok {
			return true, nil
		}
	}
	return false, nil
}

func (r *loadBalancerNlbResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state loadBalancerNlbResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	appId := state.AppId.ValueString()
	if appId == "" {
		appId = strings.Split(state.Id.ValueString(), ":")[0]
	}
	if appId == "" {
		return
	}

	model, err := r.refresh(ctx, state)
	if err != nil {
		if errors.Is(err, errLoadBalancerNlbBindingNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeApplicationNlbs", loadBalancerNlbTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, appId, "DescribeApplicationNlbs", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *loadBalancerNlbResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan loadBalancerNlbResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	appId := plan.AppId.ValueString()
	nlbId := plan.NlbId.ValueString()

	var desired []loadBalancerNlbListenerModel
	resp.Diagnostics.Append(plan.Listeners.ElementsAs(ctx, &desired, false)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if len(desired) == 0 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: invalid listeners", loadBalancerNlbTypeName),
			"at least one listener must be configured; an empty listener set would unbind every listener of the application.",
		)
		return
	}
	if err := validateLoadBalancerNlbListenersKnown(desired); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("listeners"), fmt.Sprintf("Updating %s: invalid listeners", loadBalancerNlbTypeName), err.Error())
		return
	}

	var addressType string
	var zoneMappings []loadBalancerNlbZoneMappingModel
	if !plan.AddressType.IsNull() && !plan.AddressType.IsUnknown() {
		addressType = plan.AddressType.ValueString()
	}
	if !plan.ZoneMappings.IsNull() && !plan.ZoneMappings.IsUnknown() {
		resp.Diagnostics.Append(plan.ZoneMappings.ElementsAs(ctx, &zoneMappings, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if err := validateLoadBalancerNlbZoneMappingsKnown(zoneMappings); err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("zone_mappings"), fmt.Sprintf("Updating %s: invalid zone_mappings", loadBalancerNlbTypeName), err.Error())
			return
		}
	}

	instance, _, found, err := r.describeInstance(ctx, appId, nlbId)
	if err != nil {
		if errs.NotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling DescribeApplicationNlbs", loadBalancerNlbTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, appId, "DescribeApplicationNlbs", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	current, err := loadBalancerNlbListenersFromInstance(instance)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: parsing the listeners of %s", loadBalancerNlbTypeName, appId),
			err.Error(),
		)
		return
	}

	desiredByKey := make(map[string]loadBalancerNlbListenerModel, len(desired))
	for _, listener := range desired {
		desiredByKey[loadBalancerNlbListenerKey(listener)] = listener
	}

	var removedKeys []string
	var toBind []loadBalancerNlbListenerModel
	for key, listener := range current {
		wanted, ok := desiredByKey[key]
		if !ok || !loadBalancerNlbListenerEqual(listener, wanted) {
			removedKeys = append(removedKeys, key)
		}
	}
	statuses, err := loadBalancerNlbListenerStatuses(instance)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: parsing the listener statuses of %s", loadBalancerNlbTypeName, appId),
			err.Error(),
		)
		return
	}
	for key := range statuses {
		if _, ok := current[key]; !ok {
			removedKeys = append(removedKeys, key)
		}
	}
	for key, listener := range desiredByKey {
		existing, ok := current[key]
		if !ok || !loadBalancerNlbListenerEqual(existing, listener) {
			toBind = append(toBind, listener)
		}
	}
	removedListeners := make([]loadBalancerNlbListenerModel, 0, len(removedKeys))
	for _, key := range removedKeys {
		listener, ok := current[key]
		if ok {
			removedListeners = append(removedListeners, listener)
		}
	}
	if len(toBind) > 0 {
		addressType, zoneMappings, err = loadBalancerNlbResolveNetwork(ctx, r.Meta(), nlbId, addressType, zoneMappings)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: reading NLB instance %s", loadBalancerNlbTypeName, nlbId),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, nlbId, "GetLoadBalancerAttribute", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		plan.AddressType = types.StringValue(addressType)
		resolvedZoneMappings, diags := types.SetValueFrom(ctx, loadBalancerNlbZoneMappingObjectType(), zoneMappings)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		plan.ZoneMappings = resolvedZoneMappings
	}

	if len(removedKeys) > 0 {
		for _, key := range removedKeys {
			listener, ok := current[key]
			if !ok {
				continue
			}
			if err := r.unbind(ctx, appId, nlbId, listener); err != nil {
				rollbackErr := r.rollbackUpdate(ctx, appId, nlbId, toBind, removedListeners, zoneMappings, addressType)
				resp.Diagnostics.AddError(
					fmt.Sprintf("Updating %s: calling UnbindNlb", loadBalancerNlbTypeName),
					loadBalancerNlbUpdateError(errs.WrapErrorf(err, errs.DefaultErrorMsg, appId, "UnbindNlb", errs.AlibabaCloudSdkGoERROR), rollbackErr).Error(),
				)
				return
			}
		}
		if err := r.waitForListeners(ctx, appId, nlbId, nil, removedKeys); err != nil {
			rollbackErr := r.rollbackUpdate(ctx, appId, nlbId, toBind, removedListeners, zoneMappings, addressType)
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: waiting for the removed listeners to disappear", loadBalancerNlbTypeName),
				loadBalancerNlbUpdateError(err, rollbackErr).Error(),
			)
			return
		}
	}

	if len(toBind) > 0 {
		if err := r.bind(ctx, appId, nlbId, toBind, zoneMappings, addressType); err != nil {
			rollbackErr := r.rollbackUpdate(ctx, appId, nlbId, toBind, removedListeners, zoneMappings, addressType)
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling BindNlb", loadBalancerNlbTypeName),
				loadBalancerNlbUpdateError(errs.WrapErrorf(err, errs.DefaultErrorMsg, appId, "BindNlb", errs.AlibabaCloudSdkGoERROR), rollbackErr).Error(),
			)
			return
		}
		if err := r.waitForListeners(ctx, appId, nlbId, toBind, nil); err != nil {
			rollbackErr := r.rollbackUpdate(ctx, appId, nlbId, toBind, removedListeners, zoneMappings, addressType)
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: waiting for the added listeners to become available", loadBalancerNlbTypeName),
				loadBalancerNlbUpdateError(err, rollbackErr).Error(),
			)
			return
		}
	}

	model, err := r.refresh(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update: calling DescribeApplicationNlbs", loadBalancerNlbTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, appId, "DescribeApplicationNlbs", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *loadBalancerNlbResource) rollbackUpdate(ctx context.Context, appId, nlbId string, toBind, removed []loadBalancerNlbListenerModel, zoneMappings []loadBalancerNlbZoneMappingModel, addressType string) error {
	var rollbackErr error
	instance, _, found, err := r.describeInstance(ctx, appId, nlbId)
	if err != nil {
		rollbackErr = errors.Join(rollbackErr, err)
	} else if found {
		current, err := loadBalancerNlbListenersFromInstance(instance)
		if err != nil {
			rollbackErr = errors.Join(rollbackErr, err)
		} else {
			removedByKey := make(map[string]loadBalancerNlbListenerModel, len(removed))
			for _, listener := range removed {
				removedByKey[loadBalancerNlbListenerKey(listener)] = listener
			}
			var newKeys []string
			for _, listener := range toBind {
				key := loadBalancerNlbListenerKey(listener)
				existing, exists := current[key]
				old, wasRemoved := removedByKey[key]
				if exists && (!wasRemoved || !loadBalancerNlbListenerEqual(existing, old)) {
					if err := r.unbind(ctx, appId, nlbId, listener); err != nil {
						rollbackErr = errors.Join(rollbackErr, err)
					}
					newKeys = append(newKeys, key)
				}
			}
			if len(newKeys) > 0 {
				if err := r.waitForListeners(ctx, appId, nlbId, nil, newKeys); err != nil {
					return errors.Join(rollbackErr, err)
				}
			}
		}
	}
	if len(removed) == 0 {
		return rollbackErr
	}
	addressType, zoneMappings, err = loadBalancerNlbResolveNetwork(ctx, r.Meta(), nlbId, addressType, zoneMappings)
	if err != nil {
		return errors.Join(rollbackErr, err)
	}
	if err := r.bind(ctx, appId, nlbId, removed, zoneMappings, addressType); err != nil {
		return errors.Join(rollbackErr, err)
	}
	if err := r.waitForListeners(ctx, appId, nlbId, removed, nil); err != nil {
		return errors.Join(rollbackErr, err)
	}
	return rollbackErr
}

func loadBalancerNlbUpdateError(err, rollbackErr error) error {
	if rollbackErr != nil {
		return fmt.Errorf("%w (rollback failed: %v)", err, rollbackErr)
	}
	return err
}

func (r *loadBalancerNlbResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state loadBalancerNlbResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	appId := state.AppId.ValueString()
	if appId == "" {
		appId = strings.Split(state.Id.ValueString(), ":")[0]
	}
	nlbId := state.NlbId.ValueString()

	instance, resolvedNlbId, found, err := r.describeInstance(ctx, appId, nlbId)
	if err != nil {
		if errs.NotFoundError(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DescribeApplicationNlbs", loadBalancerNlbTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, appId, "DescribeApplicationNlbs", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if !found {
		return
	}
	nlbId = resolvedNlbId

	current, err := loadBalancerNlbListenersFromInstance(instance)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: parsing the listeners of %s", loadBalancerNlbTypeName, appId),
			err.Error(),
		)
		return
	}

	statuses, err := loadBalancerNlbListenerStatuses(instance)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: parsing the listener statuses of %s", loadBalancerNlbTypeName, appId),
			err.Error(),
		)
		return
	}
	var removedKeys []string
	for key := range statuses {
		listener, ok := current[key]
		if ok {
			if err := r.unbind(ctx, appId, nlbId, listener); err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Deleting %s: calling UnbindNlb", loadBalancerNlbTypeName),
					errs.WrapErrorf(err, errs.DefaultErrorMsg, appId, "UnbindNlb", errs.AlibabaCloudSdkGoERROR).Error(),
				)
				return
			}
		}
		removedKeys = append(removedKeys, key)
	}
	if err := r.waitForListeners(ctx, appId, nlbId, nil, removedKeys); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the listeners to disappear", loadBalancerNlbTypeName),
			err.Error(),
		)
		return
	}
}

func (r *loadBalancerNlbResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, ":")
	if len(parts) < 1 || len(parts) > 2 || parts[0] == "" || len(parts) == 2 && parts[1] == "" {
		resp.Diagnostics.AddError("Invalid import ID", "Use the application ID, or <application_id>:<nlb_id> to select one binding when multiple NLB instances are bound.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("app_id"), parts[0])...)
	if len(parts) == 2 {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("nlb_id"), parts[1])...)
	}
}

// refresh reads the binding from DescribeApplicationNlbs and builds the state
// on top of base, which keeps the create-only arguments that SAE does not
// return. address_type and zone_mappings are read from the NLB instance only
// when the state does not carry them yet, which is the case right after an
// import.
func (r *loadBalancerNlbResource) refresh(ctx context.Context, base loadBalancerNlbResourceModel) (loadBalancerNlbResourceModel, error) {
	appId := base.AppId.ValueString()
	if appId == "" {
		appId = strings.Split(base.Id.ValueString(), ":")[0]
	}
	nlbId := base.NlbId.ValueString()

	service := NewService(r.Meta())
	object, err := service.DescribeApplicationNlbs(ctx, appId)
	if err != nil {
		if errs.NotFoundError(err) {
			return base, errLoadBalancerNlbBindingNotFound
		}
		return base, err
	}

	instances, err := loadBalancerNlbInstances(object)
	if err != nil {
		return base, err
	}
	if nlbId == "" {
		if len(instances) == 0 {
			return base, errLoadBalancerNlbBindingNotFound
		}
		if len(instances) > 1 {
			return base, fmt.Errorf("application %s has %d NLB instances bound, so the NLB binding cannot be identified by the application ID alone; import with the binding in place of a single instance or report this to the provider maintainers", appId, len(instances))
		}
		for id := range instances {
			nlbId = id
		}
	}
	rawInstance, ok := instances[nlbId]
	if !ok {
		return base, errLoadBalancerNlbBindingNotFound
	}
	instance, ok := rawInstance.(map[string]interface{})
	if !ok {
		return base, fmt.Errorf("the description of NLB instance %s has unexpected type %T", nlbId, rawInstance)
	}

	listeners, err := loadBalancerNlbListenersFromInstance(instance)
	if err != nil {
		return base, err
	}
	listenerValues := make([]loadBalancerNlbListenerModel, 0, len(listeners))
	for _, listener := range listeners {
		listenerValues = append(listenerValues, listener)
	}
	listenerSet, diags := types.SetValueFrom(ctx, loadBalancerNlbListenerObjectType(), listenerValues)
	if diags.HasError() {
		return base, fmt.Errorf("building the listeners state: %v", diags.Errors())
	}

	model := base
	model.Id = base.Id
	if model.Id.IsNull() || model.Id.IsUnknown() || model.Id.ValueString() == "" {
		model.Id = types.StringValue(appId + ":" + nlbId)
	}
	model.AppId = types.StringValue(appId)
	model.NlbId = types.StringValue(nlbId)
	model.Listeners = listenerSet
	model.DnsName = loadBalancerNlbStringValue(instance["DnsName"])
	model.CreatedBySae = loadBalancerNlbBoolValue(instance["CreatedBySae"])

	if model.AddressType.IsNull() || model.AddressType.IsUnknown() || model.ZoneMappings.IsNull() || model.ZoneMappings.IsUnknown() {
		addressType, zoneMappings, err := loadBalancerNlbNetworkFromInstance(ctx, r.Meta(), nlbId)
		if err != nil {
			return base, err
		}
		if model.AddressType.IsNull() || model.AddressType.IsUnknown() {
			model.AddressType = loadBalancerNlbStringValue(addressType)
		}
		if model.ZoneMappings.IsNull() || model.ZoneMappings.IsUnknown() {
			zoneValues, diags := types.SetValueFrom(ctx, loadBalancerNlbZoneMappingObjectType(), zoneMappings)
			if diags.HasError() {
				return base, fmt.Errorf("building the zone_mappings state: %v", diags.Errors())
			}
			model.ZoneMappings = zoneValues
		}
	}
	return model, nil
}

func (r *loadBalancerNlbResource) describeInstance(ctx context.Context, appId, nlbId string) (map[string]interface{}, string, bool, error) {
	object, err := NewService(r.Meta()).DescribeApplicationNlbs(ctx, appId)
	if err != nil {
		return nil, "", false, err
	}
	instances, err := loadBalancerNlbInstances(object)
	if err != nil {
		return nil, "", false, err
	}
	if nlbId == "" {
		if len(instances) == 0 {
			return nil, "", false, nil
		}
		if len(instances) > 1 {
			return nil, "", false, fmt.Errorf("application %s has %d NLB instances bound, so the NLB binding cannot be identified by the application ID alone", appId, len(instances))
		}
		for id := range instances {
			nlbId = id
		}
	}
	rawInstance, ok := instances[nlbId]
	if !ok {
		return nil, nlbId, false, nil
	}
	instance, ok := rawInstance.(map[string]interface{})
	if !ok {
		return nil, nlbId, false, fmt.Errorf("the description of NLB instance %s has unexpected type %T", nlbId, rawInstance)
	}
	return instance, nlbId, true, nil
}

func (r *loadBalancerNlbResource) bind(ctx context.Context, appId, nlbId string, listeners []loadBalancerNlbListenerModel, zoneMappings []loadBalancerNlbZoneMappingModel, addressType string) error {
	listenersRequest := make([]map[string]interface{}, 0, len(listeners))
	for _, listener := range listeners {
		switch listener.Protocol.ValueString() {
		case "TCP", "UDP", "TCPSSL":
		default:
			return fmt.Errorf("listener protocol %q is invalid; valid values: TCP, UDP, TCPSSL", listener.Protocol.ValueString())
		}
		for _, port := range []types.Int64{listener.Port, listener.TargetPort} {
			if port.ValueInt64() < 0 || port.ValueInt64() > 65535 {
				return fmt.Errorf("listener port %d is out of range; valid values: 0 to 65535", port.ValueInt64())
			}
		}
		if listener.CertIds.IsNull() || listener.CertIds.IsUnknown() {
			return fmt.Errorf("listener cert_ids must be configured and known before BindNlb")
		}
		item := map[string]interface{}{
			"Port":       listener.Port.ValueInt64(),
			"TargetPort": listener.TargetPort.ValueInt64(),
			"Protocol":   listener.Protocol.ValueString(),
		}
		if !listener.CertIds.IsNull() && !listener.CertIds.IsUnknown() && listener.CertIds.ValueString() != "" {
			item["CertIds"] = listener.CertIds.ValueString()
		}
		listenersRequest = append(listenersRequest, item)
	}
	listenersRaw, err := json.Marshal(listenersRequest)
	if err != nil {
		return fmt.Errorf("serializing listeners: %w", err)
	}

	request := map[string]*string{
		"AppId":     helper.StringPointer(appId),
		"NlbId":     helper.StringPointer(nlbId),
		"Listeners": helper.StringPointer(string(listenersRaw)),
	}
	if len(zoneMappings) > 0 {
		zoneMappingsRequest := make([]map[string]interface{}, 0, len(zoneMappings))
		for _, zoneMapping := range zoneMappings {
			zoneMappingsRequest = append(zoneMappingsRequest, map[string]interface{}{
				"VSwitchId": zoneMapping.VSwitchId.ValueString(),
				"ZoneId":    zoneMapping.ZoneId.ValueString(),
			})
		}
		zoneMappingsRaw, err := json.Marshal(zoneMappingsRequest)
		if err != nil {
			return fmt.Errorf("serializing zone_mappings: %w", err)
		}
		request["ZoneMappings"] = helper.StringPointer(string(zoneMappingsRaw))
	}
	if addressType != "" {
		request["AddressType"] = helper.StringPointer(addressType)
	}

	action := "BindNlb"
	response, err := helper.RetryWithPolicy(ctx, loadBalancerNlbTimeout, helper.DefaultWritePolicy().WithExtraCodes("Application.ChangerOrderRunning", "Application.InvalidStatus"), func() (map[string]interface{}, error) {
		return r.Meta().RoaPost("sae", "2019-05-06", saeApplicationNlbPath, request, nil, nil, false)
	})
	logs.AddDebug(action, response, loadBalancerNlbRequestForDebug(request))
	if err != nil {
		return err
	}
	return loadBalancerNlbCheckResponse(action, response)
}

func (r *loadBalancerNlbResource) unbind(ctx context.Context, appId, nlbId string, listener loadBalancerNlbListenerModel) error {
	request := map[string]*string{
		"AppId":    helper.StringPointer(appId),
		"NlbId":    helper.StringPointer(nlbId),
		"Protocol": helper.StringPointer(listener.Protocol.ValueString()),
		"Port":     helper.StringPointer(strconv.FormatInt(listener.Port.ValueInt64(), 10)),
	}

	action := "UnbindNlb"
	response, err := helper.RetryWithPolicy(ctx, loadBalancerNlbTimeout, helper.DefaultWritePolicy().WithExtraCodes("Application.ChangerOrderRunning", "Application.InvalidStatus"), func() (map[string]interface{}, error) {
		return r.Meta().RoaDelete("sae", "2019-05-06", saeApplicationNlbPath, request, nil, nil, false)
	})
	logs.AddDebug(action, response, loadBalancerNlbRequestForDebug(request))
	if err != nil {
		return loadBalancerNlbUnbindError(ctx, r, appId, nlbId, listener, err)
	}
	if checkErr := loadBalancerNlbCheckResponse(action, response); checkErr != nil {
		return loadBalancerNlbUnbindError(ctx, r, appId, nlbId, listener, checkErr)
	}
	return nil
}

func loadBalancerNlbRequestForDebug(request map[string]*string) map[string]interface{} {
	result := make(map[string]interface{}, len(request))
	for key, value := range request {
		if value != nil {
			result[key] = *value
		}
	}
	return result
}

// loadBalancerNlbUnbindError keeps the original unbind failure unless the
// listener is provably absent. An unreadable description must not turn a
// failed unbind into a success.
func loadBalancerNlbUnbindError(ctx context.Context, r *loadBalancerNlbResource, appId, nlbId string, listener loadBalancerNlbListenerModel, unbindErr error) error {
	gone, checkErr := loadBalancerNlbListenerGone(ctx, r, appId, nlbId, listener)
	if gone {
		return nil
	}
	return loadBalancerNlbUnbindVerificationError(unbindErr, checkErr, listener, appId)
}

// loadBalancerNlbUnbindVerificationError keeps the unbind failure and, when the
// verification read also failed, records that reason next to it.
func loadBalancerNlbUnbindVerificationError(unbindErr, checkErr error, listener loadBalancerNlbListenerModel, appId string) error {
	if checkErr == nil {
		return unbindErr
	}
	return fmt.Errorf("%w (verifying listener %s of application %s: %s)", unbindErr, loadBalancerNlbListenerKey(listener), appId, checkErr)
}

// loadBalancerNlbListenerGone reports whether the listener is already absent, so
// an unbind that lost a race with another operator does not fail the destroy.
func loadBalancerNlbListenerGone(ctx context.Context, r *loadBalancerNlbResource, appId, nlbId string, listener loadBalancerNlbListenerModel) (bool, error) {
	instance, _, found, err := r.describeInstance(ctx, appId, nlbId)
	return loadBalancerNlbListenerGoneFromDescribe(instance, found, err, listener)
}

// loadBalancerNlbListenerGoneFromDescribe decides from one description whether
// the listener is gone. A description error that is not a not-found error keeps
// the caller's failure instead of claiming the listener disappeared.
func loadBalancerNlbListenerGoneFromDescribe(instance map[string]interface{}, found bool, describeErr error, listener loadBalancerNlbListenerModel) (bool, error) {
	if describeErr != nil {
		if errs.NotFoundError(describeErr) {
			return true, nil
		}
		return false, describeErr
	}
	if !found {
		return true, nil
	}
	statuses, err := loadBalancerNlbListenerStatuses(instance)
	if err != nil {
		return false, err
	}
	_, ok := statuses[loadBalancerNlbListenerKey(listener)]
	return !ok, nil
}

// waitForListeners polls DescribeApplicationNlbs until the listeners in want
// are Bounded and the listeners in removed are gone. A removed listener that
// remains Failed after one recovery attempt is reported as an error.
func (r *loadBalancerNlbResource) waitForListeners(ctx context.Context, appId, nlbId string, want []loadBalancerNlbListenerModel, removed []string) error {
	deadline := time.Now().Add(loadBalancerNlbTimeout)
	unbindRetries := make(map[string]int, len(removed))
	for {
		instance, _, found, err := r.describeInstance(ctx, appId, nlbId)
		if err != nil {
			if !errs.NotFoundError(err) {
				return err
			}
			found = false
		}
		if !found {
			if len(want) > 0 {
				return fmt.Errorf("the NLB binding %s of application %s disappeared while waiting for the listeners to become available", nlbId, appId)
			}
			return nil
		}

		statuses, err := loadBalancerNlbListenerStatuses(instance)
		if err != nil {
			return err
		}
		for _, listener := range want {
			key := loadBalancerNlbListenerKey(listener)
			if statuses[key] == loadBalancerNlbListenerStatusFailed {
				return fmt.Errorf("listener %s of application %s failed to bind", key, appId)
			}
		}
		pending := false
		for _, key := range removed {
			if statuses[key] != loadBalancerNlbListenerStatusFailed {
				continue
			}
			if unbindRetries[key] >= 1 {
				return fmt.Errorf("listener %s of application %s failed to unbind after one recovery attempt", key, appId)
			}
			protocol, portText, _ := strings.Cut(key, ":")
			port, err := strconv.ParseInt(portText, 10, 64)
			if err != nil {
				return fmt.Errorf("listener %s has an invalid protocol and port: %w", key, err)
			}
			listener := loadBalancerNlbListenerModel{Protocol: types.StringValue(protocol), Port: types.Int64Value(port)}
			if err := r.unbind(ctx, appId, nlbId, listener); err != nil {
				return err
			}
			unbindRetries[key]++
			pending = true
		}

		for _, listener := range want {
			key := loadBalancerNlbListenerKey(listener)
			if statuses[key] != loadBalancerNlbListenerStatusBounded {
				pending = true
				break
			}
		}
		if !pending {
			for _, key := range removed {
				if _, ok := statuses[key]; ok {
					pending = true
					break
				}
			}
		}
		if !pending {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("timed out after %s waiting for the listeners of application %s (expected: %d, removed: %v, current: %v)", loadBalancerNlbTimeout, appId, len(want), removed, statuses)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(loadBalancerNlbPollInterval):
		}
	}
}

func loadBalancerNlbCheckResponse(action string, response map[string]interface{}) error {
	if response == nil {
		return nil
	}
	if success, ok := response["Success"].(bool); ok && !success {
		return fmt.Errorf("%s returned Success=false: code %v, message %v, request id %v", action, response["Code"], response["Message"], response["RequestId"])
	}
	return nil
}

func loadBalancerNlbInstances(object map[string]interface{}) (map[string]interface{}, error) {
	if object == nil {
		return map[string]interface{}{}, nil
	}
	raw, ok := object["Instances"]
	if !ok || raw == nil {
		return map[string]interface{}{}, nil
	}
	instances, ok := raw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("$.Data.Instances has unexpected type %T", raw)
	}
	return instances, nil
}

func loadBalancerNlbListenersFromInstance(instance map[string]interface{}) (map[string]loadBalancerNlbListenerModel, error) {
	result := map[string]loadBalancerNlbListenerModel{}
	raw, ok := instance["Listeners"]
	if !ok || raw == nil {
		return result, nil
	}
	listeners, ok := raw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("$.Data.Instances.Listeners has unexpected type %T", raw)
	}
	for key, rawListener := range listeners {
		listener, ok := rawListener.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("listener %s has unexpected type %T", key, rawListener)
		}
		port, ok := loadBalancerNlbListenerPort(listener["Port"])
		if !ok {
			return nil, fmt.Errorf("listener %s has no valid Port: %v", key, listener["Port"])
		}
		protocol := loadBalancerNlbStringValue(listener["Protocol"]).ValueString()
		targetPort, ok := loadBalancerNlbListenerPort(listener["TargetPort"])
		if !ok {
			if loadBalancerNlbListenerMissingTargetPortUnbinding(listener) {
				continue
			}
			return nil, fmt.Errorf("listener %s has no valid TargetPort: %v", key, listener["TargetPort"])
		}
		result[loadBalancerNlbListenerKeyValues(protocol, port)] = loadBalancerNlbListenerModel{
			Port:       types.Int64Value(port),
			TargetPort: types.Int64Value(targetPort),
			Protocol:   types.StringValue(protocol),
			// cert_ids is a required member of the listener object type under
			// protocol 5, so an absent value must stay "" instead of null.
			CertIds: types.StringValue(loadBalancerNlbStringOrEmpty(loadBalancerNlbStringValue(listener["CertIds"]))),
		}
	}
	return result, nil
}

func loadBalancerNlbListenerMissingTargetPortUnbinding(listener map[string]interface{}) bool {
	return listener["TargetPort"] == nil && loadBalancerNlbStringValue(listener["Status"]).ValueString() == "Unbinding"
}

func loadBalancerNlbListenerStatuses(instance map[string]interface{}) (map[string]string, error) {
	result := map[string]string{}
	raw, ok := instance["Listeners"]
	if !ok || raw == nil {
		return result, nil
	}
	listeners, ok := raw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("$.Data.Instances.Listeners has unexpected type %T", raw)
	}
	for key, rawListener := range listeners {
		listener, ok := rawListener.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("listener %s has unexpected type %T", key, rawListener)
		}
		port, ok := loadBalancerNlbListenerPort(listener["Port"])
		if !ok {
			return nil, fmt.Errorf("listener %s has no valid Port: %v", key, listener["Port"])
		}
		protocol := loadBalancerNlbStringValue(listener["Protocol"]).ValueString()
		result[loadBalancerNlbListenerKeyValues(protocol, port)] = loadBalancerNlbStringValue(listener["Status"]).ValueString()
	}
	return result, nil
}

func loadBalancerNlbListenerKey(listener loadBalancerNlbListenerModel) string {
	return loadBalancerNlbListenerKeyValues(listener.Protocol.ValueString(), listener.Port.ValueInt64())
}

func loadBalancerNlbListenerKeyValues(protocol string, port int64) string {
	return strings.ToUpper(protocol) + ":" + strconv.FormatInt(port, 10)
}

func loadBalancerNlbListenerEqual(a, b loadBalancerNlbListenerModel) bool {
	return a.TargetPort.ValueInt64() == b.TargetPort.ValueInt64() &&
		loadBalancerNlbStringOrEmpty(a.CertIds) == loadBalancerNlbStringOrEmpty(b.CertIds)
}

func loadBalancerNlbStringOrEmpty(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

func loadBalancerNlbStringValue(raw interface{}) types.String {
	if raw == nil {
		return types.StringNull()
	}
	if value, ok := raw.(string); ok {
		if value == "" {
			return types.StringNull()
		}
		return types.StringValue(value)
	}
	return types.StringValue(fmt.Sprint(raw))
}

func loadBalancerNlbBoolValue(raw interface{}) types.Bool {
	switch value := raw.(type) {
	case nil:
		return types.BoolNull()
	case bool:
		return types.BoolValue(value)
	case string:
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return types.BoolNull()
		}
		return types.BoolValue(parsed)
	}
	return types.BoolNull()
}

func loadBalancerNlbListenerPort(raw interface{}) (int64, bool) {
	port, ok := loadBalancerNlbInt64(raw)
	if !ok || port < 0 || port > 65535 {
		return 0, false
	}
	return port, true
}

func loadBalancerNlbInt64(raw interface{}) (int64, bool) {
	switch value := raw.(type) {
	case float64:
		if math.IsNaN(value) || math.IsInf(value, 0) || math.Trunc(value) != value || value < math.MinInt64 || value >= math.MaxInt64 {
			return 0, false
		}
		return int64(value), true
	case int:
		return int64(value), true
	case int64:
		return value, true
	case json.Number:
		parsed, err := value.Int64()
		if err != nil {
			return 0, false
		}
		return parsed, true
	case string:
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return 0, false
		}
		return parsed, true
	}
	return 0, false
}

func loadBalancerNlbResolveNetwork(ctx context.Context, client *connectivity.AliyunClient, nlbId, addressType string, zoneMappings []loadBalancerNlbZoneMappingModel) (string, []loadBalancerNlbZoneMappingModel, error) {
	if addressType != "" && len(zoneMappings) >= 2 {
		return addressType, zoneMappings, nil
	}
	nlbAddressType, nlbZoneMappings, err := loadBalancerNlbNetworkFromInstance(ctx, client, nlbId)
	if err != nil {
		return "", nil, err
	}
	if addressType == "" {
		addressType = nlbAddressType
	}
	if len(zoneMappings) == 0 {
		zoneMappings = nlbZoneMappings
	}
	if len(zoneMappings) == 1 && len(nlbZoneMappings) >= 2 {
		return "", nil, fmt.Errorf("NLB instance %s has %d zone mappings; BindNlb requires at least two zone_mappings when the region supports multiple zones", nlbId, len(nlbZoneMappings))
	}
	return addressType, zoneMappings, nil
}

// loadBalancerNlbNetworkFromInstance reads the address type and zone mappings
// of the NLB instance. BindNlb needs both, and SAE's own description endpoint
// does not return them.
func loadBalancerNlbNetworkFromInstance(ctx context.Context, client *connectivity.AliyunClient, nlbId string) (string, []loadBalancerNlbZoneMappingModel, error) {
	action := "GetLoadBalancerAttribute"
	request := map[string]interface{}{
		"LoadBalancerId": nlbId,
		"RegionId":       client.RegionId,
		"ClientToken":    helper.BuildClientToken(action),
	}
	object, err := helper.RetryWithPolicy(ctx, loadBalancerNlbTimeout, helper.DefaultReadPolicy().WithExtraCodes("OperationFailed.GetXipFailed"), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "Nlb", "2022-04-30", action, nil, request)
	})
	logs.AddDebug(action, object, request)
	if err != nil {
		return "", nil, err
	}
	addressType := loadBalancerNlbStringValue(object["AddressType"]).ValueString()
	zoneMappings := make([]loadBalancerNlbZoneMappingModel, 0)
	rawZoneMappings, ok := object["ZoneMappings"]
	if ok && rawZoneMappings != nil {
		zones, ok := rawZoneMappings.([]interface{})
		if !ok {
			return "", nil, fmt.Errorf("NLB instance %s ZoneMappings has unexpected type %T", nlbId, rawZoneMappings)
		}
		for index, rawZoneMapping := range zones {
			zoneMapping, ok := rawZoneMapping.(map[string]interface{})
			if !ok {
				return "", nil, fmt.Errorf("NLB instance %s zone mapping %d has unexpected type %T", nlbId, index, rawZoneMapping)
			}
			vSwitchId, ok := zoneMapping["VSwitchId"].(string)
			if !ok || vSwitchId == "" {
				return "", nil, fmt.Errorf("NLB instance %s zone mapping %d has no valid VSwitchId: %v", nlbId, index, zoneMapping["VSwitchId"])
			}
			zoneId, ok := zoneMapping["ZoneId"].(string)
			if !ok || zoneId == "" {
				return "", nil, fmt.Errorf("NLB instance %s zone mapping %d has no valid ZoneId: %v", nlbId, index, zoneMapping["ZoneId"])
			}
			zoneMappings = append(zoneMappings, loadBalancerNlbZoneMappingModel{
				VSwitchId: types.StringValue(vSwitchId),
				ZoneId:    types.StringValue(zoneId),
			})
		}
	}
	if len(zoneMappings) == 0 {
		return "", nil, fmt.Errorf("NLB instance %s returned no zone mappings, so the application cannot be bound to it", nlbId)
	}
	return addressType, zoneMappings, nil
}
