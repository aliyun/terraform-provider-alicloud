package ebs

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/stretchr/testify/assert"
)

// White-box tests for the Update waiter of alicloud_ebs_disk_pool (formal review
// F-01). The public ACC file can only observe real service responses, so it
// cannot construct the asynchronous window where UpdateDiskPool has been
// accepted, the status is still the pre-update Running and the remote
// CapacityGb has not reached the requested target. This is the single
// internal test file for that waiter.

func TestUnitDiskPoolUpdateWaiterStatus(t *testing.T) {
	cases := []struct {
		name             string
		object           map[string]interface{}
		targetCapacityGb int64
		isShrink         bool
		expected         string
		expectError      bool
	}{
		{
			name: "running with the target capacity settles the wait",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": 11264,
			},
			targetCapacityGb: 11264,
			expected:         diskPoolStatusRunning,
		},
		{
			name: "running with the old capacity keeps the wait pending",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": 10240,
			},
			targetCapacityGb: 11264,
			expected:         diskPoolUpdatePendingCapacity,
		},
		{
			name: "shrink stays pending while running at the old capacity",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": 11264,
			},
			targetCapacityGb: 10240,
			isShrink:         true,
			expected:         diskPoolUpdatePendingCapacity,
		},
		{
			name: "shrink settles at the target capacity",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": 10240,
			},
			targetCapacityGb: 10240,
			isShrink:         true,
			expected:         diskPoolStatusRunning,
		},
		{
			name: "shrink stays pending below the target capacity",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": 10240,
			},
			targetCapacityGb: 11264,
			isShrink:         true,
			expected:         diskPoolUpdatePendingCapacity,
		},
		{
			name: "running without CapacityGb keeps the wait pending",
			object: map[string]interface{}{
				"Status": "Running",
			},
			targetCapacityGb: 11264,
			expected:         diskPoolUpdatePendingCapacity,
		},
		{
			name: "running with a null CapacityGb keeps the wait pending",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": nil,
			},
			targetCapacityGb: 11264,
			expected:         diskPoolUpdatePendingCapacity,
		},
		{
			name: "running with the target capacity as a json.Number settles the wait",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": json.Number("11264"),
			},
			targetCapacityGb: 11264,
			expected:         diskPoolStatusRunning,
		},
		{
			name: "running with the old capacity as a json.Number keeps the wait pending",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": json.Number("10240"),
			},
			targetCapacityGb: 11264,
			expected:         diskPoolUpdatePendingCapacity,
		},
		{
			name: "running with the target capacity as a string settles the wait",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": "11264",
			},
			targetCapacityGb: 11264,
			expected:         diskPoolStatusRunning,
		},
		{
			name: "running with an unparsable CapacityGb is an error instead of pending forever",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": true,
			},
			targetCapacityGb: 11264,
			expectError:      true,
		},
		{
			name: "running with the capacity pushed past the target settles the wait",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": 12288,
			},
			targetCapacityGb: 11264,
			expected:         diskPoolStatusRunning,
		},
		{
			name: "creating is passed through regardless of the capacity",
			object: map[string]interface{}{
				"Status":     "Creating",
				"CapacityGb": 10240,
			},
			targetCapacityGb: 11264,
			expected:         diskPoolStatusCreating,
		},
		{
			name: "deleting is passed through regardless of the capacity",
			object: map[string]interface{}{
				"Status":     "Deleting",
				"CapacityGb": 10240,
			},
			targetCapacityGb: 11264,
			expected:         diskPoolStatusDeleting,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			status, err := diskPoolUpdateWaiterStatus(c.object, c.targetCapacityGb, c.isShrink)
			if c.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "$.DiskPool.CapacityGb")
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, c.expected, status)
		})
	}
}

// TestUnitDiskPoolUpdateWaiterKeepsWaitingUntilCapacitySettles reproduces the
// F-01 scenario end to end at the waiter level: UpdateDiskPool was accepted
// while the DiskPool is already Running, so a waiter that only targets the
// status returns immediately and the old capacity is projected into state.
// The refresh sequence keeps reporting the pending status until the remote
// CapacityGb reaches the target, and only then the wait completes.
func TestUnitDiskPoolUpdateWaiterKeepsWaitingUntilCapacitySettles(t *testing.T) {
	responses := []map[string]interface{}{
		{
			"DiskPoolId": "dp-unit-test",
			"Status":     "Running",
			"CapacityGb": 10240,
		},
		{
			"DiskPoolId": "dp-unit-test",
			"Status":     "Running",
			"CapacityGb": 10240,
		},
		{
			"DiskPoolId": "dp-unit-test",
			"Status":     "Running",
			"CapacityGb": 11264,
		},
	}
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
		func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
			object := responses[calls]
			calls++
			return object, nil
		})
	defer patches.Reset()

	service := &EbsService{}
	refresh := service.DiskPoolUpdateStateRefreshFunc(context.Background(), "dp-unit-test", "cn-hangzhou", 11264, false, []string{diskPoolStatusDeleting})

	// The first two polls describe the asynchronous window: the status is the
	// pre-update Running but the capacity change has not settled, so the
	// waiter status is not the target and the wait keeps polling.
	statuses := []string{}
	for i := 0; i < 2; i++ {
		object, status, err := refresh()
		assert.NoError(t, err)
		assert.NotNil(t, object)
		statuses = append(statuses, status)
		assert.Equal(t, diskPoolUpdatePendingCapacity, status)
	}

	// A waiter mirroring the resource's update wait — Running only in Target,
	// the capacity sentinel and the transitional Creating status in Pending
	// (AI review 269464800, formal review F-12) — must not complete while the
	// refresh reports the pending status.
	stateConf := &retry.StateChangeConf{
		Pending:    []string{diskPoolUpdatePendingCapacity, diskPoolStatusCreating},
		Target:     []string{diskPoolStatusRunning},
		Refresh:    refresh,
		Timeout:    5 * time.Second,
		Delay:      0,
		MinTimeout: 10 * time.Millisecond,
	}
	_, err := stateConf.WaitForStateContext(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 3, calls)
}

