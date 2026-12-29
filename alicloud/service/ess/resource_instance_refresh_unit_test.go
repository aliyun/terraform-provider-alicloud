package ess

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	tea "github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestUnitInstanceRefreshWaitStatesCoverAllStatuses(t *testing.T) {
	allStatuses := []string{
		"Pending", "InProgress", "Paused", "CheckpointPause", "Failed", "Successful",
		"Cancelling", "Cancelled", "RollbackInProgress", "RollbackSuccessful", "RollbackFailed",
	}
	for _, action := range instanceRefreshStatusActions {
		target, pending, converged, failed, ok := instanceRefreshWaitStates(action)
		if !ok || target == "" {
			t.Fatalf("action %s has no wait configuration", action)
		}
		covered := map[string]bool{target: true}
		for _, group := range [][]string{pending, converged, failed} {
			for _, status := range group {
				covered[status] = true
			}
		}
		for _, status := range allStatuses {
			if !covered[status] {
				t.Errorf("action %s does not classify status %s", action, status)
			}
		}
	}
	target, pending, converged, failed, ok := instanceRefreshWaitStates("Rollback")
	if !ok || target != "RollbackSuccessful" ||
		!instanceRefreshStatusInList("RollbackFailed", failed) ||
		!instanceRefreshStatusInList("Failed", failed) ||
		instanceRefreshStatusInList("RollbackFailed", converged) ||
		instanceRefreshStatusInList("RollbackFailed", pending) {
		t.Fatalf("rollback wait states must classify Failed/RollbackFailed as explicit failed states: target=%q pending=%v converged=%v failed=%v",
			target, pending, converged, failed)
	}
	for _, action := range []string{"Cancel", "Rollback", "Suspend", "Resume"} {
		target, pending, converged, failed, ok := instanceRefreshWaitStates(action)
		if !ok {
			t.Fatalf("action %s has no wait configuration", action)
		}
		for _, failure := range []string{"Failed", "RollbackFailed"} {
			if !instanceRefreshStatusInList(failure, failed) {
				t.Errorf("action %s must classify %s as an explicit failed state: target=%q pending=%v converged=%v failed=%v",
					action, failure, target, pending, converged, failed)
			}
			if instanceRefreshStatusInList(failure, converged) || instanceRefreshStatusInList(failure, pending) {
				t.Errorf("action %s must not classify %s as converged or pending: pending=%v converged=%v failed=%v",
					action, failure, pending, converged, failed)
			}
		}
		if instanceRefreshStatusInList(target, failed) {
			t.Errorf("action %s target %s must not be a failed state", action, target)
		}
	}
}

func TestUnitInstanceRefreshStatusDiffSuppress(t *testing.T) {
	cases := []struct {
		oldValue string
		newValue string
		want     bool
	}{
		{"InProgress", "Successful", true},
		{"InProgress", "Paused", true},
		{"InProgress", "cancelled", true},
		{"InProgress", "Cancelled", false},
		{"InProgress", "RollbackSuccessful", false},
		// Legacy status commands on a final task keep the historical behavior:
		// the change is planned and sent, and the service decides whether it is allowed.
		{"Successful", "Cancelled", false},
		{"Failed", "RollbackSuccessful", false},
	}
	for _, tc := range cases {
		if got := instanceRefreshStatusDiffSuppress("status", tc.oldValue, tc.newValue, nil); got != tc.want {
			t.Errorf("suppress(%q->%q)=%v want %v", tc.oldValue, tc.newValue, got, tc.want)
		}
	}
}

func instanceRefreshTestConfig(t *testing.T, values map[string]cty.Value) (cty.Value, *sdktf.ResourceConfig) {
	t.Helper()
	block := resourceAlicloudEssInstanceRefresh().CoreConfigSchema()
	attrs := map[string]cty.Value{}
	for name, attrType := range block.ImpliedType().AttributeTypes() {
		attrs[name] = cty.NullVal(attrType)
	}
	attrs["scaling_group_id"] = cty.StringVal("sg-unit-test")
	for key, value := range values {
		attrs[key] = value
	}
	raw := cty.ObjectVal(attrs)
	return raw, sdktf.NewResourceConfigShimmed(raw, block)
}

func instanceRefreshTestState(status, action string) *sdktf.InstanceState {
	return &sdktf.InstanceState{
		ID: "sg-unit-test:ir-unit-test",
		Attributes: map[string]string{
			"id":               "sg-unit-test:ir-unit-test",
			"scaling_group_id": "sg-unit-test",
			"status":           status,
			"action":           action,
		},
	}
}

func TestUnitInstanceRefreshActionSuppressesLegacyStatusDiff(t *testing.T) {
	res := resourceAlicloudEssInstanceRefresh()
	for _, tc := range []struct {
		name    string
		withRaw bool
	}{
		{name: "raw_config", withRaw: true},
		{name: "merged_fallback", withRaw: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := instanceRefreshTestState("Pending", "")
			raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
				"status": cty.StringVal("Cancelled"),
				"action": cty.StringVal("Resume"),
			})
			if tc.withRaw {
				state.RawConfig = raw
			}
			diff, err := res.Diff(context.Background(), state, cfg, nil)
			if err != nil {
				t.Fatalf("diff failed: %v", err)
			}
			if diff == nil {
				t.Fatal("expected a diff carrying the action change")
			}
			if attr, ok := diff.Attributes["status"]; ok {
				t.Fatalf("legacy status diff must be suppressed when action is configured, got %#v", attr)
			}
			attr, ok := diff.Attributes["action"]
			if !ok || attr.New != "Resume" {
				t.Fatalf("expected the configured action diff, got %#v", diff.Attributes)
			}
		})
	}
}

func TestUnitInstanceRefreshLegacyStatusOnTerminalStateKeepsDiff(t *testing.T) {
	res := resourceAlicloudEssInstanceRefresh()
	raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
		"status": cty.StringVal("Cancelled"),
	})
	state := instanceRefreshTestState("Successful", "")
	state.RawConfig = raw
	diff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil {
		t.Fatalf("diff failed: %v", err)
	}
	if diff == nil {
		t.Fatal("expected a diff for the legacy status change on a final task")
	}
	attr, ok := diff.Attributes["status"]
	if !ok || attr.New != "Cancelled" {
		t.Fatalf("legacy status change on a final task must stay in the plan, got %#v", diff.Attributes)
	}
}

func TestUnitInstanceRefreshFailedActionIsRestoredInState(t *testing.T) {
	var suspendCalls, describeCalls int32
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "SuspendInstanceRefresh":
			atomic.AddInt32(&suspendCalls, 1)
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"Code":"InternalError","Message":"mock failure","RequestId":"req-ess-ir-suspend"}`))
		case "DescribeInstanceRefreshes":
			atomic.AddInt32(&describeCalls, 1)
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"InProgress"}]}}`))
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	res := resourceAlicloudEssInstanceRefresh()
	state := instanceRefreshTestState("InProgress", "")
	raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
		"status": cty.StringVal("InProgress"),
		"action": cty.StringVal("Suspend"),
	})
	state.RawConfig = raw
	diff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff failed: diff=%v err=%v", diff, err)
	}
	diff.RawConfig = raw
	updated, diags := res.Apply(context.Background(), state, diff, client)
	if !diags.HasError() {
		t.Fatal("expected the mocked failure to fail the apply")
	}
	if got := atomic.LoadInt32(&suspendCalls); got != 1 {
		t.Fatalf("expected exactly 1 SuspendInstanceRefresh call, got %d", got)
	}
	if got := atomic.LoadInt32(&describeCalls); got != 0 {
		t.Fatalf("a generic request failure must not be reconciled away by a status readback, got %d Describe calls", got)
	}
	if updated == nil {
		t.Fatal("expected the partial state returned by the failed apply")
	}
	if got := updated.Attributes["action"]; got != "" {
		t.Fatalf("a failed action must be restored in state, got action=%q", got)
	}
	updated.RawConfig = raw
	retryDiff, err := res.Diff(context.Background(), updated, cfg, nil)
	if err != nil {
		t.Fatalf("re-plan failed: %v", err)
	}
	if retryDiff == nil {
		t.Fatal("re-plan of the failed action must not be empty")
	}
	attr, ok := retryDiff.Attributes["action"]
	if !ok || attr.New != "Suspend" {
		t.Fatalf("re-plan of the same configuration must request the action again, got %#v", retryDiff.Attributes)
	}
}

func TestUnitInstanceRefreshRejectedActionWhileTaskPendingIsConsumedWithError(t *testing.T) {
	var suspendCalls int32
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "SuspendInstanceRefresh":
			atomic.AddInt32(&suspendCalls, 1)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"UnsupportedOperation","Message":"mock rejection","RequestId":"req-ess-ir-suspend"}`))
		case "DescribeInstanceRefreshes":
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"InProgress"}]}}`))
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	res := resourceAlicloudEssInstanceRefresh()
	state := instanceRefreshTestState("InProgress", "")
	raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
		"status": cty.StringVal("InProgress"),
		"action": cty.StringVal("Suspend"),
	})
	state.RawConfig = raw
	diff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff failed: diff=%v err=%v", diff, err)
	}
	diff.RawConfig = raw
	updated, diags := res.Apply(context.Background(), state, diff, client)
	if !diags.HasError() {
		t.Fatal("expected the status rejection to be surfaced as an error")
	}
	if got := atomic.LoadInt32(&suspendCalls); got != 1 {
		t.Fatalf("expected exactly 1 SuspendInstanceRefresh call, got %d", got)
	}
	if got := updated.Attributes["action"]; got != "Suspend" {
		t.Fatalf("a status-rejected command must be consumed instead of resent, got action=%q", got)
	}
	updated.RawConfig = raw
	retryDiff, err := res.Diff(context.Background(), updated, cfg, nil)
	if err != nil {
		t.Fatalf("re-plan failed: %v", err)
	}
	if retryDiff != nil && len(retryDiff.Attributes) != 0 {
		t.Fatalf("a status-rejected command must not be resent, got %#v", retryDiff.Attributes)
	}
}

