package vpc

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// newPrefixListEntryUnitTestClient builds a client whose VPC endpoint is the given local
// stub, so GetVpcPrefixListEntries is exercised without real credentials or network
// access. It mirrors alicloud/client's rpc_context_test client: AccountType "test" skips
// the account probe, the empty SignVersion map keeps the V1 signing path that the
// existing transport tests pin, and the endpoint cache key is the lower-case snake form
// of the product code ("Vpc" -> "vpc"). connectivity.AliyunClient is a type alias of
// client.AliyunClient, so the result feeds prefixListEntryService directly.
func newPrefixListEntryUnitTestClient(t *testing.T, handler http.Handler) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	// The loopback server must bypass any configured proxy.
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")

	endpoints := new(sync.Map)
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").
		SetAccessKeyId("test-access-key-id").
		SetAccessKeySecret("test-access-key-secret"))
	if err != nil {
		t.Fatalf("build credential failed: %v", err)
	}
	cfg := config.Config{
		AccessKey:            "test-access-key-id",
		SecretKey:            "test-access-key-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		SkipRegionValidation: true,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
	}
	c, err := client.NewClient(&cfg)
	if err != nil {
		t.Fatalf("build client failed: %v", err)
	}
	// The context-aware RPC path resolves the host through the endpoint cache.
	endpoints.Store("vpc", strings.TrimPrefix(server.URL, "http://"))
	return c
}

// TestUnitVpcPrefixListEntryListEntriesPagination pins the GetVpcPrefixListEntries walk
// that every read of this resource depends on. The test account's 50-entry per-list quota
// caps an ACC scenario at 41 entries, so multi-page traversal at the real page size is
// proven here instead: the stub serves an entry set that spans more than one page at
// whatever prefixListEntryMaxResults is, the walk must return every entry exactly once
// in page order, must continue on the response NextToken (an opaque string to the
// service — the stub uses it as an offset), must stop at the first empty NextToken, and
// must send the configured page size on every request. The request count is asserted so
// a walk that re-reads a page or over-fetches beyond the final page fails visibly.
func TestUnitVpcPrefixListEntryListEntriesPagination(t *testing.T) {
	// 2*page + 7 entries: two full pages and a partial third one, whatever the page size
	// is. The third octet stays below 256 because the API contract caps the page at 100.
	total := 2*prefixListEntryMaxResults + 7
	cidrOf := func(i int) string { return fmt.Sprintf("10.0.%d.0/24", i) }

	var requests int
	var seenMaxResults []string
	var seenTokens []string
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("request %d: parsing the form body: %v", requests+1, err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		requests++
		seenMaxResults = append(seenMaxResults, r.Form.Get("MaxResults"))
		seenTokens = append(seenTokens, r.Form.Get("NextToken"))

		offset := 0
		if token := r.Form.Get("NextToken"); token != "" {
			var err error
			offset, err = strconv.Atoi(token)
			if err != nil || offset < 0 || offset > total {
				t.Errorf("request %d: unexpected NextToken %q", requests, token)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
		}
		end := offset + prefixListEntryMaxResults
		if end > total {
			end = total
		}
		page := make([]map[string]interface{}, 0, end-offset)
		for i := offset; i < end; i++ {
			page = append(page, map[string]interface{}{
				"Cidr":        cidrOf(i),
				"Description": fmt.Sprintf("entry %d", i),
			})
		}
		next := ""
		if end < total {
			next = strconv.Itoa(end)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"PrefixListEntry": page,
			"NextToken":       next,
			"RequestId":       "stub-request-id",
		})
	})

	s := &prefixListEntryService{client: newPrefixListEntryUnitTestClient(t, handler)}

	entries, err := s.ListPrefixListEntries(context.Background(), "pl-unittest")
	if err != nil {
		t.Fatalf("ListPrefixListEntries: %v", err)
	}
	if len(entries) != total {
		t.Fatalf("got %d entries, want %d (entries were lost or duplicated across pages)", len(entries), total)
	}
	for i, entry := range entries {
		if got := fmt.Sprint(entry["Cidr"]); got != cidrOf(i) {
			t.Fatalf("entry %d: Cidr = %q, want %q (page order was not preserved across the walk)", i, got, cidrOf(i))
		}
	}
	if requests != 3 {
		t.Fatalf("got %d requests, want 3 (two full pages of %d and one tail of %d)", requests, prefixListEntryMaxResults, total-2*prefixListEntryMaxResults)
	}
	wantMax := strconv.Itoa(prefixListEntryMaxResults)
	for i, got := range seenMaxResults {
		if got != wantMax {
			t.Fatalf("request %d: MaxResults = %q, want %q", i+1, got, wantMax)
		}
	}
	wantTokens := []string{"", strconv.Itoa(prefixListEntryMaxResults), strconv.Itoa(2 * prefixListEntryMaxResults)}
	for i, got := range seenTokens {
		if got != wantTokens[i] {
			t.Fatalf("request %d: NextToken = %q, want %q (continuation or termination drifted)", i+1, got, wantTokens[i])
		}
	}
}

