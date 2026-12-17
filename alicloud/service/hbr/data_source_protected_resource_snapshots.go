package hbr

import (
	"context"
	"fmt"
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

const protectedResourceSnapshotsTypeName = "alicloud_hbr_protected_resource_snapshots"

var (
	_ datasource.DataSource              = &protectedResourceSnapshotsDataSource{}
	_ datasource.DataSourceWithConfigure = &protectedResourceSnapshotsDataSource{}
)

func NewProtectedResourceSnapshotsDataSource() datasource.DataSource {
	return &protectedResourceSnapshotsDataSource{}
}

type protectedResourceSnapshotsDataSource struct {
	fwadapt.DataSourceBase
}

type protectedResourceSnapshotsModel struct {
	Id                  types.String      `tfsdk:"id"`
	SourceType          types.String      `tfsdk:"source_type"`
	ProtectedResourceId types.String      `tfsdk:"protected_resource_id"`
	VaultId             types.String      `tfsdk:"vault_id"`
	Ids                 types.List        `tfsdk:"ids"`
	Snapshots           []hbrSnapshotItem `tfsdk:"snapshots"`
	Timeouts            timeouts.Value    `tfsdk:"timeouts"`
}

type hbrSnapshotItem struct {
	SnapshotId        types.String `tfsdk:"snapshot_id"`
	SnapshotHash      types.String `tfsdk:"snapshot_hash"`
	VaultId           types.String `tfsdk:"vault_id"`
	SourceType        types.String `tfsdk:"source_type"`
	Status            types.String `tfsdk:"status"`
	BackupType        types.String `tfsdk:"backup_type"`
	CreateTime        types.Int64  `tfsdk:"create_time"`
	CompleteTime      types.Int64  `tfsdk:"complete_time"`
	ExpireTime        types.Int64  `tfsdk:"expire_time"`
	Retention         types.Int64  `tfsdk:"retention"`
	Path              types.String `tfsdk:"path"`
	Paths             types.List   `tfsdk:"paths"`
	Include           types.String `tfsdk:"include"`
	Exclude           types.String `tfsdk:"exclude"`
	ClientId          types.String `tfsdk:"client_id"`
	InstanceId        types.String `tfsdk:"instance_id"`
	InstanceName      types.String `tfsdk:"instance_name"`
	TableName         types.String `tfsdk:"table_name"`
	PlanId            types.String `tfsdk:"plan_id"`
	JobId             types.String `tfsdk:"job_id"`
	ActualBytes       types.Int64  `tfsdk:"actual_bytes"`
	ActualItems       types.Int64  `tfsdk:"actual_items"`
	BytesTotal        types.Int64  `tfsdk:"bytes_total"`
	BytesDone         types.Int64  `tfsdk:"bytes_done"`
	ItemsTotal        types.Int64  `tfsdk:"items_total"`
	ItemsDone         types.Int64  `tfsdk:"items_done"`
	ProtectedDataSize types.Int64  `tfsdk:"protected_data_size"`
	StorageClass      types.String `tfsdk:"storage_class"`
}

var hbrSnapshotObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"snapshot_id":         types.StringType,
	"snapshot_hash":       types.StringType,
	"vault_id":            types.StringType,
	"source_type":         types.StringType,
	"status":              types.StringType,
	"backup_type":         types.StringType,
	"create_time":         types.Int64Type,
	"complete_time":       types.Int64Type,
	"expire_time":         types.Int64Type,
	"retention":           types.Int64Type,
	"path":                types.StringType,
	"paths":               types.ListType{ElemType: types.StringType},
	"include":             types.StringType,
	"exclude":             types.StringType,
	"client_id":           types.StringType,
	"instance_id":         types.StringType,
	"instance_name":       types.StringType,
	"table_name":          types.StringType,
	"plan_id":             types.StringType,
	"job_id":              types.StringType,
	"actual_bytes":        types.Int64Type,
	"actual_items":        types.Int64Type,
	"bytes_total":         types.Int64Type,
	"bytes_done":          types.Int64Type,
	"items_total":         types.Int64Type,
	"items_done":          types.Int64Type,
	"protected_data_size": types.Int64Type,
	"storage_class":       types.StringType,
}}

