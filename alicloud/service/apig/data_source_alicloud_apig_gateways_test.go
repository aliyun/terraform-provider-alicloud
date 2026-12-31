package apig_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	credentials "github.com/aliyun/credentials-go/credentials"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	apig "github.com/aliyun/terraform-provider-alicloud/alicloud/service/apig"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

func TestAccAliCloudApigGatewayDataSource(t *testing.T) {
	acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
	rand := tfacctest.RandIntRange(1000000, 9999999)

	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAliCloudApigGatewaysDataSourceConfig(rand, map[string]string{
			"ids": `["${alicloud_apig_gateway.default.id}"]`,
		}),
		FakeConfig: testAccCheckAliCloudApigGatewaysDataSourceConfig(rand, map[string]string{
			"ids": `["${alicloud_apig_gateway.default.id}_fake"]`,
		}),
	}

	nameRegexConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAliCloudApigGatewaysDataSourceConfig(rand, map[string]string{
			"name_regex": `"${alicloud_apig_gateway.default.gateway_name}"`,
		}),
		FakeConfig: testAccCheckAliCloudApigGatewaysDataSourceConfig(rand, map[string]string{
			"name_regex": `"${alicloud_apig_gateway.default.gateway_name}_fake"`,
		}),
	}

	gatewayNameConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAliCloudApigGatewaysDataSourceConfig(rand, map[string]string{
			"ids":          `["${alicloud_apig_gateway.default.id}"]`,
			"gateway_name": `"${alicloud_apig_gateway.default.gateway_name}"`,
		}),
		FakeConfig: testAccCheckAliCloudApigGatewaysDataSourceConfig(rand, map[string]string{
			"ids":          `["${alicloud_apig_gateway.default.id}"]`,
			"gateway_name": `"${alicloud_apig_gateway.default.gateway_name}_fake"`,
		}),
	}

	resourceGroupConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAliCloudApigGatewaysDataSourceConfig(rand, map[string]string{
			"ids":               `["${alicloud_apig_gateway.default.id}"]`,
			"resource_group_id": `"${alicloud_apig_gateway.default.resource_group_id}"`,
		}),
		FakeConfig: testAccCheckAliCloudApigGatewaysDataSourceConfig(rand, map[string]string{
			"ids":               `["${alicloud_apig_gateway.default.id}"]`,
			"resource_group_id": `"${alicloud_apig_gateway.default.resource_group_id}_fake"`,
		}),
	}

	enableDetailsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAliCloudApigGatewaysDataSourceConfig(rand, map[string]string{
			"ids":            `["${alicloud_apig_gateway.default.id}"]`,
			"enable_details": `"true"`,
		}),
		FakeConfig: testAccCheckAliCloudApigGatewaysDataSourceConfig(rand, map[string]string{
			"ids":            `["${alicloud_apig_gateway.default.id}_fake"]`,
			"enable_details": `"true"`,
		}),
	}

	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAliCloudApigGatewaysDataSourceConfig(rand, map[string]string{
			"ids":               `["${alicloud_apig_gateway.default.id}"]`,
			"name_regex":        `"${alicloud_apig_gateway.default.gateway_name}"`,
			"gateway_name":      `"${alicloud_apig_gateway.default.gateway_name}"`,
			"resource_group_id": `"${alicloud_apig_gateway.default.resource_group_id}"`,
			"enable_details":    `"true"`,
		}),
		FakeConfig: testAccCheckAliCloudApigGatewaysDataSourceConfig(rand, map[string]string{
			"ids":               `["${alicloud_apig_gateway.default.id}_fake"]`,
			"name_regex":        `"${alicloud_apig_gateway.default.gateway_name}_fake"`,
			"gateway_name":      `"${alicloud_apig_gateway.default.gateway_name}_fake"`,
			"resource_group_id": `"${alicloud_apig_gateway.default.resource_group_id}"`,
			"enable_details":    `"true"`,
		}),
	}

	AliCloudApigGatewaysCheckInfo.DataSourceTestCheck(t, rand, idsConf, nameRegexConf, gatewayNameConf, resourceGroupConf, enableDetailsConf, allConf)
}

var existAliCloudApigGatewaysMapFunc = func(rand int) map[string]string {
	return map[string]string{
		"gateways.#":                   "1",
		"gateways.0.id":                acctest.CHECKSET,
		"gateways.0.gateway_id":        acctest.CHECKSET,
		"gateways.0.gateway_name":      acctest.CHECKSET,
		"gateways.0.payment_type":      "PayAsYouGo",
		"gateways.0.spec":              acctest.CHECKSET,
		"gateways.0.status":            acctest.CHECKSET,
		"gateways.0.create_time":       acctest.CHECKSET,
		"gateways.0.resource_group_id": acctest.CHECKSET,
		"ids.#":                        "1",
		"names.#":                      "1",
	}
}

var fakeAliCloudApigGatewaysMapFunc = func(rand int) map[string]string {
	return map[string]string{
		"gateways.#": "0",
		"ids.#":      "0",
		"names.#":    "0",
	}
}

var AliCloudApigGatewaysCheckInfo = acctest.DataSourceAttr{
	ResourceId:   "data.alicloud_apig_gateways.default",
	ExistMapFunc: existAliCloudApigGatewaysMapFunc,
	FakeMapFunc:  fakeAliCloudApigGatewaysMapFunc,
}

func testAccCheckAliCloudApigGatewaysDataSourceConfig(rand int, attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}
	config := fmt.Sprintf(`
variable "name" {
  default = "tf-testacc-apig-gateway-ds-%d"
}

data "alicloud_resource_manager_resource_groups" "default" {}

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
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.1
}

data "alicloud_apig_gateways" "default" {
  %s
}
`, rand, strings.Join(pairs, "\n  "))
	return config
}

// ---- pagination unit tests for the alicloud_apig_gateways data source ----
//
// The Read path is exercised through the public DataSourceGateways() entry
// against a local HTTP server that answers ListGateways. The scenarios pin
// the pagination completeness contract: the walk ends on the signals the
// server echoes in data (totalSize, then pageSize) instead of on the locally
// requested page size, fails when totalSize still has items left but a page
// comes back empty, and only falls back to the requested page size when the
// response carries neither signal.

