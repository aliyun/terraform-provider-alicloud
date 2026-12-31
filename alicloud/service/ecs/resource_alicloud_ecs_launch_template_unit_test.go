package ecs

import (
	"bytes"
	"context"
	"log"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// launchTemplateUnitCollection builds a one-element block value matching the
// schema type of key, filling unspecified fields with typed nulls.
func launchTemplateUnitCollection(r *schema.Resource, key string, values map[string]cty.Value) cty.Value {
	collectionType := r.CoreConfigSchema().ImpliedType().AttributeType(key)
	elemType := collectionType.ElementType()
	attrs := make(map[string]cty.Value, len(elemType.AttributeTypes()))
	for name, attrType := range elemType.AttributeTypes() {
		attrs[name] = cty.NullVal(attrType)
	}
	for name, value := range values {
		attrs[name] = value
	}
	element := cty.ObjectVal(attrs)
	if collectionType.IsSetType() {
		return cty.SetVal([]cty.Value{element})
	}
	return cty.ListVal([]cty.Value{element})
}

// launchTemplateUnitRawConfig builds a complete object value for the resource
// schema type so Diff sees the same shape Terraform sends for RawConfig.
func launchTemplateUnitRawConfig(r *schema.Resource, overrides map[string]cty.Value) cty.Value {
	implied := r.CoreConfigSchema().ImpliedType()
	attrs := make(map[string]cty.Value, len(implied.AttributeTypes()))
	for name, attrType := range implied.AttributeTypes() {
		attrs[name] = cty.NullVal(attrType)
	}
	for name, value := range overrides {
		attrs[name] = value
	}
	return cty.ObjectVal(attrs)
}

func launchTemplatePrimaryUnitConfig(r *schema.Resource, network map[string]cty.Value, overrides map[string]cty.Value) map[string]cty.Value {
	values := map[string]cty.Value{
		"launch_template_name": cty.StringVal("lt"),
		"description":          cty.StringVal("desc"),
		"network_type":         cty.StringVal("vpc"),
	}
	if network != nil {
		values["network_interfaces"] = launchTemplateUnitCollection(r, "network_interfaces", network)
	}
	for key, value := range overrides {
		values[key] = value
	}
	return values
}

func TestUnitAliCloudEcsLaunchTemplatePrimaryNetworkInterfaceValidation(t *testing.T) {
	r := resourceAliCloudEcsLaunchTemplate()
	validPrimary := map[string]cty.Value{
		"instance_type":     cty.StringVal("Primary"),
		"security_group_id": cty.StringVal("sg-eni"),
		"vswitch_id":        cty.StringVal("vsw-eni"),
	}
	cases := []struct {
		name    string
		network map[string]cty.Value
		top     map[string]cty.Value
		wantErr string
	}{
		{
			name:    "Primary requires ENI vswitch",
			network: map[string]cty.Value{"instance_type": cty.StringVal("Primary")},
			wantErr: "network_interfaces.0.vswitch_id must be set",
		},
		{
			name: "Primary requires ENI security group",
			network: map[string]cty.Value{
				"instance_type": cty.StringVal("Primary"),
				"vswitch_id":    cty.StringVal("vsw-eni"),
			},
			wantErr: "network_interfaces.0.security_group_id must be set",
		},
		{
			name: "Primary rejects empty ENI security group",
			network: map[string]cty.Value{
				"instance_type":     cty.StringVal("Primary"),
				"security_group_id": cty.StringVal(""),
				"vswitch_id":        cty.StringVal("vsw-eni"),
			},
			wantErr: "network_interfaces.0.security_group_id must not be empty",
		},
		{
			name:    "valid Primary companions are accepted",
			network: validPrimary,
		},
		{
			name:    "Primary conflicts with top-level vswitch",
			network: validPrimary,
			top:     map[string]cty.Value{"vswitch_id": cty.StringVal("vsw-top")},
			wantErr: `conflicts with top-level "vswitch_id"`,
		},
		{
			name:    "Primary conflicts with top-level security group",
			network: validPrimary,
			top:     map[string]cty.Value{"security_group_id": cty.StringVal("sg-top")},
			wantErr: `conflicts with top-level "security_group_id"`,
		},
		{
			name:    "Primary conflicts with whitespace top-level security group",
			network: validPrimary,
			top:     map[string]cty.Value{"security_group_id": cty.StringVal(" ")},
			wantErr: `conflicts with top-level "security_group_id"`,
		},
		{
			name:    "Primary conflicts with whitespace top-level vswitch",
			network: validPrimary,
			top:     map[string]cty.Value{"vswitch_id": cty.StringVal(" ")},
			wantErr: `conflicts with top-level "vswitch_id"`,
		},
		{
			name:    "Primary conflicts with top-level security groups",
			network: validPrimary,
			top:     map[string]cty.Value{"security_group_ids": cty.ListVal([]cty.Value{cty.StringVal("sg-top")})},
			wantErr: `conflicts with top-level "security_group_ids"`,
		},
		{
			name: "Primary IP conflicts with top-level private IP",
			network: map[string]cty.Value{
				"instance_type":     cty.StringVal("Primary"),
				"security_group_id": cty.StringVal("sg-eni"),
				"vswitch_id":        cty.StringVal("vsw-eni"),
				"primary_ip":        cty.StringVal("172.16.1.5"),
			},
			top:     map[string]cty.Value{"private_ip_address": cty.StringVal("172.16.1.6")},
			wantErr: `network_interfaces.0.primary_ip conflicts with top-level "private_ip_address"`,
		},
		{
			name: "Primary IP conflicts with whitespace top-level private IP",
			network: map[string]cty.Value{
				"instance_type":     cty.StringVal("Primary"),
				"security_group_id": cty.StringVal("sg-eni"),
				"vswitch_id":        cty.StringVal("vsw-eni"),
				"primary_ip":        cty.StringVal("172.16.1.5"),
			},
			top:     map[string]cty.Value{"private_ip_address": cty.StringVal(" ")},
			wantErr: `network_interfaces.0.primary_ip conflicts with top-level "private_ip_address"`,
		},
		{
			name: "Secondary does not inherit Primary constraints",
			network: map[string]cty.Value{
				"instance_type": cty.StringVal("Secondary"),
				"primary_ip":    cty.StringVal("172.16.1.5"),
			},
			top: map[string]cty.Value{
				"private_ip_address": cty.StringVal("172.16.1.6"),
				"security_group_id":  cty.StringVal("sg-top"),
				"vswitch_id":         cty.StringVal("vsw-top"),
			},
		},
		{
			name:    "unknown instance type defers validation",
			network: map[string]cty.Value{"instance_type": cty.UnknownVal(cty.String)},
		},
		{
			name: "unknown Primary companions defer validation",
			network: map[string]cty.Value{
				"instance_type":     cty.StringVal("Primary"),
				"security_group_id": cty.UnknownVal(cty.String),
				"vswitch_id":        cty.UnknownVal(cty.String),
			},
		},
		{
			name:    "unknown top-level conflict defers validation",
			network: validPrimary,
			top:     map[string]cty.Value{"security_group_ids": cty.UnknownVal(r.CoreConfigSchema().ImpliedType().AttributeType("security_group_ids"))},
		},
		{
			name: "unknown Primary IP defers private IP conflict validation",
			network: map[string]cty.Value{
				"instance_type":     cty.StringVal("Primary"),
				"security_group_id": cty.StringVal("sg-eni"),
				"vswitch_id":        cty.StringVal("vsw-eni"),
				"primary_ip":        cty.UnknownVal(cty.String),
			},
			top: map[string]cty.Value{"private_ip_address": cty.StringVal("172.16.1.6")},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := launchTemplateUnitRawConfig(r, launchTemplatePrimaryUnitConfig(r, tc.network, tc.top))
			planState := &terraform.InstanceState{RawConfig: raw}
			_, err := r.Diff(context.Background(), planState, terraform.NewResourceConfigShimmed(raw, r.CoreConfigSchema()), nil)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected plan-time rejection: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("plan-time rejection = %v, want substring %q", err, tc.wantErr)
			}
		})
	}
	if err := validateLaunchTemplatePrimaryNetworkInterface(cty.NilVal); err != nil {
		t.Fatalf("nil raw config: %v", err)
	}
	if err := validateLaunchTemplatePrimaryNetworkInterface(cty.NullVal(r.CoreConfigSchema().ImpliedType())); err != nil {
		t.Fatalf("null raw config: %v", err)
	}
}

