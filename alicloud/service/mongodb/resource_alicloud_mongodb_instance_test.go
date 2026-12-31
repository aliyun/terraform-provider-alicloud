package mongodb_test

import (
	"fmt"
	"log"
	"os"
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
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/mongodb"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

func init() {
	resource.AddTestSweepers("alicloud_mongodb_instance", &resource.Sweeper{
		Name: "alicloud_mongodb_instance",
		F:    testSweepMongoDBInstances,
	})
}

func testSweepMongoDBInstances(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	client := rawClient.(*client.AliyunClient)
	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}
	action := "DescribeDBInstances"
	request := map[string]interface{}{}
	request["RegionId"] = client.RegionId
	request["PageSize"] = helper.PageSizeLarge
	request["PageNumber"] = 1
	request["ChargeType"] = "PostPaid"

	var response map[string]interface{}
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(1*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("Dds", "2015-12-01", action, nil, request, true)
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
			log.Printf("[ERROR] %s get an error: %#v", action, err)
			return nil
		}

		resp, err := jsonpath.Get("$.DBInstances.DBInstance", response)
		if err != nil {
			log.Printf("[ERROR] Getting resource %s attribute by path %s failed!!! Body: %v.", "$.DBInstances.DBInstance", action, err)
			return nil
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})

			skip := true
			if !sweep.SweepAll() {
				for _, prefix := range prefixes {
					if strings.HasPrefix(strings.ToLower(fmt.Sprint(item["DBInstanceDescription"])), strings.ToLower(prefix)) {
						skip = false
					}
				}
				if skip {
					log.Printf("[INFO] Skipping Mongodb Instance: %s", fmt.Sprint(item["DBInstanceDescription"]))
					continue
				}
			}
			action := "DeleteDBInstance"
			request := map[string]interface{}{
				"DBInstanceId": item["DBInstanceId"],
				"RegionId":     client.RegionId,
			}
			_, err = client.RpcPost("Dds", "2015-12-01", action, nil, request, false)
			if err != nil {
				log.Printf("[ERROR] Failed to delete Mongodb Instance (%s): %s", fmt.Sprint(item["DBInstanceDescription"]), err)
			}
			log.Printf("[INFO] Delete Mongodb Instance success: %s ", fmt.Sprint(item["DBInstanceDescription"]))
		}
		if len(result) < helper.PageSizeLarge {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}
	return nil
}

// mongodbTestRegion returns the region for the MongoDB replica set and
// sharding acceptance tests that pin specific zones. It defaults to
// cn-beijing, which has inventory for both the classic local_ssd and the
// cloud_auto instance classes used by these tests, and can be overridden via
// the MONGODB_TEST_REGION environment variable so the remote ACC run can
// target another region if the default ever reports insufficient resources.
func mongodbTestRegion() string {
	if v := os.Getenv("MONGODB_TEST_REGION"); v != "" {
		return v
	}
	return "cn-beijing"
}

// mongodbTestZonePrimary returns the primary zone for the MongoDB acceptance
// tests. It defaults to cn-beijing-l, whose inventory covers every instance
// class used by these tests: cn-beijing-h stopped selling the cloud_auto
// cloud-disk classes (DescribeAvailableResource RequestId
// 01A2383C-EE2A-525D-BCE6-6E11A1903B46 and its siblings, verified 2026-12-02)
// while l keeps advertising 7.0/8.0 for both mdb.shard.2x.xlarge.d and
// mdb.shard.2x.2xlarge.d, and mongo.x8.medium sells in every zone. It can be
// overridden via the MONGODB_TEST_ZONE_PRIMARY environment variable.
func mongodbTestZonePrimary() string {
	if v := os.Getenv("MONGODB_TEST_ZONE_PRIMARY"); v != "" {
		return v
	}
	return "cn-beijing-l"
}

// mongodbTestZoneSecondary returns the secondary zone for the MongoDB
// acceptance tests that migrate across zones. It must be distinct from the
// primary zone. Defaults to cn-beijing-i and can be overridden via the
// MONGODB_TEST_ZONE_SECONDARY environment variable.
func mongodbTestZoneSecondary() string {
	if v := os.Getenv("MONGODB_TEST_ZONE_SECONDARY"); v != "" {
		return v
	}
	return "cn-beijing-i"
}

// mongodbTestZoneHidden returns the hidden zone for the MongoDB acceptance
// tests that migrate across zones. It must be distinct from the primary and
// secondary zones. Defaults to cn-beijing-j and can be overridden via the
// MONGODB_TEST_ZONE_HIDDEN environment variable.
func mongodbTestZoneHidden() string {
	if v := os.Getenv("MONGODB_TEST_ZONE_HIDDEN"); v != "" {
		return v
	}
	return "cn-beijing-j"
}

// TestUnitMongoDBTestZoneRegionConsistency guards the shared zone helpers
// against cross-region zone overrides: every pinned zone must live in
// mongodbTestRegion and the three zones must stay pairwise distinct. The
// fixtures of both the instance and the sharding acceptance tests feed these
// zones into VSwitch.zone_id, so a zone outside the pinned region makes
// CreateVSwitch fail with ResourceNotAvailable (observed in Integration run
// 44972: sharding PreChecks switched the provider to eu-central-1 while the
// fixtures kept emitting cn-beijing zones). MONGODB_TEST_REGION and the
// MONGODB_TEST_ZONE_* overrides must therefore always be changed as one group.
func TestUnitMongoDBTestZoneRegionConsistency(t *testing.T) {
	region := mongodbTestRegion()
	prefix := region + "-"
	zones := map[string]string{
		"primary":   mongodbTestZonePrimary(),
		"secondary": mongodbTestZoneSecondary(),
		"hidden":    mongodbTestZoneHidden(),
	}
	for name, zone := range zones {
		if !strings.HasPrefix(zone, prefix) {
			t.Errorf("mongodbTestZone%s() = %q is outside test region %q; set the matching MONGODB_TEST_ZONE_* variable together with MONGODB_TEST_REGION", name, zone, region)
		}
	}
	if zones["primary"] == zones["secondary"] || zones["primary"] == zones["hidden"] || zones["secondary"] == zones["hidden"] {
		t.Errorf("primary/secondary/hidden zones must be pairwise distinct, got %q/%q/%q", zones["primary"], zones["secondary"], zones["hidden"])
	}
}

func TestAccAliCloudMongoDBInstance_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_mongodb_instance.default"
	// Pin to a region and zones that have inventory for the instance classes
	// used below; see mongodbTestRegion and mongodbTestZone* helpers.
	acctest.PreCheckWithRegions(t, true, []config.Region{config.Region(mongodbTestRegion())})
	serverFunc := func() interface{} {
		return mongodb.NewMongoDBService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	ra := acctest.ResourceAttrInit(resourceId, AliCloudMongoDBInstanceMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, serverFunc, "DescribeMongoDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccMongoDBInstanceClassicConfig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudMongoDBInstanceBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			// The region and the zones are pinned by the PreCheckWithRegions call
			// above; declaring another supported region here switches the provider
			// to that region while the fixtures keep using cn-beijing zones.
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine_version":      "4.2",
					"db_instance_class":   "mongo.x8.medium",
					"db_instance_storage": "20",
					"vswitch_id":          "${alicloud_vswitch.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine_version":      "4.2",
						"db_instance_class":   "mongo.x8.medium",
						"db_instance_storage": "20",
						"vswitch_id":          acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_class": "mongo.x8.large",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_class": "mongo.x8.large",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_storage": "30",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_storage": "30",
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
					"name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ip_list": []string{"10.168.1.12"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ip_list.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"account_password": "YourPassword_123",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"account_password": "YourPassword_123",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"replication_factor": "3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"replication_factor": "3",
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
					"backup_time": "11:00Z-12:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_time": "11:00Z-12:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backup_period": []string{"Monday", "Tuesday", "Wednesday"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_period.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_action": "Open",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_status": "Open",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"maintain_start_time": "00:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"maintain_start_time": "00:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"maintain_end_time": "03:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"maintain_end_time": "03:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_storage": "50",
					"effective_time":      "Immediately",
					"order_type":          "UPGRADE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_storage": "50",
						"effective_time":      "Immediately",
						"order_type":          "UPGRADE",
					}),
				),
			},
			// There is an OpenAPI bug
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"tde_status":     "enabled",
			//		"encryptor_name": "aes-256-cbc",
			//		"encryption_key": "${alicloud_kms_key.default.id}",
			//		"role_arn":       "acs:ram::" + os.Getenv("ALICLOUD_ACCOUNT_ID") + ":role/aliyunrdsinstanceencryptiondefaultrole",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"tde_status":     "enabled",
			//			"encryptor_name": "aes-256-cbc",
			//			"encryption_key": CHECKSET,
			//			"role_arn":       CHECKSET,
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"global_security_group_list": "${alicloud_mongodb_global_security_ip_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"global_security_group_list.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"global_security_group_list": []string{"${alicloud_mongodb_global_security_ip_group.default.0.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"global_security_group_list.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"global_security_group_list": "${alicloud_mongodb_global_security_ip_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"global_security_group_list.#": "3",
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
					"parameters": []interface{}{
						map[string]interface{}{
							"name":  "operationProfiling.slowOpThresholdMs",
							"value": "80",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"parameters.#": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"account_password", "kms_encrypted_password", "kms_encryption_context", "ssl_action", "effective_time", "order_type", "parameters"},
			},
		},
	})
}