const gatewaysUnitScanLimitPages = 100

type gatewaysUnitRequest struct {
	pageNumber      string
	pageSize        string
	gatewayID       string
	name            string
	resourceGroupID string
}

type gatewaysUnitRequestLog struct {
	mu       sync.Mutex
	requests []gatewaysUnitRequest
}

func (l *gatewaysUnitRequestLog) record(r *http.Request) {
	query := r.URL.Query()
	l.mu.Lock()
	defer l.mu.Unlock()
	l.requests = append(l.requests, gatewaysUnitRequest{
		pageNumber:      query.Get("pageNumber"),
		pageSize:        query.Get("pageSize"),
		gatewayID:       query.Get("gatewayId"),
		name:            query.Get("name"),
		resourceGroupID: query.Get("resourceGroupId"),
	})
}

func (l *gatewaysUnitRequestLog) snapshot() []gatewaysUnitRequest {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]gatewaysUnitRequest, len(l.requests))
	copy(out, l.requests)
	return out
}

func newGatewaysUnitClient(t *testing.T, respond func(page int) (int, string)) (*tfclient.AliyunClient, *gatewaysUnitRequestLog) {
	t.Helper()
	requests := &gatewaysUnitRequestLog{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/gateways" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
			return
		}
		requests.record(r)
		page, err := strconv.Atoi(r.URL.Query().Get("pageNumber"))
		if err != nil {
			page = 1
		}
		status, body := respond(page)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build unit credential: %s", err)
	}
	endpoints := new(sync.Map)
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatalf("build unit client: %s", err)
	}
	endpoints.Store("apig", endpoint)
	return client, requests
}

func runGatewaysUnitRead(t *testing.T, filters map[string]interface{}, respond func(page int) (int, string)) (*schema.ResourceData, []gatewaysUnitRequest, error) {
	t.Helper()
	client, requests := newGatewaysUnitClient(t, respond)
	ds := apig.DataSourceGateways()
	d := schema.TestResourceDataRaw(t, ds.Schema, filters)
	err := ds.Read(d, client)
	return d, requests.snapshot(), err
}

func gatewaysUnitItem(id int, name string, itemTags map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"gatewayId":       fmt.Sprintf("gw-%02d", id),
		"name":            name,
		"createFrom":      "Console",
		"createTimestamp": 1700000000 + id,
		"expireTimestamp": 0,
		"gatewayEdition":  "Basic",
		"gatewayType":     "API",
		"chargeType":      "POSTPAY",
		"resourceGroupId": "rg-default",
		"spec":            "apigw.small.x1",
		"status":          "Running",
		"targetVersion":   "1.0.0",
		"updateTimestamp": 1700000000 + id,
		"version":         "1.0.0",
		"tags":            itemTags,
	}
}

func gatewaysUnitItems(start, count int) []map[string]interface{} {
	items := make([]map[string]interface{}, 0, count)
	for i := start; i < start+count; i++ {
		items = append(items, gatewaysUnitItem(i, fmt.Sprintf("gateway-%02d", i), nil))
	}
	return items
}

func gatewaysUnitBody(items []map[string]interface{}, signals string) string {
	itemsJSON, err := json.Marshal(items)
	if err != nil {
		panic(fmt.Sprintf("marshal gateways unit items: %v", err))
	}
	return fmt.Sprintf(`{"code":"Ok","message":"success","requestId":"r","data":{"items":%s%s}}`, itemsJSON, signals)
}

func gatewaysUnitIDs(d *schema.ResourceData) []string {
	raw, _ := d.Get("ids").([]interface{})
	ids := make([]string, 0, len(raw))
	for _, v := range raw {
		ids = append(ids, fmt.Sprint(v))
	}
	return ids
}

func gatewaysUnitList(d *schema.ResourceData, key string) []interface{} {
	raw, _ := d.Get(key).([]interface{})
	return raw
}

func TestUnitApigGatewaysReadWalksServerCappedPages(t *testing.T) {
	respond := func(page int) (int, string) {
		switch page {
		case 1:
			return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 10), `,"totalSize":25,"pageSize":10`)
		case 2:
			return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(11, 10), `,"totalSize":25,"pageSize":10`)
		case 3:
			return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(21, 5), `,"totalSize":25,"pageSize":10`)
		default:
			return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":25,"pageSize":10`)
		}
	}

	d, requests, err := runGatewaysUnitRead(t, nil, respond)
	if err != nil {
		t.Fatalf("Read() error = %v, want nil", err)
	}
	if len(requests) != 3 {
		t.Fatalf("ListGateways requests = %d, want 3", len(requests))
	}
	for i, req := range requests {
		if req.pageSize != "50" {
			t.Errorf("request %d pageSize = %q, want %q", i+1, req.pageSize, "50")
		}
		if req.pageNumber != strconv.Itoa(i+1) {
			t.Errorf("request %d pageNumber = %q, want %q", i+1, req.pageNumber, strconv.Itoa(i+1))
		}
	}
	ids := gatewaysUnitIDs(d)
	if len(ids) != 25 {
		t.Fatalf("ids count = %d, want 25", len(ids))
	}
	if ids[0] != "gw-01" || ids[24] != "gw-25" {
		t.Errorf("ids = [%s ... %s], want [gw-01 ... gw-25]", ids[0], ids[24])
	}
	if got := len(d.Get("names").([]interface{})); got != 25 {
		t.Errorf("names count = %d, want 25", got)
	}
	if got := len(d.Get("gateways").([]interface{})); got != 25 {
		t.Errorf("gateways count = %d, want 25", got)
	}
}

