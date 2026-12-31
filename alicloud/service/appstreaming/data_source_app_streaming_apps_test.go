package appstreaming_test

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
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
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/appstreaming"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// appsConfig pins the provider region because appstream-center is
// only served from cn-shanghai and ap-southeast-1; the test account pool is
// domestic, so cn-shanghai is the only usable endpoint.
func appsConfig(body string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-shanghai"
}

data "alicloud_app_streaming_apps" "default" {
%s}
`, body)
}

// checkAppsCollected verifies that the data source walked every
// page: the number of collected records must equal the API total, the unique
// application ID list cannot be longer than the records, and every record
// carries the fields the API contract guarantees.
func checkAppsCollected(name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("resource %s is not in the state", name)
		}
		attrs := rs.Primary.Attributes
		apps, err := strconv.Atoi(attrs["apps.#"])
		if err != nil {
			return fmt.Errorf("%s apps.# is not an integer: %v", name, err)
		}
		total, err := strconv.Atoi(attrs["total_count"])
		if err != nil {
			return fmt.Errorf("%s total_count is not an integer: %v", name, err)
		}
		if apps != total {
			return fmt.Errorf("%s collected %d records but total_count is %d", name, apps, total)
		}
		ids, err := strconv.Atoi(attrs["ids.#"])
		if err != nil {
			return fmt.Errorf("%s ids.# is not an integer: %v", name, err)
		}
		if ids > apps {
			return fmt.Errorf("%s ids.# is %d while only %d records were returned", name, ids, apps)
		}
		for i := 0; i < apps; i++ {
			prefix := fmt.Sprintf("apps.%d.", i)
			for _, key := range []string{"app_id", "app_name", "app_instance_group_id"} {
				if attrs[prefix+key] == "" {
					return fmt.Errorf("%s%s%s is empty", name, prefix, key)
				}
			}
			if _, err := strconv.Atoi(attrs[prefix+"authorized_user_count"]); err != nil {
				return fmt.Errorf("%s%sauthorized_user_count is not an integer: %v", name, prefix, err)
			}
		}
		return nil
	}
}

func TestAccAliCloudAppStreamingApps_basic0(t *testing.T) {
	resourceId := "data.alicloud_app_streaming_apps.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []tfconfig.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				// page_size = 1 forces one server page per record, so any
				// published application set exercises the pagination walk.
				Config: appsConfig(`
  page_size = 1
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "product_type", "CloudApp"),
					resource.TestCheckResourceAttr(resourceId, "page_size", "1"),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					checkAppsCollected(resourceId),
				),
			},
			{
				// A legal filter that matches nothing must return an empty
				// result instead of an error.
				Config: appsConfig(fmt.Sprintf(`
  app_name = "tf-testacc-app-streaming-not-exist-%d"
`, rand)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "apps.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "total_count", "0"),
				),
			},
			{
				Config: appsConfig(`
  product_type            = "CloudApp"
  app_instance_group_name = "tf-testacc-app-streaming-not-exist"
  timeouts {
    read = "1m"
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "apps.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "total_count", "0"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.read", "1m"),
				),
			},
			{
				// Every optional filter is passed through with a non-empty
				// value; none of these match, so the result stays empty.
				Config: appsConfig(fmt.Sprintf(`
  app_id                   = "ca-tf-testacc-not-exist-%d"
  app_name                 = "tf-testacc-app-streaming-not-exist-%d"
  app_instance_group_id    = "aig-tf-testacc-not-exist-%d"
  app_instance_group_name  = "tf-testacc-group-not-exist-%d"
  exclude_user_id          = "tf-testacc-user-not-exist-%d"
`, rand, rand, rand, rand, rand)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "apps.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "total_count", "0"),
				),
			},
			{
				// product_type is case-insensitive and is normalized to its
				// canonical spelling in state.
				Config: appsConfig(`
  product_type = "cloudapp"
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "product_type", "CloudApp"),
					checkAppsCollected(resourceId),
				),
			},
		},
	})
}

