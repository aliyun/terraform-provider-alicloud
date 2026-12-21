package maxcompute

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnitJobModelFromAPI(t *testing.T) {
	ctx := context.Background()
	response := map[string]interface{}{
		"data": map[string]interface{}{
			"instanceId":      "2024111510000000abcd",
			"tenantId":        "tenant-123",
			"region":          "cn-hangzhou",
			"jobOwner":        "owner",
			"project":         "project_x",
			"jobType":         "SQL",
			"priority":        float64(8),
			"status":          "terminated",
			"quotaNickname":   "quota-a",
			"quotaType":       "subscription",
			"cuUsage":         float64(10),
			"memoryUsage":     float64(40),
			"submittedAtTime": float64(1700000000),
			"waitingTime":     float64(3),
			"runningAtTime":   float64(1700000003),
			"runningTime":     float64(12),
			"endAtTime":       float64(1700000015),
			"totalTime":       float64(15),
			"signature":       "signature-a",
			"extPlantFrom":    "platform-a",
			"extNodeId":       "node-a",
			"extNodeOnDuty":   "account-a",
			"inputBytes":      float64(1234.5),
			"sceneResults": []interface{}{
				map[string]interface{}{
					"sceneTag":    "tag-a",
					"scene":       "scene-a",
					"type":        "warning",
					"summary":     "summary-a",
					"description": "description-a",
					"params":      map[string]interface{}{"key-a": "value-a", "key-b": "value-b"},
				},
			},
			"jobSubStatusList": []interface{}{
				map[string]interface{}{
					"code":        float64(1010),
					"startTime":   "2025-03-05 00:04:15.717364 +0800",
					"description": "Waiting for scheduling",
				},
			},
		},
	}

	data, ok := jobData(response)
	if !ok {
		t.Fatal("jobData(response) = false, want true")
	}
	model, diags := jobModelFromAPI("2024111510000000abcd", data)
	if diags.HasError() {
		t.Fatalf("jobModelFromAPI returned diagnostics: %v", diags)
	}

	if got := model.Id.ValueString(); got != "2024111510000000abcd" {
		t.Errorf("id = %q, want requested instance ID", got)
	}
	if got := model.InstanceId.ValueString(); got != "2024111510000000abcd" {
		t.Errorf("instance_id = %q, want requested instance ID", got)
	}
	stringsToCheck := map[string]struct {
		got  types.String
		want string
	}{
		"tenant_id":        {model.TenantId, "tenant-123"},
		"region":           {model.Region, "cn-hangzhou"},
		"job_owner":        {model.JobOwner, "owner"},
		"project":          {model.Project, "project_x"},
		"job_type":         {model.JobType, "SQL"},
		"status":           {model.Status, "terminated"},
		"quota_nickname":   {model.QuotaNickname, "quota-a"},
		"quota_type":       {model.QuotaType, "subscription"},
		"signature":        {model.Signature, "signature-a"},
		"ext_plant_from":   {model.ExtPlantFrom, "platform-a"},
		"ext_node_id":      {model.ExtNodeId, "node-a"},
		"ext_node_on_duty": {model.ExtNodeOnDuty, "account-a"},
	}
	for name, check := range stringsToCheck {
		if check.got.IsNull() || check.got.ValueString() != check.want {
			t.Errorf("%s = %v, want %q", name, check.got, check.want)
		}
	}
	integersToCheck := map[string]struct {
		got  types.Int64
		want int64
	}{
		"priority":          {model.Priority, 8},
		"cu_usage":          {model.CuUsage, 10},
		"memory_usage":      {model.MemoryUsage, 40},
		"submitted_at_time": {model.SubmittedAtTime, 1700000000},
		"waiting_time":      {model.WaitingTime, 3},
		"running_at_time":   {model.RunningAtTime, 1700000003},
		"running_time":      {model.RunningTime, 12},
		"end_at_time":       {model.EndAtTime, 1700000015},
		"total_time":        {model.TotalTime, 15},
	}
	for name, check := range integersToCheck {
		if check.got.IsNull() || check.got.ValueInt64() != check.want {
			t.Errorf("%s = %v, want %d", name, check.got, check.want)
		}
	}
	if model.InputBytes.IsNull() || model.InputBytes.ValueFloat64() != 1234.5 {
		t.Errorf("input_bytes = %v, want 1234.5", model.InputBytes)
	}

	var scenes []jobSceneResultModel
	if diags := model.SceneResults.ElementsAs(ctx, &scenes, false); diags.HasError() {
		t.Fatalf("scene_results ElementsAs returned diagnostics: %v", diags)
	}
	if len(scenes) != 1 {
		t.Fatalf("scene_results length = %d, want 1", len(scenes))
	}
	if got := scenes[0].SceneTag.ValueString(); got != "tag-a" {
		t.Errorf("scene_tag = %q, want tag-a", got)
	}
	if got := scenes[0].Scene.ValueString(); got != "scene-a" {
		t.Errorf("scene = %q, want scene-a", got)
	}
	if got := scenes[0].Type.ValueString(); got != "warning" {
		t.Errorf("scene type = %q, want warning", got)
	}
	if got := scenes[0].Summary.ValueString(); got != "summary-a" {
		t.Errorf("summary = %q, want summary-a", got)
	}
	if got := scenes[0].Description.ValueString(); got != "description-a" {
		t.Errorf("description = %q, want description-a", got)
	}
	params := scenes[0].Params.Elements()
	if len(params) != 2 || params["key-a"].(types.String).ValueString() != "value-a" {
		t.Errorf("params = %v, want two mapped values", params)
	}

	var subStatuses []jobSubStatusModel
	if diags := model.JobSubStatusList.ElementsAs(ctx, &subStatuses, false); diags.HasError() {
		t.Fatalf("job_sub_status_list ElementsAs returned diagnostics: %v", diags)
	}
	if len(subStatuses) != 1 {
		t.Fatalf("job_sub_status_list length = %d, want 1", len(subStatuses))
	}
	if got := subStatuses[0].Code.ValueInt64(); got != 1010 {
		t.Errorf("sub-status code = %d, want 1010", got)
	}
	if got := subStatuses[0].StartTime.ValueString(); got != "2025-03-05 00:04:15.717364 +0800" {
		t.Errorf("start_time = %q, want API timestamp", got)
	}
	if got := subStatuses[0].Description.ValueString(); got != "Waiting for scheduling" {
		t.Errorf("sub-status description = %q, want API description", got)
	}
}

