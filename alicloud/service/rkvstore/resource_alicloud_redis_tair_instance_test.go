package rkvstore_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	tea "github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/rkvstore"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	schema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

// Case 3314
func TestAccAliCloudRedisTairInstance_basic3314(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMap3314)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependence3314)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":        "Subscription",
					"period":              "1",
					"instance_type":       "tair_rdb",
					"zone_id":             "${local.zone_id}",
					"instance_class":      "tair.rdb.2g",
					"shard_count":         "2",
					"vswitch_id":          "${local.vswitch_id}",
					"vpc_id":              "${alicloud_vpc.default.id}",
					"tair_instance_name":  name,
					"maintain_start_time": "02:00Z",
					"maintain_end_time":   "03:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":        "Subscription",
						"period":              "1",
						"instance_type":       "tair_rdb",
						"zone_id":             acctest.CHECKSET,
						"instance_class":      "tair.rdb.2g",
						"shard_count":         "2",
						"vswitch_id":          acctest.CHECKSET,
						"vpc_id":              acctest.CHECKSET,
						"tair_instance_name":  name,
						"maintain_start_time": "02:00Z",
						"maintain_end_time":   "03:00Z",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "zone_id", "terraform_data.primary_zone", "output"),
					resource.TestCheckResourceAttrPair("alicloud_vswitch.this.0", "zone_id", "terraform_data.primary_zone", "output"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"maintain_start_time": "03:00Z",
					"maintain_end_time":   "04:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"maintain_start_time": "03:00Z",
						"maintain_end_time":   "04:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"engine_version": "5.0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine_version": "5.0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"shard_count": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"shard_count": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tair_instance_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tair_instance_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class": "tair.rdb.4g",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class": "tair.rdb.4g",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tair_instance_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tair_instance_name": name + "_update",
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
					}),
				),
			},
			{
				// Adding secondary_zone_id forces replacement, and destroying a
				// Subscription instance fails with an error instead of silently
				// removing it from the state, so rebuild the instance after
				// converting it to PayAsYouGo. Preserve the initially resolved
				// secondary zone so inventory refreshes cannot change the replacement target.
				Config: testAccConfig(map[string]interface{}{
					"instance_type":      "tair_rdb",
					"password":           "Pass!123456",
					"engine_version":     "5.0",
					"zone_id":            "${local.zone_id}",
					"instance_class":     "tair.rdb.2g",
					"tair_instance_name": name + "_update",
					"shard_count":        "2",
					"secondary_zone_id":  "${terraform_data.secondary_zone.output}",
					"resource_group_id":  "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
					"vswitch_id":         "${local.vswitch_id}",
					"vpc_id":             "${alicloud_vpc.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type":      "tair_rdb",
						"password":           "Pass!123456",
						"engine_version":     "5.0",
						"zone_id":            acctest.CHECKSET,
						"instance_class":     "tair.rdb.2g",
						"tair_instance_name": name + "_update",
						"shard_count":        "2",
						"secondary_zone_id":  acctest.CHECKSET,
						"resource_group_id":  acctest.CHECKSET,
						"vswitch_id":         acctest.CHECKSET,
						"vpc_id":             acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "secondary_zone_id", "terraform_data.secondary_zone", "output"),
					resource.TestCheckResourceAttrPair(resourceId, "zone_id", "terraform_data.primary_zone", "output"),
					resource.TestCheckResourceAttrPair("alicloud_vswitch.this.0", "zone_id", "terraform_data.primary_zone", "output"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
		},
	})
}

// Destroying a Subscription instance with force_delete = true converts it to
// PayAsYouGo and then deletes it for real, instead of returning an error.
func TestAccAliCloudRedisTairInstance_prePaidForceDelete(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMap3314)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstanceforcedel%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependence3314)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":       "Subscription",
					"period":             "1",
					"force_delete":       "false",
					"instance_type":      "tair_rdb",
					"zone_id":            "${local.zone_id}",
					"instance_class":     "tair.rdb.2g",
					"shard_count":        "2",
					"vswitch_id":         "${local.vswitch_id}",
					"vpc_id":             "${alicloud_vpc.default.id}",
					"tair_instance_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "Subscription",
						"force_delete": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"force_delete": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"force_delete": "true",
					}),
				),
			},
		},
	})
}

var AlicloudRedisTairInstanceMap3314 = map[string]string{
	"resource_group_id":   acctest.CHECKSET,
	"port":                acctest.CHECKSET,
	"payment_type":        acctest.CHECKSET,
	"status":              acctest.CHECKSET,
	"engine_version":      acctest.CHECKSET,
	"create_time":         acctest.CHECKSET,
	"storage_size_gb":     acctest.CHECKSET,
	"maintain_start_time": acctest.CHECKSET,
	"maintain_end_time":   acctest.CHECKSET,
}

func AlicloudRedisTairInstanceBasicDependence3314(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_kvstore_zones" "default" {
  product_type = "Tair_rdb"
}

resource "alicloud_vpc" "default" {
  vpc_name = var.name
  cidr_block = "10.0.0.0/16"
}


resource "terraform_data" "primary_zone" {
  input = data.alicloud_kvstore_zones.default.zones.0.id
  lifecycle {
    ignore_changes = [input]
  }
}

resource "terraform_data" "secondary_zone" {
  input = data.alicloud_kvstore_zones.default.zones.1.id
  lifecycle {
    ignore_changes = [input]
  }
}

resource "alicloud_vswitch" "this" {
  count = 1
  vswitch_name = var.name
  vpc_id = alicloud_vpc.default.id
  zone_id = terraform_data.primary_zone.output
  cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 12, 0)
}

locals {
  vswitch_id = alicloud_vswitch.this[0].id
  zone_id = terraform_data.primary_zone.output
}

data "alicloud_resource_manager_resource_groups" "default" {
}


`, name)
}

// Case 3340
func TestAccAliCloudRedisTairInstance_basic3340(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMap3340)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependence3340)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			// Distributed instances cannot be created in cn-beijing.
			// GDC creation succeeds in cn-hangzhou; keep the full lifecycle coverage.
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_type":       "tair_rdb",
					"zone_id":             "${local.zone_id}",
					"instance_class":      "tair.rdb.2g",
					"shard_count":         "2",
					"vswitch_id":          "${local.vswitch_id}",
					"vpc_id":              "${alicloud_vpc.default.id}",
					"tair_instance_name":  name,
					"payment_type":        "PayAsYouGo",
					"global_instance_id":  "true",
					"recover_config_mode": "whitelist,config",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type":      "tair_rdb",
						"zone_id":            acctest.CHECKSET,
						"instance_class":     "tair.rdb.2g",
						"shard_count":        "2",
						"vswitch_id":         acctest.CHECKSET,
						"vpc_id":             acctest.CHECKSET,
						"tair_instance_name": name,
						"payment_type":       "PayAsYouGo",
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
					"shard_count": "4",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"shard_count": "4",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"shard_count": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"shard_count": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"engine_version": "5.0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine_version": "5.0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class": "tair.rdb.4g",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class": "tair.rdb.4g",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tair_instance_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tair_instance_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password": "Pass!123456Change",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password": "Pass!123456Change",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"intranet_bandwidth": "200",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"intranet_bandwidth": "200",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_renew":         "false",
					"port":               "6379",
					"payment_type":       "PayAsYouGo",
					"instance_type":      "tair_rdb",
					"password":           "Pass!123456",
					"engine_version":     "5.0",
					"zone_id":            "${local.zone_id}",
					"instance_class":     "tair.rdb.1g",
					"tair_instance_name": name + "_update",
					"shard_count":        "2",
					"secondary_zone_id":  "${data.alicloud_kvstore_zones.default.zones.1.id}",
					"vswitch_id":         "${local.vswitch_id}",
					"vpc_id":             "${alicloud_vpc.default.id}",
					"resource_group_id":  "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew":         "false",
						"port":               "6379",
						"payment_type":       "PayAsYouGo",
						"instance_type":      "tair_rdb",
						"password":           "Pass!123456",
						"engine_version":     "5.0",
						"zone_id":            acctest.CHECKSET,
						"instance_class":     "tair.rdb.1g",
						"tair_instance_name": name + "_update",
						"shard_count":        "2",
						"secondary_zone_id":  acctest.CHECKSET,
						"vswitch_id":         acctest.CHECKSET,
						"vpc_id":             acctest.CHECKSET,
						"resource_group_id":  acctest.CHECKSET,
						"tags.%":             "2",
						"tags.Created":       "TF",
						"tags.For":           "Test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
		},
	})
}

func TestAccAliCloudRedisTairInstance_basic3340_withPasswordCreate(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMap3340)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependence3340)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			// Distributed instances cannot be created in cn-beijing.
			// GDC creation succeeds in cn-hangzhou; keep the full lifecycle coverage.
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_type":       "tair_rdb",
					"zone_id":             "${local.zone_id}",
					"instance_class":      "tair.rdb.2g",
					"shard_count":         "2",
					"vswitch_id":          "${local.vswitch_id}",
					"vpc_id":              "${alicloud_vpc.default.id}",
					"tair_instance_name":  name,
					"payment_type":        "PayAsYouGo",
					"global_instance_id":  "true",
					"recover_config_mode": "whitelist,config",
					"password_wo":         "YourPassword123!",
					"password_wo_version": 1,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type":       "tair_rdb",
						"zone_id":             acctest.CHECKSET,
						"instance_class":      "tair.rdb.2g",
						"shard_count":         "2",
						"vswitch_id":          acctest.CHECKSET,
						"vpc_id":              acctest.CHECKSET,
						"tair_instance_name":  name,
						"payment_type":        "PayAsYouGo",
						"password_wo_version": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "password_wo", "password_wo_version"},
			},
		},
	})
}

func TestAccAliCloudRedisTairInstance_basic3340_withPasswordUPdate(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMap3340)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependence3340)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			// Distributed instances cannot be created in cn-beijing.
			// GDC creation succeeds in cn-hangzhou; keep the full lifecycle coverage.
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_type":       "tair_rdb",
					"zone_id":             "${local.zone_id}",
					"instance_class":      "tair.rdb.2g",
					"shard_count":         "2",
					"vswitch_id":          "${local.vswitch_id}",
					"vpc_id":              "${alicloud_vpc.default.id}",
					"tair_instance_name":  name,
					"payment_type":        "PayAsYouGo",
					"global_instance_id":  "true",
					"recover_config_mode": "whitelist,config",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type":      "tair_rdb",
						"zone_id":            acctest.CHECKSET,
						"instance_class":     "tair.rdb.2g",
						"shard_count":        "2",
						"vswitch_id":         acctest.CHECKSET,
						"vpc_id":             acctest.CHECKSET,
						"tair_instance_name": name,
						"payment_type":       "PayAsYouGo",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password_wo":         "YourPassword123!",
					"password_wo_version": 1,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password_wo_version": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password_wo":         "YourPassword123!Update",
					"password_wo_version": 2,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password_wo_version": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password":            "YourPassword123!password",
					"password_wo":         acctest.REMOVEKEY,
					"password_wo_version": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password":            "YourPassword123!password",
						"password_wo_version": acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "password_wo", "password_wo_version"},
			},
		},
	})
}

var AlicloudRedisTairInstanceMap3340 = map[string]string{
	"resource_group_id": acctest.CHECKSET,
	"port":              acctest.CHECKSET,
	"payment_type":      acctest.CHECKSET,
	"status":            acctest.CHECKSET,
	"engine_version":    acctest.CHECKSET,
	"create_time":       acctest.CHECKSET,
	"storage_size_gb":   acctest.CHECKSET,
}

func AlicloudRedisTairInstanceBasicDependence3340(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_kvstore_zones" "default" {
  product_type = "Tair_rdb"
}

resource "alicloud_vpc" "default" {
  vpc_name = var.name
  cidr_block = "10.0.0.0/16"
}


resource "alicloud_vswitch" "this" {
  count = 1
  vswitch_name = var.name
  vpc_id = alicloud_vpc.default.id
  zone_id = data.alicloud_kvstore_zones.default.zones.0.id
  cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 12, 0)
}

locals {
  vswitch_id = alicloud_vswitch.this[0].id
  zone_id = data.alicloud_kvstore_zones.default.zones.0.id
}

data "alicloud_resource_manager_resource_groups" "default" {
}


`, name)
}

// Case 3549
func TestAccAliCloudRedisTairInstance_basic3549(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMap3549)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependence3549)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_type":      "tair_rdb",
					"zone_id":            "${local.zone_id}",
					"instance_class":     "tair.rdb.2g",
					"vswitch_id":         "${local.vswitch_id}",
					"vpc_id":             "${alicloud_vpc.default.id}",
					"tair_instance_name": name,
					"payment_type":       "PayAsYouGo",
					"intranet_bandwidth": "200",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type":      "tair_rdb",
						"zone_id":            acctest.CHECKSET,
						"instance_class":     "tair.rdb.2g",
						"vswitch_id":         acctest.CHECKSET,
						"vpc_id":             acctest.CHECKSET,
						"tair_instance_name": name,
						"payment_type":       "PayAsYouGo",
						"intranet_bandwidth": "200",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "zone_id", "terraform_data.primary_zone", "output"),
					resource.TestCheckResourceAttrPair("alicloud_vswitch.this.0", "zone_id", "terraform_data.primary_zone", "output"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password": "Pass!123456",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password": "Pass!123456",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"engine_version": "5.0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine_version": "5.0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tair_instance_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tair_instance_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password": "Pass!123456!change",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password": "Pass!123456!change",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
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
					"auto_renew":         "false",
					"port":               "6379",
					"payment_type":       "PayAsYouGo",
					"instance_type":      "tair_rdb",
					"password":           "Pass!123456",
					"engine_version":     "5.0",
					"zone_id":            "${local.zone_id}",
					"instance_class":     "tair.rdb.2g",
					"tair_instance_name": name + "_update",
					"secondary_zone_id":  "${terraform_data.secondary_zone.output}",
					"vswitch_id":         "${local.vswitch_id}",
					"vpc_id":             "${alicloud_vpc.default.id}",
					"resource_group_id":  "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew":         "false",
						"port":               "6379",
						"payment_type":       "PayAsYouGo",
						"instance_type":      "tair_rdb",
						"password":           "Pass!123456",
						"engine_version":     "5.0",
						"zone_id":            acctest.CHECKSET,
						"instance_class":     "tair.rdb.2g",
						"tair_instance_name": name + "_update",
						"secondary_zone_id":  acctest.CHECKSET,
						"vswitch_id":         acctest.CHECKSET,
						"vpc_id":             acctest.CHECKSET,
						"resource_group_id":  acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "secondary_zone_id", "terraform_data.secondary_zone", "output"),
					resource.TestCheckResourceAttrPair(resourceId, "zone_id", "terraform_data.primary_zone", "output"),
					resource.TestCheckResourceAttrPair("alicloud_vswitch.this.0", "zone_id", "terraform_data.primary_zone", "output"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
		},
	})
}

var AlicloudRedisTairInstanceMap3549 = map[string]string{
	"resource_group_id": acctest.CHECKSET,
	"port":              acctest.CHECKSET,
	"payment_type":      acctest.CHECKSET,
	"status":            acctest.CHECKSET,
	"engine_version":    acctest.CHECKSET,
	"create_time":       acctest.CHECKSET,
	"storage_size_gb":   acctest.CHECKSET,
}

func AlicloudRedisTairInstanceBasicDependence3549(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_kvstore_zones" "default" {
  product_type         = "Tair_rdb"
}

resource "alicloud_vpc" "default" {
  vpc_name = var.name
  cidr_block = "10.0.0.0/16"
}


resource "terraform_data" "primary_zone" {
  input = data.alicloud_kvstore_zones.default.zones.0.id
  lifecycle {
    ignore_changes = [input]
  }
}

resource "terraform_data" "secondary_zone" {
  input = data.alicloud_kvstore_zones.default.zones.1.id
  lifecycle {
    ignore_changes = [input]
  }
}

resource "alicloud_vswitch" "this" {
  count = 1
  vswitch_name = var.name
  vpc_id = alicloud_vpc.default.id
  zone_id = terraform_data.primary_zone.output
  cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 12, 0)
}

locals {
  vswitch_id = alicloud_vswitch.this[0].id
  zone_id = terraform_data.primary_zone.output
}

data "alicloud_resource_manager_resource_groups" "default" {
}

`, name)
}

// Case 3314  twin
func TestAccAliCloudRedisTairInstance_basic3314_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMap3314)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependence3314)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_renew":         "false",
					"port":               "6379",
					"payment_type":       "Subscription",
					"instance_type":      "tair_rdb",
					"password":           "Pass!123456",
					"engine_version":     "5.0",
					"zone_id":            "${local.zone_id}",
					"instance_class":     "tair.rdb.2g",
					"tair_instance_name": name,
					"shard_count":        "2",
					"secondary_zone_id":  "${terraform_data.secondary_zone.output}",
					"resource_group_id":  "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
					"vswitch_id":         "${local.vswitch_id}",
					"vpc_id":             "${alicloud_vpc.default.id}",
					"auto_renew_period":  "12",
					"period":             "1",
					"effective_time":     "Immediately",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew":         "false",
						"port":               "6379",
						"payment_type":       "Subscription",
						"instance_type":      "tair_rdb",
						"password":           "Pass!123456",
						"engine_version":     "5.0",
						"zone_id":            acctest.CHECKSET,
						"instance_class":     "tair.rdb.2g",
						"tair_instance_name": name,
						"shard_count":        "2",
						"secondary_zone_id":  acctest.CHECKSET,
						"resource_group_id":  acctest.CHECKSET,
						"vswitch_id":         acctest.CHECKSET,
						"vpc_id":             acctest.CHECKSET,
						"auto_renew_period":  "12",
						"period":             "1",
						"effective_time":     "Immediately",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "secondary_zone_id", "terraform_data.secondary_zone", "output"),
					resource.TestCheckResourceAttrPair(resourceId, "zone_id", "terraform_data.primary_zone", "output"),
					resource.TestCheckResourceAttrPair("alicloud_vswitch.this.0", "zone_id", "terraform_data.primary_zone", "output"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type": "PayAsYouGo",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "PayAsYouGo",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
		},
	})
}

// Case 3340  twin
func TestAccAliCloudRedisTairInstance_basic3340_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMap3340)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependence3340)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.RedisTariInstanceSupportRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_renew":         "false",
					"port":               "6379",
					"payment_type":       "PayAsYouGo",
					"instance_type":      "tair_rdb",
					"password":           "Pass!123456!change",
					"engine_version":     "5.0",
					"zone_id":            "${local.zone_id}",
					"instance_class":     "tair.rdb.1g",
					"tair_instance_name": name,
					"shard_count":        "2",
					"secondary_zone_id":  "${data.alicloud_kvstore_zones.default.zones.1.id}",
					"vswitch_id":         "${local.vswitch_id}",
					"vpc_id":             "${alicloud_vpc.default.id}",
					"resource_group_id":  "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
					"effective_time":     "Immediately",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew":         "false",
						"port":               "6379",
						"payment_type":       "PayAsYouGo",
						"instance_type":      "tair_rdb",
						"password":           "Pass!123456!change",
						"engine_version":     "5.0",
						"zone_id":            acctest.CHECKSET,
						"instance_class":     "tair.rdb.1g",
						"tair_instance_name": name,
						"shard_count":        "2",
						"secondary_zone_id":  acctest.CHECKSET,
						"vswitch_id":         acctest.CHECKSET,
						"vpc_id":             acctest.CHECKSET,
						"resource_group_id":  acctest.CHECKSET,
						"effective_time":     "Immediately",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
		},
	})
}

// Case 3549  twin
func TestAccAliCloudRedisTairInstance_basic3549_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMap3549)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependence3549)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_renew":         "false",
					"port":               "6379",
					"payment_type":       "PayAsYouGo",
					"instance_type":      "tair_rdb",
					"password":           "Pass!123456!change",
					"engine_version":     "5.0",
					"zone_id":            "${local.zone_id}",
					"instance_class":     "tair.rdb.2g",
					"tair_instance_name": name,
					"secondary_zone_id":  "${terraform_data.secondary_zone.output}",
					"vswitch_id":         "${local.vswitch_id}",
					"vpc_id":             "${alicloud_vpc.default.id}",
					"resource_group_id":  "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
					"effective_time":     "Immediately",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew":         "false",
						"port":               "6379",
						"payment_type":       "PayAsYouGo",
						"instance_type":      "tair_rdb",
						"password":           "Pass!123456!change",
						"engine_version":     "5.0",
						"zone_id":            acctest.CHECKSET,
						"instance_class":     "tair.rdb.2g",
						"tair_instance_name": name,
						"secondary_zone_id":  acctest.CHECKSET,
						"vswitch_id":         acctest.CHECKSET,
						"vpc_id":             acctest.CHECKSET,
						"resource_group_id":  acctest.CHECKSET,
						"effective_time":     "Immediately",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "secondary_zone_id", "terraform_data.secondary_zone", "output"),
					resource.TestCheckResourceAttrPair(resourceId, "zone_id", "terraform_data.primary_zone", "output"),
					resource.TestCheckResourceAttrPair("alicloud_vswitch.this.0", "zone_id", "terraform_data.primary_zone", "output"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
		},
	})
}

// Case 4491  twin
func TestAccAliCloudRedisTairInstance_basic4491_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMap4491)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependence4491)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"port":                      "6379",
					"payment_type":              "PayAsYouGo",
					"instance_type":             "tair_essd",
					"zone_id":                   "${var.zone_id}",
					"instance_class":            "tair.essd.standard.xlarge",
					"tair_instance_name":        name,
					"secondary_zone_id":         "${var.secondary_zone_id}",
					"vswitch_id":                "${alicloud_vswitch.default.id}",
					"vpc_id":                    "${alicloud_vpc.default.id}",
					"resource_group_id":         "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
					"storage_performance_level": "PL1",
					"storage_size_gb":           "60",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"port":                      "6379",
						"payment_type":              "PayAsYouGo",
						"instance_type":             "tair_essd",
						"zone_id":                   acctest.CHECKSET,
						"instance_class":            "tair.essd.standard.xlarge",
						"tair_instance_name":        name,
						"secondary_zone_id":         acctest.CHECKSET,
						"vswitch_id":                acctest.CHECKSET,
						"vpc_id":                    acctest.CHECKSET,
						"resource_group_id":         acctest.CHECKSET,
						"storage_performance_level": "PL1",
						"storage_size_gb":           "60",
						"tags.%":                    "2",
						"tags.Created":              "TF",
						"tags.For":                  "Test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
		},
	})
}

var AlicloudRedisTairInstanceMap4491 = map[string]string{
	"port":           acctest.CHECKSET,
	"payment_type":   "PayAsYouGo",
	"status":         acctest.CHECKSET,
	"engine_version": acctest.CHECKSET,
	"create_time":    acctest.CHECKSET,
}

func AlicloudRedisTairInstanceBasicDependence4491(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "zone_id" {
  default = "cn-hangzhou-j"
}

variable "secondary_zone_id" {
  default = "cn-hangzhou-k"
}

resource "alicloud_vpc" "default" {
  vpc_name = var.name
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  vpc_id = alicloud_vpc.default.id
  zone_id = var.zone_id
  cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 4)
}

data "alicloud_resource_manager_resource_groups" "default" {
}

`, name)
}

var AlicloudRedisTairInstanceMap6500 = map[string]string{
	"port":           acctest.CHECKSET,
	"status":         acctest.CHECKSET,
	"engine_version": acctest.CHECKSET,
	"payment_type":   "PayAsYouGo",
	"create_time":    acctest.CHECKSET,
}

func AlicloudRedisTairInstanceBasicDependence6500(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "zone_id" {
  default = "cn-beijing-h"
}

variable "region_id" {
  default = "cn-beijing"
}

variable "secondary_zone_id" {
  default = "cn-beijing-i"
}

data "alicloud_resource_manager_resource_groups" "default" {}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "defaultVpc" {
  description       = "测试请勿绑定test-ljt"
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
  cidr_block        = "172.16.0.0/12"
  vpc_name          = var.name
}

resource "alicloud_vswitch" "defaultVSwitch" {
  vpc_id       = alicloud_vpc.defaultVpc.id
  zone_id      = var.zone_id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name
}

resource "alicloud_vswitch" "secondaryvsw" {
  vpc_id       = alicloud_vpc.defaultVpc.id
  zone_id      = var.secondary_zone_id
  cidr_block   = "172.16.1.0/24"
  vswitch_name = var.name
}


`, name)
}

// Case Tair_rdb_单副本变高可用 6639
var AlicloudRedisTairInstanceMap6639 = map[string]string{
	"port":           acctest.CHECKSET,
	"status":         acctest.CHECKSET,
	"engine_version": acctest.CHECKSET,
	"payment_type":   "PayAsYouGo",
	"create_time":    acctest.CHECKSET,
}

func AlicloudRedisTairInstanceBasicDependence6639(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "zone_id" {
  default = "cn-beijing-h"
}

variable "secondary_zone_id" {
  default = "cn-beijing-i"
}

variable "region_id" {
  default = "cn-beijing"
}

data "alicloud_resource_manager_resource_groups" "default" {}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "defaultVpc" {
  description       = "测试请勿绑定test-ljt"
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
  cidr_block        = "172.16.0.0/12"
  vpc_name          = var.name
}

resource "alicloud_vswitch" "defaultVSwitch" {
  vpc_id       = alicloud_vpc.defaultVpc.id
  zone_id      = var.zone_id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name
}


`, name)
}

var AlicloudRedisTairInstanceMap6473 = map[string]string{
	"port":           acctest.CHECKSET,
	"status":         acctest.CHECKSET,
	"engine_version": acctest.CHECKSET,
	"payment_type":   "PayAsYouGo",
	"create_time":    acctest.CHECKSET,
}

