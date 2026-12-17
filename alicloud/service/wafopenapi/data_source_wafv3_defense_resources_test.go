package wafopenapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/wafopenapi"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// TestUnitWafv3DefenseResourcesQuery pins the request shape: the explicit order
// and the filters are sent as the JSON Query parameter, and every page asks for
// the documented page size.
func TestUnitWafv3DefenseResourcesQuery(t *testing.T) {
	cases := []struct {
		name      string
		query     wafopenapi.Wafv3DefenseResourceQuery
		wantQuery string
	}{
		{
			name:      "both filters",
			query:     wafopenapi.Wafv3DefenseResourceQuery{Product: "alb", ResourceLike: "example.aliyun"},
			wantQuery: `{"desc":false,"orderBy":"resource","product":"alb","resourceLike":"example.aliyun"}`,
		},
		{
			name:      "product only",
			query:     wafopenapi.Wafv3DefenseResourceQuery{Product: "alb"},
			wantQuery: `{"desc":false,"orderBy":"resource","product":"alb"}`,
		},
		{
			name:      "resource like only",
			query:     wafopenapi.Wafv3DefenseResourceQuery{ResourceLike: "example.aliyun"},
			wantQuery: `{"desc":false,"orderBy":"resource","resourceLike":"example.aliyun"}`,
		},
		{
			name:      "no filters",
			query:     wafopenapi.Wafv3DefenseResourceQuery{},
			wantQuery: `{"desc":false,"orderBy":"resource"}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			forms := make(chan map[string]string, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				form := make(map[string]string, len(r.PostForm)+len(r.URL.Query()))
				for k := range r.PostForm {
					form[k] = r.PostForm.Get(k)
				}
				for k := range r.URL.Query() {
					if _, ok := form[k]; !ok {
						form[k] = r.URL.Query().Get(k)
					}
				}
				forms <- form
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"TotalCount":0,"Resources":[]}`))
			}))
			defer server.Close()

			client := newWafv3WireClient(t, strings.TrimPrefix(server.URL, "http://"))
			if _, err := wafopenapi.NewWafOpenapiService(client).DescribeWafv3DefenseResources(context.Background(), "waf-test", tc.query); err != nil {
				t.Fatalf("DescribeWafv3DefenseResources failed: %v", err)
			}
			form := <-forms
			if form["Action"] != "DescribeDefenseResources" {
				t.Fatalf("sent action %q, want DescribeDefenseResources", form["Action"])
			}
			if form["Query"] != tc.wantQuery {
				t.Fatalf("sent Query %q, want %q", form["Query"], tc.wantQuery)
			}
			if form["PageSize"] != "100" {
				t.Fatalf("sent PageSize %q, want 100", form["PageSize"])
			}
		})
	}
}

// TestUnitWafv3DefenseResourcesDuplicatePages pins the completeness guard: a
// repeated object on overlapping pages must not satisfy TotalCount while a
// real object is still missing, otherwise a caller would read a live object as
// absent. The second page repeats the first object and reaches TotalCount by
// raw row count, so an implementation that counts rows instead of distinct
// objects would incorrectly stop there.
func TestUnitWafv3DefenseResourcesDuplicatePages(t *testing.T) {
	object := func(name string) interface{} {
		return map[string]interface{}{"Resource": name, "InstanceId": "waf-test"}
	}
	pages := map[int]map[string]interface{}{
		1: {"TotalCount": 2, "Resources": []interface{}{object("first")}},
		2: {"TotalCount": 2, "Resources": []interface{}{object("first")}},
		3: {"TotalCount": 2, "Resources": []interface{}{}},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		pageNumber, _ := strconv.Atoi(r.PostForm.Get("PageNumber"))
		body, ok := pages[pageNumber]
		if !ok {
			body = map[string]interface{}{"TotalCount": 0, "Resources": []interface{}{}}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	}))
	defer server.Close()

	client := newWafv3WireClient(t, strings.TrimPrefix(server.URL, "http://"))
	_, err := wafopenapi.NewWafOpenapiService(client).DescribeWafv3DefenseResources(context.Background(), "waf-test", wafopenapi.Wafv3DefenseResourceQuery{})
	if err == nil || !strings.Contains(err.Error(), "incomplete WAF 3.0 protection object listing") {
		t.Fatalf("expected an incomplete listing error, got %v", err)
	}
}

