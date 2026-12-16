package polardb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	path "github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	tfsdk "github.com/hashicorp/terraform-plugin-framework/tfsdk"
	types "github.com/hashicorp/terraform-plugin-framework/types"
	tftypes "github.com/hashicorp/terraform-plugin-go/tftypes"
)

// networkChannelUnitResource configures the channel resource with a unit-test
// client so its Create can be exercised against the httptest server the client
// points at.
func networkChannelUnitResource(t *testing.T, client interface{}) fwresource.Resource {
	t.Helper()
	r := NewNetworkChannelResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement ResourceWithConfigure", r)
	}
	var resp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring resource: %v", resp.Diagnostics)
	}
	return r
}

// networkChannelResourceTestType returns the resource's schema and its
// tftypes object type, the pair the framework request values are built from.
func networkChannelResourceTestType(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Object) {
	t.Helper()
	var resp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", resp.Diagnostics)
	}
	objectType, ok := resp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema type is %T", resp.Schema.Type().TerraformType(context.Background()))
	}
	return resp.Schema, objectType
}

// networkChannelTestValue builds one object value for the schema with every
// attribute null and the supplied overrides applied.
func networkChannelTestValue(objectType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objectType, values)
}

// TestUnitPolarDBNetworkChannelWritePolicyClassification pins which failures
// the channel write policy retries on top of DefaultWritePolicy: the
// errs.OperationDeniedDBStatus refusals the rest of the package retries, with
// OperationDenied.DBClusterStatus deliberately excluded so Create's and
// Delete's outer loops keep owning the cluster-status-aware waiting.
func TestUnitPolarDBNetworkChannelWritePolicyClassification(t *testing.T) {
	sdkError := func(code string, status int) error {
		return tea.NewSDKError(map[string]interface{}{
			"code":       code,
			"statusCode": status,
			"message":    fmt.Sprintf("code: %d, %s request id: unit-test", status, code),
		})
	}
	for _, tc := range []struct {
		name string
		err  error
		want helper.RetryErrorClass
	}{
		{"lock_timeout_is_custom", sdkError("LockTimeout", 400), helper.RetryClassCustom},
		{"concurrent_task_is_custom", sdkError("ConcurrentTaskExceeded", 400), helper.RetryClassCustom},
		{"db_status_is_custom", sdkError("OperationDenied.DBStatus", 400), helper.RetryClassCustom},
		{"cluster_status_denied_is_not_custom", sdkError("OperationDenied.DBClusterStatus", 403), helper.RetryClassNonRetryable},
		{"cluster_missing_is_not_custom", sdkError("InvalidDBClusterId.NotFound", 404), helper.RetryClassNonRetryable},
		{"generic_5xx_keeps_default_class", sdkError("", 500), helper.RetryClassServer5xx},
	} {
		t.Run(tc.name, func(t *testing.T) {
			policy := networkChannelWritePolicy()
			if got := helper.ClassifyRetryError(tc.err, policy.ExtraRetryable); got != tc.want {
				t.Fatalf("classification = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestUnitPolarDBNetworkChannelCreateRetriesClusterRefusal pins the F-02
// regression: a write refused with one of the cluster-wide busy codes must be
// retried by the write policy instead of failing the create on the first
// attempt. The first CreateNetworkChannel answers LockTimeout; without the
// retry the create would stop there with an error and no state.
func TestUnitPolarDBNetworkChannelCreateRetriesClusterRefusal(t *testing.T) {
	var createCalls atomic.Int32
	client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "CreateNetworkChannel":
			if createCalls.Add(1) == 1 {
				// A decoded 4xx refusal: the service proved it did not apply
				// the write, so retrying it cannot double-create a channel.
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"Code":"LockTimeout","Message":"the cluster is busy","RequestId":"unit-test"}`))
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "unit-test"})
		case "DescribeNetworkChannel":
			// Absent before the write, present once the retried write landed.
			channels := []interface{}{}
			if createCalls.Load() >= 2 {
				channels = append(channels, map[string]interface{}{"ChannelName": "ch-one", "TargetPort": "5432"})
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": channels})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := networkChannelUnitResource(t, client)
	resourceSchema, objectType := networkChannelResourceTestType(t, r)
	base := map[string]tftypes.Value{
		"id":                   tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"db_cluster_id":        tftypes.NewValue(tftypes.String, "pc-source"),
		"channel_name":         tftypes.NewValue(tftypes.String, "ch-one"),
		"target_db_cluster_id": tftypes.NewValue(tftypes.String, "pc-target"),
	}
	plan := networkChannelTestValue(objectType, base)
	config := networkChannelTestValue(objectType, base)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("creating after a LockTimeout refusal: %v", resp.Diagnostics)
	}
	if got := createCalls.Load(); got != 2 {
		t.Fatalf("CreateNetworkChannel calls = %d, want 2 (the LockTimeout refusal must be retried by the write policy, not answered with a failed create)", got)
	}
	var id types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); diags.HasError() {
		t.Fatalf("reading state id: %v", diags)
	}
	if id.IsNull() || id.IsUnknown() || id.ValueString() != "pc-source:ch-one" {
		t.Fatalf("state id = %v, want the created channel pc-source:ch-one", id)
	}
}

// TestUnitPolarDBNetworkChannelUnconfirmedWriteKeepsIdentity pins the F-01
// regression: when CreateNetworkChannel's outcome is unknown (here a 5xx whose
// retries outlive the operation budget) and the reconcile window never shows
// the channel, the channel's identity must still be written to the state — the
// same retention the accepted write follows. The old branch only reported the
// error and returned, so the state kept the plan's unknown id and a channel
// the service may have created became an orphan.
func TestUnitPolarDBNetworkChannelUnconfirmedWriteKeepsIdentity(t *testing.T) {
	client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "CreateNetworkChannel":
			// A 5xx answer never proves the write was not applied, so the
			// create must treat its failure as an unconfirmed write.
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"Code":"InternalError","Message":"the outcome of the write is unknown","RequestId":"unit-test"}`))
		case "DescribeNetworkChannel":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{}})
		case "DescribeDBClusters":
			// Valid shape for the cluster reads; the operation context has
			// already ended by the time they run, so this answer only matters
			// if the code under test stops honouring that context.
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBCluster": []interface{}{}}})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := networkChannelUnitResource(t, client)
	resourceSchema, objectType := networkChannelResourceTestType(t, r)
	// A create budget of one second bounds the whole flow: the write retries
	// until the budget ends, and the reads that follow fail on the expired
	// context, which is the unconfirmed-write path being pinned.
	timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts attribute type is %T", objectType.AttributeTypes["timeouts"])
	}
	plan := networkChannelTestValue(objectType, map[string]tftypes.Value{
		"id":            tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"db_cluster_id": tftypes.NewValue(tftypes.String, "pc-source"),
		"channel_name":  tftypes.NewValue(tftypes.String, "ch-one"),
		"timeouts": tftypes.NewValue(timeoutsType, map[string]tftypes.Value{
			"create": tftypes.NewValue(tftypes.String, "1s"),
			"read":   tftypes.NewValue(tftypes.String, nil),
			"delete": tftypes.NewValue(tftypes.String, nil),
		}),
	})
	config := networkChannelTestValue(objectType, map[string]tftypes.Value{
		"db_cluster_id": tftypes.NewValue(tftypes.String, "pc-source"),
		"channel_name":  tftypes.NewValue(tftypes.String, "ch-one"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
	}, resp)
	message := fmt.Sprint(resp.Diagnostics)
	if !resp.Diagnostics.HasError() || !strings.Contains(message, "the result of CreateNetworkChannel is unknown") {
		t.Fatalf("diagnostics %v do not report the unconfirmed write", resp.Diagnostics)
	}
	if !strings.Contains(message, "The channel's identity is kept in state") {
		t.Fatalf("diagnostics %v do not explain the retained identity", resp.Diagnostics)
	}
	var id types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); diags.HasError() {
		t.Fatalf("reading state id: %v", diags)
	}
	if id.IsNull() || id.IsUnknown() || id.ValueString() != "pc-source:ch-one" {
		t.Fatalf("state id = %v, want the known identity pc-source:ch-one retained from the unconfirmed write", id)
	}
}

// TestUnitPolarDBNetworkChannelCreateNotesMatchesPlan pins the plan-versus-
// state contract of notes across every configuration shape the schema accepts.
// An explicitly configured empty string is a known plan value: the create
// request omits Notes (the API treats an empty notes as unset) and the service
// echoes the empty notes back, so the state must keep the empty string —
// writing null over it fails the apply's "Provider produced inconsistent
// result after apply" check and taints the resource. A plan value that is null
// or unknown (the argument left out, or an explicit null the Optional+Computed
// schema plans as unknown on create) still ends null, and a non-empty value is
// sent and kept even when the service echoes an empty answer. The refresh that
// follows the create keeps each state as it is, which is what makes the next
// plan empty instead of proposing a replacement.
func TestUnitPolarDBNetworkChannelCreateNotesMatchesPlan(t *testing.T) {
	for _, tc := range []struct {
		name        string
		planNotes   tftypes.Value
		configNotes tftypes.Value
		requestNote string
		wantNull    bool
		wantText    string
	}{
		{
			name:        "omitted_notes_stay_null",
			planNotes:   tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			configNotes: tftypes.NewValue(tftypes.String, nil),
			requestNote: "",
			wantNull:    true,
		},
		{
			name:        "explicit_null_notes_stay_null",
			planNotes:   tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			configNotes: tftypes.NewValue(tftypes.String, nil),
			requestNote: "",
			wantNull:    true,
		},
		{
			name:        "explicit_empty_string_is_kept",
			planNotes:   tftypes.NewValue(tftypes.String, ""),
			configNotes: tftypes.NewValue(tftypes.String, ""),
			requestNote: "",
			wantNull:    false,
			wantText:    "",
		},
		{
			name:        "non_empty_string_is_sent_and_kept",
			planNotes:   tftypes.NewValue(tftypes.String, "keep me"),
			configNotes: tftypes.NewValue(tftypes.String, "keep me"),
			requestNote: "keep me",
			wantNull:    false,
			wantText:    "keep me",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var createCalls atomic.Int32
			var requestNotes atomic.Value // string captured from the create request
			requestNotes.Store("")
			client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "CreateNetworkChannel":
					createCalls.Add(1)
					requestNotes.Store(r.Form.Get("Notes"))
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "unit-test"})
				case "DescribeNetworkChannel":
					// Absent before the write, present once the write landed,
					// and the service echoes the empty notes back.
					channels := []interface{}{}
					if createCalls.Load() >= 1 {
						channels = append(channels, map[string]interface{}{"ChannelName": "ch-one", "Notes": ""})
					}
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": channels})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := networkChannelUnitResource(t, client)
			resourceSchema, objectType := networkChannelResourceTestType(t, r)
			plan := networkChannelTestValue(objectType, map[string]tftypes.Value{
				"id":            tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
				"db_cluster_id": tftypes.NewValue(tftypes.String, "pc-source"),
				"channel_name":  tftypes.NewValue(tftypes.String, "ch-one"),
				"notes":         tc.planNotes,
			})
			config := networkChannelTestValue(objectType, map[string]tftypes.Value{
				"db_cluster_id": tftypes.NewValue(tftypes.String, "pc-source"),
				"channel_name":  tftypes.NewValue(tftypes.String, "ch-one"),
				"notes":         tc.configNotes,
			})
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
			r.Create(context.Background(), fwresource.CreateRequest{
				Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
				Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
			}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("creating with notes %q: %v", tc.name, resp.Diagnostics)
			}
			if got := requestNotes.Load().(string); got != tc.requestNote {
				t.Fatalf("create request Notes = %q, want %q", got, tc.requestNote)
			}
			var notes types.String
			if diags := resp.State.GetAttribute(context.Background(), path.Root("notes"), &notes); diags.HasError() {
				t.Fatalf("reading state notes: %v", diags)
			}
			if notes.IsUnknown() || tc.wantNull != notes.IsNull() || (!tc.wantNull && notes.ValueString() != tc.wantText) {
				t.Fatalf("state notes = %v, want %v (null=%v, text=%q)", notes, tc.name, tc.wantNull, tc.wantText)
			}
			// The refresh after the apply keeps the state, so the next plan is
			// empty instead of proposing a replacement.
			readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: resp.State.Raw.Copy()}}
			r.Read(context.Background(), fwresource.ReadRequest{State: readResp.State}, readResp)
			if readResp.Diagnostics.HasError() {
				t.Fatalf("refreshing after create: %v", readResp.Diagnostics)
			}
			var refreshed types.String
			if diags := readResp.State.GetAttribute(context.Background(), path.Root("notes"), &refreshed); diags.HasError() {
				t.Fatalf("reading refreshed notes: %v", diags)
			}
			if refreshed.IsUnknown() || tc.wantNull != refreshed.IsNull() || (!tc.wantNull && refreshed.ValueString() != tc.wantText) {
				t.Fatalf("refreshed notes = %v, want the same value the create wrote (null=%v, text=%q)", refreshed, tc.wantNull, tc.wantText)
			}
		})
	}
}