// TestUnitVpcPrefixListEntryListEntriesEmptySet pins the empty-entry shapes a deleted or
// emptied prefix list answers with: the field present as a JSON null and the field absent
// altogether. Both must read as zero entries in a single request, ending the walk instead
// of erroring (the deleted-parent case relies on this) or looping on a missing NextToken.
func TestUnitVpcPrefixListEntryListEntriesEmptySet(t *testing.T) {
	for name, body := range map[string]string{
		"json null":    `{"PrefixListEntry": null, "RequestId": "stub-request-id"}`,
		"absent field": `{"RequestId": "stub-request-id"}`,
	} {
		t.Run(name, func(t *testing.T) {
			requests := 0
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(body))
			})
			s := &prefixListEntryService{client: newPrefixListEntryUnitTestClient(t, handler)}

			entries, err := s.ListPrefixListEntries(context.Background(), "pl-unittest")
			if err != nil {
				t.Fatalf("ListPrefixListEntries: %v", err)
			}
			if len(entries) != 0 {
				t.Fatalf("got %d entries, want 0", len(entries))
			}
			if requests != 1 {
				t.Fatalf("got %d requests, want 1 (an empty page must end the walk, not loop)", requests)
			}
		})
	}
}

// prefixListEntryStubModifyError wraps a stub SDK error the way ModifyPrefixListEntries
// wraps the client's error, so the classifier is exercised on the exact error shape
// (ComplexError over the SDK error) the resource receives. Data must be non-nil and
// carry no business code: the real client fills it on every answer it turns into an
// SDKError (the whole response body, redacted), errs.IsExpectedErrors reads it
// unguarded, and a nil Data would panic the matcher instead of exercising the
// classifier — while a Data containing a code would flip the Contains match.
func prefixListEntryStubModifyError(code string) error {
	return errs.WrapErrorf(&tea.SDKError{
		Code:    tea.String(code),
		Message: tea.String("stub: request rejected"),
		Data:    tea.String("{}"),
	}, errs.DefaultErrorMsg, "pl-unittest", "ModifyVpcPrefixList", errs.AlibabaCloudSdkGoERROR)
}

