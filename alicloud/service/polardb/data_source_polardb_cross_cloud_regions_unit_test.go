package polardb

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnitPolarDBCrossCloudRegionItems(t *testing.T) {
	t.Run("rejects a malformed response", func(t *testing.T) {
		cases := []struct {
			name    string
			input   map[string]interface{}
			wantErr string
		}{
			{
				name: "malformed zone list",
				input: map[string]interface{}{"CrossCloudRegionList": []interface{}{
					map[string]interface{}{
						"ProjectId":            "pj-1",
						"CrossCloudRegionId":   "cn-east-3",
						"CrossCloudRegionName": "East China 3",
						"CrossCloudZoneList":   "not-a-list",
					},
				}},
				wantErr: "CrossCloudRegionList[0]: field CrossCloudZoneList must be a list",
			},
			{
				name: "non-string zone field",
				input: map[string]interface{}{"CrossCloudRegionList": []interface{}{
					map[string]interface{}{
						"ProjectId":            "pj-1",
						"CrossCloudRegionId":   "cn-east-3",
						"CrossCloudRegionName": "East China 3",
						"CrossCloudZoneList": []interface{}{
							map[string]interface{}{"CrossCloudZoneId": "cn-east-3-1", "CrossCloudZoneName": float64(1)},
						},
					},
				}},
				wantErr: "CrossCloudRegionList[0].CrossCloudZoneList[0]: field CrossCloudZoneName must be a string",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := crossCloudRegionItems(tc.input)
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("crossCloudRegionItems error = %v, want %q", err, tc.wantErr)
				}
			})
		}
	})
}