func TestUnitApigGatewaysReadWalksEchoedPageSize(t *testing.T) {
	respond := func(page int) (int, string) {
		switch page {
		case 1:
			return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 10), `,"pageSize":10`)
		case 2:
			return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(11, 10), `,"pageSize":10`)
		case 3:
			return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(21, 5), `,"pageSize":10`)
		default:
			return http.StatusOK, gatewaysUnitBody(nil, `,"pageSize":10`)
		}
	}

	d, requests, err := runGatewaysUnitRead(t, nil, respond)
	if err != nil {
		t.Fatalf("Read() error = %v, want nil", err)
	}
	if len(requests) != 3 {
		t.Fatalf("ListGateways requests = %d, want 3", len(requests))
	}
	if got := len(gatewaysUnitIDs(d)); got != 25 {
		t.Fatalf("ids count = %d, want 25", got)
	}
}

func TestUnitApigGatewaysReadFiltersAcrossCappedPages(t *testing.T) {
	itemsPage1 := gatewaysUnitItems(1, 10)
	itemsPage1[6]["tags"] = map[string]interface{}{"env": "prod"}
	itemsPage2 := gatewaysUnitItems(11, 10)
	itemsPage2[2]["tags"] = map[string]interface{}{"env": "prod"}
	itemsPage3 := gatewaysUnitItems(21, 5)

	respond := func(page int) (int, string) {
		switch page {
		case 1:
			return http.StatusOK, gatewaysUnitBody(itemsPage1, `,"totalSize":25,"pageSize":10`)
		case 2:
			return http.StatusOK, gatewaysUnitBody(itemsPage2, `,"totalSize":25,"pageSize":10`)
		case 3:
			return http.StatusOK, gatewaysUnitBody(itemsPage3, `,"totalSize":25,"pageSize":10`)
		default:
			return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":25,"pageSize":10`)
		}
	}

	for _, tc := range []struct {
		name    string
		filters map[string]interface{}
		wantIDs []string
	}{
		{"ids matches item on last page", map[string]interface{}{"ids": []interface{}{"gw-25"}}, []string{"gw-25"}},
		{"name_regex matches only on last page", map[string]interface{}{"name_regex": "^gateway-2[0-5]$"}, []string{"gw-20", "gw-21", "gw-22", "gw-23", "gw-24", "gw-25"}},
		{"tags matches across pages", map[string]interface{}{"tags": map[string]interface{}{"env": "prod"}}, []string{"gw-07", "gw-13"}},
		{"no local match still walks every page", map[string]interface{}{"ids": []interface{}{"gw-missing"}}, []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, requests, err := runGatewaysUnitRead(t, tc.filters, respond)
			if err != nil {
				t.Fatalf("Read() error = %v, want nil", err)
			}
			if len(requests) != 3 {
				t.Fatalf("ListGateways requests = %d, want 3", len(requests))
			}
			ids := gatewaysUnitIDs(d)
			if len(ids) != len(tc.wantIDs) {
				t.Fatalf("ids = %v, want %v", ids, tc.wantIDs)
			}
			for i := range tc.wantIDs {
				if ids[i] != tc.wantIDs[i] {
					t.Fatalf("ids = %v, want %v", ids, tc.wantIDs)
				}
			}
		})
	}
}

func TestUnitApigGatewaysReadSendsServerSideFilters(t *testing.T) {
	filters := map[string]interface{}{
		"gateway_id":        "gw-01",
		"gateway_name":      "gateway-01",
		"resource_group_id": "rg-default",
	}

	t.Run("every page keeps the server-side filters", func(t *testing.T) {
		respond := func(page int) (int, string) {
			switch page {
			case 1:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 10), `,"totalSize":25,"pageSize":10`)
			case 2:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(11, 10), `,"totalSize":25,"pageSize":10`)
			case 3:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(21, 5), `,"totalSize":25,"pageSize":10`)
			default:
				return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":25,"pageSize":10`)
			}
		}

		d, requests, err := runGatewaysUnitRead(t, filters, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 3 {
			t.Fatalf("ListGateways requests = %d, want 3", len(requests))
		}
		for i, req := range requests {
			if req.gatewayID != "gw-01" || req.name != "gateway-01" || req.resourceGroupID != "rg-default" {
				t.Errorf("request %d query = %+v, want gatewayId=gw-01 name=gateway-01 resourceGroupId=rg-default", i+1, req)
			}
			if req.pageNumber != strconv.Itoa(i+1) {
				t.Errorf("request %d pageNumber = %q, want %q", i+1, req.pageNumber, strconv.Itoa(i+1))
			}
			if req.pageSize != "50" {
				t.Errorf("request %d pageSize = %q, want %q", i+1, req.pageSize, "50")
			}
		}
		wantIDs := make([]string, 0, 25)
		for i := 1; i <= 25; i++ {
			wantIDs = append(wantIDs, fmt.Sprintf("gw-%02d", i))
		}
		if ids := gatewaysUnitIDs(d); !reflect.DeepEqual(ids, wantIDs) {
			t.Errorf("ids = %v, want %v", ids, wantIDs)
		}
		if got := len(gatewaysUnitList(d, "names")); got != 25 {
			t.Errorf("names count = %d, want 25", got)
		}
		if got := len(gatewaysUnitList(d, "gateways")); got != 25 {
			t.Errorf("gateways count = %d, want 25", got)
		}
	})

	t.Run("no matching gateway returns an empty listing", func(t *testing.T) {
		respond := func(page int) (int, string) {
			return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":0,"pageSize":10`)
		}

		d, requests, err := runGatewaysUnitRead(t, filters, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 1 {
			t.Fatalf("ListGateways requests = %d, want 1", len(requests))
		}
		req := requests[0]
		if req.gatewayID != "gw-01" || req.name != "gateway-01" || req.resourceGroupID != "rg-default" {
			t.Errorf("request query = %+v, want gatewayId=gw-01 name=gateway-01 resourceGroupId=rg-default", req)
		}
		if req.pageNumber != "1" || req.pageSize != "50" {
			t.Errorf("request pageNumber = %q pageSize = %q, want 1 and 50", req.pageNumber, req.pageSize)
		}
		if ids := gatewaysUnitIDs(d); len(ids) != 0 {
			t.Errorf("ids = %v, want empty", ids)
		}
		if got := len(gatewaysUnitList(d, "names")); got != 0 {
			t.Errorf("names count = %d, want 0", got)
		}
		if got := len(gatewaysUnitList(d, "gateways")); got != 0 {
			t.Errorf("gateways count = %d, want 0", got)
		}
	})
}