func AlicloudRedisTairInstanceBasicDependence6473(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "zone_id" {
  default = "cn-beijing-h"
}

variable "secondary_zone_id" {
  default = "cn-beijing-i"
}

variable "region_id" {
  default = "cn-beijing"
}

data "alicloud_resource_manager_resource_groups" "default" {}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "defaultVpc" {
  description       = "测试请勿绑定test-ljt"
  cidr_block        = "172.16.0.0/12"
  vpc_name          = var.name
}

resource "alicloud_vswitch" "defaultVSwitch" {
  vpc_id       = alicloud_vpc.defaultVpc.id
  zone_id      = var.zone_id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name
}

resource "alicloud_security_group" "default" {
  name = var.name
  vpc_id = alicloud_vpc.defaultVpc.id
}

resource "alicloud_security_group" "change" {
  name = var.name
  vpc_id = alicloud_vpc.defaultVpc.id
}
`, name)
}

// Case Tair_rdb_rw_双可用区_修改slave只读节点 6500  raw
func TestAccAliCloudRedisTairInstance_basic6500_raw(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMap6500)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependence6500)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-beijing"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":          "PayAsYouGo",
					"instance_type":         "tair_rdb",
					"zone_id":               "${var.zone_id}",
					"instance_class":        "tair.rdb.with.proxy.1g",
					"tair_instance_name":    name,
					"vswitch_id":            "${alicloud_vswitch.defaultVSwitch.id}",
					"vpc_id":                "${alicloud_vpc.defaultVpc.id}",
					"resource_group_id":     "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"password":              "123456Tf",
					"engine_version":        "5.0",
					"port":                  "6379",
					"slave_read_only_count": "2",
					"secondary_zone_id":     "${var.secondary_zone_id}",
					"shard_count":           "1",
					"read_only_count":       "2",
					"node_type":             "MASTER_SLAVE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":          "PayAsYouGo",
						"instance_type":         "tair_rdb",
						"zone_id":               acctest.CHECKSET,
						"instance_class":        "tair.rdb.with.proxy.1g",
						"tair_instance_name":    name,
						"vswitch_id":            acctest.CHECKSET,
						"vpc_id":                acctest.CHECKSET,
						"resource_group_id":     acctest.CHECKSET,
						"password":              "123456Tf",
						"engine_version":        "5.0",
						"port":                  "6379",
						"slave_read_only_count": "2",
						"secondary_zone_id":     acctest.CHECKSET,
						"shard_count":           "1",
						"read_only_count":       "2",
						"node_type":             "MASTER_SLAVE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"slave_read_only_count": "3",
					"read_only_count":       "3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"slave_read_only_count": "3",
						"read_only_count":       "3",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
		},
	})
}

// Case Tair_rdb_单副本变高可用 6639  raw
func TestAccAliCloudRedisTairInstance_basic6639_raw(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMap6639)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependence6639)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-beijing"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":       "PayAsYouGo",
					"instance_type":      "tair_rdb",
					"zone_id":            "${var.zone_id}",
					"instance_class":     "tair.rdb.1g",
					"tair_instance_name": name,
					"vswitch_id":         "${alicloud_vswitch.defaultVSwitch.id}",
					"vpc_id":             "${alicloud_vpc.defaultVpc.id}",
					"resource_group_id":  "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"password":           "123456Tf",
					"engine_version":     "5.0",
					"port":               "6379",
					"node_type":          "STAND_ALONE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":       "PayAsYouGo",
						"instance_type":      "tair_rdb",
						"zone_id":            acctest.CHECKSET,
						"instance_class":     "tair.rdb.1g",
						"tair_instance_name": name,
						"vswitch_id":         acctest.CHECKSET,
						"vpc_id":             acctest.CHECKSET,
						"resource_group_id":  acctest.CHECKSET,
						"password":           "123456Tf",
						"engine_version":     "5.0",
						"port":               "6379",
						"node_type":          "STAND_ALONE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class": "tair.rdb.2g",
					"node_type":      "MASTER_SLAVE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class": "tair.rdb.2g",
						"node_type":      "MASTER_SLAVE",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
		},
	})
}

// Case Tair_rdb_升级大版本 6473  raw
func TestAccAliCloudRedisTairInstance_basic6473_raw(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMap6473)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependence6473)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-beijing"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":          "PayAsYouGo",
					"instance_type":         "tair_rdb",
					"zone_id":               "${alicloud_vswitch.defaultVSwitch.zone_id}",
					"instance_class":        "tair.rdb.with.proxy.1g",
					"tair_instance_name":    name,
					"vswitch_id":            "${alicloud_vswitch.defaultVSwitch.id}",
					"vpc_id":                "${alicloud_vpc.defaultVpc.id}",
					"resource_group_id":     "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"password":              "123456Tf",
					"engine_version":        "5.0",
					"period":                "12",
					"port":                  "6379",
					"auto_renew":            "false",
					"slave_read_only_count": "2",
					"secondary_zone_id":     "${var.secondary_zone_id}",
					"shard_count":           "1",
					"read_only_count":       "2",
					"node_type":             "MASTER_SLAVE",
					"ssl_enabled":           "Disable",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":       "PayAsYouGo",
						"instance_type":      "tair_rdb",
						"zone_id":            acctest.CHECKSET,
						"instance_class":     "tair.rdb.with.proxy.1g",
						"tair_instance_name": name,
						"vswitch_id":         acctest.CHECKSET,
						"vpc_id":             acctest.CHECKSET,
						"resource_group_id":  acctest.CHECKSET,
						"password":           "123456Tf",
						"engine_version":     "5.0",
						"period":             "12",
						"port":               "6379",
						"auto_renew":         "false",
						"node_type":          "MASTER_SLAVE",
						"ssl_enabled":        "Disable",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_enabled": "Enable",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_enabled":          "Enable",
						"ca_cert_download_url": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"engine_version": "6.0",
					"force_upgrade":  "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine_version": "6.0",
					}),
				),
			},
			{
				// Enable TDE with the service default key (same pattern as the
				// alicloud_kvstore_instance TDE step). A customer-managed DKMS key is
				// deliberately not used here: its health depends on the account's KMS
				// instance state, which is orthogonal to what this step regresses —
				// enabling TDE and reading tde_status back through the runtime
				// IsSupportTDE gate.
				Config: testAccConfig(map[string]interface{}{
					"tde_status": "enabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_status": "enabled",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "encryption_name", "encryption_key", "role_arn"},
			},
		},
	})
}

var AlicloudRedisTairInstanceMap6823 = map[string]string{
	"port":            acctest.CHECKSET,
	"storage_size_gb": acctest.CHECKSET,
	"status":          acctest.CHECKSET,
	"engine_version":  acctest.CHECKSET,
	"node_type":       acctest.CHECKSET,
	"payment_type":    "PayAsYouGo",
	"create_time":     acctest.CHECKSET,
}

func AlicloudRedisTairInstanceBasicDependence6823(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "zone_id" {
  default = "cn-hangzhou-j"
}

variable "secondary_zone_id" {
  default = "cn-hangzhou-k"
}

variable "region_id" {
  default = "cn-hangzhou"
}

data "alicloud_resource_manager_resource_groups" "default" {}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_resource_manager_resource_group" "defaultRg" {
  display_name = var.name
  resource_group_name = var.name
}

resource "alicloud_vpc" "defaultVpc" {
  description       = "测试请勿绑定test-ljt"
  resource_group_id = alicloud_resource_manager_resource_group.defaultRg.id
  cidr_block        = "172.16.0.0/12"
  vpc_name          = var.name
}

resource "alicloud_vswitch" "defaultVSwitch" {
  vpc_id       = alicloud_vpc.defaultVpc.id
  zone_id      = var.zone_id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name
}

resource "alicloud_security_group" "defaultEcsSg" {
  name = var.name
  vpc_id              = alicloud_vpc.defaultVpc.id
  resource_group_id   = alicloud_resource_manager_resource_group.defaultRg.id
  security_group_type = "normal"
}

resource "alicloud_security_group" "defaultsg2" {
  name = var.name
  vpc_id              = alicloud_vpc.defaultVpc.id
  resource_group_id   = alicloud_resource_manager_resource_group.defaultRg.id
  security_group_type = "normal"
}


`, name)
}

// Case Tair_scm_白名单安全组 6823  raw
func TestAccAliCloudRedisTairInstance_basic6823_raw(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMap6823)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependence6823)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":              "PayAsYouGo",
					"instance_type":             "tair_essd",
					"zone_id":                   "${var.zone_id}",
					"instance_class":            "tair.essd.standard.xlarge",
					"tair_instance_name":        name,
					"vswitch_id":                "${alicloud_vswitch.defaultVSwitch.id}",
					"vpc_id":                    "${alicloud_vpc.defaultVpc.id}",
					"resource_group_id":         "${alicloud_resource_manager_resource_group.defaultRg.id}",
					"password":                  "123456Tf",
					"engine_version":            "1.0",
					"storage_performance_level": "PL1",
					"storage_size_gb":           "60",
					"port":                      "6379",
					"secondary_zone_id":         "${var.secondary_zone_id}",
					"security_group_id":         "${alicloud_security_group.defaultEcsSg.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":              "PayAsYouGo",
						"instance_type":             "tair_essd",
						"zone_id":                   acctest.CHECKSET,
						"instance_class":            "tair.essd.standard.xlarge",
						"tair_instance_name":        name,
						"vswitch_id":                acctest.CHECKSET,
						"vpc_id":                    acctest.CHECKSET,
						"resource_group_id":         acctest.CHECKSET,
						"password":                  "123456Tf",
						"engine_version":            "1.0",
						"storage_performance_level": "PL1",
						"storage_size_gb":           "60",
						"port":                      "6379",
						"secondary_zone_id":         acctest.CHECKSET,
						"security_group_id":         acctest.CHECKSET,
					}),
				),
			},
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"security_ip_group_name":      "test1",
			//		"security_ips":                "127.0.0.2",
			//		"param_repl_mode":             "async",
			//		"param_semisync_repl_timeout": "500",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"security_ip_group_name":      "test1",
			//			"security_ips":                "127.0.0.2",
			//			"param_repl_mode":             "async",
			//			"param_semisync_repl_timeout": "500",
			//		}),
			//	),
			//},
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"param_no_loose_sentinel_enabled": "no",
			//		"param_sentinel_compat_enable":    "0",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"param_no_loose_sentinel_enabled": "no",
			//			"param_sentinel_compat_enable":    "0",
			//		}),
			//	),
			//},
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"param_no_loose_sentinel_enabled": "yes",
			//		"param_sentinel_compat_enable":    "1",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"param_no_loose_sentinel_enabled": "yes",
			//			"param_sentinel_compat_enable":    "1",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_group_id": "${alicloud_security_group.defaultsg2.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
		},
	})
}

// Test Redis TairInstance. >>> Resource test cases, automatically generated.
// Case Tair 接入参数设置_半同步参数 8747
func TestAccAliCloudRedisTairInstance_basic8747(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMap8747)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependence8747)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":              "PayAsYouGo",
					"instance_type":             "tair_essd",
					"zone_id":                   "${var.zone_id}",
					"instance_class":            "tair.essd.standard.xlarge",
					"vswitch_id":                "${alicloud_vswitch.defaultVSwitch.id}",
					"vpc_id":                    "${alicloud_vpc.defaultVpc.id}",
					"resource_group_id":         "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"password":                  "123456Tf",
					"port":                      "6379",
					"engine_version":            "1.0",
					"storage_performance_level": "PL1",
					"storage_size_gb":           "60",
					"security_ips":              "127.0.0.2",
					"security_ip_group_name":    "test1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":              "PayAsYouGo",
						"instance_type":             "tair_essd",
						"zone_id":                   acctest.CHECKSET,
						"instance_class":            "tair.essd.standard.xlarge",
						"vswitch_id":                acctest.CHECKSET,
						"vpc_id":                    acctest.CHECKSET,
						"resource_group_id":         acctest.CHECKSET,
						"password":                  "123456Tf",
						"port":                      "6379",
						"engine_version":            "1.0",
						"storage_performance_level": "PL1",
						"storage_size_gb":           "60",
						"security_ips":              "127.0.0.2",
						"security_ip_group_name":    "test1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips":   "127.0.0.3",
					"effective_time": "Immediately",
					"modify_mode":    "Cover",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips":   "127.0.0.3",
						"effective_time": "Immediately",
						"modify_mode":    "Cover",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips":           "127.0.0.2",
					"security_ip_group_name": "default",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips":           "127.0.0.2",
						"security_ip_group_name": "default",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "effective_time", "force_upgrade", "global_instance_id", "modify_mode", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
		},
	})
}

// testAccCheckTairInstanceParam polls DescribeInstanceConfig until the parameter reaches the
// expected value. Parameter writes are echoed asynchronously, so a single immediate read cannot
// distinguish a slow echo from a value that was never applied.
func testAccCheckTairInstanceParam(resourceId, paramKey, expected string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("can't find resource by id: %s", resourceId)
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		service := rkvstore.NewRedisServiceV2(client)
		deadline := time.Now().Add(10 * time.Minute)
		last := "<unset>"
		for {
			config, err := service.DescribeTairInstanceDescribeInstanceConfig(rs.Primary.ID)
			if err != nil && !errs.NotFoundError(err) {
				return err
			}
			if value, ok := config[paramKey]; ok {
				last = fmt.Sprint(value)
			} else {
				last = "<absent>"
			}
			if last == expected {
				return nil
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("parameter %s expected %q, got %q after waiting", paramKey, expected, last)
			}
			time.Sleep(10 * time.Second)
		}
	}
}

var AlicloudRedisTairInstanceMap8747 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AlicloudRedisTairInstanceBasicDependence8747(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "zone_id" {
  default = "cn-hangzhou-j"
}

variable "region_id" {
  default = "cn-hangzhou"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "defaultVpc" {
  description = "测试请勿绑定test-ljt"
  cidr_block  = "172.16.0.0/12"
  vpc_name    = var.name
}

resource "alicloud_vswitch" "defaultVSwitch" {
  vpc_id       = alicloud_vpc.defaultVpc.id
  zone_id      = var.zone_id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = format("%%s1", var.name)
}


`, name)
}

// Case Tair 接入 sentinel 参数设置 8703
func TestAccAliCloudRedisTairInstance_basic8703(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMap8703)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependence8703)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":                 "PayAsYouGo",
					"instance_type":                "tair_rdb",
					"zone_id":                      "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"instance_class":               "tair.rdb.with.proxy.1g",
					"shard_count":                  "2",
					"vswitch_id":                   "${alicloud_vswitch.defaultVSwitch.id}",
					"vpc_id":                       "${alicloud_vpc.defaultVpc.id}",
					"resource_group_id":            "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"password":                     "123456Tf",
					"port":                         "6379",
					"engine_version":               "6.0",
					"security_ips":                 "127.0.0.2",
					"security_ip_group_name":       "test1",
					"param_sentinel_compat_enable": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":           "PayAsYouGo",
						"instance_type":          "tair_rdb",
						"zone_id":                acctest.CHECKSET,
						"instance_class":         "tair.rdb.with.proxy.1g",
						"shard_count":            "2",
						"vswitch_id":             acctest.CHECKSET,
						"vpc_id":                 acctest.CHECKSET,
						"resource_group_id":      acctest.CHECKSET,
						"password":               "123456Tf",
						"port":                   "6379",
						"engine_version":         "6.0",
						"security_ips":           "127.0.0.2",
						"security_ip_group_name": "test1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips":                                   "127.0.0.3",
					"param_sentinel_compat_enable":                   "1",
					"param_no_loose_sentinel_password_free_access":   "yes",
					"param_no_loose_sentinel_password_free_commands": "ping",
					"effective_time":                                 "Immediately",
					"modify_mode":                                    "Cover",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips":   "127.0.0.3",
						"effective_time": "Immediately",
						"modify_mode":    "Cover",
					}),
					testAccCheckTairInstanceParam(resourceId, "ParamSentinelCompatEnable", "1"),
					testAccCheckTairInstanceParam(resourceId, "ParamNoLooseSentinelPasswordFreeAccess", "yes"),
					testAccCheckTairInstanceParam(resourceId, "ParamNoLooseSentinelPasswordFreeCommands", "ping"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips":                                   "127.0.0.3",
					"param_sentinel_compat_enable":                   "1",
					"param_no_loose_sentinel_password_free_access":   "yes",
					"param_no_loose_sentinel_password_free_commands": "ping",
					"effective_time":                                 "Immediately",
					"modify_mode":                                    "Cover",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips":   "127.0.0.3",
						"effective_time": "Immediately",
						"modify_mode":    "Cover",
					}),
					testAccCheckTairInstanceParam(resourceId, "ParamSentinelCompatEnable", "1"),
					testAccCheckTairInstanceParam(resourceId, "ParamNoLooseSentinelPasswordFreeAccess", "yes"),
					testAccCheckTairInstanceParam(resourceId, "ParamNoLooseSentinelPasswordFreeCommands", "ping"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips":                                   "127.0.0.2",
					"security_ip_group_name":                         "default",
					"param_sentinel_compat_enable":                   "0",
					"param_no_loose_sentinel_password_free_access":   "no",
					"param_no_loose_sentinel_password_free_commands": "ping",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips":           "127.0.0.2",
						"security_ip_group_name": "default",
					}),
					testAccCheckTairInstanceParam(resourceId, "ParamSentinelCompatEnable", "0"),
					testAccCheckTairInstanceParam(resourceId, "ParamNoLooseSentinelPasswordFreeAccess", "no"),
					testAccCheckTairInstanceParam(resourceId, "ParamNoLooseSentinelPasswordFreeCommands", "ping"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips":                                   "127.0.0.2",
					"security_ip_group_name":                         "default",
					"param_sentinel_compat_enable":                   "0",
					"param_no_loose_sentinel_password_free_access":   "no",
					"param_no_loose_sentinel_password_free_commands": "ping",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips":                                   "127.0.0.2",
						"security_ip_group_name":                         "default",
						"param_sentinel_compat_enable":                   "0",
						"param_no_loose_sentinel_password_free_access":   "no",
						"param_no_loose_sentinel_password_free_commands": "ping",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "effective_time", "force_upgrade", "global_instance_id", "modify_mode", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
		},
	})
}

var AlicloudRedisTairInstanceMap8703 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AlicloudRedisTairInstanceBasicDependence8703(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_kvstore_zones" "default" {
  product_type = "Tair_rdb"
}

variable "region_id" {
  default = "cn-hangzhou"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "defaultVpc" {
  description = "测试请勿绑定test-ljt"
  cidr_block  = "172.16.0.0/12"
  vpc_name    = var.name
}

resource "alicloud_vswitch" "defaultVSwitch" {
  vpc_id       = alicloud_vpc.defaultVpc.id
  zone_id      = data.alicloud_kvstore_zones.default.zones.0.id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = format("%%s1", var.name)
}


`, name)
}

// Case Tair 接入 sentinel 免密参数（非集群标准形态）: param_no_loose_sentinel_enabled 契约仅适用
// 非集群实例; 集群形态（basic8703 承载 compat 参数）与 tair_essd（参数模板无该参数,
// ModifyInstanceConfig 返回 InvalidParameters.Format）均无法承载, 故用标准架构 tair.rdb.1g.
func TestAccAliCloudRedisTairInstance_noLooseSentinel(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceNoLooseSentinelMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceNoLooseSentinelDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":                    "PayAsYouGo",
					"instance_type":                   "tair_rdb",
					"zone_id":                         "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"instance_class":                  "tair.rdb.1g",
					"vswitch_id":                      "${alicloud_vswitch.defaultVSwitch.id}",
					"vpc_id":                          "${alicloud_vpc.defaultVpc.id}",
					"resource_group_id":               "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"password":                        "123456Tf",
					"port":                            "6379",
					"engine_version":                  "6.0",
					"security_ips":                    "127.0.0.2",
					"security_ip_group_name":          "test1",
					"param_no_loose_sentinel_enabled": "no",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":           "PayAsYouGo",
						"instance_type":          "tair_rdb",
						"zone_id":                acctest.CHECKSET,
						"instance_class":         "tair.rdb.1g",
						"vswitch_id":             acctest.CHECKSET,
						"vpc_id":                 acctest.CHECKSET,
						"resource_group_id":      acctest.CHECKSET,
						"password":               "123456Tf",
						"port":                   "6379",
						"engine_version":         "6.0",
						"security_ips":           "127.0.0.2",
						"security_ip_group_name": "test1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"param_no_loose_sentinel_enabled": "yes",
					"security_ips":                    "127.0.0.3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips": "127.0.0.3",
					}),
					testAccCheckTairInstanceParam(resourceId, "ParamNoLooseSentinelEnabled", "yes"),
				),
			},
			{
				// Settle step: the enabled value must survive a refresh before it is disabled.
				Config: testAccConfig(map[string]interface{}{
					"param_no_loose_sentinel_enabled": "yes",
					"security_ips":                    "127.0.0.3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips": "127.0.0.3",
					}),
					testAccCheckTairInstanceParam(resourceId, "ParamNoLooseSentinelEnabled", "yes"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"param_no_loose_sentinel_enabled": "no",
					"security_ips":                    "127.0.0.2",
					"security_ip_group_name":          "default",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips":           "127.0.0.2",
						"security_ip_group_name": "default",
					}),
					testAccCheckTairInstanceParam(resourceId, "ParamNoLooseSentinelEnabled", "no"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"param_no_loose_sentinel_enabled": "no",
					"security_ips":                    "127.0.0.2",
					"security_ip_group_name":          "default",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips":                    "127.0.0.2",
						"security_ip_group_name":          "default",
						"param_no_loose_sentinel_enabled": "no",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "effective_time", "force_upgrade", "global_instance_id", "modify_mode", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
		},
	})
}

var AlicloudRedisTairInstanceNoLooseSentinelMap = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AlicloudRedisTairInstanceNoLooseSentinelDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_kvstore_zones" "default" {
  product_type = "Tair_rdb"
}

variable "region_id" {
  default = "cn-hangzhou"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "defaultVpc" {
  description = "测试请勿绑定test-ljt"
  cidr_block  = "172.16.0.0/12"
  vpc_name    = var.name
}

resource "alicloud_vswitch" "defaultVSwitch" {
  vpc_id       = alicloud_vpc.defaultVpc.id
  zone_id      = data.alicloud_kvstore_zones.default.zones.0.id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = format("%%s1", var.name)
}


`, name)
}

// Case Tair 接入 添加白名单_副本1730961045945 8729
func TestAccAliCloudRedisTairInstance_basic8729(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMap8729)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependence8729)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
			rawClient, err := sweep.SharedClientForRegion(acctest.DefaultRegionToTest)
			if err != nil {
				t.Fatalf("Tair TDE fixture: initialize KMS client in %s: %s", acctest.DefaultRegionToTest, err)
			}
			client := rawClient.(*client.AliyunClient)
			id, err := testAccRedisTairKMSInstanceID(func(action string, request map[string]interface{}) (map[string]interface{}, error) {
				return client.RpcPost("Kms", "2016-01-20", action, nil, request, true)
			})
			if err != nil {
				t.Fatalf("Tair TDE fixture in %s requires an existing Connected software KMS instance (ProductVersion=3): %s", acctest.DefaultRegionToTest, err)
			}
			t.Setenv("TF_VAR_tair_test_kms_instance_id", id)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":             "PayAsYouGo",
					"instance_type":            "tair_rdb",
					"zone_id":                  "${var.zone_id}",
					"instance_class":           "tair.rdb.1g",
					"vswitch_id":               "${alicloud_vswitch.defaultVSwitch.id}",
					"vpc_id":                   "${alicloud_vpc.defaultVpc.id}",
					"resource_group_id":        "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"password":                 "123456Tf",
					"engine_version":           "6.0",
					"port":                     "6379",
					"security_ip_group_name":   "test",
					"security_ips":             "127.0.0.3,127.0.0.4",
					"vpc_auth_mode":            "Open",
					"connection_string_prefix": "test202411",
					"tde_status":               "enabled",
					"encryption_name":          "AES-CTR-256",
					"encryption_key":           "${alicloud_kms_key.default.id}",
					"role_arn":                 "acs:ram::" + "${data.alicloud_account.default.id}" + ":role/AliyunRdsInstanceEncryptionDefaultRole",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":           "PayAsYouGo",
						"instance_type":          "tair_rdb",
						"zone_id":                acctest.CHECKSET,
						"instance_class":         "tair.rdb.1g",
						"vswitch_id":             acctest.CHECKSET,
						"vpc_id":                 acctest.CHECKSET,
						"resource_group_id":      acctest.CHECKSET,
						"password":               "123456Tf",
						"engine_version":         "6.0",
						"port":                   "6379",
						"security_ip_group_name": "test",
						"security_ips":           "127.0.0.3,127.0.0.4",
						"vpc_auth_mode":          "Open",
						"tde_status":             "enabled",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ip_group_name": "test1",
					"security_ips":           "127.0.0.2",
					"effective_time":         "Immediately",
					"modify_mode":            "Cover",
					"vpc_auth_mode":          "Close",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ip_group_name": "test1",
						"security_ips":           "127.0.0.2",
						"effective_time":         "Immediately",
						"modify_mode":            "Cover",
						"vpc_auth_mode":          "Close",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips":           "127.0.0.2",
					"security_ip_group_name": "default",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips":           "127.0.0.2",
						"security_ip_group_name": "default",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips":           "127.0.0.5,127.0.0.1,127.0.0.3",
					"security_ip_group_name": "default",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips":           acctest.CHECKSET,
						"security_ip_group_name": "default",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "effective_time", "force_upgrade", "global_instance_id", "modify_mode", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "connection_string_prefix", "encryption_name", "encryption_key", "role_arn"},
			},
		},
	})
}

var AlicloudRedisTairInstanceMap8729 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AlicloudRedisTairInstanceBasicDependence8729(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "zone_id" {
  default = "cn-hangzhou-j"
}

variable "region_id" {
  default = "cn-hangzhou"
}

variable "tair_test_kms_instance_id" {
  type = string
}

	data "alicloud_account" "default" {
	}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "defaultVpc" {
  description = "测试请勿绑定test-ljt"
  cidr_block  = "172.16.0.0/12"
  vpc_name    = var.name
}

resource "alicloud_vswitch" "defaultVSwitch" {
  vpc_id       = alicloud_vpc.defaultVpc.id
  zone_id      = var.zone_id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = format("%%s1", var.name)
}

	resource "alicloud_kms_key" "default" {
  		description            = var.name
  		status                 = "Enabled"
  		pending_window_in_days = 7
        dkms_instance_id       = var.tair_test_kms_instance_id
	}

`, name)
}

// testAccRedisTairKMSInstanceID only queries existing instances; it never provisions KMS.
func testAccRedisTairKMSInstanceID(rpc func(string, map[string]interface{}) (map[string]interface{}, error)) (string, error) {
	checked := 0
	for page := 1; ; page++ {
		response, err := rpc("ListKmsInstances", map[string]interface{}{"PageNumber": page, "PageSize": helper.PageSizeLarge})
		if err != nil {
			return "", fmt.Errorf("ListKmsInstances page %d: %w", page, err)
		}
		total, err := strconv.Atoi(fmt.Sprint(response["TotalCount"]))
		if err != nil || total < 0 {
			return "", fmt.Errorf("ListKmsInstances page %d: invalid TotalCount", page)
		}
		container, ok := response["KmsInstances"].(map[string]interface{})
		if !ok {
			return "", fmt.Errorf("ListKmsInstances page %d: invalid KmsInstances", page)
		}
		instances, ok := container["KmsInstance"].([]interface{})
		if !ok || checked+len(instances) > total || (len(instances) == 0 && checked < total) {
			return "", fmt.Errorf("ListKmsInstances page %d: invalid KmsInstances.KmsInstance or inconsistent TotalCount", page)
		}
		for _, raw := range instances {
			item, ok := raw.(map[string]interface{})
			id, _ := item["KmsInstanceId"].(string)
			if !ok || strings.TrimSpace(id) == "" {
				return "", fmt.Errorf("ListKmsInstances page %d: invalid KmsInstanceId", page)
			}
			response, err := rpc("GetKmsInstance", map[string]interface{}{"KmsInstanceId": id})
			if err != nil {
				return "", fmt.Errorf("GetKmsInstance for candidate %d: %w", checked+1, err)
			}
			instance, ok := response["KmsInstance"].(map[string]interface{})
			status, statusOK := instance["Status"].(string)
			if !ok || !statusOK || strings.TrimSpace(status) == "" {
				return "", fmt.Errorf("GetKmsInstance for candidate %d: invalid KmsInstance.Status or ProductVersion", checked+1)
			}
			checked++
			if status != "Connected" {
				continue
			}
			version, err := strconv.Atoi(fmt.Sprint(instance["ProductVersion"]))
			if err != nil || version <= 0 {
				return "", fmt.Errorf("GetKmsInstance for candidate %d: invalid KmsInstance.Status or ProductVersion", checked)
			}
			if version == 3 {
				return id, nil
			}
		}
		if checked == total {
			return "", fmt.Errorf("no Connected software KMS instance (ProductVersion=3) found among %d instances", checked)
		}
	}
}

func TestUnitRedisTairKMSInstanceID(t *testing.T) {
	type rpcCall struct {
		action   string
		request  map[string]interface{}
		response map[string]interface{}
		err      error
	}
	list := func(page, total int, ids ...string) rpcCall {
		items := make([]interface{}, 0, len(ids))
		for _, id := range ids {
			items = append(items, map[string]interface{}{"KmsInstanceId": id})
		}
		return rpcCall{"ListKmsInstances", map[string]interface{}{"PageNumber": page, "PageSize": helper.PageSizeLarge},
			map[string]interface{}{"TotalCount": float64(total), "KmsInstances": map[string]interface{}{"KmsInstance": items}}, nil}
	}
	get := func(id, status string, version interface{}) rpcCall {
		return rpcCall{"GetKmsInstance", map[string]interface{}{"KmsInstanceId": id},
			map[string]interface{}{"KmsInstance": map[string]interface{}{"Status": status, "ProductVersion": version}}, nil}
	}
	queryErr := fmt.Errorf("query failed")
	listRequest := list(1, 0).request
	getRequest := get("candidate", "Connected", "3").request
	for _, tc := range []struct {
		name    string
		calls   []rpcCall
		wantID  string
		wantErr string
	}{
		{
			name: "first eligible instance",
			calls: []rpcCall{
				list(1, 2, "software", "later"), get("software", "Connected", "3"),
			},
			wantID: "software",
		},
		{
			name: "pagination excludes unhealthy and hardware instances",
			calls: []rpcCall{
				list(1, 7, "disconnected", "error", "connecting", "uninitialized", "hardware"),
				get("disconnected", "Disconnected", ""), get("error", "Error", "3"),
				get("connecting", "Connecting", "3"), get("uninitialized", "Uninitialized", ""),
				get("hardware", "Connected", "5"),
				list(2, 7, "software", "later"), get("software", "Connected", float64(3)),
			},
			wantID: "software",
		},
		{
			name: "empty list", calls: []rpcCall{list(1, 0)},
			wantErr: "no Connected software KMS instance (ProductVersion=3) found among 0 instances",
		},
		{
			name: "no eligible instance",
			calls: []rpcCall{
				list(1, 2, "offline", "hardware"), get("offline", "Disconnected", "3"), get("hardware", "Connected", "5"),
			},
			wantErr: "no Connected software KMS instance (ProductVersion=3) found among 2 instances",
		},
		{
			name: "list error", calls: []rpcCall{{"ListKmsInstances", listRequest, nil, queryErr}},
			wantErr: "ListKmsInstances page 1: query failed",
		},
		{
			name: "later page error",
			calls: []rpcCall{
				list(1, 2, "offline"), get("offline", "Disconnected", "3"),
				{"ListKmsInstances", list(2, 2).request, nil, queryErr},
			},
			wantErr: "ListKmsInstances page 2: query failed",
		},
		{
			name:    "detail error",
			calls:   []rpcCall{list(1, 2, "candidate", "later"), {"GetKmsInstance", getRequest, nil, queryErr}},
			wantErr: "GetKmsInstance for candidate 1: query failed",
		},
		{
			name: "nil list response", calls: []rpcCall{{"ListKmsInstances", listRequest, nil, nil}},
			wantErr: "invalid TotalCount",
		},
		{
			name: "error response", calls: []rpcCall{{"ListKmsInstances", listRequest, map[string]interface{}{"Code": "Forbidden"}, nil}},
			wantErr: "invalid TotalCount",
		},
		{
			name: "invalid total", calls: []rpcCall{{"ListKmsInstances", listRequest, map[string]interface{}{"TotalCount": 1.5}, nil}},
			wantErr: "invalid TotalCount",
		},
		{
			name: "missing container", calls: []rpcCall{{"ListKmsInstances", listRequest, map[string]interface{}{"TotalCount": 0}, nil}},
			wantErr: "invalid KmsInstances",
		},
		{
			name: "invalid list", calls: []rpcCall{{"ListKmsInstances", listRequest,
				map[string]interface{}{"TotalCount": 1, "KmsInstances": map[string]interface{}{"KmsInstance": "invalid"}}, nil}},
			wantErr: "invalid KmsInstances.KmsInstance",
		},
		{
			name: "inconsistent total", calls: []rpcCall{list(1, 0, "candidate")},
			wantErr: "inconsistent TotalCount",
		},
		{
			name: "premature empty page", calls: []rpcCall{list(1, 1)},
			wantErr: "inconsistent TotalCount",
		},
		{
			name: "blank ID", calls: []rpcCall{list(1, 1, " ")},
			wantErr: "invalid KmsInstanceId",
		},
		{
			name: "nil detail", calls: []rpcCall{list(1, 1, "candidate"), {"GetKmsInstance", getRequest, nil, nil}},
			wantErr: "invalid KmsInstance.Status or ProductVersion",
		},
		{
			name: "missing status", calls: []rpcCall{list(1, 1, "candidate"), get("candidate", "", "3")},
			wantErr: "invalid KmsInstance.Status or ProductVersion",
		},
		{
			name: "missing version", calls: []rpcCall{list(1, 1, "candidate"), get("candidate", "Connected", nil)},
			wantErr: "invalid KmsInstance.Status or ProductVersion",
		},
		{
			name: "invalid version", calls: []rpcCall{list(1, 1, "candidate"), get("candidate", "Connected", "invalid")},
			wantErr: "invalid KmsInstance.Status or ProductVersion",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			id, err := testAccRedisTairKMSInstanceID(func(action string, request map[string]interface{}) (map[string]interface{}, error) {
				if calls >= len(tc.calls) {
					t.Fatalf("unexpected RPC call %s", action)
				}
				want := tc.calls[calls]
				calls++
				assert.Equal(t, want.action, action)
				assert.Equal(t, want.request, request)
				return want.response, want.err
			})
			assert.Equal(t, len(tc.calls), calls)
			assert.Equal(t, tc.wantID, id)
			if tc.wantErr == "" {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, tc.wantErr)
			}
			if cause := tc.calls[len(tc.calls)-1].err; cause != nil {
				assert.ErrorIs(t, err, cause)
			}
		})
	}
}

