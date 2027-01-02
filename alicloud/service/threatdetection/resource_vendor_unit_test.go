package threatdetection

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestUnitThreatDetectionVendorMatchesName(t *testing.T) {
	vendor := map[string]interface{}{"VendorId": "vd-a", "VendorName": "alpha"}
	if !threatDetectionVendorMatchesName(vendor, "alpha") {
		t.Fatalf("matching name was rejected")
	}
	if threatDetectionVendorMatchesName(vendor, "beta") {
		t.Fatalf("stale name was accepted")
	}
	if !threatDetectionVendorMatchesName(vendor, "") {
		t.Fatalf("empty expected name must not require a match")
	}
}

func TestUnitThreatDetectionVendorRoleForAndModel(t *testing.T) {
	if got := vendorRoleFor(vendorResourceModel{RoleFor: types.Int64Null()}); got != nil {
		t.Fatalf("null role_for = %v, want nil", *got)
	}
	if got := vendorRoleFor(vendorResourceModel{RoleFor: types.Int64Value(0)}); got != nil {
		t.Fatalf("zero role_for = %v, want nil", *got)
	}
	role := vendorRoleFor(vendorResourceModel{RoleFor: types.Int64Value(42)})
	if role == nil || *role != 42 {
		t.Fatalf("non-zero role_for = %v, want 42", role)
	}

	client := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	omitted := threatDetectionVendorBaseRequest(client, nil)
	if _, present := omitted["RoleFor"]; present {
		t.Fatalf("omitted role_for sent RoleFor=%v", omitted["RoleFor"])
	}
	forwarded := threatDetectionVendorBaseRequest(client, role)
	if got := forwarded["RoleFor"]; got != int64(42) {
		t.Fatalf("RoleFor = %v, want 42", got)
	}
	if got := forwarded["RegionId"]; got != "cn-hangzhou" {
		t.Fatalf("RegionId = %v, want cn-hangzhou", got)
	}
	if got := forwarded["Lang"]; got != "en" {
		t.Fatalf("Lang = %v, want en", got)
	}

	previous := vendorResourceModel{
		VendorName: types.StringValue("planned"),
		RoleFor:    types.Int64Value(42),
		VendorType: types.StringValue("custom"),
		CreateTime: types.Int64Value(1),
		UpdateTime: types.Int64Value(2),
	}
	model := vendorModelFromObject(map[string]interface{}{
		"VendorName": "applied",
		"VendorType": "preset",
		"CreateTime": float64(3),
		"UpdateTime": "4",
	}, previous)
	if model.VendorName.ValueString() != "applied" || model.VendorType.ValueString() != "preset" ||
		model.CreateTime.ValueInt64() != 3 || model.UpdateTime.ValueInt64() != 4 ||
		model.RoleFor.ValueInt64() != 42 {
		t.Fatalf("model from object = %+v", model)
	}
	empty := vendorModelFromObject(map[string]interface{}{}, previous)
	if empty.VendorName.ValueString() != "planned" || empty.VendorType.ValueString() != "custom" ||
		empty.CreateTime.ValueInt64() != 1 || empty.UpdateTime.ValueInt64() != 2 {
		t.Fatalf("model from empty object did not preserve prior values: %+v", empty)
	}
	if !reflect.DeepEqual(empty.Timeouts, previous.Timeouts) {
		t.Fatalf("timeouts were not preserved")
	}
}

func TestUnitThreatDetectionVendorImportID(t *testing.T) {
	id, role, err := parseVendorImportID(" vd-1 ")
	if err != nil || id != "vd-1" || role != nil {
		t.Fatalf("plain import = (%q, %v, %v), want (vd-1, nil, nil)", id, role, err)
	}
	id, role, err = parseVendorImportID("vd-1:0")
	if err != nil || id != "vd-1" || role == nil || *role != 0 {
		t.Fatalf("zero-role import = (%q, %v, %v), want role_for 0", id, role, err)
	}
	id, role, err = parseVendorImportID("vd-1:42")
	if err != nil || id != "vd-1" || role == nil || *role != 42 {
		t.Fatalf("member import = (%q, %v, %v), want role_for 42", id, role, err)
	}
	for _, raw := range []string{"", ":42", "vd-1:", "vd-1:abc", "vd-1:-1"} {
		if _, _, err := parseVendorImportID(raw); err == nil {
			t.Fatalf("parseVendorImportID(%q) accepted an invalid import id", raw)
		}
	}
}

