package rds

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/go-cty/cty/gocty"
	"github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

// The whitelist unit and protocol tests in this file exercise unexported
// lifecycle helpers (the resource factory, the update/composition functions and
// the process-local RDS endpoint helper). The acceptance file uses package
// rds_test, and a Go file declares one package, so these cases cannot be added
// to resource_alicloud_db_instance_test.go; this internal unit-test file is the
// package's existing convention for tests that need that access.

type ipArrayWriteCall struct {
	name string
	ips  string
}

// fakeIpArrayWriteService records every cloud call the whitelist update makes
// and returns scripted responses, so the write/wait-failure/reconciliation
// flow can be exercised without cloud access.
type fakeIpArrayWriteService struct {
	describes          [][]interface{}
	describeErrs       []error
	describeBudgets    []time.Duration
	templateDelay      time.Duration
	linkedTemplates    []interface{}
	linkedErr          error
	linkedCalls        int
	operationDeadlines []time.Time
	modifyCalls        []ipArrayWriteCall
	modifyBudgets      []time.Duration
	modifyErrs         []error
	deleteCalls        []ipArrayWriteCall
	deleteBudgets      []time.Duration
	deleteErrs         []error
	deleteAbsence      []bool
}

func (f *fakeIpArrayWriteService) DescribeDBSecurityIpsWithTimeout(instanceId string, timeout time.Duration) ([]interface{}, error) {
	f.describeBudgets = append(f.describeBudgets, timeout)
	f.operationDeadlines = append(f.operationDeadlines, time.Now().Add(timeout))
	index := len(f.describeBudgets) - 1
	if index < len(f.describeErrs) && f.describeErrs[index] != nil {
		return nil, f.describeErrs[index]
	}
	if index < len(f.describes) {
		return f.describes[index], nil
	}
	if len(f.describes) == 0 {
		return nil, nil
	}
	return f.describes[len(f.describes)-1], nil
}

func (f *fakeIpArrayWriteService) DescribeDBSecurityIpsWithContext(ctx context.Context, instanceId string, timeout time.Duration) ([]interface{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return f.DescribeDBSecurityIpsWithTimeout(instanceId, timeout)
}

func (f *fakeIpArrayWriteService) DescribeInstanceLinkedWhitelistTemplateWithTimeout(instanceId string, timeout time.Duration) (map[string]interface{}, error) {
	f.linkedCalls++
	f.operationDeadlines = append(f.operationDeadlines, time.Now().Add(timeout))
	time.Sleep(f.templateDelay)
	if f.linkedErr != nil {
		return nil, f.linkedErr
	}
	templates := f.linkedTemplates
	if templates == nil {
		templates = []interface{}{}
	}
	return map[string]interface{}{"Templates": templates}, nil
}

func (f *fakeIpArrayWriteService) ModifyDBSecurityIpsGroup(instanceId, groupName, ips string, timeout time.Duration) error {
	f.modifyCalls = append(f.modifyCalls, ipArrayWriteCall{name: groupName, ips: ips})
	f.modifyBudgets = append(f.modifyBudgets, timeout)
	f.operationDeadlines = append(f.operationDeadlines, time.Now().Add(timeout))
	index := len(f.modifyCalls) - 1
	if index < len(f.modifyErrs) {
		return f.modifyErrs[index]
	}
	return nil
}

func (f *fakeIpArrayWriteService) DeleteDBSecurityIpsGroup(instanceId, groupName, currentIps string, timeout time.Duration) (bool, error) {
	f.deleteCalls = append(f.deleteCalls, ipArrayWriteCall{name: groupName, ips: currentIps})
	f.deleteBudgets = append(f.deleteBudgets, timeout)
	index := len(f.deleteCalls) - 1
	var err error
	if index < len(f.deleteErrs) {
		err = f.deleteErrs[index]
	}
	absent := err == nil
	if index < len(f.deleteAbsence) {
		absent = f.deleteAbsence[index]
	}
	return absent, err
}

func ipArrayCloudGroup(name, ips string) map[string]interface{} {
	return map[string]interface{}{
		"DBInstanceIPArrayName":      name,
		"SecurityIPList":             ips,
		"DBInstanceIPArrayAttribute": "",
	}
}

func ipArrayConfigGroup(name string, ips ...string) map[string]interface{} {
	values := make([]interface{}, 0, len(ips))
	for _, ip := range ips {
		values = append(values, ip)
	}
	return map[string]interface{}{"name": name, "security_ips": values}
}

func testIpArrayUpdateResource(t *testing.T, groups []interface{}, managed map[string]string) *schema.ResourceData {
	t.Helper()
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, map[string]interface{}{
		"engine":                "MySQL",
		"engine_version":        "8.0",
		"instance_type":         "rds.mysql.s2.large",
		"instance_storage":      20,
		"db_instance_ip_arrays": groups,
	})
	d.SetId("rm-test")
	if managed != nil {
		if err := setDBInstanceIpArraysManaged(d, managed); err != nil {
			t.Fatalf("seed ownership record: %s", err)
		}
	}
	return d
}

// A failed apply records the prior state, so a new group is removed and a
// previously managed group whose changed addresses were confirmed is restored.
// The original error is still returned.
func TestUnitAliCloudDBInstanceFailedApplyRollsBackNewGroup(t *testing.T) {
	fastConfirmPolling(t)
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.11.0/24"),
		ipArrayConfigGroup("office2", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24"), ipArrayCloudGroup("office2", "10.10.20.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24"), ipArrayCloudGroup("office2", "10.10.20.0/24")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
		},
		modifyErrs: []error{nil, fmt.Errorf("timeout while waiting for state to become 'Running'"), nil},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Running")

	managed := dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed"))
	assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, managed, "a failed apply must keep the prior ownership record")
	assert.Equal(t, []ipArrayWriteCall{{name: "office2", ips: "10.10.20.0/24"}}, svc.deleteCalls, "rollback must pass the confirmed addresses so the Delete fallback can run")
	assert.Equal(t, []ipArrayWriteCall{
		{name: "office", ips: "10.10.11.0/24"},
		{name: "office2", ips: "10.10.20.0/24"},
		{name: "office", ips: "10.10.10.0/24"},
	}, svc.modifyCalls, "the confirmed change to the existing managed group must also be restored")
}

func TestUnitAliCloudDBInstanceFailedApplyRestoresRemovedGroupFromCloudBefore(t *testing.T) {
	fastConfirmPolling(t)
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office2", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})
	assert.NoError(t, d.Set("db_instance_ip_arrays_managed", map[string]string{"office": "10.10.10.0/24"}), "seed the raw ownership representation written by the previous provider")

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{ipArrayCloudGroup("office2", "10.10.20.0/24")},
			{ipArrayCloudGroup("office2", "10.10.20.0/24")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
		},
		modifyErrs: []error{fmt.Errorf("timeout while waiting for state to become 'Running'"), nil},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Running")
	assert.Equal(t, []ipArrayWriteCall{
		{name: "office", ips: "10.10.11.0/24"},
		{name: "office2", ips: "10.10.20.0/24"},
	}, svc.deleteCalls)
	assert.Equal(t, []ipArrayWriteCall{
		{name: "office2", ips: "10.10.20.0/24"},
		{name: "office", ips: "10.10.11.0/24"},
	}, svc.modifyCalls, "a deleted managed group must be recreated with its actual pre-apply cloud addresses instead of stale ownership")
}

func TestUnitAliCloudDBInstanceDeleteErrorConfirmedAbsentRestoresOldGroup(t *testing.T) {
	fastConfirmPolling(t)
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office2", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
		},
		deleteErrs:    []error{fmt.Errorf("delete response lost")},
		deleteAbsence: []bool{true},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "delete response lost")
	assert.Equal(t, []ipArrayWriteCall{{name: "office", ips: "10.10.10.0/24"}}, svc.modifyCalls, "a confirmed deleted managed group must be recreated and read back")
	assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
}

func TestUnitAliCloudDBInstanceDeleteErrorUnconfirmedRestoresCloudBefore(t *testing.T) {
	fastConfirmPolling(t)
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office2", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{ipArrayCloudGroup("office", "10.10.12.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
		},
		deleteErrs:    []error{fmt.Errorf("read-back failed")},
		deleteAbsence: []bool{false},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "read-back failed")
	assert.Equal(t, []ipArrayWriteCall{{name: "office", ips: "10.10.11.0/24"}}, svc.modifyCalls, "an authoritative read after the delete error must restore the actual pre-apply cloud addresses, not stale ownership or changed content")
	assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
}

func TestUnitAliCloudDBInstanceDeleteErrorMissingGroupIsNotRecreated(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office2", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
		},
		deleteErrs:    []error{fmt.Errorf("delete response lost")},
		deleteAbsence: []bool{false},
	}
	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "does not contain previously managed group")
	assert.Contains(t, err.Error(), "removal outcome is unknown")
	assert.Empty(t, svc.modifyCalls, "an incomplete response must not trigger recreation")
}

func TestUnitAliCloudDBInstanceDeleteErrorProtectedGroupIsNotRestored(t *testing.T) {
	d := testIpArrayUpdateResource(t, nil, map[string]string{"office": "10.10.10.0/24"})
	protected := ipArrayCloudGroup("office", "10.10.12.0/24")
	protected["DBInstanceIPArrayAttribute"] = "hidden"
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{protected},
		},
		deleteErrs:    []error{fmt.Errorf("delete response lost")},
		deleteAbsence: []bool{false},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "nonempty attribute")
	assert.Empty(t, svc.modifyCalls, "a group that acquired a protected attribute must not be restored even when ownership is stale")
	assert.Empty(t, svc.deleteCalls[1:], "a protected group must not be deleted again during rollback")
	assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
}

func TestUnitAliCloudDBInstanceGeneralRollbackDoesNotWriteProtectedGroups(t *testing.T) {
	for _, tc := range []struct {
		name          string
		managedBefore map[string]string
		confirmed     map[string]string
		group         string
	}{
		{
			name:          "existing group restoration",
			managedBefore: map[string]string{"office": "10.10.10.0/24"},
			confirmed:     map[string]string{"office": "10.10.20.0/24"},
			group:         "office",
		},
		{
			name:      "created group cleanup",
			confirmed: map[string]string{"partner": "10.10.20.0/24"},
			group:     "partner",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := testIpArrayUpdateResource(t, nil, nil)
			protected := ipArrayCloudGroup(tc.group, "10.10.20.0/24")
			protected["DBInstanceIPArrayAttribute"] = "template"
			svc := &fakeIpArrayWriteService{describes: [][]interface{}{{protected}}}
			cause := fmt.Errorf("original apply failure")

			err := rollbackNewDBInstanceIpArrays(d, svc, tc.managedBefore, map[string]string{}, tc.confirmed, map[string]string{}, time.Now().Add(time.Minute), cause)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "original apply failure")
			assert.Contains(t, err.Error(), "nonempty attribute")
			assert.Empty(t, svc.modifyCalls)
			assert.Empty(t, svc.deleteCalls)
		})
	}
}

// When the read-back cannot tell whether the write was applied, nothing may be
// claimed or deleted on the strength of the planned value; the error must say
// that the group needs an outside check.
func TestUnitAliCloudDBInstanceUnresolvedWriteIsNotClaimed(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.20.0/24"),
	}, nil)

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
		},
		describeErrs: []error{nil, nil, fmt.Errorf("network unreachable")},
		modifyErrs:   []error{fmt.Errorf("connection reset by peer")},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "connection reset by peer")
	assert.Contains(t, err.Error(), "must be checked outside Terraform")

	managed := dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed"))
	assert.Empty(t, managed, "an unresolved write must not be claimed")
	assert.Empty(t, svc.deleteCalls, "an unresolved write must not be removed")
}