func TestAccAliCloudAppStreamingApps_invalid(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []tfconfig.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: appsConfig(`
  page_size = 101
`),
				ExpectError: regexp.MustCompile(`value must be between 1 and 100`),
			},
			{
				Config: appsConfig(`
  product_type = "NotAProduct"
`),
				ExpectError: regexp.MustCompile(`value must be one of`),
			},
		},
	})
}

func newAppsTestClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	config := &tfconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-shanghai", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("appstream_center", endpoint)
	return client
}

func readAppsDataSource(t *testing.T, ctx context.Context, client *tfclient.AliyunClient, config map[string]tftypes.Value, deferralAllowed bool) *datasource.ReadResponse {
	t.Helper()
	ds := appstreaming.NewAppsDataSource()
	configurable, ok := ds.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatal("data source does not support provider meta")
	}
	var configureResponse datasource.ConfigureResponse
	configurable.Configure(ctx, datasource.ConfigureRequest{ProviderData: client}, &configureResponse)
	if configureResponse.Diagnostics.HasError() {
		t.Fatalf("configure diagnostics: %v", configureResponse.Diagnostics)
	}

	var schemaResponse datasource.SchemaResponse
	ds.Schema(ctx, datasource.SchemaRequest{}, &schemaResponse)
	if schemaResponse.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %v", schemaResponse.Diagnostics)
	}
	objectType, ok := schemaResponse.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected schema type %T", schemaResponse.Schema.Type().TerraformType(ctx))
	}
	raw := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attrType := range objectType.AttributeTypes {
		raw[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range config {
		if _, ok := objectType.AttributeTypes[name]; !ok {
			t.Fatalf("config attribute %q is not in the schema", name)
		}
		raw[name] = value
	}

	response := &datasource.ReadResponse{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: tftypes.NewValue(objectType, nil)}}
	ds.Read(ctx, datasource.ReadRequest{
		Config:             tfsdk.Config{Schema: schemaResponse.Schema, Raw: tftypes.NewValue(objectType, raw)},
		ClientCapabilities: datasource.ReadClientCapabilities{DeferralAllowed: deferralAllowed},
	}, response)
	return response
}

func appsDiagnosticsText(response *datasource.ReadResponse) string {
	var builder strings.Builder
	for _, diagnostic := range response.Diagnostics.Errors() {
		builder.WriteString(diagnostic.Summary())
		builder.WriteString(" ")
		builder.WriteString(diagnostic.Detail())
		builder.WriteString(" ")
	}
	return builder.String()
}

func appsTimeoutsValue(value string) tftypes.Value {
	return tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{"read": tftypes.String}}, map[string]tftypes.Value{
		"read": tftypes.NewValue(tftypes.String, value),
	})
}

func appsStateList(t *testing.T, response *datasource.ReadResponse, name string) types.List {
	t.Helper()
	var value types.List
	if diags := response.State.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("read state attribute %s: %v", name, diags)
	}
	return value
}

func appsStateString(t *testing.T, response *datasource.ReadResponse, name string) string {
	t.Helper()
	var value types.String
	if diags := response.State.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("read state attribute %s: %v", name, diags)
	}
	return value.ValueString()
}

