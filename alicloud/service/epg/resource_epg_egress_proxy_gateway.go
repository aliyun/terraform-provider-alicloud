package epg

import (
	"context"
	stderrors "errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	egressProxyGatewayTypeName            = "alicloud_epg_egress_proxy_gateway"
	egressProxyGatewayListenerBatchMax    = 20
	egressProxyGatewayZoneMappingMax      = 20
	egressProxyGatewayListenerNotFound    = "ResourceNotFound.ListenerProperties"
	egressProxyGatewayListenerMaxRetry    = 3
	egressProxyGatewayIncorrectStatusCode = "IncorrectStatus.EgressProxyGateway"
	egressProxyGatewayObserveTimeout      = 2 * time.Minute
)

var egressProxyGatewayDependencyStatusCodes = []string{
	"IncorrectStatus.EgressProxyIpPool",
	"IncorrectStatus.EgressProxyConfiguration",
}

var (
	_ resource.Resource                   = &egressProxyGatewayResource{}
	_ resource.ResourceWithImportState    = &egressProxyGatewayResource{}
	_ resource.ResourceWithModifyPlan     = &egressProxyGatewayResource{}
	_ resource.ResourceWithValidateConfig = &egressProxyGatewayResource{}
)

func NewEgressProxyGatewayResource() resource.Resource {
	return &egressProxyGatewayResource{}
}

type egressProxyGatewayResource struct {
	fwadapt.ResourceBase
}

type egressProxyGatewayZoneMappingModel struct {
	ZoneId    types.String `tfsdk:"zone_id"`
	VSwitchId types.String `tfsdk:"vswitch_id"`
}

var egressProxyGatewayZoneMappingObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"zone_id":    types.StringType,
	"vswitch_id": types.StringType,
}}

type egressProxyGatewayListenerModel struct {
	Port     types.Int64  `tfsdk:"port"`
	Protocol types.String `tfsdk:"protocol"`
}

var egressProxyGatewayListenerObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"port":     types.Int64Type,
	"protocol": types.StringType,
}}

var egressProxyGatewayTlsAttrTypes = map[string]attr.Type{
	"tls_intercept_mode":        types.StringType,
	"private_ca_certificate_id": types.StringType,
}

var egressProxyGatewayTlsObjectType = types.ObjectType{AttrTypes: egressProxyGatewayTlsAttrTypes}

type egressProxyGatewayModel struct {
	Id                         types.String   `tfsdk:"id"`
	Timeouts                   timeouts.Value `tfsdk:"timeouts"`
	EgressProxyGatewayId       types.String   `tfsdk:"egress_proxy_gateway_id"`
	EgressProxyGatewayName     types.String   `tfsdk:"egress_proxy_gateway_name"`
	Description                types.String   `tfsdk:"description"`
	VpcId                      types.String   `tfsdk:"vpc_id"`
	EgressProxyConfigurationId types.String   `tfsdk:"egress_proxy_configuration_id"`
	ZoneMappings               types.Set      `tfsdk:"zone_mappings"`
	ListenerProperties         types.Set      `tfsdk:"listener_properties"`
	TlsInterceptProperties     types.Object   `tfsdk:"tls_intercept_properties"`
	DefaultEgressProxyIpPoolId types.String   `tfsdk:"default_egress_proxy_ip_pool_id"`
	ResourceGroupId            types.String   `tfsdk:"resource_group_id"`
	Tags                       types.Map      `tfsdk:"tags"`
	Status                     types.String   `tfsdk:"status"`
	DnsName                    types.String   `tfsdk:"dns_name"`
	CreateTime                 types.String   `tfsdk:"create_time"`
	RegionId                   types.String   `tfsdk:"region_id"`
}

func (r *egressProxyGatewayResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = egressProxyGatewayTypeName
}

func (r *egressProxyGatewayResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config egressProxyGatewayModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	validateEgressProxyGatewayName(&config, &resp.Diagnostics)
	validateEgressProxyGatewayZoneMappings(&config, &resp.Diagnostics)
	validateEgressProxyGatewayListeners(&config, &resp.Diagnostics)
}

func validateEgressProxyGatewayName(config *egressProxyGatewayModel, diags *diag.Diagnostics) {
	name := config.EgressProxyGatewayName
	if name.IsNull() || name.IsUnknown() {
		return
	}
	attributePath := path.Root("egress_proxy_gateway_name")
	value := name.ValueString()
	if length := utf8.RuneCountInString(value); length < 2 || length > 128 {
		diags.AddAttributeError(attributePath, "Invalid egress_proxy_gateway_name", "egress_proxy_gateway_name must contain 2 to 128 characters.")
		return
	}
	for index, character := range []rune(value) {
		valid := isEpgASCIILetterOrHan(character)
		if index > 0 {
			valid = valid || character >= '0' && character <= '9' || character == '.' || character == '_' || character == '-'
		}
		if !valid {
			diags.AddAttributeError(attributePath, "Invalid egress_proxy_gateway_name", "egress_proxy_gateway_name must start with an ASCII letter or Chinese character and contain only ASCII letters, Chinese characters, digits, periods (.), underscores (_) and hyphens (-).")
			return
		}
	}
}

func validateEgressProxyGatewayZoneMappings(config *egressProxyGatewayModel, diags *diag.Diagnostics) {
	zones := config.ZoneMappings
	if zones.IsNull() || zones.IsUnknown() {
		return
	}
	attributePath := path.Root("zone_mappings")
	elements := zones.Elements()
	if len(elements) == 0 {
		diags.AddAttributeError(attributePath, "At least one zone_mappings entry is required", "zone_mappings must contain at least one entry: CreateEgressProxyGateway requires the zone mappings and changing zone_mappings replaces the gateway.")
		return
	}
	if len(elements) > egressProxyGatewayZoneMappingMax {
		diags.AddAttributeError(attributePath, "Too many zone_mappings", fmt.Sprintf("zone_mappings supports at most %d entries: CreateEgressProxyGateway accepts at most %d zone mappings and the gateway has no API to add zone mappings after creation.", egressProxyGatewayZoneMappingMax, egressProxyGatewayZoneMappingMax))
	}
	seenZones := make(map[string]struct{}, len(elements))
	seenVSwitches := make(map[string]struct{}, len(elements))
	for _, element := range elements {
		zone, ok := element.(types.Object)
		if !ok || zone.IsNull() || zone.IsUnknown() {
			continue
		}
		attributes := zone.Attributes()
		zoneAttr, zoneAttrOK := attributes["zone_id"].(types.String)
		switch {
		case !zoneAttrOK || zoneAttr.IsNull():
			diags.AddAttributeError(attributePath, "Invalid zone_mappings entry", "zone_mappings entries require a non-null zone_id and vswitch_id.")
		case zoneAttr.IsUnknown():
		default:
			zoneId := zoneAttr.ValueString()
			if zoneId == "" {
				diags.AddAttributeError(attributePath, "Invalid zone_mappings entry", "zone_mappings entries require a non-empty zone_id and vswitch_id.")
			} else if _, duplicate := seenZones[zoneId]; duplicate {
				diags.AddAttributeError(attributePath, "Duplicate zone_mappings zone_id", fmt.Sprintf("zone_mappings must use distinct zone_id values; zone_id %q is configured more than once.", zoneId))
			} else {
				seenZones[zoneId] = struct{}{}
			}
		}
		vswitchAttr, vswitchAttrOK := attributes["vswitch_id"].(types.String)
		switch {
		case !vswitchAttrOK || vswitchAttr.IsNull():
			diags.AddAttributeError(attributePath, "Invalid zone_mappings entry", "zone_mappings entries require a non-null zone_id and vswitch_id.")
		case vswitchAttr.IsUnknown():
		default:
			vswitchId := vswitchAttr.ValueString()
			if vswitchId == "" {
				diags.AddAttributeError(attributePath, "Invalid zone_mappings entry", "zone_mappings entries require a non-empty zone_id and vswitch_id.")
			} else if _, duplicate := seenVSwitches[vswitchId]; duplicate {
				diags.AddAttributeError(attributePath, "Duplicate zone_mappings vswitch_id", fmt.Sprintf("zone_mappings must use distinct vswitch_id values; vswitch_id %q is configured more than once.", vswitchId))
			} else {
				seenVSwitches[vswitchId] = struct{}{}
			}
		}
	}
}

