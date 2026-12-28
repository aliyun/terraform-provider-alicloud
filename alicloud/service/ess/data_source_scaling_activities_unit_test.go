package ess

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// scalingActivitiesUnitTestClient returns a provider client whose ESS endpoint
// is a local HTTP server so the pagination tests can script the page responses
// without reaching the cloud.
func scalingActivitiesUnitTestClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	essClient, err := client.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("ess", endpoint)
	return essClient
}

func scalingActivitiesUnitTestPage(w http.ResponseWriter, total int, ids ...string) {
	scalingActivitiesUnitTestPageWithTotal(w, total, false, ids...)
}

// scalingActivitiesUnitTestPageWithTotal writes one page. With omitTotal the
// response carries no TotalCount member at all; otherwise rawTotal is emitted
// as given so a test can script a null, blank, fractional or negative value.
func scalingActivitiesUnitTestPageWithTotal(w http.ResponseWriter, rawTotal interface{}, omitTotal bool, ids ...string) {
	records := make([]interface{}, 0, len(ids))
	for _, id := range ids {
		records = append(records, map[string]interface{}{
			"ScalingActivityId": id,
			"ScalingGroupId":    "asg-unit-test",
		})
	}
	payload := map[string]interface{}{
		"ScalingActivities": map[string]interface{}{
			"ScalingActivity": records,
		},
	}
	if !omitTotal {
		payload["TotalCount"] = rawTotal
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(payload)
}

func scalingActivitiesUnitTestIDs(records []map[string]interface{}) ([]string, error) {
	ids := make([]string, 0, len(records))
	for _, record := range records {
		id, err := scalingActivityRecordID(record)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// TestUnitEssScalingActivitiesFilterByIDs verifies that an empty wanted list
// (an explicit empty ids configuration) keeps every record returned by the API.
func TestUnitEssScalingActivitiesFilterByIDs(t *testing.T) {
	records := []map[string]interface{}{
		{"ScalingActivityId": "asa-unit-1"},
		{"ScalingActivityId": "asa-unit-2"},
		{"ScalingActivityId": "asa-unit-3"},
	}

	kept, err := scalingActivitiesFilterByIDs(records, nil)
	if err != nil {
		t.Fatalf("empty filter returned an error: %s", err)
	}
	if len(kept) != len(records) {
		t.Fatalf("an empty wanted list kept %d records, want %d", len(kept), len(records))
	}

	filtered, err := scalingActivitiesFilterByIDs(records, []string{"asa-unit-3", "asa-unit-1"})
	if err != nil {
		t.Fatalf("id filter returned an error: %s", err)
	}
	ids, err := scalingActivitiesUnitTestIDs(filtered)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 || ids[0] != "asa-unit-1" || ids[1] != "asa-unit-3" {
		t.Fatalf("id filter kept %v, want [asa-unit-1 asa-unit-3]", ids)
	}

	unmatched, err := scalingActivitiesFilterByIDs(records, []string{"asa-unit-missing"})
	if err != nil {
		t.Fatalf("unmatched filter returned an error: %s", err)
	}
	if len(unmatched) != 0 {
		t.Fatalf("unmatched filter kept %d records, want 0", len(unmatched))
	}
}

// TestUnitEssScalingActivitiesPaginationSmallPageSize reads 1001 records with
// page_size=1: the page budget must follow TotalCount instead of a fixed 1000
// page cap so every page_size accepted by the schema can return all records.
func TestUnitEssScalingActivitiesPaginationSmallPageSize(t *testing.T) {
	const total = 1001
	var mutex sync.Mutex
	requests := 0
	essClient := scalingActivitiesUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
			return
		}
		if action := r.Form.Get("Action"); action != scalingActivitiesAction {
			t.Errorf("unexpected Action %q", action)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if pageSize := r.Form.Get("PageSize"); pageSize != "1" {
			t.Errorf("unexpected PageSize %q", pageSize)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var pageNumber int
		if _, err := fmt.Sscanf(r.Form.Get("PageNumber"), "%d", &pageNumber); err != nil {
			t.Errorf("invalid PageNumber %q: %s", r.Form.Get("PageNumber"), err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mutex.Lock()
		requests++
		mutex.Unlock()
		scalingActivitiesUnitTestPage(w, total, fmt.Sprintf("asa-unit-%04d", pageNumber))
	})

	records, err := scalingActivitiesDescribeAll(context.Background(), essClient, map[string]interface{}{
		"RegionId":       "cn-hangzhou",
		"ScalingGroupId": "asg-unit-test",
	}, 1, time.Now().Add(2*time.Minute))
	if err != nil {
		t.Fatalf("describing %d records with page_size=1 failed: %s", total, err)
	}
	if len(records) != total {
		t.Fatalf("collected %d records, want %d", len(records), total)
	}
	ids, err := scalingActivitiesUnitTestIDs(records)
	if err != nil {
		t.Fatal(err)
	}
	if ids[0] != "asa-unit-0001" || ids[len(ids)-1] != fmt.Sprintf("asa-unit-%04d", total) {
		t.Fatalf("collected ids span %q..%q, want asa-unit-0001..asa-unit-%04d", ids[0], ids[len(ids)-1], total)
	}
	mutex.Lock()
	defer mutex.Unlock()
	if requests != total {
		t.Fatalf("issued %d page requests, want %d", requests, total)
	}
}

// TestUnitEssScalingActivitiesPaginationRestartsOnDrift verifies that a
// TotalCount change between pages restarts the walk from page 1 and returns
// the consistent listing of the second walk.
func TestUnitEssScalingActivitiesPaginationRestartsOnDrift(t *testing.T) {
	var mutex sync.Mutex
	walk := 0
	pageSequence := make([]string, 0)
	essClient := scalingActivitiesUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
			return
		}
		page := r.Form.Get("PageNumber")
		mutex.Lock()
		defer mutex.Unlock()
		if page == "1" {
			walk++
		}
		pageSequence = append(pageSequence, page)
		switch {
		case walk == 1 && page == "1":
			scalingActivitiesUnitTestPage(w, 3, "asa-unit-a1", "asa-unit-a2")
		case walk == 1 && page == "2":
			// TotalCount drifts from 3 to 4 between the two pages.
			scalingActivitiesUnitTestPage(w, 4, "asa-unit-a3")
		case walk == 2 && page == "1":
			scalingActivitiesUnitTestPage(w, 4, "asa-unit-a1", "asa-unit-a2")
		case walk == 2 && page == "2":
			scalingActivitiesUnitTestPage(w, 4, "asa-unit-a3", "asa-unit-a4")
		default:
			t.Errorf("unexpected PageNumber %q in walk %d", page, walk)
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	records, err := scalingActivitiesDescribeAll(context.Background(), essClient, map[string]interface{}{
		"RegionId":       "cn-hangzhou",
		"ScalingGroupId": "asg-unit-test",
	}, 2, time.Now().Add(2*time.Minute))
	if err != nil {
		t.Fatalf("a TotalCount change should restart the walk, got error: %s", err)
	}
	ids, err := scalingActivitiesUnitTestIDs(records)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"asa-unit-a1", "asa-unit-a2", "asa-unit-a3", "asa-unit-a4"}
	if strings.Join(ids, ",") != strings.Join(want, ",") {
		t.Fatalf("collected %v, want %v", ids, want)
	}
	mutex.Lock()
	defer mutex.Unlock()
	if got := strings.Join(pageSequence, ","); got != "1,2,1,2" {
		t.Fatalf("requested pages %q, want %q", got, "1,2,1,2")
	}
	if walk != 2 {
		t.Fatalf("performed %d walks, want 2", walk)
	}
}

// TestUnitEssScalingActivitiesPaginationRestartsOnEmptyPage verifies that an
// empty page returned before TotalCount is reached restarts the walk instead of
// failing the read.
func TestUnitEssScalingActivitiesPaginationRestartsOnEmptyPage(t *testing.T) {
	var mutex sync.Mutex
	walk := 0
	essClient := scalingActivitiesUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
			return
		}
		page := r.Form.Get("PageNumber")
		mutex.Lock()
		defer mutex.Unlock()
		if page == "1" {
			walk++
		}
		switch {
		case walk == 1 && page == "1":
			scalingActivitiesUnitTestPage(w, 2, "asa-unit-b1")
		case walk == 1 && page == "2":
			scalingActivitiesUnitTestPage(w, 2)
		case walk == 2 && page == "1":
			scalingActivitiesUnitTestPage(w, 2, "asa-unit-b1")
		case walk == 2 && page == "2":
			scalingActivitiesUnitTestPage(w, 2, "asa-unit-b2")
		default:
			t.Errorf("unexpected PageNumber %q in walk %d", page, walk)
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	records, err := scalingActivitiesDescribeAll(context.Background(), essClient, map[string]interface{}{
		"RegionId":       "cn-hangzhou",
		"ScalingGroupId": "asg-unit-test",
	}, 2, time.Now().Add(2*time.Minute))
	if err != nil {
		t.Fatalf("an incomplete empty page should restart the walk, got error: %s", err)
	}
	ids, err := scalingActivitiesUnitTestIDs(records)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(ids, ",") != "asa-unit-b1,asa-unit-b2" {
		t.Fatalf("collected %v, want [asa-unit-b1 asa-unit-b2]", ids)
	}
	mutex.Lock()
	defer mutex.Unlock()
	if walk != 2 {
		t.Fatalf("performed %d walks, want 2", walk)
	}
}

// TestUnitEssScalingActivitiesPaginationRestartsOnRepeatedPage verifies that a
// page returning only already collected records restarts the walk instead of
// failing the read.
func TestUnitEssScalingActivitiesPaginationRestartsOnRepeatedPage(t *testing.T) {
	var mutex sync.Mutex
	walk := 0
	essClient := scalingActivitiesUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
			return
		}
		page := r.Form.Get("PageNumber")
		mutex.Lock()
		defer mutex.Unlock()
		if page == "1" {
			walk++
		}
		switch {
		case walk == 1 && page == "1":
			scalingActivitiesUnitTestPage(w, 2, "asa-unit-c1")
		case walk == 1 && page == "2":
			scalingActivitiesUnitTestPage(w, 2, "asa-unit-c1")
		case walk == 2 && page == "1":
			scalingActivitiesUnitTestPage(w, 2, "asa-unit-c1")
		case walk == 2 && page == "2":
			scalingActivitiesUnitTestPage(w, 2, "asa-unit-c2")
		default:
			t.Errorf("unexpected PageNumber %q in walk %d", page, walk)
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	records, err := scalingActivitiesDescribeAll(context.Background(), essClient, map[string]interface{}{
		"RegionId":       "cn-hangzhou",
		"ScalingGroupId": "asg-unit-test",
	}, 2, time.Now().Add(2*time.Minute))
	if err != nil {
		t.Fatalf("a repeated page should restart the walk, got error: %s", err)
	}
	ids, err := scalingActivitiesUnitTestIDs(records)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(ids, ",") != "asa-unit-c1,asa-unit-c2" {
		t.Fatalf("collected %v, want [asa-unit-c1 asa-unit-c2]", ids)
	}
	mutex.Lock()
	defer mutex.Unlock()
	if walk != 2 {
		t.Fatalf("performed %d walks, want 2", walk)
	}
}

// TestUnitEssScalingActivitiesPaginationBoundsRestarts verifies that a listing
// that never becomes consistent stops after the bounded number of walks.
func TestUnitEssScalingActivitiesPaginationBoundsRestarts(t *testing.T) {
	var mutex sync.Mutex
	requests := 0
	essClient := scalingActivitiesUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
			return
		}
		page := r.Form.Get("PageNumber")
		mutex.Lock()
		requests++
		mutex.Unlock()
		if page == "1" {
			scalingActivitiesUnitTestPage(w, 3, "asa-unit-d1", "asa-unit-d2")
			return
		}
		scalingActivitiesUnitTestPage(w, 4, "asa-unit-d3")
	})

	_, err := scalingActivitiesDescribeAll(context.Background(), essClient, map[string]interface{}{
		"RegionId":       "cn-hangzhou",
		"ScalingGroupId": "asg-unit-test",
	}, 2, time.Now().Add(2*time.Minute))
	if err == nil {
		t.Fatal("a listing that never stays consistent should fail after the bounded walks")
	}
	if !strings.Contains(err.Error(), fmt.Sprintf("across %d attempts", scalingActivitiesMaxWalkAttempts)) {
		t.Fatalf("error %q does not report the bounded attempts", err)
	}
	mutex.Lock()
	defer mutex.Unlock()
	if requests != scalingActivitiesMaxWalkAttempts*2 {
		t.Fatalf("issued %d page requests, want %d", requests, scalingActivitiesMaxWalkAttempts*2)
	}
}