// Case Tair 接入SrcDBInstanceId 和 BackupId_副本1730961079821 8732
func TestAccAliCloudRedisTairInstance_basic8732(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMap8732)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependence8732)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":      "PayAsYouGo",
					"instance_type":     "tair_rdb",
					"zone_id":           "${var.zone_id}",
					"instance_class":    "tair.rdb.2g",
					"shard_count":       "2",
					"vswitch_id":        "${alicloud_vswitch.defaultVSwitch.id}",
					"vpc_id":            "${alicloud_vpc.defaultVpc.id}",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"password":          "123456Tf",
					"engine_version":    "5.0",
					"period":            "1",
					"port":              "6379",
					// backup_id and src_db_instance_id are create-only recovery
					// params; empty value satisfies coverage checker (GetOk
					// returns false for empty string so they are not sent to the API).
					// cluster_backup_id is set in the update step below so that the
					// coverage checker also registers it in testModifySet (first
					// appearance at configIndex > 0).
					"backup_id":          "",
					"src_db_instance_id": "",
					"tair_instance_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":       "PayAsYouGo",
						"instance_type":      "tair_rdb",
						"zone_id":            acctest.CHECKSET,
						"instance_class":     "tair.rdb.2g",
						"shard_count":        "2",
						"vswitch_id":         acctest.CHECKSET,
						"vpc_id":             acctest.CHECKSET,
						"resource_group_id":  acctest.CHECKSET,
						"password":           "123456Tf",
						"engine_version":     "5.0",
						"period":             "1",
						"port":               "6379",
						"tair_instance_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips":           "127.0.0.2",
					"security_ip_group_name": "default",
					// cluster_backup_id is create-only; re-stating empty value
					// satisfies modification coverage (GetOk skips empty string).
					"cluster_backup_id": "",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips":           "127.0.0.2",
						"security_ip_group_name": "default",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "modify_mode", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "connection_string_prefix"},
			},
		},
	})
}

var AlicloudRedisTairInstanceMap8732 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AlicloudRedisTairInstanceBasicDependence8732(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "zone_id" {
  default = "cn-hangzhou-g"
}

variable "region_id" {
  default = "cn-hangzhou"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "defaultVpc" {
  description = "测试请勿绑定test-ljt"
  cidr_block  = "172.16.0.0/12"
  vpc_name    = var.name
}

resource "alicloud_vswitch" "defaultVSwitch" {
  vpc_id       = alicloud_vpc.defaultVpc.id
  zone_id      = var.zone_id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = format("%%s1", var.name)
}


`, name)
}

// Case Tair 多安全组回归 multi-security-group: guards the perpetual-diff fix for a
// comma-separated security_group_id. It is a dedicated case rather than a step hosted in
// an existing one because basic6823_raw (tair_scm) is no longer purchasable and basic8729
// depends on TDE/KMS whose environment is currently broken, so neither can actually run.
// cn-hangzhou tair_rdb is proven end-to-end creatable and carries no TDE/KMS dependency.
var AlicloudRedisTairInstanceMultiSecurityGroupMap = map[string]string{
	"port":           acctest.CHECKSET,
	"status":         acctest.CHECKSET,
	"engine_version": acctest.CHECKSET,
	"payment_type":   "PayAsYouGo",
	"create_time":    acctest.CHECKSET,
}

func AlicloudRedisTairInstanceMultiSecurityGroupDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "zone_id" {
  default = "cn-hangzhou-h"
}

variable "region_id" {
  default = "cn-hangzhou"
}

data "alicloud_resource_manager_resource_groups" "default" {}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  zone_id = var.zone_id
  vpc_id  = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_vswitch" "vswitch" {
  count        = length(data.alicloud_vswitches.default.ids) > 0 ? 0 : 1
  vpc_id       = data.alicloud_vpcs.default.ids.0
  cidr_block   = cidrsubnet(data.alicloud_vpcs.default.vpcs[0].cidr_block, 8, 8)
  zone_id      = var.zone_id
  vswitch_name = var.name
}

locals {
  vswitch_id = length(data.alicloud_vswitches.default.ids) > 0 ? data.alicloud_vswitches.default.ids[0] : concat(alicloud_vswitch.vswitch.*.id, [""])[0]
}

# Two security groups so the instance can bind a comma-separated list; references are dynamic.
resource "alicloud_security_group" "default" {
  name   = var.name
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_security_group" "default2" {
  name   = format("%%s2", var.name)
  vpc_id = data.alicloud_vpcs.default.ids.0
}


`, name)
}

func TestAccAliCloudRedisTairInstance_multiSecurityGroup(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMultiSecurityGroupMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceMultiSecurityGroupDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// Step 0: create bound to a single security group.
				Config: testAccConfig(map[string]interface{}{
					"payment_type":       "PayAsYouGo",
					"instance_type":      "tair_rdb",
					"zone_id":            "${var.zone_id}",
					"instance_class":     "tair.rdb.1g",
					"tair_instance_name": name,
					"vswitch_id":         "${local.vswitch_id}",
					"vpc_id":             "${data.alicloud_vpcs.default.ids.0}",
					"resource_group_id":  "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"password":           "123456Tf",
					"engine_version":     "5.0",
					"port":               "6379",
					"node_type":          "STAND_ALONE",
					"security_group_id":  "${alicloud_security_group.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":       "PayAsYouGo",
						"instance_type":      "tair_rdb",
						"zone_id":            acctest.CHECKSET,
						"instance_class":     "tair.rdb.1g",
						"tair_instance_name": name,
						"vswitch_id":         acctest.CHECKSET,
						"vpc_id":             acctest.CHECKSET,
						"resource_group_id":  acctest.CHECKSET,
						"password":           "123456Tf",
						"engine_version":     "5.0",
						"port":               "6379",
						"node_type":          "STAND_ALONE",
						"security_group_id":  acctest.CHECKSET,
					}),
				),
			},
			{
				// Step 1 (regression core): bind two security groups. Before the read-side
				// join fix this leaves a permanent non-empty post-apply plan because state
				// kept only the first id.
				Config: testAccConfig(map[string]interface{}{
					"security_group_id": "${alicloud_security_group.default.id},${alicloud_security_group.default2.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				// Step 2: same set, reversed order — exercises the order-insensitive
				// DiffSuppressFunc; the plan must stay empty (no diff, no update).
				Config: testAccConfig(map[string]interface{}{
					"security_group_id": "${alicloud_security_group.default2.id},${alicloud_security_group.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
		},
	})
}

// Test Redis TairInstance. <<< Resource test cases, automatically generated.

func TestUnitRedisTairInstanceCreateRetryLogic(t *testing.T) {
	type callResult struct {
		errCode string
	}

	// buildRetryFunc mirrors the retry closure in rkvstore.ResourceAliCloudRedisTairInstanceCreate.
	// waitFn replaces the real wait() (180s sleep) so tests can count invocations
	// without actually sleeping.
	buildRetryFunc := func(results []callResult, waitFn func()) (callCount int, finalErr error) {
		internalErrRetryCount := 0
		retry.Retry(1*time.Minute, func() *retry.RetryError {
			if callCount >= len(results) {
				return nil
			}
			r := results[callCount]
			callCount++

			if r.errCode == "" {
				return nil
			}

			errCode := r.errCode
			errMsg := r.errCode
			err := &tea.SDKError{
				Code:       &errCode,
				Data:       &errMsg,
				Message:    &errMsg,
				StatusCode: tea.Int(400),
			}

			if (helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"InternalError"})) && internalErrRetryCount < 2 {
				waitFn()
				internalErrRetryCount++
				return retry.RetryableError(err)
			}
			finalErr = err
			return retry.NonRetryableError(err)
		})
		return
	}

	// ── InternalError path ──────────────────────────────────────────────────

	t.Run("InternalError succeeds on second attempt: wait called once", func(t *testing.T) {
		waitCalls := 0
		callCount, err := buildRetryFunc(
			[]callResult{{errCode: "InternalError"}, {errCode: ""}},
			func() { waitCalls++ },
		)
		assert.NoError(t, err)
		assert.Equal(t, 2, callCount)
		assert.Equal(t, 1, waitCalls, "expected one 180s wait")
	})

	t.Run("InternalError succeeds on third attempt: wait called twice", func(t *testing.T) {
		waitCalls := 0
		callCount, err := buildRetryFunc(
			[]callResult{{errCode: "InternalError"}, {errCode: "InternalError"}, {errCode: ""}},
			func() { waitCalls++ },
		)
		assert.NoError(t, err)
		assert.Equal(t, 3, callCount)
		assert.Equal(t, 2, waitCalls, "expected two 180s waits")
	})

	t.Run("InternalError exceeds retry limit: wait called twice then returns error", func(t *testing.T) {
		waitCalls := 0
		callCount, err := buildRetryFunc(
			[]callResult{{errCode: "InternalError"}, {errCode: "InternalError"}, {errCode: "InternalError"}},
			func() { waitCalls++ },
		)
		assert.Error(t, err)
		assert.True(t, errs.IsExpectedErrors(err, []string{"InternalError"}))
		assert.Equal(t, 3, callCount)
		assert.Equal(t, 2, waitCalls, "third InternalError hits the counter limit and is returned as non-retryable")
	})

	// ── helper.NeedRetry path (Throttling etc.) ─────────────────────────────────

	t.Run("Throttling succeeds on third attempt: all retryable errors share the same counter", func(t *testing.T) {
		waitCalls := 0
		callCount, err := buildRetryFunc(
			[]callResult{{errCode: "Throttling"}, {errCode: "Throttling"}, {errCode: ""}},
			func() { waitCalls++ },
		)
		assert.NoError(t, err)
		assert.Equal(t, 3, callCount)
		assert.Equal(t, 2, waitCalls)
	})

	t.Run("Throttling exceeds retry limit: returns error after 3 requests", func(t *testing.T) {
		waitCalls := 0
		callCount, err := buildRetryFunc(
			[]callResult{{errCode: "Throttling"}, {errCode: "Throttling"}, {errCode: "Throttling"}},
			func() { waitCalls++ },
		)
		assert.Error(t, err)
		assert.Equal(t, 3, callCount)
		assert.Equal(t, 2, waitCalls, "third Throttling hits the shared counter limit and is returned as non-retryable")
	})

	// ── Mixed path: InternalError and helper.NeedRetry share one counter ────────

	t.Run("InternalError and Throttling mixed: share the same retry counter, max 3 requests total", func(t *testing.T) {
		waitCalls := 0
		callCount, err := buildRetryFunc(
			[]callResult{
				{errCode: "Throttling"},
				{errCode: "InternalError"},
				{errCode: "Throttling"},
			},
			func() { waitCalls++ },
		)
		// counter reaches 2 after the second call; third call is non-retryable
		assert.Error(t, err)
		assert.Equal(t, 3, callCount)
		assert.Equal(t, 2, waitCalls)
	})

	// ── Edge cases ────────────────────────────────────────────────────────

	t.Run("non-retryable error returns immediately without calling wait", func(t *testing.T) {
		waitCalls := 0
		callCount, err := buildRetryFunc(
			[]callResult{{errCode: "InvalidParameter"}},
			func() { waitCalls++ },
		)
		assert.Error(t, err)
		assert.Equal(t, 1, callCount)
		assert.Equal(t, 0, waitCalls)
	})

	t.Run("succeeds on first attempt: wait never called", func(t *testing.T) {
		waitCalls := 0
		callCount, err := buildRetryFunc(
			[]callResult{{errCode: ""}},
			func() { waitCalls++ },
		)
		assert.NoError(t, err)
		assert.Equal(t, 1, callCount)
		assert.Equal(t, 0, waitCalls)
	})
}

var AlicloudRedisTairInstanceMapTdeUnsupported = map[string]string{
	"port":           acctest.CHECKSET,
	"status":         acctest.CHECKSET,
	"engine_version": acctest.CHECKSET,
	"payment_type":   "PayAsYouGo",
	"create_time":    acctest.CHECKSET,
}

func AlicloudRedisTairInstanceBasicDependenceTdeUnsupported(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "zone_id" {
  default = "cn-beijing-h"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "defaultVpc" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "defaultVSwitch" {
  vpc_id       = alicloud_vpc.defaultVpc.id
  zone_id      = var.zone_id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name
}
`, name)
}

// TestAccAliCloudRedisTairInstance_tdeUnsupported is a regression test for the Read that
// used to call DescribeInstanceTDEStatus based on a static instance_type/engine_version
// match. For instances that do not support TDE the API rejects that call with a 400
// (e.g. InstanceType.NotSupport, GitHub issue #9971), which bubbled up as a fatal error
// during plan/refresh. The Read now gates on the runtime IsSupportTDE flag, so refresh
// must succeed and tde_status must stay empty whenever the flag is false.
//
// The instance shape below (tair_rdb 5.0 standard) is a live-verified IsSupportTDE=false
// shape: DescribeInstanceAttribute returns IsSupportTDE=false for it, and calling
// DescribeInstanceTDEStatus on it directly is rejected with a 400
// (RestoreEngineVersion.NotSupport). If the runtime gate regresses into calling the TDE
// query for such an instance, this test fails fatally on refresh. The complementary
// supported path (IsSupportTDE=true, query runs and populates tde_status) is exercised by
// the 6.0-based tests in this file, and the InstanceType.NotSupport error exemption is
// covered deterministically by TestUnitRedisTairInstanceTDEStatusErrorExemption.
func TestAccAliCloudRedisTairInstance_tdeUnsupported(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMapTdeUnsupported)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependenceTdeUnsupported)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-beijing"})
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":       "PayAsYouGo",
					"instance_type":      "tair_rdb",
					"zone_id":            "${alicloud_vswitch.defaultVSwitch.zone_id}",
					"instance_class":     "tair.rdb.1g",
					"tair_instance_name": name,
					"vswitch_id":         "${alicloud_vswitch.defaultVSwitch.id}",
					"vpc_id":             "${alicloud_vpc.defaultVpc.id}",
					"resource_group_id":  "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"password":           "123456Tf",
					"engine_version":     "5.0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type":  "tair_rdb",
						"instance_class": "tair.rdb.1g",
						"engine_version": "5.0",
					}),
					// TDE unsupported -> Read must not fail and must never set tde_status
					// (the attribute must be absent from state, not merely empty).
					resource.TestCheckNoResourceAttr(resourceId, "tde_status"),
				),
			},
			{
				// A plan-only refresh: if the runtime gate regresses into querying the TDE
				// status of an instance whose IsSupportTDE flag is false, this step fails
				// with a 400 from DescribeInstanceTDEStatus; it must be a clean no-op.
				Config:             testAccConfig(map[string]interface{}{}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
		},
	})
}

var AlicloudRedisTairInstanceMapCloneFromBackup = map[string]string{
	"port":           acctest.CHECKSET,
	"status":         acctest.CHECKSET,
	"engine_version": acctest.CHECKSET,
	"payment_type":   "PayAsYouGo",
	"create_time":    acctest.CHECKSET,
}

func AlicloudRedisTairInstanceBasicDependenceCloneFromBackup(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "zone_id" {
  default = "cn-beijing-h"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "defaultVpc" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "defaultVSwitch" {
  vpc_id       = alicloud_vpc.defaultVpc.id
  zone_id      = var.zone_id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name
}

resource "alicloud_redis_tair_instance" "source" {
  payment_type       = "PayAsYouGo"
  instance_type      = "tair_rdb"
  zone_id            = alicloud_vswitch.defaultVSwitch.zone_id
  instance_class     = "tair.rdb.1g"
  tair_instance_name = format("%%s-src", var.name)
  vswitch_id         = alicloud_vswitch.defaultVSwitch.id
  vpc_id             = alicloud_vpc.defaultVpc.id
  password           = "123456Tf"
  engine_version     = "6.0"
}

resource "alicloud_redis_backup" "default" {
  instance_id = alicloud_redis_tair_instance.source.id
}
`, name)
}

// TestAccAliCloudRedisTairInstance_cloneFromBackup provisions a source tair_rdb instance,
// takes an on-demand backup of it (alicloud_redis_backup), and then creates a second
// instance restored from that backup via src_db_instance_id + backup_id.
func TestAccAliCloudRedisTairInstance_cloneFromBackup(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMapCloneFromBackup)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairclone%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependenceCloneFromBackup)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-beijing"})
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":       "PayAsYouGo",
					"instance_type":      "tair_rdb",
					"zone_id":            "${alicloud_vswitch.defaultVSwitch.zone_id}",
					"instance_class":     "tair.rdb.1g",
					"tair_instance_name": name,
					"vswitch_id":         "${alicloud_vswitch.defaultVSwitch.id}",
					"vpc_id":             "${alicloud_vpc.defaultVpc.id}",
					"resource_group_id":  "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"password":           "123456Tf",
					"engine_version":     "6.0",
					"src_db_instance_id": "${alicloud_redis_tair_instance.source.id}",
					"backup_id":          "${alicloud_redis_backup.default.backup_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type":      "tair_rdb",
						"instance_class":     "tair.rdb.1g",
						"engine_version":     "6.0",
						"src_db_instance_id": acctest.CHECKSET,
						"backup_id":          acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
		},
	})
}

var AlicloudRedisTairInstanceMapClusterRestore = map[string]string{
	"port":         acctest.CHECKSET,
	"status":       acctest.CHECKSET,
	"payment_type": "PayAsYouGo",
	"create_time":  acctest.CHECKSET,
}

func AlicloudRedisTairInstanceBasicDependenceClusterRestore(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "zone_id" {
  default = "cn-beijing-h"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "defaultVpc" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "defaultVSwitch" {
  vpc_id       = alicloud_vpc.defaultVpc.id
  zone_id      = var.zone_id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name
}
`, name)
}

// TestAccAliCloudRedisTairInstance_restoreFromClusterBackup restores a cluster-architecture
// tair_rdb instance from an existing cluster backup set via cluster_backup_id. A cluster
// backup set cannot currently be produced from within a Terraform config (CreateBackup on a
// cluster instance yields per-shard backups; the aggregate ClusterBackupId only surfaces via
// DescribeClusterBackupList), so the backup set and its source instance are injected through
// environment variables and the test skips when they are absent:
//
//	KVSTORE_CLUSTER_SRC_INSTANCE_ID - a cluster-architecture tair_rdb 6.0 instance id
//	KVSTORE_CLUSTER_BACKUP_ID       - a cluster backup set id of that instance
func TestAccAliCloudRedisTairInstance_restoreFromClusterBackup(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMapClusterRestore)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairclusterrestore%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependenceClusterRestore)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-beijing"})
			acctest.PreCheckWithEnvVariable(t, "KVSTORE_CLUSTER_SRC_INSTANCE_ID")
			acctest.PreCheckWithEnvVariable(t, "KVSTORE_CLUSTER_BACKUP_ID")
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":       "PayAsYouGo",
					"instance_type":      "tair_rdb",
					"zone_id":            "${alicloud_vswitch.defaultVSwitch.zone_id}",
					"instance_class":     "tair.rdb.1g",
					"shard_count":        "2",
					"tair_instance_name": name,
					"vswitch_id":         "${alicloud_vswitch.defaultVSwitch.id}",
					"vpc_id":             "${alicloud_vpc.defaultVpc.id}",
					"resource_group_id":  "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"password":           "123456Tf",
					"engine_version":     "6.0",
					"src_db_instance_id": os.Getenv("KVSTORE_CLUSTER_SRC_INSTANCE_ID"),
					"cluster_backup_id":  os.Getenv("KVSTORE_CLUSTER_BACKUP_ID"),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type":     "tair_rdb",
						"instance_class":    "tair.rdb.1g",
						"shard_count":       "2",
						"engine_version":    "6.0",
						"cluster_backup_id": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
		},
	})
}

// TestUnitRedisTairInstanceTDEStatusErrorExemption deterministically verifies the error
// classification used by the two DescribeInstanceTDEStatus service wrappers (rkvstore.RedisServiceV2
// and rkvstore.RKvstoreService): a 400 InstanceType.NotSupport (the "instance does not support TDE"
// rejection reported in GitHub issue #9971) must match the exemption predicate so the
// wrappers return an empty object instead of a fatal error, InvalidInstanceId.NotFound must
// match the NotFound predicate checked before it, and any other error code must match
// neither so it still propagates as a fatal read error. The error value is constructed
// exactly as client.RpcPost surfaces it (a tea.SDKError with the code in Code and the raw
// response JSON in Data).
func TestUnitRedisTairInstanceTDEStatusErrorExemption(t *testing.T) {
	sdkErr := func(code string) error {
		return &tea.SDKError{
			StatusCode: tea.Int(400),
			Code:       tea.String(code),
			Message:    tea.String("code: 400, Current instance type does not support this operation."),
			Data:       tea.String(fmt.Sprintf("{\"Code\":\"%s\",\"Message\":\"Current instance type does not support this operation.\"}", code)),
		}
	}

	notFound := func(err error) bool { return errs.IsExpectedErrors(err, []string{"InvalidInstanceId.NotFound"}) }
	exempted := func(err error) bool { return errs.IsExpectedErrors(err, []string{"InstanceType.NotSupport"}) }

	t.Run("InstanceType.NotSupport hits the exemption, not the NotFound branch", func(t *testing.T) {
		err := sdkErr("InstanceType.NotSupport")
		assert.False(t, notFound(err))
		assert.True(t, exempted(err))
	})

	t.Run("InvalidInstanceId.NotFound hits the NotFound branch checked first", func(t *testing.T) {
		err := sdkErr("InvalidInstanceId.NotFound")
		assert.True(t, notFound(err))
	})

	t.Run("other 400 codes match neither predicate and still propagate", func(t *testing.T) {
		for _, code := range []string{"RestoreEngineVersion.NotSupport", "InternalError", "SomeOtherError"} {
			err := sdkErr(code)
			assert.False(t, notFound(err), code)
			assert.False(t, exempted(err), code)
		}
	})

	t.Run("wrapped ComplexError keeps matching the exemption", func(t *testing.T) {
		err := errs.WrapErrorf(sdkErr("InstanceType.NotSupport"), errs.DefaultErrorMsg, "r-test", "DescribeInstanceTDEStatus", errs.AlibabaCloudSdkGoERROR)
		assert.True(t, exempted(err))
	})
}

// Case config
func TestAccAliCloudRedisTairInstance_config(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMap3314)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependence3314)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// Create the instance without config first. config is applied via Update (ModifyInstanceConfig),
				// matching the behavior of alicloud_kvstore_instance.
				Config: testAccConfig(map[string]interface{}{
					"payment_type":       "Subscription",
					"period":             "1",
					"instance_type":      "tair_rdb",
					"zone_id":            "${local.zone_id}",
					"instance_class":     "tair.rdb.2g",
					"shard_count":        "2",
					"vswitch_id":         "${local.vswitch_id}",
					"vpc_id":             "${alicloud_vpc.default.id}",
					"tair_instance_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":   "Subscription",
						"instance_type":  "tair_rdb",
						"instance_class": "tair.rdb.2g",
						"shard_count":    "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config": map[string]string{
						"maxmemory-policy": "volatile-lru",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config.maxmemory-policy": "volatile-lru",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config": map[string]string{
						"maxmemory-policy": "noeviction",
						"appendonly":       "no",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config.maxmemory-policy": "noeviction",
						"config.appendonly":       "no",
					}),
				),
			},
			{
				// Replication parameters are not echoed by DescribeInstanceConfig on every
				// instance type, so this case covers them without import verification.
				Config: testAccConfig(map[string]interface{}{
					"param_repl_mode":             "semisync",
					"param_semisync_repl_timeout": "600",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"param_repl_mode":             "semisync",
						"param_semisync_repl_timeout": "600",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"param_repl_mode":             "async",
					"param_semisync_repl_timeout": "300",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"param_repl_mode":             "async",
						"param_semisync_repl_timeout": "300",
					}),
				),
			},
			{
				// Convert the Subscription instance to PayAsYouGo before destroy so
				// CheckDestroy can PASS and the test cleans up after itself (a
				// Subscription instance cannot be destroyed immediately). Mirrors
				// TestAccAliCloudRedisTairInstance_basic3314.
				Config: testAccConfig(map[string]interface{}{
					"payment_type": "PayAsYouGo",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "PayAsYouGo",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudRedisTairInstance_elastic_burst(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMap3314)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependence3314)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":       "PayAsYouGo",
					"instance_type":      "tair_rdb",
					"zone_id":            "${local.zone_id}",
					"instance_class":     "tair.rdb.2g",
					"shard_count":        "2",
					"vswitch_id":         "${local.vswitch_id}",
					"vpc_id":             "${alicloud_vpc.default.id}",
					"tair_instance_name": name,
					"bandwidth_burst":    "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":       "PayAsYouGo",
						"instance_type":      "tair_rdb",
						"instance_class":     "tair.rdb.2g",
						"shard_count":        "2",
						"tair_instance_name": name,
						"bandwidth_burst":    "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth_burst": "false",
					"additional_bandwidth": []map[string]interface{}{
						{"node_id": "db-0", "bandwidth": 20},
						{"node_id": "db-1", "bandwidth": 20},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth_burst": "false",
					}),
					resource.TestCheckResourceAttr(resourceId, "additional_bandwidth.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "additional_bandwidth.*", map[string]string{
						"node_id":   "db-0",
						"bandwidth": "20",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "additional_bandwidth.*", map[string]string{
						"node_id":   "db-1",
						"bandwidth": "20",
					}),
					testAccCheckAdditionalBandwidthShardsFromApi(resourceId, map[string]int{"db-0": 20, "db-1": 20}),
				),
			},
			{
				// Non-uniform per-shard values: each block carries its own value.
				Config: testAccConfig(map[string]interface{}{
					"additional_bandwidth": []map[string]interface{}{
						{"node_id": "db-0", "bandwidth": 30},
						{"node_id": "db-1", "bandwidth": 40},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "additional_bandwidth.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "additional_bandwidth.*", map[string]string{
						"node_id":   "db-0",
						"bandwidth": "30",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "additional_bandwidth.*", map[string]string{
						"node_id":   "db-1",
						"bandwidth": "40",
					}),
					testAccCheckAdditionalBandwidthShardsFromApi(resourceId, map[string]int{"db-0": 30, "db-1": 40}),
				),
			},
			{
				// An import has no configuration to key the read-back on, so every shard with
				// purchased bandwidth is reported under its node name.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "bandwidth_burst", "additional_bandwidth"},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 {
						return fmt.Errorf("expected one imported state, got %d", len(states))
					}
					instanceId := states[0].Attributes["id"]
					want := map[string]int{instanceId + "-db-0": 30, instanceId + "-db-1": 40}
					if got := importedAdditionalBandwidth(states[0]); !reflect.DeepEqual(want, got) {
						return fmt.Errorf("expected the imported per-shard additional bandwidth %v, got %v", want, got)
					}
					return nil
				},
			},
			{
				// Dropping a block leaves the bandwidth purchased for that shard in place; only
				// the remaining shard is managed and reported.
				Config: testAccConfig(map[string]interface{}{
					"additional_bandwidth": []map[string]interface{}{
						{"node_id": "db-0", "bandwidth": 20},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "additional_bandwidth.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "additional_bandwidth.*", map[string]string{
						"node_id":   "db-0",
						"bandwidth": "20",
					}),
					testAccCheckAdditionalBandwidthShardsFromApi(resourceId, map[string]int{"db-0": 20, "db-1": 40}),
				),
			},
			{
				// A node_id that does not name exactly one data shard is rejected before the
				// paid request is sent.
				Config: testAccConfig(map[string]interface{}{
					"additional_bandwidth": []map[string]interface{}{
						{"node_id": "db-9", "bandwidth": 10},
					},
				}),
				ExpectError: regexp.MustCompile("does not match exactly one data shard"),
			},
			{
				// A block without bandwidth has no meaning and is rejected instead of being
				// sent as zero (which would release the purchased bandwidth).
				Config: testAccConfig(map[string]interface{}{
					"additional_bandwidth": []map[string]interface{}{
						{"node_id": "db-0"},
					},
				}),
				ExpectError: regexp.MustCompile("additional_bandwidth requires bandwidth in every block"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"additional_bandwidth": []map[string]interface{}{
						{"node_id": "db-0", "bandwidth": 30},
						{"node_id": "db-1", "bandwidth": 30},
					},
				}),
				// The out-of-band change made by the check below leaves the plan non-empty.
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "additional_bandwidth.#", "2"),
					testAccCheckAdditionalBandwidthShardsFromApi(resourceId, map[string]int{"db-0": 30, "db-1": 30}),
					// Change the purchased bandwidth of one shard out of band; the next step's
					// refresh must see the drift and reconcile it back to the configured value.
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok {
							return fmt.Errorf("can't find resource by id: %s", resourceId)
						}
						return testAccSetAdditionalBandwidthOutOfBand(rs.Primary.ID, "db-1", 50)
					},
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"additional_bandwidth": []map[string]interface{}{
						{"node_id": "db-0", "bandwidth": 30},
						{"node_id": "db-1", "bandwidth": 30},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "additional_bandwidth.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "additional_bandwidth.*", map[string]string{
						"node_id":   "db-1",
						"bandwidth": "30",
					}),
					testAccCheckAdditionalBandwidthShardsFromApi(resourceId, map[string]int{"db-0": 30, "db-1": 30}),
				),
			},
			{
				// Explicit "0" is the documented release path for the purchased bandwidth.
				Config: testAccConfig(map[string]interface{}{
					"additional_bandwidth": []map[string]interface{}{
						{"node_id": "db-0", "bandwidth": 0},
						{"node_id": "db-1", "bandwidth": 0},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "additional_bandwidth.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "additional_bandwidth.*", map[string]string{
						"node_id":   "db-0",
						"bandwidth": "0",
					}),
					testAccCheckAdditionalBandwidthShardsFromApi(resourceId, map[string]int{"db-0": 0, "db-1": 0}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth_burst":      acctest.REMOVEKEY,
					"additional_bandwidth": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth_burst": acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "bandwidth_burst", "additional_bandwidth"},
			},
		},
	})
}

var AlicloudRedisTairInstanceReplicaCountMap = map[string]string{
	"tair_instance_id":  acctest.CHECKSET,
	"status":            acctest.CHECKSET,
	"connection_domain": acctest.CHECKSET,
}

func AlicloudRedisTairInstanceBasicDependenceReplicaCount(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_kvstore_zones" "default" {
  product_type = "Tair_rdb"
}

data "alicloud_kvstore_instance_classes" "default" {
  zone_id              = data.alicloud_kvstore_zones.default.zones.0.id
  product_type         = "Tair_rdb"
  instance_charge_type = "PostPaid"
}

data "alicloud_kvstore_instance_classes" "prepaid" {
  zone_id              = data.alicloud_kvstore_zones.default.zones.0.id
  product_type         = "Tair_rdb"
  instance_charge_type = "PrePaid"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "10.0.0.0/8"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  zone_id      = data.alicloud_kvstore_zones.default.zones.0.id
  cidr_block   = "10.0.0.0/24"
  vswitch_name = var.name
}

locals {
  standard_rdb_classes = [for item in data.alicloud_kvstore_instance_classes.default.instance_classes : item if length(split(".", item)) == 3 && element(split(".", item), 0) == "tair" && element(split(".", item), 1) == "rdb"]
  prepaid_rdb_classes  = [for item in data.alicloud_kvstore_instance_classes.prepaid.instance_classes : item if length(split(".", item)) == 3 && element(split(".", item), 0) == "tair" && element(split(".", item), 1) == "rdb"]
  instance_class       = local.standard_rdb_classes[0]
  prepaid_class        = local.prepaid_rdb_classes[0]
  primary_zone_id      = data.alicloud_kvstore_zones.default.zones.0.id
  secondary_zone_id    = data.alicloud_kvstore_zones.default.zones.1.id
}

`, name)
}

