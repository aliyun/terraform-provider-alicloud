package bailian_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/bailian"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const bailianModelsDataSourceAddr = "data.alicloud_bailian_models.default"

// TestAccAliCloudBailianModelsDataSource_basic verifies the models data
// source against the live ModelStudio catalog. The catalog content is not
// fixture data, so PreCheck probes it with the same ListModels query the
// data source runs and the checks assert the probed values field by field:
// every one of the ten declared element attributes gets a precise
// TestCheckResourceAttr, so a wrong or shifted attribute mapping fails the
// comparison instead of passing on a presence check. The multi-page and
// empty-result ListModels paths are covered deterministically by the
// TestUnit* cases below; this test covers the real single-page query path
// (the empty-token stop is exercised here by the final page of the probed
// result).
func TestAccAliCloudBailianModelsDataSource_basic(t *testing.T) {
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	if region != "cn-beijing" {
		t.Skip("bailian model catalog APIs are only available in cn-beijing")
	}

	// Filled by PreCheck: the live catalog's answer to the same filtered
	// ListModels query the data source runs.
	var probe []map[string]interface{}

	// The output_file step writes into a fresh temporary directory — not a
	// shared fixed path — and its Check parses the file back.
	outputPath := filepath.Join(t.TempDir(), "models.json")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			client, err := bailianTestClient(region)
			if err != nil {
				t.Fatalf("building bailian test client: %s", err)
			}
			items, err := bailian.NewService(client).ListModels(context.Background(), "qwen")
			if err != nil {
				t.Fatalf("probing the bailian model catalog: %s", err)
			}
			if len(items) == 0 {
				t.Fatal(`probing the bailian model catalog: no model matches the "qwen" filter`)
			}
			probe = items
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudBailianModelsDataSourceBasic,
				// The checks are built inside the closure: the composite
				// literal is evaluated before resource.Test runs (and thus
				// before PreCheck fills probe), so indexing probe[0] here
				// directly would panic on a nil slice.
				Check: func(s *terraform.State) error {
					checks := append(bailianModelsCountsChecks(probe), bailianModelsElementChecks(0, probe[0])...)
					return resource.ComposeTestCheckFunc(checks...)(s)
				},
			},
			{
				// output_file path: the raw results are written to a file in
				// a fresh temporary directory, and the Check parses the file
				// back and compares it against the same probed catalog the
				// state assertions use — the written content is verified, not
				// just the well-formedness of the state.
				Config: testAccAliCloudBailianModelsDataSourceOutputFile(outputPath),
				Check: func(s *terraform.State) error {
					if err := resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttrSet(bailianModelsDataSourceAddr, "id"),
						resource.TestCheckResourceAttr(bailianModelsDataSourceAddr, "ids.#", strconv.Itoa(len(probe))),
						resource.TestCheckResourceAttr(bailianModelsDataSourceAddr, "models.#", strconv.Itoa(len(probe))),
					)(s); err != nil {
						return err
					}
					raw, err := os.ReadFile(outputPath)
					if err != nil {
						return fmt.Errorf("reading the output file %s: %w", outputPath, err)
					}
					var written []map[string]interface{}
					if err := json.Unmarshal(raw, &written); err != nil {
						return fmt.Errorf("parsing the output file %s: %w", outputPath, err)
					}
					if len(written) != len(probe) {
						return fmt.Errorf("the output file holds %d models, want the probed %d", len(written), len(probe))
					}
					for i := range written {
						if fmt.Sprint(written[i]["model"]) != fmt.Sprint(probe[i]["model"]) {
							return fmt.Errorf("output file model %d is %v, want the probed %v", i, written[i]["model"], probe[i]["model"])
						}
					}
					return nil
				},
			},
		},
	})
}

const testAccAliCloudBailianModelsDataSourceBasic = `
data "alicloud_bailian_models" "default" {
  name = "qwen"
}
`

func testAccAliCloudBailianModelsDataSourceOutputFile(outputPath string) string {
	return fmt.Sprintf(`
data "alicloud_bailian_models" "default" {
  name        = "qwen"
  output_file = "%s"
}
`, outputPath)
}

// TestAccAliCloudBailianModelsDataSource_nameNoMatch is the live evidence for
// the tolerant container extraction: a name filter that matches
// nothing queries the real catalog and must read as an empty result —
// whichever empty encoding the API answers with (the omitted "models" key or
// an empty array) — instead of surfacing a user-visible error. Read-only: a
// data source only, nothing is provisioned.
func TestAccAliCloudBailianModelsDataSource_nameNoMatch(t *testing.T) {
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	if region != "cn-beijing" {
		t.Skip("bailian model catalog APIs are only available in cn-beijing")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudBailianModelsDataSourceNameNoMatch,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(bailianModelsDataSourceAddr, "id"),
					resource.TestCheckResourceAttr(bailianModelsDataSourceAddr, "ids.#", "0"),
					resource.TestCheckResourceAttr(bailianModelsDataSourceAddr, "names.#", "0"),
					resource.TestCheckResourceAttr(bailianModelsDataSourceAddr, "models.#", "0"),
				),
			},
		},
	})
}

