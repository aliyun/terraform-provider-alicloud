package cloudfirewall_test

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"testing"
	"time"

	jsonpath "github.com/PaesslerAG/jsonpath"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	cloudfirewall "github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudfirewall"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	resource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	terraform "github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	// The CEN instance is created and attached to VPCs in the first apply; the
	// CloudFirewall control plane learns about it through an asynchronous asset
	// sync. Creating the firewall in the same apply races that sync and fails
	// with ResourceNotFound.Cen. The wait asks the service to run the sync and
	// stays bounded.
	cenMirrorWaitInterval = 15 * time.Second
	cenMirrorWaitTimeout  = 20 * time.Minute
	cenMirrorSyncInterval = 4 * time.Minute
)

// vpcFirewallCenZonePair is a primary/standby zone pair the CloudFirewall service
// accepts for VPC firewall ENIs in one region.
type vpcFirewallCenZonePair struct {
	Primary string
	Standby string
}

func TestAccAliCloudCloudFirewallVpcFirewallCen_basic(t *testing.T) {
	requireTfAcc(t)
	acctest.PreCheckWithRegions(t, true, []config.Region{config.Hangzhou})
	var v map[string]interface{}
	//acctest.CheckoutSupportedRegions(t, true, connectivity.CloudFirewallVpcFirewallCenSupportRegions)
	resourceId := "alicloud_cloud_firewall_vpc_firewall_cen.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCloudFirewallVpcFirewallCenMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCloudFirewallVpcFirewallCen")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scfwCen%d", acctest.DefaultRegionToTest, rand)
	nameUpdate := fmt.Sprintf("tf-testacc%scfwCenup%d", acctest.DefaultRegionToTest, rand)
	vswitchZone := vpcFirewallCenZonePairs(t, acctest.DefaultRegionToTest)[0].Primary
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: AliCloudCloudFirewallVpcFirewallCenBasicDependence(name, vswitchZone),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_cen_instance.default", "id"),
					waitCenVisibleInCloudFirewall("alicloud_cen_instance.default"),
				),
			},
			{
				Config: AliCloudCloudFirewallVpcFirewallCenBasicConfig(name, name, "open", vswitchZone),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_firewall_name":               name,
						"cen_id":                          acctest.CHECKSET,
						"vpc_region":                      acctest.DefaultRegionToTest,
						"status":                          "open",
						"member_uid":                      acctest.CHECKSET,
						"lang":                            "zh",
						"local_vpc.#":                     "1",
						"local_vpc.0.network_instance_id": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				Config: AliCloudCloudFirewallVpcFirewallCenBasicConfig(name, nameUpdate, "open", vswitchZone),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_firewall_name": nameUpdate,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				Config: AliCloudCloudFirewallVpcFirewallCenBasicConfig(name, nameUpdate, "close", vswitchZone),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "close",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
		},
	})
}

