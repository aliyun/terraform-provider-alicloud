package rds

import (
	"context"
	"fmt"
	"regexp"
	"strings"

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

const dbInstanceSecurityGroupRulesTypeName = "alicloud_rds_db_instance_security_group_rules"

var (
	_ datasource.DataSource              = &dbInstanceSecurityGroupRulesDataSource{}
	_ datasource.DataSourceWithConfigure = &dbInstanceSecurityGroupRulesDataSource{}
)

func NewDbInstanceSecurityGroupRulesDataSource() datasource.DataSource {
	return &dbInstanceSecurityGroupRulesDataSource{}
}

type dbInstanceSecurityGroupRulesDataSource struct {
	fwadapt.DataSourceBase
}

type dbInstanceSecurityGroupRulesModel struct {
	Id                types.String                                 `tfsdk:"id"`
	InstanceId        types.String                                 `tfsdk:"instance_id"`
	IpProtocol        types.String                                 `tfsdk:"ip_protocol"`
	PortRange         types.String                                 `tfsdk:"port_range"`
	SourceCidrIp      types.String                                 `tfsdk:"source_cidr_ip"`
	NameRegex         types.String                                 `tfsdk:"name_regex"`
	Ids               types.List                                   `tfsdk:"ids"`
	Rules             []dbInstanceSecurityGroupRuleDataSourceModel `tfsdk:"rules"`
	SecurityGroupId   types.String                                 `tfsdk:"security_group_id"`
	SecurityGroupName types.String                                 `tfsdk:"security_group_name"`
	RegionId          types.String                                 `tfsdk:"region_id"`
}

type dbInstanceSecurityGroupRuleDataSourceModel struct {
	SecurityGroupRuleId types.String `tfsdk:"security_group_rule_id"`
	IpProtocol          types.String `tfsdk:"ip_protocol"`
	PortRange           types.String `tfsdk:"port_range"`
	SourceCidrIp        types.String `tfsdk:"source_cidr_ip"`
	Description         types.String `tfsdk:"description"`
}

var dbInstanceSecurityGroupRuleObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"security_group_rule_id": types.StringType,
	"ip_protocol":            types.StringType,
	"port_range":             types.StringType,
	"source_cidr_ip":         types.StringType,
	"description":            types.StringType,
}}

// dbInstanceSecurityGroupRulesIpProtocolValidator accepts the two transport
// layer protocols the rule APIs support, case-insensitively: the filter
// comparison is case-insensitive, so any casing of TCP/UDP stays a usable
// filter, while any other value is rejected at plan time instead of silently
// matching no rule. The resource's `ip_protocol` keeps its stricter exact-case
// OneOf, because the write APIs are compared with the request casing.
type dbInstanceSecurityGroupRulesIpProtocolValidator struct{}

func (v dbInstanceSecurityGroupRulesIpProtocolValidator) Description(context.Context) string {
	return "The value must be TCP or UDP (case-insensitive)."
}

func (v dbInstanceSecurityGroupRulesIpProtocolValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v dbInstanceSecurityGroupRulesIpProtocolValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	value := req.ConfigValue.ValueString()
	if !strings.EqualFold(value, "TCP") && !strings.EqualFold(value, "UDP") {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid ip protocol", fmt.Sprintf("The value %q is not a valid transport layer protocol; the rule APIs support TCP and UDP.", value))
	}
}

func (d *dbInstanceSecurityGroupRulesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = dbInstanceSecurityGroupRulesTypeName
}

func (d *dbInstanceSecurityGroupRulesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides the security group rules of an ApsaraDB RDS instance.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from `instance_id` and the filters so that it stays stable across refreshes.",
			},
			"instance_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the RDS instance whose security group rules are read.",
			},
			"ip_protocol": schema.StringAttribute{
				Optional:    true,
				Description: "A transport layer protocol (`TCP` or `UDP`) used to filter the rules on the provider side. The comparison is case-insensitive; any other value is rejected at plan time instead of silently matching no rule.",
				Validators: []validator.String{
					dbInstanceSecurityGroupRulesIpProtocolValidator{},
				},
			},
			"port_range": schema.StringAttribute{
				Optional:    true,
				Description: "A port range in the format `startPort/endPort` used to filter the rules on the provider side. Each port must be between 1 and 65535 and written in canonical decimal form, and the start port must not exceed the end port; the filter compares the port values, not the raw strings.",
				Validators: []validator.String{
					dbInstanceSecurityGroupRulePortRangeValidator{},
				},
			},
			"source_cidr_ip": schema.StringAttribute{
				Optional:    true,
				Description: "A source IP address range used to filter the rules on the provider side.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter rules by their description. The filter is applied on the provider side after the whole rule list is read.",
				Validators: []validator.String{
					databasesNameRegexValidator{},
				},
			},
			"ids": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of security group rule IDs that match the configured filters.",
			},
			"rules": schema.ListAttribute{
				Computed:    true,
				ElementType: dbInstanceSecurityGroupRuleObjectType,
				Description: "A list of security group rules that match the configured filters. Each element contains the fields returned by DescribeDBInstanceSecurityGroupRule.",
			},
			"security_group_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the security group the rules belong to. It is empty when the instance has no security group attached.",
			},
			"security_group_name": schema.StringAttribute{
				Computed:    true,
				Description: "The name of the security group the rules belong to.",
			},
			"region_id": schema.StringAttribute{
				Computed:    true,
				Description: "The region of the security group.",
			},
		},
	}
}

func (d *dbInstanceSecurityGroupRulesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model dbInstanceSecurityGroupRulesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var nameRegex *regexp.Regexp
	if v := model.NameRegex.ValueString(); !model.NameRegex.IsNull() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", dbInstanceSecurityGroupRulesTypeName),
				err.Error(),
			)
			return
		}
		nameRegex = compiled
	}

	permissions, group, err := dbInstanceSecurityGroupRuleDescribe(ctx, d.Meta(), model.InstanceId.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", dbInstanceSecurityGroupRulesTypeName, dbInstanceSecurityGroupRuleDescribeAction),
			errs.WrapErrorf(err, errs.DataDefaultErrorMsg, model.InstanceId.ValueString(), dbInstanceSecurityGroupRuleDescribeAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	logs.AddDebug(dbInstanceSecurityGroupRuleDescribeAction, group, map[string]interface{}{
		"DBInstanceId": model.InstanceId.ValueString(),
	})

	ipProtocolFilter := model.IpProtocol.ValueString()
	portRangeFilter := model.PortRange.ValueString()
	sourceCidrIpFilter := model.SourceCidrIp.ValueString()

	ids := make([]string, 0, len(permissions))
	rules := make([]dbInstanceSecurityGroupRuleDataSourceModel, 0, len(permissions))
	for _, permission := range permissions {
		// The described description is normalized the same way the resource
		// reads it back, so an unset description is an empty string here too.
		description := dbInstanceSecurityGroupRuleEchoDescription(permission.Rule.Description)
		if ipProtocolFilter != "" && !strings.EqualFold(permission.Rule.IpProtocol, ipProtocolFilter) {
			continue
		}
		if portRangeFilter != "" && dbInstanceSecurityGroupRuleNormalizePortRange(permission.Rule.PortRange) != dbInstanceSecurityGroupRuleNormalizePortRange(portRangeFilter) {
			continue
		}
		// The API may echo a host address without its /32 suffix, while the
		// resource normalizes the same value, so both sides are compared and
		// returned in the resource's canonical form.
		sourceCidrIp := dbInstanceSecurityGroupRuleNormalizeCidr(permission.Rule.SourceCidrIp)
		if sourceCidrIpFilter != "" && sourceCidrIp != dbInstanceSecurityGroupRuleNormalizeCidr(sourceCidrIpFilter) {
			continue
		}
		if nameRegex != nil && !nameRegex.MatchString(description) {
			continue
		}
		ids = append(ids, permission.SecurityGroupRuleId)
		rules = append(rules, dbInstanceSecurityGroupRuleDataSourceModel{
			SecurityGroupRuleId: types.StringValue(permission.SecurityGroupRuleId),
			IpProtocol:          types.StringValue(permission.Rule.IpProtocol),
			PortRange:           types.StringValue(permission.Rule.PortRange),
			SourceCidrIp:        types.StringValue(sourceCidrIp),
			Description:         types.StringValue(description),
		})
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash([]string{
		model.InstanceId.ValueString(),
		model.IpProtocol.ValueString(),
		model.PortRange.ValueString(),
		model.SourceCidrIp.ValueString(),
		model.NameRegex.ValueString(),
	}))
	model.Ids = idsList
	model.Rules = rules
	model.SecurityGroupId = types.StringValue(group.SecurityGroupId)
	model.SecurityGroupName = types.StringValue(group.SecurityGroupName)
	model.RegionId = types.StringValue(group.RegionId)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
