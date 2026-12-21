package sls

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func newSlsIngestProcessorTestClient(t *testing.T, server *httptest.Server) *client.AliyunClient {
	t.Helper()
	for _, proxy := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(proxy, "")
	}
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("building test credential: %v", err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("HTTP_PROXY", server.URL)
	t.Setenv("http_proxy", server.URL)
	t.Setenv("NO_PROXY", "")
	t.Setenv("no_proxy", "")
	endpoints := new(sync.Map)
	endpoints.Store("log", endpoint)
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-shanghai", AccountType: "Normal", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
		StsEndpoint: endpoint, ClientConnectTimeout: 1000, ClientReadTimeout: 60000,
	}
	apiClient, err := client.NewClient(cfg)
	if err != nil {
		t.Fatalf("building test client: %v", err)
	}
	return apiClient
}

func TestUnitSlsIngestProcessorReadBudgetCancelsInFlightRequest(t *testing.T) {
	arrived := make(chan struct{})
	cancelled := make(chan struct{})
	release := make(chan struct{})
	var arrivedOnce, cancelledOnce, releaseOnce sync.Once
	releaseFn := func() { releaseOnce.Do(func() { close(release) }) }
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/ingestprocessors/processor-a" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		arrivedOnce.Do(func() { close(arrived) })
		select {
		case <-r.Context().Done():
			cancelledOnce.Do(func() { close(cancelled) })
		case <-release:
		}
	}))
	defer server.Close()
	defer releaseFn()

	apiClient := newSlsIngestProcessorTestClient(t, server)

	start := time.Now()
	_, err := callIngestProcessorAPI(context.Background(), apiClient, ingestProcessorReadRetryPolicy(), "GET", "GetIngestProcessor", "/ingestprocessors/processor-a", "project-a", nil, 300*time.Millisecond)
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("GetIngestProcessor succeeded although the server never answered")
	}
	if elapsed > 3*time.Second {
		t.Fatalf("GetIngestProcessor exceeded its budget in %s despite the 300ms read budget", elapsed)
	}
	select {
	case <-arrived:
	default:
		t.Fatalf("the GetIngestProcessor request never reached the server: %v", err)
	}
	select {
	case <-cancelled:
	case <-time.After(2 * time.Second):
		t.Fatal("the in-flight GetIngestProcessor request was not cancelled when the read budget expired")
	}
}

func TestUnitSlsIngestProcessorQpsLimitRetries(t *testing.T) {
	for _, tc := range []struct {
		name        string
		method      string
		action      string
		policy      helper.RetryPolicy
		body        interface{}
		successBody string
	}{
		{
			name:        "read",
			method:      http.MethodGet,
			action:      "GetIngestProcessor",
			policy:      ingestProcessorReadRetryPolicy(),
			successBody: `{"processorName":"processor-a","displayName":"display-a","description":"description-a","configuration":{"spl":"* | project content","parseFail":"keep"}}`,
		},
		{
			name:        "write",
			method:      http.MethodPut,
			action:      "PutIngestProcessor",
			policy:      ingestProcessorWriteRetryPolicy(),
			body:        map[string]interface{}{"displayName": "display-a"},
			successBody: `{"success":true}`,
		},
	} {
		for _, throttles := range []int{1, 3} {
			t.Run(fmt.Sprintf("%s/%d_throttles_then_success", tc.name, throttles), func(t *testing.T) {
				var attempts atomic.Int32
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method != tc.method || r.URL.Path != "/ingestprocessors/processor-a" {
						t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					attempt := attempts.Add(1)
					w.Header().Set("Content-Type", "application/json")
					if attempt <= int32(throttles) {
						w.WriteHeader(http.StatusForbidden)
						_, _ = fmt.Fprint(w, `{"errorCode":"MetaOperationQpsLimitExceeded","errorMessage":"QPS limit exceeded","httpCode":403}`)
						return
					}
					_, _ = fmt.Fprint(w, tc.successBody)
				}))
				defer server.Close()
				policy := tc.policy
				policy.InitialBackoff = time.Millisecond
				policy.BackoffStep = time.Millisecond
				policy.MaxBackoff = 2 * time.Millisecond
				response, err := callIngestProcessorAPI(context.Background(), newSlsIngestProcessorTestClient(t, server), policy, tc.method, tc.action, "/ingestprocessors/processor-a", "project-a", tc.body, 2*time.Second)
				if err != nil {
					t.Fatalf("%s returned an error after %d retryable 403 responses: %v", tc.action, throttles, err)
				}
				if response == nil {
					t.Fatalf("%s returned a nil response after retries", tc.action)
				}
				if got, want := attempts.Load(), int32(throttles+1); got != want {
					t.Fatalf("%s attempts = %d, want %d", tc.action, got, want)
				}
			})
		}
		t.Run(tc.name+"/persistent_throttling_respects_deadline", func(t *testing.T) {
			var attempts atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				attempts.Add(1)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusForbidden)
				_, _ = fmt.Fprint(w, `{"errorCode":"MetaOperationQpsLimitExceeded","errorMessage":"QPS limit exceeded","httpCode":403}`)
			}))
			defer server.Close()
			policy := tc.policy
			policy.InitialBackoff = time.Millisecond
			policy.BackoffStep = time.Millisecond
			policy.MaxBackoff = 2 * time.Millisecond
			start := time.Now()
			_, err := callIngestProcessorAPI(context.Background(), newSlsIngestProcessorTestClient(t, server), policy, tc.method, tc.action, "/ingestprocessors/processor-a", "project-a", tc.body, 40*time.Millisecond)
			if err == nil {
				t.Fatalf("%s succeeded despite persistent 403 responses", tc.action)
			}
			if elapsed := time.Since(start); elapsed > 2*time.Second {
				t.Fatalf("%s exceeded its 40ms deadline after %s", tc.action, elapsed)
			}
			if attempts.Load() < 2 {
				t.Fatalf("%s made %d attempt(s), want retries before the deadline", tc.action, attempts.Load())
			}
		})
	}
}