func TestUnitWafv3DefenseResourcesRejectsShrinkingTotalCount(t *testing.T) {
	object := func(number int) interface{} {
		return map[string]interface{}{"Resource": fmt.Sprintf("resource-%03d", number), "InstanceId": "waf-test"}
	}
	firstPage := make([]interface{}, 0, 100)
	for number := 1; number <= 100; number++ {
		firstPage = append(firstPage, object(number))
	}
	secondPage := make([]interface{}, 0, 50)
	for number := 151; number <= 200; number++ {
		secondPage = append(secondPage, object(number))
	}
	pages := map[int]map[string]interface{}{
		1: {"TotalCount": 200, "Resources": firstPage},
		2: {"TotalCount": 150, "Resources": secondPage},
		3: {"TotalCount": 150, "Resources": []interface{}{}},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		pageNumber, _ := strconv.Atoi(r.PostForm.Get("PageNumber"))
		body, ok := pages[pageNumber]
		if !ok {
			body = map[string]interface{}{"TotalCount": 150, "Resources": []interface{}{}}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	}))
	defer server.Close()

	client := newWafv3WireClient(t, strings.TrimPrefix(server.URL, "http://"))
	_, err := wafopenapi.NewWafOpenapiService(client).DescribeWafv3DefenseResources(context.Background(), "waf-test", wafopenapi.Wafv3DefenseResourceQuery{})
	if err == nil || !strings.Contains(err.Error(), "incomplete WAF 3.0 protection object listing") {
		t.Fatalf("expected an incomplete listing error, got %v", err)
	}
}

func TestUnitWafv3DefenseResourcesRejectsRecoveringTotalCount(t *testing.T) {
	object := func(name string) interface{} {
		return map[string]interface{}{"Resource": name, "InstanceId": "waf-test"}
	}
	firstPage := make([]interface{}, 0, 100)
	for number := 1; number <= 100; number++ {
		firstPage = append(firstPage, object(fmt.Sprintf("a-%03d", number)))
	}
	secondPage := make([]interface{}, 0, 100)
	for number := 151; number <= 250; number++ {
		secondPage = append(secondPage, object(fmt.Sprintf("a-%03d", number)))
	}
	thirdPage := make([]interface{}, 0, 100)
	for number := 251; number <= 300; number++ {
		thirdPage = append(thirdPage, object(fmt.Sprintf("a-%03d", number)))
	}
	for number := 1; number <= 50; number++ {
		thirdPage = append(thirdPage, object(fmt.Sprintf("b-%03d", number)))
	}
	pages := map[int]map[string]interface{}{
		1: {"TotalCount": 300, "Resources": firstPage},
		2: {"TotalCount": 250, "Resources": secondPage},
		3: {"TotalCount": 300, "Resources": thirdPage},
	}
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		_ = r.ParseForm()
		pageNumber, _ := strconv.Atoi(r.PostForm.Get("PageNumber"))
		body, ok := pages[pageNumber]
		if !ok {
			body = map[string]interface{}{"TotalCount": 300, "Resources": []interface{}{}}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	}))
	defer server.Close()

	client := newWafv3WireClient(t, strings.TrimPrefix(server.URL, "http://"))
	_, err := wafopenapi.NewWafOpenapiService(client).DescribeWafv3DefenseResources(context.Background(), "waf-test", wafopenapi.Wafv3DefenseResourceQuery{})
	if err == nil || !strings.Contains(err.Error(), "incomplete WAF 3.0 protection object listing") {
		t.Fatalf("expected an incomplete listing error, got %v", err)
	}
	if requests != 2 {
		t.Fatalf("got %d requests, want failure on the shrinking second page", requests)
	}
}

