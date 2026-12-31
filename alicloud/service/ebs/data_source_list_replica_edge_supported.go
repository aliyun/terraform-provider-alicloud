package ebs

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/datasource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const listReplicaEdgeSupportedDataSourceTypeName = "alicloud_ebs_list_replica_edge_supported"
const defaultListReplicaEdgeSupportedReadTimeout = 5 * time.Minute

var (
	_ datasource.DataSource              = &listReplicaEdgeSupportedDataSource{}
	_ datasource.DataSourceWithConfigure = &listReplicaEdgeSupportedDataSource{}
)

func NewListReplicaEdgeSupportedDataSource() datasource.DataSource {
	return &listReplicaEdgeSupportedDataSource{}
}

type listReplicaEdgeSupportedDataSource struct {
	fwadapt.DataSourceBase
}

type listReplicaEdgeSupportedDataSourceModel struct {
	Id               types.String               `tfsdk:"id"`
	RegionId         types.String               `tfsdk:"region_id"`
	ZoneId           types.String               `tfsdk:"zone_id"`
	SupportedRegions []supportedRegionItemModel `tfsdk:"supported_regions"`
	Timeouts         timeouts.Value             `tfsdk:"timeouts"`
}

type supportedRegionItemModel struct {
	RegionId types.String             `tfsdk:"region_id"`
	Zones    []supportedZoneItemModel `tfsdk:"zones"`
}

type supportedZoneItemModel struct {
	ZoneId     types.String `tfsdk:"zone_id"`
	SupportRtc types.Bool   `tfsdk:"support_rtc"`
}

var supportedZoneObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"zone_id":     types.StringType,
	"support_rtc": types.BoolType,
}}

var supportedRegionObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"region_id": types.StringType,
	"zones":     types.ListType{ElemType: supportedZoneObjectType},
}}

func (d *listReplicaEdgeSupportedDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = listReplicaEdgeSupportedDataSourceTypeName
}

func (d *listReplicaEdgeSupportedDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides the destination regions and zones that support EBS asynchronous replication for a zone.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from `region_id` and `zone_id`.",
			},
			"region_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the region. It must match the region configured on the provider because the request is signed and routed for the provider region.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"zone_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the zone in the region. It is sent to ListReplicaEdgeSupported as the `Azone` parameter.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"supported_regions": schema.ListAttribute{
				Computed:    true,
				ElementType: supportedRegionObjectType,
				Description: "The destination regions and their zones that support EBS asynchronous replication for the specified zone.",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx),
		},
	}
}

func (d *listReplicaEdgeSupportedDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model listReplicaEdgeSupportedDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readTimeout, diags := model.Timeouts.Read(ctx, defaultListReplicaEdgeSupportedReadTimeout)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	regionId := diskPoolStringValue(model.RegionId)
	zoneId := diskPoolStringValue(model.ZoneId)
	if regionId == "" {
		resp.Diagnostics.AddAttributeError(path.Root("region_id"), fmt.Sprintf("Reading %s: validating region_id", listReplicaEdgeSupportedDataSourceTypeName), "region_id must be a known, non-empty string")
		return
	}
	if zoneId == "" {
		resp.Diagnostics.AddAttributeError(path.Root("zone_id"), fmt.Sprintf("Reading %s: validating zone_id", listReplicaEdgeSupportedDataSourceTypeName), "zone_id must be a known, non-empty string")
		return
	}

	client := d.Meta()
	if client == nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: provider not configured", listReplicaEdgeSupportedDataSourceTypeName), "the provider client is not available")
		return
	}
	if regionId != client.RegionId {
		resp.Diagnostics.AddAttributeError(path.Root("region_id"),
			fmt.Sprintf("Reading %s: region must match the provider region", listReplicaEdgeSupportedDataSourceTypeName),
			fmt.Sprintf("region_id must be %q (the provider region) because the request is signed and routed for the provider region, but %q was configured.", client.RegionId, regionId))
		return
	}

	request := map[string]interface{}{
		"RegionId": regionId,
		"Azone":    zoneId,
	}
	response, err := NewEbsService(client).ListReplicaEdgeSupported(opCtx, request, deadline)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", listReplicaEdgeSupportedDataSourceTypeName, listReplicaEdgeSupportedAction),
			errs.WrapErrorf(err, errs.DataDefaultErrorMsg, listReplicaEdgeSupportedDataSourceTypeName, listReplicaEdgeSupportedAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	rawRegions, present := response["SupportedRegions"]
	if !present || rawRegions == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", listReplicaEdgeSupportedDataSourceTypeName, listReplicaEdgeSupportedAction),
			fmt.Sprintf("%s returned a response without the SupportedRegions payload, so it was treated as an abnormal response instead of an empty result", listReplicaEdgeSupportedAction),
		)
		return
	}
	regionEntries, ok := rawRegions.([]interface{})
	if !ok {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: mapping $.SupportedRegions", listReplicaEdgeSupportedDataSourceTypeName),
			fmt.Sprintf("unexpected %s response type %T for $.SupportedRegions", listReplicaEdgeSupportedAction, rawRegions),
		)
		return
	}

	supportedRegions := make([]supportedRegionItemModel, 0, len(regionEntries))
	for index, rawRegion := range regionEntries {
		regionEntry, ok := rawRegion.(map[string]interface{})
		if !ok {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping $.SupportedRegions[%d]", listReplicaEdgeSupportedDataSourceTypeName, index),
				fmt.Sprintf("unexpected %s element type %T in $.SupportedRegions", listReplicaEdgeSupportedAction, rawRegion),
			)
			return
		}
		supportedRegionId, ok := diskPoolStringFrom(regionEntry, "RegionId")
		if !ok {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping $.SupportedRegions[%d]", listReplicaEdgeSupportedDataSourceTypeName, index),
				fmt.Sprintf("unexpected %s element without a non-empty string RegionId in $.SupportedRegions", listReplicaEdgeSupportedAction),
			)
			return
		}
		rawZones, present := regionEntry["Zones"]
		if !present || rawZones == nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping $.SupportedRegions[%d]", listReplicaEdgeSupportedDataSourceTypeName, index),
				fmt.Sprintf("%s returned a SupportedRegions element without the Zones payload, so it was treated as an abnormal response instead of an empty result", listReplicaEdgeSupportedAction),
			)
			return
		}
		zones, diags := listReplicaEdgeSupportedZones(rawZones, index)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		supportedRegions = append(supportedRegions, supportedRegionItemModel{
			RegionId: types.StringValue(supportedRegionId),
			Zones:    zones,
		})
	}

	sort.Slice(supportedRegions, func(i, j int) bool {
		return supportedRegions[i].RegionId.ValueString() < supportedRegions[j].RegionId.ValueString()
	})
	model.Id = types.StringValue(helper.DataResourceIdHash([]string{regionId, zoneId}))
	model.SupportedRegions = supportedRegions
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func listReplicaEdgeSupportedZones(raw interface{}, regionIndex int) ([]supportedZoneItemModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	zones := make([]supportedZoneItemModel, 0)
	zoneEntries, ok := raw.([]interface{})
	if !ok {
		diags.AddError(
			fmt.Sprintf("Reading %s: mapping $.SupportedRegions[%d].Zones", listReplicaEdgeSupportedDataSourceTypeName, regionIndex),
			fmt.Sprintf("unexpected %s payload type %T for $.SupportedRegions[%d].Zones", listReplicaEdgeSupportedAction, raw, regionIndex),
		)
		return zones, diags
	}
	for index, rawZone := range zoneEntries {
		zoneEntry, ok := rawZone.(map[string]interface{})
		if !ok {
			diags.AddError(
				fmt.Sprintf("Reading %s: mapping $.SupportedRegions[%d].Zones[%d]", listReplicaEdgeSupportedDataSourceTypeName, regionIndex, index),
				fmt.Sprintf("unexpected %s element type %T in $.SupportedRegions[%d].Zones", listReplicaEdgeSupportedAction, rawZone, regionIndex),
			)
			return zones, diags
		}
		zoneId, ok := diskPoolStringFrom(zoneEntry, "ZoneId")
		if !ok {
			diags.AddError(
				fmt.Sprintf("Reading %s: mapping $.SupportedRegions[%d].Zones[%d]", listReplicaEdgeSupportedDataSourceTypeName, regionIndex, index),
				fmt.Sprintf("unexpected %s element without a non-empty string ZoneId in $.SupportedRegions[%d].Zones", listReplicaEdgeSupportedAction, regionIndex),
			)
			return zones, diags
		}
		supportRtc := types.BoolNull()
		if rawSupportRtc, present := zoneEntry["SupportRtc"]; present && rawSupportRtc != nil {
			value, ok := rawSupportRtc.(bool)
			if !ok {
				diags.AddError(
					fmt.Sprintf("Reading %s: mapping $.SupportedRegions[%d].Zones[%d].SupportRtc", listReplicaEdgeSupportedDataSourceTypeName, regionIndex, index),
					fmt.Sprintf("unexpected %s value type %T for $.SupportedRegions[%d].Zones[%d].SupportRtc", listReplicaEdgeSupportedAction, rawSupportRtc, regionIndex, index),
				)
				return zones, diags
			}
			supportRtc = types.BoolValue(value)
		}
		zones = append(zones, supportedZoneItemModel{
			ZoneId:     types.StringValue(zoneId),
			SupportRtc: supportRtc,
		})
	}
	sort.Slice(zones, func(i, j int) bool {
		return zones[i].ZoneId.ValueString() < zones[j].ZoneId.ValueString()
	})
	return zones, diags
}