func validateEgressProxyGatewayListeners(config *egressProxyGatewayModel, diags *diag.Diagnostics) {
	listeners := config.ListenerProperties
	if listeners.IsNull() || listeners.IsUnknown() {
		return
	}
	attributePath := path.Root("listener_properties")
	seenPorts := make(map[int64]struct{})
	for _, element := range listeners.Elements() {
		listener, ok := element.(types.Object)
		if !ok || listener.IsNull() || listener.IsUnknown() {
			continue
		}
		attributes := listener.Attributes()
		portAttr, portAttrOK := attributes["port"].(types.Int64)
		switch {
		case !portAttrOK || portAttr.IsNull():
			diags.AddAttributeError(attributePath, "Invalid listener port", "listener_properties port is required and must be between 1 and 65535.")
		case portAttr.IsUnknown():
		default:
			port := portAttr.ValueInt64()
			if port < 1 || port > 65535 {
				diags.AddAttributeError(attributePath, "Invalid listener port", fmt.Sprintf("listener_properties port must be between 1 and 65535, got %d.", port))
			} else if _, duplicate := seenPorts[port]; duplicate {
				diags.AddAttributeError(attributePath, "Duplicate listener port", fmt.Sprintf("listener_properties must use each port at most once; port %d is configured more than once.", port))
			} else {
				seenPorts[port] = struct{}{}
			}
		}
		protocolAttr, protocolAttrOK := attributes["protocol"].(types.String)
		switch {
		case !protocolAttrOK || protocolAttr.IsNull():
			diags.AddAttributeError(attributePath, "Invalid listener protocol", "listener_properties protocol is required and must be HTTP or HTTPS.")
		case protocolAttr.IsUnknown():
		default:
			switch protocolAttr.ValueString() {
			case "HTTP", "HTTPS":
			default:
				diags.AddAttributeError(attributePath, "Invalid listener protocol", fmt.Sprintf("listener_properties protocol must be HTTP or HTTPS, got %q.", protocolAttr.ValueString()))
			}
		}
	}
}

func (r *egressProxyGatewayResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an Egress Proxy Gateway resource for the EPG product.",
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
				Description: "The ID of the resource. It equals the `egress_proxy_gateway_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"egress_proxy_gateway_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the egress proxy gateway.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"egress_proxy_gateway_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the egress proxy gateway. It is 2 to 128 characters long, must start with a letter or a Chinese character, and may contain digits, periods (.), underscores (_) and hyphens (-).",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The description of the egress proxy gateway. It is 2 to 256 characters long and may contain Chinese characters, ASCII letters, digits, commas (,), periods (.), semicolons (;), forward slashes (/), at signs (@), underscores (_) and hyphens (-). Removing the argument keeps the stored description.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.UTF8LengthBetween(2, 256),
				},
			},
			"vpc_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the VPC the gateway belongs to. The VSwitches in `zone_mappings` must belong to this VPC. Changing the VPC replaces the gateway.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"egress_proxy_configuration_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the egress proxy configuration the gateway uses. Changing the configuration replaces the gateway.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"zone_mappings": schema.SetAttribute{
				Required:    true,
				ElementType: egressProxyGatewayZoneMappingObjectType,
				Description: "The availability zone and VSwitch mappings. At least one mapping is required. If the region supports two or more zones, at least two mappings are required. A gateway supports at most 20 zone mappings. Changing the mappings replaces the gateway. See [`zone_mappings`](#zone_mappings) below.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
			},
			"listener_properties": schema.SetAttribute{
				Required:    true,
				ElementType: egressProxyGatewayListenerObjectType,
				Description: "The listeners of the gateway, each with a `port` (1 to 65535) and a `protocol` (`HTTP` or `HTTPS`). At least one listener is required when creating or replacing the gateway, and the same port cannot be used by more than one listener on the same gateway. The provider sends listeners in batches of at most 20 per request: creating a gateway with more than 20 listeners creates it with the first 20 and adds the remaining listeners in batches of at most 20 through the update API. An existing gateway can be updated to an empty set to remove all listeners. Adding or removing a listener updates the gateway in place. See [`listener_properties`](#listener_properties) below.",
			},
			"tls_intercept_properties": schema.ObjectAttribute{
				Optional:       true,
				Computed:       true,
				AttributeTypes: egressProxyGatewayTlsAttrTypes,
				Description:    "The TLS interception properties: `tls_intercept_mode` (`enable` or `disable`) and `private_ca_certificate_id`. Both keys are required inside the object. The certificate ID must not be empty when `tls_intercept_mode` is `enable`, and must be set to `null` or an empty string when `tls_intercept_mode` is `disable`. When the whole object is omitted, the existing TLS interception setting is kept.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Object{
					egressProxyGatewayTLSValidator{},
				},
			},
			"default_egress_proxy_ip_pool_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The ID of the default egress proxy IP pool. Traffic that matches no egress rule uses this pool. Removing the argument keeps the stored value.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"resource_group_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The ID of the resource group. Removing the argument keeps the stored value. Changing it moves the gateway to the target resource group.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"tags": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "A map of tags assigned to the gateway. Updating the map adds, changes or removes tags through the EPG tag APIs.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the gateway. Valid values are `Provisioning`, `Active`, `Configuring` and `Inactive`.",
			},
			"dns_name": schema.StringAttribute{
				Computed:    true,
				Description: "The DNS name of the gateway.",
			},
			"create_time": schema.StringAttribute{
				Computed:    true,
				Description: "The time the gateway was created, in UTC.",
			},
			"region_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the region.",
			},
		},
	}
}

func (r *egressProxyGatewayResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	var plan egressProxyGatewayModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	creating := req.State.Raw.IsNull()
	replacing := false
	if !creating {
		var state egressProxyGatewayModel
		resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
		if resp.Diagnostics.HasError() {
			return
		}
		replacing = !plan.VpcId.Equal(state.VpcId) ||
			!plan.EgressProxyConfigurationId.Equal(state.EgressProxyConfigurationId) ||
			!plan.ZoneMappings.Equal(state.ZoneMappings)
	}
	if !creating && !replacing {
		return
	}
	if replacing {
		if plan.EgressProxyGatewayName.IsUnknown() {
			resp.Diagnostics.AddAttributeError(
				path.Root("egress_proxy_gateway_name"),
				"egress_proxy_gateway_name must be known when replacing the gateway",
				"egress_proxy_gateway_name must be known before the gateway is replaced; a name resolved only at apply time is validated after the old gateway has already been destroyed.",
			)
		}
		if egressProxyGatewaySetHasUnknownElements(plan.ZoneMappings) {
			resp.Diagnostics.AddAttributeError(
				path.Root("zone_mappings"),
				"zone_mappings must be known when replacing the gateway",
				"zone_mappings must contain only known zone and VSwitch values before the gateway is replaced; values resolved only at apply time are validated after the old gateway has already been destroyed.",
			)
		}
		if egressProxyGatewaySetHasUnknownElements(plan.ListenerProperties) {
			resp.Diagnostics.AddAttributeError(
				path.Root("listener_properties"),
				"listener_properties must be known when replacing the gateway",
				"listener_properties must contain at least one known listener before the gateway is replaced; an unknown listener set could resolve to an empty or invalid set after the old gateway has already been destroyed.",
			)
		}
		if egressProxyGatewayObjectHasUnknown(plan.TlsInterceptProperties) {
			resp.Diagnostics.AddAttributeError(
				path.Root("tls_intercept_properties"),
				"tls_intercept_properties must be known when replacing the gateway",
				"tls_intercept_properties must contain only known tls_intercept_mode and private_ca_certificate_id values before the gateway is replaced; values resolved only at apply time are validated after the old gateway has already been destroyed.",
			)
		}
	}
	if !egressProxyGatewaySetHasUnknownElements(plan.ListenerProperties) && !plan.ListenerProperties.IsNull() && len(plan.ListenerProperties.Elements()) == 0 {
		resp.Diagnostics.AddAttributeError(
			path.Root("listener_properties"),
			"At least one listener is required at creation or replacement",
			"listener_properties must contain at least one listener when creating or replacing an egress proxy gateway; only an in-place update of an existing gateway can remove all listeners.",
		)
	}
}

func egressProxyGatewaySetHasUnknownElements(set types.Set) bool {
	if set.IsUnknown() {
		return true
	}
	if set.IsNull() {
		return false
	}
	for _, element := range set.Elements() {
		if element == nil || element.IsUnknown() {
			return true
		}
		if element.IsNull() {
			continue
		}
		object, ok := element.(types.Object)
		if !ok {
			continue
		}
		for _, attribute := range object.Attributes() {
			if attribute.IsUnknown() {
				return true
			}
		}
	}
	return false
}

func egressProxyGatewayObjectHasUnknown(object types.Object) bool {
	if object.IsUnknown() {
		return true
	}
	if object.IsNull() {
		return false
	}
	for _, attribute := range object.Attributes() {
		if attribute.IsUnknown() {
			return true
		}
	}
	return false
}

