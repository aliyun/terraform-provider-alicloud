package epg_test

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const egressProxyRuleGroupResourceId = "alicloud_epg_egress_proxy_rule_group.default"

const egressProxyRuleGroupsDataSourceId = "data.alicloud_epg_egress_proxy_rule_groups.default"

var epgCreateTimeRegexp = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$`)

func TestAccAliCloudEpgEgressProxyRuleGroup_basic0(t *testing.T) {
	name := fmt.Sprintf("tf-testacc-epg-rg-%d", tfacctest.RandIntRange(10000, 99999))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEpgEgressProxyRuleGroupDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEpgEgressProxyRuleGroupBasic(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("egress_proxy_rule_group_name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("create_time"), knownvalue.StringRegexp(epgCreateTimeRegexp)),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("region_id"), knownvalue.StringExact("cn-hangzhou")),
					statecheck.ExpectKnownValue(egressProxyRuleGroupsDataSourceId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(egressProxyRuleGroupsDataSourceId, tfjsonpath.New("rule_groups"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(egressProxyRuleGroupsDataSourceId, tfjsonpath.New("rule_groups").AtSliceIndex(0).AtMapKey("create_time"), knownvalue.StringRegexp(epgCreateTimeRegexp)),
					statecheck.ExpectKnownValue(egressProxyRuleGroupsDataSourceId, tfjsonpath.New("rule_groups").AtSliceIndex(0).AtMapKey("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(egressProxyRuleGroupsDataSourceId, tfjsonpath.New("rule_groups").AtSliceIndex(0).AtMapKey("tags"), knownvalue.MapExact(map[string]knownvalue.Check{
						"Created": knownvalue.StringExact("TF"),
					})),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(egressProxyRuleGroupResourceId, "id", egressProxyRuleGroupResourceId, "egress_proxy_rule_group_id"),
					resource.TestCheckResourceAttrPair(egressProxyRuleGroupsDataSourceId, "ids.0", egressProxyRuleGroupResourceId, "id"),
					resource.TestCheckResourceAttrPair(egressProxyRuleGroupsDataSourceId, "rule_groups.0.id", egressProxyRuleGroupResourceId, "id"),
					resource.TestCheckResourceAttrPair(egressProxyRuleGroupsDataSourceId, "rule_groups.0.egress_proxy_rule_group_id", egressProxyRuleGroupResourceId, "id"),
					resource.TestCheckResourceAttrPair(egressProxyRuleGroupsDataSourceId, "rule_groups.0.create_time", egressProxyRuleGroupResourceId, "create_time"),
					resource.TestCheckResourceAttrPair(egressProxyRuleGroupsDataSourceId, "rule_groups.0.resource_group_id", egressProxyRuleGroupResourceId, "resource_group_id"),
				),
			},
			{
				ResourceName:      egressProxyRuleGroupResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config: testAccEpgEgressProxyRuleGroupUpdate(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("description"), knownvalue.StringExact("tf-testacc-epg-rg-updated")),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("tags"), knownvalue.MapExact(map[string]knownvalue.Check{
						"Created": knownvalue.StringExact("TF"),
						"Env":     knownvalue.StringExact("test"),
					})),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
				},
			},
			{
				ResourceName:      egressProxyRuleGroupResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config: testAccEpgEgressProxyRuleGroupClear(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("description"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("tags"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
				},
			},
			{
				ResourceName:      egressProxyRuleGroupResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config:        testAccEpgEgressProxyRuleGroupClear(name),
				ResourceName:  egressProxyRuleGroupResourceId,
				ImportState:   true,
				ImportStateId: "eprg-00000000000000000001",
				ExpectError:   regexp.MustCompile(`Cannot import non-existent remote object`),
			},
		},
	})
}

func testAccEpgEgressProxyRuleGroupBasic(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_rule_group" "default" {
  egress_proxy_rule_group_name = var.name
  description                  = "tf-testacc-epg-rg"
  tags = {
    Created = "TF"
  }
}

data "alicloud_epg_egress_proxy_rule_groups" "default" {
  ids = [alicloud_epg_egress_proxy_rule_group.default.id]
}
`, name)
}

