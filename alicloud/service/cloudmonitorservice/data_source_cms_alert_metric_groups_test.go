package cloudmonitorservice_test

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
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
	fwschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	terraform "github.com/hashicorp/terraform-plugin-testing/terraform"
)

const cmsAlertMetricGroupsDataSourceId = "data.alicloud_cms_alert_metric_groups.default"

// TestAccAliCloudCmsAlertMetricGroups_basic covers the read-only alert metric
// groups data source. The groups are predefined by CloudMonitor, so nothing is
// provisioned: every step reads the account listing and checks a different
// filter combination. The include_details step asserts that the detail lists
// exist for every group, the ids steps pin the local ID filter against groups
// returned by the same listing, the datasource_type steps reuse the data
// source types of the first group so no environment-specific enum is
// hardcoded, and the last step checks the output_file content.
func TestAccAliCloudCmsAlertMetricGroups_basic(t *testing.T) {
	outputFile := filepath.Join(t.TempDir(), "cms_alert_metric_groups.json")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertMetricGroupsAllConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(cmsAlertMetricGroupsDataSourceId, "id"),
					checkCmsAlertMetricGroupsGroupCount(cmsAlertMetricGroupsDataSourceId, 1),
					resource.TestCheckResourceAttrSet(cmsAlertMetricGroupsDataSourceId, "groups.0.alert_metric_group_id"),
					resource.TestCheckResourceAttrSet(cmsAlertMetricGroupsDataSourceId, "groups.0.order_index"),
					resource.TestCheckResourceAttrPair(cmsAlertMetricGroupsDataSourceId, "ids.#", cmsAlertMetricGroupsDataSourceId, "groups.#"),
					// include_details defaults to false, so the service must not
					// report the shared params and filters for any group.
					checkCmsAlertMetricGroupsNoDetails(cmsAlertMetricGroupsDataSourceId),
				),
			},
			{
				Config: testAccCmsAlertMetricGroupsDetailsConfig(),
				Check: resource.ComposeTestCheckFunc(
					checkCmsAlertMetricGroupsGroupCount(cmsAlertMetricGroupsDataSourceId, 1),
					checkCmsAlertMetricGroupsDetailsPresent(cmsAlertMetricGroupsDataSourceId),
				),
			},
			{
				Config: testAccCmsAlertMetricGroupsIdsConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsAlertMetricGroupsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(cmsAlertMetricGroupsDataSourceId, "groups.#", "1"),
					resource.TestCheckResourceAttrPair(cmsAlertMetricGroupsDataSourceId, "groups.0.alert_metric_group_id",
						"data.alicloud_cms_alert_metric_groups.all", "groups.0.alert_metric_group_id"),
				),
			},
			{
				Config: testAccCmsAlertMetricGroupsMultiIdsConfig(),
				Check: resource.ComposeTestCheckFunc(
					checkCmsAlertMetricGroupsPairIds(cmsAlertMetricGroupsDataSourceId, 2),
					resource.TestCheckResourceAttrPair(cmsAlertMetricGroupsDataSourceId, "ids.0",
						"data.alicloud_cms_alert_metric_groups.all", "groups.0.alert_metric_group_id"),
					resource.TestCheckResourceAttrPair(cmsAlertMetricGroupsDataSourceId, "ids.1",
						"data.alicloud_cms_alert_metric_groups.all", "groups.1.alert_metric_group_id"),
				),
			},
			{
				Config: testAccCmsAlertMetricGroupsDatasourceTypeConfig(),
				Check: resource.ComposeTestCheckFunc(
					checkCmsAlertMetricGroupsGroupCount(cmsAlertMetricGroupsDataSourceId, 1),
					cmsAlertMetricGroupsContainsId(cmsAlertMetricGroupsDataSourceId, "ids",
						"data.alicloud_cms_alert_metric_groups.all", "groups.0.alert_metric_group_id"),
					checkCmsAlertMetricGroupsDatasourceTypeMembers(cmsAlertMetricGroupsDataSourceId,
						"data.alicloud_cms_alert_metric_groups.all", "groups.0.datasource_types"),
				),
			},
			{
				Config: testAccCmsAlertMetricGroupsNoMatchDatasourceTypeConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsAlertMetricGroupsDataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(cmsAlertMetricGroupsDataSourceId, "groups.#", "0"),
				),
			},
			{
				Config: testAccCmsAlertMetricGroupsOutputFileConfig(outputFile),
				Check: resource.ComposeTestCheckFunc(
					checkCmsAlertMetricGroupsGroupCount(cmsAlertMetricGroupsDataSourceId, 1),
					checkCmsAlertMetricGroupsOutputFileNonEmpty(outputFile),
				),
			},
		},
	})
}

// TestAccAliCloudCmsAlertMetricGroups_empty verifies that an explicitly empty
// ids list matches nothing instead of widening the query to the whole account,
// and that the export is rewritten as an empty JSON array.
func TestAccAliCloudCmsAlertMetricGroups_empty(t *testing.T) {
	outputFile := filepath.Join(t.TempDir(), "cms_alert_metric_groups_empty.json")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsAlertMetricGroupsAllConfig(),
				Check: resource.ComposeTestCheckFunc(
					checkCmsAlertMetricGroupsGroupCount(cmsAlertMetricGroupsDataSourceId, 1),
				),
			},
			{
				Config: testAccCmsAlertMetricGroupsEmptyIdsConfig(outputFile),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsAlertMetricGroupsDataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(cmsAlertMetricGroupsDataSourceId, "groups.#", "0"),
					checkCmsAlertMetricGroupsOutputFileEmpty(outputFile),
				),
			},
		},
	})
}

func testAccCmsAlertMetricGroupsAllConfig() string {
	return `
data "alicloud_cms_alert_metric_groups" "default" {}
`
}

func testAccCmsAlertMetricGroupsDetailsConfig() string {
	return `
data "alicloud_cms_alert_metric_groups" "default" {
  include_details = true
}
`
}

func testAccCmsAlertMetricGroupsIdsConfig() string {
	return `
data "alicloud_cms_alert_metric_groups" "all" {}

data "alicloud_cms_alert_metric_groups" "default" {
  ids = [data.alicloud_cms_alert_metric_groups.all.groups[0].alert_metric_group_id]
}
`
}

func testAccCmsAlertMetricGroupsMultiIdsConfig() string {
	return `
data "alicloud_cms_alert_metric_groups" "all" {}

data "alicloud_cms_alert_metric_groups" "default" {
  ids = [
    data.alicloud_cms_alert_metric_groups.all.groups[0].alert_metric_group_id,
    data.alicloud_cms_alert_metric_groups.all.groups[1].alert_metric_group_id,
  ]
}
`
}

// testAccCmsAlertMetricGroupsDatasourceTypeConfig derives the filter from the
// first group's datasource_types instead of hardcoding a data source type that
// is not part of the verified contract. The service may return a separated
// list such as "ecs,rds,k8s" or a JSON array string, so the tokens are
// extracted before one is used as the single-type filter.
func testAccCmsAlertMetricGroupsDatasourceTypeConfig() string {
	return `
locals {
  alert_metric_group_types = regexall("[A-Za-z0-9_.:-]+", data.alicloud_cms_alert_metric_groups.all.groups[0].datasource_types)
  alert_metric_group_type  = local.alert_metric_group_types[0]
}

data "alicloud_cms_alert_metric_groups" "all" {}

data "alicloud_cms_alert_metric_groups" "default" {
  datasource_type = local.alert_metric_group_type
}
`
}

func testAccCmsAlertMetricGroupsNoMatchDatasourceTypeConfig() string {
	return `
data "alicloud_cms_alert_metric_groups" "default" {
  datasource_type = "tf-testacc-no-such-datasource-type"
}
`
}

func testAccCmsAlertMetricGroupsOutputFileConfig(outputFile string) string {
	return fmt.Sprintf(`
data "alicloud_cms_alert_metric_groups" "default" {
  output_file = %q
}
`, outputFile)
}

func testAccCmsAlertMetricGroupsEmptyIdsConfig(outputFile string) string {
	return fmt.Sprintf(`
data "alicloud_cms_alert_metric_groups" "default" {
  ids         = []
  output_file = %q
}
`, outputFile)
}

