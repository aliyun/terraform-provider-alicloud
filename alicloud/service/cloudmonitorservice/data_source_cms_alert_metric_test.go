package cloudmonitorservice_test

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
	"sync/atomic"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudmonitorservice"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	cmsAlertMetricAllDataSourceId     = "data.alicloud_cms_alert_metric.all"
	cmsAlertMetricDataSourceId        = "data.alicloud_cms_alert_metric.default"
	cmsAlertMetricDetailsDataSourceId = "data.alicloud_cms_alert_metric.details"
)

// TestAccAliCloudCmsAlertMetricDataSource queries the pre-defined Cloud
// Monitor 2.0 alert metrics. No resource is provisioned: the first step proves
// the unfiltered read returns the whole collection with unique, aligned ids,
// and the following steps prove the ids and group filters select the expected
// metric while an unknown id yields an empty result. The include_details step
// proves the detail attributes are only returned when the flag is set.
func TestAccAliCloudCmsAlertMetricDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Hangzhou})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertMetricAllConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(cmsAlertMetricAllDataSourceId, "id"),
					resource.TestCheckResourceAttrSet(cmsAlertMetricAllDataSourceId, "ids.0"),
					resource.TestCheckResourceAttrSet(cmsAlertMetricAllDataSourceId, "metrics.0.alert_metric_id"),
					checkCmsAlertMetricCompleteResult(cmsAlertMetricAllDataSourceId),
				),
			},
			{
				Config: testAccCmsAlertMetricFilteredConfig("",
					"  ids = [data.alicloud_cms_alert_metric.all.metrics.0.id]\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsAlertMetricDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(cmsAlertMetricDataSourceId, "metrics.#", "1"),
					resource.TestCheckResourceAttr(cmsAlertMetricDataSourceId, "total_count", "1"),
					resource.TestCheckResourceAttrPair(cmsAlertMetricDataSourceId, "metrics.0.alert_metric_id", cmsAlertMetricAllDataSourceId, "metrics.0.id"),
				),
			},
			{
				Config: testAccCmsAlertMetricFilteredConfig("",
					"  group = data.alicloud_cms_alert_metric.all.metrics.0.group\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(cmsAlertMetricDataSourceId, "group", cmsAlertMetricAllDataSourceId, "metrics.0.group"),
					checkCmsAlertMetricGroupFiltered(cmsAlertMetricAllDataSourceId, cmsAlertMetricDataSourceId),
				),
			},
			{
				Config: testAccCmsAlertMetricFilteredConfig("",
					"  group = \"${data.alicloud_cms_alert_metric.all.metrics.0.group}-fake\"\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsAlertMetricDataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(cmsAlertMetricDataSourceId, "metrics.#", "0"),
					resource.TestCheckResourceAttr(cmsAlertMetricDataSourceId, "total_count", "0"),
				),
			},
			{
				Config: testAccCmsAlertMetricFilteredConfig("",
					"  ids = [\"${data.alicloud_cms_alert_metric.all.metrics.0.id}_fake\"]\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsAlertMetricDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrSet(cmsAlertMetricDataSourceId, "ids.0"),
					resource.TestCheckResourceAttr(cmsAlertMetricDataSourceId, "metrics.#", "0"),
					resource.TestCheckResourceAttr(cmsAlertMetricDataSourceId, "total_count", "0"),
				),
			},
			{
				Config: testAccCmsAlertMetricFilteredConfig("",
					"  ids = [data.alicloud_cms_alert_metric.all.metrics.0.id, \"${data.alicloud_cms_alert_metric.all.metrics.0.id}_fake\"]\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsAlertMetricDataSourceId, "ids.#", "2"),
					resource.TestCheckResourceAttrPair(cmsAlertMetricDataSourceId, "ids.0", cmsAlertMetricAllDataSourceId, "metrics.0.id"),
					resource.TestCheckResourceAttrSet(cmsAlertMetricDataSourceId, "ids.1"),
					resource.TestCheckResourceAttr(cmsAlertMetricDataSourceId, "metrics.#", "1"),
					resource.TestCheckResourceAttr(cmsAlertMetricDataSourceId, "total_count", "1"),
				),
			},
			{
				Config: testAccCmsAlertMetricFilteredConfig("",
					"  ids = []\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsAlertMetricDataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(cmsAlertMetricDataSourceId, "metrics.#", "0"),
					resource.TestCheckResourceAttr(cmsAlertMetricDataSourceId, "total_count", "0"),
				),
			},
			{
				Config: testAccCmsAlertMetricDetailsConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsAlertMetricDetailsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(cmsAlertMetricDetailsDataSourceId, "metrics.#", "1"),
					checkCmsAlertMetricDetails(cmsAlertMetricAllDataSourceId, cmsAlertMetricDetailsDataSourceId),
				),
			},
		},
	})
}

// TestAccAliCloudCmsAlertMetricDataSourceOutputFile verifies that output_file
// exports the matched alert metrics and is overwritten with an empty JSON array
// when a later read matches nothing.
func TestAccAliCloudCmsAlertMetricDataSourceOutputFile(t *testing.T) {
	outputFile := filepath.Join(t.TempDir(), "cms_alert_metrics.json")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Hangzhou})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertMetricFilteredConfig("", fmt.Sprintf(
					"  ids         = [data.alicloud_cms_alert_metric.all.metrics.0.id]\n  output_file = %q\n", outputFile)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsAlertMetricDataSourceId, "metrics.#", "1"),
					checkCmsAlertMetricOutputFile(outputFile, 1),
				),
			},
			{
				Config: testAccCmsAlertMetricFilteredConfig("", fmt.Sprintf(
					"  ids         = [\"${data.alicloud_cms_alert_metric.all.metrics.0.id}_fake\"]\n  output_file = %q\n", outputFile)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsAlertMetricDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrSet(cmsAlertMetricDataSourceId, "ids.0"),
					resource.TestCheckResourceAttr(cmsAlertMetricDataSourceId, "metrics.#", "0"),
					checkCmsAlertMetricOutputFile(outputFile, 0),
				),
			},
		},
	})
}

func checkCmsAlertMetricCompleteResult(dataSource string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[dataSource]
		if !ok {
			return fmt.Errorf("%s is not found in the state", dataSource)
		}
		attributes := rs.Primary.Attributes
		idsCount, err := cmsAlertMetricIntAttribute(attributes, "ids.#")
		if err != nil {
			return err
		}
		metricsCount, err := cmsAlertMetricIntAttribute(attributes, "metrics.#")
		if err != nil {
			return err
		}
		totalCount, err := cmsAlertMetricIntAttribute(attributes, "total_count")
		if err != nil {
			return err
		}
		if idsCount == 0 {
			return fmt.Errorf("%s returned no alert metrics, so the query cannot prove a real result", dataSource)
		}
		if idsCount != metricsCount || idsCount != totalCount {
			return fmt.Errorf("%s is inconsistent: ids=%d, metrics=%d, total_count=%d", dataSource, idsCount, metricsCount, totalCount)
		}
		seen := make(map[string]bool, metricsCount)
		for i := 0; i < metricsCount; i++ {
			id := attributes[fmt.Sprintf("ids.%d", i)]
			metricId := attributes[fmt.Sprintf("metrics.%d.alert_metric_id", i)]
			if id == "" || id != metricId {
				return fmt.Errorf("%s index %d is misaligned: ids=%q, metrics.0.alert_metric_id=%q", dataSource, i, id, metricId)
			}
			if seen[id] {
				return fmt.Errorf("%s returned duplicate alert metric id %q", dataSource, id)
			}
			seen[id] = true
		}
		return nil
	}
}

