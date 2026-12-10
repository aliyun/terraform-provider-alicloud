package cloudfirewall_test

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	connectivity "github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	cloudfirewall "github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudfirewall"
	datasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	path "github.com/hashicorp/terraform-plugin-framework/path"
	tfsdk "github.com/hashicorp/terraform-plugin-framework/tfsdk"
	types "github.com/hashicorp/terraform-plugin-framework/types"
	tftypes "github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	resource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
	terraform "github.com/hashicorp/terraform-plugin-testing/terraform"
)

// basic0 covers the ids filter together with the field assertions of the
// returned Configs and the TotalCount reported by the list API.
func TestAccAliCloudCloudFirewallExplicitProxyConfigs_basic0(t *testing.T) {
	resourceId := "alicloud_cloud_firewall_explicit_proxy_config.default"
	dataId := "data.alicloud_cloud_firewall_explicit_proxy_configs.default"
	acctest.CheckoutSupportedRegions(t, true, explicitProxyConfigRegions)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudfirewallexplicitproxyconfig%d", acctest.DefaultRegionToTest, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckCloudFirewallExplicitProxyConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudCloudFirewallExplicitProxyConfigsBasic0(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(dataId, "ids.0", resourceId, "id"),
					resource.TestCheckResourceAttr(dataId, "configs.#", "1"),
					resource.TestCheckResourceAttr(dataId, "names.#", "1"),
					resource.TestCheckResourceAttrPair(dataId, "names.0", resourceId, "config_name"),
					resource.TestCheckResourceAttrWith(dataId, "total_count", func(v string) error {
						count, err := strconv.Atoi(v)
						if err != nil {
							return err
						}
						if count < 1 {
							return fmt.Errorf("total_count should be at least 1, got %s", v)
						}
						return nil
					}),
					resource.TestCheckResourceAttrPair(dataId, "configs.0.config_id", resourceId, "id"),
					resource.TestCheckResourceAttrPair(dataId, "configs.0.config_name", resourceId, "config_name"),
					resource.TestCheckResourceAttrPair(dataId, "configs.0.default_action", resourceId, "default_action"),
					resource.TestCheckResourceAttrPair(dataId, "configs.0.app_id_enabled", resourceId, "app_id_enabled"),
					resource.TestCheckResourceAttrPair(dataId, "configs.0.description", resourceId, "description"),
					testAccCheckCloudFirewallExplicitProxyConfigsRemote(dataId, resourceId, "ids"),
				),
			},
			{
				// An explicitly empty ids list means "no filter": the outputs must
				// hold the complete set the API reports, with ids, names and
				// configs in lockstep and total_count equal to their count.
				Config: testAccAliCloudCloudFirewallExplicitProxyConfigsEmptyIds(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudFirewallExplicitProxyConfigsComplete(dataId, resourceId),
					testAccCheckCloudFirewallExplicitProxyConfigsRemote(dataId, resourceId, "all"),
				),
			},
			{
				// The name regex narrows the result to the test resource, so a
				// config count of exactly one also proves the provider-side
				// filter runs after the pagination collected every page.
				Config: testAccAliCloudCloudFirewallExplicitProxyConfigsNameRegex(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "configs.#", "1"),
					resource.TestCheckResourceAttr(dataId, "ids.#", "1"),
					resource.TestCheckResourceAttr(dataId, "names.#", "1"),
					resource.TestCheckResourceAttr(dataId, "names.0", name),
					resource.TestCheckResourceAttrPair(dataId, "configs.0.config_id", resourceId, "id"),
					testAccCheckCloudFirewallExplicitProxyConfigsRemote(dataId, resourceId, "name"),
				),
			},
			{
				// A regex that matches no config yields empty outputs instead of
				// an error or the unfiltered list.
				Config: testAccAliCloudCloudFirewallExplicitProxyConfigsNameRegexNoMatch(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "configs.#", "0"),
					resource.TestCheckResourceAttr(dataId, "ids.#", "0"),
					resource.TestCheckResourceAttr(dataId, "names.#", "0"),
					resource.TestCheckResourceAttrSet(dataId, "total_count"),
					testAccCheckCloudFirewallExplicitProxyConfigsRemote(dataId, resourceId, "none"),
				),
			},
			{
				// An empty description stays a known empty string in the list
				// output instead of being folded into null.
				Config: testAccAliCloudCloudFirewallExplicitProxyConfigsEmptyDescription(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataId, "configs.#", "1"),
					resource.TestCheckResourceAttr(dataId, "configs.0.description", ""),
					resource.TestCheckResourceAttrPair(dataId, "configs.0.config_id", resourceId, "id"),
					testAccCheckCloudFirewallExplicitProxyConfigsRemote(dataId, resourceId, "ids"),
				),
			},
		},
	})
}

