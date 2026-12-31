package eflo

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func vccGrantRuleTestIntPtr(v int) *int {
	return &v
}

func vccGrantRuleTestStrPtr(v string) *string {
	return &v
}

func TestUnitVccGrantRuleIsNotFound(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "exact 1003", err: &tea.SDKError{Code: vccGrantRuleTestStrPtr("1003")}, want: true},
		{name: "1003 code prefix is not exact", err: &tea.SDKError{Code: vccGrantRuleTestStrPtr("10030")}, want: false},
		{name: "short prefix is not exact", err: &tea.SDKError{Code: vccGrantRuleTestStrPtr("10")}, want: false},
		{name: "403 payload containing 1003 is not not-found", err: &tea.SDKError{Code: vccGrantRuleTestStrPtr("403"), Data: vccGrantRuleTestStrPtr("request 1003 denied")}, want: false},
		{name: "wrapped exact 1003", err: errs.WrapErrorf(&tea.SDKError{Code: vccGrantRuleTestStrPtr("1003")}, errs.DefaultErrorMsg, "id", "Get", "sdk"), want: true},
		{name: "wrapped 403", err: errs.WrapErrorf(&tea.SDKError{Code: vccGrantRuleTestStrPtr("403")}, errs.DefaultErrorMsg, "id", "Get", "sdk"), want: false},
		{name: "nil", err: nil, want: false},
	}
	for _, tc := range cases {
		if got := vccGrantRuleIsNotFound(tc.err); got != tc.want {
			t.Errorf("%s: vccGrantRuleIsNotFound() = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestUnitVccGrantRuleCreateOutcomeUnknown(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil response outcome", err: nil, want: true},
		{name: "explicit rejected response", err: fmt.Errorf("%w: status 302", tfclient.ErrRpcRejectedResponse), want: false},
		{name: "wrapped rejected response", err: errs.WrapErrorf(tfclient.ErrRpcRejectedResponse, errs.DefaultErrorMsg, "id", "Create", "sdk"), want: false},
		{name: "request not sent", err: fmt.Errorf("%w: %v", tfclient.ErrRpcRequestNotSent, context.Canceled), want: false},
		{name: "wrapped request not sent", err: errs.WrapErrorf(fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, context.DeadlineExceeded), errs.DefaultErrorMsg, "id", "Create", "sdk"), want: false},
		{name: "decoded 400 refusal", err: &tea.SDKError{StatusCode: vccGrantRuleTestIntPtr(400), Code: vccGrantRuleTestStrPtr("InvalidParameter")}, want: false},
		{name: "decoded 200 business refusal", err: &tea.SDKError{StatusCode: vccGrantRuleTestIntPtr(200), Code: vccGrantRuleTestStrPtr("1003")}, want: false},
		{name: "decoded 200 internal error", err: &tea.SDKError{StatusCode: vccGrantRuleTestIntPtr(200), Code: vccGrantRuleTestStrPtr("InternalError")}, want: true},
		{name: "decoded 200 service unavailable", err: &tea.SDKError{StatusCode: vccGrantRuleTestIntPtr(200), Code: vccGrantRuleTestStrPtr("ServiceUnavailable")}, want: true},
		{name: "decoded 200 message status 500", err: &tea.SDKError{StatusCode: vccGrantRuleTestIntPtr(200), Code: vccGrantRuleTestStrPtr("SystemBusy"), Message: vccGrantRuleTestStrPtr("code: 500, internal error")}, want: true},
		{name: "throttled 429 refusal", err: &tea.SDKError{StatusCode: vccGrantRuleTestIntPtr(429), Code: vccGrantRuleTestStrPtr("Rejected.Throttling")}, want: false},
		{name: "5xx", err: &tea.SDKError{StatusCode: vccGrantRuleTestIntPtr(500)}, want: true},
		{name: "503 service unavailable", err: &tea.SDKError{StatusCode: vccGrantRuleTestIntPtr(503), Code: vccGrantRuleTestStrPtr("ServiceUnavailable")}, want: true},
		{name: "transport error", err: &url.Error{Op: "Post", URL: "https://example.invalid", Err: fmt.Errorf("timeout")}, want: true},
		{name: "unreadable response", err: &tfclient.UnreadableResponseError{StatusCode: 200}, want: true},
		{name: "context deadline after send attempt", err: context.DeadlineExceeded, want: true},
		{name: "local non-transport error", err: fmt.Errorf("credential not configured"), want: false},
	}
	for _, tc := range cases {
		if got := vccGrantRuleCreateOutcomeUnknown(tc.err); got != tc.want {
			t.Errorf("%s: vccGrantRuleCreateOutcomeUnknown() = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestUnitVccGrantRuleReadPending(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "exact 1003", err: &tea.SDKError{StatusCode: vccGrantRuleTestIntPtr(200), Code: vccGrantRuleTestStrPtr("1003")}, want: true},
		{name: "incomplete response", err: fmt.Errorf("%w: empty Content", errVccGrantRuleIncompleteResponse), want: true},
		{name: "other 2xx business error", err: &tea.SDKError{StatusCode: vccGrantRuleTestIntPtr(200), Code: vccGrantRuleTestStrPtr("1006")}, want: false},
		{name: "403", err: &tea.SDKError{Code: vccGrantRuleTestStrPtr("403")}, want: false},
		{name: "nil", err: nil, want: false},
	}
	for _, tc := range cases {
		if got := vccGrantRuleReadPending(tc.err); got != tc.want {
			t.Errorf("%s: vccGrantRuleReadPending() = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestUnitVccGrantRuleDeleteWaitPending(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "exact 1003 confirms absence", err: &tea.SDKError{StatusCode: vccGrantRuleTestIntPtr(200), Code: vccGrantRuleTestStrPtr("1003")}, want: false},
		{name: "incomplete response keeps polling", err: fmt.Errorf("%w: empty Content", errVccGrantRuleIncompleteResponse), want: true},
		{name: "unreadable response keeps polling", err: &tfclient.UnreadableResponseError{StatusCode: 200}, want: true},
		{name: "5xx keeps polling", err: &tea.SDKError{StatusCode: vccGrantRuleTestIntPtr(503), Code: vccGrantRuleTestStrPtr("ServiceUnavailable")}, want: true},
		{name: "transport error keeps polling", err: &url.Error{Op: "Post", URL: "https://example.invalid", Err: fmt.Errorf("timeout")}, want: true},
		{name: "403 fails", err: &tea.SDKError{Code: vccGrantRuleTestStrPtr("403")}, want: false},
		{name: "nil", err: nil, want: false},
	}
	for _, tc := range cases {
		if got := vccGrantRuleDeleteWaitPending(tc.err); got != tc.want {
			t.Errorf("%s: vccGrantRuleDeleteWaitPending() = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestUnitVccGrantRuleWaitForReadable(t *testing.T) {
	t.Run("pending then found", func(t *testing.T) {
		calls := 0
		got, err := vccGrantRuleWaitForReadable(context.Background(), time.Now().Add(8*time.Second), func() (map[string]interface{}, error) {
			calls++
			if calls == 1 {
				return nil, fmt.Errorf("%w: empty Content", errVccGrantRuleIncompleteResponse)
			}
			return map[string]interface{}{"GrantRuleId": "gr-1"}, nil
		})
		if err != nil || calls != 2 || got["GrantRuleId"] != "gr-1" {
			t.Errorf("got calls=%d object=%v err=%v, want 2 calls and gr-1", calls, got, err)
		}
	})

	t.Run("timeout keeps last pending cause", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
		_, err := vccGrantRuleWaitForReadable(ctx, time.Now().Add(500*time.Millisecond), func() (map[string]interface{}, error) {
			return nil, fmt.Errorf("%w: empty Content", errVccGrantRuleIncompleteResponse)
		})
		if err == nil || !strings.Contains(err.Error(), "incomplete GetVccGrantRule response") {
			t.Errorf("timeout error must retain the last pending cause, got %v", err)
		}
	})
}

func TestUnitVccGrantRuleExpectedRegion(t *testing.T) {
	if region, err := vccGrantRuleExpectedRegion("", "cn-wulanchabu"); err != nil || region != "cn-wulanchabu" {
		t.Errorf("empty state region: got %q, %v", region, err)
	}
	if region, err := vccGrantRuleExpectedRegion("cn-wulanchabu", "cn-wulanchabu"); err != nil || region != "cn-wulanchabu" {
		t.Errorf("matching region: got %q, %v", region, err)
	}
	if region, err := vccGrantRuleExpectedRegion("cn-wulanchabu", "cn-beijing"); err == nil || region != "" {
		t.Errorf("mismatched region must error: got %q, %v", region, err)
	}
}

func TestUnitVccGrantRuleParseId(t *testing.T) {
	instanceId, grantRuleId, err := vccGrantRuleParseId("vcc-cn-1:grant-rule-1")
	if err != nil || instanceId != "vcc-cn-1" || grantRuleId != "grant-rule-1" {
		t.Errorf("valid id: got %q %q %v", instanceId, grantRuleId, err)
	}
	for _, id := range []string{"", "grant-rule-1", "vcc:grant:extra", ":grant-rule", "vcc:"} {
		if _, _, err := vccGrantRuleParseId(id); err == nil {
			t.Errorf("invalid id %q must error", id)
		}
	}
}

func TestUnitVccGrantRuleStateFallbacks(t *testing.T) {
	prior := vccGrantRuleResourceModel{
		ErId:          types.StringValue("er-prior"),
		GrantTenantId: types.StringValue("tenant-prior"),
		InstanceName:  types.StringValue("vcc-prior"),
		TenantId:      types.StringValue("tenant-id-prior"),
		Product:       types.StringValue("VPD"),
		CreateTime:    types.StringValue("100"),
		Used:          types.BoolValue(true),
		RegionId:      types.StringValue("cn-wulanchabu"),
	}
	object := map[string]interface{}{
		"InstanceId":  "vcc-cn-1",
		"GrantRuleId": "grant-rule-1",
		"RegionId":    "cn-wulanchabu",
		"Used":        false,
	}
	model, err := vccGrantRuleState(object, "vcc-cn-1:grant-rule-1", prior, "cn-wulanchabu")
	if err != nil {
		t.Fatalf("state mapping failed: %v", err)
	}
	if model.ErId.ValueString() != "er-prior" || model.GrantTenantId.ValueString() != "tenant-prior" {
		t.Errorf("required prior fallback mismatch: %+v", model)
	}
	// Computed fields must follow the response: an omitted field is cleared
	// instead of keeping the prior state as a ghost value.
	if !model.InstanceName.IsNull() || !model.TenantId.IsNull() || !model.Product.IsNull() || !model.CreateTime.IsNull() {
		t.Errorf("omitted computed fields must be cleared, got %+v", model)
	}
	if model.Used.IsNull() || model.Used.ValueBool() {
		t.Errorf("response used=false must be mapped, got %+v", model.Used)
	}

	present := map[string]interface{}{
		"InstanceId":   "vcc-cn-1",
		"GrantRuleId":  "grant-rule-1",
		"RegionId":     "cn-wulanchabu",
		"InstanceName": "vcc-new",
		"TenantId":     "tenant-id-new",
		"Product":      "VCC",
		"CreateTime":   float64(1797973702000),
		"Used":         true,
	}
	mapped, err := vccGrantRuleState(present, "vcc-cn-1:grant-rule-1", prior, "cn-wulanchabu")
	if err != nil {
		t.Fatalf("state mapping with response values failed: %v", err)
	}
	if mapped.InstanceName.ValueString() != "vcc-new" || mapped.TenantId.ValueString() != "tenant-id-new" ||
		mapped.Product.ValueString() != "VCC" || mapped.CreateTime.ValueString() != "1797973702000" || !mapped.Used.ValueBool() {
		t.Errorf("computed values must follow the response, got %+v", mapped)
	}

	missingUsed := map[string]interface{}{
		"InstanceId":    "vcc-cn-1",
		"GrantRuleId":   "grant-rule-1",
		"ErId":          "er-1",
		"GrantTenantId": "tenant-1",
		"RegionId":      "cn-wulanchabu",
	}
	cleared, err := vccGrantRuleState(missingUsed, "vcc-cn-1:grant-rule-1", prior, "cn-wulanchabu")
	if err != nil {
		t.Fatalf("state mapping without Used failed: %v", err)
	}
	if !cleared.Used.IsNull() {
		t.Errorf("omitted Used must be null instead of prior true, got %+v", cleared.Used)
	}

	emptyPrior := vccGrantRuleResourceModel{
		ErId:          types.StringNull(),
		GrantTenantId: types.StringNull(),
		InstanceName:  types.StringNull(),
		Used:          types.BoolNull(),
		RegionId:      types.StringNull(),
	}
	if _, err := vccGrantRuleState(object, "vcc-cn-1:grant-rule-1", emptyPrior, "cn-wulanchabu"); err == nil {
		t.Errorf("missing required ErId/GrantTenantId without prior must error")
	}

	mismatch := map[string]interface{}{
		"InstanceId":    "vcc-cn-1",
		"GrantRuleId":   "grant-rule-1",
		"ErId":          "er-1",
		"GrantTenantId": "tenant-1",
		"RegionId":      "cn-beijing",
	}
	if _, err := vccGrantRuleState(mismatch, "vcc-cn-1:grant-rule-1", prior, "cn-wulanchabu"); err == nil {
		t.Errorf("response region mismatch must error")
	}

	instanceMismatch := map[string]interface{}{
		"InstanceId":    "vcc-cn-2",
		"GrantRuleId":   "grant-rule-1",
		"ErId":          "er-1",
		"GrantTenantId": "tenant-1",
		"RegionId":      "cn-wulanchabu",
	}
	if _, err := vccGrantRuleState(instanceMismatch, "vcc-cn-1:grant-rule-1", prior, "cn-wulanchabu"); err == nil {
		t.Errorf("response instance mismatch must error")
	}

	grantRuleIdMismatch := map[string]interface{}{
		"InstanceId":    "vcc-cn-1",
		"GrantRuleId":   "grant-rule-2",
		"ErId":          "er-1",
		"GrantTenantId": "tenant-1",
		"RegionId":      "cn-wulanchabu",
	}
	if _, err := vccGrantRuleState(grantRuleIdMismatch, "vcc-cn-1:grant-rule-1", prior, "cn-wulanchabu"); err == nil {
		t.Errorf("response GrantRuleId mismatch must error")
	}

	missingGrantRuleId := map[string]interface{}{
		"InstanceId":    "vcc-cn-1",
		"ErId":          "er-1",
		"GrantTenantId": "tenant-1",
		"RegionId":      "cn-wulanchabu",
	}
	if _, err := vccGrantRuleState(missingGrantRuleId, "vcc-cn-1:grant-rule-1", prior, "cn-wulanchabu"); err == nil {
		t.Errorf("response without GrantRuleId must error")
	}
}

func TestUnitVccGrantRuleListPage(t *testing.T) {
	entries, total, hasTotal, err := vccGrantRuleListPage(map[string]interface{}{
		"Total": float64(1),
		"Data": []interface{}{
			map[string]interface{}{"GrantRuleId": "gr-1"},
		},
	})
	if err != nil || len(entries) != 1 || entries[0]["GrantRuleId"] != "gr-1" || !hasTotal || total != 1 {
		t.Errorf("valid page: entries=%v total=%d hasTotal=%v err=%v", entries, total, hasTotal, err)
	}

	if entries, _, _, err := vccGrantRuleListPage(map[string]interface{}{"Total": float64(0)}); err != nil || len(entries) != 0 {
		t.Errorf("absent Data is an empty page: entries=%v err=%v", entries, err)
	}
	if _, _, _, err := vccGrantRuleListPage(map[string]interface{}{"Data": map[string]interface{}{}}); err == nil {
		t.Errorf("non-array Data must error")
	}
	if _, _, _, err := vccGrantRuleListPage(map[string]interface{}{"Data": []interface{}{"not-an-object"}}); err == nil {
		t.Errorf("non-object Data entry must error")
	}
}

func TestUnitVccGrantRuleReconcileMatches(t *testing.T) {
	matching := func(id string) map[string]interface{} {
		return map[string]interface{}{
			"InstanceId":    "vcc-1",
			"ErId":          "er-1",
			"GrantTenantId": "tenant-1",
			"GrantRuleId":   id,
		}
	}

	t.Run("pages advance on returned items until Total", func(t *testing.T) {
		pages := 0
		matches, err := vccGrantRuleReconcileMatches("vcc-1", "er-1", "tenant-1", func(page int) (map[string]interface{}, error) {
			pages++
			data := make([]interface{}, 0, 10)
			for i := 0; i < 10; i++ {
				if page == 7 && i == 3 {
					data = append(data, matching("gr-target"))
					continue
				}
				data = append(data, map[string]interface{}{"InstanceId": "vcc-other", "GrantRuleId": fmt.Sprintf("gr-%d-%d", page, i)})
			}
			return map[string]interface{}{"Total": float64(100), "Data": data}, nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if pages != 10 || len(matches) != 1 || matches[0] != "gr-target" {
			t.Errorf("got pages=%d matches=%v, want 10 pages and gr-target", pages, matches)
		}
	})

	t.Run("duplicate ids are deduplicated and multiple matches kept", func(t *testing.T) {
		pages := 0
		matches, err := vccGrantRuleReconcileMatches("vcc-1", "er-1", "tenant-1", func(page int) (map[string]interface{}, error) {
			pages++
			if page == 1 {
				return map[string]interface{}{"Total": float64(3), "Data": []interface{}{matching("gr-a"), matching("gr-b")}}, nil
			}
			return map[string]interface{}{"Total": float64(3), "Data": []interface{}{matching("gr-a"), matching("gr-c")}}, nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if pages != 2 || len(matches) != 3 || matches[0] != "gr-a" || matches[1] != "gr-b" || matches[2] != "gr-c" {
			t.Errorf("got pages=%d matches=%v, want 2 pages and [gr-a gr-b gr-c]", pages, matches)
		}
	})

	t.Run("empty page with remaining Total fails", func(t *testing.T) {
		if _, err := vccGrantRuleReconcileMatches("vcc-1", "er-1", "tenant-1", func(page int) (map[string]interface{}, error) {
			if page == 1 {
				return map[string]interface{}{"Total": float64(2), "Data": []interface{}{matching("gr-a")}}, nil
			}
			return map[string]interface{}{"Total": float64(2), "Data": []interface{}{}}, nil
		}); err == nil {
			t.Errorf("empty page before Total must fail reconciliation")
		}
	})

	t.Run("malformed page fails instead of matching nothing", func(t *testing.T) {
		if _, err := vccGrantRuleReconcileMatches("vcc-1", "er-1", "tenant-1", func(page int) (map[string]interface{}, error) {
			return map[string]interface{}{"Data": map[string]interface{}{}}, nil
		}); err == nil {
			t.Errorf("non-array Data must fail reconciliation")
		}
	})

	t.Run("repeated page without new ids fails instead of counting duplicates", func(t *testing.T) {
		pages := 0
		_, err := vccGrantRuleReconcileMatches("vcc-1", "er-1", "tenant-1", func(page int) (map[string]interface{}, error) {
			pages++
			data := make([]interface{}, 0, 50)
			for i := 0; i < 50; i++ {
				data = append(data, matching(fmt.Sprintf("gr-%d", i)))
			}
			return map[string]interface{}{"Total": float64(100), "Data": data}, nil
		})
		if err == nil || !strings.Contains(err.Error(), "did not advance") {
			t.Fatalf("repeated page must fail pagination, got err=%v", err)
		}
		if pages != 2 {
			t.Fatalf("repeated-page walk read %d pages, want 2", pages)
		}
	})

	t.Run("no total keeps paging until empty page", func(t *testing.T) {
		pages := 0
		matches, err := vccGrantRuleReconcileMatches("vcc-1", "er-1", "tenant-1", func(page int) (map[string]interface{}, error) {
			pages++
			if page == 1 {
				return map[string]interface{}{"Data": []interface{}{matching("gr-1")}}, nil
			}
			return map[string]interface{}{"Data": []interface{}{}}, nil
		})
		if err != nil || pages != 2 || len(matches) != 1 {
			t.Errorf("got pages=%d matches=%v err=%v, want 2 pages and gr-1", pages, matches, err)
		}
	})
}

func TestUnitVccGrantRuleTotal(t *testing.T) {
	if total, ok := vccGrantRuleTotal(map[string]interface{}{"Total": float64(2)}); !ok || total != 2 {
		t.Errorf("float total: got %d %v", total, ok)
	}
	if total, ok := vccGrantRuleTotal(map[string]interface{}{"Total": 3}); !ok || total != 3 {
		t.Errorf("int total: got %d %v", total, ok)
	}
	if _, ok := vccGrantRuleTotal(map[string]interface{}{}); ok {
		t.Errorf("missing total must be unknown")
	}
}

func newVccGrantRuleUnitClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build unit credential: %v", err)
	}
	endpoints := new(sync.Map)
	cfg := &clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-wulanchabu", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatalf("build unit client: %v", err)
	}
	endpoints.Store("eflo", endpoint)
	return client
}

func vccGrantRuleUnitResource(t *testing.T, client *tfclient.AliyunClient) (*vccGrantRuleResource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	r := &vccGrantRuleResource{}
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
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	return r, schemaResp.Schema, objType
}

func vccGrantRuleUnitPlanValue(t *testing.T, objType tftypes.Object) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["instance_id"] = tftypes.NewValue(tftypes.String, "vcc-1")
	values["er_id"] = tftypes.NewValue(tftypes.String, "er-1")
	values["grant_tenant_id"] = tftypes.NewValue(tftypes.String, "tenant-1")
	for _, name := range []string{"id", "instance_name", "tenant_id", "grant_rule_id", "used", "product", "create_time", "region_id"} {
		values[name] = tftypes.NewValue(objType.AttributeTypes[name], tftypes.UnknownValue)
	}
	return tftypes.NewValue(objType, values)
}

func vccGrantRuleUnitCreate(t *testing.T, r *vccGrantRuleResource, resourceSchema fwschema.Schema, objType tftypes.Object, ctx context.Context) *fwresource.CreateResponse {
	t.Helper()
	planValue := vccGrantRuleUnitPlanValue(t, objType)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(ctx, fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: resourceSchema, Raw: planValue},
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
	}, resp)
	return resp
}

func vccGrantRuleUnitWarnings(resp *fwresource.CreateResponse) string {
	var sb strings.Builder
	for _, d := range resp.Diagnostics.Warnings() {
		sb.WriteString(d.Summary())
		sb.WriteString(": ")
		sb.WriteString(d.Detail())
		sb.WriteString("\n")
	}
	return sb.String()
}

func vccGrantRuleUnitErrors(resp *fwresource.CreateResponse) string {
	var sb strings.Builder
	for _, d := range resp.Diagnostics.Errors() {
		sb.WriteString(d.Summary())
		sb.WriteString(": ")
		sb.WriteString(d.Detail())
		sb.WriteString("\n")
	}
	return sb.String()
}

func vccGrantRuleUnitRequestAction(r *http.Request) string {
	_ = r.ParseForm()
	if action := r.URL.Query().Get("Action"); action != "" {
		return action
	}
	return r.PostForm.Get("Action")
}

func TestUnitVccGrantRuleCreateReconcilesUnknownOutcome(t *testing.T) {
	var creates, lists, gets atomic.Int32
	var mu sync.Mutex
	var listForm url.Values
	client := newVccGrantRuleUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := vccGrantRuleUnitRequestAction(r)
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "CreateVccGrantRule":
			creates.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"Code":"InternalError","Message":"transient failure"}`))
		case "ListVccGrantRules":
			lists.Add(1)
			mu.Lock()
			listForm = r.PostForm
			mu.Unlock()
			_, _ = w.Write([]byte(`{"Code":0,"Message":"成功","Content":{"Total":1,"Data":[{"GrantRuleId":"gr-reconciled","InstanceId":"vcc-1","ErId":"er-1","GrantTenantId":"tenant-1"}]}}`))
		case "GetVccGrantRule":
			gets.Add(1)
			_, _ = w.Write([]byte(`{"Code":0,"Message":"成功","Content":{"InstanceId":"vcc-1","GrantRuleId":"gr-reconciled","ErId":"er-1","GrantTenantId":"tenant-1","RegionId":"cn-wulanchabu","InstanceName":"vcc-name","TenantId":"123","Used":false,"Product":"VCC","CreateTime":"1797973702000"}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
	r, resourceSchema, objType := vccGrantRuleUnitResource(t, client)
	resp := vccGrantRuleUnitCreate(t, r, resourceSchema, objType, context.Background())
	if resp.Diagnostics.HasError() {
		t.Fatalf("reconciled create must not return an error: %v", resp.Diagnostics)
	}
	if len(resp.Diagnostics.Warnings()) != 1 {
		t.Fatalf("reconciled create must return one warning, got: %s", vccGrantRuleUnitWarnings(resp))
	}
	if creates.Load() != 1 || lists.Load() != 1 || gets.Load() != 1 {
		t.Fatalf("request counts create=%d list=%d get=%d, want 1/1/1", creates.Load(), lists.Load(), gets.Load())
	}
	mu.Lock()
	form := listForm
	mu.Unlock()
	for field, want := range map[string]string{
		"InstanceId":    "vcc-1",
		"ErId":          "er-1",
		"GrantTenantId": "tenant-1",
		"RegionId":      "cn-wulanchabu",
		"PageNumber":    "1",
	} {
		if got := form.Get(field); got != want {
			t.Errorf("ListVccGrantRules request field %s = %q, want %q", field, got, want)
		}
	}
	if form.Get("EnablePage") == "" {
		t.Errorf("ListVccGrantRules request must enable server-side pagination (EnablePage)")
	}
	var state vccGrantRuleResourceModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("reading reconciled state: %v", diags)
	}
	if state.Id.ValueString() != "vcc-1:gr-reconciled" || state.GrantRuleId.ValueString() != "gr-reconciled" {
		t.Fatalf("reconciled identity = id %q grant_rule_id %q", state.Id.ValueString(), state.GrantRuleId.ValueString())
	}
	if state.InstanceName.ValueString() != "vcc-name" || state.RegionId.ValueString() != "cn-wulanchabu" {
		t.Fatalf("reconciled state = instance_name %q region_id %q", state.InstanceName.ValueString(), state.RegionId.ValueString())
	}
}

func TestUnitVccGrantRuleCreateReconcileFailureCases(t *testing.T) {
	cases := []struct {
		name     string
		listBody string
		want     string
	}{
		{
			name:     "no match reports unknown outcome and orphan guidance",
			listBody: `{"Code":0,"Message":"成功","Content":{"Total":0,"Data":[]}}`,
			want:     "orphaned rule may remain",
		},
		{
			name:     "multiple matches fail reconciliation",
			listBody: `{"Code":0,"Message":"成功","Content":{"Total":2,"Data":[{"GrantRuleId":"gr-a","InstanceId":"vcc-1","ErId":"er-1","GrantTenantId":"tenant-1"},{"GrantRuleId":"gr-b","InstanceId":"vcc-1","ErId":"er-1","GrantTenantId":"tenant-1"}]}}`,
			want:     "multiple grant rules match",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var lists, gets atomic.Int32
			client := newVccGrantRuleUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				action := vccGrantRuleUnitRequestAction(r)
				w.Header().Set("Content-Type", "application/json")
				switch action {
				case "CreateVccGrantRule":
					w.WriteHeader(http.StatusInternalServerError)
					_, _ = w.Write([]byte(`{"Code":"InternalError","Message":"transient failure"}`))
				case "ListVccGrantRules":
					lists.Add(1)
					_, _ = w.Write([]byte(tc.listBody))
				case "GetVccGrantRule":
					gets.Add(1)
					w.WriteHeader(http.StatusNotFound)
				default:
					w.WriteHeader(http.StatusNotFound)
				}
			})
			r, resourceSchema, objType := vccGrantRuleUnitResource(t, client)
			resp := vccGrantRuleUnitCreate(t, r, resourceSchema, objType, context.Background())
			if !resp.Diagnostics.HasError() {
				t.Fatalf("unreconciled create must return an error")
			}
			if text := vccGrantRuleUnitErrors(resp); !strings.Contains(text, tc.want) {
				t.Fatalf("create error = %q, want it to contain %q", text, tc.want)
			}
			if lists.Load() != 1 || gets.Load() != 0 {
				t.Fatalf("request counts list=%d get=%d, want 1/0", lists.Load(), gets.Load())
			}
			if !resp.State.Raw.IsNull() {
				t.Fatalf("unreconciled create must not persist state, got %v", resp.State.Raw)
			}
		})
	}
}

