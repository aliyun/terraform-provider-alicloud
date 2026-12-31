// Package cdn. Handwritten framework data source for alicloud_cdn_preload_object_caches.
// It lists CDN preload tasks through DescribeRefreshTasks with the ObjectType filter
// pinned to preload, and supports the object_path, status, start_time and end_time
// filters of that API; the pinned object type is what makes the status filter legal,
// because DescribeRefreshTasks requires ObjectType to be set whenever Status is.
package cdn

import (
	"context"
	"fmt"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const cdnPreloadObjectCachesDataSourceTypeName = "alicloud_cdn_preload_object_caches"

// cdnPreloadObjectCachesTaskAttrTypes types one element of the tasks list.
var cdnPreloadObjectCachesTaskAttrTypes = map[string]attr.Type{
	"task_id":       types.StringType,
	"object_path":   types.StringType,
	"status":        types.StringType,
	"process":       types.StringType,
	"creation_time": types.StringType,
	"description":   types.StringType,
}

// cdnPreloadObjectCachesTaskObjectType is the object type of one tasks element.
var cdnPreloadObjectCachesTaskObjectType = types.ObjectType{AttrTypes: cdnPreloadObjectCachesTaskAttrTypes}

var _ datasource.DataSource = &cdnPreloadObjectCachesDataSource{}

func NewCdnPreloadObjectCachesDataSource() datasource.DataSource {
	return &cdnPreloadObjectCachesDataSource{}
}

type cdnPreloadObjectCachesDataSource struct {
	fwadapt.DataSourceBase
}

type cdnPreloadObjectCachesDataSourceModel struct {
	Id         types.String `tfsdk:"id"`
	ObjectPath types.String `tfsdk:"object_path"`
	Status     types.String `tfsdk:"status"`
	StartTime  types.String `tfsdk:"start_time"`
	EndTime    types.String `tfsdk:"end_time"`
	Ids        []string     `tfsdk:"ids"`
	Tasks      types.List   `tfsdk:"tasks"`
	OutputFile types.String `tfsdk:"output_file"`
}

func (d *cdnPreloadObjectCachesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = cdnPreloadObjectCachesDataSourceTypeName
}

func (d *cdnPreloadObjectCachesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides a list of CDN preload tasks of the current Alibaba Cloud account, submitted through the alicloud_cdn_preload_object_cache resource, the console or the API. The list is bounded by the server-side task history window.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source. It is the hash of the preload task ids in the list.",
			},
			"object_path": schema.StringAttribute{
				Optional:    true,
				Description: "A filter on the path of the preloaded content. Only tasks whose object path matches are returned.",
			},
			"status": schema.StringAttribute{
				Optional:    true,
				Description: "A filter on the status of the preload task. Valid values: `Complete`, `Refreshing` (executing) and `Failed`. `Timeout` and `Canceled` are terminal statuses a task row can report, but DescribeRefreshTasks rejects them as filter values, so they are not accepted here.",
				Validators: []validator.String{
					stringvalidator.OneOf("Complete", "Refreshing", "Failed"),
				},
			},
			"start_time": schema.StringAttribute{
				Optional:    true,
				Description: "A filter on the task creation time. The value is a UTC timestamp in the ISO 8601 format `yyyy-MM-ddTHH:mm:ssZ` (for example `2017-12-21T08:00:00Z`); only tasks created at or after it are returned. It must be set together with `end_time`, and the window must stay inside the last 3 days of task history the server keeps.",
			},
			"end_time": schema.StringAttribute{
				Optional:    true,
				Description: "A filter on the task creation time. The value is a UTC timestamp in the ISO 8601 format `yyyy-MM-ddTHH:mm:ssZ` and must be later than `start_time`; only tasks created at or before it are returned. It must be set together with `start_time`.",
			},
			"ids": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Description: "A list of preload task ids.",
			},
			"tasks": schema.ListAttribute{
				ElementType: cdnPreloadObjectCachesTaskObjectType,
				Computed:    true,
				Description: "A list of preload tasks. Each element contains the following attributes:",
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "File name where to save the data source results (after running `terraform plan`).",
			},
		},
	}
}

// preloadObjectCacheWindowPairedValidator rejects a start_time or end_time
// filter set without its counterpart: DescribeRefreshTasks answers
// MissingTimeParameter whenever only one of the two is submitted, so the
// pairing is enforced before any request is sent. An unknown value defers the
// decision to the read, which rejects unknown filters outright (they cannot be
// dropped as if unset, the same formal-review F-17 pattern fixed on the refresh
// side) and re-checks the resolved pair; a null or empty value counts as not
// set, matching the request construction.
type preloadObjectCacheWindowPairedValidator struct{}

func (preloadObjectCacheWindowPairedValidator) Description(context.Context) string {
	return "start_time and end_time must be set together"
}

func (preloadObjectCacheWindowPairedValidator) MarkdownDescription(context.Context) string {
	return "start_time and end_time must be set together"
}

func (preloadObjectCacheWindowPairedValidator) ValidateDataSource(ctx context.Context, req datasource.ValidateConfigRequest, resp *datasource.ValidateConfigResponse) {
	var startTime types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("start_time"), &startTime)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var endTime types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("end_time"), &endTime)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// An unknown value defers the pairing decision to the read: a value the plan
	// has not resolved yet (for example start_time = timestamp()) is unknown
	// here, and rejecting the pair now would refuse a configuration that pairs
	// up once applied.
	if startTime.IsUnknown() || endTime.IsUnknown() {
		return
	}
	// "Set" reads the same way the request construction reads it: a null or
	// empty value is not set, so an empty string cannot pass this check and
	// then travel as a one-sided time filter to the API.
	startSet := !startTime.IsNull() && startTime.ValueString() != ""
	endSet := !endTime.IsNull() && endTime.ValueString() != ""
	if startSet != endSet {
		resp.Diagnostics.AddAttributeError(
			path.Root("start_time"),
			"start_time and end_time must be set together",
			"DescribeRefreshTasks rejects a request that carries only one of the two time filters (MissingTimeParameter); set both or neither. The server keeps about 3 days of task history, so the window must also stay inside the last 3 days.",
		)
	}
}

