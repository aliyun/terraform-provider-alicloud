package rds

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	dbInstanceIPArrayTypeName = "alicloud_rds_db_instance_i_p_array"
	dbInstanceIPArrayAction   = "DescribeDBInstanceIPArrayList"
	dbInstanceIPArrayTimeout  = 5 * time.Minute
)

var (
	_ datasource.DataSource              = &dbInstanceIPArrayDataSource{}
	_ datasource.DataSourceWithConfigure = &dbInstanceIPArrayDataSource{}
)

func NewDbInstanceIPArrayDataSource() datasource.DataSource {
	return &dbInstanceIPArrayDataSource{}
}

type dbInstanceIPArrayDataSource struct {
	fwadapt.DataSourceBase
}

type dbInstanceIPArrayModel struct {
	Id                    types.String                 `tfsdk:"id"`
	InstanceId            types.String                 `tfsdk:"instance_id"`
	DbInstanceIpArrayName types.String                 `tfsdk:"db_instance_ip_array_name"`
	NameRegex             types.String                 `tfsdk:"name_regex"`
	Names                 types.List                   `tfsdk:"names"`
	IpArrays              []dbInstanceIPArrayItemModel `tfsdk:"ip_arrays"`
}

type dbInstanceIPArrayItemModel struct {
	Name           types.String `tfsdk:"name"`
	SecurityIps    types.List   `tfsdk:"security_ips"`
	SecurityIpType types.String `tfsdk:"security_ip_type"`
	Attribute      types.String `tfsdk:"attribute"`
}

var dbInstanceIPArrayObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"name":             types.StringType,
	"security_ips":     types.ListType{ElemType: types.StringType},
	"security_ip_type": types.StringType,
	"attribute":        types.StringType,
}}

func (d *dbInstanceIPArrayDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = dbInstanceIPArrayTypeName
}

func (d *dbInstanceIPArrayDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides the IP whitelist groups of an ApsaraDB RDS instance.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from `instance_id` and the filters so that it stays stable across refreshes.",
			},
			"instance_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the RDS instance whose whitelist groups are queried.",
			},
			"db_instance_ip_array_name": schema.StringAttribute{
				Optional:    true,
				Description: "The group name to filter by. The comparison is case-insensitive and matches every group whose name differs only in case. When omitted or empty, every user group of the instance is returned. When `name_regex` is also configured, a group must match both filters.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by whitelist group name. The filter is applied on the provider side. An invalid regular expression fails at plan time. When `db_instance_ip_array_name` is also configured, a group must match both filters.",
				Validators: []validator.String{
					databasesNameRegexValidator{},
				},
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "The whitelist group names that match the configured filters, sorted case-insensitively by name with the exact spelling breaking ties. Groups whose names differ only in case are returned as separate entries.",
			},
			"ip_arrays": schema.ListAttribute{
				Computed:    true,
				ElementType: dbInstanceIPArrayObjectType,
				Description: "The whitelist groups that match the configured filters, in the same order as `names`. The default group is included; groups whose `attribute` is not empty (system, hidden and template groups) are excluded. Entries that share the exact same name are merged with their addresses de-duplicated and sorted, while names that differ only in case stay separate.",
			},
		},
	}
}

func (d *dbInstanceIPArrayDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model dbInstanceIPArrayModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var nameRegex *regexp.Regexp
	if v := model.NameRegex.ValueString(); !model.NameRegex.IsNull() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", dbInstanceIPArrayTypeName),
				err.Error(),
			)
			return
		}
		nameRegex = compiled
	}

	nameFilter := ""
	if !model.DbInstanceIpArrayName.IsNull() {
		nameFilter = model.DbInstanceIpArrayName.ValueString()
	}

	ipArrays, err := d.describeDBInstanceIPArrayList(ctx, model.InstanceId.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", dbInstanceIPArrayTypeName, dbInstanceIPArrayAction),
			err.Error(),
		)
		return
	}

	names := make([]string, 0, len(ipArrays))
	matched := make([]dbInstanceIPArrayItemModel, 0, len(ipArrays))
	for _, group := range ipArrayGroups(ipArrays) {
		if nameFilter != "" && !sameDBInstanceIpArrayName(group.name, nameFilter) {
			continue
		}
		if nameRegex != nil && !nameRegex.MatchString(group.name) {
			continue
		}
		securityIps, diags := types.ListValueFrom(ctx, types.StringType, group.securityIps)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		names = append(names, group.name)
		matched = append(matched, dbInstanceIPArrayItemModel{
			Name:           types.StringValue(group.name),
			SecurityIps:    securityIps,
			SecurityIpType: types.StringValue(group.securityIpType),
			Attribute:      types.StringValue(group.attribute),
		})
	}

	namesList, diags := types.ListValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash([]string{
		model.InstanceId.ValueString(),
		strings.ToLower(nameFilter),
		model.NameRegex.ValueString(),
	}))
	model.Names = namesList
	model.IpArrays = matched
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (d *dbInstanceIPArrayDataSource) describeDBInstanceIPArrayList(ctx context.Context, instanceId string) ([]interface{}, error) {
	client := d.Meta()
	request := map[string]interface{}{
		"RegionId":     client.RegionId,
		"DBInstanceId": instanceId,
		"SourceIp":     client.SourceIp,
	}
	response, err := helper.RetryWithPolicy(ctx, dbInstanceIPArrayTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "Rds", "2014-08-15", dbInstanceIPArrayAction, nil, request)
	})
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, dbInstanceIPArrayTypeName, dbInstanceIPArrayAction, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(dbInstanceIPArrayAction, response, request)
	ipArrays, err := parseDBSecurityIpsResponse(response, false)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, dbInstanceIPArrayTypeName, dbInstanceIPArrayAction, errs.AlibabaCloudSdkGoERROR)
	}
	return ipArrays, nil
}

type dbInstanceIPArrayGroup struct {
	name           string
	securityIps    []string
	securityIpType string
	attribute      string
	seenIps        map[string]struct{}
}

func ipArrayGroups(object []interface{}) []*dbInstanceIPArrayGroup {
	groups := make([]*dbInstanceIPArrayGroup, 0, len(object))
	index := make(map[string]*dbInstanceIPArrayGroup, len(object))
	for _, value := range object {
		item := value.(map[string]interface{})
		attribute, _ := item["DBInstanceIPArrayAttribute"].(string)
		if attribute != "" {
			continue
		}
		name := item["DBInstanceIPArrayName"].(string)
		group := index[name]
		if group == nil {
			group = &dbInstanceIPArrayGroup{
				name:        name,
				attribute:   attribute,
				securityIps: make([]string, 0),
				seenIps:     make(map[string]struct{}),
			}
			index[name] = group
			groups = append(groups, group)
		}
		if ipType, ok := item["SecurityIPType"].(string); ok && ipType != "" {
			if group.securityIpType == "" || ipType < group.securityIpType {
				group.securityIpType = ipType
			}
		}
		for _, ip := range strings.Split(item["SecurityIPList"].(string), ",") {
			ip = strings.TrimSpace(ip)
			if ip == "" {
				continue
			}
			if _, exists := group.seenIps[ip]; exists {
				continue
			}
			group.seenIps[ip] = struct{}{}
			group.securityIps = append(group.securityIps, ip)
		}
	}
	for _, group := range groups {
		sort.Strings(group.securityIps)
	}
	sort.Slice(groups, func(i, j int) bool {
		lowerI, lowerJ := strings.ToLower(groups[i].name), strings.ToLower(groups[j].name)
		if lowerI != lowerJ {
			return lowerI < lowerJ
		}
		return groups[i].name < groups[j].name
	})
	return groups
}
