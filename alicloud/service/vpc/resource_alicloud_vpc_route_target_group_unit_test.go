package vpc

// Direct lifecycle access is required for exact transient-error and late-response regressions that public acceptance fixtures cannot express deterministically.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	sdkconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestUnitAliCloudVpcRouteTargetGroupProductionRetryPolicies(t *testing.T) {
	for _, tc := range []struct {
		name      string
		operation string
		code      string
	}{
		{name: "create ipv6 address", operation: "create", code: "IncorrectStatus.Ipv6Address"},
		{name: "update ipv6 address", operation: "update", code: "IncorrectStatus.Ipv6Address"},
		{name: "update route entry", operation: "update", code: "IncorrectStatus.RouteEntry"},
		{name: "update route target group", operation: "update", code: "IncorrectStatus.RouteTargetGroup"},
		{name: "delete route target group", operation: "delete", code: "IncorrectStatus.RouteTargetGroup"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expectedAction := "CreateRouteTargetGroup"
			if tc.operation == "update" {
				expectedAction = "UpdateRouteTargetGroup"
			} else if tc.operation == "delete" {
				expectedAction = "DeleteRouteTargetGroup"
			}
			calls := 0
			client := newVpcRouteTargetGroupTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				if action := r.Form.Get("Action"); action != expectedAction {
					t.Errorf("got action %s, want %s", action, expectedAction)
				}
				calls++
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				code := tc.code
				if calls > 1 {
					code = "InvalidParameter"
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": code, "Message": "fixture error"})
			})
			d := schema.TestResourceDataRaw(t, ResourceAliCloudVpcRouteTargetGroup().Schema, map[string]interface{}{
				"config_mode":             "Active-Standby",
				"vpc_id":                  "vpc-a",
				"ip_version":              "DualStack",
				"route_target_group_name": "after",
				"route_target_member_list": []interface{}{
					map[string]interface{}{"member_id": "gwlbep-a", "member_type": "GatewayLoadBalancerEndpoint", "weight": 100},
					map[string]interface{}{"member_id": "gwlbep-b", "member_type": "GatewayLoadBalancerEndpoint", "weight": 0},
				},
			})
			var err error
			switch tc.operation {
			case "create":
				err = resourceAliCloudVpcRouteTargetGroupCreate(d, client)
			case "update":
				d.SetId("rtg-a")
				err = resourceAliCloudVpcRouteTargetGroupUpdate(d, client)
			case "delete":
				d.SetId("rtg-a")
				err = resourceAliCloudVpcRouteTargetGroupDelete(d, client)
			}
			if err == nil {
				t.Fatal("terminal fixture error was not returned")
			}
			if calls != 2 {
				t.Fatalf("got %d %s calls, want one transient response and one terminal response", calls, expectedAction)
			}
		})
	}
}

func TestUnitAliCloudVpcRouteTargetGroupCompletedAttemptsKeepDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	calls := 0
	_, err := vpcRouteTargetGroupRetryWithLateResponseGrace(ctx, 20*time.Millisecond, 200*time.Millisecond, helper.DefaultWritePolicy(), func(context.Context) (map[string]interface{}, error) {
		calls++
		return nil, &tea.SDKError{StatusCode: tea.Int(503), Code: tea.String("ServiceUnavailable"), Message: tea.String("temporary infrastructure failure")}
	})
	if err == nil {
		t.Fatal("deadline error was not returned")
	}
	if calls != 1 {
		t.Fatalf("got %d calls after every original attempt completed; no additional write is allowed", calls)
	}
}

func TestUnitAliCloudVpcRouteTargetGroupDeadlineBeforeFirstCall(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	calls := 0
	_, err := vpcRouteTargetGroupRetryWithLateResponseGrace(ctx, 20*time.Millisecond, 200*time.Millisecond, helper.DefaultWritePolicy(), func(context.Context) (map[string]interface{}, error) {
		calls++
		return map[string]interface{}{"RouteTargetGroupId": "rtg-unexpected"}, nil
	})
	if err == nil {
		t.Fatal("pre-expired context did not return an error")
	}
	if calls != 0 {
		t.Fatalf("pre-expired context issued %d writes", calls)
	}
}

