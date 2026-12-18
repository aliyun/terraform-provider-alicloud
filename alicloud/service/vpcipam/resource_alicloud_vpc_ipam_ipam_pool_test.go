package vpcipam_test

import (
	"fmt"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/vpcipam"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
)

func init() {
	resource.AddTestSweepers("alicloud_vpc_ipam_ipam_pool", &resource.Sweeper{
		Name: "alicloud_vpc_ipam_ipam_pool",
		F:    testSweepVpcIpamIpamPool,
		Dependencies: []string{
			"alicloud_vpc_ipam_ipam_pool_cidr",
		},
	})
}

func testSweepVpcIpamIpamPool(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	client := rawClient.(*client.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
		"tf_test",
		"tf-test",
		"tfacc",
		"testAcc",
		"default",
	}

	ipamPoolIds := make([]string, 0)
	action := "ListIpamPools"
	var response map[string]interface{}
	request := map[string]interface{}{
		"MaxResults": helper.PageSizeLarge,
		"RegionId":   client.RegionId,
	}
	for {
		response, err = client.RpcPost("VpcIpam", "2023-02-28", action, nil, request, true)
		if err != nil {
			log.Printf("[ERROR] Failed to retrieve VPC IPAM Pool in service list: %s", err)
			return nil
		}
		resp, err := jsonpath.Get("$.IpamPools", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.IpamPools", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			skip := true
			item := v.(map[string]interface{})
			if !sweep.SweepAll() {
				// Get pool name, handle nil case
				poolName := ""
				if item["IpamPoolName"] != nil {
					poolName = fmt.Sprint(item["IpamPoolName"])
				}
				// Skip if name is empty or doesn't match prefix
				if poolName == "" {
					log.Printf("[INFO] Skipping VPC IPAM Pool with empty name: (%v)", item["IpamPoolId"])
					continue
				}
				for _, prefix := range prefixes {
					if strings.HasPrefix(strings.ToLower(poolName), strings.ToLower(prefix)) {
						skip = false
						break
					}
				}
				if skip {
					log.Printf("[INFO] Skipping VPC IPAM Pool: %v (%v)", poolName, item["IpamPoolId"])
					continue
				}
			}
			ipamPoolIds = append(ipamPoolIds, fmt.Sprint(item["IpamPoolId"]))
		}
		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}

	for _, id := range ipamPoolIds {
		log.Printf("[INFO] Deleting VPC IPAM Pool: (%s)", id)
		action := "DeleteIpamPool"
		request := map[string]interface{}{
			"IpamPoolId": id,
			"RegionId":   client.RegionId,
		}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(time.Minute*10, func() *retry.RetryError {
			response, err = client.RpcPost("VpcIpam", "2023-02-28", action, nil, request, false)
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
			log.Printf("[ERROR] Failed to delete VPC IPAM Pool (%s): %v", id, err)
			continue
		}
	}
	return nil
}

// Case test_public_ipv6_ipam_pool 8026
func TestAccAliCloudVpcIpamIpamPool_basic8026(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_ipam_ipam_pool.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpcIpamIpamPoolMap8026)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpcipam.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeVpcIpamIpamPool")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1, 999)
	name := fmt.Sprintf("tfacc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpcIpamIpamPoolBasicDependence8026)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"ipam_scope_id":                "${alicloud_vpc_ipam_ipam.defaultIpam.public_default_scope_id}",
					"ipam_pool_description":        "This is my ipam pool.",
					"ipam_pool_name":               name,
					"ip_version":                   "IPv6",
					"allocation_default_cidr_mask": "56",
					"allocation_min_cidr_mask":     "50",
					"allocation_max_cidr_mask":     "120",
					"pool_region_id":               "cn-hangzhou",
					"auto_import":                  "true",
					"resource_group_id":            "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"ipv6_isp":                     "BGP",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipam_scope_id":                acctest.CHECKSET,
						"ipam_pool_description":        "This is my ipam pool.",
						"ipam_pool_name":               name,
						"ip_version":                   "IPv6",
						"allocation_default_cidr_mask": "56",
						"allocation_min_cidr_mask":     "50",
						"allocation_max_cidr_mask":     "120",
						"pool_region_id":               "cn-hangzhou",
						"auto_import":                  "true",
						"resource_group_id":            acctest.CHECKSET,
						"ipv6_isp":                     "BGP",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"allocation_min_cidr_mask": "9",
					"allocation_max_cidr_mask": "128",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"allocation_min_cidr_mask": "9",
						"allocation_max_cidr_mask": "128",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"clear_allocation_default_cidr_mask"},
			},
		},
	})
}

var AlicloudVpcIpamIpamPoolMap8026 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"region_id":   acctest.CHECKSET,
}

func AlicloudVpcIpamIpamPoolBasicDependence8026(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc_ipam_ipam" "defaultIpam" {
  operating_region_list = ["cn-hangzhou"]
  ipam_name             = "defaultIpam"
}


