package polardb

import (
	"context"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const crossCloudRegionsTypeName = "alicloud_polardb_cross_cloud_regions"

var (
	_ datasource.DataSource              = &crossCloudRegionsDataSource{}
	_ datasource.DataSourceWithConfigure = &crossCloudRegionsDataSource{}
)

func NewCrossCloudRegionsDataSource() datasource.DataSource {
	return &crossCloudRegionsDataSource{}
}

type crossCloudRegionsDataSource struct {
	fwadapt.DataSourceBase
}

// crossCloudRegionsModel is the state model of the regions data source.
// Regions is a plain ListAttribute with an object element type: this provider
// serves both framework halves behind one protocol 5 server, which cannot
// express nested attributes.
type crossCloudRegionsModel struct {
	Id                 types.String                `tfsdk:"id"`
	CloudProvider      types.String                `tfsdk:"cloud_provider"`
	DBType             types.String                `tfsdk:"db_type"`
	CrossCloudRegionId types.String                `tfsdk:"cross_cloud_region_id"`
	OutputFile         types.String                `tfsdk:"output_file"`
	Ids                []types.String              `tfsdk:"ids"`
	Regions            []crossCloudRegionItemModel `tfsdk:"regions"`
}

type crossCloudRegionItemModel struct {
	ProjectId            types.String              `tfsdk:"project_id"`
	CrossCloudRegionId   types.String              `tfsdk:"cross_cloud_region_id"`
	CrossCloudRegionName types.String              `tfsdk:"cross_cloud_region_name"`
	CrossCloudZoneList   []crossCloudZoneItemModel `tfsdk:"cross_cloud_zone_list"`
}

type crossCloudZoneItemModel struct {
	CrossCloudZoneId   types.String `tfsdk:"cross_cloud_zone_id"`
	CrossCloudZoneName types.String `tfsdk:"cross_cloud_zone_name"`
}

var crossCloudZoneItemType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"cross_cloud_zone_id":   types.StringType,
	"cross_cloud_zone_name": types.StringType,
}}

var crossCloudRegionItemType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"project_id":              types.StringType,
	"cross_cloud_region_id":   types.StringType,
	"cross_cloud_region_name": types.StringType,
	"cross_cloud_zone_list":   types.ListType{ElemType: crossCloudZoneItemType},
}}

func (d *crossCloudRegionsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = crossCloudRegionsTypeName
}

func (d *crossCloudRegionsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of PolarDB cross-cloud opened regions.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source.",
			},
			"cloud_provider": schema.StringAttribute{
				Optional:    true,
				Description: "The cloud provider. Valid values: `HuaweiCloud`, `Azure`. If omitted, regions of all cloud providers are returned.",
				Validators: []validator.String{
					stringvalidator.OneOf("HuaweiCloud", "Azure"),
				},
			},
			"db_type": schema.StringAttribute{
				Optional:    true,
				Description: "The database engine type. Valid values: `MySQL`, `PostgreSQL`, `Oracle`. If omitted, regions of all database engines are returned.",
				Validators: []validator.String{
					stringvalidator.OneOf("MySQL", "PostgreSQL", "Oracle"),
				},
			},
			"cross_cloud_region_id": schema.StringAttribute{
				Optional:    true,
				Description: "The region ID of the third-party cloud used to filter the results.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "File name where to save data source results (after running `terraform plan`).",
			},
			"ids": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of cross-cloud region IDs.",
			},
			"regions": schema.ListAttribute{
				Computed:    true,
				Description: "A list of cross-cloud opened regions.",
				ElementType: crossCloudRegionItemType,
			},
		},
	}
}

