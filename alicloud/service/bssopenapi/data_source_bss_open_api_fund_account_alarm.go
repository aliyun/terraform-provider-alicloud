package bssopenapi

import (
	"context"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	bssFundAccountAlarmDataSourceTypeName = "alicloud_bss_open_api_fund_account_alarm"
	bssFundAccountAlarmReadBudget         = 10 * time.Minute
)

var (
	_ datasource.DataSource              = &bssFundAccountAlarmDataSource{}
	_ datasource.DataSourceWithConfigure = &bssFundAccountAlarmDataSource{}
)

// NewBssOpenApiFundAccountAlarmDataSource returns the fund account
// low-available-amount alarm data source.
func NewBssOpenApiFundAccountAlarmDataSource() datasource.DataSource {
	return &bssFundAccountAlarmDataSource{}
}

type bssFundAccountAlarmDataSource struct {
	fwadapt.DataSourceBase
}

type bssFundAccountAlarmDataSourceModel struct {
	Id              types.String `tfsdk:"id"`
	FundAccountId   types.Int64  `tfsdk:"fund_account_id"`
	AlarmEnabled    types.Bool   `tfsdk:"alarm_enabled"`
	ThresholdAmount types.String `tfsdk:"threshold_amount"`
}

func (d *bssFundAccountAlarmDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = bssFundAccountAlarmDataSourceTypeName
}

func (d *bssFundAccountAlarmDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides the Bss Open Api Fund Account Alarm of one fund account, which is the low-available-amount alarm of that account.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source. It is the fund account ID whose alarm state is read, or `owner` when the data source reads the fund account owned by the calling account.",
			},
			"fund_account_id": schema.Int64Attribute{
				Optional:    true,
				Description: "The ID of the fund account whose alarm state is read. When omitted, the service returns the alarm state of the fund account owned by the calling account.",
			},
			"alarm_enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the low-available-amount alarm is enabled on the fund account. The value is `false` when no alarm is configured or the alarm has been cancelled; the data source still returns instead of failing, so it can also be used to check whether an alarm exists.",
			},
			"threshold_amount": schema.StringAttribute{
				Computed:    true,
				Description: "The available amount that triggers the alarm, as returned by the service. It is null when no alarm is configured.",
			},
		},
	}
}

func (d *bssFundAccountAlarmDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	// A configuration that still carries unknown values cannot be turned into a
	// complete request: the fund account address below treats an unknown value
	// as the owner address, so the read would answer a different question than
	// the one asked.
	if !req.Config.Raw.IsFullyKnown() {
		if req.ClientCapabilities.DeferralAllowed {
			resp.Deferred = &datasource.Deferred{Reason: datasource.DeferredReasonDataSourceConfigUnknown}
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the configuration is not known yet", bssFundAccountAlarmDataSourceTypeName),
			"The configuration still contains unknown values, so the fund account to read cannot be addressed. Apply the configuration that defines them and read the data source again.",
		)
		return
	}

	var model bssFundAccountAlarmDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, bssFundAccountAlarmReadBudget)
	defer cancel()

	owner := model.FundAccountId.IsNull() || model.FundAccountId.IsUnknown()
	fundAccountId := int64(0)
	if !owner {
		fundAccountId = model.FundAccountId.ValueInt64()
	}
	enabled, threshold, err := getBssOpenApiFundAccountAlarm(ctx, d.Meta(), bssFundAccountAlarmDataSourceTypeName, fundAccountId, owner)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetFundAccountLowAvailableAmountAlarm", bssFundAccountAlarmDataSourceTypeName),
			err.Error(),
		)
		return
	}

	// A cancelled or expired read must not return a partial result to state.
	if ctxErr := ctx.Err(); ctxErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the read was cancelled or ran out of time", bssFundAccountAlarmDataSourceTypeName),
			ctxErr.Error(),
		)
		return
	}

	if owner {
		model.Id = types.StringValue(bssFundAccountAlarmOwnerID)
	} else {
		model.Id = types.StringValue(fmt.Sprintf("%d", fundAccountId))
	}
	model.AlarmEnabled = types.BoolValue(enabled)
	if enabled && threshold != "" {
		model.ThresholdAmount = types.StringValue(threshold)
	} else {
		model.ThresholdAmount = types.StringNull()
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
