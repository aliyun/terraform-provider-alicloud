package wafopenapi

import "testing"

func TestExpandWafv3CloudResourceListenDDoS(t *testing.T) {
	listen, err := expandWafv3CloudResourceListen(map[string]interface{}{
		"resource_product": "ddos",
		"domain":           "www.example.com",
		"port":             0,
		"protocol":         "",
	}, map[string]bool{}, true)
	if err != nil {
		t.Fatal(err)
	}
	if listen["ResourceProduct"] != "ddos" {
		t.Fatalf("ResourceProduct = %#v", listen["ResourceProduct"])
	}
	if listen["Domain"] != "www.example.com" {
		t.Fatalf("Domain = %#v", listen["Domain"])
	}
	if _, ok := listen["Port"]; ok {
		t.Fatal("unset port was sent")
	}
	if _, ok := listen["ResourceInstanceId"]; ok {
		t.Fatal("DDoS listen included ResourceInstanceId")
	}
}

func TestExpandWafv3CloudResourceListenModifyOmitsIdentity(t *testing.T) {
	listen, err := expandWafv3CloudResourceListen(map[string]interface{}{
		"resource_product":     "ddos",
		"domain":               "www.example.com",
		"protocol":             "https",
		"http2_enabled":        false,
		"enable_tlsv3":         true,
		"tls_version":          "tlsv1.2",
		"custom_ciphers":       []interface{}{"ECDHE-ECDSA-AES128-GCM-SHA256"},
		"resource_instance_id": "lb-example",
		"port":                 443,
	}, map[string]bool{
		"http2_enabled":  true,
		"enable_tlsv3":   true,
		"tls_version":    true,
		"custom_ciphers": true,
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := listen["ResourceProduct"]; ok {
		t.Fatal("modify listen included ResourceProduct")
	}
	if _, ok := listen["Domain"]; ok {
		t.Fatal("modify listen included Domain")
	}
	if _, ok := listen["Port"]; ok {
		t.Fatal("modify listen included Port")
	}
	if listen["Protocol"] != "https" || listen["TLSVersion"] != "tlsv1.2" || listen["EnableTLSv3"] != true || listen["Http2Enabled"] != false {
		t.Fatalf("modify listen = %#v", listen)
	}
}

func TestExpandWafv3CloudResourceListenSkipsUnconfiguredBool(t *testing.T) {
	listen, err := expandWafv3CloudResourceListen(map[string]interface{}{
		"resource_product":     "clb7",
		"resource_instance_id": "lb-example",
		"port":                 80,
		"protocol":             "http",
		"http2_enabled":        false,
	}, map[string]bool{}, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := listen["Http2Enabled"]; ok {
		t.Fatal("unconfigured http2_enabled was sent")
	}
	if listen["Port"] != 80 || listen["ResourceInstanceId"] != "lb-example" {
		t.Fatalf("identity listen = %#v", listen)
	}
}

func TestExpandWafv3CloudResourceRedirect(t *testing.T) {
	redirect, ok := expandWafv3CloudResourceRedirect(map[string]interface{}{
		"request_headers": []interface{}{
			map[string]interface{}{"key": "x-waf", "value": "on"},
		},
		"xff_header_mode": 0,
		"read_timeout":    30,
		"keepalive":       false,
	}, map[string]bool{
		"request_headers": true,
		"xff_header_mode": true,
		"read_timeout":    true,
		"keepalive":       true,
	})
	if !ok {
		t.Fatal("expected redirect payload")
	}
	if redirect["XffHeaderMode"] != 0 || redirect["ReadTimeout"] != 30 || redirect["Keepalive"] != false {
		t.Fatalf("redirect = %#v", redirect)
	}
	headers, ok := redirect["RequestHeaders"].([]interface{})
	if !ok || len(headers) != 1 {
		t.Fatalf("headers = %#v", redirect["RequestHeaders"])
	}
}

func TestValidateWafv3CloudResourceListen(t *testing.T) {
	if err := validateWafv3CloudResourceListen(map[string]interface{}{
		"resource_product": "ddos",
		"domain":           "www.example.com",
	}); err != nil {
		t.Fatal(err)
	}
	if err := validateWafv3CloudResourceListen(map[string]interface{}{
		"resource_product": "ddos",
	}); err == nil {
		t.Fatal("expected missing domain to fail")
	}
	if err := validateWafv3CloudResourceListen(map[string]interface{}{
		"resource_product":     "ecs",
		"resource_instance_id": "i-example",
	}); err != nil {
		t.Fatal(err)
	}
	if err := validateWafv3CloudResourceListen(map[string]interface{}{
		"resource_product": "nlb",
	}); err == nil {
		t.Fatal("expected missing instance id to fail")
	}
}
