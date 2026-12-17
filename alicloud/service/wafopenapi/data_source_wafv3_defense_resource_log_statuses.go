package wafopenapi

import (
	"context"
	"fmt"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const wafv3DefenseResourceLogStatusesTypeName = "alicloud_wafv3_defense_resource_log_statuses"

var (
	_ datasource.DataSource              = &wafv3DefenseResourceLogStatusesDataSource{}
	_ datasource.DataSourceWithConfigure = &wafv3DefenseResourceLogStatusesDataSource{}
)

// NewWafv3DefenseResourceLogStatusesDataSource returns the protection object log switch data source.
func NewWafv3DefenseResourceLogStatusesDataSource() datasource.DataSource {
	return &wafv3DefenseResourceLogStatusesDataSource{}
}

type wafv3DefenseResourceLogStatusesDataSource struct {
	fwadapt.DataSourceBase
}

type wafv3DefenseResourceLogStatusesModel struct {
	Id         types.String `tfsdk:"id"`
	InstanceId types.String `tfsdk:"instance_id"`
	Resources  types.List   `tfsdk:"resources"`
	Statuses   types.List   `tfsdk:"statuses"`
}

var wafv3DefenseResourceLogStatusEntryAttrTypes = map[string]attr.Type{
	"resource": types.StringType,
	"status":   types.BoolType,
}

var wafv3DefenseResourceLogStatusEntryObjectType = types.ObjectType{AttrTypes: wafv3DefenseResourceLogStatusEntryAttrTypes}

func (d *wafv3DefenseResourceLogStatusesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = wafv3DefenseResourceLogStatusesTypeName
}

func (d *wafv3DefenseResourceLogStatusesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides the log collection switches of the requested WAF 3.0 protection objects in one instance.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the instance ID and the requested protection objects.",
			},
			"instance_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the WAF 3.0 instance that owns the protection objects, such as `waf-cn-zz11zcl****`.",
			},
			"resources": schema.ListAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "The names of the protection objects to query, for example ALB protection objects such as `alb-wewbb23dfsetetcic1242-0****`. The names are returned by `DescribeDefenseResources` (`Resources[].Resource`) and can be filtered by `product=alb`. Duplicate names are queried once.",
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
					listvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1)),
				},
			},
			"statuses": schema.ListAttribute{
				Computed:    true,
				ElementType: wafv3DefenseResourceLogStatusEntryObjectType,
				Description: "The log collection switches of the requested protection objects that exist in the instance, in the order of `resources`. A requested name that is not an existing protection object is omitted.",
			},
		},
	}
}

func (d *wafv3DefenseResourceLogStatusesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	// Unknown configuration cannot be turned into a complete request: the query
	// would silently ask a wider or narrower question than the user configured.
	if !req.Config.Raw.IsFullyKnown() {
		if req.ClientCapabilities.DeferralAllowed {
			resp.Deferred = &datasource.Deferred{Reason: datasource.DeferredReasonDataSourceConfigUnknown}
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the configuration is not known yet", wafv3DefenseResourceLogStatusesTypeName),
			"The configuration still contains unknown values, so the requested protection objects cannot be sent. Apply the configuration that defines them and read the data source again.",
		)
		return
	}

	var model wafv3DefenseResourceLogStatusesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	requested := make([]string, 0, len(model.Resources.Elements()))
	seen := make(map[string]struct{}, len(model.Resources.Elements()))
	for i, element := range model.Resources.Elements() {
		text, ok := element.(types.String)
		if !ok || text.IsNull() || text.IsUnknown() || strings.TrimSpace(text.ValueString()) == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid resources element", wafv3DefenseResourceLogStatusesTypeName),
				fmt.Sprintf("resources[%d] is %v; every entry must be a protection object name such as \"alb-wewbb23dfsetetcic1242-0****\".", i, element),
			)
			return
		}
		name := text.ValueString()
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		requested = append(requested, name)
	}

	service := NewWafOpenapiService(d.Meta())
	existing, err := service.DescribeWafv3DefenseResourceNames(ctx, model.InstanceId.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: listing the protection objects", wafv3DefenseResourceLogStatusesTypeName),
			err.Error(),
		)
		return
	}
	confirmed := make([]string, 0, len(requested))
	for _, name := range requested {
		if _, ok := existing[name]; ok {
			confirmed = append(confirmed, name)
		}
	}
	statuses := map[string]bool{}
	if len(confirmed) > 0 {
		statuses, err = service.DescribeWafv3DefenseResourceLogStatuses(ctx, model.InstanceId.ValueString(), confirmed)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling DescribeResourceLogStatus", wafv3DefenseResourceLogStatusesTypeName),
				err.Error(),
			)
			return
		}
	}

	elements := make([]attr.Value, 0, len(requested))
	for _, name := range requested {
		status, ok := statuses[name]
		if !ok {
			continue
		}
		elements = append(elements, types.ObjectValueMust(wafv3DefenseResourceLogStatusEntryAttrTypes, map[string]attr.Value{
			"resource": types.StringValue(name),
			"status":   types.BoolValue(status),
		}))
	}

	model.Id = types.StringValue(helper.DataResourceIdHash(append([]string{model.InstanceId.ValueString()}, requested...)))
	model.Statuses = types.ListValueMust(wafv3DefenseResourceLogStatusEntryObjectType, elements)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
