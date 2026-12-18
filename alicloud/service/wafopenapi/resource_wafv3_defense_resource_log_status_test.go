package wafopenapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/wafopenapi"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// errWafv3DefenseResourceLogStatusFixtureUnavailable marks account prerequisites
// the test cannot provision. Such cases skip instead of failing as a regression.
var errWafv3DefenseResourceLogStatusFixtureUnavailable = errors.New("WAF log status fixture is unavailable")

// TestUnitWafv3DefenseResourceLogStatusPagination pins the existence-list
// pagination: every page must be collected up to TotalCount, a short page is
// not proof of the end, and an empty page before TotalCount must fail instead
// of shrinking the set (which would read as an absent object).
func TestUnitWafv3DefenseResourceLogStatusPagination(t *testing.T) {
	objects := func(prefix string, count int, instanceId string) []interface{} {
		result := make([]interface{}, 0, count)
		for i := 0; i < count; i++ {
			result = append(result, map[string]interface{}{
				"Resource":   fmt.Sprintf("%s-%03d", prefix, i),
				"InstanceId": instanceId,
			})
		}
		return result
	}
	page := func(total int, items []interface{}) map[string]interface{} {
		if items == nil {
			items = []interface{}{}
		}
		return map[string]interface{}{"TotalCount": total, "Resources": items}
	}

	cases := []struct {
		name    string
		pages   map[int]map[string]interface{}
		want    int
		wantErr string
	}{
		{
			name: "collects two pages until total count",
			pages: map[int]map[string]interface{}{
				1: page(150, objects("first", 100, "waf-test")),
				2: page(150, objects("second", 50, "waf-test")),
			},
			want: 150,
		},
		{
			name: "short first page is not the end when total is larger",
			pages: map[int]map[string]interface{}{
				1: page(3, objects("first", 2, "waf-test")),
				2: page(3, objects("second", 1, "waf-test")),
			},
			want: 3,
		},
		{
			name: "empty page before total count fails",
			pages: map[int]map[string]interface{}{
				1: page(150, objects("obj", 100, "waf-test")),
				2: page(150, nil),
			},
			wantErr: "incomplete WAF 3.0 protection object listing",
		},
		{
			name: "single page",
			pages: map[int]map[string]interface{}{
				1: page(2, objects("obj", 2, "waf-test")),
			},
			want: 2,
		},
		{
			name: "empty instance",
			pages: map[int]map[string]interface{}{
				1: page(0, nil),
			},
			want: 0,
		},
		{
			name: "object of another instance fails",
			pages: map[int]map[string]interface{}{
				1: page(1, objects("obj", 1, "another-instance")),
			},
			wantErr: "while listing instance",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				form := make(map[string]string, len(r.PostForm)+len(r.URL.Query()))
				for k := range r.PostForm {
					form[k] = r.PostForm.Get(k)
				}
				for k := range r.URL.Query() {
					if _, ok := form[k]; !ok {
						form[k] = r.URL.Query().Get(k)
					}
				}
				if form["Action"] != "DescribeDefenseResources" {
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{}`))
					return
				}
				pageNumber, _ := strconv.Atoi(form["PageNumber"])
				body, ok := tc.pages[pageNumber]
				if !ok {
					body = page(0, nil)
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(body)
			}))
			defer server.Close()

			client := newWafv3WireClient(t, strings.TrimPrefix(server.URL, "http://"))
			names, err := wafopenapi.NewWafOpenapiService(client).DescribeWafv3DefenseResourceNames(context.Background(), "waf-test")
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("DescribeWafv3DefenseResourceNames failed: %v", err)
			}
			if len(names) != tc.want {
				t.Fatalf("collected %d names, want %d", len(names), tc.want)
			}
		})
	}
}

// testAccWafv3DefenseResourceLogStatusPreCheck gates the cloud reads on TF_ACC
// and configures the shared provider. PreCheck runs before any Terraform
// command, so the provider meta is still nil when a fixture is read.
func testAccWafv3DefenseResourceLogStatusPreCheck(t *testing.T) *tfclient.AliyunClient {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC must be set for acceptance tests")
	}
	acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
	acctest.PreCheck(t)
	return testAccWafv3DefenseResourceLogStatusClient(t)
}

func testAccWafv3DefenseResourceLogStatusUnavailable(t *testing.T, err error) {
	t.Helper()
	if errors.Is(err, errWafv3DefenseResourceLogStatusFixtureUnavailable) {
		t.Skipf("skipping %s: %v", t.Name(), err)
	}
	t.Fatalf("preparing the WAF 3.0 protection object fixture: %v", err)
}

// testAccWafv3DefenseResourceLogStatusInstance returns only the instance ID.
// Cases that never touch a protection object use it, so the three parallel
// cases in this package cannot race on a borrowed object.
func testAccWafv3DefenseResourceLogStatusInstance(t *testing.T) (string, *tfclient.AliyunClient) {
	t.Helper()
	client := testAccWafv3DefenseResourceLogStatusPreCheck(t)
	instanceId, err := testAccWafv3DefenseResourceLogStatusInstanceId(client)
	if err != nil {
		testAccWafv3DefenseResourceLogStatusUnavailable(t, err)
	}
	return instanceId, client
}

// testAccWafv3DefenseResourceLogStatusObject borrows an existing protection
// object read-only: it proves log service is enabled but never writes the
// switch, so it needs no cleanup that could race with the mutating case.
func testAccWafv3DefenseResourceLogStatusObject(t *testing.T) (string, string, *tfclient.AliyunClient) {
	t.Helper()
	instanceId, client := testAccWafv3DefenseResourceLogStatusInstance(t)
	resourceName, err := testAccWafv3DefenseResourceLogStatusFindObject(client, instanceId)
	if err != nil {
		testAccWafv3DefenseResourceLogStatusUnavailable(t, err)
	}
	if _, found, err := testAccWafv3DefenseResourceLogStatusRead(client, instanceId, resourceName); err != nil || !found {
		testAccWafv3DefenseResourceLogStatusUnavailable(t, testAccWafv3DefenseResourceLogStatusReadError(instanceId, resourceName, err, found))
	}
	return instanceId, resourceName, client
}

// testAccWafv3DefenseResourceLogStatusClient configures the shared provider from
// the environment the way the test harness will. PreCheck runs before any
// Terraform command, so the provider meta is still nil when the fixture is read.
func testAccWafv3DefenseResourceLogStatusClient(t *testing.T) *tfclient.AliyunClient {
	t.Helper()
	if acctest.Provider.Meta() == nil {
		raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"region": os.Getenv("ALICLOUD_REGION")})
		if diagnostics := acctest.Provider.Configure(context.Background(), raw); diagnostics.HasError() {
			t.Fatalf("configuring the provider for the protection object fixture: %v", diagnostics)
		}
	}
	meta := acctest.Provider.Meta()
	if meta == nil {
		t.Fatal("the provider meta is not available after configuring it for the protection object fixture")
	}
	return meta.(*tfclient.AliyunClient)
}

// testAccWafv3DefenseResourceLogStatusReadError classifies a fixture status
// read: an unsupported log service or a missing result is an environment
// prerequisite, anything else is a real error.
func testAccWafv3DefenseResourceLogStatusReadError(instanceId, resourceName string, err error, found bool) error {
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"Log.Control.LogServiceNotSupport"}) {
			return fmt.Errorf("%w: the WAF 3.0 instance %q has no log service: %v", errWafv3DefenseResourceLogStatusFixtureUnavailable, instanceId, err)
		}
		return fmt.Errorf("reading the log status of protection object %q: %w", resourceName, err)
	}
	if !found {
		return fmt.Errorf("%w: DescribeResourceLogStatus returned no result for protection object %q", errWafv3DefenseResourceLogStatusFixtureUnavailable, resourceName)
	}
	return nil
}

func testAccWafv3DefenseResourceLogStatusInstanceId(client *tfclient.AliyunClient) (string, error) {
	instanceResponse, err := client.RpcPost("waf-openapi", "2021-10-01", "DescribeInstance", nil, map[string]interface{}{
		"RegionId": client.RegionId,
	}, false)
	if err != nil {
		return "", fmt.Errorf("calling DescribeInstance: %w", err)
	}
	instanceId, _ := instanceResponse["InstanceId"].(string)
	if instanceId == "" {
		return "", fmt.Errorf("%w: the test account has no WAF 3.0 instance in %s", errWafv3DefenseResourceLogStatusFixtureUnavailable, client.RegionId)
	}
	return instanceId, nil
}

// testAccWafv3DefenseResourceLogStatusFindObject prefers an ALB protection
// object because that is the object customers enable log collection on.
func testAccWafv3DefenseResourceLogStatusFindObject(client *tfclient.AliyunClient, instanceId string) (string, error) {
	resourceName := ""
	for _, product := range []string{"alb", ""} {
		request := map[string]interface{}{
			"InstanceId": instanceId,
			"RegionId":   client.RegionId,
			"PageNumber": 1,
			"PageSize":   100,
		}
		if product != "" {
			query, err := json.Marshal(map[string]string{"product": product})
			if err != nil {
				return "", err
			}
			request["Query"] = string(query)
		}
		response, err := client.RpcPost("waf-openapi", "2021-10-01", "DescribeDefenseResources", nil, request, false)
		if err != nil {
			return "", fmt.Errorf("calling DescribeDefenseResources for instance %q: %w", instanceId, err)
		}
		resources, _ := response["Resources"].([]interface{})
		for _, raw := range resources {
			object, ok := raw.(map[string]interface{})
			if !ok || object == nil {
				continue
			}
			name, _ := object["Resource"].(string)
			if name != "" {
				resourceName = name
				break
			}
		}
		if resourceName != "" {
			break
		}
	}
	if resourceName == "" {
		return "", fmt.Errorf("%w: the WAF 3.0 instance %q in %s has no protection object; add an ALB, FC or CNAME protection object to the test account first", errWafv3DefenseResourceLogStatusFixtureUnavailable, instanceId, client.RegionId)
	}
	return resourceName, nil
}

func testAccWafv3DefenseResourceLogStatusRead(client *tfclient.AliyunClient, instanceId, resourceName string) (bool, bool, error) {
	response, err := client.RpcPost("waf-openapi", "2021-10-01", "DescribeResourceLogStatus", nil, map[string]interface{}{
		"InstanceId": instanceId,
		"Resources":  resourceName,
		"RegionId":   client.RegionId,
	}, false)
	if err != nil {
		return false, false, err
	}
	items, _ := response["Result"].([]interface{})
	for _, raw := range items {
		object, ok := raw.(map[string]interface{})
		if !ok || object == nil {
			continue
		}
		if name, _ := object["Resource"].(string); name != resourceName {
			continue
		}
		status, ok := object["Status"].(bool)
		if !ok {
			return false, false, fmt.Errorf("DescribeResourceLogStatus returned protection object %q without a boolean Status", resourceName)
		}
		return status, true, nil
	}
	return false, false, nil
}

// TestAccAliCloudWafv3DefenseResourceLogStatus_basic0 covers both T01 cases in
// one function: every argument is Required and there is no optional
// configuration, so the basic and complete configurations are equivalent.
// The ALB fixture is owned by this test, so concurrent cases cannot select it.
func TestAccAliCloudWafv3DefenseResourceLogStatus_basic0(t *testing.T) {
	resourceId := "alicloud_wafv3_defense_resource_log_status.default"
	dataSourceId := "data.alicloud_wafv3_defense_resource_log_statuses.default"
	defenseDataSourceId := "data.alicloud_wafv3_defense_resources.default"
	instanceId, _ := testAccWafv3DefenseResourceLogStatusInstance(t)

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccWafv3DefenseResourcesAlbFixtureConfig(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("alicloud_alb_load_balancer.default", tfjsonpath.New("id"), knownvalue.NotNull()),
				},
			},
			{
				Config: testAccWafv3DefenseResourceLogStatusWithDataSourceConfig(instanceId, true),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("instance_id"), knownvalue.StringExact(instanceId)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("resource"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("status"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("statuses"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("statuses").AtSliceIndex(0).AtMapKey("resource"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("statuses").AtSliceIndex(0).AtMapKey("status"), knownvalue.Bool(true)),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceId, "resource", defenseDataSourceId, "resources.0.resource"),
					resource.TestCheckResourceAttrPair(dataSourceId, "statuses.0.resource", defenseDataSourceId, "resources.0.resource"),
					testAccWafv3DefenseResourceLogStatusOwnedAlbCheck(resourceId, dataSourceId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccWafv3DefenseResourceLogStatusWithDataSourceConfig(instanceId, false),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("status"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("statuses").AtSliceIndex(0).AtMapKey("status"), knownvalue.Bool(false)),
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccWafv3DefenseResourceLogStatusWithDataSourceConfig(instanceId, true),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("status"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("statuses").AtSliceIndex(0).AtMapKey("status"), knownvalue.Bool(true)),
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccWafv3DefenseResourcesAlbConfig(instanceId),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(defenseDataSourceId, tfjsonpath.New("resources"), knownvalue.ListSizeExact(1)),
				},
				Check: testAccWafv3DefenseResourceLogStatusRemovedCheck(defenseDataSourceId),
			},
		},
	})
}

// TestAccAliCloudWafv3DefenseResourceLogStatus_missing0 verifies that importing
// a protection object the service does not return fails instead of adopting
// another object.
func TestAccAliCloudWafv3DefenseResourceLogStatus_missing0(t *testing.T) {
	resourceId := "alicloud_wafv3_defense_resource_log_status.missing"
	instanceId, _ := testAccWafv3DefenseResourceLogStatusInstance(t)
	missing := "tfacc-wafv3-log-status-missing.example.com"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:        testAccWafv3DefenseResourceLogStatusMissingConfig(instanceId, missing),
				ResourceName:  resourceId,
				ImportState:   true,
				ImportStateId: fmt.Sprintf("%s:%s", instanceId, missing),
				ExpectError:   regexp.MustCompile(`Cannot import non-existent remote object`),
			},
		},
	})
}

// TestAccAliCloudWafv3DefenseResourceLogStatus_missingCreate0 verifies that
// Create refuses a protection object that does not exist instead of writing a
// switch that the next refresh would drop.
func TestAccAliCloudWafv3DefenseResourceLogStatus_missingCreate0(t *testing.T) {
	instanceId, _ := testAccWafv3DefenseResourceLogStatusInstance(t)
	missing := "tfacc-wafv3-log-status-missing-create.example.com"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      testAccWafv3DefenseResourceLogStatusMissingConfig(instanceId, missing),
				ExpectError: regexp.MustCompile(`does not exist`),
			},
		},
	})
}

func testAccWafv3DefenseResourceLogStatusOwnedAlbCheck(resourceId, dataSourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, target := range []struct {
			id        string
			attribute string
		}{
			{id: resourceId, attribute: "resource"},
			{id: dataSourceId, attribute: "statuses.0.resource"},
		} {
			rs, ok := s.RootModule().Resources[target.id]
			if !ok {
				return fmt.Errorf("resource %s is missing from state", target.id)
			}
			if err := testAccWafv3DefenseResourcesRequireOwnedAlb(s, rs.Primary.Attributes[target.attribute]); err != nil {
				return err
			}
		}
		return nil
	}
}

// testAccWafv3DefenseResourceLogStatusWithDataSourceConfig adds the data source
// to the same scenario so its status value is asserted right after each write.
func testAccWafv3DefenseResourceLogStatusWithDataSourceConfig(instanceId string, status bool) string {
	return testAccWafv3DefenseResourcesAlbConfig(instanceId) + fmt.Sprintf(`
resource "alicloud_wafv3_defense_resource_log_status" "default" {
  instance_id = %q
  resource    = one([for item in data.alicloud_wafv3_defense_resources.default.resources : item.resource])
  status      = %t
}

data "alicloud_wafv3_defense_resource_log_statuses" "default" {
  instance_id = %q
  resources   = [alicloud_wafv3_defense_resource_log_status.default.resource]

  depends_on = [alicloud_wafv3_defense_resource_log_status.default]
}
`, instanceId, status, instanceId)
}

func testAccWafv3DefenseResourceLogStatusRemovedCheck(dataSourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[dataSourceId]
		if !ok {
			return fmt.Errorf("data source %s is missing from state", dataSourceId)
		}
		instanceId := rs.Primary.Attributes["instance_id"]
		resourceName := rs.Primary.Attributes["resources.0.resource"]
		if resourceName == "" {
			return fmt.Errorf("the data source returned no ALB protection object")
		}
		if err := testAccWafv3DefenseResourcesRequireOwnedAlb(s, resourceName); err != nil {
			return err
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		status, found, err := testAccWafv3DefenseResourceLogStatusRead(client, instanceId, resourceName)
		if err != nil {
			return fmt.Errorf("reading the log status after removing the Terraform resource: %w", err)
		}
		if !found {
			return fmt.Errorf("protection object %q has no log status while its ALB is still present", resourceName)
		}
		if status {
			return fmt.Errorf("log collection of protection object %q is still enabled after removing the Terraform resource", resourceName)
		}
		return nil
	}
}

func testAccWafv3DefenseResourceLogStatusMissingConfig(instanceId, resourceName string) string {
	return fmt.Sprintf(`
resource "alicloud_wafv3_defense_resource_log_status" "missing" {
  instance_id = %q
  resource    = %q
  status      = true
}
`, instanceId, resourceName)
}

// ---- Framework entry regressions (wire-level, no cloud calls) ----

type wafv3DefenseResourceLogStatusWireRecorder struct {
	mu      sync.Mutex
	actions []string
	counts  map[string]int
}

func (r *wafv3DefenseResourceLogStatusWireRecorder) record(action string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.actions = append(r.actions, action)
	if r.counts == nil {
		r.counts = map[string]int{}
	}
	r.counts[action]++
	return r.counts[action]
}

func (r *wafv3DefenseResourceLogStatusWireRecorder) actionCount(action string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.counts[action]
}

func newWafv3DefenseResourceLogStatusWireClient(t *testing.T, respond func(action string, attempt int) (int, interface{})) (*tfclient.AliyunClient, *wafv3DefenseResourceLogStatusWireRecorder) {
	t.Helper()
	recorder := &wafv3DefenseResourceLogStatusWireRecorder{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		action := r.PostForm.Get("Action")
		if action == "" {
			action = r.URL.Query().Get("Action")
		}
		attempt := recorder.record(action)
		status, body := respond(action, attempt)
		w.Header().Set("Content-Type", "application/json")
		if status != 0 {
			w.WriteHeader(status)
		}
		if text, ok := body.(string); ok {
			_, _ = w.Write([]byte(text))
			return
		}
		_ = json.NewEncoder(w).Encode(body)
	}))
	t.Cleanup(server.Close)
	return newWafv3WireClient(t, strings.TrimPrefix(server.URL, "http://")), recorder
}

func newWafv3DefenseResourceLogStatusUnitResource(t *testing.T, client *tfclient.AliyunClient) fwresource.Resource {
	t.Helper()
	r := wafopenapi.NewWafv3DefenseResourceLogStatusResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var resp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", resp.Diagnostics)
	}
	return r
}

func wafv3DefenseResourceLogStatusSchemaAndType(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Object) {
	t.Helper()
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	return schemaResp.Schema, objType
}

func wafv3DefenseResourceLogStatusValue(objType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objType, values)
}

func wafv3DefenseResourceLogStatusTimeoutsValue(t *testing.T, objType tftypes.Object, create string) tftypes.Value {
	t.Helper()
	attrType, ok := objType.AttributeTypes["timeouts"]
	if !ok {
		t.Fatal("the schema has no timeouts block")
	}
	timeoutsType, ok := attrType.(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts is %T, want tftypes.Object", attrType)
	}
	values := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for name, inner := range timeoutsType.AttributeTypes {
		values[name] = tftypes.NewValue(inner, nil)
	}
	if _, ok := timeoutsType.AttributeTypes["create"]; !ok {
		t.Fatal("the timeouts block has no create attribute")
	}
	values["create"] = tftypes.NewValue(tftypes.String, create)
	return tftypes.NewValue(timeoutsType, values)
}

func wafv3DefenseResourceLogStatusStateString(t *testing.T, state tfsdk.State, name string) (string, bool) {
	t.Helper()
	var v types.String
	if diags := state.GetAttribute(context.Background(), path.Root(name), &v); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	if v.IsNull() || v.IsUnknown() {
		return "", true
	}
	return v.ValueString(), false
}

func wafv3DefenseResourceLogStatusStateBool(t *testing.T, state tfsdk.State, name string) (bool, bool) {
	t.Helper()
	var v types.Bool
	if diags := state.GetAttribute(context.Background(), path.Root(name), &v); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	if v.IsNull() || v.IsUnknown() {
		return false, true
	}
	return v.ValueBool(), false
}

// TestUnitWafv3DefenseResourceLogStatusServiceClassification verifies that the
// public service methods wrap the absence and log-service codes as NotFound
// and do not classify other service errors that way.
func TestUnitWafv3DefenseResourceLogStatusServiceClassification(t *testing.T) {
	cases := []struct {
		name         string
		action       string
		code         string
		status       int
		listNames    bool
		wantNotFound bool
	}{
		{name: "object or instance absent", action: "DescribeResourceLogStatus", code: "Waf.Instance.ValidFaild", status: http.StatusBadRequest, wantNotFound: true},
		{name: "log service disabled", action: "DescribeResourceLogStatus", code: "Log.Control.LogServiceNotSupport", status: http.StatusBadRequest, wantNotFound: true},
		{name: "internal error is not absent", action: "DescribeResourceLogStatus", code: "InternalError", status: http.StatusBadRequest},
		{name: "ordinary HTTP 500 is not absent", action: "DescribeResourceLogStatus", code: "InternalError", status: http.StatusInternalServerError},
		{name: "ordinary HTTP 503 is not absent", action: "DescribeResourceLogStatus", code: "ServiceUnavailable", status: http.StatusServiceUnavailable},
		{name: "throttling is not absent", action: "DescribeResourceLogStatus", code: "Throttling", status: http.StatusBadRequest},
		{name: "instance absent while listing", action: "DescribeDefenseResources", code: "Waf.Instance.ValidFaild", status: http.StatusBadRequest, listNames: true, wantNotFound: true},
		{name: "internal error while listing", action: "DescribeDefenseResources", code: "InternalError", status: http.StatusBadRequest, listNames: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := newWafv3DefenseResourceLogStatusWireClient(t, func(action string, attempt int) (int, interface{}) {
				if action == tc.action {
					return tc.status, map[string]interface{}{
						"Code": tc.code, "Message": tc.name, "RequestId": "test-request-id-classification",
					}
				}
				return http.StatusOK, map[string]interface{}{}
			})
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			service := wafopenapi.NewWafOpenapiService(client)
			var err error
			if tc.listNames {
				_, err = service.DescribeWafv3DefenseResourceNames(ctx, "waf-test")
			} else {
				_, _, err = service.DescribeWafv3DefenseResourceLogStatus(ctx, "waf-test", "alb-1")
			}
			if err == nil {
				t.Fatal("the service call must return the service error")
			}
			if got := errs.NotFoundError(err); got != tc.wantNotFound {
				t.Fatalf("NotFoundError(%s) = %t, want %t: %v", tc.code, got, tc.wantNotFound, err)
			}
		})
	}
}

func wafv3DefenseResourceLogStatusStateValue(t *testing.T, objType tftypes.Object, status bool) tftypes.Value {
	t.Helper()
	return wafv3DefenseResourceLogStatusValue(objType, map[string]tftypes.Value{
		"id":          tftypes.NewValue(tftypes.String, "waf-test:alb-1"),
		"instance_id": tftypes.NewValue(tftypes.String, "waf-test"),
		"resource":    tftypes.NewValue(tftypes.String, "alb-1"),
		"status":      tftypes.NewValue(tftypes.Bool, status),
	})
}

// TestUnitWafv3DefenseResourceLogStatusReadDeleteClassification verifies the
// resource consumers: a proven absence removes the state or completes the
// delete, while other service errors keep failing the operation.
func TestUnitWafv3DefenseResourceLogStatusReadDeleteClassification(t *testing.T) {
	t.Run("read removes state on absence", func(t *testing.T) {
		client, _ := newWafv3DefenseResourceLogStatusWireClient(t, func(action string, attempt int) (int, interface{}) {
			if action == "DescribeDefenseResources" {
				return http.StatusBadRequest, map[string]interface{}{"Code": "Waf.Instance.ValidFaild", "Message": "absent", "RequestId": "test-request-id-read-absent"}
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newWafv3DefenseResourceLogStatusUnitResource(t, client)
		resourceSchema, objType := wafv3DefenseResourceLogStatusSchemaAndType(t, r)
		state := wafv3DefenseResourceLogStatusStateValue(t, objType, true)
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
		r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: state}}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read must converge on a proven absence: %v", resp.Diagnostics)
		}
		if !resp.State.Raw.IsNull() {
			t.Fatal("Read must remove the resource from state on a proven absence")
		}
	})

	t.Run("read keeps failing on other errors", func(t *testing.T) {
		client, _ := newWafv3DefenseResourceLogStatusWireClient(t, func(action string, attempt int) (int, interface{}) {
			if action == "DescribeDefenseResources" {
				return http.StatusBadRequest, map[string]interface{}{"Code": "InternalError", "Message": "boom", "RequestId": "test-request-id-read-error"}
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newWafv3DefenseResourceLogStatusUnitResource(t, client)
		resourceSchema, objType := wafv3DefenseResourceLogStatusSchemaAndType(t, r)
		state := wafv3DefenseResourceLogStatusStateValue(t, objType, true)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
		r.Read(ctx, fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: state}}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("Read must fail when the listing returns a non-absence error")
		}
		if resp.State.Raw.IsNull() {
			t.Fatal("Read must not drop the resource on a non-absence error")
		}
	})

	t.Run("delete completes on absence", func(t *testing.T) {
		client, _ := newWafv3DefenseResourceLogStatusWireClient(t, func(action string, attempt int) (int, interface{}) {
			if action == "DescribeDefenseResources" {
				return http.StatusBadRequest, map[string]interface{}{"Code": "Waf.Instance.ValidFaild", "Message": "absent", "RequestId": "test-request-id-delete-absent"}
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newWafv3DefenseResourceLogStatusUnitResource(t, client)
		resourceSchema, objType := wafv3DefenseResourceLogStatusSchemaAndType(t, r)
		state := wafv3DefenseResourceLogStatusStateValue(t, objType, true)
		resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
		r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: state}}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Delete must converge on a proven absence: %v", resp.Diagnostics)
		}
	})

	t.Run("delete keeps failing on other errors", func(t *testing.T) {
		client, _ := newWafv3DefenseResourceLogStatusWireClient(t, func(action string, attempt int) (int, interface{}) {
			if action == "DescribeDefenseResources" {
				return http.StatusBadRequest, map[string]interface{}{"Code": "InternalError", "Message": "boom", "RequestId": "test-request-id-delete-error"}
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newWafv3DefenseResourceLogStatusUnitResource(t, client)
		resourceSchema, objType := wafv3DefenseResourceLogStatusSchemaAndType(t, r)
		state := wafv3DefenseResourceLogStatusStateValue(t, objType, true)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
		r.Delete(ctx, fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: state}}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("Delete must fail when the listing returns a non-absence error")
		}
	})
	existing := map[string]interface{}{
		"TotalCount": 1,
		"Resources": []interface{}{
			map[string]interface{}{"Resource": "alb-1", "InstanceId": "waf-test"},
		},
	}

	t.Run("delete converges when an ambiguous attempt precedes absence", func(t *testing.T) {
		client, recorder := newWafv3DefenseResourceLogStatusWireClient(t, func(action string, attempt int) (int, interface{}) {
			switch action {
			case "DescribeDefenseResources":
				return http.StatusOK, existing
			case "DescribeResourceLogStatus":
				return http.StatusOK, map[string]interface{}{"Result": []interface{}{map[string]interface{}{"Resource": "alb-1", "Status": true}}}
			case "ModifyResourceLogStatus":
				if attempt == 1 {
					return http.StatusServiceUnavailable, map[string]interface{}{"Code": "ServiceUnavailable", "Message": "unknown result", "RequestId": "test-request-id-delete-unknown"}
				}
				return http.StatusBadRequest, map[string]interface{}{"Code": "Waf.Instance.ValidFaild", "Message": "absent", "RequestId": "test-request-id-delete-mixed-absent"}
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newWafv3DefenseResourceLogStatusUnitResource(t, client)
		resourceSchema, objType := wafv3DefenseResourceLogStatusSchemaAndType(t, r)
		state := wafv3DefenseResourceLogStatusStateValue(t, objType, true)
		resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
		r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: state}}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Delete must converge on final absence after an ambiguous attempt: %v", resp.Diagnostics)
		}
		if got := recorder.actionCount("ModifyResourceLogStatus"); got != 2 {
			t.Fatalf("Delete sent %d writes, want the ambiguous attempt and one retry", got)
		}
		if got := recorder.actionCount("DescribeResourceLogStatus"); got != 1 {
			t.Fatalf("Delete sent %d status reads, want only the initial read", got)
		}
	})

	t.Run("read removes state when the downstream log service is absent", func(t *testing.T) {
		client, recorder := newWafv3DefenseResourceLogStatusWireClient(t, func(action string, attempt int) (int, interface{}) {
			switch action {
			case "DescribeDefenseResources":
				return http.StatusOK, existing
			case "DescribeResourceLogStatus":
				return http.StatusBadRequest, map[string]interface{}{"Code": "Log.Control.LogServiceNotSupport", "Message": "log service disabled", "RequestId": "test-request-id-read-downstream-absent"}
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newWafv3DefenseResourceLogStatusUnitResource(t, client)
		resourceSchema, objType := wafv3DefenseResourceLogStatusSchemaAndType(t, r)
		state := wafv3DefenseResourceLogStatusStateValue(t, objType, true)
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
		r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: state}}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read must converge on downstream log-service absence: %v", resp.Diagnostics)
		}
		if !resp.State.Raw.IsNull() {
			t.Fatal("Read must remove the resource from state on downstream log-service absence")
		}
		if recorder.actionCount("DescribeResourceLogStatus") == 0 {
			t.Fatal("Read did not exercise the downstream log-status consumer")
		}
	})

	for _, tc := range []struct {
		name   string
		code   string
		status int
	}{
		{name: "read keeps state on downstream throttling", code: "Throttling", status: http.StatusBadRequest},
		{name: "read keeps state on downstream HTTP 503", code: "ServiceUnavailable", status: http.StatusServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, recorder := newWafv3DefenseResourceLogStatusWireClient(t, func(action string, attempt int) (int, interface{}) {
				switch action {
				case "DescribeDefenseResources":
					return http.StatusOK, existing
				case "DescribeResourceLogStatus":
					return tc.status, map[string]interface{}{"Code": tc.code, "Message": tc.name, "RequestId": "test-request-id-read-downstream-error"}
				}
				return http.StatusOK, map[string]interface{}{}
			})
			r := newWafv3DefenseResourceLogStatusUnitResource(t, client)
			resourceSchema, objType := wafv3DefenseResourceLogStatusSchemaAndType(t, r)
			state := wafv3DefenseResourceLogStatusStateValue(t, objType, true)
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
			r.Read(ctx, fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: state}}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("Read must fail on a downstream non-absence error")
			}
			if resp.State.Raw.IsNull() {
				t.Fatal("Read must preserve state on a downstream non-absence error")
			}
			if recorder.actionCount("DescribeResourceLogStatus") == 0 {
				t.Fatal("Read did not exercise the downstream log-status consumer")
			}
		})
	}

	t.Run("delete completes when the downstream log service is absent", func(t *testing.T) {
		client, recorder := newWafv3DefenseResourceLogStatusWireClient(t, func(action string, attempt int) (int, interface{}) {
			switch action {
			case "DescribeDefenseResources":
				return http.StatusOK, existing
			case "DescribeResourceLogStatus":
				return http.StatusBadRequest, map[string]interface{}{"Code": "Log.Control.LogServiceNotSupport", "Message": "log service disabled", "RequestId": "test-request-id-delete-downstream-absent"}
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newWafv3DefenseResourceLogStatusUnitResource(t, client)
		resourceSchema, objType := wafv3DefenseResourceLogStatusSchemaAndType(t, r)
		state := wafv3DefenseResourceLogStatusStateValue(t, objType, true)
		resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
		r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: state}}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Delete must converge on downstream log-service absence: %v", resp.Diagnostics)
		}
		if recorder.actionCount("DescribeResourceLogStatus") == 0 {
			t.Fatal("Delete did not exercise the downstream log-status consumer")
		}
		if got := recorder.actionCount("ModifyResourceLogStatus"); got != 0 {
			t.Fatalf("Delete sent %d writes after downstream log-service absence, want 0", got)
		}
	})

	for _, tc := range []struct {
		name   string
		code   string
		status int
	}{
		{name: "delete fails on downstream throttling", code: "Throttling", status: http.StatusBadRequest},
		{name: "delete fails on downstream HTTP 500", code: "InternalError", status: http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, recorder := newWafv3DefenseResourceLogStatusWireClient(t, func(action string, attempt int) (int, interface{}) {
				switch action {
				case "DescribeDefenseResources":
					return http.StatusOK, existing
				case "DescribeResourceLogStatus":
					return tc.status, map[string]interface{}{"Code": tc.code, "Message": tc.name, "RequestId": "test-request-id-delete-downstream-error"}
				}
				return http.StatusOK, map[string]interface{}{}
			})
			r := newWafv3DefenseResourceLogStatusUnitResource(t, client)
			resourceSchema, objType := wafv3DefenseResourceLogStatusSchemaAndType(t, r)
			state := wafv3DefenseResourceLogStatusStateValue(t, objType, true)
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
			r.Delete(ctx, fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: state}}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("Delete must fail on a downstream non-absence error")
			}
			if recorder.actionCount("DescribeResourceLogStatus") == 0 {
				t.Fatal("Delete did not exercise the downstream log-status consumer")
			}
			if got := recorder.actionCount("ModifyResourceLogStatus"); got != 0 {
				t.Fatalf("Delete sent %d writes after a downstream read error, want 0", got)
			}
		})
	}
}

func TestUnitWafv3DefenseResourceLogStatusDeleteConvergesAfterWrite(t *testing.T) {
	const (
		instance   = "waf-test"
		objectName = "alb-1"
	)
	existing := map[string]interface{}{
		"TotalCount": 1,
		"Resources": []interface{}{
			map[string]interface{}{"Resource": objectName, "InstanceId": instance},
		},
	}
	for _, tc := range []struct {
		name         string
		writeCode    string
		confirmCode  string
		confirmReads []interface{}
		wantError    bool
	}{
		{name: "object absent during write", writeCode: "Log.Control.ResourceNotExist", confirmReads: []interface{}{}},
		{name: "disabled read", confirmReads: []interface{}{false}},
		{name: "pending then disabled", confirmReads: []interface{}{true, false}},
		{name: "no matching result", confirmReads: []interface{}{nil}},
		{name: "object absent after write", confirmCode: "Waf.Instance.ValidFaild", confirmReads: []interface{}{nil}},
		{name: "ordinary confirmation error", confirmCode: "InternalError", confirmReads: []interface{}{nil}, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, recorder := newWafv3DefenseResourceLogStatusWireClient(t, func(action string, attempt int) (int, interface{}) {
				switch action {
				case "DescribeDefenseResources":
					return http.StatusOK, existing
				case "ModifyResourceLogStatus":
					if tc.writeCode != "" {
						return http.StatusBadRequest, map[string]interface{}{"Code": tc.writeCode, "Message": tc.name, "RequestId": "test-request-id-delete-write-absent"}
					}
					return http.StatusOK, map[string]interface{}{"Status": false}
				case "DescribeResourceLogStatus":
					if attempt == 1 {
						return http.StatusOK, map[string]interface{}{"Result": []interface{}{
							map[string]interface{}{"Resource": objectName, "Status": true},
						}}
					}
					if tc.confirmCode != "" {
						return http.StatusBadRequest, map[string]interface{}{"Code": tc.confirmCode, "Message": tc.name, "RequestId": "test-request-id-delete-confirm"}
					}
					status := tc.confirmReads[attempt-2]
					if status == nil {
						return http.StatusOK, map[string]interface{}{"Result": []interface{}{}}
					}
					return http.StatusOK, map[string]interface{}{"Result": []interface{}{
						map[string]interface{}{"Resource": objectName, "Status": status},
					}}
				}
				return http.StatusOK, map[string]interface{}{}
			})
			r := newWafv3DefenseResourceLogStatusUnitResource(t, client)
			resourceSchema, objType := wafv3DefenseResourceLogStatusSchemaAndType(t, r)
			state := wafv3DefenseResourceLogStatusStateValue(t, objType, true)
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
			r.Delete(ctx, fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: state}}, resp)
			if tc.wantError {
				if !resp.Diagnostics.HasError() {
					t.Fatal("Delete must propagate the ordinary confirmation error")
				}
			} else if resp.Diagnostics.HasError() {
				t.Fatalf("Delete must converge after the write: %v", resp.Diagnostics)
			}
			if got := recorder.actionCount("ModifyResourceLogStatus"); got != 1 {
				t.Fatalf("Delete sent %d writes, want 1", got)
			}
			if got, want := recorder.actionCount("DescribeResourceLogStatus"), 1+len(tc.confirmReads); got != want {
				t.Fatalf("Delete sent %d status reads, want %d", got, want)
			}
		})
	}
}

// TestUnitWafv3DefenseResourceLogStatusUpdateRejectsMissingObject verifies the
// Update existence guard rejects an object that was removed out of band before
// any write is sent.
func TestUnitWafv3DefenseResourceLogStatusUpdateRejectsMissingObject(t *testing.T) {
	client, recorder := newWafv3DefenseResourceLogStatusWireClient(t, func(action string, attempt int) (int, interface{}) {
		if action == "DescribeDefenseResources" {
			return http.StatusBadRequest, map[string]interface{}{"Code": "Waf.Instance.ValidFaild", "Message": "absent", "RequestId": "test-request-id-update-absent"}
		}
		return http.StatusOK, map[string]interface{}{}
	})
	r := newWafv3DefenseResourceLogStatusUnitResource(t, client)
	resourceSchema, objType := wafv3DefenseResourceLogStatusSchemaAndType(t, r)
	state := wafv3DefenseResourceLogStatusStateValue(t, objType, true)
	plan := wafv3DefenseResourceLogStatusStateValue(t, objType, false)
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		State: tfsdk.State{Schema: resourceSchema, Raw: state},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Update must reject an object that no longer exists")
	}
	if got := recorder.actionCount("ModifyResourceLogStatus"); got != 0 {
		t.Fatalf("Update sent %d writes for a missing object, want 0", got)
	}
}

func TestUnitWafv3DefenseResourceLogStatusUpdateRejectsMissingObjectDuringWrite(t *testing.T) {
	client, recorder := newWafv3DefenseResourceLogStatusWireClient(t, func(action string, attempt int) (int, interface{}) {
		switch action {
		case "DescribeDefenseResources":
			return http.StatusOK, map[string]interface{}{
				"TotalCount": 1,
				"Resources": []interface{}{
					map[string]interface{}{"Resource": "alb-1", "InstanceId": "waf-test"},
				},
			}
		case "ModifyResourceLogStatus":
			return http.StatusBadRequest, map[string]interface{}{"Code": "Log.Control.ResourceNotExist", "Message": "object absent", "RequestId": "test-request-id-update-write-absent"}
		}
		return http.StatusOK, map[string]interface{}{}
	})
	r := newWafv3DefenseResourceLogStatusUnitResource(t, client)
	resourceSchema, objType := wafv3DefenseResourceLogStatusSchemaAndType(t, r)
	state := wafv3DefenseResourceLogStatusStateValue(t, objType, true)
	plan := wafv3DefenseResourceLogStatusStateValue(t, objType, false)
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		State: tfsdk.State{Schema: resourceSchema, Raw: state},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Update must report the missing object")
	}
	if diagnostic := fmt.Sprint(resp.Diagnostics); !strings.Contains(diagnostic, "ResourceNotfound") || !strings.Contains(diagnostic, "waf-test:alb-1") {
		t.Fatalf("Update must identify the absent target, diagnostics = %s", diagnostic)
	}
	if got := recorder.actionCount("ModifyResourceLogStatus"); got != 1 {
		t.Fatalf("Update sent %d writes for the missing object, want 1", got)
	}
}

// TestUnitWafv3DefenseResourceLogStatusCreateKeepsIdentity pins the F-02
// behavior: when the write outcome is uncertain or the confirming read fails,
// Create reports the error but keeps the composite identity in state so the
// switch remains tracked.
func TestUnitWafv3DefenseResourceLogStatusCreateKeepsIdentity(t *testing.T) {
	const (
		instance   = "waf-test"
		objectName = "alb-1"
	)
	existing := map[string]interface{}{
		"TotalCount": 1,
		"Resources": []interface{}{
			map[string]interface{}{"Resource": objectName, "InstanceId": instance},
		},
	}
	planValue := func(t *testing.T, objType tftypes.Object, timeout string) tftypes.Value {
		t.Helper()
		return wafv3DefenseResourceLogStatusValue(objType, map[string]tftypes.Value{
			"instance_id": tftypes.NewValue(tftypes.String, instance),
			"resource":    tftypes.NewValue(tftypes.String, objectName),
			"status":      tftypes.NewValue(tftypes.Bool, true),
			"timeouts":    wafv3DefenseResourceLogStatusTimeoutsValue(t, objType, timeout),
		})
	}

	t.Run("definitive rejection leaves no tracked resource", func(t *testing.T) {
		client, recorder := newWafv3DefenseResourceLogStatusWireClient(t, func(action string, attempt int) (int, interface{}) {
			switch action {
			case "DescribeDefenseResources":
				return http.StatusOK, existing
			case "ModifyResourceLogStatus":
				return http.StatusForbidden, map[string]interface{}{"Code": "Forbidden.RAM", "Message": "denied", "RequestId": "test-request-id-create-forbidden"}
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newWafv3DefenseResourceLogStatusUnitResource(t, client)
		resourceSchema, objType := wafv3DefenseResourceLogStatusSchemaAndType(t, r)
		plan := planValue(t, objType, "1s")
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
		r.Create(context.Background(), fwresource.CreateRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: plan},
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("Create must report the definitive rejection")
		}
		if !resp.State.Raw.IsNull() {
			t.Fatalf("Create must not track a definitively rejected resource, state = %s", resp.State.Raw)
		}
		if got := recorder.actionCount("DescribeDefenseResources"); got != 1 {
			t.Fatalf("Create sent %d existence lookups, want 1", got)
		}
		if got := recorder.actionCount("ModifyResourceLogStatus"); got != 1 {
			t.Fatalf("Create sent %d writes for a definitive rejection, want 1", got)
		}
	})

	t.Run("missing object during write leaves no tracked resource", func(t *testing.T) {
		client, recorder := newWafv3DefenseResourceLogStatusWireClient(t, func(action string, attempt int) (int, interface{}) {
			switch action {
			case "DescribeDefenseResources":
				return http.StatusOK, existing
			case "ModifyResourceLogStatus":
				return http.StatusBadRequest, map[string]interface{}{"Code": "Log.Control.ResourceNotExist", "Message": "object absent", "RequestId": "test-request-id-create-absent"}
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newWafv3DefenseResourceLogStatusUnitResource(t, client)
		resourceSchema, objType := wafv3DefenseResourceLogStatusSchemaAndType(t, r)
		plan := planValue(t, objType, "1s")
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
		r.Create(context.Background(), fwresource.CreateRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: plan},
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("Create must report the missing object")
		}
		if diagnostic := fmt.Sprint(resp.Diagnostics); !strings.Contains(diagnostic, "ResourceNotfound") || !strings.Contains(diagnostic, instance+":"+objectName) {
			t.Fatalf("Create must identify the absent target, diagnostics = %s", diagnostic)
		}
		if !resp.State.Raw.IsNull() {
			t.Fatalf("Create must not track a missing object, state = %s", resp.State.Raw)
		}
		if got := recorder.actionCount("ModifyResourceLogStatus"); got != 1 {
			t.Fatalf("Create sent %d writes for the missing object, want 1", got)
		}
	})

	t.Run("ambiguous write keeps identity", func(t *testing.T) {
		client, _ := newWafv3DefenseResourceLogStatusWireClient(t, func(action string, attempt int) (int, interface{}) {
			switch action {
			case "DescribeDefenseResources":
				return http.StatusOK, existing
			case "ModifyResourceLogStatus":
				return http.StatusServiceUnavailable, "proxy error"
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newWafv3DefenseResourceLogStatusUnitResource(t, client)
		resourceSchema, objType := wafv3DefenseResourceLogStatusSchemaAndType(t, r)
		plan := planValue(t, objType, "1s")
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
		r.Create(context.Background(), fwresource.CreateRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: plan},
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("Create must report the ambiguous write")
		}
		if got, isNull := wafv3DefenseResourceLogStatusStateString(t, resp.State, "id"); isNull || got != instance+":"+objectName {
			t.Fatalf("Create must keep the identity on an ambiguous write, id = %q (null=%t)", got, isNull)
		}
		if got, isNull := wafv3DefenseResourceLogStatusStateBool(t, resp.State, "status"); isNull || !got {
			t.Fatalf("Create must keep the planned status on an ambiguous write, status = %t (null=%t)", got, isNull)
		}
	})

	t.Run("earlier ambiguous attempt keeps identity after rejection", func(t *testing.T) {
		client, recorder := newWafv3DefenseResourceLogStatusWireClient(t, func(action string, attempt int) (int, interface{}) {
			switch action {
			case "DescribeDefenseResources":
				return http.StatusOK, existing
			case "ModifyResourceLogStatus":
				if attempt == 1 {
					return http.StatusServiceUnavailable, map[string]interface{}{"Code": "ServiceUnavailable", "Message": "unknown result", "RequestId": "test-request-id-create-unknown"}
				}
				return http.StatusForbidden, map[string]interface{}{"Code": "Forbidden.RAM", "Message": "denied after an unknown result", "RequestId": "test-request-id-create-mixed-forbidden"}
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newWafv3DefenseResourceLogStatusUnitResource(t, client)
		resourceSchema, objType := wafv3DefenseResourceLogStatusSchemaAndType(t, r)
		plan := planValue(t, objType, "10s")
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
		r.Create(context.Background(), fwresource.CreateRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: plan},
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("Create must report the final rejection")
		}
		if got := recorder.actionCount("ModifyResourceLogStatus"); got != 2 {
			t.Fatalf("Create sent %d writes, want the ambiguous attempt and one retry", got)
		}
		if got, isNull := wafv3DefenseResourceLogStatusStateString(t, resp.State, "id"); isNull || got != instance+":"+objectName {
			t.Fatalf("Create must preserve identity after an earlier ambiguous attempt, id = %q (null=%t)", got, isNull)
		}
	})

	t.Run("confirm failure keeps identity", func(t *testing.T) {
		client, recorder := newWafv3DefenseResourceLogStatusWireClient(t, func(action string, attempt int) (int, interface{}) {
			switch action {
			case "DescribeDefenseResources":
				return http.StatusOK, existing
			case "ModifyResourceLogStatus":
				return http.StatusOK, map[string]interface{}{"Status": true}
			case "DescribeResourceLogStatus":
				return http.StatusBadRequest, map[string]interface{}{"Code": "InternalError", "Message": "boom", "RequestId": "test-request-id-confirm"}
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r := newWafv3DefenseResourceLogStatusUnitResource(t, client)
		resourceSchema, objType := wafv3DefenseResourceLogStatusSchemaAndType(t, r)
		plan := planValue(t, objType, "10s")
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
		r.Create(context.Background(), fwresource.CreateRequest{
			Config: tfsdk.Config{Schema: resourceSchema, Raw: plan},
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("Create must report the failed confirmation")
		}
		if got, isNull := wafv3DefenseResourceLogStatusStateString(t, resp.State, "id"); isNull || got != instance+":"+objectName {
			t.Fatalf("Create must keep the identity when confirmation fails, id = %q (null=%t)", got, isNull)
		}
		if got := recorder.actionCount("DescribeResourceLogStatus"); got != 1 {
			t.Fatalf("Create sent %d confirmation reads, want 1", got)
		}
	})
}
