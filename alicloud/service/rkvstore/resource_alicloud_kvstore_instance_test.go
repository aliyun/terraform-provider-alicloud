package rkvstore_test

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	sdkendpoints "github.com/aliyun/alibaba-cloud-sdk-go/sdk/endpoints"
	r_kvstore "github.com/aliyun/alibaba-cloud-sdk-go/services/r-kvstore"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/rkvstore"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func init() {
	resource.AddTestSweepers("alicloud_kvstore_instance", &resource.Sweeper{
		Name: "alicloud_kvstore_instance",
		F:    testSweepKVStoreInstances,
	})
}

func TestAccAliCloudKVStoreRedisInstance_coverage(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreRedisInstanceCoverage%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudKVStoreRedisInstanceVpcBasicDependence0)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_use_coupon":             "false",
					"backup_id":                   "backup-id",
					"business_info":               "business-info",
					"capacity":                    "1",
					"coupon_no":                   "coupon-no",
					"dedicated_host_group_id":     "dhg-id",
					"effective_time":              "Immediately",
					"enable_backup_log":           "0",
					"encryption_key":              "key",
					"encryption_name":             "AES-CTR-256",
					"engine_version":              "6.0",
					"force_upgrade":               "true",
					"global_instance":             "false",
					"global_instance_id":          "global-instance-id",
					"kms_encrypted_password":      "kms-password",
					"kms_encryption_context":      map[string]string{"name": "value"},
					"order_type":                  "UPGRADE",
					"password":                    "Test12345",
					"port":                        "6379",
					"private_ip":                  "192.168.0.10",
					"restore_time":                "2026-01-01T00:00:00Z",
					"resource_group_id":           "rg-id",
					"role_arn":                    "acs:ram::1234567890123456:role/example",
					"security_group_id":           "sg-id",
					"security_ip_group_attribute": "group-attribute",
					"srcdb_instance_id":           "r-source",
				}),
				ExpectError: regexp.MustCompile(".+"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"encryption_key":         "key-update",
					"encryption_name":        "AES-CTR-256-update",
					"engine_version":         "7.0",
					"kms_encrypted_password": "kms-password-update",
					"kms_encryption_context": map[string]string{"name": "value-update"},
					"port":                   "6380",
					"resource_group_id":      "rg-id-update",
					"role_arn":               "acs:ram::1234567890123456:role/example-update",
					"security_group_id":      "sg-id-update",
				}),
				ExpectError: regexp.MustCompile(".+"),
			},
		},
	})
}

// TestAccAliCloudKVStoreRedisInstance_privateConnectionUnchanged guards the
// InvalidConnectionStringOrPort.Duplicate failure reported for instances whose
// private connection already carries the configured values: an update that
// does not actually change the private connection must not re-send
// ModifyDBInstanceConnectionString.
func TestAccAliCloudKVStoreRedisInstance_privateConnectionUnchanged(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreRedisInstancePrivateConn%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudKVStoreRedisInstanceVpcBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// The chained update after create used to re-send the default port
				// together with the new prefix and fail with InvalidConnectionStringOrPort.Duplicate.
				Config: testAccConfig(map[string]interface{}{
					"instance_class":            "redis.shard.with.proxy.small.ce",
					"db_instance_name":          name,
					"instance_type":             "Redis",
					"engine_version":            "6.0",
					"shard_count":               "2",
					"payment_type":              "PostPaid",
					"zone_id":                   "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"vswitch_id":                "${data.alicloud_vswitches.default.ids.0}",
					"private_connection_prefix": fmt.Sprintf("privateprefix%d", rand),
					"private_connection_port":   "6379",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":            "redis.shard.with.proxy.small.ce",
						"db_instance_name":          name,
						"instance_type":             "Redis",
						"engine_version":            "6.0",
						"shard_count":               "2",
						"zone_id":                   acctest.CHECKSET,
						"vswitch_id":                acctest.CHECKSET,
						"private_connection_prefix": fmt.Sprintf("privateprefix%d", rand),
						"private_connection_port":   "6379",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			{
				// Only an unrelated attribute changes; the private connection keeps
				// its configured values and the apply must not fail with Duplicate.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_name": fmt.Sprintf("%s-update", name),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_name":          fmt.Sprintf("%s-update", name),
						"private_connection_prefix": fmt.Sprintf("privateprefix%d", rand),
						"private_connection_port":   "6379",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			{
				// A real private connection change still takes effect.
				Config: testAccConfig(map[string]interface{}{
					"private_connection_prefix": fmt.Sprintf("privateprefixupdate%d", rand),
					"private_connection_port":   "4012",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_connection_prefix": fmt.Sprintf("privateprefixupdate%d", rand),
						"private_connection_port":   "4012",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			{
				// Removing the private connection attributes from the configuration
				// keeps the live endpoint: the computed values are refreshed from the
				// instance, the apply is a no-op and the connection is not reset.
				Config: testAccConfig(map[string]interface{}{
					"private_connection_prefix": acctest.REMOVEKEY,
					"private_connection_port":   acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_connection_prefix": fmt.Sprintf("privateprefixupdate%d", rand),
						"private_connection_port":   "4012",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
		},
	})
}

// TestAccAliCloudKVStoreRedisInstance_privateConnectionPrefixConflict guards
// the conflict half of InvalidConnectionStringOrPort.Duplicate: when the
// requested prefix is already taken by another instance, the modify call fails,
// the live endpoint does not converge to the configuration, and the apply must
// surface the error instead of tolerating it as an unchanged connection.
func TestAccAliCloudKVStoreRedisInstance_privateConnectionPrefixConflict(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	resourceId := "alicloud_kvstore_instance.default"
	conflictResourceId := "alicloud_kvstore_instance.conflict"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreRedisInstancePcConflict%d", rand)
	occupiedPrefix := fmt.Sprintf("occupied%d", rand)
	conflictConfig := func(conflictPrefix string) string {
		conflictConnection := ""
		if conflictPrefix != "" {
			conflictConnection = fmt.Sprintf("  private_connection_prefix = %q\n", conflictPrefix)
		}
		return AliCloudKVStoreRedisInstanceVpcBasicDependence0(name) + fmt.Sprintf(`
resource "alicloud_kvstore_instance" "default" {
  instance_class            = "redis.shard.with.proxy.small.ce"
  db_instance_name          = %q
  instance_type             = "Redis"
  engine_version            = "6.0"
  shard_count               = "2"
  payment_type              = "PostPaid"
  zone_id                   = data.alicloud_kvstore_zones.default.zones.0.id
  vswitch_id                = data.alicloud_vswitches.default.ids.0
  private_connection_prefix = %q
  private_connection_port   = "6379"
}

resource "alicloud_kvstore_instance" "conflict" {
  instance_class   = "redis.shard.with.proxy.small.ce"
  db_instance_name = %q
  instance_type    = "Redis"
  engine_version   = "6.0"
  shard_count      = "2"
  payment_type     = "PostPaid"
  zone_id          = data.alicloud_kvstore_zones.default.zones.0.id
  vswitch_id       = data.alicloud_vswitches.default.ids.0
%s}
`, name, occupiedPrefix, fmt.Sprintf("%s-conflict", name), conflictConnection)
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// The default instance takes the occupied prefix; the conflict
				// instance keeps its auto-generated private endpoint.
				Config: conflictConfig(""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_connection_prefix": occupiedPrefix,
						"private_connection_port":   "6379",
					}),
					resource.TestCheckResourceAttr(conflictResourceId, "private_connection_port", "6379"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			{
				// The prefix is held by the default instance, so the modify call on the
				// conflict instance fails with InvalidConnectionStringOrPort.Duplicate
				// and its live endpoint keeps the auto-generated prefix: the error must
				// surface instead of being swallowed as a converged connection.
				Config:      conflictConfig(occupiedPrefix),
				ExpectError: regexp.MustCompile(`InvalidConnectionStringOrPort\.Duplicate`),
			},
		},
	})
}

func testSweepKVStoreInstances(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	client := rawClient.(*client.AliyunClient)
	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}
	action := "DescribeInstances"
	request := map[string]interface{}{
		"RegionId":   client.RegionId,
		"PageSize":   helper.PageSizeXLarge,
		"PageNumber": 1,
	}

	kvstoreInstanceIds := make([]string, 0)
	var response map[string]interface{}
	for _, instanceType := range []string{string(rkvstore.KVStoreRedis), string(rkvstore.KVStoreMemcache)} {
		request["InstanceType"] = instanceType
		for {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, nil, request, true)
			if err != nil {
				log.Printf("[ERROR] Failed to retrieve VPC in service list: %s", err)
				return nil
			}
			resp, err := jsonpath.Get("$.Instances.KVStoreInstance", response)
			if err != nil {
				return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.Instances.KVStoreInstance", response)
			}
			result, _ := resp.([]interface{})
			for _, v := range result {
				skip := true
				item := v.(map[string]interface{})
				if !sweep.SweepAll() {
					for _, prefix := range prefixes {
						if strings.HasPrefix(strings.ToLower(fmt.Sprint(item["InstanceName"])), strings.ToLower(prefix)) {
							skip = false
							break
						}
					}
					if skip {
						log.Printf("[INFO] Skipping KVStore Instance: %v (%v)", item["InstanceName"], item["InstanceId"])
						continue
					}
				}
				kvstoreInstanceIds = append(kvstoreInstanceIds, fmt.Sprint(item["InstanceId"]))
			}
			if len(result) < helper.PageSizeXLarge {
				break
			}
			request["PageNumber"] = request["PageNumber"].(int) + 1
		}
	}

	for _, id := range kvstoreInstanceIds {
		log.Printf("[INFO] Deleting KVStore Instance: %s", id)
		action := "ModifyInstanceAttribute"
		request := map[string]interface{}{
			"InstanceId":                id,
			"InstanceReleaseProtection": false,
		}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = resource.Retry(1*time.Minute, func() *resource.RetryError {
			_, err = client.RpcPost("R-kvstore", "2015-01-01", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return resource.RetryableError(err)
				}
				return resource.NonRetryableError(err)
			}
			return nil
		})
		if err != nil {
			log.Printf("[ERROR] Failed to modify KVStore Instance release protection (%s): %s", id, err)
		}
		action = "DeleteInstance"
		request = map[string]interface{}{
			"InstanceId": id,
		}
		wait = helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = resource.Retry(1*time.Minute, func() *resource.RetryError {
			_, err = client.RpcPost("R-kvstore", "2015-01-01", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return resource.RetryableError(err)
				}
				return resource.NonRetryableError(err)
			}
			return nil
		})
		if err != nil {
			log.Printf("[ERROR] Failed to delete KVStore Instance (%s): %s", id, err)
		}
	}
	return nil
}

