// lintignore: S013
package apig

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// ---- fault-injection unit tests for the data source listing pagination ----
//
// The Read path is exercised through the Framework Configure hook against the
// same local QueryConsumerAuthorizationRules server the resource-side tests
// use. The scenarios here pin the consumer-facing contract that pairs with the
// resource's: an honest listing is walked to its short terminal page, a
// pagination that stops advancing — a full page holding no rule the walk has
// not already seen — fails the read instead of returning the partial result
// collected so far, and a listing that stays full past the shared scan limit
// fails with an explicit error instead of silently truncating the result.

// newConsumerAuthorizationRulesUnitDataSource injects the mock client into the
// data source through the Framework Configure hook and returns the data source
// together with the schema and the config object type used to build the Read
// config and inspect the Read state.
func newConsumerAuthorizationRulesUnitDataSource(t *testing.T, client *tfclient.AliyunClient) (*consumerAuthorizationRulesDataSource, dsschema.Schema, tftypes.Object) {
	t.Helper()
	d := &consumerAuthorizationRulesDataSource{}
	var configureResp datasource.ConfigureResponse
	d.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the data source: %v", configureResp.Diagnostics)
	}
	var schemaResp datasource.SchemaResponse
	d.Schema(context.Background(), datasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type())
	}
	return d, schemaResp.Schema, objType
}

// consumerAuthorizationRulesConfigValue builds a Read config whose attributes
// are all null except consumer_id: the plainest listing query, with no
// api_name_like, ids or name_regex filter.
func consumerAuthorizationRulesConfigValue(objType tftypes.Object, consumerId string) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["consumer_id"] = tftypes.NewValue(tftypes.String, consumerId)
	return tftypes.NewValue(objType, values)
}

// consumerAuthorizationRulesReadAgainstServer runs the real Read with the
// given config against the mock-backed data source.
func consumerAuthorizationRulesReadAgainstServer(t *testing.T, d *consumerAuthorizationRulesDataSource, schema dsschema.Schema, configValue tftypes.Value) *datasource.ReadResponse {
	t.Helper()
	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: schema, Raw: configValue}}
	d.Read(context.Background(), datasource.ReadRequest{Config: tfsdk.Config{Schema: schema, Raw: configValue}}, resp)
	return resp
}

// consumerAuthorizationRulesStateList reads one list attribute out of the
// response state.
func consumerAuthorizationRulesStateList(t *testing.T, state tfsdk.State, name string) types.List {
	t.Helper()
	var v types.List
	if diags := state.GetAttribute(context.Background(), path.Root(name), &v); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return v
}

// TestUnitConsumerAuthorizationRulesReadScanLimitIsAbsolute guards the shared
// bound on the listing side: a server that invents endless full pages of fresh
// rules never reaches a short page. The walk requests one terminator page
// past the scan limit (R-ERR-03/F-05) — a full page 1000 alone cannot prove
// the listing exceeds the limit, since an exact multiple of the page size
// also fills it — and only a still-full terminator page trips the bound, so
// the read fails with an explicit scan-limit error instead of silently
// returning the first pages as if they were the whole listing.
func TestUnitConsumerAuthorizationRulesReadScanLimitIsAbsolute(t *testing.T) {
	client, requests := newConsumerAuthorizationRuleUnitClient(t, func(pageNumber int) []interface{} {
		// Every page is full and every id is new, so no terminal short page
		// and no repeats ever arrive.
		items := make([]interface{}, 0, consumerAuthorizationRulesPageSize)
		for i := 0; i < consumerAuthorizationRulesPageSize; i++ {
			items = append(items, consumerAuthorizationRuleUnitItem(
				fmt.Sprintf("acr-fresh-%d-%d", pageNumber, i), "hr-fresh", "deployed"))
		}
		return items
	})
	d, schema, objType := newConsumerAuthorizationRulesUnitDataSource(t, client)
	configValue := consumerAuthorizationRulesConfigValue(objType, "c-consumer")

	resp := consumerAuthorizationRulesReadAgainstServer(t, d, schema, configValue)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a listing that stays full past the scan limit must fail the read")
	}
	// The failure must be the explicit scan-limit diagnostic, not a generic
	// transport error.
	limitReported := false
	for _, diagnostic := range resp.Diagnostics {
		if strings.Contains(diagnostic.Summary(), "scan limit") || strings.Contains(diagnostic.Detail(), "scan limit") {
			limitReported = true
		}
	}
	if !limitReported {
		t.Fatalf("expected a scan-limit diagnostic, got: %v", resp.Diagnostics)
	}
	// The refused read must not have written a truncated listing into the
	// state.
	if ids := consumerAuthorizationRulesStateList(t, resp.State, "ids"); !ids.IsNull() {
		t.Fatalf("a refused listing must leave ids null, got %d elements", len(ids.Elements()))
	}
	if got, want := requests.count(), consumerAuthorizationRulesScanLimitPages+1; got != want {
		t.Fatalf("listing requests = %d, want %d", got, want)
	}
}

