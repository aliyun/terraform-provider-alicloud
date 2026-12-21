package maxcompute

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	jobTypeName    = "alicloud_max_compute_job"
	jobReadTimeout = time.Minute
)

var (
	_ datasource.DataSource              = &jobDataSource{}
	_ datasource.DataSourceWithConfigure = &jobDataSource{}
)

func NewJobDataSource() datasource.DataSource {
	return &jobDataSource{}
}

type jobDataSource struct {
	fwadapt.DataSourceBase
}

type jobModel struct {
	Id               types.String  `tfsdk:"id"`
	InstanceId       types.String  `tfsdk:"instance_id"`
	TenantId         types.String  `tfsdk:"tenant_id"`
	Region           types.String  `tfsdk:"region"`
	JobOwner         types.String  `tfsdk:"job_owner"`
	Project          types.String  `tfsdk:"project"`
	JobType          types.String  `tfsdk:"job_type"`
	Priority         types.Int64   `tfsdk:"priority"`
	Status           types.String  `tfsdk:"status"`
	QuotaNickname    types.String  `tfsdk:"quota_nickname"`
	QuotaType        types.String  `tfsdk:"quota_type"`
	CuUsage          types.Int64   `tfsdk:"cu_usage"`
	MemoryUsage      types.Int64   `tfsdk:"memory_usage"`
	SubmittedAtTime  types.Int64   `tfsdk:"submitted_at_time"`
	WaitingTime      types.Int64   `tfsdk:"waiting_time"`
	RunningAtTime    types.Int64   `tfsdk:"running_at_time"`
	RunningTime      types.Int64   `tfsdk:"running_time"`
	EndAtTime        types.Int64   `tfsdk:"end_at_time"`
	TotalTime        types.Int64   `tfsdk:"total_time"`
	Signature        types.String  `tfsdk:"signature"`
	ExtPlantFrom     types.String  `tfsdk:"ext_plant_from"`
	ExtNodeId        types.String  `tfsdk:"ext_node_id"`
	ExtNodeOnDuty    types.String  `tfsdk:"ext_node_on_duty"`
	InputBytes       types.Float64 `tfsdk:"input_bytes"`
	SceneResults     types.List    `tfsdk:"scene_results"`
	JobSubStatusList types.List    `tfsdk:"job_sub_status_list"`
}

type jobSceneResultModel struct {
	SceneTag    types.String `tfsdk:"scene_tag"`
	Scene       types.String `tfsdk:"scene"`
	Type        types.String `tfsdk:"type"`
	Summary     types.String `tfsdk:"summary"`
	Description types.String `tfsdk:"description"`
	Params      types.Map    `tfsdk:"params"`
}

type jobSubStatusModel struct {
	Code        types.Int64  `tfsdk:"code"`
	StartTime   types.String `tfsdk:"start_time"`
	Description types.String `tfsdk:"description"`
}

type jobAPIResponse struct {
	InstanceId       *string             `json:"instanceId"`
	TenantId         *string             `json:"tenantId"`
	Region           *string             `json:"region"`
	JobOwner         *string             `json:"jobOwner"`
	Project          *string             `json:"project"`
	JobType          *string             `json:"jobType"`
	Priority         *int64              `json:"priority"`
	Status           *string             `json:"status"`
	QuotaNickname    *string             `json:"quotaNickname"`
	QuotaType        *string             `json:"quotaType"`
	CuUsage          *int64              `json:"cuUsage"`
	MemoryUsage      *int64              `json:"memoryUsage"`
	SubmittedAtTime  *int64              `json:"submittedAtTime"`
	WaitingTime      *int64              `json:"waitingTime"`
	RunningAtTime    *int64              `json:"runningAtTime"`
	RunningTime      *int64              `json:"runningTime"`
	EndAtTime        *int64              `json:"endAtTime"`
	TotalTime        *int64              `json:"totalTime"`
	Signature        *string             `json:"signature"`
	ExtPlantFrom     *string             `json:"extPlantFrom"`
	ExtNodeId        *string             `json:"extNodeId"`
	ExtNodeOnDuty    *string             `json:"extNodeOnDuty"`
	InputBytes       *float64            `json:"inputBytes"`
	SceneResults     []jobSceneResultAPI `json:"sceneResults"`
	JobSubStatusList []jobSubStatusAPI   `json:"jobSubStatusList"`
}