func TestAccAliCloudCloudFirewallVpcFirewallCen_firewallVpc(t *testing.T) {
	requireTfAcc(t)
	acctest.PreCheckWithRegions(t, true, []config.Region{config.Hangzhou})
	var v map[string]interface{}
	resourceId := "alicloud_cloud_firewall_vpc_firewall_cen.default"
	secondResourceId := "alicloud_cloud_firewall_vpc_firewall_cen.second"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCloudFirewallVpcFirewallCenMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCloudFirewallVpcFirewallCen")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scfwCenfwvpc%d", acctest.DefaultRegionToTest, rand)
	var secondIdBeforeReplace string
	zonePairs := vpcFirewallCenZonePairs(t, acctest.DefaultRegionToTest)
	if len(zonePairs) < 2 {
		t.Fatalf("the shared-value case requires at least two CloudFirewall zone pairs in %s, got %d", acctest.DefaultRegionToTest, len(zonePairs))
	}
	first := zonePairs[0]
	second := first
	for _, candidate := range zonePairs[1:] {
		if candidate != first {
			second = candidate
			break
		}
	}
	if second == first {
		t.Fatalf("the shared-value case requires different primary/standby zone pairs in %s, got only %#v", acctest.DefaultRegionToTest, first)
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: AliCloudCloudFirewallVpcFirewallCenBasicDependence(name, first.Primary),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_cen_instance.default", "id"),
					waitCenVisibleInCloudFirewall("alicloud_cen_instance.default"),
				),
			},
			{
				Config: AliCloudCloudFirewallVpcFirewallCenFirewallVpcConfig(name, first),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_firewall_name":               name,
						"cen_id":                          acctest.CHECKSET,
						"vpc_region":                      acctest.DefaultRegionToTest,
						"status":                          "open",
						"member_uid":                      acctest.CHECKSET,
						"lang":                            "zh",
						"local_vpc.#":                     "1",
						"local_vpc.0.network_instance_id": acctest.CHECKSET,
						"vswitch_id":                      acctest.CHECKSET,
						"firewall_vpc_zone_id":            first.Primary,
						"firewall_vpc_standby_zone_id":    first.Standby,
						"firewall_vpc_cidr_block":         "10.220.0.0/16",
						"firewall_vswitch_cidr_block":     "10.220.1.0/24",
						"firewall_vswitch_zone_id":        first.Primary,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			// A second firewall in the same CEN and region exercises service-reused
			// firewall VPC settings. Its vswitch_id is refreshed from its own ENI,
			// while the configured shared values are preserved so apply converges.
			{
				Config: AliCloudCloudFirewallVpcFirewallCenFirewallVpcSharedConfig(name, first, second),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(secondResourceId, "vpc_firewall_name", name+"-second"),
					resource.TestCheckResourceAttr(secondResourceId, "status", "open"),
					resource.TestCheckResourceAttr(secondResourceId, "vpc_region", acctest.DefaultRegionToTest),
					resource.TestCheckResourceAttrSet(secondResourceId, "cen_id"),
					resource.TestCheckResourceAttrPair(secondResourceId, "vswitch_id", "alicloud_vswitch.bar", "id"),
					resource.TestCheckResourceAttr(secondResourceId, "firewall_vpc_zone_id", second.Primary),
					resource.TestCheckResourceAttr(secondResourceId, "firewall_vpc_standby_zone_id", second.Standby),
					resource.TestCheckResourceAttr(secondResourceId, "firewall_vpc_cidr_block", "10.221.0.0/16"),
					resource.TestCheckResourceAttr(secondResourceId, "firewall_vswitch_cidr_block", "10.221.1.0/24"),
					resource.TestCheckResourceAttr(secondResourceId, "firewall_vswitch_zone_id", second.Primary),
					captureResourceId(secondResourceId, &secondIdBeforeReplace),
				),
				// Post-refresh so the check runs the same refresh+plan as a manual
				// `terraform plan`; a non-empty plan here is the regression this
				// case guards against.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				// Ignore only service-owned firewall VPC values that differ from the
				// second configuration. vswitch_id is verified against its own ENI.
				ResourceName:      secondResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"lang",
					"firewall_vpc_zone_id",
					"firewall_vpc_standby_zone_id",
					"firewall_vpc_cidr_block",
					"firewall_vswitch_cidr_block",
					"firewall_vswitch_zone_id",
				},
			},
			// Recreate the second firewall with the configuration unchanged. Taint is
			// the framework equivalent of `terraform apply -replace`: the plan must be a
			// destroy-before-create replacement, and the post-refresh empty plan then
			// proves the recreated firewall converges with the same six create-only
			// arguments.
			{
				Config: AliCloudCloudFirewallVpcFirewallCenFirewallVpcSharedConfig(name, first, second),
				Taint:  []string{secondResourceId},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(secondResourceId, "vpc_firewall_name", name+"-second"),
					resource.TestCheckResourceAttr(secondResourceId, "status", "open"),
					resource.TestCheckResourceAttr(secondResourceId, "vpc_region", acctest.DefaultRegionToTest),
					resource.TestCheckResourceAttr(secondResourceId, "firewall_vpc_zone_id", second.Primary),
					resource.TestCheckResourceAttr(secondResourceId, "firewall_vpc_standby_zone_id", second.Standby),
					resource.TestCheckResourceAttr(secondResourceId, "firewall_vpc_cidr_block", "10.221.0.0/16"),
					resource.TestCheckResourceAttr(secondResourceId, "firewall_vswitch_cidr_block", "10.221.1.0/24"),
					resource.TestCheckResourceAttr(secondResourceId, "firewall_vswitch_zone_id", second.Primary),
					reportReplacedResourceId(secondResourceId, &secondIdBeforeReplace),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(secondResourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			// The first firewall is imported again after the replacement so the
			// surviving firewall is verified through its import path; Read backfills
			// vswitch_id from the firewall ENI vSwitch, so an imported firewall keeps
			// the configured value.
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				// The recreated second firewall uses the same narrow ignores; its
				// vswitch_id still participates in the import round-trip.
				ResourceName:      secondResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"lang",
					"firewall_vpc_zone_id",
					"firewall_vpc_standby_zone_id",
					"firewall_vpc_cidr_block",
					"firewall_vswitch_cidr_block",
					"firewall_vswitch_zone_id",
				},
			},
		},
	})
}

