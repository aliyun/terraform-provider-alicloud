// The internal package test covers private request-building, readback,
// not-found classification and default-version orchestration helpers plus the
// authorization and idempotency error semantics that the shared fully-authorized
// ACC account cannot produce. Per directory-standards this is the single
// complementary <owner>_unit_test.go for the resource.
package threatdetection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	tea "github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	frameworktimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnitNormalizationRulePreserveReadOnlyOutputs(t *testing.T) {
	request := map[string]interface{}{}
	normalizationRulePreserveReadOnlyOutputs(request, map[string]interface{}{
		"OrderField":           "Id",
		"NormalizationRuleIds": []interface{}{"nr-b", "nr-a"},
	})
	if request["OrderField"] != "Id" {
		t.Fatalf("OrderField = %v, want Id", request["OrderField"])
	}
	if request["NormalizationRuleIds"] != `["nr-b","nr-a"]` {
		t.Fatalf("NormalizationRuleIds = %v, want JSON array string", request["NormalizationRuleIds"])
	}

	empty := map[string]interface{}{}
	normalizationRulePreserveReadOnlyOutputs(empty, map[string]interface{}{
		"OrderField":           "",
		"NormalizationRuleIds": []interface{}{},
	})
	if len(empty) != 0 {
		t.Fatalf("empty current values must not be sent, got %v", empty)
	}
}

func TestUnitNormalizationRuleRequestReflected(t *testing.T) {
	rule := map[string]interface{}{
		"NormalizationRuleName": "rule",
		"ExtendFieldStoreMode":  "pack",
	}
	request := map[string]interface{}{
		"Lang":                         "zh",
		"NormalizationRuleId":          "nr-1",
		"NormalizationRuleIds":         `["nr-1"]`,
		"NormalizationRuleName":        "rule",
		"NormalizationRuleDescription": "",
		"ExtendContentPacked":          "disabled",
		"ExtendFieldStoreMode":         "pack",
	}
	if reflected, mismatch := normalizationRuleRequestReflected(rule, request); !reflected {
		t.Fatalf("expected reflected, got mismatch %q", mismatch)
	}

	request["ExtendFieldStoreMode"] = "flat"
	reflected, mismatch := normalizationRuleRequestReflected(rule, request)
	if reflected {
		t.Fatal("expected a mismatch for ExtendFieldStoreMode")
	}
	if !strings.Contains(mismatch, "ExtendFieldStoreMode") || !strings.Contains(mismatch, `"flat"`) || !strings.Contains(mismatch, `"pack"`) {
		t.Fatalf("mismatch detail = %q", mismatch)
	}

	rule["NormalizationRuleFormat"] = "spl"
	request["ExtendFieldStoreMode"] = "pack"
	request["NormalizationRuleFormat"] = "SPL"
	if reflected, mismatch := normalizationRuleRequestReflected(rule, request); !reflected {
		t.Fatalf("the rule format must match case-insensitively, got mismatch %q", mismatch)
	}
}

func TestUnitNormalizationRuleUpdateRequestDescriptionClear(t *testing.T) {
	plan := normalizationRuleResourceModel{
		NormalizationRuleName:         types.StringValue("rule"),
		NormalizationRuleFormat:       types.StringValue("spl"),
		NormalizationRuleExpression:   types.StringValue("*"),
		NormalizationCategoryId:       types.StringValue("NETWORK_CATEGORY"),
		NormalizationSchemaId:         types.StringValue("HTTP_ACTIVITY"),
		VendorId:                      types.StringValue("general"),
		ProductId:                     types.StringValue("general"),
		NormalizationRuleMode:         types.StringValue("both"),
		NormalizationRuleDescription:  types.StringNull(),
		NormalizationRuleType:         types.StringUnknown(),
		NormalizationSecurityDomainId: types.StringUnknown(),
		ExtendContentPacked:           types.StringUnknown(),
		ExtendFieldStoreMode:          types.StringUnknown(),
	}

	request := normalizationRuleUpdateRequest(plan, map[string]interface{}{
		"NormalizationRuleDescription": "remote description",
		"NormalizationRuleType":        "custom",
		"ExtendContentPacked":          "enabled",
		"ExtendFieldStoreMode":         "pack",
	})
	if request["NormalizationRuleDescription"] != "" {
		t.Fatalf("NormalizationRuleDescription = %v, want an explicit clear", request["NormalizationRuleDescription"])
	}
	if request["NormalizationRuleType"] != "custom" || request["ExtendContentPacked"] != "enabled" || request["ExtendFieldStoreMode"] != "pack" {
		t.Fatalf("optional+computed fields were not retained from the remote object: %v", request)
	}

	plan.NormalizationRuleDescription = types.StringValue("new")
	request = normalizationRuleUpdateRequest(plan, map[string]interface{}{})
	if request["NormalizationRuleDescription"] != "new" {
		t.Fatalf("NormalizationRuleDescription = %v, want new", request["NormalizationRuleDescription"])
	}
}

func TestUnitNormalizationRuleTypedNotFoundThroughComplexError(t *testing.T) {
	wrap := func(cause error) error {
		return errs.WrapErrorf(cause, errs.DefaultErrorMsg, "nr-1", "GetNormalizationRule", errs.AlibabaCloudSdkGoERROR)
	}
	notFound := &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("NotFound")}
	if !normalizationRuleIsTypedNotFound(wrap(notFound)) {
		t.Fatal("typed 404 wrapped in ComplexError must be recognized as not found")
	}
	if !normalizationRuleIsTypedNotFound(wrap(wrap(notFound))) {
		t.Fatal("nested ComplexError layers must still resolve the typed 404")
	}
	if !normalizationRuleIsTypedNotFound(fmt.Errorf("outer: %w", wrap(notFound))) {
		t.Fatal("standard Unwrap layers above ComplexError must still resolve the typed 404")
	}
	if !normalizationRuleIsTypedNotFound(notFound) {
		t.Fatal("direct typed 404 must be recognized")
	}
	forbidden := &tea.SDKError{
		StatusCode: tea.Int(403),
		Code:       tea.String("APINotAuthorize"),
		Message:    tea.String("path /404 is forbidden"),
	}
	if normalizationRuleIsTypedNotFound(wrap(forbidden)) {
		t.Fatal("403 carrying 404 text must stay an error")
	}
	if normalizationRuleIsTypedNotFound(wrap(errors.New("404 Not Found"))) {
		t.Fatal("plain error text must not be classified as not found")
	}
	if normalizationRuleIsTypedNotFound(nil) {
		t.Fatal("nil must not be classified as not found")
	}
}

