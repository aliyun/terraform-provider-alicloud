package hbr

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestUnitHbrNasBackupPlanTimeDiffSuppress(t *testing.T) {
	testCases := []struct {
		name     string
		old      string
		new      string
		expected bool
	}{
		{"LegacyLiteralZWallClockEqualsCSTRendering", "2020-10-14T16:21:04Z", "2020-10-14T16:21:04CST", true},
		{"SameWallClockInReverseDirection", "2020-10-14T16:21:04CST", "2020-10-14T16:21:04Z", true},
		{"DifferentWallClockStaysDiff", "2020-10-14T16:21:04Z", "2020-10-14T08:21:04CST", false},
		{"SameInstantAcrossZoneSuffixes", "2020-10-14T16:21:04CST", "2020-10-14T08:21:04Z", true},
		{"EmptyOldValueStaysDiff", "", "2020-10-14T16:21:04CST", false},
		{"UnparsableValueStaysDiff", "not-a-time", "2020-10-14T16:21:04CST", false},
		{"LegacyUTCHostCSTLiteralMatchesFixedCSTRendering", "2026-12-15T10:17:24CST", "2026-12-15T18:17:24CST", true},
		{"LegacyUTCHostCSTLiteralMatchesFixedCSTRenderingReverse", "2026-12-15T18:17:24CST", "2026-12-15T10:17:24CST", true},
		{"LegacyShanghaiCSTMatchesFixedCSTRendering", "2026-12-15T18:17:24CST", "2026-12-15T18:17:24CST", true},
		{"LegacyUTCHostDifferentDateStaysDiff", "2026-12-14T10:17:24CST", "2026-12-15T18:17:24CST", false},
		{"EquivalentNegativeOffsetStaysSuppressed", "2026-12-15T18:17:24CST", "2026-12-15T02:17:24-08:00", true},
		{"EquivalentExplicitOffsetStaysSuppressed", "2026-12-15T18:17:24+08:00", "2026-12-15T10:17:24Z", true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := hbrNasBackupPlanTimeDiffSuppress("create_time", tc.old, tc.new, nil)
			if result != tc.expected {
				t.Errorf("Expected %v got %v for old=%q new=%q", tc.expected, result, tc.old, tc.new)
			}
		})
	}
}

func TestUnitHbrNasBackupPlanParseNasCreateTimeOffsets(t *testing.T) {
	instant1017UTC := time.Date(2026, 12, 15, 10, 17, 24, 0, time.UTC).Unix()
	instant1817UTC := time.Date(2026, 12, 15, 18, 17, 24, 0, time.UTC).Unix()
	testCases := []struct {
		name     string
		raw      string
		expected int64
		wantErr  bool
	}{
		{"UTCZulu", "2026-12-15T10:17:24Z", instant1017UTC, false},
		{"PositiveOffset", "2026-12-15T18:17:24+08:00", instant1017UTC, false},
		{"NegativeOffset", "2026-12-15T02:17:24-08:00", instant1017UTC, false},
		{"NegativeOffsetOtherInstant", "2026-12-15T10:17:24-08:00", instant1817UTC, false},
		{"FixedCST", "2026-12-15T18:17:24CST", instant1017UTC, false},
		{"ZoneLessMeansCST", "2026-12-15T18:17:24", instant1017UTC, false},
		{"FractionalNegativeOffset", "2026-12-15T02:17:24.500-08:00", instant1017UTC, false},
		{"EmptyValue", "", 0, true},
		{"UnparsableValue", "not-a-time", 0, true},
		{"MalformedNegativeOffset", "2026-12-15T02:17:24-0800", 0, true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := hbrNasBackupPlanParseNasCreateTime(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("Expected an error for %q, got %d", tc.raw, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("Unexpected error for %q: %s", tc.raw, err)
			}
			if got != tc.expected {
				t.Errorf("Expected %d got %d for %q", tc.expected, got, tc.raw)
			}
		})
	}
}