// The filter deliberately cannot collide with a catalog entry: model names
// are model identifiers (qwen-*, deepseek-*, …), and the unique suffix keeps
// the value deterministic across reruns.
const testAccAliCloudBailianModelsDataSourceNameNoMatch = `
data "alicloud_bailian_models" "default" {
  name = "no-such-model-tf-acc-88660422"
}
`

// bailianModelsCountsChecks asserts the three computed lists carry the probed
// catalog size. Read appends one id, one name and one models element per
// catalog item unconditionally: a missing, null or non-string name holds its
// position as an empty string, so ids, names and models all mirror the probed
// item count, and names.<i> is the name of probe item <i> — names stays
// parallel to ids.
func bailianModelsCountsChecks(probe []map[string]interface{}) []resource.TestCheckFunc {
	checks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttr(bailianModelsDataSourceAddr, "ids.#", strconv.Itoa(len(probe))),
		resource.TestCheckResourceAttr(bailianModelsDataSourceAddr, "names.#", strconv.Itoa(len(probe))),
		resource.TestCheckResourceAttr(bailianModelsDataSourceAddr, "models.#", strconv.Itoa(len(probe))),
	}
	if len(probe) > 0 {
		// names.0 is the first probe item's name — an empty string when that
		// item's "name" is missing or not a string, mirroring the Read mapping.
		firstName, _ := probe[0]["name"].(string)
		checks = append(checks, resource.TestCheckResourceAttr(bailianModelsDataSourceAddr, "names.0", firstName))
	}
	return checks
}

// TestUnitBailianModelsCountsChecks pins the count checks' expectation with a
// fixed probe whose first element has no name: the flatmap state carries
// names.0 as the empty string holding the element's position, so the checks
// must expect names.# to equal the probe size and names.0 to equal the first
// item's name — including the empty one. A state whose names list drops the
// nameless element (a shorter names count and a shifted names.0) must fail
// the checks, proving they discriminate the position-preserving contract.
func TestUnitBailianModelsCountsChecks(t *testing.T) {
	probe := []map[string]interface{}{
		{"model": "qwen-counts-a"},                    // no name
		{"model": "qwen-counts-b", "name": "CountsB"}, // named
	}
	state := func(names map[string]string) *terraform.State {
		attributes := map[string]string{
			"ids.#":    "2",
			"ids.0":    "qwen-counts-a",
			"ids.1":    "qwen-counts-b",
			"models.#": "2",
		}
		for key, value := range names {
			attributes[key] = value
		}
		return &terraform.State{
			Modules: []*terraform.ModuleState{
				{
					Path: []string{"root"},
					Resources: map[string]*terraform.ResourceState{
						bailianModelsDataSourceAddr: {
							Type:    "alicloud_bailian_models",
							Primary: &terraform.InstanceState{ID: "counts-fixture", Attributes: attributes},
						},
					},
				},
			},
		}
	}
	// The position-preserving state: names.# matches the probe size and
	// names.0 is the nameless first element's empty string.
	for i, check := range bailianModelsCountsChecks(probe) {
		if err := check(state(map[string]string{"names.#": "2", "names.0": "", "names.1": "CountsB"})); err != nil {
			t.Errorf("check %d failed on the position-preserving state: %v", i, err)
		}
	}
	// A state whose names list drops the nameless element — a shorter names
	// count and a shifted names.0 — must fail at least one check.
	var discriminated bool
	for _, check := range bailianModelsCountsChecks(probe) {
		if err := check(state(map[string]string{"names.#": "1", "names.0": "CountsB"})); err != nil {
			discriminated = true
		}
	}
	if !discriminated {
		t.Error("the checks must fail a state whose names list drops the nameless element")
	}
}

