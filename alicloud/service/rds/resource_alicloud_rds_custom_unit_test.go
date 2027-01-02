package rds

import (
	"context"
	"encoding/json"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeRdsCustomTestJSON(t *testing.T, w http.ResponseWriter, body map[string]interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Error(err)
	}
}

func newRdsCustomTestResourceData(t *testing.T) *schema.ResourceData {
	t.Helper()
	d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustom().Schema, map[string]interface{}{"force": false})
	d.SetId("rc-test")
	return d
}

func TestUnitRdsCustomUserDataDiffSuppressesOnlyEquivalentContent(t *testing.T) {
	for _, tc := range []struct {
		name      string
		old       string
		new       string
		oldBase64 bool
		newBase64 bool
		suppress  bool
	}{
		{name: "plain to base64 equivalent mode switch", old: "hello", new: "aGVsbG8=", newBase64: true, suppress: true},
		{name: "base64 to plain equivalent mode switch", old: "aGVsbG8=", oldBase64: true, new: "hello", suppress: true},
		{name: "plain text matches", old: "hello", new: "hello", suppress: true},
		{name: "base64 content matches", old: "aGVsbG8=", oldBase64: true, new: "aGVsbG8=", newBase64: true, suppress: true},
		{name: "plain to base64 content change remains visible", old: "hello", new: "d29ybGQ=", newBase64: true},
		{name: "base64 to plain content change remains visible", old: "aGVsbG8=", oldBase64: true, new: "world"},
		{name: "same literal changes meaning across modes", old: "aGVsbG8=", oldBase64: true, new: "aGVsbG8="},
		{name: "invalid old base64 remains visible", old: "not-base64", oldBase64: true, new: "hello"},
		{name: "invalid new base64 remains visible", old: "hello", new: "not-base64", newBase64: true},
		{name: "empty plain values match", old: "", new: "", suppress: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.suppress, suppressRdsCustomUserDataDiffForModes(tc.old, tc.new, tc.oldBase64, tc.newBase64))
		})
	}

	t.Run("resource diff uses old and new modes", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustom().Schema, map[string]interface{}{"user_data_in_base64": true})
		assert.True(t, suppressRdsCustomUserDataDiff("user_data", "hello", "aGVsbG8=", d))
	})
}

func TestUnitRdsCustomUserDataStateMatchesInputMode(t *testing.T) {
	assert.Equal(t, "hello", rdsCustomUserDataStateValue("aGVsbG8=", false))
	assert.Equal(t, "aGVsbG8=", rdsCustomUserDataStateValue("aGVsbG8=", true))
	assert.Equal(t, "not-base64", rdsCustomUserDataStateValue("not-base64", false))

	plain, ok := rdsCustomUserDataContent("aGVsbG8=", true)
	require.True(t, ok)
	assert.Equal(t, "hello", plain)

	literal, ok := rdsCustomUserDataContent("aGVsbG8=", false)
	require.True(t, ok)
	assert.Equal(t, "aGVsbG8=", literal)

	_, ok = rdsCustomUserDataContent("not-base64", true)
	assert.False(t, ok)
}

func TestUnitRdsCustomUserDataReadStateSuppressesEquivalentDiff(t *testing.T) {
	plainState := rdsCustomUserDataStateValue("aGVsbG8=", false)
	assert.Equal(t, "hello", plainState)
	assert.True(t, suppressRdsCustomUserDataDiffForModes(plainState, "aGVsbG8=", false, true))
	assert.True(t, suppressRdsCustomUserDataDiffForModes(plainState, "hello", false, false))
	assert.False(t, suppressRdsCustomUserDataDiffForModes(plainState, "world", false, false))

	base64State := rdsCustomUserDataStateValue("aGVsbG8=", true)
	assert.Equal(t, "aGVsbG8=", base64State)
	assert.True(t, suppressRdsCustomUserDataDiffForModes(base64State, "hello", true, false))
	assert.True(t, suppressRdsCustomUserDataDiffForModes(base64State, "aGVsbG8=", true, true))
	assert.False(t, suppressRdsCustomUserDataDiffForModes(base64State, "aGVsbG8=", true, false))
	assert.False(t, suppressRdsCustomUserDataDiffForModes(base64State, "d29ybGQ=", true, true))
}