// normalizationRuleAPIFailure describes one API response the fake service
// returns instead of the normal payload.
type normalizationRuleAPIFailure struct {
	status  int
	code    string
	message string
}

// normalizationRuleFakeAPI serves the cloud-siem normalization rule actions so
// the resource paths can be driven end to end without a cloud account.
type normalizationRuleFakeAPI struct {
	mu            sync.Mutex
	rule          map[string]interface{}
	versions      map[int]map[string]interface{}
	failures      map[string]normalizationRuleAPIFailure
	calls         map[string]int
	lastVersion   string
	absentGetCall int
	domainGuard   bool
	getDomains    []string
}

func newNormalizationRuleFakeAPI() *normalizationRuleFakeAPI {
	return &normalizationRuleFakeAPI{
		rule:     normalizationRuleAPIRule(1),
		failures: map[string]normalizationRuleAPIFailure{},
		calls:    map[string]int{},
	}
}

func (f *normalizationRuleFakeAPI) lastVersionValue() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lastVersion
}

func normalizationRuleAPIRule(version int) map[string]interface{} {
	return normalizationRuleAPIRuleVariant(version, "*")
}

func normalizationRuleAPIRuleVariant(version int, expression string) map[string]interface{} {
	return map[string]interface{}{
		"NormalizationRuleId":           "nr-fake-1",
		"NormalizationRuleName":         "rule",
		"NormalizationRuleType":         "custom",
		"NormalizationRuleFormat":       "spl",
		"NormalizationRuleExpression":   expression,
		"NormalizationCategoryId":       "NETWORK_CATEGORY",
		"NormalizationSchemaId":         "HTTP_ACTIVITY",
		"VendorId":                      "general",
		"ProductId":                     "general",
		"NormalizationRuleMode":         "both",
		"NormalizationSecurityDomainId": "NETWORK_AND_WEB_SECURITY",
		"ExtendContentPacked":           "disabled",
		"ExtendFieldStoreMode":          "flat",
		"NormalizationRuleVersion":      version,
		"NormalizationRuleStatus":       "enabled",
		"NormalizationFieldSource":      "normalized",
	}
}

func (f *normalizationRuleFakeAPI) count(action string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[action]
}

func (f *normalizationRuleFakeAPI) recordedGetDomains() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.getDomains...)
}

func (f *normalizationRuleFakeAPI) applyForm(r *http.Request) {
	if f.rule == nil {
		return
	}
	for _, key := range []string{
		"NormalizationRuleName", "NormalizationRuleDescription", "NormalizationRuleFormat",
		"NormalizationRuleExpression", "NormalizationCategoryId", "NormalizationSchemaId",
		"VendorId", "ProductId", "NormalizationRuleMode", "NormalizationSecurityDomainId",
		"ExtendContentPacked", "ExtendFieldStoreMode",
	} {
		if values, ok := r.Form[key]; ok && len(values) > 0 {
			f.rule[key] = values[0]
		}
	}
}

func (f *normalizationRuleFakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	action := r.FormValue("Action")
	f.mu.Lock()
	f.calls[action]++
	callNo := f.calls[action]
	if action == "GetNormalizationRule" {
		f.getDomains = append(f.getDomains, r.FormValue("NormalizationSecurityDomainId"))
	}
	failure, failing := f.failures[action]
	absentGet := action == "GetNormalizationRule" && f.absentGetCall == callNo
	domainGuarded := false
	if (action == "GetNormalizationRule" || action == "UpdateNormalizationRule") && f.domainGuard && f.rule != nil {
		requested := r.FormValue("NormalizationSecurityDomainId")
		current, _ := f.rule["NormalizationSecurityDomainId"].(string)
		if requested != "" && current != "" && requested != current {
			domainGuarded = true
		}
	}
	f.mu.Unlock()

	write := func(status int, body map[string]interface{}) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(body)
	}

	if absentGet {
		write(http.StatusBadRequest, map[string]interface{}{
			"Code":      "InvalidParameter",
			"Message":   "InvalidParameter: locate_rule failed to find the normalization rule",
			"RequestId": "req-absent",
		})
		return
	}
	if domainGuarded {
		write(http.StatusBadRequest, map[string]interface{}{
			"Code":      "InvalidParameter",
			"Message":   "InvalidParameter: domain_scope_ok check failed for the normalization security domain",
			"RequestId": "req-domain",
		})
		return
	}
	if failing {
		write(failure.status, map[string]interface{}{
			"Code":      failure.code,
			"Message":   failure.message,
			"RequestId": "req-" + action,
		})
		return
	}

	f.mu.Lock()
	defer f.mu.Unlock()
	switch action {
	case "GetNormalizationRule":
		if f.rule == nil {
			write(http.StatusOK, map[string]interface{}{"RequestId": "req-get"})
			return
		}
		write(http.StatusOK, map[string]interface{}{"RequestId": "req-get", "NormalizationRule": f.rule})
	case "CreateNormalizationRule":
		write(http.StatusOK, map[string]interface{}{"RequestId": "req-create", "NormalizationRuleId": "nr-fake-1"})
	case "UpdateNormalizationRule":
		previous, _ := f.rule["NormalizationRuleExpression"].(string)
		f.applyForm(r)
		updated, _ := f.rule["NormalizationRuleExpression"].(string)
		if updated != previous {
			version := int64(0)
			if current := detectionRuleInt64(f.rule, "NormalizationRuleVersion"); !current.IsNull() {
				version = current.ValueInt64()
			}
			f.rule["NormalizationRuleVersion"] = version + 1
			if snapshot, ok := f.versions[int(version)+1]; ok {
				f.rule = snapshot
			}
		}
		write(http.StatusOK, map[string]interface{}{"RequestId": "req-update"})
	case "DeleteNormalizationRule":
		f.rule = nil
		write(http.StatusOK, map[string]interface{}{"RequestId": "req-delete"})
	case "SetDefaultNormalizationRuleVersion":
		f.lastVersion = r.FormValue("NormalizationRuleVersion")
		version := 0
		_, _ = fmt.Sscan(f.lastVersion, &version)
		if snapshot, ok := f.versions[version]; ok {
			f.rule = snapshot
		} else if f.rule != nil {
			f.rule["NormalizationRuleVersion"] = version
		}
		write(http.StatusOK, map[string]interface{}{"RequestId": "req-set-default"})
	default:
		write(http.StatusOK, map[string]interface{}{"RequestId": "req-default"})
	}
}

type normalizationRuleHarness struct {
	t        *testing.T
	resource frameworkresource.Resource
	schema   frameworkresource.SchemaResponse
}