type jobSceneResultAPI struct {
	SceneTag    *string           `json:"sceneTag"`
	Scene       *string           `json:"scene"`
	Type        *string           `json:"type"`
	Summary     *string           `json:"summary"`
	Description *string           `json:"description"`
	Params      map[string]string `json:"params"`
}

type jobSubStatusAPI struct {
	Code        *int64  `json:"code"`
	StartTime   *string `json:"startTime"`
	Description *string `json:"description"`
}

var jobSceneResultObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"scene_tag":   types.StringType,
	"scene":       types.StringType,
	"type":        types.StringType,
	"summary":     types.StringType,
	"description": types.StringType,
	"params":      types.MapType{ElemType: types.StringType},
}}

var jobSubStatusObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"code":        types.Int64Type,
	"start_time":  types.StringType,
	"description": types.StringType,
}}

func (d *jobDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = jobTypeName
}

func (d *jobDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides information about an Alibaba Cloud MaxCompute job.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, set to the job instance ID.",
			},
			"instance_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the MaxCompute job instance. This is the `instanceId` path parameter of the GetJobInfo API.",
			},
			"tenant_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the tenant to which the job belongs.",
			},
			"region": schema.StringAttribute{
				Computed:    true,
				Description: "The region where the job runs.",
			},
			"job_owner": schema.StringAttribute{
				Computed:    true,
				Description: "The owner of the job.",
			},
			"project": schema.StringAttribute{
				Computed:    true,
				Description: "The name of the MaxCompute project to which the job belongs.",
			},
			"job_type": schema.StringAttribute{
				Computed:    true,
				Description: "The type of the job.",
			},
			"priority": schema.Int64Attribute{
				Computed:    true,
				Description: "The priority of the job.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the job.",
			},
			"quota_nickname": schema.StringAttribute{
				Computed:    true,
				Description: "The nickname of the compute quota used by the job.",
			},
			"quota_type": schema.StringAttribute{
				Computed:    true,
				Description: "The type of the compute quota used by the job.",
			},
			"cu_usage": schema.Int64Attribute{
				Computed:    true,
				Description: "The CU-hours consumed by the job. Only available for finished jobs.",
			},
			"memory_usage": schema.Int64Attribute{
				Computed:    true,
				Description: "The memory-hours consumed by the job. Only available for finished jobs.",
			},
			"submitted_at_time": schema.Int64Attribute{
				Computed:    true,
				Description: "The job submission time as a Unix timestamp in seconds.",
			},
			"waiting_time": schema.Int64Attribute{
				Computed:    true,
				Description: "The waiting duration from job submission to job start, in seconds.",
			},
			"running_at_time": schema.Int64Attribute{
				Computed:    true,
				Description: "The time when the job started running, as a Unix timestamp in seconds.",
			},
			"running_time": schema.Int64Attribute{
				Computed:    true,
				Description: "The running duration from job start to job end, in seconds.",
			},
			"end_at_time": schema.Int64Attribute{
				Computed:    true,
				Description: "The job end time as a Unix timestamp in seconds.",
			},
			"total_time": schema.Int64Attribute{
				Computed:    true,
				Description: "The total duration from job submission to job end, in seconds.",
			},
			"signature": schema.StringAttribute{
				Computed:    true,
				Description: "The SQL job signature.",
			},
			"ext_plant_from": schema.StringAttribute{
				Computed:    true,
				Description: "The upstream platform from which the job was submitted.",
			},
			"ext_node_id": schema.StringAttribute{
				Computed:    true,
				Description: "The upstream node ID associated with the job.",
			},
			"ext_node_on_duty": schema.StringAttribute{
				Computed:    true,
				Description: "The account ID of the task owner.",
			},
			"input_bytes": schema.Float64Attribute{
				Computed:    true,
				Description: "The amount of data scanned by the job.",
			},
			"scene_results": schema.ListAttribute{
				Computed:    true,
				ElementType: jobSceneResultObjectType,
				Description: "The intelligent diagnosis results of the job.",
			},
			"job_sub_status_list": schema.ListAttribute{
				Computed:    true,
				ElementType: jobSubStatusObjectType,
				Description: "The list of sub-statuses in the job lifecycle.",
			},
		},
	}
}

