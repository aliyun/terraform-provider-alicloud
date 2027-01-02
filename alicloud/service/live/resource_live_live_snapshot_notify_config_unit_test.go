package live

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/denverdino/aliyungo/common"

	"github.com/alibabacloud-go/tea/tea"
	sdkerror "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	frameworktimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// White-box tests for the error classification, pending-absent counter and
// read-back matcher of alicloud_live_live_snapshot_notify_config. The unexported
// predicates decide state removal and destroy convergence, which the external
// ACC package cannot exercise with synthetic SDK errors; this is the single
// internal test file for the resource implementation.
func TestUnitLiveLiveSnapshotNotifyConfigErrorClassification(t *testing.T) {
	cases := []struct {
		name               string
		err                error
		wantAbsent         bool
		wantExists         bool
		wantOutcomeUnknown bool
	}{
		{name: "nil error", err: nil},
		{name: "missing domain", err: tea.NewSDKError(map[string]interface{}{"statusCode": 400, "code": "InvalidDomain.NotFound", "message": "The specified domain does not exist."}), wantAbsent: true},
		{name: "missing config", err: tea.NewSDKError(map[string]interface{}{"statusCode": 400, "code": "ConfigNotFound", "message": "The specified config does not exist."}), wantAbsent: true},
		{name: "ambiguous invalid region is not absence", err: tea.NewSDKError(map[string]interface{}{"statusCode": 400, "code": "InvalidRegion", "message": "The specified region is invalid."})},
		{name: "config already exists", err: tea.NewSDKError(map[string]interface{}{"statusCode": 409, "code": "ConfigAlreadyExists", "message": "The config already exists."}), wantExists: true},
		{name: "code prefix is not an exact match", err: tea.NewSDKError(map[string]interface{}{"statusCode": 400, "code": "Config", "message": "The config does not exist."})},
		{name: "message substring is ignored", err: tea.NewSDKError(map[string]interface{}{"statusCode": 403, "code": "Nonce", "message": "ConfigNotFound while replaying a request"})},
		{name: "data payload is ignored", err: tea.NewSDKError(map[string]interface{}{"statusCode": 400, "code": "InvalidParameter", "data": `{"Code":"ConfigNotFound"}`})},
		{name: "deterministic missing param", err: tea.NewSDKError(map[string]interface{}{"statusCode": 400, "code": "MissingParam", "message": "missing parameter"})},
		{name: "deterministic access denied", err: tea.NewSDKError(map[string]interface{}{"statusCode": 403, "code": "Forbidden.RAM", "message": "denied"})},
		{name: "internal error", err: tea.NewSDKError(map[string]interface{}{"statusCode": 500, "code": "InternalError", "message": "internal error"}), wantOutcomeUnknown: true},
		{name: "5xx mentioning a terminal code stays unknown", err: tea.NewSDKError(map[string]interface{}{"statusCode": 500, "code": "InternalError", "message": "MissingParam while committing"}), wantOutcomeUnknown: true},
		{name: "body internal error mentioning a terminal code stays unknown", err: tea.NewSDKError(map[string]interface{}{"statusCode": 200, "code": "InternalError", "message": "ConfigNotFound during commit"}), wantOutcomeUnknown: true},
		{name: "body internal error", err: tea.NewSDKError(map[string]interface{}{"statusCode": 200, "code": "InternalError", "message": "internal error"}), wantOutcomeUnknown: true},
		{name: "transport timeout", err: &net.DNSError{Err: "i/o timeout", IsTimeout: true}, wantOutcomeUnknown: true},
		{name: "deadline exceeded", err: context.DeadlineExceeded, wantOutcomeUnknown: true},
		{name: "canceled after send may be unknown", err: context.Canceled, wantOutcomeUnknown: true},
		{name: "request not sent", err: fmt.Errorf("%w: %w", client.ErrRpcRequestNotSent, context.Canceled)},
		{name: "rejected response", err: fmt.Errorf("%w: status 400", client.ErrRpcRejectedResponse)},
		{name: "unreadable response", err: fmt.Errorf("%w: empty body", client.ErrUnreadableResponse), wantOutcomeUnknown: true},
		{name: "wrapped missing domain", err: errs.WrapErrorf(tea.NewSDKError(map[string]interface{}{"statusCode": 400, "code": "InvalidDomain.NotFound"}), "describing the config"), wantAbsent: true},
		{name: "server error exact absent code", err: sdkerror.NewServerError(400, `{"RequestId":"req","Code":"ConfigNotFound","Message":"missing"}`, ""), wantAbsent: true},
		{name: "server error message only", err: sdkerror.NewServerError(400, `{"RequestId":"req","Code":"InvalidParameter","Message":"ConfigNotFound in message"}`, "")},
		{name: "server error 5xx", err: sdkerror.NewServerError(503, `{"RequestId":"req","Code":"InternalError","Message":"missing"}`, ""), wantOutcomeUnknown: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := liveLiveSnapshotNotifyConfigIsNotFoundError(tc.err); got != tc.wantAbsent {
				t.Fatalf("liveLiveSnapshotNotifyConfigIsNotFoundError(%v) = %v, want %v", tc.err, got, tc.wantAbsent)
			}
			if got := liveLiveSnapshotNotifyConfigHasErrorCode(tc.err, liveLiveSnapshotNotifyConfigExistsCode); got != tc.wantExists {
				t.Fatalf("liveLiveSnapshotNotifyConfigHasErrorCode(exists, %v) = %v, want %v", tc.err, got, tc.wantExists)
			}
			if got := liveLiveSnapshotNotifyConfigWriteOutcomeUnknown(context.Background(), tc.err); got != tc.wantOutcomeUnknown {
				t.Fatalf("liveLiveSnapshotNotifyConfigWriteOutcomeUnknown(%v) = %v, want %v", tc.err, got, tc.wantOutcomeUnknown)
			}
		})
	}
}

func TestUnitLiveLiveSnapshotNotifyConfigValidateInput(t *testing.T) {
	base := func(region, auth interface{}, key interface{}) liveLiveSnapshotNotifyConfigResourceModel {
		model := liveLiveSnapshotNotifyConfigResourceModel{
			DomainName: types.StringValue("demo.alicloud.com"),
			NotifyUrl:  types.StringValue("https://example.com/notify"),
		}
		switch v := region.(type) {
		case string:
			model.RegionId = types.StringValue(v)
		default:
			model.RegionId = types.StringNull()
		}
		switch v := auth.(type) {
		case string:
			model.NotifyReqAuth = types.StringValue(v)
		default:
			model.NotifyReqAuth = types.StringNull()
		}
		switch v := key.(type) {
		case string:
			model.NotifyAuthKey = types.StringValue(v)
		default:
			model.NotifyAuthKey = types.StringNull()
		}
		return model
	}
	cases := []struct {
		name      string
		model     liveLiveSnapshotNotifyConfigResourceModel
		auth      string
		key       string
		wantError bool
	}{
		{name: "valid enabled auth", model: base("cn-shanghai", "yes", "1234567890abcdef"), auth: "yes", key: "1234567890abcdef"},
		{name: "enabled auth without key", model: base("cn-shanghai", "yes", nil), auth: "yes", key: "", wantError: true},
		{name: "enabled auth with unknown resolved empty key", model: base("cn-shanghai", "yes", nil), auth: "yes", key: "", wantError: true},
		{name: "enabled auth with short key is left to schema validators", model: base("cn-shanghai", "yes", "short"), auth: "yes", key: "short"},
		{name: "disabled auth without key", model: base("cn-shanghai", "no", nil), auth: "no", key: ""},
		{name: "disabled auth with valid key", model: base("cn-shanghai", "no", "1234567890abcdef"), auth: "no", key: "1234567890abcdef"},
		{name: "explicit empty region is left to schema validators", model: base("", "no", nil), auth: "no", key: ""},
		{name: "explicit empty notify req auth is left to schema validators", model: base("cn-shanghai", "", nil), auth: "", key: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, invalid := liveLiveSnapshotNotifyConfigValidateInput(tc.model, tc.auth, tc.key)
			if invalid != tc.wantError {
				t.Fatalf("liveLiveSnapshotNotifyConfigValidateInput(%+v, %q, %q) invalid=%v, want %v", tc.model, tc.auth, tc.key, invalid, tc.wantError)
			}
		})
	}
}

func TestUnitLiveLiveSnapshotNotifyConfigMatchesDesired(t *testing.T) {
	base := map[string]interface{}{
		"NotifyUrl":     "https://example.com/notify",
		"NotifyReqAuth": "yes",
		"NotifyAuthKey": "1234567890abcdef",
	}
	cases := []struct {
		name     string
		object   map[string]interface{}
		url      string
		auth     string
		key      string
		expected bool
	}{
		{name: "nil object", object: nil, url: "https://example.com/notify", auth: "yes", key: "1234567890abcdef"},
		{name: "exact match", object: base, url: "https://example.com/notify", auth: "yes", key: "1234567890abcdef", expected: true},
		{name: "stale notify url", object: base, url: "https://example.com/notify-v2", auth: "yes", key: "1234567890abcdef"},
		{name: "auth mismatch", object: base, url: "https://example.com/notify", auth: "no", key: ""},
		{name: "stale auth key", object: base, url: "https://example.com/notify", auth: "yes", key: "abcdef1234567890"},
		{name: "auth disabled keeps key", object: map[string]interface{}{"NotifyUrl": "https://example.com/notify", "NotifyReqAuth": "no", "NotifyAuthKey": "1234567890abcdef"}, url: "https://example.com/notify", auth: "no", key: "", expected: true},
		{name: "auth disabled new key matches", object: map[string]interface{}{"NotifyUrl": "https://example.com/notify", "NotifyReqAuth": "no", "NotifyAuthKey": "abcdef1234567890"}, url: "https://example.com/notify", auth: "no", key: "abcdef1234567890", expected: true},
		{name: "auth disabled stale key", object: map[string]interface{}{"NotifyUrl": "https://example.com/notify", "NotifyReqAuth": "no", "NotifyAuthKey": "1234567890abcdef"}, url: "https://example.com/notify", auth: "no", key: "abcdef1234567890"},
		{name: "auth default no", object: map[string]interface{}{"NotifyUrl": "https://example.com/notify"}, url: "https://example.com/notify", auth: "no", key: "", expected: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := liveLiveSnapshotNotifyConfigMatchesDesired(tc.object, tc.url, tc.auth, tc.key); got != tc.expected {
				t.Fatalf("liveLiveSnapshotNotifyConfigMatchesDesired(%v) = %v, want %v", tc.object, got, tc.expected)
			}
		})
	}
}