// A rejected write (permission error) leaves the group absent; the original
// error is returned unchanged and nothing is claimed.
func TestUnitAliCloudDBInstanceRejectedWriteKeepsOriginalError(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.20.0/24"),
	}, nil)

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
		},
		modifyErrs: []error{fmt.Errorf("Forbidden.RAM: you are not authorized to perform this operation")},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Forbidden.RAM")
	assert.NotContains(t, err.Error(), "unknown")
	assert.NotContains(t, err.Error(), "outside Terraform")
	assert.Empty(t, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
	assert.Empty(t, svc.deleteCalls)
}

// If a write for a new group leaves unexpected content, the group this update
// created is removed instead of becoming an unowned orphan.
func TestUnitAliCloudDBInstanceUnexpectedNewGroupIsRemoved(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("newgrp", "10.10.20.0/24"),
	}, nil)

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1"), ipArrayCloudGroup("newgrp", "10.99.99.0/24")},
		},
		modifyErrs: []error{fmt.Errorf("timeout while waiting for state to become 'Running'")},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Empty(t, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
	assert.Equal(t, []ipArrayWriteCall{{name: "newgrp", ips: "10.99.99.0/24"}}, svc.deleteCalls)
}

// If a managed group is left with unexpected content, its previous content is
// restored and the ownership record is kept unchanged.
func TestUnitAliCloudDBInstanceUnexpectedExistingGroupRestoresCloudBefore(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
			{ipArrayCloudGroup("office", "10.99.99.0/24")},
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
		},
		modifyErrs: []error{fmt.Errorf("timeout while waiting for state to become 'Running'")},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
	assert.Equal(t, []ipArrayWriteCall{
		{name: "office", ips: "10.10.20.0/24"},
		{name: "office", ips: "10.10.11.0/24"},
	}, svc.modifyCalls, "rollback must restore the actual pre-apply cloud content instead of the stale ownership value")
}

func TestUnitAliCloudDBInstanceDeleteErrorUnconfirmedMissingDuringRestoreIsNotRecreated(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office2", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.12.0/24")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
		},
		deleteErrs:    []error{fmt.Errorf("delete response lost")},
		deleteAbsence: []bool{false},
	}
	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "pre-restoration check")
	assert.Contains(t, err.Error(), "does not contain group")
	assert.Empty(t, svc.modifyCalls, "an unconfirmed deletion must not authorize recreation after a later incomplete response")
	assert.Len(t, svc.deleteCalls, 1)
}

func TestUnitAliCloudDBInstancePrecheckSecondReadRejectsUnmanagedGroup(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.10.0/24"),
	}, nil)
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1"), ipArrayCloudGroup("office", "10.0.0.2")},
		},
	}
	err := precheckDBInstanceIpArraysOwnershipWithReader(svc, d, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not managed by this resource")
	assert.Empty(t, svc.modifyCalls)
	assert.Empty(t, svc.deleteCalls)
}

func TestUnitAliCloudDBInstanceWriteErrorSecondReadConfirmsDesiredGroup(t *testing.T) {
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1"), ipArrayCloudGroup("newgrp", "10.10.20.0/24")},
		},
	}
	cause := fmt.Errorf("write response lost")
	confirmed, written, err := resolveDBInstanceIpArrayWrite(svc, "rm-test", "newgrp", "10.10.20.0/24", "", false, time.Now().Add(time.Minute), cause)
	assert.Equal(t, cause, err)
	assert.True(t, written)
	assert.Equal(t, "10.10.20.0/24", confirmed)
	assert.Empty(t, svc.modifyCalls)
	assert.Empty(t, svc.deleteCalls)
}

// The apply-time ownership precheck reads with the caller's remaining budget,
// never with a fresh five-minute window.
func TestUnitAliCloudDBInstancePrecheckUsesRemainingBudget(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.10.0/24"),
	}, nil)
	reader := &fakeSecurityIpsReader{}
	deadline := time.Now().Add(90 * time.Second)

	err := precheckDBInstanceIpArraysOwnershipWithReader(reader, d, deadline)
	assert.NoError(t, err)
	assert.True(t, reader.called)
	assert.LessOrEqual(t, reader.got, 90*time.Second)
	assert.Greater(t, reader.got, 80*time.Second)
}

func TestUnitAliCloudDBInstancePrecheckBudgetExhaustedIssuesNoRead(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.10.0/24"),
	}, nil)
	reader := &fakeSecurityIpsReader{}

	err := precheckDBInstanceIpArraysOwnershipWithReader(reader, d, time.Now().Add(-time.Second))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "budget is exhausted")
	assert.False(t, reader.called, "an exhausted budget must abort before any read")
}

// The precheck and the whitelist writes must share one deadline: the write can
// only receive what is left of the caller's budget, never a rebuilt full update
// timeout.
func TestUnitAliCloudDBInstanceWritesShareTheCallerDeadline(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.10.0/24"),
	}, nil)
	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("default", "10.0.0.1")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
		},
		templateDelay: 20 * time.Millisecond,
	}

	initial := 2 * time.Second
	deadline := time.Now().Add(initial)
	err := precheckDBInstanceIpArraysOwnershipWithReader(svc, d, deadline)
	assert.NoError(t, err)
	err = modifyDBInstanceIpArraysWithService(d, svc, deadline)
	assert.NoError(t, err)

	assert.GreaterOrEqual(t, len(svc.describeBudgets), 2)
	assert.GreaterOrEqual(t, len(svc.modifyBudgets), 1)
	assert.GreaterOrEqual(t, len(svc.operationDeadlines), 4)
	for _, observed := range svc.operationDeadlines {
		assert.WithinDuration(t, deadline, observed, time.Millisecond, "every phase must retain the caller's absolute deadline")
	}
}

func TestUnitAliCloudDBInstanceLinkedTemplatePrecheckRejectsBeforeWrites(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.10.0/24"),
	}, nil)
	svc := &fakeIpArrayWriteService{
		describes:       [][]interface{}{{ipArrayCloudGroup("default", "10.0.0.1")}},
		linkedTemplates: []interface{}{map[string]interface{}{"TemplateId": 1}},
	}

	err := precheckDBInstanceIpArraysOwnershipWithReader(svc, d, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "external whitelist template")
	assert.Equal(t, 1, svc.linkedCalls)
	assert.Empty(t, svc.modifyCalls)
	assert.Empty(t, svc.deleteCalls)
}

func TestUnitAliCloudDBInstanceFinalRemovalRunsLinkedTemplatePrecheck(t *testing.T) {
	d := testIpArrayUpdateResource(t, nil, map[string]string{"office": "10.10.10.0/24"})
	svc := &fakeIpArrayWriteService{
		describes:       [][]interface{}{{ipArrayCloudGroup("office", "10.10.10.0/24")}},
		linkedTemplates: []interface{}{map[string]interface{}{"TemplateId": 1}},
	}

	err := precheckDBInstanceIpArraysOwnershipWithReader(svc, d, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "external whitelist template")
	assert.Equal(t, 1, svc.linkedCalls)
	assert.Empty(t, svc.modifyCalls)
	assert.Empty(t, svc.deleteCalls)
}

func TestUnitAliCloudDBInstanceLinkedTemplatePrecheckCancelsInFlightRead(t *testing.T) {
	var calls int32
	requestCancelled := make(chan struct{})
	release := make(chan struct{})
	var cancelledOnce sync.Once
	defer close(release)
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		if action != "DescribeInstanceLinkedWhitelistTemplate" {
			t.Errorf("the timed-out linked-template precheck must not issue another operation: %s", action)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		atomic.AddInt32(&calls, 1)
		select {
		case <-r.Context().Done():
			cancelledOnce.Do(func() { close(requestCancelled) })
		case <-release:
		case <-time.After(3 * time.Second):
		}
	})
	service := &RdsService{client}

	start := time.Now()
	_, err := service.DescribeInstanceLinkedWhitelistTemplateWithTimeout("rm-test", time.Second)
	assert.Error(t, err)
	assert.Less(t, time.Since(start), 5*time.Second, "the in-flight template request must stop at the shared deadline")
	select {
	case <-requestCancelled:
	case <-time.After(5 * time.Second):
		t.Fatal("the template HTTP request did not observe its deadline")
	}
	time.Sleep(100 * time.Millisecond)
	assert.Equal(t, int32(1), atomic.LoadInt32(&calls), "a timed-out request must not be retried")
}

func TestUnitAliCloudDBInstanceLinkedTemplateReadRetriesWithinDeadline(t *testing.T) {
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if action := r.Form.Get("Action"); action != "DescribeInstanceLinkedWhitelistTemplate" {
			t.Errorf("unexpected action: %s", action)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if atomic.AddInt32(&calls, 1) == 1 {
			writeRdsError(t, w, 500, "ServiceUnavailable")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"Data": map[string]interface{}{"Templates": []interface{}{map[string]interface{}{"TemplateId": 1, "TemplateName": "tmpl"}}},
		}); err != nil {
			t.Error(err)
		}
	})
	service := &RdsService{client}
	linked, err := service.DescribeInstanceLinkedWhitelistTemplateWithTimeout("rm-test", 10*time.Second)
	if assert.NoError(t, err) {
		assert.Len(t, linked["Templates"], 1)
		assert.Equal(t, []int{1}, linked["TemplateIds"])
	}
	assert.Equal(t, int32(2), atomic.LoadInt32(&calls), "a transient failure must retain its retry within the deadline")
}

// A cancelled plan issues no ownership read.
func TestUnitAliCloudDBInstancePlanOwnershipReadHonorsCancellation(t *testing.T) {
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		writeRdsError(t, w, 500, "ServiceUnavailable")
	})
	reader := &RdsService{client}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := describeDBSecurityIpsWithinContext(ctx, reader, "rm-test", time.Minute)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cancelled")
	assert.Equal(t, int32(0), atomic.LoadInt32(&calls), "a cancelled plan must not read the cloud")
}

// An empty group list is an incomplete response, not proof that a rejected
// write changed nothing, so the outcome stays unknown for a new group too.
func TestUnitAliCloudDBInstanceEmptyGroupListLeavesOutcomeUnknown(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("newgrp", "10.10.20.0/24"),
	}, nil)

	svc := &fakeIpArrayWriteService{
		describes:  [][]interface{}{{ipArrayCloudGroup("default", "10.0.0.1")}, {ipArrayCloudGroup("default", "10.0.0.1")}, {}},
		modifyErrs: []error{fmt.Errorf("Forbidden.RAM: you are not authorized to perform this operation")},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Forbidden.RAM")
	assert.Contains(t, err.Error(), "must be checked outside Terraform")
	assert.Empty(t, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
	assert.Empty(t, svc.deleteCalls, "an unknown outcome must not delete anything")
}

// A failed write that left the previous content untouched claims nothing and
// rewrites nothing.
func TestUnitAliCloudDBInstanceFailedWriteWithUnchangedContentDoesNotCompensate(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
		},
		modifyErrs: []error{fmt.Errorf("timeout while waiting for state to become 'Running'")},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Equal(t, []ipArrayWriteCall{{name: "office", ips: "10.10.20.0/24"}}, svc.modifyCalls)
	assert.Empty(t, svc.deleteCalls)
	assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
}

type blockingSecurityIpsReader struct {
	started   chan struct{}
	release   chan struct{}
	cancelled chan struct{}
}