// Ten user configs fill the account quota; the system default config adds the
// eleventh row, so a complete result proves that the second page was read.
func TestAccAliCloudCloudFirewallExplicitProxyConfigs_pagination(t *testing.T) {
	dataId := "data.alicloud_cloud_firewall_explicit_proxy_configs.default"
	acctest.CheckoutSupportedRegions(t, true, explicitProxyConfigRegions)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudfirewallexplicitproxyconfigpg%d", acctest.DefaultRegionToTest, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckCloudFirewallExplicitProxyConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudCloudFirewallExplicitProxyConfigsPagination(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudFirewallExplicitProxyConfigsAtLeast(dataId, 11),
				),
			},
		},
	})
}

// testAccCheckCloudFirewallExplicitProxyConfigsComplete asserts that the
// unfiltered outputs describe the same complete set: ids, names and configs
// have one entry per config and total_count equals that number.
func testAccCheckCloudFirewallExplicitProxyConfigsComplete(dataId, resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		attrs, err := testAccCloudFirewallExplicitProxyConfigsAttributes(s, dataId)
		if err != nil {
			return err
		}
		ids, err := testAccCloudFirewallExplicitProxyConfigCount(attrs, "ids.#")
		if err != nil {
			return err
		}
		names, err := testAccCloudFirewallExplicitProxyConfigCount(attrs, "names.#")
		if err != nil {
			return err
		}
		configs, err := testAccCloudFirewallExplicitProxyConfigCount(attrs, "configs.#")
		if err != nil {
			return err
		}
		total, err := testAccCloudFirewallExplicitProxyConfigCount(attrs, "total_count")
		if err != nil {
			return err
		}
		if ids != names || names != configs || configs != total {
			return fmt.Errorf("unfiltered outputs disagree: ids=%d names=%d configs=%d total_count=%d", ids, names, configs, total)
		}
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		found := false
		for i := 0; i < ids; i++ {
			if attrs[fmt.Sprintf("ids.%d", i)] == rs.Primary.ID {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("the unfiltered ids output does not contain %s", rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckCloudFirewallExplicitProxyConfigsAtLeast(dataId string, min int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		attrs, err := testAccCloudFirewallExplicitProxyConfigsAttributes(s, dataId)
		if err != nil {
			return err
		}
		ids, err := testAccCloudFirewallExplicitProxyConfigCount(attrs, "ids.#")
		if err != nil {
			return err
		}
		names, err := testAccCloudFirewallExplicitProxyConfigCount(attrs, "names.#")
		if err != nil {
			return err
		}
		configs, err := testAccCloudFirewallExplicitProxyConfigCount(attrs, "configs.#")
		if err != nil {
			return err
		}
		total, err := testAccCloudFirewallExplicitProxyConfigCount(attrs, "total_count")
		if err != nil {
			return err
		}
		if ids != names || names != configs || configs != total {
			return fmt.Errorf("outputs disagree: ids=%d names=%d configs=%d total_count=%d", ids, names, configs, total)
		}
		if total < min {
			return fmt.Errorf("total_count is %d, want at least %d", total, min)
		}
		return nil
	}
}

func testAccCloudFirewallExplicitProxyConfigsAttributes(s *terraform.State, dataId string) (map[string]string, error) {
	rs, ok := s.RootModule().Resources[dataId]
	if !ok {
		return nil, fmt.Errorf("not found: %s", dataId)
	}
	return rs.Primary.Attributes, nil
}

func testAccCloudFirewallExplicitProxyConfigCount(attrs map[string]string, key string) (int, error) {
	value, ok := attrs[key]
	if !ok {
		return 0, fmt.Errorf("attribute %s is not set", key)
	}
	count, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("attribute %s is %q: %v", key, value, err)
	}
	return count, nil
}

func testAccCheckCloudFirewallExplicitProxyConfigsRemote(dataId, resourceId, filter string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		target, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		remoteItems, remoteTotal, err := cloudfirewall.NewService(client).ListCloudFirewallExplicitProxyConfigs(context.Background())
		if err != nil {
			return fmt.Errorf("independently listing explicit proxy configs: %w", err)
		}
		expected := make([]map[string]interface{}, 0)
		for _, item := range remoteItems {
			configId := fmt.Sprint(item["ConfigId"])
			configName := fmt.Sprint(item["ConfigName"])
			matched := false
			switch filter {
			case "all":
				matched = true
			case "ids":
				matched = configId == target.Primary.ID
			case "name":
				matched = configName == target.Primary.Attributes["config_name"]
			case "none":
				matched = false
			default:
				return fmt.Errorf("unknown remote filter %q", filter)
			}
			if matched {
				expected = append(expected, item)
			}
		}
		attrs, err := testAccCloudFirewallExplicitProxyConfigsAttributes(s, dataId)
		if err != nil {
			return err
		}
		stateTotal, err := testAccCloudFirewallExplicitProxyConfigCount(attrs, "total_count")
		if err != nil {
			return err
		}
		if int64(stateTotal) != remoteTotal {
			return fmt.Errorf("total_count = %d, independently listed TotalCount = %d", stateTotal, remoteTotal)
		}
		for _, key := range []string{"ids.#", "names.#", "configs.#"} {
			count, err := testAccCloudFirewallExplicitProxyConfigCount(attrs, key)
			if err != nil {
				return err
			}
			if count != len(expected) {
				return fmt.Errorf("%s = %d, independently filtered count = %d", key, count, len(expected))
			}
		}
		for i, item := range expected {
			configId := fmt.Sprint(item["ConfigId"])
			configName := fmt.Sprint(item["ConfigName"])
			checks := map[string]string{
				fmt.Sprintf("ids.%d", i):                 configId,
				fmt.Sprintf("names.%d", i):               configName,
				fmt.Sprintf("configs.%d.config_id", i):   configId,
				fmt.Sprintf("configs.%d.config_name", i): configName,
			}
			for key, want := range checks {
				if got := attrs[key]; got != want {
					return fmt.Errorf("%s = %q, independently listed value = %q", key, got, want)
				}
			}
		}
		return nil
	}
}

func testAccAliCloudCloudFirewallExplicitProxyConfigsBasic0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cloud_firewall_explicit_proxy_config" "default" {
  config_name    = var.name
  default_action = "ALLOW"
  app_id_enabled = true
  description    = var.name
}

