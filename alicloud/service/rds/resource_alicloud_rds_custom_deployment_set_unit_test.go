package rds

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	cty "github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnitRdsCustomDeploymentSetCheckRCInstanceResults(t *testing.T) {
	tests := []struct {
		name         string
		statusCode   int
		results      interface{}
		requestedIds []interface{}
		wantErr      string
	}{
		{
			name:       "success entries pass",
			statusCode: http.StatusOK,
			results:    []interface{}{map[string]interface{}{"RCInstanceId": "rm-1", "Status": "Success", "ErrorMessage": "completed"}},
		},
		{
			name:       "a failed entry with a message is reported",
			statusCode: http.StatusOK,
			results:    []interface{}{map[string]interface{}{"RCInstanceId": "rm-1", "Status": "Failed", "ErrorMessage": "quota exceeded"}},
			wantErr:    "rm-1(Failed: quota exceeded)",
		},
		{
			name:       "a failed entry without a message is reported",
			statusCode: http.StatusOK,
			results:    []interface{}{map[string]interface{}{"RCInstanceId": "rm-1", "Status": "Failed"}},
			wantErr:    "rm-1(Failed)",
		},
		{
			name:       "an undocumented status is not skipped",
			statusCode: http.StatusOK,
			results:    []interface{}{map[string]interface{}{"RCInstanceId": "rm-1", "Status": "Pending"}},
			wantErr:    "rm-1(Pending)",
		},
		{
			name:       "missing Results is an error",
			statusCode: http.StatusOK,
			results:    nil,
			wantErr:    "returned no Results to verify",
		},
		{
			name:       "empty Results is an error",
			statusCode: http.StatusOK,
			results:    []interface{}{},
			wantErr:    "returned no Results to verify",
		},
		{
			name:       "a non-collection Results shape is an error",
			statusCode: http.StatusOK,
			results:    "all done",
			wantErr:    "unrecognized Results shape",
		},
		{
			name:       "a non-object Results entry is an error",
			statusCode: http.StatusOK,
			results:    []interface{}{"rm-1"},
			wantErr:    "unrecognized Results entry",
		},
		{
			name:       "a non-string Status is an error",
			statusCode: http.StatusOK,
			results:    []interface{}{map[string]interface{}{"RCInstanceId": "rm-1", "Status": 42}},
			wantErr:    "without a parsable Status",
		},
		{
			name:       "an empty Status is an error",
			statusCode: http.StatusOK,
			results:    []interface{}{map[string]interface{}{"RCInstanceId": "rm-1", "Status": ""}},
			wantErr:    "without a parsable Status",
		},
		{
			name:       "a bare single-entry object converges to one entry",
			statusCode: http.StatusOK,
			results:    map[string]interface{}{"RCInstanceId": "rm-1", "Status": "Success"},
		},
		{
			name:       "a bare single-entry object still reports failure",
			statusCode: http.StatusOK,
			results:    map[string]interface{}{"RCInstanceId": "rm-1", "Status": "Failed"},
			wantErr:    "rm-1(Failed)",
		},
		{
			name:       "201 empty response is a success",
			statusCode: http.StatusCreated,
			results:    nil,
		},
		{
			name:       "201 empty Results is a success",
			statusCode: http.StatusCreated,
			results:    []interface{}{},
		},
		{
			name:       "201 with a failed entry is reported",
			statusCode: http.StatusCreated,
			results:    []interface{}{map[string]interface{}{"RCInstanceId": "rm-1", "Status": "Failed"}},
			wantErr:    "rm-1(Failed)",
		},
		{
			name:       "201 with a malformed Results shape is an error",
			statusCode: http.StatusCreated,
			results:    "all done",
			wantErr:    "unrecognized Results shape",
		},
		{
			name:       "unknown status without Results is an error",
			statusCode: 0,
			results:    nil,
			wantErr:    "returned no Results to verify",
		},
		{
			name:       "successful result without identity is an error",
			statusCode: http.StatusOK,
			results:    []interface{}{map[string]interface{}{"Status": "Success"}},
			wantErr:    "without a valid RCInstanceId",
		},
		{
			name:       "foreign successful result is an error",
			statusCode: http.StatusOK,
			results:    []interface{}{map[string]interface{}{"RCInstanceId": "rm-other", "Status": "Success"}},
			wantErr:    "unexpected RCInstanceId rm-other",
		},
		{
			name:       "duplicate successful result is an error",
			statusCode: http.StatusOK,
			results: []interface{}{
				map[string]interface{}{"RCInstanceId": "rm-1", "Status": "Success"},
				map[string]interface{}{"RCInstanceId": "rm-1", "Status": "Success"},
			},
			wantErr: "duplicate results for RCInstanceId rm-1",
		},
		{
			name:       "successful subset is an error",
			statusCode: http.StatusOK,
			results:    []interface{}{map[string]interface{}{"RCInstanceId": "rm-1", "Status": "Success"}},
			requestedIds: []interface{}{
				"rm-1", "rm-2",
			},
			wantErr: "no successful result for requested RCInstanceId rm-2",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := map[string]interface{}{"RequestId": "test-request"}
			if tt.results != nil {
				response["Results"] = tt.results
			}
			requestedIds := tt.requestedIds
			if requestedIds == nil {
				requestedIds = []interface{}{"rm-1"}
			}
			err := checkRCInstanceResults(response, tt.statusCode, "AddRCInstancesToDeploymentSet", requestedIds)
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func deploymentSetEntry(id string, members []string) map[string]interface{} {
	instanceIds := make([]interface{}, 0, len(members))
	for _, member := range members {
		instanceIds = append(instanceIds, member)
	}
	return map[string]interface{}{
		"DeploymentSetId":    id,
		"DeploymentStrategy": "Availability",
		"InstanceIds":        map[string]interface{}{"InstanceId": instanceIds},
	}
}

// describeDeploymentSetResponse builds a DescribeRCDeploymentSets body whose
// deployment set currently reports the given members, mirroring the shapes
// RdsServiceV2.DescribeRdsCustomDeploymentSet parses
// ($.DeploymentSets.DeploymentSet[*] and $.InstanceIds.InstanceId).
func describeDeploymentSetResponse(members []string) map[string]interface{} {
	return map[string]interface{}{
		"DeploymentSets": map[string]interface{}{
			"DeploymentSet": []interface{}{deploymentSetEntry("ds-test", members)},
		},
	}
}

func writeDeploymentSetJSON(t *testing.T, w http.ResponseWriter, body map[string]interface{}) {
	t.Helper()
	writeDeploymentSetJSONWithStatus(t, w, http.StatusOK, body)
}

func writeDeploymentSetJSONWithStatus(t *testing.T, w http.ResponseWriter, status int, body map[string]interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if body == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Error(err)
	}
}

func TestUnitRdsCustomDeploymentSetCreateWaitsForMembershipConvergence(t *testing.T) {
	var actions []string
	describeCalls := 0
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		actions = append(actions, r.Form.Get("Action"))
		switch r.Form.Get("Action") {
		case "CreateRCDeploymentSet":
			writeDeploymentSetJSON(t, w, map[string]interface{}{"DeploymentSetId": "ds-test", "RequestId": "create-request"})
		case "AddRCInstancesToDeploymentSet":
			assert.Equal(t, "rm-member-1", r.Form.Get("RCInstanceIds"))
			assert.Equal(t, "true", r.Form.Get("Force"))
			writeDeploymentSetJSON(t, w, map[string]interface{}{"RequestId": "add-request", "Results": []interface{}{map[string]interface{}{"RCInstanceId": "rm-member-1", "Status": "Success"}}})
		case "DescribeRCDeploymentSets":
			describeCalls++
			if describeCalls == 1 {
				writeDeploymentSetJSON(t, w, describeDeploymentSetResponse(nil))
				return
			}
			writeDeploymentSetJSON(t, w, describeDeploymentSetResponse([]string{"rm-member-1"}))
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, map[string]interface{}{
		"rc_instance_ids": []interface{}{"rm-member-1"}, "force": true,
	})
	d.MarkNewResource()
	require.NoError(t, resourceAliCloudRdsCustomDeploymentSetCreateContext(context.Background(), d, client))
	assert.Equal(t, "ds-test", d.Id())
	assert.ElementsMatch(t, []interface{}{"rm-member-1"}, d.Get("rc_instance_ids").(*schema.Set).List())
	assert.Equal(t, []string{"CreateRCDeploymentSet", "AddRCInstancesToDeploymentSet", "DescribeRCDeploymentSets", "DescribeRCDeploymentSets"}, actions)
}

// applyCustomDeploymentSetMembers runs one real gRPC ApplyResourceChange on
// alicloud_rds_custom_deployment_set, moving the state member set from
// priorMembers to plannedMembers, and returns the apply response, the
// resulting state and the recorded RPC action sequence.
func applyCustomDeploymentSetMembers(t *testing.T, handler http.HandlerFunc, priorMembers, plannedMembers []string) (*tfprotov5.ApplyResourceChangeResponse, cty.Value, []string) {
	t.Helper()
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		actions = append(actions, r.Form.Get("Action"))
		handler(w, r)
	})
	res := resourceAliCloudRdsCustomDeploymentSet()
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_rds_custom_deployment_set": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), terraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()

	stringSetValue := func(members []string) cty.Value {
		values := make([]cty.Value, 0, len(members))
		for _, member := range members {
			values = append(values, cty.StringVal(member))
		}
		if len(values) == 0 {
			return cty.SetValEmpty(cty.String)
		}
		return cty.SetVal(values)
	}

	base := make(map[string]cty.Value, len(attributeTypes))
	for name, attributeType := range attributeTypes {
		base[name] = cty.NullVal(attributeType)
	}
	base["id"] = cty.StringVal("ds-test")

	prior := cloneCtyObject(base)
	prior["rc_instance_ids"] = stringSetValue(priorMembers)
	planned := cloneCtyObject(base)
	planned["rc_instance_ids"] = stringSetValue(plannedMembers)

	response, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:     "alicloud_rds_custom_deployment_set",
		PriorState:   &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, cty.ObjectVal(prior), valueType)},
		PlannedState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, cty.ObjectVal(planned), valueType)},
		Config:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, cty.ObjectVal(planned), valueType)},
	})
	require.NoError(t, err)
	newValue, err := msgpack.Unmarshal(response.NewState.MsgPack, valueType)
	require.NoError(t, err)
	return response, newValue, actions
}

