package apig_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	apig "github.com/aliyun/terraform-provider-alicloud/alicloud/service/apig"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

func TestAccAliCloudApigServiceDataSource(t *testing.T) {
	acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
	rand := tfacctest.RandIntRange(1000000, 9999999)

	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAliCloudApigServicesDataSourceConfig(rand, map[string]string{
			"ids": `["${alicloud_apig_service.default.id}"]`,
		}),
		FakeConfig: testAccCheckAliCloudApigServicesDataSourceConfig(rand, map[string]string{
			"ids": `["${alicloud_apig_service.default.id}_fake"]`,
		}),
	}

	nameRegexConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAliCloudApigServicesDataSourceConfig(rand, map[string]string{
			"name_regex": `"${alicloud_apig_service.default.service_name}"`,
		}),
		FakeConfig: testAccCheckAliCloudApigServicesDataSourceConfig(rand, map[string]string{
			"name_regex": `"${alicloud_apig_service.default.service_name}_fake"`,
		}),
	}

	gatewayIdConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAliCloudApigServicesDataSourceConfig(rand, map[string]string{
			"ids":        `["${alicloud_apig_service.default.id}"]`,
			"gateway_id": `"${alicloud_apig_service.default.gateway_id}"`,
		}),
		FakeConfig: testAccCheckAliCloudApigServicesDataSourceConfig(rand, map[string]string{
			"ids":        `["${alicloud_apig_service.default.id}_fake"]`,
			"gateway_id": `"${alicloud_apig_service.default.gateway_id}"`,
		}),
	}

	sourceTypeConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAliCloudApigServicesDataSourceConfig(rand, map[string]string{
			"ids":         `["${alicloud_apig_service.default.id}"]`,
			"source_type": `"${alicloud_apig_service.default.source_type}"`,
		}),
		FakeConfig: testAccCheckAliCloudApigServicesDataSourceConfig(rand, map[string]string{
			"ids":         `["${alicloud_apig_service.default.id}_fake"]`,
			"source_type": `"${alicloud_apig_service.default.source_type}"`,
		}),
	}

	resourceGroupConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAliCloudApigServicesDataSourceConfig(rand, map[string]string{
			"ids":               `["${alicloud_apig_service.default.id}"]`,
			"resource_group_id": `"${alicloud_apig_service.default.resource_group_id}"`,
		}),
		FakeConfig: testAccCheckAliCloudApigServicesDataSourceConfig(rand, map[string]string{
			"ids":               `["${alicloud_apig_service.default.id}_fake"]`,
			"resource_group_id": `"${alicloud_apig_service.default.resource_group_id}"`,
		}),
	}

	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAliCloudApigServicesDataSourceConfig(rand, map[string]string{
			"ids":               `["${alicloud_apig_service.default.id}"]`,
			"name_regex":        `"${alicloud_apig_service.default.service_name}"`,
			"gateway_id":        `"${alicloud_apig_service.default.gateway_id}"`,
			"source_type":       `"${alicloud_apig_service.default.source_type}"`,
			"resource_group_id": `"${alicloud_apig_service.default.resource_group_id}"`,
		}),
		FakeConfig: testAccCheckAliCloudApigServicesDataSourceConfig(rand, map[string]string{
			"ids":               `["${alicloud_apig_service.default.id}_fake"]`,
			"name_regex":        `"${alicloud_apig_service.default.service_name}_fake"`,
			"gateway_id":        `"${alicloud_apig_service.default.gateway_id}"`,
			"source_type":       `"${alicloud_apig_service.default.source_type}"`,
			"resource_group_id": `"${alicloud_apig_service.default.resource_group_id}"`,
		}),
	}

	AliCloudApigServicesCheckInfo.DataSourceTestCheck(t, rand, idsConf, nameRegexConf, gatewayIdConf, sourceTypeConf, resourceGroupConf, allConf)
}

var existAliCloudApigServicesMapFunc = func(rand int) map[string]string {
	return map[string]string{
		"services.#":                   "1",
		"services.0.id":                acctest.CHECKSET,
		"services.0.service_id":        acctest.CHECKSET,
		"services.0.service_name":      acctest.CHECKSET,
		"services.0.source_type":       "VIP",
		"services.0.gateway_id":        acctest.CHECKSET,
		"services.0.resource_group_id": acctest.CHECKSET,
		"services.0.create_timestamp":  acctest.CHECKSET,
		"services.0.use_socks5_proxy":  "true",
		"ids.#":                        "1",
		"names.#":                      "1",
	}
}

var fakeAliCloudApigServicesMapFunc = func(rand int) map[string]string {
	return map[string]string{
		"services.#": "0",
		"ids.#":      "0",
		"names.#":    "0",
	}
}

var AliCloudApigServicesCheckInfo = acctest.DataSourceAttr{
	ResourceId:   "data.alicloud_apig_services.default",
	ExistMapFunc: existAliCloudApigServicesMapFunc,
	FakeMapFunc:  fakeAliCloudApigServicesMapFunc,
}

func testAccCheckAliCloudApigServicesDataSourceConfig(rand int, attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}
	config := fmt.Sprintf(`
variable "name" {
  default = "tf-testacc-apig-service-ds-%d"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_apig_gateway" "default" {
  gateway_name = var.name
  spec         = "apigw.small.x1"
  payment_type = "PayAsYouGo"
  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }
  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }
  zone_config {
    select_option = "Auto"
  }
  network_access_config {
    type = "Intranet"
  }
  log_config {
    sls {
      enable = "false"
    }
  }
}

resource "alicloud_apig_service" "default" {
  service_name     = var.name
  source_type      = "VIP"
  gateway_id       = alicloud_apig_gateway.default.id
  addresses        = ["127.0.0.1:8080"]
  use_socks5_proxy = true
}

data "alicloud_apig_services" "default" {
  %s
}
`, rand, strings.Join(pairs, "\n  "))
	return config
}