func (b *blockingSecurityIpsReader) DescribeDBSecurityIpsWithTimeout(instanceId string, timeout time.Duration) ([]interface{}, error) {
	close(b.started)
	<-b.release
	return []interface{}{}, nil
}

// DescribeDBSecurityIpsWithContext stops as soon as the plan is cancelled, so
// the read no longer keeps running after the caller returned.
func (b *blockingSecurityIpsReader) DescribeDBSecurityIpsWithContext(ctx context.Context, instanceId string, timeout time.Duration) ([]interface{}, error) {
	close(b.started)
	select {
	case <-ctx.Done():
		if b.cancelled != nil {
			close(b.cancelled)
		}
		return nil, ctx.Err()
	case <-b.release:
		return []interface{}{}, nil
	}
}

// A plan cancelled while the ownership read is in flight returns the
// cancellation instead of waiting for the read, and the read itself observes the
// cancellation instead of retrying in the background.
func TestUnitAliCloudDBInstancePlanOwnershipReadStopsWhenCancelledInFlight(t *testing.T) {
	reader := &blockingSecurityIpsReader{started: make(chan struct{}), release: make(chan struct{}), cancelled: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() {
		_, err := describeDBSecurityIpsWithinContext(ctx, reader, "rm-test", time.Minute)
		done <- err
	}()
	<-reader.started
	cancel()

	err := <-done
	defer close(reader.release)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cancelled while reading")

	select {
	case <-reader.cancelled:
	case <-time.After(5 * time.Second):
		t.Fatal("the underlying read must observe the plan cancellation instead of continuing")
	}
}

// An empty entry read cannot be trusted: declaring a group must abort before
// any write or delete instead of assuming the instance has no groups.
func TestUnitAliCloudDBInstanceEmptyEntryReadBlocksWrites(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.20.0/24"),
	}, nil)
	svc := &fakeIpArrayWriteService{describes: [][]interface{}{{}}}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "incomplete")
	assert.Empty(t, svc.modifyCalls, "an empty response must not drive a write")
	assert.Empty(t, svc.deleteCalls, "an empty response must not drive a delete")
}

// The apply precheck also refuses to judge ownership from an empty read, so a
// truncated response cannot allow an unmanaged group to be taken over.
func TestUnitAliCloudDBInstancePrecheckEmptyReadRefusesUpdate(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.20.0/24"),
	}, nil)
	svc := &fakeIpArrayWriteService{describes: [][]interface{}{{}}}

	err := precheckDBInstanceIpArraysOwnershipWithReader(svc, d, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "incomplete")
	assert.Empty(t, svc.modifyCalls)
}

// A plan cancellation must reach the read itself. The retry loop checks the
// context, so a cancelled plan issues no request instead of retrying in the
// background after the caller has returned.
func TestUnitAliCloudDBInstanceContextReadStopsRetrying(t *testing.T) {
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		writeRdsError(t, w, 500, "ServiceUnavailable")
	})
	service := &RdsService{client}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := service.DescribeDBSecurityIpsWithContext(ctx, "rm-test", time.Minute)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "context canceled")
	assert.Equal(t, int32(0), atomic.LoadInt32(&calls), "a cancelled plan must not issue a request")
}

func TestUnitAliCloudDBInstanceContextReadCancelsInFlightHTTP(t *testing.T) {
	var calls int32
	requestStarted := make(chan struct{})
	requestCancelled := make(chan struct{})
	var startedOnce sync.Once
	var cancelledOnce sync.Once
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if action := r.Form.Get("Action"); action != "DescribeDBInstanceIPArrayList" {
			t.Errorf("unexpected action after cancellation: %s", action)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		atomic.AddInt32(&calls, 1)
		startedOnce.Do(func() { close(requestStarted) })
		select {
		case <-r.Context().Done():
			cancelledOnce.Do(func() { close(requestCancelled) })
		case <-time.After(5 * time.Second):
			t.Error("the in-flight HTTP request did not observe plan cancellation")
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{ipArrayCloudGroup("default", "10.0.0.1")}},
			}); err != nil {
				t.Error(err)
			}
		}
	})
	service := &RdsService{client}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := service.DescribeDBSecurityIpsWithContext(ctx, "rm-test", time.Minute)
		done <- err
	}()
	<-requestStarted
	cancel()

	select {
	case err := <-done:
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "context canceled")
	case <-time.After(5 * time.Second):
		t.Fatal("the whitelist read did not return after plan cancellation")
	}
	select {
	case <-requestCancelled:
	case <-time.After(5 * time.Second):
		t.Fatal("the underlying HTTP request did not observe plan cancellation")
	}
	time.Sleep(4 * time.Second)
	assert.Equal(t, int32(1), atomic.LoadInt32(&calls), "a cancelled in-flight request must not be retried")
}

// Removing a group must not read a truncated group list as proof that the group
// is gone. The service refuses to judge absence from an empty list, so no delete
// write is issued and the ownership record cannot be dropped for a live group.
func TestUnitAliCloudDBInstanceDeleteEmptyListIsNotAbsence(t *testing.T) {
	var modifyCalls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceIPArrayList":
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{}}); err != nil {
				t.Error(err)
			}
		case "ModifySecurityIps":
			atomic.AddInt32(&modifyCalls, 1)
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("unexpected action %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	service := &RdsService{client}

	_, err := service.DeleteDBSecurityIpsGroup("rm-test", "office", "10.10.10.0/24", time.Minute)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "contains no whitelist groups")
	assert.Equal(t, int32(0), atomic.LoadInt32(&modifyCalls), "an empty read must not drive a delete write")
}

// A 404 that is not about the instance keeps its original error during the
// Running refresh. Treating it as an empty state would hide the real cause.
func TestUnitAliCloudDBInstanceRunningRefreshKeepsNonInstanceNotFound(t *testing.T) {
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeRdsError(t, w, http.StatusNotFound, "InvalidClusterKms")
	})
	service := &RdsService{client}

	refresh := service.dbInstanceStateRefreshFuncWithinDeadline("rm-test", []string{"Deleting"}, time.Now().Add(time.Minute))
	object, state, err := refresh()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "InvalidClusterKms")
	assert.Nil(t, object)
	assert.Equal(t, "", state)
}

// An instance-specific not-found stays a valid absence signal for the refresh.
func TestUnitAliCloudDBInstanceRunningRefreshTreatsInstanceNotFoundAsAbsent(t *testing.T) {
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeRdsError(t, w, http.StatusNotFound, "InvalidDBInstanceId.NotFound")
	})
	service := &RdsService{client}

	refresh := service.dbInstanceStateRefreshFuncWithinDeadline("rm-test", []string{"Deleting"}, time.Now().Add(time.Minute))
	object, state, err := refresh()
	assert.NoError(t, err)
	assert.Nil(t, object)
	assert.Equal(t, "", state)
}

func dbInstanceIpArraysStateValue(t *testing.T, attributeTypes map[string]cty.Type, arrays map[string][]string, managed map[string]string) cty.Value {
	t.Helper()
	base := make(map[string]cty.Value, len(attributeTypes))
	for name, attributeType := range attributeTypes {
		base[name] = cty.NullVal(attributeType)
	}
	base["id"] = cty.StringVal("rm-test")
	base["engine"] = cty.StringVal("MySQL")
	base["engine_version"] = cty.StringVal("8.0")
	base["instance_type"] = cty.StringVal("rds.mysql.s2.large")
	base["instance_storage"] = cty.NumberIntVal(20)
	// Keep the schema defaults stable so the update only touches the whitelist
	// groups and does not run the pay-type or deletion-protection branches.
	base["instance_charge_type"] = cty.StringVal("Postpaid")
	base["deletion_protection"] = cty.False
	base["db_instance_ip_arrays"] = dbInstanceIpArraySetValue(attributeTypes["db_instance_ip_arrays"], arrays)
	if managed != nil {
		values := make(map[string]cty.Value, len(managed))
		for name, ips := range managed {
			values[dbInstanceIpArraysManagedStateKey(name)] = cty.StringVal(ips)
		}
		base["db_instance_ip_arrays_managed"] = cty.MapVal(values)
	}
	return cty.ObjectVal(base)
}

func dbInstanceIpArraysRawManagedStateValue(t *testing.T, attributeTypes map[string]cty.Type, arrays map[string][]string, managed map[string]string) cty.Value {
	t.Helper()
	value := dbInstanceIpArraysStateValue(t, attributeTypes, arrays, nil)
	attributes := value.AsValueMap()
	raw := make(map[string]cty.Value, len(managed))
	for name, ips := range managed {
		raw[name] = cty.StringVal(ips)
	}
	attributes["db_instance_ip_arrays_managed"] = cty.MapVal(raw)
	return cty.ObjectVal(attributes)
}

func dbInstanceIpArraysProtocolConfig(t *testing.T, res *schema.Resource, config, declaredState cty.Value) cty.Value {
	t.Helper()
	configAttributes := config.AsValueMap()
	for name, attributeSchema := range res.Schema {
		if !attributeSchema.Optional || attributeSchema.Computed || name == "db_instance_ip_arrays" || !configAttributes[name].IsNull() {
			continue
		}
		declared := declaredState.GetAttr(name)
		if !declared.IsNull() {
			configAttributes[name] = declared
			continue
		}
		if attributeSchema.Default != nil {
			defaultValue, err := gocty.ToCtyValue(attributeSchema.Default, declaredState.Type().AttributeType(name))
			if err != nil {
				t.Fatalf("convert schema default for %s: %v", name, err)
			}
			configAttributes[name] = defaultValue
		}
	}
	return cty.ObjectVal(configAttributes)
}

func dbInstanceIpArraysProtocolProposed(res *schema.Resource, config, prior cty.Value) cty.Value {
	proposedAttributes := prior.AsValueMap()
	for name, attributeSchema := range res.Schema {
		configured := config.GetAttr(name)
		if !attributeSchema.Computed || (attributeSchema.Optional && !configured.IsNull()) {
			proposedAttributes[name] = configured
		}
	}
	return cty.ObjectVal(proposedAttributes)
}

func assertDBInstanceIpArraysProtocolConfig(t *testing.T, res *schema.Resource, config, prior, proposed cty.Value, refreshedPrior bool) {
	t.Helper()
	for name, attributeSchema := range res.Schema {
		configured := config.GetAttr(name)
		priorValue := prior.GetAttr(name)
		proposedValue := proposed.GetAttr(name)
		switch {
		case attributeSchema.Computed && !attributeSchema.Optional:
			assert.True(t, configured.IsNull(), "computed-only attribute %s must be null in Config", name)
			assert.True(t, proposedValue.RawEquals(priorValue), "computed-only attribute %s must preserve its refreshed proposed value", name)
		case attributeSchema.Computed && configured.IsNull():
			assert.True(t, proposedValue.RawEquals(priorValue), "omitted Optional+Computed attribute %s must preserve its refreshed proposed value", name)
		default:
			assert.True(t, proposedValue.RawEquals(configured), "configured attribute %s must have the same Config and ProposedNewState value", name)
		}
	}
	if refreshedPrior {
		for _, name := range []string{"db_instance_type", "status", "create_time", "templates"} {
			assert.False(t, prior.GetAttr(name).IsNull(), "the refreshed fixture must contain %s", name)
		}
	}
	assert.False(t, prior.GetAttr("instance_name").IsNull())
	assert.True(t, config.GetAttr("instance_name").RawEquals(prior.GetAttr("instance_name")), "ordinary configured attributes must retain their values")
}

