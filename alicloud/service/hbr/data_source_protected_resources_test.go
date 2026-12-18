package hbr_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/hbr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const hbrCpfsSharedFixtureName = "shared-hbr-cpfs"

func TestUnitHbrCpfsSharedFixtureNotSweepable(t *testing.T) {
	for _, prefix := range []string{"tf-testAcc", "tf_testAcc"} {
		if strings.HasPrefix(strings.ToLower(hbrCpfsSharedFixtureName), strings.ToLower(prefix)) {
			t.Errorf("shared fixture description %q matches NAS sweeper prefix %q", hbrCpfsSharedFixtureName, prefix)
		}
	}
	for name, config := range map[string]string{
		"resources": testAccHbrProtectedResourcesDataSourceDependence(),
		"snapshots": testAccHbrProtectedResourceSnapshotsDataSourceDependence(),
	} {
		if !strings.Contains(config, fmt.Sprintf(`description_regex = "^%s$"`, hbrCpfsSharedFixtureName)) {
			t.Errorf("%s dependence does not use the shared fixture description", name)
		}
	}
}

// The bmcpfs file system and its policy binding are pre-provisioned test fixtures.
func TestAccAliCloudHbrProtectedResourcesDataSource(t *testing.T) {
	dataSourceId := "data.alicloud_hbr_protected_resources.default"
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []tfconfig.Region{"cn-beijing"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccHbrProtectedResourcesDataSourceConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "source_type", "CPFS"),
					resource.TestCheckResourceAttr(dataSourceId, "resources.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "resources.0.source_type", "CPFS"),
					resource.TestCheckResourceAttrPair(dataSourceId, "resources.0.resource_id", "data.alicloud_nas_file_systems.cpfs", "systems.0.id"),
					resource.TestMatchResourceAttr(dataSourceId, "resources.0.protected_resource_id", regexp.MustCompile("^pr-")),
					resource.TestCheckResourceAttr(dataSourceId, "resources.0.snapshot_count", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "resources.0.backup_plan_count", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "total_count", "1"),
					resource.TestCheckResourceAttrSet(dataSourceId, "id"),
				),
			},
			{
				Config: testAccHbrProtectedResourcesDataSourceConfigNoMatch(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "resources.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "total_count", "0"),
				),
			},
			{
				Config: testAccHbrProtectedResourcesDataSourceConfigHasSnapshot(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "resources.#", "1"),
					resource.TestCheckResourceAttrSet("data.alicloud_hbr_protected_resources.filtered", "id"),
					resource.TestCheckResourceAttr("data.alicloud_hbr_protected_resources.filtered", "resources.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_hbr_protected_resources.filtered", "resources.0.snapshot_count", "1"),
					resource.TestCheckResourceAttr("data.alicloud_hbr_protected_resources.filtered", "resources.0.backup_plan_count", "1"),
					resource.TestCheckResourceAttrPair("data.alicloud_hbr_protected_resources.filtered", "resources.0.protected_resource_id", dataSourceId, "resources.0.protected_resource_id"),
				),
			},
			{
				Config: testAccHbrProtectedResourcesDataSourceConfigHasNoSnapshot(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "resources.#", "1"),
					resource.TestCheckResourceAttrSet("data.alicloud_hbr_protected_resources.filtered", "id"),
					resource.TestCheckResourceAttr("data.alicloud_hbr_protected_resources.filtered", "resources.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_hbr_protected_resources.filtered", "total_count", "0"),
				),
			},
		},
	})
}

func testAccHbrProtectedResourcesDataSourceDependence() string {
	return fmt.Sprintf(`
data "alicloud_nas_file_systems" "cpfs" {
  description_regex = "^%s$"
}
`, hbrCpfsSharedFixtureName)
}

func testAccHbrProtectedResourcesDataSourceConfig() string {
	return testAccHbrProtectedResourcesDataSourceDependence() + `
data "alicloud_hbr_protected_resources" "default" {
  source_type = "CPFS"
  resource_id = data.alicloud_nas_file_systems.cpfs.systems.0.id
}
`
}

func testAccHbrProtectedResourcesDataSourceConfigNoMatch() string {
	return testAccHbrProtectedResourcesDataSourceDependence() + `
data "alicloud_hbr_protected_resources" "default" {
  source_type = "CPFS"
  resource_id = "bmcpfs-not-exist-placeholder"
}
`
}

