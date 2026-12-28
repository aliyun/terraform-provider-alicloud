package rds_test

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/rds"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"

	"github.com/PaesslerAG/jsonpath"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

/*
	Because the generation time of the disaster recovery set is uncertain, the query backup set may not have a value, so the 'Test' of the disaster recovery new instance automation cannot be run regularly online. The 'Test' of the disaster recovery new instance automation has been simulated offline.
*/

func init() {
	resource.AddTestSweepers("alicloud_rds_ddr_instance", &resource.Sweeper{
		Name: "alicloud_rds_ddr_instance",
		F:    testSweepDBDdrInstances,
	})
}

func testSweepDBDdrInstances(region string) error {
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
	request := map[string]interface{}{
		"RegionId":   client.RegionId,
		"PageSize":   helper.PageSizeLarge,
		"PageNumber": 1,
	}
	objects := make([]interface{}, 0)
	var response map[string]interface{}
	for {
		runtime := util.RuntimeOptions{}
		runtime.SetAutoretry(true)
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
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
			log.Printf("[ERROR] %s got an error: %v", action, err)
			continue
		}
		resp, err := jsonpath.Get("$.Items.DBInstance", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.Items.DBInstance", response)
		}
		result, _ := resp.([]interface{})
		objects = append(objects, result...)
		if len(result) < helper.PageSizeLarge {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}

	vpcService := rds.NewVpcService(client)
	for _, v := range objects {
		item := v.(map[string]interface{})
		name := fmt.Sprint(item["DBInstanceDescription"])
		id := fmt.Sprint(item["DBInstanceId"])
		skip := true
		for _, prefix := range prefixes {
			if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
				skip = false
				break
			}
		}
		// If a rds name is set by other service, it should be fetched by vswitch name and deleted.
		if skip {
			if need, err := vpcService.NeedSweepVpc(fmt.Sprint(item["VpcId"]), fmt.Sprint(item["VSwitchId"])); err == nil {
				skip = !need
			}
		}

		if skip {
			log.Printf("[INFO] Skipping RDS Instance: %s (%s)", name, id)
			continue
		}

		log.Printf("[INFO] Deleting RDS Instance: %s (%s)", name, id)
		if len(item["ReadOnlyDBInstanceIds"].(map[string]interface{})["ReadOnlyDBInstanceId"].([]interface{})) > 0 {
			action := "ReleaseReadWriteSplittingConnection"
			request := map[string]interface{}{
				"RegionId":     client.RegionId,
				"DBInstanceId": id,
				"SourceIp":     client.SourceIp,
			}

			if err := retry.Retry(2*time.Minute, func() *retry.RetryError {
				response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
				if err != nil {
					if errs.IsExpectedErrors(err, errs.OperationDeniedDBStatus) || helper.NeedRetry(err) {
						return retry.RetryableError(err)
					}
					if errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"InvalidRwSplitNetType.NotFound"}) {
						return nil
					}
					return retry.NonRetryableError(err)
				}
				logs.AddDebug(action, response, request)
				return nil
			}); err != nil {
				log.Printf("[ERROR] ReleaseReadWriteSplittingConnection error: %#v", err)
			}
		}

		action = "ModifyDBInstanceDeletionProtection"
		request = map[string]interface{}{
			"RegionId":           client.RegionId,
			"DBInstanceId":       id,
			"SourceIp":           client.SourceIp,
			"DeletionProtection": false,
		}
		runtime := util.RuntimeOptions{}
		runtime.SetAutoretry(true)
		var response map[string]interface{}
		err = retry.Retry(1*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"InternalError"}) || helper.NeedRetry(err) {
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			return nil
		})

		action = "DeleteDBInstance"
		request = map[string]interface{}{
			"DBInstanceId": id,
			"SourceIp":     client.SourceIp,
		}
		err = retry.Retry(2*time.Minute, func() *retry.RetryError {
			response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
			if err != nil && !errs.NotFoundError(err) {
				if errs.IsExpectedErrors(err, []string{"OperationDenied.DBInstanceStatus", "OperationDenied.ReadDBInstanceStatus"}) || helper.NeedRetry(err) {
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			return nil
		})
		if err != nil {
			log.Printf("[ERROR] Failed to delete RDS Instance (%s (%s)): %s", name, id, err)
		}
	}

	return nil
}