func (d *jobDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model jobModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceId := model.InstanceId.ValueString()
	if instanceId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", jobTypeName),
			"instance_id must not be empty.",
		)
		return
	}

	client := d.Meta()
	action := jobInfoAction(instanceId)
	response, err := jobGet(ctx, client, action)
	logs.AddDebug(action, response, map[string]interface{}{"instanceId": instanceId})
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"OBJECT_NOT_EXIST"}) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: job not found", jobTypeName),
				fmt.Sprintf("The MaxCompute job instance %q does not exist: %s", instanceId, err.Error()),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetJobInfo", jobTypeName),
			errs.WrapErrorf(err, errs.DataDefaultErrorMsg, jobTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	if notFoundReason := jobNotFoundReason(response); notFoundReason != "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: job not found", jobTypeName),
			fmt.Sprintf("The MaxCompute job instance %q does not exist: %s", instanceId, notFoundReason),
		)
		return
	}

	data, ok := jobData(response)
	if !ok {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing response", jobTypeName),
			fmt.Sprintf("The GetJobInfo response did not contain a data object for instance %q. Top-level response fields: %s.", instanceId, jobResponseFields(response)),
		)
		return
	}

	model, diags := jobModelFromAPI(instanceId, data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func jobInfoAction(instanceId string) string {
	return fmt.Sprintf("/api/v1/jobs/%s/info", url.PathEscape(instanceId))
}

func jobGet(ctx context.Context, client *tfclient.AliyunClient, action string) (map[string]interface{}, error) {
	return helper.RetryWithPolicy(ctx, jobReadTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RoaWithContext(ctx, "GET", "MaxCompute", "2022-01-04", action, nil, nil, nil)
	})
}

func jobNotFoundReason(response map[string]interface{}) string {
	for key, value := range response {
		normalizedKey := strings.ToLower(strings.ReplaceAll(key, "_", ""))
		if normalizedKey == "errorcode" {
			errorCode, ok := value.(string)
			if ok && errorCode == "OBJECT_NOT_EXIST" {
				return "GetJobInfo returned OBJECT_NOT_EXIST in a successful HTTP response."
			}
		}
	}
	if len(response) == 1 {
		requestId, ok := response["requestId"].(string)
		if ok && requestId != "" {
			return "GetJobInfo returned only requestId without a data object; classified as OBJECT_NOT_EXIST."
		}
	}
	return ""
}

func jobResponseFields(response map[string]interface{}) string {
	fields := make([]string, 0, len(response))
	for field := range response {
		fields = append(fields, field)
	}
	sort.Strings(fields)
	return strings.Join(fields, ", ")
}

func jobData(response map[string]interface{}) (map[string]interface{}, bool) {
	if response == nil {
		return nil, false
	}
	data, ok := response["data"].(map[string]interface{})
	return data, ok
}

