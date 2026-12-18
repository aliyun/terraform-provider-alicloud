package hbr_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/hbr"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

func TestAccAliCloudHbrRestoreJobsDataSource(t *testing.T) {
	rand := tfacctest.RandIntRange(1000000, 9999999)

	ecsBackupConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudHbrRestoreJobSourceConfig(rand, map[string]string{
			"restore_type":       `"ECS_FILE"`,
			"vault_id":           `["${data.alicloud_hbr_ecs_backup_plans.default.plans.0.vault_id}"]`,
			"target_instance_id": `["${data.alicloud_hbr_ecs_backup_plans.default.plans.0.instance_id}"]`,
		}),
		FakeConfig: testAccCheckAlicloudHbrRestoreJobSourceConfig(rand, map[string]string{
			"restore_type":       `"ECS_FILE"`,
			"vault_id":           `["${data.alicloud_hbr_ecs_backup_plans.default.plans.0.vault_id}_fake"]`,
			"target_instance_id": `["${data.alicloud_hbr_ecs_backup_plans.default.plans.0.instance_id}_fake"]`,
		}),
	}

	ossBackupConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudHbrRestoreJobSourceConfig(rand, map[string]string{
			"restore_type":  `"OSS"`,
			"vault_id":      `["${data.alicloud_hbr_oss_backup_plans.default.plans.0.vault_id}"]`,
			"target_bucket": `["${data.alicloud_hbr_oss_backup_plans.default.plans.0.bucket}"]`,
		}),
		FakeConfig: testAccCheckAlicloudHbrRestoreJobSourceConfig(rand, map[string]string{
			"restore_type":  `"OSS"`,
			"vault_id":      `["${data.alicloud_hbr_oss_backup_plans.default.plans.0.vault_id}_fake"]`,
			"target_bucket": `["${data.alicloud_hbr_oss_backup_plans.default.plans.0.bucket}_fake"]`,
		}),
	}

	nasBackupConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudHbrRestoreJobSourceConfig(rand, map[string]string{
			"restore_type":          `"NAS"`,
			"vault_id":              `["${data.alicloud_hbr_nas_backup_plans.default.plans.0.vault_id}"]`,
			"target_file_system_id": `["${data.alicloud_hbr_nas_backup_plans.default.plans.0.file_system_id}"]`,
		}),
		FakeConfig: testAccCheckAlicloudHbrRestoreJobSourceConfig(rand, map[string]string{
			"restore_type":          `"NAS"`,
			"vault_id":              `["${data.alicloud_hbr_nas_backup_plans.default.plans.0.vault_id}_fake"]`,
			"target_file_system_id": `["${data.alicloud_hbr_nas_backup_plans.default.plans.0.file_system_id}_fake"]`,
		}),
	}

	statusBackupConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudHbrRestoreJobSourceConfig(rand, map[string]string{
			"restore_type":       `"ECS_FILE"`,
			"vault_id":           `["${data.alicloud_hbr_ecs_backup_plans.default.plans.0.vault_id}"]`,
			"target_instance_id": `["${data.alicloud_hbr_ecs_backup_plans.default.plans.0.instance_id}"]`,
			"status":             `"COMPLETE"`,
		}),
		FakeConfig: testAccCheckAlicloudHbrRestoreJobSourceConfig(rand, map[string]string{
			"restore_type":       `"ECS_FILE"`,
			"vault_id":           `["${data.alicloud_hbr_ecs_backup_plans.default.plans.0.vault_id}_fake"]`,
			"target_instance_id": `["${data.alicloud_hbr_ecs_backup_plans.default.plans.0.instance_id}_fake"]`,
			"status":             `"CANCELING"`,
		}),
	}

	restoreBackupConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudHbrRestoreJobSourceConfig(rand, map[string]string{
			"restore_type": `"NAS"`,
			"restore_id":   `[split(":", alicloud_hbr_restore_job.default.id)[0]]`,
		}),
		FakeConfig: testAccCheckAlicloudHbrRestoreJobSourceConfig(rand, map[string]string{
			"restore_type": `"NAS"`,
			"restore_id":   `["fakeId"]`,
		}),
	}

	preCheck := func() {
		acctest.PreCheckWithRegions(t, true, config.HbrSupportRegions)
	}
	HbrRestoreJobCheckInfo.DataSourceTestCheckWithPreCheck(t, rand, preCheck, ecsBackupConf, ossBackupConf, nasBackupConf, statusBackupConf, restoreBackupConf)
}

