package fcv3

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfSchema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func triggerUnitTestClient(t *testing.T, server *httptest.Server) *tfclient.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	cfg := &clientconfig.Config{
		AccessKey:            "test-key",
		SecretKey:            "test-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountId:            "1234567890123456",
		AccountType:          "test",
		Protocol:             "http",
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("fc", endpoint)
	return client
}

func withFastTriggerEnablePoll(t *testing.T) {
	t.Helper()
	original := triggerEnablePollInterval
	originalMinReadback := triggerMinReadbackTimeout
	triggerEnablePollInterval = 5 * time.Millisecond
	triggerMinReadbackTimeout = 20 * time.Millisecond
	t.Cleanup(func() {
		triggerEnablePollInterval = original
		triggerMinReadbackTimeout = originalMinReadback
	})
}

func TestUnitTriggerConfigTriggerEnable(t *testing.T) {
	for _, tc := range []struct {
		name          string
		triggerConfig string
		enabled       bool
		wantOK        bool
	}{
		{name: "json true", triggerConfig: `{"triggerEnable":true,"eventSourceConfig":{}}`, enabled: true, wantOK: true},
		{name: "json false", triggerConfig: `{"triggerEnable":false}`, enabled: false, wantOK: true},
		{name: "missing key", triggerConfig: `{"methods":["GET"]}`, wantOK: false},
		{name: "empty string", triggerConfig: "", wantOK: false},
		{name: "invalid json", triggerConfig: `{"triggerEnable":`, wantOK: false},
		{name: "non-bool value", triggerConfig: `{"triggerEnable":"true"}`, wantOK: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			enabled, ok := triggerConfigTriggerEnable(tc.triggerConfig)
			if ok != tc.wantOK || (ok && enabled != tc.enabled) {
				t.Fatalf("triggerConfigTriggerEnable(%q) = (%v, %v), want (%v, %v)", tc.triggerConfig, enabled, ok, tc.enabled, tc.wantOK)
			}
		})
	}
}

func TestUnitWaitTriggerEnableConvergedDelayedReadback(t *testing.T) {
	withFastTriggerEnablePoll(t)
	calls := 0
	describe := func(id string) (map[string]interface{}, error) {
		calls++
		return map[string]interface{}{
			"triggerId":     id,
			"triggerConfig": fmt.Sprintf(`{"triggerEnable":%t,"eventSourceConfig":{}}`, calls >= 3),
		}, nil
	}

	if err := waitTriggerEnableConverged("fc:trigger", true, 5*time.Second, describe); err != nil {
		t.Fatalf("waitTriggerEnableConverged returned error: %v", err)
	}
	if calls != 3 {
		t.Fatalf("expected 3 readbacks (false, false, true), got %d", calls)
	}
}

func TestUnitWaitTriggerEnableConvergedFalseImmediately(t *testing.T) {
	withFastTriggerEnablePoll(t)
	calls := 0
	describe := func(id string) (map[string]interface{}, error) {
		calls++
		return map[string]interface{}{
			"triggerId":     id,
			"triggerConfig": `{"triggerEnable":false}`,
		}, nil
	}

	if err := waitTriggerEnableConverged("fc:trigger", false, 5*time.Second, describe); err != nil {
		t.Fatalf("waitTriggerEnableConverged returned error: %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected a single immediate readback, got %d", calls)
	}
}

func TestUnitWaitTriggerEnableConvergedTimeout(t *testing.T) {
	withFastTriggerEnablePoll(t)
	calls := 0
	describe := func(id string) (map[string]interface{}, error) {
		calls++
		return map[string]interface{}{
			"triggerId":     id,
			"triggerConfig": `{"triggerEnable":false}`,
		}, nil
	}

	err := waitTriggerEnableConverged("fc:trigger", true, 100*time.Millisecond, describe)
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
	if !strings.Contains(err.Error(), "triggerEnable=true") {
		t.Fatalf("expected timeout error to mention triggerEnable=true, got %v", err)
	}
	if calls == 0 {
		t.Fatal("expected at least one readback before timeout")
	}
}

func TestUnitWaitTriggerEnableConvergedDescribeError(t *testing.T) {
	withFastTriggerEnablePoll(t)
	describe := func(id string) (map[string]interface{}, error) {
		return nil, errors.New("describe failed")
	}

	if err := waitTriggerEnableConverged("fc:trigger", true, 5*time.Second, describe); err == nil {
		t.Fatal("expected describe error, got nil")
	}
}