func checkCmsAlertMetricGroupFiltered(allDataSource, filteredDataSource string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		all, ok := state.RootModule().Resources[allDataSource]
		if !ok {
			return fmt.Errorf("%s is not found in the state", allDataSource)
		}
		filtered, ok := state.RootModule().Resources[filteredDataSource]
		if !ok {
			return fmt.Errorf("%s is not found in the state", filteredDataSource)
		}
		group := filtered.Primary.Attributes["group"]
		if group == "" {
			return fmt.Errorf("%s did not keep the configured group", filteredDataSource)
		}

		allCount, err := cmsAlertMetricIntAttribute(all.Primary.Attributes, "metrics.#")
		if err != nil {
			return err
		}
		expected := make(map[string]bool)
		for i := 0; i < allCount; i++ {
			if value := all.Primary.Attributes[fmt.Sprintf("metrics.%d.group", i)]; value == group {
				expected[all.Primary.Attributes[fmt.Sprintf("metrics.%d.alert_metric_id", i)]] = true
			}
		}
		if len(expected) == 0 {
			return fmt.Errorf("%s returned no metric in group %q, so the filter cannot be verified", allDataSource, group)
		}

		filteredCount, err := cmsAlertMetricIntAttribute(filtered.Primary.Attributes, "metrics.#")
		if err != nil {
			return err
		}
		if filteredCount != len(expected) {
			return fmt.Errorf("%s returned %d metrics in group %q, expected %d", filteredDataSource, filteredCount, group, len(expected))
		}
		for i := 0; i < filteredCount; i++ {
			id := filtered.Primary.Attributes[fmt.Sprintf("metrics.%d.alert_metric_id", i)]
			if !expected[id] {
				return fmt.Errorf("%s returned alert metric %q that does not belong to group %q", filteredDataSource, id, group)
			}
			if value := filtered.Primary.Attributes[fmt.Sprintf("metrics.%d.group", i)]; value != group {
				return fmt.Errorf("%s returned alert metric %q with group %q, expected %q", filteredDataSource, id, value, group)
			}
		}
		return nil
	}
}

func checkCmsAlertMetricDetails(noDetailsDataSource, detailsDataSource string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		plain, ok := state.RootModule().Resources[noDetailsDataSource]
		if !ok {
			return fmt.Errorf("%s is not found in the state", noDetailsDataSource)
		}
		details, ok := state.RootModule().Resources[detailsDataSource]
		if !ok {
			return fmt.Errorf("%s is not found in the state", detailsDataSource)
		}
		detailFields := []string{"expr_template.#", "filters.#", "params.#"}

		plainCount, err := cmsAlertMetricIntAttribute(plain.Primary.Attributes, "metrics.#")
		if err != nil {
			return err
		}
		for i := 0; i < plainCount; i++ {
			for _, field := range detailFields {
				key := fmt.Sprintf("metrics.%d.%s", i, field)
				if value := plain.Primary.Attributes[key]; value != "" && value != "0" {
					return fmt.Errorf("%s returned %s without include_details, so the flag did not gate the detail attributes", noDetailsDataSource, key)
				}
			}
		}

		detailsCount, err := cmsAlertMetricIntAttribute(details.Primary.Attributes, "metrics.#")
		if err != nil {
			return err
		}
		if detailsCount != 1 {
			return fmt.Errorf("%s returned %d alert metrics, expected the single requested metric", detailsDataSource, detailsCount)
		}
		for _, field := range detailFields {
			key := fmt.Sprintf("metrics.0.%s", field)
			if value := details.Primary.Attributes[key]; value != "" && value != "0" {
				return nil
			}
		}
		return fmt.Errorf("%s returned no detail attributes although include_details is true", detailsDataSource)
	}
}

func checkCmsAlertMetricOutputFile(outputFile string, expected int) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		content, err := os.ReadFile(outputFile)
		if err != nil {
			return fmt.Errorf("reading output_file %s: %w", outputFile, err)
		}
		var records []map[string]interface{}
		if err := json.Unmarshal(content, &records); err != nil {
			return fmt.Errorf("decoding output_file %s: %w", outputFile, err)
		}
		if len(records) != expected {
			return fmt.Errorf("output_file %s contains %d records, expected %d", outputFile, len(records), expected)
		}
		if expected > 0 {
			if id, _ := records[0]["alertMetricId"].(string); id == "" {
				return fmt.Errorf("output_file %s does not carry the alert metric id", outputFile)
			}
		}
		return nil
	}
}

func cmsAlertMetricIntAttribute(attributes map[string]string, key string) (int, error) {
	raw, ok := attributes[key]
	if !ok || raw == "" {
		return 0, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("decoding %s=%q: %w", key, raw, err)
	}
	return value, nil
}

func testAccCmsAlertMetricAllConfig() string {
	return `
data "alicloud_cms_alert_metric" "all" {
}
`
}

func testAccCmsAlertMetricFilteredConfig(extraDataSources, defaultArguments string) string {
	return fmt.Sprintf(`
data "alicloud_cms_alert_metric" "all" {
}
%s
data "alicloud_cms_alert_metric" "default" {
%s}
`, extraDataSources, defaultArguments)
}

func testAccCmsAlertMetricDetailsConfig() string {
	return `
data "alicloud_cms_alert_metric" "all" {
}

data "alicloud_cms_alert_metric" "details" {
  ids             = [data.alicloud_cms_alert_metric.all.metrics.0.id]
  include_details = true
}
`
}

// The unit scenarios below drive the Framework data source Read against a real
// *client.AliyunClient whose CMS ROA transport is pointed at an in-process
// httptest server, following the sibling alert metric groups harness. They
// prove that cancellation aborts the in-flight request and that the provider
// level max_retry_timeout bounds the single read budget.

type cmsAlertMetricCallLog struct {
	mu    sync.Mutex
	calls int
}

func (l *cmsAlertMetricCallLog) record() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.calls++
}

func (l *cmsAlertMetricCallLog) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.calls
}

func cmsAlertMetricTestClient(t *testing.T, handler http.HandlerFunc, configure func(*config.Config)) (*tfclient.AliyunClient, *cmsAlertMetricCallLog) {
	t.Helper()
	log := &cmsAlertMetricCallLog{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/alertMetrics") {
			t.Errorf("unexpected request path %q", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		log.record()
		handler(w, r)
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
	if configure != nil {
		configure(cfg)
	}
	client, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("cms", endpoint)
	return client, log
}

type cmsAlertMetricHarness struct {
	dataSource datasource.DataSource
	schemaResp datasource.SchemaResponse
	objType    tftypes.Object
}

func newCmsAlertMetricHarness(t *testing.T, client *tfclient.AliyunClient) *cmsAlertMetricHarness {
	t.Helper()
	ctx := context.Background()
	ds := cloudmonitorservice.NewAlertMetricsDataSource()
	configurable, ok := ds.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement datasource.DataSourceWithConfigure", ds)
	}
	var configureResp datasource.ConfigureResponse
	configurable.Configure(ctx, datasource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the data source: %v", configureResp.Diagnostics)
	}
	var schemaResp datasource.SchemaResponse
	ds.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	return &cmsAlertMetricHarness{dataSource: ds, schemaResp: schemaResp, objType: objType}
}

func (h *cmsAlertMetricHarness) configValue(overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(h.objType.AttributeTypes))
	for name, typ := range h.objType.AttributeTypes {
		if value, ok := overrides[name]; ok {
			values[name] = value
			continue
		}
		values[name] = tftypes.NewValue(typ, nil)
	}
	return tftypes.NewValue(h.objType, values)
}

