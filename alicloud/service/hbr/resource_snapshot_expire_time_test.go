package hbr_test

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/hbr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	fwvalidator "github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestUnitHbrSnapshotExpireTimeLifecycle(t *testing.T) {
	const completeTime = int64(1700000000)
	const secondsPerDay = int64(86400)
	requested := []int64{
		completeTime + 10*secondsPerDay + 3600,
		completeTime + 11*secondsPerDay + 7200,
		completeTime + 12*secondsPerDay + 1800,
		completeTime + 12*secondsPerDay,
	}
	effective := []int64{
		completeTime + 10*secondsPerDay,
		completeTime + 11*secondsPerDay,
		completeTime + 12*secondsPerDay,
		completeTime + 12*secondsPerDay,
	}
	var writes int32
	var currentExpire atomic.Int64
	var missing atomic.Bool
	currentExpire.Store(effective[0])
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		switch r.Form.Get("Action") {
		case "UpdateSnapshotExpireTime":
			call := int(atomic.AddInt32(&writes, 1))
			if call < 1 || call > len(requested) {
				t.Errorf("unexpected write %d", call)
				break
			}
			for key, want := range map[string]string{
				"VaultId": "v-1", "SnapshotId": "s-1", "SourceType": "CPFS",
				"ExpireTime": fmt.Sprint(requested[call-1]),
			} {
				if got := r.Form.Get(key); got != want {
					t.Errorf("write %d %s = %q, want %q", call, key, got, want)
				}
			}
			currentExpire.Store(effective[call-1])
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "200", "Success": true})
		case "ListSnapshots":
			for key, want := range map[string]string{
				"SourceType": "CPFS", "ProtectedResourceId": "pr-1", "VaultId": "v-1", "MaxResults": "50",
			} {
				if got := r.Form.Get(key); got != want {
					t.Errorf("%s = %q, want %q", key, got, want)
				}
			}
			snapshots := []map[string]interface{}{}
			if !missing.Load() {
				snapshots = append(snapshots, map[string]interface{}{
					"SnapshotId": "s-1", "VaultId": "v-1", "SourceType": "CPFS",
					"ExpireTime": currentExpire.Load(), "CompleteTime": completeTime,
				})
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Snapshots": snapshots})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	r := hbrSnapshotExpireUnitResource(t, client)
	resourceSchema, objectType := hbrSnapshotExpireUnitSchema(t, r)
	createPlan := hbrSnapshotExpireUnitValue(t, objectType, map[string]interface{}{
		"id": hbrSnapshotExpireUnknown{}, "complete_time": hbrSnapshotExpireUnknown{},
		"vault_id": "v-1", "snapshot_id": "s-1", "source_type": "CPFS", "protected_resource_id": "pr-1",
		"expire_time": requested[0],
	})
	createResp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: createPlan}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: createPlan}}, createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create diagnostics: %s", hbrSnapshotExpireDiagnostics(createResp.Diagnostics))
	}
	hbrSnapshotExpireAssertInt64(t, &createResp.State, "expire_time", requested[0])
	hbrSnapshotExpireAssertInt64(t, &createResp.State, "effective_expire_time", effective[0])
	hbrSnapshotExpireAssertInt64(t, &createResp.State, "complete_time", completeTime)

	stateRaw := createResp.State.Raw
	for index := 1; index < len(requested); index++ {
		planRaw := hbrSnapshotExpireUnitValue(t, objectType, map[string]interface{}{
			"id": hbrSnapshotExpireUnitId(), "vault_id": "v-1", "snapshot_id": "s-1", "source_type": "CPFS", "protected_resource_id": "pr-1",
			"expire_time": requested[index], "complete_time": completeTime,
		})
		updateResp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
		r.Update(context.Background(), fwresource.UpdateRequest{
			Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
			State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
		}, updateResp)
		if updateResp.Diagnostics.HasError() {
			t.Fatalf("update %d diagnostics: %s", index, hbrSnapshotExpireDiagnostics(updateResp.Diagnostics))
		}
		hbrSnapshotExpireAssertInt64(t, &updateResp.State, "expire_time", requested[index])
		hbrSnapshotExpireAssertInt64(t, &updateResp.State, "effective_expire_time", effective[index])
		stateRaw = updateResp.State.Raw
	}

	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("read diagnostics: %s", hbrSnapshotExpireDiagnostics(readResp.Diagnostics))
	}
	hbrSnapshotExpireAssertInt64(t, &readResp.State, "expire_time", requested[len(requested)-1])
	hbrSnapshotExpireAssertInt64(t, &readResp.State, "effective_expire_time", effective[len(effective)-1])

	currentExpire.Store(effective[len(effective)-1] + secondsPerDay)
	readResp = &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("external-drift read diagnostics: %s", hbrSnapshotExpireDiagnostics(readResp.Diagnostics))
	}
	hbrSnapshotExpireAssertInt64(t, &readResp.State, "expire_time", requested[len(requested)-1])
	hbrSnapshotExpireAssertInt64(t, &readResp.State, "effective_expire_time", effective[len(effective)-1]+secondsPerDay)
	stateRaw = readResp.State.Raw

	deleteResp := &fwresource.DeleteResponse{}
	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}, deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("delete diagnostics: %s", hbrSnapshotExpireDiagnostics(deleteResp.Diagnostics))
	}
	if got := atomic.LoadInt32(&writes); got != int32(len(requested)) {
		t.Fatalf("writes after no-op delete = %d, want %d", got, len(requested))
	}

	missing.Store(true)
	missingResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}, missingResp)
	if missingResp.Diagnostics.HasError() {
		t.Fatalf("missing-snapshot read diagnostics: %s", hbrSnapshotExpireDiagnostics(missingResp.Diagnostics))
	}
	if !missingResp.State.Raw.IsNull() {
		t.Fatal("a missing snapshot must remove the resource from state")
	}
	if got := atomic.LoadInt32(&writes); got != int32(len(requested)) {
		t.Fatalf("reads changed the write count to %d", got)
	}
}

