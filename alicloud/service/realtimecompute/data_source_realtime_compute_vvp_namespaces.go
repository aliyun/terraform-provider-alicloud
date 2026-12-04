// Framework data source for alicloud_realtime_compute_vvp_namespaces.
// Object-valued attributes use list of object types to stay compatible with Terraform Plugin Protocol 5.
package realtimecompute

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper/wire"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const vvpNamespacesTypeName = "alicloud_realtime_compute_vvp_namespaces"

// vvpNamespacesReadTimeout bounds the whole page walk of one data source read, not one request: a
// misbehaving collection that keeps reporting another page cannot stretch one read across one
// deadline per page. The resource read walks the same collection within timeouts (default 1m per
// refresh); a data source read walks all pages at once, so it gets a wider fixed budget.
const vvpNamespacesReadTimeout = 5 * time.Minute

var (
	_ datasource.DataSource              = &vvpNamespacesDataSource{}
	_ datasource.DataSourceWithConfigure = &vvpNamespacesDataSource{}
)

func NewVvpNamespacesDataSource() datasource.DataSource {
	return &vvpNamespacesDataSource{}
}

type vvpNamespacesDataSource struct {
	fwadapt.DataSourceBase
}

type vvpNamespacesModel struct {
	Id         types.String `tfsdk:"id"`
	InstanceId types.String `tfsdk:"instance_id"`
	NameRegex  types.String `tfsdk:"name_regex"`
	Names      types.List   `tfsdk:"names"`
	Namespaces types.List   `tfsdk:"namespaces"`
}

// vvpNamespacesAttrTypes is the object type of one namespaces element. It mirrors the computed
// attributes of alicloud_realtime_compute_vvp_namespace, so a namespace read through the data
// source and one read through the resource carry the same fields.
var vvpNamespacesResourceSpecObjType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"cpu":       types.Int64Type,
	"memory_gb": types.Int64Type,
}}

var vvpNamespacesResourceUsedObjType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"cpu":       types.Float64Type,
	"cu":        types.Float64Type,
	"memory_gb": types.Float64Type,
}}

var vvpNamespacesAttrTypes = map[string]attr.Type{
	"instance_id":              types.StringType,
	"namespace":                types.StringType,
	"status":                   types.StringType,
	"ha":                       types.BoolType,
	"gmt_create":               types.Int64Type,
	"gmt_modified":             types.Int64Type,
	"resource_spec":            types.ListType{ElemType: vvpNamespacesResourceSpecObjType},
	"guaranteed_resource_spec": types.ListType{ElemType: vvpNamespacesResourceSpecObjType},
	"elastic_resource_spec":    types.ListType{ElemType: vvpNamespacesResourceSpecObjType},
	"resource_used":            types.ListType{ElemType: vvpNamespacesResourceUsedObjType},
	"tags":                     types.MapType{ElemType: types.StringType},
}

// vvpNamespacesNameRegexValidator rejects a name_regex that cannot compile, so the mismatch
// surfaces at plan time and no request is sent.
type vvpNamespacesNameRegexValidator struct{}

func (vvpNamespacesNameRegexValidator) Description(context.Context) string {
	return "The value must be a valid regular expression."
}

func (v vvpNamespacesNameRegexValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (vvpNamespacesNameRegexValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, err := regexp.Compile(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Name Regex", err.Error())
	}
}

func (d *vvpNamespacesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = vvpNamespacesTypeName
}

func (d *vvpNamespacesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of namespaces of a Realtime Compute workspace.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from `instance_id` and the filters so that it stays stable across refreshes.",
			},
			"instance_id": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					vvpNamespaceIdentityValidator{},
				},
				Description: "The ID of the Realtime Compute workspace (vvp instance) that owns the namespaces. Leading or trailing whitespace is rejected and is not silently trimmed.",
			},
			"name_regex": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					vvpNamespacesNameRegexValidator{},
				},
				Description: "A regex string to filter results by namespace name. The filter is applied on the provider side after all pages are read, so the result is complete regardless of how many namespaces the workspace holds.",
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of namespace names that match the configured filters.",
			},
			"namespaces": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: vvpNamespacesAttrTypes},
				Description: "A list of namespaces that match the configured filters. Each element carries the fields DescribeNamespaces reports for one namespace; the fields and their meanings are the same as the computed attributes of alicloud_realtime_compute_vvp_namespace.",
			},
		},
	}
}