func (h *cmsAlertMetricHarness) read(ctx context.Context) *datasource.ReadResponse {
	return h.readConfig(ctx, nil)
}

func (h *cmsAlertMetricHarness) readConfig(ctx context.Context, overrides map[string]tftypes.Value) *datasource.ReadResponse {
	req := datasource.ReadRequest{Config: tfsdk.Config{Schema: h.schemaResp.Schema, Raw: h.configValue(overrides)}}
	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: h.schemaResp.Schema, Raw: tftypes.NewValue(h.objType, nil)}}
	h.dataSource.Read(ctx, req, resp)
	return resp
}

func cmsAlertMetricStringListValue(t *testing.T, h *cmsAlertMetricHarness, name string, elements []string) tftypes.Value {
	t.Helper()
	listType, ok := h.objType.AttributeTypes[name].(tftypes.List)
	if !ok {
		t.Fatalf("schema attribute %q is %T, want tftypes.List", name, h.objType.AttributeTypes[name])
	}
	values := make([]tftypes.Value, 0, len(elements))
	for _, element := range elements {
		values = append(values, tftypes.NewValue(listType.ElementType, element))
	}
	return tftypes.NewValue(listType, values)
}

func cmsAlertMetricErrorText(resp *datasource.ReadResponse) string {
	parts := make([]string, 0, resp.Diagnostics.ErrorsCount())
	for _, d := range resp.Diagnostics.Errors() {
		parts = append(parts, d.Summary()+": "+d.Detail())
	}
	return strings.Join(parts, "; ")
}

func TestUnitCmsAlertMetricReadCancellationAbortsInFlightRequest(t *testing.T) {
	started := make(chan struct{}, 1)
	aborted := make(chan struct{}, 1)
	client, log := cmsAlertMetricTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		select {
		case <-r.Context().Done():
			aborted <- struct{}{}
		case <-time.After(10 * time.Second):
		}
	}, nil)
	h := newCmsAlertMetricHarness(t, client)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	var resp *datasource.ReadResponse
	go func() {
		resp = h.read(ctx)
		close(done)
	}()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("the alert metrics request was never sent")
	}
	start := time.Now()
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Read did not return after the operation was cancelled")
	}
	select {
	case <-aborted:
	case <-time.After(3 * time.Second):
		t.Fatal("the in-flight HTTP request was not aborted by the cancellation")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("Read took %s after cancellation, want a prompt return", elapsed)
	}
	if !resp.Diagnostics.HasError() {
		t.Fatal("Read succeeded, want a cancellation diagnostic")
	}
	if text := cmsAlertMetricErrorText(resp); !strings.Contains(text, "context canceled") {
		t.Fatalf("diagnostics = %q, want context canceled", text)
	}
	if got := log.count(); got != 1 {
		t.Fatalf("ListAlertMetrics was called %d times, want 1", got)
	}
}

func TestUnitCmsAlertMetricReadHonorsMaxRetryTimeout(t *testing.T) {
	aborted := make(chan struct{}, 1)
	client, log := cmsAlertMetricTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(1500 * time.Millisecond):
		case <-r.Context().Done():
			aborted <- struct{}{}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []interface{}{}, "totalCount": float64(0),
		}); err != nil {
			t.Errorf("encoding ListAlertMetrics response: %v", err)
		}
	}, func(cfg *config.Config) {
		cfg.MaxRetryTimeout = 1
	})
	h := newCmsAlertMetricHarness(t, client)
	start := time.Now()
	resp := h.read(context.Background())
	elapsed := time.Since(start)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Read succeeded, want the configured retry timeout")
	}
	if text := cmsAlertMetricErrorText(resp); !strings.Contains(text, "deadline exceeded") {
		t.Fatalf("diagnostics = %q, want deadline exceeded", text)
	}
	if elapsed > 4*time.Second {
		t.Fatalf("Read took %s, want the one-second max_retry_timeout to bound the request wait", elapsed)
	}
	select {
	case <-aborted:
	case <-time.After(3 * time.Second):
		t.Fatal("the in-flight HTTP request was not aborted when the retry timeout expired")
	}
	if got := log.count(); got != 1 {
		t.Fatalf("ListAlertMetrics was called %d times, want 1", got)
	}
}

func cmsAlertMetricStateStringList(t *testing.T, resp *datasource.ReadResponse, name string) []string {
	t.Helper()
	var list types.List
	if diags := resp.State.GetAttribute(context.Background(), path.Root(name), &list); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	values := make([]string, 0, len(list.Elements()))
	for _, element := range list.Elements() {
		if value, ok := element.(types.String); ok {
			values = append(values, value.ValueString())
		}
	}
	return values
}

func TestUnitCmsAlertMetricReadReturnsDeterministicOrder(t *testing.T) {
	call := 0
	client, _ := cmsAlertMetricTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		call++
		rows := []interface{}{}
		if call == 1 {
			rows = []interface{}{
				map[string]interface{}{"alertMetricId": "metric-b", "group": "group-1"},
				map[string]interface{}{"alertMetricId": "metric-a", "group": "group-1"},
			}
		} else {
			rows = []interface{}{
				map[string]interface{}{"alertMetricId": "metric-a", "group": "group-1"},
				map[string]interface{}{"alertMetricId": "metric-b", "group": "group-1"},
			}
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"data": rows, "totalCount": float64(2),
		}); err != nil {
			t.Errorf("encoding ListAlertMetrics response: %v", err)
		}
	}, nil)
	h := newCmsAlertMetricHarness(t, client)
	for run := 1; run <= 2; run++ {
		resp := h.read(context.Background())
		if resp.Diagnostics.HasError() {
			t.Fatalf("run %d diagnostics: %s", run, cmsAlertMetricErrorText(resp))
		}
		ids := cmsAlertMetricStateStringList(t, resp, "ids")
		if len(ids) != 2 || ids[0] != "metric-a" || ids[1] != "metric-b" {
			t.Fatalf("run %d ids = %v, want [metric-a metric-b] regardless of the API order", run, ids)
		}
	}
}