// TestUnitPolarDBNetworkChannelRefusedWriteDoesNotKeepIdentity pins the other
// side of F-01: a write the service explicitly refused is not reconciled and
// not written to the state, so a refused create cannot plant an identity the
// service never accepted.
func TestUnitPolarDBNetworkChannelRefusedWriteDoesNotKeepIdentity(t *testing.T) {
	var createCalls atomic.Int32
	client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "CreateNetworkChannel":
			createCalls.Add(1)
			// A decoded 4xx refusal outside the retryable family and outside
			// the cluster-status codes: the create fails without reconciliation.
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"Code":"Forbidden.RAM","Message":"access denied","RequestId":"unit-test"}`))
		case "DescribeNetworkChannel":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{}})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := networkChannelUnitResource(t, client)
	resourceSchema, objectType := networkChannelResourceTestType(t, r)
	base := map[string]tftypes.Value{
		"id":            tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"db_cluster_id": tftypes.NewValue(tftypes.String, "pc-source"),
		"channel_name":  tftypes.NewValue(tftypes.String, "ch-one"),
	}
	plan := networkChannelTestValue(objectType, base)
	config := networkChannelTestValue(objectType, base)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("a refused write was not reported as an error")
	}
	if got := createCalls.Load(); got != 1 {
		t.Fatalf("CreateNetworkChannel calls = %d, want 1 (a non-retryable refusal must not be retried)", got)
	}
	var id types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); diags.HasError() {
		t.Fatalf("reading state id: %v", diags)
	}
	if !id.IsUnknown() {
		t.Fatalf("state id = %v, want the plan's unknown id: a refused write must not keep an identity", id)
	}
}

// TestUnitPolarDBNetworkChannelBudgetExhaustedRefusalDoesNotKeepIdentity pins
// the review_6f3fc769 F-01 regression alongside the refused-write test above:
// the retryable refusals the write policy retries keep being answered until the
// call budget ends, and the retry loop then reports the bare context error.
// The service's final refusal still proves the write was not applied, so the
// create must fail without reconciling and without keeping an identity — the
// budget's exhaustion must not turn a proven refusal into an unknown write
// that plants a ghost identity the service never created.
func TestUnitPolarDBNetworkChannelBudgetExhaustedRefusalDoesNotKeepIdentity(t *testing.T) {
	previousBudget := networkChannelCallBudget
	networkChannelCallBudget = 250 * time.Millisecond
	t.Cleanup(func() {
		networkChannelCallBudget = previousBudget
	})
	client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "CreateNetworkChannel":
			// A retryable 4xx refusal the service keeps answering: the write
			// policy retries it until the call budget ends.
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"LockTimeout","Message":"lock timeout","RequestId":"unit-test"}`))
		case "DescribeNetworkChannel":
			// The preflight read before the write; the refusal must keep the
			// create from reaching any reconciliation read after it.
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{}})
		default:
			t.Errorf("unexpected action %q: a refused write is not reconciled", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := networkChannelUnitResource(t, client)
	resourceSchema, objectType := networkChannelResourceTestType(t, r)
	base := map[string]tftypes.Value{
		"id":            tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"db_cluster_id": tftypes.NewValue(tftypes.String, "pc-source"),
		"channel_name":  tftypes.NewValue(tftypes.String, "ch-one"),
	}
	plan := networkChannelTestValue(objectType, base)
	config := networkChannelTestValue(objectType, base)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("a write the service refused until the budget ended was not reported as an error")
	}
	var id types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); diags.HasError() {
		t.Fatalf("reading state id: %v", diags)
	}
	if !id.IsUnknown() {
		t.Fatalf("state id = %v, want the plan's unknown id: a budget-exhausted refusal must not keep an identity", id)
	}
}