func updateCustomDeploymentSetMembersForError(t *testing.T, handler http.HandlerFunc, priorMembers, plannedMembers []string) (*schema.ResourceData, diag.Diagnostics, []string) {
	t.Helper()
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		actions = append(actions, r.Form.Get("Action"))
		handler(w, r)
	})
	res := resourceAliCloudRdsCustomDeploymentSet()
	interfaceMembers := func(members []string) []interface{} {
		result := make([]interface{}, 0, len(members))
		for _, member := range members {
			result = append(result, member)
		}
		return result
	}
	priorData := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"rc_instance_ids": interfaceMembers(priorMembers)})
	priorData.SetId("ds-test")
	priorState := priorData.State()
	config := terraform.NewResourceConfigRaw(map[string]interface{}{"rc_instance_ids": interfaceMembers(plannedMembers)})
	diff, err := res.Diff(context.Background(), priorState, config, nil)
	require.NoError(t, err)
	require.NotNil(t, diff)
	applied, diagnostics := res.Apply(context.Background(), priorState, diff, client)
	require.NotNil(t, applied)
	data, err := schema.InternalMap(res.Schema).Data(applied, nil)
	require.NoError(t, err)
	return data, diagnostics, actions
}

func TestUnitRdsCustomDeploymentSetUpdateRemovalWaitsForConvergence(t *testing.T) {
	describeCalls := 0
	response, newValue, actions := applyCustomDeploymentSetMembers(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "RemoveRCInstancesFromDeploymentSet":
			writeDeploymentSetJSON(t, w, map[string]interface{}{"RequestId": "remove-request", "Results": []interface{}{map[string]interface{}{"RCInstanceId": "rm-member-1", "Status": "Success"}}})
		case "DescribeRCDeploymentSets":
			describeCalls++
			if describeCalls == 1 {
				writeDeploymentSetJSON(t, w, describeDeploymentSetResponse([]string{"rm-member-1"}))
				return
			}
			writeDeploymentSetJSON(t, w, describeDeploymentSetResponse(nil))
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}, []string{"rm-member-1"}, nil)

	require.False(t, diagnosticsHaveError(response.Diagnostics))
	assert.Equal(t, 0, newValue.GetAttr("rc_instance_ids").LengthInt())
	assert.Equal(t, "ds-test", newValue.GetAttr("id").AsString())
	assert.Equal(t, []string{"RemoveRCInstancesFromDeploymentSet", "DescribeRCDeploymentSets", "DescribeRCDeploymentSets"}, actions)
}

func TestUnitRdsCustomDeploymentSetUpdateAddWaitsForConvergence(t *testing.T) {
	describeCalls := 0
	response, newValue, actions := applyCustomDeploymentSetMembers(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "AddRCInstancesToDeploymentSet":
			writeDeploymentSetJSON(t, w, map[string]interface{}{"RequestId": "add-request", "Results": []interface{}{map[string]interface{}{"RCInstanceId": "rm-member-1", "Status": "Success"}}})
		case "DescribeRCDeploymentSets":
			describeCalls++
			if describeCalls == 1 {
				writeDeploymentSetJSON(t, w, describeDeploymentSetResponse(nil))
				return
			}
			writeDeploymentSetJSON(t, w, describeDeploymentSetResponse([]string{"rm-member-1"}))
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}, nil, []string{"rm-member-1"})

	require.False(t, diagnosticsHaveError(response.Diagnostics))
	members := newValue.GetAttr("rc_instance_ids")
	require.Equal(t, 1, members.LengthInt())
	assert.Equal(t, "rm-member-1", members.AsValueSlice()[0].AsString())
	assert.Equal(t, []string{"AddRCInstancesToDeploymentSet", "DescribeRCDeploymentSets", "DescribeRCDeploymentSets"}, actions)
}

func TestUnitRdsCustomDeploymentSetUpdateSwapWaitsForConvergence(t *testing.T) {
	describeCalls := 0
	response, newValue, actions := applyCustomDeploymentSetMembers(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "RemoveRCInstancesFromDeploymentSet":
			assert.Equal(t, "rm-member-1", r.Form.Get("RCInstanceIds"))
			writeDeploymentSetJSON(t, w, map[string]interface{}{"RequestId": "remove-request", "Results": []interface{}{map[string]interface{}{"RCInstanceId": "rm-member-1", "Status": "Success"}}})
		case "AddRCInstancesToDeploymentSet":
			assert.Equal(t, "rm-member-2", r.Form.Get("RCInstanceIds"))
			writeDeploymentSetJSON(t, w, map[string]interface{}{"RequestId": "add-request", "Results": []interface{}{map[string]interface{}{"RCInstanceId": "rm-member-2", "Status": "Success"}}})
		case "DescribeRCDeploymentSets":
			describeCalls++
			if describeCalls == 1 {
				writeDeploymentSetJSON(t, w, describeDeploymentSetResponse([]string{"rm-member-1"}))
				return
			}
			writeDeploymentSetJSON(t, w, describeDeploymentSetResponse([]string{"rm-member-2"}))
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}, []string{"rm-member-1"}, []string{"rm-member-2"})

	require.False(t, diagnosticsHaveError(response.Diagnostics))
	members := newValue.GetAttr("rc_instance_ids").AsValueSlice()
	require.Len(t, members, 1)
	assert.Equal(t, "rm-member-2", members[0].AsString())
	assert.Equal(t, []string{"RemoveRCInstancesFromDeploymentSet", "AddRCInstancesToDeploymentSet", "DescribeRCDeploymentSets", "DescribeRCDeploymentSets"}, actions)
}

func TestUnitRdsCustomDeploymentSetUpdateSwapFailureRecoversAndRetries(t *testing.T) {
	remoteMembers := []string{"rm-member-1"}
	addAttempts := 0
	handler := func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "RemoveRCInstancesFromDeploymentSet":
			assert.Equal(t, "rm-member-1", r.Form.Get("RCInstanceIds"))
			remoteMembers = nil
			writeDeploymentSetJSON(t, w, map[string]interface{}{"RequestId": "remove-request", "Results": []interface{}{map[string]interface{}{"RCInstanceId": "rm-member-1", "Status": "Success"}}})
		case "AddRCInstancesToDeploymentSet":
			assert.Equal(t, "rm-member-2", r.Form.Get("RCInstanceIds"))
			addAttempts++
			if addAttempts == 1 {
				writeDeploymentSetJSON(t, w, map[string]interface{}{"RequestId": "add-request", "Results": []interface{}{map[string]interface{}{"RCInstanceId": "rm-member-2", "Status": "Failed", "ErrorMessage": "member is not ready"}}})
				return
			}
			remoteMembers = []string{"rm-member-2"}
			writeDeploymentSetJSON(t, w, map[string]interface{}{"RequestId": "add-request", "Results": []interface{}{map[string]interface{}{"RCInstanceId": "rm-member-2", "Status": "Success"}}})
		case "DescribeRCDeploymentSets":
			writeDeploymentSetJSON(t, w, describeDeploymentSetResponse(remoteMembers))
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}

	data, diagnostics, firstActions := updateCustomDeploymentSetMembersForError(t, handler, []string{"rm-member-1"}, []string{"rm-member-2"})
	require.True(t, diagnostics.HasError())
	assert.Empty(t, data.Get("rc_instance_ids").(*schema.Set).List())
	assert.Equal(t, []string{"RemoveRCInstancesFromDeploymentSet", "AddRCInstancesToDeploymentSet", "DescribeRCDeploymentSets"}, firstActions)

	response, newValue, secondActions := applyCustomDeploymentSetMembers(t, handler, nil, []string{"rm-member-2"})
	require.False(t, diagnosticsHaveError(response.Diagnostics))
	members := newValue.GetAttr("rc_instance_ids").AsValueSlice()
	require.Len(t, members, 1)
	assert.Equal(t, "rm-member-2", members[0].AsString())
	assert.Equal(t, []string{"AddRCInstancesToDeploymentSet", "DescribeRCDeploymentSets"}, secondActions)
	assert.Equal(t, 2, addAttempts)
}