func TestUnitLiveLiveSnapshotNotifyConfigPendingAbsentCount(t *testing.T) {
	cases := []struct {
		name string
		raw  []byte
		want int
	}{
		{name: "unset", raw: nil, want: 0},
		{name: "empty", raw: []byte(""), want: 0},
		{name: "one", raw: []byte("1"), want: 1},
		{name: "two", raw: []byte("2"), want: 2},
		{name: "negative", raw: []byte("-1"), want: 0},
		{name: "malformed", raw: []byte("not-a-number"), want: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := liveLiveSnapshotNotifyConfigPendingAbsentCount(tc.raw); got != tc.want {
				t.Fatalf("liveLiveSnapshotNotifyConfigPendingAbsentCount(%q) = %d, want %d", string(tc.raw), got, tc.want)
			}
		})
	}
}

// TestUnitLiveLiveSnapshotNotifyConfigModifyPlan pins the plan-time requirement
// check: a configured key that is still unknown during plan (for example an
// expression derived from another resource) must not be rejected, while an
// omitted key with authentication enabled and no stored key must error.
func TestUnitLiveLiveSnapshotNotifyConfigModifyPlan(t *testing.T) {
	ctx := context.Background()
	r := &liveLiveSnapshotNotifyConfigResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected object type %T", schemaResp.Schema.Type().TerraformType(ctx))
	}
	type valueOptions struct {
		keyPresent bool
		version    *big.Float
	}
	value := func(auth string, key interface{}, options ...valueOptions) tftypes.Value {
		values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
		for attribute, attrType := range objectType.AttributeTypes {
			values[attribute] = tftypes.NewValue(attrType, nil)
		}
		values["domain_name"] = tftypes.NewValue(tftypes.String, "demo.alicloud.com")
		values["notify_url"] = tftypes.NewValue(tftypes.String, "https://example.com/notify")
		values["notify_req_auth"] = tftypes.NewValue(tftypes.String, auth)
		values["region_id"] = tftypes.NewValue(tftypes.String, "cn-shanghai")
		values["notify_auth_key"] = tftypes.NewValue(tftypes.String, key)
		if len(options) > 0 {
			values["notify_auth_key_present"] = tftypes.NewValue(tftypes.Bool, options[0].keyPresent)
			if options[0].version != nil {
				values["notify_auth_key_version"] = tftypes.NewValue(tftypes.Number, options[0].version)
			}
		}
		return tftypes.NewValue(objectType, values)
	}
	cases := []struct {
		name            string
		auth            string
		configKey       interface{}
		planKey         interface{}
		planVersion     *big.Float
		stateVersion    *big.Float
		stateKeyPresent bool
		wantError       bool
	}{
		{name: "unknown configured key is allowed", auth: "yes", configKey: tftypes.UnknownValue, planKey: tftypes.UnknownValue},
		{name: "omitted key with stored remote key is allowed", auth: "yes", configKey: nil, planKey: nil, stateKeyPresent: true},
		{name: "known configured key is allowed", auth: "yes", configKey: "1234567890abcdef", planKey: "1234567890abcdef"},
		{name: "key rotation with incremented version is allowed", auth: "yes", configKey: "abcdef1234567890", planKey: "abcdef1234567890", planVersion: big.NewFloat(2), stateVersion: big.NewFloat(1), stateKeyPresent: true},
		{name: "version increment without key errors", auth: "yes", configKey: nil, planKey: nil, planVersion: big.NewFloat(2), stateVersion: big.NewFloat(1), stateKeyPresent: true, wantError: true},
		{name: "explicit initial version without key is allowed", auth: "no", configKey: nil, planKey: nil, planVersion: big.NewFloat(1)},
		{name: "explicit initial version without key is allowed with stored key", auth: "yes", configKey: nil, planKey: nil, planVersion: big.NewFloat(1), stateKeyPresent: true},
		{name: "import baseline rotation with version one and new key is allowed", auth: "yes", configKey: "abcdef1234567890", planKey: "abcdef1234567890", planVersion: big.NewFloat(1), stateKeyPresent: true},
		{name: "explicit version increment from empty state without key errors", auth: "no", configKey: nil, planKey: nil, planVersion: big.NewFloat(2), wantError: true},
		{name: "version decrease errors", auth: "no", configKey: nil, planKey: nil, planVersion: big.NewFloat(1), stateVersion: big.NewFloat(2), wantError: true},
		{name: "null config with unknown plan key errors", auth: "yes", configKey: nil, planKey: tftypes.UnknownValue, wantError: true},
		{name: "null config with null plan key errors", auth: "yes", configKey: nil, planKey: nil, wantError: true},
		{name: "auth disabled without key is allowed", auth: "no", configKey: nil, planKey: nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			configRaw := value(tc.auth, tc.configKey)
			planRaw := value(tc.auth, tc.planKey, valueOptions{version: tc.planVersion})
			stateRaw := value(tc.auth, nil, valueOptions{keyPresent: tc.stateKeyPresent, version: tc.stateVersion})
			resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw}}
			r.ModifyPlan(ctx, fwresource.ModifyPlanRequest{
				Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: configRaw},
				Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw},
				State:  tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw},
			}, resp)
			if got := resp.Diagnostics.HasError(); got != tc.wantError {
				t.Fatalf("ModifyPlan hasError=%v, want %v (diagnostics: %v)", got, tc.wantError, resp.Diagnostics)
			}
		})
	}
}

func TestUnitLiveLiveSnapshotNotifyConfigState(t *testing.T) {
	base := func(auth, key types.String) liveLiveSnapshotNotifyConfigResourceModel {
		return liveLiveSnapshotNotifyConfigResourceModel{
			DomainName:    types.StringValue("demo.alicloud.com"),
			NotifyUrl:     types.StringValue("https://example.com/old"),
			NotifyReqAuth: auth,
			NotifyAuthKey: key,
		}
	}
	cases := []struct {
		name           string
		object         map[string]interface{}
		model          liveLiveSnapshotNotifyConfigResourceModel
		wantUrl        string
		wantAuth       string
		wantKeyPresent bool
	}{
		{name: "response key sets only presence marker", object: map[string]interface{}{"NotifyUrl": "https://example.com/new", "NotifyReqAuth": "yes", "NotifyAuthKey": "abcdef1234567890"}, model: base(types.StringValue("yes"), types.StringValue("1234567890abcdef")), wantUrl: "https://example.com/new", wantAuth: "yes", wantKeyPresent: true},
		{name: "omitted key clears marker", object: map[string]interface{}{"NotifyUrl": "https://example.com/new", "NotifyReqAuth": "no"}, model: base(types.StringValue("no"), types.StringValue("1234567890abcdef")), wantUrl: "https://example.com/new", wantAuth: "no"},
		{name: "empty key clears marker", object: map[string]interface{}{"NotifyUrl": "https://example.com/new", "NotifyReqAuth": "no", "NotifyAuthKey": ""}, model: base(types.StringValue("no"), types.StringValue("1234567890abcdef")), wantUrl: "https://example.com/new", wantAuth: "no"},
		{name: "omitted auth normalizes to no", object: map[string]interface{}{"NotifyUrl": "https://example.com/new"}, model: base(types.StringValue("yes"), types.StringNull()), wantUrl: "https://example.com/new", wantAuth: "no"},
		{name: "unknown prior key without response key becomes null", object: map[string]interface{}{"NotifyUrl": "https://example.com/new"}, model: base(types.StringNull(), types.StringUnknown()), wantUrl: "https://example.com/new", wantAuth: "no"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := liveLiveSnapshotNotifyConfigState(tc.object, tc.model)
			if got.NotifyUrl.ValueString() != tc.wantUrl {
				t.Fatalf("NotifyUrl = %q, want %q", got.NotifyUrl.ValueString(), tc.wantUrl)
			}
			if got.NotifyReqAuth.ValueString() != tc.wantAuth {
				t.Fatalf("NotifyReqAuth = %q, want %q", got.NotifyReqAuth.ValueString(), tc.wantAuth)
			}
			if !got.NotifyAuthKey.IsNull() {
				t.Fatalf("NotifyAuthKey = %v, want null", got.NotifyAuthKey)
			}
			if got.NotifyAuthKeyPresent.ValueBool() != tc.wantKeyPresent {
				t.Fatalf("NotifyAuthKeyPresent = %v, want %v", got.NotifyAuthKeyPresent.ValueBool(), tc.wantKeyPresent)
			}
		})
	}
}

func liveLiveSnapshotNotifyConfigUnitTimeouts(create string) frameworktimeouts.Value {
	createValue := types.StringNull()
	if create != "" {
		createValue = types.StringValue(create)
	}
	return frameworktimeouts.Value{Object: types.ObjectValueMust(
		map[string]attr.Type{
			"create": types.StringType, "read": types.StringType,
			"update": types.StringType, "delete": types.StringType,
		},
		map[string]attr.Value{
			"create": createValue, "read": types.StringNull(),
			"update": types.StringNull(), "delete": types.StringNull(),
		},
	)}
}

func liveLiveSnapshotNotifyConfigUnitClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	cfg := &clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-shanghai", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	testClient, err := client.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("live", endpoint)
	return testClient
}

func liveLiveSnapshotNotifyConfigUnitInitPrivate(target interface{}) {
	field := reflect.ValueOf(target).Elem().FieldByName("Private")
	field.Set(reflect.New(field.Type().Elem()))
}

