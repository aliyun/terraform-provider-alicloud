package sae

import (
	"context"
	"fmt"
	"sort"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &loadBalancerNlbDataSource{}
	_ datasource.DataSourceWithConfigure = &loadBalancerNlbDataSource{}
)

func NewLoadBalancerNlbDataSource() datasource.DataSource {
	return &loadBalancerNlbDataSource{}
}

type loadBalancerNlbDataSource struct {
	fwadapt.DataSourceBase
}

type loadBalancerNlbDataSourceModel struct {
	Id        types.String `tfsdk:"id"`
	AppId     types.String `tfsdk:"app_id"`
	Instances types.List   `tfsdk:"instances"`
}

type loadBalancerNlbDataSourceInstanceModel struct {
	NlbId        types.String `tfsdk:"nlb_id"`
	DnsName      types.String `tfsdk:"dns_name"`
	CreatedBySae types.Bool   `tfsdk:"created_by_sae"`
	Listeners    types.List   `tfsdk:"listeners"`
}

type loadBalancerNlbDataSourceListenerModel struct {
	Protocol   types.String `tfsdk:"protocol"`
	Port       types.Int64  `tfsdk:"port"`
	Status     types.String `tfsdk:"status"`
	TargetPort types.Int64  `tfsdk:"target_port"`
	CertIds    types.String `tfsdk:"cert_ids"`
}

func loadBalancerNlbDataSourceListenerObjectType() attr.Type {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"protocol":    types.StringType,
		"port":        types.Int64Type,
		"status":      types.StringType,
		"target_port": types.Int64Type,
		"cert_ids":    types.StringType,
	}}
}

func loadBalancerNlbDataSourceInstanceObjectType() attr.Type {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"nlb_id":         types.StringType,
		"dns_name":       types.StringType,
		"created_by_sae": types.BoolType,
		"listeners":      types.ListType{ElemType: loadBalancerNlbDataSourceListenerObjectType()},
	}}
}

func (d *loadBalancerNlbDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = loadBalancerNlbTypeName
}

func (d *loadBalancerNlbDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides the NLB (Network Load Balancer) bindings of a Serverless App Engine (SAE) application.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the application, same as `app_id`.",
			},
			"app_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the SAE application.",
			},
			"instances": schema.ListAttribute{
				Computed:    true,
				ElementType: loadBalancerNlbDataSourceInstanceObjectType(),
				Description: "The NLB instances bound to the application. Each item contains `nlb_id`, `dns_name`, `created_by_sae` and `listeners`.",
			},
		},
	}
}

func (d *loadBalancerNlbDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state loadBalancerNlbDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	appId := state.AppId.ValueString()
	object, err := NewService(d.Meta()).DescribeApplicationNlbs(ctx, appId)
	if err != nil {
		if errs.NotFoundError(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: application %s does not exist", loadBalancerNlbTypeName, appId),
				err.Error(),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeApplicationNlbs", loadBalancerNlbTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, appId, "DescribeApplicationNlbs", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	instances, err := loadBalancerNlbInstances(object)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing the instances of %s", loadBalancerNlbTypeName, appId),
			err.Error(),
		)
		return
	}

	nlbIds := make([]string, 0, len(instances))
	for nlbId := range instances {
		nlbIds = append(nlbIds, nlbId)
	}
	sort.Strings(nlbIds)

	instanceModels := make([]loadBalancerNlbDataSourceInstanceModel, 0, len(nlbIds))
	for _, nlbId := range nlbIds {
		instance, ok := instances[nlbId].(map[string]interface{})
		if !ok {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: parsing NLB instance %s", loadBalancerNlbTypeName, nlbId),
				fmt.Sprintf("the description of NLB instance %s has unexpected type %T", nlbId, instances[nlbId]),
			)
			return
		}
		listeners, err := loadBalancerNlbDataSourceListeners(instance)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: parsing the listeners of NLB instance %s", loadBalancerNlbTypeName, nlbId),
				err.Error(),
			)
			return
		}
		listenerValues, diags := types.ListValueFrom(ctx, loadBalancerNlbDataSourceListenerObjectType(), listeners)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		instanceModels = append(instanceModels, loadBalancerNlbDataSourceInstanceModel{
			NlbId:        types.StringValue(nlbId),
			DnsName:      loadBalancerNlbStringValue(instance["DnsName"]),
			CreatedBySae: loadBalancerNlbBoolValue(instance["CreatedBySae"]),
			Listeners:    listenerValues,
		})
	}

	instanceValues, diags := types.ListValueFrom(ctx, loadBalancerNlbDataSourceInstanceObjectType(), instanceModels)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state.Id = types.StringValue(appId)
	state.Instances = instanceValues
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func loadBalancerNlbDataSourceListeners(instance map[string]interface{}) ([]loadBalancerNlbDataSourceListenerModel, error) {
	rawValue, ok := instance["Listeners"]
	if !ok || rawValue == nil {
		return nil, nil
	}
	raw, ok := rawValue.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("$.Data.Instances.Listeners has unexpected type %T", rawValue)
	}
	keys := make([]string, 0, len(raw))
	for key := range raw {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	listeners := make([]loadBalancerNlbDataSourceListenerModel, 0, len(keys))
	for _, key := range keys {
		listener, ok := raw[key].(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("listener %s has unexpected type %T", key, raw[key])
		}
		port, ok := loadBalancerNlbListenerPort(listener["Port"])
		if !ok {
			return nil, fmt.Errorf("listener %s has no valid Port: %v", key, listener["Port"])
		}
		targetPort, ok := loadBalancerNlbListenerPort(listener["TargetPort"])
		if !ok {
			if loadBalancerNlbListenerMissingTargetPortUnbinding(listener) {
				continue
			}
			return nil, fmt.Errorf("listener %s has no valid TargetPort: %v", key, listener["TargetPort"])
		}
		listeners = append(listeners, loadBalancerNlbDataSourceListenerModel{
			Protocol:   loadBalancerNlbStringValue(listener["Protocol"]),
			Port:       types.Int64Value(port),
			Status:     loadBalancerNlbStringValue(listener["Status"]),
			TargetPort: types.Int64Value(targetPort),
			CertIds:    loadBalancerNlbStringValue(listener["CertIds"]),
		})
	}
	return listeners, nil
}