func TestUnitRdsCustomDeploymentSetUpdateConvergenceFailureRecoversActualState(t *testing.T) {
	remoteMembers := []string{"rm-member-1"}
	pollErrors := 1
	addAttempts := 0
	removeAttempts := 0
	handler := func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "RemoveRCInstancesFromDeploymentSet":
			removeAttempts++
			assert.Equal(t, "rm-member-1", r.Form.Get("RCInstanceIds"))
			remoteMembers = nil
			writeDeploymentSetJSONWithStatus(t, w, http.StatusCreated, nil)
		case "AddRCInstancesToDeploymentSet":
			addAttempts++
			assert.Equal(t, "rm-member-2", r.Form.Get("RCInstanceIds"))
			if addAttempts > 1 {
				remoteMembers = []string{"rm-member-2"}
			}
			writeDeploymentSetJSONWithStatus(t, w, http.StatusCreated, nil)
		case "DescribeRCDeploymentSets":
			if pollErrors > 0 {
				pollErrors--
				writeDeploymentSetJSONWithStatus(t, w, http.StatusNotFound, map[string]interface{}{"Code": "Request.NotFound", "Message": "temporary read failure"})
				return
			}
			writeDeploymentSetJSON(t, w, describeDeploymentSetResponse(remoteMembers))
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}

	data, diagnostics, firstActions := updateCustomDeploymentSetMembersForError(t, handler, []string{"rm-member-1"}, []string{"rm-member-2"})
	require.True(t, diagnostics.HasError())
	assert.Equal(t, "ds-test", data.Id())
	assert.Empty(t, data.Get("rc_instance_ids").(*schema.Set).List())
	assert.Equal(t, []string{"RemoveRCInstancesFromDeploymentSet", "AddRCInstancesToDeploymentSet", "DescribeRCDeploymentSets", "DescribeRCDeploymentSets"}, firstActions)

	response, newValue, secondActions := applyCustomDeploymentSetMembers(t, handler, nil, []string{"rm-member-2"})
	require.False(t, diagnosticsHaveError(response.Diagnostics))
	members := newValue.GetAttr("rc_instance_ids").AsValueSlice()
	require.Len(t, members, 1)
	assert.Equal(t, "rm-member-2", members[0].AsString())
	assert.Equal(t, []string{"AddRCInstancesToDeploymentSet", "DescribeRCDeploymentSets"}, secondActions)
	assert.Equal(t, 1, removeAttempts)
	assert.Equal(t, 2, addAttempts)
}

func TestUnitRdsCustomDeploymentSetCreateConvergenceFailureRecoversActualState(t *testing.T) {
	var actions []string
	describeCalls := 0
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		actions = append(actions, action)
		switch action {
		case "CreateRCDeploymentSet":
			writeDeploymentSetJSON(t, w, map[string]interface{}{"DeploymentSetId": "ds-test", "RequestId": "create-request"})
		case "AddRCInstancesToDeploymentSet":
			writeDeploymentSetJSONWithStatus(t, w, http.StatusCreated, nil)
		case "DescribeRCDeploymentSets":
			describeCalls++
			if describeCalls == 1 {
				writeDeploymentSetJSONWithStatus(t, w, http.StatusNotFound, map[string]interface{}{"Code": "Request.NotFound", "Message": "temporary read failure"})
				return
			}
			writeDeploymentSetJSON(t, w, describeDeploymentSetResponse([]string{"rm-member-1"}))
		default:
			t.Errorf("unexpected RDS action: %s", action)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, map[string]interface{}{"rc_instance_ids": []interface{}{"rm-member-1"}})
	d.MarkNewResource()

	err := resourceAliCloudRdsCustomDeploymentSetCreateContext(context.Background(), d, client)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Request.NotFound")
	assert.Equal(t, "ds-test", d.Id())
	assert.ElementsMatch(t, []interface{}{"rm-member-1"}, d.Get("rc_instance_ids").(*schema.Set).List())
	assert.Equal(t, []string{"CreateRCDeploymentSet", "AddRCInstancesToDeploymentSet", "DescribeRCDeploymentSets", "DescribeRCDeploymentSets"}, actions)
}

func TestUnitRdsCustomDeploymentSetCancellationErrorLoadWaitsForCompletion(t *testing.T) {
	var mu sync.Mutex
	mu.Lock()
	lastErr := &deploymentSetLastError{}
	result := make(chan error, 1)
	go func() {
		result <- loadDeploymentSetErrorAfterCompletion(&mu, lastErr)
	}()
	select {
	case err := <-result:
		t.Fatalf("error load returned before completion: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	expected := errors.New("Request.NotFound: read failed")
	lastErr.record(expected)
	mu.Unlock()
	assert.Same(t, expected, <-result)
}

func TestUnitRdsCustomDeploymentSetApplyCancellationStopsRecoveryRead(t *testing.T) {
	res := resourceAliCloudRdsCustomDeploymentSet()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	describeCalls := 0
	removeCalls := 0
	addCalls := 0
	retryAbandonments := 0
	stateAbandonments := 0
	retryReturned := make(chan struct{})
	stateReturned := make(chan struct{})
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "RemoveRCInstancesFromDeploymentSet":
			removeCalls++
			writeDeploymentSetJSONWithStatus(t, w, http.StatusCreated, nil)
		case "AddRCInstancesToDeploymentSet":
			addCalls++
			writeDeploymentSetJSONWithStatus(t, w, http.StatusCreated, nil)
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	originalRPC := customDeploymentSetRPCGetWithContext
	originalRetry := customDeploymentSetRetryWithPolicy
	originalWait := customDeploymentSetWaitForStateContext
	t.Cleanup(func() {
		customDeploymentSetRPCGetWithContext = originalRPC
		customDeploymentSetRetryWithPolicy = originalRetry
		customDeploymentSetWaitForStateContext = originalWait
	})
	customDeploymentSetRPCGetWithContext = func(_ context.Context, _ *tfclient.AliyunClient, action string, _ map[string]interface{}) (map[string]interface{}, error) {
		if action != "DescribeRCDeploymentSets" {
			t.Errorf("unexpected RPC action: %s", action)
		}
		describeCalls++
		businessErr := &tea.SDKError{StatusCode: tea.Int(http.StatusNotFound), Code: tea.String("Request.NotFound"), Message: tea.String("read failed")}
		cancel()
		<-retryReturned
		<-stateReturned
		return nil, businessErr
	}
	customDeploymentSetRetryWithPolicy = func(ctx context.Context, _ time.Duration, _ helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
		go func() {
			_, _ = call()
		}()
		<-ctx.Done()
		retryAbandonments++
		close(retryReturned)
		return nil, ctx.Err()
	}
	customDeploymentSetWaitForStateContext = func(conf *retry.StateChangeConf, ctx context.Context) (interface{}, error) {
		go func() {
			_, _, _ = conf.Refresh()
		}()
		<-ctx.Done()
		stateAbandonments++
		close(stateReturned)
		return nil, ctx.Err()
	}
	priorData := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"rc_instance_ids": []interface{}{"rm-member-1"}})
	priorData.SetId("ds-test")
	priorState := priorData.State()
	config := terraform.NewResourceConfigRaw(map[string]interface{}{"rc_instance_ids": []interface{}{"rm-member-2"}})
	diff, err := res.Diff(ctx, priorState, config, nil)
	require.NoError(t, err)
	require.NotNil(t, diff)

	applied, diagnostics := res.Apply(ctx, priorState, diff, client)
	require.NotNil(t, applied)
	require.True(t, diagnostics.HasError())
	var diagnosticText strings.Builder
	for _, diagnostic := range diagnostics {
		diagnosticText.WriteString(diagnostic.Summary)
		diagnosticText.WriteString(diagnostic.Detail)
	}
	assert.Contains(t, diagnosticText.String(), "Request.NotFound")
	assert.Contains(t, diagnosticText.String(), "read failed")
	assert.Equal(t, "ds-test", applied.ID)
	assert.Equal(t, 1, removeCalls)
	assert.Equal(t, 1, addCalls)
	assert.Equal(t, 1, describeCalls, "cancellation must not issue a recovery Describe")
	assert.Equal(t, 1, retryAbandonments)
	assert.Equal(t, 1, stateAbandonments)
}

// TestUnitRdsCustomDeploymentSetUpdateFailedResultSurfacesError proves the
// fail-closed propagation end to end: a per-instance Failed verdict inside
// the HTTP 200 response must fail the apply instead of being silently
// reported as success. The error path still refreshes state first, so the
// stale (unchanged) members survive for the next apply.
func TestUnitRdsCustomDeploymentSetUpdateFailedResultSurfacesError(t *testing.T) {
	response, _, actions := applyCustomDeploymentSetMembers(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "RemoveRCInstancesFromDeploymentSet":
			writeDeploymentSetJSON(t, w, map[string]interface{}{
				"RequestId": "remove-request",
				"Results": []interface{}{map[string]interface{}{
					"RCInstanceId": "rm-member-1", "Status": "Failed", "ErrorMessage": "the instance is locked",
				}},
			})
		case "DescribeRCDeploymentSets":
			writeDeploymentSetJSON(t, w, describeDeploymentSetResponse([]string{"rm-member-1"}))
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}, []string{"rm-member-1"}, nil)

	require.True(t, diagnosticsHaveError(response.Diagnostics),
		"a failed per-instance verdict must fail the apply")
	for _, diagnostic := range response.Diagnostics {
		if diagnostic != nil && diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			assert.Contains(t, diagnostic.Summary, "Failed",
				"the diagnostic must carry the per-instance failure")
			break
		}
	}
	assert.Equal(t, []string{"RemoveRCInstancesFromDeploymentSet", "DescribeRCDeploymentSets"}, actions,
		"the fail-first refresh must run before the error surfaces")
}