func liveLiveSnapshotNotifyConfigUnitUpdateResponse() *fwresource.UpdateResponse {
	resp := &fwresource.UpdateResponse{}
	liveLiveSnapshotNotifyConfigUnitInitPrivate(resp)
	return resp
}

func TestUnitLiveLiveSnapshotNotifyConfigUpdateReusesCurrentKey(t *testing.T) {
	ctx := context.Background()
	const (
		oldUrl = "https://example.com/old"
		newUrl = "https://example.com/new"
		oldKey = "1234567890abcdef"
	)
	updateCalls := 0
	postUpdateReads := 0
	testClient := liveLiveSnapshotNotifyConfigUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		response := map[string]interface{}{"RequestId": "mock-request-id"}
		switch r.Form.Get("Action") {
		case "DescribeLiveSnapshotNotifyConfig":
			notifyUrl := oldUrl
			if updateCalls > 0 {
				postUpdateReads++
				if postUpdateReads > 1 {
					notifyUrl = newUrl
				}
			}
			response["NotifyUrl"] = notifyUrl
			response["NotifyReqAuth"] = "yes"
			response["NotifyAuthKey"] = oldKey
		case "UpdateLiveSnapshotNotifyConfig":
			updateCalls++
			if got := r.Form.Get("NotifyAuthKey"); got != oldKey {
				t.Errorf("Update NotifyAuthKey mismatch")
			}
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
		}
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Error(err)
		}
	})

	r := &liveLiveSnapshotNotifyConfigResource{}
	configureResp := &fwresource.ConfigureResponse{}
	r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: testClient}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	stateModel := liveLiveSnapshotNotifyConfigResourceModel{
		Id: types.StringValue("demo.alicloud.com"), DomainName: types.StringValue("demo.alicloud.com"),
		NotifyUrl: types.StringValue(oldUrl), NotifyReqAuth: types.StringValue("yes"),
		NotifyAuthKeyVersion: types.Int64Value(1), NotifyAuthKeyPresent: types.BoolValue(true),
		RegionId: types.StringValue("cn-shanghai"), Timeouts: liveLiveSnapshotNotifyConfigUnitTimeouts(""),
	}
	planModel := stateModel
	planModel.NotifyUrl = types.StringValue(newUrl)
	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diagnostics := plan.Set(ctx, planModel); diagnostics.HasError() {
		t.Fatalf("building plan: %v", diagnostics)
	}
	config := tfsdk.Config{Schema: schemaResp.Schema, Raw: plan.Raw}

	runUpdate := func(state tfsdk.State) (liveLiveSnapshotNotifyConfigResourceModel, tfsdk.State) {
		resp := liveLiveSnapshotNotifyConfigUnitUpdateResponse()
		resp.State = tfsdk.State{Schema: schemaResp.Schema}
		r.Update(ctx, fwresource.UpdateRequest{
			Plan: plan, State: state, Config: config, Private: resp.Private,
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Update diagnostics: %v", resp.Diagnostics)
		}
		var got liveLiveSnapshotNotifyConfigResourceModel
		if diagnostics := resp.State.Get(ctx, &got); diagnostics.HasError() {
			t.Fatalf("reading updated state: %v", diagnostics)
		}
		return got, resp.State
	}

	state := tfsdk.State{Schema: schemaResp.Schema}
	if diagnostics := state.Set(ctx, stateModel); diagnostics.HasError() {
		t.Fatalf("building state: %v", diagnostics)
	}
	got, updatedState := runUpdate(state)
	if updateCalls != 1 {
		t.Fatalf("Update calls = %d, want 1", updateCalls)
	}
	if got.NotifyUrl.ValueString() != newUrl || !got.NotifyAuthKey.IsNull() || !got.NotifyAuthKeyPresent.ValueBool() || got.NotifyAuthKeyVersion.ValueInt64() != 1 {
		t.Fatalf("unexpected updated state: url=%q keyNull=%v keyPresent=%v version=%d", got.NotifyUrl.ValueString(), got.NotifyAuthKey.IsNull(), got.NotifyAuthKeyPresent.ValueBool(), got.NotifyAuthKeyVersion.ValueInt64())
	}
	got, _ = runUpdate(updatedState)
	if updateCalls != 1 {
		t.Fatalf("unchanged Update issued another write; calls = %d", updateCalls)
	}
}

func TestUnitLiveLiveSnapshotNotifyConfigPendingCreateRequiresExactMatch(t *testing.T) {
	ctx := context.Background()
	const (
		plannedUrl = "https://example.com/planned"
		remoteUrl  = "https://example.com/pre-existing"
		plannedKey = "1234567890abcdef"
		remoteKey  = "abcdef1234567890"
	)
	matched := false
	absent := false
	addCalls := 0
	deleteCalls := 0
	testClient := liveLiveSnapshotNotifyConfigUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		response := map[string]interface{}{"RequestId": "mock-request-id"}
		switch r.Form.Get("Action") {
		case "AddLiveSnapshotNotifyConfig":
			addCalls++
			w.WriteHeader(http.StatusInternalServerError)
			response["Code"] = "InternalError"
			response["Message"] = "simulated lost response"
		case "DescribeLiveSnapshotNotifyConfig":
			if absent {
				w.WriteHeader(http.StatusBadRequest)
				response["Code"] = "ConfigNotFound"
				response["Message"] = "not found"
			} else {
				response["NotifyReqAuth"] = "yes"
				response["NotifyUrl"] = remoteUrl
				response["NotifyAuthKey"] = remoteKey
				if matched {
					response["NotifyUrl"] = plannedUrl
					response["NotifyAuthKey"] = plannedKey
				}
			}
		case "DeleteLiveSnapshotNotifyConfig":
			deleteCalls++
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
		}
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Error(err)
		}
	})

	r := &liveLiveSnapshotNotifyConfigResource{}
	configureResp := &fwresource.ConfigureResponse{}
	r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: testClient}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	timeoutValue := liveLiveSnapshotNotifyConfigUnitTimeouts("50ms")
	plannedModel := liveLiveSnapshotNotifyConfigResourceModel{
		DomainName: types.StringValue("demo.alicloud.com"), NotifyUrl: types.StringValue(plannedUrl),
		NotifyReqAuth: types.StringValue("yes"), NotifyAuthKeyVersion: types.Int64Value(1),
		RegionId: types.StringValue("cn-shanghai"), Timeouts: timeoutValue,
	}
	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diagnostics := plan.Set(ctx, plannedModel); diagnostics.HasError() {
		t.Fatalf("building plan: %v", diagnostics)
	}
	configuredModel := plannedModel
	configuredModel.NotifyAuthKey = types.StringValue(plannedKey)
	configuredPlan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diagnostics := configuredPlan.Set(ctx, configuredModel); diagnostics.HasError() {
		t.Fatalf("building configured values: %v", diagnostics)
	}
	config := tfsdk.Config{Schema: schemaResp.Schema, Raw: configuredPlan.Raw}
	createResp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: plan.Raw}}
	liveLiveSnapshotNotifyConfigUnitInitPrivate(createResp)
	r.Create(ctx, fwresource.CreateRequest{Plan: plan, Config: config}, createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("ambiguous Create unexpectedly succeeded with a visible mismatched object")
	}
	pending, diagnostics := createResp.Private.GetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey)
	if diagnostics.HasError() || len(pending) == 0 {
		t.Fatalf("Create pending marker missing: get=%v create=%v", diagnostics, createResp.Diagnostics)
	}
	if addCalls == 0 {
		t.Fatal("Add was not called")
	}
	var pendingState liveLiveSnapshotNotifyConfigResourceModel
	if diagnostics := createResp.State.Get(ctx, &pendingState); diagnostics.HasError() {
		t.Fatalf("reading pending state: %v", diagnostics)
	}
	if pendingState.NotifyAuthKeyPresent.IsUnknown() || !pendingState.NotifyAuthKeyPresent.ValueBool() || !pendingState.NotifyAuthKey.IsNull() {
		t.Fatalf("pending state must keep known key presence without storing the key: present=%v keyNull=%v", pendingState.NotifyAuthKeyPresent, pendingState.NotifyAuthKey.IsNull())
	}

	readPending := func() (liveLiveSnapshotNotifyConfigResourceModel, *fwresource.ReadResponse) {
		resp := &fwresource.ReadResponse{State: createResp.State, Private: createResp.Private}
		r.Read(ctx, fwresource.ReadRequest{State: createResp.State, Private: createResp.Private}, resp)
		var got liveLiveSnapshotNotifyConfigResourceModel
		if diagnostics := resp.State.Get(ctx, &got); diagnostics.HasError() {
			t.Fatalf("reading state after refresh: %v", diagnostics)
		}
		return got, resp
	}
	got, mismatchResp := readPending()
	if !mismatchResp.Diagnostics.HasError() {
		t.Fatal("pending Read adopted a visible mismatched object")
	}
	if got.NotifyUrl.ValueString() != plannedUrl || !got.NotifyAuthKey.IsNull() {
		t.Fatalf("pending state was overwritten by the remote object: url=%q keyNull=%v", got.NotifyUrl.ValueString(), got.NotifyAuthKey.IsNull())
	}

	deleteResp := &fwresource.DeleteResponse{State: createResp.State, Private: createResp.Private}
	r.Delete(ctx, fwresource.DeleteRequest{State: createResp.State, Private: createResp.Private}, deleteResp)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("Delete unexpectedly ran with unconfirmed Create ownership")
	}
	if deleteCalls != 0 {
		t.Fatalf("Delete requests = %d, want 0", deleteCalls)
	}

	absent = true
	deleteAbsentResp := &fwresource.DeleteResponse{State: createResp.State, Private: createResp.Private}
	r.Delete(ctx, fwresource.DeleteRequest{State: createResp.State, Private: createResp.Private}, deleteAbsentResp)
	if deleteAbsentResp.Diagnostics.HasError() {
		t.Fatalf("Delete should succeed when a pending Create is confirmed absent: %v", deleteAbsentResp.Diagnostics)
	}
	if deleteCalls != 1 {
		t.Fatalf("Delete requests = %d, want 1", deleteCalls)
	}
	absent = false

	matched = true
	got, matchedResp := readPending()
	if matchedResp.Diagnostics.HasError() {
		t.Fatalf("exact-match recovery failed: %v", matchedResp.Diagnostics)
	}
	if got.NotifyUrl.ValueString() != plannedUrl || !got.NotifyAuthKeyPresent.ValueBool() || !got.NotifyAuthKey.IsNull() {
		t.Fatalf("unexpected recovered state: url=%q present=%v keyNull=%v", got.NotifyUrl.ValueString(), got.NotifyAuthKeyPresent.ValueBool(), got.NotifyAuthKey.IsNull())
	}
	pending, diagnostics = createResp.Private.GetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey)
	if diagnostics.HasError() || len(pending) != 0 {
		t.Fatalf("exact-match recovery did not clear pending state: %v", diagnostics)
	}
}