func TestUnitInstanceRefreshRejectedActionOnTerminalTaskIsRestored(t *testing.T) {
	var suspendCalls int32
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "SuspendInstanceRefresh":
			atomic.AddInt32(&suspendCalls, 1)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"UnsupportedOperation","Message":"mock rejection","RequestId":"req-ess-ir-suspend"}`))
		case "DescribeInstanceRefreshes":
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"Successful"}]}}`))
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	res := resourceAlicloudEssInstanceRefresh()
	state := instanceRefreshTestState("InProgress", "")
	raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
		"action": cty.StringVal("Suspend"),
	})
	state.RawConfig = raw
	diff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff failed: diff=%v err=%v", diff, err)
	}
	diff.RawConfig = raw
	updated, diags := res.Apply(context.Background(), state, diff, client)
	if !diags.HasError() {
		t.Fatal("a rejected action on a task that reached another terminal state must be reported as an error")
	}
	if got := atomic.LoadInt32(&suspendCalls); got != 1 {
		t.Fatalf("expected exactly 1 SuspendInstanceRefresh call, got %d", got)
	}
	if got := updated.Attributes["action"]; got != "" {
		t.Fatalf("a rejected action on a terminal task must restore the previous action, got action=%q", got)
	}
	updated.RawConfig = raw
	second, err := res.Diff(context.Background(), updated, cfg, nil)
	if err != nil {
		t.Fatalf("re-plan failed: %v", err)
	}
	if second == nil {
		t.Fatal("re-plan of the rejected action on a terminal task must not be empty")
	}
	if attr, ok := second.Attributes["action"]; !ok || attr.New != "Suspend" {
		t.Fatalf("re-plan of the same configuration must request the action again, got %#v", second.Attributes)
	}
}

func TestUnitInstanceRefreshStateRejectionWithReachedTargetIsConsumed(t *testing.T) {
	var cancelCalls int32
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "CancelInstanceRefresh":
			atomic.AddInt32(&cancelCalls, 1)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"UnsupportedOperation","Message":"mock rejection","RequestId":"req-ess-ir-cancel"}`))
		case "DescribeInstanceRefreshes":
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"Cancelled"}]}}`))
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	res := resourceAlicloudEssInstanceRefresh()
	state := instanceRefreshTestState("InProgress", "")
	raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
		"action": cty.StringVal("Cancel"),
	})
	state.RawConfig = raw
	diff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff failed: diff=%v err=%v", diff, err)
	}
	diff.RawConfig = raw
	updated, diags := res.Apply(context.Background(), state, diff, client)
	if diags.HasError() {
		t.Fatalf("a task already at the requested target must consume the command: %v", diags)
	}
	if got := atomic.LoadInt32(&cancelCalls); got != 1 {
		t.Fatalf("expected exactly 1 CancelInstanceRefresh call, got %d", got)
	}
	if got := updated.Attributes["action"]; got != "Cancel" {
		t.Fatalf("command must stay consumed in state, got action=%q", got)
	}
	if got := updated.Attributes["status"]; got != "Cancelled" {
		t.Fatalf("readback must store the observed target status, got status=%q", got)
	}
	updated.RawConfig = raw
	second, err := res.Diff(context.Background(), updated, cfg, nil)
	if err != nil {
		t.Fatalf("re-plan failed: %v", err)
	}
	if second != nil && len(second.Attributes) != 0 {
		t.Fatalf("plan must converge after the consumed command, got %#v", second.Attributes)
	}
}

func TestUnitInstanceRefreshActionPermissionErrorIsPropagated(t *testing.T) {
	var suspendCalls, describeCalls int32
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "SuspendInstanceRefresh":
			atomic.AddInt32(&suspendCalls, 1)
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"Code":"Forbidden","Message":"no permission","RequestId":"req-ess-ir-suspend"}`))
		case "DescribeInstanceRefreshes":
			atomic.AddInt32(&describeCalls, 1)
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"InProgress"}]}}`))
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	res := resourceAlicloudEssInstanceRefresh()
	state := instanceRefreshTestState("InProgress", "")
	raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
		"status": cty.StringVal("InProgress"),
		"action": cty.StringVal("Suspend"),
	})
	state.RawConfig = raw
	diff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff failed: diff=%v err=%v", diff, err)
	}
	diff.RawConfig = raw
	updated, diags := res.Apply(context.Background(), state, diff, client)
	if !diags.HasError() {
		t.Fatal("an authorization error must be reported as an error")
	}
	if got := atomic.LoadInt32(&suspendCalls); got != 1 {
		t.Fatalf("expected exactly 1 SuspendInstanceRefresh call, got %d", got)
	}
	if got := atomic.LoadInt32(&describeCalls); got != 0 {
		t.Fatalf("authorization errors must not be reconciled away by a status readback, got %d Describe calls", got)
	}
	if got := updated.Attributes["action"]; got != "" {
		t.Fatalf("authorization failure must restore the previous action, got action=%q", got)
	}
	updated.RawConfig = raw
	retryDiff, err := res.Diff(context.Background(), updated, cfg, nil)
	if err != nil {
		t.Fatalf("re-plan failed: %v", err)
	}
	if attr, ok := retryDiff.Attributes["action"]; !ok || attr.New != "Suspend" {
		t.Fatalf("re-plan of the same configuration must request the action again, got %#v", retryDiff.Attributes)
	}
}

func TestUnitInstanceRefreshTimeoutRefreshesConvergedTask(t *testing.T) {
	var suspendCalls, describeCalls int32
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "SuspendInstanceRefresh":
			atomic.AddInt32(&suspendCalls, 1)
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-suspend"}`))
		case "DescribeInstanceRefreshes":
			status := "InProgress"
			if atomic.AddInt32(&describeCalls, 1) > 1 {
				status = "Successful"
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "req-ess-ir-describe",
				"InstanceRefreshTasks": map[string]interface{}{
					"InstanceRefreshTask": []interface{}{map[string]interface{}{
						"ScalingGroupId":        "sg-unit-test",
						"InstanceRefreshTaskId": "ir-unit-test",
						"Status":                status,
					}},
				},
			})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	res := resourceAlicloudEssInstanceRefresh()
	state := instanceRefreshTestState("InProgress", "")
	raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
		"action": cty.StringVal("Suspend"),
	})
	state.RawConfig = raw
	diff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff failed: diff=%v err=%v", diff, err)
	}
	diff.RawConfig = raw
	diff.Meta = map[string]interface{}{
		schema.TimeoutKey: map[string]interface{}{
			schema.TimeoutUpdate: 3 * time.Second,
		},
	}
	updated, diags := res.Apply(context.Background(), state, diff, client)
	if diags.HasError() {
		t.Fatalf("a converged outcome after the update timeout must consume the command: %v", diags)
	}
	if got := atomic.LoadInt32(&suspendCalls); got != 1 {
		t.Fatalf("expected exactly 1 SuspendInstanceRefresh call, got %d", got)
	}
	if got := atomic.LoadInt32(&describeCalls); got < 2 {
		t.Fatalf("expected a status readback after the timeout, got %d Describe calls", got)
	}
	if got := updated.Attributes["action"]; got != "Suspend" {
		t.Fatalf("converged command must stay consumed in state, got action=%q", got)
	}
	if got := updated.Attributes["status"]; got != "Successful" {
		t.Fatalf("readback must store the observed terminal status, got status=%q", got)
	}
	if got := updated.Attributes["unconfirmed_action"]; got != "" {
		t.Fatalf("a consumed command must not remain unconfirmed, got unconfirmed_action=%q", got)
	}
	updated.RawConfig = raw
	second, err := res.Diff(context.Background(), updated, cfg, nil)
	if err != nil {
		t.Fatalf("re-plan failed: %v", err)
	}
	if second != nil && len(second.Attributes) != 0 {
		t.Fatalf("plan must converge after the consumed command, got %#v", second.Attributes)
	}
}

