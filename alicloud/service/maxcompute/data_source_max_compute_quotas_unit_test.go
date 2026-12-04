package maxcompute

import (
	"encoding/json"
	"strings"
	"testing"
)

// The ListQuotas items below are fixed API responses, so these tests pin the
// field mapping of the data source with concrete values that the cloud
// sample of the ACC test cannot guarantee (the pay-as-you-go quota is a
// per-region singleton whose sub quotas and creation time are owned by the
// account, not by the test).

// TestUnitMaxComputeQuotasQuotaFromAPI maps a fully populated ListQuotas
// item and asserts every exported attribute carries the value the API
// returned instead of a default.
func TestUnitMaxComputeQuotasQuotaFromAPI(t *testing.T) {
	item := map[string]interface{}{
		"nickName":   "os_PayAsYouGoQuota_p",
		"name":       "pay-as-you-go-quota",
		"id":         "q-123",
		"type":       "FUXI",
		"status":     "ON",
		"regionId":   "cn-shenzhen",
		"tenantId":   "tenant-abc",
		"cluster":    "cluster-a",
		"version":    "2.0",
		"createTime": float64(1732896000000),
		"billingPolicy": map[string]interface{}{
			"billingMethod": "payasyougo",
		},
		"subQuotaInfoList": []interface{}{
			map[string]interface{}{
				"nickName": "sub_online",
				"type":     "FUXI_ONLINE",
				"status":   "ON",
				"parameter": map[string]interface{}{
					"enablePriority":   true,
					"forceReservedMin": false,
					"maxCU":            float64(60),
					"minCU":            float64(10),
					"schedulerType":    "FIFO",
					"singleJobCULimit": float64(16),
				},
			},
		},
	}

	quota, err := quotaFromAPI(item)
	if err != nil {
		t.Fatalf("quotaFromAPI returned an error: %v", err)
	}

	if got := quota.NickName.ValueString(); got != "os_PayAsYouGoQuota_p" {
		t.Errorf("nick_name = %q, want %q", got, "os_PayAsYouGoQuota_p")
	}
	if got := quota.Name.ValueString(); got != "pay-as-you-go-quota" {
		t.Errorf("name = %q, want %q", got, "pay-as-you-go-quota")
	}
	if got := quota.Id.ValueString(); got != "q-123" {
		t.Errorf("id = %q, want %q", got, "q-123")
	}
	if got := quota.Type.ValueString(); got != "FUXI" {
		t.Errorf("type = %q, want %q", got, "FUXI")
	}
	if got := quota.Status.ValueString(); got != "ON" {
		t.Errorf("status = %q, want %q", got, "ON")
	}
	if got := quota.RegionId.ValueString(); got != "cn-shenzhen" {
		t.Errorf("region_id = %q, want %q", got, "cn-shenzhen")
	}
	if got := quota.TenantId.ValueString(); got != "tenant-abc" {
		t.Errorf("tenant_id = %q, want %q", got, "tenant-abc")
	}
	if got := quota.Cluster.ValueString(); got != "cluster-a" {
		t.Errorf("cluster = %q, want %q", got, "cluster-a")
	}
	if got := quota.Version.ValueString(); got != "2.0" {
		t.Errorf("version = %q, want %q", got, "2.0")
	}
	if got := quota.PaymentType.ValueString(); got != "PayAsYouGo" {
		t.Errorf("payment_type = %q, want %q", got, "PayAsYouGo")
	}
	if got := quota.CreateTime.ValueInt64(); got != 1732896000000 {
		t.Errorf("create_time = %d, want 1732896000000", got)
	}

	if len(quota.SubQuotaInfoList) != 1 {
		t.Fatalf("sub_quota_info_list has %d entries, want 1", len(quota.SubQuotaInfoList))
	}
	sub := quota.SubQuotaInfoList[0]
	if got := sub.NickName.ValueString(); got != "sub_online" {
		t.Errorf("sub quota nick_name = %q, want %q", got, "sub_online")
	}
	if got := sub.Type.ValueString(); got != "FUXI_ONLINE" {
		t.Errorf("sub quota type = %q, want %q", got, "FUXI_ONLINE")
	}
	if got := sub.Status.ValueString(); got != "ON" {
		t.Errorf("sub quota status = %q, want %q", got, "ON")
	}
	if got := sub.Parameter.EnablePriority.ValueBool(); !got {
		t.Errorf("parameter enable_priority = false, want true")
	}
	if got := sub.Parameter.ForceReservedMin.ValueBool(); got {
		t.Errorf("parameter force_reserved_min = true, want false")
	}
	if got := sub.Parameter.MaxCu.ValueInt64(); got != 60 {
		t.Errorf("parameter max_cu = %d, want 60", got)
	}
	if got := sub.Parameter.MinCu.ValueInt64(); got != 10 {
		t.Errorf("parameter min_cu = %d, want 10", got)
	}
	if got := sub.Parameter.SchedulerType.ValueString(); got != "FIFO" {
		t.Errorf("parameter scheduler_type = %q, want %q", got, "FIFO")
	}
	if got := sub.Parameter.SingleJobCuLimit.ValueInt64(); got != 16 {
		t.Errorf("parameter single_job_cu_limit = %d, want 16", got)
	}
}