func TestUnitWaitTriggerEnableConvergedMissingReadback(t *testing.T) {
	withFastTriggerEnablePoll(t)
	calls := 0
	describe := func(id string) (map[string]interface{}, error) {
		calls++
		return map[string]interface{}{
			"triggerId":     id,
			"triggerConfig": `{"eventSourceConfig":{"eventSourceType":"Default"}}`,
		}, nil
	}

	if err := waitTriggerEnableConverged("fc:trigger", true, 5*time.Second, describe); err != nil {
		t.Fatalf("waitTriggerEnableConverged returned error for unobservable triggerEnable: %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected a single readback for missing triggerEnable, got %d", calls)
	}
}

func TestUnitTriggerRemainingTimeoutBudget(t *testing.T) {
	original := triggerMinReadbackTimeout
	t.Cleanup(func() { triggerMinReadbackTimeout = original })
	triggerMinReadbackTimeout = 10 * time.Second

	if got := triggerRemainingTimeout(time.Now().Add(-time.Second)); got != 0 {
		t.Fatalf("expired budget should return 0, got %v", got)
	}
	if got := triggerRemainingTimeout(time.Now().Add(-time.Millisecond)); got != 0 {
		t.Fatalf("exhausted budget should return 0, got %v", got)
	}
	if got := triggerRemainingTimeout(time.Now().Add(2 * time.Second)); got != 10*time.Second {
		t.Fatalf("small remaining budget should be raised to %v, got %v", 10*time.Second, got)
	}
	if got := triggerRemainingTimeout(time.Now().Add(time.Minute)); got > time.Minute || got < 50*time.Second {
		t.Fatalf("remaining budget above the lower bound should be kept, got %v", got)
	}
}

type triggerUnitApi struct {
	mu        sync.Mutex
	gets      int
	puts      int
	posts     int
	postDelay time.Duration
	putDelay  time.Duration
	readback  func(getCount int) string
}

func (a *triggerUnitApi) counts() (gets, puts, posts int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.gets, a.puts, a.posts
}

func (a *triggerUnitApi) handler(t *testing.T) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case http.MethodPost:
			a.mu.Lock()
			a.posts++
			delay := a.postDelay
			a.mu.Unlock()
			if delay > 0 {
				time.Sleep(delay)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"triggerName": "unit-trigger",
				"triggerId":   "trigger-id-1",
			})
		case http.MethodPut:
			a.mu.Lock()
			a.puts++
			delay := a.putDelay
			a.mu.Unlock()
			if delay > 0 {
				time.Sleep(delay)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"triggerName": "unit-trigger",
				"triggerId":   "trigger-id-1",
			})
		case http.MethodGet:
			a.mu.Lock()
			a.gets++
			readback := a.readback
			getCount := a.gets
			a.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"triggerName":      "unit-trigger",
				"triggerId":        "trigger-id-1",
				"functionName":     "unit-fn",
				"qualifier":        "LATEST",
				"triggerType":      "eventbridge",
				"triggerConfig":    readback(getCount),
				"status":           "Ready",
				"createdTime":      "2026-12-23T00:00:00Z",
				"lastModifiedTime": "2026-12-23T00:00:00Z",
			})
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}
}

func TestUnitResourceTriggerCreateWaitsForTriggerEnable(t *testing.T) {
	withFastTriggerEnablePoll(t)
	api := &triggerUnitApi{
		readback: func(getCount int) string {
			return fmt.Sprintf(`{"triggerEnable":%t}`, getCount >= 4)
		},
	}
	server := httptest.NewServer(api.handler(t))
	defer server.Close()
	client := triggerUnitTestClient(t, server)

	r := ResourceTrigger()
	d := tfSchema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"function_name":  "unit-fn",
		"trigger_name":   "unit-trigger",
		"qualifier":      "LATEST",
		"trigger_type":   "eventbridge",
		"trigger_config": `{"triggerEnable":true}`,
	})
	if err := resourceTriggerCreate(d, client); err != nil {
		t.Fatalf("resourceTriggerCreate returned error: %v", err)
	}
	gets, puts, posts := api.counts()
	if posts != 1 || puts != 0 {
		t.Fatalf("expected 1 POST and 0 PUT, got posts=%d puts=%d", posts, puts)
	}
	if gets != 5 {
		t.Fatalf("expected 5 GETs (checkset, false, false, true, read), got %d", gets)
	}
	if got, _ := d.Get("trigger_config").(string); !strings.Contains(got, `"triggerEnable":true`) {
		t.Fatalf("state trigger_config = %q, want triggerEnable true", got)
	}
}