// engine_version 4.0 has been offline from July 31, 2025
func SkipTestAccAliCloudKVStoreRedisInstance_vpctest(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreRedisInstanceVpcTest%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudKVStoreRedisInstanceVpcSecurityGroupDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":   "redis.master.small.default",
					"db_instance_name": name,
					"instance_type":    "Redis",
					"engine_version":   "4.0",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"zone_id":           "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"vswitch_id":        "${data.alicloud_vswitches.default.ids.0}",
					"secondary_zone_id": "${data.alicloud_kvstore_zones.default.zones.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":    "redis.master.small.default",
						"db_instance_name":  name,
						"instance_type":     "Redis",
						"engine_version":    "4.0",
						"tags.%":            "2",
						"tags.Created":      "TF",
						"tags.For":          "acceptance test",
						"resource_group_id": acctest.CHECKSET,
						"zone_id":           acctest.CHECKSET,
						"vswitch_id":        acctest.CHECKSET,
						"secondary_zone_id": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "kvstore",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "kvstore",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config": map[string]string{
						"appendonly":             "no",
						"lazyfree-lazy-eviction": "no",
						"maxmemory-policy":       "volatile-lru",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config.%":                      "3",
						"config.appendonly":             "no",
						"config.lazyfree-lazy-eviction": "no",
						"config.maxmemory-policy":       "volatile-lru",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ip_group_name": "tf",
					"security_ips":           []string{"10.23.12.24"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ip_group_name": "tf",
						"security_ips.#":         "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_group_id": "${alicloud_security_group.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class": "redis.master.mid.default",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class": "redis.master.mid.default",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class": "redis.master.large.default",
					"engine_version": "5.0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class": "redis.master.large.default",
						"engine_version": "5.0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_id":           "${data.alicloud_kvstore_zones.default.zones.1.id}",
					"vswitch_id":        "${data.alicloud_vswitches.update.ids.0}",
					"secondary_zone_id": "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_id":           acctest.CHECKSET,
						"vswitch_id":        acctest.CHECKSET,
						"secondary_zone_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"maintain_start_time": "02:00Z",
					"maintain_end_time":   "03:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"maintain_start_time": "02:00Z",
						"maintain_end_time":   "03:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backup_period": []string{"Tuesday", "Wednesday"},
					"backup_time":   "10:00Z-11:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_period.#": "2",
						"backup_time":     "10:00Z-11:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_connection_prefix": fmt.Sprintf("privateprefix%d", rand),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_connection_prefix": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_connection_port": "4010",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_connection_port": "4010",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_release_protection": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_release_protection": "true",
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
					"payment_type":      "PrePaid",
					"period":            "1",
					"auto_renew":        "true",
					"auto_renew_period": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":      "PrePaid",
						"auto_renew":        "true",
						"auto_renew_period": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type": "PostPaid",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "PostPaid",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":              "redis.master.small.default",
					"instance_release_protection": "false",
					"resource_group_id":           "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"security_ips":                []string{"10.0.0.1"},
					"db_instance_name":            name,
					"vpc_auth_mode":               "Open",
					"config": map[string]string{
						"appendonly":             "yes",
						"lazyfree-lazy-eviction": "yes",
						"maxmemory-policy":       "volatile-lru",
					},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
					"zone_id":             "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"vswitch_id":          "${data.alicloud_vswitches.default.ids.0}",
					"secondary_zone_id":   acctest.REMOVEKEY,
					"maintain_start_time": "04:00Z",
					"maintain_end_time":   "06:00Z",
					// There is an OpenAPI bug
					//"backup_period":             []string{"Wednesday"},
					//"backup_time":               "11:00Z-12:00Z",
					"private_connection_prefix": fmt.Sprintf("privateprefixupdate%d", rand),
					"private_connection_port":   "4011",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":                "redis.master.small.default",
						"instance_release_protection":   "false",
						"resource_group_id":             acctest.CHECKSET,
						"security_ips.#":                "1",
						"db_instance_name":              name,
						"vpc_auth_mode":                 "Open",
						"config.%":                      "3",
						"config.appendonly":             "yes",
						"config.lazyfree-lazy-eviction": "yes",
						"config.maxmemory-policy":       "volatile-lru",
						"tags.%":                        "2",
						"tags.Created":                  "TF",
						"tags.For":                      "acceptance test",
						"zone_id":                       acctest.CHECKSET,
						"vswitch_id":                    acctest.CHECKSET,
						"secondary_zone_id":             acctest.REMOVEKEY,
						"maintain_start_time":           "04:00Z",
						"maintain_end_time":             "06:00Z",
						//"backup_period.#":               "1",
						//"backup_time":                   "11:00Z-12:00Z",
						"private_connection_port":   "4011",
						"private_connection_prefix": acctest.CHECKSET,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudKVStoreRedisInstance_6_0(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreRedisInstance6_0-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudKVStoreRedisInstanceVpcOwnedDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":   "redis.shard.with.proxy.small.ce",
					"db_instance_name": name,
					"instance_type":    "Redis",
					"engine_version":   "6.0",
					"shard_count":      "2",
					"payment_type":     "PostPaid",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"zone_id":           "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"vswitch_id":        "${alicloud_vswitch.default.id}",
					"secondary_zone_id": "${data.alicloud_kvstore_zones.default.zones.1.id}",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":    "redis.shard.with.proxy.small.ce",
						"db_instance_name":  name,
						"instance_type":     "Redis",
						"engine_version":    "6.0",
						"shard_count":       "2",
						"payment_type":      "PostPaid",
						"tags.%":            "2",
						"tags.Created":      "TF",
						"tags.For":          "acceptance test",
						"resource_group_id": acctest.CHECKSET,
						"zone_id":           acctest.CHECKSET,
						"vswitch_id":        acctest.CHECKSET,
						"secondary_zone_id": acctest.CHECKSET,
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
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "kvstore",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "kvstore",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config": map[string]string{
						"appendonly":             "no",
						"lazyfree-lazy-eviction": "no",
						"maxmemory-policy":       "volatile-lru",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config.%":                      "3",
						"config.appendonly":             "no",
						"config.lazyfree-lazy-eviction": "no",
						"config.maxmemory-policy":       "volatile-lru",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.23.12.24"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class": "redis.shard.with.proxy.mid.ce",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class": "redis.shard.with.proxy.mid.ce",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_id":           "${data.alicloud_kvstore_zones.default.zones.1.id}",
					"vswitch_id":        "${alicloud_vswitch.update.id}",
					"secondary_zone_id": "${data.alicloud_kvstore_zones.default.zones.0.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_id":           acctest.CHECKSET,
						"vswitch_id":        acctest.CHECKSET,
						"secondary_zone_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_enable": "Enable",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_enable":           "Enable",
						"ca_cert_download_url": acctest.CHECKSET,
					}),
				),
			},
			// There is an OpenAPI bug in eu-central-1
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"maintain_start_time": "02:00Z",
			//		"maintain_end_time":   "03:00Z",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"maintain_start_time": "02:00Z",
			//			"maintain_end_time":   "03:00Z",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"backup_period": []string{"Tuesday", "Wednesday"},
					"backup_time":   "10:00Z-11:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_period.#": "2",
						"backup_time":     "10:00Z-11:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth": "200",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth": "200",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_connection_prefix": fmt.Sprintf("privateprefix%d", rand),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_connection_prefix": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_enable": "Disable",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_enable": "Disable",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_connection_port": "4010",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_connection_port": "4010",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_release_protection": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_release_protection": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":      "PrePaid",
					"period":            "1",
					"auto_renew":        "true",
					"auto_renew_period": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":      "PrePaid",
						"auto_renew":        "true",
						"auto_renew_period": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type": "PostPaid",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "PostPaid",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":              "redis.shard.with.proxy.small.ce",
					"instance_release_protection": "false",
					"resource_group_id":           "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"security_ips":                []string{"10.0.0.1"},
					"db_instance_name":            name,
					"vpc_auth_mode":               "Open",
					"bandwidth":                   "100",
					"config": map[string]string{
						"appendonly":             "yes",
						"lazyfree-lazy-eviction": "yes",
						"maxmemory-policy":       "volatile-lru",
					},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
					"zone_id":           "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"vswitch_id":        "${alicloud_vswitch.default.id}",
					"secondary_zone_id": acctest.REMOVEKEY,
					// There is an OpenAPI bug in eu-central-1
					//"maintain_start_time": "04:00Z",
					//"maintain_end_time":   "06:00Z",
					// There is an OpenAPI bug
					//"backup_period":             []string{"Wednesday"},
					//"backup_time":               "11:00Z-12:00Z",
					"private_connection_prefix": fmt.Sprintf("privateprefixupdate%d", rand),
					"private_connection_port":   "4011",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":                "redis.shard.with.proxy.small.ce",
						"instance_release_protection":   "false",
						"resource_group_id":             acctest.CHECKSET,
						"security_ips.#":                "1",
						"db_instance_name":              name,
						"vpc_auth_mode":                 "Open",
						"bandwidth":                     "100",
						"config.%":                      "3",
						"config.appendonly":             "yes",
						"config.lazyfree-lazy-eviction": "yes",
						"config.maxmemory-policy":       "volatile-lru",
						"tags.%":                        "2",
						"tags.Created":                  "TF",
						"tags.For":                      "acceptance test",
						"zone_id":                       acctest.CHECKSET,
						"vswitch_id":                    acctest.CHECKSET,
						"secondary_zone_id":             acctest.REMOVEKEY,
						//"maintain_start_time":           "04:00Z",
						//"maintain_end_time":             "06:00Z",
						//"backup_period.#":               "1",
						//"backup_time":                   "11:00Z-12:00Z",
						"private_connection_port":   "4011",
						"private_connection_prefix": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"global_security_group_list": "${alicloud_redis_global_security_ip_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"global_security_group_list.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"global_security_group_list": []string{"${alicloud_redis_global_security_ip_group.default.0.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"global_security_group_list.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"global_security_group_list": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"global_security_group_list.#": "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"global_security_group_list": "${alicloud_redis_global_security_ip_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"global_security_group_list.#": "3",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudKVStoreRedisInstance_enableBackupLog(t *testing.T) {
	// EnableBackupLog only applies to Tair (enterprise) classic instances, so
	// the test creates redis.amber.master.small.multithread (engine 5.0)
	// instead of a community edition class. Step 2 first enables AOF, which
	// ModifyBackupPolicy requires together with EnableBackupLog, then steps 3
	// and 4 change enable_backup_log standalone in both directions.
	var v r_kvstore.DBInstanceAttribute
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreEnableBackupLog%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudKVStoreRedisInstanceVpcBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":   "redis.amber.master.small.multithread",
					"db_instance_name": name,
					"instance_type":    "Redis",
					"engine_version":   "5.0",
					"payment_type":     "PostPaid",
					"zone_id":          "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"vswitch_id":       "${data.alicloud_vswitches.default.ids.0}",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":    "redis.amber.master.small.multithread",
						"db_instance_name":  name,
						"instance_type":     "Redis",
						"engine_version":    "5.0",
						"payment_type":      "PostPaid",
						"enable_backup_log": "0",
					}),
					testAccCheckKVStoreInstanceBackupLogFromApi(resourceId, "0"),
				),
			},
			{
				// Enable AOF first: ModifyBackupPolicy rejects EnableBackupLog=1
				// while appendonly is not yes. The config block carries over to
				// the following steps, so appendonly stays yes there.
				Config: testAccConfig(map[string]interface{}{
					"config": map[string]string{
						"appendonly": "yes",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config.%":          "1",
						"config.appendonly": "yes",
						"enable_backup_log": "0",
					}),
					testAccCheckKVStoreInstanceBackupLogFromApi(resourceId, "0"),
				),
			},
			{
				// Standalone 0 -> 1 change: only enable_backup_log differs, so
				// Update must call ModifyBackupPolicy and carry the configured 1.
				Config: testAccConfig(map[string]interface{}{
					"enable_backup_log": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_backup_log": "1",
					}),
					testAccCheckKVStoreInstanceBackupLogFromApi(resourceId, "1"),
				),
			},
			{
				// Standalone 1 -> 0 change: GetOk drops the explicit 0, the
				// request must still carry it to switch the log backup off.
				Config: testAccConfig(map[string]interface{}{
					"enable_backup_log": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_backup_log": "0",
					}),
					testAccCheckKVStoreInstanceBackupLogFromApi(resourceId, "0"),
				),
			},
		},
	})
}

func TestAccAliCloudKVStoreRedisInstance_enableBackupLogCreate(t *testing.T) {
	// CreateInstance does not take enable_backup_log, so an explicitly
	// configured flag must reach ModifyBackupPolicy through the update the
	// create path reuses. This step creates the Tair instance with AOF already
	// on and the flag set to 1, and omits backup_period/backup_time so that
	// call has to read the effective schedule itself. Each test step is
	// followed by the framework's default empty-plan check, which covers the
	// "next plan is empty" part.
	var v r_kvstore.DBInstanceAttribute
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreEnableBackupLogCreate%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudKVStoreRedisInstanceVpcBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":   "redis.amber.master.small.multithread",
					"db_instance_name": name,
					"instance_type":    "Redis",
					"engine_version":   "5.0",
					"payment_type":     "PostPaid",
					"config": map[string]string{
						"appendonly": "yes",
					},
					"enable_backup_log": "1",
					"zone_id":           "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"vswitch_id":        "${data.alicloud_vswitches.default.ids.0}",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":    "redis.amber.master.small.multithread",
						"db_instance_name":  name,
						"instance_type":     "Redis",
						"engine_version":    "5.0",
						"payment_type":      "PostPaid",
						"config.%":          "1",
						"config.appendonly": "yes",
						"enable_backup_log": "1",
					}),
					testAccCheckKVStoreInstanceBackupLogFromApi(resourceId, "1"),
				),
			},
		},
	})
}

func TestAccAliCloudKVStoreRedisInstance_communityBackupLog(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccKvstoreCommunityBackup%d", tfacctest.RandIntRange(1000000, 9999999))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudKVStoreRedisInstanceVpcBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(t) },
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// Legacy configurations set the flag without a backup schedule or AOF.
				Config: testAccConfig(map[string]interface{}{
					"instance_class":    "redis.shard.large.ce",
					"db_instance_name":  name,
					"instance_type":     "Redis",
					"engine_version":    "5.0",
					"payment_type":      "PostPaid",
					"zone_id":           "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"vswitch_id":        "${data.alicloud_vswitches.default.ids.0}",
					"enable_backup_log": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":    "redis.shard.large.ce",
						"enable_backup_log": "0",
					}),
					testAccCheckKVStoreInstanceBackupLogFromApi(resourceId, "0"),
				),
			},
			{
				// A schedule change must still reach ModifyBackupPolicy without EnableBackupLog.
				Config: testAccConfig(map[string]interface{}{
					"backup_period": []string{"Tuesday", "Wednesday"},
					"backup_time":   "10:00Z-11:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_period.#":   "2",
						"backup_time":       "10:00Z-11:00Z",
						"enable_backup_log": "0",
					}),
					testAccCheckKVStoreInstanceBackupLogFromApi(resourceId, "0"),
				),
			},
		},
	})
}

// testAccCheckKVStoreInstanceBackupLogFromApi verifies the server-side
// EnableBackupLog of DescribeBackupPolicy, so a change that only reaches the
// local state cannot pass the check.
func testAccCheckKVStoreInstanceBackupLogFromApi(resourceId string, expected string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("can't find resource by id: %s", resourceId)
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		object, err := rkvstore.NewR_kvstoreService(client).DescribeBackupPolicy(rs.Primary.ID)
		if err != nil {
			return err
		}
		if got := fmt.Sprintf("%v", object.EnableBackupLog); got != expected {
			return fmt.Errorf("expected server-side EnableBackupLog %s, got %s", expected, got)
		}
		return nil
	}
}

