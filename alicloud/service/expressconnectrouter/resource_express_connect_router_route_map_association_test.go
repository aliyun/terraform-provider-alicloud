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
	"sync/atomic"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/expressconnectrouter"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	frameworkschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const routeMapAssociationResourceId = "alicloud_express_connect_router_route_map_association.default"

const routeMapAssociationsDataSourceId = "data.alicloud_express_connect_router_route_map_associations.default"

var routeMapFixtureTransientErrors = []string{
	"Operation.Blocking",
	"Conflict.Lock",
	"IncorrectStatus.Ecr",
	"IncorrectStatus.EcrAssociation",
	"IncorrectStatus.EcrRegion",
	"OperationDenied.ForceDeleting",
	"InternalErrorTemp",
	errs.ServiceUnavailable,
	"Rejected.Throttling",
	errs.Throttling,
	errs.ThrottlingUser,
}

func routeMapFixtureResponseError(response map[string]interface{}) error {
	if response == nil {
		return nil
	}
	raw, ok := response["Code"]
	if !ok || raw == nil {
		return nil
	}
	code, ok := raw.(string)
	if !ok {
		return errs.NewProviderError(fmt.Sprint(raw), fmt.Sprintf("fixture API returned a non-string Code; response: %v", response))
	}
	if code == "" || code == "200" || code == "Success" {
		return nil
	}
	return errs.NewProviderError(code, fmt.Sprintf("%v; response: %v", response["Message"], response))
}

func routeMapFixtureRpcPost(client *connectivity.AliyunClient, product, version, action string, request map[string]interface{}) (map[string]interface{}, error) {
	response, err := client.RpcPost(product, version, action, map[string]interface{}{}, request, true)
	if err != nil {
		return response, err
	}
	return response, routeMapFixtureResponseError(response)
}

func routeMapFixtureHasErrorCode(err error, codes ...string) bool {
	for err != nil {
		if complexErr, ok := err.(*errs.ComplexError); ok {
			err = complexErr.Cause
			continue
		}
		var sdkErr *tea.SDKError
		if errors.As(err, &sdkErr) {
			return errs.IsExpectedErrorCodes(tea.StringValue(sdkErr.Code), codes)
		}
		var codedErr interface{ ErrorCode() string }
		if errors.As(err, &codedErr) {
			return errs.IsExpectedErrorCodes(codedErr.ErrorCode(), codes)
		}
		return false
	}
	return false
}

func routeMapFixtureNeedRetry(err error) bool {
	return routeMapFixtureHasErrorCode(err, routeMapFixtureTransientErrors...) || helper.NeedRetry(err)
}

