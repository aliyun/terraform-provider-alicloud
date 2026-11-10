package expressconnectrouter_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/expressconnectrouter"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const routeMapAssociationResourceId = "alicloud_express_connect_router_route_map_association.default"

// TestAccAliCloudExpressConnectRouterRouteMapAssociation_basic0 exercises the
// create -> update (region_id_list) -> import lifecycle. It depends on a
// pre-existing route map in the test account because the ExpressConnectRouter
// public API surface does not expose route map creation; the route_map_id is
// supplied through the TF_ECR_ROUTE_MAP_ID environment variable. The test is
// skipped when that fixture is absent so it never invents a route map id.
func TestAccAliCloudExpressConnectRouterRouteMapAssociation_basic0(t *testing.T) {
	routeMapId := os.Getenv("TF_ECR_ROUTE_MAP_ID")
	if routeMapId == "" {
		t.Skip("TF_ECR_ROUTE_MAP_ID is not set; a pre-existing route map is required for the RouteMapAssociation acceptance test")
	}
	rand := tfacctest.RandIntRange(10000, 99999)
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-hangzhou"
	}
	name := fmt.Sprintf("tf-testacc%sexpressconnectrouterroutemapassociation%d", region, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		IDRefreshName:            routeMapAssociationResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckExpressConnectRouterRouteMapAssociationDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccExpressConnectRouterRouteMapAssociationBasic(name, routeMapId, []string{"cn-hangzhou"}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(routeMapAssociationResourceId, "id"),
					resource.TestCheckResourceAttrSet(routeMapAssociationResourceId, "association_id"),
					resource.TestCheckResourceAttr(routeMapAssociationResourceId, "region_id_list.#", "1"),
					resource.TestCheckResourceAttr(routeMapAssociationResourceId, "region_id_list.0", "cn-hangzhou"),
					resource.TestCheckResourceAttrSet(routeMapAssociationResourceId, "status"),
				),
			},
			{
				// region_id_list is updatable in place, so this step updates the
				// association without forcing a replacement.
				Config: testAccExpressConnectRouterRouteMapAssociationBasic(name, routeMapId, []string{"cn-hangzhou", "cn-shanghai"}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(routeMapAssociationResourceId, "region_id_list.#", "2"),
					resource.TestCheckResourceAttr(routeMapAssociationResourceId, "region_id_list.0", "cn-hangzhou"),
					resource.TestCheckResourceAttr(routeMapAssociationResourceId, "region_id_list.1", "cn-shanghai"),
				),
			},
			{
				ResourceName:      routeMapAssociationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckExpressConnectRouterRouteMapAssociationDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	return checkRouteMapAssociationDestroyed(s, func(id string) error {
		_, err := expressconnectrouter.NewService(client).DescribeExpressConnectRouterRouteMapAssociation(id)
		return err
	})
}

// checkRouteMapAssociationDestroyed accepts only the NotFound that
// DescribeExpressConnectRouterRouteMapAssociation constructs itself. A
// permission or other non-404 failure must surface as a cleanup failure
// instead of pretending the association was deleted.
func checkRouteMapAssociationDestroyed(s *terraform.State, describe func(string) error) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_express_connect_router_route_map_association" {
			continue
		}
		err := describe(rs.Primary.ID)
		if err == nil {
			return fmt.Errorf("route map association %s still exists", rs.Primary.ID)
		}
		if errs.IsProviderNotFound(err) {
			continue
		}
		return fmt.Errorf("describing route map association %s failed: %s", rs.Primary.ID, err)
	}
	return nil
}