func TestUnitThreatDetectionVendorRoleForReplacement(t *testing.T) {
	cases := []struct {
		name  string
		state types.Int64
		plan  types.Int64
		want  bool
	}{
		{"null to null", types.Int64Null(), types.Int64Null(), false},
		{"null to zero", types.Int64Null(), types.Int64Value(0), false},
		{"zero to null", types.Int64Value(0), types.Int64Null(), false},
		{"zero to zero", types.Int64Value(0), types.Int64Value(0), false},
		{"null to member", types.Int64Null(), types.Int64Value(42), true},
		{"zero to member", types.Int64Value(0), types.Int64Value(42), true},
		{"member to null", types.Int64Value(42), types.Int64Null(), true},
		{"member to zero", types.Int64Value(42), types.Int64Value(0), true},
		{"member to other member", types.Int64Value(42), types.Int64Value(43), true},
		{"same member", types.Int64Value(42), types.Int64Value(42), false},
		{"unknown plan", types.Int64Null(), types.Int64Unknown(), true},
	}
	for _, tc := range cases {
		if got := vendorRoleForReplacementRequired(tc.state, tc.plan); got != tc.want {
			t.Fatalf("%s: vendorRoleForReplacementRequired() = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestUnitThreatDetectionVendorCreateOutcomeUnknown(t *testing.T) {
	unreadable := &tfclient.UnreadableResponseError{
		StatusCode: 502,
		Cause:      fmt.Errorf("%w: status 502: unexpected EOF", tfclient.ErrUnreadableResponse),
	}
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"missing vendor id", errVendorCreateMissingID, true},
		{"wrapped missing vendor id", fmt.Errorf("create: %w", errVendorCreateMissingID), true},
		{"explicit rejection", fmt.Errorf("%w: status 403: unexpected EOF", tfclient.ErrRpcRejectedResponse), false},
		{"not sent", fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, context.Canceled), false},
		{"decoded 4xx", tea.NewSDKError(map[string]interface{}{"statusCode": 400, "code": "InvalidParameter", "message": "bad"}), false},
		{"business error in 2xx", tea.NewSDKError(map[string]interface{}{"statusCode": 200, "code": "IdempotentParameterMismatch", "message": "dup"}), false},
		{"throttling rejection", tea.NewSDKError(map[string]interface{}{"statusCode": 429, "code": "Throttling.User", "message": "too many requests"}), false},
		{"server 500", tea.NewSDKError(map[string]interface{}{"statusCode": 500, "code": "InternalError", "message": "boom"}), true},
		{"server 503", tea.NewSDKError(map[string]interface{}{"statusCode": 503, "code": "ServiceUnavailable", "message": "busy"}), true},
		{"unreadable 5xx", unreadable, true},
		{"deadline exceeded", context.DeadlineExceeded, true},
		{"transport eof", io.EOF, true},
		{"dial failure before send", &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}, false},
		{"dns lookup failure before send", &net.OpError{Op: "dial", Net: "tcp", Err: &net.DNSError{Err: "no such host", Name: "cloud-siem.invalid"}}, false},
		{"dns error", &net.DNSError{Err: "no such host", Name: "cloud-siem.invalid"}, false},
		{"url error wrapping dial", &url.Error{Op: "Post", URL: "https://cloud-siem.invalid", Err: &net.OpError{Op: "dial", Err: errors.New("connection refused")}}, false},
		{"tls handshake timeout before send", &url.Error{Op: "Post", URL: "https://cloud-siem.invalid", Err: errors.New("net/http: TLS handshake timeout")}, false},
		{"tls certificate verification failure", &url.Error{Op: "Post", URL: "https://cloud-siem.invalid", Err: &tls.CertificateVerificationError{Err: errors.New("x509: certificate signed by unknown authority")}}, false},
		{"x509 unknown authority", &url.Error{Op: "Post", URL: "https://cloud-siem.invalid", Err: x509.UnknownAuthorityError{}}, false},
		{"read failure after send", &net.OpError{Op: "read", Net: "tcp", Err: io.ErrUnexpectedEOF}, true},
		{"url error after send", &url.Error{Op: "Post", URL: "https://cloud-siem.invalid", Err: io.ErrUnexpectedEOF}, true},
		{"plain error", fmt.Errorf("unexpected local failure"), false},
	}
	for _, tc := range cases {
		if got := threatDetectionVendorCreateOutcomeUnknown(tc.err); got != tc.want {
			t.Fatalf("%s: threatDetectionVendorCreateOutcomeUnknown() = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func newVendorUnitResourceHarness(t *testing.T, client *tfclient.AliyunClient) (*vendorResource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	r := &vendorResource{}
	var configureResp fwresource.ConfigureResponse
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema type is %T", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	return r, schemaResp.Schema, objectType
}

func vendorUnitTestCreateValues(objectType tftypes.Object, name string, roleFor *int64) (tftypes.Value, tftypes.Value) {
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for attr, typ := range objectType.AttributeTypes {
		values[attr] = tftypes.NewValue(typ, nil)
	}
	values["id"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	values["vendor_name"] = tftypes.NewValue(tftypes.String, name)
	values["vendor_type"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	values["create_time"] = tftypes.NewValue(tftypes.Number, tftypes.UnknownValue)
	values["update_time"] = tftypes.NewValue(tftypes.Number, tftypes.UnknownValue)
	if roleFor != nil {
		values["role_for"] = tftypes.NewValue(tftypes.Number, *roleFor)
	}
	return tftypes.NewValue(objectType, values), tftypes.NewValue(objectType, nil)
}

func TestUnitThreatDetectionVendorCreateRejectsDefiniteFailures(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
	}{
		{"decoded 4xx", 400, `{"Code":"InvalidParameter","Message":"duplicate vendor name","RequestId":"req-400"}`},
		{"undecodable 4xx", 403, `not-json`},
		{"business error in 2xx", 200, `{"Code":"IdempotentParameterMismatch","Message":"duplicate vendor","RequestId":"req-200"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
				switch action {
				case "CreateVendor":
					return tc.status, tc.body
				case "ListVendors":
					return 200, vendorUnitListBody(nil, "")
				default:
					return 400, `{"Code":"Unexpected","Message":"unexpected action"}`
				}
			}, nil)
			r, resourceSchema, objectType := newVendorUnitResourceHarness(t, client)
			planRaw, nullRaw := vendorUnitTestCreateValues(objectType, "vendor-x", nil)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: nullRaw}}
			r.Create(context.Background(), fwresource.CreateRequest{
				Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
				Config: tfsdk.Config{Schema: resourceSchema, Raw: planRaw},
			}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("definite CreateVendor failure was not diagnosed")
			}
			if got := recorder.count("CreateVendor"); got != 1 {
				t.Fatalf("CreateVendor calls = %d, want 1", got)
			}
			if got := recorder.count("ListVendors"); got != 0 {
				t.Fatalf("ListVendors calls = %d, want 0 (a definite rejection must not reconcile or adopt)", got)
			}
			if !resp.State.Raw.IsNull() {
				t.Fatal("a definite CreateVendor failure wrote state")
			}
		})
	}
}

func TestUnitThreatDetectionVendorCreateFailsClosedOnUnknownOutcome(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
	}{
		{"server 5xx", 500, `{"Code":"InternalError","Message":"boom","RequestId":"req-500"}`},
		{"2xx without VendorId", 200, `{"RequestId":"req-200"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
				switch action {
				case "CreateVendor":
					return tc.status, tc.body
				case "ListVendors":
					// Even a same-name vendor cannot be attributed to this apply.
					return 200, vendorUnitListBody([]map[string]interface{}{vendorUnitVendor("vd-unknown", "vendor-x")}, "")
				default:
					return 400, `{"Code":"Unexpected","Message":"unexpected action"}`
				}
			}, nil)
			r, resourceSchema, objectType := newVendorUnitResourceHarness(t, client)
			planRaw, nullRaw := vendorUnitTestCreateValues(objectType, "vendor-x", nil)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: nullRaw}}
			r.Create(context.Background(), fwresource.CreateRequest{
				Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
				Config: tfsdk.Config{Schema: resourceSchema, Raw: planRaw},
			}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("an uncertain create must fail closed instead of adopting a same-name vendor")
			}
			if msg := fmt.Sprint(resp.Diagnostics); !strings.Contains(msg, "cannot be attributed to this apply") {
				t.Fatalf("diagnostics = %q, want an attribution failure", msg)
			}
			if got := recorder.count("CreateVendor"); got != 1 {
				t.Fatalf("CreateVendor calls = %d, want 1 (no replay of a non-idempotent create)", got)
			}
			if got := recorder.count("ListVendors"); got != 0 {
				t.Fatalf("ListVendors calls = %d, want 0 (no adoption of an unverified vendor)", got)
			}
			if !resp.State.Raw.IsNull() {
				t.Fatal("wrote state for an unverified vendor")
			}
		})
	}
}