// TestUnitConsumerAuthorizationRulesReadWalksAllPages is the control for the
// honest path: a 125-rule listing walked to its short terminal page 3. The
// listing must complete with every rule — and not stop at a smaller private
// page budget — and the ids, names and rules lists must stay index-aligned at
// the full count.
func TestUnitConsumerAuthorizationRulesReadWalksAllPages(t *testing.T) {
	items := consumerAuthorizationRuleUnitFiller(125)
	client, requests := newConsumerAuthorizationRuleUnitClient(t, consumerAuthorizationRuleUnitPages(items))
	d, schema, objType := newConsumerAuthorizationRulesUnitDataSource(t, client)
	configValue := consumerAuthorizationRulesConfigValue(objType, "c-consumer")

	resp := consumerAuthorizationRulesReadAgainstServer(t, d, schema, configValue)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read failed: %v", resp.Diagnostics)
	}
	ids := consumerAuthorizationRulesStateList(t, resp.State, "ids")
	names := consumerAuthorizationRulesStateList(t, resp.State, "names")
	rules := consumerAuthorizationRulesStateList(t, resp.State, "rules")
	if got := len(ids.Elements()); got != 125 {
		t.Fatalf("ids elements = %d, want 125", got)
	}
	if got := len(names.Elements()); got != 125 {
		t.Fatalf("names elements = %d, want 125", got)
	}
	if got := len(rules.Elements()); got != 125 {
		t.Fatalf("rules elements = %d, want 125", got)
	}
	if first, ok := ids.Elements()[0].(types.String); !ok || first.ValueString() != "c-consumer:acr-filler-0" {
		t.Fatalf("ids[0] = %v, want c-consumer:acr-filler-0", ids.Elements()[0])
	}
	if last, ok := ids.Elements()[124].(types.String); !ok || last.ValueString() != "c-consumer:acr-filler-124" {
		t.Fatalf("ids[124] = %v, want c-consumer:acr-filler-124", ids.Elements()[124])
	}
	// Fillers carry no apiInfo, so every name is the empty string that keeps
	// the lists index-aligned.
	if name, ok := names.Elements()[0].(types.String); !ok || name.ValueString() != "" {
		t.Fatalf("names[0] = %v, want the aligned empty string", names.Elements()[0])
	}
	if got := requests.count(); got != 3 {
		t.Fatalf("listing requests = %d, want 3", got)
	}
}

// TestUnitConsumerAuthorizationRulesReadRepeatedPagesRefusesPartialResult pins
// the stuck-pagination semantics of the listing — the data-source counterpart
// of the resource's TestUnitConsumerAuthorizationRuleReadRepeatedPagesKeepsState:
// a server that ignores pageNumber and keeps answering with the same full page
// cannot inflate the result, and the second full page of pure repeats must
// fail the read instead of ending the walk. Returning the first page's rules
// as the full listing would publish a partial result: a downstream for_each
// would then plan the destruction of every rule the walk never reached.
func TestUnitConsumerAuthorizationRulesReadRepeatedPagesRefusesPartialResult(t *testing.T) {
	repeated := consumerAuthorizationRuleUnitFiller(consumerAuthorizationRulesPageSize)
	client, requests := newConsumerAuthorizationRuleUnitClient(t, func(pageNumber int) []interface{} {
		// The server ignores pageNumber and always answers with the same full
		// page of fillers: the first page is all fresh, the second is all
		// repeats, and no short terminal page ever arrives.
		return repeated
	})
	d, schema, objType := newConsumerAuthorizationRulesUnitDataSource(t, client)
	configValue := consumerAuthorizationRulesConfigValue(objType, "c-consumer")

	resp := consumerAuthorizationRulesReadAgainstServer(t, d, schema, configValue)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a full page of pure repeats must fail the read, not end the walk")
	}
	// The failure must be the explicit stuck-pagination diagnostic, not a
	// generic transport error.
	notAdvancingReported := false
	for _, diagnostic := range resp.Diagnostics {
		if strings.Contains(diagnostic.Summary(), "not advancing") || strings.Contains(diagnostic.Detail(), "not advancing") {
			notAdvancingReported = true
		}
	}
	if !notAdvancingReported {
		t.Fatalf("expected a pagination-not-advancing diagnostic, got: %v", resp.Diagnostics)
	}
	// The refused read must not have written the partial listing into the
	// state.
	if ids := consumerAuthorizationRulesStateList(t, resp.State, "ids"); !ids.IsNull() {
		t.Fatalf("a refused listing must leave ids null, got %d elements", len(ids.Elements()))
	}
	// The first page is all fresh; the second full page is all repeats, which
	// is where the walk must stop and fail.
	if got := requests.count(); got != 2 {
		t.Fatalf("listing requests = %d, want 2", got)
	}
}