func TestUnitJobOptionalFieldsRemainNull(t *testing.T) {
	model, diags := jobModelFromAPI("job-empty", map[string]interface{}{
		"instanceId":   "job-empty",
		"sceneResults": []interface{}{},
	})
	if diags.HasError() {
		t.Fatalf("jobModelFromAPI returned diagnostics: %v", diags)
	}
	if !model.CuUsage.IsNull() || !model.MemoryUsage.IsNull() || !model.InputBytes.IsNull() || !model.Status.IsNull() {
		t.Error("omitted scalar fields must remain null")
	}
	if model.SceneResults.IsNull() || len(model.SceneResults.Elements()) != 0 {
		t.Errorf("explicit empty scene_results = %v, want an empty list", model.SceneResults)
	}
	if !model.JobSubStatusList.IsNull() {
		t.Errorf("omitted job_sub_status_list = %v, want null", model.JobSubStatusList)
	}
}

func TestUnitJobRejectsMalformedResponse(t *testing.T) {
	for _, testCase := range []struct {
		name  string
		data  map[string]interface{}
		field string
	}{
		{"fractional integer", map[string]interface{}{"priority": 1.5}, "priority"},
		{"invalid double", map[string]interface{}{"inputBytes": "not-a-number"}, "inputBytes"},
		{"invalid scene list", map[string]interface{}{"sceneResults": "not-a-list"}, "sceneResults"},
		{"invalid nested integer", map[string]interface{}{"jobSubStatusList": []interface{}{map[string]interface{}{"code": "bad"}}}, "code"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			_, diags := jobModelFromAPI("job-bad", testCase.data)
			if !diags.HasError() {
				t.Fatal("jobModelFromAPI accepted malformed data")
			}
			if !strings.Contains(diags.Errors()[0].Detail(), testCase.field) {
				t.Errorf("diagnostic %q does not identify %q", diags.Errors()[0].Detail(), testCase.field)
			}
		})
	}

	_, diags := jobModelFromAPI("requested", map[string]interface{}{"instanceId": "different"})
	if !diags.HasError() || !strings.Contains(diags.Errors()[0].Detail(), "returned instance") {
		t.Errorf("mismatched response identity diagnostics = %v", diags)
	}
	if _, ok := jobData(nil); ok {
		t.Error("jobData(nil) = true, want false")
	}
	if _, ok := jobData(map[string]interface{}{"other": "value"}); ok {
		t.Error("jobData accepted a response without data")
	}
}