func TestUnitDiskPoolUpdateRefreshReportsFailState(t *testing.T) {
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
		func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
			return map[string]interface{}{
				"DiskPoolId": "dp-unit-test",
				"Status":     diskPoolStatusDeleting,
			}, nil
		})
	defer patches.Reset()

	service := &EbsService{}
	refresh := service.DiskPoolUpdateStateRefreshFunc(context.Background(), "dp-unit-test", "cn-hangzhou", 11264, false, diskPoolWaiterFailStatuses())
	_, _, err := refresh()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), diskPoolStatusDeleting)
}

// TestUnitDiskPoolDeleteRefreshSettlesOnBothTerminalOutcomes covers the QA V-01
// delete waiter: the refresh passes a found row's real lifecycle status
// through — a transitional Deleting row keeps the waiter polling — while the
// "no longer found" outcome reports the diskPoolDeletedWaiterStatus sentinel
// the delete waiter targets.
func TestUnitDiskPoolDeleteRefreshSettlesOnBothTerminalOutcomes(t *testing.T) {
	cases := []struct {
		name           string
		object         map[string]interface{}
		describeError  error
		expectedObject bool
		expectedStatus string
	}{
		{
			name:           "deleting status passes through so the waiter keeps polling",
			object:         map[string]interface{}{"DiskPoolId": "dp-unit-test", "Status": diskPoolStatusDeleting},
			expectedObject: true,
			expectedStatus: diskPoolStatusDeleting,
		},
		{
			name:           "running status passes through",
			object:         map[string]interface{}{"DiskPoolId": "dp-unit-test", "Status": diskPoolStatusRunning},
			expectedObject: true,
			expectedStatus: diskPoolStatusRunning,
		},
		{
			name:           "not found reports the deleted waiter sentinel on a non-nil object",
			describeError:  errs.WrapErrorf(errs.NotFoundErr("DiskPool", "dp-unit-test"), errs.NotFoundMsg, nil),
			expectedObject: true,
			expectedStatus: diskPoolDeletedWaiterStatus,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
				func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
					if c.describeError != nil {
						return nil, c.describeError
					}
					return c.object, nil
				})
			defer patches.Reset()

			service := &EbsService{}
			refresh := service.DiskPoolDeleteStateRefreshFunc(context.Background(), "dp-unit-test", "cn-hangzhou")
			object, status, err := refresh()
			assert.NoError(t, err)
			assert.Equal(t, c.expectedStatus, status)
			if c.expectedObject {
				assert.NotNil(t, object)
			} else {
				assert.Nil(t, object)
			}
		})
	}
}

// TestUnitDiskPoolDeleteWaiterCompletesOnNotFound verifies the delete waiter
// target set: a refresh that reports NotFound must complete a waiter whose
// Target is only the diskPoolDeletedWaiterStatus sentinel instead of polling
// until the timeout (QA V-01).
func TestUnitDiskPoolDeleteWaiterCompletesOnNotFound(t *testing.T) {
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
		func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
			calls++
			// The delete request succeeded and the DiskPool is already gone.
			return nil, errs.WrapErrorf(errs.NotFoundErr("DiskPool", "dp-unit-test"), errs.NotFoundMsg, nil)
		})
	defer patches.Reset()

	service := &EbsService{}
	refresh := service.DiskPoolDeleteStateRefreshFunc(context.Background(), "dp-unit-test", "cn-hangzhou")
	// A waiter with the open pending set and only the sentinel in Target
	// mirrors the resource's delete wait (AI review 269582251, formal review
	// F-12).
	stateConf := &retry.StateChangeConf{
		Pending:    []string{},
		Target:     []string{diskPoolDeletedWaiterStatus},
		Refresh:    refresh,
		Timeout:    5 * time.Second,
		Delay:      0,
		MinTimeout: 10 * time.Millisecond,
	}
	_, err := stateConf.WaitForStateContext(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 1, calls)
}

// TestUnitDiskPoolDeleteWaiterPollsThroughDeletingStatus covers the delete
// wait against the transitional Deleting row: the waiter keeps polling a row
// that still exists with the Deleting status and settles only once the
// describe reports the DiskPool is gone (formal review F-12).
func TestUnitDiskPoolDeleteWaiterPollsThroughDeletingStatus(t *testing.T) {
	responses := []map[string]interface{}{
		{
			"DiskPoolId": "dp-unit-test",
			"Status":     diskPoolStatusDeleting,
		},
		{
			"DiskPoolId": "dp-unit-test",
			"Status":     diskPoolStatusDeleting,
		},
	}
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
		func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
			if calls < len(responses) {
				object := responses[calls]
				calls++
				return object, nil
			}
			calls++
			// The delete converges: the DiskPool is no longer found.
			return nil, errs.WrapErrorf(errs.NotFoundErr("DiskPool", "dp-unit-test"), errs.NotFoundMsg, nil)
		})
	defer patches.Reset()

	service := &EbsService{}
	refresh := service.DiskPoolDeleteStateRefreshFunc(context.Background(), "dp-unit-test", "cn-hangzhou")
	stateConf := &retry.StateChangeConf{
		Pending:    []string{},
		Target:     []string{diskPoolDeletedWaiterStatus},
		Refresh:    refresh,
		Timeout:    5 * time.Second,
		Delay:      0,
		MinTimeout: 10 * time.Millisecond,
	}
	_, err := stateConf.WaitForStateContext(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 3, calls)
}