func (d *protectedResourceSnapshotsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = protectedResourceSnapshotsTypeName
}

func (d *protectedResourceSnapshotsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the backup snapshots of an HBR protected resource.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the filters so that it stays stable across refreshes.",
			},
			"source_type": schema.StringAttribute{
				Required:    true,
				Description: "The backup source type. It must match the source type of the protected resource, e.g. `CPFS`.",
				Validators: []validator.String{
					stringvalidator.OneOf("ECS_FILE", "COMMON_FILE_SYSTEM", "COMMON_NAS", "File", "NAS", "OSS", "CPFS"),
				},
			},
			"protected_resource_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the protected resource whose snapshots are queried, e.g. `pr-*`. It can be obtained from the `alicloud_hbr_protected_resources` data source.",
			},
			"vault_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the backup vault used to filter the snapshots. The value is sent to the server as the `VaultId` parameter.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of snapshot IDs to filter the results. When omitted, every matching snapshot is returned and this attribute lists the matched IDs. An explicitly empty list matches no snapshot.",
			},
			"snapshots": schema.ListAttribute{
				Computed:    true,
				ElementType: hbrSnapshotObjectType,
				Description: "A list of backup snapshots that match the configured filters.",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx),
		},
	}
}

func (d *protectedResourceSnapshotsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if !req.Config.Raw.IsFullyKnown() {
		if req.ClientCapabilities.DeferralAllowed {
			resp.Deferred = &datasource.Deferred{Reason: datasource.DeferredReasonDataSourceConfigUnknown}
		} else {
			resp.Diagnostics.AddError("Invalid configuration", "The data source configuration contains unknown values. Apply the configuration after all input values are known.")
		}
		return
	}

	var model protectedResourceSnapshotsModel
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

	idsConfigured := !model.Ids.IsNull() && !model.Ids.IsUnknown()
	ids := make([]string, 0)
	if idsConfigured {
		resp.Diagnostics.Append(model.Ids.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	idSet := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		idSet[id] = struct{}{}
	}

	filters := map[string]interface{}{
		"SourceType":          model.SourceType.ValueString(),
		"ProtectedResourceId": model.ProtectedResourceId.ValueString(),
	}
	if v := model.VaultId.ValueString(); v != "" {
		filters["VaultId"] = v
	}

	items, err := listProtectedResourceSnapshots(ctx, d.Meta(), filters, deadline)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListSnapshots", protectedResourceSnapshotsTypeName),
			err.Error(),
		)
		return
	}

	snapshots := make([]hbrSnapshotItem, 0, len(items))
	matchedIds := make([]string, 0, len(items))
	for _, item := range items {
		if idsConfigured {
			if _, ok := idSet[hbrString(item, "SnapshotId")]; !ok {
				continue
			}
		}
		snapshot, err := hbrSnapshotFromApi(ctx, item)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: mapping ListSnapshots response", protectedResourceSnapshotsTypeName),
				err.Error(),
			)
			return
		}
		snapshots = append(snapshots, snapshot)
		matchedIds = append(matchedIds, hbrString(item, "SnapshotId"))
	}

	if !idsConfigured {
		idsValue, diags := types.ListValueFrom(ctx, types.StringType, matchedIds)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		model.Ids = idsValue
	}
	model.Id = types.StringValue(strings.Join([]string{
		protectedResourceSnapshotsTypeName,
		model.SourceType.ValueString(),
		model.ProtectedResourceId.ValueString(),
		model.VaultId.ValueString(),
	}, ":"))
	model.Snapshots = snapshots
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func listProtectedResourceSnapshots(ctx context.Context, client *connectivity.AliyunClient, filters map[string]interface{}, deadline time.Time) ([]map[string]interface{}, error) {
	request := make(map[string]interface{}, len(filters)+2)
	for k, v := range filters {
		request[k] = v
	}
	request["MaxResults"] = helper.PageSizeLarge

	action := "ListSnapshots"
	out := make([]map[string]interface{}, 0)
	nextToken := ""
	for page := 1; ; page++ {
		if page > hbrListMaxPages {
			return nil, fmt.Errorf("%s exceeded %d pages; the result set is too large or the pagination token is cycling", action, hbrListMaxPages)
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if nextToken != "" {
			request["NextToken"] = nextToken
		}
		response, err := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return client.RpcPostWithContextUseNumber(ctx, "hbr", "2017-09-08", action, nil, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return nil, err
		}

		pageItems, err := hbrListPage(response, action, "Snapshots")
		if err != nil {
			return nil, err
		}
		out = append(out, pageItems...)

		next, err := hbrListNextToken(response, action)
		if err != nil {
			return nil, err
		}
		if next == "" {
			break
		}
		if next == nextToken {
			return nil, fmt.Errorf("%s returned the same NextToken twice; refusing to return a silently truncated list", action)
		}
		nextToken = next
	}
	return out, nil
}

func hbrSnapshotFromApi(ctx context.Context, item map[string]interface{}) (hbrSnapshotItem, error) {
	paths := make([]string, 0)
	if raw, exists := item["Paths"]; exists {
		pathValues, ok := raw.([]interface{})
		if !ok {
			return hbrSnapshotItem{}, fmt.Errorf("ListSnapshots returned snapshot %q Paths with type %T; expected an array", hbrString(item, "SnapshotId"), raw)
		}
		for index, value := range pathValues {
			path, ok := value.(string)
			if !ok {
				return hbrSnapshotItem{}, fmt.Errorf("ListSnapshots returned snapshot %q Paths[%d] with type %T; expected a string", hbrString(item, "SnapshotId"), index, value)
			}
			paths = append(paths, path)
		}
	}
	pathsValue, _ := types.ListValueFrom(ctx, types.StringType, paths)
	return hbrSnapshotItem{
		SnapshotId:        hbrStringValue(item, "SnapshotId"),
		SnapshotHash:      hbrStringValue(item, "SnapshotHash"),
		VaultId:           hbrStringValue(item, "VaultId"),
		SourceType:        hbrStringValue(item, "SourceType"),
		Status:            hbrStringValue(item, "Status"),
		BackupType:        hbrStringValue(item, "BackupType"),
		CreateTime:        hbrInt64(item, "CreateTime"),
		CompleteTime:      hbrInt64(item, "CompleteTime"),
		ExpireTime:        hbrInt64(item, "ExpireTime"),
		Retention:         hbrInt64(item, "Retention"),
		Path:              hbrStringValue(item, "Path"),
		Paths:             pathsValue,
		Include:           hbrStringValue(item, "Include"),
		Exclude:           hbrStringValue(item, "Exclude"),
		ClientId:          hbrStringValue(item, "ClientId"),
		InstanceId:        hbrStringValue(item, "InstanceId"),
		InstanceName:      hbrStringValue(item, "InstanceName"),
		TableName:         hbrStringValue(item, "TableName"),
		PlanId:            hbrStringValue(item, "PlanId"),
		JobId:             hbrStringValue(item, "JobId"),
		ActualBytes:       hbrInt64(item, "ActualBytes"),
		ActualItems:       hbrInt64(item, "ActualItems"),
		BytesTotal:        hbrInt64(item, "BytesTotal"),
		BytesDone:         hbrInt64(item, "BytesDone"),
		ItemsTotal:        hbrInt64(item, "ItemsTotal"),
		ItemsDone:         hbrInt64(item, "ItemsDone"),
		ProtectedDataSize: hbrInt64(item, "ProtectedDataSize"),
		StorageClass:      hbrStringValue(item, "StorageClass"),
	}, nil
}
