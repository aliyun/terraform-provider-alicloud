package sls

import (
	"context"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	logSavedSearchesDataSourceTypeName = "alicloud_log_saved_searches"
	logSavedSearchesReadTimeout        = time.Minute
)

var (
	_ datasource.DataSource              = &logSavedSearchesDataSource{}
	_ datasource.DataSourceWithConfigure = &logSavedSearchesDataSource{}
)

func NewLogSavedSearchesDataSource() datasource.DataSource {
	return &logSavedSearchesDataSource{}
}

type logSavedSearchesDataSource struct {
	fwadapt.DataSourceBase
}

type logSavedSearchesDataSourceModel struct {
	Id            types.String `tfsdk:"id"`
	Project       types.String `tfsdk:"project"`
	NameRegex     types.String `tfsdk:"name_regex"`
	Ids           types.List   `tfsdk:"ids"`
	Names         types.List   `tfsdk:"names"`
	OutputFile    types.String `tfsdk:"output_file"`
	SavedSearches types.List   `tfsdk:"saved_searches"`
}

type logSavedSearchesItemModel struct {
	Id          types.String `tfsdk:"id"`
	Project     types.String `tfsdk:"project"`
	Name        types.String `tfsdk:"name"`
	Logstore    types.String `tfsdk:"logstore"`
	SearchQuery types.String `tfsdk:"search_query"`
	DisplayName types.String `tfsdk:"display_name"`
	Topic       types.String `tfsdk:"topic"`
}

type savedSearchNameRegexValidator struct{}

func (savedSearchNameRegexValidator) Description(context.Context) string {
	return "name_regex must be a valid regular expression"
}

func (v savedSearchNameRegexValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v savedSearchNameRegexValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, err := compileSavedSearchNameRegex(req.ConfigValue); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid name_regex", err.Error())
	}
}

func compileSavedSearchNameRegex(value types.String) (*regexp.Regexp, error) {
	if value.IsNull() || value.IsUnknown() || value.ValueString() == "" {
		return nil, nil
	}
	return regexp.Compile(value.ValueString())
}

// savedSearchItem is the plain projection used by the filtering, sorting and
// output-file helpers.
type savedSearchItem struct {
	Id          string `json:"id"`
	Project     string `json:"project"`
	Name        string `json:"name"`
	Logstore    string `json:"logstore"`
	SearchQuery string `json:"search_query"`
	DisplayName string `json:"display_name"`
	Topic       string `json:"topic"`
}

func (d *logSavedSearchesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = logSavedSearchesDataSourceTypeName
}

func (d *logSavedSearchesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of SLS Saved Searches (Quick Searches) in one project.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true},
			"project": schema.StringAttribute{
				Required:    true,
				Description: "The name of the project to list saved searches for.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter the returned saved search names.",
				Validators:  []validator.String{savedSearchNameRegexValidator{}},
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of saved search names to filter; the matched names are also returned here.",
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "The matched saved search names.",
			},
			"output_file": schema.StringAttribute{
				Optional: true,
			},
			// Protocol 5 (the muxed provider) cannot serve nested attributes;
			// a list of objects carries the same shape.
			"saved_searches": schema.ListAttribute{
				Computed:    true,
				ElementType: savedSearchItemObjectType(),
				Description: "The matched saved searches.",
			},
		},
	}
}