func TestUnitHbrSnapshotExpireTimeReadDiscriminatesSnapshotIdentity(t *testing.T) {
	const completeTime = int64(1700000000)
	const targetExpireTime = completeTime + 12*86400

	t.Run("other object before target across pages", func(t *testing.T) {
		var requests atomic.Int32
		client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse request: %v", err)
			}
			if got := r.Form.Get("Action"); got != "ListSnapshots" {
				t.Errorf("unexpected Action %q", got)
			}
			switch call := requests.Add(1); call {
			case 1:
				if got := r.Form.Get("NextToken"); got != "" {
					t.Errorf("first NextToken = %q", got)
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"Snapshots": []map[string]interface{}{{
						"SnapshotId": "s-other", "VaultId": "v-1", "SourceType": "CPFS",
						"ExpireTime": completeTime + 30*86400, "CompleteTime": completeTime + 100,
					}},
					"NextToken": "page-2",
				})
			case 2:
				if got := r.Form.Get("NextToken"); got != "page-2" {
					t.Errorf("second NextToken = %q", got)
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"Snapshots": []map[string]interface{}{{
						"SnapshotId": "s-1", "VaultId": "v-1", "SourceType": "CPFS",
						"ExpireTime": targetExpireTime, "CompleteTime": completeTime,
					}},
				})
			default:
				t.Errorf("unexpected request %d", call)
			}
		})
		r := hbrSnapshotExpireUnitResource(t, client)
		resourceSchema, objectType := hbrSnapshotExpireUnitSchema(t, r)
		stateRaw := hbrSnapshotExpireUnitValue(t, objectType, map[string]interface{}{
			"id": hbrSnapshotExpireUnitId(), "vault_id": "v-1", "snapshot_id": "s-1", "source_type": "CPFS", "protected_resource_id": "pr-1",
			"expire_time": targetExpireTime + 3600, "effective_expire_time": targetExpireTime, "complete_time": completeTime,
		})
		response := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
		r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}, &response)
		if response.Diagnostics.HasError() {
			t.Fatalf("read diagnostics: %s", hbrSnapshotExpireDiagnostics(response.Diagnostics))
		}
		hbrSnapshotExpireAssertString(t, &response.State, "id", hbrSnapshotExpireUnitId())
		hbrSnapshotExpireAssertString(t, &response.State, "snapshot_id", "s-1")
		hbrSnapshotExpireAssertInt64(t, &response.State, "expire_time", targetExpireTime+3600)
		hbrSnapshotExpireAssertInt64(t, &response.State, "effective_expire_time", targetExpireTime)
		hbrSnapshotExpireAssertInt64(t, &response.State, "complete_time", completeTime)
		if got := requests.Load(); got != 2 {
			t.Fatalf("ListSnapshots requests = %d, want 2 pages", got)
		}
	})

	t.Run("target absent while another object remains", func(t *testing.T) {
		var requests atomic.Int32
		client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse request: %v", err)
			}
			if got := r.Form.Get("Action"); got != "ListSnapshots" {
				t.Errorf("unexpected Action %q", got)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"Snapshots": []map[string]interface{}{{
					"SnapshotId": "s-other", "VaultId": "v-1", "SourceType": "CPFS",
					"ExpireTime": completeTime + 30*86400, "CompleteTime": completeTime + 100,
				}},
			})
		})
		r := hbrSnapshotExpireUnitResource(t, client)
		resourceSchema, objectType := hbrSnapshotExpireUnitSchema(t, r)
		stateRaw := hbrSnapshotExpireUnitValue(t, objectType, map[string]interface{}{
			"id": hbrSnapshotExpireUnitId(), "vault_id": "v-1", "snapshot_id": "s-1", "source_type": "CPFS", "protected_resource_id": "pr-1",
			"expire_time": targetExpireTime + 3600, "effective_expire_time": targetExpireTime, "complete_time": completeTime,
		})
		response := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
		r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}, &response)
		if response.Diagnostics.HasError() {
			t.Fatalf("read diagnostics: %s", hbrSnapshotExpireDiagnostics(response.Diagnostics))
		}
		if !response.State.Raw.IsNull() {
			t.Fatal("target absence must remove its state instead of retaining or adopting the other snapshot")
		}
		if got := requests.Load(); got != 1 {
			t.Fatalf("ListSnapshots requests = %d, want 1", got)
		}
	})
}

