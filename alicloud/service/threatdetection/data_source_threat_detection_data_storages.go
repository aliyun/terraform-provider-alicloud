package threatdetection

import (
	"context"
	"fmt"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const dataStoragesTypeName = "alicloud_threat_detection_data_storages"

var (
	_ datasource.DataSource              = &dataStoragesDataSource{}
	_ datasource.DataSourceWithConfigure = &dataStoragesDataSource{}
)

var dataStorageEntryAttrTypes = map[string]attr.Type{
	"data_storage_region_id":         types.StringType,
	"log_project":                    types.StringType,
	"multi_account_delivery_enabled": types.BoolType,
	"configuration_version":          types.Int64Type,
	"target_project":                 types.StringType,
}

var dataStorageEntryObjectType = types.ObjectType{AttrTypes: dataStorageEntryAttrTypes}

// NewDataStoragesDataSource returns the ThreatDetection log storage data source.
func NewDataStoragesDataSource() datasource.DataSource {
	return &dataStoragesDataSource{}
}

type dataStoragesDataSource struct {
	fwadapt.DataSourceBase
}

type dataStoragesModel struct {
	Id           types.String `tfsdk:"id"`
	DataStorages types.List   `tfsdk:"data_storages"`
}

func (d *dataStoragesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = dataStoragesTypeName
}

func (d *dataStoragesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides the Threat Detection log storage configuration of the current account. The configuration is a singleton, so the list holds exactly one entry when the account has configured log storage.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source. It equals the Threat Detection data management center region of the provider configuration: cn-hangzhou for mainland China assets or ap-southeast-1 for overseas assets.",
			},
			"data_storages": schema.ListAttribute{
				Computed:    true,
				ElementType: dataStorageEntryObjectType,
				Description: "A list of log storage configurations of the current account. It is empty when the account has not configured log storage.",
			},
		},
	}
}

func (d *dataStoragesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	providerRegion := d.Meta().RegionId
	if strings.TrimSpace(providerRegion) == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: missing identity", dataStoragesTypeName),
			"The provider region is empty, so the log storage cannot be addressed.",
		)
		return
	}

	object, err := dataStorageGet(ctx, d.Meta(), providerRegion)
	if dataStorageIsNotFound(err) {
		resp.Diagnostics.Append(resp.State.Set(ctx, dataStoragesState(nil, providerRegion))...)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", dataStoragesTypeName, dataStorageGetAction),
			errs.WrapErrorf(err, errs.DataDefaultErrorMsg, dataStoragesTypeName, dataStorageGetAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if message := dataStorageDeliverySettingsError(object); message != "" {
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Reading %s: multi-account delivery settings unavailable", dataStoragesTypeName),
			fmt.Sprintf("%s reported %q; the multi-account delivery attributes are not returned.", dataStorageGetAction, message),
		)
	}

	model := dataStoragesState(object, providerRegion)
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func dataStoragesState(object map[string]interface{}, providerRegion string) dataStoragesModel {
	elements := make([]attr.Value, 0, 1)
	if data, ok := object["Data"].(map[string]interface{}); ok {
		if regionId, _ := data["DataStorageRegionId"].(string); regionId != "" {
			logProject := types.StringNull()
			if value, ok := data["LogProject"].(string); ok && value != "" {
				logProject = types.StringValue(value)
			}
			multiAccountDeliveryEnabled := types.BoolNull()
			configurationVersion := types.Int64Null()
			targetProject := types.StringNull()
			settings := dataStorageParseDeliverySettings(object)
			if settings.HasEnabled {
				multiAccountDeliveryEnabled = types.BoolValue(settings.Enabled)
			}
			if settings.HasConfigurationVersion {
				configurationVersion = types.Int64Value(settings.ConfigurationVersion)
			}
			if settings.HasTargetProject {
				targetProject = types.StringValue(settings.TargetProject)
			}
			elements = append(elements, types.ObjectValueMust(dataStorageEntryAttrTypes, map[string]attr.Value{
				"data_storage_region_id":         types.StringValue(regionId),
				"log_project":                    logProject,
				"multi_account_delivery_enabled": multiAccountDeliveryEnabled,
				"configuration_version":          configurationVersion,
				"target_project":                 targetProject,
			}))
		}
	}
	return dataStoragesModel{
		Id:           types.StringValue(providerRegion),
		DataStorages: types.ListValueMust(dataStorageEntryObjectType, elements),
	}
}
