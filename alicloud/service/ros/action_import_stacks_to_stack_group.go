package ros

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/action"
	actionschema "github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	importStacksToStackGroupTypeName    = "alicloud_ros_import_stacks_to_stack_group"
	importStacksToStackGroupActionName  = "ImportStacksToStackGroup"
	importStacksToStackGroupMaxListSize = 10
	importStacksToStackGroupTimeout     = 5 * time.Minute
)

var _ action.Action = &importStacksToStackGroupAction{}

func NewImportStacksToStackGroupAction() action.Action {
	return &importStacksToStackGroupAction{}
}

type importStacksToStackGroupAction struct {
	fwadapt.ActionBase
}

type importStacksToStackGroupConfigModel struct {
	RegionId                   types.String `tfsdk:"region_id"`
	StackGroupName             types.String `tfsdk:"stack_group_name"`
	StackArns                  types.List   `tfsdk:"stack_arns"`
	ResourceDirectoryFolderIds types.List   `tfsdk:"resource_directory_folder_ids"`
	ClientToken                types.String `tfsdk:"client_token"`
	OperationDescription       types.String `tfsdk:"operation_description"`
	OperationPreferences       types.Object `tfsdk:"operation_preferences"`
}

func (a *importStacksToStackGroupAction) Metadata(_ context.Context, _ action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = importStacksToStackGroupTypeName
}

func (a *importStacksToStackGroupAction) Schema(_ context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = actionschema.Schema{
		Description: "Imports existing resource stacks from other accounts into an existing ROS stack group. The action is a one-shot imperative operation: it keeps no state and does not create, query, or delete stack groups.",
		Attributes: map[string]actionschema.Attribute{
			"region_id": actionschema.StringAttribute{
				Optional:    true,
				Description: "The ID of the region where the stack group exists. When omitted, the region configured in the provider is used. The request is sent to the provider's configured endpoint, so an explicit value must match the provider region.",
			},
			"stack_group_name": actionschema.StringAttribute{
				Required:    true,
				Description: "The name of the existing stack group that the resource stacks are imported into. The name is unique within a region and can be up to 255 characters, starting with a digit or letter and containing digits, letters, hyphens (`-`), or underscores (`_`).",
			},
			"stack_arns": actionschema.ListAttribute{
				ElementType: types.StringType,
				Required:    true,
				Description: "The ARNs of the existing resource stacks to import into the stack group, in the format `acs:ros:<RegionId>:<AccountId>:stack/<StackId>`. Between 1 and 10 stack ARNs can be imported in one action.",
			},
			"resource_directory_folder_ids": actionschema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "The IDs of the resource directory folders that contain the resource stacks to import. At most 10 folder IDs can be specified. When omitted, the request carries no folder IDs.",
			},
			"client_token": actionschema.StringAttribute{
				Optional:    true,
				Description: "The idempotency token of the request. It must be globally unique and can be up to 64 characters containing letters, digits, hyphens (`-`), and underscores (`_`). When set, repeating the action with the same token is idempotent. When omitted, the request carries no idempotency token and repeated invocations are not deduplicated.",
			},
			"operation_description": actionschema.StringAttribute{
				Optional:    true,
				Description: "The description of the import operation. When omitted, the request carries no operation description.",
			},
		},
		Blocks: map[string]actionschema.Block{
			"operation_preferences": actionschema.SingleNestedBlock{
				Description: "The preferences that control how the import operation is performed across multiple accounts and regions.",
				Attributes: map[string]actionschema.Attribute{
					"failure_tolerance_count": actionschema.Int64Attribute{
						Optional:    true,
						Description: "The number of accounts in which resource stacks can fail in each region before the operation stops in that region. If the operation stops in one region, it does not continue in other regions. Range: `0` to `20`. Defaults to `0`. Cannot be specified together with `failure_tolerance_percentage`.",
					},
					"failure_tolerance_percentage": actionschema.Int64Attribute{
						Optional:    true,
						Description: "The percentage of accounts in which resource stacks can fail in each region before the operation stops in that region. Range: `0` to `100`. Defaults to `0`. Cannot be specified together with `failure_tolerance_count`.",
					},
					"max_concurrent_count": actionschema.Int64Attribute{
						Optional:    true,
						Description: "The maximum number of accounts in which resource stacks can be deployed concurrently in each region. Range: `1` to `20`. Defaults to `1`. Cannot be specified together with `max_concurrent_percentage`.",
					},
					"max_concurrent_percentage": actionschema.Int64Attribute{
						Optional:    true,
						Description: "The maximum percentage of accounts in which resource stacks can be deployed concurrently in each region. Range: `1` to `100`. Defaults to `1`. Cannot be specified together with `max_concurrent_count`.",
					},
					"region_concurrency_type": actionschema.StringAttribute{
						Optional:    true,
						Description: "The concurrency type for regions. Valid values: `SEQUENTIAL` and `PARALLEL`. Defaults to `SEQUENTIAL`.",
					},
				},
			},
		},
	}
}