func TestUnitInstanceRefreshTimeoutWhilePendingRestoresAction(t *testing.T) {
	var suspendCalls, describeCalls int32
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "SuspendInstanceRefresh":
			atomic.AddInt32(&suspendCalls, 1)
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-suspend"}`))
		case "DescribeInstanceRefreshes":
			atomic.AddInt32(&describeCalls, 1)
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"InProgress"}]}}`))
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	res := resourceAlicloudEssInstanceRefresh()
	state := instanceRefreshTestState("InProgress", "")
	raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
		"status": cty.StringVal("InProgress"),
		"action": cty.StringVal("Suspend"),
	})
	state.RawConfig = raw
	diff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff failed: diff=%v err=%v", diff, err)
	}
	diff.RawConfig = raw
	diff.Meta = map[string]interface{}{
		schema.TimeoutKey: map[string]interface{}{
			schema.TimeoutUpdate: 3 * time.Second,
		},
	}
	updated, diags := res.Apply(context.Background(), state, diff, client)
	if !diags.HasError() {
		t.Fatal("a task still pending after the update timeout must fail the apply")
	}
	if got := atomic.LoadInt32(&suspendCalls); got != 1 {
		t.Fatalf("expected exactly 1 SuspendInstanceRefresh call, got %d", got)
	}
	if got := atomic.LoadInt32(&describeCalls); got < 2 {
		t.Fatalf("expected a status readback after the timeout, got %d Describe calls", got)
	}
	if updated == nil {
		t.Fatal("expected the partial state returned by the failed apply")
	}
	if got := updated.Attributes["action"]; got != "" {
		t.Fatalf("a still-pending timed-out action must be restored in state, got action=%q", got)
	}
	if got := updated.Attributes["unconfirmed_action"]; got != "Suspend" {
		t.Fatalf("a still-pending timed-out action must be recorded as unconfirmed, got unconfirmed_action=%q", got)
	}
	updated.RawConfig = raw
	retryDiff, err := res.Diff(context.Background(), updated, cfg, nil)
	if err != nil {
		t.Fatalf("re-plan failed: %v", err)
	}
	if retryDiff == nil {
		t.Fatal("re-plan of the still-pending action must not be empty")
	}
	if attr, ok := retryDiff.Attributes["action"]; !ok || attr.New != "Suspend" {
		t.Fatalf("re-plan of the same configuration must request the action again, got %#v", retryDiff.Attributes)
	}
}

func TestUnitInstanceRefreshTimedOutActionTerminalRejectionIsConsumedOnRetry(t *testing.T) {
	var suspendCalls, describeCalls int32
	timeoutClient := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "SuspendInstanceRefresh":
			atomic.AddInt32(&suspendCalls, 1)
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-suspend"}`))
		case "DescribeInstanceRefreshes":
			atomic.AddInt32(&describeCalls, 1)
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"InProgress"}]}}`))
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	res := resourceAlicloudEssInstanceRefresh()
	state := instanceRefreshTestState("InProgress", "")
	raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
		"action": cty.StringVal("Suspend"),
	})
	state.RawConfig = raw
	diff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff failed: diff=%v err=%v", diff, err)
	}
	diff.RawConfig = raw
	diff.Meta = map[string]interface{}{
		schema.TimeoutKey: map[string]interface{}{
			schema.TimeoutUpdate: 3 * time.Second,
		},
	}
	timedOut, diags := res.Apply(context.Background(), state, diff, timeoutClient)
	if !diags.HasError() {
		t.Fatal("a task still pending after the update timeout must fail the apply")
	}
	if timedOut == nil || timedOut.Attributes["action"] != "" || timedOut.Attributes["unconfirmed_action"] != "Suspend" {
		t.Fatalf("the timed-out action must be restored and recorded as unconfirmed, got action=%q unconfirmed_action=%q",
			timedOut.Attributes["action"], timedOut.Attributes["unconfirmed_action"])
	}

	var retrySuspendCalls int32
	terminalClient := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "SuspendInstanceRefresh":
			atomic.AddInt32(&retrySuspendCalls, 1)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"InvalidOperation.InstanceRefreshTaskStatusUnsupported","Message":"mock rejection","RequestId":"req-ess-ir-suspend-retry"}`))
		case "DescribeInstanceRefreshes":
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"Successful"}]}}`))
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	timedOut.RawConfig = raw
	retryDiff, err := res.Diff(context.Background(), timedOut, cfg, nil)
	if err != nil || retryDiff == nil {
		t.Fatalf("re-plan of the timed-out action must request it again: diff=%v err=%v", retryDiff, err)
	}
	if attr, ok := retryDiff.Attributes["action"]; !ok || attr.New != "Suspend" {
		t.Fatalf("re-plan of the same configuration must request the action again, got %#v", retryDiff.Attributes)
	}
	retryDiff.RawConfig = raw
	consumed, retryDiags := res.Apply(context.Background(), timedOut, retryDiff, terminalClient)
	if !retryDiags.HasError() {
		t.Fatal("the rejected retry must still surface the service rejection as an error")
	}
	if got := atomic.LoadInt32(&retrySuspendCalls); got != 1 {
		t.Fatalf("expected exactly 1 retried SuspendInstanceRefresh call, got %d", got)
	}
	if got := consumed.Attributes["action"]; got != "Suspend" {
		t.Fatalf("a rejected retry of an already sent action on a terminal task must consume the command, got action=%q", got)
	}
	if got := consumed.Attributes["unconfirmed_action"]; got != "" {
		t.Fatalf("the consumed retry must clear unconfirmed_action, got %q", got)
	}
	if got := atomic.LoadInt32(&suspendCalls); got != 1 {
		t.Fatalf("expected exactly 1 initial SuspendInstanceRefresh call, got %d", got)
	}
	if got := atomic.LoadInt32(&describeCalls); got < 2 {
		t.Fatalf("expected a status readback after the timeout, got %d Describe calls", got)
	}
	consumed.RawConfig = raw
	converged, err := res.Diff(context.Background(), consumed, cfg, nil)
	if err != nil {
		t.Fatalf("re-plan failed: %v", err)
	}
	if converged != nil && len(converged.Attributes) != 0 {
		t.Fatalf("the same configuration must converge after the consumed retry, got %#v", converged.Attributes)
	}
}

func TestUnitInstanceRefreshLegacyStatusTimeoutConverges(t *testing.T) {
	var cancelCalls, describeCalls int32
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "CancelInstanceRefresh":
			atomic.AddInt32(&cancelCalls, 1)
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-cancel"}`))
		case "DescribeInstanceRefreshes":
			status := "InProgress"
			if atomic.AddInt32(&describeCalls, 1) > 1 {
				status = "Cancelled"
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "req-ess-ir-describe",
				"InstanceRefreshTasks": map[string]interface{}{
					"InstanceRefreshTask": []interface{}{map[string]interface{}{
						"ScalingGroupId":        "sg-unit-test",
						"InstanceRefreshTaskId": "ir-unit-test",
						"Status":                status,
					}},
				},
			})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	res := resourceAlicloudEssInstanceRefresh()
	state := instanceRefreshTestState("InProgress", "")
	raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
		"status": cty.StringVal("Cancelled"),
	})
	state.RawConfig = raw
	diff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff failed: diff=%v err=%v", diff, err)
	}
	diff.RawConfig = raw
	diff.Meta = map[string]interface{}{
		schema.TimeoutKey: map[string]interface{}{
			schema.TimeoutUpdate: 3 * time.Second,
		},
	}
	updated, diags := res.Apply(context.Background(), state, diff, client)
	if diags.HasError() {
		t.Fatalf("a converged legacy command after the update timeout must not fail the apply: %v", diags)
	}
	if got := atomic.LoadInt32(&cancelCalls); got != 1 {
		t.Fatalf("expected exactly 1 CancelInstanceRefresh call, got %d", got)
	}
	if got := updated.Attributes["status"]; got != "Cancelled" {
		t.Fatalf("readback must store the observed terminal status, got status=%q", got)
	}
}

func TestUnitInstanceRefreshDeclaresUpdateTimeout(t *testing.T) {
	res := resourceAlicloudEssInstanceRefresh()
	if res.Timeouts == nil || res.Timeouts.Update == nil {
		t.Fatal("resource must declare a user-configurable update timeout")
	}
	if got := *res.Timeouts.Update; got != 20*time.Minute {
		t.Fatalf("update timeout default must stay 20m, got %s", got)
	}
}