func TestUnitRdsCustomDeploymentSetUpdateRejectsIncompleteResults(t *testing.T) {
	tests := []struct {
		name      string
		action    string
		prior     []string
		planned   []string
		remaining []string
	}{
		{name: "add with only one successful result", action: "AddRCInstancesToDeploymentSet", planned: []string{"rm-member-1", "rm-member-2"}, remaining: []string{"rm-member-1"}},
		{name: "remove with only one successful result", action: "RemoveRCInstancesFromDeploymentSet", prior: []string{"rm-member-1", "rm-member-2"}, remaining: []string{"rm-member-2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, diagnostics, actions := updateCustomDeploymentSetMembersForError(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case tt.action:
					assert.ElementsMatch(t, []string{"rm-member-1", "rm-member-2"}, strings.Split(r.Form.Get("RCInstanceIds"), ","))
					writeDeploymentSetJSON(t, w, map[string]interface{}{
						"RequestId": "write-request",
						"Results": []interface{}{map[string]interface{}{
							"RCInstanceId": "rm-member-1", "Status": "Success",
						}},
					})
				case "DescribeRCDeploymentSets":
					writeDeploymentSetJSON(t, w, describeDeploymentSetResponse(tt.remaining))
				default:
					t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}, tt.prior, tt.planned)

			require.True(t, diagnostics.HasError())
			assert.Equal(t, "ds-test", data.Id())
			members := data.Get("rc_instance_ids").(*schema.Set).List()
			require.Len(t, members, 1)
			assert.Equal(t, tt.remaining[0], members[0])
			assert.Equal(t, []string{tt.action, "DescribeRCDeploymentSets"}, actions)
		})
	}
}

func TestUnitRdsCustomDeploymentSetWritePolicyIsBounded(t *testing.T) {
	t.Setenv(helper.EnvRetryMax5xx, "")
	writePolicy := deploymentSetWritePolicy()
	deletePolicy := deploymentSetDeletePolicy()

	for _, tc := range []struct {
		name   string
		policy helper.RetryPolicy
	}{
		{"write", writePolicy},
		{"delete", deletePolicy},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, 3, tc.policy.MaxTransientInfraRetries)
			assert.Equal(t, 1, tc.policy.MaxServer5xxRetries)
			assert.Equal(t, helper.RetryUnlimited, tc.policy.MaxThrottlingRetries)

			message5xx := &tea.SDKError{Message: tea.String("code: 500, internal error")}
			assert.Equal(t, helper.RetryClassServer5xx, helper.ClassifyRetryError(message5xx, tc.policy.ExtraRetryable))
			transient := &tea.SDKError{Message: tea.String("code: 503, service unavailable")}
			assert.Equal(t, helper.RetryClassTransientInfra, helper.ClassifyRetryError(transient, tc.policy.ExtraRetryable))
		})
	}
	assert.True(t, writePolicy.ExtraRetryable(&tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("OperationDenied.IncorrectTaskStatus"), Message: tea.String("task busy")}))
	assert.False(t, writePolicy.ExtraRetryable(&tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("DependencyViolation.NotEmpty"), Message: tea.String("still instance(s)")}))
	assert.True(t, deletePolicy.ExtraRetryable(&tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("DependencyViolation.NotEmpty"), Message: tea.String("still instance(s)")}))
	assert.True(t, deletePolicy.ExtraRetryable(&tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("OperationDenied.IncorrectTaskStatus"), Message: tea.String("task busy")}))
	assert.True(t, deletePolicy.ExtraRetryable(fmt.Errorf("wrapped: %w", &tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("OperationDenied.IncorrectTaskStatus")})))
	assert.False(t, deletePolicy.ExtraRetryable(&tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("OperationDenied.IncorrectTaskStatus")}))
	assert.False(t, deletePolicy.ExtraRetryable(&tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("Forbidden")}))
	assert.False(t, deletePolicy.ExtraRetryable(&tea.SDKError{Message: tea.String("code: 500, internal error")}))

	fast := func(policy helper.RetryPolicy) helper.RetryPolicy {
		policy.InitialBackoff = time.Millisecond
		policy.BackoffStep = time.Millisecond
		policy.MaxBackoff = time.Millisecond
		return policy
	}
	run := func(policy helper.RetryPolicy, failure error) (int, error) {
		attempts := 0
		_, err := helper.RetryWithPolicy(context.Background(), 5*time.Second, policy, func() (struct{}, error) {
			attempts++
			return struct{}{}, failure
		})
		return attempts, err
	}

	message5xx := &tea.SDKError{Message: tea.String("code: 500, internal error")}
	attempts, err := run(fast(writePolicy), message5xx)
	require.Error(t, err)
	assert.Equal(t, 2, attempts)
	assert.Same(t, message5xx, err)

	transient := &tea.SDKError{Message: tea.String("code: 503, service unavailable")}
	attempts, err = run(fast(writePolicy), transient)
	require.Error(t, err)
	assert.Equal(t, 4, attempts)
	assert.Same(t, transient, err)

	attempts, err = run(fast(deletePolicy), message5xx)
	require.Error(t, err)
	assert.Equal(t, 2, attempts)
	assert.Same(t, message5xx, err)
}

func TestUnitRdsCustomDeploymentSetTaskBusyRetriesEveryWriteAction(t *testing.T) {
	taskBusy := func(w http.ResponseWriter) {
		writeDeploymentSetJSONWithStatus(t, w, http.StatusForbidden, map[string]interface{}{
			"Code":      "OperationDenied.IncorrectTaskStatus",
			"Message":   "deployment set task is still running",
			"RequestId": "req-busy",
		})
	}

	t.Run("create", func(t *testing.T) {
		attempts := 0
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch r.Form.Get("Action") {
			case "CreateRCDeploymentSet":
				attempts++
				if attempts == 1 {
					taskBusy(w)
					return
				}
				writeDeploymentSetJSON(t, w, map[string]interface{}{"DeploymentSetId": "ds-test", "RequestId": "create-request"})
			case "DescribeRCDeploymentSets":
				writeDeploymentSetJSON(t, w, describeDeploymentSetResponse(nil))
			default:
				t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
				w.WriteHeader(http.StatusBadRequest)
			}
		})
		d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, nil)
		require.NoError(t, resourceAliCloudRdsCustomDeploymentSetCreateContext(context.Background(), d, client))
		assert.Equal(t, "ds-test", d.Id())
		assert.Equal(t, 2, attempts)
	})

	t.Run("add", func(t *testing.T) {
		attempts := 0
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "AddRCInstancesToDeploymentSet", r.Form.Get("Action"))
			attempts++
			if attempts == 1 {
				taskBusy(w)
				return
			}
			writeDeploymentSetJSON(t, w, map[string]interface{}{"RequestId": "add-request", "Results": []interface{}{map[string]interface{}{"RCInstanceId": "rm-member-1", "Status": "Success"}}})
		})
		d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, map[string]interface{}{"rc_instance_ids": []interface{}{"rm-member-1"}})
		d.SetId("ds-test")
		require.NoError(t, addRCInstancesToDeploymentSet(d, context.Background(), client, []interface{}{"rm-member-1"}, 10*time.Second))
		assert.Equal(t, 2, attempts)
	})

	t.Run("remove", func(t *testing.T) {
		attempts := 0
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "RemoveRCInstancesFromDeploymentSet", r.Form.Get("Action"))
			attempts++
			if attempts == 1 {
				taskBusy(w)
				return
			}
			writeDeploymentSetJSON(t, w, map[string]interface{}{"RequestId": "remove-request", "Results": []interface{}{map[string]interface{}{"RCInstanceId": "rm-member-1", "Status": "Success"}}})
		})
		d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, map[string]interface{}{"rc_instance_ids": []interface{}{"rm-member-1"}})
		d.SetId("ds-test")
		require.NoError(t, removeRCInstancesFromDeploymentSet(d, context.Background(), client, []interface{}{"rm-member-1"}, 10*time.Second))
		assert.Equal(t, 2, attempts)
	})

	t.Run("delete", func(t *testing.T) {
		attempts := 0
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch r.Form.Get("Action") {
			case "DeleteRCDeploymentSet":
				attempts++
				if attempts == 1 {
					taskBusy(w)
					return
				}
				writeDeploymentSetJSON(t, w, map[string]interface{}{"RequestId": "delete-request"})
			case "DescribeRCDeploymentSets":
				writeDeploymentSetJSON(t, w, map[string]interface{}{"DeploymentSets": map[string]interface{}{"DeploymentSet": []interface{}{}}})
			default:
				t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
				w.WriteHeader(http.StatusBadRequest)
			}
		})
		d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, nil)
		d.SetId("ds-test")
		require.NoError(t, resourceAliCloudRdsCustomDeploymentSetDeleteContext(context.Background(), d, client))
		assert.Equal(t, 2, attempts)
	})
}

