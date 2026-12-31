package vpc

// Direct lifecycle access is required for exact error-code and operation-budget regressions that public acceptance fixtures cannot express without real transient dependencies.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	sdkconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestUnitAliCloudVpcRouteEntryProductionRetryPolicies(t *testing.T) {
	for _, tc := range []struct {
		name   string
		code   string
		modify bool
	}{
		{name: "create next hop", code: "IncorrectStatus.NextHop"},
		{name: "create route target group", code: "IncorrectStatus.RouteTargetGroup"},
		{name: "modify next hop", code: "IncorrectStatus.NextHop", modify: true},
		{name: "modify route target group", code: "IncorrectStatus.RouteTargetGroup", modify: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expectedAction := "CreateRouteEntry"
			if tc.modify {
				expectedAction = "ModifyRouteEntry"
			}
			calls := 0
			client := newVpcRouteEntryTestClient(t, func(w http.ResponseWriter, r *http.Request) {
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
			d := schema.TestResourceDataRaw(t, ResourceAliCloudVpcRouteEntry().Schema, map[string]interface{}{
				"route_table_id":         "vtb-a",
				"destination_cidr_block": "2001:db8:ff00::/64",
				"nexthop_id":             "rtg-a",
				"nexthop_type":           "RouteTargetGroup",
				"route_entry_name":       "after",
			})
			var err error
			if tc.modify {
				d.SetId("vtb-a:2001:0db8:ff00:0000:0000:0000:0000:0000/64")
				err = resourceAliCloudVpcRouteEntryUpdate(d, client)
			} else {
				err = resourceAliCloudVpcRouteEntryCreate(d, client)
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

func TestUnitAliCloudVpcRouteEntryDeleteInternalErrorUsesBoundedDefaultWritePolicy(t *testing.T) {
	t.Setenv(helper.EnvRetryMax5xx, "1")
	originalExecutor := vpcLateResponseRetryExecutor
	defer func() { vpcLateResponseRetryExecutor = originalExecutor }()
	vpcLateResponseRetryExecutor = func(ctx context.Context, timeout time.Duration, policy helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
		policy.InitialBackoff = time.Millisecond
		policy.BackoffStep = time.Millisecond
		policy.MaxBackoff = 2 * time.Millisecond
		return helper.RetryWithPolicy(ctx, timeout, policy, call)
	}

	deleteCalls := 0
	client := newVpcRouteEntryTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		if r.Form.Get("Action") == "DeleteRouteEntry" {
			deleteCalls++
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalError", "Message": "persistent server failure"})
			return
		}
		t.Errorf("unexpected action after the bounded delete retries: %s", r.Form.Get("Action"))
	})
	d := schema.TestResourceDataRaw(t, ResourceAliCloudVpcRouteEntry().Schema, map[string]interface{}{"nexthop_id": "rtg-a"})
	d.SetId("vtb-a:2001:db8:ff00::/64")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := resourceAliCloudVpcRouteEntryDeleteWithContext(ctx, d, client); err == nil {
		t.Fatal("Delete succeeded after exhausting the bounded InternalError retries")
	}
	if deleteCalls != 2 {
		t.Fatalf("got %d DeleteRouteEntry calls, want the initial request and one bounded retry", deleteCalls)
	}
}

func TestUnitAliCloudVpcRouteEntryLateResponseRetryClampsTransportToOperationDeadline(t *testing.T) {
	const configuredRetryTimeout = 35 * time.Second
	const operationBudget = 100 * time.Millisecond
	const grace = 200 * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), operationBudget)
	defer cancel()
	operationDeadline, ok := ctx.Deadline()
	if !ok {
		t.Fatal("operation fixture has no deadline")
	}

	originalExecutor := vpcLateResponseRetryExecutor
	defer func() { vpcLateResponseRetryExecutor = originalExecutor }()
	var effectiveTimeout time.Duration
	vpcLateResponseRetryExecutor = func(ctx context.Context, timeout time.Duration, policy helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
		effectiveTimeout = timeout
		return call()
	}

	var transportDeadline time.Time
	response, err := vpcRetryWithLateResponseGrace(ctx, configuredRetryTimeout, grace, helper.DefaultWritePolicy(), func(ctx context.Context) (map[string]interface{}, error) {
		var ok bool
		transportDeadline, ok = ctx.Deadline()
		if !ok {
			t.Fatal("transport context has no deadline")
		}
		return map[string]interface{}{"Success": true}, nil
	})
	if err != nil || response["Success"] != true {
		t.Fatalf("bounded retry fixture failed: response=%v, err=%v", response, err)
	}
	if effectiveTimeout <= 0 || effectiveTimeout > operationBudget {
		t.Fatalf("executor timeout %s was not clamped to the remaining operation budget", effectiveTimeout)
	}
	delta := transportDeadline.Sub(operationDeadline.Add(grace))
	if delta < -25*time.Millisecond || delta > 25*time.Millisecond {
		t.Fatalf("transport deadline is %s from operation deadline+grace; configured retry timeout was %s", delta, configuredRetryTimeout)
	}
}

func TestUnitAliCloudVpcRouteEntryLateCreateResponsePersistsReturnedState(t *testing.T) {
	var actions []string
	client := newVpcRouteEntryTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		action := r.Form.Get("Action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "application/json")
		if action == "CreateRouteEntry" {
			time.Sleep(50 * time.Millisecond)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Success": true})
			return
		}
		writeVpcRouteEntryTestReadResponse(t, w, action, "")
	})
	if got := client.GetRetryTimeout(0); got != 0 {
		t.Fatalf("default max_retry_timeout must be zero, got retry timeout %s", got)
	}
	config := map[string]interface{}{
		"route_table_id": "vtb-a", "destination_cidr_block": "2001:db8:ff00::/64",
		"nexthop_id": "rtg-a", "nexthop_type": "RouteTargetGroup",
		"route_entry_name": "after", "description": "after",
		"timeouts": map[string]interface{}{"create": "20ms"},
	}
	r := ResourceAliCloudVpcRouteEntry()
	diff, err := r.Diff(context.Background(), nil, sdkterraform.NewResourceConfigRaw(config), nil)
	if err != nil {
		t.Fatalf("Diff failed: %v", err)
	}
	state, diags := r.Apply(context.Background(), nil, diff, client)
	if diags.HasError() {
		t.Fatalf("late Create returned an error after a successful write: %v", diags)
	}
	if state == nil || state.ID != "vtb-a:2001:db8:ff00::/64" {
		t.Fatalf("late Create did not preserve the route entry ID in returned state: %+v", state)
	}
	followUp, err := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(config), nil)
	if err != nil {
		t.Fatalf("follow-up Diff failed: %v", err)
	}
	if followUp != nil && !followUp.Empty() {
		t.Fatalf("late-created route entry produced a follow-up change or replacement: %v", followUp)
	}
	wantActions := []string{"CreateRouteEntry", "DescribeRouteEntryList", "DescribeRouteEntryList", "ListVpcPublishedRouteEntries"}
	if strings.Join(actions, ",") != strings.Join(wantActions, ",") {
		t.Fatalf("got actions %v, want one late Create followed by bounded recovery reads", actions)
	}
}

