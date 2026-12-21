package threatdetection

import (
	"context"
	"fmt"
	"regexp"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const playbooksDataSourceTypeName = "alicloud_threat_detection_playbooks"

var (
	_ datasource.DataSource              = &playbooksDataSource{}
	_ datasource.DataSourceWithConfigure = &playbooksDataSource{}

	playbookInputConfigObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
		"field_name":        types.StringType,
		"field_type":        types.StringType,
		"default_value":     types.StringType,
		"required":          types.BoolType,
		"arrayed":           types.BoolType,
		"field_path":        types.StringType,
		"field_check_regex": types.StringType,
		"field_example":     types.StringType,
		"field_class":       types.StringType,
		"field_description": types.StringType,
	}}

	playbookOutputConfigObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
		"field_name":        types.StringType,
		"field_type":        types.StringType,
		"field_description": types.StringType,
		"default_value":     types.StringType,
		"field_example":     types.StringType,
	}}

	playbookDataSourceItemObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
		"playbook_uuid":           types.StringType,
		"playbook_name":           types.StringType,
		"playbook_description":    types.StringType,
		"playbook_type":           types.StringType,
		"playbook_param_type":     types.StringType,
		"playbook_status":         types.Int64Type,
		"playbook_extension":      types.StringType,
		"playbook_input_configs":  types.ListType{ElemType: playbookInputConfigObjectType},
		"playbook_output_configs": types.ListType{ElemType: playbookOutputConfigObjectType},
		"create_time":             types.StringType,
		"update_time":             types.StringType,
	}}
)

func NewPlaybooksDataSource() datasource.DataSource {
	return &playbooksDataSource{}
}

type playbooksDataSource struct {
	fwadapt.DataSourceBase
}

type playbooksDataSourceModel struct {
	Id                 types.String                   `tfsdk:"id"`
	Ids                types.List                     `tfsdk:"ids"`
	NameRegex          types.String                   `tfsdk:"name_regex"`
	Status             types.Int64                    `tfsdk:"status"`
	PlaybookType       types.String                   `tfsdk:"playbook_type"`
	ParamTypes         types.List                     `tfsdk:"param_types"`
	ExecutionStartTime types.Int64                    `tfsdk:"execution_start_time"`
	ExecutionEndTime   types.Int64                    `tfsdk:"execution_end_time"`
	Order              types.String                   `tfsdk:"order"`
	OrderField         types.String                   `tfsdk:"order_field"`
	Names              types.List                     `tfsdk:"names"`
	TotalCount         types.Int64                    `tfsdk:"total_count"`
	Playbooks          []playbooksDataSourceItemModel `tfsdk:"playbooks"`
}

type playbooksDataSourceItemModel struct {
	PlaybookUuid          types.String                `tfsdk:"playbook_uuid"`
	PlaybookName          types.String                `tfsdk:"playbook_name"`
	PlaybookDescription   types.String                `tfsdk:"playbook_description"`
	PlaybookType          types.String                `tfsdk:"playbook_type"`
	PlaybookParamType     types.String                `tfsdk:"playbook_param_type"`
	PlaybookStatus        types.Int64                 `tfsdk:"playbook_status"`
	PlaybookExtension     types.String                `tfsdk:"playbook_extension"`
	PlaybookInputConfigs  []playbookInputConfigModel  `tfsdk:"playbook_input_configs"`
	PlaybookOutputConfigs []playbookOutputConfigModel `tfsdk:"playbook_output_configs"`
	CreateTime            types.String                `tfsdk:"create_time"`
	UpdateTime            types.String                `tfsdk:"update_time"`
}

type playbooksNameRegexValidator struct{}

func (v playbooksNameRegexValidator) Description(context.Context) string {
	return "The value must be a valid regular expression."
}

func (v playbooksNameRegexValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v playbooksNameRegexValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, err := regexp.Compile(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Name Regex", err.Error())
	}
}

func (d *playbooksDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = playbooksDataSourceTypeName
}

func (d *playbooksDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Threat Detection Playbooks of the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the configured filters and the matched playbook UUIDs.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of playbook UUIDs used to filter the results. When omitted or empty, no ID filter is applied. A single configured ID is sent to the API; all configured IDs are rechecked by the provider. The attribute is also an output holding the UUIDs of the matched playbooks.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by playbook name. The filter is applied on the provider side after all pages are read.",
				Validators: []validator.String{
					playbooksNameRegexValidator{},
				},
			},
			"status": schema.Int64Attribute{
				Optional:    true,
				Description: "The publishing status used to filter the playbooks. Valid values: `0` (not published) and `1` (published).",
				Validators: []validator.Int64{
					int64validator.OneOf(0, 1),
				},
			},
			"playbook_type": schema.StringAttribute{
				Optional:    true,
				Description: "The type of the playbooks used to filter the results. Valid values: `preset`, `user` and `component`.",
				Validators: []validator.String{
					stringvalidator.OneOf(playbookTypeValues...),
				},
			},
			"param_types": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "A list of parameter types sent to the API and rechecked by the provider. Valid values: `template-ip`, `template-file`, `template-process`, `template-host`, `template-domain`, `template-container`, `template-incident`, `template-alert` and `custom`.",
				Validators: []validator.List{
					listvalidator.ValueStringsAre(stringvalidator.OneOf(playbookParamTypeValues...)),
				},
			},
			"execution_start_time": schema.Int64Attribute{
				Optional:    true,
				Description: "The start time of the latest playbook execution used to filter the results, as a millisecond timestamp.",
			},
			"execution_end_time": schema.Int64Attribute{
				Optional:    true,
				Description: "The end time of the latest playbook execution used to filter the results, as a millisecond timestamp.",
			},
			"order": schema.StringAttribute{
				Optional:    true,
				Description: "The sorting order. Valid values: `desc` and `asc`.",
				Validators: []validator.String{
					stringvalidator.OneOf(playbookListOrderValues...),
				},
			},
			"order_field": schema.StringAttribute{
				Optional:    true,
				Description: "The field used for sorting. Valid values: `UpdateTime` and `ExecutionTime`.",
				Validators: []validator.String{
					stringvalidator.OneOf(playbookListOrderFieldValues...),
				},
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of playbook names that match the configured filters.",
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The total number of playbooks reported by ListPlaybooks for the server-filtered query. Provider-side filters such as `name_regex` can reduce the returned `playbooks` further.",
			},
			"playbooks": schema.ListAttribute{
				Computed:    true,
				ElementType: playbookDataSourceItemObjectType,
				Description: "A list of playbooks that match the configured filters. Each element contains the fields returned by ListPlaybooks.",
			},
		},
	}
}

