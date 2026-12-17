package hbr

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

const hbrListMaxPages = 1000

func hbrListPage(response map[string]interface{}, action, field string) ([]map[string]interface{}, error) {
	raw, exists := response[field]
	if !exists {
		return nil, nil
	}
	page, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("%s returned %s with type %T; expected an array", action, field, raw)
	}
	items := make([]map[string]interface{}, 0, len(page))
	for index, rawItem := range page {
		item, ok := rawItem.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("%s returned %s[%d] with type %T; expected an object", action, field, index, rawItem)
		}
		items = append(items, item)
	}
	return items, nil
}

func hbrListNextToken(response map[string]interface{}, action string) (string, error) {
	raw, exists := response["NextToken"]
	if !exists {
		return "", nil
	}
	next, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("%s returned NextToken with type %T; expected a string", action, raw)
	}
	return next, nil
}

func hbrString(item map[string]interface{}, key string) string {
	if v, ok := item[key].(string); ok {
		return v
	}
	return ""
}

func hbrStringValue(item map[string]interface{}, key string) types.String {
	if v, ok := item[key].(string); ok && v != "" {
		return types.StringValue(v)
	}
	return types.StringNull()
}

func hbrInt64(item map[string]interface{}, key string) types.Int64 {
	raw, ok := item[key]
	if !ok || raw == nil {
		return types.Int64Null()
	}
	return hbrInt64Value(raw)
}

func hbrInt64Value(value interface{}) types.Int64 {
	switch v := value.(type) {
	case nil:
		return types.Int64Null()
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return types.Int64Value(n)
		}
	case float64:
		if math.Trunc(v) == v && v >= math.MinInt64 && v < math.MaxInt64 {
			return types.Int64Value(int64(v))
		}
	case float32:
		f := float64(v)
		if math.Trunc(f) == f && f >= math.MinInt64 && f < math.MaxInt64 {
			return types.Int64Value(int64(f))
		}
	case int:
		return types.Int64Value(int64(v))
	case int32:
		return types.Int64Value(int64(v))
	case int64:
		return types.Int64Value(v)
	case uint64:
		if v <= math.MaxInt64 {
			return types.Int64Value(int64(v))
		}
	case string:
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return types.Int64Value(n)
		}
	}
	return types.Int64Null()
}