func TestUnitAliCloudVpcRouteEntryCreateWaitsForAvailable(t *testing.T) {
	describeCalls := 0
	client := newVpcRouteEntryTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		action := r.Form.Get("Action")
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "CreateRouteEntry", "ModifyRouteEntry":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Success": true})
		case "DescribeRouteEntryList":
			describeCalls++
			if describeCalls == 1 {
				entry := map[string]interface{}{
					"RouteTableId": "vtb-a", "DestinationCidrBlock": "2001:db8:ff00::/64", "Status": "Pending",
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RouteEntrys": map[string]interface{}{"RouteEntry": []interface{}{entry}}})
				return
			}
			writeVpcRouteEntryTestReadResponse(t, w, action, "")
		default:
			writeVpcRouteEntryTestReadResponse(t, w, action, "")
		}
	})
	d := schema.TestResourceDataRaw(t, ResourceAliCloudVpcRouteEntry().Schema, map[string]interface{}{
		"route_table_id": "vtb-a", "destination_cidr_block": "2001:db8:ff00::/64",
		"nexthop_id": "rtg-a", "nexthop_type": "RouteTargetGroup",
		"route_entry_name": "after", "description": "after",
	})
	d.MarkNewResource()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := resourceAliCloudVpcRouteEntryCreateWithContext(ctx, d, client); err != nil {
		t.Fatalf("Create did not converge Pending to Available: %v", err)
	}
	if describeCalls < 2 {
		t.Fatalf("got %d DescribeRouteEntryList calls, want Pending followed by Available", describeCalls)
	}
	if got := d.Get("status"); got != "Available" {
		t.Fatalf("got final status %q, want Available", got)
	}
}