func TestUnitAliCloudVpcRouteTargetGroupCompletedLateSuccessIsJoined(t *testing.T) {
	originalExecutor := vpcRouteTargetGroupRetryExecutor
	defer func() { vpcRouteTargetGroupRetryExecutor = originalExecutor }()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	callEntered := make(chan struct{})
	callReturned := make(chan struct{})
	calls := 0
	vpcRouteTargetGroupRetryExecutor = func(callCtx context.Context, _ time.Duration, _ helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
		var response map[string]interface{}
		var callErr error
		go func() {
			response, callErr = call()
			close(callReturned)
		}()
		<-callEntered
		<-callCtx.Done()
		<-callReturned
		if callErr != nil {
			return nil, callErr
		}
		return response, callCtx.Err()
	}
	response, err := vpcRouteTargetGroupRetryWithLateResponseGrace(ctx, 20*time.Millisecond, 200*time.Millisecond, helper.DefaultWritePolicy(), func(context.Context) (map[string]interface{}, error) {
		calls++
		close(callEntered)
		time.Sleep(30 * time.Millisecond)
		return map[string]interface{}{"RouteTargetGroupId": "rtg-completed-late"}, nil
	})
	if err != nil {
		t.Fatalf("completed late success was dropped: %v", err)
	}
	if calls != 1 || response["RouteTargetGroupId"] != "rtg-completed-late" {
		t.Fatalf("got calls=%d response=%v, want the completed original success", calls, response)
	}
}

func TestUnitAliCloudVpcRouteTargetGroupLateCreateResponse(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	calls := 0
	response, err := vpcRouteTargetGroupRetryWithLateResponseGrace(ctx, 20*time.Millisecond, 200*time.Millisecond, helper.DefaultWritePolicy(), func(context.Context) (map[string]interface{}, error) {
		calls++
		time.Sleep(50 * time.Millisecond)
		return map[string]interface{}{"RouteTargetGroupId": "rtg-late-success"}, nil
	})
	if err != nil {
		t.Fatalf("late create success was dropped: %v", err)
	}
	if calls != 1 || response["RouteTargetGroupId"] != "rtg-late-success" {
		t.Fatalf("got calls=%d response=%v, want only the original late created ID", calls, response)
	}
}

func TestUnitAliCloudVpcRouteTargetGroupLateUpdateResponse(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	calls := 0
	response, err := vpcRouteTargetGroupRetryWithLateResponseGrace(ctx, 20*time.Millisecond, 200*time.Millisecond, helper.DefaultWritePolicy(), func(context.Context) (map[string]interface{}, error) {
		calls++
		time.Sleep(50 * time.Millisecond)
		return map[string]interface{}{"Success": true}, nil
	})
	if err != nil {
		t.Fatalf("late update success was dropped: %v", err)
	}
	if calls != 1 || response["Success"] != true {
		t.Fatalf("got calls=%d response=%v, want only the original late update success", calls, response)
	}
}

