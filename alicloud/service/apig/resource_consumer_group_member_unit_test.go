package apig

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const (
	membershipTestGroupPath = "/v1/consumer-groups/g-test"
	membershipTestListPath  = membershipTestGroupPath + "/consumers"
	membershipTestID        = "g-test/c-test"
)

func TestUnitAliCloudApigConsumerGroupMemberRefreshRequiresAuthoritativeAbsence(t *testing.T) {
	for _, test := range []struct {
		name     string
		status   int
		body     string
		wantID   string
		wantDiag bool
	}{
		{name: "parent-not-found", status: http.StatusNotFound, body: `{"Code":"ResourceNotFound.ConsumerGroup","RequestId":"fixture-parent","data":{"consumerGroupId":"g-test"}}`},
		{name: "observed-parent-404", status: http.StatusNotFound, body: `{"code":"NotFound.ConsumerGroupNotFound","requestId":"fixture-observed-parent","success":false}`},
		{name: "observed-parent-404-wrong-parent", status: http.StatusNotFound, body: `{"code":"NotFound.ConsumerGroupNotFound","requestId":"fixture-observed-parent","success":false,"data":{"consumerGroupId":"g-other"}}`, wantID: membershipTestID, wantDiag: true},
		{name: "child-not-found", status: http.StatusNotFound, body: `{"Code":"ResourceNotFound.Consumer","RequestId":"fixture-child"}`, wantID: membershipTestID, wantDiag: true},
		{name: "unscoped-not-found", status: http.StatusNotFound, body: `{"Code":"ResourceNotFound","RequestId":"fixture-generic"}`, wantID: membershipTestID, wantDiag: true},
		{name: "business-error-wrong-parent", status: http.StatusOK, body: `{"code":"ResourceNotFound.ConsumerGroup","data":{"consumerGroupId":"g-other"}}`, wantID: membershipTestID, wantDiag: true},
		{name: "http-error-wrong-parent", status: http.StatusNotFound, body: `{"Code":"ResourceNotFound.ConsumerGroup","RequestId":"fixture-parent","data":{"consumerGroupId":"g-other"}}`, wantID: membershipTestID, wantDiag: true},
		{name: "database-not-found", status: http.StatusNotFound, body: `{"Code":"DatabaseError.RecordNotFound","RequestId":"fixture-generic"}`, wantID: membershipTestID, wantDiag: true},
		{name: "http-error-contradictory-status", status: http.StatusNotFound, body: `{"Code":"ResourceNotFound.ConsumerGroup","RequestId":"fixture-parent","Success":true,"data":{"consumerGroupId":"g-test"}}`, wantID: membershipTestID, wantDiag: true},
		{name: "conflicting-error-codes", status: http.StatusOK, body: `{"Code":"ResourceNotFound.ConsumerGroup","code":"Forbidden.FixtureRead","data":{"consumerGroupId":"g-test"}}`, wantID: membershipTestID, wantDiag: true},
		{name: "contradictory-status", status: http.StatusOK, body: `{"Code":"ResourceNotFound.ConsumerGroup","Success":true,"data":{"consumerGroupId":"g-test"}}`, wantID: membershipTestID, wantDiag: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := newPluginAttachmentUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
				if isTestMembershipGroupRequest(req) && test.wantID != "" {
					writeMembershipResponse(w, map[string]interface{}{"consumerGroupId": "g-test"})
					return
				}
				page, _, list := testMembershipListPagination(req)
				if !isTestMembershipGroupRequest(req) && (!list || page != 1) {
					t.Errorf("wrong membership refresh request: %s %s", req.Method, req.URL.RequestURI())
					http.Error(w, "wrong route", http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(test.status)
				_, _ = w.Write([]byte(test.body))
			})
			present, err := consumerGroupMemberExists(t.Context(), client, "g-test", "c-test")
			if present || (err != nil) != test.wantDiag || (test.wantID != "" && err == nil) {
				t.Fatalf("present=%t err=%v; want diagnostic=%t", present, err, test.wantDiag)
			}

		})
	}
}

