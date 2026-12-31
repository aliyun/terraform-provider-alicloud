// Package threatdetection internal tests exercise unexported identity conversion
// and error classification that the external acceptance package cannot reach.
package threatdetection

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	tea "github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	frameworktimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
)

func TestUnitUnknownThreatDetectStrategyIdConversion(t *testing.T) {
	cases := map[string]struct {
		raw     interface{}
		want    string
		wantErr bool
	}{
		"string":             {raw: "123", want: "123"},
		"emptyString":        {raw: "", wantErr: true},
		"float":              {raw: float64(123), want: "123"},
		"floatExactLimit":    {raw: float64(1 << 53), want: "9007199254740992"},
		"floatBeyondExact":   {raw: float64(1<<53 + 2), wantErr: true},
		"floatFraction":      {raw: 1.5, wantErr: true},
		"jsonNumber":         {raw: json.Number("1183029123456789012"), want: "1183029123456789012"},
		"jsonNumberFraction": {raw: json.Number("1.5"), wantErr: true},
		"int":                {raw: 123, want: "123"},
		"intNegative":        {raw: -1, wantErr: true},
		"int64":              {raw: int64(123), want: "123"},
		"map":                {raw: map[string]interface{}{"id": "123"}, wantErr: true},
		"nil":                {raw: nil, wantErr: true},
		"bool":               {raw: true, wantErr: true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := unknownThreatDetectStrategyId(c.raw)
			if c.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != c.want {
				t.Fatalf("unknownThreatDetectStrategyId(%v) = %q, want %q", c.raw, got, c.want)
			}
		})
	}
}

func TestUnitUnknownThreatDetectStrategyCreateOutcomeUnknown(t *testing.T) {
	cases := map[string]struct {
		err  error
		want bool
	}{
		"nil":                        {err: nil, want: false},
		"serverError":                {err: &tea.SDKError{StatusCode: tea.Int(500)}, want: true},
		"serverErrorWithoutStatus":   {err: &tea.SDKError{}, want: true},
		"terminalClientError":        {err: &tea.SDKError{StatusCode: tea.Int(400)}, want: false},
		"throttledClientError":       {err: &tea.SDKError{StatusCode: tea.Int(429)}, want: false},
		"notSent":                    {err: tfclient.ErrRpcRequestNotSent, want: false},
		"rejectedResponse":           {err: tfclient.ErrRpcRejectedResponse, want: false},
		"unreadableResponse":         {err: tfclient.ErrUnreadableResponse, want: true},
		"contextCanceled":            {err: context.Canceled, want: true},
		"deadlineExceeded":           {err: context.DeadlineExceeded, want: true},
		"unexpectedEOF":              {err: io.ErrUnexpectedEOF, want: true},
		"urlErrorReadAfterSend":      {err: &url.Error{Op: "Post", URL: "https://example.invalid", Err: io.ErrUnexpectedEOF}, want: true},
		"urlErrorWrappingDial":       {err: &url.Error{Op: "Post", URL: "https://example.invalid", Err: &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}}, want: false},
		"dialFailure":                {err: &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}, want: false},
		"dnsFailure":                 {err: &net.DNSError{Err: "no such host", Name: "example.invalid"}, want: false},
		"readFailureAfterSend":       {err: &net.OpError{Op: "read", Net: "tcp", Err: io.ErrUnexpectedEOF}, want: true},
		"complexErrorWrappingServer": {err: errs.WrapErrorf(&tea.SDKError{StatusCode: tea.Int(503)}, errs.DefaultErrorMsg, "id", "CreateUnknownThreatDetectStrategy", errs.AlibabaCloudSdkGoERROR), want: true},
		"complexErrorWrappingClient": {err: errs.WrapErrorf(&tea.SDKError{StatusCode: tea.Int(400)}, errs.DefaultErrorMsg, "id", "CreateUnknownThreatDetectStrategy", errs.AlibabaCloudSdkGoERROR), want: false},
		"unclassifiedLocalError":     {err: errors.New("credential not configured"), want: false},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := unknownThreatDetectStrategyCreateOutcomeUnknown(c.err); got != c.want {
				t.Fatalf("unknownThreatDetectStrategyCreateOutcomeUnknown(%v) = %v, want %v", c.err, got, c.want)
			}
		})
	}
}