func (d *vvpNamespacesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model vvpNamespacesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId := model.InstanceId.ValueString()
	if strings.TrimSpace(instanceId) != instanceId || instanceId == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("instance_id"),
			fmt.Sprintf("Reading %s: invalid instance_id", vvpNamespacesTypeName),
			"instance_id must be a non-empty string without leading or trailing whitespace.",
		)
		return
	}

	if model.NameRegex.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("name_regex"),
			fmt.Sprintf("Reading %s: name_regex is not known yet", vvpNamespacesTypeName),
			"name_regex must be known before namespaces can be read; no DescribeNamespaces request was sent. Apply the configuration that defines name_regex and read the data source again.",
		)
		return
	}

	var nameRegex *regexp.Regexp
	if v := model.NameRegex.ValueString(); !model.NameRegex.IsNull() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			// Plan time already rejects an invalid expression through the schema validator; this
			// guard keeps the apply path honest when the plan carried an unknown value.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", vvpNamespacesTypeName),
				err.Error(),
			)
			return
		}
		nameRegex = compiled
	}

	rows, err := d.listNamespaces(ctx, instanceId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeNamespaces", vvpNamespacesTypeName),
			err.Error(),
		)
		return
	}

	names := make([]string, 0, len(rows))
	elements := make([]attr.Value, 0, len(rows))
	for _, row := range rows {
		if nameRegex != nil && !nameRegex.MatchString(row.namespace) {
			continue
		}
		names = append(names, row.namespace)
		elements = append(elements, row.object)
	}

	namesList, diags := types.ListValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	namespacesList, diags := types.ListValue(types.ObjectType{AttrTypes: vvpNamespacesAttrTypes}, elements)
	if diags.HasError() {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: building the namespaces list", vvpNamespacesTypeName),
			fmt.Sprintf("building the namespaces list: %v", diags),
		)
		return
	}
	resp.Diagnostics.Append(diags...)

	model.Id = types.StringValue(helper.DataResourceIdHash([]string{
		instanceId,
		model.NameRegex.ValueString(),
	}))
	model.Names = namesList
	model.Namespaces = namespacesList
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// vvpNamespaceRow is one decoded DescribeNamespaces row: the namespace name and the framework
// object that carries the row's fields.
type vvpNamespaceRow struct {
	namespace string
	object    attr.Value
}