func TestUnitApigGatewaysReadStuckPaginationErrors(t *testing.T) {
	t.Run("empty page while totalSize has remaining items", func(t *testing.T) {
		respond := func(page int) (int, string) {
			if page == 1 {
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 10), `,"totalSize":25,"pageSize":10`)
			}
			return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":25,"pageSize":10`)
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err == nil {
			t.Fatal("Read() error = nil, want pagination not advancing error")
		}
		if !strings.Contains(err.Error(), "page 2 returned no items") {
			t.Errorf("Read() error = %v, want page 2 empty-page message", err)
		}
		if len(requests) != 2 {
			t.Errorf("ListGateways requests = %d, want 2", len(requests))
		}
		if ids := gatewaysUnitIDs(d); len(ids) != 0 {
			t.Errorf("ids = %v, want none published when Read fails", ids)
		}
	})

	t.Run("first page empty while totalSize reports items", func(t *testing.T) {
		respond := func(page int) (int, string) {
			return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":25,"pageSize":10`)
		}
		_, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err == nil {
			t.Fatal("Read() error = nil, want pagination not advancing error")
		}
		if len(requests) != 1 {
			t.Errorf("ListGateways requests = %d, want 1", len(requests))
		}
	})

	t.Run("items missing while totalSize reports items", func(t *testing.T) {
		respond := func(page int) (int, string) {
			return http.StatusOK, `{"code":"Ok","message":"success","requestId":"r","data":{"totalSize":25,"pageSize":10}}`
		}
		_, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err == nil {
			t.Fatal("Read() error = nil, want pagination not advancing error")
		}
		if len(requests) != 1 {
			t.Errorf("ListGateways requests = %d, want 1", len(requests))
		}
	})
}

func TestUnitApigGatewaysReadScanLimitErrors(t *testing.T) {
	respond := func(page int) (int, string) {
		return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems((page-1)*50+1, 50), "")
	}

	d, requests, err := runGatewaysUnitRead(t, nil, respond)
	if err == nil {
		t.Fatal("Read() error = nil, want scan limit error")
	}
	if !strings.Contains(err.Error(), "scan limit") {
		t.Errorf("Read() error = %v, want scan limit message", err)
	}
	if len(requests) != gatewaysUnitScanLimitPages+2 {
		t.Errorf("ListGateways requests = %d, want %d", len(requests), gatewaysUnitScanLimitPages+2)
	}
	if ids := gatewaysUnitIDs(d); len(ids) != 0 {
		t.Errorf("ids = %v, want none published when Read fails", ids)
	}
	if got := len(gatewaysUnitList(d, "names")); got != 0 {
		t.Errorf("names count = %d, want 0", got)
	}
	if got := len(gatewaysUnitList(d, "gateways")); got != 0 {
		t.Errorf("gateways count = %d, want 0", got)
	}
	if d.Id() != "" {
		t.Errorf("resource ID = %q, want empty when Read fails", d.Id())
	}
}

func TestUnitApigGatewaysReadLargeListingsBeyondScanBudget(t *testing.T) {
	t.Run("one hundred full pages plus a partial page complete when totalSize requires it", func(t *testing.T) {
		respond := func(page int) (int, string) {
			switch {
			case page <= 100:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems((page-1)*50+1, 50), `,"totalSize":5001,"pageSize":50`)
			case page == 101:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(5001, 1), `,"totalSize":5001,"pageSize":50`)
			default:
				return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":5001,"pageSize":50`)
			}
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 101 {
			t.Fatalf("ListGateways requests = %d, want 101", len(requests))
		}
		ids := gatewaysUnitIDs(d)
		if len(ids) != 5001 {
			t.Fatalf("ids count = %d, want 5001", len(ids))
		}
		if ids[0] != "gw-01" || ids[5000] != "gw-5001" {
			t.Errorf("ids = [%s ... %s], want [gw-01 ... gw-5001]", ids[0], ids[5000])
		}
		if got := len(gatewaysUnitList(d, "gateways")); got != 5001 {
			t.Errorf("gateways count = %d, want 5001", got)
		}
	})

	t.Run("totalSize equal to one hundred full pages completes on the hundredth page", func(t *testing.T) {
		respond := func(page int) (int, string) {
			if page <= 100 {
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems((page-1)*50+1, 50), `,"totalSize":5000,"pageSize":50`)
			}
			return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":5000,"pageSize":50`)
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 100 {
			t.Fatalf("ListGateways requests = %d, want 100", len(requests))
		}
		if got := len(gatewaysUnitIDs(d)); got != 5000 {
			t.Fatalf("ids count = %d, want 5000", got)
		}
	})

	t.Run("totalSize driven walks scale past one hundred pages", func(t *testing.T) {
		respond := func(page int) (int, string) {
			if page <= 120 {
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems((page-1)*50+1, 50), `,"totalSize":6000,"pageSize":50`)
			}
			return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":6000,"pageSize":50`)
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 120 {
			t.Fatalf("ListGateways requests = %d, want 120", len(requests))
		}
		if got := len(gatewaysUnitIDs(d)); got != 6000 {
			t.Fatalf("ids count = %d, want 6000", got)
		}
	})

	t.Run("no-signal listings get one proof page beyond one hundred full pages", func(t *testing.T) {
		respond := func(page int) (int, string) {
			if page <= 100 {
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems((page-1)*50+1, 50), "")
			}
			return http.StatusOK, gatewaysUnitBody(nil, "")
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 101 {
			t.Fatalf("ListGateways requests = %d, want 101", len(requests))
		}
		if got := len(gatewaysUnitIDs(d)); got != 5000 {
			t.Fatalf("ids count = %d, want 5000", got)
		}
	})

	t.Run("no-signal listings with a partial proof page beyond the budget complete", func(t *testing.T) {
		respond := func(page int) (int, string) {
			switch {
			case page <= 101:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems((page-1)*50+1, 50), "")
			case page == 102:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(5051, 1), "")
			default:
				return http.StatusOK, gatewaysUnitBody(nil, "")
			}
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 102 {
			t.Fatalf("ListGateways requests = %d, want 102", len(requests))
		}
		ids := gatewaysUnitIDs(d)
		if len(ids) != 5051 {
			t.Fatalf("ids count = %d, want 5051", len(ids))
		}
		if ids[0] != "gw-01" || ids[5050] != "gw-5051" {
			t.Errorf("ids = [%s ... %s], want [gw-01 ... gw-5051]", ids[0], ids[5050])
		}
		if d.Id() == "" {
			t.Error("resource ID is empty, want the listing hash for a completed read")
		}
	})

	t.Run("no-signal listings with an empty proof page beyond the budget complete", func(t *testing.T) {
		respond := func(page int) (int, string) {
			if page <= 101 {
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems((page-1)*50+1, 50), "")
			}
			return http.StatusOK, gatewaysUnitBody(nil, "")
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 102 {
			t.Fatalf("ListGateways requests = %d, want 102", len(requests))
		}
		if got := len(gatewaysUnitIDs(d)); got != 5050 {
			t.Fatalf("ids count = %d, want 5050", got)
		}
	})

	t.Run("echoed page size listings with a partial proof page beyond the budget complete", func(t *testing.T) {
		respond := func(page int) (int, string) {
			switch {
			case page <= 101:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems((page-1)*50+1, 50), `,"pageSize":50`)
			case page == 102:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(5051, 1), `,"pageSize":50`)
			default:
				return http.StatusOK, gatewaysUnitBody(nil, `,"pageSize":50`)
			}
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 102 {
			t.Fatalf("ListGateways requests = %d, want 102", len(requests))
		}
		if got := len(gatewaysUnitIDs(d)); got != 5051 {
			t.Fatalf("ids count = %d, want 5051", got)
		}
	})

	t.Run("totalSize first echoed beyond the base budget scales the walk to completion", func(t *testing.T) {
		respond := func(page int) (int, string) {
			switch {
			case page == 102:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems((page-1)*50+1, 50), `,"totalSize":6000,"pageSize":50`)
			case page <= 120:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems((page-1)*50+1, 50), "")
			default:
				return http.StatusOK, gatewaysUnitBody(nil, "")
			}
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 120 {
			t.Fatalf("ListGateways requests = %d, want 120", len(requests))
		}
		if got := len(gatewaysUnitIDs(d)); got != 6000 {
			t.Fatalf("ids count = %d, want 6000", got)
		}
	})
}