func TestUnitUnknownThreatDetectStrategyVisibilityNotFoundChecks(t *testing.T) {
	cases := map[string]struct {
		budget   time.Duration
		interval time.Duration
		want     int
	}{
		"defaultCreateBudget":           {budget: 5 * time.Minute, interval: time.Second, want: 302},
		"longCreateBudget":              {budget: 30 * time.Minute, interval: time.Second, want: 1802},
		"shortBudgetFloorsAtSDKDefault": {budget: 500 * time.Millisecond, interval: time.Second, want: 21},
		"zeroBudget":                    {budget: 0, interval: time.Second, want: 21},
		"negativeBudget":                {budget: -time.Second, interval: time.Second, want: 21},
		"zeroInterval":                  {budget: 5 * time.Minute, interval: 0, want: 21},
		"fastIntervalScalesCount":       {budget: 200 * time.Millisecond, interval: time.Millisecond, want: 202},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := unknownThreatDetectStrategyVisibilityNotFoundChecks(c.budget, c.interval); got != c.want {
				t.Fatalf("unknownThreatDetectStrategyVisibilityNotFoundChecks(%s, %s) = %d, want %d", c.budget, c.interval, got, c.want)
			}
		})
	}
}

func newUnknownThreatDetectStrategyInternalTestClient(t *testing.T, handler func(action string, call int) (int, interface{})) (*tfclient.AliyunClient, func(string) int) {
	t.Helper()
	var mu sync.Mutex
	counts := map[string]int{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		action := r.Form.Get("Action")
		mu.Lock()
		counts[action]++
		call := counts[action]
		mu.Unlock()
		status, body := handler(action, call)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if body != nil {
			if err := json.NewEncoder(w).Encode(body); err != nil {
				t.Error(err)
			}
		}
	}))
	t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("sas", endpoint)
	return client, func(action string) int {
		mu.Lock()
		defer mu.Unlock()
		return counts[action]
	}
}