func TestUnitResourceTriggerCreateDisabledConvergesImmediately(t *testing.T) {
	withFastTriggerEnablePoll(t)
	api := &triggerUnitApi{
		readback: func(getCount int) string {
			return `{"triggerEnable":false}`
		},
	}
	server := httptest.NewServer(api.handler(t))
	defer server.Close()
	client := triggerUnitTestClient(t, server)

	r := ResourceTrigger()
	d := tfSchema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"function_name":  "unit-fn",
		"trigger_name":   "unit-trigger",
		"qualifier":      "LATEST",
		"trigger_type":   "eventbridge",
		"trigger_config": `{"triggerEnable":false}`,
	})
	if err := resourceTriggerCreate(d, client); err != nil {
		t.Fatalf("resourceTriggerCreate returned error: %v", err)
	}
	gets, _, posts := api.counts()
	if posts != 1 {
		t.Fatalf("expected 1 POST, got %d", posts)
	}
	if gets != 3 {
		t.Fatalf("expected 3 GETs (checkset, immediate false convergence, read), got %d", gets)
	}
	if got, _ := d.Get("trigger_config").(string); !strings.Contains(got, `"triggerEnable":false`) {
		t.Fatalf("state trigger_config = %q, want triggerEnable false", got)
	}
}

func TestUnitResourceTriggerCreateSkipsWaitWithoutTriggerEnable(t *testing.T) {
	withFastTriggerEnablePoll(t)
	api := &triggerUnitApi{
		readback: func(getCount int) string {
			return `{"methods":["GET"]}`
		},
	}
	server := httptest.NewServer(api.handler(t))
	defer server.Close()
	client := triggerUnitTestClient(t, server)

	r := ResourceTrigger()
	d := tfSchema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"function_name":  "unit-fn",
		"trigger_name":   "unit-trigger",
		"qualifier":      "LATEST",
		"trigger_type":   "http",
		"trigger_config": `{"methods":["GET"]}`,
	})
	if err := resourceTriggerCreate(d, client); err != nil {
		t.Fatalf("resourceTriggerCreate returned error: %v", err)
	}
	gets, _, posts := api.counts()
	if posts != 1 {
		t.Fatalf("expected 1 POST, got %d", posts)
	}
	if gets != 2 {
		t.Fatalf("expected 2 GETs (checkset, read), got %d", gets)
	}
}

func triggerUnitPriorState(triggerConfig string, extra map[string]string) *sdktf.InstanceState {
	attributes := map[string]string{
		"id":             "unit-fn:unit-trigger",
		"function_name":  "unit-fn",
		"trigger_name":   "unit-trigger",
		"qualifier":      "LATEST",
		"trigger_type":   "eventbridge",
		"trigger_config": triggerConfig,
		"trigger_id":     "trigger-id-1",
		"status":         "Ready",
	}
	for key, value := range extra {
		attributes[key] = value
	}
	return &sdktf.InstanceState{ID: "unit-fn:unit-trigger", Attributes: attributes}
}