// TestUnitAliCloudDBInstanceApplyFailureRollsBackNewGroup drives the real
// resource Update through the SDK gRPC ApplyResourceChange path against an
// in-process RDS endpoint. An existing managed group is changed and confirmed,
// then the second group write is accepted and its Running wait fails. The apply
// restores the existing group's old addresses and removes the new group. The
// failed state retains the planned set but the computed ownership map keeps its
// prior value. Cover leaves the new group visible, so rollback must pass its
// confirmed addresses to the Delete fallback. The retry then plans the same
// groups without a refusal, whereas an unowned group is refused.
func TestUnitAliCloudDBInstanceApplyFailureRollsBackNewGroup(t *testing.T) {
	var officeIps atomic.Value
	officeIps.Store("10.10.10.0/24")
	var office2Ips atomic.Value
	office2Ips.Store("")
	var failWait int32
	var rolledBack int32
	var deleteAttempts []string
	var officeWrites []string

	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceIPArrayList":
			items := []interface{}{ipArrayCloudGroup("office", officeIps.Load().(string))}
			if ips := office2Ips.Load().(string); ips != "" {
				items = append(items, ipArrayCloudGroup("office2", ips))
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Items": map[string]interface{}{"DBInstanceIPArray": items},
			}); err != nil {
				t.Error(err)
			}
		case "DescribeInstanceLinkedWhitelistTemplate":
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{"Templates": []interface{}{}}}); err != nil {
				t.Error(err)
			}
		case "DescribeDBInstanceAttribute":
			status := "Running"
			if atomic.LoadInt32(&failWait) == 1 {
				status = "Deleting"
			}
			writeRdsParent(w, status)
		case "ModifySecurityIps":
			name := r.Form.Get("DBInstanceIPArrayName")
			ips := r.Form.Get("SecurityIps")
			if name == "office2" {
				switch r.Form.Get("ModifyMode") {
				case "Cover":
					if ips == "" {
						// Cover is accepted but leaves the group visible, which requires
						// the Delete fallback to receive the confirmed addresses.
						atomic.StoreInt32(&failWait, 0)
					} else {
						office2Ips.Store(ips)
						atomic.StoreInt32(&failWait, 1)
					}
				case "Delete":
					deleteAttempts = append(deleteAttempts, r.Form.Get("ModifyMode")+":"+ips)
					if ips == "10.10.20.0/24" {
						office2Ips.Store("")
						atomic.AddInt32(&rolledBack, 1)
					}
				}
			} else {
				officeWrites = append(officeWrites, ips)
				officeIps.Store(ips)
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	res := resourceAliCloudDBInstance()
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), terraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()

	prior := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})
	planned := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.11.0/24"}, "office2": {"10.10.20.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})
	config := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.11.0/24"}, "office2": {"10.10.20.0/24"}}, nil)

	response, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:     "alicloud_db_instance",
		PriorState:   &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
		PlannedState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, planned, valueType)},
		Config:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	t.Logf("apply diagnostics: %v", response.Diagnostics)
	assert.True(t, diagnosticsHaveError(response.Diagnostics), "the Running wait error must surface as a diagnostic")
	assert.NotNil(t, response.NewState)
	newState, err := msgpack.Unmarshal(response.NewState.MsgPack, valueType)
	assert.NoError(t, err)

	managed := newState.GetAttr("db_instance_ip_arrays_managed")
	assert.False(t, managed.IsNull())
	assert.Equal(t, 1, managed.LengthInt(), "a failed apply must keep the prior ownership record")
	assert.Equal(t, "10.10.10.0/24", managed.Index(cty.StringVal(dbInstanceIpArraysManagedStateKey("office"))).AsString())
	assert.Equal(t, "10.10.10.0/24", officeIps.Load().(string), "the failed state and cloud must both retain the prior addresses")
	assert.Equal(t, []string{"10.10.11.0/24", "10.10.10.0/24"}, officeWrites, "the confirmed change must be restored before the error is returned")
	assert.Equal(t, []string{"Delete:10.10.20.0/24"}, deleteAttempts, "rollback must invoke Delete with the confirmed addresses")
	assert.Equal(t, int32(1), atomic.LoadInt32(&rolledBack), "the group created by the failed apply must be rolled back")

	// The rollback leaves the cloud matched to the recorded state, so the retry
	// plans the same two groups again without being refused.
	retryConfig := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.11.0/24"}, "office2": {"10.10.20.0/24"}}, nil)
	retryProposed := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.11.0/24"}, "office2": {"10.10.20.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})
	retryPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, newState, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, retryProposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, retryConfig, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(retryPlan.Diagnostics), "the retry after the rollback must not be refused")
	retryValue, err := msgpack.Unmarshal(retryPlan.PlannedState.MsgPack, valueType)
	assert.NoError(t, err)
	assert.Equal(t, 2, retryValue.GetAttr("db_instance_ip_arrays").LengthInt())

	// Contrast: a group that exists without a recorded owner is still refused,
	// which is the regression this test guards. Model it by putting the group
	// back, as an apply that left an orphan or an outside change would.
	office2Ips.Store("10.10.20.0/24")
	unadvanced := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}, "office2": {"10.10.20.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})
	configNext := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}, "office2": {"10.10.20.0/24"}, "office3": {"10.10.30.0/24"}}, nil)
	proposedUnadvanced := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}, "office2": {"10.10.20.0/24"}, "office3": {"10.10.30.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})
	refused, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, unadvanced, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, proposedUnadvanced, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, configNext, valueType)},
	})
	assert.NoError(t, err)
	assert.True(t, diagnosticsHaveError(refused.Diagnostics), "an unrecorded existing group must be refused")
}

func TestUnitAliCloudDBInstanceNewResourceOwnershipPrecheckPrecedesWrites(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		actions = append(actions, action)
		if action != "DescribeDBInstanceIPArrayList" {
			t.Errorf("the new-resource refusal must precede every other update: %s", action)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{
				map[string]interface{}{"DBInstanceIPArrayName": "DMS", "DBInstanceIPArrayAttribute": "hidden", "SecurityIPList": "100.64.0.0/10"},
			}},
		}); err != nil {
			t.Error(err)
		}
	})
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("DMS", "100.64.0.0/10"),
	}, nil)
	d.MarkNewResource()
	if err := d.Set("deletion_protection", true); err != nil {
		t.Fatal(err)
	}

	err := resourceAliCloudDBInstanceUpdate(d, client)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "nonempty attribute")
	assert.Equal(t, []string{"DescribeDBInstanceIPArrayList"}, actions, "a new instance must run the ownership check before any other field write")
}

func TestUnitAliCloudDBInstanceTemplateConflictsSchema(t *testing.T) {
	res := resourceAliCloudDBInstance()
	assert.Equal(t, []string{"template_id_list"}, res.Schema["db_instance_ip_arrays"].ConflictsWith)
	assert.Equal(t, []string{"db_instance_ip_arrays"}, res.Schema["template_id_list"].ConflictsWith)
}

func TestUnitAliCloudDBInstanceTemplateCoexistencePrecedesWrites(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		actions = append(actions, r.Form.Get("Action"))
		w.WriteHeader(http.StatusBadRequest)
	})
	d := schema.TestResourceDataRaw(t, resourceAliCloudDBInstance().Schema, map[string]interface{}{
		"engine":                "MySQL",
		"engine_version":        "8.0",
		"instance_type":         "rds.mysql.s2.large",
		"instance_storage":      20,
		"instance_charge_type":  "Postpaid",
		"deletion_protection":   true,
		"template_id_list":      []interface{}{1},
		"db_instance_ip_arrays": []interface{}{ipArrayConfigGroup("office", "10.20.0.0/24")},
	})
	d.SetId("rm-test")

	err := resourceAliCloudDBInstanceUpdate(d, client)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "mutually exclusive")
	assert.Empty(t, actions, "the invalid combination must be rejected before reads, writes and template attachment")
}

func TestUnitAliCloudDBInstanceTemplateAdditionExpiredBudgetPrecedesWrites(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		actions = append(actions, r.Form.Get("Action"))
		t.Errorf("an exhausted update budget must precede every read and write: %s", r.Form.Get("Action"))
		w.WriteHeader(http.StatusBadRequest)
	})
	res := resourceAliCloudDBInstance()
	res.Timeouts.Update = schema.DefaultTimeout(-time.Second)
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), terraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()
	withTemplate := func(value cty.Value) cty.Value {
		attributes := value.AsValueMap()
		attributes["template_id_list"] = cty.ListVal([]cty.Value{cty.NumberIntVal(1)})
		return cty.ObjectVal(attributes)
	}
	prior := dbInstanceIpArraysStateValue(t, attributeTypes, nil, nil)
	proposed := withTemplate(prior)
	config := withTemplate(dbInstanceIpArraysStateValue(t, attributeTypes, nil, nil))

	plan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, proposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	if diagnosticsHaveError(plan.Diagnostics) {
		t.Fatalf("plan failed before the apply regression: %v", plan.Diagnostics)
	}
	response, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:       "alicloud_db_instance",
		PriorState:     &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
		PlannedState:   plan.PlannedState,
		PlannedPrivate: plan.PlannedPrivate,
		Config:         &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	if assert.True(t, diagnosticsHaveError(response.Diagnostics), "the exhausted budget must fail the real Apply") {
		assert.Contains(t, response.Diagnostics[0].Summary+response.Diagnostics[0].Detail, "budget is exhausted")
	}
	assert.Empty(t, actions, "only template_id_list changed; an exhausted budget must issue no template read, attach or other field write")
}

func TestUnitAliCloudDBInstanceTemplateSlowAttachSharesDeadlineWithWait(t *testing.T) {
	var attachCalls int32
	var detachCalls int32
	var refreshCalls int32
	var otherWrites int32
	refreshCancelled := make(chan struct{}, 1)
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "AttachWhitelistTemplateToInstance":
			atomic.AddInt32(&attachCalls, 1)
			time.Sleep(600 * time.Millisecond)
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		case "DescribeDBInstanceAttribute":
			atomic.AddInt32(&refreshCalls, 1)
			select {
			case <-r.Context().Done():
				select {
				case refreshCancelled <- struct{}{}:
				default:
				}
			case <-time.After(5 * time.Second):
				t.Error("the instance refresh did not observe the original Update deadline")
				writeRdsParent(w, "Running")
			}
		case "DetachWhitelistTemplateToInstance":
			atomic.AddInt32(&detachCalls, 1)
			w.WriteHeader(http.StatusBadRequest)
		default:
			atomic.AddInt32(&otherWrites, 1)
			t.Errorf("unexpected operation after the shared deadline: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	res := resourceAliCloudDBInstance()
	res.Timeouts.Update = schema.DefaultTimeout(7 * time.Second)
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), terraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()
	withTemplate := func(value cty.Value) cty.Value {
		attributes := value.AsValueMap()
		attributes["template_id_list"] = cty.ListVal([]cty.Value{cty.NumberIntVal(1)})
		return cty.ObjectVal(attributes)
	}
	prior := dbInstanceIpArraysStateValue(t, attributeTypes, nil, nil)
	proposed := withTemplate(prior)
	config := withTemplate(dbInstanceIpArraysStateValue(t, attributeTypes, nil, nil))
	plan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, proposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(plan.Diagnostics), "the slow-attach Apply fixture must plan successfully")

	started := time.Now()
	response, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:       "alicloud_db_instance",
		PriorState:     &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
		PlannedState:   plan.PlannedState,
		PlannedPrivate: plan.PlannedPrivate,
		Config:         &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	assert.True(t, diagnosticsHaveError(response.Diagnostics), "the non-Running refresh must fail at the original deadline")
	assert.Less(t, time.Since(started), 9*time.Second, "Attach and refresh must share one Update budget")
	assert.Equal(t, int32(1), atomic.LoadInt32(&attachCalls), "Attach must be attempted only once")
	assert.Equal(t, int32(1), atomic.LoadInt32(&refreshCalls), "the refresh must start with only the remaining budget and must not retry after expiry")
	assert.Equal(t, int32(0), atomic.LoadInt32(&detachCalls))
	assert.Equal(t, int32(0), atomic.LoadInt32(&otherWrites), "no later field write may start after the deadline")
	select {
	case <-refreshCancelled:
	default:
		t.Fatal("the in-flight instance refresh did not observe the shared deadline")
	}
}