func TestUnitAliCloudAppStreamingAppsReadPagination(t *testing.T) {
	var requests int32
	client := newAppsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		call := int(atomic.AddInt32(&requests, 1))
		if got := r.Form.Get("Action"); got != "ListPublishedApps" {
			t.Errorf("Action = %q", got)
		}
		if got := r.Form.Get("Version"); got != "2021-09-01" {
			t.Errorf("Version = %q", got)
		}
		if got := r.Form.Get("ProductType"); got != "CloudApp" {
			t.Errorf("ProductType = %q, want CloudApp", got)
		}
		if got := r.Form.Get("AppId"); got != "ca-filter" {
			t.Errorf("AppId = %q, want ca-filter", got)
		}
		if got := r.Form.Get("AppName"); got != "office" {
			t.Errorf("AppName = %q, want office", got)
		}
		if got := r.Form.Get("AppInstanceGroupId"); got != "aig-filter" {
			t.Errorf("AppInstanceGroupId = %q, want aig-filter", got)
		}
		if got := r.Form.Get("AppInstanceGroupName"); got != "group-filter" {
			t.Errorf("AppInstanceGroupName = %q, want group-filter", got)
		}
		if got := r.Form.Get("ExcludeUserId"); got != "alice" {
			t.Errorf("ExcludeUserId = %q, want alice", got)
		}
		if got := r.Form.Get("PageSize"); got != "2" {
			t.Errorf("PageSize = %q, want 2", got)
		}
		switch call {
		case 1:
			if got := r.Form.Get("PageNumber"); got != "1" {
				t.Errorf("first PageNumber = %q, want 1", got)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"TotalCount": 3,
				"Apps": []map[string]interface{}{
					{
						"AppId":                "ca-1",
						"AppName":              "office",
						"AppIcon":              "https://icon.example/1.png",
						"AppVersion":           "1.0.0",
						"AppVersionName":       "initial",
						"AppInstanceGroupId":   "aig-1",
						"AppInstanceGroupName": "group-1",
						"AuthorizedUserCount":  5,
					},
					{
						"AppId":                "ca-2",
						"AppName":              "office-suite",
						"AppInstanceGroupId":   "aig-1",
						"AppInstanceGroupName": "group-1",
						"AuthorizedUserCount":  0,
					},
				},
			})
		case 2:
			if got := r.Form.Get("PageNumber"); got != "2" {
				t.Errorf("second PageNumber = %q, want 2", got)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"TotalCount": 3,
				"Apps": []map[string]interface{}{
					{
						"AppId":                "ca-1",
						"AppName":              "office",
						"AppInstanceGroupId":   "aig-2",
						"AppInstanceGroupName": "group-2",
						"AuthorizedUserCount":  1,
					},
				},
			})
		default:
			t.Errorf("unexpected request %d", call)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"TotalCount": 3, "Apps": []interface{}{}})
		}
	})

	response := readAppsDataSource(t, context.Background(), client, map[string]tftypes.Value{
		"product_type":            tftypes.NewValue(tftypes.String, "CloudApp"),
		"app_id":                  tftypes.NewValue(tftypes.String, "ca-filter"),
		"app_name":                tftypes.NewValue(tftypes.String, "office"),
		"app_instance_group_id":   tftypes.NewValue(tftypes.String, "aig-filter"),
		"app_instance_group_name": tftypes.NewValue(tftypes.String, "group-filter"),
		"exclude_user_id":         tftypes.NewValue(tftypes.String, "alice"),
		"page_size":               tftypes.NewValue(tftypes.Number, big.NewFloat(2)),
		"timeouts":                appsTimeoutsValue("1m"),
	}, false)
	if response.Diagnostics.HasError() {
		t.Fatalf("read diagnostics: %s", appsDiagnosticsText(response))
	}
	apps := appsStateList(t, response, "apps").Elements()
	if len(apps) != 3 {
		t.Fatalf("apps length = %d, want 3", len(apps))
	}
	ids := appsStateList(t, response, "ids").Elements()
	if len(ids) != 2 {
		t.Fatalf("ids length = %d, want 2 unique app IDs", len(ids))
	}
	if got := ids[0].(types.String).ValueString(); got != "ca-1" {
		t.Fatalf("ids[0] = %q, want ca-1", got)
	}
	if got := ids[1].(types.String).ValueString(); got != "ca-2" {
		t.Fatalf("ids[1] = %q, want ca-2", got)
	}
	first := apps[0].(types.Object).Attributes()
	for key, want := range map[string]string{
		"app_id":                  "ca-1",
		"app_name":                "office",
		"app_icon":                "https://icon.example/1.png",
		"app_version":             "1.0.0",
		"app_version_name":        "initial",
		"app_instance_group_id":   "aig-1",
		"app_instance_group_name": "group-1",
	} {
		if got := first[key].(types.String).ValueString(); got != want {
			t.Fatalf("first %s = %q, want %q", key, got, want)
		}
	}
	if got := first["authorized_user_count"].(types.Int64).ValueInt64(); got != 5 {
		t.Fatalf("first authorized_user_count = %d, want 5", got)
	}
	second := apps[1].(types.Object).Attributes()
	if got := second["app_id"].(types.String).ValueString(); got != "ca-2" {
		t.Fatalf("second app_id = %q, want ca-2", got)
	}
	if got := second["app_name"].(types.String).ValueString(); got != "office-suite" {
		t.Fatalf("second app_name = %q, want office-suite", got)
	}
	if got := second["app_instance_group_id"].(types.String).ValueString(); got != "aig-1" {
		t.Fatalf("second app_instance_group_id = %q, want aig-1", got)
	}
	if got := second["app_instance_group_name"].(types.String).ValueString(); got != "group-1" {
		t.Fatalf("second app_instance_group_name = %q, want group-1", got)
	}
	if !second["app_icon"].(types.String).IsNull() {
		t.Fatalf("second app_icon should be null when omitted by the API")
	}
	if got := second["authorized_user_count"].(types.Int64).ValueInt64(); got != 0 {
		t.Fatalf("second authorized_user_count = %d, want 0", got)
	}
	third := apps[2].(types.Object).Attributes()
	if got := third["app_id"].(types.String).ValueString(); got != "ca-1" {
		t.Fatalf("third app_id = %q, want ca-1", got)
	}
	if got := third["app_name"].(types.String).ValueString(); got != "office" {
		t.Fatalf("third app_name = %q, want office", got)
	}
	if got := third["app_instance_group_id"].(types.String).ValueString(); got != "aig-2" {
		t.Fatalf("third app_instance_group_id = %q, want aig-2", got)
	}
	if got := third["app_instance_group_name"].(types.String).ValueString(); got != "group-2" {
		t.Fatalf("third app_instance_group_name = %q, want group-2", got)
	}
	if got := third["authorized_user_count"].(types.Int64).ValueInt64(); got != 1 {
		t.Fatalf("third authorized_user_count = %d, want 1", got)
	}
	var total types.Int64
	if diags := response.State.GetAttribute(context.Background(), path.Root("total_count"), &total); diags.HasError() {
		t.Fatalf("read total_count: %v", diags)
	}
	if total.ValueInt64() != 3 {
		t.Fatalf("total_count = %d, want 3", total.ValueInt64())
	}
	var readTimeout types.String
	if diags := response.State.GetAttribute(context.Background(), path.Root("timeouts").AtName("read"), &readTimeout); diags.HasError() {
		t.Fatalf("read timeouts: %v", diags)
	}
	if readTimeout.ValueString() != "1m" {
		t.Fatalf("timeouts.read = %q, want 1m", readTimeout.ValueString())
	}
	if appsStateString(t, response, "id") == "" {
		t.Fatal("id is empty")
	}
	if got := atomic.LoadInt32(&requests); got != 2 {
		t.Fatalf("requests = %d, want 2", got)
	}
}

