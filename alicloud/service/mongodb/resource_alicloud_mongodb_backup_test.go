package mongodb_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/mongodb"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test Mongodb Backup. >>> Resource test cases.
func TestAccAliCloudMongodbBackup_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_mongodb_backup.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudMongodbBackupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return mongodb.NewMongodbServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeMongodbBackup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccmongodb%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudMongodbBackupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_id":          "${alicloud_mongodb_instance.defaultHrZmxC.id}",
					"backup_method":           "Snapshot",
					"backup_retention_period": "7",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_id":          acctest.CHECKSET,
						"backup_method":           "Snapshot",
						"backup_retention_period": "7",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"backup_retention_period"},
			},
		},
	})
}

var AlicloudMongodbBackupMap0 = map[string]string{
	"backup_id":         acctest.CHECKSET,
	"backup_job_id":     acctest.CHECKSET,
	"status":            acctest.CHECKSET,
	"backup_type":       acctest.CHECKSET,
	"backup_mode":       acctest.CHECKSET,
	"backup_size":       acctest.CHECKSET,
	"backup_start_time": acctest.CHECKSET,
	"backup_end_time":   acctest.CHECKSET,
}

func AlicloudMongodbBackupBasicDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "zone_id" {
  default = "cn-shanghai-b"
}

variable "region_id" {
  default = "cn-shanghai"
}