func newNormalizationRuleHarness(t *testing.T, api *normalizationRuleFakeAPI) *normalizationRuleHarness {
	t.Helper()
	t.Setenv(helper.EnvRetryMax5xx, "0")
	server := httptest.NewServer(api)
	t.Cleanup(server.Close)
	originalEndpoint := detectionRuleEndpoint
	detectionRuleEndpoint = func(string) string { return server.Listener.Addr().String() }
	t.Cleanup(func() { detectionRuleEndpoint = originalEndpoint })

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("test-access-key").
		SetAccessKeySecret("test-access-secret"))
	if err != nil {
		t.Fatalf("building the test credential: %s", err)
	}
	endpoints := new(sync.Map)
	endpoints.Store("cloud_siem", server.Listener.Addr().String())
	conf := config.Config{
		Region:               config.Region("cn-hangzhou"),
		RegionId:             "cn-hangzhou",
		Protocol:             "HTTP",
		AccessKey:            "test-access-key",
		SecretKey:            "test-access-secret",
		Credential:           credential,
		Endpoints:            endpoints,
		AccountType:          "Domestic",
		SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(&conf)
	if err != nil {
		t.Fatalf("building the test client: %s", err)
	}

	r := NewNormalizationRuleResource()
	ctx := context.Background()
	var schemaResp frameworkresource.SchemaResponse
	r.Schema(ctx, frameworkresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the resource schema: %v", schemaResp.Diagnostics)
	}
	configurable, ok := r.(frameworkresource.ResourceWithConfigure)
	if !ok {
		t.Fatal("the resource does not accept provider configuration")
	}
	var configureResp frameworkresource.ConfigureResponse
	configurable.Configure(ctx, frameworkresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	return &normalizationRuleHarness{t: t, resource: r, schema: schemaResp}
}

func (h *normalizationRuleHarness) state(ctx context.Context, model normalizationRuleResourceModel) tfsdk.State {
	state := tfsdk.State{Schema: h.schema.Schema}
	if diags := state.Set(ctx, model); diags.HasError() {
		h.t.Fatalf("building the state: %v", diags)
	}
	return state
}

func (h *normalizationRuleHarness) plan(ctx context.Context, model normalizationRuleResourceModel) tfsdk.Plan {
	plan := tfsdk.Plan{Schema: h.schema.Schema}
	if diags := plan.Set(ctx, model); diags.HasError() {
		h.t.Fatalf("building the plan: %v", diags)
	}
	return plan
}

func (h *normalizationRuleHarness) config(ctx context.Context, model normalizationRuleResourceModel) tfsdk.Config {
	plan := h.plan(ctx, model)
	return tfsdk.Config{Schema: plan.Schema, Raw: plan.Raw}
}

func normalizationRuleTestTimeouts() frameworktimeouts.Value {
	return frameworktimeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
		"create": types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	})}
}

func normalizationRuleTestModel() normalizationRuleResourceModel {
	return normalizationRuleResourceModel{
		Id:                            types.StringValue("nr-fake-1"),
		Timeouts:                      normalizationRuleTestTimeouts(),
		NormalizationRuleName:         types.StringValue("rule"),
		NormalizationRuleDescription:  types.StringNull(),
		NormalizationRuleType:         types.StringValue("custom"),
		NormalizationRuleFormat:       types.StringValue("spl"),
		NormalizationRuleExpression:   types.StringValue("*"),
		NormalizationCategoryId:       types.StringValue("NETWORK_CATEGORY"),
		NormalizationSchemaId:         types.StringValue("HTTP_ACTIVITY"),
		VendorId:                      types.StringValue("general"),
		ProductId:                     types.StringValue("general"),
		NormalizationRuleMode:         types.StringValue("both"),
		NormalizationSecurityDomainId: types.StringValue("NETWORK_AND_WEB_SECURITY"),
		ExtendContentPacked:           types.StringValue("disabled"),
		ExtendFieldStoreMode:          types.StringValue("flat"),
		NormalizationRuleVersion:      types.Int64Value(1),
		OrderField:                    types.StringNull(),
		NormalizationRuleIds:          types.ListValueMust(types.StringType, []attr.Value{}),
		NormalizationRuleStatus:       types.StringValue("enabled"),
		NormalizationFieldSource:      types.StringValue("normalized"),
		CreateTime:                    types.StringNull(),
		UpdateTime:                    types.StringNull(),
	}
}

func normalizationRuleTestCreatePlan() normalizationRuleResourceModel {
	model := normalizationRuleTestModel()
	model.Id = types.StringNull()
	model.NormalizationRuleType = types.StringUnknown()
	model.NormalizationRuleVersion = types.Int64Unknown()
	model.OrderField = types.StringUnknown()
	model.NormalizationRuleIds = types.ListUnknown(types.StringType)
	model.NormalizationRuleStatus = types.StringUnknown()
	model.NormalizationFieldSource = types.StringUnknown()
	model.CreateTime = types.StringUnknown()
	model.UpdateTime = types.StringUnknown()
	return model
}