// cmsAlertMetricGroupsContainsId asserts that the ids list of target contains
// the value of one attribute of another data source, so the filter result can
// be checked without hardcoding an environment-specific group ID.
func cmsAlertMetricGroupsContainsId(target, listAttr, source, sourceAttr string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		targetResource, ok := state.RootModule().Resources[target]
		if !ok {
			return fmt.Errorf("%s is missing from the state", target)
		}
		sourceResource, ok := state.RootModule().Resources[source]
		if !ok {
			return fmt.Errorf("%s is missing from the state", source)
		}
		want, ok := sourceResource.Primary.Attributes[sourceAttr]
		if !ok || want == "" {
			return fmt.Errorf("%s.%s is missing from the state", source, sourceAttr)
		}
		count, err := strconv.Atoi(targetResource.Primary.Attributes[listAttr+".#"])
		if err != nil {
			return fmt.Errorf("%s.%s.# is not an integer: %w", target, listAttr, err)
		}
		for i := 0; i < count; i++ {
			if targetResource.Primary.Attributes[fmt.Sprintf("%s.%d", listAttr, i)] == want {
				return nil
			}
		}
		return fmt.Errorf("%s.%s does not contain %s=%q", target, listAttr, sourceAttr, want)
	}
}

// checkCmsAlertMetricGroupsGroupCount asserts that at least min groups were
// returned. A count attribute alone is not enough: "0" is a non-empty string,
// so TestCheckResourceAttrSet on groups.# would pass for an empty listing.
func checkCmsAlertMetricGroupsGroupCount(target string, min int) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		targetResource, ok := state.RootModule().Resources[target]
		if !ok {
			return fmt.Errorf("%s is missing from the state", target)
		}
		count, err := strconv.Atoi(targetResource.Primary.Attributes["groups.#"])
		if err != nil {
			return fmt.Errorf("%s.groups.# is not an integer: %w", target, err)
		}
		if count < min {
			return fmt.Errorf("%s returned %d alert metric groups, want at least %d", target, count, min)
		}
		return nil
	}
}

// checkCmsAlertMetricGroupsNoDetails asserts that the default include_details
// value leaves params and filters empty for every returned group, not only the
// first one.
func checkCmsAlertMetricGroupsNoDetails(target string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		targetResource, ok := state.RootModule().Resources[target]
		if !ok {
			return fmt.Errorf("%s is missing from the state", target)
		}
		attributes := targetResource.Primary.Attributes
		count, err := strconv.Atoi(attributes["groups.#"])
		if err != nil {
			return fmt.Errorf("%s.groups.# is not an integer: %w", target, err)
		}
		for i := 0; i < count; i++ {
			for _, attr := range []string{"params", "filters"} {
				key := fmt.Sprintf("groups.%d.%s.#", i, attr)
				value, ok := attributes[key]
				if !ok {
					return fmt.Errorf("%s.%s is missing from the state", target, key)
				}
				if value != "0" {
					return fmt.Errorf("%s.%s = %s with include_details=false, want 0", target, key, value)
				}
			}
		}
		return nil
	}
}

// checkCmsAlertMetricGroupsPairIds asserts that ids and groups have the same
// expected length and that ids[i] is the ID of groups[i].
func checkCmsAlertMetricGroupsPairIds(target string, want int) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		targetResource, ok := state.RootModule().Resources[target]
		if !ok {
			return fmt.Errorf("%s is missing from the state", target)
		}
		attributes := targetResource.Primary.Attributes
		idsCount, err := strconv.Atoi(attributes["ids.#"])
		if err != nil {
			return fmt.Errorf("%s.ids.# is not an integer: %w", target, err)
		}
		groupsCount, err := strconv.Atoi(attributes["groups.#"])
		if err != nil {
			return fmt.Errorf("%s.groups.# is not an integer: %w", target, err)
		}
		if idsCount != want || groupsCount != want {
			return fmt.Errorf("%s returned ids=%d groups=%d, want %d of each", target, idsCount, groupsCount, want)
		}
		for i := 0; i < want; i++ {
			if got, wantID := attributes[fmt.Sprintf("ids.%d", i)], attributes[fmt.Sprintf("groups.%d.alert_metric_group_id", i)]; got != wantID {
				return fmt.Errorf("%s.ids[%d]=%q does not match groups[%d].alert_metric_group_id=%q", target, i, got, i, wantID)
			}
		}
		return nil
	}
}

var cmsAlertMetricGroupsTokenPattern = regexp.MustCompile(`[A-Za-z0-9_.:-]+`)

func cmsAlertMetricGroupsFirstTypeToken(raw string) string {
	tokens := cmsAlertMetricGroupsTokenPattern.FindAllString(raw, -1)
	if len(tokens) == 0 {
		return ""
	}
	return tokens[0]
}

func cmsAlertMetricGroupsTypesContain(raw, want string) bool {
	for _, token := range cmsAlertMetricGroupsTokenPattern.FindAllString(raw, -1) {
		if strings.EqualFold(token, want) {
			return true
		}
	}
	return false
}

// checkCmsAlertMetricGroupsDatasourceTypeMembers asserts that every returned
// group supports the datasource_type filter derived from the source listing,
// so a server that ignored the parameter cannot leak groups of other types.
func checkCmsAlertMetricGroupsDatasourceTypeMembers(target, source, sourceAttr string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		targetResource, ok := state.RootModule().Resources[target]
		if !ok {
			return fmt.Errorf("%s is missing from the state", target)
		}
		sourceResource, ok := state.RootModule().Resources[source]
		if !ok {
			return fmt.Errorf("%s is missing from the state", source)
		}
		filter := cmsAlertMetricGroupsFirstTypeToken(sourceResource.Primary.Attributes[sourceAttr])
		if filter == "" {
			return fmt.Errorf("%s.%s has no data source type token", source, sourceAttr)
		}
		attributes := targetResource.Primary.Attributes
		count, err := strconv.Atoi(attributes["groups.#"])
		if err != nil {
			return fmt.Errorf("%s.groups.# is not an integer: %w", target, err)
		}
		if count == 0 {
			return fmt.Errorf("%s returned no groups for datasource_type %q", target, filter)
		}
		for i := 0; i < count; i++ {
			raw := attributes[fmt.Sprintf("groups.%d.datasource_types", i)]
			if !cmsAlertMetricGroupsTypesContain(raw, filter) {
				return fmt.Errorf("%s.groups[%d].datasource_types=%q does not contain the filter %q", target, i, raw, filter)
			}
		}
		return nil
	}
}

// checkCmsAlertMetricGroupsDetailsPresent asserts that include_details returns
// at least one shared parameter or filter across all groups, and that the
// exported detail entries carry their identifying fields. The catalog is
// account-wide, so the check aggregates over every group instead of requiring
// details on the first one.
func checkCmsAlertMetricGroupsDetailsPresent(target string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		targetResource, ok := state.RootModule().Resources[target]
		if !ok {
			return fmt.Errorf("%s is missing from the state", target)
		}
		attributes := targetResource.Primary.Attributes
		count, err := strconv.Atoi(attributes["groups.#"])
		if err != nil {
			return fmt.Errorf("%s.groups.# is not an integer: %w", target, err)
		}
		total := 0
		for i := 0; i < count; i++ {
			params, _ := strconv.Atoi(attributes[fmt.Sprintf("groups.%d.params.#", i)])
			for j := 0; j < params; j++ {
				if attributes[fmt.Sprintf("groups.%d.params.%d.name", i, j)] == "" {
					return fmt.Errorf("%s groups[%d].params[%d] has no name", target, i, j)
				}
				total++
			}
			filters, _ := strconv.Atoi(attributes[fmt.Sprintf("groups.%d.filters.#", i)])
			for j := 0; j < filters; j++ {
				if attributes[fmt.Sprintf("groups.%d.filters.%d.dim", i, j)] == "" &&
					attributes[fmt.Sprintf("groups.%d.filters.%d.opt", i, j)] == "" {
					return fmt.Errorf("%s groups[%d].filters[%d] has neither dim nor opt", target, i, j)
				}
				total++
			}
		}
		if total == 0 {
			return fmt.Errorf("include_details returned no params or filters for any of the %d groups of %s", count, target)
		}
		return nil
	}
}

