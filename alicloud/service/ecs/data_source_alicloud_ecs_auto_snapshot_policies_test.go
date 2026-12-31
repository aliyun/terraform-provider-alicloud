package ecs_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudEcsAutoSnapshotPolicyDataSource(t *testing.T) {
	acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
	rand := tfacctest.RandIntRange(1000000, 9999999)

	idsConf := dataSourceTestAccConfig{
		existConfig: testAccCheckAlicloudEcsAutoSnapshotPolicySourceConfig(rand, map[string]string{
			"ids": `["${alicloud_ecs_auto_snapshot_policy.default.id}"]`,
		}),
		fakeConfig: testAccCheckAlicloudEcsAutoSnapshotPolicySourceConfig(rand, map[string]string{
			"ids": `["${alicloud_ecs_auto_snapshot_policy.default.id}_fake"]`,
		}),
	}

	allConf := dataSourceTestAccConfig{
		existConfig: testAccCheckAlicloudEcsAutoSnapshotPolicySourceConfig(rand, map[string]string{
			"ids": `["${alicloud_ecs_auto_snapshot_policy.default.id}"]`,
		}),
		fakeConfig: testAccCheckAlicloudEcsAutoSnapshotPolicySourceConfig(rand, map[string]string{
			"ids": `["${alicloud_ecs_auto_snapshot_policy.default.id}_fake"]`,
		}),
	}

	EcsAutoSnapshotPolicyCheckInfo.dataSourceTestCheck(t, rand, idsConf, allConf)
}

var existEcsAutoSnapshotPolicyMapFunc = func(rand int) map[string]string {
	return map[string]string{
		"policies.#":                                 "1",
		"policies.0.status":                          CHECKSET,
		"policies.0.record_total":                    CHECKSET,
		"policies.0.time_points.#":                   CHECKSET,
		"policies.0.volume_nums":                     CHECKSET,
		"policies.0.create_time":                     CHECKSET,
		"policies.0.auto_snapshot_policy_id":         CHECKSET,
		"policies.0.retention_days":                  "-1",
		"policies.0.repeat_weekdays.#":               CHECKSET,
		"policies.0.disk_nums":                       CHECKSET,
		"policies.0.copied_snapshots_retention_days": CHECKSET,
		"policies.0.target_copy_regions.#":           CHECKSET,
		"policies.0.association_type":                "AssociatedWithDisk",
		"policies.0.enable_cross_region_copy":        CHECKSET,
		"policies.0.target_tags.#":                   CHECKSET,
		"policies.0.region_id":                       CHECKSET,
		"policies.0.auto_snapshot_policy_name":       CHECKSET,
		"policies.0.tags.%":                          CHECKSET,
	}
}

var fakeEcsAutoSnapshotPolicyMapFunc = func(rand int) map[string]string {
	return map[string]string{
		"policies.#": "0",
	}
}

var EcsAutoSnapshotPolicyCheckInfo = dataSourceAttr{
	resourceId:   "data.alicloud_ecs_auto_snapshot_policies.default",
	existMapFunc: existEcsAutoSnapshotPolicyMapFunc,
	fakeMapFunc:  fakeEcsAutoSnapshotPolicyMapFunc,
}

func testAccCheckAlicloudEcsAutoSnapshotPolicySourceConfig(rand int, attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}
	config := fmt.Sprintf(`
variable "name" {
	default = "tf-testAccEcsAutoSnapshotPolicy%d"
}


resource "alicloud_ecs_auto_snapshot_policy" "default" {
	name            = var.name
	repeat_weekdays = ["1"]
	retention_days  = -1
	time_points     = ["1"]
}

data "alicloud_ecs_auto_snapshot_policies" "default" {
%s
}
`, rand, strings.Join(pairs, "\n   "))
	return config
}