func TestUnitThreatDetectionVendorWaitForAbsenceCompletes(t *testing.T) {
	client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
		if action != "ListVendors" {
			return 400, `{"Code":"Unexpected","Message":"unexpected action"}`
		}
		return 200, vendorUnitListBody(nil, "")
	}, nil)
	r, _, _ := newVendorUnitResourceHarness(t, client)
	if err := r.waitForVendorAbsence(context.Background(), "vd-gone", nil, time.Now().Add(5*time.Second)); err != nil {
		t.Fatalf("waiting for absence: %v", err)
	}
	if got := recorder.count("ListVendors"); got != 1 {
		t.Fatalf("ListVendors calls = %d, want 1", got)
	}
}

func TestUnitThreatDetectionVendorWaitForVendorPollsUntilFound(t *testing.T) {
	calls := 0
	client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
		if action != "ListVendors" {
			return 400, `{"Code":"Unexpected","Message":"unexpected action"}`
		}
		calls++
		if calls == 1 {
			return 200, vendorUnitListBody(nil, "")
		}
		return 200, vendorUnitListBody([]map[string]interface{}{vendorUnitVendor("vd-a", "alpha")}, "")
	}, nil)
	r, _, _ := newVendorUnitResourceHarness(t, client)
	object, err := r.waitForVendor(context.Background(), "vd-a", "alpha", nil, time.Now().Add(10*time.Second))
	if err != nil {
		t.Fatalf("waiting for vendor: %v", err)
	}
	if object == nil || threatDetectionVendorString(object["VendorName"]) != "alpha" {
		t.Fatalf("vendor = %v, want alpha", object)
	}
	if got := recorder.count("ListVendors"); got != 2 {
		t.Fatalf("ListVendors calls = %d, want 2", got)
	}
}

