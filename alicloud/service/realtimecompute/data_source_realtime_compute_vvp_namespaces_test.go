package realtimecompute_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/realtimecompute"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// TestAccAliCloudRealtimeComputeVvpNamespaces_basic0 reads the namespaces of one workspace: first
// the whole collection (the workspace default namespace plus the managed one), then one element
// narrowed by name_regex, then a filter that matches nothing. The managed namespace's fields are
// asserted on the single-element result, so the checks do not depend on the collection's order.
func TestAccAliCloudRealtimeComputeVvpNamespaces_basic0(t *testing.T) {
	resourceId := "alicloud_realtime_compute_vvp_namespace.default"
	dataId := "data.alicloud_realtime_compute_vvp_namespaces.default"
	// Pin Hangzhou instead of inheriting the worker default region: it is the region the
	// product's own VvpInstance test targets and where this lifecycle is known to provision.
	region := "cn-hangzhou"
	if err := os.Setenv("ALICLOUD_REGION", region); err != nil {
		t.Fatalf("setting ALICLOUD_REGION failed: %s", err)
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	// The Flink workspace and namespace names, and the OSS bucket derived from them, only accept
	// lowercase letters, digits and hyphens (foasconsole CreateInstance/CreateNamespace and OSS
	// bucket naming rules), so these tests keep the lowercase tf-testacc prefix instead of
	// emitting names the product rejects.
	name := fmt.Sprintf("tf-testacc%srtcnsds%d", strings.ReplaceAll(region, "-", ""), rand)
	namespace := fmt.Sprintf("tf-testacc-ns-%d", rand)
	zone := realtimeComputeTestZone(region)
	var instanceId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccRealtimeComputeVvpRequireExplicitSharedNetwork(t, region, zone)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRealtimeComputeVvpNamespaceFixtureDestroy(false),
		Steps: []resource.TestStep{
			{
				// A pay-as-you-go workspace only finishes provisioning when it is created with a
				// resource spec. Its default namespace then takes that whole spec, so the extra
				// capacity is bought in the next step's PreConfig, before the namespace exists. The
				// data source joins in the next step, once the collection has settled.
				Config: testAccAliCloudRealtimeComputeVvpNamespaceSharedVpc0(name, "", zone, 4, 16, 0, 0),
				Check: resource.ComposeTestCheckFunc(
					testAccRealtimeComputeVvpCaptureInstanceId(&instanceId),
					testAccRealtimeComputeVvpCheckDefaultNamespace(name, 4, 16),
				),
			},
			{
				PreConfig: func() {
					if err := testAccRealtimeComputeVvpPurchaseCapacity(instanceId, 8, 32); err != nil {
						t.Fatalf("purchasing capacity for %s failed: %s", instanceId, err)
					}
				},
				Config: testAccAliCloudRealtimeComputeVvpNamespaceSharedVpc0(name, namespace, zone, 8, 32, 2, 8) +
					testAccAliCloudRealtimeComputeVvpNamespacesDataBlock(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "namespace", namespace),
					resource.TestCheckResourceAttr(dataId, "names.#", "2"),
					resource.TestCheckResourceAttr(dataId, "namespaces.#", "2"),
					testAccRealtimeComputeVvpNamespacesCheckStringSet("names.", "", fmt.Sprintf("%s-default", name), namespace),
					testAccRealtimeComputeVvpNamespacesCheckStringSet("namespaces.", ".namespace", fmt.Sprintf("%s-default", name), namespace),
				),
			},
			{
				Config: testAccAliCloudRealtimeComputeVvpNamespaceSharedVpc0(name, namespace, zone, 8, 32, 2, 8) +
					testAccAliCloudRealtimeComputeVvpNamespacesDataBlock(fmt.Sprintf("  name_regex = %q\n", "^"+namespace+"$")),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "names.#", "1"),
					resource.TestCheckResourceAttr(dataId, "names.0", namespace),
					resource.TestCheckResourceAttr(dataId, "namespaces.#", "1"),
					resource.TestCheckResourceAttr(dataId, "namespaces.0.namespace", namespace),
					resource.TestCheckResourceAttrPair(dataId, "namespaces.0.instance_id", "alicloud_realtime_compute_vvp_instance.default", "id"),
					resource.TestCheckResourceAttrSet(dataId, "namespaces.0.status"),
					resource.TestCheckResourceAttr(dataId, "namespaces.0.ha", "false"),
					resource.TestCheckResourceAttrSet(dataId, "namespaces.0.gmt_create"),
					resource.TestCheckResourceAttrSet(dataId, "namespaces.0.gmt_modified"),
					resource.TestCheckResourceAttr(dataId, "namespaces.0.resource_spec.0.cpu", "2"),
					resource.TestCheckResourceAttr(dataId, "namespaces.0.resource_spec.0.memory_gb", "8"),
					resource.TestCheckResourceAttr(dataId, "namespaces.0.elastic_resource_spec.0.cpu", "2"),
					resource.TestCheckResourceAttr(dataId, "namespaces.0.elastic_resource_spec.0.memory_gb", "8"),
					resource.TestCheckResourceAttr(dataId, "namespaces.0.guaranteed_resource_spec.#", "0"),
					resource.TestCheckResourceAttr(dataId, "namespaces.0.resource_used.#", "1"),
					resource.TestCheckResourceAttrSet(dataId, "namespaces.0.resource_used.0.cu"),
					resource.TestCheckResourceAttr(dataId, "namespaces.0.tags.%", "0"),
					resource.TestCheckResourceAttrSet(dataId, "id"),
				),
			},
			{
				Config: testAccAliCloudRealtimeComputeVvpNamespaceSharedVpc0(name, namespace, zone, 8, 32, 2, 8) +
					testAccAliCloudRealtimeComputeVvpNamespacesDataBlock("  name_regex = \"^no-such-namespace$\"\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "names.#", "0"),
					resource.TestCheckResourceAttr(dataId, "namespaces.#", "0"),
				),
			},
			{
				Config: testAccAliCloudRealtimeComputeVvpNamespaceSharedVpc0(name, namespace, zone, 8, 32, 2, 8) +
					testAccAliCloudRealtimeComputeVvpNamespacesDataBlock(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "names.#", "2"),
				),
			},
			{
				// The data source id is derived from instance_id and name_regex, so refreshing the
				// same filters must not report a change. Check that only after the restored unfiltered
				// result has converged; switching from no-match back to unfiltered is itself a change.
				Config: testAccAliCloudRealtimeComputeVvpNamespaceSharedVpc0(name, namespace, zone, 8, 32, 2, 8) +
					testAccAliCloudRealtimeComputeVvpNamespacesDataBlock(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "names.#", "2"),
				),
			},
		},
	})
}