func TestUnitCmsAlertMetricReadPreservesConfiguredIds(t *testing.T) {
	client, log := cmsAlertMetricTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []interface{}{
				map[string]interface{}{"alertMetricId": "metric-a", "group": "group-1"},
				map[string]interface{}{"alertMetricId": "metric-b", "group": "group-1"},
			},
			"totalCount": float64(2),
		}); err != nil {
			t.Errorf("encoding ListAlertMetrics response: %v", err)
		}
	}, nil)
	h := newCmsAlertMetricHarness(t, client)
	configuredIds := []string{"metric-b", "missing", "metric-a", "metric-b", ""}
	resp := h.readConfig(context.Background(), map[string]tftypes.Value{
		"ids": cmsAlertMetricStringListValue(t, h, "ids", configuredIds),
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("diagnostics: %s", cmsAlertMetricErrorText(resp))
	}
	stateIds := cmsAlertMetricStateStringList(t, resp, "ids")
	if len(stateIds) != len(configuredIds) {
		t.Fatalf("state ids = %v, want configured ids %v", stateIds, configuredIds)
	}
	for i := range configuredIds {
		if stateIds[i] != configuredIds[i] {
			t.Fatalf("state ids = %v, want configured ids %v", stateIds, configuredIds)
		}
	}
	var totalCount types.Int64
	if diags := resp.State.GetAttribute(context.Background(), path.Root("total_count"), &totalCount); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", "total_count", diags)
	}
	if totalCount.ValueInt64() != 2 {
		t.Fatalf("state total_count = %d, want 2", totalCount.ValueInt64())
	}
	var metrics types.List
	if diags := resp.State.GetAttribute(context.Background(), path.Root("metrics"), &metrics); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", "metrics", diags)
	}
	if len(metrics.Elements()) != 2 {
		t.Fatalf("state metrics has %d elements, want 2", len(metrics.Elements()))
	}
	if got := log.count(); got != 1 {
		t.Fatalf("ListAlertMetrics was called %d times, want 1", got)
	}
}

func TestUnitCmsAlertMetricReadPreservesNullConfiguredIds(t *testing.T) {
	client, log := cmsAlertMetricTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("ListAlertMetrics was called for ids containing only null elements")
		http.NotFound(w, r)
	}, nil)
	h := newCmsAlertMetricHarness(t, client)
	listType := h.objType.AttributeTypes["ids"].(tftypes.List)
	resp := h.readConfig(context.Background(), map[string]tftypes.Value{
		"ids": tftypes.NewValue(listType, []tftypes.Value{
			tftypes.NewValue(listType.ElementType, nil),
			tftypes.NewValue(listType.ElementType, nil),
		}),
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("diagnostics: %s", cmsAlertMetricErrorText(resp))
	}
	if got := log.count(); got != 0 {
		t.Fatalf("ListAlertMetrics was called %d times, want 0", got)
	}
	var stateIds types.List
	if diags := resp.State.GetAttribute(context.Background(), path.Root("ids"), &stateIds); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", "ids", diags)
	}
	if len(stateIds.Elements()) != 2 {
		t.Fatalf("state ids = %v, want two null elements", stateIds)
	}
	for i, element := range stateIds.Elements() {
		value, ok := element.(types.String)
		if !ok || !value.IsNull() {
			t.Fatalf("state ids[%d] = %v, want null", i, element)
		}
	}
	var totalCount types.Int64
	if diags := resp.State.GetAttribute(context.Background(), path.Root("total_count"), &totalCount); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", "total_count", diags)
	}
	if totalCount.ValueInt64() != 0 {
		t.Fatalf("state total_count = %d, want 0", totalCount.ValueInt64())
	}
	var metrics types.List
	if diags := resp.State.GetAttribute(context.Background(), path.Root("metrics"), &metrics); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", "metrics", diags)
	}
	if len(metrics.Elements()) != 0 {
		t.Fatalf("state metrics has %d elements, want 0", len(metrics.Elements()))
	}
}

func TestUnitCmsAlertMetricReadRejectsIncompleteOrFailedResponses(t *testing.T) {
	cases := []struct {
		name           string
		response       map[string]interface{}
		wantErr        string
		preserveOutput bool
	}{
		{
			name: "missing totalCount",
			response: map[string]interface{}{
				"data": []interface{}{map[string]interface{}{"alertMetricId": "metric-a", "group": "group-1"}},
			},
			wantErr: "no totalCount",
		},
		{
			name: "fewer rows than totalCount",
			response: map[string]interface{}{
				"data":       []interface{}{map[string]interface{}{"alertMetricId": "metric-a", "group": "group-1"}},
				"totalCount": float64(2),
			},
			wantErr: "1 of 2 alert metrics",
		},
		{
			name: "non-empty nextToken",
			response: map[string]interface{}{
				"data":       []interface{}{map[string]interface{}{"alertMetricId": "metric-a", "group": "group-1"}},
				"totalCount": float64(1),
				"nextToken":  "next-page",
			},
			wantErr: "non-empty nextToken",
		},
		{
			name: "malformed totalCount",
			response: map[string]interface{}{
				"data":       []interface{}{},
				"totalCount": "not-a-number",
			},
			wantErr: "invalid totalCount",
		},
		{
			name: "malformed duration",
			response: map[string]interface{}{
				"data": []interface{}{map[string]interface{}{
					"alertMetricId": "metric-a", "duration": "not-a-number",
				}},
				"totalCount": float64(1),
			},
			wantErr: "converting duration",
		},
		{
			name: "empty duration",
			response: map[string]interface{}{
				"data": []interface{}{map[string]interface{}{
					"alertMetricId": "metric-a", "duration": "",
				}},
				"totalCount": float64(1),
			},
			wantErr:        "converting duration",
			preserveOutput: true,
		},
		{
			name: "malformed parameter width",
			response: map[string]interface{}{
				"data": []interface{}{map[string]interface{}{
					"alertMetricId": "metric-a",
					"params":        []interface{}{map[string]interface{}{"name": "p", "maxWidth": "wide"}},
				}},
				"totalCount": float64(1),
			},
			wantErr: "maxWidth",
		},
		{
			name: "empty maximum parameter width",
			response: map[string]interface{}{
				"data": []interface{}{map[string]interface{}{
					"alertMetricId": "metric-a",
					"params":        []interface{}{map[string]interface{}{"name": "p", "maxWidth": ""}},
				}},
				"totalCount": float64(1),
			},
			wantErr:        "maxWidth",
			preserveOutput: true,
		},
		{
			name: "empty minimum parameter width",
			response: map[string]interface{}{
				"data": []interface{}{map[string]interface{}{
					"alertMetricId": "metric-a",
					"params":        []interface{}{map[string]interface{}{"name": "p", "minWidth": ""}},
				}},
				"totalCount": float64(1),
			},
			wantErr:        "minWidth",
			preserveOutput: true,
		},
		{
			name: "non-success response",
			response: map[string]interface{}{
				"success": false,
				"code":    "ParameterInvalid",
				"message": "backend rejected the request",
			},
			wantErr: "backend rejected the request",
		},
		{
			name: "terminal resource not found with empty message",
			response: map[string]interface{}{
				"Code":    "ResourceNotFound",
				"Message": "",
			},
			wantErr: "failed, code: ResourceNotFound",
		},
		{
			name: "non-success envelope rejected by the local guard",
			response: map[string]interface{}{
				"success":    false,
				"message":    "",
				"data":       []interface{}{map[string]interface{}{"alertMetricId": "metric-a", "group": "group-1"}},
				"totalCount": float64(1),
			},
			wantErr: "failed, code:",
		},
		{
			name: "non-array data",
			response: map[string]interface{}{
				"data":       "not-an-array",
				"totalCount": float64(0),
			},
			wantErr: "instead of an array",
		},
		{
			name: "non-object data element",
			response: map[string]interface{}{
				"data": []interface{}{
					map[string]interface{}{"alertMetricId": "metric-a", "group": "group-1"},
					"junk",
				},
				"totalCount": float64(1),
			},
			wantErr: "instead of an object",
		},
		{
			name: "missing data field",
			response: map[string]interface{}{
				"totalCount": float64(0),
			},
			wantErr: "no data field",
		},
		{
			name: "entry without alertMetricId",
			response: map[string]interface{}{
				"data":       []interface{}{map[string]interface{}{"group": "group-1"}},
				"totalCount": float64(1),
			},
			wantErr: "without alertMetricId",
		},
		{
			name: "capitalized non-success code with empty message",
			response: map[string]interface{}{
				"Code":       "ParameterInvalid",
				"Message":    "",
				"data":       []interface{}{map[string]interface{}{"alertMetricId": "metric-a", "group": "group-1"}},
				"totalCount": float64(1),
			},
			wantErr: "failed, code: ParameterInvalid",
		},
		{
			name: "capitalized success flag false with empty message",
			response: map[string]interface{}{
				"Success":    false,
				"Message":    "",
				"data":       []interface{}{map[string]interface{}{"alertMetricId": "metric-a", "group": "group-1"}},
				"totalCount": float64(1),
			},
			wantErr: "failed, code:",
		},
		{
			name: "string success flag false with empty message",
			response: map[string]interface{}{
				"success":    "false",
				"message":    "",
				"data":       []interface{}{map[string]interface{}{"alertMetricId": "metric-a", "group": "group-1"}},
				"totalCount": float64(1),
			},
			wantErr: "failed, code:",
		},
		{
			name: "unrecognized success flag",
			response: map[string]interface{}{
				"success":    "maybe",
				"message":    "",
				"data":       []interface{}{map[string]interface{}{"alertMetricId": "metric-a", "group": "group-1"}},
				"totalCount": float64(1),
			},
			wantErr: "unrecognized success value",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, log := cmsAlertMetricTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(tc.response); err != nil {
					t.Errorf("encoding ListAlertMetrics response: %v", err)
				}
			}, nil)
			h := newCmsAlertMetricHarness(t, client)
			outputFile := filepath.Join(t.TempDir(), "cms_alert_metrics.json")
			if tc.preserveOutput {
				if err := os.WriteFile(outputFile, []byte("sentinel"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			resp := h.readConfig(context.Background(), map[string]tftypes.Value{
				"output_file": tftypes.NewValue(h.objType.AttributeTypes["output_file"], outputFile),
			})
			if !resp.Diagnostics.HasError() {
				t.Fatal("Read succeeded, want a diagnostic")
			}
			if text := cmsAlertMetricErrorText(resp); !strings.Contains(text, tc.wantErr) {
				t.Fatalf("diagnostics = %q, want substring %q", text, tc.wantErr)
			}
			if !resp.State.Raw.IsNull() {
				t.Fatalf("state = %v, want no partial state after a failed read", resp.State.Raw)
			}
			if tc.preserveOutput {
				content, err := os.ReadFile(outputFile)
				if err != nil {
					t.Fatal(err)
				}
				if string(content) != "sentinel" {
					t.Fatalf("output_file was overwritten: %q", string(content))
				}
			} else if _, err := os.Stat(outputFile); !os.IsNotExist(err) {
				t.Fatalf("output_file %s exists after a failed read (stat error: %v)", outputFile, err)
			}
			if got := log.count(); got != 1 {
				t.Fatalf("ListAlertMetrics was called %d times, want 1", got)
			}
		})
	}
}