func TestUnitAliCloudEcsLaunchTemplatePrimaryNetworkInterfaceApplyGuards(t *testing.T) {
	r := resourceAliCloudEcsLaunchTemplate()
	valid := launchTemplatePrimaryUnitConfig(r, map[string]cty.Value{
		"instance_type":     cty.StringVal("Primary"),
		"security_group_id": cty.StringVal("sg-eni"),
		"vswitch_id":        cty.StringVal("vsw-eni"),
	}, nil)
	invalidRaw := launchTemplateUnitRawConfig(r, launchTemplatePrimaryUnitConfig(r, map[string]cty.Value{
		"instance_type": cty.StringVal("Primary"),
	}, nil))
	unknownRaw := launchTemplateUnitRawConfig(r, launchTemplatePrimaryUnitConfig(r, map[string]cty.Value{
		"instance_type": cty.UnknownVal(cty.String),
	}, nil))
	validRaw := launchTemplateUnitRawConfig(r, valid)

	planState := &terraform.InstanceState{RawConfig: validRaw}
	createDiff, err := r.Diff(context.Background(), planState, terraform.NewResourceConfigShimmed(validRaw, r.CoreConfigSchema()), nil)
	if err != nil || createDiff == nil {
		t.Fatalf("valid create diff = %#v, err = %v", createDiff, err)
	}
	createDiff.RawConfig = unknownRaw
	createDiff.RawPlan = invalidRaw
	_, createDiags := r.Apply(context.Background(), nil, createDiff, nil)
	if !createDiags.HasError() {
		t.Fatal("resolved invalid Create config must be rejected before a client or API request is used")
	}
	createMessage := ""
	for _, diagnostic := range createDiags {
		createMessage += diagnostic.Summary + diagnostic.Detail
	}
	if !strings.Contains(createMessage, "network_interfaces.0.vswitch_id must be set") {
		t.Fatalf("Create rejection = %v, want the Primary companion error", createDiags)
	}

	stateValues := valid
	stateValues["id"] = cty.StringVal("lt-test")
	stateValue := launchTemplateUnitRawConfig(r, stateValues)
	state, err := r.ShimInstanceStateFromValue(stateValue)
	if err != nil {
		t.Fatalf("shim state: %v", err)
	}
	state.RawConfig = validRaw
	updated := launchTemplatePrimaryUnitConfig(r, map[string]cty.Value{
		"instance_type":     cty.StringVal("Primary"),
		"security_group_id": cty.StringVal("sg-eni"),
		"vswitch_id":        cty.StringVal("vsw-eni"),
	}, map[string]cty.Value{"description": cty.StringVal("updated")})
	updateRaw := launchTemplateUnitRawConfig(r, updated)
	updateDiff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigShimmed(updateRaw, r.CoreConfigSchema()), nil)
	if err != nil || updateDiff == nil {
		t.Fatalf("valid update diff = %#v, err = %v", updateDiff, err)
	}
	updateDiff.RawConfig = unknownRaw
	updateDiff.RawPlan = invalidRaw
	_, updateDiags := r.Apply(context.Background(), state, updateDiff, nil)
	if !updateDiags.HasError() {
		t.Fatal("resolved invalid Update config must be rejected before tag, version or other API writes")
	}
	updateMessage := ""
	for _, diagnostic := range updateDiags {
		updateMessage += diagnostic.Summary + diagnostic.Detail
	}
	if !strings.Contains(updateMessage, "network_interfaces.0.vswitch_id must be set") {
		t.Fatalf("Update rejection = %v, want the Primary companion error", updateDiags)
	}

	whitespaceConflictRaw := launchTemplateUnitRawConfig(r, launchTemplatePrimaryUnitConfig(r, map[string]cty.Value{
		"instance_type":     cty.StringVal("Primary"),
		"security_group_id": cty.StringVal("sg-eni"),
		"vswitch_id":        cty.StringVal("vsw-eni"),
	}, map[string]cty.Value{
		"description": cty.StringVal("updated"),
		"vswitch_id":  cty.StringVal(" "),
	}))
	updateDiff.RawConfig = unknownRaw
	updateDiff.RawPlan = whitespaceConflictRaw
	_, whitespaceDiags := r.Apply(context.Background(), state, updateDiff, nil)
	if !whitespaceDiags.HasError() {
		t.Fatal("Update must reject a whitespace top-level vswitch conflict before CreateLaunchTemplateVersion")
	}
	whitespaceMessage := ""
	for _, diagnostic := range whitespaceDiags {
		whitespaceMessage += diagnostic.Summary + diagnostic.Detail
	}
	if !strings.Contains(whitespaceMessage, `conflicts with top-level "vswitch_id"`) {
		t.Fatalf("Update whitespace rejection = %v, want the vswitch conflict", whitespaceDiags)
	}
}