func (d *crossCloudRegionsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model crossCloudRegionsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	response, err := d.describeCrossCloudRegions(ctx, &model)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeCrossCloudRegion", crossCloudRegionsTypeName),
			err.Error(),
		)
		return
	}

	items, err := crossCloudRegionItems(response)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing response", crossCloudRegionsTypeName),
			err.Error(),
		)
		return
	}
	model.Regions = make([]crossCloudRegionItemModel, 0, len(items))
	model.Ids = make([]types.String, 0, len(items))
	for _, item := range items {
		regionModel := crossCloudRegionItemModel{
			ProjectId:            types.StringValue(item.ProjectId),
			CrossCloudRegionId:   types.StringValue(item.CrossCloudRegionId),
			CrossCloudRegionName: types.StringValue(item.CrossCloudRegionName),
			CrossCloudZoneList:   make([]crossCloudZoneItemModel, 0, len(item.CrossCloudZoneList)),
		}
		for _, zone := range item.CrossCloudZoneList {
			regionModel.CrossCloudZoneList = append(regionModel.CrossCloudZoneList, crossCloudZoneItemModel{
				CrossCloudZoneId:   types.StringValue(zone.CrossCloudZoneId),
				CrossCloudZoneName: types.StringValue(zone.CrossCloudZoneName),
			})
		}
		model.Regions = append(model.Regions, regionModel)
		model.Ids = append(model.Ids, types.StringValue(item.CrossCloudRegionId))
	}
	model.Id = types.StringValue(crossCloudRegionsId(&model))

	if output := model.OutputFile.ValueString(); output != "" {
		if err := helper.WriteToFile(output, items); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Writing %s: output file", crossCloudRegionsTypeName),
				err.Error(),
			)
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (d *crossCloudRegionsDataSource) describeCrossCloudRegions(ctx context.Context, model *crossCloudRegionsModel) (map[string]interface{}, error) {
	client := d.Meta()
	action := "DescribeCrossCloudRegion"
	request := map[string]interface{}{}
	if v := model.CloudProvider.ValueString(); !model.CloudProvider.IsNull() {
		request["CloudProvider"] = v
	}
	if v := model.DBType.ValueString(); !model.DBType.IsNull() {
		request["DBType"] = v
	}
	if v := model.CrossCloudRegionId.ValueString(); !model.CrossCloudRegionId.IsNull() {
		request["CrossCloudRegionId"] = v
	}

	opCtx, cancel := context.WithTimeout(ctx, 1*time.Minute)
	defer cancel()
	response, err := crossCloudRetryRPC(opCtx, client, action, request, helper.DefaultReadPolicy())
	logs.AddDebug(action, response, request)
	if err != nil {
		return nil, err
	}
	return response, nil
}

// crossCloudZoneItem is one CrossCloudZoneList entry parsed from the API
// response.
type crossCloudZoneItem struct {
	CrossCloudZoneId   string `json:"cross_cloud_zone_id"`
	CrossCloudZoneName string `json:"cross_cloud_zone_name"`
}

// crossCloudRegionItem is one CrossCloudRegionList entry parsed from the API
// response; the JSON tags also shape the output_file content.
type crossCloudRegionItem struct {
	ProjectId            string               `json:"project_id"`
	CrossCloudRegionId   string               `json:"cross_cloud_region_id"`
	CrossCloudRegionName string               `json:"cross_cloud_region_name"`
	CrossCloudZoneList   []crossCloudZoneItem `json:"cross_cloud_zone_list"`
}

func crossCloudRegionItems(response map[string]interface{}) ([]crossCloudRegionItem, error) {
	rawItems, err := crossCloudObjectList(response, "CrossCloudRegionList")
	if err != nil {
		return nil, err
	}
	items := make([]crossCloudRegionItem, 0, len(rawItems))
	for i, item := range rawItems {
		context := fmt.Sprintf("CrossCloudRegionList[%d]", i)
		projectId, err := crossCloudString(item, "ProjectId", context)
		if err != nil {
			return nil, err
		}
		regionId, err := crossCloudString(item, "CrossCloudRegionId", context)
		if err != nil {
			return nil, err
		}
		regionName, err := crossCloudString(item, "CrossCloudRegionName", context)
		if err != nil {
			return nil, err
		}
		rawZones, err := crossCloudOptionalObjectList(item, "CrossCloudZoneList", context)
		if err != nil {
			return nil, err
		}
		zones := make([]crossCloudZoneItem, 0, len(rawZones))
		for j, zone := range rawZones {
			zoneContext := fmt.Sprintf("%s.CrossCloudZoneList[%d]", context, j)
			zoneId, err := crossCloudString(zone, "CrossCloudZoneId", zoneContext)
			if err != nil {
				return nil, err
			}
			zoneName, err := crossCloudString(zone, "CrossCloudZoneName", zoneContext)
			if err != nil {
				return nil, err
			}
			zones = append(zones, crossCloudZoneItem{
				CrossCloudZoneId:   zoneId,
				CrossCloudZoneName: zoneName,
			})
		}
		items = append(items, crossCloudRegionItem{
			ProjectId:            projectId,
			CrossCloudRegionId:   regionId,
			CrossCloudRegionName: regionName,
			CrossCloudZoneList:   zones,
		})
	}
	return items, nil
}

func crossCloudRegionsId(model *crossCloudRegionsModel) string {
	return fmt.Sprintf("%d", helper.Hashcode(fmt.Sprintf("%s:%s:%s",
		model.CloudProvider.ValueString(),
		model.DBType.ValueString(),
		model.CrossCloudRegionId.ValueString(),
	)))
}
