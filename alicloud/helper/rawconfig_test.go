package helper

import (
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/stretchr/testify/assert"
)

func unitRawConfigFixture() cty.Value {
	blockType := cty.Object(map[string]cty.Type{"use_socks5_proxy": cty.Bool, "name": cty.String})
	return cty.ObjectVal(map[string]cty.Value{
		"top":   cty.StringVal("value"),
		"empty": cty.StringVal(""),
		"off":   cty.False,
		"unset": cty.NullVal(cty.Bool),
		"blocks": cty.ListVal([]cty.Value{
			cty.ObjectVal(map[string]cty.Value{
				"use_socks5_proxy": cty.True,
				"name":             cty.StringVal("b0"),
			}),
		}),
		"none": cty.ListValEmpty(blockType),
		"m": cty.MapVal(map[string]cty.Value{
			"m1": cty.ObjectVal(map[string]cty.Value{"enabled": cty.True}),
		}),
		"numeric": cty.MapVal(map[string]cty.Value{
			"42": cty.ObjectVal(map[string]cty.Value{"enabled": cty.False}),
		}),
		"setblock": cty.SetVal([]cty.Value{
			cty.ObjectVal(map[string]cty.Value{"value": cty.StringVal("s0")}),
		}),
		"tuple": cty.TupleVal([]cty.Value{cty.True, cty.StringVal("t1")}),
		"unknown": cty.UnknownVal(cty.Object(map[string]cty.Type{
			"a": cty.Bool,
		})),
	})
}

func TestUnitRawConfigAtTopLevelAndNested(t *testing.T) {
	config := unitRawConfigFixture()

	tests := []struct {
		name string
		addr string
		want bool
	}{
		{"top level string", "top", true},
		{"explicit empty string", "empty", true},
		{"explicit false", "off", true},
		{"null argument", "unset", false},
		{"missing argument", "missing", false},
		{"list attribute", "blocks", true},
		{"list element", "blocks.0", true},
		{"nested argument", "blocks.0.use_socks5_proxy", true},
		{"nested null argument", "blocks.0.missing", false},
		{"list index out of range", "blocks.1.use_socks5_proxy", false},
		{"empty list index", "none.0.use_socks5_proxy", false},
		{"non numeric list index", "blocks.x.use_socks5_proxy", false},
		{"map key", "m.m1.enabled", true},
		{"missing map key", "m.m9", false},
		{"numeric map key", "numeric.42.enabled", true},
		{"set element by position", "setblock.0.value", false},
		{"set attribute", "setblock", true},
		{"tuple element", "tuple.1", true},
		{"tuple index out of range", "tuple.2", false},
		{"unknown parent", "unknown.a", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, ok := RawConfigAt(config, tt.addr)
			assert.Equal(t, tt.want, ok, tt.addr)
			if tt.want {
				assert.True(t, value.IsKnown(), tt.addr)
				assert.False(t, value.IsNull(), tt.addr)
			}
		})
	}
}

func TestUnitRawConfigAtUnavailableRoot(t *testing.T) {
	nullRoot := cty.NullVal(cty.Object(map[string]cty.Type{"top": cty.String}))

	_, ok := RawConfigAt(nullRoot, "top")
	assert.False(t, ok, "null root")

	_, ok = RawConfigAt(cty.NilVal, "top")
	assert.False(t, ok, "NilVal root")
}

func TestUnitRawConfigEntries(t *testing.T) {
	blockType := cty.Object(map[string]cty.Type{"name": cty.String})
	config := cty.ObjectVal(map[string]cty.Value{
		"blocks": cty.ListVal([]cty.Value{
			cty.NullVal(blockType),
			cty.ObjectVal(map[string]cty.Value{"name": cty.StringVal("b0")}),
			cty.ObjectVal(map[string]cty.Value{"name": cty.StringVal("b1")}),
		}),
		"none": cty.ListValEmpty(blockType),
		"set": cty.SetVal([]cty.Value{
			cty.ObjectVal(map[string]cty.Value{"name": cty.StringVal("s0")}),
			cty.ObjectVal(map[string]cty.Value{"name": cty.StringVal("s1")}),
		}),
		"scalar": cty.StringVal("not a collection"),
	})

	entries, ok := RawConfigEntries(config, "blocks")
	assert.True(t, ok)
	assert.Len(t, entries, 2, "null element is skipped")
	assert.Equal(t, "b0", entries[0].GetAttr("name").AsString())

	entries, ok = RawConfigEntries(config, "set")
	assert.True(t, ok)
	assert.Len(t, entries, 2, "set elements are read by content")

	_, ok = RawConfigEntries(config, "none")
	assert.False(t, ok)

	_, ok = RawConfigEntries(config, "missing")
	assert.False(t, ok)

	_, ok = RawConfigEntries(config, "scalar")
	assert.False(t, ok)
}

func TestUnitConfiguredScalars(t *testing.T) {
	config := unitRawConfigFixture()

	// The value returned is the planned one: an ignore_changes rewrite or a
	// server default applied to the plan must win over the configuration.
	value, ok := ConfiguredBool(config, "off", true)
	assert.True(t, ok)
	assert.True(t, value, "planned value wins over raw value")

	_, ok = ConfiguredBool(config, "unset", true)
	assert.False(t, ok)

	text, ok := ConfiguredString(config, "top", "planned")
	assert.True(t, ok)
	assert.Equal(t, "planned", text)

	_, ok = ConfiguredString(config, "missing", "planned")
	assert.False(t, ok)

	number, ok := ConfiguredInt64(cty.ObjectVal(map[string]cty.Value{"count": cty.NumberIntVal(1)}), "count", 2)
	assert.True(t, ok)
	assert.Equal(t, int64(2), number)

	_, ok = ConfiguredInt64(config, "count", 2)
	assert.False(t, ok)

	assert.True(t, IsConfigured(config, "blocks.0.use_socks5_proxy"))
	assert.False(t, IsConfigured(config, "blocks.1.use_socks5_proxy"))

	// An explicitly empty list is not null, so the attribute is configured while
	// the block has no content: read block content with RawConfigEntries, never by
	// testing the block attribute itself.
	assert.True(t, IsConfigured(config, "none"))
	_, ok = RawConfigEntries(config, "none")
	assert.False(t, ok)
}
