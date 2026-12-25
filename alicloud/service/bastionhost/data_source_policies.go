package bastionhost

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const policiesDataSourceTypeName = "alicloud_bastionhost_policies"

var (
	_ datasource.DataSource              = &policiesDataSource{}
	_ datasource.DataSourceWithConfigure = &policiesDataSource{}
)

func NewPoliciesDataSource() datasource.DataSource {
	return &policiesDataSource{}
}

type policiesDataSource struct {
	fwadapt.DataSourceBase
}

type policiesDataSourceModel struct {
	InstanceId types.String `tfsdk:"instance_id"`
	PolicyName types.String `tfsdk:"policy_name"`
	NameRegex  types.String `tfsdk:"name_regex"`
	Ids        types.List   `tfsdk:"ids"`
	OutputFile types.String `tfsdk:"output_file"`
	Id         types.String `tfsdk:"id"`
	Names      types.List   `tfsdk:"names"`
	Policies   types.List   `tfsdk:"policies"`
}

// policiesObjectAttrTypes describes one element of the `policies` output list.
// The data source is scoped by the required instance_id, so the id fields
// carry the policy ID alone, the same convention the sibling sub-object data
// sources of this package follow.
var policiesObjectAttrTypes = map[string]attr.Type{
	"comment":     types.StringType,
	"id":          types.StringType,
	"instance_id": types.StringType,
	"policy_id":   types.StringType,
	"policy_name": types.StringType,
	"priority":    types.Int64Type,
}

func (d *policiesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = policiesDataSourceTypeName
}

func (d *policiesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the policies of the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"instance_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the bastion host instance whose policies are listed.",
			},
			"policy_name": schema.StringAttribute{
				Optional:    true,
				Description: "Filter by exact policy name.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by policy name.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of policy IDs. Each element is the bare policy ID, or the composite ID (instance_id:policy_id) exported by the alicloud_bastionhost_policy resource, whose policy ID part is used for matching. An element whose policy ID part is empty matches no policy: a configured list whose every element normalizes this way returns an empty result, not every policy of the instance.",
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
				Description: "A list of policy names.",
			},
			// The provider is served over protocol v5, which rejects nested attributes, so
			// the policies are a list of objects rather than a block.
			"policies": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: policiesObjectAttrTypes},
				Description: "The list of policies.",
			},
		},
	}
}

// policyIdForIdsFilter maps one `ids` filter element to the policy ID it must
// match. The element may be the bare policy ID ("17") or the composite
// resource ID ("<instance_id>:<policy_id>") exported by
// alicloud_bastionhost_policy: a composite element matches by its policy ID
// part, the segment after the last separator, so wiring
// ids = [alicloud_bastionhost_policy.x.id] finds the policy instead of
// silently returning an empty list. The data source is already scoped to one
// instance by instance_id, so the instance part of a composite element does
// not participate in the matching.
func policyIdForIdsFilter(element string) string {
	if idx := strings.LastIndex(element, ":"); idx >= 0 {
		return element[idx+1:]
	}
	return element
}

// policyIdsFilterMap builds the `ids` filter match set from the configured
// list. Null, unknown and empty elements carry no filter constraint, so they
// are skipped rather than matched; an element whose normalized form is empty
// (e.g. a composite ID with an empty policy ID part) is skipped the same way.
// A list that is configured (non-null and known) but normalizes entirely to
// an empty set still yields a filter that matches nothing: the caller tells
// the two cases apart with policyIdsFilterConfigured, so a configured list
// never falls back to "no filter", which would silently return every policy
// of the instance.
func policyIdsFilterMap(list types.List) map[string]string {
	idsMap := make(map[string]string)
	if list.IsNull() || list.IsUnknown() {
		return idsMap
	}
	for _, element := range list.Elements() {
		if v, ok := element.(types.String); ok && !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
			if id := policyIdForIdsFilter(v.ValueString()); id != "" {
				idsMap[id] = id
			}
		}
	}
	return idsMap
}

// policyIdsFilterConfigured reports whether the `ids` filter is configured at
// all: only a null or unknown list means "no ids filter". A configured list —
// even one whose every element normalizes to nothing — must keep filtering,
// matching no policy, instead of widening the result to the instance's whole
// policy list.
func policyIdsFilterConfigured(list types.List) bool {
	return !list.IsNull() && !list.IsUnknown()
}