// TestUnitPolarDBNetworkChannelUpdateAbsentReportsError pins the F-01
// regression: an update whose channel is gone must report an error and keep
// the prior state instead of emptying it. The framework's Update contract
// answers an emptied state with "Missing Resource State After Update", a
// provider-bug diagnostic that hides the absent channel behind a provider
// defect; removing the resource belongs to Read's absence settlement. The
// absence is corroborated: the name-filtered lookup answers empty while the
// unfiltered list reports the cluster's other channels, so the service
// positively reports the channel's absence.
func TestUnitPolarDBNetworkChannelUpdateAbsentReportsError(t *testing.T) {
	client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		if r.Form.Get("Action") == "DescribeDBClusters" {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBCluster": []interface{}{
				map[string]interface{}{"DBClusterId": "pc-source", "DBClusterStatus": "Running"},
			}}})
			return
		}
		// The filtered lookup finds nothing; the unfiltered list reports the
		// cluster's other channels, which corroborates the absence.
		if r.Form.Get("ChannelName") == "" {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{
				map[string]interface{}{"ChannelName": "ch-other", "TargetPort": "5432"},
			}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{}})
	})
	r := networkChannelUnitResource(t, client)
	resourceSchema, objectType := networkChannelResourceTestType(t, r)
	identity := map[string]tftypes.Value{
		"id":            tftypes.NewValue(tftypes.String, "pc-source:ch-one"),
		"db_cluster_id": tftypes.NewValue(tftypes.String, "pc-source"),
		"channel_name":  tftypes.NewValue(tftypes.String, "ch-one"),
	}
	plan := networkChannelTestValue(objectType, identity)
	state := networkChannelTestValue(objectType, identity)
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		State: tfsdk.State{Schema: resourceSchema, Raw: state},
	}, resp)
	message := fmt.Sprint(resp.Diagnostics)
	if !resp.Diagnostics.HasError() || !strings.Contains(message, "the channel is gone") {
		t.Fatalf("diagnostics %v do not report the absent channel", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("the update emptied the state: the framework would answer Missing Resource State After Update")
	}
	var id types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); diags.HasError() {
		t.Fatalf("reading state id: %v", diags)
	}
	if id.ValueString() != "pc-source:ch-one" {
		t.Fatalf("state id = %v, want the prior identity kept for Read's absence settlement", id)
	}
}

// TestUnitPolarDBNetworkChannelDeleteWaitsThroughMaintenance pins the F-03
// regression: the delete's confirming read must wait for the cluster to leave
// its maintenance window inside the lifecycle delete budget instead of failing
// on a confirm window of its own. The channel is gone while the cluster still
// answers Maintaining, the unfiltered list reports the cluster's other
// channels — the positive proof the absence needs — and the destroy succeeds
// within a short delete budget.
func TestUnitPolarDBNetworkChannelDeleteWaitsThroughMaintenance(t *testing.T) {
	previousClusterInterval, previousPollInterval := networkChannelClusterPollInterval, networkChannelPollInterval
	networkChannelClusterPollInterval, networkChannelPollInterval = 10*time.Millisecond, 10*time.Millisecond
	t.Cleanup(func() {
		networkChannelClusterPollInterval, networkChannelPollInterval = previousClusterInterval, previousPollInterval
	})
	var clusterReads atomic.Int32
	client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DeleteNetworkChannel":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "unit-test"})
		case "DescribeDBClusters":
			// The cluster runs its maintenance window first; the delete the
			// service accepted must keep converging through it.
			status := "Running"
			if clusterReads.Add(1) <= 2 {
				status = "Maintaining"
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBCluster": []interface{}{
				map[string]interface{}{"DBClusterId": "pc-source", "DBClusterStatus": status},
			}}})
		case "DescribeNetworkChannel":
			if r.Form.Get("ChannelName") == "" {
				// The unfiltered corroboration read reports the cluster's other
				// channels, which positively proves the deleted one is gone.
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{
					map[string]interface{}{"ChannelName": "ch-other"},
				}})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{}})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := networkChannelUnitResource(t, client)
	resourceSchema, objectType := networkChannelResourceTestType(t, r)
	timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts attribute type is %T", objectType.AttributeTypes["timeouts"])
	}
	state := networkChannelTestValue(objectType, map[string]tftypes.Value{
		"id":            tftypes.NewValue(tftypes.String, "pc-source:ch-one"),
		"db_cluster_id": tftypes.NewValue(tftypes.String, "pc-source"),
		"channel_name":  tftypes.NewValue(tftypes.String, "ch-one"),
		"timeouts": tftypes.NewValue(timeoutsType, map[string]tftypes.Value{
			"create": tftypes.NewValue(tftypes.String, nil),
			"read":   tftypes.NewValue(tftypes.String, nil),
			"delete": tftypes.NewValue(tftypes.String, "5s"),
		}),
	})
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: state}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("the delete must converge through the cluster's maintenance window within the delete budget: %v", resp.Diagnostics)
	}
}