func TestUnitApigGatewaysReadNoSignalFallback(t *testing.T) {
	t.Run("single short page", func(t *testing.T) {
		respond := func(int) (int, string) {
			return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 3), "")
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 1 {
			t.Errorf("ListGateways requests = %d, want 1", len(requests))
		}
		if got := len(gatewaysUnitIDs(d)); got != 3 {
			t.Fatalf("ids count = %d, want 3", got)
		}
	})

	t.Run("full page then short page", func(t *testing.T) {
		respond := func(page int) (int, string) {
			if page == 1 {
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 50), "")
			}
			return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(51, 5), "")
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 2 {
			t.Errorf("ListGateways requests = %d, want 2", len(requests))
		}
		if got := len(gatewaysUnitIDs(d)); got != 55 {
			t.Fatalf("ids count = %d, want 55", got)
		}
	})

	t.Run("empty account", func(t *testing.T) {
		respond := func(int) (int, string) {
			return http.StatusOK, gatewaysUnitBody(nil, "")
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 1 {
			t.Errorf("ListGateways requests = %d, want 1", len(requests))
		}
		if ids := gatewaysUnitIDs(d); len(ids) != 0 {
			t.Fatalf("ids = %v, want empty", ids)
		}
	})
}

func TestUnitApigGatewaysReadSignalShapes(t *testing.T) {
	t.Run("string numeric signals are honored", func(t *testing.T) {
		respond := func(page int) (int, string) {
			switch page {
			case 1:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 10), `,"totalSize":"25","pageSize":"10"`)
			case 2:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(11, 10), `,"totalSize":"25","pageSize":"10"`)
			case 3:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(21, 5), `,"totalSize":"25","pageSize":"10"`)
			default:
				return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":"25","pageSize":"10"`)
			}
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 3 {
			t.Fatalf("ListGateways requests = %d, want 3", len(requests))
		}
		if got := len(gatewaysUnitIDs(d)); got != 25 {
			t.Fatalf("ids count = %d, want 25", got)
		}
	})

	t.Run("later pages without signals keep the echoed total", func(t *testing.T) {
		respond := func(page int) (int, string) {
			switch page {
			case 1:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 10), `,"totalSize":25,"pageSize":10`)
			case 2:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(11, 10), "")
			case 3:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(21, 5), "")
			default:
				return http.StatusOK, gatewaysUnitBody(nil, "")
			}
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 3 {
			t.Fatalf("ListGateways requests = %d, want 3", len(requests))
		}
		if got := len(gatewaysUnitIDs(d)); got != 25 {
			t.Fatalf("ids count = %d, want 25", got)
		}
	})

	t.Run("later page without signals cannot stop a known incomplete walk", func(t *testing.T) {
		respond := func(page int) (int, string) {
			if page == 1 {
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 10), `,"totalSize":25,"pageSize":10`)
			}
			return http.StatusOK, gatewaysUnitBody(nil, "")
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err == nil {
			t.Fatal("Read() error = nil, want error for a page that stops advancing while totalSize has remaining items")
		}
		if len(requests) != 2 {
			t.Errorf("ListGateways requests = %d, want 2", len(requests))
		}
		if !strings.Contains(err.Error(), "page 2 returned no items") {
			t.Errorf("Read() error = %v, want page 2 empty-page message", err)
		}
		if ids := gatewaysUnitIDs(d); len(ids) != 0 {
			t.Errorf("ids = %v, want none published when Read fails", ids)
		}
		if got := len(gatewaysUnitList(d, "names")); got != 0 {
			t.Errorf("names count = %d, want 0", got)
		}
		if got := len(gatewaysUnitList(d, "gateways")); got != 0 {
			t.Errorf("gateways count = %d, want 0", got)
		}
		if d.Id() != "" {
			t.Errorf("resource ID = %q, want empty when Read fails", d.Id())
		}
	})

	t.Run("later short pages without signals keep the echoed page size", func(t *testing.T) {
		respond := func(page int) (int, string) {
			switch page {
			case 1:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 10), `,"pageSize":10`)
			case 2:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(11, 10), "")
			case 3:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(21, 4), "")
			default:
				return http.StatusOK, gatewaysUnitBody(nil, "")
			}
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 3 {
			t.Fatalf("ListGateways requests = %d, want 3", len(requests))
		}
		if got := len(gatewaysUnitIDs(d)); got != 24 {
			t.Fatalf("ids count = %d, want 24", got)
		}
	})

	t.Run("negative signals fall back to a requested-size short page", func(t *testing.T) {
		respond := func(int) (int, string) {
			return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 3), `,"totalSize":-1,"pageSize":-1`)
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 1 {
			t.Errorf("ListGateways requests = %d, want 1", len(requests))
		}
		if got := len(gatewaysUnitIDs(d)); got != 3 {
			t.Fatalf("ids count = %d, want 3", got)
		}
	})

	t.Run("null and empty signals fall back to a requested-size short page", func(t *testing.T) {
		respond := func(int) (int, string) {
			return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 3), `,"totalSize":null,"pageSize":""`)
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 1 {
			t.Errorf("ListGateways requests = %d, want 1", len(requests))
		}
		if got := len(gatewaysUnitIDs(d)); got != 3 {
			t.Fatalf("ids count = %d, want 3", got)
		}
	})

	t.Run("malformed signals fall back to the requested page size", func(t *testing.T) {
		respond := func(page int) (int, string) {
			if page == 1 {
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 50), `,"totalSize":"twenty","pageSize":true`)
			}
			return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(51, 5), `,"totalSize":"twenty","pageSize":true`)
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 2 {
			t.Errorf("ListGateways requests = %d, want 2", len(requests))
		}
		if got := len(gatewaysUnitIDs(d)); got != 55 {
			t.Fatalf("ids count = %d, want 55", got)
		}
	})

	t.Run("missing data object is an empty listing", func(t *testing.T) {
		respond := func(int) (int, string) {
			return http.StatusOK, `{"code":"Ok","message":"success","requestId":"r"}`
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 1 {
			t.Errorf("ListGateways requests = %d, want 1", len(requests))
		}
		if ids := gatewaysUnitIDs(d); len(ids) != 0 {
			t.Fatalf("ids = %v, want empty", ids)
		}
	})
}