func requireTfAcc(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests skipped unless env 'TF_ACC' set")
	}
}

// captureResourceId stores the current resource ID so the replacement step can
// report the id seen before the recreate.
func captureResourceId(resourceName string, target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("can not find resource %s in state", resourceName)
		}
		*target = rs.Primary.ID
		log.Printf("[DEBUG] captured %s id %s before the replacement step", resourceName, *target)
		return nil
	}
}

// reportReplacedResourceId prints the ids seen before and after the forced
// replacement. The CloudFirewall service derives VpcFirewallId from the firewall
// identity, so a recreated firewall can carry the same id; the rebuild itself is
// asserted through the plan action and the destroy-before-create semantics.
func reportReplacedResourceId(resourceName string, previous *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if previous == nil || *previous == "" {
			return fmt.Errorf("no previous id captured for %s", resourceName)
		}
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("can not find resource %s in state after the replacement step", resourceName)
		}
		fmt.Printf("[INFO] %s replaced: id before %s, id after %s\n", resourceName, *previous, rs.Primary.ID)
		return nil
	}
}

// vpcFirewallCenZonePairs returns the primary/standby zone pairs the CloudFirewall
// service accepts for VPC firewalls in the region. VPC firewall creation rejects
// arbitrary ECS zones with ErrorFirewallZoneId, so the fixture must use one of
// these pairs for the firewall ENI zones.
func vpcFirewallCenZonePairs(t *testing.T, regionId string) []vpcFirewallCenZonePair {
	t.Helper()
	rawClient, err := sweep.SharedClientForRegion(regionId)
	if err != nil {
		t.Fatalf("build client for the CloudFirewall zone lookup failed: %s", err)
	}
	client, ok := rawClient.(*client.AliyunClient)
	if !ok {
		t.Fatalf("unexpected client type %T for the CloudFirewall zone lookup", rawClient)
	}
	request := map[string]interface{}{
		"RegionNo":    regionId,
		"Environment": "VPC",
	}
	response, err := client.RpcPost("Cloudfw", "2017-12-07", "DescribeVpcFirewallZone", nil, request, true)
	if err != nil {
		t.Fatalf("DescribeVpcFirewallZone in %s failed: %s", regionId, err)
	}
	rawGroups, err := jsonpath.Get("$.ZoneList", response)
	if err != nil {
		t.Fatalf("unexpected DescribeVpcFirewallZone response in %s: %s", regionId, err)
	}
	pairs := make([]vpcFirewallCenZonePair, 0)
	if groups, ok := rawGroups.([]interface{}); ok {
		for _, rawGroup := range groups {
			group, ok := rawGroup.([]interface{})
			if !ok || len(group) < 2 {
				continue
			}
			primaryZone, _ := group[0].(map[string]interface{})
			standbyZone, _ := group[1].(map[string]interface{})
			primary, _ := primaryZone["ZoneId"].(string)
			standby, _ := standbyZone["ZoneId"].(string)
			if primary != "" && standby != "" {
				pairs = append(pairs, vpcFirewallCenZonePair{Primary: primary, Standby: standby})
			}
		}
	}
	if len(pairs) == 0 {
		t.Fatalf("no CloudFirewall VPC firewall zone pair available in %s", regionId)
	}
	return pairs
}

