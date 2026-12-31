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

const crossCloudRegionMappingsTypeName = "alicloud_polardb_cross_cloud_region_mappings"

var (
	_ datasource.DataSource              = &crossCloudRegionMappingsDataSource{}
	_ datasource.DataSourceWithConfigure = &crossCloudRegionMappingsDataSource{}
)

func NewCrossCloudRegionMappingsDataSource() datasource.DataSource {
	return &crossCloudRegionMappingsDataSource{}
}

type crossCloudRegionMappingsDataSource struct {
	fwadapt.DataSourceBase
}

// crossCloudRegionMappingsModel is the state model of the region mappings data
// source. Mappings is a plain ListAttribute with an object element type: this
// provider serves both framework halves behind one protocol 5 server, which
// cannot express nested attributes.
type crossCloudRegionMappingsModel struct {
	Id                 types.String                       `tfsdk:"id"`
	CloudProvider      types.String                       `tfsdk:"cloud_provider"`
	AliyunRegionId     types.String                       `tfsdk:"aliyun_region_id"`
	CrossCloudRegionId types.String                       `tfsdk:"cross_cloud_region_id"`
	OutputFile         types.String                       `tfsdk:"output_file"`
	Ids                []types.String                     `tfsdk:"ids"`
	Mappings           []crossCloudRegionMappingItemModel `tfsdk:"mappings"`
}

type crossCloudRegionMappingItemModel struct {
	CloudProvider      types.String `tfsdk:"cloud_provider"`
	AliyunRegionId     types.String `tfsdk:"aliyun_region_id"`
	CrossCloudRegionId types.String `tfsdk:"cross_cloud_region_id"`
}

var crossCloudRegionMappingItemType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"cloud_provider":        types.StringType,
	"aliyun_region_id":      types.StringType,
	"cross_cloud_region_id": types.StringType,
}}

func (d *crossCloudRegionMappingsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = crossCloudRegionMappingsTypeName
}

func (d *crossCloudRegionMappingsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of PolarDB cross-cloud region mappings to Alibaba Cloud regions.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source.",
			},
			"cloud_provider": schema.StringAttribute{
				Optional:    true,
				Description: "The cloud provider. Valid values: `HuaweiCloud`, `Azure`. If omitted, mappings of all cloud providers are returned.",
				Validators: []validator.String{
					stringvalidator.OneOf("HuaweiCloud", "Azure"),
				},
			},
			"aliyun_region_id": schema.StringAttribute{
				Optional:    true,
				Description: "The Alibaba Cloud region ID used to filter the results.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"cross_cloud_region_id": schema.StringAttribute{
				Optional:    true,
				Description: "The third-party cloud region ID used to filter the results.",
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
			"mappings": schema.ListAttribute{
				Computed:    true,
				Description: "A list of cross-cloud region mappings.",
				ElementType: crossCloudRegionMappingItemType,
			},
		},
	}
}

func (d *crossCloudRegionMappingsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model crossCloudRegionMappingsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	response, err := d.describeCrossCloudRegionMappings(ctx, &model)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeCrossCloudRegionMappingToAliyun", crossCloudRegionMappingsTypeName),
			err.Error(),
		)
		return
	}

	items, err := crossCloudRegionMappingItems(response)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing response", crossCloudRegionMappingsTypeName),
			err.Error(),
		)
		return
	}
	model.Mappings = make([]crossCloudRegionMappingItemModel, 0, len(items))
	model.Ids = make([]types.String, 0, len(items))
	for _, item := range items {
		model.Mappings = append(model.Mappings, crossCloudRegionMappingItemModel{
			CloudProvider:      types.StringValue(item.CloudProvider),
			AliyunRegionId:     types.StringValue(item.AliyunRegionId),
			CrossCloudRegionId: types.StringValue(item.CrossCloudRegionId),
		})
		model.Ids = append(model.Ids, types.StringValue(item.CrossCloudRegionId))
	}
	model.Id = types.StringValue(crossCloudRegionMappingsId(&model))

	if output := model.OutputFile.ValueString(); output != "" {
		if err := helper.WriteToFile(output, items); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Writing %s: output file", crossCloudRegionMappingsTypeName),
				err.Error(),
			)
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (d *crossCloudRegionMappingsDataSource) describeCrossCloudRegionMappings(ctx context.Context, model *crossCloudRegionMappingsModel) (map[string]interface{}, error) {
	client := d.Meta()
	action := "DescribeCrossCloudRegionMappingToAliyun"
	request := map[string]interface{}{}
	if v := model.CloudProvider.ValueString(); !model.CloudProvider.IsNull() {
		request["CloudProvider"] = v
	}
	if v := model.AliyunRegionId.ValueString(); !model.AliyunRegionId.IsNull() {
		request["AliyunRegionId"] = v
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

// crossCloudRegionMappingItem is one CrossCloudRegionMappingList entry parsed
// from the API response; the JSON tags also shape the output_file content.
type crossCloudRegionMappingItem struct {
	CloudProvider      string `json:"cloud_provider"`
	AliyunRegionId     string `json:"aliyun_region_id"`
	CrossCloudRegionId string `json:"cross_cloud_region_id"`
}

func crossCloudRegionMappingItems(response map[string]interface{}) ([]crossCloudRegionMappingItem, error) {
	rawItems, err := crossCloudObjectList(response, "CrossCloudRegionMappingList")
	if err != nil {
		return nil, err
	}
	items := make([]crossCloudRegionMappingItem, 0, len(rawItems))
	for i, item := range rawItems {
		context := fmt.Sprintf("CrossCloudRegionMappingList[%d]", i)
		cloudProvider, err := crossCloudString(item, "CloudProvider", context)
		if err != nil {
			return nil, err
		}
		aliyunRegionId, err := crossCloudString(item, "AliyunRegionId", context)
		if err != nil {
			return nil, err
		}
		crossCloudRegionId, err := crossCloudString(item, "CrossCloudRegionId", context)
		if err != nil {
			return nil, err
		}
		items = append(items, crossCloudRegionMappingItem{
			CloudProvider:      cloudProvider,
			AliyunRegionId:     aliyunRegionId,
			CrossCloudRegionId: crossCloudRegionId,
		})
	}
	return items, nil
}

func crossCloudRegionMappingsId(model *crossCloudRegionMappingsModel) string {
	return fmt.Sprintf("%d", helper.Hashcode(fmt.Sprintf("%s:%s:%s",
		model.CloudProvider.ValueString(),
		model.AliyunRegionId.ValueString(),
		model.CrossCloudRegionId.ValueString(),
	)))
}
