package lindorm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// This is the SDK's hcl2shim.UnknownVariableValue sentinel for legacy
// ResourceConfig fixtures: a raw config value that equals it plans as an
// unknown (computed) value, like a period that references another resource's
// output.
const unitLindormUnknownVariableValue = "74D93920-ED26-11E3-AC10-0800200C9A66"

// TestUnitLindormInstanceAutoRenewCustomizeDiff pins the plan-time acceptance
// domain of the renewal arguments: the legacy 1-12 month range keeps planning
// (including pay-as-you-go configurations where the renewal diff is
// suppressed), while enabling auto renewal on a subscription instance
// without a period is rejected before any mutating call runs.
func TestUnitLindormInstanceAutoRenewCustomizeDiff(t *testing.T) {
	resource := ResourceLindormInstance()

	// Enabling auto renewal on a subscription instance without a period is
	// rejected at plan time.
	_, err := resource.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(map[string]interface{}{
		"vswitch_id":    "vsw-test",
		"disk_category": "cloud_efficiency",
		"payment_type":  "Subscription",
		"auto_renew":    "true",
	}), nil)
	if err == nil || !strings.Contains(err.Error(), "required field is not set") {
		t.Fatalf("auto_renew without a period must be rejected, got %v", err)
	}

	// The check is case-insensitive like the update path.
	_, err = resource.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(map[string]interface{}{
		"vswitch_id":    "vsw-test",
		"disk_category": "cloud_efficiency",
		"payment_type":  "Subscription",
		"auto_renew":    "True",
	}), nil)
	if err == nil || !strings.Contains(err.Error(), "required field is not set") {
		t.Fatalf("a case-variant auto_renew without a period must be rejected, got %v", err)
	}

	// A legacy period value outside the BSS set keeps planning (Q-L-01): the
	// domain is only enforced when the renewal actually takes effect.
	_, err = resource.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(map[string]interface{}{
		"vswitch_id":        "vsw-test",
		"disk_category":     "cloud_efficiency",
		"payment_type":      "Subscription",
		"auto_renew":        "true",
		"auto_renew_period": "4",
	}), nil)
	if err != nil {
		t.Fatalf("a legacy auto_renew_period value must stay accepted at plan time: %v", err)
	}

	// The renewal diff is suppressed for pay-as-you-go instances, so the
	// legacy period value plans there too.
	_, err = resource.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(map[string]interface{}{
		"vswitch_id":        "vsw-test",
		"disk_category":     "cloud_efficiency",
		"payment_type":      "PayAsYouGo",
		"auto_renew":        "true",
		"auto_renew_period": "4",
	}), nil)
	if err != nil {
		t.Fatalf("a pay-as-you-go renewal configuration must stay accepted at plan time: %v", err)
	}

	// A renewal switch turned off with a stale period keeps planning.
	_, err = resource.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(map[string]interface{}{
		"vswitch_id":        "vsw-test",
		"disk_category":     "cloud_efficiency",
		"payment_type":      "Subscription",
		"auto_renew":        "false",
		"auto_renew_period": "4",
	}), nil)
	if err != nil {
		t.Fatalf("auto_renew=false with a stale period must stay accepted at plan time: %v", err)
	}
}

// TestUnitLindormInstanceAutoRenewCustomizeDiffUnknownPeriod pins the unknown
// handling of the plan-time guard: a dynamic period that references another
// resource's output is unknown at plan time (diff.Get then reads the zero
// value), so the empty-period rejection must wait until the value is known
// instead of rejecting a valid configuration.
func TestUnitLindormInstanceAutoRenewCustomizeDiffUnknownPeriod(t *testing.T) {
	resource := ResourceLindormInstance()

	diff, err := resource.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(map[string]interface{}{
		"vswitch_id":        "vsw-test",
		"disk_category":     "cloud_efficiency",
		"payment_type":      "Subscription",
		"auto_renew":        "true",
		"auto_renew_period": unitLindormUnknownVariableValue,
	}), nil)
	if err != nil {
		t.Fatalf("an unknown auto_renew_period must plan without error: %v", err)
	}
	// The fixture must really produce an unknown value, otherwise the
	// assertion above would pass vacuously.
	attrDiff := diff.Attributes["auto_renew_period"]
	if attrDiff == nil || !attrDiff.NewComputed {
		t.Fatalf("the fixture must mark auto_renew_period unknown, got %#v", attrDiff)
	}

	// A known empty period is still rejected (the case pinned by
	// TestUnitLindormInstanceAutoRenewCustomizeDiff above).
}