func (r *egressProxyGatewayResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan egressProxyGatewayModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	validateEgressProxyGatewayName(&plan, &resp.Diagnostics)
	validateEgressProxyGatewayZoneMappings(&plan, &resp.Diagnostics)
	validateEgressProxyGatewayListeners(&plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, 15*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	zoneMappings, err := egressProxyGatewayZoneMappingsRequest(opCtx, &plan)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("zone_mappings"), fmt.Sprintf("Creating %s: reading zone_mappings", egressProxyGatewayTypeName), err.Error())
		return
	}
	listeners, err := egressProxyGatewayListenersRequest(opCtx, &plan)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("listener_properties"), fmt.Sprintf("Creating %s: reading listener_properties", egressProxyGatewayTypeName), err.Error())
		return
	}
	if len(listeners) == 0 {
		resp.Diagnostics.AddAttributeError(
			path.Root("listener_properties"),
			"At least one listener is required at creation",
			"listener_properties must contain at least one listener when creating an egress proxy gateway.",
		)
		return
	}
	sort.Slice(listeners, func(i, j int) bool {
		leftPort, rightPort := intValue(listeners[i]["Port"]), intValue(listeners[j]["Port"])
		if leftPort != rightPort {
			return leftPort < rightPort
		}
		return objectString(listeners[i], "Protocol") < objectString(listeners[j], "Protocol")
	})
	createListeners := listeners
	var pendingListeners []map[string]interface{}
	if len(createListeners) > egressProxyGatewayListenerBatchMax {
		pendingListeners = createListeners[egressProxyGatewayListenerBatchMax:]
		createListeners = createListeners[:egressProxyGatewayListenerBatchMax]
	}

	desiredTags := make(map[string]string)
	if !plan.Tags.IsNull() && !plan.Tags.IsUnknown() {
		resp.Diagnostics.Append(plan.Tags.ElementsAs(opCtx, &desiredTags, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	createTagEntries := tagEntries(desiredTags)
	tagsInCreate := make(map[string]string)
	if len(createTagEntries) > tagBatchSize {
		createTagEntries = createTagEntries[:tagBatchSize]
	}
	for _, entry := range createTagEntries {
		key, _ := entry["Key"].(string)
		value, _ := entry["Value"].(string)
		tagsInCreate[key] = value
	}

	request := map[string]interface{}{
		"EgressProxyGatewayName":     plan.EgressProxyGatewayName.ValueString(),
		"VpcId":                      plan.VpcId.ValueString(),
		"EgressProxyConfigurationId": plan.EgressProxyConfigurationId.ValueString(),
		"ZoneMappings":               zoneMappings,
		"ListenerProperties":         createListeners,
		"ClientToken":                helper.BuildClientToken("CreateEgressProxyGateway"),
	}
	if len(createTagEntries) > 0 {
		request["Tag"] = createTagEntries
	}
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
		request["Description"] = plan.Description.ValueString()
	}
	if !plan.TlsInterceptProperties.IsNull() && !plan.TlsInterceptProperties.IsUnknown() {
		request["TlsInterceptProperties"] = egressProxyGatewayTlsRequest(&plan)
	}
	if !plan.ResourceGroupId.IsNull() && !plan.ResourceGroupId.IsUnknown() {
		request["ResourceGroupId"] = plan.ResourceGroupId.ValueString()
	}

	response, missingID, err := egressProxyGatewayCreateWithReplay(opCtx, r.Meta(), request)
	id, _ := response["EgressProxyGatewayId"].(string)
	if err != nil && !epgCreateOutcomeUnknown(err) && !epgCreateErrorIs(err, errEgressProxyGatewayCreateReplayExhausted) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateEgressProxyGateway", egressProxyGatewayTypeName),
			egressProxyGatewayCreateError(err, plan.EgressProxyGatewayName.ValueString()).Error(),
		)
		return
	}
	if err != nil || id == "" {
		summary := fmt.Sprintf("Creating %s: calling CreateEgressProxyGateway", egressProxyGatewayTypeName)
		ambiguousErr := err
		if missingID {
			summary = fmt.Sprintf("Creating %s: CreateEgressProxyGateway returned no usable EgressProxyGatewayId", egressProxyGatewayTypeName)
		}
		if ambiguousErr == nil {
			ambiguousErr = fmt.Errorf("the successful response did not carry EgressProxyGatewayId: %v", response)
		}
		// The read-only verification keeps its own bounded budget so a create
		// that already elapsed its operation timeout can still report what
		// the service holds for this name, VPC and configuration.
		observeCtx, cancelObserve := context.WithTimeout(context.WithoutCancel(ctx), egressProxyGatewayObserveTimeout)
		observation := egressProxyGatewayObserveAmbiguousCreate(observeCtx, r.Meta(), &plan, zoneMappings, createListeners)
		cancelObserve()
		resp.Diagnostics.AddError(
			summary,
			egressProxyGatewayCreateAmbiguousUnresolvedError(ambiguousErr, plan.EgressProxyGatewayName.ValueString(), observation).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(opCtx, path.Root("id"), types.StringValue(id))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(opCtx, path.Root("egress_proxy_gateway_id"), types.StringValue(id))...)
	if resp.Diagnostics.HasError() {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s %s: saving the new gateway id into state", egressProxyGatewayTypeName, id),
			fmt.Sprintf("gateway %q was created by CreateEgressProxyGateway, but saving the new gateway id into Terraform state failed. Verify the gateway in EPG and, if Terraform should still manage it, import it with `terraform import alicloud_epg_egress_proxy_gateway.<name> %s`.", id, id),
		)
		return
	}

	if err := egressProxyGatewayWaitActive(opCtx, r.Meta(), id, deadline); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s %s: waiting for status Active", egressProxyGatewayTypeName, id),
			egressProxyGatewayCreateIncompleteDetail(id, "waiting for the gateway to become Active", err),
		)
		return
	}

	for start := 0; start < len(pendingListeners); start += egressProxyGatewayListenerBatchMax {
		end := start + egressProxyGatewayListenerBatchMax
		if end > len(pendingListeners) {
			end = len(pendingListeners)
		}
		updateRequest := map[string]interface{}{
			"EgressProxyGatewayId":  id,
			"AddListenerProperties": pendingListeners[start:end],
			"ClientToken":           helper.BuildClientToken("UpdateEgressProxyGatewayAttribute"),
		}
		if _, err := egressProxyGatewayUpdateAttribute(opCtx, r.Meta(), id, updateRequest, deadline); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s %s: adding listener_properties beyond the first %d", egressProxyGatewayTypeName, id, egressProxyGatewayListenerBatchMax),
				egressProxyGatewayCreateIncompleteDetail(id, "adding listener_properties beyond the first batch", err),
			)
			return
		}
		if err := egressProxyGatewayWaitActive(opCtx, r.Meta(), id, deadline); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s %s: waiting for status Active after adding listener_properties", egressProxyGatewayTypeName, id),
				egressProxyGatewayCreateIncompleteDetail(id, "waiting for the gateway to become Active after adding listener_properties", err),
			)
			return
		}
	}

	// CreateEgressProxyGateway does not accept a default IP pool, so a pool
	// configured at creation is applied through the update API once the
	// gateway is active.
	if !plan.DefaultEgressProxyIpPoolId.IsNull() && !plan.DefaultEgressProxyIpPoolId.IsUnknown() && plan.DefaultEgressProxyIpPoolId.ValueString() != "" {
		updateRequest := map[string]interface{}{
			"EgressProxyGatewayId":       id,
			"DefaultEgressProxyIpPoolId": plan.DefaultEgressProxyIpPoolId.ValueString(),
			"ClientToken":                helper.BuildClientToken("UpdateEgressProxyGatewayAttribute"),
		}
		if _, err := egressProxyGatewayUpdateAttribute(opCtx, r.Meta(), id, updateRequest, deadline); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s %s: applying default_egress_proxy_ip_pool_id", egressProxyGatewayTypeName, id),
				egressProxyGatewayCreateIncompleteDetail(id, "applying default_egress_proxy_ip_pool_id", err),
			)
			return
		}
		if err := egressProxyGatewayWaitActive(opCtx, r.Meta(), id, deadline); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s %s: waiting for status Active after applying the default IP pool", egressProxyGatewayTypeName, id),
				egressProxyGatewayCreateIncompleteDetail(id, "waiting for the gateway to become Active after applying the default IP pool", err),
			)
			return
		}
	}

	if len(desiredTags) > len(tagsInCreate) {
		if err := updateTags(opCtx, r.Meta(), egressProxyGatewayTypeName, egressProxyGatewayResourceType, id, tagsInCreate, desiredTags); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s %s: writing tags", egressProxyGatewayTypeName, id),
				egressProxyGatewayCreateIncompleteDetail(id, "writing tags", err),
			)
			return
		}
	}

	object, err := describeEgressProxyGateway(opCtx, r.Meta(), egressProxyGatewayTypeName, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s %s after create", egressProxyGatewayTypeName, id),
			egressProxyGatewayCreateIncompleteDetail(id, "reading the gateway back after create", err),
		)
		return
	}
	if err := validateEgressProxyGatewayDescribeResponse(id, object); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s %s after create: validating GetEgressProxyGatewayAttribute response", egressProxyGatewayTypeName, id),
			egressProxyGatewayCreateIncompleteDetail(id, "validating the gateway response after create", err),
		)
		return
	}
	state, stateDiags := egressProxyGatewayStateFromObject(opCtx, object, &plan, id, r.Meta().RegionId)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s %s: mapping the response into state", egressProxyGatewayTypeName, id),
			egressProxyGatewayCreateIncompleteDetail(id, "mapping the gateway response into Terraform state", fmt.Errorf("response mapping failed")),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(opCtx, state)...)
}

func egressProxyGatewayCreateIncompleteDetail(id, step string, err error) string {
	return fmt.Sprintf("gateway %q was created by CreateEgressProxyGateway, but %s failed: %v. The gateway id is preserved in the Terraform state; verify the gateway in EPG, fix the cause and re-apply to converge, or re-import it with `terraform import alicloud_epg_egress_proxy_gateway.<name> %s` if the state entry is lost.", id, step, err, id)
}

