package hsm

import (
	"context"
	"sort"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const instancesDataSourceTypeName = "alicloud_hsm_instances"

// The data source read is one bounded operation: the instance listing and
// the per-instance detail reads share a single deadline.
const hsmInstancesReadTimeout = 5 * time.Minute

var (
	_ datasource.DataSource              = &instancesDataSource{}
	_ datasource.DataSourceWithConfigure = &instancesDataSource{}
)

func NewInstancesDataSource() datasource.DataSource {
	return &instancesDataSource{}
}

type instancesDataSource struct {
	fwadapt.DataSourceBase
}

type instancesDataSourceModel struct {
	Id                  types.String `tfsdk:"id"`
	Ids                 types.List   `tfsdk:"ids"`
	OutputFile          types.String `tfsdk:"output_file"`
	KmsInstanceId       types.String `tfsdk:"kms_instance_id"`
	TenantIsolationType types.String `tfsdk:"tenant_isolation_type"`
	Instances           types.List   `tfsdk:"instances"`
}

type instancesItemModel struct {
	InstanceId          types.String `tfsdk:"instance_id"`
	Remark              types.String `tfsdk:"remark"`
	RegionId            types.String `tfsdk:"region_id"`
	ZoneId              types.String `tfsdk:"zone_id"`
	Vendor              types.String `tfsdk:"vendor"`
	DeviceType          types.String `tfsdk:"device_type"`
	PqcEnabled          types.Int64  `tfsdk:"pqc_enabled"`
	TpsEnabled          types.Int64  `tfsdk:"tps_enabled"`
	TenantIsolationType types.String `tfsdk:"tenant_isolation_type"`
	OrderId             types.String `tfsdk:"order_id"`
	IsTrial             types.Bool   `tfsdk:"is_trial"`
	VpcId               types.String `tfsdk:"vpc_id"`
	VswitchId           types.String `tfsdk:"vswitch_id"`
	Ip                  types.String `tfsdk:"ip"`
	Whitelist           types.List   `tfsdk:"whitelist"`
	CreateTime          types.Int64  `tfsdk:"create_time"`
	ExpireTime          types.Int64  `tfsdk:"expire_time"`
	ClusterId           types.String `tfsdk:"cluster_id"`
	ClusterName         types.String `tfsdk:"cluster_name"`
	Master              types.Bool   `tfsdk:"master"`
	Status              types.String `tfsdk:"status"`
	KmsInstanceId       types.String `tfsdk:"kms_instance_id"`
}

// hsmInstanceItem is the plain (non-terraform) projection used by the
// filtering, sorting and output-file helpers; keeping it framework-free makes
// the discrimination logic unit-testable without a provider server. The
// certification fields of GetInstance are certificate material, so they are
// intentionally not exposed by the data source.
type hsmInstanceItem struct {
	InstanceId          string   `json:"instance_id"`
	Remark              string   `json:"remark"`
	RegionId            string   `json:"region_id"`
	ZoneId              string   `json:"zone_id"`
	Vendor              string   `json:"vendor"`
	DeviceType          string   `json:"device_type"`
	PqcEnabled          int64    `json:"pqc_enabled"`
	TpsEnabled          int64    `json:"tps_enabled"`
	TenantIsolationType string   `json:"tenant_isolation_type"`
	OrderId             string   `json:"order_id"`
	IsTrial             bool     `json:"is_trial"`
	VpcId               string   `json:"vpc_id"`
	VswitchId           string   `json:"vswitch_id"`
	Ip                  string   `json:"ip"`
	Whitelist           []string `json:"whitelist"`
	CreateTime          int64    `json:"create_time"`
	ExpireTime          int64    `json:"expire_time"`
	ClusterId           string   `json:"cluster_id"`
	ClusterName         string   `json:"cluster_name"`
	Master              bool     `json:"master"`
	Status              string   `json:"status"`
	KmsInstanceId       string   `json:"kms_instance_id"`
}

func (d *instancesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = instancesDataSourceTypeName
}

func (d *instancesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides the list of purchased HSM instances of the current account in the current region.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of instance ids to filter by; the matched instance ids are also returned here.",
			},
			"output_file": schema.StringAttribute{
				Optional: true,
			},
			"kms_instance_id": schema.StringAttribute{
				Optional:    true,
				Description: "The id of the KMS instance to filter by. When set, only the HSM instances bound to that KMS instance are listed.",
			},
			"tenant_isolation_type": schema.StringAttribute{
				Optional:    true,
				Description: "The tenant isolation type to filter by: vsm or hostedHsm.",
			},
			"instances": schema.ListAttribute{
				Computed:    true,
				ElementType: hsmInstancesItemObjectType(),
				Description: "The matched HSM instances.",
			},
		},
	}
}