// TestAccAliCloudECSAutoSnapshotPolicyDataSource covers the ids, name_regex,
// status and tags filters with their no-match cases. It uses the ProtoV5
// provider factories directly so the shared ECS data-source engine stays
// untouched.
func TestAccAliCloudECSAutoSnapshotPolicyDataSource(t *testing.T) {
	acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-asp-%d", rand)
	ds := "data.alicloud_ecs_auto_snapshot_policies.default"

	idArgs := "  ids = [alicloud_ecs_auto_snapshot_policy.default.id]"
	fakeIdArgs := `  ids = ["${alicloud_ecs_auto_snapshot_policy.default.id}-fake"]`

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: dataSourceEcsAutoSnapshotPoliciesConfig(name, idArgs),
				Check:  checkEcsAutoSnapshotPoliciesExist(ds, name),
			},
			{
				Config: dataSourceEcsAutoSnapshotPoliciesConfig(name, fakeIdArgs),
				Check:  checkEcsAutoSnapshotPoliciesEmpty(ds),
			},
			{
				Config: dataSourceEcsAutoSnapshotPoliciesConfig(name, fmt.Sprintf("  name_regex = \"%s\"\n%s", name, idArgs)),
				Check:  checkEcsAutoSnapshotPoliciesExist(ds, name),
			},
			{
				Config: dataSourceEcsAutoSnapshotPoliciesConfig(name, fmt.Sprintf("  name_regex = \"%sfake\"\n%s", name, idArgs)),
				Check:  checkEcsAutoSnapshotPoliciesEmpty(ds),
			},
			{
				Config: dataSourceEcsAutoSnapshotPoliciesConfig(name, "  status = \"Normal\"\n"+idArgs),
				Check:  checkEcsAutoSnapshotPoliciesExist(ds, name),
			},
			{
				Config: dataSourceEcsAutoSnapshotPoliciesConfig(name, "  status = \"Expire\"\n"+idArgs),
				Check:  checkEcsAutoSnapshotPoliciesEmpty(ds),
			},
			{
				Config: dataSourceEcsAutoSnapshotPoliciesConfig(name, "  tags = {\n    Created = \"TF\"\n  }\n"+idArgs),
				Check:  checkEcsAutoSnapshotPoliciesExist(ds, name),
			},
			{
				Config: dataSourceEcsAutoSnapshotPoliciesConfig(name, "  tags = {\n    Created = \"TF-fake\"\n  }\n"+idArgs),
				Check:  checkEcsAutoSnapshotPoliciesEmpty(ds),
			},
		},
	})
}

// TestAccAliCloudECSAutoSnapshotPolicyDataSource_targetTags verifies the
// data-source target-tag output for an instance-tag policy with a non-empty tag.
// This ACC keeps a single tag because the unchanged resource TypeList schema
// persists target_tags in API-returned order, so a multi-tag resource config can
// leave a non-empty follow-up plan. Multi-tag key/value ordering is covered by
// TestUnitAliCloudEcsAutoSnapshotPoliciesTargetTagsOrder.
func TestAccAliCloudECSAutoSnapshotPolicyDataSource_targetTags(t *testing.T) {
	acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-asp-tags-%d", rand)
	tagKey := fmt.Sprintf("tf-testacc-ds-key-%d", rand)
	tagValue := fmt.Sprintf("tf-testacc-ds-value-%d", rand)
	ds := "data.alicloud_ecs_auto_snapshot_policies.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
resource "alicloud_ecs_auto_snapshot_policy" "default" {
  auto_snapshot_policy_name = "%s"
  repeat_weekdays           = ["1"]
  retention_days            = -1
  time_points               = ["1"]
  association_type          = "AssociatedWithInstanceTag"
  target_tags {
    tag_key   = "%s"
    tag_value = "%s"
  }
}

data "alicloud_ecs_auto_snapshot_policies" "default" {
  ids = [alicloud_ecs_auto_snapshot_policy.default.id]
}
`, name, tagKey, tagValue),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ds, "policies.#", "1"),
					resource.TestCheckResourceAttr(ds, "policies.0.name", name),
					resource.TestCheckResourceAttr(ds, "policies.0.auto_snapshot_policy_name", name),
					resource.TestCheckResourceAttr(ds, "policies.0.association_type", "AssociatedWithInstanceTag"),
					resource.TestCheckResourceAttr(ds, "policies.0.record_total", "1"),
					resource.TestCheckResourceAttr(ds, "policies.0.target_tags.#", "1"),
					resource.TestCheckResourceAttr(ds, "policies.0.target_tags.0.tag_key", tagKey),
					resource.TestCheckResourceAttr(ds, "policies.0.target_tags.0.tag_value", tagValue),
				),
			},
		},
	})
}

// TestAccAliCloudECSAutoSnapshotPolicyDataSource_recordTotal proves that
// record_total is the post-filter result count, not the region TotalCount:
// two policies exist, but the ids filter returns one, so record_total is 1.
func TestAccAliCloudECSAutoSnapshotPolicyDataSource_recordTotal(t *testing.T) {
	acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
	rand := tfacctest.RandIntRange(10000, 99999)
	firstName := fmt.Sprintf("tf-testacc-asp-rt-a-%d", rand)
	secondName := fmt.Sprintf("tf-testacc-asp-rt-b-%d", rand)
	ds := "data.alicloud_ecs_auto_snapshot_policies.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
resource "alicloud_ecs_auto_snapshot_policy" "first" {
  auto_snapshot_policy_name = "%s"
  repeat_weekdays           = ["1"]
  retention_days            = -1
  time_points               = ["1"]
}

resource "alicloud_ecs_auto_snapshot_policy" "second" {
  auto_snapshot_policy_name = "%s"
  repeat_weekdays           = ["1"]
  retention_days            = -1
  time_points               = ["1"]
}

data "alicloud_ecs_auto_snapshot_policies" "default" {
  ids = [alicloud_ecs_auto_snapshot_policy.first.id]
}
`, firstName, secondName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ds, "policies.#", "1"),
					resource.TestCheckResourceAttrPair(ds, "policies.0.id", "alicloud_ecs_auto_snapshot_policy.first", "id"),
					resource.TestCheckResourceAttrPair(ds, "policies.0.name", "alicloud_ecs_auto_snapshot_policy.first", "auto_snapshot_policy_name"),
					resource.TestCheckResourceAttr(ds, "policies.0.record_total", "1"),
				),
			},
		},
	})
}

