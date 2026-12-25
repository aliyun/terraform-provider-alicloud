package threatdetection

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnitWebLockBindExclusiveParamRoundTrip(t *testing.T) {
	for _, value := range []string{"/opt/exclude", "/data/a.log"} {
		encoded := webLockBindEncodeListParam(value)
		decoded := webLockBindDecodeListParam(encoded)
		if decoded.IsNull() || decoded.ValueString() != value {
			t.Fatalf("round trip %q -> %q -> %v", value, encoded, decoded)
		}
	}
	// Multiple comma-separated paths must stay separate JSON array elements so
	// the rebuild keeps the two exclusion paths instead of sending one literal
	// path containing a comma (F-05).
	multi := "/srv/a,/srv/b"
	encoded := webLockBindEncodeListParam(multi)
	if encoded != `["/srv/a","/srv/b"]` {
		t.Fatalf("multi path encoded to %q", encoded)
	}
	decoded := webLockBindDecodeListParam(encoded)
	if decoded.IsNull() || decoded.ValueString() != multi {
		t.Fatalf("multi path round trip %q -> %q -> %v", multi, encoded, decoded)
	}
	if got := webLockBindDecodeListParam(`["/srv/a","/srv/b"]`); got.IsNull() || got.ValueString() != multi {
		t.Fatalf("remote array decoded to %v, want %q", got, multi)
	}
	if got := webLockBindEncodeListParam(" /a , /b "); got != `["/a","/b"]` {
		t.Fatalf("whitespace normalized encode = %q", got)
	}
	if got := webLockBindDecodeListParam("/opt/exclude").ValueString(); got != "/opt/exclude" {
		t.Fatalf("plain response decoded to %q", got)
	}
	if got := webLockBindDecodeListParam(nil); !got.IsNull() {
		t.Fatalf("nil response should decode to null, got %v", got)
	}
	if got := webLockBindDecodeListParam("[]"); !got.IsNull() {
		t.Fatalf("empty array should decode to null, got %v", got)
	}
	if got := webLockBindEncodeListParam(""); got != "" {
		t.Fatalf("empty value encoded to %q", got)
	}
}

func TestUnitWebLockBindConfigMatchesPlan(t *testing.T) {
	plan := webLockBindResourceModel{
		Dir:               types.StringValue("/opt/tmp"),
		Mode:              types.StringValue("blacklist"),
		DefenceMode:       types.StringValue("block"),
		LocalBackupDir:    types.StringValue("/usr/local/aegis/bak"),
		ExclusiveDir:      types.StringValue("/opt/exclude"),
		ExclusiveFile:     types.StringValue("/opt/exclude/exclude.log"),
		ExclusiveFileType: types.StringValue("jpg;gif;png"),
	}
	remote := map[string]interface{}{
		"Dir":               "/opt/tmp/",
		"Mode":              "blacklist",
		"DefenceMode":       "block",
		"LocalBackupDir":    "/usr/local/aegis/bak",
		"ExclusiveDir":      `["/opt/exclude"]`,
		"ExclusiveFile":     `["/opt/exclude/exclude.log"]`,
		"ExclusiveFileType": "jpg;gif;png",
	}
	if !webLockBindConfigMatchesPlan(remote, plan) {
		t.Fatalf("matching configuration must be accepted for adoption")
	}
	remote["DefenceMode"] = "audit"
	if webLockBindConfigMatchesPlan(remote, plan) {
		t.Fatalf("differing configuration must not be adopted")
	}
}

func TestUnitWebLockBindSelectorFromModel(t *testing.T) {
	state := webLockBindResourceModel{
		Dir:               types.StringValue("/opt/tmp/"),
		Mode:              types.StringValue("blacklist"),
		DefenceMode:       types.StringValue("block"),
		LocalBackupDir:    types.StringValue("/usr/local/aegis/bak"),
		ExclusiveDir:      types.StringValue("/opt/exclude"),
		ExclusiveFile:     types.StringValue("/opt/exclude/exclude.log"),
		ExclusiveFileType: types.StringValue("jpg;gif;png"),
		Status:            types.StringValue("on"),
	}
	selector := webLockBindSelectorFromModel(state)
	if selector.Dir != "/opt/tmp/" || selector.Mode != "blacklist" || selector.ExclusiveDir != "/opt/exclude" || selector.Status != "on" {
		t.Fatalf("unexpected selector %+v", selector)
	}
}

func TestUnitWebLockBindStateDirNormalized(t *testing.T) {
	model := webLockBindState(map[string]interface{}{
		"Uuid": "u1",
		"Dir":  "/tmp/",
	})
	if model.Dir.IsNull() || model.Dir.ValueString() != "/tmp" {
		t.Fatalf("state dir = %v, want /tmp", model.Dir)
	}
	if model.Uuid.IsNull() || model.Uuid.ValueString() != "u1" {
		t.Fatalf("state uuid = %v, want u1", model.Uuid)
	}
}