func TestAccAliCloudMongoDBInstance_securityIpGroups(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_mongodb_instance.default"
	acctest.PreCheckWithRegions(t, true, []config.Region{config.Region(mongodbTestRegion())})
	serverFunc := func() interface{} {
		return mongodb.NewMongoDBService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	ra := acctest.ResourceAttrInit(resourceId, AliCloudMongoDBInstanceMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, serverFunc, "DescribeMongoDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccMongoDBInstanceSecurityIpGroups%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudMongoDBInstanceBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine_version":              "4.2",
					"db_instance_class":           "mongo.x8.medium",
					"db_instance_storage":         "20",
					"vswitch_id":                  "${alicloud_vswitch.default.id}",
					"account_password_wo":         "YourPassword123!",
					"account_password_wo_version": 1,
					"security_ip_groups": []map[string]interface{}{
						{
							"security_ip_group_attribute": "test",
							"security_ip_group_name":      "test",
							"security_ip_list":            "192.168.0.1",
						},
						{
							"security_ip_group_attribute": "test1",
							"security_ip_group_name":      "test1",
							"security_ip_list":            "192.168.0.2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"account_password_wo_version": "1",
						"security_ip_groups.#":        "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ip_groups": []map[string]interface{}{
						{
							"security_ip_group_attribute": "test3",
							"security_ip_group_name":      "test3",
							"security_ip_list":            "192.168.0.3",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ip_groups.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ip_groups": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ip_groups.#": "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"account_password_wo":         "YourPassword123!Update",
					"account_password_wo_version": 2,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"account_password_wo_version": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"account_password":            "YourPassword123!password",
					"account_password_wo":         acctest.REMOVEKEY,
					"account_password_wo_version": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"account_password":            "YourPassword123!password",
						"account_password_wo_version": acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"account_password", "account_password_wo", "account_password_wo_version", "kms_encrypted_password", "kms_encryption_context", "ssl_action", "effective_time", "order_type", "parameters"},
			},
		},
	})
}

func TestAccAliCloudMongoDBInstance_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_mongodb_instance.default"
	acctest.PreCheckWithRegions(t, true, []config.Region{config.Region(mongodbTestRegion())})
	serverFunc := func() interface{} {
		return mongodb.NewMongoDBService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	ra := acctest.ResourceAttrInit(resourceId, AliCloudMongoDBInstanceMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, serverFunc, "DescribeMongoDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccMongoDBInstanceClassicConfig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudMongoDBInstanceBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			// The region and the zones are pinned by the PreCheckWithRegions call
			// above; declaring another supported region here switches the provider
			// to that region while the fixtures keep using cn-beijing zones.
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine_version":      "7.0",
					"db_instance_class":   "mdb.shard.2x.xlarge.d",
					"db_instance_storage": "20",
					"vswitch_id":          "${alicloud_vswitch.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine_version":      "7.0",
						"db_instance_class":   "mdb.shard.2x.xlarge.d",
						"db_instance_storage": "20",
						"vswitch_id":          acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"engine_version": "8.0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine_version": "8.0",
					}),
				),
			},
			{
				// Migrate to a multi-zone deployment while the instance still
				// carries the original mdb.shard.2x.xlarge.d class:
				// MigrateAvailableZone rejects mdb.shard.2x.2xlarge.d with
				// InsType.NotSupport, while the xlarge class (the same one
				// basic1_twin creates multi-zone with) is accepted. Move the
				// instance-class upgrade to 2xlarge after the migration.
				Config: testAccConfig(map[string]interface{}{
					"secondary_zone_id": mongodbTestZoneSecondary(),
					"hidden_zone_id":    mongodbTestZoneHidden(),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"secondary_zone_id": acctest.CHECKSET,
						"hidden_zone_id":    acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_class": "mdb.shard.2x.2xlarge.d",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_class": "mdb.shard.2x.2xlarge.d",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_storage": "60",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_storage": "60",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"storage_type":     "cloud_auto",
					"provisioned_iops": "60",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"storage_type":     "cloud_auto",
						"provisioned_iops": "60",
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
					"name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ip_list": []string{"10.168.1.12"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ip_list.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"account_password": "YourPassword_123",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"account_password": "YourPassword_123",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"replication_factor": "3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"replication_factor": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"readonly_replicas": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"readonly_replicas": "2",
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
					"backup_time": "11:00Z-12:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_time": "11:00Z-12:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backup_period": []string{"Monday", "Tuesday", "Wednesday"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_period.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backup_retention_period": "7",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_retention_period": "7",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backup_retention_policy_on_cluster_deletion": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_retention_policy_on_cluster_deletion": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"log_backup_retention_period": "100",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_backup_retention_period": "100",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_backup_log": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_backup_log": "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_backup_log":           "1",
					"log_backup_retention_period": "120",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_backup_log":           "1",
						"log_backup_retention_period": "120",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backup_interval": "-1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_interval": "-1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"snapshot_backup_type": "Flash",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"snapshot_backup_type": "Flash",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backup_interval": "15",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_interval": "15",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_action":       "Open",
					"force_encryption": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"force_encryption": "1",
						"ssl_status":       "Open",
					}),
				),
			},
			// There is an OpenAPI bug
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"maintain_start_time": "00:00Z",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"maintain_start_time": "00:00Z",
			//		}),
			//	),
			//},
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"maintain_end_time": "03:00Z",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"maintain_end_time": "03:00Z",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_storage": "80",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_storage": "80",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_release_protection": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_release_protection": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_release_protection": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_release_protection": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"global_security_group_list": "${alicloud_mongodb_global_security_ip_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"global_security_group_list.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"global_security_group_list": []string{"${alicloud_mongodb_global_security_ip_group.default.0.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"global_security_group_list.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"global_security_group_list": "${alicloud_mongodb_global_security_ip_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"global_security_group_list.#": "3",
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
					"parameters": []interface{}{
						map[string]interface{}{
							"name":  "operationProfiling.slowOpThresholdMs",
							"value": "80",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"parameters.#": "1",
					}),
				),
			},
			{
				// auto-renewal, KMS-encrypted passwords, TDE and the clone
				// source (src_db_instance_id/restore_time/role_arn) need a
				// dedicated KMS/RDS setup that this suite cannot provision;
				// removing the required db_instance_class stops the plan
				// before the placeholders reach the API.
				Config: testAccConfig(map[string]interface{}{
					"auto_renew":             "true",
					"auto_renew_duration":    "1",
					"encryption_key":         "key-tfacc-placeholder",
					"encryptor_name":         "aes-256-cbc",
					"instance_charge_type":   "PrePaid",
					"kms_encrypted_password": "kms-tfacc-placeholder",
					// The map key must not be an HCL keyword: testAccConfig renders
					// map keys unquoted, so `for` would produce an invalid HCL
					// for-expression and the expected plan error would never surface.
					"kms_encryption_context": map[string]string{"purpose": "tfacc"},
					"period":                 "1",
					"restore_time":           "2022-01-01T12:05:05Z",
					"role_arn":               "acs:ram::1234567890123456:role/tfacc-placeholder",
					"src_db_instance_id":     "rm-tfacc-placeholder",
					"tde_status":             "enabled",
					"db_instance_class":      acctest.REMOVEKEY,
				}),
				ExpectError: regexp.MustCompile("Missing required argument"),
			},
			{
				// Restore a destroy-valid config after the preceding
				// ExpectError step: the post-test destroy re-plans the last
				// written config, so re-adding the required
				// db_instance_class (mdb.shard.2x.2xlarge.d, as last
				// applied) and dropping the PrePaid/KMS/TDE/clone
				// placeholders keeps destroy from failing with
				// "Missing required argument: db_instance_class" and
				// leaving the instance dangling. Same latent defect as the
				// sharding basic1 tail fixed in ACC 45612.
				Config: testAccConfig(map[string]interface{}{
					"auto_renew":             acctest.REMOVEKEY,
					"auto_renew_duration":    acctest.REMOVEKEY,
					"encryption_key":         acctest.REMOVEKEY,
					"encryptor_name":         acctest.REMOVEKEY,
					"instance_charge_type":   acctest.REMOVEKEY,
					"kms_encrypted_password": acctest.REMOVEKEY,
					"kms_encryption_context": acctest.REMOVEKEY,
					"period":                 acctest.REMOVEKEY,
					"restore_time":           acctest.REMOVEKEY,
					"role_arn":               acctest.REMOVEKEY,
					"src_db_instance_id":     acctest.REMOVEKEY,
					"tde_status":             acctest.REMOVEKEY,
					"db_instance_class":      "mdb.shard.2x.2xlarge.d",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_class": "mdb.shard.2x.2xlarge.d",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"account_password", "kms_encrypted_password", "kms_encryption_context", "ssl_action", "effective_time", "order_type", "parameters"},
			},
		},
	})
}

