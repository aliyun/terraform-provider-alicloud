package realtimecompute

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const policiesTypeName = "alicloud_realtime_compute_policies"

var (
	_ datasource.DataSource              = &policiesDataSource{}
	_ datasource.DataSourceWithConfigure = &policiesDataSource{}
)

// NewPoliciesDataSource serves the ververica (2022-07-18) ListPolicies API: it lists the
// RBAC permission policies that a Realtime Compute workspace can grant to a custom role.
func NewPoliciesDataSource() datasource.DataSource {
	return &policiesDataSource{}
}

type policiesDataSource struct {
	fwadapt.DataSourceBase
}

type policiesModel struct {
	Ids        types.List   `tfsdk:"ids"`
	NameRegex  types.String `tfsdk:"name_regex"`
	Workspace  types.String `tfsdk:"workspace"`
	Status     types.String `tfsdk:"status"`
	OutputFile types.String `tfsdk:"output_file"`
	Id         types.String `tfsdk:"id"`
	Names      types.List   `tfsdk:"names"`
	PolicyList types.List   `tfsdk:"policies"`
}

var policiesAttrTypes = map[string]attr.Type{
	"id":           types.StringType,
	"workspace":    types.StringType,
	"policy_id":    types.StringType,
	"policy_name":  types.StringType,
	"status":       types.StringType,
	"sub_policies": types.ListType{ElemType: types.StringType},
}

func (d *policiesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = policiesTypeName
}

func (d *policiesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the Realtime Compute Policies of the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of Policy IDs.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by Policy name.",
			},
			"workspace": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the workspace.",
			},
			"status": schema.StringAttribute{
				Optional:    true,
				Description: "The status of the Policy.",
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "File name where to save the data source results.",
			},
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, which is derived from the query condition.",
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of Policy names.",
			},
			// The provider is served over protocol v5, which rejects nested attributes, so
			// the policies are a list of objects rather than a block.
			"policies": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: policiesAttrTypes},
				Description: "The list of policies.",
			},
		},
	}
}

func (d *policiesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	// ListPolicies does not carry the workspace in its path: it reads it from the request
	// header, the same way the namespace-scoped ververica APIs in this package do.
	const action = "/gateway/v2/rbac/policies"

	var config policiesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspace := config.Workspace.ValueString()

	request := map[string]*string{}
	header := map[string]*string{
		"workspace": helper.StringPointer(workspace),
	}

	var objects []map[string]interface{}

	idsMap := make(map[string]string)
	if !config.Ids.IsNull() {
		ids := make([]string, 0, len(config.Ids.Elements()))
		resp.Diagnostics.Append(config.Ids.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		for _, v := range ids {
			idsMap[v] = v
		}
	}

	var policyNameRegex *regexp.Regexp
	if v := config.NameRegex.ValueString(); !config.NameRegex.IsNull() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", policiesTypeName),
				err.Error(),
			)
			return
		}

		policyNameRegex = compiled
	}

	// ListPolicies has no pagination parameters and returns the whole policy list of the
	// workspace in one response, so this is a single request rather than a page walk.
	// RoaGetNoRetry keeps the SDK auto-retry off so RetryWithPolicy stays the only owner
	// of retries.
	response, err := helper.RetryWithPolicy(ctx, 5*time.Minute, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return d.Meta().RoaGetNoRetry("ververica", "2022-07-18", action, request, header, nil)
	})

	logs.AddDebug(action, response, request)

	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", policiesTypeName, action),
			err.Error(),
		)
		return
	}

	dataRaw, _ := jsonpath.Get("$.data", response)
	rawPolicyList, _ := dataRaw.([]interface{})
	for _, v := range rawPolicyList {
		item, ok := v.(map[string]interface{})
		if !ok {
			continue
		}

		if len(idsMap) > 0 {
			if _, ok := idsMap[fmt.Sprint(item["policyId"])]; !ok {
				continue
			}
		}

		if policyNameRegex != nil && !policyNameRegex.MatchString(fmt.Sprint(item["policyName"])) {
			continue
		}

		if !config.Status.IsNull() && config.Status.ValueString() != "" && config.Status.ValueString() != item["state"].(string) {
			continue
		}

		objects = append(objects, item)
	}

	ids := make([]string, 0)
	names := make([]interface{}, 0)
	s := make([]map[string]interface{}, 0)
	items := make([]attr.Value, 0, len(objects))
	for _, object := range objects {
		mapping := map[string]interface{}{
			"id":           fmt.Sprint(object["policyId"]),
			"workspace":    workspace,
			"policy_id":    object["policyId"],
			"policy_name":  object["policyName"],
			"status":       object["state"],
			"sub_policies": object["subPolicies"],
		}

		ids = append(ids, fmt.Sprint(mapping["id"]))
		names = append(names, object["policyName"])
		s = append(s, mapping)

		items = append(items, types.ObjectValueMust(policiesAttrTypes, map[string]attr.Value{
			"id":           types.StringValue(fmt.Sprint(object["policyId"])),
			"workspace":    types.StringValue(workspace),
			"policy_id":    policyStringValue(object["policyId"]),
			"policy_name":  policyStringValue(object["policyName"]),
			"status":       policyStringValue(object["state"]),
			"sub_policies": policyStringListValue(object["subPolicies"]),
		}))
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

	policies, diags := types.ListValue(types.ObjectType{AttrTypes: policiesAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := config
	state.Id = types.StringValue(helper.DataResourceIdHash(ids))
	state.Ids = idsList
	state.Names = namesList
	state.PolicyList = policies

	if err := helper.DataResourceWriteOutputFile(state.OutputFile, s); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: writing output_file", policiesTypeName),
			err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// policyStringValue leaves a field the API omitted as null. convert.Interface2String is
// deliberately not used: it runs fmt.Sprint on anything that is not a string, so a
// typed-nil state would be stored as the literal "<nil>".
func policyStringValue(raw interface{}) types.String {
	if v, ok := raw.(string); ok {
		return types.StringValue(v)
	}

	return types.StringNull()
}

// policyStringListValue normalises subPolicies to an always-known list, so a policy
// without sub-policies reads as an empty list instead of a null one.
func policyStringListValue(raw interface{}) types.List {
	values := make([]attr.Value, 0)
	if list, ok := raw.([]interface{}); ok {
		for _, item := range list {
			if v, ok := item.(string); ok {
				values = append(values, types.StringValue(v))
			}
		}
	}

	return types.ListValueMust(types.StringType, values)
}