func testAccHbrProtectedResourcesDataSourceConfigHasSnapshot() string {
	return testAccHbrProtectedResourcesDataSourceConfig() + `
data "alicloud_hbr_protected_resources" "filtered" {
  source_type  = "CPFS"
  resource_id  = data.alicloud_nas_file_systems.cpfs.systems.0.id
  has_snapshot = true
}
`
}

func testAccHbrProtectedResourcesDataSourceConfigHasNoSnapshot() string {
	return testAccHbrProtectedResourcesDataSourceConfig() + `
data "alicloud_hbr_protected_resources" "filtered" {
  source_type  = "CPFS"
  resource_id  = data.alicloud_nas_file_systems.cpfs.systems.0.id
  has_snapshot = false
}
`
}

func TestUnitHbrProtectedResourcesReadPaginationAndInt64(t *testing.T) {
	var requests int32
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		call := int(atomic.AddInt32(&requests, 1))
		if got := r.Form.Get("Action"); got != "ListProtectedResources" {
			t.Errorf("Action = %q", got)
		}
		if got := r.Form.Get("MaxResults"); got != "50" {
			t.Errorf("MaxResults = %q", got)
		}
		if got := r.Form.Get("SourceType"); got != "CPFS" {
			t.Errorf("SourceType = %q, want CPFS", got)
		}
		switch call {
		case 1:
			if got := r.Form.Get("NextToken"); got != "" {
				t.Errorf("first NextToken = %q", got)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"ProtectedResources": []map[string]interface{}{{"ProtectedResourceId": "pr-1", "SourceType": "CPFS", "ResourceOwnerId": int64(9007199254740993)}},
				"NextToken":          "page-2", "TotalCount": 2,
			})
		case 2:
			if got := r.Form.Get("NextToken"); got != "page-2" {
				t.Errorf("second NextToken = %q", got)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"ProtectedResources": []map[string]interface{}{{"ProtectedResourceId": "pr-2", "SourceType": "CPFS"}},
				"TotalCount":         2,
			})
		default:
			t.Errorf("unexpected request %d", call)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ProtectedResources": []interface{}{}})
		}
	})

	response := readHbrDataSource(t, context.Background(), hbr.NewProtectedResourcesDataSource, client, map[string]tftypes.Value{
		"source_type": tftypes.NewValue(tftypes.String, "CPFS"),
		"timeouts":    hbrTimeoutsValue("1m"),
	}, false)
	if response.Diagnostics.HasError() {
		t.Fatalf("read diagnostics: %s", hbrDiagnosticsText(response))
	}
	resources := hbrStateList(t, response, "resources").Elements()
	if len(resources) != 2 {
		t.Fatalf("resources length = %d, want 2", len(resources))
	}
	first := resources[0].(types.Object).Attributes()
	if got := first["protected_resource_id"].(types.String).ValueString(); got != "pr-1" {
		t.Fatalf("first protected_resource_id = %q, want pr-1", got)
	}
	second := resources[1].(types.Object).Attributes()
	if got := second["protected_resource_id"].(types.String).ValueString(); got != "pr-2" {
		t.Fatalf("second protected_resource_id = %q, want pr-2", got)
	}
	if got := first["resource_owner_id"].(types.Int64).ValueInt64(); got != 9007199254740993 {
		t.Fatalf("ResourceOwnerId = %d, want exact int64 above 2^53", got)
	}
	var total types.Int64
	if diags := response.State.GetAttribute(context.Background(), path.Root("total_count"), &total); diags.HasError() {
		t.Fatalf("read total_count: %v", diags)
	}
	if total.ValueInt64() != 2 {
		t.Fatalf("total_count = %d, want 2", total.ValueInt64())
	}
	var readTimeout types.String
	if diags := response.State.GetAttribute(context.Background(), path.Root("timeouts").AtName("read"), &readTimeout); diags.HasError() {
		t.Fatalf("read timeouts: %v", diags)
	}
	if readTimeout.ValueString() != "1m" {
		t.Fatalf("timeouts.read = %q, want 1m", readTimeout.ValueString())
	}
	if got := atomic.LoadInt32(&requests); got != 2 {
		t.Fatalf("requests = %d, want 2", got)
	}
}