func TestUnitHbrNasBackupPlanPlanAlreadyDeletedClassification(t *testing.T) {
	testCases := []struct {
		name     string
		err      error
		expected bool
	}{
		{"NilError", nil, false},
		{"PlanCodeInvalidPlanIdNotFound", errors.New("InvalidPlanId.NotFound"), true},
		{"PlanCodePlanNotExist", errors.New("PlanNotExist"), true},
		{"TextFallbackInvalidPlanIdNotFound", errors.New("code: invalidplanid.notfound"), true},
		{"UnrelatedNotFoundErrorIsNotPlanAbsence", errors.New("InvalidVaultId.NotFound"), false},
		{"GenericNotFoundIsNotPlanAbsence", errors.New("NotFound: resource not found"), false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if result := hbrNasBackupPlanPlanAlreadyDeleted(tc.err); result != tc.expected {
				t.Errorf("Expected %v got %v for err=%v", tc.expected, result, tc.err)
			}
		})
	}
}

func TestUnitHbrNasBackupPlanTimeConfiguredRawConfig(t *testing.T) {
	testCases := []struct {
		name     string
		key      string
		raw      cty.Value
		expected bool
	}{
		{"ExplicitValueIsConfigured", "target_create_time", cty.ObjectVal(map[string]cty.Value{"target_create_time": cty.StringVal("2024-01-01T16:00:00Z")}), true},
		{"NullValueIsNotConfigured", "target_create_time", cty.ObjectVal(map[string]cty.Value{"target_create_time": cty.NullVal(cty.String)}), false},
		{"UnknownValueIsNotConfigured", "target_create_time", cty.ObjectVal(map[string]cty.Value{"target_create_time": cty.UnknownVal(cty.String)}), false},
		{"BlankValueIsNotConfigured", "target_create_time", cty.ObjectVal(map[string]cty.Value{"target_create_time": cty.StringVal("  ")}), false},
		{"MissingAttributeIsNotConfigured", "target_create_time", cty.ObjectVal(map[string]cty.Value{"other": cty.StringVal("x")}), false},
		{"NoRawConfigIsNotConfigured", "target_create_time", cty.NilVal, false},
		{"NonStringObjectIsNotConfigured", "target_create_time", cty.EmptyObjectVal, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if result := hbrNasBackupPlanTimeRawConfigured(tc.key, tc.raw); result != tc.expected {
				t.Errorf("Expected %v got %v for key=%q raw=%#v", tc.expected, result, tc.key, tc.raw)
			}
		})
	}
}

func TestUnitHbrNasBackupPlanTimeDiffSuppressSchemaWiring(t *testing.T) {
	createTimeSchema := ResourceNasBackupPlan().Schema["create_time"]
	if createTimeSchema == nil || createTimeSchema.DiffSuppressFunc == nil {
		t.Fatal("alicloud_hbr_nas_backup_plan.create_time has no DiffSuppressFunc")
	}
	targetCreateTimeSchema := ResourceRestoreJob().Schema["target_create_time"]
	if targetCreateTimeSchema == nil || targetCreateTimeSchema.DiffSuppressFunc == nil {
		t.Fatal("alicloud_hbr_restore_job.target_create_time has no DiffSuppressFunc")
	}
	if !targetCreateTimeSchema.ForceNew {
		t.Fatal("alicloud_hbr_restore_job.target_create_time must remain ForceNew")
	}

	testCases := []struct {
		name     string
		old      string
		new      string
		expected bool
	}{
		{"LegacyLiteralZWallClockEqualsCSTRendering", "2020-10-14T16:21:04Z", "2020-10-14T16:21:04CST", true},
		{"DifferentWallClockStaysDiff", "2020-10-14T16:21:04Z", "2020-10-14T08:21:04CST", false},
		{"LegacyUTCHostCSTLiteralMatchesFixedCSTRendering", "2026-12-15T10:17:24CST", "2026-12-15T18:17:24CST", true},
		{"LegacyShanghaiCSTMatchesFixedCSTRendering", "2026-12-15T18:17:24CST", "2026-12-15T18:17:24CST", true},
		{"EquivalentNegativeOffsetStaysSuppressed", "2026-12-15T18:17:24CST", "2026-12-15T02:17:24-08:00", true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if result := createTimeSchema.DiffSuppressFunc("create_time", tc.old, tc.new, nil); result != tc.expected {
				t.Errorf("create_time Expected %v got %v for old=%q new=%q", tc.expected, result, tc.old, tc.new)
			}
			if result := targetCreateTimeSchema.DiffSuppressFunc("target_create_time", tc.old, tc.new, nil); result != tc.expected {
				t.Errorf("target_create_time Expected %v got %v for old=%q new=%q", tc.expected, result, tc.old, tc.new)
			}
		})
	}
}

func hbrNasBackupPlanUnitClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("unit-test-access-key").SetAccessKeySecret("unit-test-secret-key"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := &sync.Map{}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	endpoints.Store("hbr", endpoint)
	endpoints.Store("nas", endpoint)
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	config := &tfconfig.Config{
		AccessKey: "unit-test-access-key", SecretKey: "unit-test-secret-key", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: &sync.Map{}, SkipRegionValidation: true,
		ClientReadTimeout: 20000, ClientConnectTimeout: 5000,
	}
	client, err := tfclient.NewClient(config)
	if err != nil {
		t.Fatalf("building the local hbr client failed: %s", err)
	}
	return client
}

func hbrNasBackupPlanUnitData(t *testing.T) *schema.ResourceData {
	t.Helper()
	d := schema.TestResourceDataRaw(t, ResourceNasBackupPlan().Schema, map[string]interface{}{
		"backup_type":          "COMPLETE",
		"file_system_id":       "fs-123",
		"nas_backup_plan_name": "unit-plan",
		"path":                 []interface{}{"/"},
		"retention":            "1",
		"schedule":             "I|1602673264|PT2H",
		"vault_id":             "v-123",
		"cross_account_type":   "SELF_ACCOUNT",
	})
	d.SetId("plan-123")
	return d
}