func TestUnitAliCloudAppStreamingAppsReadDefaultsAndEmpty(t *testing.T) {
	var requests int32
	client := newAppsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		if got := r.Form.Get("ProductType"); got != "CloudApp" {
			t.Errorf("ProductType = %q, want default CloudApp", got)
		}
		if got := r.Form.Get("PageSize"); got != "100" {
			t.Errorf("PageSize = %q, want default 100", got)
		}
		if got := r.Form.Get("PageNumber"); got != "1" {
			t.Errorf("PageNumber = %q, want 1", got)
		}
		for _, key := range []string{"AppId", "AppName", "AppInstanceGroupId", "AppInstanceGroupName", "ExcludeUserId"} {
			if r.Form.Has(key) {
				t.Errorf("%s should be omitted when empty, got %q", key, r.Form.Get(key))
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"TotalCount": 0, "Apps": []interface{}{}})
	})

	response := readAppsDataSource(t, context.Background(), client, map[string]tftypes.Value{
		"app_id": tftypes.NewValue(tftypes.String, ""),
	}, false)
	if response.Diagnostics.HasError() {
		t.Fatalf("read diagnostics: %s", appsDiagnosticsText(response))
	}
	if got := appsStateString(t, response, "product_type"); got != "CloudApp" {
		t.Fatalf("product_type = %q, want CloudApp", got)
	}
	var pageSize types.Int64
	if diags := response.State.GetAttribute(context.Background(), path.Root("page_size"), &pageSize); diags.HasError() {
		t.Fatalf("read page_size: %v", diags)
	}
	if pageSize.ValueInt64() != 100 {
		t.Fatalf("page_size = %d, want 100", pageSize.ValueInt64())
	}
	if got := len(appsStateList(t, response, "apps").Elements()); got != 0 {
		t.Fatalf("apps length = %d, want 0", got)
	}
	if got := len(appsStateList(t, response, "ids").Elements()); got != 0 {
		t.Fatalf("ids length = %d, want 0", got)
	}
	var total types.Int64
	if diags := response.State.GetAttribute(context.Background(), path.Root("total_count"), &total); diags.HasError() {
		t.Fatalf("read total_count: %v", diags)
	}
	if total.ValueInt64() != 0 {
		t.Fatalf("total_count = %d, want 0", total.ValueInt64())
	}
	if got := atomic.LoadInt32(&requests); got != 1 {
		t.Fatalf("requests = %d, want 1", got)
	}
}