func playbookListBaseRequest(model playbooksDataSourceModel) map[string]interface{} {
	request := map[string]interface{}{}
	if !model.Status.IsNull() && !model.Status.IsUnknown() {
		request[playbookStatusName] = model.Status.ValueInt64()
	}
	if !model.PlaybookType.IsNull() && !model.PlaybookType.IsUnknown() {
		request["PlaybookType"] = model.PlaybookType.ValueString()
	}
	if !model.ExecutionStartTime.IsNull() && !model.ExecutionStartTime.IsUnknown() {
		request["PlaybookExecutionStartTime"] = model.ExecutionStartTime.ValueInt64()
	}
	if !model.ExecutionEndTime.IsNull() && !model.ExecutionEndTime.IsUnknown() {
		request["PlaybookExecutionEndTime"] = model.ExecutionEndTime.ValueInt64()
	}
	if !model.Order.IsNull() && !model.Order.IsUnknown() {
		request["Order"] = model.Order.ValueString()
	}
	if !model.OrderField.IsNull() && !model.OrderField.IsUnknown() {
		request["OrderField"] = model.OrderField.ValueString()
	}
	return request
}

func (d *playbooksDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model playbooksDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var nameRegex *regexp.Regexp
	if !model.NameRegex.IsNull() && model.NameRegex.ValueString() != "" {
		compiled, err := regexp.Compile(model.NameRegex.ValueString())
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", playbooksDataSourceTypeName),
				err.Error(),
			)
			return
		}
		nameRegex = compiled
	}
	idFilter := map[string]struct{}{}
	var ids []string
	if !model.Ids.IsNull() && !model.Ids.IsUnknown() {
		resp.Diagnostics.Append(model.Ids.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for _, id := range ids {
			idFilter[id] = struct{}{}
		}
	}
	paramTypeFilter := map[string]struct{}{}
	var paramTypes []string
	if !model.ParamTypes.IsNull() && !model.ParamTypes.IsUnknown() {
		resp.Diagnostics.Append(model.ParamTypes.ElementsAs(ctx, &paramTypes, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for _, paramType := range paramTypes {
			paramTypeFilter[paramType] = struct{}{}
		}
	}

	baseRequest := playbookListBaseRequest(model)
	if len(ids) == 1 {
		baseRequest["PlaybookUuids"] = ids
	}
	if len(paramTypeFilter) > 0 {
		baseRequest["PlaybookParamTypes"] = paramTypes
	}

	items, totalCount, err := NewService(d.Meta()).ListPlaybooks(ctx, baseRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListPlaybooks", playbooksDataSourceTypeName),
			err.Error(),
		)
		return
	}

	names := make([]string, 0, len(items))
	uuids := make([]string, 0, len(items))
	playbooks := make([]playbooksDataSourceItemModel, 0, len(items))
	for _, item := range items {
		uuid, ok := item[playbookUuidName].(string)
		if !ok || uuid == "" {
			continue
		}
		if len(idFilter) > 0 {
			if _, ok := idFilter[uuid]; !ok {
				continue
			}
		}
		name, _ := item[playbookNameName].(string)
		if nameRegex != nil && !nameRegex.MatchString(name) {
			continue
		}
		if len(paramTypeFilter) > 0 {
			paramType, _ := item[playbookParamTypeName].(string)
			if _, ok := paramTypeFilter[paramType]; !ok {
				continue
			}
		}
		names = append(names, name)
		uuids = append(uuids, uuid)
		playbooks = append(playbooks, playbooksDataSourceItemModel{
			PlaybookUuid:          types.StringValue(uuid),
			PlaybookName:          playbookString(item, playbookNameName),
			PlaybookDescription:   playbookString(item, playbookDescriptionName),
			PlaybookType:          playbookString(item, "PlaybookType"),
			PlaybookParamType:     playbookString(item, playbookParamTypeName),
			PlaybookStatus:        playbookInt64(item, playbookStatusName),
			PlaybookExtension:     playbookString(item, "PlaybookExtension"),
			PlaybookInputConfigs:  playbookInputConfigsFromObject(item, nil, false),
			PlaybookOutputConfigs: playbookOutputConfigsFromObject(item, nil, false),
			CreateTime:            playbookInt64String(item, "CreateTime"),
			UpdateTime:            playbookInt64String(item, "UpdateTime"),
		})
	}

	namesList, diags := types.ListValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	idsList, diags := types.ListValueFrom(ctx, types.StringType, uuids)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash([]string{
		model.NameRegex.ValueString(),
		fmt.Sprint(uuids),
	}))
	model.Names = namesList
	model.Ids = idsList
	model.TotalCount = types.Int64Value(totalCount)
	model.Playbooks = playbooks
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