func TestUnitVccGrantRuleCreateReadFailureDoesNotTaint(t *testing.T) {
	t.Run("permanent read error keeps identity with warning", func(t *testing.T) {
		var gets atomic.Int32
		client := newVccGrantRuleUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			action := vccGrantRuleUnitRequestAction(r)
			w.Header().Set("Content-Type", "application/json")
			switch action {
			case "CreateVccGrantRule":
				_, _ = w.Write([]byte(`{"Code":0,"Message":"成功","Content":{"GrantRuleId":"gr-new"}}`))
			case "GetVccGrantRule":
				gets.Add(1)
				_, _ = w.Write([]byte(`{"Code":"Forbidden","Message":"access denied"}`))
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		})
		r, resourceSchema, objType := vccGrantRuleUnitResource(t, client)
		resp := vccGrantRuleUnitCreate(t, r, resourceSchema, objType, context.Background())
		if resp.Diagnostics.HasError() {
			t.Fatalf("a read failure after a known id must not taint the resource: %v", resp.Diagnostics)
		}
		if text := vccGrantRuleUnitWarnings(resp); !strings.Contains(text, "gr-new") || !strings.Contains(text, "replacement") {
			t.Fatalf("warning must retain the id and replacement guidance, got: %q", text)
		}
		if gets.Load() != 1 {
			t.Fatalf("GetVccGrantRule calls = %d, want 1", gets.Load())
		}
		var state vccGrantRuleResourceModel
		if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
			t.Fatalf("reading partial state: %v", diags)
		}
		if state.Id.ValueString() != "vcc-1:gr-new" || state.GrantRuleId.ValueString() != "gr-new" {
			t.Fatalf("partial state identity = id %q grant_rule_id %q, want vcc-1:gr-new / gr-new", state.Id.ValueString(), state.GrantRuleId.ValueString())
		}
	})

	t.Run("mapping failure keeps identity with warning", func(t *testing.T) {
		client := newVccGrantRuleUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			action := vccGrantRuleUnitRequestAction(r)
			w.Header().Set("Content-Type", "application/json")
			switch action {
			case "CreateVccGrantRule":
				_, _ = w.Write([]byte(`{"Code":0,"Message":"成功","Content":{"GrantRuleId":"gr-new"}}`))
			case "GetVccGrantRule":
				_, _ = w.Write([]byte(`{"Code":0,"Message":"成功","Content":{"InstanceId":"vcc-other","GrantRuleId":"gr-new","ErId":"er-1","GrantTenantId":"tenant-1","RegionId":"cn-wulanchabu"}}`))
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		})
		r, resourceSchema, objType := vccGrantRuleUnitResource(t, client)
		resp := vccGrantRuleUnitCreate(t, r, resourceSchema, objType, context.Background())
		if resp.Diagnostics.HasError() {
			t.Fatalf("a mapping failure after a known id must not taint the resource: %v", resp.Diagnostics)
		}
		if text := vccGrantRuleUnitWarnings(resp); !strings.Contains(text, "gr-new") || !strings.Contains(text, "could not be mapped") {
			t.Fatalf("mapping warning must retain the id and cause, got: %q", text)
		}
		var state vccGrantRuleResourceModel
		if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
			t.Fatalf("reading partial state: %v", diags)
		}
		if state.Id.ValueString() != "vcc-1:gr-new" || state.GrantRuleId.ValueString() != "gr-new" {
			t.Fatalf("partial state identity = id %q grant_rule_id %q, want vcc-1:gr-new / gr-new", state.Id.ValueString(), state.GrantRuleId.ValueString())
		}
	})

	t.Run("read timeout keeps identity with warning", func(t *testing.T) {
		var gets atomic.Int32
		client := newVccGrantRuleUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			action := vccGrantRuleUnitRequestAction(r)
			w.Header().Set("Content-Type", "application/json")
			switch action {
			case "CreateVccGrantRule":
				_, _ = w.Write([]byte(`{"Code":0,"Message":"成功","Content":{"GrantRuleId":"gr-new"}}`))
			case "GetVccGrantRule":
				gets.Add(1)
				_, _ = w.Write([]byte(`{"Code":1003,"Message":"not found"}`))
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		})
		r, resourceSchema, objType := vccGrantRuleUnitResource(t, client)
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		start := time.Now()
		resp := vccGrantRuleUnitCreate(t, r, resourceSchema, objType, ctx)
		if elapsed := time.Since(start); elapsed > 4*time.Second {
			t.Fatalf("read wait took %s, want it bounded by the caller operation budget", elapsed)
		}
		if resp.Diagnostics.HasError() {
			t.Fatalf("a read timeout after a known id must not taint the resource: %v", resp.Diagnostics)
		}
		if text := vccGrantRuleUnitWarnings(resp); !strings.Contains(text, "gr-new") {
			t.Fatalf("timeout warning must retain the id, got: %q", text)
		}
		if gets.Load() == 0 {
			t.Fatalf("GetVccGrantRule was never called")
		}
		var state vccGrantRuleResourceModel
		if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
			t.Fatalf("reading partial state: %v", diags)
		}
		if state.Id.ValueString() != "vcc-1:gr-new" || state.GrantRuleId.ValueString() != "gr-new" {
			t.Fatalf("partial state identity = id %q grant_rule_id %q, want vcc-1:gr-new / gr-new", state.Id.ValueString(), state.GrantRuleId.ValueString())
		}
	})
}

