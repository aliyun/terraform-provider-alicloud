package privatelink_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	privatelink "github.com/aliyun/terraform-provider-alicloud/alicloud/service/privatelink"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAlicloudPrivatelinkVpcEndpointServiceUsersDataSource(t *testing.T) {
	resourceId := "data.alicloud_privatelink_vpc_endpoint_service_users.default"
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccPrivatelinkVpcEndpointServiceUsers%d", rand)
	testAccConfig := acctest.DataSourceTestAccConfigFunc(resourceId, name, dataSourcePrivatelinkVpcEndpointServiceUsersDependence)

	existConf := testAccConfig(map[string]interface{}{
		"service_id": "${alicloud_privatelink_vpc_endpoint_service_user.default.service_id}",
		"user_id":    "${alicloud_privatelink_vpc_endpoint_service_user.default.user_id}",
	})
	noMatchConf := testAccConfig(map[string]interface{}{
		"service_id": "${alicloud_privatelink_vpc_endpoint_service_user.default.service_id}",
		"user_id":    "9999999999999999",
	})

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.PrivateLinkRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: existConf,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "users.#", "1"),
					resource.TestCheckResourceAttrPair(resourceId, "ids.0", "alicloud_privatelink_vpc_endpoint_service_user.default", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "users.0.id", "alicloud_privatelink_vpc_endpoint_service_user.default", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "users.0.user_id", "alicloud_ram_user.user", "id"),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources["alicloud_ram_user.user"]
						if !ok || rs.Primary == nil || rs.Primary.ID == "" {
							return fmt.Errorf("ram user not found in state")
						}
						ds, ok := s.RootModule().Resources[resourceId]
						if !ok || ds.Primary == nil {
							return fmt.Errorf("data source not found in state")
						}
						want := fmt.Sprintf("acs:ram:*:%s:*", rs.Primary.ID)
						if got := ds.Primary.Attributes["users.0.user_arn"]; got != want {
							return fmt.Errorf("users.0.user_arn = %q, want %q", got, want)
						}
						return nil
					},
				),
			},
			{
				Config: noMatchConf,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "users.#", "0"),
				),
			},
		},
	})
}

// TestAccAlicloudPrivatelinkVpcEndpointServiceUsersDataSourceUserArns covers
// the user_list_type = "UserARNs" view with the user_arn point-query filter.
//
// The dependence creates a wildcard ("*") whitelist entry, which opens the
// endpoint service to every account while it exists, so the TestCase is
// written by hand instead of via DataSourceTestCheckWithPreCheck (which
// cannot declare CheckDestroy): destroy must be verified to have removed
// both the whitelist entry and its host service, so an interrupted run
// cannot leave the wildcard entry behind unnoticed.
func TestAccAlicloudPrivatelinkVpcEndpointServiceUsersDataSourceUserArns(t *testing.T) {
	var service, user map[string]interface{}
	serviceCheck := acctest.ResourceCheckInitWithDescribeMethod(
		"alicloud_privatelink_vpc_endpoint_service.default", &service, func() interface{} {
			return privatelink.NewService(acctest.Provider.Meta().(*client.AliyunClient))
		}, "DescribePrivatelinkVpcEndpointService")
	userCheck := acctest.ResourceCheckInitWithDescribeMethod(
		"alicloud_privatelink_vpc_endpoint_service_user.default", &user, func() interface{} {
			return privatelink.NewService(acctest.Provider.Meta().(*client.AliyunClient))
		}, "DescribePrivatelinkVpcEndpointServiceUser")

	resourceId := "data.alicloud_privatelink_vpc_endpoint_service_users.default"
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccPrivatelinkVpcEndpointServiceUsersArns%d", rand)
	testAccConfig := acctest.DataSourceTestAccConfigFunc(resourceId, name, dataSourcePrivatelinkVpcEndpointServiceUsersArnsDependence)
	userArnsConf := testAccConfig(map[string]interface{}{
		"service_id":     "${alicloud_privatelink_vpc_endpoint_service_user.default.service_id}",
		"user_list_type": "UserARNs",
		"user_arn":       "*",
	})
	noMatchConf := testAccConfig(map[string]interface{}{
		"service_id":     "${alicloud_privatelink_vpc_endpoint_service_user.default.service_id}",
		"user_list_type": "UserARNs",
		"user_arn":       "acs:ram:*:9999999999999999:*",
	})

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.PrivateLinkRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			userCheck.CheckResourceDestroy(),
			serviceCheck.CheckResourceDestroy(),
		),
		Steps: []resource.TestStep{
			{
				Config: userArnsConf,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(resourceId, "ids.0", "alicloud_privatelink_vpc_endpoint_service_user.default", "id"),
					resource.TestCheckResourceAttr(resourceId, "users.#", "1"),
					resource.TestCheckResourceAttrPair(resourceId, "users.0.id", "alicloud_privatelink_vpc_endpoint_service_user.default", "id"),
					resource.TestCheckResourceAttr(resourceId, "users.0.user_arn", "*"),
				),
			},
			{
				Config: noMatchConf,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "users.#", "0"),
				),
			},
		},
	})
}