// waitCenVisibleInCloudFirewall blocks until the CEN created in the preceding
// apply shows up in the CloudFirewall control-plane CEN list. The list is
// populated by an asynchronous asset-sync job; the wait triggers that sync so a
// stale mirror does not burn the whole timeout.
func waitCenVisibleInCloudFirewall(cenResourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[cenResourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("can not find CEN resource %s in state", cenResourceId)
		}
		cenId := rs.Primary.ID
		client := acctest.Provider.Meta().(*client.AliyunClient)
		regionId := client.RegionId
		deadline := time.Now().Add(cenMirrorWaitTimeout)
		lastSyncAt := time.Time{}
		lastRequestId := ""
		for {
			if time.Since(lastSyncAt) >= cenMirrorSyncInterval {
				reqId, err := triggerCloudFirewallAssetSync(client)
				if err != nil {
					log.Printf("[WARN] trigger CloudFirewall asset sync while waiting for CEN %s failed: %s", cenId, err)
				} else {
					log.Printf("[DEBUG] triggered CloudFirewall asset sync while waiting for CEN %s, RequestId: %s", cenId, reqId)
				}
				lastSyncAt = time.Now()
			}
			visible, requestId, err := cenVisibleInCloudFirewall(client, cenId, regionId)
			lastRequestId = requestId
			if err != nil {
				return fmt.Errorf("query CloudFirewall CEN list while waiting for %s failed: %s", cenId, err)
			}
			if visible {
				return nil
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("CEN %s is not visible in region %s in the CloudFirewall control plane after %s (last RequestId: %s)", cenId, regionId, cenMirrorWaitTimeout, lastRequestId)
			}
			time.Sleep(cenMirrorWaitInterval)
		}
	}
}

func triggerCloudFirewallAssetSync(client *client.AliyunClient) (string, error) {
	request := map[string]interface{}{
		"TaskAction": "sync",
	}
	response, err := client.RpcPost("Cloudfw", "2017-12-07", "CreateVpcFirewallTask", nil, request, true)
	if err != nil {
		return "", err
	}
	return fmt.Sprint(response["RequestId"]), nil
}

func cenVisibleInCloudFirewall(client *client.AliyunClient, cenId, regionId string) (bool, string, error) {
	const pageSize = 50
	for page := 1; ; page++ {
		request := map[string]interface{}{
			"CurrentPage": strconv.Itoa(page),
			"PageSize":    strconv.Itoa(pageSize),
		}
		response, err := client.RpcPost("Cloudfw", "2017-12-07", "DescribeVpcFirewallCenSummaryList", nil, request, true)
		if err != nil {
			return false, "", err
		}
		requestId := fmt.Sprint(response["RequestId"])
		cenList, err := jsonpath.Get("$.CenList", response)
		if err != nil || cenList == nil {
			return false, requestId, nil
		}
		items, ok := cenList.([]interface{})
		if !ok {
			return false, requestId, fmt.Errorf("unexpected CenList type %T", cenList)
		}
		for _, item := range items {
			m, ok := item.(map[string]interface{})
			if !ok || fmt.Sprint(m["CenId"]) != cenId {
				continue
			}
			regions, _ := m["RegionNoList"].([]interface{})
			for _, region := range regions {
				if fmt.Sprint(region) == regionId {
					return true, requestId, nil
				}
			}
			return false, requestId, nil
		}
		total, _ := strconv.Atoi(fmt.Sprint(response["TotalCount"]))
		if page*pageSize >= total {
			return false, requestId, nil
		}
	}
}

var AliCloudCloudFirewallVpcFirewallCenMap = map[string]string{}

func AliCloudCloudFirewallVpcFirewallCenBasicDependence(name, vswitchZoneId string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_regions" "current" {
  current = true
}

data "alicloud_account" "current" {
}