func TestUnitAliCloudApigConsumerGroupMemberRemovalRequiresConfirmedAbsence(t *testing.T) {
	for _, test := range []struct {
		name         string
		receipt      string
		removed      bool
		readDenied   bool
		cancelOnRead bool
		paginated    bool
	}{
		{name: "confirmed-absence", receipt: "successConsumerIds", removed: true},
		{name: "accepted-but-still-present", receipt: "successConsumerIds"},
		{name: "skipped-but-still-present", receipt: "skippedConsumerIds"},
		{name: "target-visible-on-second-page", receipt: "successConsumerIds", paginated: true},
		{name: "read-forbidden", receipt: "successConsumerIds", removed: true, readDenied: true},
		{name: "cancel-during-read", receipt: "successConsumerIds", removed: true, cancelOnRead: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			transportCanceled := make(chan bool, 1)

			var mu sync.Mutex
			members := map[string]bool{"c-test": true, "c-other": true}
			writes := 0
			readAfterRemoval := map[int]bool{}
			client := newPluginAttachmentUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
				if req.Method == http.MethodPost && req.URL.Path == membershipTestListPath+"/batch-remove" {
					var body struct {
						ConsumerIDs []string `json:"consumerIds"`
					}
					if err := json.NewDecoder(req.Body).Decode(&body); err != nil || len(body.ConsumerIDs) != 1 || body.ConsumerIDs[0] != "c-test" {
						t.Errorf("removal must name only c-test, got %v (decode error %v)", body.ConsumerIDs, err)
						http.Error(w, "wrong consumer scope", http.StatusBadRequest)
						return
					}
					mu.Lock()
					writes++
					if test.removed {
						delete(members, body.ConsumerIDs[0])
					}
					mu.Unlock()
					writeMembershipResponse(w, map[string]interface{}{test.receipt: []string{"c-test"}})
					return
				}
				if isTestMembershipGroupRequest(req) {
					writeMembershipResponse(w, map[string]interface{}{"consumerGroupId": "g-test"})
					return
				}
				page, size, list := testMembershipListPagination(req)
				if !list {
					t.Errorf("wrong membership removal request: %s %s", req.Method, req.URL.RequestURI())
					http.Error(w, "wrong route", http.StatusBadRequest)
					return
				}
				mu.Lock()
				afterRemoval := writes > 0
				if afterRemoval {
					if page > 1 && !readAfterRemoval[page-1] {
						t.Errorf("removal read page %d without reading the preceding page", page)
					}
					readAfterRemoval[page] = true
				}
				items := make([]map[string]string, 0, len(members))
				for _, consumer := range []string{"c-other", "c-test"} {
					if members[consumer] {
						items = append(items, map[string]string{"consumerId": consumer})
					}
				}
				mu.Unlock()

				if afterRemoval && test.cancelOnRead {
					cancel()
					canceled := false
					select {
					case <-req.Context().Done():
						canceled = true
					case <-time.After(time.Second):
					}
					select {
					case transportCanceled <- canceled:
					default:
					}
					return
				}
				if afterRemoval && test.readDenied {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusForbidden)
					_, _ = w.Write([]byte(`{"Code":"Forbidden.FixtureRead","RequestId":"fixture-read-denied"}`))
					return
				}
				total := len(items)
				if afterRemoval && test.paginated {
					size = 1
				}
				if page > total || page > 1 && size >= total {
					items = items[:0]
				} else if size == 1 {
					items = items[page-1 : page]
				}
				writeMembershipResponse(w, map[string]interface{}{"items": items, "totalSize": total, "pageNumber": page, "pageSize": size})
			})

			_, err := changeConsumerGroupMember(ctx, client, membershipTestID, false)
			mu.Lock()
			writeCount := writes
			readFirstPage, readSecondPage := readAfterRemoval[1], readAfterRemoval[2]
			preservedOtherMember := members["c-other"]
			mu.Unlock()

			wantDiag := !test.removed || test.readDenied || test.cancelOnRead
			if (err != nil) != wantDiag {
				t.Errorf("remove error = %v; want error = %t", err, wantDiag)
			}
			if writeCount != 1 || !readFirstPage || !preservedOtherMember {
				t.Errorf("want one scoped write, post-removal first-page read, and retained c-other; got writes=%d, first page=%t, c-other=%t", writeCount, readFirstPage, preservedOtherMember)
			}
			if test.paginated && !readSecondPage {
				t.Error("target remains on page 2, but removal did not verify that page")
			}
			if test.cancelOnRead && readFirstPage {
				select {
				case canceled := <-transportCanceled:
					if !canceled {
						t.Error("caller cancellation did not terminate the read transport")
					}
				case <-time.After(time.Second):
					t.Error("read transport did not complete after cancellation")
				}
			}
		})
	}
}

