package apig

import (
	"context"
	"fmt"
	"regexp"
	"strconv"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const policyAttachmentsTypeName = "alicloud_apig_policy_attachments"

var (
	_ datasource.DataSource              = &policyAttachmentsDataSource{}
	_ datasource.DataSourceWithConfigure = &policyAttachmentsDataSource{}
)

func NewPolicyAttachmentsDataSource() datasource.DataSource {
	return &policyAttachmentsDataSource{}
}

type policyAttachmentsDataSource struct {
	fwadapt.DataSourceBase
}

type policyAttachmentsModel struct {
	Ids                types.List   `tfsdk:"ids"`
	NameRegex          types.String `tfsdk:"name_regex"`
	GatewayId          types.String `tfsdk:"gateway_id"`
	EnvironmentId      types.String `tfsdk:"environment_id"`
	AttachResourceId   types.String `tfsdk:"attach_resource_id"`
	AttachResourceType types.String `tfsdk:"attach_resource_type"`
	OutputFile         types.String `tfsdk:"output_file"`
	Id                 types.String `tfsdk:"id"`
	Attachments        types.List   `tfsdk:"attachments"`
}

var policyAttachmentsAttrTypes = map[string]attr.Type{
	"id":                   types.StringType,
	"policy_attachment_id": types.StringType,
	"policy_id":            types.StringType,
	"gateway_id":           types.StringType,
	"environment_id":       types.StringType,
	"attach_resource_id":   types.StringType,
	"attach_resource_type": types.StringType,
}

func (d *policyAttachmentsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = policyAttachmentsTypeName
}

func (d *policyAttachmentsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the APIG Policy Attachments of the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of Policy Attachment IDs.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by policy name.",
			},
			"gateway_id": schema.StringAttribute{
				Optional:    true,
				Description: "The gateway ID to which the policies are attached.",
			},
			"environment_id": schema.StringAttribute{
				Optional:    true,
				Description: "The environment ID to which the policies are attached.",
			},
			"attach_resource_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the attached resource.",
			},
			"attach_resource_type": schema.StringAttribute{
				Optional: true,
				Description: "The type of the attached resource. Valid values: `Domain`, `Gateway`, `GatewayRoute`, `GatewayService`, " +
					"`HttpApi`, `Operation`, `Route`, `Service`, `ServicePort`, `LLMApi`.",
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "File name where to save the data source results.",
			},
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, which is derived from the query condition.",
			},
			"attachments": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: policyAttachmentsAttrTypes},
				Description: "A list of Policy Attachments. Each element contains the following attributes:",
			},
		},
	}
}