func TestUnitLiveLiveSnapshotNotifyConfigAuthKeyValidatorRedactsValue(t *testing.T) {
	secret := "Secret!Value12345"
	resp := &validator.StringResponse{}
	liveLiveSnapshotNotifyConfigAuthKeyValidator{}.ValidateString(context.Background(), validator.StringRequest{
		Path:        path.Root("notify_auth_key"),
		ConfigValue: types.StringValue(secret),
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("invalid auth key was accepted")
	}
	for _, diagnostic := range resp.Diagnostics {
		if strings.Contains(diagnostic.Summary(), secret) || strings.Contains(diagnostic.Detail(), secret) {
			t.Fatalf("validator diagnostic leaked the configured key: %v", diagnostic)
		}
	}
}

func TestUnitLiveLiveSnapshotNotifyConfigSchemaAndTimeouts(t *testing.T) {
	ctx := context.Background()
	r := &liveLiveSnapshotNotifyConfigResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	if _, ok := schemaResp.Schema.Blocks["timeouts"]; !ok {
		t.Fatal("official timeouts block is missing")
	}
	keyAttribute, ok := schemaResp.Schema.Attributes["notify_auth_key"].(interface {
		IsWriteOnly() bool
		IsComputed() bool
		IsSensitive() bool
	})
	if !ok || !keyAttribute.IsWriteOnly() || keyAttribute.IsComputed() || !keyAttribute.IsSensitive() {
		t.Fatal("notify_auth_key must be optional write-only, sensitive and non-computed")
	}
	if _, ok := schemaResp.Schema.Attributes["notify_auth_key_version"]; !ok {
		t.Fatal("notify_auth_key_version is missing")
	}
	if _, ok := schemaResp.Schema.Attributes["notify_auth_key_present"]; !ok {
		t.Fatal("notify_auth_key_present is missing")
	}

	timeoutValue := liveLiveSnapshotNotifyConfigUnitTimeouts("17ms")
	model := liveLiveSnapshotNotifyConfigResourceModel{Timeouts: timeoutValue}
	got := liveLiveSnapshotNotifyConfigState(map[string]interface{}{"NotifyReqAuth": "no"}, model)
	if !got.Timeouts.Equal(timeoutValue) {
		t.Fatal("state reconstruction dropped the configured timeouts")
	}
	duration, diagnostics := got.Timeouts.Create(ctx, liveLiveSnapshotNotifyConfigDefaultTimeout)
	if diagnostics.HasError() {
		t.Fatalf("reading non-default create timeout: %v", diagnostics)
	}
	if duration != 17*time.Millisecond {
		t.Fatalf("create timeout = %v, want 17ms", duration)
	}
}

func TestUnitLiveLiveSnapshotNotifyConfigCreateConflictDetail(t *testing.T) {
	err := tea.NewSDKError(map[string]interface{}{"statusCode": 409, "code": "ConfigAlreadyExists", "message": "already exists"})
	detail := liveLiveSnapshotNotifyConfigCreateConflictDetail("demo.alicloud.com", "cn-shanghai", err)
	for _, expected := range []string{"terraform import", liveLiveSnapshotNotifyConfigTypeName, "demo.alicloud.com", "ConfigAlreadyExists"} {
		if !strings.Contains(detail, expected) {
			t.Fatalf("conflict detail %q does not contain %q", detail, expected)
		}
	}
	nonDefault := liveLiveSnapshotNotifyConfigCreateConflictDetail("demo.alicloud.com", "cn-hangzhou", err)
	if !strings.Contains(nonDefault, "alicloud_live_live_snapshot_notify_config.<name> cn-hangzhou,demo.alicloud.com") {
		t.Fatalf("non-default conflict detail lacks region-qualified import ID: %q", nonDefault)
	}
}

func TestUnitLiveLiveSnapshotNotifyConfigOutcomeAfterDeadline(t *testing.T) {
	wrap := func(err error) error {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, liveLiveSnapshotNotifyConfigTypeName, "AddLiveSnapshotNotifyConfig", errs.AlibabaCloudSdkGoERROR)
	}
	cases := []struct {
		name        string
		err         error
		wantUnknown bool
	}{
		{name: "missing param stays definite", err: wrap(tea.NewSDKError(map[string]interface{}{"statusCode": 400, "code": "MissingParam", "message": "missing parameter"}))},
		{name: "ram forbidden stays definite", err: wrap(tea.NewSDKError(map[string]interface{}{"statusCode": 403, "code": "Forbidden.RAM", "message": "denied"}))},
		{name: "invalid region stays definite", err: wrap(tea.NewSDKError(map[string]interface{}{"statusCode": 400, "code": "InvalidRegion", "message": "invalid region"}))},
		{name: "missing domain stays definite", err: wrap(tea.NewSDKError(map[string]interface{}{"statusCode": 400, "code": "InvalidDomain.NotFound", "message": "no domain"}))},
		{name: "already exists stays definite", err: wrap(tea.NewSDKError(map[string]interface{}{"statusCode": 409, "code": "ConfigAlreadyExists", "message": "exists"}))},
		{name: "5xx stays unknown", err: wrap(tea.NewSDKError(map[string]interface{}{"statusCode": 500, "code": "InternalError", "message": "MissingParam while committing"})), wantUnknown: true},
		{name: "service unavailable stays unknown", err: wrap(tea.NewSDKError(map[string]interface{}{"statusCode": 503, "code": "ServiceUnavailable", "message": "unavailable"})), wantUnknown: true},
		{name: "body internal error stays unknown", err: wrap(tea.NewSDKError(map[string]interface{}{"statusCode": 200, "code": "InternalError", "message": "ConfigNotFound during commit"})), wantUnknown: true},
		{name: "transport timeout stays unknown", err: &net.DNSError{Err: "i/o timeout", IsTimeout: true}, wantUnknown: true},
		{name: "legacy server rejection stays definite", err: sdkerror.NewServerError(400, `{"RequestId":"req","Code":"InvalidDomain.NotFound","Message":"missing"}`, "")},
		{name: "legacy server 5xx stays unknown", err: sdkerror.NewServerError(503, `{"RequestId":"req","Code":"InternalError","Message":"MissingParam"}`, ""), wantUnknown: true},
		{name: "cancellation stays unknown", err: context.Canceled, wantUnknown: true},
		{name: "unreadable response stays unknown", err: fmt.Errorf("%w: empty body", client.ErrUnreadableResponse), wantUnknown: true},
		{name: "unsent request stays definite", err: fmt.Errorf("%w: %w", client.ErrRpcRequestNotSent, context.Canceled)},
		{name: "rejected response stays definite", err: fmt.Errorf("%w: status 400", client.ErrRpcRejectedResponse)},
		{name: "common error rejection stays definite", err: wrap(&common.Error{ErrorResponse: common.ErrorResponse{Code: "InvalidDomain.NotFound", Message: "missing"}, StatusCode: 400})},
		{name: "common error 5xx stays unknown", err: wrap(&common.Error{ErrorResponse: common.ErrorResponse{Code: "InternalError", Message: "MissingParam"}, StatusCode: 500}), wantUnknown: true},
		{name: "socket timeout stays unknown", err: wrap(tea.NewSDKError(map[string]interface{}{"statusCode": 400, "code": "SocketTimeout.Exception", "message": "read timeout"})), wantUnknown: true},
		{name: "500 with开通 message stays unknown", err: wrap(tea.NewSDKError(map[string]interface{}{"statusCode": 500, "code": "InternalError", "message": "code: 500, 您已开通过"})), wantUnknown: true},
		{name: "body 200 with开通 message stays unknown", err: wrap(tea.NewSDKError(map[string]interface{}{"statusCode": 200, "code": "InternalError", "message": "code: 500, 您已开通过"})), wantUnknown: true},
		{name: "missing param with client timeout message stays definite", err: wrap(tea.NewSDKError(map[string]interface{}{"statusCode": 400, "code": "MissingParam", "message": "Client.Timeout"})), wantUnknown: false},
		{name: "legacy missing param with client timeout message stays definite", err: sdkerror.NewServerError(400, `{"RequestId":"req","Code":"MissingParam","Message":"Client.Timeout"}`, "")},
		{name: "decodable request timeout stays unknown", err: wrap(tea.NewSDKError(map[string]interface{}{"statusCode": 408, "code": "RequestTimeout", "message": "request timeout"})), wantUnknown: true},
		{name: "legacy request timeout stays unknown", err: sdkerror.NewServerError(408, `{"RequestId":"req","Code":"RequestTimeout","Message":"timeout"}`, ""), wantUnknown: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
			defer cancel()
			<-ctx.Done()
			if got := liveLiveSnapshotNotifyConfigWriteOutcomeUnknown(ctx, tc.err); got != tc.wantUnknown {
				t.Fatalf("liveLiveSnapshotNotifyConfigWriteOutcomeUnknown(%v) = %v, want %v", tc.err, got, tc.wantUnknown)
			}
		})
	}
}