func checkCmsAlertMetricGroupsOutputFileNonEmpty(file string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		records, err := readCmsAlertMetricGroupsOutputFile(file)
		if err != nil {
			return err
		}
		if len(records) == 0 {
			return fmt.Errorf("output_file %s contains no alert metric groups", file)
		}
		for i, record := range records {
			if id, _ := record["alertMetricGroupId"].(string); id == "" {
				return fmt.Errorf("output_file %s entry %d has no alertMetricGroupId", file, i)
			}
		}
		return nil
	}
}

func checkCmsAlertMetricGroupsOutputFileEmpty(file string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		records, err := readCmsAlertMetricGroupsOutputFile(file)
		if err != nil {
			return err
		}
		if len(records) != 0 {
			return fmt.Errorf("output_file %s contains %d alert metric groups, want 0", file, len(records))
		}
		return nil
	}
}

func readCmsAlertMetricGroupsOutputFile(file string) ([]map[string]interface{}, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("output_file %s was not written: %w", file, err)
	}
	var records []map[string]interface{}
	if err := json.Unmarshal(raw, &records); err != nil {
		return nil, fmt.Errorf("output_file %s is not a JSON array: %w", file, err)
	}
	return records, nil
}

// The unit scenarios below drive the Framework data source Read against a real
// *client.AliyunClient whose CMS ROA transport is pointed at an in-process
// httptest server, following the contacts and metric-list harnesses. The
// server records every request, so pagination, filters, state mapping,
// output_file, the wire query and the operation budget are asserted on genuine
// transport behaviour without touching the cloud.

type cmsAlertMetricGroupsRecordedCall struct {
	Method string
	Path   string
	Query  url.Values
}

type cmsAlertMetricGroupsCallLog struct {
	mu    sync.Mutex
	calls []cmsAlertMetricGroupsRecordedCall
}

func (l *cmsAlertMetricGroupsCallLog) record(r *http.Request) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.calls = append(l.calls, cmsAlertMetricGroupsRecordedCall{
		Method: r.Method,
		Path:   r.URL.Path,
		Query:  maps.Clone(r.URL.Query()),
	})
}

func (l *cmsAlertMetricGroupsCallLog) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.calls)
}

func (l *cmsAlertMetricGroupsCallLog) call(i int) cmsAlertMetricGroupsRecordedCall {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.calls[i]
}

func cmsAlertMetricGroupsTestClient(t *testing.T, respond func(index int, query url.Values) map[string]interface{}) (*tfclient.AliyunClient, *cmsAlertMetricGroupsCallLog) {
	t.Helper()
	var calls int32
	return cmsAlertMetricGroupsTestClientWithHandler(t, func(w http.ResponseWriter, r *http.Request) {
		index := int(atomic.AddInt32(&calls, 1)) - 1
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(respond(index, r.URL.Query())); err != nil {
			t.Errorf("encoding ListAlertMetricGroups response: %v", err)
		}
	})
}

func cmsAlertMetricGroupsTestClientWithHandler(t *testing.T, handler http.HandlerFunc) (*tfclient.AliyunClient, *cmsAlertMetricGroupsCallLog) {
	t.Helper()
	return cmsAlertMetricGroupsTestClientWithHandlerConfig(t, handler, nil)
}

func cmsAlertMetricGroupsTestClientWithHandlerConfig(t *testing.T, handler http.HandlerFunc, configure func(*config.Config)) (*tfclient.AliyunClient, *cmsAlertMetricGroupsCallLog) {
	t.Helper()
	log := &cmsAlertMetricGroupsCallLog{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/alertMetricGroups") {
			t.Errorf("unexpected request path %q", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		log.record(r)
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

type cmsAlertMetricGroupsHarness struct {
	dataSource datasource.DataSource
	schema     fwschema.Schema
	objType    tftypes.Object
}

// newCmsAlertMetricGroupsHarness builds the data source through its public
// factory and injects the real AliyunClient through the normal Framework
// Configure hook, so Meta() returns the test client and Read calls the genuine
// context-aware ROA transport.
func newCmsAlertMetricGroupsHarness(t *testing.T, client *tfclient.AliyunClient, readTimeout ...time.Duration) *cmsAlertMetricGroupsHarness {
	t.Helper()
	ctx := context.Background()
	ds := cloudmonitorservice.NewAlertMetricGroupsDataSource()
	if len(readTimeout) > 0 {
		ds = cloudmonitorservice.NewAlertMetricGroupsDataSourceWithReadTimeout(readTimeout[0])
	}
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
	return &cmsAlertMetricGroupsHarness{dataSource: ds, schema: schemaResp.Schema, objType: objType}
}

func (h *cmsAlertMetricGroupsHarness) configValue(overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(h.objType.AttributeTypes))
	for name, typ := range h.objType.AttributeTypes {
		values[name] = tftypes.NewValue(typ, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(h.objType, values)
}

func (h *cmsAlertMetricGroupsHarness) read(ctx context.Context, overrides map[string]tftypes.Value) *datasource.ReadResponse {
	req := datasource.ReadRequest{Config: tfsdk.Config{Schema: h.schema, Raw: h.configValue(overrides)}}
	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: h.schema, Raw: tftypes.NewValue(h.objType, nil)}}
	h.dataSource.Read(ctx, req, resp)
	return resp
}

func cmsAlertMetricGroupsErrorText(resp *datasource.ReadResponse) string {
	parts := make([]string, 0, resp.Diagnostics.ErrorsCount())
	for _, d := range resp.Diagnostics.Errors() {
		parts = append(parts, d.Summary()+": "+d.Detail())
	}
	return strings.Join(parts, "; ")
}

func cmsAlertMetricGroupsAssertStrings(t *testing.T, name string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s = %v, want %v", name, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s = %v, want %v", name, got, want)
		}
	}
}