func TestUnitRdsCustomDeleteStateRefreshConvergesOnNotFound(t *testing.T) {
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "DescribeRCInstanceAttribute", r.Form.Get("Action"))
		writeRdsHTTP400Error(t, w, "InvalidInstanceId.NotFound", "instance does not exist")
	})
	refresh := (&RdsServiceV2{client: client}).RdsCustomDeleteStateRefreshFunc("rc-test", "Status", "Stopped")
	_, state, err := refresh()
	require.NoError(t, err)
	assert.Equal(t, "Stopped", state)
}

func TestUnitRdsCustomDeleteNotFoundConverges(t *testing.T) {
	t.Run("disable protection write", func(t *testing.T) {
		var deleteCalls int32
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch r.Form.Get("Action") {
			case "DescribeRCInstanceAttribute":
				writeRdsCustomTestJSON(t, w, map[string]interface{}{"DeletionProtection": true, "InstanceChargeType": "PostPaid", "Status": "Stopped"})
			case "ModifyRCInstanceAttribute":
				writeRdsHTTP400Error(t, w, "InvalidDBInstanceId.NotFound", "instance does not exist")
			case "DeleteRCInstances":
				atomic.AddInt32(&deleteCalls, 1)
				writeRdsCustomTestJSON(t, w, map[string]interface{}{})
			default:
				t.Errorf("unexpected action %s", r.Form.Get("Action"))
			}
		})
		err := resourceAliCloudRdsCustomDelete(newRdsCustomTestResourceData(t), client)
		require.NoError(t, err)
		assert.Zero(t, atomic.LoadInt32(&deleteCalls))
	})

	t.Run("stop write", func(t *testing.T) {
		var deleteCalls int32
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch r.Form.Get("Action") {
			case "DescribeRCInstanceAttribute":
				writeRdsCustomTestJSON(t, w, map[string]interface{}{"DeletionProtection": false, "InstanceChargeType": "PostPaid", "Status": "Running"})
			case "StopRCInstance":
				writeRdsHTTP400Error(t, w, "InvalidInstanceId.NotFound", "instance does not exist")
			case "DeleteRCInstances":
				atomic.AddInt32(&deleteCalls, 1)
				writeRdsCustomTestJSON(t, w, map[string]interface{}{})
			default:
				t.Errorf("unexpected action %s", r.Form.Get("Action"))
			}
		})
		err := resourceAliCloudRdsCustomDelete(newRdsCustomTestResourceData(t), client)
		require.NoError(t, err)
		assert.Zero(t, atomic.LoadInt32(&deleteCalls))
	})

	t.Run("disable protection wait", func(t *testing.T) {
		var describeCalls int32
		var deleteCalls int32
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch r.Form.Get("Action") {
			case "DescribeRCInstanceAttribute":
				if atomic.AddInt32(&describeCalls, 1) == 1 {
					writeRdsCustomTestJSON(t, w, map[string]interface{}{"DeletionProtection": true, "InstanceChargeType": "PostPaid", "Status": "Stopped"})
					return
				}
				writeRdsHTTP400Error(t, w, "InvalidDBInstance.NotFound", "instance does not exist")
			case "ModifyRCInstanceAttribute":
				writeRdsCustomTestJSON(t, w, map[string]interface{}{})
			case "DeleteRCInstances":
				atomic.AddInt32(&deleteCalls, 1)
				writeRdsCustomTestJSON(t, w, map[string]interface{}{})
			default:
				t.Errorf("unexpected action %s", r.Form.Get("Action"))
			}
		})
		err := resourceAliCloudRdsCustomDelete(newRdsCustomTestResourceData(t), client)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, atomic.LoadInt32(&describeCalls), int32(2))
		assert.Zero(t, atomic.LoadInt32(&deleteCalls))
	})

	t.Run("stop wait", func(t *testing.T) {
		var describeCalls int32
		var deleteCalls int32
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch r.Form.Get("Action") {
			case "DescribeRCInstanceAttribute":
				if atomic.AddInt32(&describeCalls, 1) == 1 {
					writeRdsCustomTestJSON(t, w, map[string]interface{}{"DeletionProtection": false, "InstanceChargeType": "PostPaid", "Status": "Running"})
					return
				}
				writeRdsHTTP400Error(t, w, "InvalidDBInstanceId.NotFound", "instance does not exist")
			case "StopRCInstance":
				writeRdsCustomTestJSON(t, w, map[string]interface{}{})
			case "DeleteRCInstances":
				atomic.AddInt32(&deleteCalls, 1)
				writeRdsCustomTestJSON(t, w, map[string]interface{}{})
			default:
				t.Errorf("unexpected action %s", r.Form.Get("Action"))
			}
		})
		err := resourceAliCloudRdsCustomDelete(newRdsCustomTestResourceData(t), client)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, atomic.LoadInt32(&describeCalls), int32(2))
		assert.Zero(t, atomic.LoadInt32(&deleteCalls))
	})
}

