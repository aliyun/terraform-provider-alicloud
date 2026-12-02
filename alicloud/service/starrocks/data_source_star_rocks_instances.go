package starrocks

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const instancesTypeName = "alicloud_star_rocks_instances"

var (
	_ datasource.DataSource              = &starRocksInstancesDataSource{}
	_ datasource.DataSourceWithConfigure = &starRocksInstancesDataSource{}
)

func NewStarRocksInstancesDataSource() datasource.DataSource {
	return &starRocksInstancesDataSource{}
}

type starRocksInstancesDataSource struct {
	fwadapt.DataSourceBase
}

type starRocksInstancesModel struct {
	Id              types.String           `tfsdk:"id"`
	Ids             types.List             `tfsdk:"ids"`
	NameRegex       types.String           `tfsdk:"name_regex"`
	Names           types.List             `tfsdk:"names"`
	Name            types.String           `tfsdk:"name"`
	Status          types.String           `tfsdk:"status"`
	ResourceGroupId types.String           `tfsdk:"resource_group_id"`
	Tags            types.Map              `tfsdk:"tags"`
	Instances       []starRocksInstanceObj `tfsdk:"instances"`
}

type starRocksInstanceObj struct {
	InstanceId                    types.String          `tfsdk:"instance_id"`
	InstanceName                  types.String          `tfsdk:"instance_name"`
	Status                        types.String          `tfsdk:"status"`
	RegionId                      types.String          `tfsdk:"region_id"`
	ResourceGroupId               types.String          `tfsdk:"resource_group_id"`
	PackageType                   types.String          `tfsdk:"package_type"`
	RunMode                       types.String          `tfsdk:"run_mode"`
	PayType                       types.String          `tfsdk:"pay_type"`
	Version                       types.String          `tfsdk:"version"`
	MinorVersion                  types.String          `tfsdk:"minor_version"`
	VpcId                         types.String          `tfsdk:"vpc_id"`
	Architecture                  types.String          `tfsdk:"architecture"`
	OssLocation                   types.String          `tfsdk:"oss_location"`
	MaintainablePeriod            types.String          `tfsdk:"maintainable_period"`
	KmsKeyId                      types.String          `tfsdk:"kms_key_id"`
	CreateTime                    types.Int64           `tfsdk:"create_time"`
	ExpireTime                    types.Int64           `tfsdk:"expire_time"`
	RunningTime                   types.Int64           `tfsdk:"running_time"`
	Encrypted                     types.Bool            `tfsdk:"encrypted"`
	EnableSsl                     types.Bool            `tfsdk:"enable_ssl"`
	EnableAutoMinorVersionUpgrade types.Bool            `tfsdk:"enable_auto_minor_version_upgrade"`
	EnableMultiAz                 types.Bool            `tfsdk:"enable_multi_az"`
	ComputeFree                   types.Bool            `tfsdk:"compute_free"`
	Vswitches                     []starRocksVswitchObj `tfsdk:"vswitches"`
	Tags                          []starRocksTagModel   `tfsdk:"tags"`
}

type starRocksVswitchObj struct {
	ZoneId    types.String `tfsdk:"zone_id"`
	VswitchId types.String `tfsdk:"vswitch_id"`
	Primary   types.Bool   `tfsdk:"primary"`
}

type starRocksTagModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
}

var starRocksTagObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"key":   types.StringType,
	"value": types.StringType,
}}

var starRocksVswitchObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"zone_id":    types.StringType,
	"vswitch_id": types.StringType,
	"primary":    types.BoolType,
}}

var starRocksInstanceObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"instance_id":                       types.StringType,
	"instance_name":                     types.StringType,
	"status":                            types.StringType,
	"region_id":                         types.StringType,
	"resource_group_id":                 types.StringType,
	"package_type":                      types.StringType,
	"run_mode":                          types.StringType,
	"pay_type":                          types.StringType,
	"version":                           types.StringType,
	"minor_version":                     types.StringType,
	"vpc_id":                            types.StringType,
	"architecture":                      types.StringType,
	"oss_location":                      types.StringType,
	"maintainable_period":               types.StringType,
	"kms_key_id":                        types.StringType,
	"create_time":                       types.Int64Type,
	"expire_time":                       types.Int64Type,
	"running_time":                      types.Int64Type,
	"encrypted":                         types.BoolType,
	"enable_ssl":                        types.BoolType,
	"enable_auto_minor_version_upgrade": types.BoolType,
	"enable_multi_az":                   types.BoolType,
	"compute_free":                      types.BoolType,
	"vswitches":                         types.ListType{ElemType: starRocksVswitchObjectType},
	"tags":                              types.ListType{ElemType: starRocksTagObjectType},
}}

