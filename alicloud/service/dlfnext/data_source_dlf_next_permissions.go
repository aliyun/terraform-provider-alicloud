package dlfnext

import (
	"context"
	"sort"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const permissionsDataSourceTypeName = "alicloud_dlf_next_permissions"

var (
	_ datasource.DataSource              = &permissionsDataSource{}
	_ datasource.DataSourceWithConfigure = &permissionsDataSource{}
)

func NewPermissionsDataSource() datasource.DataSource {
	return &permissionsDataSource{}
}

type permissionsDataSource struct {
	fwadapt.DataSourceBase
	lister func(ctx context.Context, catalogId string, resourceType string, pageToken string, maxResults int, timeout time.Duration) ([]interface{}, string, error)
}

type permissionsDataSourceModel struct {
	Id           types.String `tfsdk:"id"`
	CatalogId    types.String `tfsdk:"catalog_id"`
	ResourceType types.String `tfsdk:"resource_type"`
	Principal    types.String `tfsdk:"principal"`
	Access       types.String `tfsdk:"access"`
	Database     types.String `tfsdk:"database"`
	Table        types.String `tfsdk:"table"`
	Function     types.String `tfsdk:"function"`
	View         types.String `tfsdk:"view"`
	Ids          types.List   `tfsdk:"ids"`
	OutputFile   types.String `tfsdk:"output_file"`
	Permissions  types.List   `tfsdk:"permissions"`
}

type permissionsItemModel struct {
	Id                  types.String `tfsdk:"id"`
	CatalogId           types.String `tfsdk:"catalog_id"`
	Principal           types.String `tfsdk:"principal"`
	ResourceType        types.String `tfsdk:"resource_type"`
	Access              types.String `tfsdk:"access"`
	Database            types.String `tfsdk:"database"`
	Table               types.String `tfsdk:"table"`
	Function            types.String `tfsdk:"function"`
	View                types.String `tfsdk:"view"`
	ExpireTime          types.String `tfsdk:"expire_time"`
	ColumnNames         types.List   `tfsdk:"column_names"`
	ExcludedColumnNames types.List   `tfsdk:"excluded_column_names"`
	RowFilterExpression types.String `tfsdk:"row_filter_expression"`
	RowFilterPredicate  types.String `tfsdk:"row_filter_predicate"`
	ColumnMasking       types.Map    `tfsdk:"column_masking"`
}

// permissionItem is the plain (non-terraform) projection used by the
// filtering, sorting and output-file helpers; keeping it framework-free makes
// the discrimination logic unit-testable without a provider server.
type permissionItem struct {
	Id                  string                               `json:"id"`
	CatalogId           string                               `json:"catalog_id"`
	Principal           string                               `json:"principal"`
	ResourceType        string                               `json:"resource_type"`
	Access              string                               `json:"access"`
	Database            string                               `json:"database"`
	Table               string                               `json:"table"`
	Function            string                               `json:"function"`
	View                string                               `json:"view"`
	ExpireTime          string                               `json:"expire_time"`
	ColumnNames         []string                             `json:"column_names"`
	ExcludedColumnNames []string                             `json:"excluded_column_names"`
	RowFilterExpression string                               `json:"row_filter_expression"`
	RowFilterPredicate  string                               `json:"row_filter_predicate"`
	ColumnMasking       map[string]permissionMaskingItemJSON `json:"column_masking"`
}

type permissionMaskingItemJSON struct {
	Expression string `json:"expression"`
	Transform  string `json:"transform"`
}

func (d *permissionsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = permissionsDataSourceTypeName
}

func (d *permissionsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of DLF Next Permissions of one catalog.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true},
			"catalog_id": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				Description: "The ID of the catalog (`clg-...`) whose permissions are listed.",
			},
			"resource_type": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.OneOf("CATALOG", "DATABASE", "TABLE", "FUNCTION", "VIEW"),
				},
				Description: "The resource type to list. ListPermissions requires this filter server-side. Valid values: `CATALOG`, `DATABASE`, `TABLE`, `FUNCTION`, `VIEW`.",
			},
			"principal": schema.StringAttribute{
				Optional:    true,
				Description: "A principal to filter the results by exact match, e.g. `acs:ram::<account-id>:user/<user-name>`. An empty value does not filter on the principal.",
			},
			"access": schema.StringAttribute{
				Optional:    true,
				Description: "An access to filter the results by exact match. An empty value does not filter on the access.",
			},
			"database": schema.StringAttribute{
				Optional:    true,
				Description: "A database to filter the results by exact match. An empty value does not filter on the database.",
			},
			"table": schema.StringAttribute{
				Optional:    true,
				Description: "A table to filter the results by exact match. An empty value does not filter on the table.",
			},
			"function": schema.StringAttribute{
				Optional:    true,
				Description: "A function to filter the results by exact match. An empty value does not filter on the function.",
			},
			"view": schema.StringAttribute{
				Optional:    true,
				Description: "A view to filter the results by exact match. An empty value does not filter on the view.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of permission IDs (`catalog_id|principal|resource_type|database|table|function|view|access`) to filter; the matched IDs are also returned here.",
			},
			"output_file": schema.StringAttribute{
				Optional: true,
			},
			// Nested attributes mirror the resource-side column_masking shape:
			// every rule field is individually optional there, so the same
			// rule that validates on grant must read back the same way.
			"permissions": schema.ListNestedAttribute{
				Computed: true,
				NestedAttributeObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":                    schema.StringAttribute{Computed: true, Description: "The permission identity."},
						"catalog_id":            schema.StringAttribute{Computed: true, Description: "The ID of the catalog the permission is granted on."},
						"principal":             schema.StringAttribute{Computed: true, Description: "The principal the permission is granted to."},
						"resource_type":         schema.StringAttribute{Computed: true, Description: "The type of the resource the permission applies to."},
						"access":                schema.StringAttribute{Computed: true, Description: "The access level granted."},
						"database":              schema.StringAttribute{Computed: true, Description: "The database the permission applies to."},
						"table":                 schema.StringAttribute{Computed: true, Description: "The table the permission applies to."},
						"function":              schema.StringAttribute{Computed: true, Description: "The function the permission applies to."},
						"view":                  schema.StringAttribute{Computed: true, Description: "The view the permission applies to."},
						"expire_time":           schema.StringAttribute{Computed: true, Description: "The time the permission expires."},
						"column_names":          schema.ListAttribute{Computed: true, ElementType: types.StringType, Description: "The columns the TABLE-level permission applies to."},
						"excluded_column_names": schema.ListAttribute{Computed: true, ElementType: types.StringType, Description: "The columns excluded from the TABLE-level permission."},
						"row_filter_expression": schema.StringAttribute{Computed: true, Description: "The row filter expression for TABLE-level permissions."},
						"row_filter_predicate":  schema.StringAttribute{Computed: true, Description: "The row filter predicate for TABLE-level permissions."},
						"column_masking": schema.MapNestedAttribute{
							Computed: true,
							NestedAttributeObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"expression": schema.StringAttribute{Computed: true, Description: "The masking expression of the column rule."},
									"transform":  schema.StringAttribute{Computed: true, Description: "The built-in masking transform of the column rule."},
								},
							},
							Description: "The column masking rules keyed by column name.",
						},
					},
				},
				Description: "The matched permissions.",
			},
		},
	}
}