func cmsAlertMetricGroupsStateString(t *testing.T, state tfsdk.State, name string) string {
	t.Helper()
	var value types.String
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

func cmsAlertMetricGroupsStateStrings(t *testing.T, state tfsdk.State, name string) []string {
	t.Helper()
	var list types.List
	if diags := state.GetAttribute(context.Background(), path.Root(name), &list); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	values := make([]string, 0, len(list.Elements()))
	for i, element := range list.Elements() {
		value, ok := element.(types.String)
		if !ok || value.IsNull() || value.IsUnknown() {
			t.Fatalf("%s[%d] is %v, want a known string", name, i, element)
		}
		values = append(values, value.ValueString())
	}
	return values
}

func cmsAlertMetricGroupsStateObjects(t *testing.T, state tfsdk.State, name string) []types.Object {
	t.Helper()
	var list types.List
	if diags := state.GetAttribute(context.Background(), path.Root(name), &list); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	elements := list.Elements()
	objects := make([]types.Object, 0, len(elements))
	for i, element := range elements {
		object, ok := element.(types.Object)
		if !ok {
			t.Fatalf("%s[%d] is %T, want types.Object", name, i, element)
		}
		objects = append(objects, object)
	}
	return objects
}

func cmsAlertMetricGroupStringAttr(t *testing.T, object types.Object, name string) string {
	t.Helper()
	value, ok := object.Attributes()[name].(types.String)
	if !ok {
		t.Fatalf("attribute %q is %T, want types.String", name, object.Attributes()[name])
	}
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

func cmsAlertMetricGroupInt64Attr(t *testing.T, object types.Object, name string) (int64, bool) {
	t.Helper()
	value, ok := object.Attributes()[name].(types.Int64)
	if !ok {
		t.Fatalf("attribute %q is %T, want types.Int64", name, object.Attributes()[name])
	}
	if value.IsNull() || value.IsUnknown() {
		return 0, false
	}
	return value.ValueInt64(), true
}

func cmsAlertMetricGroupBoolAttr(t *testing.T, object types.Object, name string) (bool, bool) {
	t.Helper()
	value, ok := object.Attributes()[name].(types.Bool)
	if !ok {
		t.Fatalf("attribute %q is %T, want types.Bool", name, object.Attributes()[name])
	}
	if value.IsNull() || value.IsUnknown() {
		return false, false
	}
	return value.ValueBool(), true
}

func cmsAlertMetricGroupObjectsAttr(t *testing.T, object types.Object, name string) []types.Object {
	t.Helper()
	value, ok := object.Attributes()[name].(types.List)
	if !ok {
		t.Fatalf("attribute %q is %T, want types.List", name, object.Attributes()[name])
	}
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	elements := value.Elements()
	objects := make([]types.Object, 0, len(elements))
	for i, element := range elements {
		inner, ok := element.(types.Object)
		if !ok {
			t.Fatalf("%s[%d] is %T, want types.Object", name, i, element)
		}
		objects = append(objects, inner)
	}
	return objects
}

func cmsAlertMetricGroupsGroup(id string, extra map[string]interface{}) map[string]interface{} {
	group := map[string]interface{}{
		"alertMetricGroupId": id,
		"displayNameCn":      "名称-" + id,
		"displayNameEn":      "Name-" + id,
		"datasourceTypes":    "ecs,rds",
		"orderIndex":         float64(1),
		"descriptionCn":      "描述-" + id,
		"descriptionEn":      "Description-" + id,
	}
	for key, value := range extra {
		group[key] = value
	}
	return group
}

func cmsAlertMetricGroupsPage(groups []map[string]interface{}, nextToken, totalCount interface{}) map[string]interface{} {
	page := map[string]interface{}{"data": groups}
	if nextToken != nil {
		page["nextToken"] = nextToken
	}
	if totalCount != nil {
		page["totalCount"] = totalCount
	}
	return page
}

// TestUnitCmsAlertMetricGroupsReadPaginatesWithWireQuery locks the cursor
// pagination and the serialized query: every page carries maxResults and
// includeDetails, the next request carries the previous nextToken, the pages
// are merged in order, and the returned IDs match the response object keys.
func TestUnitCmsAlertMetricGroupsReadPaginatesWithWireQuery(t *testing.T) {
	client, log := cmsAlertMetricGroupsTestClient(t, func(index int, query url.Values) map[string]interface{} {
		if got := query.Get("maxResults"); got != "100" {
			t.Errorf("request %d maxResults = %q, want 100", index, got)
		}
		if got := query.Get("includeDetails"); got != "true" {
			t.Errorf("request %d includeDetails = %q, want true", index, got)
		}
		if got := query.Get("datasourceType"); got != "ecs" {
			t.Errorf("request %d datasourceType = %q, want ecs", index, got)
		}
		if values, ok := query["alertMetricGroupId"]; ok {
			t.Errorf("request %d alertMetricGroupId = %v, want key absent", index, values)
		}
		switch index {
		case 0:
			if values, ok := query["nextToken"]; ok {
				t.Errorf("first request nextToken = %v, want key absent", values)
			}
			return cmsAlertMetricGroupsPage([]map[string]interface{}{
				cmsAlertMetricGroupsGroup("group-1", nil),
				cmsAlertMetricGroupsGroup("group-2", nil),
			}, "page-2", float64(3))
		case 1:
			if got := query.Get("nextToken"); got != "page-2" {
				t.Errorf("second request nextToken = %q, want page-2", got)
			}
			return cmsAlertMetricGroupsPage([]map[string]interface{}{
				cmsAlertMetricGroupsGroup("group-3", nil),
			}, "", float64(3))
		default:
			t.Errorf("unexpected extra request %d", index)
			return cmsAlertMetricGroupsPage([]map[string]interface{}{}, "", nil)
		}
	})
	h := newCmsAlertMetricGroupsHarness(t, client)
	resp := h.read(context.Background(), map[string]tftypes.Value{
		"datasource_type": tftypes.NewValue(tftypes.String, "ecs"),
		"include_details": tftypes.NewValue(tftypes.Bool, true),
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %s", cmsAlertMetricGroupsErrorText(resp))
	}
	if got := log.count(); got != 2 {
		t.Fatalf("ListAlertMetricGroups was called %d times, want 2", got)
	}
	for i := 0; i < log.count(); i++ {
		call := log.call(i)
		if call.Method != http.MethodGet {
			t.Errorf("request %d method = %q, want GET", i, call.Method)
		}
		if !strings.HasSuffix(call.Path, "/alertMetricGroups") {
			t.Errorf("request %d path = %q, want /alertMetricGroups", i, call.Path)
		}
	}
	cmsAlertMetricGroupsAssertStrings(t, "ids", cmsAlertMetricGroupsStateStrings(t, resp.State, "ids"),
		[]string{"group-1", "group-2", "group-3"})
	groups := cmsAlertMetricGroupsStateObjects(t, resp.State, "groups")
	if len(groups) != 3 {
		t.Fatalf("groups has %d entries, want 3", len(groups))
	}
	for i, want := range []string{"group-1", "group-2", "group-3"} {
		if got := cmsAlertMetricGroupStringAttr(t, groups[i], "alert_metric_group_id"); got != want {
			t.Errorf("groups[%d].alert_metric_group_id = %q, want %q", i, got, want)
		}
	}
}

// TestUnitCmsAlertMetricGroupsReadStopsAtReportedTotal locks the totalCount
// stop condition and the default includeDetails wire value: once the reported
// total is reached the loop must not request another page.
func TestUnitCmsAlertMetricGroupsReadStopsAtReportedTotal(t *testing.T) {
	client, log := cmsAlertMetricGroupsTestClient(t, func(index int, query url.Values) map[string]interface{} {
		if index > 0 {
			t.Errorf("unexpected request %d after totalCount was reached", index)
		}
		if got := query.Get("includeDetails"); got != "false" {
			t.Errorf("includeDetails = %q, want false", got)
		}
		return cmsAlertMetricGroupsPage([]map[string]interface{}{
			cmsAlertMetricGroupsGroup("group-1", nil),
			cmsAlertMetricGroupsGroup("group-2", nil),
		}, "page-2", float64(2))
	})
	h := newCmsAlertMetricGroupsHarness(t, client)
	resp := h.read(context.Background(), nil)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %s", cmsAlertMetricGroupsErrorText(resp))
	}
	if got := log.count(); got != 1 {
		t.Fatalf("ListAlertMetricGroups was called %d times, want 1", got)
	}
	cmsAlertMetricGroupsAssertStrings(t, "ids", cmsAlertMetricGroupsStateStrings(t, resp.State, "ids"),
		[]string{"group-1", "group-2"})
}

// TestUnitCmsAlertMetricGroupsReadPaginationTermination covers the other
// cursor termination boundaries: missing, zero and invalid totalCount, a
// truncated page, and a duplicated nextToken.
func TestUnitCmsAlertMetricGroupsReadPaginationTermination(t *testing.T) {
	cases := []struct {
		name      string
		respond   func(index int) map[string]interface{}
		wantCalls int
		wantIDs   []string
		wantErr   string
	}{
		{
			name: "missing totalCount and absent token ends",
			respond: func(index int) map[string]interface{} {
				if index > 0 {
					t.Errorf("unexpected extra request %d", index)
				}
				return cmsAlertMetricGroupsPage([]map[string]interface{}{
					cmsAlertMetricGroupsGroup("group-1", nil),
				}, nil, nil)
			},
			wantCalls: 1,
			wantIDs:   []string{"group-1"},
		},
		{
			name: "reported zero totalCount returns empty",
			respond: func(index int) map[string]interface{} {
				return cmsAlertMetricGroupsPage([]map[string]interface{}{}, nil, float64(0))
			},
			wantCalls: 1,
		},
		{
			name: "invalid totalCount is treated as absent",
			respond: func(index int) map[string]interface{} {
				return cmsAlertMetricGroupsPage([]map[string]interface{}{
					cmsAlertMetricGroupsGroup("group-1", nil),
				}, "", "not-a-number")
			},
			wantCalls: 1,
			wantIDs:   []string{"group-1"},
		},
		{
			name: "truncated page without token is rejected",
			respond: func(index int) map[string]interface{} {
				return cmsAlertMetricGroupsPage([]map[string]interface{}{
					cmsAlertMetricGroupsGroup("group-1", nil),
					cmsAlertMetricGroupsGroup("group-2", nil),
				}, "", float64(3))
			},
			wantCalls: 1,
			wantErr:   "incomplete",
		},
		{
			name: "duplicate token before total is rejected",
			respond: func(index int) map[string]interface{} {
				switch index {
				case 0:
					return cmsAlertMetricGroupsPage([]map[string]interface{}{
						cmsAlertMetricGroupsGroup("group-1", nil),
					}, "same-token", float64(3))
				case 1:
					return cmsAlertMetricGroupsPage([]map[string]interface{}{
						cmsAlertMetricGroupsGroup("group-2", nil),
					}, "same-token", float64(3))
				default:
					t.Errorf("unexpected extra request %d", index)
					return cmsAlertMetricGroupsPage([]map[string]interface{}{}, "", nil)
				}
			},
			wantCalls: 2,
			wantErr:   "incomplete",
		},
		{
			name: "duplicate token without total ends with collected items",
			respond: func(index int) map[string]interface{} {
				switch index {
				case 0:
					return cmsAlertMetricGroupsPage([]map[string]interface{}{
						cmsAlertMetricGroupsGroup("group-1", nil),
					}, "same-token", nil)
				case 1:
					return cmsAlertMetricGroupsPage([]map[string]interface{}{
						cmsAlertMetricGroupsGroup("group-2", nil),
					}, "same-token", nil)
				default:
					t.Errorf("unexpected extra request %d", index)
					return cmsAlertMetricGroupsPage([]map[string]interface{}{}, "", nil)
				}
			},
			wantCalls: 2,
			wantIDs:   []string{"group-1", "group-2"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, log := cmsAlertMetricGroupsTestClient(t, func(index int, query url.Values) map[string]interface{} {
				return tc.respond(index)
			})
			h := newCmsAlertMetricGroupsHarness(t, client)
			resp := h.read(context.Background(), nil)
			if tc.wantErr != "" {
				if !resp.Diagnostics.HasError() {
					t.Fatalf("Read succeeded, want an error containing %q", tc.wantErr)
				}
				if text := cmsAlertMetricGroupsErrorText(resp); !strings.Contains(text, tc.wantErr) {
					t.Fatalf("diagnostics = %q, want substring %q", text, tc.wantErr)
				}
			} else {
				if resp.Diagnostics.HasError() {
					t.Fatalf("Read returned diagnostics: %s", cmsAlertMetricGroupsErrorText(resp))
				}
				cmsAlertMetricGroupsAssertStrings(t, "ids", cmsAlertMetricGroupsStateStrings(t, resp.State, "ids"), tc.wantIDs)
			}
			if got := log.count(); got != tc.wantCalls {
				t.Fatalf("ListAlertMetricGroups was called %d times, want %d", got, tc.wantCalls)
			}
		})
	}
}

// TestUnitCmsAlertMetricGroupsReadPaginationCap locks the maxPages guard: a
// server that keeps returning a new token forever must make the read fail
// instead of returning a partial listing.
func TestUnitCmsAlertMetricGroupsReadPaginationCap(t *testing.T) {
	client, log := cmsAlertMetricGroupsTestClient(t, func(index int, query url.Values) map[string]interface{} {
		if index >= 1000 {
			t.Errorf("unexpected request %d after the pagination cap", index)
			return cmsAlertMetricGroupsPage([]map[string]interface{}{}, "", nil)
		}
		return cmsAlertMetricGroupsPage([]map[string]interface{}{}, fmt.Sprintf("token-%d", index+1), nil)
	})
	h := newCmsAlertMetricGroupsHarness(t, client)
	resp := h.read(context.Background(), nil)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Read succeeded, want a pagination cap error")
	}
	if text := cmsAlertMetricGroupsErrorText(resp); !strings.Contains(text, "did not terminate") {
		t.Fatalf("diagnostics = %q, want a non-termination error", text)
	}
	if got := log.count(); got != 1000 {
		t.Fatalf("ListAlertMetricGroups was called %d times, want 1000", got)
	}
}

// TestUnitCmsAlertMetricGroupsReadFiltersIdsLocally locks the ids branches:
// a single ID is sent as alertMetricGroupId and rechecked locally, several
// IDs are narrowed locally so server decoys cannot widen the result, an
// empty ids list skips the listing, and an omitted ids list returns every
// group.
func TestUnitCmsAlertMetricGroupsReadFiltersIdsLocally(t *testing.T) {
	allGroups := func() []map[string]interface{} {
		return []map[string]interface{}{
			cmsAlertMetricGroupsGroup("group-a", nil),
			cmsAlertMetricGroupsGroup("group-b", nil),
			cmsAlertMetricGroupsGroup("group-c", nil),
			cmsAlertMetricGroupsGroup("group-d", nil),
		}
	}
	cases := []struct {
		name          string
		idsConfigured bool
		ids           []tftypes.Value
		wantQueryID   string
		wantIDs       []string
		wantCalls     int
	}{
		{
			name:          "single id is sent and rechecked locally",
			idsConfigured: true,
			ids:           []tftypes.Value{tftypes.NewValue(tftypes.String, "group-b")},
			wantQueryID:   "group-b",
			wantIDs:       []string{"group-b"},
			wantCalls:     1,
		},
		{
			name:          "multiple ids narrow locally and drop decoys",
			idsConfigured: true,
			ids: []tftypes.Value{
				tftypes.NewValue(tftypes.String, "group-a"),
				tftypes.NewValue(tftypes.String, "group-c"),
			},
			wantIDs:   []string{"group-a", "group-c"},
			wantCalls: 1,
		},
		{
			name:          "empty ids skips the listing",
			idsConfigured: true,
			ids:           []tftypes.Value{},
			wantIDs:       nil,
			wantCalls:     0,
		},
		{
			name:          "omitted ids lists every group",
			idsConfigured: false,
			wantIDs:       []string{"group-a", "group-b", "group-c", "group-d"},
			wantCalls:     1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, log := cmsAlertMetricGroupsTestClient(t, func(index int, query url.Values) map[string]interface{} {
				values, present := query["alertMetricGroupId"]
				if tc.wantQueryID == "" {
					if present {
						t.Errorf("alertMetricGroupId = %v, want key absent", values)
					}
				} else if !present || len(values) != 1 || values[0] != tc.wantQueryID {
					t.Errorf("alertMetricGroupId = %v (present=%t), want exactly %q", values, present, tc.wantQueryID)
				}
				return cmsAlertMetricGroupsPage(allGroups(), nil, float64(len(allGroups())))
			})
			h := newCmsAlertMetricGroupsHarness(t, client)
			overrides := map[string]tftypes.Value{}
			if tc.idsConfigured {
				overrides["ids"] = tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, tc.ids)
			}
			resp := h.read(context.Background(), overrides)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Read returned diagnostics: %s", cmsAlertMetricGroupsErrorText(resp))
			}
			cmsAlertMetricGroupsAssertStrings(t, "ids", cmsAlertMetricGroupsStateStrings(t, resp.State, "ids"), tc.wantIDs)
			groups := cmsAlertMetricGroupsStateObjects(t, resp.State, "groups")
			if len(groups) != len(tc.wantIDs) {
				t.Fatalf("groups has %d entries, want %d", len(groups), len(tc.wantIDs))
			}
			for i, want := range tc.wantIDs {
				if got := cmsAlertMetricGroupStringAttr(t, groups[i], "alert_metric_group_id"); got != want {
					t.Errorf("groups[%d].alert_metric_group_id = %q, want %q", i, got, want)
				}
			}
			if got := log.count(); got != tc.wantCalls {
				t.Fatalf("ListAlertMetricGroups was called %d times, want %d", got, tc.wantCalls)
			}
		})
	}
}