// TestUnitEssScalingActivitiesPageTotalCountBoundaries verifies that a missing,
// nil, empty or blank TotalCount is reported as an unknown total instead of
// being rejected or turned into zero, while malformed and negative totals are
// still rejected and a real zero ends the walk as an empty result.
func TestUnitEssScalingActivitiesPageTotalCountBoundaries(t *testing.T) {
	records := map[string]interface{}{
		"ScalingActivities": map[string]interface{}{
			"ScalingActivity": []interface{}{
				map[string]interface{}{"ScalingActivityId": "asa-unit-1"},
				map[string]interface{}{"ScalingActivityId": "asa-unit-2"},
			},
		},
	}
	withTotal := func(total interface{}) map[string]interface{} {
		response := map[string]interface{}{"TotalCount": total}
		for key, value := range records {
			response[key] = value
		}
		return response
	}

	unknown := []struct {
		name     string
		response map[string]interface{}
	}{
		{name: "missing TotalCount", response: map[string]interface{}{"ScalingActivities": records["ScalingActivities"]}},
		{name: "nil TotalCount", response: withTotal(nil)},
		{name: "empty TotalCount", response: withTotal("")},
		{name: "blank TotalCount", response: withTotal("   ")},
	}
	for _, tc := range unknown {
		page, err := scalingActivityPage(tc.response)
		if err != nil {
			t.Fatalf("%s: scalingActivityPage returned an error: %s", tc.name, err)
		}
		if page.totalKnown {
			t.Errorf("%s: totalKnown = true, want false", tc.name)
		}
		if len(page.records) != 2 {
			t.Errorf("%s: parsed %d records, want 2", tc.name, len(page.records))
		}
	}

	rejected := []struct {
		name     string
		response map[string]interface{}
	}{
		{name: "non-numeric TotalCount", response: withTotal("abc")},
		{name: "negative TotalCount", response: withTotal(-1)},
		{name: "fractional TotalCount", response: withTotal(float64(1.5))},
		{name: "decimal json.Number TotalCount", response: withTotal(json.Number("1.5"))},
		{name: "overflow TotalCount", response: withTotal(float64(1e19))},
		{name: "overflow string TotalCount", response: withTotal("99999999999999999999")},
		{name: "missing ScalingActivities with known total", response: map[string]interface{}{"TotalCount": 2}},
		{name: "malformed ScalingActivities container", response: map[string]interface{}{"TotalCount": 2, "ScalingActivities": "oops"}},
		{name: "malformed ScalingActivity array", response: map[string]interface{}{
			"TotalCount":        2,
			"ScalingActivities": map[string]interface{}{"ScalingActivity": "oops"},
		}},
		{name: "malformed ScalingActivity element", response: map[string]interface{}{
			"TotalCount":        2,
			"ScalingActivities": map[string]interface{}{"ScalingActivity": []interface{}{"oops"}},
		}},
	}
	for _, tc := range rejected {
		if _, err := scalingActivityPage(tc.response); err == nil {
			t.Errorf("%s: scalingActivityPage returned no error", tc.name)
		}
	}

	// A malformed total must not be truncated into a smaller count that would
	// end the walk early.
	if _, err := scalingActivityPage(withTotal(float64(1.5))); err == nil || !strings.Contains(err.Error(), "not a valid count") {
		t.Errorf("fractional TotalCount returned %v, want a count error", err)
	}

	for _, total := range []interface{}{0, "0", float64(0)} {
		page, err := scalingActivityPage(map[string]interface{}{"TotalCount": total})
		if err != nil {
			t.Fatalf("true zero TotalCount %v returned an error: %s", total, err)
		}
		if !page.totalKnown || page.total != 0 || len(page.records) != 0 {
			t.Fatalf("true zero TotalCount %v returned %+v, want a known zero total and no records", total, page)
		}
	}

	for _, total := range []interface{}{2, "2", float64(2), json.Number("2")} {
		page, err := scalingActivityPage(withTotal(total))
		if err != nil {
			t.Fatalf("TotalCount %v returned an error: %s", total, err)
		}
		if !page.totalKnown || page.total != 2 || len(page.records) != 2 {
			t.Fatalf("TotalCount %v returned %+v, want a known total 2 and 2 records", total, page)
		}
	}
}