func TestUnitHbrSnapshotExpireTimeSchemaAndReadPreservation(t *testing.T) {
	r := hbr.NewSnapshotExpireTimeResource()
	resourceSchema, objectType := hbrSnapshotExpireUnitSchema(t, r)
	sourceAttribute := resourceSchema.Attributes["source_type"].(fwschema.StringAttribute)
	for _, value := range []string{"NAS", "COMMON_FILE_SYSTEM", "CPFS", "ECS_FILE", "COMMON_NAS", "File", "OSS"} {
		response := fwvalidator.StringResponse{}
		for _, item := range sourceAttribute.Validators {
			item.ValidateString(context.Background(), fwvalidator.StringRequest{Path: path.Root("source_type"), ConfigValue: types.StringValue(value)}, &response)
		}
		if response.Diagnostics.HasError() {
			t.Fatalf("source_type %q was rejected: %v", value, response.Diagnostics)
		}
	}
	invalidResponse := fwvalidator.StringResponse{}
	for _, item := range sourceAttribute.Validators {
		item.ValidateString(context.Background(), fwvalidator.StringRequest{Path: path.Root("source_type"), ConfigValue: types.StringValue("UDM_ECS")}, &invalidResponse)
	}
	if !invalidResponse.Diagnostics.HasError() {
		t.Fatal("UDM_ECS must remain outside the ListSnapshots-supported source types")
	}
	expireAttribute := resourceSchema.Attributes["expire_time"].(fwschema.Int64Attribute)
	if !expireAttribute.Optional || !expireAttribute.Computed || expireAttribute.Required {
		t.Fatal("expire_time must accept and preserve the configured request value")
	}
	effectiveAttribute := resourceSchema.Attributes["effective_expire_time"].(fwschema.Int64Attribute)
	if !effectiveAttribute.Computed || effectiveAttribute.Optional || effectiveAttribute.Required {
		t.Fatal("effective_expire_time must be Computed-only")
	}
	for _, test := range []struct {
		value     int64
		wantError bool
	}{{value: -1, wantError: true}, {value: 0, wantError: true}, {value: 1}} {
		response := fwvalidator.Int64Response{}
		for _, item := range expireAttribute.Validators {
			item.ValidateInt64(context.Background(), fwvalidator.Int64Request{Path: path.Root("expire_time"), ConfigValue: types.Int64Value(test.value)}, &response)
		}
		if response.Diagnostics.HasError() != test.wantError {
			t.Fatalf("expire_time %d diagnostics = %v, wantError = %t", test.value, response.Diagnostics, test.wantError)
		}
	}
	validatable, ok := r.(fwresource.ResourceWithValidateConfig)
	if !ok {
		t.Fatalf("%T does not implement ResourceWithValidateConfig", r)
	}
	config := hbrSnapshotExpireUnitValue(t, objectType, map[string]interface{}{
		"vault_id": "v-1", "snapshot_id": "s-1", "source_type": "CPFS", "protected_resource_id": "pr-1",
	})
	validateResp := fwresource.ValidateConfigResponse{}
	validatable.ValidateConfig(context.Background(), fwresource.ValidateConfigRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: config}}, &validateResp)
	if !validateResp.Diagnostics.HasError() || !strings.Contains(hbrSnapshotExpireDiagnostics(validateResp.Diagnostics), "expire_time") {
		t.Fatalf("omitted expire_time diagnostics = %v", validateResp.Diagnostics)
	}

	for _, test := range []struct {
		name      string
		requested int64
		effective int64
	}{
		{name: "same effective day", requested: 1700000000 + 10*86400 + 3600, effective: 1700000000 + 10*86400},
		{name: "next effective day", requested: 1700000000 + 11*86400 + 2000, effective: 1700000000 + 11*86400},
		{name: "negative remainder rounds down", requested: 1700000000 + 11*86400 - 1, effective: 1700000000 + 10*86400},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				if r.Form.Get("Action") != "ListSnapshots" {
					t.Errorf("unexpected Action %q", r.Form.Get("Action"))
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"Snapshots": []map[string]interface{}{{"SnapshotId": "s-1", "VaultId": "v-1", "SourceType": "CPFS", "ExpireTime": test.effective, "CompleteTime": int64(1700000000)}},
				})
			})
			configured := hbrSnapshotExpireUnitResource(t, client)
			stateRaw := hbrSnapshotExpireUnitValue(t, objectType, map[string]interface{}{
				"id": hbrSnapshotExpireUnitId(), "vault_id": "v-1", "snapshot_id": "s-1", "source_type": "CPFS", "protected_resource_id": "pr-1",
				"expire_time": test.requested, "complete_time": int64(1700000000),
			})
			response := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
			configured.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}, &response)
			if response.Diagnostics.HasError() {
				t.Fatalf("read diagnostics: %s", hbrSnapshotExpireDiagnostics(response.Diagnostics))
			}
			hbrSnapshotExpireAssertInt64(t, &response.State, "expire_time", test.requested)
			hbrSnapshotExpireAssertInt64(t, &response.State, "effective_expire_time", test.effective)
		})
	}

	t.Run("no normalization hooks", func(t *testing.T) {
		if len(expireAttribute.PlanModifiers) != 0 {
			t.Fatal("expire_time must not have a plan modifier that rewrites the configured value")
		}
		if _, ok := r.(fwresource.ResourceWithModifyPlan); ok {
			t.Fatal("SnapshotExpireTime must not implement ModifyPlan for expiration normalization")
		}
	})

}