func TestUnitApigGatewaysReadCrossPageSignalConsistency(t *testing.T) {
	t.Run("smaller totalSize below delivered items keeps walking to the largest known total", func(t *testing.T) {
		respond := func(page int) (int, string) {
			switch page {
			case 1:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 10), `,"totalSize":25,"pageSize":10`)
			case 2:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(11, 10), `,"totalSize":15,"pageSize":10`)
			case 3:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(21, 5), `,"totalSize":15,"pageSize":10`)
			default:
				return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":15,"pageSize":10`)
			}
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 3 {
			t.Fatalf("ListGateways requests = %d, want 3", len(requests))
		}
		wantIDs := make([]string, 0, 25)
		for i := 1; i <= 25; i++ {
			wantIDs = append(wantIDs, fmt.Sprintf("gw-%02d", i))
		}
		if ids := gatewaysUnitIDs(d); !reflect.DeepEqual(ids, wantIDs) {
			t.Fatalf("ids = %v, want %v", ids, wantIDs)
		}
		if got := len(gatewaysUnitList(d, "names")); got != 25 {
			t.Errorf("names count = %d, want 25", got)
		}
		if got := len(gatewaysUnitList(d, "gateways")); got != 25 {
			t.Errorf("gateways count = %d, want 25", got)
		}
	})

	t.Run("smaller totalSize below delivered items converges when pages stop adding gateways", func(t *testing.T) {
		respond := func(page int) (int, string) {
			switch page {
			case 1:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 10), `,"totalSize":25,"pageSize":10`)
			case 2:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(11, 10), `,"totalSize":12,"pageSize":10`)
			default:
				return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":12,"pageSize":10`)
			}
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 3 {
			t.Fatalf("ListGateways requests = %d, want 3", len(requests))
		}
		wantIDs := make([]string, 0, 20)
		for i := 1; i <= 20; i++ {
			wantIDs = append(wantIDs, fmt.Sprintf("gw-%02d", i))
		}
		if ids := gatewaysUnitIDs(d); !reflect.DeepEqual(ids, wantIDs) {
			t.Fatalf("ids = %v, want %v", ids, wantIDs)
		}
		if got := len(gatewaysUnitList(d, "names")); got != 20 {
			t.Errorf("names count = %d, want 20", got)
		}
		if got := len(gatewaysUnitList(d, "gateways")); got != 20 {
			t.Errorf("gateways count = %d, want 20", got)
		}
		if d.Id() == "" {
			t.Error("resource ID = empty, want set for a successful read")
		}
	})

	t.Run("collection shrinking to zero converges with delivered items", func(t *testing.T) {
		respond := func(page int) (int, string) {
			switch page {
			case 1:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 50), `,"totalSize":120,"pageSize":50`)
			case 2:
				return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":0,"pageSize":50`)
			default:
				return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":0,"pageSize":50`)
			}
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 2 {
			t.Fatalf("ListGateways requests = %d, want 2", len(requests))
		}
		wantIDs := make([]string, 0, 50)
		for i := 1; i <= 50; i++ {
			wantIDs = append(wantIDs, fmt.Sprintf("gw-%02d", i))
		}
		if ids := gatewaysUnitIDs(d); !reflect.DeepEqual(ids, wantIDs) {
			t.Fatalf("ids = %v, want %v", ids, wantIDs)
		}
		if got := len(gatewaysUnitList(d, "gateways")); got != 50 {
			t.Errorf("gateways count = %d, want 50", got)
		}
	})

	t.Run("overlapping page during shrink publishes unique gateways", func(t *testing.T) {
		respond := func(page int) (int, string) {
			switch page {
			case 1:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 10), `,"totalSize":25,"pageSize":10`)
			case 2:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(6, 10), `,"totalSize":12,"pageSize":10`)
			default:
				return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":12,"pageSize":10`)
			}
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 3 {
			t.Fatalf("ListGateways requests = %d, want 3", len(requests))
		}
		wantIDs := make([]string, 0, 15)
		for i := 1; i <= 15; i++ {
			wantIDs = append(wantIDs, fmt.Sprintf("gw-%02d", i))
		}
		if ids := gatewaysUnitIDs(d); !reflect.DeepEqual(ids, wantIDs) {
			t.Fatalf("ids = %v, want %v", ids, wantIDs)
		}
	})

	t.Run("empty page after shrink below delivered count converges", func(t *testing.T) {
		respond := func(page int) (int, string) {
			switch page {
			case 1:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 50), `,"totalSize":120,"pageSize":50`)
			case 2:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(51, 50), `,"totalSize":120,"pageSize":50`)
			case 3:
				return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":90,"pageSize":50`)
			default:
				return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":90,"pageSize":50`)
			}
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 3 {
			t.Fatalf("ListGateways requests = %d, want 3", len(requests))
		}
		if got := len(gatewaysUnitIDs(d)); got != 100 {
			t.Fatalf("ids count = %d, want 100", got)
		}
	})

	t.Run("shrinking totalSize matching delivered items terminates cleanly", func(t *testing.T) {
		respond := func(page int) (int, string) {
			switch page {
			case 1:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 50), `,"totalSize":120,"pageSize":50`)
			case 2:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(51, 50), `,"totalSize":120,"pageSize":50`)
			case 3:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(101, 10), `,"totalSize":110,"pageSize":50`)
			default:
				return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":110,"pageSize":50`)
			}
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 3 {
			t.Fatalf("ListGateways requests = %d, want 3", len(requests))
		}
		if got := len(gatewaysUnitIDs(d)); got != 110 {
			t.Fatalf("ids count = %d, want 110", got)
		}
		if ids := gatewaysUnitIDs(d); ids[0] != "gw-01" || ids[109] != "gw-110" {
			t.Errorf("ids = [%s ... %s], want [gw-01 ... gw-110]", ids[0], ids[109])
		}
		if got := len(gatewaysUnitList(d, "names")); got != 110 {
			t.Errorf("names count = %d, want 110", got)
		}
		if got := len(gatewaysUnitList(d, "gateways")); got != 110 {
			t.Errorf("gateways count = %d, want 110", got)
		}
	})

	t.Run("shrinking totalSize above delivered items walks to the new total", func(t *testing.T) {
		respond := func(page int) (int, string) {
			switch page {
			case 1:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 10), `,"totalSize":25,"pageSize":10`)
			case 2:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(11, 5), `,"totalSize":20,"pageSize":10`)
			case 3:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(16, 5), `,"totalSize":20,"pageSize":10`)
			default:
				return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":20,"pageSize":10`)
			}
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 3 {
			t.Fatalf("ListGateways requests = %d, want 3", len(requests))
		}
		wantIDs := make([]string, 0, 20)
		for i := 1; i <= 20; i++ {
			wantIDs = append(wantIDs, fmt.Sprintf("gw-%02d", i))
		}
		if ids := gatewaysUnitIDs(d); !reflect.DeepEqual(ids, wantIDs) {
			t.Fatalf("ids = %v, want %v", ids, wantIDs)
		}
	})

	t.Run("later larger echoed pageSize cannot end the walk early", func(t *testing.T) {
		respond := func(page int) (int, string) {
			switch page {
			case 1:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 10), `,"pageSize":10`)
			case 2:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(11, 10), `,"pageSize":50`)
			case 3:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(21, 5), `,"pageSize":50`)
			default:
				return http.StatusOK, gatewaysUnitBody(nil, `,"pageSize":50`)
			}
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 3 {
			t.Fatalf("ListGateways requests = %d, want 3", len(requests))
		}
		if got := len(gatewaysUnitIDs(d)); got != 25 {
			t.Fatalf("ids count = %d, want 25", got)
		}
	})
}

