package threatdetection

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
)

func TestUnitWebLockBindNormalizeDir(t *testing.T) {
	cases := map[string]string{
		"/data":       "/data",
		"/data/":      "/data",
		"/data//":     "/data",
		"/":           "/",
		" /a/ , /b/ ": "/a,/b",
		"/a,/b/":      "/a,/b",
		"":            "",
	}
	for input, want := range cases {
		if got := webLockBindNormalizeDir(input); got != want {
			t.Fatalf("webLockBindNormalizeDir(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestUnitWebLockBindSelectConfigMatchesDir(t *testing.T) {
	configs := []map[string]interface{}{
		{"Id": "11", "Uuid": "u1", "Dir": "/opt/a/"},
		{"Id": "12", "Uuid": "u1", "Dir": "/opt/b/"},
	}
	target, err := webLockBindSelectConfig(configs, "u1", webLockBindConfigSelector{Dir: "/opt/b"})
	if err != nil {
		t.Fatalf("select by dir returned error: %v", err)
	}
	if target == nil || target["Id"] != "12" {
		t.Fatalf("select by dir picked %v, want Id 12", target)
	}
	missing, err := webLockBindSelectConfig(configs, "u1", webLockBindConfigSelector{Dir: "/opt/c"})
	if err != nil || missing != nil {
		t.Fatalf("non-matching dir should select nothing, got %v, %v", missing, err)
	}
	if _, err := webLockBindSelectConfig(configs, "u1", webLockBindConfigSelector{}); err == nil {
		t.Fatalf("ambiguous select without dir should fail")
	}
	single, err := webLockBindSelectConfig(configs[:1], "u1", webLockBindConfigSelector{})
	if err != nil || single == nil || single["Id"] != "11" {
		t.Fatalf("single config without dir should be selected, got %v, %v", single, err)
	}
	if none, err := webLockBindSelectConfig(nil, "u1", webLockBindConfigSelector{Dir: "/opt/a"}); err != nil || none != nil {
		t.Fatalf("empty config list should select nothing, got %v, %v", none, err)
	}
}

func TestUnitWebLockBindSelectConfigDisambiguatesSameDir(t *testing.T) {
	configs := []map[string]interface{}{
		{"Id": "21", "Uuid": "u1", "Dir": "/opt/a/", "Mode": "blacklist", "DefenceMode": "block", "LocalBackupDir": "/bak", "ExclusiveDir": `["/opt/ex"]`},
		{"Id": "22", "Uuid": "u1", "Dir": "/opt/a/", "Mode": "blacklist", "DefenceMode": "audit", "LocalBackupDir": "/bak", "ExclusiveDir": `["/opt/ex"]`},
	}
	oldSelector := webLockBindConfigSelector{Dir: "/opt/a", Mode: "blacklist", DefenceMode: "block", LocalBackupDir: "/bak", ExclusiveDir: "/opt/ex"}
	target, err := webLockBindSelectConfig(configs, "u1", oldSelector)
	if err != nil {
		t.Fatalf("disambiguation returned error: %v", err)
	}
	if target == nil || target["Id"] != "21" {
		t.Fatalf("old selector picked %v, want Id 21", target)
	}
	newSelector := oldSelector
	newSelector.DefenceMode = "audit"
	target, err = webLockBindSelectConfig(configs, "u1", newSelector)
	if err != nil || target == nil || target["Id"] != "22" {
		t.Fatalf("new selector picked %v, %v; want Id 22", target, err)
	}
	unknownSelector := oldSelector
	unknownSelector.DefenceMode = "other"
	if _, err := webLockBindSelectConfig(configs, "u1", unknownSelector); err == nil {
		t.Fatalf("same-dir configurations without a matching attribute set must fail instead of deleting an arbitrary one")
	}
	duplicated := []map[string]interface{}{
		{"Id": "31", "Uuid": "u1", "Dir": "/opt/a/", "Mode": "blacklist", "DefenceMode": "block", "LocalBackupDir": "/bak"},
		{"Id": "32", "Uuid": "u1", "Dir": "/opt/a/", "Mode": "blacklist", "DefenceMode": "block", "LocalBackupDir": "/bak"},
	}
	withoutExclusive := webLockBindConfigSelector{Dir: "/opt/a", Mode: "blacklist", DefenceMode: "block", LocalBackupDir: "/bak"}
	if _, err := webLockBindSelectConfig(duplicated, "u1", withoutExclusive); err == nil {
		t.Fatalf("two identical configurations in state must be rejected as ambiguous")
	}
}

func TestUnitWebLockBindConfigPresent(t *testing.T) {
	target := map[string]interface{}{"Id": "12", "Dir": "/opt/b/"}
	if !webLockBindConfigPresent([]map[string]interface{}{{"Id": "12", "Dir": "/opt/x"}}, target) {
		t.Fatalf("matching Id should be reported present")
	}
	if webLockBindConfigPresent([]map[string]interface{}{{"Id": "99", "Dir": "/opt/b"}}, target) {
		t.Fatalf("a different Id sharing the directory must not be reported present for the removed configuration")
	}
	dirOnly := map[string]interface{}{"Dir": "/opt/b/"}
	if !webLockBindConfigPresent([]map[string]interface{}{{"Id": "99", "Dir": "/opt/b"}}, dirOnly) {
		t.Fatalf("matching normalized Dir should be reported present when the target has no Id")
	}
	if webLockBindConfigPresent([]map[string]interface{}{{"Id": "99", "Dir": "/opt/c/"}}, dirOnly) {
		t.Fatalf("other config must not be reported present")
	}
}

func TestUnitWebLockBindShouldRestoreProtection(t *testing.T) {
	target := map[string]interface{}{"Id": "12", "Dir": "/opt/b/"}
	other := map[string]interface{}{"Id": "13", "Dir": "/opt/c/"}
	cases := []struct {
		name      string
		remaining []map[string]interface{}
		want      bool
	}{
		{"last-config-deleted", nil, false},
		{"empty-list", []map[string]interface{}{}, false},
		{"other-config-remains", []map[string]interface{}{other}, true},
		{"target-still-listed", []map[string]interface{}{target}, true},
	}
	for _, c := range cases {
		if got := webLockBindShouldRestoreProtection(c.remaining); got != c.want {
			t.Fatalf("%s: shouldRestore=%v want %v", c.name, got, c.want)
		}
	}

	cause := fmt.Errorf("cleanup list failed")
	restoreCalls := 0
	err := webLockBindRestoreProtectionAfterDeleteFailure(true, cause, func() error {
		restoreCalls++
		return fmt.Errorf("restore failed")
	})
	if restoreCalls != 1 || !strings.Contains(fmt.Sprint(err), "cleanup list failed") || !strings.Contains(fmt.Sprint(err), "restore failed") {
		t.Fatalf("temporary-disable failure must restore and merge both errors, calls=%d err=%v", restoreCalls, err)
	}
	if got := webLockBindRestoreProtectionAfterDeleteFailure(true, cause, func() error { return nil }); got != cause {
		t.Fatalf("successful restore must return the original failure, got %v", got)
	}
	if got := webLockBindRestoreProtectionAfterDeleteFailure(false, cause, func() error {
		t.Fatalf("restore must not run when protection was not originally on")
		return nil
	}); got != cause {
		t.Fatalf("originally-off failure changed: %v", got)
	}
}

func TestUnitWebLockBindConfigID(t *testing.T) {
	for _, raw := range []interface{}{"12", float64(12), 12} {
		got, err := webLockBindConfigID(map[string]interface{}{"Id": raw})
		if err != nil {
			t.Fatalf("config Id %v returned error: %v", raw, err)
		}
		if got != int64(12) {
			t.Fatalf("config Id %v parsed to %v, want 12", raw, got)
		}
	}
	if _, err := webLockBindConfigID(map[string]interface{}{}); err == nil {
		t.Fatalf("missing Id should fail")
	}
	if _, err := webLockBindConfigID(map[string]interface{}{"Id": ""}); err == nil {
		t.Fatalf("empty Id should fail")
	}
}

func TestUnitWebLockBindValueString(t *testing.T) {
	if got := webLockBindValueString(nil); got != "" {
		t.Fatalf("nil value string = %q", got)
	}
	if got := webLockBindValueString(" on "); got != "on" {
		t.Fatalf("trimmed value string = %q", got)
	}
}

func TestUnitWebLockBindErrorCodeExactMatch(t *testing.T) {
	stillOn := errs.WrapErrorf(&tea.SDKError{
		Code:       tea.String("StillOn"),
		StatusCode: tea.Int(400),
		Message:    tea.String("code: 400, Still switched on."),
	}, "Resource %s ModifyWebLockDeleteConfig Failed!!! %s", "u1", "sdk")
	if !webLockBindIsProtectionOnError(stillOn) {
		t.Fatalf("exact StillOn code should match")
	}
	// F-07: a different code that is a prefix of StillOn, or text/data that
	// merely mentions StillOn, must not be classified as the business code.
	prefix := &tea.SDKError{
		Code:       tea.String("Still"),
		StatusCode: tea.Int(400),
		Message:    tea.String("code: 400, other"),
	}
	if webLockBindIsProtectionOnError(prefix) {
		t.Fatalf("prefix code Still must not match StillOn")
	}
	messageText := &tea.SDKError{
		Code:       tea.String("NoPermission"),
		StatusCode: tea.Int(403),
		Message:    tea.String("StillOn is mentioned in the message"),
	}
	if webLockBindIsProtectionOnError(messageText) {
		t.Fatalf("message text must not match StillOn")
	}
	dataText := &tea.SDKError{
		Code:       tea.String("InternalError"),
		StatusCode: tea.Int(500),
		Message:    tea.String("code: 500, failed"),
		Data:       tea.String(`{"detail":"StillOn"}`),
	}
	if webLockBindIsProtectionOnError(dataText) {
		t.Fatalf("data text must not match StillOn")
	}
	if !webLockBindIsLastConfigError(&tea.SDKError{Code: tea.String("DefenceAtLeastOneConfig")}) {
		t.Fatalf("exact DefenceAtLeastOneConfig code should match")
	}
	if !webLockBindIsBindingExistsError(&tea.SDKError{Code: tea.String("BindDataExist")}) {
		t.Fatalf("exact BindDataExist code should match")
	}
	if webLockBindIsBindingExistsError(&tea.SDKError{Code: tea.String("BindDataExistX")}) {
		t.Fatalf("suffixed BindDataExist code must not match")
	}
	if !webLockBindIsInvalidBindError(&tea.SDKError{Code: tea.String("InvalidBind")}) {
		t.Fatalf("exact InvalidBind code should match")
	}
	if webLockBindHasErrorCode(&tea.SDKError{Code: tea.String("DefenceAtLeastOneConfigX")}, "DefenceAtLeastOneConfig") {
		t.Fatalf("suffixed code must not match")
	}
}

func TestUnitWebLockBindStartOutcomeUnknown(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"sdk-400", &tea.SDKError{Code: tea.String("IllegalParam"), StatusCode: tea.Int(400)}, false},
		{"needbuy-400-reconciled", &tea.SDKError{Code: tea.String("NeedBuy"), StatusCode: tea.Int(400)}, true},
		{"needbuy-lowercase-not-reconciled", &tea.SDKError{Code: tea.String("needbuy"), StatusCode: tea.Int(400)}, false},
		{"needbuy-suffix-not-reconciled", &tea.SDKError{Code: tea.String("NeedBuyX"), StatusCode: tea.Int(400)}, false},
		{"needbuy-200-reconciled", &tea.SDKError{Code: tea.String("NeedBuy"), StatusCode: tea.Int(200)}, true},
		{"sdk-200-business", &tea.SDKError{Code: tea.String("AlreadyExists"), StatusCode: tea.Int(200)}, false},
		{"sdk-200-internal-error", &tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(200)}, true},
		{"sdk-200-code-500-message", &tea.SDKError{Code: tea.String("Unknown"), StatusCode: tea.Int(200), Message: tea.String("code: 500, backend failure")}, true},
		{"sdk-500", &tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(500)}, true},
		{"sdk-503", &tea.SDKError{Code: tea.String("ServiceUnavailable"), StatusCode: tea.Int(503)}, true},
		{"not-sent", fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, context.Canceled), false},
		{"rejected", fmt.Errorf("%w: status 403", tfclient.ErrRpcRejectedResponse), false},
		{"unreadable", &tfclient.UnreadableResponseError{StatusCode: 502, Cause: fmt.Errorf("%w: status 502", tfclient.ErrUnreadableResponse)}, true},
		{"deadline", context.DeadlineExceeded, true},
		{"wrapped-sdk-400", errs.WrapErrorf(&tea.SDKError{Code: tea.String("NoPermission"), StatusCode: tea.Int(403)}, "Resource %s Failed", "u1"), false},
		{"wrapped-sdk-500", errs.WrapErrorf(&tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(500)}, "Resource %s Failed", "u1"), true},
		{"plain-error", fmt.Errorf("boom"), false},
	}
	for _, c := range cases {
		if got := webLockBindStartOutcomeUnknown(c.err); got != c.want {
			t.Fatalf("%s: outcome unknown = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestUnitWebLockBindListConfigsCompleteRead(t *testing.T) {
	config := func(id, dir string) map[string]interface{} {
		return map[string]interface{}{"Id": id, "Uuid": "u1", "Dir": dir}
	}
	assertNoPagingParams := func(request map[string]interface{}) {
		if _, ok := request["CurrentPage"]; ok {
			t.Fatalf("request must not send undeclared CurrentPage: %v", request)
		}
		if _, ok := request["PageSize"]; ok {
			t.Fatalf("request must not send undeclared PageSize: %v", request)
		}
	}

	calls := 0
	singlePage := func(action string, request map[string]interface{}) (map[string]interface{}, error) {
		calls++
		assertNoPagingParams(request)
		return map[string]interface{}{
			"TotalCount": float64(1),
			"ConfigList": []interface{}{config("1", "/a/")},
		}, nil
	}
	got, err := listWebLockConfigs("u1", singlePage)
	if err != nil || len(got) != 1 || calls != 1 {
		t.Fatalf("single page: got %d configs, %d calls, err %v", len(got), calls, err)
	}

	twoConfigs := func(action string, request map[string]interface{}) (map[string]interface{}, error) {
		assertNoPagingParams(request)
		return map[string]interface{}{
			"TotalCount": float64(2),
			"ConfigList": []interface{}{config("1", "/a/"), config("2", "/b/")},
		}, nil
	}
	got, err = listWebLockConfigs("u1", twoConfigs)
	if err != nil || len(got) != 2 {
		t.Fatalf("two configs: got %d configs, err %v", len(got), err)
	}

	truncated := func(action string, request map[string]interface{}) (map[string]interface{}, error) {
		assertNoPagingParams(request)
		return map[string]interface{}{
			"TotalCount": float64(3),
			"ConfigList": []interface{}{config("1", "/a/")},
		}, nil
	}
	if _, err := listWebLockConfigs("u1", truncated); err == nil {
		t.Fatalf("a truncated response must return an error instead of silently accepting the partial set")
	}
}

func TestUnitWebLockBindTotalCount(t *testing.T) {
	cases := []struct {
		raw  map[string]interface{}
		want int
	}{
		{map[string]interface{}{"TotalCount": float64(3)}, 3},
		{map[string]interface{}{"TotalCount": int64(2)}, 2},
		{map[string]interface{}{"TotalCount": "4"}, 4},
		{map[string]interface{}{"TotalCount": float64(2.5)}, 0},
		{map[string]interface{}{}, 0},
	}
	for _, c := range cases {
		if got := webLockBindTotalCount(c.raw); got != c.want {
			t.Fatalf("totalCount(%v) = %d, want %d", c.raw, got, c.want)
		}
	}
}

type webLockBindRpcScript struct {
	bindStatus   string
	configs      []map[string]interface{}
	deleteErrors []error
	listErrors   map[int]error
	unbindErr    error
	restoreErr   error

	listCalls    int
	deleteCalls  int
	statusWrites []string
	deletedIDs   []string
	unbindCalls  int
}

func (s *webLockBindRpcScript) rpc(action string, request map[string]interface{}) (map[string]interface{}, error) {
	switch action {
	case "DescribeWebLockBindList":
		if s.bindStatus == "" {
			return map[string]interface{}{"TotalCount": 0, "BindList": []interface{}{}}, nil
		}
		return map[string]interface{}{"TotalCount": 1, "BindList": []interface{}{map[string]interface{}{"Uuid": "u1", "Status": s.bindStatus}}}, nil
	case "DescribeWebLockConfigList":
		index := s.listCalls
		s.listCalls++
		if err, ok := s.listErrors[index]; ok {
			return nil, err
		}
		items := make([]interface{}, 0, len(s.configs))
		for _, config := range s.configs {
			items = append(items, config)
		}
		return map[string]interface{}{"TotalCount": len(items), "ConfigList": items}, nil
	case "ModifyWebLockStatus":
		status := fmt.Sprint(request["Status"])
		s.statusWrites = append(s.statusWrites, status)
		if status == "on" && s.restoreErr != nil {
			return nil, s.restoreErr
		}
		s.bindStatus = status
		return map[string]interface{}{}, nil
	case "ModifyWebLockDeleteConfig":
		index := s.deleteCalls
		s.deleteCalls++
		id := fmt.Sprint(request["Id"])
		s.deletedIDs = append(s.deletedIDs, id)
		if index < len(s.deleteErrors) && s.deleteErrors[index] != nil {
			return nil, s.deleteErrors[index]
		}
		remaining := make([]map[string]interface{}, 0, len(s.configs))
		for _, config := range s.configs {
			if fmt.Sprint(config["Id"]) != id {
				remaining = append(remaining, config)
			}
		}
		s.configs = remaining
		return map[string]interface{}{}, nil
	case "ModifyWebLockUnbind":
		s.unbindCalls++
		if s.unbindErr != nil {
			return nil, s.unbindErr
		}
		s.bindStatus = ""
		return map[string]interface{}{}, nil
	default:
		return nil, fmt.Errorf("unexpected action %s", action)
	}
}

func (s *webLockBindRpcScript) service(t *testing.T) *SasService {
	previous := webLockBindRpcPostOverride
	webLockBindRpcPostOverride = func(_ context.Context, action string, request map[string]interface{}, _ helper.RetryPolicy, _ time.Time) (map[string]interface{}, error) {
		return s.rpc(action, request)
	}
	t.Cleanup(func() {
		webLockBindRpcPostOverride = previous
	})
	return &SasService{}
}

func webLockBindTestConfig(id, dir string) map[string]interface{} {
	return map[string]interface{}{
		"Id": id, "Uuid": "u1", "Dir": dir, "Mode": "whitelist", "DefenceMode": "audit",
		"LocalBackupDir": "/bak", "InclusiveFileType": "php",
	}
}

func webLockBindTestDeadline() time.Time {
	return time.Now().Add(5 * time.Second)
}

func TestUnitWebLockBindDeleteRestoresProtectionOnFailure(t *testing.T) {
	t.Run("cleanup list failure restores on and merges restore error", func(t *testing.T) {
		script := &webLockBindRpcScript{
			bindStatus: "on",
			listErrors: map[int]error{0: fmt.Errorf("cleanup list failed")},
			restoreErr: fmt.Errorf("restore failed"),
		}
		err := script.service(t).cleanupWebLockBindIfEmpty(context.Background(), "u1", "zh", webLockBindTestDeadline())
		if err == nil || !strings.Contains(err.Error(), "cleanup list failed") || !strings.Contains(err.Error(), "restore failed") {
			t.Fatalf("cleanup failure must preserve both errors, got %v", err)
		}
		if got := strings.Join(script.statusWrites, ","); got != "off,on" {
			t.Fatalf("status writes = %s, want off,on", got)
		}
		if script.unbindCalls != 0 {
			t.Fatalf("unbind must not run after cleanup list failure")
		}
	})

	t.Run("last config unbind failure restores on and merges restore error", func(t *testing.T) {
		script := &webLockBindRpcScript{
			bindStatus:   "on",
			configs:      []map[string]interface{}{webLockBindTestConfig("12", "/opt/a/")},
			deleteErrors: []error{&tea.SDKError{Code: tea.String("DefenceAtLeastOneConfig"), StatusCode: tea.Int(400)}},
			unbindErr:    fmt.Errorf("unbind failed"),
			restoreErr:   fmt.Errorf("restore failed"),
		}
		selector := webLockBindConfigSelector{Dir: "/opt/a", Status: "on"}
		err := script.service(t).DeleteWebLockBind(context.Background(), "u1", selector, "zh", webLockBindTestDeadline())
		if err == nil || !strings.Contains(err.Error(), "unbind failed") || !strings.Contains(err.Error(), "restore failed") {
			t.Fatalf("unbind failure must preserve both errors, got %v", err)
		}
		if got := strings.Join(script.statusWrites, ","); got != "off,on" {
			t.Fatalf("status writes = %s, want off,on", got)
		}
		if script.unbindCalls != 1 {
			t.Fatalf("unbind calls = %d, want 1", script.unbindCalls)
		}
	})
}

func TestUnitWebLockBindDeleteStillOnOrchestration(t *testing.T) {
	newScript := func(secondDeleteErr error) *webLockBindRpcScript {
		return &webLockBindRpcScript{
			bindStatus: "on",
			configs: []map[string]interface{}{
				webLockBindTestConfig("11", "/opt/a/"),
				webLockBindTestConfig("12", "/opt/b/"),
			},
			deleteErrors: []error{
				&tea.SDKError{Code: tea.String("StillOn"), StatusCode: tea.Int(400)},
				secondDeleteErr,
			},
		}
	}
	selector := webLockBindConfigSelector{Dir: "/opt/b", Status: "on"}

	t.Run("sibling remains and shared status restored", func(t *testing.T) {
		script := newScript(nil)
		err := script.service(t).DeleteWebLockBind(context.Background(), "u1", selector, "zh", webLockBindTestDeadline())
		if err != nil {
			t.Fatalf("delete with sibling returned error: %v", err)
		}
		if got := strings.Join(script.statusWrites, ","); got != "off,on" {
			t.Fatalf("status writes = %s, want off,on", got)
		}
		if got := strings.Join(script.deletedIDs, ","); got != "12,12" {
			t.Fatalf("delete attempts = %s, want 12,12", got)
		}
		if len(script.configs) != 1 || fmt.Sprint(script.configs[0]["Id"]) != "11" {
			t.Fatalf("sibling config was not preserved: %v", script.configs)
		}
		if script.unbindCalls != 0 {
			t.Fatalf("server binding must be preserved while sibling remains")
		}
	})

	t.Run("retry failure restores on and merges errors", func(t *testing.T) {
		script := newScript(fmt.Errorf("second delete failed"))
		script.restoreErr = fmt.Errorf("restore failed")
		err := script.service(t).DeleteWebLockBind(context.Background(), "u1", selector, "zh", webLockBindTestDeadline())
		if err == nil || !strings.Contains(err.Error(), "second delete failed") || !strings.Contains(err.Error(), "restore failed") {
			t.Fatalf("retry failure must preserve both errors, got %v", err)
		}
		if got := strings.Join(script.statusWrites, ","); got != "off,on" {
			t.Fatalf("status writes = %s, want off,on", got)
		}
		if len(script.configs) != 2 {
			t.Fatalf("failed retry must leave both configurations, got %v", script.configs)
		}
	})
}