func TestUnitAliCloudDBInstanceUnsupportedEngineApplyIssuesNoWhitelistWrites(t *testing.T) {
	for _, engine := range []string{"SQLServer", "MariaDB", "PPAS"} {
		for _, removal := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/removal_%t", engine, removal), func(t *testing.T) {
				var actions []string
				client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					actions = append(actions, r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				})
				groups := []interface{}{ipArrayConfigGroup("office", "10.10.10.0/24")}
				var managed map[string]string
				if removal {
					groups = nil
					managed = map[string]string{"office": "10.10.10.0/24"}
				}
				d := testIpArrayUpdateResource(t, groups, managed)
				if err := d.Set("engine", engine); err != nil {
					t.Fatal(err)
				}

				err := resourceAliCloudDBInstanceUpdate(d, client)
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "supports only MySQL and PostgreSQL")
				assert.Empty(t, actions, "an unsupported engine must be rejected before every API call, including final removal")
			})
		}
	}
}

func TestUnitAliCloudDBInstanceUnsupportedEnginePlanIsRejected(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		actions = append(actions, r.Form.Get("Action"))
		w.WriteHeader(http.StatusBadRequest)
	})
	res := resourceAliCloudDBInstance()
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), terraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()
	withEngine := func(value cty.Value, engine string) cty.Value {
		attributes := value.AsValueMap()
		attributes["engine"] = cty.StringVal(engine)
		return cty.ObjectVal(attributes)
	}

	for _, engine := range []string{"SQLServer", "MariaDB", "PPAS"} {
		for _, removal := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/removal_%t", engine, removal), func(t *testing.T) {
				groups := map[string][]string{"office": {"10.10.10.0/24"}}
				var managed map[string]string
				if removal {
					groups = nil
					managed = map[string]string{"office": "10.10.10.0/24"}
				}
				prior := dbInstanceIpArraysStateValue(t, attributeTypes, nil, nil)
				if removal {
					prior = dbInstanceIpArraysStateValue(t, attributeTypes, map[string][]string{"office": {"10.10.10.0/24"}}, managed)
				}
				proposed := dbInstanceIpArraysStateValue(t, attributeTypes, groups, managed)
				config := dbInstanceIpArraysStateValue(t, attributeTypes, groups, nil)
				plan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
					TypeName:         "alicloud_db_instance",
					PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, withEngine(prior, engine), valueType)},
					ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, withEngine(proposed, engine), valueType)},
					Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, withEngine(config, engine), valueType)},
				})
				assert.NoError(t, err)
				assert.True(t, diagnosticsHaveError(plan.Diagnostics), "an unsupported engine must fail during plan, including final removal")
			})
		}
	}
	assert.Empty(t, actions, "plan validation must reject unsupported engines before cloud reads")
}

func TestUnitAliCloudDBInstanceMalformedWhitelistElementPrecedesWrites(t *testing.T) {
	var describes int32
	var writes int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Form.Get("Action") == "DescribeDBInstanceIPArrayList" {
			atomic.AddInt32(&describes, 1)
			if _, err := w.Write([]byte(`{"Items":{"DBInstanceIPArray":[null]}}`)); err != nil {
				t.Error(err)
			}
			return
		}
		atomic.AddInt32(&writes, 1)
		if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
			t.Error(err)
		}
	})
	d := testIpArrayUpdateResource(t, []interface{}{ipArrayConfigGroup("office", "10.10.10.0/24")}, nil)

	err := resourceAliCloudDBInstanceUpdate(d, client)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid DBInstanceIPArray element")
	assert.Equal(t, int32(1), atomic.LoadInt32(&describes))
	assert.Equal(t, int32(0), atomic.LoadInt32(&writes), "a malformed whitelist element must not be treated as consistent absence")
}

func TestUnitAliCloudDBInstanceExternalTemplateApplyPrecedesWrites(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		actions = append(actions, action)
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "DescribeDBInstanceIPArrayList":
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{ipArrayCloudGroup("default", "10.0.0.1")}},
			}); err != nil {
				t.Error(err)
			}
		case "DescribeInstanceLinkedWhitelistTemplate":
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Data": map[string]interface{}{"Templates": []interface{}{map[string]interface{}{"TemplateId": 1}}},
			}); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("external template rejection must precede writes: %s", action)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	d := testIpArrayUpdateResource(t, []interface{}{ipArrayConfigGroup("office", "10.10.10.0/24")}, nil)

	err := resourceAliCloudDBInstanceUpdate(d, client)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "external whitelist template")
	assert.Equal(t, []string{"DescribeDBInstanceIPArrayList", "DescribeDBInstanceIPArrayList", "DescribeInstanceLinkedWhitelistTemplate"}, actions)
}

func TestUnitAliCloudDBInstanceFinalRemovalPlanRejectsProtectedCloudState(t *testing.T) {
	for _, tc := range []struct {
		name        string
		attribute   string
		templates   []interface{}
		wantError   string
		wantActions []string
	}{
		{
			name:        "protected_attribute",
			attribute:   "hidden",
			wantError:   "nonempty attribute",
			wantActions: []string{"DescribeDBInstanceIPArrayList"},
		},
		{
			name:        "external_template",
			templates:   []interface{}{map[string]interface{}{"TemplateId": 1}},
			wantError:   "external whitelist template",
			wantActions: []string{"DescribeDBInstanceIPArrayList", "DescribeInstanceLinkedWhitelistTemplate"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var actions []string
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				action := r.Form.Get("Action")
				actions = append(actions, action)
				w.Header().Set("Content-Type", "application/json")
				switch action {
				case "DescribeDBInstanceIPArrayList":
					group := ipArrayCloudGroup("office", "10.10.10.0/24")
					group["DBInstanceIPArrayAttribute"] = tc.attribute
					if err := json.NewEncoder(w).Encode(map[string]interface{}{
						"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{ipArrayCloudGroup("default", "10.0.0.1"), group}},
					}); err != nil {
						t.Error(err)
					}
				case "DescribeInstanceLinkedWhitelistTemplate":
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{"Templates": tc.templates}}); err != nil {
						t.Error(err)
					}
				default:
					t.Errorf("unexpected RDS action: %s", action)
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			res := resourceAliCloudDBInstance()
			provider := &schema.Provider{
				Schema:       map[string]*schema.Schema{},
				ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
				ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
					return client, nil
				},
			}
			if diags := provider.Configure(context.Background(), terraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
				t.Fatalf("configure provider: %v", diags)
			}
			server := schema.NewGRPCProviderServer(provider)
			valueType := res.CoreConfigSchema().ImpliedType()
			attributeTypes := valueType.AttributeTypes()
			managed := map[string]string{"office": "10.10.10.0/24"}
			prior := dbInstanceIpArraysStateValue(t, attributeTypes, map[string][]string{"office": {"10.10.10.0/24"}}, managed)
			proposed := dbInstanceIpArraysStateValue(t, attributeTypes, nil, managed)
			config := dbInstanceIpArraysStateValue(t, attributeTypes, nil, nil)

			plan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
				TypeName:         "alicloud_db_instance",
				PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
				ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, proposed, valueType)},
				Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
			})
			assert.NoError(t, err)
			assert.True(t, diagnosticsHaveError(plan.Diagnostics))
			if assert.NotEmpty(t, plan.Diagnostics) {
				assert.Contains(t, plan.Diagnostics[0].Summary+plan.Diagnostics[0].Detail, tc.wantError)
			}
			assert.Equal(t, tc.wantActions, actions)
		})
	}
}

// An instance whose state was written before this attribute existed carries no
// block set and no ownership record. The upgrade path must still plan: a new
// group is accepted, while a group that already exists outside Terraform is
// refused instead of being adopted from the old state.
func TestUnitAliCloudDBInstanceOldStateWithoutIpArraysPlans(t *testing.T) {
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceIPArrayList":
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Items": map[string]interface{}{
					"DBInstanceIPArray": []interface{}{
						ipArrayCloudGroup("default", "10.0.0.1"),
						ipArrayCloudGroup("external", "10.0.0.9"),
					},
				},
			}); err != nil {
				t.Error(err)
			}
		case "DescribeInstanceLinkedWhitelistTemplate":
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{"Templates": []interface{}{}}}); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	res := resourceAliCloudDBInstance()
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), terraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()

	// The old provider wrote neither db_instance_ip_arrays nor its ownership
	// record, so both attributes are absent from this prior state.
	prior := dbInstanceIpArraysOldStateValue(t, attributeTypes)

	plan := func(groups map[string][]string) *tfprotov5.PlanResourceChangeResponse {
		config := dbInstanceIpArraysStateValue(t, attributeTypes, groups, nil)
		proposed := dbInstanceIpArraysStateValue(t, attributeTypes, groups, nil)
		response, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
			TypeName:         "alicloud_db_instance",
			PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
			ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, proposed, valueType)},
			Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
		})
		assert.NoError(t, err)
		return response
	}

	fresh := plan(map[string][]string{"office": {"10.10.10.0/24"}})
	assert.False(t, diagnosticsHaveError(fresh.Diagnostics), "a new group must be accepted from a state that predates the attribute")

	takeover := plan(map[string][]string{"external": {"10.0.0.9"}})
	assert.True(t, diagnosticsHaveError(takeover.Diagnostics), "an existing unmanaged group must not be adopted from an old state")
}

func requireDBInstanceProtocolSuccess(t *testing.T, message string, diagnostics []*tfprotov5.Diagnostic) {
	t.Helper()
	if !diagnosticsHaveError(diagnostics) {
		return
	}
	for _, diagnostic := range diagnostics {
		if diagnostic != nil && diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Logf("%s: %s: %s", message, diagnostic.Summary, diagnostic.Detail)
		}
	}
	t.Fatal(message)
}