func (d *permissionsDataSource) listPermissionsPage(ctx context.Context, catalogId string, resourceType string, pageToken string, maxResults int, timeout time.Duration) ([]interface{}, string, error) {
	if d.lister != nil {
		return d.lister(ctx, catalogId, resourceType, pageToken, maxResults, timeout)
	}
	service := newPermissionService(d.Meta())
	return service.ListPermissionsWithTimeout(ctx, catalogId, resourceType, pageToken, maxResults, timeout)
}

func (d *permissionsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model permissionsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	catalogId := model.CatalogId.ValueString()
	resourceType := model.ResourceType.ValueString()
	deadline := time.Now().Add(permissionTimeout)
	objects, err := listAllPermissions(ctx, func(filterResourceType, token string, max int) ([]interface{}, string, error) {
		return d.listPermissionsPage(ctx, catalogId, filterResourceType, token, max, permRemainingUntil(deadline))
	}, resourceType)
	if err != nil {
		resp.Diagnostics.AddError("Listing "+permissionsDataSourceTypeName, errs.WrapError(err).Error())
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

	filter := permissionListFilter{
		principal: dataSourceString(model.Principal),
		access:    dataSourceString(model.Access),
		database:  dataSourceString(model.Database),
		table:     dataSourceString(model.Table),
		function:  dataSourceString(model.Function),
		view:      dataSourceString(model.View),
	}
	matchedIds, items := filterPermissions(catalogId, objects, filter, idSet)
	sort.Strings(matchedIds)
	items = sortPermissionItems(items)

	idsList, diags := types.ListValueFrom(ctx, types.StringType, matchedIds)
	resp.Diagnostics.Append(diags...)

	itemModels := make([]permissionsItemModel, len(items))
	for i, item := range items {
		itemModels[i], diags = permissionItemModelFromItem(ctx, item)
		resp.Diagnostics.Append(diags...)
	}
	permissionsList, diags := types.ListValueFrom(ctx, permissionItemObjectType(), itemModels)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(permissionsID(matchedIds))
	model.Ids = idsList
	model.Permissions = permissionsList

	if !model.OutputFile.IsNull() && !model.OutputFile.IsUnknown() && model.OutputFile.ValueString() != "" {
		if writeErr := writePermissionsOutput(model.OutputFile.ValueString(), items); writeErr != nil {
			resp.Diagnostics.AddError("Writing output_file", writeErr.Error())
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func dataSourceString(v types.String) string {
	if v.IsNull() || v.IsUnknown() {
		return ""
	}
	return v.ValueString()
}

// permissionListFilter holds the client-side exact-match filters; an empty
// field means "no filter on that field".
type permissionListFilter struct {
	principal string
	access    string
	database  string
	table     string
	function  string
	view      string
}

// filterPermissions projects the raw objects and applies the identity filters
// and the ids filter. A nil/empty ids set means no id filter.
func filterPermissions(catalogId string, objects []interface{}, filter permissionListFilter, idSet map[string]bool) ([]string, []permissionItem) {
	ids := make([]string, 0, len(objects))
	items := make([]permissionItem, 0, len(objects))
	for _, raw := range objects {
		object, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		item := permissionItemFromObject(catalogId, object)
		if item.Principal == "" || item.ResourceType == "" || item.Access == "" {
			continue
		}
		if filter.principal != "" && item.Principal != filter.principal {
			continue
		}
		if filter.access != "" && item.Access != filter.access {
			continue
		}
		if filter.database != "" && item.Database != filter.database {
			continue
		}
		if filter.table != "" && item.Table != filter.table {
			continue
		}
		if filter.function != "" && item.Function != filter.function {
			continue
		}
		if filter.view != "" && item.View != filter.view {
			continue
		}
		if len(idSet) > 0 && !idSet[item.Id] {
			continue
		}
		ids = append(ids, item.Id)
		items = append(items, item)
	}
	return ids, items
}

func permissionItemFromObject(catalogId string, object map[string]interface{}) permissionItem {
	identity := permissionIdentity{
		catalogId:    catalogId,
		principal:    permissionStringValue(object["principal"]),
		resourceType: permissionStringValue(object["resourceType"]),
		database:     permissionStringValue(object["database"]),
		table:        permissionStringValue(object["table"]),
		function:     permissionStringValue(object["function"]),
		view:         permissionStringValue(object["view"]),
		access:       permissionStringValue(object["access"]),
	}
	content := permissionContentFromObject(object)
	masking := map[string]permissionMaskingItemJSON{}
	for column, rule := range content.columnMasking {
		masking[column] = permissionMaskingItemJSON{Expression: rule.expression, Transform: rule.transform}
	}
	return permissionItem{
		Id:                  identity.objectId(),
		CatalogId:           catalogId,
		Principal:           identity.principal,
		ResourceType:        identity.resourceType,
		Access:              identity.access,
		Database:            identity.database,
		Table:               identity.table,
		Function:            identity.function,
		View:                identity.view,
		ExpireTime:          content.expireTime,
		ColumnNames:         content.columnNames,
		ExcludedColumnNames: content.excludedColumnNames,
		RowFilterExpression: content.rowFilterExpression,
		RowFilterPredicate:  content.rowFilterPredicate,
		ColumnMasking:       masking,
	}
}

// sortPermissionItems returns a copy sorted by id so the list is stable.
func sortPermissionItems(items []permissionItem) []permissionItem {
	sorted := make([]permissionItem, len(items))
	copy(sorted, items)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Id < sorted[j].Id })
	return sorted
}

// permissionsID returns a stable id from the sorted matched permission ids.
func permissionsID(ids []string) string {
	sorted := make([]string, len(ids))
	copy(sorted, ids)
	sort.Strings(sorted)
	return helper.DataResourceIdHash(sorted)
}

// writePermissionsOutput writes the matched permissions to output_file.
func writePermissionsOutput(path string, items []permissionItem) error {
	return helper.WriteToFile(path, items)
}

func permissionItemModelFromItem(ctx context.Context, item permissionItem) (permissionsItemModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	model := permissionsItemModel{
		Id:                  types.StringValue(item.Id),
		CatalogId:           permissionStringOrNull(item.CatalogId),
		Principal:           permissionStringOrNull(item.Principal),
		ResourceType:        permissionStringOrNull(item.ResourceType),
		Access:              permissionStringOrNull(item.Access),
		Database:            permissionStringOrNull(item.Database),
		Table:               permissionStringOrNull(item.Table),
		Function:            permissionStringOrNull(item.Function),
		View:                permissionStringOrNull(item.View),
		ExpireTime:          permissionStringOrNull(item.ExpireTime),
		RowFilterExpression: permissionStringOrNull(item.RowFilterExpression),
		RowFilterPredicate:  permissionStringOrNull(item.RowFilterPredicate),
	}
	columnNames, columnDiags := frameworkPermissionStringList(ctx, item.ColumnNames)
	diags.Append(columnDiags...)
	model.ColumnNames = columnNames
	excludedColumnNames, excludedDiags := frameworkPermissionStringList(ctx, item.ExcludedColumnNames)
	diags.Append(excludedDiags...)
	model.ExcludedColumnNames = excludedColumnNames
	plainMasking := map[string]map[string]string{}
	for column, rule := range item.ColumnMasking {
		plainMasking[column] = map[string]string{
			"expression": rule.Expression,
			"transform":  rule.Transform,
		}
	}
	maskingMap, maskingDiags := types.MapValueFrom(ctx, permissionMaskingObjectType(), plainMasking)
	diags.Append(maskingDiags...)
	model.ColumnMasking = maskingMap
	return model, diags
}

func permissionItemObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"id":                    types.StringType,
		"catalog_id":            types.StringType,
		"principal":             types.StringType,
		"resource_type":         types.StringType,
		"access":                types.StringType,
		"database":              types.StringType,
		"table":                 types.StringType,
		"function":              types.StringType,
		"view":                  types.StringType,
		"expire_time":           types.StringType,
		"column_names":          types.ListType{ElemType: types.StringType},
		"excluded_column_names": types.ListType{ElemType: types.StringType},
		"row_filter_expression": types.StringType,
		"row_filter_predicate":  types.StringType,
		"column_masking":        types.MapType{ElemType: permissionMaskingObjectType()},
	}}
}