func TestUnitNormalizationRulePermissionDeniedErrors(t *testing.T) {
	ctx := context.Background()
	permission := normalizationRuleAPIFailure{
		status:  http.StatusForbidden,
		code:    "Forbidden.RAM",
		message: "User not authorized to operate on the specified resource, or this API doesn't support RAM.",
	}

	t.Run("Read surfaces the authorization error and keeps the rule in state", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		api.failures["GetNormalizationRule"] = permission
		h := newNormalizationRuleHarness(t, api)
		state := h.state(ctx, normalizationRuleTestModel())
		resp := &frameworkresource.ReadResponse{State: state}
		h.resource.Read(ctx, frameworkresource.ReadRequest{State: state}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("Read must fail when GetNormalizationRule is forbidden")
		}
		detail := resp.Diagnostics.Errors()[0].Detail()
		if !strings.Contains(detail, "Forbidden.RAM") || !strings.Contains(detail, "StatusCode: 403") {
			t.Fatalf("Read diagnostic did not surface the authorization error: %s", detail)
		}
		if got := api.count("GetNormalizationRule"); got != 1 {
			t.Fatalf("GetNormalizationRule calls = %d, want 1 (no retry on 403)", got)
		}
		if resp.State.Raw.IsNull() {
			t.Fatal("Read must not remove the rule from state on an authorization error")
		}
	})

	t.Run("Create surfaces the authorization error", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		api.failures["CreateNormalizationRule"] = permission
		h := newNormalizationRuleHarness(t, api)
		plan := h.plan(ctx, normalizationRuleTestCreatePlan())
		resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: h.schema.Schema}}
		h.resource.Create(ctx, frameworkresource.CreateRequest{Plan: plan}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("Create must fail when CreateNormalizationRule is forbidden")
		}
		detail := resp.Diagnostics.Errors()[0].Detail()
		if !strings.Contains(detail, "Forbidden.RAM") || !strings.Contains(detail, "StatusCode: 403") {
			t.Fatalf("Create diagnostic did not surface the authorization error: %s", detail)
		}
		if got := api.count("CreateNormalizationRule"); got != 1 {
			t.Fatalf("CreateNormalizationRule calls = %d, want 1 (no retry on 403)", got)
		}
	})

	t.Run("Update surfaces the authorization error without writing", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		api.failures["GetNormalizationRule"] = permission
		h := newNormalizationRuleHarness(t, api)
		state := h.state(ctx, normalizationRuleTestModel())
		planModel := normalizationRuleTestModel()
		planModel.NormalizationRuleName = types.StringValue("rule-updated")
		plan := h.plan(ctx, planModel)
		resp := &frameworkresource.UpdateResponse{State: state}
		h.resource.Update(ctx, frameworkresource.UpdateRequest{Plan: plan, State: state}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("Update must fail when the current rule cannot be read")
		}
		detail := resp.Diagnostics.Errors()[0].Detail()
		if !strings.Contains(detail, "Forbidden.RAM") {
			t.Fatalf("Update diagnostic did not surface the authorization error: %s", detail)
		}
		if got := api.count("UpdateNormalizationRule"); got != 0 {
			t.Fatalf("UpdateNormalizationRule calls = %d, want 0", got)
		}
	})

	t.Run("Delete surfaces the authorization error without deleting", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		api.failures["GetNormalizationRule"] = permission
		h := newNormalizationRuleHarness(t, api)
		state := h.state(ctx, normalizationRuleTestModel())
		resp := &frameworkresource.DeleteResponse{State: state}
		h.resource.Delete(ctx, frameworkresource.DeleteRequest{State: state}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("Delete must fail when the current rule cannot be read")
		}
		detail := resp.Diagnostics.Errors()[0].Detail()
		if !strings.Contains(detail, "Forbidden.RAM") {
			t.Fatalf("Delete diagnostic did not surface the authorization error: %s", detail)
		}
		if got := api.count("DeleteNormalizationRule"); got != 0 {
			t.Fatalf("DeleteNormalizationRule calls = %d, want 0", got)
		}
	})
}

func TestUnitNormalizationRuleIdempotentParameterMismatchErrors(t *testing.T) {
	ctx := context.Background()
	mismatch := normalizationRuleAPIFailure{
		status:  http.StatusBadRequest,
		code:    "IdempotentParameterMismatch",
		message: "The request uses the same client token as a previous, but non-identical request. Do not reuse a client token with different requests, unless the requests are identical.",
	}

	t.Run("Create surfaces the user error once", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		api.failures["CreateNormalizationRule"] = mismatch
		h := newNormalizationRuleHarness(t, api)
		plan := h.plan(ctx, normalizationRuleTestCreatePlan())
		resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: h.schema.Schema}}
		h.resource.Create(ctx, frameworkresource.CreateRequest{Plan: plan}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("Create must fail on IdempotentParameterMismatch")
		}
		detail := resp.Diagnostics.Errors()[0].Detail()
		if !strings.Contains(detail, "IdempotentParameterMismatch") {
			t.Fatalf("Create diagnostic did not surface the user error: %s", detail)
		}
		if got := api.count("CreateNormalizationRule"); got != 1 {
			t.Fatalf("CreateNormalizationRule calls = %d, want 1 (no retry on 400)", got)
		}
	})

	t.Run("Update surfaces the user error once", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		api.failures["UpdateNormalizationRule"] = mismatch
		h := newNormalizationRuleHarness(t, api)
		state := h.state(ctx, normalizationRuleTestModel())
		planModel := normalizationRuleTestModel()
		planModel.NormalizationRuleName = types.StringValue("rule-updated")
		plan := h.plan(ctx, planModel)
		resp := &frameworkresource.UpdateResponse{State: state}
		h.resource.Update(ctx, frameworkresource.UpdateRequest{Plan: plan, State: state}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("Update must fail on IdempotentParameterMismatch")
		}
		detail := resp.Diagnostics.Errors()[0].Detail()
		if !strings.Contains(detail, "IdempotentParameterMismatch") {
			t.Fatalf("Update diagnostic did not surface the user error: %s", detail)
		}
		if got := api.count("UpdateNormalizationRule"); got != 1 {
			t.Fatalf("UpdateNormalizationRule calls = %d, want 1 (no retry on 400)", got)
		}
	})

	t.Run("Delete surfaces the user error once and re-reads the rule", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		api.failures["DeleteNormalizationRule"] = mismatch
		h := newNormalizationRuleHarness(t, api)
		state := h.state(ctx, normalizationRuleTestModel())
		resp := &frameworkresource.DeleteResponse{State: state}
		h.resource.Delete(ctx, frameworkresource.DeleteRequest{State: state}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("Delete must fail on IdempotentParameterMismatch")
		}
		detail := resp.Diagnostics.Errors()[0].Detail()
		if !strings.Contains(detail, "IdempotentParameterMismatch") {
			t.Fatalf("Delete diagnostic did not surface the user error: %s", detail)
		}
		if got := api.count("DeleteNormalizationRule"); got != 1 {
			t.Fatalf("DeleteNormalizationRule calls = %d, want 1 (no retry on 400)", got)
		}
		if got := api.count("GetNormalizationRule"); got != 2 {
			t.Fatalf("GetNormalizationRule calls = %d, want 2 (pre-delete read and absence check)", got)
		}
	})
}