func TestUnitSlsIngestProcessorTrackedModel(t *testing.T) {
	plan := ingestProcessorResourceModel{
		ProjectName:   types.StringValue("project-a"),
		ProcessorName: types.StringUnknown(),
		DisplayName:   types.StringUnknown(),
		Description:   types.StringUnknown(),
		Configuration: []ingestProcessorConfigurationModel{
			{
				Spl:       types.StringUnknown(),
				ParseFail: types.StringUnknown(),
			},
		},
	}
	tracked := ingestProcessorTrackedModel(plan, "project-a:processor-b")
	if tracked.Id.ValueString() != "project-a:processor-b" {
		t.Fatalf("tracked.Id = %q, want project-a:processor-b", tracked.Id.ValueString())
	}
	if tracked.ProjectName.ValueString() != "project-a" {
		t.Fatalf("tracked.ProjectName = %q, want project-a", tracked.ProjectName.ValueString())
	}
	if !tracked.ProcessorName.IsNull() || !tracked.DisplayName.IsNull() || !tracked.Description.IsNull() {
		t.Fatalf("tracked model kept an unknown scalar: %+v", tracked)
	}
	if len(tracked.Configuration) != 1 || !tracked.Configuration[0].Spl.IsNull() || !tracked.Configuration[0].ParseFail.IsNull() {
		t.Fatalf("tracked configuration kept an unknown value: %+v", tracked.Configuration)
	}
}

