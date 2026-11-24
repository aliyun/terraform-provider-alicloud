package dlfnext

import (
	"context"
	"sort"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const vpcConfigsDataSourceTypeName = "alicloud_dlf_next_vpc_configs"

var (
	_ datasource.DataSource              = &vpcConfigsDataSource{}
	_ datasource.DataSourceWithConfigure = &vpcConfigsDataSource{}
)

func NewVpcConfigsDataSource() datasource.DataSource {
	return &vpcConfigsDataSource{}
}

type vpcConfigsDataSource struct {
	fwadapt.DataSourceBase
	lister vpcConfigVpcLister
}

type vpcConfigsDataSourceModel struct {
	Id         types.String `tfsdk:"id"`
	Ids        types.List   `tfsdk:"ids"`
	OutputFile types.String `tfsdk:"output_file"`
	VpcConfigs types.List   `tfsdk:"vpc_configs"`
}

type vpcConfigsItemModel struct {
	VpcId           types.String `tfsdk:"vpc_id"`
	CreatedAt       types.String `tfsdk:"created_at"`
	ExtendedOptions types.Map    `tfsdk:"extended_options"`
}

// vpcConfigItem is the plain (non-terraform) projection used by the filtering,
// sorting and output-file helpers; keeping it framework-free makes the
// discrimination logic unit-testable without a provider server.
type vpcConfigItem struct {
	VpcId           string            `json:"vpc_id"`
	CreatedAt       string            `json:"created_at"`
	ExtendedOptions map[string]string `json:"extended_options"`
}

func (d *vpcConfigsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = vpcConfigsDataSourceTypeName
}

func (d *vpcConfigsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides the list of DLF Next trusted VPCs (VPC configurations) of the current account.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of VPC IDs to filter by; the matched VPC IDs are also returned here.",
			},
			"output_file": schema.StringAttribute{
				Optional: true,
			},
			"vpc_configs": schema.ListAttribute{
				Computed:    true,
				ElementType: vpcConfigItemObjectType(),
				Description: "The matched trusted VPC entries.",
			},
		},
	}
}

func (d *vpcConfigsDataSource) listVpcConfigs(ctx context.Context, timeout time.Duration) ([]interface{}, error) {
	if d.lister != nil {
		return d.lister(timeout)
	}
	service := newVpcConfigService(d.Meta())
	return service.GetVpcConfigWithTimeout(ctx, timeout)
}

func (d *vpcConfigsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model vpcConfigsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	idSet := map[string]bool{}
	if !model.Ids.IsNull() && !model.Ids.IsUnknown() {
		var ids []string
		resp.Diagnostics.Append(model.Ids.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for _, id := range ids {
			idSet[id] = true
		}
	}

	objects, err := d.listVpcConfigs(ctx, vpcConfigTimeout)
	if err != nil {
		resp.Diagnostics.AddError("Listing "+vpcConfigsDataSourceTypeName, errs.WrapError(err).Error())
		return
	}

	matchedIds, items := filterVpcConfigItems(objects, idSet)
	sort.Strings(matchedIds)
	items = sortVpcConfigItems(items)

	idsList, diags := types.ListValueFrom(ctx, types.StringType, matchedIds)
	resp.Diagnostics.Append(diags...)

	itemModels := make([]vpcConfigsItemModel, len(items))
	for i, item := range items {
		itemModels[i], diags = vpcConfigItemModelFromItem(ctx, item)
		resp.Diagnostics.Append(diags...)
	}
	configsList, diags := types.ListValueFrom(ctx, vpcConfigItemObjectType(), itemModels)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(vpcConfigsID(matchedIds))
	model.Ids = idsList
	model.VpcConfigs = configsList

	if !model.OutputFile.IsNull() && !model.OutputFile.IsUnknown() && model.OutputFile.ValueString() != "" {
		if writeErr := writeVpcConfigsOutput(model.OutputFile.ValueString(), items); writeErr != nil {
			resp.Diagnostics.AddError("Writing output_file", writeErr.Error())
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// filterVpcConfigItems projects the raw objects and applies the ids filter; a
// nil/empty ids set means no id filter.
func filterVpcConfigItems(objects []interface{}, idSet map[string]bool) ([]string, []vpcConfigItem) {
	ids := make([]string, 0, len(objects))
	items := make([]vpcConfigItem, 0, len(objects))
	for _, raw := range objects {
		object, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		entry := vpcConfigEntryFromObject(object)
		if entry.vpcId == "" {
			continue
		}
		if len(idSet) > 0 && !idSet[entry.vpcId] {
			continue
		}
		ids = append(ids, entry.vpcId)
		items = append(items, vpcConfigItem{
			VpcId:           entry.vpcId,
			CreatedAt:       entry.createdAt,
			ExtendedOptions: entry.extendedOptions,
		})
	}
	return ids, items
}

// sortVpcConfigItems returns a copy sorted by vpc_id so the list is stable.
func sortVpcConfigItems(items []vpcConfigItem) []vpcConfigItem {
	sorted := make([]vpcConfigItem, len(items))
	copy(sorted, items)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].VpcId < sorted[j].VpcId })
	return sorted
}

// vpcConfigsID returns a stable id from the sorted matched VPC ids.
func vpcConfigsID(ids []string) string {
	sorted := make([]string, len(ids))
	copy(sorted, ids)
	sort.Strings(sorted)
	return helper.DataResourceIdHash(sorted)
}

// writeVpcConfigsOutput writes the matched entries to output_file.
func writeVpcConfigsOutput(path string, items []vpcConfigItem) error {
	return helper.WriteToFile(path, items)
}

func vpcConfigItemModelFromItem(ctx context.Context, item vpcConfigItem) (vpcConfigsItemModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	model := vpcConfigsItemModel{
		VpcId:     types.StringValue(item.VpcId),
		CreatedAt: vpcConfigStringOrNull(item.CreatedAt),
	}
	options, optionsDiags := frameworkVpcConfigOptions(ctx, item.ExtendedOptions)
	diags.Append(optionsDiags...)
	model.ExtendedOptions = options
	return model, diags
}

func vpcConfigStringOrNull(s string) types.String {
	if s == "" {
		return types.StringNull()
	}
	return types.StringValue(s)
}

func vpcConfigItemObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"vpc_id":           types.StringType,
		"created_at":       types.StringType,
		"extended_options": types.MapType{ElemType: types.StringType},
	}}
}