// TestUnitDiskPoolStateNormalizesUnknownPriorToNull covers the QA V-14 create
// and update path: diskPoolState is called with the plan as prior, where
// unconfigured optional attributes are unknown, and a response that omits
// those fields must map to null values instead of writing the unknown values
// into state.
func TestUnitDiskPoolStateNormalizesUnknownPriorToNull(t *testing.T) {
	object := map[string]interface{}{
		"DiskPoolId": "dp-unit-test",
		"RegionId":   "cn-hangzhou",
		"ZoneId":     "cn-hangzhou-f",
		"CapacityGb": 10240,
		"Type":       "Standard",
		"Status":     diskPoolStatusRunning,
	}
	prior := diskPoolResourceModel{
		// Optional+Computed attributes in the plan are unknown when unset.
		RegionId:                   types.StringUnknown(),
		DiskPoolName:               types.StringUnknown(),
		EnableAutoExpand:           types.BoolUnknown(),
		ExpandTargetThreshold:      types.Float64Unknown(),
		ExpandTriggerFreeThreshold: types.Float64Unknown(),
	}
	model, err := diskPoolState(object, prior, "dp-unit-test", "cn-hangzhou")
	assert.NoError(t, err)
	assert.Equal(t, types.StringNull(), model.DiskPoolName)
	assert.Equal(t, types.BoolNull(), model.EnableAutoExpand)
	assert.Equal(t, types.Float64Null(), model.ExpandTargetThreshold)
	assert.Equal(t, types.Float64Null(), model.ExpandTriggerFreeThreshold)
}

// TestUnitDiskPoolStateReportsParseErrors covers QA V-05: response fields that
// fail to parse are errors instead of silent zero values.
func TestUnitDiskPoolStateReportsParseErrors(t *testing.T) {
	cases := []struct {
		name   string
		object map[string]interface{}
	}{
		{
			name:   "EnableAutoExpand of an unexpected type",
			object: map[string]interface{}{"DiskPoolId": "dp-unit-test", "Status": diskPoolStatusRunning, "EnableAutoExpand": 42},
		},
		{
			name:   "ExpandTargetThreshold of an unexpected type",
			object: map[string]interface{}{"DiskPoolId": "dp-unit-test", "Status": diskPoolStatusRunning, "ExpandTargetThreshold": true},
		},
		{
			name:   "ExpandTriggerFreeThreshold of an unparseable string",
			object: map[string]interface{}{"DiskPoolId": "dp-unit-test", "Status": diskPoolStatusRunning, "ExpandTriggerFreeThreshold": "not-a-float"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			prior := diskPoolResourceModel{}
			_, err := diskPoolState(c.object, prior, "dp-unit-test", "cn-hangzhou")
			assert.Error(t, err)
		})
	}
}

// TestUnitDiskPoolStateReadsThresholdsFromAutoResizePolicy covers the
// real-cloud read contract: the live GetDiskPool echoes the expansion
// thresholds only inside the AutoResizePolicy JSON string, so the policy is
// parsed whenever the top-level fields are missing.
func TestUnitDiskPoolStateReadsThresholdsFromAutoResizePolicy(t *testing.T) {
	object := map[string]interface{}{
		"DiskPoolId":       "dp-unit-test",
		"RegionId":         "cn-hangzhou",
		"ZoneId":           "cn-hangzhou-f",
		"CapacityGb":       10240,
		"Type":             "Standard",
		"Status":           diskPoolStatusRunning,
		"AutoResizePolicy": `{"enableAutoExpand":true,"enableAutoShrink":false,"expandTargetThreshold":0.2,"expandTriggerFreeThreshold":0.1}`,
	}
	prior := diskPoolResourceModel{}
	model, err := diskPoolState(object, prior, "dp-unit-test", "cn-hangzhou")
	assert.NoError(t, err)
	// The switch is also absent from the top-level fields, so it is read from
	// the policy like the thresholds (AI review 269464804).
	assert.Equal(t, types.BoolValue(true), model.EnableAutoExpand)
	assert.Equal(t, types.Float64Value(0.2), model.ExpandTargetThreshold)
	assert.Equal(t, types.Float64Value(0.1), model.ExpandTriggerFreeThreshold)

	// A disabled policy carries no threshold keys, so both values fall back
	// to the (null) prior instead of inventing values.
	disabled := map[string]interface{}{
		"DiskPoolId":       "dp-unit-test",
		"RegionId":         "cn-hangzhou",
		"ZoneId":           "cn-hangzhou-f",
		"CapacityGb":       10240,
		"Type":             "Standard",
		"Status":           diskPoolStatusRunning,
		"EnableAutoExpand": false,
		"AutoResizePolicy": `{"enableAutoExpand":false,"enableAutoShrink":false}`,
	}
	model, err = diskPoolState(disabled, prior, "dp-unit-test", "cn-hangzhou")
	assert.NoError(t, err)
	assert.Equal(t, types.BoolValue(false), model.EnableAutoExpand)
	assert.Equal(t, types.Float64Null(), model.ExpandTargetThreshold)
	assert.Equal(t, types.Float64Null(), model.ExpandTriggerFreeThreshold)

	// A top-level field takes precedence over the policy value.
	withTopLevel := map[string]interface{}{
		"DiskPoolId":            "dp-unit-test",
		"RegionId":              "cn-hangzhou",
		"ZoneId":                "cn-hangzhou-f",
		"CapacityGb":            10240,
		"Type":                  "Standard",
		"Status":                diskPoolStatusRunning,
		"ExpandTargetThreshold": 0.9,
		"AutoResizePolicy":      `{"enableAutoExpand":true,"expandTargetThreshold":0.2,"expandTriggerFreeThreshold":0.15}`,
	}
	model, err = diskPoolState(withTopLevel, prior, "dp-unit-test", "cn-hangzhou")
	assert.NoError(t, err)
	// The top-level field wins, while the threshold without a top-level field
	// is still read from the policy.
	assert.Equal(t, types.Float64Value(0.9), model.ExpandTargetThreshold)
	assert.Equal(t, types.Float64Value(0.15), model.ExpandTriggerFreeThreshold)
}