func TestUnitJobNotFoundEnvelope(t *testing.T) {
	for _, field := range []string{"errorCode", "ErrorCode", "error_code"} {
		response := map[string]interface{}{
			"httpCode": float64(200),
			field:      "OBJECT_NOT_EXIST",
			"errorMsg": "This object does not exist.",
			"data":     nil,
		}
		if reason := jobNotFoundReason(response); !strings.Contains(reason, "returned OBJECT_NOT_EXIST") {
			t.Errorf("jobNotFoundReason(%q) = %q, want explicit error-code classification", field, reason)
		}
	}
	if reason := jobNotFoundReason(map[string]interface{}{"requestId": "request-1"}); !strings.Contains(reason, "only requestId") {
		t.Errorf("requestId-only response reason = %q, want live empty-envelope classification", reason)
	}
	for _, response := range []map[string]interface{}{
		{"errorCode": "INTERNAL_SERVER_ERROR"},
		{"requestId": "request-1", "errorCode": "INTERNAL_SERVER_ERROR"},
		{},
		nil,
	} {
		if reason := jobNotFoundReason(response); reason != "" {
			t.Errorf("jobNotFoundReason(%v) = %q, want no classification", response, reason)
		}
	}
	if got := jobResponseFields(map[string]interface{}{"requestId": "id", "data": nil}); got != "data, requestId" {
		t.Errorf("jobResponseFields = %q, want sorted field names", got)
	}
}

func TestUnitJobInfoActionEscapesInstanceID(t *testing.T) {
	const instanceId = "job/part?#% space"
	const wantAction = "/api/v1/jobs/job%2Fpart%3F%23%25%20space/info"

	action := jobInfoAction(instanceId)
	if action != wantAction {
		t.Fatalf("jobInfoAction() = %q, want %q", action, wantAction)
	}
	escapedId := strings.TrimSuffix(strings.TrimPrefix(action, "/api/v1/jobs/"), "/info")
	if strings.Contains(escapedId, "/") {
		t.Errorf("escaped instance ID %q contains a path separator", escapedId)
	}
	decodedId, err := url.PathUnescape(escapedId)
	if err != nil || decodedId != instanceId {
		t.Errorf("PathUnescape(%q) = %q, %v; want original instance ID %q", escapedId, decodedId, err, instanceId)
	}

	model, diags := jobModelFromAPI(instanceId, map[string]interface{}{"instanceId": instanceId})
	if diags.HasError() {
		t.Fatalf("jobModelFromAPI returned diagnostics: %v", diags)
	}
	if got := model.Id.ValueString(); got != instanceId {
		t.Errorf("id = %q, want original instance ID %q", got, instanceId)
	}
	if got := model.InstanceId.ValueString(); got != instanceId {
		t.Errorf("instance_id = %q, want original instance ID %q", got, instanceId)
	}
}

func TestUnitJobSchema(t *testing.T) {
	dataSource := &jobDataSource{}
	response := datasource.SchemaResponse{}
	dataSource.Schema(context.Background(), datasource.SchemaRequest{}, &response)
	if len(response.Schema.Attributes) != 26 {
		t.Errorf("schema attribute count = %d, want 26", len(response.Schema.Attributes))
	}
	instanceId, ok := response.Schema.Attributes["instance_id"].(schema.StringAttribute)
	if !ok || !instanceId.Required || instanceId.Optional || instanceId.Computed {
		t.Errorf("instance_id attribute = %#v, want required-only string", response.Schema.Attributes["instance_id"])
	}
	if _, ok := response.Schema.Attributes["input_bytes"].(schema.Float64Attribute); !ok {
		t.Errorf("input_bytes attribute = %T, want schema.Float64Attribute", response.Schema.Attributes["input_bytes"])
	}
}