func validateEgressProxyGatewayDescribeResponse(id string, object map[string]interface{}) error {
	responseID, ok := object["EgressProxyGatewayId"].(string)
	if !ok {
		return fmt.Errorf("GetEgressProxyGatewayAttribute response for gateway %q has EgressProxyGatewayId of type %T, not a string", id, object["EgressProxyGatewayId"])
	}
	if responseID == "" {
		return fmt.Errorf("GetEgressProxyGatewayAttribute response for gateway %q is missing EgressProxyGatewayId", id)
	}
	if responseID != id {
		return fmt.Errorf("GetEgressProxyGatewayAttribute returned gateway %q for requested gateway %q", responseID, id)
	}
	for _, key := range []string{"EgressProxyGatewayName", "VpcId", "EgressProxyConfigurationId", "Status"} {
		value, ok := object[key].(string)
		if !ok {
			return fmt.Errorf("GetEgressProxyGatewayAttribute response for gateway %q has %s of type %T, not a string", id, key, object[key])
		}
		if value == "" {
			return fmt.Errorf("GetEgressProxyGatewayAttribute response for gateway %q is missing %s", id, key)
		}
	}
	zones, ok := object["ZoneMappings"].([]interface{})
	if !ok {
		return fmt.Errorf("GetEgressProxyGatewayAttribute response for gateway %q has ZoneMappings of type %T, not a list", id, object["ZoneMappings"])
	}
	if len(zones) == 0 {
		return fmt.Errorf("GetEgressProxyGatewayAttribute response for gateway %q has no ZoneMappings entries", id)
	}
	for index, raw := range zones {
		zone, ok := raw.(map[string]interface{})
		if !ok {
			return fmt.Errorf("GetEgressProxyGatewayAttribute response for gateway %q ZoneMappings[%d] is %T, not an object", id, index, raw)
		}
		for _, key := range []string{"ZoneId", "VSwitchId"} {
			value, ok := zone[key].(string)
			if !ok {
				return fmt.Errorf("GetEgressProxyGatewayAttribute response for gateway %q ZoneMappings[%d] has %s of type %T, not a string", id, index, key, zone[key])
			}
			if value == "" {
				return fmt.Errorf("GetEgressProxyGatewayAttribute response for gateway %q ZoneMappings[%d] is missing %s", id, index, key)
			}
		}
	}
	if raw, ok := object["ListenerProperties"]; ok && raw != nil {
		listeners, ok := raw.([]interface{})
		if !ok {
			return fmt.Errorf("GetEgressProxyGatewayAttribute response for gateway %q has ListenerProperties of type %T, not a list", id, raw)
		}
		for index, item := range listeners {
			listener, ok := item.(map[string]interface{})
			if !ok {
				return fmt.Errorf("GetEgressProxyGatewayAttribute response for gateway %q ListenerProperties[%d] is %T, not an object", id, index, item)
			}
			port, ok := egressProxyGatewayListenerPortValue(listener["Port"])
			if !ok {
				return fmt.Errorf("GetEgressProxyGatewayAttribute response for gateway %q ListenerProperties[%d] has Port of type %T, not an integer port", id, index, listener["Port"])
			}
			if port < 1 || port > 65535 {
				return fmt.Errorf("GetEgressProxyGatewayAttribute response for gateway %q ListenerProperties[%d] has Port %d outside the valid range 1-65535", id, index, port)
			}
			protocol, ok := listener["Protocol"].(string)
			if !ok {
				return fmt.Errorf("GetEgressProxyGatewayAttribute response for gateway %q ListenerProperties[%d] has Protocol of type %T, not a string", id, index, listener["Protocol"])
			}
			if protocol == "" {
				return fmt.Errorf("GetEgressProxyGatewayAttribute response for gateway %q ListenerProperties[%d] is missing Protocol", id, index)
			}
		}
	}
	if raw, ok := object["TlsInterceptProperties"]; ok && raw != nil {
		if _, ok := raw.(map[string]interface{}); !ok {
			return fmt.Errorf("GetEgressProxyGatewayAttribute response for gateway %q has TlsInterceptProperties of type %T, not an object", id, raw)
		}
	}
	if raw, ok := object["Tags"]; ok && raw != nil {
		if _, ok := raw.([]interface{}); !ok {
			return fmt.Errorf("GetEgressProxyGatewayAttribute response for gateway %q has Tags of type %T, not a list", id, raw)
		}
	}
	return nil
}

func egressProxyGatewayListenerPortValue(value interface{}) (int64, bool) {
	switch typed := value.(type) {
	case float64:
		if typed != float64(int64(typed)) {
			return 0, false
		}
		return int64(typed), true
	case int64:
		return typed, true
	case int:
		return int64(typed), true
	case int32:
		return int64(typed), true
	}
	return 0, false
}

func egressProxyGatewayWaitActive(ctx context.Context, client *tfclient.AliyunClient, id string, deadline time.Time) error {
	stateConf := helper.BuildStateConf(
		[]string{"Provisioning", "Configuring"},
		[]string{"Active"},
		time.Until(deadline),
		5*time.Second,
		stateRefreshFunc(ctx, client, egressProxyGatewayTypeName, id, describeEgressProxyGateway),
	)
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

func (r *egressProxyGatewayResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state egressProxyGatewayModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		id = state.EgressProxyGatewayId.ValueString()
	}
	if id == "" {
		return
	}

	object, err := describeEgressProxyGateway(ctx, r.Meta(), egressProxyGatewayTypeName, id)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetEgressProxyGatewayAttribute", egressProxyGatewayTypeName),
			err.Error(),
		)
		return
	}
	if err := validateEgressProxyGatewayDescribeResponse(id, object); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: validating GetEgressProxyGatewayAttribute response", egressProxyGatewayTypeName),
			fmt.Sprintf("%v. The existing Terraform state is kept unchanged.", err),
		)
		return
	}

	next, stateDiags := egressProxyGatewayStateFromObject(ctx, object, &state, id, r.Meta().RegionId)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, next)...)
}