// TestUnitCmsAlertMetricGroupsReadFiltersDatasourceType locks the
// datasource_type filter on both the wire and the result: the parameter is
// sent, every returned group is checked, groups of other types are excluded,
// and a legal non-matching filter yields an empty result without fallback.
func TestUnitCmsAlertMetricGroupsReadFiltersDatasourceType(t *testing.T) {
	groups := func() []map[string]interface{} {
		return []map[string]interface{}{
			cmsAlertMetricGroupsGroup("group-ecs", map[string]interface{}{"datasourceTypes": "ecs,rds"}),
			cmsAlertMetricGroupsGroup("group-json", map[string]interface{}{"datasourceTypes": `["arms_metrics"]`}),
			cmsAlertMetricGroupsGroup("group-sls", map[string]interface{}{"datasourceTypes": "sls"}),
			cmsAlertMetricGroupsGroup("group-mixed", map[string]interface{}{"datasourceTypes": `[1,"rds"]`}),
		}
	}
	cases := []struct {
		name           string
		datasourceType string
		wantIDs        []string
	}{
		{name: "separated match", datasourceType: "rds", wantIDs: []string{"group-ecs", "group-mixed"}},
		{name: "json array match", datasourceType: "arms_metrics", wantIDs: []string{"group-json"}},
		{name: "case insensitive", datasourceType: "SLS", wantIDs: []string{"group-sls"}},
		{name: "non matching filter returns empty without fallback", datasourceType: "k8s", wantIDs: nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, log := cmsAlertMetricGroupsTestClient(t, func(index int, query url.Values) map[string]interface{} {
				if got := query.Get("datasourceType"); got != tc.datasourceType {
					t.Errorf("datasourceType = %q, want %q", got, tc.datasourceType)
				}
				return cmsAlertMetricGroupsPage(groups(), nil, float64(len(groups())))
			})
			h := newCmsAlertMetricGroupsHarness(t, client)
			resp := h.read(context.Background(), map[string]tftypes.Value{
				"datasource_type": tftypes.NewValue(tftypes.String, tc.datasourceType),
			})
			if resp.Diagnostics.HasError() {
				t.Fatalf("Read returned diagnostics: %s", cmsAlertMetricGroupsErrorText(resp))
			}
			cmsAlertMetricGroupsAssertStrings(t, "ids", cmsAlertMetricGroupsStateStrings(t, resp.State, "ids"), tc.wantIDs)
			matchedGroups := cmsAlertMetricGroupsStateObjects(t, resp.State, "groups")
			if len(matchedGroups) != len(tc.wantIDs) {
				t.Fatalf("groups has %d entries, want %d", len(matchedGroups), len(tc.wantIDs))
			}
			if got := log.count(); got != 1 {
				t.Fatalf("ListAlertMetricGroups was called %d times, want 1", got)
			}
		})
	}
}