// testAccAliCloudRealtimeComputeVvpNamespacesDataBlock appends the data source block to a fixture
// that already defines alicloud_realtime_compute_vvp_instance.default. The explicit dependency keeps
// the collection read behind the managed Namespace create; extraAttributes carries optional filters.
func testAccAliCloudRealtimeComputeVvpNamespacesDataBlock(extraAttributes string) string {
	return fmt.Sprintf(`
data "alicloud_realtime_compute_vvp_namespaces" "default" {
  instance_id = alicloud_realtime_compute_vvp_instance.default.id

  depends_on = [alicloud_realtime_compute_vvp_namespace.default]
%s
}

output "realtime_compute_namespace_names" {
  value = data.alicloud_realtime_compute_vvp_namespaces.default.names
}
`, extraAttributes)
}

// testAccRealtimeComputeVvpNamespacesCheckStringSet asserts that a list attribute holds exactly
// the given values regardless of order, so a check does not depend on how the API orders the
// collection.
func testAccRealtimeComputeVvpNamespacesCheckStringSet(prefix, suffix string, want ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["data.alicloud_realtime_compute_vvp_namespaces.default"]
		if !ok {
			return fmt.Errorf("data source data.alicloud_realtime_compute_vvp_namespaces.default was not found in the state")
		}
		actual := make([]string, 0)
		for key, value := range rs.Primary.Attributes {
			if !strings.HasPrefix(key, prefix) || !strings.HasSuffix(key, suffix) || strings.HasSuffix(key, ".#") || strings.HasSuffix(key, ".%") {
				continue
			}
			actual = append(actual, value)
		}
		sort.Strings(actual)
		expected := append([]string(nil), want...)
		sort.Strings(expected)
		if len(actual) != len(expected) {
			return fmt.Errorf("unexpected %s*%s values: got %v, want %v", prefix, suffix, actual, expected)
		}
		for i := range actual {
			if actual[i] != expected[i] {
				return fmt.Errorf("unexpected %s*%s values: got %v, want %v", prefix, suffix, actual, expected)
			}
		}
		return nil
	}
}

