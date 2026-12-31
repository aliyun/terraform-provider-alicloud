package ecs

import (
	"context"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/action"
	actionschema "github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	systemEventModifyAttributeTypeName = "alicloud_ecs_system_event_modify_attribute"
	systemEventModifyAttributeTimeout  = 2 * time.Minute
)

var _ action.Action = &systemEventModifyAttributeAction{}

func NewSystemEventModifyAttributeAction() action.Action {
	return &systemEventModifyAttributeAction{}
}

type systemEventModifyAttributeAction struct {
	fwadapt.ActionBase
}

type systemEventModifyAttributeConfigModel struct {
	RegionId   types.String `tfsdk:"region_id"`
	EventId    types.String `tfsdk:"event_id"`
	InstanceId types.String `tfsdk:"instance_id"`
	NotBefore  types.String `tfsdk:"not_before"`
}

func (a *systemEventModifyAttributeAction) Metadata(_ context.Context, _ action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = systemEventModifyAttributeTypeName
}

func (a *systemEventModifyAttributeAction) Schema(_ context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = actionschema.Schema{
		Description: "Modifies the planned execution time of a scheduled ECS system event. The action is a one-shot imperative operation and keeps no state.",
		Attributes: map[string]actionschema.Attribute{
			"region_id": actionschema.StringAttribute{
				Optional:    true,
				Description: "The ID of the region where the scheduled system event exists. When omitted, the region configured in the provider is used. The request is sent to the provider's configured endpoint, so an explicit value must match the provider region.",
			},
			"event_id": actionschema.StringAttribute{
				Required:    true,
				Description: "The ID of the scheduled system event whose planned execution time is modified. Only events in the `Scheduled` state can be modified.",
			},
			"instance_id": actionschema.StringAttribute{
				Required:    true,
				Description: "The ID of the ECS instance affected by the scheduled system event.",
			},
			"not_before": actionschema.StringAttribute{
				Required:    true,
				Description: "The new planned execution time of the system event, in ISO 8601 UTC format `yyyy-MM-ddTHH:mm:ssZ`. It cannot be earlier than the current time or later than the initial planned execution time of the event.",
			},
		},
	}
}

func (a *systemEventModifyAttributeAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var config systemEventModifyAttributeConfigModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := a.Meta()
	if client == nil {
		resp.Diagnostics.AddError(
			"Provider Meta Not Injected",
			"The alicloud_ecs_system_event_modify_attribute action ended Configure without the provider meta. Please report this issue to the provider developers.",
		)
		return
	}

	if client.RegionId == "" {
		resp.Diagnostics.AddError(
			"Missing Provider Region",
			"The provider region is empty. Configure region in the provider block.",
		)
		return
	}
	regionId := client.RegionId
	if !config.RegionId.IsNull() && !config.RegionId.IsUnknown() && config.RegionId.ValueString() != "" {
		regionId = config.RegionId.ValueString()
	}
	if regionId != client.RegionId {
		resp.Diagnostics.AddError(
			"Region Mismatch",
			fmt.Sprintf("The region_id argument %q does not match the provider region %q. The request is sent to the provider's configured endpoint, so region_id must match the provider region or be omitted.", regionId, client.RegionId),
		)
		return
	}

	if resp.SendProgress != nil {
		resp.SendProgress(action.InvokeProgressEvent{
			Message: fmt.Sprintf("Modifying ECS system event %s planned execution time to %s", config.EventId.ValueString(), config.NotBefore.ValueString()),
		})
	}

	const actionName = "ModifySystemEventAttribute"
	request := map[string]interface{}{
		"RegionId":   regionId,
		"EventId":    config.EventId.ValueString(),
		"InstanceId": config.InstanceId.ValueString(),
		"NotBefore":  config.NotBefore.ValueString(),
	}

	opCtx, cancel := context.WithTimeout(ctx, systemEventModifyAttributeTimeout)
	defer cancel()
	response, err := helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(systemEventModifyAttributeTimeout), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(opCtx, "Ecs", "2014-05-26", actionName, nil, request)
	})
	logs.AddDebug(actionName, response, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Error invoking %s: calling %s", systemEventModifyAttributeTypeName, actionName),
			errs.WrapErrorf(err, "Error invoking %s: calling %s", systemEventModifyAttributeTypeName, actionName).Error(),
		)
		return
	}

	if resp.SendProgress != nil {
		resp.SendProgress(action.InvokeProgressEvent{
			Message: fmt.Sprintf("ModifySystemEventAttribute accepted with RequestId %v", response["RequestId"]),
		})
	}
}