func TestUnitPolarDBCrossCloudRegionsDataSourceRead(t *testing.T) {
	const regionsFixture = `{"RequestId":"rid-regions","CrossCloudRegionList":[` +
		`{"ProjectId":"pj-unit-pool","CrossCloudRegionId":"cn-east-3","CrossCloudRegionName":"East China 3","CrossCloudZoneList":[{"CrossCloudZoneId":"cn-east-3-1","CrossCloudZoneName":"Zone 1"},{"CrossCloudZoneId":"cn-east-3-2","CrossCloudZoneName":"Zone 2"}]},` +
		`{"ProjectId":"pj-unit-pool-2","CrossCloudRegionId":"cn-north-4","CrossCloudRegionName":"North China 4","CrossCloudZoneList":[]}]}`

	t.Run("defaults omit filters and parse regions with nested zones", func(t *testing.T) {
		var forms []url.Values
		stub := crossCloudUnitStubClient(t, func(action string, form url.Values, r *http.Request) (int, string) {
			if action != "DescribeCrossCloudRegion" {
				t.Errorf("unexpected action %q", action)
			}
			forms = append(forms, form)
			return http.StatusOK, regionsFixture
		})
		outputPath := filepath.Join(t.TempDir(), "regions.json")
		var state crossCloudRegionsModel
		resp := crossCloudUnitRead(t, NewCrossCloudRegionsDataSource(), stub, map[string]interface{}{
			"output_file": outputPath,
		}, &state)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read diagnostics: %+v", resp.Diagnostics)
		}
		if len(forms) != 1 {
			t.Fatalf("DescribeCrossCloudRegion calls = %d, want 1", len(forms))
		}
		for _, key := range []string{"CloudProvider", "DBType", "CrossCloudRegionId"} {
			if values, ok := forms[0][key]; ok {
				t.Fatalf("request %s should be omitted when unset, got %v", key, values)
			}
		}
		if len(state.Ids) != 2 || state.Ids[0].ValueString() != "cn-east-3" || state.Ids[1].ValueString() != "cn-north-4" {
			t.Fatalf("state ids = %v, want [cn-east-3 cn-north-4]", state.Ids)
		}
		if len(state.Regions) != 2 {
			t.Fatalf("state regions = %v, want 2 entries", state.Regions)
		}
		first := state.Regions[0]
		if first.ProjectId.ValueString() != "pj-unit-pool" || first.CrossCloudRegionId.ValueString() != "cn-east-3" || first.CrossCloudRegionName.ValueString() != "East China 3" {
			t.Fatalf("state regions[0] = %+v, want pj-unit-pool/cn-east-3/East China 3", first)
		}
		if len(first.CrossCloudZoneList) != 2 {
			t.Fatalf("state regions[0] zones = %v, want 2 zones", first.CrossCloudZoneList)
		}
		if first.CrossCloudZoneList[0].CrossCloudZoneId.ValueString() != "cn-east-3-1" || first.CrossCloudZoneList[0].CrossCloudZoneName.ValueString() != "Zone 1" {
			t.Fatalf("state regions[0] zones[0] = %+v, want cn-east-3-1/Zone 1", first.CrossCloudZoneList[0])
		}
		if first.CrossCloudZoneList[1].CrossCloudZoneId.ValueString() != "cn-east-3-2" || first.CrossCloudZoneList[1].CrossCloudZoneName.ValueString() != "Zone 2" {
			t.Fatalf("state regions[0] zones[1] = %+v, want cn-east-3-2/Zone 2", first.CrossCloudZoneList[1])
		}
		if len(state.Regions[1].CrossCloudZoneList) != 0 {
			t.Fatalf("state regions[1] zones = %v, want empty", state.Regions[1].CrossCloudZoneList)
		}

		raw, err := os.ReadFile(outputPath)
		if err != nil {
			t.Fatalf("reading output_file: %v", err)
		}
		var entries []struct {
			ProjectId            string `json:"project_id"`
			CrossCloudRegionId   string `json:"cross_cloud_region_id"`
			CrossCloudRegionName string `json:"cross_cloud_region_name"`
			CrossCloudZoneList   []struct {
				CrossCloudZoneId   string `json:"cross_cloud_zone_id"`
				CrossCloudZoneName string `json:"cross_cloud_zone_name"`
			} `json:"cross_cloud_zone_list"`
		}
		if err := json.Unmarshal(raw, &entries); err != nil {
			t.Fatalf("decoding output_file: %v", err)
		}
		if len(entries) != 2 || entries[0].ProjectId != "pj-unit-pool" || len(entries[0].CrossCloudZoneList) != 2 || entries[0].CrossCloudZoneList[1].CrossCloudZoneId != "cn-east-3-2" {
			t.Fatalf("output_file entries = %+v, want the two parsed regions and nested zones", entries)
		}
	})

	t.Run("all filters are sent with their configured values", func(t *testing.T) {
		var forms []url.Values
		stub := crossCloudUnitStubClient(t, func(action string, form url.Values, r *http.Request) (int, string) {
			forms = append(forms, form)
			return http.StatusOK, `{"RequestId":"rid-regions-filtered","CrossCloudRegionList":[{"ProjectId":"pj-unit-pool","CrossCloudRegionId":"cn-east-3","CrossCloudRegionName":"East China 3","CrossCloudZoneList":[]}]}`
		})
		var state crossCloudRegionsModel
		resp := crossCloudUnitRead(t, NewCrossCloudRegionsDataSource(), stub, map[string]interface{}{
			"cloud_provider":        "HuaweiCloud",
			"db_type":               "MySQL",
			"cross_cloud_region_id": "cn-east-3",
		}, &state)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read diagnostics: %+v", resp.Diagnostics)
		}
		if len(forms) != 1 {
			t.Fatalf("DescribeCrossCloudRegion calls = %d, want 1", len(forms))
		}
		for key, want := range map[string]string{"CloudProvider": "HuaweiCloud", "DBType": "MySQL", "CrossCloudRegionId": "cn-east-3"} {
			if got := forms[0].Get(key); got != want {
				t.Fatalf("request %s = %q, want %q", key, got, want)
			}
		}
		if len(state.Ids) != 1 || state.Ids[0].ValueString() != "cn-east-3" {
			t.Fatalf("state ids = %v, want [cn-east-3]", state.Ids)
		}
	})

	t.Run("empty result is allowed", func(t *testing.T) {
		stub := crossCloudUnitStubClient(t, func(action string, form url.Values, r *http.Request) (int, string) {
			return http.StatusOK, `{"RequestId":"rid-regions-empty","CrossCloudRegionList":[]}`
		})
		var state crossCloudRegionsModel
		resp := crossCloudUnitRead(t, NewCrossCloudRegionsDataSource(), stub, map[string]interface{}{
			"cross_cloud_region_id": "cn-tf-acc-no-match",
		}, &state)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read diagnostics: %+v", resp.Diagnostics)
		}
		if len(state.Ids) != 0 || len(state.Regions) != 0 {
			t.Fatalf("state ids = %v, regions = %v, want empty lists", state.Ids, state.Regions)
		}
	})
}