func TestUnitHbrSnapshotExpireTimeTimeoutOnlyUpdate(t *testing.T) {
	const completeTime = int64(1700000000)
	const configuredExpireTime = completeTime + 10*86400 + 3600
	const remoteExpireTime = completeTime + 12*86400
	var writes atomic.Int32
	var reads atomic.Int32
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		switch r.Form.Get("Action") {
		case "ListSnapshots":
			reads.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"Snapshots": []map[string]interface{}{{"SnapshotId": "s-1", "VaultId": "v-1", "SourceType": "CPFS", "ExpireTime": remoteExpireTime, "CompleteTime": completeTime}},
			})
		case "UpdateSnapshotExpireTime":
			writes.Add(1)
			t.Errorf("timeout-only update sent ExpireTime=%q", r.Form.Get("ExpireTime"))
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "200", "Success": true})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	r := hbrSnapshotExpireUnitResource(t, client)
	resourceSchema, objectType := hbrSnapshotExpireUnitSchema(t, r)
	timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts attribute type is %T", objectType.AttributeTypes["timeouts"])
	}
	stateRaw := hbrSnapshotExpireUnitValue(t, objectType, map[string]interface{}{
		"id": hbrSnapshotExpireUnitId(), "vault_id": "v-1", "snapshot_id": "s-1", "source_type": "CPFS", "protected_resource_id": "pr-1",
		"expire_time": configuredExpireTime, "effective_expire_time": configuredExpireTime, "complete_time": completeTime,
	})
	planRaw := hbrSnapshotExpireUnitValue(t, objectType, map[string]interface{}{
		"id": hbrSnapshotExpireUnitId(), "vault_id": "v-1", "snapshot_id": "s-1", "source_type": "CPFS", "protected_resource_id": "pr-1",
		"expire_time": configuredExpireTime, "effective_expire_time": configuredExpireTime, "complete_time": completeTime,
		"timeouts": tftypes.NewValue(timeoutsType, map[string]tftypes.Value{
			"create": tftypes.NewValue(tftypes.String, nil),
			"read":   tftypes.NewValue(tftypes.String, nil),
			"update": tftypes.NewValue(tftypes.String, "10m"),
		}),
	})
	response := fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
	}, &response)
	if response.Diagnostics.HasError() {
		t.Fatalf("timeout-only update diagnostics: %s", hbrSnapshotExpireDiagnostics(response.Diagnostics))
	}
	if got := writes.Load(); got != 0 {
		t.Fatalf("timeout-only update made %d expiration writes, want 0", got)
	}
	if got := reads.Load(); got != 1 {
		t.Fatalf("timeout-only update made %d reads, want 1", got)
	}
	hbrSnapshotExpireAssertInt64(t, &response.State, "expire_time", configuredExpireTime)
	hbrSnapshotExpireAssertInt64(t, &response.State, "effective_expire_time", remoteExpireTime)
	var updateTimeout types.String
	if diags := response.State.GetAttribute(context.Background(), path.Root("timeouts").AtName("update"), &updateTimeout); diags.HasError() {
		t.Fatalf("read updated timeout: %v", diags)
	}
	if updateTimeout.ValueString() != "10m" {
		t.Fatalf("update timeout = %q, want 10m", updateTimeout.ValueString())
	}
}