func TestUnitWafv3DefenseResourcesRejectsInvalidTotalCount(t *testing.T) {
	cases := []struct {
		name       string
		totalCount interface{}
	}{
		{name: "unparseable", totalCount: "many"},
		{name: "scientific notation", totalCount: 1e6},
		{name: "negative", totalCount: -1},
		{name: "unsupported", totalCount: []interface{}{1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"TotalCount": tc.totalCount,
					"Resources": []interface{}{
						map[string]interface{}{"Resource": "first", "InstanceId": "waf-test"},
					},
				})
			}))
			defer server.Close()

			client := newWafv3WireClient(t, strings.TrimPrefix(server.URL, "http://"))
			_, err := wafopenapi.NewWafOpenapiService(client).DescribeWafv3DefenseResources(context.Background(), "waf-test", wafopenapi.Wafv3DefenseResourceQuery{})
			if err == nil || !strings.Contains(err.Error(), "invalid TotalCount") {
				t.Fatalf("expected an invalid TotalCount error, got %v", err)
			}
		})
	}
}

func TestUnitWafv3DefenseResourcesZeroTotalCount(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"TotalCount":0,"Resources":[]}`))
	}))
	defer server.Close()

	client := newWafv3WireClient(t, strings.TrimPrefix(server.URL, "http://"))
	objects, err := wafopenapi.NewWafOpenapiService(client).DescribeWafv3DefenseResources(context.Background(), "waf-test", wafopenapi.Wafv3DefenseResourceQuery{})
	if err != nil {
		t.Fatalf("DescribeWafv3DefenseResources failed: %v", err)
	}
	if len(objects) != 0 {
		t.Fatalf("got %d objects, want 0", len(objects))
	}
}

func TestUnitWafv3DefenseResourcesDuplicateUnnamedObjects(t *testing.T) {
	unnamed := func() interface{} {
		return map[string]interface{}{"Resource": "", "InstanceId": "waf-test"}
	}
	pages := map[int]map[string]interface{}{
		1: {"TotalCount": 3, "Resources": []interface{}{
			map[string]interface{}{"Resource": "first", "InstanceId": "waf-test"},
			unnamed(),
			unnamed(),
		}},
		2: {"TotalCount": 3, "Resources": []interface{}{}},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		pageNumber, _ := strconv.Atoi(r.PostForm.Get("PageNumber"))
		body, ok := pages[pageNumber]
		if !ok {
			body = map[string]interface{}{"TotalCount": 3, "Resources": []interface{}{}}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	}))
	defer server.Close()

	client := newWafv3WireClient(t, strings.TrimPrefix(server.URL, "http://"))
	_, err := wafopenapi.NewWafOpenapiService(client).DescribeWafv3DefenseResources(context.Background(), "waf-test", wafopenapi.Wafv3DefenseResourceQuery{})
	if err == nil || !strings.Contains(err.Error(), "incomplete WAF 3.0 protection object listing") {
		t.Fatalf("expected an incomplete listing error, got %v", err)
	}
}

type wafv3DefenseResourcesStateModel struct {
	Id           types.String                     `tfsdk:"id"`
	InstanceId   types.String                     `tfsdk:"instance_id"`
	Product      types.String                     `tfsdk:"product"`
	ResourceLike types.String                     `tfsdk:"resource_like"`
	TotalCount   types.Int64                      `tfsdk:"total_count"`
	Resources    []wafv3DefenseResourceStateModel `tfsdk:"resources"`
}

type wafv3DefenseResourceStateModel struct {
	Resource                       types.String `tfsdk:"resource"`
	Product                        types.String `tfsdk:"product"`
	Pattern                        types.String `tfsdk:"pattern"`
	InstanceId                     types.String `tfsdk:"instance_id"`
	ResourceStatus                 types.String `tfsdk:"resource_status"`
	ResourceGroup                  types.String `tfsdk:"resource_group"`
	ResourceOrigin                 types.String `tfsdk:"resource_origin"`
	Description                    types.String `tfsdk:"description"`
	OwnerUserId                    types.String `tfsdk:"owner_user_id"`
	ResourceManagerResourceGroupId types.String `tfsdk:"resource_manager_resource_group_id"`
	GmtCreate                      types.Int64  `tfsdk:"gmt_create"`
	GmtModified                    types.Int64  `tfsdk:"gmt_modified"`
}

func testUnitWafv3DefenseResourcesRead(t *testing.T, object map[string]interface{}) wafv3DefenseResourceStateModel {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"TotalCount": 1,
			"Resources":  []interface{}{object},
		})
	}))
	defer server.Close()

	client := newWafv3WireClient(t, strings.TrimPrefix(server.URL, "http://"))
	dataSource := wafopenapi.NewWafv3DefenseResourcesDataSource()
	configurable, ok := dataSource.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatal("data source does not support Configure")
	}
	ctx := context.Background()
	var configureResponse datasource.ConfigureResponse
	configurable.Configure(ctx, datasource.ConfigureRequest{ProviderData: client}, &configureResponse)
	if configureResponse.Diagnostics.HasError() {
		t.Fatalf("Configure diagnostics: %+v", configureResponse.Diagnostics)
	}

	var schemaResponse datasource.SchemaResponse
	dataSource.Schema(ctx, datasource.SchemaRequest{}, &schemaResponse)
	if schemaResponse.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %+v", schemaResponse.Diagnostics)
	}
	objectType, ok := schemaResponse.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected data source schema type %T", schemaResponse.Schema.Type().TerraformType(ctx))
	}
	raw := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		raw[name] = tftypes.NewValue(attributeType, nil)
	}
	raw["instance_id"] = tftypes.NewValue(tftypes.String, "waf-test")

	response := &datasource.ReadResponse{State: tfsdk.State{
		Schema: schemaResponse.Schema,
		Raw:    tftypes.NewValue(objectType, nil),
	}}
	dataSource.Read(ctx, datasource.ReadRequest{
		Config: tfsdk.Config{Schema: schemaResponse.Schema, Raw: tftypes.NewValue(objectType, raw)},
	}, response)
	if response.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics: %+v", response.Diagnostics)
	}
	var state wafv3DefenseResourcesStateModel
	if diagnostics := response.State.Get(ctx, &state); diagnostics.HasError() {
		t.Fatalf("state decode diagnostics: %+v", diagnostics)
	}
	if len(state.Resources) != 1 {
		t.Fatalf("got %d resources, want 1", len(state.Resources))
	}
	return state.Resources[0]
}

func TestUnitWafv3DefenseResourceString(t *testing.T) {
	cases := []struct {
		name   string
		object map[string]interface{}
		want   interface{}
	}{
		{name: "string", object: map[string]interface{}{"Resource": "alb-1"}, want: "alb-1"},
		{name: "empty string", object: map[string]interface{}{"Resource": ""}, want: nil},
		{name: "missing", object: map[string]interface{}{}, want: nil},
		{name: "wrong type", object: map[string]interface{}{"Resource": 1}, want: nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			value := testUnitWafv3DefenseResourcesRead(t, tc.object).Resource
			if tc.want == nil {
				if !value.Equal(types.StringNull()) {
					t.Fatalf("got %v, want null", value)
				}
				return
			}
			if !value.Equal(types.StringValue(tc.want.(string))) {
				t.Fatalf("got %v, want %v", value, tc.want)
			}
		})
	}
}

func TestUnitWafv3DefenseResourceInt64(t *testing.T) {
	cases := []struct {
		name   string
		object map[string]interface{}
		want   interface{}
	}{
		{name: "int", object: map[string]interface{}{"GmtCreate": 1665633032}, want: int64(1665633032)},
		{name: "int64", object: map[string]interface{}{"GmtCreate": int64(1665633032000)}, want: int64(1665633032000)},
		{name: "float64", object: map[string]interface{}{"GmtCreate": float64(1665633032)}, want: int64(1665633032)},
		{name: "json number", object: map[string]interface{}{"GmtCreate": json.Number("1665633032000")}, want: int64(1665633032000)},
		{name: "numeric string", object: map[string]interface{}{"GmtCreate": "1665633032000"}, want: int64(1665633032000)},
		{name: "invalid json number", object: map[string]interface{}{"GmtCreate": json.Number("abc")}, want: nil},
		{name: "invalid string", object: map[string]interface{}{"GmtCreate": "abc"}, want: nil},
		{name: "missing", object: map[string]interface{}{}, want: nil},
		{name: "wrong type", object: map[string]interface{}{"GmtCreate": true}, want: nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			value := wafopenapi.Wafv3DefenseResourceInt64(tc.object, "GmtCreate")
			if tc.want == nil {
				if !value.Equal(types.Int64Null()) {
					t.Fatalf("got %v, want null", value)
				}
				return
			}
			if !value.Equal(types.Int64Value(tc.want.(int64))) {
				t.Fatalf("got %v, want %v", value, tc.want)
			}
		})
	}
}

// TestAccAliCloudWafv3DefenseResources_datasource0 verifies that the data
// source lists the borrowed protection object by its exact name, narrows the
// result with the asset type filter, and answers an empty list when nothing
// matches. The first step also checks every exported object field against the
// same API response the implementation reads.
func TestAccAliCloudWafv3DefenseResources_datasource0(t *testing.T) {
	dataSourceId := "data.alicloud_wafv3_defense_resources.default"
	instanceId, resourceName, object := testAccWafv3DefenseResourcesFixture(t)
	missing := "tfacc-wafv3-defense-resources-missing"

	steps := []resource.TestStep{
		{
			Config: testAccWafv3DefenseResourcesConfig(instanceId, "", resourceName),
			ConfigStateChecks: append([]statecheck.StateCheck{
				statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("total_count"), knownvalue.Int64Exact(1)),
				statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("resources"), knownvalue.ListSizeExact(1)),
				statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("resources").AtSliceIndex(0).AtMapKey("resource"), knownvalue.StringExact(resourceName)),
				statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("resources").AtSliceIndex(0).AtMapKey("instance_id"), knownvalue.StringExact(instanceId)),
			}, testAccWafv3DefenseResourcesFieldChecks(dataSourceId, object)...),
		},
		{
			Config: testAccWafv3DefenseResourcesConfig(instanceId, object["Product"].(string), resourceName),
			ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("total_count"), knownvalue.Int64Exact(1)),
				statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("resources"), knownvalue.ListSizeExact(1)),
				statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("resources").AtSliceIndex(0).AtMapKey("resource"), knownvalue.StringExact(resourceName)),
				statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("resources").AtSliceIndex(0).AtMapKey("product"), knownvalue.StringExact(object["Product"].(string))),
			},
		},
		{
			Config: testAccWafv3DefenseResourcesConfig(instanceId, "", missing),
			ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("total_count"), knownvalue.Int64Exact(0)),
				statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("resources"), knownvalue.ListSizeExact(0)),
			},
		},
	}

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps:                    steps,
	})
}

// testAccWafv3DefenseResourcesFixture borrows the same read-only protection
// object as the log status cases and returns its API representation, so the
// data source assertions are built from values this object really has.
func testAccWafv3DefenseResourcesFixture(t *testing.T) (string, string, map[string]interface{}) {
	t.Helper()
	instanceId, resourceName, client := testAccWafv3DefenseResourceLogStatusObject(t)
	query, err := json.Marshal(map[string]string{"resource": resourceName})
	if err != nil {
		t.Fatalf("encoding the protection object query: %v", err)
	}
	response, err := client.RpcPost("waf-openapi", "2021-10-01", "DescribeDefenseResources", nil, map[string]interface{}{
		"InstanceId": instanceId,
		"RegionId":   client.RegionId,
		"PageNumber": 1,
		"PageSize":   100,
		"Query":      string(query),
	}, false)
	if err != nil {
		t.Fatalf("reading protection object %q of instance %q: %v", resourceName, instanceId, err)
	}
	items, _ := response["Resources"].([]interface{})
	for _, raw := range items {
		object, ok := raw.(map[string]interface{})
		if !ok || object == nil {
			continue
		}
		if name, _ := object["Resource"].(string); name != resourceName {
			continue
		}
		if product, _ := object["Product"].(string); product == "" {
			t.Skipf("skipping %s: protection object %q of instance %q reports no asset type", t.Name(), resourceName, instanceId)
		}
		return instanceId, resourceName, object
	}
	t.Skipf("skipping %s: protection object %q of instance %q is not returned by DescribeDefenseResources", t.Name(), resourceName, instanceId)
	return "", "", nil
}

// testAccWafv3DefenseResourcesFieldChecks asserts the remaining exported
// fields of the first returned object against the API representation used by
// the fixture. Values the API omits must be null, not an invented default.
func testAccWafv3DefenseResourcesFieldChecks(dataSourceId string, object map[string]interface{}) []statecheck.StateCheck {
	checks := make([]statecheck.StateCheck, 0, 10)
	for attribute, key := range map[string]string{
		"product":                            "Product",
		"pattern":                            "Pattern",
		"resource_status":                    "ResourceStatus",
		"resource_group":                     "ResourceGroup",
		"resource_origin":                    "ResourceOrigin",
		"description":                        "Description",
		"owner_user_id":                      "OwnerUserId",
		"resource_manager_resource_group_id": "ResourceManagerResourceGroupId",
	} {
		path := tfjsonpath.New("resources").AtSliceIndex(0).AtMapKey(attribute)
		if value, ok := object[key].(string); ok && value != "" {
			checks = append(checks, statecheck.ExpectKnownValue(dataSourceId, path, knownvalue.StringExact(value)))
		} else {
			checks = append(checks, statecheck.ExpectKnownValue(dataSourceId, path, knownvalue.Null()))
		}
	}
	for attribute, key := range map[string]string{
		"gmt_create":   "GmtCreate",
		"gmt_modified": "GmtModified",
	} {
		path := tfjsonpath.New("resources").AtSliceIndex(0).AtMapKey(attribute)
		if value, ok := testAccWafv3DefenseResourcesInt64(object[key]); ok {
			if attribute == "gmt_create" {
				checks = append(checks, statecheck.ExpectKnownValue(dataSourceId, path, knownvalue.Int64Exact(value)))
			} else {
				checks = append(checks, statecheck.ExpectKnownValue(dataSourceId, path, knownvalue.NotNull()))
			}
		} else {
			checks = append(checks, statecheck.ExpectKnownValue(dataSourceId, path, knownvalue.Null()))
		}
	}
	return checks
}

func testAccWafv3DefenseResourcesInt64(value interface{}) (int64, bool) {
	switch typed := value.(type) {
	case int:
		return int64(typed), true
	case int64:
		return typed, true
	case float64:
		return int64(typed), true
	case json.Number:
		parsed, err := typed.Int64()
		return parsed, err == nil
	case string:
		parsed, err := strconv.ParseInt(typed, 10, 64)
		return parsed, err == nil
	}
	return 0, false
}

func testAccWafv3DefenseResourcesConfig(instanceId, product, resourceLike string) string {
	productLine := ""
	if product != "" {
		productLine = fmt.Sprintf("\n  product     = %q", product)
	}
	return fmt.Sprintf(`