func TestUnitNormalizationRuleVersionSwitchOrchestration(t *testing.T) {
	ctx := context.Background()

	t.Run("a version-only change calls SetDefaultNormalizationRuleVersion and not UpdateNormalizationRule", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		h := newNormalizationRuleHarness(t, api)
		state := h.state(ctx, normalizationRuleTestModel())
		planModel := normalizationRuleTestModel()
		planModel.NormalizationRuleVersion = types.Int64Value(2)
		plan := h.plan(ctx, planModel)
		resp := &frameworkresource.UpdateResponse{State: state}
		h.resource.Update(ctx, frameworkresource.UpdateRequest{Plan: plan, State: state}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("version switch update failed: %v", resp.Diagnostics)
		}
		if got := api.count("SetDefaultNormalizationRuleVersion"); got != 1 {
			t.Fatalf("SetDefaultNormalizationRuleVersion calls = %d, want 1", got)
		}
		if got := api.lastVersionValue(); got != "2" {
			t.Fatalf("SetDefaultNormalizationRuleVersion NormalizationRuleVersion = %q, want 2", got)
		}
		if got := api.count("UpdateNormalizationRule"); got != 0 {
			t.Fatalf("UpdateNormalizationRule calls = %d, want 0 for a version-only change", got)
		}
		var persisted normalizationRuleResourceModel
		if diags := resp.State.Get(ctx, &persisted); diags.HasError() {
			t.Fatalf("reading the updated state: %v", diags)
		}
		if persisted.NormalizationRuleVersion.ValueInt64() != 2 {
			t.Fatalf("state normalization_rule_version = %d, want 2", persisted.NormalizationRuleVersion.ValueInt64())
		}
	})

	t.Run("a content change without a configured version keeps UpdateNormalizationRule and tracks the published version", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		h := newNormalizationRuleHarness(t, api)
		state := h.state(ctx, normalizationRuleTestModel())
		planModel := normalizationRuleTestModel()
		planModel.NormalizationRuleExpression = types.StringValue("* | pack-fields")
		planModel.NormalizationRuleVersion = types.Int64Unknown()
		plan := h.plan(ctx, planModel)
		resp := &frameworkresource.UpdateResponse{State: state}
		h.resource.Update(ctx, frameworkresource.UpdateRequest{Plan: plan, State: state}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("content update failed: %v", resp.Diagnostics)
		}
		if got := api.count("UpdateNormalizationRule"); got != 1 {
			t.Fatalf("UpdateNormalizationRule calls = %d, want 1", got)
		}
		if got := api.count("SetDefaultNormalizationRuleVersion"); got != 0 {
			t.Fatalf("SetDefaultNormalizationRuleVersion calls = %d, want 0", got)
		}
		var persisted normalizationRuleResourceModel
		if diags := resp.State.Get(ctx, &persisted); diags.HasError() {
			t.Fatalf("reading the updated state: %v", diags)
		}
		if persisted.NormalizationRuleVersion.ValueInt64() != 2 {
			t.Fatalf("state normalization_rule_version = %d, want the published version 2", persisted.NormalizationRuleVersion.ValueInt64())
		}
	})

	t.Run("an explicit version switch to a matching snapshot refreshes the state without rewriting the rule", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		api.rule = normalizationRuleAPIRuleVariant(2, "* | pack-fields")
		api.versions = map[int]map[string]interface{}{
			1: normalizationRuleAPIRuleVariant(1, "* | pack-fields"),
			2: normalizationRuleAPIRuleVariant(2, "* | pack-fields"),
		}
		h := newNormalizationRuleHarness(t, api)
		stateModel := normalizationRuleTestModel()
		stateModel.NormalizationRuleExpression = types.StringValue("* | pack-fields")
		stateModel.NormalizationRuleVersion = types.Int64Value(2)
		state := h.state(ctx, stateModel)
		planModel := stateModel
		planModel.NormalizationRuleVersion = types.Int64Value(1)
		plan := h.plan(ctx, planModel)
		resp := &frameworkresource.UpdateResponse{State: state}
		h.resource.Update(ctx, frameworkresource.UpdateRequest{Plan: plan, State: state}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("version switch failed: %v", resp.Diagnostics)
		}
		if got := api.count("SetDefaultNormalizationRuleVersion"); got != 1 {
			t.Fatalf("SetDefaultNormalizationRuleVersion calls = %d, want 1", got)
		}
		if got := api.count("UpdateNormalizationRule"); got != 0 {
			t.Fatalf("UpdateNormalizationRule calls = %d, want 0 for a version switch to a matching snapshot", got)
		}
		var persisted normalizationRuleResourceModel
		if diags := resp.State.Get(ctx, &persisted); diags.HasError() {
			t.Fatalf("reading the updated state: %v", diags)
		}
		if persisted.NormalizationRuleVersion.ValueInt64() != 1 {
			t.Fatalf("state normalization_rule_version = %d, want 1", persisted.NormalizationRuleVersion.ValueInt64())
		}
	})

	t.Run("a pinned version with a versioned content change fails before writing", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		h := newNormalizationRuleHarness(t, api)
		state := h.state(ctx, normalizationRuleTestModel())
		planModel := normalizationRuleTestModel()
		planModel.NormalizationRuleExpression = types.StringValue("* | pack-fields")
		plan := h.plan(ctx, planModel)
		resp := &frameworkresource.UpdateResponse{State: state}
		h.resource.Update(ctx, frameworkresource.UpdateRequest{Plan: plan, State: state}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("a pinned version with a versioned content change must fail")
		}
		diag := resp.Diagnostics.Errors()[0]
		if !strings.Contains(diag.Summary(), "normalization_rule_version conflicts with the updated rule content") {
			t.Fatalf("unexpected conflict summary: %s", diag.Summary())
		}
		if !strings.Contains(diag.Detail(), "normalization_rule_version is configured as 1") {
			t.Fatalf("unexpected conflict detail: %s", diag.Detail())
		}
		if got := api.count("UpdateNormalizationRule"); got != 0 {
			t.Fatalf("UpdateNormalizationRule calls = %d, want 0 before the conflict is resolved", got)
		}
		if got := api.count("SetDefaultNormalizationRuleVersion"); got != 0 {
			t.Fatalf("SetDefaultNormalizationRuleVersion calls = %d, want 0", got)
		}
	})

	t.Run("a pinned version with a change outside the versioned content updates the rule", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		h := newNormalizationRuleHarness(t, api)
		state := h.state(ctx, normalizationRuleTestModel())
		planModel := normalizationRuleTestModel()
		planModel.NormalizationRuleDescription = types.StringValue("tf-testacc")
		plan := h.plan(ctx, planModel)
		resp := &frameworkresource.UpdateResponse{State: state}
		h.resource.Update(ctx, frameworkresource.UpdateRequest{Plan: plan, State: state}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("non-versioned update failed: %v", resp.Diagnostics)
		}
		if got := api.count("UpdateNormalizationRule"); got != 1 {
			t.Fatalf("UpdateNormalizationRule calls = %d, want 1", got)
		}
		if got := api.count("SetDefaultNormalizationRuleVersion"); got != 0 {
			t.Fatalf("SetDefaultNormalizationRuleVersion calls = %d, want 0", got)
		}
		var persisted normalizationRuleResourceModel
		if diags := resp.State.Get(ctx, &persisted); diags.HasError() {
			t.Fatalf("reading the updated state: %v", diags)
		}
		if persisted.NormalizationRuleVersion.ValueInt64() != 1 || persisted.NormalizationRuleDescription.ValueString() != "tf-testacc" {
			t.Fatalf("unexpected state after non-versioned update: version=%d description=%q", persisted.NormalizationRuleVersion.ValueInt64(), persisted.NormalizationRuleDescription.ValueString())
		}
	})

	t.Run("a version switch with a non-versioned field change applies both", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		api.rule = normalizationRuleAPIRuleVariant(2, "* | pack-fields")
		api.versions = map[int]map[string]interface{}{
			1: normalizationRuleAPIRuleVariant(1, "* | pack-fields"),
			2: normalizationRuleAPIRuleVariant(2, "* | pack-fields"),
		}
		h := newNormalizationRuleHarness(t, api)
		stateModel := normalizationRuleTestModel()
		stateModel.NormalizationRuleExpression = types.StringValue("* | pack-fields")
		stateModel.NormalizationRuleVersion = types.Int64Value(2)
		state := h.state(ctx, stateModel)
		planModel := stateModel
		planModel.NormalizationRuleVersion = types.Int64Value(1)
		planModel.NormalizationRuleName = types.StringValue("rule-renamed")
		plan := h.plan(ctx, planModel)
		resp := &frameworkresource.UpdateResponse{State: state}
		h.resource.Update(ctx, frameworkresource.UpdateRequest{Plan: plan, State: state}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("version switch with a non-versioned change failed: %v", resp.Diagnostics)
		}
		if got := api.count("SetDefaultNormalizationRuleVersion"); got != 1 {
			t.Fatalf("SetDefaultNormalizationRuleVersion calls = %d, want 1", got)
		}
		if got := api.count("UpdateNormalizationRule"); got != 1 {
			t.Fatalf("UpdateNormalizationRule calls = %d, want 1 for the non-versioned change", got)
		}
		var persisted normalizationRuleResourceModel
		if diags := resp.State.Get(ctx, &persisted); diags.HasError() {
			t.Fatalf("reading the updated state: %v", diags)
		}
		if persisted.NormalizationRuleVersion.ValueInt64() != 1 || persisted.NormalizationRuleName.ValueString() != "rule-renamed" {
			t.Fatalf("unexpected state after switch+rename: version=%d name=%q", persisted.NormalizationRuleVersion.ValueInt64(), persisted.NormalizationRuleName.ValueString())
		}
	})

	t.Run("switching to a version whose content differs reports the conflict and restores the previous version", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		api.rule = normalizationRuleAPIRuleVariant(2, "* | pack-fields")
		api.versions = map[int]map[string]interface{}{
			1: normalizationRuleAPIRuleVariant(1, "*"),
			2: normalizationRuleAPIRuleVariant(2, "* | pack-fields"),
		}
		h := newNormalizationRuleHarness(t, api)
		stateModel := normalizationRuleTestModel()
		stateModel.NormalizationRuleExpression = types.StringValue("* | pack-fields")
		stateModel.NormalizationRuleVersion = types.Int64Value(2)
		state := h.state(ctx, stateModel)
		planModel := stateModel
		planModel.NormalizationRuleVersion = types.Int64Value(1)
		plan := h.plan(ctx, planModel)
		resp := &frameworkresource.UpdateResponse{State: state}
		h.resource.Update(ctx, frameworkresource.UpdateRequest{Plan: plan, State: state}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("switching to a version with different content must report the conflict")
		}
		diag := resp.Diagnostics.Errors()[0]
		if !strings.Contains(diag.Summary(), "conflicts with the configured rule content") {
			t.Fatalf("unexpected conflict summary: %s", diag.Summary())
		}
		if !strings.Contains(diag.Detail(), "Switching the default version to 1 returned versioned content that differs from the configuration") {
			t.Fatalf("unexpected conflict detail: %s", diag.Detail())
		}
		if !strings.Contains(diag.Detail(), "The default version was restored to 2.") {
			t.Fatalf("conflict detail did not report the restore: %s", diag.Detail())
		}
		if got := api.count("SetDefaultNormalizationRuleVersion"); got != 2 {
			t.Fatalf("SetDefaultNormalizationRuleVersion calls = %d, want 2 (switch and restore)", got)
		}
		if got := api.lastVersionValue(); got != "2" {
			t.Fatalf("last SetDefaultNormalizationRuleVersion version = %q, want 2 (restored)", got)
		}
	})
}

