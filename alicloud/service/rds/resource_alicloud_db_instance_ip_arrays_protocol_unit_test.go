package rds

import (
	"context"
	"encoding/json"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	cty "github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

func dbInstanceIpArraysStateValue(t *testing.T, attributeTypes map[string]cty.Type, arrays map[string][]string, managed map[string]string) cty.Value {
	t.Helper()
	base := make(map[string]cty.Value, len(attributeTypes))
	for name, attributeType := range attributeTypes {
		base[name] = cty.NullVal(attributeType)
	}
	base["id"] = cty.StringVal("rm-test")
	base["engine"] = cty.StringVal("MySQL")
	base["engine_version"] = cty.StringVal("8.0")
	base["instance_type"] = cty.StringVal("rds.mysql.s2.large")
	base["instance_storage"] = cty.NumberIntVal(20)
	// Keep the schema defaults stable so the update only touches the whitelist
	// groups and does not run the pay-type or deletion-protection branches.
	base["instance_charge_type"] = cty.StringVal("Postpaid")
	base["deletion_protection"] = cty.False
	base["db_instance_ip_arrays"] = dbInstanceIpArraySetValue(attributeTypes["db_instance_ip_arrays"], arrays)
	if managed != nil {
		values := make(map[string]cty.Value, len(managed))
		for name, ips := range managed {
			values[name] = cty.StringVal(ips)
		}
		base["db_instance_ip_arrays_managed"] = cty.MapVal(values)
	}
	return cty.ObjectVal(base)
}

// TestUnitAliCloudDBInstanceApplyFailureRollsBackNewGroup drives the real
// resource Update through the SDK gRPC ApplyResourceChange path against an
// in-process RDS endpoint. An existing managed group is changed and confirmed,
// then the second group write is accepted and its Running wait fails. The apply
// restores the existing group's old addresses and removes the new group, because
// a failed apply records the prior state. Cover leaves the new group visible, so
// rollback must pass its confirmed addresses to the Delete fallback. The retry
// then plans the same groups without a refusal, whereas an unowned group is refused.
func TestUnitAliCloudDBInstanceApplyFailureRollsBackNewGroup(t *testing.T) {
	var officeIps atomic.Value
	officeIps.Store("10.10.10.0/24")
	var office2Ips atomic.Value
	office2Ips.Store("")
	var failWait int32
	var rolledBack int32
	var deleteAttempts []string
	var officeWrites []string

	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceIPArrayList":
			items := []interface{}{ipArrayCloudGroup("office", officeIps.Load().(string))}
			if ips := office2Ips.Load().(string); ips != "" {
				items = append(items, ipArrayCloudGroup("office2", ips))
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Items": map[string]interface{}{"DBInstanceIPArray": items},
			}); err != nil {
				t.Error(err)
			}
		case "DescribeDBInstanceAttribute":
			status := "Running"
			if atomic.LoadInt32(&failWait) == 1 {
				status = "Deleting"
			}
			writeRdsParent(w, status)
		case "ModifySecurityIps":
			name := r.Form.Get("DBInstanceIPArrayName")
			ips := r.Form.Get("SecurityIps")
			if name == "office2" {
				switch r.Form.Get("ModifyMode") {
				case "Cover":
					if ips == "" {
						// Cover is accepted but leaves the group visible, which requires
						// the Delete fallback to receive the confirmed addresses.
						atomic.StoreInt32(&failWait, 0)
					} else {
						office2Ips.Store(ips)
						atomic.StoreInt32(&failWait, 1)
					}
				case "Delete":
					deleteAttempts = append(deleteAttempts, r.Form.Get("ModifyMode")+":"+ips)
					if ips == "10.10.20.0/24" {
						office2Ips.Store("")
						atomic.AddInt32(&rolledBack, 1)
					}
				}
			} else {
				officeWrites = append(officeWrites, ips)
				officeIps.Store(ips)
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	res := resourceAliCloudDBInstance()
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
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

	prior := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})
	planned := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.11.0/24"}, "office2": {"10.10.20.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})
	config := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.11.0/24"}, "office2": {"10.10.20.0/24"}}, nil)

	response, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:     "alicloud_db_instance",
		PriorState:   &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
		PlannedState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, planned, valueType)},
		Config:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	t.Logf("apply diagnostics: %v", response.Diagnostics)
	assert.True(t, diagnosticsHaveError(response.Diagnostics), "the Running wait error must surface as a diagnostic")
	assert.NotNil(t, response.NewState)
	newState, err := msgpack.Unmarshal(response.NewState.MsgPack, valueType)
	assert.NoError(t, err)

	managed := newState.GetAttr("db_instance_ip_arrays_managed")
	assert.False(t, managed.IsNull())
	assert.Equal(t, 1, managed.LengthInt(), "a failed apply must keep the prior ownership record")
	assert.Equal(t, "10.10.10.0/24", managed.Index(cty.StringVal("office")).AsString())
	assert.Equal(t, "10.10.10.0/24", officeIps.Load().(string), "the failed state and cloud must both retain the prior addresses")
	assert.Equal(t, []string{"10.10.11.0/24", "10.10.10.0/24"}, officeWrites, "the confirmed change must be restored before the error is returned")
	assert.Equal(t, []string{"Delete:10.10.20.0/24"}, deleteAttempts, "rollback must invoke Delete with the confirmed addresses")
	assert.Equal(t, int32(1), atomic.LoadInt32(&rolledBack), "the group created by the failed apply must be rolled back")

	// The rollback leaves the cloud matched to the recorded state, so the retry
	// plans the same two groups again without being refused.
	retryConfig := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.11.0/24"}, "office2": {"10.10.20.0/24"}}, nil)
	retryProposed := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.11.0/24"}, "office2": {"10.10.20.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})
	retryPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, newState, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, retryProposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, retryConfig, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(retryPlan.Diagnostics), "the retry after the rollback must not be refused")
	retryValue, err := msgpack.Unmarshal(retryPlan.PlannedState.MsgPack, valueType)
	assert.NoError(t, err)
	assert.Equal(t, 2, retryValue.GetAttr("db_instance_ip_arrays").LengthInt())

	// Contrast: a group that exists without a recorded owner is still refused,
	// which is the regression this test guards. Model it by putting the group
	// back, as an apply that left an orphan or an outside change would.
	office2Ips.Store("10.10.20.0/24")
	unadvanced := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}, "office2": {"10.10.20.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})
	configNext := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}, "office2": {"10.10.20.0/24"}, "office3": {"10.10.30.0/24"}}, nil)
	proposedUnadvanced := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}, "office2": {"10.10.20.0/24"}, "office3": {"10.10.30.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})
	refused, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, unadvanced, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, proposedUnadvanced, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, configNext, valueType)},
	})
	assert.NoError(t, err)
	assert.True(t, diagnosticsHaveError(refused.Diagnostics), "an unrecorded existing group must be refused")
}