func hbrNasBackupPlanUnitJSON(w http.ResponseWriter, status int, body map[string]interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

type hbrNasBackupPlanDeleteUnitMock struct {
	mu sync.Mutex

	planExists                   bool
	deletePlanNotFoundAlways     bool
	deletePlanNotFoundFromCall   int
	deletePlanErrorCode          string
	deletePlanErrorStatus        int
	deletePlanCalls              int
	detachCalls                  int
	detachSucceeded              bool
	failDetachFirst              bool
	detachFailedOnce             bool
	detachMissingCode            string
	detachMissingObserved        bool
	detachMissingPendingPolls    int
	postDetachDescribeCalls      int
	fileSystemMissingAfterDetach bool
	failProbeFirst               bool
	probeFailedOnce              bool
	describeFileSystemCalls      int
	fileSystemMissing            bool
	observedDeleteBeforeCleanup  bool
}

func (m *hbrNasBackupPlanDeleteUnitMock) handle(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form failed: %s", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		action := r.Form.Get("Action")
		if action == "" {
			action = r.Header.Get("x-acs-action")
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		switch action {
		case "DescribePolicyBindings":
			if m.failProbeFirst && !m.probeFailedOnce {
				m.probeFailedOnce = true
				hbrNasBackupPlanUnitJSON(w, http.StatusBadRequest, map[string]interface{}{
					"Code": "InvalidParameter", "Message": "forced probe failure", "RequestId": "req-probe",
				})
				return
			}
			hbrNasBackupPlanUnitJSON(w, http.StatusOK, map[string]interface{}{
				"Success": true, "PolicyBindings": []interface{}{},
			})
		case "DescribeBackupPlans":
			plans := []interface{}{}
			if m.planExists {
				plans = append(plans, map[string]interface{}{
					"PlanId": "plan-123", "FileSystemId": "fs-123",
				})
			}
			hbrNasBackupPlanUnitJSON(w, http.StatusOK, map[string]interface{}{
				"Success":     true,
				"BackupPlans": map[string]interface{}{"BackupPlan": plans},
			})
		case "DescribeFileSystems":
			m.describeFileSystemCalls++
			if m.detachMissingObserved {
				m.postDetachDescribeCalls++
			}
			if m.fileSystemMissing || (m.fileSystemMissingAfterDetach && m.detachMissingObserved) {
				hbrNasBackupPlanUnitJSON(w, http.StatusNotFound, map[string]interface{}{
					"Code": "InvalidFileSystemId.NotFound", "Message": "file system not found", "RequestId": "req-fs",
				})
				return
			}
			targets := []interface{}{}
			showTarget := !m.detachSucceeded
			if m.detachMissingObserved {
				showTarget = m.postDetachDescribeCalls <= m.detachMissingPendingPolls
			}
			if showTarget {
				targets = append(targets, map[string]interface{}{
					"MountTargetDomain": "fs-123.cn-hangzhou.nas.aliyuncs.com",
				})
			}
			hbrNasBackupPlanUnitJSON(w, http.StatusOK, map[string]interface{}{
				"Success": true,
				"FileSystems": map[string]interface{}{
					"FileSystem": []interface{}{map[string]interface{}{
						"FileSystemId": "fs-123",
						"CreateTime":   "2026-12-15T10:17:24Z",
						"MountTargets": map[string]interface{}{"MountTarget": targets},
					}},
				},
			})
		case "DetachNasFileSystem":
			m.detachCalls++
			if m.detachCalls > m.deletePlanCalls {
				m.observedDeleteBeforeCleanup = true
			}
			if m.failDetachFirst && !m.detachFailedOnce {
				m.detachFailedOnce = true
				hbrNasBackupPlanUnitJSON(w, http.StatusBadRequest, map[string]interface{}{
					"Code": "InvalidParameter", "Message": "forced detach failure", "RequestId": "req-detach",
				})
				return
			}
			if m.detachMissingCode != "" {
				m.detachMissingObserved = true
				status := http.StatusBadRequest
				if m.detachMissingCode == "InvalidFileSystemId.NotFound" {
					status = http.StatusNotFound
				}
				hbrNasBackupPlanUnitJSON(w, status, map[string]interface{}{
					"Code": m.detachMissingCode, "Message": "forced detach missing", "RequestId": "req-detach",
				})
				return
			}
			m.detachSucceeded = true
			hbrNasBackupPlanUnitJSON(w, http.StatusOK, map[string]interface{}{
				"Success": true, "RequestId": "req-detach",
			})
		case "DeleteBackupPlan":
			m.deletePlanCalls++
			if m.deletePlanErrorCode != "" {
				status := m.deletePlanErrorStatus
				if status == 0 {
					status = http.StatusBadRequest
				}
				hbrNasBackupPlanUnitJSON(w, status, map[string]interface{}{
					"Code": m.deletePlanErrorCode, "Message": "forced delete error", "RequestId": "req-delete",
				})
				return
			}
			if m.deletePlanNotFoundAlways || (m.deletePlanNotFoundFromCall > 0 && m.deletePlanCalls >= m.deletePlanNotFoundFromCall) {
				hbrNasBackupPlanUnitJSON(w, http.StatusNotFound, map[string]interface{}{
					"Code": "InvalidPlanId.NotFound", "Message": "plan does not exist", "RequestId": "req-delete",
				})
				return
			}
			m.planExists = false
			hbrNasBackupPlanUnitJSON(w, http.StatusOK, map[string]interface{}{
				"Success": true, "RequestId": "req-delete",
			})
		default:
			hbrNasBackupPlanUnitJSON(w, http.StatusOK, map[string]interface{}{"Success": true})
		}
	}
}

func TestUnitHbrNasBackupPlanDeletePlanNotFoundContinuesCleanup(t *testing.T) {
	mock := &hbrNasBackupPlanDeleteUnitMock{planExists: false, deletePlanNotFoundAlways: true}
	client := hbrNasBackupPlanUnitClient(t, mock.handle(t))
	d := hbrNasBackupPlanUnitData(t)

	if err := ResourceNasBackupPlanDelete(d, client); err != nil {
		t.Fatalf("delete should continue cleanup after DeleteBackupPlan NotFound: %s", err)
	}
	if mock.deletePlanCalls != 1 {
		t.Fatalf("DeleteBackupPlan calls = %d, want 1", mock.deletePlanCalls)
	}
	if mock.detachCalls != 1 || !mock.detachSucceeded {
		t.Fatalf("detach calls = %d succeeded=%v, want one successful detach", mock.detachCalls, mock.detachSucceeded)
	}
}

func TestUnitHbrNasBackupPlanDeleteUnrelatedNotFoundFails(t *testing.T) {
	mock := &hbrNasBackupPlanDeleteUnitMock{
		planExists:            true,
		deletePlanErrorCode:   "InvalidVaultId.NotFound",
		deletePlanErrorStatus: http.StatusNotFound,
	}
	client := hbrNasBackupPlanUnitClient(t, mock.handle(t))
	d := hbrNasBackupPlanUnitData(t)

	if err := ResourceNasBackupPlanDelete(d, client); err == nil {
		t.Fatal("delete must fail when DeleteBackupPlan returns a NotFound unrelated to the plan")
	}
	if mock.deletePlanCalls != 1 {
		t.Fatalf("DeleteBackupPlan calls = %d, want 1", mock.deletePlanCalls)
	}
	if mock.detachCalls != 0 {
		t.Fatalf("detach calls = %d, want no detach for an unrelated NotFound", mock.detachCalls)
	}
}

func TestUnitHbrNasBackupPlanDeleteRetriesAfterCleanupFailure(t *testing.T) {
	mock := &hbrNasBackupPlanDeleteUnitMock{
		planExists:                 true,
		failDetachFirst:            true,
		deletePlanNotFoundFromCall: 2,
	}
	client := hbrNasBackupPlanUnitClient(t, mock.handle(t))
	d := hbrNasBackupPlanUnitData(t)

	if err := ResourceNasBackupPlanDelete(d, client); err == nil {
		t.Fatal("first delete should fail when detach fails")
	}
	if mock.deletePlanCalls != 1 {
		t.Fatalf("DeleteBackupPlan calls after first delete = %d, want 1", mock.deletePlanCalls)
	}
	if mock.detachSucceeded {
		t.Fatal("first delete must not mark the mount point detached")
	}

	if err := ResourceNasBackupPlanDelete(d, client); err != nil {
		t.Fatalf("retry delete should converge after the plan is already gone: %s", err)
	}
	if mock.deletePlanCalls != 2 {
		t.Fatalf("DeleteBackupPlan calls after retry = %d, want 2", mock.deletePlanCalls)
	}
	if mock.detachCalls != 2 || !mock.detachSucceeded {
		t.Fatalf("detach calls = %d succeeded=%v, want retry to detach", mock.detachCalls, mock.detachSucceeded)
	}
}

func TestUnitHbrNasBackupPlanDeleteMissingDetachCodeWaitsForMountPointRemoval(t *testing.T) {
	mock := &hbrNasBackupPlanDeleteUnitMock{
		planExists:                true,
		detachMissingCode:         "NasFileSystemNotExist",
		detachMissingPendingPolls: 1,
	}
	client := hbrNasBackupPlanUnitClient(t, mock.handle(t))
	d := hbrNasBackupPlanUnitData(t)

	if err := ResourceNasBackupPlanDelete(d, client); err != nil {
		t.Fatalf("delete should converge after the detach returns a missing code and the mount target disappears: %s", err)
	}
	if mock.detachCalls != 1 || mock.detachSucceeded {
		t.Fatalf("detach calls = %d succeeded=%v, want one detach that reported the mount point missing", mock.detachCalls, mock.detachSucceeded)
	}
	if mock.postDetachDescribeCalls < 2 {
		t.Fatalf("post-detach DescribeFileSystems polls = %d, want at least 2 so the destroy keeps waiting while the mount target is still reported", mock.postDetachDescribeCalls)
	}
}

func TestUnitHbrNasBackupPlanDeleteMissingDetachCodePassesWhenFileSystemGone(t *testing.T) {
	mock := &hbrNasBackupPlanDeleteUnitMock{
		planExists:                   true,
		detachMissingCode:            "InvalidFileSystemId.NotFound",
		fileSystemMissingAfterDetach: true,
	}
	client := hbrNasBackupPlanUnitClient(t, mock.handle(t))
	d := hbrNasBackupPlanUnitData(t)

	if err := ResourceNasBackupPlanDelete(d, client); err != nil {
		t.Fatalf("delete should pass once the wait observes the missing file system: %s", err)
	}
	if mock.detachCalls != 1 || mock.detachSucceeded {
		t.Fatalf("detach calls = %d succeeded=%v, want one detach that reported the mount point missing", mock.detachCalls, mock.detachSucceeded)
	}
	if mock.postDetachDescribeCalls != 1 {
		t.Fatalf("post-detach DescribeFileSystems polls = %d, want one check that observed the missing file system", mock.postDetachDescribeCalls)
	}
}

func TestUnitHbrNasBackupPlanDeletePrecheckFailureKeepsPlan(t *testing.T) {
	mock := &hbrNasBackupPlanDeleteUnitMock{planExists: true, failProbeFirst: true}
	client := hbrNasBackupPlanUnitClient(t, mock.handle(t))
	d := hbrNasBackupPlanUnitData(t)

	err := ResourceNasBackupPlanDelete(d, client)
	if err == nil {
		t.Fatal("delete should fail when the protection probe cannot be confirmed")
	}
	if !strings.Contains(err.Error(), "cannot confirm whether NAS file system fs-123 still has other HBR protection") {
		t.Fatalf("unexpected precheck error: %s", err)
	}
	if mock.deletePlanCalls != 0 {
		t.Fatalf("DeleteBackupPlan calls = %d, want 0 before the precheck succeeds", mock.deletePlanCalls)
	}
	if mock.detachCalls != 0 {
		t.Fatalf("detach calls = %d, want 0", mock.detachCalls)
	}
}

func TestUnitHbrNasBackupPlanReadPlanGoneKeepsPendingCleanup(t *testing.T) {
	mock := &hbrNasBackupPlanDeleteUnitMock{planExists: false}
	client := hbrNasBackupPlanUnitClient(t, mock.handle(t))
	d := hbrNasBackupPlanUnitData(t)

	if err := ResourceNasBackupPlanRead(d, client); err != nil {
		t.Fatalf("read should not fail when the plan is gone: %s", err)
	}
	// The plan is gone but the shared mount point still has to be detached, so the
	// state has to survive long enough for a retried destroy to clean it up.
	if d.Id() != "plan-123" {
		t.Fatalf("read should keep the resource id while the mount point cleanup is pending, got %q", d.Id())
	}
	if mock.detachCalls != 0 {
		t.Fatalf("detach calls = %d, want no detach from read", mock.detachCalls)
	}
}

func TestUnitHbrNasBackupPlanReadPlanGoneClearsStateWhenMountPointGone(t *testing.T) {
	// The file system still exists but its mount target list is empty, so a
	// gone plan has nothing left to clean and the stale state must be dropped
	// so the next plan reports the missing plan instead of keeping a ghost.
	mock := &hbrNasBackupPlanDeleteUnitMock{planExists: false, detachSucceeded: true}
	client := hbrNasBackupPlanUnitClient(t, mock.handle(t))
	d := hbrNasBackupPlanUnitData(t)

	if err := ResourceNasBackupPlanRead(d, client); err != nil {
		t.Fatalf("read should not fail when the plan and the mount point are gone: %s", err)
	}
	if d.Id() != "" {
		t.Fatalf("read should clear the resource id once the mount point is gone too, got %q", d.Id())
	}
	if mock.detachCalls != 0 {
		t.Fatalf("detach calls = %d, want no detach from read", mock.detachCalls)
	}
}

func TestUnitHbrNasBackupPlanReadPlanGoneClearsStateWhenFileSystemGone(t *testing.T) {
	mock := &hbrNasBackupPlanDeleteUnitMock{planExists: false, fileSystemMissing: true}
	client := hbrNasBackupPlanUnitClient(t, mock.handle(t))
	d := hbrNasBackupPlanUnitData(t)

	if err := ResourceNasBackupPlanRead(d, client); err != nil {
		t.Fatalf("read should only drop the state after the plan is gone: %s", err)
	}
	if d.Id() != "" {
		t.Fatalf("read should clear the resource id once the file system is gone too, got %q", d.Id())
	}
	if mock.detachCalls != 0 {
		t.Fatalf("detach calls = %d, want no detach from read", mock.detachCalls)
	}
}

// ci:terraform-cli
// Two legacy states from the old provider (one written on a TZ=UTC host with a
// literal CST suffix, one written on a TZ=Asia/Shanghai host) must both plan
// with no changes after upgrading to the fixed +08:00 rendering. create_time is
// optional and computed, so the configuration leaves it unset; the legacy value
// only exists in the old state, which is the case the legacy wall-clock
// absorption covers.
func TestUnitHbrNasBackupPlanLegacyTimeUpgradePlan(t *testing.T) {
	providerBinDir := hbrNasBackupPlanBuildProvider(t)
	terraformBin := hbrNasBackupPlanLocateTerraform(t)
	tfrc := filepath.Join(t.TempDir(), "terraformrc")
	tfrcContent := fmt.Sprintf("provider_installation {\n  dev_overrides {\n    \"aliyun/alicloud\" = %q\n  }\n  direct {}\n}\n", providerBinDir)
	if err := os.WriteFile(tfrc, []byte(tfrcContent), 0600); err != nil {
		t.Fatalf("write terraformrc failed: %s", err)
	}

	for _, tc := range []struct {
		name      string
		tz        string
		legacy    string
		canonical string
	}{
		{name: "TZ_UTC", tz: "UTC", legacy: "2026-12-15T10:17:24CST", canonical: "2026-12-15T18:17:24CST"},
		{name: "TZ_Asia_Shanghai", tz: "Asia/Shanghai", legacy: "2026-12-15T18:17:24CST", canonical: "2026-12-15T18:17:24CST"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse terraform provider request form failed: %s", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				action := r.Form.Get("Action")
				if action == "" {
					action = r.Header.Get("x-acs-action")
				}
				switch action {
				case "DescribeBackupPlans":
					hbrNasBackupPlanUnitJSON(w, http.StatusOK, map[string]interface{}{
						"Success": true,
						"BackupPlans": map[string]interface{}{
							"BackupPlan": []interface{}{map[string]interface{}{
								"PlanId":               "plan-123",
								"BackupType":           "COMPLETE",
								"CreateTime":           1797329844,
								"FileSystemId":         "fs-123",
								"PlanName":             "unit-plan",
								"Options":              "",
								"Paths":                map[string]interface{}{"Path": []interface{}{"/"}},
								"Retention":            1,
								"Schedule":             "I|1602673264|PT2H",
								"VaultId":              "v-123",
								"Disabled":             false,
								"CrossAccountType":     "SELF_ACCOUNT",
								"CrossAccountUserId":   0,
								"CrossAccountRoleName": "",
							}},
						},
					})
				case "CreateBackupPlan":
					hbrNasBackupPlanUnitJSON(w, http.StatusOK, map[string]interface{}{
						"Success": true, "PlanId": "plan-123", "RequestId": "req-create",
					})
				default:
					hbrNasBackupPlanUnitJSON(w, http.StatusOK, map[string]interface{}{
						"Success": true, "RequestId": "req-hbr",
					})
				}
			}))
			defer server.Close()
			endpoint := strings.TrimPrefix(server.URL, "http://")
			dir := t.TempDir()
			mainTF := fmt.Sprintf(`terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region                 = "cn-hangzhou"
  access_key             = "unit-test-access-key"
  secret_key             = "unit-test-secret-key"
  protocol               = "HTTP"
  skip_region_validation = true
  endpoints {
    hbr = %q
    nas = %q
  }
}

resource "alicloud_hbr_nas_backup_plan" "default" {
  backup_type          = "COMPLETE"
  file_system_id       = "fs-123"
  nas_backup_plan_name = "unit-plan"
  path                 = ["/"]
  retention            = "1"
  schedule             = "I|1602673264|PT2H"
  vault_id             = "v-123"
  cross_account_type   = "SELF_ACCOUNT"
}
`, endpoint, endpoint)
			if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte(mainTF), 0600); err != nil {
				t.Fatalf("write main.tf failed: %s", err)
			}
			env := hbrNasBackupPlanCLIEnv(t, tfrc, tc.tz)
			initCmd := exec.Command(terraformBin, "-chdir="+dir, "init")
			initCmd.Env = env
			if out, err := initCmd.CombinedOutput(); err != nil {
				t.Logf("terraform init tolerated warning under dev_overrides: %s\n%s", err, string(out))
			}
			applyCmd := exec.Command(terraformBin, "-chdir="+dir, "apply", "-auto-approve", "-no-color")
			applyCmd.Env = env
			if out, err := applyCmd.CombinedOutput(); err != nil {
				t.Fatalf("terraform apply failed: %s\n%s", err, string(out))
			}
			if err := hbrNasBackupPlanPatchStateCreateTime(filepath.Join(dir, "terraform.tfstate"), tc.legacy); err != nil {
				t.Fatalf("patching legacy state failed: %s", err)
			}
			planCmd := exec.Command(terraformBin, "-chdir="+dir, "plan", "-no-color")
			planCmd.Env = env
			out, err := planCmd.CombinedOutput()
			t.Logf("[%s] terraform plan output:\n%s", tc.tz, string(out))
			if err != nil {
				t.Fatalf("terraform plan failed: %s", err)
			}
			if !strings.Contains(string(out), "No changes.") {
				t.Fatalf("terraform plan for %s legacy state should report No changes, got:\n%s", tc.tz, string(out))
			}
			if tc.canonical == "" {
				t.Fatal("canonical rendering must be set")
			}
		})
	}
}

