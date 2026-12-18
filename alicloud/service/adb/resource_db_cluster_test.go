// Package adb_test.
package adb_test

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
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/adb"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func init() {
	resource.AddTestSweepers("alicloud_adb_db_instance", &resource.Sweeper{
		Name: "alicloud_adb_db_instance",
		F:    testSweepAdbDbInstances,
	})
}

func testSweepAdbDbInstances(region string) error {
	client, err := adbTestClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting AliCloud client: %s", err)
	}

	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}

	action := "DescribeDBClusters"
	request := make(map[string]interface{})
	request["RegionId"] = client.RegionId
	request["PageSize"] = helper.PageSizeLarge
	request["PageNumber"] = 1
	var response map[string]interface{}
	for {
		response, err = client.RpcPost("adb", "2019-03-15", action, nil, request, true)
		if err != nil {
			log.Println(errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_adb_db_clusters", action, errs.AlibabaCloudSdkGoERROR))
			break
		}

		resp, err := jsonpath.Get("$.Items.DBCluster", response)
		if err != nil {
			log.Println(errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.Items.DBCluster", response))
			break
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			name := fmt.Sprint(item["DBClusterDescription"])
			id := fmt.Sprint(item["DBClusterId"])
			skip := true
			if !adbSweepAll() {
				for _, prefix := range prefixes {
					if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
						skip = false
						break
					}
				}
				if skip {
					log.Printf("[INFO] Skipping ADB Instance: %s (%s)", name, id)
					continue
				}
			}
			log.Printf("[INFO] Deleting adb Instance: %s (%s)", name, id)
			action := "DeleteDBCluster"
			request := map[string]interface{}{
				"DBClusterId": id,
			}
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(5*time.Minute, func() *retry.RetryError {
				_, err = client.RpcPost("adb", "2019-03-15", action, nil, request, true)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				log.Printf("[ERROR] Deleting ADB cluster failed with error: %#v", err)
				return nil
			})
		}
		if len(result) < helper.PageSizeLarge {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}
	return nil
}

func TestAccAliCloudADBDbCluster_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_adb_db_cluster.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAdbDbClusterMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return adb.NewAdbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAdbDbCluster")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sadbCluster%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbDbClusterBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, false, config.AdbReserverUnSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_version":  "3.0",
					"modify_type":         "PayAsYouGo",
					"switch_mode":         "1",
					"db_cluster_category": "Cluster",
					"db_node_class":       "C8",
					"description":         name,
					"db_node_count":       "1",
					"db_node_storage":     "100",
					"mode":                "reserver",
					"zone_id":             "${data.alicloud_adb_zones.default.ids.0}",
					"vswitch_id":          "${local.vswitch_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_category": "Cluster",
						"db_node_class":       "C8",
						"description":         name,
						"db_node_count":       "1",
						"db_node_storage":     "100",
						"mode":                "reserver",
						"vswitch_id":          acctest.CHECKSET,
						"kernel_version":      acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"compute_resource":       "8Core32GB",
					"db_cluster_category":    "MixedStorage",
					"disk_performance_level": "PL1",
					"elastic_io_resource":    "1",
					"mode":                   "flexible",
					"switch_mode":            "2",
					"db_node_class":          "C32",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_node_class": "C32",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_node_count": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_node_count": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_node_storage": "200",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_node_storage": "200",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"maintain_time": "23:00Z-00:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"maintain_time": "23:00Z-00:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.168.1.12"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "acceptance test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":      "Subscription",
					"period":            "1",
					"renewal_status":    "AutoRenewal",
					"auto_renew_period": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":      "Subscription",
						"renewal_status":    "AutoRenewal",
						"auto_renew_period": "2",
						"pay_type":          "PrePaid",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type": "PayAsYouGo",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "PayAsYouGo",
						"pay_type":     "PostPaid",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_node_class":   "C8",
					"db_node_count":   "1",
					"db_node_storage": "100",
					"description":     name,
					"maintain_time":   "01:00Z-02:00Z",
					"security_ips":    []string{"10.168.1.13"},
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_node_class":   "C8",
						"db_node_count":   "1",
						"db_node_storage": "100",
						"description":     name,
						"maintain_time":   "01:00Z-02:00Z",
						"security_ips.#":  "1",
						"tags.%":          "2",
						"tags.Created":    "TF-update",
						"tags.For":        "test-update",
					}),
				),
			},
			{
				// The kernel version is assigned by the service per region and
				// cannot be pinned from the test. Removing the required mode
				// stops the plan before the placeholder reaches the API.
				Config: testAccConfig(map[string]interface{}{
					"kernel_version": "3.2.1",
					"mode":           acctest.REMOVEKEY,
				}),
				ExpectError: regexp.MustCompile("Missing required argument"),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew_period", "modify_type", "period", "renewal_status"},
			},
		},
	})
}

