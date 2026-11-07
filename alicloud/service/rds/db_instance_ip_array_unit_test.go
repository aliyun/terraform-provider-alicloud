package rds

import (
	"context"
	"fmt"
	"testing"
	"time"

	sdkerrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	cty "github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
)

func TestUnitAliCloudDBInstanceFlattenIpArrays(t *testing.T) {
	input := []interface{}{
		map[string]interface{}{
			"DBInstanceIPArrayName":      "default",
			"DBInstanceIPArrayAttribute": "",
			"SecurityIPList":             "10.0.0.1",
		},
		map[string]interface{}{
			"DBInstanceIPArrayName":      "office",
			"DBInstanceIPArrayAttribute": "",
			"SecurityIPList":             "10.10.10.0/24,10.10.11.0/24",
		},
		map[string]interface{}{
			"DBInstanceIPArrayName":      "partner",
			"DBInstanceIPArrayAttribute": "",
			"SecurityIPList":             "",
		},
		map[string]interface{}{
			"DBInstanceIPArrayName":      "DMS",
			"DBInstanceIPArrayAttribute": "hidden",
			"SecurityIPList":             "100.64.0.0/10",
		},
		map[string]interface{}{
			"DBInstanceIPArrayName":      "template_group_template_suffix",
			"DBInstanceIPArrayAttribute": "template",
			"SecurityIPList":             "10.20.0.0/24",
		},
	}

	got := flattenDBInstanceIpArrays(input, "default")
	assert.Equal(t, 2, len(got))
	assert.Equal(t, "office", got[0]["name"])
	assert.Equal(t, []string{"10.10.10.0/24", "10.10.11.0/24"}, got[0]["security_ips"])
	assert.Equal(t, "partner", got[1]["name"])
	assert.Equal(t, []string{}, got[1]["security_ips"])
	assert.Equal(t, 2, len(got[0]))

	assert.Equal(t, 0, len(flattenDBInstanceIpArrays(nil, "default")))
}

func TestUnitAliCloudDBInstanceFilterIpArraysByManaged(t *testing.T) {
	input := []map[string]interface{}{
		{"name": "office", "security_ips": []string{"10.0.0.0/24"}},
		{"name": "external", "security_ips": []string{"10.1.0.0/24"}},
	}

	// No group is recorded as managed, so nothing is adopted from the API.
	tracked, record := filterDBInstanceIpArraysByManaged(input, nil)
	assert.Equal(t, 0, len(tracked))
	assert.Empty(t, record)

	// "gone" is owned but absent from the API: the record drops it and keeps
	// the refreshed address of the group that still exists.
	tracked, record = filterDBInstanceIpArraysByManaged(input, map[string]string{"office": "stale", "gone": ""})
	assert.Equal(t, 1, len(tracked))
	assert.Equal(t, "office", tracked[0]["name"])
	assert.Equal(t, map[string]string{"office": "10.0.0.0/24"}, record)
}

func testDBInstanceIpArraySet(groups ...map[string]interface{}) *schema.Set {
	return schema.NewSet(func(v interface{}) int {
		group, _ := v.(map[string]interface{})
		name, _ := group["name"].(string)
		return schema.HashString(name)
	}, toInterfaceSlice(groups))
}

func toInterfaceSlice(groups []map[string]interface{}) []interface{} {
	result := make([]interface{}, 0, len(groups))
	for _, group := range groups {
		result = append(result, group)
	}
	return result
}

func TestUnitAliCloudDBInstanceOwnershipRefusesUnmanagedExistingGroup(t *testing.T) {
	groups := testDBInstanceIpArraySet(
		map[string]interface{}{"name": "office"},
		map[string]interface{}{"name": "external"},
	)
	api := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "office", "DBInstanceIPArrayAttribute": "", "SecurityIPList": "10.0.0.1"},
		map[string]interface{}{"DBInstanceIPArrayName": "external", "DBInstanceIPArrayAttribute": "", "SecurityIPList": "10.0.0.6"},
	}

	// office is owned and may be updated; external exists but was never
	// confirmed as managed, so the configuration must not take it over.
	err := checkDBInstanceIpArraysOwnership(groups, map[string]string{"office": "10.0.0.1"}, api)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), `"external"`)
	assert.Contains(t, err.Error(), "not managed by this resource")

	// A group that does not exist yet may be created.
	err = checkDBInstanceIpArraysOwnership(
		testDBInstanceIpArraySet(map[string]interface{}{"name": "newgrp"}),
		nil,
		api,
	)
	assert.NoError(t, err)
}