func testAccCheckAlicloudHbrRestoreJobSourceConfig(rand int, attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}
	config := fmt.Sprintf(`
variable "name" {
	default = "tf-testAcc%d"
}

data "alicloud_hbr_ecs_backup_plans" "default" {
}

data "alicloud_hbr_oss_backup_plans" "default" {
}

data "alicloud_hbr_nas_backup_plans" "default" {
}

data "alicloud_hbr_snapshots" "nas_snapshots" {
    source_type     = "NAS"
    vault_id        =  data.alicloud_hbr_nas_backup_plans.default.plans.0.vault_id
    file_system_id  =  data.alicloud_hbr_nas_backup_plans.default.plans.0.file_system_id
    create_time     =  data.alicloud_hbr_nas_backup_plans.default.plans.0.create_time
}

resource "alicloud_hbr_restore_job" "default" {
    snapshot_hash =         data.alicloud_hbr_snapshots.nas_snapshots.snapshots.0.snapshot_hash
    vault_id =              data.alicloud_hbr_nas_backup_plans.default.plans.0.vault_id
    source_type =          "NAS"
    restore_type =         "NAS"
    snapshot_id =           data.alicloud_hbr_snapshots.nas_snapshots.snapshots.0.snapshot_id
    target_file_system_id = data.alicloud_hbr_nas_backup_plans.default.plans.0.file_system_id
    target_create_time =    data.alicloud_hbr_nas_backup_plans.default.plans.0.create_time
    target_path =           "/"
    options = <<EOF
    {"includes":[], "excludes":[]}
    EOF
}

data "alicloud_hbr_restore_jobs" "default" {
%s
}
`, rand, strings.Join(pairs, "\n   "))
	return config
}

var existHbrRestoreJobMapFunc = func(rand int) map[string]string {
	return map[string]string{
		"jobs.#": acctest.CHECKSET,
	}
}

var fakeHbrRestoreJobMapFunc = func(rand int) map[string]string {
	return map[string]string{
		"jobs.#": "0",
	}
}

var HbrRestoreJobCheckInfo = acctest.DataSourceAttr{
	ResourceId:   "data.alicloud_hbr_restore_jobs.default",
	ExistMapFunc: existHbrRestoreJobMapFunc,
	FakeMapFunc:  fakeHbrRestoreJobMapFunc,
}

func hbrRestoreJobsDataSourceTestItem(id string, status interface{}) map[string]interface{} {
	item := map[string]interface{}{
		"RestoreId":          id,
		"RestoreType":        "ECS_FILE",
		"ActualBytes":        "1",
		"ActualItems":        "1",
		"BytesDone":          "1",
		"BytesTotal":         "1",
		"CompleteTime":       "1554347313",
		"CreatedTime":        "1554347313",
		"ErrorFile":          "",
		"ErrorMessage":       "",
		"ExpireTime":         "1554347313",
		"ItemsDone":          "1",
		"ItemsTotal":         "1",
		"Options":            "{}",
		"ParentId":           "",
		"Progress":           100,
		"SnapshotHash":       "hash",
		"SnapshotId":         "snapshot",
		"SourceType":         "ECS_FILE",
		"StartTime":          "1554347313",
		"TargetBucket":       "",
		"TargetClientId":     "client",
		"TargetCreateTime":   "1554347313",
		"TargetDataSourceId": "",
		"TargetFileSystemId": "",
		"TargetInstanceId":   "i-123",
		"TargetPath":         "/",
		"TargetPrefix":       "",
		"UpdatedTime":        "1554347313",
		"VaultId":            "vault",
	}
	if status != nil {
		item["Status"] = status
	}
	return item
}

