package cloudmonitorservice

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestUnitCmsContactRedacted covers the debug-log masking of contact
// channels: every sensitive key is replaced wherever it appears in the value,
// other values pass through untouched, an empty sensitive value stays empty
// (it is the clear-channel signal on the wire and carries no personal data),
// and the input is not mutated.
func TestUnitCmsContactRedacted(t *testing.T) {
	tests := []struct {
		name  string
		value interface{}
		want  interface{}
	}{
		{
			name:  "nil",
			value: nil,
			want:  nil,
		},
		{
			name:  "scalar",
			value: "name",
			want:  "name",
		},
		{
			name: "request body",
			value: map[string]interface{}{
				"name":      "ops-oncall",
				"email":     "oncall@example.com",
				"phone":     "13800001234",
				"phoneCode": "0086",
				"lang":      "zh",
				"workspace": "default",
				"imUserIds": map[string]interface{}{"dingtalk": "012345"},
			},
			want: map[string]interface{}{
				"name":      "ops-oncall",
				"email":     contactLogMask,
				"phone":     contactLogMask,
				"phoneCode": contactLogMask,
				"lang":      "zh",
				"workspace": "default",
				"imUserIds": contactLogMask,
			},
		},
		{
			name: "cleared channels stay empty",
			value: map[string]interface{}{
				"name":      "ops-oncall",
				"email":     "",
				"phone":     "",
				"phoneCode": "",
			},
			want: map[string]interface{}{
				"name":      "ops-oncall",
				"email":     "",
				"phone":     "",
				"phoneCode": "",
			},
		},
		{
			name: "list response masks every entry",
			value: map[string]interface{}{
				"contacts": []interface{}{
					map[string]interface{}{"contactId": "c-1", "email": "one@example.com", "name": "one"},
					map[string]interface{}{"contactId": "c-2", "phone": "13800005678", "name": "two"},
				},
			},
			want: map[string]interface{}{
				"contacts": []interface{}{
					map[string]interface{}{"contactId": "c-1", "email": contactLogMask, "name": "one"},
					map[string]interface{}{"contactId": "c-2", "phone": contactLogMask, "name": "two"},
				},
			},
		},
		{
			name:  "slice of scalars",
			value: []interface{}{"a", "b"},
			want:  []interface{}{"a", "b"},
		},
		{
			name: "sensitive key nested under an ordinary key",
			value: map[string]interface{}{
				"metadata": map[string]interface{}{
					"email": "nested@example.com",
					"tag":   "v",
				},
			},
			want: map[string]interface{}{
				"metadata": map[string]interface{}{
					"email": contactLogMask,
					"tag":   "v",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, contactRedacted(tt.value))
		})
	}
}

func TestUnitCmsContactRedactedDoesNotMutateInput(t *testing.T) {
	value := map[string]interface{}{
		"email":  "oncall@example.com",
		"nested": map[string]interface{}{"phone": "13800001234"},
	}
	contactRedacted(value)
	assert.Equal(t, map[string]interface{}{
		"email":  "oncall@example.com",
		"nested": map[string]interface{}{"phone": "13800001234"},
	}, value)
}