// TestAccAliCloudRdsDdrInstance_prePaidForceDelete builds its own cross-region
// backup source, then verifies that a Subscription DDR instance is converted to
// PayAsYouGo and released when force_delete is enabled during destroy.
func TestAccAliCloudRdsDdrInstance_prePaidForceDelete(t *testing.T) {
	t.Setenv("ALICLOUD_REGION", string(config.Hangzhou))

	var instance map[string]interface{}

	resourceId := "alicloud_rds_ddr_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, ddrInstanceForceDeleteBasicMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := "tf-testAccDdrForceDelete"
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckPrePaidResources(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: resourceDdrDBInstanceForceDeleteSourceConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_db_instance.backup_source", "id"),
					resource.TestCheckResourceAttrSet("alicloud_rds_backup.backup", "backup_id"),
					testAccRdsDdrWaitForCrossRegionBackup,
				),
			},
			{
				Config: resourceDdrDBInstanceForceDeleteConfig(name, "false"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "Subscription",
						"force_delete": "false",
						"restore_type": "BackupSet",
					}),
				),
			},
			{
				Config: resourceDdrDBInstanceForceDeleteConfig(name, "true"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"force_delete": "true",
					}),
				),
			},
		},
	})
}

func testAccRdsDdrWaitForCrossRegionBackup(state *terraform.State) error {
	rs, ok := state.RootModule().Resources["alicloud_db_instance.backup_source"]
	if !ok || rs.Primary.ID == "" {
		return fmt.Errorf("backup source instance alicloud_db_instance.backup_source is not set")
	}
	instanceClass := rs.Primary.Attributes["instance_type"]
	instanceStorage, err := strconv.Atoi(rs.Primary.Attributes["instance_storage"])
	if instanceClass == "" || err != nil {
		return fmt.Errorf("backup source instance %s has invalid instance_type %q or instance_storage %q", rs.Primary.ID, rs.Primary.Attributes["instance_type"], rs.Primary.Attributes["instance_storage"])
	}
	engine := rs.Primary.Attributes["engine"]
	engineVersion := rs.Primary.Attributes["engine_version"]
	if engine == "" || engineVersion == "" {
		return fmt.Errorf("backup source instance %s has invalid engine %q or engine_version %q", rs.Primary.ID, engine, engineVersion)
	}

	// A cross-region backup shows up in DescribeCrossRegionBackups before
	// CheckCreateDdrDBInstance accepts it (400 NoAvailableDisasterRestoreBakset),
	// so the CheckCreateDdrDBInstance pre-check itself is the readiness probe.
	// The DDR create step consumes ids.0, which is the first item returned by
	// DescribeCrossRegionBackups.
	client := acctest.Provider.Meta().(*client.AliyunClient)
	wait := helper.IncrementalWait(10*time.Second, 5*time.Second)
	var lastResponse map[string]interface{}
	err = retry.Retry(30*time.Minute, func() *retry.RetryError {
		listAction := "DescribeCrossRegionBackups"
		listRequest := map[string]interface{}{
			"RegionId":     client.RegionId,
			"DBInstanceId": rs.Primary.ID,
			"StartTime":    time.Now().AddDate(0, 0, -2).Format("2006-01-02T15:04:05Z"),
			"EndTime":      time.Now().AddDate(0, 0, 2).Format("2006-01-02T15:04:05Z"),
			"PageSize":     helper.PageSizeLarge,
			"PageNumber":   1,
			"SourceIp":     client.SourceIp,
		}
		response, err := client.RpcPost("Rds", "2014-08-15", listAction, nil, listRequest, true)
		lastResponse = response
		logs.AddDebug(listAction, response, listRequest)
		if err != nil {
			if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"InvalidDBInstance.NotFound"}) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}

		resp, _ := jsonpath.Get("$.Items.Item", response)
		backups, _ := resp.([]interface{})
		if len(backups) == 0 {
			wait()
			return retry.RetryableError(fmt.Errorf("no cross-region backup found for source instance %s", rs.Primary.ID))
		}
		first, ok := backups[0].(map[string]interface{})
		backupSetID := ""
		if ok && first["CrossBackupId"] != nil {
			backupSetID = fmt.Sprint(first["CrossBackupId"])
		}
		if backupSetID == "" {
			wait()
			return retry.RetryableError(fmt.Errorf("cross-region backup of source instance %s has no CrossBackupId yet: %#v", rs.Primary.ID, backups[0]))
		}

		checkAction := "CheckCreateDdrDBInstance"
		checkRequest := map[string]interface{}{
			"RegionId":          client.RegionId,
			"Engine":            engine,
			"EngineVersion":     engineVersion,
			"DBInstanceNetType": rds.Intranet,
			"DBInstanceClass":   instanceClass,
			"DBInstanceStorage": instanceStorage,
			"SourceIp":          client.SourceIp,
			"RestoreType":       "0",
			"BackupSetId":       backupSetID,
		}
		checkResponse, err := client.RpcPost("Rds", "2014-08-15", checkAction, nil, checkRequest, true)
		lastResponse = checkResponse
		logs.AddDebug(checkAction, checkResponse, checkRequest)
		if err != nil {
			if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"NoAvailableDisasterRestoreBakset"}) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		if fmt.Sprint(checkResponse["IsValid"]) == "true" {
			return nil
		}
		wait()
		return retry.RetryableError(fmt.Errorf("cross-region backup %s of source instance %s is not ready for DDR yet", backupSetID, rs.Primary.ID))
	})
	if err != nil {
		return fmt.Errorf("waiting for cross-region backup of source instance %s: %w; last response: %#v", rs.Primary.ID, err, lastResponse)
	}
	return nil
}