// TestUnitMaxComputeQuotasBillingMethod checks the billingPolicy conversion
// for both billing methods and the empty payment_type when the field is
// absent.
func TestUnitMaxComputeQuotasBillingMethod(t *testing.T) {
	for _, tc := range []struct {
		method interface{}
		want   string
	}{
		{"payasyougo", "PayAsYouGo"},
		{"subscription", "Subscription"},
	} {
		quota, err := quotaFromAPI(map[string]interface{}{
			"billingPolicy": map[string]interface{}{"billingMethod": tc.method},
		})
		if err != nil {
			t.Fatalf("quotaFromAPI returned an error for %v: %v", tc.method, err)
		}
		if got := quota.PaymentType.ValueString(); got != tc.want {
			t.Errorf("payment_type = %q, want %q", got, tc.want)
		}
	}

	quota, err := quotaFromAPI(map[string]interface{}{})
	if err != nil {
		t.Fatalf("quotaFromAPI returned an error for an empty item: %v", err)
	}
	if got := quota.PaymentType.ValueString(); got != "" {
		t.Errorf("payment_type = %q, want an empty string when billingPolicy is absent", got)
	}
	if !quota.CreateTime.IsNull() {
		t.Errorf("create_time = %d, want null when the API omits createTime", quota.CreateTime.ValueInt64())
	}
}

// TestUnitMaxComputeQuotasSubQuotaOmittedKeysAreNull pins the documented
// null contract: keys the API omits are reported as null instead of zero
// values.
func TestUnitMaxComputeQuotasSubQuotaOmittedKeysAreNull(t *testing.T) {
	sub, err := subQuotaFromAPI(map[string]interface{}{
		"nickName": "sub_partial",
		"parameter": map[string]interface{}{
			"minCU":         json.Number("10"),
			"schedulerType": "FIFO",
		},
	})
	if err != nil {
		t.Fatalf("subQuotaFromAPI returned an error: %v", err)
	}
	if got := sub.Parameter.MinCu.ValueInt64(); got != 10 {
		t.Errorf("parameter min_cu = %d, want 10", got)
	}
	if got := sub.Parameter.SchedulerType.ValueString(); got != "FIFO" {
		t.Errorf("parameter scheduler_type = %q, want %q", got, "FIFO")
	}
	assertNull(t, "parameter max_cu", sub.Parameter.MaxCu.IsNull())
	assertNull(t, "parameter enable_priority", sub.Parameter.EnablePriority.IsNull())
	assertNull(t, "parameter force_reserved_min", sub.Parameter.ForceReservedMin.IsNull())
	assertNull(t, "parameter single_job_cu_limit", sub.Parameter.SingleJobCuLimit.IsNull())
	assertNull(t, "type", sub.Type.IsNull())
	assertNull(t, "status", sub.Status.IsNull())

	sub, err = subQuotaFromAPI(map[string]interface{}{"nickName": "sub_bare"})
	if err != nil {
		t.Fatalf("subQuotaFromAPI returned an error for a bare sub quota: %v", err)
	}
	if got := sub.NickName.ValueString(); got != "sub_bare" {
		t.Errorf("nick_name = %q, want %q", got, "sub_bare")
	}
	assertNull(t, "parameter scheduler_type", sub.Parameter.SchedulerType.IsNull())
	assertNull(t, "parameter max_cu", sub.Parameter.MaxCu.IsNull())
}