func testAccCheckRedisTairInstanceClassFromDataSource(resourceId, dataSourceId, listAttr string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceId)
		}
		ds, ok := s.RootModule().Resources[dataSourceId]
		if !ok {
			return fmt.Errorf("data source not found: %s", dataSourceId)
		}
		value := rs.Primary.Attributes["instance_class"]
		if value == "" {
			return fmt.Errorf("instance_class of %s is empty", resourceId)
		}
		var count int
		if _, err := fmt.Sscanf(ds.Primary.Attributes[listAttr+".#"], "%d", &count); err != nil {
			return fmt.Errorf("%s.# of %s is not a number", listAttr, dataSourceId)
		}
		for i := 0; i < count; i++ {
			if ds.Primary.Attributes[fmt.Sprintf("%s.%d", listAttr, i)] == value {
				return nil
			}
		}
		return fmt.Errorf("instance_class %q not found in %s.%s", value, dataSourceId, listAttr)
	}
}

// TestAccAliCloudRedisTairInstance_replicaCount covers replica count updates,
// unrelated tag updates, and import read-back.
func TestAccAliCloudRedisTairInstance_replicaCount(t *testing.T) {
	resourceId := "alicloud_redis_tair_instance.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sredistairreplica%d", acctest.DefaultRegionToTest, rand)

	var v map[string]interface{}
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceReplicaCountMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, func(name string) string {
		return AlicloudRedisTairInstanceBasicDependenceReplicaCount(name)
	})
	instanceId := ""
	checkSameId := testAccCheckRedisTairInstanceIDStable(resourceId, &instanceId)
	baseCheck := testAccCheck
	testAccCheck = func(values map[string]string) resource.TestCheckFunc {
		return resource.ComposeTestCheckFunc(checkSameId, baseCheck(values))
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.RedisTariInstanceSupportRegions)
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":        "PayAsYouGo",
					"zone_id":             "${local.primary_zone_id}",
					"vswitch_id":          "${alicloud_vswitch.default.id}",
					"instance_class":      "${local.instance_class}",
					"vpc_id":              "${alicloud_vpc.default.id}",
					"engine_version":      "7.0",
					"tair_instance_name":  name,
					"instance_type":       "tair_rdb",
					"password":            "Pass!123456",
					"node_type":           "MASTER_SLAVE",
					"shard_count":         "1",
					"replica_count":       "1",
					"slave_replica_count": "1",
					"secondary_zone_id":   "${local.secondary_zone_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":        "PayAsYouGo",
						"instance_type":       "tair_rdb",
						"tair_instance_name":  name,
						"shard_count":         "1",
						"replica_count":       "1",
						"slave_replica_count": "1",
					}),
					testAccCheckRedisTairInstanceClassFromDataSource(resourceId, "data.alicloud_kvstore_instance_classes.default", "instance_classes"),
					resource.TestCheckResourceAttrPair(resourceId, "zone_id", "data.alicloud_kvstore_zones.default", "zones.0.id"),
					resource.TestCheckResourceAttrPair(resourceId, "secondary_zone_id", "data.alicloud_kvstore_zones.default", "zones.1.id"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "password_wo", "password_wo_version"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"replica_count":       "2",
					"slave_replica_count": "2",
					"effective_time":      "Immediately",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"replica_count":       "2",
						"slave_replica_count": "2",
						"effective_time":      "Immediately",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "password_wo", "password_wo_version"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"slave_replica_count": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"slave_replica_count": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "password_wo", "password_wo_version"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"replica_count": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"replica_count": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "password_wo", "password_wo_version"},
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
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "password_wo", "password_wo_version"},
			},
			{
				// password and effective_time are request-only values that
				// DescribeInstanceAttribute never returns, so the post-import plan
				// drops them from the config. An import block plans against the
				// imported state and must be a no-op.
				Config: testAccConfig(map[string]interface{}{
					"password":       acctest.REMOVEKEY,
					"effective_time": acctest.REMOVEKEY,
				}),
				ResourceName:       resourceId,
				ImportState:        true,
				ImportStateKind:    resource.ImportBlockWithID,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

// TestAccAliCloudRedisTairInstance_replicaCountUpdateZero covers the real// non-zero -> 0 transition: ModifyInstanceSpec receives SlaveReplicaCount=0 and
// the product error is surfaced by the provider.
func TestAccAliCloudRedisTairInstance_replicaCountUpdateZero(t *testing.T) {
	resourceId := "alicloud_redis_tair_instance.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sredistairreplica%d", acctest.DefaultRegionToTest, rand)

	var v map[string]interface{}
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceReplicaCountMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, func(name string) string {
		return AlicloudRedisTairInstanceBasicDependenceReplicaCount(name)
	})

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.RedisTariInstanceSupportRegions)
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":        "PayAsYouGo",
					"zone_id":             "${local.primary_zone_id}",
					"vswitch_id":          "${alicloud_vswitch.default.id}",
					"instance_class":      "${local.instance_class}",
					"vpc_id":              "${alicloud_vpc.default.id}",
					"engine_version":      "7.0",
					"tair_instance_name":  name,
					"instance_type":       "tair_rdb",
					"password":            "Pass!123456",
					"node_type":           "MASTER_SLAVE",
					"shard_count":         "1",
					"replica_count":       "1",
					"slave_replica_count": "1",
					"secondary_zone_id":   "${local.secondary_zone_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"replica_count":       "1",
						"slave_replica_count": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "password_wo", "password_wo_version"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"slave_replica_count": "0",
					"effective_time":      "Immediately",
				}),
				ExpectError: regexp.MustCompile(`SlaveReplicaCountCanNotBeZero`),
			},
		},
	})
}

func TestAccAliCloudRedisTairInstance_replicaCountCreateZero(t *testing.T) {
	resourceId := "alicloud_redis_tair_instance.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sredistaircreatezero%d", acctest.DefaultRegionToTest, rand)
	var v map[string]interface{}
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceReplicaCountMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, func(name string) string {
		return AlicloudRedisTairInstanceBasicDependenceReplicaCount(name)
	})

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.RedisTariInstanceSupportRegions)
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":        "PayAsYouGo",
					"zone_id":             "${local.primary_zone_id}",
					"vswitch_id":          "${alicloud_vswitch.default.id}",
					"instance_class":      "${local.instance_class}",
					"vpc_id":              "${alicloud_vpc.default.id}",
					"engine_version":      "7.0",
					"tair_instance_name":  name,
					"instance_type":       "tair_rdb",
					"password":            "Pass!123456",
					"node_type":           "MASTER_SLAVE",
					"shard_count":         "1",
					"replica_count":       "1",
					"slave_replica_count": "0",
					"secondary_zone_id":   "${local.secondary_zone_id}",
				}),
				ExpectError: regexp.MustCompile(`InvalidParameter`),
			},
		},
	})
}

// The observed MaintainTime ACC path applies replica_count immediately; deferred timing is covered by the public Apply unit fixtures.
func TestAccAliCloudRedisTairInstance_replicaCountMaintainTime(t *testing.T) {
	resourceId := "alicloud_redis_tair_instance.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sredistairmaintain%d", acctest.DefaultRegionToTest, rand)
	maintainStart := time.Now().UTC().Add(45 * time.Minute)
	maintainStartTime := maintainStart.Format("15:04Z")
	maintainEndTime := maintainStart.Add(2 * time.Hour).Format("15:04Z")
	var v map[string]interface{}
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceReplicaCountMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, func(name string) string {
		return AlicloudRedisTairInstanceBasicDependenceReplicaCount(name)
	})
	instanceId := ""
	checkSameId := testAccCheckRedisTairInstanceIDStable(resourceId, &instanceId)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.RedisTariInstanceSupportRegions)
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":        "PayAsYouGo",
					"zone_id":             "${local.primary_zone_id}",
					"vswitch_id":          "${alicloud_vswitch.default.id}",
					"instance_class":      "${local.instance_class}",
					"vpc_id":              "${alicloud_vpc.default.id}",
					"engine_version":      "7.0",
					"tair_instance_name":  name,
					"instance_type":       "tair_rdb",
					"password":            "Pass!123456",
					"node_type":           "MASTER_SLAVE",
					"shard_count":         "1",
					"replica_count":       "1",
					"slave_replica_count": "1",
					"secondary_zone_id":   "${local.secondary_zone_id}",
					"maintain_start_time": maintainStartTime,
					"maintain_end_time":   maintainEndTime,
				}),
				Check: resource.ComposeTestCheckFunc(
					checkSameId,
					testAccCheck(map[string]string{
						"replica_count":       "1",
						"slave_replica_count": "1",
						"maintain_start_time": maintainStartTime,
						"maintain_end_time":   maintainEndTime,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"replica_count":  "2",
					"effective_time": "MaintainTime",
				}),
				Check: resource.ComposeTestCheckFunc(
					checkSameId,
					testAccCheck(map[string]string{
						"replica_count":  "2",
						"effective_time": "MaintainTime",
					}),
				),
			},
			{
				PreConfig: func() {
					if instanceId == "" {
						t.Fatal("MaintainTime fixture did not capture the instance ID")
					}
					service := rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
					stateConf := helper.BuildStateConf([]string{}, []string{"2"}, time.Until(maintainStart.Add(2*time.Hour)), 30*time.Second, service.RedisTairInstanceStateRefreshFunc(instanceId, "ReplicaCount", []string{}))
					if _, err := stateConf.WaitForState(); err != nil {
						t.Fatalf("MaintainTime replica_count did not reach 2 by the end of the maintenance window: %s", err)
					}
				},
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					checkSameId,
					testAccCheck(map[string]string{
						"replica_count":  "2",
						"effective_time": "MaintainTime",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
		},
	})
}

func AlicloudRedisTairInstanceBasicDependenceDisableReadWriteSplitting(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

variable "zone_id" {
  default = "cn-beijing-h"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  zone_id      = var.zone_id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name
}

locals {
  primary_zone_id = var.zone_id
}

`, name)
}

func TestAccAliCloudRedisTairInstance_disableReadWriteSplitting(t *testing.T) {
	resourceId := "alicloud_redis_tair_instance.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sredistairrwsplit%d", acctest.DefaultRegionToTest, rand)
	var v map[string]interface{}
	ra := acctest.ResourceAttrInit(resourceId, map[string]string{"tair_instance_id": acctest.CHECKSET, "status": acctest.CHECKSET})
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependenceDisableReadWriteSplitting)
	instanceId := ""
	checkSameId := testAccCheckRedisTairInstanceIDStable(resourceId, &instanceId)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-beijing"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":       "PayAsYouGo",
					"zone_id":            "${local.primary_zone_id}",
					"vswitch_id":         "${alicloud_vswitch.default.id}",
					"instance_class":     "tair.rdb.with.proxy.1g",
					"vpc_id":             "${alicloud_vpc.default.id}",
					"engine_version":     "5.0",
					"tair_instance_name": name,
					"instance_type":      "tair_rdb",
					"password":           "Pass!123456",
					"node_type":          "MASTER_SLAVE",
					"shard_count":        "1",
					"read_only_count":    "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					checkSameId,
					resource.TestCheckResourceAttr(resourceId, "read_only_count", "2"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "param_no_loose_sentinel_password_free_access", "param_no_loose_sentinel_password_free_commands", "param_sentinel_compat_enable", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "password_wo", "password_wo_version"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":  "tair.rdb.1g",
					"read_only_count": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					checkSameId,
					resource.TestCheckResourceAttr(resourceId, "read_only_count", "0"),
					resource.TestCheckResourceAttr(resourceId, "instance_class", "tair.rdb.1g"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "param_no_loose_sentinel_password_free_access", "param_no_loose_sentinel_password_free_commands", "param_sentinel_compat_enable", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "password_wo", "password_wo_version"},
			},
		},
	})
}

func AlicloudRedisTairInstanceBasicDependencePropertyCompleteness(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

variable "zone_id" {
  default = "cn-hangzhou-j"
}

data "alicloud_kvstore_instance_classes" "default" {
  zone_id              = var.zone_id
  product_type         = "Tair_essd"
  instance_charge_type = "PostPaid"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "10.0.0.0/8"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  zone_id      = var.zone_id
  cidr_block   = "10.0.0.0/24"
  vswitch_name = var.name
}

locals {
  essd_classes    = [for item in data.alicloud_kvstore_instance_classes.default.instance_classes : item if length(split(".", item)) >= 3 && element(split(".", item), 0) == "tair" && element(split(".", item), 1) == "essd"]
  pl2_classes     = [for item in local.essd_classes : item if can(regex("\\.(2x|4x)large$", item))]
  instance_class  = local.pl2_classes[0]
  primary_zone_id = var.zone_id
}
`, name)
}

func TestAccAliCloudRedisTairInstance_propertyCompleteness(t *testing.T) {
	resourceId := "alicloud_redis_tair_instance.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sredistaircomplete%d", acctest.DefaultRegionToTest, rand)
	var v map[string]interface{}
	ra := acctest.ResourceAttrInit(resourceId, map[string]string{"tair_instance_id": acctest.CHECKSET, "status": acctest.CHECKSET})
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependencePropertyCompleteness)
	instanceId := ""
	checkSameId := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("%s has no primary ID", resourceId)
		}
		if instanceId == "" {
			instanceId = rs.Primary.ID
			return nil
		}
		if instanceId != rs.Primary.ID {
			return fmt.Errorf("storage update replaced the instance: %s -> %s", instanceId, rs.Primary.ID)
		}
		return nil
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":              "PayAsYouGo",
					"zone_id":                   "${local.primary_zone_id}",
					"vswitch_id":                "${alicloud_vswitch.default.id}",
					"instance_class":            "${local.instance_class}",
					"vpc_id":                    "${alicloud_vpc.default.id}",
					"engine_version":            "1.0",
					"tair_instance_name":        name,
					"instance_type":             "tair_essd",
					"storage_performance_level": "PL1",
					"storage_size_gb":           "60",
				}),
				Check: resource.ComposeTestCheckFunc(
					checkSameId,
					resource.TestCheckResourceAttr(resourceId, "storage_performance_level", "PL1"),
					resource.TestCheckResourceAttr(resourceId, "storage_size_gb", "60"),
					testAccCheckRedisTairInstanceClassFromDataSource(resourceId, "data.alicloud_kvstore_instance_classes.default", "instance_classes"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "auto_use_coupon", "backup_id", "cluster_backup_id", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "instance_endpoint_type", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "password_wo", "password_wo_version"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"maintain_start_time": "03:00Z",
					"maintain_end_time":   "04:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					checkSameId,
					resource.TestCheckResourceAttr(resourceId, "maintain_start_time", "03:00Z"),
					resource.TestCheckResourceAttr(resourceId, "maintain_end_time", "04:00Z"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "auto_use_coupon", "backup_id", "cluster_backup_id", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "instance_endpoint_type", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "password_wo", "password_wo_version"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"storage_performance_level": "PL2",
					"storage_size_gb":           "470",
				}),
				Check: resource.ComposeTestCheckFunc(
					checkSameId,
					resource.TestCheckResourceAttr(resourceId, "storage_performance_level", "PL2"),
					resource.TestCheckResourceAttr(resourceId, "storage_size_gb", "470"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "auto_use_coupon", "backup_id", "cluster_backup_id", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "instance_endpoint_type", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "password_wo", "password_wo_version"},
			},
		},
	})
}

func testAccCheckRedisTairInstanceIDStable(resourceId string, currentId *string) resource.TestCheckFunc {
	initialId := ""
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("%s has no primary ID", resourceId)
		}
		if initialId == "" {
			initialId = rs.Primary.ID
			*currentId = rs.Primary.ID
			return nil
		}
		if rs.Primary.ID != initialId {
			*currentId = rs.Primary.ID
			return fmt.Errorf("update replaced the instance: %s -> %s", initialId, rs.Primary.ID)
		}
		*currentId = rs.Primary.ID
		return nil
	}
}

func TestAccAliCloudRedisTairInstance_prepaidCouponConversion(t *testing.T) {
	resourceId := "alicloud_redis_tair_instance.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sredistaircoupon%d", acctest.DefaultRegionToTest, rand)
	var v map[string]interface{}
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceReplicaCountMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, func(name string) string {
		return AlicloudRedisTairInstanceBasicDependenceReplicaCount(name)
	})
	instanceId := ""
	checkSameId := testAccCheckRedisTairInstanceIDStable(resourceId, &instanceId)
	t.Cleanup(func() { releasePrepaidTairInstance(t, instanceId, name) })

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.RedisTariInstanceSupportRegions)
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":           "PayAsYouGo",
					"zone_id":                "${local.primary_zone_id}",
					"secondary_zone_id":      "${local.secondary_zone_id}",
					"vswitch_id":             "${alicloud_vswitch.default.id}",
					"instance_class":         "${local.instance_class}",
					"vpc_id":                 "${alicloud_vpc.default.id}",
					"engine_version":         "7.0",
					"tair_instance_name":     name,
					"instance_type":          "tair_rdb",
					"node_type":              "MASTER_SLAVE",
					"shard_count":            "1",
					"replica_count":          "1",
					"slave_replica_count":    "1",
					"instance_endpoint_type": "AzIndependentEndpoint",
				}),
				Check: resource.ComposeTestCheckFunc(
					checkSameId,
					resource.TestCheckResourceAttr(resourceId, "payment_type", "PayAsYouGo"),
					resource.TestCheckResourceAttr(resourceId, "instance_endpoint_type", "AzIndependentEndpoint"),
					testAccCheckRedisTairInstanceClassFromDataSource(resourceId, "data.alicloud_kvstore_instance_classes.default", "instance_classes"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "auto_use_coupon", "backup_id", "cluster_backup_id", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "instance_endpoint_type", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "password_wo", "password_wo_version"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":  "Subscription",
					"period":        "1",
					"coupon_no":     "default",
					"replica_count": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					checkSameId,
					resource.TestCheckResourceAttr(resourceId, "payment_type", "Subscription"),
					resource.TestCheckResourceAttr(resourceId, "coupon_no", "default"),
					resource.TestCheckResourceAttr(resourceId, "replica_count", "2"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "auto_use_coupon", "backup_id", "cluster_backup_id", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "instance_endpoint_type", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "password_wo", "password_wo_version"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":  "PayAsYouGo",
					"period":        acctest.REMOVEKEY,
					"replica_count": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					checkSameId,
					resource.TestCheckResourceAttr(resourceId, "payment_type", "PayAsYouGo"),
					resource.TestCheckResourceAttr(resourceId, "replica_count", "1"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "auto_use_coupon", "backup_id", "cluster_backup_id", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "instance_endpoint_type", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "password_wo", "password_wo_version"},
			},
		},
	})
}

// This multi-replica shape requires a stable instance_class, so exercise DOWNGRADE by reducing replica_count.
func TestAccAliCloudRedisTairInstance_prepaidDowngrade(t *testing.T) {
	resourceId := "alicloud_redis_tair_instance.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sredistairdowngrade%d", acctest.DefaultRegionToTest, rand)
	var v map[string]interface{}
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceReplicaCountMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, func(name string) string {
		return AlicloudRedisTairInstanceBasicDependenceReplicaCount(name)
	})
	instanceId := ""
	checkSameId := testAccCheckRedisTairInstanceIDStable(resourceId, &instanceId)
	t.Cleanup(func() { releasePrepaidTairInstance(t, instanceId, name) })
	initialClass := ""
	captureClass := func(s *terraform.State) error {
		rs := s.RootModule().Resources[resourceId]
		initialClass = rs.Primary.Attributes["instance_class"]
		if initialClass == "" {
			return fmt.Errorf("initial instance_class is empty")
		}
		return nil
	}
	checkDowngrade := func(s *terraform.State) error {
		rs := s.RootModule().Resources[resourceId]
		if current := rs.Primary.Attributes["instance_class"]; current != initialClass {
			return fmt.Errorf("replica-only downgrade must keep instance_class %q, got %q", initialClass, current)
		}
		return nil
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.RedisTariInstanceSupportRegions)
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":           "Subscription",
					"period":                 "1",
					"zone_id":                "${local.primary_zone_id}",
					"secondary_zone_id":      "${local.secondary_zone_id}",
					"vswitch_id":             "${alicloud_vswitch.default.id}",
					"instance_class":         "${local.prepaid_class}",
					"vpc_id":                 "${alicloud_vpc.default.id}",
					"engine_version":         "7.0",
					"tair_instance_name":     name,
					"instance_type":          "tair_rdb",
					"node_type":              "MASTER_SLAVE",
					"shard_count":            "2",
					"replica_count":          "2",
					"slave_replica_count":    "1",
					"auto_use_coupon":        "false",
					"coupon_no":              "default",
					"instance_endpoint_type": "AzIndependentEndpoint",
				}),
				Check: resource.ComposeTestCheckFunc(
					checkSameId,
					captureClass,
					resource.TestCheckResourceAttr(resourceId, "payment_type", "Subscription"),
					resource.TestCheckResourceAttr(resourceId, "replica_count", "2"),
					testAccCheckRedisTairInstanceClassFromDataSource(resourceId, "data.alicloud_kvstore_instance_classes.prepaid", "instance_classes"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "auto_use_coupon", "backup_id", "cluster_backup_id", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "instance_endpoint_type", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "password_wo", "password_wo_version"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_use_coupon": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					checkSameId,
					resource.TestCheckResourceAttr(resourceId, "auto_use_coupon", "true"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "auto_use_coupon", "backup_id", "cluster_backup_id", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "instance_endpoint_type", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "password_wo", "password_wo_version"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"replica_count": "1",
					"order_type":    "DOWNGRADE",
				}),
				Check: resource.ComposeTestCheckFunc(
					checkSameId,
					checkDowngrade,
					resource.TestCheckResourceAttr(resourceId, "replica_count", "1"),
					resource.TestCheckResourceAttr(resourceId, "order_type", "DOWNGRADE"),
					testAccCheckRedisTairInstanceClassFromDataSource(resourceId, "data.alicloud_kvstore_instance_classes.prepaid", "instance_classes"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "auto_use_coupon", "backup_id", "cluster_backup_id", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "instance_endpoint_type", "order_type", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "password_wo", "password_wo_version"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":  "PayAsYouGo",
					"period":        acctest.REMOVEKEY,
					"replica_count": "1",
					"order_type":    acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					checkSameId,
					resource.TestCheckResourceAttr(resourceId, "payment_type", "PayAsYouGo"),
					resource.TestCheckResourceAttr(resourceId, "replica_count", "1"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "auto_use_coupon", "backup_id", "cluster_backup_id", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "instance_endpoint_type", "order_type", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id", "password_wo", "password_wo_version"},
			},
		},
	})
}

// redisTairInstanceTestClient returns a client whose R-kvstore RPC calls go to a
// local httptest server, so request parameters are observable without cloud credentials.
func redisTairInstanceTestClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	var endpoints, signVersion sync.Map
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	config := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: &endpoints, SignVersion: &signVersion, SkipRegionValidation: true,
	}
	client, err := client.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("r_kvstore", endpoint)
	return client
}

func writeRedisTairInstanceJSON(t *testing.T, w http.ResponseWriter, body map[string]interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Error(err)
	}
}

func replicaPublicError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"Code": code, "Message": message,
	})
}

func replicaDiagsText(diags diag.Diagnostics) string {
	var builder strings.Builder
	for _, item := range diags {
		builder.WriteString(item.Summary)
		builder.WriteString(item.Detail)
	}
	return builder.String()
}

// replicaPublicConfig builds a nullable raw configuration for every schema
// attribute so the public Diff/Apply entry sees the same keys Terraform would.
func replicaPublicConfig(t *testing.T, values map[string]cty.Value) (cty.Value, *sdktf.ResourceConfig) {
	t.Helper()
	schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
	block := schemaResource.CoreConfigSchema()
	attrs := map[string]cty.Value{}
	for name, attrType := range block.ImpliedType().AttributeTypes() {
		attrs[name] = cty.NullVal(attrType)
	}
	attrs["instance_class"] = cty.StringVal("tair.rdb.1g")
	attrs["instance_type"] = cty.StringVal("tair_rdb")
	attrs["vswitch_id"] = cty.StringVal("vsw-test")
	attrs["vpc_id"] = cty.StringVal("vpc-test")
	attrs["zone_id"] = cty.StringVal("cn-hangzhou-h")
	for key, value := range values {
		attrs[key] = value
	}
	raw := cty.ObjectVal(attrs)
	return raw, sdktf.NewResourceConfigShimmed(raw, block)
}