// starRocksNameRegexValidator rejects a `name_regex` that cannot compile, so
// the mismatch surfaces at plan time.
type starRocksNameRegexValidator struct{}

func (v starRocksNameRegexValidator) Description(context.Context) string {
	return "The value must be a valid regular expression."
}

func (v starRocksNameRegexValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v starRocksNameRegexValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, err := regexp.Compile(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Name Regex", err.Error())
	}
}

func (d *starRocksInstancesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = instancesTypeName
}

func (d *starRocksInstancesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the StarRocks instances of the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the filters so that it stays stable across refreshes.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of instance IDs to filter results. An explicitly empty list applies no ID restriction, keeps `ids` empty in state, and returns every instance that matches the other filters. When omitted, every matching instance is returned and this attribute lists the matched IDs.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by instance name. The filter is applied on the provider side after all pages are read.",
				Validators: []validator.String{
					starRocksNameRegexValidator{},
				},
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of instance names that match the configured filters.",
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Description: "The name of the instance. The value is sent to the server as the `InstanceName` parameter and is also applied on the provider side, so a server that ignores the parameter cannot widen the result.",
			},
			"status": schema.StringAttribute{
				Optional:    true,
				Description: "The statuses that the server uses to filter instances, e.g. `running`. Multiple statuses are separated by commas, e.g. `running,creating`, matching the `InstanceStatus` parameter semantics. The value is sent to the server as the `InstanceStatus` parameter and is also applied on the provider side with the same comma-separated semantics, so a server that ignores the parameter cannot widen the result.",
			},
			"resource_group_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the resource group that the instances belong to. The value is sent to the server as the `ResourceGroupId` parameter and is also applied on the provider side, so a server that ignores the parameter cannot widen the result.",
			},
			"tags": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "A map of tags assigned to the instances. An instance must carry every configured tag to be returned. The values are sent to the server as the `Tag` parameter and are also applied on the provider side, so a server that ignores the parameter cannot widen the result.",
			},
			"instances": schema.ListAttribute{
				Computed:    true,
				ElementType: starRocksInstanceObjectType,
				Description: "A list of instances that match the configured filters, sorted by instance ID.",
			},
		},
	}
}