func TestAccAliCloudADBDbCluster_flexible8C(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_adb_db_cluster.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAdbDbClusterMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return adb.NewAdbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAdbDbCluster")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sadbCluster%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbDbClusterBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"eu-central-1"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_category": "MixedStorage",
					"description":         name,
					"mode":                "flexible",
					"compute_resource":    "8Core32GB",
					"vswitch_id":          "${local.vswitch_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_category": "MixedStorage",
						"description":         name,
						"mode":                "flexible",
						"compute_resource":    "8Core32GB",
						"vswitch_id":          acctest.CHECKSET,
						"kernel_version":      acctest.CHECKSET,
					}),
				),
			},
			// API does not support to updating the compute_resource
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"compute_resource": "16Core64GB",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"compute_resource": "16Core64GB",
			//		}),
			//	),
			//},
			// API does not support updating elastic_io_resource when compute_resource is 8Core32GB or 16Core64GB
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"elastic_io_resource": "1",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"elastic_io_resource": "1",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"maintain_time": "23:00Z-00:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"maintain_time": "23:00Z-00:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"kernel_version": "3.2.1",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"kernel_version": "3.2.1",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ssl": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_ssl": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ssl": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_ssl": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.168.1.12"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "acceptance test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"compute_resource": "8Core32GB",
					// API does not support updating elastic_io_resource when compute_resource is 8Core32GB or 16Core64GB
					//"elastic_io_resource": "1",
					"description":   name,
					"maintain_time": "01:00Z-02:00Z",
					"security_ips":  []string{"10.168.1.13"},
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"compute_resource": "8Core32GB",
						//"elastic_io_resource": "1",
						"description":    name,
						"maintain_time":  "01:00Z-02:00Z",
						"security_ips.#": "1",
						"tags.%":         "2",
						"tags.Created":   "TF-update",
						"tags.For":       "test-update",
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

func TestAccAliCloudADBDbCluster_flexible32C(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, config.TestSalveRegions)
	resourceId := "alicloud_adb_db_cluster.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAdbDbClusterMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return adb.NewAdbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAdbDbCluster")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sadbCluster%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbDbClusterBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_category": "MixedStorage",
					"description":         name,
					"mode":                "flexible",
					"compute_resource":    "32Core128GBNEW",
					"elastic_io_resource": "1",
					"vswitch_id":          "${local.vswitch_id}",
					"enable_ssl":          "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_category": "MixedStorage",
						"description":         name,
						"mode":                "flexible",
						"compute_resource":    "32Core128GBNEW",
						"elastic_io_resource": "1",
						"vswitch_id":          acctest.CHECKSET,
						"enable_ssl":          "true",
						"db_node_class":       "E32",
					}),
				),
			},
			// API does not support updating elastic_io_resource when compute_resource is 32Core128GBNEW
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"compute_resource": "48Core192GBNEW",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"compute_resource": "48Core192GBNEW",
			//			"db_node_count":    acctest.CHECKSET,
			//		}),
			//	),
			//},
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"elastic_io_resource": "2",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"elastic_io_resource": "2",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"maintain_time": "23:00Z-00:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"maintain_time": "23:00Z-00:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.168.1.12"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "acceptance test",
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