// bailianModelsElementChecks asserts every one of the ten declared element
// attributes of models.<index> against the probed response object, mirroring
// the Read mapping field by field — a partial assertion would pass on a
// wrong or shifted mapping. A populated field gets a precise TestCheckResourceAttr;
// a field the API omitted maps to null, which the flat state represents as
// an absent attribute, so it is asserted with TestCheckNoResourceAttr —
// either way all ten attributes carry an assertion.
func bailianModelsElementChecks(index int, object map[string]interface{}) []resource.TestCheckFunc {
	attr := func(name string) string {
		return fmt.Sprintf("models.%d.%s", index, name)
	}
	var checks []resource.TestCheckFunc
	for _, name := range []string{"model", "name", "description", "provider"} {
		if expected := bailianModelsProbeString(object, name); expected != "" {
			checks = append(checks, resource.TestCheckResourceAttr(bailianModelsDataSourceAddr, attr(name), expected))
		} else {
			checks = append(checks, resource.TestCheckNoResourceAttr(bailianModelsDataSourceAddr, attr(name)))
		}
	}
	for _, name := range []string{"capabilities", "features"} {
		values := bailianModelsProbeStringList(object, name)
		checks = append(checks, resource.TestCheckResourceAttr(bailianModelsDataSourceAddr, attr(name)+".#", strconv.Itoa(len(values))))
		for i, value := range values {
			checks = append(checks, resource.TestCheckResourceAttr(bailianModelsDataSourceAddr, fmt.Sprintf("%s.%d", attr(name), i), value))
		}
	}
	modelInfo, _ := object["modelInfo"].(map[string]interface{})
	for _, spec := range []struct{ attr, key string }{
		{"context_window", "contextWindow"},
		{"max_input_tokens", "maxInputTokens"},
		{"max_output_tokens", "maxOutputTokens"},
	} {
		if expected := bailianModelsProbeInt64(modelInfo, spec.key); expected != "" {
			checks = append(checks, resource.TestCheckResourceAttr(bailianModelsDataSourceAddr, attr(spec.attr), expected))
		} else {
			checks = append(checks, resource.TestCheckNoResourceAttr(bailianModelsDataSourceAddr, attr(spec.attr)))
		}
	}
	if expected := bailianModelsProbeInt64(object, "publishedTime"); expected != "" {
		checks = append(checks, resource.TestCheckResourceAttr(bailianModelsDataSourceAddr, attr("published_time"), expected))
	} else {
		checks = append(checks, resource.TestCheckNoResourceAttr(bailianModelsDataSourceAddr, attr("published_time")))
	}
	return checks
}

// bailianModelsProbeString mirrors the bailianString mapping for probes: a
// present non-empty string maps to itself, anything else maps to null ("").
func bailianModelsProbeString(object map[string]interface{}, key string) string {
	if object == nil {
		return ""
	}
	if v, ok := object[key].(string); ok && v != "" {
		return v
	}
	return ""
}

// bailianModelsProbeInt64 mirrors the bailianInt64 mapping for probes and
// renders the result as the decimal string the Int64 state carries; the
// transport may decode JSON numbers as float64, json.Number, int, int64 or
// string, and every encoding the API can produce must map back to the same
// state value.
func bailianModelsProbeInt64(object map[string]interface{}, key string) string {
	if object == nil {
		return ""
	}
	switch v := object[key].(type) {
	case float64:
		return strconv.FormatInt(int64(v), 10)
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return strconv.FormatInt(n, 10)
		}
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case string:
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return strconv.FormatInt(n, 10)
		}
	}
	return ""
}

// bailianModelsProbeStringList mirrors the bailianStringList mapping for
// probes: a missing or non-array field maps to an empty list, array items
// are stringified with fmt.Sprint.
func bailianModelsProbeStringList(object map[string]interface{}, key string) []string {
	if object == nil {
		return nil
	}
	raw, ok := object[key]
	if !ok || raw == nil {
		return nil
	}
	arr, _ := raw.([]interface{})
	values := make([]string, 0, len(arr))
	for _, item := range arr {
		values = append(values, fmt.Sprint(item))
	}
	return values
}

// bailianModelsStubClient builds a client whose ModelStudio ROA endpoint is
// the given local stub, mirroring the vvpNamespaceTestClient pattern so the
// pagination and empty-result ListModels paths run against the real transport
// without the cloud.
func bailianModelsStubClient(t *testing.T, server *httptest.Server) *client.AliyunClient {
	t.Helper()
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").
		SetAccessKeyId("test-access-key-id").
		SetAccessKeySecret("test-access-key-secret"))
	if err != nil {
		t.Fatalf("build credential failed: %v", err)
	}
	endpoints := new(sync.Map)
	config := config.Config{
		AccessKey:            "test-access-key-id",
		SecretKey:            "test-access-key-secret",
		Credential:           credential,
		RegionId:             "cn-beijing",
		AccountType:          "test",
		Protocol:             "http",
		SkipRegionValidation: true,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
	}
	client, err := client.NewClient(&config)
	if err != nil {
		t.Fatalf("build client failed: %v", err)
	}
	// roaRequest resolves the endpoint through loadApiEndpoint with the
	// lower-cased product code (ConvertKebabToSnake("ModelStudio") keeps the
	// case, the lookup lower-cases it), so the stub is registered under
	// "modelstudio".
	endpoints.Store("modelstudio", strings.TrimPrefix(server.URL, "http://"))
	return client
}