func TestUnitInstanceRefreshTerminalWaitFailureConsumesAction(t *testing.T) {
	var rollbackCalls int32
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "RollbackInstanceRefresh":
			atomic.AddInt32(&rollbackCalls, 1)
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-rollback"}`))
		case "DescribeInstanceRefreshes":
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"RollbackFailed"}]}}`))
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	res := resourceAlicloudEssInstanceRefresh()
	state := instanceRefreshTestState("InProgress", "")
	raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
		"status": cty.StringVal("InProgress"),
		"action": cty.StringVal("Rollback"),
	})
	state.RawConfig = raw
	diff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff failed: diff=%v err=%v", diff, err)
	}
	diff.RawConfig = raw
	updated, diags := res.Apply(context.Background(), state, diff, client)
	if !diags.HasError() {
		t.Fatal("expected the RollbackFailed wait to fail the apply")
	}
	if got := atomic.LoadInt32(&rollbackCalls); got != 1 {
		t.Fatalf("expected exactly 1 RollbackInstanceRefresh call, got %d", got)
	}
	if updated == nil {
		t.Fatal("expected the partial state returned by the failed apply")
	}
	if got := updated.Attributes["action"]; got != "Rollback" {
		t.Fatalf("terminal failed command must stay consumed in state, got action=%q", got)
	}
	updated.RawConfig = raw
	second, err := res.Diff(context.Background(), updated, cfg, nil)
	if err != nil {
		t.Fatalf("re-plan failed: %v", err)
	}
	if second != nil && len(second.Attributes) != 0 {
		t.Fatalf("a terminal failed command must not be resent, got %#v", second.Attributes)
	}
}

func TestUnitInstanceRefreshActionAndLegacyStatusConverge(t *testing.T) {
	var resumeCalls, cancelCalls int32
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "ResumeInstanceRefresh":
			atomic.AddInt32(&resumeCalls, 1)
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-resume"}`))
		case "CancelInstanceRefresh":
			atomic.AddInt32(&cancelCalls, 1)
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-cancel"}`))
		case "DescribeInstanceRefreshes":
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"InProgress"}]}}`))
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	res := resourceAlicloudEssInstanceRefresh()
	state := instanceRefreshTestState("Pending", "")
	raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
		"status": cty.StringVal("Cancelled"),
		"action": cty.StringVal("Resume"),
	})
	state.RawConfig = raw
	diff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff failed: diff=%v err=%v", diff, err)
	}
	diff.RawConfig = raw
	updated, diags := res.Apply(context.Background(), state, diff, client)
	if diags.HasError() {
		t.Fatalf("apply failed: %v", diags)
	}
	if got := atomic.LoadInt32(&resumeCalls); got != 1 {
		t.Fatalf("expected exactly 1 ResumeInstanceRefresh call, got %d", got)
	}
	if got := atomic.LoadInt32(&cancelCalls); got != 0 {
		t.Fatalf("action must take precedence over legacy status, got %d CancelInstanceRefresh calls", got)
	}
	if got := updated.Attributes["action"]; got != "Resume" {
		t.Fatalf("successful action must stay in state, got action=%q", got)
	}
	if got := updated.Attributes["status"]; got != "InProgress" {
		t.Fatalf("readback must store the observed status, got status=%q", got)
	}
	updated.RawConfig = raw
	second, err := res.Diff(context.Background(), updated, cfg, nil)
	if err != nil {
		t.Fatalf("second diff failed: %v", err)
	}
	if second != nil && len(second.Attributes) != 0 {
		t.Fatalf("plan must converge after the action apply, got %#v", second.Attributes)
	}
}

func instanceRefreshUnitTestClient(t *testing.T, statuses ...string) (*EssService, *int32) {
	t.Helper()
	var calls int32
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		if action := r.Form.Get("Action"); action != "DescribeInstanceRefreshes" {
			t.Errorf("unexpected Action %q", action)
		}
		index := int(atomic.AddInt32(&calls, 1)) - 1
		if index >= len(statuses) {
			index = len(statuses) - 1
		}
		tasks := []interface{}{}
		if statuses[index] != "" {
			tasks = append(tasks, map[string]interface{}{
				"ScalingGroupId":        "sg-unit-test",
				"InstanceRefreshTaskId": "ir-unit-test",
				"Status":                statuses[index],
			})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"RequestId": "req-ess-ir-unit",
			"InstanceRefreshTasks": map[string]interface{}{
				"InstanceRefreshTask": tasks,
			},
		})
	})
	return &EssService{client}, &calls
}

func TestUnitInstanceRefreshWaitRollbackFailedIsExplicit(t *testing.T) {
	for _, action := range []string{"Cancel", "Rollback", "Suspend", "Resume"} {
		for _, failure := range []string{"Failed", "RollbackFailed"} {
			t.Run(action+"_"+failure, func(t *testing.T) {
				service, _ := instanceRefreshUnitTestClient(t, failure)
				target, pending, converged, failed, ok := instanceRefreshWaitStates(action)
				if !ok {
					t.Fatalf("%s wait states missing", action)
				}
				err := waitInstanceRefreshStatus(context.Background(), *service, "sg-unit-test:ir-unit-test", target, pending, converged, failed, 10*time.Second)
				if !errors.Is(err, errInstanceRefreshWaitFailed) {
					t.Fatalf("expected explicit %s error for action %s, got %v", failure, action, err)
				}
				var unexpected *retry.UnexpectedStateError
				if errors.As(err, &unexpected) {
					t.Fatalf("%s for action %s must not surface as UnexpectedStateError: %v", failure, action, err)
				}
			})
		}
	}
}

func TestUnitInstanceRefreshFailedTerminalConsumesActionForAllActions(t *testing.T) {
	for _, tc := range []struct {
		action string
		api    string
	}{
		{"Cancel", "CancelInstanceRefresh"},
		{"Suspend", "SuspendInstanceRefresh"},
		{"Resume", "ResumeInstanceRefresh"},
		{"Rollback", "RollbackInstanceRefresh"},
	} {
		t.Run(tc.action, func(t *testing.T) {
			var actionCalls int32
			client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("cannot parse the provider request: %s", err)
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case tc.api:
					atomic.AddInt32(&actionCalls, 1)
					_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-action"}`))
				case "DescribeInstanceRefreshes":
					_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"RollbackFailed"}]}}`))
				default:
					t.Errorf("unexpected Action %q", r.Form.Get("Action"))
				}
			})
			res := resourceAlicloudEssInstanceRefresh()
			state := instanceRefreshTestState("InProgress", "")
			raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
				"action": cty.StringVal(tc.action),
			})
			state.RawConfig = raw
			diff, err := res.Diff(context.Background(), state, cfg, nil)
			if err != nil || diff == nil {
				t.Fatalf("diff failed: diff=%v err=%v", diff, err)
			}
			diff.RawConfig = raw
			updated, diags := res.Apply(context.Background(), state, diff, client)
			if !diags.HasError() {
				t.Fatalf("action %s must report an error when the task ends in a failure terminal state", tc.action)
			}
			if got := atomic.LoadInt32(&actionCalls); got != 1 {
				t.Fatalf("expected exactly 1 %s call, got %d", tc.api, got)
			}
			if updated == nil {
				t.Fatal("expected the partial state returned by the failed apply")
			}
			if got := updated.Attributes["action"]; got != tc.action {
				t.Fatalf("terminal failed command must stay consumed in state, got action=%q", got)
			}
			if got := updated.Attributes["unconfirmed_action"]; got != "" {
				t.Fatalf("terminal failed command must clear unconfirmed_action, got %q", got)
			}
			updated.RawConfig = raw
			second, err := res.Diff(context.Background(), updated, cfg, nil)
			if err != nil {
				t.Fatalf("re-plan failed: %v", err)
			}
			if second != nil && len(second.Attributes) != 0 {
				t.Fatalf("a terminal failed command must not be resent, got %#v", second.Attributes)
			}
		})
	}
}

func TestUnitInstanceRefreshWaitConvergesOnTerminalStatus(t *testing.T) {
	service, _ := instanceRefreshUnitTestClient(t, "Successful")
	target, pending, converged, failed, ok := instanceRefreshWaitStates("Resume")
	if !ok {
		t.Fatal("resume wait states missing")
	}
	if err := waitInstanceRefreshStatus(context.Background(), *service, "sg-unit-test:ir-unit-test", target, pending, converged, failed, 10*time.Second); err != nil {
		t.Fatalf("expected a legal terminal status to converge the wait, got %v", err)
	}
}

func TestUnitInstanceRefreshWaitNotFound(t *testing.T) {
	service, _ := instanceRefreshUnitTestClient(t, "")
	target, pending, converged, failed, ok := instanceRefreshWaitStates("Suspend")
	if !ok {
		t.Fatal("suspend wait states missing")
	}
	err := waitInstanceRefreshStatus(context.Background(), *service, "sg-unit-test:ir-unit-test", target, pending, converged, failed, 10*time.Second)
	if !errors.Is(err, errInstanceRefreshWaitNotFound) {
		t.Fatalf("expected not found sentinel, got %v", err)
	}
}

func TestUnitInstanceRefreshDescribeContextIsSingleAttempt(t *testing.T) {
	t.Setenv(helper.EnvRetryMax5xx, "")
	var hits int32
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		if action := r.Form.Get("Action"); action != "DescribeInstanceRefreshes" {
			t.Errorf("unexpected Action %q", action)
		}
		atomic.AddInt32(&hits, 1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"Code":"InternalError","Message":"mock failure","RequestId":"req-ess-ir-describe"}`))
	})
	service := EssService{client}
	if _, err := service.DescribeInstanceRefreshWithContext(context.Background(), "sg-unit-test:ir-unit-test"); err == nil {
		t.Fatal("expected the mocked 500 to fail")
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("context Describe must issue exactly one HTTP request per call, got %d", got)
	}
}

func TestUnitInstanceRefreshWaitDescribeUsesSingleLayerRetry(t *testing.T) {
	// With a non-zero 5xx cap the SDK autoRetry stays enabled for legacy RpcPost
	// callers, so a double-layer waiter would exceed the outer policy attempt
	// count; the context-aware Describe must make exactly one HTTP request per
	// outer RetryWithPolicy attempt (1 initial + 1 capped retry = 2).
	t.Setenv(helper.EnvRetryMax5xx, "1")
	var hits int32
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		if action := r.Form.Get("Action"); action != "DescribeInstanceRefreshes" {
			t.Errorf("unexpected Action %q", action)
		}
		atomic.AddInt32(&hits, 1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"Code":"InternalError","Message":"mock failure","RequestId":"req-ess-ir-describe"}`))
	})
	service := EssService{client}
	target, pending, converged, failed, ok := instanceRefreshWaitStates("Suspend")
	if !ok {
		t.Fatal("suspend wait states missing")
	}
	err := waitInstanceRefreshStatus(context.Background(), service, "sg-unit-test:ir-unit-test", target, pending, converged, failed, 60*time.Second)
	if !errors.Is(err, errInstanceRefreshWaitRead) {
		t.Fatalf("expected read error sentinel, got %v", err)
	}
	if got := atomic.LoadInt32(&hits); got != 2 {
		t.Fatalf("expected exactly 2 HTTP requests (1 + 1 capped server-5xx retry, one HTTP attempt each), got %d", got)
	}
}

func TestUnitInstanceRefreshDescribeContextSelectsMatchingTask(t *testing.T) {
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		if action := r.Form.Get("Action"); action != "DescribeInstanceRefreshes" {
			t.Errorf("unexpected Action %q", action)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"other-task","Status":"Failed"},{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"Successful"}]}}`))
	})
	service := EssService{client}
	object, err := service.DescribeInstanceRefreshWithContext(context.Background(), "sg-unit-test:ir-unit-test")
	if err != nil {
		t.Fatalf("describe failed: %v", err)
	}
	if got := object["Status"]; got != "Successful" {
		t.Fatalf("expected the matching task, got status=%v", got)
	}
}

func TestUnitInstanceRefreshDescribeContextHandlesNullTasks(t *testing.T) {
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		if action := r.Form.Get("Action"); action != "DescribeInstanceRefreshes" {
			t.Errorf("unexpected Action %q", action)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":null}}`))
	})
	service := EssService{client}
	if _, err := service.DescribeInstanceRefreshWithContext(context.Background(), "sg-unit-test:ir-unit-test"); err == nil {
		t.Fatal("expected a read error for a null task list")
	} else if instanceRefreshIsNotFoundError(err) {
		t.Fatalf("a null task list must not be classified as not found: %v", err)
	}
	res := resourceAlicloudEssInstanceRefresh()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"scaling_group_id": "sg-unit-test"})
	d.SetId("sg-unit-test:ir-unit-test")
	if diags := res.ReadContext(context.Background(), d, client); !diags.HasError() {
		t.Fatal("Read must fail on a null task list instead of clearing state")
	}
	if got := d.Id(); got != "sg-unit-test:ir-unit-test" {
		t.Fatalf("Read must keep the resource ID on a null task list, got %q", got)
	}
}

