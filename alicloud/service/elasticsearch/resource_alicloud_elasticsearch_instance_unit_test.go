package elasticsearch

import (
	"context"
	"strings"
	"testing"
	"time"

	sdkErrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// TestUnitElasticsearchBillingRequeryDeadlinePassedSkipsRequery pins the
// deadline clamp of the empty-billing-record re-query: entering the re-query
// with the delete deadline already passed must report budget exhaustion
// instead of restarting the full re-query budget, which would run past the
// destroy deadline. The exhausted window is not a query rejection, and the
// zero-value service proves no API call is made.
func TestUnitElasticsearchBillingRequeryDeadlinePassedSkipsRequery(t *testing.T) {
	d := schema.TestResourceDataRaw(t, ResourceInstance().Schema, map[string]interface{}{})
	d.SetId("es-cn-unit-test")

	_, err := elasticsearchRequerySubscriptionBilling(d, ElasticsearchServiceV2{}, time.Now().Add(-time.Second))
	if err == nil {
		t.Fatal("a passed deadline must exhaust the re-query window")
	}
	if err != errElasticsearchBillingRequeryExhausted {
		t.Fatalf("the passed deadline must report budget exhaustion, got %v", err)
	}
}

// TestUnitElasticsearchReleaseWaitRefreshTransientKeepsPolling pins the
// transient tolerance of the Subscription release wait: SDK
// retry.StateChangeConf terminates the whole wait on the first refresh error,
// so an unwrapped transient DescribeElasticsearchInstance failure fails the
// destroy instead of waiting out the release. The wrapper must convert a
// transient error (a 503 the inner Describe retry does not absorb) into a
// non-nil placeholder in the pseudo state, which keeps the waiter polling;
// the next refresh reports the instance gone and the wait finishes
// successfully.
func TestUnitElasticsearchReleaseWaitRefreshTransientKeepsPolling(t *testing.T) {
	calls := 0
	refresh := elasticsearchReleaseWaitRefreshFunc("es-cn-unit-test", func() (interface{}, string, error) {
		calls++
		if calls == 1 {
			return nil, "", sdkErrors.NewServerError(503, "temporary gateway error", "")
		}
		return "gone", "", nil
	})

	result, state, err := refresh()
	if err != nil {
		t.Fatalf("a transient Describe error must not surface from the release-wait refresh, got %v", err)
	}
	if result == nil {
		t.Fatal("a transient Describe error must return a non-nil placeholder so the waiter keeps polling")
	}
	if state != elasticsearchReleaseWaitStateDescribeUnavailable {
		t.Fatalf("a transient Describe error must report the pseudo state %q, got %q", elasticsearchReleaseWaitStateDescribeUnavailable, state)
	}

	stateConf := helper.BuildStateConf([]string{}, []string{""}, 5*time.Second, 0, refresh)
	waited, err := stateConf.WaitForStateContext(context.Background())
	if err != nil {
		t.Fatalf("the release wait must survive a transient Describe error and finish, got %v", err)
	}
	if waited != "gone" {
		t.Fatalf("the wait must return the gone-instance result, got %v", waited)
	}
	if calls != 2 {
		t.Fatalf("expected exactly one transient refresh and one gone refresh, got %d calls", calls)
	}
}

// TestUnitElasticsearchReleaseWaitRefreshDefinitiveErrorFails pins the other
// half of the release-wait wrapper: a definitive Describe rejection must pass
// through unchanged so the wait (and the destroy) fails immediately instead of
// spending the whole release budget polling a state that will never clear.
func TestUnitElasticsearchReleaseWaitRefreshDefinitiveErrorFails(t *testing.T) {
	calls := 0
	refresh := elasticsearchReleaseWaitRefreshFunc("es-cn-unit-test", func() (interface{}, string, error) {
		calls++
		return nil, "", sdkErrors.NewServerError(400, `{"Code":"Forbidden","Message":"access denied"}`, "")
	})

	if _, _, err := refresh(); err == nil {
		t.Fatal("a definitive Describe error must surface from the release-wait refresh")
	}

	stateConf := helper.BuildStateConf([]string{}, []string{""}, 5*time.Second, 0, refresh)
	if _, err := stateConf.WaitForStateContext(context.Background()); err == nil {
		t.Fatal("a definitive Describe error must fail the release wait immediately")
	} else if !strings.Contains(err.Error(), "Forbidden") {
		t.Fatalf("the wait error must carry the definitive rejection, got %q", err.Error())
	}
	if calls != 2 {
		t.Fatalf("expected the direct call and the wait to each see the error once, got %d calls", calls)
	}
}

// TestUnitElasticsearchPaymentTypeFromState pins the billing-method fallback
// the destroy uses when the instance cannot be described: payment_type wins
// when it holds a known value, otherwise instance_charge_type is translated,
// and an unknown or empty combination reports no billing method so the
// destroy refuses to guess rather than releasing by the wrong method.
func TestUnitElasticsearchPaymentTypeFromState(t *testing.T) {
	cases := []struct {
		name string
		raw  map[string]interface{}
		want string
	}{
		{"payment_type Subscription", map[string]interface{}{"payment_type": "Subscription"}, "Subscription"},
		{"payment_type PayAsYouGo", map[string]interface{}{"payment_type": "PayAsYouGo"}, "PayAsYouGo"},
		{"instance_charge_type PrePaid", map[string]interface{}{"instance_charge_type": "PrePaid"}, "Subscription"},
		{"instance_charge_type PostPaid", map[string]interface{}{"instance_charge_type": "PostPaid"}, "PayAsYouGo"},
		{"payment_type wins over instance_charge_type", map[string]interface{}{"payment_type": "PayAsYouGo", "instance_charge_type": "PrePaid"}, "PayAsYouGo"},
		{"unknown values report no billing method", map[string]interface{}{"payment_type": "Weekly", "instance_charge_type": "Spot"}, ""},
		{"empty state reports no billing method", map[string]interface{}{}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, ResourceInstance().Schema, tc.raw)
			if got := elasticsearchPaymentTypeFromState(d); got != tc.want {
				t.Fatalf("elasticsearchPaymentTypeFromState(%v) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}
