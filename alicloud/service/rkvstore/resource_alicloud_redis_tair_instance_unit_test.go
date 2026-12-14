package rkvstore

import (
	"testing"
	"time"
)

// ShortenRedisTairInstancePollDelaysForTest replaces the fixed poll delays of
// the redis tair instance state refreshers (create, spec-change order,
// backup policy change) with tens of milliseconds and restores the production
// values when the test finishes. Unit tests that drive the public create and
// update entries otherwise sleep on the production pacing alone for seven and
// a half minutes, which busts the rkvstore package's CI budget.
//
// This is the standard Go export_test bridge: this file is part of the
// internal test variant of the package, so the external rkvstore_test package
// can reach the unexported variables through this exported helper while the
// production defaults stay in resource_alicloud_redis_tair_instance.go and
// never change at runtime. The helpers mutate shared package state: tests
// using them must not run in parallel with anything else reading the same
// delays.
//
// The file name is the canonical complementary unit-test file name required
// by scripts/ci/provider-layout.md (LAYOUT002) for the internal side of the
// rkvstore / rkvstore_test pair.
func ShortenRedisTairInstancePollDelaysForTest(t *testing.T) {
	t.Helper()
	origCreate := redisTairInstanceCreateStatusPollDelay
	origSpecOrder := redisTairInstanceSpecOrderPollDelay
	origBackup := redisTairInstanceBackupStatusPollDelay
	redisTairInstanceCreateStatusPollDelay = 10 * time.Millisecond
	redisTairInstanceSpecOrderPollDelay = 10 * time.Millisecond
	redisTairInstanceBackupStatusPollDelay = 10 * time.Millisecond
	t.Cleanup(func() {
		redisTairInstanceCreateStatusPollDelay = origCreate
		redisTairInstanceSpecOrderPollDelay = origSpecOrder
		redisTairInstanceBackupStatusPollDelay = origBackup
	})
}