resource "alicloud_vpc" "defaultie35CW" {
  cidr_block = "10.0.0.0/8"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "defaultg0DCAR" {
  vpc_id     = alicloud_vpc.defaultie35CW.id
  zone_id    = var.zone_id
  cidr_block = "10.0.0.0/24"
}

resource "alicloud_mongodb_instance" "defaultHrZmxC" {
  engine_version      = "4.4"
  storage_type        = "cloud_essd1"
  vswitch_id          = alicloud_vswitch.defaultg0DCAR.id
  db_instance_storage = "20"
  vpc_id              = alicloud_vpc.defaultie35CW.id
  db_instance_class   = "mdb.shard.4x.large.d"
  storage_engine      = "WiredTiger"
  network_type        = "VPC"
  zone_id             = var.zone_id
}


`, name)
}

// Test Mongodb Backup. <<< Resource test cases.

func mongodbBackupUnitResource(t *testing.T) *schema.Resource {
	t.Helper()
	for _, registered := range mongodb.ServicePackage().SDKResources {
		if registered.TypeName == "alicloud_mongodb_backup" {
			return registered.Factory()
		}
	}
	t.Fatal("alicloud_mongodb_backup is not registered in the mongodb service package")
	return nil
}

func mongodbBackupUnitClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	cfg := &config.Config{
		AccessKey:            "test-key",
		SecretKey:            "test-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		SkipRegionValidation: true,
	}
	tfClient, err := client.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("dds", endpoint)
	return tfClient
}

func mongodbBackupUnitResponseClient(t *testing.T, wantAction string, statusCode int, body map[string]interface{}) *client.AliyunClient {
	t.Helper()
	return mongodbBackupUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
		if err := req.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			return
		}
		if action := req.Form.Get("Action"); action != wantAction {
			t.Errorf("request Action = %q, want %q", action, wantAction)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		if err := json.NewEncoder(w).Encode(body); err != nil {
			t.Errorf("encode mock response: %v", err)
		}
	})
}

func mongodbBackupUnitState(t *testing.T, res *schema.Resource, id string) *sdktf.InstanceState {
	t.Helper()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"db_instance_id":          "dds-example",
		"backup_method":           "Snapshot",
		"backup_retention_period": 7,
	})
	d.SetId(id)
	return d.State()
}

func mongodbBackupUnitLegacyState(id string) *sdktf.InstanceState {
	attributes := map[string]string{
		"id":                      id,
		"db_instance_id":          "dds-example",
		"backup_method":           "Snapshot",
		"backup_retention_period": "7",
		"backup_id":               "backup-1",
	}
	return &sdktf.InstanceState{ID: id, Attributes: attributes}
}

func TestUnitMongodbBackupReadNotFoundClassification(t *testing.T) {
	const backupID = "dds-example:backup-1"
	for _, tc := range []struct {
		name       string
		statusCode int
		body       map[string]interface{}
		wantErr    bool
		wantGone   bool
	}{
		{
			name:       "bare 404 keeps state and errors",
			statusCode: http.StatusNotFound,
			body:       map[string]interface{}{"RequestId": "test-request-id"},
			wantErr:    true,
		},
		{
			name:       "unrelated error with NotFound message keeps state and errors",
			statusCode: http.StatusForbidden,
			body:       map[string]interface{}{"Code": "Forbidden.RAM", "Message": "backup NotFound detail", "RequestId": "test-request-id"},
			wantErr:    true,
		},
		{
			name:       "business InvalidBackupSet.NotMatched clears state",
			statusCode: http.StatusBadRequest,
			body:       map[string]interface{}{"Code": "InvalidBackupSet.NotMatched", "Message": "The backup set is not matched.", "RequestId": "test-request-id"},
			wantGone:   true,
		},
		{
			name:       "empty backup list clears state",
			statusCode: http.StatusOK,
			body:       map[string]interface{}{"RequestId": "test-request-id", "Backups": map[string]interface{}{"Backup": []interface{}{}}},
			wantGone:   true,
		},
		{
			name:       "instance not found business code clears state",
			statusCode: http.StatusNotFound,
			body:       map[string]interface{}{"Code": "InvalidDBInstanceId.NotFound", "Message": "The DBInstanceId provided does not exist in our records.", "RequestId": "test-request-id"},
			wantGone:   true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := mongodbBackupUnitResource(t)
			tfClient := mongodbBackupUnitResponseClient(t, "DescribeBackups", tc.statusCode, tc.body)
			state, diags := res.RefreshWithoutUpgrade(context.Background(), mongodbBackupUnitState(t, res, backupID), tfClient)
			if diags.HasError() != tc.wantErr {
				t.Fatalf("error=%v, want %v (diags: %v)", diags.HasError(), tc.wantErr, diags)
			}
			if tc.wantGone {
				if state != nil {
					t.Fatalf("expected Read to clear state, got %#v", state)
				}
				return
			}
			if state == nil || state.ID != backupID {
				t.Fatalf("Read must keep the resource ID %q, got %#v", backupID, state)
			}
		})
	}
}

func TestUnitMongodbBackupReadBackfillsLiveBackup(t *testing.T) {
	const backupID = "dds-example:backup-1"
	res := mongodbBackupUnitResource(t)
	tfClient := mongodbBackupUnitResponseClient(t, "DescribeBackups", http.StatusOK, map[string]interface{}{
		"RequestId": "test-request-id",
		"Backups": map[string]interface{}{
			"Backup": []interface{}{map[string]interface{}{
				"BackupId":     "backup-1",
				"BackupStatus": "Success",
				"BackupMethod": "Snapshot",
				"BackupMode":   "Manual",
				"BackupSize":   1024,
				"BackupType":   "FullBackup",
				"BackupJobId":  "job-1",
			}},
		},
	})
	state, diags := res.RefreshWithoutUpgrade(context.Background(), mongodbBackupUnitState(t, res, backupID), tfClient)
	if diags.HasError() {
		t.Fatalf("unexpected Read error: %v", diags)
	}
	if state == nil || state.ID != backupID {
		t.Fatalf("Read must keep the live resource, got %#v", state)
	}
	if got := state.Attributes["backup_id"]; got != "backup-1" {
		t.Fatalf("backup_id = %q, want backup-1", got)
	}
	if got := state.Attributes["status"]; got != "Success" {
		t.Fatalf("status = %q, want Success", got)
	}
	if got := state.Attributes["db_instance_id"]; got != "dds-example" {
		t.Fatalf("db_instance_id = %q, want dds-example", got)
	}
}

func TestUnitMongodbBackupDeleteNotFoundClassification(t *testing.T) {
	const backupID = "dds-example:backup-1"
	for _, tc := range []struct {
		name       string
		statusCode int
		body       map[string]interface{}
		wantErr    bool
	}{
		{
			name:       "bare 404 fails destroy",
			statusCode: http.StatusNotFound,
			body:       map[string]interface{}{"RequestId": "test-request-id"},
			wantErr:    true,
		},
		{
			name:       "unrelated error with NotFound message fails destroy",
			statusCode: http.StatusForbidden,
			body:       map[string]interface{}{"Code": "Forbidden.RAM", "Message": "backup NotFound detail", "RequestId": "test-request-id"},
			wantErr:    true,
		},
		{
			name:       "business BackupSetNotFound converges",
			statusCode: http.StatusNotFound,
			body:       map[string]interface{}{"Code": "BackupSetNotFound", "Message": "The specified backup set is not found.", "RequestId": "test-request-id"},
		},
		{
			name:       "business InvalidBackupSet.NotMatched converges",
			statusCode: http.StatusBadRequest,
			body:       map[string]interface{}{"Code": "InvalidBackupSet.NotMatched", "Message": "The backup set is not matched.", "RequestId": "test-request-id"},
		},
		{
			name:       "business InvalidDBInstanceId.NotFound converges",
			statusCode: http.StatusNotFound,
			body:       map[string]interface{}{"Code": "InvalidDBInstanceId.NotFound", "Message": "The DBInstanceId provided does not exist in our records.", "RequestId": "test-request-id"},
		},
		{
			name:       "business DBS.AliyunInstanceNotFound converges",
			statusCode: http.StatusNotFound,
			body:       map[string]interface{}{"Code": "DBS.AliyunInstanceNotFound", "Message": "instance not found.", "RequestId": "test-request-id"},
		},
		{
			name:       "live backup delete succeeds",
			statusCode: http.StatusOK,
			body:       map[string]interface{}{"RequestId": "test-request-id"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := mongodbBackupUnitResource(t)
			tfClient := mongodbBackupUnitResponseClient(t, "DeleteBackup", tc.statusCode, tc.body)
			applied, diags := res.Apply(context.Background(), mongodbBackupUnitState(t, res, backupID), &sdktf.InstanceDiff{Destroy: true}, tfClient)
			if diags.HasError() != tc.wantErr {
				t.Fatalf("error=%v, want %v (diags: %v)", diags.HasError(), tc.wantErr, diags)
			}
			if tc.wantErr {
				if applied == nil || applied.ID != backupID {
					t.Fatalf("failed destroy must keep the resource ID %q, got %#v", backupID, applied)
				}
				return
			}
			if applied != nil {
				t.Fatalf("successful destroy must clear state, got %#v", applied)
			}
		})
	}
}

func TestUnitMongodbBackupAsyncRefreshWaitsForBackupID(t *testing.T) {
	res := mongodbBackupUnitResource(t)
	var calls atomic.Int32
	tfClient := mongodbBackupUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
		if err := req.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			return
		}
		if action := req.Form.Get("Action"); action != "DescribeBackups" {
			t.Errorf("request Action = %q, want DescribeBackups", action)
		}
		call := calls.Add(1)
		backups := []interface{}{}
		switch call {
		case 1:
			backups = []interface{}{}
		case 2:
			backups = []interface{}{map[string]interface{}{
				"BackupId":     "",
				"BackupJobId":  "job-1",
				"BackupStatus": "Creating",
			}}
		case 3:
			backups = []interface{}{map[string]interface{}{
				"BackupId":     nil,
				"BackupJobId":  "job-1",
				"BackupStatus": "Creating",
			}}
		case 4:
			backups = []interface{}{map[string]interface{}{
				"BackupId":     "backup-1",
				"BackupJobId":  "job-1",
				"BackupStatus": "Success",
			}}
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"RequestId": "test-request-id",
			"Backups":   map[string]interface{}{"Backup": backups},
		}); err != nil {
			t.Errorf("encode mock response: %v", err)
		}
	})
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"db_instance_id":          "dds-example",
		"backup_method":           "Snapshot",
		"backup_retention_period": 7,
	})
	refresh := mongodb.NewMongodbServiceV2(tfClient).DescribeAsyncMongodbBackupStateRefreshFunc(
		d, map[string]interface{}{"BackupJobId": "job-1"}, "#$.Backups.Backup[*].BackupId", []string{})

	for _, tc := range []struct {
		name string
		want string
	}{
		{name: "empty Backup list", want: "an empty Backup list must not be reported as ready"},
		{name: "empty BackupId", want: "an empty BackupId must not be reported as ready"},
		{name: "null BackupId", want: "a null BackupId must not be reported as ready"},
	} {
		_, status, err := refresh()
		if err != nil {
			t.Fatalf("%s refresh returned error: %v", tc.name, err)
		}
		if status == "#CHECKSET" {
			t.Fatalf("%s, got status %q", tc.want, status)
		}
	}
	object, status, err := refresh()
	if err != nil {
		t.Fatalf("final refresh returned error: %v", err)
	}
	if status != "#CHECKSET" {
		t.Fatalf("status = %q, want #CHECKSET once a BackupId is returned", status)
	}
	if got, _ := jsonpath.Get("$.Backups.Backup[0].BackupId", object); got != "backup-1" {
		t.Fatalf("BackupId = %v, want backup-1", got)
	}
	if got := calls.Load(); got != 4 {
		t.Fatalf("expected 4 DescribeBackups calls, got %d", got)
	}
}

func TestUnitMongodbBackupDeleteRejectsMalformedID(t *testing.T) {
	const malformedID = "a:b:c"
	res := mongodbBackupUnitResource(t)
	tfClient := mongodbBackupUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
		t.Errorf("DeleteBackup must not be called for the malformed resource ID %q", malformedID)
	})
	applied, diags := res.Apply(context.Background(), mongodbBackupUnitState(t, res, malformedID), &sdktf.InstanceDiff{Destroy: true}, tfClient)
	if !diags.HasError() {
		t.Fatal("expected destroy with a malformed resource ID to return an error")
	}
	if applied == nil || applied.ID != malformedID {
		t.Fatalf("failed destroy must keep the resource ID %q, got %#v", malformedID, applied)
	}
}

func TestUnitMongodbBackupAsyncRefreshPropagatesErrors(t *testing.T) {
	res := mongodbBackupUnitResource(t)
	tfClient := mongodbBackupUnitResponseClient(t, "DescribeBackups", http.StatusForbidden, map[string]interface{}{
		"Code":      "Forbidden.RAM",
		"Message":   "backup NotFound detail",
		"RequestId": "test-request-id",
	})
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"db_instance_id":          "dds-example",
		"backup_method":           "Snapshot",
		"backup_retention_period": 7,
	})
	refresh := mongodb.NewMongodbServiceV2(tfClient).DescribeAsyncMongodbBackupStateRefreshFunc(
		d, map[string]interface{}{"BackupJobId": "job-1"}, "#$.Backups.Backup[*].BackupId", []string{})
	if _, _, err := refresh(); err == nil {
		t.Fatal("expected DescribeBackups failure to be propagated instead of polled as not-ready")
	}
}

func TestUnitMongodbBackupRejectsIncompleteIDWithoutRequests(t *testing.T) {
	res := mongodbBackupUnitResource(t)
	var requests atomic.Int32
	tfClient := mongodbBackupUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
		requests.Add(1)
		t.Errorf("no API request expected, got %s %s", req.Method, req.URL)
	})
	for _, malformedID := range []string{":backup-1", "a:b:c"} {
		t.Run(malformedID, func(t *testing.T) {
			state, diags := res.RefreshWithoutUpgrade(context.Background(), mongodbBackupUnitState(t, res, malformedID), tfClient)
			if !diags.HasError() {
				t.Fatalf("Read with resource ID %q must return an error", malformedID)
			}
			if state == nil || state.ID != malformedID {
				t.Fatalf("failed Read must keep the resource ID %q, got %#v", malformedID, state)
			}
			applied, diags := res.Apply(context.Background(), mongodbBackupUnitState(t, res, malformedID), &sdktf.InstanceDiff{Destroy: true}, tfClient)
			if !diags.HasError() {
				t.Fatalf("Delete with resource ID %q must return an error", malformedID)
			}
			if applied == nil || applied.ID != malformedID {
				t.Fatalf("failed Delete must keep the resource ID %q, got %#v", malformedID, applied)
			}
			if _, err := mongodb.NewMongodbServiceV2(tfClient).DescribeMongodbBackup(malformedID); err == nil {
				t.Fatalf("DescribeMongodbBackup(%q) must return an error", malformedID)
			}
		})
	}
	if got := requests.Load(); got != 0 {
		t.Fatalf("expected zero API requests, got %d", got)
	}
}

func TestUnitMongodbBackupLegacyIncompleteIDErrorsWithoutRequests(t *testing.T) {
	res := mongodbBackupUnitResource(t)
	var requests atomic.Int32
	tfClient := mongodbBackupUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
		requests.Add(1)
		t.Errorf("no API request expected for a legacy resource ID without backup_id, got %s %s", req.Method, req.URL)
	})
	for _, legacyID := range []string{"dds-example", "dds-example:", " dds-example", "dds-example: "} {
		t.Run(legacyID, func(t *testing.T) {
			state, diags := res.RefreshWithoutUpgrade(context.Background(), mongodbBackupUnitState(t, res, legacyID), tfClient)
			if !diags.HasError() {
				t.Fatalf("Read with legacy resource ID %q must surface an actionable error", legacyID)
			}
			if !strings.Contains(diags[0].Summary, "backup_id") || !strings.Contains(diags[0].Summary, "terraform state rm") {
				t.Fatalf("Read error must explain the recovery path, got %q", diags[0].Summary)
			}
			if state == nil || state.ID != legacyID {
				t.Fatalf("failed Read must keep the legacy resource ID %q, got %#v", legacyID, state)
			}
			applied, diags := res.Apply(context.Background(), mongodbBackupUnitState(t, res, legacyID), &sdktf.InstanceDiff{Destroy: true}, tfClient)
			if !diags.HasError() {
				t.Fatalf("Delete with legacy resource ID %q must not report success", legacyID)
			}
			if applied == nil || applied.ID != legacyID {
				t.Fatalf("failed Delete must keep the legacy resource ID %q, got %#v", legacyID, applied)
			}
			if _, err := mongodb.NewMongodbServiceV2(tfClient).DescribeMongodbBackup(legacyID); err == nil {
				t.Fatalf("DescribeMongodbBackup(%q) must keep rejecting incomplete IDs", legacyID)
			}
		})
	}
	if got := requests.Load(); got != 0 {
		t.Fatalf("expected zero API requests, got %d", got)
	}
}

func TestUnitMongodbBackupLegacyIncompleteIDRecoversFromBackupID(t *testing.T) {
	const wantID = "dds-example:backup-1"
	for _, legacyID := range []string{"dds-example", "dds-example:", " dds-example", "dds-example: "} {
		t.Run(legacyID+"/read", func(t *testing.T) {
			res := mongodbBackupUnitResource(t)
			var calls atomic.Int32
			tfClient := mongodbBackupUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
				if err := req.ParseForm(); err != nil {
					t.Errorf("parse request form: %v", err)
					return
				}
				if action := req.Form.Get("Action"); action != "DescribeBackups" {
					t.Errorf("unexpected Action %q", action)
				}
				if got := req.Form.Get("DBInstanceId"); got != "dds-example" {
					t.Errorf("DescribeBackups DBInstanceId = %q, want dds-example", got)
				}
				if got := req.Form.Get("BackupId"); got != "backup-1" {
					t.Errorf("DescribeBackups BackupId = %q, want backup-1", got)
				}
				calls.Add(1)
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(map[string]interface{}{
					"RequestId": "test-request-id",
					"Backups": map[string]interface{}{"Backup": []interface{}{map[string]interface{}{
						"BackupId":     "backup-1",
						"BackupStatus": "Success",
						"BackupMethod": "Snapshot",
						"BackupMode":   "Manual",
						"BackupType":   "FullBackup",
						"BackupJobId":  "job-1",
					}}},
				}); err != nil {
					t.Errorf("encode mock response: %v", err)
				}
			})
			next, diags := res.RefreshWithoutUpgrade(context.Background(), mongodbBackupUnitLegacyState(legacyID), tfClient)
			if diags.HasError() {
				t.Fatalf("Read with legacy resource ID %q and backup_id must recover instead of failing: %v", legacyID, diags)
			}
			if next == nil || next.ID != wantID {
				t.Fatalf("Read must rewrite the legacy resource ID %q to %q, got %#v", legacyID, wantID, next)
			}
			if got := next.Attributes["backup_id"]; got != "backup-1" {
				t.Fatalf("backup_id = %q, want backup-1", got)
			}
			if calls.Load() != 1 {
				t.Fatalf("expected one DescribeBackups request for the recovered backup, got %d", calls.Load())
			}
		})
		t.Run(legacyID+"/delete", func(t *testing.T) {
			res := mongodbBackupUnitResource(t)
			var calls atomic.Int32
			tfClient := mongodbBackupUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
				if err := req.ParseForm(); err != nil {
					t.Errorf("parse request form: %v", err)
					return
				}
				if action := req.Form.Get("Action"); action != "DeleteBackup" {
					t.Errorf("unexpected Action %q", action)
				}
				if got := req.Form.Get("DBInstanceId"); got != "dds-example" {
					t.Errorf("DeleteBackup DBInstanceId = %q, want dds-example", got)
				}
				if got := req.Form.Get("BackupId"); got != "backup-1" {
					t.Errorf("DeleteBackup BackupId = %q, want backup-1", got)
				}
				calls.Add(1)
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id"}); err != nil {
					t.Errorf("encode mock response: %v", err)
				}
			})
			applied, diags := res.Apply(context.Background(), mongodbBackupUnitLegacyState(legacyID), &sdktf.InstanceDiff{Destroy: true}, tfClient)
			if diags.HasError() {
				t.Fatalf("Delete with legacy resource ID %q and backup_id must call DeleteBackup: %v", legacyID, diags)
			}
			if applied != nil {
				t.Fatalf("successful destroy must clear state, got %#v", applied)
			}
			if calls.Load() != 1 {
				t.Fatalf("expected exactly one DeleteBackup request, got %d", calls.Load())
			}
		})
	}
}

func TestUnitMongodbBackupStateUpgradeV0(t *testing.T) {
	res := mongodbBackupUnitResource(t)
	if res.SchemaVersion != 1 || len(res.StateUpgraders) != 1 || res.StateUpgraders[0].Version != 0 {
		t.Fatalf("unexpected state version config: schema=%d upgraders=%#v", res.SchemaVersion, res.StateUpgraders)
	}
	upgrade := res.StateUpgraders[0].Upgrade
	for _, tc := range []struct {
		name string
		raw  map[string]interface{}
		want string
	}{
		{
			name: "legacy bare instance ID with backup_id",
			raw:  map[string]interface{}{"id": "dds-example", "backup_id": "backup-1"},
			want: "dds-example:backup-1",
		},
		{
			name: "legacy empty backup segment with backup_id",
			raw:  map[string]interface{}{"id": "dds-example:", "backup_id": "backup-1"},
			want: "dds-example:backup-1",
		},
		{
			name: "legacy ID with surrounding whitespace",
			raw:  map[string]interface{}{"id": " dds-example: ", "backup_id": "backup-1"},
			want: "dds-example:backup-1",
		},
		{
			name: "legacy ID with empty backup_id stays for Read diagnostics",
			raw:  map[string]interface{}{"id": "dds-example:", "backup_id": ""},
			want: "dds-example:",
		},
		{
			name: "legacy ID without backup_id attribute stays for Read diagnostics",
			raw:  map[string]interface{}{"id": "dds-example"},
			want: "dds-example",
		},
		{
			name: "composite ID is not rewritten",
			raw:  map[string]interface{}{"id": "dds-example:backup-1", "backup_id": "backup-9"},
			want: "dds-example:backup-1",
		},
		{
			name: "malformed ID is not rewritten",
			raw:  map[string]interface{}{"id": "a:b:c", "backup_id": "backup-1"},
			want: "a:b:c",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := upgrade(context.Background(), tc.raw, nil)
			if err != nil {
				t.Fatalf("state upgrade returned error: %v", err)
			}
			if id, _ := got["id"].(string); id != tc.want {
				t.Fatalf("upgraded id = %q, want %q", id, tc.want)
			}
		})
	}
}

func TestUnitMongodbBackupIDParsingTrimsWhitespace(t *testing.T) {
	tfClient := mongodbBackupUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
		if err := req.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			return
		}
		if got := req.Form.Get("DBInstanceId"); got != "dds-example" {
			t.Errorf("DescribeBackups DBInstanceId = %q, want dds-example", got)
		}
		if got := req.Form.Get("BackupId"); got != "backup-1" {
			t.Errorf("DescribeBackups BackupId = %q, want backup-1", got)
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"RequestId": "test-request-id",
			"Backups": map[string]interface{}{"Backup": []interface{}{map[string]interface{}{
				"BackupId":     "backup-1",
				"BackupStatus": "Success",
			}}},
		}); err != nil {
			t.Errorf("encode mock response: %v", err)
		}
	})
	backup, err := mongodb.NewMongodbServiceV2(tfClient).DescribeMongodbBackup(" dds-example:backup-1 ")
	if err != nil {
		t.Fatalf("DescribeMongodbBackup must trim whitespace around ID segments: %v", err)
	}
	if backup["BackupId"] != "backup-1" {
		t.Fatalf("BackupId = %v, want backup-1", backup["BackupId"])
	}
}

func TestUnitMongodbBackupCreateWaitsForBackupIDWithoutReadback(t *testing.T) {
	res := mongodbBackupUnitResource(t)
	var mu sync.Mutex
	describeCalls := 0
	deleteCalls := 0
	tfClient := mongodbBackupUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
		if err := req.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch action := req.Form.Get("Action"); action {
		case "CreateBackup":
			if got := req.Form.Get("DBInstanceId"); got != "dds-example" {
				t.Errorf("CreateBackup DBInstanceId = %q, want dds-example", got)
			}
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId":   "test-request-id",
				"BackupJobId": "job-1",
			}); err != nil {
				t.Errorf("encode mock response: %v", err)
			}
		case "DescribeBackups":
			if got := req.Form.Get("BackupId"); got != "" {
				t.Errorf("Create must not read back by BackupId %q", got)
				return
			}
			if got := req.Form.Get("BackupJobId"); got != "job-1" {
				t.Errorf("DescribeBackups BackupJobId = %q, want job-1", got)
			}
			mu.Lock()
			describeCalls++
			call := describeCalls
			mu.Unlock()
			otherBackup := map[string]interface{}{
				"BackupId":     "backup-old",
				"BackupJobId":  "job-old",
				"BackupStatus": "Success",
				"BackupMethod": "Snapshot",
				"BackupMode":   "Manual",
				"BackupType":   "FullBackup",
			}
			createdBackup := map[string]interface{}{
				"BackupId":     "",
				"BackupJobId":  "job-1",
				"BackupStatus": "Creating",
			}
			if call > 1 {
				createdBackup = map[string]interface{}{
					"BackupId":     "backup-1",
					"BackupJobId":  "job-1",
					"BackupStatus": "Success",
					"BackupMethod": "Snapshot",
					"BackupMode":   "Manual",
					"BackupType":   "FullBackup",
				}
			}
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "test-request-id",
				"Backups":   map[string]interface{}{"Backup": []interface{}{otherBackup, createdBackup}},
			}); err != nil {
				t.Errorf("encode mock response: %v", err)
			}
		case "DeleteBackup":
			mu.Lock()
			deleteCalls++
			mu.Unlock()
			t.Errorf("Create must not call DeleteBackup")
		default:
			t.Errorf("unexpected request Action %q", action)
		}
	})
	config := map[string]interface{}{
		"db_instance_id":          "dds-example",
		"backup_method":           "Snapshot",
		"backup_retention_period": 7,
	}
	diff, err := res.Diff(context.Background(), nil, sdktf.NewResourceConfigRaw(config), tfClient)
	if err != nil {
		t.Fatalf("Diff returned error: %v", err)
	}
	if diff == nil || diff.Empty() {
		t.Fatal("expected a create diff")
	}
	if diff.Meta == nil {
		diff.Meta = map[string]interface{}{}
	}
	diff.Meta[schema.TimeoutKey] = map[string]interface{}{schema.TimeoutCreate: 30 * time.Second}
	next, diags := res.Apply(context.Background(), nil, diff, tfClient)
	if diags.HasError() {
		t.Fatalf("Create must keep polling until a usable BackupId is returned: %v", diags)
	}
	if next == nil || next.ID != "dds-example:backup-1" {
		t.Fatalf("Create must set the composite resource ID, got %#v", next)
	}
	for attr, want := range map[string]string{
		"backup_id":      "backup-1",
		"backup_job_id":  "job-1",
		"status":         "Success",
		"backup_method":  "Snapshot",
		"backup_mode":    "Manual",
		"backup_type":    "FullBackup",
		"db_instance_id": "dds-example",
	} {
		if got := next.Attributes[attr]; got != want {
			t.Fatalf("%s = %q, want %q", attr, got, want)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if describeCalls != 2 {
		t.Fatalf("expected DescribeBackups to be polled twice, got %d", describeCalls)
	}
	if deleteCalls != 0 {
		t.Fatalf("Create must not delete the backup, got %d DeleteBackup calls", deleteCalls)
	}
}