func TestUnitCmsAlertMetricReadExplicitFalseIncludeDetails(t *testing.T) {
	client, log := cmsAlertMetricTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		includeDetails := r.URL.Query().Get("includeDetails")
		if includeDetails != "false" {
			t.Errorf("includeDetails query = %q, want %q", includeDetails, "false")
		}
		row := map[string]interface{}{"alertMetricId": "metric-a", "group": "group-1"}
		if includeDetails != "false" {
			row["exprTemplate"] = []interface{}{map[string]interface{}{"tpl": "tpl", "type": "SIMPLE_EXPR_TPL"}}
			row["filters"] = []interface{}{map[string]interface{}{"dim": "dim"}}
			row["params"] = []interface{}{map[string]interface{}{"name": "param"}}
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []interface{}{row}, "totalCount": float64(1),
		}); err != nil {
			t.Errorf("encoding ListAlertMetrics response: %v", err)
		}
	}, nil)
	h := newCmsAlertMetricHarness(t, client)
	resp := h.readConfig(context.Background(), map[string]tftypes.Value{
		"include_details": tftypes.NewValue(h.objType.AttributeTypes["include_details"], false),
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("diagnostics: %s", cmsAlertMetricErrorText(resp))
	}
	if got := log.count(); got != 1 {
		t.Fatalf("ListAlertMetrics was called %d times, want 1", got)
	}

	var metrics types.List
	if diags := resp.State.GetAttribute(context.Background(), path.Root("metrics"), &metrics); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", "metrics", diags)
	}
	elements := metrics.Elements()
	if len(elements) != 1 {
		t.Fatalf("state metrics = %d, want 1", len(elements))
	}
	object, ok := elements[0].(types.Object)
	if !ok {
		t.Fatalf("state metrics[0] is %T, want types.Object", elements[0])
	}
	attributes := object.Attributes()
	for _, name := range []string{"expr_template", "filters", "params"} {
		list, ok := attributes[name].(types.List)
		if !ok {
			t.Fatalf("state metrics[0].%s is %T, want types.List", name, attributes[name])
		}
		if len(list.Elements()) != 0 {
			t.Fatalf("state metrics[0].%s has %d elements, want none when include_details is false", name, len(list.Elements()))
		}
	}
}

func TestUnitCmsAlertMetricReadEmptyIdsSkipsRequestAndExportsEmptyList(t *testing.T) {
	client, log := cmsAlertMetricTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("ListAlertMetrics was called for an explicitly empty ids list")
		http.NotFound(w, r)
	}, nil)
	h := newCmsAlertMetricHarness(t, client)
	outputFile := filepath.Join(t.TempDir(), "cms_alert_metrics.json")
	resp := h.readConfig(context.Background(), map[string]tftypes.Value{
		"ids":         cmsAlertMetricStringListValue(t, h, "ids", []string{}),
		"output_file": tftypes.NewValue(h.objType.AttributeTypes["output_file"], outputFile),
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("diagnostics: %s", cmsAlertMetricErrorText(resp))
	}
	if got := log.count(); got != 0 {
		t.Fatalf("ListAlertMetrics was called %d times, want 0", got)
	}
	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("reading output_file %s: %v", outputFile, err)
	}
	var records []map[string]interface{}
	if err := json.Unmarshal(content, &records); err != nil {
		t.Fatalf("decoding output_file %s: %v", outputFile, err)
	}
	if len(records) != 0 {
		t.Fatalf("output_file %s contains %d records, want 0", outputFile, len(records))
	}
	if ids := cmsAlertMetricStateStringList(t, resp, "ids"); len(ids) != 0 {
		t.Fatalf("state ids = %v, want empty", ids)
	}
	var totalCount types.Int64
	if diags := resp.State.GetAttribute(context.Background(), path.Root("total_count"), &totalCount); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", "total_count", diags)
	}
	if totalCount.ValueInt64() != 0 {
		t.Fatalf("state total_count = %d, want 0", totalCount.ValueInt64())
	}
	var metrics types.List
	if diags := resp.State.GetAttribute(context.Background(), path.Root("metrics"), &metrics); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", "metrics", diags)
	}
	if len(metrics.Elements()) != 0 {
		t.Fatalf("state metrics has %d elements, want 0", len(metrics.Elements()))
	}
}

