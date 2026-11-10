package rds

import (
	"context"
	"encoding/json"
	"net/http"
	"sync/atomic"
	"testing"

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

// TestUnitAliCloudDBInstanceApplyWaitFailureKeepsOwnershipRecord drives the real
// resource Update through the SDK gRPC ApplyResourceChange path against an
// in-process RDS endpoint. The second group write is accepted and then the
// Running wait fails; the read-back must confirm that group and advance the
// ownership record while the apply still reports the real error. The next plan
// must accept the recovered state, whereas a state whose ownership record was
// not advanced is still refused.
func TestUnitAliCloudDBInstanceApplyWaitFailureKeepsOwnershipRecord(t *testing.T) {
	var officeIps atomic.Value
	officeIps.Store("10.10.10.0/24")
	var office2Ips atomic.Value
	office2Ips.Store("")
	var failWait int32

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
				office2Ips.Store(ips)
				atomic.StoreInt32(&failWait, 1)
			} else {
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
		map[string][]string{"office": {"10.10.10.0/24"}, "office2": {"10.10.20.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})
	config := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}, "office2": {"10.10.20.0/24"}}, nil)

	response, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:     "alicloud_db_instance",
		PriorState:   &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
		PlannedState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, planned, valueType)},
		Config:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	assert.True(t, diagnosticsHaveError(response.Diagnostics), "the Running wait error must surface as a diagnostic")
	assert.NotNil(t, response.NewState)
	newState, err := msgpack.Unmarshal(response.NewState.MsgPack, valueType)
	assert.NoError(t, err)

	managed := newState.GetAttr("db_instance_ip_arrays_managed")
	assert.False(t, managed.IsNull())
	assert.Equal(t, 2, managed.LengthInt(), "the group whose write was confirmed must be recorded")
	assert.Equal(t, "10.10.20.0/24", managed.Index(cty.StringVal("office2")).AsString())

	// The recovered state is accepted by the next plan: declaring one more group
	// does not refuse the resource's own confirmed group.
	configNext := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}, "office2": {"10.10.20.0/24"}, "office3": {"10.10.30.0/24"}}, nil)
	proposedNext := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}, "office2": {"10.10.20.0/24"}, "office3": {"10.10.30.0/24"}},
		map[string]string{"office": "10.10.10.0/24", "office2": "10.10.20.0/24"})
	planResponse, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, newState, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, proposedNext, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, configNext, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(planResponse.Diagnostics), "a recorded group must not be refused by the next plan")
	plannedValue, err := msgpack.Unmarshal(planResponse.PlannedState.MsgPack, valueType)
	assert.NoError(t, err)
	assert.Equal(t, 3, plannedValue.GetAttr("db_instance_ip_arrays").LengthInt())

	// Contrast: the same cloud state with an ownership record that was not
	// advanced must still be refused, which is the regression this test guards.
	// A computed attribute is planned from the prior state, so the proposed
	// state carries the unadvanced record.
	unadvanced := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}, "office2": {"10.10.20.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})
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

	// Recovery converges: the same configuration planned against the state the
	// failed apply left behind produces no refusal and no change to the
	// whitelist groups. Because the whitelist plan is empty Terraform does not
	// rewrite the groups, so this is the protocol-level form of "recovery apply
	// succeeds"; the full Update+Read cycle is covered by the acceptance suites.
	recoveredPlan := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}, "office2": {"10.10.20.0/24"}},
		map[string]string{"office": "10.10.10.0/24", "office2": "10.10.20.0/24"})
	configRecovered := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}, "office2": {"10.10.20.0/24"}}, nil)
	converged, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, newState, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, recoveredPlan, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, configRecovered, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(converged.Diagnostics), "the recovered configuration must plan without a refusal")
	convergedValue, err := msgpack.Unmarshal(converged.PlannedState.MsgPack, valueType)
	assert.NoError(t, err)
	// The synthetic prior state leaves unrelated computed attributes null, so
	// convergence is asserted on the whitelist attributes the update owns.
	for _, name := range []string{"db_instance_ip_arrays", "db_instance_ip_arrays_managed"} {
		assert.True(t, convergedValue.GetAttr(name).RawEquals(newState.GetAttr(name)), "the recovered configuration must not change %s", name)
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
	prior := dbInstanceIpArraysStateValue(t, attributeTypes, nil, nil)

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