func TestUnitAliCloudApigServiceDataSourceUseSocks5ProxyRead(t *testing.T) {
	// One ListServices page covers the response shapes the data source mapping
	// must handle: an absent key, an explicit null, an explicit false and an
	// explicit true. Absent, null and explicit false map to false; explicit
	// true maps to true.
	responseBody := `{"code":"Ok","message":"success","data":{"items":[` +
		`{"serviceId":"svc-missing","name":"svc-missing","sourceType":"DNS","gatewayId":"gw-unit","protocol":"HTTP","addresses":["127.0.0.1:8080"],"healthyPanicThreshold":1,"createTimestamp":1725617840096,"updateTimestamp":1725868548440},` +
		`{"serviceId":"svc-null","name":"svc-null","sourceType":"DNS","gatewayId":"gw-unit","protocol":"HTTP","addresses":["127.0.0.1:8080"],"healthyPanicThreshold":1,"createTimestamp":1725617840096,"updateTimestamp":1725868548440,"useSocks5Proxy":null},` +
		`{"serviceId":"svc-false","name":"svc-false","sourceType":"FC3","gatewayId":"gw-unit","protocol":"HTTP","addresses":["127.0.0.1:8080"],"healthyPanicThreshold":1,"createTimestamp":1725617840096,"updateTimestamp":1725868548440,"useSocks5Proxy":false},` +
		`{"serviceId":"svc-true","name":"svc-true","sourceType":"VIP","gatewayId":"gw-unit","protocol":"HTTP","addresses":["127.0.0.1:8080"],"healthyPanicThreshold":1,"createTimestamp":1725617840096,"updateTimestamp":1725868548440,"useSocks5Proxy":true}` +
		`]}}`
	requestCount := 0
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && r.URL.Path == "/v1/services" {
			requestCount++
			_, _ = w.Write([]byte(responseBody))
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected path"}`))
	}
	c := newUnitApigServiceClient(t, handler)
	ds := apig.DataSourceServices()
	outputPath := filepath.Join(t.TempDir(), "services.json")
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"output_file": outputPath})
	if err := ds.Read(d, c); err != nil {
		t.Fatalf("DataSourceServices().Read() error = %s", err)
	}
	if requestCount != 1 {
		t.Fatalf("ListServices called %d times, want 1", requestCount)
	}
	services, ok := d.Get("services").([]interface{})
	if !ok {
		t.Fatalf("services = %#v, want a list", d.Get("services"))
	}
	if len(services) != 4 {
		t.Fatalf("services.# = %d, want 4", len(services))
	}
	want := []struct {
		serviceID      string
		useSocks5Proxy bool
	}{
		{serviceID: "svc-missing", useSocks5Proxy: false},
		{serviceID: "svc-null", useSocks5Proxy: false},
		{serviceID: "svc-false", useSocks5Proxy: false},
		{serviceID: "svc-true", useSocks5Proxy: true},
	}
	for i, tc := range want {
		if got := d.Get(fmt.Sprintf("services.%d.service_id", i)); got != tc.serviceID {
			t.Fatalf("services.%d.service_id = %v, want %s", i, got, tc.serviceID)
		}
		if got := d.Get(fmt.Sprintf("services.%d.use_socks5_proxy", i)); got != tc.useSocks5Proxy {
			t.Fatalf("services.%d.use_socks5_proxy = %v, want %v", i, got, tc.useSocks5Proxy)
		}
	}
	// output_file preserves the mapped values before SDK flattening normalizes
	// a nil into the zero bool: an omitted or null response must map to an
	// explicit false, not to null.
	rawOutput, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read output_file: %s", err)
	}
	var written []map[string]interface{}
	if err := json.Unmarshal(rawOutput, &written); err != nil {
		t.Fatalf("parse output_file: %s", err)
	}
	if len(written) != len(want) {
		t.Fatalf("output_file entries = %d, want %d", len(written), len(want))
	}
	for i, tc := range want {
		if got := fmt.Sprint(written[i]["service_id"]); got != tc.serviceID {
			t.Fatalf("output_file[%d].service_id = %q, want %q", i, got, tc.serviceID)
		}
		got, ok := written[i]["use_socks5_proxy"].(bool)
		if !ok || got != tc.useSocks5Proxy {
			t.Fatalf("output_file[%d].use_socks5_proxy = %#v (bool=%v), want %v", i, written[i]["use_socks5_proxy"], ok, tc.useSocks5Proxy)
		}
	}
}

func TestUnitAliCloudApigServiceDataSourceUseSocks5ProxySchema(t *testing.T) {
	services, ok := apig.DataSourceServices().Schema["services"]
	if !ok {
		t.Fatal("alicloud_apig_services schema is missing services")
	}
	item, ok := services.Elem.(*schema.Resource)
	if !ok {
		t.Fatal("alicloud_apig_services.services element is not a resource")
	}
	field, ok := item.Schema["use_socks5_proxy"]
	if !ok {
		t.Fatal("alicloud_apig_services.services item schema is missing use_socks5_proxy")
	}
	if field.Type != schema.TypeBool || field.Optional || !field.Computed {
		t.Fatalf("unexpected services.use_socks5_proxy schema: type=%v optional=%v computed=%v", field.Type, field.Optional, field.Computed)
	}
}
