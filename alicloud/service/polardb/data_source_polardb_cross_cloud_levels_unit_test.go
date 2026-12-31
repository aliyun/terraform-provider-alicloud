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

func TestUnitPolarDBCrossCloudLevelItems(t *testing.T) {
	t.Run("rejects a malformed response", func(t *testing.T) {
		cases := []struct {
			name    string
			input   map[string]interface{}
			wantErr string
		}{
			{
				name:    "missing list",
				input:   map[string]interface{}{"RequestId": "rid"},
				wantErr: "response is missing CrossCloudLevelList",
			},
			{
				name: "non-string field",
				input: map[string]interface{}{"CrossCloudLevelList": []interface{}{
					map[string]interface{}{"DBType": "MySQL", "LevelName": float64(7), "LevelCode": "polar.mysql.g4.medium.c"},
				}},
				wantErr: "CrossCloudLevelList[0]: field LevelName must be a string",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := crossCloudLevelItems(tc.input)
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("crossCloudLevelItems error = %v, want %q", err, tc.wantErr)
				}
			})
		}
	})
}

func TestUnitPolarDBCrossCloudLevelsDataSourceRead(t *testing.T) {
	t.Run("valid query fills state and output_file and omits unset db_version", func(t *testing.T) {
		var forms []url.Values
		stub := crossCloudUnitStubClient(t, func(action string, form url.Values, r *http.Request) (int, string) {
			if action != "DescribeCrossCloudLevels" {
				t.Errorf("unexpected action %q", action)
			}
			forms = append(forms, form)
			return http.StatusOK, `{"RequestId":"rid-levels","CrossCloudLevelList":[` +
				`{"DBType":"MySQL","LevelName":"2 cores 8 GB","LevelCode":"polar.mysql.g4.medium.c"},` +
				`{"DBType":"MySQL","LevelName":"4 cores 16 GB","LevelCode":"polar.mysql.g4.large.c"}]}`
		})
		outputPath := filepath.Join(t.TempDir(), "levels.json")
		var state crossCloudLevelsModel
		resp := crossCloudUnitRead(t, NewCrossCloudLevelsDataSource(), stub, map[string]interface{}{
			"project_id":   "pj-unit-pool",
			"db_type":      "MySQL",
			"storage_type": "SharedStorage",
			"output_file":  outputPath,
		}, &state)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read diagnostics: %+v", resp.Diagnostics)
		}
		if len(forms) != 1 {
			t.Fatalf("DescribeCrossCloudLevels calls = %d, want 1", len(forms))
		}
		form := forms[0]
		for key, want := range map[string]string{"ProjectId": "pj-unit-pool", "DBType": "MySQL", "StorageType": "SharedStorage"} {
			if got := form.Get(key); got != want {
				t.Fatalf("request %s = %q, want %q", key, got, want)
			}
		}
		if _, ok := form["DBVersion"]; ok {
			t.Fatalf("request DBVersion should be omitted when db_version is null, got %v", form["DBVersion"])
		}
		if state.Id.IsNull() || state.Id.ValueString() == "" {
			t.Fatalf("state id = %v, want a non-empty id", state.Id)
		}
		wantCodes := []string{"polar.mysql.g4.medium.c", "polar.mysql.g4.large.c"}
		if len(state.Ids) != len(wantCodes) {
			t.Fatalf("state ids = %v, want %v", state.Ids, wantCodes)
		}
		for i, want := range wantCodes {
			if state.Ids[i].ValueString() != want {
				t.Fatalf("state ids[%d] = %q, want %q", i, state.Ids[i].ValueString(), want)
			}
		}
		if len(state.Levels) != 2 {
			t.Fatalf("state levels = %v, want 2 entries", state.Levels)
		}
		if state.Levels[0].DBType.ValueString() != "MySQL" || state.Levels[0].LevelName.ValueString() != "2 cores 8 GB" || state.Levels[0].LevelCode.ValueString() != wantCodes[0] {
			t.Fatalf("state levels[0] = %+v, want MySQL/2 cores 8 GB/%s", state.Levels[0], wantCodes[0])
		}
		if state.Levels[1].DBType.ValueString() != "MySQL" || state.Levels[1].LevelName.ValueString() != "4 cores 16 GB" || state.Levels[1].LevelCode.ValueString() != wantCodes[1] {
			t.Fatalf("state levels[1] = %+v, want MySQL/4 cores 16 GB/%s", state.Levels[1], wantCodes[1])
		}

		raw, err := os.ReadFile(outputPath)
		if err != nil {
			t.Fatalf("reading output_file: %v", err)
		}
		var entries []struct {
			DBType    string `json:"db_type"`
			LevelName string `json:"level_name"`
			LevelCode string `json:"level_code"`
		}
		if err := json.Unmarshal(raw, &entries); err != nil {
			t.Fatalf("decoding output_file: %v", err)
		}
		if len(entries) != 2 || entries[0].LevelCode != wantCodes[0] || entries[1].LevelCode != wantCodes[1] || entries[0].DBType != "MySQL" || entries[0].LevelName != "2 cores 8 GB" {
			t.Fatalf("output_file entries = %+v, want the two parsed levels", entries)
		}
	})

	t.Run("db_version filter is sent and empty result is allowed", func(t *testing.T) {
		var forms []url.Values
		stub := crossCloudUnitStubClient(t, func(action string, form url.Values, r *http.Request) (int, string) {
			forms = append(forms, form)
			return http.StatusOK, `{"RequestId":"rid-levels-empty","CrossCloudLevelList":[]}`
		})
		var state crossCloudLevelsModel
		resp := crossCloudUnitRead(t, NewCrossCloudLevelsDataSource(), stub, map[string]interface{}{
			"project_id":   "pj-unit-pool",
			"db_type":      "MySQL",
			"storage_type": "SharedStorage",
			"db_version":   "8.0",
		}, &state)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read diagnostics: %+v", resp.Diagnostics)
		}
		if len(forms) != 1 || forms[0].Get("DBVersion") != "8.0" {
			t.Fatalf("request DBVersion = %v, want 8.0", forms)
		}
		if len(state.Ids) != 0 || len(state.Levels) != 0 {
			t.Fatalf("state ids = %v, levels = %v, want empty lists", state.Ids, state.Levels)
		}
	})

	t.Run("malformed response reports a diagnostic", func(t *testing.T) {
		stub := crossCloudUnitStubClient(t, func(action string, form url.Values, r *http.Request) (int, string) {
			return http.StatusOK, `{"RequestId":"rid-levels-bad","CrossCloudLevelList":[{"DBType":7,"LevelName":"2 cores 8 GB","LevelCode":"polar.mysql.g4.medium.c"}]}`
		})
		resp := crossCloudUnitRead(t, NewCrossCloudLevelsDataSource(), stub, map[string]interface{}{
			"project_id":   "pj-unit-pool",
			"db_type":      "MySQL",
			"storage_type": "SharedStorage",
		}, nil)
		if !resp.Diagnostics.HasError() {
			t.Fatal("malformed CrossCloudLevelList entry did not produce a diagnostic")
		}
		if detail := resp.Diagnostics.Errors()[0].Detail(); !strings.Contains(detail, "CrossCloudLevelList[0]: field DBType must be a string") {
			t.Fatalf("diagnostic detail = %q, want the malformed DBType field", detail)
		}
	})
}