// TestUnitVpcPrefixListEntryModifyRejectedClassification pins the accepted-or-unknown
// verdict Create asks of a failed Modify. Every code in
// prefixListEntryModifyRejectedCodes means the service evaluated the request and
// created nothing, so the resource must be left with an empty state; every retry-family
// code, a deadline (the shape a retry budget leaves behind), a cancellation, an empty
// SDK code (a body without a business code must not adopt any expected code as a
// prefix), the truncated "OperationFailed" spelling that the matcher's prefix direction
// can match against both lists (it names no verdict, so the retry family keeps it), and
// any unrelated error keep the recovery path of persisting the ID.
func TestUnitVpcPrefixListEntryModifyRejectedClassification(t *testing.T) {
	rejected := map[string]bool{}
	for _, code := range prefixListEntryModifyRejectedCodes {
		rejected[code] = true
	}
	retried := map[string]bool{}
	for _, code := range prefixListEntryModifyRetryCodes {
		retried[code] = true
	}
	// The two lists must partition the documented codes: no code appears in both.
	for code := range rejected {
		if retried[code] {
			t.Fatalf("code %q is in both the rejected and the retry list", code)
		}
	}

	for _, code := range prefixListEntryModifyRejectedCodes {
		if !isPrefixListEntryModifyRejected(prefixListEntryStubModifyError(code)) {
			t.Fatalf("code %q: a deterministic business rejection was not classified as rejected", code)
		}
	}
	for _, code := range prefixListEntryModifyRetryCodes {
		if isPrefixListEntryModifyRejected(prefixListEntryStubModifyError(code)) {
			t.Fatalf("code %q: a transient retry-family code was classified as a deterministic rejection", code)
		}
	}

	for name, err := range map[string]error{
		"deadline exceeded":        context.DeadlineExceeded,
		"cancelled":                context.Canceled,
		"no business code":         prefixListEntryStubModifyError(""),
		"truncated operation code": prefixListEntryStubModifyError("OperationFailed"),
		"unrelated error":          fmt.Errorf("stub: something else entirely"),
	} {
		if isPrefixListEntryModifyRejected(err) {
			t.Fatalf("%s: an unknown-outcome failure was classified as a deterministic rejection", name)
		}
	}
	if isPrefixListEntryModifyRejected(nil) {
		t.Fatalf("nil error was classified as a deterministic rejection")
	}
}

// TestUnitVpcPrefixListEntryModifyRejectedThroughClient drives the classification
// through the real client and the real ModifyPrefixListEntries wrapper, on the two
// responses whose verdict differs. A 4xx answer with a rejection code must arrive as
// one request (the code is outside the retry whitelist) and classify as rejected; a
// 2xx answer whose body cannot be decoded — the lost-response case, a request the
// service may well have applied — must also arrive as one request and stay on the
// recovery path, because no code was observed at all.
func TestUnitVpcPrefixListEntryModifyRejectedThroughClient(t *testing.T) {
	request := map[string]interface{}{
		"PrefixListId":              "pl-unittest",
		"AddPrefixListEntry.1.Cidr": "10.9.0.0/24",
	}

	t.Run("quota rejection", func(t *testing.T) {
		requests := 0
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests++
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"Code":      "OperationFailed.CidrCountExceedMaxCount",
				"Message":   "The prefix list can contain at most 6 entries.",
				"RequestId": "stub-request-id",
			})
		})
		s := &prefixListEntryService{client: newPrefixListEntryUnitTestClient(t, handler)}

		_, err := s.ModifyPrefixListEntries(context.Background(), request, 15*time.Second)
		if err == nil {
			t.Fatalf("ModifyPrefixListEntries: expected the stubbed rejection, got success")
		}
		if !isPrefixListEntryModifyRejected(err) {
			t.Fatalf("a 4xx answer with a rejection code classified as unknown outcome: %v", err)
		}
		if requests != 1 {
			t.Fatalf("got %d requests, want 1 (a rejection code must not be retried)", requests)
		}
	})

	t.Run("lost response", func(t *testing.T) {
		requests := 0
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests++
			// A 200 whose body is empty: the request reached the service, but no
			// answer can be decoded, so whether the entry was created is unknown.
			w.WriteHeader(http.StatusOK)
		})
		s := &prefixListEntryService{client: newPrefixListEntryUnitTestClient(t, handler)}

		_, err := s.ModifyPrefixListEntries(context.Background(), request, 15*time.Second)
		if err == nil {
			t.Fatalf("ModifyPrefixListEntries: expected the undecodable response to fail, got success")
		}
		if isPrefixListEntryModifyRejected(err) {
			t.Fatalf("a lost response classified as a deterministic rejection: %v", err)
		}
		if requests != 1 {
			t.Fatalf("got %d requests, want 1 (an undecodable response must not be retried)", requests)
		}
	})
}