// TestUnitMaxComputeQuotasSubQuotaInvalidNumbers verifies a present but
// malformed parameter number fails the read and the error names the field,
// instead of being silently skipped as a null value.
func TestUnitMaxComputeQuotasSubQuotaInvalidNumbers(t *testing.T) {
	for _, tc := range []struct {
		name      string
		parameter map[string]interface{}
		field     string
	}{
		{"maxCU is a string", map[string]interface{}{"maxCU": "60"}, "maxCU"},
		{"maxCU is fractional", map[string]interface{}{"maxCU": 1.5}, "maxCU"},
		{"minCU is a bool", map[string]interface{}{"minCU": true}, "minCU"},
		{"singleJobCULimit is fractional", map[string]interface{}{"singleJobCULimit": 0.5}, "singleJobCULimit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := subQuotaFromAPI(map[string]interface{}{
				"nickName":  "sub_bad",
				"parameter": tc.parameter,
			})
			if err == nil {
				t.Fatalf("subQuotaFromAPI accepted %s, want an error", tc.name)
			}
			if !strings.Contains(err.Error(), tc.field) {
				t.Errorf("error %q does not name the field %q", err.Error(), tc.field)
			}
		})
	}
}

// TestUnitMaxComputeQuotasInvalidSubQuotaPosition verifies the error raised
// for a malformed sub quota carries its position, so a broken response can
// be located in the account.
func TestUnitMaxComputeQuotasInvalidSubQuotaPosition(t *testing.T) {
	_, err := quotaFromAPI(map[string]interface{}{
		"nickName": "quota_bad",
		"subQuotaInfoList": []interface{}{
			map[string]interface{}{"nickName": "sub_first", "parameter": map[string]interface{}{"minCU": float64(5)}},
			map[string]interface{}{"nickName": "sub_bad", "parameter": map[string]interface{}{"maxCU": "x"}},
		},
	})
	if err == nil {
		t.Fatalf("quotaFromAPI accepted a malformed sub quota, want an error")
	}
	for _, want := range []string{"sub_bad", "maxCU"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err.Error(), want)
		}
	}
}

// TestUnitMaxComputeQuotasInvalidCreateTime keeps the quota-level policy
// strict: a present but malformed createTime fails the read with the field
// name, the same contract the sub quota parameter numbers follow.
func TestUnitMaxComputeQuotasInvalidCreateTime(t *testing.T) {
	_, err := quotaFromAPI(map[string]interface{}{"createTime": "not-a-number"})
	if err == nil {
		t.Fatalf("quotaFromAPI accepted a malformed createTime, want an error")
	}
	if !strings.Contains(err.Error(), "createTime") {
		t.Errorf("error %q does not name the field %q", err.Error(), "createTime")
	}
}

// TestUnitMaxComputeQuotasDataSourceId pins the documented ID semantics: a
// fingerprint of the filters plus the sorted matched set, stable under input
// reordering and different whenever the matched set or the filters change.
func TestUnitMaxComputeQuotasDataSourceId(t *testing.T) {
	base := quotasDataSourceId("PayAsYouGo", "", []string{"c", "a", "b"})
	if reordered := quotasDataSourceId("PayAsYouGo", "", []string{"a", "b", "c"}); reordered != base {
		t.Errorf("id changed under input reordering: %q != %q", reordered, base)
	}
	for name, got := range map[string]string{
		"matched set":  quotasDataSourceId("PayAsYouGo", "", []string{"a", "b"}),
		"payment type": quotasDataSourceId("Subscription", "", []string{"a", "b", "c"}),
		"name regex":   quotasDataSourceId("PayAsYouGo", "^a$", []string{"a", "b", "c"}),
	} {
		if got == base {
			t.Errorf("id did not change when the %s changed", name)
		}
	}
}

func assertNull(t *testing.T, name string, isNull bool) {
	t.Helper()
	if !isNull {
		t.Errorf("%s is set, want null when the API omits the key", name)
	}
}
