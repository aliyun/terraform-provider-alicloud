package ddoscoo

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	sdkErrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestUnitDdosCooDomainResourceGovernanceSchema(t *testing.T) {
	r := ResourceDdoscooDomainResource()
	keys := []string{
		"l7_rs_policy",
		"upstream_retry",
		"upstream_keepalive",
		"downstream_keepalive",
		"cname_reuse",
		"http2_enable",
		"cc_enable",
		"ai_rule_enable",
		"area_block",
		"area_block_enable",
		"precise_access_enable",
		"access_mode",
		"web_access_log_enable",
	}
	for _, key := range keys {
		if _, ok := r.Schema[key]; !ok {
			t.Fatalf("expected schema attribute %q to be registered", key)
		}
	}

	if r.Schema["cname_reuse"].Type != schema.TypeList {
		t.Fatalf("cname_reuse should be a TypeList, got %v", r.Schema["cname_reuse"].Type)
	}
	for _, key := range []string{"l7_rs_policy", "upstream_keepalive"} {
		if r.Schema[key].Type != schema.TypeList {
			t.Fatalf("%s should be a TypeList block, got %v", key, r.Schema[key].Type)
		}
	}
}

func TestUnitDdosCooBoolToInt01(t *testing.T) {
	cases := []struct {
		in   interface{}
		want int
	}{
		{true, 1},
		{false, 0},
		{"true", 1},
		{"false", 0},
		{"1", 1},
		{float64(1), 1},
		{float64(0), 0},
		{int(1), 1},
		{int(0), 0},
		{nil, 0},
	}
	for _, c := range cases {
		if got := ddosCooBoolToInt01(c.in); got != c.want {
			t.Fatalf("ddosCooBoolToInt01(%v) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestUnitDdosCooDomainResourceL7RsPolicyState(t *testing.T) {
	objectRaw := map[string]interface{}{
		"ProxyMode": "weight_ip_hash",
		"Attributes": []interface{}{
			map[string]interface{}{
				"RsType":     0,
				"RealServer": "2.2.2.2",
				"Attribute": map[string]interface{}{
					"Weight":         float64(50),
					"ConnectTimeout": float64(4),
					"FailTimeout":    float64(20),
					"MaxFails":       float64(2),
					"Mode":           "backup",
					"ReadTimeout":    float64(150),
					"SendTimeout":    float64(160),
				},
			},
			map[string]interface{}{
				"RsType":     0,
				"RealServer": "1.1.1.1",
			},
		},
	}
	state := ddosCooDomainResourceL7RsPolicyState(objectRaw)
	if len(state) != 1 {
		t.Fatalf("expected single l7_rs_policy state item, got %d", len(state))
	}
	if state[0]["proxy_mode"] != "ip_hash" {
		t.Fatalf("expected normalized proxy_mode ip_hash, got %v", state[0]["proxy_mode"])
	}
	attributes, ok := state[0]["attributes"].([]map[string]interface{})
	if !ok || len(attributes) != 2 {
		t.Fatalf("expected 2 attributes, got %#v", state[0]["attributes"])
	}
	first := attributes[0]
	if first["real_server"] != "2.2.2.2" || first["weight"] != 50 || first["connect_timeout"] != 4 || first["fail_timeout"] != 20 || first["max_fails"] != 2 || first["mode"] != "backup" || first["read_timeout"] != 150 || first["send_timeout"] != 160 {
		t.Fatalf("unexpected attribute values: %#v", first)
	}
	second := attributes[1]
	if second["real_server"] != "1.1.1.1" || second["weight"] != 100 || second["connect_timeout"] != 5 || second["fail_timeout"] != 10 || second["max_fails"] != 3 || second["mode"] != "active" || second["read_timeout"] != 120 || second["send_timeout"] != 120 {
		t.Fatalf("expected contract defaults for missing attribute fields: %#v", second)
	}
}

func TestUnitDdosCooDomainResourceL7RsPolicyRequest(t *testing.T) {
	raw := []interface{}{
		map[string]interface{}{
			"proxy_mode": "rr",
			"attributes": []interface{}{
				map[string]interface{}{
					"real_server":     "2.2.2.2",
					"weight":          50,
					"connect_timeout": 5,
					"fail_timeout":    10,
					"max_fails":       3,
					"mode":            "active",
					"read_timeout":    120,
					"send_timeout":    130,
				},
				map[string]interface{}{
					"real_server": "1.1.1.1",
					"weight":      100,
					"mode":        "backup",
				},
			},
		},
	}
	encoded := ddosCooDomainResourceL7RsPolicyRequest(raw)
	policy := make(map[string]interface{})
	if err := json.Unmarshal([]byte(encoded), &policy); err != nil {
		t.Fatalf("policy request is not valid json: %v (%s)", err, encoded)
	}
	if policy["ProxyMode"] != "rr" {
		t.Fatalf("unexpected ProxyMode: %#v", policy["ProxyMode"])
	}
	attributes, ok := policy["Attributes"].([]interface{})
	if !ok || len(attributes) != 2 {
		t.Fatalf("expected 2 attributes in request, got %#v", policy["Attributes"])
	}
	first := attributes[0].(map[string]interface{})
	if first["RealServer"] != "1.1.1.1" {
		t.Fatalf("expected canonical attribute order, got %#v", first)
	}
	firstBody := first["Attribute"].(map[string]interface{})
	if firstBody["Weight"] != float64(100) || firstBody["Mode"] != "backup" {
		t.Fatalf("unexpected first attribute body: %#v", firstBody)
	}
	if _, ok := firstBody["ConnectTimeout"]; ok {
		t.Fatalf("unset fields should not be sent: %#v", firstBody)
	}
	second := attributes[1].(map[string]interface{})
	if second["RealServer"] != "2.2.2.2" {
		t.Fatalf("expected canonical attribute order, got %#v", second)
	}
	secondBody := second["Attribute"].(map[string]interface{})
	if secondBody["Weight"] != float64(50) || secondBody["ConnectTimeout"] != float64(5) || secondBody["FailTimeout"] != float64(10) || secondBody["MaxFails"] != float64(3) || secondBody["Mode"] != "active" || secondBody["ReadTimeout"] != float64(120) || secondBody["SendTimeout"] != float64(130) {
		t.Fatalf("unexpected second attribute body: %#v", secondBody)
	}
	if got := ddosCooDomainResourceL7RsPolicyRequest([]interface{}{map[string]interface{}{}}); got != "" {
		t.Fatalf("expected empty request for block without proxy_mode, got %s", got)
	}
}

func TestUnitDdosCooDomainResourceUpstreamKeepalive(t *testing.T) {
	objectRaw := map[string]interface{}{
		"RsKeepalive": map[string]interface{}{
			"Enabled":            true,
			"KeepaliveRequests":  float64(1000),
			"KeepaliveTimeout":   float64(30),
			"DsKeepaliveTimeout": float64(120),
		},
	}
	state := ddosCooDomainResourceUpstreamKeepaliveState(objectRaw)
	if len(state) != 1 {
		t.Fatalf("expected single upstream_keepalive state item, got %d", len(state))
	}
	if state[0]["enabled"] != true || state[0]["keepalive_requests"] != 1000 || state[0]["keepalive_timeout"] != 30 {
		t.Fatalf("unexpected upstream_keepalive state: %#v", state[0])
	}
	if got := ddosCooDomainResourceUpstreamKeepaliveState(map[string]interface{}{}); got != nil {
		t.Fatalf("expected nil state when RsKeepalive is absent, got %#v", got)
	}
	encoded := ddosCooDomainResourceUpstreamKeepaliveRequest([]interface{}{map[string]interface{}{
		"enabled":            true,
		"keepalive_requests": 1000,
		"keepalive_timeout":  30,
	}})
	keepalive := make(map[string]interface{})
	if err := json.Unmarshal([]byte(encoded), &keepalive); err != nil {
		t.Fatalf("keepalive request is not valid json: %v (%s)", err, encoded)
	}
	if keepalive["enabled"] != true || keepalive["keepalive_requests"] != float64(1000) || keepalive["keepalive_timeout"] != float64(30) {
		t.Fatalf("unexpected keepalive request: %#v", keepalive)
	}
	if got := ddosCooDomainResourceUpstreamKeepaliveRequest(nil); got != "" {
		t.Fatalf("expected empty request for nil block, got %s", got)
	}
}

func TestUnitDdosCooDomainResourceHttpsExtWithoutHttp2(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{`{"Http2":1,"Http2https":0,"Https2http":1}`, `{"Http2https":0,"Https2http":1}`},
		{`{"Http2https":0}`, `{"Http2https":0}`},
		{`null`, `null`},
		{`not-json`, `not-json`},
	}
	for _, c := range cases {
		if got := ddosCooDomainResourceHttpsExtWithoutHttp2(c.in); got != c.want {
			t.Fatalf("ddosCooDomainResourceHttpsExtWithoutHttp2(%s) = %s, want %s", c.in, got, c.want)
		}
	}
}

func TestUnitDdosCooTransientErrorClassification(t *testing.T) {
	sharedWritePolicy := helper.DefaultWritePolicy()
	for _, code := range []string{"SelbCallFailed", "ServerError"} {
		sdkErr := &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String(code), Message: tea.String("transient")}
		if got := helper.ClassifyRetryError(sdkErr, sharedWritePolicy.ExtraRetryable); got != helper.RetryClassNonRetryable {
			t.Fatalf("shared write policy must not classify DdosCoo code %s as retryable, got %v", code, got)
		}
		serverErr := sdkErrors.NewServerError(400, fmt.Sprintf(`{"Code":%q,"Message":"transient"}`, code), "")
		if got := helper.ClassifyRetryError(serverErr, sharedWritePolicy.ExtraRetryable); got != helper.RetryClassNonRetryable {
			t.Fatalf("shared write policy must not classify DdosCoo server error %s as retryable, got %v", code, got)
		}
		ddosWritePolicy := ddosCooDomainResourceWritePolicy("ModifyHeaders")
		if got := helper.ClassifyRetryError(sdkErr, ddosWritePolicy.ExtraRetryable); got != helper.RetryClassCustom {
			t.Fatalf("expected custom retry class for DdosCoo code %s on DdosCoo write, got %v", code, got)
		}
		ddosReadPolicy := ddosCooDomainResourceReadPolicy()
		if got := helper.ClassifyRetryError(sdkErr, ddosReadPolicy.ExtraRetryable); got != helper.RetryClassCustom {
			t.Fatalf("expected custom retry class for DdosCoo code %s on DdosCoo read, got %v", code, got)
		}
	}
	internal := &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InternalError"), Message: tea.String("transient")}
	if got := helper.ClassifyRetryError(internal, sharedWritePolicy.ExtraRetryable); got != helper.RetryClassServer5xx {
		t.Fatalf("expected InternalError to keep server_5xx retry class, got %v", got)
	}
	if sharedWritePolicy.MaxServer5xxRetries != 1 {
		t.Fatalf("expected write 5xx budget to be 1 retry, got %d", sharedWritePolicy.MaxServer5xxRetries)
	}
	if readPolicy := helper.DefaultReadPolicy(); readPolicy.MaxServer5xxRetries != 2 {
		t.Fatalf("expected read 5xx budget to be 2 retries, got %d", readPolicy.MaxServer5xxRetries)
	}
	terminal := &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InvalidParameter"), Message: tea.String("bad request")}
	if got := helper.ClassifyRetryError(terminal, ddosCooDomainResourceWritePolicy("CreateDomainResource").ExtraRetryable); got != helper.RetryClassNonRetryable {
		t.Fatalf("expected InvalidParameter to be non-retryable, got %v", got)
	}
}

func TestUnitDdosCooDomainResourceWritePolicyTransientCodes(t *testing.T) {
	cases := []struct {
		action    string
		code      string
		retryable bool
	}{
		{"CreateDomainResource", "InternalError", true},
		{"CreateDomainResource", "SelbCallFailed", true},
		{"CreateDomainResource", "ServerError", true},
		{"CreateDomainResource", "InvalidInstanceId", true},
		{"CreateDomainResource", "ResourceNotValid", true},
		{"CreateDomainResource", "InvalidParameter", false},
		{"DeleteDomainResource", "InternalError", true},
		{"DeleteDomainResource", "SelbCallFailed", true},
		{"DeleteDomainResource", "ServerError", true},
		{"ModifyDomainResource", "InvalidInstanceId", true},
		{"ModifyDomainResource", "ResourceNotValid", true},
		{"ModifyDomainResource", "SubmitCertToCertCenterFailed", false},
		{"AssociateWebCert", "SubmitCertToCertCenterFailed", true},
		{"AssociateWebCert", "InvalidInstanceId", false},
		{"ModifyHeaders", "InvalidInstanceId", false},
		{"ModifyHeaders", "SelbCallFailed", true},
	}
	for _, c := range cases {
		err := &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String(c.code), Message: tea.String("transient")}
		class := helper.ClassifyRetryError(err, ddosCooDomainResourceWritePolicy(c.action).ExtraRetryable)
		if got := class != helper.RetryClassNonRetryable; got != c.retryable {
			t.Fatalf("%s/%s: retryable=%v want %v (class=%v)", c.action, c.code, got, c.retryable, class)
		}
	}
	createPolicy := ddosCooDomainResourceWritePolicy("CreateDomainResource")
	if createPolicy.MaxServer5xxRetries != 0 || createPolicy.MaxTransientInfraRetries != 0 {
		t.Fatalf("create policy must stay non-idempotent, got 5xx=%d transient=%d", createPolicy.MaxServer5xxRetries, createPolicy.MaxTransientInfraRetries)
	}
	if updatePolicy := ddosCooDomainResourceWritePolicy("ModifyHeaders"); updatePolicy.MaxServer5xxRetries != 1 {
		t.Fatalf("expected update write 5xx budget 1, got %d", updatePolicy.MaxServer5xxRetries)
	}
}