func TestUnitAliCloudVpcRouteTargetGroupLateCreateHTTPResponseAfterDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	var actions []string
	client := newVpcRouteTargetGroupTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		action := r.Form.Get("Action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "CreateRouteTargetGroup":
			time.Sleep(50 * time.Millisecond)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RouteTargetGroupId": "rtg-late-http"})
		case "GetRouteTargetGroup":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RouteTargetGroupId": "rtg-late-http", "ConfigMode": "Active-Standby", "CreateTime": "fixture-time",
				"IpVersion": "DualStack", "ResourceGroupId": "rg-a", "RouteTargetGroupDescription": "after",
				"RouteTargetGroupName": "after", "Status": "Available", "VpcId": "vpc-a", "RouteTargetMemberList": []interface{}{
					map[string]interface{}{"MemberId": "gwlbep-a", "MemberType": "GatewayLoadBalancerEndpoint", "Weight": 100},
					map[string]interface{}{"MemberId": "gwlbep-b", "MemberType": "GatewayLoadBalancerEndpoint", "Weight": 0},
				},
			})
		case "ListTagResources":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"TagResources": map[string]interface{}{"TagResource": []interface{}{}}})
		default:
			t.Errorf("unexpected action %s", action)
		}
	})
	d := testVpcRouteTargetGroupResourceData(t)
	d.MarkNewResource()
	if err := resourceAliCloudVpcRouteTargetGroupCreateWithContext(ctx, d, client); err != nil {
		t.Fatalf("late Create did not converge after the deadline: %v", err)
	}
	if d.Id() != "rtg-late-http" {
		t.Fatalf("late created ID was not preserved: %q", d.Id())
	}
	assertVpcRouteTargetGroupLateActions(t, actions, "CreateRouteTargetGroup")
}

func TestUnitAliCloudVpcRouteTargetGroupReturnedStatePersistsLateCreatedID(t *testing.T) {
	var actions []string
	client := newVpcRouteTargetGroupTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		action := r.Form.Get("Action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "CreateRouteTargetGroup":
			time.Sleep(50 * time.Millisecond)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RouteTargetGroupId": "rtg-late-http"})
		case "GetRouteTargetGroup":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RouteTargetGroupId": "rtg-late-http", "ConfigMode": "Active-Standby", "CreateTime": "fixture-time",
				"IpVersion": "DualStack", "ResourceGroupId": "rg-a", "RouteTargetGroupDescription": "after",
				"RouteTargetGroupName": "after", "Status": "Available", "VpcId": "vpc-a", "RouteTargetMemberList": []interface{}{
					map[string]interface{}{"MemberId": "gwlbep-a", "MemberType": "GatewayLoadBalancerEndpoint", "Weight": 100},
					map[string]interface{}{"MemberId": "gwlbep-b", "MemberType": "GatewayLoadBalancerEndpoint", "Weight": 0},
				},
			})
		case "ListTagResources":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"TagResources": map[string]interface{}{"TagResource": []interface{}{}}})
		default:
			t.Errorf("unexpected action %s", action)
		}
	})
	config := map[string]interface{}{
		"config_mode":                    "Active-Standby",
		"vpc_id":                         "vpc-a",
		"ip_version":                     "DualStack",
		"route_target_group_name":        "after",
		"route_target_group_description": "after",
		"route_target_member_list": []interface{}{
			map[string]interface{}{"member_id": "gwlbep-a", "member_type": "GatewayLoadBalancerEndpoint", "weight": 100},
			map[string]interface{}{"member_id": "gwlbep-b", "member_type": "GatewayLoadBalancerEndpoint", "weight": 0},
		},
		"timeouts": map[string]interface{}{"create": "20ms"},
	}
	r := ResourceAliCloudVpcRouteTargetGroup()
	diff, err := r.Diff(context.Background(), nil, sdkterraform.NewResourceConfigRaw(config), nil)
	if err != nil {
		t.Fatalf("Diff failed: %v", err)
	}
	state, diags := r.Apply(context.Background(), nil, diff, client)
	if diags.HasError() {
		t.Fatalf("late Create returned an error after a successful write: %v", diags)
	}
	if state == nil || state.ID != "rtg-late-http" {
		t.Fatalf("late Create did not preserve the resource ID in returned state: %+v", state)
	}
	followUp, err := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(config), nil)
	if err != nil {
		t.Fatalf("follow-up Diff failed: %v", err)
	}
	if followUp != nil && !followUp.Empty() {
		t.Fatalf("late-created ID produced a follow-up change or replacement: %v", followUp)
	}
	assertVpcRouteTargetGroupLateActions(t, actions, "CreateRouteTargetGroup")
}