`, name)
}

// Case test_parent_ipam_pool 10807
func TestAccAliCloudVpcIpamIpamPool_basic10807(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_ipam_ipam_pool.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpcIpamIpamPoolMap10807)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpcipam.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeVpcIpamIpamPool")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccvpcipam%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpcIpamIpamPoolBasicDependence10807)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"ipam_scope_id":       "${alicloud_vpc_ipam_ipam.defaultIpam.private_default_scope_id}",
					"pool_region_id":      "${alicloud_vpc_ipam_ipam_pool.parentIpamPool.pool_region_id}",
					"ipam_pool_name":      name,
					"source_ipam_pool_id": "${alicloud_vpc_ipam_ipam_pool.parentIpamPool.id}",
					"ip_version":          "IPv4",
					"resource_group_id":   "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipam_scope_id":       acctest.CHECKSET,
						"pool_region_id":      acctest.CHECKSET,
						"ipam_pool_name":      name,
						"source_ipam_pool_id": acctest.CHECKSET,
						"ip_version":          "IPv4",
						"resource_group_id":   acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"clear_allocation_default_cidr_mask"},
			},
		},
	})
}

var AlicloudVpcIpamIpamPoolMap10807 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"region_id":   acctest.CHECKSET,
}

func AlicloudVpcIpamIpamPoolBasicDependence10807(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc_ipam_ipam" "defaultIpam" {
  operating_region_list = ["cn-hangzhou"]
}

resource "alicloud_vpc_ipam_ipam_pool" "parentIpamPool" {
  ipam_scope_id  = alicloud_vpc_ipam_ipam.defaultIpam.private_default_scope_id
  pool_region_id = "cn-hangzhou"
}


`, name)
}

// Case test_ipam_pool 10806
func TestAccAliCloudVpcIpamIpamPool_basic10806(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_ipam_ipam_pool.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpcIpamIpamPoolMap10806)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpcipam.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeVpcIpamIpamPool")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1, 999)
	name := fmt.Sprintf("tfacc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpcIpamIpamPoolBasicDependence10806)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"ipam_scope_id":                "${alicloud_vpc_ipam_ipam.defaultIpam.private_default_scope_id}",
					"ipam_pool_description":        "This is my ipam pool.",
					"ipam_pool_name":               name,
					"ip_version":                   "IPv4",
					"allocation_default_cidr_mask": "20",
					"allocation_min_cidr_mask":     "16",
					"allocation_max_cidr_mask":     "24",
					"pool_region_id":               "cn-hangzhou",
					"auto_import":                  "true",
					"resource_group_id":            "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipam_scope_id":                acctest.CHECKSET,
						"ipam_pool_description":        "This is my ipam pool.",
						"ipam_pool_name":               name,
						"ip_version":                   "IPv4",
						"allocation_default_cidr_mask": "20",
						"allocation_min_cidr_mask":     "16",
						"allocation_max_cidr_mask":     "24",
						"pool_region_id":               "cn-hangzhou",
						"auto_import":                  "true",
						"resource_group_id":            acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipam_pool_description":              "This is my new ipam pool description.",
					"ipam_pool_name":                     name + "_update",
					"allocation_default_cidr_mask":       "24",
					"allocation_min_cidr_mask":           "12",
					"allocation_max_cidr_mask":           "26",
					"auto_import":                        "false",
					"resource_group_id":                  "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"clear_allocation_default_cidr_mask": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipam_pool_description":              "This is my new ipam pool description.",
						"ipam_pool_name":                     name + "_update",
						"allocation_default_cidr_mask":       "24",
						"allocation_min_cidr_mask":           "12",
						"allocation_max_cidr_mask":           "26",
						"auto_import":                        "false",
						"resource_group_id":                  acctest.CHECKSET,
						"clear_allocation_default_cidr_mask": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"clear_allocation_default_cidr_mask"},
			},
		},
	})
}

var AlicloudVpcIpamIpamPoolMap10806 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"region_id":   acctest.CHECKSET,
}

func AlicloudVpcIpamIpamPoolBasicDependence10806(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc_ipam_ipam" "defaultIpam" {
  operating_region_list = ["cn-hangzhou"]
  ipam_name             = "defaultIpam"
}


`, name)
}

// Case test_public_ipv6_ipam_pool_副本 11457
func TestAccAliCloudVpcIpamIpamPool_basic11457(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_ipam_ipam_pool.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpcIpamIpamPoolMap11457)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpcipam.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeVpcIpamIpamPool")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1, 999)
	name := fmt.Sprintf("tfacc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpcIpamIpamPoolBasicDependence11457)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"ipam_scope_id":                "${alicloud_vpc_ipam_ipam.defaultIpam.public_default_scope_id}",
					"ipam_pool_description":        "This is my ipam pool.",
					"ipam_pool_name":               name,
					"ip_version":                   "IPv6",
					"allocation_default_cidr_mask": "56",
					"allocation_min_cidr_mask":     "50",
					"allocation_max_cidr_mask":     "120",
					"pool_region_id":               "cn-hangzhou",
					"auto_import":                  "true",
					"resource_group_id":            "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"ipv6_isp":                     "BGP",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipam_scope_id":                acctest.CHECKSET,
						"ipam_pool_description":        "This is my ipam pool.",
						"ipam_pool_name":               name,
						"ip_version":                   "IPv6",
						"allocation_default_cidr_mask": "56",
						"allocation_min_cidr_mask":     "50",
						"allocation_max_cidr_mask":     "120",
						"pool_region_id":               "cn-hangzhou",
						"auto_import":                  "true",
						"resource_group_id":            acctest.CHECKSET,
						"ipv6_isp":                     "BGP",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"allocation_min_cidr_mask": "9",
					"allocation_max_cidr_mask": "128",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"allocation_min_cidr_mask": "9",
						"allocation_max_cidr_mask": "128",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"clear_allocation_default_cidr_mask"},
			},
		},
	})
}

var AlicloudVpcIpamIpamPoolMap11457 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"region_id":   acctest.CHECKSET,
}

func AlicloudVpcIpamIpamPoolBasicDependence11457(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc_ipam_ipam" "defaultIpam" {
  operating_region_list = ["cn-hangzhou"]
  ipam_name             = "defaultIpam"
}


`, name)
}