func testAccEpgEgressProxyRuleGroupUpdate(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_rule_group" "default" {
  egress_proxy_rule_group_name = var.name
  description                  = "tf-testacc-epg-rg-updated"
  tags = {
    Created = "TF"
    Env     = "test"
  }
}

data "alicloud_epg_egress_proxy_rule_groups" "default" {
  ids = [alicloud_epg_egress_proxy_rule_group.default.id]
}
`, name)
}

func testAccEpgEgressProxyRuleGroupClear(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_rule_group" "default" {
  egress_proxy_rule_group_name = var.name
}

data "alicloud_epg_egress_proxy_rule_groups" "default" {
  ids = [alicloud_epg_egress_proxy_rule_group.default.id]
}
`, name)
}

func TestAccAliCloudEpgEgressProxyRuleGroup_ipPool0(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}
	acctest.PreCheck(t)
	fixture := newEgressProxyRuleGroupFixture(t)
	name := fmt.Sprintf("tf-testacc-epg-rgp-%d", tfacctest.RandIntRange(10000, 99999))
	updatedName := fmt.Sprintf("tf-testacc-epg-rgpu-%d", tfacctest.RandIntRange(10000, 99999))
	boundConfig := testAccEpgEgressProxyRuleGroupComplete(name, fixture.ipPoolID, "0")
	updatedConfig := testAccEpgEgressProxyRuleGroupComplete(updatedName, fixture.ipPoolID, "0")
	clearedConfig := testAccEpgEgressProxyRuleGroupWithResourceGroup(updatedName, "0")
	replacedConfig := testAccEpgEgressProxyRuleGroupWithResourceGroup(updatedName, "1")
	var originalID string

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEpgEgressProxyRuleGroupDestroy,
		Steps: []resource.TestStep{
			{
				Config: boundConfig,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("egress_proxy_rule_group_name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("description"), knownvalue.StringExact("tf-testacc-epg-rg-pool")),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("egress_proxy_ip_pool_id"), knownvalue.StringExact(fixture.ipPoolID)),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("resource_group_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("tags"), knownvalue.MapExact(map[string]knownvalue.Check{
						"Created": knownvalue.StringExact("TF"),
						"Env":     knownvalue.StringExact("test"),
					})),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("create_time"), knownvalue.StringRegexp(epgCreateTimeRegexp)),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("region_id"), knownvalue.StringExact("cn-hangzhou")),
					statecheck.ExpectKnownValue(egressProxyRuleGroupsDataSourceId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(egressProxyRuleGroupsDataSourceId, tfjsonpath.New("rule_groups"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(egressProxyRuleGroupsDataSourceId, tfjsonpath.New("rule_groups").AtSliceIndex(0).AtMapKey("egress_proxy_ip_pool_id"), knownvalue.StringExact(fixture.ipPoolID)),
					statecheck.ExpectKnownValue(egressProxyRuleGroupsDataSourceId, tfjsonpath.New("rule_groups").AtSliceIndex(0).AtMapKey("create_time"), knownvalue.StringRegexp(epgCreateTimeRegexp)),
					statecheck.ExpectKnownValue(egressProxyRuleGroupsDataSourceId, tfjsonpath.New("rule_groups").AtSliceIndex(0).AtMapKey("tags"), knownvalue.MapExact(map[string]knownvalue.Check{
						"Created": knownvalue.StringExact("TF"),
						"Env":     knownvalue.StringExact("test"),
					})),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrWith(egressProxyRuleGroupResourceId, "id", func(value string) error {
						originalID = value
						if value == "" {
							return fmt.Errorf("created rule group has an empty id")
						}
						return nil
					}),
					resource.TestCheckResourceAttrPair(egressProxyRuleGroupResourceId, "id", egressProxyRuleGroupResourceId, "egress_proxy_rule_group_id"),
					resource.TestCheckResourceAttrPair(egressProxyRuleGroupsDataSourceId, "ids.0", egressProxyRuleGroupResourceId, "id"),
					resource.TestCheckResourceAttrPair(egressProxyRuleGroupsDataSourceId, "rule_groups.0.id", egressProxyRuleGroupResourceId, "id"),
					resource.TestCheckResourceAttrPair(egressProxyRuleGroupsDataSourceId, "rule_groups.0.egress_proxy_rule_group_id", egressProxyRuleGroupResourceId, "id"),
					resource.TestCheckResourceAttrPair(egressProxyRuleGroupsDataSourceId, "rule_groups.0.create_time", egressProxyRuleGroupResourceId, "create_time"),
					resource.TestCheckResourceAttrPair(egressProxyRuleGroupsDataSourceId, "rule_groups.0.resource_group_id", egressProxyRuleGroupResourceId, "resource_group_id"),
				),
			},
			{
				ResourceName:            egressProxyRuleGroupResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: updatedConfig,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("egress_proxy_rule_group_name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("description"), knownvalue.StringExact("tf-testacc-epg-rg-pool")),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("egress_proxy_ip_pool_id"), knownvalue.StringExact(fixture.ipPoolID)),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("tags"), knownvalue.MapExact(map[string]knownvalue.Check{
						"Created": knownvalue.StringExact("TF"),
						"Env":     knownvalue.StringExact("test"),
					})),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
				},
				Check: resource.TestCheckResourceAttrWith(egressProxyRuleGroupResourceId, "id", func(value string) error {
					if value != originalID {
						return fmt.Errorf("updating egress_proxy_rule_group_name replaced the rule group: id %s became %s", originalID, value)
					}
					return nil
				}),
			},
			{
				ResourceName:            egressProxyRuleGroupResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: clearedConfig,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("description"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("egress_proxy_ip_pool_id"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("tags"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("resource_group_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(egressProxyRuleGroupsDataSourceId, tfjsonpath.New("rule_groups").AtSliceIndex(0).AtMapKey("description"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue(egressProxyRuleGroupsDataSourceId, tfjsonpath.New("rule_groups").AtSliceIndex(0).AtMapKey("egress_proxy_ip_pool_id"), knownvalue.StringExact("")),
				},
				Check: resource.TestCheckResourceAttrWith(egressProxyRuleGroupResourceId, "id", func(value string) error {
					if value != originalID {
						return fmt.Errorf("clearing optional attributes replaced the rule group: id %s became %s", originalID, value)
					}
					return nil
				}),
			},
			{
				ResourceName:            egressProxyRuleGroupResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: clearedConfig,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("description"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("egress_proxy_ip_pool_id"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("tags"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
				},
				Check: resource.TestCheckResourceAttrWith(egressProxyRuleGroupResourceId, "id", func(value string) error {
					if value != originalID {
						return fmt.Errorf("re-applying the cleared configuration replaced the rule group: id %s became %s", originalID, value)
					}
					return nil
				}),
			},
			{
				Config: replacedConfig,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("egress_proxy_rule_group_name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("description"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("egress_proxy_ip_pool_id"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("resource_group_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(egressProxyRuleGroupResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrWith(egressProxyRuleGroupResourceId, "id", func(value string) error {
						if value == "" || value == originalID {
							return fmt.Errorf("changing resource_group_id did not replace the rule group: original id %s, current id %s", originalID, value)
						}
						return nil
					}),
					testAccEpgEgressProxyRuleGroupGone(fixture, &originalID),
				),
			},
			{
				ResourceName:            egressProxyRuleGroupResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

func testAccEpgEgressProxyRuleGroupComplete(name, ipPoolID, resourceGroupIndex string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_epg_egress_proxy_rule_group" "default" {
  egress_proxy_rule_group_name = var.name
  description                  = "tf-testacc-epg-rg-pool"
  egress_proxy_ip_pool_id      = "%s"
  resource_group_id            = data.alicloud_resource_manager_resource_groups.default.ids.%s
  tags = {
    Created = "TF"
    Env     = "test"
  }
}

data "alicloud_epg_egress_proxy_rule_groups" "default" {
  ids = [alicloud_epg_egress_proxy_rule_group.default.id]
}
`, name, ipPoolID, resourceGroupIndex)
}

func testAccEpgEgressProxyRuleGroupWithResourceGroup(name, resourceGroupIndex string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_epg_egress_proxy_rule_group" "default" {
  egress_proxy_rule_group_name = var.name
  resource_group_id            = data.alicloud_resource_manager_resource_groups.default.ids.%s
}

data "alicloud_epg_egress_proxy_rule_groups" "default" {
  ids = [alicloud_epg_egress_proxy_rule_group.default.id]
}
`, name, resourceGroupIndex)
}

func testAccEpgEgressProxyRuleGroupGone(fixture *egressProxyRuleGroupFixture, id *string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if *id == "" {
			return fmt.Errorf("original egress proxy rule group id was not captured")
		}
		request := map[string]interface{}{"EgressProxyRuleGroupId": *id}
		_, err := fixture.client.RpcPost("EPG", "2026-07-15", "GetEgressProxyRuleGroupAttribute", nil, request, false)
		if err == nil {
			return fmt.Errorf("the replaced egress proxy rule group %s still exists", *id)
		}
		if !isEgressProxyFixtureNotFound(err) {
			return fmt.Errorf("checking the replaced egress proxy rule group %s: %s", *id, err)
		}
		return nil
	}
}

const egressProxyFixtureRegion = "cn-hangzhou"

type egressProxyRuleGroupFixture struct {
	client          *client.AliyunClient
	vpcID           string
	zoneIDs         []string
	vswitchIDs      []string
	configurationID string
	gatewayID       string
	ipPoolID        string
}

func newEgressProxyRuleGroupFixture(t *testing.T) *egressProxyRuleGroupFixture {
	t.Helper()
	rawClient, err := sweep.SharedClientForRegion(egressProxyFixtureRegion)
	if err != nil {
		t.Fatalf("creating EPG fixture client in %s: %s", egressProxyFixtureRegion, err)
	}
	apiClient, ok := rawClient.(*client.AliyunClient)
	if !ok {
		t.Fatalf("creating EPG fixture client: unexpected type %T", rawClient)
	}
	fixture := &egressProxyRuleGroupFixture{client: apiClient}
	fixture.setup(t)
	return fixture
}

func (f *egressProxyRuleGroupFixture) setup(t *testing.T) {
	t.Helper()
	name := fmt.Sprintf("tf-testacc-epg-rgf-%d", tfacctest.RandIntRange(10000, 99999))
	f.vpcID = f.createVPC(t, name+"-vpc")
	f.zoneIDs = f.describeZones(t)
	f.vswitchIDs = []string{
		f.createVSwitch(t, name+"-vsw1", f.vpcID, f.zoneIDs[0], "192.168.0.0/24"),
		f.createVSwitch(t, name+"-vsw2", f.vpcID, f.zoneIDs[1], "192.168.1.0/24"),
	}
	f.configurationID = f.createConfiguration(t, name+"-cfg")
	f.gatewayID = f.createGateway(t, name+"-gw", f.configurationID, f.vpcID)
	f.ipPoolID = f.createIpPool(t, name+"-pool", f.gatewayID)
}

func (f *egressProxyRuleGroupFixture) rpc(t *testing.T, product, version, action string, request map[string]interface{}, write bool) map[string]interface{} {
	t.Helper()
	response, err := f.client.RpcPost(product, version, action, nil, request, write)
	if err != nil {
		t.Fatalf("calling %s: %s", action, err)
	}
	return response
}

func (f *egressProxyRuleGroupFixture) describeZones(t *testing.T) []string {
	t.Helper()
	response := f.rpc(t, "EPG", "2026-07-15", "DescribeZones", map[string]interface{}{}, false)
	var zoneItems []interface{}
	switch zones := response["Zones"].(type) {
	case []interface{}:
		zoneItems = zones
	case map[string]interface{}:
		zoneItems, _ = zones["Zone"].([]interface{})
	}
	zoneIDs := make([]string, 0, len(zoneItems))
	for _, item := range zoneItems {
		zone, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if id := fmt.Sprint(zone["ZoneId"]); id != "" && id != "<nil>" {
			zoneIDs = append(zoneIDs, id)
		}
	}
	sort.Strings(zoneIDs)
	if len(zoneIDs) < 2 {
		t.Fatalf("need at least two EPG zones in %s for the gateway fixture, got %v", egressProxyFixtureRegion, zoneIDs)
	}
	return zoneIDs[:2]
}

func (f *egressProxyRuleGroupFixture) waitStatus(t *testing.T, description, product, version, action string, request map[string]interface{}, target string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Minute)
	var lastStatus string
	var lastErr error
	for {
		response, err := f.client.RpcPost(product, version, action, nil, request, false)
		if err == nil {
			lastStatus = fmt.Sprint(response["Status"])
			if lastStatus == target {
				return
			}
			lastErr = nil
		} else {
			lastErr = err
		}
		if time.Now().After(deadline) {
			if lastErr != nil {
				t.Fatalf("waiting for %s to become %s: %s", description, target, lastErr)
			}
			t.Fatalf("waiting for %s to become %s: last status %q", description, target, lastStatus)
		}
		time.Sleep(3 * time.Second)
	}
}

func (f *egressProxyRuleGroupFixture) deleteUntilGone(t *testing.T, description, product, version, deleteAction string, deleteRequest map[string]interface{}, getAction string, getRequest map[string]interface{}, idField string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Minute)
	var lastErr error
	for {
		getResponse, getErr := f.client.RpcPost(product, version, getAction, nil, getRequest, false)
		if getErr != nil {
			if isEgressProxyFixtureNotFound(getErr) {
				return
			}
			lastErr = getErr
		} else if idValue := fmt.Sprint(getResponse[idField]); idValue == "" || idValue == "<nil>" {
			return
		}
		_, deleteErr := f.client.RpcPost(product, version, deleteAction, nil, deleteRequest, false)
		if deleteErr != nil && !isEgressProxyFixtureNotFound(deleteErr) {
			lastErr = deleteErr
		} else {
			lastErr = nil
		}
		if time.Now().After(deadline) {
			if lastErr != nil {
				t.Errorf("cleanup %s timed out: %s", description, lastErr)
			} else {
				t.Errorf("cleanup %s timed out while the resource still exists", description)
			}
			return
		}
		time.Sleep(3 * time.Second)
	}
}

func isEgressProxyFixtureNotFound(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "notfound") || strings.Contains(message, "not found")
}

func (f *egressProxyRuleGroupFixture) createVPC(t *testing.T, name string) string {
	t.Helper()
	response := f.rpc(t, "Vpc", "2016-04-28", "CreateVpc", map[string]interface{}{
		"RegionId":    egressProxyFixtureRegion,
		"CidrBlock":   "192.168.0.0/16",
		"VpcName":     name,
		"ClientToken": helper.BuildClientToken("CreateVpc"),
	}, true)
	id := fmt.Sprint(response["VpcId"])
	if id == "" || id == "<nil>" {
		t.Fatalf("CreateVpc returned no VpcId: %v", response)
	}
	t.Cleanup(func() {
		f.deleteUntilGone(t, "VPC "+id, "Vpc", "2016-04-28", "DeleteVpc",
			map[string]interface{}{"VpcId": id, "RegionId": egressProxyFixtureRegion},
			"DescribeVpcAttribute", map[string]interface{}{"VpcId": id, "RegionId": egressProxyFixtureRegion}, "VpcId")
	})
	f.waitStatus(t, "VPC "+id, "Vpc", "2016-04-28", "DescribeVpcAttribute", map[string]interface{}{"VpcId": id, "RegionId": egressProxyFixtureRegion}, "Available")
	return id
}

func (f *egressProxyRuleGroupFixture) createVSwitch(t *testing.T, name, vpcID, zoneID, cidrBlock string) string {
	t.Helper()
	response := f.rpc(t, "Vpc", "2016-04-28", "CreateVSwitch", map[string]interface{}{
		"RegionId":    egressProxyFixtureRegion,
		"VpcId":       vpcID,
		"ZoneId":      zoneID,
		"CidrBlock":   cidrBlock,
		"VSwitchName": name,
		"ClientToken": helper.BuildClientToken("CreateVSwitch"),
	}, true)
	id := fmt.Sprint(response["VSwitchId"])
	if id == "" || id == "<nil>" {
		t.Fatalf("CreateVSwitch returned no VSwitchId: %v", response)
	}
	t.Cleanup(func() {
		f.deleteUntilGone(t, "vSwitch "+id, "Vpc", "2016-04-28", "DeleteVSwitch",
			map[string]interface{}{"VSwitchId": id, "RegionId": egressProxyFixtureRegion},
			"DescribeVSwitchAttributes", map[string]interface{}{"VSwitchId": id, "RegionId": egressProxyFixtureRegion}, "VSwitchId")
	})
	f.waitStatus(t, "vSwitch "+id, "Vpc", "2016-04-28", "DescribeVSwitchAttributes", map[string]interface{}{"VSwitchId": id, "RegionId": egressProxyFixtureRegion}, "Available")
	return id
}

func (f *egressProxyRuleGroupFixture) createConfiguration(t *testing.T, name string) string {
	t.Helper()
	response := f.rpc(t, "EPG", "2026-07-15", "CreateEgressProxyConfiguration", map[string]interface{}{
		"EgressProxyConfigurationName": name,
		"ClientToken":                  helper.BuildClientToken("CreateEgressProxyConfiguration"),
	}, true)
	id := fmt.Sprint(response["EgressProxyConfigurationId"])
	if id == "" || id == "<nil>" {
		t.Fatalf("CreateEgressProxyConfiguration returned no EgressProxyConfigurationId: %v", response)
	}
	t.Cleanup(func() {
		f.deleteUntilGone(t, "EPG configuration "+id, "EPG", "2026-07-15", "DeleteEgressProxyConfiguration",
			map[string]interface{}{"EgressProxyConfigurationId": id, "ClientToken": helper.BuildClientToken("DeleteEgressProxyConfiguration")},
			"GetEgressProxyConfigurationAttribute", map[string]interface{}{"EgressProxyConfigurationId": id}, "EgressProxyConfigurationId")
	})
	f.waitStatus(t, "EPG configuration "+id, "EPG", "2026-07-15", "GetEgressProxyConfigurationAttribute", map[string]interface{}{"EgressProxyConfigurationId": id}, "Available")
	return id
}

func (f *egressProxyRuleGroupFixture) createGateway(t *testing.T, name, configurationID, vpcID string) string {
	t.Helper()
	zoneMappings := make([]map[string]interface{}, 0, len(f.zoneIDs))
	for i, zoneID := range f.zoneIDs {
		zoneMappings = append(zoneMappings, map[string]interface{}{
			"ZoneId":    zoneID,
			"VSwitchId": f.vswitchIDs[i],
		})
	}
	response := f.rpc(t, "EPG", "2026-07-15", "CreateEgressProxyGateway", map[string]interface{}{
		"EgressProxyGatewayName":     name,
		"VpcId":                      vpcID,
		"EgressProxyConfigurationId": configurationID,
		"ZoneMappings":               zoneMappings,
		"ListenerProperties": []map[string]interface{}{
			{"Port": 8080, "Protocol": "HTTP"},
		},
		"ClientToken": helper.BuildClientToken("CreateEgressProxyGateway"),
	}, true)
	id := fmt.Sprint(response["EgressProxyGatewayId"])
	if id == "" || id == "<nil>" {
		t.Fatalf("CreateEgressProxyGateway returned no EgressProxyGatewayId: %v", response)
	}
	t.Cleanup(func() {
		f.deleteGateway(t, id)
	})
	f.waitStatus(t, "EPG gateway "+id, "EPG", "2026-07-15", "GetEgressProxyGatewayAttribute", map[string]interface{}{"EgressProxyGatewayId": id}, "Active")
	return id
}

func (f *egressProxyRuleGroupFixture) deleteGateway(t *testing.T, id string) {
	t.Helper()
	f.deleteUntilGone(t, "EPG gateway "+id, "EPG", "2026-07-15", "DeleteEgressProxyGateway",
		map[string]interface{}{"EgressProxyGatewayId": id, "ClientToken": helper.BuildClientToken("DeleteEgressProxyGateway")},
		"GetEgressProxyGatewayAttribute", map[string]interface{}{"EgressProxyGatewayId": id}, "EgressProxyGatewayId")
}

func (f *egressProxyRuleGroupFixture) createIpPool(t *testing.T, name, gatewayID string) string {
	t.Helper()
	zoneMappings := make([]map[string]interface{}, 0, len(f.zoneIDs))
	for i, zoneID := range f.zoneIDs {
		zoneMappings = append(zoneMappings, map[string]interface{}{
			"ZoneId":    zoneID,
			"VSwitchId": f.vswitchIDs[i],
			"IpCount":   int64(i + 1),
		})
	}
	response := f.rpc(t, "EPG", "2026-07-15", "CreateEgressProxyIpPool", map[string]interface{}{
		"EgressProxyGatewayId":  gatewayID,
		"EgressProxyIpPoolName": name,
		"AddressType":           "Intranet",
		"Scheduler":             "Random",
		"ZoneMappings":          zoneMappings,
		"ClientToken":           helper.BuildClientToken("CreateEgressProxyIpPool"),
	}, true)
	id := fmt.Sprint(response["EgressProxyIpPoolId"])
	if id == "" || id == "<nil>" {
		t.Fatalf("CreateEgressProxyIpPool returned no EgressProxyIpPoolId: %v", response)
	}
	t.Cleanup(func() {
		// The first IP pool becomes the gateway default and the service deletes
		// associated pools asynchronously when the gateway is removed.
		f.deleteGateway(t, gatewayID)
		deadline := time.Now().Add(10 * time.Minute)
		for {
			response, err := f.client.RpcPost("EPG", "2026-07-15", "GetEgressProxyIpPoolAttribute", nil, map[string]interface{}{"EgressProxyIpPoolId": id}, false)
			if err != nil && isEgressProxyFixtureNotFound(err) {
				return
			}
			if err == nil {
				poolID := fmt.Sprint(response["EgressProxyIpPoolId"])
				if poolID == "" || poolID == "<nil>" {
					return
				}
			}
			if time.Now().After(deadline) {
				if err != nil {
					t.Errorf("waiting for EPG IP pool %s to be removed with its gateway: %s", id, err)
				} else {
					t.Errorf("waiting for EPG IP pool %s to be removed with its gateway: pool still exists", id)
				}
				return
			}
			time.Sleep(3 * time.Second)
		}
	})
	f.waitStatus(t, "EPG IP pool "+id, "EPG", "2026-07-15", "GetEgressProxyIpPoolAttribute", map[string]interface{}{"EgressProxyIpPoolId": id}, "Available")
	return id
}

func testAccCheckEpgEgressProxyRuleGroupDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_epg_egress_proxy_rule_group" {
			continue
		}
		request := map[string]interface{}{"EgressProxyRuleGroupId": rs.Primary.ID}
		_, err := client.RpcPost("EPG", "2026-07-15", "GetEgressProxyRuleGroupAttribute", nil, request, false)
		if err == nil {
			return fmt.Errorf("the egress proxy rule group %s still exists", rs.Primary.ID)
		}
		if !strings.Contains(err.Error(), "ResourceNotFound") {
			return fmt.Errorf("checking the delete of the egress proxy rule group %s: %v", rs.Primary.ID, err)
		}
	}
	return nil
}