data "alicloud_wafv3_defense_resources" "default" {
  instance_id   = %q%s
  resource_like = %q
}
`, instanceId, productLine, resourceLike)
}

// TestAccAliCloudWafv3DefenseResources_alb0 is the explicit non-empty ALB
// positive. It creates a WAF-enhanced ALB (`load_balancer_edition =
// "StandardWithWaf"`), which connects to the account's WAF 3.0 instance and
// produces an ALB protection object, then asserts the data source returns that
// object with every exported field. Nothing substitutes another product.
func TestAccAliCloudWafv3DefenseResources_alb0(t *testing.T) {
	dataSourceId := "data.alicloud_wafv3_defense_resources.default"
	instanceId, _ := testAccWafv3DefenseResourceLogStatusInstance(t)

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccWafv3DefenseResourcesAlbFixtureConfig(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("alicloud_alb_load_balancer.default", tfjsonpath.New("id"), knownvalue.NotNull()),
				},
			},
			{
				Config: testAccWafv3DefenseResourcesAlbConfig(instanceId),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("total_count"), knownvalue.Int64Exact(1)),
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("resources"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("resources").AtSliceIndex(0).AtMapKey("product"), knownvalue.StringExact("alb")),
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("resources").AtSliceIndex(0).AtMapKey("instance_id"), knownvalue.StringExact(instanceId)),
				},
				Check: resource.ComposeTestCheckFunc(testAccWafv3DefenseResourcesAlbFieldCheck(dataSourceId)),
			},
		},
	})
}