// prefixListEntryPlanModifierSchema loads the real resource schema and its object
// type for the plan-modifier unit tests, so the tfsdk request objects carry the
// exact shape the framework passes at plan time.
func prefixListEntryPlanModifierSchema(t *testing.T) (*resource.SchemaResponse, tftypes.Object) {
	t.Helper()
	schemaResp := &resource.SchemaResponse{}
	NewPrefixListEntryResource().Schema(context.Background(), resource.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("resource schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema type is %T, want tftypes.Object", schemaResp.Schema.Type())
	}
	return schemaResp, objectType
}

// prefixListEntryPlanObject builds a plan or state object around the cidr value;
// the other attributes only need a shape the framework accepts, because the
// modifier under test reads the object only for its null-ness.
func prefixListEntryPlanObject(objectType tftypes.Object, cidr tftypes.Value) tftypes.Value {
	return tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id":             tftypes.NewValue(tftypes.String, nil),
		"prefix_list_id": tftypes.NewValue(tftypes.String, "pl-unittest"),
		"cidr":           cidr,
		"description":    tftypes.NewValue(tftypes.String, nil),
		"region_id":      tftypes.NewValue(tftypes.String, nil),
		"status":         tftypes.NewValue(tftypes.String, nil),
		"timeouts":       tftypes.NewValue(objectType.AttributeTypes["timeouts"], nil),
	})
}