// TestUnitBailianModelsListPagination follows nextToken across pages
// deterministically: both pages' models
// merge in order, the first request carries no nextToken, and the second
// request carries the first page's token with the same maxResults. The
// empty-token stop path is covered by the basic ACC's final page.
func TestUnitBailianModelsListPagination(t *testing.T) {
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/modelstudio/models" {
			t.Errorf("unexpected request path %q", r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		requests = append(requests, r.URL.Query().Get("nextToken"))
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("nextToken") {
		case "":
			fmt.Fprint(w, `{"requestId":"stub-page-1","code":"0","success":true,"httpStatusCode":200,"maxResults":100,"totalCount":3,"nextToken":"token-2","models":[{"model":"qwen-page1-a","name":"page one a"},{"model":"qwen-page1-b","name":"page one b"}]}`)
		case "token-2":
			fmt.Fprint(w, `{"requestId":"stub-page-2","code":"0","success":true,"httpStatusCode":200,"maxResults":100,"totalCount":3,"models":[{"model":"qwen-page2-c","name":"page two c"}]}`)
		default:
			t.Errorf("unexpected nextToken %q", r.URL.Query().Get("nextToken"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)

	client := bailianModelsStubClient(t, server)
	items, err := bailian.NewService(client).ListModels(context.Background(), "qwen")
	if err != nil {
		t.Fatalf("ListModels failed: %v", err)
	}
	if len(items) != 3 ||
		fmt.Sprint(items[0]["model"]) != "qwen-page1-a" ||
		fmt.Sprint(items[1]["model"]) != "qwen-page1-b" ||
		fmt.Sprint(items[2]["model"]) != "qwen-page2-c" {
		t.Fatalf("expected the three stub models in page order, got %v", items)
	}
	if len(requests) != 2 {
		t.Fatalf("expected 2 requests, got %d: %v", len(requests), requests)
	}
	if requests[0] != "" {
		t.Errorf("first request should carry no nextToken, got %q", requests[0])
	}
	if requests[1] != "token-2" {
		t.Errorf("second request should carry the first page's nextToken, got %q", requests[1])
	}
}

// TestUnitBailianModelsListEmptyOmittedKey covers the omitted-key empty
// encoding: an empty result that omits the "models" key — the same empty
// encoding the ListWorkspaces API in the same product exhibits — reads as an
// empty result, not an error, so a name filter with no match cannot misreport
// a user-visible error.
func TestUnitBailianModelsListEmptyOmittedKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"requestId":"stub-empty-omitted","code":"0","success":true,"httpStatusCode":200,"maxResults":100,"totalCount":0}`)
	}))
	t.Cleanup(server.Close)

	client := bailianModelsStubClient(t, server)
	items, err := bailian.NewService(client).ListModels(context.Background(), "no-such-model")
	if err != nil {
		t.Fatalf("an omitted \"models\" key on an empty result must read as empty, got error: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("expected no items, got %v", items)
	}
}

// TestUnitBailianModelsListEmptyArray covers the other empty encoding: an
// empty result that carries "models": [] (probed 2026-11-26, cn-beijing,
// requestId 27adbe10-91cd-45a5-a80d-df392816d0cd).
func TestUnitBailianModelsListEmptyArray(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"requestId":"stub-empty-array","code":"0","success":true,"httpStatusCode":200,"maxResults":100,"totalCount":0,"models":[]}`)
	}))
	t.Cleanup(server.Close)

	client := bailianModelsStubClient(t, server)
	items, err := bailian.NewService(client).ListModels(context.Background(), "no-such-model")
	if err != nil {
		t.Fatalf(`a "models": [] answer must read as empty, got error: %v`, err)
	}
	if len(items) != 0 {
		t.Fatalf("expected no items, got %v", items)
	}
}

// TestUnitBailianModelsListOmittedKeyUnknownKey keeps the tolerant-empty
// guard honest: an absent "models" key alongside an unknown envelope key means the
// container was renamed or nested, and the call must error instead of
// silently reading as empty.
func TestUnitBailianModelsListOmittedKeyUnknownKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"requestId":"stub-shape-change","someNewContainer":[{"model":"nested"}]}`)
	}))
	t.Cleanup(server.Close)

	client := bailianModelsStubClient(t, server)
	items, err := bailian.NewService(client).ListModels(context.Background(), "")
	if err == nil || !strings.Contains(err.Error(), "unexpected key") {
		t.Fatalf("expected a response shape error about the unexpected key, got items %v err %v", items, err)
	}
}

// bailianFirstError renders the first error diagnostic of a Read response so
// the failure-path regressions can assert on the surfaced message.
func bailianFirstError(resp *datasource.ReadResponse) string {
	for _, d := range resp.Diagnostics {
		if d.Severity() == diag.SeverityError {
			return d.Summary() + " " + d.Detail()
		}
	}
	return ""
}

// TestUnitBailianModelsListTokenRepeat is the same-token-echo regression:
// the server answers every page (including the one that already carried the
// token) with the same nextToken. The old loop kept re-requesting the token
// forever; the guard must turn the repeat into an explicit error after a
// bounded number of requests, never a silent break that returns the
// truncated list as a success.
func TestUnitBailianModelsListTokenRepeat(t *testing.T) {
	var requests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/modelstudio/models" {
			t.Errorf("unexpected request path %q", r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		requests++
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"requestId":"stub-token-repeat","code":"0","success":true,"httpStatusCode":200,"nextToken":"token-repeat","models":[{"model":"qwen-repeat","name":"repeat"}]}`)
	}))
	t.Cleanup(server.Close)

	client := bailianModelsStubClient(t, server)
	items, err := bailian.NewService(client).ListModels(context.Background(), "")
	if err == nil || !strings.Contains(err.Error(), "token-repeat") {
		t.Fatalf("expected a pagination loop error naming the repeated token, got items %v err %v", items, err)
	}
	if requests != 2 {
		t.Fatalf("expected exactly 2 requests (the first page plus the one that echoes its token), got %d", requests)
	}
}

