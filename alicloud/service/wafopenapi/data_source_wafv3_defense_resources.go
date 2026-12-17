package wafopenapi

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const wafv3DefenseResourcesTypeName = "alicloud_wafv3_defense_resources"

var (
	_ datasource.DataSource              = &wafv3DefenseResourcesDataSource{}
	_ datasource.DataSourceWithConfigure = &wafv3DefenseResourcesDataSource{}
)

// NewWafv3DefenseResourcesDataSource returns the protection object listing data source.
func NewWafv3DefenseResourcesDataSource() datasource.DataSource {
	return &wafv3DefenseResourcesDataSource{}
}

type wafv3DefenseResourcesDataSource struct {
	fwadapt.DataSourceBase
}

type wafv3DefenseResourcesModel struct {
	Id           types.String `tfsdk:"id"`
	InstanceId   types.String `tfsdk:"instance_id"`
	Product      types.String `tfsdk:"product"`
	ResourceLike types.String `tfsdk:"resource_like"`
	TotalCount   types.Int64  `tfsdk:"total_count"`
	Resources    types.List   `tfsdk:"resources"`
}

var wafv3DefenseResourceEntryAttrTypes = map[string]attr.Type{
	"resource":                           types.StringType,
	"product":                            types.StringType,
	"pattern":                            types.StringType,
	"instance_id":                        types.StringType,
	"resource_status":                    types.StringType,
	"resource_group":                     types.StringType,
	"resource_origin":                    types.StringType,
	"description":                        types.StringType,
	"owner_user_id":                      types.StringType,
	"resource_manager_resource_group_id": types.StringType,
	"gmt_create":                         types.Int64Type,
	"gmt_modified":                       types.Int64Type,
}

var wafv3DefenseResourceEntryObjectType = types.ObjectType{AttrTypes: wafv3DefenseResourceEntryAttrTypes}

func (d *wafv3DefenseResourcesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = wafv3DefenseResourcesTypeName
}

func (d *wafv3DefenseResourcesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists the protection objects of a WAF 3.0 instance, optionally filtered by asset type and a fuzzy resource name, and returns the objects that match.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the instance ID and the filters.",
			},
			"instance_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the WAF 3.0 instance that owns the protection objects, such as `waf-cn-zz11zcl****`.",
			},
			"product": schema.StringAttribute{
				Optional:    true,
				Description: "The asset type of the protection objects to return. Valid values: `waf`, `alb`, `clb`, `ecs`, `mse` and `fc`. `waf` means objects connected through CNAME or another WAF-only method, while the other values mean objects connected through that cloud product. When it is not set, protection objects of every asset type are returned.",
				Validators: []validator.String{
					stringvalidator.OneOf("waf", "alb", "clb", "ecs", "mse", "fc"),
				},
			},
			"resource_like": schema.StringAttribute{
				Optional:    true,
				Description: "A partial protection object name used for a fuzzy match, such as `example.aliyundoc.c`. When it is not set, protection objects with any name are returned.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The number of protection objects that match the filters.",
			},
			"resources": schema.ListAttribute{
				Computed:    true,
				ElementType: wafv3DefenseResourceEntryObjectType,
				Description: "The protection objects that match the filters, in ascending order of `resource`. See `resources` below.",
			},
		},
	}
}

func (d *wafv3DefenseResourcesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	// Unknown configuration cannot be turned into a complete request: the query
	// would silently ask a wider or narrower question than the user configured.
	if !req.Config.Raw.IsFullyKnown() {
		if req.ClientCapabilities.DeferralAllowed {
			resp.Deferred = &datasource.Deferred{Reason: datasource.DeferredReasonDataSourceConfigUnknown}
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the configuration is not known yet", wafv3DefenseResourcesTypeName),
			"The configuration still contains unknown values, so the protection object query cannot be sent. Apply the configuration that defines them and read the data source again.",
		)
		return
	}

	var model wafv3DefenseResourcesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewWafOpenapiService(d.Meta())
	objects, err := service.DescribeWafv3DefenseResources(ctx, model.InstanceId.ValueString(), Wafv3DefenseResourceQuery{
		Product:      model.Product.ValueString(),
		ResourceLike: model.ResourceLike.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: listing the protection objects", wafv3DefenseResourcesTypeName),
			err.Error(),
		)
		return
	}

	elements := make([]attr.Value, 0, len(objects))
	for _, object := range objects {
		elements = append(elements, types.ObjectValueMust(wafv3DefenseResourceEntryAttrTypes, map[string]attr.Value{
			"resource":                           wafv3DefenseResourceString(object, "Resource"),
			"product":                            wafv3DefenseResourceString(object, "Product"),
			"pattern":                            wafv3DefenseResourceString(object, "Pattern"),
			"instance_id":                        wafv3DefenseResourceString(object, "InstanceId"),
			"resource_status":                    wafv3DefenseResourceString(object, "ResourceStatus"),
			"resource_group":                     wafv3DefenseResourceString(object, "ResourceGroup"),
			"resource_origin":                    wafv3DefenseResourceString(object, "ResourceOrigin"),
			"description":                        wafv3DefenseResourceString(object, "Description"),
			"owner_user_id":                      wafv3DefenseResourceString(object, "OwnerUserId"),
			"resource_manager_resource_group_id": wafv3DefenseResourceString(object, "ResourceManagerResourceGroupId"),
			"gmt_create":                         Wafv3DefenseResourceInt64(object, "GmtCreate"),
			"gmt_modified":                       Wafv3DefenseResourceInt64(object, "GmtModified"),
		}))
	}

	model.Id = types.StringValue(helper.DataResourceIdHash([]string{
		model.InstanceId.ValueString(),
		model.Product.ValueString(),
		model.ResourceLike.ValueString(),
	}))
	// The listing is deduplicated by resource name, so the exported count is the
	// number of distinct objects returned, not the number of raw page rows.
	model.TotalCount = types.Int64Value(int64(len(objects)))
	model.Resources = types.ListValueMust(wafv3DefenseResourceEntryObjectType, elements)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func wafv3DefenseResourceString(object map[string]interface{}, key string) attr.Value {
	if value, ok := object[key].(string); ok && value != "" {
		return types.StringValue(value)
	}
	return types.StringNull()
}

// Wafv3DefenseResourceInt64 maps an API numeric field to a Framework value.
func Wafv3DefenseResourceInt64(object map[string]interface{}, key string) attr.Value {
	switch value := object[key].(type) {
	case int:
		return types.Int64Value(int64(value))
	case int64:
		return types.Int64Value(value)
	case float64:
		return types.Int64Value(int64(value))
	case json.Number:
		if parsed, err := value.Int64(); err == nil {
			return types.Int64Value(parsed)
		}
	case string:
		if parsed, err := strconv.ParseInt(value, 10, 64); err == nil {
			return types.Int64Value(parsed)
		}
	}
	return types.Int64Null()
}