// listNamespaces walks every DescribeNamespaces page of one workspace. The walk reuses the
// resource read's guards: the echoed PageIndex must match the requested page, the Namespaces
// collection must be a decoded array, rows are scoped to the requested parent, and the walk ends
// only when the page metadata proves the collection was covered completely. A contradictory page
// shape is an error instead of a silently partial result.
func (d *vvpNamespacesDataSource) listNamespaces(ctx context.Context, instanceId string) ([]vvpNamespaceRow, error) {
	client := d.Meta()
	walkCtx, cancelWalk := context.WithTimeout(ctx, vvpNamespacesReadTimeout)
	defer cancelWalk()

	rows := make([]vvpNamespaceRow, 0)
	seenRows := 0
	for page := 1; page <= vvpNamespaceDescribeMaxPages; page++ {
		request := map[string]interface{}{
			"Region":     client.RegionId,
			"InstanceId": instanceId,
			"PageIndex":  page,
			"PageSize":   vvpNamespaceDescribePageSize,
		}
		// Every page spends what is left of the one walk deadline instead of a fresh full budget,
		// mirroring the resource read's walk.
		pageBudget := vvpNamespacesReadTimeout
		if deadline, ok := walkCtx.Deadline(); ok {
			remaining := time.Until(deadline)
			if remaining <= 0 {
				return nil, fmt.Errorf("reading %s: the read timeout of %s elapsed after %d page(s)", vvpNamespacesTypeName, vvpNamespacesReadTimeout, page-1)
			}
			pageBudget = remaining
		}
		response, err := retryRpcGet(walkCtx, client, "foasconsole", "2021-10-28", "DescribeNamespaces", request, pageBudget)
		if err != nil {
			return nil, err
		}
		// The walk advances its own page counter, so a response that echoes a different page (a
		// repeated page 1 or a foreign page) would silently skip a page that was never received.
		if pageErr := vvpNamespaceResponsePage(response, page); pageErr != nil {
			return nil, pageErr
		}
		// Only a decoded collection is evidence of what the workspace holds; an omitted, null or
		// mistyped Namespaces field is an unreadable response, not an empty one.
		pageRows, rowsErr := vvpNamespaceResponseRows(response)
		if rowsErr != nil {
			return nil, rowsErr
		}
		seenRows += len(pageRows)
		// Scope the rows to the requested parent: a same-name namespace under another workspace is a
		// different object and must not appear in this workspace's list. Rows with an absent or null
		// InstanceId stay, because the documented missing-InstanceId limitation only says their parent
		// cannot be disproved (the query is scoped to the requested instance either way).
		for index, row := range pageRows {
			object, ok := row.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("DescribeNamespaces row %d has unexpected type %T", index, row)
			}
			namespace, ok := object["Namespace"]
			if !ok || namespace == nil {
				return nil, fmt.Errorf("DescribeNamespaces row %d has no readable Namespace", index)
			}
			namespaceName, ok := namespace.(string)
			if !ok {
				return nil, fmt.Errorf("DescribeNamespaces row Namespace has unexpected type %T", namespace)
			}
			if namespaceName == "" {
				return nil, fmt.Errorf("DescribeNamespaces row Namespace must be a non-empty string")
			}
			if parent, present := object["InstanceId"]; present && parent != nil {
				parentID, ok := parent.(string)
				if !ok {
					return nil, fmt.Errorf("DescribeNamespaces row InstanceId has unexpected type %T", parent)
				}
				if parentID == "" {
					return nil, fmt.Errorf("DescribeNamespaces row InstanceId must be a non-empty string")
				}
				if parentID != instanceId {
					continue
				}
			}
			decoded, decodeErr := vvpNamespacesRowObject(object, instanceId)
			if decodeErr != nil {
				return nil, fmt.Errorf("decoding DescribeNamespaces row %d: %w", index, decodeErr)
			}
			rows = append(rows, decoded)
		}
		complete, completeErr := vvpNamespaceSearchComplete(response, page, len(pageRows), seenRows)
		if completeErr != nil {
			// An unreadable or contradictory page shape means the collection coverage cannot be
			// proven; returning the accumulated rows would present a partial list as complete.
			return nil, completeErr
		}
		if complete {
			return rows, nil
		}
	}
	return nil, fmt.Errorf("DescribeNamespaces did not prove a complete collection within %d pages", vvpNamespaceDescribeMaxPages)
}

