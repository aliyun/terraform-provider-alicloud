package tags

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Tests for the tag helpers moved from the root package
// (alicloud/tags.go); test names are unchanged from
// alicloud/tags_test.go.

func TestTagsMapEqual(t *testing.T) {
	lmap := map[string]interface{}{
		"Created": "TF6666",
		"For":     "acceptance test",
	}
	rmap := map[string]string{
		"Created": "TF6666",
		"For":     "acceptance test",
	}
	if !TagsMapEqual(lmap, rmap) {
		t.Fatal("Tag maps is not equal.")
	}

	rmap = map[string]string{
		"Created": "TF6666",
	}
	if TagsMapEqual(lmap, rmap) {
		t.Fatal("Tag maps is equal.")
	}

	rmap = map[string]string{
		"Created": "TF_Fake",
		"For":     "acceptance test",
	}
	if TagsMapEqual(lmap, rmap) {
		t.Fatal("Tag maps is equal.")
	}

	rmap = map[string]string{
		"Fake": "TF6666",
		"For":  "acceptance test",
	}
	if TagsMapEqual(lmap, rmap) {
		t.Fatal("Tag maps is equal.")
	}

	lmap = map[string]interface{}{
		"Created": 6666,
		"For":     "acceptance test",
	}
	if TagsMapEqual(lmap, rmap) {
		t.Fatal("Tag maps is equal.")
	}
}

// Tag converters moved from alicloud/common.go; test names are unchanged
// from alicloud/common_test.go.

func TestUnitCommonConvertTags(t *testing.T) {
	tests := []struct {
		name     string
		input    map[string]interface{}
		expected []map[string]interface{}
	}{
		{
			"basic tags",
			map[string]interface{}{"env": "prod", "app": "test"},
			[]map[string]interface{}{
				{"Key": "env", "Value": "prod"},
				{"Key": "app", "Value": "test"},
			},
		},
		{
			"empty map",
			map[string]interface{}{},
			[]map[string]interface{}{},
		},
		{
			"nil value",
			map[string]interface{}{"key": nil},
			[]map[string]interface{}{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ConvertTags(tt.input)
			if len(result) != len(tt.expected) {
				t.Errorf("Expected %d tags, got %d", len(tt.expected), len(result))
			}
		})
	}
}

func TestUnitCommonConvertTagsForKms(t *testing.T) {
	tests := []struct {
		name     string
		input    map[string]interface{}
		expected int
	}{
		{"basic tags", map[string]interface{}{"env": "prod", "app": "test"}, 2},
		{"empty map", map[string]interface{}{}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ConvertTagsForKms(tt.input)
			if len(result) != tt.expected {
				t.Errorf("Expected %d tags, got %d", tt.expected, len(result))
			}
			for _, tag := range result {
				if _, ok := tag["TagKey"]; !ok {
					t.Error("Missing TagKey field")
				}
				if _, ok := tag["TagValue"]; !ok {
					t.Error("Missing TagValue field")
				}
			}
		})
	}
}

func TestUnitCommonExpandTagsToMap(t *testing.T) {
	originMap := map[string]interface{}{"existing": "value"}
	tags := []map[string]interface{}{
		{"Key": "env", "Value": "prod"},
		{"Key": "app", "Value": "test"},
	}

	result := ExpandTagsToMap(originMap, tags)

	if result["Tag.1.Key"] != "env" {
		t.Error("Tag.1.Key not set correctly")
	}
	if result["Tag.1.Value"] != "prod" {
		t.Error("Tag.1.Value not set correctly")
	}
	if result["Tag.2.Key"] != "app" {
		t.Error("Tag.2.Key not set correctly")
	}
	if result["existing"] != "value" {
		t.Error("Original value was modified")
	}
}

func TestUnitCommonExpandTagsToMapWithTags(t *testing.T) {
	originMap := map[string]interface{}{"existing": "value"}
	tags := []map[string]interface{}{
		{"Key": "env", "Value": "prod"},
	}

	result := ExpandTagsToMapWithTags(originMap, tags)

	if result["Tags.1.Key"] != "env" {
		t.Error("Tags.1.Key not set correctly")
	}
	if result["Tags.1.Value"] != "prod" {
		t.Error("Tags.1.Value not set correctly")
	}
}

