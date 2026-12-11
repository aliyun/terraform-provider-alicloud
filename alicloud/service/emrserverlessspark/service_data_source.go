package emrserverlessspark

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// listWorkspacesMaxPages bounds the nextToken walk so a gateway that keeps
// returning a token cannot loop forever.
const listWorkspacesMaxPages = 1000

func sparkString(item map[string]interface{}, key string) string {
	if v, ok := item[key].(string); ok {
		return v
	}
	return ""
}

// sparkInt64Value maps every numeric encoding the tea-roa transport can
// produce (float64, json.Number, int, int64, numeric string) onto int64.
func sparkInt64Value(value interface{}) (int64, error) {
	switch v := value.(type) {
	case float64:
		if math.Trunc(v) == v && v >= math.MinInt64 && v < math.MaxInt64 {
			return int64(v), nil
		}
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return n, nil
		}
	case int:
		return int64(v), nil
	case int64:
		return v, nil
	}
	return 0, fmt.Errorf("value %v (type %T) is not an integer", value, value)
}

type sparkTagModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
}

var sparkTagObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"key":   types.StringType,
	"value": types.StringType,
}}

type sparkTagRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// sparkTagListFromMap renders a tag map as the lowercase key/value tag array
// the create-body and tag endpoints of this product accept.
func sparkTagListFromMap(tagsMap map[string]string) []interface{} {
	keys := make([]string, 0, len(tagsMap))
	for k := range tagsMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	tagList := make([]interface{}, 0, len(keys))
	for _, k := range keys {
		tagList = append(tagList, map[string]interface{}{
			"key":   k,
			"value": tagsMap[k],
		})
	}
	return tagList
}

// sparkIsSystemTag reports whether the tag key is an Alibaba Cloud internal
// tag (resource group binding etc.) that the server attaches automatically
// and that never belongs to the user-visible tag map, following the same
// prefix list the SDKv2 services use.
func sparkIsSystemTag(key string) bool {
	for _, prefix := range []string{"^aliyun", "^acs:", "^http://", "^https://", "^sae.do.not.delete"} {
		if ok, _ := regexp.MatchString(prefix, key); ok {
			return true
		}
	}
	return false
}

// sparkTagsToMap converts the tagKey/tagValue array of GetWorkspace and
// ListWorkspaces into a Framework map, or null when the API returns no tags.
func sparkTagsToMap(ctx context.Context, raw interface{}) types.Map {
	if raw == nil {
		return types.MapNull(types.StringType)
	}
	list, ok := raw.([]interface{})
	if !ok {
		return types.MapNull(types.StringType)
	}
	tags := make(map[string]string, len(list))
	for _, v := range list {
		tag, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		key := sparkString(tag, "tagKey")
		if key == "" || sparkIsSystemTag(key) {
			continue
		}
		tags[key] = sparkString(tag, "tagValue")
	}
	if len(tags) == 0 {
		return types.MapNull(types.StringType)
	}
	mapValue, diags := types.MapValueFrom(ctx, types.StringType, tags)
	if diags.HasError() {
		return types.MapNull(types.StringType)
	}
	return mapValue
}

// sparkTagObjects converts the tag array into the sorted object list the data
// source exposes. System tags are filtered the same way sparkTagsToMap
// filters them for the resource, so both views of the same ListWorkspaces
// response expose only user-managed tags.
func sparkTagObjects(raw interface{}) []sparkTagModel {
	tags := make([]sparkTagModel, 0)
	list, ok := raw.([]interface{})
	if !ok {
		return tags
	}
	for _, v := range list {
		tag, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		key := sparkString(tag, "tagKey")
		if key == "" || sparkIsSystemTag(key) {
			continue
		}
		tags = append(tags, sparkTagModel{
			Key:   types.StringValue(key),
			Value: types.StringValue(sparkString(tag, "tagValue")),
		})
	}
	sort.Slice(tags, func(i, j int) bool { return tags[i].Key.ValueString() < tags[j].Key.ValueString() })
	return tags
}

// sparkTagsMatch reports whether the item carries every wanted tag with the
// wanted value.
func sparkTagsMatch(item map[string]interface{}, want map[string]string) bool {
	if len(want) == 0 {
		return true
	}
	raw := make(map[string]string)
	list, ok := item["tags"].([]interface{})
	if !ok {
		return false
	}
	for _, v := range list {
		tag, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		raw[sparkString(tag, "tagKey")] = sparkString(tag, "tagValue")
	}
	for k, v := range want {
		if got, ok := raw[k]; !ok || got != v {
			return false
		}
	}
	return true
}

// sparkTagsRequestValue renders the configured tags in the JSON form the
// ListWorkspaces `tag` query parameter accepts.
func sparkTagsRequestValue(tags map[string]string) string {
	keys := make([]string, 0, len(tags))
	for k := range tags {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	payload := make([]sparkTagRequest, 0, len(keys))
	for _, k := range keys {
		payload = append(payload, sparkTagRequest{Key: k, Value: tags[k]})
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return ""
	}
	return string(encoded)
}

func sparkDataSourceId(values ...string) string {
	return helper.DataResourceIdHash(values)
}