func TestUnitResourceTriggerUpdateWaitsForTriggerEnable(t *testing.T) {
	withFastTriggerEnablePoll(t)
	api := &triggerUnitApi{
		readback: func(getCount int) string {
			return fmt.Sprintf(`{"triggerEnable":%t}`, getCount >= 3)
		},
	}
	server := httptest.NewServer(api.handler(t))
	defer server.Close()
	client := triggerUnitTestClient(t, server)

	r := ResourceTrigger()
	prior := triggerUnitPriorState(`{"triggerEnable":false}`, nil)
	config := map[string]interface{}{
		"function_name":  "unit-fn",
		"trigger_name":   "unit-trigger",
		"qualifier":      "LATEST",
		"trigger_type":   "eventbridge",
		"trigger_config": `{"triggerEnable":true}`,
	}
	diff, err := r.Diff(context.Background(), prior, sdktf.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatalf("Diff returned error: %v", err)
	}
	if diff == nil || diff.Empty() {
		t.Fatal("expected an in-place trigger_config update diff")
	}
	next, diags := r.Apply(context.Background(), prior, diff, client)
	if diags.HasError() {
		t.Fatalf("Apply returned diagnostics: %v", diags)
	}
	gets, puts, posts := api.counts()
	if puts != 1 || posts != 0 {
		t.Fatalf("expected 1 PUT and 0 POST, got puts=%d posts=%d", puts, posts)
	}
	if gets != 4 {
		t.Fatalf("expected 4 GETs (false, false, true, read), got %d", gets)
	}
	if got := next.Attributes["trigger_config"]; !strings.Contains(got, `"triggerEnable":true`) {
		t.Fatalf("state trigger_config = %q, want triggerEnable true", got)
	}
}

func TestUnitResourceTriggerUpdateDisabledConvergesImmediately(t *testing.T) {
	withFastTriggerEnablePoll(t)
	api := &triggerUnitApi{
		readback: func(getCount int) string {
			return `{"triggerEnable":false}`
		},
	}
	server := httptest.NewServer(api.handler(t))
	defer server.Close()
	client := triggerUnitTestClient(t, server)

	r := ResourceTrigger()
	prior := triggerUnitPriorState(`{"triggerEnable":true}`, nil)
	config := map[string]interface{}{
		"function_name":  "unit-fn",
		"trigger_name":   "unit-trigger",
		"qualifier":      "LATEST",
		"trigger_type":   "eventbridge",
		"trigger_config": `{"triggerEnable":false}`,
	}
	diff, err := r.Diff(context.Background(), prior, sdktf.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatalf("Diff returned error: %v", err)
	}
	if diff == nil || diff.Empty() {
		t.Fatal("expected an in-place trigger_config update diff")
	}
	next, diags := r.Apply(context.Background(), prior, diff, client)
	if diags.HasError() {
		t.Fatalf("Apply returned diagnostics: %v", diags)
	}
	gets, puts, _ := api.counts()
	if puts != 1 {
		t.Fatalf("expected 1 PUT, got %d", puts)
	}
	if gets != 2 {
		t.Fatalf("expected 2 GETs (immediate false convergence, read), got %d", gets)
	}
	if got := next.Attributes["trigger_config"]; !strings.Contains(got, `"triggerEnable":false`) {
		t.Fatalf("state trigger_config = %q, want triggerEnable false", got)
	}
}

func TestUnitResourceTriggerUpdateUnrelatedFieldDoesNotWait(t *testing.T) {
	withFastTriggerEnablePoll(t)
	api := &triggerUnitApi{
		readback: func(getCount int) string {
			return `{"triggerEnable":false}`
		},
	}
	server := httptest.NewServer(api.handler(t))
	defer server.Close()
	client := triggerUnitTestClient(t, server)

	r := ResourceTrigger()
	prior := triggerUnitPriorState(`{"triggerEnable":true}`, map[string]string{"description": "before"})
	config := map[string]interface{}{
		"function_name":  "unit-fn",
		"trigger_name":   "unit-trigger",
		"qualifier":      "LATEST",
		"trigger_type":   "eventbridge",
		"trigger_config": `{"triggerEnable":true}`,
		"description":    "after",
	}
	diff, err := r.Diff(context.Background(), prior, sdktf.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatalf("Diff returned error: %v", err)
	}
	if diff == nil || diff.Empty() {
		t.Fatal("expected an in-place description update diff")
	}
	if _, diags := r.Apply(context.Background(), prior, diff, client); diags.HasError() {
		t.Fatalf("Apply returned diagnostics: %v", diags)
	}
	gets, puts, _ := api.counts()
	if puts != 1 {
		t.Fatalf("expected 1 PUT, got %d", puts)
	}
	if gets != 1 {
		t.Fatalf("expected 1 GET (read only, no triggerEnable wait), got %d", gets)
	}
}