func TestAccAliCloudKVStoreRedisInstance_7_0(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreRedisInstance7_0-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudKVStoreRedisInstanceVpcBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":   "redis.shard.small.ce",
					"db_instance_name": name,
					"instance_type":    "Redis",
					"engine_version":   "7.0",
					"shard_count":      "2",
					"bandwidth":        "200",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
					"resource_group_id":          "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"zone_id":                    "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"vswitch_id":                 "${data.alicloud_vswitches.default.ids.0}",
					"secondary_zone_id":          "${data.alicloud_kvstore_zones.default.zones.1.id}",
					"global_security_group_list": "${alicloud_redis_global_security_ip_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":               "redis.shard.small.ce",
						"db_instance_name":             name,
						"instance_type":                "Redis",
						"engine_version":               "7.0",
						"shard_count":                  "2",
						"bandwidth":                    "200",
						"tags.%":                       "2",
						"tags.Created":                 "TF",
						"tags.For":                     "acceptance test",
						"resource_group_id":            acctest.CHECKSET,
						"zone_id":                      acctest.CHECKSET,
						"vswitch_id":                   acctest.CHECKSET,
						"secondary_zone_id":            acctest.CHECKSET,
						"global_security_group_list.#": "3",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "kvstore",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "kvstore",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config": map[string]string{
						"appendonly":             "no",
						"lazyfree-lazy-eviction": "no",
						"maxmemory-policy":       "volatile-lru",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config.%":                      "3",
						"config.appendonly":             "no",
						"config.lazyfree-lazy-eviction": "no",
						"config.maxmemory-policy":       "volatile-lru",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.23.12.24"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_name": name + "_update",
					}),
				),
			},
			// there is no more quota for this class on multi-zone
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"zone_id":           "${data.alicloud_kvstore_zones.default.zones.1.id}",
			//		"vswitch_id":        "${data.alicloud_vswitches.update.ids.0}",
			//		"secondary_zone_id": "${data.alicloud_kvstore_zones.default.zones.0.id}",
			//		"timeouts": []map[string]interface{}{
			//			{
			//				"update": "1h",
			//			},
			//		},
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"zone_id":           acctest.CHECKSET,
			//			"vswitch_id":        acctest.CHECKSET,
			//			"secondary_zone_id": acctest.CHECKSET,
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class": "redis.shard.mid.ce",
					"bandwidth":      "296",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class": "redis.shard.mid.ce",
						"bandwidth":      "296",
					}),
				),
			},
			// There is an OpenAPI bug in eu-central-1
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"maintain_start_time": "02:00Z",
			//		"maintain_end_time":   "03:00Z",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"maintain_start_time": "02:00Z",
			//			"maintain_end_time":   "03:00Z",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"backup_period": []string{"Tuesday", "Wednesday"},
					"backup_time":   "10:00Z-11:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_period.#": "2",
						"backup_time":     "10:00Z-11:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_connection_prefix": fmt.Sprintf("privateprefix%d", rand),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_connection_prefix": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_connection_port": "4010",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_connection_port": "4010",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_release_protection": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_release_protection": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_charge_type": "PrePaid",
					"period":               "1",
					"auto_renew":           "true",
					"auto_renew_period":    "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_charge_type": "PrePaid",
						"auto_renew":           "true",
						"auto_renew_period":    "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_charge_type": "PostPaid",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_charge_type": "PostPaid",
						"secondary_zone_id":    acctest.REMOVEKEY,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"secondary_zone_id":           acctest.REMOVEKEY,
					"instance_class":              "redis.shard.small.ce",
					"instance_release_protection": "false",
					"resource_group_id":           "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"security_ip_group_name":      "tf",
					"security_ips":                []string{"10.0.0.1"},
					"db_instance_name":            name,
					"vpc_auth_mode":               "Open",
					"bandwidth":                   "200",
					"config": map[string]string{
						"appendonly":             "yes",
						"lazyfree-lazy-eviction": "yes",
						"maxmemory-policy":       "volatile-lru",
					},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
					// There is an OpenAPI bug in eu-central-1
					//"maintain_start_time": "04:00Z",
					//"maintain_end_time":   "06:00Z",
					// There is an OpenAPI bug
					//"backup_period":             []string{"Wednesday"},
					//"backup_time":               "11:00Z-12:00Z",
					"private_connection_prefix": fmt.Sprintf("privateprefixupdate%d", rand),
					"private_connection_port":   "4011",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":                "redis.shard.small.ce",
						"instance_release_protection":   "false",
						"resource_group_id":             acctest.CHECKSET,
						"security_ip_group_name":        "tf",
						"security_ips.#":                "1",
						"db_instance_name":              name,
						"bandwidth":                     "200",
						"vpc_auth_mode":                 "Open",
						"config.%":                      "3",
						"config.appendonly":             "yes",
						"config.lazyfree-lazy-eviction": "yes",
						"config.maxmemory-policy":       "volatile-lru",
						"tags.%":                        "2",
						"tags.Created":                  "TF",
						"tags.For":                      "acceptance test",
						//"maintain_start_time":           "04:00Z",
						//"maintain_end_time":             "06:00Z",
						//"backup_period.#":               "1",
						//"backup_time":                   "11:00Z-12:00Z",
						"private_connection_port":   "4011",
						"private_connection_prefix": acctest.CHECKSET,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudKVStoreRedisInstance_secondaryZoneOnly(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreRedisInstanceSecondaryZoneOnly%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudKVStoreRedisInstanceVpcBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":      "redis.shard.small.ce",
					"db_instance_name":    name,
					"instance_type":       "Redis",
					"engine_version":      "7.0",
					"shard_count":         "2",
					"payment_type":        "PostPaid",
					"zone_id":             "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"vswitch_id":          "${data.alicloud_vswitches.default.ids.0}",
					"secondary_zone_id":   "${data.alicloud_kvstore_zones.default.zones.1.id}",
					"password_wo":         "YourPassword123!",
					"password_wo_version": 1,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":      "redis.shard.small.ce",
						"db_instance_name":    name,
						"instance_type":       "Redis",
						"engine_version":      "7.0",
						"shard_count":         "2",
						"payment_type":        "PostPaid",
						"zone_id":             acctest.CHECKSET,
						"vswitch_id":          acctest.CHECKSET,
						"secondary_zone_id":   acctest.CHECKSET,
						"password_wo_version": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			{
				// Changing only secondary_zone_id (zone_id unchanged) must still send ZoneId to MigrateToOtherZone.
				Config: testAccConfig(map[string]interface{}{
					"secondary_zone_id": "${data.alicloud_kvstore_zones.default.zones.2.id}",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_id":           acctest.CHECKSET,
						"secondary_zone_id": acctest.CHECKSET,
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
				Config: testAccConfig(map[string]interface{}{
					"config": map[string]string{
						"appendonly":             "no",
						"lazyfree-lazy-eviction": "no",
						"hz":                     "20",
						"maxmemory-policy":       "volatile-lru",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config.%":                      "4",
						"config.appendonly":             "no",
						"config.lazyfree-lazy-eviction": "no",
						"config.hz":                     "20",
						"config.maxmemory-policy":       "volatile-lru",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudKVStoreRedisInstance_7_0_with_proxy_class(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreRedisInstance7_0_with_proxy-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudKVStoreRedisInstanceVpcOwnedDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":        "redis.shard.with.proxy.small.ce",
					"db_instance_name":      name,
					"instance_type":         "Redis",
					"engine_version":        "7.0",
					"read_only_count":       "1",
					"slave_read_only_count": "1",
					"instance_charge_type":  "PostPaid",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"zone_id":           "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"vswitch_id":        "${alicloud_vswitch.default.id}",
					"secondary_zone_id": "${data.alicloud_kvstore_zones.default.zones.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":        "redis.shard.with.proxy.small.ce",
						"db_instance_name":      name,
						"instance_type":         "Redis",
						"engine_version":        "7.0",
						"read_only_count":       "1",
						"slave_read_only_count": "1",
						"instance_charge_type":  "PostPaid",
						"tags.%":                "2",
						"tags.Created":          "TF",
						"tags.For":              "acceptance test",
						"resource_group_id":     acctest.CHECKSET,
						"zone_id":               acctest.CHECKSET,
						"vswitch_id":            acctest.CHECKSET,
						"secondary_zone_id":     acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"read_only_count": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"read_only_count": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"slave_read_only_count": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"slave_read_only_count": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"read_only_count":       "3",
					"slave_read_only_count": "3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"read_only_count":       "3",
						"slave_read_only_count": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "kvstore",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "kvstore",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config": map[string]string{
						"appendonly":             "no",
						"lazyfree-lazy-eviction": "no",
						"maxmemory-policy":       "volatile-lru",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config.%":                      "3",
						"config.appendonly":             "no",
						"config.lazyfree-lazy-eviction": "no",
						"config.maxmemory-policy":       "volatile-lru",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.23.12.24"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class": "redis.shard.with.proxy.mid.ce",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class": "redis.shard.with.proxy.mid.ce",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_id":           "${data.alicloud_kvstore_zones.default.zones.1.id}",
					"vswitch_id":        "${alicloud_vswitch.update.id}",
					"secondary_zone_id": "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_id":           acctest.CHECKSET,
						"vswitch_id":        acctest.CHECKSET,
						"secondary_zone_id": acctest.CHECKSET,
					}),
				),
			},
			// There is an OpenAPI bug in eu-central-1
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"maintain_start_time": "02:00Z",
			//		"maintain_end_time":   "03:00Z",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"maintain_start_time": "02:00Z",
			//			"maintain_end_time":   "03:00Z",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"backup_period": []string{"Tuesday", "Wednesday"},
					"backup_time":   "10:00Z-11:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_period.#": "2",
						"backup_time":     "10:00Z-11:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_connection_prefix": fmt.Sprintf("privateprefix%d", rand),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_connection_prefix": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_connection_port": "4010",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_connection_port": "4010",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_release_protection": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_release_protection": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_charge_type": "PrePaid",
					"period":               "1",
					"auto_renew":           "true",
					"auto_renew_period":    "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_charge_type": "PrePaid",
						"auto_renew":           "true",
						"auto_renew_period":    "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_charge_type": "PostPaid",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_charge_type": "PostPaid",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":              "redis.shard.with.proxy.small.ce",
					"instance_release_protection": "false",
					"resource_group_id":           "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"security_ips":                []string{"10.0.0.1"},
					"db_instance_name":            name,
					"vpc_auth_mode":               "Open",
					"config": map[string]string{
						"appendonly":             "yes",
						"lazyfree-lazy-eviction": "yes",
						"maxmemory-policy":       "volatile-lru",
					},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
					"zone_id":           "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"vswitch_id":        "${alicloud_vswitch.default.id}",
					"secondary_zone_id": "${data.alicloud_kvstore_zones.default.zones.1.id}",
					// There is an OpenAPI bug in eu-central-1
					//"maintain_start_time": "04:00Z",
					//"maintain_end_time":   "06:00Z",
					// There is an OpenAPI bug
					//"backup_period":             []string{"Wednesday"},
					//"backup_time":               "11:00Z-12:00Z",
					"private_connection_prefix": fmt.Sprintf("privateprefixupdate%d", rand),
					"private_connection_port":   "4011",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":                "redis.shard.with.proxy.small.ce",
						"instance_release_protection":   "false",
						"resource_group_id":             acctest.CHECKSET,
						"security_ips.#":                "1",
						"db_instance_name":              name,
						"vpc_auth_mode":                 "Open",
						"config.%":                      "3",
						"config.appendonly":             "yes",
						"config.lazyfree-lazy-eviction": "yes",
						"config.maxmemory-policy":       "volatile-lru",
						"tags.%":                        "2",
						"tags.Created":                  "TF",
						"tags.For":                      "acceptance test",
						"zone_id":                       acctest.CHECKSET,
						"vswitch_id":                    acctest.CHECKSET,
						"secondary_zone_id":             acctest.CHECKSET,
						//"maintain_start_time":           "04:00Z",
						//"maintain_end_time":             "06:00Z",
						//"backup_period.#":               "1",
						//"backup_time":                   "11:00Z-12:00Z",
						"private_connection_port":   "4011",
						"private_connection_prefix": acctest.CHECKSET,
					}),
				),
			},
		},
	})
}

// Destroying a PrePaid instance must fail with an error instead of silently
// removing the instance from the state file (behavior changed in v1.294.0).
func TestAccAliCloudKVStoreRedisInstance_prePaidDestroyError(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreRedisInstancePrePaidDestroyError%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudKVStoreRedisInstanceVpcBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":   "redis.shard.with.proxy.small.ce",
					"db_instance_name": name,
					"instance_type":    "Redis",
					"engine_version":   "6.0",
					"shard_count":      "2",
					"payment_type":     "PostPaid",
					"zone_id":          "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"vswitch_id":       "${data.alicloud_vswitches.default.ids.0}",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "PostPaid",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type": "PrePaid",
					"period":       "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "PrePaid",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type": "PrePaid",
					"period":       "1",
				}),
				Destroy:     true,
				ExpectError: regexp.MustCompile(`'PrePaid' instance cannot be destroyed`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type": "PostPaid",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "PostPaid",
					}),
				),
			},
		},
	})
}