func (d *policiesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config policiesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId := config.InstanceId.ValueString()

	// PolicyName is a server-side filter of ListPolicies, so it goes into the
	// request rather than filtering the pages locally.
	filters := map[string]interface{}{}
	if !config.PolicyName.IsNull() && !config.PolicyName.IsUnknown() && config.PolicyName.ValueString() != "" {
		filters["PolicyName"] = config.PolicyName.ValueString()
	}

	idsMap := policyIdsFilterMap(config.Ids)
	// A configured ids list keeps filtering even when its match set is empty:
	// every element normalizing to nothing ("" or a composite with an empty
	// policy ID part) matches no policy, exactly like an id no policy has, so
	// the result is empty rather than widened to the instance's whole list.
	idsFilterConfigured := policyIdsFilterConfigured(config.Ids)

	var policyNameRegex *regexp.Regexp
	if v := config.NameRegex.ValueString(); !config.NameRegex.IsNull() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", policiesDataSourceTypeName),
				err.Error(),
			)
			return
		}
		policyNameRegex = compiled
	}

	svc := NewService(d.Meta())

	var (
		allPolicies []interface{}
	)
	pageNumber := int64(1)
	for {
		// The page walk follows the package's established convention: pages of
		// helper.PageSizeLarge entries, terminating on a short page, which
		// covers a TotalCount the API under-reports as well.
		policies, _, err := svc.ListPoliciesPage(ctx, instanceId, pageNumber, helper.PageSizeLarge, filters)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling %s", policiesDataSourceTypeName, policyListAction),
				err.Error(),
			)
			return
		}
		allPolicies = append(allPolicies, policies...)
		if int64(len(policies)) < helper.PageSizeLarge {
			break
		}
		pageNumber++
	}

	// The page entries are filtered to objects before the sort, so the sort
	// compares real objects and never a bare type assertion that would panic on
	// an unexpected entry shape.
	policyObjects := responseObjectSlice(allPolicies)

	// Stable ordering by policy ID so the output is deterministic across
	// refreshes.
	sort.SliceStable(policyObjects, func(i, j int) bool {
		return responseString(policyObjects[i]["PolicyId"]) <
			responseString(policyObjects[j]["PolicyId"])
	})

	ids := make([]string, 0, len(policyObjects))
	names := make([]attr.Value, 0, len(policyObjects))
	items := make([]attr.Value, 0, len(policyObjects))
	outputObjects := make([]map[string]interface{}, 0, len(policyObjects))
	for _, object := range policyObjects {
		policyId := responseString(object["PolicyId"])
		policyName := responseString(object["PolicyName"])
		if idsFilterConfigured {
			if _, ok := idsMap[policyId]; !ok {
				continue
			}
		}
		if policyNameRegex != nil && !policyNameRegex.MatchString(policyName) {
			continue
		}

		priority, err := responseInt64(object["Priority"])
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: converting Priority", policiesDataSourceTypeName),
				err.Error(),
			)
			return
		}

		ids = append(ids, policyId)
		names = append(names, types.StringValue(policyName))
		policyObject := map[string]attr.Value{
			"comment":     stringValueOrNull(object["Comment"]),
			"id":          types.StringValue(policyId),
			"instance_id": types.StringValue(instanceId),
			"policy_id":   types.StringValue(policyId),
			"policy_name": types.StringValue(policyName),
			"priority":    types.Int64Value(priority),
		}
		objValue, diags := types.ObjectValue(policiesObjectAttrTypes, policyObject)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		items = append(items, objValue)
		outputObjects = append(outputObjects, map[string]interface{}{
			"comment":     object["Comment"],
			"id":          policyId,
			"instance_id": instanceId,
			"policy_id":   policyId,
			"policy_name": object["PolicyName"],
			"priority":    priority,
		})
	}

	idsList, diags := types.ListValue(types.StringType, stringSliceToValues(ids))
	resp.Diagnostics.Append(diags...)
	namesList, diags := types.ListValue(types.StringType, names)
	resp.Diagnostics.Append(diags...)
	policiesList, diags := types.ListValue(types.ObjectType{AttrTypes: policiesObjectAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := config
	state.Id = types.StringValue(helper.DataResourceIdHash(ids))
	state.Ids = idsList
	state.Names = namesList
	state.Policies = policiesList

	if err := helper.DataResourceWriteOutputFile(state.OutputFile, outputObjects); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: writing output_file", policiesDataSourceTypeName),
			err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