// TestUnitValidateLindormRenewalUpdate pins the pre-write renewal validation
// domain of the update path: an ambiguous auto_renew value or a legacy
// non-BSS period fails the apply, while the skip semantics stay unchanged (an
// unset auto_renew, a renewal switch turned off with a stale period, a new
// resource and pay-as-you-go instances are not gated here).
func TestUnitValidateLindormRenewalUpdate(t *testing.T) {
	resource := ResourceLindormInstance()

	cases := []struct {
		name    string
		attrs   map[string]interface{}
		wantErr string
	}{
		{
			name: "ambiguous auto renew",
			attrs: map[string]interface{}{
				"payment_type": "Subscription", "auto_renew": "yes", "auto_renew_period": "2",
			},
			wantErr: `only "true" or "false" take effect`,
		},
		{
			name: "legacy period on enabled renewal",
			attrs: map[string]interface{}{
				"payment_type": "Subscription", "auto_renew": "true", "auto_renew_period": "4",
			},
			wantErr: "only 1, 2, 3, 6 or 12 months",
		},
		{
			name: "valid renewal",
			attrs: map[string]interface{}{
				"payment_type": "Subscription", "auto_renew": "true", "auto_renew_period": "2",
			},
		},
		{
			name: "unset auto renew is skipped",
			attrs: map[string]interface{}{
				"payment_type": "Subscription", "auto_renew": "", "auto_renew_period": "4",
			},
		},
		{
			name: "disabled renewal keeps a stale period",
			attrs: map[string]interface{}{
				"payment_type": "Subscription", "auto_renew": "false", "auto_renew_period": "4",
			},
		},
		{
			name: "pay as you go is skipped",
			attrs: map[string]interface{}{
				"payment_type": "PayAsYouGo", "auto_renew": "true", "auto_renew_period": "4",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// A nil state makes every attribute a change, so HasChange is
			// true for the renewal fields.
			d := schema.TestResourceDataRaw(t, resource.Schema, tc.attrs)
			err := validateLindormRenewalUpdate(d)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}

	// A new resource never runs the update guard.
	d := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
		"payment_type": "Subscription", "auto_renew": "yes", "auto_renew_period": "4",
	})
	d.MarkNewResource()
	if err := validateLindormRenewalUpdate(d); err != nil {
		t.Fatalf("a new resource must not be gated by the update validation: %v", err)
	}

	// Without a renewal change the guard stays silent: the values read back
	// from state with a nil diff leave HasChange false, so a legacy config
	// that would fail if it were changed now keeps planning.
	raw := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
		"payment_type": "Subscription", "auto_renew": "true", "auto_renew_period": "4",
	})
	d, err := schema.InternalMap(resource.Schema).Data(raw.State(), nil)
	if err != nil {
		t.Fatalf("build resource data from state: %v", err)
	}
	if err := validateLindormRenewalUpdate(d); err != nil {
		t.Fatalf("an unchanged renewal configuration must not be gated: %v", err)
	}
}