func dataSourcePrivatelinkVpcEndpointServiceUsersArnsDependence(name string) string {
	return fmt.Sprintf(`
	resource "alicloud_privatelink_vpc_endpoint_service" "default" {
		service_description = "%[1]s"
		connect_bandwidth = 103
		auto_accept_connection = false
	}
    resource "alicloud_privatelink_vpc_endpoint_service_user" "default" {
        service_id = alicloud_privatelink_vpc_endpoint_service.default.id
        user_arn = "*"
    }
	`, name)
}

func dataSourcePrivatelinkVpcEndpointServiceUsersDependence(name string) string {
	return fmt.Sprintf(`
	resource "alicloud_ram_user" "user" {
	    name         = "%[1]s"
	    display_name = "user_display_name"
	    mobile       = "86-18688888888"
	    email        = "hello.uuu@aaa.com"
	    comments     = "yoyoyo"
	}
	data "alicloud_vpcs" "default" {
	    name_regex = "^default-NODELETING$"
	}
	resource "alicloud_security_group" "default" {
	    name        = "tf-testAcc-for-privatelink"
	    description = "privatelink test security group"
	    vpc_id      = data.alicloud_vpcs.default.ids.0
	}
	resource "alicloud_privatelink_vpc_endpoint_service" "default" {
		service_description = "%[1]s"
		connect_bandwidth = 103
		auto_accept_connection = false
	}
    resource "alicloud_privatelink_vpc_endpoint_service_user" "default" {
        service_id = alicloud_privatelink_vpc_endpoint_service.default.id
        user_id = alicloud_ram_user.user.id
	}
	`, name)
}

type vpcEndpointServiceUsersRecorder struct {
	mu    sync.Mutex
	forms []url.Values
}

func (r *vpcEndpointServiceUsersRecorder) record(form url.Values) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.forms = append(r.forms, form)
}

func (r *vpcEndpointServiceUsersRecorder) snapshot() []url.Values {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]url.Values, len(r.forms))
	copy(out, r.forms)
	return out
}