func newUnknownThreatDetectStrategyInternalResource(t *testing.T, client *tfclient.AliyunClient) (frameworkresource.Resource, frameworkresource.SchemaResponse) {
	t.Helper()
	ctx := context.Background()
	r := NewUnknownThreatDetectStrategyResource()
	var schemaResp frameworkresource.SchemaResponse
	r.Schema(ctx, frameworkresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the resource schema: %v", schemaResp.Diagnostics)
	}
	configurable, ok := r.(frameworkresource.ResourceWithConfigure)
	if !ok {
		t.Fatal("the resource does not accept provider configuration")
	}
	var configureResp frameworkresource.ConfigureResponse
	configurable.Configure(ctx, frameworkresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	return r, schemaResp
}

func unknownThreatDetectStrategyInternalTimeouts(overrides map[string]string) frameworktimeouts.Value {
	values := map[string]attr.Value{
		"create": types.StringNull(),
		"read":   types.StringNull(),
		"update": types.StringNull(),
		"delete": types.StringNull(),
	}
	for name, value := range overrides {
		values[name] = types.StringValue(value)
	}
	return frameworktimeouts.Value{Object: types.ObjectValueMust(map[string]attr.Type{
		"create": types.StringType,
		"read":   types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	}, values)}
}

func unknownThreatDetectStrategyInternalPlan(timeoutsValue frameworktimeouts.Value) unknownThreatDetectStrategyResourceModel {
	return unknownThreatDetectStrategyResourceModel{
		Id:                    types.StringUnknown(),
		Name:                  types.StringValue("test-strategy"),
		AssetSelectionType:    types.StringValue("UNKNOWN_THREAT_DETECT_CONFIG_test"),
		StudyMode:             types.StringValue("hash"),
		DurationDaysAfterInit: types.Int64Value(7),
		DurationDaysAfterStop: types.Int64Value(7),
		MachineCount:          types.Int64Unknown(),
		Timeouts:              timeoutsValue,
	}
}

func unknownThreatDetectStrategyInternalListedStrategy() map[string]interface{} {
	return map[string]interface{}{
		"Data": []interface{}{map[string]interface{}{
			"Id":                    float64(321),
			"Name":                  "test-strategy",
			"AssetSelectionType":    "UNKNOWN_THREAT_DETECT_CONFIG_test",
			"StudyMode":             "hash",
			"DurationDaysAfterInit": float64(7),
			"DurationDaysAfterStop": float64(7),
			"MachineCount":          float64(3),
		}},
		"PageInfo": map[string]interface{}{"CurrentPage": 1, "PageSize": 100, "Count": 1, "TotalCount": 1},
	}
}

func TestUnitUnknownThreatDetectStrategyCreateWaitsPastDefaultNotFoundChecks(t *testing.T) {
	previousInterval := unknownThreatDetectStrategyVisibilityInterval
	unknownThreatDetectStrategyVisibilityInterval = time.Millisecond
	t.Cleanup(func() { unknownThreatDetectStrategyVisibilityInterval = previousInterval })

	const hiddenPolls = 25
	client, calls := newUnknownThreatDetectStrategyInternalTestClient(t, func(action string, call int) (int, interface{}) {
		switch action {
		case "CreateUnknownThreatDetectStrategy":
			return http.StatusOK, map[string]interface{}{"Id": float64(321)}
		case "ListUnknownThreatDetectStrategy":
			if call <= hiddenPolls {
				return http.StatusOK, map[string]interface{}{"Data": []interface{}{}, "PageInfo": map[string]interface{}{"TotalCount": 0}}
			}
			return http.StatusOK, unknownThreatDetectStrategyInternalListedStrategy()
		}
		return http.StatusOK, map[string]interface{}{}
	})
	r, schemaResp := newUnknownThreatDetectStrategyInternalResource(t, client)
	ctx := context.Background()
	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diags := plan.Set(ctx, unknownThreatDetectStrategyInternalPlan(unknownThreatDetectStrategyInternalTimeouts(nil))); diags.HasError() {
		t.Fatalf("building the create plan: %v", diags)
	}
	resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}

	r.Create(ctx, frameworkresource.CreateRequest{Plan: plan}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create must keep waiting past the SDK default not-found allowance: %v", resp.Diagnostics)
	}
	if listCalls := calls("ListUnknownThreatDetectStrategy"); listCalls <= hiddenPolls {
		t.Fatalf("ListUnknownThreatDetectStrategy calls = %d, want more than %d", listCalls, hiddenPolls)
	}
	var id types.String
	if diags := resp.State.GetAttribute(ctx, path.Root("id"), &id); diags.HasError() || id.ValueString() != "321" {
		t.Fatalf("state id = %q, diags = %v, want 321", id.ValueString(), diags)
	}
	var name types.String
	if diags := resp.State.GetAttribute(ctx, path.Root("name"), &name); diags.HasError() || name.ValueString() != "test-strategy" {
		t.Fatalf("state name = %q, diags = %v, want test-strategy", name.ValueString(), diags)
	}
	var machineCount types.Int64
	if diags := resp.State.GetAttribute(ctx, path.Root("machine_count"), &machineCount); diags.HasError() || machineCount.ValueInt64() != 3 {
		t.Fatalf("state machine_count = %d, diags = %v, want 3", machineCount.ValueInt64(), diags)
	}
}

