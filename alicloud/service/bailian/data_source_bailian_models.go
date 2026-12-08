package bailian

import (
	"context"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const bailianModelsDataSourceTypeName = "alicloud_bailian_models"

var (
	_ datasource.DataSource              = &bailianModelsDataSource{}
	_ datasource.DataSourceWithConfigure = &bailianModelsDataSource{}
)

func NewBailianModelsDataSource() datasource.DataSource {
	return &bailianModelsDataSource{}
}

type bailianModelsDataSource struct {
	fwadapt.DataSourceBase
}

// bailianModelAttrTypes is the element shape of the models list. A plain list
// attribute with an object element type is used because protocol v5 cannot
// express nested attributes (the canonical fwadapt list-of-objects pattern),
// mirroring data_source_metric_list. The nested inferenceMetadata/modelInfo
// objects are flattened to the most useful top-level fields.
var bailianModelAttrTypes = map[string]attr.Type{
	"model":             types.StringType,
	"name":              types.StringType,
	"description":       types.StringType,
	"provider":          types.StringType,
	"capabilities":      types.ListType{ElemType: types.StringType},
	"features":          types.ListType{ElemType: types.StringType},
	"context_window":    types.Int64Type,
	"max_input_tokens":  types.Int64Type,
	"max_output_tokens": types.Int64Type,
	"published_time":    types.Int64Type,
}

var bailianModelObjectType = types.ObjectType{AttrTypes: bailianModelAttrTypes}

type bailianModelsDataSourceModel struct {
	Id         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	Ids        []string     `tfsdk:"ids"`
	Names      []string     `tfsdk:"names"`
	Models     types.List   `tfsdk:"models"`
	OutputFile types.String `tfsdk:"output_file"`
}

func (d *bailianModelsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = bailianModelsDataSourceTypeName
}

func (d *bailianModelsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides a list of Model Studio (百炼) models available to the current workspace.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source.",
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Description: "A fuzzy model name filter. Only models whose name contains this substring are returned.",
			},
			"ids": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of model ids (the model identifier).",
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of model names.",
			},
			"models": schema.ListAttribute{
				Computed:    true,
				ElementType: bailianModelObjectType,
				Description: "A list of models. Each element contains: model, name, description, provider, capabilities, features, context_window, max_input_tokens, max_output_tokens, published_time.",
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "File name where to save data source results (after running `terraform plan`).",
			},
		},
	}
}