// The upgrade path must apply, record only the new group's ownership, preserve
// an existing unmanaged group, and produce a complete second plan with no diff
// or replacement. Apply and both plans use the real SDK gRPC protocol state.
func TestUnitAliCloudDBInstanceOldStateApplyThenPlanKeepsWhitelist(t *testing.T) {
	var officeIps atomic.Value
	officeIps.Store("")

	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceIPArrayList":
			items := []interface{}{
				ipArrayCloudGroup("default", "10.0.0.1"),
				ipArrayCloudGroup("external", "10.0.0.9"),
			}
			if ips := officeIps.Load().(string); ips != "" {
				items = append(items, ipArrayCloudGroup("office", ips))
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Items": map[string]interface{}{"DBInstanceIPArray": items},
			}); err != nil {
				t.Error(err)
			}
		case "ModifySecurityIps":
			officeIps.Store(r.Form.Get("SecurityIps"))
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		default:
			payload, ok := dbInstanceReadStubPayload(r.Form.Get("Action"))
			if !ok {
				t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(payload); err != nil {
				t.Error(err)
			}
		}
	})

	res := resourceAliCloudDBInstance()
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), terraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()

	prior := dbInstanceIpArraysOldStateValue(t, attributeTypes)
	priorAttributes := prior.AsValueMap()
	priorAttributes["instance_name"] = cty.StringVal("tf-testAcc-dbinstance-upgrade")
	prior = cty.ObjectVal(priorAttributes)
	configurationRead, err := server.ReadResource(context.Background(), &tfprotov5.ReadResourceRequest{
		TypeName:     "alicloud_db_instance",
		CurrentState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(configurationRead.Diagnostics))
	configurationState, err := msgpack.Unmarshal(configurationRead.NewState.MsgPack, valueType)
	assert.NoError(t, err)
	config := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}}, nil)
	configAttributes := config.AsValueMap()
	configAttributes["instance_name"] = prior.GetAttr("instance_name")
	config = dbInstanceIpArraysProtocolConfig(t, res, cty.ObjectVal(configAttributes), configurationState)
	initialProposed := dbInstanceIpArraysProtocolProposed(res, config, configurationState)
	assertDBInstanceIpArraysProtocolConfig(t, res, config, configurationState, initialProposed, true)

	firstPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, configurationState, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, initialProposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	requireDBInstanceProtocolSuccess(t, "a new group must be accepted from a state that predates the attribute", firstPlan.Diagnostics)

	apply, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:     "alicloud_db_instance",
		PriorState:   &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, configurationState, valueType)},
		PlannedState: firstPlan.PlannedState,
		Config:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	requireDBInstanceProtocolSuccess(t, "the upgrade apply must succeed", apply.Diagnostics)
	if apply.NewState == nil {
		t.Fatal("the upgrade apply must return a new state")
	}
	newState, err := msgpack.Unmarshal(apply.NewState.MsgPack, valueType)
	assert.NoError(t, err)

	arrays := newState.GetAttr("db_instance_ip_arrays")
	assert.False(t, arrays.IsNull())
	assert.Equal(t, 1, arrays.LengthInt(), "the applied group must stay in state")
	managed := newState.GetAttr("db_instance_ip_arrays_managed")
	assert.False(t, managed.IsNull())
	assert.Equal(t, "10.10.10.0/24", managed.Index(cty.StringVal(dbInstanceIpArraysManagedStateKey("office"))).AsString(), "the apply must record the group it wrote")
	assert.NotContains(t, managed.AsValueMap(), dbInstanceIpArraysManagedStateKey("external"), "the apply must not adopt the existing unmanaged group")

	retention := newState.GetAttr("sql_collector_config_value")
	if !retention.IsNull() {
		value, _ := retention.AsBigFloat().Int64()
		assert.True(t, sqlCollectorRetentionValueValid(int(value)), "the disabled collector retention must not be stored as an invalid value")
	}

	secondProposed := dbInstanceIpArraysProtocolProposed(res, config, newState)
	assertDBInstanceIpArraysProtocolConfig(t, res, config, newState, secondProposed, true)
	secondPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, newState, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, secondProposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(secondPlan.Diagnostics), "the plan after the upgrade must not be refused")
	planned, err := msgpack.Unmarshal(secondPlan.PlannedState.MsgPack, valueType)
	assert.NoError(t, err)
	assert.Empty(t, secondPlan.RequiresReplace, "the plan after the upgrade must not replace the instance")
	assert.True(t, planned.RawEquals(newState), "the complete planned state after the upgrade must have no residual diff")
	assert.NotContains(t, planned.GetAttr("db_instance_ip_arrays_managed").AsValueMap(), dbInstanceIpArraysManagedStateKey("external"), "the second plan must not adopt the existing unmanaged group")
}

func TestUnitAliCloudDBInstanceRawOwnershipUpgradeFullProtocol(t *testing.T) {
	fastConfirmPolling(t)
	fastAbsencePolling(t)
	var mu sync.Mutex
	cloud := map[string]string{"office": "10.10.10.0/24"}
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		switch action {
		case "DescribeDBInstanceIPArrayList":
			mu.Lock()
			items := []interface{}{ipArrayCloudGroup("default", "10.0.0.1")}
			for name, ips := range cloud {
				items = append(items, ipArrayCloudGroup(name, ips))
			}
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceIPArray": items}}); err != nil {
				t.Error(err)
			}
		case "ModifySecurityIps":
			name := r.Form.Get("DBInstanceIPArrayName")
			ips := r.Form.Get("SecurityIps")
			mu.Lock()
			switch r.Form.Get("ModifyMode") {
			case "Cover":
				if ips != "" {
					cloud[name] = ips
				}
			case "Delete":
				delete(cloud, name)
			}
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		default:
			payload, ok := dbInstanceReadStubPayload(action)
			if !ok {
				t.Errorf("unexpected RDS action: %s", action)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(payload); err != nil {
				t.Error(err)
			}
		}
	})

	res := resourceAliCloudDBInstance()
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), terraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()
	prior := dbInstanceIpArraysRawManagedStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})

	refreshed, err := server.ReadResource(context.Background(), &tfprotov5.ReadResourceRequest{
		TypeName:     "alicloud_db_instance",
		CurrentState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(refreshed.Diagnostics))
	refreshedState, err := msgpack.Unmarshal(refreshed.NewState.MsgPack, valueType)
	assert.NoError(t, err)
	assert.Equal(t, "10.10.10.0/24", refreshedState.GetAttr("db_instance_ip_arrays_managed").Index(cty.StringVal(dbInstanceIpArraysManagedStateKey("office"))).AsString(), "refresh must preserve ownership while encoding its state key")

	stableAttributes := refreshedState.AsValueMap()
	for name, empty := range map[string]cty.Value{
		"security_group_ids": cty.SetValEmpty(attributeTypes["security_group_ids"].ElementType()),
		"parameters":         cty.SetValEmpty(attributeTypes["parameters"].ElementType()),
		"pg_hba_conf":        cty.SetValEmpty(attributeTypes["pg_hba_conf"].ElementType()),
		"babelfish_config":   cty.SetValEmpty(attributeTypes["babelfish_config"].ElementType()),
		"serverless_config":  cty.ListValEmpty(attributeTypes["serverless_config"].ElementType()),
		"force_restart":      cty.False,
	} {
		if stableAttributes[name].IsNull() {
			stableAttributes[name] = empty
		}
	}
	stableAttributes["db_instance_ip_arrays_managed"] = cty.MapVal(map[string]cty.Value{
		"office": cty.StringVal("10.10.10.0/24"),
	})
	stablePrior := cty.ObjectVal(stableAttributes)
	stableConfigAttributes := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}}, nil).AsValueMap()
	stableConfigAttributes["instance_name"] = stablePrior.GetAttr("instance_name")
	stableConfig := dbInstanceIpArraysProtocolConfig(t, res, cty.ObjectVal(stableConfigAttributes), stablePrior)
	stableProposed := dbInstanceIpArraysProtocolProposed(res, stableConfig, stablePrior)
	assertDBInstanceIpArraysProtocolConfig(t, res, stableConfig, stablePrior, stableProposed, true)
	unchangedPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, stablePrior, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, stableProposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, stableConfig, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(unchangedPlan.Diagnostics), "raw ownership must keep an unchanged configuration plannable")
	unchanged, err := msgpack.Unmarshal(unchangedPlan.PlannedState.MsgPack, valueType)
	assert.NoError(t, err)
	residualAttributes := make([]string, 0)
	for name := range attributeTypes {
		if !unchanged.GetAttr(name).RawEquals(stablePrior.GetAttr(name)) {
			residualAttributes = append(residualAttributes, name)
		}
	}
	assert.True(t, unchanged.RawEquals(stablePrior), "an unchanged raw-key state must not produce a residual diff; differing attributes: %v", residualAttributes)

	planAndApply := func(priorState, config cty.Value) cty.Value {
		t.Helper()
		configAttributes := stableConfig.AsValueMap()
		configAttributes["db_instance_ip_arrays"] = config.GetAttr("db_instance_ip_arrays")
		currentConfig := cty.ObjectVal(configAttributes)
		stableProposed := dbInstanceIpArraysProtocolProposed(res, currentConfig, priorState)
		assertDBInstanceIpArraysProtocolConfig(t, res, currentConfig, priorState, stableProposed, true)
		plan, planErr := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
			TypeName:         "alicloud_db_instance",
			PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, priorState, valueType)},
			ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, stableProposed, valueType)},
			Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, currentConfig, valueType)},
		})
		assert.NoError(t, planErr)
		assert.False(t, diagnosticsHaveError(plan.Diagnostics))
		applied, applyErr := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
			TypeName:     "alicloud_db_instance",
			PriorState:   &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, priorState, valueType)},
			PlannedState: plan.PlannedState,
			Config:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, currentConfig, valueType)},
		})
		assert.NoError(t, applyErr)
		assert.False(t, diagnosticsHaveError(applied.Diagnostics))
		state, stateErr := msgpack.Unmarshal(applied.NewState.MsgPack, valueType)
		assert.NoError(t, stateErr)
		return state
	}

	updateConfig := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.11.0/24"}}, nil)
	updated := planAndApply(stablePrior, updateConfig)
	assert.Equal(t, "10.10.11.0/24", updated.GetAttr("db_instance_ip_arrays_managed").Index(cty.StringVal(dbInstanceIpArraysManagedStateKey("office"))).AsString(), "continued updates must retain raw-key ownership")

	renameConfig := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"partner": {"10.10.12.0/24"}}, nil)
	renamed := planAndApply(updated, renameConfig)
	renameOwnership := renamed.GetAttr("db_instance_ip_arrays_managed").AsValueMap()
	assert.NotContains(t, renameOwnership, dbInstanceIpArraysManagedStateKey("office"))
	assert.Equal(t, "10.10.12.0/24", renameOwnership[dbInstanceIpArraysManagedStateKey("partner")].AsString())

	removalConfig := dbInstanceIpArraysStateValue(t, attributeTypes, nil, nil)
	removed := planAndApply(renamed, removalConfig)
	assert.Equal(t, 0, removed.GetAttr("db_instance_ip_arrays").LengthInt())
	mu.Lock()
	assert.Empty(t, cloud, "rename and final removal must continue to delete the groups owned by the raw-key predecessor state")
	mu.Unlock()
}

