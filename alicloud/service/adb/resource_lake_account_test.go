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

// collection-order: bypass account_privileges.privileges -- pre-existing stock TypeList nested in the account_privileges TypeSet; schema byte-for-byte unchanged by this pure-move migration (verified against base 0f634b284), not added or changed by this PR.
// Test Adb LakeAccount. >>> Resource test cases, automatically generated.
// Case 湖仓账号测试用例 5218
func TestAccAliCloudAdbLakeAccount_basic5218(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_adb_lake_account.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAdbLakeAccountMap5218)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return adb.NewAdbServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAdbLakeAccount")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccadb%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbLakeAccountBasicDependence5218)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Shanghai})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_id":    "${alicloud_adb_db_cluster_lake_version.default.id}",
					"account_type":     "Super",
					"account_name":     "tf_account_name_supper",
					"account_password": "YourPassword123!",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_id": acctest.CHECKSET,
						"account_type":  "Super",
						"account_name":  "tf_account_name_supper",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"account_description": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"account_description": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"account_password": "YourPassword123!update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ram_user_list": []string{"${alicloud_ram_user.default.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ram_user_list.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"account_privileges": []map[string]interface{}{
						{
							"privilege_type": "Database",
							"privilege_object": []map[string]interface{}{
								{
									"database": "MYSQL",
								},
							},
							"privileges": []string{
								"select", "update"},
						},
						{
							"privilege_type": "Table",
							"privilege_object": []map[string]interface{}{
								{
									"database": "INFORMATION_SCHEMA",
									"table":    "ENGINES",
								},
							},
							"privileges": []string{
								"update"},
						},
						{
							"privilege_type": "Column",
							"privilege_object": []map[string]interface{}{
								{
									"database": "INFORMATION_SCHEMA",
									"table":    "COLUMNS",
									"column":   "PRIVILEGES",
								},
							},
							"privileges": []string{
								"update"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"account_privileges.#": "3",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"account_password"},
			},
		},
	})
}

func TestAccAliCloudAdbLakeAccount_basic5218_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_adb_lake_account.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAdbLakeAccountMap5218)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return adb.NewAdbServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAdbLakeAccount")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccadb%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbLakeAccountBasicDependence5218)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Shanghai})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_id":       "${alicloud_adb_db_cluster_lake_version.default.id}",
					"account_type":        "Super",
					"account_name":        "tf_account_name_supper",
					"account_password":    "YourPassword123!",
					"account_description": name,
					"ram_user_list":       []string{"${alicloud_ram_user.default.id}"},
					"account_privileges": []map[string]interface{}{
						{
							"privilege_type": "Database",
							"privilege_object": []map[string]interface{}{
								{
									"database": "MYSQL",
								},
							},
							"privileges": []string{
								"select", "update"},
						},
						{
							"privilege_type": "Table",
							"privilege_object": []map[string]interface{}{
								{
									"database": "INFORMATION_SCHEMA",
									"table":    "ENGINES",
								},
							},
							"privileges": []string{
								"update"},
						},
						{
							"privilege_type": "Column",
							"privilege_object": []map[string]interface{}{
								{
									"database": "INFORMATION_SCHEMA",
									"table":    "COLUMNS",
									"column":   "PRIVILEGES",
								},
							},
							"privileges": []string{
								"update"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_id":        acctest.CHECKSET,
						"account_type":         "Super",
						"account_name":         "tf_account_name_supper",
						"account_description":  name,
						"ram_user_list.#":      "1",
						"account_privileges.#": "3",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"account_password"},
			},
		},
	})
}

func TestAccAliCloudAdbLakeAccount_basic5220(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_adb_lake_account.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAdbLakeAccountMap5218)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return adb.NewAdbServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAdbLakeAccount")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccadb%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbLakeAccountBasicDependence5218)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Shanghai})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_id":    "${alicloud_adb_db_cluster_lake_version.default.id}",
					"account_type":     "Normal",
					"account_name":     "tf_account_name_normal",
					"account_password": "YourPassword123!",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_id": acctest.CHECKSET,
						"account_type":  "Normal",
						"account_name":  "tf_account_name_normal",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"account_description": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"account_description": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"account_password": "YourPassword123!update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ram_user_list": []string{"${alicloud_ram_user.default.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ram_user_list.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"account_privileges": []map[string]interface{}{
						{
							"privilege_type": "Database",
							"privilege_object": []map[string]interface{}{
								{
									"database": "MYSQL",
								},
							},
							"privileges": []string{
								"select", "update"},
						},
						{
							"privilege_type": "Table",
							"privilege_object": []map[string]interface{}{
								{
									"database": "INFORMATION_SCHEMA",
									"table":    "ENGINES",
								},
							},
							"privileges": []string{
								"update"},
						},
						{
							"privilege_type": "Column",
							"privilege_object": []map[string]interface{}{
								{
									"database": "INFORMATION_SCHEMA",
									"table":    "COLUMNS",
									"column":   "PRIVILEGES",
								},
							},
							"privileges": []string{
								"update"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"account_privileges.#": "3",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"account_password"},
			},
		},
	})
}

func TestAccAliCloudAdbLakeAccount_basic5220_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_adb_lake_account.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAdbLakeAccountMap5218)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return adb.NewAdbServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAdbLakeAccount")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccadb%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbLakeAccountBasicDependence5218)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Shanghai})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_id":       "${alicloud_adb_db_cluster_lake_version.default.id}",
					"account_type":        "Normal",
					"account_name":        "tf_account_name_normal",
					"account_password":    "YourPassword123!",
					"account_description": name,
					"ram_user_list":       []string{"${alicloud_ram_user.default.id}"},
					"account_privileges": []map[string]interface{}{
						{
							"privilege_type": "Database",
							"privilege_object": []map[string]interface{}{
								{
									"database": "MYSQL",
								},
							},
							"privileges": []string{
								"select", "update"},
						},
						{
							"privilege_type": "Table",
							"privilege_object": []map[string]interface{}{
								{
									"database": "INFORMATION_SCHEMA",
									"table":    "ENGINES",
								},
							},
							"privileges": []string{
								"update"},
						},
						{
							"privilege_type": "Column",
							"privilege_object": []map[string]interface{}{
								{
									"database": "INFORMATION_SCHEMA",
									"table":    "COLUMNS",
									"column":   "PRIVILEGES",
								},
							},
							"privileges": []string{
								"update"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_id":        acctest.CHECKSET,
						"account_type":         "Normal",
						"account_name":         "tf_account_name_normal",
						"account_description":  name,
						"ram_user_list.#":      "1",
						"account_privileges.#": "3",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"account_password"},
			},
		},
	})
}

var AliCloudAdbLakeAccountMap5218 = map[string]string{
	"status": acctest.CHECKSET,
}

func AliCloudAdbLakeAccountBasicDependence5218(name string) string {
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
	resource "alicloud_vpc" "default" {
		vpc_name   = var.name
		cidr_block = "172.16.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
		vpc_id     = alicloud_vpc.default.id
		cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 0)
		zone_id    = data.alicloud_adb_zones.default.ids.0
	}

	resource "alicloud_ram_user" "default" {
  		name = var.name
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
`, name)
}

// Test Adb LakeAccount. <<< Resource test cases, automatically generated.