func TestUnitAliCloudDBInstanceNewResourceOwnershipPrecheckPrecedesWrites(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		actions = append(actions, action)
		if action != "DescribeDBInstanceIPArrayList" {
			t.Errorf("the new-resource refusal must precede every other update: %s", action)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{
				map[string]interface{}{"DBInstanceIPArrayName": "DMS", "DBInstanceIPArrayAttribute": "hidden", "SecurityIPList": "100.64.0.0/10"},
			}},
		}); err != nil {
			t.Error(err)
		}
	})
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("DMS", "100.64.0.0/10"),
	}, nil)
	d.MarkNewResource()
	if err := d.Set("deletion_protection", true); err != nil {
		t.Fatal(err)
	}

	err := resourceAliCloudDBInstanceUpdate(d, client)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "hidden system group")
	assert.Equal(t, []string{"DescribeDBInstanceIPArrayList"}, actions, "a new instance must run the ownership check before any other field write")
}

func TestUnitAliCloudDBInstanceTemplateAdditionConflictPrecedesWrites(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "DescribeDBInstanceIPArrayList":
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{ipArrayCloudGroup("default", "10.0.0.1")}},
			}); err != nil {
				t.Error(err)
			}
		case "DescribeWhitelistTemplate":
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Data": map[string]interface{}{"Template": map[string]interface{}{"TemplateId": 1, "TemplateName": "tmpl"}},
			}); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("the template conflict must be refused before any write: %s", action)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, map[string]interface{}{
		"engine":                "MySQL",
		"engine_version":        "8.0",
		"instance_type":         "rds.mysql.s2.large",
		"instance_storage":      20,
		"instance_charge_type":  "Postpaid",
		"deletion_protection":   true,
		"template_id_list":      []interface{}{1},
		"db_instance_ip_arrays": []interface{}{ipArrayConfigGroup("tmpl_template_suffix", "10.20.0.0/24")},
	})
	d.SetId("rm-test")

	err := resourceAliCloudDBInstanceUpdate(d, client)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "added whitelist template")
	assert.ElementsMatch(t, []string{"DescribeDBInstanceIPArrayList", "DescribeWhitelistTemplate"}, actions)
	assert.NotContains(t, actions, "AttachWhitelistTemplateToInstance")
	assert.NotContains(t, actions, "ModifyDBInstanceDeletionProtection")
}

