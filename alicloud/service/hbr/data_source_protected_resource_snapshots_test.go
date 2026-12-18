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

// The bmcpfs file system and its policy binding are pre-provisioned test fixtures.
func TestAccAliCloudHbrProtectedResourceSnapshotsDataSource(t *testing.T) {
	dataSourceId := "data.alicloud_hbr_protected_resource_snapshots.default"
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []tfconfig.Region{"cn-beijing"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      testAccHbrProtectedResourceSnapshotsDataSourceConfigMissingSourceType(),
				ExpectError: regexp.MustCompile("Missing required argument"),
			},
			{
				Config:      testAccHbrProtectedResourceSnapshotsDataSourceConfigMissingProtectedResource(),
				ExpectError: regexp.MustCompile("Missing required argument"),
			},
			{
				Config:      testAccHbrProtectedResourceSnapshotsDataSourceConfigInvalidSourceType(),
				ExpectError: regexp.MustCompile("value must be one of"),
			},
			{
				Config: testAccHbrProtectedResourceSnapshotsDataSourceConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "source_type", "CPFS"),
					resource.TestCheckResourceAttrSet(dataSourceId, "protected_resource_id"),
					resource.TestCheckResourceAttrPair(dataSourceId, "vault_id", "data.alicloud_hbr_vaults.fixture", "vaults.0.id"),
					resource.TestCheckResourceAttrPair(dataSourceId, "snapshots.#", dataSourceId, "ids.#"),
					resource.TestCheckResourceAttrSet(dataSourceId, "snapshots.0.snapshot_id"),
					resource.TestCheckResourceAttr(dataSourceId, "snapshots.0.source_type", "CPFS"),
					resource.TestCheckResourceAttrSet(dataSourceId, "snapshots.0.snapshot_hash"),
					resource.TestCheckResourceAttrPair(dataSourceId, "snapshots.0.vault_id", "data.alicloud_hbr_vaults.fixture", "vaults.0.id"),
					resource.TestCheckResourceAttr(dataSourceId, "snapshots.0.status", "COMPLETE"),
					resource.TestCheckResourceAttrSet(dataSourceId, "id"),
				),
			},
			{
				Config: testAccHbrProtectedResourceSnapshotsDataSourceConfigPositiveIds(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "snapshots.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(dataSourceId, "snapshots.0.snapshot_id", "data.alicloud_hbr_protected_resource_snapshots.all", "snapshots.0.snapshot_id"),
					resource.TestCheckResourceAttrPair(dataSourceId, "ids.0", "data.alicloud_hbr_protected_resource_snapshots.all", "snapshots.0.snapshot_id"),
				),
			},
			{
				Config: testAccHbrProtectedResourceSnapshotsDataSourceConfigIds(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "snapshots.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.0", "s-not-exist-placeholder"),
				),
			},
			{
				Config: testAccHbrProtectedResourceSnapshotsDataSourceConfigEmptyIds(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(dataSourceId, "protected_resource_id"),
					resource.TestCheckResourceAttr(dataSourceId, "snapshots.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "0"),
				),
			},
		},
	})
}

func testAccHbrProtectedResourceSnapshotsDataSourceDependence() string {
	return fmt.Sprintf(`
data "alicloud_nas_file_systems" "cpfs" {
  description_regex = "^%s$"
}

data "alicloud_hbr_protected_resources" "default" {
  source_type = "CPFS"
  resource_id = data.alicloud_nas_file_systems.cpfs.systems.0.id
}

data "alicloud_hbr_vaults" "fixture" {
  name_regex = "^%s$"
}
`, hbrCpfsSharedFixtureName, hbrCpfsSharedFixtureName)
}

func testAccHbrProtectedResourceSnapshotsDataSourceConfig() string {
	return testAccHbrProtectedResourceSnapshotsDataSourceDependence() + `
data "alicloud_hbr_protected_resource_snapshots" "default" {
  source_type           = "CPFS"
  protected_resource_id = data.alicloud_hbr_protected_resources.default.resources.0.protected_resource_id
  vault_id              = data.alicloud_hbr_vaults.fixture.vaults.0.id
}
`
}

func testAccHbrProtectedResourceSnapshotsDataSourceConfigPositiveIds() string {
	return testAccHbrProtectedResourceSnapshotsDataSourceDependence() + `
data "alicloud_hbr_protected_resource_snapshots" "all" {
  source_type           = "CPFS"
  protected_resource_id = data.alicloud_hbr_protected_resources.default.resources.0.protected_resource_id
  vault_id              = data.alicloud_hbr_vaults.fixture.vaults.0.id
}

data "alicloud_hbr_protected_resource_snapshots" "default" {
  source_type           = "CPFS"
  protected_resource_id = data.alicloud_hbr_protected_resources.default.resources.0.protected_resource_id
  vault_id              = data.alicloud_hbr_vaults.fixture.vaults.0.id
  ids                   = [data.alicloud_hbr_protected_resource_snapshots.all.snapshots.0.snapshot_id]
}
`
}