// TestUnitPolarDBNetworkChannelDeleteConvergesOnTheHonestEmptyList pins the
// review_d3f50489 F-02 regression on the destroy path: deleting the cluster's
// only channel leaves an unfiltered list that honestly answers empty — the
// real service answered exactly that on 2026-12-16 (RequestId
// 01A27B32-F8A1-5BAF-B866-93E286DFD7C1) — so a delete the service accepted
// must complete on that answer instead of polling the whole delete budget
// away. A list that reports the cluster's other channels completes the same
// way, and a cluster that disappears during the confirmation takes the
// channel with it. A maintenance window that outlasts the delete budget fails
// the destroy and keeps the channel in state for a retry.
func TestUnitPolarDBNetworkChannelDeleteConvergesOnTheHonestEmptyList(t *testing.T) {
	previousClusterInterval, previousPollInterval := networkChannelClusterPollInterval, networkChannelPollInterval
	networkChannelClusterPollInterval, networkChannelPollInterval = 10*time.Millisecond, 10*time.Millisecond
	t.Cleanup(func() {
		networkChannelClusterPollInterval, networkChannelPollInterval = previousClusterInterval, previousPollInterval
	})
	for _, tc := range []struct {
		name        string
		clusterGone bool // DescribeNetworkChannel answers cluster-not-found
		reportOther bool // the unfiltered list reports the cluster's other channels
		maintaining bool // the cluster never leaves its maintenance window
		wantFailure bool
	}{
		{"honest_empty_list_completes", false, false, false, false},
		{"other_channels_reported_completes", false, true, false, false},
		{"cluster_disappears_during_confirmation", true, false, false, false},
		{"maintenance_window_outlasts_the_budget", false, false, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var deleteCalls atomic.Int32
			client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "DeleteNetworkChannel":
					deleteCalls.Add(1)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "unit-test"})
				case "DescribeDBClusters":
					status := "Running"
					if tc.maintaining {
						status = "Maintaining"
					}
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBCluster": []interface{}{
						map[string]interface{}{"DBClusterId": "pc-source", "DBClusterStatus": status},
					}}})
				case "DescribeNetworkChannel":
					if tc.clusterGone {
						// The owning cluster disappeared, which takes the
						// channel with it.
						w.WriteHeader(http.StatusNotFound)
						_, _ = w.Write([]byte(`{"Code":"InvalidDBClusterId.NotFound","Message":"the cluster no longer exists","RequestId":"unit-test"}`))
						return
					}
					if r.Form.Get("ChannelName") == "" && tc.reportOther {
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{
							map[string]interface{}{"ChannelName": "ch-other"},
						}})
						return
					}
					// Both the filtered lookup and the honest-empty cases'
					// unfiltered list answer empty: the only channel is gone
					// and the service reports the cluster holds none.
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{}})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := networkChannelUnitResource(t, client)
			resourceSchema, objectType := networkChannelResourceTestType(t, r)
			timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
			if !ok {
				t.Fatalf("timeouts attribute type is %T", objectType.AttributeTypes["timeouts"])
			}
			state := networkChannelTestValue(objectType, map[string]tftypes.Value{
				"id":            tftypes.NewValue(tftypes.String, "pc-source:ch-one"),
				"db_cluster_id": tftypes.NewValue(tftypes.String, "pc-source"),
				"channel_name":  tftypes.NewValue(tftypes.String, "ch-one"),
				"timeouts": tftypes.NewValue(timeoutsType, map[string]tftypes.Value{
					"create": tftypes.NewValue(tftypes.String, nil),
					"read":   tftypes.NewValue(tftypes.String, nil),
					"delete": tftypes.NewValue(tftypes.String, "300ms"),
				}),
			})
			resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
			r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: state}}, resp)
			if got := deleteCalls.Load(); got != 1 {
				t.Fatalf("DeleteNetworkChannel calls = %d, want 1", got)
			}
			if tc.wantFailure {
				if !resp.Diagnostics.HasError() {
					t.Fatal("the destroy reported completion although the cluster never became operable again")
				}
				if message := fmt.Sprint(resp.Diagnostics); !strings.Contains(message, "is not operable") {
					t.Fatalf("diagnostics %v do not disclose the unsettled cluster status", resp.Diagnostics)
				}
				return
			}
			if resp.Diagnostics.HasError() {
				t.Fatalf("the settled absence must complete the destroy: %v", resp.Diagnostics)
			}
		})
	}
}