func vendorUnitTestStateValue(objectType tftypes.Object, id, name string, roleFor *int64) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for attr, typ := range objectType.AttributeTypes {
		values[attr] = tftypes.NewValue(typ, nil)
	}
	values["id"] = tftypes.NewValue(tftypes.String, id)
	values["vendor_name"] = tftypes.NewValue(tftypes.String, name)
	if roleFor != nil {
		values["role_for"] = tftypes.NewValue(tftypes.Number, *roleFor)
	}
	return tftypes.NewValue(objectType, values)
}

func shortenVendorAbsenceConfirmation(t *testing.T, interval time.Duration) {
	t.Helper()
	previousInterval := threatDetectionVendorAbsencePollInterval
	threatDetectionVendorAbsencePollInterval = interval
	t.Cleanup(func() {
		threatDetectionVendorAbsencePollInterval = previousInterval
	})
}

func vendorUnitTestStateValueWithReadTimeout(t *testing.T, objectType tftypes.Object, id, name string, roleFor *int64, readTimeout string) tftypes.Value {
	t.Helper()
	base := vendorUnitTestStateValue(objectType, id, name, roleFor)
	var values map[string]tftypes.Value
	if err := base.As(&values); err != nil {
		t.Fatalf("reading state values: %v", err)
	}
	timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts attribute type is %T", objectType.AttributeTypes["timeouts"])
	}
	timeoutValues := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for attr, typ := range timeoutsType.AttributeTypes {
		timeoutValues[attr] = tftypes.NewValue(typ, nil)
	}
	timeoutValues["read"] = tftypes.NewValue(timeoutsType.AttributeTypes["read"], readTimeout)
	values["timeouts"] = tftypes.NewValue(objectType.AttributeTypes["timeouts"], timeoutValues)
	return tftypes.NewValue(objectType, values)
}