// TestAccAliCloudExpressConnectRouterRouteMapAssociation_complete exercises the
// create -> import -> update (region_id_list) -> import -> omitted-scope
// retention -> import -> data source queries -> partial and empty scope updates
// -> import lifecycle. A route map must exist before the association can be
// created; the Express Connect Router API surface cannot create one, so the
// test provisions it through the account-level Cbn CreateRouteMap API (or uses
// TF_ECR_ROUTE_MAP_ID when the account provides one) and removes it on cleanup.
func TestAccAliCloudExpressConnectRouterRouteMapAssociation_complete(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests require TF_ACC; the route map fixture needs the test account credentials")
	}
	t.Setenv("ALICLOUD_REGION", "cn-hangzhou")
	routeMapId := routeMapFixture(t)
	// Captured from the create step so the update step can prove the association
	// kept its identity instead of being destroyed and recreated.
	var associationIdBeforeUpdate string
	rand := tfacctest.RandIntRange(10000, 99999)
	region := os.Getenv("ALICLOUD_REGION")
	name := fmt.Sprintf("tf-testAcc%sexpressconnectrouterroutemapassociation%d", region, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		IDRefreshName:            routeMapAssociationResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRouteMapAssociationDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccRouteMapAssociationBasic(name, routeMapId, []string{"cn-hangzhou"}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(routeMapAssociationResourceId, "id"),
					resource.TestCheckResourceAttrSet(routeMapAssociationResourceId, "association_id"),
					resource.TestCheckResourceAttr(routeMapAssociationResourceId, "region_id_list.#", "1"),
					resource.TestCheckTypeSetElemAttr(routeMapAssociationResourceId, "region_id_list.*", "cn-hangzhou"),
					resource.TestCheckResourceAttrSet(routeMapAssociationResourceId, "status"),
					captureRouteMapAssociationID(&associationIdBeforeUpdate),
				),
			},
			{
				ResourceName:      routeMapAssociationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// region_id_list is updatable in place, so this step updates the
				// association without forcing a replacement.
				Config: testAccRouteMapAssociationBasic(name, routeMapId, []string{"cn-hangzhou", "cn-shanghai"}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(routeMapAssociationResourceId, "region_id_list.#", "2"),
					resource.TestCheckTypeSetElemAttr(routeMapAssociationResourceId, "region_id_list.*", "cn-hangzhou"),
					resource.TestCheckTypeSetElemAttr(routeMapAssociationResourceId, "region_id_list.*", "cn-shanghai"),
					assertRouteMapAssociationIDUnchanged(&associationIdBeforeUpdate),
				),
			},
			{
				ResourceName:      routeMapAssociationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing an Optional+Computed argument retains the remote scope;
				// it is different from the explicit empty update tested below.
				Config: testAccRouteMapAssociationMinimal(name, routeMapId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(routeMapAssociationResourceId, "region_id_list.#", "2"),
					resource.TestCheckTypeSetElemAttr(routeMapAssociationResourceId, "region_id_list.*", "cn-hangzhou"),
					resource.TestCheckTypeSetElemAttr(routeMapAssociationResourceId, "region_id_list.*", "cn-shanghai"),
					assertRouteMapAssociationIDUnchanged(&associationIdBeforeUpdate),
				),
			},
			{
				ResourceName:      routeMapAssociationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// ecr_id is the required server-side filter; the query returns the
				// single association of that router with all exported attributes.
				Config: testAccRouteMapAssociationsQuery(name, routeMapId, []string{"cn-hangzhou", "cn-shanghai"}, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(routeMapAssociationsDataSourceId, "associations.#", "1"),
					resource.TestCheckResourceAttr(routeMapAssociationsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(routeMapAssociationsDataSourceId, "associations.0.id", routeMapAssociationResourceId, "id"),
					resource.TestCheckResourceAttrPair(routeMapAssociationsDataSourceId, "associations.0.association_id", routeMapAssociationResourceId, "association_id"),
					resource.TestCheckResourceAttrPair(routeMapAssociationsDataSourceId, "associations.0.ecr_id", routeMapAssociationResourceId, "ecr_id"),
					resource.TestCheckResourceAttr(routeMapAssociationsDataSourceId, "associations.0.route_map_id", routeMapId),
					resource.TestCheckResourceAttrPair(routeMapAssociationsDataSourceId, "associations.0.status", routeMapAssociationResourceId, "status"),
					resource.TestCheckResourceAttr(routeMapAssociationsDataSourceId, "associations.0.region_id_list.#", "2"),
					resource.TestCheckTypeSetElemAttr(routeMapAssociationsDataSourceId, "associations.0.region_id_list.*", "cn-hangzhou"),
					resource.TestCheckTypeSetElemAttr(routeMapAssociationsDataSourceId, "associations.0.region_id_list.*", "cn-shanghai"),
				),
			},
			{
				Config: testAccRouteMapAssociationsQuery(name, routeMapId, []string{"cn-hangzhou", "cn-shanghai"},
					"association_id = alicloud_express_connect_router_route_map_association.default.association_id"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(routeMapAssociationsDataSourceId, "associations.#", "1"),
					resource.TestCheckResourceAttrPair(routeMapAssociationsDataSourceId, "associations.0.id", routeMapAssociationResourceId, "id"),
				),
			},
			{
				Config: testAccRouteMapAssociationsQuery(name, routeMapId, []string{"cn-hangzhou", "cn-shanghai"},
					"route_map_id = var.route_map_id"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(routeMapAssociationsDataSourceId, "associations.#", "1"),
					resource.TestCheckResourceAttrPair(routeMapAssociationsDataSourceId, "associations.0.id", routeMapAssociationResourceId, "id"),
				),
			},
			{
				Config: testAccRouteMapAssociationsQuery(name, routeMapId, []string{"cn-hangzhou", "cn-shanghai"},
					"status = alicloud_express_connect_router_route_map_association.default.status"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(routeMapAssociationsDataSourceId, "associations.#", "1"),
					resource.TestCheckResourceAttrPair(routeMapAssociationsDataSourceId, "associations.0.id", routeMapAssociationResourceId, "id"),
				),
			},
			{
				Config: testAccRouteMapAssociationsQuery(name, routeMapId, []string{"cn-hangzhou", "cn-shanghai"},
					"ids = [alicloud_express_connect_router_route_map_association.default.id]"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(routeMapAssociationsDataSourceId, "associations.#", "1"),
					resource.TestCheckResourceAttrPair(routeMapAssociationsDataSourceId, "ids.0", routeMapAssociationResourceId, "id"),
				),
			},
			{
				// A legal filter that matches nothing must return an empty result,
				// not the other association in the account nor an error. No
				// association is being deleted during this test, so a DELETING
				// filter can only match nothing.
				Config: testAccRouteMapAssociationsQuery(name, routeMapId, []string{"cn-hangzhou", "cn-shanghai"},
					`status = "DELETING"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(routeMapAssociationsDataSourceId, "associations.#", "0"),
					resource.TestCheckResourceAttr(routeMapAssociationsDataSourceId, "ids.#", "0"),
				),
			},
			{
				Config: testAccRouteMapAssociationBasic(name, routeMapId, []string{"cn-hangzhou"}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(routeMapAssociationResourceId, "region_id_list.#", "1"),
					resource.TestCheckTypeSetElemAttr(routeMapAssociationResourceId, "region_id_list.*", "cn-hangzhou"),
					assertRouteMapAssociationIDUnchanged(&associationIdBeforeUpdate),
				),
			},
			{
				ResourceName:      routeMapAssociationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// An explicit empty scope clears the regions and must stay
				// convergent (no perpetual diff from the omitted API field).
				Config: testAccRouteMapAssociationBasic(name, routeMapId, []string{}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(routeMapAssociationResourceId, "region_id_list.#", "0"),
					assertRouteMapAssociationIDUnchanged(&associationIdBeforeUpdate),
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

// TestAccAliCloudExpressConnectRouterRouteMapAssociation_basic covers the
// minimal configuration: region_id_list is omitted, so the association keeps no
// explicit region scope and the post-apply plan must stay empty.
func TestAccAliCloudExpressConnectRouterRouteMapAssociation_basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests require TF_ACC; the route map fixture needs the test account credentials")
	}
	t.Setenv("ALICLOUD_REGION", "cn-hangzhou")
	routeMapId := routeMapFixture(t)
	rand := tfacctest.RandIntRange(10000, 99999)
	region := os.Getenv("ALICLOUD_REGION")
	name := fmt.Sprintf("tf-testAcc%sexpressconnectrouterroutemapassociationminimal%d", region, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		IDRefreshName:            routeMapAssociationResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRouteMapAssociationDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccRouteMapAssociationMinimal(name, routeMapId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(routeMapAssociationResourceId, "id"),
					resource.TestCheckResourceAttrSet(routeMapAssociationResourceId, "association_id"),
					resource.TestCheckResourceAttrPair(routeMapAssociationResourceId, "ecr_id", "alicloud_express_connect_router_express_connect_router.default", "id"),
					resource.TestCheckResourceAttrSet(routeMapAssociationResourceId, "status"),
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

// TestAccAliCloudExpressConnectRouterRouteMapAssociation_sweep exercises the
// sweeper path on real resources: it deletes this router's associations through
// the same helper the sweep entry uses, requires the List API to confirm that
// none remain, and then lets Terraform destroy the router and fixture.
func TestAccAliCloudExpressConnectRouterRouteMapAssociation_sweep(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests require TF_ACC; the route map fixture needs the test account credentials")
	}
	t.Setenv("ALICLOUD_REGION", "cn-hangzhou")
	routeMapId := routeMapFixture(t)
	rand := tfacctest.RandIntRange(10000, 99999)
	region := os.Getenv("ALICLOUD_REGION")
	name := fmt.Sprintf("tf-testAcc%sexpressconnectrouterroutemapsweep%d", region, rand)
	var ecrId, associationId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// No IDRefreshName: the check removes the association on purpose, so the
		// framework's ID-only refresh would report it as unexpectedly gone.
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRouteMapAssociationDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccRouteMapAssociationBasic(name, routeMapId, []string{"cn-hangzhou"}),
				// The check deletes the association out of band through the sweeper,
				// so the refresh after apply legitimately plans to recreate it.
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(routeMapAssociationResourceId, "id"),
					captureRouteMapEcrAndAssociationID(&ecrId, &associationId),
					func(s *terraform.State) error {
						client := acctest.Provider.Meta().(*connectivity.AliyunClient)
						if err := sweepRouteMapAssociationsForRouter(client, ecrId); err != nil {
							return err
						}
						if _, err := expressconnectrouter.NewService(client).DescribeRouteMapAssociation(ecrId + ":" + associationId); !errs.NotFoundError(err) {
							return fmt.Errorf("association %s:%s is still present after the sweep: %v", ecrId, associationId, err)
						}
						return nil
					},
				),
			},
		},
	})
}

func testAccCheckRouteMapAssociationDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	if err := checkRouteMapAssociationDestroyed(s, func(id string) error {
		_, err := expressconnectrouter.NewService(client).DescribeRouteMapAssociation(id)
		return err
	}); err != nil {
		return err
	}
	return checkRouteMapRouterDestroyed(s, func(id string) error {
		_, err := expressconnectrouter.NewService(client).DescribeExpressConnectRouterExpressConnectRouter(id)
		return err
	})
}

func checkRouteMapRouterDestroyed(s *terraform.State, describe func(string) error) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_express_connect_router_express_connect_router" || rs.Primary == nil || rs.Primary.ID == "" {
			continue
		}
		ecrId := rs.Primary.ID
		err := describe(ecrId)
		if err == nil {
			return fmt.Errorf("express connect router %s still exists", ecrId)
		}
		if !errs.NotFoundError(err) {
			return fmt.Errorf("describing express connect router %s failed: %s", ecrId, err)
		}
		fmt.Printf("[cleanup] router %s is absent from DescribeExpressConnectRouter\n", ecrId)
	}
	return nil
}

// checkRouteMapAssociationDestroyed accepts only the NotFound that
// DescribeRouteMapAssociation constructs itself. A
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

func testAccRouteMapAssociationsQuery(name, routeMapId string, regions []string, filter string) string {
	query := `
data "alicloud_express_connect_router_route_map_associations" "default" {
  ecr_id = alicloud_express_connect_router_route_map_association.default.ecr_id
`
	if filter != "" {
		query += "  " + filter + "\n"
	}
	query += "}\n"
	return testAccRouteMapAssociationBasic(name, routeMapId, regions) + query
}

func testAccRouteMapAssociationBasic(name, routeMapId string, regions []string) string {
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
  alibaba_side_asn = 65534
  ecr_name         = var.name
}

resource "alicloud_express_connect_router_route_map_association" "default" {
  ecr_id         = alicloud_express_connect_router_express_connect_router.default.id
  route_map_id   = var.route_map_id
  region_id_list = [%s]
}
`, name, routeMapId, strings.Join(regionList, ", "))
}

func testAccRouteMapAssociationMinimal(name, routeMapId string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

variable "route_map_id" {
  default = "%s"
}

resource "alicloud_express_connect_router_express_connect_router" "default" {
  alibaba_side_asn = 65534
  ecr_name         = var.name
}

resource "alicloud_express_connect_router_route_map_association" "default" {
  ecr_id       = alicloud_express_connect_router_express_connect_router.default.id
  route_map_id = var.route_map_id
}
`, name, routeMapId)
}

func init() {
	resource.AddTestSweepers("alicloud_express_connect_router_route_map_association", &resource.Sweeper{
		Name: "alicloud_express_connect_router_route_map_association",
		F:    testSweepRouteMapAssociation,
	})
}

func testSweepRouteMapAssociation(region string) error {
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
	testEcrIds, err := testEcrIdsForSweep(client)
	if err != nil {
		return err
	}
	var cleanupErrs []error
	for ecrId := range testEcrIds {
		if err := sweepRouteMapAssociationsForRouter(client, ecrId); err != nil {
			cleanupErrs = append(cleanupErrs, err)
		}
	}
	if len(cleanupErrs) > 0 {
		return errors.Join(cleanupErrs...)
	}
	// The route map fixture is created through the account-level Cbn API, so a
	// run killed before t.Cleanup leaves it behind. Delete it here, after its
	// associations are gone: DeleteRouteMap rejects a route map still in use.
	return sweepOrphanTestRouteMaps(client)
}

// testEcrIdsForSweep lists every ECR and keeps the ones whose name matches a
// test prefix, or all of them when ALICLOUD_SWEEP_ALL_RESOURCES is set.
func testEcrIdsForSweep(client *connectivity.AliyunClient) (map[string]struct{}, error) {
	prefixes := []string{"tf-testacc", "tf_testacc", "terraform-example"}
	testEcrIds := make(map[string]struct{})
	ecrRequest := map[string]interface{}{
		"MaxResults": helper.PageSizeLarge,
	}
	for {
		var ecrResp map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err := retry.RetryContext(context.Background(), 2*time.Minute, func() *retry.RetryError {
			var callErr error
			ecrResp, callErr = routeMapFixtureRpcPost(client, "ExpressConnectRouter", "2023-09-01", "DescribeExpressConnectRouter", ecrRequest)
			if callErr != nil {
				if routeMapFixtureNeedRetry(callErr) {
					wait()
					return retry.RetryableError(callErr)
				}
				return retry.NonRetryableError(callErr)
			}
			return nil
		})
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_express_connect_router_route_map_association", "DescribeExpressConnectRouter", errs.AlibabaCloudSdkGoERROR)
		}
		raw, ok := ecrResp["EcrList"]
		if !ok || raw == nil {
			return nil, fmt.Errorf("DescribeExpressConnectRouter response is missing the EcrList container")
		}
		ecrList, ok := raw.([]interface{})
		if !ok {
			return nil, errs.WrapErrorf(fmt.Errorf("unexpected DescribeExpressConnectRouter response type %T for $.EcrList", raw), errs.FailedGetAttributeMsg, "alicloud_express_connect_router_route_map_association", "$.EcrList", ecrResp)
		}
		for _, v := range ecrList {
			item, ok := v.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("unexpected DescribeExpressConnectRouter element type %T in $.EcrList", v)
			}
			ecrId, ok := item["EcrId"].(string)
			if !ok || ecrId == "" {
				return nil, fmt.Errorf("DescribeExpressConnectRouter returned an item without a non-empty string EcrId")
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
			testEcrIds[ecrId] = struct{}{}
		}
		nextToken, err := routeMapNextToken(ecrResp)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, "alicloud_express_connect_router_route_map_association", "$.NextToken", ecrResp)
		}
		if nextToken == "" {
			return testEcrIds, nil
		}
		ecrRequest["NextToken"] = nextToken
	}
}

// sweepRouteMapAssociationsForRouter deletes every association of one router
// and then re-reads the same list to confirm that none remain, so a sweep ends
// with an observed result instead of a lone delete call.
func sweepRouteMapAssociationsForRouter(client *connectivity.AliyunClient, ecrId string) error {
	associationIds, err := listRouteMapAssociationIds(client, ecrId)
	if err != nil {
		return err
	}
	service := expressconnectrouter.NewService(client)
	var cleanupErrs []error
	for _, associationId := range associationIds {
		id := fmt.Sprintf("%s:%s", ecrId, associationId)
		if err := service.DeleteRouteMapAssociation(id); err != nil {
			cleanupErrs = append(cleanupErrs, err)
		}
	}
	if len(cleanupErrs) > 0 {
		return errors.Join(cleanupErrs...)
	}
	err = retry.RetryContext(context.Background(), 5*time.Minute, func() *retry.RetryError {
		remaining, err := listRouteMapAssociationIds(client, ecrId)
		if err != nil {
			return retry.NonRetryableError(err)
		}
		if len(remaining) > 0 {
			return retry.RetryableError(fmt.Errorf("%d route map associations of %s are still present after the sweep", len(remaining), ecrId))
		}
		return nil
	})
	if err != nil {
		return err
	}
	fmt.Printf("[cleanup] router %s has no route map associations after sweep\n", ecrId)
	return nil
}

// listRouteMapAssociationIds reads every association id of one router.
// ListRouteMapAssociations requires EcrId, so the enumeration is one paginated
// call per router.
func listRouteMapAssociationIds(client *connectivity.AliyunClient, ecrId string) ([]string, error) {
	const listAction = "ListRouteMapAssociations"
	associationIds := make([]string, 0)
	listRequest := map[string]interface{}{
		"EcrId":       ecrId,
		"MaxResults":  helper.PageSizeLarge,
		"ClientToken": helper.BuildClientToken(listAction),
	}
	for {
		var response map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err := retry.RetryContext(context.Background(), 2*time.Minute, func() *retry.RetryError {
			var callErr error
			response, callErr = routeMapFixtureRpcPost(client, "ExpressConnectRouter", "2023-09-01", listAction, listRequest)
			if callErr != nil {
				if routeMapFixtureNeedRetry(callErr) {
					wait()
					return retry.RetryableError(callErr)
				}
				return retry.NonRetryableError(callErr)
			}
			return nil
		})
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_express_connect_router_route_map_association", listAction, errs.AlibabaCloudSdkGoERROR)
		}
		raw, ok := response["RouteMapAssociationList"]
		if !ok || raw == nil {
			return nil, fmt.Errorf("%s response is missing the RouteMapAssociationList container", listAction)
		}
		list, ok := raw.([]interface{})
		if !ok {
			return nil, errs.WrapErrorf(fmt.Errorf("unexpected %s response type %T for $.RouteMapAssociationList", listAction, raw), errs.FailedGetAttributeMsg, listAction, "$.RouteMapAssociationList", response)
		}
		for _, v := range list {
			item, ok := v.(map[string]interface{})
			if !ok {
				return nil, errs.WrapErrorf(fmt.Errorf("unexpected %s element type %T in $.RouteMapAssociationList", listAction, v), errs.FailedGetAttributeMsg, listAction, "$.RouteMapAssociationList", response)
			}
			associationId, ok := item["AssociationId"].(string)
			if !ok || associationId == "" {
				return nil, fmt.Errorf("%s returned an item without a non-empty string AssociationId", listAction)
			}
			if status, _ := item["Status"].(string); status == "DELETED" {
				continue
			}
			associationIds = append(associationIds, associationId)
		}
		nextToken, err := routeMapNextToken(response)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, listAction, "$.NextToken", response)
		}
		if nextToken == "" {
			return associationIds, nil
		}
		listRequest["NextToken"] = nextToken
	}
}

// sweepOrphanTestRouteMaps deletes route maps that createTestRouteMap created
// for this resource's acceptance tests. ListRouteMaps has no name filter, so
// every page is read and matched locally.
func sweepOrphanTestRouteMaps(client *connectivity.AliyunClient) error {
	const (
		listAction   = "ListRouteMaps"
		routeMapName = "tf-testacc-ecr-routemap-"
	)
	var targets []string
	request := map[string]interface{}{"MaxResults": helper.PageSizeLarge}
	for {
		var response map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err := retry.RetryContext(context.Background(), 2*time.Minute, func() *retry.RetryError {
			var callErr error
			response, callErr = routeMapFixtureRpcPost(client, "Cbn", "2017-09-12", listAction, request)
			if callErr != nil {
				if routeMapFixtureNeedRetry(callErr) {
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
		raw, ok := response["RouteMaps"]
		if !ok || raw == nil {
			return fmt.Errorf("%s response is missing the RouteMaps container", listAction)
		}
		list, ok := raw.([]interface{})
		if !ok {
			return errs.WrapErrorf(fmt.Errorf("unexpected %s response type %T for $.RouteMaps", listAction, raw), errs.FailedGetAttributeMsg, listAction, "$.RouteMaps", response)
		}
		for _, v := range list {
			item, ok := v.(map[string]interface{})
			if !ok {
				return errs.WrapErrorf(fmt.Errorf("unexpected %s element type %T in $.RouteMaps", listAction, v), errs.FailedGetAttributeMsg, listAction, "$.RouteMaps", response)
			}
			routeMapId, ok := item["RouteMapId"].(string)
			if !ok || routeMapId == "" {
				return fmt.Errorf("%s returned an item without a non-empty string RouteMapId", listAction)
			}
			if !sweep.SweepAll() && !strings.HasPrefix(strings.ToLower(fmt.Sprint(item["Name"])), routeMapName) {
				continue
			}
			targets = append(targets, routeMapId)
		}
		nextToken, err := routeMapNextToken(response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, listAction, "$.NextToken", response)
		}
		if nextToken == "" {
			break
		}
		request["NextToken"] = nextToken
	}

	var cleanupErrs []error
	for _, routeMapId := range targets {
		if err := deleteTestRouteMap(client, routeMapId); err != nil {
			cleanupErrs = append(cleanupErrs, err)
		}
	}
	if len(cleanupErrs) > 0 {
		return errors.Join(cleanupErrs...)
	}
	return nil
}

// routeMapFixture returns a route map id the association can bind to. The
// account-provided TF_ECR_ROUTE_MAP_ID wins when set; otherwise the test creates
// one through the account-level Cbn CreateRouteMap API, because the Express
// Connect Router API surface cannot create route maps, and deletes it on
// cleanup.
func routeMapFixture(t *testing.T) string {
	t.Helper()
	if v := os.Getenv("TF_ECR_ROUTE_MAP_ID"); v != "" {
		return v
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Fatalf("route map fixture: resolving the test account client: %s", err)
	}
	client := rawClient.(*connectivity.AliyunClient)
	routeMapId, err := prepareTestRouteMap(client, func(routeMapId string) {
		t.Cleanup(func() {
			if err := deleteTestRouteMap(client, routeMapId); err != nil {
				t.Errorf("route map fixture: deleting %s: %s", routeMapId, err)
			}
		})
	})
	if err != nil {
		t.Fatalf("route map fixture: %s", err)
	}
	return routeMapId
}

func prepareTestRouteMap(client *connectivity.AliyunClient, registerCleanup func(string)) (string, error) {
	routeMapId, err := createTestRouteMap(client)
	if err != nil {
		return "", err
	}
	registerCleanup(routeMapId)
	if err := waitTestRouteMapStatus(client, routeMapId, "Active"); err != nil {
		return routeMapId, err
	}
	return routeMapId, nil
}

// createTestRouteMap retries a colliding priority: route map priorities are
// unique per account, so a concurrent run can claim the random one first.
func createTestRouteMap(client *connectivity.AliyunClient) (string, error) {
	const action = "CreateRouteMap"
	var lastErr error
	for attempt := 0; attempt < 10; attempt++ {
		// Built per attempt but outside the retry closure: a retried RPC reuses
		// the token so the server deduplicates it, while a new priority attempt
		// is a new logical create.
		request := map[string]interface{}{
			"Priority":    tfacctest.RandIntRange(1, 100),
			"Direction":   "Inbound",
			"Name":        fmt.Sprintf("tf-testAcc-ecr-routemap-%d", tfacctest.RandIntRange(100000, 999999)),
			"ClientToken": helper.BuildClientToken(action),
		}
		var response map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		// Cbn may hold the account-level route map lock for minutes while another
		// create is still settling, so the transient budget matches the delete
		// path instead of failing a parallel case after one minute.
		err := retry.RetryContext(context.Background(), 5*time.Minute, func() *retry.RetryError {
			var callErr error
			response, callErr = routeMapFixtureRpcPost(client, "Cbn", "2017-09-12", action, request)
			if callErr != nil {
				if routeMapFixtureNeedRetry(callErr) {
					wait()
					return retry.RetryableError(callErr)
				}
				return retry.NonRetryableError(callErr)
			}
			return nil
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			if routeMapFixtureHasErrorCode(err, "InvalidOperation.RouteMapPriorityConflict") {
				lastErr = err
				continue
			}
			return "", errs.WrapErrorf(err, errs.DefaultErrorMsg, "RouteMap", action, errs.AlibabaCloudSdkGoERROR)
		}
		raw, err := jsonpath.Get("$.RouteMapId", response)
		if err != nil {
			return "", fmt.Errorf("%s returned no RouteMapId: %s", action, err)
		}
		routeMapId, ok := raw.(string)
		if !ok || routeMapId == "" {
			return "", fmt.Errorf("%s returned a non-string or empty RouteMapId: %T %v", action, raw, raw)
		}
		return routeMapId, nil
	}
	return "", fmt.Errorf("no free route map priority after 10 attempts: %w", lastErr)
}

// deleteTestRouteMap removes the fixture and waits until ListRouteMaps stops
// returning it, so the cleanup result is an observed fact rather than a lone
// successful API call.
func deleteTestRouteMap(client *connectivity.AliyunClient, routeMapId string) error {
	const action = "DeleteRouteMap"
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err := retry.RetryContext(context.Background(), 5*time.Minute, func() *retry.RetryError {
		request := map[string]interface{}{"RouteMapId": routeMapId}
		response, callErr := routeMapFixtureRpcPost(client, "Cbn", "2017-09-12", action, request)
		logs.AddDebug(action, response, request)
		if callErr != nil {
			// A confirmed absent route map is the terminal success of a delete.
			// Retrying it would only burn the whole budget before being ignored.
			if routeMapFixtureHasErrorCode(callErr, "InstanceNotExist.RouteMap") {
				return nil
			}
			if routeMapFixtureHasErrorCode(callErr, "IncorrectStatus.RouteMap", "InvalidOperation.RouteMapAssociationExist") ||
				routeMapFixtureNeedRetry(callErr) {
				wait()
				return retry.RetryableError(callErr)
			}
			return retry.NonRetryableError(callErr)
		}
		return nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, routeMapId, action, errs.AlibabaCloudSdkGoERROR)
	}
	// Keep observing the List API even after an idempotent NotFound response, so
	// the cleanup result stays an observed fact.
	if err := waitTestRouteMapStatus(client, routeMapId, ""); err != nil {
		return err
	}
	fmt.Printf("[cleanup] route map %s deleted and absent from ListRouteMaps\n", routeMapId)
	return nil
}

// waitTestRouteMapStatus polls ListRouteMaps for the route map. An empty target
// status waits until the route map is gone.
func waitTestRouteMapStatus(client *connectivity.AliyunClient, routeMapId, targetStatus string) error {
	const action = "ListRouteMaps"
	deadline := time.Now().Add(3 * time.Minute)
	for {
		request := map[string]interface{}{"RouteMapIds": []string{routeMapId}}
		response, err := routeMapFixtureRpcPost(client, "Cbn", "2017-09-12", action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			if routeMapFixtureHasErrorCode(err, "InstanceNotExist.RouteMap") {
				if targetStatus == "" {
					return nil
				}
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, routeMapId, action, errs.AlibabaCloudSdkGoERROR)
			}
			if !routeMapFixtureNeedRetry(err) {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, routeMapId, action, errs.AlibabaCloudSdkGoERROR)
			}
		} else {
			status, found, err := routeMapTestStatus(response, routeMapId)
			if err != nil {
				return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, routeMapId, "$.RouteMaps", response)
			}
			if !found {
				if targetStatus == "" {
					return nil
				}
			} else {
				if targetStatus != "" && status == targetStatus {
					return nil
				}
				if status == "Deleting" && targetStatus == "Active" {
					return fmt.Errorf("route map %s is already deleting", routeMapId)
				}
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("route map %s did not reach status %q in time", routeMapId, targetStatus)
		}
		time.Sleep(5 * time.Second)
	}
}

// routeMapTestStatus reads the target route map status from a ListRouteMaps
// response. A missing or malformed container or element is an error: reading it
// as "not found" would turn a broken response into a successful delete.
func routeMapTestStatus(response map[string]interface{}, routeMapId string) (string, bool, error) {
	raw, ok := response["RouteMaps"]
	if !ok || raw == nil {
		return "", false, fmt.Errorf("ListRouteMaps response is missing the RouteMaps container")
	}
	list, ok := raw.([]interface{})
	if !ok {
		return "", false, fmt.Errorf("unexpected ListRouteMaps response type %T for $.RouteMaps", raw)
	}
	for _, v := range list {
		item, ok := v.(map[string]interface{})
		if !ok {
			return "", false, fmt.Errorf("unexpected ListRouteMaps element type %T in $.RouteMaps", v)
		}
		itemRouteMapId, ok := item["RouteMapId"].(string)
		if !ok || itemRouteMapId == "" {
			return "", false, fmt.Errorf("ListRouteMaps item has a non-string or empty RouteMapId: %T %v", item["RouteMapId"], item["RouteMapId"])
		}
		if itemRouteMapId == routeMapId {
			return fmt.Sprint(item["Status"]), true, nil
		}
	}
	return "", false, nil
}

// routeMapNextToken reads a pagination token and rejects a non-string value
// instead of reading it as the last page and skipping the remaining pages.
func routeMapNextToken(response map[string]interface{}) (string, error) {
	if response == nil {
		return "", nil
	}
	raw, ok := response["NextToken"]
	if !ok || raw == nil {
		return "", nil
	}
	token, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("unexpected NextToken type %T in a paginated response", raw)
	}
	return token, nil
}

// captureRouteMapAssociationID stores the current composite id so the update
// step can prove the association was updated in place instead of replaced.
func captureRouteMapAssociationID(target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[routeMapAssociationResourceId]
		if !ok {
			return fmt.Errorf("resource %s is missing from state", routeMapAssociationResourceId)
		}
		if rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("resource %s has no id in state", routeMapAssociationResourceId)
		}
		*target = rs.Primary.ID
		return nil
	}
}

// assertRouteMapAssociationIDUnchanged fails when an update changed the
// composite id, which means the provider replaced the association (or its ECR)
// instead of applying the region scope in place.
func assertRouteMapAssociationIDUnchanged(expected *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if *expected == "" {
			return fmt.Errorf("no association id was captured before the update")
		}
		rs, ok := s.RootModule().Resources[routeMapAssociationResourceId]
		if !ok {
			return fmt.Errorf("resource %s is missing from state", routeMapAssociationResourceId)
		}
		if rs.Primary == nil {
			return fmt.Errorf("resource %s has no primary state", routeMapAssociationResourceId)
		}
		if rs.Primary.ID != *expected {
			return fmt.Errorf("association id changed from %q to %q during the update; the provider replaced the association instead of updating it in place", *expected, rs.Primary.ID)
		}
		return nil
	}
}

// captureRouteMapEcrAndAssociationID splits the composite id captured from state
// so the sweeper test can address the same association through the list API.
func captureRouteMapEcrAndAssociationID(ecrId, associationId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[routeMapAssociationResourceId]
		if !ok {
			return fmt.Errorf("resource %s is missing from state", routeMapAssociationResourceId)
		}
		if rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("resource %s has no id in state", routeMapAssociationResourceId)
		}
		parts := strings.SplitN(rs.Primary.ID, ":", 2)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return fmt.Errorf("unexpected composite id %q", rs.Primary.ID)
		}
		*ecrId, *associationId = parts[0], parts[1]
		return nil
	}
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
	client, err := connectivity.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	// ExpressConnectRouter's config-endpoint key is mapped to "ecr" in
	// productCodeToConfigEndpoints, while loadApiEndpoint falls back to the
	// raw product code. Store both so the unit-test client resolves the
	// endpoint regardless of which lookup path runs. Cbn serves the route map
	// fixture and is keyed by its lower-cased product code.
	endpoints.Store("expressconnectrouter", endpoint)
	endpoints.Store("ecr", endpoint)
	endpoints.Store("cbn", endpoint)
	return client, recorder
}

func routeMapAssociationResourceSchemaForTest(t *testing.T, client *connectivity.AliyunClient) (frameworkresource.Resource, frameworkschema.Schema) {
	t.Helper()
	r := expressconnectrouter.NewRouteMapAssociationResource()
	configurable, ok := r.(frameworkresource.ResourceWithConfigure)
	if !ok {
		t.Fatal("resource does not support Configure")
	}
	var cresp frameworkresource.ConfigureResponse
	configurable.Configure(context.Background(), frameworkresource.ConfigureRequest{ProviderData: client}, &cresp)
	if cresp.Diagnostics.HasError() {
		t.Fatalf("Configure diagnostics: %+v", cresp.Diagnostics)
	}
	var sresp frameworkresource.SchemaResponse
	r.Schema(context.Background(), frameworkresource.SchemaRequest{}, &sresp)
	if sresp.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %+v", sresp.Diagnostics)
	}
	return r, sresp.Schema
}

func TestUnitRouteMapAssociationRejectsNullRegionElements(t *testing.T) {
	client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
		return http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedTestCall"}
	})
	r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
	objectType, ok := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected resource schema type %T", resourceSchema.Type().TerraformType(context.Background()))
	}
	raw := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attrType := range objectType.AttributeTypes {
		raw[name] = tftypes.NewValue(attrType, nil)
	}
	raw["id"] = tftypes.NewValue(tftypes.String, "ecr-1:rma-1")
	raw["ecr_id"] = tftypes.NewValue(tftypes.String, "ecr-1")
	raw["association_id"] = tftypes.NewValue(tftypes.String, "rma-1")
	raw["route_map_id"] = tftypes.NewValue(tftypes.String, "rm-1")
	raw["region_id_list"] = tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, []tftypes.Value{
		tftypes.NewValue(tftypes.String, nil),
	})

	t.Run("create", func(t *testing.T) {
		resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
		r.Create(context.Background(), frameworkresource.CreateRequest{
			Plan: tfsdk.Plan{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("a null region_id_list element must fail Create")
		}
	})
	t.Run("update", func(t *testing.T) {
		resp := &frameworkresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)}}
		r.Update(context.Background(), frameworkresource.UpdateRequest{
			Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
			State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("a null region_id_list element must fail Update")
		}
	})
	if len(recorder.actions) != 0 {
		t.Fatalf("invalid region elements must not trigger RPC calls: %v", recorder.actions)
	}
}

func TestUnitRouteMapAssociationRejectsUnknownRegionElements(t *testing.T) {
	for name, elements := range map[string][]tftypes.Value{
		"unknownOnly": {tftypes.NewValue(tftypes.String, tftypes.UnknownValue)},
		"validAndUnknown": {
			tftypes.NewValue(tftypes.String, "cn-hangzhou"),
			tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		},
	} {
		t.Run(name, func(t *testing.T) {
			client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
				return http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedTestCall"}
			})
			r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
			objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
			raw := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
			for attributeName, attrType := range objectType.AttributeTypes {
				raw[attributeName] = tftypes.NewValue(attrType, nil)
			}
			raw["id"] = tftypes.NewValue(tftypes.String, "ecr-1:rma-1")
			raw["ecr_id"] = tftypes.NewValue(tftypes.String, "ecr-1")
			raw["association_id"] = tftypes.NewValue(tftypes.String, "rma-1")
			raw["route_map_id"] = tftypes.NewValue(tftypes.String, "rm-1")
			raw["region_id_list"] = tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, elements)

			t.Run("create", func(t *testing.T) {
				resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
				r.Create(context.Background(), frameworkresource.CreateRequest{
					Plan: tfsdk.Plan{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
				}, resp)
				if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics.Errors()[0].Detail(), "known, non-null string") {
					t.Fatalf("an unknown region_id_list element must fail Create with a useful diagnostic: %+v", resp.Diagnostics)
				}
			})
			t.Run("update", func(t *testing.T) {
				resp := &frameworkresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)}}
				r.Update(context.Background(), frameworkresource.UpdateRequest{
					Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
					State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
				}, resp)
				if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics.Errors()[0].Detail(), "known, non-null string") {
					t.Fatalf("an unknown region_id_list element must fail Update with a useful diagnostic: %+v", resp.Diagnostics)
				}
			})
			if len(recorder.actions) != 0 {
				t.Fatalf("unknown region elements must not trigger RPC calls: %v", recorder.actions)
			}
		})
	}
}

func TestUnitRouteMapAssociationFixtureCleanupOnWaitFailure(t *testing.T) {
	const routeMapId = "rm-wait-failure"
	client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "CreateRouteMap":
			return http.StatusOK, map[string]interface{}{"RouteMapId": routeMapId}
		case "ListRouteMaps":
			return http.StatusOK, map[string]interface{}{"RouteMaps": []interface{}{
				map[string]interface{}{"RouteMapId": routeMapId, "Status": "Deleting"},
			}}
		default:
			t.Fatalf("unexpected action %q", action)
			return http.StatusBadRequest, nil
		}
	})

	var cleanupId string
	gotId, err := prepareTestRouteMap(client, func(id string) {
		cleanupId = id
	})
	if err == nil {
		t.Fatal("the terminal Deleting status must fail the Active wait")
	}
	if gotId != routeMapId {
		t.Fatalf("returned route map id = %q, want %q", gotId, routeMapId)
	}
	if cleanupId != routeMapId {
		t.Fatalf("cleanup registered id = %q, want %q", cleanupId, routeMapId)
	}
}

func TestUnitRouteMapAssociationSweepWaitsForDeletion(t *testing.T) {
	var listCalls int32
	client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "ListRouteMapAssociations":
			if atomic.AddInt32(&listCalls, 1) <= 2 {
				return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{
					routeMapAssociationItem("ecr-1", "rma-1", "rm-1", "DELETING", nil),
				}}
			}
			return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{}}
		case "DeleteRouteMapAssociation":
			return http.StatusOK, map[string]interface{}{}
		default:
			t.Fatalf("unexpected action %q", action)
			return http.StatusBadRequest, nil
		}
	})

	if err := sweepRouteMapAssociationsForRouter(client, "ecr-1"); err != nil {
		t.Fatalf("sweep did not wait for asynchronous deletion: %v", err)
	}
	if got := atomic.LoadInt32(&listCalls); got != 3 {
		t.Fatalf("ListRouteMapAssociations calls = %d, want initial list plus two cleanup reads", got)
	}
	deletes := recorder.formsByAction("DeleteRouteMapAssociation")
	if len(deletes) != 1 || deletes[0].Get("EcrId") != "ecr-1" || deletes[0].Get("AssociationId") != "rma-1" {
		t.Fatalf("unexpected delete requests: %v", deletes)
	}
}

func TestUnitRouteMapAssociationSweepSkipsDeleted(t *testing.T) {
	client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
		if action != "ListRouteMapAssociations" {
			t.Fatalf("unexpected action %q", action)
			return http.StatusBadRequest, nil
		}
		return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{
			routeMapAssociationItem("ecr-1", "rma-1", "rm-1", "DELETED", nil),
		}}
	})

	if err := sweepRouteMapAssociationsForRouter(client, "ecr-1"); err != nil {
		t.Fatalf("sweep did not treat DELETED as absent: %v", err)
	}
	if got := len(recorder.formsByAction("ListRouteMapAssociations")); got != 2 {
		t.Fatalf("ListRouteMapAssociations calls = %d, want initial list plus cleanup read", got)
	}
	if got := len(recorder.formsByAction("DeleteRouteMapAssociation")); got != 0 {
		t.Fatalf("DELETED association must not be deleted again, calls = %d", got)
	}
}

func TestUnitRouteMapFixtureTerminalBodyCodeClassification(t *testing.T) {
	tests := []struct {
		name   string
		action string
		body   map[string]interface{}
		run    func(*connectivity.AliyunClient) error
	}{
		{
			name: "describeEcr", action: "DescribeExpressConnectRouter",
			body: map[string]interface{}{"EcrList": []interface{}{}},
			run: func(client *connectivity.AliyunClient) error {
				_, err := testEcrIdsForSweep(client)
				return err
			},
		},
		{
			name: "listAssociations", action: "ListRouteMapAssociations",
			body: map[string]interface{}{"RouteMapAssociationList": []interface{}{}},
			run: func(client *connectivity.AliyunClient) error {
				_, err := listRouteMapAssociationIds(client, "ecr-1")
				return err
			},
		},
		{
			name: "sweepRouteMaps", action: "ListRouteMaps",
			body: map[string]interface{}{"RouteMaps": []interface{}{}},
			run:  sweepOrphanTestRouteMaps,
		},
		{
			name: "createRouteMap", action: "CreateRouteMap",
			body: map[string]interface{}{"RouteMapId": "rm-terminal"},
			run: func(client *connectivity.AliyunClient) error {
				_, err := createTestRouteMap(client)
				return err
			},
		},
		{
			name: "deleteRouteMap", action: "DeleteRouteMap",
			body: map[string]interface{}{},
			run: func(client *connectivity.AliyunClient) error {
				return deleteTestRouteMap(client, "rm-terminal")
			},
		},
		{
			name: "waitRouteMapAbsence", action: "ListRouteMaps",
			body: map[string]interface{}{"RouteMaps": []interface{}{}},
			run: func(client *connectivity.AliyunClient) error {
				return waitTestRouteMapStatus(client, "rm-terminal", "")
			},
		},
	}
	for _, test := range tests {
		for _, message := range []interface{}{"", nil} {
			t.Run(fmt.Sprintf("%s/message_%v", test.name, message), func(t *testing.T) {
				client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
					body := map[string]interface{}{
						"Code": "AccessDenied", "Message": message, "RequestId": "fixture-terminal-request",
					}
					for key, value := range test.body {
						body[key] = value
					}
					return http.StatusOK, body
				})
				err := test.run(client)
				if err == nil {
					t.Fatal("a terminal body Code with an empty container must not become successful empty/absence")
				}
				if !strings.Contains(err.Error(), "AccessDenied") || !strings.Contains(err.Error(), "fixture-terminal-request") {
					t.Fatalf("terminal error lost Code or RequestId: %v", err)
				}
				if len(recorder.actions) != 1 || recorder.actions[0] != test.action {
					t.Fatalf("terminal error must fail fast on %s, got actions %v", test.action, recorder.actions)
				}
			})
		}
	}
}

func TestUnitRouteMapFixtureTransientBodyCodeClassification(t *testing.T) {
	tests := []struct {
		name           string
		action         string
		transientCode  string
		successBody    map[string]interface{}
		followupAction string
		followupBody   map[string]interface{}
		run            func(*connectivity.AliyunClient) error
	}{
		{
			name: "describeEcr", action: "DescribeExpressConnectRouter", transientCode: "OperationDenied.ForceDeleting",
			successBody: map[string]interface{}{"EcrList": []interface{}{}},
			run: func(client *connectivity.AliyunClient) error {
				_, err := testEcrIdsForSweep(client)
				return err
			},
		},
		{
			name: "listAssociations", action: "ListRouteMapAssociations", transientCode: "Conflict.Lock",
			successBody: map[string]interface{}{"RouteMapAssociationList": []interface{}{}},
			run: func(client *connectivity.AliyunClient) error {
				_, err := listRouteMapAssociationIds(client, "ecr-1")
				return err
			},
		},
		{
			name: "sweepRouteMaps", action: "ListRouteMaps", transientCode: "Operation.Blocking",
			successBody: map[string]interface{}{"RouteMaps": []interface{}{}},
			run:         sweepOrphanTestRouteMaps,
		},
		{
			name: "createRouteMap", action: "CreateRouteMap", transientCode: "ServiceUnavailable",
			successBody: map[string]interface{}{"RouteMapId": "rm-transient"},
			run: func(client *connectivity.AliyunClient) error {
				_, err := createTestRouteMap(client)
				return err
			},
		},
		{
			name: "deleteRouteMap", action: "DeleteRouteMap", transientCode: "Throttling.User",
			successBody: map[string]interface{}{}, followupAction: "ListRouteMaps",
			followupBody: map[string]interface{}{"RouteMaps": []interface{}{}},
			run: func(client *connectivity.AliyunClient) error {
				return deleteTestRouteMap(client, "rm-transient")
			},
		},
		{
			name: "waitRouteMapActive", action: "ListRouteMaps", transientCode: "Rejected.Throttling",
			successBody: map[string]interface{}{"RouteMaps": []interface{}{map[string]interface{}{"RouteMapId": "rm-transient", "Status": "Active"}}},
			run: func(client *connectivity.AliyunClient) error {
				return waitTestRouteMapStatus(client, "rm-transient", "Active")
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var actionCalls int32
			client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
				switch action {
				case test.action:
					if atomic.AddInt32(&actionCalls, 1) == 1 {
						return http.StatusOK, map[string]interface{}{
							"Code": test.transientCode, "Message": nil, "RequestId": "fixture-transient-request",
						}
					}
					return http.StatusOK, test.successBody
				case test.followupAction:
					return http.StatusOK, test.followupBody
				default:
					t.Fatalf("unexpected action %q", action)
					return http.StatusBadRequest, nil
				}
			})
			if err := test.run(client); err != nil {
				t.Fatalf("transient body Code %s was not retried to a valid success: %v", test.transientCode, err)
			}
			if got := atomic.LoadInt32(&actionCalls); got != 2 {
				t.Fatalf("%s calls = %d, want one transient failure and one success", test.action, got)
			}
		})
	}
}

func TestUnitRouteMapFixtureNotFoundBodyCode(t *testing.T) {
	t.Run("deleteAndAbsenceWaitSucceed", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{
				"Code": "InstanceNotExist.RouteMap", "Message": nil, "RequestId": "fixture-not-found-request",
				"RouteMaps": []interface{}{},
			}
		})
		if err := deleteTestRouteMap(client, "rm-gone"); err != nil {
			t.Fatalf("authoritative route map NotFound must be idempotent: %v", err)
		}
		if len(recorder.formsByAction("DeleteRouteMap")) != 1 || len(recorder.formsByAction("ListRouteMaps")) != 1 {
			t.Fatalf("unexpected Delete/List calls for authoritative NotFound: %v", recorder.actions)
		}
	})

	t.Run("activeWaitDoesNotAcceptAbsence", func(t *testing.T) {
		client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{
				"Code": "InstanceNotExist.RouteMap", "Message": nil, "RouteMaps": []interface{}{},
			}
		})
		if err := waitTestRouteMapStatus(client, "rm-gone", "Active"); err == nil {
			t.Fatal("an Active wait must not treat authoritative absence as Active")
		}
	})
}

func TestUnitRouteMapFixtureRejectsNotFoundTextCollision(t *testing.T) {
	for _, test := range []struct {
		name   string
		action string
		run    func(*connectivity.AliyunClient) error
	}{
		{
			name: "delete", action: "DeleteRouteMap",
			run: func(client *connectivity.AliyunClient) error {
				return deleteTestRouteMap(client, "rm-denied")
			},
		},
		{
			name: "absenceWait", action: "ListRouteMaps",
			run: func(client *connectivity.AliyunClient) error {
				return waitTestRouteMapStatus(client, "rm-denied", "")
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
				return http.StatusOK, map[string]interface{}{
					"Code": "AccessDenied", "Message": "InstanceNotExist.RouteMap", "RequestId": "fixture-collision-request",
					"RouteMaps": []interface{}{},
				}
			})
			err := test.run(client)
			if err == nil || !strings.Contains(err.Error(), "AccessDenied") {
				t.Fatalf("a terminal Code must not become NotFound through message text: %v", err)
			}
			if len(recorder.actions) != 1 || recorder.actions[0] != test.action {
				t.Fatalf("text-collision error must fail fast on %s, got %v", test.action, recorder.actions)
			}
		})
	}
}

// TestUnitRouteMapAssociationDescribeIdentity verifies the
// collection read resolves the target by exact AssociationId/EcrId, that the
// AssociationId/EcrId filters are sent, and that a confirmed empty array maps
// to NotFound while a malformed container stays an error.
func TestUnitRouteMapAssociationDescribeIdentity(t *testing.T) {
	target := routeMapAssociationItem("ecr-1", "rma-target", "rm-1", "ACTIVE", nil)
	decoy := routeMapAssociationItem("ecr-1", "rma-decoy", "rm-2", "ACTIVE", nil)
	deletedTarget := routeMapAssociationItem("ecr-1", "rma-target", "rm-1", "DELETED", nil)
	cases := map[string]struct {
		list         []interface{}
		wantId       string
		wantNotFound bool
	}{
		"decoyFirstTargetSecond": {list: []interface{}{decoy, target}, wantId: "rma-target"},
		"targetFirstDecoySecond": {list: []interface{}{target, decoy}, wantId: "rma-target"},
		"emptyList":              {list: []interface{}{}, wantNotFound: true},
		"deletedTarget":          {list: []interface{}{deletedTarget}, wantNotFound: true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			apiClient, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
				return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": c.list}
			})
			object, err := expressconnectrouter.NewService(apiClient).DescribeRouteMapAssociation("ecr-1:rma-target")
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

func TestUnitRouteMapAssociationDeletedStatusIsAbsent(t *testing.T) {
	t.Run("readRemovesState", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{
				routeMapAssociationItem("ecr-1", "rma-1", "rm-1", "DELETED", nil),
			}}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := routeMapAssociationBodyCodeRaw(objectType, true)
		resp := &frameworkresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)}}
		r.Read(context.Background(), frameworkresource.ReadRequest{
			State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read with DELETED status failed: %+v", resp.Diagnostics)
		}
		if !resp.State.Raw.IsNull() {
			t.Fatal("Read kept a DELETED association in state")
		}
		if got := len(recorder.formsByAction("ListRouteMapAssociations")); got != 1 {
			t.Fatalf("Read List calls = %d, want 1", got)
		}
	})

	t.Run("checkDestroyAcceptsDeleted", func(t *testing.T) {
		client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{
				routeMapAssociationItem("ecr-1", "rma-1", "rm-1", "DELETED", nil),
			}}
		})
		state := &terraform.State{Modules: []*terraform.ModuleState{{
			Path: []string{"root"},
			Resources: map[string]*terraform.ResourceState{
				"alicloud_express_connect_router_route_map_association.default": {
					Type:    "alicloud_express_connect_router_route_map_association",
					Primary: &terraform.InstanceState{ID: "ecr-1:rma-1"},
				},
			},
		}}}
		if err := checkRouteMapAssociationDestroyed(state, func(id string) error {
			_, err := expressconnectrouter.NewService(client).DescribeRouteMapAssociation(id)
			return err
		}); err != nil {
			t.Fatalf("CheckDestroy rejected a DELETED association: %v", err)
		}
	})
}

// TestUnitRouteMapAssociationReadParentEcrMissing covers the read side of the
// F-01 idempotent semantics: when the parent ECR was deleted out of band, the
// List call reports ResourceNotFound.EcrId and the refresh must converge to
// NotFound instead of failing terraform destroy's default refresh. A terminal
// code carrying the parent's NotFound text stays an error.
func TestUnitRouteMapAssociationReadParentEcrMissing(t *testing.T) {
	t.Run("readRemovesState", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			if action != "ListRouteMapAssociations" {
				t.Fatalf("unexpected action %q", action)
				return http.StatusBadRequest, nil
			}
			return http.StatusOK, map[string]interface{}{"Code": "ResourceNotFound.EcrId"}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := routeMapAssociationBodyCodeRaw(objectType, true)
		resp := &frameworkresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)}}
		r.Read(context.Background(), frameworkresource.ReadRequest{
			State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read with a missing parent ECR failed: %+v", resp.Diagnostics)
		}
		if !resp.State.Raw.IsNull() {
			t.Fatal("Read kept an association in state whose parent ECR is gone")
		}
		if got := len(recorder.formsByAction("ListRouteMapAssociations")); got != 1 {
			t.Fatalf("Read List calls = %d, want 1", got)
		}
	})

	t.Run("terminalCodeWithEcrIdNotFoundTextFails", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			if action != "ListRouteMapAssociations" {
				t.Fatalf("unexpected action %q", action)
				return http.StatusBadRequest, nil
			}
			return http.StatusOK, map[string]interface{}{
				"Code": "AccessDenied", "Message": "ResourceNotFound.EcrId", "RequestId": "read-collision-request",
			}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := routeMapAssociationBodyCodeRaw(objectType, true)
		resp := &frameworkresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)}}
		r.Read(context.Background(), frameworkresource.ReadRequest{
			State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		assertRouteMapAssociationBodyError(t, resp.Diagnostics, "AccessDenied", "ResourceNotFound.EcrId", "read-collision-request")
		if !resp.State.Raw.IsNull() {
			// The state must be untouched by the failed read, not removed.
			t.Fatal("a failed read must not remove the resource from state")
		}
		if got := len(recorder.formsByAction("ListRouteMapAssociations")); got != 1 {
			t.Fatalf("Read List calls = %d, want 1", got)
		}
	})
}

// TestUnitRouteMapAssociationReadMissingContainer covers the resource side of
// the F-03 defensive parsing: a 2xx ListRouteMapAssociations response whose
// RouteMapAssociationList container is omitted converges to absence instead of
// surfacing a generic parse error, so the refresh removes the resource from
// state and the delete wait terminates on gone. A malformed (non-array)
// container stays an error on both paths.
func TestUnitRouteMapAssociationReadMissingContainer(t *testing.T) {
	t.Run("readRemovesState", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			if action != "ListRouteMapAssociations" {
				t.Fatalf("unexpected action %q", action)
				return http.StatusBadRequest, nil
			}
			return http.StatusOK, map[string]interface{}{}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := routeMapAssociationBodyCodeRaw(objectType, true)
		resp := &frameworkresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)}}
		r.Read(context.Background(), frameworkresource.ReadRequest{
			State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read with a missing container failed: %+v", resp.Diagnostics)
		}
		if !resp.State.Raw.IsNull() {
			t.Fatal("Read kept an association in state whose list container is missing")
		}
		if got := len(recorder.formsByAction("ListRouteMapAssociations")); got != 1 {
			t.Fatalf("Read List calls = %d, want 1", got)
		}
	})

	t.Run("deleteWaitTerminates", func(t *testing.T) {
		client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			if action != "ListRouteMapAssociations" {
				t.Fatalf("unexpected action %q", action)
				return http.StatusBadRequest, nil
			}
			return http.StatusOK, map[string]interface{}{}
		})
		refresh := expressconnectrouter.NewService(client).RouteMapAssociationStateRefreshFunc(context.Background(), "ecr-1:rma-gone", "Status", []string{})
		object, status, err := refresh()
		if err != nil {
			t.Fatalf("the delete wait must converge a missing container to gone, got %v", err)
		}
		if object != nil || status != "" {
			t.Fatalf("the delete wait must report gone, got object %v status %q", object, status)
		}
	})

	t.Run("malformedContainerStillFailsRead", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			if action != "ListRouteMapAssociations" {
				t.Fatalf("unexpected action %q", action)
				return http.StatusBadRequest, nil
			}
			return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": "not-an-array"}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := routeMapAssociationBodyCodeRaw(objectType, true)
		resp := &frameworkresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)}}
		r.Read(context.Background(), frameworkresource.ReadRequest{
			State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("a malformed container must fail the read instead of removing state")
		}
		if resp.State.Raw.IsNull() {
			t.Fatal("a failed read must not remove the resource from state")
		}
		if got := len(recorder.formsByAction("ListRouteMapAssociations")); got != 1 {
			t.Fatalf("Read List calls = %d, want 1", got)
		}
	})
}

// TestUnitRouteMapAssociationNotFoundClassification
// verifies the absence classification of ListRouteMapAssociations responses: a
// confirmed empty array is NotFound, and so is an absence response whose
// RouteMapAssociationList container is omitted or null (F-03: the absence code
// must survive without the container instead of degrading to a generic parse
// error that blocks the refresh/destroy). A present but malformed container or
// malformed elements stay errors, so contract drift cannot be read as
// "no associations".
func TestUnitRouteMapAssociationNotFoundClassification(t *testing.T) {
	t.Run("malformedContainerIsError", func(t *testing.T) {
		apiClient, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": "not-an-array"}
		})
		_, err := expressconnectrouter.NewService(apiClient).DescribeRouteMapAssociation("ecr-1:rma-live")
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
		_, err := expressconnectrouter.NewService(apiClient).DescribeRouteMapAssociation("ecr-1:rma-gone")
		if err == nil || !errs.NotFoundError(err) {
			t.Fatalf("a confirmed empty array with ResourceNotFound must be NotFound, got %v", err)
		}
	})

	t.Run("terminalCodeWithNotFoundMessageIsError", func(t *testing.T) {
		apiClient, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{
				"Code": "AccessDenied", "Message": "ResourceNotFound.AssociationId", "RequestId": "describe-collision-request",
				"RouteMapAssociationList": []interface{}{},
			}
		})
		_, err := expressconnectrouter.NewService(apiClient).DescribeRouteMapAssociation("ecr-1:rma-denied")
		if err == nil {
			t.Fatal("a terminal Code must not become NotFound through message text")
		}
		if errs.IsProviderNotFound(err) {
			t.Fatalf("a terminal Code with NotFound message text must remain an error: %v", err)
		}
		if !strings.Contains(err.Error(), "AccessDenied") || !strings.Contains(err.Error(), "describe-collision-request") {
			t.Fatalf("terminal error lost Code or RequestId: %v", err)
		}
	})

	t.Run("notFoundCodeWithMissingContainerIsNotFound", func(t *testing.T) {
		apiClient, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{
				"Code": "ResourceNotFound.AssociationId",
			}
		})
		_, err := expressconnectrouter.NewService(apiClient).DescribeRouteMapAssociation("ecr-1:rma-gone")
		if err == nil {
			t.Fatal("a NotFound code without the container must converge to NotFound")
		}
		if !errs.NotFoundError(err) {
			t.Fatalf("a NotFound code without the container must converge to NotFound, got %v", err)
		}
	})

	t.Run("notFoundCodeWithNullContainerIsNotFound", func(t *testing.T) {
		apiClient, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{
				"Code":                    "ResourceNotFound.AssociationId",
				"RouteMapAssociationList": nil,
			}
		})
		_, err := expressconnectrouter.NewService(apiClient).DescribeRouteMapAssociation("ecr-1:rma-gone")
		if err == nil {
			t.Fatal("a NotFound code with a null container must converge to NotFound")
		}
		if !errs.NotFoundError(err) {
			t.Fatalf("a NotFound code with a null container must converge to NotFound, got %v", err)
		}
	})

	t.Run("successWithoutContainerIsNotFound", func(t *testing.T) {
		apiClient, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{}
		})
		_, err := expressconnectrouter.NewService(apiClient).DescribeRouteMapAssociation("ecr-1:rma-gone")
		if err == nil {
			t.Fatal("a 2xx response without the container must converge to NotFound")
		}
		if !errs.NotFoundError(err) {
			t.Fatalf("a 2xx response without the container must converge to NotFound, got %v", err)
		}
	})

	t.Run("notFoundCodeWithScalarContainerIsError", func(t *testing.T) {
		apiClient, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{
				"Code":                    "ResourceNotFound.AssociationId",
				"RouteMapAssociationList": "not-an-array",
			}
		})
		_, err := expressconnectrouter.NewService(apiClient).DescribeRouteMapAssociation("ecr-1:rma-gone")
		if err == nil {
			t.Fatal("a NotFound code with a scalar container must be an error, not NotFound")
		}
		if errs.IsProviderNotFound(err) {
			t.Fatalf("a NotFound code with a scalar container must not be NotFound: %v", err)
		}
	})

	t.Run("notFoundCodeWithMalformedNextTokenIsError", func(t *testing.T) {
		apiClient, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{
				"Code": "ResourceNotFound.AssociationId", "RouteMapAssociationList": []interface{}{}, "NextToken": 123,
			}
		})
		_, err := expressconnectrouter.NewService(apiClient).DescribeRouteMapAssociation("ecr-1:rma-gone")
		if err == nil {
			t.Fatal("a NotFound code with a malformed NextToken must be an error, not NotFound")
		}
		if errs.IsProviderNotFound(err) {
			t.Fatalf("a NotFound code with a malformed NextToken must not be NotFound: %v", err)
		}
	})

	t.Run("notFoundCodeWithMalformedElementsIsError", func(t *testing.T) {
		cases := map[string][]interface{}{
			"scalarElement": {"not-a-map"},
			"nonStringAssociationId": {
				map[string]interface{}{"EcrId": "ecr-1", "AssociationId": 12345},
			},
			"emptyAssociationId": {
				map[string]interface{}{"EcrId": "ecr-1", "AssociationId": ""},
			},
			"nonStringEcrId": {
				map[string]interface{}{"EcrId": 999, "AssociationId": "rma-gone"},
			},
			"emptyEcrId": {
				map[string]interface{}{"EcrId": "", "AssociationId": "rma-gone"},
			},
		}
		for name, list := range cases {
			t.Run(name, func(t *testing.T) {
				apiClient, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
					return http.StatusOK, map[string]interface{}{
						"Code":                    "ResourceNotFound.AssociationId",
						"RouteMapAssociationList": list,
					}
				})
				_, err := expressconnectrouter.NewService(apiClient).DescribeRouteMapAssociation("ecr-1:rma-gone")
				if err == nil {
					t.Fatal("a NotFound code with malformed list elements must be an error")
				}
				if errs.IsProviderNotFound(err) {
					t.Fatalf("a NotFound code with malformed list elements must not be NotFound: %v", err)
				}
			})
		}
	})

	t.Run("deleteNotFoundIsIdempotent", func(t *testing.T) {
		apiClient, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"Code": "ResourceNotFound.AssociationId"}
		})
		// The handler above always returns ResourceNotFound; a typed error path
		// exercised by the service maps it to nil. A 200 with ResourceNotFound
		// Code in body is classified by errs.IsExpectedErrors after the RPC.
		if err := expressconnectrouter.NewService(apiClient).DeleteRouteMapAssociation("ecr-1:rma-gone"); err != nil {
			t.Fatalf("a ResourceNotFound delete must be idempotent, got %v", err)
		}
	})

	t.Run("deleteParentEcrMissingIsIdempotent", func(t *testing.T) {
		apiClient, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"Code": "ResourceNotFound.EcrId"}
		})
		// A missing parent ECR takes the association with it, so the delete
		// call must be classified as already-gone instead of failing the
		// destroy.
		if err := expressconnectrouter.NewService(apiClient).DeleteRouteMapAssociation("ecr-gone:rma-live"); err != nil {
			t.Fatalf("a parent-ECR ResourceNotFound delete must be idempotent, got %v", err)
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

// TestUnitRouteMapAssociationNonStringIdentityRejected verifies that a
// non-string AssociationId in the Create response, a non-string identity in
// the Describe response, and a non-string RouteMapId in the fixture Create
// response are all rejected instead of being silently stringified.
func TestUnitRouteMapAssociationNonStringIdentityRejected(t *testing.T) {
	t.Run("createNonStringAssociationId", func(t *testing.T) {
		client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"AssociationId": 12345}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType, ok := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		if !ok {
			t.Fatalf("unexpected resource schema type %T", resourceSchema.Type().TerraformType(context.Background()))
		}
		raw := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
		for name, attrType := range objectType.AttributeTypes {
			raw[name] = tftypes.NewValue(attrType, nil)
		}
		raw["ecr_id"] = tftypes.NewValue(tftypes.String, "ecr-1")
		raw["route_map_id"] = tftypes.NewValue(tftypes.String, "rm-1")
		resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
		r.Create(context.Background(), frameworkresource.CreateRequest{
			Plan: tfsdk.Plan{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("a non-string AssociationId must fail Create")
		}
	})

	t.Run("describeNonStringAssociationId", func(t *testing.T) {
		apiClient, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{
				"RouteMapAssociationList": []interface{}{
					map[string]interface{}{"EcrId": "ecr-1", "AssociationId": 12345, "RouteMapId": "rm-1", "Status": "ACTIVE"},
				},
			}
		})
		_, err := expressconnectrouter.NewService(apiClient).DescribeRouteMapAssociation("ecr-1:rma-1")
		if err == nil {
			t.Fatal("a non-string AssociationId in Describe must be an error")
		}
		if errs.NotFoundError(err) {
			t.Fatalf("a non-string AssociationId must not be NotFound: %v", err)
		}
	})

	t.Run("describeNonStringEcrId", func(t *testing.T) {
		apiClient, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{
				"RouteMapAssociationList": []interface{}{
					map[string]interface{}{"EcrId": 999, "AssociationId": "rma-1", "RouteMapId": "rm-1", "Status": "ACTIVE"},
				},
			}
		})
		_, err := expressconnectrouter.NewService(apiClient).DescribeRouteMapAssociation("ecr-1:rma-1")
		if err == nil {
			t.Fatal("a non-string EcrId in Describe must be an error")
		}
		if errs.NotFoundError(err) {
			t.Fatalf("a non-string EcrId must not be NotFound: %v", err)
		}
	})

	t.Run("fixtureNonStringRouteMapId", func(t *testing.T) {
		client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"RouteMapId": 12345}
		})
		_, err := createTestRouteMap(client)
		if err == nil {
			t.Fatal("a non-string RouteMapId must fail the fixture create")
		}
	})

	t.Run("fixtureListRouteMapIdValidation", func(t *testing.T) {
		for name, item := range map[string]map[string]interface{}{
			"missing":   {"Status": "Active"},
			"empty":     {"RouteMapId": "", "Status": "Active"},
			"nonString": {"RouteMapId": 12345, "Status": "Active"},
		} {
			t.Run(name, func(t *testing.T) {
				_, _, err := routeMapTestStatus(map[string]interface{}{"RouteMaps": []interface{}{item}}, "12345")
				if err == nil {
					t.Fatal("a missing, empty or non-string RouteMapId must be an error")
				}
			})
		}
		status, found, err := routeMapTestStatus(map[string]interface{}{"RouteMaps": []interface{}{
			map[string]interface{}{"RouteMapId": "12345", "Status": "Active"},
		}}, "12345")
		if err != nil || !found || status != "Active" {
			t.Fatalf("a valid string RouteMapId must be returned: status=%q found=%v err=%v", status, found, err)
		}
		_, found, err = routeMapTestStatus(map[string]interface{}{"RouteMaps": []interface{}{}}, "12345")
		if err != nil || found {
			t.Fatalf("a legal empty RouteMaps array must be not found without error: found=%v err=%v", found, err)
		}
	})
}

// TestUnitRouteMapAssociationFixtureCreateReusesClientToken
// covers the request-level retry contract of the route map fixture: when the
// first create reaches the service but its response is lost behind a retryable
// error, the retry must resend the same ClientToken and request body so Cbn
// deduplicates the call instead of leaving a second route map behind.
// TestUnitRouteMapAssociationReconcileByRouteMap verifies the service-side
// reconciliation used when a create's outcome is unknown: the association is
// located by the create request's EcrId and RouteMapId.
func TestUnitRouteMapAssociationReconcileByRouteMap(t *testing.T) {
	t.Run("foundReturnsCompositeId", func(t *testing.T) {
		apiClient, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			if action != "ListRouteMapAssociations" {
				t.Fatalf("unexpected action %q", action)
				return http.StatusBadRequest, nil
			}
			return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{
				routeMapAssociationItem("ecr-other", "rma-other", "rm-1", "ACTIVE", nil),
				routeMapAssociationItem("ecr-1", "rma-live", "rm-1", "ACTIVE", nil),
			}}
		})
		id, found, err := expressconnectrouter.NewService(apiClient).ReconcileRouteMapAssociationByRouteMap(context.Background(), "ecr-1", "rm-1")
		if err != nil || !found || id != "ecr-1:rma-live" {
			t.Fatalf("reconcile = (%q, %v, %v), want (\"ecr-1:rma-live\", true, nil)", id, found, err)
		}
		if got := len(recorder.formsByAction("ListRouteMapAssociations")); got != 1 {
			t.Fatalf("reconcile List calls = %d, want 1", got)
		}
	})

	t.Run("absentReturnsNotFound", func(t *testing.T) {
		apiClient, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{}}
		})
		id, found, err := expressconnectrouter.NewService(apiClient).ReconcileRouteMapAssociationByRouteMap(context.Background(), "ecr-1", "rm-1")
		if err != nil || found || id != "" {
			t.Fatalf("reconcile = (%q, %v, %v), want (\"\", false, nil)", id, found, err)
		}
	})

	t.Run("ambiguousMatchIsNotReturned", func(t *testing.T) {
		apiClient, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{
				routeMapAssociationItem("ecr-1", "rma-live", "rm-1", "ACTIVE", nil),
				routeMapAssociationItem("ecr-1", "rma-other", "rm-1", "ACTIVE", nil),
			}}
		})
		// Two associations match the create request's EcrId and RouteMapId, so
		// saving either one would risk binding someone else's resource.
		id, found, err := expressconnectrouter.NewService(apiClient).ReconcileRouteMapAssociationByRouteMap(context.Background(), "ecr-1", "rm-1")
		if err != nil || found || id != "" {
			t.Fatalf("reconcile = (%q, %v, %v), want (\"\", false, nil)", id, found, err)
		}
	})
}

// TestUnitRouteMapAssociationCreateKeepsIdentityOnUnknownOutcome verifies the
// Q06 identity rule: when the remote write may already be in effect but the
// create outcome is unknown (duplicate response or an unreadable 2xx body),
// the reconciled id is saved so the association is not orphaned.
func TestUnitRouteMapAssociationCreateKeepsIdentityOnUnknownOutcome(t *testing.T) {
	reconciledList := func() (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{
			routeMapAssociationItem("ecr-1", "rma-live", "rm-1", "ACTIVE", nil),
		}}
	}

	for name, createResponse := range map[string](func() (int, interface{})){
		"alreadyExistSavesReconciledId": func() (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"Code": "ResourceAlreadyExist.AssociationId"}
		},
		"nonStringAssociationIdSavesReconciledId": func() (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"AssociationId": 12345}
		},
	} {
		t.Run(name, func(t *testing.T) {
			client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
				switch action {
				case "CreateRouteMapAssociation":
					return createResponse()
				case "ListRouteMapAssociations":
					return reconciledList()
				default:
					t.Fatalf("unexpected action %q", action)
					return http.StatusBadRequest, nil
				}
			})
			r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
			objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
			raw := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
			for attributeName, attrType := range objectType.AttributeTypes {
				raw[attributeName] = tftypes.NewValue(attrType, nil)
			}
			raw["ecr_id"] = tftypes.NewValue(tftypes.String, "ecr-1")
			raw["route_map_id"] = tftypes.NewValue(tftypes.String, "rm-1")
			resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
			r.Create(context.Background(), frameworkresource.CreateRequest{
				Plan: tfsdk.Plan{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
			}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("an unknown create outcome must still report the create error")
			}
			var model routeMapAssociationWireStateModel
			if diags := resp.State.Get(context.Background(), &model); diags.HasError() {
				t.Fatalf("decoding create state: %+v", diags)
			}
			if got := model.Id.ValueString(); got != "ecr-1:rma-live" {
				t.Fatalf("reconciled id = %q, want ecr-1:rma-live", got)
			}
			if got := len(recorder.formsByAction("ListRouteMapAssociations")); got != 1 {
				t.Fatalf("reconcile List calls = %d, want 1", got)
			}
		})
	}

	t.Run("noMatchLeavesIdUnset", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			switch action {
			case "CreateRouteMapAssociation":
				return http.StatusOK, map[string]interface{}{"Code": "ResourceAlreadyExist.AssociationId"}
			case "ListRouteMapAssociations":
				return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{}}
			default:
				t.Fatalf("unexpected action %q", action)
				return http.StatusBadRequest, nil
			}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
		for attributeName, attrType := range objectType.AttributeTypes {
			raw[attributeName] = tftypes.NewValue(attrType, nil)
		}
		raw["ecr_id"] = tftypes.NewValue(tftypes.String, "ecr-1")
		raw["route_map_id"] = tftypes.NewValue(tftypes.String, "rm-1")
		resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
		r.Create(context.Background(), frameworkresource.CreateRequest{
			Plan: tfsdk.Plan{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("a failed create must report the create error")
		}
		// The state stays a null object when no id was saved: decoding it with
		// Get would itself error, so a null Raw is the unset assertion.
		if !resp.State.Raw.IsNull() {
			var model routeMapAssociationWireStateModel
			if diags := resp.State.Get(context.Background(), &model); diags.HasError() {
				t.Fatalf("decoding create state: %+v", diags)
			}
			if !model.Id.IsNull() {
				t.Fatalf("id = %v, want unset when reconciliation finds nothing", model.Id)
			}
		}
		// The reported error must tell the user the create outcome is unknown
		// and how to recover a possibly orphaned association.
		mentionsImport := false
		for _, d := range resp.Diagnostics {
			if strings.Contains(d.Detail(), "terraform import") {
				mentionsImport = true
			}
		}
		if !mentionsImport {
			t.Fatalf("diagnostics must mention the terraform import recovery: %+v", resp.Diagnostics)
		}
		if got := len(recorder.formsByAction("ListRouteMapAssociations")); got != 1 {
			t.Fatalf("reconcile List calls = %d, want 1", got)
		}
	})
}

func TestUnitRouteMapAssociationFixtureCreateReusesClientToken(t *testing.T) {
	var creates int32
	client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "CreateRouteMap":
			if atomic.AddInt32(&creates, 1) == 1 {
				return http.StatusBadRequest, map[string]interface{}{
					"Code":      "Operation.Blocking",
					"Message":   "the previous route map operation is still running",
					"RequestId": "unit-request-1",
				}
			}
			return http.StatusOK, map[string]interface{}{"RouteMapId": "rm-unit-1"}
		case "ListRouteMaps":
			return http.StatusOK, map[string]interface{}{
				"RouteMaps": []interface{}{
					map[string]interface{}{"RouteMapId": "rm-unit-1", "Status": "Active"},
				},
			}
		}
		t.Errorf("unexpected action %q", action)
		return http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction"}
	})

	routeMapId, err := createTestRouteMap(client)
	if err != nil {
		t.Fatalf("createTestRouteMap: %s", err)
	}
	if routeMapId != "rm-unit-1" {
		t.Fatalf("createTestRouteMap id = %q, want rm-unit-1", routeMapId)
	}

	forms := recorder.formsByAction("CreateRouteMap")
	if len(forms) != 2 {
		t.Fatalf("expected one retry of the create, got %d calls: %v", len(forms), recorder.actions)
	}
	firstToken, secondToken := forms[0].Get("ClientToken"), forms[1].Get("ClientToken")
	if firstToken == "" {
		t.Fatal("the first create carried no ClientToken")
	}
	if firstToken != secondToken {
		t.Fatalf("the retry changed the ClientToken: %q then %q", firstToken, secondToken)
	}
	if forms[0].Get("Priority") != forms[1].Get("Priority") || forms[0].Get("Name") != forms[1].Get("Name") {
		t.Fatalf("the retry changed the create body: %v then %v", forms[0], forms[1])
	}
}

// TestUnitRouteMapAssociationForceDeletingRetry covers the
// ForceDeleting classification on the resource read path: the first exact
// transient error is retried and the second call succeeds, while a
// non-transient error fails without a retry.
func TestUnitRouteMapAssociationForceDeletingRetry(t *testing.T) {
	t.Run("transientRetriedThenSucceeds", func(t *testing.T) {
		var calls int32
		apiClient, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			if action != "ListRouteMapAssociations" {
				t.Errorf("unexpected action %q", action)
				return http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction"}
			}
			if atomic.AddInt32(&calls, 1) == 1 {
				return http.StatusBadRequest, map[string]interface{}{
					"Code":      "OperationDenied.ForceDeleting",
					"Message":   "the router is being force deleted",
					"RequestId": "unit-force-deleting-1",
				}
			}
			return http.StatusOK, map[string]interface{}{
				"RouteMapAssociationList": []interface{}{
					routeMapAssociationItem("ecr-1", "rma-1", "rm-1", "ACTIVE", nil),
				},
			}
		})

		object, err := expressconnectrouter.NewService(apiClient).DescribeRouteMapAssociation("ecr-1:rma-1")
		if err != nil {
			t.Fatalf("Describe after a ForceDeleting retry returned an error: %v", err)
		}
		if got := fmt.Sprint(object["AssociationId"]); got != "rma-1" {
			t.Fatalf("resolved AssociationId = %q, want rma-1", got)
		}
		if got := len(recorder.formsByAction("ListRouteMapAssociations")); got != 2 {
			t.Fatalf("expected the transient error to be retried once (2 calls), got %d: %v", got, recorder.actions)
		}
	})

	t.Run("nonTransientNotRetried", func(t *testing.T) {
		apiClient, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			if action != "ListRouteMapAssociations" {
				t.Errorf("unexpected action %q", action)
			}
			return http.StatusBadRequest, map[string]interface{}{
				"Code":      "InvalidParameter",
				"Message":   "the request is invalid",
				"RequestId": "unit-invalid-parameter-1",
			}
		})

		if _, err := expressconnectrouter.NewService(apiClient).DescribeRouteMapAssociation("ecr-1:rma-1"); err == nil {
			t.Fatal("a non-transient error must fail the read")
		}
		if got := len(recorder.formsByAction("ListRouteMapAssociations")); got != 1 {
			t.Fatalf("a non-transient error must not be retried, got %d calls: %v", got, recorder.actions)
		}
	})
}

// TestUnitRouteMapAssociationCleanupShapeChecks covers the
// fixtures' response-shape guards: a non-string pagination token and a missing
// or malformed ListRouteMaps container must be errors rather than a truncated
// page or a successful delete.
func TestUnitRouteMapAssociationCleanupShapeChecks(t *testing.T) {
	if _, err := routeMapNextToken(map[string]interface{}{"NextToken": 5}); err == nil {
		t.Fatal("a non-string NextToken must be an error")
	}
	if token, err := routeMapNextToken(map[string]interface{}{"NextToken": "next-1"}); err != nil || token != "next-1" {
		t.Fatalf("string NextToken = %q, %v; want next-1, nil", token, err)
	}

	for name, response := range map[string]map[string]interface{}{
		"missingContainer": {},
		"scalarContainer":  {"RouteMaps": "not-an-array"},
		"scalarElement":    {"RouteMaps": []interface{}{"not-a-map"}},
	} {
		if _, _, err := routeMapTestStatus(response, "rm-1"); err == nil {
			t.Fatalf("%s must be an error, not an absent route map", name)
		}
	}

	if _, found, err := routeMapTestStatus(map[string]interface{}{"RouteMaps": []interface{}{}}, "rm-1"); err != nil || found {
		t.Fatalf("a valid empty array must report absence without an error, got found=%v err=%v", found, err)
	}
	status, found, err := routeMapTestStatus(map[string]interface{}{
		"RouteMaps": []interface{}{map[string]interface{}{"RouteMapId": "rm-1", "Status": "Active"}},
	}, "rm-1")
	if err != nil || !found || status != "Active" {
		t.Fatalf("valid item = status %q found %v err %v; want Active, true, nil", status, found, err)
	}

	for name, response := range map[string]map[string]interface{}{
		"missingEcrContainer": {},
		"nullEcrContainer":    {"EcrList": nil},
	} {
		t.Run(name, func(t *testing.T) {
			client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
				return http.StatusOK, response
			})
			if _, err := testEcrIdsForSweep(client); err == nil {
				t.Fatal("a missing EcrList container must be an error")
			}
		})
	}
	for name, response := range map[string]map[string]interface{}{
		"missingAssociationContainer": {},
		"nullAssociationContainer":    {"RouteMapAssociationList": nil},
		"missingAssociationId":        {"RouteMapAssociationList": []interface{}{map[string]interface{}{"EcrId": "ecr-1"}}},
	} {
		t.Run(name, func(t *testing.T) {
			client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
				return http.StatusOK, response
			})
			if _, err := listRouteMapAssociationIds(client, "ecr-1"); err == nil {
				t.Fatal("a malformed association collection or identity must be an error")
			}
		})
	}
	for name, response := range map[string]map[string]interface{}{
		"missingRouteMapContainer": {},
		"nullRouteMapContainer":    {"RouteMaps": nil},
	} {
		t.Run(name, func(t *testing.T) {
			client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
				return http.StatusOK, response
			})
			if err := sweepOrphanTestRouteMaps(client); err == nil {
				t.Fatal("a missing RouteMaps container must not be treated as successful cleanup")
			}
		})
	}

	t.Run("validEmptyContainers", func(t *testing.T) {
		client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			switch action {
			case "DescribeExpressConnectRouter":
				return http.StatusOK, map[string]interface{}{"EcrList": []interface{}{}}
			case "ListRouteMapAssociations":
				return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{}}
			case "ListRouteMaps":
				return http.StatusOK, map[string]interface{}{"RouteMaps": []interface{}{}}
			default:
				return http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedTestCall"}
			}
		})
		ecrIds, err := testEcrIdsForSweep(client)
		if err != nil || len(ecrIds) != 0 {
			t.Fatalf("empty EcrList = %v, %v; want empty, nil", ecrIds, err)
		}
		associationIds, err := listRouteMapAssociationIds(client, "ecr-1")
		if err != nil || len(associationIds) != 0 {
			t.Fatalf("empty association list = %v, %v; want empty, nil", associationIds, err)
		}
		if err := sweepOrphanTestRouteMaps(client); err != nil {
			t.Fatalf("empty RouteMaps must be valid cleanup evidence: %v", err)
		}
	})
}

func TestUnitRouteMapAssociationCheckDestroyVerifiesEcr(t *testing.T) {
	state := &terraform.State{Modules: []*terraform.ModuleState{{
		Path: []string{"root"},
		Resources: map[string]*terraform.ResourceState{
			"alicloud_express_connect_router_express_connect_router.default": {
				Type:    "alicloud_express_connect_router_express_connect_router",
				Primary: &terraform.InstanceState{ID: "ecr-1"},
			},
		},
	}}}

	t.Run("absent", func(t *testing.T) {
		var ids []string
		err := checkRouteMapRouterDestroyed(state, func(id string) error {
			ids = append(ids, id)
			return errs.WrapErrorf(errs.NotFoundErr("ExpressConnectRouter", id), errs.NotFoundMsg, map[string]interface{}{"EcrList": []interface{}{}})
		})
		if err != nil {
			t.Fatalf("authoritative ECR absence must pass: %v", err)
		}
		if len(ids) != 1 || ids[0] != "ecr-1" {
			t.Fatalf("described ECR IDs = %v; want [ecr-1]", ids)
		}
	})
	t.Run("stillExists", func(t *testing.T) {
		if err := checkRouteMapRouterDestroyed(state, func(id string) error { return nil }); err == nil {
			t.Fatal("an ECR that still exists must fail CheckDestroy")
		}
	})
	t.Run("readError", func(t *testing.T) {
		if err := checkRouteMapRouterDestroyed(state, func(id string) error { return fmt.Errorf("access denied") }); err == nil {
			t.Fatal("a non-NotFound ECR read error must fail CheckDestroy")
		}
	})
}

const routeMapAssociationProtocolTypeName = "alicloud_express_connect_router_route_map_association"

var routeMapAssociationProtocolType = tftypes.Object{AttributeTypes: map[string]tftypes.Type{
	"id":             tftypes.String,
	"ecr_id":         tftypes.String,
	"association_id": tftypes.String,
	"route_map_id":   tftypes.String,
	"region_id_list": tftypes.Set{ElementType: tftypes.String},
	"status":         tftypes.String,
}}

type routeMapAssociationProtocolProvider struct {
	client *connectivity.AliyunClient
}

func (p *routeMapAssociationProtocolProvider) Metadata(ctx context.Context, req fwprovider.MetadataRequest, resp *fwprovider.MetadataResponse) {
	resp.TypeName = "alicloud"
}

func (p *routeMapAssociationProtocolProvider) Schema(ctx context.Context, req fwprovider.SchemaRequest, resp *fwprovider.SchemaResponse) {
	resp.Schema = providerschema.Schema{}
}

func (p *routeMapAssociationProtocolProvider) Configure(ctx context.Context, req fwprovider.ConfigureRequest, resp *fwprovider.ConfigureResponse) {
	resp.ResourceData = p.client
	resp.DataSourceData = p.client
}

func (p *routeMapAssociationProtocolProvider) Resources(ctx context.Context) []func() frameworkresource.Resource {
	return []func() frameworkresource.Resource{expressconnectrouter.NewRouteMapAssociationResource}
}

func (p *routeMapAssociationProtocolProvider) DataSources(ctx context.Context) []func() fwdatasource.DataSource {
	return nil
}

func routeMapAssociationProtocolRequireNoError(t *testing.T, operation string, diags []*tfprotov5.Diagnostic) {
	t.Helper()
	for _, diagnostic := range diags {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("%s: %s: %s", operation, diagnostic.Summary, diagnostic.Detail)
		}
	}
}

func newRouteMapAssociationProtocolServer(t *testing.T, client *connectivity.AliyunClient) tfprotov5.ProviderServer {
	t.Helper()
	server := providerserver.NewProtocol5(&routeMapAssociationProtocolProvider{client: client})()
	providerType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}
	config, err := tfprotov5.NewDynamicValue(providerType, tftypes.NewValue(providerType, map[string]tftypes.Value{}))
	if err != nil {
		t.Fatalf("encoding the provider config: %s", err)
	}
	resp, err := server.ConfigureProvider(context.Background(), &tfprotov5.ConfigureProviderRequest{Config: &config})
	if err != nil {
		t.Fatalf("ConfigureProvider: %s", err)
	}
	routeMapAssociationProtocolRequireNoError(t, "ConfigureProvider", resp.Diagnostics)
	return server
}

func routeMapAssociationProtocolObject(attrs map[string]tftypes.Value) tftypes.Value {
	full := make(map[string]tftypes.Value, len(routeMapAssociationProtocolType.AttributeTypes))
	for name, attrType := range routeMapAssociationProtocolType.AttributeTypes {
		if value, ok := attrs[name]; ok {
			full[name] = value
			continue
		}
		full[name] = tftypes.NewValue(attrType, nil)
	}
	return tftypes.NewValue(routeMapAssociationProtocolType, full)
}

func routeMapAssociationProtocolDynamic(t *testing.T, value tftypes.Value) *tfprotov5.DynamicValue {
	t.Helper()
	dynamic, err := tfprotov5.NewDynamicValue(routeMapAssociationProtocolType, value)
	if err != nil {
		t.Fatalf("encoding the resource value: %s", err)
	}
	return &dynamic
}

func routeMapAssociationProtocolAttrs(t *testing.T, value *tfprotov5.DynamicValue) map[string]tftypes.Value {
	t.Helper()
	if value == nil {
		t.Fatal("the protocol response carried no resource value")
	}
	decoded, err := value.Unmarshal(routeMapAssociationProtocolType)
	if err != nil {
		t.Fatalf("decoding the resource value: %s", err)
	}
	attrs := map[string]tftypes.Value{}
	if err := decoded.As(&attrs); err != nil {
		t.Fatalf("reading the resource attributes: %s", err)
	}
	return attrs
}

func TestUnitRouteMapAssociationProtocolUpdateFromTransientStatus(t *testing.T) {
	client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "UpdateRouteMapAssociation":
			return http.StatusOK, map[string]interface{}{}
		case "ListRouteMapAssociations":
			return http.StatusOK, map[string]interface{}{
				"RouteMapAssociationList": []interface{}{
					routeMapAssociationItem("ecr-protocol-1", "rma-protocol-1", "rm-protocol-1", "ACTIVE", []interface{}{"cn-hangzhou"}),
				},
			}
		default:
			return http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedTestCall"}
		}
	})
	server := newRouteMapAssociationProtocolServer(t, client)
	setType := tftypes.Set{ElementType: tftypes.String}
	identity := map[string]tftypes.Value{
		"id":             tftypes.NewValue(tftypes.String, "ecr-protocol-1:rma-protocol-1"),
		"ecr_id":         tftypes.NewValue(tftypes.String, "ecr-protocol-1"),
		"association_id": tftypes.NewValue(tftypes.String, "rma-protocol-1"),
		"route_map_id":   tftypes.NewValue(tftypes.String, "rm-protocol-1"),
	}
	priorAttrs := make(map[string]tftypes.Value, len(identity)+2)
	for name, value := range identity {
		priorAttrs[name] = value
	}
	priorAttrs["region_id_list"] = tftypes.NewValue(setType, []tftypes.Value{
		tftypes.NewValue(tftypes.String, "cn-hangzhou"),
		tftypes.NewValue(tftypes.String, "cn-shanghai"),
	})
	priorAttrs["status"] = tftypes.NewValue(tftypes.String, "UPDATING")
	prior := routeMapAssociationProtocolDynamic(t, routeMapAssociationProtocolObject(priorAttrs))

	configAttrs := make(map[string]tftypes.Value, len(identity)+1)
	for name, value := range identity {
		if name == "ecr_id" || name == "route_map_id" {
			configAttrs[name] = value
		}
	}
	configAttrs["region_id_list"] = tftypes.NewValue(setType, []tftypes.Value{
		tftypes.NewValue(tftypes.String, "cn-hangzhou"),
	})
	config := routeMapAssociationProtocolDynamic(t, routeMapAssociationProtocolObject(configAttrs))
	proposedAttrs := make(map[string]tftypes.Value, len(configAttrs)+3)
	for name, value := range configAttrs {
		proposedAttrs[name] = value
	}
	proposedAttrs["id"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	proposedAttrs["association_id"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	proposedAttrs["status"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	proposed := routeMapAssociationProtocolDynamic(t, routeMapAssociationProtocolObject(proposedAttrs))

	plan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         routeMapAssociationProtocolTypeName,
		PriorState:       prior,
		ProposedNewState: proposed,
		Config:           config,
	})
	if err != nil {
		t.Fatalf("PlanResourceChange: %s", err)
	}
	routeMapAssociationProtocolRequireNoError(t, "PlanResourceChange", plan.Diagnostics)
	plannedStatus := routeMapAssociationProtocolAttrs(t, plan.PlannedState)["status"]
	if plannedStatus.IsKnown() {
		t.Fatalf("mutable status was planned as the stale prior value %s; want unknown", plannedStatus)
	}

	applied, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:       routeMapAssociationProtocolTypeName,
		PriorState:     prior,
		PlannedState:   plan.PlannedState,
		Config:         config,
		PlannedPrivate: plan.PlannedPrivate,
	})
	if err != nil {
		t.Fatalf("ApplyResourceChange: %s", err)
	}
	routeMapAssociationProtocolRequireNoError(t, "ApplyResourceChange", applied.Diagnostics)
	var status string
	if err := routeMapAssociationProtocolAttrs(t, applied.NewState)["status"].As(&status); err != nil {
		t.Fatalf("reading the applied status: %s", err)
	}
	if status != "ACTIVE" {
		t.Fatalf("applied status = %q, want ACTIVE", status)
	}
	updates := recorder.formsByAction("UpdateRouteMapAssociation")
	if len(updates) != 1 {
		t.Fatalf("expected 1 UpdateRouteMapAssociation call, got %d", len(updates))
	}
	assertRouteMapAssociationRegionForm(t, updates[0], []string{"cn-hangzhou"})
}

type routeMapAssociationWireStateModel struct {
	Id            types.String `tfsdk:"id"`
	EcrId         types.String `tfsdk:"ecr_id"`
	AssociationId types.String `tfsdk:"association_id"`
	RouteMapId    types.String `tfsdk:"route_map_id"`
	RegionIdList  types.Set    `tfsdk:"region_id_list"`
	Status        types.String `tfsdk:"status"`
}

func assertRouteMapAssociationRegionForm(t *testing.T, form url.Values, want []string) {
	t.Helper()
	if values, ok := form["RegionIdList"]; ok {
		t.Fatalf("RegionIdList must use indexed POP array keys, got bare key values %v", values)
	}
	var keys []string
	for key := range form {
		if strings.HasPrefix(key, "RegionIdList.") {
			keys = append(keys, key)
		}
	}
	if len(keys) != len(want) {
		t.Fatalf("RegionIdList indexed key count = %d, want %d; form=%v", len(keys), len(want), form)
	}
	for i, expected := range want {
		key := fmt.Sprintf("RegionIdList.%d", i+1)
		values, ok := form[key]
		if !ok || len(values) != 1 || values[0] != expected {
			t.Fatalf("%s = %v, want [%s]; form=%v", key, values, expected, form)
		}
	}
}

func assertRouteMapAssociationWireRegions(t *testing.T, state tfsdk.State, want []string, wantNull bool) {
	t.Helper()
	var model routeMapAssociationWireStateModel
	if diags := state.Get(context.Background(), &model); diags.HasError() {
		t.Fatalf("decoding response state: %+v", diags)
	}
	if wantNull {
		if !model.RegionIdList.IsNull() {
			t.Fatalf("response RegionIdList = %v, want null", model.RegionIdList)
		}
		return
	}
	if model.RegionIdList.IsNull() || model.RegionIdList.IsUnknown() {
		t.Fatalf("response RegionIdList = %v, want %v", model.RegionIdList, want)
	}
	actual := routeMapAssociationsSetStrings(t, model.RegionIdList)
	if len(actual) != len(want) {
		t.Fatalf("response RegionIdList = %v, want %v", actual, want)
	}
	for i := range want {
		if actual[i] != want[i] {
			t.Fatalf("response RegionIdList = %v, want %v", actual, want)
		}
	}
}

// TestUnitRouteMapAssociationCreateWireEvidence verifies the actual HTTP
// request body sent by Create for the three RegionIdList variants: omitted
// (null), non-empty, and explicitly empty. The recorder captures the form
// values that would be signed and sent to the ExpressConnectRouter endpoint.
func TestUnitRouteMapAssociationCreateWireEvidence(t *testing.T) {
	buildPlan := func(regionSet tftypes.Value) map[string]tftypes.Value {
		return map[string]tftypes.Value{
			"id":             tftypes.NewValue(tftypes.String, nil),
			"ecr_id":         tftypes.NewValue(tftypes.String, "ecr-wire-1"),
			"association_id": tftypes.NewValue(tftypes.String, nil),
			"route_map_id":   tftypes.NewValue(tftypes.String, "rm-wire-1"),
			"region_id_list": regionSet,
			"status":         tftypes.NewValue(tftypes.String, nil),
		}
	}

	t.Run("omittedRegionIdList", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			switch action {
			case "CreateRouteMapAssociation":
				return http.StatusOK, map[string]interface{}{"AssociationId": "rma-wire-omit"}
			case "ListRouteMapAssociations":
				return http.StatusOK, map[string]interface{}{
					"RouteMapAssociationList": []interface{}{
						routeMapAssociationItem("ecr-wire-1", "rma-wire-omit", "rm-wire-1", "ACTIVE", nil),
					},
				}
			default:
				return http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedTestCall"}
			}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := buildPlan(tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, nil))
		resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
		r.Create(context.Background(), frameworkresource.CreateRequest{
			Plan: tfsdk.Plan{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Create with omitted region_id_list failed: %+v", resp.Diagnostics)
		}
		creates := recorder.formsByAction("CreateRouteMapAssociation")
		if len(creates) != 1 {
			t.Fatalf("expected 1 CreateRouteMapAssociation call, got %d", len(creates))
		}
		assertRouteMapAssociationRegionForm(t, creates[0], nil)
		if creates[0].Get("EcrId") != "ecr-wire-1" || creates[0].Get("RouteMapId") != "rm-wire-1" {
			t.Fatalf("unexpected create body: EcrId=%q RouteMapId=%q", creates[0].Get("EcrId"), creates[0].Get("RouteMapId"))
		}
		assertRouteMapAssociationWireRegions(t, resp.State, nil, true)
	})

	t.Run("nonEmptyRegionIdList", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			switch action {
			case "CreateRouteMapAssociation":
				return http.StatusOK, map[string]interface{}{"AssociationId": "rma-wire-nonempty"}
			case "ListRouteMapAssociations":
				return http.StatusOK, map[string]interface{}{
					"RouteMapAssociationList": []interface{}{
						routeMapAssociationItem("ecr-wire-1", "rma-wire-nonempty", "rm-wire-1", "ACTIVE", []interface{}{"cn-hangzhou", "cn-shanghai"}),
					},
				}
			default:
				return http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedTestCall"}
			}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := buildPlan(tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, []tftypes.Value{
			tftypes.NewValue(tftypes.String, "cn-hangzhou"),
			tftypes.NewValue(tftypes.String, "cn-shanghai"),
		}))
		resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
		r.Create(context.Background(), frameworkresource.CreateRequest{
			Plan: tfsdk.Plan{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Create with non-empty region_id_list failed: %+v", resp.Diagnostics)
		}
		creates := recorder.formsByAction("CreateRouteMapAssociation")
		if len(creates) != 1 {
			t.Fatalf("expected 1 CreateRouteMapAssociation call, got %d", len(creates))
		}
		assertRouteMapAssociationRegionForm(t, creates[0], []string{"cn-hangzhou", "cn-shanghai"})
		assertRouteMapAssociationWireRegions(t, resp.State, []string{"cn-hangzhou", "cn-shanghai"}, false)
	})

	t.Run("explicitEmptyRegionIdList", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			switch action {
			case "CreateRouteMapAssociation":
				return http.StatusOK, map[string]interface{}{"AssociationId": "rma-wire-empty"}
			case "ListRouteMapAssociations":
				return http.StatusOK, map[string]interface{}{
					"RouteMapAssociationList": []interface{}{
						routeMapAssociationItem("ecr-wire-1", "rma-wire-empty", "rm-wire-1", "ACTIVE", nil),
					},
				}
			default:
				return http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedTestCall"}
			}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := buildPlan(tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, []tftypes.Value{}))
		resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
		r.Create(context.Background(), frameworkresource.CreateRequest{
			Plan: tfsdk.Plan{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Create with explicit empty region_id_list failed: %+v", resp.Diagnostics)
		}
		creates := recorder.formsByAction("CreateRouteMapAssociation")
		if len(creates) != 1 {
			t.Fatalf("expected 1 CreateRouteMapAssociation call, got %d", len(creates))
		}
		assertRouteMapAssociationRegionForm(t, creates[0], nil)
		assertRouteMapAssociationWireRegions(t, resp.State, []string{}, false)
	})
}

// TestUnitRouteMapAssociationUpdateWireEvidence verifies the actual HTTP
// request body sent by Update for the three RegionIdList variants.
func TestUnitRouteMapAssociationUpdateWireEvidence(t *testing.T) {
	buildUpdatePlan := func(regionSet tftypes.Value) map[string]tftypes.Value {
		return map[string]tftypes.Value{
			"id":             tftypes.NewValue(tftypes.String, "ecr-wire-1:rma-wire-1"),
			"ecr_id":         tftypes.NewValue(tftypes.String, "ecr-wire-1"),
			"association_id": tftypes.NewValue(tftypes.String, "rma-wire-1"),
			"route_map_id":   tftypes.NewValue(tftypes.String, "rm-wire-1"),
			"region_id_list": regionSet,
			"status":         tftypes.NewValue(tftypes.String, "ACTIVE"),
		}
	}

	t.Run("omittedRegionIdList", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			switch action {
			case "UpdateRouteMapAssociation":
				return http.StatusOK, map[string]interface{}{}
			case "ListRouteMapAssociations":
				return http.StatusOK, map[string]interface{}{
					"RouteMapAssociationList": []interface{}{
						routeMapAssociationItem("ecr-wire-1", "rma-wire-1", "rm-wire-1", "ACTIVE", []interface{}{"cn-hangzhou", "cn-shanghai"}),
					},
				}
			default:
				return http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedTestCall"}
			}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		setType := tftypes.Set{ElementType: tftypes.String}
		stateRaw := buildUpdatePlan(tftypes.NewValue(setType, []tftypes.Value{
			tftypes.NewValue(tftypes.String, "cn-hangzhou"),
			tftypes.NewValue(tftypes.String, "cn-shanghai"),
		}))
		planRaw := buildUpdatePlan(tftypes.NewValue(setType, tftypes.UnknownValue))
		configRaw := buildUpdatePlan(tftypes.NewValue(setType, nil))
		state := tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, stateRaw)}
		plan := tfsdk.Plan{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, planRaw)}
		config := tfsdk.Config{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, configRaw)}
		var stateValue, planValue, configValue types.Set
		if diags := state.GetAttribute(context.Background(), path.Root("region_id_list"), &stateValue); diags.HasError() {
			t.Fatalf("reading prior RegionIdList: %+v", diags)
		}
		if diags := plan.GetAttribute(context.Background(), path.Root("region_id_list"), &planValue); diags.HasError() {
			t.Fatalf("reading planned RegionIdList: %+v", diags)
		}
		if diags := config.GetAttribute(context.Background(), path.Root("region_id_list"), &configValue); diags.HasError() {
			t.Fatalf("reading configured RegionIdList: %+v", diags)
		}
		attribute, ok := resourceSchema.Attributes["region_id_list"].(frameworkschema.SetAttribute)
		if !ok || len(attribute.PlanModifiers) == 0 {
			t.Fatal("region_id_list must have the state-preserving plan modifier")
		}
		for _, modifier := range attribute.PlanModifiers {
			modified := &planmodifier.SetResponse{PlanValue: planValue}
			modifier.PlanModifySet(context.Background(), planmodifier.SetRequest{
				Path: path.Root("region_id_list"), Config: config, ConfigValue: configValue,
				Plan: plan, PlanValue: planValue, State: state, StateValue: stateValue,
			}, modified)
			if modified.Diagnostics.HasError() {
				t.Fatalf("applying RegionIdList plan modifier: %+v", modified.Diagnostics)
			}
			planValue = modified.PlanValue
		}
		if planValue.IsUnknown() || planValue.IsNull() {
			t.Fatalf("omitted configuration did not retain prior scope: %v", planValue)
		}
		modifiedRaw, err := planValue.ToTerraformValue(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		planRaw["region_id_list"] = modifiedRaw
		resp := &frameworkresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
		r.Update(context.Background(), frameworkresource.UpdateRequest{
			Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, planRaw)},
			State: state,
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Update with omitted region_id_list failed: %+v", resp.Diagnostics)
		}
		updates := recorder.formsByAction("UpdateRouteMapAssociation")
		if len(updates) != 1 {
			t.Fatalf("expected 1 UpdateRouteMapAssociation call, got %d", len(updates))
		}
		assertRouteMapAssociationRegionForm(t, updates[0], []string{"cn-hangzhou", "cn-shanghai"})
		if updates[0].Get("EcrId") != "ecr-wire-1" || updates[0].Get("AssociationId") != "rma-wire-1" {
			t.Fatalf("unexpected update body: EcrId=%q AssociationId=%q", updates[0].Get("EcrId"), updates[0].Get("AssociationId"))
		}
		assertRouteMapAssociationWireRegions(t, resp.State, []string{"cn-hangzhou", "cn-shanghai"}, false)
	})

	t.Run("nonEmptyRegionIdList", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			switch action {
			case "UpdateRouteMapAssociation":
				return http.StatusOK, map[string]interface{}{}
			case "ListRouteMapAssociations":
				return http.StatusOK, map[string]interface{}{
					"RouteMapAssociationList": []interface{}{
						routeMapAssociationItem("ecr-wire-1", "rma-wire-1", "rm-wire-1", "ACTIVE", []interface{}{"cn-hangzhou", "cn-shanghai"}),
					},
				}
			default:
				return http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedTestCall"}
			}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := buildUpdatePlan(tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, []tftypes.Value{
			tftypes.NewValue(tftypes.String, "cn-hangzhou"),
			tftypes.NewValue(tftypes.String, "cn-shanghai"),
		}))
		resp := &frameworkresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
		r.Update(context.Background(), frameworkresource.UpdateRequest{
			Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
			State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Update with non-empty region_id_list failed: %+v", resp.Diagnostics)
		}
		updates := recorder.formsByAction("UpdateRouteMapAssociation")
		if len(updates) != 1 {
			t.Fatalf("expected 1 UpdateRouteMapAssociation call, got %d", len(updates))
		}
		assertRouteMapAssociationRegionForm(t, updates[0], []string{"cn-hangzhou", "cn-shanghai"})
		assertRouteMapAssociationWireRegions(t, resp.State, []string{"cn-hangzhou", "cn-shanghai"}, false)
	})

	t.Run("partiallyReducedRegionIdList", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			switch action {
			case "UpdateRouteMapAssociation":
				return http.StatusOK, map[string]interface{}{}
			case "ListRouteMapAssociations":
				return http.StatusOK, map[string]interface{}{
					"RouteMapAssociationList": []interface{}{
						routeMapAssociationItem("ecr-wire-1", "rma-wire-1", "rm-wire-1", "ACTIVE", []interface{}{"cn-hangzhou"}),
					},
				}
			default:
				return http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedTestCall"}
			}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		setType := tftypes.Set{ElementType: tftypes.String}
		priorRaw := buildUpdatePlan(tftypes.NewValue(setType, []tftypes.Value{
			tftypes.NewValue(tftypes.String, "cn-hangzhou"),
			tftypes.NewValue(tftypes.String, "cn-shanghai"),
		}))
		planRaw := buildUpdatePlan(tftypes.NewValue(setType, []tftypes.Value{
			tftypes.NewValue(tftypes.String, "cn-hangzhou"),
		}))
		resp := &frameworkresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
		r.Update(context.Background(), frameworkresource.UpdateRequest{
			Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, planRaw)},
			State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, priorRaw)},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Update with a partially reduced region_id_list failed: %+v", resp.Diagnostics)
		}
		updates := recorder.formsByAction("UpdateRouteMapAssociation")
		if len(updates) != 1 {
			t.Fatalf("expected 1 UpdateRouteMapAssociation call, got %d", len(updates))
		}
		assertRouteMapAssociationRegionForm(t, updates[0], []string{"cn-hangzhou"})
		assertRouteMapAssociationWireRegions(t, resp.State, []string{"cn-hangzhou"}, false)
	})

	t.Run("explicitEmptyRegionIdList", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			switch action {
			case "UpdateRouteMapAssociation":
				return http.StatusOK, map[string]interface{}{}
			case "ListRouteMapAssociations":
				return http.StatusOK, map[string]interface{}{
					"RouteMapAssociationList": []interface{}{
						routeMapAssociationItem("ecr-wire-1", "rma-wire-1", "rm-wire-1", "ACTIVE", nil),
					},
				}
			default:
				return http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedTestCall"}
			}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := buildUpdatePlan(tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, []tftypes.Value{}))
		resp := &frameworkresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
		r.Update(context.Background(), frameworkresource.UpdateRequest{
			Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
			State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Update with explicit empty region_id_list failed: %+v", resp.Diagnostics)
		}
		updates := recorder.formsByAction("UpdateRouteMapAssociation")
		if len(updates) != 1 {
			t.Fatalf("expected 1 UpdateRouteMapAssociation call, got %d", len(updates))
		}
		assertRouteMapAssociationRegionForm(t, updates[0], nil)
		assertRouteMapAssociationWireRegions(t, resp.State, []string{}, false)
	})
}

func routeMapAssociationBodyCodeRaw(objectType tftypes.Object, existing bool) map[string]tftypes.Value {
	raw := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attrType := range objectType.AttributeTypes {
		raw[name] = tftypes.NewValue(attrType, nil)
	}
	raw["ecr_id"] = tftypes.NewValue(tftypes.String, "ecr-1")
	raw["route_map_id"] = tftypes.NewValue(tftypes.String, "rm-1")
	if existing {
		raw["id"] = tftypes.NewValue(tftypes.String, "ecr-1:rma-1")
		raw["association_id"] = tftypes.NewValue(tftypes.String, "rma-1")
		raw["status"] = tftypes.NewValue(tftypes.String, "ACTIVE")
	}
	return raw
}

func routeMapAssociationDiagnosticText(diags diag.Diagnostics) string {
	var text strings.Builder
	for _, diagnostic := range diags.Errors() {
		text.WriteString(diagnostic.Summary())
		text.WriteString(diagnostic.Detail())
	}
	return text.String()
}

func assertRouteMapAssociationBodyError(t *testing.T, diags diag.Diagnostics, code, message, requestId string) {
	t.Helper()
	if !diags.HasError() {
		t.Fatalf("expected body-level %s to fail", code)
	}
	text := routeMapAssociationDiagnosticText(diags)
	for _, expected := range []string{code, message, requestId} {
		if !strings.Contains(text, expected) {
			t.Fatalf("diagnostics do not preserve %q: %s", expected, text)
		}
	}
}

func TestUnitRouteMapAssociationCreateBodyCodeClassification(t *testing.T) {
	t.Run("terminalBodyCodeFailsWithoutRetry", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{
				"Code": "InvalidParameter", "Message": "create body failure", "RequestId": "create-terminal-request",
			}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
		r.Create(context.Background(), frameworkresource.CreateRequest{
			Plan: tfsdk.Plan{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, routeMapAssociationBodyCodeRaw(objectType, false))},
		}, resp)
		assertRouteMapAssociationBodyError(t, resp.Diagnostics, "InvalidParameter", "create body failure", "create-terminal-request")
		if got := len(recorder.formsByAction("CreateRouteMapAssociation")); got != 1 {
			t.Fatalf("terminal Create calls = %d, want 1", got)
		}
		if got := len(recorder.formsByAction("ListRouteMapAssociations")); got != 0 {
			t.Fatalf("terminal Create must not enter the status wait, List calls = %d", got)
		}
	})

	t.Run("transientBodyCodeRetriesThenSucceeds", func(t *testing.T) {
		var creates int32
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			switch action {
			case "CreateRouteMapAssociation":
				if atomic.AddInt32(&creates, 1) == 1 {
					return http.StatusOK, map[string]interface{}{
						"Code": "Conflict.Lock", "Message": "create is locked", "RequestId": "create-transient-request",
					}
				}
				return http.StatusOK, map[string]interface{}{"AssociationId": "rma-1"}
			case "ListRouteMapAssociations":
				return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{
					routeMapAssociationItem("ecr-1", "rma-1", "rm-1", "ACTIVE", nil),
				}}
			default:
				t.Fatalf("unexpected action %q", action)
				return http.StatusBadRequest, nil
			}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
		r.Create(context.Background(), frameworkresource.CreateRequest{
			Plan: tfsdk.Plan{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, routeMapAssociationBodyCodeRaw(objectType, false))},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Create after a transient body error failed: %+v", resp.Diagnostics)
		}
		if got := len(recorder.formsByAction("CreateRouteMapAssociation")); got != 2 {
			t.Fatalf("transient Create calls = %d, want 2", got)
		}
	})

	for _, code := range []string{"ServiceUnavailable", "Throttling.User"} {
		t.Run("genericTransientBodyCodeRetries_"+code, func(t *testing.T) {
			var creates int32
			client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
				switch action {
				case "CreateRouteMapAssociation":
					if atomic.AddInt32(&creates, 1) == 1 {
						return http.StatusOK, map[string]interface{}{
							"Code": code, "Message": "generic transient failure", "RequestId": "create-generic-transient-request",
						}
					}
					return http.StatusOK, map[string]interface{}{"AssociationId": "rma-1"}
				case "ListRouteMapAssociations":
					return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{
						routeMapAssociationItem("ecr-1", "rma-1", "rm-1", "ACTIVE", nil),
					}}
				default:
					t.Fatalf("unexpected action %q", action)
					return http.StatusBadRequest, nil
				}
			})
			r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
			objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
			resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
			r.Create(context.Background(), frameworkresource.CreateRequest{
				Plan: tfsdk.Plan{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, routeMapAssociationBodyCodeRaw(objectType, false))},
			}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Create after generic transient body error %s failed: %+v", code, resp.Diagnostics)
			}
			if got := len(recorder.formsByAction("CreateRouteMapAssociation")); got != 2 {
				t.Fatalf("generic transient %s Create calls = %d, want 2", code, got)
			}
		})
	}
}

func TestUnitRouteMapAssociationUpdateBodyCodeClassification(t *testing.T) {
	t.Run("terminalBodyCodeFailsWithoutRetry", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{
				"Code": "InvalidParameter", "Message": "update body failure", "RequestId": "update-terminal-request",
			}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := routeMapAssociationBodyCodeRaw(objectType, true)
		resp := &frameworkresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
		r.Update(context.Background(), frameworkresource.UpdateRequest{
			Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
			State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		assertRouteMapAssociationBodyError(t, resp.Diagnostics, "InvalidParameter", "update body failure", "update-terminal-request")
		if got := len(recorder.formsByAction("UpdateRouteMapAssociation")); got != 1 {
			t.Fatalf("terminal Update calls = %d, want 1", got)
		}
	})

	t.Run("transientBodyCodeRetriesAndEmptySuccessIsAccepted", func(t *testing.T) {
		var updates int32
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			switch action {
			case "UpdateRouteMapAssociation":
				if atomic.AddInt32(&updates, 1) == 1 {
					return http.StatusOK, map[string]interface{}{
						"Code": "IncorrectStatus.EcrAssociation", "Message": "update is still converging", "RequestId": "update-transient-request",
					}
				}
				return http.StatusOK, map[string]interface{}{}
			case "ListRouteMapAssociations":
				return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{
					routeMapAssociationItem("ecr-1", "rma-1", "rm-1", "ACTIVE", nil),
				}}
			default:
				t.Fatalf("unexpected action %q", action)
				return http.StatusBadRequest, nil
			}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := routeMapAssociationBodyCodeRaw(objectType, true)
		resp := &frameworkresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
		r.Update(context.Background(), frameworkresource.UpdateRequest{
			Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
			State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Update after a transient body error and empty success response failed: %+v", resp.Diagnostics)
		}
		if got := len(recorder.formsByAction("UpdateRouteMapAssociation")); got != 2 {
			t.Fatalf("transient Update calls = %d, want 2", got)
		}
	})
}

func TestUnitRouteMapAssociationDeleteBodyCodeClassification(t *testing.T) {
	t.Run("terminalBodyCodeFailsBeforeWait", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{
				"Code": "InvalidParameter", "Message": "delete body failure", "RequestId": "delete-terminal-request",
			}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := routeMapAssociationBodyCodeRaw(objectType, true)
		resp := &frameworkresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)}}
		r.Delete(context.Background(), frameworkresource.DeleteRequest{
			State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		assertRouteMapAssociationBodyError(t, resp.Diagnostics, "InvalidParameter", "delete body failure", "delete-terminal-request")
		if got := len(recorder.formsByAction("DeleteRouteMapAssociation")); got != 1 {
			t.Fatalf("terminal Delete calls = %d, want 1", got)
		}
		if got := len(recorder.formsByAction("ListRouteMapAssociations")); got != 0 {
			t.Fatalf("terminal Delete must not enter the wait, List calls = %d", got)
		}
	})

	t.Run("terminalCodeWithNotFoundMessageFailsBeforeWait", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			switch action {
			case "DeleteRouteMapAssociation":
				return http.StatusOK, map[string]interface{}{
					"Code": "AccessDenied", "Message": "ResourceNotFound.AssociationId", "RequestId": "delete-collision-request",
				}
			case "ListRouteMapAssociations":
				return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{}}
			default:
				t.Fatalf("unexpected action %q", action)
				return http.StatusBadRequest, nil
			}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := routeMapAssociationBodyCodeRaw(objectType, true)
		resp := &frameworkresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)}}
		r.Delete(context.Background(), frameworkresource.DeleteRequest{
			State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		assertRouteMapAssociationBodyError(t, resp.Diagnostics, "AccessDenied", "ResourceNotFound.AssociationId", "delete-collision-request")
		if got := len(recorder.formsByAction("DeleteRouteMapAssociation")); got != 1 {
			t.Fatalf("text-collision Delete calls = %d, want 1", got)
		}
		if got := len(recorder.formsByAction("ListRouteMapAssociations")); got != 0 {
			t.Fatalf("text-collision Delete must not enter the wait, List calls = %d", got)
		}
	})

	t.Run("transientBodyCodeRetriesAndEmptySuccessWaitsForGone", func(t *testing.T) {
		var deletes int32
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			switch action {
			case "DeleteRouteMapAssociation":
				if atomic.AddInt32(&deletes, 1) == 1 {
					return http.StatusOK, map[string]interface{}{
						"Code": "OperationDenied.ForceDeleting", "Message": "delete is still converging", "RequestId": "delete-transient-request",
					}
				}
				return http.StatusOK, map[string]interface{}{}
			case "ListRouteMapAssociations":
				return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{}}
			default:
				t.Fatalf("unexpected action %q", action)
				return http.StatusBadRequest, nil
			}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := routeMapAssociationBodyCodeRaw(objectType, true)
		resp := &frameworkresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)}}
		r.Delete(context.Background(), frameworkresource.DeleteRequest{
			State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Delete after a transient body error and empty success response failed: %+v", resp.Diagnostics)
		}
		if got := len(recorder.formsByAction("DeleteRouteMapAssociation")); got != 2 {
			t.Fatalf("transient Delete calls = %d, want 2", got)
		}
		if got := len(recorder.formsByAction("ListRouteMapAssociations")); got != 1 {
			t.Fatalf("Delete wait List calls = %d, want 1", got)
		}
	})

	t.Run("nonNotFoundHttp404DuringWaitFails", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			switch action {
			case "DeleteRouteMapAssociation":
				return http.StatusOK, map[string]interface{}{}
			case "ListRouteMapAssociations":
				return http.StatusNotFound, map[string]interface{}{
					"Code": "AccessDenied", "Message": "list is not authorized", "RequestId": "delete-wait-denied-request",
				}
			default:
				t.Fatalf("unexpected action %q", action)
				return http.StatusBadRequest, nil
			}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := routeMapAssociationBodyCodeRaw(objectType, true)
		resp := &frameworkresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)}}
		r.Delete(context.Background(), frameworkresource.DeleteRequest{
			State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		assertRouteMapAssociationBodyError(t, resp.Diagnostics, "AccessDenied", "list is not authorized", "delete-wait-denied-request")
		if got := len(recorder.formsByAction("DeleteRouteMapAssociation")); got != 1 {
			t.Fatalf("Delete calls = %d, want 1", got)
		}
		if got := len(recorder.formsByAction("ListRouteMapAssociations")); got != 1 {
			t.Fatalf("failed Delete wait List calls = %d, want 1", got)
		}
	})

	t.Run("expectedNotFoundDuringWaitSucceeds", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			switch action {
			case "DeleteRouteMapAssociation":
				return http.StatusOK, map[string]interface{}{}
			case "ListRouteMapAssociations":
				return http.StatusOK, map[string]interface{}{
					"Code": "ResourceNotFound.AssociationId", "RouteMapAssociationList": []interface{}{},
				}
			default:
				t.Fatalf("unexpected action %q", action)
				return http.StatusBadRequest, nil
			}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := routeMapAssociationBodyCodeRaw(objectType, true)
		resp := &frameworkresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)}}
		r.Delete(context.Background(), frameworkresource.DeleteRequest{
			State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Delete with expected NotFound during wait failed: %+v", resp.Diagnostics)
		}
		if got := len(recorder.formsByAction("DeleteRouteMapAssociation")); got != 1 {
			t.Fatalf("Delete calls = %d, want 1", got)
		}
		if got := len(recorder.formsByAction("ListRouteMapAssociations")); got != 1 {
			t.Fatalf("NotFound Delete wait List calls = %d, want 1", got)
		}
	})

	t.Run("deletedStatusDuringWaitSucceeds", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			switch action {
			case "DeleteRouteMapAssociation":
				return http.StatusOK, map[string]interface{}{}
			case "ListRouteMapAssociations":
				return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{
					routeMapAssociationItem("ecr-1", "rma-1", "rm-1", "DELETED", nil),
				}}
			default:
				t.Fatalf("unexpected action %q", action)
				return http.StatusBadRequest, nil
			}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := routeMapAssociationBodyCodeRaw(objectType, true)
		resp := &frameworkresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)}}
		r.Delete(context.Background(), frameworkresource.DeleteRequest{
			State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Delete with DELETED status during wait failed: %+v", resp.Diagnostics)
		}
		if got := len(recorder.formsByAction("DeleteRouteMapAssociation")); got != 1 {
			t.Fatalf("Delete calls = %d, want 1", got)
		}
		if got := len(recorder.formsByAction("ListRouteMapAssociations")); got != 1 {
			t.Fatalf("DELETED Delete wait List calls = %d, want 1", got)
		}
	})

	t.Run("parentEcrMissingOnDeleteIsIdempotent", func(t *testing.T) {
		// terraform destroy -refresh=false with the parent ECR already
		// deleted: the delete call itself reports the missing parent, which
		// must be classified as already-gone instead of failing the destroy.
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"Code": "ResourceNotFound.EcrId"}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := routeMapAssociationBodyCodeRaw(objectType, true)
		resp := &frameworkresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)}}
		r.Delete(context.Background(), frameworkresource.DeleteRequest{
			State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Delete with a missing parent ECR failed: %+v", resp.Diagnostics)
		}
		if got := len(recorder.formsByAction("DeleteRouteMapAssociation")); got != 1 {
			t.Fatalf("Delete calls = %d, want 1", got)
		}
		if got := len(recorder.formsByAction("ListRouteMapAssociations")); got != 1 {
			t.Fatalf("missing-parent Delete wait List calls = %d, want 1", got)
		}
	})

	t.Run("parentEcrMissingDuringWaitSucceeds", func(t *testing.T) {
		// The delete call succeeds, then the post-delete wait meets a missing
		// parent ECR on List: the wait must terminate as gone instead of
		// surfacing the parent's NotFound code.
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			switch action {
			case "DeleteRouteMapAssociation":
				return http.StatusOK, map[string]interface{}{}
			case "ListRouteMapAssociations":
				return http.StatusOK, map[string]interface{}{"Code": "ResourceNotFound.EcrId"}
			default:
				t.Fatalf("unexpected action %q", action)
				return http.StatusBadRequest, nil
			}
		})
		r, resourceSchema := routeMapAssociationResourceSchemaForTest(t, client)
		objectType := resourceSchema.Type().TerraformType(context.Background()).(tftypes.Object)
		raw := routeMapAssociationBodyCodeRaw(objectType, true)
		resp := &frameworkresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)}}
		r.Delete(context.Background(), frameworkresource.DeleteRequest{
			State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, raw)},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Delete with a missing parent ECR during the wait failed: %+v", resp.Diagnostics)
		}
		if got := len(recorder.formsByAction("DeleteRouteMapAssociation")); got != 1 {
			t.Fatalf("Delete calls = %d, want 1", got)
		}
		if got := len(recorder.formsByAction("ListRouteMapAssociations")); got != 1 {
			t.Fatalf("missing-parent wait List calls = %d, want 1", got)
		}
	})
}

func TestUnitRouteMapAssociationDescribePagination(t *testing.T) {
	for name, testCase := range map[string]struct {
		secondPage   []interface{}
		wantNotFound bool
	}{
		"targetOnLaterPage": {
			secondPage: []interface{}{routeMapAssociationItem("ecr-1", "rma-target", "rm-1", "ACTIVE", nil)},
		},
		"absentAfterAllPages": {
			secondPage:   []interface{}{routeMapAssociationItem("ecr-1", "rma-other", "rm-2", "ACTIVE", nil)},
			wantNotFound: true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
				if action != "ListRouteMapAssociations" {
					t.Fatalf("unexpected action %q", action)
				}
				switch form.Get("NextToken") {
				case "":
					return http.StatusOK, map[string]interface{}{
						"RouteMapAssociationList": []interface{}{routeMapAssociationItem("ecr-1", "rma-decoy", "rm-2", "ACTIVE", nil)},
						"NextToken":               "page-2",
					}
				case "page-2":
					return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": testCase.secondPage}
				default:
					t.Fatalf("unexpected NextToken %q", form.Get("NextToken"))
					return http.StatusBadRequest, nil
				}
			})
			object, err := expressconnectrouter.NewService(client).DescribeRouteMapAssociation("ecr-1:rma-target")
			if testCase.wantNotFound {
				if err == nil || !errs.NotFoundError(err) {
					t.Fatalf("an exhaustive miss must be NotFound, got object=%v err=%v", object, err)
				}
			} else if err != nil || fmt.Sprint(object["AssociationId"]) != "rma-target" {
				t.Fatalf("later-page target was not resolved: object=%v err=%v", object, err)
			}
			forms := recorder.formsByAction("ListRouteMapAssociations")
			if len(forms) != 2 {
				t.Fatalf("List calls = %d, want 2", len(forms))
			}
			for i, form := range forms {
				if form.Get("EcrId") != "ecr-1" || form.Get("AssociationId") != "rma-target" || form.Get("MaxResults") != fmt.Sprint(helper.PageSizeLarge) {
					t.Fatalf("page %d lost its filters or page size: %v", i+1, form)
				}
			}
			if forms[0].Get("NextToken") != "" || forms[1].Get("NextToken") != "page-2" {
				t.Fatalf("pagination tokens were not forwarded: %q then %q", forms[0].Get("NextToken"), forms[1].Get("NextToken"))
			}
		})
	}
}

func TestUnitRouteMapAssociationDescribePaginationCap(t *testing.T) {
	var calls int32
	client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
		if action != "ListRouteMapAssociations" {
			t.Fatalf("unexpected action %q", action)
		}
		call := atomic.AddInt32(&calls, 1)
		if call > 1000 {
			return http.StatusOK, map[string]interface{}{
				"RouteMapAssociationList": []interface{}{routeMapAssociationItem("ecr-1", "rma-target", "rm-1", "ACTIVE", nil)},
			}
		}
		return http.StatusOK, map[string]interface{}{
			"RouteMapAssociationList": []interface{}{routeMapAssociationItem("ecr-1", "rma-decoy", "rm-2", "ACTIVE", nil)},
			"NextToken":               fmt.Sprintf("page-%d", call+1),
		}
	})

	object, err := expressconnectrouter.NewService(client).DescribeRouteMapAssociation("ecr-1:rma-target")
	if err == nil {
		t.Fatalf("a target beyond the page cap must remain unfinished, got object %v", object)
	}
	if errs.NotFoundError(err) {
		t.Fatalf("page-cap exhaustion must not become NotFound: %v", err)
	}
	if !strings.Contains(err.Error(), "pagination did not terminate") {
		t.Fatalf("page-cap exhaustion returned an unrelated error: %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 1000 {
		t.Fatalf("List calls = %d, want the exact 1000-page cap", got)
	}
	forms := recorder.formsByAction("ListRouteMapAssociations")
	if len(forms) != 1000 || forms[len(forms)-1].Get("NextToken") != "page-1000" {
		t.Fatalf("the target beyond page 1000 must not be requested; calls=%d", len(forms))
	}
}