// TestUnitBailianModelsListTokenCycle is the two-token-cycle regression:
// page 1 hands out token-a, the token-a page hands out token-b, and the
// token-b page hands out token-a again. The cycle must end in an explicit
// error at the third response, with the three pages issued in order.
func TestUnitBailianModelsListTokenCycle(t *testing.T) {
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/modelstudio/models" {
			t.Errorf("unexpected request path %q", r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		requests = append(requests, r.URL.Query().Get("nextToken"))
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("nextToken") {
		case "":
			fmt.Fprint(w, `{"requestId":"stub-cycle-1","code":"0","success":true,"httpStatusCode":200,"nextToken":"token-a","models":[{"model":"qwen-cycle-a","name":"cycle a"}]}`)
		case "token-a":
			fmt.Fprint(w, `{"requestId":"stub-cycle-2","code":"0","success":true,"httpStatusCode":200,"nextToken":"token-b","models":[{"model":"qwen-cycle-b","name":"cycle b"}]}`)
		case "token-b":
			fmt.Fprint(w, `{"requestId":"stub-cycle-3","code":"0","success":true,"httpStatusCode":200,"nextToken":"token-a","models":[{"model":"qwen-cycle-c","name":"cycle c"}]}`)
		default:
			t.Errorf("unexpected nextToken %q", r.URL.Query().Get("nextToken"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)

	client := bailianModelsStubClient(t, server)
	items, err := bailian.NewService(client).ListModels(context.Background(), "")
	if err == nil || !strings.Contains(err.Error(), "token-a") {
		t.Fatalf("expected a pagination loop error naming the cycling token, got items %v err %v", items, err)
	}
	if len(requests) != 3 || requests[0] != "" || requests[1] != "token-a" || requests[2] != "token-b" {
		t.Fatalf("expected the requests [ \"\" token-a token-b ], got %v", requests)
	}
}

// TestUnitBailianModelsListContextCanceled is the context-cancellation
// regression: the loop checks ctx before every page, so an already-canceled
// context stops the paging before the first request instead of relying on
// the per-page transport to notice.
func TestUnitBailianModelsListContextCanceled(t *testing.T) {
	var requests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		fmt.Fprint(w, `{}`)
	}))
	t.Cleanup(server.Close)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	client := bailianModelsStubClient(t, server)
	items, err := bailian.NewService(client).ListModels(ctx, "")
	if err == nil {
		t.Fatalf("expected a context error, got items %v", items)
	}
	if requests != 0 {
		t.Fatalf("a canceled context must stop the paging before the first request, got %d requests", requests)
	}
}

// TestUnitBailianModelsReadMissingIdentity is the identity regression:
// an element whose "model" key is absent must fail the Read with a shape
// error — the old unconditional fmt.Sprint appended the literal "<nil>" as a
// fake id into ids (and through them into the data-source id hash).
func TestUnitBailianModelsReadMissingIdentity(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"requestId":"stub-read-no-id","code":"0","success":true,"httpStatusCode":200,"maxResults":100,"totalCount":1,"models":[{"name":"no identity","description":"the model key is absent"}]}`)
	}))
	t.Cleanup(server.Close)

	resp, state := bailianModelsReadViaStub(context.Background(), t, server, map[string]interface{}{
		"name": "qwen-fixture",
	})
	if state != nil {
		t.Fatalf("Read must fail on an element without a model id, got ids %v", state.Ids)
	}
	if message := bailianFirstError(resp); !strings.Contains(message, `"model"`) {
		t.Fatalf("expected the failure to name the missing %q identity, got %q", "model", message)
	}
}

// TestUnitBailianModelsReadMissingName is the name-position regression:
// a legal missing name keeps its entry in names as an empty string — names
// stays parallel to ids — while the element's own name attribute maps the
// omission to null. The old conditional append only added string names, so a
// missing name shortened names against ids and shifted every later index.
func TestUnitBailianModelsReadMissingName(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"requestId":"stub-read-no-name","code":"0","success":true,"httpStatusCode":200,"maxResults":100,"totalCount":2,"models":[{"model":"qwen-named","name":"named"},{"model":"qwen-nameless"}]}`)
	}))
	t.Cleanup(server.Close)

	resp, state := bailianModelsReadViaStub(context.Background(), t, server, map[string]interface{}{
		"name": "qwen-fixture",
	})
	if state == nil {
		t.Fatalf("Read failed: %+v", resp.Diagnostics)
	}
	if len(state.Ids) != 2 || state.Ids[0] != "qwen-named" || state.Ids[1] != "qwen-nameless" {
		t.Fatalf("ids = %v, want the two fixture model ids in order", state.Ids)
	}
	if len(state.Names) != 2 || state.Names[0] != "named" || state.Names[1] != "" {
		t.Fatalf("names = %v, want [named ] with the missing name holding its position as an empty string", state.Names)
	}
	nameless := bailianModelsObjectAt(t, state.Models, 1)
	bailianModelsWantNullString(t, nameless, "name")
}