// TestUnitPolarDBNetworkChannelRefusedDeleteWithoutAbsenceKeepsTheFailure pins
// the delete's refused-write branch: a delete the service kept refusing until
// the call budget ended — the final refusal proves it was not applied — only
// reports success when the channel's absence is settled (a previous attempt or
// an outside actor removed it and the Running cluster's channel list says so,
// including the honest empty list of a cluster that held only this channel);
// a channel the confirming read still reports keeps the refusal's own failure
// instead of completing the destroy.
func TestUnitPolarDBNetworkChannelRefusedDeleteWithoutAbsenceKeepsTheFailure(t *testing.T) {
	previousBudget := networkChannelCallBudget
	networkChannelCallBudget = 250 * time.Millisecond
	previousClusterInterval, previousPollInterval := networkChannelClusterPollInterval, networkChannelPollInterval
	networkChannelClusterPollInterval, networkChannelPollInterval = 10*time.Millisecond, 10*time.Millisecond
	t.Cleanup(func() {
		networkChannelCallBudget = previousBudget
		networkChannelClusterPollInterval, networkChannelPollInterval = previousClusterInterval, previousPollInterval
	})
	for _, tc := range []struct {
		name        string
		listChannel bool // the filtered lookup still reports the channel
		wantFailure bool
	}{
		{"honest_empty_list_completes", false, false},
		{"channel_still_listed_keeps_the_refusal", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "DeleteNetworkChannel":
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"Code":"LockTimeout","Message":"lock timeout","RequestId":"unit-test"}`))
				case "DescribeDBClusters":
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBCluster": []interface{}{
						map[string]interface{}{"DBClusterId": "pc-source", "DBClusterStatus": "Running"},
					}}})
				case "DescribeNetworkChannel":
					if r.Form.Get("ChannelName") != "" && tc.listChannel {
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{
							map[string]interface{}{"ChannelName": "ch-one", "TargetPort": "5432"},
						}})
						return
					}
					// The unfiltered list of the honest-empty case: the only
					// channel is gone and the service says so.
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{}})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := networkChannelUnitResource(t, client)
			resourceSchema, objectType := networkChannelResourceTestType(t, r)
			timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
			if !ok {
				t.Fatalf("timeouts attribute type is %T", objectType.AttributeTypes["timeouts"])
			}
			state := networkChannelTestValue(objectType, map[string]tftypes.Value{
				"id":            tftypes.NewValue(tftypes.String, "pc-source:ch-one"),
				"db_cluster_id": tftypes.NewValue(tftypes.String, "pc-source"),
				"channel_name":  tftypes.NewValue(tftypes.String, "ch-one"),
				"timeouts": tftypes.NewValue(timeoutsType, map[string]tftypes.Value{
					"create": tftypes.NewValue(tftypes.String, nil),
					"read":   tftypes.NewValue(tftypes.String, nil),
					"delete": tftypes.NewValue(tftypes.String, "5s"),
				}),
			})
			resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
			r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: state}}, resp)
			if !tc.wantFailure {
				// The refusal proved the write was not applied, and the Running
				// cluster's channel list reports the channel gone — an earlier
				// attempt or an outside actor removed it — so the end state the
				// destroy wants is already reached.
				if resp.Diagnostics.HasError() {
					t.Fatalf("a refusal whose absence is settled must complete the destroy: %v", resp.Diagnostics)
				}
				return
			}
			if !resp.Diagnostics.HasError() {
				t.Fatal("the destroy reported completion although the refusal proved the write was not applied and the channel is still listed")
			}
			if message := fmt.Sprint(resp.Diagnostics); !strings.Contains(message, "the final refusal still proves it was not applied") {
				t.Fatalf("diagnostics %v do not carry the refused write's own failure", resp.Diagnostics)
			}
		})
	}
}

// TestUnitPolarDBNetworkChannelImportReadSettlesAbsence pins the F-01 and
// F-04 regressions: the read of an imported identity must not remove the
// resource on one empty answer while the cluster is not operable — the removal
// needs the service to settle the absence. A channel the settle read shows
// keeps the imported identity in the state; an empty answer after the cluster
// became operable removes the resource: the unfiltered list either reports the
// cluster's other channels or honestly answers empty (the cluster held only
// this channel and it is gone, review_d3f50489 F-02).
func TestUnitPolarDBNetworkChannelImportReadSettlesAbsence(t *testing.T) {
	previousClusterInterval := networkChannelClusterPollInterval
	networkChannelClusterPollInterval = 10 * time.Millisecond
	t.Cleanup(func() {
		networkChannelClusterPollInterval = previousClusterInterval
	})
	for _, tc := range []struct {
		name             string
		channelAppearsAt int32 // 0 means the channel never appears
		reportOthers     bool  // the unfiltered list reports the cluster's other channels
		wantRemoved      bool
	}{
		{"channel_appears_during_window", 4, true, false},
		{"channel_never_appears_and_reported", 0, true, true},
		{"honest_empty_list_settles_the_absence", 0, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var clusterReads, channelReads atomic.Int32
			client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "DescribeDBClusters":
					status := "Running"
					if clusterReads.Add(1) <= 2 {
						status = "Maintaining"
					}
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBCluster": []interface{}{
						map[string]interface{}{"DBClusterId": "pc-source", "DBClusterStatus": status},
					}}})
				case "DescribeNetworkChannel":
					if r.Form.Get("ChannelName") == "" {
						// The corroboration read over the cluster's whole
						// channel list.
						channels := []interface{}{}
						if tc.reportOthers {
							channels = append(channels, map[string]interface{}{"ChannelName": "ch-other", "TargetPort": "5432"})
						}
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": channels})
						return
					}
					channels := []interface{}{}
					if tc.channelAppearsAt > 0 && channelReads.Add(1) >= tc.channelAppearsAt {
						channels = append(channels, map[string]interface{}{"ChannelName": "ch-one", "TargetPort": "5432"})
					}
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": channels})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := networkChannelUnitResource(t, client)
			resourceSchema, objectType := networkChannelResourceTestType(t, r)
			// The imported state carries only the ID.
			state := networkChannelTestValue(objectType, map[string]tftypes.Value{
				"id": tftypes.NewValue(tftypes.String, "pc-source:ch-one"),
			})
			readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
			r.Read(context.Background(), fwresource.ReadRequest{State: readResp.State}, readResp)
			if readResp.Diagnostics.HasError() {
				t.Fatalf("reading an import whose channel is still hidden: %v", readResp.Diagnostics)
			}
			if tc.wantRemoved {
				if !readResp.State.Raw.IsNull() {
					t.Fatal("the read kept the imported identity although the service corroborated the channel's absence")
				}
				return
			}
			if readResp.State.Raw.IsNull() {
				t.Fatal("the read removed the imported identity on an empty answer the service did not corroborate")
			}
			var id types.String
			if diags := readResp.State.GetAttribute(context.Background(), path.Root("id"), &id); diags.HasError() {
				t.Fatalf("reading state id: %v", diags)
			}
			if id.ValueString() != "pc-source:ch-one" {
				t.Fatalf("state id = %v, want the imported identity kept", id)
			}
		})
	}
}

// TestUnitPolarDBNetworkChannelImportReadBackfillsVpcFromId pins the F-05
// regression: the import ID can carry the VPC the service does not echo for
// every channel, and the read must backfill that segment into the state —
// a configuration that sets the same vpc_id would otherwise plan a
// replacement right after the import. An ID without the segment leaves the
// attribute alone.
func TestUnitPolarDBNetworkChannelImportReadBackfillsVpcFromId(t *testing.T) {
	for _, tc := range []struct {
		name    string
		id      string
		wantVpc string // "" means the attribute stays null
	}{
		{"three_segment_id_backfills", "pc-source:ch-one:vpc-unit", "vpc-unit"},
		{"two_segment_id_leaves_null", "pc-source:ch-one", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "DescribeNetworkChannel":
					// The service does not echo VpcId for every channel.
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{
						map[string]interface{}{"ChannelName": "ch-one", "TargetPort": "5432"},
					}})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := networkChannelUnitResource(t, client)
			resourceSchema, objectType := networkChannelResourceTestType(t, r)
			state := networkChannelTestValue(objectType, map[string]tftypes.Value{
				"id": tftypes.NewValue(tftypes.String, tc.id),
			})
			readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
			r.Read(context.Background(), fwresource.ReadRequest{State: readResp.State}, readResp)
			if readResp.Diagnostics.HasError() {
				t.Fatalf("reading the imported channel: %v", readResp.Diagnostics)
			}
			var id types.String
			if diags := readResp.State.GetAttribute(context.Background(), path.Root("id"), &id); diags.HasError() {
				t.Fatalf("reading state id: %v", diags)
			}
			if id.ValueString() != tc.id {
				t.Fatalf("state id = %v, want the imported ID %q kept", id, tc.id)
			}
			var vpc types.String
			if diags := readResp.State.GetAttribute(context.Background(), path.Root("vpc_id"), &vpc); diags.HasError() {
				t.Fatalf("reading state vpc_id: %v", diags)
			}
			if tc.wantVpc == "" {
				if !vpc.IsNull() {
					t.Fatalf("state vpc_id = %v, want null: an ID without the VPC segment leaves the attribute alone", vpc)
				}
			} else if vpc.IsNull() || vpc.ValueString() != tc.wantVpc {
				t.Fatalf("state vpc_id = %v, want the ID's VPC segment %q backfilled", vpc, tc.wantVpc)
			}
		})
	}
}

// TestUnitPolarDBNetworkChannelReadBackfillsComputedEchoes pins the F-04
// regression: the computed read-only attributes eni_id, target_type and
// region_id are backfilled from the DescribeNetworkChannel echo through
// networkChannelStateFromObject, and no test at any layer touched that
// mapping — the ACC side is gated by the fresh cluster's maintenance window,
// which keeps those echoes empty for the whole case. A broken echo field name
// or mapping would otherwise surface in no test. An answer that echoes the
// fields backfills each value; an answer that leaves eni_id and target_type
// empty keeps them null, while region_id falls back to the query region the
// flattener itself stamps on every channel of the queried scope.
func TestUnitPolarDBNetworkChannelReadBackfillsComputedEchoes(t *testing.T) {
	for _, tc := range []struct {
		name         string
		eniID        string
		targetType   string
		regionID     string
		wantEni      string // "" means the attribute stays null
		wantTarget   string // "" means the attribute stays null
		wantRegionID string // never empty: the flattener stamps the query region
	}{
		{"echoed_fields_backfill", "eni-unit", "Cluster", "cn-beijing", "eni-unit", "Cluster", "cn-beijing"},
		{"absent_computed_echoes_stay_null", "", "", "", "", "", "cn-beijing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			channel := map[string]interface{}{"ChannelName": "ch-one", "TargetPort": "5432"}
			if tc.eniID != "" {
				channel["EniId"] = tc.eniID
			}
			if tc.targetType != "" {
				channel["TargetType"] = tc.targetType
			}
			if tc.regionID != "" {
				channel["RegionId"] = tc.regionID
			}
			client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "DescribeNetworkChannel":
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{channel}})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := networkChannelUnitResource(t, client)
			resourceSchema, objectType := networkChannelResourceTestType(t, r)
			state := networkChannelTestValue(objectType, map[string]tftypes.Value{
				"id": tftypes.NewValue(tftypes.String, "pc-source:ch-one"),
			})
			readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
			r.Read(context.Background(), fwresource.ReadRequest{State: readResp.State}, readResp)
			if readResp.Diagnostics.HasError() {
				t.Fatalf("reading the imported channel: %v", readResp.Diagnostics)
			}
			for name, want := range map[string]string{"eni_id": tc.wantEni, "target_type": tc.wantTarget, "region_id": tc.wantRegionID} {
				var value types.String
				if diags := readResp.State.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
					t.Fatalf("reading state %s: %v", name, diags)
				}
				if want == "" {
					if !value.IsNull() {
						t.Fatalf("state %s = %v, want null: an absent computed echo leaves the attribute null", name, value)
					}
					continue
				}
				if value.IsNull() || value.ValueString() != want {
					t.Fatalf("state %s = %v, want the echo %q backfilled from the answer", name, value, want)
				}
			}
		})
	}
}

// TestUnitPolarDBNetworkChannelUnconfirmedWriteWithFailedPreflightKeepsIdentity
// pins the F-06 regression: when the preflight read failed and the create's
// outcome is unknown, the reconcile still runs and a channel it shows is
// adopted with its identity kept in state. The preflight failure only makes
// the attribution uncertain — the old branch reported an error without state
// and left the service-side channel an orphan a retry could only reach
// through a manual import after its own preflight refusal.
func TestUnitPolarDBNetworkChannelUnconfirmedWriteWithFailedPreflightKeepsIdentity(t *testing.T) {
	// A zero 5xx retry budget makes the failed create surface on its first
	// attempt, so the operation budget is still alive for the reconcile that
	// follows.
	t.Setenv(helper.EnvRetryMax5xx, "0")
	var describeCalls atomic.Int32
	client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "CreateNetworkChannel":
			// A 5xx answer never proves the write was not applied, so the
			// create must treat its failure as an unconfirmed write.
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"Code":"InternalError","Message":"the outcome of the write is unknown","RequestId":"unit-test"}`))
		case "DescribeNetworkChannel":
			if describeCalls.Add(1) == 1 {
				// The preflight read fails with a decoded refusal, so the
				// channels the cluster held before the write are unknown.
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(`{"Code":"Forbidden.RAM","Message":"access denied","RequestId":"unit-test"}`))
				return
			}
			// The reconcile the unconfirmed write triggers shows the channel.
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{
				map[string]interface{}{"ChannelName": "ch-one", "TargetPort": "5432"},
			}})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := networkChannelUnitResource(t, client)
	resourceSchema, objectType := networkChannelResourceTestType(t, r)
	base := map[string]tftypes.Value{
		"id":                   tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"db_cluster_id":        tftypes.NewValue(tftypes.String, "pc-source"),
		"channel_name":         tftypes.NewValue(tftypes.String, "ch-one"),
		"target_db_cluster_id": tftypes.NewValue(tftypes.String, "pc-target"),
	}
	plan := networkChannelTestValue(objectType, base)
	config := networkChannelTestValue(objectType, base)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("the unconfirmed write with a failed preflight must be reconciled instead of failed: %v", resp.Diagnostics)
	}
	message := fmt.Sprint(resp.Diagnostics)
	if !strings.Contains(message, "reconciled an unconfirmed result") || !strings.Contains(message, "may have existed before the call") {
		t.Fatalf("diagnostics %v do not disclose the uncertain attribution of the reconciled channel", resp.Diagnostics)
	}
	var id types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); diags.HasError() {
		t.Fatalf("reading state id: %v", diags)
	}
	if id.IsNull() || id.IsUnknown() || id.ValueString() != "pc-source:ch-one" {
		t.Fatalf("state id = %v, want the reconciled channel pc-source:ch-one kept in state", id)
	}
}