// TestUnitCmsAlertMetricGroupsReadDatasourceTypeMatcher preserves the matcher
// matrix through the public Read entry: exact, JSON array (including non-string
// members), separated list, omitted value, empty filter and case folding.
func TestUnitCmsAlertMetricGroupsReadDatasourceTypeMatcher(t *testing.T) {
	cases := []struct {
		name   string
		value  string
		filter string
		want   int
	}{
		{name: "exact", value: "arms_metrics", filter: "arms_metrics", want: 1},
		{name: "json array element", value: `["arms_metrics"]`, filter: "arms_metrics", want: 1},
		{name: "json array with non-string members", value: `[1,"arms_metrics"]`, filter: "arms_metrics", want: 1},
		{name: "json array without the type", value: `["sls"]`, filter: "arms_metrics", want: 0},
		{name: "separated values", value: "sls,arms_metrics", filter: "arms_metrics", want: 1},
		{name: "omitted value keeps the result", value: "", filter: "arms_metrics", want: 1},
		{name: "empty filter matches everything", value: "anything", filter: "  ", want: 1},
		{name: "case insensitive", value: "Arms_Metrics", filter: "arms_metrics", want: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := cmsAlertMetricGroupsTestClient(t, func(index int, query url.Values) map[string]interface{} {
				return cmsAlertMetricGroupsPage([]map[string]interface{}{
					cmsAlertMetricGroupsGroup("group-1", map[string]interface{}{"datasourceTypes": tc.value}),
				}, nil, float64(1))
			})
			h := newCmsAlertMetricGroupsHarness(t, client)
			resp := h.read(context.Background(), map[string]tftypes.Value{
				"datasource_type": tftypes.NewValue(tftypes.String, tc.filter),
			})
			if resp.Diagnostics.HasError() {
				t.Fatalf("Read returned diagnostics: %s", cmsAlertMetricGroupsErrorText(resp))
			}
			if got := len(cmsAlertMetricGroupsStateObjects(t, resp.State, "groups")); got != tc.want {
				t.Fatalf("groups has %d entries, want %d", got, tc.want)
			}
		})
	}
}

// TestUnitCmsAlertMetricGroupsReadRejectsUnexpectedShape preserves the
// response-shape coverage through the public Read entry: a non-array data
// value and a non-object entry are errors, while a missing/null data value is
// an empty listing.
func TestUnitCmsAlertMetricGroupsReadRejectsUnexpectedShape(t *testing.T) {
	t.Run("non-array data is rejected", func(t *testing.T) {
		client, _ := cmsAlertMetricGroupsTestClient(t, func(index int, query url.Values) map[string]interface{} {
			return map[string]interface{}{"data": map[string]interface{}{"alertMetricGroups": []interface{}{}}}
		})
		resp := newCmsAlertMetricGroupsHarness(t, client).read(context.Background(), nil)
		if !resp.Diagnostics.HasError() {
			t.Fatal("Read succeeded, want an error for a non-array data value")
		}
		if text := cmsAlertMetricGroupsErrorText(resp); !strings.Contains(text, "want an array") {
			t.Fatalf("diagnostics = %q, want an array shape error", text)
		}
	})
	t.Run("non-object entry is rejected", func(t *testing.T) {
		client, _ := cmsAlertMetricGroupsTestClient(t, func(index int, query url.Values) map[string]interface{} {
			return map[string]interface{}{"data": []interface{}{"not-an-object"}}
		})
		resp := newCmsAlertMetricGroupsHarness(t, client).read(context.Background(), nil)
		if !resp.Diagnostics.HasError() {
			t.Fatal("Read succeeded, want an error for a non-object entry")
		}
		if text := cmsAlertMetricGroupsErrorText(resp); !strings.Contains(text, "want an object") {
			t.Fatalf("diagnostics = %q, want an object shape error", text)
		}
	})
	t.Run("valid object is accepted", func(t *testing.T) {
		client, _ := cmsAlertMetricGroupsTestClient(t, func(index int, query url.Values) map[string]interface{} {
			return map[string]interface{}{"data": []interface{}{
				map[string]interface{}{"alertMetricGroupId": "group-a"},
			}}
		})
		resp := newCmsAlertMetricGroupsHarness(t, client).read(context.Background(), nil)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read returned diagnostics: %s", cmsAlertMetricGroupsErrorText(resp))
		}
		if got := len(cmsAlertMetricGroupsStateObjects(t, resp.State, "groups")); got != 1 {
			t.Fatalf("groups has %d entries, want 1", got)
		}
	})
	t.Run("nil data is an empty listing", func(t *testing.T) {
		client, _ := cmsAlertMetricGroupsTestClient(t, func(index int, query url.Values) map[string]interface{} {
			return map[string]interface{}{"data": nil}
		})
		resp := newCmsAlertMetricGroupsHarness(t, client).read(context.Background(), nil)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read returned diagnostics: %s", cmsAlertMetricGroupsErrorText(resp))
		}
		if got := len(cmsAlertMetricGroupsStateObjects(t, resp.State, "groups")); got != 0 {
			t.Fatalf("groups has %d entries, want 0", got)
		}
	})
}