// lindormUnitClient stands up a credential-free AliyunClient whose hitsdb
// transport is pointed at an in-process httptest server (the RDS unit-test
// pattern). RpcPost is a one-line tail call into rpcRequest and gets inlined
// by the toolchain, so gomonkey patches on it are bypassed: the requests are
// captured at the transport instead.
func lindormUnitClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse unit-test request: %v", err)
		}
		handler(w, r)
	}))
	t.Cleanup(server.Close)

	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("unit-access-key").
		SetAccessKeySecret("unit-secret-key"))
	if err != nil {
		t.Fatalf("create unit credential: %s", err)
	}
	endpoints := &sync.Map{}
	endpoints.Store("hitsdb", endpoint)
	conf := config.Config{
		RegionId:             "cn-hangzhou",
		AccessKey:            "unit-access-key",
		SecretKey:            "unit-secret-key",
		AccountType:          "Domestic",
		Protocol:             "http",
		Endpoints:            endpoints,
		SkipRegionValidation: true,
		Credential:           credential,
	}
	client, err := client.NewClient(&conf)
	if err != nil {
		t.Fatalf("create unit client: %s", err)
	}
	return client
}

// TestUnitLindormRenewalUpdateValidatesBeforeWrites pins the ordering of the
// fix: a subscription update whose renewal intent is invalid fails before the
// first write, so no tag write or paid spec upgrade can land behind the
// failed apply. Any RPC reaching the mock server fails the test.
func TestUnitLindormRenewalUpdateValidatesBeforeWrites(t *testing.T) {
	resource := ResourceLindormInstance()

	var requests int32
	client := lindormUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		t.Errorf("update must fail validation before any RPC, got %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusBadRequest)
	})

	// tags and instance_name changes ride along so a late validation would
	// already have issued writes: the tag write targets the hitsdb product.
	d := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
		"payment_type":      "Subscription",
		"auto_renew":        "yes",
		"auto_renew_period": "2",
		"tags":              map[string]interface{}{"env": "unit"},
		"instance_name":     "unit-lindorm",
	})
	d.SetId("ld-tf-unit")

	err := resource.Update(d, client)
	if err == nil || !strings.Contains(err.Error(), `only "true" or "false" take effect`) {
		t.Fatalf("an ambiguous auto_renew must fail the update, got %v", err)
	}
	if count := atomic.LoadInt32(&requests); count != 0 {
		t.Fatalf("update sent %d RPCs before failing validation, want 0", count)
	}
}

// TestUnitLindormInstanceCreateValidatesRenewalBeforeRpc pins the create-side
// guard: a subscription period that is unknown at plan time resolves at
// apply, so create must validate the resolved renewal intent before the
// CreateLindormInstance RPC instead of failing only the tail update, after a
// paid instance is already behind the failed apply. Any RPC reaching the mock
// server fails the test.
func TestUnitLindormInstanceCreateValidatesRenewalBeforeRpc(t *testing.T) {
	resource := ResourceLindormInstance()

	var requests int32
	client := lindormUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		t.Errorf("create must fail validation before any RPC, got %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusBadRequest)
	})

	// TestResourceDataRaw builds the data through schemaMap.Diff without the
	// resource-level CustomizeDiff, so the missing period reaches create
	// exactly like a plan-time-unknown value would after it resolves empty.
	d := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
		"payment_type": "Subscription",
		"auto_renew":   "true",
	})

	err := resource.Create(d, client)
	if err == nil || !strings.Contains(err.Error(), "auto_renew_period is required when auto_renew is true") {
		t.Fatalf("create without a resolved period must fail validation, got %v", err)
	}
	if count := atomic.LoadInt32(&requests); count != 0 {
		t.Fatalf("create sent %d RPCs before failing validation, want 0", count)
	}
}