// TestUnitAliCloudEcsAutoSnapshotPoliciesTargetTagsOrder drives the real data
// source Read against a local DescribeAutoSnapshotPolicyEx stub. The response
// returns target tags out of order, including two values for one key, so the
// emitted target_tags must be ordered by tag_key and then tag_value.
func TestUnitAliCloudEcsAutoSnapshotPoliciesTargetTagsOrder(t *testing.T) {
	tests := []struct {
		name       string
		targetTags []interface{}
		wantKeys   []string
		wantValues []string
	}{
		{
			name: "distinct keys are sorted lexicographically",
			targetTags: []interface{}{
				map[string]interface{}{"TagKey": "zeta", "TagValue": "1"},
				map[string]interface{}{"TagKey": "alpha", "TagValue": "2"},
				map[string]interface{}{"TagKey": "middle", "TagValue": "3"},
			},
			wantKeys:   []string{"alpha", "middle", "zeta"},
			wantValues: []string{"2", "3", "1"},
		},
		{
			name: "values of the same key are sorted lexicographically",
			targetTags: []interface{}{
				map[string]interface{}{"TagKey": "shared", "TagValue": "beta"},
				map[string]interface{}{"TagKey": "shared", "TagValue": "alpha"},
				map[string]interface{}{"TagKey": "first", "TagValue": "value"},
			},
			wantKeys:   []string{"first", "shared", "shared"},
			wantValues: []string{"value", "alpha", "beta"},
		},
	}

	dataSource := unitEcsAutoSnapshotPoliciesDataSource(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, dataSource.Schema, map[string]interface{}{})
			if err := dataSource.Read(d, unitEcsAutoSnapshotPoliciesClient(t, tc.targetTags)); err != nil {
				t.Fatalf("data source read failed: %v", err)
			}
			if got := d.Get("policies.#").(int); got != 1 {
				t.Fatalf("policies.# = %d, want 1", got)
			}
			if got := d.Get("policies.0.target_tags.#").(int); got != len(tc.wantKeys) {
				t.Fatalf("policies.0.target_tags.# = %d, want %d", got, len(tc.wantKeys))
			}
			for i := range tc.wantKeys {
				keyAttribute := fmt.Sprintf("policies.0.target_tags.%d.tag_key", i)
				valueAttribute := fmt.Sprintf("policies.0.target_tags.%d.tag_value", i)
				if got := d.Get(keyAttribute).(string); got != tc.wantKeys[i] {
					t.Errorf("%s = %q, want %q", keyAttribute, got, tc.wantKeys[i])
				}
				if got := d.Get(valueAttribute).(string); got != tc.wantValues[i] {
					t.Errorf("%s = %q, want %q", valueAttribute, got, tc.wantValues[i])
				}
			}
		})
	}
}