func TestUnitInstanceRefreshDescribeRejectsMalformedMetadata(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{
			name: "non_numeric_total_count",
			body: `{"RequestId":"req-ess-ir-describe","TotalCount":"invalid","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-other","Status":"Successful"}]}}`,
		},
		{
			name: "negative_total_count",
			body: `{"RequestId":"req-ess-ir-describe","TotalCount":-1,"InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-other","Status":"Successful"}]}}`,
		},
		{
			name: "null_total_count",
			body: `{"RequestId":"req-ess-ir-describe","TotalCount":null,"InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-other","Status":"Successful"}]}}`,
		},
		{
			name: "non_string_next_token",
			body: `{"RequestId":"req-ess-ir-describe","TotalCount":1,"NextToken":123,"InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-other","Status":"Successful"}]}}`,
		},
		{
			name: "null_next_token",
			body: `{"RequestId":"req-ess-ir-describe","TotalCount":1,"NextToken":null,"InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-other","Status":"Successful"}]}}`,
		},
		{
			name: "missing_tasks_container_without_total",
			body: `{"RequestId":"req-ess-ir-describe"}`,
		},
		{
			name: "null_tasks_container_without_total",
			body: `{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":null}`,
		},
		{
			name: "missing_tasks_container_with_nonzero_total",
			body: `{"RequestId":"req-ess-ir-describe","TotalCount":2}`,
		},
		{
			name: "missing_tasks_container_with_next_token",
			body: `{"RequestId":"req-ess-ir-describe","TotalCount":0,"NextToken":"page-2"}`,
		},
		{
			name: "missing_task_list",
			body: `{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{}}`,
		},
		{
			name: "null_task_list_with_nonzero_total",
			body: `{"RequestId":"req-ess-ir-describe","TotalCount":1,"InstanceRefreshTasks":{"InstanceRefreshTask":null}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("cannot parse the provider request: %s", err)
				}
				if action := r.Form.Get("Action"); action != "DescribeInstanceRefreshes" {
					t.Errorf("unexpected Action %q", action)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tc.body))
			})
			service := EssService{client}
			objectLegacy, errLegacy := service.DescribeEssInstanceRefresh("sg-unit-test:ir-unit-test")
			objectContext, errContext := service.DescribeInstanceRefreshWithContext(context.Background(), "sg-unit-test:ir-unit-test")
			for _, result := range []struct {
				name   string
				object map[string]interface{}
				err    error
			}{
				{"DescribeEssInstanceRefresh", objectLegacy, errLegacy},
				{"DescribeInstanceRefreshWithContext", objectContext, errContext},
			} {
				if result.err == nil {
					t.Fatalf("%s must reject malformed metadata, got object=%v", result.name, result.object)
				}
				if instanceRefreshIsNotFoundError(result.err) {
					t.Fatalf("%s must return a read error rather than not found, got %v", result.name, result.err)
				}
			}
			res := resourceAlicloudEssInstanceRefresh()
			d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"scaling_group_id": "sg-unit-test"})
			d.SetId("sg-unit-test:ir-unit-test")
			if diags := res.ReadContext(context.Background(), d, client); !diags.HasError() {
				t.Fatalf("%s: Read must fail on malformed metadata instead of clearing state", tc.name)
			}
			if got := d.Id(); got != "sg-unit-test:ir-unit-test" {
				t.Fatalf("%s: Read must keep the resource ID on malformed metadata, got %q", tc.name, got)
			}
		})
	}
}

func TestUnitInstanceRefreshDescribeAbsenceRequiresExplicitEmptyList(t *testing.T) {
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		if action := r.Form.Get("Action"); action != "DescribeInstanceRefreshes" {
			t.Errorf("unexpected Action %q", action)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","TotalCount":0,"InstanceRefreshTasks":{"InstanceRefreshTask":[]}}`))
	})
	service := EssService{client}
	if _, err := service.DescribeEssInstanceRefresh("sg-unit-test:ir-unit-test"); err == nil || !instanceRefreshIsNotFoundError(err) {
		t.Fatalf("expected not found for an explicit empty task list, got %v", err)
	}
	if _, err := service.DescribeInstanceRefreshWithContext(context.Background(), "sg-unit-test:ir-unit-test"); err == nil || !instanceRefreshIsNotFoundError(err) {
		t.Fatalf("expected not found for an explicit empty task list, got %v", err)
	}
	res := resourceAlicloudEssInstanceRefresh()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"scaling_group_id": "sg-unit-test"})
	d.SetId("sg-unit-test:ir-unit-test")
	if diags := res.ReadContext(context.Background(), d, client); diags.HasError() {
		t.Fatalf("Read must clear state on verified absence: %v", diags)
	}
	if got := d.Id(); got != "" {
		t.Fatalf("Read must clear the resource ID on verified absence, got %q", got)
	}
}

func TestUnitInstanceRefreshDescribeAbsenceAllowsOmittedContainerWithZeroTotal(t *testing.T) {
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		if action := r.Form.Get("Action"); action != "DescribeInstanceRefreshes" {
			t.Errorf("unexpected Action %q", action)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","TotalCount":0}`))
	})
	service := EssService{client}
	if _, err := service.DescribeEssInstanceRefresh("sg-unit-test:ir-unit-test"); err == nil || !instanceRefreshIsNotFoundError(err) {
		t.Fatalf("expected not found when the service omits the empty task container with TotalCount 0, got %v", err)
	}
	if _, err := service.DescribeInstanceRefreshWithContext(context.Background(), "sg-unit-test:ir-unit-test"); err == nil || !instanceRefreshIsNotFoundError(err) {
		t.Fatalf("expected not found when the service omits the empty task container with TotalCount 0, got %v", err)
	}
	res := resourceAlicloudEssInstanceRefresh()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"scaling_group_id": "sg-unit-test"})
	d.SetId("sg-unit-test:ir-unit-test")
	if diags := res.ReadContext(context.Background(), d, client); diags.HasError() {
		t.Fatalf("Read must converge on an omitted empty task container with TotalCount 0: %v", diags)
	}
	if got := d.Id(); got != "" {
		t.Fatalf("Read must clear the resource ID on verified absence, got %q", got)
	}
}

func TestUnitInstanceRefreshRejectedActionWithOtherBusinessCodeIsConsumedWithError(t *testing.T) {
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "SuspendInstanceRefresh":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"UnsupportedOperation","Message":"mock rejection","RequestId":"req-ess-ir-suspend"}`))
		case "DescribeInstanceRefreshes":
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"InProgress"}]}}`))
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	res := resourceAlicloudEssInstanceRefresh()
	state := instanceRefreshTestState("InProgress", "")
	raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
		"action": cty.StringVal("Suspend"),
	})
	state.RawConfig = raw
	diff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff failed: diff=%v err=%v", diff, err)
	}
	diff.RawConfig = raw
	updated, diags := res.Apply(context.Background(), state, diff, client)
	if !diags.HasError() {
		t.Fatal("a non-retryable business rejection must be reported as an error")
	}
	if got := updated.Attributes["action"]; got != "Suspend" {
		t.Fatalf("a business rejection must consume the command, got action=%q", got)
	}
	updated.RawConfig = raw
	second, err := res.Diff(context.Background(), updated, cfg, nil)
	if err != nil {
		t.Fatalf("re-plan failed: %v", err)
	}
	if second != nil && len(second.Attributes) != 0 {
		t.Fatalf("a business rejection must not be resent, got %#v", second.Attributes)
	}
}

func TestUnitInstanceRefreshRejectedActionWithReadbackFailureRestoresAction(t *testing.T) {
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "SuspendInstanceRefresh":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"UnsupportedOperation","Message":"mock rejection","RequestId":"req-ess-ir-suspend"}`))
		case "DescribeInstanceRefreshes":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"InvalidParameter","Message":"mock describe failure","RequestId":"req-ess-ir-describe"}`))
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	res := resourceAlicloudEssInstanceRefresh()
	state := instanceRefreshTestState("InProgress", "")
	raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
		"action": cty.StringVal("Suspend"),
	})
	state.RawConfig = raw
	diff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff failed: diff=%v err=%v", diff, err)
	}
	diff.RawConfig = raw
	updated, diags := res.Apply(context.Background(), state, diff, client)
	if !diags.HasError() {
		t.Fatal("a rejection whose readback fails must still be reported as an error")
	}
	if got := updated.Attributes["action"]; got != "" {
		t.Fatalf("a rejection must restore the previous action when readback fails, got action=%q", got)
	}
	updated.RawConfig = raw
	second, err := res.Diff(context.Background(), updated, cfg, nil)
	if err != nil {
		t.Fatalf("re-plan failed: %v", err)
	}
	if second == nil {
		t.Fatal("re-plan of the rejected action must not be empty when readback fails")
	}
	if attr, ok := second.Attributes["action"]; !ok || attr.New != "Suspend" {
		t.Fatalf("re-plan of the same configuration must request the action again, got %#v", second.Attributes)
	}
}

func TestUnitInstanceRefreshLegacyStatusRejectionIsReported(t *testing.T) {
	var cancelCalls int32
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "CancelInstanceRefresh":
			atomic.AddInt32(&cancelCalls, 1)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"UnsupportedOperation","Message":"mock rejection","RequestId":"req-ess-ir-cancel"}`))
		case "DescribeInstanceRefreshes":
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"Successful"}]}}`))
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	res := resourceAlicloudEssInstanceRefresh()
	state := instanceRefreshTestState("Successful", "")
	raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
		"status": cty.StringVal("Cancelled"),
	})
	state.RawConfig = raw
	diff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff failed: diff=%v err=%v", diff, err)
	}
	diff.RawConfig = raw
	_, diags := res.Apply(context.Background(), state, diff, client)
	if !diags.HasError() {
		t.Fatal("a rejected legacy status request must be reported as an error")
	}
	if got := atomic.LoadInt32(&cancelCalls); got != 1 {
		t.Fatalf("expected exactly 1 CancelInstanceRefresh call, got %d", got)
	}
	// A refreshed state still reports Successful, so the legacy terminal mismatch keeps
	// planning a diff and resends the rejected request on the next apply.
	nextDiff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil || nextDiff == nil {
		t.Fatalf("next diff failed: diff=%v err=%v", nextDiff, err)
	}
	nextDiff.RawConfig = raw
	_, nextDiags := res.Apply(context.Background(), state, nextDiff, client)
	if !nextDiags.HasError() {
		t.Fatal("the second rejected legacy status request must also be reported as an error")
	}
	if got := atomic.LoadInt32(&cancelCalls); got != 2 {
		t.Fatalf("expected the legacy rejection to resend on re-plan, got %d CancelInstanceRefresh calls", got)
	}
}

func TestUnitInstanceRefreshActionFailureClassification(t *testing.T) {
	sdkErr := func(status int, code string) error {
		return tea.NewSDKError(map[string]interface{}{
			"statusCode": status,
			"code":       code,
			"message":    "mock",
		})
	}
	cases := []struct {
		name      string
		err       error
		timeout   bool
		rejection bool
	}{
		{"canceled", context.Canceled, false, false},
		{"local_client", fmt.Errorf("unable to initialize the Ess api client: mock"), false, false},
		{"status_rejection", sdkErr(400, "UnsupportedOperation"), false, true},
		{"documented_rejection", sdkErr(400, "IncorrectScalingGroupStatus"), false, true},
		{"parameter", sdkErr(400, "InvalidParameter"), false, false},
		{"auth_setup", sdkErr(403, "UserNotAuthorizeEss"), false, false},
		{"missing_security_token", sdkErr(400, "MissingSecurityToken"), false, false},
		{"transient_conflict", sdkErr(400, "InvalidOperation.Conflict"), false, false},
		{"transient_processing", sdkErr(400, "IDEMPOTENCE_PROCESSING"), false, false},
		{"transient_activity", sdkErr(400, "LastActivity.NotFinished"), false, false},
		{"server_5xx", sdkErr(500, "InternalError"), false, false},
		{"deadline", context.DeadlineExceeded, true, false},
	}
	for _, tc := range cases {
		if got := instanceRefreshIsTimeoutError(tc.err); got != tc.timeout {
			t.Errorf("%s: timeout=%v want %v", tc.name, got, tc.timeout)
		}
		if got := instanceRefreshIsActionRejection(tc.err); got != tc.rejection {
			t.Errorf("%s: rejection=%v want %v", tc.name, got, tc.rejection)
		}
	}
}