func (d *bailianModelsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model bailianModelsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	items, err := NewService(d.Meta()).ListModels(ctx, model.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListModels", bailianModelsDataSourceTypeName),
			errs.WrapErrorf(err, errs.DataDefaultErrorMsg, bailianModelsDataSourceTypeName, "ListModels", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	logs.AddDebug("ListModels", items)

	ids := make([]string, 0, len(items))
	names := make([]string, 0, len(items))
	values := make([]attr.Value, 0, len(items))
	for i, object := range items {
		// the model identity is validated before it enters the state —
		// fmt.Sprint on a missing key renders "<nil>", which would fabricate a
		// fake id into ids and the data-source id hash. An element without its
		// identity is a response shape anomaly and fails the Read.
		modelId, err := bailianElementIdentity(object, "model")
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping models[%d]", bailianModelsDataSourceTypeName, i),
				errs.WrapErrorf(err, errs.DataDefaultErrorMsg, bailianModelsDataSourceTypeName, "ListModels", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		ids = append(ids, modelId)
		// a missing, null or non-string name is a legal omission (the
		// published schema pins no element field as required), so names keeps
		// the element's position with an empty string and stays parallel to
		// ids; the element's own name attribute maps the omission to null
		// below.
		name, _ := object["name"].(string)
		names = append(names, name)
		modelInfo, _ := object["modelInfo"].(map[string]interface{})
		values = append(values, types.ObjectValueMust(bailianModelAttrTypes, map[string]attr.Value{
			"model":             bailianString(object, "model"),
			"name":              bailianString(object, "name"),
			"description":       bailianString(object, "description"),
			"provider":          bailianString(object, "provider"),
			"capabilities":      bailianStringList(object, "capabilities"),
			"features":          bailianStringList(object, "features"),
			"context_window":    bailianInt64(modelInfo, "contextWindow"),
			"max_input_tokens":  bailianInt64(modelInfo, "maxInputTokens"),
			"max_output_tokens": bailianInt64(modelInfo, "maxOutputTokens"),
			"published_time":    bailianInt64(object, "publishedTime"),
		}))
	}

	list, diags := types.ListValue(bailianModelObjectType, values)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.Models = list
	model.Ids = ids
	model.Names = names
	model.Id = types.StringValue(helper.DataResourceIdHash(ids))

	if output := model.OutputFile.ValueString(); output != "" {
		if err := helper.WriteToFile(output, items); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Writing %s: output file", bailianModelsDataSourceTypeName),
				err.Error(),
			)
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// ListModels enumerates the available Model Studio models. name is a fuzzy
// filter; model is an exact match. Pagination is nextToken-based. It lives in
// this file beside the data source that reads it — the package declares data
// sources only, so this is the sole consumer and the co-location keeps the
// call and its reader reviewable together. The read is an idempotent list
// call, so it uses helper.RetryWithPolicy with DefaultReadPolicy and
// RoaGetNoRetry (SDK auto-retry off): RetryWithPolicy is the single owner of
// retry decisions.
func (s *Service) ListModels(ctx context.Context, name string) ([]map[string]interface{}, error) {
	client := s.client
	action := "/modelstudio/models"
	out := make([]map[string]interface{}, 0)
	nextToken := ""
	served := make(map[string]struct{})
	for {
		// ctx is checked before every page so a canceled or expired context
		// stops the paging immediately, instead of relying on the per-page
		// transport to notice.
		if err := ctx.Err(); err != nil {
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, name, "ListModels", errs.AlibabaCloudSdkGoERROR)
		}
		query := bailianQuery("name", name, "maxResults", "100", "nextToken", nextToken)
		response, err := helper.RetryWithPolicy(ctx, 5*time.Minute, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return client.RoaGetNoRetry(bailianProduct, bailianVersion, action, query, nil, nil)
		})
		logs.AddDebug("ListModels", response, query)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, name, "ListModels", errs.AlibabaCloudSdkGoERROR)
		}
		// shape-validated extraction: the ListModels 200 schema declares
		// no required field, and the ListWorkspaces API in the same product
		// answers an empty result by omitting its container key entirely
		// (probed 2026-11-26),
		// so an absent "models" key cannot be an unconditional error — a name
		// filter with no match would misreport a user-visible error instead
		// of an empty result. The envelope is validated against the documented
		// response keys (ListModels responseDemo: requestId, httpStatusCode,
		// errorMessage, code, success, models, maxResults, nextToken,
		// totalCount) so a renamed or nested container still errors rather
		// than silently reading as empty.
		items, shapeErr := bailianOptionalListField(response, "models",
			"code", "success", "requestId", "httpStatusCode", "errorMessage",
			"maxResults", "nextToken", "totalCount", "models")
		if shapeErr != nil {
			return nil, errs.WrapErrorf(shapeErr, errs.DefaultErrorMsg, name, "ListModels", errs.AlibabaCloudSdkGoERROR)
		}
		out = append(out, items...)
		// a repeated or cycling nextToken is a paging anomaly that would
		// request forever; it errors instead of continuing, so the partial
		// result is never returned as complete. The empty-token terminal page
		// is the normal stop.
		token, tokenErr := bailianNextPageToken(served, "ListModels", response)
		if tokenErr != nil {
			return nil, errs.WrapErrorf(tokenErr, errs.DefaultErrorMsg, name, "ListModels", errs.AlibabaCloudSdkGoERROR)
		}
		if token == "" {
			break
		}
		nextToken = token
	}
	return out, nil
}