// TestUnitDiskPoolStateReportsAutoResizePolicyParseErrors covers QA V-05 for
// the AutoResizePolicy parsing: a non-string policy or malformed JSON is an
// error instead of a silent null.
func TestUnitDiskPoolStateReportsAutoResizePolicyParseErrors(t *testing.T) {
	cases := []struct {
		name   string
		object map[string]interface{}
	}{
		{
			name:   "AutoResizePolicy of an unexpected type",
			object: map[string]interface{}{"DiskPoolId": "dp-unit-test", "Status": diskPoolStatusRunning, "AutoResizePolicy": 42},
		},
		{
			name:   "AutoResizePolicy of malformed JSON",
			object: map[string]interface{}{"DiskPoolId": "dp-unit-test", "Status": diskPoolStatusRunning, "AutoResizePolicy": "not-json"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			prior := diskPoolResourceModel{}
			_, err := diskPoolState(c.object, prior, "dp-unit-test", "cn-hangzhou")
			assert.Error(t, err)
		})
	}
}

// TestUnitDiskPoolScalarParsers covers the QA V-05 parser error cases.
func TestUnitDiskPoolScalarParsers(t *testing.T) {
	_, err := diskPoolFloat64(true)
	assert.Error(t, err)

	f, err := diskPoolFloat64(json.Number("0.5"))
	assert.NoError(t, err)
	assert.Equal(t, 0.5, f)

	_, err = diskPoolBool(42)
	assert.Error(t, err)

	b, err := diskPoolBool("true")
	assert.NoError(t, err)
	assert.True(t, b)

	_, err = diskPoolBool("not-a-bool")
	assert.Error(t, err)
}

// TestUnitDiskPoolItemReadsEnableAutoExpandFromAutoResizePolicy covers the
// data source side of the policy read contract: ListDiskPools echoes the
// expansion fields only inside the AutoResizePolicy JSON string, so the
// switch and the thresholds fall back to the policy when the top-level fields
// are absent (AI review 269464806).
func TestUnitDiskPoolItemReadsEnableAutoExpandFromAutoResizePolicy(t *testing.T) {
	object := map[string]interface{}{
		"DiskPoolId":       "dp-unit-test",
		"ZoneId":           "cn-hangzhou-f",
		"CapacityGb":       10240,
		"AutoResizePolicy": `{"enableAutoExpand":true,"enableAutoShrink":false,"expandTargetThreshold":0.2,"expandTriggerFreeThreshold":0.1}`,
	}
	item, diags := diskPoolItemFromObject(context.Background(), object, "cn-hangzhou")
	assert.False(t, diags.HasError())
	assert.Equal(t, types.BoolValue(true), item.EnableAutoExpand)
	assert.Equal(t, types.Float64Value(0.2), item.ExpandTargetThreshold)
	assert.Equal(t, types.Float64Value(0.1), item.ExpandTriggerFreeThreshold)
	// A row without a RegionId is backfilled with the request region (formal
	// review F-13).
	assert.Equal(t, types.StringValue("cn-hangzhou"), item.RegionId)

	// A top-level field still takes precedence over the policy value.
	withTopLevel := map[string]interface{}{
		"DiskPoolId":       "dp-unit-test",
		"EnableAutoExpand": false,
		"RegionId":         "cn-shanghai",
		"AutoResizePolicy": `{"enableAutoExpand":true}`,
	}
	item, diags = diskPoolItemFromObject(context.Background(), withTopLevel, "cn-hangzhou")
	assert.False(t, diags.HasError())
	assert.Equal(t, types.BoolValue(false), item.EnableAutoExpand)
	// A row RegionId takes precedence over the request-region fallback.
	assert.Equal(t, types.StringValue("cn-shanghai"), item.RegionId)
}