func TestUnitAliCloudDBInstanceOwnershipRefusesTemplateAndHiddenGroups(t *testing.T) {
	api := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "tmpl_template_suffix", "DBInstanceIPArrayAttribute": "template", "SecurityIPList": "10.20.0.0/24"},
		map[string]interface{}{"DBInstanceIPArrayName": "DMS", "DBInstanceIPArrayAttribute": "hidden", "SecurityIPList": "100.64.0.0/10"},
	}

	err := checkDBInstanceIpArraysOwnership(
		testDBInstanceIpArraySet(map[string]interface{}{"name": "tmpl_template_suffix"}),
		map[string]string{"tmpl_template_suffix": "10.20.0.0/24"},
		api,
	)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "whitelist template")

	err = checkDBInstanceIpArraysOwnership(
		testDBInstanceIpArraySet(map[string]interface{}{"name": "DMS"}),
		map[string]string{"DMS": "100.64.0.0/10"},
		api,
	)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "hidden system group")
}

func TestUnitAliCloudDBInstanceManagedRecord(t *testing.T) {
	assert.Equal(t, map[string]string{"office": "10.0.0.0/24"}, dbInstanceIpArraysManaged(map[string]interface{}{
		"office": "10.0.0.0/24",
		"":       "ignored",
		"bad":    42,
	}))
	assert.Empty(t, dbInstanceIpArraysManaged(nil))
	assert.Empty(t, dbInstanceIpArraysManaged("not-a-map"))
}

// A failed apply copies the planned block set into state, so removal must be
// computed from the ownership record alone. This is the state that the protocol
// regression below produces.
func TestUnitAliCloudDBInstanceRemovalUsesOwnershipRecord(t *testing.T) {
	newGroups := map[string]map[string]interface{}{
		"office": {"name": "office"},
	}
	assert.Empty(t, removedDBInstanceIpArrayNames(map[string]string{"office": "10.10.10.0/24"}, newGroups))

	removed := removedDBInstanceIpArrayNames(map[string]string{"office": "", "partner": ""}, newGroups)
	assert.Equal(t, []string{"partner"}, removed)
}

func TestUnitAliCloudDBInstanceProtectedIpArrayNames(t *testing.T) {
	assert.True(t, isProtectedDBInstanceIpArrayName("default", "default"))
	assert.True(t, isProtectedDBInstanceIpArrayName("Default", "mygroup"))
	assert.True(t, isProtectedDBInstanceIpArrayName("mygroup", "mygroup"))
	assert.False(t, isProtectedDBInstanceIpArrayName("office", "mygroup"))
}

func TestUnitAliCloudDBInstanceFindIpArray(t *testing.T) {
	input := []interface{}{
		map[string]interface{}{
			"DBInstanceIPArrayName":      "office",
			"DBInstanceIPArrayAttribute": "",
		},
		map[string]interface{}{
			"DBInstanceIPArrayName":      "DMS",
			"DBInstanceIPArrayAttribute": "hidden",
		},
	}

	group, ok := findDBInstanceIpArray(input, "DMS")
	assert.True(t, ok)
	assert.Equal(t, "hidden", group["DBInstanceIPArrayAttribute"])

	_, ok = findDBInstanceIpArray(input, "partner")
	assert.False(t, ok)
}

func TestUnitAliCloudDBInstanceIpArrayGroupLimit(t *testing.T) {
	resource := resourceAliCloudDBInstance()
	block, ok := resource.Schema["db_instance_ip_arrays"]
	assert.True(t, ok)
	assert.Equal(t, DBInstanceIPArrayGroupLimit-1, block.MaxItems)
	assert.Equal(t, 199, block.MaxItems)
}

func TestUnitAliCloudDBInstanceModifySecurityIpsRetryGate(t *testing.T) {
	cases := []struct {
		code string
		want bool
	}{
		{"IncorrectMasterDBInstanceState", true},
		{"IncorrectDBInstanceState", true},
		{"InvalideStatus.Format", true},
		{"InvalidSecurityIps.MalFormed", false},
		{"InvalidGroupName.DuplicatedWithTemplate", false},
		{"InvalidSecurityIPListGroup.QuotaExceeded", false},
	}
	for _, item := range cases {
		err := sdkerrors.NewServerError(400, fmt.Sprintf(`{"Code":%q,"Message":"test"}`, item.code), "")
		assert.Equal(t, item.want, isRetryableModifySecurityIpsError(err), item.code)
	}
	assert.False(t, isRetryableModifySecurityIpsError(nil))
}

