package polardb_test

import (
	"fmt"
	"log"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	polardb "github.com/aliyun/terraform-provider-alicloud/alicloud/service/polardb"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func init() {
	resource.AddTestSweepers("alicloud_polardb_global_database_network", &resource.Sweeper{
		Name: "alicloud_polardb_global_database_network",
		F:    testSweepPolarDBGlobalDatabaseNetwork,
	})
}

func testSweepPolarDBGlobalDatabaseNetwork(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	client := rawClient.(*client.AliyunClient)
	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}
	action := "DescribeGlobalDatabaseNetworks"
	request := make(map[string]interface{})
	request["PageSize"] = helper.PageSizeLarge
	request["PageNumber"] = 1
	var response map[string]interface{}
	PolarDBGlobalDatabaseNetworkIds := make([]string, 0)
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("polardb", "2017-08-01", action, nil, request, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_polardb_global_database_network", action, errs.AlibabaCloudSdkGoERROR)
		}
		resp, err := jsonpath.Get("$.Items", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.Items", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			skip := true
			item := v.(map[string]interface{})
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(fmt.Sprint(item["GDNDescription"])), strings.ToLower(prefix)) {
					skip = false
					break
				}
			}
			if skip {
				log.Printf("[INFO] Skipping PolarDBGlobalDatabaseNetwork Instance: %v", item["GDNDescription"])
				continue
			}
			PolarDBGlobalDatabaseNetworkIds = append(PolarDBGlobalDatabaseNetworkIds, fmt.Sprint(item["GDNId"]))
		}
		if len(result) < helper.PageSizeLarge {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}

	for _, id := range PolarDBGlobalDatabaseNetworkIds {
		log.Printf("[INFO] Deleting PolarDBGlobalDatabaseNetwork Instance: %s", id)
		deleteAction := "DeleteGlobalDatabaseNetwork"
		if err != nil {
			return errs.WrapError(err)
		}
		request = map[string]interface{}{
			"GDNId": id,
		}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(3*time.Minute, func() *retry.RetryError {
			_, err = client.RpcPost("polardb", "2017-08-01", deleteAction, nil, request, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		if err != nil {
			log.Printf("[ERROR] Failed to delete PolarDBGlobalDatabaseNetwork Instance (%s): %s", PolarDBGlobalDatabaseNetworkIds, err)
		}
	}
	return nil
}

func TestAccAliCloudPolarDBGlobalDatabaseNetwork_basic00(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_polardb_global_database_network.default"
	ra := acctest.ResourceAttrInit(resourceId, ResourceGlobalDatabaseNetworkMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return polardb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribePolarDBGlobalDatabaseNetwork")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sPolarDBGlobalDatabaseNetwork-name%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, ResourceGlobalDatabaseNetworkBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_id": "${alicloud_polardb_cluster.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_id": CHECKSET,
						"gdn_version":   CHECKSET,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "update-tf-testAcc",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "update-tf-testAcc",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudPolarDBGlobalDatabaseNetwork_complete(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_polardb_global_database_network.default"
	ra := acctest.ResourceAttrInit(resourceId, ResourceGlobalDatabaseNetworkMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return polardb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribePolarDBGlobalDatabaseNetwork")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sPolarDBGlobalDatabaseNetwork-name%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, ResourceGlobalDatabaseNetworkBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_id":             "${alicloud_polardb_cluster.default.id}",
					"description":               "tf-testAcc-complete",
					"gdn_version":               "1.0",
					"enable_global_domain_name": false,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_id":             CHECKSET,
						"description":               "tf-testAcc-complete",
						"gdn_version":               "1.0",
						"enable_global_domain_name": "false",
					}),
					testAccCheckPolarDBGlobalDatabaseNetworkGlobalDomainName(resourceId, false),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_global_domain_name": true,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_global_domain_name": "true",
					}),
					testAccCheckPolarDBGlobalDatabaseNetworkGlobalDomainName(resourceId, true),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_global_domain_name": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_global_domain_name": "true",
					}),
					testAccCheckPolarDBGlobalDatabaseNetworkGlobalDomainName(resourceId, true),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_global_domain_name": false,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_global_domain_name": "false",
					}),
					testAccCheckPolarDBGlobalDatabaseNetworkGlobalDomainName(resourceId, false),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "tf-testAcc",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "tf-testAcc",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "update-tf-testAcc",
					"gdn_version": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "update-tf-testAcc",
						"gdn_version": CHECKSET,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"gdn_version": "",
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("to not be an empty string"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"gdn_version": "1.0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"gdn_version": "1.0",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudPolarDBGlobalDatabaseNetwork_removeStandbyCluster(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_polardb_global_database_network.default"
	standbyResourceId := "alicloud_polardb_cluster.standby"
	ra := acctest.ResourceAttrInit(resourceId, ResourceGlobalDatabaseNetworkMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return polardb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribePolarDBGlobalDatabaseNetwork")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sPolarDBGlobalDatabaseNetwork-name%d", defaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, ResourceGlobalDatabaseNetworkRemoveStandbyDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_id": "${alicloud_polardb_cluster.default.id}",
					"description":   name,
					"gdn_version":   "1.0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_id": CHECKSET,
						"gdn_version":   "1.0",
					}),
					testAccCheckPolarDBGlobalDatabaseNetworkMemberState(resourceId, standbyResourceId, true, false),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"target_db_cluster_id", "force"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"target_db_cluster_id": "${data.alicloud_polardb_clusters.standby.ids[0]}",
					"force":                true,
					"timeouts":             []map[string]interface{}{{"update": "30m"}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"target_db_cluster_id": CHECKSET,
						"force":                "true",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "target_db_cluster_id", standbyResourceId, "id"),
					testAccCheckPolarDBGlobalDatabaseNetworkMemberState(resourceId, standbyResourceId, false, true),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"target_db_cluster_id", "force"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"target_db_cluster_id": acctest.REMOVEKEY,
					"force":                acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"target_db_cluster_id": acctest.REMOVEKEY,
						"force":                acctest.REMOVEKEY,
					}),
					testAccCheckPolarDBGlobalDatabaseNetworkNoPendingRemoval(resourceId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"target_db_cluster_id", "force"},
			},
		},
	})
}