func TestUnitHbrSnapshotExpireTimeCreateReadbackFailure(t *testing.T) {
	var writes atomic.Int32
	var reads atomic.Int32
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		switch r.Form.Get("Action") {
		case "ListSnapshots":
			if reads.Add(1) == 1 {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"Snapshots": []map[string]interface{}{{"SnapshotId": "s-1", "VaultId": "v-1", "SourceType": "CPFS", "ExpireTime": int64(1700864000), "CompleteTime": int64(1700000000)}},
				})
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InjectedReadFailure", "Message": "injected ListSnapshots failure after a successful write"})
		case "UpdateSnapshotExpireTime":
			writes.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "200", "Success": true})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	r := hbrSnapshotExpireUnitResource(t, client)
	resourceSchema, objectType := hbrSnapshotExpireUnitSchema(t, r)
	plan := hbrSnapshotExpireUnitValue(t, objectType, map[string]interface{}{
		"id": hbrSnapshotExpireUnknown{}, "effective_expire_time": hbrSnapshotExpireUnknown{}, "complete_time": hbrSnapshotExpireUnknown{},
		"vault_id": "v-1", "snapshot_id": "s-1", "source_type": "CPFS", "protected_resource_id": "pr-1", "expire_time": int64(1700864000),
	})
	response := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}}, &response)
	diagnostics := hbrSnapshotExpireDiagnostics(response.Diagnostics)
	if !response.Diagnostics.HasError() || !strings.Contains(diagnostics, "after Create") || !strings.Contains(diagnostics, "InjectedReadFailure") {
		t.Fatalf("create readback-failure diagnostics = %s", diagnostics)
	}
	if got := writes.Load(); got != 1 {
		t.Fatalf("expiration writes = %d, want 1", got)
	}
	if got := reads.Load(); got != 2 {
		t.Fatalf("snapshot reads = %d, want pre-write and post-write reads", got)
	}
	if !response.State.Raw.IsKnown() {
		t.Fatal("create error response contains an unknown state object")
	}
	if !response.State.Raw.IsNull() {
		t.Fatal("create readback failure must not return a partial plan with unknown attributes")
	}
}

func TestUnitHbrSnapshotExpireTimeReplicationVaultError(t *testing.T) {
	var requests int32
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		switch r.Form.Get("Action") {
		case "ListSnapshots":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"Snapshots": []map[string]interface{}{{"SnapshotId": "s-replica", "VaultId": "r-1", "SourceType": "CPFS", "ExpireTime": int64(1700864000), "CompleteTime": int64(1700000000)}},
			})
		case "UpdateSnapshotExpireTime":
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"Code": "OperationNotSupportedForReplicationVault", "Message": "The running replication vault does not support this operation.",
			})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	r := hbrSnapshotExpireUnitResource(t, client)
	resourceSchema, objectType := hbrSnapshotExpireUnitSchema(t, r)
	plan := hbrSnapshotExpireUnitValue(t, objectType, map[string]interface{}{
		"id": hbrSnapshotExpireUnknown{}, "complete_time": hbrSnapshotExpireUnknown{},
		"vault_id": "r-1", "snapshot_id": "s-replica", "source_type": "CPFS", "protected_resource_id": "pr-1", "expire_time": int64(1800000000),
	})
	response := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}}, response)
	if !response.Diagnostics.HasError() || !strings.Contains(hbrSnapshotExpireDiagnostics(response.Diagnostics), "OperationNotSupportedForReplicationVault") {
		t.Fatalf("replication-vault diagnostics = %s", hbrSnapshotExpireDiagnostics(response.Diagnostics))
	}
	if got := atomic.LoadInt32(&requests); got != 2 {
		t.Fatalf("requests = %d, want one ListSnapshots read followed by one rejected write", got)
	}
}

func TestUnitHbrSnapshotExpireTimeImport(t *testing.T) {
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		for key, want := range map[string]string{
			"Action": "ListSnapshots", "SourceType": "CPFS", "ProtectedResourceId": "pr-1", "VaultId": "v-1",
		} {
			if got := r.Form.Get(key); got != want {
				t.Errorf("%s = %q, want %q", key, got, want)
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"Snapshots": []map[string]interface{}{{"SnapshotId": "s-1", "ExpireTime": int64(1700864000), "CompleteTime": int64(1700000000)}},
		})
	})
	r := hbrSnapshotExpireUnitResource(t, client)
	resourceSchema, objectType := hbrSnapshotExpireUnitSchema(t, r)
	importer := r.(fwresource.ResourceWithImportState)
	importResp := fwresource.ImportStateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
	importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: hbrSnapshotExpireUnitId()}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("import diagnostics: %v", importResp.Diagnostics)
	}
	readResp := &fwresource.ReadResponse{State: importResp.State}
	r.Read(context.Background(), fwresource.ReadRequest{State: importResp.State}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("import read diagnostics: %s", hbrSnapshotExpireDiagnostics(readResp.Diagnostics))
	}
	hbrSnapshotExpireAssertString(t, &readResp.State, "protected_resource_id", "pr-1")
	hbrSnapshotExpireAssertString(t, &readResp.State, "source_type", "CPFS")
	hbrSnapshotExpireAssertInt64(t, &readResp.State, "expire_time", 1700864000)
	hbrSnapshotExpireAssertInt64(t, &readResp.State, "effective_expire_time", 1700864000)

	for _, id := range []string{"", "v-1:s-1:CPFS", "v-1::CPFS:pr-1", "v-1:s-1:CPFS:pr-1:extra"} {
		response := fwresource.ImportStateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
		importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: id}, &response)
		if !response.Diagnostics.HasError() {
			t.Fatalf("invalid import ID %q was accepted", id)
		}
	}
}