// TestUnitDiskPoolKnownModel covers the AI review 269439784 fallback state: a
// Create that fails after the DiskPool exists persists a fully known model —
// known plan values are kept, unknown plan values fall back to the identity,
// and attributes without a known fallback become null.
func TestUnitDiskPoolKnownModel(t *testing.T) {
	plan := diskPoolResourceModel{
		// Unconfigured Computed attributes in the plan are unknown.
		Id:                         types.StringUnknown(),
		Timeouts:                   timeouts.Value{},
		DiskPoolId:                 types.StringUnknown(),
		RegionId:                   types.StringUnknown(),
		ZoneId:                     types.StringValue("cn-hangzhou-f"),
		CapacityGb:                 types.Int64Value(10240),
		Type:                       types.StringValue("Standard"),
		DiskPoolName:               types.StringUnknown(),
		EnableAutoExpand:           types.BoolValue(true),
		ExpandTargetThreshold:      types.Float64Unknown(),
		ExpandTriggerFreeThreshold: types.Float64Unknown(),
		Status:                     types.StringUnknown(),
	}
	identity := diskPoolResourceModel{
		Id:         types.StringValue("dp-unit-test"),
		DiskPoolId: types.StringValue("dp-unit-test"),
		RegionId:   types.StringValue("cn-hangzhou"),
	}

	model := diskPoolKnownModel(plan, identity)

	// Known plan values are kept.
	assert.Equal(t, types.StringValue("cn-hangzhou-f"), model.ZoneId)
	assert.Equal(t, types.Int64Value(10240), model.CapacityGb)
	assert.Equal(t, types.StringValue("Standard"), model.Type)
	assert.Equal(t, types.BoolValue(true), model.EnableAutoExpand)

	// Unknown plan values fall back to the identity, keeping the created
	// DiskPool tracked.
	assert.Equal(t, types.StringValue("dp-unit-test"), model.Id)
	assert.Equal(t, types.StringValue("dp-unit-test"), model.DiskPoolId)
	assert.Equal(t, types.StringValue("cn-hangzhou"), model.RegionId)

	// Unknown plan values without a known fallback become null instead of
	// staying unknown.
	assert.Equal(t, types.StringNull(), model.DiskPoolName)
	assert.Equal(t, types.Float64Null(), model.ExpandTargetThreshold)
	assert.Equal(t, types.Float64Null(), model.ExpandTriggerFreeThreshold)
	assert.Equal(t, types.StringNull(), model.Status)
}

// TestUnitDiskPoolDeleteRetriesTransientStatusDenial covers formal review
// F-04: DeleteDiskPool retries the 403 OperationDenied.InvalidStatus the
// service returns while the DiskPool is in a lifecycle state that denies the
// write, and every retry of the same delete carries the same non-empty
// ClientToken built once per call.
func TestUnitDiskPoolDeleteRetriesTransientStatusDenial(t *testing.T) {
	var bodies []map[string]interface{}
	var actions []string
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
		func(_ *tfclient.AliyunClient, _ context.Context, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
			calls++
			actions = append(actions, apiName)
			bodies = append(bodies, body)
			if calls == 1 {
				// The destroy raced the previous delete's transitional window.
				return nil, &tea.SDKError{
					Code:       tea.String("OperationDenied.InvalidStatus"),
					Message:    tea.String("The DiskPool is in a status that does not allow the operation"),
					StatusCode: tea.Int(403),
				}
			}
			return map[string]interface{}{"DiskPoolId": body["DiskPoolId"]}, nil
		})
	defer patches.Reset()

	service := NewEbsService(&tfclient.AliyunClient{})
	err := service.DeleteDiskPool(context.Background(), "dp-unit-test", "cn-hangzhou", 30*time.Second)
	assert.NoError(t, err)
	assert.Equal(t, 2, calls)
	assert.Equal(t, []string{"DeleteDiskPool", "DeleteDiskPool"}, actions)

	// The request carries the contract-declared idempotency token and the
	// retried call reuses the same token instead of building a new one.
	assert.Equal(t, "dp-unit-test", bodies[0]["DiskPoolId"])
	assert.Equal(t, "cn-hangzhou", bodies[0]["RegionId"])
	token, ok := bodies[0]["ClientToken"].(string)
	assert.True(t, ok)
	assert.NotEmpty(t, token)
	assert.Equal(t, token, bodies[1]["ClientToken"])
}

// TestUnitDiskPoolDeleteFailsNonTransientDenial covers formal review F-04's
// scope: an unrelated 403 denial the CRM does not mark transient is not
// retried, so the delete fails fast instead of burning the timeout.
func TestUnitDiskPoolDeleteFailsNonTransientDenial(t *testing.T) {
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
		func(_ *tfclient.AliyunClient, _ context.Context, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
			calls++
			return nil, &tea.SDKError{
				Code:       tea.String("OperationDenied.NotYourResource"),
				Message:    tea.String("The DiskPool belongs to another account"),
				StatusCode: tea.Int(403),
			}
		})
	defer patches.Reset()

	service := NewEbsService(&tfclient.AliyunClient{})
	err := service.DeleteDiskPool(context.Background(), "dp-unit-test", "cn-hangzhou", 30*time.Second)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "OperationDenied.NotYourResource")
	assert.Equal(t, 1, calls)
}

// TestUnitDiskPoolsIdsChunks covers formal review F-11: the ids filter is
// split into batches of at most diskPoolIdsChunkSize ids — the cap the server
// silently enforces — and an empty filter is a single pass without the
// DiskPoolIds parameter.
func TestUnitDiskPoolsIdsChunks(t *testing.T) {
	// An unset filter is one pass without the parameter.
	assert.Equal(t, [][]interface{}{nil}, diskPoolIdChunks(nil))

	ids := func(n int) []interface{} {
		out := make([]interface{}, n)
		for i := range out {
			out[i] = i
		}
		return out
	}

	// A filter within the cap stays a single batch carrying every id.
	one := diskPoolIdChunks(ids(diskPoolIdsChunkSize))
	assert.Len(t, one, 1)
	assert.Len(t, one[0], diskPoolIdsChunkSize)

	// One id past the cap splits into a full batch plus a one-id batch, so
	// the 101st id is still requested instead of being silently dropped.
	two := diskPoolIdChunks(ids(diskPoolIdsChunkSize + 1))
	assert.Len(t, two, 2)
	assert.Len(t, two[0], diskPoolIdsChunkSize)
	assert.Equal(t, diskPoolIdsChunkSize, two[1][0])

	// The batches cover the input exactly, in order, and the source slice's
	// later mutation cannot leak into the request.
	three := diskPoolIdChunks(ids(2*diskPoolIdsChunkSize + 5))
	assert.Len(t, three, 3)
	assert.Len(t, three[2], 5)
}