func (r *egressProxyGatewayResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state egressProxyGatewayModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	validateEgressProxyGatewayName(&plan, &resp.Diagnostics)
	validateEgressProxyGatewayZoneMappings(&plan, &resp.Diagnostics)
	validateEgressProxyGatewayListeners(&plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: invalid resource ID", egressProxyGatewayTypeName),
			"The ID of the gateway is empty.",
		)
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, 15*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	planListeners, err := egressProxyGatewayListenerKeys(opCtx, &plan)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("listener_properties"), fmt.Sprintf("Updating %s: reading listener_properties", egressProxyGatewayTypeName), err.Error())
		return
	}

	attributesChanged := !plan.EgressProxyGatewayName.Equal(state.EgressProxyGatewayName) ||
		!plan.Description.Equal(state.Description) ||
		!plan.TlsInterceptProperties.Equal(state.TlsInterceptProperties) ||
		!plan.DefaultEgressProxyIpPoolId.Equal(state.DefaultEgressProxyIpPoolId)
	resourceGroupChanged := !plan.ResourceGroupId.Equal(state.ResourceGroupId) && !plan.ResourceGroupId.IsNull() && !plan.ResourceGroupId.IsUnknown()
	baseRequest := func() map[string]interface{} {
		request := map[string]interface{}{
			"EgressProxyGatewayId":   id,
			"EgressProxyGatewayName": plan.EgressProxyGatewayName.ValueString(),
			"ClientToken":            helper.BuildClientToken("UpdateEgressProxyGatewayAttribute"),
		}
		if !plan.Description.Equal(state.Description) && !plan.Description.IsNull() && !plan.Description.IsUnknown() {
			request["Description"] = plan.Description.ValueString()
		}
		if !plan.TlsInterceptProperties.Equal(state.TlsInterceptProperties) && !plan.TlsInterceptProperties.IsNull() && !plan.TlsInterceptProperties.IsUnknown() {
			request["TlsInterceptProperties"] = egressProxyGatewayTlsRequest(&plan)
		}
		if !plan.DefaultEgressProxyIpPoolId.Equal(state.DefaultEgressProxyIpPoolId) && !plan.DefaultEgressProxyIpPoolId.IsNull() && !plan.DefaultEgressProxyIpPoolId.IsUnknown() && plan.DefaultEgressProxyIpPoolId.ValueString() != "" {
			request["DefaultEgressProxyIpPoolId"] = plan.DefaultEgressProxyIpPoolId.ValueString()
		}
		return request
	}

	// Read the current remote listeners before updating so a saved plan applied
	// after out-of-band listener changes converges and so a re-apply after a
	// partially completed chunked update continues from the real listener set.
	currentObject, err := describeEgressProxyGateway(opCtx, r.Meta(), egressProxyGatewayTypeName, id)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: reading current listener_properties", egressProxyGatewayTypeName), err.Error())
		return
	}
	if err := validateEgressProxyGatewayDescribeResponse(id, currentObject); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s %s: validating GetEgressProxyGatewayAttribute response", egressProxyGatewayTypeName, id),
			err.Error(),
		)
		return
	}
	added, removed := egressProxyGatewayListenerChanges(egressProxyGatewayListenersFromObject(currentObject), planListeners)
	if attributesChanged || resourceGroupChanged || len(added) > 0 || len(removed) > 0 {
		switch status := objectString(currentObject, "Status"); status {
		case "Inactive":
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: gateway is Inactive", egressProxyGatewayTypeName),
				fmt.Sprintf("gateway %q is Inactive and cannot be updated in place; destroy and recreate the gateway to apply changes.", id),
			)
			return
		case "Provisioning", "Configuring":
			if err := egressProxyGatewayWaitActive(opCtx, r.Meta(), id, deadline); err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Updating %s: waiting for status Active", egressProxyGatewayTypeName),
					errs.WrapErrorf(err, errs.IdMsg, id).Error(),
				)
				return
			}
		}
	}

	if attributesChanged {
		if _, err := egressProxyGatewayUpdateAttribute(opCtx, r.Meta(), id, baseRequest(), deadline); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling UpdateEgressProxyGatewayAttribute", egressProxyGatewayTypeName),
				err.Error(),
			)
			return
		}
		if err := egressProxyGatewayWaitActive(opCtx, r.Meta(), id, deadline); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: waiting for status Active", egressProxyGatewayTypeName),
				errs.WrapErrorf(err, errs.IdMsg, id).Error(),
			)
			return
		}
	}

	if resourceGroupChanged {
		moveRequest := map[string]interface{}{
			"ResourceType":       egressProxyGatewayResourceType,
			"ResourceId":         id,
			"NewResourceGroupId": plan.ResourceGroupId.ValueString(),
			"ClientToken":        helper.BuildClientToken("MoveResourceGroup"),
		}
		if _, err := rpcPost(opCtx, r.Meta(), egressProxyGatewayTypeName, "MoveResourceGroup", moveRequest, true, egressProxyGatewayTransientCodes...); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s %s: calling MoveResourceGroup", egressProxyGatewayTypeName, id),
				err.Error(),
			)
			return
		}
	}

	sendListenerChunk := func(field string, items *[]map[string]interface{}) error {
		size := len(*items)
		if size > egressProxyGatewayListenerBatchMax {
			size = egressProxyGatewayListenerBatchMax
		}
		chunk := (*items)[:size]
		request := map[string]interface{}{
			"EgressProxyGatewayId": id,
			field:                  chunk,
			"ClientToken":          helper.BuildClientToken("UpdateEgressProxyGatewayAttribute"),
		}
		if _, err := egressProxyGatewayUpdateAttribute(opCtx, r.Meta(), id, request, deadline); err != nil {
			return err
		}
		if err := egressProxyGatewayWaitActive(opCtx, r.Meta(), id, deadline); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, id)
		}
		*items = (*items)[size:]
		return nil
	}

	appliedRemovals := make([]map[string]interface{}, 0)
	listenerChunkSize := func(items []map[string]interface{}) int {
		if len(items) > egressProxyGatewayListenerBatchMax {
			return egressProxyGatewayListenerBatchMax
		}
		return len(items)
	}
	for retries := 0; len(added) > 0 || len(removed) > 0; {
		var err error
		removalsFirst := egressProxyGatewayListenerPortsOverlap(removed, added)
		switch {
		case removalsFirst && len(removed) > 0:
			// Replacing the protocol on the same port requires removing the old
			// listener and waiting Active before adding the new one.
			removedChunk := append([]map[string]interface{}(nil), removed[:listenerChunkSize(removed)]...)
			err = sendListenerChunk("RemoveListenerProperties", &removed)
			if err == nil {
				appliedRemovals = append(appliedRemovals, removedChunk...)
			}
		case len(added) > 0:
			err = sendListenerChunk("AddListenerProperties", &added)
		default:
			removedChunk := append([]map[string]interface{}(nil), removed[:listenerChunkSize(removed)]...)
			err = sendListenerChunk("RemoveListenerProperties", &removed)
			if err == nil {
				appliedRemovals = append(appliedRemovals, removedChunk...)
			}
		}
		if err == nil {
			continue
		}
		if isExactErrorCode(err, egressProxyGatewayListenerNotFound) && retries < egressProxyGatewayListenerMaxRetry {
			retries++
			refreshed, refreshErr := describeEgressProxyGateway(opCtx, r.Meta(), egressProxyGatewayTypeName, id)
			if refreshErr != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Updating %s: refreshing listener_properties after drift", egressProxyGatewayTypeName),
					refreshErr.Error(),
				)
				return
			}
			added, removed = egressProxyGatewayListenerChanges(egressProxyGatewayListenersFromObject(refreshed), planListeners)
			continue
		}
		detail := err.Error()
		if len(appliedRemovals) > 0 {
			detail = fmt.Sprintf("%v. Listeners %s were already removed from gateway %s by this apply before the failure; the previous Terraform state is kept, so re-apply to converge or restore those listeners manually if the new listeners were not added.", detail, egressProxyGatewayListenerKeyList(appliedRemovals), id)
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateEgressProxyGatewayAttribute", egressProxyGatewayTypeName),
			detail,
		)
		return
	}

	oldTags := make(map[string]string)
	if !state.Tags.IsNull() && !state.Tags.IsUnknown() {
		resp.Diagnostics.Append(state.Tags.ElementsAs(opCtx, &oldTags, false)...)
	}
	newTags := make(map[string]string)
	if !plan.Tags.IsNull() && !plan.Tags.IsUnknown() {
		resp.Diagnostics.Append(plan.Tags.ElementsAs(opCtx, &newTags, false)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	if err := updateTags(opCtx, r.Meta(), egressProxyGatewayTypeName, egressProxyGatewayResourceType, id, oldTags, newTags); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: writing tags", egressProxyGatewayTypeName), err.Error())
		return
	}

	object, err := describeEgressProxyGateway(opCtx, r.Meta(), egressProxyGatewayTypeName, id)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s after update", egressProxyGatewayTypeName), err.Error())
		return
	}
	if err := validateEgressProxyGatewayDescribeResponse(id, object); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s %s after update: validating GetEgressProxyGatewayAttribute response", egressProxyGatewayTypeName, id),
			fmt.Sprintf("%v. The existing Terraform state is kept unchanged.", err),
		)
		return
	}
	next, stateDiags := egressProxyGatewayStateFromObject(opCtx, object, &plan, id, r.Meta().RegionId)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(opCtx, next)...)
}

func (r *egressProxyGatewayResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state egressProxyGatewayModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, 15*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	request := map[string]interface{}{
		"EgressProxyGatewayId": id,
		"ClientToken":          helper.BuildClientToken("DeleteEgressProxyGateway"),
	}
	if _, err := rpcPost(opCtx, r.Meta(), egressProxyGatewayTypeName, "DeleteEgressProxyGateway", request, true, egressProxyGatewayTransientCodes...); err != nil {
		if !errs.IsProviderNotFound(err) && !isExactErrorCode(err, egressProxyGatewayNotFoundCode) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling DeleteEgressProxyGateway", egressProxyGatewayTypeName),
				err.Error(),
			)
			return
		}
	}

	stateConf := helper.BuildStateConf(
		[]string{"Provisioning", "Active", "Configuring", "Inactive"},
		[]string{},
		time.Until(deadline),
		5*time.Second,
		stateRefreshFunc(opCtx, r.Meta(), egressProxyGatewayTypeName, id, describeEgressProxyGateway),
	)
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the gateway to be deleted", egressProxyGatewayTypeName),
			errs.WrapErrorf(err, errs.IdMsg, id).Error(),
		)
		return
	}
}

func (r *egressProxyGatewayResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("egress_proxy_gateway_id"), types.StringValue(req.ID))...)
}

const egressProxyGatewayCreateReplayAttempts = 3

var (
	errEgressProxyGatewayCreateUnknownOutcome  = stderrors.New("egress proxy gateway create attempt outcome unknown")
	errEgressProxyGatewayCreateReplayExhausted = stderrors.New("egress proxy gateway create replay attempts exhausted")
)

// egressProxyGatewayCreateUncertainError marks a create attempt whose outcome
// is unknown (timeout, server error, unreadable response or a response without
// EgressProxyGatewayId). It stays retryable until the bounded replay cap is
// reached; the exhausted form is terminal so RetryWithPolicy stops replaying.
type egressProxyGatewayCreateUncertainError struct {
	cause     error
	exhausted bool
}

func (e *egressProxyGatewayCreateUncertainError) Error() string {
	message := "CreateEgressProxyGateway outcome is unknown"
	if e.cause != nil {
		message = e.cause.Error()
	}
	if e.exhausted {
		return "CreateEgressProxyGateway retry attempts exhausted: " + message
	}
	return message
}

func (e *egressProxyGatewayCreateUncertainError) Is(target error) bool {
	if e.exhausted {
		return target == errEgressProxyGatewayCreateReplayExhausted
	}
	return target == errEgressProxyGatewayCreateUnknownOutcome
}

// egressProxyGatewayCreateReplayPolicy owns the replay budget for
// CreateEgressProxyGateway only. A real-cloud replay of the identical create
// with the same ClientToken shortly after the first success returned the same
// gateway id, so unknown outcomes replay the identical request with a short,
// bounded backoff. Throttling and dependency-status rejections stay retryable
// within the operation timeout under the same short backoff; explicit
// rejections are never retried.
func egressProxyGatewayCreateReplayPolicy() helper.RetryPolicy {
	return helper.RetryPolicy{
		MaxThrottlingRetries:     helper.RetryUnlimited,
		MaxTransientInfraRetries: 0,
		MaxServer5xxRetries:      0,
		InitialBackoff:           300 * time.Millisecond,
		BackoffStep:              300 * time.Millisecond,
		MaxBackoff:               600 * time.Millisecond,
	}
}