func TestUnitNormalizationRuleCreateVersionMismatch(t *testing.T) {
	ctx := context.Background()
	api := newNormalizationRuleFakeAPI()
	h := newNormalizationRuleHarness(t, api)
	planModel := normalizationRuleTestCreatePlan()
	planModel.NormalizationRuleVersion = types.Int64Value(2)
	plan := h.plan(ctx, planModel)
	resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: h.schema.Schema}}
	h.resource.Create(ctx, frameworkresource.CreateRequest{Plan: plan}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must report a configured version the service did not apply")
	}
	diag := resp.Diagnostics.Errors()[0]
	if !strings.Contains(diag.Summary(), "normalization_rule_version was not applied") {
		t.Fatalf("unexpected create summary: %s", diag.Summary())
	}
	if !strings.Contains(diag.Detail(), "instead of the configured version 2") {
		t.Fatalf("unexpected create detail: %s", diag.Detail())
	}
	var persisted normalizationRuleResourceModel
	if diags := resp.State.Get(ctx, &persisted); diags.HasError() {
		t.Fatalf("reading the created state after a version mismatch: %v", diags)
	}
	if persisted.Id.ValueString() != "nr-fake-1" {
		t.Fatalf("state id = %q, want nr-fake-1", persisted.Id.ValueString())
	}
	if persisted.NormalizationRuleVersion.ValueInt64() != 1 {
		t.Fatalf("state normalization_rule_version = %d, want the actual remote version 1", persisted.NormalizationRuleVersion.ValueInt64())
	}
}