func isTestMembershipGroupRequest(req *http.Request) bool {
	return req.Method == http.MethodGet && req.URL.Path == membershipTestGroupPath && req.URL.RawQuery == ""
}

func testMembershipListPagination(req *http.Request) (page, size int, valid bool) {
	if req.Method != http.MethodGet || req.URL.Path != membershipTestListPath {
		return 0, 0, false
	}
	page, size = 1, 10
	for key, values := range req.URL.Query() {
		if len(values) != 1 {
			return 0, 0, false
		}
		number, err := strconv.Atoi(values[0])
		if err != nil || number < 1 {
			return 0, 0, false
		}
		switch key {
		case "pageNumber":
			page = number
		case "pageSize":
			size = number
		default:
			return 0, 0, false
		}
	}
	return page, size, true
}

func writeMembershipResponse(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"code": "Ok", "data": data})
}

func TestUnitAliCloudApigConsumerGroupMemberImportID(t *testing.T) {
	for _, id := range []string{"", "/", "g/", "../cs-a", "csg-a/cs-a/other", "csg-a/..", "g /c", "g/%2f", "csg-a/cs-b"} {
		_, _, ok := splitConsumerGroupMemberID(id)
		if ok != (id == "csg-a/cs-b") {
			t.Errorf("unexpected import result for %q", id)
		}
	}
}

func TestUnitAliCloudApigConsumerGroupMemberCreate(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		result                  string
		visible, accepted, fail bool
	}{
		{"confirmed", "successConsumerIds", true, true, false},
		{"unconfirmed", "successConsumerIds", false, true, true},
		{"already present", "skippedConsumerIds", true, true, false},
		{"failed", "failedConsumerIds", true, false, true},
		{"unrelated", "unrelated", true, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var writes atomic.Int32
			client := newPluginAttachmentUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
				switch req.Method {
				case http.MethodPost:
					writes.Add(1)
					var body struct {
						ConsumerIDs []string `json:"consumerIds"`
					}
					if req.URL.Path != membershipTestListPath+"/batch-add" || json.NewDecoder(req.Body).Decode(&body) != nil || len(body.ConsumerIDs) != 1 || body.ConsumerIDs[0] != "c-test" {
						t.Error("unexpected membership add request")
					}
					writeMembershipResponse(w, map[string]interface{}{tc.result: []string{"c-test"}})
				case http.MethodGet:
					items := []map[string]string{}
					if tc.visible {
						items = append(items, map[string]string{"consumerId": "c-test"})
					}
					writeMembershipResponse(w, map[string]interface{}{"items": items, "pageNumber": 1, "totalSize": len(items)})
				default:
					t.Errorf("unexpected method %s", req.Method)
				}
			})
			accepted, err := changeConsumerGroupMember(t.Context(), client, membershipTestID, true)
			if writes.Load() != 1 || accepted != tc.accepted || (err != nil) != tc.fail {
				t.Fatalf("writes=%d accepted=%v err=%v", writes.Load(), accepted, err)
			}
		})
	}
}