func TestUnitAliCloudVpcRouteEntryLateCreateDoesNotStartPendingPublish(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	var actions []string
	client := newVpcRouteEntryTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		action := r.Form.Get("Action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "application/json")
		time.Sleep(50 * time.Millisecond)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"Success": true})
	})
	d := schema.TestResourceDataRaw(t, ResourceAliCloudVpcRouteEntry().Schema, map[string]interface{}{
		"route_table_id": "vtb-a", "destination_cidr_block": "2001:db8:ff00::/64",
		"nexthop_id": "rtg-a", "nexthop_type": "RouteTargetGroup",
		"route_publish_targets": []interface{}{map[string]interface{}{"target_type": "ECR", "target_instance_id": "ecr-a"}},
	})
	d.MarkNewResource()
	if err := resourceAliCloudVpcRouteEntryCreateWithContext(ctx, d, client); err == nil {
		t.Fatal("late Create with a pending Publish was reported as complete")
	}
	if d.Id() != "vtb-a:2001:db8:ff00::/64" {
		t.Fatalf("late Create ID was not retained before reporting the pending Publish: %q", d.Id())
	}
	if len(actions) != 1 || actions[0] != "CreateRouteEntry" {
		t.Fatalf("got actions %v; a new Publish must not start after the deadline", actions)
	}
}

func TestUnitAliCloudVpcRouteEntryLateModifyResponseUsesRecoveryRead(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	var actions []string
	client := newVpcRouteEntryTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		action := r.Form.Get("Action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "application/json")
		if action == "ModifyRouteEntry" {
			time.Sleep(50 * time.Millisecond)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Success": true})
			return
		}
		writeVpcRouteEntryTestReadResponse(t, w, action, "")
	})
	d := schema.TestResourceDataRaw(t, ResourceAliCloudVpcRouteEntry().Schema, map[string]interface{}{
		"route_table_id": "vtb-a", "destination_cidr_block": "2001:db8:ff00::/64",
		"nexthop_id": "rtg-a", "nexthop_type": "RouteTargetGroup", "route_entry_name": "after",
	})
	d.SetId("vtb-a:2001:db8:ff00::/64")
	if err := resourceAliCloudVpcRouteEntryUpdateWithContext(ctx, d, client); err != nil {
		t.Fatalf("late Modify did not converge through a recovery read: %v", err)
	}
	wantActions := []string{"ModifyRouteEntry", "DescribeRouteEntryList", "ListVpcPublishedRouteEntries"}
	if strings.Join(actions, ",") != strings.Join(wantActions, ",") {
		t.Fatalf("got actions %v, want one late Modify followed by bounded recovery reads", actions)
	}
}