resource "alicloud_vpc" "foo" {
  vpc_name   = "${var.name}-foo"
  cidr_block = "192.168.0.0/16"
}
resource "alicloud_vpc" "bar" {
  vpc_name   = "${var.name}-bar"
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "foo" {
  vpc_id       = alicloud_vpc.foo.id
  cidr_block   = "192.168.10.0/24"
  zone_id      = "%s"
  vswitch_name = "${var.name}-foo"
}

resource "alicloud_vswitch" "bar" {
  vpc_id       = alicloud_vpc.bar.id
  cidr_block   = "172.16.10.0/24"
  zone_id      = "%s"
  vswitch_name = "${var.name}-bar"
}

resource "alicloud_cen_instance" "default" {
  cen_instance_name = var.name
  description       = var.name
}

resource "alicloud_cen_instance_attachment" "attach1" {
  instance_id = alicloud_cen_instance.default.id
  child_instance_id = alicloud_vpc.foo.id
  child_instance_type = "VPC"
  child_instance_region_id = data.alicloud_regions.current.ids.0
  child_instance_owner_id = data.alicloud_account.current.id
}
resource "alicloud_cen_instance_attachment" "attach2" {
  instance_id = alicloud_cen_instance.default.id
  child_instance_id = alicloud_vpc.bar.id
  child_instance_type = "VPC"
  child_instance_region_id = data.alicloud_regions.current.ids.0
  child_instance_owner_id = data.alicloud_account.current.id
}
`, name, vswitchZoneId, vswitchZoneId)
}

// AliCloudCloudFirewallVpcFirewallCenBasicConfig keeps the fixture attachments
// and vSwitches in the dependency graph of the firewall. Without the explicit
// edges Terraform detaches and deletes them in parallel with the firewall,
// which fails the CEN detach with IncorrectStatus.Vpc and makes
// DescribeVpcFirewallCenDetail answer -360126 (vswitch not found) while the
// delete is still polling.
func AliCloudCloudFirewallVpcFirewallCenBasicConfig(name, firewallName, status, vswitchZoneId string) string {
	return AliCloudCloudFirewallVpcFirewallCenBasicDependence(name, vswitchZoneId) + fmt.Sprintf(`

resource "alicloud_cloud_firewall_vpc_firewall_cen" "default" {
  vpc_firewall_name = "%s"
  cen_id            = alicloud_cen_instance_attachment.attach1.instance_id
  vpc_region        = data.alicloud_regions.current.ids.0
  status            = "%s"
  member_uid        = data.alicloud_account.current.id
  lang              = "zh"

  local_vpc {
    network_instance_id = alicloud_cen_instance_attachment.attach1.child_instance_id
  }

  depends_on = [
    alicloud_cen_instance_attachment.attach2,
    alicloud_vswitch.foo,
    alicloud_vswitch.bar,
  ]
}`, firewallName, status)
}

func AliCloudCloudFirewallVpcFirewallCenFirewallVpcConfig(name string, zones vpcFirewallCenZonePair) string {
	return AliCloudCloudFirewallVpcFirewallCenBasicDependence(name, zones.Primary) + fmt.Sprintf(`

resource "alicloud_cloud_firewall_vpc_firewall_cen" "default" {
  vpc_firewall_name            = "%s"
  cen_id                       = alicloud_cen_instance_attachment.attach1.instance_id
  vpc_region                   = data.alicloud_regions.current.ids.0
  status                       = "open"
  member_uid                   = data.alicloud_account.current.id
  lang                         = "zh"
  vswitch_id                   = alicloud_vswitch.foo.id
  firewall_vpc_zone_id         = "%s"
  firewall_vpc_standby_zone_id = "%s"
  firewall_vpc_cidr_block      = "10.220.0.0/16"
  firewall_vswitch_cidr_block  = "10.220.1.0/24"
  firewall_vswitch_zone_id     = "%s"

  local_vpc {
    network_instance_id = alicloud_cen_instance_attachment.attach1.child_instance_id
  }

  depends_on = [
    alicloud_cen_instance_attachment.attach2,
    alicloud_vswitch.bar,
  ]
}`, name, zones.Primary, zones.Standby, zones.Primary)
}

// AliCloudCloudFirewallVpcFirewallCenFirewallVpcSharedConfig adds a second VPC
// firewall in the same CEN and region with its own vSwitch and CIDRs and a distinct
// primary/standby zone pair. Its import steps compare vswitch_id through the second
// firewall's own ENI and narrowly ignore the other service-owned firewall VPC values.
func AliCloudCloudFirewallVpcFirewallCenFirewallVpcSharedConfig(name string, first, second vpcFirewallCenZonePair) string {
	return AliCloudCloudFirewallVpcFirewallCenFirewallVpcConfig(name, first) + fmt.Sprintf(`

resource "alicloud_cloud_firewall_vpc_firewall_cen" "second" {
  vpc_firewall_name            = "%s-second"
  cen_id                       = alicloud_cen_instance_attachment.attach1.instance_id
  vpc_region                   = data.alicloud_regions.current.ids.0
  status                       = "open"
  member_uid                   = data.alicloud_account.current.id
  lang                         = "zh"
  vswitch_id                   = alicloud_vswitch.bar.id
  firewall_vpc_zone_id         = "%s"
  firewall_vpc_standby_zone_id = "%s"
  firewall_vpc_cidr_block      = "10.221.0.0/16"
  firewall_vswitch_cidr_block  = "10.221.1.0/24"
  firewall_vswitch_zone_id     = "%s"

  local_vpc {
    network_instance_id = alicloud_cen_instance_attachment.attach2.child_instance_id
  }

  depends_on = [
    alicloud_cloud_firewall_vpc_firewall_cen.default,
  ]
}`, name, second.Primary, second.Standby, second.Primary)
}