type fakeSecurityIpsGroupAccess struct {
	present                bool
	coverErr               error
	deleteErr              error
	absentErr              error
	absentErrAfterCalls    int
	coverRemoves           bool
	deleteRemoves          bool
	coverDelay             time.Duration
	visibleReads           int
	visibleReadsAfterWrite int
	modes                  []string
	ips                    []string
	absentBudgets          []time.Duration
	groupAbsentCalls       int
}

func (f *fakeSecurityIpsGroupAccess) groupAbsent(instanceId, groupName string, timeout time.Duration) (bool, error) {
	f.absentBudgets = append(f.absentBudgets, timeout)
	f.groupAbsentCalls++
	if f.absentErr != nil && (f.absentErrAfterCalls == 0 || f.groupAbsentCalls > f.absentErrAfterCalls) {
		return false, f.absentErr
	}
	if f.visibleReads > 0 {
		f.visibleReads--
		return false, nil
	}
	return !f.present, nil
}

// fastAbsencePolling shrinks the removal poll window and interval so tests do
// not spend the production grace periods in real time.
func fastAbsencePolling(t *testing.T) {
	t.Helper()
	oldInterval := dbSecurityIpsAbsencePollInterval
	oldCoverWindow := dbSecurityIpsCoverAbsenceWindow
	oldDeleteWindow := dbSecurityIpsDeleteAbsenceWindow
	dbSecurityIpsAbsencePollInterval = time.Millisecond
	dbSecurityIpsCoverAbsenceWindow = 30 * time.Millisecond
	dbSecurityIpsDeleteAbsenceWindow = 30 * time.Millisecond
	t.Cleanup(func() {
		dbSecurityIpsAbsencePollInterval = oldInterval
		dbSecurityIpsCoverAbsenceWindow = oldCoverWindow
		dbSecurityIpsDeleteAbsenceWindow = oldDeleteWindow
	})
}

