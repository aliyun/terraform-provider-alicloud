package privatelink

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/path"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The data source wraps the read-only GetVpcEndpointServiceAttribute API and
// returns the availability zones of one VPC endpoint service. It has no
// lifecycle of its own, so the type must stay a data source.
var (
	_ datasource.DataSource              = &vpcEndpointServiceZonesDataSource{}
	_ datasource.DataSourceWithConfigure = &vpcEndpointServiceZonesDataSource{}
)

const (
	vpcEndpointServiceZonesTypeName = "alicloud_privatelink_vpc_endpoint_service_zones"
	// GetVpcEndpointServiceAttribute is a single-object query, so the budget
	// only matters when throttling retries run under DefaultReadPolicy while
	// each single request stays bounded by the client read timeout.
	vpcEndpointServiceZonesTimeout = 5 * time.Minute
	vpcEndpointServiceZonesAction  = "GetVpcEndpointServiceAttribute"
)

func NewVpcEndpointServiceZonesDataSource() datasource.DataSource {
	return &vpcEndpointServiceZonesDataSource{}
}

type vpcEndpointServiceZonesDataSource struct {
	fwadapt.DataSourceBase
}

type vpcEndpointServiceZonesModel struct {
	ServiceId  types.String `tfsdk:"service_id"`
	OutputFile types.String `tfsdk:"output_file"`
	Id         types.String `tfsdk:"id"`
	Zones      types.List   `tfsdk:"zones"`
}

func (d *vpcEndpointServiceZonesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = vpcEndpointServiceZonesTypeName
}

func (d *vpcEndpointServiceZonesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the availability zones of a PrivateLink VPC endpoint service by calling the GetVpcEndpointServiceAttribute API.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source. It is the ID of the VPC endpoint service.",
			},
			"service_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the VPC endpoint service, such as `epsrv-xxx`. The availability zones of this service are returned.",
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "The local path where the zones of the VPC endpoint service are saved in JSON format, as an array of objects such as `[{\"zone_id\": \"eu-central-1a\"}]`.",
			},
			"zones": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "The list of availability zones of the VPC endpoint service.",
			},
		},
	}
}

func (d *vpcEndpointServiceZonesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state vpcEndpointServiceZonesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	serviceId := state.ServiceId.ValueString()
	if serviceId == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("service_id"),
			fmt.Sprintf("Reading %s: empty service_id", vpcEndpointServiceZonesTypeName),
			"service_id must be a non-empty VPC endpoint service ID, such as `epsrv-xxx`.",
		)
		return
	}
	request := map[string]interface{}{
		"ServiceId": serviceId,
		"RegionId":  d.Meta().RegionId,
	}

	client := d.Meta()
	response, err := helper.RetryWithPolicy(ctx, vpcEndpointServiceZonesTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "Privatelink", "2020-04-15", vpcEndpointServiceZonesAction, nil, request)
	})
	logs.AddDebug(vpcEndpointServiceZonesAction, response, request)
	if err != nil {
		// A missing service is a query error, not an empty result: the data
		// source fails instead of writing a half-success state.
		if errs.IsExpectedErrors(err, []string{"EndpointServiceNotFound"}) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling %s", vpcEndpointServiceZonesTypeName, vpcEndpointServiceZonesAction),
				fmt.Sprintf("The VPC endpoint service %q does not exist in the region %q. Verify service_id and region, or create the service first: %s", serviceId, client.RegionId, err.Error()),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", vpcEndpointServiceZonesTypeName, vpcEndpointServiceZonesAction),
			errs.WrapErrorf(err, errs.DataDefaultErrorMsg, vpcEndpointServiceZonesTypeName, vpcEndpointServiceZonesAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	zones, zonesMissing, err := vpcEndpointServiceZonesValues(response)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing the zones", vpcEndpointServiceZonesTypeName),
			err.Error(),
		)
		return
	}
	if zonesMissing {
		// A missing Zones field usually means the service has no backend
		// resource, but it is indistinguishable from an upstream schema
		// change: warn so an accidental empty result stays diagnosable.
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Reading %s: the response of %s has no Zones field", vpcEndpointServiceZonesTypeName, vpcEndpointServiceZonesAction),
			"The VPC endpoint service reports no availability zones, or the response schema of the API changed. Verify the service has backend resources.",
		)
	}

	// The API does not guarantee the order of Zones; sorting keeps the state,
	// zones references and output_file content deterministic across reads.
	sort.Strings(zones)
	zoneList, diags := types.ListValueFrom(ctx, types.StringType, zones)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	state.Zones = zoneList
	state.Id = types.StringValue(serviceId)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !state.OutputFile.IsNull() && !state.OutputFile.IsUnknown() && state.OutputFile.ValueString() != "" {
		plain := make([]map[string]interface{}, 0, len(zones))
		for _, zone := range zones {
			plain = append(plain, map[string]interface{}{"zone_id": zone})
		}
		if err := helper.DataResourceWriteOutputFile(state.OutputFile, plain); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: writing output_file", vpcEndpointServiceZonesTypeName),
				err.Error(),
			)
			return
		}
	}
}

// vpcEndpointServiceZonesValues extracts the Zones string array from the API
// response. A missing field yields an empty list and missing=true, because a
// service without backend resources legitimately has no zones.
func vpcEndpointServiceZonesValues(response map[string]interface{}) ([]string, bool, error) {
	raw, ok := response["Zones"]
	if !ok || raw == nil {
		return []string{}, true, nil
	}
	values, ok := raw.([]interface{})
	if !ok {
		return nil, false, fmt.Errorf("$.Zones has unexpected type %T, expected an array", raw)
	}

	zones := make([]string, 0, len(values))
	for _, value := range values {
		if value == nil {
			return nil, false, fmt.Errorf("null item in $.Zones")
		}
		zone, ok := value.(string)
		if !ok {
			return nil, false, fmt.Errorf("$.Zones item has unexpected type %T", value)
		}
		zones = append(zones, zone)
	}
	return zones, false, nil
}