func TestUnitAliCloudDBInstanceTemplateAdditionExpiredBudgetPrecedesWrites(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		actions = append(actions, r.Form.Get("Action"))
		t.Errorf("an exhausted update budget must precede every read and write: %s", r.Form.Get("Action"))
		w.WriteHeader(http.StatusBadRequest)
	})
	res := resourceAliCloudDBInstance()
	res.Timeouts.Update = schema.DefaultTimeout(-time.Second)
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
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
	withTemplate := func(value cty.Value) cty.Value {
		attributes := value.AsValueMap()
		attributes["template_id_list"] = cty.ListVal([]cty.Value{cty.NumberIntVal(1)})
		return cty.ObjectVal(attributes)
	}
	prior := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})
	proposed := withTemplate(dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}},
		map[string]string{"office": "10.10.10.0/24"}))
	config := withTemplate(dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}}, nil))

	plan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, proposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	if diagnosticsHaveError(plan.Diagnostics) {
		t.Fatalf("plan failed before the apply regression: %v", plan.Diagnostics)
	}
	response, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:       "alicloud_db_instance",
		PriorState:     &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
		PlannedState:   plan.PlannedState,
		PlannedPrivate: plan.PlannedPrivate,
		Config:         &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	if assert.True(t, diagnosticsHaveError(response.Diagnostics), "the exhausted budget must fail the real Apply") {
		assert.Contains(t, response.Diagnostics[0].Summary+response.Diagnostics[0].Detail, "budget is exhausted")
	}
	assert.Empty(t, actions, "only template_id_list changed; an exhausted budget must issue no template read, attach or other field write")
}

func TestUnitAliCloudDBInstanceTemplateSlowPrecheckSharesDeadlineWithWriteAndWait(t *testing.T) {
	var attachCalls int32
	var detachCalls int32
	var refreshCalls int32
	var otherWrites int32
	refreshCancelled := make(chan struct{}, 1)
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeWhitelistTemplate":
			time.Sleep(600 * time.Millisecond)
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Data": map[string]interface{}{"Template": map[string]interface{}{"TemplateId": 1, "TemplateName": "tmpl"}},
			}); err != nil {
				t.Error(err)
			}
		case "AttachWhitelistTemplateToInstance":
			atomic.AddInt32(&attachCalls, 1)
			time.Sleep(100 * time.Millisecond)
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		case "DescribeDBInstanceAttribute":
			atomic.AddInt32(&refreshCalls, 1)
			select {
			case <-r.Context().Done():
				select {
				case refreshCancelled <- struct{}{}:
				default:
				}
			case <-time.After(5 * time.Second):
				t.Error("the instance refresh did not observe the original Update deadline")
				writeRdsParent(w, "Running")
			}
		case "DetachWhitelistTemplateToInstance":
			atomic.AddInt32(&detachCalls, 1)
			w.WriteHeader(http.StatusBadRequest)
		default:
			atomic.AddInt32(&otherWrites, 1)
			t.Errorf("unexpected operation after the shared deadline: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	res := resourceAliCloudDBInstance()
	res.Timeouts.Update = schema.DefaultTimeout(2 * time.Second)
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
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
	withTemplate := func(value cty.Value) cty.Value {
		attributes := value.AsValueMap()
		attributes["template_id_list"] = cty.ListVal([]cty.Value{cty.NumberIntVal(1)})
		return cty.ObjectVal(attributes)
	}
	prior := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})
	proposed := withTemplate(prior)
	config := withTemplate(dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}}, nil))
	plan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, proposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(plan.Diagnostics), "the slow-precheck Apply fixture must plan successfully")

	started := time.Now()
	response, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:       "alicloud_db_instance",
		PriorState:     &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
		PlannedState:   plan.PlannedState,
		PlannedPrivate: plan.PlannedPrivate,
		Config:         &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	assert.True(t, diagnosticsHaveError(response.Diagnostics), "the non-Running refresh must fail at the original deadline")
	assert.Less(t, time.Since(started), 4*time.Second, "precheck, Attach and refresh must share one Update budget")
	assert.Equal(t, int32(1), atomic.LoadInt32(&attachCalls), "Attach must be attempted only once")
	assert.Equal(t, int32(1), atomic.LoadInt32(&refreshCalls), "the refresh must start with only the remaining budget and must not retry after expiry")
	assert.Equal(t, int32(0), atomic.LoadInt32(&detachCalls))
	assert.Equal(t, int32(0), atomic.LoadInt32(&otherWrites), "no later field write may start after the deadline")
	select {
	case <-refreshCancelled:
	default:
		t.Fatal("the in-flight instance refresh did not observe the shared deadline")
	}
}