func (f *fakeSecurityIpsGroupAccess) modifyGroup(instanceId, groupName, ips, mode string, timeout time.Duration) error {
	f.modes = append(f.modes, mode)
	f.ips = append(f.ips, ips)
	if mode == "Cover" {
		if f.coverDelay > 0 {
			time.Sleep(f.coverDelay)
		}
		if f.coverErr != nil {
			return f.coverErr
		}
		if f.coverRemoves {
			f.present = false
			if f.visibleReadsAfterWrite > 0 {
				f.visibleReads = f.visibleReadsAfterWrite
			}
		}
		return nil
	}
	if f.deleteErr != nil {
		return f.deleteErr
	}
	if f.deleteRemoves {
		f.present = false
		if f.visibleReadsAfterWrite > 0 {
			f.visibleReads = f.visibleReadsAfterWrite
		}
	}
	return nil
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsCoverPath(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{present: true, coverRemoves: true}
	err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.NoError(t, err)
	assert.Equal(t, []string{"Cover"}, access.modes)
	assert.Equal(t, []string{""}, access.ips)
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsDeleteFallback(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{
		present:       true,
		coverErr:      sdkerrors.NewServerError(500, `{"Code":"InternalError","Message":"cover failed"}`, ""),
		deleteRemoves: true,
	}
	err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.NoError(t, err)
	assert.Equal(t, []string{"Cover", "Delete"}, access.modes)
	assert.Equal(t, []string{"", "10.0.0.1"}, access.ips)
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsMalformedStillPresent(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{
		present:       true,
		coverErr:      sdkerrors.NewServerError(400, `{"Code":"InvalidSecurityIps.MalFormed","Message":"malformed"}`, ""),
		deleteRemoves: true,
	}
	err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.NoError(t, err)
	assert.Equal(t, []string{"Cover", "Delete"}, access.modes)
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsStillExists(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{present: true}
	err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "still exists after it was removed")
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsDeleteError(t *testing.T) {
	access := &fakeSecurityIpsGroupAccess{
		present:   true,
		coverErr:  sdkerrors.NewServerError(403, `{"Code":"IncorrectDBInstanceState","Message":"state"}`, ""),
		deleteErr: sdkerrors.NewServerError(400, `{"Code":"InvalidParameter","Message":"bad request"}`, ""),
	}
	err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "InvalidParameter")
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsBudgetExhausted(t *testing.T) {
	access := &fakeSecurityIpsGroupAccess{present: true}
	err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", 0, access)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "budget is exhausted")
	assert.Empty(t, access.modes)
	assert.Empty(t, access.absentBudgets)
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsBudgetPassedDown(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{present: true, coverRemoves: false, coverDelay: 1200 * time.Millisecond}
	err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", 3*time.Second, access)
	assert.Error(t, err)
	assert.Equal(t, []string{"Cover", "Delete"}, access.modes)
	assert.NotEmpty(t, access.absentBudgets)
	first := access.absentBudgets[0]
	last := access.absentBudgets[len(access.absentBudgets)-1]
	assert.True(t, first <= 3*time.Second && first > 0)
	assert.True(t, last < first, "every read-back must receive the remaining budget, got %s then %s", first, last)
	for i := 1; i < len(access.absentBudgets); i++ {
		assert.LessOrEqual(t, access.absentBudgets[i], access.absentBudgets[i-1], "the budget must never be rebuilt between reads")
	}
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsNoFallbackAfterBudgetExhausted(t *testing.T) {
	access := &fakeSecurityIpsGroupAccess{
		present:    true,
		coverDelay: 400 * time.Millisecond,
		coverErr:   sdkerrors.NewServerError(500, `{"Code":"InternalError","Message":"cover failed"}`, ""),
	}
	err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", 200*time.Millisecond, access)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "budget is exhausted")
	assert.Equal(t, []string{"Cover"}, access.modes)
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsDelayedVisibility(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{present: true, coverRemoves: true, visibleReads: 3}
	err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.NoError(t, err)
	assert.Equal(t, []string{"Cover"}, access.modes)
	assert.GreaterOrEqual(t, access.groupAbsentCalls, 4, "a group that stays visible briefly must be polled again")
}

func TestUnitAliCloudDBInstanceDeleteSecurityIpsAbsenceErrorPropagates(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{
		present:   true,
		absentErr: sdkerrors.NewServerError(500, `{"Code":"InternalError","Message":"read failed"}`, ""),
	}
	err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "read failed")
	assert.Empty(t, access.modes, "a failed read must stop before any write")
}

// A group removed by the Delete fallback can stay visible for a short while.
// The fallback must poll after the write instead of deciding on one read.
func TestUnitAliCloudDBInstanceDeleteSecurityIpsDeleteFallbackDelayedVisibility(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{
		present:                true,
		coverErr:               sdkerrors.NewServerError(500, `{"Code":"InternalError","Message":"cover failed"}`, ""),
		deleteRemoves:          true,
		visibleReadsAfterWrite: 3,
	}
	err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.NoError(t, err)
	assert.Equal(t, []string{"Cover", "Delete"}, access.modes)
	assert.GreaterOrEqual(t, access.groupAbsentCalls, 5, "the Delete fallback must poll after the write until the group disappears")
	for i := 1; i < len(access.absentBudgets); i++ {
		assert.LessOrEqual(t, access.absentBudgets[i], access.absentBudgets[i-1], "the budget must never be rebuilt between reads")
	}
}

// A read error that only appears while polling after the Cover write must
// reach the caller. The old single-read implementation could not observe it.
func TestUnitAliCloudDBInstanceDeleteSecurityIpsPostCoverPollReadErrorPropagates(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{
		present:                true,
		coverRemoves:           true,
		visibleReadsAfterWrite: 2,
		absentErr:              sdkerrors.NewServerError(500, `{"Code":"InternalError","Message":"read failed"}`, ""),
		absentErrAfterCalls:    3,
	}
	err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "read failed")
	assert.Equal(t, []string{"Cover"}, access.modes, "the write happens before the failing poll read")
	assert.GreaterOrEqual(t, access.groupAbsentCalls, 4, "the poll must read again before the error is surfaced")
}

// A read error that only appears while polling after the Delete fallback write
// must reach the caller instead of being reported as the group still existing.
func TestUnitAliCloudDBInstanceDeleteSecurityIpsPostDeletePollReadErrorPropagates(t *testing.T) {
	fastAbsencePolling(t)
	access := &fakeSecurityIpsGroupAccess{
		present:                true,
		coverErr:               sdkerrors.NewServerError(500, `{"Code":"InternalError","Message":"cover failed"}`, ""),
		deleteRemoves:          true,
		visibleReadsAfterWrite: 1,
		absentErr:              sdkerrors.NewServerError(500, `{"Code":"InternalError","Message":"read failed"}`, ""),
		absentErrAfterCalls:    2,
	}
	err := deleteDBSecurityIpsGroup("rm-test", "office", "10.0.0.1", time.Minute, access)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "read failed")
	assert.Equal(t, []string{"Cover", "Delete"}, access.modes, "the fallback write happens before the failing poll read")
	assert.GreaterOrEqual(t, access.groupAbsentCalls, 3, "the poll must read again before the error is surfaced")
}

func TestUnitAliCloudDBInstanceLifecycleBudget(t *testing.T) {
	left, ok := remainingLifecycleBudget(time.Now().Add(time.Minute))
	assert.True(t, ok)
	assert.True(t, left > 0 && left <= time.Minute)

	left, ok = remainingLifecycleBudget(time.Now().Add(-time.Second))
	assert.False(t, ok)
	assert.True(t, left <= 0)
}

func TestUnitAliCloudDBInstanceStateRefreshWithinDeadlineExhausted(t *testing.T) {
	service := &RdsService{}
	refresh := service.dbInstanceStateRefreshFuncWithinDeadline("rm-test", []string{"Deleting"}, time.Now().Add(-time.Second))
	_, _, err := refresh()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "budget is exhausted")
}

type fakeSecurityIpsReader struct {
	called bool
	got    time.Duration
}

func (f *fakeSecurityIpsReader) DescribeDBSecurityIpsWithTimeout(instanceId string, timeout time.Duration) ([]interface{}, error) {
	f.called = true
	f.got = timeout
	return []interface{}{}, nil
}

func TestUnitAliCloudDBInstanceEntryReadUsesRemainingBudget(t *testing.T) {
	reader := &fakeSecurityIpsReader{}
	_, err := loadDBInstanceIpArraysWithinBudget(reader, "rm-test", 2*time.Second)
	assert.NoError(t, err)
	assert.True(t, reader.called)
	assert.Equal(t, 2*time.Second, reader.got)
}

func TestUnitAliCloudDBInstanceEntryReadBudgetExhausted(t *testing.T) {
	reader := &fakeSecurityIpsReader{}
	_, err := loadDBInstanceIpArraysWithinBudget(reader, "rm-test", 0)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "budget is exhausted")
	assert.False(t, reader.called, "an exhausted budget must abort before any read or write")
}

func TestUnitAliCloudDBInstanceTemplateGroupNames(t *testing.T) {
	ipArrays := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "office", "DBInstanceIPArrayAttribute": ""},
		map[string]interface{}{"DBInstanceIPArrayName": "tmpl_template_suffix", "DBInstanceIPArrayAttribute": "template"},
		map[string]interface{}{"DBInstanceIPArrayName": "", "DBInstanceIPArrayAttribute": "template"},
		"not-a-map",
	}
	assert.Equal(t, map[string]bool{"tmpl_template_suffix": true}, templateDBInstanceIpArrayGroupNames(ipArrays))
	assert.Empty(t, templateDBInstanceIpArrayGroupNames(nil))
}