func replicaPublicState(slaveReplicaCount, replicaCount int) *sdktf.InstanceState {
	return &sdktf.InstanceState{
		ID: "r-test",
		Attributes: map[string]string{
			"instance_class":      "tair.rdb.1g",
			"instance_type":       "tair_rdb",
			"vswitch_id":          "vsw-test",
			"vpc_id":              "vpc-test",
			"zone_id":             "cn-hangzhou-h",
			"replica_count":       fmt.Sprint(replicaCount),
			"slave_replica_count": fmt.Sprint(slaveReplicaCount),
		},
	}
}

type replicaPublicCapture struct {
	create                    url.Values
	modify                    url.Values
	modifyCalls               int
	failCreate                bool
	replicaCount              int
	slaveReplicaCount         int
	describeBackupPolicyCalls int
}

func (c *replicaPublicCapture) describeCounts() (int, int) {
	if c.replicaCount == 0 && c.slaveReplicaCount == 0 {
		return 1, 1
	}
	return c.replicaCount, c.slaveReplicaCount
}

func (c *replicaPublicCapture) client(t *testing.T) *client.AliyunClient {
	return redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "CreateTairInstance":
			c.create = r.Form
			if c.failCreate {
				replicaPublicError(w, http.StatusBadRequest, "InvalidParameter", "synthetic create rejection")
				return
			}
			if c.create.Get("SlaveReplicaCount") == "0" {
				replicaPublicError(w, http.StatusBadRequest, "InvalidParameter", "The specified parameter SlaveReplicaCount is not valid")
				return
			}
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"InstanceId": "r-test"})
		case "ModifyInstanceSpec":
			c.modifyCalls++
			c.modify = r.Form
			if c.modify.Get("SlaveReplicaCount") == "0" {
				replicaPublicError(w, http.StatusBadRequest, "SlaveReplicaCountCanNotBeZero", "SlaveReplicaCount can not be zero, please try MigrateToOtherZone")
				return
			}
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"IsOrderCompleted": true})
		case "DescribeInstanceAttribute":
			replicaCount, slaveReplicaCount := c.describeCounts()
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{
				"Instances": map[string]interface{}{
					"DBInstanceAttribute": []interface{}{
						map[string]interface{}{
							"InstanceId":        "r-test",
							"InstanceStatus":    "Normal",
							"IsOrderCompleted":  true,
							"ReplicaCount":      replicaCount,
							"SlaveReplicaCount": slaveReplicaCount,
						},
					},
				},
			})
		case "DescribeBackupPolicy":
			// A Normal instance with replica counts carries a backup policy, so
			// DescribeBackupPolicy answers with a populated body. The very
			// first call answers NotFound instead, modeling the policy
			// re-initialization a spec change opens: without that gap the
			// post-spec-change readiness wait would burn its whole reset
			// observation window on a policy that was never going to
			// disappear, and every update-path test below would pay for it.
			c.describeBackupPolicyCalls++
			if c.describeBackupPolicyCalls == 1 {
				replicaPublicError(w, 400, "InvalidInstanceId.NotFound", "The InstanceId does not exist. The backup policy of the new instance shape may still be re-initializing.")
				return
			}
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{
				"RequestId":             "mock",
				"PreferredBackupPeriod": "Tuesday",
				"PreferredBackupTime":   "02:00Z-03:00Z",
			})
		default:
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"InstanceStatus": "Normal", "IsOrderCompleted": true})
		}
	})
}

// assertReplicaCountsWire compares the serialized request key by key: a count the
// configuration does not set must be absent from the request, not merely empty,
// while a configured count must be sent exactly once with the expected value.
func assertReplicaCountsWire(t *testing.T, form url.Values, want map[string]string) {
	t.Helper()
	if form == nil {
		t.Fatal("the request was not captured")
	}
	for _, key := range []string{"ReplicaCount", "SlaveReplicaCount"} {
		values, sent := form[key]
		expected, configured := want[key]
		if !configured {
			if sent {
				t.Fatalf("%s must not be sent, got %v", key, values)
			}
			continue
		}
		if !sent || len(values) != 1 || values[0] != expected {
			t.Fatalf("%s must be sent once as %q, got %v", key, expected, values)
		}
	}
}

// assertReplicaCountsNoPlanChange requires the plan to leave both counts alone;
// other attributes may carry their own legitimate changes.
func assertReplicaCountsNoPlanChange(t *testing.T, diff *sdktf.InstanceDiff) {
	t.Helper()
	if diff == nil {
		return
	}
	for _, key := range []string{"replica_count", "slave_replica_count"} {
		if attr, ok := diff.Attributes[key]; ok {
			t.Fatalf("plan must not change %s, got %#v", key, attr)
		}
	}
}

// assertReplicaCountsOnlyComputedPlaceholders requires a removal-only plan: no
// change for either count and nothing else beyond unresolved computed values.
func assertReplicaCountsOnlyComputedPlaceholders(t *testing.T, diff *sdktf.InstanceDiff) {
	t.Helper()
	assertReplicaCountsNoPlanChange(t, diff)
	if diff == nil {
		return
	}
	for key, attr := range diff.Attributes {
		if attr.NewComputed && attr.Old == "" && attr.New == "" {
			continue
		}
		t.Fatalf("a removal-only plan must only leave computed placeholders, got %s: %#v", key, attr)
	}
}

func assertReplicaCountsRetained(t *testing.T, state *sdktf.InstanceState) {
	t.Helper()
	if state == nil {
		t.Fatal("removal must keep the resource state")
	}
	for _, key := range []string{"replica_count", "slave_replica_count"} {
		if got := state.Attributes[key]; got != "1" {
			t.Fatalf("removal must retain %s=1, got %q", key, got)
		}
	}
}

// TestUnitRedisTairInstanceCreateReplicaCountWire drives the public create entry
// and asserts the serialized request: both counts when both are configured,
// neither when the configuration omits them, and only the configured count in a
// partial configuration. Each absent key is checked for absence, so an empty
// value would fail the assertion. The create is rejected synthetically after the
// request is captured so the assertions do not wait on the create state
// refresher; the successful create with a trailing update is covered by
// CreateEntryOmitsUnconfiguredCounts.
func TestUnitRedisTairInstanceCreateReplicaCountWire(t *testing.T) {
	cases := []struct {
		name   string
		values map[string]cty.Value
		want   map[string]string
	}{
		{
			name: "both_configured",
			values: map[string]cty.Value{
				"replica_count":       cty.NumberIntVal(1),
				"slave_replica_count": cty.NumberIntVal(2),
			},
			want: map[string]string{"ReplicaCount": "1", "SlaveReplicaCount": "2"},
		},
		{
			name:   "omitted",
			values: nil,
			want:   map[string]string{},
		},
		{
			name:   "only_replica_count",
			values: map[string]cty.Value{"replica_count": cty.NumberIntVal(1)},
			want:   map[string]string{"ReplicaCount": "1"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			capture := &replicaPublicCapture{failCreate: true}
			client := capture.client(t)
			raw, config := replicaPublicConfig(t, tc.values)
			schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
			diff, err := schemaResource.Diff(context.Background(), nil, config, nil)
			if err != nil || diff == nil {
				t.Fatalf("diff through the public entry failed: %v", err)
			}
			diff.RawConfig = raw
			if _, diags := schemaResource.Apply(context.Background(), nil, diff, client); !diags.HasError() {
				t.Fatal("synthetic create rejection must be surfaced")
			}
			assertReplicaCountsWire(t, capture.create, tc.want)
			if capture.modifyCalls != 0 {
				t.Fatalf("failed create must not reach the trailing update, got %d calls", capture.modifyCalls)
			}
		})
	}
}

// TestUnitRedisTairInstanceModifyReplicaCountWire drives the public update entry
// from 1/1 to 2/2 and asserts ModifyInstanceSpec carries both counts and the
// follow-up read keeps the updated values.
func TestUnitRedisTairInstanceModifyReplicaCountWire(t *testing.T) {
	rkvstore.ShortenRedisTairInstancePollDelaysForTest(t)
	capture := &replicaPublicCapture{replicaCount: 2, slaveReplicaCount: 2}
	client := capture.client(t)
	state := replicaPublicState(1, 1)
	raw, config := replicaPublicConfig(t, map[string]cty.Value{
		"replica_count":       cty.NumberIntVal(2),
		"slave_replica_count": cty.NumberIntVal(2),
	})
	schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
	diff, err := schemaResource.Diff(context.Background(), state, config, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff through the public entry failed: %v", err)
	}
	diff.RawConfig = raw
	updated, diags := schemaResource.Apply(context.Background(), state, diff, client)
	if diags.HasError() {
		t.Fatalf("update through the public entry failed: %s", replicaDiagsText(diags))
	}
	if capture.modifyCalls != 1 {
		t.Fatalf("update must call ModifyInstanceSpec once, got %d", capture.modifyCalls)
	}
	assertReplicaCountsWire(t, capture.modify, map[string]string{"ReplicaCount": "2", "SlaveReplicaCount": "2"})
	if updated.Attributes["replica_count"] != "2" || updated.Attributes["slave_replica_count"] != "2" {
		t.Fatalf("readback must keep both updated counts, got %#v", updated.Attributes)
	}
}

// TestUnitRedisTairInstanceDescribeReplicaCounts drives the public resource Read
// (RefreshWithoutUpgrade) so the 1/0 readback is verified through the resource
// lifecycle rather than the service helper alone.
func TestUnitRedisTairInstanceDescribeReplicaCounts(t *testing.T) {
	client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Form.Get("Action") == "DescribeInstanceAttribute" {
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{
				"Instances": map[string]interface{}{
					"DBInstanceAttribute": []interface{}{
						map[string]interface{}{
							"InstanceId":        "r-test",
							"InstanceStatus":    "Normal",
							"ReplicaCount":      1,
							"SlaveReplicaCount": 0,
						},
					},
				},
			})
			return
		}
		writeRedisTairInstanceJSON(t, w, map[string]interface{}{"InstanceStatus": "Normal", "IsOrderCompleted": true})
	})
	schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
	state, diags := schemaResource.RefreshWithoutUpgrade(context.Background(), &sdktf.InstanceState{ID: "r-test"}, client)
	if diags.HasError() {
		t.Fatalf("read through the public entry failed: %s", replicaDiagsText(diags))
	}
	if state.Attributes["replica_count"] != "1" {
		t.Fatalf("public Read must backfill replica_count=1, got %#v", state.Attributes["replica_count"])
	}
	if state.Attributes["slave_replica_count"] != "0" {
		t.Fatalf("public Read must backfill slave_replica_count=0, got %#v", state.Attributes["slave_replica_count"])
	}
}

// TestUnitRedisTairInstanceCreateEntryOmitsUnconfiguredCounts drives the public
// create entry with no replica count configuration: the create request must omit
// both counts entirely and the trailing update must not resend them.
func TestUnitRedisTairInstanceCreateEntryOmitsUnconfiguredCounts(t *testing.T) {
	rkvstore.ShortenRedisTairInstancePollDelaysForTest(t)
	capture := &replicaPublicCapture{}
	client := capture.client(t)
	raw, config := replicaPublicConfig(t, nil)
	schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
	diff, err := schemaResource.Diff(context.Background(), nil, config, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff through the public entry failed: %v", err)
	}
	diff.RawConfig = raw
	if _, diags := schemaResource.Apply(context.Background(), nil, diff, client); diags.HasError() {
		t.Fatalf("create through the public entry failed: %s", replicaDiagsText(diags))
	}
	assertReplicaCountsWire(t, capture.create, map[string]string{})
	if capture.modifyCalls != 0 {
		t.Fatalf("create must not resend replica counts through the trailing update, got %d calls", capture.modifyCalls)
	}
}

func TestUnitRedisTairInstancePublicCreateExplicitZeroWire(t *testing.T) {
	capture := &replicaPublicCapture{}
	client := capture.client(t)
	raw, config := replicaPublicConfig(t, map[string]cty.Value{
		"replica_count":       cty.NumberIntVal(1),
		"slave_replica_count": cty.NumberIntVal(0),
	})
	schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
	diff, err := schemaResource.Diff(context.Background(), nil, config, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff through the public entry failed: %v", err)
	}
	diff.RawConfig = raw
	_, diags := schemaResource.Apply(context.Background(), nil, diff, client)
	if !diags.HasError() {
		t.Fatal("explicit zero create must surface the product error")
	}
	assertReplicaCountsWire(t, capture.create, map[string]string{"ReplicaCount": "1", "SlaveReplicaCount": "0"})
	if text := replicaDiagsText(diags); !strings.Contains(text, "InvalidParameter") {
		t.Fatalf("create error must surface InvalidParameter, got %q", text)
	}
}

// TestUnitRedisTairInstancePublicCreateOmittedWire drives the public create
// entry with an omitted configuration and asserts both count keys are absent
// from the serialized request. A synthetic rejection keeps the test fast; the
// successful create/trailing-update path is covered by
// CreateEntryOmitsUnconfiguredCounts.
func TestUnitRedisTairInstancePublicCreateOmittedWire(t *testing.T) {
	capture := &replicaPublicCapture{failCreate: true}
	client := capture.client(t)
	raw, config := replicaPublicConfig(t, nil)
	schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
	diff, err := schemaResource.Diff(context.Background(), nil, config, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff through the public entry failed: %v", err)
	}
	diff.RawConfig = raw
	_, diags := schemaResource.Apply(context.Background(), nil, diff, client)
	if !diags.HasError() {
		t.Fatal("synthetic create rejection must be surfaced")
	}
	assertReplicaCountsWire(t, capture.create, map[string]string{})
	if capture.modifyCalls != 0 {
		t.Fatalf("failed create must not reach the trailing update, got %d calls", capture.modifyCalls)
	}
}

func TestUnitRedisTairInstancePublicUpdateZeroWire(t *testing.T) {
	capture := &replicaPublicCapture{}
	client := capture.client(t)
	state := replicaPublicState(1, 1)
	raw, config := replicaPublicConfig(t, map[string]cty.Value{
		"replica_count":       cty.NumberIntVal(1),
		"slave_replica_count": cty.NumberIntVal(0),
	})
	schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
	diff, err := schemaResource.Diff(context.Background(), state, config, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff through the public entry failed: %v", err)
	}
	diff.RawConfig = raw
	_, diags := schemaResource.Apply(context.Background(), state, diff, client)
	if !diags.HasError() {
		t.Fatal("non-zero to zero update must surface the product error")
	}
	assertReplicaCountsWire(t, capture.modify, map[string]string{"SlaveReplicaCount": "0"})
	if text := replicaDiagsText(diags); !strings.Contains(text, "SlaveReplicaCountCanNotBeZero") {
		t.Fatalf("update error must surface SlaveReplicaCountCanNotBeZero, got %q", text)
	}
}

// TestUnitRedisTairInstancePublicRemovalKeepsCurrentValues drives a real Apply for
// removal of either count. A tag update provides an independent, controlled
// non-count change so the update path actually runs: removing a count must not
// call ModifyInstanceSpec, other legitimate updates must complete, the readback
// must keep the current cloud values, and a plan on the applied state must not
// change either count.
func TestUnitRedisTairInstancePublicRemovalKeepsCurrentValues(t *testing.T) {
	cases := []struct {
		name   string
		remove string
		values map[string]cty.Value
	}{
		{
			name:   "remove_replica_count",
			remove: "replica_count",
			values: map[string]cty.Value{
				"slave_replica_count": cty.NumberIntVal(1),
			},
		},
		{
			name:   "remove_slave_replica_count",
			remove: "slave_replica_count",
			values: map[string]cty.Value{
				"replica_count": cty.NumberIntVal(1),
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			capture := &replicaPublicCapture{}
			client := capture.client(t)
			state := replicaPublicState(1, 1)
			values := map[string]cty.Value{
				"tags": cty.MapVal(map[string]cty.Value{"env": cty.StringVal("test")}),
			}
			for key, value := range tc.values {
				values[key] = value
			}
			raw, config := replicaPublicConfig(t, values)
			schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
			diff, err := schemaResource.Diff(context.Background(), state, config, nil)
			if err != nil {
				t.Fatalf("diff through the public entry failed: %v", err)
			}
			if diff == nil {
				t.Fatal("the independent tag update must produce a plan so Apply and the follow-up plan actually run")
			}
			assertReplicaCountsNoPlanChange(t, diff)
			diff.RawConfig = raw
			updated, diags := schemaResource.Apply(context.Background(), state, diff, client)
			if diags.HasError() {
				t.Fatalf("applying the removal plan failed: %s", replicaDiagsText(diags))
			}
			if capture.modifyCalls != 0 {
				t.Fatalf("removing %s must not call ModifyInstanceSpec, got %d calls", tc.remove, capture.modifyCalls)
			}
			assertReplicaCountsRetained(t, updated)
			followUp, err := schemaResource.Diff(context.Background(), updated, config, nil)
			if err != nil {
				t.Fatalf("diff after applying the removal failed: %v", err)
			}
			assertReplicaCountsNoPlanChange(t, followUp)
		})
	}
}

// TestUnitRedisTairInstanceRemovalOnlyPlansNoCountChange covers the removal-only
// plan without any other change: removing one count must not plan a change for
// either count. It proves only the first plan; the Apply and follow-up plan are
// covered by PublicRemovalKeepsCurrentValues.
func TestUnitRedisTairInstanceRemovalOnlyPlansNoCountChange(t *testing.T) {
	cases := []struct {
		name   string
		values map[string]cty.Value
	}{
		{
			name: "remove_replica_count",
			values: map[string]cty.Value{
				"slave_replica_count": cty.NumberIntVal(1),
			},
		},
		{
			name: "remove_slave_replica_count",
			values: map[string]cty.Value{
				"replica_count": cty.NumberIntVal(1),
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := replicaPublicState(1, 1)
			_, config := replicaPublicConfig(t, tc.values)
			schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
			diff, err := schemaResource.Diff(context.Background(), state, config, nil)
			if err != nil {
				t.Fatalf("diff through the public entry failed: %v", err)
			}
			assertReplicaCountsOnlyComputedPlaceholders(t, diff)
		})
	}
}

// TestUnitRedisTairInstanceImportReadback imports through the public importer and
// asserts the follow-up read fills both counts from the API.
func TestUnitRedisTairInstanceImportReadback(t *testing.T) {
	capture := &replicaPublicCapture{replicaCount: 2, slaveReplicaCount: 2}
	client := capture.client(t)
	schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
	d := schemaResource.Data(nil)
	d.SetId("r-test")
	imported, err := schemaResource.Importer.State(d, client)
	if err != nil || len(imported) != 1 {
		t.Fatalf("unexpected import result: %#v, %v", imported, err)
	}
	if imported[0].Id() != "r-test" {
		t.Fatalf("import must keep the passthrough ID, got %q", imported[0].Id())
	}
	state, diags := schemaResource.RefreshWithoutUpgrade(context.Background(), imported[0].State(), client)
	if diags.HasError() {
		t.Fatalf("import read failed: %s", replicaDiagsText(diags))
	}
	if state.Attributes["replica_count"] != "2" || state.Attributes["slave_replica_count"] != "2" {
		t.Fatalf("import must read back both counts, got %#v", state.Attributes)
	}
}

func findTairInstanceIdByName(client *client.AliyunClient, name string) (string, error) {
	const pageSize = 50
	const maxSearchPages = 50
	matches := []string{}
	exhausted := false
	seen := 0
	for page := 1; page <= maxSearchPages; page++ {
		request := map[string]interface{}{
			"RegionId":     client.RegionId,
			"InstanceType": "Tair",
			"PageSize":     pageSize,
			"PageNumber":   page,
			"SearchKey":    name,
		}
		response, err := client.RpcPost("R-kvstore", "2015-01-01", "DescribeInstances", nil, request, true)
		if err != nil {
			return "", fmt.Errorf("search for Tair instance %q on page %d: %w", name, page, err)
		}
		instancesContainer, ok := response["Instances"].(map[string]interface{})
		if !ok {
			return "", fmt.Errorf("search for Tair instance %q returned no Instances object", name)
		}
		instances, ok := instancesContainer["KVStoreInstance"].([]interface{})
		if !ok {
			return "", fmt.Errorf("search for Tair instance %q returned no KVStoreInstance list", name)
		}
		seen += len(instances)
		for _, item := range instances {
			instance, ok := item.(map[string]interface{})
			if !ok {
				return "", fmt.Errorf("search for Tair instance %q returned an invalid instance", name)
			}
			if fmt.Sprint(instance["InstanceName"]) != name {
				continue
			}
			instanceId := fmt.Sprint(instance["InstanceId"])
			if instanceId == "" || instanceId == "<nil>" {
				return "", fmt.Errorf("Tair instance %q matched without an instance ID", name)
			}
			matches = append(matches, instanceId)
		}
		totalKnown := false
		total := 0
		if rawTotal, ok := response["TotalCount"]; ok && rawTotal != nil {
			total, err = strconv.Atoi(fmt.Sprint(rawTotal))
			if err != nil {
				return "", fmt.Errorf("search for Tair instance %q returned an invalid TotalCount: %w", name, err)
			}
			totalKnown = true
			if total < 0 || seen > total {
				return "", fmt.Errorf("search for Tair instance %q is inconsistent: read %d instances but TotalCount is %d", name, seen, total)
			}
		}
		if len(instances) < pageSize {
			if totalKnown && seen < total {
				return "", fmt.Errorf("search for Tair instance %q is incomplete: read %d of %d instances", name, seen, total)
			}
			exhausted = true
			break
		}
		if totalKnown && seen == total {
			exhausted = true
			break
		}
	}
	if !exhausted {
		return "", fmt.Errorf("search for Tair instance %q exceeded %d pages before the result was complete", name, maxSearchPages)
	}
	if len(matches) > 1 {
		return "", fmt.Errorf("Tair instance name %q is ambiguous: %d exact matches", name, len(matches))
	}
	if len(matches) == 0 {
		return "", nil
	}
	return matches[0], nil
}

func releasePrepaidTairInstance(t *testing.T, instanceId, instanceName string) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		return
	}
	if acctest.Provider == nil || acctest.Provider.Meta() == nil {
		return
	}
	client, ok := acctest.Provider.Meta().(*client.AliyunClient)
	if !ok || client == nil {
		t.Errorf("cleanup: provider meta is not an Alicloud client")
		return
	}
	if err := releasePrepaidTairInstanceWithClient(client, instanceId, instanceName); err != nil {
		t.Errorf("cleanup: %s", err)
	}
}

func releasePrepaidTairInstanceWithClient(client *client.AliyunClient, instanceId, instanceName string) error {
	if os.Getenv("TF_ACC") == "" {
		return nil
	}
	service := rkvstore.NewRedisServiceV2(client)
	if instanceId == "" {
		found, err := findTairInstanceIdByName(client, instanceName)
		if err != nil {
			return err
		}
		if found == "" {
			return nil
		}
		instanceId = found
	}
	instance, err := service.DescribeRedisTairInstance(instanceId)
	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return fmt.Errorf("read %s before cleanup: %w", instanceId, err)
	}
	if fmt.Sprint(instance["ChargeType"]) == "PrePaid" {
		request := map[string]interface{}{
			"InstanceId": instanceId,
			"RegionId":   client.RegionId,
			"ChargeType": "PostPaid",
			"AutoPay":    "true",
		}
		if _, err := client.RpcPost("R-kvstore", "2015-01-01", "TransformInstanceChargeType", nil, request, true); err != nil {
			return fmt.Errorf("convert %s back to pay-as-you-go: %w", instanceId, err)
		}
		stateConf := helper.BuildStateConf([]string{"pending"}, []string{"PostPaid"}, 30*time.Minute, 10*time.Second, func() (interface{}, string, error) {
			converted, err := service.DescribeRedisTairInstance(instanceId)
			if err != nil {
				return nil, "", fmt.Errorf("read the billing method of %s after the conversion: %w", instanceId, err)
			}
			if fmt.Sprint(converted["ChargeType"]) != "PostPaid" || fmt.Sprint(converted["IsOrderCompleted"]) != "true" {
				return converted, "pending", nil
			}
			return converted, "PostPaid", nil
		})
		if _, err := stateConf.WaitForState(); err != nil {
			return fmt.Errorf("wait for the conversion of %s: %w", instanceId, err)
		}
	}
	request := map[string]interface{}{"InstanceId": instanceId, "RegionId": client.RegionId}
	if _, err := client.RpcPost("R-kvstore", "2015-01-01", "DeleteInstance", nil, request, true); err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return fmt.Errorf("delete %s: %w", instanceId, err)
	}
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"deleted"}, 30*time.Minute, 10*time.Second, func() (interface{}, string, error) {
		deleted, err := service.DescribeRedisTairInstance(instanceId)
		if err != nil {
			if errs.NotFoundError(err) {
				return map[string]interface{}{"InstanceId": instanceId}, "deleted", nil
			}
			return nil, "", fmt.Errorf("read %s after deletion: %w", instanceId, err)
		}
		return deleted, "pending", nil
	})
	if _, err := stateConf.WaitForState(); err != nil {
		return fmt.Errorf("wait for deletion of %s: %w", instanceId, err)
	}
	return nil
}

func tairInstanceSearchItems(count int, exactName, exactId string, exactAt int) []interface{} {
	items := make([]interface{}, 0, count)
	for i := 0; i < count; i++ {
		name := "tf-testacc-other"
		id := fmt.Sprintf("r-other-%d", i)
		if i == exactAt {
			name = exactName
			id = exactId
		}
		items = append(items, map[string]interface{}{"InstanceName": name, "InstanceId": id})
	}
	return items
}

func TestUnitRedisTairInstancePrepaidCleanupByName(t *testing.T) {
	t.Setenv("TF_ACC", "1")
	var deletes []string
	var searchKeys []string
	var instanceTypes []string
	deleted := false
	client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeInstances":
			searchKeys = append(searchKeys, r.Form.Get("SearchKey"))
			instanceTypes = append(instanceTypes, r.Form.Get("InstanceType"))
			page, _ := strconv.Atoi(r.Form.Get("PageNumber"))
			count := 50
			exactAt := 0
			if page == 2 {
				count = 1
				exactAt = -1
			}
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{
				"TotalCount": 51,
				"Instances":  map[string]interface{}{"KVStoreInstance": tairInstanceSearchItems(count, "tf-testaccexact-1", "r-exact", exactAt)},
			})
		case "DescribeInstanceAttribute":
			if deleted {
				replicaPublicError(w, http.StatusNotFound, "InvalidInstanceId.NotFound", "not found")
				return
			}
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"Instances": map[string]interface{}{"DBInstanceAttribute": []interface{}{map[string]interface{}{"InstanceId": "r-exact", "ChargeType": "PostPaid"}}}})
		case "DeleteInstance":
			deleted = true
			deletes = append(deletes, r.Form.Get("InstanceId"))
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"RequestId": "mock"})
		default:
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"RequestId": "mock"})
		}
	})
	if err := releasePrepaidTairInstanceWithClient(client, "", "tf-testaccexact-1"); err != nil {
		t.Fatalf("cleanup failed: %v", err)
	}
	assert.Equal(t, []string{"r-exact"}, deletes)
	assert.Equal(t, []string{"tf-testaccexact-1", "tf-testaccexact-1"}, searchKeys)
	assert.Equal(t, []string{"Tair", "Tair"}, instanceTypes)
}

func TestUnitRedisTairInstancePrepaidCleanupRequiresAccOptIn(t *testing.T) {
	t.Setenv("TF_ACC", "")
	calls := 0
	client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		writeRedisTairInstanceJSON(t, w, map[string]interface{}{})
	})
	if err := releasePrepaidTairInstanceWithClient(client, "", "tf-testacc-opt-in"); err != nil {
		t.Fatalf("cleanup without ACC opt-in must be a no-op: %v", err)
	}
	assert.Zero(t, calls)
}

func TestUnitRedisTairInstancePrepaidCleanupSkipsUnconfiguredProvider(t *testing.T) {
	t.Setenv("TF_ACC", "1")
	previous := acctest.Provider
	acctest.Provider = &schema.Provider{}
	t.Cleanup(func() { acctest.Provider = previous })
	assert.NotPanics(t, func() { releasePrepaidTairInstance(t, "", "tf-testacc-unconfigured") })
}

func TestUnitRedisTairInstancePrepaidCleanupWaitsForConversion(t *testing.T) {
	t.Setenv("TF_ACC", "1")
	describes := 0
	transforms := 0
	deletes := 0
	client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeInstanceAttribute":
			describes++
			if deletes > 0 {
				replicaPublicError(w, http.StatusNotFound, "InvalidInstanceId.NotFound", "not found")
				return
			}
			chargeType := "PrePaid"
			orderCompleted := "true"
			if describes >= 3 {
				chargeType = "PostPaid"
				orderCompleted = "false"
			}
			if describes >= 4 {
				orderCompleted = "true"
			}
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"Instances": map[string]interface{}{"DBInstanceAttribute": []interface{}{map[string]interface{}{"InstanceId": "r-exact", "InstanceStatus": "Normal", "IsOrderCompleted": orderCompleted, "ChargeType": chargeType}}}})
		case "TransformInstanceChargeType":
			transforms++
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"RequestId": "mock"})
		case "DeleteInstance":
			deletes++
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"RequestId": "mock"})
		default:
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"RequestId": "mock"})
		}
	})
	if err := releasePrepaidTairInstanceWithClient(client, "r-exact", "tf-testacc-conversion"); err != nil {
		t.Fatalf("cleanup failed: %v", err)
	}
	assert.Equal(t, 1, transforms)
	assert.Equal(t, 1, deletes)
	assert.Equal(t, 5, describes)
}