func (d *starRocksInstancesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model starRocksInstancesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var nameRegex *regexp.Regexp
	if v := model.NameRegex.ValueString(); !model.NameRegex.IsNull() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", instancesTypeName),
				err.Error(),
			)
			return
		}
		nameRegex = compiled
	}

	ids := make([]string, 0)
	if !model.Ids.IsNull() && !model.Ids.IsUnknown() {
		resp.Diagnostics.Append(model.Ids.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	idSet := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		idSet[id] = struct{}{}
	}

	tags := make(map[string]string)
	if !model.Tags.IsNull() && !model.Tags.IsUnknown() {
		resp.Diagnostics.Append(model.Tags.ElementsAs(ctx, &tags, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	query := instancesQuery(&model, tags)
	items, err := NewService(d.Meta()).ListInstances(ctx, query)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListInstances", instancesTypeName),
			err.Error(),
		)
		return
	}
	logs.AddDebug("/webapi/starrocks/describeInstances", map[string]interface{}{"count": len(items)}, query)

	matched := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		instance, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if len(idSet) > 0 {
			if _, ok := idSet[starRocksString(instance, "InstanceId")]; !ok {
				continue
			}
		}
		if status := model.Status.ValueString(); !model.Status.IsNull() && status != "" {
			if !starRocksStatusMatch(starRocksString(instance, "InstanceStatus"), status) {
				continue
			}
		}
		if resourceGroupId := model.ResourceGroupId.ValueString(); !model.ResourceGroupId.IsNull() && resourceGroupId != "" {
			if starRocksString(instance, "ResourceGroupId") != resourceGroupId {
				continue
			}
		}
		if name := model.Name.ValueString(); !model.Name.IsNull() && name != "" {
			if starRocksString(instance, "InstanceName") != name {
				continue
			}
		}
		if nameRegex != nil && !nameRegex.MatchString(starRocksString(instance, "InstanceName")) {
			continue
		}
		if !starRocksTagsMatch(instance, tags) {
			continue
		}
		matched = append(matched, instance)
	}
	sort.Slice(matched, func(i, j int) bool {
		return starRocksString(matched[i], "InstanceId") < starRocksString(matched[j], "InstanceId")
	})

	matchedIds := make([]string, 0, len(matched))
	names := make([]string, 0, len(matched))
	instances := make([]starRocksInstanceObj, 0, len(matched))
	for _, instance := range matched {
		matchedIds = append(matchedIds, starRocksString(instance, "InstanceId"))
		names = append(names, starRocksString(instance, "InstanceName"))
		instances = append(instances, instanceFromAPI(instance))
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, matchedIds)
	resp.Diagnostics.Append(diags...)
	namesList, diags := types.ListValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(instancesDataSourceId(&model, tags, ids))
	if model.Ids.IsNull() || model.Ids.IsUnknown() {
		model.Ids = idsList
	}
	model.Names = namesList
	model.Instances = instances
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// instanceFromAPI maps one DescribeInstances item onto the data source model.
func instanceFromAPI(instance map[string]interface{}) starRocksInstanceObj {
	return starRocksInstanceObj{
		InstanceId:                    starRocksStringValue(instance, "InstanceId"),
		InstanceName:                  starRocksStringValue(instance, "InstanceName"),
		Status:                        starRocksStringValue(instance, "InstanceStatus"),
		RegionId:                      starRocksStringValue(instance, "RegionId"),
		ResourceGroupId:               starRocksStringValue(instance, "ResourceGroupId"),
		PackageType:                   starRocksStringValue(instance, "PackageType"),
		RunMode:                       starRocksStringValue(instance, "RunMode"),
		PayType:                       starRocksStringValue(instance, "PayType"),
		Version:                       starRocksStringValue(instance, "Version"),
		MinorVersion:                  starRocksStringValue(instance, "MinorVersion"),
		VpcId:                         starRocksStringValue(instance, "VpcId"),
		Architecture:                  starRocksStringValue(instance, "Architecture"),
		OssLocation:                   starRocksStringValue(instance, "OssLocation"),
		MaintainablePeriod:            starRocksStringValue(instance, "MaintainablePeriod"),
		KmsKeyId:                      starRocksStringValue(instance, "KmsKeyId"),
		CreateTime:                    starRocksOptionalInt64(instance, "BeginTime"),
		ExpireTime:                    starRocksOptionalInt64(instance, "ExpireTime"),
		RunningTime:                   starRocksOptionalInt64(instance, "RunningTime"),
		Encrypted:                     starRocksBool(instance, "Encrypted"),
		EnableSsl:                     starRocksBool(instance, "EnableSSL"),
		EnableAutoMinorVersionUpgrade: starRocksBool(instance, "EnableAutoMinorVersionUpgrade"),
		EnableMultiAz:                 starRocksBool(instance, "EnableMultiAz"),
		ComputeFree:                   starRocksBool(instance, "ComputeFree"),
		Vswitches:                     starRocksVswitchObjects(instance["VSwitches"]),
		Tags:                          starRocksTagObjects(instance["Tags"]),
	}
}

// starRocksString reads a scalar as a string, returning "" for absent values.
func starRocksString(item map[string]interface{}, key string) string {
	if v, ok := item[key].(string); ok {
		return v
	}
	return ""
}

// starRocksStringValue maps a scalar onto a string value, or null when absent.
func starRocksStringValue(item map[string]interface{}, key string) types.String {
	if v, ok := item[key].(string); ok && v != "" {
		return types.StringValue(v)
	}
	return types.StringNull()
}

// starRocksTagStringValue maps a tag scalar onto a string value, keeping an
// existing empty string and returning null only when the field is absent.
// Tag filtering compares raw values, so the output side must preserve the
// empty-string semantics instead of collapsing it onto a missing value.
func starRocksTagStringValue(item map[string]interface{}, key string) types.String {
	if v, ok := item[key].(string); ok {
		return types.StringValue(v)
	}
	return types.StringNull()
}

// starRocksInt64Value maps every numeric encoding the tea-roa transport can
// produce (float64, json.Number, int, int64, numeric string) onto int64.
func starRocksInt64Value(value interface{}) (int64, error) {
	switch v := value.(type) {
	case float64:
		if math.Trunc(v) == v && v >= math.MinInt64 && v < math.MaxInt64 {
			return int64(v), nil
		}
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return n, nil
		}
	case int:
		return int64(v), nil
	case int64:
		return v, nil
	case string:
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n, nil
		}
	}
	return 0, fmt.Errorf("value %v (type %T) is not an integer", value, value)
}

func starRocksOptionalInt64(item map[string]interface{}, key string) types.Int64 {
	raw, ok := item[key]
	if !ok || raw == nil {
		return types.Int64Null()
	}
	value, err := starRocksInt64Value(raw)
	if err != nil {
		return types.Int64Null()
	}
	return types.Int64Value(value)
}

// starRocksBool maps the boolean encodings (bool, "true"/"false") of the
// DescribeInstances payload, or null when the field is absent.
func starRocksBool(item map[string]interface{}, key string) types.Bool {
	switch v := item[key].(type) {
	case bool:
		return types.BoolValue(v)
	case string:
		switch v {
		case "true":
			return types.BoolValue(true)
		case "false":
			return types.BoolValue(false)
		}
	}
	return types.BoolNull()
}