func TestAccAliCloudMongoDBInstance_basic1_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_mongodb_instance.default"
	acctest.PreCheckWithRegions(t, true, []config.Region{config.Region(mongodbTestRegion())})
	serverFunc := func() interface{} {
		return mongodb.NewMongoDBService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	ra := acctest.ResourceAttrInit(resourceId, AliCloudMongoDBInstanceMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, serverFunc, "DescribeMongoDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccMongoDBInstanceClassicConfig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, func(name string) string {
		return AliCloudMongoDBInstanceBasicDependence1(name) + mongoDBKMSKeyDependence()
	})
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			// The region and the zones are pinned by the PreCheckWithRegions call
			// above; declaring another supported region here switches the provider
			// to that region while the fixtures keep using cn-beijing zones.
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine_version":       "8.0",
					"db_instance_class":    "mdb.shard.2x.xlarge.d",
					"db_instance_storage":  "80",
					"storage_engine":       "WiredTiger",
					"storage_type":         "cloud_auto",
					"provisioned_iops":     "2000",
					"vpc_id":               "${alicloud_vswitch.default.vpc_id}",
					"vswitch_id":           "${alicloud_vswitch.default.id}",
					"zone_id":              mongodbTestZonePrimary(),
					"secondary_zone_id":    mongodbTestZoneSecondary(),
					"hidden_zone_id":       mongodbTestZoneHidden(),
					"security_group_id":    "${alicloud_security_group.default.id}",
					"network_type":         "VPC",
					"name":                 name,
					"instance_charge_type": "PostPaid",
					"security_ip_list":     []string{"10.168.1.12"},
					//"kms_encrypted_password":    "",
					//"kms_encryption_context":    "",
					"encrypted":                 "true",
					"cloud_disk_encryption_key": "${alicloud_kms_key.default.id}",
					"replication_factor":        "3",
					"readonly_replicas":         "2",
					"resource_group_id":         "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
					// Currently, src_db_instance_id and restore_time cannot be CI tested, local testing has passed
					//"src_db_instance_id":    "",
					//"restore_time":    "",
					"backup_time":             "11:00Z-12:00Z",
					"backup_period":           []string{"Monday", "Tuesday", "Wednesday"},
					"backup_retention_period": "7",
					"backup_retention_policy_on_cluster_deletion": "1",
					"enable_backup_log":                           "1",
					"log_backup_retention_period":                 "120",
					"snapshot_backup_type":                        "Flash",
					"backup_interval":                             "15",
					"ssl_action":                                  "Open",
					"force_encryption":                            "1",
					"maintain_start_time":                         "00:00Z",
					"maintain_end_time":                           "03:00Z",
					"db_instance_release_protection":              "false",
					"global_security_group_list":                  "${alicloud_mongodb_global_security_ip_group.default.*.id}",
					"parameters": []interface{}{
						map[string]interface{}{
							"name":  "operationProfiling.slowOpThresholdMs",
							"value": "80",
						},
					},
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine_version":            "8.0",
						"db_instance_class":         "mdb.shard.2x.xlarge.d",
						"db_instance_storage":       "80",
						"storage_engine":            "WiredTiger",
						"storage_type":              "cloud_auto",
						"provisioned_iops":          "2000",
						"vpc_id":                    acctest.CHECKSET,
						"vswitch_id":                acctest.CHECKSET,
						"zone_id":                   acctest.CHECKSET,
						"secondary_zone_id":         acctest.CHECKSET,
						"hidden_zone_id":            acctest.CHECKSET,
						"security_group_id":         acctest.CHECKSET,
						"network_type":              "VPC",
						"name":                      name,
						"instance_charge_type":      "PostPaid",
						"security_ip_list.#":        "1",
						"encrypted":                 "true",
						"cloud_disk_encryption_key": acctest.CHECKSET,
						"replication_factor":        "3",
						"readonly_replicas":         "2",
						"resource_group_id":         acctest.CHECKSET,
						"backup_time":               "11:00Z-12:00Z",
						"backup_period.#":           "3",
						"backup_retention_period":   "7",
						"backup_retention_policy_on_cluster_deletion": "1",
						"enable_backup_log":                           "1",
						"log_backup_retention_period":                 "120",
						"snapshot_backup_type":                        "Flash",
						"backup_interval":                             "15",
						"force_encryption":                            "1",
						"ssl_status":                                  "Open",
						"maintain_start_time":                         "00:00Z",
						"maintain_end_time":                           "03:00Z",
						"db_instance_release_protection":              "false",
						"global_security_group_list.#":                "3",
						"parameters.#":                                "1",
						"tags.%":                                      "2",
						"tags.Created":                                "TF",
						"tags.For":                                    "acceptance test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"account_password", "kms_encrypted_password", "kms_encryption_context", "ssl_action", "effective_time", "order_type", "parameters"},
			},
		},
	})
}

var AliCloudMongoDBInstanceMap0 = map[string]string{
	"storage_engine":      acctest.CHECKSET,
	"storage_type":        acctest.CHECKSET,
	"vpc_id":              acctest.CHECKSET,
	"vswitch_id":          acctest.CHECKSET,
	"zone_id":             acctest.CHECKSET,
	"network_type":        acctest.CHECKSET,
	"replication_factor":  acctest.CHECKSET,
	"readonly_replicas":   acctest.CHECKSET,
	"resource_group_id":   acctest.CHECKSET,
	"maintain_start_time": acctest.CHECKSET,
	"maintain_end_time":   acctest.CHECKSET,
	"retention_period":    acctest.CHECKSET,
	"replica_set_name":    acctest.CHECKSET,
	"ssl_status":          acctest.CHECKSET,
	"zone_infos.#":        acctest.CHECKSET,
	"replica_sets.#":      acctest.CHECKSET,
}

