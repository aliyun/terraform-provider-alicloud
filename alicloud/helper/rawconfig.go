package helper

import (
	"strconv"
	"strings"

	"github.com/hashicorp/go-cty/cty"
)

// RawConfigAt returns the value that the configuration sets at addr and reports
// whether the argument is set at all. addr uses the same flatmap form as d.Get:
// "name", "block.0.attr" and "block.map_key". A numeric segment addresses a list
// or tuple element when the enclosing value is one, a map key when it is a map,
// and an attribute otherwise.
//
// A missing attribute, a null value and an unknown value all report false, which
// is what an argument the configuration omits looks like in the raw
// configuration. The caller decides whether to send the argument; the value it
// sends must still be the planned one (d.Get), so that lifecycle.ignore_changes
// keeps working.
//
// Set blocks cannot be addressed by position: a cty set is keyed by element
// value, so an addr that reaches one reports false instead of panicking. Use
// RawConfigEntries for those.
func RawConfigAt(raw cty.Value, addr string) (cty.Value, bool) {
	cur := raw
	for addr != "" {
		segment := addr
		if i := strings.IndexByte(addr, '.'); i >= 0 {
			segment, addr = addr[:i], addr[i+1:]
		} else {
			addr = ""
		}
		if cur.IsNull() || !cur.IsKnown() {
			return cty.NilVal, false
		}
		typ := cur.Type()
		switch {
		case typ.IsObjectType():
			if !typ.HasAttribute(segment) {
				return cty.NilVal, false
			}
			cur = cur.GetAttr(segment)
		case typ.IsMapType():
			key := cty.StringVal(segment)
			if !ctyIndexable(cur, key) {
				return cty.NilVal, false
			}
			cur = cur.Index(key)
		case typ.IsListType(), typ.IsTupleType():
			index, err := strconv.Atoi(segment)
			if err != nil || index < 0 {
				return cty.NilVal, false
			}
			key := cty.NumberIntVal(int64(index))
			if !ctyIndexable(cur, key) {
				return cty.NilVal, false
			}
			cur = cur.Index(key)
		default:
			return cty.NilVal, false
		}
	}
	if cur.IsNull() || !cur.IsKnown() {
		return cty.NilVal, false
	}
	return cur, true
}

// ctyIndexable reports whether Index accepts key on collection. HasIndex panics
// on set values, so callers narrow collection to a list, tuple or map first.
func ctyIndexable(collection, key cty.Value) bool {
	indexable := collection.HasIndex(key)
	return indexable.IsKnown() && indexable.True()
}

// RawConfigEntries returns the elements the configuration sets at addr, skipping
// null and unknown ones. It reports false when the address is not set or no
// element remains, which is the case for an omitted or removed block.
//
// It is the only way to read a set of blocks by content: elements come back in
// cty order and must be matched by their own attributes rather than by index.
func RawConfigEntries(raw cty.Value, addr string) ([]cty.Value, bool) {
	collection, ok := RawConfigAt(raw, addr)
	if !ok || !collection.CanIterateElements() {
		return nil, false
	}
	entries := make([]cty.Value, 0, collection.LengthInt())
	for iterator := collection.ElementIterator(); iterator.Next(); {
		_, element := iterator.Element()
		if element.IsNull() || !element.IsKnown() {
			continue
		}
		entries = append(entries, element)
	}
	if len(entries) == 0 {
		return nil, false
	}
	return entries, true
}

// IsConfigured reports whether the configuration sets the argument at addr,
// without handing back a value. Callers that only need to decide whether to act
// must use it: ConfiguredBool and friends return a value too, and the value they
// return is the planned one, never the raw configuration.
func IsConfigured(raw cty.Value, addr string) bool {
	_, ok := RawConfigAt(raw, addr)
	return ok
}

// ConfiguredBool reports whether the boolean argument at addr is set in the raw
// configuration, and returns applied (the planned value from d.Get) when it is.
// d.GetOk reports an explicit false as unset, so the raw configuration is needed
// for that check only; sending the planned value keeps lifecycle.ignore_changes
// working and leaves an omitted argument null for the server default.
func ConfiguredBool(raw cty.Value, addr string, applied bool) (bool, bool) {
	if !IsConfigured(raw, addr) {
		return false, false
	}
	return applied, true
}

// ConfiguredString is ConfiguredBool for a string argument.
func ConfiguredString(raw cty.Value, addr string, applied string) (string, bool) {
	if !IsConfigured(raw, addr) {
		return "", false
	}
	return applied, true
}

// ConfiguredInt64 is ConfiguredBool for an integer argument.
func ConfiguredInt64(raw cty.Value, addr string, applied int64) (int64, bool) {
	if !IsConfigured(raw, addr) {
		return 0, false
	}
	return applied, true
}