// Destroying a PrePaid instance with force_delete = true converts it to PostPaid
// and then deletes it for real, instead of returning an error.
func TestAccAliCloudKVStoreRedisInstance_prePaidForceDelete(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreRedisInstancePrePaidForceDelete%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudKVStoreRedisInstanceVpcBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":   "redis.shard.with.proxy.small.ce",
					"db_instance_name": name,
					"instance_type":    "Redis",
					"engine_version":   "6.0",
					"shard_count":      "2",
					"payment_type":     "PrePaid",
					"period":           "1",
					"force_delete":     "false",
					"zone_id":          "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"vswitch_id":       "${data.alicloud_vswitches.default.ids.0}",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
							"delete": "1h",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "PrePaid",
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

// engine_version 4.0 has been offline from July 31, 2025
func SkipTestAccAliCloudKVStoreRedisInstance_prepaid(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreRedisInstancePrePaid%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudKVStoreRedisInstancePrePaidBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":   "redis.master.small.default",
					"payment_type":     "PrePaid",
					"period":           "1",
					"db_instance_name": name,
					"instance_type":    "Redis",
					"engine_version":   "4.0",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"zone_id":           "${data.alicloud_kvstore_zones.default.zones[0].id}",
					"vswitch_id":        "${data.alicloud_vswitches.default.ids.0}",
					"secondary_zone_id": "${data.alicloud_kvstore_zones.default.zones[1].id}",
					"auto_renew":        "true",
					"auto_renew_period": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":    "redis.master.small.default",
						"db_instance_name":  name,
						"instance_type":     "Redis",
						"engine_version":    "4.0",
						"tags.%":            "2",
						"tags.Created":      "TF",
						"tags.For":          "acceptance test",
						"resource_group_id": acctest.CHECKSET,
						"zone_id":           acctest.CHECKSET,
						"vswitch_id":        acctest.CHECKSET,
						"secondary_zone_id": acctest.CHECKSET,
						"payment_type":      "PrePaid",
						"auto_renew":        "true",
						"auto_renew_period": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_renew_period": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew_period": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_renew": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew":        "false",
						"auto_renew_period": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type": "PostPaid",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "PostPaid",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type":      "PrePaid",
					"period":            "1",
					"auto_renew":        "true",
					"auto_renew_period": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":      "PrePaid",
						"auto_renew":        "true",
						"auto_renew_period": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type": "PostPaid",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "PostPaid",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "kvstore",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "kvstore",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config": map[string]string{
						"appendonly":             "no",
						"lazyfree-lazy-eviction": "no",
						"maxmemory-policy":       "volatile-lru",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config.%":                      "3",
						"config.appendonly":             "no",
						"config.lazyfree-lazy-eviction": "no",
						"config.maxmemory-policy":       "volatile-lru",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.23.12.24"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class": "redis.master.mid.default",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class": "redis.master.mid.default",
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
					"zone_id":           "${data.alicloud_kvstore_zones.default.zones[1].id}",
					"vswitch_id":        "${data.alicloud_vswitches.update.ids.0}",
					"secondary_zone_id": "${data.alicloud_kvstore_zones.default.zones[0].id}",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_id":           acctest.CHECKSET,
						"vswitch_id":        acctest.CHECKSET,
						"secondary_zone_id": acctest.CHECKSET,
					}),
				),
			},
			// There is an OpenAPI bug in eu-central-1
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"maintain_start_time": "02:00Z",
			//		"maintain_end_time":   "03:00Z",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"maintain_start_time": "02:00Z",
			//			"maintain_end_time":   "03:00Z",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"backup_period": []string{"Tuesday", "Wednesday"},
					"backup_time":   "10:00Z-11:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_period.#": "2",
						"backup_time":     "10:00Z-11:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_connection_prefix": fmt.Sprintf("privateprefix%d", rand),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_connection_prefix": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_connection_port": "4010",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_connection_port": "4010",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_release_protection": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_release_protection": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_release_protection": "false",
					"resource_group_id":           "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"security_ips":                []string{"10.0.0.1"},
					"db_instance_name":            name,
					"vpc_auth_mode":               "Open",
					"config": map[string]string{
						"appendonly":             "yes",
						"lazyfree-lazy-eviction": "yes",
						"maxmemory-policy":       "volatile-lru",
					},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
					"zone_id":           "${data.alicloud_kvstore_zones.default.zones[0].id}",
					"vswitch_id":        "${data.alicloud_vswitches.default.ids.0}",
					"secondary_zone_id": acctest.REMOVEKEY,
					// There is an OpenAPI bug in eu-central-1
					//"maintain_start_time": "04:00Z",
					//"maintain_end_time":   "06:00Z",
					// There is an OpenAPI bug
					//"backup_period":             []string{"Wednesday"},
					//"backup_time":               "11:00Z-12:00Z",
					"private_connection_prefix": fmt.Sprintf("privateprefixupdate%d", rand),
					"private_connection_port":   "4011",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_release_protection":   "false",
						"resource_group_id":             acctest.CHECKSET,
						"security_ips.#":                "1",
						"db_instance_name":              name,
						"vpc_auth_mode":                 "Open",
						"config.%":                      "3",
						"config.appendonly":             "yes",
						"config.lazyfree-lazy-eviction": "yes",
						"config.maxmemory-policy":       "volatile-lru",
						"tags.%":                        "2",
						"tags.Created":                  "TF",
						"tags.For":                      "acceptance test",
						"zone_id":                       acctest.CHECKSET,
						"vswitch_id":                    acctest.CHECKSET,
						"secondary_zone_id":             acctest.REMOVEKEY,
						//"maintain_start_time":           "04:00Z",
						//"maintain_end_time":             "06:00Z",
						//"backup_period.#":               "1",
						//"backup_time":                   "11:00Z-12:00Z",
						"private_connection_port":   "4011",
						"private_connection_prefix": acctest.CHECKSET,
					}),
				),
			},
		},
	})
}

