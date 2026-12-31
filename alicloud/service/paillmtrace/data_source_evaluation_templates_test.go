package paillmtrace_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/paillmtrace"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudPaiLLMTraceEvaluationTemplatesDataSource_basic0(t *testing.T) {
	dataSourceId := "data.alicloud_pai_llm_trace_evaluation_templates.default"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
data "alicloud_pai_llm_trace_evaluation_templates" "default" {}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "id", acctest.DefaultRegionToTest),
					resource.TestCheckResourceAttr(dataSourceId, "region_id", acctest.DefaultRegionToTest),
					resource.TestCheckResourceAttrSet(dataSourceId, "templates.0"),
					resource.TestCheckResourceAttrWith(dataSourceId, "templates.0", func(value string) error {
						if !json.Valid([]byte(value)) {
							return fmt.Errorf("templates.0 is not valid JSON: %q", value)
						}
						var object map[string]interface{}
						if err := json.Unmarshal([]byte(value), &object); err != nil {
							return fmt.Errorf("templates.0 is not a JSON object: %w", err)
						}
						if _, ok := object["eval_app_type"]; !ok {
							return fmt.Errorf("templates.0 has no eval_app_type: %q", value)
						}
						return nil
					}),
				),
			},
		},
	})
}

type evaluationTemplatesStateModel struct {
	Id        types.String `tfsdk:"id"`
	RegionId  types.String `tfsdk:"region_id"`
	Templates types.List   `tfsdk:"templates"`
}

type evaluationTemplatesHarness struct {
	dataSource datasource.DataSource
	schema     fwschema.Schema
	objectType tftypes.Object
}

func newEvaluationTemplatesHarness(t *testing.T, client *tfclient.AliyunClient) *evaluationTemplatesHarness {
	t.Helper()
	ctx := context.Background()
	dataSource := paillmtrace.NewEvaluationTemplatesDataSource()
	configurable, ok := dataSource.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatal("data source does not support Configure")
	}
	var configureResp datasource.ConfigureResponse
	configurable.Configure(ctx, datasource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("Configure diagnostics: %v", configureResp.Diagnostics)
	}
	var schemaResp datasource.SchemaResponse
	dataSource.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected schema type %T", schemaResp.Schema.Type().TerraformType(ctx))
	}
	return &evaluationTemplatesHarness{dataSource: dataSource, schema: schemaResp.Schema, objectType: objectType}
}

func (h *evaluationTemplatesHarness) read(ctx context.Context) *datasource.ReadResponse {
	values := make(map[string]tftypes.Value, len(h.objectType.AttributeTypes))
	for name, attributeType := range h.objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	resp := &datasource.ReadResponse{State: tfsdk.State{
		Schema: h.schema,
		Raw:    tftypes.NewValue(h.objectType, nil),
	}}
	h.dataSource.Read(ctx, datasource.ReadRequest{
		Config: tfsdk.Config{Schema: h.schema, Raw: tftypes.NewValue(h.objectType, values)},
	}, resp)
	return resp
}

func evaluationTemplatesTestClient(t *testing.T, handler http.Handler) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("creating test credential: %v", err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	client, err := tfclient.NewClient(&config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-beijing", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
		ClientReadTimeout: 60000, ClientConnectTimeout: 60000,
	})
	if err != nil {
		t.Fatalf("creating test client: %v", err)
	}
	endpoints.Store("paillmtrace", endpoint)
	return client
}

func evaluationTemplatesReadBody(t *testing.T, body map[string]interface{}) (*datasource.ReadResponse, *evaluationTemplatesStateModel) {
	t.Helper()
	client := evaluationTemplatesTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(body); err != nil {
			t.Errorf("encoding response: %v", err)
		}
	}))
	resp := newEvaluationTemplatesHarness(t, client).read(context.Background())
	if resp.Diagnostics.HasError() {
		return resp, nil
	}
	var state evaluationTemplatesStateModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("state diagnostics: %v", diags)
	}
	return resp, &state
}

func evaluationTemplatesStateStrings(t *testing.T, state *evaluationTemplatesStateModel) []string {
	t.Helper()
	var templates []string
	if diags := state.Templates.ElementsAs(context.Background(), &templates, false); diags.HasError() {
		t.Fatalf("templates diagnostics: %v", diags)
	}
	return templates
}