// egressProxyGatewayCreateAttemptContext leaves half of the remaining
// operation budget for a replay, so one attempt that runs until its own timeout
// still leaves budget for the next attempt.
func egressProxyGatewayCreateAttemptContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if deadline, ok := ctx.Deadline(); ok {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return context.WithCancel(ctx)
		}
		return context.WithTimeout(ctx, remaining/2)
	}
	return context.WithTimeout(ctx, requestTimeout)
}

func egressProxyGatewayCreateWithReplay(ctx context.Context, client *tfclient.AliyunClient, request map[string]interface{}) (map[string]interface{}, bool, error) {
	const action = "CreateEgressProxyGateway"
	if err := ctx.Err(); err != nil {
		return nil, false, errs.WrapErrorf(fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, err), errs.DefaultErrorMsg, egressProxyGatewayTypeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	attempts := 0
	lastMissingID := false
	policy := egressProxyGatewayCreateReplayPolicy().
		WithExtraCodes(egressProxyGatewayDependencyStatusCodes...).
		WithExtraRetryable(func(err error) bool {
			return stderrors.Is(err, errEgressProxyGatewayCreateUnknownOutcome)
		})
	call := func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			if attempts > 0 {
				return nil, fmt.Errorf("%w: %v", errRequestOutcomeUnknown, err)
			}
			return nil, fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, err)
		}
		attemptCtx, cancel := egressProxyGatewayCreateAttemptContext(ctx)
		response, err := rpcPostWithContext(attemptCtx, client, productCode, apiVersion, action, nil, request)
		cancel()
		if err != nil {
			lastMissingID = false
			if epgCreateErrorIs(err, tfclient.ErrRpcRequestNotSent) {
				if attempts == 0 {
					return nil, err
				}
				return nil, fmt.Errorf("%w: %v", errRequestOutcomeUnknown, err)
			}
			if !epgCreateOutcomeUnknown(err) {
				if attempts > 0 {
					class := helper.ClassifyRetryError(err, policy.ExtraRetryable)
					if class != helper.RetryClassThrottling && class != helper.RetryClassCustom {
						return nil, fmt.Errorf("%w: %v", errRequestOutcomeUnknown, err)
					}
				}
				return nil, err
			}
			if ctx.Err() != nil {
				return nil, fmt.Errorf("%w: %v", errRequestOutcomeUnknown, err)
			}
			attempts++
			uncertain := &egressProxyGatewayCreateUncertainError{cause: err}
			if attempts >= egressProxyGatewayCreateReplayAttempts {
				uncertain.exhausted = true
			}
			return nil, uncertain
		}
		if id, _ := response["EgressProxyGatewayId"].(string); id == "" {
			attempts++
			lastMissingID = true
			uncertain := &egressProxyGatewayCreateUncertainError{
				cause: fmt.Errorf("the successful response did not carry EgressProxyGatewayId: %v", response),
			}
			if attempts >= egressProxyGatewayCreateReplayAttempts {
				uncertain.exhausted = true
			}
			return nil, uncertain
		}
		return response, nil
	}
	response, err := retryWithPolicy(ctx, 0, policy, call)
	if err != nil {
		return nil, lastMissingID, errs.WrapErrorf(err, errs.DefaultErrorMsg, egressProxyGatewayTypeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return response, false, nil
}

func egressProxyGatewayCreateError(err error, name string) error {
	return epgCreateError(err, "CreateEgressProxyGateway", "alicloud_epg_egress_proxy_gateway", "gateway", "gateway_id", name)
}

func egressProxyGatewayCreateAmbiguousUnresolvedError(err error, name, observation string) error {
	return errs.WrapErrorf(err, "CreateEgressProxyGateway ended ambiguously: gateway %q may have been created and no Terraform state was recorded. Read-only verification: %s. A gateway created by another request can share the name, VPC, configuration, zones, listeners and creation time, so the provider never adopts, updates, or recreates a gateway without an id from this create response. Verify through the EPG API which gateway (if any) this apply created, then import it with `terraform import alicloud_epg_egress_proxy_gateway.<name> <gateway_id>`; do not create a replacement or delete a gateway by name before that verification.", name, observation)
}

// egressProxyGatewayObserveAmbiguousCreate performs the read-only checks an
// ambiguous create error reports. The service exposes no client token,
// request id or creator on a gateway, so a match on name, VPC, configuration,
// zones, listeners and CreateTime cannot prove that this create made it; the
// observation never adopts, updates, or recreates a gateway.
func egressProxyGatewayObserveAmbiguousCreate(ctx context.Context, client *tfclient.AliyunClient, plan *egressProxyGatewayModel, zoneMappings, createListeners []map[string]interface{}) string {
	name := plan.EgressProxyGatewayName.ValueString()
	vpcID := plan.VpcId.ValueString()
	configurationID := plan.EgressProxyConfigurationId.ValueString()
	request := map[string]interface{}{
		"EgressProxyGatewayNames":     []string{name},
		"VpcIds":                      []string{vpcID},
		"EgressProxyConfigurationIds": []string{configurationID},
	}
	items, listWarning, err := listAll(ctx, client, egressProxyGatewayTypeName, "ListEgressProxyGateways", "EgressProxyGateways", request)
	if err != nil {
		return fmt.Sprintf("listing gateways failed: %v", err)
	}
	if listWarning != "" {
		return fmt.Sprintf("the gateway list may be incomplete: %s", listWarning)
	}
	description := ""
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
		description = plan.Description.ValueString()
	}
	resourceGroupID := ""
	if !plan.ResourceGroupId.IsNull() && !plan.ResourceGroupId.IsUnknown() {
		resourceGroupID = plan.ResourceGroupId.ValueString()
	}
	expectedZones := egressProxyGatewayZoneMappingKeys(zoneMappings)
	expectedListeners := egressProxyGatewayListenerKeysFromRequest(createListeners)
	seen := make(map[string]struct{})
	observations := make([]string, 0)
	for _, item := range items {
		if objectString(item, "EgressProxyGatewayName") != name ||
			objectString(item, "VpcId") != vpcID ||
			objectString(item, "EgressProxyConfigurationId") != configurationID {
			continue
		}
		if description != "" && objectString(item, "Description") != description {
			continue
		}
		if resourceGroupID != "" && objectString(item, "ResourceGroupId") != resourceGroupID {
			continue
		}
		id := objectString(item, "EgressProxyGatewayId")
		if id == "" {
			continue
		}
		if _, duplicate := seen[id]; duplicate {
			continue
		}
		seen[id] = struct{}{}
		createdAt, createTimeErr := egressProxyGatewayItemCreateTime(item)
		if createTimeErr != nil {
			observations = append(observations, fmt.Sprintf("%s (CreateTime unavailable: %v)", id, createTimeErr))
			continue
		}
		createdAtText := createdAt.UTC().Format(time.RFC3339)
		object, describeErr := describeEgressProxyGateway(ctx, client, egressProxyGatewayTypeName, id)
		if describeErr != nil {
			observations = append(observations, fmt.Sprintf("%s (created at %s; read failed: %v)", id, createdAtText, describeErr))
			continue
		}
		if validateErr := validateEgressProxyGatewayDescribeResponse(id, object); validateErr != nil {
			observations = append(observations, fmt.Sprintf("%s (created at %s; invalid response: %v)", id, createdAtText, validateErr))
			continue
		}
		if !egressProxyGatewayDescribeMatchesRequest(object, expectedZones, expectedListeners) {
			observations = append(observations, fmt.Sprintf("%s (created at %s; attributes differ from the create request)", id, createdAtText))
			continue
		}
		observations = append(observations, fmt.Sprintf("%s (created at %s; readable and matching the create request)", id, createdAtText))
	}
	if len(observations) == 0 {
		return "no gateway matches the requested name, VPC and configuration"
	}
	sort.Strings(observations)
	return "observed candidate gateways: " + strings.Join(observations, "; ")
}

func egressProxyGatewayItemCreateTime(item map[string]interface{}) (time.Time, error) {
	raw := timeString(item, "CreateTime")
	if raw == "" {
		return time.Time{}, fmt.Errorf("missing CreateTime")
	}
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, fmt.Errorf("CreateTime %q is not RFC3339", raw)
	}
	return parsed, nil
}

func egressProxyGatewayZoneMappingKeys(zoneMappings []map[string]interface{}) []string {
	keys := make([]string, 0, len(zoneMappings))
	for _, zone := range zoneMappings {
		keys = append(keys, fmt.Sprintf("%s/%s", objectString(zone, "ZoneId"), objectString(zone, "VSwitchId")))
	}
	sort.Strings(keys)
	return keys
}