func TestUnitThreatDetectionVendorScopedReadRemovesAbsentVendor(t *testing.T) {
	shortenVendorAbsenceConfirmation(t, 10*time.Millisecond)

	client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
		if action != "ListVendors" {
			return 400, `{"Code":"Unexpected","Message":"unexpected action"}`
		}
		return 200, vendorUnitListBody(nil, "")
	}, nil)
	r, resourceSchema, objectType := newVendorUnitResourceHarness(t, client)
	roleFor := int64(42)
	stateRaw := vendorUnitTestStateValueWithReadTimeout(t, objectType, "vd-gone", "vendor-x", &roleFor, "200ms")
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Read(context.Background(), fwresource.ReadRequest{
		State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("scoped read of an absent vendor failed: %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("absent vendor was not removed from state")
	}
	if got := recorder.count("ListVendors"); got < 3 {
		t.Fatalf("ListVendors calls = %d, want repeated confirmations across the read budget before removing state", got)
	}
}

func TestUnitThreatDetectionVendorReadAbsenceWindowFollowsReadTimeout(t *testing.T) {
	shortenVendorAbsenceConfirmation(t, 10*time.Millisecond)

	run := func(readTimeout string) int {
		client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
			if action != "ListVendors" {
				return 400, `{"Code":"Unexpected","Message":"unexpected action"}`
			}
			return 200, vendorUnitListBody(nil, "")
		}, nil)
		r, resourceSchema, objectType := newVendorUnitResourceHarness(t, client)
		stateRaw := vendorUnitTestStateValueWithReadTimeout(t, objectType, "vd-gone", "vendor-x", nil, readTimeout)
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
		r.Read(context.Background(), fwresource.ReadRequest{
			State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("read (%s read timeout) failed: %v", readTimeout, resp.Diagnostics)
		}
		if !resp.State.Raw.IsNull() {
			t.Fatalf("absent vendor was not removed from state after the %s read budget", readTimeout)
		}
		return recorder.count("ListVendors")
	}

	shortPolls := run("120ms")
	longPolls := run("400ms")
	if longPolls <= shortPolls*2 {
		t.Fatalf("ListVendors polls with 400ms read budget = %d, with 120ms = %d; the confirmation window must grow with timeouts.read", longPolls, shortPolls)
	}
}

func TestUnitThreatDetectionVendorReadRetainsVendorWhenConfirmHits(t *testing.T) {
	shortenVendorAbsenceConfirmation(t, 10*time.Millisecond)

	calls := 0
	var callsMu sync.Mutex
	client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
		if action != "ListVendors" {
			return 400, `{"Code":"Unexpected","Message":"unexpected action"}`
		}
		callsMu.Lock()
		calls++
		current := calls
		callsMu.Unlock()
		if current == 1 {
			return 200, vendorUnitListBody(nil, "")
		}
		return 200, vendorUnitListBody([]map[string]interface{}{vendorUnitVendor("vd-x", "vendor-x")}, "")
	}, nil)
	r, resourceSchema, objectType := newVendorUnitResourceHarness(t, client)
	stateRaw := vendorUnitTestStateValueWithReadTimeout(t, objectType, "vd-x", "vendor-x", nil, "500ms")
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Read(context.Background(), fwresource.ReadRequest{
		State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read with a lagging first miss failed: %v", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("vendor reported by the confirming read was removed from state")
	}
	if got := recorder.count("ListVendors"); got != 2 {
		t.Fatalf("ListVendors calls = %d, want 2", got)
	}
}