func TestUnitPaiLLMTraceEvaluationTemplatesFromResponseJSONString(t *testing.T) {
	_, state := evaluationTemplatesReadBody(t, map[string]interface{}{
		"EvaluationTemplates": `[{"eval_app_type":"rag","templates":[{"metric":"faithfulness"}]},{"eval_app_type":"qa","templates":[]}]`,
	})
	templates := evaluationTemplatesStateStrings(t, state)
	if len(templates) != 2 {
		t.Fatalf("expected 2 templates, got %d: %v", len(templates), templates)
	}
	if !strings.HasPrefix(templates[0], `{"eval_app_type":"rag"`) || !strings.HasPrefix(templates[1], `{"eval_app_type":"qa"`) {
		t.Fatalf("API order was not preserved: %v", templates)
	}
	for i, template := range templates {
		if !json.Valid([]byte(template)) {
			t.Fatalf("element %d is not valid JSON: %q", i, template)
		}
	}
}

func TestUnitPaiLLMTraceEvaluationTemplatesFromResponseArray(t *testing.T) {
	_, state := evaluationTemplatesReadBody(t, map[string]interface{}{
		"EvaluationTemplates": []interface{}{
			map[string]interface{}{"eval_app_type": "rag"},
			map[string]interface{}{"eval_app_type": "qa"},
		},
	})
	templates := evaluationTemplatesStateStrings(t, state)
	if len(templates) != 2 {
		t.Fatalf("expected 2 templates, got %d: %v", len(templates), templates)
	}
	for i, template := range templates {
		if !json.Valid([]byte(template)) {
			t.Fatalf("element %d is not valid JSON: %q", i, template)
		}
	}
}

func TestUnitPaiLLMTraceEvaluationTemplatesFromResponseEmpty(t *testing.T) {
	cases := map[string]map[string]interface{}{
		"empty json array": {"EvaluationTemplates": "[]"},
		"empty string":     {"EvaluationTemplates": ""},
		"null member":      {"EvaluationTemplates": nil},
		"json null":        {"EvaluationTemplates": "null"},
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			_, state := evaluationTemplatesReadBody(t, body)
			if templates := evaluationTemplatesStateStrings(t, state); len(templates) != 0 {
				t.Fatalf("expected no templates, got %v", templates)
			}
		})
	}
}

func TestUnitPaiLLMTraceEvaluationTemplatesFromResponseArrayKeepsHTMLLiterals(t *testing.T) {
	_, state := evaluationTemplatesReadBody(t, map[string]interface{}{
		"EvaluationTemplates": []interface{}{map[string]interface{}{"template": "a < b & c > d"}},
	})
	templates := evaluationTemplatesStateStrings(t, state)
	if len(templates) != 1 || !strings.Contains(templates[0], "a < b & c > d") {
		t.Fatalf("HTML literals were not preserved: %v", templates)
	}
	if strings.Contains(templates[0], `\u003c`) || strings.Contains(templates[0], `\u0026`) {
		t.Fatalf("HTML escaping was introduced: %q", templates[0])
	}
}

func TestUnitPaiLLMTraceEvaluationTemplatesFromResponseArrayOfJSONStrings(t *testing.T) {
	input := []interface{}{`{"eval_app_type":"rag"}`, `{"eval_app_type":"qa"}`}
	_, state := evaluationTemplatesReadBody(t, map[string]interface{}{"EvaluationTemplates": input})
	templates := evaluationTemplatesStateStrings(t, state)
	if len(templates) != len(input) {
		t.Fatalf("expected %d templates, got %v", len(input), templates)
	}
	for i, item := range input {
		var decoded string
		if err := json.Unmarshal([]byte(templates[i]), &decoded); err != nil {
			t.Fatalf("element %d is not a JSON string: %v", i, err)
		}
		if decoded != item {
			t.Fatalf("element %d changed value: got %q, want %q", i, decoded, item)
		}
	}
}