func TestUnitRdsCustomDeleteToleratesDescribeFields(t *testing.T) {
	for _, tc := range []struct {
		name       string
		protection interface{}
	}{
		{name: "missing deletion protection"},
		{name: "unparseable deletion protection", protection: "not-a-boolean"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var describeCalls int32
			var deleteCalls int32
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case "DescribeRCInstanceAttribute":
					if atomic.AddInt32(&describeCalls, 1) == 1 {
						body := map[string]interface{}{"InstanceChargeType": "PostPaid", "Status": "Stopped"}
						if tc.protection != nil {
							body["DeletionProtection"] = tc.protection
						}
						writeRdsCustomTestJSON(t, w, body)
						return
					}
					writeRdsHTTP400Error(t, w, "InvalidDBInstanceId.NotFound", "instance does not exist")
				case "DeleteRCInstances":
					atomic.AddInt32(&deleteCalls, 1)
					writeRdsCustomTestJSON(t, w, map[string]interface{}{})
				default:
					t.Errorf("unexpected action %s", r.Form.Get("Action"))
				}
			})
			err := resourceAliCloudRdsCustomDelete(newRdsCustomTestResourceData(t), client)
			require.NoError(t, err)
			assert.Equal(t, int32(1), atomic.LoadInt32(&deleteCalls))
		})
	}

	t.Run("missing charge type converges when the instance disappears", func(t *testing.T) {
		var describeCalls int32
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "DescribeRCInstanceAttribute", r.Form.Get("Action"))
			if atomic.AddInt32(&describeCalls, 1) == 1 {
				writeRdsCustomTestJSON(t, w, map[string]interface{}{"DeletionProtection": false, "Status": "Stopped"})
				return
			}
			writeRdsHTTP400Error(t, w, "InvalidDBInstanceId.NotFound", "instance does not exist")
		})
		err := resourceAliCloudRdsCustomDelete(newRdsCustomTestResourceData(t), client)
		require.NoError(t, err)
		assert.Equal(t, int32(2), atomic.LoadInt32(&describeCalls))
	})

	t.Run("persistent unknown charge type is diagnosable", func(t *testing.T) {
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "DescribeRCInstanceAttribute", r.Form.Get("Action"))
			writeRdsCustomTestJSON(t, w, map[string]interface{}{"DeletionProtection": false, "InstanceChargeType": "Unexpected", "Status": "Stopped"})
		})
		err := resourceAliCloudRdsCustomDelete(newRdsCustomTestResourceData(t), client)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "unsupported RDS Custom instance charge type")
		assert.Contains(t, err.Error(), "rc-test")
	})
}

func TestUnitRdsCustomRefundRetriesSystemBusyWithSameClientToken(t *testing.T) {
	var refundCalls int32
	tokens := make(chan string, 2)
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "QueryAvailableInstances":
			writeRdsCustomTestJSON(t, w, map[string]interface{}{"Data": map[string]interface{}{"InstanceList": []interface{}{map[string]interface{}{
				"InstanceID": "rc-test", "ProductCode": "rds", "ProductType": "rds", "SubscriptionType": "Subscription", "Status": "Available",
			}}}})
		case "RefundInstance":
			tokens <- r.Form.Get("ClientToken")
			if atomic.AddInt32(&refundCalls, 1) == 1 {
				writeRdsHTTP400Error(t, w, "SystemBusyError", "billing is temporarily busy")
				return
			}
			writeRdsCustomTestJSON(t, w, map[string]interface{}{})
		default:
			t.Errorf("unexpected action %s", r.Form.Get("Action"))
		}
	})
	d := newRdsCustomTestResourceData(t)
	err := refundRdsCustomPrePaidInstance(context.Background(), d, client, RdsServiceV2{client: client}, time.Now().Add(10*time.Second))
	require.NoError(t, err)
	assert.Equal(t, int32(2), atomic.LoadInt32(&refundCalls))
	firstToken := <-tokens
	secondToken := <-tokens
	assert.NotEmpty(t, firstToken)
	assert.Equal(t, firstToken, secondToken)
}

