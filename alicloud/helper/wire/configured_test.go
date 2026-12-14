package wire_test

import (
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper/wire"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnitConfigured(t *testing.T) {
	// An omitted argument is null in the configuration whatever the plan holds.
	if _, ok := wire.ConfiguredBool(types.BoolNull(), types.BoolValue(true)); ok {
		t.Fatal("null configuration must report not configured")
	}
	if _, ok := wire.ConfiguredBool(types.BoolUnknown(), types.BoolValue(true)); ok {
		t.Fatal("unknown configuration must report not configured")
	}

	// An Optional+Computed argument kept by the plan modifier is known in the
	// plan and null in the configuration: the planned value is what to send.
	if value, ok := wire.ConfiguredBool(types.BoolValue(false), types.BoolValue(true)); !ok || !value {
		t.Fatal("explicit false must report configured and return the planned value")
	}

	if value, ok := wire.ConfiguredString(types.StringNull(), types.StringValue("planned")); ok {
		t.Fatalf("null configuration must report not configured, got %q", value)
	}
	if value, ok := wire.ConfiguredString(types.StringValue("configured"), types.StringValue("planned")); !ok || value != "planned" {
		t.Fatalf("expected the planned value, got %q (configured %v)", value, ok)
	}

	if value, ok := wire.ConfiguredInt64(types.Int64Value(1), types.Int64Value(2)); !ok || value != 2 {
		t.Fatalf("expected the planned value 2, got %d (configured %v)", value, ok)
	}
	if _, ok := wire.ConfiguredInt64(types.Int64Null(), types.Int64Value(2)); ok {
		t.Fatal("null configuration must report not configured")
	}

	// The generic form keeps the attribute type, unknown included.
	kept, ok := wire.Configured(types.BoolValue(false), types.BoolUnknown())
	if !ok || !kept.IsUnknown() {
		t.Fatalf("generic Configured must return the planned attribute, got %v (configured %v)", kept, ok)
	}
}

func TestUnitPlanned(t *testing.T) {
	// Null and unknown both mean "do not send" for a plain Optional attribute.
	if _, ok := wire.PlannedString(types.StringNull()); ok {
		t.Fatal("null plan must report no value")
	}
	if _, ok := wire.PlannedString(types.StringUnknown()); ok {
		t.Fatal("unknown plan must report no value")
	}

	if value, ok := wire.PlannedString(types.StringValue("v")); !ok || value != "v" {
		t.Fatalf("expected the planned value, got %q (planned %v)", value, ok)
	}
	if value, ok := wire.PlannedBool(types.BoolValue(false)); !ok || value {
		t.Fatalf("an explicit false is a value to send, got %v (planned %v)", value, ok)
	}
	if value, ok := wire.PlannedInt64(types.Int64Value(0)); !ok || value != 0 {
		t.Fatalf("an explicit zero is a value to send, got %d (planned %v)", value, ok)
	}
	if _, ok := wire.PlannedInt64(types.Int64Unknown()); ok {
		t.Fatal("unknown plan must report no value")
	}

	kept, ok := wire.Planned(types.StringValue("v"))
	if !ok || kept.ValueString() != "v" {
		t.Fatalf("generic Planned must return the planned attribute, got %v (planned %v)", kept, ok)
	}
}
