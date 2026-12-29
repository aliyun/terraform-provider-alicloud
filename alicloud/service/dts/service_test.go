package dts_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/dts"
)

func newListTagResourcesTestService() *dts.Service {
	return dts.NewService(&client.AliyunClient{RegionId: "cn-test"})
}

func listTagResourcesItem(id, key, value string) map[string]interface{} {
	return map[string]interface{}{
		"ResourceId":   id,
		"ResourceType": "ALIYUN::DTS::INSTANCE",
		"TagKey":       key,
		"TagValue":     value,
	}
}

func listTagResourcesPage(items ...map[string]interface{}) map[string]interface{} {
	resource := make([]interface{}, 0, len(items))
	for _, item := range items {
		resource = append(resource, item)
	}
	return map[string]interface{}{
		"TagResources": map[string]interface{}{
			"TagResource": resource,
		},
	}
}

func patchRpcPostListTagResources(responses map[string]map[string]interface{}, calls *int, requests *[]map[string]interface{}) *gomonkey.Patches {
	return gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPost",
		func(_ *client.AliyunClient, product, version, action string, _ map[string]interface{}, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
			if product != "Dts" || version != "2020-01-01" || action != "ListTagResources" {
				return nil, fmt.Errorf("unexpected api call %s %s %s", product, version, action)
			}
			*calls = *calls + 1
			snapshot := make(map[string]interface{}, len(body))
			for k, v := range body {
				snapshot[k] = v
			}
			*requests = append(*requests, snapshot)
			token, _ := body["NextToken"].(string)
			if response, ok := responses[token]; ok {
				return response, nil
			}
			return listTagResourcesPage(), nil
		})
}

func requireListTagResourcesTagKeys(t *testing.T, tags interface{}, want ...string) {
	t.Helper()
	list, ok := tags.([]interface{})
	if !ok {
		t.Fatalf("expected []interface{}, got %T", tags)
	}
	if len(list) != len(want) {
		t.Fatalf("expected %d tags, got %d", len(want), len(list))
	}
	for i, key := range want {
		item, ok := list[i].(map[string]interface{})
		if !ok {
			t.Fatalf("tag %d is %T, want map[string]interface{}", i, list[i])
		}
		if got := item["TagKey"]; got != key {
			t.Fatalf("tag %d key is %v, want %s", i, got, key)
		}
	}
}

func TestUnitDTSListTagResourcesPagination(t *testing.T) {
	t.Run("multiple pages accumulate and pass the token", func(t *testing.T) {
		pageTwo := listTagResourcesPage(
			listTagResourcesItem("dts-1", "env", "prod"),
			listTagResourcesItem("dts-1", "team", "storage"),
		)
		pageTwo["NextToken"] = "page-2"
		responses := map[string]map[string]interface{}{
			"":       pageTwo,
			"page-2": listTagResourcesPage(listTagResourcesItem("dts-1", "owner", "rd")),
		}
		calls := 0
		var requests []map[string]interface{}
		patches := patchRpcPostListTagResources(responses, &calls, &requests)
		defer patches.Reset()

		tags, err := newListTagResourcesTestService().ListTagResources("dts-1", "ALIYUN::DTS::INSTANCE")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if calls != 2 {
			t.Fatalf("expected 2 calls, got %d", calls)
		}
		requireListTagResourcesTagKeys(t, tags, "env", "team", "owner")
		if requests[0]["NextToken"] != nil {
			t.Fatalf("first request must not carry NextToken, got %v", requests[0]["NextToken"])
		}
		if got := requests[1]["NextToken"]; got != "page-2" {
			t.Fatalf("second request must carry the first page token, got %v", got)
		}
		if got := requests[0]["RegionId"]; got != "cn-test" {
			t.Fatalf("unexpected RegionId %v", got)
		}
		if got := requests[0]["ResourceType"]; got != "ALIYUN::DTS::INSTANCE" {
			t.Fatalf("unexpected ResourceType %v", got)
		}
		if got := requests[0]["ResourceId.1"]; got != "dts-1" {
			t.Fatalf("unexpected ResourceId.1 %v", got)
		}
	})

	t.Run("single page without token stops after one call", func(t *testing.T) {
		responses := map[string]map[string]interface{}{
			"": listTagResourcesPage(
				listTagResourcesItem("dts-1", "env", "prod"),
				listTagResourcesItem("dts-1", "team", "storage"),
			),
		}
		calls := 0
		var requests []map[string]interface{}
		patches := patchRpcPostListTagResources(responses, &calls, &requests)
		defer patches.Reset()

		tags, err := newListTagResourcesTestService().ListTagResources("dts-1", "ALIYUN::DTS::INSTANCE")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if calls != 1 {
			t.Fatalf("expected 1 call, got %d", calls)
		}
		requireListTagResourcesTagKeys(t, tags, "env", "team")
		if got := requests[0]["NextToken"]; got != nil {
			t.Fatalf("single-page request must not carry NextToken, got %v", got)
		}
	})

	t.Run("empty string token is treated as the last page", func(t *testing.T) {
		page := listTagResourcesPage(listTagResourcesItem("dts-1", "env", "prod"))
		page["NextToken"] = ""
		calls := 0
		var requests []map[string]interface{}
		patches := patchRpcPostListTagResources(map[string]map[string]interface{}{"": page}, &calls, &requests)
		defer patches.Reset()

		tags, err := newListTagResourcesTestService().ListTagResources("dts-1", "ALIYUN::DTS::INSTANCE")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if calls != 1 {
			t.Fatalf("empty token must stop after 1 call, got %d", calls)
		}
		requireListTagResourcesTagKeys(t, tags, "env")
		if got := requests[0]["NextToken"]; got != nil {
			t.Fatalf("empty-token request must not carry NextToken, got %v", got)
		}
	})

	t.Run("non-string token is treated as the last page", func(t *testing.T) {
		page := listTagResourcesPage(listTagResourcesItem("dts-1", "env", "prod"))
		page["NextToken"] = 123
		calls := 0
		var requests []map[string]interface{}
		patches := patchRpcPostListTagResources(map[string]map[string]interface{}{"": page}, &calls, &requests)
		defer patches.Reset()

		tags, err := newListTagResourcesTestService().ListTagResources("dts-1", "ALIYUN::DTS::INSTANCE")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if calls != 1 {
			t.Fatalf("non-string token must stop after 1 call, got %d", calls)
		}
		requireListTagResourcesTagKeys(t, tags, "env")
		if got := requests[0]["NextToken"]; got != nil {
			t.Fatalf("non-string-token request must not carry NextToken, got %v", got)
		}
	})
}