// TestUnitEssScalingActivitiesPaginationUnknownTotal walks a missing, null,
// empty and blank TotalCount across multiple pages: the walk must keep reading
// (not fail on page 1 and not treat the field as zero) and stop on a short
// page, returning every record.
func TestUnitEssScalingActivitiesPaginationUnknownTotal(t *testing.T) {
	cases := []struct {
		name      string
		rawTotal  interface{}
		omitTotal bool
	}{
		{name: "missing TotalCount", omitTotal: true},
		{name: "null TotalCount", rawTotal: nil},
		{name: "empty TotalCount", rawTotal: ""},
		{name: "blank TotalCount", rawTotal: "   "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var mutex sync.Mutex
			requests := 0
			essClient := scalingActivitiesUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("cannot parse the provider request: %s", err)
					return
				}
				page := r.Form.Get("PageNumber")
				mutex.Lock()
				requests++
				mutex.Unlock()
				switch page {
				case "1":
					scalingActivitiesUnitTestPageWithTotal(w, tc.rawTotal, tc.omitTotal, "asa-unit-u1", "asa-unit-u2")
				case "2":
					// A short page ends the walk when no total is announced.
					scalingActivitiesUnitTestPageWithTotal(w, tc.rawTotal, tc.omitTotal, "asa-unit-u3")
				default:
					t.Errorf("unexpected PageNumber %q", page)
					w.WriteHeader(http.StatusBadRequest)
				}
			})

			records, err := scalingActivitiesDescribeAll(context.Background(), essClient, map[string]interface{}{
				"RegionId":       "cn-hangzhou",
				"ScalingGroupId": "asg-unit-test",
			}, 2, time.Now().Add(2*time.Minute))
			if err != nil {
				t.Fatalf("describing with an unknown TotalCount failed: %s", err)
			}
			ids, err := scalingActivitiesUnitTestIDs(records)
			if err != nil {
				t.Fatal(err)
			}
			want := []string{"asa-unit-u1", "asa-unit-u2", "asa-unit-u3"}
			if strings.Join(ids, ",") != strings.Join(want, ",") {
				t.Fatalf("collected %v, want %v", ids, want)
			}
			mutex.Lock()
			defer mutex.Unlock()
			if requests != 2 {
				t.Fatalf("issued %d page requests, want 2", requests)
			}
		})
	}
}