func TestUnitUnknownThreatDetectStrategyCreateExhaustsBudgetWithoutNotFoundError(t *testing.T) {
	previousInterval := unknownThreatDetectStrategyVisibilityInterval
	unknownThreatDetectStrategyVisibilityInterval = time.Millisecond
	t.Cleanup(func() { unknownThreatDetectStrategyVisibilityInterval = previousInterval })

	const createBudget = 300 * time.Millisecond
	client, calls := newUnknownThreatDetectStrategyInternalTestClient(t, func(action string, call int) (int, interface{}) {
		switch action {
		case "CreateUnknownThreatDetectStrategy":
			return http.StatusOK, map[string]interface{}{"Id": float64(321)}
		case "ListUnknownThreatDetectStrategy":
			return http.StatusOK, map[string]interface{}{"Data": []interface{}{}, "PageInfo": map[string]interface{}{"TotalCount": 0}}
		}
		return http.StatusOK, map[string]interface{}{}
	})
	r, schemaResp := newUnknownThreatDetectStrategyInternalResource(t, client)
	ctx := context.Background()
	planModel := unknownThreatDetectStrategyInternalPlan(unknownThreatDetectStrategyInternalTimeouts(map[string]string{
		"create": "300ms",
		"delete": "30m",
	}))
	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diags := plan.Set(ctx, planModel); diags.HasError() {
		t.Fatalf("building the create plan: %v", diags)
	}
	resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}

	started := time.Now()
	r.Create(ctx, frameworkresource.CreateRequest{Plan: plan}, resp)
	elapsed := time.Since(started)

	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must fail once the create budget is exhausted")
	}
	for _, diagnostic := range resp.Diagnostics.Errors() {
		detail := diagnostic.Detail()
		if strings.Contains(detail, "couldn't find resource") {
			t.Fatalf("Create failed with the SDK not-found error instead of exhausting the budget: %s", detail)
		}
		if !strings.Contains(detail, "deadline exceeded") && !strings.Contains(detail, "timeout") {
			t.Fatalf("Create failed with %q, want a deadline or timeout error", detail)
		}
	}
	if elapsed < createBudget {
		t.Fatalf("Create failed after %s, before the %s create budget could be exhausted", elapsed, createBudget)
	}
	if listCalls := calls("ListUnknownThreatDetectStrategy"); listCalls <= 1 {
		t.Fatalf("ListUnknownThreatDetectStrategy calls = %d, want repeated polling until the budget ended", listCalls)
	}

	var partial unknownThreatDetectStrategyResourceModel
	if diags := resp.State.Get(ctx, &partial); diags.HasError() {
		t.Fatalf("reading the partial state: %v", diags)
	}
	if partial.Id.ValueString() != "321" {
		t.Fatalf("partial state id = %q, want 321", partial.Id.ValueString())
	}
	if !partial.Name.Equal(planModel.Name) ||
		!partial.AssetSelectionType.Equal(planModel.AssetSelectionType) ||
		!partial.StudyMode.Equal(planModel.StudyMode) ||
		!partial.DurationDaysAfterInit.Equal(planModel.DurationDaysAfterInit) ||
		!partial.DurationDaysAfterStop.Equal(planModel.DurationDaysAfterStop) {
		t.Fatalf("partial state did not preserve the planned configuration: %+v, want %+v", partial, planModel)
	}
	if !partial.MachineCount.IsNull() {
		t.Fatalf("partial state machine_count = %d, want null", partial.MachineCount.ValueInt64())
	}
	if !partial.Timeouts.Equal(planModel.Timeouts) {
		t.Fatalf("partial state timeouts = %v, want %v", partial.Timeouts, planModel.Timeouts)
	}
	if got, diags := partial.Timeouts.Create(ctx, 5*time.Minute); diags.HasError() || got != createBudget {
		t.Fatalf("partial-state create timeout = %s, diags = %v, want %s", got, diags, createBudget)
	}
	if got, diags := partial.Timeouts.Delete(ctx, 5*time.Minute); diags.HasError() || got != 30*time.Minute {
		t.Fatalf("partial-state delete timeout = %s, diags = %v, want 30m", got, diags)
	}
}