// bailianModelsStateModel mirrors the models data source state for the
// Read-level unit tests (the vvpNamespacesStateModel pattern).
type bailianModelsStateModel struct {
	Id         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	Ids        []string     `tfsdk:"ids"`
	Names      []string     `tfsdk:"names"`
	Models     types.List   `tfsdk:"models"`
	OutputFile types.String `tfsdk:"output_file"`
}

// bailianModelsReadViaStub drives one models data source Read against the
// given stub ModelStudio endpoint and decodes the resulting state, mirroring
// vvpNamespacesRead: the data source is configured with the stub client (the
// real transport, pointed at the local server), the config object is built
// from the schema, and Read runs exactly the production code path — so the
// ten-attribute mapping and the output_file write are exercised
// deterministically, end to end. The state model is only filled in when the
// Read did not fail.
func bailianModelsReadViaStub(ctx context.Context, t *testing.T, server *httptest.Server, config map[string]interface{}) (*datasource.ReadResponse, *bailianModelsStateModel) {
	t.Helper()
	client := bailianModelsStubClient(t, server)
	ds := bailian.NewBailianModelsDataSource()

	configurable, ok := ds.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatal("the models data source does not support Configure")
	}
	var cresp datasource.ConfigureResponse
	configurable.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: client}, &cresp)
	if cresp.Diagnostics.HasError() {
		t.Fatalf("Configure diagnostics: %+v", cresp.Diagnostics)
	}

	var sresp datasource.SchemaResponse
	ds.Schema(context.Background(), datasource.SchemaRequest{}, &sresp)
	if sresp.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %+v", sresp.Diagnostics)
	}
	objType, ok := sresp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected data source schema type %T", sresp.Schema.Type().TerraformType(context.Background()))
	}

	raw := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		raw[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range config {
		attrType, ok := objType.AttributeTypes[name]
		if !ok {
			t.Fatalf("config attribute %q is not in the schema", name)
		}
		raw[name] = tftypes.NewValue(attrType, value)
	}

	resp := &datasource.ReadResponse{
		State: tfsdk.State{
			Schema: sresp.Schema,
			Raw:    tftypes.NewValue(objType, nil),
		},
	}
	ds.Read(ctx, datasource.ReadRequest{
		Config: tfsdk.Config{Schema: sresp.Schema, Raw: tftypes.NewValue(objType, raw)},
	}, resp)
	if resp.Diagnostics.HasError() {
		return resp, nil
	}
	var state bailianModelsStateModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("state decode diagnostics: %+v", diags)
	}
	return resp, &state
}

// bailianModelsFixtureJSON is the single-page answer the stub endpoint serves
// to the Read-level unit tests: the documented envelope carrying three models
// chosen so every one of the ten element attributes is pinned —
// qwen-fixture-max populates all ten, qwen-fixture-nulls exercises the legal
// null encodings (an empty name string, omitted description/provider/
// capabilities/features, no modelInfo object at all, a string-encoded
// number), and qwen-fixture-zero exercises the legal zero encodings (zero
// window/token fields and publishedTime, an explicitly empty capabilities
// array). The expected values below are written from this fixture, not
// derived by running the mapping — a wrong or shifted mapping fails the
// comparison.
const bailianModelsFixtureJSON = `{"requestId":"stub-read-fixture","code":"0","success":true,"httpStatusCode":200,"maxResults":100,"totalCount":3,"models":[` +
	`{"model":"qwen-fixture-max","name":"Qwen Fixture Max","description":"fixture: every field populated","provider":"Alibaba","capabilities":["chat","vision"],"features":["tool-call"],"modelInfo":{"contextWindow":32768,"maxInputTokens":30720,"maxOutputTokens":8192},"publishedTime":1700000000000},` +
	`{"model":"qwen-fixture-nulls","name":"","publishedTime":"1700000000001"},` +
	`{"model":"qwen-fixture-zero","name":"Qwen Fixture Zero","capabilities":[],"features":["feature-zero"],"modelInfo":{"contextWindow":0,"maxInputTokens":0,"maxOutputTokens":0},"publishedTime":0}` +
	`]}`

func bailianModelsReadFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/modelstudio/models" {
			t.Errorf("unexpected request path %q", r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, bailianModelsFixtureJSON)
	}))
	t.Cleanup(server.Close)
	return server
}