func TestUnitLiveLiveSnapshotNotifyConfigCreateLockFailBounded(t *testing.T) {
	ctx := context.Background()
	originalBackoff := liveLiveSnapshotNotifyConfigCreateRetryBackoff
	liveLiveSnapshotNotifyConfigCreateRetryBackoff = time.Millisecond
	t.Cleanup(func() { liveLiveSnapshotNotifyConfigCreateRetryBackoff = originalBackoff })
	addCalls := 0
	testClient := liveLiveSnapshotNotifyConfigUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		response := map[string]interface{}{"RequestId": "mock-request-id"}
		switch r.Form.Get("Action") {
		case "AddLiveSnapshotNotifyConfig":
			addCalls++
			w.WriteHeader(http.StatusBadRequest)
			response["Code"] = "LockFail"
			response["Message"] = "lock conflict"
		case "DescribeLiveSnapshotNotifyConfig":
			w.WriteHeader(http.StatusBadRequest)
			response["Code"] = "ConfigNotFound"
			response["Message"] = "not found"
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
		}
		_ = json.NewEncoder(w).Encode(response)
	})
	r := &liveLiveSnapshotNotifyConfigResource{}
	configureResp := &fwresource.ConfigureResponse{}
	r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: testClient}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	plannedModel := liveLiveSnapshotNotifyConfigResourceModel{
		DomainName: types.StringValue("demo.alicloud.com"), NotifyUrl: types.StringValue("https://example.com/notify"),
		NotifyReqAuth: types.StringValue("no"), NotifyAuthKeyVersion: types.Int64Value(1),
		RegionId: types.StringValue("cn-shanghai"), Timeouts: liveLiveSnapshotNotifyConfigUnitTimeouts("10s"),
	}
	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diagnostics := plan.Set(ctx, plannedModel); diagnostics.HasError() {
		t.Fatalf("building plan: %v", diagnostics)
	}
	config := tfsdk.Config{Schema: schemaResp.Schema, Raw: plan.Raw}
	createResp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: plan.Raw}}
	liveLiveSnapshotNotifyConfigUnitInitPrivate(createResp)
	r.Create(ctx, fwresource.CreateRequest{Plan: plan, Config: config}, createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("persistent LockFail unexpectedly succeeded")
	}
	wantCalls := 1 + liveLiveSnapshotNotifyConfigCreateLockFailMaxRetries
	if addCalls != wantCalls {
		t.Fatalf("Add calls = %d, want %d", addCalls, wantCalls)
	}
	if pending, diagnostics := createResp.Private.GetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey); diagnostics.HasError() || len(pending) != 0 {
		t.Fatalf("definite LockFail rejection must not keep a pending Create marker: %v", diagnostics)
	}
	var diagnosticsText strings.Builder
	for _, d := range createResp.Diagnostics {
		diagnosticsText.WriteString(d.Summary())
		diagnosticsText.WriteString(d.Detail())
	}
	if !strings.Contains(diagnosticsText.String(), "LockFail") {
		t.Fatalf("diagnostics lost the LockFail classification: %s", diagnosticsText.String())
	}
}

func TestUnitLiveLiveSnapshotNotifyConfigCreateLockFailThenExists(t *testing.T) {
	ctx := context.Background()
	const (
		plannedUrl = "https://example.com/planned"
		remoteUrl  = "https://example.com/foreign"
	)
	cases := []struct {
		name        string
		remoteUrl   string
		wantErr     bool
		wantCalls   int
		wantPending bool
	}{
		{name: "matching remote config is adopted", remoteUrl: plannedUrl, wantCalls: 2},
		{name: "mismatched remote config keeps pending identity", remoteUrl: remoteUrl, wantErr: true, wantCalls: 2, wantPending: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			originalBackoff := liveLiveSnapshotNotifyConfigCreateRetryBackoff
			liveLiveSnapshotNotifyConfigCreateRetryBackoff = time.Millisecond
			t.Cleanup(func() { liveLiveSnapshotNotifyConfigCreateRetryBackoff = originalBackoff })
			addCalls := 0
			testClient := liveLiveSnapshotNotifyConfigUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				response := map[string]interface{}{"RequestId": "mock-request-id"}
				switch r.Form.Get("Action") {
				case "AddLiveSnapshotNotifyConfig":
					addCalls++
					if addCalls == 1 {
						w.WriteHeader(http.StatusBadRequest)
						response["Code"] = "LockFail"
						response["Message"] = "lock conflict"
					} else {
						w.WriteHeader(http.StatusConflict)
						response["Code"] = "ConfigAlreadyExists"
						response["Message"] = "already exists"
					}
				case "DescribeLiveSnapshotNotifyConfig":
					response["NotifyUrl"] = tc.remoteUrl
					response["NotifyReqAuth"] = "no"
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
				}
				_ = json.NewEncoder(w).Encode(response)
			})
			r := &liveLiveSnapshotNotifyConfigResource{}
			configureResp := &fwresource.ConfigureResponse{}
			r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: testClient}, configureResp)
			if configureResp.Diagnostics.HasError() {
				t.Fatalf("configuring resource: %v", configureResp.Diagnostics)
			}
			var schemaResp fwresource.SchemaResponse
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("building schema: %v", schemaResp.Diagnostics)
			}
			plannedModel := liveLiveSnapshotNotifyConfigResourceModel{
				DomainName: types.StringValue("demo.alicloud.com"), NotifyUrl: types.StringValue(plannedUrl),
				NotifyReqAuth: types.StringValue("no"), NotifyAuthKeyVersion: types.Int64Value(1),
				RegionId: types.StringValue("cn-shanghai"), Timeouts: liveLiveSnapshotNotifyConfigUnitTimeouts("10s"),
			}
			plan := tfsdk.Plan{Schema: schemaResp.Schema}
			if diagnostics := plan.Set(ctx, plannedModel); diagnostics.HasError() {
				t.Fatalf("building plan: %v", diagnostics)
			}
			config := tfsdk.Config{Schema: schemaResp.Schema, Raw: plan.Raw}
			createResp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: plan.Raw}}
			liveLiveSnapshotNotifyConfigUnitInitPrivate(createResp)
			r.Create(ctx, fwresource.CreateRequest{Plan: plan, Config: config}, createResp)
			if got := createResp.Diagnostics.HasError(); got != tc.wantErr {
				t.Fatalf("Create hasError=%v, want %v (diagnostics: %v)", got, tc.wantErr, createResp.Diagnostics)
			}
			if addCalls != tc.wantCalls {
				t.Fatalf("Add calls = %d, want %d", addCalls, tc.wantCalls)
			}
			pending, diagnostics := createResp.Private.GetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey)
			if diagnostics.HasError() {
				t.Fatalf("reading pending marker: %v", diagnostics)
			}
			if (len(pending) > 0) != tc.wantPending {
				t.Fatalf("pending marker present=%v, want %v", len(pending) > 0, tc.wantPending)
			}
			var got liveLiveSnapshotNotifyConfigResourceModel
			if diagnostics := createResp.State.Get(ctx, &got); diagnostics.HasError() {
				t.Fatalf("reading state: %v", diagnostics)
			}
			if got.Id.ValueString() != "demo.alicloud.com" || got.NotifyUrl.ValueString() != plannedUrl {
				t.Fatalf("unexpected state identity: id=%q url=%q", got.Id.ValueString(), got.NotifyUrl.ValueString())
			}
		})
	}
}

func TestUnitLiveLiveSnapshotNotifyConfigUpdatePendingCreateGuard(t *testing.T) {
	ctx := context.Background()
	const (
		plannedUrl = "https://example.com/planned"
		newUrl     = "https://example.com/new"
		foreignUrl = "https://example.com/foreign"
	)
	type result struct {
		hasError    bool
		updateCalls int
		pendingLeft bool
	}
	cases := []struct {
		name      string
		remoteUrl string
		want      result
	}{
		{name: "mismatched remote config blocks update", remoteUrl: foreignUrl, want: result{hasError: true, updateCalls: 0, pendingLeft: true}},
		{name: "matching remote config allows update and clears pending", remoteUrl: plannedUrl, want: result{updateCalls: 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			updateCalls := 0
			postUpdateReads := 0
			testClient := liveLiveSnapshotNotifyConfigUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				response := map[string]interface{}{"RequestId": "mock-request-id"}
				switch r.Form.Get("Action") {
				case "DescribeLiveSnapshotNotifyConfig":
					notifyUrl := tc.remoteUrl
					if updateCalls > 0 {
						postUpdateReads++
						if postUpdateReads > 1 {
							notifyUrl = newUrl
						}
					}
					response["NotifyUrl"] = notifyUrl
					response["NotifyReqAuth"] = "no"
				case "UpdateLiveSnapshotNotifyConfig":
					updateCalls++
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
				}
				_ = json.NewEncoder(w).Encode(response)
			})
			r := &liveLiveSnapshotNotifyConfigResource{}
			configureResp := &fwresource.ConfigureResponse{}
			r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: testClient}, configureResp)
			if configureResp.Diagnostics.HasError() {
				t.Fatalf("configuring resource: %v", configureResp.Diagnostics)
			}
			var schemaResp fwresource.SchemaResponse
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("building schema: %v", schemaResp.Diagnostics)
			}
			stateModel := liveLiveSnapshotNotifyConfigResourceModel{
				Id: types.StringValue("demo.alicloud.com"), DomainName: types.StringValue("demo.alicloud.com"),
				NotifyUrl: types.StringValue(plannedUrl), NotifyReqAuth: types.StringValue("no"),
				NotifyAuthKeyVersion: types.Int64Value(1), NotifyAuthKeyPresent: types.BoolValue(false),
				RegionId: types.StringValue("cn-shanghai"), Timeouts: liveLiveSnapshotNotifyConfigUnitTimeouts(""),
			}
			planModel := stateModel
			planModel.NotifyUrl = types.StringValue(newUrl)
			plan := tfsdk.Plan{Schema: schemaResp.Schema}
			if diagnostics := plan.Set(ctx, planModel); diagnostics.HasError() {
				t.Fatalf("building plan: %v", diagnostics)
			}
			config := tfsdk.Config{Schema: schemaResp.Schema, Raw: plan.Raw}
			state := tfsdk.State{Schema: schemaResp.Schema}
			if diagnostics := state.Set(ctx, stateModel); diagnostics.HasError() {
				t.Fatalf("building state: %v", diagnostics)
			}
			resp := liveLiveSnapshotNotifyConfigUnitUpdateResponse()
			resp.State = tfsdk.State{Schema: schemaResp.Schema}
			if diagnostics := resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey, []byte("true")); diagnostics.HasError() {
				t.Fatalf("setting pending marker: %v", diagnostics)
			}
			r.Update(ctx, fwresource.UpdateRequest{Plan: plan, State: state, Config: config, Private: resp.Private}, resp)
			if got := resp.Diagnostics.HasError(); got != tc.want.hasError {
				t.Fatalf("Update hasError=%v, want %v (diagnostics: %v)", got, tc.want.hasError, resp.Diagnostics)
			}
			if updateCalls != tc.want.updateCalls {
				t.Fatalf("Update calls = %d, want %d", updateCalls, tc.want.updateCalls)
			}
			pending, diagnostics := resp.Private.GetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey)
			if diagnostics.HasError() {
				t.Fatalf("reading pending marker: %v", diagnostics)
			}
			if (len(pending) > 0) != tc.want.pendingLeft {
				t.Fatalf("pending marker present=%v, want %v", len(pending) > 0, tc.want.pendingLeft)
			}
		})
	}
}