func TestUnitPaiLLMTraceEvaluationTemplatesFromResponseArrayOfAnyElements(t *testing.T) {
	plainText := `    {
            'eval_app_type': constants.EvalAppType.RAG,
            'templates': [{'metric': "relevance"}]
        }`
	input := []interface{}{plainText, "true", "null", "42", "{}", "[]", `"quoted"`, float64(42), true, nil}
	_, state := evaluationTemplatesReadBody(t, map[string]interface{}{"EvaluationTemplates": input})
	templates := evaluationTemplatesStateStrings(t, state)
	if len(templates) != len(input) {
		t.Fatalf("expected %d templates, got %v", len(input), templates)
	}
	for i, item := range input {
		encoded, err := json.Marshal(item)
		if err != nil {
			t.Fatalf("encoding expectation %d: %v", i, err)
		}
		if templates[i] != string(encoded) {
			t.Fatalf("element %d changed type or value: got %q, want %q", i, templates[i], encoded)
		}
	}
	for i, item := range input[:7] {
		var decoded string
		if err := json.Unmarshal([]byte(templates[i]), &decoded); err != nil {
			t.Fatalf("native string %d lost its string identity: %v", i, err)
		}
		if decoded != item {
			t.Fatalf("native string %d changed value: got %q, want %q", i, decoded, item)
		}
	}
}

func TestUnitPaiLLMTraceEvaluationTemplatesFromResponseErrors(t *testing.T) {
	cases := map[string]struct {
		body map[string]interface{}
		want string
	}{
		"missing member": {
			body: map[string]interface{}{},
			want: "does not contain EvaluationTemplates",
		},
		"invalid json string": {
			body: map[string]interface{}{"EvaluationTemplates": `[{"eval_app_type":`},
			want: "invalid EvaluationTemplates JSON string",
		},
		"unsupported type": {
			body: map[string]interface{}{"EvaluationTemplates": 42},
			want: "expected a JSON string or an array",
		},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			resp, _ := evaluationTemplatesReadBody(t, testCase.body)
			if !resp.Diagnostics.HasError() {
				t.Fatal("expected Read diagnostics")
			}
			messages := ""
			for _, diagnostic := range resp.Diagnostics.Errors() {
				messages += diagnostic.Summary() + diagnostic.Detail()
			}
			if !strings.Contains(messages, testCase.want) {
				t.Fatalf("expected diagnostics to contain %q, got %s", testCase.want, messages)
			}
		})
	}
}

func TestUnitPaiLLMTraceEvaluationTemplatesReadAbortsOnCancel(t *testing.T) {
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	defer close(release)
	var requests atomic.Int32
	client := evaluationTemplatesTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		select {
		case started <- struct{}{}:
		default:
		}
		select {
		case <-r.Context().Done():
		case <-release:
		case <-time.After(5 * time.Second):
		}
	}))
	harness := newEvaluationTemplatesHarness(t, client)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan *datasource.ReadResponse, 1)
	go func() { done <- harness.read(ctx) }()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("request did not start")
	}
	start := time.Now()
	cancel()
	select {
	case resp := <-done:
		if !resp.Diagnostics.HasError() {
			t.Fatal("expected cancellation diagnostics")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Read did not return after cancellation")
	}
	if elapsed := time.Since(start); elapsed >= 3*time.Second {
		t.Fatalf("cancellation took %s", elapsed)
	}
	if got := requests.Load(); got != 1 {
		t.Fatalf("cancellation started %d requests, want 1", got)
	}
}

func TestUnitPaiLLMTraceEvaluationTemplatesReadAbortsOnDeadline(t *testing.T) {
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	defer close(release)
	var requests atomic.Int32
	client := evaluationTemplatesTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		select {
		case started <- struct{}{}:
		default:
		}
		select {
		case <-r.Context().Done():
		case <-release:
		case <-time.After(5 * time.Second):
		}
	}))
	harness := newEvaluationTemplatesHarness(t, client)
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	done := make(chan *datasource.ReadResponse, 1)
	go func() { done <- harness.read(ctx) }()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("request did not start")
	}
	start := time.Now()
	select {
	case resp := <-done:
		if !resp.Diagnostics.HasError() {
			t.Fatal("expected deadline diagnostics")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Read did not return after its operation deadline")
	}
	if elapsed := time.Since(start); elapsed >= 3*time.Second {
		t.Fatalf("deadline took %s", elapsed)
	}
	if got := requests.Load(); got != 1 {
		t.Fatalf("deadline started %d requests, want 1", got)
	}
}