func TestUnitThreatDetectionVendorReadRetainsVendorAfterLongListLag(t *testing.T) {
	shortenVendorAbsenceConfirmation(t, 10*time.Millisecond)

	calls := 0
	var callsMu sync.Mutex
	client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
		if action != "ListVendors" {
			return 400, `{"Code":"Unexpected","Message":"unexpected action"}`
		}
		callsMu.Lock()
		calls++
		current := calls
		callsMu.Unlock()
		if current <= 5 {
			// The lagging list keeps missing a live vendor for several polls.
			return 200, vendorUnitListBody(nil, "")
		}
		return 200, vendorUnitListBody([]map[string]interface{}{vendorUnitVendor("vd-lag", "vendor-x")}, "")
	}, nil)
	r, resourceSchema, objectType := newVendorUnitResourceHarness(t, client)
	stateRaw := vendorUnitTestStateValueWithReadTimeout(t, objectType, "vd-lag", "vendor-x", nil, "500ms")
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Read(context.Background(), fwresource.ReadRequest{
		State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read with a long first-miss lag failed: %v", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("live vendor was removed from state while the list was lagging")
	}
	if got := recorder.count("ListVendors"); got < 6 {
		t.Fatalf("ListVendors calls = %d, want at least 6 polls before the vendor became visible", got)
	}
}

func TestUnitThreatDetectionVendorReadRetainsStateOnMalformedVendorId(t *testing.T) {
	client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
		if action != "ListVendors" {
			return 400, `{"Code":"Unexpected","Message":"unexpected action"}`
		}
		// A present but numeric VendorId must not be treated as absence.
		return 200, `{"RequestId":"req-list","Vendors":[{"VendorId":123,"VendorName":"vendor-x"}]}`
	}, nil)
	r, resourceSchema, objectType := newVendorUnitResourceHarness(t, client)
	stateRaw := vendorUnitTestStateValue(objectType, "vd-x", "vendor-x", nil)
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Read(context.Background(), fwresource.ReadRequest{
		State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("a malformed VendorId must surface as an error, not absence")
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("malformed VendorId caused state removal instead of a diagnostic")
	}
	if got := recorder.count("ListVendors"); got < 1 {
		t.Fatalf("ListVendors calls = %d, want at least 1", got)
	}
}