func TestUnitNormalizationRuleAbsentErrorClassification(t *testing.T) {
	wrap := func(cause error) error {
		return errs.WrapErrorf(cause, errs.DefaultErrorMsg, "nr-1", "GetNormalizationRule", errs.AlibabaCloudSdkGoERROR)
	}
	locateRule := &tea.SDKError{
		StatusCode: tea.Int(http.StatusBadRequest),
		Code:       tea.String("InvalidParameter"),
		Message:    tea.String("InvalidParameter: locate_rule failed to find the normalization rule"),
	}
	if !normalizationRuleIsAbsent(wrap(locateRule)) {
		t.Fatal("400 InvalidParameter(locate_rule) must be classified as absent")
	}
	domainScope := &tea.SDKError{
		StatusCode: tea.Int(http.StatusBadRequest),
		Code:       tea.String("InvalidParameter"),
		Message:    tea.String("InvalidParameter: domain_scope_ok rejected the security domain"),
	}
	if normalizationRuleIsAbsent(wrap(domainScope)) {
		t.Fatal("a security domain scope rejection must not be classified as absent")
	}
	if !normalizationRuleInvalidParameter(wrap(domainScope)) {
		t.Fatal("the security domain scope rejection is an InvalidParameter response")
	}
	invalidOther := &tea.SDKError{
		StatusCode: tea.Int(http.StatusBadRequest),
		Code:       tea.String("InvalidParameter"),
		Message:    tea.String("InvalidParameter: unsupported rule mode"),
	}
	if normalizationRuleIsAbsent(wrap(invalidOther)) {
		t.Fatal("an unrelated InvalidParameter must not be classified as absent")
	}
	forbidden := &tea.SDKError{
		StatusCode: tea.Int(http.StatusForbidden),
		Code:       tea.String("Forbidden.RAM"),
		Message:    tea.String("InvalidParameter locate_rule denied"),
	}
	if normalizationRuleIsAbsent(wrap(forbidden)) {
		t.Fatal("a 403 error carrying locate_rule text must stay an error")
	}
}

func TestUnitNormalizationRuleAbsentLocateRulePaths(t *testing.T) {
	ctx := context.Background()

	t.Run("Read removes a rule the service reports as absent", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		api.failures["GetNormalizationRule"] = normalizationRuleAPIFailure{
			status:  http.StatusBadRequest,
			code:    "InvalidParameter",
			message: "InvalidParameter: locate_rule failed to find the normalization rule",
		}
		h := newNormalizationRuleHarness(t, api)
		state := h.state(ctx, normalizationRuleTestModel())
		resp := &frameworkresource.ReadResponse{State: state}
		h.resource.Read(ctx, frameworkresource.ReadRequest{State: state}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read failed on an absent rule: %v", resp.Diagnostics)
		}
		if !resp.State.Raw.IsNull() {
			t.Fatal("Read must remove the absent rule from state")
		}
	})

	t.Run("Delete succeeds without deleting when the pre-read reports absence", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		api.failures["GetNormalizationRule"] = normalizationRuleAPIFailure{
			status:  http.StatusBadRequest,
			code:    "InvalidParameter",
			message: "InvalidParameter: locate_rule failed to find the normalization rule",
		}
		h := newNormalizationRuleHarness(t, api)
		state := h.state(ctx, normalizationRuleTestModel())
		resp := &frameworkresource.DeleteResponse{State: state}
		h.resource.Delete(ctx, frameworkresource.DeleteRequest{State: state}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Delete failed on an absent rule: %v", resp.Diagnostics)
		}
		if got := api.count("DeleteNormalizationRule"); got != 0 {
			t.Fatalf("DeleteNormalizationRule calls = %d, want 0 when the rule is already absent", got)
		}
	})

	t.Run("Delete succeeds when DeleteNormalizationRule reports the rule absent", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		api.failures["DeleteNormalizationRule"] = normalizationRuleAPIFailure{
			status:  http.StatusBadRequest,
			code:    "InvalidParameter",
			message: "InvalidParameter: locate_rule failed to find the normalization rule",
		}
		h := newNormalizationRuleHarness(t, api)
		state := h.state(ctx, normalizationRuleTestModel())
		resp := &frameworkresource.DeleteResponse{State: state}
		h.resource.Delete(ctx, frameworkresource.DeleteRequest{State: state}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Delete failed on a rule reported absent by DeleteNormalizationRule: %v", resp.Diagnostics)
		}
		if got := api.count("DeleteNormalizationRule"); got != 1 {
			t.Fatalf("DeleteNormalizationRule calls = %d, want 1", got)
		}
	})

	t.Run("Create keeps polling while the created rule is not visible yet", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		api.absentGetCall = 1
		h := newNormalizationRuleHarness(t, api)
		plan := h.plan(ctx, normalizationRuleTestCreatePlan())
		resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: h.schema.Schema}}
		h.resource.Create(ctx, frameworkresource.CreateRequest{Plan: plan}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Create failed while the rule was transiently invisible: %v", resp.Diagnostics)
		}
		if got := api.count("GetNormalizationRule"); got < 2 {
			t.Fatalf("GetNormalizationRule calls = %d, want at least 2", got)
		}
	})

	t.Run("Update keeps polling while the updated rule is not visible yet", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		api.absentGetCall = 2
		h := newNormalizationRuleHarness(t, api)
		state := h.state(ctx, normalizationRuleTestModel())
		planModel := normalizationRuleTestModel()
		planModel.NormalizationRuleExpression = types.StringValue("* | pack-fields")
		planModel.NormalizationRuleVersion = types.Int64Unknown()
		plan := h.plan(ctx, planModel)
		resp := &frameworkresource.UpdateResponse{State: state}
		h.resource.Update(ctx, frameworkresource.UpdateRequest{Plan: plan, State: state}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Update failed while the rule was transiently invisible: %v", resp.Diagnostics)
		}
		if got := api.count("UpdateNormalizationRule"); got != 1 {
			t.Fatalf("UpdateNormalizationRule calls = %d, want 1", got)
		}
	})
}