func TestUnitAliCloudDBInstanceTemplateGroupConflict(t *testing.T) {
	protected := map[string]bool{"tmpl_template_suffix": true}

	name, conflict := findDBInstanceIpArrayTemplateConflict([]string{"office", "tmpl_template_suffix"}, protected)
	assert.True(t, conflict)
	assert.Equal(t, "tmpl_template_suffix", name)

	name, conflict = findDBInstanceIpArrayTemplateConflict([]string{"office", "partner"}, protected)
	assert.False(t, conflict)
	assert.Empty(t, name)
}

type fakeDBInstanceReadResult struct {
	object map[string]interface{}
	err    error
}

type fakeDBInstanceExistenceReader struct {
	responses []fakeDBInstanceReadResult
	calls     int
	budgets   []time.Duration
}

func (f *fakeDBInstanceExistenceReader) DescribeDBInstanceWithTimeout(id string, timeout time.Duration) (map[string]interface{}, error) {
	f.budgets = append(f.budgets, timeout)
	index := f.calls
	f.calls++
	if index < len(f.responses) {
		return f.responses[index].object, f.responses[index].err
	}
	return nil, dbInstanceNotFoundError(id)
}

func dbInstanceNotFoundError(id string) error {
	return WrapErrorf(sdkerrors.NewServerError(404, `{"Code":"InvalidDBInstanceName.NotFound","Message":"instance not found"}`, ""), NotFoundMsg, id, "request-id")
}

// fastDeleteWait shrinks the delete poll interval so the wait loop does not
// spend the production interval in real time.
func fastDeleteWait(t *testing.T) {
	t.Helper()
	oldInterval := dbInstanceDeletePollInterval
	dbInstanceDeletePollInterval = time.Millisecond
	t.Cleanup(func() { dbInstanceDeletePollInterval = oldInterval })
}

func TestUnitAliCloudDBInstanceDeleteWaitSucceedsOnNotFound(t *testing.T) {
	fastDeleteWait(t)
	reader := &fakeDBInstanceExistenceReader{responses: []fakeDBInstanceReadResult{{err: dbInstanceNotFoundError("rm-test")}}}
	err := waitForDBInstanceDeleted(reader, "rm-test", time.Minute)
	assert.NoError(t, err)
	assert.Equal(t, 1, reader.calls, "an absent instance must end the wait on the first read")
}

