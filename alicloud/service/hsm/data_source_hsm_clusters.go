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

const clustersDataSourceTypeName = "alicloud_hsm_clusters"

// The data source read is one bounded operation: the cluster id listing and
// the per-cluster detail reads share a single deadline.
const hsmClustersReadTimeout = 5 * time.Minute

var (
	_ datasource.DataSource              = &clustersDataSource{}
	_ datasource.DataSourceWithConfigure = &clustersDataSource{}
)

func NewClustersDataSource() datasource.DataSource {
	return &clustersDataSource{}
}

type clustersDataSource struct {
	fwadapt.DataSourceBase
}

type clustersDataSourceModel struct {
	Id         types.String `tfsdk:"id"`
	Ids        types.List   `tfsdk:"ids"`
	OutputFile types.String `tfsdk:"output_file"`
	Clusters   types.List   `tfsdk:"clusters"`
}

type clustersItemModel struct {
	ClusterId            types.String `tfsdk:"cluster_id"`
	ClusterName          types.String `tfsdk:"cluster_name"`
	Status               types.String `tfsdk:"status"`
	CreateTime           types.Int64  `tfsdk:"create_time"`
	RegionId             types.String `tfsdk:"region_id"`
	VpcId                types.String `tfsdk:"vpc_id"`
	DeviceType           types.String `tfsdk:"device_type"`
	ClusterMode          types.Int64  `tfsdk:"cluster_mode"`
	Size                 types.Int64  `tfsdk:"size"`
	KmsInstanceId        types.String `tfsdk:"kms_instance_id"`
	CertManaged          types.Bool   `tfsdk:"cert_managed"`
	EntityCertExpireTime types.String `tfsdk:"entity_cert_expire_time"`
	Whitelist            types.List   `tfsdk:"whitelist"`
	Zones                types.List   `tfsdk:"zones"`
	Instances            types.List   `tfsdk:"instances"`
}

// hsmClusterItem is the plain (non-terraform) projection used by the
// filtering, sorting and output-file helpers; keeping it framework-free makes
// the discrimination logic unit-testable without a provider server.
type hsmClusterItem struct {
	ClusterId            string                   `json:"cluster_id"`
	ClusterName          string                   `json:"cluster_name"`
	Status               string                   `json:"status"`
	CreateTime           int64                    `json:"create_time"`
	RegionId             string                   `json:"region_id"`
	VpcId                string                   `json:"vpc_id"`
	DeviceType           string                   `json:"device_type"`
	ClusterMode          int64                    `json:"cluster_mode"`
	Size                 int64                    `json:"size"`
	KmsInstanceId        string                   `json:"kms_instance_id"`
	CertManaged          *bool                    `json:"cert_managed,omitempty"`
	EntityCertExpireTime string                   `json:"entity_cert_expire_time"`
	Whitelist            []string                 `json:"whitelist"`
	Zones                []hsmClusterZoneItem     `json:"zones"`
	Instances            []hsmClusterInstanceItem `json:"instances"`
}

// hsmClusterZoneItem is the plain projection of one GetCluster Zones entry.
type hsmClusterZoneItem struct {
	VSwitchId string `json:"vswitch_id"`
	ZoneId    string `json:"zone_id"`
}

// hsmClusterInstanceItem is the plain projection of one GetCluster Instances
// entry.
type hsmClusterInstanceItem struct {
	InstanceId string `json:"instance_id"`
	NodeId     int64  `json:"node_id"`
	Master     bool   `json:"master"`
}

func (d *clustersDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = clustersDataSourceTypeName
}

func (d *clustersDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides the list of HSM clusters of the current account in the current region.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of cluster ids to filter by; the matched cluster ids are also returned here.",
			},
			"output_file": schema.StringAttribute{
				Optional: true,
			},
			"clusters": schema.ListAttribute{
				Computed:    true,
				ElementType: hsmClustersItemObjectType(),
				Description: "The matched HSM clusters.",
			},
		},
	}
}

