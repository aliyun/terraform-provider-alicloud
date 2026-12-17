package hbr

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/datasource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const protectedResourcesTypeName = "alicloud_hbr_protected_resources"

var (
	_ datasource.DataSource              = &protectedResourcesDataSource{}
	_ datasource.DataSourceWithConfigure = &protectedResourcesDataSource{}
)

func NewProtectedResourcesDataSource() datasource.DataSource {
	return &protectedResourcesDataSource{}
}

type protectedResourcesDataSource struct {
	fwadapt.DataSourceBase
}

type protectedResourcesModel struct {
	Id          types.String            `tfsdk:"id"`
	SourceType  types.String            `tfsdk:"source_type"`
	ResourceId  types.String            `tfsdk:"resource_id"`
	HasSnapshot types.Bool              `tfsdk:"has_snapshot"`
	TotalCount  types.Int64             `tfsdk:"total_count"`
	Resources   []protectedResourceItem `tfsdk:"resources"`
	Timeouts    timeouts.Value          `tfsdk:"timeouts"`
}

type protectedResourceItem struct {
	ProtectedResourceId types.String `tfsdk:"protected_resource_id"`
	SourceType          types.String `tfsdk:"source_type"`
	ResourceId          types.String `tfsdk:"resource_id"`
	ResourceOwnerId     types.Int64  `tfsdk:"resource_owner_id"`
	CreatedByProduct    types.String `tfsdk:"created_by_product"`
	SnapshotCount       types.Int64  `tfsdk:"snapshot_count"`
	ProtectedDataSize   types.Int64  `tfsdk:"protected_data_size"`
	ResourceRegionId    types.String `tfsdk:"resource_region_id"`
	BackupPlanCount     types.Int64  `tfsdk:"backup_plan_count"`
}

var protectedResourceObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"protected_resource_id": types.StringType,
	"source_type":           types.StringType,
	"resource_id":           types.StringType,
	"resource_owner_id":     types.Int64Type,
	"created_by_product":    types.StringType,
	"snapshot_count":        types.Int64Type,
	"protected_data_size":   types.Int64Type,
	"resource_region_id":    types.StringType,
	"backup_plan_count":     types.Int64Type,
}}

func (d *protectedResourcesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = protectedResourcesTypeName
}

func (d *protectedResourcesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the HBR protected resources of the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the filters so that it stays stable across refreshes.",
			},
			"source_type": schema.StringAttribute{
				Optional:    true,
				Description: "The backup source type used to filter the protected resources, e.g. `CPFS`. The value is sent to the server as the `SourceType` parameter and is also applied on the provider side, so a server that ignores the parameter cannot widen the result.",
				Validators: []validator.String{
					stringvalidator.OneOf("ECS_FILE", "COMMON_FILE_SYSTEM", "COMMON_NAS", "File", "NAS", "OSS", "OTS", "UDM_ECS", "CPFS"),
				},
			},
			"resource_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the protected resource used to filter the results. When `source_type` is `CPFS`, the value is a CPFS file system ID. The value is sent to the server as the `ResourceId` parameter and is also applied on the provider side, so a server that ignores the parameter cannot widen the result.",
			},
			"has_snapshot": schema.BoolAttribute{
				Optional:    true,
				Description: "Filters protected resources by snapshot presence: true returns only resources with snapshots, false returns only resources without snapshots, and omission applies no snapshot-presence filter. The value is sent to the server as the `HasSnapshot` parameter and is also applied on the provider side.",
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The total number of protected resources that match the configured filters, including the provider-side filtering.",
			},
			"resources": schema.ListAttribute{
				Computed:    true,
				ElementType: protectedResourceObjectType,
				Description: "A list of protected resources that match the configured filters.",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx),
		},
	}
}