// TestUnitPolarDBNetworkChannelNotSentCreateFailsWithoutIdentity pins the
// review_50c52c95 F-04 regression: a create whose lifecycle context ended
// before the request left the client is a definite failure — the sentinel
// proves the server was never called — so it must not enter the
// unconfirmed-write reconciliation that plants the channel's identity in the
// state and taints the resource.
func TestUnitPolarDBNetworkChannelNotSentCreateFailsWithoutIdentity(t *testing.T) {
	var createCalls atomic.Int32
	client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "CreateNetworkChannel":
			createCalls.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "unit-test"})
		case "DescribeNetworkChannel":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{}})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := networkChannelUnitResource(t, client)
	resourceSchema, objectType := networkChannelResourceTestType(t, r)
	timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts attribute type is %T", objectType.AttributeTypes["timeouts"])
	}
	base := map[string]tftypes.Value{
		"id":                   tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"db_cluster_id":        tftypes.NewValue(tftypes.String, "pc-source"),
		"channel_name":         tftypes.NewValue(tftypes.String, "ch-one"),
		"target_db_cluster_id": tftypes.NewValue(tftypes.String, "pc-target"),
	}
	timeouts := map[string]tftypes.Value{
		"create": tftypes.NewValue(tftypes.String, "0s"),
		"read":   tftypes.NewValue(tftypes.String, nil),
		"delete": tftypes.NewValue(tftypes.String, nil),
	}
	plan := networkChannelTestValue(objectType, func() map[string]tftypes.Value {
		withTimeouts := make(map[string]tftypes.Value, len(base))
		for name, value := range base {
			withTimeouts[name] = value
		}
		withTimeouts["timeouts"] = tftypes.NewValue(timeoutsType, timeouts)
		return withTimeouts
	}())
	config := networkChannelTestValue(objectType, base)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
	// A zero create budget ends the operation context before any transport
	// begins, so the create is provably unsent instead of an unknown outcome.
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
	}, resp)
	message := fmt.Sprint(resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		t.Fatal("an unsent create was not reported as an error")
	}
	if strings.Contains(message, "the result of CreateNetworkChannel is unknown") {
		t.Fatalf("diagnostics %v reconcile an unsent create: the sentinel proves the request never reached the service", resp.Diagnostics)
	}
	if !strings.Contains(message, "was not sent") {
		t.Fatalf("diagnostics %v do not disclose that the request was not sent", resp.Diagnostics)
	}
	if got := createCalls.Load(); got != 0 {
		t.Fatalf("CreateNetworkChannel calls = %d, want 0 (the context ended before the transport began)", got)
	}
	var id types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); diags.HasError() {
		t.Fatalf("reading state id: %v", diags)
	}
	if !id.IsUnknown() {
		t.Fatalf("state id = %v, want the plan's unknown id: an unsent create must not plant an identity", id)
	}
}