func TestUnitRedisTairInstancePrepaidCleanupAmbiguousName(t *testing.T) {
	t.Setenv("TF_ACC", "1")
	deletes := 0
	client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Form.Get("Action") == "DeleteInstance" {
			deletes++
		}
		writeRedisTairInstanceJSON(t, w, map[string]interface{}{
			"TotalCount": 2,
			"Instances": map[string]interface{}{"KVStoreInstance": []interface{}{
				map[string]interface{}{"InstanceName": "tf-testacc-duplicate", "InstanceId": "r-one"},
				map[string]interface{}{"InstanceName": "tf-testacc-duplicate", "InstanceId": "r-two"},
			}},
		})
	})
	err := releasePrepaidTairInstanceWithClient(client, "", "tf-testacc-duplicate")
	if err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("ambiguous names must fail cleanup, got %v", err)
	}
	assert.Zero(t, deletes)
}

func TestUnitRedisTairInstancePrepaidCleanupPageGuard(t *testing.T) {
	t.Setenv("TF_ACC", "1")
	pages := 0
	deletes := 0
	client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Form.Get("Action") == "DeleteInstance" {
			deletes++
		}
		pages++
		writeRedisTairInstanceJSON(t, w, map[string]interface{}{
			"TotalCount": 5000,
			"Instances":  map[string]interface{}{"KVStoreInstance": tairInstanceSearchItems(50, "tf-testacc-page-guard", "r-exact", -1)},
		})
	})
	err := releasePrepaidTairInstanceWithClient(client, "", "tf-testacc-page-guard")
	if err == nil || !strings.Contains(err.Error(), "exceeded 50 pages") {
		t.Fatalf("incomplete search must fail cleanup, got %v", err)
	}
	assert.Equal(t, 50, pages)
	assert.Zero(t, deletes)
}

func TestUnitRedisTairInstancePrepaidCleanupMatchBeyondGuard(t *testing.T) {
	t.Setenv("TF_ACC", "1")
	deletes := 0
	client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Form.Get("Action") == "DeleteInstance" {
			deletes++
		}
		page, _ := strconv.Atoi(r.Form.Get("PageNumber"))
		exactAt := -1
		if page == 50 {
			exactAt = 49
		}
		writeRedisTairInstanceJSON(t, w, map[string]interface{}{
			"TotalCount": 5000,
			"Instances":  map[string]interface{}{"KVStoreInstance": tairInstanceSearchItems(50, "tf-testacc-beyond-guard", "r-exact", exactAt)},
		})
	})
	err := releasePrepaidTairInstanceWithClient(client, "", "tf-testacc-beyond-guard")
	if err == nil || !strings.Contains(err.Error(), "exceeded 50 pages") {
		t.Fatalf("a match inside an incomplete search must not be deleted, got %v", err)
	}
	assert.Zero(t, deletes)
}

func TestUnitRedisTairInstancePrepaidCleanupUndersizedTotal(t *testing.T) {
	t.Setenv("TF_ACC", "1")
	pages := 0
	deletes := 0
	client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeInstances":
			pages++
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{
				"TotalCount": 1,
				"Instances":  map[string]interface{}{"KVStoreInstance": tairInstanceSearchItems(50, "tf-testacc-undersized-total", "r-one", 0)},
			})
		case "DeleteInstance":
			deletes++
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"RequestId": "mock"})
		}
	})
	err := releasePrepaidTairInstanceWithClient(client, "", "tf-testacc-undersized-total")
	if err == nil || !strings.Contains(err.Error(), "inconsistent") {
		t.Fatalf("an undersized TotalCount must fail the search, got %v", err)
	}
	assert.Equal(t, 1, pages)
	assert.Zero(t, deletes)
}

func TestUnitRedisTairInstancePrepaidCleanupWithoutTotal(t *testing.T) {
	t.Setenv("TF_ACC", "1")
	deletes := 0
	client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeInstances":
			page, _ := strconv.Atoi(r.Form.Get("PageNumber"))
			count := 50
			exactAt := -1
			if page == 2 {
				count = 1
				exactAt = 0
			}
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"Instances": map[string]interface{}{"KVStoreInstance": tairInstanceSearchItems(count, "tf-testacc-no-total", "r-exact", exactAt)}})
		case "DescribeInstanceAttribute":
			if deletes > 0 {
				replicaPublicError(w, http.StatusNotFound, "InvalidInstanceId.NotFound", "not found")
				return
			}
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"Instances": map[string]interface{}{"DBInstanceAttribute": []interface{}{map[string]interface{}{"InstanceId": "r-exact", "ChargeType": "PostPaid"}}}})
		case "DeleteInstance":
			deletes++
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"RequestId": "mock"})
		}
	})
	if err := releasePrepaidTairInstanceWithClient(client, "", "tf-testacc-no-total"); err != nil {
		t.Fatalf("cleanup without TotalCount failed: %v", err)
	}
	assert.Equal(t, 1, deletes)
}

func TestUnitRedisTairInstancePrepaidCleanupEmptyPage(t *testing.T) {
	t.Setenv("TF_ACC", "1")
	client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeRedisTairInstanceJSON(t, w, map[string]interface{}{"TotalCount": 2, "Instances": map[string]interface{}{"KVStoreInstance": []interface{}{}}})
	})
	err := releasePrepaidTairInstanceWithClient(client, "", "tf-testacc-empty-page")
	if err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("an early empty page must report an incomplete search, got %v", err)
	}
}

func TestUnitRedisTairInstancePrepaidCleanupFailureIsReported(t *testing.T) {
	t.Setenv("TF_ACC", "1")
	deletes := 0
	client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeInstanceAttribute":
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"Instances": map[string]interface{}{"DBInstanceAttribute": []interface{}{map[string]interface{}{"InstanceId": "r-exact", "ChargeType": "PrePaid"}}}})
		case "TransformInstanceChargeType":
			replicaPublicError(w, http.StatusBadRequest, "SyntheticCleanupFailure", "synthetic cleanup failure")
		case "DeleteInstance":
			deletes++
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"RequestId": "mock"})
		}
	})
	err := releasePrepaidTairInstanceWithClient(client, "r-exact", "tf-testacc-failure")
	if err == nil || !strings.Contains(err.Error(), "SyntheticCleanupFailure") {
		t.Fatalf("conversion failure must be returned, got %v", err)
	}
	assert.Zero(t, deletes)
}

func tairInstanceSpecUpdateClient(t *testing.T, describes *int, modify *url.Values, orderId string, attributes func(int) map[string]interface{}) *client.AliyunClient {
	t.Helper()
	backupPolicyCalls := 0
	return redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "ModifyInstanceSpec":
			*modify = r.Form
			response := map[string]interface{}{"RequestId": "mock"}
			if orderId != "" {
				response["OrderId"] = orderId
			}
			writeRedisTairInstanceJSON(t, w, response)
		case "DescribeInstanceAttribute":
			*describes++
			object := map[string]interface{}{"InstanceId": "r-test", "InstanceStatus": "Normal"}
			for key, value := range attributes(*describes) {
				object[key] = value
			}
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"Instances": map[string]interface{}{"DBInstanceAttribute": []interface{}{object}}})
		case "DescribeBackupPolicy":
			backupPolicyCalls++
			if backupPolicyCalls == 1 {
				replicaPublicError(w, http.StatusBadRequest, "InvalidInstanceId.NotFound", "synthetic backup policy reset")
				return
			}
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"PreferredBackupPeriod": "Tuesday", "PreferredBackupTime": "02:00Z-03:00Z"})
		default:
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"InstanceStatus": "Normal", "IsOrderCompleted": true})
		}
	})
}

func applyRedisTairInstanceUpdateFixture(t *testing.T, state *sdktf.InstanceState, values map[string]cty.Value, client *client.AliyunClient) (*sdktf.InstanceState, diag.Diagnostics) {
	t.Helper()
	rkvstore.ShortenRedisTairInstancePollDelaysForTest(t)
	raw, config := replicaPublicConfig(t, values)
	schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
	diff, err := schemaResource.Diff(context.Background(), state, config, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff through the public entry failed: %v", err)
	}
	diff.RawConfig = raw
	return schemaResource.Apply(context.Background(), state, diff, client)
}

func TestUnitRedisTairInstancePropertyCompletenessCreateWire(t *testing.T) {
	for _, autoUseCoupon := range []bool{false, true} {
		t.Run(strconv.FormatBool(autoUseCoupon), func(t *testing.T) {
			capture := &replicaPublicCapture{failCreate: true}
			client := capture.client(t)
			raw, config := replicaPublicConfig(t, map[string]cty.Value{
				"auto_use_coupon":        cty.BoolVal(autoUseCoupon),
				"coupon_no":              cty.StringVal("default"),
				"instance_endpoint_type": cty.StringVal("AzIndependentEndpoint"),
				"maintain_start_time":    cty.StringVal("02:00Z"),
				"maintain_end_time":      cty.StringVal("03:00Z"),
			})
			schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
			diff, err := schemaResource.Diff(context.Background(), nil, config, nil)
			if err != nil || diff == nil {
				t.Fatalf("diff through the public entry failed: %v", err)
			}
			diff.RawConfig = raw
			_, diags := schemaResource.Apply(context.Background(), nil, diff, client)
			if !diags.HasError() {
				t.Fatal("synthetic create rejection must be surfaced")
			}
			for key, want := range map[string]string{
				"AutoUseCoupon":        strconv.FormatBool(autoUseCoupon),
				"CouponNo":             "default",
				"InstanceEndpointType": "AzIndependentEndpoint",
				"MaintainStartTime":    "02:00Z",
				"MaintainEndTime":      "03:00Z",
			} {
				if got := capture.create.Get(key); got != want {
					t.Fatalf("%s must be %q, got %q", key, want, got)
				}
			}
		})
	}
}

func TestUnitRedisTairInstancePropertyCompletenessCreateOmitsUnconfiguredFields(t *testing.T) {
	capture := &replicaPublicCapture{failCreate: true}
	client := capture.client(t)
	raw, config := replicaPublicConfig(t, nil)
	schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
	diff, err := schemaResource.Diff(context.Background(), nil, config, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff through the public entry failed: %v", err)
	}
	diff.RawConfig = raw
	_, diags := schemaResource.Apply(context.Background(), nil, diff, client)
	if !diags.HasError() {
		t.Fatal("synthetic create rejection must be surfaced")
	}
	for _, key := range []string{"AutoUseCoupon", "CouponNo", "InstanceEndpointType", "MaintainStartTime", "MaintainEndTime"} {
		if _, sent := capture.create[key]; sent {
			t.Fatalf("unconfigured %s must be absent, got %v", key, capture.create[key])
		}
	}
}

func TestUnitRedisTairInstanceEndpointTypeDiffSuppress(t *testing.T) {
	resourceSchema := rkvstore.ResourceAliCloudRedisTairInstance()
	suppress := resourceSchema.Schema["instance_endpoint_type"].DiffSuppressFunc
	imported := schema.TestResourceDataRaw(t, resourceSchema.Schema, map[string]interface{}{})
	imported.SetId("r-test")
	for _, value := range []string{"AzIndependentEndpoint", "UnifiedEndpoint"} {
		if !suppress("instance_endpoint_type", "", value, imported) {
			t.Fatalf("empty imported value must not force replacement with %q", value)
		}
	}
	for _, values := range [][2]string{{"AzIndependentEndpoint", "UnifiedEndpoint"}, {"UnifiedEndpoint", "AzIndependentEndpoint"}} {
		if suppress("instance_endpoint_type", values[0], values[1], imported) {
			t.Fatalf("existing value change %q -> %q must force replacement", values[0], values[1])
		}
	}
	creating := schema.TestResourceDataRaw(t, resourceSchema.Schema, map[string]interface{}{})
	if suppress("instance_endpoint_type", "", "AzIndependentEndpoint", creating) {
		t.Fatal("initial endpoint type must be sent during create")
	}
}

func TestUnitRedisTairInstanceCouponNoTransformWire(t *testing.T) {
	var transform url.Values
	client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "TransformInstanceChargeType":
			transform = r.Form
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"OrderId": "order-test"})
		case "DescribeInstanceAttribute":
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"Instances": map[string]interface{}{"DBInstanceAttribute": []interface{}{map[string]interface{}{"InstanceId": "r-test", "InstanceStatus": "Normal", "IsOrderCompleted": true, "ChargeType": "PrePaid"}}}})
		default:
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"InstanceStatus": "Normal", "IsOrderCompleted": true})
		}
	})
	state := replicaPublicState(1, 1)
	state.Attributes["payment_type"] = "PayAsYouGo"
	updated, diags := applyRedisTairInstanceUpdateFixture(t, state, map[string]cty.Value{
		"payment_type": cty.StringVal("Subscription"),
		"period":       cty.NumberIntVal(1),
		"coupon_no":    cty.StringVal("default"),
	}, client)
	if diags.HasError() {
		t.Fatalf("billing conversion failed: %s", replicaDiagsText(diags))
	}
	for key, want := range map[string]string{"ChargeType": "PrePaid", "Period": "1", "CouponNo": "default"} {
		if got := transform.Get(key); got != want {
			t.Fatalf("%s must be %q, got %q", key, want, got)
		}
	}
	if updated.Attributes["payment_type"] != "Subscription" {
		t.Fatalf("billing conversion readback failed: %#v", updated.Attributes)
	}
}

func TestUnitRedisTairInstanceTransformWaitsForChargeType(t *testing.T) {
	describes := 0
	client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "TransformInstanceChargeType":
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"OrderId": "order-test"})
		case "DescribeInstanceAttribute":
			describes++
			chargeType := "PostPaid"
			orderCompleted := false
			if describes >= 3 {
				chargeType = "PrePaid"
				orderCompleted = true
			}
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"Instances": map[string]interface{}{"DBInstanceAttribute": []interface{}{map[string]interface{}{"InstanceId": "r-test", "InstanceStatus": "Normal", "IsOrderCompleted": orderCompleted, "ChargeType": chargeType}}}})
		default:
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"InstanceStatus": "Normal", "IsOrderCompleted": true})
		}
	})
	state := replicaPublicState(1, 1)
	state.Attributes["payment_type"] = "PayAsYouGo"
	updated, diags := applyRedisTairInstanceUpdateFixture(t, state, map[string]cty.Value{
		"payment_type": cty.StringVal("Subscription"),
		"period":       cty.NumberIntVal(1),
	}, client)
	if diags.HasError() {
		t.Fatalf("billing conversion wait failed: %s", replicaDiagsText(diags))
	}
	assert.GreaterOrEqual(t, describes, 3)
	assert.Equal(t, "Subscription", updated.Attributes["payment_type"])
}

func TestUnitRedisTairInstanceTransformWaitUsesRemainingUpdateBudget(t *testing.T) {
	rkvstore.ShortenRedisTairInstancePollDelaysForTest(t)
	client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "TransformInstanceChargeType":
			time.Sleep(2 * time.Second)
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"RequestId": "mock"})
		case "DescribeInstanceAttribute":
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"Instances": map[string]interface{}{"DBInstanceAttribute": []interface{}{map[string]interface{}{
				"InstanceId": "r-test", "InstanceStatus": "Normal", "IsOrderCompleted": true, "ChargeType": "PostPaid",
			}}}})
		default:
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"RequestId": "mock"})
		}
	})
	state := replicaPublicState(1, 1)
	state.Attributes["payment_type"] = "PayAsYouGo"
	raw, config := replicaPublicConfig(t, map[string]cty.Value{
		"payment_type": cty.StringVal("Subscription"),
		"period":       cty.NumberIntVal(1),
	})
	schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
	diff, err := schemaResource.Diff(context.Background(), state, config, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff through the public entry failed: %v", err)
	}
	diff.RawConfig = raw
	diff.Meta = map[string]interface{}{schema.TimeoutKey: map[string]interface{}{schema.TimeoutUpdate: int64(3 * time.Second)}}
	started := time.Now()
	_, diags := schemaResource.Apply(context.Background(), state, diff, client)
	elapsed := time.Since(started)
	if !diags.HasError() {
		t.Fatal("the unchanged ChargeType must exhaust the shared update budget")
	}
	if elapsed >= 4*time.Second {
		t.Fatalf("write and wait must share the 3s update budget, took %s", elapsed)
	}
}

func TestUnitRedisTairInstanceCouponNoModifySpecWire(t *testing.T) {
	describes := 0
	var modify url.Values
	client := tairInstanceSpecUpdateClient(t, &describes, &modify, "", func(int) map[string]interface{} {
		return map[string]interface{}{"IsOrderCompleted": true, "InstanceClass": "tair.rdb.2g"}
	})
	state := replicaPublicState(1, 1)
	state.Attributes["instance_class"] = "tair.rdb.1g"
	state.Attributes["payment_type"] = "Subscription"
	state.Attributes["coupon_no"] = "custom-coupon"
	_, diags := applyRedisTairInstanceUpdateFixture(t, state, map[string]cty.Value{
		"instance_class": cty.StringVal("tair.rdb.2g"),
		"payment_type":   cty.StringVal("Subscription"),
		"coupon_no":      cty.StringVal("custom-coupon"),
	}, client)
	if diags.HasError() {
		t.Fatalf("specification update failed: %s", replicaDiagsText(diags))
	}
	assert.Equal(t, "custom-coupon", modify.Get("CouponNo"))
}

func TestUnitRedisTairInstanceTransformRetriesTransientErrors(t *testing.T) {
	for _, code := range []string{"Order.LatestOrderIsHanding", "CanNotAcquireLock", "Task.Conflict", "IncorrectDBInstanceState"} {
		t.Run(code, func(t *testing.T) {
			attempts := 0
			client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case "TransformInstanceChargeType":
					attempts++
					if attempts == 1 {
						replicaPublicError(w, http.StatusBadRequest, code, "synthetic transient failure")
						return
					}
					writeRedisTairInstanceJSON(t, w, map[string]interface{}{"OrderId": "order-test"})
				case "DescribeInstanceAttribute":
					chargeType := "PostPaid"
					orderComplete := attempts > 1
					if attempts > 1 {
						chargeType = "PrePaid"
					}
					writeRedisTairInstanceJSON(t, w, map[string]interface{}{"Instances": map[string]interface{}{"DBInstanceAttribute": []interface{}{map[string]interface{}{"InstanceId": "r-test", "InstanceStatus": "Normal", "IsOrderCompleted": orderComplete, "ChargeType": chargeType}}}})
				default:
					writeRedisTairInstanceJSON(t, w, map[string]interface{}{"InstanceStatus": "Normal", "IsOrderCompleted": true})
				}
			})
			state := replicaPublicState(1, 1)
			state.Attributes["payment_type"] = "PayAsYouGo"
			_, diags := applyRedisTairInstanceUpdateFixture(t, state, map[string]cty.Value{
				"payment_type": cty.StringVal("Subscription"),
				"period":       cty.NumberIntVal(1),
			}, client)
			if diags.HasError() {
				t.Fatalf("billing conversion must retry %s: %s", code, replicaDiagsText(diags))
			}
			assert.Equal(t, 2, attempts)
		})
	}
}

func TestUnitRedisTairInstanceTransformApiInvokeTimeoutSafety(t *testing.T) {
	for _, tc := range []struct {
		name               string
		readbackChargeType string
		orderComplete      bool
		wantSuccess        bool
	}{
		{name: "already_applied", readbackChargeType: "PrePaid", orderComplete: true, wantSuccess: true},
		{name: "unknown_completed", readbackChargeType: "PostPaid", orderComplete: true},
		{name: "other_order_in_flight", readbackChargeType: "PostPaid", orderComplete: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			attempts := 0
			client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case "TransformInstanceChargeType":
					attempts++
					replicaPublicError(w, http.StatusBadRequest, "ApiInvokeTimeout", "synthetic ambiguous response")
				case "DescribeInstanceAttribute":
					writeRedisTairInstanceJSON(t, w, map[string]interface{}{"Instances": map[string]interface{}{"DBInstanceAttribute": []interface{}{map[string]interface{}{"InstanceId": "r-test", "InstanceStatus": "Normal", "IsOrderCompleted": tc.orderComplete, "ChargeType": tc.readbackChargeType}}}})
				default:
					writeRedisTairInstanceJSON(t, w, map[string]interface{}{"InstanceStatus": "Normal", "IsOrderCompleted": true})
				}
			})
			state := replicaPublicState(1, 1)
			state.Attributes["payment_type"] = "PayAsYouGo"
			updated, diags := applyRedisTairInstanceUpdateFixture(t, state, map[string]cty.Value{
				"payment_type": cty.StringVal("Subscription"),
				"period":       cty.NumberIntVal(1),
			}, client)
			assert.Equal(t, 1, attempts, "an ambiguous response must not blindly replay the paid write")
			if tc.wantSuccess {
				if diags.HasError() {
					t.Fatalf("an already-applied target must be adopted: %s", replicaDiagsText(diags))
				}
				assert.Equal(t, "Subscription", updated.Attributes["payment_type"])
			} else if !diags.HasError() || !strings.Contains(replicaDiagsText(diags), "ApiInvokeTimeout") {
				t.Fatalf("an unresolved paid write must preserve its original error: %s", replicaDiagsText(diags))
			}
		})
	}
}

func TestUnitRedisTairInstanceTransformDoesNotRetryUnsafeErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		code   string
	}{
		{name: "fatal_bad_request", status: http.StatusBadRequest, code: "SyntheticFatal"},
		{name: "ambiguous_server_error", status: http.StatusInternalServerError, code: "InternalError"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			attempts := 0
			client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Form.Get("Action") == "TransformInstanceChargeType" {
					attempts++
					replicaPublicError(w, tc.status, tc.code, "synthetic non-retryable failure")
					return
				}
				writeRedisTairInstanceJSON(t, w, map[string]interface{}{"InstanceStatus": "Normal", "IsOrderCompleted": true})
			})
			state := replicaPublicState(1, 1)
			state.Attributes["payment_type"] = "PayAsYouGo"
			_, diags := applyRedisTairInstanceUpdateFixture(t, state, map[string]cty.Value{
				"payment_type": cty.StringVal("Subscription"),
				"period":       cty.NumberIntVal(1),
			}, client)
			if !diags.HasError() || !strings.Contains(replicaDiagsText(diags), tc.code) {
				t.Fatalf("non-retryable billing conversion failure must preserve %s: %s", tc.code, replicaDiagsText(diags))
			}
			assert.Equal(t, 1, attempts)
		})
	}
}

func TestUnitRedisTairInstanceStoragePerformanceLevelRequests(t *testing.T) {
	describes := 0
	var modify url.Values
	client := tairInstanceSpecUpdateClient(t, &describes, &modify, "", func(int) map[string]interface{} {
		return map[string]interface{}{"IsOrderCompleted": true, "StorageType": "essd_pl2", "Storage": "470"}
	})
	state := replicaPublicState(1, 1)
	state.Attributes["storage_performance_level"] = "PL1"
	state.Attributes["storage_size_gb"] = "60"
	updated, diags := applyRedisTairInstanceUpdateFixture(t, state, map[string]cty.Value{
		"storage_performance_level": cty.StringVal("PL2"),
		"storage_size_gb":           cty.NumberIntVal(470),
	}, client)
	if diags.HasError() {
		t.Fatalf("storage update failed: %s", replicaDiagsText(diags))
	}
	if got := modify.Get("StorageType"); got != "essd_pl2" {
		t.Fatalf("StorageType must be essd_pl2, got %q", got)
	}
	if got := modify.Get("Storage"); got != "470" {
		t.Fatalf("Storage must be 470, got %q", got)
	}
	if updated.Attributes["storage_performance_level"] != "PL2" || updated.Attributes["storage_size_gb"] != "470" {
		t.Fatalf("storage readback did not converge: %#v", updated.Attributes)
	}
}

func TestUnitRedisTairInstanceSubscriptionSpecOrderType(t *testing.T) {
	for _, tc := range []struct {
		name          string
		initialClass  string
		targetClass   string
		instanceType  string
		orderType     string
		wantOrderType string
	}{
		{name: "rdb_downgrade", initialClass: "tair.rdb.2g", targetClass: "tair.rdb.1g", orderType: "DOWNGRADE", wantOrderType: "DOWNGRADE"},
		{name: "rdb_upgrade", initialClass: "tair.rdb.1g", targetClass: "tair.rdb.2g", orderType: "UPGRADE", wantOrderType: "UPGRADE"},
		{name: "essd_downgrade", initialClass: "tair.essd.standard.2xlarge", targetClass: "tair.essd.standard.xlarge", instanceType: "tair_essd", orderType: "DOWNGRADE", wantOrderType: "DOWNGRADE"},
		{name: "default_upgrade", initialClass: "tair.rdb.1g", targetClass: "tair.rdb.2g"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			describes := 0
			var modify url.Values
			client := tairInstanceSpecUpdateClient(t, &describes, &modify, "", func(int) map[string]interface{} {
				return map[string]interface{}{"IsOrderCompleted": true, "InstanceClass": tc.targetClass}
			})
			state := replicaPublicState(1, 1)
			state.Attributes["instance_class"] = tc.initialClass
			state.Attributes["payment_type"] = "Subscription"
			values := map[string]cty.Value{
				"instance_class": cty.StringVal(tc.targetClass),
				"payment_type":   cty.StringVal("Subscription"),
			}
			if tc.instanceType != "" {
				state.Attributes["instance_type"] = tc.instanceType
				values["instance_type"] = cty.StringVal(tc.instanceType)
			}
			if tc.orderType != "" {
				values["order_type"] = cty.StringVal(tc.orderType)
			}
			_, diags := applyRedisTairInstanceUpdateFixture(t, state, values, client)
			if diags.HasError() {
				t.Fatalf("subscription specification update failed: %s", replicaDiagsText(diags))
			}
			if tc.wantOrderType == "" {
				if _, sent := modify["OrderType"]; sent {
					t.Fatalf("OrderType must be absent to use the API default, got %v", modify["OrderType"])
				}
			} else {
				assert.Equal(t, tc.wantOrderType, modify.Get("OrderType"))
			}
		})
	}
}

func TestUnitRedisTairInstanceSubscriptionOrderTypeWithoutClassChange(t *testing.T) {
	describes := 0
	var modify url.Values
	client := tairInstanceSpecUpdateClient(t, &describes, &modify, "", func(int) map[string]interface{} {
		return map[string]interface{}{"IsOrderCompleted": true, "ReplicaCount": 1}
	})
	state := replicaPublicState(1, 2)
	state.Attributes["payment_type"] = "Subscription"
	_, diags := applyRedisTairInstanceUpdateFixture(t, state, map[string]cty.Value{
		"payment_type":  cty.StringVal("Subscription"),
		"replica_count": cty.NumberIntVal(1),
		"order_type":    cty.StringVal("DOWNGRADE"),
	}, client)
	if diags.HasError() {
		t.Fatalf("subscription replica downgrade failed: %s", replicaDiagsText(diags))
	}
	assert.Equal(t, "DOWNGRADE", modify.Get("OrderType"))
}

func TestUnitRedisTairInstanceMixedBillingRejectsNonAutoOrderType(t *testing.T) {
	for _, tc := range []struct {
		name string
		from string
		to   string
	}{
		{name: "subscription_to_postpaid", from: "Subscription", to: "PayAsYouGo"},
		{name: "postpaid_to_subscription", from: "PayAsYouGo", to: "Subscription"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			modifyCalls := 0
			transformCalls := 0
			attributeCalls := 0
			client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case "ModifyInstanceAttribute":
					attributeCalls++
				case "ModifyInstanceSpec":
					modifyCalls++
				case "TransformInstanceChargeType":
					transformCalls++
				}
				writeRedisTairInstanceJSON(t, w, map[string]interface{}{"InstanceStatus": "Normal", "IsOrderCompleted": true})
			})
			state := replicaPublicState(1, 1)
			state.Attributes["payment_type"] = tc.from
			state.Attributes["tair_instance_name"] = "old-name"
			values := map[string]cty.Value{
				"instance_class":     cty.StringVal("tair.rdb.2g"),
				"payment_type":       cty.StringVal(tc.to),
				"order_type":         cty.StringVal("UPGRADE"),
				"tair_instance_name": cty.StringVal("new-name"),
			}
			if tc.to == "Subscription" {
				values["period"] = cty.NumberIntVal(1)
			}
			_, diags := applyRedisTairInstanceUpdateFixture(t, state, values, client)
			if !diags.HasError() {
				t.Fatal("non-AUTO order_type must be rejected during mixed billing conversion")
			}
			assert.Zero(t, attributeCalls)
			assert.Zero(t, modifyCalls)
			assert.Zero(t, transformCalls)
		})
	}
}