func SkipTestAccAliCloudRdsDdrInstanceMysql(t *testing.T) {
	var instance map[string]interface{}
	var ips []map[string]interface{}

	resourceId := "alicloud_rds_ddr_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, ddrinstanceBasicMap2)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := "tf-testAccDdrDBInstanceConfig"
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDdrDBInstanceConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "MySQL",
					"engine_version":           "8.0",
					"instance_type":            "${data.alicloud_db_instance_classes.default.instance_classes.0.instance_class}",
					"instance_storage":         "${data.alicloud_db_instance_classes.default.instance_classes.0.storage_range.0.min}",
					"payment_type":             "PayAsYouGo",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${local.vswitch_id}",
					"monitoring_period":        "60",
					"db_instance_storage_type": "local_ssd",
					"resource_group_id":        "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"restore_type":             "BackupSet",
					"backup_set_id":            "${data.alicloud_rds_cross_region_backups.backups.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                     "MySQL",
						"engine_version":             "8.0",
						"instance_type":              acctest.CHECKSET,
						"instance_storage":           acctest.CHECKSET,
						"auto_upgrade_minor_version": "Auto",
						"db_instance_storage_type":   "local_ssd",
						"resource_group_id":          acctest.CHECKSET,
						"restore_type":               acctest.CHECKSET,
						"backup_set_id":              acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"parameters": []interface{}{
						map[string]interface{}{
							"name":  "delayed_insert_timeout",
							"value": "70",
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
				Config: testAccConfig(map[string]interface{}{
					"maintain_time": "22:00Z-02:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"maintain_time": "22:00Z-02:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_upgrade_minor_version": "Auto",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_upgrade_minor_version": "Auto",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_storage": "${data.alicloud_db_instance_classes.default.instance_classes.0.storage_range.0.min + data.alicloud_db_instance_classes.default.instance_classes.0.storage_range.0.step}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_storage": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "tf-testAccDBInstance_instance_name",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": "tf-testAccDBInstance_instance_name",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_type": "${data.alicloud_db_instance_classes.default.instance_classes.1.instance_class}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"monitoring_period": "300",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"monitoring_period": "300",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.168.1.12", "100.69.7.112"},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.ComposeTestCheckFunc(testAccCheckDdrSecurityIpExists("alicloud_rds_ddr_instance.default", ips)),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_group_ids": "${alicloud_security_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_group_ids.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "acceptance Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       acctest.REMOVEKEY,
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                     "MySQL",
					"engine_version":             "8.0",
					"instance_type":              "${data.alicloud_db_instance_classes.default.instance_classes.0.instance_class}",
					"instance_storage":           "${data.alicloud_db_instance_classes.default.instance_classes.0.storage_range.0.min * 3}",
					"db_instance_storage_type":   "local_ssd",
					"instance_name":              "tf-testAccDdrDBInstanceConfig",
					"monitoring_period":          "60",
					"payment_type":               "PayAsYouGo",
					"restore_type":               "BackupSet",
					"backup_set_id":              "${data.alicloud_rds_cross_region_backups.backups.ids.0}",
					"security_group_ids":         []string{},
					"auto_upgrade_minor_version": "Manual",
					"parameters": []interface{}{
						map[string]interface{}{
							"name":  "delayed_insert_timeout",
							"value": "70",
						},
					},
					"encryption_key": "${alicloud_kms_key.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                     "MySQL",
						"engine_version":             "8.0",
						"instance_type":              acctest.CHECKSET,
						"instance_storage":           acctest.CHECKSET,
						"db_instance_storage_type":   "local_ssd",
						"instance_name":              "tf-testAccDdrDBInstanceConfig",
						"monitoring_period":          "60",
						"zone_id":                    acctest.CHECKSET,
						"payment_type":               "PayAsYouGo",
						"connection_string":          acctest.CHECKSET,
						"port":                       acctest.CHECKSET,
						"security_group_ids.#":       "0",
						"auto_upgrade_minor_version": "Manual",
						"parameters.#":               "1",
						"restore_type":               acctest.CHECKSET,
						"backup_set_id":              acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ip_mode": rds.SafetyMode,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ip_mode": rds.SafetyMode,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"storage_auto_scale":  "Enable",
					"storage_threshold":   "40",
					"storage_upper_bound": "1000",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"storage_auto_scale":  "Enable",
						"storage_threshold":   "40",
						"storage_upper_bound": "1000",
					}),
				),
			},
		},
	})
}