// TestUnitEssScalingActivitiesPaginationUnknownTotalBounded verifies that a
// listing without TotalCount that never returns a short page is still bounded
// by the documented API window (50,000 records) instead of reading forever.
func TestUnitEssScalingActivitiesPaginationUnknownTotalBounded(t *testing.T) {
	const pageSize = 50
	wantPages := scalingActivitiesPageBudget(scalingActivitiesMaxRecords, pageSize)
	var mutex sync.Mutex
	requests := int64(0)
	essClient := scalingActivitiesUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
			return
		}
		if got := r.Form.Get("PageSize"); got != "50" {
			t.Errorf("unexpected PageSize %q", got)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var pageNumber int64
		if _, err := fmt.Sscanf(r.Form.Get("PageNumber"), "%d", &pageNumber); err != nil {
			t.Errorf("invalid PageNumber %q: %s", r.Form.Get("PageNumber"), err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mutex.Lock()
		requests++
		mutex.Unlock()
		ids := make([]string, 0, pageSize)
		for index := 0; index < pageSize; index++ {
			ids = append(ids, fmt.Sprintf("asa-unit-bounded-%d-%d", pageNumber, index))
		}
		scalingActivitiesUnitTestPageWithTotal(w, nil, true, ids...)
	})

	_, err := scalingActivitiesDescribeAll(context.Background(), essClient, map[string]interface{}{
		"RegionId":       "cn-hangzhou",
		"ScalingGroupId": "asg-unit-test",
	}, pageSize, time.Now().Add(2*time.Minute))
	if err == nil {
		t.Fatal("a listing without TotalCount and without a short page should be bounded")
	}
	if !strings.Contains(err.Error(), "TotalCount is unknown") {
		t.Fatalf("error %q does not report the unknown total bound", err)
	}
	mutex.Lock()
	defer mutex.Unlock()
	if requests != wantPages {
		t.Fatalf("issued %d page requests, want %d", requests, wantPages)
	}
}

// TestUnitEssScalingActivitiesDecodeInt64Boundaries verifies that absent and
// empty integer members decode to null instead of a real zero.
func TestUnitEssScalingActivitiesDecodeInt64Boundaries(t *testing.T) {
	for _, record := range []map[string]interface{}{
		{},
		{"Progress": nil},
		{"Progress": ""},
		{"Progress": "  "},
	} {
		value, err := scalingActivityDecodeInt64(record, "Progress")
		if err != nil {
			t.Fatalf("record %v returned an error: %s", record, err)
		}
		if !value.IsNull() {
			t.Fatalf("record %v decoded to %d, want null", record, value.ValueInt64())
		}
	}
	for _, record := range []map[string]interface{}{
		{"Progress": 5},
		{"Progress": float64(5)},
		{"Progress": float32(5)},
		{"Progress": int64(5)},
		{"Progress": int32(5)},
		{"Progress": "5"},
		{"Progress": json.Number("5")},
	} {
		value, err := scalingActivityDecodeInt64(record, "Progress")
		if err != nil {
			t.Fatalf("record %v returned an error: %s", record, err)
		}
		if value.IsNull() || value.ValueInt64() != 5 {
			t.Fatalf("record %v decoded to %v, want 5", record, value)
		}
	}
}

// TestUnitEssScalingActivitiesDecodeInt64RejectsNonIntegers verifies that the
// strict integer boundary rejects fractional, overflowing and malformed values
// instead of truncating them.
func TestUnitEssScalingActivitiesDecodeInt64RejectsNonIntegers(t *testing.T) {
	rejected := []interface{}{
		float64(5.9),
		float32(5.5),
		json.Number("5.5"),
		json.Number("1e3"),
		"5.5",
		"1e3",
		"abc",
		"99999999999999999999",
		float64(1e19),
		float64(-1e19),
		true,
		[]interface{}{5},
	}
	for _, raw := range rejected {
		if _, err := scalingActivityDecodeInt64(map[string]interface{}{"Progress": raw}, "Progress"); err == nil {
			t.Errorf("value %#v (%T) decoded without an error", raw, raw)
		}
	}
	for _, raw := range []interface{}{float64(0), json.Number("0"), int64(-7), "-7"} {
		value, err := scalingActivityDecodeInt64(map[string]interface{}{"Progress": raw}, "Progress")
		if err != nil {
			t.Fatalf("value %#v returned an error: %s", raw, err)
		}
		if value.IsNull() {
			t.Fatalf("value %#v decoded to null", raw)
		}
	}
}