func TestUnitDdosCooDomainResourcePendingUpdateFields(t *testing.T) {
	d := schema.TestResourceDataRaw(t, ResourceDdoscooDomainResource().Schema, map[string]interface{}{
		"domain":                "example.com",
		"instance_ids":          []interface{}{"ddoscoo-cn-1"},
		"proxy_types":           []interface{}{map[string]interface{}{"proxy_ports": []interface{}{80}, "proxy_type": "http"}},
		"real_servers":          []interface{}{"1.1.1.1"},
		"rs_type":               0,
		"ocsp_enabled":          true,
		"area_block_enable":     1,
		"access_mode":           1,
		"web_access_log_enable": 1,
	})
	contains := func(values []string, want string) bool {
		for _, value := range values {
			if value == want {
				return true
			}
		}
		return false
	}
	first := ddosCooDomainResourcePendingUpdateFields(d, "ModifyDomainResource")
	for _, field := range []string{"instance_ids", "ocsp_enabled", "area_block_enable", "access_mode", "web_access_log_enable"} {
		if !contains(first, field) {
			t.Fatalf("expected %s to remain pending at ModifyDomainResource, got %v", field, first)
		}
	}
	for _, field := range []string{"custom_headers", "http2_enable", "cc_enable", "area_block"} {
		if contains(first, field) {
			t.Fatalf("expected %s not to be pending at ModifyDomainResource, got %v", field, first)
		}
	}
	ocsp := ddosCooDomainResourcePendingUpdateFields(d, "ModifyOcspStatus")
	if contains(ocsp, "instance_ids") || !contains(ocsp, "ocsp_enabled") {
		t.Fatalf("unexpected pending fields at ModifyOcspStatus: %v", ocsp)
	}
	areaSwitch := ddosCooDomainResourcePendingUpdateFields(d, "ModifyWebAreaBlockSwitch")
	if contains(areaSwitch, "ocsp_enabled") || contains(areaSwitch, "area_block") || !contains(areaSwitch, "area_block_enable") || !contains(areaSwitch, "access_mode") {
		t.Fatalf("unexpected pending fields at ModifyWebAreaBlockSwitch: %v", areaSwitch)
	}
	for _, action := range []string{"EnableWebAccessLogConfig", "DisableWebAccessLogConfig"} {
		pending := ddosCooDomainResourcePendingUpdateFields(d, action)
		if len(pending) != 1 || pending[0] != "web_access_log_enable" {
			t.Fatalf("expected only web_access_log_enable pending at %s, got %v", action, pending)
		}
	}
	if pending := ddosCooDomainResourcePendingUpdateFields(d, "Read"); len(pending) != 0 {
		t.Fatalf("expected no pending update fields at Read, got %v", pending)
	}
}
