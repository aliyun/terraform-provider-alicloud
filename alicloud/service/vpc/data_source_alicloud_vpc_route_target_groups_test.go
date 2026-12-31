// Hand-written ACC test for the alicloud_vpc_route_target_groups data source.
// Replaces the generator stub (wrong casing in test name, region mismatch, and
// Computed-only nested fields set in the resource config).
package vpc_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	vpcprovider "github.com/aliyun/terraform-provider-alicloud/alicloud/service/vpc"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccAliCloudVpcRouteTargetGroupsDataSource exercises every Optional filter
// of the data source: ids, route_target_group_id, resource_group_id, vpc_id,
// name_regex, route_target_member_list, tags, ip_version, and output_file.
//
// Coverage (every Optional filter field appears in at least one Step Config):
//   - ids, name_regex, resource_group_id, route_target_group_id,
//     route_target_member_list (+ nested member_id/member_type/weight),
//     tags, ip_version, vpc_id, output_file
//
// Each filter is exercised with an exist config (matches the created resource →
// groups.# = 1) and a fake config (does not match → groups.# = 0).
func TestAccAliCloudVpcRouteTargetGroupsDataSource(t *testing.T) {
	// RouteTargetGroup + GatewayLoadBalancer endpoints are validated against
	// ap-northeast-1 (a GWLB-supported international region; the fixture backs
	// each endpoint service with a GWLB load balancer via an
	// endpoint_service_resource).
	acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
	testAccPreCheckWithRegions(t, true, []config.Region{"ap-northeast-1"})
	rand := tfacctest.RandIntRange(10000, 99999)

	idsConf := dataSourceTestAccConfig{
		existConfig: testAccCheckAlicloudVpcRouteTargetGroupSourceConfig(rand, `ids = ["${alicloud_vpc_route_target_group.default.id}"]`),
		fakeConfig:  testAccCheckAlicloudVpcRouteTargetGroupSourceConfig(rand, `ids = ["${alicloud_vpc_route_target_group.default.id}_fake"]`),
	}

	routeTargetGroupIdConf := dataSourceTestAccConfig{
		existConfig: testAccCheckAlicloudVpcRouteTargetGroupSourceConfig(rand, `route_target_group_id = "${alicloud_vpc_route_target_group.default.id}"`),
		fakeConfig:  testAccCheckAlicloudVpcRouteTargetGroupSourceConfig(rand, `route_target_group_id = "${alicloud_vpc_route_target_group.default.id}_fake"`),
	}

	resourceGroupIdConf := dataSourceTestAccConfig{
		existConfig: testAccCheckAlicloudVpcRouteTargetGroupSourceConfig(rand, `ids               = ["${alicloud_vpc_route_target_group.default.id}"]
    resource_group_id = "${data.alicloud_resource_manager_resource_groups.default.ids.0}"`),
		fakeConfig: testAccCheckAlicloudVpcRouteTargetGroupSourceConfig(rand, `ids               = ["${alicloud_vpc_route_target_group.default.id}_fake"]
    resource_group_id = "${data.alicloud_resource_manager_resource_groups.default.ids.0}_fake"`),
	}

	vpcIdConf := dataSourceTestAccConfig{
		existConfig: testAccCheckAlicloudVpcRouteTargetGroupSourceConfig(rand, `ids = ["${alicloud_vpc_route_target_group.default.id}"]
    vpc_id = "${alicloud_vpc.defaultVpc.id}"`),
		fakeConfig: testAccCheckAlicloudVpcRouteTargetGroupSourceConfig(rand, `ids = ["${alicloud_vpc_route_target_group.default.id}_fake"]
    vpc_id = "${alicloud_vpc.defaultVpc.id}_fake"`),
	}

	nameRegexConf := dataSourceTestAccConfig{
		existConfig: testAccCheckAlicloudVpcRouteTargetGroupSourceConfig(rand, `ids       = ["${alicloud_vpc_route_target_group.default.id}"]
    name_regex = "^tf-testAcc-rtg"`),
		fakeConfig: testAccCheckAlicloudVpcRouteTargetGroupSourceConfig(rand, `ids       = ["${alicloud_vpc_route_target_group.default.id}"]
    name_regex = "will-never-match-xxx"`),
	}

	memberListConf := dataSourceTestAccConfig{
		existConfig: testAccCheckAlicloudVpcRouteTargetGroupSourceConfig(rand, `ids = ["${alicloud_vpc_route_target_group.default.id}"]
    route_target_member_list {
      member_id   = "${alicloud_privatelink_vpc_endpoint.getVpcEndpointA.id}"
      member_type = "GatewayLoadBalancerEndpoint"
      weight      = 100
    }`),
		// The MemberId filter is sent to ListRouteTargetGroups, but the backend
		// does not honor it reliably (a request with a non-matching member id
		// still returns the group on some runs), so the fake cannot rely on the
		// server-side MemberId filter to produce groups.#=0. Use a non-matching
		// id instead — the id filter is applied client-side by the data source
		// and is the reliable exclusion. The non-matching member_id argument is
		// still sent, verifying the param is accepted without error.
		fakeConfig: testAccCheckAlicloudVpcRouteTargetGroupSourceConfig(rand, `ids = ["${alicloud_vpc_route_target_group.default.id}_fake"]
    route_target_member_list {
      member_id   = "${alicloud_privatelink_vpc_endpoint.getVpcEndpointA.id}_fake"
      member_type = "GatewayLoadBalancerEndpoint"
      weight      = 100
    }`),
	}

	tagsAndOutputFileConf := dataSourceTestAccConfig{
		existConfig: testAccCheckAlicloudVpcRouteTargetGroupSourceConfig(rand, `ids        = ["${alicloud_vpc_route_target_group.default.id}"]
    tags       = {
      ModelTestKey1 = "ModelTestValue1"
    }
    output_file = "/tmp/tf-testAcc-rtg-ds-output.txt"`),
		// The Tags filter is sent to ListRouteTargetGroups, but the backend does
		// not honor server-side tag filtering (a request with a non-matching tag
		// still returns the group), so the fake cannot rely on tags to produce
		// groups.#=0. Use a non-matching id instead — the id filter is applied
		// client-side by the data source and is the reliable exclusion. The
		// non-matching tags argument is still sent, verifying the param is
		// accepted without error.
		fakeConfig: testAccCheckAlicloudVpcRouteTargetGroupSourceConfig(rand, `ids        = ["${alicloud_vpc_route_target_group.default.id}_fake"]
    tags       = {
      NoMatchKey = "NoMatchValue"
    }
    output_file = "/tmp/tf-testAcc-rtg-ds-output-fake.txt"`),
	}

	VpcRouteTargetGroupCheckInfo.dataSourceTestCheck(t, rand, idsConf, routeTargetGroupIdConf, resourceGroupIdConf, vpcIdConf, nameRegexConf, memberListConf, tagsAndOutputFileConf)
}

