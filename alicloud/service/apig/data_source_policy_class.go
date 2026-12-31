package apig

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	policyClassTypeName         = "alicloud_apig_policy_class"
	policyClassMaxStagnantPages = 100
	policyClassPageSize         = helper.PageSizeLarge
	policyClassReadTimeout      = 5 * time.Minute
)

var (
	_ datasource.DataSource              = &policyClassDataSource{}
	_ datasource.DataSourceWithConfigure = &policyClassDataSource{}
)

func NewPolicyClassDataSource() datasource.DataSource {
	return &policyClassDataSource{}
}

type policyClassDataSource struct {
	fwadapt.DataSourceBase
}

type policyClassModel struct {
	Ids                types.List   `tfsdk:"ids"`
	NameRegex          types.String `tfsdk:"name_regex"`
	Type               types.String `tfsdk:"type"`
	Direction          types.String `tfsdk:"direction"`
	AttachResourceType types.String `tfsdk:"attach_resource_type"`
	PageSize           types.Int64  `tfsdk:"page_size"`
	OutputFile         types.String `tfsdk:"output_file"`
	Id                 types.String `tfsdk:"id"`
	Names              types.List   `tfsdk:"names"`
	Classes            types.List   `tfsdk:"classes"`
}

type policyClassItemModel struct {
	Id                      types.String `tfsdk:"id"`
	PolicyClassId           types.String `tfsdk:"policy_class_id"`
	PolicyClassName         types.String `tfsdk:"policy_class_name"`
	RegionId                types.String `tfsdk:"region_id"`
	Alias                   types.String `tfsdk:"alias"`
	Version                 types.String `tfsdk:"version"`
	Description             types.String `tfsdk:"description"`
	Type                    types.String `tfsdk:"type"`
	Direction               types.String `tfsdk:"direction"`
	AttachableResourceTypes types.List   `tfsdk:"attachable_resource_types"`
	ExecuteStage            types.String `tfsdk:"execute_stage"`
	ExecutePriority         types.String `tfsdk:"execute_priority"`
	EnableLog               types.Bool   `tfsdk:"enable_log"`
	ConfigExample           types.String `tfsdk:"config_example"`
	Deprecated              types.Bool   `tfsdk:"deprecated"`
}

var policyClassItemAttrTypes = map[string]attr.Type{
	"id":                        types.StringType,
	"policy_class_id":           types.StringType,
	"policy_class_name":         types.StringType,
	"region_id":                 types.StringType,
	"alias":                     types.StringType,
	"version":                   types.StringType,
	"description":               types.StringType,
	"type":                      types.StringType,
	"direction":                 types.StringType,
	"attachable_resource_types": types.ListType{ElemType: types.StringType},
	"execute_stage":             types.StringType,
	"execute_priority":          types.StringType,
	"enable_log":                types.BoolType,
	"config_example":            types.StringType,
	"deprecated":                types.BoolType,
}

func (d *policyClassDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = policyClassTypeName
}

func (d *policyClassDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the APIG Policy Classes of the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of Policy Class IDs.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by Policy Class name.",
			},
			"type": schema.StringAttribute{
				Optional:    true,
				Description: "The type of the policy class used to filter results. Example: `FlowControl`. The public API does not define a complete enum.",
			},
			"direction": schema.StringAttribute{
				Optional:    true,
				Description: "The traffic direction of the policy class used to filter results. Valid values: `InBound`, `OutBound` and `Both`.",
			},
			"attach_resource_type": schema.StringAttribute{
				Optional:    true,
				Description: "The type of the resource that the policy class can be attached to. Valid values documented by the API: `HttpApi`, `Operation`, `GatewayRoute`, `GatewayService`, `GatewayServicePort`, `Domain` and `Gateway`.",
			},
			"page_size": schema.Int64Attribute{
				Optional:    true,
				Description: "The number of entries per page. Defaults to `50`. Valid values: `1` to `100`.",
				Validators: []validator.Int64{
					int64validator.Between(1, 100),
				},
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "File name where to save data source results (after running `terraform plan`).",
			},
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, which is derived from the query condition.",
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of Policy Class names.",
			},
			"classes": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: policyClassItemAttrTypes},
				Description: "A list of Policy Classes.",
			},
		},
	}
}

