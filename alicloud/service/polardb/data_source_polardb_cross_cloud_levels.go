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

const crossCloudLevelsTypeName = "alicloud_polardb_cross_cloud_levels"

var (
	_ datasource.DataSource              = &crossCloudLevelsDataSource{}
	_ datasource.DataSourceWithConfigure = &crossCloudLevelsDataSource{}
)

func NewCrossCloudLevelsDataSource() datasource.DataSource {
	return &crossCloudLevelsDataSource{}
}

type crossCloudLevelsDataSource struct {
	fwadapt.DataSourceBase
}

// crossCloudLevelsModel is the state model of the levels data source. Levels is
// a plain ListAttribute with an object element type: this provider serves both
// framework halves behind one protocol 5 server, which cannot express nested
// attributes.
type crossCloudLevelsModel struct {
	Id          types.String               `tfsdk:"id"`
	ProjectId   types.String               `tfsdk:"project_id"`
	DBType      types.String               `tfsdk:"db_type"`
	DBVersion   types.String               `tfsdk:"db_version"`
	StorageType types.String               `tfsdk:"storage_type"`
	OutputFile  types.String               `tfsdk:"output_file"`
	Ids         []types.String             `tfsdk:"ids"`
	Levels      []crossCloudLevelItemModel `tfsdk:"levels"`
}

type crossCloudLevelItemModel struct {
	DBType    types.String `tfsdk:"db_type"`
	LevelName types.String `tfsdk:"level_name"`
	LevelCode types.String `tfsdk:"level_code"`
}

var crossCloudLevelItemType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"db_type":    types.StringType,
	"level_name": types.StringType,
	"level_code": types.StringType,
}}

func (d *crossCloudLevelsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = crossCloudLevelsTypeName
}

func (d *crossCloudLevelsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of PolarDB cross-cloud supported specifications(levels).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source.",
			},
			"project_id": schema.StringAttribute{
				Required: true,
				Description: "The ID of the cross-cloud resource pool. " +
					"Call the `alicloud_polardb_cross_cloud_regions` data source to query available resource pool IDs.",
			},
			"db_type": schema.StringAttribute{
				Required:    true,
				Description: "The database engine type. Valid values: `MySQL`, `PostgreSQL`, `Oracle`.",
				Validators: []validator.String{
					stringvalidator.OneOf("MySQL", "PostgreSQL", "Oracle"),
				},
			},
			"db_version": schema.StringAttribute{
				Optional: true,
				Description: "The version of the database engine. " +
					"MySQL valid values: `5.6`, `5.7`, `8.0`; PostgreSQL valid values: `11`, `14`, `15`.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"storage_type": schema.StringAttribute{
				Required:    true,
				Description: "The storage type. Valid values: `LocalSsd`, `SharedStorage`.",
				Validators: []validator.String{
					stringvalidator.OneOf("LocalSsd", "SharedStorage"),
				},
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "File name where to save data source results (after running `terraform plan`).",
			},
			"ids": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of level codes.",
			},
			"levels": schema.ListAttribute{
				Computed:    true,
				Description: "A list of cross-cloud supported specifications.",
				ElementType: crossCloudLevelItemType,
			},
		},
	}
}

func (d *crossCloudLevelsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model crossCloudLevelsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	response, err := d.describeCrossCloudLevels(ctx, &model)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeCrossCloudLevels", crossCloudLevelsTypeName),
			err.Error(),
		)
		return
	}

	items, err := crossCloudLevelItems(response)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing response", crossCloudLevelsTypeName),
			err.Error(),
		)
		return
	}
	model.Levels = make([]crossCloudLevelItemModel, 0, len(items))
	model.Ids = make([]types.String, 0, len(items))
	for _, item := range items {
		model.Levels = append(model.Levels, crossCloudLevelItemModel{
			DBType:    types.StringValue(item.DBType),
			LevelName: types.StringValue(item.LevelName),
			LevelCode: types.StringValue(item.LevelCode),
		})
		model.Ids = append(model.Ids, types.StringValue(item.LevelCode))
	}
	model.Id = types.StringValue(crossCloudLevelsId(&model))

	if output := model.OutputFile.ValueString(); output != "" {
		if err := helper.WriteToFile(output, items); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Writing %s: output file", crossCloudLevelsTypeName),
				err.Error(),
			)
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (d *crossCloudLevelsDataSource) describeCrossCloudLevels(ctx context.Context, model *crossCloudLevelsModel) (map[string]interface{}, error) {
	client := d.Meta()
	action := "DescribeCrossCloudLevels"
	request := map[string]interface{}{
		"ProjectId":   model.ProjectId.ValueString(),
		"DBType":      model.DBType.ValueString(),
		"StorageType": model.StorageType.ValueString(),
	}
	if v := model.DBVersion.ValueString(); !model.DBVersion.IsNull() {
		request["DBVersion"] = v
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

// crossCloudLevelItem is one CrossCloudLevelList entry parsed from the API
// response; the JSON tags also shape the output_file content.
type crossCloudLevelItem struct {
	DBType    string `json:"db_type"`
	LevelName string `json:"level_name"`
	LevelCode string `json:"level_code"`
}

func crossCloudLevelItems(response map[string]interface{}) ([]crossCloudLevelItem, error) {
	rawItems, err := crossCloudObjectList(response, "CrossCloudLevelList")
	if err != nil {
		return nil, err
	}
	items := make([]crossCloudLevelItem, 0, len(rawItems))
	for i, item := range rawItems {
		context := fmt.Sprintf("CrossCloudLevelList[%d]", i)
		dbType, err := crossCloudString(item, "DBType", context)
		if err != nil {
			return nil, err
		}
		levelName, err := crossCloudString(item, "LevelName", context)
		if err != nil {
			return nil, err
		}
		levelCode, err := crossCloudString(item, "LevelCode", context)
		if err != nil {
			return nil, err
		}
		items = append(items, crossCloudLevelItem{
			DBType:    dbType,
			LevelName: levelName,
			LevelCode: levelCode,
		})
	}
	return items, nil
}

func crossCloudLevelsId(model *crossCloudLevelsModel) string {
	return fmt.Sprintf("%d", helper.Hashcode(fmt.Sprintf("%s:%s:%s:%s",
		model.ProjectId.ValueString(),
		model.DBType.ValueString(),
		model.DBVersion.ValueString(),
		model.StorageType.ValueString(),
	)))
}