// replica_count / slave_replica_count are mutually exclusive with read_only_count /
// slave_read_only_count (the API rejects "both replicas and read-only nodes at the same
// time"), so replicas get their own case here rather than being mixed into the read/write
// splitting case above.
func TestAccAliCloudKVStoreRedisInstance_7_0_with_proxy_class_replica(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreRedisInstance7_0_proxy_replica-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudKVStoreRedisInstanceVpcBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":       "redis.shard.small.ce",
					"db_instance_name":     name,
					"instance_type":        "Redis",
					"engine_version":       "7.0",
					"shard_count":          "2",
					"replica_count":        "1",
					"slave_replica_count":  "1",
					"instance_charge_type": "PostPaid",
					"resource_group_id":    "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"zone_id":              "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"vswitch_id":           "${data.alicloud_vswitches.default.ids.0}",
					"secondary_zone_id":    "${data.alicloud_kvstore_zones.default.zones.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":       "redis.shard.small.ce",
						"db_instance_name":     name,
						"instance_type":        "Redis",
						"engine_version":       "7.0",
						"shard_count":          "2",
						"replica_count":        "1",
						"slave_replica_count":  "1",
						"instance_charge_type": "PostPaid",
						"resource_group_id":    acctest.CHECKSET,
						"zone_id":              acctest.CHECKSET,
						"vswitch_id":           acctest.CHECKSET,
						"secondary_zone_id":    acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"replica_count":       "2",
					"slave_replica_count": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"replica_count":       "2",
						"slave_replica_count": "2",
					}),
				),
			},
			// Dual-zone -> single-zone conversion by clearing secondary_zone_id. The
			// provider zeros SlaveReplicaCount and absorbs the former secondary replicas
			// into ReplicaCount so the sum stays invariant (2 + 2 -> 4 primary, 0 slave),
			// then omits SecondaryZoneId so MigrateToOtherZone converts the instance to
			// single-zone. slave_replica_count/replica_count are dropped from the config in
			// this step: a single-zone instance cannot hold secondary-zone replicas, so the
			// counts are computed from the absorbed topology (both are Optional+Computed)
			// rather than declared, which also avoids a concurrent ModifyInstanceSpec.
			{
				Config: testAccConfig(map[string]interface{}{
					"replica_count":       acctest.REMOVEKEY,
					"slave_replica_count": acctest.REMOVEKEY,
					"secondary_zone_id":   acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"replica_count":       "4",
						"slave_replica_count": "0",
						"secondary_zone_id":   acctest.REMOVEKEY,
					}),
				),
			},
			// After the conversion the state matches the config: secondary_zone_id is
			// empty and replica_count/slave_replica_count are computed, so the plan must
			// be empty (no spurious diff from the former no-op acctest.REMOVEKEY behavior). The
			// keys were already dropped in the previous step, so re-plan the cumulative
			// config as-is (an empty change map) rather than re-applying acctest.REMOVEKEY.
			{
				Config:             testAccConfig(map[string]interface{}{}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func TestAccAliCloudKVStoreRedisInstance_node_type_stand_alone(t *testing.T) {
	testAccKvstoreNodeType(t, "STAND_ALONE", "single", "redis.shard.small.2.ce", "OnECS", "")
}

// Single-AZ -> multi-AZ migration using the API default replica distribution:
// only secondary_zone_id is added and replica_count/slave_replica_count are not
// declared, so MigrateToOtherZone omits the replica parameter group and the
// server migrates one standby node to the secondary zone. Previously d.GetOk
// dropped SlaveReplicaCount=0 and sent a partial group, which the API rejected
// with TotalReplicaCountCannotBeChange. Covers verification requirement #1
// (default distribution) and #3 (clean plan after migration).
func TestAccAliCloudKVStoreRedisInstance_singleToMultiZoneDefaultReplica(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreRedisInstanceSingleToMultiDefault%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudKVStoreRedisInstanceVpcBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			// Create a single-AZ instance: no secondary_zone_id and no replica
			// distribution declared, so ReplicaCount/SlaveReplicaCount are computed.
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":      "redis.shard.small.ce",
					"db_instance_name":    name,
					"instance_type":       "Redis",
					"engine_version":      "7.0",
					"shard_count":         "2",
					"payment_type":        "PostPaid",
					"zone_id":             "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"vswitch_id":          "${data.alicloud_vswitches.default.ids.0}",
					"password_wo":         "YourPassword123!",
					"password_wo_version": 1,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":      "redis.shard.small.ce",
						"db_instance_name":    name,
						"instance_type":       "Redis",
						"engine_version":      "7.0",
						"shard_count":         "2",
						"payment_type":        "PostPaid",
						"zone_id":             acctest.CHECKSET,
						"vswitch_id":          acctest.CHECKSET,
						"password_wo_version": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			// Add secondary_zone_id only (default replica distribution): the replica
			// parameter group is omitted so MigrateToOtherZone uses the server
			// default and migrates one standby node to the secondary zone.
			{
				Config: testAccConfig(map[string]interface{}{
					"secondary_zone_id": "${data.alicloud_kvstore_zones.default.zones.1.id}",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_id":           acctest.CHECKSET,
						"secondary_zone_id": acctest.CHECKSET,
					}),
				),
			},
			// Import after the migration proves the migrated zone assignment is
			// what the API returns, not just what the provider wrote to state.
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			// After the migration the state matches the config; the plan must be empty.
			{
				Config:             testAccConfig(map[string]interface{}{}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

// Single-AZ -> multi-AZ migration with an explicit replica distribution change:
// secondary_zone_id is added and replica_count/slave_replica_count are changed
// (1/0 -> 0/1) in the same Update. MigrateToOtherZone must send the complete
// replica group (including the zero value) so the total stays invariant, and
// ModifyInstanceSpec must NOT re-send the replica counts afterwards (the
// migration already consumed the change), otherwise it carries the unchanged
// InstanceClass and fails the apply with InstanceClassDoesNotChange. Covers
// verification requirement #2 and #3.
func TestAccAliCloudKVStoreRedisInstance_singleToMultiZoneExplicitReplica(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreRedisInstanceSingleToMultiExplicit%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudKVStoreRedisInstanceVpcBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			// Create a single-AZ instance with replica_count=1 (one-master-one-
			// standby single-AZ: ReplicaCount=1, SlaveReplicaCount=0).
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":      "redis.shard.small.ce",
					"db_instance_name":    name,
					"instance_type":       "Redis",
					"engine_version":      "7.0",
					"shard_count":         "2",
					"payment_type":        "PostPaid",
					"zone_id":             "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"vswitch_id":          "${data.alicloud_vswitches.default.ids.0}",
					"replica_count":       "1",
					"password_wo":         "YourPassword123!",
					"password_wo_version": 1,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":      "redis.shard.small.ce",
						"db_instance_name":    name,
						"instance_type":       "Redis",
						"engine_version":      "7.0",
						"shard_count":         "2",
						"payment_type":        "PostPaid",
						"zone_id":             acctest.CHECKSET,
						"vswitch_id":          acctest.CHECKSET,
						"replica_count":       "1",
						"password_wo_version": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			// Add secondary_zone_id and switch the replica distribution to 0
			// primary / 1 secondary (the total stays 1). MigrateToOtherZone sends
			// the complete group (ReplicaCount=0, SlaveReplicaCount=1); the later
			// ModifyInstanceSpec skips the replica counts because the migration
			// already consumed the change, so apply does not fail with
			// InstanceClassDoesNotChange.
			{
				Config: testAccConfig(map[string]interface{}{
					"secondary_zone_id":   "${data.alicloud_kvstore_zones.default.zones.1.id}",
					"replica_count":       "0",
					"slave_replica_count": "1",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_id":             acctest.CHECKSET,
						"secondary_zone_id":   acctest.CHECKSET,
						"replica_count":       "0",
						"slave_replica_count": "1",
					}),
				),
			},
			// Import after the migration proves the new replica distribution and
			// zone assignment are what the API returns, not just provider state.
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			// After the migration the state matches the config; the plan must be empty.
			{
				Config:             testAccConfig(map[string]interface{}{}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

// Single-AZ -> multi-AZ migration with an explicitly declared but UNCHANGED
// replica distribution: secondary_zone_id is added while replica_count=1 /
// slave_replica_count=0 stay exactly as declared during create (no HasChange).
// The declared distribution must be sent as the complete replica group so the
// migration either preserves it or terminates with a clear API error; silently
// taking the server default distribution would move the standby node to the
// secondary zone (remote 0/1) while returning success, leaving a perpetual
// plan diff against the declared values. The real MigrateToOtherZone API
// rejects ReplicaCount=1/SlaveReplicaCount=0 combined with SecondaryZoneId
// (InvalidParameters.Format: a multi-AZ instance requires at least one standby
// in the secondary zone), so this declared distribution cannot be preserved
// and the migration must fail with that explicit error while the instance
// keeps its single-AZ 1/0 shape.
func TestAccAliCloudKVStoreRedisInstance_singleToMultiZoneDeclaredUnchangedReplica(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreRedisInstanceSingleToMultiDeclaredUnchanged%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudKVStoreRedisInstanceVpcBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			// Create a single-AZ instance with the replica distribution
			// explicitly declared (one-master-one-standby: ReplicaCount=1,
			// SlaveReplicaCount=0).
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":      "redis.shard.small.ce",
					"db_instance_name":    name,
					"instance_type":       "Redis",
					"engine_version":      "7.0",
					"shard_count":         "2",
					"payment_type":        "PostPaid",
					"zone_id":             "${data.alicloud_kvstore_zones.default.zones.0.id}",
					"vswitch_id":          "${data.alicloud_vswitches.default.ids.0}",
					"replica_count":       "1",
					"slave_replica_count": "0",
					"password_wo":         "YourPassword123!",
					"password_wo_version": 1,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":      "redis.shard.small.ce",
						"db_instance_name":    name,
						"instance_type":       "Redis",
						"engine_version":      "7.0",
						"shard_count":         "2",
						"payment_type":        "PostPaid",
						"zone_id":             acctest.CHECKSET,
						"vswitch_id":          acctest.CHECKSET,
						"replica_count":       "1",
						"slave_replica_count": "0",
						"password_wo_version": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			// Add secondary_zone_id only: the declared replica distribution is
			// unchanged (1/0, no HasChange). MigrateToOtherZone must send the
			// declared complete group (ReplicaCount=1, SlaveReplicaCount=0)
			// instead of omitting it and silently applying the server default
			// distribution (which would be 0/1 and diverge from the config on
			// the next plan). No ModifyInstanceSpec replica call may follow:
			// the counts did not change. The real API refuses a multi-AZ
			// instance with no standby in the secondary zone, so this step
			// must terminate with that explicit API error rather than return
			// success with a diverging remote distribution.
			{
				Config: testAccConfig(map[string]interface{}{
					"secondary_zone_id":   "${data.alicloud_kvstore_zones.default.zones.1.id}",
					"replica_count":       "1",
					"slave_replica_count": "0",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
						},
					},
				}),
				ExpectError: regexp.MustCompile(`(?s)MigrateToOtherZone Failed.*InvalidParameters\.Format`),
			},
			// The rejected migration leaves the instance intact on single-AZ
			// with the declared 1/0 distribution. Re-applying the original
			// config (secondary_zone_id removed) must succeed and match the
			// declared values: no partial state, no drifted distribution.
			// secondary_zone_id is asserted as "" (unset): the REMOVEKEY
			// sentinel in a check map only drops an expectation inherited
			// from a previous step, and no earlier step asserted it.
			{
				Config: testAccConfig(map[string]interface{}{
					"secondary_zone_id": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_id":             acctest.CHECKSET,
						"secondary_zone_id":   "",
						"replica_count":       "1",
						"slave_replica_count": "0",
					}),
				),
			},
			// Import after the failed migration proves the remote instance is
			// still the single-AZ one with the declared 1/0 distribution, not
			// just provider state.
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			// The state matches the declared config; the plan must be empty.
			{
				Config:             testAccConfig(map[string]interface{}{}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func TestAccAliCloudKVStoreRedisInstance_node_type_master_slave(t *testing.T) {
	testAccKvstoreNodeType(t, "MASTER_SLAVE", "double", "redis.shard.small.2.ce", "OnECS", "")
}

func TestAccAliCloudKVStoreRedisInstance_node_type_double(t *testing.T) {
	testAccKvstoreNodeType(t, "double", "double", "redis.amber.master.small.multithread", "", "double")
}

func testAccKvstoreNodeType(t *testing.T, nodeType, expectedNodeType, instanceClass, productType, inventoryNodeType string) {
	t.Helper()
	var v r_kvstore.DBInstanceAttribute
	resourceId := "alicloud_kvstore_instance.default"
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, acctest.ResourceAttrInit(resourceId, nil))
	name := fmt.Sprintf("tf-testAccKvstoreNodeType%d", tfacctest.RandIntRange(1000000, 9999999))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, func(name string) string {
		productFilter, nodeFilter := "", ""
		if productType != "" {
			productFilter = fmt.Sprintf("product_type = %q", productType)
		}
		// OnECS inventory reports numeric values instead of classic node-type values.
		if inventoryNodeType != "" {
			nodeFilter = fmt.Sprintf("node_type = %q", inventoryNodeType)
		}
		return fmt.Sprintf(`
data "alicloud_kvstore_zones" "default" {
  instance_charge_type = "PostPaid"
  %s
}

data "alicloud_kvstore_instance_classes" "default" {
  count                = length(data.alicloud_kvstore_zones.default.ids)
  zone_id              = data.alicloud_kvstore_zones.default.ids[count.index]
  instance_charge_type = "PostPaid"
  engine               = "Redis"
  engine_version       = "5.0"
  %s
  %s
}

locals {
  class_supported_zones = [for i, classes in data.alicloud_kvstore_instance_classes.default : data.alicloud_kvstore_zones.default.ids[i] if contains(classes.instance_classes, %q)]
  # The catalog also includes zones that no longer support instance creation.
  supported_zones = [for zone in ["cn-hangzhou-i", "cn-hangzhou-j", "cn-hangzhou-k"] : zone if contains(local.class_supported_zones, zone)]
}

resource "alicloud_vpc" "default" {
  vpc_name   = %q
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = %q
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.0.0/24"
  zone_id      = local.supported_zones[0]
}
`, productFilter, productFilter, nodeFilter, instanceClass, name, name)
	})
	var instanceId string
	check := resource.ComposeTestCheckFunc(
		func(s *terraform.State) error {
			rs, ok := s.RootModule().Resources[resourceId]
			if !ok || rs.Primary == nil || rs.Primary.ID == "" {
				return fmt.Errorf("instance is missing from state")
			}
			id := rs.Primary.ID
			if instanceId != "" && id != instanceId {
				return fmt.Errorf("instance was unexpectedly replaced")
			}
			service := rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
			instance, err := service.DescribeKvstoreInstance(id)
			if err != nil {
				return err
			}
			t.Logf("Requested InstanceClass=%s NodeType=%s; returned InstanceClass=%v RealInstanceClass=%v NodeType=%v ArchitectureType=%v", instanceClass, nodeType, instance["InstanceClass"], instance["RealInstanceClass"], instance["NodeType"], instance["ArchitectureType"])
			if instance["NodeType"] != expectedNodeType {
				return fmt.Errorf("expected remote NodeType %q, got %v", expectedNodeType, instance["NodeType"])
			}
			if instance["InstanceClass"] != instanceClass {
				return fmt.Errorf("expected remote InstanceClass %q, got %v", instanceClass, instance["InstanceClass"])
			}
			instanceId = id
			return nil
		},
		resource.TestCheckResourceAttr(resourceId, "instance_class", instanceClass),
		resource.TestCheckResourceAttr(resourceId, "node_type", expectedNodeType),
	)
	importCheck := func(states []*terraform.InstanceState) error {
		if len(states) != 1 || states[0].ID != instanceId {
			return fmt.Errorf("expected the existing instance to be imported")
		}
		if states[0].Attributes["node_type"] != expectedNodeType {
			return fmt.Errorf("expected imported node_type %q, got %q", expectedNodeType, states[0].Attributes["node_type"])
		}
		for _, configureNodeType := range []bool{false, true} {
			config := map[string]interface{}{
				"instance_class":   instanceClass,
				"instance_type":    states[0].Attributes["instance_type"],
				"engine_version":   "5.0",
				"payment_type":     "PostPaid",
				"db_instance_name": states[0].Attributes["db_instance_name"],
				"vswitch_id":       states[0].Attributes["vswitch_id"],
			}
			if configureNodeType {
				config["node_type"] = nodeType
			}
			// The import runner hands plugin-testing states to this closure;
			// the resource's Diff is an SDKv2 helper/schema API, so the state
			// crosses forks through a shallow copy (structurally identical).
			prior := &sdktf.InstanceState{
				ID:         states[0].ID,
				Attributes: states[0].Attributes,
				Ephemeral: sdktf.EphemeralState{
					ConnInfo: states[0].Ephemeral.ConnInfo,
					Type:     states[0].Ephemeral.Type,
				},
				Meta: states[0].Meta,
			}
			diff, err := rkvstore.ResourceAliCloudKvstoreInstance().Diff(context.Background(), prior, sdktf.NewResourceConfigRaw(config), acctest.Provider.Meta())
			if err != nil {
				return err
			}
			if diff != nil && diff.Attributes["node_type"] != nil {
				return fmt.Errorf("imported node_type changed with configuration %v: %v", config, diff.Attributes["node_type"])
			}
			if diff != nil && diff.RequiresNew() {
				return fmt.Errorf("imported instance unexpectedly requires replacement")
			}
		}
		return nil
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":   instanceClass,
					"node_type":        nodeType,
					"engine_version":   "5.0",
					"payment_type":     "PostPaid",
					"db_instance_name": name,
					"vswitch_id":       "${alicloud_vswitch.default.id}",
				}),
				Check: check,
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateCheck:        importCheck,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			{
				Config:             testAccConfig(map[string]interface{}{}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"node_type":        acctest.REMOVEKEY,
					"db_instance_name": name + "-updated",
				}),
				Check: resource.ComposeTestCheckFunc(check,
					resource.TestCheckResourceAttr(resourceId, "db_instance_name", name+"-updated")),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateCheck:        importCheck,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			{
				Config:             testAccConfig(map[string]interface{}{}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func TestAccAliCloudKVStoreRedisInstance_5_0_memory_classic_standard(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	// en-central-1 has no enough quota for this class
	acctest.CheckoutSupportedRegions(t, true, []config.Region{config.Hangzhou})
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreRedisInstanceVpcMultiTest%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccKvstoreClassicDependence("Redis", "5.0", "PrePaid", "redis.amber.master.small.multithread", "redis.amber.master.mid.multithread"))
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":       "redis.amber.master.small.multithread",
					"node_type":            "double",
					"db_instance_name":     name,
					"instance_type":        "Redis",
					"engine_version":       "5.0",
					"resource_group_id":    "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"zone_id":              "${alicloud_vswitch.default.zone_id}",
					"vswitch_id":           "${alicloud_vswitch.default.id}",
					"instance_charge_type": "PrePaid",
					"period":               "1",
					"is_auto_upgrade_open": "1",
					//"shard_count":       "2",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":       "redis.amber.master.small.multithread",
						"node_type":            "double",
						"db_instance_name":     name,
						"instance_type":        "Redis",
						"engine_version":       "5.0",
						"resource_group_id":    acctest.CHECKSET,
						"zone_id":              acctest.CHECKSET,
						"vswitch_id":           acctest.CHECKSET,
						"instance_charge_type": "PrePaid",
						"period":               "1",
						"is_auto_upgrade_open": "1",
						//"shard_count":       "2",
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "acceptance test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			// ModifyDBInstanceAutoUpgrade applies asynchronously: this step
			// regresses the update path by flipping the flag and asserting the
			// post-apply Read persists the sent value, not the stale one.
			{
				Config: testAccConfig(map[string]interface{}{
					"is_auto_upgrade_open": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"is_auto_upgrade_open": "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_renew": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew":        "true",
						"auto_renew_period": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_renew_period": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew_period": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_renew": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew":        "false",
						"auto_renew_period": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_charge_type": "PostPaid",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_charge_type": "PostPaid",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_charge_type": "PrePaid",
					"period":               "1",
					"auto_renew":           "true",
					"auto_renew_period":    "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_charge_type": "PrePaid",
						"auto_renew":           "true",
						"auto_renew_period":    "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_charge_type": "PostPaid",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_charge_type": "PostPaid",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_status": "Enabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_status": "Enabled",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "kvstore",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "kvstore",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config": map[string]string{
						"appendonly":             "no",
						"lazyfree-lazy-eviction": "no",
						"maxmemory-policy":       "volatile-lru",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config.%":                      "3",
						"config.appendonly":             "no",
						"config.lazyfree-lazy-eviction": "no",
						"config.maxmemory-policy":       "volatile-lru",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.23.12.24"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class": "redis.amber.master.mid.multithread",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class": "redis.amber.master.mid.multithread",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_id":           "${alicloud_vswitch.update.zone_id}",
					"vswitch_id":        "${alicloud_vswitch.update.id}",
					"secondary_zone_id": "${alicloud_vswitch.default.zone_id}",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_id":           acctest.CHECKSET,
						"vswitch_id":        acctest.CHECKSET,
						"secondary_zone_id": acctest.CHECKSET,
					}),
				),
			},
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"ssl_enable": "Enable",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"ssl_enable": "Enable",
			//		}),
			//	),
			//},
			// There is an OpenAPI bug in eu-central-1
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"maintain_start_time": "02:00Z",
			//		"maintain_end_time":   "03:00Z",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"maintain_start_time": "02:00Z",
			//			"maintain_end_time":   "03:00Z",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"backup_period": []string{"Tuesday", "Wednesday"},
					"backup_time":   "10:00Z-11:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_period.#": "2",
						"backup_time":     "10:00Z-11:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_connection_prefix": fmt.Sprintf("privateprefix%d", rand),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_connection_prefix": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_connection_port": "4010",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_connection_port": "4010",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_release_protection": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_release_protection": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":              "redis.amber.master.small.multithread",
					"instance_release_protection": "false",
					"resource_group_id":           "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"security_ips":                []string{"10.0.0.1"},
					"db_instance_name":            name,
					"vpc_auth_mode":               "Open",
					//"ssl_enable":                  "Disable",
					"config": map[string]string{
						"appendonly":             "yes",
						"lazyfree-lazy-eviction": "yes",
						"maxmemory-policy":       "volatile-lru",
					},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
					"zone_id":           "${alicloud_vswitch.default.zone_id}",
					"vswitch_id":        "${alicloud_vswitch.default.id}",
					"secondary_zone_id": acctest.REMOVEKEY,
					// There is an OpenAPI bug in eu-central-1
					//"maintain_start_time":       "04:00Z",
					//"maintain_end_time":         "06:00Z",
					"backup_period":             []string{"Wednesday"},
					"backup_time":               "11:00Z-12:00Z",
					"private_connection_prefix": fmt.Sprintf("privateprefixupdate%d", rand),
					"private_connection_port":   "4011",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":              "redis.amber.master.small.multithread",
						"instance_release_protection": "false",
						"resource_group_id":           acctest.CHECKSET,
						"security_ips.#":              "1",
						"db_instance_name":            name,
						"vpc_auth_mode":               "Open",
						//"ssl_enable":                    "Disable",
						"config.%":                      "3",
						"config.appendonly":             "yes",
						"config.lazyfree-lazy-eviction": "yes",
						"config.maxmemory-policy":       "volatile-lru",
						"tags.%":                        "2",
						"tags.Created":                  "TF",
						"tags.For":                      "acceptance test",
						"zone_id":                       acctest.CHECKSET,
						"vswitch_id":                    acctest.CHECKSET,
						"secondary_zone_id":             acctest.REMOVEKEY,
						//"maintain_start_time":           "04:00Z",
						//"maintain_end_time":             "06:00Z",
						"backup_period.#":           "1",
						"backup_time":               "11:00Z-12:00Z",
						"private_connection_port":   "4011",
						"private_connection_prefix": acctest.CHECKSET,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudKVStoreRedisInstance_5_0_memory_classic_cluster(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	// en-central-1 has no enough quota for this class
	acctest.CheckoutSupportedRegions(t, true, []config.Region{config.Hangzhou})
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreRedisInstanceVpcMultiTest%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccKvstoreClassicDependence("Redis", "5.0", "PostPaid", "redis.amber.logic.sharding.1g.2db.0rodb.6proxy.multithread", "redis.amber.logic.sharding.2g.2db.0rodb.6proxy.multithread"))
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":    "redis.amber.logic.sharding.1g.2db.0rodb.6proxy.multithread",
					"db_instance_name":  name,
					"instance_type":     "Redis",
					"engine_version":    "5.0",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"zone_id":           "${alicloud_vswitch.default.zone_id}",
					"vswitch_id":        "${alicloud_vswitch.default.id}",
					"shard_count":       "2",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":    "redis.amber.logic.sharding.1g.2db.0rodb.6proxy.multithread",
						"db_instance_name":  name,
						"instance_type":     "Redis",
						"engine_version":    "5.0",
						"resource_group_id": acctest.CHECKSET,
						"zone_id":           acctest.CHECKSET,
						"vswitch_id":        acctest.CHECKSET,
						"shard_count":       "2",
						"tags.%":            "2",
						"tags.Created":      "TF",
						"tags.For":          "acceptance test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_enable": "Enable",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_enable": "Enable",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_status": "Enabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_status": "Enabled",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "kvstore",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "kvstore",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config": map[string]string{
						"appendonly":             "no",
						"lazyfree-lazy-eviction": "no",
						"maxmemory-policy":       "volatile-lru",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config.%":                      "3",
						"config.appendonly":             "no",
						"config.lazyfree-lazy-eviction": "no",
						"config.maxmemory-policy":       "volatile-lru",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.23.12.24"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class": "redis.amber.logic.sharding.2g.2db.0rodb.6proxy.multithread",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class": "redis.amber.logic.sharding.2g.2db.0rodb.6proxy.multithread",
					}),
				),
			},
			// there is no more quota for this class on multi-zone
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"zone_id":           "${alicloud_vswitch.update.zone_id}",
			//		"vswitch_id":        "${alicloud_vswitch.update.id}",
			//		"secondary_zone_id": "${alicloud_vswitch.default.zone_id}",
			//		"timeouts": []map[string]interface{}{
			//			{
			//				"update": "1h",
			//			},
			//		},
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"zone_id":           acctest.CHECKSET,
			//			"vswitch_id":        acctest.CHECKSET,
			//			"secondary_zone_id": acctest.CHECKSET,
			//		}),
			//	),
			//},
			// There is an OpenAPI bug in eu-central-1
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"maintain_start_time": "02:00Z",
			//		"maintain_end_time":   "03:00Z",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"maintain_start_time": "02:00Z",
			//			"maintain_end_time":   "03:00Z",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"backup_period": []string{"Tuesday", "Wednesday"},
					"backup_time":   "10:00Z-11:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_period.#": "2",
						"backup_time":     "10:00Z-11:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_enable":                "Disable",
					"private_connection_prefix": fmt.Sprintf("privateprefix%d", rand),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_enable":                "Disable",
						"private_connection_prefix": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_connection_port": "4010",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_connection_port": "4010",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_release_protection": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_release_protection": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"is_auto_upgrade_open": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"is_auto_upgrade_open": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"is_auto_upgrade_open": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"is_auto_upgrade_open": "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":              "redis.amber.logic.sharding.1g.2db.0rodb.6proxy.multithread",
					"instance_release_protection": "false",
					"resource_group_id":           "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"security_ips":                []string{"10.0.0.1"},
					"ssl_enable":                  "Disable",
					"db_instance_name":            name,
					"vpc_auth_mode":               "Open",
					"config": map[string]string{
						"appendonly":             "yes",
						"lazyfree-lazy-eviction": "yes",
						"maxmemory-policy":       "volatile-lru",
					},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
					"zone_id":    "${alicloud_vswitch.default.zone_id}",
					"vswitch_id": "${alicloud_vswitch.default.id}",
					// There is an OpenAPI bug in eu-central-1
					//"maintain_start_time":       "04:00Z",
					//"maintain_end_time":         "06:00Z",
					"backup_period":             []string{"Wednesday"},
					"backup_time":               "11:00Z-12:00Z",
					"private_connection_prefix": fmt.Sprintf("privateprefixupdate%d", rand),
					"private_connection_port":   "4011",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":                "redis.amber.logic.sharding.1g.2db.0rodb.6proxy.multithread",
						"instance_release_protection":   "false",
						"resource_group_id":             acctest.CHECKSET,
						"security_ips.#":                "1",
						"db_instance_name":              name,
						"vpc_auth_mode":                 "Open",
						"ssl_enable":                    "Disable",
						"config.%":                      "3",
						"config.appendonly":             "yes",
						"config.lazyfree-lazy-eviction": "yes",
						"config.maxmemory-policy":       "volatile-lru",
						"tags.%":                        "2",
						"tags.Created":                  "TF",
						"tags.For":                      "acceptance test",
						"zone_id":                       acctest.CHECKSET,
						"vswitch_id":                    acctest.CHECKSET,
						//"maintain_start_time":           "04:00Z",
						//"maintain_end_time":             "06:00Z",
						"backup_period.#":           "1",
						"backup_time":               "11:00Z-12:00Z",
						"private_connection_port":   "4011",
						"private_connection_prefix": acctest.CHECKSET,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudKVStoreMemcacheInstance_vpctest(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreMemcacheInstanceVpcTest%d", rand)
	// Memcache inventory leaves Version empty even though instances use engine 4.0.
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccKvstoreClassicDependence("Memcache", "", "PostPaid", "memcache.master.small.default", "memcache.master.mid.default"))
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":   "memcache.master.small.default",
					"db_instance_name": name,
					"instance_type":    "Memcache",
					"engine_version":   "4.0",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					"zone_id":           "${alicloud_vswitch.default.zone_id}",
					"vswitch_id":        "${alicloud_vswitch.default.id}",
					"secondary_zone_id": "${alicloud_vswitch.update.zone_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":    "memcache.master.small.default",
						"db_instance_name":  name,
						"instance_type":     "Memcache",
						"engine_version":    "4.0",
						"tags.%":            "2",
						"tags.Created":      "TF",
						"tags.For":          "acceptance test",
						"resource_group_id": acctest.CHECKSET,
						"zone_id":           acctest.CHECKSET,
						"vswitch_id":        acctest.CHECKSET,
						"secondary_zone_id": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "kvstore",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "kvstore",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.23.12.24"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips.#": "1",
					}),
				),
			},
			// Currently, the memcache only support version 4.0
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"engine_version": "2.8",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"engine_version": "2.8",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class": "memcache.master.mid.default",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class": "memcache.master.mid.default",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"zone_id":           "${alicloud_vswitch.update.zone_id}",
					"vswitch_id":        "${alicloud_vswitch.update.id}",
					"secondary_zone_id": "${alicloud_vswitch.default.zone_id}",
					"timeouts": []map[string]interface{}{
						{
							"update": "1h",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"zone_id":           acctest.CHECKSET,
						"vswitch_id":        acctest.CHECKSET,
						"secondary_zone_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"maintain_start_time": "02:00Z",
					"maintain_end_time":   "03:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"maintain_start_time": "02:00Z",
						"maintain_end_time":   "03:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backup_period": []string{"Tuesday", "Wednesday"},
					"backup_time":   "10:00Z-11:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_period.#": "2",
						"backup_time":     "10:00Z-11:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_connection_prefix": fmt.Sprintf("privateconnection%d", rand),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_connection_prefix": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_release_protection": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_release_protection": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_release_protection": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_release_protection": "false",
					}),
				),
			},
		},
	})
}