// TestUnitAliCloudEcsLaunchTemplateSecurityOptionsPlan verifies the plan
// semantics of enable_secure_boot: CreateLaunchTemplateVersion does not persist
// SecurityOptions.EnableSecureBoot, so changing it or updating a
// versioned field while it stays enabled must replace the template, while
// updates with Secure Boot disabled stay in place.
func TestUnitAliCloudEcsLaunchTemplateSecurityOptionsPlan(t *testing.T) {
	r := resourceAliCloudEcsLaunchTemplate()
	secureBootEnabled := map[string]cty.Value{
		"enable_secure_boot":  cty.BoolVal(true),
		"trusted_system_mode": cty.StringVal("vTPM"),
	}
	secureBootEnabledWithoutTrustedMode := map[string]cty.Value{
		"enable_secure_boot": cty.BoolVal(true),
	}
	secureBootDisabled := map[string]cty.Value{
		"enable_secure_boot":  cty.BoolVal(false),
		"trusted_system_mode": cty.StringVal("vTPM"),
	}
	config := func(description cty.Value, securityOptions map[string]cty.Value, extra map[string]cty.Value) map[string]cty.Value {
		values := map[string]cty.Value{
			"launch_template_name": cty.StringVal("lt"),
			"description":          description,
			"image_id":             cty.StringVal("m-image"),
			"network_type":         cty.StringVal("vpc"),
			"spot_duration":        cty.StringVal("1"),
			"image_options":        launchTemplateUnitCollection(r, "image_options", map[string]cty.Value{"login_as_non_root": cty.BoolVal(false)}),
		}
		if securityOptions != nil {
			values["security_options"] = launchTemplateUnitCollection(r, "security_options", securityOptions)
		}
		for k, v := range extra {
			values[k] = v
		}
		return values
	}
	cases := []struct {
		name        string
		state       map[string]cty.Value
		config      map[string]cty.Value
		wantDiff    bool
		requiresNew bool
		wantErr     string
	}{
		{
			name:   "unchanged secure options do not replace",
			state:  config(cty.StringVal("desc"), secureBootEnabled, nil),
			config: config(cty.StringVal("desc"), secureBootEnabled, nil),
		},
		{
			name:        "versioned update with secure boot enabled replaces",
			state:       config(cty.StringVal("desc"), secureBootEnabled, nil),
			config:      config(cty.StringVal("desc-updated"), secureBootEnabled, nil),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name:        "trusted system mode change with secure boot enabled replaces",
			state:       config(cty.StringVal("desc"), secureBootEnabled, nil),
			config:      config(cty.StringVal("desc"), secureBootEnabledWithoutTrustedMode, nil),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name:        "disabling secure boot replaces",
			state:       config(cty.StringVal("desc"), secureBootEnabled, nil),
			config:      config(cty.StringVal("desc"), secureBootDisabled, nil),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name:        "enabling secure boot replaces",
			state:       config(cty.StringVal("desc"), secureBootDisabled, nil),
			config:      config(cty.StringVal("desc"), secureBootEnabled, nil),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name:        "removing security options with secure boot enabled replaces",
			state:       config(cty.StringVal("desc"), secureBootEnabled, nil),
			config:      config(cty.StringVal("desc"), nil, nil),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name:        "versioned update with secure boot disabled stays in place",
			state:       config(cty.StringVal("desc"), secureBootDisabled, nil),
			config:      config(cty.StringVal("desc-updated"), secureBootDisabled, nil),
			wantDiff:    true,
			requiresNew: false,
		},
		{
			name:        "removing security options with secure boot disabled stays in place",
			state:       config(cty.StringVal("desc"), secureBootDisabled, nil),
			config:      config(cty.StringVal("desc"), nil, nil),
			wantDiff:    true,
			requiresNew: false,
		},
		{
			name: "network_interfaces child change with secure boot enabled replaces",
			state: config(cty.StringVal("desc"), secureBootEnabled, map[string]cty.Value{
				"network_interfaces": launchTemplateUnitCollection(r, "network_interfaces", map[string]cty.Value{
					"name":                           cty.StringVal("eth0"),
					"instance_type":                  cty.StringVal("Primary"),
					"security_group_id":              cty.StringVal("sg-test"),
					"vswitch_id":                     cty.StringVal("vsw-test"),
					"network_interface_traffic_mode": cty.StringVal("Standard"),
				}),
			}),
			config: config(cty.StringVal("desc"), secureBootEnabled, map[string]cty.Value{
				"network_interfaces": launchTemplateUnitCollection(r, "network_interfaces", map[string]cty.Value{
					"name":                           cty.StringVal("eth0"),
					"instance_type":                  cty.StringVal("Secondary"),
					"network_interface_traffic_mode": cty.StringVal("HighPerformance"),
				}),
			}),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name: "network_interfaces child change with secure boot disabled stays in place",
			state: config(cty.StringVal("desc"), secureBootDisabled, map[string]cty.Value{
				"network_interfaces": launchTemplateUnitCollection(r, "network_interfaces", map[string]cty.Value{
					"name":                           cty.StringVal("eth0"),
					"instance_type":                  cty.StringVal("Primary"),
					"security_group_id":              cty.StringVal("sg-test"),
					"vswitch_id":                     cty.StringVal("vsw-test"),
					"network_interface_traffic_mode": cty.StringVal("Standard"),
				}),
			}),
			config: config(cty.StringVal("desc"), secureBootDisabled, map[string]cty.Value{
				"network_interfaces": launchTemplateUnitCollection(r, "network_interfaces", map[string]cty.Value{
					"name":                           cty.StringVal("eth0"),
					"instance_type":                  cty.StringVal("Secondary"),
					"network_interface_traffic_mode": cty.StringVal("HighPerformance"),
				}),
			}),
			wantDiff:    true,
			requiresNew: false,
		},
		{
			name: "data_disks child change with secure boot enabled replaces",
			state: config(cty.StringVal("desc"), secureBootEnabled, map[string]cty.Value{
				"data_disks": launchTemplateUnitCollection(r, "data_disks", map[string]cty.Value{
					"name":     cty.StringVal("disk1"),
					"category": cty.StringVal("cloud_efficiency"),
					"size":     cty.NumberIntVal(40),
				}),
			}),
			config: config(cty.StringVal("desc"), secureBootEnabled, map[string]cty.Value{
				"data_disks": launchTemplateUnitCollection(r, "data_disks", map[string]cty.Value{
					"name":     cty.StringVal("disk1"),
					"category": cty.StringVal("cloud_efficiency"),
					"size":     cty.NumberIntVal(50),
				}),
			}),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name: "system_disk child change with secure boot enabled replaces",
			state: config(cty.StringVal("desc"), secureBootEnabled, map[string]cty.Value{
				"system_disk": launchTemplateUnitCollection(r, "system_disk", map[string]cty.Value{
					"category": cty.StringVal("cloud_efficiency"),
					"size":     cty.NumberIntVal(40),
				}),
			}),
			config: config(cty.StringVal("desc"), secureBootEnabled, map[string]cty.Value{
				"system_disk": launchTemplateUnitCollection(r, "system_disk", map[string]cty.Value{
					"category": cty.StringVal("cloud_efficiency"),
					"size":     cty.NumberIntVal(50),
				}),
			}),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name: "image_options child change with secure boot enabled replaces",
			state: config(cty.StringVal("desc"), secureBootEnabled, map[string]cty.Value{
				"image_options": launchTemplateUnitCollection(r, "image_options", map[string]cty.Value{
					"login_as_non_root": cty.BoolVal(false),
				}),
			}),
			config: config(cty.StringVal("desc"), secureBootEnabled, map[string]cty.Value{
				"image_options": launchTemplateUnitCollection(r, "image_options", map[string]cty.Value{
					"login_as_non_root": cty.BoolVal(true),
				}),
			}),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name:        "unknown versioned value with existing old value replaces",
			state:       config(cty.StringVal("desc"), secureBootEnabled, nil),
			config:      config(cty.UnknownVal(cty.String), secureBootEnabled, nil),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name:    "unknown versioned value with empty old value is rejected",
			state:   config(cty.NullVal(cty.String), secureBootEnabled, nil),
			config:  config(cty.UnknownVal(cty.String), secureBootEnabled, nil),
			wantErr: `cannot plan "description"`,
		},
		{
			name:  "unknown nested block value is rejected",
			state: config(cty.StringVal("desc"), secureBootEnabled, nil),
			config: config(cty.StringVal("desc"), secureBootEnabled, map[string]cty.Value{
				"network_interfaces": launchTemplateUnitCollection(r, "network_interfaces", map[string]cty.Value{
					"name":       cty.StringVal("eth0"),
					"vswitch_id": cty.UnknownVal(cty.String),
				}),
			}),
			wantErr: `cannot plan "network_interfaces"`,
		},
		{
			name:  "unknown nested block value with secure boot disabled in config replaces",
			state: config(cty.StringVal("desc"), secureBootEnabled, nil),
			config: config(cty.StringVal("desc"), nil, map[string]cty.Value{
				"network_interfaces": launchTemplateUnitCollection(r, "network_interfaces", map[string]cty.Value{
					"name":       cty.StringVal("eth0"),
					"vswitch_id": cty.UnknownVal(cty.String),
				}),
			}),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name:  "unknown nested block value with enable_secure_boot false replaces",
			state: config(cty.StringVal("desc"), secureBootEnabled, nil),
			config: config(cty.StringVal("desc"), secureBootDisabled, map[string]cty.Value{
				"network_interfaces": launchTemplateUnitCollection(r, "network_interfaces", map[string]cty.Value{
					"name":       cty.StringVal("eth0"),
					"vswitch_id": cty.UnknownVal(cty.String),
				}),
			}),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name:  "unknown security_options block with secure boot enabled is rejected",
			state: config(cty.StringVal("desc"), secureBootEnabled, nil),
			config: config(cty.StringVal("desc"), nil, map[string]cty.Value{
				"security_options": cty.UnknownVal(r.CoreConfigSchema().ImpliedType().AttributeType("security_options")),
			}),
			wantErr: `cannot plan "security_options" because its new value is not known yet`,
		},
		{
			name:  "unknown security_options block with known versioned change replaces",
			state: config(cty.StringVal("desc"), secureBootEnabled, nil),
			config: config(cty.StringVal("desc-updated"), nil, map[string]cty.Value{
				"security_options": cty.UnknownVal(r.CoreConfigSchema().ImpliedType().AttributeType("security_options")),
			}),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name:  "unknown enable_secure_boot with known versioned change replaces",
			state: config(cty.StringVal("desc"), secureBootEnabled, nil),
			config: config(cty.StringVal("desc-updated"), nil, map[string]cty.Value{
				"security_options": launchTemplateUnitCollection(r, "security_options", map[string]cty.Value{
					"enable_secure_boot":  cty.UnknownVal(cty.Bool),
					"trusted_system_mode": cty.StringVal("vTPM"),
				}),
			}),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name:  "unknown security_options block is rejected regardless of previous state",
			state: config(cty.StringVal("desc"), secureBootDisabled, nil),
			config: config(cty.StringVal("desc"), nil, map[string]cty.Value{
				"security_options": cty.UnknownVal(r.CoreConfigSchema().ImpliedType().AttributeType("security_options")),
			}),
			wantErr: `cannot plan "security_options" because its new value is not known yet`,
		},
		{
			name:  "unknown enable_secure_boot inside known security_options block is rejected",
			state: config(cty.StringVal("desc"), secureBootEnabled, nil),
			config: config(cty.StringVal("desc"), nil, map[string]cty.Value{
				"security_options": launchTemplateUnitCollection(r, "security_options", map[string]cty.Value{
					"enable_secure_boot":  cty.UnknownVal(cty.Bool),
					"trusted_system_mode": cty.StringVal("vTPM"),
				}),
			}),
			wantErr: `cannot plan "security_options" because its new value is not known yet`,
		},
		{
			name:  "unknown trusted_system_mode with secure boot unset stays in place",
			state: config(cty.StringVal("desc"), nil, nil),
			config: config(cty.StringVal("desc"), map[string]cty.Value{
				"trusted_system_mode": cty.UnknownVal(cty.String),
			}, nil),
			wantDiff:    true,
			requiresNew: false,
		},
		{
			name:  "unknown trusted_system_mode with secure boot false stays in place",
			state: config(cty.StringVal("desc"), secureBootDisabled, nil),
			config: config(cty.StringVal("desc"), map[string]cty.Value{
				"enable_secure_boot":  cty.BoolVal(false),
				"trusted_system_mode": cty.UnknownVal(cty.String),
			}, nil),
			wantDiff:    true,
			requiresNew: false,
		},
		{
			name:  "unknown security_options with other ForceNew change replaces",
			state: config(cty.StringVal("desc"), secureBootDisabled, nil),
			config: config(cty.StringVal("desc"), nil, map[string]cty.Value{
				"launch_template_name": cty.UnknownVal(cty.String),
				"security_options": launchTemplateUnitCollection(r, "security_options", map[string]cty.Value{
					"enable_secure_boot":  cty.UnknownVal(cty.Bool),
					"trusted_system_mode": cty.UnknownVal(cty.String),
				}),
			}),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name:  "unknown security_options block with other ForceNew change replaces",
			state: config(cty.StringVal("desc"), secureBootEnabled, nil),
			config: config(cty.StringVal("desc"), nil, map[string]cty.Value{
				"launch_template_name": cty.StringVal("lt-new"),
				"security_options":     cty.UnknownVal(r.CoreConfigSchema().ImpliedType().AttributeType("security_options")),
			}),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name:  "unknown trusted_system_mode while enabling secure boot replaces",
			state: config(cty.StringVal("desc"), secureBootDisabled, nil),
			config: config(cty.StringVal("desc"), map[string]cty.Value{
				"enable_secure_boot":  cty.BoolVal(true),
				"trusted_system_mode": cty.UnknownVal(cty.String),
			}, nil),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name: "unknown security_options with unknown zero-value ForceNew attribute replaces",
			state: config(cty.StringVal("desc"), secureBootDisabled, map[string]cty.Value{
				"auto_renew": cty.BoolVal(false),
			}),
			config: config(cty.StringVal("desc"), nil, map[string]cty.Value{
				"auto_renew": cty.UnknownVal(cty.Bool),
				"security_options": launchTemplateUnitCollection(r, "security_options", map[string]cty.Value{
					"enable_secure_boot": cty.UnknownVal(cty.Bool),
				}),
			}),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name:  "unknown trusted_system_mode while secure boot stays true is rejected",
			state: config(cty.StringVal("desc"), secureBootEnabled, nil),
			config: config(cty.StringVal("desc"), map[string]cty.Value{
				"enable_secure_boot":  cty.BoolVal(true),
				"trusted_system_mode": cty.UnknownVal(cty.String),
			}, nil),
			wantErr: `cannot plan "security_options" because its new value is not known yet`,
		},
		{
			name:  "unknown nested versioned block with known versioned change replaces",
			state: config(cty.StringVal("desc"), secureBootEnabled, nil),
			config: config(cty.StringVal("desc-updated"), secureBootEnabled, map[string]cty.Value{
				"network_interfaces": launchTemplateUnitCollection(r, "network_interfaces", map[string]cty.Value{
					"name":       cty.StringVal("eth0"),
					"vswitch_id": cty.UnknownVal(cty.String),
				}),
			}),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name:  "unknown trusted_system_mode with known versioned change while secure boot stays true replaces",
			state: config(cty.StringVal("desc"), secureBootEnabled, nil),
			config: config(cty.StringVal("desc"), map[string]cty.Value{
				"enable_secure_boot":  cty.BoolVal(true),
				"trusted_system_mode": cty.UnknownVal(cty.String),
			}, map[string]cty.Value{
				"data_disks": launchTemplateUnitCollection(r, "data_disks", map[string]cty.Value{
					"category": cty.StringVal("cloud_efficiency"),
					"size":     cty.NumberIntVal(40),
				}),
			}),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name: "unknown nested versioned block with other ForceNew change replaces",
			state: config(cty.StringVal("desc"), secureBootEnabled, map[string]cty.Value{
				"auto_renew": cty.BoolVal(false),
			}),
			config: config(cty.StringVal("desc"), secureBootEnabled, map[string]cty.Value{
				"auto_renew": cty.BoolVal(true),
				"network_interfaces": launchTemplateUnitCollection(r, "network_interfaces", map[string]cty.Value{
					"name":          cty.StringVal("eth0"),
					"instance_type": cty.StringVal("Secondary"),
					"vswitch_id":    cty.UnknownVal(cty.String),
				}),
			}),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name:        "explicit false security options added stays in place",
			state:       config(cty.StringVal("desc"), nil, nil),
			config:      config(cty.StringVal("desc"), secureBootDisabled, nil),
			wantDiff:    true,
			requiresNew: false,
		},
		{
			name:  "unknown nonnested and nested values share replacement",
			state: config(cty.StringVal("desc"), secureBootEnabled, nil),
			config: config(cty.UnknownVal(cty.String), secureBootEnabled, map[string]cty.Value{
				"network_interfaces": launchTemplateUnitCollection(r, "network_interfaces", map[string]cty.Value{
					"name":          cty.StringVal("eth0"),
					"instance_type": cty.StringVal("Secondary"),
					"vswitch_id":    cty.UnknownVal(cty.String),
				}),
			}),
			wantDiff:    true,
			requiresNew: true,
		},
		{
			name:  "unknown nonnested and security options share replacement",
			state: config(cty.StringVal("desc"), secureBootEnabled, nil),
			config: config(cty.UnknownVal(cty.String), map[string]cty.Value{
				"enable_secure_boot":  cty.BoolVal(true),
				"trusted_system_mode": cty.UnknownVal(cty.String),
			}, nil),
			wantDiff:    true,
			requiresNew: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			configVal := launchTemplateUnitRawConfig(r, tc.config)
			stateOverrides := make(map[string]cty.Value, len(tc.state)+1)
			for k, v := range tc.state {
				stateOverrides[k] = v
			}
			stateOverrides["id"] = cty.StringVal("lt-test")
			stateVal := launchTemplateUnitRawConfig(r, stateOverrides)
			state, err := r.ShimInstanceStateFromValue(stateVal)
			if err != nil {
				t.Fatalf("shim state: %v", err)
			}
			state.RawConfig = configVal
			config := terraform.NewResourceConfigShimmed(configVal, r.CoreConfigSchema())
			diff, err := r.Diff(context.Background(), state, config, nil)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("want error containing %q, got diff %#v", tc.wantErr, diff)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want substring %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("diff error: %v", err)
			}
			if !tc.wantDiff {
				// The synthetic state omits Optional+Computed API values, so the diff may
				// carry computed placeholders; no replacement and no real value change may appear.
				if diff != nil {
					if diff.RequiresNew() {
						t.Fatalf("want no replacement, got %#v", diff.Attributes)
					}
					for key, attr := range diff.Attributes {
						if attr == nil {
							continue
						}
						if attr.Old != attr.New || attr.NewRemoved {
							t.Fatalf("unexpected change for %s: old=%q new=%q removed=%v", key, attr.Old, attr.New, attr.NewRemoved)
						}
					}
				}
				return
			}
			if diff == nil || diff.Empty() {
				t.Fatalf("want a non-empty diff")
			}
			if diff.RequiresNew() != tc.requiresNew {
				t.Errorf("RequiresNew = %v, want %v: %#v", diff.RequiresNew(), tc.requiresNew, diff.Attributes)
			}
		})
	}
}