// TestUnitVpcPrefixListEntryCidrRequiresReplace pins every plan decision of
// prefixListEntryCidrRequiresReplace on the real resource schema. The unknown
// case is the contract added for the review finding on the MR: an update whose
// planned cidr is not yet known must plan the replacement — the decision the
// built-in stringplanmodifier.RequiresReplace makes for the same shape
// (CLI-verified side by side before the fix: the built-in marked a replacement,
// the custom modifier left an in-place update). A pass-through plan saves an
// in-place update that apply widens to a replacement once the value resolves to
// a different network, which Terraform rejects as an inconsistent final plan.
// The plan value itself stays unknown; only the action is decided. The other
// guards keep the built-in order: create, destroy and equal values decide
// nothing, a null or not-yet-concrete end of the pair passes through, an
// equivalent spelling keeps the prior value, and only a different network
// replaces.
func TestUnitVpcPrefixListEntryCidrRequiresReplace(t *testing.T) {
	schemaResp, objectType := prefixListEntryPlanModifierSchema(t)
	known := func(cidr string) tftypes.Value { return tftypes.NewValue(tftypes.String, cidr) }
	nullObject := tftypes.NewValue(objectType, nil)
	unknownString := tftypes.NewValue(tftypes.String, tftypes.UnknownValue)

	tests := []struct {
		name        string
		state       tftypes.Value
		plan        tftypes.Value
		stateValue  types.String
		planValue   types.String
		wantReplace bool
		wantPlanSet bool
		wantPlan    types.String
	}{
		{
			name:        "create has no prior spelling to keep",
			state:       nullObject,
			plan:        prefixListEntryPlanObject(objectType, known("10.0.1.0/24")),
			stateValue:  types.StringNull(),
			planValue:   types.StringValue("10.0.1.0/24"),
			wantReplace: false,
		},
		{
			name:        "destroy has no planned entry",
			state:       prefixListEntryPlanObject(objectType, known("10.0.1.0/24")),
			plan:        nullObject,
			stateValue:  types.StringValue("10.0.1.0/24"),
			planValue:   types.StringNull(),
			wantReplace: false,
		},
		{
			name:        "equal known values decide nothing",
			state:       prefixListEntryPlanObject(objectType, known("10.0.1.0/24")),
			plan:        prefixListEntryPlanObject(objectType, known("10.0.1.0/24")),
			stateValue:  types.StringValue("10.0.1.0/24"),
			planValue:   types.StringValue("10.0.1.0/24"),
			wantReplace: false,
		},
		{
			name:        "both unknown are equal and decide nothing",
			state:       prefixListEntryPlanObject(objectType, unknownString),
			plan:        prefixListEntryPlanObject(objectType, unknownString),
			stateValue:  types.StringUnknown(),
			planValue:   types.StringUnknown(),
			wantReplace: false,
		},
		{
			name: "an unknown plan cidr on an update plans the replacement",
			// The contract under test: the action is decided while the value
			// stays unknown, so the saved plan and the apply-time final plan
			// agree even when the value resolves to a different network.
			state:       prefixListEntryPlanObject(objectType, known("10.0.1.0/24")),
			plan:        prefixListEntryPlanObject(objectType, unknownString),
			stateValue:  types.StringValue("10.0.1.0/24"),
			planValue:   types.StringUnknown(),
			wantReplace: true,
		},
		{
			name:        "a null plan cidr passes through",
			state:       prefixListEntryPlanObject(objectType, known("10.0.1.0/24")),
			plan:        prefixListEntryPlanObject(objectType, tftypes.NewValue(tftypes.String, nil)),
			stateValue:  types.StringValue("10.0.1.0/24"),
			planValue:   types.StringNull(),
			wantReplace: false,
		},
		{
			name:        "a not-yet-concrete state passes through",
			state:       prefixListEntryPlanObject(objectType, unknownString),
			plan:        prefixListEntryPlanObject(objectType, known("10.0.2.0/24")),
			stateValue:  types.StringUnknown(),
			planValue:   types.StringValue("10.0.2.0/24"),
			wantReplace: false,
		},
		{
			name:        "a null state value passes through",
			state:       prefixListEntryPlanObject(objectType, tftypes.NewValue(tftypes.String, nil)),
			plan:        prefixListEntryPlanObject(objectType, known("10.0.2.0/24")),
			stateValue:  types.StringNull(),
			planValue:   types.StringValue("10.0.2.0/24"),
			wantReplace: false,
		},
		{
			name:        "a different network requires the replacement",
			state:       prefixListEntryPlanObject(objectType, known("10.0.1.0/24")),
			plan:        prefixListEntryPlanObject(objectType, known("10.0.2.0/24")),
			stateValue:  types.StringValue("10.0.1.0/24"),
			planValue:   types.StringValue("10.0.2.0/24"),
			wantReplace: true,
		},
		{
			name:        "an equivalent spelling keeps the prior value in place",
			state:       prefixListEntryPlanObject(objectType, known("2408:4004:0000::/48")),
			plan:        prefixListEntryPlanObject(objectType, known("2408:4004::/48")),
			stateValue:  types.StringValue("2408:4004:0000::/48"),
			planValue:   types.StringValue("2408:4004::/48"),
			wantReplace: false,
			wantPlanSet: true,
			wantPlan:    types.StringValue("2408:4004:0000::/48"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The framework seeds the response with the request's plan value
			// before running the modifiers; the test does the same so a modifier
			// that leaves the value alone is distinguishable from one that
			// rewrites it.
			resp := planmodifier.StringResponse{PlanValue: tt.planValue}
			prefixListEntryCidrRequiresReplace{}.PlanModifyString(context.Background(), planmodifier.StringRequest{
				State:      tfsdk.State{Schema: schemaResp.Schema, Raw: tt.state},
				Plan:       tfsdk.Plan{Schema: schemaResp.Schema, Raw: tt.plan},
				StateValue: tt.stateValue,
				PlanValue:  tt.planValue,
			}, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("PlanModifyString diagnostics: %v", resp.Diagnostics)
			}
			if resp.RequiresReplace != tt.wantReplace {
				t.Fatalf("RequiresReplace = %v, want %v", resp.RequiresReplace, tt.wantReplace)
			}
			if tt.wantPlanSet {
				if !resp.PlanValue.Equal(tt.wantPlan) {
					t.Fatalf("PlanValue = %s, want the prior state value %s", resp.PlanValue, tt.wantPlan)
				}
			} else if !resp.PlanValue.Equal(tt.planValue) {
				t.Fatalf("PlanValue = %s, want the request's plan value %s unchanged", resp.PlanValue, tt.planValue)
			}
		})
	}
}