func TestUnitAliCloudAppStreamingAppsReadRejectsMalformedResponses(t *testing.T) {
	tests := map[string]struct {
		pages []map[string]interface{}
		want  string
	}{
		"missing total": {
			pages: []map[string]interface{}{{"Apps": []interface{}{}}},
			want:  "no TotalCount",
		},
		"negative total": {
			pages: []map[string]interface{}{{"TotalCount": -1, "Apps": []interface{}{}}},
			want:  "negative",
		},
		"non numeric total": {
			pages: []map[string]interface{}{{"TotalCount": "not-a-number", "Apps": []interface{}{}}},
			want:  "not a valid count",
		},
		"apps not array": {
			pages: []map[string]interface{}{{"TotalCount": 1, "Apps": "not-an-array"}},
			want:  "not an array",
		},
		"apps item not object": {
			pages: []map[string]interface{}{{"TotalCount": 1, "Apps": []interface{}{"not-an-object"}}},
			want:  "Apps item 0",
		},
		"missing apps while records reported": {
			pages: []map[string]interface{}{{"TotalCount": 2}},
			want:  "carries no Apps array",
		},
		"empty page with records outstanding": {
			pages: []map[string]interface{}{
				{"TotalCount": 2, "Apps": []map[string]interface{}{{"AppId": "ca-1"}}},
				{"TotalCount": 2, "Apps": []interface{}{}},
			},
			want: "returned no records while 1 of 2 are collected",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var requests int32
			client := newAppsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				call := int(atomic.AddInt32(&requests, 1))
				body := test.pages[0]
				if call <= len(test.pages) {
					body = test.pages[call-1]
				}
				_ = json.NewEncoder(w).Encode(body)
			})
			response := readAppsDataSource(t, context.Background(), client, map[string]tftypes.Value{
				"page_size": tftypes.NewValue(tftypes.Number, big.NewFloat(2)),
			}, false)
			if !response.Diagnostics.HasError() {
				t.Fatal("expected malformed response diagnostics")
			}
			if got := appsDiagnosticsText(response); !strings.Contains(got, test.want) {
				t.Fatalf("diagnostics %q do not contain %q", got, test.want)
			}
			if !response.State.Raw.IsNull() {
				t.Fatal("state was written for a malformed response")
			}
		})
	}
}