func TestUnitResourceTriggerUpdateSkipsWaitWithoutTriggerEnable(t *testing.T) {
	withFastTriggerEnablePoll(t)
	api := &triggerUnitApi{
		readback: func(getCount int) string {
			return `{"methods":["POST"]}`
		},
	}
	server := httptest.NewServer(api.handler(t))
	defer server.Close()
	client := triggerUnitTestClient(t, server)

	r := ResourceTrigger()
	prior := triggerUnitPriorState(`{"methods":["GET"]}`, nil)
	config := map[string]interface{}{
		"function_name":  "unit-fn",
		"trigger_name":   "unit-trigger",
		"qualifier":      "LATEST",
		"trigger_type":   "eventbridge",
		"trigger_config": `{"methods":["POST"]}`,
	}
	diff, err := r.Diff(context.Background(), prior, sdktf.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatalf("Diff returned error: %v", err)
	}
	if diff == nil || diff.Empty() {
		t.Fatal("expected an in-place trigger_config update diff")
	}
	if _, diags := r.Apply(context.Background(), prior, diff, client); diags.HasError() {
		t.Fatalf("Apply returned diagnostics: %v", diags)
	}
	gets, puts, _ := api.counts()
	if puts != 1 {
		t.Fatalf("expected 1 PUT, got %d", puts)
	}
	if gets != 1 {
		t.Fatalf("expected 1 GET (read only, no triggerEnable wait), got %d", gets)
	}
}

func TestUnitResourceTriggerUpdateTimesOutWhenTriggerEnableNeverConverges(t *testing.T) {
	withFastTriggerEnablePoll(t)
	api := &triggerUnitApi{
		readback: func(getCount int) string {
			return `{"triggerEnable":false}`
		},
	}
	server := httptest.NewServer(api.handler(t))
	defer server.Close()
	client := triggerUnitTestClient(t, server)

	r := ResourceTrigger()
	prior := triggerUnitPriorState(`{"triggerEnable":false}`, nil)
	config := map[string]interface{}{
		"function_name":  "unit-fn",
		"trigger_name":   "unit-trigger",
		"qualifier":      "LATEST",
		"trigger_type":   "eventbridge",
		"trigger_config": `{"triggerEnable":true}`,
	}
	diff, err := r.Diff(context.Background(), prior, sdktf.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatalf("Diff returned error: %v", err)
	}
	if diff == nil || diff.Empty() {
		t.Fatal("expected an in-place trigger_config update diff")
	}
	if diff.Meta == nil {
		diff.Meta = map[string]interface{}{}
	}
	diff.Meta[tfSchema.TimeoutKey] = map[string]interface{}{tfSchema.TimeoutUpdate: 100 * time.Millisecond}
	_, diags := r.Apply(context.Background(), prior, diff, client)
	if !diags.HasError() {
		t.Fatal("expected update timeout diagnostics, got none")
	}
	var messages []string
	for _, d := range diags {
		messages = append(messages, d.Summary, d.Detail)
	}
	if combined := strings.Join(messages, " "); !strings.Contains(combined, "triggerEnable=true") {
		t.Fatalf("expected diagnostics to mention triggerEnable=true, got %v", diags)
	}
	gets, puts, _ := api.counts()
	if puts != 1 {
		t.Fatalf("expected 1 PUT, got %d", puts)
	}
	if gets == 0 {
		t.Fatal("expected at least one GET before timeout")
	}
}

func TestUnitResourceTriggerCreateDoesNotFailWhenWaitTimesOut(t *testing.T) {
	withFastTriggerEnablePoll(t)
	api := &triggerUnitApi{
		readback: func(getCount int) string {
			return `{"triggerEnable":false}`
		},
	}
	server := httptest.NewServer(api.handler(t))
	defer server.Close()
	client := triggerUnitTestClient(t, server)

	r := ResourceTrigger()
	config := map[string]interface{}{
		"function_name":  "unit-fn",
		"trigger_name":   "unit-trigger",
		"qualifier":      "LATEST",
		"trigger_type":   "eventbridge",
		"trigger_config": `{"triggerEnable":true}`,
	}
	diff, err := r.Diff(context.Background(), nil, sdktf.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatalf("Diff returned error: %v", err)
	}
	if diff == nil || diff.Empty() {
		t.Fatal("expected a create diff")
	}
	if diff.Meta == nil {
		diff.Meta = map[string]interface{}{}
	}
	diff.Meta[tfSchema.TimeoutKey] = map[string]interface{}{tfSchema.TimeoutCreate: 100 * time.Millisecond}
	next, diags := r.Apply(context.Background(), nil, diff, client)
	if diags.HasError() {
		t.Fatalf("create must not fail after SetId when the readback wait times out: %v", diags)
	}
	if next == nil || next.ID == "" {
		t.Fatal("expected the created resource to stay in state")
	}
	gets, _, posts := api.counts()
	if posts != 1 {
		t.Fatalf("expected 1 POST, got %d", posts)
	}
	if gets < 3 {
		t.Fatalf("expected at least 3 GETs (checkset, wait poll, read), got %d", gets)
	}
	if got := next.Attributes["trigger_config"]; !strings.Contains(got, `"triggerEnable":false`) {
		t.Fatalf("state trigger_config = %q, want readback value", got)
	}
}