func TestUnitAliCloudVpcRouteEntryLatePublishResponseUsesRecoveryRead(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5500*time.Millisecond)
	defer cancel()
	var actions []string
	client := newVpcRouteEntryTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		action := r.Form.Get("Action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "application/json")
		if action == "PublishVpcRouteEntries" {
			time.Sleep(750 * time.Millisecond)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Success": true})
			return
		}
		if action == "CreateRouteEntry" {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Success": true})
			return
		}
		writeVpcRouteEntryTestReadResponse(t, w, action, "Published")
	})
	d := schema.TestResourceDataRaw(t, ResourceAliCloudVpcRouteEntry().Schema, map[string]interface{}{
		"route_table_id": "vtb-a", "destination_cidr_block": "2001:db8:ff00::/64",
		"nexthop_id": "rtg-a", "nexthop_type": "RouteTargetGroup",
		"route_publish_targets": []interface{}{map[string]interface{}{"target_type": "ECR", "target_instance_id": "ecr-a"}},
	})
	d.MarkNewResource()
	if err := resourceAliCloudVpcRouteEntryCreateWithContext(ctx, d, client); err != nil {
		t.Fatalf("late Publish did not converge through a recovery read: %v", err)
	}
	wantActions := []string{"CreateRouteEntry", "DescribeRouteEntryList", "PublishVpcRouteEntries", "DescribeRouteEntryList", "ListVpcPublishedRouteEntries"}
	if strings.Join(actions, ",") != strings.Join(wantActions, ",") {
		t.Fatalf("got actions %v, want one late Publish followed by bounded recovery reads", actions)
	}
}

func TestUnitAliCloudVpcRouteEntryLateWithdrawResponseUsesRecoveryRead(t *testing.T) {
	published := true
	var actions []string
	client := newVpcRouteEntryTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		action := r.Form.Get("Action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "application/json")
		if action == "WithdrawVpcPublishedRouteEntries" {
			time.Sleep(50 * time.Millisecond)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Success": true})
			return
		}
		publishStatus := ""
		if published {
			publishStatus = "Published"
		}
		writeVpcRouteEntryTestReadResponse(t, w, action, publishStatus)
	})
	oldData := schema.TestResourceDataRaw(t, ResourceAliCloudVpcRouteEntry().Schema, map[string]interface{}{
		"route_table_id": "vtb-a", "destination_cidr_block": "2001:db8:ff00::/64",
		"nexthop_id": "rtg-a", "nexthop_type": "RouteTargetGroup",
		"route_publish_targets": []interface{}{map[string]interface{}{"target_type": "ECR", "target_instance_id": "ecr-a", "publish_status": "Published"}},
	})
	oldData.SetId("vtb-a:2001:db8:ff00::/64")
	if err := resourceAliCloudVpcRouteEntryRead(oldData, client); err != nil {
		t.Fatalf("failed to construct the published prior state: %v", err)
	}
	prior := oldData.State()
	published = false
	actions = nil
	config := map[string]interface{}{
		"route_table_id": "vtb-a", "destination_cidr_block": "2001:db8:ff00::/64",
		"nexthop_id": "rtg-a", "nexthop_type": "RouteTargetGroup", "route_publish_targets": []interface{}{},
		"route_entry_name": "after", "description": "after",
		"timeouts": map[string]interface{}{"update": "20ms"},
	}
	r := ResourceAliCloudVpcRouteEntry()
	diff, err := r.Diff(context.Background(), prior, sdkterraform.NewResourceConfigRaw(config), nil)
	if err != nil {
		t.Fatalf("Diff failed: %v", err)
	}
	if diff == nil || diff.Destroy || diff.RequiresNew() {
		t.Fatalf("Withdraw fixture must be an in-place update, got diff %#v", diff)
	}
	state, diags := r.Apply(context.Background(), prior, diff, client)
	if diags.HasError() {
		t.Fatalf("late Withdraw returned an error after a successful write: %v", diags)
	}
	if state == nil || state.ID != prior.ID {
		t.Fatalf("late Withdraw lost the existing route entry ID: %+v", state)
	}
	wantActions := []string{"WithdrawVpcPublishedRouteEntries", "DescribeRouteEntryList", "ListVpcPublishedRouteEntries"}
	if strings.Join(actions, ",") != strings.Join(wantActions, ",") {
		t.Fatalf("got actions %v, want one late Withdraw followed by bounded recovery reads", actions)
	}
}