// TestUnitVpcPrefixListEntryCidrRequiresReplaceBuiltInParity drives the built-in
// stringplanmodifier.RequiresReplace with the same request shapes, pinning the
// parity the fix restored: on an update whose planned value is unknown with a
// known state, both modifiers plan the replacement. The known-value cases
// document where the custom modifier intentionally diverges from the built-in:
// the built-in compares strings, so it replaces on any change, including the
// equivalent-spelling change that prefixListEntryCidrEqual keeps in place — the
// reason this custom modifier exists.
func TestUnitVpcPrefixListEntryCidrRequiresReplaceBuiltInParity(t *testing.T) {
	schemaResp, objectType := prefixListEntryPlanModifierSchema(t)

	drivers := []struct {
		name     string
		modifier planmodifier.String
		builtin  bool
	}{
		{name: "custom modifier", modifier: prefixListEntryCidrRequiresReplace{}},
		{name: "built-in RequiresReplace", modifier: stringplanmodifier.RequiresReplace(), builtin: true},
	}

	cases := []struct {
		name        string
		planValue   types.String
		stateValue  types.String
		wantCustom  bool
		wantBuiltin bool
	}{
		{
			name:        "unknown plan value on an update: both plan the replacement",
			planValue:   types.StringUnknown(),
			stateValue:  types.StringValue("10.0.1.0/24"),
			wantCustom:  true,
			wantBuiltin: true,
		},
		{
			name:        "known different value: both replace",
			planValue:   types.StringValue("10.0.2.0/24"),
			stateValue:  types.StringValue("10.0.1.0/24"),
			wantCustom:  true,
			wantBuiltin: true,
		},
		{
			name:        "known equal value: neither replaces",
			planValue:   types.StringValue("10.0.1.0/24"),
			stateValue:  types.StringValue("10.0.1.0/24"),
			wantCustom:  false,
			wantBuiltin: false,
		},
		{
			// The documented divergence: only the built-in replaces on an
			// equivalent IPv6 spelling.
			name:        "equivalent IPv6 spelling: only the built-in replaces",
			planValue:   types.StringValue("2408:4004::/48"),
			stateValue:  types.StringValue("2408:4004:0000::/48"),
			wantCustom:  false,
			wantBuiltin: true,
		},
	}

	for _, driver := range drivers {
		for _, tc := range cases {
			t.Run(driver.name+"/"+tc.name, func(t *testing.T) {
				planCidr, err := tc.planValue.ToTerraformValue(context.Background())
				if err != nil {
					t.Fatalf("plan cidr to tftypes: %v", err)
				}
				stateCidr, err := tc.stateValue.ToTerraformValue(context.Background())
				if err != nil {
					t.Fatalf("state cidr to tftypes: %v", err)
				}
				resp := planmodifier.StringResponse{PlanValue: tc.planValue}
				driver.modifier.PlanModifyString(context.Background(), planmodifier.StringRequest{
					State:      tfsdk.State{Schema: schemaResp.Schema, Raw: prefixListEntryPlanObject(objectType, stateCidr)},
					Plan:       tfsdk.Plan{Schema: schemaResp.Schema, Raw: prefixListEntryPlanObject(objectType, planCidr)},
					StateValue: tc.stateValue,
					PlanValue:  tc.planValue,
				}, &resp)
				if resp.Diagnostics.HasError() {
					t.Fatalf("PlanModifyString diagnostics: %v", resp.Diagnostics)
				}
				want := tc.wantCustom
				if driver.builtin {
					want = tc.wantBuiltin
				}
				if resp.RequiresReplace != want {
					t.Fatalf("RequiresReplace = %v, want %v", resp.RequiresReplace, want)
				}
			})
		}
	}
}