func TestUnitResourceTriggerCreateSkipsWaitWhenBudgetExhausted(t *testing.T) {
	withFastTriggerEnablePoll(t)
	api := &triggerUnitApi{
		postDelay: 80 * time.Millisecond,
		readback: func(getCount int) string {
			return `{"triggerEnable":true}`
		},
	}
	server := httptest.NewServer(api.handler(t))
	defer server.Close()
	client := triggerUnitTestClient(t, server)

	r := ResourceTrigger()
	config := map[string]interface{}{
		"function_name":  "unit-fn",
		"trigger_name":   "unit-trigger",
		"qualifier":      "LATEST",
		"trigger_type":   "eventbridge",
		"trigger_config": `{"triggerEnable":true}`,
	}
	diff, err := r.Diff(context.Background(), nil, sdktf.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatalf("Diff returned error: %v", err)
	}
	if diff == nil || diff.Empty() {
		t.Fatal("expected a create diff")
	}
	if diff.Meta == nil {
		diff.Meta = map[string]interface{}{}
	}
	diff.Meta[tfSchema.TimeoutKey] = map[string]interface{}{tfSchema.TimeoutCreate: 30 * time.Millisecond}
	next, diags := r.Apply(context.Background(), nil, diff, client)
	if diags.HasError() {
		t.Fatalf("create must not fail when the operation budget is exhausted after a successful write: %v", diags)
	}
	if next == nil || next.ID == "" {
		t.Fatal("expected the created resource to stay in state")
	}
	gets, _, posts := api.counts()
	if posts != 1 {
		t.Fatalf("expected 1 POST, got %d", posts)
	}
	if gets != 1 {
		t.Fatalf("expected only the final readback GET when the budget is exhausted, got %d", gets)
	}
}

func TestUnitResourceTriggerUpdateSkipsWaitWhenBudgetExhausted(t *testing.T) {
	withFastTriggerEnablePoll(t)
	api := &triggerUnitApi{
		putDelay: 80 * time.Millisecond,
		readback: func(getCount int) string {
			return `{"triggerEnable":false}`
		},
	}
	server := httptest.NewServer(api.handler(t))
	defer server.Close()
	client := triggerUnitTestClient(t, server)

	r := ResourceTrigger()
	prior := triggerUnitPriorState(`{"triggerEnable":false}`, nil)
	config := map[string]interface{}{
		"function_name":  "unit-fn",
		"trigger_name":   "unit-trigger",
		"qualifier":      "LATEST",
		"trigger_type":   "eventbridge",
		"trigger_config": `{"triggerEnable":true}`,
	}
	diff, err := r.Diff(context.Background(), prior, sdktf.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatalf("Diff returned error: %v", err)
	}
	if diff == nil || diff.Empty() {
		t.Fatal("expected an in-place trigger_config update diff")
	}
	if diff.Meta == nil {
		diff.Meta = map[string]interface{}{}
	}
	diff.Meta[tfSchema.TimeoutKey] = map[string]interface{}{tfSchema.TimeoutUpdate: 30 * time.Millisecond}
	if _, diags := r.Apply(context.Background(), prior, diff, client); diags.HasError() {
		t.Fatalf("update must not fail when the operation budget is exhausted after a successful write: %v", diags)
	}
	gets, puts, _ := api.counts()
	if puts != 1 {
		t.Fatalf("expected 1 PUT, got %d", puts)
	}
	if gets != 1 {
		t.Fatalf("expected only the final readback GET when the budget is exhausted, got %d", gets)
	}
}