func TestUnitCmsAlertMetricReadRetriesForbidden(t *testing.T) {
	var attempts int32
	client, log := cmsAlertMetricTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if atomic.AddInt32(&attempts, 1) == 1 {
			w.WriteHeader(http.StatusForbidden)
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Code": "Forbidden", "Message": "",
			}); err != nil {
				t.Errorf("encoding the Forbidden response: %v", err)
			}
			return
		}
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"data":       []interface{}{map[string]interface{}{"alertMetricId": "metric-a", "group": "group-1"}},
			"totalCount": float64(1),
		}); err != nil {
			t.Errorf("encoding ListAlertMetrics response: %v", err)
		}
	}, func(cfg *config.Config) {
		cfg.MaxRetryTimeout = 30
	})
	h := newCmsAlertMetricHarness(t, client)
	resp := h.read(context.Background())
	if resp.Diagnostics.HasError() {
		t.Fatalf("diagnostics: %s", cmsAlertMetricErrorText(resp))
	}
	if got := log.count(); got != 2 {
		t.Fatalf("ListAlertMetrics was called %d times, want 2 (Forbidden then success)", got)
	}
	if ids := cmsAlertMetricStateStringList(t, resp, "ids"); len(ids) != 1 || ids[0] != "metric-a" {
		t.Fatalf("state ids = %v, want [metric-a]", ids)
	}
}

func TestUnitCmsAlertMetricReadRetriesTransientErrorEnvelopes(t *testing.T) {
	cases := []struct {
		name     string
		response map[string]interface{}
	}{
		{
			name: "lowercase Forbidden envelope",
			response: map[string]interface{}{
				"success": false, "code": "Forbidden", "message": "",
			},
		},
		{
			name: "capitalized FrequencyLimit envelope",
			response: map[string]interface{}{
				"Success": false, "Code": "FrequencyLimit", "Message": "",
			},
		},
		{
			name: "InternalUnknownError code envelope",
			response: map[string]interface{}{
				"Code": "InternalUnknownError", "Message": "",
			},
		},
		{
			name: "InternalError code envelope with empty message",
			response: map[string]interface{}{
				"Code": "InternalError", "Message": "",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var attempts int32
			client, log := cmsAlertMetricTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				response := tc.response
				if atomic.AddInt32(&attempts, 1) > 1 {
					response = map[string]interface{}{
						"data":       []interface{}{map[string]interface{}{"alertMetricId": "metric-a", "group": "group-1"}},
						"totalCount": float64(1),
					}
				}
				if err := json.NewEncoder(w).Encode(response); err != nil {
					t.Errorf("encoding ListAlertMetrics response: %v", err)
				}
			}, func(cfg *config.Config) {
				cfg.MaxRetryTimeout = 30
			})
			h := newCmsAlertMetricHarness(t, client)
			resp := h.read(context.Background())
			if resp.Diagnostics.HasError() {
				t.Fatalf("diagnostics: %s", cmsAlertMetricErrorText(resp))
			}
			if got := log.count(); got != 2 {
				t.Fatalf("ListAlertMetrics was called %d times, want 2 (transient envelope then success)", got)
			}
			if ids := cmsAlertMetricStateStringList(t, resp, "ids"); len(ids) != 1 || ids[0] != "metric-a" {
				t.Fatalf("state ids = %v, want [metric-a]", ids)
			}
		})
	}
}

func TestUnitCmsAlertMetricReadBoundsServerErrorRetries(t *testing.T) {
	for _, tc := range []struct {
		name      string
		code      string
		message   string
		envelope  bool
		zeroCap   bool
		wantCalls int
	}{
		{name: "InternalUnknownError HTTP 500 default budget", code: "InternalUnknownError", message: "service unavailable", wantCalls: 3},
		{name: "InternalUnknownError 2xx envelope default budget", code: "InternalUnknownError", message: "service unavailable", envelope: true, wantCalls: 3},
		{name: "InternalUnknownError HTTP 500 zero cap", code: "InternalUnknownError", message: "service unavailable", zeroCap: true, wantCalls: 1},
		{name: "InternalUnknownError 2xx envelope zero cap", code: "InternalUnknownError", message: "service unavailable", envelope: true, zeroCap: true, wantCalls: 1},
		{name: "InternalError HTTP 500 default budget", code: "InternalError", message: "service unavailable", wantCalls: 3},
		{name: "InternalError 2xx empty message default budget", code: "InternalError", envelope: true, wantCalls: 3},
		{name: "InternalError 2xx nonempty message default budget", code: "InternalError", message: "service unavailable", envelope: true, wantCalls: 3},
		{name: "InternalError HTTP 500 zero cap", code: "InternalError", message: "service unavailable", zeroCap: true, wantCalls: 1},
		{name: "InternalError 2xx empty message zero cap", code: "InternalError", envelope: true, zeroCap: true, wantCalls: 1},
		{name: "InternalError 2xx nonempty message zero cap", code: "InternalError", message: "service unavailable", envelope: true, zeroCap: true, wantCalls: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.zeroCap {
				t.Setenv("ALICLOUD_RETRY_MAX_5XX", "0")
			}
			client, log := cmsAlertMetricTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if !tc.envelope {
					w.WriteHeader(http.StatusInternalServerError)
				}
				if err := json.NewEncoder(w).Encode(map[string]interface{}{
					"Code": tc.code, "Message": tc.message,
				}); err != nil {
					t.Errorf("encoding %s response: %v", tc.code, err)
				}
			}, func(cfg *config.Config) {
				cfg.MaxRetryTimeout = 30
			})
			h := newCmsAlertMetricHarness(t, client)
			resp := h.read(context.Background())
			if !resp.Diagnostics.HasError() {
				t.Fatal("Read succeeded, want persistent server error to fail")
			}
			if got := log.count(); got != tc.wantCalls {
				t.Fatalf("ListAlertMetrics was called %d times, want %d", got, tc.wantCalls)
			}
			if !resp.State.Raw.IsNull() {
				t.Fatalf("state = %v, want no state after persistent failure", resp.State.Raw)
			}
		})
	}
}

