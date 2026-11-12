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

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
)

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

func (f *fakeIpArrayWriteService) DescribeWhitelistTemplateWithContext(ctx context.Context, name string) (map[string]interface{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		return nil, fmt.Errorf("template read has no deadline")
	}
	f.operationDeadlines = append(f.operationDeadlines, deadline)
	time.Sleep(f.templateDelay)
	return map[string]interface{}{"TemplateName": "tmpl"}, nil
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
		if err := d.Set("db_instance_ip_arrays_managed", managed); err != nil {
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
			{ipArrayCloudGroup("office", "10.10.11.0/24")},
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

func TestUnitAliCloudDBInstanceFailedApplyRestoresRemovedGroup(t *testing.T) {
	fastConfirmPolling(t)
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office2", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office2", "10.10.20.0/24")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
		},
		modifyErrs: []error{fmt.Errorf("timeout while waiting for state to become 'Running'"), nil},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Running")
	assert.Equal(t, []ipArrayWriteCall{
		{name: "office", ips: "10.10.10.0/24"},
		{name: "office2", ips: "10.10.20.0/24"},
	}, svc.deleteCalls)
	assert.Equal(t, []ipArrayWriteCall{
		{name: "office2", ips: "10.10.20.0/24"},
		{name: "office", ips: "10.10.10.0/24"},
	}, svc.modifyCalls, "a managed group deleted before a later failure must be recreated with its prior addresses")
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

func TestUnitAliCloudDBInstanceDeleteErrorUnconfirmedDoesNotRebuild(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office2", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})
	svc := &fakeIpArrayWriteService{
		describes:     [][]interface{}{{ipArrayCloudGroup("office", "10.10.10.0/24")}},
		deleteErrs:    []error{fmt.Errorf("read-back failed")},
		deleteAbsence: []bool{false},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "read-back failed")
	assert.Empty(t, svc.modifyCalls, "an unconfirmed deletion must not be treated as proof that rebuilding is needed")
	assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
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
		},
		describeErrs: []error{nil, fmt.Errorf("network unreachable")},
		modifyErrs:   []error{fmt.Errorf("connection reset by peer")},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "connection reset by peer")
	assert.Contains(t, err.Error(), "check the group outside Terraform")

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
func TestUnitAliCloudDBInstanceUnexpectedExistingGroupIsRestored(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.20.0/24"),
	}, map[string]string{"office": "10.10.10.0/24"})

	svc := &fakeIpArrayWriteService{
		describes: [][]interface{}{
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
			{ipArrayCloudGroup("office", "10.99.99.0/24")},
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
		},
		modifyErrs: []error{fmt.Errorf("timeout while waiting for state to become 'Running'")},
	}

	err := modifyDBInstanceIpArraysWithService(d, svc, time.Now().Add(time.Minute))
	assert.Error(t, err)
	assert.Equal(t, map[string]string{"office": "10.10.10.0/24"}, dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed")))
	assert.Equal(t, []ipArrayWriteCall{
		{name: "office", ips: "10.10.20.0/24"},
		{name: "office", ips: "10.10.10.0/24"},
	}, svc.modifyCalls, "the previous content must be restored")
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
			{ipArrayCloudGroup("office", "10.10.10.0/24")},
		},
		templateDelay: 20 * time.Millisecond,
	}

	initial := 2 * time.Second
	deadline := time.Now().Add(initial)
	groups := d.Get("db_instance_ip_arrays").(*schema.Set)
	err := precheckDBInstanceIpArraysOwnershipWithReader(svc, d, deadline)
	assert.NoError(t, err)
	err = precheckDBInstanceIpArraysTemplateAdditionsWithReader(svc, groups, []int{1}, deadline)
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

func TestUnitAliCloudDBInstanceTemplatePrecheckBudgetExhaustedIssuesNoRead(t *testing.T) {
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.10.0/24"),
	}, nil)
	svc := &fakeIpArrayWriteService{}
	groups := d.Get("db_instance_ip_arrays").(*schema.Set)

	err := precheckDBInstanceIpArraysTemplateAdditionsWithReader(svc, groups, []int{1}, time.Now().Add(-time.Second))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "budget is exhausted")
	assert.Empty(t, svc.operationDeadlines, "an exhausted budget must abort before the template read")
	assert.Empty(t, svc.describeBudgets)
	assert.Empty(t, svc.modifyCalls)
	assert.Empty(t, svc.deleteCalls)
}

func TestUnitAliCloudDBInstanceTemplatePrecheckCancelsInFlightRead(t *testing.T) {
	var calls int32
	requestCancelled := make(chan struct{})
	release := make(chan struct{})
	var cancelledOnce sync.Once
	defer close(release)
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		if action != "DescribeWhitelistTemplate" {
			t.Errorf("the timed-out template precheck must not issue another operation: %s", action)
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
	d := testIpArrayUpdateResource(t, []interface{}{
		ipArrayConfigGroup("office", "10.10.10.0/24"),
	}, nil)
	groups := d.Get("db_instance_ip_arrays").(*schema.Set)
	service := &RdsService{client}

	start := time.Now()
	err := precheckDBInstanceIpArraysTemplateAdditionsWithReader(service, groups, []int{1}, time.Now().Add(time.Second))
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

func TestUnitAliCloudDBInstanceTemplateReadRetriesWithinDeadline(t *testing.T) {
	var calls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if action := r.Form.Get("Action"); action != "DescribeWhitelistTemplate" {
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
			"Data": map[string]interface{}{"Template": map[string]interface{}{"TemplateId": 1, "TemplateName": "tmpl"}},
		}); err != nil {
			t.Error(err)
		}
	})
	service := &RdsService{client}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	template, err := service.DescribeWhitelistTemplateWithContext(ctx, "1")
	if assert.NoError(t, err) {
		assert.Equal(t, "tmpl", template["TemplateName"])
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
		describes:  [][]interface{}{{ipArrayCloudGroup("default", "10.0.0.1")}, {}},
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
	assert.Contains(t, err.Error(), "empty although an instance always keeps at least the default group")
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