func TestUnitSlsIngestProcessorAbsence(t *testing.T) {
	cases := []struct {
		name     string
		err      error
		wantGone bool
		wantErr  bool
	}{
		{
			name:     "nil error",
			err:      nil,
			wantGone: false,
			wantErr:  false,
		},
		{
			name: "documented absence code with 404 status",
			err: &tea.SDKError{
				StatusCode: tea.Int(http.StatusNotFound),
				Code:       tea.String("ProcessorNotExist"),
				Message:    tea.String("the processor does not exist"),
			},
			wantGone: true,
		},
		{
			name: "SLS gateway 404 payload with ProcessorNotExist",
			err: &tea.SDKError{
				StatusCode: tea.Int(http.StatusOK),
				Code:       tea.String("ProcessorNotExist"),
				Data:       tea.String(`{"httpCode":404,"errorCode":"ProcessorNotExist","message":"processor not exist"}`),
			},
			wantGone: true,
		},
		{
			name: "SLS gateway 404 payload with ProjectNotExist",
			err: &tea.SDKError{
				StatusCode: tea.Int(http.StatusOK),
				Code:       tea.String("ProjectNotExist"),
				Data:       tea.String(`{"httpCode":404,"errorCode":"ProjectNotExist"}`),
			},
			wantGone: true,
		},
		{
			name: "SLS gateway 403 payload with documented code is a rejection",
			err: &tea.SDKError{
				StatusCode: tea.Int(http.StatusOK),
				Code:       tea.String("ProjectNotExist"),
				Data:       tea.String(`{"httpCode":403,"errorCode":"ProjectNotExist","message":"the caller is not authorized"}`),
			},
			wantGone: false,
			wantErr:  true,
		},
		{
			name: "403 mentioning NotFound is not absence",
			err: &tea.SDKError{
				StatusCode: tea.Int(http.StatusForbidden),
				Code:       tea.String("NotFound"),
				Message:    tea.String("code: 403, NotFound: the caller is not authorized"),
			},
			wantGone: false,
			wantErr:  true,
		},
		{
			name: "401 is a rejection",
			err: &tea.SDKError{
				StatusCode: tea.Int(http.StatusUnauthorized),
				Code:       tea.String("ProcessorNotExist"),
			},
			wantGone: false,
			wantErr:  true,
		},
		{
			name: "5xx is an error",
			err: &tea.SDKError{
				StatusCode: tea.Int(http.StatusInternalServerError),
				Code:       tea.String("ProcessorNotExist"),
			},
			wantGone: false,
			wantErr:  true,
		},
		{
			name: "404 without any absence code is not absence",
			err: &tea.SDKError{
				StatusCode: tea.Int(http.StatusNotFound),
				Code:       tea.String(""),
			},
			wantGone: false,
			wantErr:  true,
		},
		{
			name: "404 with literal nil code is not absence",
			err: &tea.SDKError{
				StatusCode: tea.Int(http.StatusNotFound),
				Code:       tea.String("<nil>"),
			},
			wantGone: false,
			wantErr:  true,
		},
		{
			name: "404 with unexpected code is not absence",
			err: &tea.SDKError{
				StatusCode: tea.Int(http.StatusNotFound),
				Code:       tea.String("SomeOtherCode"),
			},
			wantGone: false,
			wantErr:  true,
		},
		{
			name: "302 redirect with documented code is not absence",
			err: &tea.SDKError{
				StatusCode: tea.Int(http.StatusFound),
				Code:       tea.String("ProcessorNotExist"),
			},
			wantGone: false,
			wantErr:  true,
		},
		{
			name: "status-less SDK error is not absence",
			err: &tea.SDKError{
				Code: tea.String("ProcessorNotExist"),
			},
			wantGone: false,
			wantErr:  true,
		},
		{
			name:     "textual not-found is not absence",
			err:      fmt.Errorf("ProcessorNotExist: the processor was not found"),
			wantGone: false,
			wantErr:  true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gone, err := ingestProcessorAbsence(tc.err)
			if gone != tc.wantGone {
				t.Fatalf("ingestProcessorAbsence(%v) gone = %t, want %t", tc.err, gone, tc.wantGone)
			}
			if (err != nil) != tc.wantErr {
				t.Fatalf("ingestProcessorAbsence(%v) err = %v, wantErr %t", tc.err, err, tc.wantErr)
			}
		})
	}
}