func TestUnitAliCloudDBInstanceSpecialCharacterOwnershipFullProtocol(t *testing.T) {
	fastConfirmPolling(t)
	fastAbsencePolling(t)
	names := []string{"office.prod", "office", "%", "#", "100%ready", "%25", "%23", "办公室"}
	groups := make(map[string][]string, len(names))
	for _, name := range names {
		groups[name] = []string{"10.10.10.0/24"}
	}

	var mu sync.Mutex
	cloud := make(map[string]string)
	deleteModes := make(map[string][]string)
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		switch action {
		case "DescribeDBInstanceIPArrayList":
			mu.Lock()
			items := []interface{}{ipArrayCloudGroup("default", "10.0.0.1")}
			for name, ips := range cloud {
				items = append(items, ipArrayCloudGroup(name, ips))
			}
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Items": map[string]interface{}{"DBInstanceIPArray": items},
			}); err != nil {
				t.Error(err)
			}
		case "ModifySecurityIps":
			name := r.Form.Get("DBInstanceIPArrayName")
			ips := r.Form.Get("SecurityIps")
			mode := r.Form.Get("ModifyMode")
			mu.Lock()
			switch {
			case mode == "Cover" && ips != "":
				cloud[name] = ips
			case mode == "Delete":
				delete(cloud, name)
				deleteModes[name] = append(deleteModes[name], mode)
			}
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		default:
			payload, ok := dbInstanceReadStubPayload(action)
			if !ok {
				t.Errorf("unexpected RDS action: %s", action)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(payload); err != nil {
				t.Error(err)
			}
		}
	})

	res := resourceAliCloudDBInstance()
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), terraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()
	prior := dbInstanceIpArraysOldStateValue(t, attributeTypes)
	priorAttributes := prior.AsValueMap()
	priorAttributes["instance_name"] = cty.StringVal("tf-testAcc-dbinstance-upgrade")
	prior = cty.ObjectVal(priorAttributes)
	configurationRead, err := server.ReadResource(context.Background(), &tfprotov5.ReadResourceRequest{
		TypeName:     "alicloud_db_instance",
		CurrentState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(configurationRead.Diagnostics))
	configurationState, err := msgpack.Unmarshal(configurationRead.NewState.MsgPack, valueType)
	assert.NoError(t, err)
	config := dbInstanceIpArraysStateValue(t, attributeTypes, groups, nil)
	configAttributes := config.AsValueMap()
	configAttributes["instance_name"] = prior.GetAttr("instance_name")
	config = dbInstanceIpArraysProtocolConfig(t, res, cty.ObjectVal(configAttributes), configurationState)
	initialProposed := dbInstanceIpArraysProtocolProposed(res, config, configurationState)
	assertDBInstanceIpArraysProtocolConfig(t, res, config, configurationState, initialProposed, true)

	firstPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, configurationState, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, initialProposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	requireDBInstanceProtocolSuccess(t, "special-character groups must plan", firstPlan.Diagnostics)
	apply, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:     "alicloud_db_instance",
		PriorState:   &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, configurationState, valueType)},
		PlannedState: firstPlan.PlannedState,
		Config:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	requireDBInstanceProtocolSuccess(t, "special-character groups must apply", apply.Diagnostics)
	if apply.NewState == nil {
		t.Fatal("special-character apply must return a new state")
	}
	newState, err := msgpack.Unmarshal(apply.NewState.MsgPack, valueType)
	assert.NoError(t, err)
	managed := newState.GetAttr("db_instance_ip_arrays_managed")
	assert.Equal(t, len(names), managed.LengthInt())
	for _, name := range names {
		assert.Equal(t, "10.10.10.0/24", managed.Index(cty.StringVal(dbInstanceIpArraysManagedStateKey(name))).AsString())
	}

	secondProposed := dbInstanceIpArraysProtocolProposed(res, config, newState)
	assertDBInstanceIpArraysProtocolConfig(t, res, config, newState, secondProposed, true)
	secondPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, newState, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, secondProposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(secondPlan.Diagnostics))
	planned, err := msgpack.Unmarshal(secondPlan.PlannedState.MsgPack, valueType)
	assert.NoError(t, err)
	assert.True(t, planned.RawEquals(newState), "encoded ownership keys must not cause a residual diff")

	removalConfigAttributes := config.AsValueMap()
	removalConfigAttributes["db_instance_ip_arrays"] = dbInstanceIpArraySetValue(attributeTypes["db_instance_ip_arrays"], nil)
	removalConfig := cty.ObjectVal(removalConfigAttributes)
	removalProposed := dbInstanceIpArraysProtocolProposed(res, removalConfig, newState)
	assertDBInstanceIpArraysProtocolConfig(t, res, removalConfig, newState, removalProposed, true)
	removalPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, newState, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, removalProposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, removalConfig, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(removalPlan.Diagnostics), "all encoded ownership records must remain removable")
	removed, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:     "alicloud_db_instance",
		PriorState:   &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, newState, valueType)},
		PlannedState: removalPlan.PlannedState,
		Config:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, removalConfig, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(removed.Diagnostics), "every special-character group must be removed")
	removedState, err := msgpack.Unmarshal(removed.NewState.MsgPack, valueType)
	assert.NoError(t, err)
	assert.Equal(t, 0, removedState.GetAttr("db_instance_ip_arrays").LengthInt())
	if ownership := removedState.GetAttr("db_instance_ip_arrays_managed"); !ownership.IsNull() {
		assert.Equal(t, 0, ownership.LengthInt())
	}
	mu.Lock()
	assert.Empty(t, cloud)
	for _, name := range names {
		assert.Contains(t, deleteModes[name], "Delete", "removal must retain the exact API group name for %q", name)
	}
	mu.Unlock()
}

func TestUnitAliCloudDBInstanceReadRejectsIncompleteWhitelist(t *testing.T) {
	for _, tc := range []struct {
		name    string
		missing bool
	}{{"missing_array", true}, {"empty_array", false}} {
		t.Run(tc.name, func(t *testing.T) {
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Form.Get("Action") == "DescribeDBInstanceIPArrayList" {
					items := map[string]interface{}{}
					if !tc.missing {
						items["DBInstanceIPArray"] = []interface{}{}
					}
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": items}); err != nil {
						t.Error(err)
					}
					return
				}
				payload, ok := dbInstanceReadStubPayload(r.Form.Get("Action"))
				if !ok {
					t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(payload); err != nil {
					t.Error(err)
				}
			})
			res := resourceAliCloudDBInstance()
			d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
				"engine":                        "MySQL",
				"engine_version":                "8.0",
				"instance_type":                 "rds.mysql.s2.large",
				"instance_storage":              20,
				"security_ips":                  []interface{}{"10.0.0.1"},
				"db_instance_ip_arrays_managed": map[string]interface{}{dbInstanceIpArraysManagedStateKey("office"): "10.10.10.0/24"},
			})
			d.SetId("rm-test")
			err := resourceAliCloudDBInstanceRead(d, client)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "contains no whitelist groups")
			assert.Equal(t, []interface{}{"10.0.0.1"}, d.Get("security_ips").(*schema.Set).List(), "an incomplete response must not erase the legacy whitelist")
			assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")), "an incomplete response must not erase ownership")
		})
	}
}

// dbInstanceReadStubPayload answers the read-only RDS actions that
// resourceAliCloudDBInstanceRead performs for a running Postpaid MySQL instance
// with no optional feature enabled. The upgrade protocol test needs it because a
// successful apply reads the instance back before it returns state.
func dbInstanceReadStubPayload(action string) (map[string]interface{}, bool) {
	switch action {
	case "DescribeInstanceLinkedWhitelistTemplate":
		return map[string]interface{}{"Data": map[string]interface{}{"Templates": []interface{}{}}}, true
	case "DescribeDBInstanceAttribute":
		return map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
			map[string]interface{}{
				"DBInstanceId":            "rm-test",
				"DBInstanceStatus":        "Running",
				"Engine":                  "MySQL",
				"EngineVersion":           "8.0",
				"DBInstanceClass":         "rds.mysql.s2.large",
				"DBInstanceStorage":       20,
				"DBInstanceStorageType":   "cloud_essd",
				"DBInstanceType":          "Primary",
				"SecurityIPMode":          "normal",
				"Port":                    "3306",
				"ZoneId":                  "cn-hangzhou-h",
				"CreationTime":            "2026-11-10T00:00:00Z",
				"PayType":                 "Postpaid",
				"VpcId":                   "vpc-test",
				"VSwitchId":               "vsw-test",
				"Category":                "HighAvailability",
				"DBInstanceDescription":   "tf-testAcc-dbinstance-upgrade",
				"MaintainTime":            "18:00Z-19:00Z",
				"AutoUpgradeMinorVersion": "Auto",
				"CurrentKernelVersion":    "20240101",
				"DeletionProtection":      false,
				"ResourceGroupId":         "rg-test",
				"SlaveZones":              map[string]interface{}{"SlaveZone": []interface{}{map[string]interface{}{"ZoneId": "cn-hangzhou-h"}}},
				"Extra":                   map[string]interface{}{"RecoveryModel": "Advanced"},
				"ServerlessConfig":        map[string]interface{}{},
			},
		}}}, true
	case "DescribeTags":
		return map[string]interface{}{"Items": map[string]interface{}{"TagInfos": []interface{}{}}}, true
	case "DescribeDBInstanceMonitor":
		return map[string]interface{}{"Period": "60"}, true
	case "DescribeSQLCollectorPolicy":
		return map[string]interface{}{"SQLCollectorStatus": "Disabled"}, true
	case "DescribeSQLCollectorRetention":
		return map[string]interface{}{"ConfigValue": "0"}, true
	case "DescribeDBInstanceNetInfo":
		return map[string]interface{}{"DBInstanceNetInfos": map[string]interface{}{"DBInstanceNetInfo": []interface{}{
			map[string]interface{}{"IPType": "Private", "IPAddress": "10.0.0.1"},
		}}}, true
	case "DescribeDBInstanceHAConfig":
		return map[string]interface{}{"HostInstanceInfos": map[string]interface{}{"NodeInfo": []interface{}{
			map[string]interface{}{"NodeType": "Master", "NodeId": "rm-test"},
		}}}, true
	case "DescribeParameters":
		return map[string]interface{}{
			"RunningParameters": map[string]interface{}{"DBInstanceParameter": []interface{}{}},
			"ConfigParameters":  map[string]interface{}{"DBInstanceParameter": []interface{}{}},
		}, true
	case "DescribeHASwitchConfig":
		return map[string]interface{}{"HAConfig": "Disable", "ManualHATime": ""}, true
	case "DescribeHADiagnoseConfig":
		return map[string]interface{}{"TcpConnectionType": "proxy"}, true
	case "DescribeSecurityGroupConfiguration":
		return map[string]interface{}{"Items": map[string]interface{}{"EcsSecurityGroupRelation": []interface{}{}}}, true
	case "DescribeDBInstanceSSL":
		return map[string]interface{}{}, true
	}
	return nil, false
}

// dbInstanceIpArraysOldStateValue builds the prior state an older provider
// version wrote: the whitelist block and its ownership record did not exist yet,
// so both attributes are absent instead of holding an empty value.
func dbInstanceIpArraysOldStateValue(t *testing.T, attributeTypes map[string]cty.Type) cty.Value {
	t.Helper()
	base := make(map[string]cty.Value, len(attributeTypes))
	for name, attributeType := range attributeTypes {
		base[name] = cty.NullVal(attributeType)
	}
	base["id"] = cty.StringVal("rm-test")
	base["engine"] = cty.StringVal("MySQL")
	base["engine_version"] = cty.StringVal("8.0")
	base["instance_type"] = cty.StringVal("rds.mysql.s2.large")
	base["instance_storage"] = cty.NumberIntVal(20)
	base["instance_charge_type"] = cty.StringVal("Postpaid")
	base["deletion_protection"] = cty.False
	return cty.ObjectVal(base)
}

// dbInstanceLegacySecurityIpsStateValue builds a state for the legacy whitelist
// attributes. A nil ips slice leaves security_ips absent (the attribute is
// unset in the configuration); an empty non-nil slice is the explicitly empty
// list.
func dbInstanceLegacySecurityIpsStateValue(t *testing.T, attributeTypes map[string]cty.Type, ips []string, name string) cty.Value {
	t.Helper()
	base := make(map[string]cty.Value, len(attributeTypes))
	for attributeName, attributeType := range attributeTypes {
		base[attributeName] = cty.NullVal(attributeType)
	}
	base["id"] = cty.StringVal("rm-test")
	base["engine"] = cty.StringVal("MySQL")
	base["engine_version"] = cty.StringVal("8.0")
	base["instance_type"] = cty.StringVal("rds.mysql.s2.large")
	base["instance_storage"] = cty.NumberIntVal(20)
	base["instance_charge_type"] = cty.StringVal("Postpaid")
	base["deletion_protection"] = cty.False
	base["db_instance_ip_array_name"] = cty.StringVal(name)
	if ips != nil {
		if len(ips) == 0 {
			base["security_ips"] = cty.SetValEmpty(attributeTypes["security_ips"].ElementType())
		} else {
			values := make([]cty.Value, 0, len(ips))
			for _, ip := range ips {
				values = append(values, cty.StringVal(ip))
			}
			base["security_ips"] = cty.SetVal(values)
		}
	}
	return cty.ObjectVal(base)
}