func TestUnitInstanceRefreshActionAuthSetupCodeIsPropagated(t *testing.T) {
	var suspendCalls, describeCalls int32
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "SuspendInstanceRefresh":
			atomic.AddInt32(&suspendCalls, 1)
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"Code":"UserNotAuthorizeEss","Message":"mock authorization error","RequestId":"req-ess-ir-suspend"}`))
		case "DescribeInstanceRefreshes":
			atomic.AddInt32(&describeCalls, 1)
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"InProgress"}]}}`))
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	res := resourceAlicloudEssInstanceRefresh()
	state := instanceRefreshTestState("InProgress", "")
	raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
		"status": cty.StringVal("InProgress"),
		"action": cty.StringVal("Suspend"),
	})
	state.RawConfig = raw
	diff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff failed: diff=%v err=%v", diff, err)
	}
	diff.RawConfig = raw
	updated, diags := res.Apply(context.Background(), state, diff, client)
	if !diags.HasError() {
		t.Fatal("a documented authorization error must be reported as an error")
	}
	if got := atomic.LoadInt32(&suspendCalls); got != 1 {
		t.Fatalf("expected exactly 1 SuspendInstanceRefresh call, got %d", got)
	}
	if got := atomic.LoadInt32(&describeCalls); got != 0 {
		t.Fatalf("authorization errors must not be reconciled away by a status readback, got %d Describe calls", got)
	}
	if got := updated.Attributes["action"]; got != "" {
		t.Fatalf("authorization failure must restore the previous action, got action=%q", got)
	}
	updated.RawConfig = raw
	retryDiff, err := res.Diff(context.Background(), updated, cfg, nil)
	if err != nil {
		t.Fatalf("re-plan failed: %v", err)
	}
	if attr, ok := retryDiff.Attributes["action"]; !ok || attr.New != "Suspend" {
		t.Fatalf("re-plan of the same configuration must request the action again, got %#v", retryDiff.Attributes)
	}
}

func TestUnitInstanceRefreshTransientConflictIsRetried(t *testing.T) {
	var suspendCalls int32
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "SuspendInstanceRefresh":
			if atomic.AddInt32(&suspendCalls, 1) == 1 {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"Code":"InvalidOperation.Conflict","Message":"please retry later","RequestId":"req-ess-ir-suspend"}`))
				return
			}
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-suspend"}`))
		case "DescribeInstanceRefreshes":
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"Paused"}]}}`))
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	res := resourceAlicloudEssInstanceRefresh()
	state := instanceRefreshTestState("InProgress", "")
	raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
		"action": cty.StringVal("Suspend"),
	})
	state.RawConfig = raw
	diff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff failed: diff=%v err=%v", diff, err)
	}
	diff.RawConfig = raw
	updated, diags := res.Apply(context.Background(), state, diff, client)
	if diags.HasError() {
		t.Fatalf("a transient conflict response must be retried within the update budget: %v", diags)
	}
	if got := atomic.LoadInt32(&suspendCalls); got != 2 {
		t.Fatalf("expected the transient conflict to be retried once, got %d SuspendInstanceRefresh calls", got)
	}
	if got := updated.Attributes["status"]; got != "Paused" {
		t.Fatalf("expected the retried action to converge to Paused, got status=%q", got)
	}
}

func TestUnitInstanceRefreshTransientConflictExhaustionRestoresAction(t *testing.T) {
	var suspendCalls int32
	client := essLifecycleHookUnitTestClient(t, 1, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "SuspendInstanceRefresh":
			atomic.AddInt32(&suspendCalls, 1)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"InvalidOperation.Conflict","Message":"please retry later","RequestId":"req-ess-ir-suspend"}`))
		case "DescribeInstanceRefreshes":
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"InProgress"}]}}`))
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	res := resourceAlicloudEssInstanceRefresh()
	state := instanceRefreshTestState("InProgress", "")
	raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
		"status": cty.StringVal("InProgress"),
		"action": cty.StringVal("Suspend"),
	})
	state.RawConfig = raw
	diff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff failed: diff=%v err=%v", diff, err)
	}
	diff.RawConfig = raw
	updated, diags := res.Apply(context.Background(), state, diff, client)
	if !diags.HasError() {
		t.Fatal("a persistent transient conflict must fail after the retry timeout")
	}
	if got := atomic.LoadInt32(&suspendCalls); got < 1 {
		t.Fatalf("expected at least 1 SuspendInstanceRefresh call, got %d", got)
	}
	if updated == nil {
		t.Fatal("expected the partial state returned by the failed apply")
	}
	if got := updated.Attributes["action"]; got != "" {
		t.Fatalf("an exhausted transient conflict must restore the previous action, got action=%q", got)
	}
	updated.RawConfig = raw
	retryDiff, err := res.Diff(context.Background(), updated, cfg, nil)
	if err != nil {
		t.Fatalf("re-plan failed: %v", err)
	}
	if attr, ok := retryDiff.Attributes["action"]; !ok || attr.New != "Suspend" {
		t.Fatalf("re-plan of the same configuration must request the action again, got %#v", retryDiff.Attributes)
	}
}

func TestUnitInstanceRefreshHttp200BusinessRejectionIsConsumedWithError(t *testing.T) {
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "SuspendInstanceRefresh":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"Code":"UnsupportedOperation","Message":"mock business rejection","RequestId":"req-ess-ir-suspend"}`))
		case "DescribeInstanceRefreshes":
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"InProgress"}]}}`))
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	res := resourceAlicloudEssInstanceRefresh()
	state := instanceRefreshTestState("InProgress", "")
	raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
		"action": cty.StringVal("Suspend"),
	})
	state.RawConfig = raw
	diff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff failed: diff=%v err=%v", diff, err)
	}
	diff.RawConfig = raw
	updated, diags := res.Apply(context.Background(), state, diff, client)
	if !diags.HasError() {
		t.Fatal("a 2xx body business rejection must be reported as an error")
	}
	if got := updated.Attributes["action"]; got != "Suspend" {
		t.Fatalf("a 2xx body business rejection must consume the command, got action=%q", got)
	}
	updated.RawConfig = raw
	second, err := res.Diff(context.Background(), updated, cfg, nil)
	if err != nil {
		t.Fatalf("re-plan failed: %v", err)
	}
	if second != nil && len(second.Attributes) != 0 {
		t.Fatalf("a 2xx body business rejection must not be resent, got %#v", second.Attributes)
	}
}

func TestUnitInstanceRefreshDescribeSelectsMatchingTask(t *testing.T) {
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		if action := r.Form.Get("Action"); action != "DescribeInstanceRefreshes" {
			t.Errorf("unexpected Action %q", action)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"other-task","Status":"Failed"},{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"Successful"}]}}`))
	})
	service := EssService{client}
	object, err := service.DescribeEssInstanceRefresh("sg-unit-test:ir-unit-test")
	if err != nil {
		t.Fatalf("describe failed: %v", err)
	}
	if got := object["Status"]; got != "Successful" {
		t.Fatalf("expected the matching task, got status=%v", got)
	}
}

func TestUnitInstanceRefreshRejectedActionOnAlreadyTerminalTaskIsRestored(t *testing.T) {
	var suspendCalls int32
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "SuspendInstanceRefresh":
			atomic.AddInt32(&suspendCalls, 1)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"UnsupportedOperation","Message":"mock rejection","RequestId":"req-ess-ir-suspend"}`))
		case "DescribeInstanceRefreshes":
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"Successful"}]}}`))
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	res := resourceAlicloudEssInstanceRefresh()
	state := instanceRefreshTestState("Successful", "")
	raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
		"status": cty.StringVal("Successful"),
		"action": cty.StringVal("Suspend"),
	})
	state.RawConfig = raw
	diff, err := res.Diff(context.Background(), state, cfg, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff failed: diff=%v err=%v", diff, err)
	}
	diff.RawConfig = raw
	updated, diags := res.Apply(context.Background(), state, diff, client)
	if !diags.HasError() {
		t.Fatal("a rejected action on an already terminal task must be reported as an error")
	}
	if got := atomic.LoadInt32(&suspendCalls); got != 1 {
		t.Fatalf("expected exactly 1 SuspendInstanceRefresh call, got %d", got)
	}
	if updated == nil {
		t.Fatal("expected the partial state returned by the failed apply")
	}
	if got := updated.Attributes["action"]; got != "" {
		t.Fatalf("a rejected action on an already terminal task must restore the previous action, got action=%q", got)
	}
	updated.RawConfig = raw
	retryDiff, err := res.Diff(context.Background(), updated, cfg, nil)
	if err != nil {
		t.Fatalf("re-plan failed: %v", err)
	}
	if retryDiff == nil {
		t.Fatal("re-plan of the rejected action on an already terminal task must not be empty")
	}
	if attr, ok := retryDiff.Attributes["action"]; !ok || attr.New != "Suspend" {
		t.Fatalf("re-plan of the same configuration must request the action again, got %#v", retryDiff.Attributes)
	}
	retryDiff.RawConfig = raw
	_, retryDiags := res.Apply(context.Background(), state, retryDiff, client)
	if !retryDiags.HasError() {
		t.Fatal("re-applying the same configuration must retry the rejected action and report the rejection")
	}
	if got := atomic.LoadInt32(&suspendCalls); got != 2 {
		t.Fatalf("expected the rejected action to be sent again on re-apply, got %d SuspendInstanceRefresh calls", got)
	}
}