func TestUnitAliCloudAppStreamingAppsReadCountsUniqueRecordsAcrossPages(t *testing.T) {
	var requests int32
	client := newAppsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		call := int(atomic.AddInt32(&requests, 1))
		if got := r.Form.Get("PageSize"); got != "3" {
			t.Errorf("PageSize = %q, want 3", got)
		}
		switch call {
		case 1:
			if got := r.Form.Get("PageNumber"); got != "1" {
				t.Errorf("first PageNumber = %q, want 1", got)
			}
			// A short page (2 of the requested 3 records) must not end the
			// walk while distinct records are still outstanding.
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"TotalCount": 4,
				"Apps": []map[string]interface{}{
					{"AppId": "ca-2", "AppInstanceGroupId": "aig-2", "AppName": "app-2"},
					{"AppId": "ca-1", "AppInstanceGroupId": "aig-1", "AppName": "app-1"},
				},
			})
		case 2:
			if got := r.Form.Get("PageNumber"); got != "2" {
				t.Errorf("second PageNumber = %q, want 2", got)
			}
			// The dataset shifted between polls: one record is repeated, so
			// the raw count reaches TotalCount while only three distinct
			// records are known. The walk must continue to page 3.
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"TotalCount": 4,
				"Apps": []map[string]interface{}{
					{"AppId": "ca-2", "AppInstanceGroupId": "aig-2", "AppName": "app-2"},
					{"AppId": "ca-1", "AppInstanceGroupId": "aig-2", "AppName": "app-1"},
				},
			})
		case 3:
			if got := r.Form.Get("PageNumber"); got != "3" {
				t.Errorf("third PageNumber = %q, want 3", got)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"TotalCount": 4,
				"Apps": []map[string]interface{}{
					{"AppId": "ca-3", "AppInstanceGroupId": "aig-3", "AppName": "app-3"},
				},
			})
		default:
			t.Errorf("unexpected request %d", call)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"TotalCount": 4, "Apps": []interface{}{}})
		}
	})

	response := readAppsDataSource(t, context.Background(), client, map[string]tftypes.Value{
		"page_size": tftypes.NewValue(tftypes.Number, big.NewFloat(3)),
	}, false)
	if response.Diagnostics.HasError() {
		t.Fatalf("read diagnostics: %s", appsDiagnosticsText(response))
	}
	if got := atomic.LoadInt32(&requests); got != 3 {
		t.Fatalf("requests = %d, want 3 so the fourth distinct record is fetched", got)
	}
	apps := appsStateList(t, response, "apps").Elements()
	if len(apps) != 4 {
		t.Fatalf("apps length = %d, want 4 distinct records", len(apps))
	}
	wantOrder := [][2]string{{"aig-1", "ca-1"}, {"aig-2", "ca-1"}, {"aig-2", "ca-2"}, {"aig-3", "ca-3"}}
	for i, want := range wantOrder {
		attrs := apps[i].(types.Object).Attributes()
		group := attrs["app_instance_group_id"].(types.String).ValueString()
		app := attrs["app_id"].(types.String).ValueString()
		if group != want[0] || app != want[1] {
			t.Fatalf("apps[%d] = (%q, %q), want (%q, %q)", i, group, app, want[0], want[1])
		}
	}
	ids := appsStateList(t, response, "ids").Elements()
	if len(ids) != 3 {
		t.Fatalf("ids length = %d, want 3 unique app IDs", len(ids))
	}
	wantIds := []string{"ca-1", "ca-2", "ca-3"}
	for i, want := range wantIds {
		if got := ids[i].(types.String).ValueString(); got != want {
			t.Fatalf("ids[%d] = %q, want %q", i, got, want)
		}
	}
	var total types.Int64
	if diags := response.State.GetAttribute(context.Background(), path.Root("total_count"), &total); diags.HasError() {
		t.Fatalf("read total_count: %v", diags)
	}
	if total.ValueInt64() != 4 {
		t.Fatalf("total_count = %d, want 4", total.ValueInt64())
	}
}