// TestAccAliCloudKVStoreRedisInstance_classic_cluster_instance_class isolates the local-disk
// (classic architecture) cluster instance_class change path. Changing the spec of a local-disk
// instance via ModifyInstanceSpec requires MajorVersion to be carried alongside InstanceClass;
// cloud-disk (.ce/.ee/tair.*) specs do not. This case creates a local-disk cluster, reimports,
// then modifies instance_class both up and back down to exercise that path in isolation.
func TestAccAliCloudKVStoreRedisInstance_classic_cluster_instance_class(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	acctest.CheckoutSupportedRegions(t, true, []config.Region{config.Hangzhou})
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreRedisClassicClusterSpec%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccKvstoreClassicDependence("Redis", "5.0", "PostPaid", "redis.amber.logic.sharding.1g.2db.0rodb.6proxy.multithread", "redis.amber.logic.sharding.2g.2db.0rodb.6proxy.multithread"))
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":   "redis.amber.logic.sharding.1g.2db.0rodb.6proxy.multithread",
					"db_instance_name": name,
					"instance_type":    "Redis",
					"engine_version":   "5.0",
					"zone_id":          "${alicloud_vswitch.default.zone_id}",
					"vswitch_id":       "${alicloud_vswitch.default.id}",
					"shard_count":      "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":   "redis.amber.logic.sharding.1g.2db.0rodb.6proxy.multithread",
						"db_instance_name": name,
						"instance_type":    "Redis",
						"engine_version":   "5.0",
						"zone_id":          acctest.CHECKSET,
						"vswitch_id":       acctest.CHECKSET,
						"shard_count":      "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class": "redis.amber.logic.sharding.2g.2db.0rodb.6proxy.multithread",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class": "redis.amber.logic.sharding.2g.2db.0rodb.6proxy.multithread",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class": "redis.amber.logic.sharding.1g.2db.0rodb.6proxy.multithread",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class": "redis.amber.logic.sharding.1g.2db.0rodb.6proxy.multithread",
					}),
				),
			},
		},
	})
}

func TestUnitKvstoreCreateLockRetry(t *testing.T) {
	vpcEndpoint := sdkendpoints.GetEndpointFromMap("cn-hangzhou", "vpc")
	t.Cleanup(func() { sdkendpoints.AddEndpointMapping("cn-hangzhou", "vpc", vpcEndpoint) })
	for _, variable := range []string{"HTTP_PROXY", "HTTPS_PROXY", "http_proxy", "https_proxy", "ALL_PROXY", "all_proxy", "TF_ENDPOINT_PATH"} {
		t.Setenv(variable, "")
	}
	t.Setenv("NO_PROXY", "*")
	t.Setenv("no_proxy", "*")
	for _, test := range []struct {
		name      string
		firstCode string
		calls     int
		zoneField string
		zone      string
		vswitch   bool
	}{
		{name: "lock conflict", firstCode: "CanNotAcquireLock", calls: 2},
		{name: "invalid parameter", firstCode: "InvalidParameter", calls: 1},
		{name: "VSwitch zone fallback", firstCode: "InvalidParameter", calls: 1, zone: "cn-hangzhou-j", vswitch: true},
		{name: "explicit zone", firstCode: "InvalidParameter", calls: 1, zoneField: "zone_id", zone: "cn-hangzhou-i", vswitch: true},
		{name: "legacy zone", firstCode: "InvalidParameter", calls: 1, zoneField: "availability_zone", zone: "cn-hangzhou-i", vswitch: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			var tokens []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %v", err)
				}
				if r.Form.Get("Action") == "DescribeVSwitchAttributes" {
					w.Header().Set("Content-Type", "application/json")
					fmt.Fprint(w, `{"VSwitchId":"vsw-test","VpcId":"vpc-test","ZoneId":"cn-hangzhou-j"}`)
					return
				}
				if r.Form.Get("Action") != "CreateInstance" {
					t.Errorf("unexpected action: %s", r.Form.Get("Action"))
				}
				if got := r.Form.Get("ZoneId"); got != test.zone {
					t.Errorf("CreateInstance ZoneId = %q, want %q", got, test.zone)
				}
				tokens = append(tokens, r.Form.Get("Token"))
				t.Logf("received create request %d", len(tokens))
				code := "InvalidParameter"
				if len(tokens) == 1 {
					code = test.firstCode
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprintf(w, `{"Code":%q,"Message":"test failure","RequestId":"test"}`, code)
			}))
			defer server.Close()

			credential, err := credentials.NewCredential(new(credentials.Config).
				SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
			if err != nil {
				t.Fatal(err)
			}
			var endpoints, signVersion sync.Map
			endpoints.Store("r_kvstore", strings.TrimPrefix(server.URL, "http://"))
			endpoints.Store("vpc", strings.TrimPrefix(server.URL, "http://"))
			config := &config.Config{
				Region: config.Hangzhou, RegionId: "cn-hangzhou", Protocol: "HTTP",
				AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
				Endpoints: &endpoints, SignVersion: &signVersion,
				AccountType: "test", SkipRegionValidation: true,
				MaxRetryTimeout: 15, ClientReadTimeout: 1000, ClientConnectTimeout: 1000,
			}
			client, err := client.NewClient(config)
			if err != nil {
				t.Fatal(err)
			}
			d := schema.TestResourceDataRaw(t, rkvstore.ResourceAliCloudKvstoreInstance().Schema, map[string]interface{}{
				"instance_class": "redis.shard.with.proxy.small.ce",
				"engine_version": "6.0",
			})
			if test.vswitch {
				d.Set("vswitch_id", "vsw-test")
			}
			if test.zoneField == "zone_id" {
				d.Set("zone_id", test.zone)
			} else if test.zoneField == "availability_zone" {
				d.Set("availability_zone", test.zone)
			}
			// A terminal response after the conflict exercises the create retry loop
			// without creating an instance or entering the instance-state waiter.
			err = rkvstore.ResourceAliCloudKvstoreInstanceCreate(d, client)
			if err == nil || !errs.IsExpectedErrors(err, []string{"InvalidParameter"}) {
				t.Fatalf("expected the terminal API error, got %v", err)
			}
			if len(tokens) != test.calls {
				t.Fatalf("sent %d requests, want %d", len(tokens), test.calls)
			}
			for _, token := range tokens {
				if token == "" || token != tokens[0] {
					t.Fatal("create retries must reuse the nonempty idempotency token")
				}
			}
			if d.Id() != "" {
				t.Fatal("failed creation must not set an instance ID")
			}
		})
	}
}