func unitEcsAutoSnapshotPoliciesDataSource(t *testing.T) *schema.Resource {
	t.Helper()
	for _, dataSource := range ecs.ServicePackage().SDKDataSources {
		if dataSource.TypeName == "alicloud_ecs_auto_snapshot_policies" {
			return dataSource.Factory()
		}
	}
	t.Fatal("alicloud_ecs_auto_snapshot_policies data source is not registered in the ECS service package")
	return nil
}

func unitEcsAutoSnapshotPoliciesClient(t *testing.T, targetTags []interface{}) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		response := map[string]interface{}{
			"RequestId":  "mock-request-id",
			"TotalCount": 1,
			"PageNumber": 1,
			"PageSize":   50,
			"AutoSnapshotPolicies": map[string]interface{}{
				"AutoSnapshotPolicy": []interface{}{
					map[string]interface{}{
						"AutoSnapshotPolicyId":         "asp-unit-target-tags",
						"AutoSnapshotPolicyName":       "asp-unit-name",
						"AssociationType":              "AssociatedWithInstanceTag",
						"CopiedSnapshotsRetentionDays": 0,
						"CreationTime":                 "2026-12-24T00:00Z",
						"DiskNums":                     0,
						"EnableCrossRegionCopy":        false,
						"RegionId":                     "cn-hangzhou",
						"RepeatWeekdays":               `["1"]`,
						"RetentionDays":                -1,
						"Status":                       "Normal",
						"TargetCopyRegions":            `[]`,
						"TimePoints":                   `["1"]`,
						"VolumeNums":                   0,
						"Tags":                         map[string]interface{}{"Tag": []interface{}{}},
						"TargetTags":                   map[string]interface{}{"TargetTag": targetTags},
					},
				},
			},
		}
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("encode stub response: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	client, _ := newLoopbackClient(t, server.URL)
	return client
}

func dataSourceEcsAutoSnapshotPoliciesConfig(name string, dataSourceArgs string) string {
	return fmt.Sprintf(`
resource "alicloud_ecs_auto_snapshot_policy" "default" {
  auto_snapshot_policy_name = "%s"
  repeat_weekdays           = ["1"]
  retention_days            = -1
  time_points               = ["1"]
  tags = {
    Created = "TF"
    For     = "acceptance test"
  }
}

data "alicloud_ecs_auto_snapshot_policies" "default" {
%s
}
`, name, dataSourceArgs)
}

func checkEcsAutoSnapshotPoliciesExist(ds string, name string) resource.TestCheckFunc {
	return resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttr(ds, "ids.#", "1"),
		resource.TestCheckResourceAttrSet(ds, "ids.0"),
		resource.TestCheckResourceAttr(ds, "names.#", "1"),
		resource.TestCheckResourceAttr(ds, "names.0", name),
		resource.TestCheckResourceAttr(ds, "policies.#", "1"),
		resource.TestCheckResourceAttr(ds, "policies.0.name", name),
		resource.TestCheckResourceAttr(ds, "policies.0.auto_snapshot_policy_name", name),
		resource.TestCheckResourceAttr(ds, "policies.0.association_type", "AssociatedWithDisk"),
		resource.TestCheckResourceAttr(ds, "policies.0.record_total", "1"),
		resource.TestCheckResourceAttr(ds, "policies.0.retention_days", "-1"),
		resource.TestCheckResourceAttr(ds, "policies.0.repeat_weekdays.#", "1"),
		resource.TestCheckResourceAttr(ds, "policies.0.time_points.#", "1"),
		resource.TestCheckResourceAttr(ds, "policies.0.target_tags.#", "0"),
		resource.TestCheckResourceAttr(ds, "policies.0.tags.%", "2"),
		resource.TestCheckResourceAttrSet(ds, "policies.0.id"),
		resource.TestCheckResourceAttrSet(ds, "policies.0.auto_snapshot_policy_id"),
		resource.TestCheckResourceAttrSet(ds, "policies.0.create_time"),
		resource.TestCheckResourceAttrSet(ds, "policies.0.region_id"),
	)
}

func checkEcsAutoSnapshotPoliciesEmpty(ds string) resource.TestCheckFunc {
	return resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttr(ds, "ids.#", "0"),
		resource.TestCheckResourceAttr(ds, "names.#", "0"),
		resource.TestCheckResourceAttr(ds, "policies.#", "0"),
	)
}