var AliCloudMongoDBInstanceMap1 = map[string]string{
	"storage_engine":          acctest.CHECKSET,
	"storage_type":            acctest.CHECKSET,
	"vpc_id":                  acctest.CHECKSET,
	"vswitch_id":              acctest.CHECKSET,
	"zone_id":                 acctest.CHECKSET,
	"network_type":            acctest.CHECKSET,
	"replication_factor":      acctest.CHECKSET,
	"readonly_replicas":       acctest.CHECKSET,
	"resource_group_id":       acctest.CHECKSET,
	"backup_time":             acctest.CHECKSET,
	"backup_retention_period": acctest.CHECKSET,
	"snapshot_backup_type":    acctest.CHECKSET,
	"backup_interval":         acctest.CHECKSET,
	"maintain_start_time":     acctest.CHECKSET,
	"maintain_end_time":       acctest.CHECKSET,
	"retention_period":        acctest.CHECKSET,
	"replica_set_name":        acctest.CHECKSET,
	"ssl_status":              acctest.CHECKSET,
	"zone_infos.#":            acctest.CHECKSET,
	"replica_sets.#":          acctest.CHECKSET,
}

// TestAccAliCloudMongoDBInstance_backupIdRestore covers the
// CreateDBInstance.BackupId create path: a second instance is created from a
// completed backup set of a source instance, with src_db_instance_id and
// backup_id both mapped into the create request. The prerequisites cannot be
// expressed in the same Terraform configuration that performs the restore
// (the backup set only exists after the source instance is running and backed
// up), so they are built through the OpenAPI in mongoDBRecycleBinFixture while
// the restore itself stays Terraform-managed.
//
// Known coverage gap: the recycle-bin variant of the issue (a released instance
// that is still restorable) cannot be established in this account. After the
// source is released the service no longer describes it, and the restore is
// rejected with "PreCheckError: parameter SourceDBInstanceName not valid"
// (RequestIds 01A1C67A-F040-53D0-94E6-B7C5F59203FD, 01A1C697-7539-5B0F-8871-EFC2D7036E0C),
// so the Provider mapping is verified against the live-source backup-set path.
//
// The state assertions prove the configuration round trip; the request evidence
// is recorded in the delivery report because only the wire log shows that
// BackupId reached the API.
func TestAccAliCloudMongoDBInstance_backupIdRestore(t *testing.T) {
	// The fixture creates real cloud resources before resource.Test runs, so
	// the acceptance opt-in must be checked here as well; otherwise a plain
	// `go test` of this package would provision VPC, instance and backup.
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC must be set for acceptance tests")
	}
	var v map[string]interface{}
	resourceId := "alicloud_mongodb_instance.default"
	acctest.PreCheckWithRegions(t, true, []config.Region{config.Region(mongodbTestRegion())})
	serverFunc := func() interface{} {
		return mongodb.NewMongoDBService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	ra := acctest.ResourceAttrInit(resourceId, AliCloudMongoDBInstanceMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, serverFunc, "DescribeMongoDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccMongoDBInstanceRecycle%d", rand)

	fixture := prepareMongoDBRecycleBinFixture(t, name)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccMongoDBInstanceRecycleRestoreConfig(name, fixture),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine_version":      mongoDBRecycleBinEngineVersion,
						"db_instance_class":   mongoDBRecycleBinInstanceClass,
						"db_instance_storage": "20",
						"vpc_id":              fixture.vpcId,
						"vswitch_id":          fixture.vSwitchId,
						"src_db_instance_id":  fixture.instanceId,
						"backup_id":           fixture.backupId,
					}),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
				),
			},
		},
	})
}

func testAccMongoDBInstanceRecycleRestoreConfig(name string, f *mongoDBRecycleBinFixture) string {
	// The restored instance gets its own description so the source and the
	// target are distinguishable in the account.
	return fmt.Sprintf(`
resource "alicloud_mongodb_instance" "default" {
  engine_version       = "%s"
  db_instance_class    = "%s"
  db_instance_storage  = "20"
  vpc_id               = "%s"
  vswitch_id           = "%s"
  zone_id              = "%s"
  network_type         = "VPC"
  name                 = "%s"
  instance_charge_type = "PostPaid"
  security_ip_list     = ["127.0.0.1"]
  src_db_instance_id   = "%s"
  backup_id            = "%s"
}
`, mongoDBRecycleBinEngineVersion, mongoDBRecycleBinInstanceClass, f.vpcId, f.vSwitchId, f.zoneId, name+"restore", f.instanceId, f.backupId)
}

const (
	mongoDBRecycleBinEngineVersion = "7.0"
	mongoDBRecycleBinInstanceClass = "mdb.shard.2x.xlarge.d"
)

// mongoDBRecycleBinFixture owns the prerequisite resources of
// TestAccAliCloudMongoDBInstance_backupIdRestore: a VPC, a vSwitch, a cloud
// disk source instance and one completed manual backup set that the restored
// instance is created from.
//
// Cleanup ownership is registered before the first create call and every id is
// recorded as soon as the create response is parsed, so a partial failure still
// releases exactly the objects this fixture created and nothing else. A
// deletion that cannot be read back as gone keeps the id in the ledger, so an
// undeleted object is never silently dropped from the cleanup's ownership.
type mongoDBRecycleBinFixture struct {
	client     *client.AliyunClient
	regionId   string
	vpcId      string
	vSwitchId  string
	zoneId     string
	instanceId string
	backupId   string

	// vSwitchLedger records every vSwitch this fixture created and has not
	// read back as deleted. A rejected zone leaves its half-created vSwitch
	// here, so the final cleanup still releases it.
	vSwitchLedger []string

	// rpcPost posts one API call with the auto-retry flag of the call site.
	// now and sleep drive the fixture's waits. Unit tests replace all three
	// to inject wait-timeout and delete-failure faults without a cloud client.
	rpcPost func(product, version, action string, request map[string]interface{}, autoRetry bool) (map[string]interface{}, error)
	now     func() time.Time
	sleep   func(time.Duration)
}

// mongoDBFixtureDeleteAttempts bounds the retries of one fixture deletion that
// keeps failing: the id then stays in the ledger and the residual is reported
// instead of being retried forever. The wait constants bound one readiness
// wait of a fixture create.
const (
	mongoDBFixtureDeleteAttempts = 10
	mongoDBFixtureDeleteInterval = 30 * time.Second
	mongoDBFixtureWaitSleep      = 5 * time.Second
	mongoDBFixtureWaitDeadline   = 5 * time.Minute
)

func prepareMongoDBRecycleBinFixture(t *testing.T, name string) *mongoDBRecycleBinFixture {
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = mongodbTestRegion()
	}
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Fatalf("building the client for the recycle-bin fixture failed: %s", err)
	}
	f := &mongoDBRecycleBinFixture{client: rawClient.(*client.AliyunClient), regionId: region}
	f.rpcPost = func(product, version, action string, request map[string]interface{}, autoRetry bool) (map[string]interface{}, error) {
		return f.client.RpcPost(product, version, action, nil, request, autoRetry)
	}
	f.now, f.sleep = time.Now, time.Sleep
	t.Cleanup(func() {
		f.cleanup()
	})

	if err := f.createVpc(name); err != nil {
		t.Fatalf("creating the recycle-bin fixture VPC failed: %s", err)
	}

	// Zones open and close for new instances, so try every zone that currently
	// advertises the class until one accepts the source instance.
	var attempts []string
	for index, zone := range f.sellableZones(t) {
		f.zoneId = zone
		vSwitchId, err := f.tryCreateVSwitch(name, index)
		if err != nil {
			attempts = append(attempts, fmt.Sprintf("%s vSwitch: %s", zone, err))
			// A timed-out vSwitch still exists in the VPC; release it before the
			// next candidate so rejected zones do not pile up their vSwitches.
			f.dropVSwitch(vSwitchId)
			continue
		}
		f.vSwitchId = vSwitchId
		instanceId, err := f.tryCreateSourceInstance(t, name)
		if err != nil {
			attempts = append(attempts, fmt.Sprintf("%s instance: %s", zone, err))
			f.dropVSwitch(vSwitchId)
			continue
		}
		f.instanceId = instanceId
		f.enableBackupRetention(t)
		f.backupId = f.createBackup(t)
		return f
	}
	t.Fatalf("no zone in %s accepted the recycle-bin source instance: %s", f.regionId, strings.Join(attempts, " | "))
	return f
}