func egressProxyGatewayListenerKeysFromRequest(listeners []map[string]interface{}) []string {
	keys := make([]string, 0, len(listeners))
	for _, listener := range listeners {
		keys = append(keys, fmt.Sprintf("%d/%s", intValue(listener["Port"]), objectString(listener, "Protocol")))
	}
	sort.Strings(keys)
	return keys
}

func egressProxyGatewayDescribeMatchesRequest(object map[string]interface{}, expectedZones, expectedListeners []string) bool {
	rawZones, ok := object["ZoneMappings"].([]interface{})
	if !ok {
		return false
	}
	zones := make([]string, 0, len(rawZones))
	for _, item := range rawZones {
		zone, ok := item.(map[string]interface{})
		if !ok {
			return false
		}
		zones = append(zones, fmt.Sprintf("%s/%s", objectString(zone, "ZoneId"), objectString(zone, "VSwitchId")))
	}
	sort.Strings(zones)
	if !equalSortedStringSlices(zones, expectedZones) {
		return false
	}
	listeners := egressProxyGatewayListenersFromObject(object)
	keys := make([]string, 0, len(listeners))
	for key := range listeners {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return equalSortedStringSlices(keys, expectedListeners)
}

func equalSortedStringSlices(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func egressProxyGatewayUpdateAttribute(ctx context.Context, client *tfclient.AliyunClient, id string, request map[string]interface{}, deadline time.Time) (map[string]interface{}, error) {
	if time.Until(deadline) <= 0 {
		return nil, fmt.Errorf("%w: gateway %q update timeout exhausted", context.DeadlineExceeded, id)
	}
	retryCtx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	var conflictErr error
	var lastIncorrectErr error
	var lastDependencyErr error
	policy := helper.RetryPolicy{
		MaxThrottlingRetries:     0,
		MaxTransientInfraRetries: 0,
		MaxServer5xxRetries:      0,
		InitialBackoff:           3 * time.Second,
		BackoffStep:              5 * time.Second,
		MaxBackoff:               20 * time.Second,
		ExtraRetryable: func(err error) bool {
			conflictErr = nil
			if egressProxyGatewayDependencyStatusCode(err) != "" {
				lastDependencyErr = err
				return true
			}
			if !isExactErrorCode(err, egressProxyGatewayIncorrectStatusCode) {
				return false
			}
			current, describeErr := describeEgressProxyGateway(retryCtx, client, egressProxyGatewayTypeName, id)
			if describeErr != nil {
				conflictErr = fmt.Errorf("reading gateway %q status: %v", id, describeErr)
				return false
			}
			switch status := objectString(current, "Status"); status {
			case "Inactive":
				conflictErr = fmt.Errorf("gateway %q is Inactive and cannot be updated in place; destroy and recreate the gateway to apply changes", id)
				return false
			case "Provisioning", "Configuring":
				if waitErr := egressProxyGatewayWaitActive(retryCtx, client, id, deadline); waitErr != nil {
					conflictErr = fmt.Errorf("waiting for gateway %q to become Active: %v", id, waitErr)
					return false
				}
				if time.Until(deadline) <= 0 {
					conflictErr = fmt.Errorf("gateway %q did not become Active within the update timeout", id)
					return false
				}
				return true
			case "Active":
				return true
			default:
				conflictErr = fmt.Errorf("gateway %q is in unexpected status %q and cannot be updated", id, status)
				return false
			}
		},
	}
	response, err := helper.RetryWithPolicy(retryCtx, 0, policy, func() (map[string]interface{}, error) {
		response, callErr := rpcPost(retryCtx, client, egressProxyGatewayTypeName, "UpdateEgressProxyGatewayAttribute", request, true)
		if isExactErrorCode(callErr, egressProxyGatewayIncorrectStatusCode) {
			lastIncorrectErr = callErr
		}
		return response, callErr
	})
	if err == nil {
		return response, nil
	}
	finalIsConflict := isExactErrorCode(err, egressProxyGatewayIncorrectStatusCode)
	finalDependencyCode := egressProxyGatewayDependencyStatusCode(err)
	contextExpired := epgCreateErrorIs(err, context.DeadlineExceeded) || epgCreateErrorIs(err, context.Canceled)
	base := err
	if lastIncorrectErr != nil && (finalIsConflict || contextExpired) {
		base = lastIncorrectErr
	}
	if conflictErr != nil {
		return nil, fmt.Errorf("%w: %v", base, conflictErr)
	}
	if finalIsConflict || (lastIncorrectErr != nil && contextExpired) {
		return nil, fmt.Errorf("%w: gateway %q kept returning IncorrectStatus.EgressProxyGateway; confirm the gateway status and retry once it is Active, or recreate it if it remains Inactive", base, id)
	}
	if finalDependencyCode != "" || (lastDependencyErr != nil && contextExpired) {
		code := finalDependencyCode
		if code == "" {
			code = exactErrorCode(lastDependencyErr)
			base = lastDependencyErr
		}
		return nil, fmt.Errorf("%w: gateway %q kept returning %s; retry once the referenced EPG resource leaves its transitional status", base, id, code)
	}
	return nil, err
}

func egressProxyGatewayDependencyStatusCode(err error) string {
	code := exactErrorCode(err)
	for _, candidate := range egressProxyGatewayDependencyStatusCodes {
		if code == candidate {
			return code
		}
	}
	return ""
}

func egressProxyGatewayZoneMappingsRequest(ctx context.Context, plan *egressProxyGatewayModel) ([]map[string]interface{}, error) {
	var models []egressProxyGatewayZoneMappingModel
	if diags := plan.ZoneMappings.ElementsAs(ctx, &models, false); diags.HasError() {
		return nil, fmt.Errorf("zone_mappings is not a list of objects with zone_id and vswitch_id")
	}
	result := make([]map[string]interface{}, 0, len(models))
	for _, model := range models {
		if model.ZoneId.ValueString() == "" || model.VSwitchId.ValueString() == "" {
			return nil, fmt.Errorf("every zone_mappings entry requires a non-empty zone_id and vswitch_id")
		}
		result = append(result, map[string]interface{}{
			"ZoneId":    model.ZoneId.ValueString(),
			"VSwitchId": model.VSwitchId.ValueString(),
		})
	}
	return result, nil
}

func egressProxyGatewayListenersRequest(ctx context.Context, model *egressProxyGatewayModel) ([]map[string]interface{}, error) {
	var models []egressProxyGatewayListenerModel
	if !model.ListenerProperties.IsNull() && !model.ListenerProperties.IsUnknown() {
		if diags := model.ListenerProperties.ElementsAs(ctx, &models, false); diags.HasError() {
			return nil, fmt.Errorf("listener_properties is not a set of objects with port and protocol")
		}
	}
	result := make([]map[string]interface{}, 0, len(models))
	for _, listener := range models {
		if listener.Port.IsNull() || listener.Port.IsUnknown() || listener.Protocol.IsNull() || listener.Protocol.IsUnknown() {
			return nil, fmt.Errorf("every listener_properties entry requires a known port and protocol")
		}
		entry := map[string]interface{}{
			"Port":     listener.Port.ValueInt64(),
			"Protocol": listener.Protocol.ValueString(),
		}
		result = append(result, entry)
	}
	return result, nil
}

func egressProxyGatewayTlsRequest(plan *egressProxyGatewayModel) map[string]interface{} {
	attributes := plan.TlsInterceptProperties.Attributes()
	mode := attrStringValue(attributes["tls_intercept_mode"])
	result := map[string]interface{}{"TlsInterceptMode": mode}
	if mode != "disable" {
		if v := attrStringValue(attributes["private_ca_certificate_id"]); v != "" {
			result["PrivateCaCertificateId"] = v
		}
	}
	return result
}

// egressProxyGatewayListenerChanges returns the deterministic listener
// additions and removals needed to move oldListeners to newListeners.
func egressProxyGatewayListenerChanges(oldListeners, newListeners map[string]map[string]interface{}) (added, removed []map[string]interface{}) {
	addedKeys := make([]string, 0)
	for key := range newListeners {
		if _, ok := oldListeners[key]; !ok {
			addedKeys = append(addedKeys, key)
		}
	}
	sort.Strings(addedKeys)
	added = make([]map[string]interface{}, 0, len(addedKeys))
	for _, key := range addedKeys {
		added = append(added, newListeners[key])
	}

	removedKeys := make([]string, 0)
	for key := range oldListeners {
		if _, ok := newListeners[key]; !ok {
			removedKeys = append(removedKeys, key)
		}
	}
	sort.Strings(removedKeys)
	removed = make([]map[string]interface{}, 0, len(removedKeys))
	for _, key := range removedKeys {
		removed = append(removed, oldListeners[key])
	}
	return added, removed
}

func egressProxyGatewayListenersFromObject(object map[string]interface{}) map[string]map[string]interface{} {
	result := make(map[string]map[string]interface{})
	raw, ok := object["ListenerProperties"].([]interface{})
	if !ok {
		return result
	}
	for _, item := range raw {
		listener, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		port := intValue(listener["Port"])
		protocol := objectString(listener, "Protocol")
		key := fmt.Sprintf("%d/%s", port, protocol)
		result[key] = map[string]interface{}{
			"Port":     port,
			"Protocol": protocol,
		}
	}
	return result
}

func egressProxyGatewayListenerPortsOverlap(removed, added []map[string]interface{}) bool {
	if len(removed) == 0 || len(added) == 0 {
		return false
	}
	removedPorts := make(map[int64]struct{}, len(removed))
	for _, listener := range removed {
		removedPorts[intValue(listener["Port"])] = struct{}{}
	}
	for _, listener := range added {
		if _, ok := removedPorts[intValue(listener["Port"])]; ok {
			return true
		}
	}
	return false
}

func egressProxyGatewayListenerKeyList(listeners []map[string]interface{}) string {
	keys := make([]string, 0, len(listeners))
	for _, listener := range listeners {
		keys = append(keys, fmt.Sprintf("%d/%s", intValue(listener["Port"]), objectString(listener, "Protocol")))
	}
	sort.Strings(keys)
	return strings.Join(keys, ", ")
}

func egressProxyGatewayListenerKeys(ctx context.Context, model *egressProxyGatewayModel) (map[string]map[string]interface{}, error) {
	result := make(map[string]map[string]interface{})
	if model.ListenerProperties.IsNull() || model.ListenerProperties.IsUnknown() {
		return result, nil
	}
	var listeners []egressProxyGatewayListenerModel
	if diags := model.ListenerProperties.ElementsAs(ctx, &listeners, false); diags.HasError() {
		return nil, fmt.Errorf("listener_properties is not a set of objects with port and protocol")
	}
	for _, listener := range listeners {
		if listener.Port.IsNull() || listener.Port.IsUnknown() || listener.Protocol.IsNull() || listener.Protocol.IsUnknown() {
			return nil, fmt.Errorf("every listener_properties entry requires a known port and protocol")
		}
		entry := map[string]interface{}{
			"Port":     listener.Port.ValueInt64(),
			"Protocol": listener.Protocol.ValueString(),
		}
		key := fmt.Sprintf("%d/%s", listener.Port.ValueInt64(), listener.Protocol.ValueString())
		result[key] = entry
	}
	return result, nil
}

func egressProxyGatewayTLSObjectValues(object types.Object) (string, types.String, bool) {
	if object.IsNull() || object.IsUnknown() {
		return "", types.StringNull(), false
	}
	attributes := object.Attributes()
	mode := ""
	if value, ok := attributes["tls_intercept_mode"].(types.String); ok && !value.IsNull() && !value.IsUnknown() {
		mode = value.ValueString()
	}
	cert := types.StringNull()
	if value, ok := attributes["private_ca_certificate_id"].(types.String); ok {
		cert = value
	}
	return mode, cert, true
}

func egressProxyGatewayStateFromObject(ctx context.Context, object map[string]interface{}, prior *egressProxyGatewayModel, id, regionId string) (*egressProxyGatewayModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	state := *prior
	state.Id = types.StringValue(id)
	state.EgressProxyGatewayId = types.StringValue(id)
	state.EgressProxyGatewayName = types.StringValue(objectString(object, "EgressProxyGatewayName"))
	state.Description = stringState(objectString(object, "Description"), prior.Description)
	state.VpcId = types.StringValue(objectString(object, "VpcId"))
	state.EgressProxyConfigurationId = types.StringValue(objectString(object, "EgressProxyConfigurationId"))
	state.DefaultEgressProxyIpPoolId = stringState(objectString(object, "DefaultEgressProxyIpPoolId"), prior.DefaultEgressProxyIpPoolId)
	state.ResourceGroupId = stringState(objectString(object, "ResourceGroupId"), prior.ResourceGroupId)
	state.Status = types.StringValue(objectString(object, "Status"))
	state.DnsName = types.StringValue(objectString(object, "DnsName"))
	state.CreateTime = types.StringValue(timeString(object, "CreateTime"))
	state.RegionId = types.StringValue(regionId)

	zones := make([]egressProxyGatewayZoneMappingModel, 0)
	if raw, ok := object["ZoneMappings"].([]interface{}); ok {
		for _, item := range raw {
			zone, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			zones = append(zones, egressProxyGatewayZoneMappingModel{
				ZoneId:    types.StringValue(objectString(zone, "ZoneId")),
				VSwitchId: types.StringValue(objectString(zone, "VSwitchId")),
			})
		}
	}
	zoneSet, zoneDiags := types.SetValueFrom(ctx, egressProxyGatewayZoneMappingObjectType, zones)
	diags.Append(zoneDiags...)
	state.ZoneMappings = zoneSet

	listeners := make([]egressProxyGatewayListenerModel, 0)
	if raw, ok := object["ListenerProperties"].([]interface{}); ok {
		for _, item := range raw {
			listener, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			listeners = append(listeners, egressProxyGatewayListenerModel{
				Port:     types.Int64Value(intValue(listener["Port"])),
				Protocol: types.StringValue(objectString(listener, "Protocol")),
			})
		}
	}
	listenerSet, listenerDiags := types.SetValueFrom(ctx, egressProxyGatewayListenerObjectType, listeners)
	diags.Append(listenerDiags...)
	state.ListenerProperties = listenerSet

	priorTLSMode, priorPrivateCa, priorTLSKnown := egressProxyGatewayTLSObjectValues(prior.TlsInterceptProperties)
	responseTLS, _ := object["TlsInterceptProperties"].(map[string]interface{})
	responseTLSMode := ""
	if responseTLS != nil {
		responseTLSMode = objectString(responseTLS, "TlsInterceptMode")
	}
	switch {
	case responseTLSMode != "":
		privateCa := stringState(objectString(responseTLS, "PrivateCaCertificateId"), priorPrivateCa)
		if responseTLSMode == "disable" {
			if !priorTLSKnown {
				privateCa = types.StringValue("")
			} else {
				privateCa = stringState("", priorPrivateCa)
			}
		}
		tls, tlsDiags := types.ObjectValue(egressProxyGatewayTlsObjectType.AttrTypes, map[string]attr.Value{
			"tls_intercept_mode":        types.StringValue(responseTLSMode),
			"private_ca_certificate_id": privateCa,
		})
		diags.Append(tlsDiags...)
		state.TlsInterceptProperties = tls
	case priorTLSKnown && priorTLSMode == "disable":
		// The service omits TlsInterceptProperties when TLS interception is
		// disabled; rebuild the configured disable object so read-back matches.
		tls, tlsDiags := types.ObjectValue(egressProxyGatewayTlsObjectType.AttrTypes, map[string]attr.Value{
			"tls_intercept_mode":        types.StringValue("disable"),
			"private_ca_certificate_id": priorPrivateCa,
		})
		diags.Append(tlsDiags...)
		state.TlsInterceptProperties = tls
	default:
		state.TlsInterceptProperties = types.ObjectNull(egressProxyGatewayTlsObjectType.AttrTypes)
	}

	tags, tagDiags := mapState(ctx, tagsFromObject(object), prior.Tags)
	diags.Append(tagDiags...)
	state.Tags = tags
	return &state, diags
}

// egressProxyGatewayTLSValidator enforces the contract between tls_intercept_mode
// and private_ca_certificate_id: the certificate is required when TLS
// interception is enabled and must not be a non-empty ID when it is disabled.
type egressProxyGatewayTLSValidator struct{}

func (v egressProxyGatewayTLSValidator) Description(context.Context) string {
	return "tls_intercept_properties must provide a non-empty private_ca_certificate_id when tls_intercept_mode is enable, and must set private_ca_certificate_id to null or an empty string when tls_intercept_mode is disable"
}

func (v egressProxyGatewayTLSValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v egressProxyGatewayTLSValidator) ValidateObject(ctx context.Context, req validator.ObjectRequest, resp *validator.ObjectResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	attributes := req.ConfigValue.Attributes()
	modeAttr, ok := attributes["tls_intercept_mode"].(types.String)
	if !ok || modeAttr.IsUnknown() {
		return
	}
	if modeAttr.IsNull() || modeAttr.ValueString() == "" {
		resp.Diagnostics.AddAttributeError(
			req.Path.AtName("tls_intercept_mode"),
			"Invalid TLS intercept configuration",
			"tls_intercept_mode is required and must be enable or disable.",
		)
		return
	}
	certAttr, ok := attributes["private_ca_certificate_id"].(types.String)
	if ok && certAttr.IsUnknown() {
		return
	}
	certKnown := ok && !certAttr.IsNull()
	cert := ""
	if certKnown {
		cert = certAttr.ValueString()
	}
	switch modeAttr.ValueString() {
	case "enable":
		if !certKnown || cert == "" {
			resp.Diagnostics.AddAttributeError(
				req.Path.AtName("private_ca_certificate_id"),
				"Invalid TLS intercept configuration",
				"private_ca_certificate_id is required and must not be empty when tls_intercept_mode is enable.",
			)
		}
	case "disable":
		if certKnown && cert != "" {
			resp.Diagnostics.AddAttributeError(
				req.Path.AtName("private_ca_certificate_id"),
				"Invalid TLS intercept configuration",
				"private_ca_certificate_id must be null or set to an empty string when tls_intercept_mode is disable.",
			)
		}
	default:
		resp.Diagnostics.AddAttributeError(
			req.Path.AtName("tls_intercept_mode"),
			"Invalid TLS intercept configuration",
			"tls_intercept_mode must be enable or disable.",
		)
	}
}