func testAccHbrProtectedResourceSnapshotsDataSourceConfigIds() string {
	return testAccHbrProtectedResourceSnapshotsDataSourceDependence() + `
data "alicloud_hbr_protected_resource_snapshots" "default" {
  source_type           = "CPFS"
  protected_resource_id = data.alicloud_hbr_protected_resources.default.resources.0.protected_resource_id
  ids                   = ["s-not-exist-placeholder"]
}
`
}

func testAccHbrProtectedResourceSnapshotsDataSourceConfigEmptyIds() string {
	return testAccHbrProtectedResourceSnapshotsDataSourceDependence() + `
data "alicloud_hbr_protected_resource_snapshots" "default" {
  source_type           = "CPFS"
  protected_resource_id = data.alicloud_hbr_protected_resources.default.resources.0.protected_resource_id
  ids                   = []
}
`
}

func testAccHbrProtectedResourceSnapshotsDataSourceConfigMissingSourceType() string {
	return `
data "alicloud_hbr_protected_resource_snapshots" "default" {
  protected_resource_id = "pr-placeholder"
}
`
}

func testAccHbrProtectedResourceSnapshotsDataSourceConfigMissingProtectedResource() string {
	return `
data "alicloud_hbr_protected_resource_snapshots" "default" {
  source_type = "CPFS"
}
`
}

func testAccHbrProtectedResourceSnapshotsDataSourceConfigInvalidSourceType() string {
	return `
data "alicloud_hbr_protected_resource_snapshots" "default" {
  source_type           = "NOT_A_TYPE"
  protected_resource_id = "pr-placeholder"
}
`
}