func (d *cdnPreloadObjectCachesDataSource) ConfigValidators(ctx context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		preloadObjectCacheWindowPairedValidator{},
	}
}

// preloadObjectCacheUnknownFilters returns, in schema order, the names of the data-source
// arguments that are still unknown when the read runs. An unknown filter cannot be
// silently dropped as if it were unset: the request would run without that filter and
// the wide result would be written to state as the final answer (the same formal-review
// F-17 pattern fixed on the refresh side, discussion 267891431), so the read rejects
// them instead. A value still unknown at read time typically references an attribute
// this same apply has not resolved yet, which the error message tells the user to
// depend on explicitly.
func preloadObjectCacheUnknownFilters(model *cdnPreloadObjectCachesDataSourceModel) []string {
	unknown := make([]string, 0, 5)
	for _, argument := range []struct {
		name  string
		value types.String
	}{
		{"object_path", model.ObjectPath},
		{"status", model.Status},
		{"start_time", model.StartTime},
		{"end_time", model.EndTime},
		{"output_file", model.OutputFile},
	} {
		if argument.value.IsUnknown() {
			unknown = append(unknown, argument.name)
		}
	}
	return unknown
}

func (d *cdnPreloadObjectCachesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model cdnPreloadObjectCachesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// An argument still unknown at read time is a hard error, not an unset filter
	// (the same formal-review F-17 pattern fixed on the refresh side): the checks
	// below treat every non-null value as known because this guard already
	// rejected the unknowns.
	if unknown := preloadObjectCacheUnknownFilters(&model); len(unknown) > 0 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: unknown argument values", cdnPreloadObjectCachesDataSourceTypeName),
			fmt.Sprintf("the following arguments are still unknown when the data source is read: %s. An unknown filter cannot be dropped as if it were unset — the read would return tasks without the filter applied. Make the values known first, typically by referencing them through a resource this data source depends on.", strings.Join(unknown, ", ")),
		)
		return
	}

	objectPath := ""
	if !model.ObjectPath.IsNull() {
		objectPath = model.ObjectPath.ValueString()
	}
	status := ""
	if !model.Status.IsNull() {
		status = model.Status.ValueString()
	}
	startTime := ""
	if !model.StartTime.IsNull() {
		startTime = model.StartTime.ValueString()
	}
	endTime := ""
	if !model.EndTime.IsNull() {
		endTime = model.EndTime.ValueString()
	}
	// The plan-time validator skips the pairing while either value is still
	// unknown, so the read is where the resolved values get their final check:
	// one set time filter would be sent alone and rejected by
	// DescribeRefreshTasks with MissingTimeParameter. An empty value counts as
	// not set, the same reading the request construction uses.
	if (startTime != "") != (endTime != "") {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: pairing the time filters", cdnPreloadObjectCachesDataSourceTypeName),
			"start_time and end_time must be set together: DescribeRefreshTasks rejects a request that carries only one of the two time filters (MissingTimeParameter). Set both or neither; an empty value counts as not set.",
		)
		return
	}

	service := newPreloadObjectCacheService(d.Meta())
	rows, err := service.listPreloadTasks(ctx, objectPath, status, startTime, endTime)
	if err != nil {
		// listPreloadTasks already wraps the RPC error with the data-source default
		// message; wrapping it here again would stack the same context twice.
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeRefreshTasks", cdnPreloadObjectCachesDataSourceTypeName),
			err.Error(),
		)
		return
	}

	ids := make([]string, 0, len(rows))
	elements := make([]attr.Value, 0, len(rows))
	for i, raw := range rows {
		row, ok := raw.(map[string]interface{})
		if !ok {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping tasks[%d]", cdnPreloadObjectCachesDataSourceTypeName, i),
				"a DescribeRefreshTasks row is not an object",
			)
			return
		}
		// the task identity is validated before it enters the state: an element
		// without its TaskId would fabricate a broken entry into ids and the
		// data-source id hash, so a response shape anomaly fails the Read.
		id, err := preloadObjectCacheRowTaskId(row)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping tasks[%d]", cdnPreloadObjectCachesDataSourceTypeName, i),
				errs.WrapErrorf(err, errs.DataDefaultErrorMsg, cdnPreloadObjectCachesDataSourceTypeName, "DescribeRefreshTasks", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		ids = append(ids, id)
		elements = append(elements, types.ObjectValueMust(cdnPreloadObjectCachesTaskAttrTypes, map[string]attr.Value{
			"task_id":       types.StringValue(id),
			"object_path":   preloadObjectCacheString(row, "ObjectPath"),
			"status":        preloadObjectCacheString(row, "Status"),
			"process":       preloadObjectCacheString(row, "Process"),
			"creation_time": preloadObjectCacheString(row, "CreationTime"),
			"description":   preloadObjectCacheString(row, "Description"),
		}))
	}

	tasks, diags := types.ListValue(cdnPreloadObjectCachesTaskObjectType, elements)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.Id = types.StringValue(helper.DataResourceIdHash(ids))
	model.Ids = ids
	model.Tasks = tasks

	if output := model.OutputFile.ValueString(); output != "" {
		if err := helper.WriteToFile(output, rows); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Writing %s: output file", cdnPreloadObjectCachesDataSourceTypeName),
				err.Error(),
			)
			return
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