// StandardWithWaf registers a protection object named <load-balancer-id>-alb.
func testAccWafv3DefenseResourcesOwnedAlbName(s *terraform.State) (string, error) {
	rs, ok := s.RootModule().Resources["alicloud_alb_load_balancer.default"]
	if !ok || rs.Primary.ID == "" {
		return "", fmt.Errorf("owned ALB is missing from state")
	}
	return rs.Primary.ID + "-alb", nil
}

func testAccWafv3DefenseResourcesRequireOwnedAlb(s *terraform.State, resourceName string) error {
	expected, err := testAccWafv3DefenseResourcesOwnedAlbName(s)
	if err != nil {
		return err
	}
	if resourceName != expected {
		return fmt.Errorf("returned protection object %q does not belong to the owned ALB; want %q", resourceName, expected)
	}
	return nil
}

// testAccWafv3DefenseResourcesAlbFieldCheck compares every exported field of
// the ALB protection object with the live API response the data source reads.
func testAccWafv3DefenseResourcesAlbFieldCheck(dataSourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[dataSourceId]
		if !ok {
			return fmt.Errorf("data source %s is missing from state", dataSourceId)
		}
		instanceId := rs.Primary.Attributes["instance_id"]
		resourceName := rs.Primary.Attributes["resources.0.resource"]
		if resourceName == "" {
			return fmt.Errorf("the data source returned no ALB protection object")
		}
		if err := testAccWafv3DefenseResourcesRequireOwnedAlb(s, resourceName); err != nil {
			return err
		}

		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		query, err := json.Marshal(map[string]string{"product": "alb", "resourceLike": resourceName})
		if err != nil {
			return fmt.Errorf("encoding the ALB protection object query: %w", err)
		}
		response, err := client.RpcPost("waf-openapi", "2021-10-01", "DescribeDefenseResources", nil, map[string]interface{}{
			"InstanceId": instanceId,
			"RegionId":   client.RegionId,
			"PageNumber": 1,
			"PageSize":   100,
			"Query":      string(query),
		}, false)
		if err != nil {
			return fmt.Errorf("reading the ALB protection object %q: %w", resourceName, err)
		}
		var object map[string]interface{}
		items, _ := response["Resources"].([]interface{})
		for _, raw := range items {
			candidate, ok := raw.(map[string]interface{})
			if !ok || candidate == nil {
				continue
			}
			if name, _ := candidate["Resource"].(string); name == resourceName {
				object = candidate
				break
			}
		}
		if object == nil {
			return fmt.Errorf("the API no longer returns ALB protection object %q", resourceName)
		}

		for attribute, key := range map[string]string{
			"product":                            "Product",
			"pattern":                            "Pattern",
			"resource_status":                    "ResourceStatus",
			"resource_group":                     "ResourceGroup",
			"resource_origin":                    "ResourceOrigin",
			"description":                        "Description",
			"owner_user_id":                      "OwnerUserId",
			"resource_manager_resource_group_id": "ResourceManagerResourceGroupId",
		} {
			expected, _ := object[key].(string)
			actual := rs.Primary.Attributes[fmt.Sprintf("resources.0.%s", attribute)]
			if expected != actual {
				return fmt.Errorf("protection object %q field %s is %q in state, the API returns %q", resourceName, attribute, actual, expected)
			}
		}
		for attribute, key := range map[string]string{
			"gmt_create":   "GmtCreate",
			"gmt_modified": "GmtModified",
		} {
			expected, ok := testAccWafv3DefenseResourcesInt64(object[key])
			actual := rs.Primary.Attributes[fmt.Sprintf("resources.0.%s", attribute)]
			if !ok {
				if actual != "" {
					return fmt.Errorf("protection object %q field %s is %q in state, the API omits it", resourceName, attribute, actual)
				}
				continue
			}
			if actual != strconv.FormatInt(expected, 10) {
				return fmt.Errorf("protection object %q field %s is %q in state, the API returns %d", resourceName, attribute, actual, expected)
			}
		}
		return nil
	}
}