func TestUnitLiveLiveSnapshotNotifyConfigImportBaselineVersionOneRotates(t *testing.T) {
	ctx := context.Background()
	const (
		oldUrl = "https://example.com/old"
		keyOne = "1234567890abcdef"
		keyTwo = "abcdef1234567890"
	)
	updateCalls := 0
	requestedKeys := make([]string, 0, 1)
	currentKey := keyOne
	testClient := liveLiveSnapshotNotifyConfigUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		response := map[string]interface{}{"RequestId": "mock-request-id"}
		switch r.Form.Get("Action") {
		case "DescribeLiveSnapshotNotifyConfig":
			response["NotifyUrl"] = oldUrl
			response["NotifyReqAuth"] = "yes"
			response["NotifyAuthKey"] = currentKey
		case "UpdateLiveSnapshotNotifyConfig":
			updateCalls++
			requestedKeys = append(requestedKeys, r.Form.Get("NotifyAuthKey"))
			currentKey = r.Form.Get("NotifyAuthKey")
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
		}
		_ = json.NewEncoder(w).Encode(response)
	})
	r := &liveLiveSnapshotNotifyConfigResource{}
	configureResp := &fwresource.ConfigureResponse{}
	r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: testClient}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	updateTimeouts := frameworktimeouts.Value{Object: types.ObjectValueMust(
		map[string]attr.Type{
			"create": types.StringType, "read": types.StringType,
			"update": types.StringType, "delete": types.StringType,
		},
		map[string]attr.Value{
			"create": types.StringNull(), "read": types.StringNull(),
			"update": types.StringValue("5m"), "delete": types.StringNull(),
		},
	)}
	stateModel := liveLiveSnapshotNotifyConfigResourceModel{
		Id: types.StringValue("demo.alicloud.com"), DomainName: types.StringValue("demo.alicloud.com"),
		NotifyUrl: types.StringValue(oldUrl), NotifyReqAuth: types.StringValue("yes"),
		NotifyAuthKeyVersion: types.Int64Null(), NotifyAuthKeyPresent: types.BoolValue(true),
		RegionId: types.StringValue("cn-shanghai"), Timeouts: updateTimeouts,
	}
	planModel := stateModel
	planModel.NotifyAuthKeyVersion = types.Int64Value(1)
	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diagnostics := plan.Set(ctx, planModel); diagnostics.HasError() {
		t.Fatalf("building plan: %v", diagnostics)
	}
	configuredModel := planModel
	configuredModel.NotifyAuthKey = types.StringValue(keyTwo)
	configuredPlan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diagnostics := configuredPlan.Set(ctx, configuredModel); diagnostics.HasError() {
		t.Fatalf("building configured values: %v", diagnostics)
	}
	config := tfsdk.Config{Schema: schemaResp.Schema, Raw: configuredPlan.Raw}
	state := tfsdk.State{Schema: schemaResp.Schema}
	if diagnostics := state.Set(ctx, stateModel); diagnostics.HasError() {
		t.Fatalf("building state: %v", diagnostics)
	}
	resp := liveLiveSnapshotNotifyConfigUnitUpdateResponse()
	resp.State = tfsdk.State{Schema: schemaResp.Schema}
	r.Update(ctx, fwresource.UpdateRequest{Plan: plan, State: state, Config: config, Private: resp.Private}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("import baseline rotation failed: %v", resp.Diagnostics)
	}
	if updateCalls != 1 || len(requestedKeys) != 1 || requestedKeys[0] != keyTwo {
		t.Fatalf("import baseline rotation calls=%d keys=%v, want one key=%q", updateCalls, requestedKeys, keyTwo)
	}
	var applied liveLiveSnapshotNotifyConfigResourceModel
	if diagnostics := resp.State.Get(ctx, &applied); diagnostics.HasError() {
		t.Fatalf("reading applied state: %v", diagnostics)
	}
	if applied.NotifyAuthKeyVersion.ValueInt64() != 1 || !applied.NotifyAuthKeyPresent.ValueBool() {
		t.Fatalf("unexpected applied state: version=%d present=%v", applied.NotifyAuthKeyVersion.ValueInt64(), applied.NotifyAuthKeyPresent.ValueBool())
	}
}

func TestUnitLiveLiveSnapshotNotifyConfigUpdatePendingRotationErrorsAndRetries(t *testing.T) {
	ctx := context.Background()
	const (
		oldUrl = "https://example.com/old"
		keyOne = "1234567890abcdef"
		keyTwo = "abcdef1234567890"
	)
	updateCalls := 0
	requestedKeys := make([]string, 0, 2)
	delayed := true
	currentKey := keyOne
	testClient := liveLiveSnapshotNotifyConfigUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		response := map[string]interface{}{"RequestId": "mock-request-id"}
		switch r.Form.Get("Action") {
		case "DescribeLiveSnapshotNotifyConfig":
			key := currentKey
			if delayed {
				key = keyOne
			}
			response["NotifyUrl"] = oldUrl
			response["NotifyReqAuth"] = "yes"
			response["NotifyAuthKey"] = key
		case "UpdateLiveSnapshotNotifyConfig":
			updateCalls++
			requestedKeys = append(requestedKeys, r.Form.Get("NotifyAuthKey"))
			currentKey = r.Form.Get("NotifyAuthKey")
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
		}
		_ = json.NewEncoder(w).Encode(response)
	})
	r := &liveLiveSnapshotNotifyConfigResource{}
	configureResp := &fwresource.ConfigureResponse{}
	r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: testClient}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	updateTimeouts := frameworktimeouts.Value{Object: types.ObjectValueMust(
		map[string]attr.Type{
			"create": types.StringType, "read": types.StringType,
			"update": types.StringType, "delete": types.StringType,
		},
		map[string]attr.Value{
			"create": types.StringNull(), "read": types.StringNull(),
			"update": types.StringValue("5s"), "delete": types.StringNull(),
		},
	)}
	stateModel := liveLiveSnapshotNotifyConfigResourceModel{
		Id: types.StringValue("demo.alicloud.com"), DomainName: types.StringValue("demo.alicloud.com"),
		NotifyUrl: types.StringValue(oldUrl), NotifyReqAuth: types.StringValue("yes"),
		NotifyAuthKeyVersion: types.Int64Value(1), NotifyAuthKeyPresent: types.BoolValue(true),
		RegionId: types.StringValue("cn-shanghai"), Timeouts: updateTimeouts,
	}
	planModel := stateModel
	planModel.NotifyAuthKeyVersion = types.Int64Value(2)
	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diagnostics := plan.Set(ctx, planModel); diagnostics.HasError() {
		t.Fatalf("building plan: %v", diagnostics)
	}
	configuredModel := planModel
	configuredModel.NotifyAuthKey = types.StringValue(keyTwo)
	configuredPlan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diagnostics := configuredPlan.Set(ctx, configuredModel); diagnostics.HasError() {
		t.Fatalf("building configured values: %v", diagnostics)
	}
	config := tfsdk.Config{Schema: schemaResp.Schema, Raw: configuredPlan.Raw}
	state := tfsdk.State{Schema: schemaResp.Schema}
	if diagnostics := state.Set(ctx, stateModel); diagnostics.HasError() {
		t.Fatalf("building state: %v", diagnostics)
	}
	firstResp := liveLiveSnapshotNotifyConfigUnitUpdateResponse()
	firstResp.State = tfsdk.State{Schema: schemaResp.Schema}
	r.Update(ctx, fwresource.UpdateRequest{Plan: plan, State: state, Config: config, Private: firstResp.Private}, firstResp)
	if !firstResp.Diagnostics.HasError() {
		t.Fatalf("delayed rotation should return an explicit error instead of an inconsistent state")
	}
	if updateCalls != 1 || len(requestedKeys) != 1 || requestedKeys[0] != keyTwo {
		t.Fatalf("first Update calls=%d keys=%v, want one key=%q", updateCalls, requestedKeys, keyTwo)
	}
	delayed = false
	secondResp := liveLiveSnapshotNotifyConfigUnitUpdateResponse()
	secondResp.State = tfsdk.State{Schema: schemaResp.Schema}
	r.Update(ctx, fwresource.UpdateRequest{Plan: plan, State: state, Config: config, Private: secondResp.Private}, secondResp)
	if secondResp.Diagnostics.HasError() {
		t.Fatalf("retry Update after readback recovery failed: %v", secondResp.Diagnostics)
	}
	if updateCalls != 2 || len(requestedKeys) != 2 || requestedKeys[1] != keyTwo {
		t.Fatalf("retry Update did not resend the configured key: calls=%d keys=%v", updateCalls, requestedKeys)
	}
	var applied liveLiveSnapshotNotifyConfigResourceModel
	if diagnostics := secondResp.State.Get(ctx, &applied); diagnostics.HasError() {
		t.Fatalf("reading applied state: %v", diagnostics)
	}
	if applied.NotifyAuthKeyVersion.ValueInt64() != 2 || !applied.NotifyAuthKeyPresent.ValueBool() {
		t.Fatalf("unexpected applied state after retry: version=%d present=%v", applied.NotifyAuthKeyVersion.ValueInt64(), applied.NotifyAuthKeyPresent.ValueBool())
	}
}