func SkipTestAccAliCloudRdsDdrInstanceMysqlTime(t *testing.T) {
	var instance map[string]interface{}
	var ips []map[string]interface{}

	resourceId := "alicloud_rds_ddr_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, ddrinstanceBasicMap2)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := "tf-testAccDdrDBInstanceConfig"
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDdrDBInstanceConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "MySQL",
					"engine_version":           "8.0",
					"instance_type":            "${data.alicloud_db_instance_classes.default.instance_classes.0.instance_class}",
					"instance_storage":         "${data.alicloud_db_instance_classes.default.instance_classes.0.storage_range.0.min}",
					"payment_type":             "PayAsYouGo",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${local.vswitch_id}",
					"monitoring_period":        "60",
					"db_instance_storage_type": "local_ssd",
					"resource_group_id":        "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"restore_type":             "BackupTime",
					"restore_time":             "${data.alicloud_rds_cross_region_backups.backups.backups.0.recovery_end_time}",
					"source_region":            "${data.alicloud_rds_cross_region_backups.backups.backups.0.restore_regions.0}",
					"source_db_instance_name":  "${data.alicloud_rds_cross_region_backups.backups.db_instance_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                     "MySQL",
						"engine_version":             "8.0",
						"instance_type":              acctest.CHECKSET,
						"instance_storage":           acctest.CHECKSET,
						"auto_upgrade_minor_version": "Auto",
						"db_instance_storage_type":   "local_ssd",
						"resource_group_id":          acctest.CHECKSET,
						"restore_type":               "BackupTime",
						"restore_time":               acctest.CHECKSET,
						"source_region":              acctest.CHECKSET,
						"source_db_instance_name":    acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"parameters": []interface{}{
						map[string]interface{}{
							"name":  "delayed_insert_timeout",
							"value": "70",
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
				Config: testAccConfig(map[string]interface{}{
					"maintain_time": "22:00Z-02:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"maintain_time": "22:00Z-02:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_upgrade_minor_version": "Auto",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_upgrade_minor_version": "Auto",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_storage": "${data.alicloud_db_instance_classes.default.instance_classes.0.storage_range.0.min + data.alicloud_db_instance_classes.default.instance_classes.0.storage_range.0.step}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_storage": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "tf-testAccDBInstance_instance_name",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": "tf-testAccDBInstance_instance_name",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_type": "${data.alicloud_db_instance_classes.default.instance_classes.1.instance_class}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"monitoring_period": "300",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"monitoring_period": "300",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.168.1.12", "100.69.7.112"},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.ComposeTestCheckFunc(testAccCheckDdrSecurityIpExists("alicloud_rds_ddr_instance.default", ips)),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_group_ids": "${alicloud_security_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_group_ids.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "acceptance Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       acctest.REMOVEKEY,
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                     "MySQL",
					"engine_version":             "8.0",
					"instance_type":              "${data.alicloud_db_instance_classes.default.instance_classes.0.instance_class}",
					"instance_storage":           "${data.alicloud_db_instance_classes.default.instance_classes.0.storage_range.0.min * 3}",
					"db_instance_storage_type":   "local_ssd",
					"instance_name":              "tf-testAccDdrDBInstanceConfig",
					"monitoring_period":          "60",
					"payment_type":               "PayAsYouGo",
					"restore_type":               "BackupTime",
					"restore_time":               "${data.alicloud_rds_cross_region_backups.backups.backups.0.recovery_end_time}",
					"source_region":              "${data.alicloud_rds_cross_region_backups.backups.backups.0.restore_regions.0}",
					"source_db_instance_name":    "${data.alicloud_rds_cross_region_backups.backups.db_instance_id}",
					"security_group_ids":         []string{},
					"auto_upgrade_minor_version": "Manual",
					"parameters": []interface{}{
						map[string]interface{}{
							"name":  "delayed_insert_timeout",
							"value": "70",
						},
					},
					"encryption_key": "${alicloud_kms_key.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                     "MySQL",
						"engine_version":             "8.0",
						"instance_type":              acctest.CHECKSET,
						"instance_storage":           acctest.CHECKSET,
						"db_instance_storage_type":   "local_ssd",
						"instance_name":              "tf-testAccDdrDBInstanceConfig",
						"monitoring_period":          "60",
						"zone_id":                    acctest.CHECKSET,
						"payment_type":               "PayAsYouGo",
						"connection_string":          acctest.CHECKSET,
						"port":                       acctest.CHECKSET,
						"security_group_ids.#":       "0",
						"auto_upgrade_minor_version": "Manual",
						"parameters.#":               "1",
						"restore_type":               acctest.CHECKSET,
						"restore_time":               acctest.CHECKSET,
						"source_region":              acctest.CHECKSET,
						"source_db_instance_name":    acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ip_mode": rds.SafetyMode,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ip_mode": rds.SafetyMode,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"storage_auto_scale":  "Enable",
					"storage_threshold":   "40",
					"storage_upper_bound": "1000",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"storage_auto_scale":  "Enable",
						"storage_threshold":   "40",
						"storage_upper_bound": "1000",
					}),
				),
			},
		},
	})
}

func resourceDdrDBInstanceBackupSourceConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_db_zones" "default"{
	engine = "MySQL"
	engine_version = "8.0"
	instance_charge_type = "PostPaid"
	category = "HighAvailability"
 	db_instance_storage_type = "local_ssd"
}

data "alicloud_db_instance_classes" "default" {
    zone_id = data.alicloud_db_zones.default.zones.0.id
	engine = "MySQL"
	engine_version = "8.0"
    category = "HighAvailability"
 	db_instance_storage_type = "local_ssd"
	instance_charge_type = "PostPaid"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_db_zones.default.zones.0.id
}

resource "alicloud_vswitch" "this" {
 count = length(data.alicloud_vswitches.default.ids) > 0 ? 0 : 1
 vswitch_name = var.name
 vpc_id = data.alicloud_vpcs.default.ids.0
 zone_id = data.alicloud_db_zones.default.ids.0
 cidr_block = cidrsubnet(data.alicloud_vpcs.default.vpcs.0.cidr_block, 8, 4)
}
locals {
  vswitch_id = length(data.alicloud_vswitches.default.ids) > 0 ? data.alicloud_vswitches.default.ids.0 : concat(alicloud_vswitch.this.*.id, [""])[0]
  zone_id = data.alicloud_db_zones.default.ids.0
}

data "alicloud_resource_manager_resource_groups" "default" {
	status = "OK"
}

data "alicloud_rds_cross_regions" "regions" {
}

resource "alicloud_db_instance" "backup_source" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  db_instance_storage_type = "local_ssd"
  instance_type            = data.alicloud_db_instance_classes.default.instance_classes.0.instance_class
  instance_storage         = data.alicloud_db_instance_classes.default.instance_classes.0.storage_range.0.min
  instance_charge_type     = "Postpaid"
  vswitch_id               = local.vswitch_id
  instance_name            = "${var.name}-source"
}

resource "alicloud_rds_instance_cross_backup_policy" "backup_policy" {
  instance_id         = alicloud_db_instance.backup_source.id
  cross_backup_region = data.alicloud_rds_cross_regions.regions.ids.0
  retention           = 7
}

resource "alicloud_rds_backup" "backup" {
  db_instance_id    = alicloud_rds_instance_cross_backup_policy.backup_policy.instance_id
  backup_method     = "Physical"
  backup_type       = "FullBackup"
  remove_from_state = true
}
`, name)
}

// resourceDdrDBInstanceForceDeleteSourceConfig is the self-contained fixture of
// TestAccAliCloudRdsDdrInstance_prePaidForceDelete: a pay-as-you-go MySQL
// source instance, its cross-region backup policy and one physical full
// backup. It is kept separate from resourceDdrDBInstanceBackupSourceConfig so
// that this test can evolve without touching the skipped DDR tests.
func resourceDdrDBInstanceForceDeleteSourceConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_db_zones" "default" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  instance_charge_type     = "PostPaid"
  category                 = "HighAvailability"
  db_instance_storage_type = "local_ssd"
}

data "alicloud_db_instance_classes" "default" {
  zone_id                  = data.alicloud_db_zones.default.zones.0.id
  engine                   = "MySQL"
  engine_version           = "8.0"
  category                 = "HighAvailability"
  db_instance_storage_type = "local_ssd"
  instance_charge_type     = "PostPaid"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id  = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_db_zones.default.zones.0.id
}

resource "alicloud_vswitch" "this" {
  count        = length(data.alicloud_vswitches.default.ids) > 0 ? 0 : 1
  vswitch_name = var.name
  vpc_id       = data.alicloud_vpcs.default.ids.0
  zone_id      = data.alicloud_db_zones.default.ids.0
  cidr_block   = cidrsubnet(data.alicloud_vpcs.default.vpcs.0.cidr_block, 8, 4)
}

locals {
  vswitch_id = length(data.alicloud_vswitches.default.ids) > 0 ? data.alicloud_vswitches.default.ids.0 : concat(alicloud_vswitch.this.*.id, [""])[0]
}

data "alicloud_rds_cross_regions" "regions" {
}

resource "alicloud_db_instance" "backup_source" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  db_instance_storage_type = "local_ssd"
  instance_type            = data.alicloud_db_instance_classes.default.instance_classes.0.instance_class
  instance_storage         = data.alicloud_db_instance_classes.default.instance_classes.0.storage_range.0.min
  instance_charge_type     = "Postpaid"
  vswitch_id               = local.vswitch_id
  instance_name            = "${var.name}-source"
}

resource "alicloud_rds_instance_cross_backup_policy" "backup_policy" {
  instance_id         = alicloud_db_instance.backup_source.id
  cross_backup_region = data.alicloud_rds_cross_regions.regions.ids.0
  retention           = 7
}

resource "alicloud_rds_backup" "backup" {
  db_instance_id    = alicloud_rds_instance_cross_backup_policy.backup_policy.instance_id
  backup_method     = "Physical"
  backup_type       = "FullBackup"
  remove_from_state = true
}
`, name)
}