// TestUnitEssScalingActivitiesObjectMapping pins every attribute of one
// fully-populated activity record, including the trigger source fields, the
// lifecycle hook context, the activity metadata, the instance refresh task ID
// and the nested error messages with their failed instance IDs.
func TestUnitEssScalingActivitiesObjectMapping(t *testing.T) {
	record := map[string]interface{}{
		"ScalingActivityId":     "asa-unit-full",
		"ScalingGroupId":        "asg-unit-full",
		"ScalingInstanceNumber": float64(3),
		"Progress":              float64(100),
		"StatusCode":            "Warning",
		"StatusMessage":         "3 ECS instances are added",
		"Description":           "Add 3 ECS instances",
		"Cause":                 "A user requests to execute scaling rule asr-unit",
		"StartTime":             "2026-12-20T01:02Z",
		"EndTime":               "2026-12-20T01:03Z",
		"TotalCapacity":         "3",
		"AttachedCapacity":      float64(0),
		"AutoCreatedCapacity":   "3",
		"CreatedCapacity":       json.Number("3"),
		"DestroyedCapacity":     float64(0),
		"StartedCapacity":       int64(0),
		"StoppedCapacity":       int32(0),
		"CreatedInstances": map[string]interface{}{
			"CreatedInstance": []interface{}{"i-unit-1", "i-unit-2"},
		},
		"DestroyedInstances": map[string]interface{}{
			"DestroyedInstance": []interface{}{},
		},
		"StartedInstances": map[string]interface{}{
			"StartedInstance": []interface{}{"i-unit-3"},
		},
		"StoppedInstances":  map[string]interface{}{},
		"ErrorCode":         "OperationDenied.NoStock",
		"ErrorMessage":      "The specified ECS resource is out of stock in this region.",
		"Detail":            "3 ECS instances are created.",
		"TriggerSourceType": "Cms",
		"TriggerSourceId":   "2346366580",
		"LifecycleHookContext": map[string]interface{}{
			"DisableLifecycleHook": true,
			"IgnoredLifecycleHookIds": map[string]interface{}{
				"IgnoredLifecycleHookId": []interface{}{"ash-unit-1", "ash-unit-2"},
			},
		},
		"ActivityMetadata":      `{"goatscaler.io/managed":"true"}`,
		"InstanceRefreshTaskId": "ir-unit-1",
		"ErrorMessages": map[string]interface{}{
			"ErrorMessages": []interface{}{
				map[string]interface{}{
					"Description": "Fail to create instances into scaling group.",
					"Code":        "OperationDenied.NoStock",
					"Message":     "The resource is out of stock in the specified zone.",
					"FailedInstanceIds": map[string]interface{}{
						"FailedInstanceIds": []interface{}{"i-unit-failed-1", "i-unit-failed-2"},
					},
				},
				map[string]interface{}{
					"Code": "OperationDenied.NoStock",
				},
			},
		},
	}

	object, err := scalingActivityObject(record)
	if err != nil {
		t.Fatalf("scalingActivityObject returned an error: %s", err)
	}
	attributes := object.Attributes()
	stringValues := map[string]string{
		"scaling_activity_id":      "asa-unit-full",
		"scaling_group_id":         "asg-unit-full",
		"status":                   "Warning",
		"status_message":           "3 ECS instances are added",
		"description":              "Add 3 ECS instances",
		"cause":                    "A user requests to execute scaling rule asr-unit",
		"start_time":               "2026-12-20T01:02Z",
		"end_time":                 "2026-12-20T01:03Z",
		"total_capacity":           "3",
		"attached_capacity":        "0",
		"auto_created_capacity":    "3",
		"error_code":               "OperationDenied.NoStock",
		"error_message":            "The specified ECS resource is out of stock in this region.",
		"detail":                   "3 ECS instances are created.",
		"trigger_source_type":      "Cms",
		"trigger_source_id":        "2346366580",
		"activity_metadata":        `{"goatscaler.io/managed":"true"}`,
		"instance_refresh_task_id": "ir-unit-1",
	}
	for key, want := range stringValues {
		value, ok := attributes[key].(types.String)
		if !ok {
			t.Errorf("attribute %q is %T, want types.String", key, attributes[key])
			continue
		}
		if value.IsNull() || value.ValueString() != want {
			t.Errorf("attribute %q = %v, want %q", key, value, want)
		}
	}
	intValues := map[string]int64{
		"scaling_instance_number": 3,
		"progress":                100,
		"created_capacity":        3,
		"destroyed_capacity":      0,
		"started_capacity":        0,
		"stopped_capacity":        0,
	}
	for key, want := range intValues {
		value, ok := attributes[key].(types.Int64)
		if !ok {
			t.Errorf("attribute %q is %T, want types.Int64", key, attributes[key])
			continue
		}
		if value.IsNull() || value.ValueInt64() != want {
			t.Errorf("attribute %q = %v, want %d", key, value, want)
		}
	}
	listValues := map[string][]string{
		"created_instances":   {"i-unit-1", "i-unit-2"},
		"destroyed_instances": {},
		"started_instances":   {"i-unit-3"},
	}
	for key, want := range listValues {
		got := scalingActivityUnitTestStringList(t, key, attributes[key])
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("attribute %q = %v, want %v", key, got, want)
		}
	}
	stopped, ok := attributes["stopped_instances"].(types.List)
	if !ok || !stopped.IsNull() {
		t.Errorf("attribute stopped_instances = %v, want a null list for the missing member", attributes["stopped_instances"])
	}

	lifecycleHookContext, ok := attributes["lifecycle_hook_context"].(types.Object)
	if !ok {
		t.Fatalf("lifecycle_hook_context is %T, want types.Object", attributes["lifecycle_hook_context"])
	}
	hookAttributes := lifecycleHookContext.Attributes()
	disableLifecycleHook, ok := hookAttributes["disable_lifecycle_hook"].(types.Bool)
	if !ok || disableLifecycleHook.IsNull() || !disableLifecycleHook.ValueBool() {
		t.Errorf("lifecycle_hook_context.disable_lifecycle_hook = %v, want true", hookAttributes["disable_lifecycle_hook"])
	}
	ignoredHooks := scalingActivityUnitTestStringList(t, "lifecycle_hook_context.ignored_lifecycle_hook_ids", hookAttributes["ignored_lifecycle_hook_ids"])
	if strings.Join(ignoredHooks, ",") != "ash-unit-1,ash-unit-2" {
		t.Errorf("lifecycle_hook_context.ignored_lifecycle_hook_ids = %v, want [ash-unit-1 ash-unit-2]", ignoredHooks)
	}

	errorMessages, ok := attributes["error_messages"].(types.List)
	if !ok {
		t.Fatalf("error_messages is %T, want types.List", attributes["error_messages"])
	}
	elements := errorMessages.Elements()
	if len(elements) != 2 {
		t.Fatalf("error_messages holds %d elements, want 2", len(elements))
	}
	first, ok := elements[0].(types.Object)
	if !ok {
		t.Fatalf("error_messages.0 is %T, want types.Object", elements[0])
	}
	firstAttributes := first.Attributes()
	for key, want := range map[string]string{
		"code":        "OperationDenied.NoStock",
		"message":     "The resource is out of stock in the specified zone.",
		"description": "Fail to create instances into scaling group.",
	} {
		value, ok := firstAttributes[key].(types.String)
		if !ok || value.IsNull() || value.ValueString() != want {
			t.Errorf("error_messages.0.%s = %v, want %q", key, firstAttributes[key], want)
		}
	}
	failedIds := scalingActivityUnitTestStringList(t, "error_messages.0.failed_instance_ids", firstAttributes["failed_instance_ids"])
	if strings.Join(failedIds, ",") != "i-unit-failed-1,i-unit-failed-2" {
		t.Errorf("error_messages.0.failed_instance_ids = %v, want [i-unit-failed-1 i-unit-failed-2]", failedIds)
	}
	second, ok := elements[1].(types.Object)
	if !ok {
		t.Fatalf("error_messages.1 is %T, want types.Object", elements[1])
	}
	secondAttributes := second.Attributes()
	if code, ok := secondAttributes["code"].(types.String); !ok || code.IsNull() || code.ValueString() != "OperationDenied.NoStock" {
		t.Errorf("error_messages.1.code = %v, want OperationDenied.NoStock", secondAttributes["code"])
	}
	for _, key := range []string{"message", "description"} {
		value, ok := secondAttributes[key].(types.String)
		if !ok || !value.IsNull() {
			t.Errorf("error_messages.1.%s = %v, want null for the omitted member", key, secondAttributes[key])
		}
	}
	if failed, ok := secondAttributes["failed_instance_ids"].(types.List); !ok || !failed.IsNull() {
		t.Errorf("error_messages.1.failed_instance_ids = %v, want a null list", secondAttributes["failed_instance_ids"])
	}
}