func TestUnitLiveLiveSnapshotNotifyConfigCreateLockFailThenUnknownKeepsPending(t *testing.T) {
	ctx := context.Background()
	originalBackoff := liveLiveSnapshotNotifyConfigCreateRetryBackoff
	liveLiveSnapshotNotifyConfigCreateRetryBackoff = time.Millisecond
	t.Cleanup(func() { liveLiveSnapshotNotifyConfigCreateRetryBackoff = originalBackoff })
	addCalls := 0
	testClient := liveLiveSnapshotNotifyConfigUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		response := map[string]interface{}{"RequestId": "mock-request-id"}
		switch r.Form.Get("Action") {
		case "AddLiveSnapshotNotifyConfig":
			addCalls++
			if addCalls == 1 {
				w.WriteHeader(http.StatusBadRequest)
				response["Code"] = "LockFail"
				response["Message"] = "lock conflict"
			} else {
				w.WriteHeader(http.StatusInternalServerError)
				response["Code"] = "InternalError"
				response["Message"] = "simulated lost response"
			}
		case "DescribeLiveSnapshotNotifyConfig":
			w.WriteHeader(http.StatusBadRequest)
			response["Code"] = "ConfigNotFound"
			response["Message"] = "not found"
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
		}
		_ = json.NewEncoder(w).Encode(response)
	})
	r := &liveLiveSnapshotNotifyConfigResource{}
	configureResp := &fwresource.ConfigureResponse{}
	r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: testClient}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	plannedModel := liveLiveSnapshotNotifyConfigResourceModel{
		DomainName: types.StringValue("demo.alicloud.com"), NotifyUrl: types.StringValue("https://example.com/notify"),
		NotifyReqAuth: types.StringValue("no"), NotifyAuthKeyVersion: types.Int64Value(1),
		RegionId: types.StringValue("cn-shanghai"), Timeouts: liveLiveSnapshotNotifyConfigUnitTimeouts("1s"),
	}
	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diagnostics := plan.Set(ctx, plannedModel); diagnostics.HasError() {
		t.Fatalf("building plan: %v", diagnostics)
	}
	config := tfsdk.Config{Schema: schemaResp.Schema, Raw: plan.Raw}
	createResp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: plan.Raw}}
	liveLiveSnapshotNotifyConfigUnitInitPrivate(createResp)
	r.Create(ctx, fwresource.CreateRequest{Plan: plan, Config: config}, createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("ambiguous Create after LockFail unexpectedly succeeded")
	}
	if addCalls != 2 {
		t.Fatalf("Add calls = %d, want 2", addCalls)
	}
	pending, diagnostics := createResp.Private.GetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey)
	if diagnostics.HasError() || len(pending) == 0 {
		t.Fatalf("ambiguous Create after LockFail dropped the pending identity: %v", diagnostics)
	}
	var got liveLiveSnapshotNotifyConfigResourceModel
	if diagnostics := createResp.State.Get(ctx, &got); diagnostics.HasError() {
		t.Fatalf("reading pending state: %v", diagnostics)
	}
	if got.Id.ValueString() != "demo.alicloud.com" || got.NotifyUrl.ValueString() != "https://example.com/notify" {
		t.Fatalf("unexpected pending identity: id=%q url=%q", got.Id.ValueString(), got.NotifyUrl.ValueString())
	}
}

func TestUnitLiveLiveSnapshotNotifyConfigCreateReadbackUnconfirmed(t *testing.T) {
	ctx := context.Background()
	const (
		plannedUrl = "https://example.com/planned"
		plannedKey = "1234567890abcdef"
	)
	for _, tc := range []struct {
		name          string
		describeError bool
	}{
		{name: "readback timeout"},
		{name: "readback error", describeError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			visible := false
			describeError := tc.describeError
			addCalls := 0
			testClient := liveLiveSnapshotNotifyConfigUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				response := map[string]interface{}{"RequestId": "mock-request-id"}
				switch r.Form.Get("Action") {
				case "AddLiveSnapshotNotifyConfig":
					addCalls++
				case "DescribeLiveSnapshotNotifyConfig":
					if describeError {
						w.WriteHeader(http.StatusInternalServerError)
						response["Code"] = "InternalError"
						response["Message"] = "simulated describe failure"
					} else {
						response["NotifyReqAuth"] = "yes"
						response["NotifyUrl"] = ""
						if visible {
							response["NotifyUrl"] = plannedUrl
							response["NotifyAuthKey"] = plannedKey
						}
					}
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
				}
				_ = json.NewEncoder(w).Encode(response)
			})
			r := &liveLiveSnapshotNotifyConfigResource{}
			configureResp := &fwresource.ConfigureResponse{}
			r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: testClient}, configureResp)
			if configureResp.Diagnostics.HasError() {
				t.Fatalf("configuring resource: %v", configureResp.Diagnostics)
			}
			var schemaResp fwresource.SchemaResponse
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("building schema: %v", schemaResp.Diagnostics)
			}
			plannedModel := liveLiveSnapshotNotifyConfigResourceModel{
				DomainName: types.StringValue("demo.alicloud.com"), NotifyUrl: types.StringValue(plannedUrl),
				NotifyReqAuth: types.StringValue("yes"), NotifyAuthKeyVersion: types.Int64Value(1),
				RegionId: types.StringValue("cn-shanghai"), Timeouts: liveLiveSnapshotNotifyConfigUnitTimeouts("50ms"),
			}
			plan := tfsdk.Plan{Schema: schemaResp.Schema}
			if diagnostics := plan.Set(ctx, plannedModel); diagnostics.HasError() {
				t.Fatalf("building plan: %v", diagnostics)
			}
			configuredModel := plannedModel
			configuredModel.NotifyAuthKey = types.StringValue(plannedKey)
			configuredPlan := tfsdk.Plan{Schema: schemaResp.Schema}
			if diagnostics := configuredPlan.Set(ctx, configuredModel); diagnostics.HasError() {
				t.Fatalf("building configured values: %v", diagnostics)
			}
			config := tfsdk.Config{Schema: schemaResp.Schema, Raw: configuredPlan.Raw}
			createResp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: plan.Raw}}
			liveLiveSnapshotNotifyConfigUnitInitPrivate(createResp)
			r.Create(ctx, fwresource.CreateRequest{Plan: plan, Config: config}, createResp)
			if !createResp.Diagnostics.HasError() {
				t.Fatal("unconfirmed Create must fail instead of reporting success")
			}
			if !liveLiveSnapshotNotifyConfigUnitHasDiagnostic(createResp.Diagnostics, "readback not confirmed") {
				t.Fatalf("unexpected Create diagnostics: %v", createResp.Diagnostics)
			}
			if addCalls != 1 {
				t.Fatalf("Add calls = %d, want 1", addCalls)
			}
			pending, diagnostics := createResp.Private.GetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey)
			if diagnostics.HasError() || len(pending) == 0 {
				t.Fatalf("pending Create identity missing: %v", diagnostics)
			}
			var pendingState liveLiveSnapshotNotifyConfigResourceModel
			if diagnostics := createResp.State.Get(ctx, &pendingState); diagnostics.HasError() {
				t.Fatalf("reading pending state: %v", diagnostics)
			}
			if pendingState.Id.ValueString() != "demo.alicloud.com" || !pendingState.NotifyAuthKeyPresent.ValueBool() || !pendingState.NotifyAuthKey.IsNull() {
				t.Fatalf("unexpected pending identity: id=%q present=%v keyNull=%v", pendingState.Id.ValueString(), pendingState.NotifyAuthKeyPresent.ValueBool(), pendingState.NotifyAuthKey.IsNull())
			}

			visible = true
			describeError = false
			readResp := &fwresource.ReadResponse{State: createResp.State, Private: createResp.Private}
			r.Read(ctx, fwresource.ReadRequest{State: createResp.State, Private: createResp.Private}, readResp)
			if readResp.Diagnostics.HasError() {
				t.Fatalf("refresh after readback recovery failed: %v", readResp.Diagnostics)
			}
			var adopted liveLiveSnapshotNotifyConfigResourceModel
			if diagnostics := readResp.State.Get(ctx, &adopted); diagnostics.HasError() {
				t.Fatalf("reading adopted state: %v", diagnostics)
			}
			if adopted.NotifyUrl.ValueString() != plannedUrl || !adopted.NotifyAuthKeyPresent.ValueBool() || !adopted.NotifyAuthKey.IsNull() {
				t.Fatalf("unexpected adopted state: url=%q present=%v keyNull=%v", adopted.NotifyUrl.ValueString(), adopted.NotifyAuthKeyPresent.ValueBool(), adopted.NotifyAuthKey.IsNull())
			}
			if pending, diagnostics := readResp.Private.GetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey); diagnostics.HasError() || len(pending) != 0 {
				t.Fatalf("pending marker not cleared after adoption: %v", diagnostics)
			}
		})
	}
}