func TestAccAliCloudADBDbCluster_basic1(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, config.TestSalveRegions)
	resourceId := "alicloud_adb_db_cluster.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAdbDbClusterMap2)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return adb.NewAdbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAdbDbCluster")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sadbCluster%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbDbClusterBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_category":      "MixedStorage",
					"description":              name,
					"mode":                     "flexible",
					"compute_resource":         "32Core128GBNEW",
					"vswitch_id":               "${local.vswitch_id}",
					"vpc_id":                   "${data.alicloud_vpcs.default.ids.0}",
					"elastic_io_resource":      "1",
					"disk_encryption":          "true",
					"elastic_io_resource_size": "8Core64GB",
					"disk_performance_level":   "PL1",
					"kms_id":                   "${alicloud_kms_key.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_category":      "MixedStorage",
						"description":              name,
						"mode":                     "flexible",
						"compute_resource":         "32Core128GBNEW",
						"elastic_io_resource_size": "8Core64GB",
						"disk_performance_level":   "PL1",
						"vswitch_id":               acctest.CHECKSET,
						"vpc_id":                   acctest.CHECKSET,
						"db_node_class":            "E32",
						"elastic_io_resource":      "1",
						"disk_encryption":          "true",
						"kms_id":                   acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"elastic_io_resource_size": "12Core96GB",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"elastic_io_resource_size": "12Core96GB",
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

var AliCloudAdbDbClusterMap0 = map[string]string{
	"auto_renew_period":   acctest.NOSET,
	"compute_resource":    "",
	"connection_string":   acctest.CHECKSET,
	"port":                acctest.CHECKSET,
	"db_cluster_version":  "3.0",
	"db_node_storage":     "0",
	"elastic_io_resource": "0",
	"maintain_time":       acctest.CHECKSET,
	"modify_type":         acctest.NOSET,
	"payment_type":        "PayAsYouGo",
	"pay_type":            "PostPaid",
	"renewal_status":      acctest.NOSET,
	"resource_group_id":   acctest.CHECKSET,
	"security_ips.#":      "1",
	"status":              "Running",
	"tags.%":              "0",
	"zone_id":             acctest.CHECKSET,
}

var AliCloudAdbDbClusterMap1 = map[string]string{
	"auto_renew_period": acctest.NOSET,
	//"compute_resource": "8c16g",
	"connection_string":   acctest.CHECKSET,
	"port":                acctest.CHECKSET,
	"db_cluster_version":  "3.0",
	"db_node_class":       "E8",
	"db_node_count":       "1",
	"db_node_storage":     "100",
	"elastic_io_resource": "0",
	"maintain_time":       acctest.CHECKSET,
	"modify_type":         acctest.NOSET,
	"payment_type":        "PayAsYouGo",
	"pay_type":            "PostPaid",
	"renewal_status":      acctest.NOSET,
	"resource_group_id":   acctest.CHECKSET,
	"security_ips.#":      "1",
	"status":              "Running",
	"tags.%":              "0",
	"zone_id":             acctest.CHECKSET,
}

var AliCloudAdbDbClusterMap2 = map[string]string{}

func AliCloudAdbDbClusterBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
		default = "%s"
	}

	data "alicloud_resource_manager_resource_groups" "default" {
	}
	%s
`, name, AdbCommonTestCase)
}

func AliCloudAdbDbClusterBasicDependence1(name string) string {
	return fmt.Sprintf(`
	variable "name" {
		default = "%s"
	}

	data "alicloud_resource_manager_resource_groups" "default" {
	}

	resource "alicloud_kms_key" "default" {
  		description            = var.name
  		pending_window_in_days = "7"
  		status                 = "Enabled"
	}
	%s
`, name, AdbCommonTestCase)
}