func jobModelFromAPI(instanceId string, data map[string]interface{}) (jobModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	raw, err := json.Marshal(data)
	if err != nil {
		diags.AddError(fmt.Sprintf("Reading %s: encoding response", jobTypeName), err.Error())
		return jobModel{}, diags
	}
	var payload jobAPIResponse
	if err := json.Unmarshal(raw, &payload); err != nil {
		diags.AddError(fmt.Sprintf("Reading %s: decoding response", jobTypeName), err.Error())
		return jobModel{}, diags
	}
	if payload.InstanceId != nil && *payload.InstanceId != instanceId {
		diags.AddError(
			fmt.Sprintf("Reading %s: unexpected job identity", jobTypeName),
			fmt.Sprintf("Requested instance %q, but GetJobInfo returned instance %q.", instanceId, *payload.InstanceId),
		)
		return jobModel{}, diags
	}

	sceneResults, sceneDiags := jobSceneResults(payload.SceneResults)
	diags.Append(sceneDiags...)
	subStatuses, subStatusDiags := jobSubStatusList(payload.JobSubStatusList)
	diags.Append(subStatusDiags...)
	if diags.HasError() {
		return jobModel{}, diags
	}

	return jobModel{
		Id:               types.StringValue(instanceId),
		InstanceId:       types.StringValue(instanceId),
		TenantId:         jobString(payload.TenantId),
		Region:           jobString(payload.Region),
		JobOwner:         jobString(payload.JobOwner),
		Project:          jobString(payload.Project),
		JobType:          jobString(payload.JobType),
		Priority:         jobInt64(payload.Priority),
		Status:           jobString(payload.Status),
		QuotaNickname:    jobString(payload.QuotaNickname),
		QuotaType:        jobString(payload.QuotaType),
		CuUsage:          jobInt64(payload.CuUsage),
		MemoryUsage:      jobInt64(payload.MemoryUsage),
		SubmittedAtTime:  jobInt64(payload.SubmittedAtTime),
		WaitingTime:      jobInt64(payload.WaitingTime),
		RunningAtTime:    jobInt64(payload.RunningAtTime),
		RunningTime:      jobInt64(payload.RunningTime),
		EndAtTime:        jobInt64(payload.EndAtTime),
		TotalTime:        jobInt64(payload.TotalTime),
		Signature:        jobString(payload.Signature),
		ExtPlantFrom:     jobString(payload.ExtPlantFrom),
		ExtNodeId:        jobString(payload.ExtNodeId),
		ExtNodeOnDuty:    jobString(payload.ExtNodeOnDuty),
		InputBytes:       jobFloat64(payload.InputBytes),
		SceneResults:     sceneResults,
		JobSubStatusList: subStatuses,
	}, diags
}

func jobSceneResults(items []jobSceneResultAPI) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics
	if items == nil {
		return types.ListNull(jobSceneResultObjectType), diags
	}
	values := make([]attr.Value, 0, len(items))
	for _, item := range items {
		var params types.Map
		if item.Params == nil {
			params = types.MapNull(types.StringType)
		} else {
			paramsValues := make(map[string]attr.Value, len(item.Params))
			for key, value := range item.Params {
				paramsValues[key] = types.StringValue(value)
			}
			paramsValue, paramsDiags := types.MapValue(types.StringType, paramsValues)
			diags.Append(paramsDiags...)
			params = paramsValue
		}
		object, objectDiags := types.ObjectValue(jobSceneResultObjectType.AttrTypes, map[string]attr.Value{
			"scene_tag":   jobString(item.SceneTag),
			"scene":       jobString(item.Scene),
			"type":        jobString(item.Type),
			"summary":     jobString(item.Summary),
			"description": jobString(item.Description),
			"params":      params,
		})
		diags.Append(objectDiags...)
		values = append(values, object)
	}
	if diags.HasError() {
		return types.ListNull(jobSceneResultObjectType), diags
	}
	list, listDiags := types.ListValue(jobSceneResultObjectType, values)
	diags.Append(listDiags...)
	return list, diags
}

func jobSubStatusList(items []jobSubStatusAPI) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics
	if items == nil {
		return types.ListNull(jobSubStatusObjectType), diags
	}
	values := make([]attr.Value, 0, len(items))
	for _, item := range items {
		object, objectDiags := types.ObjectValue(jobSubStatusObjectType.AttrTypes, map[string]attr.Value{
			"code":        jobInt64(item.Code),
			"start_time":  jobString(item.StartTime),
			"description": jobString(item.Description),
		})
		diags.Append(objectDiags...)
		values = append(values, object)
	}
	if diags.HasError() {
		return types.ListNull(jobSubStatusObjectType), diags
	}
	list, listDiags := types.ListValue(jobSubStatusObjectType, values)
	diags.Append(listDiags...)
	return list, diags
}

func jobString(value *string) types.String {
	if value == nil {
		return types.StringNull()
	}
	return types.StringValue(*value)
}

func jobInt64(value *int64) types.Int64 {
	if value == nil {
		return types.Int64Null()
	}
	return types.Int64Value(*value)
}

func jobFloat64(value *float64) types.Float64 {
	if value == nil {
		return types.Float64Null()
	}
	return types.Float64Value(*value)
}