func resourceDdrDBInstanceConfigDependence(name string) string {
	startTime := time.Now().AddDate(0, 0, -2).Format("2006-01-02T15:04:05Z")
	endTime := time.Now().AddDate(0, 0, 2).Format("2006-01-02T15:04:05Z")
	return resourceDdrDBInstanceBackupSourceConfig(name) + fmt.Sprintf(`
variable "startTime" {
 default = "%v"
}

variable "endTime" {
 default = "%v"
}

data "alicloud_rds_cross_region_backups" "backups" {
  db_instance_id = alicloud_db_instance.backup_source.id
  start_time = var.startTime
  end_time = var.endTime
}

resource "alicloud_security_group" "default" {
	name   = var.name
	vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_kms_key" "default" {
  description = var.name
  pending_window_in_days  = 7
  status               = "Enabled"
}
`, startTime, endTime)
}

// resourceDdrDBInstanceForceDeleteConfig renders the DDR instance under test.
// Cross-region backups can appear in DescribeCrossRegionBackups with a delay,
// so data.alicloud_rds_cross_region_backups.backups.ids.0 may shift to a newer
// backup during the long create; backup_set_id is ForceNew, so it is ignored
// after creation to keep the instance from being replaced.
func resourceDdrDBInstanceForceDeleteConfig(name, forceDelete string) string {
	startTime := time.Now().AddDate(0, 0, -2).Format("2006-01-02T15:04:05Z")
	endTime := time.Now().AddDate(0, 0, 2).Format("2006-01-02T15:04:05Z")
	return resourceDdrDBInstanceForceDeleteSourceConfig(name) + fmt.Sprintf(`
variable "startTime" {
 default = "%v"
}

variable "endTime" {
 default = "%v"
}

data "alicloud_rds_cross_region_backups" "backups" {
  db_instance_id = alicloud_db_instance.backup_source.id
  start_time = var.startTime
  end_time = var.endTime
}

resource "alicloud_rds_ddr_instance" "default" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  instance_type            = data.alicloud_db_instance_classes.default.instance_classes.0.instance_class
  instance_storage         = data.alicloud_db_instance_classes.default.instance_classes.0.storage_range.0.min
  payment_type             = "Subscription"
  period                   = "1"
  force_delete             = %s
  instance_name            = var.name
  vswitch_id               = local.vswitch_id
  monitoring_period        = "60"
  db_instance_storage_type = "local_ssd"
  restore_type             = "BackupSet"
  backup_set_id            = data.alicloud_rds_cross_region_backups.backups.ids.0

  lifecycle {
    ignore_changes = [backup_set_id]
  }
}
`, startTime, endTime, forceDelete)
}