func TestUnitRdsCustomDeploymentSetUnrelated403FailsFastOnEveryWriteAction(t *testing.T) {
	forbidden := func(w http.ResponseWriter) {
		writeDeploymentSetJSONWithStatus(t, w, http.StatusForbidden, map[string]interface{}{
			"Code":      "Forbidden.RAM",
			"Message":   "unrelated forbidden error",
			"RequestId": "req-403",
		})
	}

	t.Run("create", func(t *testing.T) {
		attempts := 0
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			attempts++
			assert.Equal(t, "CreateRCDeploymentSet", r.Form.Get("Action"))
			forbidden(w)
		})
		d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, nil)
		err := resourceAliCloudRdsCustomDeploymentSetCreateContext(context.Background(), d, client)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "Forbidden.RAM")
		assert.Equal(t, 1, attempts)
	})

	t.Run("add", func(t *testing.T) {
		attempts := 0
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			attempts++
			assert.Equal(t, "AddRCInstancesToDeploymentSet", r.Form.Get("Action"))
			forbidden(w)
		})
		d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, map[string]interface{}{"rc_instance_ids": []interface{}{"rm-member-1"}})
		d.SetId("ds-test")
		err := addRCInstancesToDeploymentSet(d, context.Background(), client, []interface{}{"rm-member-1"}, 10*time.Second)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "Forbidden.RAM")
		assert.Equal(t, 1, attempts)
	})

	t.Run("remove", func(t *testing.T) {
		attempts := 0
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			attempts++
			assert.Equal(t, "RemoveRCInstancesFromDeploymentSet", r.Form.Get("Action"))
			forbidden(w)
		})
		d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, map[string]interface{}{"rc_instance_ids": []interface{}{"rm-member-1"}})
		d.SetId("ds-test")
		err := removeRCInstancesFromDeploymentSet(d, context.Background(), client, []interface{}{"rm-member-1"}, 10*time.Second)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "Forbidden.RAM")
		assert.Equal(t, 1, attempts)
	})

	t.Run("delete", func(t *testing.T) {
		attempts := 0
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			attempts++
			assert.Equal(t, "DeleteRCDeploymentSet", r.Form.Get("Action"))
			forbidden(w)
		})
		d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, nil)
		d.SetId("ds-test")
		err := resourceAliCloudRdsCustomDeploymentSetDeleteContext(context.Background(), d, client)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "Forbidden.RAM")
		assert.Equal(t, 1, attempts)
	})
}

func TestUnitRdsCustomDeploymentSetAddSurfacesBoundedMessage5xx(t *testing.T) {
	attempts := 0
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "AddRCInstancesToDeploymentSet", r.Form.Get("Action"))
		attempts++
		writeDeploymentSetJSONWithStatus(t, w, http.StatusInternalServerError, map[string]interface{}{
			"Code":      "InternalError",
			"Message":   "code: 500, internal error",
			"RequestId": "req-500",
		})
	})
	d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, map[string]interface{}{
		"rc_instance_ids": []interface{}{"rm-member-1"},
	})
	d.SetId("ds-test")

	err := addRCInstancesToDeploymentSet(d, context.Background(), client, []interface{}{"rm-member-1"}, 10*time.Second)
	require.Error(t, err)
	assert.Equal(t, 2, attempts)
	assert.Contains(t, err.Error(), "code: 500")
}

func TestUnitRdsCustomDeploymentSetCreateAccepts201EmptySuccess(t *testing.T) {
	var actions []string
	describeCalls := 0
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		actions = append(actions, action)
		switch action {
		case "CreateRCDeploymentSet":
			writeDeploymentSetJSON(t, w, map[string]interface{}{
				"DeploymentSetId": "ds-test",
				"RequestId":       "create-request",
			})
		case "AddRCInstancesToDeploymentSet":
			writeDeploymentSetJSONWithStatus(t, w, http.StatusCreated, map[string]interface{}{})
		case "DescribeRCDeploymentSets":
			describeCalls++
			if describeCalls == 1 {
				writeDeploymentSetJSON(t, w, describeDeploymentSetResponse(nil))
				return
			}
			writeDeploymentSetJSON(t, w, describeDeploymentSetResponse([]string{"rm-member-1"}))
		default:
			t.Errorf("unexpected RDS action: %s", action)
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, map[string]interface{}{
		"rc_instance_ids": []interface{}{"rm-member-1"},
		"force":           true,
	})
	d.MarkNewResource()

	require.NoError(t, resourceAliCloudRdsCustomDeploymentSetCreateContext(context.Background(), d, client))
	assert.Equal(t, "ds-test", d.Id())
	assert.ElementsMatch(t, []interface{}{"rm-member-1"}, d.Get("rc_instance_ids").(*schema.Set).List())
	assert.Equal(t, []string{"CreateRCDeploymentSet", "AddRCInstancesToDeploymentSet", "DescribeRCDeploymentSets", "DescribeRCDeploymentSets"}, actions)
}

func TestUnitRdsCustomDeploymentSetUpdateAccepts201EmptySuccess(t *testing.T) {
	tests := []struct {
		name      string
		prior     []string
		planned   []string
		action    string
		respond   func(t *testing.T, w http.ResponseWriter)
		expectIds string
	}{
		{
			name:    "add with 201 empty json body",
			prior:   nil,
			planned: []string{"rm-member-1"},
			action:  "AddRCInstancesToDeploymentSet",
			respond: func(t *testing.T, w http.ResponseWriter) {
				writeDeploymentSetJSONWithStatus(t, w, http.StatusCreated, map[string]interface{}{})
			},
			expectIds: "rm-member-1",
		},
		{
			name:    "remove with 201 empty body",
			prior:   []string{"rm-member-1"},
			planned: nil,
			action:  "RemoveRCInstancesFromDeploymentSet",
			respond: func(t *testing.T, w http.ResponseWriter) {
				writeDeploymentSetJSONWithStatus(t, w, http.StatusCreated, nil)
			},
			expectIds: "rm-member-1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			describeCalls := 0
			response, newValue, actions := applyCustomDeploymentSetMembers(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case tt.action:
					assert.Equal(t, tt.expectIds, r.Form.Get("RCInstanceIds"))
					tt.respond(t, w)
				case "DescribeRCDeploymentSets":
					describeCalls++
					if describeCalls == 1 {
						writeDeploymentSetJSON(t, w, describeDeploymentSetResponse(tt.prior))
						return
					}
					writeDeploymentSetJSON(t, w, describeDeploymentSetResponse(tt.planned))
				default:
					t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}, tt.prior, tt.planned)

			require.False(t, diagnosticsHaveError(response.Diagnostics), "the documented 201 empty success must succeed")
			members := newValue.GetAttr("rc_instance_ids")
			require.False(t, members.IsNull())
			assert.Equal(t, len(tt.planned), members.LengthInt())
			assert.Equal(t, []string{tt.action, "DescribeRCDeploymentSets", "DescribeRCDeploymentSets"}, actions)
		})
	}
}

func TestUnitRdsCustomDeploymentSetDeleteAccepts201EmptyMemberRemoval(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		actions = append(actions, action)
		switch action {
		case "RemoveRCInstancesFromDeploymentSet":
			assert.Equal(t, "rm-member-1", r.Form.Get("RCInstanceIds"))
			writeDeploymentSetJSONWithStatus(t, w, http.StatusCreated, map[string]interface{}{})
		case "DeleteRCDeploymentSet":
			assert.Equal(t, "ds-test", r.Form.Get("DeploymentSetId"))
			writeDeploymentSetJSON(t, w, map[string]interface{}{"RequestId": "delete-request"})
		case "DescribeRCDeploymentSets":
			writeDeploymentSetJSON(t, w, map[string]interface{}{"DeploymentSets": map[string]interface{}{"DeploymentSet": []interface{}{}}})
		default:
			t.Errorf("unexpected RDS action: %s", action)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, map[string]interface{}{
		"rc_instance_ids": []interface{}{"rm-member-1"},
	})
	d.SetId("ds-test")

	require.NoError(t, resourceAliCloudRdsCustomDeploymentSetDeleteContext(context.Background(), d, client))
	assert.Equal(t, []string{"RemoveRCInstancesFromDeploymentSet", "DeleteRCDeploymentSet", "DescribeRCDeploymentSets"}, actions)
}

func TestUnitRdsCustomDeploymentSetDeleteReconcilesMembersIndividually(t *testing.T) {
	tests := []struct {
		name            string
		absentMembers   map[string]bool
		removeErrorCode string
		deleteErrorCode string
		wantErr         bool
		wantRemoveCalls int
		wantDeleteCalls int
	}{
		{name: "one absent member does not suppress the survivor", absentMembers: map[string]bool{"rm-member-1": true}, wantRemoveCalls: 2, wantDeleteCalls: 1},
		{name: "all absent members are idempotent", absentMembers: map[string]bool{"rm-member-1": true, "rm-member-2": true}, wantRemoveCalls: 2, wantDeleteCalls: 1},
		{name: "whole set absence remains idempotent", removeErrorCode: "InvalidDeploymentSetId.NotFound", deleteErrorCode: "DeploymentSet.NotFound", wantRemoveCalls: 2, wantDeleteCalls: 1},
		{name: "unrelated removal error stops deletion", removeErrorCode: "InvalidClusterKms", wantErr: true, wantRemoveCalls: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			removeCalls := 0
			deleteCalls := 0
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case "RemoveRCInstancesFromDeploymentSet":
					removeCalls++
					instanceId := r.Form.Get("RCInstanceIds")
					assert.NotContains(t, instanceId, ",")
					if tt.removeErrorCode != "" {
						status := http.StatusBadRequest
						if tt.removeErrorCode == "InvalidClusterKms" {
							status = http.StatusNotFound
						}
						writeDeploymentSetJSONWithStatus(t, w, status, map[string]interface{}{"Code": tt.removeErrorCode, "Message": "remove failed", "RequestId": "remove-request"})
						return
					}
					if tt.absentMembers[instanceId] {
						writeDeploymentSetJSONWithStatus(t, w, http.StatusNotFound, map[string]interface{}{"Code": "InvalidDBInstanceName.NotFound", "Message": "already absent", "RequestId": "remove-request"})
						return
					}
					writeDeploymentSetJSON(t, w, map[string]interface{}{"RequestId": "remove-request", "Results": []interface{}{map[string]interface{}{"RCInstanceId": instanceId, "Status": "Success"}}})
				case "DeleteRCDeploymentSet":
					deleteCalls++
					if tt.deleteErrorCode != "" {
						writeDeploymentSetJSONWithStatus(t, w, http.StatusNotFound, map[string]interface{}{"Code": tt.deleteErrorCode, "Message": "already absent", "RequestId": "delete-request"})
						return
					}
					writeDeploymentSetJSON(t, w, map[string]interface{}{"RequestId": "delete-request"})
				case "DescribeRCDeploymentSets":
					writeDeploymentSetJSON(t, w, map[string]interface{}{"DeploymentSets": map[string]interface{}{"DeploymentSet": []interface{}{}}})
				default:
					t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, map[string]interface{}{
				"rc_instance_ids": []interface{}{"rm-member-1", "rm-member-2"},
			})
			d.SetId("ds-test")

			err := resourceAliCloudRdsCustomDeploymentSetDeleteContext(context.Background(), d, client)
			if tt.wantErr {
				require.Error(t, err)
				assert.Equal(t, "ds-test", d.Id())
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.wantRemoveCalls, removeCalls)
			assert.Equal(t, tt.wantDeleteCalls, deleteCalls)
		})
	}
}