// An instance whose state was written before this attribute existed carries no
// block set and no ownership record. The upgrade path must still plan: a new
// group is accepted, while a group that already exists outside Terraform is
// refused instead of being adopted from the old state.
func TestUnitAliCloudDBInstanceOldStateWithoutIpArraysPlans(t *testing.T) {
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceIPArrayList":
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Items": map[string]interface{}{
					"DBInstanceIPArray": []interface{}{
						ipArrayCloudGroup("default", "10.0.0.1"),
						ipArrayCloudGroup("external", "10.0.0.9"),
					},
				},
			}); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	res := resourceAliCloudDBInstance()
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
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

	// The old provider wrote neither db_instance_ip_arrays nor its ownership
	// record, so both attributes are absent from this prior state.
	prior := dbInstanceIpArraysOldStateValue(t, attributeTypes)

	plan := func(groups map[string][]string) *tfprotov5.PlanResourceChangeResponse {
		config := dbInstanceIpArraysStateValue(t, attributeTypes, groups, nil)
		proposed := dbInstanceIpArraysStateValue(t, attributeTypes, groups, nil)
		response, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
			TypeName:         "alicloud_db_instance",
			PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
			ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, proposed, valueType)},
			Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
		})
		assert.NoError(t, err)
		return response
	}

	fresh := plan(map[string][]string{"office": {"10.10.10.0/24"}})
	assert.False(t, diagnosticsHaveError(fresh.Diagnostics), "a new group must be accepted from a state that predates the attribute")

	takeover := plan(map[string][]string{"external": {"10.0.0.9"}})
	assert.True(t, diagnosticsHaveError(takeover.Diagnostics), "an existing unmanaged group must not be adopted from an old state")
}