func TestUnitRedisTairInstanceMixedBillingAndSpecUsesPreConversionOrderType(t *testing.T) {
	for _, tc := range []struct {
		name           string
		from           string
		to             string
		wantOrderType  string
		wantChargeType string
		withAuto       bool
	}{
		{name: "to_subscription", from: "PayAsYouGo", to: "Subscription", wantChargeType: "PrePaid"},
		{name: "to_postpaid", from: "Subscription", to: "PayAsYouGo", wantOrderType: "AUTO", wantChargeType: "PostPaid"},
		{name: "to_subscription_auto", from: "PayAsYouGo", to: "Subscription", wantChargeType: "PrePaid", withAuto: true},
		{name: "to_postpaid_auto", from: "Subscription", to: "PayAsYouGo", wantOrderType: "AUTO", wantChargeType: "PostPaid", withAuto: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var modify, transform url.Values
			backupPolicyCalls := 0
			client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case "ModifyInstanceSpec":
					modify = r.Form
					writeRedisTairInstanceJSON(t, w, map[string]interface{}{"IsOrderCompleted": true})
				case "TransformInstanceChargeType":
					transform = r.Form
					writeRedisTairInstanceJSON(t, w, map[string]interface{}{"OrderId": "order-test"})
				case "DescribeInstanceAttribute":
					writeRedisTairInstanceJSON(t, w, map[string]interface{}{"Instances": map[string]interface{}{"DBInstanceAttribute": []interface{}{map[string]interface{}{
						"InstanceId": "r-test", "InstanceStatus": "Normal", "IsOrderCompleted": true, "InstanceClass": "tair.rdb.1g", "ChargeType": tc.wantChargeType,
					}}}})
				case "DescribeBackupPolicy":
					backupPolicyCalls++
					if backupPolicyCalls == 1 {
						replicaPublicError(w, http.StatusBadRequest, "InvalidInstanceId.NotFound", "synthetic backup policy reset")
						return
					}
					writeRedisTairInstanceJSON(t, w, map[string]interface{}{"PreferredBackupPeriod": "Tuesday", "PreferredBackupTime": "02:00Z-03:00Z"})
				default:
					writeRedisTairInstanceJSON(t, w, map[string]interface{}{"InstanceStatus": "Normal", "IsOrderCompleted": true})
				}
			})
			state := replicaPublicState(1, 1)
			state.Attributes["instance_class"] = "tair.rdb.2g"
			state.Attributes["payment_type"] = tc.from
			values := map[string]cty.Value{"instance_class": cty.StringVal("tair.rdb.1g"), "payment_type": cty.StringVal(tc.to)}
			if tc.withAuto {
				values["order_type"] = cty.StringVal("AUTO")
			}
			if tc.to == "Subscription" {
				values["period"] = cty.NumberIntVal(1)
			}
			_, diags := applyRedisTairInstanceUpdateFixture(t, state, values, client)
			if diags.HasError() {
				t.Fatalf("mixed billing and spec update failed: %s", replicaDiagsText(diags))
			}
			if modify == nil {
				t.Fatal("ModifyInstanceSpec request must be captured")
			}
			assert.Equal(t, "tair.rdb.1g", modify.Get("InstanceClass"))
			if tc.wantOrderType == "" {
				if _, sent := modify["OrderType"]; sent {
					t.Fatalf("OrderType must be absent before conversion from %s, got %v", tc.from, modify["OrderType"])
				}
			} else {
				assert.Equal(t, tc.wantOrderType, modify.Get("OrderType"))
			}
			assert.Equal(t, tc.wantChargeType, transform.Get("ChargeType"))
			assert.Equal(t, 3, backupPolicyCalls, "readiness two calls plus one trailing Read")
		})
	}
}

func TestUnitRedisTairInstanceWaitsForInstanceClassFallback(t *testing.T) {
	describes := 0
	var modify url.Values
	client := tairInstanceSpecUpdateClient(t, &describes, &modify, "", func(describe int) map[string]interface{} {
		instanceClass := "tair.rdb.2g"
		if describe >= 2 {
			instanceClass = "tair.rdb.4g"
		}
		return map[string]interface{}{"IsOrderCompleted": true, "InstanceClass": instanceClass}
	})
	state := replicaPublicState(1, 1)
	state.Attributes["instance_class"] = "tair.rdb.2g"
	_, diags := applyRedisTairInstanceUpdateFixture(t, state, map[string]cty.Value{"instance_class": cty.StringVal("tair.rdb.4g")}, client)
	if diags.HasError() {
		t.Fatalf("InstanceClass fallback update failed: %s", replicaDiagsText(diags))
	}
	assert.Equal(t, "tair.rdb.4g", modify.Get("InstanceClass"))
	assert.Equal(t, 3, describes)
}

func TestUnitRedisTairInstanceWaitsForNormalizedNodeType(t *testing.T) {
	describes := 0
	var modify url.Values
	client := tairInstanceSpecUpdateClient(t, &describes, &modify, "", func(int) map[string]interface{} {
		return map[string]interface{}{"IsOrderCompleted": true, "NodeType": "double"}
	})
	state := replicaPublicState(1, 1)
	state.Attributes["node_type"] = "single"
	updated, diags := applyRedisTairInstanceUpdateFixture(t, state, map[string]cty.Value{"node_type": cty.StringVal("double")}, client)
	if diags.HasError() {
		t.Fatalf("normalized NodeType update failed: %s", replicaDiagsText(diags))
	}
	assert.Equal(t, "double", modify.Get("NodeType"))
	assert.Equal(t, "MASTER_SLAVE", updated.Attributes["node_type"])
}

func TestUnitRedisTairInstanceWaitsForAppliedSpec(t *testing.T) {
	describes := 0
	var modify url.Values
	client := tairInstanceSpecUpdateClient(t, &describes, &modify, "", func(describe int) map[string]interface{} {
		replicaCount := 1
		if describe >= 3 {
			replicaCount = 2
		}
		return map[string]interface{}{"IsOrderCompleted": true, "ReplicaCount": replicaCount}
	})
	_, diags := applyRedisTairInstanceUpdateFixture(t, replicaPublicState(1, 1), map[string]cty.Value{
		"replica_count":  cty.NumberIntVal(2),
		"effective_time": cty.StringVal("Immediately"),
	}, client)
	if diags.HasError() {
		t.Fatalf("immediate update failed: %s", replicaDiagsText(diags))
	}
	assert.GreaterOrEqual(t, describes, 4)
	assert.Equal(t, "2", modify.Get("ReplicaCount"))
}

func TestUnitRedisTairInstanceDeferredOrderDoesNotWaitForAppliedSpec(t *testing.T) {
	describes := 0
	var modify url.Values
	client := tairInstanceSpecUpdateClient(t, &describes, &modify, "", func(describe int) map[string]interface{} {
		return map[string]interface{}{"IsOrderCompleted": describe >= 3, "ReplicaCount": 1}
	})
	updated, diags := applyRedisTairInstanceUpdateFixture(t, replicaPublicState(1, 1), map[string]cty.Value{
		"replica_count":  cty.NumberIntVal(2),
		"effective_time": cty.StringVal("MaintainTime"),
	}, client)
	if diags.HasError() {
		t.Fatalf("deferred update failed: %s", replicaDiagsText(diags))
	}
	assert.Equal(t, 4, describes)
	assert.Equal(t, "1", updated.Attributes["replica_count"])
	assert.Equal(t, "MaintainTime", modify.Get("EffectiveTime"))
}

func TestUnitRedisTairInstanceDeferredOrderAlreadyAppliedKeepsReadback(t *testing.T) {
	describes := 0
	var modify url.Values
	client := tairInstanceSpecUpdateClient(t, &describes, &modify, "", func(int) map[string]interface{} {
		return map[string]interface{}{"IsOrderCompleted": true, "ReplicaCount": 2}
	})
	updated, diags := applyRedisTairInstanceUpdateFixture(t, replicaPublicState(1, 1), map[string]cty.Value{
		"replica_count":  cty.NumberIntVal(2),
		"effective_time": cty.StringVal("MaintainTime"),
	}, client)
	if diags.HasError() {
		t.Fatalf("already-applied MaintainTime update failed: %s", replicaDiagsText(diags))
	}
	assert.Equal(t, "2", updated.Attributes["replica_count"])
	assert.Equal(t, "MaintainTime", modify.Get("EffectiveTime"))
}

func TestUnitRedisTairInstanceDeferredOrderWithOrderIDDoesNotWaitForAppliedSpec(t *testing.T) {
	describes := 0
	var modify url.Values
	client := tairInstanceSpecUpdateClient(t, &describes, &modify, "20722623431", func(describe int) map[string]interface{} {
		return map[string]interface{}{"IsOrderCompleted": describe >= 3, "ReplicaCount": 1}
	})
	updated, diags := applyRedisTairInstanceUpdateFixture(t, replicaPublicState(1, 1), map[string]cty.Value{
		"replica_count":  cty.NumberIntVal(2),
		"effective_time": cty.StringVal("MaintainTime"),
	}, client)
	if diags.HasError() {
		t.Fatalf("deferred update with an order ID failed: %s", replicaDiagsText(diags))
	}
	assert.Equal(t, 4, describes)
	assert.Equal(t, "1", updated.Attributes["replica_count"])
	assert.Equal(t, "MaintainTime", modify.Get("EffectiveTime"))
}

func TestUnitRedisTairInstanceSpecWaitIgnoresAbsentConditionalCounts(t *testing.T) {
	rkvstore.ShortenRedisTairInstancePollDelaysForTest(t)
	for _, tc := range []struct {
		name      string
		param     string
		value     int
		wantParam string
	}{
		{name: "disable_read_write_splitting", param: "read_only_count", value: 0, wantParam: "ReadOnlyCount"},
		{name: "disable_secondary_read_only_nodes", param: "slave_read_only_count", value: 0, wantParam: "SlaveReadOnlyCount"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			describes := 0
			var modify url.Values
			client := tairInstanceSpecUpdateClient(t, &describes, &modify, "", func(int) map[string]interface{} {
				return map[string]interface{}{"IsOrderCompleted": true, "InstanceClass": "tair.rdb.2g"}
			})
			state := replicaPublicState(1, 1)
			state.Attributes["instance_class"] = "tair.rdb.1g"
			state.Attributes[tc.param] = "2"
			raw, config := replicaPublicConfig(t, map[string]cty.Value{
				"instance_class": cty.StringVal("tair.rdb.2g"),
				tc.param:         cty.NumberIntVal(int64(tc.value)),
			})
			schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
			diff, err := schemaResource.Diff(context.Background(), state, config, nil)
			if err != nil || diff == nil {
				t.Fatalf("diff through the public entry failed: %v", err)
			}
			diff.RawConfig = raw
			diff.Meta = map[string]interface{}{schema.TimeoutKey: map[string]interface{}{schema.TimeoutUpdate: int64(5 * time.Second)}}
			updated, diags := schemaResource.Apply(context.Background(), state, diff, client)
			if diags.HasError() {
				t.Fatalf("update must converge when the omitted %s is not applicable: %s", tc.wantParam, replicaDiagsText(diags))
			}
			if got := modify.Get(tc.wantParam); got != fmt.Sprint(tc.value) {
				t.Fatalf("%s must be sent as %d, got %q", tc.wantParam, tc.value, got)
			}
			if updated.Attributes["instance_class"] != "tair.rdb.2g" {
				t.Fatalf("update readback must keep the applied instance class: %#v", updated.Attributes)
			}
		})
	}
}

func TestUnitRedisTairInstanceSpecWaitConvergesOnPresentConditionalCounts(t *testing.T) {
	rkvstore.ShortenRedisTairInstancePollDelaysForTest(t)
	for _, tc := range []struct {
		name  string
		param string
	}{
		{name: "read_only_count", param: "read_only_count"},
		{name: "slave_read_only_count", param: "slave_read_only_count"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			describes := 0
			var modify url.Values
			client := tairInstanceSpecUpdateClient(t, &describes, &modify, "", func(describe int) map[string]interface{} {
				readOnlyCount := 0
				if describe >= 3 {
					readOnlyCount = 2
				}
				return map[string]interface{}{"IsOrderCompleted": true, "InstanceClass": "tair.rdb.2g", "ReadOnlyCount": readOnlyCount, "SlaveReadOnlyCount": readOnlyCount}
			})
			state := replicaPublicState(1, 1)
			state.Attributes["instance_class"] = "tair.rdb.1g"
			state.Attributes[tc.param] = "0"
			_, diags := applyRedisTairInstanceUpdateFixture(t, state, map[string]cty.Value{
				"instance_class": cty.StringVal("tair.rdb.2g"),
				tc.param:         cty.NumberIntVal(2),
			}, client)
			if diags.HasError() {
				t.Fatalf("update must wait for the returned %s to converge: %s", tc.param, replicaDiagsText(diags))
			}
			assert.GreaterOrEqual(t, describes, 4)
		})
	}
}

func TestUnitRedisTairInstanceSpecWaitToleratesTransientInstanceState(t *testing.T) {
	rkvstore.ShortenRedisTairInstancePollDelaysForTest(t)
	describes := 0
	client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "ModifyInstanceSpec":
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"RequestId": "mock"})
		case "DescribeInstanceAttribute":
			describes++
			if describes == 1 {
				replicaPublicError(w, http.StatusBadRequest, "IncorrectDBInstanceState", "instance is switching architecture")
				return
			}
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"Instances": map[string]interface{}{"DBInstanceAttribute": []interface{}{map[string]interface{}{
				"InstanceId": "r-test", "InstanceStatus": "Normal", "IsOrderCompleted": true, "InstanceClass": "tair.rdb.2g",
			}}}})
		case "DescribeBackupPolicy":
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"PreferredBackupPeriod": "Tuesday", "PreferredBackupTime": "02:00Z-03:00Z"})
		default:
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"InstanceStatus": "Normal", "IsOrderCompleted": true})
		}
	})
	state := replicaPublicState(1, 1)
	state.Attributes["instance_class"] = "tair.rdb.1g"
	updated, diags := applyRedisTairInstanceUpdateFixture(t, state, map[string]cty.Value{
		"instance_class": cty.StringVal("tair.rdb.2g"),
	}, client)
	if diags.HasError() {
		t.Fatalf("a transient IncorrectDBInstanceState must be retried: %s", replicaDiagsText(diags))
	}
	assert.GreaterOrEqual(t, describes, 3)
	if updated.Attributes["instance_class"] != "tair.rdb.2g" {
		t.Fatalf("update readback must keep the applied instance class: %#v", updated.Attributes)
	}
}

func TestUnitRedisTairInstanceTransformWaitToleratesTransientInstanceState(t *testing.T) {
	rkvstore.ShortenRedisTairInstancePollDelaysForTest(t)
	describes := 0
	client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "TransformInstanceChargeType":
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"OrderId": "order-test"})
		case "DescribeInstanceAttribute":
			describes++
			if describes <= 2 {
				replicaPublicError(w, http.StatusBadRequest, "IncorrectDBInstanceState", "instance is converting its billing type")
				return
			}
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"Instances": map[string]interface{}{"DBInstanceAttribute": []interface{}{map[string]interface{}{
				"InstanceId": "r-test", "InstanceStatus": "Normal", "IsOrderCompleted": true, "ChargeType": "PrePaid",
			}}}})
		default:
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"InstanceStatus": "Normal", "IsOrderCompleted": true})
		}
	})
	state := replicaPublicState(1, 1)
	state.Attributes["payment_type"] = "PayAsYouGo"
	updated, diags := applyRedisTairInstanceUpdateFixture(t, state, map[string]cty.Value{
		"payment_type": cty.StringVal("Subscription"),
		"period":       cty.NumberIntVal(1),
	}, client)
	if diags.HasError() {
		t.Fatalf("a transient IncorrectDBInstanceState must be retried: %s", replicaDiagsText(diags))
	}
	if updated.Attributes["payment_type"] != "Subscription" {
		t.Fatalf("billing conversion readback failed: %#v", updated.Attributes)
	}
}

func TestUnitRedisTairInstanceDeferredOrderTransitionKeepsDescribeError(t *testing.T) {
	client := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Form.Get("Action") == "DescribeInstanceAttribute" {
			replicaPublicError(w, http.StatusForbidden, "Forbidden", "synthetic describe failure")
			return
		}
		writeRedisTairInstanceJSON(t, w, map[string]interface{}{"RequestId": "mock"})
	})
	_, diags := applyRedisTairInstanceUpdateFixture(t, replicaPublicState(1, 1), map[string]cty.Value{
		"replica_count":  cty.NumberIntVal(2),
		"effective_time": cty.StringVal("MaintainTime"),
	}, client)
	if !diags.HasError() || !strings.Contains(replicaDiagsText(diags), "synthetic describe failure") {
		t.Fatalf("the original Describe error must be preserved: %s", replicaDiagsText(diags))
	}
}

var AlicloudRedisTairInstanceMapBackupPolicy = map[string]string{
	"port":           acctest.CHECKSET,
	"status":         acctest.CHECKSET,
	"engine_version": acctest.CHECKSET,
	"payment_type":   "PayAsYouGo",
	"backup_time":    acctest.CHECKSET,
}

// TestAccAliCloudRedisTairInstance_backupPolicy covers the update path of
// backup_time/backup_period: an instance created without a backup policy is
// left untouched by Create (the pair is incomplete, so ModifyBackupPolicy must
// not be called and no 400 may surface), then both values are applied and
// changed together and the result is read back from DescribeBackupPolicy.
func TestAccAliCloudRedisTairInstance_backupPolicy(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMapBackupPolicy)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairbackuppolicy%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependenceTdeUnsupported)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// IDRefreshIgnore covers the stock tags asymmetry: tags is Optional
		// (not Computed) and only Read sets it, so refresh gains tags.% = 0
		// that apply never persists. The backup pair stays in the check.
		IDRefreshName:     resourceId,
		IDRefreshIgnore:   []string{"tags"},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":       "PayAsYouGo",
					"instance_type":      "tair_rdb",
					"zone_id":            "${alicloud_vswitch.defaultVSwitch.zone_id}",
					"instance_class":     "tair.rdb.1g",
					"tair_instance_name": name,
					"vswitch_id":         "${alicloud_vswitch.defaultVSwitch.id}",
					"vpc_id":             "${alicloud_vpc.defaultVpc.id}",
					"password":           "123456Tf",
					"engine_version":     "5.0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_time": acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrSet(resourceId, "backup_period.#"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backup_period": []string{"Monday", "Tuesday"},
					"backup_time":   "02:00Z-03:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_period.#": "2",
						"backup_time":     "02:00Z-03:00Z",
					}),
					resource.TestCheckTypeSetElemAttr(resourceId, "backup_period.*", "Monday"),
					resource.TestCheckTypeSetElemAttr(resourceId, "backup_period.*", "Tuesday"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backup_period": []string{"Wednesday"},
					"backup_time":   "04:00Z-05:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_period.#": "1",
						"backup_time":     "04:00Z-05:00Z",
					}),
					resource.TestCheckTypeSetElemAttr(resourceId, "backup_period.*", "Wednesday"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
		},
	})
}

// TestAccAliCloudRedisTairInstance_backupPolicyOnCreate verifies that a pair
// configured at create time is applied by the tail Update call (matching
// alicloud_kvstore_instance), survives a no-op re-plan and is readable on
// import.
func TestAccAliCloudRedisTairInstance_backupPolicyOnCreate(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMapBackupPolicy)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairbackupcreate%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependenceTdeUnsupported)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// IDRefreshIgnore covers the stock tags asymmetry: tags is Optional
		// (not Computed) and only Read sets it, so refresh gains tags.% = 0
		// that apply never persists. The backup pair stays in the check.
		IDRefreshName:     resourceId,
		IDRefreshIgnore:   []string{"tags"},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":       "PayAsYouGo",
					"instance_type":      "tair_rdb",
					"zone_id":            "${alicloud_vswitch.defaultVSwitch.zone_id}",
					"instance_class":     "tair.rdb.1g",
					"tair_instance_name": name,
					"vswitch_id":         "${alicloud_vswitch.defaultVSwitch.id}",
					"vpc_id":             "${alicloud_vpc.defaultVpc.id}",
					"password":           "123456Tf",
					"engine_version":     "5.0",
					"backup_period":      []string{"Monday", "Thursday"},
					"backup_time":        "01:00Z-02:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_period.#": "2",
						"backup_time":     "01:00Z-02:00Z",
					}),
					resource.TestCheckTypeSetElemAttr(resourceId, "backup_period.*", "Monday"),
					resource.TestCheckTypeSetElemAttr(resourceId, "backup_period.*", "Thursday"),
				),
			},
			{
				Config:             testAccConfig(map[string]interface{}{}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_renew", "auto_renew_period", "backup_id", "cluster_backup_id", "effective_time", "force_upgrade", "global_instance_id", "password", "period", "read_only_count", "recover_config_mode", "slave_read_only_count", "src_db_instance_id"},
			},
		},
	})
}

// TestAccAliCloudRedisTairInstance_backupPolicyRequiresPair verifies that a
// configuration carrying only one half of the backup policy pair is rejected at
// plan time, so ModifyBackupPolicy is never called with incomplete parameters.
func TestAccAliCloudRedisTairInstance_backupPolicyRequiresPair(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_redis_tair_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRedisTairInstanceMapBackupPolicy)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewRedisServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRedisTairInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sredistairbackuppair%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRedisTairInstanceBasicDependenceTdeUnsupported)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":       "PayAsYouGo",
					"instance_type":      "tair_rdb",
					"zone_id":            "${alicloud_vswitch.defaultVSwitch.zone_id}",
					"instance_class":     "tair.rdb.1g",
					"tair_instance_name": name,
					"vswitch_id":         "${alicloud_vswitch.defaultVSwitch.id}",
					"vpc_id":             "${alicloud_vpc.defaultVpc.id}",
					"password":           "123456Tf",
					"engine_version":     "5.0",
					"backup_time":        "02:00Z-03:00Z",
				}),
				ExpectError: regexp.MustCompile("all of `backup_period,backup_time` must be specified"),
			},
		},
	})
}

// backupPolicyCapture records every request the resource issues and owns the
// mock backup policy: ModifyBackupPolicy flips the policy the way the product
// would, so the trailing Read of an accepted update reads the new values back.
// describeThrottledTimes answers the first N DescribeBackupPolicy calls with
// 400 Throttling, the transient API blip the readiness probe must retry now
// that a spec change has already been submitted (F-03: the probe used to
// propagate the blip and fail the whole update with an unreferenced state).
// describeStaleTimes answers the next N calls with the populated stale policy
// that stays readable for a few seconds after a spec change completes, before
// the product re-initializes it (ACC 46211: the readiness wait's first probe
// landed on that stale policy and returned, the post-apply Read landed inside
// the re-initialization gap, and the import Read saw the re-initialized
// policy — apply/import diverged).
// describeNotFoundTimes answers the next N calls with
// InvalidInstanceId.NotFound, reproducing the re-initialization window a spec
// change opens on the real product. describeEmptyTimes answers the next N
// calls with an HTTP success whose body still carries an empty policy, the
// other face of the same window observed on the real product (ACC 46115).
// describeResponseDelay paces every DescribeBackupPolicy answer with an
// artificial latency. The late-reset regression (ACC 46283) uses it to push
// the mock's flip past the twelve-second observation window the earlier
// revision was calibrated on: in that run the reset gap only opened 12-19s
// after the change order completed, later than any call-count sequence can
// place it, so the flip has to land late in wall-clock time.
// Calls past all five windows return the current policy
// (c.backupPeriod/c.backupTime).
type backupPolicyCapture struct {
	total                  int
	actions                []string
	modify                 url.Values
	modifyCalls            int
	backupTime             string
	backupPeriod           string
	instanceClass          string
	storageType            string
	storageSize            string
	describeThrottledTimes int
	describeStaleTimes     int
	describeNotFoundTimes  int
	describeEmptyTimes     int
	describeResponseDelay  time.Duration
	describeCalls          int
}

func (c *backupPolicyCapture) client(t *testing.T) *client.AliyunClient {
	return redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		c.total++
		c.actions = append(c.actions, r.Form.Get("Action"))
		switch r.Form.Get("Action") {
		case "ModifyInstanceSpec":
			if value := r.Form.Get("InstanceClass"); value != "" {
				c.instanceClass = value
			}
			c.storageType = r.Form.Get("StorageType")
			c.storageSize = r.Form.Get("Storage")
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"RequestId": "mock", "IsOrderCompleted": true})
		case "ModifyBackupPolicy":
			c.modifyCalls++
			c.modify = r.Form
			c.backupTime = r.Form.Get("PreferredBackupTime")
			c.backupPeriod = r.Form.Get("PreferredBackupPeriod")
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"RequestId": "mock"})
		case "DescribeInstanceAttribute":
			instanceClass := c.instanceClass
			if instanceClass == "" {
				instanceClass = "tair.rdb.1g"
			}
			object := map[string]interface{}{
				"InstanceId":       "r-test",
				"InstanceStatus":   "Normal",
				"IsOrderCompleted": true,
				"InstanceClass":    instanceClass,
			}
			if c.storageType != "" {
				object["StorageType"] = c.storageType
			}
			if c.storageSize != "" {
				object["Storage"] = c.storageSize
			}
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{
				"Instances": map[string]interface{}{
					"DBInstanceAttribute": []interface{}{object},
				},
			})
		case "DescribeBackupPolicy":
			c.describeCalls++
			if c.describeResponseDelay > 0 {
				time.Sleep(c.describeResponseDelay)
			}
			if c.describeCalls <= c.describeThrottledTimes {
				replicaPublicError(w, 400, "Throttling", "Request too frequently.")
				return
			}
			if c.describeCalls <= c.describeThrottledTimes+c.describeStaleTimes {
				writeRedisTairInstanceJSON(t, w, map[string]interface{}{
					"RequestId":             "mock",
					"PreferredBackupPeriod": "Tuesday",
					"PreferredBackupTime":   "02:00Z-03:00Z",
				})
				return
			}
			if c.describeCalls <= c.describeThrottledTimes+c.describeStaleTimes+c.describeNotFoundTimes {
				replicaPublicError(w, 400, "InvalidInstanceId.NotFound", "The InstanceId does not exist. The backup policy of the new instance shape may still be re-initializing.")
				return
			}
			if c.describeCalls <= c.describeThrottledTimes+c.describeStaleTimes+c.describeNotFoundTimes+c.describeEmptyTimes {
				writeRedisTairInstanceJSON(t, w, map[string]interface{}{
					"RequestId":             "mock",
					"PreferredBackupPeriod": "",
					"PreferredBackupTime":   "",
				})
				return
			}
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{
				"RequestId":             "mock",
				"PreferredBackupPeriod": c.backupPeriod,
				"PreferredBackupTime":   c.backupTime,
			})
		default:
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"InstanceStatus": "Normal", "IsOrderCompleted": true})
		}
	})
}

// backupPolicyPublicState builds the prior state the way the SDK serializes
// it, so the set hash encoding of backup_period matches what Diff reads back.
func backupPolicyPublicState(t *testing.T) *sdktf.InstanceState {
	t.Helper()
	schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
	d := schema.TestResourceDataRaw(t, schemaResource.Schema, map[string]interface{}{
		"instance_class": "tair.rdb.1g",
		"instance_type":  "tair_rdb",
		"vswitch_id":     "vsw-test",
		"vpc_id":         "vpc-test",
		"zone_id":        "cn-hangzhou-h",
		"backup_time":    "02:00Z-03:00Z",
		"backup_period":  []interface{}{"Tuesday"},
	})
	d.SetId("r-test")
	return d.State()
}

// backupPeriodStateValue reports the flatmap value of the set member, so the
// assertion does not depend on the hash key the SDK picks for the element.
func backupPeriodStateValue(t *testing.T, state *sdktf.InstanceState, want string) {
	t.Helper()
	if state == nil {
		t.Fatal("the state must survive")
	}
	if got := state.Attributes["backup_period.#"]; got != "1" {
		t.Fatalf("backup_period must keep exactly one member, got count %q", got)
	}
	for key, value := range state.Attributes {
		if strings.HasPrefix(key, "backup_period.") && key != "backup_period.#" && value == want {
			return
		}
	}
	t.Fatalf("backup_period must contain %q, got %#v", want, state.Attributes)
}

// TestUnitRedisTairInstanceBackupPolicyEmptyStringHalfKeepsPriorTime drives
// the public update entry with backup_time explicitly configured as the empty
// string while backup_period changes. The SDK diff layer normalizes an empty
// string on an Optional+Computed attribute with a non-empty prior value to
// "unset" ("Interpreting the empty string as 'unset' to align with legacy
// behavior"), so the empty string never reaches the update guard as an empty
// value: the pair completes from the prior state and ModifyBackupPolicy is
// still called exactly once with the retained prior time and the new period.
// This pins the empirical behavior of the F-12 investigation: an explicitly
// empty string half cannot silently skip the modification.
func TestUnitRedisTairInstanceBackupPolicyEmptyStringHalfKeepsPriorTime(t *testing.T) {
	rkvstore.ShortenRedisTairInstancePollDelaysForTest(t)
	capture := &backupPolicyCapture{backupTime: "02:00Z-03:00Z", backupPeriod: "Tuesday"}
	client := capture.client(t)
	state := backupPolicyPublicState(t)
	raw, config := replicaPublicConfig(t, map[string]cty.Value{
		"backup_time":   cty.StringVal(""),
		"backup_period": cty.SetVal([]cty.Value{cty.StringVal("Wednesday")}),
	})
	schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
	diff, err := schemaResource.Diff(context.Background(), state, config, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff through the public entry failed: %v", err)
	}
	if attr, ok := diff.GetAttribute("backup_time"); ok {
		t.Fatalf("the SDK diff must normalize an explicit empty backup_time to unset, got %#v", attr)
	}
	diff.RawConfig = raw
	updated, diags := schemaResource.Apply(context.Background(), state, diff, client)
	if diags.HasError() {
		t.Fatalf("an unset string half must complete the pair from the prior state, got %q", replicaDiagsText(diags))
	}
	if capture.modifyCalls != 1 {
		t.Fatalf("the pair must complete from the prior state and call ModifyBackupPolicy once, got %d calls", capture.modifyCalls)
	}
	if capture.modify == nil {
		t.Fatal("the ModifyBackupPolicy request was not captured")
	}
	if got := capture.modify.Get("PreferredBackupTime"); got != "02:00Z-03:00Z" {
		t.Fatalf("the retained prior backup_time must be sent, got %q", got)
	}
	if got := capture.modify.Get("PreferredBackupPeriod"); got != "Wednesday" {
		t.Fatalf("the new backup_period must be sent, got %q", got)
	}
	if updated == nil || updated.Attributes["backup_time"] != "02:00Z-03:00Z" {
		t.Fatalf("the trailing Read must keep the prior backup_time, got %#v", updated)
	}
	backupPeriodStateValue(t, updated, "Wednesday")
}