func TestAccAliCloudHbrSnapshotExpireTime_basic(t *testing.T) {
	resourceId := "alicloud_hbr_snapshot_expire_time.default"
	var vaultId, snapshotId string
	var effectiveExpireTime int64
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []tfconfig.Region{"cn-shanghai"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccHbrSnapshotExpireTimeConfig(3650, 3600, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "source_type", "CPFS"),
					resource.TestCheckResourceAttrPair(resourceId, "snapshot_id", "terraform_data.snapshot_id", "output"),
					resource.TestCheckResourceAttrPair(resourceId, "complete_time", "terraform_data.complete_time", "output"),
					resource.TestCheckResourceAttrPair(resourceId, "expire_time", "terraform_data.requested", "output"),
					resource.TestCheckResourceAttrPair(resourceId, "effective_expire_time", "terraform_data.expected", "output"),
				),
			},
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceId, "expire_time", "terraform_data.requested", "output"),
					resource.TestCheckResourceAttrPair(resourceId, "effective_expire_time", "terraform_data.expected", "output"),
				),
			},
			{
				Config:             testAccHbrSnapshotExpireTimeConfig(3650, 3600, true),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"expire_time"},
				ImportStateCheck:        testAccHbrSnapshotExpireTimeImportCheck,
			},
			{
				Config: testAccHbrSnapshotExpireTimeConfig(3651, 7200, true),
				Check:  resource.TestCheckResourceAttrSet(resourceId, "expire_time"),
			},
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceId, "expire_time", "terraform_data.requested", "output"),
					resource.TestCheckResourceAttrPair(resourceId, "effective_expire_time", "terraform_data.expected", "output"),
				),
			},
			{
				Config:             testAccHbrSnapshotExpireTimeConfig(3651, 7200, true),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"expire_time"},
				ImportStateCheck:        testAccHbrSnapshotExpireTimeImportCheck,
			},
			{
				Config: testAccHbrSnapshotExpireTimeConfig(3653, 1800, true),
				Check:  resource.TestCheckResourceAttrSet(resourceId, "expire_time"),
			},
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceId, "expire_time", "terraform_data.requested", "output"),
					resource.TestCheckResourceAttrPair(resourceId, "effective_expire_time", "terraform_data.expected", "output"),
				),
			},
			{
				Config:             testAccHbrSnapshotExpireTimeConfig(3653, 1800, true),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"expire_time"},
				ImportStateCheck:        testAccHbrSnapshotExpireTimeImportCheck,
			},
			{
				Config: testAccHbrSnapshotExpireTimeConfig(3653, 0, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceId, "expire_time", "terraform_data.requested", "output"),
					resource.TestCheckResourceAttrPair(resourceId, "effective_expire_time", "terraform_data.expected", "output"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateCheck:  testAccHbrSnapshotExpireTimeImportCheck,
			},
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceId, "expire_time", "terraform_data.requested", "output"),
					resource.TestCheckResourceAttrPair(resourceId, "effective_expire_time", "terraform_data.expected", "output"),
				),
			},
			{
				Config:             testAccHbrSnapshotExpireTimeConfig(3653, 0, true),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				Config:      testAccHbrSnapshotExpireTimeConfigWithExpected(3652, 3653, 1800, true),
				ExpectError: regexp.MustCompile("BadRequest"),
			},
			{
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceId, "expire_time", "terraform_data.expected", "output"),
					resource.TestCheckResourceAttrPair(resourceId, "effective_expire_time", "terraform_data.expected", "output"),
				),
			},
			{
				Config: testAccHbrSnapshotExpireTimeConfig(3653, 0, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceId, "expire_time", "terraform_data.requested", "output"),
					resource.TestCheckResourceAttrPair(resourceId, "effective_expire_time", "terraform_data.expected", "output"),
					func(state *terraform.State) error {
						item, ok := state.RootModule().Resources[resourceId]
						if !ok {
							return fmt.Errorf("missing %s state before the out-of-band extension", resourceId)
						}
						vaultId = item.Primary.Attributes["vault_id"]
						snapshotId = item.Primary.Attributes["snapshot_id"]
						parsed, err := strconv.ParseInt(item.Primary.Attributes["effective_expire_time"], 10, 64)
						if err != nil {
							return fmt.Errorf("parse effective_expire_time before the out-of-band extension: %w", err)
						}
						effectiveExpireTime = parsed
						return nil
					},
				),
			},
			{
				Config:             testAccHbrSnapshotExpireTimeConfig(3653, 0, true),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				PreConfig: func() {
					testAccHbrSnapshotExpireTimeExtendRemotely(t, vaultId, snapshotId, effectiveExpireTime+86400)
				},
				Config: testAccHbrSnapshotExpireTimeTimeoutOnlyConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceId, "expire_time", "terraform_data.requested", "output"),
					resource.TestCheckResourceAttrPair(resourceId, "effective_expire_time", "terraform_data.expected", "output"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"expire_time", "timeouts"},
				ImportStateCheck:        testAccHbrSnapshotExpireTimeImportCheck,
			},
			{
				Config:             testAccHbrSnapshotExpireTimeTimeoutOnlyConfig(),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				Config: testAccHbrSnapshotExpireTimeConfigWithExpected(3653, 3654, 1800, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_hbr_protected_resource_snapshots.current", "snapshots.#", "1"),
					resource.TestCheckResourceAttrPair("data.alicloud_hbr_protected_resource_snapshots.current", "snapshots.0.expire_time", "terraform_data.expected", "output"),
				),
			},
		},
	})
}