func TestUnitRdsCustomDeploymentSetDeleteRejectsUnprovedMemberResult(t *testing.T) {
	deleteCalls := 0
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "RemoveRCInstancesFromDeploymentSet":
			writeDeploymentSetJSON(t, w, map[string]interface{}{"RequestId": "remove-request", "Results": []interface{}{map[string]interface{}{"RCInstanceId": "rm-other", "Status": "Success"}}})
		case "DeleteRCDeploymentSet":
			deleteCalls++
			writeDeploymentSetJSON(t, w, map[string]interface{}{"RequestId": "delete-request"})
		}
	})
	d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, map[string]interface{}{"rc_instance_ids": []interface{}{"rm-member-1"}})
	d.SetId("ds-test")

	err := resourceAliCloudRdsCustomDeploymentSetDeleteContext(context.Background(), d, client)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unexpected RCInstanceId rm-other")
	assert.Equal(t, "ds-test", d.Id())
	assert.Equal(t, 0, deleteCalls)
}

func TestUnitRdsCustomDeploymentSetDeleteRejectsPermanentConflict(t *testing.T) {
	attempts := 0
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		attempts++
		assert.Equal(t, "DeleteRCDeploymentSet", r.Form.Get("Action"))
		writeDeploymentSetJSONWithStatus(t, w, http.StatusBadRequest, map[string]interface{}{
			"Code":      "InvalidParam",
			"Message":   "still have instance in deployment set",
			"RequestId": "delete-request",
		})
	})
	d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, nil)
	d.SetId("ds-test")

	err := resourceAliCloudRdsCustomDeploymentSetDeleteContext(context.Background(), d, client)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "InvalidParam")
	assert.Equal(t, "ds-test", d.Id())
	assert.Equal(t, 1, attempts)
}

func TestUnitRdsCustomDeploymentSetDeleteRejectsUnrelated404(t *testing.T) {
	for _, code := range []string{"InvalidClusterKms", "HostInfo.NotFound"} {
		t.Run(code, func(t *testing.T) {
			calls := 0
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				assert.Equal(t, "DeleteRCDeploymentSet", r.Form.Get("Action"))
				writeDeploymentSetJSONWithStatus(t, w, http.StatusNotFound, map[string]interface{}{
					"Code":      code,
					"Message":   "unrelated resource error",
					"RequestId": "delete-request",
				})
			})
			d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, nil)
			d.SetId("ds-test")

			err := resourceAliCloudRdsCustomDeploymentSetDeleteContext(context.Background(), d, client)
			require.Error(t, err)
			assert.Contains(t, err.Error(), code)
			assert.Equal(t, "ds-test", d.Id())
			assert.Equal(t, 1, calls)
		})
	}
}

func TestUnitRdsCustomDeploymentSetRemoveRejectsUnrelated404(t *testing.T) {
	data, diagnostics, actions := updateCustomDeploymentSetMembersForError(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "RemoveRCInstancesFromDeploymentSet":
			writeDeploymentSetJSONWithStatus(t, w, http.StatusNotFound, map[string]interface{}{
				"Code":      "InvalidClusterKms",
				"Message":   "KMS authorization is missing",
				"RequestId": "remove-request",
			})
		case "DescribeRCDeploymentSets":
			writeDeploymentSetJSON(t, w, describeDeploymentSetResponse([]string{"rm-member-1"}))
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}, []string{"rm-member-1"}, nil)

	require.True(t, diagnostics.HasError())
	assert.Equal(t, "ds-test", data.Id())
	assert.Equal(t, 1, data.Get("rc_instance_ids").(*schema.Set).Len())
	assert.Equal(t, []string{"RemoveRCInstancesFromDeploymentSet", "DescribeRCDeploymentSets"}, actions)
}

func TestUnitRdsCustomDeploymentSetRemoveRejectsPartialBatchAbsence(t *testing.T) {
	data, diagnostics, actions := updateCustomDeploymentSetMembersForError(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "RemoveRCInstancesFromDeploymentSet":
			assert.ElementsMatch(t, []string{"rm-member-1", "rm-member-2"}, strings.Split(r.Form.Get("RCInstanceIds"), ","))
			writeDeploymentSetJSONWithStatus(t, w, http.StatusNotFound, map[string]interface{}{
				"Code":      "InvalidDBInstanceName.NotFound",
				"Message":   "rm-member-1 is already absent",
				"RequestId": "remove-request",
			})
		case "DescribeRCDeploymentSets":
			writeDeploymentSetJSON(t, w, describeDeploymentSetResponse([]string{"rm-member-2"}))
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}, []string{"rm-member-1", "rm-member-2"}, nil)

	require.True(t, diagnostics.HasError())
	assert.Equal(t, "ds-test", data.Id())
	members := data.Get("rc_instance_ids").(*schema.Set).List()
	require.Len(t, members, 1)
	assert.Equal(t, "rm-member-2", members[0])
	assert.Equal(t, []string{"RemoveRCInstancesFromDeploymentSet", "DescribeRCDeploymentSets"}, actions)
}

func TestUnitRdsCustomDeploymentSetRemoveAcceptsExplicitAbsence(t *testing.T) {
	for _, code := range []string{"InvalidDeploymentSetId.NotFound", "InvalidDBInstanceName.NotFound"} {
		t.Run(code, func(t *testing.T) {
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "RemoveRCInstancesFromDeploymentSet", r.Form.Get("Action"))
				writeDeploymentSetJSONWithStatus(t, w, http.StatusNotFound, map[string]interface{}{
					"Code":      code,
					"Message":   "already absent",
					"RequestId": "remove-request",
				})
			})
			d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, nil)
			d.SetId("ds-test")

			require.NoError(t, removeRCInstancesFromDeploymentSet(d, context.Background(), client, []interface{}{"rm-member-1"}, 10*time.Second))
		})
	}
}

func TestUnitRdsCustomDeploymentSetDescribeFiltersAndSelectsTarget(t *testing.T) {
	tests := []struct {
		name          string
		requestedId   string
		responseItems []interface{}
		wantId        string
		wantMembers   []string
		wantErr       bool
	}{
		{
			name:          "A and B returned in one response selects B",
			requestedId:   "ds-b",
			responseItems: []interface{}{deploymentSetEntry("ds-a", []string{"rc-a"}), deploymentSetEntry("ds-b", []string{"rc-b"})},
			wantId:        "ds-b",
			wantMembers:   []string{"rc-b"},
		},
		{
			name:          "missing C never takes surviving A",
			requestedId:   "ds-c",
			responseItems: []interface{}{deploymentSetEntry("ds-a", []string{"rc-a"})},
			wantErr:       true,
		},
		{
			name:          "deleted B with surviving A is not found",
			requestedId:   "ds-b",
			responseItems: []interface{}{deploymentSetEntry("ds-a", []string{"rc-a"})},
			wantErr:       true,
		},
		{
			name:          "surviving A still resolves after B is deleted",
			requestedId:   "ds-a",
			responseItems: []interface{}{deploymentSetEntry("ds-a", []string{"rc-a"})},
			wantId:        "ds-a",
			wantMembers:   []string{"rc-a"},
		},
		{name: "null entry is a contract error", requestedId: "ds-a", responseItems: []interface{}{nil}, wantErr: true},
		{name: "scalar entry is a contract error", requestedId: "ds-a", responseItems: []interface{}{"invalid"}, wantErr: true},
		{name: "missing identity is a contract error", requestedId: "ds-a", responseItems: []interface{}{map[string]interface{}{"Strategy": "Availability"}}, wantErr: true},
		{name: "wrong identity type is a contract error", requestedId: "ds-a", responseItems: []interface{}{map[string]interface{}{"DeploymentSetId": 42}}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "DescribeRCDeploymentSets", r.Form.Get("Action"))
				assert.Equal(t, `["`+tt.requestedId+`"]`, r.URL.Query().Get("DeploymentSetIds"))
				writeDeploymentSetJSON(t, w, map[string]interface{}{
					"DeploymentSets": map[string]interface{}{"DeploymentSet": tt.responseItems},
					"TotalCount":     len(tt.responseItems),
					"RequestId":      "describe-request",
				})
			})
			service := NewRdsServiceV2(client)

			object, err := service.DescribeRdsCustomDeploymentSet(tt.requestedId)
			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, object)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantId, object["DeploymentSetId"])
			assert.ElementsMatch(t, tt.wantMembers, object["InstanceIds"].(map[string]interface{})["InstanceId"])
		})
	}
}