func testAccCheckPolarDBGlobalDatabaseNetworkMemberState(resourceId, memberResourceId string, present bool, requireActive bool) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		member, ok := state.RootModule().Resources[memberResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", memberResourceId)
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		request := map[string]interface{}{"GDNId": rs.Primary.ID}
		response, err := client.RpcPost("polardb", "2017-08-01", "DescribeGlobalDatabaseNetwork", nil, request, false)
		logs.AddDebug("DescribeGlobalDatabaseNetwork", response, request)
		if err != nil {
			return err
		}
		if requireActive {
			if status := fmt.Sprint(response["GDNStatus"]); status != "active" {
				return fmt.Errorf("DescribeGlobalDatabaseNetwork GDNStatus=%q, want active", status)
			}
		}
		found := false
		if clusters, ok := response["DBClusters"].([]interface{}); ok {
			for _, item := range clusters {
				cluster, ok := item.(map[string]interface{})
				if ok && fmt.Sprint(cluster["DBClusterId"]) == member.Primary.ID {
					found = true
					break
				}
			}
		}
		if found != present {
			return fmt.Errorf("DescribeGlobalDatabaseNetwork member %s present=%t, want %t", member.Primary.ID, found, present)
		}
		return nil
	}
}

func testAccCheckPolarDBGlobalDatabaseNetworkNoPendingRemoval(resourceId string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if v := rs.Primary.Attributes["target_db_cluster_id"]; v != "" {
			return fmt.Errorf("target_db_cluster_id = %q after removal, want empty", v)
		}
		if v := rs.Primary.Attributes["force"]; v != "" && v != "false" {
			return fmt.Errorf("force = %q after removal, want false or unset", v)
		}
		return nil
	}
}

func testAccCheckPolarDBGlobalDatabaseNetworkGlobalDomainName(resourceId string, enabled bool) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		request := map[string]interface{}{"GDNId": rs.Primary.ID}
		response, err := client.RpcPost("polardb", "2017-08-01", "DescribeGlobalDatabaseNetwork", nil, request, false)
		logs.AddDebug("DescribeGlobalDatabaseNetwork", response, request)
		if err != nil {
			return err
		}
		domainName, _ := response["GlobalDomainName"].(string)
		actual := strings.TrimSpace(domainName) != ""
		if actual != enabled {
			return fmt.Errorf("DescribeGlobalDatabaseNetwork GlobalDomainName presence=%t, want %t", actual, enabled)
		}
		return nil
	}
}

var ResourceGlobalDatabaseNetworkMap = map[string]string{
	"status": CHECKSET,
}

func ResourceGlobalDatabaseNetworkBasicDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

data "alicloud_vpcs" "default" {
	name_regex = "^default-NODELETING$"
}

data "alicloud_polardb_zones" "default" {}

resource "alicloud_vpc" "default" {
	vpc_name = var.name
}

resource "alicloud_vswitch" "default" {
	zone_id = data.alicloud_polardb_zones.default.ids[length(data.alicloud_polardb_zones.default.ids)-1]
	vpc_id = alicloud_vpc.default.id
	cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 4)
}

resource "alicloud_polardb_cluster" "default" {
	db_type       = "MySQL"
	db_version    = "8.0"
	pay_type      = "PostPaid"
	db_node_class = "polar.mysql.x4.medium"
	vswitch_id        = alicloud_vswitch.default.id
	description       = "${var.name}"
	resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids[0]
}

`, name)
}

func ResourceGlobalDatabaseNetworkRemoveStandbyDependence(name string) string {
	return fmt.Sprintf(`
%s
variable "name" {
	default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

data "alicloud_polardb_clusters" "standby" {
	description_regex = "^${var.name}-standby$"
}

resource "alicloud_polardb_cluster" "default" {
	db_type           = "MySQL"
	db_version        = "8.0"
	pay_type          = "PostPaid"
	db_node_count     = 2
	db_node_class     = "polar.mysql.x4.large"
	vswitch_id        = local.vswitch_id
	description       = "${var.name}-primary"
	resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
}

resource "alicloud_polardb_cluster" "standby" {
	db_type           = "MySQL"
	db_version        = "8.0"
	pay_type          = "PostPaid"
	db_node_count     = 2
	db_node_class     = "polar.mysql.x4.large"
	vswitch_id        = local.vswitch_id
	creation_category = "Normal"
	clone_data_point  = "LATEST"
	creation_option   = "CreateGdnStandby"
	gdn_id            = alicloud_polardb_global_database_network.default.id
	description       = "${var.name}-standby"
}
`, PolarDBCommonTestCase, name)
}