func TestUnitAliCloudAppStreamingAppsReadContinuesAfterDuplicateOnlyPage(t *testing.T) {
	var requests int32
	client := newAppsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		call := int(atomic.AddInt32(&requests, 1))
		if got := r.Form.Get("PageNumber"); got != strconv.Itoa(call) {
			t.Errorf("PageNumber = %q, want %d", got, call)
		}
		switch call {
		case 1:
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"TotalCount": 2,
				"Apps": []map[string]interface{}{
					{"AppId": "ca-1", "AppInstanceGroupId": "aig-1"},
				},
			})
		case 2:
			// The whole page repeats a record already collected; it must not
			// be treated as the end of the walk while a distinct record is
			// still outstanding.
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"TotalCount": 2,
				"Apps": []map[string]interface{}{
					{"AppId": "ca-1", "AppInstanceGroupId": "aig-1"},
				},
			})
		case 3:
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"TotalCount": 2,
				"Apps": []map[string]interface{}{
					{"AppId": "ca-2", "AppInstanceGroupId": "aig-2"},
				},
			})
		default:
			t.Errorf("unexpected request %d", call)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"TotalCount": 2, "Apps": []interface{}{}})
		}
	})

	response := readAppsDataSource(t, context.Background(), client, map[string]tftypes.Value{
		"page_size": tftypes.NewValue(tftypes.Number, big.NewFloat(2)),
	}, false)
	if response.Diagnostics.HasError() {
		t.Fatalf("read diagnostics: %s", appsDiagnosticsText(response))
	}
	if got := atomic.LoadInt32(&requests); got != 3 {
		t.Fatalf("requests = %d, want 3 so the missing distinct record is fetched", got)
	}
	apps := appsStateList(t, response, "apps").Elements()
	if len(apps) != 2 {
		t.Fatalf("apps length = %d, want 2 distinct records", len(apps))
	}
	var total types.Int64
	if diags := response.State.GetAttribute(context.Background(), path.Root("total_count"), &total); diags.HasError() {
		t.Fatalf("read total_count: %v", diags)
	}
	if total.ValueInt64() != 2 {
		t.Fatalf("total_count = %d, want 2", total.ValueInt64())
	}
}

func TestUnitAliCloudAppStreamingAppsNormalizesProductType(t *testing.T) {
	var requests int32
	client := newAppsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		if got := r.Form.Get("ProductType"); got != "CloudApp" {
			t.Errorf("ProductType = %q, want canonical CloudApp", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"TotalCount": 0, "Apps": []interface{}{}})
	})
	var firstId string
	for i, input := range []string{"cloudapp", "CLOUDAPP", "CloudApp"} {
		response := readAppsDataSource(t, context.Background(), client, map[string]tftypes.Value{
			"product_type": tftypes.NewValue(tftypes.String, input),
		}, false)
		if response.Diagnostics.HasError() {
			t.Fatalf("read %q diagnostics: %s", input, appsDiagnosticsText(response))
		}
		if got := appsStateString(t, response, "product_type"); got != "CloudApp" {
			t.Fatalf("product_type for %q = %q, want canonical CloudApp", input, got)
		}
		id := appsStateString(t, response, "id")
		if id == "" {
			t.Fatalf("id for %q is empty", input)
		}
		if i == 0 {
			firstId = id
		} else if id != firstId {
			t.Fatalf("id for %q = %q, want the same id %q as the first spelling", input, id, firstId)
		}
	}
	if got := atomic.LoadInt32(&requests); got != 3 {
		t.Fatalf("requests = %d, want 3", got)
	}
}

