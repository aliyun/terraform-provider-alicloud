package polardb

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestUnitPolarDBCrossCloudRegionMappingItems(t *testing.T) {
	_, err := crossCloudRegionMappingItems(map[string]interface{}{"CrossCloudRegionMappingList": []interface{}{
		"not-an-object",
	}})
	if err == nil || !strings.Contains(err.Error(), "CrossCloudRegionMappingList[0] must be an object") {
		t.Fatalf("crossCloudRegionMappingItems error = %v, want the non-object entry rejection", err)
	}
}

func TestUnitPolarDBCrossCloudRegionMappingsDataSourceRead(t *testing.T) {
	const mappingsFixture = `{"RequestId":"rid-mappings","CrossCloudRegionMappingList":[` +
		`{"CloudProvider":"HuaweiCloud","AliyunRegionId":"cn-beijing","CrossCloudRegionId":"cn-east-3"},` +
		`{"CloudProvider":"HuaweiCloud","AliyunRegionId":"cn-beijing","CrossCloudRegionId":"cn-north-4"},` +
		`{"CloudProvider":"AzureCloud","AliyunRegionId":"cn-beijing","CrossCloudRegionId":"eastasia"}]}`

	t.Run("omitted cloud_provider returns all providers", func(t *testing.T) {
		var forms []url.Values
		stub := crossCloudUnitStubClient(t, func(action string, form url.Values, r *http.Request) (int, string) {
			if action != "DescribeCrossCloudRegionMappingToAliyun" {
				t.Errorf("unexpected action %q", action)
			}
			forms = append(forms, form)
			return http.StatusOK, mappingsFixture
		})
		var state crossCloudRegionMappingsModel
		resp := crossCloudUnitRead(t, NewCrossCloudRegionMappingsDataSource(), stub, map[string]interface{}{
			"aliyun_region_id": "cn-beijing",
		}, &state)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read diagnostics: %+v", resp.Diagnostics)
		}
		if len(forms) != 1 {
			t.Fatalf("DescribeCrossCloudRegionMappingToAliyun calls = %d, want 1", len(forms))
		}
		if values, ok := forms[0]["CloudProvider"]; ok {
			t.Fatalf("request CloudProvider should be omitted when unset, got %v", values)
		}
		if got := forms[0].Get("AliyunRegionId"); got != "cn-beijing" {
			t.Fatalf("request AliyunRegionId = %q, want cn-beijing", got)
		}
		if len(state.Ids) != 3 || state.Ids[0].ValueString() != "cn-east-3" || state.Ids[1].ValueString() != "cn-north-4" || state.Ids[2].ValueString() != "eastasia" {
			t.Fatalf("state ids = %v, want [cn-east-3 cn-north-4 eastasia]", state.Ids)
		}
		if len(state.Mappings) != 3 {
			t.Fatalf("state mappings = %v, want 3 entries", state.Mappings)
		}
		if state.Mappings[0].CloudProvider.ValueString() != "HuaweiCloud" || state.Mappings[0].AliyunRegionId.ValueString() != "cn-beijing" || state.Mappings[0].CrossCloudRegionId.ValueString() != "cn-east-3" {
			t.Fatalf("state mappings[0] = %+v, want HuaweiCloud/cn-beijing/cn-east-3", state.Mappings[0])
		}
		if state.Mappings[2].CloudProvider.ValueString() != "AzureCloud" || state.Mappings[2].CrossCloudRegionId.ValueString() != "eastasia" {
			t.Fatalf("state mappings[2] = %+v, want AzureCloud/eastasia", state.Mappings[2])
		}
	})

	t.Run("all filters are sent and narrow the result", func(t *testing.T) {
		var forms []url.Values
		stub := crossCloudUnitStubClient(t, func(action string, form url.Values, r *http.Request) (int, string) {
			forms = append(forms, form)
			return http.StatusOK, `{"RequestId":"rid-mappings-filtered","CrossCloudRegionMappingList":[{"CloudProvider":"HuaweiCloud","AliyunRegionId":"cn-beijing","CrossCloudRegionId":"cn-north-4"}]}`
		})
		var state crossCloudRegionMappingsModel
		resp := crossCloudUnitRead(t, NewCrossCloudRegionMappingsDataSource(), stub, map[string]interface{}{
			"cloud_provider":        "HuaweiCloud",
			"aliyun_region_id":      "cn-beijing",
			"cross_cloud_region_id": "cn-north-4",
		}, &state)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read diagnostics: %+v", resp.Diagnostics)
		}
		if len(forms) != 1 {
			t.Fatalf("DescribeCrossCloudRegionMappingToAliyun calls = %d, want 1", len(forms))
		}
		for key, want := range map[string]string{"CloudProvider": "HuaweiCloud", "AliyunRegionId": "cn-beijing", "CrossCloudRegionId": "cn-north-4"} {
			if got := forms[0].Get(key); got != want {
				t.Fatalf("request %s = %q, want %q", key, got, want)
			}
		}
		if len(state.Ids) != 1 || state.Ids[0].ValueString() != "cn-north-4" || len(state.Mappings) != 1 {
			t.Fatalf("state ids = %v, mappings = %v, want the single cn-north-4 mapping", state.Ids, state.Mappings)
		}
		if state.Mappings[0].CloudProvider.ValueString() != "HuaweiCloud" || state.Mappings[0].AliyunRegionId.ValueString() != "cn-beijing" || state.Mappings[0].CrossCloudRegionId.ValueString() != "cn-north-4" {
			t.Fatalf("state mappings[0] = %+v, want HuaweiCloud/cn-beijing/cn-north-4", state.Mappings[0])
		}
	})

	t.Run("empty result is allowed", func(t *testing.T) {
		stub := crossCloudUnitStubClient(t, func(action string, form url.Values, r *http.Request) (int, string) {
			return http.StatusOK, `{"RequestId":"rid-mappings-empty","CrossCloudRegionMappingList":[]}`
		})
		var state crossCloudRegionMappingsModel
		resp := crossCloudUnitRead(t, NewCrossCloudRegionMappingsDataSource(), stub, map[string]interface{}{
			"cross_cloud_region_id": "cn-tf-acc-no-match",
		}, &state)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read diagnostics: %+v", resp.Diagnostics)
		}
		if len(state.Ids) != 0 || len(state.Mappings) != 0 {
			t.Fatalf("state ids = %v, mappings = %v, want empty lists", state.Ids, state.Mappings)
		}
	})
}
