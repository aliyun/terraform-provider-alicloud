// Package adb_test.
package adb_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/adb"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudAdbResourceGroup_basic0(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, config.TestSalveRegions)
	resourceId := "alicloud_adb_resource_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAdbResourceGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return adb.NewAdbServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAdbResourceGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tftestaccAdbResourceGroup%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbResourceGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_id": "${alicloud_adb_db_cluster.default.id}",
					"group_name":    name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_id": acctest.CHECKSET,
						"group_name":    acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"group_type": "batch",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_type": "batch",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"node_num": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"node_num": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"users": []string{"${alicloud_adb_account.default.account_name}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"users.#": "1",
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

func TestAccAliCloudAdbResourceGroup_basic0_twin(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, config.TestSalveRegions)
	resourceId := "alicloud_adb_resource_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAdbResourceGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return adb.NewAdbServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAdbResourceGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-AdbResourceGroup%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbResourceGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_id": "${alicloud_adb_db_cluster.default.id}",
					"group_name":    name,
					"group_type":    "batch",
					"node_num":      "1",
					"users":         []string{"${alicloud_adb_account.default.account_name}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_id": acctest.CHECKSET,
						"group_name":    acctest.CHECKSET,
						"group_type":    "batch",
						"node_num":      "1",
						"users.#":       "1",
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

func TestAccAliCloudAdbResourceGroup_basic1(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, []config.Region{config.Shanghai})
	resourceId := "alicloud_adb_resource_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAdbResourceGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return adb.NewAdbServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAdbResourceGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("TFADBRG%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbResourceGroupBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_id":        "${alicloud_adb_lake_account.default.db_cluster_id}",
					"group_name":           name,
					"min_compute_resource": "16ACU",
					"max_compute_resource": "16ACU",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_id":        acctest.CHECKSET,
						"group_name":           acctest.CHECKSET,
						"min_compute_resource": "16ACU",
						"max_compute_resource": "16ACU",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"max_compute_resource": "128ACU",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_compute_resource": "128ACU",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"min_compute_resource": "128ACU",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"min_compute_resource": "128ACU",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cluster_mode":          "AutoScale",
					"cluster_size_resource": "16ACU",
					"max_cluster_count":     "2",
					"min_cluster_count":     "1",
					"min_compute_resource":  acctest.REMOVEKEY,
					"max_compute_resource":  acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cluster_mode":          "AutoScale",
						"cluster_size_resource": "16ACU",
						"max_cluster_count":     "2",
						"min_cluster_count":     "1",
						"min_compute_resource":  acctest.CHECKSET,
						"max_compute_resource":  acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cluster_size_resource": "32ACU",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cluster_size_resource": "32ACU",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"max_cluster_count": "6",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_cluster_count": "6",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"min_cluster_count": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"min_cluster_count": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"users": []string{"${alicloud_adb_lake_account.default.account_name}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"users.#": "1",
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

func TestAccAliCloudAdbResourceGroup_basic1_twin(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, []config.Region{config.Shanghai})
	resourceId := "alicloud_adb_resource_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAdbResourceGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return adb.NewAdbServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAdbResourceGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("TFADBRG%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbResourceGroupBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_id":        "${alicloud_adb_lake_account.default.db_cluster_id}",
					"group_name":           name,
					"group_type":           "job",
					"cluster_mode":         "Disable",
					"min_compute_resource": "16ACU",
					"max_compute_resource": "16ACU",
					"users":                []string{"${alicloud_adb_lake_account.default.account_name}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_id":        acctest.CHECKSET,
						"group_name":           acctest.CHECKSET,
						"group_type":           "job",
						"cluster_mode":         "Disable",
						"min_compute_resource": "16ACU",
						"max_compute_resource": "16ACU",
						"users.#":              "1",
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

func TestAccAliCloudAdbResourceGroup_basic2(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, []config.Region{config.Shanghai})
	resourceId := "alicloud_adb_resource_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAdbResourceGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return adb.NewAdbServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAdbResourceGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("TFADBRG%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbResourceGroupBasicDependence2)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_id":         "${alicloud_adb_lake_account.default.db_cluster_id}",
					"group_name":            name,
					"cluster_mode":          "AutoScale",
					"cluster_size_resource": "16ACU",
					"max_cluster_count":     "2",
					"min_cluster_count":     "1",
					"engine":                "SparkWarehouse",
					"engine_params": map[string]interface{}{
						"\"spark.adb.version\"":      "3.5",
						"\"spark.app.log.rootPath\"": "oss://" + "${alicloud_oss_bucket.default.id}" + "/",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_id":         acctest.CHECKSET,
						"group_name":            acctest.CHECKSET,
						"cluster_mode":          "AutoScale",
						"cluster_size_resource": "16ACU",
						"max_cluster_count":     "2",
						"min_cluster_count":     "1",
						"engine":                "SparkWarehouse",
						"engine_params.%":       "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cluster_size_resource": "36ACU",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cluster_size_resource": "36ACU",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"max_cluster_count": "6",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_cluster_count": "6",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"min_cluster_count": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"min_cluster_count": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"engine_params": map[string]interface{}{
						"\"spark.adb.version\"":                 "3.5",
						"\"spark.app.log.rootPath\"":            "oss://" + "${alicloud_oss_bucket.default.id}" + "/",
						"\"spark.driver.memoryOverheadFactor\"": "0.5",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine_params.%": "3",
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

func TestAccAliCloudAdbResourceGroup_basic2_twin(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, []config.Region{config.Shanghai})
	resourceId := "alicloud_adb_resource_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAdbResourceGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return adb.NewAdbServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAdbResourceGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("TFADBRG%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbResourceGroupBasicDependence2)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_id":         "${alicloud_adb_lake_account.default.db_cluster_id}",
					"group_name":            name,
					"group_type":            "interactive",
					"cluster_mode":          "AutoScale",
					"cluster_size_resource": "16ACU",
					"max_cluster_count":     "2",
					"min_cluster_count":     "1",
					"engine":                "SparkWarehouse",
					"engine_params": map[string]interface{}{
						"\"spark.adb.version\"":      "3.5",
						"\"spark.app.log.rootPath\"": "oss://" + "${alicloud_oss_bucket.default.id}" + "/",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_id":         acctest.CHECKSET,
						"group_name":            name,
						"group_type":            "interactive",
						"cluster_mode":          "AutoScale",
						"cluster_size_resource": "16ACU",
						"max_cluster_count":     "2",
						"min_cluster_count":     "1",
						"engine":                "SparkWarehouse",
						"engine_params.%":       "2",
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

var AliCloudAdbResourceGroupMap0 = map[string]string{
	"group_type": acctest.CHECKSET,
	"status":     acctest.CHECKSET,
}

func AliCloudAdbResourceGroupBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_adb_zones" "default" {
	}
	
	data "alicloud_vpcs" "default" {
  		name_regex = "^default-NODELETING$"
	}
	
	data "alicloud_vswitches" "default" {
  		vpc_id  = data.alicloud_vpcs.default.ids.0
  		zone_id = data.alicloud_adb_zones.default.ids.0
	}
	
	resource "alicloud_adb_db_cluster" "default" {
  		compute_resource    = "32Core128GBNEW"
  		db_cluster_category = "MixedStorage"
  		description         = var.name
  		elastic_io_resource = 1
  		mode                = "flexible"
  		payment_type        = "PayAsYouGo"
  		vpc_id              = data.alicloud_vpcs.default.ids.0
  		vswitch_id          = data.alicloud_vswitches.default.ids.0
  		zone_id             = data.alicloud_adb_zones.default.zones.0.id
	}
	
	resource "alicloud_adb_account" "default" {
  		db_cluster_id    = alicloud_adb_db_cluster.default.id
  		account_name     = "tf_account_name"
  		account_password = "YourPassword123!"
	}
`, name)
}

func AliCloudAdbResourceGroupBasicDependence1(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_adb_zones" "default" {
	}

	# Test-exclusive network, same rationale as
	# AliCloudAdbDbClusterLakeVersionBasicDependence0: the shared ACC/test
	# accounts do not always carry the "default-NODELETING" VPC, which left
	# data.alicloud_vswitches.default.ids an empty list and broke every test
	# step at plan time. The VPC and vswitch are owned by the test itself and
	# are destroyed by the acceptance-test framework together with the cluster.
	# The "alicloud_oss_buckets" data lookup used to live here as well: some
	# test accounts deny oss:ListBuckets (403 AccessDenied), which aborted the
	# plan even for cases that never reference a bucket, and on the accounts
	# where it worked buckets.0 was a cross-region one that broke the basic2
	# Spark log path. Only the basic2 cases need a bucket — they use
	# AliCloudAdbResourceGroupBasicDependence2, which creates one in the test
	# region.
	resource "alicloud_vpc" "default" {
		vpc_name   = var.name
		cidr_block = "172.16.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
		vpc_id     = alicloud_vpc.default.id
		cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 0)
		zone_id    = data.alicloud_adb_zones.default.ids.0
	}

	resource "alicloud_adb_db_cluster_lake_version" "default" {
  		db_cluster_version                 = "5.0"
  		vpc_id                             = alicloud_vpc.default.id
  		vswitch_id                         = alicloud_vswitch.default.id
  		zone_id                            = data.alicloud_adb_zones.default.ids.0
  		compute_resource                   = "128ACU"
  		storage_resource                   = "0ACU"
  		payment_type                       = "PayAsYouGo"
  		enable_default_resource_group      = false
  		routing_controller_node_size       = "4"
  		routing_controller_node_count_paid = 2
	}
	
	resource "alicloud_adb_lake_account" "default" {
  		db_cluster_id    = alicloud_adb_db_cluster_lake_version.default.id
		account_type     = "Super"
  		account_name     = "tf_account_name"
  		account_password = "YourPassword123!"
	}
`, name)
}

func AliCloudAdbResourceGroupBasicDependence2(name string) string {
	// basic2/basic2_twin write Spark application logs to spark.app.log.rootPath.
	// ADB requires the log bucket to be in the same region as the cluster;
	// the account-global alicloud_oss_buckets lookup picked whichever bucket
	// sorts first (a cross-region one on the ACC accounts) and the
	// SparkWarehouse group then failed product-side, so create a dedicated
	// bucket in the test region instead.
	return AliCloudAdbResourceGroupBasicDependence1(name) + `
	resource "alicloud_oss_bucket" "default" {
		# Spark logs written under spark.app.log.rootPath would otherwise
		# keep the bucket non-empty and fail the destroy phase.
		force_destroy = true
	}
`
}
