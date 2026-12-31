package ots_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ots"
)

const otsListPaginationTestRegion = "cn-hangzhou"

type otsListPaginationPage struct {
	instances []string
	nextToken string
}

type otsListPaginationRequest struct {
	method        string
	path          string
	query         url.Values
	authorization string
}

type otsListPaginationFixture struct {
	t                *testing.T
	mu               sync.Mutex
	pages            []otsListPaginationPage
	instances        map[string]map[string]interface{}
	listRequests     []otsListPaginationRequest
	describeRequests []string
	listCursor       int
}

func newOtsListPaginationFixture(t *testing.T, pages []otsListPaginationPage, instances map[string]map[string]interface{}) *otsListPaginationFixture {
	t.Helper()
	return &otsListPaginationFixture{t: t, pages: pages, instances: instances}
}

func (f *otsListPaginationFixture) serveHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/v2/openapi/listinstances":
		f.handleListInstances(w, r)
	case "/v2/openapi/getinstance":
		f.handleGetInstance(w, r)
	default:
		f.t.Errorf("unexpected OTS REST request %s %s", r.Method, r.URL.Path)
		http.Error(w, "unexpected path "+r.URL.Path, http.StatusNotFound)
	}
}

func (f *otsListPaginationFixture) handleListInstances(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		f.t.Errorf("listinstances method = %s, want GET", r.Method)
		http.Error(w, "unexpected method", http.StatusMethodNotAllowed)
		return
	}
	f.mu.Lock()
	request := otsListPaginationRequest{
		method:        r.Method,
		path:          r.URL.Path,
		query:         cloneQuery(r),
		authorization: r.Header.Get("Authorization"),
	}
	f.listRequests = append(f.listRequests, request)
	cursor := f.listCursor
	f.listCursor++
	f.mu.Unlock()

	if cursor >= len(f.pages) {
		f.t.Errorf("unexpected listinstances request #%d; scripted %d pages", cursor+1, len(f.pages))
		http.Error(w, "unexpected page", http.StatusBadRequest)
		return
	}
	page := f.pages[cursor]
	instances := make([]map[string]interface{}, 0, len(page.instances))
	for _, name := range page.instances {
		instances = append(instances, map[string]interface{}{"InstanceName": name})
	}
	body := map[string]interface{}{"Instances": instances}
	if page.nextToken != "" {
		body["NextToken"] = page.nextToken
	}
	f.writeJSON(w, body)
}

func (f *otsListPaginationFixture) handleGetInstance(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("InstanceName")
	f.mu.Lock()
	f.describeRequests = append(f.describeRequests, name)
	f.mu.Unlock()
	info, ok := f.instances[name]
	if !ok {
		f.t.Errorf("unexpected getinstance for %q", name)
		http.Error(w, "unknown instance "+name, http.StatusNotFound)
		return
	}
	f.writeJSON(w, info)
}

func (f *otsListPaginationFixture) writeJSON(w http.ResponseWriter, body map[string]interface{}) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}

func (f *otsListPaginationFixture) recordedListRequests() []otsListPaginationRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	requests := make([]otsListPaginationRequest, len(f.listRequests))
	copy(requests, f.listRequests)
	return requests
}

func (f *otsListPaginationFixture) recordedDescribeRequests() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	names := make([]string, len(f.describeRequests))
	copy(names, f.describeRequests)
	return names
}

func clearOtsPaginationProxyEnv(t *testing.T) {
	t.Helper()
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	t.Setenv("no_proxy", "127.0.0.1,localhost")
	for _, name := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(name, "")
	}
}

func (f *otsListPaginationFixture) legacyClient() *client.AliyunClient {
	f.t.Helper()
	clearOtsPaginationProxyEnv(f.t)
	server := httptest.NewServer(http.HandlerFunc(f.serveHTTP))
	f.t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("test-access-key").
		SetAccessKeySecret("test-secret-key"))
	if err != nil {
		f.t.Fatalf("failed to build the test credential: %v", err)
	}
	endpoints := &sync.Map{}
	endpoints.Store("tablestore", strings.TrimPrefix(server.URL, "http://"))
	c, err := client.NewClient(&tfconfig.Config{
		AccessKey:            "test-access-key",
		SecretKey:            "test-secret-key",
		Region:               tfconfig.Region(otsListPaginationTestRegion),
		RegionId:             otsListPaginationTestRegion,
		AccountType:          "Domestic",
		Protocol:             "HTTP",
		ClientReadTimeout:    5000,
		ClientConnectTimeout: 5000,
		SkipRegionValidation: true,
		Endpoints:            endpoints,
		OtsOpenapiEndpoint:   strings.TrimPrefix(server.URL, "http://"),
		Credential:           credential,
	})
	if err != nil {
		f.t.Fatalf("failed to build the legacy test client: %v", err)
	}
	return c
}

func (f *otsListPaginationFixture) v4Client() *client.AliyunClient {
	f.t.Helper()
	var fixture *v4SigningFixture
	fixture = newV4SigningFixtureWithHandler(f.t, "", func(w http.ResponseWriter, r *http.Request) {
		if fixture.verifyWireV4(w, r, "tablestore") == nil {
			return
		}
		f.serveHTTP(w, r)
	})
	return fixture.client
}