func (d *clustersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model clustersDataSourceModel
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

	operationCtx, remaining, cancelOperation := hsmOperationBudget(ctx, hsmClustersReadTimeout)
	defer cancelOperation()
	service := newHsmService(d.Meta())

	listBudget, budgetErr := hsmBudgetForCall(remaining)
	if budgetErr != nil {
		resp.Diagnostics.AddError("Listing "+clustersDataSourceTypeName, budgetErr.Error())
		return
	}
	clusterIds, err := service.ListClusterIds(operationCtx, listBudget)
	if err != nil {
		resp.Diagnostics.AddError("Listing "+clustersDataSourceTypeName, errs.WrapErrorf(err, "Listing %s: calling ListClusters", clustersDataSourceTypeName).Error())
		return
	}

	// The list API only returns ids, so each cluster is read individually for
	// its details; a cluster that disappears between the list and the read is
	// skipped instead of failing the whole listing.
	items := make([]hsmClusterItem, 0, len(clusterIds))
	for _, clusterId := range clusterIds {
		if len(idSet) > 0 && !idSet[clusterId] {
			continue
		}
		readBudget, budgetErr := hsmBudgetForCall(remaining)
		if budgetErr != nil {
			resp.Diagnostics.AddError("Listing "+clustersDataSourceTypeName, budgetErr.Error())
			return
		}
		cluster, err := service.GetCluster(operationCtx, clusterId, readBudget)
		if err != nil {
			resp.Diagnostics.AddError("Listing "+clustersDataSourceTypeName, errs.WrapErrorf(err, "Listing %s: reading the cluster %s", clustersDataSourceTypeName, clusterId).Error())
			return
		}
		if cluster == nil {
			continue
		}
		item, ok := hsmClusterItemFromObject(cluster)
		if !ok {
			continue
		}
		items = append(items, item)
	}

	matchedIds := make([]string, 0, len(items))
	for _, item := range items {
		matchedIds = append(matchedIds, item.ClusterId)
	}
	sort.Strings(matchedIds)
	items = hsmSortClusterItems(items)

	idsList, diags := types.ListValueFrom(ctx, types.StringType, matchedIds)
	resp.Diagnostics.Append(diags...)

	itemModels := make([]clustersItemModel, len(items))
	for i, item := range items {
		itemModels[i], diags = hsmClustersItemModelFromItem(ctx, item)
		resp.Diagnostics.Append(diags...)
	}
	clustersList, diags := types.ListValueFrom(ctx, hsmClustersItemObjectType(), itemModels)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(hsmClustersID(matchedIds))
	model.Ids = idsList
	model.Clusters = clustersList

	if !model.OutputFile.IsNull() && !model.OutputFile.IsUnknown() && model.OutputFile.ValueString() != "" {
		if writeErr := helper.WriteToFile(model.OutputFile.ValueString(), items); writeErr != nil {
			resp.Diagnostics.AddError("Writing output_file", writeErr.Error())
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// hsmClusterItemFromObject projects one GetCluster response object onto the
// plain item. A cluster without a readable ClusterId is skipped; optional
// fields with unexpected shapes are dropped rather than failing the listing,
// because the data source only reports what the product returns.
func hsmClusterItemFromObject(object map[string]interface{}) (hsmClusterItem, bool) {
	clusterId := hsmStringValue(object["ClusterId"])
	if clusterId == "" {
		return hsmClusterItem{}, false
	}
	item := hsmClusterItem{
		ClusterId:            clusterId,
		ClusterName:          hsmStringValue(object["ClusterName"]),
		Status:               hsmStringValue(object["Status"]),
		CreateTime:           hsmLenientInt(object["CreateTime"]),
		RegionId:             hsmStringValue(object["RegionId"]),
		VpcId:                hsmStringValue(object["VpcId"]),
		DeviceType:           hsmStringValue(object["DeviceType"]),
		ClusterMode:          hsmLenientInt(object["ClusterMode"]),
		Size:                 hsmLenientInt(object["Size"]),
		KmsInstanceId:        hsmStringValue(object["KmsInstanceId"]),
		EntityCertExpireTime: hsmStringValue(object["EntityCertExpireTime"]),
	}
	if raw, present := object["CertManaged"]; present && raw != nil {
		if value, ok := raw.(bool); ok {
			item.CertManaged = &value
		}
	}
	if whitelistString := hsmStringValue(object["Whitelist"]); whitelistString != "" {
		if whitelist, err := hsmWhitelistFromString(whitelistString); err == nil {
			item.Whitelist = whitelist
		}
	}
	item.Zones = hsmClusterZoneItemsFromObject(object["Zones"])
	item.Instances = hsmClusterInstanceItemsFromObject(object["Instances"])
	return item, true
}

// hsmClusterZoneItemsFromObject projects the GetCluster Zones collection,
// skipping malformed elements.
func hsmClusterZoneItemsFromObject(raw interface{}) []hsmClusterZoneItem {
	rows, ok := raw.([]interface{})
	if !ok {
		return nil
	}
	zones := make([]hsmClusterZoneItem, 0, len(rows))
	for _, row := range rows {
		object, ok := row.(map[string]interface{})
		if !ok {
			continue
		}
		vswitchId := hsmStringValue(object["VSwitchId"])
		zoneId := hsmStringValue(object["ZoneId"])
		if vswitchId == "" || zoneId == "" {
			continue
		}
		zones = append(zones, hsmClusterZoneItem{VSwitchId: vswitchId, ZoneId: zoneId})
	}
	return zones
}

// hsmClusterInstanceItemsFromObject projects the GetCluster Instances
// collection, skipping malformed elements.
func hsmClusterInstanceItemsFromObject(raw interface{}) []hsmClusterInstanceItem {
	rows, ok := raw.([]interface{})
	if !ok {
		return nil
	}
	instances := make([]hsmClusterInstanceItem, 0, len(rows))
	for _, row := range rows {
		object, ok := row.(map[string]interface{})
		if !ok {
			continue
		}
		instanceId := hsmStringValue(object["InstanceId"])
		if instanceId == "" {
			continue
		}
		master := false
		if rawMaster, present := object["Master"]; present && rawMaster != nil {
			if value, ok := rawMaster.(bool); ok {
				master = value
			}
		}
		instances = append(instances, hsmClusterInstanceItem{
			InstanceId: instanceId,
			NodeId:     hsmLenientInt(object["NodeId"]),
			Master:     master,
		})
	}
	return instances
}

// hsmLenientInt decodes an integer-ish response field, returning 0
// when the field is absent or unreadable.
func hsmLenientInt(raw interface{}) int64 {
	switch value := raw.(type) {
	case int:
		return int64(value)
	case int64:
		return value
	case float64:
		parsed, ok := hsmStrictFloatInt(value, "field")
		if !ok {
			return 0
		}
		return parsed
	default:
		return 0
	}
}

// hsmSortClusterItems returns a copy sorted by cluster_id so the list is
// stable.
func hsmSortClusterItems(items []hsmClusterItem) []hsmClusterItem {
	sorted := make([]hsmClusterItem, len(items))
	copy(sorted, items)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].ClusterId < sorted[j].ClusterId })
	return sorted
}