// vvpNamespacesRowObject converts one (already parent-scoped) DescribeNamespaces row into the
// framework object of the namespaces list. The normalization and the field decoders are the ones
// the resource read uses, so both read paths report the same field spellings and strictness; a
// row whose field cannot be read is an error instead of a silently nulled element.
func vvpNamespacesRowObject(object map[string]interface{}, instanceId string) (vvpNamespaceRow, error) {
	normalized := wire.NormalizeResponse(object, vvpNamespaceReadMappings())
	namespaceName := ""
	if raw, present := normalized["Namespace"]; present && raw != nil {
		if text, ok := raw.(string); ok {
			namespaceName = text
		}
	}
	if namespaceName == "" {
		return vvpNamespaceRow{}, fmt.Errorf("the row has no readable Namespace")
	}
	// A row that echoes its own InstanceId keeps it; one without the field belongs to the queried
	// workspace, because DescribeNamespaces was asked for that workspace.
	rowInstanceId := instanceId
	if raw, present := normalized["InstanceId"]; present && raw != nil {
		if text, ok := raw.(string); ok && text != "" {
			rowInstanceId = text
		}
	}
	str := func(key string) (types.String, error) {
		raw, present := normalized[key]
		if !present || raw == nil {
			return types.StringNull(), nil
		}
		if text, ok := raw.(string); ok {
			return types.StringValue(text), nil
		}
		return types.StringNull(), fmt.Errorf("the %s field has unexpected type %T", key, raw)
	}
	boolVal := func(key string) (types.Bool, error) {
		raw, present := normalized[key]
		if !present || raw == nil {
			return types.BoolNull(), nil
		}
		if value, ok := raw.(bool); ok {
			return types.BoolValue(value), nil
		}
		return types.BoolNull(), fmt.Errorf("the %s field has unexpected type %T", key, raw)
	}
	intVal := func(key string) (types.Int64, error) {
		raw, present := normalized[key]
		if !present || raw == nil {
			return types.Int64Null(), nil
		}
		value, err := vvpNamespaceStrictIntValue(raw, key)
		if err != nil {
			return types.Int64Null(), err
		}
		return types.Int64Value(value), nil
	}
	status, err := str("Status")
	if err != nil {
		return vvpNamespaceRow{}, err
	}
	gmtCreate, err := intVal("GmtCreate")
	if err != nil {
		return vvpNamespaceRow{}, err
	}
	gmtModified, err := intVal("GmtModified")
	if err != nil {
		return vvpNamespaceRow{}, err
	}
	ha, err := boolVal("Ha")
	if err != nil {
		return vvpNamespaceRow{}, err
	}
	resourceSpec, err := vvpNamespaceResourceSpecToTypeList(normalized["ResourceSpec"])
	if err != nil {
		return vvpNamespaceRow{}, err
	}
	guaranteedResourceSpec, err := vvpNamespaceOptionalResourceSpecToTypeList(normalized["GuaranteedResourceSpec"])
	if err != nil {
		return vvpNamespaceRow{}, err
	}
	elasticResourceSpec, err := vvpNamespaceOptionalResourceSpecToTypeList(normalized["ElasticResourceSpec"])
	if err != nil {
		return vvpNamespaceRow{}, err
	}
	resourceUsed, err := vvpNamespaceResourceUsedToTypeList(normalized["ResourceUsed"])
	if err != nil {
		return vvpNamespaceRow{}, err
	}
	tagMap, err := tagsToTypeMap(normalized["Tags"])
	if err != nil {
		return vvpNamespaceRow{}, err
	}
	values := map[string]attr.Value{
		"instance_id":              types.StringValue(rowInstanceId),
		"namespace":                types.StringValue(namespaceName),
		"status":                   status,
		"ha":                       ha,
		"gmt_create":               gmtCreate,
		"gmt_modified":             gmtModified,
		"resource_spec":            resourceSpec,
		"guaranteed_resource_spec": guaranteedResourceSpec,
		"elastic_resource_spec":    elasticResourceSpec,
		"resource_used":            resourceUsed,
		"tags":                     tagMap,
	}
	rowObject, diags := types.ObjectValue(vvpNamespacesAttrTypes, values)
	if diags.HasError() {
		return vvpNamespaceRow{}, fmt.Errorf("building the namespaces element: %v", diags)
	}
	return vvpNamespaceRow{namespace: namespaceName, object: rowObject}, nil
}