func TestUnitRdsCustomDeploymentSetReadRejectsMalformedDescribeEntries(t *testing.T) {
	tests := []struct {
		name    string
		entries []interface{}
	}{
		{name: "null entry", entries: []interface{}{nil}},
		{name: "scalar entry", entries: []interface{}{"invalid"}},
		{name: "missing identity", entries: []interface{}{map[string]interface{}{"Strategy": "Availability"}}},
		{name: "wrong identity type", entries: []interface{}{map[string]interface{}{"DeploymentSetId": 42}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "DescribeRCDeploymentSets", r.Form.Get("Action"))
				writeDeploymentSetJSON(t, w, map[string]interface{}{
					"DeploymentSets": map[string]interface{}{"DeploymentSet": tt.entries},
					"TotalCount":     len(tt.entries),
					"RequestId":      "describe-request",
				})
			})
			d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, nil)
			d.SetId("ds-test")

			err := resourceAliCloudRdsCustomDeploymentSetReadContext(context.Background(), d, client)
			require.Error(t, err)
			assert.Equal(t, "ds-test", d.Id())
		})
	}
}

func TestUnitRdsCustomDeploymentSetAbsentAndConflictPredicates(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		code       string
		message    string
		setAbsent  bool
		memberGone bool
	}{
		{name: "explicit deployment set absence", statusCode: 400, code: "InvalidDeploymentSetId.NotFound", setAbsent: true, memberGone: true},
		{name: "described deployment set absence", statusCode: 404, code: "DeploymentSet.NotFound", setAbsent: true, memberGone: true},
		{name: "member absence is idempotent only for removal", statusCode: 404, code: "InvalidDBInstanceName.NotFound", memberGone: true},
		{name: "generic request 404 is not deployment set absence", statusCode: 404, code: "Request.NotFound"},
		{name: "KMS authorization 404 is not deployment set absence", statusCode: 404, code: "InvalidClusterKms"},
		{name: "host 404 is not deployment set absence", statusCode: 404, code: "HostInfo.NotFound"},
		{name: "403 NotFound text is not absence", statusCode: 403, code: "Forbidden", message: "NotFound in message only"},
		{name: "500 NotFound text is not absence", statusCode: 500, code: "InternalError", message: "NotFound in message only"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := &tea.SDKError{StatusCode: tea.Int(tt.statusCode), Code: tea.String(tt.code), Message: tea.String(tt.message)}
			assert.Equal(t, tt.setAbsent, isDeploymentSetAbsentError(err))
			assert.Equal(t, tt.memberGone, isDeploymentSetRemoveAbsentError(err, 1))
		})
	}
	assert.False(t, isDeploymentSetRemoveAbsentError(&tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("InvalidDBInstanceName.NotFound")}, 2))
	assert.True(t, isDeploymentSetRemoveAbsentError(&tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InvalidDeploymentSetId.NotFound")}, 2))

	assert.True(t, isDeploymentSetNotEmptyError(&tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("DependencyViolation.NotEmpty"), Message: tea.String("still instance(s)")}))
	assert.False(t, isDeploymentSetNotEmptyError(&tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("DependencyViolation.HaVip"), Message: tea.String("busy")}))
	assert.False(t, isDeploymentSetNotEmptyError(&tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("OperationDenied"), Message: tea.String("the deployment set is not empty")}))
	assert.False(t, isDeploymentSetNotEmptyError(&tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InvalidParam"), Message: tea.String("still have instance in deployment set")}))
	assert.False(t, isDeploymentSetNotEmptyError(&tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("DependencyViolation.NotEmpty"), Message: tea.String("still instance(s)")}))
	assert.False(t, isDeploymentSetNotEmptyError(&tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("DependencyViolation.NotEmpty"), Message: tea.String("still instance(s)")}))
	assert.False(t, isDeploymentSetNotEmptyError(&tea.SDKError{StatusCode: tea.Int(409), Code: tea.String("DependencyViolation.NotEmpty"), Message: tea.String("still instance(s)")}))
	assert.False(t, isDeploymentSetNotEmptyError(&tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("OperationDenied"), Message: tea.String("permission denied")}))
}

func TestUnitRdsCustomDeploymentSetMemberIDs(t *testing.T) {
	tests := []struct {
		name    string
		object  map[string]interface{}
		want    []string
		wantErr bool
	}{
		{name: "missing InstanceIds key maps to empty", object: map[string]interface{}{}, want: []string{}},
		{name: "missing InstanceId key maps to empty", object: map[string]interface{}{"InstanceIds": map[string]interface{}{}}, want: []string{}},
		{name: "array members pass through", object: map[string]interface{}{"InstanceIds": map[string]interface{}{"InstanceId": []interface{}{"rc-1", "rc-2"}}}, want: []string{"rc-1", "rc-2"}},
		{name: "bare string member errors", object: map[string]interface{}{"InstanceIds": map[string]interface{}{"InstanceId": "rc-1"}}, wantErr: true},
		{name: "unexpected container shape errors", object: map[string]interface{}{"InstanceIds": "not-a-container"}, wantErr: true},
		{name: "nil container errors", object: map[string]interface{}{"InstanceIds": nil}, wantErr: true},
		{name: "null member list errors", object: map[string]interface{}{"InstanceIds": map[string]interface{}{"InstanceId": nil}}, wantErr: true},
		{name: "null member errors", object: map[string]interface{}{"InstanceIds": map[string]interface{}{"InstanceId": []interface{}{nil}}}, wantErr: true},
		{name: "empty member errors", object: map[string]interface{}{"InstanceIds": map[string]interface{}{"InstanceId": []interface{}{""}}}, wantErr: true},
		{name: "numeric member errors", object: map[string]interface{}{"InstanceIds": map[string]interface{}{"InstanceId": []interface{}{42}}}, wantErr: true},
		{name: "object member errors", object: map[string]interface{}{"InstanceIds": map[string]interface{}{"InstanceId": []interface{}{map[string]interface{}{"id": "rc-1"}}}}, wantErr: true},
		{name: "mixed member errors", object: map[string]interface{}{"InstanceIds": map[string]interface{}{"InstanceId": []interface{}{"rc-1", nil}}}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := deploymentSetMemberIDs(tt.object)
			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, got)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestUnitRdsCustomDeploymentSetReadAcceptsOnlyExactAbsence(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		code       string
		message    string
		wantAbsent bool
	}{
		{name: "documented absence", statusCode: http.StatusNotFound, code: "DeploymentSet.NotFound", wantAbsent: true},
		{name: "legacy add remove code is not Describe absence", statusCode: http.StatusBadRequest, code: "InvalidDeploymentSetId.NotFound"},
		{name: "KMS error", statusCode: http.StatusNotFound, code: "InvalidClusterKms"},
		{name: "request error", statusCode: http.StatusNotFound, code: "Request.NotFound"},
		{name: "host error", statusCode: http.StatusNotFound, code: "HostInfo.NotFound"},
		{name: "permission error", statusCode: http.StatusForbidden, code: "Forbidden"},
		{name: "NotFound text in permission error", statusCode: http.StatusForbidden, code: "Forbidden", message: "NotFound in message only"},
		{name: "NotFound text in server error", statusCode: http.StatusInternalServerError, code: "InternalError", message: "NotFound in message only"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				message := tt.message
				if message == "" {
					message = "read failed"
				}
				writeDeploymentSetJSONWithStatus(t, w, tt.statusCode, map[string]interface{}{"Code": tt.code, "Message": message, "RequestId": "read-request"})
			})
			d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, nil)
			d.SetId("ds-test")
			err := resourceAliCloudRdsCustomDeploymentSetReadContext(context.Background(), d, client)
			if tt.wantAbsent {
				require.NoError(t, err)
				assert.Empty(t, d.Id())
				return
			}
			require.Error(t, err)
			assert.Equal(t, "ds-test", d.Id())
			assert.False(t, errs.NotFoundError(err))
		})
	}
}

func TestUnitRdsCustomDeploymentSetCreateRejectsInvalidIdentity(t *testing.T) {
	tests := []struct {
		name  string
		value interface{}
	}{
		{name: "missing"},
		{name: "null", value: nil},
		{name: "empty", value: ""},
		{name: "numeric", value: 42},
		{name: "object", value: map[string]interface{}{"id": "ds-test"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			addCalls := 0
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Form.Get("Action") == "AddRCInstancesToDeploymentSet" {
					addCalls++
				}
				response := map[string]interface{}{"RequestId": "create-request"}
				if tt.name != "missing" {
					response["DeploymentSetId"] = tt.value
				}
				writeDeploymentSetJSON(t, w, response)
			})
			d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, map[string]interface{}{"rc_instance_ids": []interface{}{"rm-member-1"}})
			d.MarkNewResource()
			err := resourceAliCloudRdsCustomDeploymentSetCreateContext(context.Background(), d, client)
			require.Error(t, err)
			assert.Empty(t, d.Id())
			assert.Zero(t, addCalls)
		})
	}
}