data "alicloud_cloud_firewall_explicit_proxy_configs" "default" {
  ids = [alicloud_cloud_firewall_explicit_proxy_config.default.id]
}
`, name)
}

// Empty ids list: no filter is applied, so the data source reports the whole
// account-level set.
func testAccAliCloudCloudFirewallExplicitProxyConfigsEmptyIds(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cloud_firewall_explicit_proxy_config" "default" {
  config_name    = var.name
  default_action = "ALLOW"
  app_id_enabled = true
  description    = var.name
}

data "alicloud_cloud_firewall_explicit_proxy_configs" "default" {
  ids = []
}
`, name)
}

func testAccAliCloudCloudFirewallExplicitProxyConfigsPagination(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cloud_firewall_explicit_proxy_config" "default" {
  count = 10

  config_name    = "${var.name}-${count.index}"
  default_action = "ALLOW"
  app_id_enabled = true
  description    = var.name
}

data "alicloud_cloud_firewall_explicit_proxy_configs" "default" {
  ids        = []
  depends_on = [alicloud_cloud_firewall_explicit_proxy_config.default]
}
`, name)
}

func testAccAliCloudCloudFirewallExplicitProxyConfigsNameRegex(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cloud_firewall_explicit_proxy_config" "default" {
  config_name    = var.name
  default_action = "ALLOW"
  app_id_enabled = true
  description    = var.name
}

data "alicloud_cloud_firewall_explicit_proxy_configs" "default" {
  name_regex = "^%s$"
}
`, name, name)
}

func testAccAliCloudCloudFirewallExplicitProxyConfigsNameRegexNoMatch(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cloud_firewall_explicit_proxy_config" "default" {
  config_name    = var.name
  default_action = "ALLOW"
  app_id_enabled = true
  description    = var.name
}

