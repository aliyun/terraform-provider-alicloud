package cdn

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The data source wraps the read-only CDN DescribeDomainVerifyData API: it
// exposes the TXT ownership-verification record (host record and record
// value) that the CDN console asks for when a domain is added for the first
// time, so the record can be created through the alicloud_alidns_record
// resource instead of by hand. It has no lifecycle of its own: the query
// result is written to state only, so the type must stay a data source and
// never become a resource.
var (
	_ datasource.DataSource              = &cdnDomainVerifyDataDataSource{}
	_ datasource.DataSourceWithConfigure = &cdnDomainVerifyDataDataSource{}
)

const (
	cdnDomainVerifyDataTypeName = "alicloud_cdn_domain_verify_data"
	cdnDomainVerifyDataAction   = "DescribeDomainVerifyData"
	// The read is a fast single-object query; the budget only needs to cover
	// the throttling and transient-retry backoffs of DefaultReadPolicy.
	cdnDomainVerifyDataTimeout = 5 * time.Minute
)

// cdnDomainVerifyDataRetryCodes lists the transient 400 busy codes that the
// CDN surface can answer this query with. DefaultReadPolicy only retries
// throttling and 5xx infra classes, so these business-coded busy responses
// would fail the read on first hit; the legacy SDKv2 reads of this package
// already retry FlowControlError/ServiceBusy (resource_alicloud_cdn_domain_
// config.go), and the surface declaration adds InternalException/SystemBusy.
// Registered via WithExtraCodes they are retried within the same read budget.
var cdnDomainVerifyDataRetryCodes = []string{"FlowControlError", "InternalException", "ServiceBusy", "SystemBusy"}

func NewCdnDomainVerifyDataDataSource() datasource.DataSource {
	return &cdnDomainVerifyDataDataSource{}
}

type cdnDomainVerifyDataDataSource struct {
	fwadapt.DataSourceBase
}

type cdnDomainVerifyDataModel struct {
	DomainName         types.String `tfsdk:"domain_name"`
	GlobalResourcePlan types.String `tfsdk:"global_resource_plan"`
	Id                 types.String `tfsdk:"id"`
	OutputFile         types.String `tfsdk:"output_file"`
	RootDomain         types.String `tfsdk:"root_domain"`
	VerifyKey          types.String `tfsdk:"verify_key"`
	VerifyCode         types.String `tfsdk:"verify_code"`
}

func (d *cdnDomainVerifyDataDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = cdnDomainVerifyDataTypeName
}

func (d *cdnDomainVerifyDataDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the TXT ownership-verification record of a domain that is being added to Alibaba Cloud CDN for the first time, by calling the DescribeDomainVerifyData API. " +
			"Combine `root_domain`, `verify_key` and `verify_code` with the `alicloud_alidns_record` resource to create the DNS TXT record that proves domain ownership.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:    true,
				Description: "The accelerated domain name to query. Only a single domain name is supported.",
			},
			"global_resource_plan": schema.StringAttribute{
				Optional: true,
				Description: "Specifies whether to enable the global resource plan for the domain. Valid values: `on` (enabled) and `off` (not enabled). " +
					"Leave it unset to follow the default behavior of the API.",
				Validators: []validator.String{
					stringvalidator.OneOf("on", "off"),
				},
			},
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, a hash of the query request.",
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "The local path where the verification data is saved in JSON format.",
			},
			"root_domain": schema.StringAttribute{
				Computed:    true,
				Description: "The root domain of the accelerated domain. It is the DNS zone under which the TXT verification record must be created.",
			},
			"verify_key": schema.StringAttribute{
				Computed:    true,
				Description: "The host record (RR) of the TXT verification record.",
			},
			"verify_code": schema.StringAttribute{
				Computed:    true,
				Description: "The record value of the TXT verification record.",
			},
		},
	}
}

func (d *cdnDomainVerifyDataDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state cdnDomainVerifyDataModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	request := map[string]interface{}{
		"DomainName": state.DomainName.ValueString(),
		"RegionId":   d.Meta().RegionId,
	}
	if !state.GlobalResourcePlan.IsNull() && !state.GlobalResourcePlan.IsUnknown() {
		request["GlobalResourcePlan"] = state.GlobalResourcePlan.ValueString()
	}

	client := d.Meta()
	response, err := helper.RetryWithPolicy(ctx, cdnDomainVerifyDataTimeout,
		helper.DefaultReadPolicy().WithExtraCodes(cdnDomainVerifyDataRetryCodes...),
		func() (map[string]interface{}, error) {
			return client.RpcGetWithContext(ctx, "Cdn", "2018-05-10", cdnDomainVerifyDataAction, request, nil)
		})
	logs.AddDebug(cdnDomainVerifyDataAction, response, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", cdnDomainVerifyDataTypeName, cdnDomainVerifyDataAction),
			errs.WrapErrorf(err, errs.DataDefaultErrorMsg, cdnDomainVerifyDataTypeName, cdnDomainVerifyDataAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	content, _ := response["Content"].(map[string]interface{})
	if content == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing %s", cdnDomainVerifyDataTypeName, cdnDomainVerifyDataAction),
			fmt.Sprintf("%s: no verification data is returned for domain %s", cdnDomainVerifyDataTypeName, state.DomainName.ValueString()),
		)
		return
	}
	// The wire keys really are mixed-case (RootDomain is PascalCase while
	// verifyKey/verifyCode are camelCase); both the API schema and live
	// responses agree on this. Check the assertions and the values anyway:
	// an API structure change must surface as an error here, not as empty
	// strings that silently flow into the TXT record.
	rootDomain, okRoot := content["RootDomain"].(string)
	verifyKey, okKey := content["verifyKey"].(string)
	verifyCode, okCode := content["verifyCode"].(string)
	if !okRoot || !okKey || !okCode || rootDomain == "" || verifyKey == "" || verifyCode == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing %s", cdnDomainVerifyDataTypeName, cdnDomainVerifyDataAction),
			fmt.Sprintf("%s: incomplete verification data is returned for domain %s: %#v", cdnDomainVerifyDataTypeName, state.DomainName.ValueString(), content),
		)
		return
	}

	state.RootDomain = types.StringValue(rootDomain)
	state.VerifyKey = types.StringValue(verifyKey)
	state.VerifyCode = types.StringValue(verifyCode)
	state.Id = types.StringValue(helper.DataResourceIdHash(cdnDomainVerifyDataIdParts(request)))

	// Write output_file before the state reaches the response, matching the
	// sibling data sources: a write failure then surfaces before State.Set
	// instead of after it. DataResourceWriteOutputFile already skips an
	// unset/empty path.
	if err := helper.DataResourceWriteOutputFile(state.OutputFile, []map[string]interface{}{{
		"DomainName": state.DomainName.ValueString(),
		"RootDomain": rootDomain,
		"verifyKey":  verifyKey,
		"verifyCode": verifyCode,
	}}); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: writing output_file", cdnDomainVerifyDataTypeName),
			err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// cdnDomainVerifyDataIdParts builds the stable request fingerprint that the
// data source ID hashes: every key of the request, sorted, so the same query
// always produces the same ID and future request keys cannot be missed.
func cdnDomainVerifyDataIdParts(request map[string]interface{}) []string {
	keys := make([]string, 0, len(request))
	for key := range request {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, fmt.Sprintf("%s=%v", key, request[key]))
	}
	return parts
}