func TestUnitThreatDetectionVendorLifecycleForwardsRoleFor(t *testing.T) {
	zero := int64(0)
	member := int64(42)
	cases := []struct {
		name     string
		roleFor  *int64
		wantRole string
	}{
		{"omitted", nil, ""},
		{"zero", &zero, ""},
		{"member", &member, "42"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			name := ""
			exists := false
			deleted := false
			client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
				mu.Lock()
				defer mu.Unlock()
				switch action {
				case "CreateVendor":
					name = form.Get("VendorName")
					exists = true
					deleted = false
					return 200, `{"RequestId":"req-create","VendorId":"vd-life"}`
				case "ListVendors":
					var list []map[string]interface{}
					if exists && !deleted {
						list = append(list, vendorUnitVendor("vd-life", name))
					}
					return 200, vendorUnitListBody(list, "")
				case "UpdateVendor":
					name = form.Get("VendorName")
					return 200, `{"RequestId":"req-update"}`
				case "DeleteVendor":
					deleted = true
					return 200, `{"RequestId":"req-delete"}`
				default:
					return 400, `{"Code":"Unexpected","Message":"unexpected action"}`
				}
			}, nil)
			r, resourceSchema, objectType := newVendorUnitResourceHarness(t, client)

			planRaw, nullRaw := vendorUnitTestCreateValues(objectType, "vendor-a", tc.roleFor)
			createResp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: nullRaw}}
			r.Create(context.Background(), fwresource.CreateRequest{
				Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
				Config: tfsdk.Config{Schema: resourceSchema, Raw: planRaw},
			}, createResp)
			if createResp.Diagnostics.HasError() {
				t.Fatalf("create: %v", createResp.Diagnostics)
			}

			updatePlan := vendorUnitTestStateValue(objectType, "vd-life", "vendor-b", tc.roleFor)
			updateResp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: createResp.State.Raw}}
			r.Update(context.Background(), fwresource.UpdateRequest{
				Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: updatePlan},
				State:  createResp.State,
				Config: tfsdk.Config{Schema: resourceSchema, Raw: updatePlan},
			}, updateResp)
			if updateResp.Diagnostics.HasError() {
				t.Fatalf("update: %v", updateResp.Diagnostics)
			}

			deleteResp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: updateResp.State.Raw}}
			r.Delete(context.Background(), fwresource.DeleteRequest{State: updateResp.State}, deleteResp)
			if deleteResp.Diagnostics.HasError() {
				t.Fatalf("delete: %v", deleteResp.Diagnostics)
			}

			for _, action := range []string{"CreateVendor", "ListVendors", "UpdateVendor", "DeleteVendor"} {
				forms := recorder.formsFor(action)
				if len(forms) == 0 {
					t.Fatalf("%s was not called", action)
				}
				for i, form := range forms {
					if tc.wantRole == "" {
						if _, present := form["RoleFor"]; present {
							t.Fatalf("%s call %d sent RoleFor=%q, want absent", action, i, form.Get("RoleFor"))
						}
					} else if got := form.Get("RoleFor"); got != tc.wantRole {
						t.Fatalf("%s call %d RoleFor=%q, want %q", action, i, got, tc.wantRole)
					}
					if got := form.Get("Lang"); got != "en" {
						t.Fatalf("%s call %d Lang=%q, want en", action, i, got)
					}
				}
			}
		})
	}
}

func validateResourceInt64Attribute(t *testing.T, validators []validator.Int64, value int64) bool {
	t.Helper()
	var validationResp validator.Int64Response
	request := validator.Int64Request{
		Path:           path.Root("value"),
		PathExpression: path.MatchRoot("value"),
		ConfigValue:    types.Int64Value(value),
	}
	for _, attributeValidator := range validators {
		attributeValidator.ValidateInt64(context.Background(), request, &validationResp)
	}
	return validationResp.Diagnostics.HasError()
}

func TestUnitThreatDetectionVendorRoleForSchemaValidators(t *testing.T) {
	r := &vendorResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building resource schema: %v", schemaResp.Diagnostics)
	}
	roleFor, ok := schemaResp.Schema.Attributes["role_for"].(fwschema.Int64Attribute)
	if !ok {
		t.Fatal("role_for is not an Int64Attribute")
	}
	if len(roleFor.Validators) == 0 {
		t.Fatal("role_for has no validators")
	}
	for _, tc := range []struct {
		value   int64
		wantErr bool
	}{
		{value: -1, wantErr: true},
		{value: -42, wantErr: true},
		{value: 0},
		{value: 42},
	} {
		if got := validateResourceInt64Attribute(t, roleFor.Validators, tc.value); got != tc.wantErr {
			t.Fatalf("role_for %d diagnostics.HasError() = %t, want %t", tc.value, got, tc.wantErr)
		}
	}
}