data "alicloud_cloud_firewall_explicit_proxy_configs" "default" {
  name_regex = "^tf-no-such-config-%s$"
}
`, name, name)
}

func testAccAliCloudCloudFirewallExplicitProxyConfigsEmptyDescription(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cloud_firewall_explicit_proxy_config" "default" {
  config_name    = var.name
  default_action = "ALLOW"
  app_id_enabled = true
  description    = ""
}

data "alicloud_cloud_firewall_explicit_proxy_configs" "default" {
  ids = [alicloud_cloud_firewall_explicit_proxy_config.default.id]
}
`, name)
}

func newExplicitProxyConfigsPublicDataSource(t *testing.T, client *connectivity.AliyunClient) datasource.DataSource {
	t.Helper()
	d := cloudfirewall.NewExplicitProxyConfigsDataSource()
	configurable, ok := d.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement DataSourceWithConfigure", d)
	}
	var resp datasource.ConfigureResponse
	configurable.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: client}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring data source: %v", resp.Diagnostics)
	}
	return d
}

func explicitProxyConfigsDataSourceTestType(t *testing.T, d datasource.DataSource) (fwschema.Schema, tftypes.Object) {
	t.Helper()
	var resp datasource.SchemaResponse
	d.Schema(context.Background(), datasource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("building data source schema: %v", resp.Diagnostics)
	}
	objectType, ok := resp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("data source schema type is %T", resp.Schema.Type().TerraformType(context.Background()))
	}
	return resp.Schema, objectType
}

func explicitProxyConfigsTestAPIItems(from, to int) []interface{} {
	items := make([]interface{}, 0, to-from+1)
	for i := from; i <= to; i++ {
		items = append(items, map[string]interface{}{
			"ConfigId":      fmt.Sprintf("id-%d", i),
			"ConfigName":    fmt.Sprintf("name-%d", i),
			"DefaultAction": "ALLOW",
			"AppIdEnabled":  true,
			"Description":   fmt.Sprintf("description-%d", i),
		})
	}
	return items
}

func explicitProxyConfigsTestList(t *testing.T, state tfsdk.State, name string) types.List {
	t.Helper()
	var value types.List
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading %s: %v", name, diags)
	}
	return value
}

func explicitProxyConfigsTestStringList(t *testing.T, state tfsdk.State, name string) []string {
	t.Helper()
	value := explicitProxyConfigsTestList(t, state, name)
	result := make([]string, 0, len(value.Elements()))
	for _, element := range value.Elements() {
		item, ok := element.(types.String)
		if !ok {
			t.Fatalf("%s element is %T", name, element)
		}
		result = append(result, item.ValueString())
	}
	return result
}