// TestUnitEssScalingActivitiesObjectNullsAndEmptyLists verifies the legal null
// and empty encodings of the optional members and nested structures.
func TestUnitEssScalingActivitiesObjectNullsAndEmptyLists(t *testing.T) {
	object, err := scalingActivityObject(map[string]interface{}{
		"ScalingActivityId": "asa-unit-null",
		"LifecycleHookContext": map[string]interface{}{
			"DisableLifecycleHook": "false",
			"IgnoredLifecycleHookIds": map[string]interface{}{
				"IgnoredLifecycleHookId": []interface{}{},
			},
		},
		"ErrorMessages": map[string]interface{}{
			"ErrorMessages": []interface{}{},
		},
	})
	if err != nil {
		t.Fatalf("scalingActivityObject returned an error: %s", err)
	}
	attributes := object.Attributes()
	for _, key := range []string{
		"trigger_source_type", "trigger_source_id", "activity_metadata", "instance_refresh_task_id",
		"status", "error_code", "total_capacity", "created_instances",
	} {
		if attributes[key] == nil || !attributes[key].IsNull() {
			t.Errorf("attribute %q = %v, want null for an omitted member", key, attributes[key])
		}
	}
	lifecycleHookContext, ok := attributes["lifecycle_hook_context"].(types.Object)
	if !ok || lifecycleHookContext.IsNull() {
		t.Fatalf("lifecycle_hook_context = %v, want a present object", attributes["lifecycle_hook_context"])
	}
	hookAttributes := lifecycleHookContext.Attributes()
	if disable, ok := hookAttributes["disable_lifecycle_hook"].(types.Bool); !ok || disable.IsNull() || disable.ValueBool() {
		t.Errorf("lifecycle_hook_context.disable_lifecycle_hook = %v, want false from the string form", hookAttributes["disable_lifecycle_hook"])
	}
	ignored := scalingActivityUnitTestStringList(t, "lifecycle_hook_context.ignored_lifecycle_hook_ids", hookAttributes["ignored_lifecycle_hook_ids"])
	if len(ignored) != 0 {
		t.Errorf("lifecycle_hook_context.ignored_lifecycle_hook_ids = %v, want an empty list", ignored)
	}
	errorMessages, ok := attributes["error_messages"].(types.List)
	if !ok || errorMessages.IsNull() || len(errorMessages.Elements()) != 0 {
		t.Errorf("error_messages = %v, want an empty non-null list", attributes["error_messages"])
	}
}

// TestUnitEssScalingActivitiesReadRejectsEmptyIdsWithoutGroup drives the real
// Read path with ids = [] and no scaling_group_id: it must return the dedicated
// configuration error and must not issue any cloud request.
func TestUnitEssScalingActivitiesReadRejectsEmptyIdsWithoutGroup(t *testing.T) {
	resp, state, requests := scalingActivitiesReadViaStub(context.Background(), t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}, map[string]interface{}{
		"ids": []tftypes.Value{},
	})
	if state != nil {
		t.Fatalf("Read must fail for an empty ids list without scaling_group_id, got state %+v", state)
	}
	if !resp.Diagnostics.HasError() {
		t.Fatal("Read returned no diagnostics for an empty ids list without scaling_group_id")
	}
	messages := ""
	for _, item := range resp.Diagnostics.Errors() {
		messages += item.Summary() + ": " + item.Detail() + "\n"
	}
	if !strings.Contains(messages, "an empty `ids` list cannot be used without `scaling_group_id`") {
		t.Fatalf("diagnostics %q do not carry the dedicated empty ids error", messages)
	}
	if *requests != 0 {
		t.Fatalf("issued %d cloud requests, want 0", *requests)
	}
}