func TestUnitOtsListOtsInstancePagination(t *testing.T) {
	fullPage := make([]string, 0, helper.PageSizeLarge)
	for i := 0; i < helper.PageSizeLarge; i++ {
		fullPage = append(fullPage, fmt.Sprintf("tf-full-page-%02d", i))
	}

	cases := []struct {
		name       string
		pages      []otsListPaginationPage
		maxResults int
		wantNames  []string
		wantTokens []string
		wantErr    bool
	}{
		{
			name: "full page followed by short last page",
			pages: []otsListPaginationPage{
				{instances: fullPage, nextToken: "page-2"},
				{instances: []string{"tf-last-page-00"}},
			},
			maxResults: helper.PageSizeLarge,
			wantNames:  append(append([]string{}, fullPage...), "tf-last-page-00"),
			wantTokens: []string{"", "page-2"},
		},
		{
			name: "short page with next token continues",
			pages: []otsListPaginationPage{
				{instances: []string{"tf-short-00", "tf-short-01"}, nextToken: "page-2"},
				{instances: []string{"tf-short-02"}},
			},
			maxResults: helper.PageSizeLarge,
			wantNames:  []string{"tf-short-00", "tf-short-01", "tf-short-02"},
			wantTokens: []string{"", "page-2"},
		},
		{
			name: "full last page with empty token stops",
			pages: []otsListPaginationPage{
				{instances: []string{"tf-first-page-00"}, nextToken: "page-2"},
				{instances: fullPage},
			},
			maxResults: helper.PageSizeLarge,
			wantNames:  append([]string{"tf-first-page-00"}, fullPage...),
			wantTokens: []string{"", "page-2"},
		},
		{
			name: "single page with empty token stops",
			pages: []otsListPaginationPage{
				{instances: []string{"tf-single-page-00"}},
			},
			maxResults: helper.PageSizeLarge,
			wantNames:  []string{"tf-single-page-00"},
			wantTokens: []string{""},
		},
		{
			name: "repeated next token terminates",
			pages: []otsListPaginationPage{
				{instances: []string{"tf-repeat-00"}, nextToken: "stuck-token"},
				{instances: []string{"tf-repeat-00"}, nextToken: "stuck-token"},
			},
			maxResults: helper.PageSizeLarge,
			wantTokens: []string{"", "stuck-token"},
			wantErr:    true,
		},
		{
			name: "cyclic next token terminates",
			pages: []otsListPaginationPage{
				{instances: []string{"tf-cycle-00"}, nextToken: "token-a"},
				{instances: []string{"tf-cycle-01"}, nextToken: "token-b"},
				{instances: []string{"tf-cycle-02"}, nextToken: "token-a"},
			},
			maxResults: helper.PageSizeLarge,
			wantTokens: []string{"", "token-a", "token-b"},
			wantErr:    true,
		},
	}

	for _, tc := range cases {
		for _, useV4 := range []bool{false, true} {
			label := tc.name + "/legacy"
			if useV4 {
				label = tc.name + "/v4"
			}
			t.Run(label, func(t *testing.T) {
				fixture := newOtsListPaginationFixture(t, tc.pages, nil)
				var c *client.AliyunClient
				if useV4 {
					c = fixture.v4Client()
				} else {
					c = fixture.legacyClient()
				}

				names, err := ots.NewService(c).ListOtsInstance(tc.maxResults)
				if tc.wantErr {
					if err == nil {
						t.Fatalf("ListOtsInstance returned nil error for %s", tc.name)
					}
				} else {
					if err != nil {
						t.Fatalf("ListOtsInstance returned error: %v", err)
					}
					if !reflect.DeepEqual(names, tc.wantNames) {
						t.Fatalf("ListOtsInstance names = %v, want %v", names, tc.wantNames)
					}
				}

				requests := fixture.recordedListRequests()
				if len(requests) != len(tc.wantTokens) {
					t.Fatalf("listinstances request count = %d, want %d", len(requests), len(tc.wantTokens))
				}
				for i, request := range requests {
					if request.method != http.MethodGet {
						t.Errorf("request #%d method = %q, want GET", i+1, request.method)
					}
					if request.path != "/v2/openapi/listinstances" {
						t.Errorf("request #%d path = %q, want /v2/openapi/listinstances", i+1, request.path)
					}
					if got := request.query.Get("NextToken"); got != tc.wantTokens[i] {
						t.Errorf("request #%d NextToken = %q, want %q", i+1, got, tc.wantTokens[i])
					}
					if got := request.query.Get("MaxResults"); got != strconv.Itoa(tc.maxResults) {
						t.Errorf("request #%d MaxResults = %q, want %d", i+1, got, tc.maxResults)
					}
					if got := request.query.Get("RegionId"); got != otsListPaginationTestRegion {
						t.Errorf("request #%d RegionId = %q, want %q", i+1, got, otsListPaginationTestRegion)
					}
					if useV4 {
						if !strings.HasPrefix(request.authorization, "ACS4-HMAC-SHA256") {
							t.Errorf("request #%d authorization = %q, want V4 signature", i+1, request.authorization)
						}
					} else if !strings.HasPrefix(request.authorization, "acs ") {
						t.Errorf("request #%d authorization = %q, want legacy ROA signature", i+1, request.authorization)
					}
				}
			})
		}
	}
}