func TestUnitAliCloudHbrRestoreJobsDataSourceResponseParsing(t *testing.T) {
	nonStringStatusItem := hbrRestoreJobsDataSourceTestItem("rj-numeric-status", 12345)

	testCases := []struct {
		name         string
		status       string
		restoreJob   interface{}
		wantErr      string
		wantJobCount int
		wantJobIDs   []string
	}{
		{
			name:         "normal response filters by string status",
			status:       "COMPLETE",
			restoreJob:   []interface{}{hbrRestoreJobsDataSourceTestItem("rj-complete", "COMPLETE"), hbrRestoreJobsDataSourceTestItem("rj-running", "RUNNING")},
			wantJobCount: 1,
			wantJobIDs:   []string{"rj-complete"},
		},
		{
			name:         "normal response without status filter keeps all jobs",
			restoreJob:   []interface{}{hbrRestoreJobsDataSourceTestItem("rj-complete", "COMPLETE"), hbrRestoreJobsDataSourceTestItem("rj-running", "RUNNING")},
			wantJobCount: 2,
			wantJobIDs:   []string{"rj-complete", "rj-running"},
		},
		{
			name:         "missing status key does not panic or match status filter",
			status:       "COMPLETE",
			restoreJob:   []interface{}{hbrRestoreJobsDataSourceTestItem("rj-missing-status", nil), hbrRestoreJobsDataSourceTestItem("rj-complete", "COMPLETE")},
			wantJobCount: 1,
			wantJobIDs:   []string{"rj-complete"},
		},
		{
			name:         "non-string status does not panic or match status filter",
			status:       "COMPLETE",
			restoreJob:   []interface{}{nonStringStatusItem, hbrRestoreJobsDataSourceTestItem("rj-complete", "COMPLETE")},
			wantJobCount: 1,
			wantJobIDs:   []string{"rj-complete"},
		},
		{
			name:       "non-array restore job container returns explicit error",
			status:     "COMPLETE",
			restoreJob: map[string]interface{}{"RestoreId": "rj-not-array", "RestoreType": "ECS_FILE", "Status": "COMPLETE"},
			wantErr:    "unexpected type",
		},
		{
			name:       "non-object restore job element returns explicit error",
			status:     "COMPLETE",
			restoreJob: []interface{}{"not-an-object"},
			wantErr:    "unexpected element type",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			response := map[string]interface{}{
				"RequestId": "test-request-id",
				"Success":   true,
				"RestoreJobs": map[string]interface{}{
					"RestoreJob": tc.restoreJob,
				},
			}
			client := newHbrRestoreJobReadTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := json.NewEncoder(w).Encode(response); err != nil {
					t.Errorf("encoding stub response: %v", err)
				}
			})
			raw := map[string]interface{}{"restore_type": "ECS_FILE"}
			if tc.status != "" {
				raw["status"] = tc.status
			}
			d := schema.TestResourceDataRaw(t, hbr.DataSourceRestoreJobs().Schema, raw)
			err := hbr.DataSourceRestoreJobsRead(d, client)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("expected an error containing %q, got nil", tc.wantErr)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected an error containing %q, got %q", tc.wantErr, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := d.Get("jobs.#").(int); got != tc.wantJobCount {
				t.Fatalf("expected %d jobs, got %d", tc.wantJobCount, got)
			}
			if got := d.Get("ids.#").(int); got != len(tc.wantJobIDs) {
				t.Fatalf("expected %d ids, got %d", len(tc.wantJobIDs), got)
			}
			for i, wantID := range tc.wantJobIDs {
				if got := d.Get(fmt.Sprintf("jobs.%d.restore_job_id", i)); got != wantID {
					t.Errorf("jobs.%d.restore_job_id: expected %q, got %q", i, wantID, got)
				}
				wantCompositeID := wantID + ":ECS_FILE"
				if got := d.Get(fmt.Sprintf("ids.%d", i)); got != wantCompositeID {
					t.Errorf("ids.%d: expected %q, got %q", i, wantCompositeID, got)
				}
			}
			if d.Id() == "" {
				t.Error("expected a non-empty resource id")
			}
		})
	}
}

func newHbrRestoreJobReadTestClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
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
	config := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-beijing", AccountType: "test", Protocol: "http",
		Endpoints: new(sync.Map), SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := client.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	config.Endpoints.Store("hbr", endpoint)
	return client
}