func (a *importStacksToStackGroupAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var config importStacksToStackGroupConfigModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := a.Meta()
	if client == nil {
		resp.Diagnostics.AddError(
			"Provider Meta Not Injected",
			"The alicloud_ros_import_stacks_to_stack_group action ended Configure without the provider meta. Please report this issue to the provider developers.",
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

	var stackArns []string
	resp.Diagnostics.Append(config.StackArns.ElementsAs(ctx, &stackArns, false)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if len(stackArns) == 0 || len(stackArns) > importStacksToStackGroupMaxListSize {
		resp.Diagnostics.AddError(
			"Invalid Stack Arns",
			fmt.Sprintf("The stack_arns argument must contain between 1 and %d stack ARNs, got %d. Split the import into multiple action invocations.", importStacksToStackGroupMaxListSize, len(stackArns)),
		)
		return
	}

	var folderIds []string
	if !config.ResourceDirectoryFolderIds.IsNull() && !config.ResourceDirectoryFolderIds.IsUnknown() {
		resp.Diagnostics.Append(config.ResourceDirectoryFolderIds.ElementsAs(ctx, &folderIds, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	if len(folderIds) > importStacksToStackGroupMaxListSize {
		resp.Diagnostics.AddError(
			"Invalid Resource Directory Folder Ids",
			fmt.Sprintf("The resource_directory_folder_ids argument must contain at most %d folder IDs, got %d.", importStacksToStackGroupMaxListSize, len(folderIds)),
		)
		return
	}

	preferences := expandImportStacksToStackGroupPreferences(config.OperationPreferences)

	stackGroupName := config.StackGroupName.ValueString()
	request := map[string]interface{}{
		"RegionId":       regionId,
		"StackGroupName": stackGroupName,
		"StackArns":      convert.ConvertListToJsonString(convert.ConvertListStringToListInterface(stackArns)),
	}
	if len(folderIds) > 0 {
		request["ResourceDirectoryFolderIds"] = convert.ConvertListToJsonString(convert.ConvertListStringToListInterface(folderIds))
	}
	if !config.ClientToken.IsNull() && !config.ClientToken.IsUnknown() && config.ClientToken.ValueString() != "" {
		request["ClientToken"] = config.ClientToken.ValueString()
	}
	if !config.OperationDescription.IsNull() && !config.OperationDescription.IsUnknown() && config.OperationDescription.ValueString() != "" {
		request["OperationDescription"] = config.OperationDescription.ValueString()
	}
	if len(preferences) > 0 {
		preferencesJSON, err := json.Marshal(preferences)
		if err != nil {
			resp.Diagnostics.AddError(
				"Invalid Operation Preferences",
				fmt.Sprintf("Failed to encode operation_preferences: %s", err),
			)
			return
		}
		request["OperationPreferences"] = string(preferencesJSON)
	}

	policy := helper.NonIdempotentWritePolicy().WithExtraCodes("StackGroupOperationInProgress")
	if _, ok := request["ClientToken"]; ok {
		policy = helper.DefaultWritePolicy().WithExtraCodes("StackGroupOperationInProgress")
	}

	if resp.SendProgress != nil {
		resp.SendProgress(action.InvokeProgressEvent{
			Message: fmt.Sprintf("Importing %d stack(s) into ROS stack group %s", len(stackArns), stackGroupName),
		})
	}

	opCtx, cancel := context.WithTimeout(ctx, importStacksToStackGroupTimeout)
	defer cancel()
	response, err := helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(importStacksToStackGroupTimeout), policy, func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(opCtx, "ROS", "2019-09-10", importStacksToStackGroupActionName, nil, request)
	})
	logs.AddDebug(importStacksToStackGroupActionName, response, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Error invoking %s: calling %s", importStacksToStackGroupTypeName, importStacksToStackGroupActionName),
			errs.WrapErrorf(err, "Error invoking %s: calling %s", importStacksToStackGroupTypeName, importStacksToStackGroupActionName).Error(),
		)
		return
	}

	if resp.SendProgress != nil {
		resp.SendProgress(action.InvokeProgressEvent{
			Message: fmt.Sprintf("ImportStacksToStackGroup accepted for stack group %s with RequestId %v and OperationId %v. The import runs asynchronously in ROS; query its progress with GetStackGroupOperation using the operation ID.", stackGroupName, response["RequestId"], response["OperationId"]),
		})
	}
}

func expandImportStacksToStackGroupPreferences(object types.Object) map[string]interface{} {
	preferences := map[string]interface{}{}
	if object.IsNull() || object.IsUnknown() {
		return preferences
	}

	attributes := object.Attributes()
	if v, ok := attributes["failure_tolerance_count"].(types.Int64); ok && !v.IsNull() && !v.IsUnknown() {
		preferences["FailureToleranceCount"] = v.ValueInt64()
	}
	if v, ok := attributes["failure_tolerance_percentage"].(types.Int64); ok && !v.IsNull() && !v.IsUnknown() {
		preferences["FailureTolerancePercentage"] = v.ValueInt64()
	}
	if v, ok := attributes["max_concurrent_count"].(types.Int64); ok && !v.IsNull() && !v.IsUnknown() {
		preferences["MaxConcurrentCount"] = v.ValueInt64()
	}
	if v, ok := attributes["max_concurrent_percentage"].(types.Int64); ok && !v.IsNull() && !v.IsUnknown() {
		preferences["MaxConcurrentPercentage"] = v.ValueInt64()
	}
	if v, ok := attributes["region_concurrency_type"].(types.String); ok && !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
		preferences["RegionConcurrencyType"] = v.ValueString()
	}
	return preferences
}