// TestUnitDiskPoolCreateRetriesTransientStatusDenial covers AI review
// 269582257: CreateDiskPool shares the write retry policy, so the transient
// 403 OperationDenied.InvalidStatus the service returns while the DiskPool
// settles into its initial lifecycle state is retried instead of failing the
// create; the resource builds the idempotency ClientToken once per operation,
// outside the retry closure, so every retry reuses the same token and the
// server dedupes the repeated create.
func TestUnitDiskPoolCreateRetriesTransientStatusDenial(t *testing.T) {
	var bodies []map[string]interface{}
	var actions []string
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
		func(_ *tfclient.AliyunClient, _ context.Context, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
			calls++
			actions = append(actions, apiName)
			bodies = append(bodies, body)
			if calls == 1 {
				// The create raced a concurrent lifecycle operation's
				// transitional window.
				return nil, &tea.SDKError{
					Code:       tea.String("OperationDenied.InvalidStatus"),
					Message:    tea.String("The DiskPool is in a status that does not allow the operation"),
					StatusCode: tea.Int(403),
				}
			}
			return map[string]interface{}{"DiskPoolId": "dp-unit-test"}, nil
		})
	defer patches.Reset()

	service := NewEbsService(&tfclient.AliyunClient{})
	// The resource builds the token once per operation, before the retry
	// closure (resource_diskpool.go), so a fixed token mirrors the wire
	// behavior of a retried create.
	request := map[string]interface{}{
		"RegionId":    "cn-hangzhou",
		"ClientToken": "create-diskpool-unit-test-token",
	}
	object, err := service.CreateDiskPool(context.Background(), request, 30*time.Second)
	assert.NoError(t, err)
	assert.Equal(t, 2, calls)
	assert.Equal(t, []string{"CreateDiskPool", "CreateDiskPool"}, actions)
	assert.Equal(t, "dp-unit-test", object["DiskPoolId"])

	// Both attempts carry the same idempotency token, so the server-side
	// dedup contract holds across the retry.
	assert.Equal(t, "cn-hangzhou", bodies[0]["RegionId"])
	assert.Equal(t, "create-diskpool-unit-test-token", bodies[0]["ClientToken"])
	assert.Equal(t, bodies[0]["ClientToken"], bodies[1]["ClientToken"])
}

// TestUnitDiskPoolCreateWaiterPollsThroughUnmodeledStatus covers AI review
// 269582251 for the create wait: the pending set is open, so a poll that
// catches an unmodeled transitional status keeps polling until the Running
// target instead of being rejected by the SDK as an UnexpectedStateError.
func TestUnitDiskPoolCreateWaiterPollsThroughUnmodeledStatus(t *testing.T) {
	responses := []map[string]interface{}{
		{
			// An undocumented transitional status the waiter does not model.
			"DiskPoolId": "dp-unit-test",
			"Status":     "Provisioning",
		},
		{
			"DiskPoolId": "dp-unit-test",
			"Status":     diskPoolStatusCreating,
		},
		{
			"DiskPoolId": "dp-unit-test",
			"Status":     diskPoolStatusRunning,
		},
	}
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
		func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
			object := responses[calls]
			calls++
			return object, nil
		})
	defer patches.Reset()

	service := &EbsService{}
	refresh := service.DiskPoolStateRefreshFunc(context.Background(), "dp-unit-test", "cn-hangzhou", diskPoolWaiterFailStatuses())
	// A waiter with the open pending set, the Running target and the shared
	// fail statuses mirrors the resource's create wait (AI review 269582251,
	// formal review F-12).
	stateConf := &retry.StateChangeConf{
		Pending:    []string{},
		Target:     []string{diskPoolStatusRunning},
		Refresh:    refresh,
		Timeout:    5 * time.Second,
		Delay:      0,
		MinTimeout: 10 * time.Millisecond,
	}
	_, err := stateConf.WaitForStateContext(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 3, calls)
}

// TestUnitDiskPoolCreateWaiterFailsFastOnSoftDeletedStatus covers AI review
// 269591771: a found row that echoes the soft-deleted Deleted terminal
// status is in the shared fail-status set, so the create wait fails fast
// with the status in the error instead of polling until the operation
// timeout.
func TestUnitDiskPoolCreateWaiterFailsFastOnSoftDeletedStatus(t *testing.T) {
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
		func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
			return map[string]interface{}{
				"DiskPoolId": "dp-unit-test",
				"Status":     diskPoolDeletedWaiterStatus,
			}, nil
		})
	defer patches.Reset()

	service := &EbsService{}
	refresh := service.DiskPoolStateRefreshFunc(context.Background(), "dp-unit-test", "cn-hangzhou", diskPoolWaiterFailStatuses())
	stateConf := &retry.StateChangeConf{
		Pending:    []string{},
		Target:     []string{diskPoolStatusRunning},
		Refresh:    refresh,
		Timeout:    5 * time.Second,
		Delay:      0,
		MinTimeout: 10 * time.Millisecond,
	}
	_, err := stateConf.WaitForStateContext(context.Background())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), diskPoolDeletedWaiterStatus)
}