// TestUnitPolarDBNetworkChannelDeleteScopesWithStateVpc pins the
// review_5f0b14af F-01 regression: the delete and its confirming read must use
// the same identity domain the read resolves with. A two-segment ID whose
// state carries the vpc_id the service assigned and echoed scopes the
// DeleteNetworkChannel request and the deletion confirmation read with that
// VPC; without the scope, a same-named channel of another VPC on the same
// cluster could be deleted or confirmed instead. A three-segment ID keeps
// owning the scope, and a state with no VPC stays unscoped.
func TestUnitPolarDBNetworkChannelDeleteScopesWithStateVpc(t *testing.T) {
	previousClusterInterval, previousPollInterval := networkChannelClusterPollInterval, networkChannelPollInterval
	networkChannelClusterPollInterval, networkChannelPollInterval = 10*time.Millisecond, 10*time.Millisecond
	t.Cleanup(func() {
		networkChannelClusterPollInterval, networkChannelPollInterval = previousClusterInterval, previousPollInterval
	})
	for _, tc := range []struct {
		name     string
		id       string
		stateVpc string // "" leaves the attribute null
		wantVpc  string
	}{
		{"two_segment_id_uses_state_vpc", "pc-source:ch-one", "vpc-A", "vpc-A"},
		{"three_segment_id_owns_the_scope", "pc-source:ch-one:vpc-B", "vpc-A", "vpc-B"},
		{"no_vpc_anywhere_stays_unscoped", "pc-source:ch-one", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var deleteVpc, describeVpc atomic.Value
			deleteVpc.Store("<unset>")
			describeVpc.Store("<unset>")
			var describeCalls atomic.Int32
			client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "DeleteNetworkChannel":
					deleteVpc.Store(r.Form.Get("VpcId"))
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "unit-test"})
				case "DescribeDBClusters":
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBCluster": []interface{}{
						map[string]interface{}{"DBClusterId": "pc-source", "DBClusterStatus": "Running"},
					}}})
				case "DescribeNetworkChannel":
					describeCalls.Add(1)
					describeVpc.Store(r.Form.Get("VpcId"))
					if r.Form.Get("ChannelName") == "" {
						// The unfiltered corroboration read reports the
						// cluster's other channels, which positively proves the
						// deleted one is gone.
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{
							map[string]interface{}{"ChannelName": "ch-other"},
						}})
						return
					}
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{}})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := networkChannelUnitResource(t, client)
			resourceSchema, objectType := networkChannelResourceTestType(t, r)
			overrides := map[string]tftypes.Value{
				"id":            tftypes.NewValue(tftypes.String, tc.id),
				"db_cluster_id": tftypes.NewValue(tftypes.String, "pc-source"),
				"channel_name":  tftypes.NewValue(tftypes.String, "ch-one"),
			}
			if tc.stateVpc != "" {
				overrides["vpc_id"] = tftypes.NewValue(tftypes.String, tc.stateVpc)
			}
			state := networkChannelTestValue(objectType, overrides)
			resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
			r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: state}}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("deleting: %v", resp.Diagnostics)
			}
			if got := deleteVpc.Load().(string); got != tc.wantVpc {
				t.Fatalf("DeleteNetworkChannel VpcId = %q, want %q", got, tc.wantVpc)
			}
			if describeCalls.Load() == 0 {
				t.Fatal("the deletion confirmation read never ran")
			}
			if got := describeVpc.Load().(string); got != tc.wantVpc {
				t.Fatalf("DescribeNetworkChannel VpcId = %q, want %q", got, tc.wantVpc)
			}
		})
	}
}