func hbrNasBackupPlanCLIEnv(t *testing.T, tfrc, tz string) []string {
	t.Helper()
	var env []string
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "TF_CLI_CONFIG_FILE=") || strings.HasPrefix(entry, "TZ=") {
			continue
		}
		env = append(env, entry)
	}
	env = append(env, "TF_CLI_CONFIG_FILE="+tfrc, "TZ="+tz)
	return env
}

func hbrNasBackupPlanLocateTerraform(t *testing.T) string {
	t.Helper()
	if path := strings.TrimSpace(os.Getenv("TF_ACC_TERRAFORM_PATH")); path != "" {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	if path, err := exec.LookPath("terraform"); err == nil {
		return path
	}
	t.Fatalf("terraform binary is unavailable: set TF_ACC_TERRAFORM_PATH or PATH")
	return ""
}

func hbrNasBackupPlanBuildProvider(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working directory failed: %s", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("provider module root not found above the test working directory")
		}
		dir = parent
	}
	goBin := filepath.Join(runtime.GOROOT(), "bin", "go")
	if _, err := os.Stat(goBin); err != nil {
		goBin = "go"
	}
	binDir := t.TempDir()
	cmd := exec.Command(goBin, "build", "-o", filepath.Join(binDir, "terraform-provider-alicloud"), ".")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build provider binary for terraform CLI failed: %s\n%s", err, string(out))
	}
	return binDir
}