func (d *instancesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model instancesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	idSet := map[string]bool{}
	if !model.Ids.IsNull() && !model.Ids.IsUnknown() {
		var ids []string
		resp.Diagnostics.Append(model.Ids.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for _, id := range ids {
			idSet[id] = true
		}
	}

	operationCtx, remaining, cancelOperation := hsmOperationBudget(ctx, hsmInstancesReadTimeout)
	defer cancelOperation()
	service := newHsmService(d.Meta())

	// kms_instance_id and tenant_isolation_type are server-side filters of
	// the ListInstances call; ids is applied on the client side.
	kmsInstanceId := ""
	if !model.KmsInstanceId.IsNull() && !model.KmsInstanceId.IsUnknown() {
		kmsInstanceId = model.KmsInstanceId.ValueString()
	}
	tenantIsolationType := ""
	if !model.TenantIsolationType.IsNull() && !model.TenantIsolationType.IsUnknown() {
		tenantIsolationType = model.TenantIsolationType.ValueString()
	}

	listBudget, budgetErr := hsmBudgetForCall(remaining)
	if budgetErr != nil {
		resp.Diagnostics.AddError("Listing "+instancesDataSourceTypeName, budgetErr.Error())
		return
	}
	listed, err := service.ListInstancesObjects(operationCtx, kmsInstanceId, tenantIsolationType, listBudget)
	if err != nil {
		resp.Diagnostics.AddError("Listing "+instancesDataSourceTypeName, errs.WrapErrorf(err, "Listing %s: calling ListInstances", instancesDataSourceTypeName).Error())
		return
	}

	// The list API only returns ids, so each instance is read individually
	// for its details; an instance that disappears between the list and the
	// read is skipped instead of failing the whole listing.
	items := make([]hsmInstanceItem, 0, len(listed))
	for _, raw := range listed {
		object, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		instanceId := hsmStringValue(object["InstanceId"])
		if instanceId == "" {
			continue
		}
		if len(idSet) > 0 && !idSet[instanceId] {
			continue
		}
		readBudget, budgetErr := hsmBudgetForCall(remaining)
		if budgetErr != nil {
			resp.Diagnostics.AddError("Listing "+instancesDataSourceTypeName, budgetErr.Error())
			return
		}
		instance, err := service.GetInstance(operationCtx, instanceId, readBudget)
		if err != nil {
			resp.Diagnostics.AddError("Listing "+instancesDataSourceTypeName, errs.WrapErrorf(err, "Listing %s: reading the instance %s", instancesDataSourceTypeName, instanceId).Error())
			return
		}
		if instance == nil {
			continue
		}
		item, ok := hsmInstanceItemFromObject(instance)
		if !ok {
			continue
		}
		items = append(items, item)
	}

	matchedIds := make([]string, 0, len(items))
	for _, item := range items {
		matchedIds = append(matchedIds, item.InstanceId)
	}
	sort.Strings(matchedIds)
	items = hsmSortInstanceItems(items)

	idsList, diags := types.ListValueFrom(ctx, types.StringType, matchedIds)
	resp.Diagnostics.Append(diags...)

	itemModels := make([]instancesItemModel, len(items))
	for i, item := range items {
		itemModels[i], diags = hsmInstancesItemModelFromItem(ctx, item)
		resp.Diagnostics.Append(diags...)
	}
	instancesList, diags := types.ListValueFrom(ctx, hsmInstancesItemObjectType(), itemModels)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(hsmInstancesID(matchedIds))
	model.Ids = idsList
	model.Instances = instancesList

	if !model.OutputFile.IsNull() && !model.OutputFile.IsUnknown() && model.OutputFile.ValueString() != "" {
		if writeErr := helper.WriteToFile(model.OutputFile.ValueString(), items); writeErr != nil {
			resp.Diagnostics.AddError("Writing output_file", writeErr.Error())
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// hsmInstanceItemFromObject projects one GetInstance response object onto
// the plain item. An instance without a readable InstanceId is skipped;
// optional fields with unexpected shapes are dropped rather than failing the
// listing, because the data source only reports what the product returns.
func hsmInstanceItemFromObject(object map[string]interface{}) (hsmInstanceItem, bool) {
	instanceId := hsmStringValue(object["InstanceId"])
	if instanceId == "" {
		return hsmInstanceItem{}, false
	}
	item := hsmInstanceItem{
		InstanceId:          instanceId,
		Remark:              hsmStringValue(object["Remark"]),
		RegionId:            hsmStringValue(object["RegionId"]),
		ZoneId:              hsmStringValue(object["ZoneId"]),
		Vendor:              hsmStringValue(object["Vendor"]),
		DeviceType:          hsmStringValue(object["DeviceType"]),
		PqcEnabled:          hsmLenientInt(object["PqcEnabled"]),
		TpsEnabled:          hsmLenientInt(object["TpsEnabled"]),
		TenantIsolationType: hsmStringValue(object["TenantIsolationType"]),
		OrderId:             hsmStringValue(object["OrderId"]),
		VpcId:               hsmStringValue(object["VpcId"]),
		VswitchId:           hsmStringValue(object["VSwitchId"]),
		Ip:                  hsmStringValue(object["Ip"]),
		CreateTime:          hsmLenientInt(object["CreateTime"]),
		ExpireTime:          hsmLenientInt(object["ExpireTime"]),
		ClusterId:           hsmStringValue(object["ClusterId"]),
		ClusterName:         hsmStringValue(object["ClusterName"]),
		Status:              hsmStringValue(object["Status"]),
		KmsInstanceId:       hsmStringValue(object["KmsInstanceId"]),
	}
	if raw, present := object["IsTrial"]; present && raw != nil {
		if value, ok := raw.(bool); ok {
			item.IsTrial = value
		}
	}
	if raw, present := object["Master"]; present && raw != nil {
		if value, ok := raw.(bool); ok {
			item.Master = value
		}
	}
	if whitelistString := hsmStringValue(object["Whitelist"]); whitelistString != "" {
		if whitelist, err := hsmWhitelistFromString(whitelistString); err == nil {
			item.Whitelist = whitelist
		}
	}
	return item, true
}

// hsmSortInstanceItems returns a copy sorted by instance_id so the list is
// stable.
func hsmSortInstanceItems(items []hsmInstanceItem) []hsmInstanceItem {
	sorted := make([]hsmInstanceItem, len(items))
	copy(sorted, items)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].InstanceId < sorted[j].InstanceId })
	return sorted
}

// hsmInstancesID returns a stable id from the sorted matched instance ids.
func hsmInstancesID(ids []string) string {
	sorted := make([]string, len(ids))
	copy(sorted, ids)
	sort.Strings(sorted)
	return helper.DataResourceIdHash(sorted)
}

func hsmInstancesItemModelFromItem(ctx context.Context, item hsmInstanceItem) (instancesItemModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	model := instancesItemModel{
		InstanceId:          types.StringValue(item.InstanceId),
		Remark:              hsmStringOrNull(item.Remark),
		RegionId:            hsmStringOrNull(item.RegionId),
		ZoneId:              hsmStringOrNull(item.ZoneId),
		Vendor:              hsmStringOrNull(item.Vendor),
		DeviceType:          hsmStringOrNull(item.DeviceType),
		PqcEnabled:          types.Int64Value(item.PqcEnabled),
		TpsEnabled:          types.Int64Value(item.TpsEnabled),
		TenantIsolationType: hsmStringOrNull(item.TenantIsolationType),
		OrderId:             hsmStringOrNull(item.OrderId),
		VpcId:               hsmStringOrNull(item.VpcId),
		VswitchId:           hsmStringOrNull(item.VswitchId),
		Ip:                  hsmStringOrNull(item.Ip),
		CreateTime:          types.Int64Value(item.CreateTime),
		ExpireTime:          types.Int64Value(item.ExpireTime),
		ClusterId:           hsmStringOrNull(item.ClusterId),
		ClusterName:         hsmStringOrNull(item.ClusterName),
		Status:              hsmStringOrNull(item.Status),
		KmsInstanceId:       hsmStringOrNull(item.KmsInstanceId),
	}
	if item.IsTrial {
		model.IsTrial = types.BoolValue(true)
	} else {
		model.IsTrial = types.BoolValue(false)
	}
	model.Master = types.BoolValue(item.Master)
	if item.Whitelist == nil {
		model.Whitelist = types.ListNull(types.StringType)
	} else {
		whitelist, whitelistDiags := types.ListValueFrom(ctx, types.StringType, item.Whitelist)
		diags.Append(whitelistDiags...)
		model.Whitelist = whitelist
	}
	return model, diags
}

func hsmInstancesItemObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"instance_id":           types.StringType,
		"remark":                types.StringType,
		"region_id":             types.StringType,
		"zone_id":               types.StringType,
		"vendor":                types.StringType,
		"device_type":           types.StringType,
		"pqc_enabled":           types.Int64Type,
		"tps_enabled":           types.Int64Type,
		"tenant_isolation_type": types.StringType,
		"order_id":              types.StringType,
		"is_trial":              types.BoolType,
		"vpc_id":                types.StringType,
		"vswitch_id":            types.StringType,
		"ip":                    types.StringType,
		"whitelist":             types.ListType{ElemType: types.StringType},
		"create_time":           types.Int64Type,
		"expire_time":           types.Int64Type,
		"cluster_id":            types.StringType,
		"cluster_name":          types.StringType,
		"master":                types.BoolType,
		"status":                types.StringType,
		"kms_instance_id":       types.StringType,
	}}
}