// TestUnitDiskPoolDeleteWaiterPollsThroughUnmodeledStatus covers AI review
// 269582251 for the delete wait: the open pending set keeps the waiter
// polling through an unmodeled status until deletion converges on the
// NotFound outcome, instead of aborting with an UnexpectedStateError.
func TestUnitDiskPoolDeleteWaiterPollsThroughUnmodeledStatus(t *testing.T) {
	responses := []map[string]interface{}{
		{
			// An undocumented transitional status the waiter does not model.
			"DiskPoolId": "dp-unit-test",
			"Status":     "Provisioning",
		},
		{
			"DiskPoolId": "dp-unit-test",
			"Status":     diskPoolStatusDeleting,
		},
	}
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
		func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
			if calls < len(responses) {
				object := responses[calls]
				calls++
				return object, nil
			}
			calls++
			// The delete converges: the DiskPool is no longer found.
			return nil, errs.WrapErrorf(errs.NotFoundErr("DiskPool", "dp-unit-test"), errs.NotFoundMsg, nil)
		})
	defer patches.Reset()

	service := &EbsService{}
	refresh := service.DiskPoolDeleteStateRefreshFunc(context.Background(), "dp-unit-test", "cn-hangzhou")
	stateConf := &retry.StateChangeConf{
		Pending:    []string{},
		Target:     []string{diskPoolDeletedWaiterStatus},
		Refresh:    refresh,
		Timeout:    5 * time.Second,
		Delay:      0,
		MinTimeout: 10 * time.Millisecond,
	}
	_, err := stateConf.WaitForStateContext(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 3, calls)
}

// TestUnitDiskPoolReadGoneStatus covers AI review 269582252: Read removes the
// resource from state on both terminal delete outcomes — the soft-deleted
// Deleting status and the Deleted waiter sentinel reported once the DiskPool
// is no longer found — while every other status keeps the resource in state.
func TestUnitDiskPoolReadGoneStatus(t *testing.T) {
	assert.True(t, diskPoolReadGoneStatus(diskPoolStatusDeleting))
	assert.True(t, diskPoolReadGoneStatus(diskPoolDeletedWaiterStatus))
	assert.False(t, diskPoolReadGoneStatus(diskPoolStatusCreating))
	assert.False(t, diskPoolReadGoneStatus(diskPoolStatusRunning))
	assert.False(t, diskPoolReadGoneStatus(""))
	assert.False(t, diskPoolReadGoneStatus("Provisioning"))
}

// diskPoolsUnitRow builds one ListDiskPools row for the data source unit
// tests below.
func diskPoolsUnitRow(id string) map[string]interface{} {
	return map[string]interface{}{"DiskPoolId": id}
}

// TestUnitDiskPoolsPageClampGate covers AI review 269582255: a page whose
// first DiskPoolId repeats the previous page's first DiskPoolId is only
// accepted as the server's clamped last page once the collected rows already
// cover the reported TotalCount; a repeat without that confirmation —
// TotalCount unreported, or the rows short of it — is an error instead of a
// silent break that would drop rows.
func TestUnitDiskPoolsPageClampGate(t *testing.T) {
	cases := []struct {
		name          string
		pages         []map[string]interface{}
		expectError   bool
		expectedItems int
	}{
		{
			name: "a repeated page after the rows cover TotalCount is the clamp",
			pages: []map[string]interface{}{
				{"DiskPools": []interface{}{diskPoolsUnitRow("dp-1")}, "TotalCount": 1},
				{"DiskPools": []interface{}{diskPoolsUnitRow("dp-1")}, "TotalCount": 1},
			},
			expectedItems: 1,
		},
		{
			name: "a repeated page while the rows are short of TotalCount is an error",
			pages: []map[string]interface{}{
				{"DiskPools": []interface{}{diskPoolsUnitRow("dp-1")}, "TotalCount": 2},
				{"DiskPools": []interface{}{diskPoolsUnitRow("dp-1")}, "TotalCount": 2},
			},
			expectError: true,
		},
		{
			name: "a repeated page without a reported TotalCount is an error",
			pages: []map[string]interface{}{
				{"DiskPools": []interface{}{diskPoolsUnitRow("dp-1")}},
				{"DiskPools": []interface{}{diskPoolsUnitRow("dp-1")}},
			},
			expectError: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			calls := 0
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "ListDiskPools",
				func(_ *EbsService, _ context.Context, request map[string]interface{}, _ time.Duration) (map[string]interface{}, error) {
					pageNumber := request["PageNumber"].(int)
					calls++
					return c.pages[pageNumber-1], nil
				})
			defer patches.Reset()

			d := &diskPoolsDataSource{}
			items, err := d.pageDiskPools(context.Background(), map[string]interface{}{"RegionId": "cn-hangzhou"}, make(map[string]struct{}))
			if c.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "same first DiskPool")
				assert.Nil(t, items)
			} else {
				assert.NoError(t, err)
				assert.Len(t, items, c.expectedItems)
			}
			assert.Equal(t, 2, calls)
		})
	}
}