func TestUnitInstanceRefreshInvalidResourceIdReturnsError(t *testing.T) {
	for _, badId := range []string{"ir-abc123456", "sg-unit-test:ir-unit-test:extra", "sg-unit-test:", ":ir-unit-test"} {
		t.Run(badId, func(t *testing.T) {
			var calls int32
			client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&calls, 1)
				t.Errorf("no HTTP request may be sent for invalid resource ID %q, got request", badId)
				w.WriteHeader(http.StatusBadRequest)
			})
			service := EssService{client}
			if _, err := service.DescribeEssInstanceRefresh(badId); err == nil {
				t.Fatalf("DescribeEssInstanceRefresh(%q) must return a readable error", badId)
			}
			if _, err := service.DescribeInstanceRefreshWithContext(context.Background(), badId); err == nil {
				t.Fatalf("DescribeInstanceRefreshWithContext(%q) must return a readable error", badId)
			}
			res := resourceAlicloudEssInstanceRefresh()
			state := instanceRefreshTestState("InProgress", "")
			state.ID = badId
			state.Attributes["id"] = badId
			raw, cfg := instanceRefreshTestConfig(t, map[string]cty.Value{
				"action": cty.StringVal("Suspend"),
			})
			state.RawConfig = raw
			diff, err := res.Diff(context.Background(), state, cfg, nil)
			if err != nil || diff == nil {
				t.Fatalf("diff failed: diff=%v err=%v", diff, err)
			}
			diff.RawConfig = raw
			_, diags := res.Apply(context.Background(), state, diff, client)
			if !diags.HasError() {
				t.Fatalf("update with invalid resource ID %q must fail", badId)
			}
			if got := atomic.LoadInt32(&calls); got != 0 {
				t.Fatalf("invalid resource ID %q must be rejected before any HTTP request, got %d", badId, got)
			}
		})
	}
}

func TestUnitInstanceRefreshNotFoundErrorClassification(t *testing.T) {
	providerNotFound := errs.WrapErrorf(errs.NotFoundErr("InstanceRefreshTasks", "sg-unit-test:ir-unit-test"), errs.NotFoundMsg, errs.ProviderERROR)
	if !instanceRefreshIsNotFoundError(providerNotFound) {
		t.Fatal("provider ResourceNotfound must be classified as not found")
	}
	typed404 := errs.WrapErrorf(&tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("NotFound"), Message: tea.String("NotFound")}, errs.DefaultErrorMsg, "sg-unit-test:ir-unit-test", "DescribeInstanceRefreshes", errs.AlibabaCloudSdkGoERROR)
	if !instanceRefreshIsNotFoundError(typed404) {
		t.Fatal("typed HTTP 404 must be classified as not found")
	}
	responseCode404 := errs.WrapErrorf(&tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("404"), Message: tea.String("")}, errs.DefaultErrorMsg, "sg-unit-test:ir-unit-test", "DescribeInstanceRefreshes", errs.AlibabaCloudSdkGoERROR)
	if !instanceRefreshIsNotFoundError(responseCode404) {
		t.Fatal("2xx response with Code 404 must be classified as not found")
	}
	for _, tc := range []struct {
		name string
		err  error
	}{
		{"forbidden_code_403", errs.WrapErrorf(&tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("Forbidden.InstanceNotFound"), Message: tea.String("Forbidden.InstanceNotFound")}, errs.DefaultErrorMsg, "sg-unit-test:ir-unit-test", "DescribeInstanceRefreshes", errs.AlibabaCloudSdkGoERROR)},
		{"message_substring", &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InvalidParameter"), Message: tea.String("resource NotFound in a nested field")}},
		{"plain_error", errors.New("NotFound")},
	} {
		if instanceRefreshIsNotFoundError(tc.err) {
			t.Fatalf("%s must not be classified as not found", tc.name)
		}
	}
}

func TestUnitInstanceRefreshNonNotFoundErrorsStayErrors(t *testing.T) {
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"Code":"Forbidden.InstanceNotFound","Message":"Forbidden.InstanceNotFound","RequestId":"req-ess-ir-forbidden"}`))
	})
	service := EssService{client}
	target, pending, converged, failed, ok := instanceRefreshWaitStates("Suspend")
	if !ok {
		t.Fatal("suspend wait states missing")
	}
	err := waitInstanceRefreshStatus(context.Background(), service, "sg-unit-test:ir-unit-test", target, pending, converged, failed, 5*time.Second)
	if !errors.Is(err, errInstanceRefreshWaitRead) {
		t.Fatalf("expected a read error for a non-404 forbidden response, got %v", err)
	}
	if errors.Is(err, errInstanceRefreshWaitNotFound) {
		t.Fatalf("a forbidden response must not be treated as not found: %v", err)
	}
	res := resourceAlicloudEssInstanceRefresh()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"scaling_group_id": "sg-unit-test"})
	d.SetId("sg-unit-test:ir-unit-test")
	if diags := res.ReadContext(context.Background(), d, client); !diags.HasError() {
		t.Fatal("Read must surface a non-404 forbidden response instead of clearing state")
	}
	if got := d.Id(); got != "sg-unit-test:ir-unit-test" {
		t.Fatalf("Read must keep the resource ID on a non-absence error, got %q", got)
	}
}

func TestUnitInstanceRefreshDescribeRejectsNonArrayTasks(t *testing.T) {
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"Successful"}}}`))
	})
	service := EssService{client}
	if _, err := service.DescribeEssInstanceRefresh("sg-unit-test:ir-unit-test"); err == nil {
		t.Fatal("DescribeEssInstanceRefresh must reject a non-array InstanceRefreshTask value")
	} else if instanceRefreshIsNotFoundError(err) {
		t.Fatalf("DescribeEssInstanceRefresh must not classify a malformed task value as not found: %v", err)
	}
	if _, err := service.DescribeInstanceRefreshWithContext(context.Background(), "sg-unit-test:ir-unit-test"); err == nil {
		t.Fatal("DescribeInstanceRefreshWithContext must reject a non-array InstanceRefreshTask value")
	} else if instanceRefreshIsNotFoundError(err) {
		t.Fatalf("DescribeInstanceRefreshWithContext must not classify a malformed task value as not found: %v", err)
	}
	res := resourceAlicloudEssInstanceRefresh()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"scaling_group_id": "sg-unit-test"})
	d.SetId("sg-unit-test:ir-unit-test")
	if diags := res.ReadContext(context.Background(), d, client); !diags.HasError() {
		t.Fatal("Read must fail on a non-array InstanceRefreshTask value instead of clearing state")
	}
	if got := d.Id(); got != "sg-unit-test:ir-unit-test" {
		t.Fatalf("Read must keep the resource ID on a malformed response, got %q", got)
	}
}

func TestUnitInstanceRefreshDescribeUsesPositiveIdentityMatch(t *testing.T) {
	cases := []struct {
		name        string
		tasks       string
		wantStatus  string
		wantErr     bool
		wantMissing bool
	}{
		{
			name:       "unidentified_entry_before_target",
			tasks:      `[{"Status":"Successful"},{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"InProgress"}]`,
			wantStatus: "InProgress",
		},
		{
			name:       "empty_task_id_before_target",
			tasks:      `[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"","Status":"Successful"},{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"InProgress"}]`,
			wantStatus: "InProgress",
		},
		{
			name:       "non_string_task_id_before_target",
			tasks:      `[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":123,"Status":"Successful"},{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"InProgress"}]`,
			wantStatus: "InProgress",
		},
		{
			name:    "only_unidentified_entry_is_read_error",
			tasks:   `[{"Status":"Successful"}]`,
			wantErr: true,
		},
		{
			name:    "matching_task_without_group_is_unverifiable",
			tasks:   `[{"InstanceRefreshTaskId":"ir-unit-test","Status":"Successful"}]`,
			wantErr: true,
		},
		{
			name:    "other_group_entry_plus_unverifiable_is_read_error",
			tasks:   `[{"ScalingGroupId":"sg-other","InstanceRefreshTaskId":"ir-unit-test","Status":"Successful"},{"Status":"Successful"}]`,
			wantErr: true,
		},
		{
			name:        "verified_non_matching_task_is_not_found",
			tasks:       `[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-other","Status":"Successful"}]`,
			wantMissing: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("cannot parse the provider request: %s", err)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","InstanceRefreshTasks":{"InstanceRefreshTask":` + tc.tasks + `}}`))
			})
			service := EssService{client}
			object, err := service.DescribeEssInstanceRefresh("sg-unit-test:ir-unit-test")
			objectCtx, errCtx := service.DescribeInstanceRefreshWithContext(context.Background(), "sg-unit-test:ir-unit-test")
			for _, result := range []struct {
				name   string
				object map[string]interface{}
				err    error
			}{
				{"DescribeEssInstanceRefresh", object, err},
				{"DescribeInstanceRefreshWithContext", objectCtx, errCtx},
			} {
				if tc.wantErr {
					if result.err == nil {
						t.Fatalf("%s expected a read error, got object=%v", result.name, result.object)
					}
					if instanceRefreshIsNotFoundError(result.err) {
						t.Fatalf("%s must return a read error rather than not found for unverifiable tasks: %v", result.name, result.err)
					}
					continue
				}
				if tc.wantMissing {
					if result.err == nil || !instanceRefreshIsNotFoundError(result.err) {
						t.Fatalf("%s expected a not-found result, got object=%v err=%v", result.name, result.object, result.err)
					}
					continue
				}
				if result.err != nil {
					t.Fatalf("%s describe failed: %v", result.name, result.err)
				}
				if got := result.object["Status"]; got != tc.wantStatus {
					t.Fatalf("%s expected the verified target status %q, got %v", result.name, tc.wantStatus, got)
				}
			}
		})
	}
}

func TestUnitInstanceRefreshDescribePaginatesUntilTargetFound(t *testing.T) {
	var nextTokenSeen int32
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		if action := r.Form.Get("Action"); action != "DescribeInstanceRefreshes" {
			t.Errorf("unexpected Action %q", action)
		}
		if got := r.Form.Get("MaxResults"); got != "50" {
			t.Errorf("expected MaxResults=50, got %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("NextToken") {
		case "":
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","TotalCount":2,"NextToken":"page-2","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-other","Status":"Successful"}]}}`))
		case "page-2":
			atomic.AddInt32(&nextTokenSeen, 1)
			_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","TotalCount":2,"InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-unit-test","Status":"InProgress"}]}}`))
		default:
			t.Errorf("unexpected NextToken %q", r.Form.Get("NextToken"))
		}
	})
	service := EssService{client}
	object, err := service.DescribeEssInstanceRefresh("sg-unit-test:ir-unit-test")
	if err != nil {
		t.Fatalf("DescribeEssInstanceRefresh must follow NextToken to find the target: %v", err)
	}
	if got := object["Status"]; got != "InProgress" {
		t.Fatalf("expected target task from the second page, got status=%v", got)
	}
	objectCtx, err := service.DescribeInstanceRefreshWithContext(context.Background(), "sg-unit-test:ir-unit-test")
	if err != nil {
		t.Fatalf("DescribeInstanceRefreshWithContext must follow NextToken to find the target: %v", err)
	}
	if got := objectCtx["Status"]; got != "InProgress" {
		t.Fatalf("expected target task from the second page, got status=%v", got)
	}
	if got := atomic.LoadInt32(&nextTokenSeen); got != 2 {
		t.Fatalf("expected both Describe paths to read the second page, got %d", got)
	}
}