func TestUnitRdsCustomDeploymentSetMembershipDoesNotConvergeOnStaleRead(t *testing.T) {
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeDeploymentSetJSON(t, w, describeDeploymentSetResponse(nil))
	})
	d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, nil)
	d.SetId("ds-test")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	deadline, _ := ctx.Deadline()
	err := waitForDeploymentSetMembers(d, ctx, client, deadline, []string{"rm-member-1"})
	require.Error(t, err)
	assert.Equal(t, "ds-test", d.Id())
	assert.Zero(t, d.Get("rc_instance_ids").(*schema.Set).Len())
}

func TestUnitRdsCustomDeploymentSetRecoveryReadHonorsCancellationAndError(t *testing.T) {
	t.Run("cancelled operation starts no recovery read", func(t *testing.T) {
		calls := 0
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			calls++
			writeDeploymentSetJSON(t, w, describeDeploymentSetResponse(nil))
		})
		d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, nil)
		d.SetId("ds-test")
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		primary := errors.New("primary write failure")
		err := deploymentSetWriteErrorWithRecovery(d, client, ctx, primary)
		require.ErrorIs(t, err, primary)
		assert.Zero(t, calls)
	})
	t.Run("recovery error is preserved with primary error", func(t *testing.T) {
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			writeDeploymentSetJSONWithStatus(t, w, http.StatusNotFound, map[string]interface{}{"Code": "Request.NotFound", "Message": "read failed"})
		})
		d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, nil)
		d.SetId("ds-test")
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		err := deploymentSetWriteErrorWithRecovery(d, client, ctx, errors.New("add failed"))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "add failed")
		assert.Contains(t, err.Error(), "Request.NotFound")
	})
}

func TestUnitRdsCustomDeploymentSetDeleteRejectsHTTP200BusinessError(t *testing.T) {
	for _, code := range []string{"DependencyViolation.NotEmpty", "InternalError"} {
		t.Run(code, func(t *testing.T) {
			describeCalls := 0
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Form.Get("Action") == "DescribeRCDeploymentSets" {
					describeCalls++
				}
				writeDeploymentSetJSON(t, w, map[string]interface{}{"Code": code, "Message": "", "RequestId": "delete-request"})
			})
			d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, nil)
			d.SetId("ds-test")
			err := resourceAliCloudRdsCustomDeploymentSetDeleteContext(context.Background(), d, client)
			require.Error(t, err)
			assert.Contains(t, err.Error(), code)
			assert.Equal(t, "ds-test", d.Id())
			assert.Zero(t, describeCalls)
		})
	}
}

func TestUnitRdsCustomDeploymentSetDeleteDoesNotAcceptStillPresent(t *testing.T) {
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeDeploymentSetJSON(t, w, describeDeploymentSetResponse(nil))
	})
	d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, nil)
	d.SetId("ds-test")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	deadline, _ := ctx.Deadline()
	err := waitForDeploymentSetAbsence(d, ctx, client, deadline)
	require.Error(t, err)
	assert.Equal(t, "ds-test", d.Id())
}

func TestUnitRdsCustomDeploymentSetReadRejectsMalformedMemberAndSetFailure(t *testing.T) {
	for _, raw := range []interface{}{nil, "", 42, map[string]interface{}{"id": "rm-member-1"}, []interface{}{"rm-member-1", nil}} {
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			writeDeploymentSetJSON(t, w, map[string]interface{}{"DeploymentSets": map[string]interface{}{"DeploymentSet": []interface{}{map[string]interface{}{"DeploymentSetId": "ds-test", "InstanceIds": map[string]interface{}{"InstanceId": raw}}}}})
		})
		d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, map[string]interface{}{"rc_instance_ids": []interface{}{"rm-old"}})
		d.SetId("ds-test")
		err := resourceAliCloudRdsCustomDeploymentSetReadContext(context.Background(), d, client)
		require.Error(t, err)
		assert.Equal(t, "ds-test", d.Id())
		assert.ElementsMatch(t, []interface{}{"rm-old"}, d.Get("rc_instance_ids").(*schema.Set).List())
	}

	res := resourceAliCloudRdsCustomDeploymentSet()
	res.Schema["rc_instance_ids"].Elem = &schema.Schema{Type: schema.TypeInt}
	d := schema.TestResourceDataRaw(t, res.Schema, nil)
	d.SetId("ds-test")
	err := applyDeploymentSetRead(d, deploymentSetEntry("ds-test", []string{"rm-member-1"}))
	require.Error(t, err)
	assert.Equal(t, "ds-test", d.Id())
}

func TestUnitRdsCustomDeploymentSetRejectsBusinessEnvelopeEveryOperation(t *testing.T) {
	t.Run("create", func(t *testing.T) {
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			writeDeploymentSetJSON(t, w, map[string]interface{}{"Code": "InternalError", "Message": "", "DeploymentSetId": "ds-test"})
		})
		d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, nil)
		d.MarkNewResource()
		err := resourceAliCloudRdsCustomDeploymentSetCreateContext(context.Background(), d, client)
		require.Error(t, err)
		assert.Empty(t, d.Id())
	})
	for _, tc := range []struct {
		name       string
		action     string
		statusCode int
		remove     bool
	}{
		{name: "add 200", action: "AddRCInstancesToDeploymentSet", statusCode: http.StatusOK},
		{name: "add 201", action: "AddRCInstancesToDeploymentSet", statusCode: http.StatusCreated},
		{name: "remove 200", action: "RemoveRCInstancesFromDeploymentSet", statusCode: http.StatusOK, remove: true},
		{name: "remove 201", action: "RemoveRCInstancesFromDeploymentSet", statusCode: http.StatusCreated, remove: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				response := map[string]interface{}{"Code": "InternalError", "Message": ""}
				if tc.statusCode == http.StatusOK {
					response["Results"] = []interface{}{map[string]interface{}{"RCInstanceId": "rm-member-1", "Status": "Success"}}
				}
				writeDeploymentSetJSONWithStatus(t, w, tc.statusCode, response)
			})
			d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, nil)
			d.SetId("ds-test")
			var err error
			if tc.remove {
				err = removeRCInstancesFromDeploymentSet(d, context.Background(), client, []interface{}{"rm-member-1"}, time.Second)
			} else {
				err = addRCInstancesToDeploymentSet(d, context.Background(), client, []interface{}{"rm-member-1"}, time.Second)
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), "InternalError")
		})
	}
	t.Run("describe", func(t *testing.T) {
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			response := describeDeploymentSetResponse([]string{"rm-member-1"})
			response["Code"] = "InternalError"
			response["Message"] = ""
			writeDeploymentSetJSON(t, w, response)
		})
		d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, nil)
		d.SetId("ds-test")
		err := resourceAliCloudRdsCustomDeploymentSetReadContext(context.Background(), d, client)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "InternalError")
		assert.Equal(t, "ds-test", d.Id())
	})
}

func TestUnitRdsCustomDeploymentSetDeleteWaitAcceptsOnlyExactAbsence(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		code       string
		message    string
		wantAbsent bool
	}{
		{name: "KMS 404", statusCode: http.StatusNotFound, code: "InvalidClusterKms"},
		{name: "request 404", statusCode: http.StatusNotFound, code: "Request.NotFound"},
		{name: "host 404", statusCode: http.StatusNotFound, code: "HostInfo.NotFound"},
		{name: "403 NotFound text", statusCode: http.StatusForbidden, code: "Forbidden", message: "NotFound in message only"},
		{name: "500 NotFound text", statusCode: http.StatusInternalServerError, code: "InternalError", message: "NotFound in message only"},
		{name: "exact absence", statusCode: http.StatusNotFound, code: "DeploymentSet.NotFound", wantAbsent: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				writeDeploymentSetJSONWithStatus(t, w, tt.statusCode, map[string]interface{}{"Code": tt.code, "Message": tt.message})
			})
			d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustomDeploymentSet().Schema, nil)
			d.SetId("ds-test")
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			deadline, _ := ctx.Deadline()
			err := waitForDeploymentSetAbsence(d, ctx, client, deadline)
			if tt.wantAbsent {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.False(t, isDeploymentSetDescribeNotFoundError(err))
			assert.Equal(t, "ds-test", d.Id())
		})
	}
}

func TestUnitRdsCustomDeploymentSetDescribeRejectsMalformedContainers(t *testing.T) {
	tests := []struct {
		name string
		body map[string]interface{}
	}{
		{name: "null DeploymentSets", body: map[string]interface{}{"DeploymentSets": nil}},
		{name: "scalar DeploymentSets", body: map[string]interface{}{"DeploymentSets": "invalid"}},
		{name: "missing DeploymentSet", body: map[string]interface{}{"DeploymentSets": map[string]interface{}{}}},
		{name: "null DeploymentSet", body: map[string]interface{}{"DeploymentSets": map[string]interface{}{"DeploymentSet": nil}}},
		{name: "scalar DeploymentSet", body: map[string]interface{}{"DeploymentSets": map[string]interface{}{"DeploymentSet": "invalid"}}},
		{name: "object DeploymentSet", body: map[string]interface{}{"DeploymentSets": map[string]interface{}{"DeploymentSet": map[string]interface{}{"DeploymentSetId": "ds-test"}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				writeDeploymentSetJSON(t, w, tt.body)
			})
			object, err := NewRdsServiceV2(client).DescribeRdsCustomDeploymentSet("ds-test")
			require.Error(t, err)
			assert.Nil(t, object)
			assert.False(t, isDeploymentSetDescribeNotFoundError(err))
			assert.False(t, errs.NotFoundError(err))
		})
	}
}