func TestUnitApigGatewaysReadNonAdvancingPages(t *testing.T) {
	t.Run("repeated non-empty pages fail without publishing", func(t *testing.T) {
		respond := func(page int) (int, string) {
			return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 10), `,"totalSize":25,"pageSize":10`)
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err == nil {
			t.Fatal("Read() error = nil, want non-advancing pagination error")
		}
		if len(requests) != 2 {
			t.Errorf("ListGateways requests = %d, want 2", len(requests))
		}
		if !strings.Contains(err.Error(), "pagination is not advancing") {
			t.Errorf("Read() error = %v, want non-advancing pagination message", err)
		}
		if ids := gatewaysUnitIDs(d); len(ids) != 0 {
			t.Errorf("ids = %v, want none published when Read fails", ids)
		}
		if got := len(gatewaysUnitList(d, "names")); got != 0 {
			t.Errorf("names count = %d, want 0", got)
		}
		if got := len(gatewaysUnitList(d, "gateways")); got != 0 {
			t.Errorf("gateways count = %d, want 0", got)
		}
		if d.Id() != "" {
			t.Errorf("resource ID = %q, want empty when Read fails", d.Id())
		}
	})

	t.Run("repeated full pages without signals fail as non-advancing", func(t *testing.T) {
		respond := func(page int) (int, string) {
			return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 50), "")
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err == nil {
			t.Fatal("Read() error = nil, want non-advancing pagination error")
		}
		if len(requests) != 2 {
			t.Errorf("ListGateways requests = %d, want 2", len(requests))
		}
		if !strings.Contains(err.Error(), "pagination is not advancing") {
			t.Errorf("Read() error = %v, want non-advancing pagination message", err)
		}
		if ids := gatewaysUnitIDs(d); len(ids) != 0 {
			t.Errorf("ids = %v, want none published when Read fails", ids)
		}
	})

	t.Run("overlapping pages are deduplicated and complete at the echoed total", func(t *testing.T) {
		respond := func(page int) (int, string) {
			switch page {
			case 1:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 10), `,"totalSize":20,"pageSize":10`)
			case 2:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(6, 10), `,"totalSize":20,"pageSize":10`)
			case 3:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(16, 5), `,"totalSize":20,"pageSize":10`)
			default:
				return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":20,"pageSize":10`)
			}
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err != nil {
			t.Fatalf("Read() error = %v, want nil", err)
		}
		if len(requests) != 3 {
			t.Fatalf("ListGateways requests = %d, want 3", len(requests))
		}
		wantIDs := make([]string, 0, 20)
		for i := 1; i <= 20; i++ {
			wantIDs = append(wantIDs, fmt.Sprintf("gw-%02d", i))
		}
		if ids := gatewaysUnitIDs(d); !reflect.DeepEqual(ids, wantIDs) {
			t.Fatalf("ids = %v, want %v", ids, wantIDs)
		}
		if got := len(gatewaysUnitList(d, "names")); got != 20 {
			t.Errorf("names count = %d, want 20", got)
		}
		if got := len(gatewaysUnitList(d, "gateways")); got != 20 {
			t.Errorf("gateways count = %d, want 20", got)
		}
	})
}