func TestUnitAliCloudCloudFirewallExplicitProxyConfigsPublicPagination(t *testing.T) {
	t.Run("reads target on second page", func(t *testing.T) {
		client, recorder := newExplicitProxyConfigTestServer(t, func(action string, form url.Values) map[string]interface{} {
			page, _ := strconv.Atoi(form.Get("CurrentPage"))
			if page == 1 {
				return map[string]interface{}{"Configs": explicitProxyConfigsTestAPIItems(1, 10), "TotalCount": 12}
			}
			return map[string]interface{}{"Configs": explicitProxyConfigsTestAPIItems(11, 12), "TotalCount": 12}
		})
		d := newExplicitProxyConfigsPublicDataSource(t, client)
		dataSchema, objectType := explicitProxyConfigsDataSourceTestType(t, d)
		config := explicitProxyConfigTestValue(objectType, nil)
		resp := &datasource.ReadResponse{State: tfsdk.State{Schema: dataSchema, Raw: config}}
		d.Read(context.Background(), datasource.ReadRequest{Config: tfsdk.Config{Schema: dataSchema, Raw: config}}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("reading two pages: %v", resp.Diagnostics)
		}
		if got := len(recorder.snapshot()); got != 2 {
			t.Fatalf("List calls = %d, want 2", got)
		}
		ids := explicitProxyConfigsTestStringList(t, resp.State, "ids")
		if len(ids) != 12 || ids[11] != "id-12" {
			t.Fatalf("unexpected ids: %v", ids)
		}
		var total types.Int64
		if diags := resp.State.GetAttribute(context.Background(), path.Root("total_count"), &total); diags.HasError() {
			t.Fatalf("reading total_count: %v", diags)
		}
		if total.ValueInt64() != 12 {
			t.Fatalf("total_count = %d, want 12", total.ValueInt64())
		}
	})

	t.Run("repeated page is an error", func(t *testing.T) {
		client, _ := newExplicitProxyConfigTestServer(t, func(string, url.Values) map[string]interface{} {
			return map[string]interface{}{"Configs": explicitProxyConfigsTestAPIItems(1, 10), "TotalCount": 12}
		})
		d := newExplicitProxyConfigsPublicDataSource(t, client)
		dataSchema, objectType := explicitProxyConfigsDataSourceTestType(t, d)
		config := explicitProxyConfigTestValue(objectType, nil)
		resp := &datasource.ReadResponse{State: tfsdk.State{Schema: dataSchema, Raw: config}}
		d.Read(context.Background(), datasource.ReadRequest{Config: tfsdk.Config{Schema: dataSchema, Raw: config}}, resp)
		if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "did not advance") {
			t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
		}
	})

	t.Run("missing ConfigId is an explicit identity error", func(t *testing.T) {
		client, recorder := newExplicitProxyConfigTestServer(t, func(string, url.Values) map[string]interface{} {
			return map[string]interface{}{
				"Configs": []interface{}{
					map[string]interface{}{"ConfigName": "missing-1"},
					map[string]interface{}{"ConfigName": "missing-2"},
				},
				"TotalCount": 2,
			}
		})
		d := newExplicitProxyConfigsPublicDataSource(t, client)
		dataSchema, objectType := explicitProxyConfigsDataSourceTestType(t, d)
		config := explicitProxyConfigTestValue(objectType, nil)
		resp := &datasource.ReadResponse{State: tfsdk.State{Schema: dataSchema, Raw: config}}
		d.Read(context.Background(), datasource.ReadRequest{Config: tfsdk.Config{Schema: dataSchema, Raw: config}}, resp)
		if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "without ConfigId") {
			t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
		}
		if got := len(recorder.snapshot()); got != 1 {
			t.Fatalf("List calls = %d, want 1 before the identity error", got)
		}
	})

	t.Run("duplicate IDs do not terminate before all unique configs", func(t *testing.T) {
		client, recorder := newExplicitProxyConfigTestServer(t, func(action string, form url.Values) map[string]interface{} {
			page, _ := strconv.Atoi(form.Get("CurrentPage"))
			switch page {
			case 1:
				return map[string]interface{}{"Configs": explicitProxyConfigsTestAPIItems(1, 10), "TotalCount": 15}
			case 2:
				return map[string]interface{}{"Configs": append(explicitProxyConfigsTestAPIItems(1, 5), explicitProxyConfigsTestAPIItems(11, 12)...), "TotalCount": 15}
			default:
				return map[string]interface{}{"Configs": explicitProxyConfigsTestAPIItems(13, 15), "TotalCount": 15}
			}
		})
		d := newExplicitProxyConfigsPublicDataSource(t, client)
		dataSchema, objectType := explicitProxyConfigsDataSourceTestType(t, d)
		config := explicitProxyConfigTestValue(objectType, nil)
		resp := &datasource.ReadResponse{State: tfsdk.State{Schema: dataSchema, Raw: config}}
		d.Read(context.Background(), datasource.ReadRequest{Config: tfsdk.Config{Schema: dataSchema, Raw: config}}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("reading duplicate pages: %v", resp.Diagnostics)
		}
		if got := len(recorder.snapshot()); got != 3 {
			t.Fatalf("List calls = %d, want 3 before all unique configs were read", got)
		}
		if ids := explicitProxyConfigsTestStringList(t, resp.State, "ids"); len(ids) != 15 || ids[14] != "id-15" {
			t.Fatalf("unexpected ids after duplicate pages: %v", ids)
		}
	})

	t.Run("non-terminating pages are an error", func(t *testing.T) {
		client, recorder := newExplicitProxyConfigTestServer(t, func(action string, form url.Values) map[string]interface{} {
			page, _ := strconv.Atoi(form.Get("CurrentPage"))
			from := (page-1)*10 + 1
			return map[string]interface{}{"Configs": explicitProxyConfigsTestAPIItems(from, from+9), "TotalCount": 0}
		})
		d := newExplicitProxyConfigsPublicDataSource(t, client)
		dataSchema, objectType := explicitProxyConfigsDataSourceTestType(t, d)
		config := explicitProxyConfigTestValue(objectType, nil)
		resp := &datasource.ReadResponse{State: tfsdk.State{Schema: dataSchema, Raw: config}}
		d.Read(context.Background(), datasource.ReadRequest{Config: tfsdk.Config{Schema: dataSchema, Raw: config}}, resp)
		if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "did not terminate") {
			t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
		}
		if got := len(recorder.snapshot()); got != 100 {
			t.Fatalf("List calls = %d, want page guard at 100", got)
		}
	})
}