// TestUnitCmsAlertMetricGroupsReadMapsEveryAttribute feeds one group with
// distinguishable values into the public Read and asserts every mapped
// read-only field, its nested params/filters (including both boolean values),
// the raw output_file record, and that include_details=false leaves params and
// filters empty for every returned group.
func TestUnitCmsAlertMetricGroupsReadMapsEveryAttribute(t *testing.T) {
	outputFile := filepath.Join(t.TempDir(), "cms_alert_metric_groups_mapping.json")
	detailedGroup := func() map[string]interface{} {
		return cmsAlertMetricGroupsGroup("group-mapping", map[string]interface{}{
			"displayNameCn":   "中文名称",
			"displayNameEn":   "English Name",
			"datasourceTypes": `["ecs","rds"]`,
			"orderIndex":      float64(7),
			"descriptionCn":   "中文描述",
			"descriptionEn":   "English description",
			"params": []interface{}{
				map[string]interface{}{
					"name":          "param-name",
					"type":          "SELECT_PARAM",
					"value":         "param-value",
					"placeholderCn": "占位中文",
					"placeholderEn": "placeholder en",
					"minWidth":      float64(11),
					"maxWidth":      float64(22),
					"values":        []interface{}{"option-a", "option-b"},
				},
			},
			"filters": []interface{}{
				map[string]interface{}{
					"dim":           "dim-name",
					"opt":           "=",
					"displayNameCn": "筛选中文",
					"displayNameEn": "Filter English",
					"hidden":        true,
					"labelDisabled": false,
					"dimDisabled":   true,
					"supportedOpts": []interface{}{"=", "!="},
				},
				map[string]interface{}{
					"dim":           "dim-two",
					"opt":           "!=",
					"displayNameCn": "筛选二",
					"displayNameEn": "Filter Two",
					"hidden":        false,
					"labelDisabled": true,
					"dimDisabled":   false,
				},
			},
		})
	}

	client, _ := cmsAlertMetricGroupsTestClient(t, func(index int, query url.Values) map[string]interface{} {
		return cmsAlertMetricGroupsPage([]map[string]interface{}{detailedGroup()}, nil, float64(1))
	})
	h := newCmsAlertMetricGroupsHarness(t, client)
	resp := h.read(context.Background(), map[string]tftypes.Value{
		"include_details": tftypes.NewValue(tftypes.Bool, true),
		"output_file":     tftypes.NewValue(tftypes.String, outputFile),
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %s", cmsAlertMetricGroupsErrorText(resp))
	}
	if got := cmsAlertMetricGroupsStateString(t, resp.State, "id"); got == "" {
		t.Fatal("id is empty, want a derived data source id")
	}
	groups := cmsAlertMetricGroupsStateObjects(t, resp.State, "groups")
	if len(groups) != 1 {
		t.Fatalf("groups has %d entries, want 1", len(groups))
	}
	group := groups[0]
	for attr, want := range map[string]string{
		"alert_metric_group_id": "group-mapping",
		"display_name_cn":       "中文名称",
		"display_name_en":       "English Name",
		"datasource_types":      `["ecs","rds"]`,
		"description_cn":        "中文描述",
		"description_en":        "English description",
	} {
		if got := cmsAlertMetricGroupStringAttr(t, group, attr); got != want {
			t.Errorf("groups[0].%s = %q, want %q", attr, got, want)
		}
	}
	if got, ok := cmsAlertMetricGroupInt64Attr(t, group, "order_index"); !ok || got != 7 {
		t.Errorf("groups[0].order_index = %d (present=%t), want 7", got, ok)
	}

	params := cmsAlertMetricGroupObjectsAttr(t, group, "params")
	if len(params) != 1 {
		t.Fatalf("groups[0].params has %d entries, want 1", len(params))
	}
	for attr, want := range map[string]string{
		"name":           "param-name",
		"type":           "SELECT_PARAM",
		"value":          "param-value",
		"placeholder_cn": "占位中文",
		"placeholder_en": "placeholder en",
	} {
		if got := cmsAlertMetricGroupStringAttr(t, params[0], attr); got != want {
			t.Errorf("groups[0].params[0].%s = %q, want %q", attr, got, want)
		}
	}
	for attr, want := range map[string]int64{"min_width": 11, "max_width": 22} {
		if got, ok := cmsAlertMetricGroupInt64Attr(t, params[0], attr); !ok || got != want {
			t.Errorf("groups[0].params[0].%s = %d (present=%t), want %d", attr, got, ok, want)
		}
	}

	filters := cmsAlertMetricGroupObjectsAttr(t, group, "filters")
	if len(filters) != 2 {
		t.Fatalf("groups[0].filters has %d entries, want 2", len(filters))
	}
	for attr, want := range map[string]string{
		"dim":             "dim-name",
		"opt":             "=",
		"display_name_cn": "筛选中文",
		"display_name_en": "Filter English",
	} {
		if got := cmsAlertMetricGroupStringAttr(t, filters[0], attr); got != want {
			t.Errorf("groups[0].filters[0].%s = %q, want %q", attr, got, want)
		}
	}
	for attr, want := range map[string]bool{"hidden": true, "label_disabled": false, "dim_disabled": true} {
		if got, ok := cmsAlertMetricGroupBoolAttr(t, filters[0], attr); !ok || got != want {
			t.Errorf("groups[0].filters[0].%s = %v (present=%t), want %v", attr, got, ok, want)
		}
	}
	for attr, want := range map[string]string{
		"dim":             "dim-two",
		"opt":             "!=",
		"display_name_cn": "筛选二",
		"display_name_en": "Filter Two",
	} {
		if got := cmsAlertMetricGroupStringAttr(t, filters[1], attr); got != want {
			t.Errorf("groups[0].filters[1].%s = %q, want %q", attr, got, want)
		}
	}
	for attr, want := range map[string]bool{"hidden": false, "label_disabled": true, "dim_disabled": false} {
		if got, ok := cmsAlertMetricGroupBoolAttr(t, filters[1], attr); !ok || got != want {
			t.Errorf("groups[0].filters[1].%s = %v (present=%t), want %v", attr, got, ok, want)
		}
	}

	// output_file keeps the raw API records, including the option list of a
	// parameter and the supported operators of a filter.
	records, err := readCmsAlertMetricGroupsOutputFile(outputFile)
	if err != nil {
		t.Fatalf("reading output_file: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("output_file holds %d records, want 1", len(records))
	}
	if got, _ := records[0]["alertMetricGroupId"].(string); got != "group-mapping" {
		t.Errorf("output_file record alertMetricGroupId = %q, want group-mapping", got)
	}
	rawParams, ok := records[0]["params"].([]interface{})
	if !ok || len(rawParams) != 1 {
		t.Fatalf("output_file record params = %v, want one raw parameter", records[0]["params"])
	}
	rawParam, ok := rawParams[0].(map[string]interface{})
	if !ok {
		t.Fatalf("output_file raw parameter is %T, want an object", rawParams[0])
	}
	rawValues, ok := rawParam["values"].([]interface{})
	if !ok || len(rawValues) != 2 {
		t.Errorf("output_file raw parameter values = %v, want the two option values", rawParam["values"])
	}
	rawFilters, ok := records[0]["filters"].([]interface{})
	if !ok || len(rawFilters) != 2 {
		t.Fatalf("output_file record filters = %v, want two raw filters", records[0]["filters"])
	}
	rawFilter, ok := rawFilters[0].(map[string]interface{})
	if !ok {
		t.Fatalf("output_file raw filter is %T, want an object", rawFilters[0])
	}
	rawSupportedOpts, ok := rawFilter["supportedOpts"].([]interface{})
	if !ok || len(rawSupportedOpts) != 2 {
		t.Errorf("output_file raw filter supportedOpts = %v, want the two supported operators", rawFilter["supportedOpts"])
	}

	t.Run("include_details false leaves details empty for every group", func(t *testing.T) {
		client, _ := cmsAlertMetricGroupsTestClient(t, func(index int, query url.Values) map[string]interface{} {
			if got := query.Get("includeDetails"); got != "false" {
				t.Errorf("includeDetails = %q, want false", got)
			}
			return cmsAlertMetricGroupsPage([]map[string]interface{}{
				cmsAlertMetricGroupsGroup("group-1", nil),
				cmsAlertMetricGroupsGroup("group-2", nil),
			}, nil, float64(2))
		})
		resp := newCmsAlertMetricGroupsHarness(t, client).read(context.Background(), nil)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read returned diagnostics: %s", cmsAlertMetricGroupsErrorText(resp))
		}
		groups := cmsAlertMetricGroupsStateObjects(t, resp.State, "groups")
		if len(groups) != 2 {
			t.Fatalf("groups has %d entries, want 2", len(groups))
		}
		for i, group := range groups {
			if params := cmsAlertMetricGroupObjectsAttr(t, group, "params"); len(params) != 0 {
				t.Errorf("groups[%d].params has %d entries with include_details=false, want 0", i, len(params))
			}
			if filters := cmsAlertMetricGroupObjectsAttr(t, group, "filters"); len(filters) != 0 {
				t.Errorf("groups[%d].filters has %d entries with include_details=false, want 0", i, len(filters))
			}
		}
	})
}

// TestUnitCmsAlertMetricGroupsReadCancellationAbortsInFlightRequest locks the
// cancellation propagation of a multi-page read: cancelling the read while a
// later page is on the wire must abort that HTTP request instead of abandoning
// it in the background.
func TestUnitCmsAlertMetricGroupsReadCancellationAbortsInFlightRequest(t *testing.T) {
	secondStarted := make(chan struct{}, 1)
	secondAborted := make(chan struct{}, 1)
	client, log := cmsAlertMetricGroupsTestClientWithHandler(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("nextToken") == "" {
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(cmsAlertMetricGroupsPage([]map[string]interface{}{
				cmsAlertMetricGroupsGroup("group-1", nil),
			}, "page-2", float64(5))); err != nil {
				t.Errorf("encoding first page: %v", err)
			}
			return
		}
		secondStarted <- struct{}{}
		select {
		case <-r.Context().Done():
			secondAborted <- struct{}{}
		case <-time.After(10 * time.Second):
		}
	})
	h := newCmsAlertMetricGroupsHarness(t, client)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := datasource.ReadRequest{Config: tfsdk.Config{Schema: h.schema, Raw: h.configValue(nil)}}
	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: h.schema, Raw: tftypes.NewValue(h.objType, nil)}}
	done := make(chan struct{})
	go func() {
		h.dataSource.Read(ctx, req, resp)
		close(done)
	}()
	select {
	case <-secondStarted:
	case <-time.After(5 * time.Second):
		t.Fatal("the second page was never requested")
	}
	start := time.Now()
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Read did not return after the operation was cancelled")
	}
	select {
	case <-secondAborted:
	case <-time.After(3 * time.Second):
		t.Fatal("the in-flight HTTP request was not aborted by the cancellation")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("Read took %s after cancellation, want a prompt return", elapsed)
	}
	if !resp.Diagnostics.HasError() {
		t.Fatal("Read succeeded, want a cancellation diagnostic")
	}
	if text := cmsAlertMetricGroupsErrorText(resp); !strings.Contains(text, "context canceled") {
		t.Fatalf("diagnostics = %q, want context canceled", text)
	}
	if got := log.count(); got != 2 {
		t.Fatalf("ListAlertMetricGroups was called %d times, want 2", got)
	}
}