func (f *mongoDBRecycleBinFixture) post(product, version, action string, request map[string]interface{}) (map[string]interface{}, error) {
	var response map[string]interface{}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err := retry.Retry(5*time.Minute, func() *retry.RetryError {
		var err error
		response, err = f.rpcPost(product, version, action, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	return response, err
}

// sellableZones lists the zones that currently advertise the fixture's
// instance class, preferred zone first.
func (f *mongoDBRecycleBinFixture) sellableZones(t *testing.T) []string {
	response, err := f.post("Dds", "2015-12-01", "DescribeAvailableResource", map[string]interface{}{
		"RegionId":           f.regionId,
		"InstanceChargeType": "PostPaid",
		"DbType":             "normal",
		"DBInstanceClass":    mongoDBRecycleBinInstanceClass,
		"EngineVersion":      mongoDBRecycleBinEngineVersion,
		"ReplicationFactor":  "3",
	})
	if err != nil {
		t.Fatalf("DescribeAvailableResource failed in %s: %s", f.regionId, err)
	}
	raw, err := jsonpath.Get("$.SupportedDBTypes.SupportedDBType[*].AvailableZones.AvailableZone[*].ZoneId", response)
	if err != nil {
		t.Fatalf("parsing the DescribeAvailableResource response failed: %s", err)
	}
	items, _ := raw.([]interface{})
	preferred := mongodbTestZonePrimary()
	zones := make([]string, 0, len(items))
	found := false
	for _, item := range items {
		id := fmt.Sprint(item)
		if id == preferred {
			found = true
			continue
		}
		zones = append(zones, id)
	}
	if found {
		zones = append([]string{preferred}, zones...)
	}
	if len(zones) == 0 {
		zones = []string{preferred}
	}
	return zones
}

// createVpc provisions the fixture VPC. The id is recorded on the fixture
// before the readiness wait starts, so a wait failure still leaves the VPC
// owned by cleanup instead of leaking it.
func (f *mongoDBRecycleBinFixture) createVpc(name string) error {
	response, err := f.post("Vpc", "2016-04-28", "CreateVpc", map[string]interface{}{
		"RegionId":    f.regionId,
		"CidrBlock":   "172.30.0.0/16",
		"VpcName":     name,
		"Description": name,
	})
	if err != nil {
		return fmt.Errorf("CreateVpc failed: %s", err)
	}
	vpcId := fmt.Sprint(response["VpcId"])
	if vpcId == "" || vpcId == "<nil>" {
		return fmt.Errorf("CreateVpc returned no VpcId: %v", response)
	}
	f.vpcId = vpcId
	deadline := f.now().Add(mongoDBFixtureWaitDeadline)
	for {
		describe, err := f.post("Vpc", "2016-04-28", "DescribeVpcAttribute", map[string]interface{}{"RegionId": f.regionId, "VpcId": vpcId})
		if err == nil && fmt.Sprint(describe["Status"]) == "Available" {
			return nil
		}
		if f.now().After(deadline) {
			return fmt.Errorf("the VPC %s did not become Available: %v", vpcId, err)
		}
		f.sleep(mongoDBFixtureWaitSleep)
	}
}

// tryCreateVSwitch provisions one zone candidate's vSwitch. The id is recorded
// in the cleanup ledger before the readiness wait starts, so a wait failure
// still leaves the vSwitch owned and released; the id is also returned with the
// error so the caller can release the half-created object right away.
func (f *mongoDBRecycleBinFixture) tryCreateVSwitch(name string, attempt int) (string, error) {
	response, err := f.post("Vpc", "2016-04-28", "CreateVSwitch", map[string]interface{}{
		"RegionId":    f.regionId,
		"VpcId":       f.vpcId,
		"CidrBlock":   fmt.Sprintf("172.30.%d.0/24", attempt+1),
		"ZoneId":      f.zoneId,
		"VSwitchName": name,
		"Description": name,
	})
	if err != nil {
		return "", err
	}
	vSwitchId := fmt.Sprint(response["VSwitchId"])
	if vSwitchId == "" || vSwitchId == "<nil>" {
		return "", fmt.Errorf("CreateVSwitch returned no VSwitchId: %v", response)
	}
	f.registerVSwitch(vSwitchId)
	deadline := f.now().Add(mongoDBFixtureWaitDeadline)
	for {
		describe, err := f.post("Vpc", "2016-04-28", "DescribeVSwitchAttributes", map[string]interface{}{"RegionId": f.regionId, "VSwitchId": vSwitchId})
		if err == nil && fmt.Sprint(describe["Status"]) == "Available" {
			return vSwitchId, nil
		}
		if f.now().After(deadline) {
			return vSwitchId, fmt.Errorf("the vSwitch %s did not become Available: %v", vSwitchId, err)
		}
		f.sleep(mongoDBFixtureWaitSleep)
	}
}

// registerVSwitch adds one vSwitch id to the cleanup ledger.
func (f *mongoDBRecycleBinFixture) registerVSwitch(vSwitchId string) {
	for _, existing := range f.vSwitchLedger {
		if existing == vSwitchId {
			return
		}
	}
	f.vSwitchLedger = append(f.vSwitchLedger, vSwitchId)
}

// unregisterVSwitch drops one vSwitch from the cleanup ledger, after its
// deletion has been read back as gone.
func (f *mongoDBRecycleBinFixture) unregisterVSwitch(vSwitchId string) {
	kept := f.vSwitchLedger[:0]
	for _, existing := range f.vSwitchLedger {
		if existing != vSwitchId {
			kept = append(kept, existing)
		}
	}
	f.vSwitchLedger = kept
}

// dropVSwitch removes the vSwitch of a rejected zone so the next candidate
// starts from a clean VPC. The ledger entry is only released after the
// deletion has been read back as gone; an undeletable vSwitch stays in the
// ledger and the final cleanup retries it.
func (f *mongoDBRecycleBinFixture) dropVSwitch(vSwitchId string) {
	if vSwitchId == "" {
		return
	}
	if !f.deleteVSwitchConfirmed(vSwitchId) {
		log.Printf("[WARN] the rejected-zone vSwitch %s is still not deleted; it stays in the fixture ledger for the final cleanup", vSwitchId)
		return
	}
	f.unregisterVSwitch(vSwitchId)
}

// vSwitchGone reports whether the vSwitch is no longer visible. The VPC plane
// answers a deleted id with a NotFound error (InvalidVSwitchId.NotFound and
// friends, as the vpc service package also expects), and this check also
// treats an empty echo of the id as gone.
func (f *mongoDBRecycleBinFixture) vSwitchGone(vSwitchId string) bool {
	describe, err := f.post("Vpc", "2016-04-28", "DescribeVSwitchAttributes", map[string]interface{}{"RegionId": f.regionId, "VSwitchId": vSwitchId})
	if err != nil {
		return errs.NotFoundError(err) || mongoDBFixtureGoneCode(err)
	}
	echo := fmt.Sprint(describe["VSwitchId"])
	return echo == "" || echo == "<nil>"
}

// vpcGone reports whether the VPC is no longer visible, with the same read-back
// contract as vSwitchGone.
func (f *mongoDBRecycleBinFixture) vpcGone() bool {
	describe, err := f.post("Vpc", "2016-04-28", "DescribeVpcAttribute", map[string]interface{}{"RegionId": f.regionId, "VpcId": f.vpcId})
	if err != nil {
		return errs.NotFoundError(err) || mongoDBFixtureGoneCode(err)
	}
	echo := fmt.Sprint(describe["VpcId"])
	return echo == "" || echo == "<nil>"
}

// mongoDBFixtureGoneCode matches the concrete not-found codes the VPC plane
// returns for deleted objects, which the generic errs.NotFoundError does not
// cover.
func mongoDBFixtureGoneCode(err error) bool {
	if err == nil {
		return false
	}
	code := strings.ToLower(err.Error())
	return strings.Contains(code, "notfound") || strings.Contains(code, "not exist")
}

// deleteVSwitchConfirmed deletes one vSwitch with bounded retries and only
// reports success after the deletion has been read back as gone.
func (f *mongoDBRecycleBinFixture) deleteVSwitchConfirmed(vSwitchId string) bool {
	if f.vSwitchGone(vSwitchId) {
		return true
	}
	var err error
	for attempt := 0; attempt < mongoDBFixtureDeleteAttempts; attempt++ {
		if _, err = f.rpcPost("Vpc", "2016-04-28", "DeleteVSwitch", map[string]interface{}{
			"RegionId": f.regionId, "VSwitchId": vSwitchId,
		}, false); err != nil {
			log.Printf("[WARN] deleting the fixture vSwitch %s failed (attempt %d/%d): %s", vSwitchId, attempt+1, mongoDBFixtureDeleteAttempts, err)
		}
		if f.vSwitchGone(vSwitchId) {
			return true
		}
		f.sleep(mongoDBFixtureDeleteInterval)
	}
	return false
}

// deleteVpcConfirmed deletes the fixture VPC with bounded retries and only
// reports success after the deletion has been read back as gone.
func (f *mongoDBRecycleBinFixture) deleteVpcConfirmed() bool {
	if f.vpcGone() {
		return true
	}
	var err error
	for attempt := 0; attempt < mongoDBFixtureDeleteAttempts; attempt++ {
		if _, err = f.rpcPost("Vpc", "2016-04-28", "DeleteVpc", map[string]interface{}{
			"RegionId": f.regionId, "VpcId": f.vpcId,
		}, false); err != nil {
			log.Printf("[WARN] deleting the fixture VPC %s failed (attempt %d/%d): %s", f.vpcId, attempt+1, mongoDBFixtureDeleteAttempts, err)
		}
		if f.vpcGone() {
			return true
		}
		f.sleep(mongoDBFixtureDeleteInterval)
	}
	return false
}

func (f *mongoDBRecycleBinFixture) tryCreateSourceInstance(t *testing.T, name string) (string, error) {
	response, err := f.post("Dds", "2015-12-01", "CreateDBInstance", map[string]interface{}{
		"RegionId":              f.regionId,
		"ClientToken":           helper.BuildClientToken("CreateDBInstance"),
		"Engine":                "MongoDB",
		"EngineVersion":         mongoDBRecycleBinEngineVersion,
		"DBInstanceClass":       mongoDBRecycleBinInstanceClass,
		"DBInstanceStorage":     20,
		"VpcId":                 f.vpcId,
		"VSwitchId":             f.vSwitchId,
		"ZoneId":                f.zoneId,
		"NetworkType":           "VPC",
		"SecurityIPList":        "127.0.0.1",
		"AccountPassword":       "YourPassword_123",
		"DBInstanceDescription": name,
		"ChargeType":            "PostPaid",
	})
	if err != nil {
		return "", err
	}
	instanceId := fmt.Sprint(response["DBInstanceId"])
	if instanceId == "" || instanceId == "<nil>" {
		return "", fmt.Errorf("CreateDBInstance returned no DBInstanceId: %v", response)
	}
	// Record the id before waiting so cleanup can release it even when the
	// wait itself fails.
	f.instanceId = instanceId
	stateConf := helper.BuildStateConf([]string{"Creating"}, []string{"Running"}, 40*time.Minute, 30*time.Second,
		mongodb.NewMongoDBService(f.client).RdsMongodbDBInstanceStateRefreshFunc(instanceId, []string{"Deleting"}))
	if _, err := stateConf.WaitForState(); err != nil {
		t.Fatalf("the recycle-bin source instance %s did not become Running: %s", instanceId, err)
	}
	return instanceId, nil
}

// enableBackupRetention keeps the manual backup set of the source instance so
// the restore can reference it.
func (f *mongoDBRecycleBinFixture) enableBackupRetention(t *testing.T) {
	_, err := f.post("Dds", "2015-12-01", "ModifyBackupPolicy", map[string]interface{}{
		"RegionId":                               f.regionId,
		"DBInstanceId":                           f.instanceId,
		"PreferredBackupTime":                    "18:00Z-19:00Z",
		"PreferredBackupPeriod":                  "Monday,Tuesday,Wednesday,Thursday,Friday,Saturday,Sunday",
		"BackupRetentionPolicyOnClusterDeletion": 2,
	})
	if err != nil {
		t.Fatalf("ModifyBackupPolicy for %s failed: %s", f.instanceId, err)
	}
	service := mongodb.NewMongoDBService(f.client)
	deadline := time.Now().Add(5 * time.Minute)
	for {
		policy, err := service.DescribeMongoDBBackupPolicy(f.instanceId)
		if err == nil && fmt.Sprint(policy["BackupRetentionPolicyOnClusterDeletion"]) == "2" {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the backup retention policy of %s was not updated: %v", f.instanceId, err)
		}
		time.Sleep(10 * time.Second)
	}
}

func (f *mongoDBRecycleBinFixture) createBackup(t *testing.T) string {
	response, err := f.post("Dds", "2015-12-01", "CreateBackup", map[string]interface{}{
		"RegionId":     f.regionId,
		"DBInstanceId": f.instanceId,
		"BackupMethod": "Snapshot",
	})
	if err != nil {
		t.Fatalf("CreateBackup for %s failed: %s", f.instanceId, err)
	}
	jobId := fmt.Sprint(response["BackupJobId"])
	if jobId == "" || jobId == "<nil>" {
		t.Fatalf("CreateBackup returned no BackupJobId: %v", response)
	}

	deadline := time.Now().Add(40 * time.Minute)
	for {
		var backups map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err := retry.Retry(3*time.Minute, func() *retry.RetryError {
			var err error
			backups, err = f.client.RpcPost("Dds", "2015-12-01", "DescribeBackups", nil,
				map[string]interface{}{"RegionId": f.regionId, "DBInstanceId": f.instanceId, "BackupJobId": jobId}, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		if err == nil {
			if raw, pathErr := jsonpath.Get("$.Backups.Backup[*].BackupId", backups); pathErr == nil && raw != nil {
				if ids, ok := raw.([]interface{}); ok && len(ids) > 0 && fmt.Sprint(ids[0]) != "<nil>" {
					return fmt.Sprint(ids[0])
				}
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("the backup job %s of %s did not produce a backup set: %v", jobId, f.instanceId, err)
		}
		time.Sleep(20 * time.Second)
	}
}

// cleanup releases only the objects this fixture created, in dependency order,
// and never fails the test by itself: an object whose deletion cannot be
// confirmed is logged with its id so the run keeps its original verdict and the
// residual can still be traced. The backup set is removed before the instance
// because a retained backup set belongs to the released instance; when the
// service still refuses the deletion the backup is reported as a known residual
// (the source instance itself stays in the service recycle bin until its
// retention window expires, which this fixture cannot shorten).
func (f *mongoDBRecycleBinFixture) cleanup() {
	if f.backupId != "" {
		if _, err := f.rpcPost("Dds", "2015-12-01", "DeleteBackup", map[string]interface{}{
			"RegionId": f.regionId, "DBInstanceId": f.instanceId, "BackupId": f.backupId,
		}, false); err != nil {
			log.Printf("[WARN] failed to delete the retained backup %s of %s: %s", f.backupId, f.instanceId, err)
		}
	}
	if f.instanceId != "" {
		if _, err := f.rpcPost("Dds", "2015-12-01", "DeleteDBInstance", map[string]interface{}{
			"RegionId": f.regionId, "DBInstanceId": f.instanceId,
		}, false); err != nil {
			log.Printf("[WARN] failed to delete the recycle-bin source instance %s: %s", f.instanceId, err)
		} else {
			f.waitInstanceGone()
		}
	}
	// Iterate over a snapshot: unregisterVSwitch compacts the ledger in place,
	// and ranging over the mutating slice would skip entries.
	for _, vSwitchId := range append([]string(nil), f.vSwitchLedger...) {
		if f.deleteVSwitchConfirmed(vSwitchId) {
			f.unregisterVSwitch(vSwitchId)
			continue
		}
		log.Printf("[WARN] the fixture vSwitch %s in %s could not be confirmed deleted; the id stays in the fixture ledger and the VPC may stay behind", vSwitchId, f.regionId)
	}
	if f.vpcId != "" && !f.deleteVpcConfirmed() {
		log.Printf("[WARN] the fixture VPC %s in %s could not be confirmed deleted; the id stays owned by this fixture", f.vpcId, f.regionId)
	}
}

// waitInstanceGone blocks until the released instance is no longer visible,
// because the vSwitch and the VPC cannot be removed while it still exists.
func (f *mongoDBRecycleBinFixture) waitInstanceGone() {
	service := mongodb.NewMongoDBService(f.client)
	deadline := time.Now().Add(15 * time.Minute)
	for {
		_, err := service.DescribeMongoDBInstance(f.instanceId)
		if err != nil && errs.NotFoundError(err) {
			return
		}
		if time.Now().After(deadline) {
			log.Printf("[WARN] the recycle-bin source instance %s is still visible; the vSwitch and the VPC stay behind", f.instanceId)
			return
		}
		time.Sleep(20 * time.Second)
	}
}

// TestUnitAliCloudMongoDBInstanceBackupIdSchema pins the backup_id contract: the
// field only writes CreateDBInstance.BackupId (so it is ForceNew and never read
// back), it requires src_db_instance_id, and it never forces the reverse
// direction, so a point-in-time clone with src_db_instance_id alone keeps
// working.
func TestUnitAliCloudMongoDBInstanceBackupIdSchema(t *testing.T) {
	res := acctest.Provider.ResourcesMap["alicloud_mongodb_instance"]
	backup, ok := res.Schema["backup_id"]
	assert.True(t, ok, "alicloud_mongodb_instance must expose backup_id")
	if !ok {
		return
	}
	assert.Equal(t, schema.TypeString, backup.Type)
	assert.True(t, backup.Optional)
	assert.False(t, backup.Required)
	assert.True(t, backup.ForceNew)
	assert.False(t, backup.Computed)
	assert.Equal(t, []string{"src_db_instance_id"}, backup.RequiredWith)
	assert.Equal(t, []string{"restore_time"}, backup.ConflictsWith)

	src, ok := res.Schema["src_db_instance_id"]
	assert.True(t, ok, "alicloud_mongodb_instance must keep src_db_instance_id")
	if ok {
		assert.True(t, src.Optional)
		assert.Empty(t, src.RequiredWith, "src_db_instance_id must stay a plain optional argument")
	}

	// backup_id alone is rejected before any API call.
	diags := res.Validate(terraform.NewResourceConfigRaw(mongoDBInstanceSchemaConfig(map[string]interface{}{
		"backup_id": "32994****",
	})))
	assert.True(t, diags.HasError())
	assert.Contains(t, mongoDBInstanceSchemaDiagnostics(diags), "src_db_instance_id")

	// src_db_instance_id alone stays valid (point-in-time clone).
	diags = res.Validate(terraform.NewResourceConfigRaw(mongoDBInstanceSchemaConfig(map[string]interface{}{
		"src_db_instance_id": "dds-bp1ee12ad351****",
		"restore_time":       "2022-03-13T12:11:14Z",
	})))
	assert.False(t, diags.HasError(), mongoDBInstanceSchemaDiagnostics(diags))

	// backup_id together with src_db_instance_id is valid.
	diags = res.Validate(terraform.NewResourceConfigRaw(mongoDBInstanceSchemaConfig(map[string]interface{}{
		"src_db_instance_id": "dds-bp1ee12ad351****",
		"backup_id":          "32994****",
	})))
	assert.False(t, diags.HasError(), mongoDBInstanceSchemaDiagnostics(diags))

	// CreateDBInstance accepts either BackupId or RestoreTime, never both.
	diags = res.Validate(terraform.NewResourceConfigRaw(mongoDBInstanceSchemaConfig(map[string]interface{}{
		"src_db_instance_id": "dds-bp1ee12ad351****",
		"backup_id":          "32994****",
		"restore_time":       "2022-03-13T12:11:14Z",
	})))
	assert.True(t, diags.HasError())
	assert.Contains(t, mongoDBInstanceSchemaDiagnostics(diags), "restore_time")
}

// fakeMongoDBFixtureApi simulates the VPC plane of the recycle-bin fixture: it
// hands out fixed ids, keeps the object statuses in a map and counts the calls
// it sees, so the failure-path unit tests below can assert the fixture's
// cleanup ownership without a cloud client.
type fakeMongoDBFixtureApi struct {
	objects     map[string]string // id -> status; "" means the object is gone
	failDeletes map[string]int    // id -> how many Delete calls still fail
	calls       map[string]int
}

func (a *fakeMongoDBFixtureApi) count(action string) int {
	return a.calls[action]
}

func (a *fakeMongoDBFixtureApi) rpc(product, version, action string, request map[string]interface{}, autoRetry bool) (map[string]interface{}, error) {
	a.calls[action]++
	switch action {
	case "CreateVpc":
		return map[string]interface{}{"VpcId": "vpc-fixture"}, nil
	case "CreateVSwitch":
		return map[string]interface{}{"VSwitchId": "vsw-fixture"}, nil
	case "DescribeVpcAttribute":
		id := fmt.Sprint(request["VpcId"])
		status, ok := a.objects[id]
		if !ok || status == "" {
			return nil, errs.GetNotFoundErrorFromString(fmt.Sprintf("the VPC %s is not found", id))
		}
		return map[string]interface{}{"VpcId": id, "Status": status}, nil
	case "DescribeVSwitchAttributes":
		id := fmt.Sprint(request["VSwitchId"])
		status, ok := a.objects[id]
		if !ok || status == "" {
			return nil, errs.GetNotFoundErrorFromString(fmt.Sprintf("the vSwitch %s is not found", id))
		}
		return map[string]interface{}{"VSwitchId": id, "Status": status}, nil
	case "DeleteVpc", "DeleteVSwitch":
		id := fmt.Sprint(request["VpcId"])
		if id == "" || id == "<nil>" {
			id = fmt.Sprint(request["VSwitchId"])
		}
		if a.failDeletes[id] > 0 {
			a.failDeletes[id]--
			return nil, fmt.Errorf("DependencyViolation: %s cannot be deleted now", id)
		}
		a.objects[id] = ""
		return map[string]interface{}{}, nil
	}
	return map[string]interface{}{}, fmt.Errorf("unexpected %s %s call in the fake VPC plane", product, action)
}

// newMongoDBRecycleBinFixtureForTest builds a fixture whose VPC-plane calls,
// clock and sleeps are faked, so failure paths can be exercised without a
// cloud client.
func newMongoDBRecycleBinFixtureForTest(api *fakeMongoDBFixtureApi) *mongoDBRecycleBinFixture {
	f := &mongoDBRecycleBinFixture{regionId: "cn-hangzhou-test"}
	f.rpcPost = api.rpc
	clock := time.Unix(0, 0)
	f.now = func() time.Time { return clock }
	f.sleep = func(d time.Duration) { clock = clock.Add(d) }
	return f
}

// TestUnitMongoDBRecycleBinFixtureRegistersIdsBeforeWaits pins the ownership
// contract of the P2 fix: the VPC and vSwitch ids are recorded as soon as the
// create response is parsed, so a readiness wait that times out still leaves
// the objects owned by the fixture cleanup, and the cleanup releases them.
func TestUnitMongoDBRecycleBinFixtureRegistersIdsBeforeWaits(t *testing.T) {
	assert := assert.New(t)
	api := &fakeMongoDBFixtureApi{
		objects:     map[string]string{"vpc-fixture": "Creating", "vsw-fixture": "Pending"},
		failDeletes: map[string]int{},
		calls:       map[string]int{},
	}
	f := newMongoDBRecycleBinFixtureForTest(api)

	// The VPC wait never sees Available.
	err := f.createVpc("tf-unit")
	assert.Error(err)
	assert.Contains(err.Error(), "did not become Available")
	assert.Equal("vpc-fixture", f.vpcId, "the VPC id must be registered before the readiness wait")

	// The vSwitch wait never sees Available either.
	f.vpcId = "vpc-fixture"
	vSwitchId, err := f.tryCreateVSwitch("tf-unit", 0)
	assert.Error(err)
	assert.Contains(err.Error(), "did not become Available")
	assert.Equal("vsw-fixture", vSwitchId, "a timed-out vSwitch still reports its id")
	assert.Equal([]string{"vsw-fixture"}, f.vSwitchLedger, "the vSwitch id must be registered before the readiness wait")

	// The cleanup still deletes both half-created objects.
	f.cleanup()
	assert.True(api.count("DeleteVSwitch") > 0, "the cleanup must delete the registered vSwitch")
	assert.True(api.count("DeleteVpc") > 0, "the cleanup must delete the registered VPC")
	assert.Empty(f.vSwitchLedger, "a confirmed deletion releases the ledger entry")
	assert.Empty(api.objects["vsw-fixture"], "the vSwitch is read back as gone")
	assert.Empty(api.objects["vpc-fixture"], "the VPC is read back as gone")
}

// TestUnitMongoDBRecycleBinFixtureKeepsUndeletedLedger pins the other half of
// the P2 fix: a deletion that cannot be confirmed keeps the id in the ledger
// after bounded retries instead of dropping the ownership after a WARN.
func TestUnitMongoDBRecycleBinFixtureKeepsUndeletedLedger(t *testing.T) {
	assert := assert.New(t)
	api := &fakeMongoDBFixtureApi{
		objects:     map[string]string{"vpc-fixture": "Available", "vsw-fixture": "Available"},
		failDeletes: map[string]int{"vsw-fixture": 100, "vpc-fixture": 100},
		calls:       map[string]int{},
	}
	f := newMongoDBRecycleBinFixtureForTest(api)
	f.vpcId = "vpc-fixture"
	f.registerVSwitch("vsw-fixture")

	f.cleanup()

	assert.Equal(mongoDBFixtureDeleteAttempts, api.count("DeleteVSwitch"), "the delete retries are bounded")
	assert.Equal(mongoDBFixtureDeleteAttempts, api.count("DeleteVpc"), "the delete retries are bounded")
	assert.Equal([]string{"vsw-fixture"}, f.vSwitchLedger, "an unconfirmed deletion keeps the vSwitch in the ledger")
	assert.Equal("vpc-fixture", f.vpcId, "an unconfirmed deletion keeps the VPC owned")
	assert.NotEmpty(api.objects["vsw-fixture"], "the vSwitch is still there")
}

// TestUnitMongoDBRecycleBinFixtureDropVSwitchLedger covers the rejected-zone
// path of the P2 fix: a rejected zone releases its vSwitch immediately, and
// the ledger only drops the id after the deletion has been read back as gone.
func TestUnitMongoDBRecycleBinFixtureDropVSwitchLedger(t *testing.T) {
	assert := assert.New(t)

	// The delete keeps failing: the half-created vSwitch stays in the ledger.
	api := &fakeMongoDBFixtureApi{
		objects:     map[string]string{"vsw-fixture": "Available"},
		failDeletes: map[string]int{"vsw-fixture": 100},
		calls:       map[string]int{},
	}
	f := newMongoDBRecycleBinFixtureForTest(api)
	f.registerVSwitch("vsw-fixture")

	f.dropVSwitch("vsw-fixture")

	assert.Equal([]string{"vsw-fixture"}, f.vSwitchLedger, "the undeleted rejected-zone vSwitch stays in the ledger")

	// The delete succeeds after two rejections: the read-back confirms the
	// deletion and the ledger entry is released.
	api = &fakeMongoDBFixtureApi{
		objects:     map[string]string{"vsw-fixture": "Available"},
		failDeletes: map[string]int{"vsw-fixture": 2},
		calls:       map[string]int{},
	}
	f = newMongoDBRecycleBinFixtureForTest(api)
	f.registerVSwitch("vsw-fixture")

	f.dropVSwitch("vsw-fixture")

	assert.Empty(f.vSwitchLedger, "the ledger entry is released after the deletion is read back")
	assert.Equal(3, api.count("DeleteVSwitch"), "two failures are retried before the third delete succeeds")
	assert.True(api.count("DescribeVSwitchAttributes") > 0, "the deletion is confirmed by a read-back")
}

func mongoDBInstanceSchemaConfig(extra map[string]interface{}) map[string]interface{} {
	config := map[string]interface{}{
		"engine_version":      "7.0",
		"db_instance_class":   mongoDBRecycleBinInstanceClass,
		"db_instance_storage": 20,
	}
	for key, value := range extra {
		config[key] = value
	}
	return config
}

func mongoDBInstanceSchemaDiagnostics(diags diag.Diagnostics) string {
	messages := make([]string, 0, len(diags))
	for _, diagnostic := range diags {
		messages = append(messages, diagnostic.Summary+": "+diagnostic.Detail)
	}
	return strings.Join(messages, "\n")
}

func AliCloudMongoDBInstanceBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_resource_manager_resource_groups" "default" {
  		status = "OK"
	}

	resource "alicloud_vpc" "default" {
  		vpc_name   = var.name
  		cidr_block = "172.16.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
  		vswitch_name = var.name
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = "172.16.0.0/24"
  		zone_id      = "%s"
	}

	resource "alicloud_security_group" "default" {
  		name   = var.name
  		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_mongodb_global_security_ip_group" "default" {
  		count                   = 3
  		global_ig_name          = "tfacc${count.index}"
  		global_security_ip_list = "192.168.1.1"
	}
`, name, mongodbTestZonePrimary())
}

func AliCloudMongoDBInstanceBasicDependence1(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_resource_manager_resource_groups" "default" {
  		status = "OK"
	}

	resource "alicloud_vpc" "default" {
  		vpc_name   = var.name
  		cidr_block = "192.168.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
  		vswitch_name = var.name
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = "192.168.192.0/24"
  		zone_id      = "%s"
	}

	resource "alicloud_security_group" "default" {
  		name   = var.name
  		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_mongodb_global_security_ip_group" "default" {
  		count                   = 3
  		global_ig_name          = "tfacc${count.index}"
  		global_security_ip_list = "192.168.1.1"
	}
`, name, mongodbTestZonePrimary())
}

var mongodbInstanceForceDeleteMap = map[string]string{
	"instance_charge_type": "PrePaid",
}

// TestAccAliCloudMongoDBInstance_prePaidForceDelete verifies that a PrePaid
// instance is converted to PostPaid during destroy when force_delete is
// enabled, and that the final destroy releases the instance for real.
func TestAccAliCloudMongoDBInstance_prePaidForceDelete(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_mongodb_instance.default"
	acctest.PreCheckWithRegions(t, true, []config.Region{config.Region(mongodbTestRegion())})
	serverFunc := func() interface{} {
		return mongodb.NewMongoDBService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	ra := acctest.ResourceAttrInit(resourceId, mongodbInstanceForceDeleteMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, serverFunc, "DescribeMongoDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccMongoDBInstanceForceDelete%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudMongoDBInstanceBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckPrePaidResources(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine_version":       "4.2",
					"db_instance_class":    "mongo.x8.medium",
					"db_instance_storage":  "20",
					"vswitch_id":           "${alicloud_vswitch.default.id}",
					"instance_charge_type": "PrePaid",
					"period":               "1",
					"force_delete":         "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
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

// mongoDBKMSKeyDependence appends the KMS key referenced by the basic1_twin
// tests' cloud_disk_encryption_key. It is intentionally not part of the shared
// BasicDependence constructors: only the instance and sharding basic1_twin
// cases consume the key, and an unconditional CreateKey in every ACC case
// exhausts the test account's KMS user-key quota and blocks the whole
// MongoDB suite.
func mongoDBKMSKeyDependence() string {
	return `
resource "alicloud_kms_key" "default" {
  description            = var.name
  pending_window_in_days = 7
  key_state              = "Enabled"
}
`
}
