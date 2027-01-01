package apig

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"reflect"
	"testing"
)

func TestGatewayAccessRoundTrip(t *testing.T) {
	for _, kind := range []string{"Internet", "Intranet", "InternetAndIntranet"} {
		input := map[string]interface{}{"type": kind}
		want := map[string]interface{}{"type": kind}
		if kind != "Internet" {
			input["endpoint_security_group_id"] = "sg-test"
			want["endpointSecurityGroupId"] = "sg-test"
		}
		d := schema.TestResourceDataRaw(t, ResourceGateway().Schema, map[string]interface{}{"network_access_config": []interface{}{input}})
		if got := expandGatewayAccess(d); !reflect.DeepEqual(got, want) {
			t.Fatalf("request: %#v", got)
		}
		raw := map[string]interface{}{"networkAccessConfig": want}
		expected := []map[string]interface{}{input}
		if got := flattenGatewayAccess(raw); !reflect.DeepEqual(got, expected) {
			t.Fatalf("read: %#v", got)
		}
		if kind != "Internet" {
			delete(want, "endpointSecurityGroupId")
			raw["privateLink"] = map[string]interface{}{"endpointSecurityGroupId": "sg-test"}
			if got := flattenGatewayAccess(raw); !reflect.DeepEqual(got, expected) {
				t.Fatalf("fallback: %#v", got)
			}
		}
	}
	if expandGatewayAccess(schema.TestResourceDataRaw(t, ResourceGateway().Schema, nil)) != nil || flattenGatewayAccess(nil) != nil {
		t.Fatal("unexpected empty block")
	}
}

func TestGatewayAccessPrivateLink(t *testing.T) {
	d := schema.TestResourceDataRaw(t, ResourceGateway().Schema, nil)
	for _, stage := range []string{"Pending", "Ready", ""} {
		var raw map[string]interface{}
		domain := ""
		if stage == "Ready" {
			domain = "example.invalid"
		}
		if stage != "" {
			raw = map[string]interface{}{"privateLink": map[string]interface{}{"stage": stage, "endpointDomain": domain}}
		}
		if err := readGatewayPrivateLink(d, raw); err != nil {
			t.Fatal(err)
		}
		if d.Get("private_link_stage") != stage || d.Get("private_link_endpoint_domain") != domain {
			t.Fatalf("incorrect endpoint state for %q", stage)
		}
	}
}

func TestGatewayAccessDerivedSwitch(t *testing.T) {
	sw := ResourceGateway().Schema["vswitch"]
	if !sw.Optional || !sw.Computed || !sw.ForceNew {
		t.Fatal("accept the derived primary switch but replace on explicit changes")
	}
}