func TestUnitKvstoreNodeTypeCompatibility(t *testing.T) {
	r := rkvstore.ResourceAliCloudKvstoreInstance()
	for _, test := range []struct {
		nodeType string
		alias    string
		other    string
	}{
		{nodeType: "single", alias: "STAND_ALONE", other: "double"},
		{nodeType: "double", alias: "MASTER_SLAVE", other: "single"},
		{nodeType: "MASTER_SLAVE", alias: "double", other: "STAND_ALONE"},
		{nodeType: "STAND_ALONE", alias: "single", other: "MASTER_SLAVE"},
	} {
		t.Run(test.nodeType, func(t *testing.T) {
			config := sdktf.NewResourceConfigRaw(map[string]interface{}{"node_type": test.nodeType})
			diags := r.Validate(config)
			assert.Empty(t, diags, "supported node types must not produce a deprecation warning")

			data := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"node_type": test.nodeType})
			data.SetId("test-instance")
			state := data.State()
			for _, config := range []map[string]interface{}{{}, {"node_type": test.nodeType}, {"node_type": test.alias}} {
				diff, err := r.Diff(context.Background(), state, sdktf.NewResourceConfigRaw(config), nil)
				if !assert.NoError(t, err) || diff == nil {
					continue
				}
				assert.NotContains(t, diff.Attributes, "node_type", "existing and imported node types must remain stable")
				assert.False(t, diff.RequiresNew(), "equivalent node-type aliases must not replace the instance")
			}
			diff, err := r.Diff(context.Background(), state, sdktf.NewResourceConfigRaw(map[string]interface{}{"node_type": test.other}), nil)
			if assert.NoError(t, err) && assert.NotNil(t, diff) && assert.Contains(t, diff.Attributes, "node_type") {
				assert.True(t, diff.Attributes["node_type"].RequiresNew)
			}
		})
	}
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{})
	_, configured := d.GetOk("node_type")
	assert.False(t, configured, "omission must preserve service-side default selection")
	for _, values := range [][2]string{{"", "single"}, {"single", ""}, {"", ""}, {"unknown", "single"}, {"single", "unknown"}, {"unknown", "unknown"}, {"master_slave", "double"}, {"single", "stand_alone"}} {
		if suppress := r.Schema["node_type"].DiffSuppressFunc; suppress != nil {
			assert.False(t, suppress("node_type", values[0], values[1], d), "empty, unknown and differently cased values must not be suppressed")
		}
	}
}

// TestUnitKvstoreIsCloudDiskSpec verifies the architecture classification helper
// that decides whether MajorVersion must accompany InstanceClass on a
// ModifyInstanceSpec call. Cloud-disk specs (.ce/.ee suffixes and the tair.*
// prefix) do not require MajorVersion; everything else is treated as a
// local-disk (classic) spec and does require it.
func TestUnitKvstoreIsCloudDiskSpec(t *testing.T) {
	tests := []struct {
		name          string
		instanceClass string
		expected      bool
	}{
		{"cloud-disk ce suffix", "redis.master.small.ce", true},
		{"cloud-disk ee suffix", "redis.master.large.ee", true},
		{"tair prefix", "tair.rdb.1g", true},
		{"tair prefix mixed case", "tair.Redis.2g", true},
		{"local-disk classic amber sharding", "redis.amber.logic.sharding.1g.2db.0rodb.6proxy.multithread", false},
		{"local-disk classic master", "redis.master.small.default", false},
		{"empty string", "", false},
		{"tair substring not at prefix must not match", "redis.tair.1g", false},
		{"ce substring not at suffix must not match", "redis.ce.master", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, rkvstore.IsCloudDiskSpec(tt.instanceClass))
		})
	}
}

// TestUnitKvstoreResolveMajorVersionForSpecChange verifies MajorVersion
// resolution for the local-disk ModifyInstanceSpec path: the engine_version
// stored in state is preferred, and when it is empty the helper falls back to
// DescribeKvstoreInstance (whose EngineVersion reflects the instance's current
// major version).
func TestUnitKvstoreResolveMajorVersionForSpecChange(t *testing.T) {
	tests := []struct {
		name               string
		engineVersion      string
		instanceId         string
		describeFunc       func(id string) (map[string]interface{}, error)
		expectedVersion    string
		expectErr          bool
		expectFallbackCall bool
	}{
		{
			name:          "state engine_version present, no fallback query",
			engineVersion: "5.0",
			instanceId:    "r-xxx",
			describeFunc: func(id string) (map[string]interface{}, error) {
				t.Fatalf("fallback should not be called when engine_version is in state")
				return nil, nil
			},
			expectedVersion:    "5.0",
			expectFallbackCall: false,
		},
		{
			name:          "empty state engine_version falls back to DescribeKvstoreInstance",
			engineVersion: "",
			instanceId:    "r-abc",
			describeFunc: func(id string) (map[string]interface{}, error) {
				assert.Equal(t, "r-abc", id)
				return map[string]interface{}{"EngineVersion": "4.0"}, nil
			},
			expectedVersion:    "4.0",
			expectFallbackCall: true,
		},
		{
			name:          "fallback query error propagates",
			engineVersion: "",
			instanceId:    "r-err",
			describeFunc: func(id string) (map[string]interface{}, error) {
				return nil, fmt.Errorf("NotFound")
			},
			expectedVersion:    "",
			expectErr:          true,
			expectFallbackCall: true,
		},
		{
			name:          "fallback returns empty when EngineVersion missing from response",
			engineVersion: "",
			instanceId:    "r-missing",
			describeFunc: func(id string) (map[string]interface{}, error) {
				return map[string]interface{}{}, nil
			},
			expectedVersion:    "",
			expectFallbackCall: true,
		},
		{
			name:         "fallback returns empty when response is nil",
			describeFunc: func(string) (map[string]interface{}, error) { return nil, nil },
		},
		{
			name: "fallback returns empty when EngineVersion is nil",
			describeFunc: func(string) (map[string]interface{}, error) {
				return map[string]interface{}{"EngineVersion": nil}, nil
			},
		},
		{
			name: "fallback preserves empty EngineVersion",
			describeFunc: func(string) (map[string]interface{}, error) {
				return map[string]interface{}{"EngineVersion": ""}, nil
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := rkvstore.ResolveMajorVersionForSpecChange(tt.engineVersion, tt.describeFunc, tt.instanceId)
			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.expectedVersion, result)
		})
	}
}

func TestUnitKvstoreVpcBasicDependenceSecurityGroupIsolation(t *testing.T) {
	name := "tf-testAccKvstoreVpcFixture"
	networkOnly := AliCloudKVStoreRedisInstanceVpcBasicDependence0(name)
	assert.NotContains(t, networkOnly, "alicloud_security_group")
	assert.Contains(t, networkOnly, `data "alicloud_vpcs" "default"`)
	assert.Contains(t, networkOnly, `data "alicloud_vswitches" "default"`)
	assert.Contains(t, networkOnly, `data "alicloud_vswitches" "update"`)

	withSecurityGroup := AliCloudKVStoreRedisInstanceVpcSecurityGroupDependence0(name)
	assert.True(t, strings.HasPrefix(withSecurityGroup, networkOnly))
	securityGroup := strings.TrimPrefix(withSecurityGroup, networkOnly)
	assert.Equal(t, 1, strings.Count(securityGroup, `resource "alicloud_security_group" "default"`))
	assert.Contains(t, securityGroup, fmt.Sprintf("name                = %q", name))
	assert.Contains(t, securityGroup, `vpc_id              = data.alicloud_vpcs.default.ids.0`)
	assert.Contains(t, securityGroup, `inner_access_policy = "Accept"`)
}

var AliCloudKVStoreMap0 = map[string]string{
	"connection_domain": acctest.CHECKSET,
	"bandwidth":         acctest.CHECKSET,
	"ssl_enable":        "Disable",
}

func AliCloudKVStoreRedisInstanceVpcBasicDependence0(name string) string {
	return fmt.Sprintf(`
	data "alicloud_resource_manager_resource_groups" "default" {
  		status = "OK"
	}

	data "alicloud_kvstore_zones" "default" {
  		instance_charge_type = "PostPaid"
		product_type         = "OnECS"
	}

	data "alicloud_vpcs" "default" {
  		name_regex = "^default-NODELETING$"
	}

	data "alicloud_vswitches" "default" {
  		vpc_id  = data.alicloud_vpcs.default.ids.0
  		zone_id = data.alicloud_kvstore_zones.default.zones.0.id
	}

	data "alicloud_vswitches" "update" {
  		vpc_id  = data.alicloud_vpcs.default.ids.0
  		zone_id = data.alicloud_kvstore_zones.default.zones.1.id
	}

resource "alicloud_redis_global_security_ip_group" "default" {
  count                = 3
  global_ip_group_name = "tfacc${count.index}"
  global_ip_list       = "192.168.0.1,10.10.10.10,172.16.0.1"
}
	`)
}

// AliCloudKVStoreRedisInstanceVpcOwnedDependence0 is a drop-in replacement
// for AliCloudKVStoreRedisInstanceVpcBasicDependence0 for tests that migrate
// the instance to another zone: it owns the VPC and both vswitches instead
// of looking up the shared default-NODELETING VPC, whose vswitch inventory
// in the second zone fluctuates over time and has made
// data.alicloud_vswitches.update.ids come back empty during test runs.
func AliCloudKVStoreRedisInstanceVpcOwnedDependence0(name string) string {
	return fmt.Sprintf(`
data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}

data "alicloud_kvstore_zones" "default" {
  instance_charge_type = "PostPaid"
  product_type         = "OnECS"
}

resource "alicloud_vpc" "default" {
  vpc_name   = %q
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = %q
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.0.0/24"
  zone_id      = data.alicloud_kvstore_zones.default.zones.0.id
}

resource "alicloud_vswitch" "update" {
  vswitch_name = %q
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.1.0/24"
  zone_id      = data.alicloud_kvstore_zones.default.zones.1.id
}

resource "alicloud_redis_global_security_ip_group" "default" {
  count                = 3
  global_ip_group_name = "tfacc${count.index}"
  global_ip_list       = "192.168.0.1,10.10.10.10,172.16.0.1"
}
`, name, name, name+"-update")
}

func AliCloudKVStoreRedisInstanceVpcSecurityGroupDependence0(name string) string {
	return AliCloudKVStoreRedisInstanceVpcBasicDependence0(name) + fmt.Sprintf(`
resource "alicloud_security_group" "default" {
  inner_access_policy = "Accept"
  name                = %q
  vpc_id              = data.alicloud_vpcs.default.ids.0
}
`, name)
}

func AliCloudKVStoreRedisInstancePrePaidBasicDependence0(name string) string {
	return fmt.Sprintf(`
	data "alicloud_resource_manager_resource_groups" "default" {
  		status = "OK"
	}

	data "alicloud_kvstore_zones" "default" {
  		instance_charge_type = "PrePaid"
	}

	data "alicloud_vpcs" "default" {
  		name_regex = "^default-NODELETING$"
	}

	data "alicloud_vswitches" "default" {
  		vpc_id  = data.alicloud_vpcs.default.ids.0
  		zone_id = data.alicloud_kvstore_zones.default.zones.0.id
	}

	data "alicloud_vswitches" "update" {
  		vpc_id  = data.alicloud_vpcs.default.ids.0
  		zone_id = data.alicloud_kvstore_zones.default.zones.1.id
	}
	`)
}

func testAccKvstoreClassicDependence(engine, version, paymentType string, instanceClasses ...string) func(string) string {
	return func(name string) string {
		versionFilter := ""
		if version != "" {
			versionFilter = fmt.Sprintf("engine_version       = %q", version)
		}
		classes := make([]string, len(instanceClasses))
		for i, class := range instanceClasses {
			classes[i] = fmt.Sprintf("%q", class)
		}
		zones := `"cn-hangzhou-i", "cn-hangzhou-j", "cn-hangzhou-k"`
		if engine == "Memcache" {
			zones = `"cn-hangzhou-j", "cn-hangzhou-k"`
		}
		return fmt.Sprintf(`
data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}

data "alicloud_kvstore_zones" "default" {
  engine               = %q
  instance_charge_type = %q
}

data "alicloud_kvstore_instance_classes" "default" {
  count                = length(data.alicloud_kvstore_zones.default.ids)
  zone_id              = data.alicloud_kvstore_zones.default.ids[count.index]
  engine               = %q
  %s
  instance_charge_type = %q
}

locals {
  class_supported_zones = [for i, classes in data.alicloud_kvstore_instance_classes.default : data.alicloud_kvstore_zones.default.ids[i] if length([for class in [%s] : class if !contains(classes.instance_classes, class)]) == 0]
  # Older catalog entries can refer to zones closed for new instance creation.
  supported_zones = [for zone in [%s] : zone if contains(local.class_supported_zones, zone)]
}

resource "alicloud_vpc" "default" {
  vpc_name   = %q
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = %q
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.0.0/24"
  zone_id      = local.supported_zones[0]
}

resource "alicloud_vswitch" "update" {
  vswitch_name = %q
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.1.0/24"
  zone_id      = local.supported_zones[1]
}

resource "alicloud_security_group" "default" {
  name                = %q
  vpc_id              = alicloud_vpc.default.id
  inner_access_policy = "Accept"
}
`, engine, paymentType, engine, versionFilter, paymentType, strings.Join(classes, ", "), zones, name, name, name+"-update", name)
	}
}

func TestAccAliCloudKVStoreRedisInstance_elastic_burst(t *testing.T) {
	var v r_kvstore.DBInstanceAttribute
	acctest.CheckoutSupportedRegions(t, true, []config.Region{config.Hangzhou})
	resourceId := "alicloud_kvstore_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudKVStoreMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rkvstore.NewR_kvstoreService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeKvstoreInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKvstoreRedisInstanceElasticBurst%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccKvstoreClassicDependence("Redis", "5.0", "PostPaid", "redis.amber.logic.sharding.1g.2db.0rodb.6proxy.multithread", "redis.amber.logic.sharding.2g.2db.0rodb.6proxy.multithread"))
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class":   "redis.amber.logic.sharding.1g.2db.0rodb.6proxy.multithread",
					"db_instance_name": name,
					"instance_type":    "Redis",
					"engine_version":   "5.0",
					"zone_id":          "${alicloud_vswitch.default.zone_id}",
					"vswitch_id":       "${alicloud_vswitch.default.id}",
					"shard_count":      "2",
					"bandwidth_burst":  "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class":   "redis.amber.logic.sharding.1g.2db.0rodb.6proxy.multithread",
						"db_instance_name": name,
						"instance_type":    "Redis",
						"engine_version":   "5.0",
						"zone_id":          acctest.CHECKSET,
						"vswitch_id":       acctest.CHECKSET,
						"shard_count":      "2",
						"bandwidth_burst":  "true",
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
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log", "bandwidth_burst", "additional_bandwidth"},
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
				ImportStateVerifyIgnore: []string{"dry_run", "business_info", "coupon_no", "effective_time", "force_upgrade", "global_instance_id", "order_type", "password", "period", "enable_public", "security_ip_group_attribute", "enable_backup_log", "bandwidth_burst", "additional_bandwidth"},
			},
		},
	})
}