func TestUnitCommonConvertLowercaseTags(t *testing.T) {
	tests := []struct {
		name     string
		input    map[string]interface{}
		expected []map[string]interface{}
	}{
		{
			"empty",
			map[string]interface{}{},
			[]map[string]interface{}{},
		},
		{
			"single",
			map[string]interface{}{
				"Created": "Terraform",
			},
			[]map[string]interface{}{
				{
					"key":   "Created",
					"value": "Terraform",
				},
			},
		},
		{
			"multiple",
			map[string]interface{}{
				"Created": "Terraform",
				"For":     "Provider",
				"Updated": "TF",
			},
			[]map[string]interface{}{
				{
					"key":   "Created",
					"value": "Terraform",
				},
				{
					"key":   "For",
					"value": "Provider",
				},
				{
					"key":   "Updated",
					"value": "TF",
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ConvertLowercaseTags(tt.input)
			assert.ElementsMatch(t, tt.expected, result)
		})
	}
}

// TestUnitTagResourcesRequestsEmptyValue covers the empty tag value that
// motivated the map-based TagResources serialization: Tag.N.Value must be
// present and equal to "" instead of being dropped from the request.
func TestUnitTagResourcesRequestsEmptyValue(t *testing.T) {
	requests := tagResourcesRequests("cn-hangzhou", TagResourceInstance, []string{"i-123"}, []Tag{
		{Key: "EmptyValue", Value: ""},
	})

	assert.Len(t, requests, 1)
	request := requests[0]
	assert.Equal(t, "cn-hangzhou", request["RegionId"])
	assert.Equal(t, "instance", request["ResourceType"])
	assert.Equal(t, "i-123", request["ResourceId.1"])
	assert.Equal(t, "EmptyValue", request["Tag.1.Key"])
	value, ok := request["Tag.1.Value"]
	assert.True(t, ok, "Tag.1.Value must be present for an empty tag value")
	assert.Equal(t, "", value)
}

// TestUnitTagResourcesRequestsBatching covers the 20-tag batch limit of
// TagResources: 20 tags fit in one request, 21 tags are split so the second
// request carries the 21st tag as Tag.1.
func TestUnitTagResourcesRequestsBatching(t *testing.T) {
	tagAt := func(n int) Tag {
		return Tag{Key: fmt.Sprintf("key%02d", n), Value: fmt.Sprintf("value%02d", n)}
	}

	twenty := make([]Tag, 0, 20)
	for n := 1; n <= 20; n++ {
		twenty = append(twenty, tagAt(n))
	}
	requests := tagResourcesRequests("cn-hangzhou", TagResourceInstance, []string{"i-123"}, twenty)
	assert.Len(t, requests, 1)
	assert.Equal(t, "key20", requests[0]["Tag.20.Key"])
	assert.Equal(t, "value20", requests[0]["Tag.20.Value"])

	twentyOne := append(append(make([]Tag, 0, 21), twenty...), tagAt(21))
	requests = tagResourcesRequests("cn-hangzhou", TagResourceInstance, []string{"i-123"}, twentyOne)
	assert.Len(t, requests, 2)
	assert.Equal(t, "key20", requests[0]["Tag.20.Key"])
	assert.Equal(t, "key21", requests[1]["Tag.1.Key"])
	assert.Equal(t, "value21", requests[1]["Tag.1.Value"])
}

// TestUnitTagResourcesRequestsMultipleResourceIds covers requests tagging
// several resources at once: every id must be expanded to ResourceId.N.
func TestUnitTagResourcesRequestsMultipleResourceIds(t *testing.T) {
	requests := tagResourcesRequests("cn-hangzhou", TagResourceInstance, []string{"i-123", "i-456"}, []Tag{
		{Key: "Created", Value: "TF"},
	})

	assert.Len(t, requests, 1)
	request := requests[0]
	assert.Equal(t, "i-123", request["ResourceId.1"])
	assert.Equal(t, "i-456", request["ResourceId.2"])
	assert.Equal(t, "Created", request["Tag.1.Key"])
	assert.Equal(t, "TF", request["Tag.1.Value"])
}