func hbrNasBackupPlanPatchStateCreateTime(statePath, legacy string) error {
	raw, err := os.ReadFile(statePath)
	if err != nil {
		return err
	}
	var state map[string]interface{}
	if err := json.Unmarshal(raw, &state); err != nil {
		return err
	}
	resources, ok := state["resources"].([]interface{})
	if !ok || len(resources) == 0 {
		return fmt.Errorf("no resource found in state %s", statePath)
	}
	patched := false
	for _, item := range resources {
		resource, _ := item.(map[string]interface{})
		if resource == nil || resource["type"] != "alicloud_hbr_nas_backup_plan" {
			continue
		}
		instances, _ := resource["instances"].([]interface{})
		for _, instanceItem := range instances {
			instance, _ := instanceItem.(map[string]interface{})
			attrs, _ := instance["attributes"].(map[string]interface{})
			if attrs != nil {
				attrs["create_time"] = legacy
				patched = true
			}
		}
	}
	if !patched {
		return fmt.Errorf("alicloud_hbr_nas_backup_plan instance not found in state %s", statePath)
	}
	if serial, ok := state["serial"].(float64); ok {
		state["serial"] = serial + 1
	}
	out, err := json.Marshal(state)
	if err != nil {
		return err
	}
	return os.WriteFile(statePath, out, 0600)
}