func TestUnitAliCloudVpcRouteTargetGroupLateUpdateHTTPResponseAfterDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	var actions []string
	releaseResponse := make(chan struct{})
	defer close(releaseResponse)
	client := newVpcRouteTargetGroupTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		action := r.Form.Get("Action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "UpdateRouteTargetGroup":
			<-releaseResponse
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Success": true})
		case "GetRouteTargetGroup":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RouteTargetGroupId": "rtg-late-http", "ConfigMode": "Active-Standby", "CreateTime": "fixture-time",
				"IpVersion": "DualStack", "ResourceGroupId": "rg-a", "RouteTargetGroupDescription": "after",
				"RouteTargetGroupName": "after", "Status": "Available", "VpcId": "vpc-a", "RouteTargetMemberList": []interface{}{
					map[string]interface{}{"MemberId": "gwlbep-a", "MemberType": "GatewayLoadBalancerEndpoint", "Weight": 100},
					map[string]interface{}{"MemberId": "gwlbep-b", "MemberType": "GatewayLoadBalancerEndpoint", "Weight": 0},
				},
			})
		case "ListTagResources":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"TagResources": map[string]interface{}{"TagResource": []interface{}{}}})
		default:
			t.Errorf("unexpected action %s", action)
		}
	})
	d := testVpcRouteTargetGroupResourceData(t)
	d.SetId("rtg-late-http")
	result := make(chan error, 1)
	go func() { result <- resourceAliCloudVpcRouteTargetGroupUpdateWithContext(ctx, d, client) }()
	select {
	case err := <-result:
		t.Fatalf("Update returned before the late response was released: %v", err)
	case <-time.After(30 * time.Millisecond):
	}
	releaseResponse <- struct{}{}
	if err := <-result; err != nil {
		t.Fatalf("late Update did not converge after the deadline: %v", err)
	}
	assertVpcRouteTargetGroupLateActions(t, actions, "UpdateRouteTargetGroup")
}

func TestUnitAliCloudVpcRouteTargetGroupLateSuccessDoesNotStartPendingWrites(t *testing.T) {
	for _, tc := range []struct {
		name      string
		operation string
		config    map[string]interface{}
	}{
		{name: "create tags", operation: "create", config: map[string]interface{}{"tags": map[string]interface{}{"pending": "true"}}},
		{name: "update resource group", operation: "update", config: map[string]interface{}{"resource_group_id": "rg-after"}},
		{name: "update tags", operation: "update", config: map[string]interface{}{"tags": map[string]interface{}{"pending": "true"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
			defer cancel()
			var actions []string
			client := newVpcRouteTargetGroupTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				action := r.Form.Get("Action")
				actions = append(actions, action)
				w.Header().Set("Content-Type", "application/json")
				time.Sleep(50 * time.Millisecond)
				if action == "CreateRouteTargetGroup" {
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RouteTargetGroupId": "rtg-late-http"})
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Success": true})
			})
			config := map[string]interface{}{
				"config_mode": "Active-Standby", "vpc_id": "vpc-a", "ip_version": "DualStack",
				"route_target_group_name": "after", "route_target_member_list": []interface{}{},
			}
			for key, value := range tc.config {
				config[key] = value
			}
			d := schema.TestResourceDataRaw(t, ResourceAliCloudVpcRouteTargetGroup().Schema, config)
			var err error
			if tc.operation == "create" {
				d.MarkNewResource()
				err = resourceAliCloudVpcRouteTargetGroupCreateWithContext(ctx, d, client)
			} else {
				d.SetId("rtg-late-http")
				err = resourceAliCloudVpcRouteTargetGroupUpdateWithContext(ctx, d, client)
			}
			if err == nil {
				t.Fatal("late success with pending configuration writes was reported as complete")
			}
			if len(actions) != 1 {
				t.Fatalf("got actions %v; pending writes must not start after the deadline", actions)
			}
		})
	}
}