func TestUnitAliCloudEcsLaunchTemplateSecureBootState(t *testing.T) {
	cases := []struct {
		name               string
		configured         bool
		latestVersion      int
		wantEffectiveState bool
	}{
		{name: "initial version keeps configured true", configured: true, latestVersion: 1, wantEffectiveState: true},
		{name: "later version reports false", configured: true, latestVersion: 2, wantEffectiveState: false},
		{name: "configured false stays false", configured: false, latestVersion: 1, wantEffectiveState: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := launchTemplateSecureBootState(tc.configured, tc.latestVersion); got != tc.wantEffectiveState {
				t.Errorf("launchTemplateSecureBootState(%v, %d) = %v, want %v", tc.configured, tc.latestVersion, got, tc.wantEffectiveState)
			}
		})
	}
}

func TestUnitAliCloudEcsLaunchTemplateSecurityOptionsState(t *testing.T) {
	cases := []struct {
		name          string
		remote        map[string]interface{}
		configured    map[string]interface{}
		latestVersion int
		wantBlock     map[string]interface{}
		wantSet       bool
		wantClear     bool
	}{
		{
			name:       "unconfigured block is not synthesized from remote echo",
			remote:     map[string]interface{}{"TrustedSystemMode": "vTPM"},
			configured: nil,
		},
		{
			name:       "import restores readable trusted system mode without prior state",
			remote:     map[string]interface{}{"TrustedSystemMode": "vTPM"},
			configured: map[string]interface{}{},
			wantBlock:  map[string]interface{}{"trusted_system_mode": "vTPM"},
			wantSet:    true,
		},
		{
			name:       "configured trusted system mode is read back",
			remote:     map[string]interface{}{"TrustedSystemMode": "vTPM"},
			configured: map[string]interface{}{"trusted_system_mode": "vTPM"},
			wantBlock:  map[string]interface{}{"trusted_system_mode": "vTPM"},
			wantSet:    true,
		},
		{
			name:          "configured secure boot is retained on the initial version",
			configured:    map[string]interface{}{"enable_secure_boot": true},
			latestVersion: 1,
			wantBlock:     map[string]interface{}{"enable_secure_boot": true},
			wantSet:       true,
		},
		{
			name:          "configured secure boot reports false after a later version",
			configured:    map[string]interface{}{"enable_secure_boot": true},
			latestVersion: 2,
			wantBlock:     map[string]interface{}{"enable_secure_boot": false},
			wantSet:       true,
		},
		{
			name:       "missing remote security options clears configured trusted system mode",
			configured: map[string]interface{}{"trusted_system_mode": "vTPM"},
			wantClear:  true,
		},
		{
			name:       "configured disabled secure boot without remote values keeps state",
			configured: map[string]interface{}{"enable_secure_boot": false},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			block, set, clear := launchTemplateSecurityOptionsState(tc.remote, tc.configured, tc.latestVersion)
			if set != tc.wantSet || clear != tc.wantClear {
				t.Fatalf("set/clear = %v/%v, want %v/%v", set, clear, tc.wantSet, tc.wantClear)
			}
			if !reflect.DeepEqual(block, tc.wantBlock) {
				t.Errorf("block = %#v, want %#v", block, tc.wantBlock)
			}
		})
	}
}