func TestUnitAliCloudCloudFirewallExplicitProxyConfigsPublicNumericBooleans(t *testing.T) {
	client, _ := newExplicitProxyConfigTestServer(t, func(string, url.Values) map[string]interface{} {
		return map[string]interface{}{
			"Configs": []interface{}{
				map[string]interface{}{
					"ConfigId": "id-1", "ConfigName": "name-1", "DefaultAction": "ALLOW", "AppIdEnabled": 0, "Description": "",
				},
			},
			"TotalCount": 1,
		}
	})
	d := newExplicitProxyConfigsPublicDataSource(t, client)
	dataSchema, objectType := explicitProxyConfigsDataSourceTestType(t, d)
	config := explicitProxyConfigTestValue(objectType, nil)
	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: dataSchema, Raw: config}}
	d.Read(context.Background(), datasource.ReadRequest{Config: tfsdk.Config{Schema: dataSchema, Raw: config}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading numeric boolean output: %v", resp.Diagnostics)
	}
	var value types.Bool
	if diags := resp.State.GetAttribute(context.Background(), path.Root("configs").AtListIndex(0).AtName("app_id_enabled"), &value); diags.HasError() {
		t.Fatalf("reading app_id_enabled: %v", diags)
	}
	if value.IsNull() || value.IsUnknown() || value.ValueBool() {
		t.Fatalf("app_id_enabled = %v, want known false", value)
	}
}

func TestUnitAliCloudCloudFirewallExplicitProxyConfigsPublicTotalCount(t *testing.T) {
	cases := []struct {
		name      string
		response  map[string]interface{}
		wantTotal int64
		wantError string
	}{
		{name: "valid zero", response: map[string]interface{}{"Configs": []interface{}{}, "TotalCount": 0}, wantTotal: 0},
		{name: "string count", response: map[string]interface{}{"Configs": explicitProxyConfigsTestAPIItems(1, 1), "TotalCount": "1"}, wantTotal: 1},
		{name: "missing count", response: map[string]interface{}{"Configs": []interface{}{}}, wantError: "does not contain TotalCount"},
		{name: "invalid string", response: map[string]interface{}{"Configs": []interface{}{}, "TotalCount": "bad"}, wantError: "invalid TotalCount"},
		{name: "fractional count", response: map[string]interface{}{"Configs": []interface{}{}, "TotalCount": 1.5}, wantError: "invalid TotalCount"},
		{name: "negative count", response: map[string]interface{}{"Configs": []interface{}{}, "TotalCount": -1}, wantError: "invalid TotalCount"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := newExplicitProxyConfigTestServer(t, func(string, url.Values) map[string]interface{} {
				return tc.response
			})
			d := newExplicitProxyConfigsPublicDataSource(t, client)
			dataSchema, objectType := explicitProxyConfigsDataSourceTestType(t, d)
			config := explicitProxyConfigTestValue(objectType, nil)
			resp := &datasource.ReadResponse{State: tfsdk.State{Schema: dataSchema, Raw: config}}
			d.Read(context.Background(), datasource.ReadRequest{Config: tfsdk.Config{Schema: dataSchema, Raw: config}}, resp)
			if tc.wantError != "" {
				if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), tc.wantError) {
					t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
				}
				return
			}
			if resp.Diagnostics.HasError() {
				t.Fatalf("reading valid TotalCount: %v", resp.Diagnostics)
			}
			var total types.Int64
			if diags := resp.State.GetAttribute(context.Background(), path.Root("total_count"), &total); diags.HasError() {
				t.Fatalf("reading total_count: %v", diags)
			}
			if total.ValueInt64() != tc.wantTotal {
				t.Fatalf("total_count = %d, want %d", total.ValueInt64(), tc.wantTotal)
			}
		})
	}
}