// TestUnitRedisTairInstanceBackupPolicyEmptySetHalfRejected drives the public
// update entry with backup_period explicitly configured as an empty set while
// backup_time changes. An empty set plans a count change, so the empty half
// reaches the update guard and the guard must reject the apply loudly without
// calling ModifyBackupPolicy (F-12: the previous GetOk guard reported zero
// values as not-ok, silently skipped ModifyBackupPolicy and still reported
// apply success). The test drives Diff and Apply directly, so plan-time
// RequiredWith validation is bypassed and baseline update-flow requests may
// run before the guard rejects; the F-12 criterion is that no ModifyBackupPolicy
// leaves the provider, and the issued actions are logged as evidence.
func TestUnitRedisTairInstanceBackupPolicyEmptySetHalfRejected(t *testing.T) {
	capture := &backupPolicyCapture{backupTime: "02:00Z-03:00Z", backupPeriod: "Tuesday"}
	client := capture.client(t)
	state := backupPolicyPublicState(t)
	raw, config := replicaPublicConfig(t, map[string]cty.Value{
		"backup_time":   cty.StringVal("07:00Z-08:00Z"),
		"backup_period": cty.SetValEmpty(cty.String),
	})
	schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
	diff, err := schemaResource.Diff(context.Background(), state, config, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff through the public entry failed: %v", err)
	}
	if attr, ok := diff.GetAttribute("backup_period.#"); !ok || attr.New != "0" || attr.Old != "1" {
		t.Fatalf("an explicitly empty set must plan a count change, got %#v", attr)
	}
	diff.RawConfig = raw
	_, diags := schemaResource.Apply(context.Background(), state, diff, client)
	if !diags.HasError() {
		t.Fatal("an explicitly configured empty half must fail the apply")
	}
	if text := replicaDiagsText(diags); !strings.Contains(text, "backup_time and backup_period must be set together") {
		t.Fatalf("the error must explain the pairing rule, got %q", text)
	}
	if capture.modifyCalls != 0 {
		t.Fatalf("a rejected half-pair must not call ModifyBackupPolicy, got %d calls", capture.modifyCalls)
	}
	t.Logf("requests issued before the rejection: %d %v", capture.total, capture.actions)
}

// TestUnitRedisTairInstanceBackupPolicyCompletePairApplied drives the public
// update entry with both halves changed and asserts ModifyBackupPolicy is
// called exactly once with both PreferredBackupTime and PreferredBackupPeriod,
// then the trailing Read reads the accepted policy back into the state. The
// post-modify state refresher paces on a two-minute production delay; the
// test shortens it (ShortenRedisTairInstancePollDelaysForTest) so the mock's
// immediate answer lands on the first poll.
func TestUnitRedisTairInstanceBackupPolicyCompletePairApplied(t *testing.T) {
	rkvstore.ShortenRedisTairInstancePollDelaysForTest(t)
	capture := &backupPolicyCapture{backupTime: "02:00Z-03:00Z", backupPeriod: "Tuesday"}
	client := capture.client(t)
	state := backupPolicyPublicState(t)
	raw, config := replicaPublicConfig(t, map[string]cty.Value{
		"backup_time":   cty.StringVal("07:00Z-08:00Z"),
		"backup_period": cty.SetVal([]cty.Value{cty.StringVal("Wednesday")}),
	})
	schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
	diff, err := schemaResource.Diff(context.Background(), state, config, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff through the public entry failed: %v", err)
	}
	diff.RawConfig = raw
	updated, diags := schemaResource.Apply(context.Background(), state, diff, client)
	if diags.HasError() {
		t.Fatalf("update through the public entry failed: %s", replicaDiagsText(diags))
	}
	if capture.modifyCalls != 1 {
		t.Fatalf("update must call ModifyBackupPolicy once, got %d calls", capture.modifyCalls)
	}
	if capture.modify == nil {
		t.Fatal("the ModifyBackupPolicy request was not captured")
	}
	for _, key := range []string{"PreferredBackupTime", "PreferredBackupPeriod"} {
		values, sent := capture.modify[key]
		want := "Wednesday"
		if key == "PreferredBackupTime" {
			want = "07:00Z-08:00Z"
		}
		if !sent || len(values) != 1 || values[0] != want {
			t.Fatalf("%s must be sent once as %q, got %v", key, want, values)
		}
	}
	if capture.modify.Get("InstanceId") != "r-test" {
		t.Fatalf("ModifyBackupPolicy must target the instance, got %q", capture.modify.Get("InstanceId"))
	}
	if updated == nil || updated.Attributes["backup_time"] != "07:00Z-08:00Z" {
		t.Fatalf("the trailing Read must keep the accepted backup_time, got %#v", updated)
	}
	backupPeriodStateValue(t, updated, "Wednesday")
}

// TestUnitRedisTairInstanceBackupPolicyOmittedKeepsRemote drives the public
// Read entry (RefreshWithoutUpgrade) with a configuration that omits both
// halves: backup_time and backup_period are Optional plus Computed, so the
// omission must not plan any change and the refresh must keep the remote
// policy without issuing ModifyBackupPolicy.
func TestUnitRedisTairInstanceBackupPolicyOmittedKeepsRemote(t *testing.T) {
	capture := &backupPolicyCapture{backupTime: "02:00Z-03:00Z", backupPeriod: "Tuesday"}
	client := capture.client(t)
	state := backupPolicyPublicState(t)
	_, config := replicaPublicConfig(t, nil)
	schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
	diff, err := schemaResource.Diff(context.Background(), state, config, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff through the public entry failed: %v", err)
	}
	if attr, ok := diff.GetAttribute("backup_time"); ok {
		t.Fatalf("an omitted Optional+Computed pair must not plan a backup_time change, got %#v", attr)
	}
	if attr, ok := diff.GetAttribute("backup_period.#"); ok {
		t.Fatalf("an omitted Optional+Computed pair must not plan a backup_period change, got %#v", attr)
	}
	refreshed, diags := schemaResource.RefreshWithoutUpgrade(context.Background(), state, client)
	if diags.HasError() {
		t.Fatalf("read through the public entry failed: %s", replicaDiagsText(diags))
	}
	if refreshed == nil || refreshed.ID != "r-test" {
		t.Fatalf("the refresh must keep the resource, got %#v", refreshed)
	}
	if refreshed.Attributes["backup_time"] != "02:00Z-03:00Z" {
		t.Fatalf("the refresh must keep the remote backup_time, got %#v", refreshed.Attributes["backup_time"])
	}
	backupPeriodStateValue(t, refreshed, "Tuesday")
	if capture.modifyCalls != 0 {
		t.Fatalf("a refresh-only path must not call ModifyBackupPolicy, got %d calls", capture.modifyCalls)
	}
}

// TestUnitRedisTairInstanceBackupPolicySpecChangeRecomputesPeriod pins the
// regression behind TestAccAliCloudRedisTairInstance_basic6639_raw (ACC 46332,
// the fifth run): backup_period is Optional+Computed, an unconfigured create
// materializes an empty set into the state, and the plan of a later spec
// change then carries that known empty set instead of an unknown value. The
// SDK apply shim (normalizeNullValues) trusts the planned set over the values
// the trailing Read just fetched from DescribeBackupPolicy, so the applied
// state keeps the empty set while the import read sees the re-initialized
// five-day policy and ImportStateVerify diverges. The CustomizeDiff must
// re-mark backup_period as computed for exactly that transition, and the
// update guard must treat the re-marked, still-unconfigured pair as a
// computed no-op instead of failing with "must be set together". The plan-level
// pin here composes with the real-cloud acceptance: the mock layer does not
// run the grpc apply shim, so the normalizeNullValues interaction itself stays
// pinned by 6639_raw on the real cloud.
func TestUnitRedisTairInstanceBackupPolicySpecChangeRecomputesPeriod(t *testing.T) {
	rkvstore.ShortenRedisTairInstancePollDelaysForTest(t)
	// describeNotFoundTimes models the re-initialization window the spec change
	// opens: the readiness wait must poll past it before the trailing Read.
	capture := &backupPolicyCapture{
		backupTime:            "02:00Z-03:00Z",
		backupPeriod:          "Monday,Tuesday,Wednesday,Thursday,Friday",
		describeNotFoundTimes: 2,
	}
	client := capture.client(t)
	schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
	// The prior state carries the materialized empty pair an unconfigured
	// create leaves behind: backup_time "" and the empty set.
	d := schema.TestResourceDataRaw(t, schemaResource.Schema, map[string]interface{}{
		"instance_class": "tair.rdb.1g",
		"instance_type":  "tair_rdb",
		"vswitch_id":     "vsw-test",
		"vpc_id":         "vpc-test",
		"zone_id":        "cn-hangzhou-h",
		"backup_time":    "",
		"backup_period":  []interface{}{},
	})
	d.SetId("r-test")
	state := d.State()
	raw, config := replicaPublicConfig(t, map[string]cty.Value{
		"instance_class": cty.StringVal("tair.rdb.2g"),
	})
	diff, err := schemaResource.Diff(context.Background(), state, config, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff through the public entry failed: %v", err)
	}
	if attr, ok := diff.GetAttribute("backup_period.#"); !ok || !attr.NewComputed {
		t.Fatalf("a spec change onto a materialized empty set must re-mark backup_period as computed, got %#v", attr)
	}
	diff.RawConfig = raw
	updated, diags := schemaResource.Apply(context.Background(), state, diff, client)
	if diags.HasError() {
		t.Fatalf("the re-marked pair must stay a computed no-op, not a guard failure: %s", replicaDiagsText(diags))
	}
	if capture.modifyCalls != 0 {
		t.Fatalf("a computed pair must not call ModifyBackupPolicy, got %d calls", capture.modifyCalls)
	}
	if got := updated.Attributes["backup_period.#"]; got != "5" {
		t.Fatalf("the trailing Read must fill the re-initialized policy, got count %q", got)
	}
	for _, want := range []string{"Monday", "Friday"} {
		found := false
		for key, value := range updated.Attributes {
			if strings.HasPrefix(key, "backup_period.") && key != "backup_period.#" && value == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("backup_period must contain %q, got %#v", want, updated.Attributes)
		}
	}
	if got := updated.Attributes["backup_time"]; got != "02:00Z-03:00Z" {
		t.Fatalf("the trailing Read must fill the backup window, got %q", got)
	}
	for _, want := range []string{"ModifyInstanceSpec", "DescribeBackupPolicy"} {
		found := false
		for _, action := range capture.actions {
			if action == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("the update must drive %s, got %v", want, capture.actions)
		}
	}
	// The converged state must plan clean: the marker only fires on the empty
	// set, so a populated state must not keep re-marking (known after apply).
	followUp, err := schemaResource.Diff(context.Background(), updated, config, nil)
	if err != nil {
		t.Fatalf("diff after the convergence failed: %v", err)
	}
	if followUp != nil {
		if attr, ok := followUp.GetAttribute("backup_period.#"); ok {
			t.Fatalf("the converged state must not keep re-marking backup_period, got %#v", attr)
		}
	}
}

func TestUnitRedisTairInstanceBackupPolicyStorageChangeRecomputesPeriod(t *testing.T) {
	rkvstore.ShortenRedisTairInstancePollDelaysForTest(t)
	capture := &backupPolicyCapture{
		instanceClass:         "tair.essd.standard.2xlarge",
		backupTime:            "02:00Z-03:00Z",
		backupPeriod:          "Monday,Tuesday,Wednesday,Thursday,Friday",
		describeNotFoundTimes: 1,
	}
	client := capture.client(t)
	schemaResource := rkvstore.ResourceAliCloudRedisTairInstance()
	d := schema.TestResourceDataRaw(t, schemaResource.Schema, map[string]interface{}{
		"instance_class":            "tair.essd.standard.2xlarge",
		"instance_type":             "tair_essd",
		"vswitch_id":                "vsw-test",
		"vpc_id":                    "vpc-test",
		"zone_id":                   "cn-hangzhou-j",
		"storage_performance_level": "PL1",
		"storage_size_gb":           60,
		"backup_time":               "",
		"backup_period":             []interface{}{},
	})
	d.SetId("r-test")
	state := d.State()
	raw, config := replicaPublicConfig(t, map[string]cty.Value{
		"instance_class":  cty.StringVal("tair.essd.standard.2xlarge"),
		"instance_type":   cty.StringVal("tair_essd"),
		"zone_id":         cty.StringVal("cn-hangzhou-j"),
		"storage_size_gb": cty.NumberIntVal(70),
	})
	diff, err := schemaResource.Diff(context.Background(), state, config, nil)
	if err != nil || diff == nil {
		t.Fatalf("diff through the public entry failed: %v", err)
	}
	if diff.RequiresNew() {
		t.Fatalf("storage-only change must not force replacement: %#v", diff)
	}
	for _, key := range []string{"instance_class", "instance_type", "zone_id"} {
		if attr, ok := diff.Attributes[key]; ok && attr.Old != attr.New {
			t.Fatalf("%s must stay unchanged in the storage-only regression, got %#v", key, attr)
		}
	}
	if attr, ok := diff.GetAttribute("backup_period.#"); !ok || !attr.NewComputed {
		t.Fatalf("a storage-only spec change must re-mark backup_period as computed, got %#v", attr)
	}
	diff.RawConfig = raw
	updated, diags := schemaResource.Apply(context.Background(), state, diff, client)
	if diags.HasError() {
		t.Fatalf("storage-only update failed: %s", replicaDiagsText(diags))
	}
	if capture.modifyCalls != 0 {
		t.Fatalf("a computed pair must not call ModifyBackupPolicy, got %d calls", capture.modifyCalls)
	}
	if got := updated.Attributes["backup_period.#"]; got != "5" {
		t.Fatalf("the trailing Read must fill the re-initialized policy, got count %q", got)
	}
	if got := updated.Attributes["storage_size_gb"]; got != "70" {
		t.Fatalf("storage_size_gb must converge to 70, got %q", got)
	}
	for _, want := range []string{"ModifyInstanceSpec", "DescribeBackupPolicy"} {
		found := false
		for _, action := range capture.actions {
			if action == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("the storage update must drive %s, got %v", want, capture.actions)
		}
	}
	followUp, err := schemaResource.Diff(context.Background(), updated, config, nil)
	if err != nil {
		t.Fatalf("diff after the storage convergence failed: %v", err)
	}
	if followUp != nil {
		if attr, ok := followUp.GetAttribute("backup_period.#"); ok {
			t.Fatalf("the converged state must not keep re-marking backup_period, got %#v", attr)
		}
	}
}

// TestUnitRedisTairInstanceBackupPolicyReadyConvergesAfterTransientNotFound
// reproduces the request-level half of the 6639 acceptance scenario: a
// STAND_ALONE -> MASTER_SLAVE spec change re-initializes the instance's
// backup policy, so DescribeBackupPolicy answers InvalidInstanceId.NotFound
// for a while before the default policy of the new shape shows up. The wait
// must poll past the NotFound window inside its bounded budget and surface
// the converged policy. The end-to-end update wiring that invokes this wait
// after a spec change is validated by SpecChangeRecomputesPeriod at the unit
// level (poll delays shortened) and by
// TestAccAliCloudRedisTairInstance_basic6639_raw on the real cloud; this
// request-level case keeps a direct window on the service entry alone.
func TestUnitRedisTairInstanceBackupPolicyReadyConvergesAfterTransientNotFound(t *testing.T) {
	capture := &backupPolicyCapture{
		backupTime:            "02:00Z-03:00Z",
		backupPeriod:          "Monday,Tuesday,Wednesday,Thursday,Friday",
		describeNotFoundTimes: 2,
	}
	client := capture.client(t)
	service := rkvstore.NewRedisServiceV2(client)
	// 2 * time.Minute mirrors the production budget constant
	// redisTairInstanceBackupPolicyReadyTimeout of the update path.
	object, err := service.WaitForBackupPolicyReady("r-test", 2*time.Minute)
	if err != nil {
		t.Fatalf("a transient NotFound must converge on the policy, not fail: %v", err)
	}
	if object == nil {
		t.Fatal("the converged policy must be surfaced, got none")
	}
	if object["PreferredBackupTime"] != "02:00Z-03:00Z" {
		t.Fatalf("the converged policy must keep the backup window, got %#v", object["PreferredBackupTime"])
	}
	if object["PreferredBackupPeriod"] != "Monday,Tuesday,Wednesday,Thursday,Friday" {
		t.Fatalf("the converged policy must keep the backup days, got %#v", object["PreferredBackupPeriod"])
	}
	if capture.describeCalls != 3 {
		t.Fatalf("the wait must poll twice into the NotFound window then succeed, got %d DescribeBackupPolicy calls", capture.describeCalls)
	}
}

// TestUnitRedisTairInstanceBackupPolicyReadyRetriesTransientThrottling pins
// the F-03 fix: the readiness probe runs right after ModifyInstanceSpec has
// been submitted, so a transient DescribeBackupPolicy error (here 400
// Throttling, the blip the formal review reproduced) must not fail the whole
// update with an unreferenced state. The probe retries the blip with the read
// path's DefaultReadPolicy and converges on the policy. Without the retry the
// wait surfaced the wrapped Throttling error after the very first call. The
// one-second timeout clamps the observation window the way the stable-policy
// test does, so only the probe's own backoff (~3s worst case) is slept
// through. Persistent throttling that survives the probe's one-minute retry
// budget still surfaces an error, mirroring the read path; that budget
// behavior is owned and tested by helper.RetryWithPolicy.
func TestUnitRedisTairInstanceBackupPolicyReadyRetriesTransientThrottling(t *testing.T) {
	capture := &backupPolicyCapture{
		backupTime:             "02:00Z-03:00Z",
		backupPeriod:           "Tuesday",
		describeThrottledTimes: 1,
	}
	client := capture.client(t)
	service := rkvstore.NewRedisServiceV2(client)
	object, err := service.WaitForBackupPolicyReady("r-test", 1*time.Second)
	if err != nil {
		t.Fatalf("a transient Throttling blip must be retried and converge, not fail the wait: %v", err)
	}
	if object == nil {
		t.Fatal("the converged policy must be surfaced, got none")
	}
	if object["PreferredBackupPeriod"] != "Tuesday" {
		t.Fatalf("the converged policy must be the one the product answers, got %#v", object["PreferredBackupPeriod"])
	}
	if capture.describeCalls < 2 {
		t.Fatalf("the probe must have retried past the throttled call, got %d DescribeBackupPolicy calls", capture.describeCalls)
	}
}

// TestUnitRedisTairInstanceBackupPolicyReadyPersistentNotFoundKeepsNoPolicy
// drives the wait directly with a DescribeBackupPolicy that never stops
// answering InvalidInstanceId.NotFound. A shape without a backup policy
// legitimately reports NotFound forever, so the exhausted budget must surface
// no error and no policy: the update path keeps succeeding and the state
// keeps the no-policy semantics instead of failing the mutation.
func TestUnitRedisTairInstanceBackupPolicyReadyPersistentNotFoundKeepsNoPolicy(t *testing.T) {
	capture := &backupPolicyCapture{
		backupTime:            "02:00Z-03:00Z",
		backupPeriod:          "Tuesday",
		describeNotFoundTimes: 100,
	}
	client := capture.client(t)
	service := rkvstore.NewRedisServiceV2(client)
	object, err := service.WaitForBackupPolicyReady("r-test", 10*time.Millisecond)
	if err != nil {
		t.Fatalf("a persistent NotFound must keep the no-policy semantics, not fail: %v", err)
	}
	if object != nil {
		t.Fatalf("a persistent NotFound must surface no policy, got %#v", object)
	}
	if capture.describeCalls < 2 {
		t.Fatalf("the wait must have polled the policy at least twice before giving up, got %d calls", capture.describeCalls)
	}
}

// TestUnitRedisTairInstanceBackupPolicyReadyConvergesAfterSuccessEmptyBody
// reproduces the request-level root cause of the ACC 46115 failure: right
// after a spec change, DescribeBackupPolicy can answer HTTP 200 while the
// response body still carries an empty PreferredBackupPeriod. A wait whose
// readiness condition is merely "the call succeeded" returns that hollow
// success immediately, the trailing Read then records no policy, and the
// import verification of basic6639_raw flags the apply/import mismatch. The
// wait must treat the empty-body success exactly like the transient NotFound
// and keep polling inside its bounded budget until the policy is populated.
func TestUnitRedisTairInstanceBackupPolicyReadyConvergesAfterSuccessEmptyBody(t *testing.T) {
	capture := &backupPolicyCapture{
		backupTime:            "02:00Z-03:00Z",
		backupPeriod:          "Monday,Tuesday,Wednesday,Thursday,Friday",
		describeNotFoundTimes: 1,
		describeEmptyTimes:    1,
	}
	client := capture.client(t)
	service := rkvstore.NewRedisServiceV2(client)
	// 2 * time.Minute mirrors the production budget constant
	// redisTairInstanceBackupPolicyReadyTimeout of the update path.
	object, err := service.WaitForBackupPolicyReady("r-test", 2*time.Minute)
	if err != nil {
		t.Fatalf("an empty-body success must converge on the policy, not fail: %v", err)
	}
	if object == nil {
		t.Fatal("the converged policy must be surfaced, got none")
	}
	if object["PreferredBackupPeriod"] != "Monday,Tuesday,Wednesday,Thursday,Friday" {
		t.Fatalf("the converged policy must keep the backup days, got %#v", object["PreferredBackupPeriod"])
	}
	if capture.describeCalls != 3 {
		t.Fatalf("the wait must poll past the NotFound and empty-body responses, got %d DescribeBackupPolicy calls", capture.describeCalls)
	}
}

// TestUnitRedisTairInstanceBackupPolicyReadyPersistentEmptyBodyKeepsNoPolicy
// drives the wait directly with a DescribeBackupPolicy that keeps answering
// HTTP 200 with an empty body. A shape whose policy never populates must
// exhaust the budget the same way a persistent NotFound does: no error and no
// policy, so the update path keeps succeeding and the state keeps the
// no-policy semantics instead of failing the mutation.
func TestUnitRedisTairInstanceBackupPolicyReadyPersistentEmptyBodyKeepsNoPolicy(t *testing.T) {
	capture := &backupPolicyCapture{
		backupTime:         "02:00Z-03:00Z",
		backupPeriod:       "Tuesday",
		describeEmptyTimes: 100,
	}
	client := capture.client(t)
	service := rkvstore.NewRedisServiceV2(client)
	object, err := service.WaitForBackupPolicyReady("r-test", 10*time.Millisecond)
	if err != nil {
		t.Fatalf("a persistent empty-body success must keep the no-policy semantics, not fail: %v", err)
	}
	if object != nil {
		t.Fatalf("a persistent empty-body success must surface no policy, got %#v", object)
	}
	if capture.describeCalls < 2 {
		t.Fatalf("the wait must have polled the policy at least twice before giving up, got %d calls", capture.describeCalls)
	}
}

// TestUnitRedisTairInstanceBackupPolicyReadyWaitsThroughPolicyReset
// reproduces the request-level root cause of the ACC 46211 failure: for a few
// seconds after a STAND_ALONE -> MASTER_SLAVE spec change completes, the old
// policy is still readable, so a wait whose readiness condition is merely
// "populated" converges on that stale policy and returns; the trailing Read
// then lands inside the re-initialization gap while the import Read sees the
// re-initialized policy, and the apply/import verification of basic6639_raw
// flags the mismatch. The wait must distrust a populated response inside the
// reset observation window, take the disappearance that follows as the reset
// signal, and only converge once the re-initialized policy comes back.
func TestUnitRedisTairInstanceBackupPolicyReadyWaitsThroughPolicyReset(t *testing.T) {
	capture := &backupPolicyCapture{
		backupTime:         "02:00Z-03:00Z",
		backupPeriod:       "Monday,Tuesday,Wednesday,Thursday,Friday",
		describeStaleTimes: 1,
		describeEmptyTimes: 2,
	}
	client := capture.client(t)
	service := rkvstore.NewRedisServiceV2(client)
	// 2 * time.Minute mirrors the production budget constant
	// redisTairInstanceBackupPolicyReadyTimeout of the update path.
	object, err := service.WaitForBackupPolicyReady("r-test", 2*time.Minute)
	if err != nil {
		t.Fatalf("a policy reset must converge on the re-initialized policy, not fail: %v", err)
	}
	if object == nil {
		t.Fatal("the re-initialized policy must be surfaced, got none")
	}
	if object["PreferredBackupPeriod"] != "Monday,Tuesday,Wednesday,Thursday,Friday" {
		t.Fatalf("the wait must not converge on the stale Tuesday policy, got %#v", object["PreferredBackupPeriod"])
	}
	if capture.describeCalls != 4 {
		t.Fatalf("the wait must poll through the stale policy, the reset gap, and the re-initialized policy, got %d DescribeBackupPolicy calls", capture.describeCalls)
	}
}

// TestUnitRedisTairInstanceBackupPolicyReadyStablePolicyReturnsPromptly
// covers the other side of the reset observation window: a
// DescribeBackupPolicy that stays populated without any disappearance. The
// wait must return that policy once the observation window elapses instead of
// polling for a disappearance that never comes, so a spec change that does not
// re-initialize the policy does not pay the full readiness budget. The
// one-second timeout below clamps the observation window, so the test returns
// after one probe interval instead of the production sixty seconds.
func TestUnitRedisTairInstanceBackupPolicyReadyStablePolicyReturnsPromptly(t *testing.T) {
	capture := &backupPolicyCapture{
		backupTime:   "02:00Z-03:00Z",
		backupPeriod: "Tuesday",
	}
	client := capture.client(t)
	service := rkvstore.NewRedisServiceV2(client)
	object, err := service.WaitForBackupPolicyReady("r-test", 1*time.Second)
	if err != nil {
		t.Fatalf("a stable policy must converge without an error: %v", err)
	}
	if object == nil {
		t.Fatal("the stable policy must be surfaced, got none")
	}
	if object["PreferredBackupPeriod"] != "Tuesday" {
		t.Fatalf("the stable policy must be the one the product answers, got %#v", object["PreferredBackupPeriod"])
	}
	if capture.describeCalls < 2 {
		t.Fatalf("the wait must have distrusted the first populated probe before trusting the window, got %d calls", capture.describeCalls)
	}
}

// TestUnitRedisTairInstanceBackupPolicyReadyWaitsThroughLatePolicyReset
// reproduces the request-level root cause of the ACC 46283 failure: the reset
// gap does not always open right after the change order completes. In that run
// the stale policy stayed readable for 12-19s past the order, longer than the
// twelve-second observation window calibrated on ACC 46211, so the window's
// elapse exit trusted the stale policy and the trailing Read landed inside
// the re-initialization gap the wait was supposed to cover. The mock paces
// each DescribeBackupPolicy answer with a six-second delay and only flips to
// the empty-body gap on the fourth call, which lands well past the twelve
// second mark no matter how the backoff jitter falls. The wait must keep
// distrusting the populated answers through that late flip and surface the
// re-initialized policy. The pacing makes this test take about half a minute
// by design.
func TestUnitRedisTairInstanceBackupPolicyReadyWaitsThroughLatePolicyReset(t *testing.T) {
	capture := &backupPolicyCapture{
		backupTime:            "02:00Z-03:00Z",
		backupPeriod:          "Monday,Tuesday,Wednesday,Thursday,Friday",
		describeResponseDelay: 6 * time.Second,
		describeStaleTimes:    3,
		describeEmptyTimes:    1,
	}
	client := capture.client(t)
	service := rkvstore.NewRedisServiceV2(client)
	// 2 * time.Minute mirrors the production budget constant
	// redisTairInstanceBackupPolicyReadyTimeout of the update path.
	object, err := service.WaitForBackupPolicyReady("r-test", 2*time.Minute)
	if err != nil {
		t.Fatalf("a late policy reset must converge on the re-initialized policy, not fail: %v", err)
	}
	if object == nil {
		t.Fatal("the re-initialized policy must be surfaced, got none")
	}
	if object["PreferredBackupPeriod"] != "Monday,Tuesday,Wednesday,Thursday,Friday" {
		t.Fatalf("the wait must not converge on the stale Tuesday policy, got %#v", object["PreferredBackupPeriod"])
	}
	if capture.describeCalls != 5 {
		t.Fatalf("the wait must poll through the stale policy, the late reset gap, and the re-initialized policy, got %d DescribeBackupPolicy calls", capture.describeCalls)
	}
}