func TestUnitAliCloudAppStreamingAppsReadHandlesUnknownConfig(t *testing.T) {
	var requests int32
	client := newAppsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		t.Error("unknown configuration must not send a request")
	})
	configs := map[string]map[string]tftypes.Value{
		"product_type": {
			"product_type": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		},
		"app_name": {
			"app_name": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		},
		"page_size": {
			"page_size": tftypes.NewValue(tftypes.Number, tftypes.UnknownValue),
		},
	}
	for name, config := range configs {
		t.Run(name+" defers", func(t *testing.T) {
			response := readAppsDataSource(t, context.Background(), client, config, true)
			if response.Diagnostics.HasError() {
				t.Fatalf("defer diagnostics: %s", appsDiagnosticsText(response))
			}
			if response.Deferred == nil || response.Deferred.Reason != datasource.DeferredReasonDataSourceConfigUnknown {
				t.Fatalf("deferred = %#v", response.Deferred)
			}
			if !response.State.Raw.IsNull() {
				t.Fatal("state was written")
			}
		})
		t.Run(name+" rejects", func(t *testing.T) {
			response := readAppsDataSource(t, context.Background(), client, config, false)
			if !response.Diagnostics.HasError() || response.Deferred != nil {
				t.Fatalf("response = %#v", response)
			}
			if !response.State.Raw.IsNull() {
				t.Fatal("state was written")
			}
		})
	}
	if got := atomic.LoadInt32(&requests); got != 0 {
		t.Fatalf("requests = %d, want 0", got)
	}
}

func TestUnitAliCloudAppStreamingAppsReadTimeoutAcrossPages(t *testing.T) {
	var requests int32
	client := newAppsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		call := int(atomic.AddInt32(&requests, 1))
		if call == 1 {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"TotalCount": 2,
				"Apps":       []map[string]interface{}{{"AppId": "ca-1"}},
			})
			return
		}
		// Hold the second page until the shared read deadline cancels the
		// request, so the first page cannot race the remaining budget.
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
		}
	})
	started := time.Now()
	response := readAppsDataSource(t, context.Background(), client, map[string]tftypes.Value{
		"page_size": tftypes.NewValue(tftypes.Number, big.NewFloat(1)),
		"timeouts":  appsTimeoutsValue("1s"),
	}, false)
	if !response.Diagnostics.HasError() {
		t.Fatal("expected shared read deadline to expire after the second page started")
	}
	if !response.State.Raw.IsNull() {
		t.Fatal("state was written after timeout")
	}
	if got := atomic.LoadInt32(&requests); got != 2 {
		t.Fatalf("requests = %d, want exactly 2 so the second page consumed the remaining budget", got)
	}
	if elapsed := time.Since(started); elapsed > 3*time.Second {
		t.Fatalf("read exceeded shared timeout budget: %s", elapsed)
	}
}

func TestUnitAliCloudAppStreamingAppsReadWalksPastThousandPages(t *testing.T) {
	var requests int32
	client := newAppsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		call := int(atomic.AddInt32(&requests, 1))
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		if got := r.Form.Get("PageSize"); got != "1" {
			t.Errorf("PageSize = %q, want 1", got)
		}
		if got, want := r.Form.Get("PageNumber"), strconv.Itoa(call); got != want {
			t.Errorf("PageNumber = %q, want %q", got, want)
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"TotalCount": 1001,
			"Apps":       []map[string]interface{}{{"AppId": fmt.Sprintf("ca-%04d", call), "AppInstanceGroupId": "aig-1"}},
		})
	})
	response := readAppsDataSource(t, context.Background(), client, map[string]tftypes.Value{
		"page_size": tftypes.NewValue(tftypes.Number, big.NewFloat(1)),
		"timeouts":  appsTimeoutsValue("2m"),
	}, false)
	if response.Diagnostics.HasError() {
		t.Fatalf("read diagnostics: %s", appsDiagnosticsText(response))
	}
	if got := atomic.LoadInt32(&requests); got != 1001 {
		t.Fatalf("requests = %d, want one request per page", got)
	}
	apps := appsStateList(t, response, "apps").Elements()
	if len(apps) != 1001 {
		t.Fatalf("apps length = %d, want 1001", len(apps))
	}
	ids := appsStateList(t, response, "ids").Elements()
	if len(ids) != 1001 {
		t.Fatalf("ids length = %d, want 1001", len(ids))
	}
	var total types.Int64
	if diags := response.State.GetAttribute(context.Background(), path.Root("total_count"), &total); diags.HasError() {
		t.Fatalf("read total_count: %v", diags)
	}
	if total.ValueInt64() != 1001 {
		t.Fatalf("total_count = %d, want 1001", total.ValueInt64())
	}
}