func TestUnitFcv3TriggerConfigDiffSuppressFunc(t *testing.T) {
	testCases := []struct {
		name     string
		old      string
		new      string
		expected bool
	}{
		{
			name:     "same_members_reordered",
			old:      `{"authType":"anonymous","methods":["GET","POST"]}`,
			new:      `{"methods":["GET","POST"],"authType":"anonymous"}`,
			expected: true,
		},
		{
			name:     "same_members_reformatted",
			old:      `{"authType":"anonymous","methods":["GET","POST"]}`,
			new:      "{ \"methods\" : [\"GET\", \"POST\"], \"authType\" : \"anonymous\" }",
			expected: true,
		},
		{
			name:     "declared_member_added",
			old:      `{"authType":"anonymous"}`,
			new:      `{"authType":"anonymous","methods":["GET"]}`,
			expected: false,
		},
		{
			name:     "declared_member_removed",
			old:      `{"authType":"anonymous","methods":["GET"]}`,
			new:      `{"authType":"anonymous"}`,
			expected: false,
		},
		{
			name:     "declared_member_changed",
			old:      `{"authType":"anonymous"}`,
			new:      `{"authType":"function"}`,
			expected: false,
		},
		{
			name:     "config_removed",
			old:      `{"authType":"anonymous"}`,
			new:      "",
			expected: true,
		},
		{
			name:     "invalid_config_kept_as_diff",
			old:      `{"authType":"anonymous"}`,
			new:      "not-a-json",
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := triggerConfigDiffSuppressFunc("trigger_config", tc.old, tc.new, nil); got != tc.expected {
				t.Fatalf("triggerConfigDiffSuppressFunc(%q, %q) = %v, expected %v", tc.old, tc.new, got, tc.expected)
			}
		})
	}
}

func TestUnitFcv3TriggerConfigStateValue(t *testing.T) {
	testCases := []struct {
		name       string
		configured string
		reported   string
		expected   string
	}{
		{
			name:       "service_adds_default_keys_keeps_declared",
			configured: `{"eventSourceConfig":{"eventSourceType":"Default"}}`,
			reported:   `{"eventSourceConfig":{"eventSourceType":"Default"},"triggerEnable":true,"runOptions":{}}`,
			expected:   `{"eventSourceConfig":{"eventSourceType":"Default"}}`,
		},
		{
			name:       "service_adds_nested_default_key_keeps_declared",
			configured: `{"filter":{"domain":["example.com"]}}`,
			reported:   `{"filter":{"domain":["example.com"],"suffix":""}}`,
			expected:   `{"filter":{"domain":["example.com"]}}`,
		},
		{
			name:       "service_adds_key_in_array_object_keeps_declared",
			configured: `{"rules":[{"source":"acs.ecs"}]}`,
			reported:   `{"rules":[{"source":"acs.ecs","enabled":true}]}`,
			expected:   `{"rules":[{"source":"acs.ecs"}]}`,
		},
		{
			name:       "service_changes_nested_declared_key_keeps_reported",
			configured: `{"filter":{"domain":["example.com"]}}`,
			reported:   `{"filter":{"domain":["other.com"]}}`,
			expected:   `{"filter":{"domain":["other.com"]}}`,
		},
		{
			name:       "service_changes_array_length_keeps_reported",
			configured: `{"methods":["GET"]}`,
			reported:   `{"methods":["GET","POST"]}`,
			expected:   `{"methods":["GET","POST"]}`,
		},
		{
			name:       "service_changes_declared_key_keeps_reported",
			configured: `{"authType":"anonymous"}`,
			reported:   `{"authType":"function","disableURLInternet":false}`,
			expected:   `{"authType":"function","disableURLInternet":false}`,
		},
		{
			name:       "no_declared_config_keeps_reported",
			configured: "",
			reported:   `{"authType":"anonymous","disableURLInternet":false}`,
			expected:   `{"authType":"anonymous","disableURLInternet":false}`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := triggerConfigStateValue(tc.configured, tc.reported); got != tc.expected {
				t.Fatalf("triggerConfigStateValue(%q, %q) = %q, expected %q", tc.configured, tc.reported, got, tc.expected)
			}
		})
	}
}
