package bastionhost

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The helpers in this file are shared by the rule and policy entities: both
// are read through the same RpcPost path, whose response decoding and wire
// typing behave identically for either, and both map the decoded responses
// onto terraform-plugin-framework values the same way. The file carries the
// same content in the rule and policy change sets so that merging both keeps
// a single copy of the helpers.

// responseString renders a bastionhost API response field as a string,
// leaving a field the API omitted as the empty string.
func responseString(raw interface{}) string {
	if v, ok := raw.(string); ok {
		return v
	}
	return ""
}

// responseInt64 renders a response field as an int64. The bastionhost APIs
// are not consistent about the wire type of numeric fields: GetRule returns
// the effective times as JSON numbers while other fields may arrive as
// strings, so both forms are accepted. RpcPost decodes the response with
// json.Number (see the sibling data_source_instances.go Storage handling), so
// the decoded number form arrives here as json.Number rather than float64.
func responseInt64(raw interface{}) (int64, error) {
	switch v := raw.(type) {
	case nil:
		return 0, nil
	case string:
		if v == "" {
			return 0, nil
		}
		return strconv.ParseInt(v, 10, 64)
	case json.Number:
		return v.Int64()
	case float64:
		return int64(v), nil
	case int64:
		return v, nil
	case int:
		return int64(v), nil
	default:
		return 0, fmt.Errorf("cannot convert %T to an integer", raw)
	}
}

// responseObjectSlice renders a response field the API documents as an
// array of objects, dropping entries that are not objects.
func responseObjectSlice(raw interface{}) []map[string]interface{} {
	list, ok := raw.([]interface{})
	if !ok {
		return nil
	}
	values := make([]map[string]interface{}, 0, len(list))
	for _, item := range list {
		if v, ok := item.(map[string]interface{}); ok {
			values = append(values, v)
		}
	}
	return values
}

// stringValueOrNull leaves a field the API omitted as null.
func stringValueOrNull(raw interface{}) types.String {
	if v, ok := raw.(string); ok {
		return types.StringValue(v)
	}
	return types.StringNull()
}

// responseComment maps the Comment of a GetRule/GetPolicy response onto the
// model: the APIs keep a cleared or never-set comment as a present empty
// string, so a present value (including the empty string) is the comment as
// is, which keeps an explicit "" in the configuration consistent with the
// state, and an absent field maps to null.
func responseComment(raw interface{}) types.String {
	if raw == nil {
		return types.StringNull()
	}
	return types.StringValue(responseString(raw))
}

// stringSliceToValues converts a []string to []attr.Value for ListValue.
func stringSliceToValues(in []string) []attr.Value {
	out := make([]attr.Value, 0, len(in))
	for _, s := range in {
		out = append(out, types.StringValue(s))
	}
	return out
}