func TestUnitSlsIngestProcessorResponseError(t *testing.T) {
	success := map[string]interface{}{
		"processorName": "probe-a",
		"displayName":   "probe-a",
		"description":   "",
		"configuration": map[string]interface{}{"spl": "* | project content"},
	}
	if err := ingestProcessorResponseError(success); err != nil {
		t.Fatalf("success object treated as error: %v", err)
	}
	if err := ingestProcessorResponseError(map[string]interface{}{}); err != nil {
		t.Fatalf("empty response treated as error: %v", err)
	}
	if err := ingestProcessorResponseError(nil); err != nil {
		t.Fatalf("nil response treated as error: %v", err)
	}

	envelope := map[string]interface{}{
		"errorCode":    "ProcessorNotExist",
		"errorMessage": "The processor does not exist",
		"httpCode":     float64(http.StatusNotFound),
	}
	err := ingestProcessorResponseError(envelope)
	if err == nil {
		t.Fatal("error envelope was treated as success")
	}
	gone, absenceErr := ingestProcessorAbsence(err)
	if !gone || absenceErr != nil {
		t.Fatalf("error envelope absence = (%t, %v), want (true, nil)", gone, absenceErr)
	}

	rejected := map[string]interface{}{
		"error_code":  "ProjectNotExist",
		"status_code": "403",
		"message":     "the caller is not authorized",
	}
	err = ingestProcessorResponseError(rejected)
	if err == nil {
		t.Fatal("snake_case rejected envelope was treated as success")
	}
	gone, absenceErr = ingestProcessorAbsence(err)
	if gone || absenceErr == nil {
		t.Fatalf("rejected envelope absence = (%t, %v), want (false, err)", gone, absenceErr)
	}

	for _, response := range []map[string]interface{}{
		{"message": "internal failure"},
		{"success": false},
		{"Success": false, "message": "denied"},
	} {
		if err := ingestProcessorResponseError(response); err == nil {
			t.Fatalf("error-shaped response %v was treated as success", response)
		}
	}
}

func TestUnitSlsIngestProcessorObjectValid(t *testing.T) {
	valid := map[string]interface{}{
		"processorName": "probe-a",
		"displayName":   "probe-a",
		"description":   "",
		"configuration": map[string]interface{}{"spl": "* | project content"},
	}
	if err := ingestProcessorObjectValid(valid); err != nil {
		t.Fatalf("valid object rejected: %v", err)
	}
	for name, object := range map[string]map[string]interface{}{
		"empty":           {},
		"missing name":    {"displayName": "x", "configuration": map[string]interface{}{"spl": "x"}},
		"missing display": {"processorName": "a", "configuration": map[string]interface{}{"spl": "x"}},
		"missing config":  {"processorName": "a", "displayName": "x"},
		"missing spl":     {"processorName": "a", "displayName": "x", "configuration": map[string]interface{}{}},
		"non-map config":  {"processorName": "a", "displayName": "x", "configuration": "spl"},
	} {
		if err := ingestProcessorObjectValid(object); err == nil {
			t.Fatalf("%s object accepted: %v", name, object)
		}
	}
}

func TestUnitSlsIngestProcessorStateReflectsServer(t *testing.T) {
	prior := &ingestProcessorResourceModel{
		Description: types.StringValue("old description"),
		Configuration: []ingestProcessorConfigurationModel{
			{
				Spl:       types.StringValue("* | project content"),
				ParseFail: types.StringValue("drop"),
			},
		},
	}
	object := map[string]interface{}{
		"processorName": "probe-a",
		"displayName":   "probe-a",
		"description":   "",
		"configuration": map[string]interface{}{"spl": "* | project content, status"},
	}
	state := ingestProcessorStateFromObject(object, "project-a", "probe-a", prior)
	if state.Description.IsNull() || state.Description.ValueString() != "" {
		t.Fatalf("description = %v, want empty string reflecting the server", state.Description)
	}
	if len(state.Configuration) != 1 {
		t.Fatalf("configuration = %+v, want one element", state.Configuration)
	}
	if state.Configuration[0].ParseFail.IsNull() == false || state.Configuration[0].ParseFail.ValueString() != "" {
		t.Fatalf("parse_fail = %v, want null reflecting the server", state.Configuration[0].ParseFail)
	}
	if state.Configuration[0].Spl.ValueString() != "* | project content, status" {
		t.Fatalf("spl = %q, want server value", state.Configuration[0].Spl.ValueString())
	}

	omittedPrior := &ingestProcessorResourceModel{
		Description: types.StringNull(),
	}
	state = ingestProcessorStateFromObject(object, "project-a", "probe-a", omittedPrior)
	if state.Description.IsNull() || state.Description.ValueString() != "" {
		t.Fatalf("omitted description = %v, want empty string backfilled from the server", state.Description)
	}

	importState := ingestProcessorStateFromObject(object, "project-a", "probe-a", nil)
	if importState.Description.IsNull() || importState.Description.ValueString() != "" {
		t.Fatalf("import description = %v, want empty string backfilled from the server", importState.Description)
	}

	missingDescription := map[string]interface{}{
		"processorName": "probe-a",
		"displayName":   "probe-a",
		"configuration": map[string]interface{}{"spl": "* | project content"},
	}
	importState = ingestProcessorStateFromObject(missingDescription, "project-a", "probe-a", nil)
	if importState.Description.IsNull() || importState.Description.ValueString() != "" {
		t.Fatalf("missing description = %v, want empty string", importState.Description)
	}
}