// bailianModelsObjectAt decodes the models state list element at index as an
// attribute map, failing the test when the element is not an object.
func bailianModelsObjectAt(t *testing.T, list types.List, index int) map[string]attr.Value {
	t.Helper()
	elements := list.Elements()
	if index >= len(elements) {
		t.Fatalf("models holds %d elements, want at least %d", len(elements), index+1)
	}
	object, ok := elements[index].(types.Object)
	if !ok {
		t.Fatalf("models.%d is %T, want types.Object", index, elements[index])
	}
	return object.Attributes()
}

func bailianModelsWantString(t *testing.T, attrs map[string]attr.Value, key, want string) {
	t.Helper()
	value, ok := attrs[key].(types.String)
	if !ok {
		t.Fatalf("models element attribute %q is %T, want types.String", key, attrs[key])
	}
	if value.ValueString() != want {
		t.Errorf("models element attribute %q = %q, want %q", key, value.ValueString(), want)
	}
}

func bailianModelsWantNullString(t *testing.T, attrs map[string]attr.Value, key string) {
	t.Helper()
	value, ok := attrs[key].(types.String)
	if !ok {
		t.Fatalf("models element attribute %q is %T, want types.String", key, attrs[key])
	}
	if !value.IsNull() {
		t.Errorf("models element attribute %q = %q, want null", key, value.String())
	}
}

func bailianModelsWantInt64(t *testing.T, attrs map[string]attr.Value, key string, want int64) {
	t.Helper()
	value, ok := attrs[key].(types.Int64)
	if !ok {
		t.Fatalf("models element attribute %q is %T, want types.Int64", key, attrs[key])
	}
	if value.IsNull() {
		t.Errorf("models element attribute %q is null, want %d", key, want)
		return
	}
	if value.ValueInt64() != want {
		t.Errorf("models element attribute %q = %d, want %d", key, value.ValueInt64(), want)
	}
}

func bailianModelsWantNullInt64(t *testing.T, attrs map[string]attr.Value, key string) {
	t.Helper()
	value, ok := attrs[key].(types.Int64)
	if !ok {
		t.Fatalf("models element attribute %q is %T, want types.Int64", key, attrs[key])
	}
	if !value.IsNull() {
		t.Errorf("models element attribute %q = %d, want null", key, value.ValueInt64())
	}
}

// bailianModelsWantStringList asserts a string-list element attribute. An
// omitted or empty array maps to an empty (non-null) list, which is also
// what want == nil pins here.
func bailianModelsWantStringList(t *testing.T, attrs map[string]attr.Value, key string, want []string) {
	t.Helper()
	value, ok := attrs[key].(types.List)
	if !ok {
		t.Fatalf("models element attribute %q is %T, want types.List", key, attrs[key])
	}
	if value.IsNull() {
		t.Fatalf("models element attribute %q is null, want an empty-or-populated list", key)
	}
	elements := value.Elements()
	if len(elements) != len(want) {
		t.Fatalf("models element attribute %q holds %d elements, want %d (%v)", key, len(elements), len(want), elements)
	}
	for i, element := range elements {
		item, ok := element.(types.String)
		if !ok {
			t.Fatalf("models element attribute %q.%d is %T, want types.String", key, i, element)
		}
		if item.ValueString() != want[i] {
			t.Errorf("models element attribute %q.%d = %q, want %q", key, i, item.ValueString(), want[i])
		}
	}
}