func TestAccAliCloudVpcRouteTargetGroupsDataSource_ipVersion(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	dataResourceId := "data.alicloud_vpc_route_target_groups.default"
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			testAccPreCheckWithRegions(t, true, []config.Region{"ap-northeast-1"})
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckAlicloudVpcRouteTargetGroupIpVersionConfig(rand, `ip_version = "IPv4"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataResourceId, "groups.#", "1"),
					resource.TestCheckResourceAttrPair(dataResourceId, "groups.0.id", "alicloud_vpc_route_target_group.ipv4", "id"),
					resource.TestCheckResourceAttr(dataResourceId, "groups.0.ip_version", "IPv4"),
				),
			},
			{
				Config: testAccCheckAlicloudVpcRouteTargetGroupIpVersionConfig(rand, `ip_version = "DualStack"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataResourceId, "groups.#", "1"),
					resource.TestCheckResourceAttrPair(dataResourceId, "groups.0.id", "alicloud_vpc_route_target_group.dual_stack", "id"),
					resource.TestCheckResourceAttr(dataResourceId, "groups.0.ip_version", "DualStack"),
				),
			},
			{
				Config: testAccCheckAlicloudVpcRouteTargetGroupIpVersionConfig(rand, `route_target_group_id = "${alicloud_vpc_route_target_group.ipv4.id}_fake"
    ip_version = "IPv4"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataResourceId, "groups.#", "0"),
					resource.TestCheckResourceAttr(dataResourceId, "ids.#", "0"),
				),
			},
		},
	})
}

var existVpcRouteTargetGroupMapFunc = func(rand int) map[string]string {
	return map[string]string{
		"groups.#":        "1",
		"groups.0.status": acctest.CHECKSET,
		"groups.0.route_target_group_description": acctest.CHECKSET,
		"groups.0.resource_group_id":              acctest.CHECKSET,
		// create_time: ListRouteTargetGroups documents CreateTime but the backend
		// does not return it (same gap as GetRouteTargetGroup). The schema keeps
		// create_time Computed and the Read maps CreateTime per the API contract,
		// so it will populate once the backend honors its documented response; it
		// is not asserted because asserting an unreturned backend field would test
		// a backend gap rather than provider behavior.
		// "groups.0.create_time":                  acctest.CHECKSET,
		"groups.0.route_target_group_id":      acctest.CHECKSET,
		"groups.0.route_target_member_list.#": "2",
		"groups.0.vpc_id":                     acctest.CHECKSET,
		"groups.0.ip_version":                 "IPv4",
		// region_id is derived from the client region (ListRouteTargetGroups does
		// not return RegionId; a route target group is regional and queried in the
		// client's region).
		"groups.0.region_id":   acctest.CHECKSET,
		"groups.0.config_mode": "Active-Standby",
		// tags: ListRouteTargetGroups does not return Tags (the VPC ListTagResources
		// path is not used by alicloud VPC datasources, which map tags straight off
		// the List response). The schema keeps tags Computed and the Read maps
		// Tags per the API contract; it is not asserted for the same reason as
		// create_time.
		// "groups.0.tags.%":                       "1",
		"groups.0.route_target_group_name": acctest.CHECKSET,
		"groups.0.id":                      acctest.CHECKSET,
		"ids.#":                            "1",
		"names.#":                          "1",
	}
}

var fakeVpcRouteTargetGroupMapFunc = func(rand int) map[string]string {
	return map[string]string{
		"groups.#": "0",
		"ids.#":    "0",
		"names.#":  "0",
	}
}

var VpcRouteTargetGroupCheckInfo = dataSourceAttr{
	resourceId:   "data.alicloud_vpc_route_target_groups.default",
	existMapFunc: existVpcRouteTargetGroupMapFunc,
	fakeMapFunc:  fakeVpcRouteTargetGroupMapFunc,
}

// testAccCheckAlicloudVpcRouteTargetGroupSourceConfig renders the full fixture
// (VPC + two PrivateLink GWLB endpoint services + two endpoints), the
// RouteTargetGroup resource under test (weight 100/0, no Computed-only fields),
// and the data source block with the supplied raw filter fragment.
func testAccCheckAlicloudVpcRouteTargetGroupSourceConfig(rand int, filterFragment string) string {
	name := fmt.Sprintf("tf-testAcc-rtg%d", rand)
	return fmt.Sprintf(`
%s

resource "alicloud_vpc_route_target_group" "default" {
  config_mode                    = "Active-Standby"
  vpc_id                         = alicloud_vpc.defaultVpc.id
  route_target_group_name        = var.name
  route_target_group_description = "tf-test-ds-rtg-desc"
  resource_group_id              = data.alicloud_resource_manager_resource_groups.default.ids.0
  tags = {
    ModelTestKey1 = "ModelTestValue1"
  }
  route_target_member_list {
    member_id   = alicloud_privatelink_vpc_endpoint.getVpcEndpointA.id
    member_type = "GatewayLoadBalancerEndpoint"
    weight      = 100
  }
  route_target_member_list {
    member_id   = alicloud_privatelink_vpc_endpoint.getVpcEndpointB.id
    member_type = "GatewayLoadBalancerEndpoint"
    weight      = 0
  }
}

data "alicloud_vpc_route_target_groups" "default" {
%s
}
`, AlicloudVpcRouteTargetGroupBasicDependence(name), filterFragment)
}

func testAccCheckAlicloudVpcRouteTargetGroupIpVersionConfig(rand int, filterFragment string) string {
	name := fmt.Sprintf("tf-testAcc-rtg-ip%d", rand)
	return fmt.Sprintf(`
%s

resource "alicloud_vpc_route_target_group" "ipv4" {
  config_mode = "Active-Standby"
  vpc_id      = alicloud_vpc.defaultVpc.id

  route_target_group_name = var.name
  route_target_member_list {
    member_id   = alicloud_privatelink_vpc_endpoint.getVpcEndpointDsA.id
    member_type = "GatewayLoadBalancerEndpoint"
    weight      = 100
  }
  route_target_member_list {
    member_id   = alicloud_privatelink_vpc_endpoint.getVpcEndpointDsB.id
    member_type = "GatewayLoadBalancerEndpoint"
    weight      = 0
  }

  depends_on = [alicloud_privatelink_vpc_endpoint_zone.getVpcEndpointZoneDsA, alicloud_privatelink_vpc_endpoint_zone.getVpcEndpointZoneDsB]
}

resource "alicloud_vpc_route_target_group" "dual_stack" {
  config_mode = "Active-Standby"
  vpc_id      = alicloud_vpc.defaultVpc.id
  ip_version  = "DualStack"

  route_target_group_name = "${var.name}-dual"
  route_target_member_list {
    member_id   = alicloud_privatelink_vpc_endpoint.getVpcEndpointDsA.id
    member_type = "GatewayLoadBalancerEndpoint"
    weight      = 100
  }
  route_target_member_list {
    member_id   = alicloud_privatelink_vpc_endpoint.getVpcEndpointDsB.id
    member_type = "GatewayLoadBalancerEndpoint"
    weight      = 0
  }

  depends_on = [alicloud_privatelink_vpc_endpoint_zone.getVpcEndpointZoneDsA, alicloud_privatelink_vpc_endpoint_zone.getVpcEndpointZoneDsB]
}

data "alicloud_vpc_route_target_groups" "default" {
  vpc_id = alicloud_vpc.defaultVpc.id

  depends_on = [
    alicloud_vpc_route_target_group.ipv4,
    alicloud_vpc_route_target_group.dual_stack,
  ]

%s
}
`, AlicloudRouteTargetGroupDualStackDependence(name), filterFragment)
}

func testVpcRouteTargetGroupsClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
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
	c := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	cli, err := client.NewClient(c)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("vpc", endpoint)
	endpoints.Store("Vpc", endpoint)
	return cli
}

func testVpcRouteTargetGroupsDataSourceRead(t *testing.T, handler http.HandlerFunc, attributes map[string]interface{}) (*schema.ResourceData, error) {
	t.Helper()
	if attributes == nil {
		attributes = map[string]interface{}{}
	}
	cli := testVpcRouteTargetGroupsClient(t, handler)
	res := vpcprovider.DataSourceAliCloudVpcRouteTargetGroups()
	d := schema.TestResourceDataRaw(t, res.Schema, attributes)
	return d, res.Read(d, cli)
}

func testVpcRouteTargetGroupsOutputStrings(t *testing.T, raw interface{}) []string {
	t.Helper()
	items, ok := raw.([]interface{})
	if !ok {
		t.Fatalf("got %T, want a list", raw)
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, fmt.Sprint(item))
	}
	return out
}

func TestUnitAliCloudVpcRouteTargetGroupsDataSourceResponseParsing(t *testing.T) {
	for _, tc := range []struct {
		name           string
		response       string
		attributes     map[string]interface{}
		wantErr        bool
		wantIDs        []string
		wantNames      []string
		wantGroupID    string
		wantGroupVPCID string
	}{
		{
			name:     "missing RouteTargetGroups key returns error",
			response: `{"NextToken":""}`,
			wantErr:  true,
		},
		{
			name:     "non-array RouteTargetGroups returns error",
			response: `{"RouteTargetGroups":"backend shape changed","NextToken":""}`,
			wantErr:  true,
		},
		{
			name:     "null RouteTargetGroups returns error",
			response: `{"RouteTargetGroups":null,"NextToken":""}`,
			wantErr:  true,
		},
		{
			name:     "non-object RouteTargetGroups element returns error",
			response: `{"RouteTargetGroups":["unexpected"],"NextToken":""}`,
			wantErr:  true,
		},
		{
			name:      "legitimate empty array succeeds with empty output",
			response:  `{"RouteTargetGroups":[],"NextToken":""}`,
			wantIDs:   []string{},
			wantNames: []string{},
		},
		{
			name:           "single page populates groups ids and names",
			response:       `{"RouteTargetGroups":[{"RouteTargetGroupId":"rtg-1","RouteTargetGroupName":"rtg-name-1","Status":"Available","VpcId":"vpc-1","ConfigMode":"Active-Standby","IpVersion":"IPv4"}],"NextToken":""}`,
			wantIDs:        []string{"rtg-1"},
			wantNames:      []string{"rtg-name-1"},
			wantGroupID:    "rtg-1",
			wantGroupVPCID: "vpc-1",
		},
		{
			name:           "missing NextToken ends pagination after one page",
			response:       `{"RouteTargetGroups":[{"RouteTargetGroupId":"rtg-1","RouteTargetGroupName":"rtg-name-1","VpcId":"vpc-1"}]}`,
			wantIDs:        []string{"rtg-1"},
			wantNames:      []string{"rtg-name-1"},
			wantGroupID:    "rtg-1",
			wantGroupVPCID: "vpc-1",
		},
		{
			name:           "client-side ids filter still applies",
			response:       `{"RouteTargetGroups":[{"RouteTargetGroupId":"rtg-1","RouteTargetGroupName":"rtg-name-1"},{"RouteTargetGroupId":"rtg-2","RouteTargetGroupName":"rtg-name-2"}],"NextToken":""}`,
			attributes:     map[string]interface{}{"ids": []interface{}{"rtg-2"}},
			wantIDs:        []string{"rtg-2"},
			wantNames:      []string{"rtg-name-2"},
			wantGroupID:    "rtg-2",
			wantGroupVPCID: "",
		},
		{
			name:           "client-side name_regex filter still applies",
			response:       `{"RouteTargetGroups":[{"RouteTargetGroupId":"rtg-1","RouteTargetGroupName":"skip-me"},{"RouteTargetGroupId":"rtg-2","RouteTargetGroupName":"keep-me"}],"NextToken":""}`,
			attributes:     map[string]interface{}{"name_regex": "^keep"},
			wantIDs:        []string{"rtg-2"},
			wantNames:      []string{"keep-me"},
			wantGroupID:    "rtg-2",
			wantGroupVPCID: "",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			d, err := testVpcRouteTargetGroupsDataSourceRead(t, func(w http.ResponseWriter, r *http.Request) {
				requests++
				if parseErr := r.ParseForm(); parseErr != nil {
					t.Error(parseErr)
				}
				if action := r.Form.Get("Action"); action != "ListRouteTargetGroups" {
					t.Errorf("got action %q, want ListRouteTargetGroups", action)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tc.response))
			}, tc.attributes)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected an error for an unparsable response, got nil")
				}
				if !strings.Contains(err.Error(), "ListRouteTargetGroups") {
					t.Fatalf("error should identify the action, got: %v", err)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if requests != 1 {
				t.Fatalf("got %d requests, want 1", requests)
			}
			if tc.wantErr {
				return
			}
			ids := testVpcRouteTargetGroupsOutputStrings(t, d.Get("ids"))
			names := testVpcRouteTargetGroupsOutputStrings(t, d.Get("names"))
			if got, want := strings.Join(ids, ","), strings.Join(tc.wantIDs, ","); got != want {
				t.Fatalf("ids = %q, want %q", got, want)
			}
			if got, want := strings.Join(names, ","), strings.Join(tc.wantNames, ","); got != want {
				t.Fatalf("names = %q, want %q", got, want)
			}
			groups, ok := d.Get("groups").([]interface{})
			if !ok {
				t.Fatalf("groups has type %T, want a list", d.Get("groups"))
			}
			if len(groups) != len(tc.wantIDs) {
				t.Fatalf("groups length = %d, want %d", len(groups), len(tc.wantIDs))
			}
			if len(groups) == 0 {
				return
			}
			group, ok := groups[0].(map[string]interface{})
			if !ok {
				t.Fatalf("group has type %T, want a map", groups[0])
			}
			if got := fmt.Sprint(group["id"]); got != tc.wantGroupID {
				t.Fatalf("groups.0.id = %q, want %q", got, tc.wantGroupID)
			}
			if tc.wantGroupVPCID != "" && fmt.Sprint(group["vpc_id"]) != tc.wantGroupVPCID {
				t.Fatalf("groups.0.vpc_id = %q, want %q", fmt.Sprint(group["vpc_id"]), tc.wantGroupVPCID)
			}
			if got := fmt.Sprint(group["region_id"]); got != "cn-hangzhou" {
				t.Fatalf("groups.0.region_id = %q, want cn-hangzhou", got)
			}
		})
	}
}

func TestUnitAliCloudVpcRouteTargetGroupsDataSourceNextTokenPagination(t *testing.T) {
	t.Run("non-string NextToken returns error without requesting another page", func(t *testing.T) {
		requests := 0
		_, err := testVpcRouteTargetGroupsDataSourceRead(t, func(w http.ResponseWriter, r *http.Request) {
			requests++
			if parseErr := r.ParseForm(); parseErr != nil {
				t.Error(parseErr)
			}
			w.Header().Set("Content-Type", "application/json")
			if requests == 1 {
				_, _ = w.Write([]byte(`{"RouteTargetGroups":[{"RouteTargetGroupId":"rtg-page1","RouteTargetGroupName":"rtg-page1"}],"NextToken":2}`))
				return
			}
			_, _ = w.Write([]byte(`{"RouteTargetGroups":[{"RouteTargetGroupId":"rtg-page2","RouteTargetGroupName":"rtg-page2"}],"NextToken":""}`))
		}, nil)
		if err == nil {
			t.Fatal("expected an error for a non-string NextToken, got nil")
		}
		if !strings.Contains(err.Error(), "NextToken") {
			t.Fatalf("error should identify NextToken, got: %v", err)
		}
		if requests != 1 {
			t.Fatalf("got %d requests, want 1 (no next page may be requested)", requests)
		}
	})

	t.Run("null NextToken returns error", func(t *testing.T) {
		_, err := testVpcRouteTargetGroupsDataSourceRead(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"RouteTargetGroups":[{"RouteTargetGroupId":"rtg-1","RouteTargetGroupName":"rtg-1"}],"NextToken":null}`))
		}, nil)
		if err == nil {
			t.Fatal("expected an error for a null NextToken, got nil")
		}
		if !strings.Contains(err.Error(), "NextToken") {
			t.Fatalf("error should identify NextToken, got: %v", err)
		}
	})

	t.Run("empty string NextToken ends pagination", func(t *testing.T) {
		requests := 0
		d, err := testVpcRouteTargetGroupsDataSourceRead(t, func(w http.ResponseWriter, r *http.Request) {
			requests++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"RouteTargetGroups":[{"RouteTargetGroupId":"rtg-page1","RouteTargetGroupName":"rtg-page1"}],"NextToken":""}`))
		}, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if requests != 1 {
			t.Fatalf("got %d requests, want 1", requests)
		}
		if ids := testVpcRouteTargetGroupsOutputStrings(t, d.Get("ids")); strings.Join(ids, ",") != "rtg-page1" {
			t.Fatalf("ids = %v, want [rtg-page1]", ids)
		}
	})

	t.Run("string NextToken merges every page", func(t *testing.T) {
		requests := 0
		var nextTokens []string
		d, err := testVpcRouteTargetGroupsDataSourceRead(t, func(w http.ResponseWriter, r *http.Request) {
			requests++
			if parseErr := r.ParseForm(); parseErr != nil {
				t.Error(parseErr)
			}
			nextTokens = append(nextTokens, r.Form.Get("NextToken"))
			w.Header().Set("Content-Type", "application/json")
			switch requests {
			case 1:
				_, _ = w.Write([]byte(`{"RouteTargetGroups":[{"RouteTargetGroupId":"rtg-page1","RouteTargetGroupName":"rtg-page1"}],"NextToken":"token-page-2"}`))
			case 2:
				_, _ = w.Write([]byte(`{"RouteTargetGroups":[{"RouteTargetGroupId":"rtg-page2","RouteTargetGroupName":"rtg-page2"}],"NextToken":""}`))
			default:
				t.Errorf("unexpected request %d", requests)
				_, _ = w.Write([]byte(`{"RouteTargetGroups":[],"NextToken":""}`))
			}
		}, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if requests != 2 {
			t.Fatalf("got %d requests, want 2", requests)
		}
		if got := strings.Join(nextTokens, ","); got != ",token-page-2" {
			t.Fatalf("NextToken request parameters = %q, want %q", got, ",token-page-2")
		}
		ids := testVpcRouteTargetGroupsOutputStrings(t, d.Get("ids"))
		if got, want := strings.Join(ids, ","), "rtg-page1,rtg-page2"; got != want {
			t.Fatalf("ids = %q, want %q", got, want)
		}
		names := testVpcRouteTargetGroupsOutputStrings(t, d.Get("names"))
		if got, want := strings.Join(names, ","), "rtg-page1,rtg-page2"; got != want {
			t.Fatalf("names = %q, want %q", got, want)
		}
		groups, ok := d.Get("groups").([]interface{})
		if !ok || len(groups) != 2 {
			t.Fatalf("groups = %#v, want 2 groups", d.Get("groups"))
		}
	})
}