func TestUnitVccGrantRuleCreateReconcileSharesSingleBudget(t *testing.T) {
	t.Run("expired budget starts no reconcile request", func(t *testing.T) {
		var lists atomic.Int32
		client := newVccGrantRuleUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			lists.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
		})
		_, found, err := vccGrantRuleFindByCreateKey(context.Background(), client, "vcc-1", "er-1", "tenant-1", time.Now().Add(-time.Second))
		if err == nil || found {
			t.Fatalf("expired budget reconcile = (found=%v, err=%v), want an error", found, err)
		}
		if !strings.Contains(err.Error(), "budget is exhausted") {
			t.Fatalf("expired budget error = %v, want budget exhaustion", err)
		}
		if lists.Load() != 0 {
			t.Fatalf("expired budget sent %d List requests, want 0", lists.Load())
		}
	})

	t.Run("reconcile is bounded by the caller budget", func(t *testing.T) {
		var lists atomic.Int32
		client := newVccGrantRuleUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			action := vccGrantRuleUnitRequestAction(r)
			w.Header().Set("Content-Type", "application/json")
			switch action {
			case "CreateVccGrantRule":
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"Code":"InternalError","Message":"transient failure"}`))
			case "ListVccGrantRules":
				lists.Add(1)
				select {
				case <-r.Context().Done():
				case <-time.After(3 * time.Second):
				}
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		})
		r, resourceSchema, objType := vccGrantRuleUnitResource(t, client)
		ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
		defer cancel()
		start := time.Now()
		resp := vccGrantRuleUnitCreate(t, r, resourceSchema, objType, ctx)
		if elapsed := time.Since(start); elapsed > 4*time.Second {
			t.Fatalf("reconcile took %s, want it bounded by the single Create budget", elapsed)
		}
		if !resp.Diagnostics.HasError() {
			t.Fatalf("a failed reconciliation must return an error")
		}
		if text := vccGrantRuleUnitErrors(resp); !strings.Contains(text, "create outcome is unknown") {
			t.Fatalf("error must retain unknown-outcome guidance, got: %q", text)
		}
		if lists.Load() == 0 {
			t.Fatalf("reconciliation ListVccGrantRules was never called")
		}
	})

	t.Run("late unknown outcome does not open a second full budget", func(t *testing.T) {
		originalTimeout := vccGrantRuleTimeout
		vccGrantRuleTimeout = 2 * time.Second
		defer func() { vccGrantRuleTimeout = originalTimeout }()
		var lists atomic.Int32
		client := newVccGrantRuleUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			action := vccGrantRuleUnitRequestAction(r)
			w.Header().Set("Content-Type", "application/json")
			switch action {
			case "CreateVccGrantRule":
				select {
				case <-r.Context().Done():
				case <-time.After(1500 * time.Millisecond):
				}
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"Code":"InternalError","Message":"transient failure"}`))
			case "ListVccGrantRules":
				lists.Add(1)
				select {
				case <-r.Context().Done():
				case <-time.After(5 * time.Second):
				}
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		})
		r, resourceSchema, objType := vccGrantRuleUnitResource(t, client)
		start := time.Now()
		resp := vccGrantRuleUnitCreate(t, r, resourceSchema, objType, context.Background())
		elapsed := time.Since(start)
		if elapsed > 3*time.Second {
			t.Fatalf("create plus reconcile took %s with a 2s operation budget, want no second full budget", elapsed)
		}
		if !resp.Diagnostics.HasError() {
			t.Fatalf("a failed reconciliation must return an error")
		}
		if lists.Load() > 0 && !strings.Contains(vccGrantRuleUnitErrors(resp), "create outcome is unknown") {
			t.Fatalf("error must retain unknown-outcome guidance, got: %q", vccGrantRuleUnitErrors(resp))
		}
	})
}