func TestAccAliCloudHbrSnapshotExpireTime_replicationVault(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []tfconfig.Region{"cn-shanghai"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      testAccHbrSnapshotExpireTimeReplicationVaultConfig(),
				ExpectError: regexp.MustCompile("OperationNotSupportedForReplicationVault"),
			},
		},
	})
}

func testAccHbrSnapshotExpireTimeImportCheck(states []*terraform.InstanceState) error {
	if len(states) != 1 {
		return fmt.Errorf("expected 1 imported state, got %d", len(states))
	}
	attributes := states[0].Attributes
	if attributes["effective_expire_time"] == "" {
		return fmt.Errorf("effective_expire_time is empty after import")
	}
	if attributes["expire_time"] != attributes["effective_expire_time"] {
		return fmt.Errorf("import expire_time %q must initialize from effective_expire_time %q", attributes["expire_time"], attributes["effective_expire_time"])
	}
	return nil
}

func testAccHbrSnapshotExpireTimeDependence() string {
	return fmt.Sprintf(`
data "alicloud_nas_file_systems" "cpfs" {
  description_regex = "^%s$"
}

data "alicloud_hbr_protected_resources" "default" {
  source_type  = "CPFS"
  resource_id  = data.alicloud_nas_file_systems.cpfs.systems.0.id
  has_snapshot = true
}

data "alicloud_hbr_protected_resource_snapshots" "all" {
  source_type           = "CPFS"
  protected_resource_id = data.alicloud_hbr_protected_resources.default.resources.0.protected_resource_id
}
`, hbrCpfsSharedFixtureDescription)
}

func testAccHbrSnapshotExpireTimeConfig(retentionDays, offsetSeconds int64, managed bool) string {
	return testAccHbrSnapshotExpireTimeConfigWithExpected(retentionDays, retentionDays, offsetSeconds, managed)
}

func testAccHbrSnapshotExpireTimeConfigWithExpected(retentionDays, expectedDays, offsetSeconds int64, managed bool) string {
	config := testAccHbrSnapshotExpireTimeDependence() + fmt.Sprintf(`
locals {
  complete_snapshots = [
    for item in data.alicloud_hbr_protected_resource_snapshots.all.snapshots : item
    if item.status == "COMPLETE" && !startswith(item.vault_id, "r-")
  ]
  snapshot                 = local.complete_snapshots[0]
  baseline_retention_days  = max(3650, floor((local.snapshot.expire_time - local.snapshot.complete_time) / 86400))
  requested_retention_days = terraform_data.baseline_retention_days.output + %d - 3650
  expected_retention_days  = terraform_data.baseline_retention_days.output + %d - 3650
}

data "alicloud_hbr_protected_resource_snapshots" "current" {
  source_type           = "CPFS"
  protected_resource_id = data.alicloud_hbr_protected_resources.default.resources.0.protected_resource_id
  vault_id              = local.snapshot.vault_id
  ids                   = [local.snapshot.snapshot_id]
}

resource "terraform_data" "snapshot_id" {
  input = local.snapshot.snapshot_id
}

resource "terraform_data" "complete_time" {
  input = local.snapshot.complete_time
}

resource "terraform_data" "baseline_retention_days" {
  input = local.baseline_retention_days
  lifecycle {
    ignore_changes = [input]
  }
}

resource "terraform_data" "expected" {
  input = local.snapshot.complete_time + local.expected_retention_days*86400
}
`, retentionDays, expectedDays)
	if managed {
		config += fmt.Sprintf(`
resource "alicloud_hbr_snapshot_expire_time" "default" {
  vault_id             = local.snapshot.vault_id
  snapshot_id          = local.snapshot.snapshot_id
  source_type          = "CPFS"
  protected_resource_id = data.alicloud_hbr_protected_resources.default.resources.0.protected_resource_id
  expire_time           = local.snapshot.complete_time + local.requested_retention_days*86400 + %d
}

resource "terraform_data" "requested" {
  input = local.snapshot.complete_time + local.requested_retention_days*86400 + %d
}
`, offsetSeconds, offsetSeconds)
	}
	return config
}

func testAccHbrSnapshotExpireTimeTimeoutOnlyConfig() string {
	const resourceDeclaration = `resource "alicloud_hbr_snapshot_expire_time" "default" {`
	return strings.Replace(testAccHbrSnapshotExpireTimeConfigWithExpected(3653, 3654, 0, true), resourceDeclaration, resourceDeclaration+`
  timeouts {
    update = "10m"
  }
`, 1)
}