func vpcEndpointServiceUsersTestClient(t *testing.T, handler func(action string, form url.Values) (int, interface{})) (*client.AliyunClient, *vpcEndpointServiceUsersRecorder) {
	t.Helper()
	recorder := &vpcEndpointServiceUsersRecorder{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		recorder.record(r.Form)
		status, body := handler(r.Form.Get("Action"), r.Form)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if body != nil {
			if err := json.NewEncoder(w).Encode(body); err != nil {
				t.Errorf("encode response: %v", err)
			}
		}
	}))
	t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("test-access-key-id").
		SetAccessKeySecret("test-access-key-secret"))
	if err != nil {
		t.Fatalf("build credential: %v", err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	endpoints := new(sync.Map)
	endpoints.Store("privatelink", endpoint)
	cfg := &config.Config{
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
	c, err := client.NewClient(cfg)
	if err != nil {
		t.Fatalf("build client: %v", err)
	}
	return c, recorder
}

func vpcEndpointServiceUsersReadForTest(t *testing.T, c *client.AliyunClient, attrs map[string]interface{}) (*schema.ResourceData, error) {
	t.Helper()
	input := map[string]interface{}{"service_id": "epsrv-test"}
	for k, v := range attrs {
		input[k] = v
	}
	ds := privatelink.DataSourceVpcEndpointServiceUsers()
	d := schema.TestResourceDataRaw(t, ds.Schema, input)
	return d, ds.Read(d, c)
}

func TestUnitPrivatelinkVpcEndpointServiceUsersReadPagination(t *testing.T) {
	var calls int32
	c, recorder := vpcEndpointServiceUsersTestClient(t, func(action string, form url.Values) (int, interface{}) {
		if action != "ListVpcEndpointServiceUsers" {
			t.Errorf("action = %q, want ListVpcEndpointServiceUsers", action)
		}
		if got := form.Get("ServiceId"); got != "epsrv-test" {
			t.Errorf("ServiceId = %q, want epsrv-test", got)
		}
		if got := form.Get("UserListType"); got != "Users" {
			t.Errorf("UserListType = %q, want Users", got)
		}
		if got := form.Get("MaxResults"); got != "50" {
			t.Errorf("MaxResults = %q, want 50", got)
		}
		atomic.AddInt32(&calls, 1)
		switch form.Get("NextToken") {
		case "":
			return http.StatusOK, map[string]interface{}{
				"RequestId": "req-page-1",
				"Users":     []interface{}{map[string]interface{}{"UserId": "1001"}},
				"NextToken": "token-2",
			}
		case "token-2":
			return http.StatusOK, map[string]interface{}{
				"RequestId": "req-page-2",
				"Users":     []interface{}{map[string]interface{}{"UserId": 1002}},
				"NextToken": "",
			}
		default:
			t.Errorf("unexpected NextToken %q", form.Get("NextToken"))
			return http.StatusOK, map[string]interface{}{"Users": []interface{}{}}
		}
	})

	d, err := vpcEndpointServiceUsersReadForTest(t, c, map[string]interface{}{"user_list_type": "Users"})
	if err != nil {
		t.Fatalf("Read returned error: %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Fatalf("requests = %d, want 2", got)
	}
	forms := recorder.snapshot()
	if len(forms) != 2 {
		t.Fatalf("recorded forms = %d, want 2", len(forms))
	}
	if got := forms[1].Get("NextToken"); got != "token-2" {
		t.Fatalf("second request NextToken = %q, want token-2", got)
	}
	ids := d.Get("ids").([]interface{})
	if len(ids) != 2 || ids[0] != "epsrv-test:1001" || ids[1] != "epsrv-test:1002" {
		t.Fatalf("ids = %#v", ids)
	}
	users := d.Get("users").([]interface{})
	if len(users) != 2 {
		t.Fatalf("users = %#v", users)
	}
	first := users[0].(map[string]interface{})
	if first["id"] != "epsrv-test:1001" || first["user_id"] != "1001" || first["user_arn"] != "acs:ram:*:1001:*" {
		t.Fatalf("users[0] = %#v", first)
	}
	second := users[1].(map[string]interface{})
	if second["id"] != "epsrv-test:1002" || second["user_id"] != "1002" {
		t.Fatalf("users[1] = %#v", second)
	}
	if d.Id() == "" {
		t.Fatal("data source id was not set")
	}
}

func TestUnitPrivatelinkVpcEndpointServiceUsersReadMergesViews(t *testing.T) {
	c, _ := vpcEndpointServiceUsersTestClient(t, func(action string, form url.Values) (int, interface{}) {
		switch form.Get("UserListType") {
		case "Users":
			return http.StatusOK, map[string]interface{}{
				"RequestId": "req-users",
				"Users":     []interface{}{map[string]interface{}{"UserId": 1001}},
			}
		case "UserARNs":
			return http.StatusOK, map[string]interface{}{
				"RequestId": "req-arns",
				"UserARNs": []interface{}{
					map[string]interface{}{"UserARN": "acs:ram:*:1001:*"},
					map[string]interface{}{"UserARN": "*"},
				},
			}
		default:
			t.Errorf("unexpected UserListType %q", form.Get("UserListType"))
			return http.StatusOK, map[string]interface{}{}
		}
	})

	d, err := vpcEndpointServiceUsersReadForTest(t, c, nil)
	if err != nil {
		t.Fatalf("Read returned error: %v", err)
	}
	ids := d.Get("ids").([]interface{})
	if len(ids) != 2 || ids[0] != "epsrv-test:1001" || ids[1] != "epsrv-test::*" {
		t.Fatalf("ids = %#v", ids)
	}
	users := d.Get("users").([]interface{})
	if len(users) != 2 {
		t.Fatalf("users = %#v", users)
	}
	first := users[0].(map[string]interface{})
	if first["id"] != "epsrv-test:1001" || first["user_id"] != "1001" || first["user_arn"] != "acs:ram:*:1001:*" {
		t.Fatalf("users[0] = %#v", first)
	}
	second := users[1].(map[string]interface{})
	if second["id"] != "epsrv-test::*" || second["user_arn"] != "*" {
		t.Fatalf("users[1] = %#v", second)
	}
}

func TestUnitPrivatelinkVpcEndpointServiceUsersReadTerminatesWithoutNextToken(t *testing.T) {
	t.Run("missingKey", func(t *testing.T) {
		c, _ := vpcEndpointServiceUsersTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{
				"RequestId": "req-final",
				"Users":     []interface{}{map[string]interface{}{"UserId": "1001"}},
			}
		})
		d, err := vpcEndpointServiceUsersReadForTest(t, c, map[string]interface{}{"user_list_type": "Users"})
		if err != nil {
			t.Fatalf("Read returned error: %v", err)
		}
		if ids := d.Get("ids").([]interface{}); len(ids) != 1 || ids[0] != "epsrv-test:1001" {
			t.Fatalf("ids = %#v", ids)
		}
	})

	t.Run("emptyResult", func(t *testing.T) {
		var calls int32
		c, _ := vpcEndpointServiceUsersTestClient(t, func(action string, form url.Values) (int, interface{}) {
			atomic.AddInt32(&calls, 1)
			return http.StatusOK, map[string]interface{}{
				"RequestId": "req-empty",
				"Users":     []interface{}{},
			}
		})
		d, err := vpcEndpointServiceUsersReadForTest(t, c, map[string]interface{}{"user_list_type": "Users"})
		if err != nil {
			t.Fatalf("Read returned error: %v", err)
		}
		if got := atomic.LoadInt32(&calls); got != 1 {
			t.Fatalf("requests = %d, want 1", got)
		}
		if ids := d.Get("ids").([]interface{}); len(ids) != 0 {
			t.Fatalf("ids = %#v", ids)
		}
		if users := d.Get("users").([]interface{}); len(users) != 0 {
			t.Fatalf("users = %#v", users)
		}
	})

	t.Run("supplementaryMissingKeyKeepsPaging", func(t *testing.T) {
		var arnCalls int32
		c, _ := vpcEndpointServiceUsersTestClient(t, func(action string, form url.Values) (int, interface{}) {
			if form.Get("UserListType") == "Users" {
				return http.StatusOK, map[string]interface{}{
					"RequestId": "req-users",
					"Users":     []interface{}{map[string]interface{}{"UserId": "1001"}},
				}
			}
			arnCalls++
			if form.Get("NextToken") == "" {
				return http.StatusOK, map[string]interface{}{"RequestId": "req-arns-1", "NextToken": "arns-2"}
			}
			return http.StatusOK, map[string]interface{}{
				"RequestId": "req-arns-2",
				"UserARNs":  []interface{}{map[string]interface{}{"UserARN": "acs:ram:*:2002:*"}},
			}
		})
		d, err := vpcEndpointServiceUsersReadForTest(t, c, nil)
		if err != nil {
			t.Fatalf("Read returned error: %v", err)
		}
		if got := atomic.LoadInt32(&arnCalls); got != 2 {
			t.Fatalf("UserARNs requests = %d, want 2", got)
		}
		ids := d.Get("ids").([]interface{})
		if len(ids) != 2 || ids[0] != "epsrv-test:1001" || ids[1] != "epsrv-test:2002" {
			t.Fatalf("ids = %#v", ids)
		}
	})

	t.Run("requiredMissingKey", func(t *testing.T) {
		c, _ := vpcEndpointServiceUsersTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"RequestId": "req-no-users"}
		})
		_, err := vpcEndpointServiceUsersReadForTest(t, c, map[string]interface{}{"user_list_type": "Users"})
		if err == nil {
			t.Fatal("Read succeeded without the required Users key")
		}
	})
}