// TestUnitPolarDBNetworkChannelUnprovenClusterRefusalDoesNotResend pins the
// review_5f0b14af F-03 regression: a CreateNetworkChannel answer whose refusal
// is not proven not applied — a 5xx carrying OperationDenied.DBClusterStatus —
// must not be re-sent by the create's outer loop with a fresh ClientToken. The
// transport may replay it under the request's own token, so every
// CreateNetworkChannel call of the create carries the same ClientToken, and
// the failure ends in the unconfirmed-write path instead of the cluster-status
// wait loop that a proven refusal would run.
func TestUnitPolarDBNetworkChannelUnprovenClusterRefusalDoesNotResend(t *testing.T) {
	var createMutex sync.Mutex
	var createTokens []string
	client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "CreateNetworkChannel":
			createMutex.Lock()
			createTokens = append(createTokens, r.Form.Get("ClientToken"))
			createMutex.Unlock()
			// A 5xx answer carrying the cluster-status code proves nothing
			// about whether the write was applied, so the create must treat
			// its failure as an unconfirmed write.
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"Code":"OperationDenied.DBClusterStatus","Message":"the outcome of the write is unknown","RequestId":"unit-test"}`))
		case "DescribeNetworkChannel":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{}})
		case "DescribeDBClusters":
			// Valid shape for the cluster reads; the old code's cluster-status
			// wait loop would poll it while the create budget lasts.
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBCluster": []interface{}{
				map[string]interface{}{"DBClusterId": "pc-source", "DBClusterStatus": "Running"},
			}}})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := networkChannelUnitResource(t, client)
	resourceSchema, objectType := networkChannelResourceTestType(t, r)
	timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts attribute type is %T", objectType.AttributeTypes["timeouts"])
	}
	base := map[string]tftypes.Value{
		"id":            tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"db_cluster_id": tftypes.NewValue(tftypes.String, "pc-source"),
		"channel_name":  tftypes.NewValue(tftypes.String, "ch-one"),
	}
	plan := networkChannelTestValue(objectType, func() map[string]tftypes.Value {
		withTimeouts := make(map[string]tftypes.Value, len(base))
		for name, value := range base {
			withTimeouts[name] = value
		}
		withTimeouts["timeouts"] = tftypes.NewValue(timeoutsType, map[string]tftypes.Value{
			"create": tftypes.NewValue(tftypes.String, "1s"),
			"read":   tftypes.NewValue(tftypes.String, nil),
			"delete": tftypes.NewValue(tftypes.String, nil),
		})
		return withTimeouts
	}())
	config := networkChannelTestValue(objectType, base)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
	}, resp)
	message := fmt.Sprint(resp.Diagnostics)
	if !resp.Diagnostics.HasError() || !strings.Contains(message, "the result of CreateNetworkChannel is unknown") {
		t.Fatalf("diagnostics %v do not report the unconfirmed write", resp.Diagnostics)
	}
	createMutex.Lock()
	defer createMutex.Unlock()
	if len(createTokens) == 0 {
		t.Fatal("CreateNetworkChannel was never called")
	}
	for _, token := range createTokens[1:] {
		if token != createTokens[0] {
			t.Fatalf("CreateNetworkChannel was re-sent with a fresh ClientToken (%d calls): an unproven refusal must stay with the request's own token", len(createTokens))
		}
	}
}

// TestUnitPolarDBNetworkChannelImportReadKeepsIdentityInSkeleton pins the
// review_50c52c95 F-05 regression: when the import settle cannot confirm the
// imported channel and falls back to the skeleton state, that state must carry
// the db_cluster_id and channel_name the ID already vouches for. Without them
// the next refresh re-enters the import branch — each read up to the import
// settle timeout — and a plan replaces the resource for its missing Required
// arguments instead of waiting for the window to settle.
func TestUnitPolarDBNetworkChannelImportReadKeepsIdentityInSkeleton(t *testing.T) {
	previousClusterInterval := networkChannelClusterPollInterval
	networkChannelClusterPollInterval = 10 * time.Millisecond
	t.Cleanup(func() {
		networkChannelClusterPollInterval = previousClusterInterval
	})
	// The cluster answers Maintaining for the resolve (unsettled: the import
	// branch runs), Running for the settle's operable wait, and Maintaining
	// again for the settle's own absence confirmation (still unsettled: the
	// skeleton path runs with no channel).
	statuses := []string{"Maintaining", "Running", "Maintaining"}
	var clusterReads atomic.Int32
	client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeDBClusters":
			status := "Running"
			if n := int(clusterReads.Add(1)); n <= len(statuses) {
				status = statuses[n-1]
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBCluster": []interface{}{
				map[string]interface{}{"DBClusterId": "pc-source", "DBClusterStatus": status},
			}}})
		case "DescribeNetworkChannel":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{}})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := networkChannelUnitResource(t, client)
	resourceSchema, objectType := networkChannelResourceTestType(t, r)
	// The imported state carries only the ID.
	state := networkChannelTestValue(objectType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, "pc-source:ch-one"),
	})
	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
	r.Read(context.Background(), fwresource.ReadRequest{State: readResp.State}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("reading an import whose absence stayed unconfirmed: %v", readResp.Diagnostics)
	}
	if readResp.State.Raw.IsNull() {
		t.Fatal("the read removed the imported identity although the absence was never confirmed")
	}
	var id, dbClusterId, channelName types.String
	if diags := readResp.State.GetAttribute(context.Background(), path.Root("id"), &id); diags.HasError() {
		t.Fatalf("reading state id: %v", diags)
	}
	if diags := readResp.State.GetAttribute(context.Background(), path.Root("db_cluster_id"), &dbClusterId); diags.HasError() {
		t.Fatalf("reading state db_cluster_id: %v", diags)
	}
	if diags := readResp.State.GetAttribute(context.Background(), path.Root("channel_name"), &channelName); diags.HasError() {
		t.Fatalf("reading state channel_name: %v", diags)
	}
	if id.ValueString() != "pc-source:ch-one" {
		t.Fatalf("state id = %v, want the imported identity kept", id)
	}
	if dbClusterId.IsNull() || dbClusterId.ValueString() != "pc-source" {
		t.Fatalf("state db_cluster_id = %v, want the ID's pc-source backfilled into the skeleton", dbClusterId)
	}
	if channelName.IsNull() || channelName.ValueString() != "ch-one" {
		t.Fatalf("state channel_name = %v, want the ID's ch-one backfilled into the skeleton", channelName)
	}
}

// TestUnitPolarDBNetworkChannelReadSettlesAbsenceWithCorroboration pins the
// refresh path's absence settlement: a read that already carries the channel's
// identity removes the resource only when the Running cluster's channel list
// settles the absence — it reports the cluster's other channels with none of
// this name, or it honestly answers empty because the cluster held only this
// channel and it is gone (review_d3f50489 F-02).
func TestUnitPolarDBNetworkChannelReadSettlesAbsenceWithCorroboration(t *testing.T) {
	for _, tc := range []struct {
		name        string
		reportOther bool
		wantRemoved bool
	}{
		{"honest_empty_list_removes_state", false, true},
		{"other_channels_reported_removes_state", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "DescribeDBClusters":
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBCluster": []interface{}{
						map[string]interface{}{"DBClusterId": "pc-source", "DBClusterStatus": "Running"},
					}}})
				case "DescribeNetworkChannel":
					if r.Form.Get("ChannelName") == "" {
						channels := []interface{}{}
						if tc.reportOther {
							channels = append(channels, map[string]interface{}{"ChannelName": "ch-other", "TargetPort": "5432"})
						}
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": channels})
						return
					}
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{}})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := networkChannelUnitResource(t, client)
			resourceSchema, objectType := networkChannelResourceTestType(t, r)
			state := networkChannelTestValue(objectType, map[string]tftypes.Value{
				"id":            tftypes.NewValue(tftypes.String, "pc-source:ch-one"),
				"db_cluster_id": tftypes.NewValue(tftypes.String, "pc-source"),
				"channel_name":  tftypes.NewValue(tftypes.String, "ch-one"),
			})
			readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
			r.Read(context.Background(), fwresource.ReadRequest{State: readResp.State}, readResp)
			if readResp.Diagnostics.HasError() {
				t.Fatalf("reading a refresh whose answer the service did not corroborate: %v", readResp.Diagnostics)
			}
			if tc.wantRemoved {
				if !readResp.State.Raw.IsNull() {
					t.Fatal("the read kept the state although the service corroborated the channel's absence")
				}
				return
			}
			if readResp.State.Raw.IsNull() {
				t.Fatal("the read removed the state on an empty answer the service did not corroborate")
			}
		})
	}
}

// TestUnitPolarDBNetworkChannelImportReadRemovesWhenClusterIsGone pins the
// review_53b419f1 F-02 regression: the cluster can disappear while the import
// settle waits for it to become operable, and the settle's second lookup then
// answers InvalidDBClusterId.NotFound. A missing cluster takes the channel
// with it — the same rule the resolve lookup follows — so the import converges
// on the removal instead of failing the read for a cluster that no longer
// exists.
func TestUnitPolarDBNetworkChannelImportReadRemovesWhenClusterIsGone(t *testing.T) {
	previousClusterInterval := networkChannelClusterPollInterval
	networkChannelClusterPollInterval = 10 * time.Millisecond
	t.Cleanup(func() {
		networkChannelClusterPollInterval = previousClusterInterval
	})
	// The cluster answers Maintaining for the resolve's corroboration and is
	// gone by the time the settle's operable wait asks again.
	var clusterReads, channelReads atomic.Int32
	client := networkChannelsUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeDBClusters":
			if clusterReads.Add(1) == 1 {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBCluster": []interface{}{
					map[string]interface{}{"DBClusterId": "pc-source", "DBClusterStatus": "Maintaining"},
				}}})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBCluster": []interface{}{}}})
		case "DescribeNetworkChannel":
			if channelReads.Add(1) <= 2 {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"ChannelInfos": []interface{}{}})
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"Code":"InvalidDBClusterId.NotFound","Message":"the cluster no longer exists","RequestId":"unit-test"}`))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := networkChannelUnitResource(t, client)
	resourceSchema, objectType := networkChannelResourceTestType(t, r)
	// The imported state carries only the ID.
	state := networkChannelTestValue(objectType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, "pc-source:ch-one"),
	})
	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
	r.Read(context.Background(), fwresource.ReadRequest{State: readResp.State}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("reading an import whose cluster disappeared during the settle must remove the resource, not fail: %v", readResp.Diagnostics)
	}
	if !readResp.State.Raw.IsNull() {
		t.Fatal("the read kept the imported identity although the owning cluster no longer exists")
	}
}
