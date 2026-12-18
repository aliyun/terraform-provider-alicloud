package cloudmonitorservice_test

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudmonitorservice"
)

// The unit scenarios below drive the contact service against a real
// *connectivity.AliyunClient whose CMS ROA transport is pointed at an
// in-process httptest server, following the metric-list harness. The server
// emits the canned ListContacts responses the scenarios need and records
// every request, so the single-id pagination cut and the absent-contact
// error are asserted on genuine wire behaviour without touching the cloud.

// cmsContactsRecordedCall captures one ROA request as the wire sees it. The
// query holds every list and filter parameter the service sends.
type cmsContactsRecordedCall struct {
	Method string
	Path   string
	Query  url.Values
}

type cmsContactsCallLog struct {
	mu    sync.Mutex
	calls []cmsContactsRecordedCall
}

func (l *cmsContactsCallLog) record(r *http.Request) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.calls = append(l.calls, cmsContactsRecordedCall{
		Method: r.Method,
		Path:   r.URL.Path,
		Query:  maps.Clone(r.URL.Query()),
	})
}

// countSuffix returns how many recorded requests targeted a ROA path ending
// with the given segment, so the count does not depend on any version or
// product prefix the transport puts in front of it.
func (l *cmsContactsCallLog) countSuffix(path string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	count := 0
	for _, call := range l.calls {
		if strings.HasSuffix(call.Path, path) {
			count++
		}
	}
	return count
}

// firstQueryValue returns the value of one query parameter of the first
// recorded request to a ROA path ending with the given segment, so a scenario
// can assert which filter parameters the service sent on the wire. It returns
// an empty string when the request or the parameter is absent.
func (l *cmsContactsCallLog) firstQueryValue(path, key string) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, call := range l.calls {
		if strings.HasSuffix(call.Path, path) {
			if values, ok := call.Query[key]; ok && len(values) > 0 {
				return values[0]
			}
			return ""
		}
	}
	return ""
}

// cmsContactsTestClient stands up a credential-free AliyunClient whose CMS
// endpoint is an httptest server. The respond callback returns the canned JSON
// payload for the n-th request (0-based) against the given ROA path, and every
// request is recorded so a scenario can assert how many ListContacts pages
// were read.
func cmsContactsTestClient(t *testing.T, respond func(path string, index int) map[string]interface{}) (*client.AliyunClient, *cmsContactsCallLog) {
	t.Helper()
	log := &cmsContactsCallLog{}
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		index := int(atomic.AddInt32(&calls, 1)) - 1
		log.record(r)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(respond(r.URL.Path, index)); err != nil {
			t.Errorf("encoding response: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	config := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := client.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("cms", endpoint)
	return client, log
}

// TestUnitCmsContactFindStopsAtFirstMatch pins the pagination cut of a
// single-id read: the server ignores the contactIds filter and answers with a
// full first page that already contains the target, and the read must stop at
// that page instead of continuing to page the whole account for a result that
// cannot change.
func TestUnitCmsContactFindStopsAtFirstMatch(t *testing.T) {
	target := "contact-target"
	fullPage := make([]interface{}, 0, 100)
	for i := 0; i < 100; i++ {
		fullPage = append(fullPage, map[string]interface{}{
			"contactId": fmt.Sprintf("contact-%03d", i),
			"name":      fmt.Sprintf("contact-%03d", i),
			"email":     fmt.Sprintf("contact-%03d@example.com", i),
		})
	}
	fullPage[5] = map[string]interface{}{
		"contactId": target,
		"name":      "target",
		"email":     "target@example.com",
	}

	client, log := cmsContactsTestClient(t, func(path string, index int) map[string]interface{} {
		if !strings.HasSuffix(path, "/contact") {
			t.Errorf("unexpected request to %s", path)
			return map[string]interface{}{}
		}
		if index == 0 {
			return map[string]interface{}{"contacts": fullPage}
		}
		// A regression would keep paging: answer with a final short page so
		// the request count below exposes the extra round trip.
		return map[string]interface{}{"contacts": []interface{}{
			map[string]interface{}{"contactId": "contact-other", "name": "other"},
		}}
	})

	object, err := cloudmonitorservice.NewCmsServiceV2(client).DescribeCmsContactWithId(context.Background(), target)
	if err != nil {
		t.Fatalf("DescribeCmsContactWithId: %v", err)
	}
	if got, _ := object["contactId"].(string); got != target {
		t.Fatalf("DescribeCmsContactWithId returned contactId %q, want %q", got, target)
	}
	if count := log.countSuffix("/contact"); count != 1 {
		t.Fatalf("ListContacts was called %d times for a single-id read whose target is in the first page, want 1", count)
	}
}

// TestUnitCmsContactFindAbsentReportsId covers the absent-contact error: the
// id filter matches nothing, and the NotFound message must carry the
// requested id instead of a nil placeholder.
func TestUnitCmsContactFindAbsentReportsId(t *testing.T) {
	missing := "contact-missing"
	client, _ := cmsContactsTestClient(t, func(path string, index int) map[string]interface{} {
		if !strings.HasSuffix(path, "/contact") {
			t.Errorf("unexpected request to %s", path)
			return map[string]interface{}{}
		}
		// One short page without the requested id: the read exhausts it and
		// reports the contact as absent.
		return map[string]interface{}{"contacts": []interface{}{
			map[string]interface{}{"contactId": "contact-001", "name": "one"},
			map[string]interface{}{"contactId": "contact-002", "name": "two"},
		}}
	})

	object, err := cloudmonitorservice.NewCmsServiceV2(client).DescribeCmsContactWithId(context.Background(), missing)
	if err == nil {
		t.Fatalf("DescribeCmsContactWithId returned %+v with no error, want a NotFound error", object)
	}
	if object != nil {
		t.Fatalf("DescribeCmsContactWithId returned %+v, want nil", object)
	}
	if !strings.Contains(err.Error(), "ResourceNotfound!!! "+missing) {
		t.Fatalf("the NotFound message %q does not report the requested id %q", err.Error(), missing)
	}
}
