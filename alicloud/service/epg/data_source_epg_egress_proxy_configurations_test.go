package epg_test

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/epg"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const (
	egressProxyConfigurationsByNameId   = "data.alicloud_epg_egress_proxy_configurations.by_name"
	egressProxyConfigurationsByRegexId  = "data.alicloud_epg_egress_proxy_configurations.by_regex"
	egressProxyConfigurationsByStatus   = "data.alicloud_epg_egress_proxy_configurations.by_filter"
	egressProxyConfigurationsBatchedId  = "data.alicloud_epg_egress_proxy_configurations.batched"
	egressProxyConfigurationsEmptyId    = "data.alicloud_epg_egress_proxy_configurations.empty"
	egressProxyConfigurationsEmptyIdsId = "data.alicloud_epg_egress_proxy_configurations.empty_ids"
)

func TestAccAliCloudEpgEgressProxyConfigurationsDataSource_basic0(t *testing.T) {
	name := fmt.Sprintf("tf-testacc-epg-ds-%d", tfacctest.RandIntRange(10000, 99999))
	var firstDataSourceId string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		// Independent cleanup check: the data source test creates the
		// configuration resource in its own configuration.
		CheckDestroy: testAccCheckEpgEgressProxyConfigurationDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEpgEgressProxyConfigurationsDataSource(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(egressProxyConfigurationsDataSourceId, "id", regexp.MustCompile(`^.+$`)),
					resource.TestCheckResourceAttrPair(egressProxyConfigurationsDataSourceId, "ids.0", egressProxyConfigurationResourceId, "id"),
					resource.TestCheckResourceAttrPair(egressProxyConfigurationsDataSourceId, "configurations.0.id", egressProxyConfigurationResourceId, "id"),
					resource.TestCheckResourceAttrPair(egressProxyConfigurationsDataSourceId, "configurations.0.egress_proxy_configuration_id", egressProxyConfigurationResourceId, "id"),
					resource.TestCheckResourceAttr(egressProxyConfigurationsDataSourceId, "configurations.0.egress_proxy_configuration_name", name),
					resource.TestCheckResourceAttr(egressProxyConfigurationsDataSourceId, "configurations.0.status", "Available"),
					resource.TestCheckResourceAttrPair(egressProxyConfigurationsDataSourceId, "configurations.0.description", egressProxyConfigurationResourceId, "description"),
					resource.TestCheckResourceAttrSet(egressProxyConfigurationResourceId, "resource_group_id"),
					resource.TestCheckResourceAttrPair(egressProxyConfigurationsDataSourceId, "configurations.0.resource_group_id", egressProxyConfigurationResourceId, "resource_group_id"),
					resource.TestCheckResourceAttrPair(egressProxyConfigurationsDataSourceId, "configurations.0.tags.Created", egressProxyConfigurationResourceId, "tags.Created"),
					resource.TestMatchResourceAttr(egressProxyConfigurationsDataSourceId, "configurations.0.create_time", regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$`)),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[egressProxyConfigurationsDataSourceId]
						if !ok {
							return fmt.Errorf("data source %s not found in state", egressProxyConfigurationsDataSourceId)
						}
						firstDataSourceId = rs.Primary.Attributes["id"]
						if firstDataSourceId == "" {
							return fmt.Errorf("data source id is empty")
						}
						return nil
					},
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationsDataSourceId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(egressProxyConfigurationsDataSourceId, tfjsonpath.New("configurations"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(egressProxyConfigurationsDataSourceId, tfjsonpath.New("configurations").AtSliceIndex(0).AtMapKey("egress_proxy_configuration_name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue(egressProxyConfigurationsDataSourceId, tfjsonpath.New("configurations").AtSliceIndex(0).AtMapKey("status"), knownvalue.StringExact("Available")),
					// id + status filter hits the same configuration.
					statecheck.ExpectKnownValue(egressProxyConfigurationsByStatus, tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(egressProxyConfigurationsByStatus, tfjsonpath.New("configurations"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(egressProxyConfigurationsByStatus, tfjsonpath.New("configurations").AtSliceIndex(0).AtMapKey("egress_proxy_configuration_name"), knownvalue.StringExact(name)),
					// Exact name filter hits the same configuration.
					statecheck.ExpectKnownValue(egressProxyConfigurationsByNameId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(egressProxyConfigurationsByNameId, tfjsonpath.New("configurations").AtSliceIndex(0).AtMapKey("egress_proxy_configuration_name"), knownvalue.StringExact(name)),
					// An explicit empty ID list does not hide the fixture selected by the exact name filter.
					statecheck.ExpectKnownValue(egressProxyConfigurationsEmptyIdsId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(egressProxyConfigurationsEmptyIdsId, tfjsonpath.New("configurations"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(egressProxyConfigurationsEmptyIdsId, tfjsonpath.New("configurations").AtSliceIndex(0).AtMapKey("egress_proxy_configuration_name"), knownvalue.StringExact(name)),
				},
			},
			{
				// Re-reading the unchanged result set keeps the derived id stable.
				Config: testAccEpgEgressProxyConfigurationsDataSource(name),
				Check: func(s *terraform.State) error {
					rs, ok := s.RootModule().Resources[egressProxyConfigurationsDataSourceId]
					if !ok {
						return fmt.Errorf("data source %s not found in state", egressProxyConfigurationsDataSourceId)
					}
					if rs.Primary.Attributes["id"] != firstDataSourceId {
						return fmt.Errorf("data source id drifted across identical queries: %q -> %q", firstDataSourceId, rs.Primary.Attributes["id"])
					}
					return nil
				},
			},
		},
	})
}

func TestAccAliCloudEpgEgressProxyConfigurationsDataSource_noMatch0(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccEpgEgressProxyConfigurationsDataSourceNoMatch(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationsDataSourceId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(egressProxyConfigurationsDataSourceId, tfjsonpath.New("configurations"), knownvalue.ListSizeExact(0)),
				},
				Check: resource.TestCheckResourceAttrSet(egressProxyConfigurationsDataSourceId, "id"),
			},
		},
	})
}

func TestAccAliCloudEpgEgressProxyConfigurationsDataSource_batch0(t *testing.T) {
	nameA := fmt.Sprintf("tf-testacc-epg-ds-a-%d", tfacctest.RandIntRange(10000, 99999))
	nameB := fmt.Sprintf("tf-testacc-epg-ds-b-%d", tfacctest.RandIntRange(10000, 99999))
	resourceIdA := "alicloud_epg_egress_proxy_configuration.a"
	resourceIdB := "alicloud_epg_egress_proxy_configuration.b"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEpgEgressProxyConfigurationDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEpgEgressProxyConfigurationsDataSourceBatch(nameA, nameB),
				Check: resource.ComposeTestCheckFunc(
					// Exact name filter returns only the matching configuration.
					resource.TestCheckResourceAttr(egressProxyConfigurationsByNameId, "ids.#", "1"),
					resource.TestCheckResourceAttr(egressProxyConfigurationsByNameId, "configurations.#", "1"),
					resource.TestCheckResourceAttr(egressProxyConfigurationsByNameId, "configurations.0.egress_proxy_configuration_name", nameB),
					resource.TestCheckResourceAttrPair(egressProxyConfigurationsByNameId, "ids.0", resourceIdB, "id"),
					resource.TestCheckResourceAttr(egressProxyConfigurationsByNameId, "configurations.0.status", "Available"),
					// Positive regex selection returns B and excludes the other candidate A.
					resource.TestCheckResourceAttr(egressProxyConfigurationsByRegexId, "ids.#", "1"),
					resource.TestCheckResourceAttr(egressProxyConfigurationsByRegexId, "configurations.#", "1"),
					resource.TestCheckResourceAttr(egressProxyConfigurationsByRegexId, "configurations.0.egress_proxy_configuration_name", nameB),
					resource.TestCheckResourceAttrPair(egressProxyConfigurationsByRegexId, "ids.0", resourceIdB, "id"),
					// 21 ids are split into two batches of at most 20; both real
					// configurations are returned regardless of the batch order.
					resource.TestCheckResourceAttr(egressProxyConfigurationsBatchedId, "ids.#", "2"),
					resource.TestCheckResourceAttr(egressProxyConfigurationsBatchedId, "configurations.#", "2"),
					testAccEpgDataSourceIdsMatch(resourceIdA, resourceIdB),
					// 21 unmatched ids return an empty result set.
					resource.TestCheckResourceAttr(egressProxyConfigurationsEmptyId, "ids.#", "0"),
					resource.TestCheckResourceAttr(egressProxyConfigurationsEmptyId, "configurations.#", "0"),
					resource.TestCheckResourceAttrSet(egressProxyConfigurationsEmptyId, "id"),
				),
			},
		},
	})
}

func testAccEpgDataSourceIdsMatch(resourceIds ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[egressProxyConfigurationsBatchedId]
		if !ok {
			return fmt.Errorf("data source %s not found in state", egressProxyConfigurationsBatchedId)
		}
		expected := make([]string, 0, len(resourceIds))
		for _, resourceId := range resourceIds {
			resourceState, ok := s.RootModule().Resources[resourceId]
			if !ok {
				return fmt.Errorf("resource %s not found in state", resourceId)
			}
			expected = append(expected, resourceState.Primary.ID)
		}
		returned := make([]string, 0, len(expected))
		for key, value := range rs.Primary.Attributes {
			if strings.HasPrefix(key, "ids.") && key != "ids.#" {
				returned = append(returned, value)
			}
		}
		if len(returned) != len(expected) {
			return fmt.Errorf("expected ids %v, got %v", expected, returned)
		}
		sort.Strings(expected)
		sort.Strings(returned)
		for i := range expected {
			if expected[i] != returned[i] {
				return fmt.Errorf("expected ids %v, got %v", expected, returned)
			}
		}
		wantId := helper.DataResourceIdHash(expected)
		if rs.Primary.Attributes["id"] != wantId {
			return fmt.Errorf("data source id %q does not match the sorted-id hash %q", rs.Primary.Attributes["id"], wantId)
		}
		return nil
	}
}

func testAccEpgEgressProxyConfigurationsDataSource(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
  description                     = "tf-testacc-epg-ds"
  tags = {
    Created = "TF"
  }
}

data "alicloud_epg_egress_proxy_configurations" "default" {
  name_regex = "^${var.name}$"
  depends_on = [alicloud_epg_egress_proxy_configuration.default]
}

data "alicloud_epg_egress_proxy_configurations" "by_filter" {
  ids        = [alicloud_epg_egress_proxy_configuration.default.id]
  status     = "Available"
  depends_on = [alicloud_epg_egress_proxy_configuration.default]
}

data "alicloud_epg_egress_proxy_configurations" "by_name" {
  name       = var.name
  depends_on = [alicloud_epg_egress_proxy_configuration.default]
}

data "alicloud_epg_egress_proxy_configurations" "empty_ids" {
  ids        = []
  name       = var.name
  depends_on = [alicloud_epg_egress_proxy_configuration.default]
}
`, name)
}

func testAccEpgEgressProxyConfigurationsDataSourceNoMatch() string {
	return `
provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_epg_egress_proxy_configurations" "default" {
  name_regex = "^tf-testacc-epg-no-match-never-created$"
}
`
}

func testAccEpgDataSourcePlaceholderIds(prefix string, count int) string {
	ids := make([]string, 0, count)
	for i := 0; i < count; i++ {
		ids = append(ids, fmt.Sprintf("%q", fmt.Sprintf("%s-%02d", prefix, i)))
	}
	return strings.Join(ids, ", ")
}

func testAccEpgEgressProxyConfigurationsDataSourceBatch(nameA, nameB string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name_a" {
  default = "%s"
}

variable "name_b" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_configuration" "a" {
  egress_proxy_configuration_name = var.name_a
}