// TestUnitLindormInstanceUpdateSendsZeroFilestoreNum pins the zero handling of
// the file node upgrade: zero is inside the accepted validation domain, so an
// update that changes file_engine_node_count to zero must still send
// FilestoreNum instead of issuing upgrade-file-core-num without it.
func TestUnitLindormInstanceUpdateSendsZeroFilestoreNum(t *testing.T) {
	resource := ResourceLindormInstance()

	var captured url.Values
	var mu sync.Mutex
	client := lindormUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Form.Get("Action") == "UpgradeLindormInstance" {
			mu.Lock()
			captured = r.Form
			mu.Unlock()
		}
		// A generic failure ends the apply at the upgrade call, so the test
		// observes the issued request without standing up the full
		// post-upgrade state wait and Read responses. The body must be a
		// JSON object: the RPC client asserts the response decodes to a map
		// and panics on an empty body.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"Code":    "InternalError",
			"Message": "unit-test forced upgrade failure",
		}); err != nil {
			t.Errorf("encode unit-test error response: %v", err)
		}
	})

	// A state carrying two file engine nodes plus a diff down to zero drives
	// the upgrade-file-core-num path with an explicit zero.
	raw := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
		"payment_type":           "PayAsYouGo",
		"file_engine_node_count": 2,
		"instance_storage":       500,
	})
	raw.SetId("ld-tf-unit")
	diff := &terraform.InstanceDiff{
		Attributes: map[string]*terraform.ResourceAttrDiff{
			"file_engine_node_count": {Old: "2", New: "0"},
		},
	}
	d, err := schema.InternalMap(resource.Schema).Data(raw.State(), diff)
	if err != nil {
		t.Fatalf("build resource data with the downgrade diff: %v", err)
	}

	if err := resource.Update(d, client); err == nil {
		t.Fatal("the failing upgrade mock must fail the update")
	}
	mu.Lock()
	defer mu.Unlock()
	if captured == nil {
		t.Fatal("the update must issue upgrade-file-core-num for a file node change")
	}
	if got := captured.Get("UpgradeType"); got != "upgrade-file-core-num" {
		t.Fatalf("a file node change must issue upgrade-file-core-num, got %q", got)
	}
	if got := captured.Get("FilestoreNum"); got != "0" {
		t.Fatalf("an explicit zero file_engine_node_count must be sent as FilestoreNum, got %q", got)
	}
}

// TestUnitLindormRenewalStatus pins the renewal intent classification
// (Q-L-02): only an explicit "true"/"false" carries a renewal intent, and an
// ambiguous value is rejected instead of being silently treated as manual
// renewal.
func TestUnitLindormRenewalStatus(t *testing.T) {
	for _, value := range []string{"true", "True", "TRUE"} {
		status, err := lindormRenewalStatus(value)
		if err != nil || status != "AutoRenewal" {
			t.Fatalf("%q must enable automatic renewal, got %q, %v", value, status, err)
		}
	}
	for _, value := range []string{"false", "False", "FALSE"} {
		status, err := lindormRenewalStatus(value)
		if err != nil || status != "ManualRenewal" {
			t.Fatalf("%q must disable automatic renewal, got %q, %v", value, status, err)
		}
	}
	for _, value := range []string{"yes", "0", "on"} {
		status, err := lindormRenewalStatus(value)
		if err == nil || status != "" {
			t.Fatalf("%q must be rejected as an ambiguous renewal intent, got %q, %v", value, status, err)
		}
	}
}

// TestUnitValidateLindormRenewalPeriod pins the month-count domain that is
// enforced when a renewal change is actually applied: the legacy 1-12 range
// stays plannable, but only the BSS set takes effect.
func TestUnitValidateLindormRenewalPeriod(t *testing.T) {
	for _, period := range []string{"1", "2", "3", "6", "12"} {
		if err := validateLindormRenewalPeriod(period); err != nil {
			t.Fatalf("period %s must be accepted by the renewal path: %v", period, err)
		}
	}
	for _, period := range []string{"4", "5", "0", "13", ""} {
		if err := validateLindormRenewalPeriod(period); err == nil {
			t.Fatalf("period %q must be rejected by the renewal path", period)
		}
	}
}