func TestUnitInstanceRefreshDescribeIncompletePaginationIsReadError(t *testing.T) {
	cases := []struct {
		name    string
		handler func(t *testing.T, w http.ResponseWriter, r *http.Request)
	}{
		{
			name: "total_count_exceeds_single_page_without_token",
			handler: func(t *testing.T, w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","TotalCount":25,"InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-other","Status":"Successful"}]}}`))
			},
		},
		{
			name: "next_token_page_missing_remaining_total",
			handler: func(t *testing.T, w http.ResponseWriter, r *http.Request) {
				if r.Form.Get("NextToken") == "" {
					_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","TotalCount":25,"NextToken":"page-2","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-other","Status":"Successful"}]}}`))
					return
				}
				if r.Form.Get("NextToken") != "page-2" {
					t.Errorf("unexpected NextToken %q", r.Form.Get("NextToken"))
				}
				_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","TotalCount":25,"InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-other-2","Status":"Successful"}]}}`))
			},
		},
		{
			name: "repeated_next_token_is_bounded_error",
			handler: func(t *testing.T, w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","TotalCount":25,"NextToken":"loop","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-other","Status":"Successful"}]}}`))
			},
		},
		{
			name: "total_count_changes_across_pages",
			handler: func(t *testing.T, w http.ResponseWriter, r *http.Request) {
				if r.Form.Get("NextToken") == "" {
					_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","TotalCount":3,"NextToken":"page-2","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-other","Status":"Successful"}]}}`))
					return
				}
				_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","TotalCount":5,"InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-other-2","Status":"Successful"}]}}`))
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int32
			client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("cannot parse the provider request: %s", err)
				}
				atomic.AddInt32(&calls, 1)
				w.Header().Set("Content-Type", "application/json")
				tc.handler(t, w, r)
			})
			service := EssService{client}
			objectLegacy, errLegacy := service.DescribeEssInstanceRefresh("sg-unit-test:ir-unit-test")
			objectContext, errContext := service.DescribeInstanceRefreshWithContext(context.Background(), "sg-unit-test:ir-unit-test")
			for _, result := range []struct {
				name   string
				object map[string]interface{}
				err    error
			}{
				{"DescribeEssInstanceRefresh", objectLegacy, errLegacy},
				{"DescribeInstanceRefreshWithContext", objectContext, errContext},
			} {
				if result.err == nil {
					t.Fatalf("%s must not treat incomplete pagination as absence, got object=%v", result.name, result.object)
				}
				if instanceRefreshIsNotFoundError(result.err) {
					t.Fatalf("%s must return a read error instead of not found, got %v", result.name, result.err)
				}
			}
			if got := atomic.LoadInt32(&calls); got > 4 {
				t.Fatalf("pagination reading must be bounded for %s, got %d requests", tc.name, got)
			}
			res := resourceAlicloudEssInstanceRefresh()
			d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"scaling_group_id": "sg-unit-test"})
			d.SetId("sg-unit-test:ir-unit-test")
			if diags := res.ReadContext(context.Background(), d, client); !diags.HasError() {
				t.Fatalf("%s: Read must surface incomplete pagination instead of clearing state", tc.name)
			}
			if got := d.Id(); got != "sg-unit-test:ir-unit-test" {
				t.Fatalf("%s: Read must keep the resource ID on incomplete pagination, got %q", tc.name, got)
			}
		})
	}
}

func TestUnitInstanceRefreshDescribePaginationStopsAtPageBound(t *testing.T) {
	var calls int32
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		if action := r.Form.Get("Action"); action != "DescribeInstanceRefreshes" {
			t.Errorf("unexpected Action %q", action)
		}
		n := atomic.AddInt32(&calls, 1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"RequestId": "req-ess-ir-describe",
			"NextToken": fmt.Sprintf("page-%d", n),
			"InstanceRefreshTasks": map[string]interface{}{
				"InstanceRefreshTask": []interface{}{map[string]interface{}{
					"ScalingGroupId":        "sg-unit-test",
					"InstanceRefreshTaskId": "ir-other",
					"Status":                "Successful",
				}},
			},
		})
	})
	service := EssService{client}

	if _, err := service.DescribeEssInstanceRefresh("sg-unit-test:ir-unit-test"); err == nil {
		t.Fatal("DescribeEssInstanceRefresh must fail when a server keeps returning a fresh NextToken")
	} else if instanceRefreshIsNotFoundError(err) {
		t.Fatalf("pagination bound must surface as a read error, got %v", err)
	} else if !strings.Contains(err.Error(), "pagination bound") {
		t.Fatalf("expected the pagination bound diagnostic, got %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != instanceRefreshDescribeMaxPages {
		t.Fatalf("DescribeEssInstanceRefresh must stop at %d pages, got %d requests", instanceRefreshDescribeMaxPages, got)
	}

	atomic.StoreInt32(&calls, 0)
	if _, err := service.DescribeInstanceRefreshWithContext(context.Background(), "sg-unit-test:ir-unit-test"); err == nil {
		t.Fatal("DescribeInstanceRefreshWithContext must fail when a server keeps returning a fresh NextToken")
	} else if instanceRefreshIsNotFoundError(err) {
		t.Fatalf("pagination bound must surface as a read error, got %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != instanceRefreshDescribeMaxPages {
		t.Fatalf("DescribeInstanceRefreshWithContext must stop at %d pages, got %d requests", instanceRefreshDescribeMaxPages, got)
	}

	atomic.StoreInt32(&calls, 0)
	res := resourceAlicloudEssInstanceRefresh()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"scaling_group_id": "sg-unit-test"})
	d.SetId("sg-unit-test:ir-unit-test")
	if diags := res.ReadContext(context.Background(), d, client); !diags.HasError() {
		t.Fatal("Read must surface the pagination bound instead of hanging or clearing state")
	}
	if got := atomic.LoadInt32(&calls); got != instanceRefreshDescribeMaxPages {
		t.Fatalf("Read must stop at %d pages, got %d requests", instanceRefreshDescribeMaxPages, got)
	}
	if got := d.Id(); got != "sg-unit-test:ir-unit-test" {
		t.Fatalf("Read must keep the resource ID on the pagination bound, got %q", got)
	}
}

func TestUnitInstanceRefreshDescribeStopsWhenReceivedReachesTotalCount(t *testing.T) {
	var calls int32
	client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
		}
		if action := r.Form.Get("Action"); action != "DescribeInstanceRefreshes" {
			t.Errorf("unexpected Action %q", action)
		}
		if got := atomic.AddInt32(&calls, 1); got > 1 {
			t.Errorf("pagination must stop once received reaches TotalCount, got extra request %d", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","TotalCount":1,"NextToken":"page-2","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-other","Status":"Successful"}]}}`))
	})
	service := EssService{client}

	if _, err := service.DescribeEssInstanceRefresh("sg-unit-test:ir-unit-test"); err == nil || !instanceRefreshIsNotFoundError(err) {
		t.Fatalf("expected verified absence after receiving TotalCount tasks, got %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("DescribeEssInstanceRefresh must stop after one page, got %d requests", got)
	}

	atomic.StoreInt32(&calls, 0)
	if _, err := service.DescribeInstanceRefreshWithContext(context.Background(), "sg-unit-test:ir-unit-test"); err == nil || !instanceRefreshIsNotFoundError(err) {
		t.Fatalf("expected verified absence after receiving TotalCount tasks, got %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("DescribeInstanceRefreshWithContext must stop after one page, got %d requests", got)
	}

	atomic.StoreInt32(&calls, 0)
	res := resourceAlicloudEssInstanceRefresh()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"scaling_group_id": "sg-unit-test"})
	d.SetId("sg-unit-test:ir-unit-test")
	if diags := res.ReadContext(context.Background(), d, client); diags.HasError() {
		t.Fatalf("verified absence must clear state without error: %v", diags)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("Read must stop after one page, got %d requests", got)
	}
	if got := d.Id(); got != "" {
		t.Fatalf("Read must clear the resource ID on verified absence, got %q", got)
	}
}

func TestUnitInstanceRefreshDescribeStopsPaginationOnContextCancel(t *testing.T) {
	for _, viaContext := range []bool{true, false} {
		name := "context_describe"
		if !viaContext {
			name = "resource_read"
		}
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var calls int32
			client := essLifecycleHookUnitTestClient(t, 0, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("cannot parse the provider request: %s", err)
				}
				if action := r.Form.Get("Action"); action != "DescribeInstanceRefreshes" {
					t.Errorf("unexpected Action %q", action)
				}
				atomic.AddInt32(&calls, 1)
				cancel()
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"RequestId":"req-ess-ir-describe","NextToken":"page-2","InstanceRefreshTasks":{"InstanceRefreshTask":[{"ScalingGroupId":"sg-unit-test","InstanceRefreshTaskId":"ir-other","Status":"Successful"}]}}`))
			})
			service := EssService{client}
			if viaContext {
				if _, err := service.DescribeInstanceRefreshWithContext(ctx, "sg-unit-test:ir-unit-test"); err == nil {
					t.Fatal("a cancelled context must stop pagination with an error")
				}
				if got := atomic.LoadInt32(&calls); got != 1 {
					t.Fatalf("cancellation must prevent the next page request, got %d requests", got)
				}
				return
			}
			res := resourceAlicloudEssInstanceRefresh()
			d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"scaling_group_id": "sg-unit-test"})
			d.SetId("sg-unit-test:ir-unit-test")
			if diags := res.ReadContext(ctx, d, client); !diags.HasError() {
				t.Fatal("a cancelled Read context must stop pagination with an error")
			}
			if got := atomic.LoadInt32(&calls); got != 1 {
				t.Fatalf("cancellation must prevent the next page request, got %d requests", got)
			}
			if got := d.Id(); got != "sg-unit-test:ir-unit-test" {
				t.Fatalf("cancelled Read must keep the resource ID, got %q", got)
			}
		})
	}
}