resource "alicloud_epg_egress_proxy_configuration" "b" {
  egress_proxy_configuration_name = var.name_b
}

data "alicloud_epg_egress_proxy_configurations" "by_name" {
  name       = var.name_b
  status     = "Available"
  depends_on = [alicloud_epg_egress_proxy_configuration.a, alicloud_epg_egress_proxy_configuration.b]
}

data "alicloud_epg_egress_proxy_configurations" "by_regex" {
  name_regex = "^${var.name_b}$"
  depends_on = [alicloud_epg_egress_proxy_configuration.a, alicloud_epg_egress_proxy_configuration.b]
}

data "alicloud_epg_egress_proxy_configurations" "batched" {
  ids = [
    %s,
    alicloud_epg_egress_proxy_configuration.a.id,
    alicloud_epg_egress_proxy_configuration.b.id,
  ]
}

data "alicloud_epg_egress_proxy_configurations" "empty" {
  ids = [%s]
}
`, nameA, nameB, testAccEpgDataSourcePlaceholderIds("epc-nonexistent0000000000", 19), testAccEpgDataSourcePlaceholderIds("epc-nonexistent1111111111", 21))
}

func epgUnitDSItem(id, name string) string {
	return fmt.Sprintf(`{"EgressProxyConfigurationId":%q,"EgressProxyConfigurationName":%q,"Description":"desc-%s","Status":"Available","CreateTime":1766400000000,"ResourceGroupId":"rg-1","Tags":[]}`, id, name, id)
}

// epgUnitDataSourceRead drives the public data source Read with a local EPG
// endpoint fixture. Only the far end is fictional; schema, client, request
// encoding and pagination run unchanged.
func epgUnitDataSourceRead(t *testing.T, apiClient *client.AliyunClient, ids []string, unknownIds ...bool) *fwdatasource.ReadResponse {
	t.Helper()
	d := epg.NewEgressProxyConfigurationsDataSource()
	configurable, ok := d.(fwdatasource.DataSourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement datasource.DataSourceWithConfigure", d)
	}
	var configureResp fwdatasource.ConfigureResponse
	configurable.Configure(context.Background(), fwdatasource.ConfigureRequest{ProviderData: apiClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the data source: %v", configureResp.Diagnostics)
	}
	var schemaResp fwdatasource.SchemaResponse
	d.Schema(context.Background(), fwdatasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the data source schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	listType, ok := objType.AttributeTypes["ids"].(tftypes.List)
	if !ok {
		t.Fatalf("ids type is %T, want tftypes.List", objType.AttributeTypes["ids"])
	}
	if len(unknownIds) > 0 && unknownIds[0] {
		values["ids"] = tftypes.NewValue(listType, tftypes.UnknownValue)
	} else if ids != nil {
		elements := make([]tftypes.Value, 0, len(ids))
		for _, id := range ids {
			elements = append(elements, tftypes.NewValue(tftypes.String, id))
		}
		values["ids"] = tftypes.NewValue(listType, elements)
	}
	configRaw := tftypes.NewValue(objType, values)
	resp := &fwdatasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objType, nil)}}
	d.Read(context.Background(), fwdatasource.ReadRequest{
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: configRaw},
	}, resp)
	return resp
}

func epgUnitDataSourceDiagErrors(resp *fwdatasource.ReadResponse) []string {
	out := make([]string, 0, len(resp.Diagnostics.Errors()))
	for _, d := range resp.Diagnostics.Errors() {
		out = append(out, d.Summary()+": "+d.Detail())
	}
	return out
}

func epgUnitDataSourceStringListAttr(t *testing.T, resp *fwdatasource.ReadResponse, attr string) []string {
	t.Helper()
	var list types.List
	if diags := resp.State.GetAttribute(context.Background(), path.Root(attr), &list); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", attr, diags)
	}
	out := make([]string, 0)
	if list.IsNull() || list.IsUnknown() {
		return out
	}
	for _, element := range list.Elements() {
		value, ok := element.(types.String)
		if !ok {
			t.Fatalf("attribute %q element is %T, want types.String", attr, element)
		}
		out = append(out, value.ValueString())
	}
	return out
}

func epgUnitDataSourceConfigurationIds(t *testing.T, resp *fwdatasource.ReadResponse) []string {
	t.Helper()
	var list types.List
	if diags := resp.State.GetAttribute(context.Background(), path.Root("configurations"), &list); diags.HasError() {
		t.Fatalf("reading configurations: %v", diags)
	}
	out := make([]string, 0)
	if list.IsNull() || list.IsUnknown() {
		return out
	}
	for i, element := range list.Elements() {
		object, ok := element.(types.Object)
		if !ok {
			t.Fatalf("configurations[%d] is %T, want types.Object", i, element)
		}
		idAttr, ok := object.Attributes()["id"]
		if !ok {
			t.Fatalf("configurations[%d] has no id attribute", i)
		}
		id, ok := idAttr.(types.String)
		if !ok {
			t.Fatalf("configurations[%d].id is %T, want types.String", i, idAttr)
		}
		out = append(out, id.ValueString())
	}
	return out
}

func epgUnitDataSourceId(t *testing.T, resp *fwdatasource.ReadResponse) string {
	t.Helper()
	var id types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); diags.HasError() {
		t.Fatalf("reading data source id: %v", diags)
	}
	return id.ValueString()
}

func TestUnitAliCloudEpgEgressProxyConfigurationsDataSourceEmptyAndUnknownIds(t *testing.T) {
	tests := []struct {
		name      string
		ids       []string
		unknown   bool
		wantError bool
	}{
		{name: "null disables the ID filter", ids: nil},
		{name: "empty disables the ID filter", ids: []string{}},
		{name: "unknown is rejected before the API call", unknown: true, wantError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var listCalls int32
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&listCalls, 1)
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(fmt.Sprintf(`{"RequestId":"mock-request-id","EgressProxyConfigurations":[%s,%s]}`, epgUnitDSItem("epc-b", "name-b"), epgUnitDSItem("epc-a", "name-a"))))
			}))
			resp := epgUnitDataSourceRead(t, apiClient, tt.ids, tt.unknown)
			if tt.wantError {
				if errs := epgUnitDataSourceDiagErrors(resp); len(errs) == 0 || !strings.Contains(strings.Join(errs, "\n"), "ids must be known") {
					t.Fatalf("expected unknown ids diagnostic, got %v", errs)
				}
				if got := atomic.LoadInt32(&listCalls); got != 0 {
					t.Fatalf("list calls = %d, want 0", got)
				}
				return
			}
			if errs := epgUnitDataSourceDiagErrors(resp); len(errs) > 0 {
				t.Fatalf("read failed: %v", errs)
			}
			want := []string{"epc-a", "epc-b"}
			if got := epgUnitDataSourceStringListAttr(t, resp, "ids"); !reflect.DeepEqual(got, want) {
				t.Fatalf("ids = %v, want %v", got, want)
			}
			if got := atomic.LoadInt32(&listCalls); got != 1 {
				t.Fatalf("list calls = %d, want 1", got)
			}
		})
	}
}

// TestUnitAliCloudEpgEgressProxyConfigurationsDataSourceOrderStable proves the
// same result set returned in different orders produces the same ids,
// configurations order and derived id (no downstream plan drift).
func TestUnitAliCloudEpgEgressProxyConfigurationsDataSourceOrderStable(t *testing.T) {
	itemA := epgUnitDSItem("epc-a", "name-a")
	itemB := epgUnitDSItem("epc-b", "name-b")
	var listCalls int32
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		call := atomic.AddInt32(&listCalls, 1)
		items := []string{itemB, itemA}
		if call%2 == 0 {
			items = []string{itemA, itemB}
		}
		t.Logf("wire response #%d: Action=ListEgressProxyConfigurations order=%s", call, strings.Join(items, ","))
		_, _ = w.Write([]byte(fmt.Sprintf(`{"RequestId":"mock-request-id","EgressProxyConfigurations":[%s]}`, strings.Join(items, ","))))
	}))
	want := []string{"epc-a", "epc-b"}
	first := epgUnitDataSourceRead(t, apiClient, []string{"epc-b", "epc-a"})
	if errs := epgUnitDataSourceDiagErrors(first); len(errs) > 0 {
		t.Fatalf("first read failed: %v", errs)
	}
	second := epgUnitDataSourceRead(t, apiClient, []string{"epc-a", "epc-b"})
	if errs := epgUnitDataSourceDiagErrors(second); len(errs) > 0 {
		t.Fatalf("second read failed: %v", errs)
	}
	for name, resp := range map[string]*fwdatasource.ReadResponse{"first": first, "second": second} {
		if got := epgUnitDataSourceStringListAttr(t, resp, "ids"); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s ids = %v, want %v", name, got, want)
		}
		if got := epgUnitDataSourceConfigurationIds(t, resp); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s configuration ids = %v, want %v", name, got, want)
		}
		if got, wantId := epgUnitDataSourceId(t, resp), helper.DataResourceIdHash(want); got != wantId {
			t.Fatalf("%s id = %q, want sorted-id hash %q", name, got, wantId)
		}
	}
	if got := atomic.LoadInt32(&listCalls); got != 2 {
		t.Fatalf("expected 2 list calls, got %d", got)
	}
}

func TestUnitAliCloudEpgEgressProxyConfigurationsDataSourcePagination(t *testing.T) {
	itemA := epgUnitDSItem("epc-a", "name-a")
	itemB := epgUnitDSItem("epc-b", "name-b")

	newClient := func(t *testing.T, responses []string) (*client.AliyunClient, *int32) {
		t.Helper()
		var calls int32
		apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			idx := int(atomic.AddInt32(&calls, 1)) - 1
			if idx >= len(responses) {
				t.Errorf("unexpected list call #%d", idx+1)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			t.Logf("wire response #%d: Action=ListEgressProxyConfigurations NextTokenInRequest=%q", idx+1, r.FormValue("NextToken"))
			_, _ = w.Write([]byte(responses[idx]))
		}))
		return apiClient, &calls
	}

	t.Run("target_on_second_page", func(t *testing.T) {
		apiClient, calls := newClient(t, []string{
			fmt.Sprintf(`{"RequestId":"mock-request-id","NextToken":"page-2","EgressProxyConfigurations":[%s]}`, itemA),
			fmt.Sprintf(`{"RequestId":"mock-request-id","EgressProxyConfigurations":[%s]}`, itemB),
		})
		resp := epgUnitDataSourceRead(t, apiClient, nil)
		if errs := epgUnitDataSourceDiagErrors(resp); len(errs) > 0 {
			t.Fatalf("read failed: %v", errs)
		}
		if got := epgUnitDataSourceStringListAttr(t, resp, "ids"); !reflect.DeepEqual(got, []string{"epc-a", "epc-b"}) {
			t.Fatalf("ids = %v, want both pages sorted", got)
		}
		if got := atomic.LoadInt32(calls); got != 2 {
			t.Fatalf("expected 2 page calls, got %d", got)
		}
	})

	t.Run("empty_intermediate_page_continues", func(t *testing.T) {
		apiClient, calls := newClient(t, []string{
			`{"RequestId":"mock-request-id","NextToken":"page-2"}`,
			fmt.Sprintf(`{"RequestId":"mock-request-id","EgressProxyConfigurations":[%s]}`, itemB),
		})
		resp := epgUnitDataSourceRead(t, apiClient, nil)
		if errs := epgUnitDataSourceDiagErrors(resp); len(errs) > 0 {
			t.Fatalf("read failed: %v", errs)
		}
		if got := epgUnitDataSourceStringListAttr(t, resp, "ids"); !reflect.DeepEqual(got, []string{"epc-b"}) {
			t.Fatalf("ids = %v, want the second page target", got)
		}
		if got := atomic.LoadInt32(calls); got != 2 {
			t.Fatalf("expected 2 page calls, got %d", got)
		}
	})

	t.Run("traversal_completes_without_token", func(t *testing.T) {
		apiClient, calls := newClient(t, []string{
			fmt.Sprintf(`{"RequestId":"mock-request-id","EgressProxyConfigurations":[%s]}`, itemA),
		})
		resp := epgUnitDataSourceRead(t, apiClient, nil)
		if errs := epgUnitDataSourceDiagErrors(resp); len(errs) > 0 {
			t.Fatalf("read failed: %v", errs)
		}
		if got := epgUnitDataSourceStringListAttr(t, resp, "ids"); !reflect.DeepEqual(got, []string{"epc-a"}) {
			t.Fatalf("ids = %v, want single page result", got)
		}
		if got := atomic.LoadInt32(calls); got != 1 {
			t.Fatalf("expected 1 page call, got %d", got)
		}
	})

	t.Run("repeated_token_errors", func(t *testing.T) {
		apiClient, calls := newClient(t, []string{
			fmt.Sprintf(`{"RequestId":"mock-request-id","NextToken":"same-token","EgressProxyConfigurations":[%s]}`, itemA),
			fmt.Sprintf(`{"RequestId":"mock-request-id","NextToken":"same-token","EgressProxyConfigurations":[%s]}`, itemB),
		})
		resp := epgUnitDataSourceRead(t, apiClient, nil)
		errs := epgUnitDataSourceDiagErrors(resp)
		if len(errs) == 0 || !strings.Contains(strings.Join(errs, "\n"), "repeated NextToken") {
			t.Fatalf("expected repeated NextToken error, got %v", errs)
		}
		if got := atomic.LoadInt32(calls); got != 2 {
			t.Fatalf("expected 2 page calls before the duplicate token error, got %d", got)
		}
	})

	t.Run("page_limit_errors", func(t *testing.T) {
		var calls int32
		apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			n := atomic.AddInt32(&calls, 1)
			_, _ = w.Write([]byte(fmt.Sprintf(`{"RequestId":"mock-request-id","NextToken":"page-%d"}`, n)))
		}))
		resp := epgUnitDataSourceRead(t, apiClient, nil)
		errs := epgUnitDataSourceDiagErrors(resp)
		if len(errs) == 0 || !strings.Contains(strings.Join(errs, "\n"), "page limit 1000") {
			t.Fatalf("expected page limit error, got %v", errs)
		}
		if got := atomic.LoadInt32(&calls); got != 1000 {
			t.Fatalf("expected 1000 list calls, got %d", got)
		}
	})

	t.Run("malformed_response_differs_from_empty_result", func(t *testing.T) {
		apiClient, _ := newClient(t, []string{
			`{"RequestId":"mock-request-id","EgressProxyConfigurations":{"bad":true}}`,
		})
		resp := epgUnitDataSourceRead(t, apiClient, nil)
		errs := epgUnitDataSourceDiagErrors(resp)
		if len(errs) == 0 || !strings.Contains(strings.Join(errs, "\n"), "not a list") {
			t.Fatalf("expected non-list response error, got %v", errs)
		}

		apiClient, _ = newClient(t, []string{`{"RequestId":"mock-request-id","NextToken":123}`})
		resp = epgUnitDataSourceRead(t, apiClient, nil)
		errs = epgUnitDataSourceDiagErrors(resp)
		if len(errs) == 0 || !strings.Contains(strings.Join(errs, "\n"), "not a string") {
			t.Fatalf("expected non-string NextToken error, got %v", errs)
		}

		apiClient, _ = newClient(t, []string{`{"RequestId":"mock-request-id"}`})
		resp = epgUnitDataSourceRead(t, apiClient, nil)
		if errs := epgUnitDataSourceDiagErrors(resp); len(errs) > 0 {
			t.Fatalf("legitimate empty result must not error: %v", errs)
		}
		if got := epgUnitDataSourceStringListAttr(t, resp, "ids"); len(got) != 0 {
			t.Fatalf("ids = %v, want empty list", got)
		}
	})
}