func TestUnitApigGatewaysReadEntriesWithoutGatewayID(t *testing.T) {
	assertNothingPublished := func(t *testing.T, d *schema.ResourceData) {
		t.Helper()
		if ids := gatewaysUnitIDs(d); len(ids) != 0 {
			t.Errorf("ids = %v, want none published when Read fails", ids)
		}
		if got := len(gatewaysUnitList(d, "names")); got != 0 {
			t.Errorf("names count = %d, want 0", got)
		}
		if got := len(gatewaysUnitList(d, "gateways")); got != 0 {
			t.Errorf("gateways count = %d, want 0", got)
		}
		if d.Id() != "" {
			t.Errorf("resource ID = %q, want empty when Read fails", d.Id())
		}
	}

	t.Run("entry missing gatewayId on the first page fails without publishing", func(t *testing.T) {
		items := gatewaysUnitItems(1, 10)
		delete(items[3], "gatewayId")
		respond := func(page int) (int, string) {
			if page == 1 {
				return http.StatusOK, gatewaysUnitBody(items, `,"totalSize":10,"pageSize":10`)
			}
			return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":10,"pageSize":10`)
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err == nil {
			t.Fatal("Read() error = nil, want missing gatewayId error")
		}
		if !strings.Contains(err.Error(), "without a gatewayId") {
			t.Errorf("Read() error = %v, want missing gatewayId message", err)
		}
		if len(requests) != 1 {
			t.Errorf("ListGateways requests = %d, want 1", len(requests))
		}
		assertNothingPublished(t, d)
	})

	t.Run("entry with empty gatewayId fails without publishing", func(t *testing.T) {
		items := gatewaysUnitItems(1, 5)
		items[0]["gatewayId"] = ""
		respond := func(page int) (int, string) {
			if page == 1 {
				return http.StatusOK, gatewaysUnitBody(items, `,"totalSize":5,"pageSize":5`)
			}
			return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":5,"pageSize":5`)
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err == nil {
			t.Fatal("Read() error = nil, want missing gatewayId error")
		}
		if !strings.Contains(err.Error(), "without a gatewayId") {
			t.Errorf("Read() error = %v, want missing gatewayId message", err)
		}
		if len(requests) != 1 {
			t.Errorf("ListGateways requests = %d, want 1", len(requests))
		}
		assertNothingPublished(t, d)
	})

	t.Run("entry missing gatewayId on a later page fails without publishing", func(t *testing.T) {
		page2 := gatewaysUnitItems(11, 10)
		delete(page2[2], "gatewayId")
		respond := func(page int) (int, string) {
			switch page {
			case 1:
				return http.StatusOK, gatewaysUnitBody(gatewaysUnitItems(1, 10), `,"totalSize":25,"pageSize":10`)
			case 2:
				return http.StatusOK, gatewaysUnitBody(page2, `,"totalSize":25,"pageSize":10`)
			default:
				return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":25,"pageSize":10`)
			}
		}
		d, requests, err := runGatewaysUnitRead(t, nil, respond)
		if err == nil {
			t.Fatal("Read() error = nil, want missing gatewayId error")
		}
		if !strings.Contains(err.Error(), "page 2") || !strings.Contains(err.Error(), "without a gatewayId") {
			t.Errorf("Read() error = %v, want page 2 missing gatewayId message", err)
		}
		if len(requests) != 2 {
			t.Errorf("ListGateways requests = %d, want 2", len(requests))
		}
		assertNothingPublished(t, d)
	})

	t.Run("entry missing gatewayId fails before detail lookup", func(t *testing.T) {
		items := gatewaysUnitItems(1, 5)
		delete(items[2], "gatewayId")
		respond := func(page int) (int, string) {
			if page == 1 {
				return http.StatusOK, gatewaysUnitBody(items, `,"totalSize":5,"pageSize":5`)
			}
			return http.StatusOK, gatewaysUnitBody(nil, `,"totalSize":5,"pageSize":5`)
		}
		d, requests, err := runGatewaysUnitRead(t, map[string]interface{}{"enable_details": true}, respond)
		if err == nil {
			t.Fatal("Read() error = nil, want missing gatewayId error")
		}
		if !strings.Contains(err.Error(), "without a gatewayId") {
			t.Errorf("Read() error = %v, want missing gatewayId message instead of a detail lookup failure", err)
		}
		if len(requests) != 1 {
			t.Errorf("ListGateways requests = %d, want 1", len(requests))
		}
		assertNothingPublished(t, d)
	})
}