func TestUnitPrivatelinkVpcEndpointServiceUsersReadRejectsMalformedNextToken(t *testing.T) {
	cases := []struct {
		name  string
		value interface{}
	}{
		{"number", 123},
		{"object", map[string]interface{}{"token": "next"}},
		{"array", []interface{}{"next"}},
		{"null", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int32
			c, recorder := vpcEndpointServiceUsersTestClient(t, func(action string, form url.Values) (int, interface{}) {
				atomic.AddInt32(&calls, 1)
				return http.StatusOK, map[string]interface{}{
					"RequestId": "req-malformed",
					"Users":     []interface{}{map[string]interface{}{"UserId": "1001"}},
					"NextToken": tc.value,
				}
			})
			d, err := vpcEndpointServiceUsersReadForTest(t, c, map[string]interface{}{"user_list_type": "Users"})
			if err == nil {
				t.Fatal("Read succeeded with malformed NextToken")
			}
			if !strings.Contains(err.Error(), "NextToken") {
				t.Fatalf("error does not mention NextToken: %v", err)
			}
			if got := atomic.LoadInt32(&calls); got != 1 {
				t.Fatalf("requests = %d, want 1", got)
			}
			if len(recorder.snapshot()) != 1 {
				t.Fatalf("recorded forms = %d, want 1", len(recorder.snapshot()))
			}
			if d.Id() != "" {
				t.Fatalf("data source id was set on malformed response: %q", d.Id())
			}
		})
	}
}

