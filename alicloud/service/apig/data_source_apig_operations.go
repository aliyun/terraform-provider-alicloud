package apig

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const operationsDataSourceTypeName = "alicloud_apig_operations"

const operationsDataSourceTimeout = 5 * time.Minute

var (
	_ datasource.DataSource              = &operationsDataSource{}
	_ datasource.DataSourceWithConfigure = &operationsDataSource{}
)

func NewOperationsDataSource() datasource.DataSource {
	return &operationsDataSource{}
}

type operationsDataSource struct {
	fwadapt.DataSourceBase
}

type operationsDataSourceModel struct {
	Id         types.String           `tfsdk:"id"`
	HttpApiId  types.String           `tfsdk:"http_api_id"`
	Method     types.String           `tfsdk:"method"`
	Name       types.String           `tfsdk:"name"`
	NameLike   types.String           `tfsdk:"name_like"`
	PathLike   types.String           `tfsdk:"path_like"`
	Ids        types.List             `tfsdk:"ids"`
	Operations []operationObjectModel `tfsdk:"operations"`
}

type operationObjectModel struct {
	Id            types.String `tfsdk:"id"`
	HttpApiId     types.String `tfsdk:"http_api_id"`
	OperationId   types.String `tfsdk:"operation_id"`
	OperationName types.String `tfsdk:"operation_name"`
	Method        types.String `tfsdk:"method"`
	Path          types.String `tfsdk:"path"`
	Description   types.String `tfsdk:"description"`
	CreateTime    types.Int64  `tfsdk:"create_time"`
}

var operationObjectAttrTypes = map[string]attr.Type{
	"id":             types.StringType,
	"http_api_id":    types.StringType,
	"operation_id":   types.StringType,
	"operation_name": types.StringType,
	"method":         types.StringType,
	"path":           types.StringType,
	"description":    types.StringType,
	"create_time":    types.Int64Type,
}

func (d *operationsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = operationsDataSourceTypeName
}

func (d *operationsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of operations of an APIG HTTP API (HttpApiOperation).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the filters and the returned operation IDs.",
			},
			"http_api_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the HTTP API whose operations are listed.",
			},
			"method": schema.StringAttribute{
				Optional:    true,
				Description: "Filter results by HTTP method, for example `GET`. Valid values: `GET`, `POST`, `PUT`, `DELETE`, `HEAD`, `OPTIONS`, `PATCH`, `TRACE` and `CONNECT`.",
				Validators: []validator.String{
					stringvalidator.OneOf(operationHTTPMethods...),
				},
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Description: "Filter results by operation name, sent to the server as the `name` filter.",
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"name_like": schema.StringAttribute{
				Optional:    true,
				Description: "Filter results by operation name prefix, sent to the server as the `nameLike` filter.",
			},
			"path_like": schema.StringAttribute{
				Optional:    true,
				Description: "Filter results by operation path prefix, sent to the server as the `pathLike` filter.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of operation IDs in the format `<http_api_id>:<operation_id>` to keep. When omitted, the IDs of every matching operation are returned; when set, the result is intersected with the listed IDs.",
			},
			"operations": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: operationObjectAttrTypes},
				Description: "A list of operations that match the configured filters.",
			},
		},
	}
}

func (d *operationsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state operationsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if state.HttpApiId.IsNull() || state.HttpApiId.IsUnknown() || state.HttpApiId.ValueString() == "" {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s", operationsDataSourceTypeName), "http_api_id is required.")
		return
	}
	httpApiId := state.HttpApiId.ValueString()

	if !state.Name.IsNull() && !state.Name.IsUnknown() && state.Name.ValueString() == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", operationsDataSourceTypeName),
			"name must not be empty when set; omit name to disable the exact-name filter.",
		)
		return
	}
	methodFilter := operationFilterValue(state.Method)
	nameFilter := operationFilterValue(state.Name)
	nameLikeFilter := operationFilterValue(state.NameLike)
	pathLikeFilter := operationFilterValue(state.PathLike)

	filters := operationListFilters{
		httpApiId: httpApiId,
		method:    methodFilter,
		name:      nameFilter,
		nameLike:  nameLikeFilter,
		pathLike:  pathLikeFilter,
	}
	if !state.Ids.IsNull() && !state.Ids.IsUnknown() {
		filters.ids = make(map[string]bool)
		for _, element := range state.Ids.Elements() {
			if v, ok := element.(types.String); ok && !v.IsNull() && !v.IsUnknown() {
				filters.ids[v.ValueString()] = true
			}
		}
	}

	query := map[string]*string{}
	if methodFilter != "" {
		query["method"] = helper.StringPointer(methodFilter)
	}
	if nameFilter != "" {
		query["name"] = helper.StringPointer(nameFilter)
	}
	if nameLikeFilter != "" {
		query["nameLike"] = helper.StringPointer(nameLikeFilter)
	}
	if pathLikeFilter != "" {
		query["pathLike"] = helper.StringPointer(pathLikeFilter)
	}

	action := fmt.Sprintf("/v1/http-apis/%s/operations", url.PathEscape(httpApiId))
	fetch := func(pageQuery map[string]*string) (map[string]interface{}, error) {
		return d.Meta().RoaGetNoRetry("APIG", "2024-03-27", action, pageQuery, nil, nil)
	}
	objects, err := operationListItems(ctx, fetch, query, filters)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListHttpApiOperations", operationsDataSourceTypeName),
			errs.WrapErrorf(err, "Reading %s: calling ListHttpApiOperations", operationsDataSourceTypeName).Error(),
		)
		return
	}

	operations := make([]operationObjectModel, 0, len(objects))
	ids := make([]string, 0, len(objects))
	for _, object := range objects {
		operationId := operationRawString(object, "operationId")
		ids = append(ids, httpApiId+":"+operationId)
		operations = append(operations, operationObjectModel{
			Id:            types.StringValue(httpApiId + ":" + operationId),
			HttpApiId:     types.StringValue(httpApiId),
			OperationId:   operationString(operationId),
			OperationName: operationString(operationRawString(object, "name")),
			Method:        operationString(operationRawString(object, "method")),
			Path:          operationString(operationRawString(object, "path")),
			Description:   operationString(operationRawString(object, "description")),
			CreateTime:    operationInt64OrNull(object["createTimestamp"]),
		})
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	sortedIds := append([]string(nil), ids...)
	sort.Strings(sortedIds)
	idPayload, err := json.Marshal(struct {
		HttpApiId string   `json:"http_api_id"`
		Method    string   `json:"method"`
		Name      string   `json:"name"`
		NameLike  string   `json:"name_like"`
		PathLike  string   `json:"path_like"`
		Ids       []string `json:"ids"`
	}{httpApiId, methodFilter, nameFilter, nameLikeFilter, pathLikeFilter, sortedIds})
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: computing the data source id", operationsDataSourceTypeName), err.Error())
		return
	}
	state.Id = types.StringValue(helper.DataResourceIdHash([]string{string(idPayload)}))
	state.Ids = idsList
	state.Operations = operations
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// operationListFilters carries the normalized filters of a data source read.
// `ids` uses the composite `<http_api_id>:<operation_id>` form shared with the
// data source output and alicloud_apig_routes.
type operationListFilters struct {
	httpApiId string
	method    string
	name      string
	nameLike  string
	pathLike  string
	ids       map[string]bool
}