func TestUnitThreatDetectionVendorDeleteAbsentErrorClassification(t *testing.T) {
	sdkErr := func(status int, code string) error {
		return tea.NewSDKError(map[string]interface{}{
			"statusCode": status,
			"code":       code,
			"message":    "code: request failed",
		})
	}
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"400 InvalidParameter", sdkErr(400, "InvalidParameter"), true},
		{"400 numeric code", sdkErr(400, "400"), true},
		{"400 without business code", sdkErr(400, ""), true},
		{"wrapped 400 InvalidParameter", fmt.Errorf("delete: %w", sdkErr(400, "InvalidParameter")), true},
		{"400 other code", sdkErr(400, "MissingParameter"), false},
		{"403 InvalidParameter", sdkErr(403, "InvalidParameter"), false},
		{"500 InvalidParameter", sdkErr(500, "InvalidParameter"), false},
		{"plain error", fmt.Errorf("network down"), false},
		{"nil", nil, false},
	}
	for _, tc := range cases {
		if got := threatDetectionVendorDeleteAbsent(tc.err); got != tc.want {
			t.Fatalf("%s: threatDetectionVendorDeleteAbsent() = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestUnitThreatDetectionVendorDeleteTreatsAbsentVendorAsDeleted(t *testing.T) {
	client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
		switch action {
		case "DeleteVendor":
			return 400, `{"Code":400,"Message":"The operation is forbidden as no permission.","RequestId":"req-delete-absent"}`
		case "ListVendors":
			return 200, vendorUnitListBody(nil, "")
		default:
			return 400, `{"Code":"Unexpected","Message":"unexpected action"}`
		}
	}, nil)
	r, resourceSchema, objectType := newVendorUnitResourceHarness(t, client)
	stateRaw := vendorUnitTestStateValue(objectType, "vd-gone", "vendor-x", nil)
	deleteResp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Delete(context.Background(), fwresource.DeleteRequest{
		State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
	}, deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("delete of an already absent vendor must converge: %v", deleteResp.Diagnostics)
	}
	if got := recorder.count("DeleteVendor"); got != 1 {
		t.Fatalf("DeleteVendor calls = %d, want 1", got)
	}
	if got := recorder.count("ListVendors"); got != 1 {
		t.Fatalf("ListVendors calls = %d, want 1 absence confirmation", got)
	}
}

func TestUnitThreatDetectionVendorDeleteAbsentErrorRequiresListConfirmation(t *testing.T) {
	client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
		switch action {
		case "DeleteVendor":
			return 400, `{"Code":400,"Message":"The operation is forbidden as no permission.","RequestId":"req-delete-absent"}`
		case "ListVendors":
			return 200, vendorUnitListBody([]map[string]interface{}{vendorUnitVendor("vd-live", "vendor-x")}, "")
		default:
			return 400, `{"Code":"Unexpected","Message":"unexpected action"}`
		}
	}, nil)
	r, resourceSchema, objectType := newVendorUnitResourceHarness(t, client)
	stateRaw := vendorUnitTestStateValue(objectType, "vd-live", "vendor-x", nil)
	deleteResp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Delete(context.Background(), fwresource.DeleteRequest{
		State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
	}, deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("a vendor still reported by ListVendors must surface the delete error")
	}
	if got := recorder.count("ListVendors"); got != 1 {
		t.Fatalf("ListVendors calls = %d, want 1 confirmation", got)
	}
}

func TestUnitThreatDetectionVendorDeleteNonAbsenceErrorIsNotConfirmed(t *testing.T) {
	client, recorder := newVendorUnitServer(t, func(action string, form url.Values) (int, string) {
		switch action {
		case "DeleteVendor":
			return 403, `{"Code":"Forbidden","Message":"permission denied","RequestId":"req-delete-forbidden"}`
		case "ListVendors":
			return 200, vendorUnitListBody(nil, "")
		default:
			return 400, `{"Code":"Unexpected","Message":"unexpected action"}`
		}
	}, nil)
	r, resourceSchema, objectType := newVendorUnitResourceHarness(t, client)
	stateRaw := vendorUnitTestStateValue(objectType, "vd-x", "vendor-x", nil)
	deleteResp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Delete(context.Background(), fwresource.DeleteRequest{
		State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
	}, deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("a non-absence delete error must be surfaced")
	}
	if got := recorder.count("ListVendors"); got != 0 {
		t.Fatalf("ListVendors calls = %d, want 0 for a non-absence delete error", got)
	}
}