// hsmClustersID returns a stable id from the sorted matched cluster ids.
func hsmClustersID(ids []string) string {
	sorted := make([]string, len(ids))
	copy(sorted, ids)
	sort.Strings(sorted)
	return helper.DataResourceIdHash(sorted)
}

func hsmClustersItemModelFromItem(ctx context.Context, item hsmClusterItem) (clustersItemModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	model := clustersItemModel{
		ClusterId:            types.StringValue(item.ClusterId),
		ClusterName:          hsmStringOrNull(item.ClusterName),
		Status:               hsmStringOrNull(item.Status),
		CreateTime:           types.Int64Value(item.CreateTime),
		RegionId:             hsmStringOrNull(item.RegionId),
		VpcId:                hsmStringOrNull(item.VpcId),
		DeviceType:           hsmStringOrNull(item.DeviceType),
		ClusterMode:          types.Int64Value(item.ClusterMode),
		Size:                 types.Int64Value(item.Size),
		KmsInstanceId:        hsmStringOrNull(item.KmsInstanceId),
		EntityCertExpireTime: hsmStringOrNull(item.EntityCertExpireTime),
	}
	if item.CertManaged != nil {
		model.CertManaged = types.BoolValue(*item.CertManaged)
	} else {
		model.CertManaged = types.BoolNull()
	}
	if item.Whitelist == nil {
		model.Whitelist = types.ListNull(types.StringType)
	} else {
		whitelist, whitelistDiags := types.ListValueFrom(ctx, types.StringType, item.Whitelist)
		diags.Append(whitelistDiags...)
		model.Whitelist = whitelist
	}
	if len(item.Zones) == 0 {
		model.Zones = types.ListNull(hsmZoneObjectType())
	} else {
		zones := make([]attr.Value, 0, len(item.Zones))
		for _, zone := range item.Zones {
			value, objDiags := types.ObjectValue(hsmZoneObjectType().AttrTypes, map[string]attr.Value{
				"vswitch_id": types.StringValue(zone.VSwitchId),
				"zone_id":    types.StringValue(zone.ZoneId),
			})
			diags.Append(objDiags...)
			zones = append(zones, value)
		}
		zoneList, zoneDiags := types.ListValue(hsmZoneObjectType(), zones)
		diags.Append(zoneDiags...)
		model.Zones = zoneList
	}
	if len(item.Instances) == 0 {
		model.Instances = types.ListNull(hsmClusterInstanceObjectType())
	} else {
		instances := make([]attr.Value, 0, len(item.Instances))
		for _, instance := range item.Instances {
			value, objDiags := types.ObjectValue(hsmClusterInstanceObjectType().AttrTypes, map[string]attr.Value{
				"instance_id": types.StringValue(instance.InstanceId),
				"node_id":     types.Int64Value(instance.NodeId),
				"master":      types.BoolValue(instance.Master),
			})
			diags.Append(objDiags...)
			instances = append(instances, value)
		}
		instanceList, instanceDiags := types.ListValue(hsmClusterInstanceObjectType(), instances)
		diags.Append(instanceDiags...)
		model.Instances = instanceList
	}
	return model, diags
}

func hsmStringOrNull(s string) types.String {
	if s == "" {
		return types.StringNull()
	}
	return types.StringValue(s)
}

func hsmClustersItemObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"cluster_id":              types.StringType,
		"cluster_name":            types.StringType,
		"status":                  types.StringType,
		"create_time":             types.Int64Type,
		"region_id":               types.StringType,
		"vpc_id":                  types.StringType,
		"device_type":             types.StringType,
		"cluster_mode":            types.Int64Type,
		"size":                    types.Int64Type,
		"kms_instance_id":         types.StringType,
		"cert_managed":            types.BoolType,
		"entity_cert_expire_time": types.StringType,
		"whitelist":               types.ListType{ElemType: types.StringType},
		"zones":                   types.ListType{ElemType: hsmZoneObjectType()},
		"instances":               types.ListType{ElemType: hsmClusterInstanceObjectType()},
	}}
}