// operationItemMatches reports whether one ListHttpApiOperations item passes
// every configured filter, including the client-side checks that keep a
// server-side filter omission from widening the result.
func operationItemMatches(item map[string]interface{}, filters operationListFilters) bool {
	operationId := operationRawString(item, "operationId")
	if filters.ids != nil && !filters.ids[filters.httpApiId+":"+operationId] {
		return false
	}
	if filters.method != "" && operationRawString(item, "method") != filters.method {
		return false
	}
	if filters.name != "" && operationRawString(item, "name") != filters.name {
		return false
	}
	if filters.nameLike != "" && !strings.HasPrefix(operationRawString(item, "name"), filters.nameLike) {
		return false
	}
	if filters.pathLike != "" && !strings.HasPrefix(operationRawString(item, "path"), filters.pathLike) {
		return false
	}
	return true
}

// operationListFetch fetches one ListHttpApiOperations page for the given
// query. Keeping it a function type lets the unit tests inject pages without
// declaring a client method that shadows AliyunClient.RoaGetNoRetry for the
// repository-wide AccTest impact analyzer.
type operationListFetch func(query map[string]*string) (map[string]interface{}, error)

// operationListItems walks ListHttpApiOperations pages until the deduplicated
// operation IDs cover totalSize or a truly empty page is returned. Progress is
// measured by unique operation IDs, so duplicate entries repeated across pages
// never make the walk stop before later pages are read. Items that pass the
// filters are kept once per unique operation ID.
func operationListItems(ctx context.Context, fetch operationListFetch, query map[string]*string, filters operationListFilters) ([]map[string]interface{}, error) {
	opCtx, cancel := context.WithTimeout(ctx, operationsDataSourceTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	query["pageSize"] = helper.StringPointer(strconv.Itoa(helper.PageSizeLarge))

	var objects []map[string]interface{}
	seen := make(map[string]bool)
	for page := 1; ; page++ {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		query["pageNumber"] = helper.StringPointer(strconv.Itoa(page))
		response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			resp, fetchErr := fetch(query)
			if fetchErr != nil {
				return resp, fetchErr
			}
			if respErr := operationResponseError(resp); respErr != nil {
				return resp, respErr
			}
			return resp, nil
		})
		if err != nil {
			return nil, err
		}

		data, _ := response["data"].(map[string]interface{})
		if data == nil {
			return nil, fmt.Errorf("the ListHttpApiOperations response carried no data object: %v", response)
		}
		rawItems, exists := data["items"]
		if !exists || rawItems == nil {
			return nil, fmt.Errorf("the ListHttpApiOperations response carried no items array: %v", data)
		}
		items, ok := rawItems.([]interface{})
		if !ok {
			return nil, fmt.Errorf("the ListHttpApiOperations response carried a non-array items field: %v", rawItems)
		}
		for _, raw := range items {
			item, ok := raw.(map[string]interface{})
			if !ok || item == nil {
				continue
			}
			operationId := operationRawString(item, "operationId")
			if operationId == "" || seen[operationId] {
				continue
			}
			seen[operationId] = true
			if !operationItemMatches(item, filters) {
				continue
			}
			objects = append(objects, item)
		}

		if len(items) == 0 {
			break
		}
		totalSize, hasTotal := operationInt64(data["totalSize"])
		if hasTotal && len(seen) >= int(totalSize) {
			break
		}
		// The server may cap the page size below the requested value and
		// report its own pageSize; only treat a short page as the end when
		// totalSize is absent or already covered.
		effectivePageSize := helper.PageSizeLarge
		if serverPageSize, ok := operationInt64(data["pageSize"]); ok && serverPageSize > 0 && int(serverPageSize) < effectivePageSize {
			effectivePageSize = int(serverPageSize)
		}
		if !hasTotal && len(items) < effectivePageSize {
			break
		}
	}
	return objects, nil
}

// operationFilterValue renders an optional string filter; an unset, unknown or
// empty value matches everything and is skipped.
func operationFilterValue(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}