func TestUnitAliCloudEcsLaunchTemplateNetworkInterfaceState(t *testing.T) {
	described := map[string]interface{}{
		"Description":                 "hello1",
		"NetworkInterfaceName":        "eth0",
		"PrimaryIpAddress":            "172.16.1.5",
		"SecurityGroupId":             "sg-1",
		"VSwitchId":                   "vsw-1",
		"DeleteOnRelease":             true,
		"InstanceType":                "Primary",
		"NetworkInterfaceTrafficMode": "Standard",
	}
	t.Run("out-of-band values are not injected without prior state", func(t *testing.T) {
		state := launchTemplateNetworkInterfaceState(described, nil, false)
		if state["name"] != "eth0" || state["description"] != "hello1" {
			t.Fatalf("base fields = %#v", state)
		}
		if _, ok := state["instance_type"]; ok {
			t.Errorf("instance_type must not be injected from remote read-back: %#v", state)
		}
		if _, ok := state["network_interface_traffic_mode"]; ok {
			t.Errorf("network_interface_traffic_mode must not be injected from remote read-back: %#v", state)
		}
	})
	t.Run("configured values are read back", func(t *testing.T) {
		prior := map[string]interface{}{
			"instance_type":                  "Secondary",
			"network_interface_traffic_mode": "HighPerformance",
		}
		state := launchTemplateNetworkInterfaceState(described, prior, false)
		if state["instance_type"] != "Primary" {
			t.Errorf("instance_type = %v, want Primary", state["instance_type"])
		}
		if state["network_interface_traffic_mode"] != "Standard" {
			t.Errorf("network_interface_traffic_mode = %v, want Standard", state["network_interface_traffic_mode"])
		}
	})
	t.Run("only the configured field is read back", func(t *testing.T) {
		prior := map[string]interface{}{
			"instance_type":                  "Primary",
			"network_interface_traffic_mode": "",
		}
		state := launchTemplateNetworkInterfaceState(described, prior, false)
		if state["instance_type"] != "Primary" {
			t.Errorf("instance_type = %v, want Primary", state["instance_type"])
		}
		if _, ok := state["network_interface_traffic_mode"]; ok {
			t.Errorf("network_interface_traffic_mode must not be injected when unconfigured: %#v", state)
		}
	})
	t.Run("import restores public fields without prior state", func(t *testing.T) {
		state := launchTemplateNetworkInterfaceState(described, nil, true)
		if state["instance_type"] != "Primary" {
			t.Errorf("instance_type = %v, want Primary", state["instance_type"])
		}
		if state["network_interface_traffic_mode"] != "Standard" {
			t.Errorf("network_interface_traffic_mode = %v, want Standard", state["network_interface_traffic_mode"])
		}
	})
}