func TestUnitRdsCustomRefundRechecksMissingBillingRow(t *testing.T) {
	var queryCalls int32
	var refundCalls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "QueryAvailableInstances":
			atomic.AddInt32(&queryCalls, 1)
			writeRdsCustomTestJSON(t, w, map[string]interface{}{"Data": map[string]interface{}{"InstanceList": []interface{}{}}})
		case "DescribeRCInstanceAttribute":
			writeRdsCustomTestJSON(t, w, map[string]interface{}{"InstanceId": "rc-test"})
		case "RefundInstance":
			atomic.AddInt32(&refundCalls, 1)
			writeRdsCustomTestJSON(t, w, map[string]interface{}{})
		default:
			t.Errorf("unexpected action %s", r.Form.Get("Action"))
		}
	})
	d := newRdsCustomTestResourceData(t)
	err := refundRdsCustomPrePaidInstance(context.Background(), d, client, RdsServiceV2{client: client}, time.Now().Add(4*time.Second))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "rc-test")
	assert.Contains(t, err.Error(), "BSS billing row is absent")
	assert.Contains(t, err.Error(), "RefundInstance was not called")
	assert.GreaterOrEqual(t, atomic.LoadInt32(&queryCalls), int32(2))
	assert.Zero(t, atomic.LoadInt32(&refundCalls))
}

func TestUnitRdsCustomRefundMissingBillingRowConvergesWhenInstanceIsAbsent(t *testing.T) {
	var refundCalls int32
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "QueryAvailableInstances":
			writeRdsCustomTestJSON(t, w, map[string]interface{}{"Data": map[string]interface{}{"InstanceList": []interface{}{}}})
		case "DescribeRCInstanceAttribute":
			writeRdsHTTP400Error(t, w, "InvalidInstanceId.NotFound", "instance does not exist")
		case "RefundInstance":
			atomic.AddInt32(&refundCalls, 1)
			writeRdsCustomTestJSON(t, w, map[string]interface{}{})
		default:
			t.Errorf("unexpected action %s", r.Form.Get("Action"))
		}
	})
	d := newRdsCustomTestResourceData(t)
	err := refundRdsCustomPrePaidInstance(context.Background(), d, client, RdsServiceV2{client: client}, time.Now().Add(4*time.Second))
	require.NoError(t, err)
	assert.Zero(t, atomic.LoadInt32(&refundCalls))
}

func TestUnitRdsCustomScheduledInstanceTypeChangeDoesNotWaitForImmediateSpec(t *testing.T) {
	futureRebootTime := time.Now().UTC().Add(2 * time.Hour).Format("2006-01-02T15:04Z")
	d := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustom().Schema, map[string]interface{}{
		"instance_type":        "mysql.x4.large.9cm",
		"reboot_when_finished": false,
		"reboot_time":          futureRebootTime,
	})
	assert.True(t, rdsCustomScheduledInstanceTypeChange(d))
	assert.Equal(t, "mysql.x4.large.9cm", rdsCustomInstanceTypeStateValue(d, "mysql.x2.large.9cm"))

	immediate := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustom().Schema, map[string]interface{}{
		"instance_type":        "mysql.x4.large.9cm",
		"reboot_when_finished": true,
		"reboot_time":          futureRebootTime,
	})
	assert.False(t, rdsCustomScheduledInstanceTypeChange(immediate))
	assert.Equal(t, "mysql.x2.large.9cm", rdsCustomInstanceTypeStateValue(immediate, "mysql.x2.large.9cm"))

	elapsed := schema.TestResourceDataRaw(t, resourceAliCloudRdsCustom().Schema, map[string]interface{}{
		"instance_type":        "mysql.x4.large.9cm",
		"reboot_when_finished": false,
		"reboot_time":          time.Now().UTC().Add(-time.Hour).Format("2006-01-02T15:04Z"),
	})
	assert.False(t, rdsCustomScheduledInstanceTypeChange(elapsed))
	assert.Equal(t, "mysql.x2.large.9cm", rdsCustomInstanceTypeStateValue(elapsed, "mysql.x2.large.9cm"))
}