func (d *protectedResourcesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if !req.Config.Raw.IsFullyKnown() {
		if req.ClientCapabilities.DeferralAllowed {
			resp.Deferred = &datasource.Deferred{Reason: datasource.DeferredReasonDataSourceConfigUnknown}
		} else {
			resp.Diagnostics.AddError("Invalid configuration", "The data source configuration contains unknown values. Apply the configuration after all input values are known.")
		}
		return
	}

	var model protectedResourcesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	readTimeout, diags := model.Timeouts.Read(ctx, 5*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	deadline := time.Now().Add(readTimeout)
	ctx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()

	filters := map[string]interface{}{}
	if v := model.SourceType.ValueString(); v != "" {
		filters["SourceType"] = v
	}
	if v := model.ResourceId.ValueString(); v != "" {
		filters["ResourceId"] = v
	}
	if !model.HasSnapshot.IsNull() && !model.HasSnapshot.IsUnknown() {
		filters["HasSnapshot"] = model.HasSnapshot.ValueBool()
	}

	items, _, err := listProtectedResources(ctx, d.Meta(), filters, deadline)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListProtectedResources", protectedResourcesTypeName),
			err.Error(),
		)
		return
	}

	resources := make([]protectedResourceItem, 0, len(items))
	for _, item := range items {
		if v := model.SourceType.ValueString(); v != "" && hbrString(item, "SourceType") != v {
			continue
		}
		if v := model.ResourceId.ValueString(); v != "" && hbrString(item, "ResourceId") != v {
			continue
		}
		if !model.HasSnapshot.IsNull() && !model.HasSnapshot.IsUnknown() {
			snapshotCount := hbrInt64(item, "SnapshotCount")
			hasSnapshot := !snapshotCount.IsNull() && snapshotCount.ValueInt64() > 0
			if hasSnapshot != model.HasSnapshot.ValueBool() {
				continue
			}
		}
		resources = append(resources, protectedResourceFromApi(item))
	}

	model.Id = types.StringValue(protectedResourcesDataSourceId(model.SourceType.ValueString(), model.ResourceId.ValueString(), model.HasSnapshot))
	model.TotalCount = types.Int64Value(int64(len(resources)))
	model.Resources = resources
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func protectedResourcesDataSourceId(sourceType, resourceId string, hasSnapshot types.Bool) string {
	parts := []string{protectedResourcesTypeName, sourceType, resourceId}
	if !hasSnapshot.IsNull() {
		parts = append(parts, strconv.FormatBool(hasSnapshot.ValueBool()))
	}
	return strings.Join(parts, ":")
}

func listProtectedResources(ctx context.Context, client *connectivity.AliyunClient, filters map[string]interface{}, deadline time.Time) ([]map[string]interface{}, types.Int64, error) {
	request := make(map[string]interface{}, len(filters)+2)
	for k, v := range filters {
		request[k] = v
	}
	request["MaxResults"] = helper.PageSizeLarge

	action := "ListProtectedResources"
	out := make([]map[string]interface{}, 0)
	totalCount := types.Int64Null()
	nextToken := ""
	for page := 1; ; page++ {
		if page > hbrListMaxPages {
			return nil, types.Int64Null(), fmt.Errorf("ListProtectedResources exceeded %d pages; the result set is too large or the pagination token is cycling", hbrListMaxPages)
		}
		if err := ctx.Err(); err != nil {
			return nil, types.Int64Null(), err
		}
		if nextToken != "" {
			request["NextToken"] = nextToken
		}
		response, err := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return client.RpcPostWithContextUseNumber(ctx, "hbr", "2017-09-08", action, nil, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return nil, types.Int64Null(), err
		}

		if v, ok := response["TotalCount"]; ok {
			totalCount = hbrInt64Value(v)
		}
		pageItems, err := hbrListPage(response, action, "ProtectedResources")
		if err != nil {
			return nil, types.Int64Null(), err
		}
		out = append(out, pageItems...)

		next, err := hbrListNextToken(response, action)
		if err != nil {
			return nil, types.Int64Null(), err
		}
		if next == "" {
			break
		}
		if next == nextToken {
			return nil, types.Int64Null(), fmt.Errorf("ListProtectedResources returned the same NextToken twice; refusing to return a silently truncated list")
		}
		nextToken = next
	}
	return out, totalCount, nil
}

func protectedResourceFromApi(item map[string]interface{}) protectedResourceItem {
	return protectedResourceItem{
		ProtectedResourceId: hbrStringValue(item, "ProtectedResourceId"),
		SourceType:          hbrStringValue(item, "SourceType"),
		ResourceId:          hbrStringValue(item, "ResourceId"),
		ResourceOwnerId:     hbrInt64(item, "ResourceOwnerId"),
		CreatedByProduct:    hbrStringValue(item, "CreatedByProduct"),
		SnapshotCount:       hbrInt64(item, "SnapshotCount"),
		ProtectedDataSize:   hbrInt64(item, "ProtectedDataSize"),
		ResourceRegionId:    hbrStringValue(item, "ResourceRegionId"),
		BackupPlanCount:     hbrInt64(item, "BackupPlanCount"),
	}
}