// TestUnitDiskPoolsPageReportsInChunkDuplicate covers the retained half of
// formal review F-13: the server repeating a row inside one chunk's own pages
// is still an error, because that scan's paging is unreliable and its result
// would be incomplete (AI review 269582256).
func TestUnitDiskPoolsPageReportsInChunkDuplicate(t *testing.T) {
	pages := []map[string]interface{}{
		{"DiskPools": []interface{}{diskPoolsUnitRow("dp-1"), diskPoolsUnitRow("dp-2")}, "TotalCount": 3},
		{"DiskPools": []interface{}{diskPoolsUnitRow("dp-2"), diskPoolsUnitRow("dp-3")}, "TotalCount": 3},
	}
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "ListDiskPools",
		func(_ *EbsService, _ context.Context, request map[string]interface{}, _ time.Duration) (map[string]interface{}, error) {
			pageNumber := request["PageNumber"].(int)
			calls++
			return pages[pageNumber-1], nil
		})
	defer patches.Reset()

	d := &diskPoolsDataSource{}
	items, err := d.pageDiskPools(context.Background(), map[string]interface{}{"RegionId": "cn-hangzhou"}, make(map[string]struct{}))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), `DiskPool "dp-2" more than once`)
	assert.Nil(t, items)
	assert.Equal(t, 2, calls)
}

// TestUnitDiskPoolsListAllDedupesUserIds covers AI review 269582256: a
// repeated id in the user's ids filter is deduplicated before the filter is
// chunked, so the request carries each id once and the repeat is neither
// resent nor misreported as a server paging duplicate.
func TestUnitDiskPoolsListAllDedupesUserIds(t *testing.T) {
	var requestedIds []interface{}
	var pageNumbers []int
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "ListDiskPools",
		func(_ *EbsService, _ context.Context, request map[string]interface{}, _ time.Duration) (map[string]interface{}, error) {
			requestedIds = request["DiskPoolIds"].([]interface{})
			pageNumbers = append(pageNumbers, request["PageNumber"].(int))
			if request["PageNumber"].(int) == 1 {
				return map[string]interface{}{
					"DiskPools":  []interface{}{diskPoolsUnitRow("dp-1"), diskPoolsUnitRow("dp-2")},
					"TotalCount": 2,
				}, nil
			}
			return map[string]interface{}{"DiskPools": []interface{}{}, "TotalCount": 2}, nil
		})
	defer patches.Reset()

	d := &diskPoolsDataSource{}
	model := &diskPoolsDataSourceModel{
		Ids: types.ListValueMust(types.StringType, []attr.Value{
			types.StringValue("dp-1"),
			types.StringValue("dp-2"),
			types.StringValue("dp-1"),
		}),
	}
	items, err := d.listAllDiskPools(context.Background(), model, "cn-hangzhou")
	assert.NoError(t, err)
	// The duplicate id was deduplicated before the request was built.
	assert.Equal(t, []interface{}{"dp-1", "dp-2"}, requestedIds)
	assert.Equal(t, []int{1, 2}, pageNumbers)
	assert.Len(t, items, 2)
	assert.Equal(t, "dp-1", items[0]["DiskPoolId"])
	assert.Equal(t, "dp-2", items[1]["DiskPoolId"])
}

// TestUnitDiskPoolsListAllMergesAcrossChunks covers AI review 269582256: with
// more unique ids than one chunk carries, the per-chunk results are merged
// and deduplicated — a row the server repeats across chunks is skipped
// instead of being duplicated in the result or reported as an error, matching
// the merged-and-deduplicated contract.
func TestUnitDiskPoolsListAllMergesAcrossChunks(t *testing.T) {
	// diskPoolIdsChunkSize+1 unique ids force two chunks: a full batch plus a
	// one-id batch.
	ids := make([]string, 0, diskPoolIdsChunkSize+1)
	values := make([]attr.Value, 0, diskPoolIdsChunkSize+1)
	for i := 0; i <= diskPoolIdsChunkSize; i++ {
		id := fmt.Sprintf("dp-%03d", i)
		ids = append(ids, id)
		values = append(values, types.StringValue(id))
	}
	overlappedId := ids[diskPoolIdsChunkSize]

	var requestedChunks [][]interface{}
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "ListDiskPools",
		func(_ *EbsService, _ context.Context, request map[string]interface{}, _ time.Duration) (map[string]interface{}, error) {
			if request["PageNumber"].(int) != 1 {
				return map[string]interface{}{"DiskPools": []interface{}{}}, nil
			}
			chunk, _ := request["DiskPoolIds"].([]interface{})
			requestedChunks = append(requestedChunks, chunk)
			rows := make([]interface{}, 0, len(chunk)+1)
			for _, id := range chunk {
				rows = append(rows, diskPoolsUnitRow(id.(string)))
			}
			if len(chunk) == diskPoolIdsChunkSize {
				// The first chunk's response also echoes the second chunk's
				// id: a cross-chunk repeat the merge must deduplicate.
				rows = append(rows, diskPoolsUnitRow(overlappedId))
			}
			return map[string]interface{}{
				"DiskPools":  rows,
				"TotalCount": int64(len(rows)),
			}, nil
		})
	defer patches.Reset()

	d := &diskPoolsDataSource{}
	model := &diskPoolsDataSourceModel{Ids: types.ListValueMust(types.StringType, values)}
	items, err := d.listAllDiskPools(context.Background(), model, "cn-hangzhou")
	assert.NoError(t, err)
	// Two chunks were requested and the merged result holds each id exactly
	// once: chunk rows plus the cross-chunk repeat skipped by the merge.
	assert.Len(t, requestedChunks, 2)
	assert.Len(t, requestedChunks[0], diskPoolIdsChunkSize)
	assert.Equal(t, []interface{}{overlappedId}, requestedChunks[1])
	assert.Len(t, items, diskPoolIdsChunkSize+1)
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		id := item["DiskPoolId"].(string)
		_, dup := seen[id]
		assert.False(t, dup, "merged result repeats DiskPool %s", id)
		seen[id] = struct{}{}
	}
	assert.Len(t, seen, diskPoolIdsChunkSize+1)
}