func TestUnitHbrSnapshotsReadPaginationAndMapping(t *testing.T) {
	var requests int32
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		call := int(atomic.AddInt32(&requests, 1))
		for key, want := range map[string]string{
			"Action": "ListSnapshots", "MaxResults": "50", "SourceType": "CPFS",
			"ProtectedResourceId": "pr-1", "VaultId": "v-1",
		} {
			if got := r.Form.Get(key); got != want {
				t.Errorf("%s = %q, want %q", key, got, want)
			}
		}
		switch call {
		case 1:
			if got := r.Form.Get("NextToken"); got != "" {
				t.Errorf("first NextToken = %q", got)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"Snapshots": []map[string]interface{}{{
					"SnapshotId": "s-1", "SnapshotHash": "hash-abc", "VaultId": "v-1", "SourceType": "CPFS",
					"Status": "COMPLETE", "BackupType": "COMPLETE", "CreateTime": float64(1700000000),
					"CompleteTime": json.Number("1700000100"), "Retention": "30", "Path": "/",
					"Paths": []interface{}{"/", "/data"}, "ActualBytes": int64(9007199254740993),
					"ActualItems": 1.5, "ItemsDone": "not-a-number", "ProtectedDataSize": float64(1024),
				}}, "NextToken": "page-2",
			})
		case 2:
			if got := r.Form.Get("NextToken"); got != "page-2" {
				t.Errorf("second NextToken = %q", got)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"Snapshots": []map[string]interface{}{{"SnapshotId": "s-2"}},
			})
		default:
			t.Errorf("unexpected request %d", call)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Snapshots": []interface{}{}})
		}
	})

	response := readHbrDataSource(t, context.Background(), hbr.NewProtectedResourceSnapshotsDataSource, client, map[string]tftypes.Value{
		"source_type":           tftypes.NewValue(tftypes.String, "CPFS"),
		"protected_resource_id": tftypes.NewValue(tftypes.String, "pr-1"),
		"vault_id":              tftypes.NewValue(tftypes.String, "v-1"),
		"timeouts":              hbrTimeoutsValue("1m"),
	}, false)
	if response.Diagnostics.HasError() {
		t.Fatalf("read diagnostics: %s", hbrDiagnosticsText(response))
	}
	snapshots := hbrStateList(t, response, "snapshots").Elements()
	if len(snapshots) != 2 {
		t.Fatalf("snapshots length = %d, want 2", len(snapshots))
	}
	first := snapshots[0].(types.Object).Attributes()
	if got := first["actual_bytes"].(types.Int64).ValueInt64(); got != 9007199254740993 {
		t.Fatalf("ActualBytes = %d, want exact int64 above 2^53", got)
	}
	if got := first["create_time"].(types.Int64).ValueInt64(); got != 1700000000 {
		t.Fatalf("CreateTime = %d", got)
	}
	if got := first["protected_data_size"].(types.Int64).ValueInt64(); got != 1024 {
		t.Fatalf("ProtectedDataSize = %d", got)
	}
	if got := first["complete_time"].(types.Int64).ValueInt64(); got != 1700000100 {
		t.Fatalf("CompleteTime = %d", got)
	}
	if got := first["retention"].(types.Int64).ValueInt64(); got != 30 {
		t.Fatalf("Retention = %d", got)
	}
	if got := first["paths"].(types.List).Elements(); len(got) != 2 {
		t.Fatalf("Paths = %v", got)
	}
	if !first["actual_items"].(types.Int64).IsNull() {
		t.Fatal("ActualItems should be null for a fractional value")
	}
	if !first["items_done"].(types.Int64).IsNull() {
		t.Fatal("ItemsDone should be null for a non-numeric value")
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

func TestUnitHbrSnapshotsReadRejectsMalformedPage(t *testing.T) {
	tests := map[string]struct {
		body map[string]interface{}
		want string
	}{
		"next token": {
			body: map[string]interface{}{"Snapshots": []interface{}{}, "NextToken": float64(1)},
			want: "NextToken",
		},
		"collection": {
			body: map[string]interface{}{"Snapshots": "not-an-array"},
			want: "Snapshots with type",
		},
		"element": {
			body: map[string]interface{}{"Snapshots": []interface{}{"not-an-object"}},
			want: "Snapshots[0]",
		},
		"nested paths": {
			body: map[string]interface{}{"Snapshots": []interface{}{map[string]interface{}{"SnapshotId": "s-1", "Paths": "not-an-array"}}},
			want: "Paths with type",
		},
		"nested path element": {
			body: map[string]interface{}{"Snapshots": []interface{}{map[string]interface{}{"SnapshotId": "s-1", "Paths": []interface{}{"/", float64(1)}}}},
			want: "Paths[1]",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(test.body)
			})
			response := readHbrDataSource(t, context.Background(), hbr.NewProtectedResourceSnapshotsDataSource, client, map[string]tftypes.Value{
				"source_type":           tftypes.NewValue(tftypes.String, "CPFS"),
				"protected_resource_id": tftypes.NewValue(tftypes.String, "pr-1"),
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

func TestUnitHbrSnapshotsReadHandlesUnknownConfig(t *testing.T) {
	var requests int32
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		t.Error("unknown configuration must not send a request")
	})
	known := map[string]tftypes.Value{
		"source_type":           tftypes.NewValue(tftypes.String, "CPFS"),
		"protected_resource_id": tftypes.NewValue(tftypes.String, "pr-1"),
	}
	configs := map[string]map[string]tftypes.Value{
		"source_type": {
			"source_type": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		},
		"protected_resource_id": {
			"protected_resource_id": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		},
		"vault_id": {
			"source_type":           known["source_type"],
			"protected_resource_id": known["protected_resource_id"],
			"vault_id":              tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		},
		"ids": {
			"source_type":           known["source_type"],
			"protected_resource_id": known["protected_resource_id"],
			"ids":                   tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, tftypes.UnknownValue),
		},
		"ids element": {
			"source_type":           known["source_type"],
			"protected_resource_id": known["protected_resource_id"],
			"ids": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
				tftypes.NewValue(tftypes.String, "s-known"),
				tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			}),
		},
	}
	for name, config := range configs {
		t.Run(name+" defers", func(t *testing.T) {
			response := readHbrDataSource(t, context.Background(), hbr.NewProtectedResourceSnapshotsDataSource, client, config, true)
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
			response := readHbrDataSource(t, context.Background(), hbr.NewProtectedResourceSnapshotsDataSource, client, config, false)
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

func TestUnitHbrSnapshotsReadDefaultTimeout(t *testing.T) {
	var requests int32
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"Snapshots": []map[string]interface{}{{"SnapshotId": "s-default"}},
		})
	})
	response := readHbrDataSource(t, context.Background(), hbr.NewProtectedResourceSnapshotsDataSource, client, map[string]tftypes.Value{
		"source_type":           tftypes.NewValue(tftypes.String, "CPFS"),
		"protected_resource_id": tftypes.NewValue(tftypes.String, "pr-1"),
	}, false)
	if response.Diagnostics.HasError() {
		t.Fatalf("default timeout read failed: %s", hbrDiagnosticsText(response))
	}
	if got := atomic.LoadInt32(&requests); got != 1 {
		t.Fatalf("requests = %d, want 1", got)
	}
	if got := len(hbrStateList(t, response, "snapshots").Elements()); got != 1 {
		t.Fatalf("snapshots length = %d, want 1", got)
	}
}

func TestUnitHbrSnapshotsReadTimeoutAcrossPages(t *testing.T) {
	var requests int32
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		call := int(atomic.AddInt32(&requests, 1))
		time.Sleep(150 * time.Millisecond)
		response := map[string]interface{}{
			"Snapshots": []map[string]interface{}{{"SnapshotId": "s-1"}},
		}
		if call == 1 {
			response["NextToken"] = "page-2"
		}
		_ = json.NewEncoder(w).Encode(response)
	})
	started := time.Now()
	response := readHbrDataSource(t, context.Background(), hbr.NewProtectedResourceSnapshotsDataSource, client, map[string]tftypes.Value{
		"source_type":           tftypes.NewValue(tftypes.String, "CPFS"),
		"protected_resource_id": tftypes.NewValue(tftypes.String, "pr-1"),
		"timeouts":              hbrTimeoutsValue("200ms"),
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
