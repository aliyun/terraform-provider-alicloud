package polardb

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/polardb"
	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestUnitPolarDBClusterConnectionInfo(t *testing.T) {
	cases := []struct {
		name           string
		endpoints      []polardb.DBEndpoint
		wantConnection string
		wantPort       string
	}{
		{
			name: "prefers private cluster endpoint",
			endpoints: []polardb.DBEndpoint{
				{
					EndpointType: "Primary",
					AddressItems: []polardb.Address{{NetType: "Private", ConnectionString: "primary.private", Port: "3306"}},
				},
				{
					EndpointType: "Cluster",
					AddressItems: []polardb.Address{
						{NetType: "Public", ConnectionString: "cluster.public", Port: "3306"},
						{NetType: "Private", ConnectionString: "cluster.private", Port: "3307"},
					},
				},
			},
			wantConnection: "cluster.private",
			wantPort:       "3307",
		},
		{
			name: "falls back to private primary endpoint",
			endpoints: []polardb.DBEndpoint{
				{
					EndpointType: "Cluster",
					AddressItems: []polardb.Address{{NetType: "Public", ConnectionString: "cluster.public", Port: "3306"}},
				},
				{
					EndpointType: "Primary",
					AddressItems: []polardb.Address{{NetType: "Private", ConnectionString: "primary.private", Port: "3308"}},
				},
			},
			wantConnection: "primary.private",
			wantPort:       "3308",
		},
		{
			name: "only public endpoints yields empty values",
			endpoints: []polardb.DBEndpoint{
				{
					EndpointType: "Primary",
					AddressItems: []polardb.Address{{NetType: "Public", ConnectionString: "primary.public", Port: "3306"}},
				},
			},
			wantConnection: "",
			wantPort:       "",
		},
		{
			name:           "no endpoints yields empty values",
			endpoints:      nil,
			wantConnection: "",
			wantPort:       "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotConnection, gotPort := polarDBClusterConnectionInfo(tc.endpoints)
			if gotConnection != tc.wantConnection || gotPort != tc.wantPort {
				t.Fatalf("polarDBClusterConnectionInfo() = (%q, %q), want (%q, %q)", gotConnection, gotPort, tc.wantConnection, tc.wantPort)
			}
		})
	}
}

// TestUnitPolarDBClustersReadEndpointErrors drives the data source Read against
// a hermetic RPC server. It is the regression for the original defect where
// every 404 was treated as an absent endpoint: a non-contract 404 must surface
// as an error, while only the provider-level NotFound (a documented
// InvalidDBClusterId.NotFound or an empty endpoint list) keeps the attributes
// empty.
func TestUnitPolarDBClustersReadEndpointErrors(t *testing.T) {
	cases := []struct {
		name           string
		endpointStatus int
		endpointBody   map[string]interface{}
		wantErr        bool
		wantConnection string
		wantPort       string
	}{
		{
			name:           "non-contract 404 is propagated",
			endpointStatus: http.StatusNotFound,
			endpointBody: map[string]interface{}{
				"Code":      "InvalidDBCluster.NotFound",
				"Message":   "The specified cluster does not exist.",
				"RequestId": "test-request",
			},
			wantErr: true,
		},
		{
			name:           "permission error is propagated",
			endpointStatus: http.StatusForbidden,
			endpointBody: map[string]interface{}{
				"Code":      "Forbidden.RAM",
				"Message":   "User is not authorized to perform the operation.",
				"RequestId": "test-request",
			},
			wantErr: true,
		},
		{
			name:           "contract NotFound is tolerated",
			endpointStatus: http.StatusNotFound,
			endpointBody: map[string]interface{}{
				"Code":      "InvalidDBClusterId.NotFound",
				"Message":   "The specified cluster does not exist.",
				"RequestId": "test-request",
			},
			wantErr: false,
		},
		{
			name:           "empty endpoint list is tolerated",
			endpointStatus: http.StatusOK,
			endpointBody: map[string]interface{}{
				"RequestId": "test-request",
				"Items":     []interface{}{},
			},
			wantErr: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := newPolarDBClustersUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.FormValue("Action") {
				case "DescribeDBClusters":
					writePolarDBClustersJSON(t, w, http.StatusOK, polarDBClustersPage([]map[string]interface{}{
						polarDBClustersUnitFixture("pc-unit-target", "unit-target"),
					}))
				case "DescribeDBClusterEndpoints":
					writePolarDBClustersJSON(t, w, tc.endpointStatus, tc.endpointBody)
				default:
					t.Errorf("unexpected API action %q", r.FormValue("Action"))
				}
			})

			d := schema.TestResourceDataRaw(t, DataSourceClusters().Schema, map[string]interface{}{})
			err := dataSourceClustersRead(d, client)
			if tc.wantErr {
				if err == nil {
					t.Fatal("dataSourceClustersRead() returned nil, want an error for the endpoint lookup failure")
				}
				if !strings.Contains(err.Error(), "DescribeDBClusterEndpoints") {
					t.Fatalf("dataSourceClustersRead() error = %q, want it to name the endpoint API", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("dataSourceClustersRead() returned error %q, want it tolerated", err)
			}
			assertPolarDBClustersState(t, d, []string{"pc-unit-target"}, tc.wantConnection, tc.wantPort)
		})
	}
}