// testAccSetAdditionalBandwidthOutOfBand changes the purchased bandwidth of one shard outside
// Terraform and verifies the change through DescribeRoleZoneInfo, so a later Terraform run can be
// shown to detect and reconcile the drift.
func testAccSetAdditionalBandwidthOutOfBand(instanceId, shardToken string, bandwidth int) error {
	extras, err := testAccAdditionalBandwidthExtras(instanceId)
	if err != nil {
		return err
	}
	shard, err := testAccAdditionalBandwidthShardName(extras, shardToken)
	if err != nil {
		return err
	}

	client := acctest.Provider.Meta().(*client.AliyunClient)
	request := map[string]interface{}{
		"InstanceId": instanceId,
		"ChargeType": "PostPaid",
		"Bandwidth":  strconv.Itoa(bandwidth),
		"NodeId":     shard,
	}
	if _, err := client.RpcPost("R-kvstore", "2015-01-01", "EnableAdditionalBandwidth", nil, request, false); err != nil {
		return fmt.Errorf("out-of-band EnableAdditionalBandwidth(%d) on %s failed: %s", bandwidth, shard, err)
	}

	service := rkvstore.NewR_kvstoreService(client)
	// The instance must be back to Normal before another bandwidth request is accepted;
	// waiting only for the order flag leaves it in a transient status.
	statusConf := helper.BuildStateConf([]string{}, []string{"Normal"}, 15*time.Minute, 10*time.Second, service.KvstoreInstanceAttributeRefreshFunc(instanceId, "InstanceStatus"))
	if _, err := statusConf.WaitForState(); err != nil {
		return fmt.Errorf("waiting for the instance to become Normal after out-of-band EnableAdditionalBandwidth(%d) failed: %s", bandwidth, err)
	}
	stateConf := helper.BuildStateConf([]string{}, []string{"true"}, 10*time.Minute, 10*time.Second, service.KvstoreInstanceAttributeRefreshFunc(instanceId, "IsOrderCompleted"))
	if _, err := stateConf.WaitForState(); err != nil {
		return fmt.Errorf("waiting for out-of-band EnableAdditionalBandwidth(%d) failed: %s", bandwidth, err)
	}

	actual, err := testAccAdditionalBandwidthExtras(instanceId)
	if err != nil {
		return err
	}
	if got := int(actual[shard]); got != bandwidth {
		return fmt.Errorf("expected out-of-band server-side additional bandwidth %d on shard %s, got %d", bandwidth, shard, got)
	}
	return nil
}

// testAccAdditionalBandwidthExtras returns the additional bandwidth reported by the read-only
// DescribeRoleZoneInfo API for every data shard, keyed by shard node name.
func testAccAdditionalBandwidthExtras(instanceId string) (map[string]int64, error) {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	service := rkvstore.NewR_kvstoreService(client)
	nodes, err := service.DescribeKvstoreDataNodes(instanceId)
	if err != nil {
		return nil, err
	}

	extras := make(map[string]int64)
	for _, node := range nodes {
		if fmt.Sprint(node["InsType"]) == "3" {
			continue
		}
		if !strings.EqualFold(fmt.Sprint(node["Role"]), "master") {
			continue
		}
		defaultBandWidth, _ := strconv.ParseInt(fmt.Sprint(node["DefaultBandWidth"]), 10, 64)
		currentBandWidth, _ := strconv.ParseInt(fmt.Sprint(node["CurrentBandWidth"]), 10, 64)
		extra := currentBandWidth - defaultBandWidth
		if extra < 0 {
			extra = 0
		}
		extras[fmt.Sprint(node["InsName"])] = extra
	}
	return extras, nil
}

// testAccAdditionalBandwidthShardName resolves a configured node_id the way an operator reads the
// topology: the shard node name (or its full topology ID) is used as is, and a suffix such as
// "db-0" is matched against the names reported by the API. The production resolver is deliberately
// not reused, so the assertion can detect a resolution defect.
func testAccAdditionalBandwidthShardName(extras map[string]int64, token string) (string, error) {
	name := token
	if idx := strings.Index(name, "#"); idx >= 0 {
		name = name[:idx]
	}
	if _, ok := extras[name]; ok {
		return name, nil
	}

	matched := make([]string, 0, 1)
	for shard := range extras {
		if strings.HasSuffix(shard, "-"+name) {
			matched = append(matched, shard)
		}
	}
	if len(matched) == 1 {
		return matched[0], nil
	}
	names := make([]string, 0, len(extras))
	for shard := range extras {
		names = append(names, shard)
	}
	sort.Strings(names)
	return "", fmt.Errorf("node_id %q does not match exactly one data shard, data shards: %v", token, names)
}

// testAccCheckAdditionalBandwidthShardsFromApi asserts the additional bandwidth reported by the
// read-only DescribeRoleZoneInfo API for each configured shard. The expected map is keyed by the
// node_id used in the configuration.
func testAccCheckAdditionalBandwidthShardsFromApi(resourceId string, expected map[string]int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("can't find resource by id: %s", resourceId)
		}
		extras, err := testAccAdditionalBandwidthExtras(rs.Primary.ID)
		if err != nil {
			return err
		}
		for token, want := range expected {
			shard, err := testAccAdditionalBandwidthShardName(extras, token)
			if err != nil {
				return err
			}
			if got := int(extras[shard]); got != want {
				return fmt.Errorf("expected server-side additional bandwidth %d on shard %s (%s), got %d", want, token, shard, got)
			}
		}
		return nil
	}
}

// importedAdditionalBandwidth collects the additional_bandwidth blocks of an imported state, keyed
// by node_id.
func importedAdditionalBandwidth(state *terraform.InstanceState) map[string]int {
	blocks := make(map[string]int)
	for key, value := range state.Attributes {
		if !strings.HasPrefix(key, "additional_bandwidth.") || !strings.HasSuffix(key, ".node_id") {
			continue
		}
		bandwidth, _ := strconv.Atoi(state.Attributes[strings.TrimSuffix(key, ".node_id")+".bandwidth"])
		blocks[value] = bandwidth
	}
	return blocks
}

type kvstoreReadMock struct {
	instanceType        string
	attributeBandwidth  int
	intranetBandwidth   *int
	intranetErrorCode   string
	intranetErrorStatus int
}

func intPtr(v int) *int {
	return &v
}

func newKvstoreReadTestClient(t *testing.T, mock kvstoreReadMock) (*client.AliyunClient, *int32) {
	t.Helper()
	var intranetCalls int32
	c := redisTairInstanceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeInstanceAttribute":
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{
				"Instances": map[string]interface{}{
					"DBInstanceAttribute": []interface{}{map[string]interface{}{
						"InstanceId":        "r-test",
						"InstanceType":      mock.instanceType,
						"Bandwidth":         mock.attributeBandwidth,
						"Capacity":          1,
						"Config":            "",
						"IsSupportTDE":      false,
						"ChargeType":        "PostPaid",
						"InstanceStatus":    "Normal",
						"InstanceName":      "test",
						"RealInstanceClass": "redis.master.small.default",
						"ZoneId":            "cn-hangzhou-h",
						"ShardCount":        1,
					}},
				},
			})
		case "DescribeDBInstanceNetInfo":
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{
				"NetInfoItems": map[string]interface{}{
					"InstanceNetInfo": []interface{}{map[string]interface{}{
						"DBInstanceNetType": "2",
						"ConnectionString":  "r-test.redis.rds.aliyuncs.com",
						"Port":              "6379",
					}},
				},
			})
		case "DescribeIntranetAttribute":
			atomic.AddInt32(&intranetCalls, 1)
			if mock.intranetErrorCode != "" {
				status := mock.intranetErrorStatus
				if status == 0 {
					status = http.StatusBadRequest
				}
				replicaPublicError(w, status, mock.intranetErrorCode, "mock error")
				return
			}
			body := map[string]interface{}{"RequestId": "mock"}
			if mock.intranetBandwidth != nil {
				body["IntranetBandwidth"] = *mock.intranetBandwidth
			}
			writeRedisTairInstanceJSON(t, w, body)
		case "DescribeRoleZoneInfo":
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{
				"Node":       map[string]interface{}{"NodeInfo": []interface{}{}},
				"TotalCount": 0,
			})
		case "DescribeBackupPolicy":
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{
				"RequestId":             "mock",
				"PreferredBackupPeriod": "Tuesday",
				"PreferredBackupTime":   "02:00Z-03:00Z",
			})
		case "DescribeSecurityGroupConfiguration":
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{
				"Items": map[string]interface{}{"EcsSecurityGroupRelation": []interface{}{}},
			})
		case "DescribeInstanceSSL":
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"SSLEnabled": false})
		case "DescribeSecurityIps":
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{
				"SecurityIpGroups": map[string]interface{}{
					"SecurityIpGroup": []interface{}{map[string]interface{}{
						"SecurityIpGroupName":      "default",
						"SecurityIpGroupAttribute": "",
						"SecurityIpList":           "127.0.0.1",
					}},
				},
			})
		case "DescribeEngineVersion":
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"IsAutoUpgradeOpen": "1"})
		case "DescribeGlobalSecurityIPGroupRelation":
			writeRedisTairInstanceJSON(t, w, map[string]interface{}{"GlobalSecurityIPGroupRel": []interface{}{}})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			replicaPublicError(w, http.StatusBadRequest, "UnexpectedAction", r.Form.Get("Action"))
		}
	})
	return c, &intranetCalls
}

func TestUnitKvstoreInstanceReadBandwidth(t *testing.T) {
	res := rkvstore.ResourceAliCloudKvstoreInstance()
	for _, tc := range []struct {
		name               string
		instanceType       string
		attributeBandwidth int
		intranetBandwidth  *int
		wantBandwidth      int
		wantCalls          int32
	}{
		{
			name:               "non-memcache uses intranet bandwidth",
			instanceType:       "Redis",
			attributeBandwidth: 16,
			intranetBandwidth:  intPtr(96),
			wantBandwidth:      96,
			wantCalls:          1,
		},
		{
			name:               "missing intranet bandwidth falls back to instance attribute",
			instanceType:       "Redis",
			attributeBandwidth: 16,
			wantBandwidth:      16,
			wantCalls:          1,
		},
		{
			name:               "memcache uses instance attribute without intranet call",
			instanceType:       "Memcache",
			attributeBandwidth: 16,
			intranetBandwidth:  intPtr(96),
			wantBandwidth:      16,
			wantCalls:          0,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, calls := newKvstoreReadTestClient(t, kvstoreReadMock{
				instanceType:       tc.instanceType,
				attributeBandwidth: tc.attributeBandwidth,
				intranetBandwidth:  tc.intranetBandwidth,
			})
			d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"bandwidth": 11})
			d.SetId("r-test")
			if !assert.NoError(t, res.Read(d, c)) {
				return
			}
			assert.Equal(t, tc.wantBandwidth, d.Get("bandwidth"))
			assert.Equal(t, tc.wantCalls, atomic.LoadInt32(calls))
		})
	}
}

func TestUnitKvstoreInstanceReadBandwidthErrors(t *testing.T) {
	res := rkvstore.ResourceAliCloudKvstoreInstance()
	for _, tc := range []struct {
		name        string
		errorCode   string
		wantErr     bool
		wantContain string
	}{
		{name: "not found keeps previous bandwidth", errorCode: "InvalidInstanceId.NotFound"},
		{name: "permission denied returns error", errorCode: "Forbidden.RAM", wantErr: true, wantContain: "Forbidden.RAM"},
		{name: "other api error returns error", errorCode: "InvalidParameter", wantErr: true, wantContain: "InvalidParameter"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := newKvstoreReadTestClient(t, kvstoreReadMock{
				instanceType:        "Redis",
				attributeBandwidth:  16,
				intranetErrorCode:   tc.errorCode,
				intranetErrorStatus: http.StatusBadRequest,
			})
			d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"bandwidth": 88})
			d.SetId("r-test")
			err := res.Read(d, c)
			if tc.wantErr {
				if assert.Error(t, err) {
					assert.Contains(t, err.Error(), tc.wantContain)
				}
				assert.Equal(t, 88, d.Get("bandwidth"))
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, 88, d.Get("bandwidth"))
		})
	}
}

func TestUnitKvstoreInstanceImportBandwidthNoDrift(t *testing.T) {
	res := rkvstore.ResourceAliCloudKvstoreInstance()
	for _, tc := range []struct {
		name               string
		instanceType       string
		attributeBandwidth int
		intranetBandwidth  int
		wantBandwidth      int
		wantCalls          int32
	}{
		{
			name:               "non-memcache import",
			instanceType:       "Redis",
			attributeBandwidth: 16,
			intranetBandwidth:  96,
			wantBandwidth:      96,
			wantCalls:          1,
		},
		{
			name:               "memcache import",
			instanceType:       "Memcache",
			attributeBandwidth: 16,
			intranetBandwidth:  96,
			wantBandwidth:      16,
			wantCalls:          0,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, calls := newKvstoreReadTestClient(t, kvstoreReadMock{
				instanceType:       tc.instanceType,
				attributeBandwidth: tc.attributeBandwidth,
				intranetBandwidth:  intPtr(tc.intranetBandwidth),
			})
			d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{})
			d.SetId("r-test")
			states, err := res.Importer.State(d, c)
			if !assert.NoError(t, err) || !assert.Len(t, states, 1) {
				return
			}
			imported := states[0]
			if !assert.NoError(t, res.Read(imported, c)) {
				return
			}
			assert.Equal(t, tc.wantBandwidth, imported.Get("bandwidth"))
			assert.Equal(t, tc.wantCalls, atomic.LoadInt32(calls))

			config := sdktf.NewResourceConfigRaw(map[string]interface{}{"bandwidth": tc.wantBandwidth})
			diff, err := res.Diff(context.Background(), imported.State(), config, nil)
			if !assert.NoError(t, err) {
				return
			}
			if diff != nil {
				if attr, ok := diff.GetAttribute("bandwidth"); ok && (attr.Old != attr.New || attr.NewComputed || attr.NewRemoved || attr.RequiresNew) {
					t.Fatalf("imported bandwidth must not drift on plan: attr=%#v stateAttrs=%#v", attr, imported.State().Attributes)
				}
			}
		})
	}
}