func testAccHbrSnapshotExpireTimeExtendRemotely(t *testing.T, vaultId, snapshotId string, expireTime int64) {
	t.Helper()
	if vaultId == "" || snapshotId == "" || expireTime <= 0 {
		t.Fatalf("invalid out-of-band target: vault_id=%q snapshot_id=%q expire_time=%d", vaultId, snapshotId, expireTime)
	}
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	response, err := client.RpcPost("hbr", "2017-09-08", "UpdateSnapshotExpireTime", nil, map[string]interface{}{
		"VaultId":    vaultId,
		"SnapshotId": snapshotId,
		"SourceType": "CPFS",
		"ExpireTime": expireTime,
	}, false)
	if err != nil {
		t.Fatalf("extending snapshot %s out of band: %v", snapshotId, err)
	}
	if success, ok := response["Success"].(bool); ok && !success {
		t.Fatalf("extending snapshot %s out of band failed: %v", snapshotId, response)
	}
}

func testAccHbrSnapshotExpireTimeReplicationVaultConfig() string {
	return testAccHbrSnapshotExpireTimeDependence() + `
locals {
  replication_snapshots = [
    for item in data.alicloud_hbr_protected_resource_snapshots.all.snapshots : item
    if item.status == "COMPLETE" && startswith(item.vault_id, "r-")
  ]
  snapshot = local.replication_snapshots[0]
}

resource "alicloud_hbr_snapshot_expire_time" "default" {
  vault_id              = local.snapshot.vault_id
  snapshot_id           = local.snapshot.snapshot_id
  source_type           = "CPFS"
  protected_resource_id = data.alicloud_hbr_protected_resources.default.resources.0.protected_resource_id
  expire_time           = local.snapshot.complete_time + 3650*86400 + 3600
}
`
}

func hbrSnapshotExpireUnitId() string {
	return "v-1:s-1:CPFS:pr-1"
}

type hbrSnapshotExpireUnknown struct{}

func hbrSnapshotExpireUnitResource(t *testing.T, client *tfclient.AliyunClient) fwresource.Resource {
	t.Helper()
	r := hbr.NewSnapshotExpireTimeResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement ResourceWithConfigure", r)
	}
	response := fwresource.ConfigureResponse{}
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &response)
	if response.Diagnostics.HasError() {
		t.Fatalf("configure diagnostics: %v", response.Diagnostics)
	}
	return r
}

func hbrSnapshotExpireUnitSchema(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Object) {
	t.Helper()
	response := fwresource.SchemaResponse{}
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &response)
	if response.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %v", response.Diagnostics)
	}
	objectType, ok := response.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T", response.Schema.Type().TerraformType(context.Background()))
	}
	return response.Schema, objectType
}

func hbrSnapshotExpireUnitValue(t *testing.T, objectType tftypes.Object, values map[string]interface{}) tftypes.Value {
	t.Helper()
	raw := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		raw[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range values {
		attributeType, ok := objectType.AttributeTypes[name]
		if !ok {
			t.Fatalf("attribute %q is not in the schema", name)
		}
		switch value := value.(type) {
		case hbrSnapshotExpireUnknown:
			raw[name] = tftypes.NewValue(attributeType, tftypes.UnknownValue)
		case tftypes.Value:
			raw[name] = value
		default:
			raw[name] = tftypes.NewValue(attributeType, value)
		}
	}
	return tftypes.NewValue(objectType, raw)
}

func hbrSnapshotExpireAssertInt64(t *testing.T, state *tfsdk.State, name string, expected int64) {
	t.Helper()
	var attributes map[string]tftypes.Value
	if err := state.Raw.As(&attributes); err != nil {
		t.Fatalf("read state object: %v", err)
	}
	attribute, ok := attributes[name]
	if !ok || !attribute.IsKnown() || attribute.IsNull() {
		t.Fatalf("state attribute %s is missing or unknown", name)
	}
	var number *big.Float
	if err := attribute.As(&number); err != nil {
		t.Fatalf("read numeric state attribute %s: %v", name, err)
	}
	actual, accuracy := number.Int64()
	if accuracy != big.Exact || actual != expected {
		t.Fatalf("%s = %s, want %d", name, number.String(), expected)
	}
}

func hbrSnapshotExpireAssertString(t *testing.T, state *tfsdk.State, name, expected string) {
	t.Helper()
	var value types.String
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("read state attribute %s: %v", name, diags)
	}
	if value.ValueString() != expected {
		t.Fatalf("%s = %q, want %q", name, value.ValueString(), expected)
	}
}

func hbrSnapshotExpireDiagnostics(diagnostics diag.Diagnostics) string {
	var builder strings.Builder
	for _, item := range diagnostics.Errors() {
		builder.WriteString(item.Summary())
		builder.WriteString(" ")
		builder.WriteString(item.Detail())
		builder.WriteString(" ")
	}
	return builder.String()
}