// testAccWafv3DefenseResourcesAlbFixtureConfig creates the WAF-enhanced ALB
// fixture (`load_balancer_edition = "StandardWithWaf"`) that produces the ALB
// protection object.
func testAccWafv3DefenseResourcesAlbFixtureConfig() string {
	return `
data "alicloud_alb_zones" "default" {}

resource "alicloud_vpc" "default" {
  vpc_name   = "tf-wafv3-alb-log-status"
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "zone_a" {
  vswitch_name = "tf-wafv3-alb-log-status-a"
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.0.0/18"
  zone_id      = data.alicloud_alb_zones.default.zones.0.id
}

resource "alicloud_vswitch" "zone_b" {
  vswitch_name = "tf-wafv3-alb-log-status-b"
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.128.0/18"
  zone_id      = data.alicloud_alb_zones.default.zones.1.id
}

resource "alicloud_alb_load_balancer" "default" {
  load_balancer_edition  = "StandardWithWaf"
  address_type           = "Internet"
  vpc_id                 = alicloud_vpc.default.id
  address_allocated_mode = "Fixed"
  load_balancer_name     = "tf-wafv3-alb-log-status"

  load_balancer_billing_config {
    pay_type = "PayAsYouGo"
  }

  zone_mappings {
    vswitch_id = alicloud_vswitch.zone_a.id
    zone_id    = alicloud_vswitch.zone_a.zone_id
  }

  zone_mappings {
    vswitch_id = alicloud_vswitch.zone_b.id
    zone_id    = alicloud_vswitch.zone_b.zone_id
  }
}

resource "alicloud_alb_server_group" "default" {
  server_group_name = "tf-wafv3-alb-log-status"
  vpc_id            = alicloud_vpc.default.id
  protocol          = "HTTP"

  health_check_config {
    health_check_enabled = false
  }

  sticky_session_config {
    sticky_session_enabled = false
  }
}

resource "alicloud_alb_listener" "default" {
  load_balancer_id  = alicloud_alb_load_balancer.default.id
  listener_protocol = "HTTP"
  listener_port     = 80

  default_actions {
    type = "ForwardGroup"

    forward_group_config {
      server_group_tuples {
        server_group_id = alicloud_alb_server_group.default.id
      }
    }
  }
}
`
}

// testAccWafv3DefenseResourcesAlbConfig queries the owned ALB without falling
// back to another product. A separate fixture-only step establishes the ALB
// before this query is first evaluated.
func testAccWafv3DefenseResourcesAlbConfig(instanceId string) string {
	return testAccWafv3DefenseResourcesAlbFixtureConfig() + fmt.Sprintf(`
data "alicloud_wafv3_defense_resources" "default" {
  instance_id   = %q
  product       = "alb"
  resource_like = alicloud_alb_listener.default.load_balancer_id
}
`, instanceId)
}
