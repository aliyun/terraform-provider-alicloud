package threatdetection

import "testing"

func TestUnitThreatDetectionImageEventOperationJsonDiffSuppress(t *testing.T) {
	cases := []struct {
		name     string
		oldValue string
		newValue string
		want     bool
	}{
		{"both empty", "", "", true},
		{"identical object", `{"type":"default","value":""}`, `{"type":"default","value":""}`, true},
		{"object whitespace only", "{\n  \"type\":\"default\",\n  \"value\":\"\"\n}\n", `{"type":"default","value":""}`, true},
		{"object key order", `{"type":"default","value":""}`, `{"value":"","type":"default"}`, true},
		{"array whitespace only", "[\n  {\n      \"condition\":\"MD5\",\n      \"type\":\"equals\",\n      \"value\":\"0083a31cc0083a31ccf7c10367a6e783e\"\n  }\n]\n", `[{"condition":"MD5","type":"equals","value":"0083a31cc0083a31ccf7c10367a6e783e"}]`, true},
		{"array key order", `[{"condition":"MD5","type":"equals"}]`, `[{"type":"equals","condition":"MD5"}]`, true},
		{"array element order differs", `[{"condition":"MD5"},{"condition":"SHA256"}]`, `[{"condition":"SHA256"},{"condition":"MD5"}]`, false},
		{"object value differs", `{"type":"default","value":"a"}`, `{"type":"default","value":"b"}`, false},
		{"array value differs", `[{"condition":"MD5","value":"a"}]`, `[{"condition":"MD5","value":"b"}]`, false},
		{"member removed", `{"type":"default","value":""}`, `{"type":"default"}`, false},
		{"array member added", `[{"condition":"MD5"}]`, `[{"condition":"MD5"},{"condition":"SHA256"}]`, false},
		{"invalid old json", `not-json`, `{"type":"default"}`, false},
		{"invalid new json", `{"type":"default"}`, `not-json`, false},
		{"empty old vs non empty new", "", `{"type":"default"}`, false},
		{"non empty old vs empty new", `{"type":"default"}`, "", false},
		{"different top level json type", `[{"condition":"MD5"}]`, `{"condition":"MD5"}`, false},
		{"multiple json values", `{"type":"default"} {"type":"default"}`, `{"type":"default"}`, false},
		{"trailing object member injection", `1, "value": 1`, `1`, false},
		{"trailing object injection", `{"a":1}, "value":{"a":1}`, `{"a":1}`, false},
		{"large integer value differs", `[{"condition":"MD5","value":9007199254740992}]`, `[{"condition":"MD5","value":9007199254740993}]`, false},
		{"numerically equal literals", `{"value":1}`, `{"value":1.0}`, true},
		{"object vs null", `{"value":null}`, `{}`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := threatDetectionImageEventOperationJsonDiffSuppress("conditions", tc.oldValue, tc.newValue, nil); got != tc.want {
				t.Errorf("threatDetectionImageEventOperationJsonDiffSuppress(_, %q, %q, _) = %v, want %v", tc.oldValue, tc.newValue, got, tc.want)
			}
		})
	}
}

func TestUnitThreatDetectionImageEventOperationJsonDiffSuppressWiring(t *testing.T) {
	r := resourceAliCloudThreatDetectionImageEventOperation()
	if got := r.Schema["conditions"].DiffSuppressFunc("conditions", "[\n  {\"a\":1}\n]", `[{"a":1}]`, nil); !got {
		t.Fatalf("conditions DiffSuppressFunc is not wired to semantic JSON equality")
	}
	if got := r.Schema["scenarios"].DiffSuppressFunc("scenarios", "{\n  \"type\":\"default\"\n}", `{"type":"default"}`, nil); !got {
		t.Fatalf("scenarios DiffSuppressFunc is not wired to semantic JSON equality")
	}
}