// vvpNamespacesStateModel mirrors the data source state for unit tests.
type vvpNamespacesStateModel struct {
	Id         types.String `tfsdk:"id"`
	InstanceId types.String `tfsdk:"instance_id"`
	NameRegex  types.String `tfsdk:"name_regex"`
	Names      types.List   `tfsdk:"names"`
	Namespaces types.List   `tfsdk:"namespaces"`
}

// vvpNamespacesRead drives one data source Read against a stubbed endpoint and decodes the
// resulting state. It returns the response with its diagnostics; the state model is only filled in
// when the Read did not fail.
func vvpNamespacesRead(ctx context.Context, t *testing.T, endpoint string, config map[string]interface{}) (*datasource.ReadResponse, *vvpNamespacesStateModel) {
	t.Helper()
	client := vvpNamespaceTestClient(t, endpoint)
	ds := realtimecompute.NewVvpNamespacesDataSource()

	configurable, ok := ds.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatal("data source does not support Configure")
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
	var state vvpNamespacesStateModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("state decode diagnostics: %+v", diags)
	}
	return resp, &state
}

// vvpNamespacesNamesFromState unpacks the names state list into plain strings.
func vvpNamespacesNamesFromState(t *testing.T, list types.List) []string {
	t.Helper()
	names := make([]string, 0, len(list.Elements()))
	for _, element := range list.Elements() {
		name, ok := element.(types.String)
		if !ok {
			t.Fatalf("names element is %T, want types.String", element)
		}
		names = append(names, name.ValueString())
	}
	return names
}

func vvpNamespacesRow(namespace, instanceId string) map[string]interface{} {
	return map[string]interface{}{
		"InstanceId":  instanceId,
		"Namespace":   namespace,
		"Status":      "SUCCESS",
		"Ha":          false,
		"GmtCreate":   1700000000000,
		"GmtModified": 1700000000000,
		"ResourceSpec": map[string]interface{}{
			"Cpu":      2,
			"MemoryGB": 8,
		},
		"GuaranteedResourceSpec": map[string]interface{}{},
		"ElasticResourceSpec": map[string]interface{}{
			"Cpu":      2,
			"MemoryGB": 8,
		},
		"ResourceUsed": map[string]interface{}{
			"Cpu":      1.5,
			"Cu":       1.5,
			"MemoryGB": 6.0,
		},
		"Tags": []interface{}{},
	}
}

func vvpNamespacesWritePage(t *testing.T, pages map[string]string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		page := r.FormValue("PageIndex")
		body, ok := pages[page]
		if !ok {
			body = `{"RequestId":"mock","TotalCount":0,"TotalPage":0,"PageIndex":1,"PageSize":1,"Namespaces":[]}`
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)
	return server
}