func SkipTestAccAliCloudRdsDdrInstanceSQLServer(t *testing.T) {
	var instance map[string]interface{}
	var ips []map[string]interface{}

	resourceId := "alicloud_rds_ddr_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, ddrinstanceBasicMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := "tf-testAccDBDdrInstanceConfig"
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDdrDBInstanceSQLServerConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		// module name

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "SQLServer",
					"engine_version":           "2016_ent_ha",
					"instance_type":            "${data.alicloud_db_instance_classes.default.instance_classes.19.instance_class}",
					"instance_storage":         "100",
					"db_instance_storage_type": "cloud_essd",
					"payment_type":             "PayAsYouGo",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${local.vswitch_id}",
					"monitoring_period":        "60",
					"restore_type":             "BackupSet",
					"backup_set_id":            "${data.alicloud_rds_cross_region_backups.backups.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "SQLServer",
						"engine_version":           "2016_ent_ha",
						"instance_type":            acctest.CHECKSET,
						"instance_storage":         "100",
						"db_instance_storage_type": "cloud_essd",
						"restore_type":             "BackupSet",
						"backup_set_id":            acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "tf-testAccDBInstance_instance_name",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": "tf-testAccDBInstance_instance_name",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_type": "${data.alicloud_db_instance_classes.default.instance_classes.20.instance_class}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"monitoring_period": "300",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"monitoring_period": "300",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.168.1.12", "100.69.7.112"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeyValueInDdrMaps(ips, "security ip", "security_ips", "10.168.1.12,100.69.7.112"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_group_ids": "${alicloud_security_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_group_ids.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "SQLServer",
					"engine_version":           "2016_ent_ha",
					"instance_type":            "${data.alicloud_db_instance_classes.default.instance_classes.19.instance_class}",
					"instance_storage":         "100",
					"db_instance_storage_type": "cloud_essd",
					"payment_type":             "PayAsYouGo",
					"restore_type":             "BackupSet",
					"backup_set_id":            "${data.alicloud_rds_cross_region_backups.backups.ids.0}",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${local.vswitch_id}",
					"security_group_ids":       []string{"${alicloud_security_group.default.0.id}"},
					"monitoring_period":        "60",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "SQLServer",
						"engine_version":           "2016_ent_ha",
						"instance_type":            acctest.CHECKSET,
						"instance_storage":         "100",
						"db_instance_storage_type": "cloud_essd",
						"instance_name":            "tf-testAccDBDdrInstanceConfig",
						"monitoring_period":        "60",
						"zone_id":                  acctest.CHECKSET,
						"payment_type":             "PayAsYouGo",
						"connection_string":        acctest.CHECKSET,
						"port":                     acctest.CHECKSET,
						"security_group_ids.#":     "1",
						"restore_type":             acctest.CHECKSET,
						"backup_set_id":            acctest.CHECKSET,
					}),
				),
			},
		},
	})
}

func SkipTestAccAliCloudRdsDdrInstanceSQLServerTime(t *testing.T) {
	var instance map[string]interface{}
	var ips []map[string]interface{}

	resourceId := "alicloud_rds_ddr_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, ddrinstanceBasicMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := "tf-testAccDBDdrInstanceConfig"
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDdrDBInstanceSQLServerConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		// module name

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "SQLServer",
					"engine_version":           "2016_ent_ha",
					"instance_type":            "${data.alicloud_db_instance_classes.default.instance_classes.19.instance_class}",
					"instance_storage":         "100",
					"db_instance_storage_type": "cloud_essd",
					"payment_type":             "PayAsYouGo",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${local.vswitch_id}",
					"monitoring_period":        "60",
					"restore_type":             "BackupTime",
					"restore_time":             "${data.alicloud_rds_cross_region_backups.backups.backups.0.recovery_end_time}",
					"source_region":            "${data.alicloud_rds_cross_region_backups.backups.backups.0.restore_regions.0}",
					"source_db_instance_name":  "${data.alicloud_rds_cross_region_backups.backups.db_instance_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "SQLServer",
						"engine_version":           "2016_ent_ha",
						"instance_type":            acctest.CHECKSET,
						"instance_storage":         "100",
						"db_instance_storage_type": "cloud_essd",
						"restore_type":             "BackupTime",
						"restore_time":             acctest.CHECKSET,
						"source_region":            acctest.CHECKSET,
						"source_db_instance_name":  acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "tf-testAccDBInstance_instance_name",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": "tf-testAccDBInstance_instance_name",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_type": "${data.alicloud_db_instance_classes.default.instance_classes.20.instance_class}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"monitoring_period": "300",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"monitoring_period": "300",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.168.1.12", "100.69.7.112"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeyValueInDdrMaps(ips, "security ip", "security_ips", "10.168.1.12,100.69.7.112"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_group_ids": "${alicloud_security_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_group_ids.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "SQLServer",
					"engine_version":           "2016_ent_ha",
					"instance_type":            "${data.alicloud_db_instance_classes.default.instance_classes.19.instance_class}",
					"instance_storage":         "100",
					"db_instance_storage_type": "cloud_essd",
					"payment_type":             "PayAsYouGo",
					"restore_type":             "BackupTime",
					"restore_time":             "${data.alicloud_rds_cross_region_backups.backups.backups.0.recovery_end_time}",
					"source_region":            "${data.alicloud_rds_cross_region_backups.backups.backups.0.restore_regions.0}",
					"source_db_instance_name":  "${data.alicloud_rds_cross_region_backups.backups.db_instance_id}",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${local.vswitch_id}",
					"security_group_ids":       []string{"${alicloud_security_group.default.0.id}"},
					"monitoring_period":        "60",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "SQLServer",
						"engine_version":           "2016_ent_ha",
						"instance_type":            acctest.CHECKSET,
						"instance_storage":         "100",
						"db_instance_storage_type": "cloud_essd",
						"instance_name":            "tf-testAccDBDdrInstanceConfig",
						"monitoring_period":        "60",
						"zone_id":                  acctest.CHECKSET,
						"payment_type":             "PayAsYouGo",
						"connection_string":        acctest.CHECKSET,
						"port":                     acctest.CHECKSET,
						"security_group_ids.#":     "1",
						"restore_type":             "BackupTime",
						"restore_time":             acctest.CHECKSET,
						"source_region":            acctest.CHECKSET,
						"source_db_instance_name":  acctest.CHECKSET,
					}),
				),
			},
		},
	})
}

func resourceDdrDBInstanceSQLServerConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
data "alicloud_db_zones" "default"{
	engine = "SQLServer"
	engine_version = "2016_ent_ha"
	instance_charge_type = "PostPaid"
	category = "HighAvailability"
 	db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "default" {
    zone_id = data.alicloud_db_zones.default.zones.2.id
	engine = "SQLServer"
	engine_version = "2016_ent_ha"
 	db_instance_storage_type = "cloud_essd"
	instance_charge_type = "PostPaid"
	category = "HighAvailability"
}

data "alicloud_vpcs" "default" {
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids[length(data.alicloud_vpcs.default.ids)-1]
  zone_id = data.alicloud_db_zones.default.zones.2.id
}

resource "alicloud_vswitch" "this" {
 count = length(data.alicloud_vswitches.default.ids) > 0 ? 0 : 1
 vswitch_name = var.name
 vpc_id = data.alicloud_vpcs.default.ids[length(data.alicloud_vpcs.default.ids)-1]
 zone_id = data.alicloud_db_zones.default.ids.2
 cidr_block = cidrsubnet(data.alicloud_vpcs.default.vpcs.0.cidr_block, 8, 4)
}
locals {
  vswitch_id = length(data.alicloud_vswitches.default.ids) > 0 ? data.alicloud_vswitches.default.ids.0 : concat(alicloud_vswitch.this.*.id, [""])[0]
  zone_id = data.alicloud_db_zones.default.ids[length(data.alicloud_db_zones.default.ids)-1]
}

data "alicloud_rds_cross_region_backups" "backups" {
  db_instance_id = "rm-xxx"
  start_time = var.startTime
  end_time = var.endTime
}

resource "alicloud_security_group" "default" {
	count = 2
	name   = var.name
	vpc_id = data.alicloud_vpcs.default.ids.0
}
`, name)
}

func testAccCheckDdrSecurityIpExists(n string, ips []map[string]interface{}) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("No DB Instance ID is set")
		}

		client := acctest.Provider.Meta().(*client.AliyunClient)
		rdsService := rds.NewRdsService(client)
		resp, err := rdsService.DescribeDBSecurityIps(rs.Primary.ID)
		log.Printf("[DEBUG] check instance %s security ip %#v", rs.Primary.ID, resp)

		if err != nil {
			return err
		}

		if len(resp) < 1 {
			return fmt.Errorf("DB security ip not found")
		}

		ips = rdsService.FlattenDBSecurityIPs(resp)
		return nil
	}
}

func testAccCheckKeyValueInDdrMaps(ps []map[string]interface{}, propName, key, value string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, policy := range ps {
			if policy[key].(string) != value {
				return fmt.Errorf("DB %s attribute '%s' expected %#v, got %#v", propName, key, value, policy[key])
			}
		}
		return nil
	}
}

var ddrinstanceBasicMap = map[string]string{
	"engine":            "SQLServer",
	"engine_version":    "2016_ent_ha",
	"instance_type":     acctest.CHECKSET,
	"instance_storage":  "100",
	"instance_name":     "tf-testAccDBDdrInstanceConfig",
	"monitoring_period": "60",
	"zone_id":           acctest.CHECKSET,
	"payment_type":      "PayAsYouGo",
	"connection_string": acctest.CHECKSET,
	"port":              acctest.CHECKSET,
}

var ddrinstanceBasicMap2 = map[string]string{
	"engine":            "MySQL",
	"engine_version":    "8.0",
	"instance_type":     acctest.CHECKSET,
	"instance_storage":  acctest.CHECKSET,
	"instance_name":     "tf-testAccDdrDBInstanceConfig",
	"monitoring_period": "60",
	"zone_id":           acctest.CHECKSET,
	"connection_string": acctest.CHECKSET,
	"port":              acctest.CHECKSET,
}

var ddrInstanceForceDeleteBasicMap = map[string]string{
	"engine":            "MySQL",
	"engine_version":    "8.0",
	"instance_type":     acctest.CHECKSET,
	"instance_storage":  acctest.CHECKSET,
	"instance_name":     "tf-testAccDdrForceDelete",
	"monitoring_period": "60",
	"zone_id":           acctest.CHECKSET,
	"connection_string": acctest.CHECKSET,
	"port":              acctest.CHECKSET,
}
