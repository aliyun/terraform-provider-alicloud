package esa

import (
	"context"
	"fmt"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnitEsaEdgeContainerAppImageSecretDiscoverCandidate(t *testing.T) {
	tests := []struct {
		name    string
		before  []map[string]interface{}
		after   []map[string]interface{}
		request [2]string
		want    string
		wantErr bool
	}{
		{
			name:    "unique new name",
			before:  []map[string]interface{}{},
			after:   []map[string]interface{}{esaImageSecretEntry("reg-1", "registry-a", "user-a")},
			request: [2]string{"registry-a", "user-a"},
			want:    "reg-1",
		},
		{
			name:    "same-second collision with existing name",
			before:  []map[string]interface{}{esaImageSecretEntry("reg-1", "registry-a", "user-a")},
			after:   []map[string]interface{}{esaImageSecretEntry("reg-1", "registry-a", "user-a"), esaImageSecretEntry("reg-1", "registry-b", "user-b")},
			request: [2]string{"registry-b", "user-b"},
			want:    "reg-1",
		},
		{
			name:    "duplicate identical occurrence added is ambiguous",
			before:  []map[string]interface{}{esaImageSecretEntry("reg-1", "registry-a", "user-a")},
			after:   []map[string]interface{}{esaImageSecretEntry("reg-1", "registry-a", "user-a"), esaImageSecretEntry("reg-1", "registry-a", "user-a")},
			request: [2]string{"registry-a", "user-a"},
			wantErr: true,
		},
		{
			name:    "unchanged list yields no candidate",
			before:  []map[string]interface{}{esaImageSecretEntry("reg-1", "registry-a", "user-a")},
			after:   []map[string]interface{}{esaImageSecretEntry("reg-1", "registry-a", "user-a")},
			request: [2]string{"registry-a", "user-a"},
		},
		{
			name:    "new occurrence with other identity cannot be attributed",
			before:  []map[string]interface{}{},
			after:   []map[string]interface{}{esaImageSecretEntry("reg-1", "registry-other", "user-other")},
			request: [2]string{"registry-a", "user-a"},
			wantErr: true,
		},
		{
			name:    "two distinct new names are ambiguous",
			before:  []map[string]interface{}{},
			after:   []map[string]interface{}{esaImageSecretEntry("reg-1", "registry-a", "user-a"), esaImageSecretEntry("reg-2", "registry-a", "user-a")},
			request: [2]string{"registry-a", "user-a"},
			wantErr: true,
		},
		{
			name:    "omitted registry and username cannot be attributed",
			before:  []map[string]interface{}{},
			after:   []map[string]interface{}{map[string]interface{}{"Name": "reg-1"}},
			request: [2]string{"registry-a", "user-a"},
			wantErr: true,
		},
		{
			name:    "new entry with matching registry but other username cannot be attributed",
			before:  []map[string]interface{}{},
			after:   []map[string]interface{}{esaImageSecretEntry("reg-1", "registry-a", "user-other")},
			request: [2]string{"registry-a", "user-a"},
			wantErr: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			known := edgeContainerAppImageSecretEntryCounts(tc.before)
			got, err := edgeContainerAppImageSecretDiscoverCandidate(tc.after, known, tc.request[0], tc.request[1])
			if tc.wantErr {
				if err == nil {
					t.Fatalf("discover candidate = %q without error, want error", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("discover candidate error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("discover candidate = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestUnitEsaEdgeContainerAppImageSecretSelect(t *testing.T) {
	items := []map[string]interface{}{
		esaImageSecretEntry("reg-1", "registry-a", "user-a"),
		esaImageSecretEntry("reg-1", "registry-b", "user-b"),
	}
	priorB := &edgeContainerAppImageSecretResourceModel{
		Registry: types.StringValue("registry-b"),
		Username: types.StringValue("user-b"),
	}
	item, found, ambiguous, unverifiable := edgeContainerAppImageSecretSelect(items, "reg-1", priorB)
	if !found || ambiguous || unverifiable || item == nil || item["Registry"] != "registry-b" || item["Username"] != "user-b" {
		t.Fatalf("select by registry/username = (%v, %v, %v, %v), want the registry-b entry", item, found, ambiguous, unverifiable)
	}

	priorMissing := &edgeContainerAppImageSecretResourceModel{
		Registry: types.StringValue("registry-c"),
		Username: types.StringValue("user-c"),
	}
	item, found, ambiguous, unverifiable = edgeContainerAppImageSecretSelect(items, "reg-1", priorMissing)
	if found || ambiguous || unverifiable || item != nil {
		t.Fatalf("select for absent identity = (%v, %v, %v, %v), want not found without binding a sibling", item, found, ambiguous, unverifiable)
	}

	priorUnqualified := &edgeContainerAppImageSecretResourceModel{
		Registry: types.StringNull(),
		Username: types.StringNull(),
	}
	item, found, ambiguous, unverifiable = edgeContainerAppImageSecretSelect(items, "reg-1", priorUnqualified)
	if found || !ambiguous || unverifiable || item != nil {
		t.Fatalf("select for unqualified shared name = (%v, %v, %v, %v), want ambiguous", item, found, ambiguous, unverifiable)
	}

	item, found, ambiguous, unverifiable = edgeContainerAppImageSecretSelect(items[:1], "reg-1", priorUnqualified)
	if !found || ambiguous || unverifiable || item == nil || item["Registry"] != "registry-a" {
		t.Fatalf("select for unqualified unique name = (%v, %v, %v, %v), want the sole entry", item, found, ambiguous, unverifiable)
	}

	omitted := []map[string]interface{}{map[string]interface{}{"Name": "reg-1"}}
	item, found, ambiguous, unverifiable = edgeContainerAppImageSecretSelect(omitted, "reg-1", priorB)
	if found || ambiguous || !unverifiable || item != nil {
		t.Fatalf("select for entry without registry/username = (%v, %v, %v, %v), want unverifiable", item, found, ambiguous, unverifiable)
	}

	partialMatch := []map[string]interface{}{map[string]interface{}{"Name": "reg-1", "Registry": "registry-b"}}
	item, found, ambiguous, unverifiable = edgeContainerAppImageSecretSelect(partialMatch, "reg-1", priorB)
	if !found || ambiguous || unverifiable || item == nil || item["Registry"] != "registry-b" {
		t.Fatalf("select for entry with omitted username = (%v, %v, %v, %v), want compatible match", item, found, ambiguous, unverifiable)
	}

	usernameOnly := []map[string]interface{}{map[string]interface{}{"Name": "reg-1", "Username": "user-b"}}
	item, found, ambiguous, unverifiable = edgeContainerAppImageSecretSelect(usernameOnly, "reg-1", priorB)
	if !found || ambiguous || unverifiable || item == nil || item["Username"] != "user-b" {
		t.Fatalf("select for entry with omitted registry = (%v, %v, %v, %v), want compatible match", item, found, ambiguous, unverifiable)
	}

	partialMismatch := []map[string]interface{}{map[string]interface{}{"Name": "reg-1", "Registry": "registry-other"}}
	item, found, ambiguous, unverifiable = edgeContainerAppImageSecretSelect(partialMismatch, "reg-1", priorB)
	if found || ambiguous || unverifiable || item != nil {
		t.Fatalf("select for entry with mismatched registry and omitted username = (%v, %v, %v, %v), want not found", item, found, ambiguous, unverifiable)
	}
}

func TestUnitEsaEdgeContainerAppImageSecretNameAudit(t *testing.T) {
	items := []map[string]interface{}{
		esaImageSecretEntry("reg-1", "registry-a", "user-a"),
		esaImageSecretEntry("reg-1", "registry-b", "user-b"),
		map[string]interface{}{"Name": "reg-2"},
	}
	sameName, compatible, unverifiable := edgeContainerAppImageSecretNameAudit(items, "reg-1", "registry-a", "user-a")
	if sameName != 2 || !compatible || unverifiable != 0 {
		t.Fatalf("audit reg-1 = (%d, %v, %d), want (2, true, 0)", sameName, compatible, unverifiable)
	}
	sameName, compatible, unverifiable = edgeContainerAppImageSecretNameAudit(items, "reg-2", "registry-a", "user-a")
	if sameName != 1 || compatible || unverifiable != 1 {
		t.Fatalf("audit reg-2 = (%d, %v, %d), want (1, false, 1)", sameName, compatible, unverifiable)
	}
	sameName, compatible, unverifiable = edgeContainerAppImageSecretNameAudit(items, "reg-9", "registry-a", "user-a")
	if sameName != 0 || compatible || unverifiable != 0 {
		t.Fatalf("audit reg-9 = (%d, %v, %d), want (0, false, 0)", sameName, compatible, unverifiable)
	}
}

func TestUnitEsaEdgeContainerAppImageSecretOccurrenceListed(t *testing.T) {
	items := []map[string]interface{}{
		esaImageSecretEntry("reg-1", "registry-a", "user-a"),
		esaImageSecretEntry("reg-1", "registry-b", "user-b"),
	}
	tests := []struct {
		name     string
		items    []map[string]interface{}
		registry string
		username string
		want     bool
	}{
		{name: "matching identity", items: items, registry: "registry-b", username: "user-b", want: true},
		{name: "other identity only", items: items[:1], registry: "registry-b", username: "user-b", want: false},
		{name: "matching registry other username", items: items, registry: "registry-a", username: "user-b", want: false},
		{name: "unknown identity falls back to name", items: items, registry: "", username: "", want: true},
		{name: "name absent", items: []map[string]interface{}{esaImageSecretEntry("reg-2", "registry-a", "user-a")}, registry: "registry-a", username: "user-a", want: false},
		{name: "matching registry with omitted username is evidence", items: []map[string]interface{}{map[string]interface{}{"Name": "reg-1", "Registry": "registry-b"}}, registry: "registry-b", username: "user-b", want: true},
		{name: "matching username with omitted registry is evidence", items: []map[string]interface{}{map[string]interface{}{"Name": "reg-1", "Username": "user-b"}}, registry: "registry-b", username: "user-b", want: true},
		{name: "omitted identity cannot prove the occurrence", items: []map[string]interface{}{map[string]interface{}{"Name": "reg-1"}}, registry: "registry-b", username: "user-b", want: false},
		{name: "mismatched registry still contradicts", items: []map[string]interface{}{map[string]interface{}{"Name": "reg-1", "Registry": "registry-other"}}, registry: "registry-b", username: "user-b", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := edgeContainerAppImageSecretOccurrenceListed(tc.items, "reg-1", tc.registry, tc.username); got != tc.want {
				t.Fatalf("occurrence listed = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestUnitEsaEdgeContainerAppImageSecretResolveByIdentity(t *testing.T) {
	items := []map[string]interface{}{
		esaImageSecretEntry("reg-1", "registry-a", "user-a"),
		esaImageSecretEntry("reg-2", "registry-b", "user-b"),
	}
	item, found, err := edgeContainerAppImageSecretResolveByIdentity(items, "registry-b", "user-b")
	if err != nil || !found || item == nil || item["Name"] != "reg-2" {
		t.Fatalf("resolve by identity = (%v, %v, %v), want reg-2", item, found, err)
	}

	item, found, err = edgeContainerAppImageSecretResolveByIdentity(items, "registry-c", "user-c")
	if err != nil || found || item != nil {
		t.Fatalf("resolve absent identity = (%v, %v, %v), want not found", item, found, err)
	}

	duplicated := []map[string]interface{}{items[0], items[0]}
	_, found, err = edgeContainerAppImageSecretResolveByIdentity(duplicated, "registry-a", "user-a")
	if err == nil || found {
		t.Fatalf("resolve duplicated identity = (%v, %v), want ambiguous error", found, err)
	}

	_, _, err = edgeContainerAppImageSecretResolveByIdentity(items, "", "")
	if err == nil {
		t.Fatalf("resolve empty identity succeeded, want error")
	}
}

func TestUnitEsaEdgeContainerAppImageSecretListEntries(t *testing.T) {
	items, err := edgeContainerAppImageSecretListEntries(map[string]interface{}{
		"ImageSecretList": []interface{}{
			map[string]interface{}{"Name": "reg-1", "Registry": "registry-a", "Username": "user-a"},
		},
	}, "app-1")
	if err != nil || len(items) != 1 || items[0]["Name"] != "reg-1" {
		t.Fatalf("valid list entries = (%v, %v), want one entry", items, err)
	}

	empty, err := edgeContainerAppImageSecretListEntries(map[string]interface{}{"ImageSecretList": []interface{}{}}, "app-1")
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty list entries = (%v, %v), want none", empty, err)
	}

	invalid := []struct {
		name     string
		response map[string]interface{}
	}{
		{name: "missing list", response: map[string]interface{}{}},
		{name: "wrong list type", response: map[string]interface{}{"ImageSecretList": "reg-1"}},
		{name: "non object entry", response: map[string]interface{}{"ImageSecretList": []interface{}{"reg-1"}}},
		{name: "missing name", response: map[string]interface{}{"ImageSecretList": []interface{}{map[string]interface{}{"Registry": "registry-a"}}}},
		{name: "empty name", response: map[string]interface{}{"ImageSecretList": []interface{}{map[string]interface{}{"Name": ""}}}},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := edgeContainerAppImageSecretListEntries(tc.response, "app-1"); err == nil {
				t.Fatalf("list entries(%s) succeeded, want error", tc.name)
			}
		})
	}
}

func TestUnitEsaEdgeContainerAppImageSecretIdParts(t *testing.T) {
	appId, name, err := edgeContainerAppImageSecretIdParts("app-123:reg-456")
	if err != nil || appId != "app-123" || name != "reg-456" {
		t.Fatalf("id parts = (%q, %q, %v), want (app-123, reg-456)", appId, name, err)
	}
	appId, name, err = edgeContainerAppImageSecretIdParts("app-123:")
	if err != nil || appId != "app-123" || name != "" {
		t.Fatalf("unresolved id parts = (%q, %q, %v), want (app-123, empty)", appId, name, err)
	}
	for _, id := range []string{"app-123", ":reg-456", ""} {
		if _, _, err := edgeContainerAppImageSecretIdParts(id); err == nil {
			t.Fatalf("id parts(%q) succeeded, want error", id)
		}
	}
}

func TestUnitEsaEdgeContainerAppImageSecretImportParts(t *testing.T) {
	tests := []struct {
		name         string
		id           string
		wantAppId    string
		wantName     string
		wantRegistry string
		wantUsername string
		wantErr      bool
	}{
		{name: "app and name", id: "app-123:reg-456", wantAppId: "app-123", wantName: "reg-456"},
		{name: "app name and registry", id: "app-123:reg-456:registry-vpc.cn-hangzhou.aliyuncs.com", wantAppId: "app-123", wantName: "reg-456", wantRegistry: "registry-vpc.cn-hangzhou.aliyuncs.com"},
		{name: "registry with port keeps colons", id: "app-123:reg-456:registry.example.com:5000", wantAppId: "app-123", wantName: "reg-456", wantRegistry: "registry.example.com:5000"},
		{name: "bracketed IPv6 registry keeps colons", id: "app-123:reg-456:[::1]:5000", wantAppId: "app-123", wantName: "reg-456", wantRegistry: "[::1]:5000"},
		{name: "registry and username disambiguator", id: "app-123:reg-456:registry.example.com:5000#admin", wantAppId: "app-123", wantName: "reg-456", wantRegistry: "registry.example.com:5000", wantUsername: "admin"},
		{name: "missing name", id: "app-123:", wantErr: true},
		{name: "missing app", id: ":reg-456", wantErr: true},
		{name: "empty registry", id: "app-123:reg-456:", wantErr: true},
		{name: "registry remainder accepts colons", id: "app-123:reg-456:registry:extra", wantAppId: "app-123", wantName: "reg-456", wantRegistry: "registry:extra"},
		{name: "empty username after hash", id: "app-123:reg-456:registry#", wantErr: true},
		{name: "no separator", id: "app-123", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			appId, name, registry, username, err := edgeContainerAppImageSecretImportParts(tc.id)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("import parts(%q) succeeded with (%q, %q, %q, %q), want error", tc.id, appId, name, registry, username)
				}
				return
			}
			if err != nil {
				t.Fatalf("import parts(%q) error: %v", tc.id, err)
			}
			if appId != tc.wantAppId || name != tc.wantName || registry != tc.wantRegistry || username != tc.wantUsername {
				t.Fatalf("import parts(%q) = (%q, %q, %q, %q), want (%q, %q, %q, %q)", tc.id, appId, name, registry, username, tc.wantAppId, tc.wantName, tc.wantRegistry, tc.wantUsername)
			}
		})
	}
}

func TestUnitEsaEdgeContainerAppImageSecretCreateRejected(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "rejected sentinel", err: fmt.Errorf("%w: status 400", tfclient.ErrRpcRejectedResponse), want: true},
		{name: "not sent sentinel", err: fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, context.DeadlineExceeded), want: true},
		{name: "decoded 4xx", err: &tea.SDKError{StatusCode: tea.Int(417), Code: tea.String("config already exist")}, want: true},
		{name: "decoded transient 400 InternalException reconciles instead of definite rejection", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InternalException")}, want: false},
		{name: "decoded contract transient 400 InternalError reconciles instead of definite rejection", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InternalError")}, want: false},
		{name: "decoded 2xx business verdict", err: &tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("InvalidParameter"), Message: tea.String("bad parameter")}, want: true},
		{name: "decoded 5xx", err: &tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("InternalError")}, want: false},
		{name: "decoded code without status", err: &tea.SDKError{Code: tea.String("InvalidParameter")}, want: true},
		{name: "plain transport error", err: fmt.Errorf("connection reset"), want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := edgeContainerAppImageSecretCreateRejected(tc.err); got != tc.want {
				t.Fatalf("create rejected = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestUnitEsaEdgeContainerAppImageSecretBusyRejection(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "400 exact busy code", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InternalException")}, want: true},
		{name: "400 contract InternalError is handled by the transient policy, not the busy predicate", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InternalError")}, want: false},
		{name: "500 contract InternalError stays server 5xx", err: &tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("InternalError")}, want: false},
		{name: "400 exact dialect busy code", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("SystemBusy")}, want: true},
		{name: "2xx business verdict busy code", err: &tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("SystemBusy"), Message: tea.String("busy")}, want: true},
		{name: "400 other code", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InvalidParameter")}, want: false},
		{name: "400 prefix of busy code is not exact", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("SystemBusy.Extra")}, want: false},
		{name: "400 data substring is not a code", err: &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("Other"), Data: tea.String("InternalException")}, want: false},
		{name: "500 busy code stays server 5xx", err: &tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("InternalException")}, want: false},
		{name: "redirect is not a busy rejection", err: &tea.SDKError{StatusCode: tea.Int(302), Code: tea.String("SystemBusy")}, want: false},
		{name: "no status is not a busy rejection", err: &tea.SDKError{Code: tea.String("InternalException")}, want: false},
		{name: "plain transport error", err: fmt.Errorf("connection reset"), want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := edgeContainerAppImageSecretBusyRejection(tc.err); got != tc.want {
				t.Fatalf("busy rejection = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestUnitEsaEdgeContainerAppImageSecretRetryPolicy(t *testing.T) {
	transient := &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InternalError"), Message: tea.String("code: 400, An internal exception occurred, please try again later. request id: x")}
	policy := edgeContainerAppImageSecretRetryPolicy(helper.NonIdempotentWritePolicy(), 1)
	if !policy.ExtraRetryable(transient) {
		t.Fatalf("first transient 400 InternalError was not accepted for retry")
	}
	if policy.ExtraRetryable(transient) {
		t.Fatalf("transient 400 InternalError was accepted beyond the bounded retry count")
	}
	if edgeContainerAppImageSecretRetryPolicy(helper.NonIdempotentWritePolicy(), 0).ExtraRetryable(transient) {
		t.Fatalf("non-idempotent create policy must not retry contract transient 400 InternalError")
	}
	if policy.ExtraRetryable(&tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InternalError"), Message: tea.String("code: 400, Specified parameter is not valid.")}) {
		t.Fatalf("400 InternalError without the transient hint must not be retried")
	}
	if policy.ExtraRetryable(&tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("InternalError"), Message: tea.String("please try again later")}) {
		t.Fatalf("500 InternalError must stay on the standard Server5xx budget")
	}
	if !policy.ExtraRetryable(&tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("SystemBusy")}) {
		t.Fatalf("dialect busy code was not accepted for retry")
	}
	if policy.ExtraRetryable(&tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InvalidParameter")}) {
		t.Fatalf("non-transient 400 was accepted for retry")
	}
}

func esaImageSecretEntry(name, registry, username string) map[string]interface{} {
	item := map[string]interface{}{"Name": name}
	if registry != "" {
		item["Registry"] = registry
	}
	if username != "" {
		item["Username"] = username
	}
	return item
}