// The instance can outlive DeleteDBInstance, and a released instance reports an
// empty task list, so the wait must keep reading the instance itself until the
// lookup confirms it is gone. Every read must receive less budget than the one
// before it, so an implementation that rebuilds the full timeout per round
// cannot pass this test.
func TestUnitAliCloudDBInstanceDeleteWaitPollsWhileInstanceExists(t *testing.T) {
	fastDeleteWait(t)
	dbInstanceDeletePollInterval = 5 * time.Millisecond
	reader := &fakeDBInstanceExistenceReader{responses: []fakeDBInstanceReadResult{
		{object: map[string]interface{}{"DBInstanceStatus": "Deleting"}},
		{object: map[string]interface{}{"DBInstanceStatus": "Deleting"}},
		{err: dbInstanceNotFoundError("rm-test")},
	}}
	err := waitForDBInstanceDeleted(reader, "rm-test", time.Minute)
	assert.NoError(t, err)
	assert.Equal(t, 3, reader.calls)
	assert.GreaterOrEqual(t, len(reader.budgets), 3)
	for i := 1; i < len(reader.budgets); i++ {
		assert.Less(t, reader.budgets[i], reader.budgets[i-1], "each read must spend the remaining delete budget, never a rebuilt timeout")
	}
}

func TestUnitAliCloudDBInstanceDeleteWaitErrorPropagates(t *testing.T) {
	fastDeleteWait(t)
	reader := &fakeDBInstanceExistenceReader{responses: []fakeDBInstanceReadResult{
		{err: sdkerrors.NewServerError(403, `{"Code":"Forbidden.RAM","Message":"permission denied"}`, "")},
	}}
	err := waitForDBInstanceDeleted(reader, "rm-test", time.Minute)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "permission denied")
	assert.Equal(t, 1, reader.calls, "an authorization error must not be retried into absence")
}

// dbInstanceGenericNotFoundError reproduces the production wrapper for a 404
// that is not about this instance: queryDBInstance wraps it with DefaultErrorMsg.
func dbInstanceGenericNotFoundError(id string) error {
	return WrapErrorf(sdkerrors.NewServerError(404, `{"Code":"InvalidClusterKms","Message":"The specified cluster kms is not found."}`, ""), DefaultErrorMsg, id, "DescribeDBInstanceAttribute", AlibabaCloudSdkGoERROR)
}

// A generic 404 from DescribeDBInstanceAttribute does not prove that the
// instance was released. The shared NotFoundError classifier treats any 404 as
// not found, so the wait must apply its own instance-specific check, otherwise
// destroy would report success while the instance still exists.
func TestUnitAliCloudDBInstanceDeleteWaitPropagatesNonInstanceNotFound(t *testing.T) {
	fastDeleteWait(t)
	reader := &fakeDBInstanceExistenceReader{responses: []fakeDBInstanceReadResult{
		{err: dbInstanceGenericNotFoundError("rm-test")},
	}}
	err := waitForDBInstanceDeleted(reader, "rm-test", time.Minute)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "InvalidClusterKms")
	assert.Equal(t, 1, reader.calls, "a non-instance 404 must not be retried into absence")
}

func TestUnitAliCloudDBInstanceAbsenceEvidence(t *testing.T) {
	instanceNotFound := dbInstanceNotFoundError("rm-test")
	emptyListNotFound := WrapErrorf(NotFoundErr("DBInstance", "rm-test"), NotFoundMsg, ProviderERROR)
	genericNotFound := dbInstanceGenericNotFoundError("rm-test")
	permissionDenied := sdkerrors.NewServerError(403, `{"Code":"Forbidden.RAM","Message":"permission denied"}`, "")

	// The shared classifier is deliberately broad: every 404 matches it.
	assert.True(t, NotFoundError(genericNotFound))

	assert.True(t, isDBInstanceAbsent(instanceNotFound), "an instance-specific NotFound code ends the wait")
	assert.True(t, isDBInstanceAbsent(emptyListNotFound), "an empty attribute list is the synthetic instance absence")
	assert.False(t, isDBInstanceAbsent(genericNotFound), "a generic 404 is not instance absence")
	assert.False(t, isDBInstanceAbsent(permissionDenied))
	assert.False(t, isDBInstanceAbsent(nil))
	assert.False(t, isDBInstanceAbsent(fmt.Errorf("plain error")))
}