// starRocksVswitchObjects maps the VSwitches array onto the sorted object
// list the data source exposes.
func starRocksVswitchObjects(raw interface{}) []starRocksVswitchObj {
	vswitches := make([]starRocksVswitchObj, 0)
	list, ok := raw.([]interface{})
	if !ok {
		return vswitches
	}
	for _, v := range list {
		vswitch, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		vswitches = append(vswitches, starRocksVswitchObj{
			ZoneId:    starRocksStringValue(vswitch, "ZoneId"),
			VswitchId: starRocksStringValue(vswitch, "VswId"),
			Primary:   starRocksBool(vswitch, "Primary"),
		})
	}
	sort.Slice(vswitches, func(i, j int) bool {
		if vswitches[i].VswitchId.ValueString() == vswitches[j].VswitchId.ValueString() {
			return vswitches[i].ZoneId.ValueString() < vswitches[j].ZoneId.ValueString()
		}
		return vswitches[i].VswitchId.ValueString() < vswitches[j].VswitchId.ValueString()
	})
	return vswitches
}

// starRocksTagObjects converts the Key/Value tag array into the sorted object
// list the data source exposes.
func starRocksTagObjects(raw interface{}) []starRocksTagModel {
	tags := make([]starRocksTagModel, 0)
	list, ok := raw.([]interface{})
	if !ok {
		return tags
	}
	for _, v := range list {
		tag, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		tags = append(tags, starRocksTagModel{
			Key:   starRocksTagStringValue(tag, "Key"),
			Value: starRocksTagStringValue(tag, "Value"),
		})
	}
	sort.Slice(tags, func(i, j int) bool { return tags[i].Key.ValueString() < tags[j].Key.ValueString() })
	return tags
}

// starRocksStatusMatch reports whether the instance status is one of the
// wanted statuses. The `InstanceStatus` parameter accepts several statuses
// separated by commas, so the provider-side filter honours the same
// semantics instead of comparing the whole string.
func starRocksStatusMatch(got string, want string) bool {
	for _, status := range strings.Split(want, ",") {
		if status = strings.TrimSpace(status); status != "" && got == status {
			return true
		}
	}
	return false
}

// starRocksTagsMatch reports whether the instance carries every wanted tag
// with the wanted value.
func starRocksTagsMatch(item map[string]interface{}, want map[string]string) bool {
	if len(want) == 0 {
		return true
	}
	raw := make(map[string]string)
	list, ok := item["Tags"].([]interface{})
	if !ok {
		return false
	}
	for _, v := range list {
		tag, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		raw[starRocksString(tag, "Key")] = starRocksString(tag, "Value")
	}
	for k, v := range want {
		if got, ok := raw[k]; !ok || got != v {
			return false
		}
	}
	return true
}

type starRocksTagRequest struct {
	Key   string `json:"Key"`
	Value string `json:"Value"`
}

// starRocksTagsRequestValue renders the configured tags in the JSON form the
// `Tag` query parameter accepts.
func starRocksTagsRequestValue(tags map[string]string) string {
	keys := make([]string, 0, len(tags))
	for k := range tags {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	payload := make([]starRocksTagRequest, 0, len(keys))
	for _, k := range keys {
		payload = append(payload, starRocksTagRequest{Key: k, Value: tags[k]})
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return ""
	}
	return string(encoded)
}

// instancesQuery builds the query shared by every page request. The filters
// that the endpoint may ignore are applied again on the provider side in Read.
func instancesQuery(model *starRocksInstancesModel, tags map[string]string) map[string]*string {
	query := make(map[string]*string)
	if v := model.Name.ValueString(); !model.Name.IsNull() && v != "" {
		query["InstanceName"] = helper.StringPointer(v)
	}
	if v := model.Status.ValueString(); !model.Status.IsNull() && v != "" {
		query["InstanceStatus"] = helper.StringPointer(v)
	}
	if v := model.ResourceGroupId.ValueString(); !model.ResourceGroupId.IsNull() && v != "" {
		query["ResourceGroupId"] = helper.StringPointer(v)
	}
	if len(tags) > 0 {
		query["Tag"] = helper.StringPointer(starRocksTagsRequestValue(tags))
	}
	return query
}

func instancesDataSourceId(model *starRocksInstancesModel, tags map[string]string, ids []string) string {
	sortedIds := append([]string(nil), ids...)
	sort.Strings(sortedIds)
	return helper.DataResourceIdHash([]string{
		model.Name.ValueString(),
		model.NameRegex.ValueString(),
		model.Status.ValueString(),
		model.ResourceGroupId.ValueString(),
		starRocksTagsRequestValue(tags),
		strings.Join(sortedIds, ","),
	})
}