// TestUnitPolarDBClustersReadFiltersAndPagination covers the collection query
// deterministically: description/ids filtering must exclude other clusters, an
// unmatched filter must yield empty results, and a match on a later page must
// still be found after full traversal.
func TestUnitPolarDBClustersReadFiltersAndPagination(t *testing.T) {
	target := polarDBClustersUnitFixture("pc-target", "target-cluster")
	other := polarDBClustersUnitFixture("pc-other", "other-cluster")

	filler := func(index int) map[string]interface{} {
		return polarDBClustersUnitFixture(fmt.Sprintf("pc-filler-%d", index), fmt.Sprintf("filler-%d", index))
	}
	pageOne := make([]map[string]interface{}, 0, 50)
	for i := 0; i < 50; i++ {
		pageOne = append(pageOne, filler(i))
	}

	cases := []struct {
		name          string
		raw           map[string]interface{}
		pages         map[string][]map[string]interface{}
		wantIDs       []string
		wantPages     []string
		wantEndpoints []string
	}{
		{
			name:          "description filter excludes other clusters",
			raw:           map[string]interface{}{"description_regex": "^target-cluster$"},
			pages:         map[string][]map[string]interface{}{"1": {target, other}},
			wantIDs:       []string{"pc-target"},
			wantPages:     []string{"1"},
			wantEndpoints: []string{"pc-target"},
		},
		{
			name:          "ids filter selects the requested cluster",
			raw:           map[string]interface{}{"ids": []interface{}{"pc-other"}},
			pages:         map[string][]map[string]interface{}{"1": {target, other}},
			wantIDs:       []string{"pc-other"},
			wantPages:     []string{"1"},
			wantEndpoints: []string{"pc-other"},
		},
		{
			name:      "ids filter with an unknown id yields empty results",
			raw:       map[string]interface{}{"ids": []interface{}{"pc-missing"}},
			pages:     map[string][]map[string]interface{}{"1": {target, other}},
			wantIDs:   []string{},
			wantPages: []string{"1"},
		},
		{
			name:          "match on a later page is found after traversal",
			raw:           map[string]interface{}{"description_regex": "^page-target$"},
			pages:         map[string][]map[string]interface{}{"1": pageOne, "2": {polarDBClustersUnitFixture("pc-page-target", "page-target")}},
			wantIDs:       []string{"pc-page-target"},
			wantPages:     []string{"1", "2"},
			wantEndpoints: []string{"pc-page-target"},
		},
		{
			name:      "pagination ends without a match",
			raw:       map[string]interface{}{"description_regex": "^absent$"},
			pages:     map[string][]map[string]interface{}{"1": pageOne, "2": {filler(50)}},
			wantIDs:   []string{},
			wantPages: []string{"1", "2"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var (
				mu            sync.Mutex
				requestPages  []string
				endpointCalls []string
			)
			client := newPolarDBClustersUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.FormValue("Action") {
				case "DescribeDBClusters":
					page := r.FormValue("PageNumber")
					if page == "" {
						page = "1"
					}
					mu.Lock()
					requestPages = append(requestPages, page)
					mu.Unlock()
					items, ok := tc.pages[page]
					if !ok {
						t.Errorf("unexpected page %q requested", page)
						items = nil
					}
					writePolarDBClustersJSON(t, w, http.StatusOK, polarDBClustersPage(items))
				case "DescribeDBClusterEndpoints":
					mu.Lock()
					endpointCalls = append(endpointCalls, r.FormValue("DBClusterId"))
					mu.Unlock()
					writePolarDBClustersJSON(t, w, http.StatusOK, polarDBClusterEndpointsPage("private.connection", "3306"))
				default:
					t.Errorf("unexpected API action %q", r.FormValue("Action"))
				}
			})

			d := schema.TestResourceDataRaw(t, DataSourceClusters().Schema, tc.raw)
			if err := dataSourceClustersRead(d, client); err != nil {
				t.Fatalf("dataSourceClustersRead() returned error %q", err)
			}

			gotIDs := polarDBClustersIDs(d)
			if strings.Join(gotIDs, ",") != strings.Join(tc.wantIDs, ",") {
				t.Fatalf("data source ids = %v, want %v", gotIDs, tc.wantIDs)
			}
			if strings.Join(requestPages, ",") != strings.Join(tc.wantPages, ",") {
				t.Fatalf("requested pages = %v, want %v", requestPages, tc.wantPages)
			}
			if strings.Join(endpointCalls, ",") != strings.Join(tc.wantEndpoints, ",") {
				t.Fatalf("endpoint lookups = %v, want %v", endpointCalls, tc.wantEndpoints)
			}
			if len(tc.wantIDs) > 0 {
				assertPolarDBClustersState(t, d, tc.wantIDs, "private.connection", "3306")
				return
			}
			if clusters, _ := d.Get("clusters").([]interface{}); len(clusters) != 0 {
				t.Fatalf("data source clusters = %v, want empty", clusters)
			}
		})
	}
}

func newPolarDBClustersUnitTestClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("test-key").
		SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("building static test credential: %s", err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	client, err := client.NewClient(&config.Config{
		AccessKey:            "test-key",
		SecretKey:            "test-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatalf("building the hermetic PolarDB client: %s", err)
	}
	endpoints.Store("polardb", endpoint)
	return client
}

func polarDBClustersUnitFixture(id, description string) map[string]interface{} {
	return map[string]interface{}{
		"DBClusterId":          id,
		"DBClusterDescription": description,
		"DBClusterStatus":      "Running",
		"PayType":              "PostPaid",
		"DBClusterNetworkType": "VPC",
		"RegionId":             "cn-hangzhou",
		"ZoneId":               "cn-hangzhou-j",
		"Engine":               "POLARDB",
		"DBType":               "MySQL",
		"DBVersion":            "8.0",
		"LockMode":             "Unlock",
		"DeletionLock":         0,
		"CreateTime":           "2026-12-11T00:00:00Z",
		"VpcId":                "vpc-unit-test",
		"DBNodeNumber":         2,
		"DBNodeClass":          "polar.mysql.x4.medium",
		"StorageUsed":          10,
		"Expired":              "false",
		"DBNodes": map[string]interface{}{
			"DBNode": []interface{}{
				map[string]interface{}{
					"DBNodeClass":    "polar.mysql.x4.medium",
					"DBNodeId":       id + "-node-1",
					"DBNodeRole":     "Writer",
					"DBNodeStatus":   "Running",
					"MaxIOPS":        1000,
					"MaxConnections": 1000,
					"RegionId":       "cn-hangzhou",
					"ZoneId":         "cn-hangzhou-j",
					"CreationTime":   "2026-12-11T00:00:00Z",
				},
			},
		},
	}
}

func polarDBClustersPage(clusters []map[string]interface{}) map[string]interface{} {
	items := make([]interface{}, 0, len(clusters))
	for _, cluster := range clusters {
		items = append(items, cluster)
	}
	return map[string]interface{}{
		"RequestId":        "test-request",
		"TotalRecordCount": len(items),
		"PageNumber":       1,
		"PageRecordCount":  len(items),
		"Items":            map[string]interface{}{"DBCluster": items},
	}
}

func polarDBClusterEndpointsPage(connection, port string) map[string]interface{} {
	return map[string]interface{}{
		"RequestId": "test-request",
		"Items": []interface{}{
			map[string]interface{}{
				"DBEndpointId": "pe-unit-cluster",
				"EndpointType": "Cluster",
				"AddressItems": []interface{}{
					map[string]interface{}{
						"NetType":          "Private",
						"ConnectionString": connection,
						"Port":             port,
					},
				},
			},
		},
	}
}

func writePolarDBClustersJSON(t *testing.T, w http.ResponseWriter, status int, body interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Errorf("writing the mock RPC response: %s", err)
	}
}

func polarDBClustersIDs(d *schema.ResourceData) []string {
	raw, ok := d.Get("ids").([]interface{})
	if !ok {
		return nil
	}
	ids := make([]string, 0, len(raw))
	for _, item := range raw {
		ids = append(ids, fmt.Sprintf("%v", item))
	}
	return ids
}

func assertPolarDBClustersState(t *testing.T, d *schema.ResourceData, wantIDs []string, wantConnection, wantPort string) {
	t.Helper()
	gotIDs := polarDBClustersIDs(d)
	if strings.Join(gotIDs, ",") != strings.Join(wantIDs, ",") {
		t.Fatalf("data source ids = %v, want %v", gotIDs, wantIDs)
	}
	clusters, ok := d.Get("clusters").([]interface{})
	if !ok || len(clusters) != len(wantIDs) {
		t.Fatalf("data source clusters = %v, want %d entries", d.Get("clusters"), len(wantIDs))
	}
	for i, entry := range clusters {
		cluster, ok := entry.(map[string]interface{})
		if !ok {
			t.Fatalf("cluster %d is %T, want a map", i, entry)
		}
		if got := fmt.Sprintf("%v", cluster["id"]); got != wantIDs[i] {
			t.Fatalf("cluster %d id = %q, want %q", i, got, wantIDs[i])
		}
		if got := fmt.Sprintf("%v", cluster["connection_string"]); got != wantConnection {
			t.Fatalf("cluster %d connection_string = %q, want %q", i, got, wantConnection)
		}
		if got := fmt.Sprintf("%v", cluster["port"]); got != wantPort {
			t.Fatalf("cluster %d port = %q, want %q", i, got, wantPort)
		}
	}
}