func vccGrantRuleUnitStateValue(t *testing.T, objType tftypes.Object) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["id"] = tftypes.NewValue(tftypes.String, "vcc-1:gr-1")
	values["instance_id"] = tftypes.NewValue(tftypes.String, "vcc-1")
	values["er_id"] = tftypes.NewValue(tftypes.String, "er-1")
	values["grant_tenant_id"] = tftypes.NewValue(tftypes.String, "tenant-1")
	values["grant_rule_id"] = tftypes.NewValue(tftypes.String, "gr-1")
	values["region_id"] = tftypes.NewValue(tftypes.String, "cn-wulanchabu")
	return tftypes.NewValue(objType, values)
}

func TestUnitVccGrantRuleReadRejectsMismatchedGrantRuleId(t *testing.T) {
	client := newVccGrantRuleUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := vccGrantRuleUnitRequestAction(r)
		w.Header().Set("Content-Type", "application/json")
		if action == "GetVccGrantRule" {
			_, _ = w.Write([]byte(`{"Code":0,"Message":"成功","Content":{"InstanceId":"vcc-1","GrantRuleId":"gr-2","ErId":"er-1","GrantTenantId":"tenant-1","RegionId":"cn-wulanchabu","InstanceName":"other","Used":true}}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})
	r, resourceSchema, objType := vccGrantRuleUnitResource(t, client)
	stateValue := vccGrantRuleUnitStateValue(t, objType)
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("Read must reject a response whose GrantRuleId differs from the state id")
	}
	var text strings.Builder
	for _, d := range resp.Diagnostics.Errors() {
		text.WriteString(d.Summary())
		text.WriteString(": ")
		text.WriteString(d.Detail())
		text.WriteString("\n")
	}
	if !strings.Contains(text.String(), "GrantRuleId") {
		t.Fatalf("Read error must mention the GrantRuleId mismatch, got: %q", text.String())
	}
}

func TestUnitVccGrantRuleCreateContextErrorClassification(t *testing.T) {
	throttled := &tea.SDKError{StatusCode: vccGrantRuleTestIntPtr(429), Code: vccGrantRuleTestStrPtr("Rejected.Throttling")}
	serverErr := &tea.SDKError{StatusCode: vccGrantRuleTestIntPtr(500)}
	ctxErr := context.DeadlineExceeded

	t.Run("no dispatched attempt is request not sent", func(t *testing.T) {
		err := vccGrantRuleResolveCreateContextError(ctxErr, 0, false, nil)
		if err == nil || !strings.Contains(err.Error(), tfclient.ErrRpcRequestNotSent.Error()) {
			t.Fatalf("got %v, want ErrRpcRequestNotSent", err)
		}
	})

	t.Run("abandoned attempt keeps context error even with stale throttle", func(t *testing.T) {
		err := vccGrantRuleResolveCreateContextError(ctxErr, 2, true, throttled)
		if err != ctxErr {
			t.Fatalf("got %v, want the context error to keep the outcome unknown", err)
		}
	})

	t.Run("completed definite rejection replaces context error", func(t *testing.T) {
		err := vccGrantRuleResolveCreateContextError(ctxErr, 1, false, throttled)
		if err != throttled {
			t.Fatalf("got %v, want the definite throttling rejection", err)
		}
	})

	t.Run("completed unknown failure keeps context error", func(t *testing.T) {
		err := vccGrantRuleResolveCreateContextError(ctxErr, 1, false, serverErr)
		if err != ctxErr {
			t.Fatalf("got %v, want the context error to keep the outcome unknown", err)
		}
	})
}

func TestUnitVccGrantRuleCreateStaleThrottleDoesNotMaskAbandonedAttempt(t *testing.T) {
	originalTimeout := vccGrantRuleTimeout
	vccGrantRuleTimeout = 4 * time.Second
	defer func() { vccGrantRuleTimeout = originalTimeout }()
	var creates atomic.Int32
	client := newVccGrantRuleUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := vccGrantRuleUnitRequestAction(r)
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "CreateVccGrantRule":
			if creates.Add(1) == 1 {
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"Code":"Rejected.Throttling","Message":"request was throttled"}`))
				return
			}
			select {
			case <-r.Context().Done():
			case <-time.After(3 * time.Second):
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
	r, resourceSchema, objType := vccGrantRuleUnitResource(t, client)
	start := time.Now()
	resp := vccGrantRuleUnitCreate(t, r, resourceSchema, objType, context.Background())
	if elapsed := time.Since(start); elapsed > 8*time.Second {
		t.Fatalf("create took %s, want it bounded by the 4s operation budget", elapsed)
	}
	if creates.Load() < 2 {
		t.Fatalf("dispatched attempts = %d, want a second attempt in flight when the budget ends", creates.Load())
	}
	if !resp.Diagnostics.HasError() {
		t.Fatalf("create must fail when the budget ends with an abandoned attempt")
	}
	if text := vccGrantRuleUnitErrors(resp); !strings.Contains(text, "create outcome is unknown") {
		t.Fatalf("error must stay the unknown-outcome diagnosis instead of the stale 429, got: %q", text)
	}
}
