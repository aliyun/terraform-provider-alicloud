package polardb

import (
	"context"
	"fmt"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

const knowledgeBasesTypeName = "alicloud_polardb_knowledge_bases"

var (
	_ datasource.DataSource              = &knowledgeBasesDataSource{}
	_ datasource.DataSourceWithConfigure = &knowledgeBasesDataSource{}
)

func NewKnowledgeBasesDataSource() datasource.DataSource {
	return &knowledgeBasesDataSource{}
}

type knowledgeBasesDataSource struct {
	fwadapt.DataSourceBase
}

type knowledgeBasesModel struct {
	Keyword          types.String `tfsdk:"keyword"`
	Status           types.String `tfsdk:"status"`
	KnowledgeSpaceId types.String `tfsdk:"knowledge_space_id"`
	Ids              types.List   `tfsdk:"ids"`
	Id               types.String `tfsdk:"id"`
	Bases            types.List   `tfsdk:"bases"`
}

// knowledgeBasesAttrTypes describes one element of the "bases" output list. The
// DescribeKnowledgeBases item contract has no SearchMode or ShardCount, so the output
// object exposes only the fields the list response returns.
var knowledgeBasesAttrTypes = map[string]attr.Type{
	"knowledge_base_id":   types.StringType,
	"name":                types.StringType,
	"description":         types.StringType,
	"knowledge_space_id":  types.StringType,
	"knowledge_base_type": types.StringType,
	"status":              types.StringType,
	"total_docs":          types.Int64Type,
	"total_size_bytes":    types.Int64Type,
	"binding_app_count":   types.Int64Type,
	"creation_time":       types.StringType,
}

func (d *knowledgeBasesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = knowledgeBasesTypeName
}

func (d *knowledgeBasesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the PolarDB Knowledge Bases of the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"keyword": schema.StringAttribute{
				Optional:    true,
				Description: "The keyword used to filter knowledge bases. The DescribeKnowledgeBases contract publishes no matching semantics for this parameter, so no matching behavior is guaranteed here.",
			},
			"status": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf("Activation"),
				},
				Description: "The status of the knowledge bases to query. Only `Activation` is published by the DescribeKnowledgeBases contract.",
			},
			"knowledge_space_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the knowledge space whose knowledge bases are queried.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of knowledge base IDs used to filter the results. When set, only knowledge bases with matching IDs are returned. When omitted, the matched knowledge base IDs are backfilled into the state.",
			},
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source. It is the hash of the matched knowledge base IDs, so it changes whenever the returned result set changes.",
			},
			"bases": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: knowledgeBasesAttrTypes},
				Description: "The list of knowledge bases. Each element contains `knowledge_base_id`, `name`, `description`, `knowledge_space_id`, `knowledge_base_type`, `status`, `total_docs`, `total_size_bytes`, `binding_app_count` and `creation_time`.",
			},
		},
	}
}

func (d *knowledgeBasesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config knowledgeBasesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Keyword, Status and KnowledgeSpaceId are applied by DescribeKnowledgeBases
	// server-side; ids is applied client-side after listing because the API has no
	// knowledge-base-id filter.
	request := map[string]interface{}{}
	if !config.Keyword.IsNull() && !config.Keyword.IsUnknown() && config.Keyword.ValueString() != "" {
		request["Keyword"] = config.Keyword.ValueString()
	}
	if !config.Status.IsNull() && !config.Status.IsUnknown() && config.Status.ValueString() != "" {
		request["Status"] = config.Status.ValueString()
	}
	if !config.KnowledgeSpaceId.IsNull() && !config.KnowledgeSpaceId.IsUnknown() && config.KnowledgeSpaceId.ValueString() != "" {
		request["KnowledgeSpaceId"] = config.KnowledgeSpaceId.ValueString()
	}

	// ids is Optional+Computed: an unset or unknown value is backfilled with the
	// matched IDs, while any configured value (including the known empty list) is a
	// filter. A known empty list therefore matches no knowledge base.
	idsConfigured := !config.Ids.IsNull() && !config.Ids.IsUnknown()
	var wantedIds []string
	if idsConfigured {
		resp.Diagnostics.Append(config.Ids.ElementsAs(ctx, &wantedIds, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	polarDBService := NewService(d.Meta())
	objects, err := polarDBService.ListKnowledgeBases(ctx, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeKnowledgeBases", knowledgeBasesTypeName),
			err.Error(),
		)
		return
	}

	// matchedIds and matchedHashKey are built in listing order after the optional ids
	// filter, so the data source hash changes with any change to the result set.
	matchedIds := make([]string, 0, len(objects))
	match := make(map[string]struct{}, len(wantedIds))
	for _, id := range wantedIds {
		match[id] = struct{}{}
	}

	var objectsValue basetypes.ListValue
	elements := make([]attr.Value, 0, len(objects))
	for _, object := range objects {
		id := knowledgeBaseTrimID(object["KnowledgeBaseId"])
		if id == "" {
			continue
		}
		if idsConfigured {
			if _, ok := match[id]; !ok {
				continue
			}
		}
		matchedIds = append(matchedIds, id)

		elements = append(elements, types.ObjectValueMust(
			knowledgeBasesAttrTypes,
			map[string]attr.Value{
				"knowledge_base_id":   knowledgeBaseString(object["KnowledgeBaseId"]),
				"name":                knowledgeBaseString(object["Name"]),
				"description":         knowledgeBaseString(object["Description"]),
				"knowledge_space_id":  knowledgeBaseString(object["KnowledgeSpaceId"]),
				"knowledge_base_type": knowledgeBaseString(object["KnowledgeBaseType"]),
				"status":              knowledgeBaseString(object["Status"]),
				"total_docs":          knowledgeBaseInt64(object["TotalDocs"]),
				"total_size_bytes":    knowledgeBaseInt64(object["TotalSizeBytes"]),
				"binding_app_count":   knowledgeBaseInt64(object["BindingAppCount"]),
				"creation_time":       knowledgeBaseString(object["CreationTime"]),
			},
		))
	}

	objectsValue = types.ListValueMust(types.ObjectType{AttrTypes: knowledgeBasesAttrTypes}, elements)

	// ids is declared Optional+Computed: it only carries the matched knowledge base ID
	// set when the caller did not configure a filter, so the state never disagrees with
	// a configured value.
	idValues := make([]attr.Value, 0, len(matchedIds))
	for _, id := range matchedIds {
		idValues = append(idValues, types.StringValue(id))
	}
	idsList, diags := types.ListValue(types.StringType, idValues)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := config
	state.Id = types.StringValue(helper.DataResourceIdHash([]string{strings.Join(matchedIds, ",")}))
	if !idsConfigured {
		state.Ids = idsList
	}
	state.Bases = objectsValue

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