// TestUnitBailianModelsReadMapping is the deterministic mapping evidence: the
// real Read, driven against a fixture that populates all ten element
// attributes and carries the legal null and zero encodings, maps every field
// exactly — a null for an API-omitted field, a real zero for a zero value,
// and an empty (not null) list for an omitted or empty array. The ACC's
// field-by-field checks assert the live catalog; this test pins the mapping
// itself, independent of what the catalog happens to carry.
func TestUnitBailianModelsReadMapping(t *testing.T) {
	server := bailianModelsReadFixtureServer(t)

	resp, state := bailianModelsReadViaStub(context.Background(), t, server, map[string]interface{}{
		"name": "qwen-fixture",
	})
	if state == nil {
		t.Fatalf("Read failed: %+v", resp.Diagnostics)
	}

	if len(state.Ids) != 3 ||
		state.Ids[0] != "qwen-fixture-max" ||
		state.Ids[1] != "qwen-fixture-nulls" ||
		state.Ids[2] != "qwen-fixture-zero" {
		t.Fatalf("ids = %v, want the three fixture model ids in order", state.Ids)
	}
	// Read appends one name per item — an empty string for the missing middle
	// name — so names mirrors the three fixture names.
	if len(state.Names) != 3 ||
		state.Names[0] != "Qwen Fixture Max" ||
		state.Names[1] != "" ||
		state.Names[2] != "Qwen Fixture Zero" {
		t.Fatalf("names = %v, want the three fixture names with the empty middle one", state.Names)
	}
	if len(state.Models.Elements()) != 3 {
		t.Fatalf("models holds %d elements, want the 3 fixture models", len(state.Models.Elements()))
	}
	if state.Id.IsNull() || state.Id.ValueString() == "" {
		t.Error("id must be set for the data source to be addressable")
	}

	max := bailianModelsObjectAt(t, state.Models, 0)
	bailianModelsWantString(t, max, "model", "qwen-fixture-max")
	bailianModelsWantString(t, max, "name", "Qwen Fixture Max")
	bailianModelsWantString(t, max, "description", "fixture: every field populated")
	bailianModelsWantString(t, max, "provider", "Alibaba")
	bailianModelsWantStringList(t, max, "capabilities", []string{"chat", "vision"})
	bailianModelsWantStringList(t, max, "features", []string{"tool-call"})
	bailianModelsWantInt64(t, max, "context_window", 32768)
	bailianModelsWantInt64(t, max, "max_input_tokens", 30720)
	bailianModelsWantInt64(t, max, "max_output_tokens", 8192)
	bailianModelsWantInt64(t, max, "published_time", 1700000000000)

	nulls := bailianModelsObjectAt(t, state.Models, 1)
	bailianModelsWantString(t, nulls, "model", "qwen-fixture-nulls")
	// The legal null encodings: an empty name string maps to null, omitted
	// description/provider stay null, omitted capabilities/features map to
	// empty lists, a missing modelInfo nulls its three fields, and a
	// string-encoded number still maps to the number.
	bailianModelsWantNullString(t, nulls, "name")
	bailianModelsWantNullString(t, nulls, "description")
	bailianModelsWantNullString(t, nulls, "provider")
	bailianModelsWantStringList(t, nulls, "capabilities", nil)
	bailianModelsWantStringList(t, nulls, "features", nil)
	bailianModelsWantNullInt64(t, nulls, "context_window")
	bailianModelsWantNullInt64(t, nulls, "max_input_tokens")
	bailianModelsWantNullInt64(t, nulls, "max_output_tokens")
	bailianModelsWantInt64(t, nulls, "published_time", 1700000000001)

	zero := bailianModelsObjectAt(t, state.Models, 2)
	bailianModelsWantString(t, zero, "model", "qwen-fixture-zero")
	bailianModelsWantString(t, zero, "name", "Qwen Fixture Zero")
	bailianModelsWantStringList(t, zero, "capabilities", nil)
	bailianModelsWantStringList(t, zero, "features", []string{"feature-zero"})
	// The legal zero encodings: zero is a real value, not a null.
	bailianModelsWantInt64(t, zero, "context_window", 0)
	bailianModelsWantInt64(t, zero, "max_input_tokens", 0)
	bailianModelsWantInt64(t, zero, "max_output_tokens", 0)
	bailianModelsWantInt64(t, zero, "published_time", 0)
}

// TestUnitBailianModelsReadOutputFile is the deterministic evidence for the
// output_file path: the Read-driven results land in the requested file —
// a fresh temporary directory, not a shared fixed path — and the file parses
// back to exactly the fixture the stub served, including the legal null and
// zero encodings round-tripping.
func TestUnitBailianModelsReadOutputFile(t *testing.T) {
	server := bailianModelsReadFixtureServer(t)
	outputPath := filepath.Join(t.TempDir(), "models.json")

	resp, state := bailianModelsReadViaStub(context.Background(), t, server, map[string]interface{}{
		"name":        "qwen-fixture",
		"output_file": outputPath,
	})
	if state == nil {
		t.Fatalf("Read failed: %+v", resp.Diagnostics)
	}
	if len(state.Models.Elements()) != 3 {
		t.Fatalf("models holds %d elements, want the 3 fixture models", len(state.Models.Elements()))
	}

	raw, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("reading the output file: %v", err)
	}
	var written []map[string]interface{}
	if err := json.Unmarshal(raw, &written); err != nil {
		t.Fatalf("parsing the output file: %v", err)
	}
	if len(written) != 3 {
		t.Fatalf("the output file holds %d models, want the 3 fixture models", len(written))
	}
	for i, want := range []string{"qwen-fixture-max", "qwen-fixture-nulls", "qwen-fixture-zero"} {
		if got := fmt.Sprint(written[i]["model"]); got != want {
			t.Errorf("output file model %d = %q, want %q", i, got, want)
		}
	}
	// The legal-null and legal-zero encodings round-trip: the nulls model
	// carries no modelInfo and keeps its string-encoded publishedTime; the
	// zero model keeps its zero window.
	if _, ok := written[1]["modelInfo"]; ok {
		t.Errorf("output file model 1 should carry no modelInfo, got %v", written[1]["modelInfo"])
	}
	if got, ok := written[1]["publishedTime"].(string); !ok || got != "1700000000001" {
		t.Errorf("output file model 1 publishedTime = %#v, want the string 1700000000001", written[1]["publishedTime"])
	}
	info, ok := written[2]["modelInfo"].(map[string]interface{})
	if !ok {
		t.Fatalf("output file model 2 modelInfo = %#v, want an object", written[2]["modelInfo"])
	}
	if got, ok := info["contextWindow"].(float64); !ok || got != 0 {
		t.Errorf("output file model 2 contextWindow = %#v, want 0", info["contextWindow"])
	}
}