// TestUnitCmsAlertMetricGroupsReadSharesOperationDeadlineAcrossPages uses a short Read budget without a parent deadline to reject per-page budget resets.
func TestUnitCmsAlertMetricGroupsReadSharesOperationDeadlineAcrossPages(t *testing.T) {
	secondStarted := make(chan struct{}, 1)
	secondAborted := make(chan struct{}, 1)
	client, log := cmsAlertMetricGroupsTestClientWithHandler(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("nextToken") == "" {
			select {
			case <-time.After(150 * time.Millisecond):
			case <-r.Context().Done():
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(cmsAlertMetricGroupsPage([]map[string]interface{}{
				cmsAlertMetricGroupsGroup("group-1", nil),
			}, "page-2", float64(5))); err != nil {
				t.Errorf("encoding first page: %v", err)
			}
			return
		}
		secondStarted <- struct{}{}
		select {
		case <-r.Context().Done():
			secondAborted <- struct{}{}
		case <-time.After(10 * time.Second):
		}
	})
	h := newCmsAlertMetricGroupsHarness(t, client, 700*time.Millisecond)
	start := time.Now()
	resp := h.read(context.Background(), nil)
	elapsed := time.Since(start)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Read succeeded, want a deadline diagnostic")
	}
	if text := cmsAlertMetricGroupsErrorText(resp); !strings.Contains(text, "deadline exceeded") {
		t.Fatalf("diagnostics = %q, want deadline exceeded", text)
	}
	if elapsed > 5*time.Second {
		t.Fatalf("Read took %s, want it bounded by the injected 700ms Read budget", elapsed)
	}
	select {
	case <-secondStarted:
	default:
		t.Fatal("the second page was never requested")
	}
	select {
	case <-secondAborted:
	case <-time.After(3 * time.Second):
		t.Fatal("the in-flight second page request was not aborted by the Read deadline")
	}
	if got := log.count(); got != 2 {
		t.Fatalf("ListAlertMetricGroups was called %d times, want 2", got)
	}
}

// TestUnitCmsAlertMetricGroupsReadParentDeadlineAbortsLaterPage proves cancellation and deadline propagation independently of Read's own budget.
func TestUnitCmsAlertMetricGroupsReadParentDeadlineAbortsLaterPage(t *testing.T) {
	secondStarted := make(chan struct{}, 1)
	secondAborted := make(chan struct{}, 1)
	client, log := cmsAlertMetricGroupsTestClientWithHandler(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("nextToken") == "" {
			select {
			case <-time.After(150 * time.Millisecond):
			case <-r.Context().Done():
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(cmsAlertMetricGroupsPage([]map[string]interface{}{
				cmsAlertMetricGroupsGroup("group-1", nil),
			}, "page-2", float64(5))); err != nil {
				t.Errorf("encoding first page: %v", err)
			}
			return
		}
		secondStarted <- struct{}{}
		select {
		case <-r.Context().Done():
			secondAborted <- struct{}{}
		case <-time.After(10 * time.Second):
		}
	})
	h := newCmsAlertMetricGroupsHarness(t, client)
	ctx, cancel := context.WithTimeout(context.Background(), 700*time.Millisecond)
	defer cancel()
	start := time.Now()
	resp := h.read(ctx, nil)
	elapsed := time.Since(start)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Read succeeded, want a deadline diagnostic")
	}
	if text := cmsAlertMetricGroupsErrorText(resp); !strings.Contains(text, "deadline exceeded") {
		t.Fatalf("diagnostics = %q, want deadline exceeded", text)
	}
	if elapsed > 5*time.Second {
		t.Fatalf("Read took %s, want it bounded by the 700ms operation deadline", elapsed)
	}
	select {
	case <-secondStarted:
	default:
		t.Fatal("the second page was never requested")
	}
	select {
	case <-secondAborted:
	case <-time.After(3 * time.Second):
		t.Fatal("the in-flight second page request was not aborted by the deadline")
	}
	if got := log.count(); got != 2 {
		t.Fatalf("ListAlertMetricGroups was called %d times, want 2", got)
	}
}

// TestUnitCmsAlertMetricGroupsReadHonorsMaxRetryTimeout proves that max_retry_timeout bounds a request-level retry wait without a parent deadline.
func TestUnitCmsAlertMetricGroupsReadHonorsMaxRetryTimeout(t *testing.T) {
	client, log := cmsAlertMetricGroupsTestClientWithHandlerConfig(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(1500 * time.Millisecond):
		case <-r.Context().Done():
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(cmsAlertMetricGroupsPage([]map[string]interface{}{
			cmsAlertMetricGroupsGroup("group-1", nil),
		}, "", float64(1))); err != nil {
			t.Errorf("encoding delayed response: %v", err)
		}
	}, func(cfg *config.Config) {
		cfg.MaxRetryTimeout = 1
	})
	h := newCmsAlertMetricGroupsHarness(t, client)
	start := time.Now()
	resp := h.read(context.Background(), nil)
	elapsed := time.Since(start)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Read succeeded, want the configured retry timeout")
	}
	if text := cmsAlertMetricGroupsErrorText(resp); !strings.Contains(text, "deadline exceeded") {
		t.Fatalf("diagnostics = %q, want deadline exceeded", text)
	}
	if elapsed > 4*time.Second {
		t.Fatalf("Read took %s, want the one-second max_retry_timeout to bound the request wait", elapsed)
	}
	if got := log.count(); got != 1 {
		t.Fatalf("ListAlertMetricGroups was called %d times, want 1", got)
	}
}
