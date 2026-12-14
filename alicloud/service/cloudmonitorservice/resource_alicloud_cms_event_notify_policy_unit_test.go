package cloudmonitorservice

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestUnitCmsEventNotifyPolicyID covers the composite ID parsing of
// alicloud_cms_event_notify_policy. The server generates the uuid without
// colons, so the first colon separates the parts and a workspace that itself
// contains colons (the service accepts names such as team:prod) must survive
// parsing whole: refresh, update and delete would otherwise locate the wrong
// object or fail with "Expected parts' length 2".
func TestUnitCmsEventNotifyPolicyID(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		wantUUID  string
		wantSpace string
		wantErr   bool
	}{
		{
			name:      "plain workspace",
			id:        "0b14d5a9-4f8c-4a7f-9d2e-2d383cf6612a:default",
			wantUUID:  "0b14d5a9-4f8c-4a7f-9d2e-2d383cf6612a",
			wantSpace: "default",
		},
		{
			name:      "workspace with one colon",
			id:        "0b14d5a9-4f8c-4a7f-9d2e-2d383cf6612a:team:prod",
			wantUUID:  "0b14d5a9-4f8c-4a7f-9d2e-2d383cf6612a",
			wantSpace: "team:prod",
		},
		{
			name:      "workspace with several colons",
			id:        "0b14d5a9:cn:hangzhou:ops",
			wantUUID:  "0b14d5a9",
			wantSpace: "cn:hangzhou:ops",
		},
		{
			name:      "empty workspace keeps legacy two-part shape",
			id:        "0b14d5a9:",
			wantUUID:  "0b14d5a9",
			wantSpace: "",
		},
		{
			name:      "separator only keeps legacy two-part shape",
			id:        ":",
			wantUUID:  "",
			wantSpace: "",
		},
		{
			name:    "missing separator",
			id:      "0b14d5a9",
			wantErr: true,
		},
		{
			name:    "empty id",
			id:      "",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotUUID, gotSpace, err := eventNotifyPolicyID(tt.id)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "Expected parts' length 2")
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.wantUUID, gotUUID)
			assert.Equal(t, tt.wantSpace, gotSpace)
		})
	}
}

// TestUnitCmsEventNotifyPolicyIDRoundTrip pins the pairing between the ID the
// resource writes at create time (fmt.Sprintf("%v:%v", uuid, workspace)) and
// the parser every read, update and delete uses: whatever workspace the
// service returns must parse back without shifting the object identity.
func TestUnitCmsEventNotifyPolicyIDRoundTrip(t *testing.T) {
	workspaces := []string{"default", "team:prod", "cn:hangzhou:ops:tier-2"}
	uuid := "0b14d5a9-4f8c-4a7f-9d2e-2d383cf6612a"
	for _, workspace := range workspaces {
		id := fmt.Sprintf("%v:%v", uuid, workspace)
		gotUUID, gotSpace, err := eventNotifyPolicyID(id)
		assert.NoError(t, err)
		assert.Equal(t, uuid, gotUUID)
		assert.Equal(t, workspace, gotSpace)
	}
}
