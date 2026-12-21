package cloudfirewall

import (
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestUnitCloudFirewallVpcFirewallCenFirewallVpcArgs(t *testing.T) {
	eniList := func(enis ...map[string]interface{}) []interface{} {
		raw := make([]interface{}, 0, len(enis))
		for _, eni := range enis {
			raw = append(raw, eni)
		}
		return raw
	}

	tests := []struct {
		name     string
		object   map[string]interface{}
		expected map[string]interface{}
	}{
		{
			name: "deprecated zone ids are used without interpreting service zone order",
			object: map[string]interface{}{
				"FirewallVpc": map[string]interface{}{
					"ZoneId":               "zone-a",
					"StandbyZoneId":        "zone-b",
					"FirewallServiceZones": []interface{}{"zone-x", "zone-y"},
					"VpcCidr":              "10.0.0.0/8",
					"VswitchCidr":          "10.219.219.216/29",
					"VswitchZoneId":        "zone-a",
					"VswitchId":            "vsw-firewall",
				},
				"LocalVpc": map[string]interface{}{
					"EniList": eniList(map[string]interface{}{"EniVSwitchId": "vsw-eni"}),
				},
			},
			expected: map[string]interface{}{
				"vswitch_id":                   "vsw-eni",
				"firewall_vpc_zone_id":         "zone-a",
				"firewall_vpc_standby_zone_id": "zone-b",
				"firewall_vpc_cidr_block":      "10.0.0.0/8",
				"firewall_vswitch_cidr_block":  "10.219.219.216/29",
				"firewall_vswitch_zone_id":     "zone-a",
			},
		},
		{
			name: "service zones do not infer primary or standby when deprecated ids are absent",
			object: map[string]interface{}{
				"FirewallVpc": map[string]interface{}{
					"FirewallServiceZones": []interface{}{"zone-x", "zone-y"},
					"VswitchId":            "vsw-firewall",
				},
				"LocalVpc": map[string]interface{}{
					"EniList": eniList(map[string]interface{}{"EniVSwitchId": "vsw-eni"}),
				},
			},
			expected: map[string]interface{}{
				"vswitch_id":                  "vsw-eni",
				"firewall_vpc_cidr_block":     nil,
				"firewall_vswitch_cidr_block": nil,
				"firewall_vswitch_zone_id":    nil,
			},
		},
		{
			name: "missing EniList leaves vswitch_id unset instead of using the firewall VPC vSwitch",
			object: map[string]interface{}{
				"FirewallVpc": map[string]interface{}{
					"ZoneId":    "zone-a",
					"VswitchId": "vsw-firewall",
				},
				"LocalVpc": map[string]interface{}{},
			},
			expected: map[string]interface{}{
				"firewall_vpc_zone_id":        "zone-a",
				"firewall_vpc_cidr_block":     nil,
				"firewall_vswitch_cidr_block": nil,
				"firewall_vswitch_zone_id":    nil,
			},
		},
		{
			name: "null EniList leaves vswitch_id unset instead of using the firewall VPC vSwitch",
			object: map[string]interface{}{
				"FirewallVpc": map[string]interface{}{
					"ZoneId":    "zone-a",
					"VswitchId": "vsw-firewall",
				},
				"LocalVpc": map[string]interface{}{
					"EniList": nil,
				},
			},
			expected: map[string]interface{}{
				"firewall_vpc_zone_id":        "zone-a",
				"firewall_vpc_cidr_block":     nil,
				"firewall_vswitch_cidr_block": nil,
				"firewall_vswitch_zone_id":    nil,
			},
		},
		{
			name: "empty EniList leaves vswitch_id unset instead of using the firewall VPC vSwitch",
			object: map[string]interface{}{
				"FirewallVpc": map[string]interface{}{
					"ZoneId":    "zone-a",
					"VswitchId": "vsw-firewall",
				},
				"LocalVpc": map[string]interface{}{
					"EniList": []interface{}{},
				},
			},
			expected: map[string]interface{}{
				"firewall_vpc_zone_id":        "zone-a",
				"firewall_vpc_cidr_block":     nil,
				"firewall_vswitch_cidr_block": nil,
				"firewall_vswitch_zone_id":    nil,
			},
		},
		{
			name: "conflicting ENI vSwitches do not select by list order",
			object: map[string]interface{}{
				"FirewallVpc": map[string]interface{}{
					"ZoneId":    "zone-a",
					"VswitchId": "vsw-firewall",
				},
				"LocalVpc": map[string]interface{}{
					"EniList": eniList(
						map[string]interface{}{"EniVSwitchId": ""},
						map[string]interface{}{},
						map[string]interface{}{"EniVSwitchId": "vsw-eni-2"},
						map[string]interface{}{"EniVSwitchId": "vsw-eni-3"},
					),
				},
			},
			expected: map[string]interface{}{
				"firewall_vpc_zone_id":        "zone-a",
				"firewall_vpc_cidr_block":     nil,
				"firewall_vswitch_cidr_block": nil,
				"firewall_vswitch_zone_id":    nil,
			},
		},
		{
			name: "identical ENI vSwitches use their common value",
			object: map[string]interface{}{
				"FirewallVpc": map[string]interface{}{
					"ZoneId": "zone-a",
				},
				"LocalVpc": map[string]interface{}{
					"EniList": eniList(
						map[string]interface{}{"EniVSwitchId": "vsw-eni"},
						map[string]interface{}{"EniVSwitchId": "vsw-eni"},
					),
				},
			},
			expected: map[string]interface{}{
				"vswitch_id":                  "vsw-eni",
				"firewall_vpc_zone_id":        "zone-a",
				"firewall_vpc_cidr_block":     nil,
				"firewall_vswitch_cidr_block": nil,
				"firewall_vswitch_zone_id":    nil,
			},
		},
		{
			name: "missing FirewallVpc preserves the available ENI vSwitch",
			object: map[string]interface{}{
				"LocalVpc": map[string]interface{}{
					"EniList": eniList(map[string]interface{}{"EniVSwitchId": "vsw-eni"}),
				},
			},
			expected: map[string]interface{}{"vswitch_id": "vsw-eni"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := cloudFirewallVpcFirewallCenFirewallVpcArgs(tt.object)
			if !reflect.DeepEqual(actual, tt.expected) {
				t.Fatalf("unexpected firewall VPC arguments:\nactual:   %#v\nexpected: %#v", actual, tt.expected)
			}
		})
	}
}

func TestUnitCloudFirewallVpcFirewallCenApplyFirewallVpcArgs(t *testing.T) {
	configured := map[string]interface{}{
		"vswitch_id":                   "vsw-old",
		"firewall_vpc_zone_id":         "zone-old-a",
		"firewall_vpc_standby_zone_id": "zone-old-b",
		"firewall_vpc_cidr_block":      "10.0.0.0/16",
		"firewall_vswitch_cidr_block":  "10.0.1.0/24",
		"firewall_vswitch_zone_id":     "zone-old-a",
	}
	d := schema.TestResourceDataRaw(t, ResourceCloudFirewallVpcFirewallCen().Schema, configured)
	args := map[string]interface{}{
		"vswitch_id":                   "vsw-new",
		"firewall_vpc_zone_id":         "zone-new-a",
		"firewall_vpc_standby_zone_id": "zone-new-b",
		"firewall_vpc_cidr_block":      "10.1.0.0/16",
		"firewall_vswitch_cidr_block":  "10.1.1.0/24",
		"firewall_vswitch_zone_id":     "zone-new-a",
	}

	applyCloudFirewallVpcFirewallCenFirewallVpcArgs(d, args)

	if actual := d.Get("vswitch_id"); actual != "vsw-new" {
		t.Fatalf("authoritative ENI vSwitch was not refreshed: got %#v", actual)
	}
	for key, expected := range configured {
		if key == "vswitch_id" {
			continue
		}
		if actual := d.Get(key); actual != expected {
			t.Fatalf("configured shared value %s changed: got %#v, want %#v", key, actual, expected)
		}
	}
}

func TestUnitCloudFirewallVpcFirewallCenCreateSyncRetryCodes(t *testing.T) {
	expected := []string{
		"ResourceNotFound.Cen",
		"ErrorCenNotFound",
		"InvalidParameter.VpcNotAttachedToCen",
		"ErrorVpcNotAttachedToCen",
	}
	if !reflect.DeepEqual(cloudFirewallVpcFirewallCenCreateSyncRetryCodes, expected) {
		t.Fatalf("unexpected Create sync retry codes: got %#v, want %#v", cloudFirewallVpcFirewallCenCreateSyncRetryCodes, expected)
	}
}