func TestUnitPrivatelinkVpcEndpointServiceUsersReadRejectsNonArrayListValue(t *testing.T) {
	cases := []struct {
		name     string
		listType string
		response map[string]interface{}
	}{
		{
			name:     "requiredUsersString",
			listType: "Users",
			response: map[string]interface{}{"RequestId": "req-bad-users", "Users": "not-an-array"},
		},
		{
			name:     "requiredUsersObject",
			listType: "Users",
			response: map[string]interface{}{"RequestId": "req-bad-users", "Users": map[string]interface{}{"UserId": "1001"}},
		},
		{
			name:     "requiredUsersNull",
			listType: "Users",
			response: map[string]interface{}{"RequestId": "req-bad-users", "Users": nil},
		},
		{
			name:     "requiredUserArnsNumber",
			listType: "UserARNs",
			response: map[string]interface{}{"RequestId": "req-bad-arns", "UserARNs": 123},
		},
		{
			name:     "supplementaryUserArnsString",
			listType: "",
			response: map[string]interface{}{"RequestId": "req-bad-arns", "UserARNs": "not-an-array"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int32
			c, _ := vpcEndpointServiceUsersTestClient(t, func(action string, form url.Values) (int, interface{}) {
				atomic.AddInt32(&calls, 1)
				if tc.listType == "" && form.Get("UserListType") == "Users" {
					return http.StatusOK, map[string]interface{}{
						"RequestId": "req-users",
						"Users":     []interface{}{map[string]interface{}{"UserId": "1001"}},
					}
				}
				return http.StatusOK, tc.response
			})
			attrs := map[string]interface{}{}
			if tc.listType != "" {
				attrs["user_list_type"] = tc.listType
			}
			d, err := vpcEndpointServiceUsersReadForTest(t, c, attrs)
			if err == nil {
				t.Fatal("Read succeeded with a non-array list value")
			}
			if !strings.Contains(err.Error(), "want an array") {
				t.Fatalf("unexpected error: %v", err)
			}
			if d.Id() != "" {
				t.Fatalf("data source id was set on malformed response: %q", d.Id())
			}
			if tc.listType == "" {
				if got := atomic.LoadInt32(&calls); got != 2 {
					t.Fatalf("requests = %d, want 2", got)
				}
			}
		})
	}
}