func TestUnitAliCloudEcsLaunchTemplateWireEvidence(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	previousOutput := log.Writer()
	defer log.SetOutput(previousOutput)

	t.Run("request uses flattened field names and values", func(t *testing.T) {
		var output bytes.Buffer
		log.SetOutput(&output)
		logLaunchTemplateWireRequest("CreateLaunchTemplate", map[string]interface{}{
			"NetworkInterface": []interface{}{
				map[string]interface{}{
					"InstanceType":                "Primary",
					"NetworkInterfaceTrafficMode": "Standard",
				},
			},
			"SecurityOptions": map[string]interface{}{
				"EnableSecureBoot":  true,
				"TrustedSystemMode": "vTPM",
			},
		})
		for _, expected := range []string{
			"LaunchTemplate wire request action=CreateLaunchTemplate",
			`"NetworkInterface.1.InstanceType":"Primary"`,
			`"NetworkInterface.1.NetworkInterfaceTrafficMode":"Standard"`,
			`"SecurityOptions.EnableSecureBoot":"true"`,
			`"SecurityOptions.TrustedSystemMode":"vTPM"`,
		} {
			if !strings.Contains(output.String(), expected) {
				t.Errorf("request evidence does not contain %q: %s", expected, output.String())
			}
		}
	})
	t.Run("describe returns all public field names and values", func(t *testing.T) {
		var output bytes.Buffer
		log.SetOutput(&output)
		logLaunchTemplateDescribeResponse(map[string]interface{}{
			"LaunchTemplateData": map[string]interface{}{
				"NetworkInterfaces": map[string]interface{}{
					"NetworkInterface": []interface{}{
						map[string]interface{}{
							"InstanceType":                "Primary",
							"NetworkInterfaceTrafficMode": "Standard",
						},
					},
				},
				"SecurityOptions": map[string]interface{}{
					"TrustedSystemMode": "vTPM",
				},
			},
		})
		for _, expected := range []string{
			"LaunchTemplate Describe response fields=",
			`"NetworkInterface.1.InstanceType":"Primary"`,
			`"NetworkInterface.1.NetworkInterfaceTrafficMode":"Standard"`,
			`"SecurityOptions.TrustedSystemMode":"vTPM"`,
		} {
			if !strings.Contains(output.String(), expected) {
				t.Errorf("describe evidence does not contain %q: %s", expected, output.String())
			}
		}
	})
}