// TestUnitConsumerAuthorizationRulesReadRejectsItemsWithoutId pins the
// data.items contract on the listing side: an item that carries no usable
// consumerAuthorizationRuleId used to be dropped silently, which undercounted
// the listing and reported the partial result as complete — a downstream
// for_each would then plan the destruction of the rule the walk could not
// identify. The read must instead fail with an explicit diagnostic.
func TestUnitConsumerAuthorizationRulesReadRejectsItemsWithoutId(t *testing.T) {
	client, _ := newConsumerAuthorizationRuleUnitClient(t, func(pageNumber int) []interface{} {
		items := consumerAuthorizationRuleUnitFiller(consumerAuthorizationRulesPageSize - 1)
		// One entry of the full page carries no id: the walk cannot identify it,
		// and dropping it silently would undercount the listing.
		return append(items, map[string]interface{}{"resourceId": "hr-no-id"})
	})
	d, schema, objType := newConsumerAuthorizationRulesUnitDataSource(t, client)
	configValue := consumerAuthorizationRulesConfigValue(objType, "c-consumer")

	resp := consumerAuthorizationRulesReadAgainstServer(t, d, schema, configValue)

	if !resp.Diagnostics.HasError() {
		t.Fatal("an item without a usable consumerAuthorizationRuleId must fail the read")
	}
	missingIdReported := false
	for _, diagnostic := range resp.Diagnostics {
		if strings.Contains(diagnostic.Summary(), "missing consumerAuthorizationRuleId") || strings.Contains(diagnostic.Detail(), "consumerAuthorizationRuleId") {
			missingIdReported = true
		}
	}
	if !missingIdReported {
		t.Fatalf("expected a missing-consumerAuthorizationRuleId diagnostic, got: %v", resp.Diagnostics)
	}
	if ids := consumerAuthorizationRulesStateList(t, resp.State, "ids"); !ids.IsNull() {
		t.Fatalf("a refused listing must leave ids null, got %d elements", len(ids.Elements()))
	}
}

// TestUnitConsumerAuthorizationRulesReadRejectsNonObjectItems pins the other
// half of the data.items contract: an entry that is not an object at all —
// here a bare string — used to be skipped silently. The read must fail with
// an explicit diagnostic instead of publishing an undercount as the whole
// listing.
func TestUnitConsumerAuthorizationRulesReadRejectsNonObjectItems(t *testing.T) {
	client, _ := newConsumerAuthorizationRuleUnitClient(t, func(pageNumber int) []interface{} {
		items := consumerAuthorizationRuleUnitFiller(consumerAuthorizationRulesPageSize - 1)
		return append(items, "not-an-object")
	})
	d, schema, objType := newConsumerAuthorizationRulesUnitDataSource(t, client)
	configValue := consumerAuthorizationRulesConfigValue(objType, "c-consumer")

	resp := consumerAuthorizationRulesReadAgainstServer(t, d, schema, configValue)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a non-object data.items entry must fail the read")
	}
	invalidEntryReported := false
	for _, diagnostic := range resp.Diagnostics {
		if strings.Contains(diagnostic.Summary(), "invalid data.items entry") || strings.Contains(diagnostic.Detail(), "is not an object") {
			invalidEntryReported = true
		}
	}
	if !invalidEntryReported {
		t.Fatalf("expected an invalid-data.items-entry diagnostic, got: %v", resp.Diagnostics)
	}
	if ids := consumerAuthorizationRulesStateList(t, resp.State, "ids"); !ids.IsNull() {
		t.Fatalf("a refused listing must leave ids null, got %d elements", len(ids.Elements()))
	}
}