func TestUnitAliCloudVpcRouteTargetGroupLateHTTPResponseWithinRemainingBudget(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var actions []string
	client := newVpcRouteTargetGroupTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		action := r.Form.Get("Action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "CreateRouteTargetGroup":
			time.Sleep(2 * time.Second)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RouteTargetGroupId": "rtg-late-http"})
		case "GetRouteTargetGroup":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RouteTargetGroupId": "rtg-late-http", "ConfigMode": "Active-Standby", "CreateTime": "fixture-time",
				"IpVersion": "DualStack", "ResourceGroupId": "rg-a", "RouteTargetGroupDescription": "after",
				"RouteTargetGroupName": "after", "Status": "Available", "VpcId": "vpc-a", "RouteTargetMemberList": []interface{}{
					map[string]interface{}{"MemberId": "gwlbep-a", "MemberType": "GatewayLoadBalancerEndpoint", "Weight": 100},
					map[string]interface{}{"MemberId": "gwlbep-b", "MemberType": "GatewayLoadBalancerEndpoint", "Weight": 0},
				},
			})
		case "ListTagResources":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"TagResources": map[string]interface{}{"TagResource": []interface{}{}}})
		default:
			t.Errorf("unexpected action %s", action)
		}
	}, 1)
	d := testVpcRouteTargetGroupResourceData(t)
	d.MarkNewResource()
	if err := resourceAliCloudVpcRouteTargetGroupCreateWithContext(ctx, d, client); err != nil {
		t.Fatalf("late response within the remaining budget did not converge: %v", err)
	}
	if d.Id() != "rtg-late-http" || len(actions) < 3 || actions[0] != "CreateRouteTargetGroup" {
		t.Fatalf("got ID %q and actions %v, want a preserved ID and bounded state/read calls", d.Id(), actions)
	}
}

func TestUnitAliCloudVpcRouteTargetGroupGraceExpiryKeepsDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	calls := 0
	_, err := vpcRouteTargetGroupRetryWithLateResponseGrace(ctx, 20*time.Millisecond, 20*time.Millisecond, helper.DefaultWritePolicy(), func(context.Context) (map[string]interface{}, error) {
		calls++
		time.Sleep(100 * time.Millisecond)
		return map[string]interface{}{"RouteTargetGroupId": "rtg-too-late"}, nil
	})
	if err == nil {
		t.Fatal("attempt that stayed silent beyond the join grace did not preserve the deadline")
	}
	if calls != 1 {
		t.Fatalf("got %d calls, want no replay after the join grace", calls)
	}
}

func assertVpcRouteTargetGroupLateActions(t *testing.T, actions []string, writeAction string) {
	t.Helper()
	if len(actions) < 3 || actions[0] != writeAction || actions[len(actions)-1] != "ListTagResources" {
		t.Fatalf("got actions %v after deadline; want one write followed by bounded reads", actions)
	}
	for _, action := range actions[1:] {
		if action != "GetRouteTargetGroup" && action != "ListTagResources" {
			t.Fatalf("got unexpected write action %s in %v after the deadline", action, actions)
		}
	}
}

func testVpcRouteTargetGroupResourceData(t *testing.T) *schema.ResourceData {
	return schema.TestResourceDataRaw(t, ResourceAliCloudVpcRouteTargetGroup().Schema, map[string]interface{}{
		"config_mode":             "Active-Standby",
		"vpc_id":                  "vpc-a",
		"ip_version":              "DualStack",
		"route_target_group_name": "after",
		"route_target_member_list": []interface{}{
			map[string]interface{}{"member_id": "gwlbep-a", "member_type": "GatewayLoadBalancerEndpoint", "weight": 100},
			map[string]interface{}{"member_id": "gwlbep-b", "member_type": "GatewayLoadBalancerEndpoint", "weight": 0},
		},
	})
}

func newVpcRouteTargetGroupTestClient(t *testing.T, handler http.HandlerFunc, maxRetryTimeout ...int) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	config := &sdkconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "ap-northeast-1", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	if len(maxRetryTimeout) > 0 {
		config.MaxRetryTimeout = maxRetryTimeout[0]
	}
	client, err := tfclient.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("vpc", endpoint)
	return client
}