func TestUnitAliCloudDBInstanceDeleteWaitBudgetExhausted(t *testing.T) {
	reader := &fakeDBInstanceExistenceReader{}
	err := waitForDBInstanceDeleted(reader, "rm-test", 0)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "timeout while waiting")
	assert.Equal(t, 0, reader.calls, "an exhausted budget must abort before any read")
}

type fakeSecurityIpsListReader struct {
	responses [][]interface{}
	errs      []error
	calls     int
}

func (f *fakeSecurityIpsListReader) DescribeDBSecurityIpsWithTimeout(instanceId string, timeout time.Duration) ([]interface{}, error) {
	index := f.calls
	f.calls++
	if index < len(f.errs) && f.errs[index] != nil {
		return nil, f.errs[index]
	}
	if index < len(f.responses) {
		return f.responses[index], nil
	}
	if len(f.responses) == 0 {
		return nil, nil
	}
	return f.responses[len(f.responses)-1], nil
}

func fastConfirmPolling(t *testing.T) {
	t.Helper()
	old := dbSecurityIpsConfirmPollInterval
	dbSecurityIpsConfirmPollInterval = time.Millisecond
	t.Cleanup(func() { dbSecurityIpsConfirmPollInterval = old })
}

func TestUnitAliCloudDBInstanceConfirmWriteRequiresReadBack(t *testing.T) {
	fastConfirmPolling(t)
	missing := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "office", "SecurityIPList": "10.10.10.0/24"},
	}
	written := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "office", "SecurityIPList": "10.10.12.0/24,10.10.10.0/24"},
	}
	reader := &fakeSecurityIpsListReader{responses: [][]interface{}{missing, written}}
	ips, err := confirmDBInstanceIpArrayWritten(reader, "rm-test", "office", "10.10.10.0/24,10.10.12.0/24", time.Minute)
	assert.NoError(t, err)
	assert.Equal(t, "10.10.10.0/24,10.10.12.0/24", ips)
	assert.Equal(t, 2, reader.calls, "a stale read must not advance ownership")
}

func TestUnitAliCloudDBInstanceConfirmWriteTimesOutWithoutReadBack(t *testing.T) {
	fastConfirmPolling(t)
	other := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "office", "SecurityIPList": "10.10.99.0/24"},
	}
	reader := &fakeSecurityIpsListReader{responses: [][]interface{}{other}}
	_, err := confirmDBInstanceIpArrayWritten(reader, "rm-test", "office", "10.10.10.0/24", time.Now().Add(20*time.Millisecond))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "could not be read back")
}

func TestUnitAliCloudDBInstanceConfirmWritePropagatesReadError(t *testing.T) {
	fastConfirmPolling(t)
	readErr := fmt.Errorf("network unreachable")
	reader := &fakeSecurityIpsListReader{errs: []error{readErr}}
	_, err := confirmDBInstanceIpArrayWritten(reader, "rm-test", "office", "10.10.10.0/24", time.Minute)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "network unreachable")
}

func cloneCtyObject(base map[string]cty.Value) map[string]cty.Value {
	result := make(map[string]cty.Value, len(base))
	for key, value := range base {
		result[key] = value
	}
	return result
}

func dbInstanceIpArraySetValue(setType cty.Type, groups map[string][]string) cty.Value {
	elementType := setType.ElementType()
	attributeTypes := elementType.AttributeTypes()
	values := make([]cty.Value, 0, len(groups))
	for name, ips := range groups {
		ipValues := make([]cty.Value, 0, len(ips))
		for _, ip := range ips {
			ipValues = append(ipValues, cty.StringVal(ip))
		}
		attributes := make(map[string]cty.Value, len(attributeTypes))
		for attribute, attributeType := range attributeTypes {
			attributes[attribute] = cty.NullVal(attributeType)
		}
		attributes["name"] = cty.StringVal(name)
		attributes["security_ips"] = cty.SetVal(ipValues)
		values = append(values, cty.ObjectVal(attributes))
	}
	return cty.SetVal(values)
}

func mustMsgpackValue(t *testing.T, value cty.Value, valueType cty.Type) []byte {
	t.Helper()
	raw, err := msgpack.Marshal(value, valueType)
	if err != nil {
		t.Fatalf("marshal cty value: %s", err)
	}
	return raw
}

func diagnosticsHaveError(diagnostics []*tfprotov5.Diagnostic) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic != nil && diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			return true
		}
	}
	return false
}