// The upgrade path must apply, record only the new group's ownership, preserve
// an existing unmanaged group, and produce a complete second plan with no diff
// or replacement. Apply and both plans use the real SDK gRPC protocol state.
func TestUnitAliCloudDBInstanceOldStateApplyThenPlanKeepsWhitelist(t *testing.T) {
	var officeIps atomic.Value
	officeIps.Store("")

	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceIPArrayList":
			items := []interface{}{
				ipArrayCloudGroup("default", "10.0.0.1"),
				ipArrayCloudGroup("external", "10.0.0.9"),
			}
			if ips := officeIps.Load().(string); ips != "" {
				items = append(items, ipArrayCloudGroup("office", ips))
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Items": map[string]interface{}{"DBInstanceIPArray": items},
			}); err != nil {
				t.Error(err)
			}
		case "ModifySecurityIps":
			officeIps.Store(r.Form.Get("SecurityIps"))
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		default:
			payload, ok := dbInstanceReadStubPayload(r.Form.Get("Action"))
			if !ok {
				t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(payload); err != nil {
				t.Error(err)
			}
		}
	})

	res := resourceAliCloudDBInstance()
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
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

	prior := dbInstanceIpArraysOldStateValue(t, attributeTypes)
	config := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}}, nil)

	firstPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(firstPlan.Diagnostics), "a new group must be accepted from a state that predates the attribute")

	apply, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:     "alicloud_db_instance",
		PriorState:   &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
		PlannedState: firstPlan.PlannedState,
		Config:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(apply.Diagnostics), "the upgrade apply must succeed")
	assert.NotNil(t, apply.NewState)
	newState, err := msgpack.Unmarshal(apply.NewState.MsgPack, valueType)
	assert.NoError(t, err)

	arrays := newState.GetAttr("db_instance_ip_arrays")
	assert.False(t, arrays.IsNull())
	assert.Equal(t, 1, arrays.LengthInt(), "the applied group must stay in state")
	managed := newState.GetAttr("db_instance_ip_arrays_managed")
	assert.False(t, managed.IsNull())
	assert.Equal(t, "10.10.10.0/24", managed.Index(cty.StringVal("office")).AsString(), "the apply must record the group it wrote")
	assert.NotContains(t, managed.AsValueMap(), "external", "the apply must not adopt the existing unmanaged group")

	// A disabled SQL collector reports 0, which the schema does not accept. The
	// read-back must not store it, otherwise an import plan generated from the
	// state is rejected before it reaches the provider.
	retention := newState.GetAttr("sql_collector_config_value")
	if !retention.IsNull() {
		value, _ := retention.AsBigFloat().Int64()
		assert.True(t, sqlCollectorRetentionValueValid(int(value)), "the disabled collector retention must not be stored as an invalid value")
	}

	secondPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, newState, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, newState, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(secondPlan.Diagnostics), "the plan after the upgrade must not be refused")
	planned, err := msgpack.Unmarshal(secondPlan.PlannedState.MsgPack, valueType)
	assert.NoError(t, err)
	assert.Empty(t, secondPlan.RequiresReplace, "the plan after the upgrade must not replace the instance")
	assert.True(t, planned.RawEquals(newState), "the complete planned state after the upgrade must have no residual diff")
	assert.NotContains(t, planned.GetAttr("db_instance_ip_arrays_managed").AsValueMap(), "external", "the second plan must not adopt the existing unmanaged group")
}

func TestUnitAliCloudDBInstanceReadRejectsIncompleteWhitelist(t *testing.T) {
	for _, tc := range []struct {
		name    string
		missing bool
	}{{"missing_array", true}, {"empty_array", false}} {
		t.Run(tc.name, func(t *testing.T) {
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Form.Get("Action") == "DescribeDBInstanceIPArrayList" {
					items := map[string]interface{}{}
					if !tc.missing {
						items["DBInstanceIPArray"] = []interface{}{}
					}
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": items}); err != nil {
						t.Error(err)
					}
					return
				}
				payload, ok := dbInstanceReadStubPayload(r.Form.Get("Action"))
				if !ok {
					t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(payload); err != nil {
					t.Error(err)
				}
			})
			service := RdsService{client}
			ips, err := service.GetSecurityIps("rm-test", "default")
			assert.Error(t, err)
			assert.Nil(t, ips, "shared callers must not flatten an incomplete response")

			res := resourceAliCloudDBInstance()
			d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
				"engine":                        "MySQL",
				"engine_version":                "8.0",
				"instance_type":                 "rds.mysql.s2.large",
				"instance_storage":              20,
				"security_ips":                  []interface{}{"10.0.0.1"},
				"db_instance_ip_arrays_managed": map[string]interface{}{"office": "10.10.10.0/24"},
			})
			d.SetId("rm-test")
			err = resourceAliCloudDBInstanceRead(d, client)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "always keeps at least the default group")
			assert.Equal(t, []interface{}{"10.0.0.1"}, d.Get("security_ips").(*schema.Set).List(), "an incomplete response must not erase the legacy whitelist")
			assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")), "an incomplete response must not erase ownership")
		})
	}
}