func (d *policyAttachmentsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config policyAttachmentsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// APIG has no ListPolicyAttachments API: the attachment list is read
	// through ListPolicies with withAttachments=true, and each attachment
	// entry is flattened from items[*].attachments[*]. Only withAttachments
	// and gatewayId are sent server-side: the other ListPolicies filters act
	// on the policy's own fields and would exclude policies whose mounts were
	// created through CreatePolicyAttachment, so they are applied locally
	// against each attachment entry instead.
	query := map[string]*string{
		"withAttachments": helper.StringPointer("true"),
		// Request an explicit page size so the walk termination compares
		// against a value this data source chose, not the undocumented
		// server default.
		"pageSize": helper.StringPointer(strconv.Itoa(helper.PageSizeLarge)),
	}
	if v := config.GatewayId.ValueString(); !config.GatewayId.IsNull() && !config.GatewayId.IsUnknown() && v != "" {
		query["gatewayId"] = helper.StringPointer(v)
	}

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

	var nameRegex *regexp.Regexp
	if v := config.NameRegex.ValueString(); !config.NameRegex.IsNull() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", policyAttachmentsTypeName),
				err.Error(),
			)
			return
		}
		nameRegex = compiled
	}

	action := "/v1/policies"
	rawItems := make([]interface{}, 0)
	query["pageNumber"] = helper.StringPointer("1")
	// The filters are applied locally, so every page of the policy list has
	// to be visited; the walk follows the same pattern as the other APIG
	// data sources: iterate until a page short of the requested page size is
	// returned, without a hard page cap that would silently truncate lists
	// beyond 100 pages.
	for {
		// The list dispatches through RoaGetNoRetry so the retry policy — not
		// the SDK — owns the retry decision, and the closure entry check
		// dispatches no further list requests once the context is done (the
		// ROA client has no request-level context).
		response, err := helper.RetryWithPolicy(ctx, policyAttachmentTimeout, policyAttachmentReadPolicy, func() (map[string]interface{}, error) {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return d.Meta().RoaGetNoRetry("APIG", "2024-03-27", action, query, nil, nil)
		})
		logs.AddDebug(action, response, query)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling ListPolicies", policyAttachmentsTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, policyAttachmentsTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}

		pageRaw, err := jsonpath.Get("$.data.items[*]", response)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: reading $.data.items[*]", policyAttachmentsTypeName),
				errs.WrapErrorf(err, errs.FailedGetAttributeMsg, policyAttachmentsTypeName, "$.data.items[*]", response).Error(),
			)
			return
		}
		page := convert.ConvertToInterfaceArray(pageRaw)
		rawItems = append(rawItems, page...)
		if len(page) < helper.PageSizeLarge {
			break
		}
		pageNumber, err := strconv.Atoi(*query["pageNumber"])
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: parsing pageNumber", policyAttachmentsTypeName),
				err.Error(),
			)
			return
		}
		query["pageNumber"] = helper.StringPointer(strconv.Itoa(pageNumber + 1))
	}

	ids := make([]string, 0)
	items := make([]attr.Value, 0)
	objects := make([]map[string]interface{}, 0)

	// name_regex matches the policy's own name, but a ListPolicies list item
	// can carry an empty name: the policies data source resolves such items
	// through DescribeApigPolicy before matching. The same fallback applies
	// here — without it an unnamed policy is skipped together with all of
	// its attachments and the filtered result collapses to empty. A detail
	// lookup that fails for any reason other than the policy's absence fails
	// the whole Read instead, per policyAttachmentsLookupName.
	var policyService *Service
	if nameRegex != nil {
		policyService = NewService(d.Meta())
	}

	for _, raw := range convert.ConvertToInterfaceArray(rawItems) {
		object, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		policyId := fmt.Sprint(object["policyId"])
		policyName, _ := object["name"].(string)
		if nameRegex != nil && policyName == "" {
			detail, lookupErr := policyService.DescribeApigPolicy(policyId)
			resolved, lookupDiags := policyAttachmentsLookupName(policyId, policyName, detail, lookupErr)
			if lookupDiags.HasError() {
				resp.Diagnostics.Append(lookupDiags...)
				return
			}
			policyName = resolved
		}

		if nameRegex != nil && !nameRegex.MatchString(policyName) {
			continue
		}

		for _, attachmentRaw := range convert.ConvertToInterfaceArray(object["attachments"]) {
			attachment, ok := attachmentRaw.(map[string]interface{})
			if !ok {
				continue
			}
			policyAttachmentId := fmt.Sprint(attachment["policyAttachmentId"])
			attachResourceId := policyAttachmentAttachResourceId(attachment)

			// The server-side filters may not restrict the attachments array
			// itself, so the query conditions are re-applied locally.
			if v := config.GatewayId.ValueString(); !config.GatewayId.IsNull() && v != "" &&
				fmt.Sprint(attachment["gatewayId"]) != v {
				continue
			}
			// The API documents a "*" environmentId on attachment entries
			// whose mount is not environment-scoped; such entries apply to
			// every environment and pass the filter.
			if v := config.EnvironmentId.ValueString(); !config.EnvironmentId.IsNull() && v != "" {
				environmentId := fmt.Sprint(attachment["environmentId"])
				if environmentId != v && environmentId != "*" {
					continue
				}
			}
			if v := config.AttachResourceType.ValueString(); !config.AttachResourceType.IsNull() && v != "" &&
				fmt.Sprint(attachment["attachResourceType"]) != v {
				continue
			}
			if v := config.AttachResourceId.ValueString(); !config.AttachResourceId.IsNull() && v != "" &&
				!policyAttachmentHasAttachResource(attachment, v) {
				continue
			}
			if len(idsMap) > 0 {
				if _, ok := idsMap[policyAttachmentId]; !ok {
					continue
				}
			}

			ids = append(ids, policyAttachmentId)
			objects = append(objects, map[string]interface{}{
				"id":                   policyAttachmentId,
				"policy_attachment_id": policyAttachmentId,
				"policy_id":            policyId,
				"gateway_id":           attachment["gatewayId"],
				"environment_id":       attachment["environmentId"],
				"attach_resource_id":   attachResourceId,
				"attach_resource_type": attachment["attachResourceType"],
			})
			items = append(items, types.ObjectValueMust(policyAttachmentsAttrTypes, map[string]attr.Value{
				"id":                   types.StringValue(policyAttachmentId),
				"policy_attachment_id": types.StringValue(policyAttachmentId),
				"policy_id":            types.StringValue(policyId),
				"gateway_id":           policyAttachmentString(attachment["gatewayId"]),
				"environment_id":       policyAttachmentString(attachment["environmentId"]),
				"attach_resource_id":   policyAttachmentString(attachResourceId),
				"attach_resource_type": policyAttachmentString(attachment["attachResourceType"]),
			}))
		}
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	attachments, diags := types.ListValue(types.ObjectType{AttrTypes: policyAttachmentsAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := config
	state.Id = types.StringValue(helper.DataResourceIdHash(ids))
	state.Ids = idsList
	state.Attachments = attachments

	if err := helper.DataResourceWriteOutputFile(state.OutputFile, objects); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: writing output_file", policyAttachmentsTypeName),
			err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// policyAttachmentsLookupName resolves the name a name_regex filter matches
// for a policy whose ListPolicies item omitted it, from the
// DescribeApigPolicy detail lookup. The lookup's failure mode decides the
// outcome: an error other than the policy's absence — a 403, for instance —
// fails the Read naming the policy ID, because with the name unknown the
// regex could only be applied by dropping the policy's attachments, which
// would make for_each consumers plan their deletion. An absent policy has no
// name to recover, while a successful lookup that still carries no name
// means the policy is genuinely unnamed: in both of those cases the empty
// name reaches the regex, so a pattern that does not match the empty string
// skips the policy as an honest filter result rather than a swallowed
// lookup failure.
func policyAttachmentsLookupName(policyId, name string, detail map[string]interface{}, lookupErr error) (string, diag.Diagnostics) {
	if lookupErr != nil && !errs.NotFoundError(lookupErr) {
		return name, diag.Diagnostics{diag.NewErrorDiagnostic(
			fmt.Sprintf("Reading %s: describing policy %s to resolve its name for name_regex", policyAttachmentsTypeName, policyId),
			lookupErr.Error(),
		)}
	}
	if lookupErr == nil {
		if n, ok := detail["name"].(string); ok {
			return n, nil
		}
	}
	return name, nil
}

// policyAttachmentAttachResourceId resolves the single attached resource ID
// of an attachment: the schema exposes both attachResourceId and
// attachResourceIds; the singular field wins, otherwise the first entry of
// the list is used.
func policyAttachmentAttachResourceId(attachment map[string]interface{}) string {
	if v, ok := attachment["attachResourceId"].(string); ok && v != "" {
		return v
	}
	for _, raw := range convert.ConvertToInterfaceArray(attachment["attachResourceIds"]) {
		if v := fmt.Sprint(raw); v != "" {
			return v
		}
	}
	return ""
}

// policyAttachmentHasAttachResource reports whether the attachment targets
// the given resource ID, through either the singular or the list field.
func policyAttachmentHasAttachResource(attachment map[string]interface{}, id string) bool {
	if v, ok := attachment["attachResourceId"].(string); ok && v == id {
		return true
	}
	for _, raw := range convert.ConvertToInterfaceArray(attachment["attachResourceIds"]) {
		if fmt.Sprint(raw) == id {
			return true
		}
	}
	return false
}