// TestUnitAliCloudDBInstanceExplicitEmptySecurityIpsPlansComputedFallback drives
// the SDK gRPC plan entry for the legacy whitelist fallback. An explicitly empty
// security_ips list must be planned as computed: the provider writes
// LOCAL_HOST_IP and reads it back, and Terraform only keeps that read-back when
// the planned value is unknown. A known planned empty set makes Terraform drop
// the fallback and report security_ips.# as zero.
func TestUnitAliCloudDBInstanceExplicitEmptySecurityIpsPlansComputedFallback(t *testing.T) {
	res := resourceAliCloudDBInstance()
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()

	plan := func(prior, proposed, config cty.Value) *tfprotov5.PlanResourceChangeResponse {
		response, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
			TypeName:         "alicloud_db_instance",
			PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
			ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, proposed, valueType)},
			Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
		})
		assert.NoError(t, err)
		return response
	}

	prior := dbInstanceLegacySecurityIpsStateValue(t, attributeTypes, []string{"10.0.0.4", "10.0.0.5"}, "legacygrp")

	explicitEmpty := dbInstanceLegacySecurityIpsStateValue(t, attributeTypes, []string{}, "legacygrp")
	response := plan(prior, explicitEmpty, explicitEmpty)
	assert.False(t, diagnosticsHaveError(response.Diagnostics), "planning the explicit empty list must not fail: %v", response.Diagnostics)
	planned, err := msgpack.Unmarshal(response.PlannedState.MsgPack, valueType)
	assert.NoError(t, err)
	assert.False(t, planned.GetAttr("security_ips").IsKnown(),
		"the first explicit empty list must be planned as computed so the LOCAL_HOST_IP read-back is kept in state")

	localhostPrior := dbInstanceLegacySecurityIpsStateValue(t, attributeTypes, []string{LOCAL_HOST_IP}, "legacygrp")
	response = plan(localhostPrior, explicitEmpty, explicitEmpty)
	assert.False(t, diagnosticsHaveError(response.Diagnostics), "planning explicit empty after the localhost read-back must not fail: %v", response.Diagnostics)
	planned, err = msgpack.Unmarshal(response.PlannedState.MsgPack, valueType)
	assert.NoError(t, err)
	assert.True(t, planned.GetAttr("security_ips").RawEquals(localhostPrior.GetAttr("security_ips")), "explicit empty must keep the localhost fallback known and unchanged in the next plan")

	absent := dbInstanceLegacySecurityIpsStateValue(t, attributeTypes, nil, "legacygrp")
	response = plan(prior, absent, absent)
	assert.False(t, diagnosticsHaveError(response.Diagnostics), "planning an unset security_ips must not fail: %v", response.Diagnostics)
	planned, err = msgpack.Unmarshal(response.PlannedState.MsgPack, valueType)
	assert.NoError(t, err)
	assert.True(t, planned.GetAttr("security_ips").IsKnown(),
		"an unset security_ips keeps the cloud value and must not be planned as the fallback")
}

func TestUnitAliCloudDBInstanceLegacySecurityIpsApplyRequests(t *testing.T) {
	for _, tc := range []struct {
		name           string
		configIps      []string
		instanceName   string
		firstErrorCode string
		wantRequest    bool
		wantRequests   int
		wantIps        string
		wantStateIps   []string
		wantError      string
	}{
		{name: "unset preserves cloud value", configIps: nil, wantStateIps: []string{"10.0.0.4", "10.0.0.5"}},
		{name: "explicit empty writes localhost", configIps: []string{}, wantRequest: true, wantIps: LOCAL_HOST_IP, wantStateIps: []string{LOCAL_HOST_IP}},
		{name: "nonempty writes declared addresses", configIps: []string{"10.0.0.8", "10.0.0.9"}, wantRequest: true, wantIps: "10.0.0.8,10.0.0.9", wantStateIps: []string{"10.0.0.8", "10.0.0.9"}},
		{name: "retry master state", configIps: []string{"10.0.0.8"}, firstErrorCode: "IncorrectMasterDBInstanceState", wantRequest: true, wantRequests: 2, wantIps: "10.0.0.8", wantStateIps: []string{"10.0.0.8"}},
		{name: "retry instance state", configIps: []string{"10.0.0.8"}, firstErrorCode: "IncorrectDBInstanceState", wantRequest: true, wantRequests: 2, wantIps: "10.0.0.8", wantStateIps: []string{"10.0.0.8"}},
		{name: "retry status format", configIps: []string{"10.0.0.8"}, firstErrorCode: "InvalideStatus.Format", wantRequest: true, wantRequests: 2, wantIps: "10.0.0.8", wantStateIps: []string{"10.0.0.8"}},
		{name: "terminal malformed address", configIps: []string{"not-an-address"}, firstErrorCode: "InvalidSecurityIps.MalFormed", wantRequest: true, wantRequests: 1, wantError: "InvalidSecurityIps.MalFormed"},
		{name: "unrelated update preserves whitelist", configIps: []string{"10.0.0.4", "10.0.0.5"}, instanceName: "tf-test-renamed", wantStateIps: []string{"10.0.0.4", "10.0.0.5"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var requests []ipArrayWriteCall
			var legacyIps atomic.Value
			legacyIps.Store("10.0.0.4,10.0.0.5")
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case "DescribeDBInstanceIPArrayList":
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{
						ipArrayCloudGroup("default", "10.0.0.1"),
						ipArrayCloudGroup("legacygrp", legacyIps.Load().(string)),
					}}}); err != nil {
						t.Error(err)
					}
				case "ModifySecurityIps":
					mu.Lock()
					requests = append(requests, ipArrayWriteCall{name: r.Form.Get("DBInstanceIPArrayName"), ips: r.Form.Get("SecurityIps")})
					mu.Unlock()
					if tc.firstErrorCode != "" && len(requests) == 1 {
						writeRdsHTTP400Error(t, w, tc.firstErrorCode, "retryable state or terminal parameter fixture")
						return
					}
					legacyIps.Store(r.Form.Get("SecurityIps"))
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
						t.Error(err)
					}
				case "ModifyDBInstanceDescription":
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
						t.Error(err)
					}
				default:
					payload, ok := dbInstanceReadStubPayload(r.Form.Get("Action"))
					if !ok {
						t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(payload); err != nil {
						t.Error(err)
					}
				}
			})

			res := resourceAliCloudDBInstance()
			provider := &schema.Provider{
				Schema:       map[string]*schema.Schema{},
				ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
				ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
					return client, nil
				},
			}
			if diags := provider.Configure(context.Background(), terraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
				t.Fatalf("configure provider: %v", diags)
			}
			server := schema.NewGRPCProviderServer(provider)
			valueType := res.CoreConfigSchema().ImpliedType()
			attributeTypes := valueType.AttributeTypes()
			prior := dbInstanceLegacySecurityIpsStateValue(t, attributeTypes, []string{"10.0.0.4", "10.0.0.5"}, "legacygrp")
			config := dbInstanceLegacySecurityIpsStateValue(t, attributeTypes, tc.configIps, "legacygrp")
			if tc.instanceName != "" {
				withName := func(value cty.Value, name string) cty.Value {
					attributes := value.AsValueMap()
					attributes["instance_name"] = cty.StringVal(name)
					return cty.ObjectVal(attributes)
				}
				prior = withName(prior, "tf-test-original")
				config = withName(config, tc.instanceName)
			}

			plan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
				TypeName:         "alicloud_db_instance",
				PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
				ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
				Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
			})
			assert.NoError(t, err)
			if diagnosticsHaveError(plan.Diagnostics) {
				t.Fatalf("plan failed: %v", plan.Diagnostics)
			}
			apply, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
				TypeName:     "alicloud_db_instance",
				PriorState:   &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
				PlannedState: plan.PlannedState,
				Config:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
			})
			assert.NoError(t, err)
			if tc.wantError != "" {
				assert.True(t, diagnosticsHaveError(apply.Diagnostics), "the terminal parameter error must reach the caller")
				if assert.NotEmpty(t, apply.Diagnostics) {
					assert.Contains(t, apply.Diagnostics[0].Summary+apply.Diagnostics[0].Detail, tc.wantError)
				}
				mu.Lock()
				assert.Len(t, requests, tc.wantRequests, "a terminal parameter error must not be retried")
				mu.Unlock()
				return
			}
			if diagnosticsHaveError(apply.Diagnostics) {
				t.Fatalf("apply failed: %v", apply.Diagnostics)
			}

			mu.Lock()
			actualRequests := append([]ipArrayWriteCall(nil), requests...)
			mu.Unlock()
			wantRequests := tc.wantRequests
			if wantRequests == 0 && tc.wantRequest {
				wantRequests = 1
			}
			if !tc.wantRequest {
				assert.Empty(t, actualRequests, "this path must not issue ModifySecurityIps")
			} else {
				if assert.Len(t, actualRequests, wantRequests) {
					assert.Equal(t, "legacygrp", actualRequests[0].name)
					assert.Equal(t, dbInstanceIpArrayIPSet(tc.wantIps), dbInstanceIpArrayIPSet(actualRequests[0].ips), "the serialized SecurityIps request value must contain exactly the declared fallback or addresses")
				}
			}
			newState, err := msgpack.Unmarshal(apply.NewState.MsgPack, valueType)
			assert.NoError(t, err)
			stateIps := newState.GetAttr("security_ips")
			assert.False(t, stateIps.IsNull())
			actualStateIps := make([]string, 0, stateIps.LengthInt())
			for _, value := range stateIps.AsValueSlice() {
				actualStateIps = append(actualStateIps, value.AsString())
			}
			assert.ElementsMatch(t, tc.wantStateIps, actualStateIps)

			if tc.configIps != nil && len(tc.configIps) == 0 {
				secondPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
					TypeName:         "alicloud_db_instance",
					PriorState:       apply.NewState,
					ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
					Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
				})
				assert.NoError(t, err)
				requireDBInstanceProtocolSuccess(t, "the second explicit-empty plan must succeed", secondPlan.Diagnostics)
				secondPlanned, err := msgpack.Unmarshal(secondPlan.PlannedState.MsgPack, valueType)
				assert.NoError(t, err)
				assert.True(t, secondPlanned.GetAttr("security_ips").RawEquals(newState.GetAttr("security_ips")), "the second explicit-empty plan must keep the localhost state without another whitelist diff")

				// Use the materialized no-change state so sparse unrelated computed fixture fields do not trigger their own updates.
				secondApply, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
					TypeName:     "alicloud_db_instance",
					PriorState:   apply.NewState,
					PlannedState: apply.NewState,
					Config:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
				})
				assert.NoError(t, err)
				requireDBInstanceProtocolSuccess(t, "the converged explicit-empty apply must succeed", secondApply.Diagnostics)
				mu.Lock()
				assert.Len(t, requests, 1, "the converged explicit-empty configuration must not issue another whitelist write")
				mu.Unlock()
			}
		})
	}
}