func TestUnitLiveLiveSnapshotNotifyConfigCreateReadbackConfirmed(t *testing.T) {
	ctx := context.Background()
	const (
		plannedUrl = "https://example.com/planned"
		plannedKey = "1234567890abcdef"
	)
	addCalls := 0
	testClient := liveLiveSnapshotNotifyConfigUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		response := map[string]interface{}{"RequestId": "mock-request-id"}
		switch r.Form.Get("Action") {
		case "AddLiveSnapshotNotifyConfig":
			addCalls++
		case "DescribeLiveSnapshotNotifyConfig":
			response["NotifyUrl"] = plannedUrl
			response["NotifyReqAuth"] = "yes"
			response["NotifyAuthKey"] = plannedKey
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
		}
		_ = json.NewEncoder(w).Encode(response)
	})
	r := &liveLiveSnapshotNotifyConfigResource{}
	configureResp := &fwresource.ConfigureResponse{}
	r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: testClient}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	plannedModel := liveLiveSnapshotNotifyConfigResourceModel{
		DomainName: types.StringValue("demo.alicloud.com"), NotifyUrl: types.StringValue(plannedUrl),
		NotifyReqAuth: types.StringValue("yes"), NotifyAuthKeyVersion: types.Int64Value(1),
		RegionId: types.StringValue("cn-shanghai"), Timeouts: liveLiveSnapshotNotifyConfigUnitTimeouts("5s"),
	}
	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diagnostics := plan.Set(ctx, plannedModel); diagnostics.HasError() {
		t.Fatalf("building plan: %v", diagnostics)
	}
	configuredModel := plannedModel
	configuredModel.NotifyAuthKey = types.StringValue(plannedKey)
	configuredPlan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diagnostics := configuredPlan.Set(ctx, configuredModel); diagnostics.HasError() {
		t.Fatalf("building configured values: %v", diagnostics)
	}
	config := tfsdk.Config{Schema: schemaResp.Schema, Raw: configuredPlan.Raw}
	createResp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: plan.Raw}}
	liveLiveSnapshotNotifyConfigUnitInitPrivate(createResp)
	r.Create(ctx, fwresource.CreateRequest{Plan: plan, Config: config}, createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("confirmed Create failed: %v", createResp.Diagnostics)
	}
	if addCalls != 1 {
		t.Fatalf("Add calls = %d, want 1", addCalls)
	}
	var applied liveLiveSnapshotNotifyConfigResourceModel
	if diagnostics := createResp.State.Get(ctx, &applied); diagnostics.HasError() {
		t.Fatalf("reading state: %v", diagnostics)
	}
	if applied.NotifyUrl.ValueString() != plannedUrl || !applied.NotifyAuthKeyPresent.ValueBool() || !applied.NotifyAuthKey.IsNull() {
		t.Fatalf("unexpected state: url=%q present=%v keyNull=%v", applied.NotifyUrl.ValueString(), applied.NotifyAuthKeyPresent.ValueBool(), applied.NotifyAuthKey.IsNull())
	}
	if pending, diagnostics := createResp.Private.GetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey); diagnostics.HasError() || len(pending) != 0 {
		t.Fatalf("confirmed Create kept pending marker: %v", diagnostics)
	}
}

func TestUnitLiveLiveSnapshotNotifyConfigUpdateReadbackUnconfirmed(t *testing.T) {
	ctx := context.Background()
	const (
		oldUrl   = "https://example.com/old"
		newUrl   = "https://example.com/new"
		driftUrl = "https://example.com/drift"
		keyOne   = "1234567890abcdef"
	)
	for _, tc := range []struct {
		name          string
		changeUrl     bool
		describeError bool
	}{
		{name: "readback timeout", changeUrl: true},
		{name: "readback error", changeUrl: true, describeError: true},
		{name: "unchanged plan rejects unconfirmed readback"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			visible := false
			describeError := tc.describeError
			updateCalls := 0
			currentUrl := oldUrl
			testClient := liveLiveSnapshotNotifyConfigUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				response := map[string]interface{}{"RequestId": "mock-request-id"}
				switch r.Form.Get("Action") {
				case "DescribeLiveSnapshotNotifyConfig":
					if describeError && updateCalls > 0 {
						w.WriteHeader(http.StatusInternalServerError)
						response["Code"] = "InternalError"
						response["Message"] = "simulated describe failure"
					} else {
						response["NotifyUrl"] = driftUrl
						if visible {
							response["NotifyUrl"] = currentUrl
						}
						response["NotifyReqAuth"] = "yes"
						response["NotifyAuthKey"] = keyOne
					}
				case "UpdateLiveSnapshotNotifyConfig":
					updateCalls++
					currentUrl = r.Form.Get("NotifyUrl")
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
				}
				_ = json.NewEncoder(w).Encode(response)
			})
			r := &liveLiveSnapshotNotifyConfigResource{}
			configureResp := &fwresource.ConfigureResponse{}
			r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: testClient}, configureResp)
			if configureResp.Diagnostics.HasError() {
				t.Fatalf("configuring resource: %v", configureResp.Diagnostics)
			}
			var schemaResp fwresource.SchemaResponse
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("building schema: %v", schemaResp.Diagnostics)
			}
			updateTimeouts := frameworktimeouts.Value{Object: types.ObjectValueMust(
				map[string]attr.Type{
					"create": types.StringType, "read": types.StringType,
					"update": types.StringType, "delete": types.StringType,
				},
				map[string]attr.Value{
					"create": types.StringNull(), "read": types.StringNull(),
					"update": types.StringValue("50ms"), "delete": types.StringNull(),
				},
			)}
			retryTimeouts := frameworktimeouts.Value{Object: types.ObjectValueMust(
				map[string]attr.Type{
					"create": types.StringType, "read": types.StringType,
					"update": types.StringType, "delete": types.StringType,
				},
				map[string]attr.Value{
					"create": types.StringNull(), "read": types.StringNull(),
					"update": types.StringValue("5s"), "delete": types.StringNull(),
				},
			)}
			stateModel := liveLiveSnapshotNotifyConfigResourceModel{
				Id: types.StringValue("demo.alicloud.com"), DomainName: types.StringValue("demo.alicloud.com"),
				NotifyUrl: types.StringValue(oldUrl), NotifyReqAuth: types.StringValue("yes"),
				NotifyAuthKeyVersion: types.Int64Value(1), NotifyAuthKeyPresent: types.BoolValue(true),
				RegionId: types.StringValue("cn-shanghai"), Timeouts: updateTimeouts,
			}
			planModel := stateModel
			if tc.changeUrl {
				planModel.NotifyUrl = types.StringValue(newUrl)
			}
			plan := tfsdk.Plan{Schema: schemaResp.Schema}
			if diagnostics := plan.Set(ctx, planModel); diagnostics.HasError() {
				t.Fatalf("building plan: %v", diagnostics)
			}
			configuredModel := planModel
			configuredModel.NotifyAuthKey = types.StringValue(keyOne)
			configuredPlan := tfsdk.Plan{Schema: schemaResp.Schema}
			if diagnostics := configuredPlan.Set(ctx, configuredModel); diagnostics.HasError() {
				t.Fatalf("building configured values: %v", diagnostics)
			}
			config := tfsdk.Config{Schema: schemaResp.Schema, Raw: configuredPlan.Raw}
			retryPlanModel := planModel
			retryPlanModel.Timeouts = retryTimeouts
			retryPlan := tfsdk.Plan{Schema: schemaResp.Schema}
			if diagnostics := retryPlan.Set(ctx, retryPlanModel); diagnostics.HasError() {
				t.Fatalf("building retry plan: %v", diagnostics)
			}
			state := tfsdk.State{Schema: schemaResp.Schema}
			if diagnostics := state.Set(ctx, stateModel); diagnostics.HasError() {
				t.Fatalf("building state: %v", diagnostics)
			}
			firstResp := liveLiveSnapshotNotifyConfigUnitUpdateResponse()
			firstResp.State = state
			r.Update(ctx, fwresource.UpdateRequest{Plan: plan, State: state, Config: config, Private: firstResp.Private}, firstResp)
			if !firstResp.Diagnostics.HasError() {
				t.Fatal("unconfirmed Update must fail instead of reporting success")
			}
			if !liveLiveSnapshotNotifyConfigUnitHasDiagnostic(firstResp.Diagnostics, "readback not confirmed") {
				t.Fatalf("unexpected Update diagnostics: %v", firstResp.Diagnostics)
			}
			wantUpdates := 0
			if tc.changeUrl {
				wantUpdates = 1
			}
			if updateCalls != wantUpdates {
				t.Fatalf("Update calls = %d, want %d", updateCalls, wantUpdates)
			}
			var preserved liveLiveSnapshotNotifyConfigResourceModel
			if diagnostics := firstResp.State.Get(ctx, &preserved); diagnostics.HasError() {
				t.Fatalf("reading preserved state: %v", diagnostics)
			}
			if preserved.NotifyUrl.ValueString() != oldUrl {
				t.Fatalf("failed Update changed state NotifyUrl to %q, want %q", preserved.NotifyUrl.ValueString(), oldUrl)
			}

			visible = true
			describeError = false
			secondResp := liveLiveSnapshotNotifyConfigUnitUpdateResponse()
			secondResp.State = tfsdk.State{Schema: schemaResp.Schema}
			r.Update(ctx, fwresource.UpdateRequest{Plan: retryPlan, State: state, Config: config, Private: secondResp.Private}, secondResp)
			if secondResp.Diagnostics.HasError() {
				t.Fatalf("retry Update after readback recovery failed: %v", secondResp.Diagnostics)
			}
			var applied liveLiveSnapshotNotifyConfigResourceModel
			if diagnostics := secondResp.State.Get(ctx, &applied); diagnostics.HasError() {
				t.Fatalf("reading applied state: %v", diagnostics)
			}
			wantUrl := oldUrl
			if tc.changeUrl {
				wantUrl = newUrl
			}
			if applied.NotifyUrl.ValueString() != wantUrl || !applied.NotifyAuthKeyPresent.ValueBool() {
				t.Fatalf("unexpected applied state: url=%q present=%v", applied.NotifyUrl.ValueString(), applied.NotifyAuthKeyPresent.ValueBool())
			}
		})
	}
}

func liveLiveSnapshotNotifyConfigUnitHasDiagnostic(diagnostics diag.Diagnostics, text string) bool {
	for _, diagnostic := range diagnostics {
		if strings.Contains(diagnostic.Summary(), text) || strings.Contains(diagnostic.Detail(), text) {
			return true
		}
	}
	return false
}