// TestUnitConsumerAuthorizationRulesReadRejectsItemsWithoutResourceFields pins
// the 271378037 fix on the listing side: resourceId and resourceType are
// documented attributes of every rule — the authorized resource the rule keys
// on — so a data.items entry that carries no usable value for either used to
// be dropped silently, which undercounted the listing and reported the partial
// result as complete. The read must instead fail with an explicit diagnostic,
// the same line the rule-id check above holds.
func TestUnitConsumerAuthorizationRulesReadRejectsItemsWithoutResourceFields(t *testing.T) {
	testCases := []struct {
		name   string
		broken map[string]interface{}
		// wantMarker is the diagnostic marker the broken entry must surface.
		wantMarker string
	}{
		// The entry carries a usable rule id but no resourceId, so its
		// authorized resource cannot be identified.
		{name: "MissingResourceId", broken: map[string]interface{}{"consumerAuthorizationRuleId": "acr-no-resource"}, wantMarker: "missing resourceId"},
		// The entry identifies the resource but carries no resourceType, so the
		// kind of the authorized resource cannot be identified either.
		{name: "MissingResourceType", broken: map[string]interface{}{"consumerAuthorizationRuleId": "acr-no-type", "resourceId": "hr-no-type"}, wantMarker: "missing resourceType"},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := newConsumerAuthorizationRuleUnitClient(t, func(pageNumber int) []interface{} {
				items := consumerAuthorizationRuleUnitFiller(consumerAuthorizationRulesPageSize - 1)
				// One entry of the full page is degraded: its id is usable, but
				// the resource the rule authorizes cannot be identified.
				return append(items, tc.broken)
			})
			d, schema, objType := newConsumerAuthorizationRulesUnitDataSource(t, client)
			configValue := consumerAuthorizationRulesConfigValue(objType, "c-consumer")

			resp := consumerAuthorizationRulesReadAgainstServer(t, d, schema, configValue)

			if !resp.Diagnostics.HasError() {
				t.Fatal("an item without a usable resourceId/resourceType must fail the read")
			}
			markerReported := false
			for _, diagnostic := range resp.Diagnostics {
				if strings.Contains(diagnostic.Summary(), tc.wantMarker) || strings.Contains(diagnostic.Detail(), tc.wantMarker) {
					markerReported = true
				}
			}
			if !markerReported {
				t.Fatalf("expected a %q diagnostic, got: %v", tc.wantMarker, resp.Diagnostics)
			}
			if ids := consumerAuthorizationRulesStateList(t, resp.State, "ids"); !ids.IsNull() {
				t.Fatalf("a refused listing must leave ids null, got %d elements", len(ids.Elements()))
			}
		})
	}
}