func TestUnitCmsAlertMetricReadAcceptsSuccessEnvelopes(t *testing.T) {
	cases := []struct {
		name     string
		envelope map[string]interface{}
	}{
		{name: "boolean success", envelope: map[string]interface{}{"success": true}},
		{name: "capitalized boolean success", envelope: map[string]interface{}{"Success": true}},
		{name: "string success", envelope: map[string]interface{}{"success": "true"}},
		{name: "lowercase success code", envelope: map[string]interface{}{"code": "200"}},
		{name: "capitalized success code", envelope: map[string]interface{}{"Code": "Success"}},
		{name: "no envelope", envelope: map[string]interface{}{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			response := map[string]interface{}{
				"data":       []interface{}{map[string]interface{}{"alertMetricId": "metric-a", "group": "group-1"}},
				"totalCount": float64(1),
			}
			for key, value := range tc.envelope {
				response[key] = value
			}
			client, log := cmsAlertMetricTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(response); err != nil {
					t.Errorf("encoding ListAlertMetrics response: %v", err)
				}
			}, nil)
			h := newCmsAlertMetricHarness(t, client)
			resp := h.read(context.Background())
			if resp.Diagnostics.HasError() {
				t.Fatalf("diagnostics: %s", cmsAlertMetricErrorText(resp))
			}
			if got := log.count(); got != 1 {
				t.Fatalf("ListAlertMetrics was called %d times, want 1", got)
			}
			if ids := cmsAlertMetricStateStringList(t, resp, "ids"); len(ids) != 1 || ids[0] != "metric-a" {
				t.Fatalf("state ids = %v, want [metric-a]", ids)
			}
		})
	}
}

func TestUnitCmsAlertMetricReadAcceptsEmptyCollection(t *testing.T) {
	client, log := cmsAlertMetricTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []interface{}{}, "totalCount": float64(0),
		}); err != nil {
			t.Errorf("encoding ListAlertMetrics response: %v", err)
		}
	}, nil)
	h := newCmsAlertMetricHarness(t, client)
	resp := h.read(context.Background())
	if resp.Diagnostics.HasError() {
		t.Fatalf("diagnostics: %s", cmsAlertMetricErrorText(resp))
	}
	if got := log.count(); got != 1 {
		t.Fatalf("ListAlertMetrics was called %d times, want 1", got)
	}
	if ids := cmsAlertMetricStateStringList(t, resp, "ids"); len(ids) != 0 {
		t.Fatalf("state ids = %v, want empty", ids)
	}
	var totalCount types.Int64
	if diags := resp.State.GetAttribute(context.Background(), path.Root("total_count"), &totalCount); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", "total_count", diags)
	}
	if totalCount.ValueInt64() != 0 {
		t.Fatalf("state total_count = %d, want 0", totalCount.ValueInt64())
	}
}

func TestUnitCmsAlertMetricReadRejectsNullSuccessEnvelope(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  string
	}{
		{name: "lowercase null success", key: "success"},
		{name: "capitalized null success", key: "Success"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			outputFile := filepath.Join(t.TempDir(), "cms_alert_metrics.json")
			if err := os.WriteFile(outputFile, []byte("sentinel"), 0o600); err != nil {
				t.Fatal(err)
			}
			response := map[string]interface{}{
				"message":    "",
				"data":       []interface{}{map[string]interface{}{"alertMetricId": "metric-a", "group": "group-1"}},
				"totalCount": float64(1),
			}
			response[tc.key] = nil
			client, log := cmsAlertMetricTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(response); err != nil {
					t.Errorf("encoding ListAlertMetrics response: %v", err)
				}
			}, nil)
			h := newCmsAlertMetricHarness(t, client)
			resp := h.readConfig(context.Background(), map[string]tftypes.Value{
				"output_file": tftypes.NewValue(h.objType.AttributeTypes["output_file"], outputFile),
			})
			if !resp.Diagnostics.HasError() {
				t.Fatal("Read succeeded, want a diagnostic for null success")
			}
			if text := cmsAlertMetricErrorText(resp); !strings.Contains(strings.ToLower(text), "unrecognized success value") {
				t.Fatalf("diagnostics = %q, want unrecognized success value", text)
			}
			if !resp.State.Raw.IsNull() {
				t.Fatalf("state = %v, want no partial state after a failed read", resp.State.Raw)
			}
			content, err := os.ReadFile(outputFile)
			if err != nil {
				t.Fatal(err)
			}
			if string(content) != "sentinel" {
				t.Fatalf("output_file was overwritten: %q", string(content))
			}
			if got := log.count(); got != 1 {
				t.Fatalf("ListAlertMetrics was called %d times, want 1", got)
			}
		})
	}
}

func TestUnitCmsAlertMetricReadRejectsMalformedNestedDetails(t *testing.T) {
	cases := []struct {
		name    string
		item    map[string]interface{}
		wantErr string
	}{
		{
			name:    "filters not an array",
			item:    map[string]interface{}{"alertMetricId": "m1", "filters": "junk"},
			wantErr: "expected an array of objects",
		},
		{
			name:    "filters non-object element",
			item:    map[string]interface{}{"alertMetricId": "m1", "filters": []interface{}{"junk"}},
			wantErr: "expected an object",
		},
		{
			name:    "params values non-object element",
			item:    map[string]interface{}{"alertMetricId": "m1", "params": []interface{}{map[string]interface{}{"name": "p", "values": []interface{}{"junk"}}}},
			wantErr: "expected an object",
		},
		{
			name:    "filters supportedOpts non-object element",
			item:    map[string]interface{}{"alertMetricId": "m1", "filters": []interface{}{map[string]interface{}{"dim": "d", "supportedOpts": []interface{}{"junk"}}}},
			wantErr: "expected an object",
		},
		{
			name:    "exprTemplate wrong type",
			item:    map[string]interface{}{"alertMetricId": "m1", "exprTemplate": "junk"},
			wantErr: "expected an object or an array of objects",
		},
		{
			name:    "extInfo not an object",
			item:    map[string]interface{}{"alertMetricId": "m1", "extInfo": "junk"},
			wantErr: "expected an object",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, log := cmsAlertMetricTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(map[string]interface{}{
					"data":       []interface{}{tc.item},
					"totalCount": float64(1),
				}); err != nil {
					t.Errorf("encoding ListAlertMetrics response: %v", err)
				}
			}, nil)
			h := newCmsAlertMetricHarness(t, client)
			outputFile := filepath.Join(t.TempDir(), "cms_alert_metrics.json")
			resp := h.readConfig(context.Background(), map[string]tftypes.Value{
				"output_file": tftypes.NewValue(h.objType.AttributeTypes["output_file"], outputFile),
			})
			if !resp.Diagnostics.HasError() {
				t.Fatal("Read succeeded, want a diagnostic for malformed nested details")
			}
			if text := cmsAlertMetricErrorText(resp); !strings.Contains(text, tc.wantErr) {
				t.Fatalf("diagnostics = %q, want substring %q", text, tc.wantErr)
			}
			if !resp.State.Raw.IsNull() {
				t.Fatalf("state = %v, want no partial state after a failed read", resp.State.Raw)
			}
			if _, err := os.Stat(outputFile); !os.IsNotExist(err) {
				t.Fatalf("output_file %s exists after a failed read (stat error: %v)", outputFile, err)
			}
			if got := log.count(); got != 1 {
				t.Fatalf("ListAlertMetrics was called %d times, want 1", got)
			}
		})
	}
}

func TestUnitCmsAlertMetricReadRejectsNonStringNextToken(t *testing.T) {
	client, log := cmsAlertMetricTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"data":       []interface{}{},
			"totalCount": float64(0),
			"nextToken":  float64(123),
		}); err != nil {
			t.Errorf("encoding ListAlertMetrics response: %v", err)
		}
	}, nil)
	h := newCmsAlertMetricHarness(t, client)
	resp := h.read(context.Background())
	if !resp.Diagnostics.HasError() {
		t.Fatal("Read succeeded, want a diagnostic for a non-string nextToken")
	}
	if text := cmsAlertMetricErrorText(resp); !strings.Contains(text, "instead of a string") {
		t.Fatalf("diagnostics = %q, want instead of a string", text)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("state = %v, want no partial state after a failed read", resp.State.Raw)
	}
	if got := log.count(); got != 1 {
		t.Fatalf("ListAlertMetrics was called %d times, want 1", got)
	}
}