func (d *policyClassDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config policyClassModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := d.Meta()
	if client == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", policyClassTypeName),
			"the provider client is not configured",
		)
		return
	}

	filters := make(map[string]*string)
	if v := policyClassStringValue(config.Type); v != "" {
		filters["type"] = helper.StringPointer(v)
	}
	if v := policyClassStringValue(config.Direction); v != "" {
		filters["direction"] = helper.StringPointer(v)
	}
	if v := policyClassStringValue(config.AttachResourceType); v != "" {
		filters["attachResourceType"] = helper.StringPointer(v)
	}

	var nameRegex *regexp.Regexp
	if v := policyClassStringValue(config.NameRegex); v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", policyClassTypeName),
				err.Error(),
			)
			return
		}
		nameRegex = compiled
	}

	var idsMap map[string]struct{}
	if !config.Ids.IsNull() && !config.Ids.IsUnknown() {
		idsMap = make(map[string]struct{})
		var ids []string
		resp.Diagnostics.Append(config.Ids.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for _, id := range ids {
			idsMap[id] = struct{}{}
		}
	}

	readCtx, cancel := context.WithTimeout(ctx, policyClassReadTimeout)
	defer cancel()
	deadline, _ := readCtx.Deadline()

	pageSize := policyClassPageSize
	if v := policyClassInt64Value(config.PageSize); v > 0 {
		pageSize = int(v)
	}

	objects, err := listAllPolicyClasses(func(pageNumber int) (map[string]interface{}, error) {
		query := map[string]*string{
			"pageNumber": helper.StringPointer(strconv.Itoa(pageNumber)),
			"pageSize":   helper.StringPointer(strconv.Itoa(pageSize)),
		}
		for k, v := range filters {
			query[k] = v
		}
		action := "/v1/policy-classes"
		response, callErr := policyClassListPage(readCtx, client, deadline, action, query)
		logs.AddDebug(action, response, query)
		return response, callErr
	})
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListPolicyClasses", policyClassTypeName),
			err.Error(),
		)
		return
	}

	matched := make([]map[string]interface{}, 0, len(objects))
	for _, object := range objects {
		if idsMap != nil {
			if _, ok := idsMap[policyClassInterfaceToString(object["classId"])]; !ok {
				continue
			}
		}
		if nameRegex != nil && !nameRegex.MatchString(policyClassInterfaceToString(object["name"])) {
			continue
		}
		matched = append(matched, object)
	}

	ids := make([]string, 0, len(matched))
	names := make([]string, 0, len(matched))
	items := make([]policyClassItemModel, 0, len(matched))
	rows := make([]map[string]interface{}, 0, len(matched))
	for _, object := range matched {
		classId := policyClassInterfaceToString(object["classId"])
		name := policyClassInterfaceToString(object["name"])
		attachable, diags := types.ListValueFrom(ctx, types.StringType, policyClassInterfaceToStringSlice(object["attachableResourceTypes"]))
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		item := policyClassItemModel{
			Id:                      types.StringValue(classId),
			PolicyClassId:           types.StringValue(classId),
			PolicyClassName:         types.StringValue(name),
			RegionId:                types.StringValue(client.RegionId),
			Alias:                   types.StringValue(policyClassInterfaceToString(object["alias"])),
			Version:                 types.StringValue(policyClassInterfaceToString(object["version"])),
			Description:             types.StringValue(policyClassInterfaceToString(object["description"])),
			Type:                    types.StringValue(policyClassInterfaceToString(object["type"])),
			Direction:               types.StringValue(policyClassInterfaceToString(object["direction"])),
			AttachableResourceTypes: attachable,
			ExecuteStage:            types.StringValue(policyClassInterfaceToString(object["executeStage"])),
			ExecutePriority:         types.StringValue(policyClassInterfaceToString(object["executePriority"])),
			EnableLog:               types.BoolValue(convert.Interface2Bool(object["enableLog"])),
			ConfigExample:           types.StringValue(policyClassInterfaceToString(object["configExample"])),
			Deprecated:              types.BoolValue(convert.Interface2Bool(object["deprecated"])),
		}
		ids = append(ids, classId)
		names = append(names, name)
		items = append(items, item)
		rows = append(rows, map[string]interface{}{
			"id":                        classId,
			"policy_class_id":           classId,
			"policy_class_name":         name,
			"region_id":                 client.RegionId,
			"alias":                     policyClassInterfaceToString(object["alias"]),
			"version":                   policyClassInterfaceToString(object["version"]),
			"description":               policyClassInterfaceToString(object["description"]),
			"type":                      policyClassInterfaceToString(object["type"]),
			"direction":                 policyClassInterfaceToString(object["direction"]),
			"attachable_resource_types": policyClassInterfaceToStringSlice(object["attachableResourceTypes"]),
			"execute_stage":             policyClassInterfaceToString(object["executeStage"]),
			"execute_priority":          policyClassInterfaceToString(object["executePriority"]),
			"enable_log":                convert.Interface2Bool(object["enableLog"]),
			"config_example":            policyClassInterfaceToString(object["configExample"]),
			"deprecated":                convert.Interface2Bool(object["deprecated"]),
		})
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	namesList, diags := types.ListValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	classesList, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: policyClassItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := config
	state.Id = types.StringValue(helper.DataResourceIdHash(ids))
	state.Ids = idsList
	state.Names = namesList
	state.Classes = classesList

	if err := helper.DataResourceWriteOutputFile(state.OutputFile, rows); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: writing output_file", policyClassTypeName),
			err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func policyClassListPage(ctx context.Context, client *tfclient.AliyunClient, deadline time.Time, action string, query map[string]*string) (map[string]interface{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if time.Until(deadline) <= 0 {
		return nil, context.DeadlineExceeded
	}
	return helper.RetryWithPolicy(ctx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RoaWithContext(ctx, "GET", "APIG", "2024-03-27", action, query, nil, nil)
	})
}

// listAllPolicyClasses pages ListPolicyClasses until an empty page or the
// reported total size is reached. Items sharing a classId across pages are
// kept once so a shifting backend page boundary cannot duplicate results. The
// fetcher is injectable so the paging boundaries can be unit-tested without a
// backend.
func listAllPolicyClasses(fetch func(pageNumber int) (map[string]interface{}, error)) ([]map[string]interface{}, error) {
	var all []map[string]interface{}
	collected := 0
	stagnantPages := 0
	seen := make(map[string]struct{})
	for page := 1; ; page++ {
		response, err := fetch(page)
		if err != nil {
			return nil, err
		}
		data, ok := response["data"].(map[string]interface{})
		if !ok || data == nil {
			return nil, fmt.Errorf("ListPolicyClasses returned no data object")
		}
		rawItemsValue, ok := data["items"]
		if !ok || rawItemsValue == nil {
			// An omitted or null items value is the service's legitimate
			// representation of a zero-result page.
			return all, nil
		}
		rawItems, ok := rawItemsValue.([]interface{})
		if !ok {
			return nil, fmt.Errorf("ListPolicyClasses returned a non-array data.items")
		}
		if len(rawItems) == 0 {
			return all, nil
		}
		newUniqueClassId := false
		for _, v := range rawItems {
			if item, ok := v.(map[string]interface{}); ok {
				if classId := policyClassInterfaceToString(item["classId"]); classId != "" {
					if _, duplicate := seen[classId]; duplicate {
						continue
					}
					seen[classId] = struct{}{}
					newUniqueClassId = true
				}
				all = append(all, item)
				collected++
			}
		}
		if total := int(convert.Interface2Int32(data["totalSize"])); total > 0 && collected >= total {
			return all, nil
		}
		if newUniqueClassId {
			stagnantPages = 0
		} else {
			stagnantPages++
		}
		if stagnantPages >= policyClassMaxStagnantPages {
			return nil, fmt.Errorf("ListPolicyClasses made no progress for %d consecutive pages; refusing to keep paging", stagnantPages)
		}
	}
}

func policyClassStringValue(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

func policyClassInt64Value(value types.Int64) int64 {
	if value.IsNull() || value.IsUnknown() {
		return 0
	}
	return value.ValueInt64()
}

func policyClassInterfaceToString(value interface{}) string {
	if value == nil {
		return ""
	}
	return convert.Interface2String(value)
}

func policyClassInterfaceToStringSlice(value interface{}) []string {
	raw, _ := value.([]interface{})
	return convert.Interface2StrSlice(raw)
}