func TestUnitNormalizationRuleStaleSecurityDomainFallback(t *testing.T) {
	ctx := context.Background()

	t.Run("Read falls back to an unscoped Get and refreshes the domain", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		api.domainGuard = true
		h := newNormalizationRuleHarness(t, api)
		stateModel := normalizationRuleTestModel()
		stateModel.NormalizationSecurityDomainId = types.StringValue("STALE_DOMAIN")
		state := h.state(ctx, stateModel)
		resp := &frameworkresource.ReadResponse{State: state}
		h.resource.Read(ctx, frameworkresource.ReadRequest{State: state}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read failed on a stale security domain: %v", resp.Diagnostics)
		}
		if got := api.count("GetNormalizationRule"); got != 2 {
			t.Fatalf("GetNormalizationRule calls = %d, want 2 (scoped rejection and unscoped retry)", got)
		}
		domains := api.recordedGetDomains()
		if len(domains) != 2 || domains[0] != "STALE_DOMAIN" || domains[1] != "" {
			t.Fatalf("GetNormalizationRule domains = %v, want [STALE_DOMAIN \"\"]", domains)
		}
		var persisted normalizationRuleResourceModel
		if diags := resp.State.Get(ctx, &persisted); diags.HasError() {
			t.Fatalf("reading the refreshed state: %v", diags)
		}
		if persisted.NormalizationSecurityDomainId.ValueString() != "NETWORK_AND_WEB_SECURITY" {
			t.Fatalf("state security domain = %q, want NETWORK_AND_WEB_SECURITY", persisted.NormalizationSecurityDomainId.ValueString())
		}
	})

	t.Run("Delete falls back to an unscoped Get and still deletes", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		api.domainGuard = true
		h := newNormalizationRuleHarness(t, api)
		stateModel := normalizationRuleTestModel()
		stateModel.NormalizationSecurityDomainId = types.StringValue("STALE_DOMAIN")
		state := h.state(ctx, stateModel)
		resp := &frameworkresource.DeleteResponse{State: state}
		h.resource.Delete(ctx, frameworkresource.DeleteRequest{State: state}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Delete failed on a stale security domain: %v", resp.Diagnostics)
		}
		if got := api.count("DeleteNormalizationRule"); got != 1 {
			t.Fatalf("DeleteNormalizationRule calls = %d, want 1", got)
		}
	})

	t.Run("Update falls back to an unscoped Get and applies the change", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		api.domainGuard = true
		h := newNormalizationRuleHarness(t, api)
		stateModel := normalizationRuleTestModel()
		stateModel.NormalizationSecurityDomainId = types.StringValue("STALE_DOMAIN")
		state := h.state(ctx, stateModel)
		planModel := stateModel
		planModel.NormalizationRuleName = types.StringValue("rule-renamed")
		plan := h.plan(ctx, planModel)
		configModel := stateModel
		configModel.NormalizationSecurityDomainId = types.StringNull()
		configuration := h.config(ctx, configModel)
		resp := &frameworkresource.UpdateResponse{State: state}
		h.resource.Update(ctx, frameworkresource.UpdateRequest{Plan: plan, State: state, Config: configuration}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Update failed on a stale security domain: %v", resp.Diagnostics)
		}
		if got := api.count("UpdateNormalizationRule"); got != 1 {
			t.Fatalf("UpdateNormalizationRule calls = %d, want 1", got)
		}
		var persisted normalizationRuleResourceModel
		if diags := resp.State.Get(ctx, &persisted); diags.HasError() {
			t.Fatalf("reading the updated state: %v", diags)
		}
		if persisted.NormalizationRuleName.ValueString() != "rule-renamed" {
			t.Fatalf("state normalization_rule_name = %q, want rule-renamed", persisted.NormalizationRuleName.ValueString())
		}
		if persisted.NormalizationSecurityDomainId.ValueString() != "NETWORK_AND_WEB_SECURITY" {
			t.Fatalf("state security domain = %q, want NETWORK_AND_WEB_SECURITY", persisted.NormalizationSecurityDomainId.ValueString())
		}
	})
}

func TestUnitNormalizationRuleFormatCasePreserved(t *testing.T) {
	ctx := context.Background()

	t.Run("Read keeps the configured case when the stored format matches case-insensitively", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		h := newNormalizationRuleHarness(t, api)
		stateModel := normalizationRuleTestModel()
		stateModel.NormalizationRuleFormat = types.StringValue("SPL")
		state := h.state(ctx, stateModel)
		resp := &frameworkresource.ReadResponse{State: state}
		h.resource.Read(ctx, frameworkresource.ReadRequest{State: state}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read failed: %v", resp.Diagnostics)
		}
		var persisted normalizationRuleResourceModel
		if diags := resp.State.Get(ctx, &persisted); diags.HasError() {
			t.Fatalf("reading the refreshed state: %v", diags)
		}
		if persisted.NormalizationRuleFormat.ValueString() != "SPL" {
			t.Fatalf("state normalization_rule_format = %q, want SPL", persisted.NormalizationRuleFormat.ValueString())
		}
	})

	t.Run("Create keeps the configured case when the service stores lower case", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		h := newNormalizationRuleHarness(t, api)
		planModel := normalizationRuleTestCreatePlan()
		planModel.NormalizationRuleFormat = types.StringValue("SPL")
		plan := h.plan(ctx, planModel)
		resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: h.schema.Schema}}
		h.resource.Create(ctx, frameworkresource.CreateRequest{Plan: plan}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Create failed: %v", resp.Diagnostics)
		}
		var persisted normalizationRuleResourceModel
		if diags := resp.State.Get(ctx, &persisted); diags.HasError() {
			t.Fatalf("reading the created state: %v", diags)
		}
		if persisted.NormalizationRuleFormat.ValueString() != "SPL" {
			t.Fatalf("state normalization_rule_format = %q, want SPL", persisted.NormalizationRuleFormat.ValueString())
		}
	})

	t.Run("Update with a case-only change does not rewrite the rule", func(t *testing.T) {
		api := newNormalizationRuleFakeAPI()
		h := newNormalizationRuleHarness(t, api)
		stateModel := normalizationRuleTestModel()
		stateModel.NormalizationRuleFormat = types.StringValue("SPL")
		state := h.state(ctx, stateModel)
		planModel := stateModel
		planModel.NormalizationRuleFormat = types.StringValue("spl")
		plan := h.plan(ctx, planModel)
		resp := &frameworkresource.UpdateResponse{State: state}
		h.resource.Update(ctx, frameworkresource.UpdateRequest{Plan: plan, State: state}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Update failed: %v", resp.Diagnostics)
		}
		if got := api.count("UpdateNormalizationRule"); got != 0 {
			t.Fatalf("UpdateNormalizationRule calls = %d, want 0 for a case-only change", got)
		}
		var persisted normalizationRuleResourceModel
		if diags := resp.State.Get(ctx, &persisted); diags.HasError() {
			t.Fatalf("reading the updated state: %v", diags)
		}
		if persisted.NormalizationRuleFormat.ValueString() != "spl" {
			t.Fatalf("state normalization_rule_format = %q, want spl", persisted.NormalizationRuleFormat.ValueString())
		}
	})
}

func TestUnitNormalizationRuleVersionRangeAndWaitBudget(t *testing.T) {
	ctx := context.Background()
	service := &Service{}
	for _, version := range []int64{math.MaxInt32 + 1, 0, -1} {
		err := service.SetDefaultNormalizationRuleVersion(ctx, "nr-1", version)
		if err == nil || !strings.Contains(err.Error(), "outside the supported range") {
			t.Fatalf("SetDefaultNormalizationRuleVersion(%d) error = %v, want a range error", version, err)
		}
	}
	if got := normalizationRuleNotFoundChecks(5 * time.Minute); got < 150 {
		t.Fatalf("normalizationRuleNotFoundChecks(5m) = %d, want at least 150", got)
	}
	if got := normalizationRuleNotFoundChecks(30 * time.Second); got != 21 {
		t.Fatalf("normalizationRuleNotFoundChecks(30s) = %d, want 21", got)
	}
}