func TestUnitAliCloudVpcRouteEntryLateDeleteResponseUsesRecoveryWait(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	var actions []string
	client := newVpcRouteEntryTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		action := r.Form.Get("Action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "application/json")
		if action == "DeleteRouteEntry" {
			time.Sleep(50 * time.Millisecond)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Success": true})
			return
		}
		writeVpcRouteEntryTestReadResponse(t, w, action, "Deleted")
	})
	d := schema.TestResourceDataRaw(t, ResourceAliCloudVpcRouteEntry().Schema, map[string]interface{}{"nexthop_id": "rtg-a"})
	d.SetId("vtb-a:2001:db8:ff00::/64")
	if err := resourceAliCloudVpcRouteEntryDeleteWithContext(ctx, d, client); err != nil {
		t.Fatalf("late Delete did not use an independent bounded recovery wait: %v", err)
	}
	wantActions := []string{"DeleteRouteEntry", "DescribeRouteEntryList"}
	if strings.Join(actions, ",") != strings.Join(wantActions, ",") {
		t.Fatalf("got actions %v, want one late Delete followed by a recovery deletion check", actions)
	}
}

func TestUnitAliCloudVpcRouteEntryLateResponseGraceExpiryDoesNotReplay(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	calls := 0
	_, err := vpcRetryWithLateResponseGrace(ctx, 20*time.Millisecond, 20*time.Millisecond, helper.DefaultWritePolicy(), func(context.Context) (map[string]interface{}, error) {
		calls++
		time.Sleep(100 * time.Millisecond)
		return map[string]interface{}{"Success": true}, nil
	})
	if err == nil {
		t.Fatal("attempt that stayed silent beyond the join grace did not preserve the deadline")
	}
	if calls != 1 {
		t.Fatalf("got %d calls, want no replay after the join grace", calls)
	}
}

func TestUnitAliCloudVpcRouteEntryUpdateDoesNotPublishAfterDeadline(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var actions []string
	client := newVpcRouteEntryTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		action := r.Form.Get("Action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "application/json")
		if action == "ModifyRouteEntry" {
			cancel()
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "IncorrectStatus.NextHop", "Message": "next hop is not stable"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"Success": true})
	})
	d := schema.TestResourceDataRaw(t, ResourceAliCloudVpcRouteEntry().Schema, map[string]interface{}{
		"route_table_id":         "vtb-a",
		"destination_cidr_block": "2001:db8:ff00::/64",
		"nexthop_id":             "rtg-a",
		"nexthop_type":           "RouteTargetGroup",
		"route_entry_name":       "after",
		"route_publish_targets": []interface{}{
			map[string]interface{}{"target_type": "ECR", "target_instance_id": "ecr-a"},
		},
	})
	d.SetId("vtb-a:2001:0db8:ff00:0000:0000:0000:0000:0000/64")
	if err := resourceAliCloudVpcRouteEntryUpdateWithContext(ctx, d, client); err == nil {
		t.Fatal("cancelled ModifyRouteEntry was not returned")
	}
	if len(actions) != 1 || actions[0] != "ModifyRouteEntry" {
		t.Fatalf("got actions %v after deadline; Publish/Withdraw must not issue another request", actions)
	}
}