func TestUnitCmsAlertMetricReadAcceptsNestedShapes(t *testing.T) {
	cases := []struct {
		name string
		item map[string]interface{}
	}{
		{
			name: "exprTemplate object with empty details",
			item: map[string]interface{}{
				"alertMetricId": "m1",
				"exprTemplate":  map[string]interface{}{"tpl": "tpl", "type": "SIMPLE_EXPR_TPL"},
				"filters":       []interface{}{},
				"params":        []interface{}{},
				"extInfo":       nil,
			},
		},
		{
			name: "exprTemplate array and empty nested lists",
			item: map[string]interface{}{
				"alertMetricId": "m1",
				"exprTemplate":  []interface{}{map[string]interface{}{"tpl": "tpl", "type": "SIMPLE_EXPR_TPL"}},
				"filters":       []interface{}{map[string]interface{}{"dim": "d", "supportedOpts": []interface{}{}}},
				"params":        []interface{}{map[string]interface{}{"name": "p", "values": []interface{}{}}},
				"extInfo":       map[string]interface{}{},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, log := cmsAlertMetricTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(map[string]interface{}{
					"data":       []interface{}{tc.item},
					"totalCount": float64(1),
				}); err != nil {
					t.Errorf("encoding ListAlertMetrics response: %v", err)
				}
			}, nil)
			h := newCmsAlertMetricHarness(t, client)
			resp := h.read(context.Background())
			if resp.Diagnostics.HasError() {
				t.Fatalf("diagnostics: %s", cmsAlertMetricErrorText(resp))
			}
			if got := log.count(); got != 1 {
				t.Fatalf("ListAlertMetrics was called %d times, want 1", got)
			}
			if ids := cmsAlertMetricStateStringList(t, resp, "ids"); len(ids) != 1 || ids[0] != "m1" {
				t.Fatalf("state ids = %v, want [m1]", ids)
			}
		})
	}
}

func TestUnitCmsAlertMetricReadMapsCompleteMetricDetails(t *testing.T) {
	client, log := cmsAlertMetricTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []interface{}{map[string]interface{}{
				"alertMetricId": "metric-a",
				"baseUnit":      "seconds",
				"duration":      float64(365),
				"filters": []interface{}{map[string]interface{}{
					"dim": "status", "labelDisabled": true, "dimDisabled": false,
				}},
				"params": []interface{}{
					map[string]interface{}{
						"name": "env", "placeholderCn": "请输入值", "placeholderEn": "Enter value",
						"maxWidth": nil, "minWidth": float64(0),
					},
					map[string]interface{}{"name": "absent-widths"},
				},
			}},
			"totalCount": float64(1),
		}); err != nil {
			t.Errorf("encoding ListAlertMetrics response: %v", err)
		}
	}, nil)
	h := newCmsAlertMetricHarness(t, client)
	resp := h.readConfig(context.Background(), map[string]tftypes.Value{
		"include_details": tftypes.NewValue(h.objType.AttributeTypes["include_details"], true),
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("diagnostics: %s", cmsAlertMetricErrorText(resp))
	}
	var metrics types.List
	if diags := resp.State.GetAttribute(context.Background(), path.Root("metrics"), &metrics); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", "metrics", diags)
	}
	if len(metrics.Elements()) != 1 {
		t.Fatalf("state metrics has %d elements, want 1", len(metrics.Elements()))
	}
	metric := metrics.Elements()[0].(types.Object).Attributes()
	if got := metric["base_unit"].(types.String).ValueString(); got != "seconds" {
		t.Fatalf("base_unit = %q, want seconds", got)
	}
	if got := metric["duration"].(types.Int64).ValueInt64(); got != 365 {
		t.Fatalf("duration = %d, want 365", got)
	}
	filters := metric["filters"].(types.List).Elements()
	if len(filters) != 1 {
		t.Fatalf("filters has %d elements, want 1", len(filters))
	}
	filter := filters[0].(types.Object).Attributes()
	if !filter["label_disabled"].(types.Bool).ValueBool() {
		t.Fatal("label_disabled = false, want true")
	}
	if filter["dim_disabled"].(types.Bool).ValueBool() {
		t.Fatal("dim_disabled = true, want false")
	}
	params := metric["params"].(types.List).Elements()
	if len(params) != 2 {
		t.Fatalf("params has %d elements, want 2", len(params))
	}
	param := params[0].(types.Object).Attributes()
	if got := param["placeholder_cn"].(types.String).ValueString(); got != "请输入值" {
		t.Fatalf("placeholder_cn = %q, want 请输入值", got)
	}
	if got := param["placeholder_en"].(types.String).ValueString(); got != "Enter value" {
		t.Fatalf("placeholder_en = %q, want Enter value", got)
	}
	if !param["max_width"].(types.Int64).IsNull() {
		t.Fatalf("max_width = %v, want null", param["max_width"])
	}
	if got := param["min_width"].(types.Int64).ValueInt64(); got != 0 {
		t.Fatalf("min_width = %d, want 0", got)
	}
	absentParam := params[1].(types.Object).Attributes()
	for _, name := range []string{"max_width", "min_width"} {
		if !absentParam[name].(types.Int64).IsNull() {
			t.Fatalf("absent %s = %v, want null", name, absentParam[name])
		}
	}
	if got := log.count(); got != 1 {
		t.Fatalf("ListAlertMetrics was called %d times, want 1", got)
	}
}

func TestUnitCmsAlertMetricReadRejectsEntryWithoutIdPreservesOutputFile(t *testing.T) {
	outputFile := filepath.Join(t.TempDir(), "cms_alert_metrics.json")
	if err := os.WriteFile(outputFile, []byte("sentinel"), 0o600); err != nil {
		t.Fatal(err)
	}
	client, log := cmsAlertMetricTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"data":       []interface{}{map[string]interface{}{"group": "group-1"}},
			"totalCount": float64(1),
		}); err != nil {
			t.Errorf("encoding ListAlertMetrics response: %v", err)
		}
	}, nil)
	h := newCmsAlertMetricHarness(t, client)
	resp := h.readConfig(context.Background(), map[string]tftypes.Value{
		"output_file": tftypes.NewValue(h.objType.AttributeTypes["output_file"], outputFile),
	})
	if !resp.Diagnostics.HasError() {
		t.Fatal("Read succeeded, want a diagnostic for an entry without alertMetricId")
	}
	if text := cmsAlertMetricErrorText(resp); !strings.Contains(text, "without alertMetricId") {
		t.Fatalf("diagnostics = %q, want without alertMetricId", text)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("state = %v, want no partial state after a failed read", resp.State.Raw)
	}
	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "sentinel" {
		t.Fatalf("output_file was overwritten: %q", string(content))
	}
	if got := log.count(); got != 1 {
		t.Fatalf("ListAlertMetrics was called %d times, want 1", got)
	}
}