// TestUnitEssScalingActivitiesReadFullObject drives the real Read path against
// a stub endpoint returning one fully-populated activity and checks the state
// that is written for the new nested members.
func TestUnitEssScalingActivitiesReadFullObject(t *testing.T) {
	var mutex sync.Mutex
	requests := 0
	resp, state, _ := scalingActivitiesReadViaStub(context.Background(), t, func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		requests++
		mutex.Unlock()
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
  "TotalCount": 1,
  "ScalingActivities": {
    "ScalingActivity": [
      {
        "ScalingActivityId": "asa-unit-read",
        "ScalingGroupId": "asg-unit-read",
        "ScalingInstanceNumber": 2,
        "Progress": 100,
        "StatusCode": "Successful",
        "StatusMessage": "2 ECS instances are added",
        "Description": "Add 2 ECS instances",
        "Cause": "A user requests to execute scaling rule",
        "StartTime": "2026-12-20T01:02Z",
        "EndTime": "2026-12-20T01:03Z",
        "TotalCapacity": "2",
        "AttachedCapacity": "2",
        "AutoCreatedCapacity": "0",
        "CreatedCapacity": 0,
        "DestroyedCapacity": 0,
        "StartedCapacity": 0,
        "StoppedCapacity": 0,
        "CreatedInstances": {"CreatedInstance": []},
        "DestroyedInstances": {"DestroyedInstance": []},
        "StartedInstances": {"StartedInstance": []},
        "StoppedInstances": {"StoppedInstance": []},
        "ErrorCode": "",
        "ErrorMessage": "",
        "Detail": "2 ECS instances are attached.",
        "TriggerSourceType": "Api",
        "TriggerSourceId": "2346366580",
        "LifecycleHookContext": {
          "DisableLifecycleHook": false,
          "IgnoredLifecycleHookIds": {"IgnoredLifecycleHookId": []}
        },
        "ActivityMetadata": "{\"source\":\"unit\"}",
        "InstanceRefreshTaskId": "ir-unit-read",
        "ErrorMessages": {"ErrorMessages": []}
      }
    ]
  }
}`))
	}, map[string]interface{}{
		"scaling_group_id": "asg-unit-read",
	})

	if state == nil {
		t.Fatalf("Read failed: %+v", resp.Diagnostics)
	}
	if state.TotalCount.ValueInt64() != 1 {
		t.Fatalf("total_count = %d, want 1", state.TotalCount.ValueInt64())
	}
	elements := state.Activities.Elements()
	if len(elements) != 1 {
		t.Fatalf("activities holds %d elements, want 1", len(elements))
	}
	activity, ok := elements[0].(types.Object)
	if !ok {
		t.Fatalf("activities.0 is %T, want types.Object", elements[0])
	}
	attributes := activity.Attributes()
	if value, ok := attributes["trigger_source_type"].(types.String); !ok || value.ValueString() != "Api" {
		t.Errorf("trigger_source_type = %v, want Api", attributes["trigger_source_type"])
	}
	if value, ok := attributes["trigger_source_id"].(types.String); !ok || value.ValueString() != "2346366580" {
		t.Errorf("trigger_source_id = %v, want 2346366580", attributes["trigger_source_id"])
	}
	if value, ok := attributes["activity_metadata"].(types.String); !ok || value.ValueString() != `{"source":"unit"}` {
		t.Errorf("activity_metadata = %v, want the JSON string", attributes["activity_metadata"])
	}
	if value, ok := attributes["instance_refresh_task_id"].(types.String); !ok || value.ValueString() != "ir-unit-read" {
		t.Errorf("instance_refresh_task_id = %v, want ir-unit-read", attributes["instance_refresh_task_id"])
	}
	hookContext, ok := attributes["lifecycle_hook_context"].(types.Object)
	if !ok || hookContext.IsNull() {
		t.Fatalf("lifecycle_hook_context = %v, want a present object", attributes["lifecycle_hook_context"])
	}
	if disable, ok := hookContext.Attributes()["disable_lifecycle_hook"].(types.Bool); !ok || disable.IsNull() || disable.ValueBool() {
		t.Errorf("disable_lifecycle_hook = %v, want false", hookContext.Attributes()["disable_lifecycle_hook"])
	}
	errorMessages, ok := attributes["error_messages"].(types.List)
	if !ok || errorMessages.IsNull() || len(errorMessages.Elements()) != 0 {
		t.Errorf("error_messages = %v, want an empty non-null list", attributes["error_messages"])
	}
	mutex.Lock()
	defer mutex.Unlock()
	if requests != 1 {
		t.Fatalf("issued %d cloud requests, want 1", requests)
	}
}

// scalingActivitiesReadViaStub configures the data source with a stub client
// and runs Read on a config object built from the real schema, so the
// production Read path decides the diagnostics and the state.
func scalingActivitiesReadViaStub(ctx context.Context, t *testing.T, handler http.HandlerFunc, config map[string]interface{}) (*datasource.ReadResponse, *scalingActivitiesModel, *int) {
	t.Helper()
	requests := 0
	var mutex sync.Mutex
	essClient := scalingActivitiesUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		requests++
		mutex.Unlock()
		handler(w, r)
	})
	ds := NewScalingActivitiesDataSource()
	configurable, ok := ds.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatal("the scaling activities data source does not support Configure")
	}
	var cresp datasource.ConfigureResponse
	configurable.Configure(ctx, datasource.ConfigureRequest{ProviderData: essClient}, &cresp)
	if cresp.Diagnostics.HasError() {
		t.Fatalf("Configure diagnostics: %+v", cresp.Diagnostics)
	}
	var sresp datasource.SchemaResponse
	ds.Schema(ctx, datasource.SchemaRequest{}, &sresp)
	if sresp.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %+v", sresp.Diagnostics)
	}
	objType, ok := sresp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected data source schema type %T", sresp.Schema.Type().TerraformType(ctx))
	}
	raw := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		raw[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range config {
		attrType, ok := objType.AttributeTypes[name]
		if !ok {
			t.Fatalf("config attribute %q is not in the schema", name)
		}
		raw[name] = tftypes.NewValue(attrType, value)
	}
	resp := &datasource.ReadResponse{
		State: tfsdk.State{
			Schema: sresp.Schema,
			Raw:    tftypes.NewValue(objType, nil),
		},
	}
	ds.Read(ctx, datasource.ReadRequest{
		Config: tfsdk.Config{Schema: sresp.Schema, Raw: tftypes.NewValue(objType, raw)},
	}, resp)
	if resp.Diagnostics.HasError() {
		return resp, nil, &requests
	}
	var model scalingActivitiesModel
	if diags := resp.State.Get(ctx, &model); diags.HasError() {
		t.Fatalf("state decode diagnostics: %+v", diags)
	}
	return resp, &model, &requests
}

func scalingActivityUnitTestStringList(t *testing.T, key string, value attr.Value) []string {
	t.Helper()
	list, ok := value.(types.List)
	if !ok {
		t.Fatalf("%s is %T, want types.List", key, value)
	}
	if list.IsNull() {
		t.Fatalf("%s is null, want a list", key)
	}
	values := make([]string, 0, len(list.Elements()))
	for index, element := range list.Elements() {
		item, ok := element.(types.String)
		if !ok {
			t.Fatalf("%s[%d] is %T, want types.String", key, index, element)
		}
		values = append(values, item.ValueString())
	}
	return values
}

// TestUnitEssScalingActivitiesPaginationRejectsOverflow verifies that a known
// TotalCount is an exact bound: a page whose records make the collected set
// larger than the announced total is inconsistent and must restart the walk
// instead of being written as a successful result.
func TestUnitEssScalingActivitiesPaginationRejectsOverflow(t *testing.T) {
	var mutex sync.Mutex
	walks := 0
	requests := 0
	essClient := scalingActivitiesUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
			return
		}
		mutex.Lock()
		defer mutex.Unlock()
		if r.Form.Get("PageNumber") == "1" {
			walks++
		}
		requests++
		// TotalCount 1 while the page carries two distinct activities.
		scalingActivitiesUnitTestPage(w, 1, "asa-unit-o1", "asa-unit-o2")
	})

	records, err := scalingActivitiesDescribeAll(context.Background(), essClient, map[string]interface{}{
		"RegionId":       "cn-hangzhou",
		"ScalingGroupId": "asg-unit-test",
	}, 2, time.Now().Add(2*time.Minute))
	if err == nil {
		t.Fatal("an overflowing page must not return a successful listing")
	}
	if records != nil {
		t.Fatalf("returned %d partial records on failure, want none", len(records))
	}
	if !strings.Contains(err.Error(), "exceed TotalCount") {
		t.Fatalf("error %q does not report the TotalCount overflow", err)
	}
	mutex.Lock()
	defer mutex.Unlock()
	if walks != scalingActivitiesMaxWalkAttempts {
		t.Fatalf("performed %d walks, want the bounded %d", walks, scalingActivitiesMaxWalkAttempts)
	}
	if requests != scalingActivitiesMaxWalkAttempts {
		t.Fatalf("issued %d page requests, want %d", requests, scalingActivitiesMaxWalkAttempts)
	}
}

// TestUnitEssScalingActivitiesPaginationRejectsNonEmptyZeroTotal verifies that
// a real zero TotalCount combined with a non-empty activity array is not read
// as a successful one-record result.
func TestUnitEssScalingActivitiesPaginationRejectsNonEmptyZeroTotal(t *testing.T) {
	var mutex sync.Mutex
	walks := 0
	essClient := scalingActivitiesUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
			return
		}
		mutex.Lock()
		defer mutex.Unlock()
		if r.Form.Get("PageNumber") == "1" {
			walks++
		}
		scalingActivitiesUnitTestPage(w, 0, "asa-unit-z1")
	})

	records, err := scalingActivitiesDescribeAll(context.Background(), essClient, map[string]interface{}{
		"RegionId":       "cn-hangzhou",
		"ScalingGroupId": "asg-unit-test",
	}, 2, time.Now().Add(2*time.Minute))
	if err == nil {
		t.Fatal("a zero TotalCount with a non-empty record page must not return success")
	}
	if records != nil {
		t.Fatalf("returned %d partial records on failure, want none", len(records))
	}
	if !strings.Contains(err.Error(), "exceed TotalCount") {
		t.Fatalf("error %q does not report the inconsistent zero total", err)
	}
	mutex.Lock()
	defer mutex.Unlock()
	if walks != scalingActivitiesMaxWalkAttempts {
		t.Fatalf("performed %d walks, want %d", walks, scalingActivitiesMaxWalkAttempts)
	}
}

// TestUnitEssScalingActivitiesPaginationUnknownToKnownSmallerTotal verifies
// that an unknown-to-known transition whose announced TotalCount is smaller
// than the records already collected on earlier pages is treated as an
// inconsistent listing, even when the newly known page is empty.
func TestUnitEssScalingActivitiesPaginationUnknownToKnownSmallerTotal(t *testing.T) {
	var mutex sync.Mutex
	walks := 0
	requests := 0
	essClient := scalingActivitiesUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("cannot parse the provider request: %s", err)
			return
		}
		mutex.Lock()
		defer mutex.Unlock()
		if r.Form.Get("PageNumber") == "1" {
			walks++
		}
		requests++
		switch r.Form.Get("PageNumber") {
		case "1":
			// Page 1 carries no TotalCount at all and fills the page size.
			scalingActivitiesUnitTestPageWithTotal(w, nil, true, "asa-unit-k1", "asa-unit-k2")
		case "2":
			// Page 2 announces a total smaller than the two collected records
			// and returns no activity.
			scalingActivitiesUnitTestPageWithTotal(w, 1, false)
		default:
			t.Errorf("unexpected PageNumber %q", r.Form.Get("PageNumber"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	records, err := scalingActivitiesDescribeAll(context.Background(), essClient, map[string]interface{}{
		"RegionId":       "cn-hangzhou",
		"ScalingGroupId": "asg-unit-test",
	}, 2, time.Now().Add(2*time.Minute))
	if err == nil {
		t.Fatal("an unknown-to-known TotalCount smaller than the collected records must not return success")
	}
	if records != nil {
		t.Fatalf("returned %d partial records on failure, want none", len(records))
	}
	if !strings.Contains(err.Error(), "smaller than") {
		t.Fatalf("error %q does not report the smaller announced total", err)
	}
	mutex.Lock()
	defer mutex.Unlock()
	if walks != scalingActivitiesMaxWalkAttempts {
		t.Fatalf("performed %d walks, want %d", walks, scalingActivitiesMaxWalkAttempts)
	}
	if requests != scalingActivitiesMaxWalkAttempts*2 {
		t.Fatalf("issued %d page requests, want %d", requests, scalingActivitiesMaxWalkAttempts*2)
	}
}