// newConsumerAuthorizationRulesUnitEnvelopeClient builds the mock server whose
// listing pages lose the data envelope from the page the test names: the pages
// before it are honest full pages built from the fillers, and the drift page
// itself answers a success code with the drift body the test names — the
// envelope key missing entirely or JSON null, the two shapes the 270227098
// finding reproduced, which the legacy parser took for an empty page and so a
// short page.
func newConsumerAuthorizationRulesUnitEnvelopeClient(t *testing.T, driftPage int, driftBody string) (*tfclient.AliyunClient, *consumerAuthorizationRuleRequestLog) {
	t.Helper()
	return newConsumerAuthorizationRuleUnitClientForHandler(t, func(requests *consumerAuthorizationRuleRequestLog) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodGet && r.URL.Path == "/v1/authorization-rules" {
				pageNumber, err := strconv.Atoi(r.URL.Query().Get("pageNumber"))
				if err != nil {
					t.Errorf("pageNumber query parameter: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				requests.record(pageNumber)
				if pageNumber < driftPage {
					// A full page of fillers, so the walk keeps going and the
					// drift page is actually reached.
					items := consumerAuthorizationRuleUnitFiller(consumerAuthorizationRulesPageSize)
					body, err := json.Marshal(map[string]interface{}{
						"code": "Ok",
						"data": map[string]interface{}{"items": items},
					})
					if err != nil {
						t.Errorf("marshaling the page response: %v", err)
						w.WriteHeader(http.StatusInternalServerError)
						return
					}
					_, _ = w.Write(body)
					return
				}
				// The contract drift: a success answer whose data envelope is
				// gone.
				_, _ = w.Write([]byte(driftBody))
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
}

// TestUnitConsumerAuthorizationRulesReadRejectsMissingDataEnvelope pins the
// 270227098 fix: a success response that carries no data envelope — the key
// missing or JSON null — is a contract drift, not an empty page. The legacy
// parser returned an empty page for the shape, so a full first page followed
// by an envelope-less page ended the walk and published the rules collected
// so far as the whole listing, and an envelope-less first page published an
// empty listing with id 0. The fixed read fails instead and leaves the state
// empty: the listing cannot be verified complete.
func TestUnitConsumerAuthorizationRulesReadRejectsMissingDataEnvelope(t *testing.T) {
	testCases := []struct {
		name      string
		driftPage int
		driftBody string
		// wantRequests is the number of listing pages served before the read
		// fails: the drift page itself included.
		wantRequests int
	}{
		// The drift page is the first one: nothing is collected at all, and
		// the legacy read would have published the empty listing.
		{name: "FirstPageMissingEnvelope", driftPage: 1, driftBody: `{"code":"Ok"}`, wantRequests: 1},
		// The drift page follows a full page: the legacy read would have
		// published the first page's rules as the complete listing.
		{name: "SecondPageMissingEnvelope", driftPage: 2, driftBody: `{"code":"Ok"}`, wantRequests: 2},
		// The envelope key is present but JSON null: the same drift, because
		// the page still cannot be inspected.
		{name: "NullEnvelope", driftPage: 1, driftBody: `{"code":"Ok","data":null}`, wantRequests: 1},
		// The envelope is present but data.items is missing (F-02): only an
		// explicit empty list would prove the page is honestly empty, so a
		// data object without items is a contract drift the read refuses.
		{name: "MissingItems", driftPage: 1, driftBody: `{"code":"Ok","data":{}}`, wantRequests: 1},
		// data.items present but JSON null (F-02): the same drift, because
		// null carries no evidence the page was honestly empty.
		{name: "NullItems", driftPage: 1, driftBody: `{"code":"Ok","data":{"items":null}}`, wantRequests: 1},
		// data.items of an unexpected type (F-02): the page cannot be
		// inspected, so the read refuses instead of guessing.
		{name: "WrongTypeItems", driftPage: 1, driftBody: `{"code":"Ok","data":{"items":"nope"}}`, wantRequests: 1},
		// A data envelope of an unexpected type: the same refusal.
		{name: "WrongTypeEnvelope", driftPage: 1, driftBody: `{"code":"Ok","data":[]}`, wantRequests: 1},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client, requests := newConsumerAuthorizationRulesUnitEnvelopeClient(t, tc.driftPage, tc.driftBody)
			d, schema, objType := newConsumerAuthorizationRulesUnitDataSource(t, client)
			configValue := consumerAuthorizationRulesConfigValue(objType, "c-consumer")

			resp := consumerAuthorizationRulesReadAgainstServer(t, d, schema, configValue)

			if !resp.Diagnostics.HasError() {
				t.Fatal("a listing page without a data envelope must fail the read instead of ending the walk")
			}
			joined := ""
			for _, diagnostic := range resp.Diagnostics {
				joined += diagnostic.Summary() + " " + diagnostic.Detail() + " "
			}
			// The refusal surfaces through the shared page-items reader: the
			// envelope drift names the data envelope, the items drift (F-02)
			// names data.items. Both are the same contract, so either marker
			// identifies the refusal.
			if !strings.Contains(joined, "data envelope") && !strings.Contains(joined, "data.items") {
				t.Fatalf("the failure must name the data envelope or data.items contract, got: %v", resp.Diagnostics)
			}
			// The refused read must not publish anything: neither the rules
			// collected before the drift page nor the empty listing.
			if ids := consumerAuthorizationRulesStateList(t, resp.State, "ids"); !ids.IsNull() {
				t.Fatalf("a refused listing must leave ids null, got %d elements", len(ids.Elements()))
			}
			if got := requests.count(); got != tc.wantRequests {
				t.Fatalf("listing requests = %d, want %d (the walk fails on the drift page)", got, tc.wantRequests)
			}
		})
	}
}

// TestUnitConsumerAuthorizationRulesReadAcceptsEmptyItemsPage pins the honest
// side of the same contract: an empty listing is a success response whose
// data envelope is present and whose items are an explicit empty list — the
// documented shape for a consumer with no rules (F-02: only a present and
// empty data.items proves the page is honestly empty). The read must
// complete with an empty result, not fail the drift checks the 270227098 and
// F-02 fixes added for the missing envelope and the missing items.
func TestUnitConsumerAuthorizationRulesReadAcceptsEmptyItemsPage(t *testing.T) {
	client, requests := newConsumerAuthorizationRuleUnitClient(t, func(pageNumber int) []interface{} {
		return []interface{}{}
	})
	d, schema, objType := newConsumerAuthorizationRulesUnitDataSource(t, client)
	configValue := consumerAuthorizationRulesConfigValue(objType, "c-consumer")

	resp := consumerAuthorizationRulesReadAgainstServer(t, d, schema, configValue)

	if resp.Diagnostics.HasError() {
		t.Fatalf("a consumer with no rules is an honest empty listing, not an error: %v", resp.Diagnostics)
	}
	if ids := consumerAuthorizationRulesStateList(t, resp.State, "ids"); ids.IsNull() || len(ids.Elements()) != 0 {
		t.Fatalf("ids = %v, want an empty list", ids)
	}
	if got := requests.count(); got != 1 {
		t.Fatalf("listing requests = %d, want 1 (the empty page is the terminal page)", got)
	}
}

// TestUnitConsumerAuthorizationRulesReadExactPageMultipleEndsNormally pins the
// other half of the terminator-page semantics (R-ERR-03/F-05): a listing that
// is an exact multiple of the page size — here one full page of 50 — cannot be
// distinguished from a longer one by page 1 alone, so the walk asks for one
// more page. The terminator comes back as the documented explicit empty page,
// which ends the walk normally: 50 rules reported, no scan-limit error, and
// exactly two requests. This is what keeps the shared scan limit honest for
// the boundary consumer whose rule count divides the page size.
func TestUnitConsumerAuthorizationRulesReadExactPageMultipleEndsNormally(t *testing.T) {
	client, requests := newConsumerAuthorizationRuleUnitClient(t, func(pageNumber int) []interface{} {
		// Page 1 is a full page of distinct fillers; page 2 is the explicit
		// empty page that proves the listing is exactly 50 rules.
		if pageNumber == 1 {
			return consumerAuthorizationRuleUnitFiller(consumerAuthorizationRulesPageSize)
		}
		return []interface{}{}
	})
	d, schema, objType := newConsumerAuthorizationRulesUnitDataSource(t, client)
	configValue := consumerAuthorizationRulesConfigValue(objType, "c-consumer")

	resp := consumerAuthorizationRulesReadAgainstServer(t, d, schema, configValue)

	if resp.Diagnostics.HasError() {
		t.Fatalf("an exact-page-multiple listing must complete normally: %v", resp.Diagnostics)
	}
	ids := consumerAuthorizationRulesStateList(t, resp.State, "ids")
	if ids.IsNull() {
		t.Fatal("ids must not be null for a completed walk")
	}
	if got := len(ids.Elements()); got != consumerAuthorizationRulesPageSize {
		t.Fatalf("ids elements = %d, want %d", got, consumerAuthorizationRulesPageSize)
	}
	if last, ok := ids.Elements()[consumerAuthorizationRulesPageSize-1].(types.String); !ok || last.ValueString() != "c-consumer:acr-filler-49" {
		t.Fatalf("ids[49] = %v, want c-consumer:acr-filler-49", ids.Elements()[consumerAuthorizationRulesPageSize-1])
	}
	if got := requests.count(); got != 2 {
		t.Fatalf("listing requests = %d, want 2 (the full page plus the empty terminator)", got)
	}
}

// newConsumerAuthorizationRulesUnitSignalClient builds the mock server whose
// listing pages carry the pagination completeness signals the data envelope
// echoes — data.totalSize and data.pageSize — as the test chooses: the pages
// func returns the raw data object of each page, so the test controls exactly
// which tier of the walk's termination the page exercises.
func newConsumerAuthorizationRulesUnitSignalClient(t *testing.T, pages func(pageNumber int) map[string]interface{}) (*tfclient.AliyunClient, *consumerAuthorizationRuleRequestLog) {
	t.Helper()
	return newConsumerAuthorizationRuleUnitClientForHandler(t, func(requests *consumerAuthorizationRuleRequestLog) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodGet && r.URL.Path == "/v1/authorization-rules" {
				pageNumber, err := strconv.Atoi(r.URL.Query().Get("pageNumber"))
				if err != nil {
					t.Errorf("pageNumber query parameter: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				requests.record(pageNumber)
				body, err := json.Marshal(map[string]interface{}{
					"code": "Ok",
					"data": pages(pageNumber),
				})
				if err != nil {
					t.Errorf("marshaling the page response: %v", err)
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				_, _ = w.Write(body)
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected request"}`))
		}
	})
}

// TestUnitConsumerAuthorizationRulesReadThreeTierTermination pins the 271378040
// walk termination, strongest signal first: data.totalSize is the server's own
// count of the raw items the query matches (so the walk compares the raw tally
// with it, repeats included, and a page that returns no items while the count
// still has room left means the pagination is stuck); data.pageSize is the page
// size the server actually honored, which keeps a server that pages smaller
// than the requested 50 from looking short on the very first page; only a
// response that echoes neither signal falls back to comparing the page length
// with the requested size, where a short page is the last page.
func TestUnitConsumerAuthorizationRulesReadThreeTierTermination(t *testing.T) {
	t.Run("TotalSizeHonoredWithRepeatsCounted", func(t *testing.T) {
		// The server counts 60 raw items but only ever held 50 distinct rules:
		// page 2 repeats ten ids page 1 already delivered. The raw tally reaches
		// 60 after page 2 — a deduplicated tally would still be at 50 and ask
		// for a page 3 that cannot advance — so the walk ends on the totalSize
		// signal instead of erroring or inflating the result.
		first := consumerAuthorizationRuleUnitFiller(consumerAuthorizationRulesPageSize)
		client, requests := newConsumerAuthorizationRulesUnitSignalClient(t, func(pageNumber int) map[string]interface{} {
			if pageNumber == 1 {
				return map[string]interface{}{"items": first, "totalSize": 60}
			}
			return map[string]interface{}{"items": first[:10], "totalSize": 60}
		})
		d, schema, objType := newConsumerAuthorizationRulesUnitDataSource(t, client)
		configValue := consumerAuthorizationRulesConfigValue(objType, "c-consumer")

		resp := consumerAuthorizationRulesReadAgainstServer(t, d, schema, configValue)

		if resp.Diagnostics.HasError() {
			t.Fatalf("a repeat page the totalSize accounts for must end the walk normally: %v", resp.Diagnostics)
		}
		ids := consumerAuthorizationRulesStateList(t, resp.State, "ids")
		if got := len(ids.Elements()); got != consumerAuthorizationRulesPageSize {
			t.Fatalf("ids elements = %d, want %d (repeats must not inflate the result)", got, consumerAuthorizationRulesPageSize)
		}
		if got := requests.count(); got != 2 {
			t.Fatalf("listing requests = %d, want 2 (the raw tally reaches totalSize on page 2)", got)
		}
	})

	t.Run("EchoedPageSizeEndsShortPage", func(t *testing.T) {
		// The server honors its own page size of 10 even though the walk
		// requested 50. Without the echoed data.pageSize the very first
		// 10-item page would look short against the requested 50 and silently
		// truncate the listing to 10 rules; with it, the walk treats a page
		// shorter than the echoed 10 — here the 4-item page 3 — as the last
		// page and reports all 24 rules.
		client, requests := newConsumerAuthorizationRulesUnitSignalClient(t, func(pageNumber int) map[string]interface{} {
			data := map[string]interface{}{"pageSize": 10}
			items := make([]interface{}, 0, 10)
			for i := 0; i < 10; i++ {
				items = append(items, consumerAuthorizationRuleUnitItem(
					fmt.Sprintf("acr-echo-%d-%d", pageNumber, i), "hr-echo", "deployed"))
			}
			if pageNumber == 3 {
				data["items"] = items[:4]
			} else {
				data["items"] = items
			}
			return data
		})
		d, schema, objType := newConsumerAuthorizationRulesUnitDataSource(t, client)
		configValue := consumerAuthorizationRulesConfigValue(objType, "c-consumer")

		resp := consumerAuthorizationRulesReadAgainstServer(t, d, schema, configValue)

		if resp.Diagnostics.HasError() {
			t.Fatalf("a server page shorter than the requested size but full for its own echoed size must not fail the read: %v", resp.Diagnostics)
		}
		ids := consumerAuthorizationRulesStateList(t, resp.State, "ids")
		if got := len(ids.Elements()); got != 24 {
			t.Fatalf("ids elements = %d, want 24 (10 + 10 + 4; the first page must not end the walk)", got)
		}
		if last, ok := ids.Elements()[23].(types.String); !ok || last.ValueString() != "c-consumer:acr-echo-3-3" {
			t.Fatalf("ids[23] = %v, want c-consumer:acr-echo-3-3", ids.Elements()[23])
		}
		if got := requests.count(); got != 3 {
			t.Fatalf("listing requests = %d, want 3", got)
		}
	})

	t.Run("NoSignalFallsBackToRequestedPageSize", func(t *testing.T) {
		// A response that echoes neither signal leaves only the requested page
		// size to compare with: a 10-item page against the requested 50 is the
		// last page, and the walk ends there normally.
		client, requests := newConsumerAuthorizationRuleUnitClient(t, func(pageNumber int) []interface{} {
			return consumerAuthorizationRuleUnitFiller(10)
		})
		d, schema, objType := newConsumerAuthorizationRulesUnitDataSource(t, client)
		configValue := consumerAuthorizationRulesConfigValue(objType, "c-consumer")

		resp := consumerAuthorizationRulesReadAgainstServer(t, d, schema, configValue)

		if resp.Diagnostics.HasError() {
			t.Fatalf("a short page with no signals is the last page, not an error: %v", resp.Diagnostics)
		}
		ids := consumerAuthorizationRulesStateList(t, resp.State, "ids")
		if got := len(ids.Elements()); got != 10 {
			t.Fatalf("ids elements = %d, want 10", got)
		}
		if got := requests.count(); got != 1 {
			t.Fatalf("listing requests = %d, want 1", got)
		}
	})

	t.Run("EmptyPageWithRoomLeftFails", func(t *testing.T) {
		// The server counts 60 raw items but the walk has only collected the
		// 50 of page 1 when page 2 comes back empty: the count still has room
		// left, so the pagination is not advancing and the read fails instead
		// of publishing the 50 rules collected so far as the whole listing.
		first := consumerAuthorizationRuleUnitFiller(consumerAuthorizationRulesPageSize)
		client, requests := newConsumerAuthorizationRulesUnitSignalClient(t, func(pageNumber int) map[string]interface{} {
			if pageNumber == 1 {
				return map[string]interface{}{"items": first, "totalSize": 60}
			}
			return map[string]interface{}{"items": []interface{}{}, "totalSize": 60}
		})
		d, schema, objType := newConsumerAuthorizationRulesUnitDataSource(t, client)
		configValue := consumerAuthorizationRulesConfigValue(objType, "c-consumer")

		resp := consumerAuthorizationRulesReadAgainstServer(t, d, schema, configValue)

		if !resp.Diagnostics.HasError() {
			t.Fatal("an empty page while the count still has room left must fail the read, not end the walk")
		}
		notAdvancingReported := false
		for _, diagnostic := range resp.Diagnostics {
			if strings.Contains(diagnostic.Summary(), "not advancing") || strings.Contains(diagnostic.Detail(), "not advancing") {
				notAdvancingReported = true
			}
		}
		if !notAdvancingReported {
			t.Fatalf("expected a pagination-not-advancing diagnostic, got: %v", resp.Diagnostics)
		}
		if ids := consumerAuthorizationRulesStateList(t, resp.State, "ids"); !ids.IsNull() {
			t.Fatalf("a refused listing must leave ids null, got %d elements", len(ids.Elements()))
		}
		if got := requests.count(); got != 2 {
			t.Fatalf("listing requests = %d, want 2", got)
		}
	})
}

// TestUnitConsumerAuthorizationRulesPageItemsContract exercises the shared
// page-items reader directly (F-02): the walk treats a QueryConsumerAuthorization
// Rules page as honestly empty only when data.items is present and an explicit
// list — an empty list ends the walk, a populated one feeds it — while a
// missing or null data envelope, a data envelope of an unexpected type, and
// missing, null or mistyped data.items are contract drifts that must error
// instead of being read as a short page.
func TestUnitConsumerAuthorizationRulesPageItemsContract(t *testing.T) {
	testCases := []struct {
		name     string
		response map[string]interface{}
		wantErr  bool
		wantLen  int
	}{
		{name: "NilResponse", response: nil, wantErr: true},
		{name: "MissingData", response: map[string]interface{}{"code": "Ok"}, wantErr: true},
		{name: "NullData", response: map[string]interface{}{"code": "Ok", "data": nil}, wantErr: true},
		{name: "WrongTypeData", response: map[string]interface{}{"code": "Ok", "data": "nope"}, wantErr: true},
		{name: "MissingItems", response: map[string]interface{}{"code": "Ok", "data": map[string]interface{}{}}, wantErr: true},
		{name: "NullItems", response: map[string]interface{}{"code": "Ok", "data": map[string]interface{}{"items": nil}}, wantErr: true},
		{name: "WrongTypeItems", response: map[string]interface{}{"code": "Ok", "data": map[string]interface{}{"items": "nope"}}, wantErr: true},
		// The documented honest empty page (F-02): only a present and
		// explicit empty list proves the page is empty.
		{name: "EmptyItems", response: map[string]interface{}{"code": "Ok", "data": map[string]interface{}{"items": []interface{}{}}}, wantErr: false, wantLen: 0},
		{name: "TwoItems", response: map[string]interface{}{"code": "Ok", "data": map[string]interface{}{"items": []interface{}{
			map[string]interface{}{"consumerAuthorizationRuleId": "acr-a"},
			map[string]interface{}{"consumerAuthorizationRuleId": "acr-b"},
		}}}, wantErr: false, wantLen: 2},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			items, err := consumerAuthorizationRulesPageItems(tc.response)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("page items = %v, want a contract error", items)
				}
				return
			}
			if err != nil {
				t.Fatalf("page items: %v", err)
			}
			if got := len(items); got != tc.wantLen {
				t.Fatalf("page items length = %d, want %d", got, tc.wantLen)
			}
		})
	}
}