// TestUnitRealtimeComputeVvpNamespacesReadPagination merges every page into the result: the walk
// must stop exactly at the page metadata's end and must not return before the last page.
func TestUnitRealtimeComputeVvpNamespacesReadPagination(t *testing.T) {
	server := vvpNamespacesWritePage(t, map[string]string{
		"1": `{"RequestId":"mock","TotalCount":2,"TotalPage":2,"PageIndex":1,"PageSize":1,"Namespaces":[` + vvpNamespacesRowJSON("demo-a", "inst-unit") + `]}`,
		"2": `{"RequestId":"mock","TotalCount":2,"TotalPage":2,"PageIndex":2,"PageSize":1,"Namespaces":[` + vvpNamespacesRowJSON("demo-b", "inst-unit") + `]}`,
	})
	resp, state := vvpNamespacesRead(context.Background(), t, server.URL, map[string]interface{}{
		"instance_id": "inst-unit",
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	names := vvpNamespacesNamesFromState(t, state.Names)
	sort.Strings(names)
	if len(names) != 2 || names[0] != "demo-a" || names[1] != "demo-b" {
		t.Fatalf("names = %v, want [demo-a demo-b]", names)
	}
	if len(state.Namespaces.Elements()) != 2 {
		t.Fatalf("namespaces has %d elements, want 2", len(state.Namespaces.Elements()))
	}
}

// TestUnitRealtimeComputeVvpNamespacesReadFilters applies name_regex after every page was read.
func TestUnitRealtimeComputeVvpNamespacesReadFilters(t *testing.T) {
	server := vvpNamespacesWritePage(t, map[string]string{
		"1": `{"RequestId":"mock","TotalCount":2,"TotalPage":2,"PageIndex":1,"PageSize":1,"Namespaces":[` + vvpNamespacesRowJSON("demo-a", "inst-unit") + `]}`,
		"2": `{"RequestId":"mock","TotalCount":2,"TotalPage":2,"PageIndex":2,"PageSize":1,"Namespaces":[` + vvpNamespacesRowJSON("other-b", "inst-unit") + `]}`,
	})
	resp, state := vvpNamespacesRead(context.Background(), t, server.URL, map[string]interface{}{
		"instance_id": "inst-unit",
		"name_regex":  "^demo-",
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	names := vvpNamespacesNamesFromState(t, state.Names)
	if len(names) != 1 || names[0] != "demo-a" {
		t.Fatalf("names = %v, want [demo-a]", names)
	}
	if len(state.Namespaces.Elements()) != 1 {
		t.Fatalf("namespaces has %d elements, want 1", len(state.Namespaces.Elements()))
	}
}

// TestUnitRealtimeComputeVvpNamespacesReadNameRegexConfig keeps null and empty filters as an
// unfiltered read, applies a known valid expression, and rejects invalid or unknown expressions
// through the public Read entry before any API request can produce an unfiltered successful state.
func TestUnitRealtimeComputeVvpNamespacesReadNameRegexConfig(t *testing.T) {
	tests := []struct {
		name      string
		value     interface{}
		wantNames []string
		wantError bool
	}{
		{name: "null", value: nil, wantNames: []string{"demo-a", "other-b"}},
		{name: "empty string", value: "", wantNames: []string{"demo-a", "other-b"}},
		{name: "valid", value: "^demo-", wantNames: []string{"demo-a"}},
		{name: "invalid", value: "[", wantError: true},
		{name: "unknown", value: tftypes.UnknownValue, wantError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"RequestId":"mock","TotalCount":2,"TotalPage":1,"PageIndex":1,"PageSize":2,"Namespaces":[`+vvpNamespacesRowJSON("demo-a", "inst-unit")+`,`+vvpNamespacesRowJSON("other-b", "inst-unit")+`]}`)
			}))
			defer server.Close()

			resp, state := vvpNamespacesRead(context.Background(), t, server.URL, map[string]interface{}{
				"instance_id": "inst-unit",
				"name_regex":  tt.value,
			})
			if tt.wantError {
				if !resp.Diagnostics.HasError() {
					t.Fatalf("name_regex %s must fail the read", tt.name)
				}
				if state != nil {
					t.Fatalf("name_regex %s returned successful state: %+v", tt.name, state)
				}
				if requests != 0 {
					t.Fatalf("name_regex %s sent %d API requests, want 0", tt.name, requests)
				}
				if tt.name == "unknown" && !strings.Contains(fmt.Sprint(resp.Diagnostics), "name_regex is not known yet") {
					t.Fatalf("unknown name_regex diagnostics do not identify the unresolved filter: %v", resp.Diagnostics)
				}
				return
			}
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			if names := vvpNamespacesNamesFromState(t, state.Names); strings.Join(names, ",") != strings.Join(tt.wantNames, ",") {
				t.Fatalf("names = %v, want %v", names, tt.wantNames)
			}
			if len(state.Namespaces.Elements()) != len(tt.wantNames) {
				t.Fatalf("namespaces has %d elements, want %d", len(state.Namespaces.Elements()), len(tt.wantNames))
			}
			if requests != 1 {
				t.Fatalf("name_regex %s sent %d API requests, want 1", tt.name, requests)
			}
		})
	}
}

// TestUnitRealtimeComputeVvpNamespacesReadEmpty keeps an empty collection as an empty result.
func TestUnitRealtimeComputeVvpNamespacesReadEmpty(t *testing.T) {
	server := vvpNamespacesWritePage(t, map[string]string{
		"1": `{"RequestId":"mock","TotalCount":0,"TotalPage":0,"PageIndex":1,"PageSize":1,"Namespaces":[]}`,
	})
	resp, state := vvpNamespacesRead(context.Background(), t, server.URL, map[string]interface{}{
		"instance_id": "inst-unit",
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	if names := vvpNamespacesNamesFromState(t, state.Names); len(names) != 0 {
		t.Fatalf("names = %v, want empty", names)
	}
	if len(state.Namespaces.Elements()) != 0 {
		t.Fatalf("namespaces has %d elements, want 0", len(state.Namespaces.Elements()))
	}
}

// TestUnitRealtimeComputeVvpNamespacesReadRejectsRepeatedPageIndex proves the walk fails instead
// of silently skipping a page it never received.
func TestUnitRealtimeComputeVvpNamespacesReadRejectsRepeatedPageIndex(t *testing.T) {
	server := vvpNamespacesWritePage(t, map[string]string{
		"1": `{"RequestId":"mock","TotalCount":2,"TotalPage":2,"PageIndex":1,"PageSize":1,"Namespaces":[` + vvpNamespacesRowJSON("demo-a", "inst-unit") + `]}`,
		"2": `{"RequestId":"mock","TotalCount":2,"TotalPage":2,"PageIndex":1,"PageSize":1,"Namespaces":[` + vvpNamespacesRowJSON("demo-b", "inst-unit") + `]}`,
	})
	resp, _ := vvpNamespacesRead(context.Background(), t, server.URL, map[string]interface{}{
		"instance_id": "inst-unit",
	})
	if !resp.Diagnostics.HasError() {
		t.Fatalf("a response that echoes page 1 for the page 2 request must fail the read")
	}
}

// TestUnitRealtimeComputeVvpNamespacesReadRejectsUnreadableCollection keeps an omitted Namespaces
// field from being read as an empty collection.
func TestUnitRealtimeComputeVvpNamespacesReadRejectsUnreadableCollection(t *testing.T) {
	server := vvpNamespacesWritePage(t, map[string]string{
		"1": `{"RequestId":"mock"}`,
	})
	resp, _ := vvpNamespacesRead(context.Background(), t, server.URL, map[string]interface{}{
		"instance_id": "inst-unit",
	})
	if !resp.Diagnostics.HasError() {
		t.Fatalf("a response without the Namespaces collection must fail the read")
	}
}

// TestUnitRealtimeComputeVvpNamespacesReadScopesToParent drops the rows of another workspace and
// keeps a row whose InstanceId the service omitted, reporting it under the queried workspace.
func TestUnitRealtimeComputeVvpNamespacesReadScopesToParent(t *testing.T) {
	foreign := vvpNamespacesRow("demo-a", "other-instance")
	unparented := vvpNamespacesRow("demo-b", "")
	delete(unparented, "InstanceId")
	owned := vvpNamespacesRow("demo-c", "inst-unit")
	rows := fmt.Sprintf("%s,%s,%s", vvpNamespacesRowJSONOf(foreign), vvpNamespacesRowJSONOf(unparented), vvpNamespacesRowJSONOf(owned))
	server := vvpNamespacesWritePage(t, map[string]string{
		"1": `{"RequestId":"mock","TotalCount":3,"TotalPage":1,"PageIndex":1,"PageSize":3,"Namespaces":[` + rows + `]}`,
	})
	resp, state := vvpNamespacesRead(context.Background(), t, server.URL, map[string]interface{}{
		"instance_id": "inst-unit",
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	names := vvpNamespacesNamesFromState(t, state.Names)
	sort.Strings(names)
	if len(names) != 2 || names[0] != "demo-b" || names[1] != "demo-c" {
		t.Fatalf("names = %v, want [demo-b demo-c]", names)
	}
	instanceIds := make([]string, 0, 2)
	for _, element := range state.Namespaces.Elements() {
		object, ok := element.(types.Object)
		if !ok {
			t.Fatalf("namespaces element is %T, want types.Object", element)
		}
		instanceIds = append(instanceIds, object.Attributes()["instance_id"].(types.String).ValueString())
	}
	sort.Strings(instanceIds)
	if len(instanceIds) != 2 || instanceIds[0] != "inst-unit" || instanceIds[1] != "inst-unit" {
		t.Fatalf("instance ids = %v, want both inst-unit", instanceIds)
	}
}

// TestUnitRealtimeComputeVvpNamespacesRowObject decodes one row into the exported element fields.
func TestUnitRealtimeComputeVvpNamespacesRowObject(t *testing.T) {
	server := vvpNamespacesWritePage(t, map[string]string{
		"1": `{"RequestId":"mock","TotalCount":1,"TotalPage":1,"PageIndex":1,"PageSize":1,"Namespaces":[` + vvpNamespacesRowJSON("demo", "inst-unit") + `]}`,
	})
	resp, state := vvpNamespacesRead(context.Background(), t, server.URL, map[string]interface{}{
		"instance_id": "inst-unit",
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	if len(state.Namespaces.Elements()) != 1 {
		t.Fatalf("namespaces has %d elements, want 1", len(state.Namespaces.Elements()))
	}
	object, ok := state.Namespaces.Elements()[0].(types.Object)
	if !ok {
		t.Fatalf("namespaces element is %T, want types.Object", state.Namespaces.Elements()[0])
	}
	attributes := object.Attributes()
	if got := attributes["instance_id"].(types.String).ValueString(); got != "inst-unit" {
		t.Fatalf("instance_id = %q, want inst-unit", got)
	}
	if got := attributes["namespace"].(types.String).ValueString(); got != "demo" {
		t.Fatalf("namespace = %q, want demo", got)
	}
	if got := attributes["status"].(types.String).ValueString(); got != "SUCCESS" {
		t.Fatalf("status = %q, want SUCCESS", got)
	}
	if got := attributes["ha"].(types.Bool).ValueBool(); got {
		t.Fatalf("ha = true, want false")
	}
	if got := attributes["gmt_create"].(types.Int64).ValueInt64(); got != 1700000000000 {
		t.Fatalf("gmt_create = %d, want 1700000000000", got)
	}
	spec := attributes["resource_spec"].(types.List)
	if len(spec.Elements()) != 1 {
		t.Fatalf("resource_spec has %d elements, want 1", len(spec.Elements()))
	}
	specAttrs := spec.Elements()[0].(types.Object).Attributes()
	if got := specAttrs["cpu"].(types.Int64).ValueInt64(); got != 2 {
		t.Fatalf("resource_spec.cpu = %d, want 2", got)
	}
	if got := specAttrs["memory_gb"].(types.Int64).ValueInt64(); got != 8 {
		t.Fatalf("resource_spec.memory_gb = %d, want 8", got)
	}
	elastic := attributes["elastic_resource_spec"].(types.List)
	if len(elastic.Elements()) != 1 {
		t.Fatalf("elastic_resource_spec has %d elements, want 1", len(elastic.Elements()))
	}
	if guaranteed := attributes["guaranteed_resource_spec"].(types.List); len(guaranteed.Elements()) != 0 {
		t.Fatalf("guaranteed_resource_spec has %d elements, want 0", len(guaranteed.Elements()))
	}
	used := attributes["resource_used"].(types.List)
	if len(used.Elements()) != 1 {
		t.Fatalf("resource_used has %d elements, want 1", len(used.Elements()))
	}
	usedAttrs := used.Elements()[0].(types.Object).Attributes()
	if got := usedAttrs["cu"].(types.Float64).ValueFloat64(); got != 1.5 {
		t.Fatalf("resource_used.cu = %v, want 1.5", got)
	}
	tags := attributes["tags"].(types.Map)
	if !tags.IsNull() && len(tags.Elements()) != 0 {
		t.Fatalf("tags = %v, want empty", tags)
	}
}

// TestUnitRealtimeComputeVvpNamespacesNameRegexValidator rejects an expression that cannot
// compile while planning, driving the validator the schema actually carries.
func TestUnitRealtimeComputeVvpNamespacesNameRegexValidator(t *testing.T) {
	var schemaResp datasource.SchemaResponse
	realtimecompute.NewVvpNamespacesDataSource().Schema(context.Background(), datasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %v", schemaResp.Diagnostics)
	}
	attribute, ok := schemaResp.Schema.Attributes["name_regex"].(dschema.StringAttribute)
	if !ok {
		t.Fatalf("name_regex is %T, want schema.StringAttribute", schemaResp.Schema.Attributes["name_regex"])
	}
	validate := func(value string) string {
		validationResp := &validator.StringResponse{}
		for _, item := range attribute.Validators {
			item.ValidateString(context.Background(), validator.StringRequest{Path: path.Root("name_regex"), ConfigValue: types.StringValue(value)}, validationResp)
		}
		if !validationResp.Diagnostics.HasError() {
			return ""
		}
		return fmt.Sprint(validationResp.Diagnostics)
	}
	for _, value := range []string{"^demo-", "demo.*", "^tf-testacc-ns-[0-9]+$"} {
		if detail := validate(value); detail != "" {
			t.Fatalf("name_regex %q must be accepted: %v", value, detail)
		}
	}
	for _, value := range []string{"[", "(?P<"} {
		if detail := validate(value); detail == "" {
			t.Fatalf("name_regex %q must be rejected", value)
		}
	}
}

// vvpNamespacesRowJSON encodes one row for a stubbed response body.
func vvpNamespacesRowJSON(namespace, instanceId string) string {
	return vvpNamespacesRowJSONOf(vvpNamespacesRow(namespace, instanceId))
}

func vvpNamespacesRowJSONOf(row map[string]interface{}) string {
	encoded, err := json.Marshal(row)
	if err != nil {
		panic(fmt.Sprintf("encoding the stub row failed: %v", err))
	}
	return string(encoded)
}