func TestUnitAliCloudVpcRouteEntryCreateDoesNotStartPostCreateRequestsAfterDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var actions []string
	publishCalls := 0
	client := newVpcRouteEntryTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		action := r.Form.Get("Action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "application/json")
		if action == "DescribeRouteEntryList" {
			writeVpcRouteEntryTestReadResponse(t, w, action, "")
			return
		}
		if action == "PublishVpcRouteEntries" {
			publishCalls++
			if publishCalls == 1 {
				cancel()
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "IncorrectStatus.RouteEntry", "Message": "route entry is not stable"})
				return
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"Success": true})
	})
	d := schema.TestResourceDataRaw(t, ResourceAliCloudVpcRouteEntry().Schema, map[string]interface{}{
		"route_table_id":         "vtb-a",
		"destination_cidr_block": "2001:db8:ff00::/64",
		"nexthop_id":             "rtg-a",
		"nexthop_type":           "RouteTargetGroup",
		"route_publish_targets": []interface{}{
			map[string]interface{}{"target_type": "ECR", "target_instance_id": "ecr-a"},
		},
	})
	d.MarkNewResource()
	if err := resourceAliCloudVpcRouteEntryCreateWithContext(ctx, d, client); err == nil {
		t.Fatal("cancelled post-Create Publish was not returned")
	}
	if len(actions) != 3 || actions[0] != "CreateRouteEntry" || actions[1] != "DescribeRouteEntryList" || actions[2] != "PublishVpcRouteEntries" {
		t.Fatalf("got actions %v; want Create, an Available read, then one cancelled Publish and no terminal Describe", actions)
	}
}

func TestUnitAliCloudVpcRouteEntryDeleteRefreshUsesDeleteDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var actions []string
	describeCalls := 0
	secondDescribe := make(chan struct{})
	client := newVpcRouteEntryTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		action := r.Form.Get("Action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "application/json")
		if action == "DescribeRouteEntryList" {
			describeCalls++
			if describeCalls == 1 {
				cancel()
				w.WriteHeader(http.StatusTooManyRequests)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "Throttling", "Message": "fixture throttling"})
				return
			}
			if describeCalls == 2 {
				close(secondDescribe)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RouteEntrys": map[string]interface{}{"RouteEntry": []interface{}{}}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"Success": true})
	})
	d := schema.TestResourceDataRaw(t, ResourceAliCloudVpcRouteEntry().Schema, map[string]interface{}{
		"nexthop_id": "rtg-a",
	})
	d.SetId("vtb-a:2001:0db8:ff00:0000:0000:0000:0000:0000/64")
	if err := resourceAliCloudVpcRouteEntryDeleteWithContext(ctx, d, client); err == nil {
		t.Fatal("cancelled Delete refresh was not returned")
	}
	select {
	case <-secondDescribe:
		t.Fatalf("a second Describe started after the Delete deadline; actions=%v", actions)
	case <-time.After(5 * time.Second):
	}
	if len(actions) != 2 || actions[0] != "DeleteRouteEntry" || actions[1] != "DescribeRouteEntryList" {
		t.Fatalf("got actions %v; want one successful Delete and one cancelled refresh with no subsequent Describe", actions)
	}
}

func TestUnitAliCloudVpcRouteEntryDescribeUsesCallerContext(t *testing.T) {
	calls := 0
	client := newVpcRouteEntryTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{})
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	service := VpcServiceV2{client}
	if _, err := service.DescribeVpcRouteEntryWithContext(ctx, "vtb-a:2001:0db8:ff00:0000:0000:0000:0000:0000/64"); err == nil {
		t.Fatal("cancelled Describe did not return an error")
	}
	if calls != 0 {
		t.Fatalf("cancelled Describe issued %d requests", calls)
	}
}

