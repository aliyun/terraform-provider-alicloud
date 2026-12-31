package esa

import (
	"context"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	waitingRoomPreviewPageTypeName = "alicloud_esa_waiting_room_preview_page"
	waitingRoomPreviewPageAction   = "GetWaitingRoomPreviewPage"
	waitingRoomPreviewPageTimeout  = 5 * time.Minute
)

var (
	_ datasource.DataSource              = &waitingRoomPreviewPageDataSource{}
	_ datasource.DataSourceWithConfigure = &waitingRoomPreviewPageDataSource{}
)

func NewWaitingRoomPreviewPageDataSource() datasource.DataSource {
	return &waitingRoomPreviewPageDataSource{}
}

type waitingRoomPreviewPageDataSource struct {
	fwadapt.DataSourceBase
}

type waitingRoomPreviewPageModel struct {
	CustomPageHtml types.String `tfsdk:"custom_page_html"`
	Id             types.String `tfsdk:"id"`
	PageUrl        types.String `tfsdk:"page_url"`
}

func (d *waitingRoomPreviewPageDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = waitingRoomPreviewPageTypeName
}

func (d *waitingRoomPreviewPageDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source queries the preview page link of an ESA waiting room custom page by calling the GetWaitingRoomPreviewPage API.",
		Attributes: map[string]schema.Attribute{
			"custom_page_html": schema.StringAttribute{
				Required:    true,
				Description: "The content of the user-defined waiting room page. It must be non-empty and base64-encoded. The value is sent as a query parameter, so very large page content may exceed URL length limits.",
			},
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the query request.",
			},
			"page_url": schema.StringAttribute{
				Computed:    true,
				Description: "The preview page link of the waiting room. A new link is generated on every read.",
			},
		},
	}
}

func (d *waitingRoomPreviewPageDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state waitingRoomPreviewPageModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	request := map[string]interface{}{
		"CustomPageHtml": state.CustomPageHtml.ValueString(),
	}

	client := d.Meta()
	response, err := helper.RetryWithPolicy(ctx, waitingRoomPreviewPageTimeout,
		helper.DefaultReadPolicy().WithExtraCodes("InternalException"),
		func() (map[string]interface{}, error) {
			return client.RpcGetWithContext(ctx, "ESA", "2024-09-10", waitingRoomPreviewPageAction, request, nil)
		})
	logs.AddDebug(waitingRoomPreviewPageAction, response, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", waitingRoomPreviewPageTypeName, waitingRoomPreviewPageAction),
			errs.WrapErrorf(err, errs.DataDefaultErrorMsg, waitingRoomPreviewPageTypeName, waitingRoomPreviewPageAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	pageUrl, ok := response["PageUrl"].(string)
	if !ok || pageUrl == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing %s", waitingRoomPreviewPageTypeName, waitingRoomPreviewPageAction),
			fmt.Sprintf("%s: no PageUrl is returned by %s", waitingRoomPreviewPageTypeName, waitingRoomPreviewPageAction),
		)
		return
	}

	state.PageUrl = types.StringValue(pageUrl)
	state.Id = types.StringValue(helper.DataResourceIdHash([]string{waitingRoomPreviewPageAction, "CustomPageHtml", state.CustomPageHtml.ValueString()}))
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