// TestUnitAliCloudDBInstanceApplyRefusalKeepsOwnershipRecord runs the real
// provider resource through the SDK gRPC ApplyResourceChange path. It proves
// two things at the protocol boundary:
//   - a failed apply still returns the wholly-known planned block set in state
//     (SDK normalizeNullValues picks the planned value for TypeSet);
//   - the computed ownership map keeps only the previously confirmed groups,
//     so recovery never deletes the phantom unmanaged group.
func TestUnitAliCloudDBInstanceApplyRefusalKeepsOwnershipRecord(t *testing.T) {
	res := resourceAliCloudDBInstance()
	originalUpdate := res.Update
	t.Cleanup(func() { res.Update = originalUpdate })
	res.Update = func(d *schema.ResourceData, meta interface{}) error {
		d.Partial(true)
		return fmt.Errorf(`db_instance_ip_arrays cannot manage group "external": it already exists on the instance but is not managed by this resource`)
	}

	provider := &schema.Provider{ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res}}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()

	base := make(map[string]cty.Value, len(attributeTypes))
	for name, attributeType := range attributeTypes {
		base[name] = cty.NullVal(attributeType)
	}
	base["id"] = cty.StringVal("rm-test")
	base["engine"] = cty.StringVal("MySQL")
	base["engine_version"] = cty.StringVal("8.0")
	base["instance_type"] = cty.StringVal("rds.mysql.s2.large")
	base["instance_storage"] = cty.NumberIntVal(20)

	prior := cloneCtyObject(base)
	prior["db_instance_ip_arrays"] = dbInstanceIpArraySetValue(attributeTypes["db_instance_ip_arrays"], map[string][]string{
		"office": {"10.10.10.0/24"},
	})
	prior["db_instance_ip_arrays_managed"] = cty.MapVal(map[string]cty.Value{
		"office": cty.StringVal("10.10.10.0/24"),
	})

	planned := cloneCtyObject(base)
	planned["db_instance_ip_arrays"] = dbInstanceIpArraySetValue(attributeTypes["db_instance_ip_arrays"], map[string][]string{
		"office":   {"10.10.10.0/24"},
		"external": {"10.0.0.6"},
	})
	planned["db_instance_ip_arrays_managed"] = cty.UnknownVal(attributeTypes["db_instance_ip_arrays_managed"])

	config := cloneCtyObject(base)
	config["db_instance_ip_arrays"] = planned["db_instance_ip_arrays"]

	priorValue := cty.ObjectVal(prior)
	plannedValue := cty.ObjectVal(planned)
	configValue := cty.ObjectVal(config)

	response, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:     "alicloud_db_instance",
		PriorState:   &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, priorValue, valueType)},
		PlannedState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, plannedValue, valueType)},
		Config:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, configValue, valueType)},
	})
	assert.NoError(t, err)
	assert.True(t, diagnosticsHaveError(response.Diagnostics), "the refusal must surface an error diagnostic")
	assert.NotNil(t, response.NewState)

	newValue, err := msgpack.Unmarshal(response.NewState.MsgPack, valueType)
	assert.NoError(t, err)

	arrays := newValue.GetAttr("db_instance_ip_arrays")
	assert.Equal(t, 2, arrays.LengthInt(), "the planned block set is expected to reach state")
	plannedNames := make(map[string]bool, arrays.LengthInt())
	for _, item := range arrays.AsValueSlice() {
		plannedNames[item.GetAttr("name").AsString()] = true
	}
	assert.True(t, plannedNames["external"])

	managed := newValue.GetAttr("db_instance_ip_arrays_managed")
	assert.False(t, managed.IsNull())
	assert.Equal(t, 1, managed.LengthInt(), "only confirmed groups may be recorded as managed")
	assert.Equal(t, "10.10.10.0/24", managed.Index(cty.StringVal("office")).AsString())

	// Recovery after restoring the previous configuration: the ownership record
	// produces no removal for the phantom external group.
	restored := map[string]map[string]interface{}{"office": {"name": "office"}}
	assert.Empty(t, removedDBInstanceIpArrayNames(map[string]string{"office": "10.10.10.0/24"}, restored))
}

func TestUnitAliCloudDBInstanceIncompleteDescribeDoesNotRevokeOwnership(t *testing.T) {
	defaultGroup := []interface{}{
		map[string]interface{}{"DBInstanceIPArrayName": "default", "SecurityIPList": "10.0.0.1"},
	}
	assert.False(t, dbInstanceIpArraysResponseIncomplete(defaultGroup, map[string]string{"office": "10.10.10.0/24"}))
	assert.True(t, dbInstanceIpArraysResponseIncomplete(nil, map[string]string{"office": "10.10.10.0/24"}))
	assert.False(t, dbInstanceIpArraysResponseIncomplete(nil, nil))
}