func testAccExpressConnectRouterRouteMapAssociationBasic(name, routeMapId string, regions []string) string {
	regionList := make([]string, 0, len(regions))
	for _, r := range regions {
		regionList = append(regionList, fmt.Sprintf("%q", r))
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

variable "route_map_id" {
  default = "%s"
}

resource "alicloud_express_connect_router_express_connect_router" "default" {
  name = var.name
}

resource "alicloud_express_connect_router_route_map_association" "default" {
  ecr_id         = alicloud_express_connect_router_express_connect_router.default.id
  route_map_id   = var.route_map_id
  region_id_list = [%s]
}
`, name, routeMapId, strings.Join(regionList, ", "))
}

func init() {
	resource.AddTestSweepers("alicloud_express_connect_router_route_map_association", &resource.Sweeper{
		Name: "alicloud_express_connect_router_route_map_association",
		F:    testSweepExpressConnectRouterRouteMapAssociation,
	})
}

func testSweepExpressConnectRouterRouteMapAssociation(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	client := rawClient.(*connectivity.AliyunClient)
	return sweepRouteMapAssociation(client)
}

// sweepRouteMapAssociation deletes RouteMapAssociations whose parent ECR was
// created by acceptance tests. The association item has no name field, so the
// ECR is described and matched against the test-name prefixes. With
// ALICLOUD_SWEEP_ALL_RESOURCES set, every association is deleted.
func sweepRouteMapAssociation(client *connectivity.AliyunClient) error {
	prefixes := []string{"tf-testacc", "tf_testacc", "terraform-example"}

	// Build the set of test-created ECR ids by listing every ECR.
	testEcrIds := make(map[string]struct{})
	ecrRequest := map[string]interface{}{
		"MaxResults": helper.PageSizeLarge,
	}
	for {
		var ecrResp map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err := retry.RetryContext(context.Background(), 2*time.Minute, func() *retry.RetryError {
			var callErr error
			ecrResp, callErr = client.RpcPost("ExpressConnectRouter", "2023-09-01", "DescribeExpressConnectRouter", map[string]interface{}{}, ecrRequest, true)
			if callErr != nil {
				if helper.NeedRetry(callErr) {
					wait()
					return retry.RetryableError(callErr)
				}
				return retry.NonRetryableError(callErr)
			}
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_express_connect_router_route_map_association", "DescribeExpressConnectRouter", errs.AlibabaCloudSdkGoERROR)
		}
		ecrList, ok := ecrResp["EcrList"].([]interface{})
		if !ok {
			break
		}
		for _, v := range ecrList {
			item, ok := v.(map[string]interface{})
			if !ok {
				continue
			}
			ecrName := fmt.Sprint(item["Name"])
			if !sweep.SweepAll() {
				matched := false
				for _, prefix := range prefixes {
					if strings.HasPrefix(strings.ToLower(ecrName), strings.ToLower(prefix)) {
						matched = true
						break
					}
				}
				if !matched {
					continue
				}
			}
			testEcrIds[fmt.Sprint(item["EcrId"])] = struct{}{}
		}
		nextToken, _ := ecrResp["NextToken"].(string)
		if nextToken == "" {
			break
		}
		ecrRequest["NextToken"] = nextToken
	}

	// List every association and delete those whose EcrId is a test ECR (or all
	// when sweep-all is set).
	const listAction = "ListRouteMapAssociations"
	listRequest := map[string]interface{}{
		"ClientToken": helper.BuildClientToken(listAction),
	}
	type assocRef struct {
		ecrId         string
		associationId string
	}
	var targets []assocRef
	for {
		var response map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err := retry.RetryContext(context.Background(), 2*time.Minute, func() *retry.RetryError {
			var callErr error
			response, callErr = client.RpcPost("ExpressConnectRouter", "2023-09-01", listAction, map[string]interface{}{}, listRequest, true)
			if callErr != nil {
				if helper.NeedRetry(callErr) {
					wait()
					return retry.RetryableError(callErr)
				}
				return retry.NonRetryableError(callErr)
			}
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_express_connect_router_route_map_association", listAction, errs.AlibabaCloudSdkGoERROR)
		}
		raw, ok := response["RouteMapAssociationList"].([]interface{})
		if !ok {
			return errs.WrapErrorf(fmt.Errorf("unexpected %s response type %T for $.RouteMapAssociationList", listAction, response["RouteMapAssociationList"]), errs.FailedGetAttributeMsg, listAction, "$.RouteMapAssociationList", response)
		}
		for _, v := range raw {
			item, ok := v.(map[string]interface{})
			if !ok {
				return errs.WrapErrorf(fmt.Errorf("unexpected %s element type %T in $.RouteMapAssociationList", listAction, v), errs.FailedGetAttributeMsg, listAction, "$.RouteMapAssociationList", response)
			}
			ecrId := fmt.Sprint(item["EcrId"])
			if !sweep.SweepAll() {
				if _, ok := testEcrIds[ecrId]; !ok {
					continue
				}
			}
			targets = append(targets, assocRef{ecrId: ecrId, associationId: fmt.Sprint(item["AssociationId"])})
		}
		nextToken, _ := response["NextToken"].(string)
		if nextToken == "" {
			break
		}
		listRequest["NextToken"] = nextToken
	}

	service := expressconnectrouter.NewService(client)
	var cleanupErrs []error
	for _, target := range targets {
		id := fmt.Sprintf("%s:%s", target.ecrId, target.associationId)
		if err := service.DeleteExpressConnectRouterRouteMapAssociation(id); err != nil {
			cleanupErrs = append(cleanupErrs, err)
		}
	}
	if len(cleanupErrs) > 0 {
		return errors.Join(cleanupErrs...)
	}
	return nil
}

// ---- unit test scaffolding ----
//
// The unit tests below run without cloud credentials against a local HTTP
// server, so the request parameters under test are the ones that would be
// signed and sent to the ExpressConnectRouter endpoint.

type routeMapAssociationRecorder struct {
	mu      sync.Mutex
	actions []string
	forms   []url.Values
}

func (r *routeMapAssociationRecorder) record(action string, form url.Values) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.actions = append(r.actions, action)
	r.forms = append(r.forms, form)
}

func (r *routeMapAssociationRecorder) formsByAction(action string) []url.Values {
	r.mu.Lock()
	defer r.mu.Unlock()
	var result []url.Values
	for i, recorded := range r.actions {
		if recorded == action {
			result = append(result, r.forms[i])
		}
	}
	return result
}

func routeMapAssociationTestClient(t *testing.T, handler func(action string, form url.Values) (int, interface{})) (*connectivity.AliyunClient, *routeMapAssociationRecorder) {
	t.Helper()
	recorder := &routeMapAssociationRecorder{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		action := r.Form.Get("Action")
		recorder.record(action, r.Form)
		status, body := handler(action, r.Form)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if body != nil {
			if err := json.NewEncoder(w).Encode(body); err != nil {
				t.Error(err)
			}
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
	config := &connectivity.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := config.Client()
	if err != nil {
		t.Fatal(err)
	}
	// ExpressConnectRouter's config-endpoint key is mapped to "ecr" in
	// productCodeToConfigEndpoints, while loadApiEndpoint falls back to the
	// raw product code. Store both so the unit-test client resolves the
	// endpoint regardless of which lookup path runs.
	endpoints.Store("expressconnectrouter", endpoint)
	endpoints.Store("ecr", endpoint)
	return client, recorder
}

// TestUnitExpressConnectRouterRouteMapAssociationDescribeIdentity verifies the
// collection read resolves the target by exact AssociationId/EcrId, that the
// AssociationId/EcrId filters are sent, and that a confirmed empty array maps
// to NotFound while a malformed container stays an error.
func TestUnitExpressConnectRouterRouteMapAssociationDescribeIdentity(t *testing.T) {
	target := routeMapAssociationItem("ecr-1", "rma-target", "rm-1", "Active", nil)
	decoy := routeMapAssociationItem("ecr-1", "rma-decoy", "rm-2", "Active", nil)
	cases := map[string]struct {
		list         []interface{}
		wantId       string
		wantNotFound bool
	}{
		"decoyFirstTargetSecond": {list: []interface{}{decoy, target}, wantId: "rma-target"},
		"targetFirstDecoySecond": {list: []interface{}{target, decoy}, wantId: "rma-target"},
		"emptyList":              {list: []interface{}{}, wantNotFound: true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			apiClient, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
				return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": c.list}
			})
			object, err := expressconnectrouter.NewService(apiClient).DescribeExpressConnectRouterRouteMapAssociation("ecr-1:rma-target")
			if c.wantNotFound {
				if err == nil {
					t.Fatalf("expected NotFound, got object %v", object)
				}
				if !errs.NotFoundError(err) {
					t.Fatalf("expected a NotFound error, got %v", err)
				}
			} else {
				if err != nil {
					t.Fatalf("Describe returned an error: %v", err)
				}
				if got := fmt.Sprint(object["AssociationId"]); got != c.wantId {
					t.Fatalf("resolved AssociationId = %q, want %q", got, c.wantId)
				}
			}
			forms := recorder.formsByAction("ListRouteMapAssociations")
			if len(forms) != 1 {
				t.Fatalf("expected one ListRouteMapAssociations call, got %v", recorder.actions)
			}
			if forms[0].Get("EcrId") != "ecr-1" || forms[0].Get("AssociationId") != "rma-target" {
				t.Fatalf("list filter: EcrId=%q AssociationId=%q", forms[0].Get("EcrId"), forms[0].Get("AssociationId"))
			}
		})
	}
}

// TestUnitExpressConnectRouterRouteMapAssociationNotFoundClassification
// verifies that a malformed RouteMapAssociationList container is reported as
// an error instead of being turned into NotFound, while a confirmed empty
// array is NotFound.
func TestUnitExpressConnectRouterRouteMapAssociationNotFoundClassification(t *testing.T) {
	t.Run("malformedContainerIsError", func(t *testing.T) {
		apiClient, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": "not-an-array"}
		})
		_, err := expressconnectrouter.NewService(apiClient).DescribeExpressConnectRouterRouteMapAssociation("ecr-1:rma-live")
		if err == nil {
			t.Fatal("a malformed container must be an error")
		}
		if errs.NotFoundError(err) {
			t.Fatalf("a malformed container must not be NotFound: %v", err)
		}
	})

	t.Run("confirmedEmptyArrayIsNotFound", func(t *testing.T) {
		apiClient, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{
				"Code":                    "ResourceNotFound.AssociationId",
				"RouteMapAssociationList": []interface{}{},
			}
		})
		_, err := expressconnectrouter.NewService(apiClient).DescribeExpressConnectRouterRouteMapAssociation("ecr-1:rma-gone")
		if err == nil || !errs.NotFoundError(err) {
			t.Fatalf("a confirmed empty array with ResourceNotFound must be NotFound, got %v", err)
		}
	})

	t.Run("deleteNotFoundIsIdempotent", func(t *testing.T) {
		apiClient, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"Code": "ResourceNotFound.AssociationId"}
		})
		// The handler above always returns ResourceNotFound; a typed error path
		// exercised by the service maps it to nil. A 200 with ResourceNotFound
		// Code in body is classified by errs.IsExpectedErrors after the RPC.
		if err := expressconnectrouter.NewService(apiClient).DeleteExpressConnectRouterRouteMapAssociation("ecr-1:rma-gone"); err != nil {
			t.Fatalf("a ResourceNotFound delete must be idempotent, got %v", err)
		}
	})
}

func routeMapAssociationItem(ecrId, associationId, routeMapId, status string, regions []interface{}) map[string]interface{} {
	item := map[string]interface{}{
		"EcrId":         ecrId,
		"AssociationId": associationId,
		"RouteMapId":    routeMapId,
		"Status":        status,
	}
	if regions != nil {
		item["RegionIdList"] = regions
	}
	return item
}
