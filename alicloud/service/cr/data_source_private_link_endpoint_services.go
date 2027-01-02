package cr

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	privateLinkEndpointServicesTypeName   = "alicloud_cr_private_link_endpoint_services"
	privateLinkEndpointServicesReadBudget = 10 * time.Minute
)

var (
	_ datasource.DataSource              = &privateLinkEndpointServicesDataSource{}
	_ datasource.DataSourceWithConfigure = &privateLinkEndpointServicesDataSource{}
)

func NewPrivateLinkEndpointServicesDataSource() datasource.DataSource {
	return &privateLinkEndpointServicesDataSource{}
}

type privateLinkEndpointServicesDataSource struct {
	fwadapt.DataSourceBase
}

type privateLinkEndpointServicesDataSourceModel struct {
	Id         types.String `tfsdk:"id"`
	InstanceId types.String `tfsdk:"instance_id"`
	ModuleName types.String `tfsdk:"module_name"`
	Ids        types.List   `tfsdk:"ids"`
	Services   types.List   `tfsdk:"services"`
}

var privateLinkEndpointServiceEntryAttrTypes = map[string]attr.Type{
	"id":          types.StringType,
	"instance_id": types.StringType,
	"service_id":  types.StringType,
	"module_name": types.StringType,
	"status":      types.StringType,
	"create_time": types.Int64Type,
	"modify_time": types.Int64Type,
}

var privateLinkEndpointServiceEntryObjectType = types.ObjectType{AttrTypes: privateLinkEndpointServiceEntryAttrTypes}

func (d *privateLinkEndpointServicesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = privateLinkEndpointServicesTypeName
}

func (d *privateLinkEndpointServicesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Container Registry (CR) PrivateLink endpoint services of an instance.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the matched service IDs.",
			},
			"instance_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the CR Enterprise Edition instance.",
			},
			"module_name": schema.StringAttribute{
				Optional:    true,
				Description: "The module to filter by. Valid value: `Registry`.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of endpoint service IDs to filter by. When set, only the services whose ID is in the list are returned. The attribute also reports the matched service IDs.",
			},
			"services": schema.ListAttribute{
				Computed:    true,
				ElementType: privateLinkEndpointServiceEntryObjectType,
				Description: "A list of endpoint services that match the configured filters.",
			},
		},
	}
}

func (d *privateLinkEndpointServicesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if !req.Config.Raw.IsFullyKnown() {
		if req.ClientCapabilities.DeferralAllowed {
			resp.Deferred = &datasource.Deferred{Reason: datasource.DeferredReasonDataSourceConfigUnknown}
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the configuration is not known yet", privateLinkEndpointServicesTypeName),
			"The configuration still contains unknown values, so the filters they define cannot be sent. Apply the configuration that defines them and read the data source again.",
		)
		return
	}

	var model privateLinkEndpointServicesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	idFilter := make(map[string]struct{})
	filterById := !model.Ids.IsNull() && !model.Ids.IsUnknown()
	if filterById {
		values, err := privateLinkEndpointServicesConfiguredIDs(model.Ids)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid ids element", privateLinkEndpointServicesTypeName),
				err.Error(),
			)
			return
		}
		for _, value := range values {
			idFilter[value] = struct{}{}
		}
	}
	filterByModule := !model.ModuleName.IsNull() && !model.ModuleName.IsUnknown()
	moduleFilter := model.ModuleName.ValueString()

	ctx, cancel := context.WithTimeout(ctx, privateLinkEndpointServicesReadBudget)
	defer cancel()

	objects, err := NewPrivateLinkService(d.Meta()).ListPrivateLinkEndpointServices(ctx, model.InstanceId.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListPrivateLinkEndpointServices", privateLinkEndpointServicesTypeName),
			errs.WrapErrorf(err, errs.DataDefaultErrorMsg, privateLinkEndpointServicesTypeName, "ListPrivateLinkEndpointServices", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	type matchedService struct {
		id     string
		object map[string]interface{}
	}
	matched := make([]matchedService, 0, len(objects))
	for _, object := range objects {
		serviceId := privateLinkString(object["ServiceId"])
		if serviceId == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: unusable ListPrivateLinkEndpointServices entry", privateLinkEndpointServicesTypeName),
				fmt.Sprintf("The service returned an entry without a non-empty ServiceId: %v", object),
			)
			return
		}
		if filterById {
			if _, ok := idFilter[serviceId]; !ok {
				continue
			}
		}
		if filterByModule && privateLinkString(object["ModuleName"]) != moduleFilter {
			continue
		}
		matched = append(matched, matchedService{id: serviceId, object: object})
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].id < matched[j].id })

	instanceId := model.InstanceId.ValueString()
	ids := make([]string, 0, len(matched))
	idElements := make([]attr.Value, 0, len(matched))
	elements := make([]attr.Value, 0, len(matched))
	for _, service := range matched {
		ids = append(ids, service.id)
		idElements = append(idElements, types.StringValue(service.id))
		entryInstanceId := privateLinkString(service.object["InstanceId"])
		if entryInstanceId == "" {
			entryInstanceId = instanceId
		}
		elements = append(elements, types.ObjectValueMust(privateLinkEndpointServiceEntryAttrTypes, map[string]attr.Value{
			"id":          types.StringValue(privateLinkEndpointServiceID(instanceId, service.id)),
			"instance_id": types.StringValue(entryInstanceId),
			"service_id":  types.StringValue(service.id),
			"module_name": privateLinkEndpointServicesNullableString(service.object["ModuleName"]),
			"status":      privateLinkEndpointServicesNullableString(service.object["Status"]),
			"create_time": types.Int64Value(privateLinkInt64(service.object["CreateTime"])),
			"modify_time": types.Int64Value(privateLinkInt64(service.object["ModifyTime"])),
		}))
	}

	if ctxErr := ctx.Err(); ctxErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the read was cancelled or ran out of time", privateLinkEndpointServicesTypeName),
			ctxErr.Error(),
		)
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash(ids))
	model.Ids = types.ListValueMust(types.StringType, idElements)
	model.Services = types.ListValueMust(privateLinkEndpointServiceEntryObjectType, elements)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func privateLinkEndpointServicesConfiguredIDs(list types.List) ([]string, error) {
	values := make([]string, 0, len(list.Elements()))
	for i, element := range list.Elements() {
		text, ok := element.(types.String)
		if !ok || text.IsNull() || text.IsUnknown() || strings.TrimSpace(text.ValueString()) == "" {
			return nil, fmt.Errorf("ids[%d] must be a known, non-empty string", i)
		}
		values = append(values, text.ValueString())
	}
	return values, nil
}

func privateLinkEndpointServicesNullableString(raw interface{}) types.String {
	value := privateLinkString(raw)
	if value == "" {
		return types.StringNull()
	}
	return types.StringValue(value)
}