func TestUnitAliCloudVpcRouteEntryReadNormalizesDestinationForStablePlan(t *testing.T) {
	client := newVpcRouteEntryTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		entry := map[string]interface{}{
			"RouteEntryId": "rte-a", "RouteTableId": "vtb-a", "DestinationCidrBlock": "2001:db8:ff00::/64",
			"Description": "after", "RouteEntryName": "after", "Status": "Available",
			"NextHops": map[string]interface{}{"NextHop": []interface{}{
				map[string]interface{}{"NextHopId": "rtg-a", "NextHopType": "RouteTargetGroup", "Enabled": 1, "Weight": 100},
			}},
			"RoutePublishTargets": []interface{}{},
		}
		switch r.Form.Get("Action") {
		case "DescribeRouteEntryList":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RouteEntrys": map[string]interface{}{"RouteEntry": []interface{}{entry}}})
		case "ListVpcPublishedRouteEntries":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RouteEntries": []interface{}{entry}})
		default:
			t.Errorf("unexpected action %s", r.Form.Get("Action"))
		}
	})
	d := schema.TestResourceDataRaw(t, ResourceAliCloudVpcRouteEntry().Schema, map[string]interface{}{
		"route_table_id":         "vtb-a",
		"destination_cidr_block": "2001:0db8:ff00:0000:0000:0000:0000:0000/64",
		"nexthop_id":             "rtg-a",
		"nexthop_type":           "RouteTargetGroup",
		"description":            "after",
		"route_entry_name":       "after",
	})
	d.SetId("vtb-a:2001:0db8:ff00:0000:0000:0000:0000:0000/64")
	if err := resourceAliCloudVpcRouteEntryRead(d, client); err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	if got := d.Get("destination_cidr_block"); got != "2001:db8:ff00::/64" {
		t.Fatalf("got destination %v, want canonical API-equivalent spelling for a stable plan", got)
	}
	diff, err := ResourceAliCloudVpcRouteEntry().Diff(context.Background(), d.State(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"route_table_id":         "vtb-a",
		"destination_cidr_block": "2001:0db8:ff00:0000:0000:0000:0000:0000/64",
		"nexthop_id":             "rtg-a",
		"nexthop_type":           "RouteTargetGroup",
		"description":            "after",
		"route_entry_name":       "after",
	}), nil)
	if err != nil {
		t.Fatalf("Diff failed: %v", err)
	}
	if diff != nil && !diff.Empty() {
		t.Fatalf("equivalent IPv6 spelling produced a replacement diff: %v", diff)
	}
	different, err := ResourceAliCloudVpcRouteEntry().Diff(context.Background(), d.State(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"route_table_id":         "vtb-a",
		"destination_cidr_block": "2001:db8:ff01::/64",
		"nexthop_id":             "rtg-a",
		"nexthop_type":           "RouteTargetGroup",
		"description":            "after",
		"route_entry_name":       "after",
	}), nil)
	if err != nil {
		t.Fatalf("different-prefix Diff failed: %v", err)
	}
	if different == nil || different.Empty() || !different.RequiresNew() {
		t.Fatalf("different IPv6 prefix did not require replacement: %v", different)
	}
}

func TestUnitAliCloudVpcRouteEntryDescribeSelectsExactIdentityAcrossPages(t *testing.T) {
	client := newVpcRouteEntryTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		if r.Form.Get("Action") != "DescribeRouteEntryList" {
			t.Errorf("unexpected action %s", r.Form.Get("Action"))
		}
		if r.Form.Get("RouteTableId") != "vtb-a" {
			t.Errorf("wrong route table %s", r.Form.Get("RouteTableId"))
		}
		if r.Form.Get("NextToken") == "page-2" {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RouteEntrys": map[string]interface{}{"RouteEntry": []interface{}{
					map[string]interface{}{"RouteEntryId": "rte-b", "RouteTableId": "vtb-a", "DestinationCidrBlock": "2001:db8:ff00::/64"},
				}},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"NextToken": "page-2",
			"RouteEntrys": map[string]interface{}{"RouteEntry": []interface{}{
				map[string]interface{}{"RouteEntryId": "rte-a", "RouteTableId": "vtb-a", "DestinationCidrBlock": "2001:db8:aa::/64"},
			}},
		})
	})
	service := VpcServiceV2{client}
	object, err := service.DescribeVpcRouteEntry("vtb-a:2001:0db8:ff00:0000:0000:0000:0000:0000/64")
	if err != nil {
		t.Fatalf("exact route entry lookup failed: %v", err)
	}
	if object["RouteEntryId"] != "rte-b" {
		t.Fatalf("got route entry %v, want rte-b", object)
	}
	if _, err := service.DescribeVpcRouteEntry("vtb-a:2001:db8:cc::/64"); !errs.NotFoundError(err) {
		t.Fatalf("missing route entry should return NotFound, got %v", err)
	}
}