func TestUnitSlsIngestProcessorRequestBody(t *testing.T) {
	configuration := ingestProcessorConfigurationModel{
		Spl:       types.StringValue("* | project content"),
		ParseFail: types.StringNull(),
	}
	for name, description := range map[string]types.String{
		"null":  types.StringNull(),
		"empty": types.StringValue(""),
	} {
		body := ingestProcessorRequestBody("display", description, configuration)
		if body["description"] != "" {
			t.Fatalf("%s description body = %#v, want empty string", name, body["description"])
		}
		configBody, ok := body["configuration"].(map[string]interface{})
		if !ok {
			t.Fatalf("%s configuration body = %#v, want object", name, body["configuration"])
		}
		if _, exists := configBody["parseFail"]; exists {
			t.Fatalf("%s configuration body unexpectedly carries parseFail: %#v", name, configBody)
		}
	}

	body := ingestProcessorRequestBody("display", types.StringValue("value"), configuration)
	if body["description"] != "value" {
		t.Fatalf("configured description body = %#v, want value", body["description"])
	}
}

func TestUnitSlsIngestProcessorPath(t *testing.T) {
	if got := ingestProcessorPath("parse-nginx-log"); got != "/ingestprocessors/parse-nginx-log" {
		t.Fatalf("ingestProcessorPath(parse-nginx-log) = %q", got)
	}
	if got := ingestProcessorPath("a/b c"); got != "/ingestprocessors/a%2Fb%20c" {
		t.Fatalf("ingestProcessorPath(a/b c) = %q", got)
	}
}

func TestUnitSlsIngestProcessorParseID(t *testing.T) {
	project, processor, err := parseIngestProcessorID("project-a:processor-b")
	if err != nil {
		t.Fatalf("parseIngestProcessorID returned unexpected error: %v", err)
	}
	if project != "project-a" || processor != "processor-b" {
		t.Fatalf("parseIngestProcessorID = (%q, %q), want (project-a, processor-b)", project, processor)
	}
	for _, id := range []string{"", "project-only", ":processor", "project:", "a:b:c"} {
		if _, _, err := parseIngestProcessorID(id); err == nil {
			t.Fatalf("parseIngestProcessorID(%q) returned no error", id)
		}
	}
}

func TestUnitSlsIngestProcessorWriteOutcomeUncertain(t *testing.T) {
	cases := []struct {
		name      string
		err       error
		uncertain bool
	}{
		{name: "nil", err: nil, uncertain: false},
		{name: "context deadline", err: context.DeadlineExceeded, uncertain: true},
		{name: "context canceled", err: context.Canceled, uncertain: true},
		{name: "transport error", err: fmt.Errorf("read tcp: EOF"), uncertain: true},
		{name: "http 400", err: &tea.SDKError{StatusCode: tea.Int(http.StatusBadRequest), Code: tea.String("InvalidParameter")}, uncertain: false},
		{name: "http 404 project not exist", err: &tea.SDKError{StatusCode: tea.Int(http.StatusNotFound), Code: tea.String("ProjectNotExist")}, uncertain: false},
		{name: "http 403", err: &tea.SDKError{StatusCode: tea.Int(http.StatusForbidden), Code: tea.String("Forbidden")}, uncertain: false},
		{name: "http 500", err: &tea.SDKError{StatusCode: tea.Int(http.StatusInternalServerError), Code: tea.String("InternalError")}, uncertain: true},
		{name: "status-less sdk error", err: &tea.SDKError{Code: tea.String("InvalidParameter")}, uncertain: true},
		{name: "gateway 200 payload 400", err: &tea.SDKError{StatusCode: tea.Int(http.StatusOK), Data: tea.String(`{"httpCode":400,"errorCode":"InvalidParameter"}`)}, uncertain: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ingestProcessorWriteOutcomeUncertain(tc.err); got != tc.uncertain {
				t.Fatalf("ingestProcessorWriteOutcomeUncertain(%v) = %t, want %t", tc.err, got, tc.uncertain)
			}
		})
	}
}