func TestUnitHbrProtectedResourcesReadRejectsMalformedPage(t *testing.T) {
	tests := map[string]struct {
		body map[string]interface{}
		want string
	}{
		"next token": {
			body: map[string]interface{}{"ProtectedResources": []interface{}{}, "NextToken": float64(1)},
			want: "NextToken",
		},
		"collection": {
			body: map[string]interface{}{"ProtectedResources": "not-an-array"},
			want: "ProtectedResources with type",
		},
		"element": {
			body: map[string]interface{}{"ProtectedResources": []interface{}{"not-an-object"}},
			want: "ProtectedResources[0]",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(test.body)
			})
			response := readHbrDataSource(t, context.Background(), hbr.NewProtectedResourcesDataSource, client, map[string]tftypes.Value{
				"source_type": tftypes.NewValue(tftypes.String, "CPFS"),
			}, false)
			if !response.Diagnostics.HasError() {
				t.Fatal("expected malformed page diagnostics")
			}
			if got := hbrDiagnosticsText(response); !strings.Contains(got, test.want) {
				t.Fatalf("diagnostics %q do not contain %q", got, test.want)
			}
			if !response.State.Raw.IsNull() {
				t.Fatal("state was written for a malformed page")
			}
		})
	}
}

func TestUnitHbrProtectedResourcesReadHandlesUnknownConfig(t *testing.T) {
	var requests int32
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		t.Error("unknown configuration must not send a request")
	})
	configs := map[string]map[string]tftypes.Value{
		"source_type": {
			"source_type": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		},
		"resource_id": {
			"resource_id": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		},
		"has_snapshot": {
			"has_snapshot": tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue),
		},
	}
	for name, config := range configs {
		t.Run(name+" defers", func(t *testing.T) {
			response := readHbrDataSource(t, context.Background(), hbr.NewProtectedResourcesDataSource, client, config, true)
			if response.Diagnostics.HasError() {
				t.Fatalf("defer diagnostics: %s", hbrDiagnosticsText(response))
			}
			if response.Deferred == nil || response.Deferred.Reason != datasource.DeferredReasonDataSourceConfigUnknown {
				t.Fatalf("deferred = %#v", response.Deferred)
			}
			if !response.State.Raw.IsNull() {
				t.Fatal("state was written")
			}
		})
		t.Run(name+" rejects", func(t *testing.T) {
			response := readHbrDataSource(t, context.Background(), hbr.NewProtectedResourcesDataSource, client, config, false)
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

func TestUnitHbrProtectedResourcesReadDefaultTimeout(t *testing.T) {
	var requests int32
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"ProtectedResources": []map[string]interface{}{{"ProtectedResourceId": "pr-default", "SourceType": "CPFS"}},
		})
	})
	response := readHbrDataSource(t, context.Background(), hbr.NewProtectedResourcesDataSource, client, map[string]tftypes.Value{
		"source_type": tftypes.NewValue(tftypes.String, "CPFS"),
	}, false)
	if response.Diagnostics.HasError() {
		t.Fatalf("default timeout read failed: %s", hbrDiagnosticsText(response))
	}
	if got := atomic.LoadInt32(&requests); got != 1 {
		t.Fatalf("requests = %d, want 1", got)
	}
	if got := len(hbrStateList(t, response, "resources").Elements()); got != 1 {
		t.Fatalf("resources length = %d, want 1", got)
	}
}

func TestUnitHbrProtectedResourcesReadTimeoutAcrossPages(t *testing.T) {
	var requests int32
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		call := int(atomic.AddInt32(&requests, 1))
		time.Sleep(150 * time.Millisecond)
		response := map[string]interface{}{
			"ProtectedResources": []map[string]interface{}{{"ProtectedResourceId": "pr-1"}},
		}
		if call == 1 {
			response["NextToken"] = "page-2"
		}
		_ = json.NewEncoder(w).Encode(response)
	})
	started := time.Now()
	response := readHbrDataSource(t, context.Background(), hbr.NewProtectedResourcesDataSource, client, map[string]tftypes.Value{
		"source_type": tftypes.NewValue(tftypes.String, "CPFS"),
		"timeouts":    hbrTimeoutsValue("200ms"),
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
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("read exceeded shared timeout budget: %s", elapsed)
	}
}