func TestUnitAliCloudVpcRouteEntryPublishedDescribeSelectsExactIdentityAcrossPages(t *testing.T) {
	client := newVpcRouteEntryTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		if r.Form.Get("Action") != "ListVpcPublishedRouteEntries" {
			t.Errorf("unexpected action %s", r.Form.Get("Action"))
		}
		if r.Form.Get("TargetType") != "ECR" {
			t.Errorf("wrong target type %s", r.Form.Get("TargetType"))
		}
		if r.Form.Get("NextToken") == "page-2" {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RouteEntries": []interface{}{
					map[string]interface{}{"RouteEntryId": "rte-b", "RouteTableId": "vtb-a", "DestinationCidrBlock": "2001:db8:ff00::/64", "RoutePublishTargets": []interface{}{
						map[string]interface{}{"PublishStatus": "Published", "PublishTargetType": "ECR", "PublishTargetInstanceId": "ecr-b"},
					}},
				},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"NextToken": "page-2",
			"RouteEntries": []interface{}{
				map[string]interface{}{"RouteEntryId": "rte-a", "RouteTableId": "vtb-a", "DestinationCidrBlock": "2001:db8:aa::/64"},
			},
		})
	})
	service := VpcServiceV2{client}
	object, err := service.DescribeRouteEntryListVpcPublishedRouteEntries("vtb-a:2001:0db8:ff00:0000:0000:0000:0000:0000/64")
	if err != nil {
		t.Fatalf("exact published route lookup failed: %v", err)
	}
	if object["RouteEntryId"] != "rte-b" {
		t.Fatalf("got published route %v, want rte-b", object)
	}
	if _, err := service.DescribeRouteEntryListVpcPublishedRouteEntries("vtb-a:2001:db8:cc::/64"); !errs.NotFoundError(err) {
		t.Fatalf("missing published route should return NotFound, got %v", err)
	}
}

func writeVpcRouteEntryTestReadResponse(t *testing.T, w http.ResponseWriter, action, publishStatus string) {
	t.Helper()
	entry := map[string]interface{}{
		"RouteEntryId": "rte-a", "RouteTableId": "vtb-a", "DestinationCidrBlock": "2001:db8:ff00::/64",
		"Description": "after", "RouteEntryName": "after", "Status": "Available",
		"NextHops": map[string]interface{}{"NextHop": []interface{}{
			map[string]interface{}{"NextHopId": "rtg-a", "NextHopType": "RouteTargetGroup", "Enabled": 1, "Weight": 100},
		}},
		"RoutePublishTargets": []interface{}{},
	}
	if publishStatus != "" {
		entry["RoutePublishTargets"] = []interface{}{map[string]interface{}{
			"PublishStatus": publishStatus, "PublishTargetType": "ECR", "PublishTargetInstanceId": "ecr-a",
		}}
	}
	switch action {
	case "DescribeRouteEntryList":
		if publishStatus == "Deleted" {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RouteEntrys": map[string]interface{}{"RouteEntry": []interface{}{}}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"RouteEntrys": map[string]interface{}{"RouteEntry": []interface{}{entry}}})
	case "ListVpcPublishedRouteEntries":
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"RouteEntries": []interface{}{entry}})
	default:
		t.Errorf("unexpected action %s", action)
	}
}

func newVpcRouteEntryTestClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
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
	client, err := tfclient.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("vpc", endpoint)
	return client
}