func (d *logSavedSearchesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model logSavedSearchesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	project := model.Project.ValueString()
	nameRegex, err := compileSavedSearchNameRegex(model.NameRegex)
	if err != nil {
		resp.Diagnostics.AddError("Invalid name_regex", err.Error())
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, logSavedSearchesReadTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	service := NewService(d.Meta())
	objects, err := service.ListLogSavedSearches(opCtx, project, time.Until(deadline))
	if err != nil {
		resp.Diagnostics.AddError(
			"Listing "+logSavedSearchesDataSourceTypeName,
			errs.WrapError(err).Error(),
		)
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
			idSet[normalizeSavedSearchFilterID(project, id)] = true
		}
	}

	matchedNames := filterSavedSearches(objects, idSet, nameRegex)
	sort.Strings(matchedNames)

	// ListSavedSearch only returns the name and display name of each saved
	// search, so the remaining attributes are read back per matched item with
	// GetSavedSearch.
	items := make([]savedSearchItem, 0, len(matchedNames))
	for _, name := range matchedNames {
		id := logSavedSearchID(project, name)
		object, describeErr := service.DescribeLogSavedSearch(opCtx, id, time.Until(deadline))
		if describeErr != nil {
			if IsLogSavedSearchNotFoundError(describeErr) {
				continue
			}
			resp.Diagnostics.AddError(
				"Reading "+logSavedSearchesDataSourceTypeName,
				errs.WrapError(describeErr).Error(),
			)
			return
		}
		items = append(items, savedSearchItem{
			Id:          id,
			Project:     project,
			Name:        name,
			Logstore:    savedSearchStringValue(object["logstore"], ""),
			SearchQuery: savedSearchStringValue(object["searchQuery"], ""),
			DisplayName: savedSearchStringValue(object["displayName"], ""),
			Topic:       savedSearchStringValue(object["topic"], ""),
		})
	}

	// Items skipped above (deleted between the list and the per-item read)
	// also leave the name lists so ids, names and saved_searches stay
	// consistent.
	finalNames := make([]string, 0, len(items))
	for _, item := range items {
		finalNames = append(finalNames, item.Name)
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, finalNames)
	resp.Diagnostics.Append(diags...)
	namesList, diags := types.ListValueFrom(ctx, types.StringType, finalNames)
	resp.Diagnostics.Append(diags...)

	itemModels := make([]logSavedSearchesItemModel, len(items))
	for i, item := range items {
		itemModels[i] = logSavedSearchesItemModel{
			Id:          types.StringValue(item.Id),
			Project:     types.StringValue(item.Project),
			Name:        types.StringValue(item.Name),
			Logstore:    types.StringValue(item.Logstore),
			SearchQuery: types.StringValue(item.SearchQuery),
			DisplayName: types.StringValue(item.DisplayName),
			Topic:       types.StringValue(item.Topic),
		}
	}
	itemsList, diags := types.ListValueFrom(ctx, savedSearchItemObjectType(), itemModels)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(savedSearchesID(finalNames))
	model.Ids = idsList
	model.Names = namesList
	model.SavedSearches = itemsList

	if !model.OutputFile.IsNull() && !model.OutputFile.IsUnknown() && model.OutputFile.ValueString() != "" {
		if writeErr := helper.WriteToFile(model.OutputFile.ValueString(), items); writeErr != nil {
			resp.Diagnostics.AddError("Writing output_file", writeErr.Error())
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// normalizeSavedSearchFilterID accepts either a bare saved search name or a
// resource id of the form "<project>:<name>" and returns the bare name.
func normalizeSavedSearchFilterID(project, id string) string {
	prefix := project + COLON_SEPARATED
	if strings.HasPrefix(id, prefix) {
		return strings.TrimPrefix(id, prefix)
	}
	return id
}

// filterSavedSearches applies the ids and name_regex filters to the listed
// names. A nil/empty ids set means no id filter.
func filterSavedSearches(objects []interface{}, idSet map[string]bool, nameRegex *regexp.Regexp) []string {
	names := make([]string, 0, len(objects))
	for _, raw := range objects {
		object, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		name := savedSearchStringValue(object["savedsearchName"], "")
		if name == "" {
			continue
		}
		if len(idSet) > 0 && !idSet[name] {
			continue
		}
		if nameRegex != nil && !nameRegex.MatchString(name) {
			continue
		}
		names = append(names, name)
	}
	return names
}

// savedSearchesID returns a stable id from the sorted matched names.
func savedSearchesID(names []string) string {
	sorted := make([]string, len(names))
	copy(sorted, names)
	sort.Strings(sorted)
	return helper.DataResourceIdHash(sorted)
}

func savedSearchItemObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"id":           types.StringType,
		"project":      types.StringType,
		"name":         types.StringType,
		"logstore":     types.StringType,
		"search_query": types.StringType,
		"display_name": types.StringType,
		"topic":        types.StringType,
	}}
}