func TestUnitPrivatelinkVpcEndpointServiceUsersReadRejectsRepeatedNextToken(t *testing.T) {
	var calls int32
	c, recorder := vpcEndpointServiceUsersTestClient(t, func(action string, form url.Values) (int, interface{}) {
		call := atomic.AddInt32(&calls, 1)
		if call > 5 {
			t.Errorf("pagination kept requesting past a repeated NextToken: call %d", call)
			return http.StatusBadRequest, map[string]interface{}{"Code": "Runaway"}
		}
		return http.StatusOK, map[string]interface{}{
			"RequestId": "req-repeat",
			"Users":     []interface{}{map[string]interface{}{"UserId": "1001"}},
			"NextToken": "same-token",
		}
	})

	d, err := vpcEndpointServiceUsersReadForTest(t, c, map[string]interface{}{"user_list_type": "Users"})
	if err == nil {
		t.Fatal("Read succeeded with a repeated NextToken")
	}
	if !strings.Contains(err.Error(), "repeated NextToken") {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Fatalf("requests = %d, want 2", got)
	}
	if forms := recorder.snapshot(); len(forms) != 2 || forms[1].Get("NextToken") != "same-token" {
		t.Fatalf("recorded forms = %#v", forms)
	}
	if d.Id() != "" {
		t.Fatalf("data source id was set on repeated-token response: %q", d.Id())
	}
}

func TestUnitPrivatelinkVpcEndpointServiceUsersReadPaginationCap(t *testing.T) {
	const maxPages = 100
	var calls int32
	c, recorder := vpcEndpointServiceUsersTestClient(t, func(action string, form url.Values) (int, interface{}) {
		call := atomic.AddInt32(&calls, 1)
		return http.StatusOK, map[string]interface{}{
			"RequestId": "req-cap",
			"Users":     []interface{}{map[string]interface{}{"UserId": fmt.Sprint(call)}},
			"NextToken": fmt.Sprintf("token-%d", call),
		}
	})

	d, err := vpcEndpointServiceUsersReadForTest(t, c, map[string]interface{}{"user_list_type": "Users"})
	if err == nil {
		t.Fatal("Read succeeded without reaching the pagination cap")
	}
	if !strings.Contains(err.Error(), "pagination exceeded") {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != maxPages {
		t.Fatalf("requests = %d, want %d", got, maxPages)
	}
	forms := recorder.snapshot()
	if len(forms) != maxPages {
		t.Fatalf("recorded forms = %d, want %d", len(forms), maxPages)
	}
	if got := forms[maxPages-1].Get("NextToken"); got != fmt.Sprintf("token-%d", maxPages-1) {
		t.Fatalf("last request NextToken = %q, want token-%d", got, maxPages-1)
	}
	if d.Id() != "" {
		t.Fatalf("data source id was set on capped pagination: %q", d.Id())
	}
}