// dbInstanceReadStubPayload answers the read-only RDS actions that
// resourceAliCloudDBInstanceRead performs for a running Postpaid MySQL instance
// with no optional feature enabled. The upgrade protocol test needs it because a
// successful apply reads the instance back before it returns state.
func dbInstanceReadStubPayload(action string) (map[string]interface{}, bool) {
	switch action {
	case "DescribeDBInstanceAttribute":
		return map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
			map[string]interface{}{
				"DBInstanceId":            "rm-test",
				"DBInstanceStatus":        "Running",
				"Engine":                  "MySQL",
				"EngineVersion":           "8.0",
				"DBInstanceClass":         "rds.mysql.s2.large",
				"DBInstanceStorage":       20,
				"DBInstanceStorageType":   "cloud_essd",
				"DBInstanceType":          "Primary",
				"SecurityIPMode":          "normal",
				"Port":                    "3306",
				"ZoneId":                  "cn-hangzhou-h",
				"CreationTime":            "2026-11-10T00:00:00Z",
				"PayType":                 "Postpaid",
				"VpcId":                   "vpc-test",
				"VSwitchId":               "vsw-test",
				"Category":                "HighAvailability",
				"DBInstanceDescription":   "tf-testAcc-dbinstance-upgrade",
				"MaintainTime":            "18:00Z-19:00Z",
				"AutoUpgradeMinorVersion": "Auto",
				"CurrentKernelVersion":    "20240101",
				"DeletionProtection":      false,
				"ResourceGroupId":         "rg-test",
				"SlaveZones":              map[string]interface{}{"SlaveZone": []interface{}{map[string]interface{}{"ZoneId": "cn-hangzhou-h"}}},
				"Extra":                   map[string]interface{}{"RecoveryModel": "Advanced"},
				"ServerlessConfig":        map[string]interface{}{},
			},
		}}}, true
	case "DescribeTags":
		return map[string]interface{}{"Items": map[string]interface{}{"TagInfos": []interface{}{}}}, true
	case "DescribeDBInstanceMonitor":
		return map[string]interface{}{"Period": "60"}, true
	case "DescribeSQLCollectorPolicy":
		return map[string]interface{}{"SQLCollectorStatus": "Disabled"}, true
	case "DescribeSQLCollectorRetention":
		return map[string]interface{}{"ConfigValue": "0"}, true
	case "DescribeDBInstanceNetInfo":
		return map[string]interface{}{"DBInstanceNetInfos": map[string]interface{}{"DBInstanceNetInfo": []interface{}{
			map[string]interface{}{"IPType": "Private", "IPAddress": "10.0.0.1"},
		}}}, true
	case "DescribeDBInstanceHAConfig":
		return map[string]interface{}{"HostInstanceInfos": map[string]interface{}{"NodeInfo": []interface{}{
			map[string]interface{}{"NodeType": "Master", "NodeId": "rm-test"},
		}}}, true
	case "DescribeParameters":
		return map[string]interface{}{
			"RunningParameters": map[string]interface{}{"DBInstanceParameter": []interface{}{}},
			"ConfigParameters":  map[string]interface{}{"DBInstanceParameter": []interface{}{}},
		}, true
	case "DescribeHASwitchConfig":
		return map[string]interface{}{"HAConfig": "Disable", "ManualHATime": ""}, true
	case "DescribeHADiagnoseConfig":
		return map[string]interface{}{"TcpConnectionType": "proxy"}, true
	case "DescribeSecurityGroupConfiguration":
		return map[string]interface{}{"Items": map[string]interface{}{"EcsSecurityGroupRelation": []interface{}{}}}, true
	case "DescribeDBInstanceSSL":
		return map[string]interface{}{}, true
	case "DescribeInstanceLinkedWhitelistTemplate":
		return map[string]interface{}{"Data": map[string]interface{}{"Templates": []interface{}{}}}, true
	}
	return nil, false
}

// dbInstanceIpArraysOldStateValue builds the prior state an older provider
// version wrote: the whitelist block and its ownership record did not exist yet,
// so both attributes are absent instead of holding an empty value.
func dbInstanceIpArraysOldStateValue(t *testing.T, attributeTypes map[string]cty.Type) cty.Value {
	t.Helper()
	base := make(map[string]cty.Value, len(attributeTypes))
	for name, attributeType := range attributeTypes {
		base[name] = cty.NullVal(attributeType)
	}
	base["id"] = cty.StringVal("rm-test")
	base["engine"] = cty.StringVal("MySQL")
	base["engine_version"] = cty.StringVal("8.0")
	base["instance_type"] = cty.StringVal("rds.mysql.s2.large")
	base["instance_storage"] = cty.NumberIntVal(20)
	base["instance_charge_type"] = cty.StringVal("Postpaid")
	base["deletion_protection"] = cty.False
	return cty.ObjectVal(base)
}
