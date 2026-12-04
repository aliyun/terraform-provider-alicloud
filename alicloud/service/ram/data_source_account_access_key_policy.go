package ram

import (
	"context"
	"fmt"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &accountAccessKeyPolicyDataSource{}
	_ datasource.DataSourceWithConfigure = &accountAccessKeyPolicyDataSource{}
)

func NewAccountAccessKeyPolicyDataSource() datasource.DataSource {
	return &accountAccessKeyPolicyDataSource{}
}

type accountAccessKeyPolicyDataSource struct {
	fwadapt.DataSourceBase
}

type accountAccessKeyPolicyDataSourceModel struct {
	Id              types.String `tfsdk:"id"`
	AccessKeyPolicy types.String `tfsdk:"access_key_policy"`
}

func (d *accountAccessKeyPolicyDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = accountAccessKeyPolicyTypeName
}

func (d *accountAccessKeyPolicyDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides the account-level network access restriction policy for permanent AccessKeys of the Alibaba " +
			"Cloud account; STS tokens and documented service exclusions are outside its scope. This data source is a pure " +
			"read and takes no arguments; it always reads the policy of the account the provider is configured for.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The Alibaba Cloud account ID.",
			},
			"access_key_policy": schema.StringAttribute{
				Computed: true,
				Description: "The account-level network access restriction policy, in JSON format, as returned by " +
					"GetAccessKeyPolicyForAccount. It is an empty string when no account-level policy is configured.",
			},
		},
	}
}

func (d *accountAccessKeyPolicyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	accountId, err := d.Meta().AccountId()
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: resolving the account ID", accountAccessKeyPolicyTypeName),
			errs.WrapErrorf(err, "Reading %s: resolving the account ID", accountAccessKeyPolicyTypeName).Error(),
		)
		return
	}

	policy, exists, err := getAccountAccessKeyPolicy(ctx, d.Meta())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetAccessKeyPolicyForAccount", accountAccessKeyPolicyTypeName),
			errs.WrapErrorf(err, errs.DataDefaultErrorMsg, accountAccessKeyPolicyTypeName, "GetAccessKeyPolicyForAccount", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if !exists {
		// No account-level policy is configured. Represent that as an empty
		// string rather than failing, so callers can distinguish it from a
		// configured policy.
		policy = ""
	}

	state := accountAccessKeyPolicyDataSourceModel{
		Id:              types.StringValue(accountId),
		AccessKeyPolicy: types.StringValue(policy),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
